//go:build !arm64 && !amd64

package p179
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p178"
"unsafe"
)
func Fn255(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,aF,c,n,U,aG,o,aH,aI,V,W,aJ,X,p,aK,Y int32
var aL,aM,q,aN,Z,aO,aP,aa,ab,ac,ad,ae,af,ag,ah,ai int32
var aQ,r,aj,s,d,t,u,v,w,x,ak,aR,al,aS,am,y int32
var an,z,A,B,C,D,E,F,ao,aT,ap,aU,aq,G,ar,H int32
var I,as,at,au,J,e,j,K,L,N,O,P,av,aV,aw,aW int32
var ax,Q,ay,R,S,az,aA,b,aX,aY,aZ,aB,a0,a1,a2,T int32
var g,a3,f,h,i,a4,aC,a5 int32
var aD,a6,a7,aE int64
var k,a8,a9,ba,bb float32
l=0
aF=m.G0
c=aF-16
m.G0=c
aD= -1
*_i64(a,uint32(c)+8)=aD
*_i64(a,uint32(c))=aD
n= *_i32(a,uint32(l0)+28)
if uint32(n-4)<=4294967292{goto o
}
o=l0+48
aH=int32(*_u8(a,uint32(l0)+56))
if aH==6{goto p
}
V=1
W=Fn11520(m,o,V)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if W!=0{X=W
goto e
}
ac=o
ad=V
ae=4
q:af=9
ag=ac
ah=ae
ai=ad
r:Fn11503(m,af,ai,0,ah,ag)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
f:m.G0=c+16
return
c:aE= *_i64(a,uint32(c)+8)
r= *_i32(a,uint32(c))
aj=9874576
s=9106599
d=X+20
t=Fn37997(m,s)
a=m.M
u=Fn37997(m,d)
a=m.M
if s==d{goto s
}
if uint32(t)<uint32(u){goto t
}
v=u
u:if v==0{goto g
}
w=s
x=d
ak=v
v:aR=int32(*_u8(a,uint32(w)))
al=int32(*_u8(a,uint32(aR)+uint32(_consts[0])))
aS=int32(*_u8(a,uint32(x)))
am=int32(*_u8(a,uint32(aS)+uint32(_consts[0])))
if al==am{goto w
}
z=al-am
h:if z==0{g=aj
goto b
}
A=8495782
B=Fn37997(m,A)
a=m.M
C=Fn37997(m,d)
a=m.M
if A==d{goto x
}
if uint32(B)<uint32(C){goto y
}
D=C
z:if D==0{goto i
}
E=A
F=d
ao=D
A:aT=int32(*_u8(a,uint32(E)))
ap=int32(*_u8(a,uint32(aT)+uint32(_consts[0])))
aU=int32(*_u8(a,uint32(F)))
aq=int32(*_u8(a,uint32(aU)+uint32(_consts[0])))
if ap==aq{goto B
}
H=ap-aq
j:if H==0{g=aj
goto b
}
k=base.F32_convert_i64_s(aE)
I=0
as=9854496
at=8517370
au=1
J=l
C:e=as+16
j=at
D:K=Fn37997(m,d)
a=m.M
L=Fn37997(m,j)
a=m.M
if d==j{goto E
}
if uint32(K)<uint32(L){goto F
}
N=L
G:if N==0{goto k
}
O=d
P=j
av=N
H:aV=int32(*_u8(a,uint32(O)))
aw=int32(*_u8(a,uint32(aV)+uint32(_consts[0])))
aW=int32(*_u8(a,uint32(P)))
ax=int32(*_u8(a,uint32(aW)+uint32(_consts[0])))
if aw==ax{goto I
}
R=aw-ax
l:if R==0{goto J
}
aA= *_i32(a,uint32(e))
if aA!=0{e=e+16
j=aA
goto D
}
if au==0{T=I
goto m
}
b=9874592
K:a9= *_f32(a,uint32(b+8))
if base.F32_eq(k,a9)!=0{goto L
}
M:ba= *_f32(a,uint32(b+24))
if base.F32_eq(k,ba)!=0{goto N
}
O:bb= *_f32(a,uint32(b+40))
if base.F32_eq(k,bb)!=0{goto P
}
Q:aB=b+48
a0= *_i32(a,uint32(aB))
if a0!=0{b=aB
goto K
}
f=0
d:if f!=0{goto R
}
*_i32(a,uint32(l1)+8)=2
goto f
o:U=1
Fn11502(m,U,3)
a=m.M
aG=m.ExcPending
if aG==0{af=U
ag=l
ah=0
ai=l
goto r
}
a:return
e:if n==1{goto c
}
p=l0- -64
aK=int32(*_u8(a,uint32(l0)+72))
if aK==4{goto S
}
Y=2
aL=Fn11526(m,p,c+8,Y)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{aa=p
ab=Y
goto T
}
U:if n!=3{goto c
}
q=l0+80
aN=int32(*_u8(a,uint32(l0)+88))
if aN==4{goto V
}
Z=3
aO=Fn11526(m,q,c,Z)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!=0{goto c
}
aa=q
ab=Z
T:ac=aa
ad=ab
ae=0
goto q
p:aI= *_i32(a,uint32(o))
X=aI
goto e
S:a6= *_i64(a,uint32(p))
*_i64(a,uint32(c)+8)=a6
goto U
V:a7= *_i64(a,uint32(q))
*_i64(a,uint32(c))=a7
goto c
b:a3= *_i32(a,uint32(g)+12)
f=a3
goto d
s:z=0
goto h
g:z=t-u
goto h
t:v=t
goto u
w:y=1
an=ak-y
if an!=0{w=w+y
x=x+y
ak=an
goto v
}
goto g
x:H=0
goto j
i:H=B-C
goto j
y:D=B
goto z
B:G=1
ar=ao-G
if ar!=0{E=E+G
F=F+G
ao=ar
goto A
}
goto i
m:if T!=0{g=T
goto b
}
f=0
goto d
n:g=e-16
goto b
E:R=0
goto l
k:R=K-L
goto l
F:N=K
goto G
I:Q=1
ay=av-Q
if ay!=0{O=O+Q
P=P+Q
av=ay
goto H
}
goto k
J:if base.B2i32(J==0)&base.B2i32(aE== -1)!=0{goto n
}
a8= *_f32(a,uint32(e-8))
if base.F32_eq(a8,k)!=0{goto n
}
if J!=0{goto W
}
S=e-16
X:az= *_i32(a,uint32(e))
if az!=0{I=S
as=e
at=az
au=0
J=1
goto C
}
T=S
goto m
W:S=I
goto X
Y:a2= *_i32(a,uint32(b+16)+12)
f=a2
goto d
Z:a1= *_i32(a,uint32(b+32)+12)
f=a1
goto d
L:aX= *_i32(a,uint32(b+4))
if aX==r{g=b
goto b
}
goto M
N:aY= *_i32(a,uint32(b+20))
if aY==r{goto Y
}
goto O
P:aZ= *_i32(a,uint32(b+36))
if aZ==r{goto Z
}
goto Q
R:h=Fn37997(m,f)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
aC=i+20
if h!=0{goto aa
}
ab: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
a5=0
*_u8(a,uint32(h+aC))=uint8(a5)
goto f
aa:base.MemoryCopy(m,aC,f,h)
goto ab
}
func Fn362(m*base.Module,l0 int32)int64{a:=m.M
var d,K,L,N,g,o,O,h,P,p,q,r,e int64
var i,Q,R,aJ,s,f,j,S,T,t,k,l,U,V,W,X int32
var Y,Z,u,aa,b,ab,v,ac,ad,w,ae,af,x,ag,y,n int32
var ah,z,ai,aj,ak,al,am,an,ao,ap,A,B,aq,ar,c,C int32
var as,at,D,au,av,E,aw,F,G,ax,H,ay,az,aA,aB,aC int32
var aD,aE,aF,I,aG,aH,aI,J int32
d=0
K=4294967296
i= *_i32(a,uint32(l0))
Q=int32(*_u8(a,uint32(i)))
switch Q-43{case 0:L=K
goto b
default:s=Q
f=i
N=K
case 2:goto d
}
e:if s&255==48{goto f
}
t=f
k=s
g:g= -9999999
if uint32((k-48)&255)<=9{goto h
}
b=t
ab=k
o=d
i:if b==f{e=g
goto a
}
if o== -9999999{e=g
goto a
}
if ab&255!=58{goto j
}
v=1
ac=b+v
*_i32(a,uint32(l0))=ac
ad=int32(*_u8(a,uint32(b)+1))
if ad==48{goto k
}
y=v
n=ad
ah=ac
l:if 9<uint32((n-48)&255){goto m
}
z=y
ai=n
aj=0
n:ak=1
al=b+z+ak
*_i32(a,uint32(l0))=al
am=10
an=48
ao=255
ap=aj*am+(ai-an)&ao
A=z+ak
B=int32(*_u8(a,uint32(al)))
if uint32((B-an)&ao)<uint32(am){z=A
ai=B
aj=ap
goto n
}
aq=A
ar=B
O=base.I64_extend_i32_s(ap)
c=b+A
o:if aq==1{goto p
}
h=O
q:if h== -9999999{e=g
goto a
}
if ar&255!=58{goto r
}
C=1
as=c+C
*_i32(a,uint32(l0))=as
at=int32(*_u8(a,uint32(c)+1))
if at==48{goto s
}
F=C
G=at
ax=as
t:if 9<uint32((G-48)&255){goto u
}
H=F
ay=G
az=0
v:aA=1
aB=c+H+aA
*_i32(a,uint32(l0))=aB
aC=10
aD=48
aE=255
aF=az*aC+(ay-aD)&aE
I=H+aA
aG=int32(*_u8(a,uint32(aB)))
if uint32((aG-aD)&aE)<uint32(aC){H=I
ay=aG
az=aF
goto v
}
aH=I
P=base.I64_extend_i32_s(aF)
aI=c+I
w:if aH==1{goto x
}
p=P
y:if p== -9999999{e=g
goto a
}
J=aI
q=p
r=h
c:if J==f{goto z
}
e=N*(r*4294967236+o*4294963696-q)>>32
a:return e
b:R=i+1
*_i32(a,uint32(l0))=R
aJ=int32(*_u8(a,uint32(i)+1))
s=aJ
f=R
N=L
goto e
d:L= -4294967296
goto b
f:j=f+1
A: *_i32(a,uint32(l0))=j
S=int32(*_u8(a,uint32(j)))
T=j+1
if S==48{j=T
goto A
}
t=T-1
k=S
goto g
h:l=t+1
U=k
V=0
B: *_i32(a,uint32(l0))=l
W=10
X=48
Y=255
Z=V*W+(U-X)&Y
u=int32(*_u8(a,uint32(l)))
aa=l+1
if uint32((u-X)&Y)<uint32(W){l=aa
U=u
V=Z
goto B
}
b=aa-1
ab=u
o=base.I64_extend_i32_s(Z)
goto i
j:J=b
q=d
r=d
goto c
k:w=v
C:ae=1
af=b+w+ae
*_i32(a,uint32(l0))=af
x=w+ae
ag=int32(*_u8(a,uint32(af)))
if ag==48{w=x
goto C
}
y=x
n=ag
ah=b+x
goto l
m:aq=y
ar=n
O=d
c=ah
goto o
p:h= -9999999
goto q
r:J=c
q=d
r=h
goto c
s:D=C
D:au=1
av=c+D+au
*_i32(a,uint32(l0))=av
E=D+au
aw=int32(*_u8(a,uint32(av)))
if aw==48{D=E
goto D
}
F=E
G=aw
ax=c+E
goto t
u:aH=F
P=d
aI=ax
goto w
x:p= -9999999
goto y
z:return-9999999
}
func Fn585(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int64,l12 int32)int32{a:=m.M
var d,x,b,y,z,n,A,o,B,C,D,c,E,F,G,H int32
var I,p,J,K,q,h,L,i,N,O,r,P,Q,R,S,T int32
var e,U,V,W,X,Y,s,Z,aa,t,ab,ac,ad,ae,u,af int32
var f,g,ag,ah,ai,v,aj,j,ak,al,am,an,ao,ap,aq,w int32
var k,ar,as,at,au,av,l,aw int32
_=au
d=0
*_u8(a,uint32(l5))=uint8(d)
if l0==d{goto j
}
x= *_i32(a,uint32(l0)+12)
b=x
k:if l12==0{goto d
}
y= *_i32(a,uint32(l7))
if y!=0{goto d
}
if b==0{goto d
}
z=int32(*_u8(a,uint32(l2)))
if z!=0{goto d
}
n=0
Fn10898(m,n,2,9073405,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d:o=0
B=Fn18031(m,l1,l0,o,o,l12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto f
}
D=m.G0
c=D-32
m.G0=c
E=int32(*_u8(a,uint32(l2)))
if E==1{goto l
}
K= *_i32(a,uint32(l7))
if K==b{e=d
goto c
}
q=1
h=Fn11470(m,q,b+q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i= *_i32(a,uint32(l7))
if i==0{goto m
}
if uint32(i)<uint32(b){goto n
}
*_i32(a,uint32(c)+20)=b
*_i32(a,uint32(c)+16)=i
Fn10898(m,0,2,8844585,c+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if b!=0{goto o
}
p: *_i32(a,uint32(l6))=h
*_i32(a,uint32(l7))=b
T=1
*_u8(a,uint32(l8))=uint8(T)
e=d
c:m.G0=c+32
if e== -1{l= -1
goto e
}
U=int32(*_u8(a,uint32(l2)+2))
if U==0{goto q
}
r:W= *_i32(a,uint32(l2)+12)
X=Fn18045(m,l1,W,l10,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if 0<X{goto g
}
s=0
Fn10898(m,s,2,9059765,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return-1
j:b=0
goto k
a:return 0
f:Fn492(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
return-1
l:F= *_i32(a,uint32(l2)+16)
G= *_i32(a,uint32(l7))
H=Fn18045(m,l1,F,G,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<H{e=d
goto c
}
p=0
Fn10898(m,p,2,9063000,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e= -1
goto c
m: *_i32(a,uint32(l6))=h
*_i32(a,uint32(l7))=b
N=1
*_u8(a,uint32(l8))=uint8(N)
e=d
goto c
n: *_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c))=i
Fn10898(m,0,2,9427135,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
r= *_i32(a,uint32(l7))
if r!=0{goto s
}
t: *_i32(a,uint32(l6))=h
*_i32(a,uint32(l7))=b
Q=1
*_u8(a,uint32(l8))=uint8(Q)
e=d
goto c
s:P= *_i32(a,uint32(l6))
base.MemoryCopy(m,h,P,r)
goto t
o:S= *_i32(a,uint32(l6))
base.MemoryCopy(m,h,S,b)
goto p
e:return l
b:f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l4))
if g<f{goto u
}
if g<=f{goto h
}
an=Fn18043(m,l1,g)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto h
}
Fn492(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h:aq= *_i32(a,uint32(l3))
w=aq
v:k=0
ar= *_i32(a,uint32(l6))
as=Fn18031(m,l1,k,w,ar,l12)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto f
}
if l11&2==0{l=k
goto e
}
au=Fn18044(m,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
l=k
goto e
g:if l9==0{goto b
}
if l10<=0{goto b
}
if l12!=0{goto b
}
aa=int32(*_u8(a,uint32(l2)))
if aa==0{goto w
}
ac= *_i32(a,uint32(l2)+12)
ad=Fn18045(m,l1,ac,l10,l9)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if 0<ad{goto b
}
u=0
Fn10898(m,u,2,9060187,u)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return-1
q:if l12==0{goto g
}
V=int32(*_u8(a,uint32(l2)+3))
if V!=1{goto b
}
goto r
w:t=0
Fn10898(m,t,2,9319956,t)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
u:if l11&4==0{goto i
}
ag=Fn18043(m,l1,g)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto i
}
Fn492(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
v=0
Fn10898(m,v,2,8776105,v)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return-1
i:j=Fn11462(m,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if f!=0{goto x
}
y:if g!=0{goto z
}
A: *_i32(a,uint32(l4))=f
*_i32(a,uint32(l3))=j
am=1
*_u8(a,uint32(l5))=uint8(am)
w=j
goto v
x:base.MemoryFill(m,j,int32(0),f)
goto y
z:al= *_i32(a,uint32(l3))
base.MemoryCopy(m,j,al,g)
goto A
}
func Fn762(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,x,b,e,y,z,A,B,l,C,D,E,c,F,G,H int32
var I,J,K,f,L,N,O,n,P,o,p,g,Q,h,R,S int32
var q,T,r,s,i,U,j,V,t,W,X,Y,Z,u int32
var d,v,aa,ab,w,ac int64
k=0
d=0
x=m.G0
b=x-192
m.G0=b
*_i64(a,uint32(b)+176)=d
*_i64(a,uint32(b)+168)=d
*_i64(a,uint32(b)+160)=d
*_i64(a,uint32(b)+152)=d
*_i64(a,uint32(b)+144)=d
*_i64(a,uint32(b)+136)=d
*_i32(a,uint32(b)+128)=k
*_i64(a,uint32(b)+120)=d
*_i64(a,uint32(b)+112)=d
*_i64(a,uint32(b)+104)=d
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i32(a,uint32(b)+56)=k
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)= -1
e= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+20))=b+32
*_i32(a,uint32(b+16))=b+40
*_i32(a,uint32(b)+12)=b- -64
*_i32(a,uint32(b)+8)=b+112
*_i32(a,uint32(b)+4)=b+136
*_i32(a,uint32(b))=b+188
z=Fn11538(m,y,8784395,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
B=int32(*_u8(a,uint32(e-72)))
if B==0{goto c
}
D= *_i32(a,uint32(b)+188)
E= *_i32(a,uint32(D)+16)
if E==0{goto b
}
c=Fn11470(m,1,76)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(c)+72)=e-36
G= *_i32(a,uint32(e-68))
H= *_i32(a,uint32(b)+188)
I= *_i32(a,uint32(b)+32)
J=Fn23090(m,G,H+20,I,1,c,0,365,366)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto d
}
Fn11415(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:Fn11603(m,b+112)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn11603(m,b+40)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
u=2
e: *_i32(a,uint32(l1)+8)=u
m.G0=b+192
return
a:return
c:l=0
Fn13876(m,l,9048417,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
d:f= *_i32(a,uint32(b)+188)
L=int32(*_u8(a,uint32(f)+4))
if L&64==0{goto f
}
g: *_i32(a,uint32(c)+4)=f
v= *_i64(a,uint32(b)+112)
*_i64(a,uint32(c)+32)=v
aa= *_i64(a,uint32(b)+120)
*_i64(a,uint32(c)+40)=aa
O= *_i32(a,uint32(b)+128)
*_i32(a,uint32(c)+48)=O
if base.I32_wrap_i64(v)==28090144{goto h
}
i:g= *_i32(a,uint32(c)+44)
if g!=0{goto j
}
k:h= *_i32(a,uint32(c)+48)
if h!=0{goto l
}
m:S= *_i32(a,uint32(b)+56)
*_i32(a,uint32(c)+68)=S
ab= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+60)=ab
w= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+52)=w
if base.I32_wrap_i64(w)==28090144{goto n
}
o:i= *_i32(a,uint32(c)+64)
if i!=0{goto p
}
q:j= *_i32(a,uint32(c)+68)
if j!=0{goto r
}
s:ac= *_i64(a,uint32(b)+32)
*_u32(a,uint32(c)+8)=uint32(ac)
t=e+ -64
W= *_i32(a,uint32(t))
*_i32(a,uint32(t))=c
*_i32(a,uint32(c))=W
u=3
goto e
f:N= *_i32(a,uint32(f))
*_i32(a,uint32(f))=N+1
goto g
h:n=Fn11446(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
o=c+32
p= *_i32(a,uint32(o))
base.MemoryCopy(m,n,p,int32(156))
*_i32(a,uint32(p)+8)=0
*_i32(a,uint32(o))=n
goto i
j:Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto k
l:R= *_i32(a,uint32(h))
*_i32(a,uint32(h))=R+1
goto m
n:q=Fn11446(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
r=c+52
s= *_i32(a,uint32(r))
base.MemoryCopy(m,q,s,int32(156))
*_i32(a,uint32(s)+8)=0
*_i32(a,uint32(r))=q
goto o
p:U= *_i32(a,uint32(i))
*_i32(a,uint32(i))=U+1
goto q
r:V= *_i32(a,uint32(j))
*_i32(a,uint32(j))=V+1
goto s
}
func Fn770(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,d,b,p,B,C,D,E,q,g,F,r,G,H,s int32
var I,t,J,h,K,u,e,k,l,L,N,i,n,c,O,v int32
var P,w,x,Q,j,R,y,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,f,af,ag,ah,ai,aj,ak,al,o,am,an,ao int32
var ap,aq,ar int32
_,_=Y,aa
z=m.G0
A=m.G4
if z-A<65536{goto g
}
d=m.G0
b=d+ -64
m.G0=b
p=8749315
*_i32(a,uint32(b)+60)=p
*_i32(a,uint32(b)+56)=p
B= *_i32(a,uint32(l0)+28)
C= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(b)+20)=C
*_i32(a,uint32(d+-32))=d+ -8
*_i32(a,uint32(d+-28))=d+ -16
*_i32(a,uint32(b)+16)=d+ -20
*_i32(a,uint32(b)+24)=d+ -4
*_i32(a,uint32(b)+28)=d+ -12
D=Fn11538(m,B,8689342,d+-48)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto b
}
q= *_i32(a,uint32(l0)+16)
g=q-72
F=int32(*_u8(a,uint32(g)))
if F==0{goto h
}
H= *_i32(a,uint32(b)+44)
s= *_i32(a,uint32(H))
I=int32(*_u8(a,uint32(s-72)))
if I==0{goto i
}
h= *_i32(a,uint32(b)+56)
K= *_i32(a,uint32(b)+60)
u=68
e= *_i32(a,uint32(s-u))
k=q-u
l= *_i32(a,uint32(k))
if e==l{goto j
}
if h!=0{goto k
}
i=0
l:n=i+53
c=Fn22859(m,base.I64_extend_i32_u(n))
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if c==0{goto m
}
if n!=0{goto n
}
o:w=c+52
*_i32(a,uint32(c)+4)=w
if i!=0{goto p
}
q:x=Fn22927(m,e,e,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j=Fn22927(m,e,l,K)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(c)+24)=l
*_i32(a,uint32(c))=e
*_i32(a,uint32(c)+28)=j
y=0
*_i32(a,uint32(c)+44)=y
*_i32(a,uint32(c)+20)=1
if j==y{goto d
}
if x==0{goto d
}
S=int32(*_u8(a,uint32(x)+8))
if S==0{goto r
}
Fn22926(m,e,1,8901817,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d:U= *(*int32)(unsafe.Add(a,_consts[2]))
if U!=0{goto s
}
t:ac= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[ac].(func(*base.Module,int32))(m,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=0
c:if f!=0{goto e
}
aj= *_i32(a,uint32(k))
ak=Fn23098(m,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
o=ak
u:switch o{case 0:goto v
default:case 5:goto w
case 6:goto x
}
ao= *_i32(a,uint32(k))
ap=Fn22924(m,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b))=ap
Fn743(m,g,o,8629281,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
b:m.G0=b- -64
return
g:base.Wasm_trap_unreachable()
for{}
a:return
h:r=0
Fn13876(m,r,9048417,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:t=0
Fn13876(m,t,9048417,t)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
v: *_i32(a,uint32(l1)+8)=3
goto b
x:Fn743(m,g,6,9067538,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto f
w:Fn743(m,g,5,8398447,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto f
j:Fn22926(m,e,1,8517882,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=0
goto c
k:N=Fn37997(m,h)
a=m.M
i=N&1073741823
goto l
m:v=7
*_i32(a,uint32(e)+64)=v
Fn22921(m,e,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f=0
goto c
n:base.MemoryFill(m,c,int32(0),n)
goto o
p:base.MemoryCopy(m,w,h,i)
goto q
r:ae= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=ae+1
f=c
goto c
s:V= *(*int32)(unsafe.Add(a,_consts[4]))
W=m.T0[V].(func(*base.Module,int32)int32)(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=28166848
Z= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=Z-W
aa=28166884
ab= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=ab-1
goto t
e:af=Fn22933(m,f,-1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto e
}
ah=Fn22967(m,f)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
o=ah
goto u
}
func Fn1216(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,X,b,r,Y,s,Z,t,aa,u,v,w,x,ab,g,ac int32
var ad,y,ae,af,e,z,ag,ah,ai,A,B,aj,C,D,ak,al int32
var am,E,c,an,ao,ap,F,aq,ar,as,at,au,av,aw,ax,ay int32
var az,aA,aB,aC,f,aD,G,aE,aF,H,aG,I,aH,J,K,h int32
var aI,L,n,i,aJ,N,aK,O,P,aL,j,Q,aM,aN,o,aO int32
var R,S,aP,T,aQ,aR,aS,aT,U,aU,aV,aW,aX,aY int32
var V,p,aZ,W,k,q,d,a0,a1,a2 int64
_,_,_,_=ar,aD,aQ,aU
l=0
V=0
X=m.G0
b=X-80
m.G0=b
*_i32(a,uint32(b)+56)=l
r=1
Y= *_i32(a,uint32(l0)+28)
if Y!=r{goto i
}
t=l0+48
aa=int32(*_u8(a,uint32(l0)+56))
if aa==7{goto j
}
u=t
v=1
w=9
x=6
k:Fn11503(m,w,v,0,x,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f:m.G0=b+80
return
j:g= *_i32(a,uint32(t))
ac= *_i32(a,uint32(g)+24)
if ac==0{goto l
}
y= *_i32(a,uint32(g)+20)
if y==0{goto m
}
ae= *_i32(a,uint32(g)+8)
af= *_i32(a,uint32(g)+16)
e=af
z=y
p=V
n:ag=int32(*_u8(a,uint32(e+8)))
if ag!=0{goto o
}
q=p
p:F=z-1
if F!=0{e=e+(32-ae<<2&16)
z=F
p=q
goto n
}
d=q
q:aq= *(*int32)(unsafe.Add(a,_consts[7]))
ar=Fn11547(m,l1,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn13254(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=at
if base.I32_wrap_i64(d&1)!=0{goto r
}
s:if d&2!=0{goto t
}
u:if d&4!=0{goto v
}
w:if d&8!=0{goto x
}
y:az= *(*int32)(unsafe.Add(a,_consts[7]))
aA= *_i32(a,uint32(l1))
Fn11631(m,az,aA,8561775,7,b+48)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l1))
f=aC-8
aD=27970664
G=0
aE=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
if aE&4!=0{goto z
}
I= *(*int32)(unsafe.Add(a,_consts[9]))
aH= *(*int32)(unsafe.Add(a,_consts[10]))
J= *_i32(a,uint32(I+(aH|base.I32_wrap_i64(d))<<2))
if J== -1{n=G
goto e
}
K=J
A:h=K+I
a1= *_i64(a,uint32(h)+16)
if a1!=d{goto g
}
aI= *_i32(a,uint32(h)+24)
if aI!=0{goto g
}
i=h
h:if i!=0{goto B
}
N=Fn24442(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(f))=N
O= *_i32(a,uint32(b)+48)
P= *_i32(a,uint32(O)+20)
if P!=0{goto C
}
T=N
D: *_i32(a,uint32(b)+72)=13
*_i32(a,uint32(b)+64)=T
aQ=Fn13300(m,27970664,d,b- -64)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
E:Fn13803(m,b+48)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto f
i:s=1
Fn11502(m,s,s)
a=m.M
Z=m.ExcPending
if Z==0{u=l
v=l
w=r
x=0
goto k
}
a:return
c:Fn13803(m,b+48)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto f
l:Fn11516(m,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto c
m:d=V
goto q
o:aZ=Fn13638(m,e,b- -64)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u8(a,uint32(b)+64))
if ai==1{goto F
}
W=aZ-2
if uint64(W)<=4{goto G
}
Fn11511(m,1,8540121,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto c
F:A=int32(*_u8(a,uint32(e)+8))
if A==10{goto H
}
C=e
D=A
I:switch D&255-2{case 0:goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
case 7:goto Q
case 8,9,13,15:goto R
case 10:goto S
case 11:goto T
case 12:goto U
case 14:goto V
case 16:goto W
case 17:goto X
default:E=8793884
}
Y:c=E
b: *_i32(a,uint32(b)+32)=c
Fn11510(m,1,8754158,b+32)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto c
W:E=8787396
goto Y
K:c=8879606
goto b
J:c=8905609
goto b
R:base.Wasm_trap_unreachable()
for{}
X:c=8524527
goto b
V:c=9023364
goto b
U:c=9017202
goto b
O:c=8423666
goto b
T:c=8952703
goto b
S:c=8952984
goto b
Q:c=8987399
goto b
N:c=8850815
goto b
M:c=8524692
goto b
L:c=8482294
goto b
P:ak= *_i32(a,uint32(C))
al= *_i32(a,uint32(ak)+16)
am= *_i32(a,uint32(al)+4)
c=am+20
goto b
H:B= *_i32(a,uint32(e))
aj=int32(*_u8(a,uint32(B)+16))
C=B+8
D=aj
goto I
d:q=p|k
goto p
Z:k=2
goto d
G:switch base.I32_wrap_i64(W)-1{case 0:k=1
goto d
case 1:goto Z
case 2:goto aa
case 3:goto ab
default:}
Fn11511(m,1,8967177,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto c
ab:k=8
goto d
aa:k=4
goto d
r:Fn11565(m,b+48,3)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto s
t:Fn11565(m,b+48,4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto u
v:Fn11565(m,b+48,5)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto w
x:Fn11565(m,b+48,6)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto y
ac:if uint32(o)<=5{goto ad
}
U=8707889
ae: *_i32(a,uint32(b))=U
aU=Fn11991(m,0,0,8627595,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(f))
Fn24445(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto c
e:i=n
goto h
z:a0=int64(*(*uint32)(unsafe.Add(a,_consts[11])))
if uint64(d)<uint64(a0){goto af
}
ag:i=0
goto h
af:aF= *(*int32)(unsafe.Add(a,_consts[9]))
H=aF+base.I32_wrap_i64(d)<<4
aG=int32(*_u8(a,uint32(H)+8))
if aG!=0{n=H
goto e
}
goto ag
ah:n=G
goto e
g:L= *_i32(a,uint32(h)+12)
if L!= -1{K=L
goto A
}
goto ah
B:aJ= *_i32(a,uint32(i))
*_i32(a,uint32(f))=aJ
goto E
C:aL= *_i32(a,uint32(O)+16)
j=aL
Q=P<<4
ai:aM=int32(*_u8(a,uint32(j+8)))
if aM!=0{goto aj
}
ak:R=16
S=Q-R
if S!=0{j=j+R
Q=S
goto ai
}
aP= *_i32(a,uint32(f))
T=aP
goto D
aj:aN= *_i32(a,uint32(f))
a2= *_i64(a,uint32(j))
*_i64(a,uint32(b)+16)=a2
o=Fn24444(m,aN,1,b+16)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if o!=0{goto ac
}
goto ak
ad:aT= *_i32(a,uint32(o<<2)+uint32(_consts[12]))
U=aT
goto ae
}
func Fn1547(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,au,bh,c,bi,av,y,bj,aw,d,O,z,i,P,ax,bk int32
var bl,ay,bm,j,az,Q,aA,R,S,aB,bn,aC,A,aD,g,bo int32
var T,B,k,U,aE,bp,bq,aF,br,l,aG,V,aH,W,X,aI int32
var bs,aJ,C,aK,aL,bt,bu,bv,b,bw,bx,by,bz,Y,bA,bB int32
var bC,aM,bD,D,f,bE,bF,Z,aa,bG,bH,bI,bJ,bK,bL,ab int32
var E,n,ac,aN,bM,bN,aO,bO,o,aP,aQ,e,bP,ad,F,p int32
var ae,aR,bQ,bR,aS,bS,q,aT,af,aU,ag,ah,aV,bT,aW,G int32
var bU,aX,ai,aY,aZ,r,a0,H,bV,a1,s,aj,I,t,ak,a2 int32
var bW,bX,a3,bY,u,a4,al,a5,am,an,a6,bZ,a7,J,a8,h int32
var b0,ao,K,v,ap,a9,b1,b2,ba,b3,w,bb,aq,bc,ar,as int32
var bd,b4,be,L,b5,b6,b7,b8,at,b9,ca,bf,cb,cc,N,cd int32
var ce,cf,cg,ch,ci,bg int32
var cj,ck,cl int64
_,_,_=bK,cb,ch
x=0
if l0==x{c=x
goto r
}
au= *_i32(a,uint32(l0))
if au==0{c=x
goto r
}
bh= *_i32(a,uint32(au))
c=bh
r:if c==0{goto z
}
if c==0{goto s
}
av= *_i32(a,uint32(c)+12)
if av==0{goto s
}
y=av
A:bj= *_i32(a,uint32(y)+4)
if bj==1{goto B
}
aw= *_i32(a,uint32(y)+24)
if aw!=0{y=aw
goto A
}
s:d=0
C:if d==0{goto i
}
O= *(*int32)(unsafe.Add(a,_consts[13]))
z=0
i= *_i32(a,uint32(d)+36)
if i==z{j=z
goto c
}
P= *_i32(a,uint32(i)+16)
if O==P{goto D
}
if P&1!=0{goto E
}
ax=P
F:if ax!=0{j=z
goto c
}
bk= *_i32(a,uint32(i)+8)
bl=Fn15581(m,bk,O)
a=m.M
if bl==0{j=z
goto c
}
ay=1
bm= *_i32(a,uint32(i)+16)
if bm!=0{j=ay
goto c
}
*_i32(a,uint32(i)+16)=O
j=ay
c:az=j
G:if az==0{goto t
}
Q= *_i32(a,uint32(d)+8)
aA=8835570
if Q==aA{goto H
}
if Q==0{goto I
}
R=Q
S=aA
J:aB=int32(*_u8(a,uint32(R)))
bn=int32(*_u8(a,uint32(S)))
if aB!=bn{goto K
}
aC=1
if aB!=0{R=R+aC
S=S+aC
goto J
}
A=1
j:if A==0{goto t
}
aD= *_i32(a,uint32(d)+12)
if aD!=0{goto L
}
M:aL= *_i32(a,uint32(d)+36)
bt= *_i32(a,uint32(aL)+12)
if bt==0{D=aL
goto k
}
bu= *_i32(a,uint32(l0)+4)
bv= *_i32(a,uint32(bu)+12)
b=Fn11439(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(b)+16)=26
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
bx=0
*_u8(a,uint32(b)+46)=uint8(bx)
cj= *(*int64)(unsafe.Add(a,_consts[14]))
*_i64(a,uint32(b)+20)=cj
ck= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(b)+28)=ck
cl= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(b)+36)=cl
by=int32(*(*uint16)(unsafe.Add(a,_consts[17])))
*_u16(a,uint32(b)+44)=uint16(by)
bz= *(*int32)(unsafe.Add(a,_consts[18]))
Y=Fn1571(m,bv+8,bz,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=int32(*_u8(a,uint32(b)+4))
if bB&64!=0{D=Y
goto k
}
bC= *_i32(a,uint32(b))
aM=bC-1
*_i32(a,uint32(b))=aM
if aM!=0{D=Y
goto k
}
Fn11415(m,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
D=Y
k:f=Fn15378(m,c,D,8941779,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if f==0{goto N
}
Z= *_i32(a,uint32(d)+12)
if Z==0{goto O
}
*_i32(a,uint32(Z)+28)=f
*_i32(a,uint32(f)+24)=Z
P: *_i32(a,uint32(f)+20)=d
*_i32(a,uint32(d)+12)=f
aa=f
Q:Fn1784(m,aa)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l1))
bI=Fn15368(m,c,bH+20)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=Fn15399(m,aa,bI)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
return 0
z:Fn1428(m,11,1)
a=m.M
bi=m.ExcPending
if bi==0{return-1
}
a:return 0
u:return bg
i:bg=0
goto u
B:d=y
goto C
t:ab= *(*int32)(unsafe.Add(a,_consts[19]))
E=0
n= *_i32(a,uint32(d)+36)
if n==E{o=E
goto d
}
ac= *_i32(a,uint32(n)+16)
if ab==ac{goto R
}
if ac&1!=0{goto S
}
aN=ac
T:if aN!=0{o=E
goto d
}
bM= *_i32(a,uint32(n)+8)
bN=Fn15581(m,bM,ab)
a=m.M
if bN==0{o=E
goto d
}
aO=1
bO= *_i32(a,uint32(n)+16)
if bO!=0{o=aO
goto d
}
*_i32(a,uint32(n)+16)=ab
o=aO
d:aP=o
U:if aP==0{bg=x
goto u
}
aQ= *_i32(a,uint32(c)+12)
if aQ!=0{goto V
}
W:r=0
X:if c==0{goto v
}
a0= *_i32(a,uint32(c)+12)
if a0==0{goto v
}
H=a0
Y:bV= *_i32(a,uint32(H)+4)
if bV==1{goto Z
}
a1= *_i32(a,uint32(H)+24)
if a1!=0{H=a1
goto Y
}
v:s=0
aa:if s==0{goto b
}
aj= *(*int32)(unsafe.Add(a,_consts[19]))
I=0
t= *_i32(a,uint32(s)+36)
if t==I{u=I
goto e
}
ak= *_i32(a,uint32(t)+16)
if aj==ak{goto ab
}
if ak&1!=0{goto ac
}
a2=ak
ad:if a2!=0{u=I
goto e
}
bW= *_i32(a,uint32(t)+8)
bX=Fn15581(m,bW,aj)
a=m.M
if bX==0{u=I
goto e
}
a3=1
bY= *_i32(a,uint32(t)+16)
if bY!=0{u=a3
goto e
}
*_i32(a,uint32(t)+16)=aj
u=a3
e:a4=u
ae:if a4==0{goto b
}
al= *_i32(a,uint32(s)+8)
a5=8792282
if al==a5{goto af
}
if al==0{goto ag
}
am=al
an=a5
ah:a6=int32(*_u8(a,uint32(am)))
bZ=int32(*_u8(a,uint32(an)))
if a6!=bZ{goto ai
}
a7=1
if a6!=0{am=am+a7
an=an+a7
goto ah
}
J=1
l:if J==0{goto b
}
a8= *_i32(a,uint32(s)+12)
if a8==0{goto b
}
h=a8
aj:b0= *_i32(a,uint32(h)+4)
if b0!=1{goto m
}
ao= *(*int32)(unsafe.Add(a,_consts[19]))
K=0
v= *_i32(a,uint32(h)+36)
if v==K{w=K
goto f
}
ap= *_i32(a,uint32(v)+16)
if ao==ap{goto ak
}
if ap&1!=0{goto al
}
a9=ap
am:if a9!=0{w=K
goto f
}
b1= *_i32(a,uint32(v)+8)
b2=Fn15581(m,b1,ao)
a=m.M
if b2==0{w=K
goto f
}
ba=1
b3= *_i32(a,uint32(v)+16)
if b3!=0{w=ba
goto f
}
*_i32(a,uint32(v)+16)=ao
w=ba
f:bb=w
an:if bb==0{goto m
}
aq= *_i32(a,uint32(h)+8)
bc=9090332
if aq==bc{goto ao
}
if aq==0{goto ap
}
ar=aq
as=bc
aq:bd=int32(*_u8(a,uint32(ar)))
b4=int32(*_u8(a,uint32(as)))
if bd!=b4{goto ar
}
be=1
if bd!=0{ar=ar+be
as=as+be
goto aq
}
L=1
n:if L==0{goto m
}
if r!=0{N=r
goto o
}
b5= *_i32(a,uint32(l0)+4)
b6= *_i32(a,uint32(b5)+12)
b7=Fn1570(m,b6+8)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
at=Fn15378(m,c,b7,8941779,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if at!=0{goto as
}
Fn1428(m,11,1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
return-1
D:az=1
goto G
E:ax=0
goto F
H:A=1
goto j
I:A=0
goto j
K:A=0
goto j
L:g=aD
at:bo= *_i32(a,uint32(g)+4)
if bo!=1{goto w
}
T= *(*int32)(unsafe.Add(a,_consts[13]))
B=0
k= *_i32(a,uint32(g)+36)
if k==B{l=B
goto g
}
U= *_i32(a,uint32(k)+16)
if T==U{goto au
}
if U&1!=0{goto av
}
aE=U
aw:if aE!=0{l=B
goto g
}
bp= *_i32(a,uint32(k)+8)
bq=Fn15581(m,bp,T)
a=m.M
if bq==0{l=B
goto g
}
aF=1
br= *_i32(a,uint32(k)+16)
if br!=0{l=aF
goto g
}
*_i32(a,uint32(k)+16)=T
l=aF
g:aG=l
ax:if aG==0{goto w
}
V= *_i32(a,uint32(g)+8)
aH=8941779
if V==aH{goto ay
}
if V==0{goto az
}
W=V
X=aH
aA:aI=int32(*_u8(a,uint32(W)))
bs=int32(*_u8(a,uint32(X)))
if aI!=bs{goto aB
}
aJ=1
if aI!=0{W=W+aJ
X=X+aJ
goto aA
}
C=1
p:if C!=0{aa=g
goto Q
}
w:aK= *_i32(a,uint32(g)+24)
if aK!=0{g=aK
goto at
}
goto M
au:aG=1
goto ax
av:aE=0
goto aw
ay:C=1
goto p
az:C=0
goto p
aB:C=0
goto p
N:Fn1428(m,11,1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
return-1
O: *_i32(a,uint32(d)+16)=f
goto P
R:aP=1
goto U
S:aN=0
goto T
V:e=aQ
x:bP= *_i32(a,uint32(e)+4)
if bP!=1{goto y
}
ad= *(*int32)(unsafe.Add(a,_consts[19]))
F=0
p= *_i32(a,uint32(e)+36)
if p==F{q=F
goto h
}
ae= *_i32(a,uint32(p)+16)
if ad==ae{goto aC
}
if ae&1!=0{goto aD
}
aR=ae
aE:if aR!=0{q=F
goto h
}
bQ= *_i32(a,uint32(p)+8)
bR=Fn15581(m,bQ,ad)
a=m.M
if bR==0{q=F
goto h
}
aS=1
bS= *_i32(a,uint32(p)+16)
if bS!=0{q=aS
goto h
}
*_i32(a,uint32(p)+16)=ad
q=aS
h:aT=q
aF:if aT!=0{goto aG
}
aH:bU= *_i32(a,uint32(e)+4)
if bU!=1{goto y
}
aX= *_i32(a,uint32(e)+12)
if aX!=0{e=aX
goto x
}
y:ai=e
aI:aY= *_i32(a,uint32(ai)+24)
if aY!=0{e=aY
goto x
}
aZ= *_i32(a,uint32(ai)+20)
if aZ!=0{ai=aZ
goto aI
}
goto W
aC:aT=1
goto aF
aD:aR=0
goto aE
aG:af= *_i32(a,uint32(e)+8)
aU=8941779
if af==aU{goto aJ
}
if af==0{goto aK
}
ag=af
ah=aU
aL:aV=int32(*_u8(a,uint32(ag)))
bT=int32(*_u8(a,uint32(ah)))
if aV!=bT{goto aM
}
aW=1
if aV!=0{ag=ag+aW
ah=ah+aW
goto aL
}
G=1
q:if G!=0{r=e
goto X
}
goto aH
aJ:G=1
goto q
aK:G=0
goto q
aM:G=0
goto q
o:Fn1784(m,N)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *_i32(a,uint32(l1))
cf=Fn15368(m,c,ce+20)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn15399(m,N,cf)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto i
as:cb=Fn15399(m,h,at)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
N=at
goto o
b:if r!=0{N=r
goto o
}
goto i
Z:s=H
goto aa
ab:a4=1
goto ae
ac:a2=0
goto ad
af:J=1
goto l
ag:J=0
goto l
ai:J=0
goto l
m:bf= *_i32(a,uint32(h)+24)
if bf!=0{h=bf
goto aj
}
goto b
ak:bb=1
goto an
al:a9=0
goto am
ao:L=1
goto n
ap:L=0
goto n
ar:L=0
goto n
}
func Fn1858(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var S,T,U,b,V,d,p,W,X,c,q,r,Y,Z,s,aa int32
var ab,ac,h,ad,ae,t,i,u,af,e,v,ag,w,x,y,ah int32
var ai,aj,j,ak,z,A,al,am,an,k,ao,B,C,l,D,E int32
var f,ap,F,G,aq,g,H,ar,I,J,K,as,at,au,n,av int32
var L,N,aw,ax,ay,o,az,O,P,Q,R,aA,aB,aC,aD,aE int32
var aF,aG,aH int32
var aI int64
S= *_i32(a,uint32(l0))
if S!=0{goto b
}
T= *_i32(a,uint32(l0)+4)
if T!=0{goto b
}
U= *_i32(a,uint32(l0)+8)
if U==0{goto k
}
b:b=28090392
V= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[21]))=V
d= *_i32(a,uint32(l0)+8)
if d==0{goto c
}
p= *_i32(a,uint32(d)+20)
if p==0{goto c
}
W= *_i32(a,uint32(d)+8)
X= *_i32(a,uint32(d)+16)
c=X
q=p
l:r=c+8
Y=int32(*_u8(a,uint32(r)))
if Y==0{goto d
}
Z=int32(*_u8(a,uint32(c+9)))
if Z==0{goto d
}
s= *(*int32)(unsafe.Add(a,_consts[21]))
aa= *(*int32)(unsafe.Add(a,_consts[22]))
if s==aa{goto m
}
h=s
n:aI= *_i64(a,uint32(c))
ad= *_i32(a,uint32(r))
*_i32(a,uint32(h)+8)=ad
*_i64(a,uint32(h))=aI
ae= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[21]))=ae+16
d:t=q-1
if t!=0{c=c+(32-W<<2&16)
q=t
goto l
}
c:i= *_i32(a,uint32(l0))
if i==0{goto e
}
u= *_i32(a,uint32(i)+20)
if u==0{goto e
}
af= *_i32(a,uint32(i)+16)
e=af
v=u<<5
o:ag=int32(*_u8(a,uint32(e+8)))
if ag==0{goto f
}
w= *_i32(a,uint32(e))
x= *_i32(a,uint32(w)+12)
if x!=0{goto p
}
q:z= *_i32(a,uint32(w)+16)
if z==0{goto f
}
A= *(*int32)(unsafe.Add(a,_consts[21]))
al= *(*int32)(unsafe.Add(a,_consts[22]))
if A==al{goto r
}
k=A
s: *_i32(a,uint32(k)+8)=776
*_i32(a,uint32(k))=z
ao= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[21]))=ao+16
f:B=32
C=v-B
if C!=0{e=e+B
v=C
goto o
}
e:l= *_i32(a,uint32(l0)+4)
if l==0{goto g
}
D= *_i32(a,uint32(l)+20)
if D==0{goto g
}
E= *_i32(a,uint32(l)+16)
f=E
t:ap=int32(*_u8(a,uint32(f)+8))
if ap==0{goto h
}
F= *_i32(a,uint32(f))
G= *_i32(a,uint32(F)+20)
if G==0{goto h
}
aq= *_i32(a,uint32(F)+16)
g=aq
H=G<<5
u:ar=int32(*_u8(a,uint32(g+8)))
if ar==0{goto i
}
I= *_i32(a,uint32(g))
J= *_i32(a,uint32(I)+12)
if J!=0{goto v
}
w:L= *_i32(a,uint32(I)+16)
if L==0{goto i
}
N= *(*int32)(unsafe.Add(a,_consts[21]))
aw= *(*int32)(unsafe.Add(a,_consts[22]))
if N==aw{goto x
}
o=N
y: *_i32(a,uint32(o)+8)=776
*_i32(a,uint32(o))=L
az= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[21]))=az+16
i:O=32
P=H-O
if P!=0{g=g+O
H=P
goto u
}
h:Q=f+32
if Q!=E+D<<5{f=Q
goto t
}
g:R= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(l2))=R
aA= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(l3))=(aA-R)>>4
aB= *_i32(a,uint32(l1)+24)
if aB!=0{goto j
}
aC= *_i32(a,uint32(l1)+16)
aD= *_i32(a,uint32(aC)+24)
if aD!=0{goto j
}
return 0
k:aG=Fn13542(m,l1,l2,l3)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
return aG
m:Fn13218(m,b)
a=m.M
ab=m.ExcPending
if ab==0{ac= *(*int32)(unsafe.Add(a,_consts[21]))
h=ac
goto n
}
a:return 0
p:y= *(*int32)(unsafe.Add(a,_consts[21]))
ah= *(*int32)(unsafe.Add(a,_consts[22]))
if y==ah{goto z
}
j=y
A: *_i32(a,uint32(j)+8)=776
*_i32(a,uint32(j))=x
ak= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[21]))=ak+16
goto q
z:Fn13218(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[21]))
j=aj
goto A
r:Fn13218(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *(*int32)(unsafe.Add(a,_consts[21]))
k=an
goto s
v:K= *(*int32)(unsafe.Add(a,_consts[21]))
as= *(*int32)(unsafe.Add(a,_consts[22]))
if K==as{goto B
}
n=K
C: *_i32(a,uint32(n)+8)=776
*_i32(a,uint32(n))=J
av= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[21]))=av+16
goto w
B:Fn13218(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *(*int32)(unsafe.Add(a,_consts[21]))
n=au
goto C
x:Fn13218(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *(*int32)(unsafe.Add(a,_consts[21]))
o=ay
goto y
j:aE=Fn13540(m,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
return aE
}
func Fn1864(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var y,X,e,p,Y,z,d,q,c,r,l,n,A,B,C,Z int32
var D,E,aa,b,ab,F,f,g,ac,G,ad,ae,H,s,af,h int32
var i,ag,I,ah,ai,aj,J,K,L,ak,al,N,am,O,P,Q int32
var t,an,o,ao,ap,aq,ar,u,v,R,as,w,at,au,av,aw int32
var ax,S,T,ay,x,az,j,k,aA,U,aB,aC,aD,aE,V,W int32
var aF float64
_=aw
y=0
X=m.G0
e=X-32
m.G0=e
if l1==y{goto f
}
p=Fn11465(m,l1,16,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
z=p+l1<<4
q=z
r=z-16
d=q
c=r
g:l=0
if l0==l{b=l
goto c
}
n= *_i32(a,uint32(l0)+20)
if n<=0{b=l
goto c
}
A=1
B=n-A
*_i32(a,uint32(l0)+20)=B
C= *_i32(a,uint32(l0)+28)
if n!=A{goto h
}
D=l
i: *_i32(a,uint32(l0)+16)=D
E=C+B<<2
aa= *_i32(a,uint32(E))
*_i32(a,uint32(E))=0
b=aa
c:ab= *_i32(a,uint32(b))
switch ab-1{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
default:}
x=Fn16151(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
j=Fn37997(m,x)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
U=k+20
if j!=0{goto n
}
o: *_i32(a,uint32(c))=k
aB=0
*_u8(a,uint32(j+U))=uint8(aB)
*_i32(a,uint32(d-8))=262
aC= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[aC].(func(*base.Module,int32))(m,x)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
b:Fn16142(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
V=c-16
if uint32(p)<=uint32(V){q=c
r=V
d=q
c=r
goto g
}
W=p
p:m.G0=e+32
return W
f:W=y
goto p
a:return 0
j:switch l2{case 0:goto q
case 1:goto r
default:goto b
}
l:aF= *_f64(a,uint32(b)+16)
*_f64(a,uint32(c))=aF
*_i32(a,uint32(d-8))=5
goto b
k:ae= *_i32(a,uint32(b)+8)
if ae!=0{goto s
}
H=2
t: *_i32(a,uint32(d-8))=H
goto b
m:F= *_i32(a,uint32(b)+24)
f=Fn37997(m,F)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
G=g+20
if f!=0{goto u
}
v: *_i32(a,uint32(c))=g
ad=0
*_u8(a,uint32(f+G))=uint8(ad)
*_i32(a,uint32(d-8))=262
goto b
h:Z= *_i32(a,uint32(C+n<<2-8))
D=Z
goto i
u:base.MemoryCopy(m,G,F,f)
goto v
s:H=3
goto t
r:J= *_i32(a,uint32(b)+4)
if J==0{goto d
}
K= *_i32(a,uint32(J))
if K<=0{goto d
}
L=Fn13257(m,K)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(c))=L
*_i32(a,uint32(d-8))=775
Fn13263(m,L)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
N= *_i32(a,uint32(b)+4)
am= *_i32(a,uint32(N))
if am<=0{goto b
}
O=0
P=N
Q=O
t=O
w:an= *_i32(a,uint32(P)+8)
o= *_i32(a,uint32(an+t))
ao= *_i32(a,uint32(o)+4)
if ao==18{goto x
}
m.T0[l4].(func(*base.Module,int32,int32,int32,int32))(m,o,e+16,l3,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
y:av= *_i32(a,uint32(c))
aw=Fn13302(m,av,e+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
S=Q+1
T= *_i32(a,uint32(b)+4)
ay= *_i32(a,uint32(T))
if S<ay{P=T
Q=S
t=t+4
goto w
}
goto b
q:s=Fn16151(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
h=Fn37997(m,s)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
I=i+20
if h!=0{goto z
}
A: *_i32(a,uint32(c))=i
ah=0
*_u8(a,uint32(h+I))=uint8(ah)
*_i32(a,uint32(d-8))=262
ai= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ai].(func(*base.Module,int32))(m,s)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
z:base.MemoryCopy(m,I,s,h)
goto A
d: *_i32(a,uint32(c))=23707240
*_i32(a,uint32(d-8))=7
goto b
x:ap= *_i32(a,uint32(o))
m.T0[l4].(func(*base.Module,int32,int32,int32,int32))(m,ap,e,l3,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(e))
u=ar-16
v=0
if u==v{w=v
goto e
}
R= *_i32(a,uint32(u))
if R==0{w=v
goto e
}
as= *_i32(a,uint32(R))
w=as
e:Fn1783(m,w,o,e+16,u)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto y
n:base.MemoryCopy(m,U,x,j)
goto o
}
func Fn1899(m*base.Module,l0 int32)int32{a:=m.M
var b,v,l,w,E,am,an,F,ao,n,G,H,ap,aq,i,I int32
var ar,o,x,y,J,as,at,K,au,f,L,N,av,aw,ax,ay int32
var az,aA,aB,aC,aD,r,c,aE,aF,aG,aH,aI,aJ,aK,aL,aM int32
var O,P,aN,Q,aO,j,R,aP,p,z,A,S,aQ,aR,T,aS int32
var g,U,V,W,aT,X,aU,aV,aW,aX,aY,aZ,s,d,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,Y,Z,a9,aa,ba,k,ab,bb,q int32
var B,C,ac,bc,bd,ad,be,h,ae,af,bf,t,ag,bg,u,ah int32
var ai,aj,ak,al,bh,D,bi,bj,bk,e int32
b=0
v= *(*int32)(unsafe.Add(a,_consts[19]))
l= *_i32(a,uint32(l0)+36)
if l==b{n=b
goto g
}
w= *_i32(a,uint32(l)+16)
if v==w{goto l
}
if w&1!=0{goto m
}
E=w
n:if E!=0{n=b
goto g
}
am= *_i32(a,uint32(l)+8)
an=Fn15581(m,am,v)
a=m.M
if an==0{n=b
goto g
}
F=1
ao= *_i32(a,uint32(l)+16)
if ao!=0{n=F
goto g
}
*_i32(a,uint32(l)+16)=v
n=F
g:G=n
o:if G==0{e=b
goto a
}
H= *_i32(a,uint32(l0)+8)
ap=Fn37990(m,H,8452663)
a=m.M
if ap!=0{goto p
}
q:i=0
I= *_i32(a,uint32(l0)+32)
if I==i{f=i
goto d
}
ar= *_i32(a,uint32(I)+4)
if ar!=13{f=i
goto d
}
o= *_i32(a,uint32(l0)+36)
if o==0{f=i
goto d
}
x= *_i32(a,uint32(o)+16)
y= *(*int32)(unsafe.Add(a,_consts[19]))
if x==y{goto r
}
if x&1!=0{goto s
}
J=x
t:if J!=0{f=i
goto d
}
as= *_i32(a,uint32(o)+8)
at=Fn15581(m,as,y)
a=m.M
if at==0{f=i
goto d
}
K=1
au= *_i32(a,uint32(o)+16)
if au!=0{f=K
goto d
}
*_i32(a,uint32(o)+16)=y
f=K
d:L=f
u:if L!=0{goto v
}
P=Fn15436(m,l0,8407486)
a=m.M
aN=m.ExcPending
if aN!=0{goto h
}
if P==0{goto i
}
Q=P
w:aO= *_i32(a,uint32(Q)+36)
if aO==0{e=b
goto a
}
i:j=0
R= *_i32(a,uint32(l0)+32)
if R==j{g=j
goto e
}
aP= *_i32(a,uint32(R)+4)
if aP!=13{g=j
goto e
}
p= *_i32(a,uint32(l0)+36)
if p==0{g=j
goto e
}
z= *_i32(a,uint32(p)+16)
A= *(*int32)(unsafe.Add(a,_consts[19]))
if z==A{goto x
}
if z&1!=0{goto y
}
S=z
z:if S!=0{g=j
goto e
}
aQ= *_i32(a,uint32(p)+8)
aR=Fn15581(m,aQ,A)
a=m.M
if aR==0{g=j
goto e
}
T=1
aS= *_i32(a,uint32(p)+16)
if aS!=0{g=T
goto e
}
*_i32(a,uint32(p)+16)=A
g=T
e:U=g
A:if U!=0{goto B
}
Z=Fn15436(m,l0,9065878)
a=m.M
a9=m.ExcPending
if a9!=0{goto h
}
if Z!=0{aa=Z
goto j
}
return 1
a:return e
l:G=1
goto o
m:E=0
goto n
C:k=0
ab= *_i32(a,uint32(l0)+32)
if ab==k{h=k
goto f
}
bb= *_i32(a,uint32(ab)+4)
if bb!=13{h=k
goto f
}
q= *_i32(a,uint32(l0)+36)
if q==0{h=k
goto f
}
B= *_i32(a,uint32(q)+16)
C= *(*int32)(unsafe.Add(a,_consts[19]))
if B==C{goto D
}
if B&1!=0{goto E
}
ac=B
F:if ac!=0{h=k
goto f
}
bc= *_i32(a,uint32(q)+8)
bd=Fn15581(m,bc,C)
a=m.M
if bd==0{h=k
goto f
}
ad=1
be= *_i32(a,uint32(q)+16)
if be!=0{h=ad
goto f
}
*_i32(a,uint32(q)+16)=C
h=ad
f:ae=h
G:if ae!=0{goto H
}
al=Fn15436(m,l0,8951219)
a=m.M
bh=m.ExcPending
if bh!=0{goto h
}
if al==0{e=b
goto a
}
D=al
I:bi= *_i32(a,uint32(D)+36)
if bi!=0{e=b
goto a
}
bj=Fn1311(m,D,8905609)
a=m.M
bk=m.ExcPending
if bk!=0{goto h
}
e=bj^1
goto a
p:aq=Fn37990(m,H,9153874)
a=m.M
if aq!=0{goto C
}
goto q
r:L=1
goto u
s:J=0
goto t
v:N= *_i32(a,uint32(l0)+44)
if N==0{goto i
}
av=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
aw=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
ax=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
ay=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
az=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
aA=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
aB=int32(*(*uint8)(unsafe.Add(a,_consts[30])))
aC=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
aD=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
r=N
J:c= *_i32(a,uint32(r)+8)
aE=int32(*_i8(a,uint32(c)))
if aE!=aD{goto b
}
aF=int32(*_i8(a,uint32(c)+1))
if aF!=aC{goto b
}
aG=int32(*_i8(a,uint32(c)+2))
if aG!=aB{goto b
}
aH=int32(*_i8(a,uint32(c)+3))
if aH!=aA{goto b
}
aI=int32(*_i8(a,uint32(c)+4))
if aI!=az{goto b
}
aJ=int32(*_i8(a,uint32(c)+5))
if aJ!=ay{goto b
}
aK=int32(*_i8(a,uint32(c)+6))
if aK!=ax{goto b
}
aL=int32(*_i8(a,uint32(c)+7))
if aL!=aw{goto b
}
aM=int32(*_i8(a,uint32(c)+8))
if aM==av{Q=r
goto w
}
b:O= *_i32(a,uint32(r)+24)
if O!=0{r=O
goto J
}
goto i
h:return 0
j:ba= *_i32(a,uint32(aa)+36)
return base.B2i32(ba!=0)
x:U=1
goto A
y:S=0
goto z
B:V=1
W= *_i32(a,uint32(l0)+44)
if W==0{e=V
goto a
}
aT=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
X=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
aU=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
aV=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
aW=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
aX=int32(*(*uint8)(unsafe.Add(a,_consts[30])))
aY=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
aZ=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
s=W
K:d= *_i32(a,uint32(s)+8)
a0=int32(*_i8(a,uint32(d)))
if a0!=X{goto c
}
a1=int32(*_i8(a,uint32(d)+1))
if a1!=aZ{goto c
}
a2=int32(*_i8(a,uint32(d)+2))
if a2!=aY{goto c
}
a3=int32(*_i8(a,uint32(d)+3))
if a3!=aX{goto c
}
a4=int32(*_i8(a,uint32(d)+4))
if a4!=aW{goto c
}
a5=int32(*_i8(a,uint32(d)+5))
if a5!=aV{goto c
}
a6=int32(*_i8(a,uint32(d)+6))
if a6!=aU{goto c
}
a7=int32(*_i8(a,uint32(d)+7))
if a7!=X{goto c
}
a8=int32(*_i8(a,uint32(d)+8))
if a8==aT{aa=s
goto j
}
c:Y= *_i32(a,uint32(s)+24)
if Y!=0{s=Y
goto K
}
e=V
goto a
D:ae=1
goto G
E:ac=0
goto F
H:af= *_i32(a,uint32(l0)+44)
if af==0{e=b
goto a
}
bf=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
t=af
L:ag= *_i32(a,uint32(t)+8)
bg=int32(*_i8(a,uint32(ag)))
if bf==bg{goto M
}
k:ak= *_i32(a,uint32(t)+24)
if ak!=0{t=ak
goto L
}
e=b
goto a
M:u=1
N:ah=int32(*_i8(a,uint32(u+ag)))
ai=int32(*_u8(a,uint32(u)+uint32(_consts[37])))
aj=int32(*_u8(a,uint32(ai)+uint32(_consts[24])))
if ai==0{goto O
}
if aj==ah{u=u+1
goto N
}
O:if aj==ah{D=t
goto I
}
goto k
goto k
}
func Fn2265(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var X,A,B,C,Y,h,i,Z,s,t,D,E,F,G,H,I int32
var b,u,aa,ab,j,v,ac,ad,w,x,J,ae,K,k,c,y int32
var af,L,l,n,o,p,q,r,ag,N,O,ah,ai,aj,P,ak int32
var Q,R,al,d,e,f,g,z,S,am,T,U,an,ao int32
var V,W int64
X=Fn37997(m,l6)
a=m.M
A= *_i32(a,uint32(l5)+4)
if A!=0{goto f
}
g: *(*int32)(unsafe.Add(a,_consts[38]))=71
h:W=0
*_i64(a,uint32(l7)+8)=W
*_i64(a,uint32(l7))=W
return-1
e:an=Fn2263(m,l0,l1,l2,b,u,l7)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
return an
c:if h<=0{goto h
}
b= *_i32(a,uint32(i-16))
u= *_i32(a,uint32(i-12))
aa= *_i32(a,uint32(l1)+56)
if uint32(aa)<=uint32(u){goto e
}
ab= *_i32(a,uint32(l4))
if ab==0{goto e
}
j=0
*_i32(a,uint32(l7))=j
v=int32(*_u16(a,uint32(l1)+32))
if b!= -2{goto i
}
k=j
j:c=int32(1)<<(uint(v)%32)
*_i32(a,uint32(l7)+12)=c
*_i32(a,uint32(l7)+8)=u
*_i32(a,uint32(l7)+4)=k
y=Fn11476(m,k,c,0)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if y==0{goto k
}
L=k<<(uint(v)%32)
if L!=0{goto l
}
m: *_i32(a,uint32(l7))=y
if b<0{T=0
goto n
}
l=l7+12
n=l7+8
o=l7+4
p=b
q=0
o:r= *_i32(a,uint32(l7))
ag= *_i32(a,uint32(l7)+4)
if uint32(ag)<=uint32(q){d=l
e=r
f=o
g=n
goto a
}
N=int32(*_u16(a,uint32(l1)+32))
if uint32(int32(base.Ui32(int32(-1))>>(uint(N)%32)))<uint32(p){d=l
e=r
f=o
g=n
goto a
}
O=p<<(uint(N)%32)
ah= *_i32(a,uint32(l4)+4)
ai=int32(*_u16(a,uint32(l1)+30))
if uint32(ah<<(uint(ai)%32))<uint32(int32(int64(O)+int64(c))){goto p
}
if c!=0{goto q
}
r:P=0
ak= *_i32(a,uint32(l3))
Q= *_i32(a,uint32(ak+p<<2))
if Q<P{U=P
goto s
}
R=q+1
if R!=10000{p=Q
q=R
goto o
}
al= *_i32(a,uint32(l7))
d=l
e=al
f=o
g=n
a:z=0
*_i32(a,uint32(f))=z
*(*int32)(unsafe.Add(a,_consts[38]))=28
*_i32(a,uint32(g))=z
*_i32(a,uint32(d))=z
S=e
t:Fn11415(m,S)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
*_i32(a,uint32(l7))=0
T= -1
n:U=T
s:return U
f:B=1
C=X+B
Y= *_i32(a,uint32(l5))
h=B
u:i=Y+h*136
Z=int32(*_u8(a,uint32(i-70)))
if Z==2{goto v
}
w:I=h+1
if uint32(I)<=uint32(A){h=I
goto u
}
goto g
v:if C==0{goto c
}
s=i-136
t=l6
D=C
x:E=int32(*_i8(a,uint32(t)))
F=int32(*_u16(a,uint32(s)))
if E==F{goto y
}
if F==E&255{goto c
}
goto w
y:G=1
H=D-G
if H!=0{s=s+2
t=t+G
D=H
goto x
}
goto c
k:V=0
*_i64(a,uint32(l7)+8)=V
*_i64(a,uint32(l7))=V
S=0
goto t
d: *(*int32)(unsafe.Add(a,_consts[38]))=28
d=l7+12
e=j
f=l7+4
g=l7+8
goto a
i:if b<0{goto d
}
ac= *_i32(a,uint32(l3)+4)
ad=int32(*_u16(a,uint32(l1)+30))
w=j
x=b
z:if 9999<uint32(w){goto d
}
if uint32(int32(uint32(ac<<(uint(ad)%32))>>2))<=uint32(x){goto d
}
J=w+1
ae= *_i32(a,uint32(l3))
K= *_i32(a,uint32(ae+x<<2))
if 0<=K{w=J
x=K
goto z
}
k=J
goto j
b:return 0
l:base.MemoryFill(m,y,int32(0),L)
goto m
p: *(*int32)(unsafe.Add(a,_consts[38]))=28
d=l
e=r
f=o
g=n
goto a
q:aj= *_i32(a,uint32(l4))
base.MemoryCopy(m,int32(int64(r)+int64(q<<(uint(v)%32))),int32(int64(aj)+int64(O)),c)
goto r
}
func Fn2932(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,c,p,j,d,q,e,r,s,t,f,u,g,v,w,k int32
var x,h,y,l,C,i,n,o,z,A,D,E,F,b,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar int32
B=m.G0
c=B-16
m.G0=c
p=56
j= *_i32(a,uint32(l1)+32)
d=int32(uint32(j)>>3)&63
if uint32(d)<uint32(p){q=p
}else{q=120
}
e=q-d
r=e<<3
s=r+j
*_i32(a,uint32(l1)+32)=s
t= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=t+int32(uint32(e)>>29)+base.B2i32(uint32(s)<uint32(r))
*_i32(a,uint32(c)+8)=j
*_i32(a,uint32(c)+12)=t
f=64-d
if uint32(f)<=uint32(e){u=l1+40
if f!=0{base.MemoryCopy(m,u+d,int32(21276864),f)
}else{}
Fn2931(m,l1,u)
a=m.M
if uint32(d^127)<uint32(e){g=f
for{Fn2931(m,l1,g+21276864)
a=m.M
v=g- -64
if uint32(g+127)<uint32(e){g=v
continue
}
break
break
}
w=v
}else{w=f
}
k=w
x=0
}else{k=0
x=d
}
h=l1+40
y=e-k
if y!=0{base.MemoryCopy(m,x+h,k+21276864,y)
}else{}
l= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=l- -64
C= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=C+base.B2i32(4294967231<uint32(l))
i=int32(uint32(l)>>3)&63
if 56<=uint32(i){n=64-i
if n!=0{base.MemoryCopy(m,i+h,c+8,n)
}else{}
Fn2931(m,l1,h)
a=m.M
o=n
z=0
}else{o=0
z=i
}
A=8-o
if A!=0{base.MemoryCopy(m,z+h,c+8+o,A)
}else{}
D=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+3)=uint8(D)
E=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(E)
F= *_i32(a,uint32(l1))
b=8
G=int32(uint32(F)>>(uint(b)%32))
*_u8(a,uint32(l0)+1)=uint8(G)
H= *_i32(a,uint32(l1))
*_u8(a,uint32(l0))=uint8(H)
I=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+7)=uint8(I)
J=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+6)=uint8(J)
K= *_i32(a,uint32(l1)+4)
L=int32(uint32(K)>>(uint(b)%32))
*_u8(a,uint32(l0)+5)=uint8(L)
N= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+4)=uint8(N)
O=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+11)=uint8(O)
P=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(P)
Q= *_i32(a,uint32(l1)+8)
R=int32(uint32(Q)>>(uint(b)%32))
*_u8(a,uint32(l0)+9)=uint8(R)
S= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+8)=uint8(S)
T=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+15)=uint8(T)
U=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+14)=uint8(U)
V= *_i32(a,uint32(l1)+12)
W=int32(uint32(V)>>(uint(b)%32))
*_u8(a,uint32(l0)+13)=uint8(W)
X= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+12)=uint8(X)
Y=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+19)=uint8(Y)
Z=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+18)=uint8(Z)
aa= *_i32(a,uint32(l1)+16)
ab=int32(uint32(aa)>>(uint(b)%32))
*_u8(a,uint32(l0)+17)=uint8(ab)
ac= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+16)=uint8(ac)
ad=int32(*_u8(a,uint32(l1)+23))
*_u8(a,uint32(l0)+23)=uint8(ad)
ae=int32(*_u16(a,uint32(l1)+22))
*_u8(a,uint32(l0)+22)=uint8(ae)
af= *_i32(a,uint32(l1)+20)
ag=int32(uint32(af)>>(uint(b)%32))
*_u8(a,uint32(l0)+21)=uint8(ag)
ah= *_i32(a,uint32(l1)+20)
*_u8(a,uint32(l0)+20)=uint8(ah)
ai=int32(*_u8(a,uint32(l1)+27))
*_u8(a,uint32(l0)+27)=uint8(ai)
aj=int32(*_u16(a,uint32(l1)+26))
*_u8(a,uint32(l0)+26)=uint8(aj)
ak= *_i32(a,uint32(l1)+24)
al=int32(uint32(ak)>>(uint(b)%32))
*_u8(a,uint32(l0)+25)=uint8(al)
am= *_i32(a,uint32(l1)+24)
*_u8(a,uint32(l0)+24)=uint8(am)
an=int32(*_u8(a,uint32(l1)+31))
*_u8(a,uint32(l0)+31)=uint8(an)
ao=int32(*_u16(a,uint32(l1)+30))
*_u8(a,uint32(l0)+30)=uint8(ao)
ap= *_i32(a,uint32(l1)+28)
aq=int32(uint32(ap)>>(uint(b)%32))
*_u8(a,uint32(l0)+29)=uint8(aq)
ar= *_i32(a,uint32(l1)+28)
*_u8(a,uint32(l0)+28)=uint8(ar)
base.MemoryFill(m,l1,int32(0),int32(104))
m.G0=c+16
return
}
func Fn2942(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,c,r,f,d,s,e,t,u,h,v,w,i,g,x,j int32
var y,z,n,A,k,B,o,F,l,p,q,C,D,G,H,I int32
var b,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap int32
E=m.G0
c=E-16
m.G0=c
r=56
f= *_i32(a,uint32(l1)+32)
d=int32(uint32(f)>>3)&63
if uint32(d)<uint32(r){s=r
}else{s=120
}
e=s-d
t=e<<3
u=t+f
*_i32(a,uint32(l1)+32)=u
h= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=h+int32(uint32(e)>>29)+base.B2i32(uint32(u)<uint32(t))
v=16
w= -16711936
i=8
*_i32(a,uint32(c)+12)=int32(uint32((f^base.I32_rotr(f,v))&w)>>(uint(i)%32))^base.I32_rotr(f,i)
*_i32(a,uint32(c)+8)=int32(uint32((h^base.I32_rotr(h,v))&w)>>(uint(i)%32))^base.I32_rotr(h,i)
g=64-d
if uint32(g)<=uint32(e){x=l1+40
if g!=0{base.MemoryCopy(m,x+d,int32(21277552),g)
}else{}
Fn2939(m,l1,x)
a=m.M
if uint32(d^127)<uint32(e){j=g
for{Fn2939(m,l1,j+21277552)
a=m.M
y=j- -64
if uint32(j+127)<uint32(e){j=y
continue
}
break
break
}
z=y
}else{z=g
}
n=z
A=0
}else{n=0
A=d
}
k=l1+40
B=e-n
if B!=0{base.MemoryCopy(m,A+k,n+21277552,B)
}else{}
o= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=o- -64
F= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=F+base.B2i32(4294967231<uint32(o))
l=int32(uint32(o)>>3)&63
if 56<=uint32(l){p=64-l
if p!=0{base.MemoryCopy(m,l+k,c+8,p)
}else{}
Fn2939(m,l1,k)
a=m.M
q=p
C=0
}else{q=0
C=l
}
D=8-q
if D!=0{base.MemoryCopy(m,C+k,c+8+q,D)
}else{}
G=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0))=uint8(G)
H=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+1)=uint8(H)
I= *_i32(a,uint32(l1))
b=8
J=int32(uint32(I)>>(uint(b)%32))
*_u8(a,uint32(l0)+2)=uint8(J)
K= *_i32(a,uint32(l1))
*_u8(a,uint32(l0)+3)=uint8(K)
L=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+4)=uint8(L)
N=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+5)=uint8(N)
O= *_i32(a,uint32(l1)+4)
P=int32(uint32(O)>>(uint(b)%32))
*_u8(a,uint32(l0)+6)=uint8(P)
Q= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+7)=uint8(Q)
R=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+8)=uint8(R)
S=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+9)=uint8(S)
T= *_i32(a,uint32(l1)+8)
U=int32(uint32(T)>>(uint(b)%32))
*_u8(a,uint32(l0)+10)=uint8(U)
V= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+11)=uint8(V)
W=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+12)=uint8(W)
X=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+13)=uint8(X)
Y= *_i32(a,uint32(l1)+12)
Z=int32(uint32(Y)>>(uint(b)%32))
*_u8(a,uint32(l0)+14)=uint8(Z)
aa= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+15)=uint8(aa)
ab=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+16)=uint8(ab)
ac=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+17)=uint8(ac)
ad= *_i32(a,uint32(l1)+16)
ae=int32(uint32(ad)>>(uint(b)%32))
*_u8(a,uint32(l0)+18)=uint8(ae)
af= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+19)=uint8(af)
ag=int32(*_u8(a,uint32(l1)+23))
*_u8(a,uint32(l0)+20)=uint8(ag)
ah=int32(*_u16(a,uint32(l1)+22))
*_u8(a,uint32(l0)+21)=uint8(ah)
ai= *_i32(a,uint32(l1)+20)
aj=int32(uint32(ai)>>(uint(b)%32))
*_u8(a,uint32(l0)+22)=uint8(aj)
ak= *_i32(a,uint32(l1)+20)
*_u8(a,uint32(l0)+23)=uint8(ak)
al=int32(*_u8(a,uint32(l1)+27))
*_u8(a,uint32(l0)+24)=uint8(al)
am=int32(*_u16(a,uint32(l1)+26))
*_u8(a,uint32(l0)+25)=uint8(am)
an= *_i32(a,uint32(l1)+24)
ao=int32(uint32(an)>>(uint(b)%32))
*_u8(a,uint32(l0)+26)=uint8(ao)
ap= *_i32(a,uint32(l1)+24)
*_u8(a,uint32(l0)+27)=uint8(ap)
base.MemoryFill(m,l1,int32(0),int32(104))
m.G0=c+16
return
}
func Fn4168(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,E,F,r,s,G,H,I,i,J,K,L,t,N,O,c int32
var P,Q,R,u,j,k,v,g,S,w,T,l,x,y,U,V int32
var W,X,z,Y,Z,aa,n,ab,ac,ad,A,ae,af,d,ag,ah int32
var ai,B,o,p,C,h,aj,q,ak,b,al int32
var am,e,an,f int64
D=m.G0
E=m.G4
if D-E<65536{goto d
}
F=m.G0
m.G0=F-32
r=int32(*_u8(a,uint32(l1)))
switch r-33{case 0:goto e
case 1,2,3,4,5,6,7,8,9,10,11,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28:goto c
case 12:goto f
case 29:goto g
default:}
if r==0{goto h
}
c:B= *_i32(a,uint32(l0)+72)
o= *_i32(a,uint32(l0)+68)
if uint32(B)<uint32(o+2){goto i
}
q=o
j:ak=11565
*_u16(a,uint32(q))=uint16(ak)
*_i32(a,uint32(l0))=3093
*_i32(a,uint32(l0)+68)=q+2
b=l1
a:al=m.G0
m.G0=al+32
return b
d:base.Wasm_trap_unreachable()
for{}
h:U=int32(*_u8(a,uint32(l0)+128))
if U!=1{goto c
}
V= *_i32(a,uint32(l0)+44)
W= *_i32(a,uint32(l0)+80)
Fn3912(m,V,W,13)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
z= *_i32(a,uint32(l0)+32)
an= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(z)+16)=an
Y=int32(*_u8(a,uint32(l0)+120))
if Y&16==0{goto k
}
n=z
l:ab=int32(*_u8(a,uint32(n)+44))
if ab&1!=0{goto m
}
A=n
n:ae= *_i32(a,uint32(l0)+12)
af= *_i32(a,uint32(l0)+8)
d=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,l0,A,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto o
}
f=0
*_i64(a,uint32(d)+40)=f
*_i64(a,uint32(d)+32)=f
*_i64(a,uint32(d)+24)=f
*_i64(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d))=f
ai= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=ai
b=l2
goto a
p: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
f:u= *_i32(a,uint32(l0)+72)
j= *_i32(a,uint32(l0)+68)
if uint32(u)<uint32(j+1){goto q
}
l=j
x=45
r: *_u8(a,uint32(l))=uint8(x)
y=1
*_i32(a,uint32(l0)+68)=l+y
b=l1+y
goto a
e: *_i32(a,uint32(l0))=3098
b=l1+1
goto a
g:s= *_i32(a,uint32(l0)+32)
am= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(s)+16)=am
*_i32(a,uint32(l0))=3087
G=int32(*_u8(a,uint32(l0)+120))
if G&16==0{goto s
}
i=s
t:J=int32(*_u8(a,uint32(i)+44))
if J&1!=0{goto u
}
t=i
v:N= *_i32(a,uint32(l0)+12)
O= *_i32(a,uint32(l0)+8)
c=m.T0[O].(func(*base.Module,int32,int32,int32)int32)(m,l0,t,N)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto w
}
e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
R= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=R
b=l1+1
goto a
s:Fn4163(m,l0)
a=m.M
H=m.ExcPending
if H==0{I= *_i32(a,uint32(l0)+32)
i=I
goto t
}
b:return 0
u:Fn4164(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
L= *_i32(a,uint32(l0)+32)
t=L
goto v
w:Q= *_i32(a,uint32(l0)+124)
if Q==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto a
}
b=l2
goto a
q:k= *_i32(a,uint32(l0)+64)
v=u-k+4097
g=Fn4328(m,k,v)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
*_i32(a,uint32(l0)+64)=g
if g==0{goto p
}
*_i32(a,uint32(l0)+72)=g+v
w=g+(j-k)
*_i32(a,uint32(l0)+68)=w
T=int32(*_u8(a,uint32(l1)))
l=w
x=T
goto r
k:Fn4163(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *_i32(a,uint32(l0)+32)
n=aa
goto l
m:Fn4164(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
ad= *_i32(a,uint32(l0)+32)
A=ad
goto n
o:ah= *_i32(a,uint32(l0)+124)
if ah==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto a
}
b=l2
goto a
x: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
i:p= *_i32(a,uint32(l0)+64)
C=B-p+4098
h=Fn4328(m,p,C)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
*_i32(a,uint32(l0)+64)=h
if h==0{goto x
}
*_i32(a,uint32(l0)+72)=h+C
q=h+(o-p)
goto j
}
func Fn4309(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,c,g,N,h,r,s,O,P,Q,t,u,v,R,S,k int32
var l,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah int32
var ai,aj,ak,w,x,d,al,n,y,am,an,z,A,B,ao,ap int32
var aq,ar,as,at,C,au,av,e,o,D,E,f,p,q,F,G int32
var aw,i,j,H,ax,I,ay,az,J,aA,aB,aC,aD,aE,aF,K int32
var aG,b int32
L=m.G0
c=L-16
m.G0=c
g= *_i32(a,uint32(l1)+40)
N=int32(*_u8(a,uint32(l1)+44))
if N&1!=0{goto j
}
switch g-1{case 0:goto k
case 1:goto l
case 2:goto d
case 3:goto m
case 4:goto n
default:}
switch g-88{case 0:goto o
case 1:goto p
case 2,3,4,5,6,7,8,9,10,11,12:goto d
case 13:goto q
default:}
if g==138{goto r
}
d:Fn4265(m,l0,l1,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
c:b=1
a:m.G0=c+16
return b
e:Fn4265(m,l0,l1,11)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
b=d
goto a
f:K=n-168
if 28<uint32(K){goto e
}
if int32(1)<<(uint(K)%32)&272629761!=0{b=d
goto a
}
goto e
r:aE=Fn4311(m,l0,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
b=aE
goto a
g:aB= *_i32(a,uint32(l0)+60)
if aB==0{goto s
}
t:aC= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aC)+8)=0
aD= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aD)+144)=3
b=1
goto a
j:if g==89{goto u
}
Fn4265(m,l0,l1,0)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto c
u:h= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(h)+8)
if r!=0{goto v
}
w:Fn4265(m,l0,l1,22)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
goto c
x:t= *_i32(a,uint32(h)+8)
if t==0{goto y
}
*_i32(a,uint32(h)+8)=t-1
y:u= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(u)+8)
if v!=0{goto z
}
k=0
A:l=1
T= *_i32(a,uint32(l0)+8)
if T!=0{b=l
goto a
}
U= *_i32(a,uint32(k)+4)
if U==89{goto B
}
C: *_i32(a,uint32(l0)+48)=3202
b=l
goto a
v:s= *_i32(a,uint32(h))
O= *_i32(a,uint32(s+r<<2-4))
P= *_i32(a,uint32(s))
if O!=P{goto x
}
goto w
b:return 0
z:R= *_i32(a,uint32(u))
S= *_i32(a,uint32(R+v<<2-4))
k=S
goto A
B:V= *_i32(a,uint32(k)+12)
if V==2{b=l
goto a
}
goto C
l:as= *_i32(a,uint32(l0)+4)
at= *_i32(a,uint32(as)+88)
C=Fn4152(m,l1,c+8,at)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
*_i32(a,uint32(l0)+60)=C
if C!=0{goto g
}
av= *_i32(a,uint32(c)+12)
e=c+8
o=0
D= *_i32(a,uint32(e)+4)
if D==o{goto D
}
E= *_i32(a,uint32(e))
f=o
p=o
q=D
E:F=int32(*_u8(a,uint32(p+E)))
G=F-9
if 23<uint32(G){i=f
j=q
goto h
}
if int32(1)<<(uint(G)%32)&8388635==0{i=f
j=q
goto h
}
*_u8(a,uint32(f+E))=uint8(F)
aw= *_i32(a,uint32(e)+4)
i=f+1
j=aw
h:H=p+1
if uint32(H)<uint32(j){f=i
p=H
q=j
goto E
}
*_i32(a,uint32(e)+4)=i
F:ax= *_i32(a,uint32(c)+12)
if ax!=0{goto G
}
J=0
H:if J!=av{goto d
}
goto c
k:z= *_i32(a,uint32(l0)+16)
A= *_i32(a,uint32(z)+8)
if A==0{goto i
}
B= *_i32(a,uint32(z))
ao= *_i32(a,uint32(B+A<<2-4))
ap= *_i32(a,uint32(B))
if ao==ap{goto i
}
Fn4265(m,l0,l1,22)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
i:ar= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ar)+144)=3
*_i32(a,uint32(l0)+60)=0
goto c
o:aj=Fn4268(m,l0,l1,2)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if aj!=0{goto I
}
*_i32(a,uint32(l0)+60)=2
am= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(am)+8)=0
an= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(an)+144)=3
b=1
goto a
p:af=Fn4268(m,l0,l1,2)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if af!=0{goto c
}
*_i32(a,uint32(l0)+60)=2
ah= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(ah)+8)=0
ai= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ai)+144)=3
b=1
goto a
q:ad=Fn4303(m,l0,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
b=ad
goto a
n:Fn4265(m,l0,l1,33)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
goto c
m:X=Fn4274(m,l0,l1,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X!=0{goto c
}
Z= *_i32(a,uint32(l0)+60)
if Z==0{goto J
}
K:aa= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aa)+8)=0
ab= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ab)+144)=3
b=1
goto a
J: *_i32(a,uint32(l0)+60)=16
goto K
I:w= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(w)+8)
if x==0{goto L
}
*_i32(a,uint32(w)+8)=x-1
L:d=1
al=int32(*_u8(a,uint32(l1)+44))
if al&2==0{b=d
goto a
}
n= *_i32(a,uint32(l1)+40)
switch n-18{case 0,5,14,22,37:b=d
goto a
case 1,2,3,4,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,23,24,25,26,27,28,29,30,31,32,33,34,35,36:goto e
default:}
y=n-100
if 24<uint32(y){goto f
}
if int32(1)<<(uint(y)%32)&16810081==0{goto f
}
b=d
goto a
D: *_i32(a,uint32(e)+4)=0
goto F
G:I=Fn4273(m,l0,c+8)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
*_i32(a,uint32(l0)+60)=I
if I!=0{goto g
}
az= *_i32(a,uint32(c)+12)
J=az
goto H
s: *_i32(a,uint32(l0)+60)=16
goto t
}
func Fn4381(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,a1,j,Z,C,D,aa,ab,ac,ad,ae,af,k,t,E,d int32
var F,a2,ag,ah,ai,aj,ak,e,l,u,G,H,a3,al,am,an int32
var ao,ap,f,n,v,I,J,a4,aq,ar,as,at,au,g,o,w int32
var K,L,a5,av,aw,ax,ay,az,h,p,x,N,O,a6,aA,aB int32
var aC,aD,aE,i,q,y,P,a7,a8,aF,aG,aH,aI,aJ,r,s int32
var aK,aL,a9,z,aM,aN,Q,aO,aP,c,b,aQ,aR,ba,aS,bb int32
var bc,aT,R,aU,aV,S,aW,T,U,bd,aX,be,aY,aZ,V,bf int32
var W,A,X,a0,Y,bg,bh,bi int32
_,_,_,_,_,_,_=a2,a3,a4,a5,a6,a8,a9
B=0
a1=m.G0
j=a1-128
m.G0=j
Z=l0+2
C=int32(*_u16(a,uint32(l0)))
D=int32(*_u16(a,uint32(l0)+2))
if D==B{goto b
}
ad=C&65535
if ad!=0{goto c
}
ae=l0
d:af=base.B2i32(ad==0)
k=af
t=l0
E=ae
d=af
e:F=int32(*_u16(a,uint32(l0)+4))
if F!=0{goto f
}
if D!=0{goto g
}
ai=t
h:aj=1
if D!=0{goto i
}
ak=d+aj
j:e=ak
l=k
u=ai
G=E
k:H=int32(*_u16(a,uint32(l0)+6))
if H!=0{goto l
}
if F!=0{goto m
}
an=u
n:ao=1
if F!=0{goto o
}
ap=e+ao
p:f=ap
n=l
v=an
I=G
q:J=int32(*_u16(a,uint32(l0)+8))
if J!=0{goto r
}
if H!=0{goto s
}
as=v
t:at=1
if H!=0{goto u
}
au=f+at
v:g=au
o=n
w=as
K=I
w:L=int32(*_u16(a,uint32(l0)+10))
if L!=0{goto x
}
if J!=0{goto y
}
ax=w
z:ay=1
if J!=0{goto A
}
az=g+ay
B:h=az
p=o
x=ax
N=K
C:O=int32(*_u16(a,uint32(l0)+12))
if O!=0{goto D
}
if L!=0{goto E
}
aC=x
F:aD=1
if L!=0{goto G
}
aE=h+aD
H:i=aE
q=p
y=aC
P=N
I:a7=int32(*_u16(a,uint32(l0)+14))
if a7!=0{goto J
}
if O!=0{goto K
}
aH=y
L:aI=1
if O!=0{goto M
}
aJ=i+aI
N:r=aJ
s=q
aK=aH
aL=P
O:a9=base.B2i32(uint32(s)<uint32(r))
if uint32(s)<uint32(r){goto P
}
z=aL
Q:if C&65535!=0{goto R
}
aM=l0
S:if z==Z{goto T
}
aN=z
U:if uint32(s)<uint32(r){goto V
}
Q=s
W:if 2<=uint32(Q){goto X
}
aO=0
Y:aP=0
c=aP
b=j
aQ=aP
Z:if aQ&1!=0{goto aa
}
ab:aS=l0+c<<1
if aS==aO{goto ac
}
R=int32(*_u16(a,uint32(aS)))
if R!=0{goto ad
}
if j+128-b==0{goto ae
}
be=48
*_u8(a,uint32(b))=uint8(be)
aY=1
af:aZ=aY
ag:V=aZ+b
if c==7{Y=V
goto ah
}
bf=58
*_u8(a,uint32(V))=uint8(bf)
W=c
A=V+1
X=0
a:a0=W+1
if uint32(a0)<8{c=a0
b=A
aQ=X
goto Z
}
Y=A
ah:bg=0
*_u8(a,uint32(Y))=uint8(bg)
bh=Fn9718(m,j,Y-j,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto ai
}
m.G0=j+128
return bh
b:aa=C&65535
if aa!=0{goto aj
}
ab=l0
ak:if aa!=0{goto al
}
ac=2
am:k=B
t=ab
E=B
d=ac
goto e
aj:ab=Z
goto ak
al:ac=1
goto am
c:ae=0
goto d
f:a2=base.B2i32(uint32(k)<uint32(d))
if uint32(k)<uint32(d){goto an
}
ag=E
ao:if uint32(k)<uint32(d){goto ap
}
ah=k
aq:e=d
l=ah
u=t
G=ag
goto k
an:ag=t
goto ao
ap:ah=d
goto aq
g:ai=l0+4
goto h
i:ak=aj
goto j
l:a3=base.B2i32(uint32(l)<uint32(e))
if uint32(l)<uint32(e){goto ar
}
al=G
as:if uint32(l)<uint32(e){goto at
}
am=l
au:f=e
n=am
v=u
I=al
goto q
ar:al=u
goto as
at:am=e
goto au
m:an=l0+6
goto n
o:ap=ao
goto p
r:a4=base.B2i32(uint32(n)<uint32(f))
if uint32(n)<uint32(f){goto av
}
aq=I
aw:if uint32(n)<uint32(f){goto ax
}
ar=n
ay:g=f
o=ar
w=v
K=aq
goto w
av:aq=v
goto aw
ax:ar=f
goto ay
s:as=l0+8
goto t
u:au=at
goto v
x:a5=base.B2i32(uint32(o)<uint32(g))
if uint32(o)<uint32(g){goto az
}
av=K
aA:if uint32(o)<uint32(g){goto aB
}
aw=o
aC:h=g
p=aw
x=w
N=av
goto C
az:av=w
goto aA
aB:aw=g
goto aC
y:ax=l0+10
goto z
A:az=ay
goto B
D:a6=base.B2i32(uint32(p)<uint32(h))
if uint32(p)<uint32(h){goto aD
}
aA=N
aE:if uint32(p)<uint32(h){goto aF
}
aB=p
aG:i=h
q=aB
y=x
P=aA
goto I
aD:aA=x
goto aE
aF:aB=h
goto aG
E:aC=l0+12
goto F
G:aE=aD
goto H
J:a8=base.B2i32(uint32(q)<uint32(i))
if uint32(q)<uint32(i){goto aH
}
aF=P
aI:if uint32(q)<uint32(i){goto aJ
}
aG=q
aK:r=i
s=aG
aK=y
aL=aF
goto O
aH:aF=y
goto aI
aJ:aG=i
goto aK
K:aH=l0+14
goto L
M:aJ=aI
goto N
P:z=aK
goto Q
R:aM=z
goto S
T:aN=aM
goto U
V:Q=r
goto W
X:aO=aN
goto Y
aa:aR=1
ba=int32(*_u16(a,uint32(l0+c<<(uint(aR)%32))))
if ba==0{W=c
A=b
X=aR
goto a
}
goto ab
ac:bb=58
*_u8(a,uint32(b))=uint8(bb)
if c!=0{goto aL
}
bc=58
*_u8(a,uint32(b)+1)=uint8(bc)
aT=b+2
aM:W=c+(Q-1)
A=aT
X=1
goto a
aL:aT=b+1
goto aM
ad:aU=0
aV=R
aN:S=aU+1
aW=int32(uint32(aV)>>4)
if aW!=0{aU=S
aV=aW
goto aN
}
T=R
U=b+S-1
aO:bd=int32(*_u8(a,uint32(T&15)+uint32(_consts[39])))
*_u8(a,uint32(U))=uint8(bd)
aX=int32(uint32(T)>>4)
if aX!=0{T=aX
U=U-1
goto aO
}
aY=S
goto af
ae:aZ=0
goto ag
ai:return 0
}
func Fn4409(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,ah,b,z,A,ai,B,g,C,D,E,aj,ak,F,G,H int32
var I,al,am,d,an,ao,e,ap,aq,c,ar,as,at,au,av,f int32
var J,K,L,i,j,N,aw,O,ax,P,k,Q,l,n,R,S int32
var T,o,p,U,ay,V,az,W,q,X,r,Y,aA,s,t,Z int32
var aa,u,v,ab,aB,ac,aC,ad,w,ae,x,af,aD,aE int32
var aF,aG,ag,h int64
y=0
ah=m.G0
b=ah-16
m.G0=b
*_i32(a,uint32(b)+12)=y
z= *_i32(a,uint32(l0)+28)
if 2<=uint32(z){goto k
}
if z==0{goto c
}
g=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C!=6{goto l
}
D= *_i32(a,uint32(g))
*_i32(a,uint32(b)+12)=D
f=D
m:if f==0{goto n
}
J= *_i32(a,uint32(f)+16)
if J!=4{s=f
t=J
goto d
}
K=f+20
L=8926596
if K==L{goto o
}
i=K
j=L
N=4
p:aw=int32(*_u8(a,uint32(i)))
O=int32(*_u8(a,uint32(aw)+uint32(_consts[24])))
ax=int32(*_u8(a,uint32(j)))
P=int32(*_u8(a,uint32(ax)+uint32(_consts[24])))
if O==P{goto q
}
l=O-P
e:if l==0{goto r
}
n= *_i32(a,uint32(b)+12)
R= *_i32(a,uint32(n)+16)
if R!=4{s=n
t=R
goto d
}
S=n+20
T=8842416
if S==T{goto s
}
o=S
p=T
U=4
t:ay=int32(*_u8(a,uint32(o)))
V=int32(*_u8(a,uint32(ay)+uint32(_consts[24])))
az=int32(*_u8(a,uint32(p)))
W=int32(*_u8(a,uint32(az)+uint32(_consts[24])))
if V==W{goto u
}
r=V-W
f:if r==0{goto v
}
Y= *_i32(a,uint32(b)+12)
aA= *_i32(a,uint32(Y)+16)
s=Y
t=aA
d:if t!=6{goto g
}
Z=s+20
aa=8396532
if Z==aa{goto w
}
u=Z
v=aa
ab=6
x:aB=int32(*_u8(a,uint32(u)))
ac=int32(*_u8(a,uint32(aB)+uint32(_consts[24])))
aC=int32(*_u8(a,uint32(v)))
ad=int32(*_u8(a,uint32(aC)+uint32(_consts[24])))
if ac==ad{goto y
}
x=ac-ad
h:if x!=0{goto g
}
af=3
*(*int32)(unsafe.Add(a,_consts[40]))=af
*_i32(a,uint32(l1)+8)=af
a:m.G0=b+16
return
v: *(*int32)(unsafe.Add(a,_consts[40]))=2
*_i32(a,uint32(l1)+8)=3
goto a
i:if base.B2i32(h&2095104!=55296)&base.B2i32(uint64(h)<=1114111)==0{goto z
}
*(*uint32)(unsafe.Add(a,_consts[41]))=uint32(h)
*(*int32)(unsafe.Add(a,_consts[40]))=1
*_i32(a,uint32(l1)+8)=3
goto a
A: *_i32(a,uint32(b)+12)=0
ag= *_i64(a,uint32(g))
*_i64(a,uint32(b))=ag
h=ag
goto i
B:av= *_i32(a,uint32(b)+12)
f=av
goto m
c:am= *(*int32)(unsafe.Add(a,_consts[40]))
switch am{case 0:goto C
default:case 2:goto D
case 3:goto E
}
aF=int64(*(*uint32)(unsafe.Add(a,_consts[41])))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=aF
goto a
j:Fn11503(m,F,H,0,I,G)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
goto a
k:A=1
Fn11502(m,0,A)
a=m.M
ai=m.ExcPending
if ai==0{B=0
F=A
G=B
H=y
I=B
goto j
}
b:return
F:E=1
aj=Fn11533(m,g,b+12,b,E)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if aj!=0{goto B
}
F=9
G=g
H=E
I=29
goto j
l:switch C-1{case 0:goto c
default:goto F
case 3:goto A
}
E:c=Fn11437(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i32(a,uint32(c)+16)=6
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
as=0
*_u8(a,uint32(c)+26)=uint8(as)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
at= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(c)+20)=at
au=int32(*(*uint16)(unsafe.Add(a,_consts[43])))
*_u16(a,uint32(c)+24)=uint16(au)
goto a
D:e=Fn11437(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
aq=0
*_u8(a,uint32(e)+24)=uint8(aq)
*_i64(a,uint32(e)+16)=7453016942991900676
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
goto a
C:d=Fn11437(m)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
ao=0
*_u8(a,uint32(d)+24)=uint8(ao)
*_i64(a,uint32(d)+16)=7308901763505979396
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
goto a
n:aG= *_i64(a,uint32(b))
h=aG
goto i
o:l=0
goto e
G:l=0
goto e
q:k=1
Q=N-k
if Q!=0{i=i+k
j=j+k
N=Q
goto p
}
goto G
r: *(*int32)(unsafe.Add(a,_consts[40]))=0
*_i32(a,uint32(l1)+8)=3
goto a
s:r=0
goto f
H:r=0
goto f
u:q=1
X=U-q
if X!=0{o=o+q
p=p+q
U=X
goto t
}
goto H
g:Fn11511(m,1,8479621,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
goto a
w:x=0
goto h
I:x=0
goto h
y:w=1
ae=ab-w
if ae!=0{u=u+w
v=v+w
ab=ae
goto x
}
goto I
z:Fn11511(m,1,8479596,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
goto a
goto a
}
func Fn4444(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,X,b,j,u,Y,k,Z,aa,v,w,ab,c,l,x,y int32
var z,ac,ad,d,A,n,B,C,D,ae,E,F,o,p,q,r int32
var af,ag,g,e,ah,G,H,I,ai,h,aj,J,ak,al,am,K int32
var an,s,L,ao,ap,N,aq,O,ar,as,at,P,au,Q,R,av int32
var t,aw,ax,S,T,U,ay,az,aA,V,aB,aC,f,aD,W int32
var aE,aF int64
_,_=ao,aw
i=0
X=m.G0
b=X-608
m.G0=b
j= *_i32(a,uint32(l0)+28)
if uint32(j-4)<=4294967292{goto j
}
k=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==6{goto k
}
v=1
w=Fn11520(m,k,v)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if w!=0{c=w
goto e
}
o=9
p=k
q=v
r=4
f:Fn11503(m,o,q,0,r,p)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b:m.G0=b+608
return
c: *_i32(a,uint32(l1))=f
aD= *_i32(a,uint32(f)+4)
if aD&64!=0{goto l
}
W=262
m: *_i32(a,uint32(l1)+8)=W
goto b
n:aB=int32(*_u8(a,uint32(c)+4))
if aB&64!=0{f=c
goto c
}
aC= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aC+1
f=c
goto c
g: *_i32(a,uint32(b)+24)=3
R=0
Fn13253(m,b+80,27,R,R)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
t= -108
o:aF=int64(*_u32(a,uint32(t)+uint32(_consts[44])))
aw=Fn13300(m,b+80,aF,b+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
S=t+4
if S!=0{t=S
goto o
}
T=0
U=Fn4445(m,c,b+80,T,T,l2,Q)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn13313(m,b+80)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1))=U
aA= *_i32(a,uint32(U)+4)
if aA&64!=0{goto p
}
V=262
q: *_i32(a,uint32(l1)+8)=V
goto b
r:P=Fn4414(m,0,3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if P==0{goto b
}
Q=P
goto g
d:e=Fn4414(m,g,3)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if e==0{goto b
}
if d==0{Q=e
goto g
}
*_i32(a,uint32(b)+604)=d+20
G=0
*_i32(a,uint32(b)+76)=G
H= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+72)=H
if H==G{goto n
}
I=0
s:ai= *_i32(a,uint32(e)+32)
h=m.T0[ai].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+604,b+72,b+80,128,b+76)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
J=I&1
if J!=0{goto h
}
if 4<uint32(h){goto h
}
ak=Fn4445(m,c,0,b+80,h,l2,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f=ak
goto c
t:ag= *_i32(a,uint32(n))
g=ag
goto d
j:u=1
Fn11502(m,u,3)
a=m.M
Y=m.ExcPending
if Y==0{o=u
p=i
q=i
r=0
goto f
}
a:return
e:if j==1{goto r
}
l=l0- -64
x=int32(*_u8(a,uint32(l0)+72))
if x!=6{goto u
}
ad= *_i32(a,uint32(l))
d=ad
i:A=0
if j!=3{g=A
goto d
}
n=l0+80
B=int32(*_u8(a,uint32(l0)+88))
if B==6{goto t
}
if B==1{g=A
goto d
}
C=3
D=Fn11520(m,n,C)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if D!=0{g=D
goto d
}
E=n
F=C
v:o=9
p=E
q=F
r=5
goto f
k:aa= *_i32(a,uint32(k))
c=aa
goto e
u:if x==1{d=i
goto i
}
y=2
z=Fn11520(m,l,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if z!=0{d=z
goto i
}
E=l
F=y
goto v
w:O=0
ar=Fn4445(m,c,b+16,O,O,l2,e)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn13313(m,b+16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
f=ar
goto c
h:if J==0{goto x
}
y:if h!=0{goto z
}
A:aq= *_i32(a,uint32(b)+72)
if aq!=0{I=1
goto s
}
goto w
x: *_i32(a,uint32(b)+8)=3
am= *_i32(a,uint32(b)+72)
K=0
Fn13253(m,b+16,am,K,K)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto y
z:s=b+80
L=h
B:aE=int64(*_u32(a,uint32(s)))
ao=Fn13297(m,b+16,aE,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
N=L-1
if N!=0{s=s+4
L=N
goto B
}
goto A
p:V=6
goto q
l:W=6
goto m
}
func Fn4579(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,i,j,v,w,x,y,z,A,q,Q,R,B,C,r,s int32
var t,D,e,d,k,b,S,T,U,V,E,W,c,X,l,n int32
var F,G,H,I,J,K,u,Y,Z,L,N,O,aa,f,g,P int32
var o,p int32
h=l1<<1
i= *_i32(a,uint32(l2)+4)
j= *_i32(a,uint32(l2))
if uint32(i-j)<uint32(h){goto h
}
r=j
s=i
i:if l1==0{o=r
p=s
goto c
}
t=l0
D=l1
e=h-2
d=r
k=s
j:b= *_i32(a,uint32(t))
if uint32(b)<=1105{goto k
}
if uint32(b+-8192)<=1602{goto l
}
if uint32(b-12288)<=981{goto m
}
if uint32(b-19968)<=20991{goto n
}
if 254<uint32(b-65280){goto f
}
E=b&255
if E==4{goto o
}
if E==94{goto p
}
if uint32(b-65281)<=92{goto q
}
if 5<uint32(b-65504){goto b
}
W=int32(*_u16(a,uint32(b<<1)+uint32(_consts[45])))
c=W
a:if uint32(c)<41216{goto f
}
if 160<uint32(c&255){goto r
}
f:if 127<uint32(b){goto b
}
*_u8(a,uint32(d))=uint8(b)
f=d+1
g=k
d:P=D-1
if P!=0{t=t+4
D=P
e=e-2
d=f
k=g
goto j
}
o=f
p=g
c: *_i32(a,uint32(l2)+4)=p
*_i32(a,uint32(l2))=o
return
h:v= *_i32(a,uint32(l2)+24)
w=1
x=i-v-20
y=int32(uint32(x)>>(uint(w)%32))
if uint32(h)<uint32(y){goto s
}
z=h
t:A=z+x
q=Fn11479(m,v,w,A,21)
a=m.M
Q=m.ExcPending
if Q!=0{goto e
}
if q==0{o=j
p=i
goto c
}
R= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=q
B=20
C=q+B
r=C+(j-R)-B
s=A+C
goto i
s:z=y
goto t
e:return
r:O=8
aa=c<<(uint(O)%32)|int32(uint32(c&65280)>>(uint(O)%32))
*_u16(a,uint32(d))=uint16(aa)
f=d+2
g=k
goto d
b: *_i32(a,uint32(l2)+4)=k
*_i32(a,uint32(l2))=d
Fn4757(m,b,3353,l2)
a=m.M
X=m.ExcPending
if X!=0{goto e
}
l= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l2))
if uint32(e)<=uint32(l-n){f=n
g=l
goto d
}
F= *_i32(a,uint32(l2)+24)
G=1
H=l-F-20
I=int32(uint32(H)>>(uint(G)%32))
if uint32(e)<uint32(I){goto u
}
J=e
v:K=J+H
u=Fn11479(m,F,G,K,21)
a=m.M
Y=m.ExcPending
if Y!=0{goto e
}
if u==0{o=n
p=l
goto c
}
Z= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=u
L=20
N=u+L
f=N+(n-Z)-L
g=N+K
goto d
k:switch b-324{case 0,4:goto b
case 1,2,3:goto g
default:}
switch b-593{case 0,16:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto g
default:}
if b==183{goto b
}
g:S=int32(*_u16(a,uint32(b<<1)+uint32(_consts[46])))
c=S
goto a
l:switch b-8212{case 0:goto b
case 1:c=41386
goto a
default:}
if 4294967285<uint32(b-8570){goto b
}
T=int32(*_u16(a,uint32(b<<1)+uint32(_consts[47])))
c=T
goto a
m:if b!=12539{U=int32(*_u16(a,uint32(b<<1)+uint32(_consts[48])))
c=U
goto a
}
c=41380
goto a
n:V=int32(*_u16(a,uint32(b<<1)+uint32(_consts[49])))
c=V
goto a
o:c=41447
goto a
p:c=41387
goto a
q:c=b-23392
goto a
u:J=I
goto v
}
func Fn4638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,i,C,D,E,F,G,H,s,aH,aI,I,J,aJ,K,L int32
var N,O,P,Q,t,d,b,c,q,f,R,S,T,U,V,W int32
var X,u,aK,aL,Y,Z,v,aa,aM,w,ab,ac,ad,ae,af,ag int32
var x,aN,aO,ah,ai,r,aj,aP,aQ,e,g,y,z,ak,al,am int32
var an,ao,ap,A,aR,aS,aq,ar,j,as,aT,B,at,au,av,aw int32
var ax,ay,az,aA,k,l,n,aB,aC,aD,aE,aF,aG,o,p int32
h= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(l2))
if uint32(h-i)<uint32(l1){goto d
}
K=l2+8
L= *_i32(a,uint32(l2)+8)
if l1==0{aD=i
aE=h
aF=L
aG=K
goto e
}
N=i
O=h
P=L
Q=K
f:t=l0
d=l1+1
b=N
c=O
q=P
g:f= *_i32(a,uint32(t))
switch f{case 0:goto h
default:case 10:goto i
case 13:k=b
l=c
n=q
goto c
}
if 72<=uint32(q){goto j
}
e=b
g=c
y=q
k:if base.B2i32(f!=61)&base.B2i32(uint32(f)<=127)==0{goto l
}
*_u8(a,uint32(e))=uint8(f)
ay=e
az=g
aA=y+1
m:k=ay+1
l=az
n=aA
c:aB=1
aC=d-aB
if aC!=aB{t=t+4
d=aC
b=k
c=l
q=n
goto g
}
aD=k
aE=l
aF=n
aG=Q
e: *_i32(a,uint32(aG))=aF
o=aD
p=aE
a: *_i32(a,uint32(l2)+4)=p
*_i32(a,uint32(l2))=o
return
d:C= *_i32(a,uint32(l2)+24)
D=1
E=h-C-20
F=int32(uint32(E)>>(uint(D)%32))
if uint32(l1)<uint32(F){goto n
}
G=l1
o:H=G+E
s=Fn11479(m,C,D,H,21)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if s==0{o=i
p=h
goto a
}
aI= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=s
I=20
J=s+I
aJ= *_i32(a,uint32(l2)+8)
N=J+(i-aI)-I
O=J+H
P=aJ
Q=l2+8
goto f
n:G=F
goto o
b:return
i:if uint32(c-b)<uint32(d){goto p
}
v=b
aa=c
q:aM=2573
*_u16(a,uint32(v))=uint16(aM)
k=v+2
l=aa
n=0
goto c
h:R=0
*_u8(a,uint32(b))=uint8(R)
ay=b
az=c
aA=R
goto m
p:S= *_i32(a,uint32(l2)+24)
T=1
U=c-S-20
V=int32(uint32(U)>>(uint(T)%32))
if uint32(d)<uint32(V){goto r
}
W=d
s:X=W+U
u=Fn11479(m,S,T,X,21)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if u==0{o=b
p=c
goto a
}
aL= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=u
Y=20
Z=u+Y
v=Z+(b-aL)-Y
aa=Z+X
goto q
r:W=V
goto s
j:w=d+2
if uint32(c-b)<uint32(w){goto t
}
r=b
aj=c
u:aP=10
*_u8(a,uint32(r)+2)=uint8(aP)
aQ=3389
*_u16(a,uint32(r))=uint16(aQ)
e=r+3
g=aj
y=0
goto k
t:ab= *_i32(a,uint32(l2)+24)
ac=1
ad=c-ab-20
ae=int32(uint32(ad)>>(uint(ac)%32))
if uint32(w)<uint32(ae){goto v
}
af=w
w:ag=af+ad
x=Fn11479(m,ab,ac,ag,21)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if x==0{o=b
p=c
goto a
}
aO= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=x
ah=20
ai=x+ah
r=ai+(b-aO)-ah
aj=ai+ag
goto u
v:af=ae
goto w
l:z=d+1
if uint32(g-e)<uint32(z){goto x
}
j=e
as=g
y:aT=61
*_u8(a,uint32(j))=uint8(aT)
B=f&15
if uint32(B)<10{goto z
}
at=B+55
A: *_u8(a,uint32(j)+2)=uint8(at)
au=f&255
av=int32(uint32(au)>>4)
if uint32(au)<160{goto B
}
aw=av+55
C: *_u8(a,uint32(j)+1)=uint8(aw)
ax=3
k=j+ax
l=as
n=y+ax
goto c
x:ak= *_i32(a,uint32(l2)+24)
al=1
am=g-ak-20
an=int32(uint32(am)>>(uint(al)%32))
if uint32(z)<uint32(an){goto D
}
ao=z
E:ap=ao+am
A=Fn11479(m,ak,al,ap,21)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if A==0{o=e
p=g
goto a
}
aS= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=A
aq=20
ar=A+aq
j=e-aS+ar-aq
as=ar+ap
goto y
D:ao=an
goto E
z:at=B|48
goto A
B:aw=av|48
goto C
}
func Fn5521(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,P,b,g,Q,h,R,S,s,t,T,e,u,U,V,v int32
var w,x,y,i,W,z,X,Y,j,Z,A,aa,ab,B,C,D int32
var E,F,k,l,n,o,ac,ad,G,H,ae,af,ag,ah,p,c int32
var ai,aj,ak,al,I,am,an,ao,ap,aq,J,ar,K,L,q,as int32
var r,at,au,av,aw,N int32
var d,ax,ay,O,az,aA int64
f=0
d=0
P=m.G0
b=P-96
m.G0=b
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=d
*_i32(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)= -1
*_i64(a,uint32(b)+8)=d
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=f
if uint32(g-5)<=4294967292{goto f
}
h=l0+48
R=int32(*_u8(a,uint32(l0)+56))
if R==6{goto g
}
s=1
t=Fn11520(m,h,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if t!=0{e=t
goto c
}
D=h
E=s
F=4
h:k=9
l=D
n=F
o=E
d:ac= *_i32(a,uint32(b)+4)
Fn11503(m,k,o,ac,n,l)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e:Fn11603(m,b+24)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
N=2
i: *_i32(a,uint32(l1)+8)=N
m.G0=b+96
return
b:G= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(G-8))
ae= *_i32(a,uint32(H)+60)
if ae==0{goto j
}
p= *_i32(a,uint32(H)+4)
c=Fn11470(m,1,72)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(p))
ak= *_i32(a,uint32(b)+16)
al= *_i32(a,uint32(b)+8)
I=0
am=Fn23090(m,aj,e+20,ak,al|1,c,4145,I,I)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto k
}
Fn11415(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto e
f:Fn11502(m,2,4)
a=m.M
Q=m.ExcPending
if Q==0{k=1
l=0
n=f
o=f
goto d
}
a:return
c:u=l0- -64
U=Fn11608(m,u,b+48,b+24,b+4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto l
}
if g==2{goto b
}
i=l0+80
W=int32(*_u8(a,uint32(l0)+88))
if W==4{goto m
}
z=3
X=Fn11526(m,i,b+16,z)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{B=i
C=z
goto n
}
o:if g!=4{goto b
}
j=l0+96
Z=int32(*_u8(a,uint32(l0)+104))
if Z==4{goto p
}
A=4
aa=Fn11526(m,j,b+8,A)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto b
}
B=j
C=A
n:D=B
E=C
F=0
goto h
g:S= *_i32(a,uint32(h))
e=S
goto c
l:v=2
w= *_i32(a,uint32(b)+4)
if w!=0{goto q
}
x=9
r:if w!=0{goto s
}
y=12
t:k=x
l=u
n=y
o=v
goto d
q:x=v
goto r
s:y=0
goto t
m:ax= *_i64(a,uint32(i))
*_i64(a,uint32(b)+16)=ax
goto o
p:ay= *_i64(a,uint32(j))
*_i64(a,uint32(b)+8)=ay
goto b
j:af= *_i32(a,uint32(G)+16)
ag= *_i32(a,uint32(af)+4)
*_i32(a,uint32(b))=ag+20
Fn13876(m,0,9022203,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto e
k:ao=int32(*_u8(a,uint32(e)+4))
if ao&64==0{goto u
}
v: *_i32(a,uint32(c)+8)=e
O= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+12)=O
az= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+20)=az
aq= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c)+28)=aq
if base.I32_wrap_i64(O)==28090144{goto w
}
x:q= *_i32(a,uint32(c)+24)
if q!=0{goto y
}
z:r= *_i32(a,uint32(c)+28)
if r!=0{goto A
}
B:aA= *_i64(a,uint32(b)+16)
*_u32(a,uint32(c)+4)=uint32(aA)
au= *_i32(a,uint32(p)+20)
*_i32(a,uint32(p)+20)=c
*_i32(a,uint32(c))=au
N=3
goto i
u:ap= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ap+1
goto v
w:J=Fn11446(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
K=c+12
L= *_i32(a,uint32(K))
base.MemoryCopy(m,J,L,int32(156))
*_i32(a,uint32(L)+8)=0
*_i32(a,uint32(K))=J
goto x
y:as= *_i32(a,uint32(q))
*_i32(a,uint32(q))=as+1
goto z
A:at= *_i32(a,uint32(r))
*_i32(a,uint32(r))=at+1
goto B
}
func Fn5598(m*base.Module,l0 int32,l1 int32){a:=m.M
var X,f,u,k,Y,Z,v,aa,ab,g,c,ac,ad,h,ae,w int32
var af,l,n,x,y,z,i,A,j,B,ag,o,ah,ai,aj,p int32
var ak,al,C,am,an,ao,D,ap,E,F,aq,G,H,I,ar,as int32
var J,b,at,au,K,L,av,N,aw,O,ax,P,ay,q,az,aA int32
var aB,Q,aC,aD,aE,aF,d,aG,R,S,aH,aI,T,r,aJ,aK int32
var s,e,aL,aM,U,aN,V,aO,aP,aQ,aR,aS,t,aT,W,aU int32
_=aR
X=m.G0
f=X-16
m.G0=f
u= *_i32(a,uint32(l0)+28)
if u!=2{goto m
}
g=l0+48
c= *(*int32)(unsafe.Add(a,_consts[50]))
ac=int32(*_u8(a,uint32(l0)+56))
if ac==8{goto n
}
o=c
o:if o==0{goto p
}
ai= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,ai+20,0,g)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
b:m.G0=f+16
return
q:W=0
Fn10898(m,W,8,8971465,W)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:if d!=0{goto r
}
Fn36628(m,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:if 7<uint32(r){goto f
}
if int32(1)<<(uint(r)%32)&225==0{goto f
}
if b==0{goto s
}
aJ= *_i32(a,uint32(b)+892)
if aJ==0{goto t
}
aK= *_i32(a,uint32(b)+884)
s=aK
h:e=Fn5583(m,s)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(f))=e+20
Fn10898(m,0,2,8628983,f)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
U= *_i32(a,uint32(e)+4)
if U&64!=0{goto c
}
aN= *_i32(a,uint32(e))
V=aN-1
*_i32(a,uint32(e))=V
if V!=0{goto c
}
if U&128!=0{goto u
}
Fn11415(m,e)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c:Fn36628(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
v:if b==0{goto w
}
aI= *_i32(a,uint32(b)+256)
T=aI
x:r=T
goto g
y:S=0
Fn13876(m,S,8505735,S)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
i:at=Fn36676(m,b,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto q
}
K=J+20
L=Fn36648(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if L!=0{goto z
}
A:q=Fn36649(m,b,K)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if aA&2==0{d=q
goto j
}
if b==0{goto B
}
aB= *_i32(a,uint32(b)+256)
Q=aB
C:if Q==0{d=q
goto j
}
Fn36628(m,q)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn36614(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn36649(m,b,K)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
d=aE
j:if d==0{goto v
}
if d==0{goto D
}
aG= *_i32(a,uint32(d)+28)
R=aG
E:r=R
goto g
k:H= *(*int32)(unsafe.Add(a,_consts[52]))
I=0
Fn10898(m,I,8192,9042920,I)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if H==0{goto y
}
as= *_i32(a,uint32(H-16))
J=G
b=as
goto i
l:ap= *_i32(a,uint32(g))
E= *_i32(a,uint32(ap-16))
if E!=0{J=D
b=E
goto i
}
F=0
Fn13876(m,F,9048978,F)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
F:Fn11502(m,1,2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
m:if u!=1{goto F
}
k=l0+48
Y=int32(*_u8(a,uint32(l0)+56))
if Y==6{goto G
}
v=Fn11520(m,k,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if v!=0{G=v
goto k
}
Fn11503(m,9,1,0,4,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
G:Z= *_i32(a,uint32(k))
G=Z
goto k
a:return
d:p=l0- -64
ak=int32(*_u8(a,uint32(l0)+72))
if ak==6{goto H
}
C=Fn11520(m,p,2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if C!=0{D=C
goto l
}
Fn11503(m,9,2,0,4,p)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
n:if c==0{goto d
}
ad= *_i32(a,uint32(g))
h= *_i32(a,uint32(ad)+16)
if h==c{goto d
}
ae=int32(*_u8(a,uint32(c)+16))
if ae&1!=0{goto I
}
z=h
J:i= *_i32(a,uint32(z)+8)
A=base.B2i32(i==c)
if i==c{j=A
goto e
}
if i!=0{z=i
goto J
}
j=A
e:B=j
K:if B!=0{goto d
}
ag= *(*int32)(unsafe.Add(a,_consts[50]))
o=ag
goto o
I:w= *_i32(a,uint32(h)+312)
if w==0{goto L
}
af= *_i32(a,uint32(h)+328)
l=af
n=w-1
M:x= *_i32(a,uint32(l))
y=base.B2i32(x==c)
if x==c{j=y
goto e
}
if n!=0{l=l+4
n=n-1
goto M
}
j=y
goto e
L:B=0
goto K
p:Fn11503(m,9,1,0,18,g)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
H:al= *_i32(a,uint32(p))
D=al
goto l
z:N=L
N:Fn36628(m,N)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
O=Fn36648(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if O!=0{N=O
goto N
}
P=0
Fn10898(m,P,8,8454520,P)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto A
B:Q=1
goto C
D:R=7
goto E
w:T=1
goto x
s:s=9775526
goto h
t:s=9722635
goto h
u:Fn38023(m,e)
a=m.M
goto c
r:aQ= *(*int32)(unsafe.Add(a,_consts[53]))
aR=Fn11547(m,l1,aQ)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
t= *_i32(a,uint32(l1))
*_i32(a,uint32(t-8))=0
*_i32(a,uint32(t-12))=d
*_i32(a,uint32(t-16))=b
goto b
}
func Fn5760(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,c,b,n,v,w,x,o,y,z,d,i,A,B,C,D int32
var E,F,G,H,I,J,K,L,j,p,N,O,P,Q,R,S int32
var T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,f,q int32
var r,ah,ai,aj,s,ak,t,al,am int32
var g,u,k,h,e int64
_,_,_,_,_,_,_,_=B,F,K,R,V,Y,ab,af
l=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+60)=l
*_i32(a,uint32(b)+56)=l
n=1
*_u8(a,uint32(b)+39)=uint8(n)
*_u8(a,uint32(b)+38)=uint8(n)
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -4
*_i32(a,uint32(c+-44))=c+ -8
*_i32(a,uint32(b))=c+ -16
*_i32(a,uint32(b)+4)=c+ -25
*_i32(a,uint32(b)+8)=c+ -24
*_i32(a,uint32(b)+12)=c+ -26
w=Fn11538(m,v,9600416,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto b
}
o= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(o)+20)
z= *_i32(a,uint32(y))
d=o-z
i= *_i32(a,uint32(d))
if i==0{goto f
}
D=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if D==1{goto g
}
H=int32(*_u8(a,uint32(b)+39))
if H==1{goto h
}
g= *_i64(a,uint32(b)+48)
if 3<uint64(g){goto i
}
switch base.I32_wrap_i64(g)-1{case 0,1,2:h=g
goto j
default:j=i
}
d:p=int32(*_u16(a,uint32(j)+268))
if p&32!=0{goto k
}
u=1
l:if p&64!=0{goto m
}
k=u
n: *_i64(a,uint32(b)+48)=k
h=k
j:N=int32(*_u8(a,uint32(b)+38))
if N==0{goto o
}
p:O= *_i32(a,uint32(d))
P= *_i32(a,uint32(O)+208)
f=P&15728640
c:q= *_i32(a,uint32(d))
r=int32(*_u16(a,uint32(q)+268))
ah=r&65407
*_u16(a,uint32(q)+268)=uint16(ah)
ai= *_i32(a,uint32(d))
aj= *_i32(a,uint32(b)+60)
s=Fn5761(m,ai,base.I32_wrap_i64(h),aj,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
t= *_i32(a,uint32(d))
al=int32(*_u16(a,uint32(t)+268))
am=al&65407|r&128
*_u16(a,uint32(t)+268)=uint16(am)
if s!=0{goto q
}
*_i32(a,uint32(l1)+8)=1
b:m.G0=b- -64
return
a:return
f:A= *(*int32)(unsafe.Add(a,_consts[54]))
B=Fn11991(m,A,0,8520894,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
g:E= *(*int32)(unsafe.Add(a,_consts[56]))
F=Fn11991(m,E,0,8408087,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
h: *_i64(a,uint32(b)+48)=0
I= *_i32(a,uint32(d))
j=I
goto d
r:J= *(*int32)(unsafe.Add(a,_consts[54]))
K=Fn11991(m,J,0,9239127,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
i:if g!=9021976{goto r
}
j=i
goto d
k:u=3
goto l
m:k=2
goto n
s:if h==3{goto t
}
ad=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if ad!=0{goto u
}
ae= *(*int32)(unsafe.Add(a,_consts[54]))
af=Fn11991(m,ae,0,8815483,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
e:X= *(*int32)(unsafe.Add(a,_consts[54]))
Y=Fn11991(m,X,0,9404884,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
v:if e==4096{goto s
}
goto e
w:if h==3{goto x
}
T=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if T!=0{goto y
}
U= *(*int32)(unsafe.Add(a,_consts[54]))
V=Fn11991(m,U,0,8815625,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
o:e= *_i64(a,uint32(b)+40)
if e<=8191{goto z
}
if e==8192{goto w
}
if e!=9021976{goto e
}
goto p
z:if e!=0{goto v
}
f=0
goto c
x:Q= *(*int32)(unsafe.Add(a,_consts[54]))
R=Fn11991(m,Q,0,8739130,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
y:f=2097152
goto c
t:aa= *(*int32)(unsafe.Add(a,_consts[54]))
ab=Fn11991(m,aa,0,8739034,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
u:f=1048576
goto c
q: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=s
goto b
}
func Fn5762(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,c,b,n,u,v,w,o,x,y,d,i,z,A,B,C int32
var D,E,F,G,H,I,J,j,p,K,L,N,O,P,Q,R int32
var S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah int32
var f,q,r,ai,aj,ak,s,al,t,am,an int32
var g,k,h,e int64
_,_,_,_,_,_,_,_,_=A,F,I,N,Q,U,X,aa,ae
l=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+60)=l
*_i32(a,uint32(b)+56)=l
n=1
*_u8(a,uint32(b)+39)=uint8(n)
*_u8(a,uint32(b)+38)=uint8(n)
u= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -4
*_i32(a,uint32(c+-44))=c+ -8
*_i32(a,uint32(b))=c+ -16
*_i32(a,uint32(b)+4)=c+ -25
*_i32(a,uint32(b)+8)=c+ -24
*_i32(a,uint32(b)+12)=c+ -26
v=Fn11538(m,u,9600416,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
o= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(o)+20)
y= *_i32(a,uint32(x))
d=o-y
i= *_i32(a,uint32(d))
if i==0{goto f
}
C=int32(*_u8(a,uint32(b)+39))
if C==1{goto g
}
g= *_i64(a,uint32(b)+48)
if 3<uint64(g){goto h
}
switch base.I32_wrap_i64(g)-1{case 0:goto i
case 1,2:h=g
goto j
default:j=i
}
d:p=int32(*_u16(a,uint32(j)+268))
if p&64!=0{goto k
}
if p&32==0{goto l
}
k=3
m: *_i64(a,uint32(b)+48)=k
h=k
j:K=int32(*_u8(a,uint32(b)+38))
if K==0{goto n
}
o:ag= *_i32(a,uint32(d))
ah= *_i32(a,uint32(ag)+208)
f=ah&15728640
c:q= *_i32(a,uint32(d))
r=int32(*_u16(a,uint32(q)+268))
ai=r|128
*_u16(a,uint32(q)+268)=uint16(ai)
aj= *_i32(a,uint32(d))
ak= *_i32(a,uint32(b)+60)
s=Fn5761(m,aj,base.I32_wrap_i64(h),ak,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
t= *_i32(a,uint32(d))
am=int32(*_u16(a,uint32(t)+268))
an=am&65407|r&128
*_u16(a,uint32(t)+268)=uint16(an)
if s!=0{goto p
}
*_i32(a,uint32(l1)+8)=1
b:m.G0=b- -64
return
a:return
f:z= *(*int32)(unsafe.Add(a,_consts[54]))
A=Fn11991(m,z,0,8520894,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
n:e= *_i64(a,uint32(b)+40)
if e<=8191{goto q
}
if e!=8192{goto r
}
if h==3{goto s
}
S=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if S!=0{f=2097152
goto c
}
T= *(*int32)(unsafe.Add(a,_consts[54]))
U=Fn11991(m,T,0,8815625,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
l:L= *(*int32)(unsafe.Add(a,_consts[56]))
N=Fn11991(m,L,0,9239064,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
g: *_i64(a,uint32(b)+48)=0
D= *_i32(a,uint32(d))
j=D
goto d
h:if g==9021976{j=i
goto d
}
E= *(*int32)(unsafe.Add(a,_consts[54]))
F=Fn11991(m,E,0,9238991,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:H= *(*int32)(unsafe.Add(a,_consts[56]))
I=Fn11991(m,H,0,9239064,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
k:k=2
goto m
t:if h==3{goto u
}
ac=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if ac!=0{f=1048576
goto c
}
ad= *(*int32)(unsafe.Add(a,_consts[54]))
ae=Fn11991(m,ad,0,8815483,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
e:W= *(*int32)(unsafe.Add(a,_consts[54]))
X=Fn11991(m,W,0,9404884,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
v:if e==4096{goto t
}
goto e
q:if e!=0{goto v
}
f=0
goto c
r:if e==9021976{goto o
}
goto e
s:P= *(*int32)(unsafe.Add(a,_consts[54]))
Q=Fn11991(m,P,0,8739130,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
u:Z= *(*int32)(unsafe.Add(a,_consts[54]))
aa=Fn11991(m,Z,0,8739034,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
p: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=s
goto b
}
func Fn5794(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,G,c,H,I,u,J,K,e,f,L,N,O,v,w,g int32
var n,x,P,Q,R,o,i,S,T,U,V,W,X,Y,Z,y int32
var aa,z,A,p,ab,q,ac,ad,ae,af,ag,ah,ai,j,r,aj int32
var ak,al,am,an,B,ao,s,C,ap,aq,ar,as,t,at,au,d int32
var h,k,b,av,D,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var E,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,F int32
var aR int64
_,_,_,_,_,_,_,_,_,_=N,W,ag,aj,ar,at,aA,aD,aI,aN
l=0
G=m.G0
c=G-32
m.G0=c
H= *_i32(a,uint32(l0)+28)
if H!=0{goto g
}
u= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(u)+20)
K= *_i32(a,uint32(J))
e=u-K
f= *_i32(a,uint32(e))
if f==0{goto h
}
v=int32(*_u16(a,uint32(f)+268))
if v&96!=0{goto i
}
an= *_i32(a,uint32(f)+32)
if v&8==0{goto j
}
k:ao= *_i32(a,uint32(f))
s=0
C=Fn11241(m,ao+20,9137603,s,s,s)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if C!=0{t=C
goto d
}
aq= *(*int32)(unsafe.Add(a,_consts[59]))
ar=Fn11991(m,aq,0,9136369,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b:m.G0=c+32
return
g:Fn11501(m)
a=m.M
I=m.ExcPending
if I==0{goto b
}
a:return
h:L= *(*int32)(unsafe.Add(a,_consts[54]))
N=Fn11991(m,L,0,8520894,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
e:b=Fn11462(m,(d+28)&-8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
D=b+20
aw=Fn11211(m,h,D,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=d{goto l
}
if k!=0{goto m
}
n:aL= *_i32(a,uint32(e))
aM= *_i32(a,uint32(aL)+220)
if aM!=h{goto o
}
p: *_i32(a,uint32(b)+16)=d
*_i32(a,uint32(l1))=b
aP=0
*_u8(a,uint32(d+D))=uint8(aP)
aQ= *_i32(a,uint32(b)+4)
if aQ&64!=0{goto q
}
F=262
r: *_i32(a,uint32(l1)+8)=F
goto b
i:w=Fn13251(m,f+40,8693447,14)
a=m.M
if w==0{*_i32(a,uint32(l1)+8)=6
am= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(l1))=am
goto b
}
g= *_i32(a,uint32(w))
n= *_i32(a,uint32(e))
x= *_i32(a,uint32(n)+220)
if x==0{goto c
}
P=int32(*_u8(a,uint32(n)+268))
if P&8!=0{goto c
}
Q=int32(*_u8(a,uint32(g)+17))
if Q&240!=0{goto c
}
j=x
r=l
f:aR= *_i64(a,uint32(g)+56)
aj=Fn11225(m,j,aR,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(g))
d=al
h=j
k=r
goto e
c:R= *_i32(a,uint32(n))
o=0
i=Fn11241(m,R+20,9137603,o,o,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if i==0{goto s
}
Y=int32(*_u8(a,uint32(g)+17))
if Y&240==0{j=i
r=l
goto f
}
Z=int32(*_u8(a,uint32(g)+122))
if Z&2!=0{goto t
}
y=16
u:aa=int32(*_u16(a,uint32(g+y)))
z=aa&61440
if z==8192{goto v
}
A=0
w:if z==4096{goto x
}
p=A
y:ab=int32(*_u16(a,uint32(i)+80))
q=Fn11126(m,p,0,ab&1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if q==0{goto z
}
Fn11132(m,i+8,q)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
j=i
r=q
goto f
s:T= *_i32(a,uint32(e))
U= *_i32(a,uint32(T))
*_i32(a,uint32(c))=U
V= *(*int32)(unsafe.Add(a,_consts[56]))
W=Fn11991(m,V,0,9596231,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
t:y=20
goto u
v:A=8543976
goto w
x:p=8894499
goto y
z:ad= *_i32(a,uint32(e))
ae= *_i32(a,uint32(ad))
*_i32(a,uint32(c)+16)=ae
*_i32(a,uint32(c)+20)=p
af= *(*int32)(unsafe.Add(a,_consts[56]))
ag=Fn11991(m,af,0,9523588,c+16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
d:at=Fn11225(m,t,0,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=an
h=t
k=l
goto e
j:B= *_i32(a,uint32(f)+220)
if B!=0{t=B
goto d
}
goto k
l:ay= *_i32(a,uint32(e))
az= *_i32(a,uint32(ay)+220)
if az!=h{goto A
}
B:aC= *(*int32)(unsafe.Add(a,_consts[59]))
aD=Fn11991(m,aC,0,9136369,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=int32(*_u8(a,uint32(b)+4))
if aF&64!=0{goto b
}
aG= *_i32(a,uint32(b))
E=aG-1
*_i32(a,uint32(b))=E
if E!=0{goto b
}
Fn11415(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
A:aA=Fn11207(m,h,3)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto B
m:aI=Fn11133(m,k)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn11134(m,k)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto n
o:aN=Fn11207(m,h,3)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto p
q:F=6
goto r
}
func Fn5853(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,v,b,c,h,w,x,e,y,z,A,B,i,C,D,E int32
var F,G,H,I,J,K,j,L,N,O,P,Q,R,S,T,U int32
var V,k,W,X,Y,l,Z,n,o,aa,p,q,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,r,ak,al,am,an,s,ao,ap,aq,ar,as int32
var at,au,av,aw,ax,ay,az,t,aA,aB,d int32
var aC,aD,aE,aF,aG,aH,aI,aJ,f,u,aK,aL int64
_,_,_,_,_,_,_,_,_=C,E,L,P,W,ak,am,as,aA
g=0
v=m.G0
b=v-128
m.G0=b
*_i32(a,uint32(l2))=g
c= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+4)
if l3<=g{goto c
}
w=int32(*_u16(a,uint32(c)+122))
if w&128==0{goto c
}
x= *_i32(a,uint32(l0))
e=Fn5887(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if e==0{goto f
}
aC= *_i64(a,uint32(c)+72)
E=Fn11225(m,e,aC,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn11211(m,e,b+96,30)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=30{goto g
}
O=int32(*_u8(a,uint32(b)+102))
if O&8!=0{goto h
}
i:p=int32(*_u16(a,uint32(b)+122))
q= *_i32(a,uint32(c)+48)
ab= *_i32(a,uint32(q)+16)
if p!=ab{goto d
}
ac= *_i32(a,uint32(c)+12)
ad= *_i32(a,uint32(b)+110)
if ac!=ad{goto d
}
ae= *_i32(a,uint32(c))
af= *_i32(a,uint32(b)+118)
if ae!=af{goto d
}
ag= *_i32(a,uint32(c)+8)
ah= *_i32(a,uint32(b)+114)
if ag==ah{goto j
}
d:ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai))
r=20
*_i32(a,uint32(b)+36)=q+r
*_i32(a,uint32(b)+32)=aj+r
ak=Fn13850(m,l2,0,9511777,b+32)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d= -1
b:m.G0=b+128
return d
c:if l3==1{d=g
goto b
}
aK= *_i64(a,uint32(l0)+16)
am=Fn11225(m,h,aK,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
s= -1
*_i32(a,uint32(b)+96)=s
ao= *_i32(a,uint32(l0)+24)
ap= *_i32(a,uint32(ao))
aq=Fn8764(m,b+96,h,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
aL= *_i64(a,uint32(l0)+16)
as=Fn11225(m,h,aL,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if aq!=0{goto e
}
au= *_i32(a,uint32(b)+96)
if au^l1!= -1{goto e
}
av=int32(*_u16(a,uint32(c)+122))
aw=av|1
*_u16(a,uint32(c)+122)=uint16(aw)
d=0
goto b
a:return 0
f:z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z))
B= *_i32(a,uint32(c)+48)
i=20
*_i32(a,uint32(b)+4)=B+i
*_i32(a,uint32(b))=A+i
C=Fn13850(m,l2,0,9592255,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d= -1
goto b
g:I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I))
K= *_i32(a,uint32(c)+48)
j=20
*_i32(a,uint32(b)+68)=K+j
*_i32(a,uint32(b)+64)=J+j
L=Fn13850(m,l2,0,9559484,b- -64)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d= -1
goto b
h:aD=int64(*_u16(a,uint32(b)+124))
aE=int64(*_u32(a,uint32(c)+8))
aF= *_i64(a,uint32(c)+72)
aG=int64(*_u16(a,uint32(b)+122))
P=Fn11225(m,e,aD+(aE+(aF+aG))+30,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn11211(m,e,b+80,16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=16{goto k
}
Y=int32(*_u8(a,uint32(b)+81))
if Y==75{goto l
}
l=0
m:Z=int32(*_u8(a,uint32(b)+80))
if Z==80{goto n
}
n=0
o:o=b+80+n
aH= *_i64(a,uint32(o))
*_i64(a,uint32(b)+110)=aH
aa= *_i32(a,uint32(o)+8)
*_i32(a,uint32(b)+118)=aa
goto i
k:T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T))
V= *_i32(a,uint32(c)+48)
k=20
*_i32(a,uint32(b)+52)=V+k
*_i32(a,uint32(b)+48)=U+k
W=Fn13850(m,l2,0,9559379,b+48)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d= -1
goto b
l:l=4
goto m
n:n=l
goto o
j:aI=int64(*_u16(a,uint32(b)+124))
aJ= *_i64(a,uint32(c)+72)
f=aI+(aJ+base.I64_extend_i32_u(p))+30
*_i64(a,uint32(c)+64)=f
*_i64(a,uint32(c)+56)=f
u= *_i64(a,uint32(l0)+16)
if u==0{goto c
}
if f==u{goto c
}
*_i64(a,uint32(l0)+16)=f
goto c
e:ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(ax))
az= *_i32(a,uint32(c)+48)
t=20
*_i32(a,uint32(b)+20)=az+t
*_i32(a,uint32(b)+16)=ay+t
aA=Fn13850(m,l2,0,9559670,b+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d=s
goto b
}
func Fn5911(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
var r,s,t,u,v,w,x,y,z,A,B,C,D,E,F,G int32
var H,I,J,K,L,M,N,O,P,Q,R,S,T,U,V,W int32
var X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am int32
var an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC int32
var aD,aE,aF,aG,aH,aI int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=a,c,e,g,i,k,n,p,r,t,v,x,z,B,D,F
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=H,J,L,N,P,R,T,V,X,Z,ab,ad,af,ah,aj,al
_,_,_,_,_,_,_,_,_,_,_=an,ap,ar,at,av,ax,az,aB,aD,aF,aH
a=Fn11936(m,9267052,10,0,1,l1)
b=m.ExcPending
if b!=0{goto a
}
c=Fn11936(m,9266874,10,1,1,l1)
d=m.ExcPending
if d!=0{goto a
}
e=Fn11936(m,9266895,10,2,1,l1)
f=m.ExcPending
if f!=0{goto a
}
g=Fn11936(m,9266922,10,4,1,l1)
h=m.ExcPending
if h!=0{goto a
}
i=Fn11936(m,9283331,13,32768,1,l1)
j=m.ExcPending
if j!=0{goto a
}
k=Fn11936(m,9229713,13,8192,1,l1)
l=m.ExcPending
if l!=0{goto a
}
n=Fn11936(m,9267870,13,24576,1,l1)
o=m.ExcPending
if o!=0{goto a
}
p=Fn11936(m,9242336,13,4096,1,l1)
q=m.ExcPending
if q!=0{goto a
}
r=Fn11936(m,9268263,14,49152,1,l1)
s=m.ExcPending
if s!=0{goto a
}
t=Fn11936(m,9222550,15,9,1,l1)
u=m.ExcPending
if u!=0{goto a
}
v=Fn11936(m,9295619,17,4,1,l1)
w=m.ExcPending
if w!=0{goto a
}
x=Fn11936(m,9179397,16,0,1,l1)
y=m.ExcPending
if y!=0{goto a
}
z=Fn11936(m,9328039,17,2,1,l1)
A=m.ExcPending
if A!=0{goto a
}
B=Fn11936(m,9287915,18,1,1,l1)
C=m.ExcPending
if C!=0{goto a
}
D=Fn11936(m,9214621,18,10,1,l1)
E=m.ExcPending
if E!=0{goto a
}
F=Fn11936(m,9268291,20,8,1,l1)
G=m.ExcPending
if G!=0{goto a
}
H=Fn11936(m,9290569,21,12,1,l1)
I=m.ExcPending
if I!=0{goto a
}
J=Fn11936(m,9308384,17,13,1,l1)
K=m.ExcPending
if K!=0{goto a
}
L=Fn11936(m,9302717,19,7,1,l1)
M=m.ExcPending
if M!=0{goto a
}
N=Fn11936(m,9321194,18,6,1,l1)
O=m.ExcPending
if O!=0{goto a
}
P=Fn11936(m,9207474,16,5,1,l1)
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn11936(m,9241407,19,14,1,l1)
S=m.ExcPending
if S!=0{goto a
}
T=Fn11936(m,9299039,19,15,1,l1)
U=m.ExcPending
if U!=0{goto a
}
V=Fn11936(m,9282375,23,11,1,l1)
W=m.ExcPending
if W!=0{goto a
}
X=Fn11936(m,9268884,18,3,1,l1)
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn11936(m,9167156,21,-1,1,l1)
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn11936(m,9176019,16,0,1,l1)
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn11936(m,9176075,18,1,1,l1)
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn11936(m,9268206,16,2,1,l1)
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn11936(m,9287973,17,30,1,l1)
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn11936(m,9285094,25,83,1,l1)
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn11936(m,9248823,25,84,1,l1)
am=m.ExcPending
if am!=0{goto a
}
an=Fn11936(m,9175962,17,0,1,l1)
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn11936(m,9244005,18,1,1,l1)
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn11936(m,9180761,18,2,1,l1)
as=m.ExcPending
if as!=0{goto a
}
at=Fn11936(m,9176036,17,3,1,l1)
au=m.ExcPending
if au!=0{goto a
}
av=Fn11936(m,9176001,17,4,1,l1)
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn11936(m,9284484,17,5,1,l1)
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn11936(m,9315475,25,6,1,l1)
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn11936(m,9321450,17,7,1,l1)
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn11936(m,9249397,23,18,1,l1)
aE=m.ExcPending
if aE!=0{goto a
}
aF=Fn11936(m,9175980,20,19,1,l1)
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn11936(m,9175879,17,4,1,l1)
aI=m.ExcPending
if aI==0{return 0
}
a:return 0
}
func Fn6059(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,ag,b,ah,ai,aj,D,i,E,ak,al,am,an,ao,q,r int32
var j,ap,F,G,s,d,t,e,u,aq,ar,v,H,I,J,l int32
var n,as,at,au,K,L,w,f,x,g,y,av,aw,z,N,O int32
var P,o,p,ax,ay,az,A,aA,aB,c,Q,aC,aD,aE,aF,aG int32
var R,aH,aI,aJ,S,aK,T,aL,U,aM,aN,aO,aP,V,W,aQ int32
var aR,B,aS,aT,X,Y,aU,aV,aW,aX,Z,aY,h int32
var C,aa,aZ,a0,ab int64
var ac,ad,a1,a2,ae,af float64
_,_=aC,aV
k=0
C=0
ag=m.G0
b=ag-112
m.G0=b
*_i32(a,uint32(b)+104)=k
*_i32(a,uint32(b)+100)=k
*_i32(a,uint32(b)+96)=k
*_i64(a,uint32(b)+88)= -1
*_i64(a,uint32(b)+80)=C
*_i64(a,uint32(b)+64)=C
*_i64(a,uint32(b)+56)=C
ah= *_i32(a,uint32(l0)+28)
ai=int32(*_u8(a,uint32(l0)+24))
aj= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(b)+4)=aj
D=16
*_i32(a,uint32(b+D))=b+88
*_i32(a,uint32(b+20))=b- -64
*_i32(a,uint32(b+24))=b+96
*_i32(a,uint32(b+28))=b+72
*_i32(a,uint32(b+32))=b+80
*_i32(a,uint32(b+36))=b+56
*_i32(a,uint32(b+40))=b+104
*_i32(a,uint32(b))=b+108
*_i32(a,uint32(b)+8)=b+100
*_i32(a,uint32(b)+12)=b+76
i= -1
if ai==8{goto h
}
E=k
i:ak=Fn11539(m,ah,E,9602834,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak== -1{h=i
goto b
}
if l1==0{goto j
}
k:ac= *_f64(a,uint32(b)+64)
if base.F64_gt(ac,float64(2.147483647e+09))!=0{goto l
}
ad= *_f64(a,uint32(b)+56)
if base.F64_gt(ad,float64(2.147483647e+09))!=0{goto m
}
aa= *_i64(a,uint32(b)+80)
if 2147483648<=uint64(aa){goto n
}
q=0
r= *_i32(a,uint32(b)+76)
if r==q{A=q
goto f
}
j= *_i32(a,uint32(b)+100)
ap=int32(*_u8(a,uint32(j)))
if ap==47{goto c
}
if uint32(r)<7{A=q
goto f
}
F=9439051
G=int32(*_u8(a,uint32(j)))
if G!=0{goto o
}
J=F
p:l=J
n=0
d:as=Fn37838(m,n)
a=m.M
at=int32(*_u8(a,uint32(l)))
au=Fn37838(m,at)
a=m.M
if as-au==0{goto c
}
K=9439286
L=int32(*_u8(a,uint32(j)))
if L!=0{goto q
}
P=K
r:o=P
p=0
e:ax=Fn37838(m,p)
a=m.M
ay=int32(*_u8(a,uint32(o)))
az=Fn37838(m,ay)
a=m.M
A=base.B2i32(ax-az==0)
f:aZ= *_i64(a,uint32(b)+88)
if aZ!= -1{goto c
}
if A!=0{goto c
}
*_i64(a,uint32(b)+88)=6379
c:aA= *_i32(a,uint32(b)+108)
aB= *_i32(a,uint32(aA))
c=aB-8
Q= *_i32(a,uint32(c))
if Q!=0{goto s
}
R=r
ae=ac
af=ad
ab=aa
t:aH= *_i32(a,uint32(b)+100)
aI= *_i32(a,uint32(b)+88)
aJ= *_i32(a,uint32(b)+96)
S=Fn6589(m,aH,R,aI,ae,af,l1,aJ,ab)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(c))=S
T= *_i32(a,uint32(b)+104)
if T==0{B=S
goto g
}
aL= *_i32(a,uint32(T))
U=Fn13251(m,aL,8783558,6)
a=m.M
if U!=0{goto u
}
v:aO= *_i32(a,uint32(b)+104)
aP= *_i32(a,uint32(aO))
V=Fn13251(m,aP,8822008,4)
a=m.M
W= *_i32(a,uint32(c))
if V==0{B=W
goto g
}
Fn6481(m,W,V)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(c))
B=aR
g:aS=Fn6491(m,B)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto w
}
X= *_i32(a,uint32(c))
Y= *_i32(a,uint32(X)+176)
if Y!=0{goto x
}
Z=X
y:Fn6596(m,Z)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(c))=0
h=i
b:m.G0=b+112
return h
h:E=l0+D
goto i
a:return 0
j: *_i32(a,uint32(b)+96)=0
goto k
l:Fn13880(m,8453275,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
h=i
goto b
m:Fn13880(m,8453516,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
h=i
goto b
n:Fn13880(m,8800692,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h=i
goto b
o:s=j+1
d=F
t=6
e=G
z:u=int32(*_u8(a,uint32(d)))
if u==0{l=d
n=e
goto d
}
if t==0{l=d
n=e
goto d
}
if e!=u{goto A
}
B:v=1
H=d+v
I=int32(*_u8(a,uint32(s)))
if I!=0{s=s+v
d=H
t=t-v
e=I
goto z
}
J=H
goto p
A:aq=Fn37838(m,e)
a=m.M
ar=Fn37838(m,u)
a=m.M
if aq!=ar{l=d
n=e
goto d
}
goto B
q:w=j+1
f=K
x=6
g=L
C:y=int32(*_u8(a,uint32(f)))
if y==0{o=f
p=g
goto e
}
if x==0{o=f
p=g
goto e
}
if g!=y{goto D
}
E:z=1
N=f+z
O=int32(*_u8(a,uint32(w)))
if O!=0{w=w+z
f=N
x=x-z
g=O
goto C
}
P=N
goto r
D:av=Fn37838(m,g)
a=m.M
aw=Fn37838(m,y)
a=m.M
if av!=aw{o=f
p=g
goto e
}
goto E
s:aC=Fn6490(m,Q,0,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(c))
Fn6596(m,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
a0= *_i64(a,uint32(b)+80)
a1= *_f64(a,uint32(b)+56)
a2= *_f64(a,uint32(b)+64)
aG= *_i32(a,uint32(b)+76)
R=aG
ae=a2
af=a1
ab=a0
goto t
u:aM= *_i32(a,uint32(c))
Fn6588(m,aM,U)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto v
w:h=0
goto b
x:aU= *(*int32)(unsafe.Add(a,_consts[61]))
aV=Fn11970(m,aU,Y+20,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(c))
Z=aX
goto y
}
func Fn6242(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,c,A,B,C,i,j,D,E,k,F,G,b,H,I,J int32
var K,L,N,l,n,O,P,o,p,Q,q,R,S,T,f,r int32
var s,g,U,t,V,W,X,Y,Z,d,aa,ab,ac,ad,ae,u int32
var af,ag,ah,ai,e,aj,ak,v,al,h,am,w,an int32
var ao,x,y,ap,aq int64
_=I
z=m.G0
c=z-32
m.G0=c
*_i64(a,uint32(c)+16)=1
A= *_i32(a,uint32(l0)+28)
B=int32(*_u8(a,uint32(l0)+24))
C= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(c)+4)=C
*_i32(a,uint32(c))=c+24
i=16
*_i32(a,uint32(c)+8)=c+i
if B==8{goto e
}
j=0
f:D=Fn11539(m,A,j,8784391,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto g
}
k= *_i32(a,uint32(c)+24)
F=int32(*_u8(a,uint32(k)+8))
if F==8{goto h
}
i:H= *(*int32)(unsafe.Add(a,_consts[61]))
I=Fn11970(m,H,8421528,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+32
return
e:j=l0+i
goto f
a:return
g: *_i32(a,uint32(l1)+8)=2
goto b
k:ao= *_i64(a,uint32(c)+16)
x=1
y=ao-x
if uint64(y)<=uint64(x){goto l
}
u=0
Fn10898(m,u,2,8814008,u)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:K=Fn6590(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if 0<=K{goto k
}
Fn6055(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto j
h:G= *_i32(a,uint32(k))
b= *_i32(a,uint32(G-8))
if b!=0{goto m
}
goto i
c:e= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto n
}
h= *_i32(a,uint32(e)+8)
am= *_i32(a,uint32(e)+12)
w= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=w
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=h
if w&65280==0{goto b
}
an= *_i32(a,uint32(h))
*_i32(a,uint32(h))=an+1
goto b
o:Fn11415(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*_u16(a,uint32(b)+148))
ai=ah|1
*_u16(a,uint32(b)+148)=uint16(ai)
goto c
l:if base.I32_wrap_i64(y)==1{goto p
}
o=int32(*_u16(a,uint32(b)+148))
if o&1!=0{goto c
}
if o&2!=0{goto q
}
Y=Fn6489(m,b,9835830,15)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<0{goto r
}
d=Fn6501(m,b,c+28)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if d==0{goto s
}
ab=int32(*_u8(a,uint32(d)))
if ab!=43{goto d
}
ac=int32(*_u8(a,uint32(d)+1))
if ac!=79{goto d
}
ad=int32(*_u8(a,uint32(d)+2))
if ad==75{goto o
}
d:Fn11415(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p:l=int32(*_u16(a,uint32(b)+148))
if l&1!=0{goto t
}
if l!=0{goto c
}
P=2
*_u16(a,uint32(b)+148)=uint16(P)
goto c
t:n=0
Fn10898(m,n,1,9601415,n)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
q:p= *_i32(a,uint32(b)+164)
if p!=0{goto u
}
v:Fn13748(m,b+164,15)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+164)
T= *_i32(a,uint32(b)+168)
f=T
r=S
w:s=f+r
ap= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(s)+7)=ap
aq= *(*int64)(unsafe.Add(a,_consts[63]))
*_i64(a,uint32(s))=aq
*_i32(a,uint32(b)+168)=f+15
g=Fn6595(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
t=0
*_i32(a,uint32(g))=t
*_i32(a,uint32(g)+8)=t
V=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(g)+4)=uint8(V)
W=int32(*_u16(a,uint32(b)+148))
X=W|1
*_u16(a,uint32(b)+148)=uint16(X)
goto c
u:Q= *_i32(a,uint32(b)+172)
q= *_i32(a,uint32(b)+168)
if 15<uint32(Q-q){f=q
r=p
goto w
}
goto v
r: *_i32(a,uint32(l1)+8)=2
goto b
s: *_i32(a,uint32(l1)+8)=2
goto b
n:ak= *_i32(a,uint32(l0)+20)
v= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=v
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=e
if v&65280==0{goto b
}
al= *_i32(a,uint32(e))
*_i32(a,uint32(e))=al+1
goto b
}
func Fn6373(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,K,b,L,l,N,O,P,Q,h,q,R,S,r,T,U int32
var V,s,W,t,u,d,X,Y,v,Z,w,aa,x,ab,y,ac int32
var ad,ae,af,n,z,ag,ah,e,A,i,ai,aj,B,ak,C,o int32
var D,al,am,an,j,E,ao,ap,aq,p,F,ar,as,f,G,at int32
var au,H,av,aw,ax,ay,I,J,az,aA,aB,aC,aD,aE,c int32
var g int64
k=0
K=m.G0
b=K-80
m.G0=b
*_i32(a,uint32(b)+72)=k
*_i32(a,uint32(b)+68)=k
g=0
*_i64(a,uint32(b)+56)=g
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i32(a,uint32(b)+24)=k
*_i64(a,uint32(b)+16)=g
L= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+76
*_i32(a,uint32(b)+4)=b+72
*_i32(a,uint32(b)+8)=b+68
l= -1
N=Fn11538(m,L,9154928,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N== -1{c=l
goto b
}
P= *_i32(a,uint32(b)+76)
Q= *_i32(a,uint32(P))
h= *_i32(a,uint32(Q)+24)
if h==0{c=l
goto b
}
q= *_i32(a,uint32(b)+72)
if q==0{goto f
}
R= *_i32(a,uint32(q))
S= *_i32(a,uint32(R)+24)
if S==h{goto f
}
r=0
Fn10898(m,r,2,9601045,r)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=l
b:m.G0=b+80
return c
a:return 0
f:U=Fn37997(m,l2)
a=m.M
switch U-6{case 0:goto i
case 1,2,4,6,9:goto j
case 3:u=34
goto g
case 5:goto k
case 7,10:goto l
case 8:goto m
default:}
d=2
c:X= *_i32(a,uint32(b)+68)
Fn6365(m,b+32,X,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v=0
Z=int32(*_u8(a,uint32(b)+32))
w=h+1
aa= *_i32(a,uint32(b)+72)
if aa!=0{goto n
}
x=v
o:ab= *_i32(a,uint32(b)+36)
if ab!=0{goto p
}
y=0
q:ac=Fn37997(m,l2)
a=m.M
Fn6483(m,b+16,Z+(x+w+y),l2,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn6521(m,b+16,base.I64_extend_i32_s(h))
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+76)
n= *_i32(a,uint32(af))
z= *_i32(a,uint32(n)+20)
if z!=0{goto r
}
s:ao= *_i32(a,uint32(b)+72)
if ao==0{goto e
}
Fn6484(m,b+16,9207132,7)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+72)
p= *_i32(a,uint32(aq))
F= *_i32(a,uint32(p)+20)
if F==0{goto e
}
ar= *_i32(a,uint32(p)+8)
as= *_i32(a,uint32(p)+16)
f=as
G=F
t:at=int32(*_u8(a,uint32(f+8)))
switch at{case 0:goto h
default:H=f
case 10:goto u
}
v:av=Fn6374(m,b+16,H)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!= -1{goto h
}
ax= *_i32(a,uint32(b)+16)
Fn11415(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c= -1
goto b
g:d=u
goto c
k:W=Fn37998(m,l2,9295373,11)
a=m.M
if W!=0{goto w
}
t=31
x:u=t
goto g
j:base.Wasm_trap_unreachable()
for{}
m:d=16
goto c
l:d=18
goto c
i:V=Fn37998(m,l2,9305456,6)
a=m.M
if V!=0{goto y
}
s=30
z:d=s
goto c
y:s=66
goto z
w:t=16
goto x
n:x=w
goto o
p:y=2
goto q
r:ag= *_i32(a,uint32(n)+8)
ah= *_i32(a,uint32(n)+16)
e=ah
A=z
i=v
A:ai=int32(*_u8(a,uint32(e+8)))
switch ai{case 0:j=i
goto d
default:B=e
case 10:goto B
}
C:Fn6527(m,b+16,B,l1,l5)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if l5==0{j=i
goto d
}
C=i&65535
o=int32(*_u16(a,uint32(l5)))
if C==0{j=o
goto d
}
if C==o&65535{j=o
goto d
}
D=0
Fn10898(m,D,2,8476536,D)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(b)+16)
Fn11415(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c= -1
goto b
d:E=A-1
if E!=0{e=e+(32-ag<<2&16)
A=E
i=j
goto A
}
goto s
B:aj= *_i32(a,uint32(e))
B=aj+8
goto C
e:J= *_i32(a,uint32(b)+36)
if J!=0{goto D
}
E:aB=int32(*_u8(a,uint32(b)+32))
if aB==1{goto F
}
G:aD= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=aD
aE= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=aE
c=0
goto b
h:I=G-1
if I!=0{f=f+(32-ar<<2&16)
G=I
goto t
}
goto e
u:au= *_i32(a,uint32(f))
H=au+8
goto v
D:Fn6484(m,b+16,9292668,9)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn6524(m,b+16,J)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto E
F:Fn6484(m,b+16,9220026,10)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(l6))= -559038242
goto G
}
func Fn6920(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,b,e,x,y,z,d,A,B,C,g,D,k,E,l,F int32
var G,i,H,I,n,J,o,K,p,L,N,q,O,P,Q,R int32
var S,T,U,V,W,r,X,Y,Z,h,c,aa,ab,ac,ad,s int32
var ae,af,ag,ah,t,ai,f,aj,ak,u,al,j,am,v,an int32
_=R
w=m.G0
b=w-48
m.G0=b
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+36)=0
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=b+32
*_i32(a,uint32(b)+20)=b+36
*_i32(a,uint32(b)+16)=b+44
y=Fn11538(m,x,9599847,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto d
}
d=e-83320
A= *_i32(a,uint32(d))
B=int32(*_u16(a,uint32(A)+148))
*_u16(a,uint32(e-83304))=uint16(base.B2i32(B!=1))
C= *_i32(a,uint32(b)+44)
g=Fn6884(m,d,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if g<0{goto e
}
k= *_i32(a,uint32(b)+36)
if k!=0{goto f
}
i=0
H=Fn6514(m,i,i,b+40,9281144,9844351,i)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
n=H
g:J= *_i32(a,uint32(b)+40)
o=43
K= *_i32(a,uint32(b)+36)
if K!=0{goto h
}
p=o
i:L= *_i32(a,uint32(d))
N=int32(*_u16(a,uint32(L)+148))
if N==1{goto j
}
q=p
k:O=Fn6956(m,d,g,J,n,q)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O<0{goto l
}
V= *_i32(a,uint32(b)+40)
Fn11415(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
r= *_i32(a,uint32(b)+36)
X= *_i32(a,uint32(d))
Y=int32(*_u16(a,uint32(X)+148))
if Y!=1{goto m
}
h=e-17756
c=Fn11436(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if r!=0{goto n
}
*_i64(a,uint32(c)+8)=0
*_u16(a,uint32(c)+4)=uint16(g)
*_i32(a,uint32(c))=4992
af= *_i32(a,uint32(d))
ag=int32(*_u8(a,uint32(af)+200))
*_u8(a,uint32(c)+16)=uint8(ag)
ah= *_i32(a,uint32(h))
if ah==0{goto o
}
t=e-17752
ai= *_i32(a,uint32(t))
*_i32(a,uint32(ai)+12)=c
*_i32(a,uint32(t))=c
c:f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto p
}
j= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
v= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=v
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=j
if v&65280==0{goto b
}
an= *_i32(a,uint32(j))
*_i32(a,uint32(j))=an+1
b:m.G0=b+48
return
a:return
d: *_i32(a,uint32(l1)+8)=2
goto b
e: *_i32(a,uint32(l1)+8)=2
goto b
f: *_i32(a,uint32(b))=k
E= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+4)=E
l=0
F=Fn6514(m,l,l,b+40,9281144,8635180,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=F
goto g
h:p=36
goto i
j:q=o
goto k
l:Q= *(*int32)(unsafe.Add(a,_consts[64]))
R=Fn11970(m,Q,8968569,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+40)
Fn11415(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:if r==0{*_i32(a,uint32(l1)+8)=3
goto b
}
Fn6976(m,l0,l1,d,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
n: *_i64(a,uint32(c)+8)=0
*_u16(a,uint32(c)+4)=uint16(g)
*_i32(a,uint32(c))=4977
ab= *_i32(a,uint32(d))
ac=int32(*_u8(a,uint32(ab)+200))
*_u8(a,uint32(c)+16)=uint8(ac)
ad= *_i32(a,uint32(h))
if ad!=0{s=e-17752
ae= *_i32(a,uint32(s))
*_i32(a,uint32(ae)+12)=c
*_i32(a,uint32(s))=c
goto c
}
*_i32(a,uint32(h))=c
*_i32(a,uint32(e-17752))=c
goto c
o: *_i32(a,uint32(h))=c
*_i32(a,uint32(e-17752))=c
goto c
p:ak= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=u
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if u&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn8006(m*base.Module,l0 int32,l1 int32){a:=m.M
var bO,c,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,e,b0,ax int32
var ay,b1,b2,b,Z,aa,b3,d,b4,ab,y,az,ac,aA,aB,z int32
var b5,aC,aD,b6,b7,b8,b9,ca,q,g,cb,A,cc,cd,ce,aE int32
var cf,r,h,cg,B,ch,ci,cj,aF,aG,ck,aH,cl,cm,cn,ad int32
var aI,co,aJ,ae,C,cp,aK,af,D,aL,aM,cq,ag,aN,aO,aP int32
var E,cr,aQ,aR,ah,aS,cs,aT,ai,F,ct,aU,aj,G,aV,aW int32
var cu,ak,aX,aY,aZ,H,cv,a0,a1,al,a2,cw,a3,am,I,cx int32
var a4,an,J,a5,a6,cy,ao,a7,a8,a9,K,cz,ba,bb,ap,bc int32
var cA,bd,aq,L,cB,be,ar,N,bf,bg,cC,as,bh,bi,bj,O int32
var cD,bk,bl,at,bm,cE,bn,au,P,cF,bo,av,Q,bp,bq,cG int32
var aw,br,bs,bt,R,cH,bu,bv,i,cI,f,cJ,bw,bx,by,bz int32
var bA,cK,S,bB,cL,cM,bC,cN,cO,bD,bE,cP,cQ,cR,s,j int32
var cS,T,cT,cU,cV,bF,cW,t,k,cX,U,cY,cZ,c0,bG,bH int32
var bI,c1,u,l,c2,V,c3,c4,c5,bJ,bK,c6,v,n,c7,W int32
var c8,c9,da,bL,db,w,o,dc,X,dd,de,df,bM,dg,x,p int32
var dh,Y,di,dj,dk,bN,dl,dm,dn,do,dp int32
var dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB int64
_,_,_,_=b6,b7,b8,dn
bO=m.G0
c=bO-32
m.G0=c
bP= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+12)=c+16
*_i32(a,uint32(c)+8)=c+24
*_i32(a,uint32(c)+4)=c+20
*_i32(a,uint32(c))=c+28
bQ=Fn11538(m,bP,8549570,c)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ== -1{goto c
}
bU= *_i32(a,uint32(c)+20)
if bU!=1120{goto d
}
bX= *_i32(a,uint32(c)+16)
if bX!=32{goto e
}
e=Fn11440(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*_i32(a,uint32(e)+16)=32
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
ax=e+20
ay= *_i32(a,uint32(c)+28)
b1= *_i32(a,uint32(c)+24)
b2=m.G0
b=b2-4000
m.G0=b
Z=0
aa=base.I32_wrap_i64(int64(32))
b3=m.G0
d=b3-240
m.G0=d
Fn2843(m,d)
a=m.M
b4=7936
*_u16(a,uint32(d)+228)=uint16(b4)
*_i32(a,uint32(d)+224)=Z
if aa!=0{goto f
}
g:b6=Fn37024(m,d,b+3744,96)
a=m.M
m.G0=d+240
dq= *_i64(a,uint32(b)+3800)
*_i64(a,uint32(b)+3736)=dq
dr= *_i64(a,uint32(b)+3792)
*_i64(a,uint32(b)+3728)=dr
ds= *_i64(a,uint32(b)+3784)
*_i64(a,uint32(b)+3720)=ds
dt= *_i64(a,uint32(b)+3776)
*_i64(a,uint32(b)+3712)=dt
du= *_i64(a,uint32(b)+3768)
*_i64(a,uint32(b)+3704)=du
dv= *_i64(a,uint32(b)+3760)
*_i64(a,uint32(b)+3696)=dv
dw= *_i64(a,uint32(b)+3752)
*_i64(a,uint32(b)+3688)=dw
dx= *_i64(a,uint32(b)+3744)
*_i64(a,uint32(b)+3680)=dx
dy= *_i64(a,uint32(b)+3808)
*_i64(a,uint32(b)+32)=dy
dz= *_i64(a,uint32(b)+3816)
*_i64(a,uint32(b)+40)=dz
dA= *_i64(a,uint32(b)+3824)
*_i64(a,uint32(b)+48)=dA
dB= *_i64(a,uint32(b)+3832)
*_i64(a,uint32(b)+56)=dB
b7=Fn36931(m,b+2496,b+96,b+3680)
a=m.M
b8=Fn36997(m,b- -64,b+32)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=m.G0
q=ca-16
*_i32(a,uint32(q)+12)=b+3744
g=0
h:cb= *_i32(a,uint32(q)+12)
A=0
*_u8(a,uint32(cb+g))=uint8(A)
cc= *_i32(a,uint32(q)+12)
*_u8(a,uint32(cc+g+1))=uint8(A)
cd= *_i32(a,uint32(q)+12)
*_u8(a,uint32(cd+g+2))=uint8(A)
ce= *_i32(a,uint32(q)+12)
*_u8(a,uint32(ce+g+3))=uint8(A)
aE=g+4
if 96!=aE{g=aE
goto h
}
cf=m.G0
r=cf-16
*_i32(a,uint32(r)+12)=b+3680
h=0
i:cg= *_i32(a,uint32(r)+12)
B=0
*_u8(a,uint32(cg+h))=uint8(B)
ch= *_i32(a,uint32(r)+12)
*_u8(a,uint32(ch+h+1))=uint8(B)
ci= *_i32(a,uint32(r)+12)
*_u8(a,uint32(ci+h+2))=uint8(B)
cj= *_i32(a,uint32(r)+12)
*_u8(a,uint32(cj+h+3))=uint8(B)
aF=h+4
if 64!=aF{h=aF
goto i
}
aG= -1
ck=Fn36939(m,b+3680,ay,b+96)
a=m.M
if ck==0{goto j
}
bK=aG
k:c6=m.G0
v=c6-16
*_i32(a,uint32(v)+12)=b+96
n=0
l:c7= *_i32(a,uint32(v)+12)
W=0
*_u8(a,uint32(c7+n))=uint8(W)
c8= *_i32(a,uint32(v)+12)
*_u8(a,uint32(c8+n+1))=uint8(W)
c9= *_i32(a,uint32(v)+12)
*_u8(a,uint32(c9+n+2))=uint8(W)
da= *_i32(a,uint32(v)+12)
*_u8(a,uint32(da+n+3))=uint8(W)
bL=n+4
if 2400!=bL{n=bL
goto l
}
db=m.G0
w=db-16
*_i32(a,uint32(w)+12)=b+32
o=0
m:dc= *_i32(a,uint32(w)+12)
X=0
*_u8(a,uint32(dc+o))=uint8(X)
dd= *_i32(a,uint32(w)+12)
*_u8(a,uint32(dd+o+1))=uint8(X)
de= *_i32(a,uint32(w)+12)
*_u8(a,uint32(de+o+2))=uint8(X)
df= *_i32(a,uint32(w)+12)
*_u8(a,uint32(df+o+3))=uint8(X)
bM=o+4
if 32!=bM{o=bM
goto m
}
m.G0=b+4000
if bK!=0{goto n
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
dp=0
*_u8(a,uint32(e)+52)=uint8(dp)
b:m.G0=c+32
return
a:return
c:bS= *(*int32)(unsafe.Add(a,_consts[65]))
Fn7880(m,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
d:bV= *(*int32)(unsafe.Add(a,_consts[66]))
Fn11514(m,bV,1,8839128,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto b
e:bY= *(*int32)(unsafe.Add(a,_consts[66]))
Fn11514(m,bY,2,8838746,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto b
f:ab=Z
y=Z
o:if ab==136{goto p
}
ac=ab
q:aA=136-ac
aB=aa-y
if uint32(aA)<uint32(aB){goto r
}
z=aB
s:Fn36923(m,d,b1+y,ac,z)
a=m.M
b5= *_i32(a,uint32(d)+224)
aC=b5+z
*_i32(a,uint32(d)+224)=aC
aD=z+y
if uint32(aD)<uint32(aa){ab=aC
y=aD
goto o
}
goto g
p:Fn36922(m,d)
a=m.M
az=0
*_i32(a,uint32(d)+224)=az
ac=az
goto q
r:z=aA
goto s
j:aH=ay+1088
cl=Fn36996(m,b,b+32,aH)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl!=0{goto t
}
Fn2843(m,b+3744)
a=m.M
cn=0
*_u8(a,uint32(b+3980))=uint8(cn)
*_i32(a,uint32(b+3976))=32
*_i64(a,uint32(b+3968))=584115552256
ad=b+3744
aI=b+3980
co=int32(*_u8(a,uint32(aI)))
if co!=0{goto u
}
v:ae=base.I32_wrap_i64(int64(32))
if ae!=0{goto w
}
x:ah=b+3744
aS=b+3980
cs=int32(*_u8(a,uint32(aS)))
if cs!=0{goto y
}
z:ai=base.I32_wrap_i64(int64(32))
if ai!=0{goto A
}
B:al=b+3744
a2=b+3980
cw=int32(*_u8(a,uint32(a2)))
if cw!=0{goto C
}
D:am=base.I32_wrap_i64(int64(32))
if am!=0{goto E
}
F:ap=b+3744
bc=b+3980
cA=int32(*_u8(a,uint32(bc)))
if cA!=0{goto G
}
H:aq=base.I32_wrap_i64(int64(32))
if aq!=0{goto I
}
J:at=b+3744
bm=b+3980
cE=int32(*_u8(a,uint32(bm)))
if cE!=0{goto K
}
L:au=base.I32_wrap_i64(int64(6))
if au!=0{goto M
}
N:i=b+3744
cI=m.G0
f=cI-16
m.G0=f
cJ=int32(*_u8(a,uint32(b+3980)))
if cJ!=0{goto O
}
bw=b+3968
bx= *_i32(a,uint32(bw))
by=b+3972
bz= *_i32(a,uint32(by))
if bx==bz{goto P
}
S=bx
bB=bz
Q:if bB-1==S{goto R
}
cM=6
*_u8(a,uint32(f)+15)=uint8(cM)
bC=1
Fn36923(m,i,f+15,S,bC)
a=m.M
cN=128
*_u8(a,uint32(f)+15)=uint8(cN)
cO= *_i32(a,uint32(b+3972))
bD=cO-bC
S:Fn36923(m,i,f+15,bD,1)
a=m.M
Fn36922(m,i)
a=m.M
T:bE=0
cP= *_i32(a,uint32(b+3976))
Fn36924(m,i,ax,bE,cP)
a=m.M
cQ=1
*_u8(a,uint32(b+3980))=uint8(cQ)
*_i32(a,uint32(b+3968))=bE
m.G0=f+16
cR=m.G0
s=cR-16
*_i32(a,uint32(s)+12)=b+3744
j=0
U:cS= *_i32(a,uint32(s)+12)
T=0
*_u8(a,uint32(cS+j))=uint8(T)
cT= *_i32(a,uint32(s)+12)
*_u8(a,uint32(cT+j+1))=uint8(T)
cU= *_i32(a,uint32(s)+12)
*_u8(a,uint32(cU+j+2))=uint8(T)
cV= *_i32(a,uint32(s)+12)
*_u8(a,uint32(cV+j+3))=uint8(T)
bF=j+4
if 256!=bF{j=bF
goto U
}
cW=m.G0
t=cW-16
*_i32(a,uint32(t)+12)=b+3680
k=0
V:cX= *_i32(a,uint32(t)+12)
U=0
*_u8(a,uint32(cX+k))=uint8(U)
cY= *_i32(a,uint32(t)+12)
*_u8(a,uint32(cY+k+1))=uint8(U)
cZ= *_i32(a,uint32(t)+12)
*_u8(a,uint32(cZ+k+2))=uint8(U)
c0= *_i32(a,uint32(t)+12)
*_u8(a,uint32(c0+k+3))=uint8(U)
bG=k+4
if 32!=bG{k=bG
goto V
}
bH=0
bI=b
W:c1=m.G0
u=c1-16
*_i32(a,uint32(u)+12)=bI
l=0
X:c2= *_i32(a,uint32(u)+12)
V=0
*_u8(a,uint32(c2+l))=uint8(V)
c3= *_i32(a,uint32(u)+12)
*_u8(a,uint32(c3+l+1))=uint8(V)
c4= *_i32(a,uint32(u)+12)
*_u8(a,uint32(c4+l+2))=uint8(V)
c5= *_i32(a,uint32(u)+12)
*_u8(a,uint32(c5+l+3))=uint8(V)
bJ=l+4
if 32!=bJ{l=bJ
goto X
}
bK=bH
goto k
t:bH=aG
bI=b+3680
goto W
u:Fn36922(m,ad)
a=m.M
aJ=0
*_i32(a,uint32(b+3968))=aJ
*_u8(a,uint32(aI))=uint8(aJ)
goto v
w:C=b+3968
cp= *_i32(a,uint32(C))
aK=b+3972
af=cp
D=0
Y:aL= *_i32(a,uint32(aK))
if aL==af{goto Z
}
ag=af
aN=aL
aa:aO=aN-ag
aP=ae-D
if uint32(aO)<uint32(aP){goto ab
}
E=aP
ac:Fn36923(m,ad,b+3680+D,ag,E)
a=m.M
cr= *_i32(a,uint32(C))
aQ=cr+E
*_i32(a,uint32(C))=aQ
aR=E+D
if uint32(aR)<uint32(ae){af=aQ
D=aR
goto Y
}
goto x
Z:Fn36922(m,ad)
a=m.M
aM=0
*_i32(a,uint32(C))=aM
cq= *_i32(a,uint32(aK))
ag=aM
aN=cq
goto aa
ab:E=aO
goto ac
y:Fn36922(m,ah)
a=m.M
aT=0
*_i32(a,uint32(b+3968))=aT
*_u8(a,uint32(aS))=uint8(aT)
goto z
A:F=b+3968
ct= *_i32(a,uint32(F))
aU=b+3972
aj=ct
G=0
ad:aV= *_i32(a,uint32(aU))
if aV==aj{goto ae
}
ak=aj
aX=aV
af:aY=aX-ak
aZ=ai-G
if uint32(aY)<uint32(aZ){goto ag
}
H=aZ
ah:Fn36923(m,ah,b+G,ak,H)
a=m.M
cv= *_i32(a,uint32(F))
a0=cv+H
*_i32(a,uint32(F))=a0
a1=H+G
if uint32(a1)<uint32(ai){aj=a0
G=a1
goto ad
}
goto B
ae:Fn36922(m,ah)
a=m.M
aW=0
*_i32(a,uint32(F))=aW
cu= *_i32(a,uint32(aU))
ak=aW
aX=cu
goto af
ag:H=aY
goto ah
C:Fn36922(m,al)
a=m.M
a3=0
*_i32(a,uint32(b+3968))=a3
*_u8(a,uint32(a2))=uint8(a3)
goto D
E:I=b+3968
cx= *_i32(a,uint32(I))
a4=b+3972
an=cx
J=0
ai:a5= *_i32(a,uint32(a4))
if a5==an{goto aj
}
ao=an
a7=a5
ak:a8=a7-ao
a9=am-J
if uint32(a8)<uint32(a9){goto al
}
K=a9
am:Fn36923(m,al,aH+J,ao,K)
a=m.M
cz= *_i32(a,uint32(I))
ba=cz+K
*_i32(a,uint32(I))=ba
bb=K+J
if uint32(bb)<uint32(am){an=ba
J=bb
goto ai
}
goto F
aj:Fn36922(m,al)
a=m.M
a6=0
*_i32(a,uint32(I))=a6
cy= *_i32(a,uint32(a4))
ao=a6
a7=cy
goto ak
al:K=a8
goto am
G:Fn36922(m,ap)
a=m.M
bd=0
*_i32(a,uint32(b+3968))=bd
*_u8(a,uint32(bc))=uint8(bd)
goto H
I:L=b+3968
cB= *_i32(a,uint32(L))
be=b+3972
ar=cB
N=0
an:bf= *_i32(a,uint32(be))
if bf==ar{goto ao
}
as=ar
bh=bf
ap:bi=bh-as
bj=aq-N
if uint32(bi)<uint32(bj){goto aq
}
O=bj
ar:Fn36923(m,ap,b- -64+N,as,O)
a=m.M
cD= *_i32(a,uint32(L))
bk=cD+O
*_i32(a,uint32(L))=bk
bl=O+N
if uint32(bl)<uint32(aq){ar=bk
N=bl
goto an
}
goto J
ao:Fn36922(m,ap)
a=m.M
bg=0
*_i32(a,uint32(L))=bg
cC= *_i32(a,uint32(be))
as=bg
bh=cC
goto ap
aq:O=bi
goto ar
K:Fn36922(m,at)
a=m.M
bn=0
*_i32(a,uint32(b+3968))=bn
*_u8(a,uint32(bm))=uint8(bn)
goto L
M:P=b+3968
cF= *_i32(a,uint32(P))
bo=b+3972
av=cF
Q=0
as:bp= *_i32(a,uint32(bo))
if bp==av{goto at
}
aw=av
br=bp
au:bs=br-aw
bt=au-Q
if uint32(bs)<uint32(bt){goto av
}
R=bt
aw:Fn36923(m,at,26718992+Q,aw,R)
a=m.M
cH= *_i32(a,uint32(P))
bu=cH+R
*_i32(a,uint32(P))=bu
bv=R+Q
if uint32(bv)<uint32(au){av=bu
Q=bv
goto as
}
goto N
at:Fn36922(m,at)
a=m.M
bq=0
*_i32(a,uint32(P))=bq
cG= *_i32(a,uint32(bo))
aw=bq
br=cG
goto au
av:R=bs
goto aw
O:Fn36922(m,i)
a=m.M
goto T
P:Fn36922(m,i)
a=m.M
bA=0
*_i32(a,uint32(bw))=bA
cK= *_i32(a,uint32(by))
S=bA
bB=cK
goto Q
R:cL=134
*_u8(a,uint32(f)+15)=uint8(cL)
bD=S
goto S
n:dg=m.G0
x=dg-16
*_i32(a,uint32(x)+12)=ax
p=0
ax:dh= *_i32(a,uint32(x)+12)
Y=0
*_u8(a,uint32(dh+p))=uint8(Y)
di= *_i32(a,uint32(x)+12)
*_u8(a,uint32(di+p+1))=uint8(Y)
dj= *_i32(a,uint32(x)+12)
*_u8(a,uint32(dj+p+2))=uint8(Y)
dk= *_i32(a,uint32(x)+12)
*_u8(a,uint32(dk+p+3))=uint8(Y)
bN=p+4
if 32!=bN{p=bN
goto ax
}
Fn11415(m,e)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *(*int32)(unsafe.Add(a,_consts[66]))
dn=Fn11970(m,dm,8647430,0)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto b
goto b
}
func Fn8061(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aO,aP,b,aQ,A,aR,K,l,B,aS,L,aT,aU,N,n,O int32
var aV,h,i,P,aW,C,Q,R,aX,S,aY,T,U,V,o,W int32
var p,X,Y,Z,aa,ab,ac,c,d,ad,ae,af,ag,ah,ai,aj int32
var ak,aZ,a0,al,am,j,a1,an,a2,D,E,ao,ap,aq,q,ar int32
var r,as,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,at,au,av,aw int32
var e,ax,k,ay,bd,s,be,az,aA,bf,t,aB,bg,aC,aD,bh int32
var u,bi,aE,aF,bj,v,bk,aG,bl,f,F,bm,aH,G,aI,w int32
var x,aJ,bn,bo,aK,H,aL,I,y,bp,z,bq,aM int32
var g,br,bs,bt,bu,bv,bw,bx,by,bz,bA,aN,bB,bC,J,bD int64
_=bB
aO= *_i32(a,uint32(l0)+24)
aP= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(aO-int32(uint32(aP^-1)>>30)&1)<<4+104)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
g=0
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
A=b+56
Fn13598(m,A,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
K=0
*_i32(a,uint32(A)+24)=K
l= *_i32(a,uint32(l0)+24)
if l==K{goto c
}
B=b+88
aS=int32(*_u8(a,uint32(l0)+19))
if aS&2==0{goto h
}
L= *_i32(a,uint32(l0)+216)
if L==0{goto h
}
aT= *(*int32)(unsafe.Add(a,_consts[67]))
aU= *_i32(a,uint32(aT+L))
N=aU
k:n= *_i32(a,uint32(N))
O=n+l<<4
aV=int32(*_u8(a,uint32(l0)))
if aV!=1{goto l
}
V=l&3
if V!=0{goto m
}
ab=B
ac=n
n:if uint32((l-1)&268435455)<3{goto c
}
c=ab
d=ac
o:bt= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=bt
bu= *_i64(a,uint32(d))
*_i64(a,uint32(c))=bu
ad=24
bv= *_i64(a,uint32(d+ad))
*_i64(a,uint32(c+ad))=bv
ae=16
bw= *_i64(a,uint32(d+ae))
*_i64(a,uint32(c+ae))=bw
af=40
bx= *_i64(a,uint32(d+af))
*_i64(a,uint32(c+af))=bx
ag=32
by= *_i64(a,uint32(d+ag))
*_i64(a,uint32(c+ag))=by
ah=48
bz= *_i64(a,uint32(d+ah))
*_i64(a,uint32(c+ah))=bz
ai=56
bA= *_i64(a,uint32(d+ai))
*_i64(a,uint32(c+ai))=bA
aj= -64
ak=d-aj
if ak!=O{c=c-aj
d=ak
goto o
}
c: *_i32(a,uint32(b)+24)=0
aZ= *(*int32)(unsafe.Add(a,_consts[68]))
*_i32(a,uint32(b)+52)=aZ
if l1!=0{goto p
}
bb=Fn13254(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=bb
b:at= *(*int32)(unsafe.Add(a,_consts[68]))
if l0==at{goto d
}
au= *(*int32)(unsafe.Add(a,_consts[69]))
if l0==au{goto d
}
av= *(*int32)(unsafe.Add(a,_consts[70]))
if l0==av{goto d
}
aw=l0
q:e= *_i32(a,uint32(aw)+8)
if e==0{goto e
}
if e==at{goto e
}
if e==au{goto e
}
if e!=av{aw=e
goto q
}
e:ax=0
k=l0+48
ay=Fn13251(m,k,8514874,9)
a=m.M
if ay!=0{goto r
}
s=ax
s: *_i32(a,uint32(b)+32)=s
be= *_i32(a,uint32(s)+12)
if be!=e{goto t
}
az=0
u: *_i32(a,uint32(b)+32)=az
aA=Fn13251(m,k,8506144,9)
a=m.M
if aA!=0{goto v
}
t=ax
w: *_i32(a,uint32(b)+36)=t
aB=0
bg= *_i32(a,uint32(t)+12)
if bg!=e{goto x
}
aC=aB
y: *_i32(a,uint32(b)+36)=aC
aD=Fn13251(m,k,8531966,12)
a=m.M
if aD!=0{goto z
}
u=0
A: *_i32(a,uint32(b)+40)=u
bi= *_i32(a,uint32(u)+12)
if bi!=e{goto B
}
aE=0
C: *_i32(a,uint32(b)+40)=aE
aF=Fn13251(m,k,8506434,11)
a=m.M
if aF!=0{goto D
}
v=aB
E: *_i32(a,uint32(b)+44)=v
bk= *_i32(a,uint32(v)+12)
if bk!=e{goto F
}
aG=0
G: *_i32(a,uint32(b)+44)=aG
bl= *(*int32)(unsafe.Add(a,_consts[71]))
f= *_i32(a,uint32(bl)+304)
aN= *_i64(a,uint32(f)+8)
if aN==0{goto H
}
J=aN
I:F= *_i32(a,uint32(k)+16)
bm= *_i32(a,uint32(k)+12)
aH= *_i32(a,uint32(F+(bm|base.I32_wrap_i64(J))<<2))
if aH== -1{goto J
}
G=aH+F
aI= *_i32(a,uint32(G)+24)
if aI==f{I=G
goto i
}
w=G
x=aI
K:bD= *_i64(a,uint32(w)+16)
if bD!=J{goto f
}
if x==0{goto f
}
aJ= *_i32(a,uint32(x)+16)
bn= *_i32(a,uint32(f)+16)
if aJ!=bn{goto f
}
bo=Fn37983(m,x+20,f+20,aJ)
a=m.M
if bo==0{I=w
goto i
}
f:aK= *_i32(a,uint32(w)+12)
if aK== -1{goto L
}
H=aK+F
aL= *_i32(a,uint32(H)+24)
if aL!=f{w=H
x=aL
goto K
}
I=H
i:y=I
j:if y!=0{goto M
}
z=0
N: *_i32(a,uint32(b)+48)=z
bq= *_i32(a,uint32(z)+12)
if bq!=e{goto O
}
aM=0
P: *_i32(a,uint32(b)+48)=aM
d: *_i32(a,uint32(b)+20)= -1
return A
a:return 0
h:N=l0+32
goto k
l:h=B
i=n
Q:P=4
aW= *_i32(a,uint32(i+P))
C= *_i32(a,uint32(i))
Q=8
R= *_i32(a,uint32(i+Q))
*_i32(a,uint32(h+Q))=R
*_i32(a,uint32(h+P))=aW
*_i32(a,uint32(h))=C
if R&65280!=0{goto R
}
S:S=12
aY= *_i32(a,uint32(i+S))
*_i32(a,uint32(h+S))=aY
T=16
U=i+T
if U!=O{h=h+T
i=U
goto Q
}
goto c
R:aX= *_i32(a,uint32(C))
*_i32(a,uint32(C))=aX+1
goto S
m:o=B
W=V
p=n
T:br= *_i64(a,uint32(p)+8)
*_i64(a,uint32(o)+8)=br
bs= *_i64(a,uint32(p))
*_i64(a,uint32(o))=bs
X=16
Y=o+X
Z=p+X
aa=W-1
if aa!=0{o=Y
W=aa
p=Z
goto T
}
ab=Y
ac=Z
goto n
p:a0= *_i32(a,uint32(l1-4))
*_i32(a,uint32(b)+52)=a0
al= *_i32(a,uint32(l1-32))
am=al&16842751
*_i32(a,uint32(b)+24)=am
if l2==0{*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+24)=am|33554432
ba= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ba+1
goto b
}
if al&16777216!=0{goto U
}
j= *(*int32)(unsafe.Add(a,_consts[70]))
if j!=l0{goto V
}
W:a3=Fn8039(m,l1-56)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(a3))
a6=Fn13279(m,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=a6
goto b
U: *_i32(a,uint32(b)+8)=0
goto b
X: *_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=l1
a8= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=a8+1
a9= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=a9|33554432
goto b
V:a1=int32(*_u8(a,uint32(j)+16))
if a1&1!=0{goto Y
}
aq=l0
Z:q= *_i32(a,uint32(aq)+8)
ar=base.B2i32(q==j)
if q==j{r=ar
goto g
}
if q!=0{aq=q
goto Z
}
r=ar
g:as=r
aa:if as==0{goto X
}
goto W
Y:an= *_i32(a,uint32(l0)+312)
if an==0{goto ab
}
a2= *_i32(a,uint32(l0)+328)
D=a2
E=an-1
ac:ao= *_i32(a,uint32(D))
ap=base.B2i32(ao==j)
if ao==j{r=ap
goto g
}
if E!=0{D=D+4
E=E-1
goto ac
}
r=ap
goto g
ab:as=0
goto aa
r:bd= *_i32(a,uint32(ay))
s=bd
goto s
t:az=s
goto u
v:bf= *_i32(a,uint32(aA))
t=bf
goto w
x:aC=t
goto y
z:bh= *_i32(a,uint32(aD))
u=bh
goto A
B:aE=u
goto C
D:bj= *_i32(a,uint32(aF))
v=bj
goto E
F:aG=v
goto G
H:bB=Fn13772(m,f)
a=m.M
bC= *_i64(a,uint32(f)+8)
J=bC
goto I
J:y=0
goto j
L:y=0
goto j
M:bp= *_i32(a,uint32(y))
z=bp
goto N
O:aM=z
goto P
}
func Fn8129(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,c,I,J,K,d,q,L,r,N,n,O,P,Q,s,R int32
var S,T,t,u,U,j,V,v,W,k,X,b,l,w,Y,Z int32
var aa,ab,e,x,ac,y,ad,z,ae,A,f,af,g,ag,B,ah int32
var ai,aj,o,ak,C,h,i,al,D,E,am,an,ao,ap,aq,F int32
var ar,G,p int32
_,_=P,aa
H=m.G0
c=H-32
m.G0=c
*_i32(a,uint32(l0)+20)=2
I= *_i32(a,uint32(l0)+16)
Fn8864(m,I,13,c+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=int32(*_u8(a,uint32(c)+24))
if K==3{goto h
}
s= *_i32(a,uint32(l0)+48)
if s!=0{goto i
}
t= *(*int32)(unsafe.Add(a,_consts[73]))
if t!=0{j=t
goto d
}
u=Fn11243(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[73]))=u
j=u
d: *_i32(a,uint32(l0)+44)=j
V= *_i32(a,uint32(l0)+16)
v=20
W= *_i32(a,uint32(l0)+52)
k=Fn11241(m,V+v,W+v,l1|8,0,j)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+40)=k
b= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(b)+16)
if k!=0{goto j
}
w=0
k:if w==0{goto l
}
ae= *_i32(a,uint32(k)+100)
*_i32(a,uint32(k)+100)=ae|128
if uint32(l)<2{goto e
}
A=b+20
f=l-1
af=int32(*_u8(a,uint32(A+f)))
if af!=47{goto e
}
g=Fn11462(m,(l+27)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
B=g+20
if f!=0{goto m
}
n:ah=0
*_u8(a,uint32(f+B))=uint8(ah)
o=g
f: *_i32(a,uint32(l0)+16)=o
ak= *_i32(a,uint32(l0)+40)
C= *_i32(a,uint32(ak)+112)
h=Fn37997(m,C)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
D=i+20
if h!=0{goto o
}
p:E=0
*_u8(a,uint32(h+D))=uint8(E)
*_i32(a,uint32(l0)+12)=i
am= *_i32(a,uint32(l0)+40)
an= *_i32(a,uint32(am)+104)
*_i32(a,uint32(l0)+88)=an
*_i32(a,uint32(l0)+96)=265
*_i32(a,uint32(l0)+112)=92
ao=1
*_u8(a,uint32(l0)+116)=uint8(ao)
ap=8748
*_u16(a,uint32(l0)+108)=uint16(ap)
aq= *_i32(a,uint32(l0)+uint32(_consts[74]))
F=Fn13251(m,aq+48,8927764,14)
a=m.M
if F!=0{goto q
}
G=0
r: *_i32(a,uint32(l0)+104)=G
p=E
g:m.G0=c+32
return p
a:return 0
h:d= *_i32(a,uint32(l0)+52)
q= *_i32(a,uint32(d)+4)
if q&64!=0{goto b
}
L= *_i32(a,uint32(d))
r=L-1
*_i32(a,uint32(d))=r
if r!=0{goto b
}
if q&128!=0{goto s
}
Fn11415(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:n=0
*_i32(a,uint32(l0)+16)=n
*_i32(a,uint32(l0)+52)=n
O= *(*int32)(unsafe.Add(a,_consts[72]))
P=Fn11991(m,O,0,8595533,n)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
p= -1
goto g
s:Fn38023(m,d)
a=m.M
goto b
i:R= *(*int32)(unsafe.Add(a,_consts[75]))
S=Fn13505(m,s,8450230,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
j=S
goto d
j:w=l
goto k
l:Y= *(*int32)(unsafe.Add(a,_consts[65]))
if Y==0{goto t
}
u:e= *_i32(a,uint32(l0)+52)
x= *_i32(a,uint32(e)+4)
if x&64!=0{goto c
}
ac= *_i32(a,uint32(e))
y=ac-1
*_i32(a,uint32(e))=y
if y!=0{goto c
}
if x&128!=0{goto v
}
Fn11415(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c:z=0
*_i32(a,uint32(l0)+16)=z
*_i32(a,uint32(l0)+52)=z
p= -1
goto g
t: *_i32(a,uint32(c))=b
Z= *(*int32)(unsafe.Add(a,_consts[59]))
aa=Fn11991(m,Z,0,9576475,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto u
v:Fn38023(m,e)
a=m.M
goto c
e:ai=int32(*_u8(a,uint32(b)+4))
if ai&64!=0{o=b
goto f
}
aj= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aj+1
o=b
goto f
m:base.MemoryCopy(m,B,A,f)
goto n
o:base.MemoryCopy(m,D,C,h)
goto p
q:ar= *_i32(a,uint32(F))
G=ar
goto r
}
func Fn10512(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,Z,g,w,x,aa,k,ab,y,z,ac,A,ad,l,B,ae int32
var C,D,n,E,F,af,G,H,ag,o,p,q,r,ah,ai,f int32
var c,h,aj,ak,al,am,an,I,d,ao,ap,aq,ar,J,as,at int32
var i,K,L,N,au,O,j,av,aw,ax,P,Q,ay,R,S,az int32
var aA,aB,T,b,aC,U,V,aD,u,W,X,aE,aF,v,aG,aH int32
var aI,s,t,Y int64
e=0
Z=m.G0
g=Z-160
m.G0=g
w= *_i32(a,uint32(l0)+28)
if uint32(w-3)<=4294967293{goto k
}
k=l0+48
ab=int32(*_u8(a,uint32(l0)+56))
if ab!=6{goto l
}
A= *_i32(a,uint32(k))
if A!=0{l=A
goto g
}
ad= *_i32(a,16)
C=0
D=ad
m:if w==1{goto n
}
n=l0- -64
E=int32(*_u8(a,uint32(l0)+72))
if E==6{goto o
}
F=0
switch E-1{case 0:f=F
c=e
goto d
default:case 6:goto p
}
G=2
H=Fn11520(m,n,G)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if H!=0{f=H
c=e
goto d
}
o=9
p=n
q=G
r=27
f:Fn11503(m,o,q,0,r,p)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
c:m.G0=g+160
return
d:if D==0{goto q
}
h=C+20
aj=Fn11238(m,h,2,g+16,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if 0<=aj{goto h
}
al=Fn11237(m,h,511,1,0)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if al!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
goto c
o:ai= *_i32(a,uint32(n))
f=ai
c=e
goto d
k:x=1
Fn11502(m,x,2)
a=m.M
aa=m.ExcPending
if aa==0{o=x
p=e
q=e
r=0
goto f
}
b:return
g:B= *_i32(a,uint32(l)+16)
ae=Fn37997(m,l+20)
a=m.M
if B==ae{C=l
D=B
goto m
}
o=9
p=k
q=1
r=16
goto f
l:y=1
z=Fn11520(m,k,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if z!=0{l=z
goto g
}
o=9
p=k
q=y
r=16
goto f
n:f=0
c=e
goto d
p:af= *_i32(a,uint32(n))
f=F
c=af
goto d
q: *_i32(a,uint32(l1)+8)=2
goto c
h:an= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(an-32))
if I!=0{goto r
}
s:Fn13880(m,8521288,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
goto c
t:if f!=0{goto u
}
if c!=0{goto v
}
if d==0{goto w
}
aI= *_i64(a,uint32(d)+48)
s=aI
x:if s!= -1{goto y
}
V=0
Fn10898(m,V,2,8878858,V)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto c
r:d= *_i32(a,uint32(I))
if d!=0{goto t
}
goto s
e: *_i32(a,uint32(l1)+8)=3
goto c
u:ap=Fn10513(m,d,h,f+20,-1)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if ap!=0{goto e
}
*_i32(a,uint32(l1)+8)=2
goto c
v:ar= *_i32(a,uint32(c)+24)
if ar==0{goto z
}
J= *_i32(a,uint32(c)+20)
if J==0{goto e
}
as= *_i32(a,uint32(c)+8)
at= *_i32(a,uint32(c)+16)
i=at
K=J
A:L=int32(*_u8(a,uint32(i+8)))
switch L{case 0:goto i
default:O=L
j=i
case 10:goto B
}
C:if O&255==6{goto D
}
P=int32(*_u8(a,uint32(j)+8))
if P==10{goto E
}
R=j
S=P
F:switch S&255-2{case 0:goto G
case 1:goto H
case 2:goto I
case 3:goto J
case 4:goto K
case 5:goto L
case 6:goto M
case 7:goto N
case 8,9,13,15:goto O
case 10:goto P
case 11:goto Q
case 12:goto R
case 14:goto S
case 16:goto T
case 17:goto U
default:T=8793884
}
V:b=T
a: *_i32(a,uint32(g))=b
Fn11510(m,2,8756354,g)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
goto c
z: *_i32(a,uint32(l1)+8)=2
goto c
i:U=K-1
if U!=0{i=i+(32-as<<2&16)
K=U
goto A
}
goto e
B:N= *_i32(a,uint32(i))
au=int32(*_u8(a,uint32(N)+16))
O=au
j=N+8
goto C
D:av= *_i32(a,uint32(j))
aw=Fn10513(m,d,h,av+20,-1)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if aw!=0{goto i
}
*_i32(a,uint32(l1)+8)=2
goto c
T:T=8787396
goto V
H:b=8879606
goto a
G:b=8905609
goto a
O:base.Wasm_trap_unreachable()
for{}
U:b=8524527
goto a
S:b=9023364
goto a
R:b=9017202
goto a
L:b=8423666
goto a
Q:b=8952703
goto a
P:b=8952984
goto a
N:b=8987399
goto a
K:b=8850815
goto a
J:b=8524692
goto a
I:b=8482294
goto a
M:az= *_i32(a,uint32(R))
aA= *_i32(a,uint32(az)+16)
aB= *_i32(a,uint32(aA)+4)
b=aB+20
goto a
E:Q= *_i32(a,uint32(j))
ay=int32(*_u8(a,uint32(Q)+16))
R=Q+8
S=ay
goto F
W:t=0
X:u=8
W=d+u
X=Fn37387(m,d,t,u,W)
a=m.M
if X==0{goto Y
}
aE= *_i32(a,uint32(X)+48)
aF=Fn37517(m,aE,0,u,W)
a=m.M
v=aF
Z:if v==0{goto j
}
aG=Fn10513(m,d,h,v,t)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if aG==0{goto j
}
Y=t+1
if Y!=s{t=Y
goto X
}
goto e
w:s= -1
goto x
y:if s<=0{goto e
}
goto W
aa: *_i32(a,uint32(l1)+8)=2
goto c
j:goto aa
Y:v=0
goto Z
}
func Fn11262(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,b,l,f,c,w,x,y,z,A,B,C,D,n,E,o int32
var i,F,G,H,I,J,K,L,p,q,g,N,O,P,r,Q int32
var R,s,h,j,S,d,T,k,U,V,W,X,Y,Z,t,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,e,ap int32
var u,aq,ar int64
v=m.G0
b=v-96
m.G0=b
l= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=l|128
*_i32(a,uint32(b)+72)=4
u=base.I64_extend_i32_u(l2)
*_i64(a,uint32(b)+64)=u
f= *_i32(a,uint32(l0)+4)
c=Fn11437(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+16)=11
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
x=0
*_u8(a,uint32(c)+31)=uint8(x)
aq= *(*int64)(unsafe.Add(a,_consts[76]))
*_i64(a,uint32(c)+20)=aq
y= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(c)+27)=y
z= *_i32(a,uint32(f)+8)
A=Fn12025(m,z,c,b+80,1,b- -64)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(c)+4))
if C&64!=0{goto c
}
D= *_i32(a,uint32(c))
n=D-1
*_i32(a,uint32(c))=n
if n!=0{goto c
}
Fn11415(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:o=int32(*_u8(a,uint32(b)+88))
if o==0{goto g
}
i= -1
if A==i{goto h
}
switch o-2{case 0:e=i
goto b
default:case 4:goto d
}
J=Fn13648(m,b+80)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto d
}
Fn13803(m,b+80)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=i
b:ap= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=ap&-129|l&128
m.G0=b+96
return e
a:return 0
g:e= -1
goto b
h:F= *_i32(a,uint32(f))
G= *_i32(a,uint32(F)+12)
H= *_i32(a,uint32(G)+4)
*_i32(a,uint32(b))=H+20
Fn11193(m,l0,0,2,1,39,9602555,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e=i
goto b
d:p=0
q= *_i32(a,uint32(b)+80)
g= *_i32(a,uint32(q)+16)
if g==p{j=p
goto e
}
if uint32(g)<=uint32(l2){goto i
}
N= *_i32(a,uint32(f))
O= *_i32(a,uint32(N)+12)
P= *_i32(a,uint32(O)+4)
*_i64(a,uint32(b+56))=u
*_i64(a,uint32(b+48))=base.I64_extend_i32_u(g)
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(g-l2)
*_i32(a,uint32(b)+32)=P+20
r=0
Fn11193(m,l0,r,2,r,77,8454857,b+32)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+80)
s=R
h=l2
j:if h==0{j=h
goto e
}
base.MemoryCopy(m,l1,s+20,h)
j=h
e:Fn13803(m,b+80)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+88)=0
d=Fn11437(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(d)+16)=10
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=0
*_u8(a,uint32(d)+30)=uint8(k)
ar= *(*int64)(unsafe.Add(a,_consts[78]))
*_i64(a,uint32(d)+20)=ar
U=int32(*(*uint16)(unsafe.Add(a,_consts[79])))
*_u16(a,uint32(d)+28)=uint16(U)
V= *_i32(a,uint32(f)+8)
W=Fn12025(m,V,d,b+80,k,k)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=int32(*_u8(a,uint32(d)+4))
if Y&64!=0{goto f
}
Z= *_i32(a,uint32(d))
t=Z-1
*_i32(a,uint32(d))=t
if t!=0{goto f
}
Fn11415(m,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f:if W== -1{goto k
}
ah=int32(*_u8(a,uint32(b)+88))
if ah==0{goto l
}
ak=Fn13668(m,b+80)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto m
}
n:Fn13803(m,b+80)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e=j
goto b
i:s=q
h=g
goto j
k:ab= *_i32(a,uint32(f))
ac= *_i32(a,uint32(ab)+12)
ad= *_i32(a,uint32(ac)+4)
*_i32(a,uint32(b)+16)=ad+20
Fn11193(m,l0,0,2,1,39,9284954,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u16(a,uint32(l0)+80))
ag=af|8
*_u16(a,uint32(l0)+80)=uint16(ag)
e= -1
goto b
l:ai=int32(*_u16(a,uint32(l0)+80))
aj=ai|8
*_u16(a,uint32(l0)+80)=uint16(aj)
e= -1
goto b
m:am=int32(*_u16(a,uint32(l0)+80))
an=am|8
*_u16(a,uint32(l0)+80)=uint16(an)
goto n
}
func Fn11730(m*base.Module,l0 int32,l1 int32){a:=m.M
var Z,f,aa,ab,b,ac,x,ad,ae,af,d,ag,ah,ai,y,aj int32
var z,ak,e,A,al,am,g,an,c,ao,j,k,l,B,r,C int32
var s,D,E,ap,h,t,F,aq,ar,G,as,at,H,I,J,K int32
var L,N,au,O,av,P,n,u,Q,o,i,R,S,v,T,aw int32
var w,p,U,ax,ay,V,W,X,Y,q,az,aA,aB int32
var aC int64
Z=m.G0
f=Z-16
m.G0=f
aa= *_i32(a,uint32(l0)+28)
if aa!=0{goto d
}
b= *_i32(a,uint32(l0)+32)
if b==0{goto c
}
ac=int32(*_u8(a,uint32(b)+26))
if ac&1==0{goto c
}
x=0
Fn13876(m,x,8925245,x)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
a:m.G0=f+16
return
d:Fn11501(m)
a=m.M
ab=m.ExcPending
if ab==0{goto a
}
b:return
c:ae= *(*int32)(unsafe.Add(a,_consts[80]))
af=int32(*_u8(a,uint32(ae)+27))
if af&2!=0{goto e
}
e= *_i32(a,uint32(b)+28)
if e!=0{goto f
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto a
e:d=Fn12010(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
ah= *_i32(a,uint32(d)+16)
*_i32(a,uint32(f)+4)=d+20
*_i32(a,uint32(f))=ah
Fn13876(m,0,8409371,f)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
y= *_i32(a,uint32(d)+4)
if y&64!=0{goto a
}
aj= *_i32(a,uint32(d))
z=aj-1
*_i32(a,uint32(d))=z
if z!=0{goto a
}
if y&128!=0{goto g
}
Fn11415(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto a
g:Fn38023(m,d)
a=m.M
goto a
f:A=Fn13257(m,e)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=A
am= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(am)+20)
Fn13263(m,A)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
c= *_i32(a,uint32(l1))
ao= *_i32(a,uint32(c)+16)
j= *_i32(a,uint32(c)+20)
k=ao+j<<4
if uint32(e)<=uint32(g){goto h
}
if g!=0{goto i
}
K=k
L=j
j:N= *_i32(a,uint32(b)+12)
au= *_i32(a,uint32(N)+60)
O=4
av= *_i32(a,uint32(N)+44)
P=K
n=g
u=L
Q=b+au<<(uint(O)%32)+av<<(uint(O)%32)+48
k:if uint32(n)<uint32(e){goto l
}
q=u
m: *_i32(a,uint32(c)+32)=0
*_i64(a,uint32(c)+40)=base.I64_extend_i32_u(q)
az= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=q
aA= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=aA+(q-az)
aB= *_i32(a,uint32(l1))
*_i32(a,uint32(aB)+24)=e
goto a
h:P=k
n=0
u=j
Q=b+48
goto k
i:l=0
B=g
n:r=k+l
C=l+b
s= *_i32(a,uint32(C+56))
if s!=0{goto o
}
H=1
p: *_i32(a,uint32(r+8))=H
I=l+16
J=B-1
if J!=0{l=I
B=J
goto n
}
K=k+I
L=g+j
goto j
o:D=C+48
if s&255!=10{goto q
}
E= *_i32(a,uint32(D))
ap= *_i32(a,uint32(E)+16)
h=E+8
t=ap
r:if t&65280!=0{goto s
}
G=t
t:as= *_i32(a,uint32(h)+4)
at= *_i32(a,uint32(h))
*_i32(a,uint32(r))=at
*_i32(a,uint32(r+4))=as
H=G
goto p
q:h=D
t=s
goto r
s:F= *_i32(a,uint32(h))
aq= *_i32(a,uint32(F))
*_i32(a,uint32(F))=aq+1
ar= *_i32(a,uint32(h)+8)
G=ar
goto t
l:o=P
i=Q
R=e-n
u:S=8
v= *_i32(a,uint32(i+S))
if v!=0{goto v
}
W=1
w: *_i32(a,uint32(o+S))=W
X=16
Y=R-1
if Y!=0{o=o+X
i=i+X
R=Y
goto u
}
q=u+e-n
goto m
v:if v&255==10{goto x
}
w=v
p=i
y:if w&65280!=0{goto z
}
V=w
A:aC= *_i64(a,uint32(p))
*_i64(a,uint32(o))=aC
W=V
goto w
x:T= *_i32(a,uint32(i))
aw= *_i32(a,uint32(T)+16)
w=aw
p=T+8
goto y
z:U= *_i32(a,uint32(p))
ax= *_i32(a,uint32(U))
*_i32(a,uint32(U))=ax+1
ay= *_i32(a,uint32(p)+8)
V=ay
goto A
}
func Fn11909(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ab,b,ac,ad,ae,af,ag,ah,ai,c,t,u,v,k,w,aj int32
var ak,al,g,l,x,am,y,an,ao,ap,i,z,A,aq,B,ar int32
var C,d,as,D,at,au,E,n,av,o,aw,F,G,ax,ay,az int32
var aA,H,I,aB,aC,J,aD,aE,aF,aG,aH,aI,aJ,K,aK,aL int32
var L,f,N,O,P,p,Q,aM,aN,aO,h,q,R,aP,S,aQ int32
var aR,aS,j,T,U,aT,V,aU,W,e,aV,aW,aX,aY,X,aZ int32
var a0,Y,r,a1,s,a2,Z,aa,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc int32
ab=m.G0
b=ab-48
m.G0=b
ac=int32(*_u16(a,uint32(l1)))
if ac!=64{goto g
}
aG=int32(*_u16(a,uint32(l1)+2))
if aG==0{goto h
}
f= *_i32(a,uint32(l1)+8)
N= *_i32(a,uint32(f)+16)
O= *(*int32)(unsafe.Add(a,_consts[71]))
P= *_i32(a,uint32(O)+260)
p= *_i32(a,uint32(P)+16)
if N==p{goto i
}
h=N
q=O
j:R= *_i32(a,uint32(q)+264)
aP= *_i32(a,uint32(R)+16)
if aP==h{goto k
}
j=h
T=q
l:U= *_i32(a,uint32(T)+84)
aT= *_i32(a,uint32(U)+16)
if aT!=j{goto m
}
V=20
aU=Fn13678(m,f+V,j,U+V,j)
a=m.M
if aU!=0{goto n
}
W=3
o:e=W
e:if e==0{goto p
}
r= *(*int32)(unsafe.Add(a,_consts[83]))
if r==0{goto c
}
a1=int32(*_u8(a,uint32(r)+6))
if a1&64!=0{goto c
}
s= *(*int32)(unsafe.Add(a,_consts[84]))
if s==0{goto q
}
if e!=2{goto c
}
a4= *_i32(a,uint32(s)+16)
if a4&2!=0{goto c
}
a5= *_i32(a,uint32(s)+8)
if a5==0{goto r
}
c:a6=0
*_u8(a,uint32(l0))=uint8(a6)
*_i32(a,uint32(l0)+8)=l2|e
b:m.G0=b+48
return
r:Fn13872(m,64,8485986,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:Fn13872(m,64,8937478,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
t:Fn13872(m,64,8937478,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:Fn13872(m,64,8485986,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
v:Fn13872(m,64,8937478,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:Fn11863(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:ad= *(*int32)(unsafe.Add(a,_consts[81]))
if uint32(b)<=uint32(ad){goto w
}
ae= *(*int32)(unsafe.Add(a,_consts[82]))
Fn11891(m,b+24,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn11892(m,ae,b+24,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*_u8(a,uint32(b)+24))
if ah==1{goto x
}
aE=Fn11847(m,l0,109,0,b+24)
a=m.M
aF=m.ExcPending
if aF==0{*_i32(a,uint32(aE)+4)=l2
goto b
}
a:return
x:ai=int32(*_u8(a,uint32(b)+40))
if ai!=6{goto v
}
c= *_i32(a,uint32(b)+32)
t= *_i32(a,uint32(c)+16)
u= *(*int32)(unsafe.Add(a,_consts[71]))
v= *_i32(a,uint32(u)+260)
k= *_i32(a,uint32(v)+16)
if t==k{goto y
}
g=t
l=u
z:x= *_i32(a,uint32(l)+264)
am= *_i32(a,uint32(x)+16)
if am==g{goto A
}
i=g
z=l
B:A= *_i32(a,uint32(z)+84)
aq= *_i32(a,uint32(A)+16)
if aq!=i{goto C
}
B=20
ar=Fn13678(m,c+B,i,A+B,i)
a=m.M
if ar!=0{goto D
}
C=3
E:d=C
f:if d==0{goto F
}
n= *(*int32)(unsafe.Add(a,_consts[83]))
if n==0{goto d
}
av=int32(*_u8(a,uint32(n)+6))
if av&64!=0{goto d
}
o= *(*int32)(unsafe.Add(a,_consts[84]))
if o==0{goto G
}
if d!=2{goto d
}
ay= *_i32(a,uint32(o)+16)
if ay&2!=0{goto d
}
az= *_i32(a,uint32(o)+8)
if az==0{goto u
}
d:aA=0
*_u8(a,uint32(l0))=uint8(aA)
H=l2|d
I=8
H: *_i32(a,uint32(I+l0))=H
aB=int32(*_u8(a,uint32(c)+4))
if aB&64!=0{goto b
}
aC= *_i32(a,uint32(c))
J=aC-1
*_i32(a,uint32(c))=J
if J!=0{goto b
}
Fn11415(m,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
y:w=20
aj=Fn13678(m,c+w,k,v+w,k)
a=m.M
if aj!=0{ak= *(*int32)(unsafe.Add(a,_consts[71]))
al= *_i32(a,uint32(c)+16)
g=al
l=ak
goto z
}
d=1
goto f
A:y=20
an=Fn13678(m,c+y,g,x+y,g)
a=m.M
if an!=0{ao= *(*int32)(unsafe.Add(a,_consts[71]))
ap= *_i32(a,uint32(c)+16)
i=ap
z=ao
goto B
}
d=2
goto f
C:d=0
goto f
D:C=0
goto E
F:as=1
*_u8(a,uint32(l0))=uint8(as)
D=Fn11865(m,c,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l0)+8)=D
au=int32(*_u8(a,uint32(D)+4))
if au&64!=0{goto I
}
E=262
J:H=E
I=16
goto H
I:E=6
goto J
G:aw= *_i32(a,uint32(n)+8)
if aw==0{goto d
}
if d==2{goto K
}
F=9113645
L:if d==1{goto M
}
G=F
N: *_i32(a,uint32(b)+16)=G
Fn13872(m,64,8876080,b+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
K:F=8486166
goto L
M:G=8866410
goto N
h:aH=1
*_u8(a,uint32(l0))=uint8(aH)
aI=int32(*_u8(a,uint32(l1)+16))
if aI!=6{goto t
}
aJ= *_i32(a,uint32(l1)+8)
K=Fn11865(m,aJ,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l0)+8)=K
aL= *_i32(a,uint32(K)+4)
if aL&64!=0{goto O
}
L=262
P: *_i32(a,uint32(l0)+16)=L
goto b
O:L=6
goto P
i:Q=20
aM=Fn13678(m,f+Q,p,P+Q,p)
a=m.M
if aM!=0{aN= *(*int32)(unsafe.Add(a,_consts[71]))
aO= *_i32(a,uint32(f)+16)
h=aO
q=aN
goto j
}
e=1
goto e
k:S=20
aQ=Fn13678(m,f+S,h,R+S,h)
a=m.M
if aQ!=0{aR= *(*int32)(unsafe.Add(a,_consts[71]))
aS= *_i32(a,uint32(f)+16)
j=aS
T=aR
goto l
}
e=2
goto e
m:e=0
goto e
n:W=0
goto o
p:aV=1
*_u8(a,uint32(l0))=uint8(aV)
aW=int32(*_u8(a,uint32(l1)+16))
if aW!=6{goto s
}
aX= *_i32(a,uint32(l1)+8)
aY=int32(*_u16(a,uint32(l1)+2))
X=Fn11865(m,aX,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l0)+8)=X
a0= *_i32(a,uint32(X)+4)
if a0&64!=0{goto Q
}
Y=262
R: *_i32(a,uint32(l0)+16)=Y
goto b
Q:Y=6
goto R
q:a2= *_i32(a,uint32(r)+8)
if a2==0{goto c
}
if e==2{goto S
}
Z=9113645
T:if e==1{goto U
}
aa=Z
V: *_i32(a,uint32(b))=aa
Fn13872(m,64,8876080,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
S:Z=8486166
goto T
U:aa=8866410
goto V
}
func Fn12367(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,I,c,t,J,u,v,K,L,f,h,i,w,x,N int32
var O,b,y,z,P,A,k,Q,R,S,T,l,U,V,W,n int32
var d,X,Y,j,Z,aa,ab,ac,o,B,ad,ae,e,p,af,ag int32
var ah,ai,aj,ak,g,al,q,am,an,r,C,ao,ap,aq,ar,D int32
var as,at,au,s,av,E,aw,F,ax,ay,az int32
_=aj
G=m.G0
H=m.G4
if G-H<65536{goto i
}
I=m.G0
c=I-16
m.G0=c
*_i32(a,uint32(l0))=l1
t=0
*_i32(a,uint32(c)+8)=t
*_i64(a,uint32(c))=0
J= *_i32(a,uint32(l1)+4)
u= *_i32(a,uint32(l1)+8)
v=l0+u
K=int32(*_u8(a,uint32(v)+8))
if K==t{goto j
}
f=v
k:h=l0+J
i= *_i32(a,uint32(l1)+32)
w=int32(*_u8(a,uint32(l1)+53))
if w&6!=0{goto l
}
switch w-1{case 0:goto m
default:b=0
case 7:goto n
}
d:y=int32(*_u8(a,uint32(h)+8))
if y!=8{goto o
}
A=h
p:k= *_i32(a,uint32(A))
Q=int32(*_u8(a,uint32(f)+8))
if Q!=6{goto q
}
R= *_i32(a,uint32(f))
n=R
d=0
r:X= *_i32(a,uint32(k)+20)
Y= *_i32(a,uint32(X)+36)
j=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,n,2,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if j!=0{goto s
}
Fn12359(m,k,n,c,b,l1,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c:if d==0{goto b
}
aq=int32(*_u8(a,uint32(d)+4))
if aq&64!=0{goto b
}
ar= *_i32(a,uint32(d))
D=ar-1
*_i32(a,uint32(d))=D
if D!=0{goto b
}
Fn11415(m,d)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b:at=int32(*_u8(a,uint32(l1)+53))
if at&6==0{goto e
}
au= *_i32(a,uint32(l1)+32)
s=l0+au
av=int32(*_u8(a,uint32(s)+9))
if av==0{goto e
}
E= *_i32(a,uint32(s))
aw= *_i32(a,uint32(E))
F=aw-1
*_i32(a,uint32(E))=F
if F!=0{goto e
}
ax= *_i32(a,uint32(s))
Fn13802(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
e:az= *_i32(a,uint32(l0))
m.G0=c+16
return az+56
i:base.Wasm_trap_unreachable()
for{}
j:Fn12090(m,u,l0)
a=m.M
L=m.ExcPending
if L==0{f=28089048
goto k
}
a:return 0
l:b=l0+i
goto d
n:x=l0+i
N=int32(*_u8(a,uint32(x)+8))
if N!=0{b=x
goto d
}
Fn12090(m,i,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=28089048
goto d
m:b=i
goto d
q:l=Fn13649(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l!=0{n=l
d=l
goto r
}
V=int32(*_u8(a,uint32(l1)+27))
if V&6==0{goto b
}
W= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+W)+8)=0
goto b
f:Fn12307(m,h,f,l1,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
t:Fn12084(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto f
o:switch y{case 0:goto t
default:goto f
case 10:}
z= *_i32(a,uint32(h))
P=int32(*_u8(a,uint32(z)+16))
if P!=8{goto f
}
A=z+8
goto p
s:aa=int32(*_u8(a,uint32(j)+8))
switch aa-10{case 0:goto u
default:e=j
case 5:goto v
}
w:p= *_i32(a,uint32(c)+8)
if p==0{goto g
}
af= *_i32(a,uint32(p)+28)
if af&33554431==0{goto g
}
Fn12358(m,p,e,b,l1,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
g=e
h:al=int32(*_u8(a,uint32(l1)+27))
if al==0{goto c
}
q= *_i32(a,uint32(g))
am= *_i32(a,uint32(g)+4)
an= *_i32(a,uint32(l1)+12)
r=l0+an
C= *_i32(a,uint32(g)+8)
*_i32(a,uint32(r)+8)=C
*_i32(a,uint32(r)+4)=am
*_i32(a,uint32(r))=q
if C&65280==0{goto c
}
ao= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ao+1
goto c
u:o= *_i32(a,uint32(j))
B=o+8
ad= *_i32(a,uint32(o)+24)
if ad==0{e=B
goto w
}
Fn12339(m,o,b,l1,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
g=B
goto h
v:ab=int32(*_u8(a,uint32(l1)+27))
if ab==0{goto c
}
ac= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ac)+8)=1
goto c
g:ah= *_i32(a,uint32(l1)+16)
ai= *_i32(a,uint32(ah<<2)+uint32(_consts[85]))
aj=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,e,e,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
g=e
goto h
}
func Fn12767(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,aa,ab,ac,ad,x,y,ae,af,k,ag,ah,l,ai,z,aj int32
var A,ak,al,am,an,ao,b,ap,n,aq,B,ar,as,o,at,C int32
var au,D,av,aw,ax,E,F,ay,az,aA,aB,c,aC,aD,aE,aF int32
var p,aG,G,aH,H,aI,aJ,aK,aL,q,aM,aN,I,aO,aP,r int32
var aQ,J,aR,K,aS,aT,aU,aV,L,N,f,aW,O,aX,s,t int32
var P,Q,R,g,S,h,T,aY,u,i,j,aZ,U,a0,a1,V int32
var W,X,v,a2,w,a3,a4,d,Y,a5,a6,a7,e,a8 int32
Z=m.G0
aa=m.G4
if Z-aa<65536{goto k
}
ab=m.G0
m.G0=ab-32
*_i32(a,uint32(l0))=l1
ac= *_i32(a,uint32(l0)+40)
ad= *_i32(a,uint32(l1)+12)
x= *_i32(a,uint32(ac+ad))
if x==0{goto l
}
b=x
m:ap= *_i32(a,uint32(l1)+8)
n=l0+ap
aq=int32(*_u8(a,uint32(n)+8))
if aq!=6{goto n
}
E= *_i32(a,uint32(n))
F= *_i32(a,uint32(b)+300)
if F!=0{goto o
}
aA=Fn13580(m,b,E,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c=aA
p:if c==0{goto q
}
aL=int32(*_u8(a,uint32(c)))
if aL!=2{goto d
}
q= *_i32(a,uint32(c)+36)
if q&1!=0{goto r
}
I=q
s:if I!=0{goto d
}
Fn12102(m,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d:aP= *_i32(a,uint32(l1)+8)
r=l0+aP
aQ=int32(*_u8(a,uint32(r)+9))
if aQ==0{goto e
}
J= *_i32(a,uint32(r))
aR= *_i32(a,uint32(J))
K=aR-1
*_i32(a,uint32(J))=K
if K!=0{goto e
}
aS= *_i32(a,uint32(r))
Fn13802(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
e:aU=int32(*_u8(a,uint32(c)+4))
if aU&16!=0{u=b
i=0
goto f
}
aV=int32(*_u8(a,uint32(l0)+24))
if aV!=8{goto g
}
L=776
N= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(N)+16)
if b==f{goto t
}
aW=int32(*_u8(a,uint32(b)+16))
if aW&1!=0{goto u
}
R=f
v:g= *_i32(a,uint32(R)+8)
S=base.B2i32(g==b)
if g==b{h=S
goto c
}
if g!=0{R=g
goto v
}
h=S
c:T=h
w:if T==0{goto g
}
aY= *_i32(a,uint32(l0)+16)
u=aY
i=L
f:j= *_i32(a,uint32(l1)+16)
aZ= *_i32(a,uint32(c)+44)
U=j+aZ+3
a0=int32(*_u8(a,uint32(c)))
if a0!=1{goto x
}
X=U
y:v=X<<4
a2= *(*int32)(unsafe.Add(a,_consts[86]))
w= *(*int32)(unsafe.Add(a,_consts[87]))
if uint32(a2-w)<uint32(v){goto z
}
*(*int32)(unsafe.Add(a,_consts[87]))=w+v
d=w
Y=i
A: *_i32(a,uint32(d)+28)=j
*_i32(a,uint32(d)+24)=Y
*_i32(a,uint32(d)+16)=u
*_i32(a,uint32(d)+12)=c
a5= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+32)=a5
e=l1+28
b:a8=m.G0
m.G0=a8+32
return e
k:base.Wasm_trap_unreachable()
for{}
l:y= *_i32(a,uint32(l1)+4)
ae= *_i32(a,uint32(y))
af= *_i32(a,uint32(y)+16)
k=Fn12039(m,ae,af,512)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if k==0{goto B
}
an= *_i32(a,uint32(l0)+40)
ao= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(an+ao))=k
b=k
goto m
a:return 0
B:ah= *_i32(a,uint32(l1)+8)
l=l0+ah
ai=int32(*_u8(a,uint32(l)+9))
if ai==0{goto h
}
z= *_i32(a,uint32(l))
aj= *_i32(a,uint32(z))
A=aj-1
*_i32(a,uint32(z))=A
if A!=0{goto h
}
ak= *_i32(a,uint32(l))
Fn13802(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
h:am= *_i32(a,uint32(l0))
e=am
goto b
n:B=0
Fn13876(m,B,8850268,B)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l1)+8)
o=l0+as
at=int32(*_u8(a,uint32(o)+9))
if at==0{goto i
}
C= *_i32(a,uint32(o))
au= *_i32(a,uint32(C))
D=au-1
*_i32(a,uint32(C))=D
if D!=0{goto i
}
av= *_i32(a,uint32(o))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
i:ax= *_i32(a,uint32(l0))
e=ax
goto b
o:ay=m.T0[F].(func(*base.Module,int32,int32)int32)(m,b,E)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=ay
goto p
q:aC= *(*int32)(unsafe.Add(a,_consts[65]))
if aC==0{goto C
}
D:aF= *_i32(a,uint32(l1)+8)
p=l0+aF
aG=int32(*_u8(a,uint32(p)+9))
if aG==0{goto j
}
G= *_i32(a,uint32(p))
aH= *_i32(a,uint32(G))
H=aH-1
*_i32(a,uint32(G))=H
if H!=0{goto j
}
aI= *_i32(a,uint32(p))
Fn13802(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
j:aK= *_i32(a,uint32(l0))
e=aK
goto b
C:aD= *_i32(a,uint32(n))
Fn12076(m,b,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto D
r:aM= *(*int32)(unsafe.Add(a,_consts[67]))
aN= *_i32(a,uint32(aM+q))
I=aN
goto s
g:Fn12077(m,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(l0))
e=a7
goto b
t:u=N
i=L
goto f
u:O= *_i32(a,uint32(f)+312)
if O==0{goto E
}
aX= *_i32(a,uint32(f)+328)
s=aX
t=O-1
F:P= *_i32(a,uint32(s))
Q=base.B2i32(P==b)
if P==b{h=Q
goto c
}
if t!=0{s=s+4
t=t-1
goto F
}
h=Q
goto c
E:T=0
goto w
x:a1= *_i32(a,uint32(c)+60)
V= *_i32(a,uint32(c)+20)
if uint32(V)<uint32(j){goto G
}
W=j
H:X=a1+U-W
goto y
G:W=V
goto H
z:a3=Fn12045(m,v)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
d=a3
Y=i|262144
goto A
}
func Fn12775(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,Y,Z,aa,ab,b,ac,ad,e,ae,w,af,x,ag,ah,ai int32
var aj,y,ak,al,o,am,z,an,A,ao,ap,aq,B,C,ar,as int32
var at,au,c,av,aw,ax,ay,p,az,D,aA,E,aB,aC,aD,aE int32
var q,aF,aG,F,aH,aI,r,aJ,G,aK,H,aL,aM,aN,aO,I int32
var J,i,aP,K,aQ,s,t,L,N,O,j,P,k,Q,aR,aS int32
var aT,aU,R,S,aV,aW,g,f,l,aX,T,aY,aZ,U,V,W int32
var u,a0,v,a1,a2,d,X,a3,h,a4 int32
n=0
Y=m.G0
Z=m.G4
if Y-Z<65536{goto j
}
aa=m.G0
m.G0=aa-32
*_i32(a,uint32(l0))=l1
ab= *_i32(a,uint32(l1)+4)
b=Fn12035(m,0,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l1)+8)
e=l0+ad
if b==0{goto k
}
aj=int32(*_u8(a,uint32(e)+8))
if aj!=6{goto l
}
B= *_i32(a,uint32(e))
C= *_i32(a,uint32(b)+300)
if C!=0{goto m
}
at=Fn13580(m,b,B,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=at
n:if c==0{goto o
}
aE=int32(*_u8(a,uint32(c)))
if aE!=2{goto e
}
q= *_i32(a,uint32(c)+36)
if q&1!=0{goto p
}
F=q
q:if F!=0{goto e
}
Fn12102(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
e:aI= *_i32(a,uint32(l1)+8)
r=l0+aI
aJ=int32(*_u8(a,uint32(r)+9))
if aJ==0{goto f
}
G= *_i32(a,uint32(r))
aK= *_i32(a,uint32(G))
H=aK-1
*_i32(a,uint32(G))=H
if H!=0{goto f
}
aL= *_i32(a,uint32(r))
Fn13802(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
f:aN=int32(*_u8(a,uint32(c)+4))
if aN&16==0{goto r
}
aU= *_i32(a,uint32(l1)+4)
R=1
if uint32(R)<uint32(aU&15-R){g=b
f=n
goto b
}
S= *_i32(a,uint32(l0)+16)
aV=int32(*_u8(a,uint32(l0)+24))
if aV!=8{g=S
f=n
goto b
}
aW= *_i32(a,uint32(S)+16)
g=aW
f=n
b:l= *_i32(a,uint32(l1)+16)
aX= *_i32(a,uint32(c)+44)
T=l+aX+3
aY=int32(*_u8(a,uint32(c)))
if aY!=1{goto s
}
W=T
t:u=W<<4
a0= *(*int32)(unsafe.Add(a,_consts[86]))
v= *(*int32)(unsafe.Add(a,_consts[87]))
if uint32(a0-v)<uint32(u){goto u
}
*(*int32)(unsafe.Add(a,_consts[87]))=v+u
d=v
X=f
v: *_i32(a,uint32(d)+28)=l
*_i32(a,uint32(d)+24)=X
*_i32(a,uint32(d)+16)=g
*_i32(a,uint32(d)+12)=c
a3= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+32)=a3
h=l1+28
c:a4=m.G0
m.G0=a4+32
return h
j:base.Wasm_trap_unreachable()
for{}
a:return 0
k:ae=int32(*_u8(a,uint32(e)+9))
if ae==0{goto g
}
w= *_i32(a,uint32(e))
af= *_i32(a,uint32(w))
x=af-1
*_i32(a,uint32(w))=x
if x!=0{goto g
}
ag= *_i32(a,uint32(e))
Fn13802(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
g:ai= *_i32(a,uint32(l0))
h=ai
goto c
l:y=0
Fn13876(m,y,8850268,y)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l1)+8)
o=l0+al
am=int32(*_u8(a,uint32(o)+9))
if am==0{goto h
}
z= *_i32(a,uint32(o))
an= *_i32(a,uint32(z))
A=an-1
*_i32(a,uint32(z))=A
if A!=0{goto h
}
ao= *_i32(a,uint32(o))
Fn13802(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h:aq= *_i32(a,uint32(l0))
h=aq
goto c
m:ar=m.T0[C].(func(*base.Module,int32,int32)int32)(m,b,B)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=ar
goto n
o:av= *(*int32)(unsafe.Add(a,_consts[65]))
if av==0{goto w
}
x:ay= *_i32(a,uint32(l1)+8)
p=l0+ay
az=int32(*_u8(a,uint32(p)+9))
if az==0{goto i
}
D= *_i32(a,uint32(p))
aA= *_i32(a,uint32(D))
E=aA-1
*_i32(a,uint32(D))=E
if E!=0{goto i
}
aB= *_i32(a,uint32(p))
Fn13802(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
i:aD= *_i32(a,uint32(l0))
h=aD
goto c
w:aw= *_i32(a,uint32(e))
Fn12076(m,b,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto x
p:aF= *(*int32)(unsafe.Add(a,_consts[67]))
aG= *_i32(a,uint32(aF+q))
F=aG
goto q
r:aO=int32(*_u8(a,uint32(l0)+24))
if aO!=8{goto y
}
I=776
J= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(J)+16)
if b==i{goto z
}
aP=int32(*_u8(a,uint32(b)+16))
if aP&1!=0{goto A
}
O=i
B:j= *_i32(a,uint32(O)+8)
P=base.B2i32(j==b)
if j==b{k=P
goto d
}
if j!=0{O=j
goto B
}
k=P
d:Q=k
C:if Q!=0{aR= *_i32(a,uint32(l0)+16)
g=aR
f=I
goto b
}
y:Fn12077(m,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l0))
h=aT
goto c
z:g=J
f=I
goto b
A:K= *_i32(a,uint32(i)+312)
if K==0{goto D
}
aQ= *_i32(a,uint32(i)+328)
s=aQ
t=K-1
E:L= *_i32(a,uint32(s))
N=base.B2i32(L==b)
if L==b{k=N
goto d
}
if t!=0{s=s+4
t=t-1
goto E
}
k=N
goto d
D:Q=0
goto C
s:aZ= *_i32(a,uint32(c)+60)
U= *_i32(a,uint32(c)+20)
if uint32(U)<uint32(l){goto F
}
V=l
G:W=aZ+T-V
goto t
F:V=U
goto G
u:a1=Fn12045(m,u)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
d=a1
X=f|262144
goto v
}
func Fn12779(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var U,k,V,W,w,X,e,d,Y,Z,aa,ab,ac,l,n,ad int32
var x,o,y,h,i,z,ae,af,A,p,B,q,f,ag,ah,C int32
var ai,aj,r,ak,D,al,E,am,an,ao,ap,aq,j,ar,F,as int32
var at,G,b,H,au,av,I,J,s,aw,ax,ay,az,aA,aB,aC int32
var aD,aE,c,g,aF,aG,K,aH,L,aI,aJ,N,O,aK,aL,aM int32
var P,Q,aN,R,aO,aP,t int32
var S,aQ,aR,u,aS,aT,aU int64
var v,aV,T float64
_,_,_,_=aa,aI,aL,aQ
*_i32(a,uint32(l0))=l1
U= *_i32(a,uint32(l1)+4)
k=l0+U
V=int32(*_u8(a,uint32(k)+8))
if V==6{goto l
}
w=Fn13655(m,k)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
e=w
d=w
m:Y=int32(*_u8(a,uint32(l1)+16))
if Y&10!=0{goto n
}
Z=int32(*_u8(a,uint32(l0)+26))
if Z&16==0{goto o
}
p:ac= *_i32(a,uint32(l0)+36)
l=ac
q:S= *_i64(a,uint32(d)+8)
if S==0{goto r
}
u=S
s:n= *_i32(a,uint32(l)+16)
ad= *_i32(a,uint32(l)+12)
x= *_i32(a,uint32(n+(ad|base.I32_wrap_i64(u))<<2))
if x== -1{goto t
}
o=x+n
y= *_i32(a,uint32(o)+24)
if y==d{q=o
goto f
}
h=o
i=y
u:aS= *_i64(a,uint32(h)+16)
if aS!=u{goto d
}
if i==0{goto d
}
z= *_i32(a,uint32(i)+16)
ae= *_i32(a,uint32(d)+16)
if z!=ae{goto d
}
af=Fn37983(m,i+20,d+20,z)
a=m.M
if af==0{q=h
goto f
}
d:A= *_i32(a,uint32(h)+12)
if A== -1{goto v
}
p=A+n
B= *_i32(a,uint32(p)+24)
if B!=d{h=p
i=B
goto u
}
q=p
f:f=q
g:if e==0{goto e
}
ag=int32(*_u8(a,uint32(e)+4))
if ag&64!=0{goto e
}
ah= *_i32(a,uint32(e))
C=ah-1
*_i32(a,uint32(e))=C
if C!=0{goto e
}
Fn11415(m,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
e:aj= *_i32(a,uint32(l1)+4)
r=l0+aj
ak=int32(*_u8(a,uint32(r)+9))
if ak==0{goto h
}
D= *_i32(a,uint32(r))
al= *_i32(a,uint32(D))
E=al-1
*_i32(a,uint32(D))=E
if E!=0{goto h
}
am= *_i32(a,uint32(r))
Fn13802(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
h:if f==0{goto w
}
ap=int32(*_u8(a,uint32(f)+8))
if ap==12{goto x
}
j=f
y:ar=int32(*_u8(a,uint32(l1)+16))
if ar&1==0{goto z
}
b=j
A:H=int32(*_u8(a,uint32(b)+8))
if base.B2i32(H!=10)==0{goto B
}
switch H-3{case 0:goto c
case 1:goto C
case 2:goto D
case 3:goto E
case 4:goto F
case 5:goto G
case 6:goto H
default:}
I:c=0
a:g=c^1
i:aF= *(*int32)(unsafe.Add(a,_consts[65]))
if aF!=0{goto J
}
K=int32(*_u8(a,uint32(l1)+27))
if K!=18{goto K
}
if g&1!=0{goto L
}
aI=27830836
aJ= *(*int32)(unsafe.Add(a,_consts[88]))
N=aJ-1
*(*int32)(unsafe.Add(a,_consts[88]))=N
O= *_i32(a,uint32(l1)+36)
if N==0{goto M
}
N:aK=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if aK==1{R=O
goto j
}
t=O
k:return t
l:W= *_i32(a,uint32(k))
e=0
d=W
goto m
b:return 0
n:l=28089216
goto q
o:aa=Fn12041(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
goto p
r:aQ=Fn13772(m,d)
a=m.M
aR= *_i64(a,uint32(d)+8)
u=aR
goto s
t:f=0
goto g
v:f=0
goto g
w:ao= *_i32(a,uint32(l1)+16)
g=ao
goto i
x:aq= *_i32(a,uint32(f))
j=aq
goto y
z:F=int32(*_u8(a,uint32(j)+8))
if F==10{goto O
}
G=F
P:g=base.B2i32(1<uint32(G&255))
goto i
O:as= *_i32(a,uint32(j))
at=int32(*_u8(a,uint32(as)+16))
G=at
goto P
B:au= *_i32(a,uint32(b))
b=au+8
goto A
H:aE= *_i32(a,uint32(b))
aU= *_i64(a,uint32(aE)+8)
c=base.B2i32(aU!=0)
goto a
G:az= *_i32(a,uint32(b))
aA= *_i32(a,uint32(az)+20)
aB= *_i32(a,uint32(aA)+72)
if aB==3658{goto Q
}
aC=Fn13669(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
c=aC
goto a
F:ax= *_i32(a,uint32(b))
ay= *_i32(a,uint32(ax)+24)
c=base.B2i32(ay!=0)
goto a
c:c=1
goto a
E:I= *_i32(a,uint32(b))
J= *_i32(a,uint32(I)+16)
if 1<uint32(J){goto c
}
s=0
if J==s{c=s
goto a
}
aw=int32(*_u8(a,uint32(I)+20))
if aw==48{c=s
goto a
}
goto c
D:v= *_f64(a,uint32(b))
if base.F64_ne(v,v)!=0{goto R
}
T=v
S:if base.F64_ne(T,float64(0))!=0{goto c
}
goto I
C:aT= *_i64(a,uint32(b))
c=base.B2i32(aT!=0)
goto a
R:Fn13644(m,18)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
aV= *_f64(a,uint32(b))
T=aV
goto S
Q:c=1
goto a
J:aG= *_i32(a,uint32(l0))
return aG
j:aO=Fn12112(m,l0,R)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
t=aO
goto k
T:if g&1==0{goto U
}
aL=27830836
aM= *(*int32)(unsafe.Add(a,_consts[88]))
P=aM-1
*(*int32)(unsafe.Add(a,_consts[88]))=P
Q= *_i32(a,uint32(l1)+36)
if P==0{goto V
}
W:aN=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if aN!=1{t=Q
goto k
}
R=Q
goto j
K:if K==34{goto T
}
aH= *_i32(a,uint32(l1)+12)
if g&1!=0{goto X
}
L=2
Y: *_i32(a,uint32(l0+aH)+8)=L
return l1+28
X:L=3
goto Y
L:return l1+56
M: *(*int32)(unsafe.Add(a,_consts[88]))=65536
m.Gophper.Yield(m)
a=m.M
goto N
U:return l1+56
V: *(*int32)(unsafe.Add(a,_consts[88]))=65536
m.Gophper.Yield(m)
a=m.M
goto W
}
func Fn13309(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,as,at,au,e,av,L,q,aw,k,r,s,i,t,N,u int32
var f,v,O,w,x,ax,y,z,A,P,Q,R,B,S,C,T int32
var l,D,E,d,F,b,n,U,ay,V,az,W,aA,aB,aC,aD int32
var X,Y,j,aE,G,H,aF,o,c,Z,aa,aG,ab,g,I,ac int32
var ad,aH,aI,ae,af,ag,h,aJ,ah,ai,aj,aK,ak,al,am,an int32
var aL,aM,aN,aO,ao,aP,aQ,ap,p int32
var aq,ar,J,aR int64
K=0
as=m.G0
at=m.G4
if as-at<65536{goto i
}
au=m.G0
e=au-16
m.G0=e
aq= *_i64(a,uint32(l1)+8)
if aq==0{goto j
}
J=aq
k:L= -1
q= *_i32(a,uint32(l0)+16)
aw= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(q+(aw|base.I32_wrap_i64(J))<<2))
if k==L{p=L
goto c
}
r=k+q
s= *_i32(a,uint32(r)+24)
if l1==s{d=s
F=k
b=r
n=K
goto e
}
t=s
u=k
v=r
w=K
i=t
N=u
f=v
O=w
l:if i==0{goto a
}
aR= *_i64(a,uint32(f)+16)
if aR!=J{goto a
}
x= *_i32(a,uint32(i)+16)
ax= *_i32(a,uint32(l1)+16)
if x!=ax{goto a
}
y=0
if x==y{C=y
goto f
}
z=i+20
A=l1+20
P=x
m:Q=int32(*_u8(a,uint32(z)))
R=int32(*_u8(a,uint32(A)))
if Q==R{goto n
}
C=Q-R
f:if C!=0{goto a
}
d=i
F=N
b=f
n=O
e:U= *_i32(a,uint32(d)+4)
if U&64!=0{goto d
}
ay= *_i32(a,uint32(d))
V=ay-1
*_i32(a,uint32(d))=V
if V!=0{goto d
}
if U&128!=0{goto o
}
Fn11415(m,d)
a=m.M
az=m.ExcPending
if az!=0{goto g
}
d: *_i32(a,uint32(b)+24)=0
W= *_i32(a,uint32(b)+12)
if n!=0{goto p
}
aA= *_i32(a,uint32(l0)+16)
aB= *_i32(a,uint32(l0)+12)
aC= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aA+(aB|aC)<<2))=W
q:aD= *_i32(a,uint32(l0)+24)
X=1
*_i32(a,uint32(l0)+24)=aD-X
Y= *_i32(a,uint32(l0)+20)
j=Y-X
if j!=int32(uint32(F)>>5){goto b
}
*_i32(a,uint32(l0)+20)=j
if j==0{c=j
goto h
}
aE= *_i32(a,uint32(l0)+16)
G=j
H=aE+Y<<5-56
r:aF=int32(*_u8(a,uint32(H)))
if aF!=0{c=G
goto h
}
o=G-1
*_i32(a,uint32(l0)+20)=o
if o!=0{G=o
H=H-32
goto r
}
c=o
h:Z= *_i32(a,uint32(l0)+32)
if uint32(Z)<uint32(c){goto s
}
aa=c
t: *_i32(a,uint32(l0)+32)=aa
aG=int32(*_u8(a,uint32(l0)+10))
if aG==0{goto b
}
ab= *(*int32)(unsafe.Add(a,_consts[90]))
if ab==0{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[91]))
I=12
ac=ab*I
ad=ac-I
aH=base.I32_div_u_s(ad,I)
if aH&1==0{goto u
}
ag=g
v:if uint32(ad)<12{goto b
}
h=ag
w:aJ= *_i32(a,uint32(h))
if l0==aJ{goto x
}
y:aK= *_i32(a,uint32(h+12))
if l0==aK{goto z
}
A:an=h+24
if an!=g+ac{h=an
goto w
}
b:aL= *_i32(a,uint32(l0)+48)
if aL!=0{goto B
}
ap=0
*_i32(a,uint32(b)+8)=ap
p=ap
c:m.G0=e+16
return p
i:base.Wasm_trap_unreachable()
for{}
j:av= *_i32(a,uint32(l1)+16)
ar=Fn13773(m,l1+20,av)
a=m.M
*_i64(a,uint32(l1)+8)=ar
J=ar
goto k
C:d=E
F=l
b=D
n=f
goto e
a:T= -1
l= *_i32(a,uint32(f)+12)
if l==T{p=T
goto c
}
D=l+q
E= *_i32(a,uint32(D)+24)
if E!=l1{t=E
u=l
v=D
w=f
i=t
N=u
f=v
O=w
goto l
}
goto C
n:B=1
S=P-B
if S!=0{z=z+B
A=A+B
P=S
goto m
}
C=y
goto f
o:Fn38023(m,d)
a=m.M
goto d
g:return 0
p: *_i32(a,uint32(n)+12)=W
goto q
s:aa=Z
goto t
u:aI= *_i32(a,uint32(g))
if l0==aI{goto D
}
E:ag=g+12
goto v
D:ae= *_i32(a,uint32(g)+4)
if uint32(ae)<uint32(c){goto F
}
af=c
G: *_i32(a,uint32(g)+4)=af
goto E
F:af=ae
goto G
x:ah=h+4
ai= *_i32(a,uint32(ah))
if uint32(ai)<uint32(c){goto H
}
aj=c
I: *_i32(a,uint32(ah))=aj
goto y
H:aj=ai
goto I
z:ak=h+16
al= *_i32(a,uint32(ak))
if uint32(al)<uint32(c){goto J
}
am=c
K: *_i32(a,uint32(ak))=am
goto A
J:am=al
goto K
B:aM= *_i32(a,uint32(b))
aN= *_i32(a,uint32(b)+4)
aO= *_i32(a,uint32(b)+8)
*_i32(a,uint32(e)+8)=aO
ao=0
*_i32(a,uint32(b)+8)=ao
*_i32(a,uint32(e)+4)=aN
*_i32(a,uint32(e))=aM
aP= *_i32(a,uint32(l0)+48)
m.T0[aP].(func(*base.Module,int32))(m,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto g
}
p=ao
goto c
}
func Fn13394(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var S,T,U,V,u,W,v,f,w,X,Y,Z,aa,ab,x,b int32
var y,ac,z,ad,ae,n,af,g,A,ag,ah,ai,aj,ak,B,c int32
var C,al,am,an,h,o,D,q,ao,r,E,s,t,ap,F,aq int32
var G,i,p,j,H,ar,as,at,au,av,I,d,J,aw,ax,K int32
var k,L,ay,az,aA,aB,aC,N,e,O,aD,aE,l,aF,P,aG int32
var Q,R,aH int32
S=m.G0
T=m.G4
if S-T<65536{goto d
}
U=m.G0
m.G0=U-32
V= *_i32(a,uint32(l1))
u=Fn13864(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if u!=0{goto e
}
z= *_i32(a,uint32(l1))
ad= *_i32(a,uint32(z)+16)
ae= *(*int32)(unsafe.Add(a,_consts[92]))
n=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,z+20,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if n!=0{goto f
}
an= *_i32(a,uint32(l1))
h=an+20
o=0
Fn37763(m)
a=m.M
D=Fn37989(m,h,61)
a=m.M
if h==D{goto g
}
q=D-h
ao=int32(*_u8(a,uint32(h+q)))
if ao!=0{i=o
goto b
}
r= *(*int32)(unsafe.Add(a,_consts[93]))
if r==0{i=o
goto b
}
E= *_i32(a,uint32(r))
if E==0{i=o
goto b
}
s=E
t=r+4
h:ap=Fn38000(m,h,s,q)
a=m.M
if ap==0{goto i
}
j:G= *_i32(a,uint32(t))
if G!=0{s=G
t=t+4
goto h
}
i=o
b:p=i
k:if p!=0{goto l
}
if l2!=0{goto m
}
aE=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if aE==1{goto n
}
aG= *(*int32)(unsafe.Add(a,_consts[18]))
Q=aG
R=6
o: *_i32(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=R
*_i32(a,uint32(l0))=Q
c:aH=m.G0
m.G0=aH+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:v= *_i32(a,uint32(u))
f= *_i32(a,uint32(v)+16)
w=(f+28)& -8
X=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if X==1{goto p
}
aa=Fn11462(m,w)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
x=22
b=aa
q: *_i32(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=x
*_i32(a,uint32(b))=1
y=b+20
if f!=0{goto r
}
s: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=b
ac=0
*_u8(a,uint32(y+f))=uint8(ac)
goto c
p:Y=Fn11413(m,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
x=150
b=Y
goto q
r:base.MemoryCopy(m,y,v+20,f)
goto s
f:g=Fn37997(m,n)
a=m.M
A=(g+28)& -8
ag=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if ag==1{goto t
}
aj=Fn11462(m,A)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
B=22
c=aj
u: *_i32(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=0
*_i32(a,uint32(c)+4)=B
*_i32(a,uint32(c))=1
C=c+20
if g!=0{goto v
}
w: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=c
al=0
*_u8(a,uint32(C+g))=uint8(al)
Fn11415(m,n)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
t:ah=Fn11413(m,A)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
B=150
c=ah
goto u
v:base.MemoryCopy(m,C,n,g)
goto w
g:p=0
goto k
x:i=F+1
goto b
i:F=s+q
aq=int32(*_u8(a,uint32(F)))
if aq==61{goto x
}
goto j
l:j=Fn37997(m,p)
a=m.M
H=(j+28)& -8
ar=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if ar==1{goto y
}
au=Fn11462(m,H)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
I=22
d=au
z: *_i32(a,uint32(d)+16)=j
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d)+4)=I
*_i32(a,uint32(d))=1
J=d+20
if j!=0{goto A
}
B: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=d
aw=0
*_u8(a,uint32(J+j))=uint8(aw)
goto c
y:as=Fn11413(m,H)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
I=150
d=as
goto z
A:base.MemoryCopy(m,J,p,j)
goto B
m:ax= *_i32(a,uint32(l2))
K=ax+20
k=Fn37997(m,K)
a=m.M
L=(k+28)& -8
ay=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if ay==1{goto C
}
aB=Fn11462(m,L)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
N=22
e=aB
D: *_i32(a,uint32(e)+16)=k
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+4)=N
*_i32(a,uint32(e))=1
O=e+20
if k!=0{goto E
}
F: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=e
aD=0
*_u8(a,uint32(O+k))=uint8(aD)
goto c
C:az=Fn11413(m,L)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
N=150
e=az
goto D
E:base.MemoryCopy(m,O,K,k)
goto F
n:l=Fn11413(m,24)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
P=0
*_u8(a,uint32(l)+20)=uint8(P)
*_i32(a,uint32(l)+16)=P
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=644245094401
Q=l
R=262
goto o
}
func Fn14355(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,af,c,G,H,ag,g,ah,p,q,h,I,r,i,J,s int32
var K,L,N,O,d,ai,aj,f,t,ak,u,v,P,al,Q,R int32
var S,w,x,am,y,T,z,A,U,an,B,j,V,W,ao,e int32
var ap,C,X,D,k,Y,E,l,Z,F,aa,ab,ac,ad,aq,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var b,aI,aJ,ae int32
var n,aK,aL int64
_,_=ai,aJ
o=0
af=m.G0
c=af-16
m.G0=c
G=47
H=Fn37989(m,l1,G)
a=m.M
ag=int32(*_u8(a,uint32(H)))
if ag==G{goto g
}
g=o
h:if g!=0{goto i
}
ah=Fn37997(m,l1)
a=m.M
p=ah
j:if p!=0{goto k
}
N=o
l:O=0
*_u8(a,uint32(l0+N))=uint8(O)
if g==O{goto b
}
d=g
c:ai=9440401
aj=m.G0
f=aj-32
n=0
*_i64(a,uint32(f)+24)=n
*_i64(a,uint32(f)+16)=n
*_i64(a,uint32(f)+8)=n
*_i64(a,uint32(f))=n
t=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if t==0{goto m
}
ak=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if ak!=0{goto n
}
A=0
o:U=A+1
an=int32(*_u8(a,uint32(d+A)))
if an==t{A=U
goto o
}
B=U-1
d:j=B+d
V=47
W=Fn37989(m,j,V)
a=m.M
ao=int32(*_u8(a,uint32(W)))
if ao==V{goto p
}
e=0
q:if e!=0{goto r
}
ap=Fn37997(m,j)
a=m.M
C=ap
s:X=0
if C!=0{goto t
}
ac=X
u:ad=0
*_u8(a,uint32(ac+c))=uint8(ad)
aq= *_i32(a,uint32(c))
ar= *_i32(a,uint32(c)+3)
if aq^1869506409|(ar^6648431)==ad{goto v
}
aK=int64(*_u8(a,uint32(c)+8))
aL= *_i64(a,uint32(c))
if aK|(aL^8388355023983178356)!=0{goto e
}
at=1
*_u8(a,uint32(l2)+33)=uint8(at)
e:if e!=0{d=e
goto c
}
b:au=int32(*_u8(a,uint32(l0)))
if au==0{b=23790736
goto a
}
av=Fn37990(m,l0,9418057)
a=m.M
if av==0{b=23790744
goto a
}
aw=Fn37990(m,l0,9368049)
a=m.M
if aw==0{b=23790752
goto a
}
ax=Fn37990(m,l0,9381356)
a=m.M
if ax==0{b=23790760
goto a
}
ay=Fn37990(m,l0,8813574)
a=m.M
if ay==0{b=23790768
goto a
}
az=Fn37990(m,l0,8817405)
a=m.M
if az==0{b=23790776
goto a
}
aA=Fn37990(m,l0,8746831)
a=m.M
if aA==0{b=23790784
goto a
}
aB=Fn37990(m,l0,9115575)
a=m.M
if aB==0{b=23790792
goto a
}
aC=Fn37990(m,l0,8765768)
a=m.M
if aC==0{b=23790800
goto a
}
aD=Fn37990(m,l0,9429243)
a=m.M
if aD==0{b=23790808
goto a
}
aE=Fn37990(m,l0,9372828)
a=m.M
if aE==0{b=23790816
goto a
}
aF=Fn37990(m,l0,9429280)
a=m.M
if aF==0{b=23790824
goto a
}
aG=Fn37990(m,l0,9375450)
a=m.M
if aG==0{b=23790832
goto a
}
aH=Fn37990(m,l0,9368257)
a=m.M
if aH!=0{goto w
}
b=23790840
a:aI= *_i32(a,uint32(b)+4)
aJ=Fn37985(m,l0,aI)
a=m.M
w:ae=1
x:m.G0=c+16
return ae
g:g=H
goto h
i:p=g-l1
goto j
k:q=l1
h=o
I=p
y:r=int32(*_u8(a,uint32(q)))
if uint32((r-65)&255)<26{goto z
}
i=r
A:if 26<=uint32((i-97)&255){goto B
}
C:J=h+1
if 31<uint32(J){ae=0
goto x
}
*_u8(a,uint32(l0+h))=uint8(i)
s=J
D:K=1
L=I-K
if L!=0{q=q+K
h=s
I=L
goto y
}
N=s
goto l
z:i=r|32
goto A
B:if 9<uint32((i-48)&255){s=h
goto D
}
goto C
m:B=0
goto d
n:u=9440402
v=t
E:P=f+int32(uint32(v)>>3)&28
al= *_i32(a,uint32(P))
Q=1
*_i32(a,uint32(P))=int32(int64(al)|int64(Q<<(uint(v)%32)))
R=int32(*_u8(a,uint32(u)))
if R!=0{u=u+Q
v=R
goto E
}
S=int32(*_u8(a,uint32(d)))
if S==0{z=d
goto f
}
w=d
x=S
F:am= *_i32(a,uint32(f+int32(uint32(x)>>3)&28))
if int32(uint32(am)>>(uint(x)%32))&1==0{z=w
goto f
}
y=w+1
T=int32(*_u8(a,uint32(y)))
if T!=0{w=y
x=T
goto F
}
z=y
f:B=z-d
goto d
p:e=W
goto q
r:C=e-j
goto s
t:D=j
k=X
Y=C
G:E=int32(*_u8(a,uint32(D)))
if uint32((E-65)&255)<26{goto H
}
l=E
I:if 26<=uint32((l-97)&255){goto J
}
K:Z=k+1
if 15<uint32(Z){goto e
}
*_u8(a,uint32(k+c))=uint8(l)
F=Z
L:aa=1
ab=Y-aa
if ab!=0{D=D+aa
k=F
Y=ab
goto G
}
ac=F
goto u
H:l=E|32
goto I
J:if 9<uint32((l-48)&255){F=k
goto L
}
goto K
v:as=1
*_u8(a,uint32(l2)+32)=uint8(as)
if e!=0{d=e
goto c
}
goto b
goto b
}
func Fn15028(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,p,Z,aa,ab,A,ac,ad,q,B,ae,af,ag,ah,ai,e int32
var b,k,r,f,aj,ak,al,am,C,an,ao,D,ap,aq,ar,as int32
var E,s,d,at,F,G,H,t,au,u,v,I,J,K,L,N int32
var av,aw,ax,ay,az,aA,aB,c,g,w,n,x,h,aC,O,i int32
var P,aD,aE,Q,R,S,T,U,aF,aG,aH,aI,j int32
var V,o,W,y,X,aJ,Y,aK,z,aL int64
l=0
p= -1
if l0==l{j=p
goto c
}
Z= *_i32(a,uint32(l0)+16)
if Z!=7247{j=p
goto c
}
aa= *_i32(a,uint32(l0)+104)
switch aa+5{case 0,5:goto g
default:}
ab= *_i32(a,uint32(l0)+56)
if ab==0{j=p
goto c
}
g:A=0
Fn15027(m,l0,A,A)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if l2<0{goto h
}
if l2==0{i=l
goto d
}
V= *_i64(a,uint32(l0)+96)
if V==0{goto e
}
o=V
i:q= *_i32(a,uint32(l0))
if q!=0{goto j
}
af= *_i32(a,uint32(l0)+72)
if af!=0{goto k
}
l:ah=Fn15029(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah== -1{i=l
goto d
}
aK= *_i64(a,uint32(l0)+96)
z=aK
m:if z!=0{o=z
goto i
}
e:e=l1
b=l2
k=l
n:r= *_i32(a,uint32(l0))
if r!=0{goto o
}
an= *_i32(a,uint32(l0)+72)
if an!=0{goto p
}
q:D= *_i32(a,uint32(l0)+52)
if D!=0{goto r
}
s:aq=Fn15029(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!= -1{w=e
n=b
x=0
h=k
goto f
}
as= *_i32(a,uint32(l0))
if as!=0{goto t
}
E= -1
u:w=e
n=b
x=E
h=k
f:if n==0{i=h
goto d
}
if x==0{e=w
b=n
k=h
goto n
}
aC= *_i32(a,uint32(l0)+72)
if aC==0{i=h
goto d
}
O=h
v: *_i32(a,uint32(l0)+76)=1
i=O
d:if i!=0{j=i
goto c
}
P= -1
aD= *_i32(a,uint32(l0)+104)
switch aD+5{case 0,5:goto w
default:j=P
}
c:return j
a:return 0
h:Fn15027(m,l0,-2,8482022)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return-1
j:W=base.I64_extend_i32_u(q)
if o<W{goto x
}
y=W
y:B=base.I32_wrap_i64(y)
*_i32(a,uint32(l0))=q-B
ae= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ae+B
X=y&4294967295
aJ= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=X+aJ
Y=o-X
*_i64(a,uint32(l0)+96)=Y
z=Y
goto m
x:y=o
goto y
k:ag= *_i32(a,uint32(l0)+116)
if ag==0{goto e
}
goto l
b:aL= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=aL+base.I64_extend_i32_u(c)
w=e+c
n=b-c
x=g
h=c+k
goto f
o:if uint32(r)<uint32(b){goto z
}
f=b
A:if f!=0{goto B
}
C:ak= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ak+f
al= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=al-f
am= *_i32(a,uint32(l0)+104)
if am!=0{goto D
}
C=0
E:c=f
g=C
goto b
z:f=r
goto A
B:aj= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,e,aj,f)
goto C
D:C= -1
goto E
p:ao= *_i32(a,uint32(l0)+116)
if ao==0{O=k
goto v
}
goto q
F:if D==1{goto G
}
*_i32(a,uint32(l0)+124)=e
*_i32(a,uint32(l0)+128)=b
az=Fn15030(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=0
c=aB
g=az
goto b
r:ap= *_i32(a,uint32(l0)+28)
if uint32(ap<<1)<=uint32(b){goto F
}
goto s
t:E=0
goto u
G:s=0
*(*int32)(unsafe.Add(a,_consts[38]))=s
*_i32(a,uint32(l0)+56)=s
d=s
H:at= *_i32(a,uint32(l0)+20)
F=1073741824
G=b-d
if uint32(F)<=uint32(G){goto I
}
H=G
J:t=Fn14034(m,at,e+d,H)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if t<=0{goto K
}
u=d+t
if uint32(u)<uint32(b){d=u
goto H
}
c=u
g=0
goto b
K:if t<0{goto L
}
*_i32(a,uint32(l0)+72)=1
c=d
g=0
goto b
I:H=F
goto J
L:v= *(*int32)(unsafe.Add(a,_consts[38]))
if v!=6{goto M
}
*_i32(a,uint32(l0)+56)=1
if d!=0{c=d
g=0
goto b
}
M:I= -1
J= *(*int32)(unsafe.Add(a,_consts[97]))
if J==0{goto N
}
L=J
O:if uint32(v)<=76{goto P
}
N=0
Q:av=int32(*_u16(a,uint32(N<<1)+uint32(_consts[98])))
aw= *_i32(a,uint32(L)+20)
ax=Fn37851(m,av+26781896,aw)
a=m.M
Fn15027(m,l0,I,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c=d
g=I
goto b
N:K=28255024
*(*int32)(unsafe.Add(a,_consts[97]))=K
L=K
goto O
P:N=v
goto Q
w:aE= *_i32(a,uint32(l0)+56)
if aE==0{goto R
}
Q= *(*int32)(unsafe.Add(a,_consts[38]))
R= *(*int32)(unsafe.Add(a,_consts[97]))
if R==0{goto S
}
T=R
T:if uint32(Q)<=76{goto U
}
U=0
V:aF=int32(*_u16(a,uint32(U<<1)+uint32(_consts[98])))
aG= *_i32(a,uint32(T)+20)
aH=Fn37851(m,aF+26781896,aG)
a=m.M
Fn15027(m,l0,-1,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
j=P
goto c
R:return 0
S:S=28255024
*(*int32)(unsafe.Add(a,_consts[97]))=S
T=S
goto T
U:U=Q
goto V
}
func Fn15276(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var b,d,U,x,j,y,k,V,z,W,A,B,C,D,E,X int32
var Y,c,Z,aa,e,ab,ac,ad,l,n,f,F,ae,o,g,af int32
var ag,ah,ai,aj,G,H,p,ak,I,J,al,K,am,L,N,q int32
var r,s,an,t,u,v,h,O,P,ao,Q,ap,i,w,aq,ar int32
var R,S,T,as,at,au int32
b=0
if l3==2{goto k
}
if l0==0{goto l
}
ac= *_i32(a,uint32(l0)+212)
if 1<ac{goto a
}
ad= *_i32(a,uint32(l0)+396)
l= *_i32(a,uint32(l0)+388)
if ad!=3{f=0
goto c
}
n=1
if uint32(l-n)<2{f=n
goto c
}
if uint32(l-115)<2{f=n
goto c
}
f=base.B2i32(uint32(l-1500)<100)
c:if f!=0{goto a
}
if l4==1{goto m
}
if l4!=3{g=0
goto d
}
o=1
if uint32(l3-o)<2{g=o
goto d
}
if uint32(l3-115)<2{g=o
goto d
}
g=base.B2i32(uint32(l3-1500)<100)
d:if g!=0{goto e
}
if l3==89{goto e
}
if l3==114{goto e
}
af=int32(*_u16(a,uint32(l0)+476))
if 100<=uint32(af){goto n
}
o:if l4!=3{goto f
}
ah= *_i32(a,uint32(l0)+288)
if ah!=0{goto g
}
*_i32(a,uint32(l0)+212)=1
g: *_i32(a,uint32(l0)+12)=0
f: *_i32(a,uint32(l0)+84)=l3
ai=int32(*_u16(a,uint32(l0)+476))
aj=ai+1
*_u16(a,uint32(l0)+476)=uint16(aj)
p:G= *_i32(a,uint32(l0)+360)
if G&32!=0{t=b
u=b
v=0
goto h
}
if l4==1{goto q
}
r:H= *_i32(a,uint32(l0)+496)
if H!=0{q=H
r=b
s=500
goto i
}
p= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(p)+108)
if ak== -554844497{goto s
}
t:switch l2-4{case 0,19:goto u
default:}
if l4==1{goto v
}
K=88
w:am= *_i32(a,uint32(p+K))
L=0
N=am
x:q=L
r=N
s=4
i:an= *_i32(a,uint32(s+l0))
t=q
u=r
v=an
h:h= *_i32(a,uint32(l0)+36)
if h==0{goto y
}
O= *_i32(a,uint32(h)+4)
if O!=0{i=h
w=O
goto j
}
P= *_i32(a,uint32(l0)+40)
if P<2{i=h
w=0
goto j
}
ao= *_i32(a,uint32(l0)+48)
Q= *_i32(a,uint32(ao+P<<2-8))
ap= *_i32(a,uint32(Q)+4)
i=Q
w=ap
j:aq= *_i32(a,uint32(i)+32)
ar= *_i32(a,uint32(i)+28)
R=w
S=aq
T=ar
z:as=Fn15150(m,t,u,v,l0,l1,l2,l3,l4,R,T,l5,l6,l7,l8,S,l9,l10)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if 0<=as{goto a
}
Fn15273(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
a:return
k:if l0==0{goto A
}
*_i32(a,uint32(l0)+172)= -1
x=2
*_i32(a,uint32(l0)+84)=x
*_i32(a,uint32(l0)+212)=x
j=0
*_i32(a,uint32(l0)+12)=j
y= *_i32(a,uint32(l0)+496)
if y!=0{goto B
}
k= *_i32(a,uint32(l0))
V= *_i32(a,uint32(k)+108)
if V== -554844497{goto C
}
D:W= *_i32(a,uint32(k)+88)
A=0
B=W
E:C=A
D=B
E=4
F:X= *_i32(a,uint32(l0+E))
Fn15147(m,C,D,X,1,l0+384)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
return
A:d=0
Fn15147(m,d,d,d,1,d)
a=m.M
U=m.ExcPending
if U==0{return
}
b:return
B:C=y
D=j
E=500
goto F
C:z= *_i32(a,uint32(k)+124)
if z!=0{A=z
B=j
goto E
}
goto D
l:c=0
Z=Fn15150(m,c,c,c,c,l1,l2,l3,l4,c,c,l5,l6,l7,l8,c,l9,l10)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if 0<=Z{goto a
}
e=0
Fn15147(m,e,e,e,1,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
return
m:F=int32(*_u16(a,uint32(l0)+478))
if 99<uint32(F){goto a
}
ae=F+1
*_u16(a,uint32(l0)+478)=uint16(ae)
goto p
e: *_i32(a,uint32(l0)+212)=2
if l4!=3{goto f
}
goto g
n:if uint32(l4)<3{goto a
}
ag= *_i32(a,uint32(l0)+12)
if ag==0{goto a
}
goto o
q:if G&64!=0{t=b
u=b
v=0
goto h
}
goto r
s:I= *_i32(a,uint32(p)+124)
if I!=0{L=I
N=b
goto x
}
goto t
u:if l4==1{goto G
}
J=112
H:al= *_i32(a,uint32(l0+J))
q=0
r=al
s=108
goto i
G:J=116
goto H
v:K=84
goto w
y:R=b
S=b
T=0
goto z
}
func Fn16040(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var i,J,b,K,L,u,N,v,O,j,w,P,Q,g,c,x int32
var n,R,S,T,U,V,W,X,o,p,k,d,h,y,z,A int32
var Y,Z,aa,ab,ac,q,e,ad,ae,r,B,af,ag,ah,ai,aj int32
var ak,C,al,am,an,ao,ap,aq,l,ar,D,as,at,au,s,E int32
var av,aw,ax,ay,az,F,aA,aB,aC,aD,aE,aF,G,aG,H,aH int32
var aI,aJ,I,aK,t,f,aL,aM,aN,aO int32
i=0
J=m.G0
b=J-16
m.G0=b
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=i
Fn15903(m,b+8,l0,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+8)
u=Fn15592(m,L,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+8)=u
v=Fn15592(m,u,9510092)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+8)=v
j=l2+l3
if 0<j{goto j
}
I=Fn15592(m,v,9843598)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+8)=I
t=I
d:f=0
Fn15894(m,l0,2,1871,f,f,t,f,f,f,f)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(b)+8)
aN= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[aN].(func(*base.Module,int32))(m,aM)
a=m.M
aO=m.ExcPending
if aO==0{m.G0=b+16
return
}
a:return
j:if j==1{goto k
}
w=9717615
l:P=Fn15578(m,w)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+12)=P
g=i
m:c= *_i32(a,uint32(l4+g<<2))
if c==0{goto b
}
x=int32(*_u8(a,uint32(c)))
if x!=110{goto n
}
n=110
R=int32(*_u8(a,uint32(c)+1))
if R!=111{k=n
d=c
goto c
}
S=int32(*_u8(a,uint32(c)+2))
if S!=116{k=n
d=c
goto c
}
T=int32(*_u8(a,uint32(c)+3))
if T!=32{k=n
d=c
goto c
}
U= *_i32(a,uint32(b)+12)
V=Fn15592(m,U,8666855)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+12)=V
X=int32(*_u8(a,uint32(c)+4))
o=X
p=c+4
o:if o&255==42{goto p
}
k=o
d=p
c:h=0
y=k
q:z=y&255
if z==0{goto e
}
if z==124{goto e
}
A=1
Y=int32(*_u8(a,uint32(h+d+A)))
h=h+A
y=Y
goto q
k:w=9717599
goto l
r:aA= *_i32(a,uint32(b)+12)
aB=Fn15592(m,aA,9820846)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b)+12)=aB
aD= *_i32(a,uint32(b)+8)
aE=Fn15602(m,b+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
G=Fn15592(m,aD,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+8)=G
H= *_i32(a,uint32(b)+12)
if H==0{t=G
goto d
}
aH= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[aH].(func(*base.Module,int32))(m,H)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+12)=0
aJ= *_i32(a,uint32(b)+8)
t=aJ
goto d
b:F=g+1
if F!=j{g=F
goto m
}
goto r
f:ad=int32(*_u8(a,uint32(q)))
if ad==0{goto s
}
r=q+1
B=int32(*_u8(a,uint32(r)))
if l3!=0{goto t
}
if B&255!=42{goto g
}
u:ai=Fn15578(m,8390737)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
l=ai
v:ar= *_i32(a,uint32(b)+12)
D=Fn15592(m,ar,l)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if l==0{s=D
goto h
}
at= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[at].(func(*base.Module,int32))(m,l)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
s=D
h:E=Fn15592(m,s,e)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+12)=E
if e!=0{goto w
}
i:if j-1<=g{goto b
}
ay=Fn15592(m,E,9716809)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+12)=ay
goto b
p:ab=Fn15578(m,9511338)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
q=p+1
e=ab
goto f
n:o=x
p=c
goto o
x:Z=Fn15590(m,0,d,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
q=h+d
e=Z
goto f
e:goto x
s:ae= *_i32(a,uint32(b)+12)
s=ae
goto h
g:ak=Fn37997(m,r)
a=m.M
if g<l2{goto y
}
C=9361148
z:al=Fn15578(m,C)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn15590(m,al,r,ak)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn15592(m,an,8390771)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
l=ap
goto v
A:af=int32(*_u8(a,uint32(e)))
if af!=42{goto u
}
ag= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ag].(func(*base.Module,int32))(m,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
t:if B&255==42{goto A
}
goto g
y:C=8391101
goto z
w:aw= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[aw].(func(*base.Module,int32))(m,e)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto i
goto i
}
func Fn16212(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,aa,b,ab,l,x,p,q,y,r,z,s,A,B,ac,n int32
var ad,C,D,E,F,t,h,ae,d,af,G,ag,H,ah,ai,I int32
var aj,ak,al,am,an,e,J,i,K,L,N,O,c,ao,ap,aq int32
var P,Q,ar,as,R,S,T,U,u,j,at,f,au,V,av,W int32
var aw,ax,X,ay,az,aA,aB,aC,g,Y,aD,v,aE,aF,aG,aH int32
var k,Z,w int32
o=0
if l1==o{w=o
goto e
}
aa= *(*int32)(unsafe.Add(a,_consts[99]))
b=m.T0[aa].(func(*base.Module,int32)int32)(m,12)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if b==0{w=o
goto e
}
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
l=l1
l:x=int32(*_u8(a,uint32(l)))
switch x{case 0:goto i
default:case 9,10,13,32:goto m
}
p=l1
q=l
y=x
n:r=q
z=y
s=q-p
o:switch z&255{case 0,9,10,13,32:goto p
default:}
A=1
B=r+A
ac=int32(*_u8(a,uint32(B)))
r=B
z=ac
s=s+A
goto o
e:return w
a:return 0
i:w=b
goto e
m:l=l+1
goto l
p:n=Fn15577(m,p,s)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if n==0{goto q
}
i=0
if l0==i{c=i
goto b
}
if n==0{c=i
goto b
}
K= *_i32(a,uint32(l0)+64)
if K==0{c=i
goto b
}
L=Fn15177(m,K,n)
a=m.M
if L==0{c=i
goto b
}
N= *_i32(a,uint32(L)+8)
if N!=0{goto r
}
O=l0
s:c=O
b:ao= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ao].(func(*base.Module,int32))(m,n)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if c==0{goto f
}
aq= *_i32(a,uint32(c)+4)
switch aq-1{case 0:Q=c
goto j
case 1:goto t
default:}
f:k=r
u:Z=int32(*_u8(a,uint32(k)))
switch Z{case 0:goto i
default:case 9,10,13,32:goto v
}
p=k
q=k
y=Z
goto n
g:aG= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[aG].(func(*base.Module,int32))(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
return 0
h:aE= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[aE].(func(*base.Module,int32))(m,v)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto g
k:aD= *_i32(a,uint32(b)+8)
v=aD
goto h
q:C= *_i32(a,uint32(b)+8)
if C==0{goto g
}
D= *_i32(a,uint32(b))
if D<=0{v=C
goto h
}
E=0
F=E
t=E
h=D
w:ae= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(ae+t))
if d==0{e=h
goto c
}
af= *_i32(a,uint32(d)+4)
if af!=18{e=h
goto c
}
G= *_i32(a,uint32(d))
if G==0{e=h
goto c
}
ag= *_i32(a,uint32(G)+4)
if ag==18{e=h
goto c
}
H= *_i32(a,uint32(d)+8)
if H!=0{goto x
}
y:I= *_i32(a,uint32(d)+12)
if I!=0{goto z
}
A:al= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[al].(func(*base.Module,int32))(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b))
e=an
c:J=F+1
if J<e{F=J
t=t+4
h=e
goto w
}
goto k
x:ah= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ah].(func(*base.Module,int32))(m,H)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto y
z:aj= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[aj].(func(*base.Module,int32))(m,I)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto A
r:O=N
goto s
j:ar=Fn16160(m,b,Q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if 0<=ar{goto f
}
R= *_i32(a,uint32(b)+8)
if R==0{goto g
}
S= *_i32(a,uint32(b))
if S<=0{v=R
goto h
}
T=0
U=T
u=T
j=S
B:at= *_i32(a,uint32(b)+8)
f= *_i32(a,uint32(at+u))
if f==0{g=j
goto d
}
au= *_i32(a,uint32(f)+4)
if au!=18{g=j
goto d
}
V= *_i32(a,uint32(f))
if V==0{g=j
goto d
}
av= *_i32(a,uint32(V)+4)
if av==18{g=j
goto d
}
W= *_i32(a,uint32(f)+8)
if W!=0{goto C
}
D:X= *_i32(a,uint32(f)+12)
if X!=0{goto E
}
F:aA= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[aA].(func(*base.Module,int32))(m,f)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b))
g=aC
d:Y=U+1
if Y<g{U=Y
u=u+4
j=g
goto B
}
goto k
t:P= *_i32(a,uint32(c)+20)
if P==0{goto f
}
Q=P
goto j
C:aw= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[aw].(func(*base.Module,int32))(m,W)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto D
E:ay= *(*int32)(unsafe.Add(a,_consts[23]))
m.T0[ay].(func(*base.Module,int32))(m,X)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto F
v:k=k+1
goto u
}
func Fn16547(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,G,c,q,H,I,J,r,s,f,h,t,K,L,i,N int32
var u,v,b,O,P,Q,j,R,S,T,U,V,w,W,X,Y int32
var x,Z,aa,ab,k,ac,ad,ae,af,ag,l,ah,y,ai,aj,ak int32
var al,z,n,am,an,A,ao,ap,B,aq,ar,C,as,at,D,au int32
var av,aw,E,ax,ay,az,o,aA,aB,aC,aD,F,aE,aF,aG,aH int32
var aI,aJ,d,e,aK,aL,aM,aN,p int32
_=aM
g=0
G=m.G0
c=G-16
m.G0=c
*_i32(a,uint32(c)+12)=g
if l1!=0{goto e
}
if l0==0{p=g
goto c
}
Fn17914(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
r=l0
f:s=l0+124
f=r
h=g
t=l0+128
g:if l2==0{goto h
}
u= *_i32(a,uint32(s))
v= *_i32(a,uint32(t))
b=Fn17197(m,24127332)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if b==0{goto i
}
S=Fn17205(m,b,108,3,l2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S<=0{goto j
}
X= *_i32(a,uint32(f))
Y= *_i32(a,uint32(f)+672)
x=Fn20027(m,X,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(c)+12)=x
if x==0{goto k
}
ad=Fn19142(m,b,c+12,u,v)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto l
}
y= *_i32(a,uint32(c)+12)
if h==0{goto m
}
ak=Fn16539(m,l1,y)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
z=ak
n:n=0
am=Fn17920(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{d=n
e=b
goto b
}
if z==0{d=n
e=b
goto b
}
if h==0{goto o
}
B=0
aq=Fn16434(m,l1,88,B,B)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
C=aq
p:if C==0{d=n
e=b
goto b
}
q:as= *_i32(a,uint32(f))
at= *_i32(a,uint32(f)+672)
D=Fn20027(m,as,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(c)+8)=D
if D==0{goto r
}
ay=Fn19140(m,b,c+8,u,v)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
o= *_i32(a,uint32(c)+8)
if ay==0{goto s
}
if h==0{goto t
}
aC=Fn16434(m,l1,89,0,o)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
F=aC
u:if F!=0{goto q
}
aE= *_i32(a,uint32(c)+8)
Fn20024(m,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
d=0
e=b
b:aK= *_i32(a,uint32(c)+12)
Fn20024(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn17198(m,e)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
p=d
c:m.G0=c+16
return p
e:q= *_i32(a,uint32(l1)+4)
Fn17914(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if l0!=0{r=q
goto f
}
I= *_i32(a,uint32(l1))
if I!=0{p=g
goto c
}
s=l1+4084
f=q
h=1
t=l1+4088
goto g
a:return 0
h:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9134436,492,8943449)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=0
Fn17930(m,20,786690,i,i)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d=i
e=0
goto b
i:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9134436,498,8943449)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j=0
Fn17930(m,20,524295,j,j)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=j
e=0
goto b
j:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9134436,503,8943449)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
w=0
Fn17930(m,20,524290,w,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=0
e=b
goto b
k:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9134436,509,8943449)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
k=0
Fn17930(m,20,524301,k,k)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=k
e=b
goto b
l:Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9134436,515,8943449)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
l=0
Fn17930(m,20,524297,l,l)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d=l
e=b
goto b
m:ai=Fn16543(m,l0,y)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
z=ai
goto n
o:A=0
ao=Fn16463(m,l0,88,A,A)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
C=ao
goto p
d:d=1
e=b
goto b
s:Fn20024(m,o)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn17921(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=75497580{goto v
}
Fn17914(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto d
r:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9134436,549,8943449)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
E=0
Fn17930(m,20,524301,E,E)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto d
t:aA=Fn16463(m,l0,89,0,o)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
F=aA
goto u
v:d=0
e=b
goto b
}
func Fn16757(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,E,F,e,G,f,H,g,I,J,h,K,q,r,s,t int32
var L,N,O,i,P,Q,R,S,T,U,u,V,W,X,Y,Z int32
var v,aa,ab,ac,ad,ae,af,w,x,ag,c,ah,ai,aj,j,ak int32
var al,d,am,an,ao,ap,aq,ar,k,as,at,au,l,av,aw,ax int32
var n,ay,az,y,aA,aB,z,aC,aD,b int32
var A,aE,o,B,aF,p,C int64
D=m.G0
E=m.G4
if D-E<65536{goto j
}
F=m.G0
e=F-16
m.G0=e
*_i32(a,uint32(e)+12)=112
G= *_i32(a,uint32(l0)+32)
f= *_i32(a,uint32(l0)+4)
A=0
if l0==0{o=A
goto e
}
H= *_i32(a,uint32(l0))
if H!=0{o=A
goto e
}
aE= *_i64(a,uint32(l0)+2008)
o=aE
e:if f!=0{goto k
}
l:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9123030,1263,8935573)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=0
Fn16899(m,l0,80,786691,h,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=h
b:m.G0=e+16
return b
j:base.Wasm_trap_unreachable()
for{}
m:q= *_i32(a,uint32(f)+336)
if q!=0{s=f
t=q
goto f
}
r= *_i32(a,uint32(g)+336)
if r!=0{s=g
t=r
goto f
}
i=3
n:P= *_i32(a,uint32(l0)+60)
if P==0{goto c
}
if l2==0{goto c
}
if i!=0{goto c
}
Q= *_i32(a,uint32(l0)+952)
if Q!=0{goto c
}
R= *_i32(a,uint32(l0)+1896)
S= *_i32(a,uint32(R)+736)
Fn18829(m,S,9123030,1285)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+2092)
u=Fn18840(m,U,9123030,1286)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(W)+736)=u
if u!=0{goto c
}
X= *_i32(a,uint32(l0)+2092)
if X==0{goto c
}
Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9123030,1288,8935573)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=0
Fn16899(m,l0,80,786691,v,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c:ab= *_i32(a,uint32(l0)+464)
if ab!=0{goto o
}
p:ad= *_i32(a,uint32(l0)+2596)
if f==ad{goto d
}
ae= *_i32(a,uint32(l0)+1856)
if ae!=0{goto d
}
af= *_i32(a,uint32(f)+80)
w=1
*_i32(a,uint32(f)+80)=af+w
x= *_i32(a,uint32(l0)+2596)
ag= *_i32(a,uint32(x)+80)
*_i32(a,uint32(x)+80)=ag-w
d:c=1
switch i{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
default:b=c
goto b
}
k:g= *_i32(a,uint32(l0)+2596)
if g!=0{goto m
}
goto l
a:return 0
f:L= *_i32(a,uint32(s)+340)
N=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,G,e+12,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i=N
goto n
o:ac= *_i32(a,uint32(l0)+596)
if ac!=0{goto d
}
goto p
t: *_i32(a,uint32(l0)+2576)=0
b=c
goto b
r:y= *_i32(a,uint32(l0)+12)
aA= *_i32(a,uint32(y)+116)
aB=int32(*_u8(a,uint32(aA)+40))
if aB&8!=0{goto g
}
z= *_i32(a,uint32(y))
if z<772{goto g
}
if z!=65536{goto u
}
g:aC= *_i32(a,uint32(e)+12)
Fn16348(m,l0,1,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
u: *_i32(a,uint32(l0)+2576)=0
b=c
goto b
s:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9123030,1335,8935573)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
n=0
ay= *_i32(a,uint32(e)+12)
Fn16899(m,l0,ay,234,n,n)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b=n
goto b
q:ah= *_i32(a,uint32(l0)+2132)
if ah==0{b=c
goto b
}
if o&16384!=0{b=c
goto b
}
B=0
if l0==0{p=B
goto h
}
ai= *_i32(a,uint32(l0))
if ai!=0{p=B
goto h
}
aF= *_i64(a,uint32(l0)+2008)
p=aF
h:if p&16384==0{b=c
goto b
}
*_i32(a,uint32(l0)+2132)=0
aj= *_i32(a,uint32(l0)+952)
if aj!=0{b=c
goto b
}
j=0
if l0==j{d=j
goto i
}
ak= *_i32(a,uint32(l0))
if ak!=0{d=j
goto i
}
al= *_i32(a,uint32(l0)+1896)
d=al
i:if d!=0{goto v
}
Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9123030,1327,8935573)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
l=0
Fn16899(m,l0,80,786691,l,l)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
b=l
goto b
v:am= *_i32(a,uint32(d)+740)
Fn18829(m,am,9123030,1317)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
C=0
*_i64(a,uint32(d)+748)=C
*_i64(a,uint32(d)+740)=C
ao=Fn16559(m,l0,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{b=c
goto b
}
Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9123030,1323,8935573)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
k=0
Fn16899(m,l0,80,786691,k,k)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b=k
goto b
}
func Fn17027(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,T,b,e,w,j,U,k,x,V,W,X,Y,f,y,z int32
var l,Z,aa,n,ab,o,A,B,C,ac,ad,ae,af,D,E,F int32
var ag,i,ah,g,ai,aj,ak,p,G,H,al,am,an,ao,I,ap int32
var aq,J,K,L,q,r,h,ar,as,s,N,t,at,O,u,P int32
var au,av,aw,ax,ay,az,aA,aB,c,Q,R,S,d int32
_=aj
v=0
T=m.G0
b=T-32
m.G0=b
*_u8(a,uint32(b)+15)=uint8(v)
e= *_i32(a,uint32(l2)+4)
if l1&64!=0{goto g
}
f=v
h:if l1&128==0{goto i
}
j:l= -1
Z=Fn17026(m,l0,9582957,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{c=l
goto c
}
if l1&512==0{goto k
}
*_i32(a,uint32(b)+24)=l2
ag= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+20)=ag
i=Fn17123(m,b+20,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if i<=0{c=l
goto c
}
g=Fn18826(m,i,9119359,281)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if g==0{c=l
goto c
}
*_i32(a,uint32(b)+16)=g
aj=Fn17123(m,b+20,b+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if l0==0{goto l
}
p=0
m:G=b+30
H=int32(*_u8(a,uint32(p+g)))
al=int32(*_u8(a,uint32(H&15)+uint32(_consts[100])))
*_u8(a,uint32(G)+1)=uint8(al)
am=int32(*_u8(a,uint32(int32(uint32(H)>>4))+uint32(_consts[100])))
*_u8(a,uint32(G))=uint8(am)
an=Fn17026(m,l0,b+30,2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{goto n
}
I=p+1
if I!=i{p=I
goto m
}
l:Fn18829(m,g,9119359,286)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
J=i<<1
if J<0{goto d
}
c=J|1
c:Q= -1
if uint32(f^2147483647)<uint32(c){goto o
}
R=c+f
p:if c<0{goto q
}
S=R
r:d=S
b:m.G0=b+32
return d
g:w= -1
if e&-9==258{goto s
}
j=e
t:if uint32(j)<=30{goto u
}
k=9524458
v:x=Fn37997(m,k)
a=m.M
V=Fn17026(m,l0,k,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{d=w
goto b
}
X=Fn17026(m,l0,9362624,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{d=w
goto b
}
f=x+1
goto h
s:j=e&10
goto t
u:U= *_i32(a,uint32(j<<2)+uint32(_consts[101]))
k=U
goto v
a:return 0
d:c= -1
goto c
e:h= -1
ar= *_i32(a,uint32(l2)+8)
as= *_i32(a,uint32(l2))
if l1&16!=0{goto w
}
s=r
x:N=l1&1039
t=Fn17028(m,ar,as,s,N,b+15,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if t<0{d=h
goto b
}
if 2147483645-f<t{d=h
goto b
}
O=t+f
u=int32(*_u8(a,uint32(b)+15))
if u!=0{goto y
}
P=O
z:if l0==0{goto f
}
if u!=0{goto A
}
B:aw= *_i32(a,uint32(l2)+8)
ax= *_i32(a,uint32(l2))
ay=Fn17028(m,aw,ax,s,N,0,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay<0{d=h
goto b
}
if u==0{goto f
}
aA=Fn17026(m,l0,9599225,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{d=h
goto b
}
f:d=P
goto b
C:K=int32(*_i8(a,uint32(e)+uint32(_consts[102])))
if e==12{goto D
}
L=K|8
E:q=L
r=K
goto e
i:y=9
z=1
if l1&32!=0{q=y
r=z
goto e
}
if uint32(e-1)<=29{goto F
}
G:if l1&256==0{q=y
r=z
goto e
}
goto j
F:if int32(1)<<(uint(e)%32)&706998271==0{goto C
}
goto G
k:n= *_i32(a,uint32(l2))
if l0!=0{goto H
}
I:F=n<<1
if F<0{goto d
}
c=F|1
goto c
H:if n!=0{goto J
}
c=1
goto c
K:o=ab
A=n
L:B=b+20
C=int32(*_u8(a,uint32(o)))
ac=int32(*_u8(a,uint32(C&15)+uint32(_consts[100])))
*_u8(a,uint32(B)+1)=uint8(ac)
ad=int32(*_u8(a,uint32(int32(uint32(C)>>4))+uint32(_consts[100])))
*_u8(a,uint32(B))=uint8(ad)
ae=Fn17026(m,l0,b+20,2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto d
}
D=1
E=A-D
if E!=0{o=o+D
A=E
goto L
}
goto I
J:ab= *_i32(a,uint32(l2)+8)
goto K
n:Fn18829(m,g,9119359,286)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto d
D:L=1
goto E
w:s=q
goto x
y:P=O+2
goto z
A:au=Fn17026(m,l0,9599225,1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{d=h
goto b
}
goto B
o:R=Q
goto p
q:S=Q
goto r
}
func Fn18858(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,ar,d,v,as,e,w,at,x,y,au,f,z,A,B,C int32
var av,D,E,F,G,H,g,I,J,K,L,N,h,i,O,P int32
var Q,aw,ax,ay,R,S,b,T,az,aA,aB,aC,j,U,V,W int32
var X,k,Y,Z,aa,ab,ac,l,n,ad,ae,af,aD,aE,aF,ag int32
var aG,ah,aH,ai,aI,aJ,c int32
var aj,o,ak,p,q,al,am,an,r,ao,s,t,ap,aq int64
u=0
ar=m.G0
d=ar-16
m.G0=d
v= *_i32(a,uint32(l0)+12)
as= *_i32(a,uint32(l1)+12)
e=v-as
if e!=0{goto d
}
w= *_i32(a,uint32(l1)+16)
if w&1!=0{c=u
goto b
}
if w&2==0{goto d
}
if l2==0{c=u
goto b
}
at= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(l1)+8)
y=at-x
au= *_i32(a,uint32(l1)+4)
if y==au{goto g
}
h: *_i64(a,uint32(l1)+4)=0
d:f= *_i32(a,uint32(l1)+8)
if f!=0{goto i
}
aw=int32(*_u8(a,uint32(l0)+24))
if aw&1==0{goto a
}
ax= *_i32(a,uint32(l1))
if ax==0{goto a
}
if e==0{goto j
}
k:R=0
S=e
l:b=R+1
T=int32(uint32(S)>>8)
if T!=0{R=b
S=T
goto l
}
if 8<uint32(b){goto e
}
az=Fn18856(m,l0,b,d+8)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
if az==0{goto e
}
aB= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aB+b
aC= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aC+b
j= *_i32(a,uint32(d)+8)
if j==0{goto f
}
an=base.I64_extend_i32_u(e)
U=b&3
if U==0{goto m
}
V=b
W=U
r=an
n:X=1
k=V-X
Y=k+j
*_u8(a,uint32(Y))=uint8(r)
ao=int64(uint64(r)>>8)
Z=W-X
if Z!=0{V=k
W=Z
r=ao
goto n
}
aa=k
s=ao
ab=Y
o:if 4<=uint32(b){goto p
}
aq=s
q:if aq==0{goto f
}
c=0
b:m.G0=d+16
return c
g: *_i32(a,uint32(l0)+8)=y
*_i32(a,uint32(l0)+12)=v-x
goto h
e:c=0
goto b
a:ai=1
if l2==0{c=ai
goto b
}
aI= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+20)=aI
Fn18829(m,l1,9122434,314)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
c=ai
goto b
i:z= *_i32(a,uint32(l0)+4)
if z==0{goto r
}
C=z
s:av= *_i32(a,uint32(l1)+4)
D=C+av
aj=base.I64_extend_i32_u(e)
E=f&3
if E==0{goto t
}
F=f
G=E
o=aj
u:H=1
g=F-H
I=g+D
*_u8(a,uint32(I))=uint8(o)
ak=int64(uint64(o)>>8)
J=G-H
if J!=0{F=g
G=J
o=ak
goto u
}
K=g
p=ak
L=I
v:if 4<=uint32(f){goto w
}
am=p
x:if am==0{goto a
}
c=0
goto b
r:A= *_i32(a,uint32(l0))
if A==0{goto a
}
B= *_i32(a,uint32(A)+4)
if B==0{goto a
}
C=B
goto s
t:K=f
p=aj
L=D+f
goto v
w:N=K
h=L-4
q=p
y:i=base.I32_wrap_i64(q)
O=8
*_i32(a,uint32(h))=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(O)%32))^base.I32_rotr(i,O)
P=4
al=int64(uint64(q)>>32)
Q=N-P
if Q!=0{N=Q
h=h-P
q=al
goto y
}
am=al
goto x
j:ay=int32(*_u8(a,uint32(l1)+16))
if ay&2!=0{goto a
}
goto k
c:return 0
f:if uint32(e)<128{goto a
}
aD=Fn18856(m,l0,1,d+12)
a=m.M
aE=m.ExcPending
if aE!=0{goto c
}
if aD==0{goto z
}
aF= *_i32(a,uint32(l0)+12)
ag=1
*_i32(a,uint32(l0)+12)=aF+ag
aG= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aG+ag
ah= *_i32(a,uint32(d)+12)
if ah==0{goto a
}
aH=b|128
*_u8(a,uint32(ah))=uint8(aH)
goto a
m:aa=b
s=an
ab=b+j
goto o
p:ac=aa
l=ab-4
t=s
A:n=base.I32_wrap_i64(t)
ad=8
*_i32(a,uint32(l))=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(ad)%32))^base.I32_rotr(n,ad)
ae=4
ap=int64(uint64(t)>>32)
af=ac-ae
if af!=0{ac=af
l=l-ae
t=ap
goto A
}
aq=ap
goto q
z:c=0
goto b
}
func Fn19358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,B,e,c,C,h,D,E,F,i,G,H,j,I,J,k int32
var K,L,N,O,P,Q,R,S,T,U,V,W,f,b,X,l int32
var Y,Z,n,aa,o,ab,p,ac,q,ad,ae,af,ag,r,ah,ai int32
var aj,ak,al,am,s,an,ao,t,ap,u,v,w,aq,ar,as,at int32
var x,au,av,aw,ax,y,z,ay,az,A,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,d int32
g=0
B=m.G0
e=B-16
m.G0=e
if l0==g{goto h
}
b=l0
i:X= *_i32(a,uint32(b))
if X==0{goto j
}
k:Z= *_i32(a,uint32(b)+4)
if Z==0{goto l
}
m:o= *_i32(a,uint32(b)+8)
if l1!=0{goto n
}
q=o
o:if q==0{goto b
}
if l4!=0{goto p
}
q:if l5!=0{goto r
}
s:ad= *_i32(a,uint32(b))
ae= *_i32(a,uint32(b)+12)
af=Fn17649(m,ad,ae,l3)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto b
}
r= -33
t:ah= *_i32(a,uint32(b)+4)
ai= *_i32(a,uint32(b))
aj= *_i32(a,uint32(b)+12)
ak=Fn17363(m,ah,ai,aj,l3,e+12)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto u
}
u= *_i32(a,uint32(b)+32)
if u==0{goto d
}
v= *_i32(a,uint32(b)+28)
if v==0{goto d
}
w= *_i32(a,uint32(b))
aq= *_i32(a,uint32(b)+8)
ar= *_i32(a,uint32(b)+12)
as=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,w,w,aq,ar,l3,v)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto e
}
b:if l0==0{goto f
}
d=b
c:m.G0=e+16
return d
h:c=Fn18827(m,40,9132351,36)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c!=0{goto v
}
w:f=0
g:if f==0{d=g
goto c
}
b=f
goto i
a:return 0
v:h=Fn19029(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c)+36)=h
if h==0{goto x
}
*_i32(a,uint32(c)+16)=0
j=Fn17311(m,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(c)+12)=j
if j!=0{goto y
}
L= *_i32(a,uint32(c))
Fn17307(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(c)+4)
Fn17307(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(c)+8)
Fn17307(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(c)+12)
Fn17307(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(c)+36)
Fn19031(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn18829(m,c,9132351,88)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto w
x:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9132351,41,8436624)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i=0
Fn17930(m,3,524303,i,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn18829(m,c,9132351,42)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=0
goto g
y:J= *_i32(a,uint32(l2)+16)
if J&4!=0{goto z
}
A: *_i32(a,uint32(c)+20)= -1
f=c
goto g
z:k= *_i32(a,uint32(c)+12)
K= *_i32(a,uint32(k)+16)
*_i32(a,uint32(k)+16)=K|4
goto A
f:aH= *_i32(a,uint32(b))
Fn17307(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(b)+4)
Fn17307(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(b)+8)
Fn17307(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(b)+12)
Fn17307(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(b)+36)
Fn19031(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn18829(m,b,9132351,88)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=0
goto c
j:l=Fn17308(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b))=l
if l==0{goto b
}
goto k
l:n=Fn17308(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+4)=n
if n==0{goto b
}
goto m
n:Fn17307(m,o)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
p=Fn17311(m,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+8)=p
q=p
goto o
p: *_i32(a,uint32(b)+32)=l4
goto q
r: *_i32(a,uint32(b)+28)=l5
goto s
B:aD= *_i32(a,uint32(b))
aE= *_i32(a,uint32(b)+12)
aF=Fn17649(m,aD,aE,l3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{r=s
goto t
}
goto b
u:am= *_i32(a,uint32(e)+12)
if am==0{goto b
}
s=r+1
if s!=0{goto B
}
Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9132351,283,8780932)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
t=0
Fn17930(m,3,113,t,t)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
e:y= *_i32(a,uint32(b)+28)
if y==0{goto C
}
z= *_i32(a,uint32(b)+4)
ay=Fn17371(m,z,z,y,l3)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto b
}
A= *_i32(a,uint32(b))
aA= *_i32(a,uint32(b)+28)
aB=Fn17371(m,A,A,aA,l3)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if l0!=0{goto D
}
if aB==0{goto f
}
d=b
goto c
d:x= *_i32(a,uint32(b))
au= *_i32(a,uint32(b)+8)
av= *_i32(a,uint32(b)+12)
aw=Fn17298(m,x,x,au,av,l3)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto b
}
goto e
C:d=b
goto c
D:d=b
goto c
}
func Fn19860(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,K,b,c,n,L,N,O,u,v,P,Q,R,S,T,w int32
var x,U,y,V,W,o,X,Y,z,Z,aa,p,q,r,A,ab int32
var s,ac,ad,ae,B,C,af,ag,ah,ai,aj,D,E,ak,F,al int32
var am,G,an,t,ao,ap,j,e,d,aq,ar,H,h,k,as,at int32
var au,i,av,aw,ax,ay,az,I,aA,J,g,f int32
l=0
K=m.G0
b=K-240
m.G0=b
*_i32(a,uint32(b)+4)=l
c= *_i32(a,uint32(l0))
if c==l{goto g
}
N= *_i32(a,uint32(c)+80)
O= *_i32(a,uint32(N))
if base.B2i32(O==1)==0{f=l
goto b
}
u= *_i32(a,uint32(c)+4)
if u!=0{goto h
}
z= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+232)=1
*_i32(a,uint32(b)+48)=l1
*_i32(a,uint32(b)+236)=b+8
Z=Fn19447(m,z,b+232,b+4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
p=z
q=Z
i:if q<0{goto d
}
if p!=0{j=q
e=p
goto j
}
d:r=0
A=Fn19855(m,l0,1,l1,r)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if A<=0{goto k
}
ad= *_i32(a,uint32(c)+80)
ae= *_i32(a,uint32(ad))
if base.B2i32(ae==1)==0{f=r
goto b
}
B= *_i32(a,uint32(c)+4)
if B!=0{goto l
}
an= *_i32(a,uint32(c)+8)
t=an
m: *_i32(a,uint32(b)+232)=1
*_i32(a,uint32(b)+48)=l1
*_i32(a,uint32(b)+236)=b+8
ao=Fn19447(m,t,b+232,b+4)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
j=ao
e=t
j:d=Fn19435(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if d!=0{goto n
}
o:if j<0{g=d
goto c
}
if d==0{g=d
goto c
}
if e==0{goto p
}
ar= *_i32(a,uint32(e))
H=ar
q:if H<=j{g=d
goto c
}
h=j
r:k=0
if e==k{i=k
goto e
}
if h<0{i=k
goto e
}
as= *_i32(a,uint32(e))
if as<=h{i=k
goto e
}
at= *_i32(a,uint32(e)+4)
au= *_i32(a,uint32(at+h<<2))
i=au
e:av= *_i32(a,uint32(i))
if av!=1{goto f
}
aw= *_i32(a,uint32(i)+4)
ax=Fn19824(m,d,aw,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto f
}
Fn19522(m,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f=0
b:m.G0=b+240
return f
g:n=Fn19435(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if n!=0{goto s
}
t:f=n
goto b
a:return 0
s: *_i32(a,uint32(n)+24)=12221
goto t
c:f=g
goto b
h:v= *_i32(a,uint32(l1)+12)
if v!=0{goto u
}
v:Q=Fn19981(m,l1,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<0{goto d
}
S= *_i32(a,uint32(c)+4)
T= *_i32(a,uint32(l1)+12)
w=S
x=T
w: *_i32(a,uint32(b)+20)=x
*_i64(a,uint32(b)+8)=34359738376
*_i32(a,uint32(b)+16)=b+20
U= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+24)=U
y=Fn18760(m,w,b+8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+232)=y
if y==0{goto d
}
W= *_i32(a,uint32(b+232))
o= *_i32(a,uint32(W))
if o==0{goto d
}
*_i32(a,uint32(b)+232)=1
*_i32(a,uint32(b)+48)=l1
*_i32(a,uint32(b)+236)=b+8
X=Fn19447(m,o,b+232,b+4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
p=o
q=X
goto i
u:P= *_i32(a,uint32(l1)+4)
if P==0{w=u
x=v
goto w
}
goto v
k:if A<0{f=r
goto b
}
s=Fn19435(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if s!=0{goto x
}
y:f=s
goto b
x: *_i32(a,uint32(s)+24)=12221
goto y
l:C= *_i32(a,uint32(l1)+12)
if C!=0{goto z
}
A:ag=Fn19981(m,l1,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag<0{goto B
}
ai= *_i32(a,uint32(c)+4)
aj= *_i32(a,uint32(l1)+12)
D=ai
E=aj
C: *_i32(a,uint32(b)+20)=E
*_i64(a,uint32(b)+8)=34359738376
*_i32(a,uint32(b)+16)=b+20
ak= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+24)=ak
F=Fn18760(m,D,b+8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+232)=F
if F!=0{goto D
}
B:g=0
goto c
D:am= *_i32(a,uint32(b+232))
G= *_i32(a,uint32(am))
if G!=0{t=G
goto m
}
g=0
goto c
z:af= *_i32(a,uint32(l1)+4)
if af==0{D=B
E=C
goto C
}
goto A
n: *_i32(a,uint32(d)+24)=12221
goto o
p:H= -1
goto q
E:g=d
goto c
f:I=h+1
if e==0{goto F
}
aA= *_i32(a,uint32(e))
J=aA
G:if I<J{h=I
goto r
}
goto E
F:J= -1
goto G
}
func Fn19862(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,ad,ae,i,af,ag,ah,j,ai,E,h,k,aj,ak,al,b int32
var F,am,an,ao,ap,aq,ar,as,at,au,N,av,O,aw,ax,ay int32
var az,l,P,n,aA,aB,Q,R,G,S,T,o,H,U,I,V int32
var J,W,p int32
var c,q,r,s,t,u,v,w,X,d,Y,e,x,y,z,A int64
var B,C,D,Z,f,aa,ab,ac,K,L int64
g=Fn19446(m,l0,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if g<0{goto a
}
ae= *_i32(a,uint32(l1))
if 2<=uint32(ae-1){goto j
}
if l0==0{goto k
}
ai= *_i32(a,uint32(l0))
E=ai
l:if E<=g{goto a
}
h=g
m:k=0
if l0==k{b=k
goto c
}
if h<0{b=k
goto c
}
aj= *_i32(a,uint32(l0))
if aj<=h{b=k
goto c
}
ak= *_i32(a,uint32(l0)+4)
al= *_i32(a,uint32(ak+h<<2))
b=al
c:F= *_i32(a,uint32(b))
am= *_i32(a,uint32(l1))
if F!=am{goto a
}
switch F-1{case 0:goto n
case 1:goto o
default:O=F
}
p:switch O-1{case 0:goto q
case 1:goto r
default:p=b
}
d:return p
a:p=0
goto d
b:return 0
j:i=0
if l0==i{j=i
goto e
}
if g<0{j=i
goto e
}
af= *_i32(a,uint32(l0))
if af<=g{j=i
goto e
}
ag= *_i32(a,uint32(l0)+4)
ah= *_i32(a,uint32(ag+g<<2))
j=ah
e:return j
k:E= -1
goto l
f:if N!=0{goto a
}
av= *_i32(a,uint32(l1))
O=av
goto p
o:ar= *_i32(a,uint32(b)+4)
as= *_i32(a,uint32(l1)+4)
at=Fn19819(m,ar,as)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
N=at
goto f
n:an= *_i32(a,uint32(b)+4)
ao= *_i32(a,uint32(l1)+4)
ap=Fn19818(m,an,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
N=ap
goto f
g:W=h+1
if E!=W{h=W
goto m
}
goto a
r:l= *_i32(a,uint32(l1)+4)
P= -2
n= *_i32(a,uint32(b)+4)
aA=int32(*_u8(a,uint32(n)+74))
if aA&16!=0{J=P
goto h
}
aB=int32(*_u8(a,uint32(l)+74))
if aB&16!=0{J=P
goto h
}
c= *_i64(a,uint32(n)+104)
q=56
r=65280
s=40
t=16711680
u=24
v=4278190080
w=8
X=c<<(uint(q)%64)|c&r<<(uint(s)%64)|(c&t<<(uint(u)%64)|c&v<<(uint(w)%64))|(int64(uint64(c)>>(uint(w)%64))&v|int64(uint64(c)>>(uint(u)%64))&t|(int64(uint64(c)>>(uint(s)%64))&r|int64(uint64(c)>>(uint(q)%64))))
d= *_i64(a,uint32(l)+104)
Y=d<<(uint(q)%64)|d&r<<(uint(s)%64)|(d&t<<(uint(u)%64)|d&v<<(uint(w)%64))|(int64(uint64(d)>>(uint(w)%64))&v|int64(uint64(d)>>(uint(u)%64))&t|(int64(uint64(d)>>(uint(s)%64))&r|int64(uint64(d)>>(uint(q)%64))))
if X!=Y{K=Y
L=X
goto i
}
Q=112
e= *_i64(a,uint32(n+Q))
x=56
y=65280
z=40
A=16711680
B=24
C=4278190080
D=8
Z=e<<(uint(x)%64)|e&y<<(uint(z)%64)|(e&A<<(uint(B)%64)|e&C<<(uint(D)%64))|(int64(uint64(e)>>(uint(D)%64))&C|int64(uint64(e)>>(uint(B)%64))&A|(int64(uint64(e)>>(uint(z)%64))&y|int64(uint64(e)>>(uint(x)%64))))
f= *_i64(a,uint32(l+Q))
aa=f<<(uint(x)%64)|f&y<<(uint(z)%64)|(f&A<<(uint(B)%64)|f&C<<(uint(D)%64))|(int64(uint64(f)>>(uint(D)%64))&C|int64(uint64(f)>>(uint(B)%64))&A|(int64(uint64(f)>>(uint(z)%64))&y|int64(uint64(f)>>(uint(x)%64))))
if Z!=aa{K=aa
L=Z
goto i
}
R=120
G= *_i32(a,uint32(n+R))
S=16
T= -16711936
o=8
ab=base.I64_extend_i32_u(int32(uint32((G^base.I32_rotr(G,S))&T)>>(uint(o)%32))^base.I32_rotr(G,o))
H= *_i32(a,uint32(l+R))
ac=base.I64_extend_i32_u(int32(uint32((H^base.I32_rotr(H,S))&T)>>(uint(o)%32))^base.I32_rotr(H,o))
if ab==ac{I=0
goto s
}
K=ac
L=ab
i:if uint64(L)<uint64(K){goto t
}
U=1
u:I=U
s:V=0
J=base.B2i32(V<I)-base.B2i32(I<V)
h:if J==0{p=b
goto d
}
goto g
q:aw= *_i32(a,uint32(b)+4)
ax= *_i32(a,uint32(l1)+4)
ay=Fn19822(m,aw,ax)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if ay!=0{goto g
}
p=b
goto d
t:U= -1
goto u
}
func Fn20502(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var do,b,v,w,x,y,S,ah,ai,dp,l,dq,n,c,aj,ak int32
var al,am,an,ao,ap,z,aq,ar,A,as,at,au,av,aw,ax,ay int32
var az,j,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN int32
var aO,aP,aQ,aR,T,U,V,aS,aT,aU,aV,W,B,C,g,h int32
var o,aW,dr,aX,aY,aZ,ds,a0,a1,a2,dt,a3,a4,a5,du,a6 int32
var a7,a8,a9,dv,ba,bb,bc,bd,dw,be,bf,bg,dx,bh,bi,p int32
var d,bj,bk,D,bl,bm,bn,bo,bp,E,bq,br,F,bs,bt,bu int32
var bv,bw,bx,by,bz,k,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ int32
var bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,G,H,X,bU,bV,Y int32
var q,Z,r,e,bW,bX,bY,bZ,b0,b1,b2,b3,I,b4,b5,J int32
var b6,b7,b8,b9,ca,cb,cc,cd,s,ce,cf,cg,ch,ci,cj,ck int32
var cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,dy,dz,aa,cw,cx int32
var cy,ab,cz,K,ac,ad,ae,af,t,f,cA,cB,cC,L,cD,cE int32
var cF,cG,cH,N,cI,cJ,O,cK,cL,cM,cN,cO,cP,cQ,cR,u int32
var cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7 int32
var c8,c9,i,dA,ag,dB,P,da,dC,db,dc,dD,dd,de,df,dg int32
var dE,dh,di,dF,dj,dk,dG,dl,dm,dn,Q,R int32
do=m.G0
b=do-16
m.G0=b
v= *_i32(a,uint32(l6)+4)
w= *_i32(a,uint32(l6))
if l7!=0{goto o
}
if 8<=l2{goto p
}
ab=l0
cz=l1
K=l2
ac=w
ad=v
q:if K==0{dm=ac
dn=ad
goto b
}
ae= *_i32(a,uint32(ab)+4)
*_i32(a,uint32(b)+12)=ae
af= *_i32(a,uint32(ab))
*_i32(a,uint32(b)+8)=af
t=8
f=b+t
cA=0
cB= *_i32(a,uint32(f))
cC= *_i32(a,uint32(f)+4)
L=4
cD=252645135
cE=(cB^int32(uint32(cC)>>(uint(L)%32)))&cD
cF=cE<<(uint(L)%32)^cC
cG=65535
cH=cB^cE
N=16
cI=cF&cG^int32(uint32(cH)>>(uint(N)%32))
cJ=cI^cF
O=2
cK=cI<<(uint(N)%32)^cH
cL=858993459
cM=(int32(uint32(cJ)>>(uint(O)%32))^cK)&cL
cN=cM^cK
cO=cM<<(uint(O)%32)^cJ
cP=16711935
cQ=(int32(uint32(cN)>>(uint(t)%32))^cO)&cP
cR=cQ^cO
u=1
cS=cQ<<(uint(t)%32)^cN
cT=1431655765
cU=(int32(uint32(cR)>>(uint(u)%32))^cS)&cT
*_i32(a,uint32(f))=cU^cS
*_i32(a,uint32(f)+4)=cU<<(uint(u)%32)^cR
Fn20498(m,f,l5,cA)
a=m.M
Fn20498(m,f,l4,u)
a=m.M
Fn20498(m,f,l3,cA)
a=m.M
cV= *_i32(a,uint32(f))
cW= *_i32(a,uint32(f)+4)
cX=(cV^int32(uint32(cW)>>(uint(u)%32)))&cT
cY=cX^cV
cZ=cX<<(uint(u)%32)^cW
c0=(int32(uint32(cY)>>(uint(t)%32))^cZ)&cP
c1=c0^cZ
c2=c0<<(uint(t)%32)^cY
c3=(int32(uint32(c1)>>(uint(O)%32))^c2)&cL
c4=c3<<(uint(O)%32)^c1
c5=c3^c2
c6=c4&cG^int32(uint32(c5)>>(uint(N)%32))
c7=c6^c4
c8=c6<<(uint(N)%32)^c5
c9=(int32(uint32(c7)>>(uint(L)%32))^c8)&cD
*_i32(a,uint32(f))=c9^c8
*_i32(a,uint32(f)+4)=c9<<(uint(L)%32)^c7
i=cz+K
dA= *_i32(a,uint32(b)+12)
ag=dA^ad
dB= *_i32(a,uint32(b)+8)
P=dB^ac
switch K-1{case 0:dl=i
goto c
case 1:dj=i
goto d
case 2:dh=i
goto e
case 3:df=i
goto f
case 4:dd=i
goto g
case 5:db=i
goto h
case 6:goto r
default:Q=af
R=ae
}
a: *_i32(a,uint32(l6)+4)=R
*_i32(a,uint32(l6))=Q
m.G0=b+16
return
b:Q=dm
R=dn
goto a
o:if 8<=l2{goto s
}
aV=l0
W=l1
B=l2
C=w
g=v
t:if B==0{dm=C
dn=g
goto b
}
h=aV+B
o=0
switch B-1{case 0:be=h
bf=o
bg=g
goto i
case 1:ba=h
bb=o
bc=g
goto j
case 2:a6=h
a7=o
a8=g
goto k
case 3:a3=h
a4=g
goto l
case 4:a0=h
a1=o
goto m
case 5:aX=h
aY=o
goto n
case 6:goto u
default:bh=C
bi=g
}
v: *_i32(a,uint32(b)+12)=bi
*_i32(a,uint32(b)+8)=bh
p=8
d=b+p
bj= *_i32(a,uint32(d))
bk= *_i32(a,uint32(d)+4)
D=4
bl=252645135
bm=(bj^int32(uint32(bk)>>(uint(D)%32)))&bl
bn=bm<<(uint(D)%32)^bk
bo=65535
bp=bj^bm
E=16
bq=bn&bo^int32(uint32(bp)>>(uint(E)%32))
br=bq^bn
F=2
bs=bq<<(uint(E)%32)^bp
bt=858993459
bu=(int32(uint32(br)>>(uint(F)%32))^bs)&bt
bv=bu^bs
bw=bu<<(uint(F)%32)^br
bx=16711935
by=(int32(uint32(bv)>>(uint(p)%32))^bw)&bx
bz=by^bw
k=1
bA=by<<(uint(p)%32)^bv
bB=1431655765
bC=(int32(uint32(bz)>>(uint(k)%32))^bA)&bB
*_i32(a,uint32(d))=bC^bA
*_i32(a,uint32(d)+4)=bC<<(uint(k)%32)^bz
Fn20498(m,d,l3,k)
a=m.M
Fn20498(m,d,l4,0)
a=m.M
Fn20498(m,d,l5,k)
a=m.M
bD= *_i32(a,uint32(d))
bE= *_i32(a,uint32(d)+4)
bF=(bD^int32(uint32(bE)>>(uint(k)%32)))&bB
bG=bF^bD
bH=bF<<(uint(k)%32)^bE
bI=(int32(uint32(bG)>>(uint(p)%32))^bH)&bx
bJ=bI^bH
bK=bI<<(uint(p)%32)^bG
bL=(int32(uint32(bJ)>>(uint(F)%32))^bK)&bt
bM=bL<<(uint(F)%32)^bJ
bN=bK^bL
bO=bM&bo^int32(uint32(bN)>>(uint(E)%32))
bP=bO^bM
bQ=bO<<(uint(E)%32)^bN
bR=(int32(uint32(bP)>>(uint(D)%32))^bQ)&bl
*_i32(a,uint32(d))=bR^bQ
*_i32(a,uint32(d)+4)=bR<<(uint(D)%32)^bP
bS= *_i32(a,uint32(b)+12)
*_i32(a,uint32(W)+4)=bS
bT= *_i32(a,uint32(b)+8)
*_i32(a,uint32(W))=bT
Q=bT
R=bS
goto a
s:x=l0
y=l1
S=l2
ah=w
ai=v
w:dp= *_i32(a,uint32(x))
*_i32(a,uint32(b)+8)=dp^ah
l=4
dq= *_i32(a,uint32(x+l))
*_i32(a,uint32(b)+12)=dq^ai
n=8
c=b+n
aj= *_i32(a,uint32(c))
ak= *_i32(a,uint32(c)+4)
al=252645135
am=(aj^int32(uint32(ak)>>(uint(l)%32)))&al
an=am<<(uint(l)%32)^ak
ao=65535
ap=aj^am
z=16
aq=an&ao^int32(uint32(ap)>>(uint(z)%32))
ar=aq^an
A=2
as=aq<<(uint(z)%32)^ap
at=858993459
au=(int32(uint32(ar)>>(uint(A)%32))^as)&at
av=au^as
aw=au<<(uint(A)%32)^ar
ax=16711935
ay=(int32(uint32(av)>>(uint(n)%32))^aw)&ax
az=ay^aw
j=1
aA=ay<<(uint(n)%32)^av
aB=1431655765
aC=(int32(uint32(az)>>(uint(j)%32))^aA)&aB
*_i32(a,uint32(c))=aC^aA
*_i32(a,uint32(c)+4)=aC<<(uint(j)%32)^az
Fn20498(m,c,l3,j)
a=m.M
Fn20498(m,c,l4,0)
a=m.M
Fn20498(m,c,l5,j)
a=m.M
aD= *_i32(a,uint32(c))
aE= *_i32(a,uint32(c)+4)
aF=(aD^int32(uint32(aE)>>(uint(j)%32)))&aB
aG=aF^aD
aH=aF<<(uint(j)%32)^aE
aI=(int32(uint32(aG)>>(uint(n)%32))^aH)&ax
aJ=aI^aH
aK=aI<<(uint(n)%32)^aG
aL=(int32(uint32(aJ)>>(uint(A)%32))^aK)&at
aM=aL<<(uint(A)%32)^aJ
aN=aK^aL
aO=aM&ao^int32(uint32(aN)>>(uint(z)%32))
aP=aO^aM
aQ=aO<<(uint(z)%32)^aN
aR=(int32(uint32(aP)>>(uint(l)%32))^aQ)&al
*_i32(a,uint32(c))=aR^aQ
*_i32(a,uint32(c)+4)=aR<<(uint(l)%32)^aP
T= *_i32(a,uint32(b)+12)
*_i32(a,uint32(y+4))=T
U= *_i32(a,uint32(b)+8)
*_i32(a,uint32(y))=U
V=8
aS=x+V
aT=y+V
aU=S-V
if 15<uint32(S){x=aS
y=aT
S=aU
ah=U
ai=T
goto w
}
aV=aS
W=aT
B=aU
C=U
g=T
goto t
i:dx=int32(*_u8(a,uint32(be-1)))
bh=bf|dx^C
bi=bg
goto v
j:bd=ba-1
dw=int32(*_u8(a,uint32(bd)))
be=bd
bf=dw<<8|bb
bg=bc
goto i
k:a9=a6-1
dv=int32(*_u8(a,uint32(a9)))
ba=a9
bb=dv<<16|a7
bc=a8
goto j
l:a5=a3-1
du=int32(*_u8(a,uint32(a5)))
a6=a5
a7=du<<24
a8=a4
goto k
m:a2=a0-1
dt=int32(*_u8(a,uint32(a2)))
a3=a2
a4=a1|dt^g
goto l
n:aZ=aX-1
ds=int32(*_u8(a,uint32(aZ)))
a0=aZ
a1=ds<<8|aY
goto m
u:aW=h-1
dr=int32(*_u8(a,uint32(aW)))
aX=aW
aY=dr<<16
goto n
p:G=l0
H=l1
X=l2
bU=w
bV=v
x:Y= *_i32(a,uint32(G))
*_i32(a,uint32(b)+8)=Y
q=4
Z= *_i32(a,uint32(G+q))
*_i32(a,uint32(b)+12)=Z
r=8
e=b+r
bW=0
bX= *_i32(a,uint32(e))
bY= *_i32(a,uint32(e)+4)
bZ=252645135
b0=(bX^int32(uint32(bY)>>(uint(q)%32)))&bZ
b1=b0<<(uint(q)%32)^bY
b2=65535
b3=bX^b0
I=16
b4=b1&b2^int32(uint32(b3)>>(uint(I)%32))
b5=b4^b1
J=2
b6=b4<<(uint(I)%32)^b3
b7=858993459
b8=(int32(uint32(b5)>>(uint(J)%32))^b6)&b7
b9=b8^b6
ca=b8<<(uint(J)%32)^b5
cb=16711935
cc=(int32(uint32(b9)>>(uint(r)%32))^ca)&cb
cd=cc^ca
s=1
ce=cc<<(uint(r)%32)^b9
cf=1431655765
cg=(int32(uint32(cd)>>(uint(s)%32))^ce)&cf
*_i32(a,uint32(e))=cg^ce
*_i32(a,uint32(e)+4)=cg<<(uint(s)%32)^cd
Fn20498(m,e,l5,bW)
a=m.M
Fn20498(m,e,l4,s)
a=m.M
Fn20498(m,e,l3,bW)
a=m.M
ch= *_i32(a,uint32(e))
ci= *_i32(a,uint32(e)+4)
cj=(ch^int32(uint32(ci)>>(uint(s)%32)))&cf
ck=cj^ch
cl=cj<<(uint(s)%32)^ci
cm=(int32(uint32(ck)>>(uint(r)%32))^cl)&cb
cn=cm^cl
co=cm<<(uint(r)%32)^ck
cp=(int32(uint32(cn)>>(uint(J)%32))^co)&b7
cq=cp<<(uint(J)%32)^cn
cr=cp^co
cs=cq&b2^int32(uint32(cr)>>(uint(I)%32))
ct=cs^cq
cu=cs<<(uint(I)%32)^cr
cv=(int32(uint32(ct)>>(uint(q)%32))^cu)&bZ
*_i32(a,uint32(e))=cv^cu
*_i32(a,uint32(e)+4)=cv<<(uint(q)%32)^ct
dy= *_i32(a,uint32(b)+12)
*_i32(a,uint32(H+4))=bV^dy
dz= *_i32(a,uint32(b)+8)
*_i32(a,uint32(H))=bU^dz
aa=8
cw=G+aa
cx=H+aa
cy=X-aa
if 15<uint32(X){G=cw
H=cx
X=cy
bU=Y
bV=Z
goto x
}
ab=cw
cz=cx
K=cy
ac=Y
ad=Z
goto q
c: *_u8(a,uint32(dl-1))=uint8(P)
Q=af
R=ae
goto a
d:dk=dj-1
dG=int32(uint32(P)>>8)
*_u8(a,uint32(dk))=uint8(dG)
dl=dk
goto c
e:di=dh-1
dF=int32(uint32(P)>>16)
*_u8(a,uint32(di))=uint8(dF)
dj=di
goto d
f:dg=df-1
dE=int32(uint32(P)>>24)
*_u8(a,uint32(dg))=uint8(dE)
dh=dg
goto e
g:de=dd-1
*_u8(a,uint32(de))=uint8(ag)
df=de
goto f
h:dc=db-1
dD=int32(uint32(ag)>>8)
*_u8(a,uint32(dc))=uint8(dD)
dd=dc
goto g
r:da=i-1
dC=int32(uint32(ag)>>16)
*_u8(a,uint32(da))=uint8(dC)
db=da
goto h
}
func Fn21076(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var u,H,I,J,b,v,K,i,w,L,N,O,d,x,P,y int32
var Q,R,S,T,U,V,j,W,c,l,z,n,X,Y,Z,aa int32
var ab,ac,A,ad,ae,o,af,ag,B,ah,p,ai,aj,ak,al,e int32
var q,C,am,D,f,E,an,ao,g,F,ap,aq,h,ar,k,as int32
var r,at,au,av,s,t,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,G,aF,aG int64
u=0
H=m.G0
I=m.G4
if H-I<65536{goto f
}
J=m.G0
b=J-224
m.G0=b
*_i32(a,uint32(b)+220)=l0
v=0
*_i32(a,uint32(b)+216)=v
*_i32(a,uint32(b)+212)=v
*_i32(a,uint32(b)+28)=2
K=m.G0
i=K-16
m.G0=i
w=Fn18827(m,24,9118740,69)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(i)+12)=w
if w!=0{goto g
}
d=0
h:m.G0=i+16
if d==0{goto i
}
x=b+216
if x!=0{goto j
}
k:y=b+212
Q= *_i32(a,uint32(b)+216)
if y!=0{goto l
}
m:S= *_i32(a,uint32(b)+212)
T=Fn19065(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=408{goto c
}
V= *_i32(a,uint32(b)+216)
j=0
W=m.G0
c=W-16
m.G0=c
*_i32(a,uint32(c)+12)=j
*_i32(a,uint32(c)+8)=j
l=c+12
z=c+8
if l==0{goto b
}
n= *_i32(a,uint32(V)+4)
if n==0{goto n
}
X= *_i32(a,uint32(n))
*_i32(a,uint32(l))=X
if z==0{goto b
}
Y= *_i32(a,uint32(n)+4)
*_i32(a,uint32(z))=Y
b:Z= *_i32(a,uint32(c)+12)
switch Z-6{case 0:goto o
default:p=j
case 10:goto p
}
d:m.G0=c+16
if p==0{goto c
}
*_i32(a,uint32(b)+160)=3296595
q:Fn19995(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e=b+32
q=b+160
C=0
if q==C{D=C
goto r
}
am=Fn37997(m,q)
a=m.M
D=am
r: *_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=D
*_i32(a,uint32(e)+8)=q
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8916780
f=b+8
E=9234060
an=Fn37997(m,E)
a=m.M
*_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=an
*_i32(a,uint32(f)+8)=E
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8916609
ao= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+68)=ao
ax= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+60)=ax
ay= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+52)=ay
g=b+8
F=8705029
ap=Fn37997(m,F)
a=m.M
*_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=ap
*_i32(a,uint32(g)+8)=F
*_i32(a,uint32(g)+4)=4
*_i32(a,uint32(g))=8908572
aq= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+88)=aq
az= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+80)=az
aA= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+72)=aA
h=b+8
*_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=l1
*_i32(a,uint32(h)+8)=l0
*_i32(a,uint32(h)+4)=5
*_i32(a,uint32(h))=9147760
ar= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+108)=ar
aB= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+100)=aB
aC= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+92)=aC
k=b+8
*_i64(a,uint32(k)+12)= -4294967292
*_i32(a,uint32(k)+8)=b+28
*_i32(a,uint32(k)+4)=1
*_i32(a,uint32(k))=8922776
as= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+128)=as
aD= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+120)=aD
aE= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+112)=aE
r=b+8
*_i32(a,uint32(r)+16)=0
G=0
*_i64(a,uint32(r)+8)=G
*_i64(a,uint32(r))=G
at= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+148)=at
aF= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+140)=aF
aG= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+132)=aG
au=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,b+32,l3)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
s=au
t=u
e:Fn19995(m,t)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
m.G0=b+224
return s
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:N=Fn17079(m,i+12,b+220,l1,24363128,l4,l5)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=N
goto h
i:s=1
t=u
goto e
j:P= *_i32(a,uint32(d))
*_i32(a,uint32(x))=P
goto k
s:s=0
t=d
goto e
l:R= *_i32(a,uint32(Q))
*_i32(a,uint32(y))=R
goto m
c:ai= *_i32(a,uint32(b)+212)
aj=Fn19064(m,b+160,50,ai,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if 0<aj{goto q
}
goto s
n: *_i32(a,uint32(l))= -1
goto b
p:A= *_i32(a,uint32(c)+8)
ad= *_i32(a,uint32(A)+8)
*_i32(a,uint32(c)+4)=ad
ae= *_i32(a,uint32(A))
o=Fn17698(m,0,c+4,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if o!=0{goto t
}
B=j
u:Fn17755(m,o)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
p=B
goto d
o:aa= *_i32(a,uint32(c)+8)
ab=Fn19065(m,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
p=base.B2i32(ab==1172)
goto d
t:ag= *_i32(a,uint32(o)+16)
B=base.B2i32(ag==1172)
goto u
}
func Fn21538(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,o,b,j,f,d,c,p,q,r,s,t,u,v,w,x int32
var y,k,z,A,B,C,D,E,F,G,H,I,J,K,L,N int32
var O,P,Q,R,S,T,U,V,e,l,n,W,X,g int32
var h int64
i=0
o=m.G0
b=o-144
m.G0=b
if l0==i{g=i
goto c
}
h=0
*_i64(a,uint32(b)+136)=h
*_i64(a,uint32(b)+128)=h
*_i64(a,uint32(b)+120)=h
*_i64(a,uint32(b)+112)=h
*_i64(a,uint32(b)+104)=h
*_i64(a,uint32(b)+96)=h
*_i64(a,uint32(b)+88)=h
if l1==0{goto d
}
j= *_i32(a,uint32(l1))
if j==0{goto d
}
f=l1
d=j
c=i
e:p=int32(*_u8(a,uint32(d)))
switch p-100{case 0:goto f
default:e=c
case 5:goto g
case 7:goto h
case 9:goto i
case 12:goto j
case 15:goto k
}
b:l=f+20
n= *_i32(a,uint32(l))
if n!=0{f=l
d=n
c=e
goto e
}
d:W=Fn21542(m,l0,b+88)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g=W
c:m.G0=b+144
return g
k:R=Fn37990(m,8498094,d+1)
a=m.M
if R!=0{e=c
goto b
}
S= *_i32(a,uint32(b)+104)
if S!=0{goto l
}
*_i32(a,uint32(b)+104)=f
e=c
goto b
j:L=Fn37990(m,8594314,d+1)
a=m.M
if L!=0{e=c
goto b
}
N= *_i32(a,uint32(b)+92)
if N!=0{goto m
}
*_i32(a,uint32(b)+92)=f
e=c
goto b
i:G=Fn37990(m,8986118,d+1)
a=m.M
if G!=0{e=c
goto b
}
H= *_i32(a,uint32(b)+88)
if H!=0{goto n
}
*_i32(a,uint32(b)+88)=f
e=c
goto b
h:z=int32(*_u8(a,uint32(d)+1))
if z!=101{e=c
goto b
}
A=int32(*_u8(a,uint32(d)+2))
if A!=121{e=c
goto b
}
B=int32(*_u8(a,uint32(d)+3))
if B!=0{e=c
goto b
}
C= *_i32(a,uint32(b)+100)
if C!=0{goto o
}
*_i32(a,uint32(b)+100)=f
e=c
goto b
g:v=Fn37990(m,8706198,d+1)
a=m.M
if v!=0{e=c
goto b
}
if 5<=c{goto p
}
*_i32(a,uint32(b+120+c<<2))=f
k=c+1
*_i32(a,uint32(b)+140)=k
e=k
goto b
f:q=Fn37990(m,8464904,d+1)
a=m.M
if q!=0{e=c
goto b
}
r= *_i32(a,uint32(b)+96)
if r==0{*_i32(a,uint32(b)+96)=f
e=c
goto b
}
Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9111922,60,8673398)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b))=d
Fn17930(m,57,252,9040380,b)
a=m.M
u=m.ExcPending
if u==0{g=0
goto c
}
a:return 0
p:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9111922,71,8673398)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+20)=5
*_i32(a,uint32(b)+16)=d
Fn17930(m,57,126,8590149,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=0
goto c
o:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9111922,105,8673398)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+32)=d
Fn17930(m,57,252,9040380,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=0
goto c
n:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9111922,118,8673398)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+48)=d
Fn17930(m,57,252,9040380,b+48)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g=0
goto c
m:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9111922,129,8673398)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+64)=d
Fn17930(m,57,252,9040380,b- -64)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g=0
goto c
l:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9111922,140,8673398)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+80)=d
Fn17930(m,57,252,9040380,b+80)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g=0
goto c
}
func Fn22075(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,Y,y,K,d,f,e,g,o,p,h,i,q,r,Z,aa int32
var L,ab,N,O,P,ac,C,ad,z,ae,af,ag,s,t,j,k int32
var u,v,l,n,Q,R,w,x,A,D,B,S,ah,T,E,ai int32
var aj,U,ak,V,al,am,F,an,G,ao,ap,aq,ar,as,at,W int32
var au,av,aw,ax,H,ay,I,az,aA,J,aB,aC,aD,aE,X,aF int32
var aG,aH,c int32
b=0
Y=m.G0
y=Y-16
m.G0=y
if l0==b{goto i
}
if l1==0{w=b
x=b
A=b
D=b
goto f
}
K= *_i32(a,uint32(l1))
if K==0{w=b
x=b
A=b
D=b
goto f
}
d=l1
f=b
e=K
g=b
o=b
p=b
h=b
i=b
q=b
r=b
j:Z=int32(*_u8(a,uint32(e)))
switch Z-99{case 0:goto k
default:s=f
t=g
j=o
k=p
u=h
v=i
l=q
n=r
case 6:goto l
case 8:goto m
case 13:goto n
}
c:Q=d+20
R= *_i32(a,uint32(Q))
if R!=0{d=Q
f=s
e=R
g=t
o=j
p=k
h=u
i=v
q=l
r=n
goto j
}
w=j
x=k
A=l
D=n
f:B= *_i32(a,uint32(l0)+4)
if B==0{goto o
}
S= *_i32(a,uint32(l0))
if S==0{goto p
}
ah= *_i32(a,uint32(S)+4)
T=ah
q:if A!=0{goto r
}
s:if x!=0{goto t
}
u:if w!=0{goto v
}
g:c=1
b:m.G0=y+16
return c
i:c=0
goto b
d:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9109143,z,8673740)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(y))=e
Fn17930(m,57,252,9040380,y)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=0
goto b
w:if h==0{s=f
t=g
j=o
k=p
u=d
v=i
l=q
n=d
goto c
}
z=172
goto d
e:s=f
t=g
j=o
k=p
u=h
v=i
l=q
n=r
goto c
n:ad=Fn37990(m,8594314,e+1)
a=m.M
if ad==0{goto w
}
goto e
m:O=int32(*_u8(a,uint32(e)+1))
if O!=101{goto x
}
P=int32(*_u8(a,uint32(e)+2))
if P!=121{goto y
}
ac=int32(*_u8(a,uint32(e)+3))
C=ac
h:if C!=0{goto e
}
if i==0{s=f
t=g
j=o
k=d
u=h
v=d
l=q
n=r
goto c
}
z=161
goto d
l:L=int32(*_u8(a,uint32(e)+1))
if L!=118{goto z
}
ab=int32(*_u8(a,uint32(e)+2))
N=ab
A:if N!=0{goto e
}
if g==0{s=f
t=d
j=d
k=p
u=h
v=i
l=q
n=r
goto c
}
z=150
goto d
k:aa=Fn37990(m,8667469,e+1)
a=m.M
if aa!=0{goto e
}
if f==0{s=d
t=g
j=o
k=p
u=h
v=i
l=d
n=r
goto c
}
z=139
goto d
z:N=118-L
goto A
x:C=101-O
goto h
y:C=121-P
goto h
a:return 0
o:c=0
goto b
p:T=0
goto q
r:E=l0+8
ai=Fn20066(m,E,A,D,T)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{goto B
}
U= *_i32(a,uint32(E))
if U==0{goto C
}
ak= *_i32(a,uint32(U)+16)
V=ak&983047
D:if V!=6{goto E
}
G=0
ao= *_i32(a,uint32(E))
ap=Fn18041(m,B,ao,G,G)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{c=G
goto b
}
goto s
B:c=0
goto b
C:V=0
goto D
E:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9120041,240,8568274)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
F=0
Fn17930(m,57,125,F,F)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c=F
goto b
t:ar= *_i32(a,uint32(x)+4)
if ar!=5{goto F
}
as= *_i32(a,uint32(x)+8)
at= *_i32(a,uint32(x)+12)
W= *_i32(a,uint32(l0)+4)
au=Fn18078(m,W)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if at!=au{goto G
}
I=0
az=Fn18041(m,W,I,as,I)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{c=I
goto b
}
goto u
F:c=0
goto b
G:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9120041,113,8411900)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
H=0
Fn17930(m,57,105,H,H)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c=H
goto b
v:J=0
aB= *_i32(a,uint32(w)+4)
if aB!=5{c=J
goto b
}
aC= *_i32(a,uint32(w)+12)
aD=Fn18045(m,B,9,aC,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD<=0{c=J
goto b
}
X=0
aF= *_i32(a,uint32(w)+8)
aG=Fn18041(m,B,X,X,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{c=J
goto b
}
goto g
goto g
}
func Fn22536(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,af,b,j,k,c,h,f,l,A,ag,g,B,n,ah,ai int32
var C,o,p,i,q,D,r,E,F,G,aj,H,I,s,J,t int32
var K,L,N,O,u,v,P,ak,Q,al,R,S,am,an,ao,ap int32
var aq,T,w,U,x,V,y,z,ar,W,as,at,au,av,X,Y int32
var aw,ax,ay,az,Z,aa,ab,aA,ac,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,e,aL,aM,aN,ad,ae int32
d=0
af=m.G0
b=af-1344
m.G0=b
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+144)
c= *_i32(a,uint32(k)+12)
h= *_i32(a,uint32(k)+32)
f= *_i32(a,uint32(k)+28)
*_i32(a,uint32(b)+76)=d
l= *_i32(a,uint32(j)+152)
A= *_i32(a,uint32(l)+24)
ag= *_i32(a,uint32(l)+20)
g= *_i32(a,uint32(j)+148)
B= *_i32(a,uint32(g)+24)
n= *_i32(a,uint32(g)+32)
ah=Fn18862(m,b+44,b+80,1120)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto d
}
ae=d
e:m.G0=b+1344
return ae
a:return 0
d:if h!=0{goto f
}
g:ab=b+76
if ab==0{goto h
}
aA= *_i32(a,uint32(b+44)+12)
*_i32(a,uint32(ab))=aA
ac=1
i:if ac==0{e=d
goto b
}
aB= *_i32(a,uint32(g)+40)
m.T0[aB].(func(*base.Module,int32,int32))(m,b,l4)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(g)+8)
m.T0[aD].(func(*base.Module,int32,int32))(m,b,4)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(g)+16)
m.T0[aF].(func(*base.Module,int32,int32))(m,b,l4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+76)
aI= *_i32(a,uint32(l)+28)
aJ=m.T0[aI].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l3,b,b+80,aH,l5,32)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
e=aJ
b:aL=Fn18868(m,b+44)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn18832(m,b+80,c*h)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aL!=0{goto j
}
ad=0
k:ae=ad
goto e
f:C= -1
o=l2
p=d
i=0
q=b+1200
D=d
l:if uint32(i)<uint32(f){goto m
}
J=o
t=p
K=i
n:L=K-f
*_i32(a,uint32(q))=int32(uint32(t)>>(uint(L)%32))&int32(int64(C<<(uint(f)%32))^int64(C))
N=D+1
if N!=h{o=J
p=t
i=L
q=q+4
D=N
goto l
}
O=0
u=O
v=O
o:P= *_i32(a,uint32(b+1200+v<<2))
m.T0[B].(func(*base.Module,int32,int32))(m,l4,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Q=P+u
m.T0[n].(func(*base.Module,int32,int32))(m,l4,Q)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
R= *_i32(a,uint32(l1)+8)
if uint32(R)<uint32(c){e=d
goto b
}
*_i32(a,uint32(l1)+8)=R-c
S= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=S+c
am=Fn18855(m,b+44,c,b+72)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{e=d
goto b
}
ao= *_i32(a,uint32(b)+72)
ap=m.T0[ag].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l3,l4,S,c,ao,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{e=d
goto b
}
if f!=0{goto p
}
q:aa=v+1
if aa!=h{u=int32(int64(u)+int64(int32(1)<<(uint(f)%32)))
v=aa
goto o
}
goto g
m:r=o
E=p
F=i
r:G=r+1
aj=int32(*_u8(a,uint32(r)))
H=8
I=aj|E<<(uint(H)%32)
s=F+H
if uint32(s)<uint32(f){r=G
E=I
F=s
goto r
}
J=G
t=I
K=s
goto n
p:T= *_i32(a,uint32(b)+72)
w=Q
U=0
x=P
s:V= *_i32(a,uint32(l1)+8)
if uint32(V)<uint32(c){e=d
goto b
}
*_i32(a,uint32(l1)+8)=V-c
y= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=y+c
z=U+1
m.T0[B].(func(*base.Module,int32,int32))(m,l4,z)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if x&1==0{goto t
}
X=1
Y=int32(uint32(w-X)>>(uint(X)%32))
m.T0[n].(func(*base.Module,int32,int32))(m,l4,Y)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b)+72)
ay=m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l3,l4,y,ax,T,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{Z=Y
goto c
}
e=d
goto b
c:if z!=f{w=Z
U=z
x=int32(uint32(x)>>1)
goto s
}
goto q
t:W=int32(uint32(w)>>1)
m.T0[n].(func(*base.Module,int32,int32))(m,l4,W)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+72)
au=m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l3,l4,at,y,T,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{Z=W
goto c
}
e=d
goto b
h:ac=0
goto i
j:ad=e
goto k
}
func Fn22973(m*base.Module,l0 int32){a:=m.M
var s,t,u,b,v,h,w,x,i,j,k,y,d,l,z,A int32
var B,C,n,o,D,e,E,F,G,H,I,J,K,L,N,O int32
var p,c,P,Q,R,S,T,U,q,V,W,r,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,av,aw,f,g,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH int32
_,_,_,_,_,_,_,_,_,_,_,_=I,K,R,T,V,ab,ah,aj,ar,at,aB,aD
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
b= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+4)=v
h=0
Fn22968(m,l0,h,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(l0)+9))
if x==0{goto b
}
i= *_i32(a,uint32(b)+68)
j=1
*_i32(a,uint32(b)+68)=i-j
if j<i{goto f
}
k= *(*int32)(unsafe.Add(a,_consts[103]))
if b==k{goto g
}
d=k
h:if d==0{goto b
}
l= *_i32(a,uint32(d)+72)
if l!=b{d=l
goto h
}
z= *_i32(a,uint32(b)+72)
*_i32(a,uint32(d)+72)=z
b:A= *_i32(a,uint32(b))
B= *_i32(a,uint32(l0))
Fn23234(m,A,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n= *_i32(a,uint32(b)+56)
if n==0{goto c
}
o= *_i32(a,uint32(b)+52)
if o==0{goto c
}
m.T0[n].(func(*base.Module,int32))(m,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:e= *_i32(a,uint32(b)+52)
if e!=0{goto i
}
j:p= *_i32(a,uint32(b)+84)
if p!=0{goto k
}
l:an= *(*int32)(unsafe.Add(a,_consts[2]))
if an!=0{goto m
}
n:av= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[av].(func(*base.Module,int32))(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f:f= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+28)
if g!=0{goto o
}
p:if f!=0{goto q
}
r:ax= *(*int32)(unsafe.Add(a,_consts[2]))
if ax!=0{goto s
}
t:aF= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[aF].(func(*base.Module,int32))(m,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=m.G0
m.G0=aH+32
return
e:base.Wasm_trap_unreachable()
for{}
a:return
g:y= *_i32(a,uint32(b)+72)
*(*int32)(unsafe.Add(a,_consts[103]))=y
goto b
i:E= *(*int32)(unsafe.Add(a,_consts[2]))
if E!=0{goto u
}
v:N= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[N].(func(*base.Module,int32))(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto j
u:F= *(*int32)(unsafe.Add(a,_consts[4]))
G=m.T0[F].(func(*base.Module,int32)int32)(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=28166848
J= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=J-G
K=28166884
L= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=L-1
goto v
k:c=p-4
*_i32(a,uint32(b)+84)=c
P= *(*int32)(unsafe.Add(a,_consts[104]))
if uint32(c)<uint32(P){goto d
}
Q= *(*int32)(unsafe.Add(a,_consts[105]))
if uint32(Q)<=uint32(c){goto d
}
R=28167304
S= *(*int32)(unsafe.Add(a,_consts[106]))
*_i32(a,uint32(c))=S
*(*int32)(unsafe.Add(a,_consts[106]))=c
T=28166852
U= *(*int32)(unsafe.Add(a,_consts[107]))
q=1
*(*int32)(unsafe.Add(a,_consts[107]))=U-q
V=28167308
W= *(*int32)(unsafe.Add(a,_consts[108]))
r=W+q
*(*int32)(unsafe.Add(a,_consts[108]))=r
X= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[110]))=base.B2i32(r<X)
w: *_i32(a,uint32(b)+84)=0
goto l
d:Y= *(*int32)(unsafe.Add(a,_consts[4]))
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=28166856
ac= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=ac-Z
ad= *(*int32)(unsafe.Add(a,_consts[2]))
if ad!=0{goto x
}
y:al= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[al].(func(*base.Module,int32))(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto w
x:ae= *(*int32)(unsafe.Add(a,_consts[4]))
af=m.T0[ae].(func(*base.Module,int32)int32)(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=28166848
ai= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=ai-af
aj=28166884
ak= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=ak-1
goto y
m:ao= *(*int32)(unsafe.Add(a,_consts[4]))
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=28166848
as= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=as-ap
at=28166884
au= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=au-1
goto n
o: *_i32(a,uint32(g)+24)=f
goto p
q: *_i32(a,uint32(f)+28)=g
goto r
s:ay= *(*int32)(unsafe.Add(a,_consts[4]))
az=m.T0[ay].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=28166848
aC= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=aC-az
aD=28166884
aE= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=aE-1
goto t
}
func Fn22992(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var u,v,w,x,y,z,A,d,b,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,k,l int32
var f,n,X,o,Y,p,Z,aa,ab,ac,ad,q,i,ae,af,ag int32
var ah,ai,e,aj,ak,al,am,an,ao,ap,j,g,aq,h,r,ar int32
var c,as,s,t int64
_,_=N,P
u=m.G0
v=m.G4
if u-v<65536{goto h
}
w=m.G0
m.G0=w-32
if l1==0{goto i
}
if l2<0{goto j
}
c=l2
d=2
k:b= *_i32(a,uint32(l0)+20)
as=int64(*_i32(a,uint32(b)+120))
if as<c{goto l
}
if l3== -1{goto m
}
ag=int32(*_u8(a,uint32(l0)+17))
if ag&144==0{goto n
}
o:Fn22978(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
p: *_i32(a,uint32(l0)+8)=l1
if l3==15567{goto q
}
if l3==0{goto r
}
*_i32(a,uint32(l0)+36)=l3
g=d|4096
c:aq=1
*_u8(a,uint32(l0)+18)=uint8(aq)
*_u32(a,uint32(l0)+12)=uint32(c)
*_u16(a,uint32(l0)+16)=uint16(g)
f:h=0
d:r=h
s:ar=m.G0
m.G0=ar+32
return r
h:base.Wasm_trap_unreachable()
for{}
i:x=int32(*_u8(a,uint32(l0)+17))
if x&144==0{z=1
*_u16(a,uint32(l0)+16)=uint16(z)
goto f
}
Fn22918(m,l0)
a=m.M
y=m.ExcPending
if y==0{goto f
}
a:return 0
j:A=Fn37997(m,l1)
a=m.M
c=base.I64_extend_i32_u(A)
d=514
goto k
l:if 4294967293<uint32(l3-1){goto b
}
if l3==15567{goto t
}
m.T0[l3].(func(*base.Module,int32))(m,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:U=int32(*_u8(a,uint32(l0)+17))
if U&144!=0{goto u
}
W=1
*_u16(a,uint32(l0)+16)=uint16(W)
v:k=18
l= *_i32(a,uint32(l0)+20)
if l==0{h=k
goto d
}
f= *_i32(a,uint32(l)+268)
if f==0{h=k
goto d
}
n=18
*_i32(a,uint32(f)+12)=n
X= *_i32(a,uint32(f)+40)
*_i32(a,uint32(f)+40)=X+1
r=n
goto s
t:B= *_i32(a,uint32(b)+356)
if uint32(B)<=uint32(l1){goto w
}
C= *_i32(a,uint32(b)+348)
if uint32(C)<=uint32(l1){goto x
}
E= *_i32(a,uint32(b)+352)
if!(uint32(l1)<uint32(E)){F= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l1))=F
*_i32(a,uint32(b)+336)=l1
goto b
}
w:G= *_i32(a,uint32(b)+528)
if G!=0{goto y
}
I= *(*int32)(unsafe.Add(a,_consts[2]))
if I!=0{goto z
}
A:R= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[R].(func(*base.Module,int32))(m,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
x:D= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l1))=D
*_i32(a,uint32(b)+344)=l1
goto b
y:Fn22852(m,b,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
z:J= *(*int32)(unsafe.Add(a,_consts[4]))
K=m.T0[J].(func(*base.Module,int32)int32)(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=28166848
O= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=O-K
P=28166884
Q= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=Q-1
goto A
u:Fn22918(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto v
m:s=31
if uint64(c)<=uint64(s){goto B
}
t=c
C:o=base.I32_wrap_i64(t)+1
Y= *_i32(a,uint32(l0)+24)
if o<=Y{goto D
}
ab=Fn22914(m,l0,o,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{h=7
goto d
}
ad= *_i32(a,uint32(l0)+8)
q=ad
E:i=base.I32_wrap_i64(c)
if i!=0{goto F
}
G:ae= *_i32(a,uint32(l0)+8)
af=0
*_u8(a,uint32(ae+i))=uint8(af)
g=d
goto c
B:t=s
goto C
D:p= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+8)=p
Z=int32(*_u16(a,uint32(l0)+16))
aa=Z&45
*_u16(a,uint32(l0)+16)=uint16(aa)
q=p
goto E
F:base.MemoryCopy(m,q,l1,i)
goto G
n:ah= *_i32(a,uint32(l0)+24)
if ah==0{goto p
}
goto o
q: *_i32(a,uint32(l0)+32)=l1
e= *_i32(a,uint32(l0)+20)
if e==0{goto e
}
aj= *_i32(a,uint32(e)+360)
if uint32(aj)<=uint32(l1){goto e
}
ak= *_i32(a,uint32(e)+348)
if uint32(ak)<=uint32(l1){j=128
goto g
}
al= *_i32(a,uint32(e)+352)
if uint32(l1)<uint32(al){goto e
}
am=int32(*_u16(a,uint32(e)+310))
j=am
g: *_i32(a,uint32(l0)+36)=0
*_i32(a,uint32(l0)+24)=j
g=d
goto c
e:an= *(*int32)(unsafe.Add(a,_consts[4]))
ao=m.T0[an].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
j=ao
goto g
r: *_i32(a,uint32(l0)+36)=0
g=d|8192
goto c
}
func Fn23168(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,k,l,n,o,p,q,r,e,b,s,t,u,v,w,x int32
var y,z,c,A,B,C,D,h,W,X,Y,Z,E,aa,i,ab int32
var ac int32
var F,G,H,I,J,K,L,N,ad,f,g,O,P,Q,R,S int64
var T,U,V,ae,d,af int64
j=int32(*_i8(a,uint32(l1)))
F=base.I64_extend_i32_u(j)&255
if 0<=j{b=l1
g=F
}else{k=int32(*_i8(a,uint32(l1)+1))
G=base.I64_extend_i32_u(k&127)|F<<7&16256
if 0<=k{f=G
e=l1+1
}else{l=int32(*_i8(a,uint32(l1)+2))
H=base.I64_extend_i32_u(l&127)|G<<7
if 0<=l{f=H
e=l1+2
}else{n=int32(*_i8(a,uint32(l1)+3))
I=base.I64_extend_i32_u(n&127)|H<<7
if 0<=n{f=I
e=l1+3
}else{o=int32(*_i8(a,uint32(l1)+4))
J=base.I64_extend_i32_u(o&127)|I<<7
if 0<=o{f=J
e=l1+4
}else{p=int32(*_i8(a,uint32(l1)+5))
K=base.I64_extend_i32_u(p&127)|J<<7
if 0<=p{f=K
e=l1+5
}else{q=int32(*_i8(a,uint32(l1)+6))
L=base.I64_extend_i32_u(q&127)|K<<7
if 0<=q{f=L
e=l1+6
}else{r=int32(*_i8(a,uint32(l1)+7))
N=base.I64_extend_i32_u(r&127)|L<<7
if 0<=r{f=N
e=l1+7
}else{ad=int64(*_u8(a,uint32(l1)+8))
f=ad&127|N<<7
e=l1+8
}
}
}
}
}
}
}
b=e
g=f&4294967295
}
s=int32(*_i8(a,uint32(b)+1))
O=base.I64_extend_i32_u(s)&255
if 0<=s{d=O
c=b+1
}else{t=int32(*_i8(a,uint32(b)+2))
P=base.I64_extend_i32_u(t)&255^O<<7
if t<0{u=int32(*_i8(a,uint32(b)+3))
Q=base.I64_extend_i32_u(u)&255^P<<7
if u<0{v=int32(*_i8(a,uint32(b)+4))
R=base.I64_extend_i32_u(v)&255^Q<<7^270548992
if 0<=v{d=R
c=b+4
}else{w=int32(*_i8(a,uint32(b)+5))
S=base.I64_extend_i32_u(w)&255^R<<7^16384
if 0<=w{d=S
c=b+5
}else{x=int32(*_i8(a,uint32(b)+6))
T=base.I64_extend_i32_u(x)&255^S<<7^16384
if 0<=x{d=T
c=b+6
}else{y=int32(*_i8(a,uint32(b)+7))
U=base.I64_extend_i32_u(y)&255^T<<7^16384
if 0<=y{d=U
c=b+7
}else{z=int32(*_i8(a,uint32(b)+8))
V=base.I64_extend_i32_u(z)&255^U<<7^16384
if 0<=z{d=V
c=b+8
}else{ae=int64(*_u8(a,uint32(b)+9))
d=ae|V<<8^32768
c=b+9
}
}
}
}
}
}else{d=Q^2113536
c=b+3
}
}else{d=P&16383
c=b+2
}
}
*_i64(a,uint32(l2))=d
A=base.I32_wrap_i64(g)
*_i32(a,uint32(l2)+12)=A
B=c+1
*_i32(a,uint32(l2)+8)=B
af=int64(*_u16(a,uint32(l0)+14))
if uint64(g)<=uint64(af){*_u16(a,uint32(l2)+16)=uint16(g)
C=B-l1+A
if C&65532!=0{D=C
}else{D=4
}
*_u16(a,uint32(l2)+18)=uint16(D)
return
}
h=int32(*_u16(a,uint32(l0)+16))
W= *_i32(a,uint32(l2)+12)
X= *_i32(a,uint32(l0)+52)
Y= *_i32(a,uint32(X)+40)
Z=base.I32_rem_u_s(W-h,Y-4)
E=h+Z
aa=int32(*_u16(a,uint32(l0)+14))
if aa<E{i=h
}else{i=E
}
*_u16(a,uint32(l2)+16)=uint16(i)
ab= *_i32(a,uint32(l2)+8)
ac=ab+i-l1+4
*_u16(a,uint32(l2)+18)=uint16(ac)
return
}
func Fn23498(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var A,k,B,C,l,D,f,b,E,F,G,H,n,g,o,p int32
var e,c,q,r,I,J,K,s,L,N,O,h,t,u,v,i int32
var w,x,P,Q,R,d,y,z,j,S,T int32
_=B
A=l3
k=0
B=Fn23478(m,l0,151,l1,k,k,l2,-7)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
l= *_i32(a,uint32(l0)+108)
if 0<l{goto c
}
d:f= *_i32(a,uint32(l0))
b= *_i32(a,uint32(f)+20)
if 0<b{goto e
}
f:y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(y)+120)
if z!=0{goto g
}
j=y
h:S=int32(*_u16(a,uint32(j)+27))
T=S|2
*_u16(a,uint32(j)+27)=uint16(T)
return
b:return
c:D= *_i32(a,uint32(l0)+104)
*_u16(a,uint32(D+l*20-18))=uint16(A)
goto d
e:E= *_i32(a,uint32(f)+16)
F= *_i32(a,uint32(E)+4)
G=int32(*_u8(a,uint32(F)+9))
if G!=0{goto i
}
j:n= *_i32(a,uint32(l0)+156)
if b==1{goto k
}
g=n|3
o=2
if b==o{d=g
goto a
}
p= *_i32(a,uint32(f)+16)
if b!=3{goto l
}
v=g
i=o
m:w=int32(1)<<(uint(i)%32)
x=int32(int64(v)|int64(w))
P= *_i32(a,uint32(p+i<<4)+4)
Q=int32(*_u8(a,uint32(P)+9))
if Q==0{d=x
goto a
}
R= *_i32(a,uint32(l0)+160)
*_i32(a,uint32(l0)+160)=int32(int64(R)|int64(w))
d=x
a: *_i32(a,uint32(l0)+156)=d
goto f
i:H= *_i32(a,uint32(l0)+160)
*_i32(a,uint32(l0)+160)=H|1
goto j
k:d=n|1
goto a
l:e=p+52
c=2
q=g
n:r=int32(1)<<(uint(c)%32)
I= *_i32(a,uint32(e-16))
J=int32(*_u8(a,uint32(I)+9))
if J!=0{goto o
}
p:s=int32(2)<<(uint(c)%32)
L= *_i32(a,uint32(e))
N=int32(*_u8(a,uint32(L)+9))
if N!=0{goto q
}
r:h=int32(int64(s)|int64(int32(int64(r)|int64(q))))
t=2
u=c+t
if c-t!=b&2147483646-4{e=e+32
c=u
q=h
goto n
}
if b&1==0{d=h
goto a
}
v=h
i=u
goto m
o:K= *_i32(a,uint32(l0)+160)
*_i32(a,uint32(l0)+160)=int32(int64(K)|int64(r))
goto p
q:O= *_i32(a,uint32(l0)+160)
*_i32(a,uint32(l0)+160)=int32(int64(O)|int64(s))
goto r
g:j=z
goto h
}
func Fn23793(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,g,w,x,N,O,P,Q,b,k,l,n,o,p,q,r int32
var e,f,R,c,d,S,T,y,z,A,U,s,t,B,h,u int32
var C,D,E,V,F,i,G,W,X,H,I,Y,Z,J,K,j int32
var aa,ab,ac int32
var L int64
v=0
g= *_i32(a,uint32(l2))
if g==v{goto c
}
w=int32(*_u16(a,uint32(g)+16))
x=514
if w&x!=x{goto d
}
N=int32(*_u8(a,uint32(g)+18))
if N!=1{goto d
}
O= *_i32(a,uint32(g)+8)
b=O
g:if b==0{goto c
}
if b!=0{goto h
}
i:K=0
j:L=base.I64_extend_i32_u(K)
j= *_i32(a,uint32(l0))
aa=int32(*_u8(a,uint32(j)+17))
if aa&144!=0{goto k
}
ac=4
*_u16(a,uint32(j)+16)=uint16(ac)
*_i64(a,uint32(j))=L
c:return
d:if w&1!=0{goto c
}
P=Fn22866(m,g,1)
a=m.M
Q=m.ExcPending
if Q==0{b=P
goto g
}
l:return
h:k=int32(*_u8(a,uint32(b)))
if k==0{goto m
}
if k&223!=83{goto n
}
l=int32(*_u8(a,uint32(b)+1))
if l==0{goto o
}
if l&223!=81{goto p
}
n=int32(*_u8(a,uint32(b)+2))
if n==0{goto q
}
if n&223!=76{goto r
}
o=int32(*_u8(a,uint32(b)+3))
if o==0{goto s
}
if o&223!=73{goto t
}
p=int32(*_u8(a,uint32(b)+4))
if p==0{goto u
}
if p&223!=84{goto v
}
q=int32(*_u8(a,uint32(b)+5))
if q==0{goto w
}
if q&223!=69{goto x
}
r=int32(*_u8(a,uint32(b)+6))
if r==0{goto y
}
if r==95{z=7
goto z
}
e=r+24560192
f=9155571
b:R=int32(*_u8(a,uint32(e)))
c=f
d=R
a:S=int32(*_u8(a,uint32(c)))
T=int32(*_u8(a,uint32(S)+uint32(_consts[112])))
if d==T{goto A
}
y=0
B:z=y
z:A=z+b
U=Fn37997(m,A)
a=m.M
s=U&1073741823
t=v
C:B= *_i32(a,uint32(t<<2)+uint32(_consts[113]))
if s==0{goto e
}
h=B
u=A
C=s+1
D:D=int32(*_u8(a,uint32(u)))
if D!=0{goto E
}
W=int32(*_u8(a,uint32(h)))
X=int32(*_u8(a,uint32(W)+uint32(_consts[112])))
H=0
I=X
F:if H!=I{goto f
}
e:Y=int32(*_u8(a,uint32(s+B)))
Z=int32(*_u8(a,uint32(Y)+uint32(_consts[114])))
if Z&70!=0{goto f
}
K=1
goto j
m:c=9155565
d=0
goto a
n:e=k+24560192
f=9155565
goto b
o:c=9155566
d=0
goto a
p:e=l+24560192
f=9155566
goto b
q:c=9155567
d=0
goto a
r:e=n+24560192
f=9155567
goto b
s:c=9155568
d=0
goto a
t:e=o+24560192
f=9155568
goto b
u:c=9155569
d=0
goto a
v:e=p+24560192
f=9155569
goto b
w:c=9155570
d=0
goto a
x:e=q+24560192
f=9155570
goto b
y:c=9155571
d=0
goto a
A:y=7
goto B
f:J=t+1
if J!=44{t=J
goto C
}
goto i
E:E=int32(*_u8(a,uint32(D)+uint32(_consts[112])))
V=int32(*_u8(a,uint32(h)))
F=int32(*_u8(a,uint32(V)+uint32(_consts[112])))
if E!=F{H=E
I=F
goto F
}
i=1
G=C-i
if uint32(i)<uint32(G){h=h+i
u=u+i
C=G
goto D
}
goto e
k:Fn22916(m,j,L)
a=m.M
ab=m.ExcPending
if ab!=0{goto l
}
return
}
func Fn24007(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,d,g,H,I,J,j,s,t,u,v,K,w,L,e,b int32
var k,N,x,O,l,P,Q,R,S,T,n,y,U,V,W,X int32
var Y,Z,h,aa,ab,ac,z,ad,ae,af,ag,A,ah,ai,c,o int32
var aj,B,ak,p,al,am,an,q,ao,C,ap,aq,ar,as,at,au int32
var av,aw,D,ax,ay,az,aA,aB,f int32
var aC,E,aD,aE,aF,i,aG,F,aH,aI,aJ,r int64
_=S
G=m.G0
d=G-32
m.G0=d
g=l0+48
H= *_i32(a,uint32(l0)+48)
if H==0{goto h
}
i:w=0
L=int32(*_u8(a,uint32(l0)+60))
if L&2==w{f=w
goto b
}
e= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+48)
if b==0{goto c
}
k= *_i32(a,uint32(b))
aC= *_i64(a,uint32(b)+136)
if 0<aC{goto j
}
k:x=Fn22911(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
l=0
*_i32(a,uint32(b)+36)=l
P=1
*_u8(a,uint32(b)+151)=uint8(P)
E=0
*_i64(a,uint32(b)+40)=E
Q=65282
*_u16(a,uint32(b)+148)=uint16(Q)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=E
*_i32(a,uint32(b)+48)=l
if x==l{goto l
}
m:S=Fn22912(m,k,x)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c:n= *_i32(a,uint32(l0)+48)
y= *_i32(a,uint32(l0)+56)
if y!=0{goto n
}
U= *_i32(a,uint32(l0)+24)
if 5<=U{goto o
}
W= *_i32(a,uint32(l0)+52)
X= *_i32(a,uint32(W)+8)
aF= *_i64(a,uint32(X)+24)
i=aF
d:Y=Fn23021(m,n,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto e
}
h= *_i32(a,uint32(n)+100)
aa=int32(*_u8(a,uint32(h)+17))
if aa&144!=0{goto p
}
ac=4
*_u16(a,uint32(h)+16)=uint16(ac)
*_i64(a,uint32(h))=i
e:z= *_i32(a,uint32(e)+12)
ad= *_i32(a,uint32(z)+108)
*_i32(a,uint32(z)+108)=ad+1
ae= *_i32(a,uint32(g))
af=Fn22901(m,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
A= *_i32(a,uint32(e)+12)
ah= *_i32(a,uint32(A)+108)
*_i32(a,uint32(A)+108)=ah-1
if af==100{goto q
}
c= *_i32(a,uint32(g))
if c==0{goto f
}
o= *_i32(a,uint32(c))
aG= *_i64(a,uint32(c)+136)
if 0<aG{goto r
}
s:B=Fn22911(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
p=0
*_i32(a,uint32(c)+36)=p
al=1
*_u8(a,uint32(c)+151)=uint8(al)
F=0
*_i64(a,uint32(c)+40)=F
am=65282
*_u16(a,uint32(c)+148)=uint16(am)
*_i64(a,uint32(c)+28)= -4294967295
*_i64(a,uint32(c)+64)=F
*_i32(a,uint32(c)+48)=p
if B==p{goto t
}
u:q=Fn22912(m,o,B)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if q!=0{goto v
}
f:C= *_i32(a,uint32(l0)+56)
if C!=0{goto w
}
ap= *_i32(a,uint32(l0)+24)
if 5<=ap{goto x
}
as= *_i32(a,uint32(l0)+52)
at= *_i32(a,uint32(as)+8)
aJ= *_i64(a,uint32(at)+24)
r=aJ
g:au= *_i32(a,uint32(e)+12)
av= *_i32(a,uint32(au)+48)
*_i32(a,uint32(d)+8)=av
*_i64(a,uint32(d))=r
Fn23998(m,e,8618291,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f=267
b:m.G0=d+32
return f
h:I= *_i32(a,uint32(l0)+24)
if I==5{goto y
}
j=2
z:s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(s)+20)
if l1!=0{goto A
}
u=0
B:v=Fn23999(m,t,j,g,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if v!=0{f=v
goto b
}
*_i32(a,uint32(t+j<<2)+32)=0
goto i
y:J= *_i32(a,uint32(l0)+28)
j=base.B2i32(J!=0)
goto z
A:u=s+8
goto B
a:return 0
j:Fn22910(m,k,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto k
l:R=int32(*_u8(a,uint32(k)+87))
if R==0{goto c
}
goto m
n:aD= *_i64(a,uint32(y)+8)
i=aD
goto d
o:aE=Fn22902(m,n,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i=aE
goto d
p:Fn22916(m,h,i)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto e
q:ai= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=ai& -3
f=0
goto b
v:D= *_i32(a,uint32(e)+12)
ax= *_i32(a,uint32(D)+160)
if ax==0{f=q
goto b
}
ay= *_i32(a,uint32(D))
az=Fn22924(m,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(d)+16)=az
Fn23998(m,e,8635152,d+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
f=q
goto b
r:Fn22910(m,o,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto s
t:an=int32(*_u8(a,uint32(o)+87))
if an==0{goto f
}
goto u
w:aH= *_i64(a,uint32(C)+8)
r=aH
goto g
x:aq= *_i32(a,uint32(g))
aI=Fn22902(m,aq,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
r=aI
goto g
}
func Fn24017(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,as,b,L,N,at,i,e,j,h,k,au,p,d,y,q int32
var r,av,O,P,s,aw,z,A,Q,B,C,R,ax,S,T,t int32
var u,l,D,v,U,V,c,W,E,X,w,Y,Z,F,aa,ab int32
var ac,n,G,ay,ad,x,az,aA,ae,aB,aC,aD,aE,H,af,ag int32
var aF,f,g int32
var ah,ai,aj,ak,aG,aH,aI,aJ,I,aK,aL,aM,aN,J,al,am int64
var an,ao,aO,ap,aP,aq,K,ar,aQ int64
_,_,_=au,av,aw
o=0
as=m.G0
b=as-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
L= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+8)=L
if l2<=o{f=L
g=o
goto a
}
N= *_i32(a,uint32(b)+8)
at= *_i32(a,uint32(l0)+44)
if at!=0{f=N
g=o
goto a
}
i=l3
e=N
j=o
f:h=0
k= *_i32(a,uint32(e)+28)
au=base.B2i32(k<=h)
if k<=h{B=h
C=h
goto b
}
p=e+36
d=h
y=h
q=0
g:r= *_i32(a,uint32(p-4))
if r!=0{goto h
}
s= *_i32(a,uint32(p))
aw=base.B2i32(d<s)
if d<s{goto i
}
z=d
j:if d<s{goto k
}
A=y
l:Q=q+1
if k!=Q{p=p+12
d=z
y=A
q=Q
goto g
}
B=z
C=A
b:if B<i{goto m
}
x=C
n:Fn24019(m,l0,b+8,x,b+12)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
aA= *_i32(a,uint32(l0)+44)
if aA!=0{goto d
}
ae= *_i32(a,uint32(b)+8)
aB= *_i32(a,uint32(ae+x*12)+32)
if aB!=0{goto d
}
Fn24132(m,l0,x+1,ae)
a=m.M
aC=m.ExcPending
if aC!=0{goto c
}
d:aD= *_i32(a,uint32(b)+12)
if aD<=0{goto o
}
H=1
if i==H{goto p
}
af=i
q:ag= *_i32(a,uint32(b)+8)
aF= *_i32(a,uint32(l0)+44)
if aF==0{i=af
e=ag
j=H
goto f
}
f=ag
g=H
a: *_i32(a,uint32(l1))=f
m.G0=b+16
return g
h:av=base.B2i32(d<r)
if d<r{goto r
}
O=d
s:if d<r{goto t
}
P=y
u:B=O
C=P
goto b
r:O=i
goto s
t:P=q
goto u
i:z=s
goto j
k:A=q
goto l
m:R= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(R)+40)
if ax==0{f=e
g=j
goto a
}
if k<=h{f=e
g=j
goto a
}
S= *_i32(a,uint32(R)+152)
if S<=0{f=e
g=j
goto a
}
T=0
t= -1
u=T
l=T
v:D=e+32+u*12
v= *_i32(a,uint32(D)+4)
if v<=0{n=t
G=l
goto e
}
U=v&3
V= *_i32(a,uint32(D)+8)
if uint32(v)<4{goto w
}
ai=0
c=V
W=0
aj=ai
ak=ai
x:aG= *_i64(a,uint32(c+208))
aH= *_i64(a,uint32(c+152))
aI= *_i64(a,uint32(c+96))
aJ= *_i64(a,uint32(c+40))
I=aG+(aH+(aI+(aJ+ak)))
aK= *_i64(a,uint32(c+216))
aL= *_i64(a,uint32(c+160))
aM= *_i64(a,uint32(c+104))
aN= *_i64(a,uint32(c+48))
J=aK+(aL+(aM+(aN+aj)))
E=W+4
if v&2147483644!=E{c=c+224
W=E
aj=J
ak=I
goto x
}
if U==0{K=J
ar=I
goto y
}
X=E
al=J
am=I
z:w=V+X*56+40
Y=U
an=al
ao=am
A:aO= *_i64(a,uint32(w))
ap=aO+ao
aP= *_i64(a,uint32(w+8))
aq=aP+an
Z=Y-1
if Z!=0{w=w+56
Y=Z
an=aq
ao=ap
goto A
}
K=aq
ar=ap
y:if K<=0{n=t
G=l
goto e
}
aQ=base.I64_div_s(ar*100,K)
F=base.I32_wrap_i64(aQ)
aa=base.B2i32(S<=F)&base.B2i32(l<F)
if aa!=0{goto B
}
ab=t
C:if aa!=0{goto D
}
ac=l
E:n=ab
G=ac
e:ay= *_i32(a,uint32(D))
if ay==0{goto F
}
G:if n<0{f=e
g=j
goto a
}
x=n
goto n
w:ah=0
X=0
al=ah
am=ah
goto z
B:ab=u
goto C
D:ac=F
goto E
F:ad=u+1
if ad!=k{t=n
u=ad
l=G
goto v
}
goto G
c:return 0
o:aE= *_i32(a,uint32(b)+8)
f=aE
g=1
goto a
p:af=2
goto q
}
func Fn24130(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,s,t,u,v,w,j,b,x,y,z,A,B,C,D,E int32
var F,G,k,c,H,I,J,K,L,N,O,P,Q,R,l,d int32
var S,T,U,V,W,X,Y,Z,aa,ab,n,e,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,o,am,f,p,an,g,h,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,q,ay,i,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI int32
_,_,_,_,_,_,_,_,_,_,_,_=B,D,L,O,W,Y,ag,ai,as,au,aD,aF
r= *_i32(a,uint32(l0)+44)
if r!=0{goto b
}
s= *_i32(a,uint32(l1)+16)
if 5<=s{goto c
}
d:u= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l2))=u-1
v= *_i32(a,uint32(l1)+4)
if v<2{goto b
}
Fn24133(m,l0,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:j=l1+36
b= *_i32(a,uint32(l1)+36)
if b!=0{goto e
}
f: *_i32(a,uint32(j)+8)=0
*_i64(a,uint32(j))=0
k=l1+12
c= *_i32(a,uint32(l1)+12)
if c!=0{goto g
}
h: *_i32(a,uint32(k)+8)=0
*_i64(a,uint32(k))=0
l=l1+24
d= *_i32(a,uint32(l1)+24)
if d!=0{goto i
}
j: *_i32(a,uint32(l)+8)=0
*_i64(a,uint32(l))=0
n=l1+76
e= *_i32(a,uint32(l1)+76)
if e!=0{goto k
}
l:o=0
*_i32(a,uint32(n)+8)=o
*_i64(a,uint32(n))=0
am= *_i32(a,uint32(l1)+68)
if o<am{goto m
}
n:i= *_i32(a,uint32(l1)+72)
if i!=0{goto o
}
p:return
c:Fn24129(m,l0,l1)
a=m.M
t=m.ExcPending
if t==0{goto d
}
a:return
e:x= *(*int32)(unsafe.Add(a,_consts[2]))
if x!=0{goto q
}
r:F= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[F].(func(*base.Module,int32))(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto f
q:y= *(*int32)(unsafe.Add(a,_consts[4]))
z=m.T0[y].(func(*base.Module,int32)int32)(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=28166848
C= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=C-z
D=28166884
E= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=E-1
goto r
g:H= *(*int32)(unsafe.Add(a,_consts[2]))
if H!=0{goto s
}
t:Q= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[Q].(func(*base.Module,int32))(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto h
s:I= *(*int32)(unsafe.Add(a,_consts[4]))
J=m.T0[I].(func(*base.Module,int32)int32)(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=28166848
N= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=N-J
O=28166884
P= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=P-1
goto t
i:S= *(*int32)(unsafe.Add(a,_consts[2]))
if S!=0{goto u
}
v:aa= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[aa].(func(*base.Module,int32))(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto j
u:T= *(*int32)(unsafe.Add(a,_consts[4]))
U=m.T0[T].(func(*base.Module,int32)int32)(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=28166848
X= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=X-U
Y=28166884
Z= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=Z-1
goto v
k:ac= *(*int32)(unsafe.Add(a,_consts[2]))
if ac!=0{goto w
}
x:ak= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[ak].(func(*base.Module,int32))(m,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto l
w:ad= *(*int32)(unsafe.Add(a,_consts[4]))
ae=m.T0[ad].(func(*base.Module,int32)int32)(m,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=28166848
ah= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=ah-ae
ai=28166884
aj= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=aj-1
goto x
m:f=16
p=0
y:an= *_i32(a,uint32(l1)+72)
g=an+f
h= *_i32(a,uint32(g))
if h!=0{goto z
}
A: *_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=0
q=p+1
ay= *_i32(a,uint32(l1)+68)
if q<ay{f=f+32
p=q
goto y
}
goto n
z:ao= *(*int32)(unsafe.Add(a,_consts[2]))
if ao!=0{goto B
}
C:aw= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[aw].(func(*base.Module,int32))(m,h)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto A
B:ap= *(*int32)(unsafe.Add(a,_consts[4]))
aq=m.T0[ap].(func(*base.Module,int32)int32)(m,h)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=28166848
at= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=at-aq
au=28166884
av= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=av-1
goto C
o:az= *(*int32)(unsafe.Add(a,_consts[2]))
if az!=0{goto D
}
E:aH= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[aH].(func(*base.Module,int32))(m,i)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto p
D:aA= *(*int32)(unsafe.Add(a,_consts[4]))
aB=m.T0[aA].(func(*base.Module,int32)int32)(m,i)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=28166848
aE= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=aE-aB
aF=28166884
aG= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=aG-1
goto E
}
func Fn24774(m*base.Module,l0 int32)int32{a:=m.M
var l,h,b,aE,S,T,aF,U,c,d,aG,n,aH,aI,aJ,o int32
var aK,aL,aM,aN,V,aO,aP,aQ,aR,aS,aT,W,t,X,Y,aU int32
var aV,Z,k,aW,aa,aX,aY,aZ,a0,a1,a2,a3,a4,ab,a5,a6 int32
var a7,a8,a9,ba,ac,bb,bc,bd,ad,be,bf,bg,ae,bh,bi,bj int32
var bk,bl,e int32
var bm,bn,af,bo,bp,bq,ag,br,u,v,bs,bt,w,ah,ai,bu int64
var x,aj,y,p,z,ak,al,A,B,am,bv,C,bw,an,bx,q int64
var ao,by,i,ap,bz,bA,bB,aq,bC,D,E,bD,bE,F,ar,as int64
var bF,G,at,H,r,I,au,av,J,K,aw,bG,L,bH,ax,bI int64
var s,ay,bJ,j,N,bK,O,bL,bM,az,bN,aA,bO,f,P,bP int64
var bQ,aB,bR,aC,bS,g,aD,Q,R int64
l=m.G0
h=l+ -64
m.G0=h
b=l0+1256
bm= *_i64(a,uint32(b)+16)
if bm<=0{goto p
}
S=1
q:if S&1==0{goto r
}
s:c=l0+1152
d=l0+1096
Fn25425(m,d)
a=m.M
af=0
aG=int32(*_u8(a,uint32(c)+72))
if aG&1!=0{i=af
goto e
}
bo= *_i64(a,uint32(c)+16)
if bo==0{i=af
goto e
}
n=l0+1208
bp= *_i64(a,uint32(c)+56)
bq= *_i64(a,uint32(d))
if bp==bq{goto t
}
u:ag=Fn25427(m,d,n)
a=m.M
if ag<0{goto i
}
br= *_i64(a,uint32(c)+48)
u=br+ag
v= *_i64(a,uint32(c)+32)
if u<v{goto i
}
bs= *_i64(a,uint32(d)+8)
*_i64(a,uint32(n)+8)=bs
bt= *_i64(a,uint32(d))
*_i64(a,uint32(n))=bt
w=base.I64_div_s(u,v)
*_i64(a,uint32(c)+48)=u-w*v
ah=9223372036854775807
ai= *_i64(a,uint32(c)+16)
bu=base.I64_div_s(ah,w)
if bu<ai{goto v
}
x=ai*w
w:aj= *_i64(a,uint32(c)+40)
y=x+aj
if base.B2i32(aj<0)^base.B2i32(y<x)!=0{goto x
}
p=y
y:z= *_i64(a,uint32(c)+24)
if p<z{goto z
}
ak=z
A:if z==0{goto B
}
al=ak
C: *_i64(a,uint32(c)+40)=al
i:A=0
B= *_i64(a,uint32(c)+40)
if A<B{i=A
goto e
}
am= *_i64(a,uint32(c)+32)
bv= *_i64(a,uint32(c)+48)
C=am-bv
if 0<=B{q=C
goto n
}
bw= *_i64(a,uint32(c)+16)
an=base.I64_div_s(B*-100,bw)
if an==0{q=C
goto n
}
bx=base.I64_div_s(an*am,int64(100))
q=bx+C
n:ao=Fn25427(m,d,n)
a=m.M
if q<=ao{i=A
goto e
}
by=base.I64_div_u_s(q-ao+999,int64(1000))
i=by
e:ap=0
aJ=int32(*_u8(a,uint32(b)+72))
if aJ&1!=0{j=ap
goto f
}
bz= *_i64(a,uint32(b)+16)
if bz==0{j=ap
goto f
}
o=l0+1312
bA= *_i64(a,uint32(b)+56)
bB= *_i64(a,uint32(d))
if bA==bB{goto D
}
E:aq=Fn25427(m,d,o)
a=m.M
if aq<0{goto j
}
bC= *_i64(a,uint32(b)+48)
D=bC+aq
E= *_i64(a,uint32(b)+32)
if D<E{goto j
}
bD= *_i64(a,uint32(d)+8)
*_i64(a,uint32(o)+8)=bD
bE= *_i64(a,uint32(d))
*_i64(a,uint32(o))=bE
F=base.I64_div_s(D,E)
*_i64(a,uint32(b)+48)=D-F*E
ar=9223372036854775807
as= *_i64(a,uint32(b)+16)
bF=base.I64_div_s(ar,F)
if bF<as{goto F
}
G=as*F
G:at= *_i64(a,uint32(b)+40)
H=G+at
if base.B2i32(at<0)^base.B2i32(H<G)!=0{goto H
}
r=H
I:I= *_i64(a,uint32(b)+24)
if r<I{goto J
}
au=I
K:if I==0{goto L
}
av=au
M: *_i64(a,uint32(b)+40)=av
j:J=0
K= *_i64(a,uint32(b)+40)
if J<K{j=J
goto f
}
aw= *_i64(a,uint32(b)+32)
bG= *_i64(a,uint32(b)+48)
L=aw-bG
if 0<=K{s=L
goto o
}
bH= *_i64(a,uint32(b)+16)
ax=base.I64_div_s(K*-100,bH)
if ax==0{s=L
goto o
}
bI=base.I64_div_s(ax*aw,int64(100))
s=bI+L
o:ay=Fn25427(m,d,o)
a=m.M
if s<=ay{j=J
goto f
}
bJ=base.I64_div_u_s(s-ay+999,int64(1000))
j=bJ
f:if i|j!=0{goto N
}
O=0
a1=int32(*_u8(a,uint32(c)+72))
if a1&1!=0{f=O
goto k
}
bL= *_i64(a,uint32(c)+16)
if bL==0{f=O
goto k
}
bM=Fn25427(m,d,l0+1208)
a=m.M
az= *_i64(a,uint32(c)+32)
bN= *_i64(a,uint32(c)+48)
aA=bM+bN
if az<=aA{f=O
goto k
}
bO=base.I64_div_u_s(az-aA+999,int64(1000))
f=bO
k:P=0
a2=int32(*_u8(a,uint32(b)+72))
if a2&1!=0{g=P
goto l
}
bP= *_i64(a,uint32(b)+16)
if bP==0{g=P
goto l
}
bQ=Fn25427(m,d,l0+1312)
a=m.M
aB= *_i64(a,uint32(b)+32)
bR= *_i64(a,uint32(b)+48)
aC=bQ+bR
if aB<=aC{g=P
goto l
}
bS=base.I64_div_u_s(aB-aC+999,int64(1000))
g=bS
l:if f|g==0{goto c
}
if g<f{goto O
}
aD=g
P:if f<g{goto Q
}
Q=g
R:if Q==0{goto S
}
R=Q
T:Fn24764(m,l0,7,R,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=int32(*_u8(a,uint32(l0)+1075))
if a4&64==0{goto c
}
ab= *_i32(a,uint32(l0)+2064)
if ab!=0{goto U
}
a7= *(*int32)(unsafe.Add(a,_consts[115]))
if a7<=0{goto c
}
V: *_i64(a,uint32(h)+48)=R
Fn24494(m,l0,8567320,l+-16)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
c:a9= *_i32(a,uint32(l0)+8)
if a9==11{e=0
goto b
}
ba=int32(*_u8(a,uint32(l0)+1075))
if ba&64==0{goto g
}
ac= *_i32(a,uint32(l0)+2064)
if ac!=0{goto W
}
bd= *(*int32)(unsafe.Add(a,_consts[115]))
if bd<=0{goto g
}
X:ad=0
Fn24494(m,l0,8880050,ad)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0)+8)
if bf==11{e=ad
goto b
}
g:bg=int32(*_u8(a,uint32(l0)+1075))
if bg&64==0{goto d
}
ae= *_i32(a,uint32(l0)+2064)
if ae!=0{goto Y
}
bj= *(*int32)(unsafe.Add(a,_consts[115]))
if bj<=0{goto d
}
Z:bk= *(*int32)(unsafe.Add(a,_consts[116]))
*_i32(a,uint32(h)+32)=bk
Fn24494(m,l0,9158803,l+-32)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
d: *_i32(a,uint32(l0)+8)=11
e=0
b:m.G0=h- -64
return e
p:aE=int32(*_u8(a,uint32(b)+72))
S=aE
goto q
r:T=l0+1152
bn= *_i64(a,uint32(T)+16)
if bn<=0{goto aa
}
U=1
ab:if U&1==0{goto c
}
goto s
aa:aF=int32(*_u8(a,uint32(T)+72))
U=aF
goto ab
t:aH= *_i32(a,uint32(c)+64)
aI= *_i32(a,uint32(d)+8)
if aH==aI{goto i
}
goto u
v:x=ah
goto w
x:p=y>>63^int64(-9223372036854775807-1)
goto y
z:ak=p
goto A
B:al=p
goto C
D:aK= *_i32(a,uint32(b)+64)
aL= *_i32(a,uint32(d)+8)
if aK==aL{goto j
}
goto E
F:G=ar
goto G
H:r=H>>63^int64(-9223372036854775807-1)
goto I
J:au=r
goto K
L:av=r
goto M
N:aM= *_i32(a,uint32(l0)+8)
if aM!=12{goto ac
}
ad:if j<i{goto ae
}
N=j
af:Fn24764(m,l0,7,N,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
W= *_i32(a,uint32(l0)+20)
if W==0{goto m
}
t= *_i32(a,uint32(l0)+4)
if t== -1{goto m
}
X=W+48
Y=int32(uint32(t)>>6)
aU= *_i32(a,uint32(X)+4)
if uint32(Y)<uint32(aU){goto ag
}
m:k=81
aW=int32(*_u8(a,uint32(l0)+1075))
if aW&64==0{e=k
goto b
}
aa= *_i32(a,uint32(l0)+2064)
if aa!=0{goto ah
}
aZ= *(*int32)(unsafe.Add(a,_consts[115]))
if aZ<=0{e=k
goto b
}
ai: *_i64(a,uint32(h))=N
Fn24494(m,l0,8567357,h)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
e=k
goto b
ac:aN=int32(*_u8(a,uint32(l0)+1075))
if aN&64==0{goto h
}
V= *_i32(a,uint32(l0)+2064)
if V!=0{goto aj
}
aQ= *(*int32)(unsafe.Add(a,_consts[115]))
if aQ<=0{goto h
}
ak:aR= *(*int32)(unsafe.Add(a,_consts[117]))
*_i32(a,uint32(h)+16)=aR
Fn24494(m,l0,9158803,l+-48)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
h: *_i32(a,uint32(l0)+8)=12
goto ad
aj:aO= *_i32(a,uint32(V)+4)
if aO<=0{goto h
}
aP= *(*int32)(unsafe.Add(a,_consts[115]))
if 0<aP{goto ak
}
goto h
a:return 0
ae:N=i
goto af
ag:aV= *_i32(a,uint32(X))
Z=aV+Y<<3
bK= *_i64(a,uint32(Z))
*_i64(a,uint32(Z))=bK&base.I64_rotl(int64(-2),base.I64_extend_i32_u(t))
goto m
ah:aX= *_i32(a,uint32(aa)+4)
if aX<=0{e=k
goto b
}
aY= *(*int32)(unsafe.Add(a,_consts[115]))
if 0<aY{goto ai
}
e=k
goto b
O:aD=f
goto P
Q:Q=f
goto R
S:R=aD
goto T
U:a5= *_i32(a,uint32(ab)+4)
if a5<=0{goto c
}
a6= *(*int32)(unsafe.Add(a,_consts[115]))
if 0<a6{goto V
}
goto c
W:bb= *_i32(a,uint32(ac)+4)
if bb<=0{goto g
}
bc= *(*int32)(unsafe.Add(a,_consts[115]))
if 0<bc{goto X
}
goto g
Y:bh= *_i32(a,uint32(ae)+4)
if bh<=0{goto d
}
bi= *(*int32)(unsafe.Add(a,_consts[115]))
if 0<bi{goto Z
}
goto d
goto d
}
func Fn25104(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,C,D,f,H,g,I,t,c,u,h,J,K,o,L,i int32
var N,O,p,P,b,Q,R,S,T,v,w,U,x,y,V,W int32
var n,d,z,A,j,X,Y,q,Z,k,aa,ab,r,ac,l,ad int32
var ae,af,ag,B,ah,s,ai,aj int32
var e,E,ak,al,am,an,F,ao,ap int64
G=int32(*_u8(a,uint32(l1)+1796))
C=G&1
if C!=0{goto i
}
j:return C
i:D= *_i32(a,uint32(l0))
f=l1+1768
H=m.G0
g=H-32
m.G0=g
if D==0{goto a
}
I=int32(*_u8(a,uint32(f)+28))
if I&1==0{goto a
}
e= *_i64(a,uint32(f)+16)
*_i64(a,uint32(g))=0
t=g
c=D
u=g
g:E= *_i64(a,uint32(c)+16)
if e<E{goto k
}
if e<=E{goto b
}
i= *_i32(a,uint32(c)+4)
if i==0{goto b
}
al= *_i64(a,uint32(i)+16)
if e<=al{goto l
}
N= *_i32(a,uint32(i))
*_i32(a,uint32(c)+4)=N
*_i32(a,uint32(i))=c
O= *_i32(a,uint32(i)+4)
if O==0{b=i
goto c
}
p=i
m: *_i32(a,uint32(t)+4)=p
P= *_i32(a,uint32(p+4))
t=p
c=P
goto g
a:m.G0=g+32
goto j
c:Q= *_i32(a,uint32(b))
*_i32(a,uint32(t)+4)=Q
R= *_i32(a,uint32(b)+4)
*_i32(a,uint32(u))=R
S= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b))=S
T= *_i32(a,uint32(g))
*_i32(a,uint32(b)+4)=T
am= *_i64(a,uint32(b)+16)
if am!=e{goto a
}
if b!=f{goto n
}
x= *_i32(a,uint32(b)+8)
if x!=0{goto o
}
y= *_i32(a,uint32(b))
if y==0{goto p
}
if y!=0{goto q
}
B=0
r:ah= *_i32(a,uint32(b)+4)
*_i32(a,uint32(B)+4)=ah
s=B
d:ai=int32(*_u8(a,uint32(f)+28))
aj=ai&254
*_u8(a,uint32(f)+28)=uint8(aj)
*_i32(a,uint32(l0))=s
goto a
s:b=c
goto c
b:goto s
k:h= *_i32(a,uint32(c))
if h==0{goto b
}
ak= *_i64(a,uint32(h)+16)
if ak<=e{goto t
}
J= *_i32(a,uint32(h)+4)
*_i32(a,uint32(c))=J
*_i32(a,uint32(h)+4)=c
K= *_i32(a,uint32(h))
if K==0{b=h
goto c
}
o=h
u: *_i32(a,uint32(u))=o
L= *_i32(a,uint32(o))
c=L
u=o
goto g
t:o=c
goto u
l:p=c
goto m
n:v=b
v:w= *_i32(a,uint32(v)+8)
if w==0{goto a
}
if w!=f{v=w
goto v
}
U= *_i32(a,uint32(f)+8)
*_i32(a,uint32(v)+8)=U
*_i32(a,uint32(f)+8)=0
s=b
goto d
o: *_i32(a,uint32(b)+8)=0
an= *_i64(a,uint32(b))
*_i64(a,uint32(x))=an
s=x
goto d
p:V= *_i32(a,uint32(b)+4)
s=V
goto d
q:W=m.G0
n=W-32
*_i64(a,uint32(n))=0
d=y
z=n
A=n
h:F= *_i64(a,uint32(d)+16)
if e<F{goto w
}
if e<=F{goto e
}
k= *_i32(a,uint32(d)+4)
if k==0{goto e
}
ap= *_i64(a,uint32(k)+16)
if e<=ap{goto x
}
aa= *_i32(a,uint32(k))
*_i32(a,uint32(d)+4)=aa
*_i32(a,uint32(k))=d
ab= *_i32(a,uint32(k)+4)
if ab==0{l=k
goto f
}
r=k
y: *_i32(a,uint32(z)+4)=r
ac= *_i32(a,uint32(r+4))
d=ac
z=r
goto h
f:ad= *_i32(a,uint32(l))
*_i32(a,uint32(z)+4)=ad
ae= *_i32(a,uint32(l)+4)
*_i32(a,uint32(A))=ae
af= *_i32(a,uint32(n)+4)
*_i32(a,uint32(l))=af
ag= *_i32(a,uint32(n))
*_i32(a,uint32(l)+4)=ag
B=l
goto r
z:l=d
goto f
e:goto z
w:j= *_i32(a,uint32(d))
if j==0{goto e
}
ao= *_i64(a,uint32(j)+16)
if ao<=e{goto A
}
X= *_i32(a,uint32(j)+4)
*_i32(a,uint32(d))=X
*_i32(a,uint32(j)+4)=d
Y= *_i32(a,uint32(j))
if Y==0{l=j
goto f
}
q=j
B: *_i32(a,uint32(A))=q
Z= *_i32(a,uint32(q))
d=Z
A=q
goto h
A:q=d
goto B
x:r=d
goto y
}
func Fn25302(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var O,b,r,f,P,x,j,l,h,Q,n,R,c,S,y,z int32
var o,T,U,V,A,B,C,W,X,D,p,Y,Z,aa,E,F int32
var G,ab,ac,H,ad,ae,af,s,d,I,ag,t,J,ah,ai,aj int32
var ak,al,am,an,ao,u,ap,aq,ar,as,K,L,v,at,w,au int32
var av,g,q,aw,ax,N,k,ay,az,aA,e,aB,aC,i int32
_,_,_=ai,ak,am
O=m.G0
b=O-336
m.G0=b
*_i32(a,uint32(l4))=0
r= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(r)+32)
Fn17914(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(r)+120)=0
x=2147483647
if uint32(x)<=uint32(l3){goto l
}
j=l3
m:l= *_i32(a,uint32(f)+16)
if l==0{goto n
}
if l==j{goto o
}
if j<l{i=43
goto d
}
h=l
g: *_i32(a,uint32(f)+16)=0
Q= *_i32(a,uint32(f)+4)
n=Fn16460(m,Q,l2,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if 0<n{goto p
}
c= *_i32(a,uint32(f)+4)
if c!=0{goto q
}
d=base.B2i32(n<=0)
b:switch d{case 0:e=9297615
goto c
case 1:goto r
case 2:goto s
case 3:goto t
case 4:goto u
case 5:goto v
case 6:goto w
case 7:goto x
case 8:goto y
case 9:goto z
case 10:goto A
case 11:goto B
default:}
e=8707908
c: *_i32(a,uint32(b))=e
aB= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(b)+4)=aB
Fn24486(m,l1,9098926,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
h:i=55
d:m.G0=b+336
return i
a:return 0
l:j=x
goto m
n:h=j
goto g
o:h=j
goto g
p: *_i32(a,uint32(l4))=n
i=0
goto d
B:e=9326520
goto c
A:e=9325704
goto c
z:e=9321376
goto c
y:e=9186700
goto c
x:e=9196531
goto c
w:e=9243334
goto c
u:e=9237249
goto c
r:u=Fn17917(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=0
*_u8(a,uint32(b)+80)=uint8(aq)
ar=Fn18779(m,6)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+68)=ar
*_i32(a,uint32(b)+64)=9256246
K=256
L=b+80
v=Fn24725(m,L,K,8609615,b- -64)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if uint32(v)<=253{goto C
}
g=L
q=K
D:Fn17924(m,u,g,q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=int32(*_u8(a,uint32(g)))
if ax==0{goto E
}
F: *_i32(a,uint32(b)+48)=g
Fn24486(m,l1,8623733,b+48)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto h
v:I=81
ag= *_i32(a,uint32(f)+12)
if ag==I{goto G
}
t= *(*int32)(unsafe.Add(a,_consts[38]))
J=Fn17917(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if J!=0{goto H
}
if t!=0{goto I
}
*_i32(a,uint32(b)+32)=9262529
am=Fn24725(m,b+80,256,8635152,b+32)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
i: *_i32(a,uint32(b)+20)=t
*_i32(a,uint32(b)+16)=b+80
Fn24486(m,l1,9098926,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto h
t: *_i32(a,uint32(f)+16)=h
i=81
goto d
s: *_i32(a,uint32(f)+16)=h
*_i32(a,uint32(r)+120)=1
i=81
goto d
q:if 0<n{s=0
goto e
}
S= *_i32(a,uint32(c))
if S!=0{goto J
}
y= *_i32(a,uint32(c)+124)
switch y-1{case 0:s=y
goto e
case 1:goto f
default:}
z= *_i32(a,uint32(c)+52)
if z==3{goto K
}
D=z
L:if D==2{goto M
}
N:ac= *_i32(a,uint32(c)+52)
H=ac-4
if uint32(H)<5{goto O
}
j:ad=int32(*_u8(a,uint32(c)+72))
if ad&2==0{goto f
}
ae= *_i32(a,uint32(c)+304)
if ae!=0{goto f
}
d=6
goto b
e:d=s
goto b
J:d=1
goto b
O:af=int32(*_u8(a,uint32(H)+uint32(_consts[118])))
s=af
goto e
f:d=5
goto b
K:o= *_i32(a,uint32(c)+40)
T=Fn17203(m,o,1)
a=m.M
if T!=0{goto P
}
U=Fn17203(m,o,2)
a=m.M
if U!=0{goto Q
}
V=Fn17203(m,o,4)
a=m.M
if V!=0{goto R
}
W= *_i32(a,uint32(c))
if W!=0{goto j
}
X= *_i32(a,uint32(c)+52)
D=X
goto L
P:d=2
goto b
Q:d=3
goto b
R:A= *_i32(a,uint32(o)+32)
if A==3{goto S
}
B=5
T:if A==2{goto U
}
C=B
V:d=C
goto b
S:B=8
goto T
U:C=7
goto V
M:p= *_i32(a,uint32(c)+44)
Y=Fn17203(m,p,2)
a=m.M
if Y!=0{goto W
}
Z=Fn17203(m,p,1)
a=m.M
if Z!=0{goto X
}
aa=Fn17203(m,p,4)
a=m.M
if aa!=0{goto Y
}
ab= *_i32(a,uint32(c))
if ab!=0{goto j
}
goto N
W:d=3
goto b
X:d=2
goto b
Y:E= *_i32(a,uint32(p)+32)
if E==3{goto Z
}
F=5
aa:if E==2{goto ab
}
G=F
ac:d=G
goto b
Z:F=8
goto aa
ab:G=7
goto ac
G: *_i32(a,uint32(f)+16)=h
i=I
goto d
H:ai=Fn25277(m,J,b+80,256)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto i
I:ak=Fn25408(m,t,b+80,256)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto i
C:w=b+80+v
au=0
*_u8(a,uint32(w)+2)=uint8(au)
av=8250
*_u16(a,uint32(w))=uint16(av)
g=w+2
q=254-v
goto D
E:if u!=0{goto ad
}
N=8645983
ae:if u!=0{goto af
}
k=8
ag:if uint32(k)<uint32(q){goto ah
}
if q!=0{goto ai
}
k:goto F
ad:N=8646096
goto ae
af:k=13
goto ag
ah:if k!=0{goto aj
}
ak:ay=0
*_u8(a,uint32(g+k))=uint8(ay)
goto k
aj:base.MemoryCopy(m,g,N,k)
goto ak
ai:az=0
*_u8(a,uint32(g))=uint8(az)
goto k
}
func Fn26862(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,ac,b,i,B,ad,C,e,j,n,o,D,p,q,E,r int32
var s,F,G,c,t,H,I,f,u,J,d,v,K,w,ae,af int32
var L,ag,N,O,x,P,g,ah,Q,ai,R,S,T,y,U,k int32
var z,h,aj,ak,V,W,A,X int32
var Y,Z,aa,ab int64
l=0
ac=m.G0
b=ac-32
m.G0=b
i= *_i32(a,uint32(l0)+uint32(_consts[119]))
B=4
ad=base.B2i32(l<i)
C=9-i
e=l0+9968
j=l
n=B
f:if base.B2i32(j==64)==0{goto g
}
E= *_i32(a,uint32(l0)+uint32(_consts[120]))
*_i32(a,uint32(b)+20)=E
r= *_i32(a,uint32(l0)+uint32(_consts[121]))
*_i32(a,uint32(b)+24)=r
s= *_i32(a,uint32(l0)+uint32(_consts[122]))
*_i32(a,uint32(b)+28)=s
*_i32(a,uint32(b)+16)=s
*_i32(a,uint32(b)+12)=r
F= *_i32(a,uint32(l0)+uint32(_consts[123]))
*_i32(a,uint32(b)+8)=F
if l1<l2{goto h
}
G=l1
i:c=l1
t=l1<<8+l0+13042
j:if c==G{goto b
}
if c!=0{goto c
}
if E!=0{goto c
}
if F==0{goto b
}
c:H=0
if base.B2i32(c!=1)|base.B2i32(r!=H)==H{goto a
}
I=0
if base.B2i32(c!=2)|base.B2i32(s!=I)==I{goto a
}
f=0
u=t
k:if f==8{goto a
}
J=l0+13040+c<<8+f<<5
d=0
v=u
l:if d==2{goto m
}
if d!=0{goto n
}
K=b+20
o:w= *_i32(a,uint32(c<<2+K))
ae=int32(*_u8(a,uint32(l0)+uint32(_consts[124])))
if ae==0{g=w
goto d
}
af= *_i32(a,uint32(l0+9924+f<<2))
L=int32(*_u8(a,uint32(d+(c<<1+25019708))))
if int32(uint32(af)>>(uint(L)%32))&1==0{g=w
goto d
}
ag=int32(*_i16(a,uint32(l0+9796+f<<4+L<<1)))
N=w+ag
O=0
if O<N{goto p
}
x=O
q:if 63<=x{goto r
}
P=x
s:g=P
d:ah=int32(*_u8(a,uint32(l0)+uint32(_consts[125])))
if ah==0{goto t
}
ai=int32(*_i8(a,uint32(l0)+uint32(_consts[126])))
R=g>>5
S=int32(int64(ai<<(uint(R)%32))+int64(g))
T=0
if T<S{goto u
}
y=T
v:if 63<=y{goto w
}
U=y
x: *_u8(a,uint32(J+d<<4))=uint8(U)
k=1
z=v
y:if k==8{goto e
}
h=0
z:if base.B2i32(h==2)==0{goto A
}
k=k+1
z=z+2
goto y
g:o=int32(uint32(j)>>(uint(ad+base.B2i32(B<i))%32))
if o<C{goto B
}
D=C
C:if l<i{goto D
}
p=o
E:if p<=1{goto F
}
q=p
G:Y=72340172838076673
Z=base.I64_extend_i32_u(q)*Y
*_i64(a,uint32(e+24))=Z
*_i64(a,uint32(e+16))=Z
aa=base.I64_extend_i32_u(q+n)*Y
*_i64(a,uint32(e))=aa
*_i64(a,uint32(e)+8)=aa
e=e+48
j=j+1
n=n+2
goto f
B:D=o
goto C
D:p=D
goto E
F:q=1
goto G
h:G=l2
goto i
a:c=c+1
t=t+256
goto j
b:m.G0=b+32
return
m:f=f+1
u=u+32
goto k
n:K=b+8
goto o
p:x=N
goto q
r:P=63
goto s
e:d=d+1
v=v+16
goto l
t:Q=J+d<<4
ab=base.I64_extend_i32_u(g)&255*72340172838076673
*_i64(a,uint32(Q)+8)=ab
*_i64(a,uint32(Q))=ab
goto e
u:y=S
goto v
w:U=63
goto x
A:aj=int32(*_i8(a,uint32(h+(l0+13854))))
ak=int32(*_i8(a,uint32(k+(l0+13846))))
V=int32(int64((aj+ak)<<(uint(R)%32))+int64(g))
W=0
if W<V{goto H
}
A=W
I:if 63<=A{goto J
}
X=A
K: *_u8(a,uint32(h+z))=uint8(X)
h=h+1
goto z
H:A=V
goto I
J:X=63
goto K
}
func Fn27004(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var g,r,W,b,X,Y,s,t,c,u,Z,aa,v,w,x,y int32
var z,A,B,k,d,l,h,ab,ac,ad,C,n,D,E,F,ae int32
var af,G,ag,ah,ai,aj,ak,al,am,o,e,p,H,I,i,f int32
var j,an,ao,ap,aq,J,K,q,L,N,O,ar,as,P,at,au int32
var av,aw,ax,ay,Q,R,S,T,U,V,az int32
g=l9
r=0
W=m.G0
b=W-16
m.G0=b
X=int32(*_u8(a,uint32(l0)+155))
if X&128==r{goto g
}
h:s=l0+16
t=int32(*_u8(a,uint32(l1)+1))
if t==255{goto i
}
ak=int32(*_u8(a,uint32(s)))
al=int32(*_u8(a,uint32(l1)))
if ak!=al{goto a
}
am=int32(*_u8(a,uint32(l0)+17))
if am!=t{goto a
}
o=l1
e=0
j:if e==8{goto k
}
ax=int32(*_i8(a,uint32(o)))
ay=int32(*_u8(a,uint32(l8+ax*36)+32))
Q=int32(*_u8(a,uint32(l0)+2))
R=int32(*_u8(a,uint32(l0)))
S=int32(*_u8(a,uint32(R)+uint32(_consts[127])))
T=int32(*_u8(a,uint32(R)+uint32(_consts[128])))
if uint32(S)<uint32(T){goto l
}
U=T
m:if base.B2i32(1<uint32(ay))&(base.B2i32(Q==15)|base.B2i32(Q==23))&base.B2i32(7<uint32(U))!=0{goto n
}
V=l0+8
o:az= *_i32(a,uint32(V+e))
*_i32(a,uint32(b+8+e))=az
o=o+1
e=e+4
goto j
a:m.G0=b+16
return
g:Y=int32(*_i8(a,uint32(l0)+16))
if Y<=0{goto a
}
goto h
i:c=r
p:if c==2{goto a
}
u=int32(*_u8(a,uint32(c+s)))
Z=int32(*_u8(a,uint32(l1)))
if u!=Z{goto q
}
aa=int32(*_u8(a,uint32(l8+base.I32_extend8_s(u)*36)+32))
v=int32(*_u8(a,uint32(l0)+2))
w=int32(*_u8(a,uint32(l0)))
x=int32(*_u8(a,uint32(w)+uint32(_consts[127])))
y=int32(*_u8(a,uint32(w)+uint32(_consts[128])))
if uint32(x)<uint32(y){goto r
}
z=y
s:if base.B2i32(1<uint32(aa))&(base.B2i32(v==15)|base.B2i32(v==23))&base.B2i32(7<uint32(z))!=0{goto t
}
A=l0+8+c<<2
u:B= *_i32(a,uint32(A))
k=int32(*_u8(a,uint32(l2)))
d=0
l=l5
h=l6
v:if d==k{goto w
}
ab= *_i32(a,uint32(l))
if ab!=B{goto x
}
ac=int32(*_u16(a,uint32(h)))
ad=ac+g
*_u16(a,uint32(h))=uint16(ad)
C=int32(*_u8(a,uint32(l2)))
n=d
D=C
E=base.B2i32(C==d)
y:if 7<uint32(D){goto b
}
if E==0{goto b
}
*_i32(a,uint32(l5+n<<3))=B
F=1
*_u16(a,uint32(l6+n<<(uint(F)%32)))=uint16(g)
ae=int32(*_u8(a,uint32(l2)))
af=ae+F
*_u8(a,uint32(l2))=uint8(af)
b:G=int32(*_u8(a,uint32(l0)+2))
if 24<uint32(G){goto c
}
if int32(1)<<(uint(G)%32)&24707072==0{goto c
}
ag=int32(*_u8(a,uint32(l4)))
ah=ag+1
*_u8(a,uint32(l4))=uint8(ah)
c:ai=int32(*_u8(a,uint32(l3)))
aj=ai+1
*_u8(a,uint32(l3))=uint8(aj)
q:c=c+1
goto p
r:z=x
goto s
t:A=l7
goto u
x:d=d+1
l=l+8
h=h+2
goto v
w:n=k
D=k
E=1
goto y
k:p=int32(*_u8(a,uint32(l2)))
H= *_i32(a,uint32(b)+12)
I= *_i32(a,uint32(b)+8)
i=l5
f=0
j=l6
z:if f==p{goto A
}
an= *_i32(a,uint32(i))
if an!=I{goto d
}
ao= *_i32(a,uint32(i+4))
if ao!=H{goto d
}
ap=int32(*_u16(a,uint32(j)))
aq=ap+g
*_u16(a,uint32(j))=uint16(aq)
J=int32(*_u8(a,uint32(l2)))
K=base.B2i32(J==f)
q=f
L=J
B:if 7<uint32(L){goto e
}
if K==0{goto e
}
N=l5+q<<3
*_i32(a,uint32(N)+4)=H
*_i32(a,uint32(N))=I
O=1
*_u16(a,uint32(l6+q<<(uint(O)%32)))=uint16(g)
ar=int32(*_u8(a,uint32(l2)))
as=ar+O
*_u8(a,uint32(l2))=uint8(as)
e:P=int32(*_u8(a,uint32(l0)+2))
if 24<uint32(P){goto f
}
if int32(1)<<(uint(P)%32)&24707072==0{goto f
}
at=int32(*_u8(a,uint32(l4)))
au=at+1
*_u8(a,uint32(l4))=uint8(au)
f:av=int32(*_u8(a,uint32(l3)))
aw=av+1
*_u8(a,uint32(l3))=uint8(aw)
goto a
d:i=i+8
f=f+1
j=j+2
goto z
A:K=1
q=p
L=p
goto B
l:U=S
goto m
n:V=l7
goto o
}
func Fn29137(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,C,D,o,e,d,E,F,G,H,I,l,J,K,L,N int32
var O,P,Q,R,S,T,U,f,V,W,X,t,Y,u,p,Z int32
var v,aa,w,b,ab,ac,x,ad,h,ae,af,ag,ah,ai,aj,i int32
var y,ak,al,am,c,an,ao,ap,q,r,s,j,z,A,aq,ar int32
var k,n,as,B,at,au,av,aw,ax,ay,az,aA,aB,aC,aD int32
var aE,aF,aG,aH int64
g=l1
for{if 0<g{C= *_i32(a,uint32(l0)+uint32(_consts[129]))
D= *_i32(a,uint32(l0)+uint32(_consts[130]))
o=g-1
e= *_i32(a,uint32(D+o*28)+16)
d= *_i32(a,uint32(e)+4)
E= *_i32(a,uint32(d)+uint32(_consts[131]))
*_i32(a,uint32(l0)+uint32(_consts[129]))=C|E
F= *_i32(a,uint32(l0)+uint32(_consts[132]))
G= *_i32(a,uint32(d)+uint32(_consts[133]))
*_i32(a,uint32(l0)+uint32(_consts[132]))=F|G
H=int32(*_u8(a,uint32(l0)+uint32(_consts[134])))
if H&253!=0{I=int32(*_u8(a,uint32(l0)+uint32(_consts[135])))
if I==3{l= *_i32(a,uint32(l0)+uint32(_consts[136]))
J= *_i32(a,uint32(l)+28)
K= *_i32(a,uint32(d)+uint32(_consts[137]))
*_i32(a,uint32(l)+28)=J+K
L= *_i32(a,uint32(l)+32)
N= *_i32(a,uint32(d)+uint32(_consts[138]))
*_i32(a,uint32(l)+32)=L+N
}else{}
O= *_i32(a,uint32(l0)+uint32(_consts[139]))
P= *_i32(a,uint32(d)+uint32(_consts[140]))
*_i32(a,uint32(l0)+uint32(_consts[139]))=O+P
Q= *_i32(a,uint32(l0)+uint32(_consts[141]))
R= *_i32(a,uint32(d)+uint32(_consts[142]))
*_i32(a,uint32(l0)+uint32(_consts[141]))=Q+R
S= *_i32(a,uint32(l0)+uint32(_consts[143]))
T= *_i32(a,uint32(d)+uint32(_consts[144]))
*_i32(a,uint32(l0)+uint32(_consts[143]))=S+T
U= *_i32(a,uint32(e)+4)
f=U
}else{f=d
}
V= *_i32(a,uint32(l0)+uint32(_consts[145]))
W= *_i32(a,uint32(f)+uint32(_consts[146]))
*_i32(a,uint32(l0)+uint32(_consts[145]))=V+W
if f==l0+86064{b=f
}else{X= *_i32(a,uint32(l0)+uint32(_consts[147]))
if X!=0{t= *_i32(a,uint32(f)+uint32(_consts[148]))
if t!=0{Y= *_i32(a,uint32(t-4))
Fn38023(m,Y)
a=m.M
}else{}
u= *_i32(a,uint32(e)+4)
*_i32(a,uint32(u)+uint32(_consts[148]))=0
p=u
}else{p=f
}
Z= *_i32(a,uint32(l0)+uint32(_consts[149]))
if Z==0{b=p
}else{v= *_i32(a,uint32(p)+uint32(_consts[150]))
if v!=0{aa= *_i32(a,uint32(v-4))
Fn38023(m,aa)
a=m.M
}else{}
w= *_i32(a,uint32(e)+4)
*_i32(a,uint32(w)+uint32(_consts[150]))=0
b=w
}
}
ab= *_i32(a,uint32(l0)+uint32(_consts[151]))
ac=int32(*_u8(a,uint32(ab)+77))
if ac!=0{x=1
}else{x=3
}
ad= *_i32(a,uint32(b)+uint32(_consts[152]))
Fn26114(m,ad)
a=m.M
h=0
*_i32(a,uint32(b)+uint32(_consts[152]))=h
ae= *_i32(a,uint32(b)+uint32(_consts[153]))
Fn26114(m,ae)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[153]))=h
Fn27594(m,b,x)
a=m.M
af= *_i32(a,uint32(b)+uint32(_consts[154]))
Fn26114(m,af)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[154]))=h
ag= *_i32(a,uint32(b)+uint32(_consts[155]))
Fn26114(m,ag)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[155]))=h
ah= *_i32(a,uint32(b)+uint32(_consts[156]))
Fn26114(m,ah)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[156]))=h
if g==1{g=o
continue
}
ai= *_i32(a,uint32(e)+4)
aj= *_i32(a,uint32(ai)+uint32(_consts[157]))
i=0
for{if i!=192{y=i+(l0+243520)
ak= *_i32(a,uint32(y))
al= *_i32(a,uint32(i+aj))
*_i32(a,uint32(y))=ak+al
i=i+4
continue
}
break
break
}
am= *_i32(a,uint32(l0)+uint32(_consts[158]))
c= *_i32(a,uint32(e)+4)
an= *_i32(a,uint32(c)+uint32(_consts[159]))
*_i32(a,uint32(l0)+uint32(_consts[158]))=am|an
ao= *_i32(a,uint32(l0)+uint32(_consts[160]))
ap= *_i32(a,uint32(c)+uint32(_consts[161]))
*_i32(a,uint32(l0)+uint32(_consts[160]))=ao|ap
q=c+151600
r=l0+237664
s=0
for{if s!=19{j=0
for{if j==64{break
}
A=j+r
aq= *_i32(a,uint32(A))
ar= *_i32(a,uint32(j+q))
*_i32(a,uint32(A))=aq+ar
j=j+4
continue
break
}
z= -64
q=q-z
r=r-z
s=s+1
continue
}
break
break
}
k=0
for{if k!=176{n=l0+k
as= *_i32(a,uint32(n)+uint32(_consts[162]))
B=k+c
at= *_i32(a,uint32(B)+uint32(_consts[163]))
*_i32(a,uint32(n)+uint32(_consts[162]))=as+at
au= *_i32(a,uint32(n)+uint32(_consts[164]))
av= *_i32(a,uint32(B)+uint32(_consts[165]))
*_i32(a,uint32(n)+uint32(_consts[164]))=au+av
k=k+8
continue
}
break
break
}
aw= *_i32(a,uint32(l0)+uint32(_consts[166]))
ax= *_i32(a,uint32(c)+uint32(_consts[167]))
*_i32(a,uint32(l0)+uint32(_consts[166]))=aw+ax
aE= *_i64(a,uint32(l0)+uint32(_consts[168]))
aF= *_i64(a,uint32(c)+uint32(_consts[169]))
*_i64(a,uint32(l0)+uint32(_consts[168]))=aE+aF
ay= *_i32(a,uint32(l0)+uint32(_consts[170]))
az= *_i32(a,uint32(c)+uint32(_consts[171]))
*_i32(a,uint32(l0)+uint32(_consts[170]))=ay+az
aG= *_i64(a,uint32(l0)+uint32(_consts[172]))
aH= *_i64(a,uint32(c)+uint32(_consts[173]))
*_i64(a,uint32(l0)+uint32(_consts[172]))=aG+aH
aA= *_i32(a,uint32(l0)+uint32(_consts[174]))
aB= *_i32(a,uint32(c)+uint32(_consts[175]))
*_i32(a,uint32(l0)+uint32(_consts[174]))=aA+aB
aC= *_i32(a,uint32(l0)+uint32(_consts[176]))
aD= *_i32(a,uint32(c)+uint32(_consts[177]))
*_i32(a,uint32(l0)+uint32(_consts[176]))=aC+aD
g=o
continue
continue
}
break
break
}
return
}
func Fn30285(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,W,X,c,n,o,Y,g,p,q,Z,aa,h,ab,i,e int32
var r,ac,s,t,ad,ae,u,v,w,x,y,z,A,B,C,D int32
var E,F,j,d,af,G,H,ag,ah,I,J,ai,b,f,k,aj int32
var l,ak,K,L,N,O,P,Q,R,al,am,S,an,T,ao,ap int32
var aq,U,ar,as int32
V=m.G0
W=m.G4
if V-W<65536{goto d
}
X=m.G0
m.G0=X-32
c= *_i32(a,uint32(l0)+364)
n= *_i32(a,uint32(l0)+200)
if n!=0{goto e
}
f:ab= *_i32(a,uint32(l0)+272)
if 0<ab{goto g
}
h:as=m.G0
m.G0=as+32
return 1
d:base.Wasm_trap_unreachable()
for{}
e:o= *_i32(a,uint32(c)+44)
if o!=0{h=o
goto b
}
Y= *_i32(a,uint32(l0)+244)
if Y<=0{h=n
goto b
}
g=c+28
p=0
i: *_i32(a,uint32(g))=0
q=p+1
Z= *_i32(a,uint32(l0)+244)
if q<Z{g=g+4
p=q
goto i
}
aa= *_i32(a,uint32(l0)+200)
h=aa
b: *_i32(a,uint32(c)+44)=h-1
goto f
g:i=0
j:e=2
r=i<<(uint(e)%32)
ac= *_i32(a,uint32(l0+276+r))
s=ac<<(uint(e)%32)
t= *_i32(a,uint32(l0+248+s))
ad= *_i32(a,uint32(t)+24)
ae= *_i32(a,uint32(t)+20)
u=l1+r
v= *_i32(a,uint32(u))
w=int32(*_i16(a,uint32(v)))
x=s+(c+28)
y= *_i32(a,uint32(x))
if w!=y{goto k
}
j=0
l:d= *_i32(a,uint32(c+100+ad<<(uint(e)%32)))
af= *_i32(a,uint32(c+84+ae<<(uint(e)%32)))
G= *_i32(a,uint32(l0)+56)
if G+3<j{goto m
}
n:I=2
J=af+j<<(uint(I)%32)
ai= *_i32(a,uint32(J))
*_i32(a,uint32(J))=ai+1
b=0
f=62
k=25722820
o:aj= *_i32(a,uint32(k))
l=int32(*_u16(a,uint32(v+aj<<1)))
if l!=0{goto p
}
if f==0{goto q
}
T=b+1
r:b=T
f=f-1
k=k+4
goto o
k:z=w-y
A=z>>31
B=0
C=z^A-A
s:D=1
E=B+D
F=int32(uint32(C)>>(uint(D)%32))
if F!=0{B=E
C=F
goto s
}
j=E
goto l
m:H= *_i32(a,uint32(l0))
*_i32(a,uint32(H)+20)=6
ag= *_i32(a,uint32(H))
m.T0[ag].(func(*base.Module,int32))(m,l0)
a=m.M
ah=m.ExcPending
if ah==0{goto n
}
t:return 0
a:ap= *_i32(a,uint32(u))
aq=int32(*_i16(a,uint32(ap)))
*_i32(a,uint32(x))=aq
U=i+1
ar= *_i32(a,uint32(l0)+272)
if U<ar{i=U
goto j
}
goto h
q:if b<0{goto a
}
ao= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ao+1
goto a
p:if 16<=b{goto u
}
O=b
v:P=base.I32_extend16_s(l)>>15
Q=33-base.I32_clz(int32(uint32((l^P-P)&65534)>>1))
if G+I<Q{goto w
}
c:S=d+O<<6+Q<<2
an= *_i32(a,uint32(S))
*_i32(a,uint32(S))=an+1
if f==0{goto a
}
T=0
goto r
u:ak= *_i32(a,uint32(d)+960)
K=b-31
if uint32(K)<=uint32(b){goto x
}
L=0
y:N=L+15
*_i32(a,uint32(d)+960)=ak+int32(uint32(N)>>4)+1
O=b-N&2147483632-16
goto v
x:L=K
goto y
w:R= *_i32(a,uint32(l0))
*_i32(a,uint32(R)+20)=6
al= *_i32(a,uint32(R))
m.T0[al].(func(*base.Module,int32))(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto t
}
goto c
goto c
}
func Fn30565(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var B,aq,C,ar,D,as,E,F,G,H,I,f,j,J,K,L int32
var N,O,P,b,c,k,l,s,t,Q,at,au,d,R,av,e int32
var n,aw,u,ax,ay,S,az,v,o,aA,p,aB,q,aC,T,r int32
var U,aD,w,aE,V,aF,W,aG,X,aH,x,aI,aJ,aK,aL,y int32
var aM,aN,aO,Y,Z,aa,ab,ac,ad,ae,g,h,af,ag,ah,ai int32
var aP,aQ,aj,ak,aR,i,al,aS,z,aT,aU,am,aV,an,aW,aX int32
var ao,aY,ap,aZ,A,a0,a1,a2 int32
B=l2<<2
aq= *_i32(a,uint32(l1)+8)
C= *_i32(a,uint32(B+aq))
ar= *_i32(a,uint32(l1)+4)
D= *_i32(a,uint32(ar+B))
as= *_i32(a,uint32(l1))
E=as+l2<<3
F= *_i32(a,uint32(E)+4)
G= *_i32(a,uint32(E))
H= *_i32(a,uint32(l3)+4)
I= *_i32(a,uint32(l3))
f= *_i32(a,uint32(l0)+324)
j= *_i32(a,uint32(l0)+452)
J= *_i32(a,uint32(j)+52)
K= *_i32(a,uint32(j)+48)
L= *_i32(a,uint32(j)+44)
N= *_i32(a,uint32(j)+40)
O= *_i32(a,uint32(l0)+112)
P=int32(uint32(O)>>1)
if P!=0{b=H
c=I
k=G
l=F
s=C
t=D
Q=P
for{at=int32(*_i16(a,uint32(t)))
au=int32(*_i16(a,uint32(s)))
d=2
R=au<<(uint(d)%32)
av= *_i32(a,uint32(N+R))
e=1
n=f+av<<(uint(e)%32)
aw=int32(*_i16(a,uint32(k)))
u=aw<<(uint(e)%32)
ax=int32(*_u16(a,uint32(n+u)))
*_u16(a,uint32(c))=uint16(ax)
ay= *_i32(a,uint32(R+K))
S=at<<(uint(d)%32)
az= *_i32(a,uint32(J+S))
v=16
o=f+(ay+az)>>(uint(v)%32)<<(uint(e)%32)
aA=int32(*_u16(a,uint32(o+u)))
*_u16(a,uint32(c+d))=uint16(aA)
p=4
aB= *_i32(a,uint32(S+L))
q=f+aB<<(uint(e)%32)
aC=int32(*_u16(a,uint32(q+u)))
*_u16(a,uint32(c+p))=uint16(aC)
T=6
r=4095
*_u16(a,uint32(c+T))=uint16(r)
U=8
aD=int32(*_i16(a,uint32(k+d)))
w=aD<<(uint(e)%32)
aE=int32(*_u16(a,uint32(n+w)))
*_u16(a,uint32(c+U))=uint16(aE)
V=10
aF=int32(*_u16(a,uint32(o+w)))
*_u16(a,uint32(c+V))=uint16(aF)
W=12
aG=int32(*_u16(a,uint32(w+q)))
*_u16(a,uint32(c+W))=uint16(aG)
X=14
*_u16(a,uint32(c+X))=uint16(r)
aH=int32(*_i16(a,uint32(l)))
x=aH<<(uint(e)%32)
aI=int32(*_u16(a,uint32(n+x)))
*_u16(a,uint32(b))=uint16(aI)
aJ=int32(*_u16(a,uint32(o+x)))
*_u16(a,uint32(b+d))=uint16(aJ)
aK=int32(*_u16(a,uint32(x+q)))
*_u16(a,uint32(b+p))=uint16(aK)
*_u16(a,uint32(b+T))=uint16(r)
aL=int32(*_i16(a,uint32(l+d)))
y=aL<<(uint(e)%32)
aM=int32(*_u16(a,uint32(n+y)))
*_u16(a,uint32(b+U))=uint16(aM)
aN=int32(*_u16(a,uint32(o+y)))
*_u16(a,uint32(b+V))=uint16(aN)
aO=int32(*_u16(a,uint32(y+q)))
*_u16(a,uint32(b+W))=uint16(aO)
*_u16(a,uint32(b+X))=uint16(r)
Y=l+p
Z=c+v
aa=k+p
ab=b+v
ac=s+d
ad=t+d
ae=Q-e
if ae!=0{b=ab
c=Z
k=aa
l=Y
s=ac
t=ad
Q=ae
continue
}
break
break
}
g=ab
h=Z
af=aa
ag=Y
ah=ac
ai=ad
}else{g=H
h=I
af=G
ag=F
ah=C
ai=D
}
if O&1!=0{aP=int32(*_i16(a,uint32(ai)))
aQ=int32(*_i16(a,uint32(ah)))
aj=2
ak=aQ<<(uint(aj)%32)
aR= *_i32(a,uint32(N+ak))
i=1
al=f+aR<<(uint(i)%32)
aS=int32(*_i16(a,uint32(af)))
z=aS<<(uint(i)%32)
aT=int32(*_u16(a,uint32(al+z)))
*_u16(a,uint32(h))=uint16(aT)
aU= *_i32(a,uint32(ak+K))
am=aP<<(uint(aj)%32)
aV= *_i32(a,uint32(J+am))
an=f+(aU+aV)>>16<<(uint(i)%32)
aW=int32(*_u16(a,uint32(an+z)))
*_u16(a,uint32(h)+2)=uint16(aW)
aX= *_i32(a,uint32(am+L))
ao=f+aX<<(uint(i)%32)
aY=int32(*_u16(a,uint32(ao+z)))
*_u16(a,uint32(h)+4)=uint16(aY)
ap=4095
*_u16(a,uint32(h)+6)=uint16(ap)
aZ=int32(*_i16(a,uint32(ag)))
A=aZ<<(uint(i)%32)
a0=int32(*_u16(a,uint32(al+A)))
*_u16(a,uint32(g))=uint16(a0)
a1=int32(*_u16(a,uint32(A+an)))
*_u16(a,uint32(g)+2)=uint16(a1)
a2=int32(*_u16(a,uint32(ao+A)))
*_u16(a,uint32(g)+4)=uint16(a2)
*_u16(a,uint32(g)+6)=uint16(ap)
}else{}
return
}
func Fn30927(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,aD,o,R,u,aE,aF,k,v,aG,aH,S,e,w,aI,aJ int32
var aK,d,T,x,h,f,b,U,V,W,c,g,X,Y,Z,aa int32
var y,z,A,ab,p,q,ac,ad,ae,r,af,B,ag,C,ah,ai int32
var aj,ak,D,E,al,am,an,aL,F,G,ao,ap,aq,H,I,J int32
var i,j,ar,as,aM,at,au,aN,av,K,aO,aw,aP,L,ax,ay int32
var az,aA,N,O,P,s,Q,t,aB,aC,aQ,l int32
n=0
aD=m.G0
o=aD-16
m.G0=o
R= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1))=n
u= *_i32(a,uint32(l0)+32)
aE= *_i32(a,uint32(l0)+36)
if uint32(u)<uint32(aE){goto f
}
k=n
g:if k==0{goto h
}
if base.I32_extend8_s(k)<0{goto i
}
e=k
j:if l2!=0{goto k
}
l:w=0
aI=Fn30786(m,R,2,w,e,w,o+12)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
aK= *_i32(a,uint32(o)+12)
if aK!=0{l=w
goto a
}
d=aI
m:T= *_i32(a,uint32(l0)+32)
if e!=0{goto n
}
aB=T
o: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0)+32)=aB
l=d
a:m.G0=o+16
return l
f: *_i32(a,uint32(l0)+32)=u+1
aF=int32(*_u8(a,uint32(u)))
k=aF
goto g
h:l= -1
goto a
i:v= *_i32(a,uint32(l0)+32)
aG= *_i32(a,uint32(l0)+36)
if uint32(v)<uint32(aG){goto p
}
S=0
q:e=S|k<<8&32512
goto j
p: *_i32(a,uint32(l0)+32)=v+1
aH=int32(*_u8(a,uint32(v)))
S=aH
goto q
k:if uint32(e)<=uint32(l3){d=l2
goto m
}
goto l
c:return 0
b:aC=0
if l2==d{l=aC
goto a
}
Fn30730(m,R,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
l=aC
goto a
n:x= *_i32(a,uint32(l0)+36)
h=T
f=n
b=n
r:if uint32(x)<=uint32(h){goto b
}
U=int32(*_i8(a,uint32(h)))
V=U&127
W=e-b
if uint32(V)<uint32(W){goto s
}
c=W
t:g=h+1
if U<0{goto u
}
if uint32(x-g)<uint32(c){goto b
}
if c==0{N=g
O=f
P=b
goto d
}
ak=c&3
if ak==0{goto v
}
D=g
E=d+b<<1
al=f
am=ak
an=b
w:aL=int32(*_u8(a,uint32(D)))
F=al+aL
*_u16(a,uint32(E))=uint16(F)
G=1
ao=an+G
ap=D+G
aq=am-G
if aq!=0{D=ap
E=E+2
al=F
am=aq
an=ao
goto w
}
H=ap
I=F
J=ao
x:if 4<=uint32(c){goto y
}
az=H
aA=I
z:N=az
O=aA
P=b+c
d:s=N
Q=O
t=P
e:if uint32(t)<uint32(e){h=s
f=Q
b=t
goto r
}
aB=s
goto o
s:c=V+1
goto t
u:if uint32(x-g)<uint32(c<<1){goto b
}
if c==0{N=g
O=f
P=b
goto d
}
if c&1==0{goto A
}
X=1
Y=int32(*_u16(a,uint32(h)+1))
Z=8
aa=Y<<(uint(Z)%32)|int32(uint32(Y)>>(uint(Z)%32))+f
*_u16(a,uint32(d+b<<(uint(X)%32)))=uint16(aa)
y=h+3
z=aa
A=b+X
B:ab=b+c
if c==1{goto C
}
p=d+A<<1
q=y
ac=z
ad=b+c-A
D:ae=int32(*_u16(a,uint32(q)))
r=8
af=ae<<(uint(r)%32)|int32(uint32(ae)>>(uint(r)%32))+ac
*_u16(a,uint32(p))=uint16(af)
B=2
ag=int32(*_u16(a,uint32(q+B)))
C=ag<<(uint(r)%32)|int32(uint32(ag)>>(uint(r)%32))+af
*_u16(a,uint32(p+B))=uint16(C)
ah=4
ai=q+ah
aj=ad-B
if aj!=0{p=p+ah
q=ai
ac=C
ad=aj
goto D
}
s=ai
Q=C
t=ab
goto e
A:y=g
z=f
A=b
goto B
C:s=y
Q=z
t=ab
goto e
v:H=g
I=f
J=b
goto x
y:i=H
j=d+J<<1
ar=I
as=b+c-J
E:aM=int32(*_u8(a,uint32(i)))
at=ar+aM
*_u16(a,uint32(j))=uint16(at)
au=2
aN=int32(*_u8(a,uint32(i+1)))
av=at+aN
*_u16(a,uint32(j+au))=uint16(av)
K=4
aO=int32(*_u8(a,uint32(i+au)))
aw=av+aO
*_u16(a,uint32(j+K))=uint16(aw)
aP=int32(*_u8(a,uint32(i+3)))
L=aw+aP
*_u16(a,uint32(j+6))=uint16(L)
ax=i+K
ay=as-K
if ay!=0{i=ax
j=j+8
ar=L
as=ay
goto E
}
az=ax
aA=L
goto z
}
func Fn31717(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,aa,ab,ac,h,ad,ae,af,i,ag,ah,ai,w,aj,ak,al int32
var b,am,an,ao,x,y,c,l,z,n,ap,aq,ar,as,A,at int32
var B,f,o,d,C,p,q,r,s,D,t,E,u,F,G,H int32
var I,j,J,K,L,N,au,O,v,av,aw,ax,P,ay,az,aA int32
var aB,Q,aC,R,S,T,aD,U,aE,aF,aG,aH,V,aI,aJ,aK int32
var W,aL,aM,e,X,aN,aO,aP,Y,aQ,Z,g int32
k=0
aa=m.G0
ab=m.G4
if aa-ab<65536{goto d
}
ac=m.G0
h=ac-16
m.G0=h
ad= *_i32(a,uint32(l2))
if 0<ad{g=k
goto c
}
if 24<=uint32(l1){goto e
}
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae)+72)
i=m.T0[af].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+56)
w=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if i==w{goto f
}
ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(ak)+12)
b=m.T0[al].(func(*base.Module,int32)int32)(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if b==0{goto g
}
an=int32(*_u8(a,uint32(b)+140))
ao=an|16
*_u8(a,uint32(b)+140)=uint8(ao)
x=b+100
y=b+l1<<2+4
l=i
n=i
c=l
z=n
h:ap=int32(*_u8(a,uint32(b)+140))
if ap&8!=0{goto i
}
j: *_i32(a,uint32(y))=c
A=int32(*_u8(a,uint32(b)+124))
if A==127{goto k
}
v=A
l:av=v+1
*_u8(a,uint32(b)+124)=uint8(av)
*_u8(a,uint32(x+l1))=uint8(v)
aw=int32(*_u8(a,uint32(b)+140))
ax=aw&244
*_u8(a,uint32(b)+140)=uint8(ax)
P=0
ay= *_i32(a,uint32(l2))
if P<ay{e=P
goto b
}
az= *_i32(a,uint32(b))
aA= *_i32(a,uint32(az)+124)
m.T0[aA].(func(*base.Module,int32,int32))(m,b,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Q=0
aC= *_i32(a,uint32(l2))
if Q<aC{e=Q
goto b
}
R=int32(*_u8(a,uint32(b)+140))
if R&20==4{goto m
}
S= -12
n:T=S&R
aD=T|1
*_u8(a,uint32(b)+140)=uint8(aD)
U=0
aE= *_i32(a,uint32(l2))
if U<aE{e=U
goto b
}
if T&2==0{goto o
}
p:aM= *_i32(a,uint32(y))
e=aM
b:if e==c{goto q
}
X=z
r:aN= *_i32(a,uint32(b))
aO= *_i32(a,uint32(aN)+4)
m.T0[aO].(func(*base.Module,int32))(m,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Y=0
aQ= *_i32(a,uint32(l2))
if aQ<=Y{goto s
}
Z=Y
t:g=Z
c:m.G0=h+16
return g
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l2))=1
g=k
goto c
a:return 0
f:g=i
goto c
g: *_i32(a,uint32(l2))=7
g=k
goto c
i: *_i32(a,uint32(h)+12)=0
aq= *_i32(a,uint32(b))
ar= *_i32(a,uint32(aq)+128)
m.T0[ar].(func(*base.Module,int32,int32))(m,b,h+12)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto j
k:at=1
*_u8(a,uint32(b)+124)=uint8(at)
B=0
u:f=int32(*_i8(a,uint32(b)+124))
o=127
d=0
C= -1
v:p=b+d
q=int32(*_i8(a,uint32(p+102)))
r=int32(*_i8(a,uint32(p+101)))
s=int32(*_i8(a,uint32(p+100)))
D=base.B2i32(f<s)&base.B2i32(s<o)
if D!=0{goto w
}
t=o
x:E=base.B2i32(f<r)&base.B2i32(r<t)
if E!=0{goto y
}
u=t
z:F=base.B2i32(f<q)&base.B2i32(q<u)
if F!=0{goto A
}
G=u
B:if D!=0{goto C
}
H=C
D:if E!=0{goto E
}
I=H
F:if F!=0{goto G
}
j=I
H:J=d+3
if J!=24{o=G
d=J
C=j
goto v
}
if j<0{O=f
goto I
}
K=1
L=f+K
*_u8(a,uint32(b)+124)=uint8(L)
*_u8(a,uint32(j+x))=uint8(L)
N=B+K
if N!=24{B=N
goto u
}
au=int32(*_u8(a,uint32(b)+124))
O=au
I:v=O+1
goto l
w:t=s
goto x
y:u=r
goto z
A:G=q
goto B
C:H=d
goto D
E:I=d+1
goto F
G:j=d+2
goto H
m:S= -10
goto n
o:aF= *_i32(a,uint32(b))
aG= *_i32(a,uint32(aF)+128)
m.T0[aG].(func(*base.Module,int32,int32))(m,b,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
V=0
aI= *_i32(a,uint32(l2))
if V<aI{e=V
goto b
}
aJ=int32(*_u8(a,uint32(b)+140))
aK=aJ|6
*_u8(a,uint32(b)+140)=uint8(aK)
W=0
aL= *_i32(a,uint32(l2))
if W<aL{e=W
goto b
}
goto p
q:if w<c{l=c-1
n=c
c=l
z=n
goto h
}
X=c
goto r
s:Z=X
goto t
}
func Fn31923(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,aC,aD,aE,k,aF,C,D,E,F,aG,aH,aI,e,aJ,aK int32
var aL,c,aM,aN,aO,aP,aQ,h,l,G,aR,n,H,aS,I,q int32
var aT,r,J,K,aU,L,aV,aW,N,aX,O,g,f,P,aY,o int32
var Q,aZ,R,s,a0,t,S,T,a1,U,a2,a3,V,a4,W,a5 int32
var p,X,a6,Y,u,a7,v,Z,aa,a8,ab,a9,ba,ac,bb,ad int32
var ae,af,ag,ah,bc,bd,ai,aj,w,be,bf,ak,al,x,bg,am int32
var an,ao,ap,bh,bi,aq,ar,y,bj,bk,as,at,z,bl,au,av int32
var aw,ax,bm,bn,ay,az,A,bo,bp,aA,aB,B,bq,d,i,j int32
var br int32
b=0
aC=m.G0
aD=m.G4
if aC-aD<65536{goto k
}
aE=m.G0
m.G0=aE-32
k=Fn15043(m,l1,25842296,25838992,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto d
}
if k==0{j=b
goto b
}
C= *_i32(a,uint32(l0)+112)
if C==0{j=b
goto b
}
D= *_i32(a,uint32(k)+112)
if D==0{j=b
goto b
}
E=8
F=0
aG=Fn32440(m,C+E,D+E,F)
a=m.M
if aG==F{j=b
goto b
}
aH= *_i32(a,uint32(l0))
aI= *_i32(a,uint32(aH)+156)
e=m.T0[aI].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto d
}
aK= *_i32(a,uint32(k))
aL= *_i32(a,uint32(aK)+156)
c=m.T0[aL].(func(*base.Module,int32)int32)(m,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto d
}
if c==e{i=1
goto c
}
aN=int32(*_u8(a,uint32(e)+2424))
aO=int32(*_u8(a,uint32(c)+2424))
if aN!=aO{d=b
goto a
}
aP=int32(*_u8(a,uint32(e)+2425))
aQ=int32(*_u8(a,uint32(c)+2425))
if aP!=aQ{d=b
goto a
}
h=0
l:l=h+e
G=int32(*_u16(a,uint32(l+8)))
if G&1!=0{goto m
}
n=h+c
H=int32(*_u16(a,uint32(n+8)))
if H&1!=0{d=b
goto a
}
aS= *_i32(a,uint32(l+12))
I=base.I32_extend16_s(G)
if I<0{goto n
}
q=I>>5
o:aT= *_i32(a,uint32(n+12))
r=base.I32_extend16_s(H)
if r<0{goto p
}
J=r>>5
q:if q!=J{d=b
goto a
}
K=l+4
aU= *_i32(a,uint32(n+20))
if r&2!=0{goto r
}
L=aU
s:aV= *_i32(a,uint32(K)+16)
aW=int32(*_u16(a,uint32(K)+4))
if aW&2!=0{goto t
}
N=aV
u:aX=Fn37983(m,N,L,q<<1)
a=m.M
if base.B2i32(aX==0)==0{d=b
goto a
}
v:O=h- -64
if O!=1856{h=O
goto l
}
g=0
w:f=g+e
P=int32(*_u16(a,uint32(f+2044)))
if P&1!=0{goto x
}
o=g+c
Q=int32(*_u16(a,uint32(o+2044)))
if Q&1!=0{d=b
goto a
}
aZ= *_i32(a,uint32(f+2048))
R=base.I32_extend16_s(P)
if R<0{goto y
}
s=R>>5
z:a0= *_i32(a,uint32(o+2048))
t=base.I32_extend16_s(Q)
if t<0{goto A
}
S=t>>5
B:if s!=S{d=b
goto a
}
T=f+2040
a1= *_i32(a,uint32(o+2056))
if t&2!=0{goto C
}
U=a1
D:a2= *_i32(a,uint32(T)+16)
a3=int32(*_u16(a,uint32(T)+4))
if a3&2!=0{goto E
}
V=a2
F:a4=Fn37983(m,V,U,s<<1)
a=m.M
if base.B2i32(a4==0)==0{d=b
goto a
}
G:W=int32(*_u16(a,uint32(f+2236)))
if W&1!=0{goto H
}
p=g+c
X=int32(*_u16(a,uint32(p+2236)))
if X&1!=0{d=b
goto a
}
a6= *_i32(a,uint32(f+2240))
Y=base.I32_extend16_s(W)
if Y<0{goto I
}
u=Y>>5
J:a7= *_i32(a,uint32(p+2240))
v=base.I32_extend16_s(X)
if v<0{goto K
}
Z=v>>5
L:if u!=Z{d=b
goto a
}
aa=f+2232
a8= *_i32(a,uint32(p+2248))
if v&2!=0{goto M
}
ab=a8
N:a9= *_i32(a,uint32(aa)+16)
ba=int32(*_u16(a,uint32(aa)+4))
if ba&2!=0{goto O
}
ac=a9
P:bb=Fn37983(m,ac,ab,u<<1)
a=m.M
if base.B2i32(bb==0)==0{d=b
goto a
}
Q:ad=g- -64
if ad!=192{g=ad
goto w
}
ae=1928
af=e+ae
ag=c+ae
ah=9844351
bc=int32(*_u8(a,uint32(ag)+4))
switch bc{case 0:w=ah
goto e
case 1:goto R
case 2:goto S
default:}
T:base.Wasm_trap_unreachable()
for{}
k:base.Wasm_trap_unreachable()
for{}
U:br=m.G0
m.G0=br+32
return j
b:goto U
d:return 0
c:j=i
goto b
a:i=d
goto c
m:aR=int32(*_u16(a,uint32(h+c+8)))
if aR&1!=0{goto v
}
i=0
goto c
n:q=aS
goto o
p:J=aT
goto q
r:L=n+10
goto s
t:N=l+10
goto u
x:aY=int32(*_u16(a,uint32(g+c+2044)))
if aY&1!=0{goto G
}
i=0
goto c
y:s=aZ
goto z
A:S=a0
goto B
C:U=o+2046
goto D
E:V=f+2046
goto F
H:a5=int32(*_u16(a,uint32(g+c+2236)))
if a5&1!=0{goto Q
}
i=0
goto c
I:u=a6
goto J
K:Z=a7
goto L
M:ab=p+2238
goto N
O:ac=f+2238
goto P
V:if base.B2i32(bg==0)==0{d=b
goto a
}
am=1964
an=e+am
ao=c+am
ap=9844351
bh=int32(*_u8(a,uint32(ao)+4))
switch bh{case 0:y=ap
goto f
case 1:goto W
case 2:goto X
default:}
Y:base.Wasm_trap_unreachable()
for{}
g:bg=Fn37990(m,w,x)
a=m.M
goto V
Z:x=e+1947
goto g
e:be=int32(*_u8(a,uint32(af)+4))
switch be{case 0:x=ah
goto g
case 1:goto Z
case 2:goto aa
default:goto T
}
R:w=c+1947
goto e
S:bd= *_i32(a,uint32(ag)+28)
ai= *_i32(a,uint32(bd)+4)
if ai!=0{goto ab
}
aj=9844351
ac:w=aj
goto e
ab:aj=ai
goto ac
aa:bf= *_i32(a,uint32(af)+28)
ak= *_i32(a,uint32(bf)+4)
if ak!=0{goto ad
}
al=9844351
ae:x=al
goto g
ad:al=ak
goto ae
af:if base.B2i32(bl==0)==0{d=b
goto a
}
au=2000
av=e+au
aw=c+au
ax=9844351
bm=int32(*_u8(a,uint32(aw)+4))
switch bm{case 0:A=ax
goto h
case 1:goto ag
case 2:goto ah
default:}
ai:base.Wasm_trap_unreachable()
for{}
i:bl=Fn37990(m,y,z)
a=m.M
goto af
aj:z=e+1983
goto i
f:bj=int32(*_u8(a,uint32(an)+4))
switch bj{case 0:z=ap
goto i
case 1:goto aj
case 2:goto ak
default:goto Y
}
W:y=c+1983
goto f
X:bi= *_i32(a,uint32(ao)+28)
aq= *_i32(a,uint32(bi)+4)
if aq!=0{goto al
}
ar=9844351
am:y=ar
goto f
al:ar=aq
goto am
ak:bk= *_i32(a,uint32(an)+28)
as= *_i32(a,uint32(bk)+4)
if as!=0{goto an
}
at=9844351
ao:z=at
goto i
an:at=as
goto ao
ap:d=base.B2i32(bq==0)
goto a
j:bq=Fn37990(m,A,B)
a=m.M
goto ap
aq:B=e+2019
goto j
h:bo=int32(*_u8(a,uint32(av)+4))
switch bo{case 0:B=ax
goto j
case 1:goto aq
case 2:goto ar
default:goto ai
}
ag:A=c+2019
goto h
ah:bn= *_i32(a,uint32(aw)+28)
ay= *_i32(a,uint32(bn)+4)
if ay!=0{goto as
}
az=9844351
at:A=az
goto h
as:az=ay
goto at
ar:bp= *_i32(a,uint32(av)+28)
aA= *_i32(a,uint32(bp)+4)
if aA!=0{goto au
}
aB=9844351
av:B=aB
goto j
au:aB=aA
goto av
}
func Fn32375(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,p,b,z,q,A,h,B,ai,C,r,s,c,D,i int32
var E,aj,F,ak,j,al,am,G,H,I,an,J,K,f,t,u int32
var k,L,N,g,l,O,P,Q,R,ao,ap,S,T,aq,ar,U int32
var v,V,W,w,X,Y,Z,aa,ab,ac,as,at,ad,ae,x,n int32
var au,af,y,o,av,ag,ah,aw int32
d=int32(*_i16(a,uint32(l0)+2))
e=int32(*_i16(a,uint32(l1)+2))
if e<d{goto e
}
J=e
K=d
f:f=int32(*_i16(a,uint32(l1)))
if f<=0{goto a
}
t=base.I32_extend16_s(K)
u=base.I32_extend16_s(J)
k=0
if f!=1{goto g
}
X=k
Y=k
h:Z=2
aa=Y<<(uint(Z)%32)
ab=4
ac=aa+(l0+(u-t)<<(uint(Z)%32)+ab)
as= *_i32(a,uint32(ac))
at= *_i32(a,uint32(l1+ab+aa))
ad=as-(X+at)
*_i32(a,uint32(ac))=ad&268435455
ae=ad
i:if 0<=ae{goto a
}
x=2
n=u<<(uint(x)%32)+f<<(uint(x)%32)-t<<(uint(x)%32)+l0+4
j:au= *_i32(a,uint32(n))
af=au-1
*_i32(a,uint32(n))=af&268435455
if af<0{n=n+4
goto j
}
a:y=int32(*_i16(a,uint32(l0)))
if 0<y{goto k
}
if y!=0{goto b
}
c:aw=0
*_u16(a,uint32(l0)+2)=uint16(aw)
b:return
l:base.Wasm_trap_unreachable()
for{}
e:p=d-e
b=int32(*_i16(a,uint32(l0)))
z=p+b
if 128<z{goto l
}
if b<=0{goto d
}
if b&3==0{goto m
}
q=2
A=b&3
h=l0+b<<(uint(q)%32)
B=A
n:ai= *_i32(a,uint32(h))
*_i32(a,uint32(h+(d<<(uint(q)%32)-e<<(uint(q)%32))))=ai
C=B-1
if C!=0{h=h-4
B=C
goto n
}
r=b-A
o:if uint32(b)<4{goto d
}
s=2
c=r<<(uint(s)%32)+l0-12
D=r+4
p:i=c+(d<<(uint(s)%32)-e<<(uint(s)%32))
E=12
aj= *_i32(a,uint32(c+E))
*_i32(a,uint32(i+E))=aj
F=8
ak= *_i32(a,uint32(c+F))
*_i32(a,uint32(i+F))=ak
j=4
al= *_i32(a,uint32(c+j))
*_i32(a,uint32(i+j))=al
am= *_i32(a,uint32(c))
*_i32(a,uint32(i))=am
G=D-j
if j<G{c=c-16
D=G
goto p
}
d:H=p<<2
if H!=0{goto q
}
r:I=d-p
*_u16(a,uint32(l0)+2)=uint16(I)
*_u16(a,uint32(l0))=uint16(z)
an=int32(*_u16(a,uint32(l1)+2))
J=an
K=I
goto f
m:r=b
goto o
q:base.MemoryFill(m,l0+4,int32(0),H)
goto r
g:L=2
N=8
g=u<<(uint(L)%32)-t<<(uint(L)%32)+l0+N
l=l1+N
O=k
P=k
s:Q=4
R=g-Q
ao= *_i32(a,uint32(R))
ap= *_i32(a,uint32(l-Q))
S=ao-(O+ap)
T=268435455
*_i32(a,uint32(R))=S&T
aq= *_i32(a,uint32(g))
ar= *_i32(a,uint32(l))
U=31
v=aq-(ar+int32(uint32(S)>>(uint(U)%32)))
*_i32(a,uint32(g))=v&T
V=int32(uint32(v)>>(uint(U)%32))
W=8
w=P+2
if f&32766!=w{g=g+W
l=l+W
O=V
P=w
goto s
}
if f&1==0{ae=v
goto i
}
X=V
Y=w
goto h
k:o=y
t:av= *_i32(a,uint32(l0+o&65535<<2))
if av!=0{goto b
}
ag=1
ah=o-ag
*_u16(a,uint32(l0))=uint16(ah)
if ag<base.I32_extend16_s(o){o=ah
goto t
}
goto c
goto c
}
func Fn32491(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,an,ao,ap,b,B,aq,ar,as,at,C,n,au,av,D,aw int32
var ax,ay,az,E,F,k,G,aA,g,H,o,aB,aC,aD,aE,I int32
var J,aF,aG,p,K,h,L,aH,d,q,r,aI,i,aJ,N,O int32
var aK,P,Q,aL,aM,s,R,S,t,aN,l,T,c,aO,aP,u int32
var U,aQ,V,aR,v,w,W,x,X,Y,aS,aT,aU,aV,aW,y int32
var Z,aa,aX,ab,ac,aY,aZ,a0,a1,ad,a2,ae,a3,a4,af,ag int32
var a5,e,a6 int32
var ah,ai,aj,ak,al,am,z,A,a7,j,a8,a9,ba,bb,bc int64
_,_=aL,a0
f=0
an=m.G0
ao=m.G4
if an-ao<65536{goto g
}
ap=m.G0
b=ap-80
m.G0=b
B= *_i32(a,uint32(l0)+8)
aq= *_i32(a,uint32(B))
ar= *_i32(a,uint32(aq)+8)
m.T0[ar].(func(*base.Module,int32,int32,int32,int32))(m,B,l1,l2,l3)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l3))
if at<=0{goto h
}
i:m.G0=b+80
return
g:base.Wasm_trap_unreachable()
for{}
a:return
h:C=l2+96
n=l0+124
au= *_i32(a,uint32(l1)+12)
if au==0{goto j
}
D=Fn32695(m,C,l1,l0+124,l3)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l1)+12)
if ax==0{goto k
}
ay= *_i32(a,uint32(l1)+8)
az= *_i32(a,uint32(l1)+12)
E=ay+az-1
l:F=D
k=E-D
m:G= *_i32(a,uint32(l0)+4)
aA=m.G0
g=aA+ -64
m.G0=g
if k<0{c=f
goto d
}
H=int32(*_i8(a,uint32(n)+697))
if k<H{goto n
}
o=H
o:aB= *_i32(a,uint32(l1))
aC= *_i32(a,uint32(aB)+20)
aD=m.T0[aC].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto e
}
ah=0
I=17
J= *_i32(a,uint32(l1)+12)
aF= *_i32(a,uint32(l1)+8)
aG= *_i32(a,uint32(l1)+44)
p=aF+aG
K=J+p-1
if I<=K{goto p
}
h=K
q:if 0<=h{goto r
}
z=ah
s:aJ=int32(*_u8(a,uint32(l1)+16))
if aJ&1!=0{goto t
}
A=z
u:if 1<uint64(A){goto e
}
if base.I32_wrap_i64(A)==1{goto v
}
N=28
w:O= *_i32(a,uint32(N+n+o<<5))
if O!=0{c=O
goto d
}
e:if G!=0{goto x
}
s=5
y:R=5
S=n+o<<(uint(R)%32)
t= *_i32(a,uint32(S+4+s<<2))
if s==R{l=t
goto f
}
if t!=0{l=t
goto f
}
aN= *_i32(a,uint32(S+24))
l=aN
f:if l!=25856270{goto z
}
T=0
A:c=T
d:m.G0=g- -64
if c==0{goto b
}
aO=int32(*_u8(a,uint32(l0)+1236))
if aO!=0{goto B
}
aV=2
*_u16(a,uint32(b)+12)=uint16(aV)
*_i32(a,uint32(b)+8)=26254004
aW=int32(*_u16(a,uint32(c)))
if aW!=0{goto C
}
ab=f
D:ac=l0+824
*_i32(a,uint32(b)+76)=ab
*_i32(a,uint32(b)+72)=c
a7= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b))=a7
Fn35561(m,b+8,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn32663(m,b+8,ac,l3)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=Fn35521(m,b+8)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
ad= *_i32(a,uint32(l0)+1232)
a2=44
*_u8(a,uint32(ad)+20)=uint8(a2)
*_i32(a,uint32(ad)+16)=ac
ae= *_i32(a,uint32(l0)+1232)
a3=Fn32424(m,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(ae)+256)=8
*_i32(a,uint32(ae)+252)=a3
af= *_i32(a,uint32(l0)+1232)
if af!=0{goto E
}
ag=0
F: *_i32(a,uint32(l2)+184)=ag
b:a5= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l1)+44)=a5+(0-F)
e=b+8
j=0
*_i64(a,uint32(e)+32)=j
*_i64(a,uint32(e)+24)=j
*_i64(a,uint32(e)+16)=j
*_i64(a,uint32(e)+8)=j
*_i64(a,uint32(e))=j
a6=1
*_u8(a,uint32(e)+36)=uint8(a6)
a8= *_i64(a,uint32(b)+37)
*_i64(a,uint32(l2)+125)=a8
a9= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l2)+120)=a9
ba= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l2)+112)=ba
bb= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l2)+104)=bb
bc= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2)+96)=bc
goto i
j:Fn32696(m,C,l1,l3)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
F=f
k=0
goto m
k:E=0
goto l
n:o=k
goto o
p:h=I
goto q
r:L=2
ai= *_i64(a,uint32(l1)+48)
aH=int32(*_u8(a,uint32(l1)+56))
d=h-p
aj=ah
q=h<<(uint(L)%32)-p<<(uint(L)%32)
ak=base.I64_extend_i32_u(h)+1
G:if aH&1!=0{goto H
}
if 15<uint32(d){i=0
goto c
}
i=base.I32_wrap_i64(int64(uint64(ai)>>(uint(base.I64_extend_i32_u(q))%64)))&15
c:al=base.I64_extend8_s(base.I64_extend_i32_u(i))+aj*10
am=ak-1
if 0<am{d=d-1
aj=al
q=q-4
ak=am
goto G
}
z=al
goto s
H:r=0
if d<r{i=r
goto c
}
if J<=d{i=r
goto c
}
aI=int32(*_u8(a,uint32(d+base.I32_wrap_i64(ai))))
i=aI
goto c
t:A=0-z
goto u
v:N=32
goto w
x:Fn33117(m,g,G,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
P=Fn33534(m,g)
a=m.M
if P<0{goto I
}
Q=P
J:aL=Fn35521(m,g)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
s=Q
goto y
I:Q=5
goto J
z:T=l
goto A
B:aP= *_i32(a,uint32(l0)+120)
if aP<=0{goto b
}
u=0
U=f
K:aQ= *_i32(a,uint32(l0)+12)
V=aQ+u
aR= *_i32(a,uint32(V+4))
v=c
w=aR
L:W=int32(*_u16(a,uint32(w)))
x=int32(*_u16(a,uint32(v)))
if x==0{goto M
}
X=2
if W==x{v=v+X
w=w+X
goto L
}
M:if x-W!=0{goto N
}
aT= *_i32(a,uint32(V))
Fn32639(m,aT,l2,l1,l3)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
N:Y=U+1
aS= *_i32(a,uint32(l0)+120)
if Y<aS{u=u+8
U=Y
goto K
}
goto b
C:y=c+2
Z=f
O:aa=Z+1
aX=int32(*_u16(a,uint32(y)))
if aX!=0{y=y+2
Z=aa
goto O
}
ab=aa
goto D
E:ag=af+4
goto F
}
func Fn33001(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 float64,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var g,ak,c,b,al,am,B,an,ao,C,D,E,o,ap,aq,h int32
var ar,F,p,i,as,at,au,e,q,G,H,I,av,J,aw,j int32
var ax,ay,az,r,f,K,L,aA,N,aB,s,O,t,u,v,w int32
var P,aC,k,aD,aE,Q,R,S,l,aF,aG,aH,aI,aJ,d,aK int32
var aL,aM,x,aN,T,U,V,W,X,Y,Z,aa,ab,ac,aO,aP int32
var aQ int32
var ad,ae float64
var af,y,n,ag,ah,z,ai,aj,A int64
_,_,_,_,_,_,_=as,ax,aD,aF,aH,aK,aP
g=0
ak=m.G0
c=ak-176
m.G0=c
*_i32(a,uint32(c)+172)=g
b=Fn35514(m,c+108,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=int32(*_u8(a,uint32(l0)+32))
if am!=0{goto f
}
d=g
ae=l3
g:aK=Fn32984(m,l0,b,l2,ae,l4,0,l6,l7,l8)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=int32(*_u8(a,uint32(l0)+32))
if aM!=0{goto h
}
i:aP=Fn35521(m,b)
a=m.M
aQ=m.ExcPending
if aQ==0{m.G0=c+176
return 1
}
a:return 0
f: *_i64(a,uint32(c)+100)= -4294967295
*_i32(a,uint32(c)+96)=25935596
B=Fn32037(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+8)
C=int32(*_i16(a,uint32(b)+4))
if C<0{goto j
}
D=C>>5
k:if D<=0{k=g
goto b
}
E=b+6
o=g
l: *_i32(a,uint32(c)+100)=0
ap= *_i32(a,uint32(l0)+8)
Fn32972(m,ap,b,c+96,float64(1),l6,l7,B)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
h= *_i32(a,uint32(c)+100)
if h==0{k=o
goto b
}
ar= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=ar+h
if h==2147483647{goto m
}
i=0
as=Fn35518(m,b,i,h,i,i,i)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=int32(*_u16(a,uint32(b)+4))
e=au
n:q= *_i32(a,uint32(b)+8)
G=base.I32_extend16_s(e)
H=G>>5
if G<0{goto o
}
I=H
p:if I<=0{t=e
u=H
v=q
goto c
}
av= *_i32(a,uint32(b)+16)
if e&2!=0{goto q
}
J=av
r:aw=int32(*_u16(a,uint32(J)))
if aw==32{goto d
}
s=e
O=q
s:t=s
u=base.I32_extend16_s(s)>>5
v=O
c:w=o+1
if base.I32_extend16_s(t)<0{goto t
}
P=u
u:if P<=0{k=w
goto b
}
aC= *_i32(a,uint32(c)+100)
if aC!=0{o=w
goto l
}
k=w
b:aD=Fn35527(m,b,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Q= *_i32(a,uint32(l2)+4)
if Q==2147483647{goto v
}
l=0
aF=Fn35518(m,b,l,Q,l,l,l)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
w: *_i32(a,uint32(l2)+4)=0
aH=Fn32044(m,B)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=int32(*_u8(a,uint32(l0)+32))
if aJ!=0{goto x
}
ad=l3
y:d=k
ae=ad
goto g
j:D=ao
goto k
m:F=int32(*_u16(a,uint32(b)+4))
if F&1!=0{goto z
}
p=F&30
A: *_u16(a,uint32(b)+4)=uint16(p)
e=p
goto n
z:p=2
goto A
o:I=q
goto p
q:J=E
goto r
d:j=0
ax=Fn35518(m,b,j,1,j,j,j)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=az+1
r= *_i32(a,uint32(b)+8)
f=int32(*_i16(a,uint32(b)+4))
K=f>>5
if f<0{goto B
}
L=K
C:if L<=0{t=f
u=K
v=r
goto c
}
aA= *_i32(a,uint32(b)+16)
if f&2!=0{goto D
}
N=aA
E:aB=int32(*_u16(a,uint32(N)))
if aB==32{goto d
}
s=f
O=r
goto s
B:L=r
goto C
D:N=E
goto E
t:P=v
goto u
v:R=int32(*_u16(a,uint32(b)+4))
if R&1!=0{goto F
}
S=R&30
G: *_u16(a,uint32(b)+4)=uint16(S)
goto w
F:S=2
goto G
x:ad=float64(1)
goto y
h:x=Fn32047(m,l8,c+172)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if x<=0{goto H
}
af=1
I:y=af*10
if uint64(y)<=uint64(base.I64_extend_i32_s(x)){af=y
goto I
}
n=y
J:if d<=0{A=n
goto e
}
T=d&7
if T==0{goto K
}
U=T
V=d
ag=n
L:W=1
X=V-W
ah=ag*10
Y=U-W
if Y!=0{U=Y
V=X
ag=ah
goto L
}
Z=X
z=ah
M:if uint32(d)<8{A=z
goto e
}
aa=Z+8
ai=z
N:aj=ai*100000000
ab=8
ac=aa-ab
if ab<ac{aa=ac
ai=aj
goto N
}
A=aj
e:Fn32050(m,l8,base.F64_div(base.F64_convert_i32_s(x),base.F64_convert_i64_u(A)))
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto i
H:n=1
goto J
K:Z=d
z=n
goto M
}
func Fn33643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,T,b,U,V,W,X,Y,t,Z,u,v,aa,w,k,l int32
var ab,x,f,n,y,ac,g,ad,o,h,p,z,A,B,i,ae int32
var C,af,D,E,ag,ah,F,ai,aj,ak,al,G,am,H,an,I int32
var q,ao,r,J,ap,K,aq,ar,L,as,N,at,au,av,aw,ax int32
var ay,O,az,aA,aB,aC,aD,aE,aF,P,aG,aH,aI,aJ,aK,aL int32
var Q,aM,aN,aO,c,aP,aQ,e,aR,aS,aT,aU,aV,aW,j,aX int32
var aY,R,aZ,d,a0,a1,a2,a3,a4,a5,S int32
var a6 int64
_,_,_,_,_,_,_,_,_,_=ak,av,ax,aB,aE,aI,aK,a0,a2,a4
s=l3
T=m.G0
b=T-208
m.G0=b
U=Fn33584(m,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+196)=U
W=Fn34203(m,l2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_u8(a,uint32(b)+204)=uint8(s)
*_i32(a,uint32(b)+200)=W
Y= *_i32(a,uint32(l0)+48)
t=Fn35250(m,Y,b+196)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if t==0{goto e
}
S=t
f:m.G0=b+208
return S
a:return 0
e:u=2
*_u16(a,uint32(b)+136)=uint16(u)
v=26254004
*_i32(a,uint32(b)+132)=v
*_u16(a,uint32(b)+72)=uint16(u)
*_i32(a,uint32(b)+68)=v
Fn34198(m,l1,b+68,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
w=int32(*_u16(a,uint32(b)+72))
if 32<=uint32(w){goto g
}
O= *_i32(a,uint32(l0)+40)
az= *_i32(a,uint32(O))
aA= *_i32(a,uint32(az)+44)
aB=m.T0[aA].(func(*base.Module,int32,int32,int32)int32)(m,O,l1,b+132)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=int32(*_u16(a,uint32(b)+136))
if 31<uint32(aD){goto d
}
aE=Fn35515(m,b+132,l1,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
d:Q=0
*_i32(a,uint32(b)+64)=Q
aM=2
*_u16(a,uint32(b)+4)=uint16(aM)
*_i32(a,uint32(b))=26254004
Fn34831(m,l0+120,b+132,l4,b,b- -64)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(b)+64)
if 0<aO{d=Q
goto b
}
c=Fn33688(m,l0+192,b,b- -64)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(b)+64)
if 0<aQ{d=c
goto b
}
e=Fn34278(m,12)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if e==0{d=c
goto b
}
a6= *_i64(a,uint32(b)+196)
*_i64(a,uint32(e))=a6
aS=int32(*_u8(a,uint32(b)+204))
*_u8(a,uint32(e)+8)=uint8(aS)
aT= *_i32(a,uint32(l0)+48)
Fn35252(m,aT,e,c,b- -64)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(b)+64)
if 0<aV{goto h
}
j=Fn34278(m,8)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if j==0{d=c
goto b
}
aY= *_i32(a,uint32(b)+196)
*_i32(a,uint32(j)+4)=aY
if s!=0{goto i
}
R=4
j: *_i32(a,uint32(j))=R
Fn33687(m,l0+200,c,j,b- -64)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
d=c
b:a0=Fn35521(m,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=Fn35521(m,b+68)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=Fn35521(m,b+132)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
S=d
goto f
c:P= *_i32(a,uint32(l0)+40)
aG= *_i32(a,uint32(P))
aH= *_i32(a,uint32(aG)+44)
aI=m.T0[aH].(func(*base.Module,int32,int32,int32)int32)(m,P,l1,b+132)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn35521(m,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto d
g:k=b+68
l=0
ab= *_i32(a,uint32(b)+76)
x=base.I32_extend16_s(w)
if x<l{goto k
}
f=x>>5
l:n=b- -64
y=4
ac=m.G0
g=ac-16
m.G0=g
if n==0{D=0
goto m
}
ad= *_i32(a,uint32(k)+8)
o=int32(*_i16(a,uint32(k)+4))
if o<0{goto n
}
h=o>>5
o:if l<h{goto p
}
p=h
q:z=h-p
if f<z{goto r
}
A=z
s:B=0
if B<=f{goto t
}
i=B
u:if i<=y{goto v
}
w: *_i32(a,uint32(g)+12)=0
af=Fn35781(m,n,y,i,g+12)
a=m.M
D=af
m:m.G0=g+16
E=b- -64
ag=0
*_u8(a,uint32(D+E))=uint8(ag)
*_i32(a,uint32(b))=26254004
ah=2
*_u16(a,uint32(b)+4)=uint16(ah)
F= *_i32(a,uint32(l0)+40)
ai= *_i32(a,uint32(F))
aj= *_i32(a,uint32(ai)+32)
ak=m.T0[aj].(func(*base.Module,int32,int32,int32,int32)int32)(m,F,l2,E,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
G=int32(*_u16(a,uint32(l1)+4))
if G&1!=0{goto x
}
H=int32(*_u16(a,uint32(b)+4))
if H&1!=0{goto c
}
an= *_i32(a,uint32(l1)+8)
I=base.I32_extend16_s(G)
if I<0{goto y
}
q=I>>5
z:ao= *_i32(a,uint32(b)+8)
r=base.I32_extend16_s(H)
if r<0{goto A
}
J=r>>5
B:if q!=J{goto c
}
ap= *_i32(a,uint32(b)+16)
if r&2!=0{goto C
}
K=ap
D:aq= *_i32(a,uint32(l1)+16)
ar=int32(*_u16(a,uint32(l1)+4))
if ar&2!=0{goto E
}
L=aq
F:as=Fn37983(m,L,K,q<<1)
a=m.M
if base.B2i32(as==0)==0{goto c
}
G:N= *_i32(a,uint32(l0)+188)
at= *_i32(a,uint32(N))
au= *_i32(a,uint32(at)+44)
av=m.T0[au].(func(*base.Module,int32,int32,int32)int32)(m,N,b- -64,b+132)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn35521(m,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto d
k:f=ab
goto l
n:h=ad
goto o
p:p=l
goto q
r:A=f
goto s
t:i=A
goto u
v:ae= *_i32(a,uint32(k)+16)
if o&2!=0{goto H
}
C=ae
I:Fn35272(m,p<<1+C,n,i)
a=m.M
goto w
H:C=b+74
goto I
x:am=int32(*_u16(a,uint32(b)+4))
if am&1!=0{goto G
}
goto c
y:q=an
goto z
A:J=ao
goto B
C:K=b+6
goto D
E:L=l1+6
goto F
h:Fn34280(m,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
d=c
goto b
i:R=2
goto j
}
func Fn33857(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Z,b,g,aa,ab,ac,ad,ae,d,t,af,ag,ah,ai,u,aj int32
var v,h,ak,al,w,x,am,y,i,an,ao,z,c,A,B,C int32
var D,j,ap,E,aq,ar,k,F,e,as,at,au,G,H,I,J int32
var l,av,K,aw,ax,n,L,ay,az,aA,f,aB,aC,N,O,P int32
var Q,o,aD,R,aE,aF,p,S,aG,aH,aI,aJ,aK,T,U,V int32
var W,q,aL,X,aM,aN,r,Y,aO,aP,aQ,s int32
Z=m.G0
b=Z-224
m.G0=b
g=2
aa= *_i32(a,uint32(l0))
if aa!=g{goto f
}
g: *_i32(a,uint32(l3))=65804
s=g
c:m.G0=b+224
return s
h:Fn33856(m,b+160,l0,l2,l3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn33856(m,b+96,l1,l2,l3)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l3))
if 0<ae{f=g
goto d
}
d=0
*_u8(a,uint32(b)+60)=uint8(d)
t=8
*_i32(a,uint32(b)+56)=t
*_i32(a,uint32(b)+48)=d
*_i32(a,uint32(b)+52)=b- -64
*_u8(a,uint32(b)+12)=uint8(d)
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(b)+4)=b+16
*_i32(a,uint32(b))=d
Fn33858(m,b+48,b+160,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn33858(m,b,b+160,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn33858(m,b+48,b+96,-1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn33858(m,b,b+96,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
u= *_i32(a,uint32(b)+48)
if u<=0{c=1
goto b
}
aj= *_i32(a,uint32(b)+52)
v=u
h=aj
i:ak= *_i32(a,uint32(h))
al= *_i32(a,uint32(ak)+4)
if al!=0{goto j
}
w=v-1
if w!=0{v=w
h=h+4
goto i
}
c=1
b:A= *_i32(a,uint32(b))
if A<=0{e=c
goto e
}
B=0
C=B
D=A
j=B
k:ap= *_i32(a,uint32(b)+4)
E= *_i32(a,uint32(ap+j))
if E!=0{goto l
}
k=D
m:F=C+1
if F<k{C=F
D=k
j=j+4
goto k
}
e=c
e:as=int32(*_u8(a,uint32(b)+12))
if as!=0{goto n
}
o:G= *_i32(a,uint32(b)+48)
if 0<G{goto p
}
q:ay=int32(*_u8(a,uint32(b)+60))
if ay==0{f=e
goto d
}
az= *_i32(a,uint32(b)+52)
Fn34280(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
f=e
d:aB= *_i32(a,uint32(b)+148)
Fn33742(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
N= *_i32(a,uint32(b)+100)
if 0<N{goto r
}
s:aG=int32(*_u8(a,uint32(b)+112))
if aG!=0{goto t
}
u:aJ= *_i32(a,uint32(b)+212)
Fn33742(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
T= *_i32(a,uint32(b)+164)
if 0<T{goto v
}
w:aO=int32(*_u8(a,uint32(b)+176))
if aO==0{s=f
goto c
}
aP= *_i32(a,uint32(b)+168)
Fn34280(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
s=f
goto c
f:ab= *_i32(a,uint32(l1))
if ab!=2{goto h
}
goto g
a:return 0
j:x= *_i32(a,uint32(b))
if x<=0{goto x
}
am= *_i32(a,uint32(b)+4)
y=x
i=am
y:an= *_i32(a,uint32(i))
ao= *_i32(a,uint32(an)+4)
if ao!=0{goto z
}
z=y-1
if z!=0{y=z
i=i+4
goto y
}
c=0
goto b
x:e=0
goto e
z:c=2
goto b
l:Fn33742(m,E)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(b))
k=ar
goto m
n:at= *_i32(a,uint32(b)+4)
Fn34280(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto o
p:H=0
I=H
J=G
l=H
A:av= *_i32(a,uint32(b)+52)
K= *_i32(a,uint32(av+l))
if K!=0{goto B
}
n=J
C:L=I+1
if L<n{I=L
J=n
l=l+4
goto A
}
goto q
B:Fn33742(m,K)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b)+48)
n=ax
goto C
r:O=0
P=O
Q=N
o=O
D:aD= *_i32(a,uint32(b)+104)
R= *_i32(a,uint32(aD+o))
if R!=0{goto E
}
p=Q
F:S=P+1
if S<p{P=S
Q=p
o=o+4
goto D
}
goto s
E:Fn33742(m,R)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(b)+100)
p=aF
goto F
t:aH= *_i32(a,uint32(b)+104)
Fn34280(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto u
v:U=0
V=U
W=T
q=U
G:aL= *_i32(a,uint32(b)+168)
X= *_i32(a,uint32(aL+q))
if X!=0{goto H
}
r=W
I:Y=V+1
if Y<r{V=Y
W=r
q=q+4
goto G
}
goto w
H:Fn33742(m,X)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(b)+164)
r=aN
goto I
}
func Fn33965(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,b,d,e,J,j,K,k,L,l,n,N,O,P,Q,R int32
var S,T,U,V,W,o,p,X,q,r,Y,Z,aa,ab,ac,s int32
var t,u,v,w,ad,x,y,ae,af,ag,z,A,ah,ai,aj,B int32
var ak,C,D,al,am,an,ao,E,ap,F,G,aq,ar,as,H,f int32
var g,at,au,av,aw,ax,ay,c,az,h,i,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=Q,S,V,ae,al,an,aq,at,av,ax,aA,aC,aE,aG,aI
I=m.G0
b=I-272
m.G0=b
d=2
*_u16(a,uint32(b)+208)=uint16(d)
e=26254004
*_i32(a,uint32(b)+204)=e
*_u16(a,uint32(b)+144)=uint16(d)
*_i32(a,uint32(b)+140)=e
*_u16(a,uint32(b)+80)=uint16(d)
*_i32(a,uint32(b)+76)=e
if l0!=0{goto c
}
d:c=Fn34278(m,196)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if c!=0{goto e
}
b:aE=Fn35521(m,b+76)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=Fn35521(m,b+140)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=Fn35521(m,b+204)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
m.G0=b+272
return c
c:J=2
*_u16(a,uint32(b)+16)=uint16(J)
*_i32(a,uint32(b)+12)=26254004
if l1==0{goto f
}
p=0
X= *_i32(a,uint32(l0)+76)
q=int32(*_i16(a,uint32(l0)+72))
if q<p{goto g
}
r=q>>5
h:Y=Fn35560(m,b+12,l0+68,p,r)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=45
*_u16(a,uint32(b)+270)=uint16(aa)
ab=Fn35502(m,Y,b+270,0,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
s=ab
t=8
u=4
v=12
i:w=0
ad= *_i32(a,uint32(l0+v))
x=int32(*_i16(a,uint32(l0+t)))
if x<w{goto j
}
y=x>>5
k:ae=Fn35560(m,s,l0+u,w,y)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0)+140)
z=int32(*_i16(a,uint32(l0)+136))
if z<0{goto l
}
A=z>>5
m:if A!=0{goto n
}
o:an=Fn35527(m,b+140,b+76)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
E=0
ap= *_i32(a,uint32(b)+20)
F=int32(*_i16(a,uint32(b)+16))
if F<E{goto p
}
G=F>>5
q:aq=Fn35560(m,b+140,b+12,E,G)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l0)+204)
H=int32(*_i16(a,uint32(l0)+200))
if H<0{goto r
}
f=H>>5
s:if f!=0{goto t
}
u:av=Fn35527(m,b+204,b+12)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn35521(m,b+12)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto d
f:j=l0+4
K=int32(*_u8(a,uint32(l0)+260))
if K!=0{goto v
}
S=Fn35527(m,b+76,j)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=45
*_u16(a,uint32(b)+270)=uint16(U)
V=Fn35502(m,b+76,b+270,0,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
o=b+12
w:s=o
t=72
u=68
v=76
goto i
v:k=0
L= *_i32(a,uint32(l0)+12)
l=int32(*_i16(a,uint32(l0)+8))
if l<k{goto x
}
n=l>>5
y:N=Fn35560(m,b+12,j,k,n)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=45
*_u16(a,uint32(b)+270)=uint16(P)
Q=Fn35502(m,N,b+270,0,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
o=b+12
goto w
x:n=L
goto y
a:return 0
g:r=X
goto h
j:y=ad
goto k
l:A=ag
goto m
n:ah=47
*_u16(a,uint32(b)+270)=uint16(ah)
ai=Fn35502(m,b+12,b+270,0,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
B=0
ak= *_i32(a,uint32(l0)+140)
C=int32(*_i16(a,uint32(l0)+136))
if C<B{goto z
}
D=C>>5
A:al=Fn35560(m,ai,l0+132,B,D)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto o
z:D=ak
goto A
p:G=ap
goto q
r:f=as
goto s
t:g=0
at=Fn35558(m,b+12,g,g,l0+196,g,f)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto u
e:h=2
*_u16(a,uint32(c)+136)=uint16(h)
*_u16(a,uint32(c)+72)=uint16(h)
*_u16(a,uint32(c)+8)=uint16(h)
i=26254004
*_i32(a,uint32(c)+132)=i
*_i32(a,uint32(c)+68)=i
*_i32(a,uint32(c)+4)=i
aA=Fn35527(m,c+4,b+204)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn35527(m,c+68,b+140)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
goto b
}
func Fn34156(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var as,at,au,d,w,x,c,e,G,H,I,l,J,p,K,L int32
var av,aw,y,n,ax,ay,az,aA,aB,aC,N,q,z,O,aD,aE int32
var aF,aG,aH,aI,P,Q,R,A,B,S,g,r,s,aJ,aK,b int32
var aL,T,aM,U,aN,aO,aP,t,V,W,X,h,Y,C,Z,aa int32
var ab,ac,i,D,f,ad,ae,u,E,af,aQ,aR,aS,aT,aU,aV int32
var ag,ah,ai,F,aW,aX,aj,ak,al,aY,aZ,a0,a1,am,a2,a3 int32
var an,a4,ao,ap,aq,j,a5,a6,a7,a8,ar,v,o,k,a9,ba int32
_=a2
as=m.G0
at=m.G4
if as-at<65536{goto k
}
au=m.G0
d=au+ -64
m.G0=d
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(l2)+12)
if x<=w{o=w
k=x
goto d
}
c=w
e=x
l:G= *_i32(a,uint32(l0)+76)
H=int32(*_u16(a,uint32(G)))
if H==65535{j=e
goto e
}
I=c+1
l=G
J=H
p=0
m:K=p+5
L=int32(*_u16(a,uint32(l+8)))
av=int32(*_u16(a,uint32(l+6)))
aw=int32(*_u16(a,uint32(l+4)))
y=int32(*_u16(a,uint32(l+2)))
n=J&65535
if n==0{A=c
goto g
}
ax= *_i32(a,uint32(l1))
ay= *_i32(a,uint32(ax)+36)
az=m.T0[ay].(func(*base.Module,int32,int32)int32)(m,l1,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l0)+76)
aC=int32(*_u16(a,uint32(aB+K<<1)))
if az!=aC{goto b
}
if n==1{A=I
goto g
}
N=1
q=I
z=p<<(uint(N)%32)+12
O=n-N
n:if e<=q{goto o
}
aD= *_i32(a,uint32(l1))
aE= *_i32(a,uint32(aD)+36)
aF=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,l1,q)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l0)+76)
aI=int32(*_u16(a,uint32(aH+z)))
if aF!=aI{goto b
}
P=1
Q=q+P
R=O-P
if R!=0{q=Q
z=z+2
O=R
goto n
}
A=Q
g:B=base.I32_extend8_s(aw)
S=0
g=A
r=S
s=S
p:if e<=g{goto q
}
aJ= *_i32(a,uint32(l1))
aK= *_i32(a,uint32(aJ)+40)
b=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,l1,g)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
T= -1
if 34<uint32((B-2)&255){h=T
goto c
}
if uint32(b)<=55295{goto r
}
if uint32(b)<=65535{goto s
}
if 1114111<uint32(b){t=4756
goto f
}
aO=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[178])))
aP=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+aO<<1)+uint32(_consts[179])))
t=b&31+aP<<2
f:V=int32(*_u16(a,uint32(t<<1)+uint32(_consts[179])))
if 703<uint32(V){goto h
}
W=int32(uint32(V)>>6)
if W==0{goto h
}
h=W-1
c:Y=base.I32_extend8_s(h)
if B<=Y{goto t
}
C=Y
u:if C<0{i=g
D=r
f=s
goto i
}
Z=C+B*s
if uint32(b)<65536{goto v
}
aa=2
w:ab=aa+g
ac=r+1
if L!=ac{g=ab
r=ac
s=Z
goto p
}
i=ab
D=L
f=Z
i:if uint32(D)<uint32(av){goto b
}
if y==0{F=i
goto j
}
ad=1
if e<i{goto x
}
ae=e
y:u=i
E=p<<(uint(ad)%32)+n<<(uint(ad)%32)+10
af=y
z:if u!=ae{goto A
}
if l3==0{goto b
}
o=c
k=e
d: *_i32(a,uint32(l2)+8)=o
a9= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=k
ba= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=ba+(k-a9)
m.G0=d- -64
return
k:base.Wasm_trap_unreachable()
for{}
B:o=v
k=j
goto d
e:if c<j{goto C
}
v=c
D:if v<j{c=v
e=j
goto l
}
goto B
E:j=e
goto e
b:a4= *_i32(a,uint32(l0)+76)
ao=n+K+y
ap=a4+ao<<1
aq=int32(*_u16(a,uint32(ap)))
if aq!=65535{l=ap
J=aq
p=ao
goto m
}
goto E
a:return
o:if l3==0{goto b
}
o=c
k=e
goto d
q:if l3==0{i=g
D=r
f=s
goto i
}
o=c
k=e
goto d
h:if uint32(b-97)<=25{h=b-87
goto c
}
if uint32(b-65)<=25{h=b-55
goto c
}
if uint32(b-65345)<=25{h=b-55
goto c
}
if 26<=uint32(b-65313){goto F
}
X=b-23
G:h=X
goto c
r:aM=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[179])))
t=b&31+aM<<2
goto f
s:if uint32(b)<56320{goto H
}
U=0
I:aN=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+U)+uint32(_consts[179])))
t=b&31+aN<<2
goto f
H:U=640
goto I
F:X= -1
goto G
t:C=T
goto u
v:aa=1
goto w
j:aW=2
*_u16(a,uint32(d)+4)=uint16(aW)
*_i32(a,uint32(d))=26254004
if uint32(f)<=65535{goto J
}
if 1114111<uint32(f){goto K
}
aX=int32(uint32(f)>>10)-10304
*_u16(a,uint32(d)+6)=uint16(aX)
aj=f&1023| -9216
ak=8
al=66
L: *_u16(a,uint32(d+ak))=uint16(aj)
*_u16(a,uint32(d)+4)=uint16(al)
K:aY= *_i32(a,uint32(l1))
aZ= *_i32(a,uint32(aY)+16)
m.T0[aZ].(func(*base.Module,int32,int32,int32,int32))(m,l1,c,F,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(d)+8)
am=int32(*_i16(a,uint32(d)+4))
a2=Fn35521(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if am<0{goto M
}
an=am>>5
N:j=c+e-F+an
goto e
x:ae=i
goto y
A:aQ= *_i32(a,uint32(l1))
aR= *_i32(a,uint32(aQ)+36)
aS=m.T0[aR].(func(*base.Module,int32,int32)int32)(m,l1,u)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+76)
aV=int32(*_u16(a,uint32(aU+E)))
if aS!=aV{goto b
}
ag=1
ah=u+ag
ai=af-ag
if ai!=0{u=ah
E=E+2
af=ai
goto z
}
F=ah
goto j
J:aj=f
ak=6
al=34
goto L
M:an=a1
goto N
C:a5= *_i32(a,uint32(l1))
a6= *_i32(a,uint32(a5)+40)
a7=m.T0[a6].(func(*base.Module,int32,int32)int32)(m,l1,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if uint32(a7)<65536{goto O
}
ar=2
P:v=ar+c
goto D
O:ar=1
goto P
}
func Fn35588(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,p,q,r,s,t,u,v,w,x,y,z,A,B,C,D int32
var E,F,G,H,I,J,K,L,N,O,P,Q,R,S,T,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var aR,aS,aT,aU,aV,b,aW,f,aX,aY,aZ,a0,a1,a2,g,a3 int32
var a4,a5,a6,a7,a8,a9,h,ba,e,c,i,bb,j,k,bc,bd int32
var be,l,d,n,bf int32
o= *_i32(a,uint32(l2))
if 0<o{goto b
}
switch l0-17{case 0:goto c
default:case 2:goto d
}
a8=Fn35589(m,l2)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{goto b
}
h=l0-12
if 3<=uint32(h){goto e
}
ba= *_i32(a,uint32(h<<2)+uint32(_consts[180]))
e= *_i32(a,uint32(ba))
if e==0{goto f
}
c=0
i=Fn35194(m,e,c,c,c,c,c)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if i<0{goto b
}
j=0
k=i
g:bc= *_i32(a,uint32(l1))
bd= *_i32(a,uint32(l1)+4)
m.T0[bd].(func(*base.Module,int32,int32))(m,bc,j)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
l=k+1
d=0
n=Fn35194(m,e,l,d,d,d,d)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if 0<=n{j=l
k=n
goto g
}
b:return
f: *_i32(a,uint32(l2))=2
return
c:as= *_i32(a,uint32(l1))
at= *_i32(a,uint32(l1)+4)
m.T0[at].(func(*base.Module,int32,int32))(m,as,178)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l1))
aw= *_i32(a,uint32(l1)+4)
m.T0[aw].(func(*base.Module,int32,int32))(m,av,180)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l1))
az= *_i32(a,uint32(l1)+4)
m.T0[az].(func(*base.Module,int32,int32))(m,ay,185)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l1))
aC= *_i32(a,uint32(l1)+4)
m.T0[aC].(func(*base.Module,int32,int32))(m,aB,186)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l1))
aF= *_i32(a,uint32(l1)+4)
m.T0[aF].(func(*base.Module,int32,int32))(m,aE,8304)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l1))
aI= *_i32(a,uint32(l1)+4)
m.T0[aI].(func(*base.Module,int32,int32))(m,aH,8305)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l1))
aL= *_i32(a,uint32(l1)+4)
m.T0[aL].(func(*base.Module,int32,int32))(m,aK,8308)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(l1))
aO= *_i32(a,uint32(l1)+4)
m.T0[aO].(func(*base.Module,int32,int32))(m,aN,8319)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l1))
aR= *_i32(a,uint32(l1)+4)
m.T0[aR].(func(*base.Module,int32,int32))(m,aQ,8320)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l1))
aU= *_i32(a,uint32(l1)+4)
m.T0[aU].(func(*base.Module,int32,int32))(m,aT,8335)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
b= -48
h:aW= *_i32(a,uint32(l1))
f= *_i32(a,uint32(b)+uint32(_consts[181]))
aX= *_i32(a,uint32(l1)+4)
m.T0[aX].(func(*base.Module,int32,int32))(m,aW,f)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(l1))
a0= *_i32(a,uint32(l1)+4)
m.T0[a0].(func(*base.Module,int32,int32))(m,aZ,f+1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if b==0{goto b
}
a2= *_i32(a,uint32(l1))
g= *_i32(a,uint32(b)+uint32(_consts[182]))
a3= *_i32(a,uint32(l1)+4)
m.T0[a3].(func(*base.Module,int32,int32))(m,a2,g)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(l1))
a6= *_i32(a,uint32(l1)+4)
m.T0[a6].(func(*base.Module,int32,int32))(m,a5,g+1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
b=b+8
goto h
d:p= *_i32(a,uint32(l1))
q= *_i32(a,uint32(l1)+4)
m.T0[q].(func(*base.Module,int32,int32))(m,p,1620)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l1))
t= *_i32(a,uint32(l1)+4)
m.T0[t].(func(*base.Module,int32,int32))(m,s,1622)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1))
w= *_i32(a,uint32(l1)+4)
m.T0[w].(func(*base.Module,int32,int32))(m,v,1624)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l1))
z= *_i32(a,uint32(l1)+4)
m.T0[z].(func(*base.Module,int32,int32))(m,y,1625)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l1))
C= *_i32(a,uint32(l1)+4)
m.T0[C].(func(*base.Module,int32,int32))(m,B,1756)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l1))
F= *_i32(a,uint32(l1)+4)
m.T0[F].(func(*base.Module,int32,int32))(m,E,1757)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l1))
I= *_i32(a,uint32(l1)+4)
m.T0[I].(func(*base.Module,int32,int32))(m,H,1763)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l1))
L= *_i32(a,uint32(l1)+4)
m.T0[L].(func(*base.Module,int32,int32))(m,K,1764)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l1))
P= *_i32(a,uint32(l1)+4)
m.T0[P].(func(*base.Module,int32,int32))(m,O,1767)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l1))
S= *_i32(a,uint32(l1)+4)
m.T0[S].(func(*base.Module,int32,int32))(m,R,1769)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l1))
V= *_i32(a,uint32(l1)+4)
m.T0[V].(func(*base.Module,int32,int32))(m,U,2250)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l1))
Y= *_i32(a,uint32(l1)+4)
m.T0[Y].(func(*base.Module,int32,int32))(m,X,2252)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l1))
ab= *_i32(a,uint32(l1)+4)
m.T0[ab].(func(*base.Module,int32,int32))(m,aa,2253)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l1))
ae= *_i32(a,uint32(l1)+4)
m.T0[ae].(func(*base.Module,int32,int32))(m,ad,2256)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l1))
ah= *_i32(a,uint32(l1)+4)
m.T0[ah].(func(*base.Module,int32,int32))(m,ag,2259)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l1))
ak= *_i32(a,uint32(l1)+4)
m.T0[ak].(func(*base.Module,int32,int32))(m,aj,2260)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l1))
an= *_i32(a,uint32(l1)+4)
m.T0[an].(func(*base.Module,int32,int32))(m,am,2291)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l1))
aq= *_i32(a,uint32(l1)+4)
m.T0[aq].(func(*base.Module,int32,int32))(m,ap,2292)
a=m.M
ar=m.ExcPending
if ar==0{return
}
a:return
e: *_i32(a,uint32(l2))=1
return
}
func Fn36155(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var w,e,x,K,j,b,y,L,k,N,O,P,Q,l,R,S int32
var T,z,U,V,W,f,n,X,A,Y,Z,aa,ab,r,B,C int32
var D,E,F,s,G,t,c,ac,d,ad,ae,af,ag,u,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,o,p,as,q,at,au,av int32
var aw,ax,ay,az,aA,H,I,g,aB,J,h,i,aC,v int32
_,_=am,ap
w=0
*_i32(a,uint32(l5))=w
e= *_i32(a,uint32(l1))
x=l0-39
if uint32(x)<=21{goto n
}
j=w
o:b= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(l6))=0
y= -214
if uint32(l2)<=uint32(e){v=y
goto d
}
L= *_i32(a,uint32(b)+20)
k=m.T0[L].(func(*base.Module,int32,int32)int32)(m,e,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b))
P=m.T0[O].(func(*base.Module,int32)int32)(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if k==j{v=y
goto d
}
l=P+e
if 127<uint32(k){goto e
}
R= *_i32(a,uint32(b)+48)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,k,4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto e
}
if l7!=0{goto p
}
f= -215
c:if uint32(l2)<=uint32(l){h=l2
i=f
goto b
}
n=l
q:X= *_i32(a,uint32(b)+20)
A=m.T0[X].(func(*base.Module,int32,int32)int32)(m,n,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b))
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,n)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
r=aa+n
if A==j{goto f
}
if A==41{goto f
}
if uint32(r)<uint32(l2){n=r
goto q
}
h=l2
i=f
b:aC= *_i32(a,uint32(l1))
*_i32(a,uint32(l4)+40)=h
*_i32(a,uint32(l4)+36)=aC
v=i
d:return v
n:K=int32(*_u8(a,uint32(x)+uint32(_consts[183])))
j=K
goto o
a:return 0
g:t= -215
if uint32(l2)<=uint32(l){h=l2
i=t
goto b
}
c=l
r:ac= *_i32(a,uint32(b)+20)
d=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,c,l2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(b))
af=m.T0[ae].(func(*base.Module,int32)int32)(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
u=af+c
if d==j{goto h
}
if d==41{goto h
}
ah= *_i32(a,uint32(l6))
if ah!=0{goto s
}
ao= *_i32(a,uint32(b)+48)
ap=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,d,12)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
i:if uint32(u)<uint32(l2){c=u
goto r
}
h:if d!=j{goto t
}
ar= *_i32(a,uint32(l6))
if ar!=0{goto u
}
v: *_i32(a,uint32(l3))=c
*_i32(a,uint32(l1))=u
return 0
j: *_i32(a,uint32(l6))=F
s=D
G=E
goto g
k:D=l
E=C
F=2
goto j
e:switch k-43{case 0:goto w
default:case 2:goto x
}
U= *_i32(a,uint32(b)+48)
V=m.T0[U].(func(*base.Module,int32,int32)int32)(m,k,12)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{s=e
G=1
goto g
}
f= -216
goto c
p:z=1
D=e
E=z
F=z
goto j
w:if l7!=0{goto y
}
f= -215
goto c
x:if l7==0{f= -215
goto c
}
C= -1
goto k
y:C=1
goto k
z:if uint32(r)<uint32(l2){goto A
}
B=l2
B:h=B
i=f
goto b
f:goto z
A:B=n
goto B
s:if uint32(d)<=127{goto C
}
D:al= *_i32(a,uint32(b)+48)
am=m.T0[al].(func(*base.Module,int32,int32)int32)(m,d,12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l6))=0
goto i
C:ai= *_i32(a,uint32(b)+48)
aj=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,d,4)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto i
}
goto D
t:h=c
i=t
goto b
u:if uint32(c)<=uint32(s){goto E
}
o=0
p=s
F:as= *_i32(a,uint32(b)+20)
q=m.T0[as].(func(*base.Module,int32,int32)int32)(m,p,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b))
av=m.T0[au].(func(*base.Module,int32)int32)(m,p)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if 127<uint32(q){g=o
goto l
}
ax= *_i32(a,uint32(b)+48)
ay=m.T0[ax].(func(*base.Module,int32,int32)int32)(m,q,4)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{g=o
goto l
}
aA=base.I32_div_u_s(-2147483601-q,int32(10))
if aA<o{goto G
}
H=o*10+q-48
I=p+av
if uint32(I)<uint32(c){o=H
p=I
goto F
}
g=H
l: *_i32(a,uint32(l5))=g
if g<0{goto H
}
if g!=0{J=g
goto m
}
I:aB= *_i32(a,uint32(l6))
if aB!=2{J=0
goto m
}
h=c
i=t
goto b
m: *_i32(a,uint32(l5))=J*G
goto v
E: *_i32(a,uint32(l5))=0
goto I
G: *_i32(a,uint32(l5))= -1
return-200
H:return-200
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
