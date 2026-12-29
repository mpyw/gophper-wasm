//go:build !arm64 && !amd64

package p178
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p177"
"math"
"unsafe"
)
func Fn1411(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,P,Q,R,d,u,S,T,U,k,v,V,W,X,f,Y int32
var w,x,Z,y,z,A,B,aa,ab,ac,ad,ae,l,af,ag,ah int32
var ai,aj,ak,al,C,am,n,g,D,b,an,ao,h,i,ap,aq int32
var c,ar,as,E,F,o,at,G,au,H,I,J,K,L,av,aw int32
var p,q,ax,r,j,N,ay,az,aA,aB,O,aC,aD,s,aE,aF int32
var e int64
_,_,_,_,_=ad,af,ah,aj,al
t=0
P=m.G0
Q=m.G4
if P-Q<65536{goto f
}
R=m.G0
d=R-48
m.G0=d
u=0
*_i32(a,uint32(d)+44)=u
*_i32(a,uint32(d)+40)=u
S= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d)+20)=d+40
*_i32(a,uint32(d)+16)=d+44
T=Fn11538(m,S,8635180,d+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T== -1{goto b
}
k= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(k-16))
if v==0{goto g
}
f= *_i32(a,uint32(v))
Y= *_i32(a,uint32(f)+4)
w=Y-5
if uint32(w)<=13{goto h
}
i:Z= *_i32(a,uint32(f)+32)
y=base.B2i32(Z==0)
j:if y!=0{goto k
}
ac= *_i32(a,uint32(d)+44)
if ac!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=3
b:m.G0=d+48
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:V= *_i32(a,uint32(k)+16)
W= *_i32(a,uint32(V)+4)
*_i32(a,uint32(d))=W
Fn13876(m,0,9202913,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
h:x=1
if int32(base.Ui32(int32(16035))>>(uint(w)%32))&x!=0{y=x
goto j
}
goto i
k:z= *_i32(a,uint32(k-12))
if z!=0{goto n
}
o:B=10401464
p:aa=int32(*_u8(a,uint32(B)+9))
Fn1428(m,7,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:A= *_i32(a,uint32(z)+4)
if A!=0{B=A
goto p
}
goto o
q: *_i32(a,uint32(l1)+8)=2
goto b
l:ad=28160004
ae= *(*int32)(unsafe.Add(a,_consts[0]))
l=0
*(*int32)(unsafe.Add(a,_consts[0]))=l
af=28159992
ag= *(*int32)(unsafe.Add(a,_consts[1]))
*(*int32)(unsafe.Add(a,_consts[1]))=l
ah=28160008
ai= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=l
aj=28160012
ak= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=0
al=28160000
C= *(*int32)(unsafe.Add(a,_consts[4]))
*(*int32)(unsafe.Add(a,_consts[4]))=1
am= *_i32(a,uint32(f)+32)
n= *_i32(a,uint32(d)+44)
g=d+36
if g!=0{goto r
}
s:if n==0{s=115
goto d
}
D=0
b=Fn15306(m,D,D)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if b==0{s=2
goto d
}
Fn15232(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+8)=am
h=0
*_i32(a,uint32(b)+248)=h
if b==h{r=h
goto c
}
if n==0{r=h
goto c
}
i=Fn15566(m,n,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if i!=0{goto t
}
u: *_i32(a,uint32(b)+172)= -1
E=2
*_i32(a,uint32(b)+84)=E
*_i32(a,uint32(b)+212)=E
*_i32(a,uint32(b)+12)=0
F= *_i32(a,uint32(b)+496)
if F!=0{goto v
}
o= *_i32(a,uint32(b))
at= *_i32(a,uint32(o)+108)
if at== -554844497{goto w
}
x:au= *_i32(a,uint32(o)+88)
H=0
I=au
y:J=H
K=I
L=4
z:av= *_i32(a,uint32(b+L))
Fn15147(m,J,K,av,1,b+384)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
j=0
A:if j!=0{goto B
}
C:aB= *_i32(a,uint32(b)+84)
O=aB
D:Fn15292(m,j)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn15304(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
s=O
d: *(*int32)(unsafe.Add(a,_consts[0]))=ae
*(*int32)(unsafe.Add(a,_consts[1]))=ag
*(*int32)(unsafe.Add(a,_consts[2]))=ai
*(*int32)(unsafe.Add(a,_consts[3]))=ak
*(*int32)(unsafe.Add(a,_consts[4]))=C
if C==0{goto E
}
F:if s!=0{goto q
}
aE= *_i32(a,uint32(d)+36)
Fn15398(m,f,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto m
r: *_i32(a,uint32(g))=0
goto s
c:j=r
goto A
G:e=0
*_i64(a,uint32(c)+28)=e
*_i64(a,uint32(c)+60)=e
*_i64(a,uint32(c)+52)=e
*_i64(a,uint32(c)+44)=e
*_i64(a,uint32(c)+36)=e
*_i64(a,uint32(c)+20)=e
*_i64(a,uint32(c)+12)=e
*_i64(a,uint32(c)+4)=e
*_i32(a,uint32(c))=i
*_i64(a,uint32(c)+28)=4294967297
p= *_i32(a,uint32(i)+16)
if p==0{goto e
}
if c==0{goto e
}
q= *_i32(a,uint32(p))
*_i32(a,uint32(c)+16)=q
*_i32(a,uint32(c)+12)=q
ax= *_i32(a,uint32(p)+8)
*_i32(a,uint32(c)+20)=q+ax
e:r=c
goto c
t:aq= *(*int32)(unsafe.Add(a,_consts[5]))
c=m.T0[aq].(func(*base.Module,int32)int32)(m,68)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if c!=0{goto G
}
Fn15548(m,i)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto u
v:J=F
K=t
L=500
goto z
w:G= *_i32(a,uint32(o)+124)
if G!=0{H=G
I=t
goto y
}
goto x
B:N=Fn15235(m,b,j,0,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if g!=0{goto H
}
Fn15364(m,N)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
I:aA= *_i32(a,uint32(b)+12)
if aA!=0{O=0
goto D
}
goto C
H: *_i32(a,uint32(g))=N
goto I
E: *(*int32)(unsafe.Add(a,_consts[6]))=1
goto F
}
func Fn1464(m*base.Module,l0 int32,l1 int32){a:=m.M
var ad,ae,af,b,ag,ah,ai,n,C,aj,ak,al,d,o,D,am int32
var an,ao,ap,E,aq,F,ar,as,at,au,av,G,aw,g,p,ax int32
var H,h,ay,az,I,J,j,K,aA,L,c,q,r,s,t,N int32
var aB,O,i,P,aC,aD,Q,aE,aF,R,aG,u,v,aH,aI,aJ int32
var aK,S,k,aL,T,U,f,aM,aN,V,l,aO,W,X,w,Y int32
var x,Z,aP,y,aQ,aa,e,aR,z,ab,aS,A,aT,aU,aV,aW int32
var aX,B,aY,ac int32
ad=m.G0
ae=m.G4
if ad-ae<65536{goto p
}
af=m.G0
b=af-48
m.G0=b
ag= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=b+44
*_i32(a,uint32(b)+24)=b+36
*_i32(a,uint32(b)+20)=b+40
*_i32(a,uint32(b)+16)=b+32
ah=Fn11538(m,ag,8635165,b+16)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah== -1{goto b
}
n= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(n-16))
if C==0{goto q
}
d= *_i32(a,uint32(C))
o=n-12
D= *_i32(a,uint32(o))
if D==0{goto r
}
E=int32(*_u8(a,uint32(D)+24))
if E!=2{goto f
}
aq= *_i32(a,uint32(b)+40)
if aq!=0{goto f
}
F=0
*_i32(a,uint32(b)+32)=F
ar= *_i32(a,uint32(b)+36)
as=Fn15437(m,d,ar,F)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e=as
c:if e==0{goto b
}
aR= *_i32(a,uint32(e)+4)
if aR==16{goto b
}
z=0
if e==z{A=z
goto g
}
ab= *_i32(a,uint32(e))
if ab==0{A=z
goto g
}
aS= *_i32(a,uint32(ab)+8)
A=aS
g:if A==0{goto s
}
Fn15401(m,e)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
h:B= *_i32(a,uint32(o))
if B==0{goto b
}
aY= *_i32(a,uint32(B)+8)
ac=aY+1
if ac==0{goto b
}
*_i32(a,uint32(B)+8)=ac
b:m.G0=b+48
return
p:base.Wasm_trap_unreachable()
for{}
a:return
q:aj= *_i32(a,uint32(n)+16)
ak= *_i32(a,uint32(aj)+4)
*_i32(a,uint32(b))=ak
Fn13876(m,0,9202913,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
i:p= *_i32(a,uint32(b)+36)
if d==0{goto d
}
if p!=0{goto t
}
u:H= *_i32(a,uint32(d)+48)
if H==0{goto d
}
h=H
v:ay= *_i32(a,uint32(h)+12)
if ay!=0{goto j
}
az= *_i32(a,uint32(h)+8)
if az==0{goto j
}
c=h
k:if c==0{e=g
goto c
}
q= *_i32(a,uint32(b)+32)
r= *_i32(a,uint32(c)+8)
if q==r{goto w
}
if q==0{goto x
}
if r==0{goto y
}
s=q
t=r
z:N=int32(*_u8(a,uint32(s)))
aB=int32(*_u8(a,uint32(t)))
if N!=aB{goto A
}
O=1
if N!=0{s=s+O
t=t+O
goto z
}
i=1
e:if i==0{goto b
}
P= *_i32(a,uint32(c)+8)
if P!=0{goto B
}
C:Q= *_i32(a,uint32(c)+12)
if Q!=0{goto D
}
E:R= *_i32(a,uint32(d)+48)
if c==R{goto F
}
u=R
G:v= *_i32(a,uint32(u))
if c==v{goto H
}
if v!=0{u=v
goto G
}
l: *_i32(a,uint32(c))=0
aI= *_i32(a,uint32(d)+32)
Fn414(m,aI,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(d)+36)
if c==aK{goto I
}
J:S= *_i32(a,uint32(d)+44)
if S!=0{goto K
}
L:U= *_i32(a,uint32(d)+12)
if U==0{goto m
}
f=U
n:aM= *_i32(a,uint32(f)+4)
if aM==1{goto M
}
N:w=f
O:Y= *_i32(a,uint32(w)+24)
if Y!=0{f=Y
goto n
}
x= *_i32(a,uint32(w)+20)
if x==d{goto m
}
if x!=0{w=x
goto O
}
Z=0
Fn13876(m,Z,9479599,Z)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
m:y= *_i32(a,uint32(o))
if y==0{e=g
goto c
}
aQ= *_i32(a,uint32(y)+8)
aa=aQ+1
if aa==0{e=g
goto c
}
*_i32(a,uint32(y)+8)=aa
e=g
goto c
r:am= *_i32(a,uint32(b)+36)
an= *_i32(a,uint32(b)+32)
ao=Fn15437(m,d,am,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
g=ao
goto i
f:au= *_i32(a,uint32(b)+36)
av= *_i32(a,uint32(b)+32)
G=Fn15437(m,d,au,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if E==2{e=G
goto c
}
g=G
goto i
d:c=0
goto k
P:J= *_i32(a,uint32(d)+48)
if J==0{goto d
}
j=J
Q:K= *_i32(a,uint32(j)+12)
if K==0{goto o
}
aA=Fn15581(m,p,K)
a=m.M
if aA==0{goto o
}
c=j
goto k
t:ax=int32(*_u8(a,uint32(p)))
if ax!=0{goto P
}
goto u
j:I= *_i32(a,uint32(h))
if I!=0{h=I
goto v
}
goto d
o:L= *_i32(a,uint32(j))
if L!=0{j=L
goto Q
}
goto d
w:i=1
goto e
x:i=0
goto e
y:i=0
goto e
A:i=0
goto e
B:aC= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aC].(func(*base.Module,int32))(m,P)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c)+8)=0
goto C
D:aE= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aE].(func(*base.Module,int32))(m,Q)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(c)+12)=0
goto E
F:aG= *_i32(a,uint32(c))
*_i32(a,uint32(d)+48)=aG
goto l
H:aH= *_i32(a,uint32(c))
*_i32(a,uint32(u))=aH
goto l
I: *_i32(a,uint32(d)+36)=0
goto J
K:k=S
R:aL= *_i32(a,uint32(k)+36)
if c==aL{goto S
}
T:T= *_i32(a,uint32(k)+24)
if T!=0{k=T
goto R
}
goto L
S: *_i32(a,uint32(k)+36)=0
goto T
M:aN= *_i32(a,uint32(f)+36)
if c==aN{goto U
}
V:V= *_i32(a,uint32(f)+44)
if V!=0{goto W
}
X:X= *_i32(a,uint32(f)+12)
if X!=0{f=X
goto n
}
goto N
U: *_i32(a,uint32(f)+36)=0
goto V
W:l=V
Y:aO= *_i32(a,uint32(l)+36)
if c==aO{goto Z
}
aa:W= *_i32(a,uint32(l)+24)
if W!=0{l=W
goto Y
}
goto X
Z: *_i32(a,uint32(l)+36)=0
goto aa
s:aT= *_i32(a,uint32(e)+12)
Fn1767(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn15401(m,e)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn15363(m,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto h
goto h
}
func Fn1865(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var U,b,V,u,W,e,X,v,w,Y,Z,f,aa,ab,x,ac int32
var ad,y,g,z,ae,h,af,ag,n,ah,ai,o,aj,ak,A,al int32
var p,am,i,an,ao,B,ap,C,aq,ar,D,as,d,at,E,au int32
var q,r,F,G,H,j,I,k,J,K,L,av,N,aw,ax,ay int32
var O,s,P,az,t,aA,aB,aC,aD,Q,R,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,l,aO,S,aP,T,aQ,aR,aS,c int32
_,_=Y,aw
U=m.G0
b=U-80
m.G0=b
if l1==0{goto d
}
V= *_i32(a,uint32(l1)+56)
switch V{case 0:goto d
case 1:goto h
default:}
y=Fn13251(m,l1,l5,l6)
a=m.M
if y==0{goto i
}
g= *_i32(a,uint32(y))
z= *_i32(a,uint32(g))
ae=int32(*_u8(a,uint32(z)+6))
if ae&4==0{o=z
goto e
}
h=Fn11446(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(g))
base.MemoryCopy(m,h,ag,int32(156))
n= *_i32(a,uint32(h)+8)
ah=int32(*_u8(a,uint32(n)+4))
if ah&64!=0{o=h
goto e
}
ai= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ai+1
o=h
e:aj= *_i32(a,uint32(g)+12)
ak= *_i32(a,uint32(g)+8)
A=0
Fn12023(m,o,aj,ak,b- -64,l4,l3,A,A)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
j:p=int32(*_u8(a,uint32(b)+72))
switch p{case 0:c=p
goto b
default:Q=p
case 8:goto k
}
l:R=Q&255
switch R-2{case 0,1:goto m
default:case 4:goto n
case 6:goto o
}
Fn13646(m,b- -64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
n:aK= *_i32(a,uint32(b)+64)
aL=Fn16175(m,aK+20)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn16145(m,l2,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
l=0
aO=int32(*_u8(a,uint32(b)+73))
if aO==l{c=l
goto b
}
S= *_i32(a,uint32(b)+64)
aP= *_i32(a,uint32(S))
T=aP-1
*_i32(a,uint32(S))=T
if T!=0{c=l
goto b
}
aQ= *_i32(a,uint32(b)+64)
Fn11415(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c=l
b:m.G0=b+80
return c
i: *_i32(a,uint32(b))=l5
Fn13876(m,0,9052489,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
c= -1
goto b
h: *_i32(a,uint32(b)+48)=0
*_i32(a,uint32(b)+16)=48
*_i32(a,uint32(b)+52)=l4
*_i32(a,uint32(b)+44)=l3
*_i64(a,uint32(b)+56)=0
*_i32(a,uint32(b)+40)=b- -64
e=Fn11462(m,(l6+28)&-8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(e)+16)=l6
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
v=e+20
if l6!=0{goto p
}
q:w=0
*_u8(a,uint32(v+l6))=uint8(w)
*_i32(a,uint32(b)+32)=262
*_i32(a,uint32(b)+24)=e
Y=Fn12021(m,b+16,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f= *_i32(a,uint32(b)+24)
aa=int32(*_u8(a,uint32(f)+4))
if aa&64!=0{goto f
}
ab= *_i32(a,uint32(f))
x=ab-1
*_i32(a,uint32(f))=x
if x!=0{goto f
}
Fn11415(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f:ad= *(*int32)(unsafe.Add(a,_consts[8]))
if ad==0{goto j
}
c= -1
goto b
d:u=0
Fn13876(m,u,9052397,u)
a=m.M
W=m.ExcPending
if W==0{c= -1
goto b
}
a:return 0
p:base.MemoryCopy(m,v,l5,l6)
goto q
k:am= *_i32(a,uint32(b)+64)
i= *_i32(a,uint32(am)+16)
an= *_i32(a,uint32(l2)+12)
ao= *_i32(a,uint32(an))
B= *_i32(a,uint32(ao))
if B!=0{goto r
}
s:aq= *(*int32)(unsafe.Add(a,_consts[9]))
d=aq
t:if i!=d{goto u
}
v:K= *_i32(a,uint32(l0)+8)
if K==0{goto w
}
N=K
x:aw=Fn13302(m,N,b- -64)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b)+64)
O=ay-16
s=0
if O==s{t=s
goto g
}
P= *_i32(a,uint32(O))
if P==0{t=s
goto g
}
az= *_i32(a,uint32(P))
t=az
g:aA=Fn16163(m,t)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn16145(m,l2,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=0
goto b
y:aD=int32(*_u8(a,uint32(b)+72))
Q=aD
goto l
z:ar=int32(*_u8(a,uint32(C)+24))
if ar&65535==2{goto A
}
D=27972584
B:as= *_i32(a,uint32(D))
d=as
goto t
r:ap= *_i32(a,uint32(B)+8)
C= *_i32(a,uint32(ap)+4)
if C!=0{goto z
}
goto s
A:D=27972648
goto B
u:at=int32(*_u8(a,uint32(d)+16))
if at&1!=0{goto C
}
H=i
D:j= *_i32(a,uint32(H)+8)
I=base.B2i32(j==d)
if j==d{k=I
goto c
}
if j!=0{H=j
goto D
}
k=I
c:J=k
E:if J==0{goto y
}
goto v
C:E= *_i32(a,uint32(i)+312)
if E==0{goto F
}
au= *_i32(a,uint32(i)+328)
q=au
r=E-1
G:F= *_i32(a,uint32(q))
G=base.B2i32(F==d)
if F==d{k=G
goto c
}
if r!=0{q=q+4
r=r-1
goto G
}
k=G
goto c
F:J=0
goto E
w:L=Fn13254(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l0)+8)=L
N=L
goto x
o:Fn13878(m,8738246,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn13803(m,b- -64)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
c= -1
goto b
m:aE=Fn16174(m,base.B2i32(R==3))
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn16145(m,l2,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c=0
goto b
}
func Fn2223(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,C,b,j,D,k,E,r,s,e,l,f,o,F,G,H int32
var I,t,J,K,L,N,O,u,v,P,w,Q,R,x,p,S int32
var q,T,U,V,W,X,Y,y,c,Z,d,aa,ab,z,ac,A int32
var B,ad,ae,af,ag,g,ah,ai,aj,h,ak,al,am,i,an,ao int32
var ap,aq int32
var ar,as,at,au,av,aw int64
_=W
n=0
C=m.G0
b=C-384
m.G0=b
j= *_i32(a,uint32(l0)+28)
if uint32(j-5)<=4294967291{goto j
}
if j==1{e=n
l=n
f=0
goto e
}
r=l0- -64
if uint32(j)<3{e=r
l=n
f=0
goto e
}
if j==4{goto k
}
s=0
l:e=r
l=s
f=l0+80
e:o=l0+48
base.MemoryFill(m,b,int32(0),int32(384))
F=int32(*_u8(a,uint32(l0)+56))
switch F-6{case 0:goto m
default:case 3:goto n
}
N=Fn13648(m,o)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto b
}
m:u= *_i32(a,uint32(o))
v= *_i32(a,uint32(u)+16)
if v==0{goto o
}
w=u+20
Q=Fn37997(m,w)
a=m.M
if Q!=v{goto p
}
x=0
p=Fn11241(m,w,9137603,16,x,x)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if p==0{goto q
}
U=Fn2212(m,b,p,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn11207(m,p,3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if U!=0{goto f
}
g:Fn2214(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+384
return
j:Fn11502(m,1,4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k=0
Fn11503(m,1,k,k,k,k)
a=m.M
E=m.ExcPending
if E==0{goto b
}
a:return
k:s=l0+96
goto l
f:y= *_i32(a,uint32(b)+172)
if y!=0{goto r
}
s:Fn2214(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:G= *_i32(a,uint32(o))
H= *(*int32)(unsafe.Add(a,_consts[10]))
I= *(*int32)(unsafe.Add(a,_consts[11]))
t=Fn13503(m,G,8783558,H,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if t==0{goto b
}
K=Fn2212(m,b,t,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto g
}
goto f
o:Fn11516(m,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
p:Fn11511(m,1,8582139,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
q:q=0
Fn2213(m,q,q,2,8945516,q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto g
t:d=Fn11476(m,c,1,24)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if d==0{goto u
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
z=d+20
if c!=0{goto v
}
w:ac=0
*_u8(a,uint32(c+z))=uint8(ac)
A=d
B=262
x: *_i32(a,uint32(l1)+8)=B
*_i32(a,uint32(l1))=A
if e|f==0{goto c
}
ad= *_i32(a,uint32(b)+156)
if ad!=0{goto y
}
z:af=Fn2217(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto h
}
*_i64(a,uint32(b)+156)=0
h:if e==0{goto i
}
g= *_i32(a,uint32(e))
ah= *_i32(a,uint32(g)+24)
if ah!=0{goto A
}
Fn13804(m,g+8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
as=int64(*_u32(a,uint32(b)+156))
*_i32(a,uint32(g)+16)=4
*_i64(a,uint32(g)+8)=as
i:if f==0{goto c
}
h= *_i32(a,uint32(f))
ak= *_i32(a,uint32(h)+24)
if ak!=0{goto B
}
Fn13804(m,h+8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
au=int64(*_u32(a,uint32(b)+160))
*_i32(a,uint32(h)+16)=4
*_i64(a,uint32(h)+8)=au
c:if l==0{goto d
}
i= *_i32(a,uint32(l))
an= *_i32(a,uint32(i)+24)
if an!=0{goto C
}
Fn13804(m,i+8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aw=int64(*_u32(a,uint32(b)+152))
*_i32(a,uint32(i)+16)=4
*_i64(a,uint32(i)+8)=aw
d:Fn2214(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
r:c= *_i32(a,uint32(b)+164)
if c!=0{goto t
}
goto s
u:ab= *(*int32)(unsafe.Add(a,_consts[12]))
A=ab
B=6
goto x
v:base.MemoryCopy(m,z,y,c)
goto w
y:ae= *_i32(a,uint32(b)+160)
if ae!=0{goto h
}
goto z
A:ar=int64(*_u32(a,uint32(b)+156))
Fn11616(m,g,ar)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto i
B:at=int64(*_u32(a,uint32(b)+160))
Fn11616(m,h,at)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
C:av=int64(*_u32(a,uint32(b)+152))
Fn11616(m,i,av)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto d
goto d
}
func Fn2308(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var n,g,t,h,o,u,p,v,q,w,r,i,x,y,z,j int32
var k,A,B,C,b,U,V,D,c,W,s,E,F,G,H,I int32
var d,l,J,K,X,L,Y,Z,N,O,P,Q,R,f,S,e int32
var T int32
n=128
if l3!=0{f=n
goto b
}
switch l2-5{case 0,8:goto f
default:f=n
case 12:goto g
case 13,14:goto h
case 15,43:goto i
}
b:if l2==52{goto j
}
if uint32(l6)<=uint32(l5){goto k
}
S=l6-l5
if uint32(S)<uint32(f){goto l
}
e=f
m:if e!=0{goto n
}
o:if 127<uint32(e){goto d
}
T=128-e
if T==0{goto d
}
base.MemoryFill(m,l1+e,int32(0),T)
d:return
f:Q= *_i32(a,uint32(l7)+24)
if 127<=uint32(Q-1){goto p
}
R=Q
q:f=R
goto b
h:if uint32(l6)<=uint32(l5){f=n
goto b
}
H=l5+base.B2i32(l2==18)
if uint32(H)<uint32(l6){goto r
}
O=l1
s:P=0
*_u8(a,uint32(l1)+127)=uint8(P)
*_u8(a,uint32(O))=uint8(P)
return
g:if uint32(l5)<=uint32(l6){goto t
}
t=0
u:if t==0{goto v
}
h=l4+l5
o= *_i32(a,uint32(l7)+24)
u= *_i32(a,uint32(l7)+28)
if u&2048!=0{goto w
}
p=o
x:v=l6-l5
if uint32(p-1)<uint32(v){goto y
}
q=v
z:w=int32(*_u16(a,uint32(l0)+218))
if uint32(q)<uint32(w){goto A
}
r=w
B:i=h+r
x=u<<20>>31&o
if x==0{goto c
}
if r==0{goto c
}
y=1
z=i-y
j=h
k=x-y
C:A=i-j
B=Fn37982(m,j,10,A)
a=m.M
if B==0{goto D
}
b=B
E:if uint32(z)<=uint32(b){c=b
goto e
}
U=int32(*_u8(a,uint32(b)))
if U!=13{c=b
goto e
}
V=int32(*_u8(a,uint32(b)+1))
if V==10{goto F
}
D=b
G:c=D
e:if uint32(c)<uint32(z){goto H
}
s=c
I:if k!=0{goto J
}
K:if k==0{G=s
goto L
}
c:G=i
L: *_i32(a,uint32(l0)+76)=0
*_i32(a,uint32(l0)+72)=l5
*_i32(a,uint32(l0)+64)=h
*_i32(a,uint32(l0)+68)=G-h
return
i:if uint32(l5)<uint32(l6){goto M
}
g=l6
N: *_i32(a,uint32(l0)+72)=g
*_i32(a,uint32(l0)+68)=l6-g
*_i32(a,uint32(l0)+64)=l4+g
return
M:g=l5
goto N
t:t=l4
goto u
v: *_i64(a,uint32(l0)+64)=0
return
w:p=o*80
goto x
y:q=p
goto z
A:r=q
goto B
D:C=Fn37982(m,j,13,A)
a=m.M
if C==0{goto c
}
b=C
goto E
F:D=b+1
goto G
H:W=int32(*_u8(a,uint32(c)))
s=c+base.B2i32(W==10)
goto I
J:E=1
F=s+E
if uint32(F)<uint32(i){j=F
k=k-E
goto C
}
goto K
r:I=l4+l6
d=l4+H+2
l=0
O:J=l1+l
K=int32(*_u8(a,uint32(d-2)))
*_u8(a,uint32(J))=uint8(K)
if K!=0{goto a
}
if base.B2i32(l2!=18)==0{goto P
}
L=d-1
if uint32(I)<=uint32(L){goto a
}
Y=int32(*_u8(a,uint32(L)))
if Y==0{goto a
}
Q:Z=32
*_u8(a,uint32(J))=uint8(Z)
a:N=l+1
if uint32(d)<uint32(I){goto R
}
S:O=l1+N
goto s
P:X=int32(*_u8(a,uint32(d-3)))
if X!=0{goto Q
}
goto a
R:if uint32(l)<126{d=d+2
l=N
goto O
}
goto S
p:R=128
goto q
j:base.MemoryFill(m,l1+8,int32(0),int32(120))
*_i64(a,uint32(l1))=base.I64_extend_i32_u(l5)
return
k:base.MemoryFill(m,l1,int32(0),int32(128))
return
l:e=S
goto m
n:base.MemoryCopy(m,l1,l4+l5,e)
goto o
}
func Fn2397(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,c,x,y,z,A,B,C,b,D,E,F,G,H,j,k int32
var e,I,J,K,l,n,L,o,N,O,P,Q,f,R,S,T int32
var U,V,p,q,r,s,W,X,Y,g,t,u,Z,aa,ab,ac int32
var ad,ae,h,af,ag,v,d,ah,ai,aj,ak int32
var i int64
_,_=E,ah
w=m.G0
c=w-80
m.G0=c
*_i64(a,uint32(c)+48)=2
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+40))=c+48
*_i32(a,uint32(c+36))=c+60
*_i32(a,uint32(c+32))=c+68
y= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(c)+20)=y
*_i32(a,uint32(c)+28)=c- -64
*_i32(a,uint32(c)+24)=c+72
*_i32(a,uint32(c)+16)=c+76
z=Fn11538(m,x,8784314,c+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto c
}
B= *_i32(a,uint32(c)+76)
C= *_i32(a,uint32(B))
b= *_i32(a,uint32(C-8))
if b==0{goto h
}
i= *_i64(a,uint32(c)+48)
if uint64(i-3)<=18446744073709551613{goto i
}
H= *_i32(a,uint32(c)+68)
if i==1{goto j
}
j=9137603
k:k=0
e=Fn11241(m,H,j,8,k,k)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if e==0{goto l
}
J= *_i32(a,uint32(c)+72)
K= *_i32(a,uint32(c)+64)
l=base.I32_wrap_i64(i)
n=0
if b==n{d=n
goto d
}
L=int32(*_u8(a,uint32(b)+uint32(_consts[14])))
if L==1{goto m
}
O=1
*_u8(a,uint32(b)+uint32(_consts[14]))=uint8(O)
P=Fn2419(m,b,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto b
}
f=Fn2420(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if f==0{goto b
}
*_i32(a,uint32(b)+uint32(_consts[15]))=f
S=Fn2415(m,b,9297073,4,J,K)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto b
}
*_i32(a,uint32(b)+144)=0
U=Fn2408(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto b
}
p=b+148
n:q=int32(*_u8(a,uint32(p)))
if 9<uint32((q-48)&255){goto e
}
r=int32(*_u8(a,uint32(b)+149))
if 9<uint32((r-48)&255){goto e
}
s=int32(*_u8(a,uint32(b)+150))
if 9<uint32((s-48)&255){goto e
}
W=int32(*_u8(a,uint32(b)+151))
if W==32{goto o
}
e:X=Fn2408(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto n
}
b:Fn2411(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
v=0
*_u8(a,uint32(b)+uint32(_consts[14]))=uint8(v)
d=v
d:ah=Fn11207(m,e,3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if d==0{goto p
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=c+80
return
a:return
h:D= *(*int32)(unsafe.Add(a,_consts[16]))
E=Fn11970(m,D,9048492,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
i:Fn11511(m,4,9168283,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
j:j=8472522
goto k
l: *_i32(a,uint32(l1)+8)=2
goto c
m:o=0
Fn10898(m,o,2,8901525,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d=0
goto d
o:g=q*100+r*10+s-5328
*_i32(a,uint32(b)+144)=g
base.MemoryCopy(m,p,b+152,int32(4092))
t= *_i32(a,uint32(b)+uint32(_consts[17]))
if t!=0{goto q
}
r:if base.B2i32(g!=150)&base.B2i32(g!=125)!=0{goto b
}
u=Fn2421(m,f,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if u==0{goto b
}
aa=Fn2425(m,b,u,e,l,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto b
}
Fn2411(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn2409(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto b
}
h= *_i32(a,uint32(b)+144)
if h==200{goto f
}
if h==250{goto f
}
if h!=226{goto b
}
f:af=0
*_u8(a,uint32(b)+uint32(_consts[14]))=uint8(af)
d=1
goto d
q: *_i32(a,uint32(b)+uint32(_consts[17]))=t-4
goto r
p:aj=int32(*_u8(a,uint32(b)+148))
if aj!=0{goto s
}
g: *_i32(a,uint32(l1)+8)=2
goto c
s: *_i32(a,uint32(c))=b+148
Fn10898(m,0,2,8635152,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto g
goto g
}
func Fn2601(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,X,b,Y,Z,H,j,k,l,f,x,g,y,c int32
var e,aa,ab,ac,ad,ae,af int64
var I,J,ag,K,ah,L,ai,aj,ak,al,am,N,an,O,ao,ap float64
var aq,ar,as,P,at,Q,au,av,aw,ax,ay,R,az,S,aA,aB float64
var aC,aD,n,o,p,q,z,A,T,h,r,s,t,u,B,C float64
var U,i,D,E,V,v,F,G,W,w float64
d=0
X=m.G0
b=X-80
m.G0=b
e=0
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+64)=e
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+8)=e
Y= *_i32(a,uint32(l0)+8)
I=base.F64_convert_i32_s(Y)
*_f64(a,uint32(b)+48)=I
*_f64(a,uint32(b)+32)=I
Z= *_i32(a,uint32(l0)+12)
J=base.F64_convert_i32_s(Z)
*_f64(a,uint32(b)+72)=J
*_f64(a,uint32(b)+56)=J
H=b+16
ag= *_f64(a,uint32(l1)+32)
K= *_f64(a,uint32(b))
ah= *_f64(a,uint32(l1))
L= *_f64(a,uint32(b)+8)
ai= *_f64(a,uint32(l1)+16)
*_f64(a,uint32(H))=base.F64_add(ag,base.F64_add(base.F64_mul(K,ah),base.F64_mul(L,ai)))
aj= *_f64(a,uint32(l1)+40)
ak= *_f64(a,uint32(l1)+8)
al= *_f64(a,uint32(l1)+24)
*_f64(a,uint32(H)+8)=base.F64_add(aj,base.F64_add(base.F64_mul(K,ak),base.F64_mul(L,al)))
j=b+32
aa= *_i64(a,uint32(j)+8)
*_i64(a,uint32(b)+8)=aa
ab= *_i64(a,uint32(j))
*_i64(a,uint32(b))=ab
am= *_f64(a,uint32(l1)+32)
N= *_f64(a,uint32(b))
an= *_f64(a,uint32(l1))
O= *_f64(a,uint32(b)+8)
ao= *_f64(a,uint32(l1)+16)
*_f64(a,uint32(j))=base.F64_add(am,base.F64_add(base.F64_mul(N,an),base.F64_mul(O,ao)))
ap= *_f64(a,uint32(l1)+40)
aq= *_f64(a,uint32(l1)+8)
ar= *_f64(a,uint32(l1)+24)
*_f64(a,uint32(j)+8)=base.F64_add(ap,base.F64_add(base.F64_mul(N,aq),base.F64_mul(O,ar)))
k=b+48
ac= *_i64(a,uint32(k)+8)
*_i64(a,uint32(b)+8)=ac
ad= *_i64(a,uint32(k))
*_i64(a,uint32(b))=ad
as= *_f64(a,uint32(l1)+32)
P= *_f64(a,uint32(b))
at= *_f64(a,uint32(l1))
Q= *_f64(a,uint32(b)+8)
au= *_f64(a,uint32(l1)+16)
*_f64(a,uint32(k))=base.F64_add(as,base.F64_add(base.F64_mul(P,at),base.F64_mul(Q,au)))
av= *_f64(a,uint32(l1)+40)
aw= *_f64(a,uint32(l1)+8)
ax= *_f64(a,uint32(l1)+24)
*_f64(a,uint32(k)+8)=base.F64_add(av,base.F64_add(base.F64_mul(P,aw),base.F64_mul(Q,ax)))
l=b- -64
ae= *_i64(a,uint32(l)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(l))
*_i64(a,uint32(b))=af
ay= *_f64(a,uint32(l1)+32)
R= *_f64(a,uint32(b))
az= *_f64(a,uint32(l1))
S= *_f64(a,uint32(b)+8)
aA= *_f64(a,uint32(l1)+16)
*_f64(a,uint32(l))=base.F64_add(ay,base.F64_add(base.F64_mul(R,az),base.F64_mul(S,aA)))
aB= *_f64(a,uint32(l1)+40)
aC= *_f64(a,uint32(l1)+8)
aD= *_f64(a,uint32(l1)+24)
*_f64(a,uint32(l)+8)=base.F64_add(aB,base.F64_add(base.F64_mul(R,aC),base.F64_mul(S,aD)))
n= *_f64(a,uint32(b)+64)
o= *_f64(a,uint32(b)+48)
p= *_f64(a,uint32(b)+32)
q= *_f64(a,uint32(b)+16)
if base.F64_lt(p,q)!=0{z=p
}else{z=q
}
if base.F64_lt(o,z)!=0{A=o
}else{A=z
}
if base.F64_lt(n,A)!=0{T=n
}else{T=A
}
h=base.F64_floor(T)
if 18437736874454810623<uint64(base.I64_reinterpret_f64(h)<<1){c=d
}else{r= *_f64(a,uint32(b)+72)
s= *_f64(a,uint32(b)+56)
t= *_f64(a,uint32(b)+40)
u= *_f64(a,uint32(b)+24)
if base.F64_lt(t,u)!=0{B=t
}else{B=u
}
if base.F64_gt(B,s)!=0{C=s
}else{C=B
}
if base.F64_gt(C,r)!=0{U=r
}else{U=C
}
i=base.F64_floor(U)
if 18437736874454810623<uint64(base.I64_reinterpret_f64(i)<<1){c=d
}else{if base.F64_gt(p,q)!=0{D=p
}else{D=q
}
if base.F64_gt(o,D)!=0{E=o
}else{E=D
}
if base.F64_lt(E,n)!=0{V=n
}else{V=E
}
v=base.F64_sub(base.F64_ceil(V),h)
if 18437736874454810623<uint64(base.I64_reinterpret_f64(v)<<1){c=d
}else{if base.F64_gt(t,u)!=0{F=t
}else{F=u
}
if base.F64_lt(F,s)!=0{G=s
}else{G=F
}
if base.F64_lt(G,r)!=0{W=r
}else{W=G
}
w=base.F64_sub(base.F64_ceil(W),i)
if 18437736874454810623<uint64(base.I64_reinterpret_f64(w)<<1){c=d
}else{if base.F64_lt(h,float64(-2.147483648e+09))!=0{c=d
}else{if base.F64_gt(h,float64(2.147483647e+09))!=0{c=d
}else{if base.F64_lt(i,float64(-2.147483648e+09))!=0{c=d
}else{if base.F64_gt(i,float64(2.147483647e+09))!=0{c=d
}else{if base.F64_lt(v,float64(0))!=0{c=d
}else{if base.F64_gt(v,float64(2.147483647e+09))!=0{c=d
}else{if base.F64_lt(w,float64(0))!=0{c=d
}else{if base.F64_gt(w,float64(2.147483647e+09))!=0{c=d
}else{f=base.I32_trunc_sat_f64_s(h)
x=base.I32_trunc_sat_f64_s(v)
if base.B2i32(f<0)&base.B2i32(f+2147483647<x)!=0{c=d
}else{if base.B2i32(f^2147483647<x)&base.B2i32(0<f)!=0{c=d
}else{g=base.I32_trunc_sat_f64_s(i)
y=base.I32_trunc_sat_f64_s(w)
if base.B2i32(g<0)&base.B2i32(g+2147483647<y)!=0{c=d
}else{if base.B2i32(g^2147483647<y)&base.B2i32(0<g)!=0{c=d
}else{*_i32(a,uint32(l2)+12)=y
*_i32(a,uint32(l2)+8)=x
*_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
c=1
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
m.G0=b+80
return c
}
func Fn2796(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,bP,b,ag,bQ,E,r,bR,bS,bT,ah,ai,bU,aj,ak,bV int32
var bW,bX,al,c,bY,U,s,bZ,b0,b1,am,an,b2,ao,ap,b3 int32
var b4,b5,aq,d,b6,V,b7,ar,b8,b9,t,u,v,as,ca,F int32
var cb,f,G,at,cc,cd,ce,o,cf,cg,g,ch,W,ci,au,H int32
var X,cj,av,ck,cl,aw,I,ax,cm,w,x,ay,cn,Y,az,aA int32
var co,aB,cp,aC,aD,aE,J,aF,K,aG,aH,aI,aJ,aK,aL,h int32
var i,aM,aN,aO,aP,aQ,aR,aS,aT,cq,cr,cs,e,ct,cu,cv int32
var cw,p,cx,cy,y,cz,Z,cA,aU,L,aa,cB,aV,cC,cD,aW int32
var N,aX,cE,z,A,aY,cF,ab,aZ,a0,cG,a1,cH,a2,a3,a4 int32
var O,a5,P,a6,a7,a8,a9,ba,bb,j,k,bc,bd,be,bf,bg int32
var bh,bi,bj,cI,cJ,cK,q,cL,cM,B,cN,ac,cO,bk,Q,ad int32
var cP,bl,cQ,cR,bm,R,bn,cS,C,D,bo,cT,ae,bp,bq,cU int32
var br,cV,bs,bt,bu,S,bv,T,bw,bx,by,bz,bA,bB,l,n int32
var bC,bD,bE,bF,bG,bH,bI,bJ,cW,cX,cY,cZ int32
var c0,bK,bL,bM,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc int64
var dd,de,bN,df,dg,dh,di,dj,dk,dl,dm,dn,do,bO,dp,dq int64
var dr,ds,dt,du,dv,dw,dx,dy int64
af=0
bP=m.G0
b=bP-48
m.G0=b
*_i64(a,uint32(b)+32)=0
ag= *_i32(a,uint32(l0)+28)
if ag&-2!=2{goto m
}
E=1
r=l0+48
bR=Fn2785(m,r,b+44,E,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{goto n
}
U=2
s=l0- -64
bZ=Fn2785(m,s,b+40,U,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{goto o
}
if ag==2{goto f
}
V=l0+80
b7=int32(*_u8(a,uint32(l0)+88))
if b7==4{goto p
}
ar=3
b8=Fn11526(m,V,b+32,ar)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8!=0{goto f
}
t=V
u=9
v=ar
d:as=0
Fn11503(m,u,v,as,as,t)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
e:m.G0=b+48
return
f:F= *_i32(a,uint32(b)+40)
bK=0
cb=m.G0
f=cb-32
m.G0=f
*_i64(a,uint32(f)+8)=3
G=base.I32_wrap_i64(bK)&268435455
*_i32(a,uint32(f)+20)=G
*_i32(a,uint32(f)+24)=G
*_u32(a,uint32(f)+28)=uint32(bK)
if G!=0{goto q
}
at=base.B2i32(G!=0)
r: *_i32(a,uint32(f)+4)=at
*_i32(a,uint32(f)+16)=f+20
cc=Fn31598(m,F,f+4)
a=m.M
m.G0=f+32
if cc==0{goto s
}
bL= *_i64(a,uint32(b)+32)
if uint64(bL)<=2{goto t
}
Fn11511(m,3,9285142,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto e
m:Fn11502(m,2,3)
a=m.M
bQ=m.ExcPending
if bQ==0{t=af
u=1
v=af
goto d
}
a:return
n:bT= *(*int32)(unsafe.Add(a,_consts[8]))
if bT!=0{goto u
}
ah=int32(*_u8(a,uint32(r)+8))
if ah==10{goto v
}
aj=r
ak=ah
w:switch ak&255-2{case 0:goto x
case 1:goto y
case 2:goto z
case 3:goto A
case 4:goto B
case 5:goto C
case 6:goto D
case 7:goto E
case 8,9,13,15:goto F
case 10:goto G
case 11:goto H
case 12:goto I
case 14:goto J
case 16:goto K
case 17:goto L
default:al=8793884
}
M:c=al
b: *_i32(a,uint32(b)+16)=c
Fn11510(m,1,8752155,b+16)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
t=r
u=E
v=1
goto d
u:t=r
u=E
v=1
goto d
K:al=8787396
goto M
y:c=8879606
goto b
x:c=8905609
goto b
F:base.Wasm_trap_unreachable()
for{}
L:c=8524527
goto b
J:c=9023364
goto b
I:c=9017202
goto b
C:c=8423666
goto b
H:c=8952703
goto b
G:c=8952984
goto b
E:c=8987399
goto b
B:c=8850815
goto b
A:c=8524692
goto b
z:c=8482294
goto b
D:bV= *_i32(a,uint32(aj))
bW= *_i32(a,uint32(bV)+16)
bX= *_i32(a,uint32(bW)+4)
c=bX+20
goto b
v:ai= *_i32(a,uint32(r))
bU=int32(*_u8(a,uint32(ai)+16))
aj=ai+8
ak=bU
goto w
o:b1= *(*int32)(unsafe.Add(a,_consts[8]))
if b1!=0{t=s
u=E
v=U
goto d
}
am=int32(*_u8(a,uint32(s)+8))
if am==10{goto N
}
ao=s
ap=am
O:switch ap&255-2{case 0:goto P
case 1:goto Q
case 2:goto R
case 3:goto S
case 4:goto T
case 5:goto U
case 6:goto V
case 7:goto W
case 8,9,13,15:goto X
case 10:goto Y
case 11:goto Z
case 12:goto aa
case 14:goto ab
case 16:goto ac
case 17:goto ad
default:aq=8793884
}
ae:d=aq
c: *_i32(a,uint32(b))=d
Fn11510(m,2,8752155,b)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
t=s
u=E
v=U
goto d
ac:aq=8787396
goto ae
Q:d=8879606
goto c
P:d=8905609
goto c
X:base.Wasm_trap_unreachable()
for{}
ad:d=8524527
goto c
ab:d=9023364
goto c
aa:d=9017202
goto c
U:d=8423666
goto c
Z:d=8952703
goto c
Y:d=8952984
goto c
W:d=8987399
goto c
T:d=8850815
goto c
S:d=8524692
goto c
R:d=8482294
goto c
V:b3= *_i32(a,uint32(ao))
b4= *_i32(a,uint32(b3)+16)
b5= *_i32(a,uint32(b4)+4)
d=b5+20
goto c
N:an= *_i32(a,uint32(s))
b2=int32(*_u8(a,uint32(an)+16))
ao=an+8
ap=b2
goto O
p:c0= *_i64(a,uint32(V))
*_i64(a,uint32(b)+32)=c0
goto f
q:at=2
goto r
s:cd= *(*int32)(unsafe.Add(a,_consts[18]))
Fn11514(m,cd,2,8698491,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto e
t:switch base.I32_wrap_i64(bL)-1{case 0:goto af
case 1:goto ag
default:}
o= *(*int32)(unsafe.Add(a,_consts[19]))
cf= *_i32(a,uint32(o)+24)
cg= *_i32(a,uint32(o)+16)
g=Fn11462(m,(cf-int32(uint32(cg^-1)>>30)&1)<<4- -64)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
bM=0
*_i64(a,uint32(g)+8)=bM
*_i64(a,uint32(g))=bM
W=g+16
Fn13598(m,W,o)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
au=0
*_i32(a,uint32(W)+24)=au
H= *_i32(a,uint32(o)+24)
if H==au{goto g
}
X=g+48
cj=int32(*_u8(a,uint32(o)+19))
if cj&2==0{goto j
}
av= *_i32(a,uint32(o)+216)
if av==0{goto j
}
ck= *(*int32)(unsafe.Add(a,_consts[20]))
cl= *_i32(a,uint32(ck+av))
aw=cl
ah:I= *_i32(a,uint32(aw))
ax=I+H<<4
cm=int32(*_u8(a,uint32(o)))
if cm!=1{goto ai
}
aE=H&3
if aE!=0{goto aj
}
aK=X
aL=I
ak:if uint32((H-1)&268435455)<3{goto g
}
h=aK
i=aL
al:c3= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=c3
c4= *_i64(a,uint32(i))
*_i64(a,uint32(h))=c4
aM=24
c5= *_i64(a,uint32(i+aM))
*_i64(a,uint32(h+aM))=c5
aN=16
c6= *_i64(a,uint32(i+aN))
*_i64(a,uint32(h+aN))=c6
aO=40
c7= *_i64(a,uint32(i+aO))
*_i64(a,uint32(h+aO))=c7
aP=32
c8= *_i64(a,uint32(i+aP))
*_i64(a,uint32(h+aP))=c8
aQ=48
c9= *_i64(a,uint32(i+aQ))
*_i64(a,uint32(h+aQ))=c9
aR=56
da= *_i64(a,uint32(i+aR))
*_i64(a,uint32(h+aR))=da
aS= -64
aT=i-aS
if aT!=ax{h=h-aS
i=aT
goto al
}
g:Fn14160(m,g)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=W
cr= *_i32(a,uint32(b)+44)
cs=m.G0
e=cs-32
m.G0=e
Fn14153(m,e+16,e)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn14154(m,e+16,e,cr,F)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if g!=0{goto am
}
an:Fn31597(m,e+16)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn31597(m,e)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
m.G0=e+32
goto e
ag:q= *(*int32)(unsafe.Add(a,_consts[19]))
cL= *_i32(a,uint32(q)+24)
cM= *_i32(a,uint32(q)+16)
B=Fn11462(m,(cL-int32(uint32(cM^-1)>>30)&1)<<4- -64)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
bO=0
*_i64(a,uint32(B)+8)=bO
*_i64(a,uint32(B))=bO
ac=B+16
Fn13598(m,ac,q)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
bk=0
*_i32(a,uint32(ac)+24)=bk
Q= *_i32(a,uint32(q)+24)
if Q==bk{goto h
}
ad=B+48
cP=int32(*_u8(a,uint32(q)+19))
if cP&2==0{goto k
}
bl= *_i32(a,uint32(q)+216)
if bl==0{goto k
}
cQ= *(*int32)(unsafe.Add(a,_consts[20]))
cR= *_i32(a,uint32(cQ+bl))
bm=cR
ao:R= *_i32(a,uint32(bm))
bn=R+Q<<4
cS=int32(*_u8(a,uint32(q)))
if cS!=1{goto ap
}
bu=Q&3
if bu!=0{goto aq
}
bA=ad
bB=R
ar:if uint32((Q-1)&268435455)<3{goto h
}
l=bA
n=bB
as:dr= *_i64(a,uint32(n)+8)
*_i64(a,uint32(l)+8)=dr
ds= *_i64(a,uint32(n))
*_i64(a,uint32(l))=ds
bC=24
dt= *_i64(a,uint32(n+bC))
*_i64(a,uint32(l+bC))=dt
bD=16
du= *_i64(a,uint32(n+bD))
*_i64(a,uint32(l+bD))=du
bE=40
dv= *_i64(a,uint32(n+bE))
*_i64(a,uint32(l+bE))=dv
bF=32
dw= *_i64(a,uint32(n+bF))
*_i64(a,uint32(l+bF))=dw
bG=48
dx= *_i64(a,uint32(n+bG))
*_i64(a,uint32(l+bG))=dx
bH=56
dy= *_i64(a,uint32(n+bH))
*_i64(a,uint32(l+bH))=dy
bI= -64
bJ=n-bI
if bJ!=bn{l=l-bI
n=bJ
goto as
}
h:Fn14160(m,B)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=ac
cX= *_i32(a,uint32(b)+44)
Fn14155(m,0,B,cX,F,1)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto e
af:p= *(*int32)(unsafe.Add(a,_consts[19]))
cx= *_i32(a,uint32(p)+24)
cy= *_i32(a,uint32(p)+16)
y=Fn11462(m,(cx-int32(uint32(cy^-1)>>30)&1)<<4- -64)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
bN=0
*_i64(a,uint32(y)+8)=bN
*_i64(a,uint32(y))=bN
Z=y+16
Fn13598(m,Z,p)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
aU=0
*_i32(a,uint32(Z)+24)=aU
L= *_i32(a,uint32(p)+24)
if L==aU{goto i
}
aa=y+48
cB=int32(*_u8(a,uint32(p)+19))
if cB&2==0{goto l
}
aV= *_i32(a,uint32(p)+216)
if aV==0{goto l
}
cC= *(*int32)(unsafe.Add(a,_consts[20]))
cD= *_i32(a,uint32(cC+aV))
aW=cD
at:N= *_i32(a,uint32(aW))
aX=N+L<<4
cE=int32(*_u8(a,uint32(p)))
if cE!=1{goto au
}
a4=L&3
if a4!=0{goto av
}
ba=aa
bb=N
aw:if uint32((L-1)&268435455)<3{goto i
}
j=ba
k=bb
ax:dh= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=dh
di= *_i64(a,uint32(k))
*_i64(a,uint32(j))=di
bc=24
dj= *_i64(a,uint32(k+bc))
*_i64(a,uint32(j+bc))=dj
bd=16
dk= *_i64(a,uint32(k+bd))
*_i64(a,uint32(j+bd))=dk
be=40
dl= *_i64(a,uint32(k+be))
*_i64(a,uint32(j+be))=dl
bf=32
dm= *_i64(a,uint32(k+bf))
*_i64(a,uint32(j+bf))=dm
bg=48
dn= *_i64(a,uint32(k+bg))
*_i64(a,uint32(j+bg))=dn
bh=56
do= *_i64(a,uint32(k+bh))
*_i64(a,uint32(j+bh))=do
bi= -64
bj=k-bi
if bj!=aX{j=j-bi
k=bj
goto ax
}
i:Fn14160(m,y)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=Z
cJ= *_i32(a,uint32(b)+44)
Fn14155(m,0,y,cJ,F,2)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto e
j:aw=o+32
goto ah
ai:w=X
x=I
ay:ay=4
cn= *_i32(a,uint32(x+ay))
Y= *_i32(a,uint32(x))
az=8
aA= *_i32(a,uint32(x+az))
*_i32(a,uint32(w+az))=aA
*_i32(a,uint32(w+ay))=cn
*_i32(a,uint32(w))=Y
if aA&65280!=0{goto az
}
aA:aB=12
cp= *_i32(a,uint32(x+aB))
*_i32(a,uint32(w+aB))=cp
aC=16
aD=x+aC
if aD!=ax{w=w+aC
x=aD
goto ay
}
goto g
az:co= *_i32(a,uint32(Y))
*_i32(a,uint32(Y))=co+1
goto aA
aj:J=X
aF=aE
K=I
aB:c1= *_i64(a,uint32(K)+8)
*_i64(a,uint32(J)+8)=c1
c2= *_i64(a,uint32(K))
*_i64(a,uint32(J))=c2
aG=16
aH=J+aG
aI=K+aG
aJ=aF-1
if aJ!=0{J=aH
aF=aJ
K=aI
goto aB
}
aK=aH
aL=aI
goto ak
am:db= *_i64(a,uint32(g)+8)
dc= *_i64(a,uint32(e)+8)
*_i64(a,uint32(g)+8)=dc
dd= *_i64(a,uint32(g))
de= *_i64(a,uint32(e))
*_i64(a,uint32(g))=de
*_i64(a,uint32(e))=dd
*_i64(a,uint32(e)+8)=db
goto an
l:aW=p+32
goto at
au:z=aa
A=N
aC:aY=4
cF= *_i32(a,uint32(A+aY))
ab= *_i32(a,uint32(A))
aZ=8
a0= *_i32(a,uint32(A+aZ))
*_i32(a,uint32(z+aZ))=a0
*_i32(a,uint32(z+aY))=cF
*_i32(a,uint32(z))=ab
if a0&65280!=0{goto aD
}
aE:a1=12
cH= *_i32(a,uint32(A+a1))
*_i32(a,uint32(z+a1))=cH
a2=16
a3=A+a2
if a3!=aX{z=z+a2
A=a3
goto aC
}
goto i
aD:cG= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=cG+1
goto aE
av:O=aa
a5=a4
P=N
aF:df= *_i64(a,uint32(P)+8)
*_i64(a,uint32(O)+8)=df
dg= *_i64(a,uint32(P))
*_i64(a,uint32(O))=dg
a6=16
a7=O+a6
a8=P+a6
a9=a5-1
if a9!=0{O=a7
a5=a9
P=a8
goto aF
}
ba=a7
bb=a8
goto aw
k:bm=q+32
goto ao
ap:C=ad
D=R
aG:bo=4
cT= *_i32(a,uint32(D+bo))
ae= *_i32(a,uint32(D))
bp=8
bq= *_i32(a,uint32(D+bp))
*_i32(a,uint32(C+bp))=bq
*_i32(a,uint32(C+bo))=cT
*_i32(a,uint32(C))=ae
if bq&65280!=0{goto aH
}
aI:br=12
cV= *_i32(a,uint32(D+br))
*_i32(a,uint32(C+br))=cV
bs=16
bt=D+bs
if bt!=bn{C=C+bs
D=bt
goto aG
}
goto h
aH:cU= *_i32(a,uint32(ae))
*_i32(a,uint32(ae))=cU+1
goto aI
aq:S=ad
bv=bu
T=R
aJ:dp= *_i64(a,uint32(T)+8)
*_i64(a,uint32(S)+8)=dp
dq= *_i64(a,uint32(T))
*_i64(a,uint32(S))=dq
bw=16
bx=S+bw
by=T+bw
bz=bv-1
if bz!=0{S=bx
bv=bz
T=by
goto aJ
}
bA=bx
bB=by
goto ar
}
func Fn3014(m*base.Module,l0 int32,l1 int32){a:=m.M
var R,S,T,b,U,V,W,X,Y,Z,h,d,aa,ab,c,ac int32
var e,f,ad,i,ae,af,ag,ah,ai,v,l,w,j,x,g,aj int32
var y,ak,n,al,am,z,an,ao,ap,A,aq,ar,as,B,at,au int32
var r,C,s,D,av,E,aw,ax,F,G,ay,H,az,aA,aB,aC int32
var o,aD,I,aE,aF,aG,aH,J,aI,aJ,aK,aL,aM,aN,aO,aP int32
var aQ,K,aR,aS,aT,t,aU,aV,aW,L,aX,aY,k,aZ,N,O int32
var p,q,P,a0,a1,u,a2,a3,Q,a4,a5 int32
R=m.G0
S=m.G4
if R-S<65536{goto d
}
T=m.G0
b=T-32
m.G0=b
U= *_i32(a,uint32(l0)+28)
V=0
*_u8(a,uint32(b)+27)=uint8(V)
W= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+4)=W
*_i32(a,uint32(b)+8)=b+27
*_i32(a,uint32(b))=b+28
X=Fn11538(m,U,9136265,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X== -1{goto b
}
Z= *_i32(a,uint32(b)+28)
h= *_i32(a,uint32(Z))
d=h-20
aa= *_i32(a,uint32(d))
if aa==0{goto e
}
c=h-24
ac= *_i32(a,uint32(c))
e= *_i32(a,uint32(ac)+32)
f=Fn11462(m,(e+28)&-8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i64(a,uint32(f))=94489280513
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
i=f+20
ae= *_i32(a,uint32(d))
af= *_i32(a,uint32(c))
ag= *_i32(a,uint32(af)+12)
m.T0[ag].(func(*base.Module,int32,int32))(m,i,ae)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u8(a,uint32(h-16)))
if ai&1!=0{goto f
}
g:aT=0
*_u8(a,uint32(e+i))=uint8(aT)
t= *_i32(a,uint32(d))
aU= *_i32(a,uint32(c))
aV= *_i32(a,uint32(aU)+48)
if aV!=0{goto h
}
L=t
i:Fn11415(m,L)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(d))=0
aY=int32(*_u8(a,uint32(b)+27))
if aY==1{goto j
}
k=Fn11465(m,e,2,24)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
N=e<<1
*_i32(a,uint32(k)+16)=N
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
O=k+20
if e!=0{goto k
}
c:a4=0
*_u8(a,uint32(N+O))=uint8(a4)
Fn11415(m,f)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=k
b:m.G0=b+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:Fn11510(m,1,8450104,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
f:v= *_i32(a,uint32(c))
l= *_i32(a,uint32(v)+36)
if l!=0{goto l
}
H=v
m:az= *_i32(a,uint32(d))
aA= *_i32(a,uint32(H)+4)
m.T0[aA].(func(*base.Module,int32,int32))(m,az,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(d))
o=h-8
aD= *_i32(a,uint32(o))
I= *_i32(a,uint32(c))
aE= *_i32(a,uint32(I)+36)
aF= *_i32(a,uint32(I)+8)
m.T0[aF].(func(*base.Module,int32,int32,int32))(m,aC,aD,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(d))
J= *_i32(a,uint32(c))
aI= *_i32(a,uint32(J)+32)
aJ= *_i32(a,uint32(J)+8)
m.T0[aJ].(func(*base.Module,int32,int32,int32))(m,aH,i,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(d))
aM= *_i32(a,uint32(c))
aN= *_i32(a,uint32(aM)+12)
m.T0[aN].(func(*base.Module,int32,int32))(m,i,aL)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(o))
aQ= *_i32(a,uint32(c))
K= *_i32(a,uint32(aQ)+36)
if K!=0{goto n
}
o:aR= *_i32(a,uint32(o))
Fn11415(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(o))=0
goto g
l:w=l&3
j=h-8
x=0
if 4<=uint32(l){goto p
}
C=x
q:s=C
D=w
r:av= *_i32(a,uint32(j))
E=av+s
aw=int32(*_u8(a,uint32(E)))
ax=aw^106
*_u8(a,uint32(E))=uint8(ax)
F=1
G=D-F
if G!=0{s=s+F
D=G
goto r
}
s:ay= *_i32(a,uint32(c))
H=ay
goto m
p:g=x
t:aj= *_i32(a,uint32(j))
y=aj+g
ak=int32(*_u8(a,uint32(y)))
n=106
al=ak^n
*_u8(a,uint32(y))=uint8(al)
am= *_i32(a,uint32(j))
z=am+g+1
an=int32(*_u8(a,uint32(z)))
ao=an^n
*_u8(a,uint32(z))=uint8(ao)
ap= *_i32(a,uint32(j))
A=ap+g+2
aq=int32(*_u8(a,uint32(A)))
ar=aq^n
*_u8(a,uint32(A))=uint8(ar)
as= *_i32(a,uint32(j))
B=as+g+3
at=int32(*_u8(a,uint32(B)))
au=at^n
*_u8(a,uint32(B))=uint8(au)
r=g+4
if l&-4!=r{g=r
goto t
}
if w==0{goto s
}
C=r
goto q
n:base.MemoryFill(m,aP,int32(0),K)
goto o
h:aW=int32(*_u8(a,uint32(t-1)))
L=t-aW
goto i
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
goto b
k:p=O
q=i
P=e
u:a0=int32(*_u8(a,uint32(q)))
a1=int32(*_u8(a,uint32(int32(uint32(a0)>>4))+uint32(_consts[22])))
*_u8(a,uint32(p))=uint8(a1)
u=1
a2=int32(*_u8(a,uint32(q)))
a3=int32(*_u8(a,uint32(a2&15)+uint32(_consts[22])))
*_u8(a,uint32(p+u))=uint8(a3)
Q=P-u
if Q!=0{p=p+2
q=q+u
P=Q
goto u
}
goto c
goto c
}
func Fn3054(m*base.Module,l0 int32,l1 int32){a:=m.M
var aQ,b,aR,aS,aT,i,ag,ah,ai,j,k,aj,aU,ak,aV,al int32
var l,am,n,an,aW,o,p,ao,ap,q,r,aq,aX,ar,aY,as int32
var s,at,t,au,aZ,u,v,av,aw,w,x,ax,a0,ay,a1,az int32
var y,aA,z,aB,a2,aC,aD,aE,aF,A,B,aG,a3,aH,a4,aI int32
var C,aJ,D,E,a5,F,a6,G,a7,H,I,c,d,a8,aK,a9 int32
var ba,bb,J,bc,K,bd,L,be,N,aL,bf,O,bg,P,bh,Q int32
var bi,R,aM,bj,S,bk,T,bl,U,bm,V,aN,bn,W,bo,X int32
var bp,Y,bq,Z,aa,e,f,br,aO,bs,ab,bt,ac,bu,ad,bv int32
var ae,af,g,h,bw,aP,bx int32
aQ=m.G0
b=aQ-16
m.G0=b
*_i32(a,uint32(b)+12)=0
aR= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
aS=Fn11538(m,aR,9198470,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS== -1{goto b
}
i= *_i32(a,uint32(b)+12)
if i==0{goto c
}
ag= *_i32(a,uint32(i)+16)
if ag==3{goto o
}
o=i
p=ag
p:if p==14{goto q
}
u=o
v=p
r:if v==15{goto s
}
aC=u
aD=v
t:if aD!=17{goto d
}
aE=aC+20
aF=8855985
if aE==aF{goto u
}
A=aE
B=aF
aG=17
v:a3=int32(*_u8(a,uint32(A)))
aH=int32(*_u8(a,uint32(a3)+uint32(_consts[23])))
a4=int32(*_u8(a,uint32(B)))
aI=int32(*_u8(a,uint32(a4)+uint32(_consts[23])))
if aH==aI{goto w
}
D=aH-aI
e:if D!=0{goto d
}
E= *(*int32)(unsafe.Add(a,_consts[24]))
if E!=0{goto x
}
y:F= *(*int32)(unsafe.Add(a,_consts[25]))
if F!=0{goto z
}
A:G= *(*int32)(unsafe.Add(a,_consts[26]))
if G!=0{goto B
}
C:H=9370927
f:I=H
D:c=Fn37997(m,I)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
aK=d+20
if c!=0{goto E
}
F: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
a9=0
*_u8(a,uint32(c+aK))=uint8(a9)
b:m.G0=b+16
return
a:return
d: *_i32(a,uint32(l1)+8)=2
goto b
G:ab= *(*int32)(unsafe.Add(a,_consts[27]))
if ab!=0{goto H
}
I:ac= *(*int32)(unsafe.Add(a,_consts[28]))
if ac!=0{goto J
}
K:ad= *(*int32)(unsafe.Add(a,_consts[26]))
if ad!=0{goto L
}
M:ae=9370927
g:af=ae
N:g=Fn37997(m,af)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
aP=h+20
if g!=0{goto O
}
P: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=h
bx=0
*_u8(a,uint32(g+aP))=uint8(bx)
goto b
Q:W= *(*int32)(unsafe.Add(a,_consts[29]))
if W!=0{goto R
}
S:X= *(*int32)(unsafe.Add(a,_consts[30]))
if X!=0{goto T
}
U:Y= *(*int32)(unsafe.Add(a,_consts[26]))
if Y!=0{goto V
}
W:Z=9370927
h:aa=Z
X:e=Fn37997(m,aa)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
aO=f+20
if e!=0{goto Y
}
Z: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
bs=0
*_u8(a,uint32(e+aO))=uint8(bs)
goto b
c:ba=Fn13254(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(l1))=ba
*_i32(a,uint32(l1)+8)=775
J= *(*int32)(unsafe.Add(a,_consts[29]))
if J!=0{goto aa
}
ab:K= *(*int32)(unsafe.Add(a,_consts[30]))
if K!=0{goto ac
}
ad:L= *(*int32)(unsafe.Add(a,_consts[26]))
if L!=0{goto ae
}
af:N=9370927
i:aL=N
ag:Fn11555(m,l1,8855674,14,aL)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[27]))
if O!=0{goto ah
}
ai:P= *(*int32)(unsafe.Add(a,_consts[28]))
if P!=0{goto aj
}
ak:Q= *(*int32)(unsafe.Add(a,_consts[26]))
if Q!=0{goto al
}
am:R=9370927
j:aM=R
an:Fn11555(m,l1,8855652,15,aM)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[24]))
if S!=0{goto ao
}
ap:T= *(*int32)(unsafe.Add(a,_consts[25]))
if T!=0{goto aq
}
ar:U= *(*int32)(unsafe.Add(a,_consts[26]))
if U!=0{goto as
}
at:V=9370927
k:aN=V
au:Fn11555(m,l1,8855985,17,aN)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto b
o:ah=i+20
ai=8796765
if ah==ai{goto av
}
j=ah
k=ai
aj=3
aw:aU=int32(*_u8(a,uint32(j)))
ak=int32(*_u8(a,uint32(aU)+uint32(_consts[23])))
aV=int32(*_u8(a,uint32(k)))
al=int32(*_u8(a,uint32(aV)+uint32(_consts[23])))
if ak==al{goto ax
}
n=ak-al
l:if n==0{goto c
}
an= *_i32(a,uint32(b)+12)
aW= *_i32(a,uint32(an)+16)
o=an
p=aW
goto p
av:n=0
goto l
ay:n=0
goto l
ax:l=1
am=aj-l
if am!=0{j=j+l
k=k+l
aj=am
goto aw
}
goto ay
q:ao=o+20
ap=8855674
if ao==ap{goto az
}
q=ao
r=ap
aq=14
aA:aX=int32(*_u8(a,uint32(q)))
ar=int32(*_u8(a,uint32(aX)+uint32(_consts[23])))
aY=int32(*_u8(a,uint32(r)))
as=int32(*_u8(a,uint32(aY)+uint32(_consts[23])))
if ar==as{goto aB
}
t=ar-as
m:if t==0{goto Q
}
au= *_i32(a,uint32(b)+12)
aZ= *_i32(a,uint32(au)+16)
u=au
v=aZ
goto r
az:t=0
goto m
aC:t=0
goto m
aB:s=1
at=aq-s
if at!=0{q=q+s
r=r+s
aq=at
goto aA
}
goto aC
s:av=u+20
aw=8855652
if av==aw{goto aD
}
w=av
x=aw
ax=15
aE:a0=int32(*_u8(a,uint32(w)))
ay=int32(*_u8(a,uint32(a0)+uint32(_consts[23])))
a1=int32(*_u8(a,uint32(x)))
az=int32(*_u8(a,uint32(a1)+uint32(_consts[23])))
if ay==az{goto aF
}
z=ay-az
n:if z==0{goto G
}
aB= *_i32(a,uint32(b)+12)
a2= *_i32(a,uint32(aB)+16)
aC=aB
aD=a2
goto t
aD:z=0
goto n
aG:z=0
goto n
aF:y=1
aA=ax-y
if aA!=0{w=w+y
x=x+y
ax=aA
goto aE
}
goto aG
u:D=0
goto e
aH:D=0
goto e
w:C=1
aJ=aG-C
if aJ!=0{A=A+C
B=B+C
aG=aJ
goto v
}
goto aH
x:a5=int32(*_u8(a,uint32(E)))
if a5!=0{I=E
goto D
}
goto y
z:a6=int32(*_u8(a,uint32(F)))
if a6!=0{H=F
goto f
}
goto A
B:a7=int32(*_u8(a,uint32(G)))
if a7!=0{H=G
goto f
}
goto C
E:base.MemoryCopy(m,aK,I,c)
goto F
aa:bc=int32(*_u8(a,uint32(J)))
if bc!=0{aL=J
goto ag
}
goto ab
ac:bd=int32(*_u8(a,uint32(K)))
if bd!=0{N=K
goto i
}
goto ad
ae:be=int32(*_u8(a,uint32(L)))
if be!=0{N=L
goto i
}
goto af
ah:bg=int32(*_u8(a,uint32(O)))
if bg!=0{aM=O
goto an
}
goto ai
aj:bh=int32(*_u8(a,uint32(P)))
if bh!=0{R=P
goto j
}
goto ak
al:bi=int32(*_u8(a,uint32(Q)))
if bi!=0{R=Q
goto j
}
goto am
ao:bk=int32(*_u8(a,uint32(S)))
if bk!=0{aN=S
goto au
}
goto ap
aq:bl=int32(*_u8(a,uint32(T)))
if bl!=0{V=T
goto k
}
goto ar
as:bm=int32(*_u8(a,uint32(U)))
if bm!=0{V=U
goto k
}
goto at
R:bo=int32(*_u8(a,uint32(W)))
if bo!=0{aa=W
goto X
}
goto S
T:bp=int32(*_u8(a,uint32(X)))
if bp!=0{Z=X
goto h
}
goto U
V:bq=int32(*_u8(a,uint32(Y)))
if bq!=0{Z=Y
goto h
}
goto W
Y:base.MemoryCopy(m,aO,aa,e)
goto Z
H:bt=int32(*_u8(a,uint32(ab)))
if bt!=0{af=ab
goto N
}
goto I
J:bu=int32(*_u8(a,uint32(ac)))
if bu!=0{ae=ac
goto g
}
goto K
L:bv=int32(*_u8(a,uint32(ad)))
if bv!=0{ae=ad
goto g
}
goto M
O:base.MemoryCopy(m,aP,af,g)
goto P
}
func Fn3227(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,B,C,b,n,D,E,F,G,s,H,I,J,g,c,K int32
var k,L,t,N,o,O,e,P,Q,R,S,T,U,V,W,X int32
var Y,Z,aa,ab,ac,u,ad,f,ae,af,ag,v,ah,h,w,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,x,d,p,at,y,i int32
var au,av,aw,ax,q,ay,az,j,l,aA,aB,aC,aD,aE,aF,aG int32
var aH int32
var aI,z,aJ,r float64
_=aw
A=m.G0
B=m.G4
if A-B<65536{goto f
}
C=m.G0
b=C-32
m.G0=b
n=0
*_i32(a,uint32(b)+28)=n
*_i32(a,uint32(b)+24)=n
Fn3096(m,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+28)
F=int32(*_u8(a,uint32(l0)+24))
G= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+4)=G
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+8)=b+28
if F==8{goto g
}
s=0
h:H=Fn11539(m,E,s,8391944,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto b
}
J= *_i32(a,uint32(b)+24)
g= *_i32(a,uint32(J))
c=g-32
Fn3096(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
k=g-24
L= *_i32(a,uint32(k))
if L==0{goto i
}
o= *_i32(a,uint32(b)+28)
O=int32(*_u8(a,uint32(o)+8))
if O==7{goto j
}
aJ=Fn3166(m,o,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(g-28))
if ar<=0{r=aJ
goto d
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:s=l0+16
goto h
i:t=0
Fn13876(m,t,8656298,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
d:as= *_i32(a,uint32(k))
x=0
d=g-28
p=Fn33814(m,as,r,x,x,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
y= *_i32(a,uint32(d))
if y!=15{j=0
l=y
goto c
}
*_i32(a,uint32(d))=0
i=Fn11462(m,p<<1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(k))
aw=Fn33814(m,av,r,i,p,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
q= *_i32(a,uint32(d))
if i==0{goto k
}
if q<=0{j=i
l=q
goto c
}
Fn11415(m,i)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(d))
j=i
l=az
c: *(*int32)(unsafe.Add(a,_consts[32]))=l
aA= *_i32(a,uint32(d))
if 0<aA{goto l
}
aC=Fn3090(m,j,p,d)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn11415(m,j)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[32]))=aF
aG= *_i32(a,uint32(d))
if 0<aG{goto m
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=aC
goto b
j:e= *_i32(a,uint32(o))
if e!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
p:Q=Fn3228(m,e,8683834,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn3228(m,e,8711991,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn3228(m,e,8635301,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn3228(m,e,8747107,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn3228(m,e,9116005,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn3228(m,e,8424457,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(k))
u=Fn33817(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=g-28
ae= *_i32(a,uint32(f))
if 0<ae{h=0
goto e
}
af= *_i32(a,uint32(u))
ag= *_i32(a,uint32(af)+12)
v=m.T0[ag].(func(*base.Module,int32)int32)(m,u)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if v!=0{h=v
goto e
}
*_i32(a,uint32(f))=7
h=0
e:w= *_i32(a,uint32(f))
if w!=0{goto q
}
aj= *_i32(a,uint32(f))
if aj<=0{goto r
}
s:aI=Fn33792(m,h,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn32794(m,h)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
z=aI
t:an= *_i32(a,uint32(f))
*(*int32)(unsafe.Add(a,_consts[32]))=an
ao= *_i32(a,uint32(f))
if ao<=0{r=z
goto d
}
Fn3104(m,c,9062054)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:P= *_i32(a,uint32(e)+24)
if P!=0{goto p
}
goto o
q:Fn3102(m,c,w,8684472)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
z=float64(0)
goto t
r:Fn31691(m,h,Q+1900,S,aa,U,W,Y)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto s
k:j=0
l=q
goto c
l:Fn3104(m,c,9062077)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:Fn3104(m,c,9370580)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3998(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,t,u,h,i,b,d,e,j,v,w,x,k,l,n int32
var y,z,A,B,C,o,D,E,p,F,G,H,I,q,r,J int32
var K,c,L,N,O,s int32
f=0
g=int32(*_u8(a,uint32(l0)+41))
if g==f{goto g
}
u=0
*_u8(a,uint32(l0)+41)=uint8(u)
h=f
i=1
h:b=g
d=i
e=h
c:if d==0{goto i
}
w= *_i32(a,uint32(l0)+44)
switch w{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
default:}
a:s= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(s){goto d
}
d=0
e=s
goto c
g:t= *_i32(a,uint32(l1))
h=t
i=0
goto h
d:return 3145727
i:j=1
*_i32(a,uint32(l1))=e+j
v=int32(*_u8(a,uint32(e)))
b=v
d=j
goto c
p:q=int32(*_u8(a,uint32(l0)+40))
switch q-36{case 0:goto q
default:case 4:goto r
}
e:r=0
*_u8(a,uint32(l0)+40)=uint8(r)
*_u8(a,uint32(l0)+41)=uint8(q)
*_u8(a,uint32(l0)+52)=uint8(r)
J= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+44)=J
K= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=K-1
return 2097151
o:switch b-36{case 0,4:goto s
default:}
G= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=G-1
H=0
*_u8(a,uint32(l0)+52)=uint8(H)
I= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+44)=I
return 2097151
n:if b==27{goto t
}
*_i32(a,uint32(l0)+44)=3
if 93<uint32((b-33)&255){goto u
}
E=int32(*_u8(a,uint32(l0)+40))
p=b+E*94-3135
*_i32(a,uint32(l0)+24)=p
F= *_i32(a,uint32(p<<2)+uint32(_consts[33]))
return F
m:if b==27{goto v
}
D=0
*_u8(a,uint32(l0)+52)=uint8(D)
if 93<uint32((b-33)&255){goto w
}
*_i32(a,uint32(l0)+44)=4
*_u8(a,uint32(l0)+40)=uint8(b)
goto a
l:if b==27{goto x
}
C=0
*_u8(a,uint32(l0)+52)=uint8(C)
if 63<=uint32((b-33)&255){goto y
}
o=b+65344
z:return o
k:if b!=27{goto A
}
*_i32(a,uint32(l0)+44)=5
goto a
j:if b==27{goto B
}
x=0
*_u8(a,uint32(l0)+52)=uint8(x)
k=2097151
if 254<=uint32((b-16)&255){goto C
}
l=b
D:if base.I32_extend8_s(b)<0{goto E
}
n=l
F:return n
B: *_i32(a,uint32(l0)+44)=5
goto a
C:l=k
goto D
E:n=k
goto F
f:B=0
*_u8(a,uint32(l0)+52)=uint8(B)
return 2097151
G:if base.I32_extend8_s(b)<0{goto f
}
A=0
*_u8(a,uint32(l0)+52)=uint8(A)
return b
H:z=0
*_u8(a,uint32(l0)+52)=uint8(z)
return 165
A:if uint32(b-14)<2{goto f
}
if b==92{goto H
}
if b!=126{goto G
}
y=0
*_u8(a,uint32(l0)+52)=uint8(y)
return 8254
x: *_i32(a,uint32(l0)+44)=5
goto a
y:o=2097151
goto z
v: *_i32(a,uint32(l0)+44)=5
goto a
w:return 2097151
t: *_i32(a,uint32(l0)+44)=5
return 2097151
u:return 2097151
s: *_u8(a,uint32(l0)+40)=uint8(b)
*_i32(a,uint32(l0)+44)=6
goto a
b: *_i32(a,uint32(l0)+48)=c
L=0
*_u8(a,uint32(l0)+40)=uint8(L)
*_i32(a,uint32(l0)+44)=c
N=int32(*_u8(a,uint32(l0)+52))
if N!=0{goto I
}
O=1
*_u8(a,uint32(l0)+52)=uint8(O)
goto a
J:c=1
goto b
q:if b&253==64{c=3
goto b
}
goto e
r:switch b-66{case 0:c=0
goto b
default:goto e
case 7:case 8:goto J
}
c=2
goto b
I:return 2097151
goto d
}
func Fn4875(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,f,R,b,q,S,T,U,V,W,X,Y,d,Z,aa int32
var ab,ac,ad,ae,r,af,s,t,u,v,ag,j,k,w,ah,x int32
var ai,l,y,z,A,B,aj,C,D,ak,n,E,al,o,F,G int32
var H,I,am,J,g,K,L,N,an,O,ao,p,P,e,Q int32
var h int64
c= *_i32(a,uint32(l0))
i=l1+20
f= *_i32(a,uint32(l1)+16)
R=m.G0
b=R-432
m.G0=b
q=Fn36487(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
switch q{case 0,15,21,22,23,24,25,32,42:goto c
default:e=q
}
b:m.G0=b+432
if e!=0{goto d
}
Q=0
e:return Q
c:T=int32(*_u8(a,uint32(c)+2))
if T&4!=0{goto f
}
W=Fn36478(m,c,i,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if c==0{goto g
}
Y= *_i32(a,uint32(c)+40)
d=Y+W*16800
h:Z=int32(*_u8(a,uint32(c)+1))
if Z&2!=0{goto i
}
*_i32(a,uint32(b)+364)=4
*_i64(a,uint32(b)+352)=0
*_i32(a,uint32(b)+360)=9607031
G= *_i32(a,uint32(c)+544)
if G!=0{goto j
}
H=0
k: *_i32(a,uint32(b)+368)=H
I= *_i32(a,uint32(c)+544)
if I==0{goto l
}
am= *_i32(a,uint32(I)+4)
J=am
m:g=2
*_i32(a,uint32(b)+420)=g
K=9836296
*_i32(a,uint32(b)+416)=K
*_i32(a,uint32(b)+412)=g
*_i32(a,uint32(b)+408)=K
*_i32(a,uint32(b)+404)=g
L=9436743
*_i32(a,uint32(b)+400)=L
*_i32(a,uint32(b)+396)=8
*_i32(a,uint32(b)+392)=9431547
*_i32(a,uint32(b)+388)=g
*_i32(a,uint32(b)+384)=L
*_i32(a,uint32(b)+380)=f
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+372)=J
N=Fn36455(m,d,b+352,9,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
switch N{case 0,9,11,12,14,15,16,21,22,23,24,25,32,37,42,48:goto n
default:e=N
goto b
}
a:return 0
f:U=Fn36462(m,c,28,9369805)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e=U
goto b
g:d=0
goto h
i:h=0
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=h
*_i64(a,uint32(b))=h
aa= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=aa+1
ab=128
*_u8(a,uint32(b))=uint8(ab)
ac=int32(*_u16(a,uint32(d)+28))
ad=Fn2321(m,ac)
a=m.M
*_i32(a,uint32(b)+12)=ad
ae=2
*_u8(a,uint32(b)+1)=uint8(ae)
r= *_i32(a,uint32(c)+544)
if r==0{goto o
}
af= *_i32(a,uint32(r)+4)
s=af
p:t=65535
u=(s+f)&t
v=8
ag=(u<<(uint(v)%32)|int32(uint32(u)>>(uint(v)%32)))&t
*_u16(a,uint32(b)+2)=uint16(ag)
*_i32(a,uint32(b)+24)=0
j=8
*_u16(a,uint32(b)+4)=uint16(j)
k=2678400
*_i32(a,uint32(b)+28)=int32(uint32((k^base.I32_rotr(k,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(k,j)
w= *_i32(a,uint32(c)+544)
if w==0{goto q
}
ah= *_i32(a,uint32(w)+4)
x=ah
r:ai=int32(*_u8(a,uint32(b)+4))
l=x+f+ai
y=8
*_i32(a,uint32(b)+8)=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(y)%32))^base.I32_rotr(l,y)
*_i32(a,uint32(b)+364)=32
*_i64(a,uint32(b)+352)=0
*_i32(a,uint32(b)+360)=b
z= *_i32(a,uint32(c)+544)
if z!=0{goto s
}
A=0
t: *_i32(a,uint32(b)+368)=A
B= *_i32(a,uint32(c)+544)
if B==0{goto u
}
aj= *_i32(a,uint32(B)+4)
C=aj
v: *_i32(a,uint32(b)+380)=f
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+372)=C
D=Fn36455(m,d,b+352,4,1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
switch D{case 0,9,11,12,14,15,16,21,22,23,24,25,32,37,42,48:goto w
default:e=D
goto b
}
o:s=0
goto p
q:x=0
goto r
s:A=z+8
goto t
u:C=0
goto v
w:n=0
E=Fn36535(m,d,n,n,n)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if E!=0{goto x
}
o=16
y:if o!=12{goto z
}
F=0
A:e=F
goto b
x:o=E
goto y
z:F=o
goto A
j:H=G+8
goto k
l:J=0
goto m
n:O=Fn36535(m,d,b,350,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if O!=14{goto B
}
p=0
C:if p==15{goto D
}
P=p
E:e=P
goto b
B:p=O
goto C
D:P=16
goto E
d:Q= -1
goto e
}
func Fn5560(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,b,Q,R,S,T,U,V,W,X,p,Y,f,Z,g,q int32
var aa,h,i,r,ab,ac,ad,ae,s,t,af,u,ag,ah,ai,aj int32
var ak,v,w,al,j,x,k,am,an,ao,ap,aq,ar,as,at,au int32
var av,y,z,aw,d,A,ax,ay,B,az,C,aA,aB,aC,l,aD int32
var D,aE,aF,E,aG,aH,aI,aJ,aK,aL,aM,aN,aO,F,aP,aQ int32
var aR,G,H,aS,n,I,J,aT,aU,aV,aW,aX,K,aY,L,aZ int32
var a0,a1,a2,a3,c int32
var N,O,e,a4,a5,P int64
_=T
o=1
if l2!=2{c=o
goto b
}
b= *_i32(a,uint32(l0)+4)
Q=int32(*_u8(a,uint32(l0)+14))
if Q&1==0{goto e
}
R=int32(*_u8(a,uint32(b)+8))
if R&2!=0{goto e
}
S= *_i32(a,uint32(b)+4)
T=Fn22903(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(b)+8))
W=V|2
*_u8(a,uint32(b)+8)=uint8(W)
e:X= *_i32(a,uint32(l1)+68)
if X==0{c=o
goto b
}
N= *_i64(a,uint32(l1)+32)
if N== -1{goto h
}
e=N
i:af=int32(*_u16(a,uint32(l1)+64))
switch af{case 0:goto j
case 1,5:goto k
default:case 3:goto l
case 4:c=0
goto b
}
G=int32(*_u8(a,uint32(l1)+8))
if G==10{goto m
}
n=l1
I=G
n:switch I&255-1{case 0:goto o
default:case 5:P=e
goto p
}
aW=Fn13648(m,n)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto c
}
a5= *_i64(a,uint32(l1)+32)
P=a5
p:K=1
aY= *_i32(a,uint32(b)+4)
L= *_i32(a,uint32(n))
aZ= *_i32(a,uint32(L)+16)
a0=Fn23025(m,aY,base.I32_wrap_i64(P)+K,L+20,aZ,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{c=K
goto b
}
q:a2= *_i32(a,uint32(l0)+64)
Fn5529(m,a2,l0,9121568,192)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c:c=0
b:return c
a:return 0
h:p= *_i32(a,uint32(b)+4)
Y= *_i32(a,uint32(l1)+40)
f=Y+20
if f==0{goto d
}
Z=Fn37997(m,f)
a=m.M
if p==0{goto d
}
g= *_i32(a,uint32(p)+128)
if g==0{goto d
}
q=Z&1073741823
aa= *_i32(a,uint32(g)+4)
h=2
r:i=g+h<<2
r=i+8
ab=Fn38000(m,r,f,q)
a=m.M
if ab!=0{goto f
}
ac=int32(*_u8(a,uint32(q+r)))
if ac!=0{goto f
}
ad= *_i32(a,uint32(i))
t=ad
s:O=base.I64_extend_i32_s(t-1)
*_i64(a,uint32(l1)+32)=O
e=O
goto i
d:t=0
goto s
f:ae= *_i32(a,uint32(i+4))
s=ae+h
if s<aa{h=s
goto r
}
goto d
l:y=int32(*_u8(a,uint32(l1)+8))
if y==10{goto t
}
d=l1
A=y
u:switch A&255-1{case 0:goto v
default:case 5:goto g
case 8:goto w
}
aL=Fn13648(m,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{c=0
goto b
}
g:aN= *_i32(a,uint32(b)+4)
aO= *_i32(a,uint32(l1)+32)
F= *_i32(a,uint32(d))
aP= *_i32(a,uint32(F)+16)
aQ=Fn23020(m,aN,aO+1,F+20,aP,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
return base.B2i32(aQ==0)
k:v=int32(*_u8(a,uint32(l1)+8))
if v==10{goto x
}
j=l1
x=v
y:k=1
if x==k{goto z
}
Fn13640(m,j)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+4)
ar= *_i32(a,uint32(l1)+32)
a4= *_i64(a,uint32(j))
as=Fn23023(m,aq,ar+1,a4)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{c=k
goto b
}
A:au= *_i32(a,uint32(l0)+64)
Fn5529(m,au,l0,9121568,130)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
j:u=1
ag= *_i32(a,uint32(b)+4)
ah=Fn23024(m,ag,base.I32_wrap_i64(e)+u)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{c=u
goto b
}
aj= *_i32(a,uint32(l0)+64)
Fn5529(m,aj,l0,9121568,104)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto c
x:w= *_i32(a,uint32(l1))
al=int32(*_u8(a,uint32(w)+16))
j=w+8
x=al
goto y
z:am= *_i32(a,uint32(b)+4)
an=Fn23024(m,am,base.I32_wrap_i64(e)+1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto A
}
c=k
goto b
v:E=1
aG= *_i32(a,uint32(b)+4)
aH=Fn23024(m,aG,base.I32_wrap_i64(e)+E)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{c=E
goto b
}
aJ= *_i32(a,uint32(l0)+64)
Fn5529(m,aJ,l0,9121568,154)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto c
w:ax= *(*int32)(unsafe.Add(a,_consts[10]))
ay= *(*int32)(unsafe.Add(a,_consts[11]))
B=Fn13506(m,d,8783558,ax,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if B!=0{goto B
}
aE= *_i32(a,uint32(l0)+64)
Fn5342(m,aE,l0,9388305,8987261)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto c
t:z= *_i32(a,uint32(l1))
aw=int32(*_u8(a,uint32(z)+16))
d=z+8
A=aw
goto u
B:C=Fn11229(m,B,-1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn13803(m,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[12]))
if C!=0{goto C
}
l=aC
D: *_i32(a,uint32(d))=l
aD= *_i32(a,uint32(l)+4)
if aD&64!=0{goto E
}
D=262
F: *_i32(a,uint32(d)+8)=D
goto g
C:l=C
goto D
E:D=6
goto F
o:J=1
aT= *_i32(a,uint32(b)+4)
aU=Fn23024(m,aT,base.I32_wrap_i64(e)+J)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{goto q
}
c=J
goto b
m:H= *_i32(a,uint32(l1))
aS=int32(*_u8(a,uint32(H)+16))
n=H+8
I=aS
goto n
}
func Fn5981(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,T,b,U,c,n,o,V,p,e,q,r,s,W,X,t int32
var u,v,w,Y,Z,aa,ab,ac,ad,ae,d,x,af,ag,ah int32
var y,z,A,B,f,C,g,h,D,i,j,E,k,F,G,H int64
var I,J,K,L,N,O,P,Q,R,S int64
_=ac
l=0
T=m.G0
b=T-48
m.G0=b
U= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(U-4))
*_i32(a,uint32(b)+44)=l
*_i64(a,uint32(b)+32)=0
n= *_i32(a,uint32(l0)+28)
if 2<=uint32(n){goto g
}
if n==0{goto d
}
e=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q!=6{goto h
}
r= *_i32(a,uint32(e))
*_i32(a,uint32(b)+44)=r
d=r
i:if d!=0{goto j
}
x=b+32
k:f= *_i64(a,uint32(x))
C=f+8709371129873690708
g=30
h= -4658895280553007687
D=(int64(uint64(C)>>(uint(g)%64))^C)*h
i=27
j= -7723592293110705685
E=(int64(uint64(D)>>(uint(i)%64))^D)*j
k=31
*_i64(a,uint32(c)+24)=int64(uint64(E)>>(uint(k)%64))^E
F=f-2691343689449507777
G=(int64(uint64(F)>>(uint(g)%64))^F)*h
H=(int64(uint64(G)>>(uint(i)%64))^G)*j
*_i64(a,uint32(c)+16)=int64(uint64(H)>>(uint(k)%64))^H
I=f+4354685564936845354
J=(int64(uint64(I)>>(uint(g)%64))^I)*h
K=(int64(uint64(J)>>(uint(i)%64))^J)*j
*_i64(a,uint32(c)+8)=int64(uint64(K)>>(uint(k)%64))^K
L=f-7046029254386353131
N=(int64(uint64(L)>>(uint(g)%64))^L)*h
O=(int64(uint64(N)>>(uint(i)%64))^N)*j
*_i64(a,uint32(c))=int64(uint64(O)>>(uint(k)%64))^O
a:m.G0=b+48
return
j:af= *_i32(a,uint32(d)+16)
if af==32{goto l
}
Fn11511(m,1,8850787,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
goto a
m:ae= *_i32(a,uint32(b)+44)
d=ae
goto i
d:Z=Fn5951(m,b,32,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z== -1{goto n
}
y= *_i64(a,uint32(b)+24)
z= *_i64(a,uint32(b)+16)
A= *_i64(a,uint32(b)+8)
B= *_i64(a,uint32(b))
if B!=0{goto e
}
if A!=0{goto e
}
if z!=0{goto e
}
if y==0{goto d
}
e: *_i64(a,uint32(c)+24)=y
*_i64(a,uint32(c)+16)=z
*_i64(a,uint32(c)+8)=A
*_i64(a,uint32(c))=B
goto a
f:Fn11503(m,t,v,0,w,u)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto a
g:o=1
Fn11502(m,0,o)
a=m.M
V=m.ExcPending
if V==0{p=0
t=o
u=p
v=l
w=p
goto f
}
b:return
o:s=1
W=Fn11533(m,e,b+44,b+32,s)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if W!=0{goto m
}
t=9
u=e
v=s
w=29
goto f
h:switch q-1{case 0:goto d
default:goto o
case 3:x=e
goto k
}
n:ab= *(*int32)(unsafe.Add(a,_consts[34]))
ac=Fn11970(m,ab,9072402,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
goto a
l:P= *_i64(a,uint32(d)+44)
Q= *_i64(a,uint32(d)+36)
R= *_i64(a,uint32(d)+28)
S= *_i64(a,uint32(d)+20)
if S!=0{goto c
}
if R!=0{goto c
}
if Q!=0{goto c
}
if P!=0{goto c
}
Fn11511(m,1,8583657,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
goto a
c: *_i64(a,uint32(c)+24)=P
*_i64(a,uint32(c)+16)=Q
*_i64(a,uint32(c)+8)=R
*_i64(a,uint32(c))=S
goto a
}
func Fn6436(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,ab,b,B,ac,t,ad,ae,C,D,af,E,F,ag,u,v int32
var w,x,ah,j,ai,aj,l,ak,al,G,am,y,H,an,ao,I int32
var f,J,z,ap,n,K,L,o,N,O,aq,ar,d,k,g,as int32
var P,at,au,Q,av,aw,ax,ay,az,aA,R,aB,S,T,U,h int32
var p,aC,aD,q,V,W,aE,aF,aG,X,aH,aI,Y,aJ,i int32
var r,A,Z,s,e,aK,aL,aa int64
c=0
ab=m.G0
b=ab-16
m.G0=b
*_i32(a,uint32(b)+8)=c
*_i64(a,uint32(b))=0
B= *_i32(a,uint32(l0)+28)
if B&-2!=2{goto k
}
t=l0+48
ad=int32(*_u8(a,uint32(l0)+56))
if ad==6{goto l
}
C=1
D=Fn11520(m,t,C)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if D!=0{E=D
goto e
}
u=t
v=4
w=C
x=9
f:Fn11503(m,x,w,0,v,u)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i= -1
b:m.G0=b+16
return i
m:j= *_i32(a,uint32(F))
if B!=2{goto n
}
aj= *_i32(a,uint32(j)+24)
if aj==0{goto g
}
e= -1
d=c
k=j+24
c:g=Fn6399(m,j)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if g==0{goto o
}
au= *_i32(a,uint32(k))
if d!=0{goto p
}
Q=3
q:Fn6483(m,b,au+(base.B2i32(0<=e)+Q),9174658,6)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn6526(m,b,E,l1,l4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if d==0{goto h
}
Fn6524(m,b,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if e<0{goto h
}
Fn6521(m,b,e)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
h:Fn6484(m,b,9221794,6)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aK=int64(*_u32(a,uint32(g)+24))
Fn6521(m,b,aK)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
R= *_i32(a,uint32(g)+20)
if R!=0{goto r
}
s:aH= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=aH
aI= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=aI
*_i32(a,uint32(l5))=g
i=0
goto b
k:Fn11502(m,2,3)
a=m.M
ac=m.ExcPending
if ac==0{u=c
v=0
w=c
x=1
goto f
}
a:return 0
e:F=l0- -64
ag=int32(*_u8(a,uint32(l0)+72))
if ag==7{goto m
}
u=F
v=6
w=2
x=9
goto f
l:ae= *_i32(a,uint32(t))
E=ae
goto e
g:Y=0
Fn10898(m,Y,2,9014891,Y)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
i= -1
goto b
t:l=j+24
r= -1
ak=int32(*_u8(a,uint32(l0)+88))
if ak==1{e=r
d=c
k=l
goto c
}
al=int32(*_u8(a,uint32(l0)+88))
switch al-6{case 0:goto u
case 1:goto v
default:}
G=0
Fn10898(m,G,2,8576247,G)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
i= -1
goto b
n:ai= *_i32(a,uint32(j)+24)
if ai!=0{goto t
}
goto g
u:ar= *_i32(a,uint32(l0)+80)
e=r
d=ar
k=l
goto c
v:y= *_i32(a,uint32(l0)+80)
H= *_i32(a,uint32(y)+20)
if H==0{e=r
d=c
k=l
goto c
}
an= *_i32(a,uint32(y)+8)
ao= *_i32(a,uint32(y)+16)
I=H
f=ao
J=0
A=r
z=c
w:if an&4!=0{goto x
}
ap= *_i32(a,uint32(f)+24)
n=ap
K=f+32
y:L=int32(*_u8(a,uint32(f)+8))
if L==0{s=A
o=z
goto i
}
if n==0{s=A
o=z
goto i
}
if L!=4{goto j
}
Z= *_i64(a,uint32(f))
if Z<0{goto j
}
s=Z
o=n
i:N=I-1
if N!=0{I=N
f=K
J=n
A=s
z=o
goto w
}
e=s
d=o
k=l
goto c
z:O=0
Fn10898(m,O,2,9436018,O)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
i= -1
goto b
x:n=J
K=f+16
goto y
j:goto z
o:P=0
Fn10898(m,P,2,8951723,P)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
i= -1
goto b
p:Q=4
goto q
r:aB= *_i32(a,uint32(g)+16)
S=0
T=S
U=R
h=aB
p=S
A:aC=int32(*_u8(a,uint32(g)+8))
if aC&4!=0{goto B
}
aD= *_i32(a,uint32(h)+24)
aL= *_i64(a,uint32(h)+16)
q=aD
aa=aL
V=p
W=h+32
C:aE=int32(*_u8(a,uint32(h)+8))
if aE==0{goto d
}
if q!=0{goto D
}
Fn6521(m,b,aa)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
d:X=U-1
if X!=0{T=q
U=X
h=W
p=V
goto A
}
goto s
B:q=T
aa=base.I64_extend_i32_u(p)
V=p+1
W=h+16
goto C
D:Fn6524(m,b,q)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto d
goto d
}
func Fn7555(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,Z,k,q,B,b,C,aa,r,ab,ac,D,s,c,ad,ae int32
var l,n,af,ag,E,t,u,v,w,F,o,ah,x,y,G,H int32
var I,J,K,ai,aj,d,ak,L,N,O,P,Q,al,p,am,an int32
var ao,ap,aq,R,ar,as,z,e,f,at,S,au,av,aw,g,h int32
var ax,T,ay,az,U,i,j,aA,V,aB,W,X,Y,aC,aD int32
A=0
Z=m.G0
k=Z-16
m.G0=k
*_i32(a,uint32(l0)+8)=1
if l2==A{goto b
}
q= *_i32(a,uint32(l2)+44)
if q==0{goto d
}
B=8991167
if q!=0{goto h
}
i:s=0
e:if s==0{goto d
}
*_i32(a,uint32(l0)+8)=1
b:m.G0=k+16
return l0
d:c= *_i32(a,uint32(l2)+12)
if c!=0{goto j
}
*_i32(a,uint32(l0)+8)=6
aD= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(l0))=aD
goto b
h:b=q
k:C= *_i32(a,uint32(b)+8)
if C==0{goto c
}
aa=Fn37990(m,C,8796988)
a=m.M
if aa!=0{goto c
}
r= *_i32(a,uint32(b)+36)
if r==0{goto l
}
ab= *_i32(a,uint32(r)+8)
ac=Fn37990(m,ab,B)
a=m.M
if ac==0{s=b
goto e
}
c:D= *_i32(a,uint32(b)+24)
if D!=0{b=D
goto k
}
goto i
l:if B|r!=0{goto c
}
s=b
goto e
j:ad= *_i32(a,uint32(c)+4)
switch ad-3{case 0:goto m
case 1:goto n
default:}
f:if l1!=0{goto o
}
Y=8707918
p: *_i32(a,uint32(k))=Y
Fn13870(m,1,8968961,k)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
n:az= *_i32(a,uint32(c)+24)
if az!=0{goto f
}
U= *_i32(a,uint32(c)+40)
i=Fn37997(m,U)
a=m.M
j=Fn11462(m,(i+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
V=j+20
if i!=0{goto q
}
r: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=j
aB=0
*_u8(a,uint32(i+V))=uint8(aB)
goto b
m:ae= *_i32(a,uint32(c)+24)
if ae!=0{goto f
}
l= *_i32(a,uint32(c)+40)
n=l
s:af=int32(*_u8(a,uint32(n)))
switch af{case 0:goto t
default:case 9,10,13:goto u
}
v:n=n+1
goto s
t:E=l-1
w:t=E+1
u=int32(*_u8(a,uint32(t)))
if u==32{E=t
goto w
}
if u!=0{goto x
}
J=l
K=0
y:ai=0
*_u8(a,uint32(K+J))=uint8(ai)
aj= *_i32(a,uint32(l2)+12)
d= *_i32(a,uint32(aj)+40)
ak= *(*int32)(unsafe.Add(a,_consts[35]))
if ak!=0{goto z
}
g=Fn37997(m,d)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
T=h+20
if g!=0{goto A
}
B: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=h
ay=0
*_u8(a,uint32(T+g))=uint8(ay)
goto b
u:ag=32
*_u8(a,uint32(n))=uint8(ag)
goto v
x:v=u
w=t
F=A
o=l
C:if v&255!=32{goto g
}
if F&255!=32{goto g
}
x=o
y=32
D:G=w+1
H=int32(*_u8(a,uint32(G)))
if H!=0{v=H
w=G
F=y
o=x
goto C
}
if y&255==32{goto E
}
I=0
F:J=x
K=I
goto y
g: *_u8(a,uint32(o))=uint8(v)
ah=int32(*_u8(a,uint32(w)))
x=o+1
y=ah
goto D
E:I= -1
goto F
z:if d==0{goto G
}
L=Fn37997(m,d)
a=m.M
N=0
if N<L{goto H
}
O=N
I:P=O
J:Q=Fn15089(m,d,P)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
p=Fn15087(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *(*int32)(unsafe.Add(a,_consts[35]))
ao=Fn15128(m,an,p,Q)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if 0<=ao{goto K
}
ar= *_i32(a,uint32(l2)+12)
as= *_i32(a,uint32(ar)+40)
z=as
L:e=Fn37997(m,z)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
S=f+20
if e!=0{goto M
}
N: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=f
au=0
*_u8(a,uint32(e+S))=uint8(au)
Fn15092(m,p)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn15092(m,Q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
G:P=0
goto J
H:O=L
goto I
a:return 0
K:if p==0{goto O
}
aq= *_i32(a,uint32(p))
R=aq
P:z=R
goto L
O:R=0
goto P
M:base.MemoryCopy(m,S,z,e)
goto N
A:base.MemoryCopy(m,T,d,g)
goto B
q:base.MemoryCopy(m,V,U,i)
goto r
o:W= *_i32(a,uint32(l1)+4)
if W!=0{goto Q
}
X=8707918
R:Y=X
goto p
Q:X=W
goto R
}
func Fn7973(m*base.Module,l0 int32,l1 int32){a:=m.M
var ez,k,eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,I,eL,aG int32
var aH,aI,eM,b,bp,aJ,bq,a1,eN,br,eO,bs,aK,bt,eP,eQ int32
var bu,bv,bw,bx,eR,by,bz,a2,D,bA,a3,bB,E,bC,a4,bD int32
var a5,bE,bF,bG,bH,bI,a6,bJ,bK,bL,bM,bN,bO,bP,bQ,a7 int32
var a8,bR,bS,bT,aL,bU,a9,eS,bV,eT,bW,bX,bY,eU,eV,bZ int32
var b0,b1,b2,eW,b3,b4,ba,F,b5,bb,b6,G,b7,bc,b8,bd int32
var b9,ca,cb,cc,cd,be,ce,cf,cg,ch,ci,cj,ck,cl,bf,bg int32
var cm,cn,eX,ar,J,eY,aM,eZ,e0,e1,co,e2 int32
var C,e3,e4,e5,e6,e7,e8,e9,fa,K,l,fb,fc,y,bh,cp int64
var e,cq,c,L,fd,N,g,O,n,fe,A,ff,P,Q,o,fg int64
var fh,R,p,fi,aN,S,q,fj,fk,as,T,r,cr,cs,i,fl int64
var fm,ct,cu,cv,cw,cx,cy,fn,fo,at,cz,cA,cB,cC,U,fp int64
var fq,cD,cE,cF,cG,V,cH,cI,cJ,cK,fr,fs,cL,cM,cN,cO int64
var W,X,cP,cQ,cR,cS,ft,fu,fv,cT,cU,Y,cV,cW,cX,cY int64
var cZ,c0,Z,fw,fx,fy,c1,c2,c3,c4,fz,fA,c5,c6,c7,c8 int64
var c9,da,db,dc,dd,de,df,dg,dh,di,dj,bi,aa,aO,fB,au int64
var dk,fC,fD,dl,bj,fE,aP,fF,dm,dn,fG,av,do,fH,fI,dp int64
var dq,fJ,aw,fK,dr,fL,ds,fM,aQ,fN,fO,ax,fP,fQ,fR,aR int64
var fS,fT,aS,fU,fV,ay,fW,fX,fY,aT,fZ,f0,dt,bk,f1,f2 int64
var f3,f4,f5,f6,f7,f8,H,f9,ga,gb,gc,gd,ge,gf,gg,gh int64
var gi,gj,gk,ab,s,gl,gm,z,bl,du,f,dv,d,ac,gn,ad int64
var h,ae,t,gp,B,gq,af,ag,u,gr,gs,ah,v,gt,aU,ai int64
var w,gu,gv,az,aj,x,dw,dx,j,gw,gx,dy,dz,dA,dB,dC int64
var dD,gy,gz,aA,dE,dF,dG,dH,ak,gA,gB,dI,dJ,dK,dL,al int64
var dM,dN,dO,dP,gC,gD,dQ,dR,dS,dT,am,an,dU,dV,dW,dX int64
var gE,gF,gG,dY,dZ,ao,d0,d1,d2,d3,d4,d5,ap,gH,gI,gJ int64
var d6,d7,d8,d9,gK,gL,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej int64
var ek,el,em,en,eo,bm,aq,aV,gM,aB,ep,gN,gO,eq,bn,gP int64
var aW,gQ,er,es,gR,aC,et,gS,gT,eu,ev,gU,aD,gV,ew,gW int64
var ex,gX,aX,gY,gZ,aE,g0,g1,g2,aY,g3,g4,aZ,g5,g6,aF int64
var g7,g8,g9,a0,ha,hb,ey,bo,hc,hd,he,hf,hg,hh,hi,hj int64
ez=m.G0
k=ez-32
m.G0=k
eA= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(k)+12)=k+16
*_i32(a,uint32(k)+8)=k+24
*_i32(a,uint32(k)+4)=k+20
*_i32(a,uint32(k))=k+28
eB=Fn11538(m,eA,8549570,k)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
if eB== -1{goto c
}
eF= *_i32(a,uint32(k)+20)
if eF!=32{goto d
}
eI= *_i32(a,uint32(k)+16)
if eI!=32{goto e
}
I=Fn11440(m)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
*_i32(a,uint32(I)+16)=32
C=0
*_i64(a,uint32(I)+8)=C
*_i64(a,uint32(I))=94489280513
aG=I+20
aH= *_i32(a,uint32(k)+28)
aI= *_i32(a,uint32(k)+24)
eM=m.G0
b=eM-192
m.G0=b
*_i64(a,uint32(b)+128)=C
*_i64(a,uint32(b)+136)=C
*_i64(a,uint32(b)+144)=C
*_i64(a,uint32(b)+152)=C
*_i64(a,uint32(b)+96)=C
*_i64(a,uint32(b)+104)=C
*_i64(a,uint32(b)+112)=C
*_i64(a,uint32(b)+120)=C
e3= *(*int64)(unsafe.Add(a,_consts[36]))
*_i64(a,uint32(b)+160)=e3
e4= *(*int64)(unsafe.Add(a,_consts[37]))
*_i64(a,uint32(b)+168)=e4
e5= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(b)+176)=e5
e6= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(b)+184)=e6
e7= *_i64(a,uint32(aI))
*_i64(a,uint32(b)+64)=e7
e8= *_i64(a,uint32(aI)+8)
*_i64(a,uint32(b)+72)=e8
e9= *_i64(a,uint32(aI)+16)
*_i64(a,uint32(b)+80)=e9
fa= *_i64(a,uint32(aI)+24)
*_i64(a,uint32(b)+88)=fa
bp=0
aJ=bp
bq=bp
f:a1=b+128+aJ
eN=int32(*_u8(a,uint32(a1)))
br=b- -64+aJ
eO=int32(*_u8(a,uint32(br)))
bs=eN-(bq+eO)
*_u8(a,uint32(a1))=uint8(bs)
aK=1
bt=a1+aK
eP=int32(*_u8(a,uint32(bt)))
eQ=int32(*_u8(a,uint32(br+aK)))
bu=8
bv=eP-(eQ+int32(uint32(bs)>>(uint(bu)%32))&aK)
*_u8(a,uint32(bt))=uint8(bv)
bw=aJ+2
if bw!=64{aJ=bw
bq=int32(uint32(bv)>>(uint(bu)%32))&aK
goto f
}
bx=b+128
eR= *_i32(a,uint32(b+188))
K=base.I64_extend_i32_u(int32(uint32(eR)>>3))
l= -683901
fb=int64(*_u16(a,uint32(b+170)))
by=b+172
fc=int64(*_u8(a,uint32(by)))
y=16
bh=2031616
cp=K*l+(fb|fc<<(uint(y)%64)&bh)
e= -1048576
cq=cp-e
c=21
bz= *_i32(a,uint32(by))
a2=5
D=2097151
L=cq>>(uint(c)%64)+base.I64_extend_i32_u(int32(uint32(bz)>>(uint(a2)%32))&D)
bA=b+177
fd=int64(*_u32(a,uint32(bA)))
N=7
g=2097151
O=int64(uint64(fd)>>(uint(N)%64))&g
n= -997805
a3=b+151
bB= *_i32(a,uint32(a3))
E=24
bC=b+155
fe=int64(*_u8(a,uint32(bC)))
A=8
a4=b+156
ff=int64(*_u8(a,uint32(a4)))
P=2
bD= *_i32(a,uint32(b+180))
a5=4
Q=base.I64_extend_i32_u(int32(uint32(bD)>>(uint(a5)%32))&D)
o=654183
fg=int64(*_u8(a,uint32(b+176)))
fh=int64(*_u8(a,uint32(bA)))
R=int64(uint64(base.I64_extend_i32_u(int32(uint32(bz)>>(uint(E)%32)))|fg<<(uint(A)%64)|fh<<(uint(y)%64))>>(uint(P)%64))&g
p=136657
bE=b+185
fi=int64(*_u32(a,uint32(bE)))
aN=6
S=int64(uint64(fi)>>(uint(aN)%64))&g
q=666643
fj=int64(*_u8(a,uint32(b+184)))
fk=int64(*_u8(a,uint32(bE)))
as=1
T=int64(uint64(base.I64_extend_i32_u(int32(uint32(bD)>>(uint(E)%32)))|fj<<(uint(A)%64)|fk<<(uint(y)%64))>>(uint(as)%64))&g
r=470296
cr=O*n+int64(uint64(base.I64_extend_i32_u(int32(uint32(bB)>>(uint(E)%32)))|fe<<(uint(A)%64)|ff<<(uint(y)%64))>>(uint(P)%64))&g+Q*o+R*p+S*q+T*r
cs=cr-e
i= -2097152
bF=b+149
fl=int64(*_u16(a,uint32(bF)))
fm=int64(*_u8(a,uint32(a3)))
ct=O*r+(fl|fm<<(uint(y)%64)&bh)+Q*q+R*o
cu=ct-e
cv=base.I64_extend_i32_u(int32(uint32(bB)>>(uint(a2)%32))&D)+O*o+Q*r+R*n+T*q+int64(uint64(cu)>>(uint(c)%64))
cw=cv-e
cx=L*l+cr-cs&i+cw>>(uint(c)%64)
cy=cx-e
bG=b+164
bH= *_i32(a,uint32(bG))
fn=int64(*_u8(a,uint32(b+168)))
fo=int64(*_u8(a,uint32(b+169)))
at=3
bI=6
cz=base.I64_extend_i32_u(int32(uint32(bH)>>(uint(bI)%32))&D)+K*n+S*p+T*l
cA=cz-e
cB=K*p+int64(uint64(base.I64_extend_i32_u(int32(uint32(bH)>>(uint(E)%32)))|fn<<(uint(A)%64)|fo<<(uint(y)%64))>>(uint(at)%64))+S*l+cA>>(uint(c)%64)
cC=cB-e
U=cp-cq&i+cC>>(uint(c)%64)
a6=b+143
bJ= *_i32(a,uint32(a6))
bK=b+147
fp=int64(*_u8(a,uint32(bK)))
bL=b+148
fq=int64(*_u8(a,uint32(bL)))
cD=base.I64_extend_i32_u(int32(uint32(bJ)>>(uint(bI)%32))&D)+R*q
cE=cD-e
cF=O*q+int64(uint64(base.I64_extend_i32_u(int32(uint32(bJ)>>(uint(E)%32)))|fp<<(uint(A)%64)|fq<<(uint(y)%64))>>(uint(at)%64))+R*r+int64(uint64(cE)>>(uint(c)%64))
cG=cF-e
V=cB-cC&i
cH=ct-cu&17592183947264+int64(uint64(cG)>>(uint(c)%64))+L*n+U*p+V*l
cI=cH-e
cJ=cv+L*p-cw&i+U*l+cI>>(uint(c)%64)
cK=cJ-e
bM=b+159
bN= *_i32(a,uint32(bM))
fr=int64(*_u8(a,uint32(b+163)))
fs=int64(*_u8(a,uint32(bG)))
cL=base.I64_extend_i32_u(int32(uint32(bN)>>(uint(a5)%32))&D)+O*l+Q*p+K*r+S*o+T*n
cM=cL-e
cN=Q*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(bN)>>(uint(E)%32)))|fr<<(uint(A)%64)|fs<<(uint(y)%64))>>(uint(as)%64))&g+K*o+S*n+T*p+cM>>(uint(c)%64)
cO=cN-e
W=cz-cA&i+cO>>(uint(c)%64)
X=cN-cO&i
cP=cD-cE&8796090925056+L*r+U*o+V*n+W*p+X*l
cQ=cP-e
cR=cF-cG&9223372036852678656+L*o+U*n+V*p+W*l+cQ>>(uint(c)%64)
cS=cR-e
bO=b+138
bP= *_i32(a,uint32(bO))
bQ=b+142
ft=int64(*_u8(a,uint32(bQ)))
fu=int64(*_u8(a,uint32(a6)))
fv=int64(*_u32(a,uint32(a4)))
cT=O*p+int64(uint64(fv)>>(uint(N)%64))&g+Q*n+R*l+K*q+S*r+T*o+cs>>(uint(c)%64)
cU=cT-e
Y=cL-cM&i+cU>>(uint(c)%64)
cV=base.I64_extend_i32_u(int32(uint32(bP)>>(uint(a5)%32))&D)+U*q+V*r+W*o+X*n+Y*p
cW=cV-e
cX=L*q+int64(uint64(base.I64_extend_i32_u(int32(uint32(bP)>>(uint(E)%32)))|ft<<(uint(A)%64)|fu<<(uint(y)%64))>>(uint(as)%64))&g+U*r+V*o+W*n+X*p+Y*l+cW>>(uint(c)%64)
cY=cX-e
cZ=cT-cU&i+cy>>(uint(c)%64)
c0=cZ-e
Z=c0>>(uint(c)%64)
a7=b+135
fw=int64(*_u32(a,uint32(a7)))
a8=b+130
bR= *_i32(a,uint32(a8))
bS=b+134
fx=int64(*_u8(a,uint32(bS)))
fy=int64(*_u8(a,uint32(a7)))
c1=W*q+int64(uint64(base.I64_extend_i32_u(int32(uint32(bR)>>(uint(E)%32)))|fx<<(uint(A)%64)|fy<<(uint(y)%64))>>(uint(P)%64))&g+X*r+Y*o
c2=c1-e
c3=V*q+int64(uint64(fw)>>(uint(N)%64))&g+W*r+X*o+Y*n+c2>>(uint(c)%64)
c4=c3-e
fz=int64(*_u16(a,uint32(bx)))
fA=int64(*_u8(a,uint32(a8)))
c5=Y*q+(fz|fA<<(uint(y)%64)&bh)
c6=c5-e
c7=base.I64_extend_i32_u(int32(uint32(bR)>>(uint(a2)%32))&D)+X*q+Y*r+c6>>(uint(c)%64)
c8=c7-e
c9=c5-c6&i+Z*q
da=Z*r+c7-c8&i+c9>>(uint(c)%64)
db=Z*o+c1-c2&i+c8>>(uint(c)%64)+da>>(uint(c)%64)
dc=c3+Z*n-c4&i+db>>(uint(c)%64)
dd=Z*p+cV-cW&i+c4>>(uint(c)%64)+dc>>(uint(c)%64)
de=cX+Z*l-cY&i+dd>>(uint(c)%64)
df=cP-cQ&i+cY>>(uint(c)%64)+de>>(uint(c)%64)
dg=cR-cS&i+df>>(uint(c)%64)
dh=cH-cI&i+cS>>(uint(c)%64)+dg>>(uint(c)%64)
di=cJ-cK&i+dh>>(uint(c)%64)
dj=cx-cy&i+cK>>(uint(c)%64)+di>>(uint(c)%64)
bi=dj>>(uint(c)%64)+(cZ-c0&i)
aa=bi>>(uint(c)%64)
aO=aa*q+c9&g
*_u8(a,uint32(bx))=uint8(aO)
fB=int64(uint64(aO)>>(uint(A)%64))
*_u8(a,uint32(b+129))=uint8(fB)
au=aa*r+da&g+aO>>(uint(c)%64)
dk=11
fC=int64(uint64(au)>>(uint(dk)%64))
*_u8(a,uint32(b+132))=uint8(fC)
fD=int64(uint64(au)>>(uint(at)%64))
*_u8(a,uint32(b+131))=uint8(fD)
dl=31
bj=5
fE=int64(uint64(aO)>>(uint(y)%64))&dl|au<<(uint(bj)%64)
*_u8(a,uint32(a8))=uint8(fE)
aP=aa*o+db&g+au>>(uint(c)%64)
fF=int64(uint64(aP)>>(uint(aN)%64))
*_u8(a,uint32(bS))=uint8(fF)
dm=1572864
dn=19
fG=aP<<(uint(P)%64)|int64(uint64(au&dm)>>(uint(dn)%64))
*_u8(a,uint32(b+133))=uint8(fG)
av=aa*n+dc&g+aP>>(uint(c)%64)
do=9
fH=int64(uint64(av)>>(uint(do)%64))
*_u8(a,uint32(b+137))=uint8(fH)
fI=int64(uint64(av)>>(uint(as)%64))
*_u8(a,uint32(b+136))=uint8(fI)
dp=2080768
dq=14
fJ=av<<(uint(N)%64)|int64(uint64(aP&dp)>>(uint(dq)%64))
*_u8(a,uint32(a7))=uint8(fJ)
aw=aa*p+dd&g+av>>(uint(c)%64)
fK=int64(uint64(aw)>>12)
*_u8(a,uint32(b+140))=uint8(fK)
dr=4
fL=int64(uint64(aw)>>(uint(dr)%64))
*_u8(a,uint32(b+139))=uint8(fL)
ds=17
fM=aw<<(uint(dr)%64)|int64(uint64(av&1966080)>>(uint(ds)%64))
*_u8(a,uint32(bO))=uint8(fM)
aQ=aa*l+de&g+aw>>(uint(c)%64)
fN=int64(uint64(aQ)>>(uint(N)%64))
*_u8(a,uint32(bQ))=uint8(fN)
fO=aQ<<(uint(as)%64)|int64(uint64(aw&1048576)>>20)
*_u8(a,uint32(b+141))=uint8(fO)
ax=df&g+aQ>>(uint(c)%64)
fP=int64(uint64(ax)>>10)
*_u8(a,uint32(b+145))=uint8(fP)
fQ=int64(uint64(ax)>>(uint(P)%64))
*_u8(a,uint32(b+144))=uint8(fQ)
fR=ax<<(uint(aN)%64)|int64(uint64(aQ&2064384)>>15)
*_u8(a,uint32(a6))=uint8(fR)
aR=dg&g+ax>>(uint(c)%64)
fS=int64(uint64(aR)>>13)
*_u8(a,uint32(bL))=uint8(fS)
fT=int64(uint64(aR)>>(uint(bj)%64))
*_u8(a,uint32(bK))=uint8(fT)
aS=dh&g+aR>>(uint(c)%64)
*_u8(a,uint32(bF))=uint8(aS)
fU=aR<<(uint(at)%64)|int64(uint64(ax&1835008)>>18)
*_u8(a,uint32(b+146))=uint8(fU)
fV=int64(uint64(aS)>>(uint(A)%64))
*_u8(a,uint32(b+150))=uint8(fV)
ay=di&g+aS>>(uint(c)%64)
fW=int64(uint64(ay)>>(uint(dk)%64))
*_u8(a,uint32(b+153))=uint8(fW)
fX=int64(uint64(ay)>>(uint(at)%64))
*_u8(a,uint32(b+152))=uint8(fX)
fY=int64(uint64(aS)>>(uint(y)%64))&dl|ay<<(uint(bj)%64)
*_u8(a,uint32(a3))=uint8(fY)
aT=dj&g+ay>>(uint(c)%64)
fZ=int64(uint64(aT)>>(uint(aN)%64))
*_u8(a,uint32(bC))=uint8(fZ)
f0=aT<<(uint(P)%64)|int64(uint64(ay&dm)>>(uint(dn)%64))
*_u8(a,uint32(b+154))=uint8(f0)
dt=aT>>(uint(c)%64)
bk=dt+bi&g
f1=int64(uint64(bk)>>(uint(ds)%64))
*_u8(a,uint32(bM))=uint8(f1)
f2=int64(uint64(bk)>>(uint(do)%64))
*_u8(a,uint32(b+158))=uint8(f2)
f3=bk<<(uint(N)%64)|int64(uint64(aT&dp)>>(uint(dq)%64))
*_u8(a,uint32(a4))=uint8(f3)
f4=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(dt)+base.I32_wrap_i64(bi))>>1))
*_u8(a,uint32(b+157))=uint8(f4)
f5= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+24)=f5
f6= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+16)=f6
f7= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+8)=f7
f8= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b))=f8
H=0
*_i64(a,uint32(b)+120)=H
*_i64(a,uint32(b)+112)=H
*_i64(a,uint32(b)+104)=H
*_i64(a,uint32(b)+96)=H
f9= *_i64(a,uint32(aH))
*_i64(a,uint32(b)+64)=f9
ga= *_i64(a,uint32(aH)+8)
*_i64(a,uint32(b)+72)=ga
gb= *_i64(a,uint32(aH)+16)
*_i64(a,uint32(b)+80)=gb
gc= *_i64(a,uint32(aH)+24)
*_i64(a,uint32(b)+88)=gc
*_i64(a,uint32(b)+56)=H
*_i64(a,uint32(b)+48)=H
*_i64(a,uint32(b)+40)=H
*_i64(a,uint32(b)+32)=H
bT=0
aL=bT
bU=bT
g:a9=b- -64+aL
eS=int32(*_u8(a,uint32(a9)))
bV=b+aL
eT=int32(*_u8(a,uint32(bV)))
bW=bU+eS+eT
*_u8(a,uint32(a9))=uint8(bW)
bX=1
bY=a9+bX
eU=int32(*_u8(a,uint32(bV+bX)))
eV=int32(*_u8(a,uint32(bY)))
bZ=8
b0=eU+(eV+int32(uint32(bW)>>(uint(bZ)%32)))
*_u8(a,uint32(bY))=uint8(b0)
b1=aL+2
if 32!=b1{aL=b1
bU=int32(uint32(b0)>>(uint(bZ)%32))
goto g
}
gd= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+184)=gd
ge= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+176)=ge
gf= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+168)=gf
gg= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+160)=gg
gh= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+152)=gh
gi= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+144)=gi
gj= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+136)=gj
gk= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+128)=gk
b2=b+128
eW= *_i32(a,uint32(b+188))
ab=base.I64_extend_i32_u(int32(uint32(eW)>>3))
s= -683901
gl=int64(*_u16(a,uint32(b+170)))
b3=b+172
gm=int64(*_u8(a,uint32(b3)))
z=16
bl=2031616
du=ab*s+(gl|gm<<(uint(z)%64)&bl)
f= -1048576
dv=du-f
d=21
b4= *_i32(a,uint32(b3))
ba=5
F=2097151
ac=dv>>(uint(d)%64)+base.I64_extend_i32_u(int32(uint32(b4)>>(uint(ba)%32))&F)
b5=b+177
gn=int64(*_u32(a,uint32(b5)))
ad=7
h=2097151
ae=int64(uint64(gn)>>(uint(ad)%64))&h
t= -997805
bb=b+151
b6= *_i32(a,uint32(bb))
G=24
b7=b+155
gp=int64(*_u8(a,uint32(b7)))
B=8
bc=b+156
gq=int64(*_u8(a,uint32(bc)))
af=2
b8= *_i32(a,uint32(b+180))
bd=4
ag=base.I64_extend_i32_u(int32(uint32(b8)>>(uint(bd)%32))&F)
u=654183
gr=int64(*_u8(a,uint32(b+176)))
gs=int64(*_u8(a,uint32(b5)))
ah=int64(uint64(base.I64_extend_i32_u(int32(uint32(b4)>>(uint(G)%32)))|gr<<(uint(B)%64)|gs<<(uint(z)%64))>>(uint(af)%64))&h
v=136657
b9=b+185
gt=int64(*_u32(a,uint32(b9)))
aU=6
ai=int64(uint64(gt)>>(uint(aU)%64))&h
w=666643
gu=int64(*_u8(a,uint32(b+184)))
gv=int64(*_u8(a,uint32(b9)))
az=1
aj=int64(uint64(base.I64_extend_i32_u(int32(uint32(b8)>>(uint(G)%32)))|gu<<(uint(B)%64)|gv<<(uint(z)%64))>>(uint(az)%64))&h
x=470296
dw=ae*t+int64(uint64(base.I64_extend_i32_u(int32(uint32(b6)>>(uint(G)%32)))|gp<<(uint(B)%64)|gq<<(uint(z)%64))>>(uint(af)%64))&h+ag*u+ah*v+ai*w+aj*x
dx=dw-f
j= -2097152
ca=b+149
gw=int64(*_u16(a,uint32(ca)))
gx=int64(*_u8(a,uint32(bb)))
dy=ae*x+(gw|gx<<(uint(z)%64)&bl)+ag*w+ah*u
dz=dy-f
dA=base.I64_extend_i32_u(int32(uint32(b6)>>(uint(ba)%32))&F)+ae*u+ag*x+ah*t+aj*w+int64(uint64(dz)>>(uint(d)%64))
dB=dA-f
dC=ac*s+dw-dx&j+dB>>(uint(d)%64)
dD=dC-f
cb=b+164
cc= *_i32(a,uint32(cb))
gy=int64(*_u8(a,uint32(b+168)))
gz=int64(*_u8(a,uint32(b+169)))
aA=3
cd=6
dE=base.I64_extend_i32_u(int32(uint32(cc)>>(uint(cd)%32))&F)+ab*t+ai*v+aj*s
dF=dE-f
dG=ab*v+int64(uint64(base.I64_extend_i32_u(int32(uint32(cc)>>(uint(G)%32)))|gy<<(uint(B)%64)|gz<<(uint(z)%64))>>(uint(aA)%64))+ai*s+dF>>(uint(d)%64)
dH=dG-f
ak=du-dv&j+dH>>(uint(d)%64)
be=b+143
ce= *_i32(a,uint32(be))
cf=b+147
gA=int64(*_u8(a,uint32(cf)))
cg=b+148
gB=int64(*_u8(a,uint32(cg)))
dI=base.I64_extend_i32_u(int32(uint32(ce)>>(uint(cd)%32))&F)+ah*w
dJ=dI-f
dK=ae*w+int64(uint64(base.I64_extend_i32_u(int32(uint32(ce)>>(uint(G)%32)))|gA<<(uint(B)%64)|gB<<(uint(z)%64))>>(uint(aA)%64))+ah*x+int64(uint64(dJ)>>(uint(d)%64))
dL=dK-f
al=dG-dH&j
dM=dy-dz&17592183947264+int64(uint64(dL)>>(uint(d)%64))+ac*t+ak*v+al*s
dN=dM-f
dO=dA+ac*v-dB&j+ak*s+dN>>(uint(d)%64)
dP=dO-f
ch=b+159
ci= *_i32(a,uint32(ch))
gC=int64(*_u8(a,uint32(b+163)))
gD=int64(*_u8(a,uint32(cb)))
dQ=base.I64_extend_i32_u(int32(uint32(ci)>>(uint(bd)%32))&F)+ae*s+ag*v+ab*x+ai*u+aj*t
dR=dQ-f
dS=ag*s+int64(uint64(base.I64_extend_i32_u(int32(uint32(ci)>>(uint(G)%32)))|gC<<(uint(B)%64)|gD<<(uint(z)%64))>>(uint(az)%64))&h+ab*u+ai*t+aj*v+dR>>(uint(d)%64)
dT=dS-f
am=dE-dF&j+dT>>(uint(d)%64)
an=dS-dT&j
dU=dI-dJ&8796090925056+ac*x+ak*u+al*t+am*v+an*s
dV=dU-f
dW=dK-dL&9223372036852678656+ac*u+ak*t+al*v+am*s+dV>>(uint(d)%64)
dX=dW-f
cj=b+138
ck= *_i32(a,uint32(cj))
cl=b+142
gE=int64(*_u8(a,uint32(cl)))
gF=int64(*_u8(a,uint32(be)))
gG=int64(*_u32(a,uint32(bc)))
dY=ae*v+int64(uint64(gG)>>(uint(ad)%64))&h+ag*t+ah*s+ab*w+ai*x+aj*u+dx>>(uint(d)%64)
dZ=dY-f
ao=dQ-dR&j+dZ>>(uint(d)%64)
d0=base.I64_extend_i32_u(int32(uint32(ck)>>(uint(bd)%32))&F)+ak*w+al*x+am*u+an*t+ao*v
d1=d0-f
d2=ac*w+int64(uint64(base.I64_extend_i32_u(int32(uint32(ck)>>(uint(G)%32)))|gE<<(uint(B)%64)|gF<<(uint(z)%64))>>(uint(az)%64))&h+ak*x+al*u+am*t+an*v+ao*s+d1>>(uint(d)%64)
d3=d2-f
d4=dY-dZ&j+dD>>(uint(d)%64)
d5=d4-f
ap=d5>>(uint(d)%64)
bf=b+135
gH=int64(*_u32(a,uint32(bf)))
bg=b+130
cm= *_i32(a,uint32(bg))
cn=b+134
gI=int64(*_u8(a,uint32(cn)))
gJ=int64(*_u8(a,uint32(bf)))
d6=am*w+int64(uint64(base.I64_extend_i32_u(int32(uint32(cm)>>(uint(G)%32)))|gI<<(uint(B)%64)|gJ<<(uint(z)%64))>>(uint(af)%64))&h+an*x+ao*u
d7=d6-f
d8=al*w+int64(uint64(gH)>>(uint(ad)%64))&h+am*x+an*u+ao*t+d7>>(uint(d)%64)
d9=d8-f
gK=int64(*_u16(a,uint32(b2)))
gL=int64(*_u8(a,uint32(bg)))
ea=ao*w+(gK|gL<<(uint(z)%64)&bl)
eb=ea-f
ec=base.I64_extend_i32_u(int32(uint32(cm)>>(uint(ba)%32))&F)+an*w+ao*x+eb>>(uint(d)%64)
ed=ec-f
ee=ea-eb&j+ap*w
ef=ap*x+ec-ed&j+ee>>(uint(d)%64)
eg=ap*u+d6-d7&j+ed>>(uint(d)%64)+ef>>(uint(d)%64)
eh=d8+ap*t-d9&j+eg>>(uint(d)%64)
ei=ap*v+d0-d1&j+d9>>(uint(d)%64)+eh>>(uint(d)%64)
ej=d2+ap*s-d3&j+ei>>(uint(d)%64)
ek=dU-dV&j+d3>>(uint(d)%64)+ej>>(uint(d)%64)
el=dW-dX&j+ek>>(uint(d)%64)
em=dM-dN&j+dX>>(uint(d)%64)+el>>(uint(d)%64)
en=dO-dP&j+em>>(uint(d)%64)
eo=dC-dD&j+dP>>(uint(d)%64)+en>>(uint(d)%64)
bm=eo>>(uint(d)%64)+(d4-d5&j)
aq=bm>>(uint(d)%64)
aV=aq*w+ee&h
*_u8(a,uint32(b2))=uint8(aV)
gM=int64(uint64(aV)>>(uint(B)%64))
*_u8(a,uint32(b+129))=uint8(gM)
aB=aq*x+ef&h+aV>>(uint(d)%64)
ep=11
gN=int64(uint64(aB)>>(uint(ep)%64))
*_u8(a,uint32(b+132))=uint8(gN)
gO=int64(uint64(aB)>>(uint(aA)%64))
*_u8(a,uint32(b+131))=uint8(gO)
eq=31
bn=5
gP=int64(uint64(aV)>>(uint(z)%64))&eq|aB<<(uint(bn)%64)
*_u8(a,uint32(bg))=uint8(gP)
aW=aq*u+eg&h+aB>>(uint(d)%64)
gQ=int64(uint64(aW)>>(uint(aU)%64))
*_u8(a,uint32(cn))=uint8(gQ)
er=1572864
es=19
gR=aW<<(uint(af)%64)|int64(uint64(aB&er)>>(uint(es)%64))
*_u8(a,uint32(b+133))=uint8(gR)
aC=aq*t+eh&h+aW>>(uint(d)%64)
et=9
gS=int64(uint64(aC)>>(uint(et)%64))
*_u8(a,uint32(b+137))=uint8(gS)
gT=int64(uint64(aC)>>(uint(az)%64))
*_u8(a,uint32(b+136))=uint8(gT)
eu=2080768
ev=14
gU=aC<<(uint(ad)%64)|int64(uint64(aW&eu)>>(uint(ev)%64))
*_u8(a,uint32(bf))=uint8(gU)
aD=aq*v+ei&h+aC>>(uint(d)%64)
gV=int64(uint64(aD)>>12)
*_u8(a,uint32(b+140))=uint8(gV)
ew=4
gW=int64(uint64(aD)>>(uint(ew)%64))
*_u8(a,uint32(b+139))=uint8(gW)
ex=17
gX=aD<<(uint(ew)%64)|int64(uint64(aC&1966080)>>(uint(ex)%64))
*_u8(a,uint32(cj))=uint8(gX)
aX=aq*s+ej&h+aD>>(uint(d)%64)
gY=int64(uint64(aX)>>(uint(ad)%64))
*_u8(a,uint32(cl))=uint8(gY)
gZ=aX<<(uint(az)%64)|int64(uint64(aD&1048576)>>20)
*_u8(a,uint32(b+141))=uint8(gZ)
aE=ek&h+aX>>(uint(d)%64)
g0=int64(uint64(aE)>>10)
*_u8(a,uint32(b+145))=uint8(g0)
g1=int64(uint64(aE)>>(uint(af)%64))
*_u8(a,uint32(b+144))=uint8(g1)
g2=aE<<(uint(aU)%64)|int64(uint64(aX&2064384)>>15)
*_u8(a,uint32(be))=uint8(g2)
aY=el&h+aE>>(uint(d)%64)
g3=int64(uint64(aY)>>13)
*_u8(a,uint32(cg))=uint8(g3)
g4=int64(uint64(aY)>>(uint(bn)%64))
*_u8(a,uint32(cf))=uint8(g4)
aZ=em&h+aY>>(uint(d)%64)
*_u8(a,uint32(ca))=uint8(aZ)
g5=aY<<(uint(aA)%64)|int64(uint64(aE&1835008)>>18)
*_u8(a,uint32(b+146))=uint8(g5)
g6=int64(uint64(aZ)>>(uint(B)%64))
*_u8(a,uint32(b+150))=uint8(g6)
aF=en&h+aZ>>(uint(d)%64)
g7=int64(uint64(aF)>>(uint(ep)%64))
*_u8(a,uint32(b+153))=uint8(g7)
g8=int64(uint64(aF)>>(uint(aA)%64))
*_u8(a,uint32(b+152))=uint8(g8)
g9=int64(uint64(aZ)>>(uint(z)%64))&eq|aF<<(uint(bn)%64)
*_u8(a,uint32(bb))=uint8(g9)
a0=eo&h+aF>>(uint(d)%64)
ha=int64(uint64(a0)>>(uint(aU)%64))
*_u8(a,uint32(b7))=uint8(ha)
hb=a0<<(uint(af)%64)|int64(uint64(aF&er)>>(uint(es)%64))
*_u8(a,uint32(b+154))=uint8(hb)
ey=a0>>(uint(d)%64)
bo=ey+bm&h
hc=int64(uint64(bo)>>(uint(ex)%64))
*_u8(a,uint32(ch))=uint8(hc)
hd=int64(uint64(bo)>>(uint(et)%64))
*_u8(a,uint32(b+158))=uint8(hd)
he=bo<<(uint(ad)%64)|int64(uint64(a0&eu)>>(uint(ev)%64))
*_u8(a,uint32(bc))=uint8(he)
hf=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(ey)+base.I32_wrap_i64(bm))>>1))
*_u8(a,uint32(b+157))=uint8(hf)
hg= *_i64(a,uint32(b)+152)
*_i64(a,uint32(aG)+24)=hg
hh= *_i64(a,uint32(b)+144)
*_i64(a,uint32(aG)+16)=hh
hi= *_i64(a,uint32(b)+136)
*_i64(a,uint32(aG)+8)=hi
hj= *_i64(a,uint32(b)+128)
*_i64(a,uint32(aG))=hj
eX=m.G0
ar=eX-16
*_i32(a,uint32(ar)+12)=b+128
J=0
h:eY= *_i32(a,uint32(ar)+12)
aM=0
*_u8(a,uint32(eY+J))=uint8(aM)
eZ= *_i32(a,uint32(ar)+12)
*_u8(a,uint32(eZ+J+1))=uint8(aM)
e0= *_i32(a,uint32(ar)+12)
*_u8(a,uint32(e0+J+2))=uint8(aM)
e1= *_i32(a,uint32(ar)+12)
*_u8(a,uint32(e1+J+3))=uint8(aM)
co=J+4
if 64!=co{J=co
goto h
}
m.G0=b+192
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=I
e2=0
*_u8(a,uint32(I)+52)=uint8(e2)
b:m.G0=k+32
return
a:return
c:eD= *(*int32)(unsafe.Add(a,_consts[8]))
Fn7880(m,eD)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
goto b
d:eG= *(*int32)(unsafe.Add(a,_consts[40]))
Fn11514(m,eG,1,8839874,0)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
goto b
e:eJ= *(*int32)(unsafe.Add(a,_consts[40]))
Fn11514(m,eJ,2,8839874,0)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
goto b
goto b
}
func Fn9579(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,aB,d,aC,H,aD,k,aE,e,aF,I,J,aG,K,aH,aI int32
var L,N,O,P,aJ,Q,aK,aL,R,l,q,S,r,aM,T,s int32
var t,u,U,V,W,v,X,w,x,y,Y,aN,aO,i,j,f int32
var Z,aa,ab,aP,ac,g,ad,ae,aQ,af,aR,aS,n,ag,ah,aT int32
var ai,aU,aV,aj,ak,h,z,A,aW,al,B,C,D,am,an,ao int32
var E,ap,F,aq,ar,aX,as,at,aY,aZ,a0,au,b,a1,o,p int32
var av,aw,ax,a2,ay,az,a3,a4,a5,aA,c,a6 int32
var a7,a8,a9,ba int64
G=0
aB=m.G0
d=aB-32
m.G0=d
aC= *_i32(a,uint32(l0)+28)
if aC!=1{goto j
}
e=l0+48
aF=int32(*_u8(a,uint32(l0)+56))
switch aF-4{case 0:goto k
default:case 2:goto l
case 3:goto m
}
aw=int32(*_u8(a,uint32(e)+8))
if aw==10{goto n
}
ay=e
az=aw
o:switch az&255-2{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
case 6:goto v
case 7:goto w
case 8,9,13,15:goto x
case 10:goto y
case 11:goto z
case 12:goto A
case 14:goto B
case 16:goto C
case 17:goto D
default:aA=8793884
}
E:c=aA
a: *_i32(a,uint32(d))=c
Fn11510(m,1,8751338,d)
a=m.M
a6=m.ExcPending
if a6!=0{goto d
}
b:m.G0=d+32
return
j:H=1
Fn11502(m,H,H)
a=m.M
aD=m.ExcPending
if aD!=0{goto d
}
k=0
Fn11503(m,1,k,k,k,k)
a=m.M
aE=m.ExcPending
if aE==0{goto b
}
d:return
m:y= *_i32(a,uint32(e))
Y= *_i32(a,uint32(y)+20)
if Y!=0{goto F
}
G: *_i32(a,uint32(l1)+8)=2
goto b
l:O= *_i32(a,uint32(l0)+16)
P=O+48
aJ=int32(*_u8(a,uint32(O)+56))
switch aJ{case 0:goto H
default:R=P
case 10:goto I
}
J:l= *_i32(a,uint32(R))
if l==0{goto b
}
q= *_i32(a,uint32(e))
if q!=l{goto K
}
L:x=3
f: *_i32(a,uint32(l1)+8)=x
goto b
k:I= *_i32(a,uint32(l0)+16)
J=I+32
aG=int32(*_u8(a,uint32(I)+40))
switch aG{case 0:goto M
default:L=J
case 10:goto N
}
O:a7= *_i64(a,uint32(L))
a8= *_i64(a,uint32(e))
if a7==a8{goto P
}
N=2
Q: *_i32(a,uint32(l1)+8)=N
goto b
N:aI= *_i32(a,uint32(J))
L=aI+8
goto O
M:K=0
Fn13876(m,K,8726495,K)
a=m.M
aH=m.ExcPending
if aH!=0{goto d
}
goto b
P:N=3
goto Q
I:aL= *_i32(a,uint32(P))
R=aL+8
goto J
H:Q=0
Fn13876(m,Q,8726258,Q)
a=m.M
aK=m.ExcPending
if aK!=0{goto d
}
goto b
K:S=2
r= *_i32(a,uint32(l)+16)
aM= *_i32(a,uint32(q)+16)
if r!=aM{x=S
goto f
}
T=20
s=0
if r==s{w=s
goto g
}
t=l+T
u=q+T
U=r
R:V=int32(*_u8(a,uint32(t)))
W=int32(*_u8(a,uint32(u)))
if V==W{goto S
}
w=V-W
g:if w!=0{x=S
goto f
}
goto L
S:v=1
X=U-v
if X!=0{t=t+v
u=u+v
U=X
goto R
}
w=s
goto g
F:aN= *_i32(a,uint32(y)+8)
aO= *_i32(a,uint32(y)+16)
i=aO
j=G
f=G
Z=Y
T:aa=int32(*_u8(a,uint32(i+8)))
switch aa{case 0:o=j
p=f
goto e
default:ac=aa
g=i
case 10:goto U
}
V:switch ac&255-4{case 0:goto W
default:case 2:goto X
}
aq=int32(*_u8(a,uint32(g)+8))
if aq==10{goto Y
}
as=g
at=aq
Z:switch at&255-2{case 0:goto aa
case 1:goto ab
case 2:goto ac
case 3:goto ad
case 4:goto ae
case 5:goto af
case 6:goto ag
case 7:goto ah
case 8,9,13,15:goto ai
case 10:goto aj
case 11:goto ak
case 12:goto al
case 14:goto am
case 16:goto an
case 17:goto ao
default:au=8793884
}
ap:b=au
c: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752196,d+16)
a=m.M
a1=m.ExcPending
if a1!=0{goto d
}
goto b
e:av=Z-1
if av!=0{i=i+(32-aN<<2&16)
j=o
f=p
Z=av
goto T
}
goto G
U:ab= *_i32(a,uint32(i))
aP=int32(*_u8(a,uint32(ab)+16))
ac=aP
g=ab+8
goto V
X:if j==0{goto aq
}
h=j
ar:z= *_i32(a,uint32(g))
if z!=h{goto as
}
at: *_i32(a,uint32(l1)+8)=3
goto b
W:if f!=0{n=f
goto h
}
ad= *_i32(a,uint32(l0)+16)
ae=ad+32
aQ=int32(*_u8(a,uint32(ad)+40))
switch aQ{case 0:goto au
default:n=ae
case 10:goto av
}
h:a9= *_i64(a,uint32(n))
ba= *_i64(a,uint32(g))
if a9!=ba{o=j
p=n
goto e
}
*_i32(a,uint32(l1)+8)=3
goto b
av:aS= *_i32(a,uint32(ae))
n=aS+8
goto h
au:af=0
Fn13876(m,af,8726495,af)
a=m.M
aR=m.ExcPending
if aR!=0{goto d
}
goto b
aq:ag= *_i32(a,uint32(l0)+16)
ah=ag+48
aT=int32(*_u8(a,uint32(ag)+56))
switch aT{case 0:goto aw
default:aj=ah
case 10:goto ax
}
ay:ak= *_i32(a,uint32(aj))
if ak==0{goto b
}
h=ak
goto ar
ax:aV= *_i32(a,uint32(ah))
aj=aV+8
goto ay
aw:ai=0
Fn13876(m,ai,8726258,ai)
a=m.M
aU=m.ExcPending
if aU!=0{goto d
}
goto b
as:A= *_i32(a,uint32(h)+16)
aW= *_i32(a,uint32(z)+16)
if A!=aW{o=h
p=f
goto e
}
al=20
B=0
if A==B{F=B
goto i
}
C=h+al
D=z+al
am=A
az:an=int32(*_u8(a,uint32(C)))
ao=int32(*_u8(a,uint32(D)))
if an==ao{goto aA
}
F=an-ao
i:if F!=0{o=h
p=f
goto e
}
goto at
aA:E=1
ap=am-E
if ap!=0{C=C+E
D=D+E
am=ap
goto az
}
F=B
goto i
an:au=8787396
goto ap
ab:b=8879606
goto c
aa:b=8905609
goto c
ai:base.Wasm_trap_unreachable()
for{}
ao:b=8524527
goto c
am:b=9023364
goto c
al:b=9017202
goto c
af:b=8423666
goto c
ak:b=8952703
goto c
aj:b=8952984
goto c
ah:b=8987399
goto c
ae:b=8850815
goto c
ad:b=8524692
goto c
ac:b=8482294
goto c
ag:aY= *_i32(a,uint32(as))
aZ= *_i32(a,uint32(aY)+16)
a0= *_i32(a,uint32(aZ)+4)
b=a0+20
goto c
Y:ar= *_i32(a,uint32(g))
aX=int32(*_u8(a,uint32(ar)+16))
as=ar+8
at=aX
goto Z
C:aA=8787396
goto E
q:c=8879606
goto a
p:c=8905609
goto a
x:base.Wasm_trap_unreachable()
for{}
D:c=8524527
goto a
B:c=9023364
goto a
A:c=9017202
goto a
u:c=8423666
goto a
z:c=8952703
goto a
y:c=8952984
goto a
w:c=8987399
goto a
t:c=8850815
goto a
s:c=8524692
goto a
r:c=8482294
goto a
v:a3= *_i32(a,uint32(ay))
a4= *_i32(a,uint32(a3)+16)
a5= *_i32(a,uint32(a4)+4)
c=a5+20
goto a
n:ax= *_i32(a,uint32(e))
a2=int32(*_u8(a,uint32(ax)+16))
ay=ax+8
az=a2
goto o
}
func Fn9769(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var U,V,W,t,j,u,X,Y,Z,aa,v,d,l,w,ab,ac int32
var ad,ae,x,e,n,y,af,ag,ah,ai,z,f,o,A,aj,ak int32
var al,am,B,g,p,C,D,an,ao,ap,E,aq,ar,F,G,H int32
var as,k,at,I,au,av,aw,ax,J,ay,h,b,K,az,aA,aB int32
var L,i,N,q,aC,aD,aE,aF,aG,r,O,aH,aI,P,aJ,Q int32
var R,S,aK,T,aL,aM,s,c,aN int32
U=m.G0
V=m.G4
if U-V<65536{goto m
}
W=m.G0
m.G0=W-32
t= *_i32(a,uint32(l0)+48)
j= *_i32(a,uint32(l1))
if j&1!=0{d=j
goto c
}
u= *_i32(a,uint32(l0))
if u==0{d=j
goto c
}
X= *_i32(a,uint32(l0)+4)
if uint32(X)<=uint32(u){d=j
goto c
}
Y=Fn9740(m,l0,l0,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto n
}
aa= *_i32(a,uint32(l1))
v=aa|1
*_i32(a,uint32(l1))=v
d=v
c:if d&2!=0{e=d
goto d
}
l=l0+8
w= *_i32(a,uint32(l))
if w==0{e=d
goto d
}
ab= *_i32(a,uint32(l0)+12)
if uint32(ab)<=uint32(w){e=d
goto d
}
ac=Fn9740(m,l,l,l2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto o
}
ae= *_i32(a,uint32(l1))
x=ae|2
*_i32(a,uint32(l1))=x
e=x
d:if e&16!=0{f=e
goto e
}
n=l0+56
y= *_i32(a,uint32(n))
if y==0{f=e
goto e
}
af= *_i32(a,uint32(l0)+60)
if uint32(af)<=uint32(y){f=e
goto e
}
ag=Fn9740(m,n,n,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto p
}
ai= *_i32(a,uint32(l1))
z=ai|16
*_i32(a,uint32(l1))=z
f=z
e:if f&32!=0{g=f
goto f
}
o=l0- -64
A= *_i32(a,uint32(o))
if A==0{g=f
goto f
}
aj= *_i32(a,uint32(l0)+68)
if uint32(aj)<=uint32(A){g=f
goto f
}
ak=Fn9740(m,o,o,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto q
}
am= *_i32(a,uint32(l1))
B=am|32
*_i32(a,uint32(l1))=B
g=B
f:if g&4!=0{h=g
goto g
}
p= *_i32(a,uint32(l0)+32)
if p!=0{goto r
}
as= *_i32(a,uint32(l0)+16)
if as==0{h=g
goto g
}
k=l0+16
at= *_i32(a,uint32(l1))
if at&4!=0{goto h
}
I= *_i32(a,uint32(k))
if I==0{goto h
}
au= *_i32(a,uint32(k)+4)
if uint32(au)<=uint32(I){goto h
}
av=Fn9740(m,k,k,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{J=0
goto s
}
ax= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ax|4
h:J=1
s:if J==0{goto t
}
ay= *_i32(a,uint32(l1))
h=ay
g:if h&8==0{goto u
}
v:R=1
S= *_i32(a,uint32(l0)+40)
if S==0{s=R
goto j
}
aK= *_i32(a,uint32(l0)+44)
if uint32(aK)<=uint32(S){s=R
goto j
}
T=l0+40
aL=Fn9740(m,T,T,l2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
s=base.B2i32(aL!=0)
j:c=s
b:aN=m.G0
m.G0=aN+32
return c
m:base.Wasm_trap_unreachable()
for{}
a:return 0
n:c=0
goto b
o:c=0
goto b
p:c=0
goto b
q:c=0
goto b
r:C= *_i32(a,uint32(l0)+36)
if uint32(p)<uint32(C){goto w
}
F=g
G=p
H=C
x: *_i32(a,uint32(l0)+20)=H
*_i32(a,uint32(l0)+16)=G
h=F
goto g
w:D=l0+32
an=Fn9740(m,D,D,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{ap= *_i32(a,uint32(l1))
E=ap|4
*_i32(a,uint32(l1))=E
aq= *_i32(a,uint32(l0)+36)
ar= *_i32(a,uint32(l0)+32)
F=E
G=ar
H=aq
goto x
}
c=0
goto b
t:c=0
goto b
u:if t!=0{goto y
}
Q=h
z: *_i32(a,uint32(l1))=Q|8
goto v
y:b=t
A:K= *_i32(a,uint32(b))
if K==0{goto i
}
az= *_i32(a,uint32(b)+4)
if uint32(az)<=uint32(K){goto i
}
aA=Fn9740(m,b,b,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto i
}
L= *_i32(a,uint32(l0)+48)
if b!=L{goto B
}
k:r=b
C:O= *_i32(a,uint32(r)+8)
aH= *_i32(a,uint32(l2)+16)
m.T0[aH].(func(*base.Module,int32,int32))(m,l2,r)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if O!=0{r=O
goto C
}
*_i64(a,uint32(l0)+48)=0
c=0
goto b
D:aJ= *_i32(a,uint32(l1))
Q=aJ
goto z
i:P= *_i32(a,uint32(b)+8)
if P!=0{b=P
goto A
}
goto D
B:i=L
E:N= *_i32(a,uint32(i)+8)
q= *_i32(a,uint32(i))
if q==0{goto l
}
aC= *_i32(a,uint32(i)+4)
if uint32(aC)<=uint32(q){goto l
}
aD= *_i32(a,uint32(l2)+16)
m.T0[aD].(func(*base.Module,int32,int32))(m,l2,q)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
l:aF= *_i32(a,uint32(l2)+16)
m.T0[aF].(func(*base.Module,int32,int32))(m,l2,i)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if N!=b{i=N
goto E
}
goto k
goto k
}
func Fn10652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var F,G,H,b,c,I,J,K,L,N,O,d,k,f,l,P int32
var g,n,Q,o,p,q,R,S,T,U,r,h,V,e,W,X int32
var i,Y,Z,aa,ab,ac,s,ad,ae,af,t,ag,ah,ai,aj,ak int32
var al,u,v,w,x,y,z,am,an,ao,ap,aq,ar,as,at,A int32
var B,au,av,aw,ax,ay,az,aA,aB,j int32
var C,D,E,aC,aD,aE int64
_,_,_,_,_,_,_,_=S,W,Z,ad,ag,aj,aw,aA
F=m.G0
G=m.G4
if F-G<65536{goto d
}
H=m.G0
b=H-896
m.G0=b
c= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l0))
if I==0{goto e
}
f:if l3== -1{goto g
}
d=l3
h:k=255
if uint32(k)<=uint32(d){goto i
}
f=d
j:l=f<<1
P=0
*_u8(a,uint32(l+(b+384)))=uint8(P)
if d!=0{goto k
}
l:q=c&4
if q!=0{goto m
}
n:r=c&1
if r==0{goto b
}
h=b+128
V=m.G0
e=V-16
m.G0=e
if h!=0{goto o
}
p:m.G0=e+16
aC= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+112)=aC
i=Fn37817(m,b+112,28255244)
a=m.M
if i!=0{goto q
}
ac=0
*_u8(a,uint32(b)+336)=uint8(ac)
b:s=c&16
if s!=0{goto r
}
s:t=c&8
if t!=0{goto t
}
u:if c&32!=0{goto v
}
u=9844351
w: *_i32(a,uint32(b+28))=l5
if l4!=0{goto x
}
v=9844351
y: *_i32(a,uint32(b+24))=v
*_i32(a,uint32(b+16))=u
*_i32(a,uint32(b+20))=b+384
if t!=0{goto z
}
w=9844351
A: *_i32(a,uint32(b)+12)=w
if s!=0{goto B
}
x=9844351
C: *_i32(a,uint32(b)+8)=x
if r!=0{goto D
}
y=9844351
E: *_i32(a,uint32(b)+4)=y
if q!=0{goto F
}
z=9844351
G: *_i32(a,uint32(b))=z
am=Fn13850(m,b+380,0,9732667,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(b)+380)
aq=Fn11217(m,ao,ap,am)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+380)
Fn11415(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
A=0
B=base.B2i32(aq==A)
if c&128==A{j=B
goto c
}
au= *_i32(a,uint32(l0)+168)
av= *_i32(a,uint32(au)+24)
aw=m.T0[av].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l0)+168)
az= *_i32(a,uint32(ay))
aA=m.T0[az].(func(*base.Module,int32,int32)int32)(m,l0,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
j=B
c:m.G0=b+896
return j
d:base.Wasm_trap_unreachable()
for{}
e:J= *_i32(a,uint32(l0)+168)
K= *_i32(a,uint32(J))
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,l0,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==1{j=1
goto c
}
goto f
a:return 0
g:O= *_i32(a,uint32(l0+20)+4)
d=O
goto h
i:f=k
goto j
k:g=b+l+382
n=f+1
H:Q=8316
*_u16(a,uint32(g))=uint16(Q)
o=1
p=n-o
if uint32(o)<uint32(p){g=g-2
n=p
goto H
}
goto l
m:R= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+96)=R
S=Fn11088(m,b+370,9,9612256,b+96)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=0
*_u8(a,uint32(b)+379)=uint8(U)
goto n
o: *_i64(a,uint32(e)+8)=0
W=Fn37745(m,0,1000,e+8)
a=m.M
C= *_i64(a,uint32(e)+8)
D=1000000000
E=base.I64_div_u_s(C,D)
*_i64(a,uint32(h))=E
X=base.I32_div_u_s(base.I32_wrap_i64(C-E*D),int32(1000))
*_i64(a,uint32(h)+8)=base.I64_extend_i32_u(X)
goto p
q:aD= *_i64(a,uint32(i))
Y= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+80)=Y
aE= *_i64(a,uint32(b)+136)
*_u32(a,uint32(b)+92)=uint32(aE)
*_i64(a,uint32(b)+84)=base.I64_rotl(aD,int64(32))
Z=Fn11088(m,b+336,29,9607051,b+80)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=0
*_u8(a,uint32(b)+365)=uint8(ab)
goto b
r: *_i32(a,uint32(b)+64)=l2
ad=Fn11088(m,b+128,199,9612733,b- -64)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=0
*_u8(a,uint32(b)+327)=uint8(af)
goto s
t: *_i32(a,uint32(b)+48)=l1
ag=Fn11088(m,b+122,5,9612256,b+48)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=0
*_u8(a,uint32(b)+127)=uint8(ai)
goto u
v: *_i32(a,uint32(b)+32)=d
aj=Fn11088(m,b+112,6,9612262,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=0
*_u8(a,uint32(b)+118)=uint8(al)
u=b+112
goto w
x:v=l4
goto y
z:w=b+122
goto A
B:x=b+128
goto C
D:y=b+336
goto E
F:z=b+370
goto G
}
func Fn11587(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,h,i,b,j,c,k,d,l,e,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A int32
var B,C,D,E,F,G,H,I,J,K,L,N,O,P int64
f=int32(*_u8(a,uint32(l2)+20))
if f!=95{goto a
}
g=int32(*_u8(a,uint32(l2)+21))
if g!=95{goto a
}
h= *_i32(a,uint32(l2)+16)
switch h-5{case 0:goto b
case 1:goto c
case 2:goto d
default:case 5:goto e
case 6:goto f
case 7:goto g
case 8:goto h
}
a:return
h:O= *_i64(a,uint32(l2)+20)
P= *_i64(a,uint32(l2+25))
if O^7598247067776278367|(P^7312272859201106533)!=0{goto a
}
*_i32(a,uint32(l0)+276)=l1
goto a
i:J= *_i64(a,uint32(l2)+20)
K= *_i64(a,uint32(c))
if J^7595168362051952479|(K^8027224784820855397)==0{goto j
}
L= *_i64(a,uint32(l2)+20)
N= *_i64(a,uint32(l2+23))
if L^7809639168886398815|(N^7312272859201106533)!=0{goto a
}
*_i32(a,uint32(l0)+272)=l1
return
k:H= *_i64(a,uint32(l2)+20)
I=int64(*_u16(a,uint32(d)))
if H^7598263560467406687|(I^26478)!=0{goto a
}
*_i32(a,uint32(l0)+264)=l1
return
g:F= *_i64(a,uint32(l2)+20)
G=int64(*_u32(a,uint32(l2+28)))
if F^8391169743467536223|(G^1667855457)!=0{goto a
}
*_i32(a,uint32(l0)+260)=l1
return
l:u= *_i32(a,uint32(l2)+20)
v= *_i32(a,uint32(b))
if u^1853185887|(v^1952805742)==0{goto m
}
x= *_i32(a,uint32(l2)+20)
y= *_i32(a,uint32(l2+23))
if x^1936285535|(y^1952805747)!=0{goto a
}
*_i32(a,uint32(l0)+252)=l1
z= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=z|1073741824
return
c:s= *_i32(a,uint32(l2)+20)
t=int32(*_u16(a,uint32(l2+24)))
if s^1633902431|(t^27756)!=0{goto a
}
*_i32(a,uint32(l0)+256)=l1
return
b:l= *_i32(a,uint32(l2)+20)
e=l2+24
n=int32(*_u8(a,uint32(e)))
if l^1701273439|(n^116)==0{goto n
}
p= *_i32(a,uint32(l2)+20)
q=int32(*_u8(a,uint32(e)))
if p^1702059871|(q^116)!=0{goto a
}
*_i32(a,uint32(l0)+244)=l1
r= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=r|1073741824
return
e:D= *_i64(a,uint32(l2)+20)
d=l2+28
E=int64(*_u16(a,uint32(d)))
if D^8462954688753721183|(E^29795)!=0{goto k
}
*_i32(a,uint32(l0)+232)=l1
return
f:B= *_i64(a,uint32(l2)+20)
c=l2+23
C= *_i64(a,uint32(c))
if B^8247343735774601055|(C^8386676065534439023)!=0{goto i
}
*_i32(a,uint32(l0)+228)=l1
k= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=k|2097152
return
d:i= *_i32(a,uint32(l2)+20)
b=l2+23
j= *_i32(a,uint32(b))
if i^1818451807|(j^1701736300)!=0{goto l
}
*_i32(a,uint32(l0)+236)=l1
return
n: *_i32(a,uint32(l0)+240)=l1
o= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=o|1073741824
return
m: *_i32(a,uint32(l0)+248)=l1
w= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=w|1073741824
return
j: *_i32(a,uint32(l0)+268)=l1
A= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=A|1073741824
return
}
func Fn11847(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var R,S,T,U,c,j,k,V,W,u,X,v,b,w,Y,x int32
var d,e,l,y,z,A,n,Z,B,aa,ab,ac,C,D,ad,ae int32
var h,af,ag,ah,o,p,E,F,f,g,q,G,H,I,r,ai int32
var J,aj,ak,al,K,L,am,an,i,ao,ap,aq,s,t,N,O int32
var P,Q,ar,as int32
var at,au int64
R=l1
S=m.G0
T=m.G4
if S-T<65536{goto f
}
U=m.G0
m.G0=U-32
c= *(*int32)(unsafe.Add(a,_consts[41]))
j= *_i32(a,uint32(c)+64)
*_i32(a,uint32(c)+64)=j+1
k= *(*int32)(unsafe.Add(a,_consts[42]))
if uint32(j)<uint32(k){goto g
}
*(*int32)(unsafe.Add(a,_consts[42]))=k<<2
W= *_i32(a,uint32(c)+68)
u=Fn11463(m,W,k*112)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(c)+68)=u
v=u
h:b=v+j*28
w=0
*_u16(a,uint32(b)+25)=uint16(w)
*_i64(a,uint32(b)+4)= -1
*_i64(a,uint32(b)+12)=4294967295
*_u8(a,uint32(b)+27)=uint8(w)
*_u8(a,uint32(b)+24)=uint8(R)
Y= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(b)+20)=Y
if l2!=0{goto i
}
j:if l3!=0{goto k
}
l:if l0!=0{goto m
}
n:as=m.G0
m.G0=as+32
return b
f:base.Wasm_trap_unreachable()
for{}
g:V= *_i32(a,uint32(c)+68)
v=V
goto h
a:return 0
i:x=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(b)+25)=uint8(x)
if x==1{goto o
}
ab= *_i32(a,uint32(l2)+8)
E=ab
p: *_i32(a,uint32(b)+4)=E
goto j
b:D= *_i32(a,uint32(l2)+8)
ad=int32(*_u8(a,uint32(l2)+16))
if ad!=6{o=D
goto c
}
ae= *(*int32)(unsafe.Add(a,_consts[45]))
h=m.T0[ae].(func(*base.Module,int32)int32)(m,D)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l2)+8)=h
ag=int32(*_u8(a,uint32(h)+4))
if ag&64==0{o=h
goto c
}
ah=0
*_u8(a,uint32(l2)+17)=uint8(ah)
o=h
c:at= *_i64(a,uint32(l2)+12)
p=C+e<<4
*_i32(a,uint32(p)+12)=0
*_i64(a,uint32(p)+4)=at
*_i32(a,uint32(p))=o
E=e
goto p
q:ac= *_i32(a,uint32(d)+124)
C=ac
goto b
o:d= *(*int32)(unsafe.Add(a,_consts[41]))
e= *_i32(a,uint32(d)+116)
*_i32(a,uint32(d)+116)=e+1
l= *(*int32)(unsafe.Add(a,_consts[44]))
if uint32(e)<uint32(l){goto q
}
y=l<<4
z=l
r:A=y+256
n=z+16
if uint32(n)<=uint32(e){y=A
z=n
goto r
}
*(*int32)(unsafe.Add(a,_consts[44]))=n
Z= *_i32(a,uint32(d)+124)
B=Fn11463(m,Z,A)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(d)+124)=B
C=B
goto b
k:F=int32(*_u8(a,uint32(l3)))
*_u8(a,uint32(b)+26)=uint8(F)
if F==1{goto s
}
ak= *_i32(a,uint32(l3)+8)
N=ak
t: *_i32(a,uint32(b)+8)=N
goto l
d:L= *_i32(a,uint32(l3)+8)
am=int32(*_u8(a,uint32(l3)+16))
if am!=6{s=L
goto e
}
an= *(*int32)(unsafe.Add(a,_consts[45]))
i=m.T0[an].(func(*base.Module,int32)int32)(m,L)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l3)+8)=i
ap=int32(*_u8(a,uint32(i)+4))
if ap&64==0{s=i
goto e
}
aq=0
*_u8(a,uint32(l3)+17)=uint8(aq)
s=i
e:au= *_i64(a,uint32(l3)+12)
t=K+g<<4
*_i32(a,uint32(t)+12)=0
*_i64(a,uint32(t)+4)=au
*_i32(a,uint32(t))=s
N=g
goto t
u:al= *_i32(a,uint32(f)+124)
K=al
goto d
s:f= *(*int32)(unsafe.Add(a,_consts[41]))
g= *_i32(a,uint32(f)+116)
*_i32(a,uint32(f)+116)=g+1
q= *(*int32)(unsafe.Add(a,_consts[44]))
if uint32(g)<uint32(q){goto u
}
G=q<<4
H=q
v:I=G+256
r=H+16
if uint32(r)<=uint32(g){G=I
H=r
goto v
}
*(*int32)(unsafe.Add(a,_consts[44]))=r
ai= *_i32(a,uint32(f)+124)
J=Fn11463(m,ai,I)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(f)+124)=J
K=J
goto d
m:O= *(*int32)(unsafe.Add(a,_consts[41]))
P= *_i32(a,uint32(O)+44)
*_i32(a,uint32(O)+44)=P+1
*_i32(a,uint32(b)+12)=P
Q=4
*_u8(a,uint32(l0))=uint8(Q)
*_u8(a,uint32(b)+27)=uint8(Q)
ar= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+8)=ar
goto n
}
func Fn11887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var R,S,T,U,c,j,k,V,W,u,X,v,b,w,Y,x int32
var d,e,l,y,z,A,n,Z,B,aa,ab,ac,C,D,ad,ae int32
var h,af,ag,ah,o,p,E,F,f,g,q,G,H,I,r,ai int32
var J,aj,ak,al,K,L,am,an,i,ao,ap,aq,s,t,N,O int32
var P,Q,ar,as int32
var at,au int64
R=l1
S=m.G0
T=m.G4
if S-T<65536{goto f
}
U=m.G0
m.G0=U-32
c= *(*int32)(unsafe.Add(a,_consts[41]))
j= *_i32(a,uint32(c)+64)
*_i32(a,uint32(c)+64)=j+1
k= *(*int32)(unsafe.Add(a,_consts[42]))
if uint32(j)<uint32(k){goto g
}
*(*int32)(unsafe.Add(a,_consts[42]))=k<<2
W= *_i32(a,uint32(c)+68)
u=Fn11463(m,W,k*112)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(c)+68)=u
v=u
h:b=v+j*28
w=0
*_u16(a,uint32(b)+25)=uint16(w)
*_i64(a,uint32(b)+4)= -1
*_i64(a,uint32(b)+12)=4294967295
*_u8(a,uint32(b)+27)=uint8(w)
*_u8(a,uint32(b)+24)=uint8(R)
Y= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(b)+20)=Y
if l2!=0{goto i
}
j:if l3!=0{goto k
}
l:if l0!=0{goto m
}
n:as=m.G0
m.G0=as+32
return b
f:base.Wasm_trap_unreachable()
for{}
g:V= *_i32(a,uint32(c)+68)
v=V
goto h
a:return 0
i:x=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(b)+25)=uint8(x)
if x==1{goto o
}
ab= *_i32(a,uint32(l2)+8)
E=ab
p: *_i32(a,uint32(b)+4)=E
goto j
b:D= *_i32(a,uint32(l2)+8)
ad=int32(*_u8(a,uint32(l2)+16))
if ad!=6{o=D
goto c
}
ae= *(*int32)(unsafe.Add(a,_consts[45]))
h=m.T0[ae].(func(*base.Module,int32)int32)(m,D)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l2)+8)=h
ag=int32(*_u8(a,uint32(h)+4))
if ag&64==0{o=h
goto c
}
ah=0
*_u8(a,uint32(l2)+17)=uint8(ah)
o=h
c:at= *_i64(a,uint32(l2)+12)
p=C+e<<4
*_i32(a,uint32(p)+12)=0
*_i64(a,uint32(p)+4)=at
*_i32(a,uint32(p))=o
E=e
goto p
q:ac= *_i32(a,uint32(d)+124)
C=ac
goto b
o:d= *(*int32)(unsafe.Add(a,_consts[41]))
e= *_i32(a,uint32(d)+116)
*_i32(a,uint32(d)+116)=e+1
l= *(*int32)(unsafe.Add(a,_consts[44]))
if uint32(e)<uint32(l){goto q
}
y=l<<4
z=l
r:A=y+256
n=z+16
if uint32(n)<=uint32(e){y=A
z=n
goto r
}
*(*int32)(unsafe.Add(a,_consts[44]))=n
Z= *_i32(a,uint32(d)+124)
B=Fn11463(m,Z,A)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(d)+124)=B
C=B
goto b
k:F=int32(*_u8(a,uint32(l3)))
*_u8(a,uint32(b)+26)=uint8(F)
if F==1{goto s
}
ak= *_i32(a,uint32(l3)+8)
N=ak
t: *_i32(a,uint32(b)+8)=N
goto l
d:L= *_i32(a,uint32(l3)+8)
am=int32(*_u8(a,uint32(l3)+16))
if am!=6{s=L
goto e
}
an= *(*int32)(unsafe.Add(a,_consts[45]))
i=m.T0[an].(func(*base.Module,int32)int32)(m,L)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l3)+8)=i
ap=int32(*_u8(a,uint32(i)+4))
if ap&64==0{s=i
goto e
}
aq=0
*_u8(a,uint32(l3)+17)=uint8(aq)
s=i
e:au= *_i64(a,uint32(l3)+12)
t=K+g<<4
*_i32(a,uint32(t)+12)=0
*_i64(a,uint32(t)+4)=au
*_i32(a,uint32(t))=s
N=g
goto t
u:al= *_i32(a,uint32(f)+124)
K=al
goto d
s:f= *(*int32)(unsafe.Add(a,_consts[41]))
g= *_i32(a,uint32(f)+116)
*_i32(a,uint32(f)+116)=g+1
q= *(*int32)(unsafe.Add(a,_consts[44]))
if uint32(g)<uint32(q){goto u
}
G=q<<4
H=q
v:I=G+256
r=H+16
if uint32(r)<=uint32(g){G=I
H=r
goto v
}
*(*int32)(unsafe.Add(a,_consts[44]))=r
ai= *_i32(a,uint32(f)+124)
J=Fn11463(m,ai,I)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(f)+124)=J
K=J
goto d
m:O= *(*int32)(unsafe.Add(a,_consts[41]))
P= *_i32(a,uint32(O)+44)
*_i32(a,uint32(O)+44)=P+1
*_i32(a,uint32(b)+12)=P
Q=2
*_u8(a,uint32(l0))=uint8(Q)
*_u8(a,uint32(b)+27)=uint8(Q)
ar= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+8)=ar
goto n
}
func Fn12480(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aC,aD,aE,aF,aG,aH,f,aI,L,aJ,N,w,O,g,P,x int32
var aK,y,b,z,Q,A,R,S,h,aL,aM,aN,aO,aP,aQ,k int32
var aR,aS,T,aT,U,V,aU,W,aV,c,aW,l,aX,X,aY,B int32
var C,Y,Z,aa,n,ab,o,ac,ad,p,aZ,a0,ae,a1,af,ag int32
var a2,ah,a3,d,a4,q,a5,ai,a6,D,E,aj,ak,al,r,am int32
var s,an,F,i,a7,a8,a9,ao,j,G,ba,bb,H,bc,bd,ap int32
var aq,e,be,t,bf,ar,bg,I,J,as,at,au,u,av,v,aw int32
var bh,ax,bi,ay,az,aA,bj,K,bk,bl,bm,bn,bo,bp,bq,br int32
var aB int32
aC= *_i32(a,uint32(l1)+4)
aD= *_i32(a,uint32(l0)+28)
if uint32(aD)<uint32(aC){goto o
}
aG= *_i32(a,uint32(l1)+8)
aH= *_i32(a,uint32(l1)+12)
f=l0+aH
aI=int32(*_u8(a,uint32(f)+8))
if int32(uint32(aG)>>(uint(aI)%32))&1==0{goto p
}
return l1+28
o:aE=Fn12481(m,l0,l1)
a=m.M
aF=m.ExcPending
if aF==0{return aE
}
b:return 0
p: *_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l0)+12)
aJ= *_i32(a,uint32(L)+28)
N= *_i32(a,uint32(l1)+4)
w=aJ+N*20
O=w-12
g= *_i32(a,uint32(O))
if g&33554431==0{goto a
}
P=int32(*_u8(a,uint32(f)+8))
if P==10{goto q
}
y=P
b=f
z=0
r:if int32(uint32(g)>>(uint(y)%32))&1!=0{goto a
}
if g&29360128==0{goto c
}
if y&255!=8{goto c
}
Q=w-16
if g&4194304!=0{goto s
}
p= *_i32(a,uint32(Q))
aZ=int32(*_u8(a,uint32(p)+4))
if aZ&32!=0{goto t
}
ah=Fn12035(m,p,388)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if ah==0{goto c
}
d=ah
j:a4= *_i32(a,uint32(b))
q= *_i32(a,uint32(a4)+16)
if q==d{goto a
}
a5=int32(*_u8(a,uint32(d)+16))
if a5&1!=0{goto u
}
al=q
v:r= *_i32(a,uint32(al)+8)
am=base.B2i32(r==d)
if r==d{s=am
goto d
}
if r!=0{al=r
goto v
}
s=am
d:an=s
w:if an!=0{goto a
}
c:F= *_i32(a,uint32(O))
if F&4096!=0{goto x
}
y:if F&32768==0{goto e
}
a9=int32(*_u8(a,uint32(b)+8))
if a9!=8{goto e
}
ao= *(*int32)(unsafe.Add(a,_consts[46]))
if ao==0{goto f
}
j=ao
z:G= *_i32(a,uint32(j)+16)
ba=int32(*_u8(a,uint32(j)+24))
if ba==8{goto A
}
if G!=0{aq=G
goto B
}
H= *_i32(a,uint32(j)+12)
if H!=0{goto C
}
D:ap= *_i32(a,uint32(j)+32)
if ap!=0{j=ap
goto z
}
f:aq=0
B:e=aq
E:if e==0{goto e
}
be= *_i32(a,uint32(b))
t= *_i32(a,uint32(be)+16)
if t==e{goto a
}
bf=int32(*_u8(a,uint32(e)+16))
if bf&1!=0{goto F
}
au=t
G:u= *_i32(a,uint32(au)+8)
av=base.B2i32(u==e)
if u==e{v=av
goto g
}
if u!=0{au=u
goto G
}
v=av
g:aw=v
H:if aw!=0{goto a
}
e:if z!=0{goto I
}
k:ax=0
bi= *(*int32)(unsafe.Add(a,_consts[46]))
ay= *_i32(a,uint32(bi)+32)
if ay==ax{K=ax
goto l
}
az=0
aA= *_i32(a,uint32(ay)+12)
if aA==az{K=az
goto l
}
bj= *_i32(a,uint32(aA)+4)
K=int32(uint32(bj)>>31)
l:bk=Fn12049(m,F,b,K,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if bk!=0{goto a
}
m:Fn12047(m,L,w-20,N,f)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
br= *_i32(a,uint32(l0))
aB=br
J:return aB
a:aB=l1+28
goto J
q:x= *_i32(a,uint32(f))
aK=int32(*_u8(a,uint32(x)+16))
y=aK
b=x+8
z=x
goto r
K:bm= *_i32(a,uint32(b))
bn= *_i32(a,uint32(bm)+16)
bo=Fn12061(m,A,bn)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
if bo!=0{goto a
}
goto m
s:A= *_i32(a,uint32(Q))
if g&524288!=0{goto K
}
R= *_i32(a,uint32(A))
if R==0{goto c
}
S=A+4
h=S
L:aL=int32(*_u8(a,uint32(h+6)))
if aL&8!=0{goto M
}
k= *_i32(a,uint32(h))
aR=int32(*_u8(a,uint32(k)+4))
if aR&32!=0{goto N
}
W=Fn12035(m,k,388)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if W==0{goto h
}
c=W
n:aW= *_i32(a,uint32(b))
l= *_i32(a,uint32(aW)+16)
if l==c{goto a
}
aX=int32(*_u8(a,uint32(c)+16))
if aX&1!=0{goto O
}
aa=l
P:n= *_i32(a,uint32(aa)+8)
ab=base.B2i32(n==c)
if n==c{o=ab
goto i
}
if n!=0{aa=n
goto P
}
o=ab
i:ac=o
Q:if ac!=0{goto a
}
h:ad=h+8
if uint32(ad)<uint32(S+R<<3){h=ad
goto L
}
goto c
M:aM= *_i32(a,uint32(h))
aN= *_i32(a,uint32(b))
aO= *_i32(a,uint32(aN)+16)
aP=Fn12061(m,aM,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if aP==0{goto h
}
goto a
N:aS= *(*int32)(unsafe.Add(a,_consts[47]))
T= *_i32(a,uint32(k))
if uint32(int32(uint32(T-1)>>2))<uint32(aS){goto R
}
S:V=Fn12027(m,k,0,128)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
if V!=0{c=V
goto n
}
goto h
R:aT= *(*int32)(unsafe.Add(a,_consts[20]))
U= *_i32(a,uint32(aT+T))
if U!=0{c=U
goto n
}
goto S
O:X= *_i32(a,uint32(l)+312)
if X==0{goto T
}
aY= *_i32(a,uint32(l)+328)
B=aY
C=X-1
U:Y= *_i32(a,uint32(B))
Z=base.B2i32(Y==c)
if Y==c{o=Z
goto i
}
if C!=0{B=B+4
C=C-1
goto U
}
o=Z
goto i
T:ac=0
goto Q
t:a0= *(*int32)(unsafe.Add(a,_consts[47]))
ae= *_i32(a,uint32(p))
if uint32(int32(uint32(ae-1)>>2))<uint32(a0){goto V
}
W:ag=Fn12027(m,p,0,128)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if ag!=0{d=ag
goto j
}
goto c
V:a1= *(*int32)(unsafe.Add(a,_consts[20]))
af= *_i32(a,uint32(a1+ae))
if af!=0{d=af
goto j
}
goto W
u:ai= *_i32(a,uint32(q)+312)
if ai==0{goto X
}
a6= *_i32(a,uint32(q)+328)
D=a6
E=ai-1
Y:aj= *_i32(a,uint32(D))
ak=base.B2i32(aj==d)
if aj==d{s=ak
goto d
}
if E!=0{D=D+4
E=E-1
goto Y
}
s=ak
goto d
X:an=0
goto w
x:i=0
a7=Fn11607(m,b,i,i,i,i,i)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
if a7!=0{goto a
}
goto y
A:bb= *_i32(a,uint32(G)+16)
e=bb
goto E
C:bc=int32(*_u8(a,uint32(H)))
if bc!=1{goto f
}
bd= *_i32(a,uint32(H)+12)
if bd!=0{goto f
}
goto D
F:ar= *_i32(a,uint32(t)+312)
if ar==0{goto Z
}
bg= *_i32(a,uint32(t)+328)
I=bg
J=ar-1
aa:as= *_i32(a,uint32(I))
at=base.B2i32(as==e)
if as==e{v=at
goto g
}
if J!=0{I=I+4
J=J-1
goto aa
}
v=at
goto g
Z:aw=0
goto H
I:bh= *_i32(a,uint32(z)+24)
if bh!=0{goto m
}
goto k
goto k
}
func Fn12612(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,W,X,p,Y,Z,b,q,aa,j,D,E,ab,F,d,ac int32
var e,ad,r,f,ae,c,G,H,af,s,ag,ah,ai,aj,ak,t int32
var al,u,am,I,an,ao,ap,aq,J,ar,g,K,as,L,at,v int32
var i,w,au,N,x,O,k,l,P,av,aw,Q,y,R,z,n int32
var S,ax,ay,A,az,aA,aB,h,aC,aD,o,aE,aF,aG,aH,aI int32
var B,T,C,aJ,aK,aL,aM,aN int32
var U,aO,aP int64
V=m.G0
W=m.G4
if V-W<65536{goto k
}
X=m.G0
m.G0=X-32
*_i32(a,uint32(l0))=l1
p= *_i32(a,uint32(l1)+16)
Y= *_i32(a,uint32(l0)+40)
Z= *_i32(a,uint32(l1)+12)
b=l0+Z
q= *_i32(a,uint32(l1)+8)
aa= *_i32(a,uint32(l1)+4)
j=l0+aa
D=int32(*_u8(a,uint32(j)+8))
if D!=8{goto l
}
F=j
m:d= *_i32(a,uint32(F))
ac= *_i32(a,uint32(d)+16)
e=Y+p&-4
ad= *_i32(a,uint32(e))
if ac==ad{goto n
}
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
c:S= *_i32(a,uint32(q))
ax= *_i32(a,uint32(d)+20)
ay= *_i32(a,uint32(ax)+36)
A=m.T0[ay].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,S,1,e)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if A==0{goto o
}
aI=int32(*_u8(a,uint32(A)+8))
if aI!=15{B=A
goto e
}
*_i32(a,uint32(b)+8)=15
a:aM= *_i32(a,uint32(l0))
aN=m.G0
m.G0=aN+32
return aM+28
k:base.Wasm_trap_unreachable()
for{}
f:Fn12307(m,j,q,l1,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
*_i32(a,uint32(b)+8)=15
goto a
l:if D!=10{goto f
}
E= *_i32(a,uint32(j))
ab=int32(*_u8(a,uint32(E)+16))
if ab!=8{goto f
}
F=E+8
goto m
n:r= *_i32(a,uint32(e)+4)
if 16<=r{goto p
}
if 0<r{goto c
}
g= *_i32(a,uint32(d)+24)
if g==0{goto c
}
K= *_i32(a,uint32(g))
if 2<=uint32(K){goto q
}
v=g
r:i= *_i32(a,uint32(q))
w= *_i32(a,uint32(v)+16)
au= *_i32(a,uint32(v)+12)
U= *_i64(a,uint32(i)+8)
N= *_i32(a,uint32(w+(au|base.I32_wrap_i64(U))<<2))
if N== -1{goto s
}
x=N+w
O= *_i32(a,uint32(x)+24)
if O==i{z=x
goto g
}
k=x
l=O
t:aO= *_i64(a,uint32(k)+16)
if aO!=U{goto d
}
if l==0{goto d
}
P= *_i32(a,uint32(l)+16)
av= *_i32(a,uint32(i)+16)
if P!=av{goto d
}
aw=Fn37983(m,l+20,i+20,P)
a=m.M
if aw==0{z=k
goto g
}
d:Q= *_i32(a,uint32(k)+12)
if Q== -1{goto u
}
y=Q+w
R= *_i32(a,uint32(y)+24)
if R!=i{k=y
l=R
goto t
}
z=y
g:n=z
h:if n==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=n
goto a
p:f=r+d
ae=int32(*_u8(a,uint32(f)+8))
if ae==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=f
c= *_i32(a,uint32(e)+8)
if c==0{goto a
}
G= *_i32(a,uint32(c)+4)
if G&7296==0{goto i
}
if G&128==0{goto v
}
w:al=int32(*_u8(a,uint32(f)+8))
if al==8{goto x
}
ao=int32(*_u8(a,uint32(c)+4))
if ao&128!=0{goto y
}
Fn12056(m,c,8411317)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
z: *_i32(a,uint32(b)+8)=15
goto a
i:J=p&3
if J==0{goto a
}
Fn12089(m,b,f,c,J)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
goto a
v:H= *(*int32)(unsafe.Add(a,_consts[48]))
if H==0{goto A
}
s=H
B:ag= *_i32(a,uint32(c)+20)
if s==ag{goto C
}
ah=int32(*_u8(a,uint32(c)+5))
if ah&8==0{goto D
}
ai= *_i32(a,uint32(c)+32)
aj= *_i32(a,uint32(ai)+20)
ak=Fn13547(m,aj,s)
a=m.M
t=ak
j:if t!=0{goto i
}
goto w
A:af=Fn12017(m)
a=m.M
s=af
goto B
C:t=1
goto j
D:t=0
goto j
x:u= *_i32(a,uint32(f))
am= *_i32(a,uint32(f)+4)
I= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=I
*_i32(a,uint32(b)+4)=am
*_i32(a,uint32(b))=u
if I&65280==0{goto a
}
an= *_i32(a,uint32(u))
*_i32(a,uint32(u))=an+1
goto a
y:Fn12054(m,c)
a=m.M
ap=m.ExcPending
if ap==0{goto z
}
b:return 0
q:as=int32(*_u8(a,uint32(g)+4))
if as&64==0{goto E
}
F:L=Fn13279(m,g)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
*_i32(a,uint32(d)+24)=L
v=L
goto r
E: *_i32(a,uint32(g))=K-1
goto F
s:n=0
goto h
u:n=0
goto h
e: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=B
T=p&3
if T==0{goto a
}
C= *_i32(a,uint32(e)+8)
if C==0{goto a
}
aJ= *_i32(a,uint32(C)+28)
if aJ&33554431==0{goto a
}
Fn12089(m,b,B,C,T)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
goto a
o:aA= *_i32(a,uint32(d)+20)
aB= *_i32(a,uint32(aA)+20)
h=m.T0[aB].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,S,1,e,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if b==h{goto G
}
aH= *(*int32)(unsafe.Add(a,_consts[8]))
if aH==0{B=h
goto e
}
*_i32(a,uint32(b)+8)=15
goto a
G:aD=int32(*_u8(a,uint32(h)+8))
if aD!=10{goto a
}
o= *_i32(a,uint32(h))
aE= *_i32(a,uint32(o))
if aE!=1{goto a
}
aP= *_i64(a,uint32(o)+8)
aF= *_i32(a,uint32(o)+16)
*_i32(a,uint32(h)+8)=aF
*_i64(a,uint32(h))=aP
Fn11458(m,o)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
goto a
goto a
}
func Fn12926(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,D,E,F,G,H,I,e,o,J,K,L,c,p,N,O int32
var g,P,q,Q,r,R,S,d,T,U,s,V,h,W,t,X int32
var u,Y,Z,f,i,aa,v,ab,ac,j,ad,w,ae,x,af,ag int32
var ah,k,l,ai,y,aj,ak,n,al,z,am,A,an,ao,ap,aq int32
var ar,B int32
var as,at,C,au int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
D=int32(*_u8(a,uint32(b)+204))
if D&2!=0{goto f
}
Fn13803(m,b+56)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn13803(m,b+72)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l1)+4)
e=l0+I
o=int32(*_u8(a,uint32(e)+8))
J= *_i32(a,uint32(l0)+12)
K=int32(*_u8(a,uint32(J)+5))
if K&16!=0{goto g
}
f= *_i32(a,uint32(e))
if o&255==10{goto h
}
at= *_i64(a,uint32(e)+4)
*_i64(a,uint32(b)+60)=at
*_i32(a,uint32(b)+56)=f
b:ah= *_i32(a,uint32(l1)+8)
k=l0+ah
l= *_i32(a,uint32(k))
ai= *_i32(a,uint32(k)+4)
y= *_i32(a,uint32(k)+8)
*_i32(a,uint32(b)+80)=y
*_i32(a,uint32(b)+76)=ai
*_i32(a,uint32(b)+72)=l
if y&65280!=0{goto i
}
j:ak= *_i32(a,uint32(l1)+8)
n=l0+ak
al=int32(*_u8(a,uint32(n)+9))
if al==0{goto c
}
z= *_i32(a,uint32(n))
am= *_i32(a,uint32(z))
A=am-1
*_i32(a,uint32(z))=A
if A!=0{goto c
}
an= *_i32(a,uint32(n))
Fn13802(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c:ap=int32(*_u8(a,uint32(b)+80))
if ap!=4{goto d
}
C= *_i64(a,uint32(b)+72)
au= *_i64(a,uint32(b)+112)
if C<=au{goto d
}
*_i64(a,uint32(b)+112)=C
d:aq=int32(*_u8(a,uint32(l1)+27))
if aq!=0{goto k
}
*_i32(a,uint32(b)+104)=0
l: *_i32(a,uint32(l0))=l1
return 1
f:E=Fn12917(m,l0,l1)
a=m.M
F=m.ExcPending
if F==0{return E
}
a:return 0
g:if o&255==12{goto m
}
c=e
n:p=int32(*_u8(a,uint32(c)+8))
N= *_i32(a,uint32(l1)+16)
if N==1{goto o
}
if p&255!=10{goto p
}
q:r= *_i32(a,uint32(c))
R= *_i32(a,uint32(r))
*_i32(a,uint32(r))=R+1
S= *_i32(a,uint32(c))
s=S
r: *_i32(a,uint32(b)+64)=778
*_i32(a,uint32(b)+56)=s
e:V= *_i32(a,uint32(l1)+4)
h=l0+V
W=int32(*_u8(a,uint32(h)+9))
if W==0{goto b
}
t= *_i32(a,uint32(h))
X= *_i32(a,uint32(t))
u=X-1
*_i32(a,uint32(t))=u
if u!=0{goto b
}
Y= *_i32(a,uint32(h))
Fn13802(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
m:L= *_i32(a,uint32(e))
c=L
goto n
p:d=Fn11437(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i64(a,uint32(d))=111669149698
as= *_i64(a,uint32(c))
U= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=U
*_i64(a,uint32(d)+8)=as
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
s=d
goto r
o:if p&255==10{goto q
}
Fn13870(m,8,8990232,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
g= *_i32(a,uint32(c))
P= *_i32(a,uint32(c)+4)
q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+64)=q
*_i32(a,uint32(b)+60)=P
*_i32(a,uint32(b)+56)=g
if q&65280==0{goto e
}
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto e
h:i= *_i32(a,uint32(f)+8)
aa= *_i32(a,uint32(f)+12)
v= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+64)=v
*_i32(a,uint32(b)+60)=aa
*_i32(a,uint32(b)+56)=i
if v&65280!=0{goto s
}
t:ac= *_i32(a,uint32(l1)+4)
j=l0+ac
ad=int32(*_u8(a,uint32(j)+9))
if ad==0{goto b
}
w= *_i32(a,uint32(j))
ae= *_i32(a,uint32(w))
x=ae-1
*_i32(a,uint32(w))=x
if x!=0{goto b
}
af= *_i32(a,uint32(j))
Fn13802(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
s:ab= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ab+1
goto t
i:aj= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aj+1
goto j
k:ar= *_i32(a,uint32(l1)+12)
B=l0+ar
*_i32(a,uint32(b)+104)=B
*_i32(a,uint32(B)+8)=1
goto l
}
func Fn13034(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,C,D,E,F,r,d,f,g,G,H,h,I,J,K,b int32
var e,i,j,L,N,k,O,P,Q,c,R,S,T,l,U,s int32
var V,t,W,X,Y,Z,n,aa,u,ab,v,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,o,al,w,am,x,an,ao,ap,aq,ar,as,p int32
var at,y,au,z,av,aw,ax,ay,A,az,aA,aB,B,aC int32
_=ax
q=0
C=m.G0
D=m.G4
if C-D<65536{goto j
}
E=m.G0
m.G0=E-32
*_i32(a,uint32(l0))=l1
F= *_i32(a,uint32(l1)+12)
r=l0+F
*_i32(a,uint32(r)+8)=1
d= *_i32(a,uint32(l1)+4)
f=int32(*_u8(a,uint32(l1)+25))
if f&6!=0{goto k
}
switch f-1{case 0:goto l
default:b=q
case 7:goto m
}
a:e= *_i32(a,uint32(l1)+8)
i=int32(*_u8(a,uint32(l1)+26))
if i&6!=0{goto n
}
switch i-1{case 0:goto o
default:c=q
case 7:goto p
}
b:R= *(*int32)(unsafe.Add(a,_consts[8]))
if R!=0{goto q
}
af= *(*int32)(unsafe.Add(a,_consts[49]))
ag= *_i32(a,uint32(l1)+16)
ah= *_i32(a,uint32(af+ag<<2))
m.T0[ah].(func(*base.Module,int32,int32,int32))(m,r,b,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
aj=int32(*_u8(a,uint32(l1)+25))
if aj&6==0{goto g
}
ak= *_i32(a,uint32(l1)+4)
o=l0+ak
al=int32(*_u8(a,uint32(o)+9))
if al==0{goto h
}
w= *_i32(a,uint32(o))
am= *_i32(a,uint32(w))
x=am-1
*_i32(a,uint32(w))=x
if x!=0{goto h
}
an= *_i32(a,uint32(o))
Fn13802(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
ap=int32(*_u8(a,uint32(l1)+25))
if ap&6==0{goto g
}
h:aq= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0+aq)+8)=0
g:ar=int32(*_u8(a,uint32(l1)+26))
if ar&6==0{goto d
}
as= *_i32(a,uint32(l1)+8)
p=l0+as
at=int32(*_u8(a,uint32(p)+9))
if at==0{goto d
}
y= *_i32(a,uint32(p))
au= *_i32(a,uint32(y))
z=au-1
*_i32(a,uint32(y))=z
if z!=0{goto d
}
av= *_i32(a,uint32(p))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
d:ax=27830836
ay= *(*int32)(unsafe.Add(a,_consts[50]))
A=ay-1
*(*int32)(unsafe.Add(a,_consts[50]))=A
if A==0{goto r
}
s:az=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if az==1{goto t
}
i:aB= *_i32(a,uint32(l0))
B=aB+28
u:aC=m.G0
m.G0=aC+32
return B
j:base.Wasm_trap_unreachable()
for{}
k:if f==2{goto v
}
g=l0+d
G=int32(*_u8(a,uint32(g)+8))
if G!=10{b=g
goto a
}
H= *_i32(a,uint32(g))
b=H+8
goto a
v:b=l0+d
goto a
m:h=l0+d
I=int32(*_u8(a,uint32(h)+8))
switch I{case 0:goto w
default:b=h
goto a
case 10:goto x
}
l:b=d
goto a
x:K= *_i32(a,uint32(h))
b=K+8
goto a
w:Fn12090(m,d,l0)
a=m.M
J=m.ExcPending
if J==0{b=28089048
goto a
}
c:return 0
n:if i==2{goto y
}
j=l0+e
L=int32(*_u8(a,uint32(j)+8))
if L!=10{c=j
goto b
}
N= *_i32(a,uint32(j))
c=N+8
goto b
y:c=l0+e
goto b
p:k=l0+e
O=int32(*_u8(a,uint32(k)+8))
switch O{case 0:goto z
default:c=k
goto b
case 10:goto A
}
o:c=e
goto b
A:Q= *_i32(a,uint32(k))
c=Q+8
goto b
z:Fn12090(m,e,l0)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
c=28089048
goto b
q:S=int32(*_u8(a,uint32(l1)+25))
if S&6==0{goto e
}
T= *_i32(a,uint32(l1)+4)
l=l0+T
U=int32(*_u8(a,uint32(l)+9))
if U==0{goto e
}
s= *_i32(a,uint32(l))
V= *_i32(a,uint32(s))
t=V-1
*_i32(a,uint32(s))=t
if t!=0{goto e
}
W= *_i32(a,uint32(l))
Fn13802(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
e:Y=int32(*_u8(a,uint32(l1)+26))
if Y&6==0{goto f
}
Z= *_i32(a,uint32(l1)+8)
n=l0+Z
aa=int32(*_u8(a,uint32(n)+9))
if aa==0{goto f
}
u= *_i32(a,uint32(n))
ab= *_i32(a,uint32(u))
v=ab-1
*_i32(a,uint32(u))=v
if v!=0{goto f
}
ac= *_i32(a,uint32(n))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
f:ae= *_i32(a,uint32(l0))
B=ae
goto u
r: *(*int32)(unsafe.Add(a,_consts[50]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
t:Fn12099(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
goto i
goto i
}
func Fn13207(m*base.Module,l0 int32){a:=m.M
var F,G,H,I,i,q,r,J,j,K,L,c,s,N,t,u int32
var O,P,Q,R,S,T,U,V,d,W,v,w,x,X,e,y int32
var z,f,g,Y,A,k,h,Z,aa,l,ab,B,ac,ad,n,ae int32
var C,af,o,ag,ah,p,ai,b,aj,ak,D,E,al,am,an int32
_,_=O,al
F=m.G0
G=m.G4
if F-G<65536{goto h
}
H=m.G0
m.G0=H-32
I=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if I==0{goto i
}
d:an=m.G0
m.G0=an+32
return
h:base.Wasm_trap_unreachable()
for{}
j:Q=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if Q!=1{goto e
}
R=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if R&1!=0{goto e
}
S= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=S+1
T= *(*int32)(unsafe.Add(a,_consts[60]))
U=m.T0[T].(func(*base.Module)int32)(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if 100<=U{goto k
}
X= *(*int32)(unsafe.Add(a,_consts[57]))
e=X
l:if 999999999<uint32(e){goto b
}
y=999990000
if uint32(y)<=uint32(e){goto m
}
z=e
n:f=z+10000
g= *(*int32)(unsafe.Add(a,_consts[61]))
if uint32(f)<=uint32(g){l=f
goto f
}
Y= *(*int32)(unsafe.Add(a,_consts[54]))
A=131072
if uint32(g)<uint32(A){goto o
}
k=g+A
p:if 1073741824<=uint32(k){goto q
}
h=k
r:Z=Fn11469(m,Y,h<<2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[61]))=h
*(*int32)(unsafe.Add(a,_consts[54]))=Z
if uint32(h)<uint32(f){goto b
}
l=f
f: *(*int32)(unsafe.Add(a,_consts[57]))=l
b:ab= *_i32(a,uint32(l0))
B=ab-1
*_i32(a,uint32(l0))=B
if B==0{goto s
}
ad= *_i32(a,uint32(l0)+4)
if 1023<uint32(ad){goto c
}
e:n= *(*int32)(unsafe.Add(a,_consts[53]))
if n!=0{goto t
}
o= *(*int32)(unsafe.Add(a,_consts[56]))
ag= *(*int32)(unsafe.Add(a,_consts[61]))
if o!=ag{goto u
}
Fn13208(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[56]))
ai= *(*int32)(unsafe.Add(a,_consts[61]))
if p==ai{goto c
}
*(*int32)(unsafe.Add(a,_consts[56]))=p+1
b=p
g:aj= *(*int32)(unsafe.Add(a,_consts[54]))
*_i32(a,uint32(aj+b<<2))=l0
ak= *_i32(a,uint32(l0)+4)
D=524288
if uint32(D)<=uint32(b){goto v
}
E=b
w: *_i32(a,uint32(l0)+4)=ak&1023|E<<10-1073741824
al=28093232
am= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=am+1
c:goto d
i:i= *(*int32)(unsafe.Add(a,_consts[53]))
if i!=0{goto x
}
j= *(*int32)(unsafe.Add(a,_consts[56]))
K= *(*int32)(unsafe.Add(a,_consts[57]))
if uint32(K)<=uint32(j){goto j
}
*(*int32)(unsafe.Add(a,_consts[56]))=j+1
L= *(*int32)(unsafe.Add(a,_consts[54]))
c=j
s=L
y: *_i32(a,uint32(s+c<<2))=l0
N= *_i32(a,uint32(l0)+4)
t=524288
if uint32(t)<=uint32(c){goto z
}
u=c
A: *_i32(a,uint32(l0)+4)=N&1023|u<<10-1073741824
O=28093232
P= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=P+1
goto d
x:q= *(*int32)(unsafe.Add(a,_consts[54]))
r=2
J= *_i32(a,uint32(q+i<<(uint(r)%32)))
*(*int32)(unsafe.Add(a,_consts[53]))=int32(uint32(J)>>(uint(r)%32))
c=i
s=q
goto y
z:u=c&524287|t
goto A
a:return
k:d= *(*int32)(unsafe.Add(a,_consts[57]))
W= *(*int32)(unsafe.Add(a,_consts[55]))
if uint32(d)<=uint32(W){e=d
goto l
}
if uint32(d)<10002{goto b
}
v=10001
w=d-10000
if uint32(w)<=uint32(v){goto B
}
x=w
C:l=x
goto f
B:x=v
goto C
m:z=y
goto n
o:k=g<<1
goto p
q:h=1073741824
goto r
s:Fn13802(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
t:ae= *(*int32)(unsafe.Add(a,_consts[54]))
C=2
af= *_i32(a,uint32(ae+n<<(uint(C)%32)))
*(*int32)(unsafe.Add(a,_consts[53]))=int32(uint32(af)>>(uint(C)%32))
b=n
goto g
u: *(*int32)(unsafe.Add(a,_consts[56]))=o+1
b=o
goto g
v:E=b&524287|D
goto w
}
func Fn13649(m*base.Module,l0 int32)int32{a:=m.M
var I,J,K,b,d,s,L,N,O,P,Q,R,t,S,n,T int32
var o,U,V,u,p,W,q,g,f,X,v,Y,w,x,y,Z int32
var aa,h,e,ab,z,ac,ad,ae,A,B,af,ag,ah,ai,C,aj int32
var ak,al,am,an,D,ao,ap,aq,ar,as,at,i,au,av,c int32
var aw,j,k,E,F,l,G,H int64
var r float64
_=Z
I=m.G0
J=m.G4
if I-J<65536{goto c
}
K=m.G0
b=K-1120
m.G0=b
d=l0
d:s=int32(*_u8(a,uint32(d)+8))
if s!=10{goto e
}
at= *_i32(a,uint32(d))
d=at+8
goto d
c:base.Wasm_trap_unreachable()
for{}
a:m.G0=b+1120
return c
f:i= *_i32(a,uint32(d))
au=int32(*_u8(a,uint32(i)+4))
if au&64!=0{c=i
goto a
}
av= *_i32(a,uint32(i))
*_i32(a,uint32(i))=av+1
c=i
goto a
e:switch s-3{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto f
case 4:goto j
case 5:goto k
case 6:goto l
default:}
L= *(*int32)(unsafe.Add(a,_consts[12]))
c=L
goto a
k:C= *_i32(a,uint32(d))
aj= *_i32(a,uint32(C)+20)
ak= *_i32(a,uint32(aj)+72)
al=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,C,b+32,6)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if al==0{goto m
}
D=0
ao= *(*int32)(unsafe.Add(a,_consts[8]))
if ao!=0{c=D
goto a
}
ap= *_i32(a,uint32(d))
aq= *_i32(a,uint32(ap)+16)
ar= *_i32(a,uint32(aq)+4)
*_i32(a,uint32(b)+16)=ar
Fn13876(m,0,8848395,b+16)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
c=D
goto a
j:B=0
Fn13870(m,2,8740037,B)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
ag= *(*int32)(unsafe.Add(a,_consts[8]))
if ag!=0{c=B
goto a
}
ah= *(*int32)(unsafe.Add(a,_consts[64]))
ai= *_i32(a,uint32(ah)+208)
c=ai
goto a
i:r= *_f64(a,uint32(d))
w=1
x= *(*int32)(unsafe.Add(a,_consts[65]))
if uint32(x)<=uint32(w){goto n
}
y=x
o:Z=Fn13800(m,r,y,46,69,b+32)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
h=Fn37997(m,b+32)
a=m.M
e=Fn11462(m,(h+28)&-8)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
*_i32(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
z=e+20
if h!=0{goto p
}
q:ac=0
*_u8(a,uint32(h+z))=uint8(ac)
if base.F64_ne(r,r)!=0{goto r
}
A=534
s: *_i32(a,uint32(e)+4)=A
c=e
goto a
h:j= *_i64(a,uint32(d))
if uint64(j)<=9{goto t
}
t=b+52
if j<0{goto u
}
V=0
*_u8(a,uint32(b)+52)=uint8(V)
u=t
l=j
v:p=u-1
G=10
H=base.I64_div_u_s(l,G)
W=base.I32_wrap_i64(l-H*G)|48
*_u8(a,uint32(p))=uint8(W)
if 9<uint64(l){u=p
l=H
goto v
}
q=p
w:g=t-q
f=Fn11462(m,(g+28)&-8)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
*_i32(a,uint32(f)+16)=g
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f))=1
v=f+20
if g!=0{goto x
}
y: *_i32(a,uint32(f)+4)=534
Y=0
*_u8(a,uint32(g+v))=uint8(Y)
c=f
goto a
l:O= *_i32(a,uint32(d))
aw= *_i64(a,uint32(O)+8)
*_i64(a,uint32(b))=aw
P=Fn13852(m,0,9011088,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
c=P
goto a
g:N= *(*int32)(unsafe.Add(a,_consts[62]))
c=N
goto a
b:return 0
t:R= *_i32(a,uint32(base.I32_wrap_i64(j)<<2)+uint32(_consts[63]))
c=R
goto a
u:S=0
*_u8(a,uint32(b)+52)=uint8(S)
n=b+51
k=0-j
z:E=10
F=base.I64_div_u_s(k,E)
T=base.I32_wrap_i64(k-F*E)|48
*_u8(a,uint32(n))=uint8(T)
o=n-1
if 9<uint64(k){n=o
k=F
goto z
}
U=45
*_u8(a,uint32(o))=uint8(U)
q=o
goto w
x:base.MemoryCopy(m,v,q,g)
goto y
n:y=w
goto o
p:base.MemoryCopy(m,z,b+32,h)
goto q
r:Fn13644(m,6)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
ae= *_i32(a,uint32(e)+4)
A=ae|512
goto s
m:an= *_i32(a,uint32(b)+32)
c=an
goto a
}
func Fn13655(m*base.Module,l0 int32)int32{a:=m.M
var G,H,I,b,d,s,J,K,L,N,O,P,t,Q,n,R int32
var o,S,T,u,p,U,q,g,f,V,v,W,w,x,y,X int32
var Y,h,e,Z,z,aa,ab,ac,A,ad,ae,af,B,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,i,as,at,c int32
var au,j,k,C,D,l,E,F int64
var r float64
_=X
G=m.G0
H=m.G4
if G-H<65536{goto d
}
I=m.G0
b=I-1120
m.G0=b
d=l0
e:s=int32(*_u8(a,uint32(d)+8))
if s!=10{goto f
}
ar= *_i32(a,uint32(d))
d=ar+8
goto e
d:base.Wasm_trap_unreachable()
for{}
a:m.G0=b+1120
return c
g:i= *_i32(a,uint32(d))
as=int32(*_u8(a,uint32(i)+4))
if as&64!=0{c=i
goto a
}
at= *_i32(a,uint32(i))
*_i32(a,uint32(i))=at+1
c=i
goto a
f:switch s-3{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto g
case 4:goto k
case 5:goto l
case 6:goto m
default:}
J= *(*int32)(unsafe.Add(a,_consts[12]))
c=J
goto a
l:B= *_i32(a,uint32(d))
ag= *_i32(a,uint32(B)+20)
ah= *_i32(a,uint32(ag)+72)
ai=m.T0[ah].(func(*base.Module,int32,int32,int32)int32)(m,B,b+32,6)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if ai==0{goto n
}
al= *(*int32)(unsafe.Add(a,_consts[8]))
if al==0{goto o
}
c:aq= *(*int32)(unsafe.Add(a,_consts[12]))
c=aq
goto a
k:Fn13870(m,2,8740037,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
ae= *(*int32)(unsafe.Add(a,_consts[64]))
af= *_i32(a,uint32(ae)+208)
c=af
goto a
j:r= *_f64(a,uint32(d))
w=1
x= *(*int32)(unsafe.Add(a,_consts[65]))
if uint32(x)<=uint32(w){goto p
}
y=x
q:X=Fn13800(m,r,y,46,69,b+32)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
h=Fn37997(m,b+32)
a=m.M
e=Fn11462(m,(h+28)&-8)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
*_i32(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
z=e+20
if h!=0{goto r
}
s:aa=0
*_u8(a,uint32(h+z))=uint8(aa)
if base.F64_ne(r,r)!=0{goto t
}
A=534
u: *_i32(a,uint32(e)+4)=A
c=e
goto a
i:j= *_i64(a,uint32(d))
if uint64(j)<=9{goto v
}
t=b+52
if j<0{goto w
}
T=0
*_u8(a,uint32(b)+52)=uint8(T)
u=t
l=j
x:p=u-1
E=10
F=base.I64_div_u_s(l,E)
U=base.I32_wrap_i64(l-F*E)|48
*_u8(a,uint32(p))=uint8(U)
if 9<uint64(l){u=p
l=F
goto x
}
q=p
y:g=t-q
f=Fn11462(m,(g+28)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
*_i32(a,uint32(f)+16)=g
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f))=1
v=f+20
if g!=0{goto z
}
A: *_i32(a,uint32(f)+4)=534
W=0
*_u8(a,uint32(g+v))=uint8(W)
c=f
goto a
m:L= *_i32(a,uint32(d))
au= *_i64(a,uint32(L)+8)
*_i64(a,uint32(b))=au
N=Fn13852(m,0,9011088,b)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
c=N
goto a
h:K= *(*int32)(unsafe.Add(a,_consts[62]))
c=K
goto a
b:return 0
v:P= *_i32(a,uint32(base.I32_wrap_i64(j)<<2)+uint32(_consts[63]))
c=P
goto a
w:Q=0
*_u8(a,uint32(b)+52)=uint8(Q)
n=b+51
k=0-j
B:C=10
D=base.I64_div_u_s(k,C)
R=base.I32_wrap_i64(k-D*C)|48
*_u8(a,uint32(n))=uint8(R)
o=n-1
if 9<uint64(k){n=o
k=D
goto B
}
S=45
*_u8(a,uint32(o))=uint8(S)
q=o
goto y
z:base.MemoryCopy(m,v,q,g)
goto A
p:y=w
goto q
r:base.MemoryCopy(m,z,b+32,h)
goto s
t:Fn13644(m,6)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
ac= *_i32(a,uint32(e)+4)
A=ac|512
goto u
n:ak= *_i32(a,uint32(b+32))
c=ak
goto a
o:am= *_i32(a,uint32(d))
an= *_i32(a,uint32(am)+16)
ao= *_i32(a,uint32(an)+4)
*_i32(a,uint32(b)+16)=ao
Fn13876(m,0,8848395,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
goto c
goto c
}
func Fn13709(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,d,e,c int32
if l1!=0{a=l0
for{d=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
e=int32(*(*uint8)(unsafe.Add(b,uint32(d)+uint32(_consts[23]))))
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(e)
c=a+1
if uint32(c)<uint32(l0+l1){a=c
continue
}
break
break
}
}else{}
return
}
func Fn13918(m*base.Module,l0 int32)int32{a:=m.M
var ae,b,d,l,af,ag,n,e,ah,ai,D,aj,E,o,ak,al int32
var am,F,an,G,H,ao,ap,aq,ar,as,at,I,J,p,q,r int32
var g,au,s,K,t,av,u,aw,ax,L,ay,j,N,O,P,v int32
var az,aA,aB,Q,aC,R,S,aD,aE,T,w,U,x,V,y,z int32
var W,A,aF,B,aG,aH,X,aI,Y,k,Z,aJ,aa,f,aK,ab int32
var aL,aM,aN,aO,aP,aQ,ac,aR,C,h,aS,i,aT,aU,ad,aV int32
var c int32
_,_,_,_,_=ah,al,aw,aA,aG
ae=m.G0
b=ae-32
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[66]))
*_i64(a,uint32(b)+16)=0
l=1
if d==0{c=l
goto b
}
af=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if af&1!=0{c=l
goto b
}
ag=int32(*_u8(a,uint32(d)+46))
if ag!=0{c=l
goto b
}
n= *(*int32)(unsafe.Add(a,_consts[68]))
if n!=0{goto d
}
aq= *_i32(a,uint32(d)+68)
ar= *(*int32)(unsafe.Add(a,_consts[69]))
Fn13919(m,b+16,aq,ar,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e:Fn13920(m,b+16,0,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
I=b+12
if I!=0{goto f
}
J=l0+24
g:p= *_i32(a,uint32(l0))
*_i32(a,uint32(J))=p
if p!=0{goto h
}
q=0
i:if q!=0{goto j
}
k:z= *_i32(a,uint32(b)+16)
if z==0{goto l
}
W= *_i32(a,uint32(z)+16)
A=W+2
aF= *_i32(a,uint32(b)+20)
if uint32(A)<uint32(aF){Y=z
k=A
Z=W
goto m
}
B=A
n:aG=Fn13743(m,b+16,B,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
X= *_i32(a,uint32(b)+16)
aI= *_i32(a,uint32(X)+16)
Y=X
k=B
Z=aI
m:aJ=2573
*_u16(a,uint32(Y+Z)+20)=uint16(aJ)
aa= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aa)+16)=k
f=k
o:aK= *_i32(a,uint32(d)+4)
ab=Fn14035(m,aK,aa+k+20-f,f,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if ab<0{goto p
}
C=f-ab
q:if 0<C{f=C
goto o
}
h=1
r:aS=1
*_u8(a,uint32(d)+46)=uint8(aS)
i= *_i32(a,uint32(b)+16)
if i==0{c=h
goto b
}
aT=int32(*_u8(a,uint32(i)+4))
if aT&64!=0{c=h
goto b
}
aU= *_i32(a,uint32(i))
ad=aU-1
*_i32(a,uint32(i))=ad
if ad!=0{c=h
goto b
}
Fn11415(m,i)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
c=h
b:m.G0=b+32
return c
d:e=Fn37997(m,n)
a=m.M
ah=Fn13743(m,b+16,e,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if e!=0{goto s
}
t:E= *_i32(a,uint32(b)+16)
*_i32(a,uint32(E)+16)=e
o=e+2
ak= *_i32(a,uint32(b)+20)
if uint32(ak)<=uint32(o){goto u
}
G=E
H=e
v:ao=2573
*_u16(a,uint32(H+G)+20)=uint16(ao)
ap= *_i32(a,uint32(b)+16)
*_i32(a,uint32(ap)+16)=o
goto e
a:return 0
s:D= *_i32(a,uint32(b)+16)
aj= *_i32(a,uint32(D)+16)
base.MemoryCopy(m,D+aj+20,n,e)
goto t
u:al=Fn13743(m,b+16,o,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
F= *_i32(a,uint32(b)+16)
an= *_i32(a,uint32(F)+16)
G=F
H=an
goto v
f:J=I
goto g
h:q=p+8
goto i
j:r=q
w:g= *_i32(a,uint32(r)+4)
if g!=0{goto x
}
y:T=b+12
if T!=0{goto z
}
w=l0+24
A:U= *_i32(a,uint32(w))
if U==0{goto B
}
x= *_i32(a,uint32(U))
*_i32(a,uint32(w))=x
if x!=0{goto C
}
V=0
D:y=V
E:if y!=0{r=y
goto w
}
goto k
x:au= *_i32(a,uint32(r))
s= *_i32(a,uint32(b)+16)
if s!=0{goto F
}
u=g
G:aw=Fn13743(m,b+16,u,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
L= *_i32(a,uint32(b)+16)
ay= *_i32(a,uint32(L)+16)
j=u
N=L
O=ay
H:if g!=0{goto I
}
J:P= *_i32(a,uint32(b)+16)
*_i32(a,uint32(P)+16)=j
v=j+2
az= *_i32(a,uint32(b)+20)
if uint32(az)<=uint32(v){goto K
}
R=j
S=P
L:aD=2573
*_u16(a,uint32(R+S)+20)=uint16(aD)
aE= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aE)+16)=v
goto y
F:K= *_i32(a,uint32(s)+16)
t=K+g
av= *_i32(a,uint32(b)+20)
if uint32(t)<uint32(av){j=t
N=s
O=K
goto H
}
u=t
goto G
I:base.MemoryCopy(m,N+O+20,au,g)
goto J
K:aA=Fn13743(m,b+16,v,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Q= *_i32(a,uint32(b)+16)
aC= *_i32(a,uint32(Q)+16)
R=aC
S=Q
goto L
z:w=T
goto A
B:y=0
goto E
C:V=x+8
goto D
l:B=2
goto n
p:aM= *(*int32)(unsafe.Add(a,_consts[70]))
if aM!=6{goto c
}
aN= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+28)=2
*_i32(a,uint32(b)+24)=aN
aO=Fn14047(m,b+24,1,10000)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO<=0{goto c
}
aQ=int32(*_i16(a,uint32(b)+30))
if 0<aQ{C=f
goto q
}
c:if f!=0{goto M
}
ac=1
N:Fn10920(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
h=ac
goto r
M:ac=3
goto N
}
func Fn13975(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,U int64
var K,z,c,j,L,V,d,N,O,A,k,o,p,P,e,W int32
var q,X,B,r,Q,C,D,Y,Z,aa,ab,ac,E,l,f,ad int32
var s,ae,F,t,g,af,u,ag,G,v,b,R,H,w,h,ah int32
var x,ai,I,y,J,aj,S,n,i int32
T= *(*int64)(unsafe.Add(a,_consts[71]))
U= *(*int64)(unsafe.Add(a,_consts[72]))
K=base.I32_wrap_i64(T-U)
if uint32(l1)<uint32(K){goto k
}
z=K
l:c= *(*int32)(unsafe.Add(a,_consts[66]))
j=0
m:if uint32(j)<uint32(z){goto n
}
o:return j
k:z=l1
goto l
n:L=0
V=m.G0
d=V-272
m.G0=d
N=2147483647
O=z-j
if uint32(N)<=uint32(O){goto p
}
A=O
q:if A<=0{i=L
goto a
}
k=A
o=L
p=l0+j
r:P= *_i32(a,uint32(c)+28)
if P==0{goto s
}
l=P
t:if k<=l{goto u
}
g=0
v: *(*int32)(unsafe.Add(a,_consts[70]))=0
af= *_i32(a,uint32(c)+8)
u=Fn14034(m,af,g+p,l-g)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
if 0<u{goto w
}
G= *(*int32)(unsafe.Add(a,_consts[70]))
if u|G==0{goto x
}
if G==27{v=g
goto e
}
if G!=0{b=u
goto b
}
v=g
e:if v!=l{g=v
goto v
}
b=l
b:if b<0{n=b
goto c
}
if b==0{i=o
goto a
}
R= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=R-b
H=b+o
if R!=b{i=H
goto a
}
w= *_i32(a,uint32(c)+32)
if w!=0{goto y
}
z:S=k-b
if 0<S{k=S
o=H
p=b+p
goto r
}
i=H
a:m.G0=d+272
if 0<i{j=j+i
goto m
}
goto o
p:A=N
goto q
A: *_i32(a,uint32(c)+16)=0
i=n
goto a
c:goto A
s:e=0
B: *(*int32)(unsafe.Add(a,_consts[70]))=0
W= *_i32(a,uint32(c)+8)
q=Fn14034(m,W,d+264+e,8-e)
a=m.M
X=m.ExcPending
if X!=0{goto d
}
if 0<q{goto C
}
B= *(*int32)(unsafe.Add(a,_consts[70]))
if q|B==0{goto D
}
if B==27{r=e
goto f
}
if B!=0{C=q
goto g
}
r=e
f:Q=8
if r!=Q{e=r
goto B
}
C=Q
g:D=0
if C!=8{n=D
goto c
}
Y=int32(*_u8(a,uint32(d)+264))
if Y==0{n=D
goto c
}
Z=int32(*_u8(a,uint32(d)+265))
if Z!=5{n=D
goto c
}
aa=int32(*_u8(a,uint32(d)+270))
*_i32(a,uint32(c)+32)=aa
ab=int32(*_u8(a,uint32(d)+269))
ac=int32(*_u8(a,uint32(d)+268))
E=ab|ac<<8
*_i32(a,uint32(c)+28)=E
if E==0{i=o
goto a
}
l=E
goto t
d:return 0
C:r=e+q
goto f
D:C=e
goto g
u:f=0
E: *(*int32)(unsafe.Add(a,_consts[70]))=0
ad= *_i32(a,uint32(c)+8)
s=Fn14034(m,ad,f+p,k-f)
a=m.M
ae=m.ExcPending
if ae!=0{goto d
}
if 0<s{goto F
}
F= *(*int32)(unsafe.Add(a,_consts[70]))
if s|F==0{goto G
}
if F==27{t=f
goto h
}
if F!=0{b=s
goto b
}
t=f
h:if t!=k{f=t
goto E
}
b=k
goto b
F:t=f+s
goto h
G:b=f
goto b
w:v=g+u
goto e
x:b=g
goto b
y:h=0
H: *(*int32)(unsafe.Add(a,_consts[70]))=0
ah= *_i32(a,uint32(c)+8)
x=Fn14034(m,ah,h+d,w-h)
a=m.M
ai=m.ExcPending
if ai!=0{goto d
}
if 0<x{goto I
}
I= *(*int32)(unsafe.Add(a,_consts[70]))
if x|I==0{goto J
}
if I==27{y=h
goto i
}
if I!=0{J=x
goto j
}
y=h
i:if y!=w{h=y
goto H
}
J=w
j:aj= *_i32(a,uint32(c)+32)
if J!=aj{n=b
goto c
}
goto z
I:y=h+x
goto i
J:J=h
goto j
}
func Fn14244(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,p,I,q,r,J,f,g,s,h,K,t,u,L,N,v int32
var O,P,Q,w,i,R,b,c,j,k,S,T,U,x,V,W int32
var X,Y,Z,aa,y,ab,ac,ad,ae,af,ag,z,e,A,B,ah int32
var l,n,C,o,ai,D,E,aj,ak,F,al,am,an,ao,ap,G int32
var aq,H,ar,as,at,au,av,aw,ax int32
_,_,_,_,_,_=L,ad,aj,an,at,aw
if l1!=0{goto d
}
d= *_i32(a,uint32(l0)+24)
if d==0{goto d
}
p= *(*int32)(unsafe.Add(a,_consts[73]))
I= *_i32(a,uint32(l0)+12)
q= *(*int32)(unsafe.Add(a,_consts[74]))
r=d+q+1
J= *(*int32)(unsafe.Add(a,_consts[75]))
if uint32(J)<uint32(r){goto f
}
t=q
u=p
g:if d!=0{goto h
}
i:L=28158628
N= *(*int32)(unsafe.Add(a,_consts[74]))
v=N+d
*(*int32)(unsafe.Add(a,_consts[74]))=v
O= *(*int32)(unsafe.Add(a,_consts[73]))
P=0
*_u8(a,uint32(O+v))=uint8(P)
d:Q= *_i32(a,uint32(l0)+4)
if uint32(Q)<=uint32(l1){goto c
}
w=l1
i=l1*20
j:R= *_i32(a,uint32(l0))
b=R+i
c= *_i32(a,uint32(b))
if l2<=c{goto c
}
j=b+8
k= *_i32(a,uint32(j))
if base.B2i32(k==0)&base.B2i32(c==l2-1)!=0{goto c
}
S=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if S==1{goto k
}
V= *(*int32)(unsafe.Add(a,_consts[77]))
if c!=V{goto b
}
W= *_i32(a,uint32(b+4))
X= *(*int32)(unsafe.Add(a,_consts[78]))
if W==X{y=k
goto l
}
b:Y= *_i32(a,uint32(b+4))
Fn14245(m,c,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(j))
y=aa
l:if y!=0{goto e
}
Fn14242(m,9266082)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn14242(m,9843598)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=28158408
ae= *(*int32)(unsafe.Add(a,_consts[77]))
*(*int32)(unsafe.Add(a,_consts[77]))=ae+1
*(*int32)(unsafe.Add(a,_consts[78]))=0
m:H=w+1
ar= *_i32(a,uint32(l0)+4)
if uint32(H)<uint32(ar){w=H
i=i+20
goto j
}
c:return
n:av= *(*int32)(unsafe.Add(a,_consts[79]))
aw=Fn37951(m,9722571,24,1,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:f=1
g=r<<(uint(f)%32)
*(*int32)(unsafe.Add(a,_consts[75]))=g
if uint32(g)<=uint32(f){goto o
}
s=g
p:h=Fn38025(m,p,s)
a=m.M
if h==0{goto n
}
*(*int32)(unsafe.Add(a,_consts[73]))=h
K= *(*int32)(unsafe.Add(a,_consts[74]))
t=K
u=h
goto g
o:s=f
goto p
h:base.MemoryCopy(m,t+u,I,d)
goto i
q:as= *(*int32)(unsafe.Add(a,_consts[79]))
at=Fn37951(m,9722571,24,1,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:af= *_i32(a,uint32(b+12))
ag= *_i32(a,uint32(l0)+12)
z= *(*int32)(unsafe.Add(a,_consts[73]))
e= *_i32(a,uint32(b+16))
A= *(*int32)(unsafe.Add(a,_consts[74]))
B=e+A+1
ah= *(*int32)(unsafe.Add(a,_consts[75]))
if uint32(ah)<uint32(B){goto r
}
D=A
E=z
s:if e!=0{goto t
}
u:aj=28158628
ak= *(*int32)(unsafe.Add(a,_consts[74]))
F=ak+e
*(*int32)(unsafe.Add(a,_consts[74]))=F
al= *(*int32)(unsafe.Add(a,_consts[73]))
am=0
*_u8(a,uint32(al+F))=uint8(am)
an=28158412
ao= *(*int32)(unsafe.Add(a,_consts[78]))
ap= *_i32(a,uint32(j))
G=ao+ap
*(*int32)(unsafe.Add(a,_consts[78]))=G
aq= *(*int32)(unsafe.Add(a,_consts[80]))
*(*uint8)(unsafe.Add(a,_consts[76]))=uint8(base.B2i32(aq<=G))
goto m
k:if k<=0{goto b
}
T= *(*int32)(unsafe.Add(a,_consts[77]))
if c!=T+1{goto b
}
U= *_i32(a,uint32(b+4))
if U!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[77]))=c
x=0
*(*int32)(unsafe.Add(a,_consts[78]))=x
*(*uint8)(unsafe.Add(a,_consts[76]))=uint8(x)
goto e
a:return
r:l=1
n=B<<(uint(l)%32)
*(*int32)(unsafe.Add(a,_consts[75]))=n
if uint32(n)<=uint32(l){goto v
}
C=n
w:o=Fn38025(m,z,C)
a=m.M
if o==0{goto q
}
*(*int32)(unsafe.Add(a,_consts[73]))=o
ai= *(*int32)(unsafe.Add(a,_consts[74]))
D=ai
E=o
goto s
v:C=l
goto w
t:base.MemoryCopy(m,D+E,af+ag,e)
goto u
}
func Fn14789(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{l:=m.M
var S,f,az,T,n,U,D,r,V,a,o,s,W,g,c,h int32
var i,E,F,aA,X,b,G,Y,t,Z,aa,ab,ac,u,H,p int32
var I,ad,J,ae,af,ag,ah,ai,aj,q,K,v,L,w,j,N int32
var ak,d,al,am,an,ao,O,P,ap,aq,ar,as,Q,at,au,R int32
var av,x,y,z,aw,ax,A,B,C,k,aB,ay,e int32
_=az
if 12<uint32(l4){goto k
}
if uint32(l4)<5{goto l
}
S=3
if l3!=0{goto m
}
f=512
n:az=base.B2i32(uint32(f)<=uint32(l1))
T=0
n=l3+1
if n==T{e= -1
goto a
}
U=l0+l1
D=U-2
r=1
V=r<<(uint(l4)%32)
a=T
o=int32(int64(V)|int64(r))
s=l4+r
W=r
g=l4-5
c=4
h=l0
i=V
o:if W&1!=0{goto p
}
if uint32(n)<=uint32(a){b=a
goto d
}
E=l2+a<<1
F=a
q:aA=int32(*(*uint16)(unsafe.Add(l,uint32(E))))
if aA!=0{b=F
goto d
}
X=F+1
if n!=X{E=E+2
F=X
goto q
}
A=o
B=g
C=c
k=h
b:aB=base.I32_div_s(C+7,int32(8))
if A!=1{e= -1
goto a
}
if uint32(f)<=uint32(l1){goto e
}
if uint32(k)<=uint32(U-2){goto e
}
e= -70
a:return e
k:return-44
l:return-1
m:f=int32(uint32(l4*(l3+1)+6)>>(uint(S)%32))+S
goto n
f:e=ay
goto a
c:N=int32(*(*int16)(unsafe.Add(l,uint32(l2+v<<1))))
ak=N>>31
d=o+(ak-(ak^N))
if d<=0{ay= -1
goto f
}
al=1
am=o^ -1+i<<(uint(al)%32)
an=N+al
if i<=an{goto r
}
ao=0
s:O=ao+an
P=s+w-base.B2i32(O<am)
if d<i{goto t
}
at=s
au=i
u:R=int32(int64(L)+int64(O<<(uint(w)%32)))
if P<17{goto v
}
if uint32(f)<=uint32(l1){goto g
}
if uint32(j)<=uint32(D){goto g
}
e= -70
goto a
p:v=a
L=g
w=c
j=h
goto c
d:if b==n{goto w
}
if uint32(b)<uint32(a+24){goto x
}
G=a
Y=g
t=h
y:if uint32(f)<=uint32(l1){goto h
}
if uint32(t)<=uint32(D){goto h
}
e= -70
goto a
w:A=o
B=g
C=c
k=h
goto b
i:if uint32(u+3)<=uint32(b){goto z
}
ai=u
aj=H
q=c
A:K=int32(int64((b-ai)<<(uint(q)%32))+int64(aj))
if q<15{goto B
}
if uint32(f)<=uint32(l1){goto j
}
if uint32(p)<=uint32(D){goto j
}
e= -70
goto a
x:u=a
H=g
p=h
goto i
C:u=ac
H=ab
p=aa
goto i
h:Z=int32(int64(Y)+int64(int32(65535)<<(uint(c)%32)))
*(*uint16)(unsafe.Add(l,uint32(t)))=uint16(Z)
aa=t+2
ab=int32(uint32(Z)>>16)
ac=G+24
if uint32(G+48)<=uint32(b){G=ac
Y=ab
t=aa
goto y
}
goto C
z:I=u
ad=H
J=c
D:ae=3
af=int32(int64(ae<<(uint(J)%32))+int64(ad))
ag=I+ae
ah=J+2
if uint32(I+6)<=uint32(b){I=ag
ad=af
J=ah
goto D
}
ai=ag
aj=af
q=ah
goto A
B:v=b
L=K
w=q+2
j=p
goto c
j: *(*uint16)(unsafe.Add(l,uint32(p)))=uint16(K)
v=b
L=int32(uint32(K)>>16)
w=q-14
j=p+2
goto c
r:ao=am
goto s
t:ap=s
aq=i
E:ar=1
as=ap-ar
Q=aq>>(uint(ar)%32)
if d<Q{ap=as
aq=Q
goto E
}
at=as
au=Q
goto u
v:x=R
y=j
z=P
F:aw=v+1
if uint32(n)<=uint32(aw){A=d
B=x
C=z
k=y
goto b
}
ax=1
if d!=ax{a=aw
o=d
s=at
W=base.B2i32(O!=ax)
g=x
c=z
h=y
i=au
goto o
}
A=d
B=x
C=z
k=y
goto b
g: *(*uint16)(unsafe.Add(l,uint32(j)))=uint16(R)
av=16
x=int32(uint32(R)>>(uint(av)%32))
y=j+2
z=P-av
goto F
e: *(*uint16)(unsafe.Add(l,uint32(k)))=uint16(B)
ay=k+aB-l0
goto f
}
func Fn14914(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Q,C,s,b,aU,R,S,aV,D,aW,T,aX,E,U,V,W int32
var x,X,aY,Y,i,Z,aZ,aa,a0,ab,ac,ad,ae,af,F,ag int32
var y,ah,G,c,ai,d,e,aj,H,ak,a1,a2,al,am,z,an int32
var I,ao,ap,aq,J,a3,t,ar,A,as,at,au,j,av,aw,ax int32
var ay,az,u,k,a4,a5,aA,K,l,a6,a7,aB,f,B,aC,aD int32
var aE,aF,aG,n,aH,aI,aJ,aK,aL,v,o,a8,a9,aM,L,p int32
var ba,bb,aN,N,aO,q,w,bc,bd,aP,r,O,be,bf,aQ,g int32
var h,aR,aS,P,aT int32
Q= *_i32(a,uint32(l0)+188)
C= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l0)+4)
b=l1-s
aU= *_i32(a,uint32(l0)+184)
R=int32(1)<<(uint(aU)%32)
if uint32(R)<uint32(b-C){goto l
}
S=C
m:aV= *_i32(a,uint32(l0)+24)
if aV!=0{goto n
}
D=S
o:aW= *_i32(a,uint32(l0)+192)
T=32-aW
aX= *_i32(a,uint32(l0)+196)
E= *_i32(a,uint32(l0)+12)
U= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(l0)+92)
W= *_i32(a,uint32(l0)+100)
x= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(x){goto d
}
X= -1
aY= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(x){goto p
}
Y=b
q:i=x
r:Z=2
aZ= *_i32(a,uint32(i+s))
aa=V+int32(uint32(aZ*-1640531535)>>(uint(T)%32))<<(uint(Z)%32)
a0= *_i32(a,uint32(aa))
*_i32(a,uint32(W+i&int32(int64(X<<(uint(Q)%32))^int64(X))<<(uint(Z)%32)))=a0
*_i32(a,uint32(aa))=i
if aY!=0{goto d
}
if i!=Y-1{i=i+1
goto r
}
d: *_i32(a,uint32(l0)+28)=b
ab= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(V+int32(uint32(ab*-1640531535)>>(uint(T)%32))<<2))
if uint32(ac)<uint32(D){P=3
goto e
}
ad=int32(1)<<(uint(Q)%32)
ae=b-ad
if uint32(ae)<=uint32(b){goto s
}
af=0
t:F=1
ag=E+U
y=s+E
ah=4
G=3
c=l1+ah
ai=l2-G
d=ac
e=G
aj=F<<(uint(aX)%32)
u:if uint32(E)<=uint32(d){goto v
}
J=d+U
a3= *_i32(a,uint32(J))
if a3!=ab{h=e
goto a
}
t=J+4
ar=c+(ag-t)
if uint32(ar)<uint32(l2){goto w
}
A=l2
x:as=A-3
if uint32(c)<uint32(as){goto y
}
u=t
k=c
z:if uint32(A-1)<=uint32(k){K=u
l=k
goto f
}
a4=int32(*_u16(a,uint32(u)))
a5=int32(*_u16(a,uint32(k)))
if a4!=a5{K=u
l=k
goto f
}
aA=2
K=u+aA
l=k+aA
f:if uint32(l)<uint32(A){goto A
}
aB=l
B:f=aB-c
g:if ag==f+t{goto C
}
aO=f
D:g=aO+4
b:if uint32(g)<=uint32(e){h=e
goto a
}
*_i32(a,uint32(l3))=b+G-d
if l1+g==l2{P=g
goto e
}
h=g
a:if uint32(d)<=uint32(af){goto E
}
aR=aj-1
if aR==0{goto F
}
aS= *_i32(a,uint32(W+d&(ad-F)<<2))
if uint32(D)<=uint32(aS){d=aS
e=h
aj=aR
goto u
}
P=h
e:return P
l:S=b-R
goto m
n:D=C
goto o
p:Y=x
goto q
s:af=ae
goto t
h:if uint32(l2-F)<=uint32(q){r=q
O=w
goto i
}
bc=int32(*_u16(a,uint32(w)))
bd=int32(*_u16(a,uint32(q)))
if bc!=bd{r=q
O=w
goto i
}
aP=2
r=q+aP
O=w+aP
i:if uint32(r)<uint32(l2){goto G
}
aQ=r
H:g=aQ-l1
goto b
I:g=int32(uint32(base.I32_ctz(al^am))>>3)
goto b
v:H=d+s
ak=3
a1= *_i32(a,uint32(H+e-ak))
a2= *_i32(a,uint32(l1+e-ak))
if a1!=a2{h=e
goto a
}
if uint32(ai)<=uint32(l1){goto J
}
al= *_i32(a,uint32(H))
am= *_i32(a,uint32(l1))
if al!=am{goto I
}
z=0
K:an=z+(d+(s+ah))
I=z+c
if uint32(ai)<=uint32(I){q=I
w=an
goto h
}
ao=z+4
ap= *_i32(a,uint32(an))
aq= *_i32(a,uint32(I))
if ap==aq{z=ao
goto K
}
g=int32(uint32(base.I32_ctz(aq^ap))>>3)+ao
goto b
J:q=l1
w=H
goto h
L:f=int32(uint32(base.I32_ctz(at^au))>>3)
goto g
w:A=ar
goto x
y:at= *_i32(a,uint32(t))
au= *_i32(a,uint32(c))
if at!=au{goto L
}
aT=8
j=0
M:av=j+(l1+aT)
if uint32(as)<=uint32(av){goto N
}
aw=j+4
ax= *_i32(a,uint32(j+(J+aT)))
ay= *_i32(a,uint32(av))
if ax==ay{j=aw
goto M
}
f=int32(uint32(base.I32_ctz(ay^ax))>>3)+aw
goto g
N:az=4
u=t+j+az
k=c+j+az
goto z
A:a6=int32(*_u8(a,uint32(K)))
a7=int32(*_u8(a,uint32(l)))
aB=l+base.B2i32(a6==a7)
goto B
C:B=c+f
aC=l2-3
if uint32(aC)<=uint32(B){goto O
}
aD= *_i32(a,uint32(y))
aE= *_i32(a,uint32(B))
if aD!=aE{goto P
}
aF=4
aG=c+f
n=0
Q:aH=aG+aF+n
if uint32(aC)<=uint32(aH){goto R
}
aI=n+4
aJ= *_i32(a,uint32(n+(y+aF)))
aK= *_i32(a,uint32(aH))
if aJ==aK{n=aI
goto Q
}
N=int32(uint32(base.I32_ctz(aJ^aK))>>3)+aI
j:aO=N+f
goto D
P:N=int32(uint32(base.I32_ctz(aD^aE))>>3)
goto j
c:if uint32(p)<uint32(l2){goto S
}
aN=p
T:N=aN-B
goto j
k:if uint32(l2-1)<=uint32(o){L=v
p=o
goto c
}
a8=int32(*_u16(a,uint32(v)))
a9=int32(*_u16(a,uint32(o)))
if a8!=a9{L=v
p=o
goto c
}
aM=2
L=v+aM
p=o+aM
goto c
O:v=y
o=B
goto k
R:aL=4
v=y+n+aL
o=aG+n+aL
goto k
S:ba=int32(*_u8(a,uint32(L)))
bb=int32(*_u8(a,uint32(p)))
aN=p+base.B2i32(ba==bb)
goto T
G:be=int32(*_u8(a,uint32(O)))
bf=int32(*_u8(a,uint32(r)))
aQ=r+base.B2i32(be==bf)
goto H
E:return h
F:return h
}
func Fn15291(m*base.Module,l0 int32,l1 int32){c:=m.M
var W,d,X,A,Y,Z,B,aa,ab,e,ac,C,a,D,o,E int32
var F,p,j,ad,q,ae,af,ag,f,ah,ai,G,r,H,b,h int32
var aj,ak,al,I,am,k,l,J,n,s,t,u,an,ao,K,ap int32
var L,N,O,v,P,aq,ar,as,Q,at,i,au,R,S,T,w int32
var av,U,aw,x,y,z,ax,ay,g,V,az,aA int32
W=m.G0
d=W-48
m.G0=d
X= *(*int32)(unsafe.Add(c,uint32(l0)+36))
A= *(*int32)(unsafe.Add(c,uint32(X)+52))
if A&1!=0{goto f
}
Y=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+362)))
if Y&32!=0{goto f
}
Z= *(*int32)(unsafe.Add(c,uint32(l0)+32))
if Z!=0{goto p
}
B=1
q:aa= *(*int32)(unsafe.Add(c,uint32(l0)+512))
ab= *(*int32)(unsafe.Add(c,uint32(l0)+516))
e=Fn15122(m,l1,B,aa,ab,d+44)
c=m.M
ac=m.ExcPending
if ac!=0{goto c
}
if e!=0{goto r
}
af= *(*int32)(unsafe.Add(c,uint32(l0)+36))
ag= *(*int32)(unsafe.Add(c,uint32(d)+44))
f=Fn15287(m,af,ag)
c=m.M
ah=m.ExcPending
if ah!=0{goto c
}
switch f-1524{case 0:goto s
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto g
case 19:r=2
goto h
default:}
if f==0{goto t
}
if f!=1500{goto g
}
s:ai= *(*int32)(unsafe.Add(c,uint32(l0)+104))
if ai!=0{goto u
}
G=1
v:r=G
h:switch f-1{case 0:goto w
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto x
case 3:goto y
case 4:goto z
case 5:H=8883099
goto A
case 6:goto B
case 7:goto C
case 8:goto D
case 17:goto E
case 18:goto F
case 19:goto G
case 20:goto H
case 22:goto I
case 23:goto J
case 24:goto K
case 31:goto L
case 32:goto M
case 33:goto N
case 35,36:goto O
case 37:goto P
case 38:goto Q
case 42:goto R
case 43:goto S
case 45:goto T
case 47:goto U
case 48:goto V
case 49:goto W
case 50:goto X
case 51:goto Y
case 53:goto Z
case 54:goto aa
case 55:goto ab
case 56:goto ac
case 58:goto ad
case 59:goto ae
case 60:goto af
case 61:goto ag
case 63:goto ah
case 66:goto ai
case 68:goto aj
case 69:goto ak
case 70:goto al
case 72:goto am
case 73:goto an
case 74:goto ao
case 77:goto ap
case 78:goto aq
case 79:goto ar
case 80:goto as
case 81:goto at
case 82:goto au
case 83:goto av
case 84:goto aw
case 85:goto ax
case 87:goto ay
case 88:goto az
case 91:goto aA
case 94:goto aB
case 95:goto aC
case 109:goto aD
case 113:goto aE
case 114:goto i
case 115:goto aF
case 116:goto aG
case 117:goto aH
default:}
switch f-1500{case 0:goto aI
case 1:goto aJ
case 2:goto aK
case 3:goto aL
case 4:goto aM
case 5:goto aN
case 6:goto aO
case 7:goto aP
case 8:goto aQ
case 9:goto aR
case 10:goto aS
case 11:goto aT
case 12:goto aU
case 13:goto aV
case 14:goto aW
case 15:goto i
case 16:goto aX
case 17:goto aY
case 18:goto aZ
case 19:goto a0
case 20:goto a1
case 21:goto a2
case 22:goto a3
case 23:goto a4
case 24:goto a5
case 25:goto a6
case 26:goto a7
case 27:goto a8
case 28:goto a9
case 29:goto ba
case 30:goto bb
case 31:goto bc
case 32:goto bd
case 33:goto be
case 34:goto bf
case 35:goto bg
case 36:goto bh
case 37:goto bi
case 38:goto bj
case 39:goto bk
case 40:goto bl
case 41:goto bm
case 42:goto bn
case 43:goto bo
case 44:goto bp
case 45:goto bq
case 46:goto br
case 47:goto bs
case 48:goto bt
case 49:goto bu
case 50:goto bv
case 51:goto bw
case 52:goto bx
case 53:goto by
case 54:goto bz
case 55:goto bA
case 56:goto bB
case 57:goto bC
default:}
x:H=8965022
A:b=H
a:h=0
*(*int32)(unsafe.Add(c,uint32(d)+4))=h
*(*int32)(unsafe.Add(c,uint32(d)))=b
Fn15275(m,l0,8,f,r,h,h,h,h,9742251,d)
c=m.M
aj=m.ExcPending
if aj!=0{goto c
}
j:ak= *(*int32)(unsafe.Add(c,_consts[7]))
m.T0[ak].(func(*base.Module,int32))(m,l1)
c=m.M
al=m.ExcPending
if al!=0{goto c
}
bD:m.G0=d+48
return
d:V= *(*int32)(unsafe.Add(c,uint32(l0)+24))
if V!=0{goto bE
}
k: *(*int32)(unsafe.Add(c,uint32(l0)+24))=g
goto bD
f:switch A&14-2{case 0:k=24055968
l=9370927
goto e
default:g=l1
goto d
case 2:goto bF
case 4:goto bG
}
t:I= *(*int32)(unsafe.Add(c,uint32(l0)+36))
am= *(*int32)(unsafe.Add(c,uint32(I)+52))
*(*int32)(unsafe.Add(c,uint32(I)+52))=am|16
g=l1
goto d
p:B=5
goto q
c:return
r:switch e-1{case 0:goto bH
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto bI
case 3:goto bJ
case 4:goto bK
case 5:C=8883099
goto bL
case 6:goto bM
case 7:goto bN
case 8:goto bO
case 17:goto bP
case 18:goto bQ
case 19:goto bR
case 20:goto bS
case 22:goto bT
case 23:goto bU
case 24:goto bV
case 31:goto bW
case 32:goto bX
case 33:goto bY
case 35,36:goto bZ
case 37:goto b0
case 38:goto b1
case 42:goto b2
case 43:goto b3
case 45:goto b4
case 47:goto b5
case 48:goto b6
case 49:goto b7
case 50:goto b8
case 51:goto b9
case 53:goto ca
case 54:goto cb
case 55:goto cc
case 56:goto cd
case 58:goto ce
case 59:goto cf
case 60:goto cg
case 61:goto ch
case 63:goto ci
case 66:goto cj
case 68:goto ck
case 69:goto cl
case 70:goto cm
case 72:goto cn
case 73:goto co
case 74:goto cp
case 77:goto cq
case 78:goto cr
case 79:goto cs
case 80:goto ct
case 81:goto cu
case 82:goto cv
case 83:goto cw
case 84:goto cx
case 85:goto cy
case 87:goto cz
case 88:goto cA
case 91:goto cB
case 94:goto cC
case 95:goto cD
case 109:goto cE
case 113:goto cF
case 114:goto l
case 115:goto cG
case 116:goto cH
case 117:goto cI
default:}
switch e-1500{case 0:goto cJ
case 1:goto cK
case 2:goto cL
case 3:goto cM
case 4:goto cN
case 5:goto cO
case 6:goto cP
case 7:goto cQ
case 8:goto cR
case 9:goto cS
case 10:goto cT
case 11:goto cU
case 12:goto cV
case 13:goto cW
case 14:goto cX
case 15:goto l
case 16:goto cY
case 17:goto cZ
case 18:goto c0
case 19:goto c1
case 20:goto c2
case 21:goto c3
case 22:goto c4
case 23:goto c5
case 24:goto c6
case 25:goto c7
case 26:goto c8
case 27:goto c9
case 28:goto da
case 29:goto db
case 30:goto dc
case 31:goto dd
case 32:goto de
case 33:goto df
case 34:goto dg
case 35:goto dh
case 36:goto di
case 37:goto dj
case 38:goto dk
case 39:goto dl
case 40:goto dm
case 41:goto dn
case 42:goto do
case 43:goto dp
case 44:goto dq
case 45:goto dr
case 46:goto ds
case 47:goto dt
case 48:goto du
case 49:goto dv
case 50:goto dw
case 51:goto dx
case 52:goto dy
case 53:goto dz
case 54:goto dA
case 55:goto dB
case 56:goto dC
case 57:goto dD
default:}
bI:C=8965022
bL:a=C
b:D= *(*int32)(unsafe.Add(c,uint32(l0)+32))
if D!=0{goto dE
}
o=1
dF:E=3
if D!=0{goto dG
}
F=E
dH:if e!=32{goto dI
}
p=F
dJ:if l1==0{goto dK
}
*(*int32)(unsafe.Add(c,uint32(d)+36))=l1
*(*int32)(unsafe.Add(c,uint32(d)+32))=a
q=0
Fn15275(m,l0,o,e,p,l1,q,q,q,9740193,d+32)
c=m.M
ae=m.ExcPending
if ae!=0{goto c
}
goto j
dD:a=8787806
goto b
dC:a=8409473
goto b
dB:a=8901728
goto b
dA:a=8901802
goto b
dz:a=8806164
goto b
dy:a=9045684
goto b
dx:a=9039155
goto b
dw:a=8512433
goto b
dv:a=8647886
goto b
du:a=8794115
goto b
dt:a=8452425
goto b
ds:a=8647964
goto b
dr:a=8647644
goto b
dq:a=8645848
goto b
dp:a=8396465
goto b
do:a=8807967
goto b
dn:a=8453898
goto b
dm:a=8546509
goto b
dl:a=8808976
goto b
dk:a=8778283
goto b
dj:a=8959337
goto b
di:a=8925436
goto b
dh:a=9027454
goto b
dg:a=8545182
goto b
df:a=8730351
goto b
de:a=9032687
goto b
dd:a=8394202
goto b
dc:a=8400999
goto b
db:a=9035292
goto b
da:a=8992767
goto b
c9:a=8994910
goto b
c8:a=8954023
goto b
c7:a=8645244
goto b
c6:a=8400506
goto b
c5:a=8992791
goto b
c4:a=8778210
goto b
c3:a=8842196
goto b
c2:a=8825046
goto b
c1:a=8572677
goto b
c0:a=8592207
goto b
cZ:a=8401125
goto b
cY:a=8644837
goto b
cX:a=8796114
goto b
cW:a=8544986
goto b
cV:a=8959873
goto b
cU:a=8545393
goto b
cT:a=8533453
goto b
cS:a=8646801
goto b
cR:a=9074315
goto b
cQ:a=8586881
goto b
cP:a=9065352
goto b
cO:a=8398486
goto b
cN:a=8965354
goto b
cM:a=8638062
goto b
cL:a=8953029
goto b
cK:a=9067831
goto b
cJ:a=8649245
goto b
bO:a=8661031
goto b
bW:a=8857146
goto b
cH:a=8396496
goto b
cG:a=8597662
goto b
l:a=8487519
goto b
cF:a=9074777
goto b
ct:a=8856671
goto b
cE:a=8842295
goto b
cD:a=8741849
goto b
cy:a=8807405
goto b
cx:a=9076110
goto b
bK:a=8488001
goto b
bJ:a=8394469
goto b
cq:a=9572346
goto b
cr:a=8938641
goto b
bX:a=9599145
goto b
bY:a=9581444
goto b
cp:a=9576886
goto b
co:a=9002826
goto b
cg:a=9039574
goto b
bT:a=9577189
goto b
cu:a=8926623
goto b
cd:a=9038780
goto b
cc:a=9051539
goto b
ce:a=9048598
goto b
cC:a=9038396
goto b
cf:a=8507841
goto b
cI:a=8507981
goto b
cv:a=9038705
goto b
cn:a=9576873
goto b
bS:a=8507920
goto b
cb:a=9038859
goto b
ca:a=9038897
goto b
ck:a=9038742
goto b
b9:a=9038819
goto b
b8:a=8730860
goto b
cj:a=8730820
goto b
b7:a=8730778
goto b
cB:a=9023870
goto b
cw:a=9051353
goto b
b6:a=8731552
goto b
b5:a=8913724
goto b
ci:a=8939402
goto b
b4:a=8937370
goto b
cs:a=9525911
goto b
cm:a=8845089
goto b
cl:a=8845402
goto b
ch:a=8482982
goto b
b3:a=9038962
goto b
b2:a=9038932
goto b
b0:a=8580054
goto b
b1:a=9039038
goto b
cz:a=8507878
goto b
bZ:a=9039009
goto b
cA:a=8690002
goto b
bV:a=9577214
goto b
bU:a=8938179
goto b
bR:a=8836639
goto b
bQ:a=8836601
goto b
bP:a=8487946
goto b
bH:a=8647430
goto b
bN:a=8884539
goto b
bM:a=8883134
goto b
dE:o=5
goto dF
dG:F=2
goto dH
dI:p=E
goto dJ
dK: *(*int32)(unsafe.Add(c,uint32(d)+16))=a
j=0
Fn15275(m,l0,o,e,p,j,j,j,j,9742251,d+16)
c=m.M
ad=m.ExcPending
if ad!=0{goto c
}
goto j
g:r=3
goto h
u:G=2
goto v
bC:b=8787806
goto a
bB:b=8409473
goto a
bA:b=8901728
goto a
bz:b=8901802
goto a
by:b=8806164
goto a
bx:b=9045684
goto a
bw:b=9039155
goto a
bv:b=8512433
goto a
bu:b=8647886
goto a
bt:b=8794115
goto a
bs:b=8452425
goto a
br:b=8647964
goto a
bq:b=8647644
goto a
bp:b=8645848
goto a
bo:b=8396465
goto a
bn:b=8807967
goto a
bm:b=8453898
goto a
bl:b=8546509
goto a
bk:b=8808976
goto a
bj:b=8778283
goto a
bi:b=8959337
goto a
bh:b=8925436
goto a
bg:b=9027454
goto a
bf:b=8545182
goto a
be:b=8730351
goto a
bd:b=9032687
goto a
bc:b=8394202
goto a
bb:b=8400999
goto a
ba:b=9035292
goto a
a9:b=8992767
goto a
a8:b=8994910
goto a
a7:b=8954023
goto a
a6:b=8645244
goto a
a5:b=8400506
goto a
a4:b=8992791
goto a
a3:b=8778210
goto a
a2:b=8842196
goto a
a1:b=8825046
goto a
a0:b=8572677
goto a
aZ:b=8592207
goto a
aY:b=8401125
goto a
aX:b=8644837
goto a
aW:b=8796114
goto a
aV:b=8544986
goto a
aU:b=8959873
goto a
aT:b=8545393
goto a
aS:b=8533453
goto a
aR:b=8646801
goto a
aQ:b=9074315
goto a
aP:b=8586881
goto a
aO:b=9065352
goto a
aN:b=8398486
goto a
aM:b=8965354
goto a
aL:b=8638062
goto a
aK:b=8953029
goto a
aJ:b=9067831
goto a
aI:b=8649245
goto a
D:b=8661031
goto a
L:b=8857146
goto a
aG:b=8396496
goto a
aF:b=8597662
goto a
i:b=8487519
goto a
aE:b=9074777
goto a
as:b=8856671
goto a
aD:b=8842295
goto a
aC:b=8741849
goto a
ax:b=8807405
goto a
aw:b=9076110
goto a
z:b=8488001
goto a
y:b=8394469
goto a
ap:b=9572346
goto a
aq:b=8938641
goto a
M:b=9599145
goto a
N:b=9581444
goto a
ao:b=9576886
goto a
an:b=9002826
goto a
af:b=9039574
goto a
I:b=9577189
goto a
at:b=8926623
goto a
ac:b=9038780
goto a
ab:b=9051539
goto a
ad:b=9048598
goto a
aB:b=9038396
goto a
ae:b=8507841
goto a
aH:b=8507981
goto a
au:b=9038705
goto a
am:b=9576873
goto a
H:b=8507920
goto a
aa:b=9038859
goto a
Z:b=9038897
goto a
aj:b=9038742
goto a
Y:b=9038819
goto a
X:b=8730860
goto a
ai:b=8730820
goto a
W:b=8730778
goto a
aA:b=9023870
goto a
av:b=9051353
goto a
V:b=8731552
goto a
U:b=8913724
goto a
ah:b=8939402
goto a
T:b=8937370
goto a
ar:b=9525911
goto a
al:b=8845089
goto a
ak:b=8845402
goto a
ag:b=8482982
goto a
S:b=9038962
goto a
R:b=9038932
goto a
P:b=8580054
goto a
Q:b=9039038
goto a
ay:b=8507878
goto a
O:b=9039009
goto a
az:b=8690002
goto a
K:b=9577214
goto a
J:b=8938179
goto a
G:b=8836639
goto a
F:b=8836601
goto a
E:b=8487946
goto a
w:b=8647430
goto a
C:b=8884539
goto a
B:b=8883134
goto a
e:J= *(*int32)(unsafe.Add(c,uint32(k)))
if J!=0{goto dL
}
dM:Fn15189(m,l0,113,9827437,l1,l)
c=m.M
aq=m.ExcPending
if aq!=0{goto c
}
ar= *(*int32)(unsafe.Add(c,_consts[7]))
m.T0[ar].(func(*base.Module,int32))(m,l1)
c=m.M
as=m.ExcPending
if as!=0{goto c
}
Q=Fn15578(m,l)
c=m.M
at=m.ExcPending
if at!=0{goto c
}
if Q!=0{g=Q
goto d
}
if l0==0{goto dN
}
*(*int32)(unsafe.Add(c,uint32(l0)+172))= -1
R=2
*(*int32)(unsafe.Add(c,uint32(l0)+84))=R
*(*int32)(unsafe.Add(c,uint32(l0)+212))=R
S=0
*(*int32)(unsafe.Add(c,uint32(l0)+12))=S
T= *(*int32)(unsafe.Add(c,uint32(l0)+496))
if T!=0{goto dO
}
w= *(*int32)(unsafe.Add(c,uint32(l0)))
av= *(*int32)(unsafe.Add(c,uint32(w)+108))
if av!= -554844497{goto m
}
U= *(*int32)(unsafe.Add(c,uint32(w)+124))
if U==0{goto m
}
x=U
y=0
z=4
n:ax= *(*int32)(unsafe.Add(c,uint32(l0+z)))
Fn15147(m,x,y,ax,1,l0+384)
c=m.M
ay=m.ExcPending
if ay!=0{goto c
}
g=S
goto d
bG:k=24056000
l=9309576
goto e
bF:k=24055984
l=9304297
goto e
dL:n=J
s=k+4
dP:if l1!=n{goto dQ
}
dR:O=0
dS:v=O
o:if v==0{g=l1
goto d
}
P= *(*int32)(unsafe.Add(c,uint32(s)))
if P!=0{n=P
s=s+4
goto dP
}
goto dM
dQ:if l1==0{goto dT
}
if n==0{goto dU
}
t=l1
u=n
dV:an=int32(*(*uint8)(unsafe.Add(c,uint32(t))))
ao=int32(*(*uint8)(unsafe.Add(c,uint32(an)+uint32(_consts[81]))))
K=int32(*(*uint8)(unsafe.Add(c,uint32(u))))
ap=int32(*(*uint8)(unsafe.Add(c,uint32(K)+uint32(_consts[81]))))
L=ao-ap
if L!=0{O=L
goto dS
}
N=1
if K!=0{t=t+N
u=u+N
goto dV
}
goto dR
dT:v= -1
goto o
dU:v=1
goto o
dN:i=0
Fn15147(m,i,i,i,1,i)
c=m.M
au=m.ExcPending
if au!=0{goto c
}
g=i
goto d
dO:x=T
y=0
z=500
goto n
m:aw= *(*int32)(unsafe.Add(c,uint32(w)+88))
x=0
y=aw
z=4
goto n
bE:az= *(*int32)(unsafe.Add(c,_consts[7]))
m.T0[az].(func(*base.Module,int32))(m,V)
c=m.M
aA=m.ExcPending
if aA!=0{goto c
}
goto k
goto k
}
func Fn15435(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,ar,as,at,au,av,b,e,f,h,l,A,n,B,aw,O int32
var P,Q,R,S,C,ax,T,D,ay,U,az,E,V,W,aA,X int32
var Y,Z,F,G,H,aB,aa,c,d,g,i,o,I,p,J,aC int32
var ab,ac,ad,ae,af,K,aD,ag,L,aE,ah,aF,N,ai,aj,aG int32
var q,r,s,t,u,v,ak,al,am,w,an,aH,ao,j,ap,k int32
var aq,aI,x,y,aJ,aK,aL int32
z=0
ar=m.G0
as=m.G4
if ar-as<65536{goto o
}
at=m.G0
m.G0=at-32
if l1==0{goto b
}
au= *_i32(a,uint32(l1)+4)
if au!=1{goto b
}
av= *_i32(a,uint32(l1)+32)
if av!=l0{goto b
}
b=l1
e=z
f=z
h=z
p:l= *_i32(a,uint32(b)+36)
if l==0{goto e
}
A=0
if f<=A{Q=A
R=l
goto f
}
n=h
B=A
q:aw= *_i32(a,uint32(n))
if l==aw{goto r
}
P=B+1
if f!=P{n=n+8
B=P
goto q
}
S=l
s:C=Fn15406(m,l1,S)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if C==0{goto c
}
if f<e{goto t
}
if e<=0{goto u
}
if 268435455<uint32(e){goto c
}
T=1
D=int32(uint32(e+T)>>(uint(T)%32))+e
v:ay= *(*int32)(unsafe.Add(a,_consts[82]))
U=m.T0[ay].(func(*base.Module,int32,int32)int32)(m,h,D<<3)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if U==0{goto c
}
E=U
V=D
w:W=E+f<<3
*_i32(a,uint32(W)+4)=C
aA= *_i32(a,uint32(b)+36)
*_i32(a,uint32(W))=aA
X=E
Y=V
Z=f+1
x: *_i32(a,uint32(b)+36)=C
F=X
G=Y
H=Z
y:aB= *_i32(a,uint32(b)+4)
if aB!=1{goto g
}
aa= *_i32(a,uint32(b)+44)
if aa==0{goto g
}
c=G
d=H
g=F
i=aa
z:o= *_i32(a,uint32(i)+36)
if o==0{t=c
u=d
v=g
goto h
}
I=0
if d<=I{ad=I
ae=o
goto i
}
p=g
J=I
A:aC= *_i32(a,uint32(p))
if o==aC{goto B
}
ac=J+1
if d!=ac{p=p+8
J=ac
goto A
}
af=o
C:K=Fn15406(m,l1,af)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if K==0{q=c
r=d
s=g
goto d
}
if d<c{goto D
}
if c<=0{goto E
}
if 268435455<uint32(c){q=c
r=d
s=g
goto d
}
ag=1
L=int32(uint32(c+ag)>>(uint(ag)%32))+c
F:aE= *(*int32)(unsafe.Add(a,_consts[82]))
ah=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,g,L<<3)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if ah!=0{N=ah
ai=L
goto j
}
q=c
r=d
s=g
d: *_i32(a,uint32(i)+36)=K
t=q
u=r
v=s
h:ak= *_i32(a,uint32(i)+24)
if ak!=0{c=t
d=u
g=v
i=ak
goto z
}
al=t
am=u
w=v
G:an= *_i32(a,uint32(b)+12)
if an!=0{goto H
}
I:if l1==b{goto k
}
ao= *_i32(a,uint32(b)+24)
if ao!=0{y=ao
goto l
}
j=b
J:if l1==j{goto K
}
ap= *_i32(a,uint32(j)+20)
if ap!=0{goto L
}
k=j
M:if l1!=k{goto N
}
m:aI= *_i32(a,uint32(k)+20)
if aI!=0{j=k
goto J
}
x=0
n:if x==l1{goto k
}
y=x
l:if y!=0{b=y
e=al
f=am
h=w
goto p
}
k:if w==0{goto b
}
aJ= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aJ].(func(*base.Module,int32))(m,w)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b:aL=m.G0
m.G0=aL+32
return
o:base.Wasm_trap_unreachable()
for{}
e:F=h
G=e
H=f
goto y
f:if Q!=f{goto e
}
S=R
goto s
r:O= *_i32(a,uint32(n+4))
*_i32(a,uint32(b)+36)=O
Q=B
R=O
goto f
c:X=h
Y=e
Z=f
goto x
a:return
t:E=h
V=e
goto w
u:D=10
goto v
g:al=G
am=H
w=F
goto G
i:if ad!=d{t=c
u=d
v=g
goto h
}
af=ae
goto C
B:ab= *_i32(a,uint32(p+4))
*_i32(a,uint32(i)+36)=ab
ad=J
ae=ab
goto i
j:aj=N+d<<3
*_i32(a,uint32(aj)+4)=K
aG= *_i32(a,uint32(i)+36)
*_i32(a,uint32(aj))=aG
q=ai
r=d+1
s=N
goto d
D:N=g
ai=c
goto j
E:L=10
goto F
H:aH= *_i32(a,uint32(b)+4)
if aH!=5{y=an
goto l
}
goto I
K:x=j
goto n
L:k=ap
goto M
N:aq= *_i32(a,uint32(k)+24)
if aq!=0{x=aq
goto n
}
goto m
goto m
}
func Fn15962(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,n,o,p,q,r,s,b,t,g,f,h,u,v,w int32
var x,y,z,A,B,C,D,E,F,G,H,I,J,K,L,N int32
var O,P,i,Q,j,R,k,l,S,T,U,e int32
_=T
d=0
if l0==d{e=d
goto a
}
if l1==0{e=d
goto a
}
if l2==0{e=d
goto a
}
c= *_i32(a,uint32(l1))
if c==0{goto b
}
n= *_i32(a,uint32(c)+108)
if n!= -554844497{e=d
goto a
}
o= *_i32(a,uint32(c)+116)
if o!=0{goto b
}
p= *_i32(a,uint32(c)+120)
if p!=0{goto b
}
q= *_i32(a,uint32(c)+56)
if q!=0{e=d
goto a
}
r= *_i32(a,uint32(c)+60)
if r!=0{e=d
goto a
}
b:s= *(*int32)(unsafe.Add(a,_consts[5]))
b=m.T0[s].(func(*base.Module,int32)int32)(m,152)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if b==0{e=d
goto a
}
g=0
base.MemoryFill(m,b+12,g,int32(136))
*_i32(a,uint32(b)+148)=l0
*_i32(a,uint32(b)+128)= -554844497
*_i32(a,uint32(b))= -599541215
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=l1
f=b+20
if c==g{goto e
}
u= *_i32(a,uint32(c))
if u!=0{goto f
}
g:v= *_i32(a,uint32(c)+4)
if v!=0{goto h
}
i:w= *_i32(a,uint32(c)+8)
if w!=0{goto j
}
k:x= *_i32(a,uint32(c)+12)
if x!=0{goto l
}
m:y= *_i32(a,uint32(c)+16)
if y!=0{goto n
}
o:z= *_i32(a,uint32(c)+20)
if z!=0{goto p
}
q:A= *_i32(a,uint32(c)+24)
if A!=0{goto r
}
s:B= *_i32(a,uint32(c)+28)
if B!=0{goto t
}
u:C= *_i32(a,uint32(c)+32)
if C!=0{goto v
}
w:D= *_i32(a,uint32(c)+36)
if D!=0{goto x
}
y:E= *_i32(a,uint32(c)+40)
if E!=0{goto z
}
A:F= *_i32(a,uint32(c)+44)
if F!=0{goto B
}
C:G= *_i32(a,uint32(c)+48)
if G!=0{goto D
}
E:H= *_i32(a,uint32(c)+52)
if H!=0{goto F
}
G:I= *_i32(a,uint32(c)+76)
if I!=0{goto H
}
I:J= *_i32(a,uint32(c)+80)
if J!=0{goto J
}
K:K= *_i32(a,uint32(c)+84)
if K!=0{goto L
}
M:L= *_i32(a,uint32(c)+88)
if L!=0{goto N
}
O:N= *_i32(a,uint32(c)+92)
if N!=0{goto P
}
Q:O= *_i32(a,uint32(c)+96)
if O!=0{goto R
}
S:P= *_i32(a,uint32(c)+104)
if P!=0{goto T
}
U: *_i32(a,uint32(b)+88)=10450
i= *_i32(a,uint32(c)+72)
if i!=0{goto V
}
d:j=10450
W: *_i32(a,uint32(b)+120)=10452
*_i32(a,uint32(b)+92)=j
*_i32(a,uint32(b)+140)=10453
*_i32(a,uint32(b)+136)=10454
*_i32(a,uint32(b)+84)=10455
*_i32(a,uint32(b)+12)=l2
R= *_i32(a,uint32(l2))
k=R
l=b
X: *_i32(a,uint32(b)+16)=k
*_i32(a,uint32(l2))=l
*_i32(a,uint32(l1))=f
S= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=S|1
*_i32(a,uint32(l0)+36)=f
T=Fn15955(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
e=b
a:return e
c:return 0
e: *_i32(a,uint32(b)+140)=10424
*_i32(a,uint32(b)+136)=10425
h=10426
*_i32(a,uint32(b)+92)=h
*_i32(a,uint32(b)+120)=10427
*_i32(a,uint32(b)+88)=h
*_i32(a,uint32(b)+84)=10428
k=l0
l=l0
goto X
f: *_i32(a,uint32(f))=10429
goto g
h: *_i32(a,uint32(b)+24)=10430
goto i
j: *_i32(a,uint32(b)+28)=10431
goto k
l: *_i32(a,uint32(b)+32)=10432
goto m
n: *_i32(a,uint32(b)+36)=10433
goto o
p: *_i32(a,uint32(b)+40)=10434
goto q
r: *_i32(a,uint32(b)+44)=10435
goto s
t: *_i32(a,uint32(b)+48)=10436
goto u
v: *_i32(a,uint32(b)+52)=10437
goto w
x: *_i32(a,uint32(b)+56)=10438
goto y
z: *_i32(a,uint32(b)+60)=10439
goto A
B: *_i32(a,uint32(b)+64)=10440
goto C
D: *_i32(a,uint32(b)+68)=10441
goto E
F: *_i32(a,uint32(b)+72)=10442
goto G
H: *_i32(a,uint32(b)+96)=10443
goto I
J: *_i32(a,uint32(b)+100)=10444
goto K
L: *_i32(a,uint32(b)+104)=10445
goto M
N: *_i32(a,uint32(b)+108)=10446
goto O
P: *_i32(a,uint32(b)+112)=10447
goto Q
R: *_i32(a,uint32(b)+116)=10448
goto S
T: *_i32(a,uint32(b)+124)=10449
goto U
V:Q= *_i32(a,uint32(c)+68)
if i!=Q{j=10451
goto W
}
goto d
goto d
}
func Fn16224(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,ag,ah,ai,d,aj,t,ak,A,al,B,am,an,h,C,D int32
var E,F,G,u,ao,H,I,v,J,ap,w,n,K,aq,ar,as int32
var e,L,N,O,at,P,Q,au,x,av,o,i,R,y,S,T int32
var U,aw,c,V,j,W,ax,X,f,Y,Z,aa,ab,ac,ad,p int32
var ay,q,az,aA,aB,ae,k,l,aC,aD,af,aE,b,aF,aG,aH int32
var r,aI,aJ,aK,s,aL,aM,aN,aO,aP int32
var g int64
z=0
ag=m.G0
ah=m.G4
if ag-ah<65536{goto j
}
ai=m.G0
d=ai-32
m.G0=d
if l0==0{goto d
}
if l1!=2{goto k
}
t= *_i32(a,uint32(l0)+20)
if t<=1{goto l
}
A= *_i32(a,uint32(l0)+16)
if A!=0{goto m
}
n:B=t-1
*_i32(a,uint32(l0)+20)=B
am= *_i32(a,uint32(l0)+28)
F=t
G=B
u=am
o:ao= *_i32(a,uint32(u+F<<2-8))
H=ao
I=u
v=G
p: *_i32(a,uint32(l0)+16)=H
J=I+v<<2
ap= *_i32(a,uint32(J))
*_i32(a,uint32(J))=0
w=v
n=ap
q:K= *_i32(a,uint32(l0)+16)
if K==0{e=w
goto h
}
aq= *_i32(a,uint32(K))
if aq==4{e=w
goto h
}
Fn16215(m,l0,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l0)+20)
e=as
h:if e<=0{goto r
}
L=1
N=e-L
*_i32(a,uint32(l0)+20)=N
O= *_i32(a,uint32(l0)+28)
if e!=L{goto s
}
P=0
t: *_i32(a,uint32(l0)+16)=P
Q=O+N<<2
au= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=0
x=au
u:av= *_i32(a,uint32(l0)+8)
if av!=0{goto e
}
o= *_i32(a,uint32(x)+24)
i= *_i32(a,uint32(n)+24)
R=0
if o==R{goto b
}
if i==0{goto b
}
y=Fn37997(m,i)
a=m.M
if y<=0{goto v
}
S=int32(*_u8(a,uint32(o)))
if S==0{goto b
}
T=0
if T<y{goto w
}
U=T
x:aw=int32(*_u8(a,uint32(i)))
c=o
V=S
y:if V&255!=aw{goto i
}
if c==i{goto z
}
j=0
A:W=int32(*_u8(a,uint32(c+j)))
ax=int32(*_u8(a,uint32(i+j)))
if W!=ax{goto i
}
if j==U-1{goto B
}
if W!=0{j=j+1
goto A
}
f=c
c:if f!=0{goto C
}
ad=9844351
D:p=Fn15578(m,ad)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if p==0{goto E
}
ae= *_i32(a,uint32(l0)+12)
if ae==0{goto f
}
k= *_i32(a,uint32(ae)+200)
if k==0{goto f
}
l= *_i32(a,uint32(k)+4)
if l==0{goto f
}
*_i32(a,uint32(l))=4
aC= *_i32(a,uint32(l)+24)
*_i32(a,uint32(k)+4)=aC
*_i32(a,uint32(l)+24)=p
aD= *_i32(a,uint32(k)+16)
*_i32(a,uint32(k)+16)=aD-1
s=l
g:Fn16145(m,l0,s)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
e:aM= *_i32(a,uint32(l0)+12)
Fn16146(m,aM,x)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l0)+12)
Fn16146(m,aO,n)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
d:m.G0=d+32
return
j:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(d)+16)=8536904
Fn16140(m,l0,12,9742251,d+16)
a=m.M
aj=m.ExcPending
if aj==0{goto d
}
a:return
l: *_i32(a,uint32(d))=8648501
Fn16140(m,l0,23,9742251,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto d
F:Fn16215(m,l0,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
h= *_i32(a,uint32(l0)+20)
if h<=0{goto G
}
C=1
D=h-C
*_i32(a,uint32(l0)+20)=D
E= *_i32(a,uint32(l0)+28)
if h==C{H=z
I=E
v=0
goto p
}
F=h
G=D
u=E
goto o
m:al= *_i32(a,uint32(A))
if al!=4{goto F
}
goto n
G:w=h
n=z
goto q
r:x=0
goto u
s:at= *_i32(a,uint32(O+e<<2-8))
P=at
goto t
b:f=R
goto c
v:f=o
goto c
w:U=y
goto x
i:X=int32(*_u8(a,uint32(c)+1))
if X!=0{c=c+1
V=X
goto y
}
goto b
z:f=c
goto c
B:f=c
goto c
C:Y= *_i32(a,uint32(n)+24)
if Y==0{goto H
}
Z=Fn37997(m,Y)
a=m.M
aa=0
if aa<Z{goto I
}
ab=aa
J:ac=ab
K:ad=ac+f
goto D
H:ac=0
goto K
I:ab=Z
goto J
E: *_i32(a,uint32(l0)+8)=15
q= *_i32(a,uint32(l0)+12)
if q==0{goto e
}
az= *_i32(a,uint32(q)+132)
aA= *_i32(a,uint32(q)+128)
Fn15147(m,az,0,aA,12,q+136)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto e
f:af=0
aE= *(*int32)(unsafe.Add(a,_consts[5]))
b=m.T0[aE].(func(*base.Module,int32)int32)(m,48)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if b!=0{goto L
}
aG= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aG].(func(*base.Module,int32))(m,p)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
r= *_i32(a,uint32(l0)+12)
if r==0{s=af
goto g
}
aI= *_i32(a,uint32(r)+132)
aJ= *_i32(a,uint32(r)+128)
Fn15147(m,aI,0,aJ,12,r+136)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
s=af
goto g
L:g=0
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b))=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i32(a,uint32(b)+24)=p
*_i32(a,uint32(b))=4
s=b
goto g
}
func Fn16322(m*base.Module,l0 int32)int32{a:=m.M
var f,G,b,H,j,k,I,l,n,J,o,p,K,q,r,L int32
var s,t,N,u,v,O,w,x,P,y,z,Q,A,B,R,C int32
var D,S,T,h,i,U,V,E,W,X,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,c,F,ar int32
var as,at,au,g int32
var d,av,aw,e int64
f=0
if l0==f{g=f
goto c
}
G= *_i32(a,uint32(l0))
if G!=0{g=f
goto c
}
if l0==0{goto d
}
b= *_i32(a,uint32(l0)+4)
if b==0{goto d
}
d=0
*_i64(a,uint32(l0)+2696)=d
*_i64(a,uint32(l0)+2688)=d
*_i64(a,uint32(l0)+2680)=d
*_i64(a,uint32(l0)+2672)=d
*_i64(a,uint32(l0)+2664)=d
*_i64(a,uint32(l0)+2656)=d
*_i64(a,uint32(l0)+2648)=d
*_i64(a,uint32(l0)+2640)=d
av= *_i64(a,uint32(b)+516)
*_i64(a,uint32(l0)+2640)=av
aw= *_i64(a,uint32(b)+524)
*_i64(a,uint32(l0)+2648)=aw
H= *_i32(a,uint32(b)+572)
*_i32(a,uint32(l0)+2696)=H
j= *_i32(a,uint32(b)+536)
if j!=0{goto g
}
h:l= *_i32(a,uint32(b)+540)
if l!=0{goto i
}
j:o= *_i32(a,uint32(b)+544)
if o!=0{goto k
}
l:q= *_i32(a,uint32(b)+548)
if q!=0{goto m
}
n:s= *_i32(a,uint32(b)+552)
if s!=0{goto o
}
p:u= *_i32(a,uint32(b)+556)
if u!=0{goto q
}
r:w= *_i32(a,uint32(b)+564)
if w!=0{goto s
}
t:y= *_i32(a,uint32(b)+560)
if y!=0{goto u
}
v:A= *_i32(a,uint32(b)+532)
if A==0{goto e
}
B=Fn18840(m,A,9124791,115)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+2656)=B
if B!=0{goto e
}
h=786691
i=116
f:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9124791,i,8709831)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
E=0
Fn17930(m,20,h,E,E)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0)+2656)
Fn18829(m,X,9124791,127)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0)+2692)
Fn18829(m,Z,9124791,128)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+2660)
Fn17307(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+2664)
Fn17307(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0)+2668)
Fn17307(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l0)+2672)
Fn17307(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+2676)
Fn17307(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l0)+2680)
Fn17307(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+2684)
Fn17307(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0)+2688)
Fn17307(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=l0+2640
e=0
*_i64(a,uint32(c)+56)=e
*_i64(a,uint32(c)+48)=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
d:F=0
w:if F==0{g=f
goto c
}
ar= *_i32(a,uint32(l0)+12)
as= *_i32(a,uint32(ar)+32)
at=m.T0[as].(func(*base.Module,int32)int32)(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
g=base.B2i32(at!=0)
c:return g
b:h=524291
i=112
goto f
g:k=Fn17311(m,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+2660)=k
if k==0{goto b
}
goto h
a:return 0
i:n=Fn17311(m,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+2664)=n
if n==0{goto b
}
goto j
k:p=Fn17311(m,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+2668)=p
if p==0{goto b
}
goto l
m:r=Fn17311(m,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+2672)=r
if r==0{goto b
}
goto n
o:t=Fn17311(m,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+2676)=t
if t==0{goto b
}
goto p
q:v=Fn17311(m,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l0)+2680)=v
if v==0{goto b
}
goto r
s:x=Fn17311(m,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+2688)=x
if x==0{goto b
}
goto t
u:z=Fn17311(m,y)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l0)+2684)=z
if z==0{goto b
}
goto v
e:C= *_i32(a,uint32(b)+568)
if C==0{goto x
}
D=Fn18840(m,C,9124791,119)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l0)+2692)=D
if D==0{h=786691
i=120
goto f
}
x:T= *_i32(a,uint32(b)+576)
*_i32(a,uint32(l0)+2700)=T
F=1
goto w
}
func Fn17502(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,G,b,j,H,I,q,J,K,L,N,c,r,O,s,k int32
var t,P,u,Q,R,S,T,v,U,V,W,X,w,Y,x,y int32
var Z,z,l,aa,ab,n,ac,ad,e,f,ae,af,o,ag,ah,ai int32
var aj,ak,al,am,A,an,ao,ap,aq,ar,B,C,D,g,as,at int32
var au,av,aw,E,ax,ay,az,h,i,aA,aB,aC,aD,aE,aF,aG int32
var p int32
var aH,aI,F,aJ,aK int64
_=aD
d=0
G=m.G0
b=G-176
m.G0=b
j= *_i32(a,uint32(l6)+20)
*_i32(a,uint32(b)+12)=d
if 65<=uint32(j){goto h
}
if l5<0{p=d
goto c
}
*_i32(a,uint32(b)+92)=0
K= *_i32(a,uint32(l6)+28)
L= *_i32(a,uint32(l6)+24)
N=m.G0
c=N-16
m.G0=c
*_i32(a,uint32(c)+12)=L
*_i32(a,uint32(c)+8)=j
*_i32(a,uint32(c)+4)=K
r=Fn17089(m,c+4,b+92,24146508)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
m.G0=c+16
if r<=0{goto d
}
s=b+172
k=b+168
t= *_i32(a,uint32(l6)+16)
if s!=0{goto i
}
j:if k==0{goto e
}
u= *_i32(a,uint32(t)+4)
if u==0{goto k
}
Q= *_i32(a,uint32(u))
*_i32(a,uint32(k))=Q
e:R= *_i32(a,uint32(b)+168)
switch R+1{case 0,6:goto l
default:}
Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9128453,198,8425515)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
v=0
Fn17930(m,46,199,v,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
f:Fn18407(m,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d:ax= *_i32(a,uint32(b)+92)
Fn18829(m,ax,9128453,245)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn18402(m,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
g:h=0
i=d
b:Fn18829(m,i,9128453,303)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn18832(m,b+16,64)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l6)+40)
aD=Fn18027(m,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l6)+36)
Fn18622(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l6)+36)=0
p=h
c:m.G0=b+176
return p
h:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9128453,270,8667101)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
q=0
Fn17930(m,46,118,q,q)
a=m.M
J=m.ExcPending
if J==0{p=d
goto c
}
a:return 0
i:P= *_i32(a,uint32(t))
*_i32(a,uint32(s))=P
goto j
k: *_i32(a,uint32(k))= -1
goto e
m:n=Fn18401(m,l)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn18407(m,l)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if n==0{goto d
}
e=b+96
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=l3
*_i32(a,uint32(e)+8)=l2
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=8418371
f=b+16
ae= *_i32(a,uint32(b)+92)
*_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=r
*_i32(a,uint32(f)+8)=ae
*_i32(a,uint32(f)+4)=5
*_i32(a,uint32(f))=8702808
af= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+132)=af
aH= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+124)=aH
aI= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+116)=aI
o=b+16
*_i32(a,uint32(o)+16)=0
F=0
*_i64(a,uint32(o)+8)=F
*_i64(a,uint32(o))=F
ag= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+152)=ag
aJ= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+144)=aJ
aK= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+136)=aK
ah=Fn18403(m,n,b+16,j,b+96)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+92)
Fn18829(m,aj,9128453,245)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn18402(m,n)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ah<=0{goto n
}
am= *_i32(a,uint32(l6)+40)
A=0
an=Fn18031(m,am,A,b+16,A,l7)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{goto g
}
ap= *_i32(a,uint32(l6)+40)
aq=Fn18035(m,ap,0,b+12,l4,l5)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto g
}
B=0
C= *_i32(a,uint32(b)+12)
if uint32(l5)<uint32(C){goto o
}
D=l5
p:g=Fn18826(m,D,9128453,292)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if g!=0{goto q
}
E=B
r:h=E
i=0
goto b
l:V= *_i32(a,uint32(b)+172)
W=Fn19064(m,b+16,50,V,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W<0{goto f
}
w= *_i32(a,uint32(l6)+44)
if w==0{goto s
}
Y= *_i32(a,uint32(w))
x=Y
t:y= *_i32(a,uint32(l6)+44)
if y==0{goto u
}
Z= *_i32(a,uint32(y)+4)
z=Z
v:l=Fn18405(m,x,b+16,z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if l!=0{goto m
}
goto f
s:x=0
goto t
u:z=0
goto v
n:h=0
i=d
goto b
o:D=C
goto p
q:at= *_i32(a,uint32(l6)+40)
au=Fn18035(m,at,g,b+12,l4,l5)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{h=B
i=g
goto b
}
*_i32(a,uint32(l0))=g
aw= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1))=aw
E=1
goto r
}
func Fn17762(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,d4,d5,bB,d6,bC,d7,d8,d9,ea,eb,bD,ec,ed,ee,u int32
var v,w,ef,bE,eg,x,k,bF,bG,bH,y,bI,bJ,z,A,bK int32
var bL,B,C,bM,D,E,bN,F,G,bO,bP,bQ,bR,bS,bT,bU int32
var bV,eh,H,bW,bX,I,bY,J,K,bZ,L,N,b0,O,P,b1 int32
var b2,Q,f,R,S,T,ei,b3,ej,U,l,b4,b5,b6,V,b7 int32
var b8,W,X,b9,ca,Y,Z,cb,aa,ab,cc,ac,ad,cd,ce,cf int32
var cg,ch,ci,cj,ck,ek,ae,cl,cm,af,cn,ag,ah,co,ai,aj int32
var cp,ak,al,cq,cr,am,el,em,cs,en,eo,ep,eq,ct,er,cu int32
var an,es,cv,et,eu,ev,ew,ex,ey,ez,eA,eB,c,g,ao,ap int32
var eC,cw,eD,aq,n,cx,cy,cz,ar,cA,cB,as,at,cC,cD,au int32
var av,cE,aw,ax,cF,ay,az,cG,cH,cI,cJ,cK,cL,cM,cN,eE int32
var aA,cO,cP,aB,cQ,aC,aD,cR,aE,aF,cS,aG,aH,cT,cU,aI int32
var h,aJ,aK,aL,eF,cV,eG,aM,o,cW,cX,cY,aN,cZ,c0,aO int32
var aP,c1,c2,aQ,aR,c3,aS,aT,c4,aU,aV,c5,c6,c7,c8,c9 int32
var da,db,dc,eH,aW,dd,de,aX,df,aY,aZ,dg,a0,a1,dh,a2 int32
var a3,di,dj,a4,eI,dk,dl,eJ,b,eK,eL,e,eM,eN,eO,dm int32
var i,a5,a6,a7,eP,dn,eQ,a8,p,do,dp,dq,a9,dr,ds,ba int32
var bb,dt,du,bc,bd,dv,be,bf,dw,bg,bh,dx,dy,dz,dA,dB int32
var dC,dD,dE,eR,bi,dF,dG,bj,dH,bk,bl,dI,bm,bn,dJ,bo int32
var bp,dK,dL,bq,eS,eT,eU,eV,eW,eX,eY,eZ,e0,dM,e1,e2 int32
var dN,e3,e4,dO,e5,e6,e7,d,dP,e8,dQ,br,e9,q,dR,r int32
var bs,bt,dS,dT,fa,fb,bu,bv,bw,dU,fc,fd,bx,fe,ff,dV int32
var dW,fg,by,dX,dY,dZ,fh,fi,fj,d0,d1,fk,bz,fl,fm,fn int32
var d2,bA,fo,fp,fq,fr,fs,ft,d3,s,fu,fv,fw,t int32
j=0
if l1==j{goto s
}
bC= *_i32(a,uint32(l0)+40)
if bC==0{goto f
}
d7= *_i32(a,uint32(bC)+4)
if d7==0{goto f
}
d8= *_i32(a,uint32(l0)+40)
d9= *_i32(a,uint32(d8)+12)
if base.B2i32(d9!=0)==0{goto t
}
f:Fn17928(m)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
Fn17929(m,9134136,381,8642330)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
bD=0
Fn17930(m,16,103,bD,bD)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
return 0
s:Fn17928(m)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
Fn17929(m,9134136,374,8642330)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
bB=0
Fn17930(m,16,786690,bB,bB)
a=m.M
d6=m.ExcPending
if d6==0{return 0
}
a:return 0
t:if l2==0{goto c
}
ed= *_i32(a,uint32(l2)+4)
if ed==0{goto c
}
ee= *_i32(a,uint32(l2)+12)
if ee!=0{goto c
}
u=0
v= *_i32(a,uint32(l2)+4)
w=v-1
ef=int32(*_u8(a,uint32(l2)+16))
if ef&4!=0{goto u
}
if v==0{goto v
}
eh= *_i32(a,uint32(l2))
H= *_i32(a,uint32(eh+w<<2))
bW=0
bX=16
I=int32(uint32(H)>>(uint(bX)%32))
if I!=0{goto w
}
bY=bW
x:if I!=0{goto y
}
J=H
z:K=int32(uint32(J)>>8)
if K!=0{goto A
}
bZ=0
B:if K!=0{goto C
}
L=J
D:N=int32(uint32(L)>>4)
if N!=0{goto E
}
b0=0
F:if N!=0{goto G
}
O=L
H:P=int32(uint32(O)>>2)
if P!=0{goto I
}
b1=0
J:if P!=0{goto K
}
b2=O
L:Q=w<<5|base.B2i32(H!=bW)|bY|bZ|b0|b1+base.B2i32(1<uint32(b2))
g:f= *_i32(a,uint32(l0)+40)
R=0
S= *_i32(a,uint32(f)+4)
T=S-1
ei=int32(*_u8(a,uint32(f)+16))
if ei&4!=0{goto M
}
if S==0{goto N
}
ek= *_i32(a,uint32(f))
ae= *_i32(a,uint32(ek+T<<2))
cl=0
cm=16
af=int32(uint32(ae)>>(uint(cm)%32))
if af!=0{goto O
}
cn=cl
P:if af!=0{goto Q
}
ag=ae
R:ah=int32(uint32(ag)>>8)
if ah!=0{goto S
}
co=0
T:if ah!=0{goto U
}
ai=ag
V:aj=int32(uint32(ai)>>4)
if aj!=0{goto W
}
cp=0
X:if aj!=0{goto Y
}
ak=ai
Z:al=int32(uint32(ak)>>2)
if al!=0{goto aa
}
cq=0
ab:if al!=0{goto ac
}
cr=ak
ad:am=T<<5|base.B2i32(ae!=cl)|cn|co|cp|cq+base.B2i32(1<uint32(cr))
h:if Q<=am+1{goto ae
}
c:Fn17928(m)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
Fn17929(m,9134136,392,8642330)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
cs=0
Fn17930(m,16,122,cs,cs)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
return 0
ae:if l3==0{goto i
}
eo= *_i32(a,uint32(l3)+12)
if base.B2i32(eo!=0)==0{goto i
}
Fn17928(m)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
Fn17929(m,9134136,402,8642330)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
ct=0
Fn17930(m,16,164,ct,ct)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
return 0
u:bE= *_i32(a,uint32(l2)+8)
if 0<bE{goto af
}
bU=u
ag:if v!=0{goto ah
}
bV=0
ai:Q=bV
goto g
af:eg= *_i32(a,uint32(l2))
x=eg
k=w
bF=u
bG=bE
bH=u
aj:if k!=0{goto ak
}
y= -1
al:bI=0
bJ=16
z= *_i32(a,uint32(x))
A=int32(uint32(z)>>(uint(bJ)%32))
if A!=0{goto am
}
bK=bI
an:bL=0
if A!=0{goto ao
}
B=z
ap:C=int32(uint32(B)>>8)
if C!=0{goto aq
}
bM=bL
ar:if C!=0{goto as
}
D=B
at:E=int32(uint32(D)>>4)
if E!=0{goto au
}
bN=0
av:if E!=0{goto aw
}
F=D
ax:G=int32(uint32(F)>>2)
if G!=0{goto ay
}
bO=0
az:if G!=0{goto aA
}
bP=F
aB:if k!=0{goto aC
}
bQ=bK|base.B2i32(z!=bL)|bM|bN|bO+base.B2i32(1<uint32(bP))
aD:bR=(y^-1)&32+bF+bQ
bS=1
bT=bG-bS
if bT!=0{x=x+4
k=k-bS
bF=bR
bG=bT
bH=y
goto aj
}
bU=bR
goto ag
ak:y=bH
goto al
am:bK=bJ
goto an
ao:B=A
goto ap
aq:bM=8
goto ar
as:D=C
goto at
au:bN=4
goto av
aw:F=E
goto ax
ay:bO=2
goto az
aA:bP=G
goto aB
aC:bQ=bI
goto aD
ah:bV=bU
goto ai
v:Q=0
goto g
w:bY=bX
goto x
y:J=I
goto z
A:bZ=8
goto B
C:L=K
goto D
E:b0=4
goto F
G:O=N
goto H
I:b1=2
goto J
K:b2=P
goto L
M:b3= *_i32(a,uint32(f)+8)
if 0<b3{goto aE
}
cj=R
aF:if S!=0{goto aG
}
ck=0
aH:am=ck
goto h
aE:ej= *_i32(a,uint32(f))
U=ej
l=T
b4=R
b5=b3
b6=R
aI:if l!=0{goto aJ
}
V= -1
aK:b7=0
b8=16
W= *_i32(a,uint32(U))
X=int32(uint32(W)>>(uint(b8)%32))
if X!=0{goto aL
}
b9=b7
aM:ca=0
if X!=0{goto aN
}
Y=W
aO:Z=int32(uint32(Y)>>8)
if Z!=0{goto aP
}
cb=ca
aQ:if Z!=0{goto aR
}
aa=Y
aS:ab=int32(uint32(aa)>>4)
if ab!=0{goto aT
}
cc=0
aU:if ab!=0{goto aV
}
ac=aa
aW:ad=int32(uint32(ac)>>2)
if ad!=0{goto aX
}
cd=0
aY:if ad!=0{goto aZ
}
ce=ac
a0:if l!=0{goto a1
}
cf=b9|base.B2i32(W!=ca)|cb|cc|cd+base.B2i32(1<uint32(ce))
a2:cg=(V^-1)&32+b4+cf
ch=1
ci=b5-ch
if ci!=0{U=U+4
l=l-ch
b4=cg
b5=ci
b6=V
goto aI
}
cj=cg
goto aF
aJ:V=b6
goto aK
aL:b9=b8
goto aM
aN:Y=X
goto aO
aP:cb=8
goto aQ
aR:aa=Z
goto aS
aT:cc=4
goto aU
aV:ac=ab
goto aW
aX:cd=2
goto aY
aZ:ce=ad
goto a0
a1:cf=b7
goto a2
aG:ck=cj
goto aH
N:am=0
goto h
O:cn=cm
goto P
Q:ag=af
goto R
S:co=8
goto T
U:ai=ah
goto V
W:cp=4
goto X
Y:ak=aj
goto Z
aa:cq=2
goto ab
ac:cr=al
goto ad
i:cu= *_i32(a,uint32(l0)+4)
if cu!=0{cv=cu
goto j
}
an=Fn17759(m,l0)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
*_i32(a,uint32(l0)+4)=an
if an!=0{cv=an
goto j
}
return 0
j:et=Fn17760(m,cv,l1)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if et==0{t=j
goto d
}
ev= *_i32(a,uint32(l0)+8)
ew=Fn17312(m,ev,l2)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if ew==0{t=j
goto d
}
if l3==0{goto k
}
ey= *_i32(a,uint32(l3)+4)
if ey==0{goto k
}
ez= *_i32(a,uint32(l0)+12)
eA=Fn17312(m,ez,l3)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if eA==0{t=j
goto d
}
a3:dZ= *_i32(a,uint32(l0)+8)
fh= *_i32(a,uint32(dZ)+4)
if fh<=0{goto a4
}
fi= *_i32(a,uint32(dZ))
fj= *_i32(a,uint32(fi))
d0=fj&1
a5:if d0!=0{goto a6
}
fv= *_i32(a,uint32(l0)+92)
Fn17373(m,fv)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
*_i32(a,uint32(l0)+92)=0
t=1
d:return t
k:c=0
g= *_i32(a,uint32(l0)+8)
ao= *_i32(a,uint32(g)+4)
ap=ao-1
eC=int32(*_u8(a,uint32(g)+16))
if eC&4!=0{goto a7
}
if ao==0{goto a8
}
eE= *_i32(a,uint32(g))
aA= *_i32(a,uint32(eE+ap<<2))
cO=0
cP=16
aB=int32(uint32(aA)>>(uint(cP)%32))
if aB!=0{goto a9
}
cQ=cO
ba:if aB!=0{goto bb
}
aC=aA
bc:aD=int32(uint32(aC)>>8)
if aD!=0{goto bd
}
cR=0
be:if aD!=0{goto bf
}
aE=aC
bg:aF=int32(uint32(aE)>>4)
if aF!=0{goto bh
}
cS=0
bi:if aF!=0{goto bj
}
aG=aE
bk:aH=int32(uint32(aG)>>2)
if aH!=0{goto bl
}
cT=0
bm:if aH!=0{goto bn
}
cU=aG
bo:aI=ap<<5|base.B2i32(aA!=cO)|cQ|cR|cS|cT+base.B2i32(1<uint32(cU))
l:h= *_i32(a,uint32(l0)+40)
aJ=0
aK= *_i32(a,uint32(h)+4)
aL=aK-1
eF=int32(*_u8(a,uint32(h)+16))
if eF&4!=0{goto bp
}
if aK==0{goto bq
}
eH= *_i32(a,uint32(h))
aW= *_i32(a,uint32(eH+aL<<2))
dd=0
de=16
aX=int32(uint32(aW)>>(uint(de)%32))
if aX!=0{goto br
}
df=dd
bs:if aX!=0{goto bt
}
aY=aW
bu:aZ=int32(uint32(aY)>>8)
if aZ!=0{goto bv
}
dg=0
bw:if aZ!=0{goto bx
}
a0=aY
by:a1=int32(uint32(a0)>>4)
if a1!=0{goto bz
}
dh=0
bA:if a1!=0{goto bB
}
a2=a0
bC:a3=int32(uint32(a2)>>2)
if a3!=0{goto bD
}
di=0
bE:if a3!=0{goto bF
}
dj=a2
bG:a4=aL<<5|base.B2i32(aW!=dd)|df|dg|dh|di+base.B2i32(1<uint32(dj))
m:eI=base.I32_div_s(a4+1,int32(2))
if aI<=eI+3{goto bH
}
eJ= *_i32(a,uint32(l0)+104)
b=Fn17281(m,eJ)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if b==0{by=0
goto n
}
Fn17286(m,b)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
e=Fn17288(m,b)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if e==0{d=c
goto b
}
eN= *_i32(a,uint32(l0))
eO= *_i32(a,uint32(eN)+4)
if eO==407{goto bI
}
eU= *_i32(a,uint32(l0)+40)
eV=Fn17312(m,e,eU)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if eV==0{d=c
goto b
}
bJ:eX= *_i32(a,uint32(l0)+12)
eY= *_i32(a,uint32(l0)+8)
eZ=Fn17386(m,eX,eY)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
if eZ==0{d=c
goto b
}
dM= *_i32(a,uint32(l0)+12)
e1=Fn17348(m,dM,dM,e)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
if e1==0{d=c
goto b
}
dN= *_i32(a,uint32(l0)+12)
e3=Fn17348(m,dN,dN,24142280)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
if e3==0{d=c
goto b
}
dO= *_i32(a,uint32(l0)+12)
e5= *_i32(a,uint32(l0)+8)
e6=Fn17297(m,dO,0,dO,e5,b)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
d=base.B2i32(e6!=0)
b:if b!=0{goto bK
}
o:Fn17285(m,b)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
by=d
n:if by!=0{goto a3
}
dX= *_i32(a,uint32(l0)+12)
dY=0
*_i32(a,uint32(dX)+4)=dY
*_i32(a,uint32(dX)+12)=dY
return 0
a7:cw= *_i32(a,uint32(g)+8)
if 0<cw{goto bL
}
cM=c
bM:if ao!=0{goto bN
}
cN=0
bO:aI=cN
goto l
bL:eD= *_i32(a,uint32(g))
aq=eD
n=ap
cx=c
cy=cw
cz=c
bP:if n!=0{goto bQ
}
ar= -1
bR:cA=0
cB=16
as= *_i32(a,uint32(aq))
at=int32(uint32(as)>>(uint(cB)%32))
if at!=0{goto bS
}
cC=cA
bT:cD=0
if at!=0{goto bU
}
au=as
bV:av=int32(uint32(au)>>8)
if av!=0{goto bW
}
cE=cD
bX:if av!=0{goto bY
}
aw=au
bZ:ax=int32(uint32(aw)>>4)
if ax!=0{goto b0
}
cF=0
b1:if ax!=0{goto b2
}
ay=aw
b3:az=int32(uint32(ay)>>2)
if az!=0{goto b4
}
cG=0
b5:if az!=0{goto b6
}
cH=ay
b7:if n!=0{goto b8
}
cI=cC|base.B2i32(as!=cD)|cE|cF|cG+base.B2i32(1<uint32(cH))
b9:cJ=(ar^-1)&32+cx+cI
cK=1
cL=cy-cK
if cL!=0{aq=aq+4
n=n-cK
cx=cJ
cy=cL
cz=ar
goto bP
}
cM=cJ
goto bM
bQ:ar=cz
goto bR
bS:cC=cB
goto bT
bU:au=at
goto bV
bW:cE=8
goto bX
bY:aw=av
goto bZ
b0:cF=4
goto b1
b2:ay=ax
goto b3
b4:cG=2
goto b5
b6:cH=az
goto b7
b8:cI=cA
goto b9
bN:cN=cM
goto bO
a8:aI=0
goto l
a9:cQ=cP
goto ba
bb:aC=aB
goto bc
bd:cR=8
goto be
bf:aE=aD
goto bg
bh:cS=4
goto bi
bj:aG=aF
goto bk
bl:cT=2
goto bm
bn:cU=aH
goto bo
bp:cV= *_i32(a,uint32(h)+8)
if 0<cV{goto ca
}
db=aJ
cb:if aK!=0{goto cc
}
dc=0
cd:a4=dc
goto m
ca:eG= *_i32(a,uint32(h))
aM=eG
o=aL
cW=aJ
cX=cV
cY=aJ
ce:if o!=0{goto cf
}
aN= -1
cg:cZ=0
c0=16
aO= *_i32(a,uint32(aM))
aP=int32(uint32(aO)>>(uint(c0)%32))
if aP!=0{goto ch
}
c1=cZ
ci:c2=0
if aP!=0{goto cj
}
aQ=aO
ck:aR=int32(uint32(aQ)>>8)
if aR!=0{goto cl
}
c3=c2
cm:if aR!=0{goto cn
}
aS=aQ
co:aT=int32(uint32(aS)>>4)
if aT!=0{goto cp
}
c4=0
cq:if aT!=0{goto cr
}
aU=aS
cs:aV=int32(uint32(aU)>>2)
if aV!=0{goto ct
}
c5=0
cu:if aV!=0{goto cv
}
c6=aU
cw:if o!=0{goto cx
}
c7=c1|base.B2i32(aO!=c2)|c3|c4|c5+base.B2i32(1<uint32(c6))
cy:c8=(aN^-1)&32+cW+c7
c9=1
da=cX-c9
if da!=0{aM=aM+4
o=o-c9
cW=c8
cX=da
cY=aN
goto ce
}
db=c8
goto cb
cf:aN=cY
goto cg
ch:c1=c0
goto ci
cj:aQ=aP
goto ck
cl:c3=8
goto cm
cn:aS=aR
goto co
cp:c4=4
goto cq
cr:aU=aT
goto cs
ct:c5=2
goto cu
cv:c6=aV
goto cw
cx:c7=cZ
goto cy
cc:dc=db
goto cd
bq:a4=0
goto m
br:df=de
goto bs
bt:aY=aX
goto bu
bv:dg=8
goto bw
bx:a0=aZ
goto by
bz:dh=4
goto bA
bB:a2=a1
goto bC
bD:di=2
goto bE
bF:dj=a3
goto bG
bH:dk= *_i32(a,uint32(l0)+12)
dl=0
*_i32(a,uint32(dk)+4)=dl
*_i32(a,uint32(dk)+12)=dl
by=1
goto n
bI:dm=0
*_i32(a,uint32(e)+4)=dm
*_i32(a,uint32(e)+12)=dm
i= *_i32(a,uint32(l0)+40)
a5=0
a6= *_i32(a,uint32(i)+4)
a7=a6-1
eP=int32(*_u8(a,uint32(i)+16))
if eP&4!=0{goto cz
}
if a6==0{goto cA
}
eR= *_i32(a,uint32(i))
bi= *_i32(a,uint32(eR+a7<<2))
dF=0
dG=16
bj=int32(uint32(bi)>>(uint(dG)%32))
if bj!=0{goto cB
}
dH=dF
cC:if bj!=0{goto cD
}
bk=bi
cE:bl=int32(uint32(bk)>>8)
if bl!=0{goto cF
}
dI=0
cG:if bl!=0{goto cH
}
bm=bk
cI:bn=int32(uint32(bm)>>4)
if bn!=0{goto cJ
}
dJ=0
cK:if bn!=0{goto cL
}
bo=bm
cM:bp=int32(uint32(bo)>>2)
if bp!=0{goto cN
}
dK=0
cO:if bp!=0{goto cP
}
dL=bo
cQ:bq=a7<<5|base.B2i32(bi!=dF)|dH|dI|dJ|dK+base.B2i32(1<uint32(dL))
p:eS=Fn17327(m,e,bq-1)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
if eS!=0{goto bJ
}
d=c
goto b
cz:dn= *_i32(a,uint32(i)+8)
if 0<dn{goto cR
}
dD=a5
cS:if a6!=0{goto cT
}
dE=0
cU:bq=dE
goto p
cR:eQ= *_i32(a,uint32(i))
a8=eQ
p=a7
do=a5
dp=dn
dq=a5
cV:if p!=0{goto cW
}
a9= -1
cX:dr=0
ds=16
ba= *_i32(a,uint32(a8))
bb=int32(uint32(ba)>>(uint(ds)%32))
if bb!=0{goto cY
}
dt=dr
cZ:du=0
if bb!=0{goto c0
}
bc=ba
c1:bd=int32(uint32(bc)>>8)
if bd!=0{goto c2
}
dv=du
c3:if bd!=0{goto c4
}
be=bc
c5:bf=int32(uint32(be)>>4)
if bf!=0{goto c6
}
dw=0
c7:if bf!=0{goto c8
}
bg=be
c9:bh=int32(uint32(bg)>>2)
if bh!=0{goto da
}
dx=0
db:if bh!=0{goto dc
}
dy=bg
dd:if p!=0{goto de
}
dz=dt|base.B2i32(ba!=du)|dv|dw|dx+base.B2i32(1<uint32(dy))
df:dA=(a9^-1)&32+do+dz
dB=1
dC=dp-dB
if dC!=0{a8=a8+4
p=p-dB
do=dA
dp=dC
dq=a9
goto cV
}
dD=dA
goto cS
cW:a9=dq
goto cX
cY:dt=ds
goto cZ
c0:bc=bb
goto c1
c2:dv=8
goto c3
c4:be=bd
goto c5
c6:dw=4
goto c7
c8:bg=bf
goto c9
da:dx=2
goto db
dc:dy=bh
goto dd
de:dz=dr
goto df
cT:dE=dD
goto cU
cA:bq=0
goto p
cB:dH=dG
goto cC
cD:bk=bj
goto cE
cF:dI=8
goto cG
cH:bm=bl
goto cI
cJ:dJ=4
goto cK
cL:bo=bn
goto cM
cN:dK=2
goto cO
cP:dL=bp
goto cQ
bK:dP= *_i32(a,uint32(b)+36)
if dP!=0{goto dg
}
e8= *_i32(a,uint32(b)+24)
dQ=e8-1
*_i32(a,uint32(b)+24)=dQ
br= *_i32(a,uint32(b)+32)
e9= *_i32(a,uint32(b)+20)
q= *_i32(a,uint32(e9+dQ<<2))
if uint32(br)<=uint32(q){goto q
}
dR= *_i32(a,uint32(b)+12)
r=br-q
*_i32(a,uint32(b)+12)=dR-r
bs=1
bt=(dR-bs)&15
if r&bs==0{bu=r
bv=bt
goto r
}
dS=1
dT=r-dS
if bt!=0{bu=dT
bv=bt-dS
goto r
}
fa= *_i32(a,uint32(b)+4)
fb= *_i32(a,uint32(fa)+320)
*_i32(a,uint32(b)+4)=fb
bu=dT
bv=15
r:if br==q+bs{goto q
}
bw=bv
dU=bu
dh:if bw==0{goto di
}
bx=bw-1
dj:if bx!=0{goto dk
}
fe= *_i32(a,uint32(b)+4)
ff= *_i32(a,uint32(fe)+320)
*_i32(a,uint32(b)+4)=ff
dV=15
dl:dW=dU-2
if dW!=0{bw=dV
dU=dW
goto dh
}
q: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=q
goto o
dg: *_i32(a,uint32(b)+36)=dP-1
goto o
di:fc= *_i32(a,uint32(b)+4)
fd= *_i32(a,uint32(fc)+320)
*_i32(a,uint32(b)+4)=fd
bx=15
goto dj
dk:dV=bx-1
goto dl
a4:d0=0
goto a5
a6:d1=0
fk= *_i32(a,uint32(l0)+104)
bz=Fn17281(m,fk)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
fm= *_i32(a,uint32(l0)+92)
Fn17373(m,fm)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
d2=0
*_i32(a,uint32(l0)+92)=d2
if bz==d2{s=d1
goto e
}
bA=Fn17372(m)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
*_i32(a,uint32(l0)+92)=bA
if bA==0{s=d1
goto e
}
fp= *_i32(a,uint32(l0)+8)
fq=Fn17374(m,bA,fp,bz)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if fq!=0{s=1
goto e
}
fs= *_i32(a,uint32(l0)+92)
Fn17373(m,fs)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
d3=0
*_i32(a,uint32(l0)+92)=d3
s=d3
e:Fn17285(m,bz)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
return s
}
func Fn17946(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,y,b,c,z,A,B,i,C,D,E,h,F,G,H,I int32
var J,K,j,L,t,N,O,P,Q,k,R,S,T,U,V,W int32
var X,l,Y,u,Z,aa,ab,n,ac,g,ad,ae,af,o,ag,ah int32
var v,ai,aj,ak,p,al,am,an,ao,ap,aq,ar,q,as,at,au int32
var av,w,aw,ax,ay,az,r,aA,d,e,aB,aC,aD,x int32
var f int64
s=0
y=m.G0
b=y-80
m.G0=b
f=0
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+48)=f
*_i64(a,uint32(b)+56)=f
*_i64(a,uint32(b)+64)=f
*_i64(a,uint32(b)+72)=f
*_i32(a,uint32(b)+12)=64
c=Fn17099(m,24169800)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if c==0{goto e
}
D=Fn18072(m,l0,9380371)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{t=s
goto c
}
h=Fn17099(m,24126696)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if h==0{goto d
}
G=Fn17144(m,h,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto d
}
I= *_i32(a,uint32(h))
if I!=0{t=h
goto c
}
d:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9133577,190,8498879)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j=0
Fn17930(m,54,524301,j,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=j
e=h
b:Fn17140(m,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn19549(m,d)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17942(m,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
x=0
f:m.G0=b+80
return x
a:return 0
e:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9133577,183,8498879)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=0
Fn17930(m,54,524342,i,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=i
e=s
goto b
c: *_i32(a,uint32(c))=t
N=Fn19956(m,l1,l0,b+16,b+12)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto g
}
S= *_i32(a,uint32(c)+4)
T= *_i32(a,uint32(b)+12)
U=Fn17049(m,S,b+16,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto h
}
u=Fn17099(m,24169640)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(c)+8)=u
if u==0{goto i
}
g=Fn17099(m,24349032)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if g==0{goto j
}
*_i32(a,uint32(g))=4
ah= *_i32(a,uint32(l1)+28)
v=Fn19983(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(g)+4)=v
if v==0{goto k
}
am= *_i32(a,uint32(c)+8)
an= *_i32(a,uint32(am))
ao=Fn19448(m,an,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto l
}
at= *_i32(a,uint32(c)+8)
au= *_i32(a,uint32(at)+4)
Fn17052(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
w=Fn17050(m,l1+4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(c)+8)
*_i32(a,uint32(ax)+4)=w
if w!=0{x=c
goto f
}
Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9133577,233,8498879)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
r=0
Fn17930(m,54,524301,r,r)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
d=0
e=r
goto b
g:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9133577,200,8498879)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
k=0
Fn17930(m,54,524299,k,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=k
e=0
goto b
h:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9133577,205,8498879)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
l=0
Fn17930(m,54,524301,l,l)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=l
e=0
goto b
i:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9133577,213,8498879)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
n=0
Fn17930(m,54,524342,n,n)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=n
e=0
goto b
j:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9133577,217,8498879)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
o=0
Fn17930(m,54,524301,o,o)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=o
e=0
goto b
k:Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9133577,222,8498879)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
p=0
Fn17930(m,54,524301,p,p)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d=g
e=p
goto b
l:Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9133577,226,8498879)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
q=0
Fn17930(m,54,524303,q,q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=g
e=q
goto b
}
func Fn18052(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var r,G,H,g,b,I,n,J,K,d,L,s,t,N,O,u int32
var P,Q,R,v,S,j,c,T,U,V,o,W,X,Y,Z,aa int32
var ab,ac,w,ad,x,ae,af,ag,y,ah,ai,aj,z,e,ak,al int32
var am,h,an,A,i,B,p,k,ao,ap,aq,C,ar,D,as,at int32
var l,q,au,av,aw,ax,ay,E,F,az,aA,f int32
var aB,aC,aD int64
_=at
r=0
G=m.G0
H=m.G4
if G-H<65536{goto f
}
g=m.G0
b=g+ -64
m.G0=b
*_i32(a,uint32(b)+60)=l1
I= *_i32(a,uint32(l0))
n=Fn18739(m,I,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0))
d=Fn18764(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
s=0
*_i32(a,uint32(b)+56)=s
if d!=0{goto g
}
t=s
h:if t==0{goto i
}
if l2<=0{goto j
}
if l4!=0{goto k
}
j=9844351
l:c=Fn18763(m,d,l3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if c!=0{goto m
}
n: *_i32(a,uint32(l0)+36)=l7
*_i32(a,uint32(l0)+32)=l6
*_i32(a,uint32(l0)+28)=l5
*_i32(a,uint32(l0)+16)=j
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=l2
Z=int32(*_u8(a,uint32(l0)+24))
aa=Z&254
*_u8(a,uint32(l0)+24)=uint8(aa)
ab= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(b)+48)=ab
aB= *(*int64)(unsafe.Add(a,_consts[84]))
*_i64(a,uint32(b)+40)=aB
aC= *(*int64)(unsafe.Add(a,_consts[85]))
*_i64(a,uint32(b)+32)=aC
aD= *(*int64)(unsafe.Add(a,_consts[86]))
*_i64(a,uint32(b)+24)=aD
ac= *_i32(a,uint32(l0))
w=Fn18745(m,ac,l2,g+-4,g+-40,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+56)=w
if w==0{h=c
goto c
}
if c!=0{e=c
goto e
}
x=Fn18763(m,d,l3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if x!=0{e=x
goto e
}
Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9129559,352,8831488)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if l3!=0{goto o
}
y=9338874
p: *_i32(a,uint32(b)+16)=y
Fn17930(m,6,524557,9003972,g+-48)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+56)
m.T0[l7].(func(*base.Module,int32))(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
z=0
*_i32(a,uint32(b)+56)=z
h=z
c:an=int32(*_u8(a,uint32(l0)+24))
if an&1!=0{goto q
}
A=524556
r:i=h
B=A
s:p= *_i32(a,uint32(b)+56)
if l3|i==0{f=p
goto b
}
if p!=0{f=p
goto b
}
if l3==0{goto t
}
q=l3
u:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9129559,376,8831488)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l0))
ax=Fn18741(m,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if l4!=0{goto v
}
E=9338874
w: *_i32(a,uint32(b)+12)=E
*_i32(a,uint32(b)+8)=i
if q!=0{goto x
}
F=9338874
y: *_i32(a,uint32(b)+4)=F
*_i32(a,uint32(b))=ax
Fn17930(m,6,B,9520530,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+56)
f=aA
b:m.G0=b- -64
return f
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:t=n
goto h
i:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9129559,278,8831488)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
u=0
Fn17930(m,6,524550,u,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f=r
goto b
j:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9129559,287,8831488)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
v=0
Fn17930(m,6,786691,v,v)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=r
goto b
k:j=l4
goto l
m:if base.B2i32(uint32(c)<8388608)&base.B2i32(uint32(l2)<=255)==0{goto z
}
X=Fn19232(m,n,l1,c<<8|l2,j,g+-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{i=c
B=524557
goto s
}
goto n
z:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9129559,303,8831488)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
o=0
Fn17930(m,6,786691,o,o)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f=o
goto b
e:if 255<uint32(l2){h=e
goto c
}
if 8388607<uint32(e){h=e
goto c
}
ak= *_i32(a,uint32(b)+60)
al= *_i32(a,uint32(b)+56)
Fn19233(m,n,ak,e<<8|l2,j,al,l6,l7)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
h=e
goto c
o:y=l3
goto p
q:A=524557
goto r
t:k=0
if d==k{l=k
goto d
}
if i<=0{l=k
goto d
}
ao= *_i32(a,uint32(d)+8)
ap=Fn19030(m,ao)
a=m.M
if ap==0{l=k
goto d
}
aq= *_i32(a,uint32(d)+12)
C=Fn19453(m,aq,i-1)
a=m.M
if C!=0{goto A
}
D=0
B:as= *_i32(a,uint32(d)+8)
at=Fn19030(m,as)
a=m.M
l=D
d:q=l
goto u
A:ar=Fn19453(m,C,0)
a=m.M
D=ar
goto B
v:E=l4
goto w
x:F=q
goto y
}
func Fn20155(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var an,ao,G,q,r,e,s,H,I,J,K,L,N,O,ap,P int32
var f,a6,l,Q,a7,a8,aq,a9,ba,R,bb,ar,bc,as,at,S int32
var au,av,t,T,aw,u,i,ax,ay,az,aA,U,g,bd,V,be int32
var bf,bg,bh,W,X,Y,Z,bi,aB,aC,aa,aD,aE,v,ab,aF int32
var aG,w,j,aH,aI,aJ,aK,ac,d,bj,ad,bk,bl,bm,bn,ae int32
var af,ag,k,bo,bp,ah,bq,br,bs,aL,bt,aM,bu,aN,aO,n int32
var ai,aj,aP,ak,al,am,aQ,o,bv,p,bw,x,aR,bx,aS,by int32
var aT,aU,bz,aV,bA,aW,aX,bB,aY,bC,aZ,a0,bD,h,a1,y int32
var z,c,bE,b,bF,A,bG,bH,B,bI,bJ,C,bK,bL,a2,D int32
var bM,bN,bO,bP,bQ,bR,bS,bT,a3,E,bU,bV,bW,bX,bY,bZ int32
var b0,b1,a4,F,b2,b3,b4,b5,b6,b7,b8,b9,a5,ca int32
an=0
ao= -1
if l0==an{n=ao
goto a
}
if l2==0{n=ao
goto a
}
if l1==128{goto b
}
if l1==256{goto b
}
if l1==192{goto b
}
ai= -2
f:if ai<0{goto c
}
aj= *_i32(a,uint32(l2)+240)
if aj<=0{goto c
}
aP=4
ak=aj<<(uint(aP)%32)
al=an
am=aP
aQ=aj<<2
g:o=l2+al
bv= *_i32(a,uint32(o))
p=l2+ak
bw= *_i32(a,uint32(p))
*_i32(a,uint32(o))=bw
x=4
aR=o+x
bx= *_i32(a,uint32(aR))
aS=p+x
by= *_i32(a,uint32(aS))
*_i32(a,uint32(aR))=by
aT=8
aU=o+aT
bz= *_i32(a,uint32(aU))
aV=p+aT
bA= *_i32(a,uint32(aV))
*_i32(a,uint32(aU))=bA
aW=12
aX=o+aW
bB= *_i32(a,uint32(aX))
aY=p+aW
bC= *_i32(a,uint32(aY))
*_i32(a,uint32(aX))=bC
*_i32(a,uint32(p))=bv
*_i32(a,uint32(aS))=bx
*_i32(a,uint32(aV))=bz
*_i32(a,uint32(aY))=bB
aZ=16
a0=aQ-x
if am<a0{ak=ak-aZ
al=al+aZ
am=am+x
aQ=a0
goto g
}
bD= *_i32(a,uint32(l2)+240)
if bD<2{goto c
}
h=l2+16
a1=1
h:y= *_i32(a,uint32(h))
z=14
c=1020
bE=int32(*_u8(a,uint32(int32(uint32(y)>>(uint(z)%32))&c)+uint32(_consts[87])))
b=2
bF= *_i32(a,uint32(bE<<(uint(b)%32))+uint32(_consts[88]))
A=22
bG=int32(*_u8(a,uint32(int32(uint32(y)>>(uint(A)%32))&c)+uint32(_consts[87])))
bH= *_i32(a,uint32(bG<<(uint(b)%32))+uint32(_consts[89]))
B=6
bI=int32(*_u8(a,uint32(int32(uint32(y)>>(uint(B)%32))&c)+uint32(_consts[87])))
bJ= *_i32(a,uint32(bI<<(uint(b)%32))+uint32(_consts[90]))
C=255
bK=int32(*_u8(a,uint32(y&C<<(uint(b)%32))+uint32(_consts[87])))
bL= *_i32(a,uint32(bK<<(uint(b)%32))+uint32(_consts[91]))
*_i32(a,uint32(h))=bF^bH^bJ^bL
a2=h+4
D= *_i32(a,uint32(a2))
bM=int32(*_u8(a,uint32(int32(uint32(D)>>(uint(z)%32))&c)+uint32(_consts[87])))
bN= *_i32(a,uint32(bM<<(uint(b)%32))+uint32(_consts[88]))
bO=int32(*_u8(a,uint32(int32(uint32(D)>>(uint(A)%32))&c)+uint32(_consts[87])))
bP= *_i32(a,uint32(bO<<(uint(b)%32))+uint32(_consts[89]))
bQ=int32(*_u8(a,uint32(int32(uint32(D)>>(uint(B)%32))&c)+uint32(_consts[87])))
bR= *_i32(a,uint32(bQ<<(uint(b)%32))+uint32(_consts[90]))
bS=int32(*_u8(a,uint32(D&C<<(uint(b)%32))+uint32(_consts[87])))
bT= *_i32(a,uint32(bS<<(uint(b)%32))+uint32(_consts[91]))
*_i32(a,uint32(a2))=bN^bP^bR^bT
a3=h+8
E= *_i32(a,uint32(a3))
bU=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(z)%32))&c)+uint32(_consts[87])))
bV= *_i32(a,uint32(bU<<(uint(b)%32))+uint32(_consts[88]))
bW=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(A)%32))&c)+uint32(_consts[87])))
bX= *_i32(a,uint32(bW<<(uint(b)%32))+uint32(_consts[89]))
bY=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(B)%32))&c)+uint32(_consts[87])))
bZ= *_i32(a,uint32(bY<<(uint(b)%32))+uint32(_consts[90]))
b0=int32(*_u8(a,uint32(E&C<<(uint(b)%32))+uint32(_consts[87])))
b1= *_i32(a,uint32(b0<<(uint(b)%32))+uint32(_consts[91]))
*_i32(a,uint32(a3))=bV^bX^bZ^b1
a4=h+12
F= *_i32(a,uint32(a4))
b2=int32(*_u8(a,uint32(int32(uint32(F)>>(uint(z)%32))&c)+uint32(_consts[87])))
b3= *_i32(a,uint32(b2<<(uint(b)%32))+uint32(_consts[88]))
b4=int32(*_u8(a,uint32(int32(uint32(F)>>(uint(A)%32))&c)+uint32(_consts[87])))
b5= *_i32(a,uint32(b4<<(uint(b)%32))+uint32(_consts[89]))
b6=int32(*_u8(a,uint32(int32(uint32(F)>>(uint(B)%32))&c)+uint32(_consts[87])))
b7= *_i32(a,uint32(b6<<(uint(b)%32))+uint32(_consts[90]))
b8=int32(*_u8(a,uint32(F&C<<(uint(b)%32))+uint32(_consts[87])))
b9= *_i32(a,uint32(b8<<(uint(b)%32))+uint32(_consts[91]))
*_i32(a,uint32(a4))=b3^b5^b7^b9
a5=a1+1
ca= *_i32(a,uint32(l2)+240)
if a5<ca{h=h+16
a1=a5
goto h
}
c:return ai
a:ai=n
goto f
b:if l1==128{goto i
}
if l1==192{goto j
}
*_i32(a,uint32(l2)+240)=14
d:G= *_i32(a,uint32(l0))
q=16
r= -16711936
e=8
s=int32(uint32((G^base.I32_rotr(G,q))&r)>>(uint(e)%32))^base.I32_rotr(G,e)
*_i32(a,uint32(l2))=s
H= *_i32(a,uint32(l0)+4)
I=int32(uint32((H^base.I32_rotr(H,q))&r)>>(uint(e)%32))^base.I32_rotr(H,e)
*_i32(a,uint32(l2)+4)=I
J= *_i32(a,uint32(l0)+8)
K=int32(uint32((J^base.I32_rotr(J,q))&r)>>(uint(e)%32))^base.I32_rotr(J,e)
*_i32(a,uint32(l2)+8)=K
L= *_i32(a,uint32(l0)+12)
N=int32(uint32((L^base.I32_rotr(L,q))&r)>>(uint(e)%32))^base.I32_rotr(L,e)
*_i32(a,uint32(l2)+12)=N
if l1==128{goto k
}
S= *_i32(a,uint32(l0)+16)
au=16
av= -16711936
t=8
*_i32(a,uint32(l2)+16)=int32(uint32((S^base.I32_rotr(S,au))&av)>>(uint(t)%32))^base.I32_rotr(S,t)
T= *_i32(a,uint32(l0)+20)
aw=int32(uint32((T^base.I32_rotr(T,au))&av)>>(uint(t)%32))^base.I32_rotr(T,t)
*_i32(a,uint32(l2)+20)=aw
if l1==192{goto l
}
aa= *_i32(a,uint32(l0)+24)
aD=16
aE= -16711936
v=8
*_i32(a,uint32(l2)+24)=int32(uint32((aa^base.I32_rotr(aa,aD))&aE)>>(uint(v)%32))^base.I32_rotr(aa,v)
ab= *_i32(a,uint32(l0)+28)
aF=int32(uint32((ab^base.I32_rotr(ab,aD))&aE)>>(uint(v)%32))^base.I32_rotr(ab,v)
*_i32(a,uint32(l2)+28)=aF
aG=0
if l1!=256{n=aG
goto a
}
w= -192
j=aF
aH=N
aI=s
aJ=I
aK=K
ac=24399120
m:d=w+l2
bj= *_i32(a,uint32(ac))
ad=1020
bk=int32(*_u8(a,uint32(int32(uint32(j)>>22)&ad)+uint32(_consts[87])))
bl=int32(*_u8(a,uint32(int32(uint32(j)>>14)&ad)+uint32(_consts[92])))
bm=int32(*_u8(a,uint32(int32(uint32(j)>>6)&ad)+uint32(_consts[93])))
bn=int32(*_u8(a,uint32(j&255<<2)+uint32(_consts[94])))
ae=bj^(bk^(bl<<24^aI^bm<<16^bn<<8))
*_i32(a,uint32(d+224))=ae
af=ae^aJ
*_i32(a,uint32(d+228))=af
ag=af^aK
*_i32(a,uint32(d+232))=ag
k=aH^ag
*_i32(a,uint32(d+236))=k
if w==0{n=aG
goto a
}
bo=int32(*_u8(a,uint32(k&255<<2)+uint32(_consts[87])))
bp= *_i32(a,uint32(d+208))
ah=1020
bq=int32(*_u8(a,uint32(int32(uint32(k)>>22)&ah)+uint32(_consts[92])))
br=int32(*_u8(a,uint32(int32(uint32(k)>>14)&ah)+uint32(_consts[93])))
bs=int32(*_u8(a,uint32(int32(uint32(k)>>6)&ah)+uint32(_consts[94])))
aL=bo^(bp^bq<<24^br<<16^bs<<8)
*_i32(a,uint32(d+240))=aL
bt= *_i32(a,uint32(d+212))
aM=bt^aL
*_i32(a,uint32(d+244))=aM
bu= *_i32(a,uint32(d+216))
aN=bu^aM
*_i32(a,uint32(d+248))=aN
aO=j^aN
*_i32(a,uint32(d+252))=aO
w=w+32
j=aO
aH=k
aI=ae
aJ=af
aK=ag
ac=ac+4
goto m
i: *_i32(a,uint32(l2)+240)=10
goto d
j: *_i32(a,uint32(l2)+240)=12
goto d
e:n=0
goto a
k:O= -160
ap=s
P=24399120
n:f=l2+O
a6= *_i32(a,uint32(P))
l= *_i32(a,uint32(f+172))
Q=1020
a7=int32(*_u8(a,uint32(int32(uint32(l)>>14)&Q)+uint32(_consts[92])))
a8=int32(*_u8(a,uint32(int32(uint32(l)>>6)&Q)+uint32(_consts[93])))
aq=16
a9=int32(*_u8(a,uint32(l&255<<2)+uint32(_consts[94])))
ba=int32(*_u8(a,uint32(int32(uint32(l)>>22)&Q)+uint32(_consts[87])))
R=a6^(a7<<24^ap^a8<<(uint(aq)%32)^a9<<8^ba)
*_i32(a,uint32(f+176))=R
bb= *_i32(a,uint32(f+164))
ar=bb^R
*_i32(a,uint32(f+180))=ar
bc= *_i32(a,uint32(f+168))
as=bc^ar
*_i32(a,uint32(f+184))=as
*_i32(a,uint32(f+188))=l^as
at=O+aq
if at!=0{O=at
ap=R
P=P+4
goto n
}
goto e
l:u= -168
i=aw
ax=N
ay=s
az=I
aA=K
U=24399120
o:g=u+l2
bd= *_i32(a,uint32(U))
V=1020
be=int32(*_u8(a,uint32(int32(uint32(i)>>22)&V)+uint32(_consts[87])))
bf=int32(*_u8(a,uint32(int32(uint32(i)>>14)&V)+uint32(_consts[92])))
bg=int32(*_u8(a,uint32(int32(uint32(i)>>6)&V)+uint32(_consts[93])))
bh=int32(*_u8(a,uint32(i&255<<2)+uint32(_consts[94])))
W=bd^(be^(bf<<24^ay^bg<<16^bh<<8))
*_i32(a,uint32(g+192))=W
X=W^az
*_i32(a,uint32(g+196))=X
Y=X^aA
*_i32(a,uint32(g+200))=Y
Z=ax^Y
*_i32(a,uint32(g+204))=Z
if u==0{goto e
}
bi= *_i32(a,uint32(g+184))
aB=bi^Z
*_i32(a,uint32(g+208))=aB
aC=i^aB
*_i32(a,uint32(g+212))=aC
u=u+24
i=aC
ax=Z
ay=W
az=X
aA=Y
U=U+4
goto o
}
func Fn20531(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,S,c,L,e,d,g,h,i,j,k,s,l,t,u,v int32
var w,x,T,U,N,O,V,H,W,X,Y,Z,aa,ab,ac,ad int32
var F,ae,af,ag,y,z,A,B,C,f,D,n,o,p,q,r int32
var P,Q,G,ah,ai,I,aj,ak,R,al,am,an,ao,ap,J,aq int32
var E int32
var K int64
b=0
S=m.G0
c=S-32
m.G0=c
if l0==b{E=b
goto d
}
K=0
*_i64(a,uint32(c)+24)=K
*_i64(a,uint32(c)+16)=K
*_i64(a,uint32(c)+8)=K
if l1==0{G=b
goto f
}
L= *_i32(a,uint32(l1))
if L==0{G=b
goto f
}
e=l1
d=L
g=b
h=b
i=b
j=b
k=b
s=b
l=b
t=b
u=b
v=b
w=b
x=b
h:T=int32(*_u8(a,uint32(d)))
switch T-107{case 0:goto i
default:y=g
z=h
A=i
B=j
C=k
f=s
D=l
n=t
o=u
p=v
q=w
r=x
case 3:goto j
case 5:goto k
case 9:goto l
case 10:goto m
}
b:P=e+20
Q= *_i32(a,uint32(P))
if Q!=0{e=P
d=Q
g=y
h=z
i=A
j=B
k=C
s=f
l=D
t=n
u=o
v=p
w=q
x=r
goto h
}
*_i32(a,uint32(c)+24)=p
*_i32(a,uint32(c)+20)=q
*_i32(a,uint32(c)+16)=r
*_i32(a,uint32(c)+28)=f
*_i32(a,uint32(c)+12)=n
*_i32(a,uint32(c)+8)=o
G=f
f:ah=Fn20532(m,l0,c+8)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
if ah==0{E=b
goto d
}
I=1
if G==0{E=I
goto d
}
aj=Fn18900(m,G,c+4)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
if aj!=0{goto n
}
Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
Fn17929(m,9125473,131,8567910)
a=m.M
ap=m.ExcPending
if ap!=0{goto c
}
J=0
Fn17930(m,57,103,J,J)
a=m.M
aq=m.ExcPending
if aq!=0{goto c
}
E=J
d:m.G0=c+32
return E
e:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
Fn17929(m,9110568,F,8672706)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
*_i32(a,uint32(c))=d
Fn17930(m,57,252,9040380,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
E=b
goto d
o:if h==0{y=g
z=e
A=i
B=j
C=k
f=s
D=l
n=t
o=u
p=v
q=w
r=e
goto b
}
F=544
goto e
a:y=g
z=h
A=i
B=j
C=k
f=s
D=l
n=t
o=u
p=v
q=w
r=x
goto b
m:ad=Fn37990(m,8541431,d+1)
a=m.M
if ad==0{goto o
}
goto a
l:X=int32(*_u8(a,uint32(d)+1))
if X!=108{goto a
}
Y=int32(*_u8(a,uint32(d)+2))
if Y!=115{goto a
}
Z=int32(*_u8(a,uint32(d)+3))
if Z!=45{goto a
}
aa=int32(*_u8(a,uint32(d)+4))
switch aa-109{case 0:goto p
default:y=g
z=h
A=i
B=j
C=k
f=s
D=l
n=t
o=u
p=v
q=w
r=x
goto b
case 9:goto q
}
k:W=Fn37990(m,8859250,d+1)
a=m.M
if W!=0{goto a
}
if k==0{y=g
z=h
A=i
B=j
C=e
f=s
D=l
n=t
o=e
p=v
q=w
r=x
goto b
}
F=491
goto e
j:N=int32(*_u8(a,uint32(d)+1))
if N!=117{goto r
}
O=int32(*_u8(a,uint32(d)+2))
if O!=109{goto s
}
V=int32(*_u8(a,uint32(d)+3))
H=V
g:if H!=0{goto a
}
if l==0{y=g
z=h
A=i
B=j
C=k
f=s
D=e
n=e
o=u
p=v
q=w
r=x
goto b
}
F=480
goto e
i:U=Fn37990(m,8762351,d+1)
a=m.M
if U!=0{goto a
}
if g==0{y=e
z=h
A=i
B=j
C=k
f=e
D=l
n=t
o=u
p=v
q=w
r=x
goto b
}
F=469
goto e
r:H=117-N
goto g
s:H=109-O
goto g
q:ac=Fn37990(m,8743811,d+5)
a=m.M
if ac!=0{goto a
}
if i==0{y=g
z=h
A=e
B=j
C=k
f=s
D=l
n=t
o=u
p=v
q=e
r=x
goto b
}
F=529
goto e
p:ab=Fn37990(m,8870691,d+5)
a=m.M
if ab!=0{goto a
}
if j==0{y=g
z=h
A=i
B=e
C=k
f=s
D=l
n=t
o=u
p=e
q=w
r=x
goto b
}
F=518
goto e
c:return 0
n:R= *_i32(a,uint32(c)+4)
al= *_i32(a,uint32(l0)+60)
if R==al{E=I
goto d
}
*_i32(a,uint32(l0)+60)=R
am=int32(*_u8(a,uint32(l0)+80))
an=am&247
*_u8(a,uint32(l0)+80)=uint8(an)
E=I
goto d
}
func Fn22420(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,D,q,w,r,o,h,i,j,k,l,n,E,F,G,H int32
var I,J,K,L,t,N,O,P,b,c,d,e,f,g,x,y int32
var z,Q,R,A,u,v,S,T,U,V,W,B,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,C,ah,ai,p int32
s=0
D=m.G0
q=D-16
m.G0=q
if l0==s{goto h
}
if l1==0{goto d
}
w= *_i32(a,uint32(l1))
if w==0{goto d
}
r=l1
o=w
h=s
i=s
j=s
k=s
l=s
n=s
i:E=int32(*_u8(a,uint32(o)))
switch E-99{case 0:goto j
case 1:goto k
default:b=h
c=i
d=j
e=k
f=l
g=n
case 10:goto l
case 16:goto m
case 17:goto n
}
a:x=r+20
y= *_i32(a,uint32(x))
if y!=0{r=x
o=y
h=b
i=c
j=d
k=e
l=f
n=g
goto i
}
if g==0{goto f
}
*_i32(a,uint32(q)+12)=l0+8
z=l0+264
Q=Fn18914(m,g,q+12,255,z)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if Q!=0{goto f
}
A=0
*_i32(a,uint32(z))=A
p=A
c:m.G0=q+16
return p
h:p=0
goto c
d:p=1
goto c
e:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
Fn17929(m,9111468,t,8673164)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
*_i32(a,uint32(q))=o
Fn17930(m,57,252,9040380,q)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
p=0
goto c
n:L=Fn37990(m,8405882,o+1)
a=m.M
if L!=0{goto o
}
if h==0{b=r
c=i
d=j
e=k
f=l
g=n
goto a
}
t=215
goto e
m:K=Fn37990(m,8910085,o+1)
a=m.M
if K!=0{b=h
c=i
d=j
e=k
f=l
g=n
goto a
}
if i==0{b=h
c=r
d=j
e=k
f=l
g=n
goto a
}
t=204
goto e
l:H=int32(*_u8(a,uint32(o)+1))
switch H-101{case 0:goto p
default:b=h
c=i
d=j
e=k
f=l
g=n
goto a
case 16:goto q
}
k:G=Fn37990(m,9113269,o+1)
a=m.M
if G!=0{b=h
c=i
d=j
e=k
f=l
g=n
goto a
}
if l==0{b=h
c=i
d=j
e=k
f=r
g=n
goto a
}
t=164
goto e
j:F=Fn37990(m,8847668,o+1)
a=m.M
if F!=0{b=h
c=i
d=j
e=k
f=l
g=n
goto a
}
if n==0{b=h
c=i
d=j
e=k
f=l
g=r
goto a
}
t=153
goto e
q:J=int32(*_u8(a,uint32(o)+2))
if J!=0{b=h
c=i
d=j
e=k
f=l
g=n
goto a
}
if j==0{b=h
c=i
d=r
e=k
f=l
g=n
goto a
}
t=192
goto e
p:I=Fn37990(m,8856256,o+2)
a=m.M
if I!=0{b=h
c=i
d=j
e=k
f=l
g=n
goto a
}
if k==0{b=h
c=i
d=j
e=r
f=l
g=n
goto a
}
t=179
goto e
o:b=h
c=i
d=j
e=k
f=l
g=n
goto a
b:return 0
f:if b==0{goto g
}
u=0
*_i32(a,uint32(l0)+300)=u
*_i32(a,uint32(q)+8)=l0+268
v=l0+300
S=Fn18914(m,b,q+8,32,v)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if S==0{p=u
goto c
}
U= *_i32(a,uint32(v))
if U==32{goto g
}
*_i32(a,uint32(v))=0
Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
Fn17929(m,9130069,411,8568410)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
B=0
Fn17930(m,57,154,B,B)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
p=u
goto c
g:if f==0{goto r
}
Y=Fn18895(m,f,l0+308)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if Y==0{p=0
goto c
}
r:if e==0{goto s
}
aa=Fn18895(m,e,l0+304)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa==0{p=0
goto c
}
s:if d==0{goto t
}
ac=Fn18895(m,d,l0+576)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac==0{p=0
goto c
}
t:if c==0{goto d
}
ae= *_i32(a,uint32(l0)+580)
if ae!=32768{goto d
}
af= *_i32(a,uint32(l0)+588)
Fn18829(m,af,9130069,426)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i64(a,uint32(l0)+588)=0
C=0
ah=Fn18914(m,c,l0+588,C,l0+592)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah==0{p=C
goto c
}
goto d
goto d
}
func Fn22567(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,D,b,v,w,n,i,d,j,k,l,o,E,F,G,H int32
var I,J,x,K,L,N,s,O,P,Q,p,e,f,g,h,y int32
var z,r,R,S,T,U,V,W,X,Y,t,Z,aa,ab,ac,ad int32
var ae,A,af,ag,B,ah,ai,aj,ak,u,al,am,an,ao,ap,C int32
var aq,ar,c int32
q=0
D=m.G0
b=D-16
m.G0=b
if l0==q{c=q
goto a
}
v=1
if l1==0{c=v
goto a
}
w= *_i32(a,uint32(l1))
if w==0{c=v
goto a
}
n=l1
i=0
d=w
j=q
k=q
l=q
o=q
g:E=int32(*_u8(a,uint32(d)))
switch E-100{case 0:goto h
default:p=i
e=j
f=k
g=l
h=o
case 16:goto i
}
d:y=n+20
z= *_i32(a,uint32(y))
if z!=0{n=y
i=p
d=z
j=e
k=f
l=g
o=h
goto g
}
if e!=0{goto j
}
if f==0{goto f
}
t=0
*_i32(a,uint32(b)+12)=t
Z=int32(*_u8(a,uint32(l0)+12))
if Z&1==t{c=t
goto a
}
aa=Fn18900(m,f,b+12)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa==0{c=t
goto a
}
ac= *_i32(a,uint32(b)+12)
if ac!=772{goto f
}
ad= *_i32(a,uint32(l0)+336)
Fn18829(m,ad,9130214,482)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
A=23
*_i32(a,uint32(l0)+340)=A
af=Fn18843(m,24517408,A,9130214,484)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(l0)+336)=af
f:if h!=0{goto k
}
l:if g==0{c=1
goto a
}
u=0
*_i32(a,uint32(b)+8)=u
al=Fn18912(m,g,b+8,u)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if al==0{c=u
goto a
}
an= *_i32(a,uint32(b)+8)
ao=Fn22571(m,l0,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
C= *_i32(a,uint32(b)+8)
if ao==0{goto m
}
Fn18829(m,C,9130214,506)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
c=1
a:m.G0=b+16
return c
e:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
Fn17929(m,9111619,s,8673306)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(b))=d
Fn17930(m,57,252,9040380,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
c=0
goto a
n:if k==0{p=i
e=j
f=n
g=l
h=o
goto d
}
s=203
goto e
c:p=i
e=j
f=k
g=l
h=o
goto d
i:N=Fn37990(m,8740807,d+1)
a=m.M
if N==0{goto n
}
goto c
h:F=int32(*_u8(a,uint32(d)+1))
if F!=105{goto c
}
G=int32(*_u8(a,uint32(d)+2))
switch G-103{case 0:goto o
default:p=i
e=j
f=k
g=l
h=o
goto d
case 12:}
L=Fn37990(m,9016886,d+3)
a=m.M
if L!=0{goto c
}
if j==0{p=i
e=n
f=k
g=l
h=o
goto d
}
s=190
goto e
o:H=int32(*_u8(a,uint32(d)+3))
if H!=101{goto c
}
I=int32(*_u8(a,uint32(d)+4))
if I!=115{goto c
}
J=int32(*_u8(a,uint32(d)+5))
if J!=116{goto c
}
x=int32(*_u8(a,uint32(d)+6))
if x!=0{goto p
}
if l==0{p=i
e=j
f=k
g=n
h=o
goto d
}
s=176
goto e
p:if x!=45{goto c
}
K=Fn37990(m,8872313,d+7)
a=m.M
if K!=0{goto c
}
if i==0{p=n
e=j
f=k
g=l
h=n
goto d
}
s=167
goto e
b:return 0
j:r=0
*_i32(a,uint32(b)+12)=r
*_i32(a,uint32(b)+8)=r
R=int32(*_u8(a,uint32(l0)+12))
if R&1==r{c=r
goto a
}
S= *_i32(a,uint32(e)+8)
if S!=0{goto q
}
r:V= *_i32(a,uint32(l0)+336)
Fn18829(m,V,9130214,472)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+336)=X
Y= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+340)=Y
goto f
q:T=Fn18914(m,e,b+12,0,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if T==0{c=r
goto a
}
goto r
k:B=0
ah=Fn18900(m,h,b+12)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah==0{c=B
goto a
}
aj= *_i32(a,uint32(b)+12)
ak= *_i32(a,uint32(l0)+332)
if aj!=ak{c=B
goto a
}
goto l
m:Fn18829(m,C,9130214,503)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
c=u
goto a
}
func Fn22757(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var ae,af,ag,k,v,w,x,y,ah,ai,aj,o,z,A,B,p int32
var c,d,b,e,C,D,q,N,ak,al,am,an,r,O,P,ao int32
var ap,aq,E,ar,as,F,at,au,G,av,aw,s,Q,R,S,H int32
var h,i,T,ax,ay,az,U,aA,aB,V,aC,aD,W,aE,aF,I int32
var X,Y,J,t,u,f,g,aG,aH,aI,aJ,Z,j,aa,l,ab int32
var ac,aK,ad,aL,aM,K,aN,aO,aP,L,n,aQ int32
ae=m.G0
af=m.G4
if ae-af<65536{goto f
}
ag=m.G0
m.G0=ag-32
k= *_i32(a,uint32(l5))
if k<0{goto g
}
if k==0{goto h
}
if l2==0{goto i
}
v=l0
w=l1
x=l2
y=k
j:ah=int32(*_u8(a,uint32(l4+y)))
ai=int32(*_u8(a,uint32(v)))
aj=ah^ai
*_u8(a,uint32(w))=uint8(aj)
o=1
z=x-o
A=w+o
B=v+o
p=(y+o)&15
if p==0{c=B
d=A
b=p
e=z
goto c
}
if x!=1{v=B
w=A
x=z
y=p
goto j
}
c=B
d=A
b=p
e=z
c:if(d|l4|c)&3!=0{goto k
}
if uint32(e)<16{t=c
u=d
f=b
g=e
goto e
}
m.T0[l6].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
ao=m.ExcPending
if ao!=0{goto d
}
if 15<uint32(b){goto a
}
ap= *_i32(a,uint32(l4+b))
aq= *_i32(a,uint32(c+b))
*_i32(a,uint32(d+b))=ap^aq
if 11<uint32(b){goto a
}
E=b+4
ar= *_i32(a,uint32(E+l4))
as= *_i32(a,uint32(c+E))
*_i32(a,uint32(d+E))=ar^as
if 7<uint32(b){goto a
}
F=b|8
at= *_i32(a,uint32(F+l4))
au= *_i32(a,uint32(c+F))
*_i32(a,uint32(d+F))=at^au
if 3<uint32(b){goto a
}
G=b+12
av= *_i32(a,uint32(l4+G))
aw= *_i32(a,uint32(c+G))
*_i32(a,uint32(d+G))=av^aw
a:s=16
Q=c+s
R=d+s
S=0
H=e-s
if uint32(H)<uint32(s){t=Q
u=R
f=S
g=H
goto e
}
h=Q
i=R
T=H
l:m.T0[l6].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
ax=m.ExcPending
if ax!=0{goto d
}
ay= *_i32(a,uint32(l4))
az= *_i32(a,uint32(h))
*_i32(a,uint32(i))=ay^az
U=4
aA= *_i32(a,uint32(l4)+4)
aB= *_i32(a,uint32(h+U))
*_i32(a,uint32(i+U))=aA^aB
V=8
aC= *_i32(a,uint32(l4)+8)
aD= *_i32(a,uint32(h+V))
*_i32(a,uint32(i+V))=aC^aD
W=12
aE= *_i32(a,uint32(l4)+12)
aF= *_i32(a,uint32(h+W))
*_i32(a,uint32(i+W))=aE^aF
I=16
X=h+I
Y=i+I
J=T-I
if 15<uint32(J){h=X
i=Y
T=J
goto l
}
t=X
u=Y
f=S
g=J
e:if g==0{n=f
goto b
}
m.T0[l6].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
aG=m.ExcPending
if aG!=0{goto d
}
if g&1!=0{goto m
}
j=f
aa=g
n:if g==1{n=j
goto b
}
l=0
o:ab=l+(u+j)
ac=l+(l4+j)
aK=int32(*_u8(a,uint32(ac)))
ad=l+(t+j)
aL=int32(*_u8(a,uint32(ad)))
aM=aK^aL
*_u8(a,uint32(ab))=uint8(aM)
K=1
aN=int32(*_u8(a,uint32(ac+K)))
aO=int32(*_u8(a,uint32(ad+K)))
aP=aN^aO
*_u8(a,uint32(ab+K))=uint8(aP)
L=l+2
if aa!=L{l=L
goto o
}
n=L+j
b: *_i32(a,uint32(l5))=n
p:aQ=m.G0
m.G0=aQ+32
return
f:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l5))= -1
goto p
h:c=l0
d=l1
b=k
e=l2
goto c
i:c=l0
d=l1
b=k
e=l2
goto c
k:if e==0{n=b
goto b
}
C=c
D=d
q=b
N=e
q:if q==0{goto r
}
s:al=int32(*_u8(a,uint32(l4+q)))
am=int32(*_u8(a,uint32(C)))
an=al^am
*_u8(a,uint32(D))=uint8(an)
r=1
O=(q+r)&15
P=N-r
if P!=0{C=C+r
D=D+r
q=O
N=P
goto q
}
n=O
goto b
r:m.T0[l6].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
ak=m.ExcPending
if ak==0{goto s
}
d:return
m:aH=int32(*_u8(a,uint32(l4+f)))
aI=int32(*_u8(a,uint32(t+f)))
aJ=aH^aI
*_u8(a,uint32(u+f))=uint8(aJ)
Z=1
j=f+Z
aa=g-Z
goto n
}
func Fn23195(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,b,D,E,e,i,F,G,H,I,c,J,j,K,L,N int32
var d,h,O,P,Q,R,S,k,T,l,n,U,o,p,V,q int32
var r,W,s,t,X,Y,Z,u,f,v,g int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,w,x,y,z int64
var A,B,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az int64
var aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int64
C=m.G0
b=C-96
m.G0=b
D=int32(*_u8(a,uint32(l0)+43))
if D==2{goto d
}
i= *_i32(a,uint32(l0)+4)
F= *_i32(a,uint32(i))
G= *_i32(a,uint32(F)+60)
m.T0[G].(func(*base.Module,int32))(m,i)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(I))
ag= *_i64(a,uint32(c))
*_i64(a,uint32(b)+48)=ag
ah= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+56)=ah
ai= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+64)=ai
aj= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+72)=aj
ak= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+80)=ak
al= *_i64(a,uint32(c)+40)
*_i64(a,uint32(b)+88)=al
J=int32(*_u8(a,uint32(l0)+43))
if J==2{d=c
goto c
}
j= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(j))
L= *_i32(a,uint32(K)+60)
m.T0[L].(func(*base.Module,int32))(m,j)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
d=c
c:w= *_i64(a,uint32(d)+88)
*_i64(a,uint32(b+40))=w
x= *_i64(a,uint32(d)+80)
*_i64(a,uint32(b+32))=x
y= *_i64(a,uint32(d)+72)
*_i64(a,uint32(b+24))=y
z= *_i64(a,uint32(d)+64)
*_i64(a,uint32(b+16))=z
A= *_i64(a,uint32(d)+56)
*_i64(a,uint32(b+8))=A
B= *_i64(a,uint32(d)+48)
*_i64(a,uint32(b))=B
h=1
am= *_i64(a,uint32(b)+48)
an= *_i64(a,uint32(b+56))
ao= *_i64(a,uint32(b- -64))
ap= *_i64(a,uint32(b+72))
aq= *_i64(a,uint32(b+80))
ar= *_i64(a,uint32(b+88))
if B^am|(A^an)|(z^ao|(y^ap))|(x^aq|(w^ar))!=0{g=h
goto a
}
O=int32(*_u8(a,uint32(b)+60))
if O==0{g=h
goto a
}
P= *_i32(a,uint32(b)+80)
Q= *_i32(a,uint32(b)+72)
R= *_i32(a,uint32(b)+64)
S= *_i32(a,uint32(b)+56)
k= *_i32(a,uint32(b)+48)
T= *_i32(a,uint32(b)+52)
l=k+T
n=S+(k+l)
U= *_i32(a,uint32(b)+60)
o=n+(U+l)
p=R+(n+o)
V= *_i32(a,uint32(b)+68)
q=p+(V+o)
r=Q+(p+q)
W= *_i32(a,uint32(b)+76)
s=r+(W+q)
t=P+(r+s)
X= *_i32(a,uint32(b)+88)
if t!=X{g=h
goto a
}
Y= *_i32(a,uint32(b)+92)
Z= *_i32(a,uint32(b)+84)
if Y!=Z+s+t{g=h
goto a
}
u=0
as= *_i64(a,uint32(l0)+52)
at= *_i64(a,uint32(b)+48)
au= *_i64(a,uint32(l0+60))
av= *_i64(a,uint32(b+56))
aw= *_i64(a,uint32(l0+68))
ax= *_i64(a,uint32(b- -64))
ay= *_i64(a,uint32(l0+76))
az= *_i64(a,uint32(b+72))
aA= *_i64(a,uint32(l0+84))
aB= *_i64(a,uint32(b+80))
aC= *_i64(a,uint32(l0+92))
aD= *_i64(a,uint32(b+88))
if as^at|(au^av)|(aw^ax|(ay^az))|(aA^aB|(aC^aD))==0{g=u
goto a
}
*_i32(a,uint32(l1))=1
f=l0+52
aE= *_i64(a,uint32(b)+88)
*_i64(a,uint32(f)+40)=aE
aF= *_i64(a,uint32(b)+80)
*_i64(a,uint32(f)+32)=aF
aG= *_i64(a,uint32(b)+72)
*_i64(a,uint32(f)+24)=aG
aH= *_i64(a,uint32(b)+64)
*_i64(a,uint32(f)+16)=aH
aI= *_i64(a,uint32(b)+56)
*_i64(a,uint32(f)+8)=aI
aJ= *_i64(a,uint32(b)+48)
*_i64(a,uint32(f))=aJ
v=int32(*_u16(a,uint32(l0)+66))
*_i32(a,uint32(l0)+36)=(v<<16|v)&130560
g=u
a:m.G0=b+96
return g
d:E= *_i32(a,uint32(l0)+32)
e= *_i32(a,uint32(E))
aa= *_i64(a,uint32(e))
*_i64(a,uint32(b)+48)=aa
ab= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+56)=ab
ac= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+64)=ac
ad= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+72)=ad
ae= *_i64(a,uint32(e)+32)
*_i64(a,uint32(b)+80)=ae
af= *_i64(a,uint32(e)+40)
*_i64(a,uint32(b)+88)=af
d=e
goto c
b:return 0
}
func Fn23415(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,bv,y,as,at,au,u,av,S,aw,ax,bw,i,ay,az,T int32
var U,V,W,f,n,j,o,z,p,H,q,A,B,c,C,aA int32
var v,aB,bx,g,aC,aD,by,aE,r,aF,D,aG,I,bz,s,X int32
var Y,Z,aa,ab,ac,aH,aI,ad,J,ae,K,af,L,N,ag,aJ int32
var t,w,ah,aK,aL,d,O,bA,bB,bC,h,aM,P,aN,bD,aO int32
var aP,ai,bE,aQ,aR,aj,bF,aS,ak,bG,aT,aU,al,bH,aV,aW int32
var am,bI,aX,an,bJ,aY,aZ,a0,ao,bK,a1,k,l,bL,bM,E int32
var bN,ap,Q,a2,aq,a3,e,ar,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bO,bd,be,bP,bf,bg,bh,bi,F,bj int32
var G,R,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,b,bu int64
x=0
bv=m.G0
y=bv-16
m.G0=y
as=int32(*_u8(a,uint32(l0)))
if as==x{goto p
}
at=l0
au=x
u=x
av=as
S=67
aw=x
q:ax=at+1
bw=int32(*_u8(a,uint32(av&255)+uint32(_consts[95])))
i=bw|au<<8
if i<=1668050785{goto r
}
if i==1668050786{az=aw
goto j
}
if i==1952807028{az=u
goto j
}
T=i
k:U=T
V=u
W=0
l:n=ax
o=U
p=u
q=W
B=S
C=V
f=n
j=o
z=p
H=q
A=B
c=C
g:switch H{case 0:goto s
case 1:goto t
default:}
by=int32(*_u8(a,uint32(f)))
aE=by
r=z
aF=j<<8
D=66
u:aG=aE&255
if aG==0{t=r
w=D
goto c
}
I=f+1
bz=int32(*_u8(a,uint32(aG)+uint32(_consts[95])))
s=aF|bz
if s==1667785074{ac=I
aH=s
aI=c
goto m
}
if s==1668050786{X=I
Y=s
Z=r
aa=D
ab=c
goto n
}
if s!=1952807028{goto v
}
X=I
Y=s
Z=r
aa=D
ab=r
n:n=X
o=Y
p=Z
q=2
B=aa
C=ab
f=n
j=o
z=p
H=q
A=B
c=C
goto g
c:if l1!=0{goto w
}
x:m.G0=y+16
return base.I32_extend8_s(w)
p:t=x
w=67
goto c
y:t=L
w=N
goto c
h:aJ=int32(*_u8(a,uint32(K)))
if aJ!=0{at=K
au=af
u=L
av=aJ
S=N
aw=ag
goto q
}
goto y
i:if J&16777215!=6909556{goto z
}
t=c
w=68
goto c
o:ad=f
J=j
ae=A
goto i
m:K=ac
af=aH
L=ac
N=66
ag=aI
goto h
A:U=ay
V=u
W=1
goto l
j:U=i
V=az
W=2
goto l
B:ay=1651273570
switch S&255-67{case 0,2:goto A
default:T=ay
goto k
}
r:if i==1651273570{goto B
}
if i!=1667785074{T=i
goto k
}
ac=ax
aH=i
aI=u
goto m
v:n=I
o=s
p=r
q=0
B=D
C=r
f=n
j=o
z=p
H=q
A=B
c=C
goto g
C:if g!=1667785074{ad=v
J=g
ae=aB
goto i
}
K=v
af=g
L=v
N=66
ag=c
goto h
D:if base.B2i32(g!=1668050786)&base.B2i32(g!=1952807028)!=0{ad=v
J=g
ae=aB
goto i
}
X=v
Y=g
Z=c
aa=A
ab=c
goto n
t:aC=int32(*_u8(a,uint32(f)))
if aC==40{goto E
}
aD=z
F:aE=aC
r=aD
aF=1819238912
D=65
goto u
s:if base.B2i32(j!=1919246700)&base.B2i32(j!=1718382433)&base.B2i32(j!=1685026146)!=0{goto o
}
if A&255!=67{goto o
}
aA=int32(*_u8(a,uint32(f)))
if aA==0{goto G
}
v=f+1
aB=69
bx=int32(*_u8(a,uint32(aA)+uint32(_consts[95])))
g=bx|j<<8
if 1668050785<g{goto D
}
if g!=1651273570{goto C
}
n=v
o=g
p=c
q=1
f=n
j=o
z=p
H=q
goto g
G:t=c
w=69
goto c
E:aD=f
goto F
z:K=ad
af=J
L=c
N=ae
ag=c
goto h
w: *_i32(a,uint32(y)+12)=0
ah=1
if 66<uint32(w&255){F=ah
goto e
}
if t==0{goto H
}
aK=int32(*_u8(a,uint32(t)))
if aK==0{F=ah
goto e
}
aL=aK
d=t
I:if 246<=uint32((aL-58)&255){goto J
}
bh=d+1
bi=int32(*_u8(a,uint32(bh)))
if bi!=0{aL=bi
d=bh
goto I
}
F=ah
e: *_u8(a,uint32(l1)+6)=uint8(F)
goto x
H:F=5
goto e
J:G=0
O=int32(*_u8(a,uint32(d)))
if O==45{goto K
}
switch O-43{case 0:goto L
default:ap=d
Q=O
bk=G
case 5:goto M
}
N:if uint32((Q-58)&255)<246{goto d
}
if Q&255==48{goto O
}
e=ap
ar=Q
P:if 10<=uint32((ar-48)&255){b=G
goto a
}
bl=base.I64_extend_i32_u(ar)&15
a4=int32(*_u8(a,uint32(e)+1))
if 9<uint32((a4-48)&255){b=bl
goto a
}
bm=bl*10+base.I64_extend_i32_u(a4)&15
a5=int32(*_u8(a,uint32(e)+2))
if 9<uint32((a5-48)&255){b=bm
goto a
}
bn=bm*10+base.I64_extend_i32_u(a5)&15
a6=int32(*_u8(a,uint32(e)+3))
if 9<uint32((a6-48)&255){b=bn
goto a
}
bo=bn*10+base.I64_extend_i32_u(a6)&15
a7=int32(*_u8(a,uint32(e)+4))
if 9<uint32((a7-48)&255){b=bo
goto a
}
bp=bo*10+base.I64_extend_i32_u(a7)&15
a8=int32(*_u8(a,uint32(e)+5))
if 9<uint32((a8-48)&255){b=bp
goto a
}
bq=bp*10+base.I64_extend_i32_u(a8)&15
a9=int32(*_u8(a,uint32(e)+6))
if 9<uint32((a9-48)&255){b=bq
goto a
}
br=bq*10+base.I64_extend_i32_u(a9)&15
ba=int32(*_u8(a,uint32(e)+7))
if 9<uint32((ba-48)&255){b=br
goto a
}
bs=br*10+base.I64_extend_i32_u(ba)&15
bb=int32(*_u8(a,uint32(e)+8))
if 9<uint32((bb-48)&255){b=bs
goto a
}
bt=bs*10+base.I64_extend_i32_u(bb)&15
bc=int32(*_u8(a,uint32(e)+9))
if 9<uint32((bc-48)&255){b=bt
goto a
}
bO=int32(*_u8(a,uint32(e)+10))
if uint32((bO-48)&255)<10{goto d
}
b=bt*10+base.I64_extend_i32_u(bc)&15
a:if 2147483647<b+bk{goto d
}
if O==45{goto Q
}
bu=b
R:bd=base.I32_wrap_i64(bu)
S: *_i32(a,uint32(y+12))=bd
d:be=254
bP= *_i32(a,uint32(y)+12)
bf=base.I32_div_s(bP,int32(4))
if be<=bf{goto T
}
bg=bf
U:F=bg+1
goto e
f:bN=int32(*_u8(a,uint32(E)))
ap=E
Q=bN
bk=R
goto N
K:E=d+1
R= -1
goto f
L:E=d+1
R=G
goto f
M:bA=int32(*_u8(a,uint32(d)+1))
if bA|32!=120{E=d
R=G
goto f
}
bB=int32(*_u8(a,uint32(d)+2))
bC=int32(*_u8(a,uint32(bB)+uint32(_consts[96])))
if bC&8==0{E=d
R=G
goto f
}
h=d
V:aM=h+1
P=int32(*_u8(a,uint32(h+2)))
if P==48{h=aM
goto V
}
aN=0
bD=int32(*_u8(a,uint32(P)+uint32(_consts[96])))
if bD&8==aN{k=aN
l=0
goto b
}
aO=1
aP=(int32(uint32(base.I32_extend8_s(P<<(uint(aO)%32)))>>7)&9+P)&15
ai=int32(*_u8(a,uint32(h+3)))
bE=int32(*_u8(a,uint32(ai)+uint32(_consts[96])))
if bE&8==0{k=aP
l=aO
goto b
}
aQ=4
aR=(int32(uint32(base.I32_extend8_s(ai<<1))>>7)&9+ai)&15|aP<<(uint(aQ)%32)
aj=int32(*_u8(a,uint32(h+aQ)))
bF=int32(*_u8(a,uint32(aj)+uint32(_consts[96])))
if bF&8==0{goto W
}
aS=(int32(uint32(base.I32_extend8_s(aj<<1))>>7)&9+aj)&15|aR<<4
ak=int32(*_u8(a,uint32(h+5)))
bG=int32(*_u8(a,uint32(ak)+uint32(_consts[96])))
if bG&8==0{k=aS
l=3
goto b
}
aT=4
aU=(int32(uint32(base.I32_extend8_s(ak<<1))>>7)&9+ak)&15|aS<<(uint(aT)%32)
al=int32(*_u8(a,uint32(h+6)))
bH=int32(*_u8(a,uint32(al)+uint32(_consts[96])))
if bH&8==0{k=aU
l=aT
goto b
}
aV=7
aW=(int32(uint32(base.I32_extend8_s(al<<1))>>(uint(aV)%32))&9+al)&15|aU<<4
am=int32(*_u8(a,uint32(h+aV)))
bI=int32(*_u8(a,uint32(am)+uint32(_consts[96])))
if bI&8==0{goto X
}
aX=(int32(uint32(base.I32_extend8_s(am<<1))>>7)&9+am)&15|aW<<4
bj=8
an=int32(*_u8(a,uint32(h+bj)))
bJ=int32(*_u8(a,uint32(an)+uint32(_consts[96])))
if bJ&bj==0{k=aX
l=6
goto b
}
aY=7
aZ=9
a0=(int32(uint32(base.I32_extend8_s(an<<1))>>(uint(aY)%32))&aZ+an)&15|aX<<4
ao=int32(*_u8(a,uint32(h+aZ)))
bK=int32(*_u8(a,uint32(ao)+uint32(_consts[96])))
if bK&8==0{k=a0
l=aY
goto b
}
a1=a0<<4
if a1<0{goto d
}
k=a1|(int32(uint32(base.I32_extend8_s(ao<<1))>>7)&9+ao)&15
l=8
b:bL=int32(*_u8(a,uint32(aM+l+1)))
bM=int32(*_u8(a,uint32(bL)+uint32(_consts[96])))
if bM&8==0{bd=k
goto S
}
goto d
W:k=aR
l=2
goto b
X:k=aW
l=5
goto b
O:a2=ap
Y:aq=a2+1
a3=int32(*_u8(a,uint32(aq)))
if a3==48{a2=aq
goto Y
}
e=aq
ar=a3
goto P
Q:bu=0-b
goto R
T:bg=be
goto U
}
func Fn23439(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,ab,ac,A,ad,ae,af,h,E,i,F,j,c,ag,G int32
var B,ah,k,l,n,H,I,ai,J,K,L,aj,o,N,p,d int32
var ak,O,C,al,q,r,s,P,Q,am,R,S,T,an,t,u int32
var U,v,e,ao,V,D,ap,w,x,y,W,X,aq,Y,Z,aa int32
var ar,z int32
var f int64
g= *_i32(a,uint32(l0))
if l1==0{goto g
}
ac= *_i32(a,uint32(l1))
A=Fn23563(m,l0,l1,1,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if A!=0{goto h
}
Fn23321(m,g,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return 0
e:i=E*48+h-40
if l3==0{goto f
}
F= *_i32(a,uint32(l3))
if F==0{goto f
}
j= *_i32(a,uint32(l3)+4)
c=Fn22872(m,g,base.I64_extend_i32_u(j)+1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if c==0{goto b
}
if j!=0{goto i
}
j:G=0
*_u8(a,uint32(j+c))=uint8(G)
B=int32(*_u8(a,uint32(c)))
ah=int32(*_i8(a,uint32(B)+uint32(_consts[96])))
if G<=ah{goto b
}
if B==91{goto k
}
k=B
l:l=c
n=1
m:H=int32(*_u8(a,uint32(n+c)))
if k==H{goto n
}
J=n
K=H
o: *_u8(a,uint32(l))=uint8(K)
L=1
l=l+L
n=J+L
goto m
p:f=0
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=4294967297
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+48)=f
*_i32(a,uint32(b)+24)= -1
h=b
E=1
goto e
g:b=Fn22872(m,g,56)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if b!=0{goto p
}
return 0
a:return 0
h:ae= *_i32(a,uint32(A))
h=A
E=ae
goto e
f:u=0
if l2==u{z=u
goto c
}
U= *_i32(a,uint32(l2))
if U==0{z=u
goto c
}
v= *_i32(a,uint32(l2)+4)
e=Fn22872(m,g,base.I64_extend_i32_u(v)+1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if e==0{z=u
goto c
}
if v!=0{goto q
}
r:V=0
*_u8(a,uint32(v+e))=uint8(V)
D=int32(*_u8(a,uint32(e)))
ap=int32(*_i8(a,uint32(D)+uint32(_consts[96])))
if ap<V{goto s
}
t:z=e
c: *_i32(a,uint32(i)+44)=0
*_i32(a,uint32(i))=z
return h
b: *_i32(a,uint32(i))=c
o=0
if l2==o{t=o
goto d
}
N= *_i32(a,uint32(l2))
if N==0{t=o
goto d
}
p= *_i32(a,uint32(l2)+4)
d=Fn22872(m,g,base.I64_extend_i32_u(p)+1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if d==0{t=o
goto d
}
if p!=0{goto u
}
v:O=0
*_u8(a,uint32(p+d))=uint8(O)
C=int32(*_u8(a,uint32(d)))
al=int32(*_i8(a,uint32(C)+uint32(_consts[96])))
if al<O{goto w
}
x:t=d
d: *_i32(a,uint32(i)+44)=t
return h
i:base.MemoryCopy(m,c,F,j)
goto j
k:k=93
goto l
y:aj=0
*_u8(a,uint32(l))=uint8(aj)
goto b
n:I=n+1
ai=int32(*_u8(a,uint32(c+I)))
if ai!=k{goto y
}
J=I
K=k
goto o
u:base.MemoryCopy(m,d,N,p)
goto v
w:if C==91{goto z
}
q=C
A:r=d
s=1
B:P=int32(*_u8(a,uint32(s+d)))
if q==P{goto C
}
R=s
S=P
D: *_u8(a,uint32(r))=uint8(S)
T=1
r=r+T
s=R+T
goto B
z:q=93
goto A
E:an=0
*_u8(a,uint32(r))=uint8(an)
goto x
C:Q=s+1
am=int32(*_u8(a,uint32(d+Q)))
if am!=q{goto E
}
R=Q
S=q
goto D
q:base.MemoryCopy(m,e,U,v)
goto r
s:if D==91{goto F
}
w=D
G:x=e
y=1
H:W=int32(*_u8(a,uint32(y+e)))
if w==W{goto I
}
Y=y
Z=W
J: *_u8(a,uint32(x))=uint8(Z)
aa=1
x=x+aa
y=Y+aa
goto H
F:w=93
goto G
K:ar=0
*_u8(a,uint32(x))=uint8(ar)
goto t
I:X=y+1
aq=int32(*_u8(a,uint32(e+X)))
if aq!=w{goto K
}
Y=X
Z=w
goto J
}
func Fn23687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,S,b,j,T,U,V,d,k,e,c,u,W,X,v,w int32
var Y,Z,x,y,l,h,z,aa,A,n,o,p,B,ab,ac,C int32
var D,E,ad,ae,F,af,ag,i,G,H,I,J,K,ah,ai,aj int32
var L,ak,q,r,N,al,am,an,ao,ap,aq,ar,O,P,as,Q int32
var at,R,au,av,f,g int32
var s int64
_=ap
t=0
S=m.G0
b=S-48
m.G0=b
j= *_i32(a,uint32(l0))
T= *_i32(a,uint32(l2))
if t<T{goto j
}
R=b
k:au=Fn23696(m,j,l1,l2,l3)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
f=au
g=R
b:m.G0=g+48
return f
j:U= *_i32(a,uint32(l1)+20)
V= *_i32(a,uint32(U))
d=l2+8
k=t
l:e= *_i32(a,uint32(d))
if e==0{goto c
}
c=e
m:u= *_i32(a,uint32(c)+4)
if u&532480==0{goto f
}
if u&524288!=0{goto n
}
X=int32(*_u8(a,uint32(c)))
if X!=114{goto f
}
v=c+12
o:w= *_i32(a,uint32(v))
if w!=0{c=w
goto m
}
c:Q=k+1
at= *_i32(a,uint32(l2))
if Q<at{d=d+16
k=Q
goto l
}
R=b
goto k
p:Y=int32(*_u8(a,uint32(l3)))
if Y!=71{goto q
}
r:ad=Fn23570(m,c,b+12,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto s
}
F= *_i32(a,uint32(b)+12)
if 4294901760<uint32(F-65536){J=F
goto g
}
*_i32(a,uint32(b)+8)=V
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=k+1
Fn22913(m,j,9101719,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(j))
i=c
t:G= *_i32(a,uint32(i)+4)
if G&3==0{goto u
}
v:I= *_i32(a,uint32(i)+12)
if I!=0{i=I
goto t
}
f=1
g=b
goto b
f:goto p
n:W= *_i32(a,uint32(c)+20)
v=W+8
goto o
s:ah=0
*_u16(a,uint32(d)+12)=uint16(ah)
ai=Fn23490(m,l0,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto w
}
L= *_i32(a,uint32(l1)+20)
ak= *_i32(a,uint32(L))
if ak<=0{goto c
}
q=8
r=0
N=L
x:al= *_i32(a,uint32(q+N))
am=Fn23652(m,0,e,al,-1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto y
}
z:O=r+1
P= *_i32(a,uint32(l1)+20)
as= *_i32(a,uint32(P))
if O<as{q=q+16
r=O
N=P
goto x
}
goto c
A:K=1
if G&1073741824!=0{f=K
g=b
goto b
}
*_i32(a,uint32(ag)+68)=H
f=K
g=b
goto b
g: *_u16(a,uint32(d)+12)=uint16(J)
goto c
q:Z=int32(*_u8(a,uint32(c)))
if Z!=60{goto e
}
x= *_i32(a,uint32(l1)+20)
y= *_i32(a,uint32(x))
if y<=0{goto e
}
l= *_i32(a,uint32(c)+8)
h=0
B:z=x+8+h<<4
aa=int32(*_u8(a,uint32(z)+9))
if aa&3!=0{goto d
}
A= *_i32(a,uint32(z)+4)
if A==0{goto C
}
if l==0{goto d
}
n=A
o=l
D:p=int32(*_u8(a,uint32(n)))
B=int32(*_u8(a,uint32(o)))
if p==B{goto E
}
ab=int32(*_u8(a,uint32(p)+uint32(_consts[95])))
ac=int32(*_u8(a,uint32(B)+uint32(_consts[95])))
if ab!=ac{goto d
}
F:C=1
n=n+C
o=o+C
goto D
e: *_i32(a,uint32(b)+12)=0
goto r
d:E=h+1
if E!=y{h=E
goto B
}
goto e
h:D=h+1
*_i32(a,uint32(b)+12)=D
J=D
goto g
C:if l==0{goto h
}
goto d
E:if p!=0{goto F
}
goto h
a:return 0
u:H= *_i32(a,uint32(i)+36)
if 0<H{goto A
}
goto v
w:f=1
g=b
goto b
y:ao= *_i32(a,uint32(l1)+60)
if ao!=0{goto G
}
i:ar=r+1
*_u16(a,uint32(d)+12)=uint16(ar)
goto z
G:s=0
*_i64(a,uint32(b)+16)=s
*_i64(a,uint32(b)+32)=s
*_i64(a,uint32(b)+24)=s
*_i32(a,uint32(b)+40)=l1
*_i32(a,uint32(b)+20)=15671
ap=Fn23462(m,b+16,e)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto i
goto i
}
func Fn23906(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cw,b,cx,cy,cz,cA,i,cB,cC,cD,T,cE,U,V,cF,W int32
var I,X,Y,Z,aa,ab,cG,cH,cI,cJ,cK,J,cL,ac,ad,cM int32
var j,cN,cO,cP,ae,cQ,af,ag,cR,ah,K,ai,aj,ak,al,am int32
var cS,cT,cU,cV,cW,L,cX,an,ao,cY,N,ap,cZ,c,c0,c1 int32
var aq,ar,c2,c3,as,at,w,au,c4,c5,c6,av,aw,c7,ax,ay int32
var c8,az,c9,da,db,dc,dd,aA,aB,de,aC,df,C,D,dg,d int32
var dh,di,aD,aE,dj,dk,aF,aG,x,aH,dl,dm,dn,aI,aJ,do int32
var aK,aL,dp,aM,dq,dr,ds,dt,du,aN,aO,dv,aP,E,aQ,aR int32
var aS,dw,dx,O,aT,dy,e,dz,dA,aU,aV,dB,dC,aW,aX,y int32
var aY,dD,dE,dF,aZ,a0,dG,a1,a2,dH,a3,dI,dJ,dK,dL,dM int32
var a4,a5,dN,a6,a7,a8,P,dO,f,dP,dQ,a9,ba,dR,dS,bb int32
var bc,z,bd,dT,dU,dV,be,bf,dW,bg,bh,dX,bi,dY,dZ,d0 int32
var d1,d2,bj,bk,d3,d4,bl,F,G,d5,g,d6,d7,bm,bn,d8 int32
var d9,bo,bp,A,bq,ea,eb,ec,br,bs,ed,bt,bu,ee,bv,ef int32
var eg,eh,ei,ej,bw,bx,ek,by,H,bz,bA,bB,el,em,Q,bC int32
var en,h,eo,ep,bD,bE,eq,er,bF,bG,B,bH,es,et,eu,bI int32
var bJ,ev,bK,bL,ew,bM,ex,ey,ez,eA,eB,bN,bO,eC,bP,bQ int32
var bR,bS,bT,bU,k,eD,eE,eF,bV,eG,bW,bX,eH,bY,R,bZ int32
var b0,b1,b2,b3,eI,eJ,eK,eL,eM,S,eN,b4,b5,eO,b6,eP int32
var eQ,eR int32
var b7,n,b8,eS,eT,b9,o,ca,eU,eV,l,eW,p,cb,cc,q int64
var cd,ce,cf,r,cg,ch,ci,cj,s,ck,cl,t,cm,cn,co,u int64
var cp,cq,cr,cs,ct,cu,v,cv,eX,eY,eZ int64
var e0,e1,e2,e3,e4,e5,e6 float64
cw=m.G0
b=cw-160
m.G0=b
cx=Fn23898(m,l0,1,l2,b+112)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx!=0{goto h
}
cz=Fn23898(m,l0,1,l2+4,b- -64)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz!=0{goto h
}
i=b+112
cB=int32(*_u8(a,uint32(i)+41))
if cB!=0{goto i
}
cC=int32(*_u8(a,uint32(i)+40))
if cC==0{goto l
}
b7= *_i64(a,uint32(i))
if 464269060800000<=uint64(b7){goto m
}
b8=base.I64_div_u_s(b7+43200000,int64(86400000))
T=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(b8),float64(32044.75)),float64(36524.25)))
cE=base.I32_div_s(T+48,int32(-4))
U=base.I32_wrap_i64(b8)+T+cE+1498
V=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(U),float64(-122.1)),float64(365.25)))
cF=base.I32_div_u_s(V&32767*36525,int32(100))
W=U-cF
I=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(W),float64(30.6001)))
if I<14{goto n
}
X= -13
o:Y=X+I
*_i32(a,uint32(i)+12)=Y
*_i32(a,uint32(i)+16)=W-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(I),float64(30.6001)))
if 2<Y{goto p
}
Z= -4715
q:aa=Z+V
ab=8
r:cG=1
*_u8(a,uint32(i)+41)=uint8(cG)
*_i32(a,uint32(i+ab))=aa
i:cH=int32(*_u8(a,uint32(i)+42))
if cH==0{goto s
}
t:j=b- -64
cN=int32(*_u8(a,uint32(j)+41))
if cN!=0{goto j
}
cO=int32(*_u8(a,uint32(j)+40))
if cO==0{goto u
}
b9= *_i64(a,uint32(j))
if 464269060800000<=uint64(b9){goto v
}
ca=base.I64_div_u_s(b9+43200000,int64(86400000))
ae=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(ca),float64(32044.75)),float64(36524.25)))
cQ=base.I32_div_s(ae+48,int32(-4))
af=base.I32_wrap_i64(ca)+ae+cQ+1498
ag=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(af),float64(-122.1)),float64(365.25)))
cR=base.I32_div_u_s(ag&32767*36525,int32(100))
ah=af-cR
K=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(ah),float64(30.6001)))
if K<14{goto w
}
ai= -13
x:aj=ai+K
*_i32(a,uint32(j)+12)=aj
*_i32(a,uint32(j)+16)=ah-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(K),float64(30.6001)))
if 2<aj{goto y
}
ak= -4715
z:al=ak+ag
am=8
A:cS=1
*_u8(a,uint32(j)+41)=uint8(cS)
*_i32(a,uint32(j+am))=al
j:cT=int32(*_u8(a,uint32(j)+42))
if cT==0{goto B
}
C:l= *_i64(a,uint32(b)+112)
eW= *_i64(a,uint32(b)+64)
if eW<=l{goto D
}
a8= *_i32(a,uint32(b)+72)
P= *_i32(a,uint32(b)+120)
if a8!=P{goto E
}
F:d4= *_i32(a,uint32(b)+76)
bl= *_i32(a,uint32(b)+124)
F=d4-bl
if F<0{goto G
}
G=F
H:if G!=0{goto I
}
J:by=a8-P+F>>31
co= *_i64(a,uint32(b)+64)
if co<l{goto K
}
bP=G
bQ=by
cs=co
L:bR=bP
bS=bQ
ct=cs-l
bT=45
M:bU=0
*_u16(a,uint32(b)+153)=uint16(bU)
*_i32(a,uint32(b)+140)=bU
*_i64(a,uint32(b)+112)=ct+148699540800000
k=b+112
eD=int32(*_u8(a,uint32(k)+41))
if eD!=0{goto k
}
eE=int32(*_u8(a,uint32(k)+40))
if eE==0{goto N
}
cu= *_i64(a,uint32(k))
if 464269060800000<=uint64(cu){goto O
}
cv=base.I64_div_u_s(cu+43200000,int64(86400000))
bV=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(cv),float64(32044.75)),float64(36524.25)))
eG=base.I32_div_s(bV+48,int32(-4))
bW=base.I32_wrap_i64(cv)+bV+eG+1498
bX=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(bW),float64(-122.1)),float64(365.25)))
eH=base.I32_div_u_s(bX&32767*36525,int32(100))
bY=bW-eH
R=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(bY),float64(30.6001)))
if R<14{goto P
}
bZ= -13
Q:b0=bZ+R
*_i32(a,uint32(k)+12)=b0
*_i32(a,uint32(k)+16)=bY-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(R),float64(30.6001)))
if 2<b0{goto R
}
b1= -4715
S:b2=b1+bX
b3=8
T:eI=1
*_u8(a,uint32(k)+41)=uint8(eI)
*_i32(a,uint32(k+b3))=b2
k:eJ=int32(*_u8(a,uint32(k)+42))
if eJ==0{goto U
}
V:eZ= *_i64(a,uint32(b)+132)
*_i64(a,uint32(b+16))=eZ
e6= *_f64(a,uint32(b)+144)
*_f64(a,uint32(b+24))=e6
b6=0
*_u16(a,uint32(b)+60)=uint16(b6)
*_i32(a,uint32(b)+56)=b6
*_i64(a,uint32(b)+48)=429496729600
*_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b))=bT
*_i32(a,uint32(b)+4)=bS
*_i32(a,uint32(b)+8)=bR
eP= *_i32(a,uint32(b)+128)
*_i32(a,uint32(b)+12)=eP-1
Fn22868(m,b+40,8868923,b)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
Fn23791(m,l0,b+40)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
h:m.G0=b+160
return
a:return
l: *_i64(a,uint32(i)+8)=4294969296
aa=1
ab=16
goto r
m:n=0
*_i64(a,uint32(i)+40)=n
*_i64(a,uint32(i)+32)=n
*_i64(a,uint32(i)+24)=n
*_i64(a,uint32(i)+16)=n
*_i64(a,uint32(i)+8)=n
*_i64(a,uint32(i))=n
cD=2
*_u8(a,uint32(i)+44)=uint8(cD)
goto i
n:X= -1
goto o
p:Z= -4716
goto q
s:Fn23899(m,i)
a=m.M
cI=1
*_u8(a,uint32(i)+42)=uint8(cI)
cJ=int32(*_u8(a,uint32(i)+44))
cK=cJ&254
*_u8(a,uint32(i)+44)=uint8(cK)
eS= *_i64(a,uint32(i))
eT=base.I64_rem_s(eS+43200000,int64(86400000))
J=base.I32_wrap_i64(eT)
cL=base.I32_div_s(J,int32(3600000))
*_i32(a,uint32(i)+20)=cL
ac=60000
ad=base.I32_div_s(J,ac)
cM=base.I32_rem_s(base.I32_extend16_s(ad),int32(60))
*_i32(a,uint32(i)+24)=cM
*_f64(a,uint32(i)+32)=base.F64_div(base.F64_convert_i32_s(J-ad*ac),float64(1000))
goto t
u: *_i64(a,uint32(j)+8)=4294969296
al=1
am=16
goto A
v:o=0
*_i64(a,uint32(j)+40)=o
*_i64(a,uint32(j)+32)=o
*_i64(a,uint32(j)+24)=o
*_i64(a,uint32(j)+16)=o
*_i64(a,uint32(j)+8)=o
*_i64(a,uint32(j))=o
cP=2
*_u8(a,uint32(j)+44)=uint8(cP)
goto j
w:ai= -1
goto x
y:ak= -4716
goto z
B:Fn23899(m,j)
a=m.M
cU=1
*_u8(a,uint32(j)+42)=uint8(cU)
cV=int32(*_u8(a,uint32(j)+44))
cW=cV&254
*_u8(a,uint32(j)+44)=uint8(cW)
eU= *_i64(a,uint32(j))
eV=base.I64_rem_s(eU+43200000,int64(86400000))
L=base.I32_wrap_i64(eV)
cX=base.I32_div_s(L,int32(3600000))
*_i32(a,uint32(j)+20)=cX
an=60000
ao=base.I32_div_s(L,an)
cY=base.I32_rem_s(base.I32_extend16_s(ao),int32(60))
*_i32(a,uint32(j)+24)=cY
*_f64(a,uint32(j)+32)=base.F64_div(base.F64_convert_i32_s(L-ao*an),float64(1000))
goto C
D:N= *_i32(a,uint32(b)+120)
ap= *_i32(a,uint32(b)+72)
if N!=ap{goto W
}
X:aC= *_i32(a,uint32(b)+124)
df= *_i32(a,uint32(b)+76)
C=aC-df
if C<0{goto Y
}
D=C
Z:if D!=0{goto aa
}
ab:aP=N-ap+C>>31
cf= *_i64(a,uint32(b)+64)
if l<cf{goto ac
}
a6=D
a7=aP
cj=cf
ad:bR=a6
bS=a7
ct=l-cj
bT=43
goto M
W:cZ=0
*_u8(a,uint32(b)+104)=uint8(cZ)
*_i32(a,uint32(b)+72)=N
c=b- -64
c0=int32(*_u8(a,uint32(c)+40))
if c0!=0{goto b
}
c1=int32(*_u8(a,uint32(c)+41))
if c1==0{goto ae
}
ar= *_i32(a,uint32(c)+8)
if uint32(ar-10000)<4294952583{goto af
}
c2= *_i32(a,uint32(c)+16)
c3= *_i32(a,uint32(c)+12)
as=ar
at=c2
w=c3
ag:au=int32(*_u8(a,uint32(c)+44))
if au&1==0{goto ah
}
af:p=0
*_i64(a,uint32(c)+40)=p
*_i64(a,uint32(c)+32)=p
*_i64(a,uint32(c)+24)=p
*_i64(a,uint32(c)+16)=p
*_i64(a,uint32(c)+8)=p
*_i64(a,uint32(c))=p
c4=2
*_u8(a,uint32(c)+44)=uint8(c4)
ai:goto X
b:goto ai
ah:c5=1
*_u8(a,uint32(c)+40)=uint8(c5)
c6=base.B2i32(w<3)
if w<3{goto aj
}
av=w
ak:aw=306001
c7=base.I32_div_s(av*aw+aw,int32(10000))
ax=as-c6
ay=100
c8=base.I32_div_u_s(ax*36525+172251900,ay)
az=(ax+4800)&65535
c9=base.I32_div_u_s(az,ay)
da=base.I32_div_u_s(az,int32(400))
cb=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(at+c7+c8-c9+da+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(c))=cb
db=int32(*_u8(a,uint32(c)+42))
if db==0{goto b
}
dc= *_i32(a,uint32(c)+24)
dd= *_i32(a,uint32(c)+20)
e0= *_f64(a,uint32(c)+32)
cc=base.I64_extend_i32_s(dc*60000+dd*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e0,float64(1000)),float64(0.5)))+cb)
*_i64(a,uint32(c))=cc
aA= *_i32(a,uint32(c)+28)
if aA==0{goto b
}
aB=0
*_u16(a,uint32(c)+41)=uint16(aB)
*_i32(a,uint32(c)+28)=aB
de=au&230|8
*_u8(a,uint32(c)+44)=uint8(de)
*_i64(a,uint32(c))=cc-base.I64_extend_i32_s(aA*60000)
goto b
ae:aq=1
as=2000
at=aq
w=aq
goto ag
aj:av=w+12
goto ak
Y:D=C+12
goto Z
aa:dg=0
*_u8(a,uint32(b)+104)=uint8(dg)
*_i32(a,uint32(b)+76)=aC
d=b- -64
dh=int32(*_u8(a,uint32(d)+40))
if dh!=0{goto c
}
di=int32(*_u8(a,uint32(d)+41))
if di==0{goto al
}
aE= *_i32(a,uint32(d)+8)
if uint32(aE-10000)<4294952583{goto am
}
dj= *_i32(a,uint32(d)+16)
dk= *_i32(a,uint32(d)+12)
aF=aE
aG=dj
x=dk
an:aH=int32(*_u8(a,uint32(d)+44))
if aH&1==0{goto ao
}
am:q=0
*_i64(a,uint32(d)+40)=q
*_i64(a,uint32(d)+32)=q
*_i64(a,uint32(d)+24)=q
*_i64(a,uint32(d)+16)=q
*_i64(a,uint32(d)+8)=q
*_i64(a,uint32(d))=q
dl=2
*_u8(a,uint32(d)+44)=uint8(dl)
ap:goto ab
c:goto ap
ao:dm=1
*_u8(a,uint32(d)+40)=uint8(dm)
dn=base.B2i32(x<3)
if x<3{goto aq
}
aI=x
ar:aJ=306001
do=base.I32_div_s(aI*aJ+aJ,int32(10000))
aK=aF-dn
aL=100
dp=base.I32_div_u_s(aK*36525+172251900,aL)
aM=(aK+4800)&65535
dq=base.I32_div_u_s(aM,aL)
dr=base.I32_div_u_s(aM,int32(400))
cd=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(aG+do+dp-dq+dr+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(d))=cd
ds=int32(*_u8(a,uint32(d)+42))
if ds==0{goto c
}
dt= *_i32(a,uint32(d)+24)
du= *_i32(a,uint32(d)+20)
e1= *_f64(a,uint32(d)+32)
ce=base.I64_extend_i32_s(dt*60000+du*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e1,float64(1000)),float64(0.5)))+cd)
*_i64(a,uint32(d))=ce
aN= *_i32(a,uint32(d)+28)
if aN==0{goto c
}
aO=0
*_u16(a,uint32(d)+41)=uint16(aO)
*_i32(a,uint32(d)+28)=aO
dv=aH&230|8
*_u8(a,uint32(d)+44)=uint8(dv)
*_i64(a,uint32(d))=ce-base.I64_extend_i32_s(aN*60000)
goto c
al:aD=1
aF=2000
aG=aD
x=aD
goto an
aq:aI=x+12
goto ar
ac:E=D
aQ=aP
as:aR= *_i32(a,uint32(b)+76)
aS=1
*_i32(a,uint32(b)+76)=aR-aS
if aR<=aS{goto at
}
au:dx=base.B2i32(E<=0)
if E<=0{goto av
}
O=E-1
aw:aT=aQ-dx
dy=0
*_u8(a,uint32(b)+104)=uint8(dy)
e=b- -64
dz=int32(*_u8(a,uint32(e)+40))
if dz!=0{goto d
}
dA=int32(*_u8(a,uint32(e)+41))
if dA==0{goto ax
}
aV= *_i32(a,uint32(e)+8)
if uint32(aV-10000)<4294952583{goto ay
}
dB= *_i32(a,uint32(e)+16)
dC= *_i32(a,uint32(e)+12)
aW=aV
aX=dB
y=dC
az:aY=int32(*_u8(a,uint32(e)+44))
if aY&1==0{goto aA
}
ay:r=0
*_i64(a,uint32(e)+40)=r
*_i64(a,uint32(e)+32)=r
*_i64(a,uint32(e)+24)=r
*_i64(a,uint32(e)+16)=r
*_i64(a,uint32(e)+8)=r
*_i64(a,uint32(e))=r
dD=2
*_u8(a,uint32(e)+44)=uint8(dD)
aB:ci= *_i64(a,uint32(b)+64)
if l<ci{E=O
aQ=aT
goto as
}
a6=O
a7=aT
cj=ci
goto ad
at: *_i32(a,uint32(b)+76)=12
dw= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=dw-1
goto au
av:O=11
goto aw
d:goto aB
aA:dE=1
*_u8(a,uint32(e)+40)=uint8(dE)
dF=base.B2i32(y<3)
if y<3{goto aC
}
aZ=y
aD:a0=306001
dG=base.I32_div_s(aZ*a0+a0,int32(10000))
a1=aW-dF
a2=100
dH=base.I32_div_u_s(a1*36525+172251900,a2)
a3=(a1+4800)&65535
dI=base.I32_div_u_s(a3,a2)
dJ=base.I32_div_u_s(a3,int32(400))
cg=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(aX+dG+dH-dI+dJ+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(e))=cg
dK=int32(*_u8(a,uint32(e)+42))
if dK==0{goto d
}
dL= *_i32(a,uint32(e)+24)
dM= *_i32(a,uint32(e)+20)
e2= *_f64(a,uint32(e)+32)
ch=base.I64_extend_i32_s(dL*60000+dM*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e2,float64(1000)),float64(0.5)))+cg)
*_i64(a,uint32(e))=ch
a4= *_i32(a,uint32(e)+28)
if a4==0{goto d
}
a5=0
*_u16(a,uint32(e)+41)=uint16(a5)
*_i32(a,uint32(e)+28)=a5
dN=aY&230|8
*_u8(a,uint32(e)+44)=uint8(dN)
*_i64(a,uint32(e))=ch-base.I64_extend_i32_s(a4*60000)
goto d
ax:aU=1
aW=2000
aX=aU
y=aU
goto az
aC:aZ=y+12
goto aD
E:dO=0
*_u8(a,uint32(b)+104)=uint8(dO)
*_i32(a,uint32(b)+72)=P
f=b- -64
dP=int32(*_u8(a,uint32(f)+40))
if dP!=0{goto e
}
dQ=int32(*_u8(a,uint32(f)+41))
if dQ==0{goto aE
}
ba= *_i32(a,uint32(f)+8)
if uint32(ba-10000)<4294952583{goto aF
}
dR= *_i32(a,uint32(f)+16)
dS= *_i32(a,uint32(f)+12)
bb=ba
bc=dR
z=dS
aG:bd=int32(*_u8(a,uint32(f)+44))
if bd&1==0{goto aH
}
aF:s=0
*_i64(a,uint32(f)+40)=s
*_i64(a,uint32(f)+32)=s
*_i64(a,uint32(f)+24)=s
*_i64(a,uint32(f)+16)=s
*_i64(a,uint32(f)+8)=s
*_i64(a,uint32(f))=s
dT=2
*_u8(a,uint32(f)+44)=uint8(dT)
aI:goto F
e:goto aI
aH:dU=1
*_u8(a,uint32(f)+40)=uint8(dU)
dV=base.B2i32(z<3)
if z<3{goto aJ
}
be=z
aK:bf=306001
dW=base.I32_div_s(be*bf+bf,int32(10000))
bg=bb-dV
bh=100
dX=base.I32_div_u_s(bg*36525+172251900,bh)
bi=(bg+4800)&65535
dY=base.I32_div_u_s(bi,bh)
dZ=base.I32_div_u_s(bi,int32(400))
ck=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bc+dW+dX-dY+dZ+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(f))=ck
d0=int32(*_u8(a,uint32(f)+42))
if d0==0{goto e
}
d1= *_i32(a,uint32(f)+24)
d2= *_i32(a,uint32(f)+20)
e3= *_f64(a,uint32(f)+32)
cl=base.I64_extend_i32_s(d1*60000+d2*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e3,float64(1000)),float64(0.5)))+ck)
*_i64(a,uint32(f))=cl
bj= *_i32(a,uint32(f)+28)
if bj==0{goto e
}
bk=0
*_u16(a,uint32(f)+41)=uint16(bk)
*_i32(a,uint32(f)+28)=bk
d3=bd&230|8
*_u8(a,uint32(f)+44)=uint8(d3)
*_i64(a,uint32(f))=cl-base.I64_extend_i32_s(bj*60000)
goto e
aE:a9=1
bb=2000
bc=a9
z=a9
goto aG
aJ:be=z+12
goto aK
G:G=F+12
goto H
I:d5=0
*_u8(a,uint32(b)+104)=uint8(d5)
*_i32(a,uint32(b)+76)=bl
g=b- -64
d6=int32(*_u8(a,uint32(g)+40))
if d6!=0{goto f
}
d7=int32(*_u8(a,uint32(g)+41))
if d7==0{goto aL
}
bn= *_i32(a,uint32(g)+8)
if uint32(bn-10000)<4294952583{goto aM
}
d8= *_i32(a,uint32(g)+16)
d9= *_i32(a,uint32(g)+12)
bo=bn
bp=d8
A=d9
aN:bq=int32(*_u8(a,uint32(g)+44))
if bq&1==0{goto aO
}
aM:t=0
*_i64(a,uint32(g)+40)=t
*_i64(a,uint32(g)+32)=t
*_i64(a,uint32(g)+24)=t
*_i64(a,uint32(g)+16)=t
*_i64(a,uint32(g)+8)=t
*_i64(a,uint32(g))=t
ea=2
*_u8(a,uint32(g)+44)=uint8(ea)
aP:goto J
f:goto aP
aO:eb=1
*_u8(a,uint32(g)+40)=uint8(eb)
ec=base.B2i32(A<3)
if A<3{goto aQ
}
br=A
aR:bs=306001
ed=base.I32_div_s(br*bs+bs,int32(10000))
bt=bo-ec
bu=100
ee=base.I32_div_u_s(bt*36525+172251900,bu)
bv=(bt+4800)&65535
ef=base.I32_div_u_s(bv,bu)
eg=base.I32_div_u_s(bv,int32(400))
cm=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bp+ed+ee-ef+eg+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(g))=cm
eh=int32(*_u8(a,uint32(g)+42))
if eh==0{goto f
}
ei= *_i32(a,uint32(g)+24)
ej= *_i32(a,uint32(g)+20)
e4= *_f64(a,uint32(g)+32)
cn=base.I64_extend_i32_s(ei*60000+ej*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e4,float64(1000)),float64(0.5)))+cm)
*_i64(a,uint32(g))=cn
bw= *_i32(a,uint32(g)+28)
if bw==0{goto f
}
bx=0
*_u16(a,uint32(g)+41)=uint16(bx)
*_i32(a,uint32(g)+28)=bx
ek=bq&230|8
*_u8(a,uint32(g)+44)=uint8(ek)
*_i64(a,uint32(g))=cn-base.I64_extend_i32_s(bw*60000)
goto f
aL:bm=1
bo=2000
bp=bm
A=bm
goto aN
aQ:br=A+12
goto aR
K:H=G
bz=by
aS:bA= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=bA+1
if 12<=bA{goto aT
}
aU:em=base.B2i32(H<=0)
if H<=0{goto aV
}
Q=H-1
aW:bC=bz-em
en=0
*_u8(a,uint32(b)+104)=uint8(en)
h=b- -64
eo=int32(*_u8(a,uint32(h)+40))
if eo!=0{goto g
}
ep=int32(*_u8(a,uint32(h)+41))
if ep==0{goto aX
}
bE= *_i32(a,uint32(h)+8)
if uint32(bE-10000)<4294952583{goto aY
}
eq= *_i32(a,uint32(h)+16)
er= *_i32(a,uint32(h)+12)
bF=bE
bG=eq
B=er
aZ:bH=int32(*_u8(a,uint32(h)+44))
if bH&1==0{goto a0
}
aY:u=0
*_i64(a,uint32(h)+40)=u
*_i64(a,uint32(h)+32)=u
*_i64(a,uint32(h)+24)=u
*_i64(a,uint32(h)+16)=u
*_i64(a,uint32(h)+8)=u
*_i64(a,uint32(h))=u
es=2
*_u8(a,uint32(h)+44)=uint8(es)
a1:cr= *_i64(a,uint32(b)+64)
if cr<l{H=Q
bz=bC
goto aS
}
bP=Q
bQ=bC
cs=cr
goto L
aT:bB=1
*_i32(a,uint32(b)+76)=bB
el= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=el+bB
goto aU
aV:Q=11
goto aW
g:goto a1
a0:et=1
*_u8(a,uint32(h)+40)=uint8(et)
eu=base.B2i32(B<3)
if B<3{goto a2
}
bI=B
a3:bJ=306001
ev=base.I32_div_s(bI*bJ+bJ,int32(10000))
bK=bF-eu
bL=100
ew=base.I32_div_u_s(bK*36525+172251900,bL)
bM=(bK+4800)&65535
ex=base.I32_div_u_s(bM,bL)
ey=base.I32_div_u_s(bM,int32(400))
cp=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bG+ev+ew-ex+ey+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(h))=cp
ez=int32(*_u8(a,uint32(h)+42))
if ez==0{goto g
}
eA= *_i32(a,uint32(h)+24)
eB= *_i32(a,uint32(h)+20)
e5= *_f64(a,uint32(h)+32)
cq=base.I64_extend_i32_s(eA*60000+eB*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e5,float64(1000)),float64(0.5)))+cp)
*_i64(a,uint32(h))=cq
bN= *_i32(a,uint32(h)+28)
if bN==0{goto g
}
bO=0
*_u16(a,uint32(h)+41)=uint16(bO)
*_i32(a,uint32(h)+28)=bO
eC=bH&230|8
*_u8(a,uint32(h)+44)=uint8(eC)
*_i64(a,uint32(h))=cq-base.I64_extend_i32_s(bN*60000)
goto g
aX:bD=1
bF=2000
bG=bD
B=bD
goto aZ
a2:bI=B+12
goto a3
N: *_i64(a,uint32(k)+8)=4294969296
b2=1
b3=16
goto T
O:v=0
*_i64(a,uint32(k)+40)=v
*_i64(a,uint32(k)+32)=v
*_i64(a,uint32(k)+24)=v
*_i64(a,uint32(k)+16)=v
*_i64(a,uint32(k)+8)=v
*_i64(a,uint32(k))=v
eF=2
*_u8(a,uint32(k)+44)=uint8(eF)
goto k
P:bZ= -1
goto Q
R:b1= -4716
goto S
U:Fn23899(m,k)
a=m.M
eK=1
*_u8(a,uint32(k)+42)=uint8(eK)
eL=int32(*_u8(a,uint32(k)+44))
eM=eL&254
*_u8(a,uint32(k)+44)=uint8(eM)
eX= *_i64(a,uint32(k))
eY=base.I64_rem_s(eX+43200000,int64(86400000))
S=base.I32_wrap_i64(eY)
eN=base.I32_div_s(S,int32(3600000))
*_i32(a,uint32(k)+20)=eN
b4=60000
b5=base.I32_div_s(S,b4)
eO=base.I32_rem_s(base.I32_extend16_s(b5),int32(60))
*_i32(a,uint32(k)+24)=eO
*_f64(a,uint32(k)+32)=base.F64_div(base.F64_convert_i32_s(S-b5*b4),float64(1000))
goto V
}
func Fn23924(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,B,C,b,o,D,E,F,G,H,d,p,I,q,J,K int32
var L,N,O,g,P,Q,R,S,T,U,V,W,X,Y,Z,r int32
var aa,ab,ac,e,s,t,ad,ae,af,ag,ah,c,j,h,ai,aj int32
var u,ak,al,am,f,an,ao,ap,aq,ar,as,v,at,au,av,w int32
var aw,k,ax,ay,az int32
var x,aA,y,i,aB,l,aC,z,aD,n int64
_,_,_,_=E,K,T,V
A=m.G0
B=m.G4
if A-B<65536{goto j
}
C=m.G0
b=C-128
m.G0=b
if l1&1!=0{goto k
}
*_i32(a,uint32(b))=l0
*_i64(a,uint32(b)+8)=100
G=123
*_u8(a,uint32(b)+26)=uint8(G)
x=1
*_i64(a,uint32(b)+16)=x
*_i32(a,uint32(b)+4)=b+26
H=1
*_u16(a,uint32(b)+24)=uint16(H)
if l1<=0{n=x
goto e
}
d=l2
p=0
l:I= *_i32(a,uint32(d))
aA=int64(*_u16(a,uint32(I)+16))
if int64(1)<<(uint(aA)%64)&1125899907104772==0{goto m
}
i= *_i64(a,uint32(b)+16)
if i==0{goto d
}
Z= *_i32(a,uint32(b)+4)
r=Z+base.I32_wrap_i64(i)
aa=int32(*_u8(a,uint32(r-1)))
if aa&223==91{goto d
}
aB= *_i64(a,uint32(b)+8)
if uint64(aB)<=uint64(i){goto n
}
*_i64(a,uint32(b)+16)=i+1
ac=44
*_u8(a,uint32(r))=uint8(ac)
d:e= *_i32(a,uint32(d))
s=int32(*_u16(a,uint32(e)+16))
t=514
if s&t!=t{goto f
}
ad=int32(*_u8(a,uint32(e)+18))
if ad!=1{goto f
}
ae= *_i32(a,uint32(e)+8)
c=e
j=ae
g:h=int32(*_u16(a,uint32(c)+16))
if h&2==0{goto h
}
ai=int32(*_u8(a,uint32(c)+18))
if ai!=1{goto h
}
aj= *_i32(a,uint32(c)+12)
f=aj
b:Fn23407(m,b,j,f)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
l= *_i64(a,uint32(b)+16)
aC= *_i64(a,uint32(b)+8)
if uint64(aC)<=uint64(l){goto o
}
*_i64(a,uint32(b)+16)=l+1
ap= *_i32(a,uint32(b)+4)
aq=58
*_u8(a,uint32(ap+base.I32_wrap_i64(l)))=uint8(aq)
i:ar= *_i32(a,uint32(d+4))
Fn23918(m,b,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
v=p+2
if v<l1{d=d+8
p=v
goto l
}
z= *_i64(a,uint32(b)+16)
aD= *_i64(a,uint32(b)+8)
if uint64(z)<uint64(aD){n=z
goto e
}
Fn23405(m,b,125)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
p:w=0
Fn23403(m,b,w,w)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
k= *_i32(a,uint32(l0))
ax=74
*_u8(a,uint32(k)+19)=uint8(ax)
ay=int32(*_u16(a,uint32(k)+16))
az=ay|2048
*_u16(a,uint32(k)+16)=uint16(az)
c:m.G0=b+128
return
j:base.Wasm_trap_unreachable()
for{}
k:o=1
*_i32(a,uint32(l0)+20)=o
D= *_i32(a,uint32(l0))
E=Fn22917(m,D,8536853,-1,o,-1)
a=m.M
F=m.ExcPending
if F==0{goto c
}
a:return
e: *_i64(a,uint32(b)+16)=n+1
au= *_i32(a,uint32(b)+4)
av=125
*_u8(a,uint32(au+base.I32_wrap_i64(n)))=uint8(av)
goto p
m:q=1
*_i32(a,uint32(l0)+20)=q
J= *_i32(a,uint32(l0))
K=Fn22917(m,J,9180564,-1,q,-1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=int32(*_u8(a,uint32(b)+24))
if N!=0{goto c
}
O= *_i32(a,uint32(b)+4)
g=O-8
y= *_i64(a,uint32(g))
if 2<=uint64(y){goto q
}
P= *(*int32)(unsafe.Add(a,_consts[97]))
if P!=0{goto r
}
s:X= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[X].(func(*base.Module,int32))(m,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
q: *_i64(a,uint32(g))=y-1
goto c
r:Q= *(*int32)(unsafe.Add(a,_consts[99]))
R=m.T0[Q].(func(*base.Module,int32)int32)(m,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=28166848
U= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=U-R
V=28166884
W= *(*int32)(unsafe.Add(a,_consts[101]))
*(*int32)(unsafe.Add(a,_consts[101]))=W-1
goto s
n:Fn23405(m,b,44)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto d
f:if s&1!=0{c=e
j=0
goto g
}
af=Fn22866(m,e,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(d))
c=ah
j=af
goto g
h:if h&16!=0{goto t
}
if h&1!=0{f=0
goto b
}
al=Fn22983(m,c,1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
f=al
goto b
t:u= *_i32(a,uint32(c)+12)
if h&1024==0{f=u
goto b
}
ak= *_i32(a,uint32(c))
f=ak+u
goto b
o:Fn23405(m,b,58)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto i
goto i
}
func Fn24193(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,N,O,P,c,p,u,g,h,q,j,r,v,Q,R,w int32
var k,i,l,n,S,T,U,V,x,W,X,Y,o,Z,aa,ab int32
var ac,ad,s,ae,af,ag,t,ah,ai,y,aj,b,ak,z,al,A int32
var am,B,C,D,E,an,F,ao,G,H,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,d,e int32
var I,J,K,L,aB,aC int64
_,_,_=af,av,ax
f=0
N=m.G0
O=m.G4
if N-O<65536{goto h
}
P=m.G0
c=P-16
m.G0=c
p=0
*_i32(a,uint32(c)+12)=p
*_i32(a,uint32(c)+8)=p
u=9421937
if l2<=p{k=l1
i=l2
l=u
goto c
}
g=l1
h=l2
i:q= *_i32(a,uint32(g))
if q==0{goto j
}
j=0
k:r=int32(*_u8(a,uint32(j+q)))
v=int32(*_u8(a,uint32(j)+uint32(_consts[102])))
if r==v{goto l
}
Q=int32(*_u8(a,uint32(r)+uint32(_consts[95])))
R=int32(*_u8(a,uint32(v)+uint32(_consts[95])))
if Q==R{goto e
}
k=g
i=h
l=q
c:n=7
S=Fn22857(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{d=n
e=f
goto b
}
U= *(*int32)(unsafe.Add(a,_consts[97]))
if U!=0{goto m
}
ai= *(*int32)(unsafe.Add(a,_consts[103]))
y=m.T0[ai].(func(*base.Module,int32)int32)(m,148)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if y==0{d=n
e=f
goto b
}
b=y
f:base.MemoryFill(m,b,int32(0),int32(148))
ak= *_i32(a,uint32(l0)+20)
z=m.T0[ak].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l,c+12,c+8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if z!=0{G=z
goto g
}
A= *_i32(a,uint32(c)+8)
aB= *_i64(a,uint32(A))
*_i64(a,uint32(b))=aB
aC= *_i64(a,uint32(A)+8)
*_i64(a,uint32(b)+8)=aC
am= *_i32(a,uint32(c)+12)
B=1
if i<=B{goto n
}
C=i
o:D=C-1
if D!=0{goto p
}
E=0
q:an= *_i32(a,uint32(b)+4)
F=m.T0[an].(func(*base.Module,int32,int32,int32,int32)int32)(m,am,E,D,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if F!=0{G=F
goto g
}
d=0
e=b
b: *_i32(a,uint32(l3))=e
m.G0=c+16
return d
h:base.Wasm_trap_unreachable()
for{}
j:k=g
i=h
l=0
goto c
e:j=j+1
goto k
r:w=1
if w<h{g=g+4
h=h-w
goto i
}
k=l1+l2<<2
i=0
l=u
goto c
l:if r==0{goto r
}
goto e
a:return 0
m:V= *(*int32)(unsafe.Add(a,_consts[104]))
x=m.T0[V].(func(*base.Module,int32)int32)(m,148)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[105]))
if uint32(X)<=147{goto s
}
t:I= *(*int64)(unsafe.Add(a,_consts[106]))
if I<=0{goto d
}
J=base.I64_extend_i32_s(x)
K=int64(*(*uint32)(unsafe.Add(a,_consts[100])))
if I-J<=K{goto u
}
*(*int32)(unsafe.Add(a,_consts[107]))=0
d:Y= *(*int32)(unsafe.Add(a,_consts[103]))
o=m.T0[Y].(func(*base.Module,int32)int32)(m,x)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if o==0{d=n
e=f
goto b
}
aa= *(*int32)(unsafe.Add(a,_consts[99]))
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,o)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[100]))
s=ab+ad
*(*int32)(unsafe.Add(a,_consts[100]))=s
ae= *(*int32)(unsafe.Add(a,_consts[108]))
if uint32(ae)<uint32(s){goto v
}
w:af=28166884
ag= *(*int32)(unsafe.Add(a,_consts[101]))
t=ag+1
*(*int32)(unsafe.Add(a,_consts[101]))=t
ah= *(*int32)(unsafe.Add(a,_consts[109]))
if uint32(t)<=uint32(ah){b=o
goto f
}
*(*int32)(unsafe.Add(a,_consts[109]))=t
b=o
goto f
s: *(*int32)(unsafe.Add(a,_consts[105]))=148
goto t
u: *(*int32)(unsafe.Add(a,_consts[107]))=1
L= *(*int64)(unsafe.Add(a,_consts[110]))
if L==0{goto d
}
if K<L-J{goto d
}
d=n
e=f
goto b
v: *(*int32)(unsafe.Add(a,_consts[108]))=s
goto w
g:H= *_i32(a,uint32(b)+16)
if H!=0{goto x
}
y:ar= *(*int32)(unsafe.Add(a,_consts[97]))
if ar!=0{goto z
}
A:az= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[az].(func(*base.Module,int32))(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
d=G
e=f
goto b
n:C=B
goto o
p:E=k+4
goto q
x:ap= *_i32(a,uint32(b)+8)
m.T0[ap].(func(*base.Module,int32))(m,H)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto y
z:as= *(*int32)(unsafe.Add(a,_consts[99]))
at=m.T0[as].(func(*base.Module,int32)int32)(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=28166848
aw= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=aw-at
ax=28166884
ay= *(*int32)(unsafe.Add(a,_consts[101]))
*(*int32)(unsafe.Add(a,_consts[101]))=ay-1
goto A
}
func Fn24412(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,c,f,A,l,B,C,D,E,F,G,b,g,H,n,I int32
var J,K,L,N,O,P,Q,o,R,S,T,U,h,p,V,W int32
var X,Y,q,Z,aa,ab,ac,d,r,ad,ae,af,ag,s,ah,ai int32
var aj,ak,al,am,t,u,v,an,ao,ap,aq,w,i,ar,as,at int32
var x,au,j,av int32
var aw,ax,ay,az,k,e,y int64
_=an
z=m.G0
c=z-144
m.G0=c
f=int32(*_u8(a,uint32(l0)+20))
if l1==0{j=f
goto e
}
if f&1==0{j=f
goto e
}
A=int32(*_u8(a,uint32(l1)+1075))
if A&64==0{goto d
}
l= *_i32(a,uint32(l1)+2064)
if l!=0{goto h
}
D= *(*int32)(unsafe.Add(a,_consts[111]))
if D<=0{goto d
}
i:E= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(c)+20)=0
*_i32(a,uint32(c)+16)=E
Fn24494(m,l1,8567381,c+16)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
d:G= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(G)+144)
g=b+1096
Fn25425(m,g)
a=m.M
aw= *_i64(a,uint32(g)+8)
*_i64(a,uint32(c)+40)=aw
ax= *_i64(a,uint32(g))
*_i64(a,uint32(c)+32)=ax
if b==0{goto c
}
H=int32(*_u8(a,uint32(b)+1075))
if H&64==0{goto c
}
n= *_i32(a,uint32(b)+2064)
if n!=0{goto j
}
K= *(*int32)(unsafe.Add(a,_consts[111]))
if K<=0{goto c
}
k:Fn24494(m,b,8796694,0)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
c:N= *_i32(a,uint32(l0))
if N==0{goto a
}
l:Fn24413(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(l0))
if P==0{goto m
}
h=b+1096
Fn25425(m,h)
a=m.M
p=c+32
ay= *_i64(a,uint32(h))
az= *_i64(a,uint32(p))
k=ay-az
if 9223372036854774<k{goto n
}
if k< -9223372036854774{goto o
}
V= *_i32(a,uint32(h)+8)
W= *_i32(a,uint32(p)+8)
X=base.I32_div_s(V-W,int32(1000))
e=base.I64_extend_i32_s(X)+k*1000
f:if 0<=e{goto p
}
d=c+48
r=c- -64
y=0
*_i64(a,uint32(d)+8)=y
*_i64(a,uint32(d))=y
if r==0{goto q
}
*_i32(a,uint32(d)+8)=10
*_i32(a,uint32(d))=r
q:ad=Fn24414(m,l0,c+48)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad!=0{goto r
}
al= *_i32(a,uint32(c)+48)
am= *_i32(a,uint32(c)+52)
t=1000
u=0-base.I32_wrap_i64(e)
if t<=u{goto s
}
v=u
t:an=Fn24987(m,al,am,base.I64_extend_i32_s(v))
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
Fn24990(m,c+48)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
aq= *_i32(a,uint32(l0))
if aq!=0{goto l
}
a:w= *_i32(a,uint32(l0))
if w!=0{goto u
}
g:au=int32(*_u8(a,uint32(l0)+20))
j=au
e: *_i32(a,uint32(l0)+16)=0
av=j&254
*_u8(a,uint32(l0)+20)=uint8(av)
m.G0=c+144
return
h:B= *_i32(a,uint32(l)+4)
if B<=0{goto d
}
C= *(*int32)(unsafe.Add(a,_consts[111]))
if 0<C{goto i
}
goto d
b:return
j:I= *_i32(a,uint32(n)+4)
if I<=0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[111]))
if 0<J{goto k
}
goto c
m:if b==0{goto a
}
Q=int32(*_u8(a,uint32(b)+1075))
if Q&64==0{goto a
}
o= *_i32(a,uint32(b)+2064)
if o!=0{goto v
}
T= *(*int32)(unsafe.Add(a,_consts[111]))
if T<=0{goto a
}
w:Fn24494(m,b,8408716,0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
goto a
v:R= *_i32(a,uint32(o)+4)
if R<=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[111]))
if 0<S{goto w
}
goto a
n:e=9223372036854775807
goto f
o:e=int64(-9223372036854775807-1)
goto f
p:if b==0{goto a
}
Y=int32(*_u8(a,uint32(b)+1075))
if Y&64==0{goto a
}
q= *_i32(a,uint32(b)+2064)
if q!=0{goto x
}
ab= *(*int32)(unsafe.Add(a,_consts[111]))
if ab<=0{goto a
}
y: *_i32(a,uint32(c))=8926812
Fn24494(m,b,8634186,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
goto a
x:Z= *_i32(a,uint32(q)+4)
if Z<=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[111]))
if 0<aa{goto y
}
goto a
r:Fn24990(m,c+48)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if b==0{goto a
}
ag=int32(*_u8(a,uint32(b)+1075))
if ag&64==0{goto a
}
s= *_i32(a,uint32(b)+2064)
if s!=0{goto z
}
aj= *(*int32)(unsafe.Add(a,_consts[111]))
if aj<=0{goto a
}
A:Fn24494(m,b,9033554,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto a
z:ah= *_i32(a,uint32(s)+4)
if ah<=0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[111]))
if 0<ai{goto A
}
goto a
s:v=t
goto t
u:i=w
B:ar= *_i32(a,uint32(i)+4)
Fn24677(m,i)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
Fn24410(m,b,ar,0)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
x= *_i32(a,uint32(l0))
if x!=0{i=x
goto B
}
goto g
goto g
}
func Fn24629(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,l,c,d,at,B,C,v,D,au,av,E,p,aw,ax,i int32
var ay,az,F,aA,G,aB,aC,aD,H,I,n,aE,J,aF,aG,aH int32
var aI,K,aJ,w,aK,aL,L,N,x,O,aM,aN,P,q,aO,aP int32
var j,Q,h,y,aQ,aR,R,aS,aT,aU,aV,aW,aX,k,aY,S int32
var aZ,a0,a1,a2,T,U,z,a3,V,W,X,A,a4,a5,Y,Z int32
var r,aa,a6,a7,ab,ac,ad,ae,af,s,ag,a8,a9,ah,ai,aj int32
var ba,o,bb,bc,ak,bd,be,bf,bg,bh,al,am,t,an,bi,bj int32
var ao,ap,aq,bk,e,f,bl,bm,bn,bo,u,bp,ar,as,b,bq int32
_=aC
g=0
l=m.G0
c=l+ -64
m.G0=c
d= *_i32(a,uint32(l0)+8)
at= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=l1
switch l2-6{case 0:goto i
case 1:goto j
default:}
switch l2-256{case 0:goto k
default:b=g
case 2:goto l
}
a:bq= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(bq)+4)=at
m.G0=c- -64
return b
k:bn=int32(*_u8(a,uint32(l0)+16))
if bn!=0{b=g
goto a
}
bo=int32(*_u8(a,uint32(l0)+17))
if bo&1==0{b=g
goto a
}
u= *_i32(a,uint32(l0)+12)
bp=20
*_u8(a,uint32(u)+460)=uint8(bp)
ar= *_i32(a,uint32(u)+440)
if ar&16384!=0{goto d
}
*_i32(a,uint32(u)+440)=ar|16384
as= *_i32(a,uint32(u)+8)
if as==0{goto d
}
Fn24758(m,as)
a=m.M
d:b=g
goto a
j:Fn24631(m,l0,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
b=g
goto a
l:if l1==0{goto m
}
L=d+104
N= *_i32(a,uint32(l1)+4)
x=0
O= *_i32(a,uint32(L))
if O==x{j=x
goto e
}
aM= *_i32(a,uint32(L)+8)
aN=base.I32_rem_u_s(N,aM)
P=O+aN<<2
n:q= *_i32(a,uint32(P))
if q==0{j=x
goto e
}
aO= *_i32(a,uint32(q)+8)
if N!=aO{P=q
goto n
}
aP= *_i32(a,uint32(q)+4)
j=aP
e:Q= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(Q)+4)=l1
if j!=0{goto o
}
o=Fn24619(m,l0,l1)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
bc=int32(*_u8(a,uint32(l1)+1075))
if bc&64==0{e=h
f=o
goto c
}
ak= *_i32(a,uint32(l1)+2064)
if ak!=0{goto p
}
q:be= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(be)+8)
if bf<=0{e=h
f=o
goto c
}
bg= *_i32(a,uint32(d))
bh= *_i32(a,uint32(bg)+1516)
al=0
am= *_i32(a,uint32(d+40))
if am==al{goto r
}
t=am
an=al
s:bi= *_i32(a,uint32(t)+12)
bj= *_i32(a,uint32(t)+8)
ao=bi+an-bj
ap= *_i32(a,uint32(t))
if ap!=0{t=ap
an=ao
goto s
}
aq=ao
t: *_i32(a,uint32(c)+24)=aq
*_i32(a,uint32(c)+20)=bh
*_i32(a,uint32(c)+16)=o
Fn24491(m,l1,l0,9513384,l+-48)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
e=h
f=o
c:bl= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(bl)+4)=e
b=f
goto a
i:if l1==0{b=g
goto a
}
B=d+104
C= *_i32(a,uint32(l1)+4)
v=0
D= *_i32(a,uint32(B))
if D==v{i=v
goto f
}
au= *_i32(a,uint32(B)+8)
av=base.I32_rem_u_s(C,au)
E=D+av<<2
u:p= *_i32(a,uint32(E))
if p==0{i=v
goto f
}
aw= *_i32(a,uint32(p)+8)
if C!=aw{E=p
goto u
}
ax= *_i32(a,uint32(p)+4)
i=ax
f:ay= *_i32(a,uint32(d))
if ay==0{b=g
goto a
}
if i==0{b=g
goto a
}
az=int32(*_u8(a,uint32(i)+144))
if l3!=0{goto v
}
F=0
w:aA=az&127|F
*_u8(a,uint32(i)+144)=uint8(aA)
G=Fn24630(m,l0,l1,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if G!=0{b=G
goto a
}
aC=Fn24619(m,l0,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if l3==0{goto x
}
y:n=0
aE=int32(*_u8(a,uint32(l1)+1075))
if aE&64==n{b=n
goto a
}
J= *_i32(a,uint32(l1)+2064)
if J!=0{goto z
}
A:aG= *_i32(a,uint32(l0))
aH= *_i32(a,uint32(aG)+8)
if aH<=0{b=n
goto a
}
aI= *_i32(a,uint32(i)+140)
if l3!=0{goto B
}
K=8708730
C: *_i32(a,uint32(c)+4)=K
*_i32(a,uint32(c))=aI
Fn24491(m,l1,l0,9045762,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
b=n
goto a
v:F= -128
goto w
b:return 0
x:H= *_i32(a,uint32(l1)+20)
if H==0{goto g
}
I= *_i32(a,uint32(l1)+4)
if I== -1{goto g
}
Fn25155(m,H+48,I)
a=m.M
g:goto y
z:aF= *_i32(a,uint32(J)+4)
if aF<=0{b=n
goto a
}
goto A
B:K=9844351
goto C
m:w=0
*_i32(a,uint32(d)+4)=w
aK=Fn24619(m,l0,w)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
e=w
f=aK
goto c
o:y= *_i32(a,uint32(j))
if y==0{goto D
}
aQ= *_i32(a,uint32(y)+8)
aR= *_i32(a,uint32(y)+12)
R=base.B2i32(uint32(aR)<=uint32(aQ))
E:if R==0{goto F
}
G:aW=Fn24619(m,l0,l1)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
k=aW
H:aY=int32(*_u8(a,uint32(l1)+1075))
if aY&64==0{e=h
f=k
goto c
}
S= *_i32(a,uint32(l1)+2064)
if S!=0{goto I
}
J:a0= *_i32(a,uint32(l0))
a1= *_i32(a,uint32(a0)+8)
if a1<=0{e=h
f=k
goto c
}
a2= *_i32(a,uint32(d))
T= *_i32(a,uint32(j)+140)
U= -1
z=Fn25435(m,a2,base.I64_extend_i32_s(T))
a=m.M
if z==0{A=U
goto h
}
a3=int32(*_u8(a,uint32(z)+92))
if a3&2!=0{A=U
goto h
}
V= *_i32(a,uint32(z)+60)
W=0
if W<V{goto K
}
X=W
L:A=X
h:a4= *_i32(a,uint32(d))
a5= *_i32(a,uint32(a4)+1516)
Y=0
Z= *_i32(a,uint32(j))
if Z==Y{goto M
}
r=Z
aa=Y
N:a6= *_i32(a,uint32(r)+12)
a7= *_i32(a,uint32(r)+8)
ab=a6+aa-a7
ac= *_i32(a,uint32(r))
if ac!=0{r=ac
aa=ab
goto N
}
ad=ab
O:ae=0
af= *_i32(a,uint32(d+40))
if af==ae{goto P
}
s=af
ag=ae
Q:a8= *_i32(a,uint32(s)+12)
a9= *_i32(a,uint32(s)+8)
ah=a8+ag-a9
ai= *_i32(a,uint32(s))
if ai!=0{s=ai
ag=ah
goto Q
}
aj=ah
R: *_i32(a,uint32(l+-12))=aj
*_i32(a,uint32(l+-16))=ad
*_i32(a,uint32(c)+44)=a5
*_i32(a,uint32(c)+40)=A
*_i32(a,uint32(c)+36)=k
*_i32(a,uint32(c)+32)=T
Fn24491(m,l1,l0,9525566,l+-32)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
e=h
f=k
goto c
D:R=1
goto E
F:aS= *_i32(a,uint32(d))
aT= *_i32(a,uint32(j)+140)
aU=Fn25521(m,aS,aT)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if aU< -900{k=55
goto H
}
goto G
I:aZ= *_i32(a,uint32(S)+4)
if aZ<=0{e=h
f=k
goto c
}
goto J
K:X=V
goto L
M:ad=0
goto O
P:aj=0
goto R
p:bd= *_i32(a,uint32(ak)+4)
if bd<=0{e=h
f=o
goto c
}
goto q
r:aq=0
goto t
}
func Fn25640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aB,b,g,V,h,W,r,x,aC,X,y,Y,z,A,Z,aa int32
var B,aD,C,i,aE,u,ab,ac,aF,D,ad,E,ae,F,aG,j int32
var af,s,G,aH,ag,H,ah,I,J,ai,aj,K,aI,L,k,l int32
var ak,t,N,aJ,al,O,am,P,Q,an,ao,R,aK,S,n,aL int32
var aM,aN,aO,aP,c,aQ,aR,ap,v,aS,aq,aT,ar,aU,aV,aW int32
var aX,aY,aZ,e,a0,w,a1,as,at,au,o,a2,a3,a4,a5,a6 int32
var a7,a8,a9,ba,bb,bc,av,bd,be,bf,bg,aw,p,bh,bi,bj int32
var bk,bl,bm,bn,bo,bp,bq,br,ax,bs,bt,bu,bv,ay,q,bw int32
var bx,by,bz,bA,bB,bC,bD,bE,bF,bG,az,bH,bI,bJ,bK,d int32
var bL,T,aA,bM,U,bN,f int32
_,_,_,_,_,_,_,_,_=aQ,aV,aX,a8,ba,bn,bp,bC,bE
aB=m.G0
b=aB-48
m.G0=b
g= -1
if uint32(l2)<35{f=g
goto c
}
V= *_i32(a,uint32(l5))
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l1
h=b+8
W=b+24
r= -1
if h==0{i=r
goto d
}
x= *_i32(a,uint32(h)+8)
aC= *_i32(a,uint32(h))
X=x+aC
y= *_i32(a,uint32(h)+4)
Y=X-y
if uint32(Y)<4{i=r
goto d
}
if uint32(x)<uint32(Y){i=r
goto d
}
z= *_i32(a,uint32(y))
A=y+4
*_i32(a,uint32(h)+4)=A
Z=X-A
if uint32(x)<uint32(Z){i=r
goto d
}
aa=8
B=int32(uint32((z^base.I32_rotr(z,int32(16)))&-16711936)>>(uint(aa)%32))^base.I32_rotr(z,aa)
if uint32(Z)<uint32(B){i=r
goto d
}
*_i32(a,uint32(b+36))=A
aD= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=aD+B
C=0
if W==C{i=C
goto d
}
*_i32(a,uint32(W))=B
i=C
d:if i!=0{f=g
goto c
}
aE= *_i32(a,uint32(b)+24)
if aE!=19{f=g
goto c
}
u=b+8
ab= -1
ac= *_i32(a,uint32(u)+8)
aF= *_i32(a,uint32(u))
D= *_i32(a,uint32(u)+4)
ad=ac+aF-D
if uint32(ad)<4{F=ab
goto g
}
if uint32(ac)<uint32(ad){F=ab
goto g
}
E= *_i32(a,uint32(D))
*_i32(a,uint32(u)+4)=D+4
ae=8
*_i32(a,uint32(b+20))=int32(uint32((E^base.I32_rotr(E,int32(16)))&-16711936)>>(uint(ae)%32))^base.I32_rotr(E,ae)
F=0
g:if F!=0{f=g
goto c
}
aG= *_i32(a,uint32(b)+20)
if uint32(aG)<8{f=g
goto c
}
j=b+8
af=b+32
s= -1
if j==0{k=s
goto e
}
G= *_i32(a,uint32(j)+8)
aH= *_i32(a,uint32(j))
ag=G+aH
H= *_i32(a,uint32(j)+4)
ah=ag-H
if uint32(ah)<4{k=s
goto e
}
if uint32(G)<uint32(ah){k=s
goto e
}
I= *_i32(a,uint32(H))
J=H+4
*_i32(a,uint32(j)+4)=J
ai=ag-J
if uint32(G)<uint32(ai){k=s
goto e
}
aj=8
K=int32(uint32((I^base.I32_rotr(I,int32(16)))&-16711936)>>(uint(aj)%32))^base.I32_rotr(I,aj)
if uint32(ai)<uint32(K){k=s
goto e
}
*_i32(a,uint32(b+44))=J
aI= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=aI+K
L=0
if af==L{k=L
goto e
}
*_i32(a,uint32(af))=K
k=L
e:if k!=0{f=g
goto c
}
l=b+8
ak=b+28
t= -1
if l==0{n=t
goto f
}
N= *_i32(a,uint32(l)+8)
aJ= *_i32(a,uint32(l))
al=N+aJ
O= *_i32(a,uint32(l)+4)
am=al-O
if uint32(am)<4{n=t
goto f
}
if uint32(N)<uint32(am){n=t
goto f
}
P= *_i32(a,uint32(O))
Q=O+4
*_i32(a,uint32(l)+4)=Q
an=al-Q
if uint32(N)<uint32(an){n=t
goto f
}
ao=8
R=int32(uint32((P^base.I32_rotr(P,int32(16)))&-16711936)>>(uint(ao)%32))^base.I32_rotr(P,ao)
if uint32(an)<uint32(R){n=t
goto f
}
*_i32(a,uint32(b+40))=Q
aK= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=aK+R
S=0
if ak==S{n=S
goto f
}
*_i32(a,uint32(ak))=R
n=S
f:if n!=0{f=g
goto c
}
aL= *_i32(a,uint32(b)+44)
aM= *_i32(a,uint32(b)+32)
aN= *_i32(a,uint32(b)+40)
aO= *_i32(a,uint32(b)+28)
aP=m.G0
c=aP-80
m.G0=c
*_i32(a,uint32(c))=0
aQ=Fn18602(m,V,8541551,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
ap= *_i32(a,uint32(c))
*_i32(a,uint32(c)+76)=0
v=Fn17704(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aq=Fn17308(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
ar=Fn17308(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn17317(m,aL,aM,aq)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn17317(m,aN,aO,ar)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17709(m,v,aq,ar)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
e=Fn18625(m,V)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if e==0{goto j
}
w=Fn17707(m,v,c+76)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if w<=0{d= -1
goto b
}
if ap==384{goto k
}
as=415
l:if ap==521{goto m
}
at=as
n:switch at-715{case 0:goto o
case 1:goto p
default:}
au=0
o=Fn17984(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if o==0{d=au
goto b
}
a3=Fn18477(m,9376522)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn17990(m,o,a3)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{goto q
}
a8=Fn17992(m,o,l3,l4)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn17993(m,o,c,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17985(m,o)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
av=Fn18651(m,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if av<=0{d=av
goto b
}
be= *_i32(a,uint32(c)+76)
bf=Fn18652(m,e,be,w,c,32)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
d=bf
b:Fn18622(m,e)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if d!=1{goto r
}
T=0
s:aA= *_i32(a,uint32(c)+76)
if aA==0{U=T
goto h
}
Fn18829(m,aA,9127305,969)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
U=T
h:if v!=0{goto t
}
i:m.G0=c+80
f=U
c:m.G0=b+48
return f
a:return 0
j:U= -1
goto h
p:ay=0
q=Fn17984(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if q==0{d=ay
goto b
}
bx=Fn18477(m,9409314)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz=Fn17990(m,q,bx)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==0{goto u
}
bC=Fn17992(m,q,l3,l4)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn17993(m,q,c,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn17985(m,q)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
az=Fn18651(m,e)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if az<=0{d=az
goto b
}
bI= *_i32(a,uint32(c)+76)
bJ=Fn18652(m,e,bI,w,c,64)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
d=bJ
goto b
o:aw=0
p=Fn17984(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if p==0{d=aw
goto b
}
bi=Fn18477(m,9390429)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn17990(m,p,bi)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{goto v
}
bn=Fn17992(m,p,l3,l4)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn17993(m,p,c,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn17985(m,p)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
ax=Fn18651(m,e)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if ax<=0{d=ax
goto b
}
bt= *_i32(a,uint32(c)+76)
bu=Fn18652(m,e,bt,w,c,48)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
d=bu
goto b
k:as=715
goto l
m:at=716
goto n
q:Fn17985(m,o)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
d=au
goto b
v:Fn17985(m,p)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
d=aw
goto b
u:Fn17985(m,q)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
d=ay
goto b
r:T= -1
goto s
t:Fn17705(m,v)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto i
goto i
}
func Fn25864(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,X,b,Y,o,p,Z,q,aa,ab,r,ac,ad,ae,s,t int32
var af,ag,ah,d,ai,u,v,aj,ak,al,w,x,am,y,z,an int32
var ao,ap,A,B,aq,C,D,ar,as,at,E,F,au,G,H,av int32
var aw,ax,I,J,ay,K,L,az,aA,aB,N,O,aC,P,Q,aD int32
var aE,aF,R,S,aG,T,e,aH,aI,aJ,U,V,aK,f,g,h int32
var i,j,k,l,aL,W,aM,c int32
n=0
X=m.G0
b=X-32
m.G0=b
if l0!=0{goto e
}
f:r=0
ac=Fn25846(m,l0,r,r)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac!=0{c=n
goto c
}
ae=int32(*_u8(a,uint32(b)+28))
s=ae<<24
t=0
af=int32(*_u8(a,uint32(b)+31))
ag=int32(*_u8(a,uint32(b)+29))
ah=int32(*_u8(a,uint32(b)+30))
d=af|ag<<16|ah<<8|s
if base.B2i32(s<t)&base.B2i32(t<=d-1)!=0{goto a
}
ai=int32(*_u8(a,uint32(b)+24))
u=ai<<24
v=0
aj=int32(*_u8(a,uint32(b)+27))
ak=int32(*_u8(a,uint32(b)+25))
al=int32(*_u8(a,uint32(b)+26))
w=aj|ak<<16|al<<8|u
x=base.B2i32(u<v)&base.B2i32(v<=w-1)
if x!=0{goto a
}
am=int32(*_u8(a,uint32(b)+20))
y=am<<24
z=0
an=int32(*_u8(a,uint32(b)+23))
ao=int32(*_u8(a,uint32(b)+21))
ap=int32(*_u8(a,uint32(b)+22))
A=an|ao<<16|ap<<8|y
B=base.B2i32(y<z)&base.B2i32(z<=A-1)
if B!=0{goto a
}
aq=int32(*_u8(a,uint32(b)+16))
C=aq<<24
D=0
ar=int32(*_u8(a,uint32(b)+19))
as=int32(*_u8(a,uint32(b)+17))
at=int32(*_u8(a,uint32(b)+18))
E=ar|as<<16|at<<8|C
F=base.B2i32(C<D)&base.B2i32(D<=E-1)
if F!=0{goto a
}
au=int32(*_u8(a,uint32(b)+12))
G=au<<24
H=0
av=int32(*_u8(a,uint32(b)+15))
aw=int32(*_u8(a,uint32(b)+13))
ax=int32(*_u8(a,uint32(b)+14))
I=av|aw<<16|ax<<8|G
J=base.B2i32(G<H)&base.B2i32(H<=I-1)
if J!=0{goto a
}
ay=int32(*_u8(a,uint32(b)+8))
K=ay<<24
L=0
az=int32(*_u8(a,uint32(b)+11))
aA=int32(*_u8(a,uint32(b)+9))
aB=int32(*_u8(a,uint32(b)+10))
N=az|aA<<16|aB<<8|K
O=base.B2i32(K<L)&base.B2i32(L<=N-1)
if O!=0{goto a
}
aC=int32(*_u8(a,uint32(b)+4))
P=aC<<24
Q=0
aD=int32(*_u8(a,uint32(b)+7))
aE=int32(*_u8(a,uint32(b)+5))
aF=int32(*_u8(a,uint32(b)+6))
R=aD|aE<<16|aF<<8|P
S=base.B2i32(P<Q)&base.B2i32(Q<=R-1)
if S!=0{goto a
}
aG=int32(*_u8(a,uint32(b)))
T=aG<<24
e=0
aH=int32(*_u8(a,uint32(b)+3))
aI=int32(*_u8(a,uint32(b)+1))
aJ=int32(*_u8(a,uint32(b)+2))
U=aH|aI<<16|aJ<<8|T
V=base.B2i32(T<e)&base.B2i32(e<=U-1)
if V==e{goto g
}
a:Fn25816(m,l0,9018971)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
c=n
c:m.G0=b+32
return c
e:Fn25836(m,l0,b,32)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
o= *_i32(a,uint32(l0)+220)
p=768
Z=int32(*_u8(a,uint32(l0)+391))
if Z&32!=0{goto h
}
q=base.B2i32(o&2048==0)
i:if q==0{goto j
}
aa= *_i32(a,uint32(l0)+416)
ab=Fn14991(m,aa,b,32)
a=m.M
*_i32(a,uint32(l0)+416)=ab
j:goto f
b:return 0
h:q=base.B2i32(o&p!=p)
goto i
g:if V!=0{goto k
}
f=U
l:if S!=0{goto m
}
g=R
n:if O!=0{goto o
}
h=N
p:if J!=0{goto q
}
i=I
r:if F!=0{goto s
}
j=E
t:if B!=0{goto u
}
k=A
v:if x!=0{goto w
}
l=w
x:if l0==0{goto d
}
if l1==0{goto d
}
*_i32(a,uint32(l1)+264)=g
*_i32(a,uint32(l1)+260)=f
*_i32(a,uint32(l1)+256)=d
*_i32(a,uint32(l1)+252)=l
*_i32(a,uint32(l1)+248)=k
*_i32(a,uint32(l1)+244)=j
*_i32(a,uint32(l1)+240)=i
*_i32(a,uint32(l1)+236)=h
aL= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=aL|4
d:W=3
aM=int32(*_u8(a,uint32(l0)+358))
if aM&1!=0{c=W
goto c
}
*_i32(a,uint32(l0)+520)=g
*_i32(a,uint32(l0)+516)=f
*_i32(a,uint32(l0)+512)=d
*_i32(a,uint32(l0)+508)=l
*_i32(a,uint32(l0)+504)=k
*_i32(a,uint32(l0)+500)=j
*_i32(a,uint32(l0)+496)=i
*_i32(a,uint32(l0)+492)=h
c=W
goto c
k:f=0
goto l
m:g=0
goto n
o:h=0
goto p
q:i=0
goto r
s:j=0
goto t
u:k=0
goto v
w:l=0
goto x
}
func Fn26174(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ao,bP,i,bQ,j,s,bR,n,dy,bS,bT,bU,bV,bW,k,o int32
var ap,aq,ar,bX,bY,t,as,bZ,at,b0,z,au,av,aw,ax,ay int32
var az,aA,aB,aC,dz,dA,b1,u,b2,aD,aE,dB,p,l,g,b3 int32
var b4,b5,d,q,b,c,e,v,b6,b7,aF,h,A,b8,b9,ca int32
var cb,B,w,aG,C,aH,D,E,aI,aJ,dC,dD,cc,cd,dE,ce int32
var cf,cg,aK,ch,F,G,H,I,aL,aM,J,aN,aO,aP,dF,dG int32
var dH,ci,cj,aQ,aR,aS,aT,K,L,aU,aV,dI,ck,dJ,dK,cl int32
var cm,cn,aW,co,aX,cp,cq,aY,cr,N,cs,ct,aZ,O,a0,P int32
var Q,R,a1,dL,cu,dM,cv,cw,dN,cx,cy,cz,a2,cA,cB,f int32
var r,cC,cD,cE,cF,a3,a4,a5,cG,cH,a6,a7,a8,dO,cI,cJ int32
var cK,cL,cM,S,x,a9,T,ba,U,V,bb,bc,dP,dQ,cN,cO int32
var dR,cP,cQ,cR,bd,cS,W,X,Y,Z,be,bf,aa,bg,bh,bi int32
var dS,dT,dU,cT,cU,bj,bk,bl,bm,ab,ac,bn,bo,dV,cV,dW int32
var dX,cW,cX,cY,bp,cZ,bq,c0,c1,br,c2,ad,c3,c4,bs,ae int32
var bt,af,ag,ah,bu,dY,c5,dZ,c6,c7,d0,c8,c9,da,bv,db int32
var dc,dd,de,bw,bx,by,d1,df,bz,d2,d3,d4,dg,ai,dh,aj int32
var ak,al,am,di,dj,dk,bA,bB,bC,dl,dm,bD,bE,bF,bG,dn int32
var do,y,bH,dp,bI,dq,an,bJ,bK,bL,bM,bN,bO,dr int32
var d5,ds,dt,d6,du,d7,dv,dw,d8,dx int64
ao= *_i32(a,uint32(l3)+4)
bP= *_i32(a,uint32(l3))
if l2<bP{goto i
}
i=bP
j:if i<=ao{goto k
}
if ao==0{goto l
}
u=ao
m:if i<u{goto n
}
b2=i
o:aD=u<<4
aE=b2-u
p:if aE==0{dr=i
goto a
}
dB= *_i32(a,uint32(l3)+12)
p=dB+aD
l= *_i32(a,uint32(p))
g= *_i32(a,uint32(p+12))
b3=4
b4= *_i32(a,uint32(p-b3))
b5= *_i32(a,uint32(p-16))
d= *_i32(a,uint32(p+8))
q=1
b=d<<(uint(q)%32)
c= *_i32(a,uint32(p+b3))
e=c<<(uint(q)%32)
if base.B2i32((e+q)>>(uint(q)%32)==c)&base.B2i32((b+q)>>(uint(q)%32)==d)!=0{goto q
}
ai=Fn26112(m,b*c)
a=m.M
if b<e{goto r
}
dh=b
s:aj=Fn26112(m,dh)
a=m.M
ak=0
al=Fn26112(m,b)
a=m.M
am=Fn26112(m,d)
a=m.M
di=base.B2i32(ai!=0)&base.B2i32(aj!=ak)&base.B2i32(al!=ak)&base.B2i32(am!=ak)
if di==ak{goto b
}
dj=0
if dj<b{goto t
}
dk=dj
u:bA=b5
bB=dk
bC=ai
v:if bB==0{goto w
}
Fn26160(m,bA,e,bC,c,aj)
a=m.M
bA=bA+b4
bB=bB-1
bC=c+bC
goto v
i:i=l2
goto j
k:return i
l:bQ= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(l0)+16)
bR= *_i32(a,uint32(l0)+40)
n= *_i32(a,uint32(l3)+12)
dy=int32(*_u8(a,uint32(l0)+140))
if dy&8!=0{goto x
}
*_i32(a,uint32(n)+12)=bQ
*_i32(a,uint32(n)+8)=j
*_i32(a,uint32(n)+4)=s
*_i32(a,uint32(n))=bR
y:u=1
goto m
x:bS=0
if bS<j{goto z
}
bT=bS
A:bU=0
if bU<s{goto B
}
bV=bU
C:bW=1
k= *_i32(a,uint32(n)+12)
o= *_i32(a,uint32(n))
ap=bR<<(uint(bW)%32)
aq=o
ar=0
D:if bT==ar{goto E
}
aA=aq
aB=bV
aC=ap
F:if aB!=0{goto G
}
ap=ap+bQ<<(uint(bW)%32)
aq=k+aq
ar=ar+1
goto D
z:bT=j
goto A
B:bV=s
goto C
E:bX=0
if bX<j{goto H
}
bY=bX
I:t=o
as=bY
J:if as!=0{goto K
}
z=s+32
au=16
av=au
aw=o-k<<4-au
L:if av==0{goto M
}
if z!=0{goto N
}
O:av=av-1
aw=k+aw
goto L
H:bY=j
goto I
K:bZ=t-16
d5=int64(*_u8(a,uint32(t)))
ds=72340172838076673
dt=d5*ds
*_i64(a,uint32(bZ))=dt
*_i64(a,uint32(bZ)+8)=dt
at=s+t
b0=1
d6=int64(*_u8(a,uint32(at-b0)))
du=d6*ds
*_i64(a,uint32(at))=du
*_i64(a,uint32(at)+8)=du
t=k+t
as=as-b0
goto J
M:ax=16
ay=ax
az=j*k+o-ax
P:if ay==0{goto y
}
if z!=0{goto Q
}
R:ay=ay-1
az=k+az
goto P
Q:base.MemoryCopy(m,az,o+(j-1)*k-ax,z)
goto R
N:base.MemoryCopy(m,aw,o-au,z)
goto O
G:dz=int32(*_u16(a,uint32(aC)))
dA=int32(uint32(dz)>>(uint(l1-8)%32))
*_u8(a,uint32(aA))=uint8(dA)
b1=1
aA=aA+b1
aB=aB-b1
aC=aC+2
goto F
n:b2=u
goto o
a: *_i32(a,uint32(l3)+4)=i
return dr
S:dr= -1
goto a
c:goto S
d:dn=0
if dn<d{goto T
}
do=dn
U:y=l
bH=do
V:if bH!=0{goto W
}
an=c+32
bJ=16
bK=bJ
bL=l-g<<4-bJ
X:if bK==0{goto Y
}
if an!=0{goto Z
}
aa:bK=bK-1
bL=g+bL
goto X
q:v=Fn26111(m,8,c*b)
a=m.M
if v==0{dg=0
goto e
}
b6=0
if b6<b{goto ab
}
b7=b6
ac:aF=b7
h=b5
A=v
ad:if aF!=0{goto ae
}
f=Fn26111(m,8,b)
a=m.M
r=Fn26111(m,8,d)
a=m.M
cC=0
cD=base.B2i32(f!=0)&base.B2i32(r!=cC)
if cD==cC{goto f
}
cE=0
if cE<=c{goto af
}
cF=cE
ag:a3=v
a4=cF
a5=l
ah:if a4==0{goto f
}
cG=0
if cG<b{goto ai
}
cH=cG
aj:a6=a3
a7=cH
a8=f
ak:if a7!=0{goto al
}
cJ=0
cK=4
cL=b+b&1-cK
if cK<=cL{goto am
}
c3=1
c4=b-c3
bs=r
ae=cJ
bt=c3
an:if b<=ae{goto g
}
af= -8
ag=bt
ah=ae
bu=64
ao:if af!=0{goto ap
}
c9=bu>>7
da=0
if da<c9{goto aq
}
bv=da
ar:if 255<=bv{goto as
}
db=bv
at: *_u8(a,uint32(bs))=uint8(db)
dc=2
bs=bs+1
ae=ae+dc
bt=bt+dc
goto an
e:if dg!=0{goto d
}
goto c
ab:b7=b
goto ac
ae:b8=0
b9=4
ca=e+e&1-b9
if b9<=ca{goto au
}
cs=1
ct=e-cs
aZ=A
O=b8
a0=cs
av:if e<=O{goto h
}
P= -8
Q=a0
R=O
a1=64
aw:if P!=0{goto ax
}
cy=a1>>7
cz=0
if cz<cy{goto ay
}
a2=cz
az:if 255<=a2{goto aA
}
cA=a2
aB: *_u8(a,uint32(aZ))=uint8(cA)
cB=2
aZ=aZ+1
O=O+cB
a0=a0+cB
goto av
aC:aF=aF-1
h=h+b4
A=c+A
goto ad
h:goto aC
au:cb=1
B=A
w=b8
aG=h
C=cb+h
aH=cb
aD:if w<4{goto aE
}
G=B
H=w
I=aG
aL=C
aM=aH
aF:if H<ca{goto aG
}
cj=e-1
aQ=G
aR=H
aS=I
aT=aM
aH:if e<=aR{goto h
}
K= -8
L=aT
aU=aS
aV=64
aI:if K!=0{goto aJ
}
cm=aV>>7
cn=0
if cn<cm{goto aK
}
aW=cn
aL:if 255<=aW{goto aM
}
co=aW
aN: *_u8(a,uint32(aQ))=uint8(co)
aX=2
aQ=aQ+1
aR=aR+aX
aS=aS+aX
aT=aT+aX
goto aH
aE:D= -8
E=w
aI=C
aJ=64
aO:if D!=0{goto aP
}
cf=aJ>>7
cg=0
if cg<cf{goto aQ
}
aK=cg
aR:if 255<=aK{goto aS
}
ch=aK
aT: *_u8(a,uint32(B))=uint8(ch)
F=2
B=B+1
w=w+F
aG=aG+F
C=C+F
aH=aH+F
goto aD
aP:dC=int32(*_i16(a,uint32(D)+uint32(_consts[112])))
dD=int32(*_u8(a,uint32(aI)))
cc=0
if cc<E{goto aU
}
cd=cc
aV:dE=int32(*_u8(a,uint32(h+cd)))
ce=1
D=D+2
E=E-ce
aI=aI+ce
aJ=dC*(dD+dE)+aJ
goto aO
aU:cd=E
goto aV
aQ:aK=cf
goto aR
aS:ch=255
goto aT
aW:cp=aP>>7
cq=0
if cq<cp{goto aX
}
aY=cq
aY:if 255<=aY{goto aZ
}
cr=aY
a0: *_u8(a,uint32(G))=uint8(cr)
N=2
G=G+1
H=H+N
I=I+N
aL=aL+N
aM=aM+N
goto aF
aG:J= -8
aN=aL
aO=I
aP=64
a1:if J==0{goto aW
}
dF=int32(*_i16(a,uint32(J)+uint32(_consts[112])))
dG=int32(*_u8(a,uint32(aN)))
dH=int32(*_u8(a,uint32(aO)))
ci=1
J=J+2
aN=aN+ci
aO=aO-ci
aP=dF*(dG+dH)+aP
goto a1
aJ:dI=int32(*_i16(a,uint32(K)+uint32(_consts[112])))
if L<cj{goto a2
}
ck=cj
a3:dJ=int32(*_u8(a,uint32(h+ck)))
dK=int32(*_u8(a,uint32(aU)))
cl=1
K=K+2
L=L+cl
aU=aU-cl
aV=dI*(dJ+dK)+aV
goto aI
a2:ck=L
goto a3
aK:aW=cm
goto aL
aM:co=255
goto aN
aX:aY=cp
goto aY
aZ:cr=255
goto a0
ax:dL=int32(*_i16(a,uint32(P)+uint32(_consts[112])))
if Q<ct{goto a4
}
cu=ct
a5:dM=int32(*_u8(a,uint32(h+cu)))
cv=0
if cv<R{goto a6
}
cw=cv
a7:dN=int32(*_u8(a,uint32(h+cw)))
cx=1
P=P+2
Q=Q+cx
R=R-cx
a1=dL*(dM+dN)+a1
goto aw
a4:cu=Q
goto a5
a6:cw=R
goto a7
ay:a2=cy
goto az
aA:cA=255
goto aB
f:if f!=0{goto a8
}
a9:if r!=0{goto ba
}
bb:if v!=0{goto bc
}
bd:dg=cD
goto e
af:cF=c
goto ag
ai:cH=b
goto aj
al:dO=int32(*_u8(a,uint32(a6)))
*_u8(a,uint32(a8))=uint8(dO)
cI=1
a6=a6+c
a7=a7-cI
a8=a8+cI
goto ak
be:dd=0
if dd<d{goto bf
}
de=dd
bg:bw=a5
bx=de
by=r
bh:if bx!=0{goto bi
}
bz=1
a3=a3+bz
a4=a4-bz
a5=a5+bz
goto ah
g:goto be
am:cM=1
S=r
x=cJ
a9=f
T=cM+f
ba=cM
bj:if x<4{goto bk
}
X=S
Y=x
Z=a9
be=T
bf=ba
bl:if Y<cL{goto bm
}
cU=b-1
bj=X
bk=Y
bl=Z
bm=bf
bn:if b<=bk{goto g
}
ab= -8
ac=bm
bn=bl
bo=64
bo:if ab!=0{goto bp
}
cX=bo>>7
cY=0
if cY<cX{goto bq
}
bp=cY
br:if 255<=bp{goto bs
}
cZ=bp
bt: *_u8(a,uint32(bj))=uint8(cZ)
bq=2
bj=bj+1
bk=bk+bq
bl=bl+bq
bm=bm+bq
goto bn
bk:U= -8
V=x
bb=T
bc=64
bu:if U!=0{goto bv
}
cQ=bc>>7
cR=0
if cR<cQ{goto bw
}
bd=cR
bx:if 255<=bd{goto by
}
cS=bd
bz: *_u8(a,uint32(S))=uint8(cS)
W=2
S=S+1
x=x+W
a9=a9+W
T=T+W
ba=ba+W
goto bj
bv:dP=int32(*_i16(a,uint32(U)+uint32(_consts[112])))
dQ=int32(*_u8(a,uint32(bb)))
cN=0
if cN<V{goto bA
}
cO=cN
bB:dR=int32(*_u8(a,uint32(f+cO)))
cP=1
U=U+2
V=V-cP
bb=bb+cP
bc=dP*(dQ+dR)+bc
goto bu
bA:cO=V
goto bB
bw:bd=cQ
goto bx
by:cS=255
goto bz
bC:c0=bi>>7
c1=0
if c1<c0{goto bD
}
br=c1
bE:if 255<=br{goto bF
}
c2=br
bG: *_u8(a,uint32(X))=uint8(c2)
ad=2
X=X+1
Y=Y+ad
Z=Z+ad
be=be+ad
bf=bf+ad
goto bl
bm:aa= -8
bg=be
bh=Z
bi=64
bH:if aa==0{goto bC
}
dS=int32(*_i16(a,uint32(aa)+uint32(_consts[112])))
dT=int32(*_u8(a,uint32(bg)))
dU=int32(*_u8(a,uint32(bh)))
cT=1
aa=aa+2
bg=bg+cT
bh=bh-cT
bi=dS*(dT+dU)+bi
goto bH
bp:dV=int32(*_i16(a,uint32(ab)+uint32(_consts[112])))
if ac<cU{goto bI
}
cV=cU
bJ:dW=int32(*_u8(a,uint32(f+cV)))
dX=int32(*_u8(a,uint32(bn)))
cW=1
ab=ab+2
ac=ac+cW
bn=bn-cW
bo=dV*(dW+dX)+bo
goto bo
bI:cV=ac
goto bJ
bq:bp=cX
goto br
bs:cZ=255
goto bt
bD:br=c0
goto bE
bF:c2=255
goto bG
ap:dY=int32(*_i16(a,uint32(af)+uint32(_consts[112])))
if ag<c4{goto bK
}
c5=c4
bL:dZ=int32(*_u8(a,uint32(f+c5)))
c6=0
if c6<ah{goto bM
}
c7=c6
bN:d0=int32(*_u8(a,uint32(f+c7)))
c8=1
af=af+2
ag=ag+c8
ah=ah-c8
bu=dY*(dZ+d0)+bu
goto ao
bK:c5=ag
goto bL
bM:c7=ah
goto bN
aq:bv=c9
goto ar
as:db=255
goto at
bf:de=d
goto bg
bi:d1=int32(*_u8(a,uint32(by)))
*_u8(a,uint32(bw))=uint8(d1)
df=1
bw=bw+g
bx=bx-df
by=by+df
goto bh
a8:d2= *_i32(a,uint32(f-4))
Fn38023(m,d2)
a=m.M
goto a9
ba:d3= *_i32(a,uint32(r-4))
Fn38023(m,d3)
a=m.M
goto bb
bc:d4= *_i32(a,uint32(v-4))
Fn38023(m,d4)
a=m.M
goto bd
bO:if di==0{goto c
}
goto d
b:Fn26114(m,ai)
a=m.M
Fn26114(m,aj)
a=m.M
Fn26114(m,al)
a=m.M
Fn26114(m,am)
a=m.M
goto bO
r:dh=e
goto s
t:dk=b
goto u
w:dl=0
if dl<c{goto bP
}
dm=dl
bQ:bD=dm
bE=l
bF=ai
bR:if bD==0{goto b
}
Fn26157(m,bF,c,b,al)
a=m.M
Fn26160(m,al,b,am,d,aj)
a=m.M
Fn26158(m,bE,g,d,am)
a=m.M
bG=1
bD=bD-bG
bE=bE+bG
bF=bF+bG
goto bR
bP:dm=c
goto bQ
bS:aD=aD+16
aE=aE-1
goto p
T:do=d
goto U
W:dp=y-16
d7=int64(*_u8(a,uint32(y)))
dv=72340172838076673
dw=d7*dv
*_i64(a,uint32(dp))=dw
*_i64(a,uint32(dp)+8)=dw
bI=c+y
dq=1
d8=int64(*_u8(a,uint32(bI-dq)))
dx=d8*dv
*_i64(a,uint32(bI))=dx
*_i64(a,uint32(bI)+8)=dx
y=g+y
bH=bH-dq
goto V
Y:bM=16
bN=bM
bO=d*g+l-bM
bT:if bN==0{goto bS
}
if an!=0{goto bU
}
bV:bN=bN-1
bO=g+bO
goto bT
bU:base.MemoryCopy(m,bO,l+(d-1)*g-bM,an)
goto bV
Z:base.MemoryCopy(m,bL,l-bJ,an)
goto aa
}
func Fn27560(m*base.Module,l0 int32){a:=m.M
var l,ap,N,n,c,O,s,aq,ar,as,at,P,au,e,av,aw int32
var Q,ax,ay,az,R,S,aA,t,u,v,T,aB,aC,w,U,aD int32
var x,y,o,aE,aF,aG,V,aH,f,g,z,W,X,Y,Z,aa int32
var ab,A,ac,p,B,ad,ae,q,r,C,h,i,j,k,aI,b int32
var af,aJ,aK,ag,aL,aM,d,aN,aO,aP,aQ,D,ah,ai,E,aj int32
var ak,aR,aS,aT,al,F,G,H,I,am,J,aU,an,aV,aW,aX int32
var aY,K,ao,L,aZ int32
l=0
ap= *_i32(a,uint32(l0)+uint32(_consts[113]))
N=int32(*_u8(a,uint32(ap)+77))
n= *_i32(a,uint32(l0)+uint32(_consts[114]))
c= *_i32(a,uint32(l0)+uint32(_consts[115]))
O= *_i32(a,uint32(l0)+uint32(_consts[116]))
s= *_i32(a,uint32(l0)+uint32(_consts[117]))
aq= *_i32(a,uint32(l0)+uint32(_consts[118]))
if aq==1{f=n
g=c
goto a
}
ar=int32(*_u8(a,uint32(l0)+uint32(_consts[128])))
if ar==1{f=n
g=c
goto a
}
as=int32(*_u8(a,uint32(l0)+uint32(_consts[129])))
if as!=1{f=n
g=c
goto a
}
at= *_i32(a,uint32(l0)+uint32(_consts[130]))
if N!=0{goto g
}
P=15
h:au= *_i32(a,uint32(l0)+uint32(_consts[131]))
e=(at+7)>>3<<(uint(P)%32)*((au+7)>>3)
av= *_i32(a,uint32(l0)+uint32(_consts[132]))
if uint32(e)<=uint32(av){f=n
g=c
goto a
}
if c!=0{goto i
}
j: *_i32(a,uint32(l0)+uint32(_consts[115]))=0
Q= *_i32(a,uint32(l0)+uint32(_consts[114]))
if Q!=0{goto k
}
l: *_i32(a,uint32(l0)+uint32(_consts[114]))=0
*_i32(a,uint32(l0)+uint32(_consts[132]))=e
ay= *_i32(a,uint32(l0)+uint32(_consts[133]))
az= *_i32(a,uint32(l0)+uint32(_consts[113]))
R= *_i32(a,uint32(az)+36)
S=1
if e!=0{goto m
}
n:t=e*S
u=Fn26112(m,t)
a=m.M
if u==0{goto b
}
if t!=0{goto o
}
p:v=u
q: *_i32(a,uint32(l0)+uint32(_consts[115]))=v
T=1
if v==0{goto r
}
s:w=(int32(int64(ay)+int64(T<<(uint(R)%32)))-T)>>(uint(R)%32)<<12
U=8
if w!=0{goto t
}
u:x=w*U
y=Fn26112(m,x)
a=m.M
if y==0{goto c
}
if x!=0{goto v
}
w:o=y
x: *_i32(a,uint32(l0)+uint32(_consts[114]))=o
if o==0{goto y
}
V=o
z:aH= *_i32(a,uint32(l0)+uint32(_consts[115]))
f=V
g=aH
a:if N!=0{goto A
}
z=3
B:W=l0+243744
X=0
if X<O{goto C
}
Y=X
D:Z=0
if Z<s{goto E
}
aa=Z
F:ab=f
A=l0+442896
ac=g
p=l
B=l
ad=l
ae=l
G:if p!=Y{goto H
}
return
g:P=14
goto h
i:aw= *_i32(a,uint32(c-4))
Fn38023(m,aw)
a=m.M
goto j
k:ax= *_i32(a,uint32(Q-4))
Fn38023(m,ax)
a=m.M
goto l
b:v=0
goto q
m:aA=base.I32_div_u_s(int32(2147418101),e)
if uint32(aA)<uint32(S){goto b
}
goto n
o:base.MemoryFill(m,u,int32(0),t)
goto p
r:aB= *_i32(a,uint32(l0)+uint32(_consts[134]))
Fn26098(m,aB,2,9165150,0)
a=m.M
aC=m.ExcPending
if aC==0{goto s
}
I:return
c:o=0
goto x
t:aD=base.I32_div_u_s(int32(2147418101),w)
if uint32(aD)<uint32(U){goto c
}
goto u
v:base.MemoryFill(m,y,int32(0),x)
goto w
y:aE= *_i32(a,uint32(l0)+uint32(_consts[134]))
Fn26098(m,aE,2,9165106,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto I
}
aG= *_i32(a,uint32(l0)+uint32(_consts[114]))
V=aG
goto z
A:z=1
goto B
C:Y=O
goto D
E:aa=s
goto F
H:q=A
r=0
C=B
h=ab
i=ac
j=ad
k=ae
J:if r==aa{ab=h
A=A+256
ac=i
p=p+1
B=B+s*23792
ad=j
ae=k
goto G
}
aI= *_i32(a,uint32(l0)+uint32(_consts[119]))
b=aI+C
Fn26144(m,b,W,p)
a=m.M
Fn26145(m,b,W,r)
a=m.M
af=0
*_i32(a,uint32(b)+uint32(_consts[120]))=af
*_i64(a,uint32(b)+uint32(_consts[121]))=0
aJ= *_i32(a,uint32(l0)+uint32(_consts[115]))
if aJ==af{F=h
G=i
H=j
I=k
goto d
}
aK= *_i32(a,uint32(l0)+uint32(_consts[114]))
if aK==0{F=h
G=i
H=j
I=k
goto d
}
ag=i+j
*_i32(a,uint32(q))=ag
aL= *_i32(a,uint32(b+4))
aM= *_i32(a,uint32(b))
d=2
aN= *_i32(a,uint32(b+12))
aO= *_i32(a,uint32(b+8))
aP= *_i32(a,uint32(l0)+uint32(_consts[113]))
aQ= *_i32(a,uint32(aP)+36)
D=aQ+d
if z==3{goto K
}
ah=z
L:ai= -1
E=D-4
aj=int32(int64(ai<<(uint(E)%32))^int64(ai))
ak=h+k<<3
*_i32(a,uint32(q)+uint32(_consts[122]))=ak
aR= *_i32(a,uint32(b)+4)
aS= *_i32(a,uint32(b))
aT= *_i32(a,uint32(l0)+uint32(_consts[113]))
al= *_i32(a,uint32(aT)+36)
F=ak
G=ag
H=int32(1)<<(uint(D)%32)<<(uint(D)%32)*ah*(((aN-aO+d)>>(uint(d)%32)+aj)>>(uint(E)%32))*(((aL-aM+d)>>(uint(d)%32)+aj)>>(uint(E)%32))
I=int32(int64(aR+(aS^-1))+int64(int32(1)<<(uint(al)%32)))>>(uint(al)%32)
d:am= *_i32(a,uint32(l0)+uint32(_consts[123]))
J=0
*_u8(a,uint32(b)+uint32(_consts[124]))=uint8(base.B2i32(am==J))
if am!=0{L=J
goto e
}
aU=int32(*_u8(a,uint32(l0)+uint32(_consts[125])))
if aU!=0{L=J
goto e
}
an=0
aV=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
switch aV-1{case 0:goto M
case 1:goto N
default:K=an
}
f:ao=K
O:L=base.B2i32(ao==0)
e: *_u8(a,uint32(b)+uint32(_consts[124]))=uint8(L)
aZ= *_i32(a,uint32(l0)+uint32(_consts[135]))
base.MemoryCopy(m,b+32,aZ,int32(21244))
q=q+4
r=r+1
C=C+23792
h=F
i=G
j=H
k=I
goto J
K:ah=d
goto L
M:aX=Fn27563(m,l0)
a=m.M
if aX==0{K=an
goto f
}
aY= *_i32(a,uint32(l0)+uint32(_consts[127]))
K=base.B2i32(uint32(aY)<2)
goto f
N:aW=Fn27563(m,l0)
a=m.M
ao=aW
goto O
}
func Fn29204(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int64,l12 int32,l13 int32)int64{a:=m.M
var U,a1,b,j,a2,V,x,W,a3,X,a4,a5,a6,a7,Y,a8 int32
var Z,aa,a9,ab,cX,ba,ac,bb,bc,bd,ad,be,bf,ae,af,bg int32
var bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,ag int32
var bw,bx,y,by,k,ah,ai,aj,bz,l,z,cY,A,B,C,ak int32
var al,am,cZ,n,D,c0,E,bA,an,c1,F,bB,bC,bD,ao,ap int32
var aq,ar,as,at,au,av,c2,c3,bE,bF,bG,bH,bI,aw,ax,d int32
var bJ,o,G,c4,p,H,e,ay,c5,q,I,c6,r,az,c,bK int32
var bL,bM,bN,c7,J,f,aA,bO,bP,c8,bQ,c9,bR,K,g,bS int32
var bT,bU,L,s,bV,bW,bX,bY,N,t,bZ,b0,b1,b2,b3,h int32
var b4,aB,u,b5,b6,b7,aC,v,aD,aE,O,P,da,db,dc,b8 int32
var b9,ca,aF,dd,cb,de,df,dg,cc,cd,dh,ce,cf,cg,aG,ch int32
var ci,cj,ck,cl,cm,di,dj,aH,cn,co,cp,Q,aI,aJ,w,aK int32
var cq,dk,aL,cr,cs,ct,dl,cu,aM,dm,R,cv,cw,cx,aN,aO int32
var aP,aQ,aR,aS,aT,aU,dn,do,cy,cz,aV,cA int32
var cB,cC,i,cD,cE,cF,aW,cG,cH,cI,aX,cJ,aY,S,cK,cL int64
var cM,cN,aZ,T,cO,cP,dp,dq,cQ,dr,cR,cS,ds,dt,du,cT int64
var cU,cV,cW,a0 int64
_,_,_,_=cY,c0,c4,c6
U=0
cB=0
a1=m.G0
b=(a1-2112)& -32
m.G0=b
j= *_i32(a,uint32(l0)+8)
if j<=U{ag=U
goto c
}
a2=32768
if uint32(j)<=uint32(a2){goto g
}
V=j
h:x= *_i32(a,uint32(l0)+12)
W=base.I32_clz(j)
a3=int32(-2147483648)>>(uint(W)%32)+j
X=W^31
if 9<=uint32(X){goto i
}
a6=a3<<(uint(8-X)%32)
j:cC=1
i=base.I64_extend_i32_u(X+14)
cD=int64(uint64(cC<<(uint(i)%64))>>(uint(cC)%64))
a7= -32768
if x<=a7{goto k
}
Y=x
l:a8=98303
if uint32(a8)<=uint32(V){goto m
}
Z=V
n:cE=int64(*_i32(a,uint32(l0)+16))
cF=int64(*_i16(a,uint32(a6<<1)+uint32(_consts[136])))
aW=cE*cF<<16
if aW<0{goto o
}
cG=int64(uint64(cD+aW)>>(uint(i)%64))
p:aa=base.I32_wrap_i64(cG)
a9= -32768
cH=1
cI=int64(uint64(cH<<(uint(i)%64))>>(uint(cH)%64))
if a9<aa{goto q
}
ab=a9
r:cX= *_i32(a,uint32(l0)+20)
aX=cF*base.I64_extend_i32_s(x)*cE
if aX<0{goto s
}
cJ=int64(uint64(cI+aX)>>(uint(i)%64))
t:ba=cX-base.I32_wrap_i64(cJ)
if ba<=32768{goto u
}
ac=ba
v:bb=base.I32_extend16_s(Z)
if Z&32768!=0{goto w
}
bc=int32(uint32(bb+32)>>6)
x:bd=32767
if Y<32767{goto y
}
ad=bd
z:be=bc<<6
*_u16(a,uint32(l0)+24)=uint16(be)
if x<0{goto A
}
bf=int32(uint32(ad+32)>>6)
B:if ab<bd{goto C
}
ae=32767
D:if ac<98303{goto E
}
af=98303
F:bg=bf<<6
*_u16(a,uint32(l0)+26)=uint16(bg)
if aa<0{goto G
}
bh=int32(uint32(ae+32)>>6)
H:bi=bh<<6
*_u16(a,uint32(l0)+28)=uint16(bi)
bj=base.I32_extend16_s(af)
if af&32768!=0{goto I
}
bk=int32(uint32(bj+32)>>6)
J:bl=bk<<6
*_u16(a,uint32(l0)+30)=uint16(bl)
bm=base.I32_extend16_s(bg)
bn=31
bo=bm>>(uint(bn)%32)
bp=base.I32_extend16_s(be)
bq=bp>>(uint(bn)%32)
if uint32((bm^bo-bo)*7+(bp^bq-bq)<<2)<=65535{goto K
}
L:ag=0
c:if ag==0{goto a
}
if l1!=0{goto M
}
cN=0
*_i64(a,uint32(b)+2096)=cN
*_i64(a,uint32(b)+2088)=11
*_i64(a,uint32(b)+2080)=12884901888
*_i64(a,uint32(b)+2072)=cN
aw=l7
ax=l12
aZ=cB
d=U
N:if l10<=d{a0=aZ
goto b
}
bJ=l5-d
if l10<bJ{goto O
}
o=bJ
P:G=32
c4=base.B2i32(o<G)
if o<G{goto Q
}
p=G
R:H=l4
e=0
T=aZ
ay=ax
S:if e<l9{goto T
}
aw=aw+l8<<5
ax=ax+l13
aZ=T
d=d+32
goto N
b:m.G0=a1
return a0
a:a0=9223372036854775807
goto b
g:V=a2
goto h
i:a4=1
a5=23-W
a6=(int32(uint32(a4<<(uint(a5)%32))>>(uint(a4)%32))+a3)>>(uint(a5)%32)
goto j
k:Y=a7
goto l
m:Z=a8
goto n
o:cG=0-int64(uint64(cD-aW)>>(uint(i)%64))
goto p
q:ab=aa
goto r
s:cJ=0-int64(uint64(cI-aX)>>(uint(i)%64))
goto t
u:ac=32768
goto v
w:bc=0-int32(uint32(32-bb)>>6)
goto x
y:ad=Y
goto z
A:bf=0-int32(uint32(32-ad)>>6)
goto B
C:ae=ab
goto D
E:af=ac
goto F
G:bh=0-int32(uint32(32-ae)>>6)
goto H
I:bk=0-int32(uint32(32-bj)>>6)
goto J
K:br=base.I32_extend16_s(bl)
bs=31
bt=br>>(uint(bs)%32)
bu=base.I32_extend16_s(bi)
bv=bu>>(uint(bs)%32)
if uint32(br^bt-bt+(bu^bv-bv))<16384{ag=1
goto c
}
goto L
M: *_i64(a,uint32(b)+2084)=47244640259
*_i32(a,uint32(b)+2096)=0
bw=l7<<1
if 11<=l2{goto U
}
V:bx=1
y=0
*_i32(a,uint32(b)+2092)=y
*_i32(a,uint32(b)+2080)=y
*_i64(a,uint32(b)+2072)=0
*_i32(a,uint32(b)+2100)=y
by=l8<<6
k=y
ah=l12
aY=cB
ai=bw
aj=bw
W:if l10<=k{a0=aY
goto b
}
bz=l5-k
if l10<bz{goto X
}
l=bz
Y:z=32
cY=base.B2i32(l<z)
if l<z{goto Z
}
A=z
aa:B=l4
C=0
ak=ai
S=aY
al=ah
am=aj
ab:if C<l9{goto ac
}
k=k+32
ah=ah+l13
aY=S
ai=ai+by
aj=aj+by
goto W
U: *_i32(a,uint32(b)+2088)=21-l2
*_i32(a,uint32(b)+2084)=l2-7
goto V
X:l=l10
goto Y
Z:A=l
goto aa
ac:cZ=int32(*_u8(a,uint32(al)))
if cZ!=0{goto ad
}
cM=S
ae:bH= -64
bI=32
B=B-bI
C=C+bI
ak=ak-bH
S=cM
al=al+1
am=am-bH
goto ab
ad:if l9<B{goto af
}
n=B
ag:D=32
c0=base.B2i32(n<D)
if n<D{goto ah
}
E=D
ai:bA=0
Fn26223(m,l0,l3<<(uint(bx)%32),l4,l5,l6,b,C,k,E,A,32,bA,bA,l2,b+2072)
a=m.M
if l<z{goto d
}
if n<D{goto d
}
an=32
c1=Fn28315(m,int32(uint32(b)>>(uint(bx)%32)),an,int32(uint32(am)>>1),l8,an,an)
a=m.M
cK=base.I64_extend_i32_u(c1)
aj:cL=cK+S
if l11<cL{goto a
}
cM=cL
goto ae
af:n=l9
goto ag
ah:E=n
goto ai
d:F=0
if F<A{goto ak
}
bB=F
al:bC=0
if bC<E{goto am
}
bD=bC
an:ao=b
ap=ak
aq=F
ar=F
ao:if ar!=bB{goto ap
}
cK=base.I64_extend_i32_s(aq)
goto aj
ak:bB=A
goto al
am:bD=E
goto an
ap:as=ap
at=ao
au=bD
av=aq
aq:if au==0{ao=ao+64
ap=ap+l8<<1
aq=av
ar=ar+1
goto ao
}
c2=int32(*_u16(a,uint32(as)))
c3=int32(*_u16(a,uint32(at)))
bE=c2-c3
bF=bE>>31
bG=2
as=as+bG
at=at+bG
au=au-1
av=bE^bF-bF+av
goto aq
O:o=l10
goto P
Q:p=o
goto R
T:c5=int32(*_u8(a,uint32(ay)))
if c5!=0{goto ar
}
cW=T
as:cA=32
H=H-cA
e=e+cA
T=cW
ay=ay+1
goto S
ar:if l9<H{goto at
}
q=H
au:I=32
c6=base.B2i32(q<I)
if q<I{goto av
}
r=I
aw:az=0
c=b+2072
bK=int32(*_i16(a,uint32(l0)+24))
bL=int32(*_i16(a,uint32(l0)+26))
bM=int32(*_i16(a,uint32(l0)+28))
bN=int32(*_i16(a,uint32(l0)+30))
c7=m.G0
J=c7-480
m.G0=J
f= *_i32(a,uint32(c)+12)
aA=1
bO=l4-aA
bP=l5-aA
c8= *_i32(a,uint32(c)+24)
if c8!=0{goto ax
}
c9= *_i32(a,uint32(c)+16)
bR=c9
K=14-f
ay:g=1
bS=aA<<(uint(K)%32)>>(uint(g)%32)
bT=2
bU=14-(bR+f)
cO=base.I64_extend_i32_u(az)
L=p
s=d
az:if s<p+d{goto aA
}
m.G0=J+480
cu=aw+e
if o<G{goto e
}
if q<I{goto e
}
aM=32
dm=Fn28201(m,b,aM,cu,l8,aM,aM)
a=m.M
cU=base.I64_extend_i32_u(dm)
aB:cV=cU+T
if l11<cV{goto a
}
cW=cV
goto as
at:q=l9
goto au
av:r=q
goto aw
ax:bQ= *_i32(a,uint32(c)+16)
bR=bQ
K=bQ
goto ay
aA:bV=8
if bV<=L{goto aC
}
bW=L
aD:bX=bW-4
if bX<= -4{goto aE
}
bY=bX
aF:cP=base.I64_extend_i32_s((s+4)<<(uint(az)%32))
N=r
t=e
aG:if e+r<=t{goto aH
}
b0=8
if b0<=N{goto aI
}
b1=N
aJ:b2=b1-4
if b2<= -4{goto aK
}
b3=b2
aL:dp=int64(*_i32(a,uint32(l0)))
dq=int64(*_i32(a,uint32(l0)+12))
cQ=base.I64_extend_i32_s((t+4)<<(uint(az)%32))
dr=int64(*_i32(a,uint32(l0)+8))
cR=(dp+(dq*cP+cQ*dr))>>(uint(cO)%64)
cS=16
ds=int64(*_i32(a,uint32(l0)+4))
dt=int64(*_i32(a,uint32(l0)+20))
du=int64(*_i32(a,uint32(l0)+16))
cT=(ds+(dt*cP+du*cQ))>>(uint(cO)%64)
h= -7
aM:if h==8{goto aN
}
aH=base.I32_wrap_i64(int64(uint64(cT)>>(uint(cS)%64)))+h
if aH<bP{goto aO
}
cn=bP
aP:co=0
if co<=aH{goto aQ
}
cp=co
aR:Q= -4
aI=base.I32_wrap_i64(int64(uint64(cR)>>(uint(cS)%64)))-7
aJ=(h+4)*bL+(base.I32_wrap_i64(cR)&65532-(bK+bL)<<(uint(bT)%32))&-64
aS:if Q==4{goto aT
}
w=0
aK=16384
aU:if w==8{goto aV
}
dk=int32(*_i8(a,uint32(w+((aJ+512)>>10<<3+24789408))))
aL=w+aI
if aL<bO{goto aW
}
cr=bO
aX:cs=0
if cs<=aL{goto aY
}
ct=cs
aZ:dl=int32(*_u8(a,uint32(l3+cp*l6+ct)))
w=w+1
aK=dk*dl+aK
goto aU
aC:bW=bV
goto aD
aE:bY= -4
goto aF
aH:bZ=8
L=L-bZ
s=s+bZ
goto az
aI:b1=b0
goto aJ
aK:b3= -4
goto aL
aN:b4=t-e
aB=J
u= -4
a0:if u==bY{goto a1
}
b6=u+(s+(4-d))
b7=b6*32
aC=aB
v= -4
aD=(u+4)*bN+(base.I32_wrap_i64(cT)&65532-(bM+bN)<<(uint(bT)%32))&-64
a2:if v==b3{goto a3
}
aE=aC
O=0
P=g<<(uint(22-f)%32)
a4:if O==8{goto a5
}
di= *_i32(a,uint32(aE))
dj=int32(*_i8(a,uint32(O+((aD+512)>>10<<3+24789408))))
aE=aE+32
O=O+1
P=di*dj+P
goto a4
a1:b5=8
N=N-b5
t=t+b5
goto aG
a3:aB=aB+32
u=u+1
goto a0
a5:da= *_i32(a,uint32(c)+24)
if da!=0{goto a6
}
ci=384
cj=(P+bS)>>(uint(K)%32)
if cj<=ci{goto a7
}
ck=cj
a8:cl=ck-384
if 255<=uint32(cl){goto a9
}
cm=cl
ba: *_u8(a,uint32(b+b4+b7+v+4))=uint8(cm)
f:aC=aC+4
v=v+1
aD=aD+bM
goto a2
a6:db= *_i32(a,uint32(c)+4)
dc= *_i32(a,uint32(c)+8)
b8=1
b9=v+(b4+4)
ca=db+dc*b6<<(uint(b8)%32)+b9<<(uint(b8)%32)
aF=(P+bS)>>(uint(K)%32)
dd= *_i32(a,uint32(c))
if dd==0{*_u16(a,uint32(ca))=uint16(aF)
goto f
}
cb=int32(*_u16(a,uint32(ca)))
de= *_i32(a,uint32(c)+28)
if de!=0{goto bb
}
cc=(aF+cb)>>1
bc:cd= -1
dh= *_i32(a,uint32(c)+16)
ce=dh+f
cf=int32(int64(int32(int64(cc+g<<(uint(bU)%32)>>(uint(g)%32))+int64(cd<<(uint(22-ce)%32))))+int64(cd<<(uint(21-ce)%32)))>>(uint(bU)%32)
cg=0
if cg<cf{goto bd
}
aG=cg
be:if 255<=aG{goto bf
}
ch=aG
bg: *_u8(a,uint32(b+b7+b9))=uint8(ch)
goto f
bb:df= *_i32(a,uint32(c)+36)
dg= *_i32(a,uint32(c)+32)
cc=(df*aF+dg*cb)>>4
goto bc
bd:aG=cf
goto be
bf:ch=255
goto bg
a7:ck=ci
goto a8
a9:cm=255
goto ba
aO:cn=aH
goto aP
aQ:cp=cn
goto aR
aT:h=h+1
goto aM
aV: *_i32(a,uint32(J+h<<5+Q<<2+240))=(aK+g<<(uint(f)%32)>>(uint(g)%32))>>(uint(f)%32)
cq=1
Q=Q+cq
aI=aI+cq
aJ=aJ+bK
goto aS
aW:cr=aL
goto aX
aY:ct=cr
goto aZ
e:R=0
if R<p{goto bh
}
cv=R
bi:cw=0
if cw<r{goto bj
}
cx=cw
bk:aN=b
aO=cu
aP=R
aQ=R
bl:if aQ!=cv{goto bm
}
cU=base.I64_extend_i32_s(aP)
goto aB
bh:cv=p
goto bi
bj:cx=r
goto bk
bm:aR=aN
aS=cx
aT=aP
aU=aO
bn:if aS==0{aN=aN+32
aO=aO+l8
aP=aT
aQ=aQ+1
goto bl
}
dn=int32(*_u8(a,uint32(aU)))
do=int32(*_u8(a,uint32(aR)))
cy=dn-do
cz=cy>>31
aV=1
aR=aR+aV
aS=aS-aV
aT=aT+(cy^cz-cz)
aU=aU+aV
goto bn
}
func Fn29612(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){a:=m.M
var p,j,q,r,c,k,s,F,l int64
var ay,b,t,G,az,aA,aB,d,e,u,v,w,x,aC,aD,aE int32
var f,g,h,H,I,J,K,aF,L,N,y,O,P,z,Q,R int32
var S,aG,T,U,A,V,W,X,Y,Z,B,aH,aI,aJ,aK,aa int32
var ab,n,aL,aM,aN,aO,ac,aP,aQ,ad,ae,aR,af,ag,i,aS int32
var ah,o,ai int32
var C,D,aj,ak,al,am,E,an,ao,ap,aq,ar,aT,aU,as,aV float64
var at,au,av,aW,aw,ax float64
_=aS
p=0
ay=m.G0
b=ay-32
m.G0=b
t=2
G=l4<<3
az= *_i32(a,uint32(l3)+4048)
aA= *_i32(a,uint32(az))
aB=int32(*_i8(a,uint32(aA)+16))
d=l4
e=l3+l4*1336
j=p
u=l4*72
v=l10+l4<<(uint(t)%32)
w=l11+G
x=l12+G
q=p
r=p
c:if l5<d{goto a
}
if d!=0{goto d
}
e:aD= *_i32(a,uint32(e+24))
aE= *_i32(a,uint32(e+20))
f=int32(*_u8(a,uint32(aD+(l1<<(uint(t)%32)+24791040+aE<<1))))
g=int32(*_u8(a,uint32(f)+uint32(_consts[137])))
h=int32(*_u8(a,uint32(f)+uint32(_consts[138])))
H=b+12
I=b+8
J= *_i32(a,uint32(l2)+uint32(_consts[139]))
if 0<=J{goto f
}
aF=int32(*_u8(a,uint32(f)+uint32(_consts[138])))
L=1
N= *_i32(a,uint32(l2+d*1336+248))
y=aF-(L<<(uint(N)%32)>>(uint(L)%32)-J)>>(uint(N)%32)
if y<h{goto g
}
O=h
h:P=0
if P<=y{goto i
}
z=P
j:Q= *_i32(a,uint32(l2)+uint32(_consts[140]))
if 0<=Q{Y=g
Z=z
goto k
}
R=z
S=Q
l:aG=int32(*_u8(a,uint32(f)+uint32(_consts[137])))
T=1
U= *_i32(a,uint32(l2+d*1336+244))
A=aG-(T<<(uint(U)%32)>>(uint(T)%32)-S)>>(uint(U)%32)
if A<g{goto m
}
V=g
n:W=0
if W<=A{goto o
}
X=W
p:Y=X
Z=R
k: *_i32(a,uint32(H))=Y
*_i32(a,uint32(I))=Z
q:B=l2+u
aH= *_i32(a,uint32(B+24))
aI= *_i32(a,uint32(B+40))
aJ= *_i32(a,uint32(e+28))
aK= *_i32(a,uint32(e+44))
aa= *_i32(a,uint32(b)+8)
ab= *_i32(a,uint32(b)+12)
n=Fn29554(m,l0,l2,aH,aI,aJ,aK,f,h,g,aa,ab)
a=m.M
aL=m.ExcPending
if aL!=0{goto r
}
aM= *_i32(a,uint32(l2)+uint32(_consts[141]))
aN=int32(*_u8(a,uint32(aM)+140))
if aN&8!=0{goto s
}
ac=3
t:c=base.I64_extend_i32_u(n)
if n==0{goto u
}
C=base.F64_convert_i32_s(aa*ab)
D=base.F64_div(base.F64_convert_i32_u(n),C)
aP= *_i32(a,uint32(B+68))
aQ=int32(*_i16(a,uint32(aP)+2))
ad=aQ>>(uint(ac)%32)
aj=base.F64_convert_i32_u(ad)
if 1<ad{goto v
}
ak=float64(1)
w:al=Fn37884(m,base.F64_div(D,ak))
a=m.M
ae=b+16
aR=int32(*_u8(a,uint32(f)+uint32(_consts[142])))
am=float64(-14.999999)
if base.F64_gt(al,am)!=0{goto x
}
E=am
y:an=float64(15.999999)
if base.F64_lt(E,an)!=0{goto z
}
ao=an
A:ap=base.F64_add(ao,float64(15.5))
aq=base.F64_add(ap,ap)
af=base.I32_trunc_sat_f64_s(base.F64_floor(aq))
ag=af<<3-8
ar=base.F64_sub(aq,base.F64_convert_i32_s(af))
aT=Fn29534(m,aR*520+ag+25559136,ar)
a=m.M
*_f64(a,uint32(ae))=aT
aU=Fn29534(m,base.F64_gt(D,float64(16))*520+ag+25561216,ar)
a=m.M
*_f64(a,uint32(ae)+8)=aU
as=float64(0)
aV= *_f64(a,uint32(b)+16)
at=base.F64_mul(aV,C)
if base.F64_lt(at,as)!=0{goto B
}
au=at
C:i=base.I32_trunc_sat_f64_s(base.F64_add(au,float64(0.5)))
if i==0{goto D
}
av=float64(0)
aW= *_f64(a,uint32(b)+24)
aw=base.F64_mul(base.F64_mul(D,aW),C)
if base.F64_lt(aw,av)!=0{goto E
}
ax=aw
F:k=base.I64_trunc_sat_f64_s(base.F64_add(ax,float64(0.5)))
s=int64(*_i32(a,uint32(l2)+uint32(_consts[143])))
aS=base.B2i32(k<<7+(s*base.I64_extend_i32_s(i)+256)>>9<c<<11)
if k<<7+(s*base.I64_extend_i32_s(i)+256)>>9<c<<11{goto G
}
F=c<<4
H:if k<<7+(s*base.I64_extend_i32_s(i)+256)>>9<c<<11{goto I
}
ah=0
J:l=F
o=ah
b:if d==0{goto K
}
L:if l10!=0{goto M
}
N:if l11!=0{goto O
}
P:if l12!=0{goto Q
}
R:ai=8
d=d+1
e=e+1336
j=base.I64_extend_i32_s(o)+j
u=u+72
v=v+4
w=w+ai
x=x+ai
q=c+q
r=l+r
goto c
S:if l8!=0{goto T
}
U:if l9!=0{goto V
}
W: *_i64(a,uint32(l7))=r
*_u32(a,uint32(l6))=uint32(j)
m.G0=b+32
return
a:goto S
d:aC=int32(*_u8(a,uint32(l3)+12))
if aC!=1{goto a
}
goto e
X: *_i32(a,uint32(I))=h
*_i32(a,uint32(H))=g
goto q
f:K= *_i32(a,uint32(l2)+uint32(_consts[140]))
if 0<=K{goto X
}
R=h
S=K
goto l
g:O=y
goto h
i:z=O
goto j
m:V=A
goto n
o:X=V
goto p
r:return
s:aO= *_i32(a,uint32(l2)+uint32(_consts[144]))
ac=aO-5
goto t
u:l=0
o=0
goto b
v:ak=base.F64_mul(aj,aj)
goto w
x:E=al
goto y
z:ao=E
goto A
B:au=as
goto C
D:l=c<<4
o=0
goto b
E:ax=av
goto F
G:F=k
goto H
I:ah=i
goto J
K: *_i32(a,uint32(l2+aB<<(uint(t)%32))+uint32(_consts[145]))=n
goto L
M: *_i32(a,uint32(v))=o
goto N
O: *_i64(a,uint32(w))=c
goto P
Q: *_i64(a,uint32(x))=l
goto R
T: *_u8(a,uint32(l8))=uint8(base.B2i32(j==0))
goto U
V: *_i64(a,uint32(l9))=q<<4
goto W
}
func Fn29875(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,aB,i,C,b,j,D,aC,d,e,E,k,F,aD,c,G int32
var H,l,I,aE,J,K,n,L,aF,N,O,o,P,aG,Q,f int32
var R,S,p,T,aH,U,V,q,W,aI,X,Y,r,Z,aJ,aa int32
var ab,s,ac,aK,g,ad,ae,t,af,aL,ag,ah,u,ai,aM,aj int32
var ak,v,al,aN,am,an,w,ao,aO,h,ap,aq,x,ar,aP,as int32
var at,y,au,aQ,av,aw,z,ax,aR,ay,az,A,aA int32
B=0
aB=int32(*_u8(a,uint32(l1)+32))
i=int32(*_i16(a,uint32(l0)+2))
C=16
b=i*20091>>(uint(C)%32)+i
j=int32(*_i16(a,uint32(l0)+8))
D=j*35468>>(uint(C)%32)
aC=int32(*_i16(a,uint32(l0)))
d=aC+4
e=D+d
E=aB+(b+e)>>3
if B<E{k=E
}else{k=B
}
if 255<=k{F=255
}else{F=k
}
*_u8(a,uint32(l1)+32)=uint8(F)
aD=int32(*_u8(a,uint32(l1)+33))
c=i*35468>>16
G=aD+(e+c)>>3
H=0
if H<G{l=G
}else{l=H
}
if 255<=l{I=255
}else{I=l
}
*_u8(a,uint32(l1)+33)=uint8(I)
aE=int32(*_u8(a,uint32(l1)+34))
J=aE+(e-c)>>3
K=0
if K<J{n=J
}else{n=K
}
if 255<=n{L=255
}else{L=n
}
*_u8(a,uint32(l1)+34)=uint8(L)
aF=int32(*_u8(a,uint32(l1)+35))
N=aF+(e-b)>>3
O=0
if O<N{o=N
}else{o=O
}
if 255<=o{P=255
}else{P=o
}
*_u8(a,uint32(l1)+35)=uint8(P)
aG=int32(*_u8(a,uint32(l1)))
Q=j+j*20091>>16
f=Q+d
R=aG+(f+b)>>3
S=0
if S<R{p=R
}else{p=S
}
if 255<=p{T=255
}else{T=p
}
*_u8(a,uint32(l1))=uint8(T)
aH=int32(*_u8(a,uint32(l1)+1))
U=aH+(c+f)>>3
V=0
if V<U{q=U
}else{q=V
}
if 255<=q{W=255
}else{W=q
}
*_u8(a,uint32(l1)+1)=uint8(W)
aI=int32(*_u8(a,uint32(l1)+2))
X=aI+(f-c)>>3
Y=0
if Y<X{r=X
}else{r=Y
}
if 255<=r{Z=255
}else{Z=r
}
*_u8(a,uint32(l1)+2)=uint8(Z)
aJ=int32(*_u8(a,uint32(l1)+3))
aa=aJ+(f-b)>>3
ab=0
if ab<aa{s=aa
}else{s=ab
}
if 255<=s{ac=255
}else{ac=s
}
*_u8(a,uint32(l1)+3)=uint8(ac)
aK=int32(*_u8(a,uint32(l1)+64))
g=d-D
ad=aK+(b+g)>>3
ae=0
if ae<ad{t=ad
}else{t=ae
}
if 255<=t{af=255
}else{af=t
}
*_u8(a,uint32(l1)+64)=uint8(af)
aL=int32(*_u8(a,uint32(l1)+65))
ag=aL+(c+g)>>3
ah=0
if ah<ag{u=ag
}else{u=ah
}
if 255<=u{ai=255
}else{ai=u
}
*_u8(a,uint32(l1)+65)=uint8(ai)
aM=int32(*_u8(a,uint32(l1)+66))
aj=aM+(g-c)>>3
ak=0
if ak<aj{v=aj
}else{v=ak
}
if 255<=v{al=255
}else{al=v
}
*_u8(a,uint32(l1)+66)=uint8(al)
aN=int32(*_u8(a,uint32(l1)+67))
am=aN+(g-b)>>3
an=0
if an<am{w=am
}else{w=an
}
if 255<=w{ao=255
}else{ao=w
}
*_u8(a,uint32(l1)+67)=uint8(ao)
aO=int32(*_u8(a,uint32(l1)+96))
h=d-Q
ap=aO+(h+b)>>3
aq=0
if aq<ap{x=ap
}else{x=aq
}
if 255<=x{ar=255
}else{ar=x
}
*_u8(a,uint32(l1)+96)=uint8(ar)
aP=int32(*_u8(a,uint32(l1)+97))
as=aP+(c+h)>>3
at=0
if at<as{y=as
}else{y=at
}
if 255<=y{au=255
}else{au=y
}
*_u8(a,uint32(l1)+97)=uint8(au)
aQ=int32(*_u8(a,uint32(l1)+98))
av=aQ+(h-c)>>3
aw=0
if aw<av{z=av
}else{z=aw
}
if 255<=z{ax=255
}else{ax=z
}
*_u8(a,uint32(l1)+98)=uint8(ax)
aR=int32(*_u8(a,uint32(l1)+99))
ay=aR+(h-b)>>3
az=0
if az<ay{A=ay
}else{A=az
}
if 255<=A{aA=255
}else{aA=A
}
*_u8(a,uint32(l1)+99)=uint8(aA)
return
}
func Fn30120(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32)int32{a:=m.M
var I,b,s,t,u,v,w,c,d,h,x,J,y,z,K,l int32
var A,B,C,L,N,e,f,g,O,P,n,Q,R,S,T,U int32
var V,W,X,D,E,F int32
var Y,Z,aa,ab,o,ac,ad,i,p,q,ae,af,r,G,j,k int64
var ag,H int64
I=m.G0
b=I-48
m.G0=b
if l2<=0{goto c
}
*_i64(a,uint32(l3))=0
s=4
t=1028
u=2052
v=3076
w=3304
c=3264
d=0
h=3240
g:x=int32(*_u16(a,uint32(l0+h)))
if x!=65535{goto h
}
y=1
i:z=int32(*_u8(a,uint32(d+(l0+w))))
if y==0{goto d
}
if z&255==0{goto d
}
K=int32(*_u8(a,uint32(d+(l1+w))))
if K!=0{goto j
}
d:if z&255!=0{goto k
}
Z= *_i64(a,uint32(l1+c))
k=Z
e: *_i64(a,uint32(l4+c-3264))=k
ag= *_i64(a,uint32(l3))
H=ag+k
*_i64(a,uint32(l3))=H
if uint64(l2)<=uint64(H){goto c
}
D=1
E=d+D
if E!=5{c=c+8
d=E
h=h+2
goto g
}
F=D
l:m.G0=b+48
return F
c:F=0
goto l
h:J=int32(*_u16(a,uint32(l1+h)))
y=base.B2i32(x!=J)
goto i
j:l=256
switch d-1{case 0:e=l0+s
f=l1+s
g=l
goto a
case 1:goto m
case 2:goto n
case 3:goto o
default:}
A=280
B= *_i32(a,uint32(l1)+3236)
if B<=0{goto p
}
C=int32(int64(int32(1)<<(uint(B)%32))+int64(A))
q:L= *_i32(a,uint32(l1))
N= *_i32(a,uint32(l0))
e=N
f=L
g=C
a:O= *(*int32)(unsafe.Add(a,_consts[146]))
m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32))(m,e,f,g,b,b+24)
a=m.M
P=m.ExcPending
if P!=0{goto r
}
n= *_i32(a,uint32(b)+12)
if 4<n{goto s
}
if n<2{j=0
goto b
}
switch n-2{case 0:goto t
case 1:i=950
goto f
default:}
i=700
f:p= *_i64(a,uint32(b))
Q= *_i32(a,uint32(b)+8)
R= *_i32(a,uint32(b)+16)
q=p*(1000-i)+i*base.I64_extend_i32_u(Q<<1-R)<<23
if 0<=q{goto u
}
af=base.I64_div_u_s(500-q,int64(1000))
r=0-af
v:if uint64(r)<uint64(p){goto w
}
G=r
x:j=G
b:S= *_i32(a,uint32(b)+36)
T= *_i32(a,uint32(b)+24)
U= *_i32(a,uint32(b)+28)
V= *_i32(a,uint32(b)+44)
W= *_i32(a,uint32(b)+32)
X= *_i32(a,uint32(b)+40)
k=j+base.I64_extend_i32_u(S*240+T*1600+U*2640+V*720+W*1840+X*3360)<<13+401814323
goto e
k:Y= *_i64(a,uint32(l0+c))
k=Y
goto e
o:e=l0+v
f=l1+v
g=40
goto a
n:e=l0+u
f=l1+u
g=l
goto a
m:e=l0+t
f=l1+t
g=l
goto a
p:C=A
goto q
r:return 0
s:i=627
goto f
t:aa= *_i64(a,uint32(b))
ab=int64(*_u32(a,uint32(b)+8))
o=aa+ab*830472192
if!(0<=o){ad=base.I64_div_u_s(50-o,int64(100))
j=0-ad
goto b
}
ac=base.I64_div_u_s(o+50,int64(100))
j=ac
goto b
u:ae=base.I64_div_u_s(q+500,int64(1000))
r=ae
goto v
w:G=p
goto x
}
func Fn30548(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,ap,z,aq,A,ar,B,C,D,E,F,e,i,G,H,I int32
var J,K,L,b,c,j,k,q,r,N,as,f,O,at,au,P int32
var av,aw,ax,l,s,ay,d,n,az,o,aA,Q,p,R,t,aB int32
var S,aC,aD,T,U,u,aE,aF,aG,v,aH,aI,aJ,V,W,X int32
var Y,Z,aa,ab,ac,aK,g,h,ad,ae,af,ag,ah,aL,ai,aj int32
var aM,aN,ak,aO,aP,aQ,al,w,aR,am,aS,an,aT,ao,x,aU int32
var aV,aW int32
y=l2<<2
ap= *_i32(a,uint32(l1)+8)
z= *_i32(a,uint32(y+ap))
aq= *_i32(a,uint32(l1)+4)
A= *_i32(a,uint32(aq+y))
ar= *_i32(a,uint32(l1))
B=ar+l2<<3
C= *_i32(a,uint32(B)+4)
D= *_i32(a,uint32(B))
E= *_i32(a,uint32(l3)+4)
F= *_i32(a,uint32(l3))
e= *_i32(a,uint32(l0)+324)
i= *_i32(a,uint32(l0)+452)
G= *_i32(a,uint32(i)+52)
H= *_i32(a,uint32(i)+48)
I= *_i32(a,uint32(i)+44)
J= *_i32(a,uint32(i)+40)
K= *_i32(a,uint32(l0)+112)
L=int32(uint32(K)>>1)
if L!=0{b=E
c=F
j=D
k=C
q=z
r=A
N=L
for{as=int32(*_u8(a,uint32(r)))
f=2
O=as<<(uint(f)%32)
at= *_i32(a,uint32(I+O))
au=int32(*_u8(a,uint32(q)))
P=au<<(uint(f)%32)
av= *_i32(a,uint32(H+P))
aw= *_i32(a,uint32(O+G))
ax= *_i32(a,uint32(P+J))
l=e+ax
s=int32(*_u8(a,uint32(j)))
ay=int32(*_u8(a,uint32(l+s)))
*_u8(a,uint32(c))=uint8(ay)
d=1
n=e+(av+aw)>>16
az=int32(*_u8(a,uint32(s+n)))
*_u8(a,uint32(c+d))=uint8(az)
o=at+e
aA=int32(*_u8(a,uint32(s+o)))
Q=3
p=255
*_u8(a,uint32(c+Q))=uint8(p)
*_u8(a,uint32(c+f))=uint8(aA)
R=4
t=int32(*_u8(a,uint32(j+d)))
aB=int32(*_u8(a,uint32(l+t)))
*_u8(a,uint32(c+R))=uint8(aB)
S=5
aC=int32(*_u8(a,uint32(t+n)))
*_u8(a,uint32(c+S))=uint8(aC)
aD=int32(*_u8(a,uint32(t+o)))
T=7
*_u8(a,uint32(c+T))=uint8(p)
U=6
*_u8(a,uint32(c+U))=uint8(aD)
u=int32(*_u8(a,uint32(k)))
aE=int32(*_u8(a,uint32(l+u)))
*_u8(a,uint32(b))=uint8(aE)
aF=int32(*_u8(a,uint32(u+n)))
*_u8(a,uint32(b+d))=uint8(aF)
aG=int32(*_u8(a,uint32(u+o)))
*_u8(a,uint32(b+Q))=uint8(p)
*_u8(a,uint32(b+f))=uint8(aG)
v=int32(*_u8(a,uint32(k+d)))
aH=int32(*_u8(a,uint32(l+v)))
*_u8(a,uint32(b+R))=uint8(aH)
aI=int32(*_u8(a,uint32(v+n)))
*_u8(a,uint32(b+S))=uint8(aI)
aJ=int32(*_u8(a,uint32(v+o)))
*_u8(a,uint32(b+T))=uint8(p)
*_u8(a,uint32(b+U))=uint8(aJ)
V=k+f
W=8
X=c+W
Y=j+f
Z=b+W
aa=q+d
ab=r+d
ac=N-d
if ac!=0{b=Z
c=X
j=Y
k=V
q=aa
r=ab
N=ac
continue
}
break
break
}
aK= *_i32(a,uint32(l0)+112)
g=Z
h=X
ad=Y
ae=V
af=aa
ag=ab
ah=aK
}else{g=E
h=F
ad=D
ae=C
af=z
ag=A
ah=K
}
if ah&1!=0{aL=int32(*_u8(a,uint32(ag)))
ai=2
aj=aL<<(uint(ai)%32)
aM= *_i32(a,uint32(I+aj))
aN=int32(*_u8(a,uint32(af)))
ak=aN<<(uint(ai)%32)
aO= *_i32(a,uint32(H+ak))
aP= *_i32(a,uint32(aj+G))
aQ= *_i32(a,uint32(ak+J))
al=e+aQ
w=int32(*_u8(a,uint32(ad)))
aR=int32(*_u8(a,uint32(al+w)))
*_u8(a,uint32(h))=uint8(aR)
am=e+(aP+aO)>>16
aS=int32(*_u8(a,uint32(w+am)))
*_u8(a,uint32(h)+1)=uint8(aS)
an=aM+e
aT=int32(*_u8(a,uint32(w+an)))
ao=255
*_u8(a,uint32(h)+3)=uint8(ao)
*_u8(a,uint32(h)+2)=uint8(aT)
x=int32(*_u8(a,uint32(ae)))
aU=int32(*_u8(a,uint32(al+x)))
*_u8(a,uint32(g))=uint8(aU)
aV=int32(*_u8(a,uint32(x+am)))
*_u8(a,uint32(g)+1)=uint8(aV)
aW=int32(*_u8(a,uint32(x+an)))
*_u8(a,uint32(g)+3)=uint8(ao)
*_u8(a,uint32(g)+2)=uint8(aW)
}else{}
return
}
func Fn30710(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,X,x,Y,Z,aa,ab,y,z,ac,d,k,e,ad,l,ae int32
var af,A,f,n,o,B,h,ag,C,D,ah,E,g,p,c,ai int32
var q,aj,F,G,ak,H,I,J,al,am,K,r,i,an,ao,ap int32
var aq,L,s,N,j,O,P,ar,t,Q,u,R,as,at,au,av int32
var S,T,v,aw,U,ax,w,V,ay,W,az int32
b= *_i32(a,uint32(l0)+364)
X= *_i32(a,uint32(l0)+200)
if X!=0{goto g
}
h:z= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(l0)+248)
d= *_i32(a,uint32(l0)+320)
if d<=0{f=d
goto b
}
k=d<<2+25722816
e=d
i:ad= *_i32(a,uint32(k))
l=int32(*_i16(a,uint32(z+ad<<1)))
if 0<=l{goto j
}
af= *_i32(a,uint32(l0)+328)
if int32(uint32(0-l)>>(uint(af)%32))!=0{f=e
goto b
}
k:A=1
if A<e{k=k-4
e=e-A
goto i
}
f=0
b:n= *_i32(a,uint32(ac)+24)
o= *_i32(a,uint32(l0)+316)
if o<=f{goto l
}
w=o
V=d
m:if w<=V{goto n
}
c:return 1
g:x= *_i32(a,uint32(b)+76)
if x!=0{goto o
}
Y= *_i32(a,uint32(b)+80)
Fn30714(m,l0,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=(aa+1)&7
ab= *_i32(a,uint32(l0)+200)
y=ab
p: *_i32(a,uint32(b)+76)=y-1
goto h
o:y=x
goto p
a:return 0
j:ae= *_i32(a,uint32(l0)+328)
if int32(uint32(l)>>(uint(ae)%32))==0{goto k
}
f=e
goto b
l:B=b+n<<2+148
h=o
q:ag= *_i32(a,uint32(B))
C=3
D=ag+h*C
Fn30715(m,l0,D-C,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
E=2
g=D-E
p=h<<(uint(E)%32)+25722816
c=h
r:ai= *_i32(a,uint32(p))
q=int32(*_i16(a,uint32(z+ai<<1)))
if 0<=q{goto s
}
G=0
ak= *_i32(a,uint32(l0)+328)
H=int32(uint32(G-q)>>(uint(ak)%32))
if H==G{goto d
}
I=H
J=1
t:Fn30715(m,l0,g,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn30715(m,l0,b+212,J)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
K=1
r=g+K
i=I-K
if i==0{goto e
}
Fn30715(m,l0,r,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if i==1{goto e
}
Fn30715(m,l0,r,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(B))
aq=int32(*_u8(a,uint32(l0+n+152)))
if aq<c{goto u
}
L=189
v:s=ap+L
N=int32(uint32(i)>>2)
if N==0{goto w
}
j=s
O=N
P=2
x:Fn30715(m,l0,j,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
t=1
Q=j+t
u=P<<(uint(t)%32)
R=int32(uint32(O)>>(uint(t)%32))
if R!=0{j=Q
O=R
P=u
goto x
}
Fn30715(m,l0,Q,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if u==0{goto f
}
S=u>>1
T=j+15
y:v=S
z:Fn30715(m,l0,T,base.B2i32(v&i!=0))
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
U=v>>1
if U!=0{v=U
goto z
}
f:if c<f{h=c+1
goto q
}
ax= *_i32(a,uint32(l0)+320)
w=c+1
V=ax
goto m
e:Fn30715(m,l0,r,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto f
w:Fn30715(m,l0,s,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
S=1
T=s+14
goto y
d:Fn30715(m,l0,g,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
g=g+3
p=p+4
c=c+1
goto r
s:aj= *_i32(a,uint32(l0)+328)
F=int32(uint32(q)>>(uint(aj)%32))
if F==0{goto d
}
I=F
J=0
goto t
u:L=217
goto v
n:ay= *_i32(a,uint32(b+n<<2+148))
W=3
Fn30715(m,l0,ay+w*W-W,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto c
goto c
}
func Fn31334(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var l,w,as,J,K,at,n,au,g,D,x,L,e,N,av,O int32
var P,Q,o,c,y,h,i,aw,ax,p,z,q,ay,az,A,j int32
var b,r,s,R,B,aA,aB,S,aC,T,E,U,F,G,V,H int32
var t,C,aD,aE,W,X,aF,Y,Z,aG,aa,ab,aH,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,u,v,k,f,aI,I,al,aJ,aK,am int32
var aL,aM,an,ao,ap,aq,ar,d int32
l=3
if l3<0{d=l
goto a
}
if l4<0{d=l
goto a
}
w= *_i32(a,uint32(l0)+8)
as= *_i32(a,uint32(w)+4)
J= *_i32(a,uint32(l0)+12)
K=int32(*_u16(a,uint32(J)+2))
if uint32(as)<uint32(l3+K){d=l
goto a
}
at= *_i32(a,uint32(w))
n=int32(*_u16(a,uint32(J)))
if uint32(at)<uint32(l4+n){d=l
goto a
}
au=int32(*_u8(a,uint32(l0)+18))
g=au*K
if uint32(l2)<uint32(l1+int32(uint32(g*n+7)>>3)){d=l
goto a
}
D=0
if g==D{d=D
goto a
}
if n==0{d=D
goto a
}
x=l3&7
L=8-x
if uint32(g)<uint32(L){goto c
}
e=L
d:N=8
av= *_i32(a,uint32(w)+12)
O= *_i32(a,uint32(w)+8)
P=N-e
Q=0
o=Q
c=l1
y=n
h=Q
i=av+O*l4+int32(uint32(l3)>>3)
e:if x==0{goto f
}
if y==n{goto g
}
if h<e{goto h
}
p=int32(uint32(o&65280)>>8)
z=c
q=h-e
b:ay=int32(*_u8(a,uint32(i)))
az=ay|int32(uint32(p&65535)>>(uint(q)%32))&(int32(int64(int32(255)<<(uint(e)%32))^int64(int32(-1)))<<(uint(N-(e+x))%32))
*_u8(a,uint32(i))=uint8(az)
A=p<<8
j=i+1
b=q
r=z
s=g-e
i:if 8<=s{goto j
}
ah=A
ai=s
aj=j
ak=r
k:u=ah
v=aj
k=ak
f=ai
l:if 0<f{goto m
}
an=b
n:ao=u
ap=k
aq=an
o:ar=1
if ar<y{o=ao
c=ap
y=y-ar
h=aq
i=i+O
goto e
}
d=0
a:return d
c:e=g
goto d
f:A=o
j=i
b=h
r=c
s=g
goto i
g:aw=int32(*_u8(a,uint32(c)))
p=aw
z=c+1
q=x
goto b
h:if!(uint32(l2)<=uint32(c)){ax=int32(*_u8(a,uint32(c)))
p=o|ax
z=c+1
q=h+P
goto b
}
p=o
z=c
q=h+P
goto b
j:R=8
B=s-R
if B&R==0{goto p
}
E=A
U=s
F=j
G=r
q:if uint32(B)<8{u=E
v=F
k=G
f=B
goto l
}
V=E
H=U
t=F
C=G
r:aD=int32(*_u8(a,uint32(t)))
aE=int32(*_u8(a,uint32(C)))
W=V|aE
X=65535
aF=aD|int32(uint32(W&X)>>(uint(b)%32))
*_u8(a,uint32(t))=uint8(aF)
Y=1
Z=t+Y
aG=int32(*_u8(a,uint32(Z)))
aa=8
ab=int32(*_u8(a,uint32(C+Y)))
aH=aG|int32(uint32((W<<(uint(aa)%32)|ab)&X)>>(uint(b)%32))
*_u8(a,uint32(Z))=uint8(aH)
ac=2
ad=t+ac
ae=C+ac
af=H-16
ag=ab<<(uint(aa)%32)
if 23<H{V=ag
H=af
t=ad
C=ae
goto r
}
ah=ag
ai=af
aj=ad
ak=ae
goto k
p:aA=int32(*_u8(a,uint32(j)))
aB=int32(*_u8(a,uint32(r)))
S=A|aB
aC=aA|int32(uint32(S&65535)>>(uint(b)%32))
*_u8(a,uint32(j))=uint8(aC)
T=1
E=S<<8
U=B
F=j+T
G=r+T
goto q
m:if!(b<f){aL=int32(*_u8(a,uint32(v)))
aM=aL|int32(base.Ui32(int32(65280))>>(uint(f)%32))&int32(uint32(u&65535)>>(uint(b)%32))
*_u8(a,uint32(v))=uint8(aM)
an=b-f
goto n
}
if uint32(l2)<=uint32(k){goto s
}
aI=int32(*_u8(a,uint32(k)))
I=u|aI
al=k+1
t:aJ=int32(*_u8(a,uint32(v)))
aK=aJ|int32(uint32(I&65535)>>(uint(b)%32))&int32(base.Ui32(int32(65280))>>(uint(f)%32))
*_u8(a,uint32(v))=uint8(aK)
am=8
ao=I<<(uint(am)%32)
ap=al
aq=b-f+am
goto o
s:I=u
al=k
goto t
}
func Fn31571(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var J,bm,b,K,L,c,N,bn,y,bo,O,f,P,bp,s,z int32
var j,Q,bq,R,br,S,T,bs,U,bt,bu,V,W,bv,X,g int32
var d,Y,Z,bw,A,bx,aa,h,ab,by,t,B,k,ac,bz,ad int32
var bA,ae,af,bB,ag,bC,bD,ah,ai,bE,aj,i,ak,bF,u,al int32
var bG,C,am,bH,l,an,ao,bI,bJ,bK,bL,bM,e,ap,bN,q int32
var D,v,E,F,bO,aq,r,w,G,bP,ar,as,at,bQ,au,H int32
var bR,bS,I,bT,x,bU,av,bV,bW,bX,bY,bZ,b0,b1,aw,b2 int32
var b3,b4,b5,b6 int32
var ax,ay,az,aA,b7,b8,aB,aC,aD,aE,aF,b9,ca,aG,aH,aI int64
var aJ,aK,cb,cc,aL,aM,aN,aO,aP,cd,ce,aQ,aR,aS,aT,aU int64
var cf,cg,aV,aW,aX,aY,aZ,ch,ci,a0,a1,a2,a3,a4,cj,ck int64
var a5,a6,a7,a8,a9,cl,cm,ba,cn,co,cp,cq,bb,cr,bc,cs int64
var bd,be,ct,bf,n,o,p,bg,bh,bi,cu,bj,cv,bk,cw,bl int64
var cx,cy,cz,cA,cB int64
J=0
bm=m.G0
b=bm-80
m.G0=b
K= *_i32(a,uint32(l0)+uint32(_consts[147]))
L= *_i32(a,uint32(l0)+uint32(_consts[148]))
c=b+36
N=b+32
*_i32(a,uint32(N))=J
*_i32(a,uint32(c))=J
bn=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
if bn!=0{goto j
}
k:d=b+28
Y=b+24
Z=0
*_i32(a,uint32(Y))=Z
*_i32(a,uint32(d))=Z
bw=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
if bw!=0{goto l
}
m:ak= *_i32(a,uint32(l0)+4)
bF= *_i32(a,uint32(ak)+16)
u=16
*_i32(a,uint32(ak)+16)=bF+((l4-l2)>>(uint(u)%32)*(l1>>(uint(u)%32))-(l3-l1)>>(uint(u)%32)*(l2>>(uint(u)%32)))
al= *_i32(a,uint32(b)+36)
bG= *_i32(a,uint32(l0)+uint32(_consts[147]))
C=al+bG
*_i32(a,uint32(b)+16)=C
am= *_i32(a,uint32(b)+32)
bH= *_i32(a,uint32(l0)+uint32(_consts[148]))
l=am+bH
*_i32(a,uint32(b)+20)=l
*_i32(a,uint32(b)+12)=l2+am
*_i32(a,uint32(b)+8)=l1+al
an= *_i32(a,uint32(b)+24)
ao= *_i32(a,uint32(b)+28)
bI=int32(*_u8(a,uint32(l0)+uint32(_consts[150])))
if bI!=0{goto n
}
o:bZ=int32(*_u8(a,uint32(l0)+uint32(_consts[151])))
if bZ!=0{goto p
}
q:cA= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+uint32(_consts[152]))=cA
cB= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+uint32(_consts[153]))=cB
*_i32(a,uint32(l0)+uint32(_consts[154]))=4
b1=1
*_u8(a,uint32(l0)+uint32(_consts[151]))=uint8(b1)
*_i32(a,uint32(l0)+uint32(_consts[155]))=an+l6
*_i32(a,uint32(l0)+uint32(_consts[156]))=ao+l5
*_i32(a,uint32(l0)+uint32(_consts[157]))=an+l4
*_i32(a,uint32(l0)+uint32(_consts[158]))=ao+l3
aw= *_i32(a,uint32(l0)+uint32(_consts[159]))
b2=int32(*_u8(a,uint32(aw)+5))
if b2!=0{goto r
}
d: *_i32(a,uint32(l0)+uint32(_consts[148]))=l6
*_i32(a,uint32(l0)+uint32(_consts[147]))=l5
m.G0=b+80
return
j:y=l2-L
bo= *_i32(a,uint32(l0))
O=int32(*_u8(a,uint32(bo)+236))
if O!=0{goto s
}
f=y
t:P= *_i32(a,uint32(l0)+4)
bp= *_i32(a,uint32(P)+16)
s=16
z=l1-K
*_i32(a,uint32(P)+16)=bp+(y>>(uint(s)%32)*(K>>(uint(s)%32))-z>>(uint(s)%32)*(L>>(uint(s)%32)))
if O!=0{goto u
}
j=z
v:if 0<=j{goto w
}
S=0
T=S-j
if S<=f{goto x
}
if 0-f<<1<T{goto y
}
V= *_i32(a,uint32(l0)+uint32(_consts[160]))
W=0
if W-j<<1<W-f{goto z
}
aM=base.I64_extend_i32_s(V)* -45874
aN=63
aO=32768
aP=16
cd=int64(uint64(aM+aM>>(uint(aN)%64)+aO)>>(uint(aP)%64))
*_u32(a,uint32(c))=uint32(cd)
ce=int64(*_i32(a,uint32(l0)+uint32(_consts[161])))
aQ=ce*111411
g=base.I32_wrap_i64(int64(uint64(aQ+aQ>>(uint(aN)%64)+aO)>>(uint(aP)%64)))
a: *_i32(a,uint32(N))=g
goto k
s:f=0-y
goto t
e:X=0
*_i32(a,uint32(c))=X
g=X
goto a
u:j=0-z
goto v
w:if 0<=f{goto A
}
if 0-f<<1<j{goto e
}
R= *_i32(a,uint32(l0)+uint32(_consts[160]))
if j<<1<0-f{goto B
}
aC=base.I64_extend_i32_s(R)* -45874
aD=63
aE=32768
aF=16
b9=int64(uint64(aC+aC>>(uint(aD)%64)+aE)>>(uint(aF)%64))
*_u32(a,uint32(c))=uint32(b9)
ca=int64(*_i32(a,uint32(l0)+uint32(_consts[161])))
aG=ca*19661
g=base.I32_wrap_i64(int64(uint64(aG+aG>>(uint(aD)%64)+aE)>>(uint(aF)%64)))
goto a
A:if f<<1<j{goto e
}
Q= *_i32(a,uint32(l0)+uint32(_consts[160]))
if!(j<<1<f){ax=base.I64_extend_i32_s(Q)*45875
ay=63
az=32768
aA=16
b7=int64(uint64(ax+ax>>(uint(ay)%64)+az)>>(uint(aA)%64))
*_u32(a,uint32(c))=uint32(b7)
b8=int64(*_i32(a,uint32(l0)+uint32(_consts[161])))
aB=b8*19661
g=base.I32_wrap_i64(int64(uint64(aB+aB>>(uint(ay)%64)+az)>>(uint(aA)%64)))
goto a
}
*_i32(a,uint32(c))=Q
bq= *_i32(a,uint32(l0)+uint32(_consts[161]))
g=bq
goto a
B: *_i32(a,uint32(c))=0-R
br= *_i32(a,uint32(l0)+uint32(_consts[161]))
g=br
goto a
x:if f<<1<T{goto C
}
U= *_i32(a,uint32(l0)+uint32(_consts[160]))
if 0-j<<1<f{goto D
}
aH=base.I64_extend_i32_s(U)*45875
aI=63
aJ=32768
aK=16
cb=int64(uint64(aH+aH>>(uint(aI)%64)+aJ)>>(uint(aK)%64))
*_u32(a,uint32(c))=uint32(cb)
cc=int64(*_i32(a,uint32(l0)+uint32(_consts[161])))
aL=cc*111411
g=base.I32_wrap_i64(int64(uint64(aL+aL>>(uint(aI)%64)+aJ)>>(uint(aK)%64)))
goto a
C: *_i32(a,uint32(c))=0
bs= *_i32(a,uint32(l0)+uint32(_consts[161]))
g=bs<<1
goto a
D: *_i32(a,uint32(c))=U
bt= *_i32(a,uint32(l0)+uint32(_consts[161]))
g=bt
goto a
y: *_i32(a,uint32(c))=0
bu= *_i32(a,uint32(l0)+uint32(_consts[161]))
g=bu<<1
goto a
z: *_i32(a,uint32(c))=0-V
bv= *_i32(a,uint32(l0)+uint32(_consts[161]))
g=bv
goto a
l:A=l6-l4
bx= *_i32(a,uint32(l0))
aa=int32(*_u8(a,uint32(bx)+236))
if aa!=0{goto E
}
h=A
F:ab= *_i32(a,uint32(l0)+4)
by= *_i32(a,uint32(ab)+16)
t=16
B=l5-l3
*_i32(a,uint32(ab)+16)=by+(A>>(uint(t)%32)*(l3>>(uint(t)%32))-B>>(uint(t)%32)*(l4>>(uint(t)%32)))
if aa!=0{goto G
}
k=B
H:if 0<=k{goto I
}
ae=0
af=ae-k
if ae<=h{goto J
}
if 0-h<<1<af{goto K
}
ah= *_i32(a,uint32(l0)+uint32(_consts[160]))
ai=0
if ai-k<<1<ai-h{goto L
}
a6=base.I64_extend_i32_s(ah)* -45874
a7=63
a8=32768
a9=16
cl=int64(uint64(a6+a6>>(uint(a7)%64)+a8)>>(uint(a9)%64))
*_u32(a,uint32(d))=uint32(cl)
cm=int64(*_i32(a,uint32(l0)+uint32(_consts[161])))
ba=cm*111411
i=base.I32_wrap_i64(int64(uint64(ba+ba>>(uint(a7)%64)+a8)>>(uint(a9)%64)))
b: *_i32(a,uint32(Y))=i
goto m
E:h=0-A
goto F
f:aj=0
*_i32(a,uint32(d))=aj
i=aj
goto b
G:k=0-B
goto H
I:if 0<=h{goto M
}
if 0-h<<1<k{goto f
}
ad= *_i32(a,uint32(l0)+uint32(_consts[160]))
if k<<1<0-h{goto N
}
aW=base.I64_extend_i32_s(ad)* -45874
aX=63
aY=32768
aZ=16
ch=int64(uint64(aW+aW>>(uint(aX)%64)+aY)>>(uint(aZ)%64))
*_u32(a,uint32(d))=uint32(ch)
ci=int64(*_i32(a,uint32(l0)+uint32(_consts[161])))
a0=ci*19661
i=base.I32_wrap_i64(int64(uint64(a0+a0>>(uint(aX)%64)+aY)>>(uint(aZ)%64)))
goto b
M:if h<<1<k{goto f
}
ac= *_i32(a,uint32(l0)+uint32(_consts[160]))
if!(k<<1<h){aR=base.I64_extend_i32_s(ac)*45875
aS=63
aT=32768
aU=16
cf=int64(uint64(aR+aR>>(uint(aS)%64)+aT)>>(uint(aU)%64))
*_u32(a,uint32(d))=uint32(cf)
cg=int64(*_i32(a,uint32(l0)+uint32(_consts[161])))
aV=cg*19661
i=base.I32_wrap_i64(int64(uint64(aV+aV>>(uint(aS)%64)+aT)>>(uint(aU)%64)))
goto b
}
*_i32(a,uint32(d))=ac
bz= *_i32(a,uint32(l0)+uint32(_consts[161]))
i=bz
goto b
N: *_i32(a,uint32(d))=0-ad
bA= *_i32(a,uint32(l0)+uint32(_consts[161]))
i=bA
goto b
J:if h<<1<af{goto O
}
ag= *_i32(a,uint32(l0)+uint32(_consts[160]))
if 0-k<<1<h{goto P
}
a1=base.I64_extend_i32_s(ag)*45875
a2=63
a3=32768
a4=16
cj=int64(uint64(a1+a1>>(uint(a2)%64)+a3)>>(uint(a4)%64))
*_u32(a,uint32(d))=uint32(cj)
ck=int64(*_i32(a,uint32(l0)+uint32(_consts[161])))
a5=ck*111411
i=base.I32_wrap_i64(int64(uint64(a5+a5>>(uint(a2)%64)+a3)>>(uint(a4)%64)))
goto b
O: *_i32(a,uint32(d))=0
bB= *_i32(a,uint32(l0)+uint32(_consts[161]))
i=bB<<1
goto b
P: *_i32(a,uint32(d))=ag
bC= *_i32(a,uint32(l0)+uint32(_consts[161]))
i=bC
goto b
K: *_i32(a,uint32(d))=0
bD= *_i32(a,uint32(l0)+uint32(_consts[161]))
i=bD<<1
goto b
L: *_i32(a,uint32(d))=0-ah
bE= *_i32(a,uint32(l0)+uint32(_consts[161]))
i=bE
goto b
n: *_i32(a,uint32(b)+72)=1
cn= *_i64(a,uint32(l0)+uint32(_consts[162]))
*_i64(a,uint32(b)+40)=cn
bJ=int32(*_u8(a,uint32(l0)+20))
if bJ==0{goto Q
}
R:co=int64(*_i32(a,uint32(l0)+uint32(_consts[163])))
cp=int64(*_i32(a,uint32(l0)+uint32(_consts[164])))
e=l0+8
ap= *_i32(a,uint32(e)+20)
if ap!=0{goto S
}
T:cq=int64(*_i32(a,uint32(e)+16))
bb=cq*base.I64_extend_i32_s(l)
I=base.I32_wrap_i64(int64(uint64(bb+bb>>63+32768)>>16))
g:bT= *_i32(a,uint32(l0)+uint32(_consts[165]))
be=base.I64_extend_i32_s(I)
x= *_i32(a,uint32(l0))
ct=int64(*_i32(a,uint32(x)+72))
bf=be*ct
n=63
o=32768
p=16
bg=cp*base.I64_extend_i32_s(l)
bh=co*base.I64_extend_i32_s(C)
bi=base.I64_extend32_s(int64(uint64(bg+bg>>(uint(n)%64)+o)>>(uint(p)%64))+int64(uint64(bh+bh>>(uint(n)%64)+o)>>(uint(p)%64)))
cu=int64(*_i32(a,uint32(x)+64))
bj=bi*cu
*_i32(a,uint32(b)+48)=bT+base.I32_wrap_i64(int64(uint64(bf+bf>>(uint(n)%64)+o)>>(uint(p)%64)))+base.I32_wrap_i64(int64(uint64(bj+bj>>(uint(n)%64)+o)>>(uint(p)%64)))
bU= *_i32(a,uint32(l0)+uint32(_consts[166]))
cv=int64(*_i32(a,uint32(x)+68))
bk=bi*cv
cw=int64(*_i32(a,uint32(x)+76))
bl=cw*be
*_i32(a,uint32(b)+52)=bU+base.I32_wrap_i64(int64(uint64(bk+bk>>(uint(n)%64)+o)>>(uint(p)%64)))+base.I32_wrap_i64(int64(uint64(bl+bl>>(uint(n)%64)+o)>>(uint(p)%64)))
av= *_i32(a,uint32(l0)+4)
bV= *_i32(a,uint32(av))
m.T0[bV].(func(*base.Module,int32,int32))(m,av,b+40)
a=m.M
bW=m.ExcPending
if bW!=0{goto c
}
*_i64(a,uint32(l0)+uint32(_consts[167]))=base.I64_extend_i32_u(C)|base.I64_extend_i32_u(l)<<32
cx= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0)+uint32(_consts[162]))=cx
bX=1
*_u8(a,uint32(l0)+uint32(_consts[168]))=uint8(bX)
bY=0
*_u8(a,uint32(l0)+uint32(_consts[150]))=uint8(bY)
cy= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+uint32(_consts[169]))=cy
goto o
Q:bK= *_i32(a,uint32(l0)+uint32(_consts[170]))
bL= *_i32(a,uint32(l0)+uint32(_consts[171]))
Fn31569(m,l0,bK,bL)
a=m.M
bM=m.ExcPending
if bM==0{goto R
}
c:return
U:q= *_i32(a,uint32(e)+24)
D=ap-1
if uint32(D)<uint32(q){goto V
}
v=D
W:if uint32(D)<=uint32(q){r=v
goto h
}
E=q*20+e+56
F=q
X:bO= *_i32(a,uint32(E))
if bO<=l{goto Y
}
r=F
h:if r!=0{goto Z
}
aa:as=0
*_i32(a,uint32(e)+24)=as
at= *_i32(a,uint32(e)+36)
if at<=l{au=as
goto i
}
bQ= *_i32(a,uint32(e)+40)
cr=int64(*_i32(a,uint32(e)+16))
bc=cr*base.I64_extend_i32_s(l-at)
I=bQ+base.I32_wrap_i64(int64(uint64(bc+bc>>63+32768)>>16))
goto g
S:bN=int32(*_u8(a,uint32(e)+13))
if bN!=0{goto U
}
goto T
V:v=q
goto W
Y:aq=F+1
if aq!=v{E=E+20
F=aq
goto X
}
r=v
goto h
i:H=e+au*20
bR= *_i32(a,uint32(H)+40)
cs=int64(*_i32(a,uint32(H)+44))
bS= *_i32(a,uint32(H)+36)
bd=cs*base.I64_extend_i32_s(l-bS)
I=bR+base.I32_wrap_i64(int64(uint64(bd+bd>>63+32768)>>16))
goto g
ab: *_i32(a,uint32(e)+24)=w
au=w
goto i
Z:w=r
G=r*20+e+36
ac:bP= *_i32(a,uint32(G))
if bP<=l{goto ab
}
ar=w-1
if ar!=0{w=ar
G=G-20
goto ac
}
goto aa
p:cz= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b))=cz
Fn31572(m,l0,l0+8,b+16,b,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto c
}
goto q
r:b3= *_i32(a,uint32(l0)+uint32(_consts[172]))
b4= *_i32(a,uint32(l0)+uint32(_consts[173]))
b5= *_i32(a,uint32(l0)+uint32(_consts[174]))
Fn31578(m,l0+8,b3,b4,aw,b5,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto c
}
goto d
goto d
}
func Fn31888(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var O,b,P,e,Q,R,p,q,r,s,d,S,f,T,U,V int32
var W,X,Y,t,Z,u,v,aa,ab,ac,l,ad,ae,w,af,x int32
var y,ag,ah,ai,aj,g,ak,z,h,i,A,j,al,B,k,am int32
var C,n,D,an,ao,E,F,G,H,o,ap,c,aq,ar,as,at int32
var au,I,av,aw,J,ax,ay,az,K,aA,aB,aC,aD,aE,aF,L int32
var N,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY int32
_,_,_,_,_,_,_,_,_,_=aa,ag,ai,ar,av,aN,aP,aR,aT,aX
O=m.G0
b=O-240
m.G0=b
if l1!=0{goto h
}
i:m.G0=b+240
return
h:P=2
*_u16(a,uint32(b)+172)=uint16(P)
*_i32(a,uint32(b)+168)=26254004
e=l0+1928
Q=int32(*_u8(a,uint32(e)+4))
switch Q{case 0:r=9844351
goto b
case 1:goto j
case 2:goto k
default:}
base.Wasm_trap_unreachable()
for{}
c:d=b+168
S=m.G0
f=S-16
m.G0=f
T=Fn35199(m,l1,s,0,f+12,l2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l2))
if V<=0{goto l
}
m:m.G0=f+16
ac= *_i32(a,uint32(l2))
if ac<=0{goto n
}
o: *_i32(a,uint32(b)+164)=0
g=int32(*_u16(a,uint32(l1)))
if uint32(g)<=127{goto p
}
q:z=0
r: *_u8(a,uint32(b+164))=uint8(z)
h=l1+2
i=b+165
A=4
s:j=int32(*_u16(a,uint32(h)))
if uint32(j)<=127{goto t
}
u:B=0
v: *_u8(a,uint32(i))=uint8(B)
k=int32(*_u16(a,uint32(h+2)))
if uint32(k)<=127{goto w
}
x:C=0
y: *_u8(a,uint32(i+1))=uint8(C)
n=2
D=A-n
if n<D{h=h+4
i=i+n
A=D
goto s
}
*_i32(a,uint32(b)+160)=0
an=int32(*_u8(a,uint32(e)+4))
switch an{case 0:G=9844351
goto d
case 1:goto z
case 2:goto A
default:}
base.Wasm_trap_unreachable()
for{}
b:s=r
goto c
j:r=l0+1947
goto b
k:R= *_i32(a,uint32(e)+28)
p= *_i32(a,uint32(R)+4)
if p!=0{goto B
}
q=9844351
C:s=q
goto c
B:q=p
goto C
a:return
l:W= *_i32(a,uint32(f)+12)
X=int32(*_u8(a,uint32(d)+4))
if X&1!=0{goto D
}
E:t=0
Z= *_i32(a,uint32(d)+8)
u=int32(*_i16(a,uint32(d)+4))
if u<t{goto F
}
v=u>>5
G:aa=Fn35518(m,d,t,v,T,0,W)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto m
D:Y=2
*_u16(a,uint32(d)+4)=uint16(Y)
goto E
F:v=Z
goto G
n:l=l0+580
ad=int32(*_u8(a,uint32(l)+4))
if ad&1!=0{goto H
}
I:w=0
af= *_i32(a,uint32(l0)+588)
x=int32(*_i16(a,uint32(l0)+584))
if x<w{goto J
}
y=x>>5
K:ag=Fn35518(m,l,w,y,l1,0,3)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn35527(m,l0+516,b+168)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto o
H:ae=2
*_u16(a,uint32(l)+4)=uint16(ae)
goto I
J:y=af
goto K
p:ak= *_i32(a,uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[175]))
if int32(uint32(ak)>>(uint(g)%32))&1!=0{z=g
goto r
}
goto q
t:al= *_i32(a,uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[175]))
if int32(uint32(al)>>(uint(j)%32))&1!=0{B=j
goto v
}
goto u
w:am= *_i32(a,uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[175]))
if int32(uint32(am)>>(uint(k)%32))&1!=0{C=k
goto y
}
goto x
e:o=Fn35658(m,8636814,H,b+160)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c=Fn35660(m,o,8595894,0,b+160)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn35660(m,c,b+164,c,b+160)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+160)
if 0<at{goto f
}
if c==0{goto L
}
au= *_i32(a,uint32(c)+108)
I=au
M:if I<3{goto f
}
av=Fn35653(m,c,2,c,b+160)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
J=0
*_i32(a,uint32(b)+156)=J
ax=Fn35656(m,c,J,b+156,b+160)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l0)+2036)=ax
az=2
*_u16(a,uint32(b)+96)=uint16(az)
*_i32(a,uint32(b)+92)=26254004
*_i32(a,uint32(b)+28)=0
K=Fn35656(m,c,1,b+28,b+160)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b)+24)=K
aB= *_i32(a,uint32(b)+160)
if aB<=0{goto N
}
Fn35503(m,b+92)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
O:L=2
*_u16(a,uint32(b)+32)=uint16(L)
*_i32(a,uint32(b)+28)=26254004
*_i32(a,uint32(b)+236)=0
N=Fn35656(m,c,L,b+236,b+160)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+16)=N
aH= *_i32(a,uint32(b)+160)
if aH<=0{goto P
}
Fn35503(m,b+28)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Q:aM= *_i32(a,uint32(b)+160)
if aM<=0{goto R
}
S:aR=Fn35521(m,b+28)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn35521(m,b+92)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
f:if c!=0{goto T
}
U:if o!=0{goto V
}
g:aX=Fn35521(m,b+168)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto i
d:H=G
goto e
z:G=l0+1947
goto d
A:ao= *_i32(a,uint32(e)+28)
E= *_i32(a,uint32(ao)+4)
if E!=0{goto W
}
F=9844351
X:H=F
goto e
W:F=E
goto X
L:I=0
goto M
N: *_i32(a,uint32(b)+236)=K
aC= *_i32(a,uint32(b)+28)
Fn35513(m,b+92,1,b+236,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b)+236)
*_i32(a,uint32(b)+20)=aE
goto O
P: *_i32(a,uint32(b)+232)=N
aI= *_i32(a,uint32(b)+236)
Fn35513(m,b+28,1,b+232,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+12)=aK
goto Q
R:aN=Fn35527(m,l0+1092,b+28)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=Fn35527(m,l0+644,b+92)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto S
T:Fn35641(m,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto U
V:Fn35641(m,o)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto g
goto g
}
func Fn33207(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,ap,aq,ar,as,V,at,au,W,av,g,d,w,q,x,y int32
var z,A,aw,l,X,Y,ax,Z,aa,r,G,ab,ay,ac,h,i int32
var az,ad,H,ae,af,ag,ah,ai,s,c,b,n,p,t,u,I int32
var o,J,K,aj,ak,e,j,f,v,L,B,C,D,E,F,N int32
var O,P,Q,R,S,T,U,aA,al,am,aB,aC,an int32
var ao int64
k=0
ap= *_i32(a,uint32(l1))
if ap<=k{goto h
}
an=k
i:return an
h:aq= *_i32(a,uint32(l0)+uint32(_consts[176]))
Fn34280(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
as= *_i32(a,uint32(l0)+uint32(_consts[177]))
V=Fn34278(m,as<<1)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
*_i32(a,uint32(l0)+uint32(_consts[176]))=V
if V==0{goto j
}
au= *_i32(a,uint32(l0)+uint32(_consts[177]))
if 0<au{goto k
}
l:aC= *_i32(a,uint32(l1))
an=base.B2i32(aC<=0)
goto i
c:return 0
j: *_i32(a,uint32(l1))=7
return 0
k:W=l0+7272
av= *_i32(a,uint32(l0)+uint32(_consts[178]))
g=0
d=k
w=k
q=k
x=k
y=av
z=k
A=k
m:aw= *_i32(a,uint32(l0)+uint32(_consts[179]))
ao= *_i64(a,uint32(aw+z<<3))
l=base.I32_wrap_i64(int64(uint64(ao)>>32))
if l==q{goto n
}
if uint32(l)<=uint32(y){h=g
i=y
goto d
}
X=g+1
Y=d&65535
Fn35556(m,W,X,Y)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
if 2<g{goto o
}
Z=3
if g<=Z{goto p
}
aa=g
q:r=g
G=l0+7240+g<<2
r:ab= *_i32(a,uint32(G))
if uint32(ab)<uint32(l){goto s
}
h=r+1
i=ab
d:az= *_i32(a,uint32(l0)+uint32(_consts[180]))
if uint32(l)<uint32(az){goto t
}
af=1280
ag=0
ah=160
if uint32(d)<4096{goto u
}
if uint32(d)<=63487{goto v
}
ai=1
*_u8(a,uint32(l0)+uint32(_consts[181]))=uint8(ai)
N=h
O=d
P=w
Q=ai
R=q
S=x
T=i
U=A
g:aA= *_i32(a,uint32(l0)+uint32(_consts[176]))
al=1
*_u16(a,uint32(aA+z<<(uint(al)%32)))=uint16(Q)
am=z+al
aB= *_i32(a,uint32(l0)+uint32(_consts[177]))
if am<aB{g=N
d=O
w=P
q=R
x=S
y=T
z=am
A=U
goto m
}
goto l
b:I=base.I32_wrap_i64(ao)
o=int32(uint32(I)>>16)
if n==o{goto w
}
if c==0{goto x
}
if uint32(I)<=83886079{goto y
}
K=0
if o==1280{goto z
}
aj=192
if uint32(b)<uint32(aj){e=K
j=o
f=aj
goto a
}
if 351<uint32(b){L=c
goto e
}
ak=K
A:e=ak
j=o
f=b+32
a:if 1281<=uint32(I&16191){goto B
}
v=e
C:if uint32(c-3072)<=1016{B=c
C=v
D=j
E=f
F=c|v
goto f
}
B=c
C=v
D=j
E=f
F=c|f|v
f:N=s
O=B
P=C
Q=F
R=t
S=D
T=u
U=E
goto g
n:s=g
c=d
b=A
n=x
p=w
t=q
u=y
goto b
o:h=X
i= -1
goto d
p:aa=Z
goto q
D:h=r+2
i= -1
goto d
s:Fn35556(m,W,r+2,Y)
a=m.M
ay=m.ExcPending
if ay!=0{goto c
}
ac=r+1
if ac!=aa{r=ac
G=G+4
goto r
}
goto D
E:s=h
c=d+8
b=ae
n=ad
p=H
t=l
u=i
goto b
t:ad=1280
H=0
ae=160
if d==H{goto F
}
if uint32(d)<=4087{goto E
}
N=h
O=d
P=w
Q=1
R=q
S=x
T=i
U=A
goto g
F:s=h
c=3072
b=ae
n=ad
p=H
t=l
u=i
goto b
u:s=h
c=4096
b=ah
n=af
p=ag
t=l
u=i
goto b
v:s=h
c=d+1024
b=ah
n=af
p=ag
t=l
u=i
goto b
e:B=L
C=p
D=n
E=b
F=1
goto f
w:e=p
j=n
f=b
goto a
x:if b==0{goto G
}
if 991<uint32(b){goto H
}
e=0
j=o
f=b+32
goto a
G:e=0
j=o
f=384
goto a
H:L=0
goto e
y:J=0
if b==160{e=J
j=o
f=J
goto a
}
if uint32(b)<=127{ak=J
goto A
}
L=c
goto e
z:e=K
j=1280
f=160
goto a
B:if 6<uint32(e){B=c
C=e
D=j
E=f
F=1
goto f
}
v=e+1
goto C
}
func Fn33489(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,B,C,D,E,d,F,e,f,G,q,g,h,r,s,i int32
var t,u,j,H,I,v,J,w,K,L,N,O,P,x,c,Q int32
var R,S,T,b,U,y,V,W,X,k,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,l,an,ao,ap,aq,ar,as int32
var z,n,at,au,av,A,aw,o,ax,ay,az int32
p=0
B=m.G0
C=m.G4
if B-C<65536{goto j
}
D=m.G0
m.G0=D-32
E= *_i32(a,uint32(l2))
if 0<E{goto c
}
d=0
*_u8(a,uint32(l0)+338)=uint8(d)
*_u16(a,uint32(l0)+336)=uint16(d)
F= *_i32(a,uint32(l0)+100)
e=int32(*_i16(a,uint32(l0)+96))
if e<d{goto k
}
f=e>>5
l:if f<=0{goto b
}
G= *_i32(a,uint32(l0)+108)
if e&2!=0{goto m
}
q=G
n:g=q
h=p
r=f
s=p
o:i=int32(*_u16(a,uint32(g)))
t=base.B2i32(i==39)
if i==24180{goto p
}
j=s
q:if h&255!=t{goto d
}
switch i-109{case 0:goto r
default:case 6:goto s
}
d:v=r-1
if v!=0{g=g+2
h=h^t
r=v
s=j
goto o
}
J=int32(*_u8(a,uint32(l0)+160))
if J&1==0{goto b
}
if j==0{goto b
}
w= *_i32(a,uint32(l0)+76)
if w==0{goto b
}
K= *_i32(a,uint32(w))
L= *_i32(a,uint32(K-4))
N= *_i32(a,uint32(L)+4)
O= *(*int32)(unsafe.Add(a,_consts[182]))
if N!=O{goto b
}
P=int32(*_u8(a,uint32(l0+284)+4))
switch P{case 0:x=9844351
goto g
case 1:goto t
case 2:goto u
default:}
base.Wasm_trap_unreachable()
for{}
j:base.Wasm_trap_unreachable()
for{}
e:az=m.G0
m.G0=az+32
return
c:goto e
b:b=Fn32781(m,l1,l2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0)+80)=b
y= *_i32(a,uint32(l2))
if b!=0{goto v
}
if 0<y{goto c
}
*_i32(a,uint32(l2))=2
goto c
k:f=F
goto l
m:q=l0+98
goto n
p:u=1
*_u8(a,uint32(l0)+338)=uint8(u)
j=u
goto q
s:I=1
*_u8(a,uint32(l0)+337)=uint8(I)
goto d
r:H=1
*_u8(a,uint32(l0)+336)=uint8(H)
goto d
h:Q=int32(*_u8(a,uint32(c)))
if Q!=106{goto b
}
R=int32(*_u8(a,uint32(c)+1))
if R!=97{goto b
}
S=int32(*_u8(a,uint32(c)+2))
if S!=0{goto b
}
Fn32795(m,l0+156,25883968,-1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
g:c=x
goto h
t:x=l0+289
goto g
u:c=l0+289
goto h
a:return
v:if 0<y{goto c
}
V= *_i32(a,uint32(b))
W= *_i32(a,uint32(V)+104)
m.T0[W].(func(*base.Module,int32,int32))(m,b,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
k=Fn15043(m,b,25862280,25838992,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if k!=0{goto w
}
x:ac= *_i32(a,uint32(b))
ad= *_i32(a,uint32(ac)+92)
m.T0[ad].(func(*base.Module,int32,int32))(m,b,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b))
ag= *_i32(a,uint32(af)+120)
m.T0[ag].(func(*base.Module,int32,int32))(m,b,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l2))
if 0<ai{goto f
}
aj=int32(*_u8(a,uint32(l0)+160))
if aj&1!=0{goto y
}
z:Fn35368(m,28248444)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+344)
if am!=0{goto i
}
l=Fn34278(m,152)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if l!=0{goto A
}
*_i32(a,uint32(l2))=7
*_i32(a,uint32(l0)+344)=0
i:ao= *(*int32)(unsafe.Add(a,_consts[183]))
Fn37808(m,ao)
a=m.M
ap= *_i32(a,uint32(l2))
if 0<ap{goto f
}
Fn33490(m,l0,l1,l0+156,0,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn33490(m,l0,l1,l0+220,1,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f:as= *_i32(a,uint32(l2))
if 0<as{goto c
}
z= *_i32(a,uint32(l0)+80)
if z==0{goto c
}
n=Fn15043(m,z,25862280,25838992,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if n==0{goto c
}
au= *_i32(a,uint32(n))
av= *_i32(a,uint32(au)+156)
A=m.T0[av].(func(*base.Module,int32)int32)(m,n)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if A==0{goto c
}
o=Fn34278(m,16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if o!=0{goto B
}
*_i32(a,uint32(l2))=7
*_i32(a,uint32(l0)+348)=0
goto e
w:Z= *_i32(a,uint32(k))
aa= *_i32(a,uint32(Z)+264)
m.T0[aa].(func(*base.Module,int32,int32))(m,k,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto x
y:ak=int32(*_u8(a,uint32(l0)+224))
if ak&1!=0{goto f
}
goto z
A:base.MemoryFill(m,l,int32(0),int32(152))
*_i32(a,uint32(l0)+344)=l
goto i
B:Fn33478(m,o,l0+284,A,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l0)+348)=o
goto e
}
func Fn33570(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,ak,c,al,l,I,am,q,an,J,n,r,K,ao,o,ap int32
var s,L,t,aq,N,ar,u,as,e,v,at,O,P,au,Q,av int32
var i,d,aw,w,p,R,S,ax,ay,T,x,az,aA,aB,aC,aD int32
var U,aE,V,aF,y,z,aG,f,A,aH,W,X,aI,Y,aJ,B int32
var j,k,aK,C,D,aL,Z,aM,aa,E,aN,g,F,aO,ab,ac int32
var aP,ad,aQ,G,ae,aR,af,ag,aS,H,aT,aU,b int32
var ah,ai,aj int64
h=0
ak=m.G0
c=ak-16
m.G0=c
al= *_i32(a,uint32(l0)+8)
l=int32(*_i16(a,uint32(l0)+4))
if l<h{goto l
}
I=l>>5
m:if I<3{b=h
goto a
}
if l&17!=0{q=0
goto b
}
if l&2!=0{q=l0+6
goto b
}
am= *_i32(a,uint32(l0)+16)
q=am
b:an=m.G0
J=16
n=an-J
m.G0=n
r=0
*_i32(a,uint32(n)+12)=r
K=3
ao=Fn35747(m,q,K,25885340,K,69632,r,r,n+12)
a=m.M
m.G0=n+J
if ao!=0{b=h
goto a
}
*_i32(a,uint32(l1))=1
o=0
*_i32(a,uint32(l2))=o
*_i32(a,uint32(l3))=o
*_i32(a,uint32(l4))=o
ap= *_i32(a,uint32(l0)+8)
s=int32(*_i16(a,uint32(l0)+4))
if s<o{goto n
}
L=s>>5
o:if uint32(L)<4{b=h
goto a
}
t=l0+6
aq= *_i32(a,uint32(l0)+16)
if s&2!=0{goto p
}
N=aq
q:ar=int32(*_u16(a,uint32(N)+6))
switch ar-43{case 0:goto c
default:b=h
case 2:goto r
}
a:m.G0=c+16
return b
l:I=al
goto m
n:L=ap
goto o
c: *_i32(a,uint32(c)+12)=4
u=c+12
as= *_i32(a,uint32(u))
e=as
v=0
s:at= *_i32(a,uint32(l0)+8)
O=int32(*_i16(a,uint32(l0)+4))
if O<0{goto t
}
P=O>>5
u:if P<=e{goto d
}
au=Fn35538(m,l0,e)
a=m.M
Q=Fn34929(m,au,10)
a=m.M
if Q<0{goto d
}
ah=base.I64_extend_i32_u(Q)+base.I64_extend_i32_s(v)*10
if ah<=2147483647{e=e+1
v=base.I32_wrap_i64(ah)
goto s
}
i= -1
e: *_i32(a,uint32(l2))=i
d= *_i32(a,uint32(c)+12)
aw= *_i32(a,uint32(l0)+8)
w=int32(*_i16(a,uint32(l0)+4))
if w<0{goto v
}
p=w>>5
w:if d==p{goto x
}
if 1<uint32(d-5){goto y
}
if uint32(p)<=uint32(d){goto z
}
aE= *_i32(a,uint32(l0)+16)
if w&2!=0{goto A
}
V=aE
B:aF=int32(*_u16(a,uint32(d<<1+V)))
if aF!=58{goto C
}
y=d+1
*_i32(a,uint32(c)+12)=y
if p==y{goto D
}
z=c+12
aG= *_i32(a,uint32(z))
f=aG
A=0
E:aH= *_i32(a,uint32(l0)+8)
W=int32(*_i16(a,uint32(l0)+4))
if W<0{goto F
}
X=W>>5
G:if X<=f{goto f
}
aI=Fn35538(m,l0,f)
a=m.M
Y=Fn34929(m,aI,10)
a=m.M
if Y<0{goto f
}
ai=base.I64_extend_i32_u(Y)+base.I64_extend_i32_s(A)*10
if ai<=2147483647{f=f+1
A=base.I32_wrap_i64(ai)
goto E
}
B= -1
g: *_i32(a,uint32(l3))=B
j= *_i32(a,uint32(c)+12)
if j-y!=2{goto H
}
k=0
aK= *_i32(a,uint32(l0)+8)
C=int32(*_i16(a,uint32(l0)+4))
if C<k{goto I
}
D=C>>5
J:if D<=j{goto h
}
if uint32(D)<=uint32(j){b=k
goto a
}
aL= *_i32(a,uint32(l0)+16)
if C&2!=0{goto K
}
Z=aL
L:aM=int32(*_u16(a,uint32(j<<1+Z)))
if aM!=58{b=k
goto a
}
aa=j+1
*_i32(a,uint32(c)+12)=aa
E=c+12
aN= *_i32(a,uint32(E))
g=aN
F=0
M:aO= *_i32(a,uint32(l0)+8)
ab=int32(*_i16(a,uint32(l0)+4))
if ab<0{goto N
}
ac=ab>>5
O:if ac<=g{goto i
}
aP=Fn35538(m,l0,g)
a=m.M
ad=Fn34929(m,aP,10)
a=m.M
if ad<0{goto i
}
aj=base.I64_extend_i32_u(ad)+base.I64_extend_i32_s(F)*10
if aj<=2147483647{g=g+1
F=base.I32_wrap_i64(aj)
goto M
}
G= -1
j: *_i32(a,uint32(l4))=G
ae= *_i32(a,uint32(c)+12)
if ae-aa!=2{b=k
goto a
}
aR= *_i32(a,uint32(l0)+8)
af=int32(*_i16(a,uint32(l0)+4))
if af<0{goto P
}
ag=af>>5
Q:if ae<ag{b=k
goto a
}
h:aS= *_i32(a,uint32(l2))
H=aS
k:if 23<H{goto R
}
aT= *_i32(a,uint32(l3))
if 59<aT{b=0
goto a
}
aU= *_i32(a,uint32(l4))
b=base.B2i32(aU<60)
goto a
r: *_i32(a,uint32(l1))= -1
goto c
p:N=t
goto q
d:av= *_i32(a,uint32(u))
if e==av{goto S
}
*_i32(a,uint32(u))=e
i=v
goto e
t:P=at
goto u
S:i= -1
goto e
v:p=aw
goto w
x:if 10<uint32(d){goto T
}
R=int32(1)<<(uint(d)%32)
if R&96!=0{goto h
}
if R&384==0{goto U
}
S=100
ax=base.I32_rem_s(i,S)
*_i32(a,uint32(l3))=ax
ay= *_i32(a,uint32(l2))
T=base.I32_div_s(ay,S)
*_i32(a,uint32(l2))=T
H=T
goto k
T:b=0
goto a
V:x=100
az=base.I32_rem_s(i,x)
*_i32(a,uint32(l4))=az
aA= *_i32(a,uint32(l2))
aB=base.I32_div_s(aA,x)
aC=base.I32_rem_s(aB,x)
*_i32(a,uint32(l3))=aC
aD= *_i32(a,uint32(l2))
U=base.I32_div_s(aD,int32(10000))
*_i32(a,uint32(l2))=U
H=U
goto k
U:if int32(1)<<(uint(d)%32)&1536!=0{goto V
}
b=0
goto a
y:b=0
goto a
z:b=0
goto a
A:V=t
goto B
C:b=0
goto a
D:b=0
goto a
f:aJ= *_i32(a,uint32(z))
if f==aJ{goto W
}
*_i32(a,uint32(z))=f
B=A
goto g
F:X=aH
goto G
W:B= -1
goto g
H:b=0
goto a
I:D=aK
goto J
K:Z=t
goto L
i:aQ= *_i32(a,uint32(E))
if g==aQ{goto X
}
*_i32(a,uint32(E))=g
G=F
goto j
N:ac=aO
goto O
X:G= -1
goto j
P:ag=aR
goto Q
R:b=0
goto a
}
func Fn33804(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,aQ,b,aR,w,aS,aT,aU,aV,c,aW,aX,aY,g,aZ,x int32
var U,a0,a1,V,W,a2,y,a3,z,X,Y,A,a4,a5,a6,a7 int32
var a8,a9,ba,bb,bc,bd,be,bf,d,bg,Z,aa,ab,ac,B,bh int32
var ad,C,D,E,bi,ae,af,ag,ah,F,bj,ai,G,aj,H,n int32
var bk,I,o,bl,ak,bm,bn,al,am,J,bo,bp,an,ao,K,bq int32
var br,bs,bt,bu,h,bv,L,bw,ap,p,i,bx,N,by,bz,bA int32
var aq,ar,j,bB,as,k,q,bC,at,au,av,aw,r,s,ax,t int32
var bD,ay,u,bE,az,O,aA,bF,bG,bH,aB,bI,aC,bJ,bK,bL int32
var aD,aE,aF,aG,bM,aH,aI,aJ,aK,P,bN,aL,Q,aM,bO,aN int32
var bP,aO,bQ,bR,bS,aP,bT,R,bU,bV,bW,e,f,bX,S,v int32
var bY,bZ,b0,T int32
var b1 int64
_,_=br,bt
l=0
aQ=m.G0
b=aQ-96
m.G0=b
aR= *_i32(a,uint32(l1))
if l<aR{T=l
goto i
}
w=Fn34278(m,164)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if w!=0{goto t
}
u: *_i32(a,uint32(l1))=7
S=l
v=w
v:if v==0{T=S
goto i
}
bY= *_i32(a,uint32(v))
bZ= *_i32(a,uint32(bY)+4)
m.T0[bZ].(func(*base.Module,int32))(m,v)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
T=S
i:m.G0=b+96
return T
w:aY= *_i32(a,uint32(l0)+128)
g=Fn35666(m,aY,8749833,0,l1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
x=0
*_i32(a,uint32(b)+92)=x
U=b+92
if l1!=0{goto x
}
y:A=0
j:a4= *_i32(a,uint32(l0)+4)
a5= *_i32(a,uint32(a4)+52)
a6= *_i32(a,uint32(b)+92)
Fn33166(m,a5,A,a6,c,l1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(l1))
if 0<a8{e=l
f=c
goto b
}
*_i32(a,uint32(b)+52)=0
a9= *_i32(a,uint32(l0)+128)
ba=Fn35668(m,a9,8989022,b+16,b+52)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(b)+52)
if bc<=0{goto z
}
A:d=l0+44
bg=int32(*_u8(a,uint32(d)+4))
switch bg{case 0:C=9844351
goto c
case 1:goto B
case 2:goto C
default:}
base.Wasm_trap_unreachable()
for{}
a:return 0
t:aT= *_i32(a,uint32(l0)+4)
aU= *_i32(a,uint32(aT)+52)
aV= *_i32(a,uint32(aU)+20)
c=Fn33155(m,w,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(c)+20)
if aX!=0{goto w
}
goto u
x:a0= *_i32(a,uint32(l1))
if 0<a0{A=x
goto j
}
if g!=0{goto D
}
Y=1
E: *_i32(a,uint32(l1))=Y
goto y
D:a1= *_i32(a,uint32(g)+4)
V= *_i32(a,uint32(g)+88)
if V&-268435456==268435456{goto F
}
z=0
X=x
G:if U!=0{goto H
}
I:if z!=0{A=z
goto j
}
Y=17
goto E
F:W=V&268435455
if W!=0{goto J
}
y=26272376
K:a3= *_i32(a,uint32(y))
z=y+4
X=a3
goto G
J:a2= *_i32(a,uint32(a1+20)+4)
y=a2+W<<2
goto K
H: *_i32(a,uint32(U))=X
goto I
b:if g!=0{goto L
}
k:S=e
v=f
goto v
z: *_i32(a,uint32(b)+88)=ba
bd= *_i32(a,uint32(b)+16)
Fn35513(m,c+24,1,b+88,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+12)=bf
goto A
l:E=l0+8
bi=int32(*_u8(a,uint32(E)+4))
switch bi{case 0:G=9844351
goto d
case 1:goto M
case 2:goto N
default:}
base.Wasm_trap_unreachable()
for{}
c:D=C
goto l
B:C=l0+63
goto c
C:Z= *_i32(a,uint32(d)+28)
aa= *_i32(a,uint32(Z)+8)
if aa!=0{C=aa
goto c
}
ab=9844351
ac= *_i32(a,uint32(Z)+4)
if ac!=0{goto O
}
B=ab
P:bh=int32(*_u8(a,uint32(B)))
if bh==64{goto Q
}
ad=B
R:D=ad
goto l
O:B=ac
goto P
Q:ad=ab
goto R
m:H=0
n=Fn34401(m,b+52,D,H,H,H)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
I=0
o=Fn34401(m,b+16,aj,I,I,I)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ak=9844351
bm=int32(*_u8(a,uint32(o)+4))
switch bm{case 0:J=ak
goto e
case 1:goto S
case 2:goto T
default:}
U:base.Wasm_trap_unreachable()
for{}
d:aj=G
goto m
M:G=l0+27
goto d
N:ae= *_i32(a,uint32(E)+28)
af= *_i32(a,uint32(ae)+8)
if af!=0{G=af
goto d
}
ag=9844351
ah= *_i32(a,uint32(ae)+4)
if ah!=0{goto V
}
F=ag
W:bj=int32(*_u8(a,uint32(F)))
if bj==64{goto X
}
ai=F
Y:aj=ai
goto m
V:F=ah
goto W
X:ai=ag
goto Y
Z:br=Fn34397(m,o)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=Fn34397(m,n)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bq==0{goto n
}
h=Fn35658(m,8794451,D,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
L=0
bw= *_i32(a,uint32(l1))
if L<bw{goto aa
}
ap=0
*_i32(a,uint32(b)+52)=ap
p=l0+96
i=Fn35660(m,h,8497009,ap,b+52)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
N=b+52
if N!=0{goto ab
}
ac:j=0
o:bB= *_i32(a,uint32(b)+52)
if 0<bB{goto p
}
as= *_i32(a,uint32(b)+16)
if 15<as{goto p
}
k=as+1
if k<=0{goto f
}
if k&1!=0{goto ad
}
au=j
av=p
aw=k
ae:if k==1{goto f
}
r=au
s=av
ax=aw+2
af:t=int32(*_u16(a,uint32(r)))
if uint32(t)<=127{goto ag
}
ah:ay=0
ai: *_u8(a,uint32(s))=uint8(ay)
u=int32(*_u16(a,uint32(r+2)))
if uint32(u)<=127{goto aj
}
ak:az=0
al: *_u8(a,uint32(s+1))=uint8(az)
O=2
aA=ax-O
if O<aA{r=r+4
s=s+O
ax=aA
goto af
}
f:if i!=0{goto am
}
an:if h==0{goto n
}
Fn35641(m,h)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
n:aB=c+88
Fn34404(m,aB,d)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
aC=l0+80
bJ=Fn37990(m,aC,l0+96)
a=m.M
if bJ==0{goto ao
}
aN=aC
ap:Fn33806(m,aB,8733193,aN,l1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
aq:aO=0
bQ= *_i32(a,uint32(l1))
if aO<bQ{e=aO
f=c
goto b
}
bR=int32(*_u8(a,uint32(l0)+116))
if bR!=0{goto ar
}
as:bS= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(c)+140)=bS
*_i32(a,uint32(l0)+120)=0
aP=Fn34278(m,56)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if aP==0{goto at
}
R=Fn33171(m,aP,E,c)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(R)+8)
*_i32(a,uint32(R)+8)=bV+1
e=R
f=0
goto b
g:bq=Fn37990(m,J,K)
a=m.M
goto Z
au:K=n+19
goto g
e:bo=int32(*_u8(a,uint32(n)+4))
switch bo{case 0:K=ak
goto g
case 1:goto au
case 2:goto av
default:goto U
}
S:J=o+19
goto e
T:bn= *_i32(a,uint32(o)+28)
al= *_i32(a,uint32(bn)+4)
if al!=0{goto aw
}
am=9844351
ax:J=am
goto e
aw:am=al
goto ax
av:bp= *_i32(a,uint32(n)+28)
an= *_i32(a,uint32(bp)+4)
if an!=0{goto ay
}
ao=9844351
az:K=ao
goto g
ay:ao=an
goto az
aa:if h==0{e=L
f=c
goto b
}
Fn35641(m,h)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
e=L
f=c
goto b
ab:by= *_i32(a,uint32(N))
if 0<by{j=0
goto o
}
if i!=0{goto aA
}
ar=1
aB: *_i32(a,uint32(N))=ar
goto ac
aA:bz= *_i32(a,uint32(i)+4)
bA= *_i32(a,uint32(i)+88)
aq=Fn35694(m,bz+20,bA,b+16)
a=m.M
if aq!=0{j=aq
goto o
}
ar=17
goto aB
p:bF=int32(*(*uint8)(unsafe.Add(a,_consts[184])))
*_u8(a,uint32(p)+8)=uint8(bF)
b1= *(*int64)(unsafe.Add(a,_consts[185]))
*_i64(a,uint32(p))=b1
goto f
ad:q=int32(*_u16(a,uint32(j)))
if uint32(q)<=127{goto aC
}
aD:at=0
aE: *_u8(a,uint32(p))=uint8(at)
au=j+2
av=l0+97
aw=k-1
goto ae
aC:bC= *_i32(a,uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[175]))
if int32(uint32(bC)>>(uint(q)%32))&1!=0{at=q
goto aE
}
goto aD
ag:bD= *_i32(a,uint32(int32(uint32(t)>>3)&8188)+uint32(_consts[175]))
if int32(uint32(bD)>>(uint(t)%32))&1!=0{ay=t
goto ai
}
goto ah
aj:bE= *_i32(a,uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[175]))
if int32(uint32(bE)>>(uint(u)%32))&1!=0{az=u
goto al
}
goto ak
am:Fn35641(m,i)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto an
ao:bK=int32(*_u8(a,uint32(d)+4))
switch bK{case 0:aF=9844351
goto q
case 1:goto aF
case 2:goto aG
default:}
base.Wasm_trap_unreachable()
for{}
r:bM=int32(*_u8(a,uint32(d)+4))
switch bM{case 0:Q=9844351
goto h
case 1:goto aH
case 2:goto aI
default:}
base.Wasm_trap_unreachable()
for{}
q:aG=aF
goto r
aF:aF=l0+63
goto q
aG:bL= *_i32(a,uint32(d)+28)
aD= *_i32(a,uint32(bL)+4)
if aD!=0{goto aJ
}
aE=9844351
aK:aG=aE
goto r
aJ:aE=aD
goto aK
s:bO=Fn37990(m,aG,aM)
a=m.M
if bO==0{goto aq
}
aN=0
goto ap
h:aM=Q
goto s
aH:Q=l0+63
goto h
aI:aH= *_i32(a,uint32(d)+28)
aI= *_i32(a,uint32(aH)+8)
if aI!=0{Q=aI
goto h
}
aJ=9844351
aK= *_i32(a,uint32(aH)+4)
if aK!=0{goto aL
}
P=aJ
aM:bN=int32(*_u8(a,uint32(P)))
if bN==64{goto aN
}
aL=P
aO:aM=aL
goto s
aL:P=aK
goto aM
aN:aL=aJ
goto aO
ar: *_i32(a,uint32(l1))= -127
goto as
at: *_i32(a,uint32(l1))=7
e=0
f=c
goto b
L:Fn35641(m,g)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto k
goto k
}
func Fn33813(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var I,J,K,d,L,s,t,u,N,O,P,Q,R,o,v,S int32
var T,U,V,W,c,p,X,h,Y,Z,aa,ab,ac,f,i,w int32
var ad,j,ae,af,e,b,ag,ah,ai,x,y,aj,ak,k,al,am int32
var an,z,ao,ap,aq,ar,A,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,q,aM,aN,B,aO int32
var C,aP,aQ,aR,D,aS,aT,aU,aV,E,r,F,aW,aX,aY,aZ int32
var a0,l,a1,a2,g,a3,a4,a5,a6,G,n int32
var H int64
var a7 float64
_,_,_,_,_,_,_,_=V,ah,aq,au,ay,aC,aZ,a1
I=m.G0
J=m.G4
if I-J<65536{goto i
}
K=m.G0
d=K-128
m.G0=d
L= *_i32(a,uint32(l5))
if 0<L{n=0
goto b
}
s= *(*int32)(unsafe.Add(a,_consts[186]))
if s!=0{goto j
}
k:if l0!= -2{goto l
}
*_i32(a,uint32(d)+60)=l3
c=d- -64
p=base.B2i32(l4== -1)
X=8
*_u16(a,uint32(c)+4)=uint16(X)
*_i32(a,uint32(c))=26254004
h= *_i32(a,uint32(d+60))
if h==0{goto m
}
if l4< -1{goto c
}
if base.B2i32(p==0)&base.B2i32(l4== -1)!=0{goto c
}
if p==0{goto e
}
if l4== -1{goto e
}
Z=int32(*_u16(a,uint32(h+l4<<1)))
if Z!=0{goto c
}
f=l4
i=8
f:if f<=1023{goto n
}
*_i32(a,uint32(c)+8)=f
w=i| -32
o: *_i32(a,uint32(c)+16)=h
*_u16(a,uint32(c)+4)=uint16(w)
*_i32(a,uint32(c)+12)=f+base.B2i32(p!=0)
g:ad= *_i32(a,uint32(d)+60)
*_i32(a,uint32(d)+16)=ad
j=Fn34278(m,360)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if l2==0{goto p
}
if j==0{goto q
}
r=0
F=Fn34401(m,d+24,l2,r,r,r)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn33492(m,j,c,F,l5)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn34397(m,F)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
l=aX
d:a1=Fn35521(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
g=l
h:if g==0{goto r
}
a3= *_i32(a,uint32(l5))
if 0<a3{goto s
}
G=g
t:n=G
b:m.G0=d+128
return n
i:base.Wasm_trap_unreachable()
for{}
j:t=0
u=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,t,t,l3,l4,l5)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if u!=0{n=u
goto b
}
goto k
a:return 0
l:if l2==0{goto u
}
o=0
v=Fn34401(m,d- -64,l2,o,o,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn31858(m,l1,l0,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn34397(m,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g=T
goto h
u:O=Fn34393(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn31858(m,l1,l0,O)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
g=Q
goto h
m:Y=2
*_u16(a,uint32(c)+4)=uint16(Y)
goto g
e:if l4!= -1{f=l4
i=8
goto f
}
ab=Fn35766(m,h)
a=m.M
ac=int32(*_u16(a,uint32(c)+4))
f=ab
i=ac
goto f
c:aa=1
*_u16(a,uint32(c)+4)=uint16(aa)
*_i64(a,uint32(c)+12)=0
goto g
n:w=i&31|f<<5
goto o
p:if j==0{goto v
}
af=m.G0
e=af-16
m.G0=e
b=Fn31846(m,j)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b))=25883752
ah=Fn35514(m,b+92,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
x=2
*_u16(a,uint32(b)+224)=uint16(x)
y=26254004
*_i32(a,uint32(b)+220)=y
*_u16(a,uint32(b)+160)=uint16(x)
*_i32(a,uint32(b)+156)=y
aj=Fn34393(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
k=Fn34402(m,b+284,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+356)=0
H=0
*_i64(a,uint32(b)+344)=H
*_i64(a,uint32(b)+320)=H
Fn35503(m,b+156)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn35503(m,b+220)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
z=0
*_i32(a,uint32(e)+12)=z
ao= *_i32(a,uint32(b))
ap= *_i32(a,uint32(ao)+108)
aq=m.T0[ap].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,z,1,e+12)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
A=1
as= *_i32(a,uint32(b))
at= *_i32(a,uint32(as)+108)
au=m.T0[at].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,A,A,e+12)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b))
ax= *_i32(a,uint32(aw)+108)
ay=m.T0[ax].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,2,1,e+12)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b))
aB= *_i32(a,uint32(aA)+108)
aC=m.T0[aB].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,3,1,e+12)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l5))
if aE<=0{goto w
}
x:aJ=Fn33445(m,k,l5)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+320)=aJ
Fn33489(m,b,k,l5)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
q= *_i32(a,uint32(b)+76)
if q!=0{goto y
}
z:m.G0=e+16
l=b
goto d
v:l=0
goto d
w:aF=Fn33573(m,k)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn31670(m,aF,k,l5)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+76)=aH
goto x
y:aM= *_i32(a,uint32(q))
aN= *_i32(a,uint32(aM)+208)
B=m.T0[aN].(func(*base.Module,int32)int32)(m,q)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_u8(a,uint32(b)+352)=uint8(B)
if B!=0{goto A
}
*_i64(a,uint32(b)+328)=4503599627370496
E= -1
B: *_i32(a,uint32(b)+340)=E
goto z
A:C= *_i32(a,uint32(b)+76)
aP= *_i32(a,uint32(C))
aQ= *_i32(a,uint32(aP)+212)
a7=m.T0[aQ].(func(*base.Module,int32)float64)(m,C)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_f64(a,uint32(b)+328)=a7
D= *_i32(a,uint32(b)+76)
aS= *_i32(a,uint32(D))
aT= *_i32(a,uint32(aS)+216)
aU=m.T0[aT].(func(*base.Module,int32)int32)(m,D)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
E=aU
goto B
q:l=0
goto d
r: *_i32(a,uint32(l5))=7
n=0
goto b
s:a4= *_i32(a,uint32(g))
a5= *_i32(a,uint32(a4)+4)
m.T0[a5].(func(*base.Module,int32))(m,g)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
G=0
goto t
}
func Fn34231(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var P,p,q,t,r,b,i,Q,g,R,S,T,u,v,w,U int32
var x,l,n,d,e,y,z,A,c,V,B,C,f,W,X,Y int32
var D,E,F,Z,j,k,s,G,H,o,I,h,J,aa,K,L int32
var N,O int32
if l2!=0{goto d
}
P=int32(*_u8(a,uint32(l1)))
p=P
q=l1+1
e:t=p+1
if 5<=p{goto f
}
y=t
z=q
g:A=y+1
c=z
h:V=int32(*_u8(a,uint32(c)))
if V==l3{goto i
}
H=c+2
o=int32(*_u8(a,uint32(c)+1))
if uint32(o)<162{h=H
goto c
}
if uint32(o)<=215{h=c+3
goto c
}
if uint32(o)<=251{h=c+4
goto c
}
I=1
h=H+int32(uint32(o)>>(uint(I)%32))&I+3
c:J=A-1
if 2<J{A=J
c=h
goto h
}
aa=int32(*_u8(a,uint32(h)))
if aa==l3{goto j
}
N=0
*_i32(a,uint32(l0)+8)=N
O=N
k:return O
d:p=l2
q=l1
goto e
f:r=t
b=q
l:i=int32(uint32(r)>>1)
Q=int32(*_u8(a,uint32(b)))
if l3<Q{goto m
}
x=b+2
l=r-i
n=int32(*_u8(a,uint32(b)+1))
if uint32(n)<192{d=l
e=x
goto a
}
if uint32(n)<=239{d=l
e=b+3
goto a
}
if uint32(n)<=253{d=l
e=b+4
goto a
}
d=l
e=x+n&1+3
a:if 5<d{r=d
b=e
goto l
}
y=d
z=e
goto g
m:g=int32(*_u8(a,uint32(b)+1))
if uint32(g)<192{goto n
}
if uint32(g)<=239{goto o
}
if uint32(g)<=253{goto p
}
u=int32(*_u8(a,uint32(b)+4))
v=int32(*_u8(a,uint32(b)+3))
w=int32(*_u8(a,uint32(b)+2))
if g==254{d=i
e=b+5+(v<<8|w<<16|u)
goto a
}
U=int32(*_u8(a,uint32(b)+5))
d=i
e=b+6+(U|(v<<16|w<<24|u<<8))
goto a
n:d=i
e=b+2+g
goto a
o:R=int32(*_u8(a,uint32(b)+2))
d=i
e=R|g<<8+b-49149
goto a
p:S=int32(*_u8(a,uint32(b)+3))
T=int32(*_u8(a,uint32(b)+2))
d=i
e=S|(g<<16|T<<8)+b-15728636
goto a
i:B=1
C=c+B
f=int32(*_u8(a,uint32(C)))
if f&B!=0{goto q
}
if uint32(f)<=161{goto r
}
if uint32(f)<=215{goto s
}
if uint32(f)<=251{goto t
}
D=int32(*_u8(a,uint32(c)+4))
E=int32(*_u8(a,uint32(c)+3))
F=int32(*_u8(a,uint32(c)+2))
if f==252{goto u
}
Z=int32(*_u8(a,uint32(c)+5))
j=Z|(E<<16|F<<24|D<<8)
k=c+6
b:s=j+k
G=int32(*_u8(a,uint32(s)))
if uint32(G)<32{goto v
}
*_i32(a,uint32(l0)+8)=s
return G&1^3
q: *_i32(a,uint32(l0)+8)=C
return 2
r:j=int32(uint32(f)>>1)-16
k=c+2
goto b
s:W=int32(*_u8(a,uint32(c)+2))
j=W+f<<7-20736
k=c+3
goto b
t:X=int32(*_u8(a,uint32(c)+3))
Y=int32(*_u8(a,uint32(c)+2))
j=X|(f<<15+Y<<8)-7077888
k=c+4
goto b
u:j=E<<8|F<<16|D
k=c+5
goto b
v: *_i32(a,uint32(l0)+8)=s
return 1
j:K=1
*_i32(a,uint32(l0)+8)=h+K
L=int32(*_u8(a,uint32(h)+1))
if uint32(L)<32{O=K
goto k
}
return L&1^3
}
func Fn34480(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var K,az,b,aA,aB,j,g,f,L,aC,u,N,O,P,aD,k int32
var l,Q,v,w,n,R,S,o,d,c,aE,x,aF,T,U,y int32
var z,V,W,aG,aH,aI,aJ,aK,A,X,aL,h,Y,Z,aM,aN int32
var aa,ab,e,B,ac,C,ad,aO,p,aP,D,q,ae,af,E,ag int32
var ah,ai,r,aQ,aj,aR,aS,aT,aU,aV,aW,aX,s,ak,al,aY int32
var F,am,an,aZ,ao,a0,ap,i,aq,ar,G,as,a1,H,I,at int32
var au,av,a2,aw,a3,ax,t,J,a4 int32
var a5,ay float64
_=aR
K=0
az=m.G0
b=az-144
m.G0=b
aA= *_i32(a,uint32(l5))
if K<aA{goto c
}
aB= *_i32(a,uint32(l0)+16)
j=int32(*_i16(a,uint32(l0)+12))
if j<0{goto i
}
g=j>>5
j:if uint32(g)<=uint32(l1){goto b
}
f=l1+1
L=32767
aC= *_i32(a,uint32(l0)+24)
if j&2!=0{goto k
}
u=aC
l:N=int32(*_u16(a,uint32(u+l1<<1)))
switch N-43{case 0:goto m
default:k=f
l=N
Q=L
v=K
case 2:goto n
}
o:if l&65535==8734{goto p
}
if 9<uint32((l-48)&65535){goto b
}
w=k<<1
n=k
R=l
S=0
q:o=S*10+R&65535-48
if Q<o{goto b
}
if l2==n{goto r
}
if uint32(g)<=uint32(n){goto b
}
aN= *_i32(a,uint32(l0)+24)
if j&2!=0{goto s
}
aa=aN
t:ab=int32(*_u16(a,uint32(aa+w)))
if uint32((ab-48)&65535)<10{w=w+2
n=n+1
R=ab
S=o
goto q
}
b:e=l2-l1
if 127<e{goto a
}
B=l0+8
ac=16
C=b+ac
ad=128
aO=m.G0
p=aO-ac
m.G0=p
if C==0{goto u
}
aP= *_i32(a,uint32(B)+8)
D=int32(*_i16(a,uint32(B)+4))
if D<0{goto v
}
q=D>>5
w:if l1<q{goto x
}
ae=q
y:af=0
if af<=l1{goto z
}
E=af
A:ag=q-E
if e<ag{goto B
}
ah=ag
C:ai=0
if ai<=e{goto D
}
r=ai
E:if r<=ad{goto F
}
G: *_i32(a,uint32(p)+12)=0
aR=Fn35781(m,C,ad,r,p+12)
a=m.M
u:m.G0=p+16
aS=Fn37997(m,b+16)
a=m.M
if aS<e{goto a
}
a5=Fn38019(m,b+16,b+12)
a=m.M
aT=m.ExcPending
if aT!=0{goto d
}
aU= *_i32(a,uint32(b)+12)
if aU!=b+16+e{goto a
}
Fn34488(m,l0,a5,l1,e,l5)
a=m.M
aV=m.ExcPending
if aV!=0{goto d
}
c:m.G0=b+144
return
a:aX=m.G0
s=aX-16
m.G0=s
if l4!=0{goto H
}
I:m.G0=s+16
*_i32(a,uint32(l5))=65799
goto c
p:if l3==0{goto a
}
if l2!=k{goto a
}
if v!=0{goto J
}
ay=math.Float64frombits(uint64(0x7ff0000000000000))
K:Fn34488(m,l0,ay,l1,l2-l1,l5)
a=m.M
aW=m.ExcPending
if aW!=0{goto d
}
goto c
e: *_i32(a,uint32(l5))=7
goto c
i:g=aB
goto j
f:aD=int32(*_u16(a,uint32(u+f<<1)))
k=l1+2
l=aD
Q=O
v=P
goto o
m:if l2==f{goto a
}
if uint32(g)<=uint32(f){goto b
}
O=L
P=0
goto f
n:if l2==f{goto a
}
if uint32(g)<=uint32(f){goto b
}
O=32768
P=1
goto f
k:u=l0+14
goto l
r:d= *_i32(a,uint32(l0)+80)
c= *_i32(a,uint32(l0)+72)
aE= *_i32(a,uint32(c)+4)
if aE<=d{goto L
}
A=d
X=c
M: *_i32(a,uint32(l0)+80)=A+1
aL= *_i32(a,uint32(X))
h=aL+A<<4
Y=0
*_i32(a,uint32(h)+12)=Y
if v!=0{goto N
}
Z=o
O: *_u16(a,uint32(h)+10)=uint16(Z)
aM=l2-l1
*_u16(a,uint32(h)+8)=uint16(aM)
*_i32(a,uint32(h)+4)=l1
*_i32(a,uint32(h))=12
goto c
L:if d<=0{goto e
}
x=Fn34278(m,d<<5)
a=m.M
aF=m.ExcPending
if aF!=0{goto d
}
if x==0{goto e
}
T= *_i32(a,uint32(c))
U= *_i32(a,uint32(c)+4)
if d<U{goto P
}
y=U
Q:z=d<<1
if y<z{goto R
}
V=z
S:W=V<<4
if W!=0{goto T
}
U:aG=int32(*_u8(a,uint32(c)+8))
if aG!=0{goto V
}
W:aI=1
*_u8(a,uint32(c)+8)=uint8(aI)
*_i32(a,uint32(c)+4)=z
*_i32(a,uint32(c))=x
aJ= *_i32(a,uint32(l0)+72)
aK= *_i32(a,uint32(l0)+80)
A=aK
X=aJ
goto M
d:return
P:y=d
goto Q
R:V=y
goto S
T:base.MemoryCopy(m,x,T,W)
goto U
V:Fn34280(m,T)
a=m.M
aH=m.ExcPending
if aH!=0{goto d
}
goto W
N:Z=Y-o
goto O
s:aa=l0+14
goto t
v:q=aP
goto w
x:ae=l1
goto y
z:E=ae
goto A
B:ah=e
goto C
D:r=ah
goto E
F:aQ= *_i32(a,uint32(B)+16)
if D&2!=0{goto X
}
aj=aQ
Y:Fn35272(m,E<<1+aj,C,r)
a=m.M
goto G
X:aj=l0+14
goto Y
J:ay=math.Float64frombits(uint64(0xfff0000000000000))
goto K
H: *_i32(a,uint32(l4)+4)=l1
if l1<16{i=l1
goto g
}
ak=15
al=l1-ak
aY= *_i32(a,uint32(l0)+16)
F=int32(*_i16(a,uint32(l0)+12))
if F<0{goto Z
}
am=F>>5
aa:if uint32(am)<=uint32(al){i=ak
goto g
}
an=14
aZ= *_i32(a,uint32(l0)+24)
if F&2!=0{goto ab
}
ao=aZ
ac:a0=int32(*_u16(a,uint32(al<<1+ao)))
if a0&64512==56320{goto ad
}
ap=15
ae:i=ap
g:aq=8
ar=l0+aq
G=l4+aq
Fn35542(m,ar,l1-i,i,G)
a=m.M
*_i32(a,uint32(s)+12)=G
as=0
*_u16(a,uint32(G+i<<1))=uint16(as)
a1= *_i32(a,uint32(l0)+16)
H=int32(*_i16(a,uint32(l0)+12))
if H<as{goto af
}
I=H>>5
ag:at=I-l1
if at<16{t=at
goto h
}
au=l1+14
if uint32(I)<=uint32(au){t=15
goto h
}
av=14
a2= *_i32(a,uint32(l0)+24)
if H&2!=0{goto ah
}
aw=a2
ai:a3=int32(*_u16(a,uint32(au<<1+aw)))
if a3&64512==55296{goto aj
}
ax=15
ak:t=ax
h:J=l4+40
Fn35542(m,ar,l1,t,J)
a=m.M
*_i32(a,uint32(s)+8)=J
a4=0
*_u16(a,uint32(J+t<<1))=uint16(a4)
goto I
Z:am=aY
goto aa
ab:ao=l0+an
goto ac
ad:ap=an
goto ae
af:I=a1
goto ag
ah:aw=l0+av
goto ai
aj:ax=av
goto ak
}
func Fn34508(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,aa,b,c,h,d,ab,f,ac,ad,ae,af,ag,i,ah,y int32
var ai,z,A,q,B,C,aj,r,D,E,ak,F,al,G,am,j int32
var an,g,H,I,ao,J,ap,s,K,L,t,aq,ar,N,O,P int32
var as,u,Q,v,at,k,au,av,aw,R,l,w,x,S,T,n int32
var U,V,o,e,ax,ay,az,W,aA,X,Y,aB,aC,aD,aE,aF int32
var Z int32
_=aB
p=0
aa=m.G0
b=aa-80
m.G0=b
c=b+16
h=b+12
d= *_i32(a,uint32(l0)+4)
ab=int32(*_u16(a,uint32(d)+4))
if l1<ab{o=p
goto b
}
if l1&-1024!=55296{goto g
}
g=1
h:H=g&65535
I=int32(*_u16(a,uint32(d)+10))
if uint32(H)<uint32(I){o=p
goto b
}
ao=int32(*_u16(a,uint32(d)+30))
if uint32(ao)<=uint32(H){o=p
goto b
}
J=g&65535
if I!=J{goto i
}
j:s=l1-44032
K=28
L=base.I32_div_s(s,K)
t=s-L*K
if t==0{goto k
}
N=l1-t
O=t
P=4519
l: *_u16(a,uint32(c))=uint16(N)
*_i32(a,uint32(h))=2
as=P+O
*_u16(a,uint32(c)+2)=uint16(as)
e=c
a:if e!=0{goto m
}
Z=0
n:m.G0=b+80
return Z
b:e=o
goto a
g:f= *_i32(a,uint32(d)+32)
ac= *_i32(a,uint32(f)+4)
if uint32(l1)<=65535{goto o
}
if uint32(l1)<=1114111{goto p
}
am= *_i32(a,uint32(f)+12)
j=am-1
c:an=int32(*_u16(a,uint32(ac+j<<1)))
g=an
goto h
o:ad= *_i32(a,uint32(f))
ae=int32(*_u16(a,uint32(ad+int32(uint32(l1)>>5)&134217726)))
j=ae+l1&63
goto c
p:af= *_i32(a,uint32(f)+16)
if af<=l1{goto q
}
i= *_i32(a,uint32(f))
ah=int32(*_u8(a,uint32(f)+22))
if ah!=0{goto r
}
y=2040
s:ai=int32(*_u16(a,uint32(i+l1>>14<<1+y)))
z=int32(*_i16(a,uint32(i+int32(uint32(l1)>>8)&62+ai<<1)))
A=z&65535
q=int32(uint32(l1)>>4)
B=q&31
if 0<=z{goto t
}
r=1
D=2
E=i+A&32767<<(uint(r)%32)+q&24<<(uint(r)%32)+int32(uint32(B)>>(uint(D)%32))&6
ak=int32(*_u16(a,uint32(E)))
F=q&7<<(uint(r)%32)
al=int32(*_u16(a,uint32(E+F)+2))
G=ak<<(uint(F+D)%32)&196608|al
u:j=G+l1&15
goto c
q:ag= *_i32(a,uint32(f)+12)
j=ag-2
goto c
r:y=128
goto s
t:C=1
aj=int32(*_u16(a,uint32(i+B<<(uint(C)%32)+A<<(uint(C)%32))))
G=aj
goto u
v:u=int32(*_u16(a,uint32(d)+26))
Q=int32(*_u16(a,uint32(d)+22))
v=g&65535
if uint32(v)<uint32(Q){goto d
}
if uint32(u&65535)<=uint32(v){goto d
}
at=int32(*_u16(a,uint32(d)+24))
k=l1+int32(uint32(g&65528)>>3)-at
if uint32(k)<=65535{goto w
}
*_i32(a,uint32(h))=2
au=int32(uint32(k)>>10)-10304
*_u16(a,uint32(c))=uint16(au)
av=k&1023|56320
*_u16(a,uint32(c)+2)=uint16(av)
e=c
goto a
i:ap=int32(*_u16(a,uint32(d)+12))
if J!=ap|1{goto v
}
goto j
k:aq=base.I32_rem_s(L,int32(21))
ar=base.I32_div_s(s,int32(588))
N=ar+4352
O=aq
P=4449
goto l
d:aw= *_i32(a,uint32(d)+36)
if uint32(u&65535)<=uint32(v){goto x
}
R=g
y:l=aw+R&65534
w=int32(*_u16(a,uint32(l)))
x=w&31
if w&64!=0{goto z
}
*_i32(a,uint32(h))=x
o=l+2
goto b
w: *_u16(a,uint32(c))=uint16(k)
*_i32(a,uint32(h))=1
e=c
goto a
x:R=g+Q-u
goto y
z:S=31
T=l+w<<24>>(uint(S)%32)<<1-2
n=int32(*_u16(a,uint32(T)))
if uint32(n)<=uint32(S){goto A
}
*_u16(a,uint32(c))=uint16(n)
U=x-2
if U<=0{goto e
}
V=U<<1
if V==0{goto e
}
base.MemoryCopy(m,b+18,l+6,V)
e: *_i32(a,uint32(h))=x-1
e=c
goto a
A: *_i32(a,uint32(h))=n
e=T-n<<1
goto a
m:if b+16==e{goto B
}
*_i32(a,uint32(b)+8)=e
aD= *_i32(a,uint32(b)+12)
Fn35513(m,l2,0,b+8,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto f
}
aF= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=aF
C:Z=1
goto n
B:ax= *_i32(a,uint32(b)+12)
ay=int32(*_u8(a,uint32(l2)+4))
if ay&1!=0{goto D
}
E:W=0
aA= *_i32(a,uint32(l2)+8)
X=int32(*_i16(a,uint32(l2)+4))
if X<W{goto F
}
Y=X>>5
G:aB=Fn35518(m,l2,W,Y,b+16,0,ax)
a=m.M
aC=m.ExcPending
if aC!=0{goto f
}
goto C
D:az=2
*_u16(a,uint32(l2)+4)=uint16(az)
goto E
F:Y=aA
goto G
f:return 0
}
func Fn35103(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,n,q,r,i,ac,G,ad,H,I,ae,J,K,w,o,b int32
var f,c,d,j,L,N,O,x,y,z,P,Q,A,B,C,R int32
var S,D,E,F,s,t,u,T,U,V,e,h,g,af,W,X int32
var Y,ag,ah,k,l,p,ai,Z,aa,ab int32
v=0
n= *_i32(a,uint32(l0)+4)
q=n+37
r= *_i32(a,uint32(l0)+20)
i= *_i32(a,uint32(l0)+12)
ac= *_i32(a,uint32(l0)+24)
G= *_i32(a,uint32(l0)+16)
ad= *_i32(a,uint32(l0)+8)
H=int32(*_i8(a,uint32(n)+36))
if H<=v{goto e
}
if uint32(r)<=uint32(G){goto e
}
I=0
*_u8(a,uint32(n)+36)=uint8(I)
ae= *_i32(a,uint32(n)+44)
*_i32(a,uint32(n)+44)=I
J=ae-1
K=1
i:w=K
o=J
b=ad
f=H
c=G
d=ac
j=v
f:if w==0{goto j
}
if 3<uint32(f){e=o
h=b
g=f
goto a
}
if uint32(i)<=uint32(b){s=o
t=b
u=f
goto c
}
N=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(f+q))=uint8(N)
O=1
x=b+O
y=N|o<<8
z=f+O
if z==4{goto k
}
if uint32(i)<=uint32(x){goto l
}
P=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(z+q))=uint8(P)
Q=2
A=b+Q
B=P|y<<8
C=f+Q
if C==4{goto m
}
if uint32(i)<=uint32(A){goto n
}
R=int32(*_u8(a,uint32(b)+2))
*_u8(a,uint32(C+q))=uint8(R)
S=3
D=b+S
E=R|B<<8
F=f+S
if F==4{goto o
}
if uint32(D)<uint32(i){goto p
}
s=E
t=D
u=F
c:T= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(T)+44)=s+1
*_u8(a,uint32(T)+36)=uint8(u)
k=t
l=c
p=d
b:if uint32(i)<=uint32(k){goto d
}
if uint32(l)<uint32(r){goto d
}
ai= *_i32(a,uint32(l1))
if 0<ai{goto d
}
*_i32(a,uint32(l1))=15
d: *_i32(a,uint32(l0)+24)=p
*_i32(a,uint32(l0)+8)=k
*_i32(a,uint32(l0)+16)=l
return
e:J=v
K=0
goto i
g:w=0
o=e
b=h
f=g
c=Z
d=aa
j=ab
goto f
j:if uint32(i)<=uint32(b){k=b
l=c
p=d
goto b
}
L=0
if uint32(r)<=uint32(c){k=b
l=c
p=d
goto b
}
w=1
o=L
f=L
goto f
a:if 1114111<uint32(e){goto h
}
if e&2095104==55296{goto h
}
if uint32(e)<=65535{goto q
}
*_i32(a,uint32(d))=j
af=int32(uint32(e)>>10)-10304
*_u16(a,uint32(c))=uint16(af)
W=e&1023| -9216
X=c+2
if uint32(X)<uint32(r){goto r
}
*_i32(a,uint32(l1))=15
Y= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(Y)+116)=uint16(W)
ag=1
*_u8(a,uint32(Y)+65)=uint8(ag)
k=h
l=X
p=d+4
goto b
p:U=int32(*_u8(a,uint32(b)+3))
*_u8(a,uint32(F+q))=uint8(U)
V=4
e=U|E<<8
h=b+V
g=V
goto a
k:e=y
h=x
g=4
goto a
l:s=y
t=x
u=z
goto c
m:e=B
h=A
g=4
goto a
n:s=B
t=A
u=C
goto c
o:e=E
h=D
g=4
goto a
h: *_i32(a,uint32(l1))=12
ah= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(ah)+36)=uint8(g)
k=h
l=c
p=d
goto b
q: *_i32(a,uint32(d))=j
*_u16(a,uint32(c))=uint16(e)
Z=c+2
aa=d+4
ab=g+j
goto g
r: *_i32(a,uint32(d)+4)=j
*_u16(a,uint32(c)+2)=uint16(W)
Z=c+4
aa=d+8
ab=g+j
goto g
}
func Fn35709(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var D,E,F,b,G,H,o,g,p,w,I,J,c,h,q,x int32
var K,L,N,O,P,r,Q,i,j,R,S,T,U,V,W,X int32
var e,y,s,z,Y,A,Z,aa,f,t,B,ab,ac,d,k,u int32
var C,ad,ae,af,ag,ah,v,ai,l,n,aj,ak int32
D=m.G0
E=m.G4
if D-E<65536{goto f
}
F=m.G0
b=F-32
m.G0=b
G=2
*_u16(a,uint32(l0)+4)=uint16(G)
*_i32(a,uint32(l0))=26254004
H= *_i32(a,uint32(l2))
if 0<H{goto a
}
o= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+12)
if g&-268435456==1610612736{goto g
}
if 268435455<uint32(g){goto h
}
if g!=0{goto i
}
r=26272368
j:Q= *_i32(a,uint32(r))
i=Q
j=r+4
b: *_i32(a,uint32(b)+28)=j
Fn35513(m,l0,1,b+28,i)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
S= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b))=S
a:m.G0=b+32
return
f:base.Wasm_trap_unreachable()
for{}
h:T= *_i32(a,uint32(l1))
U= *_i32(a,uint32(T)+40)
m.T0[U].(func(*base.Module,int32,int32,int32))(m,b+12,l1,l2)
a=m.M
V=m.ExcPending
if V!=0{goto d
}
W= *_i32(a,uint32(l2))
if 0<W{goto a
}
X= *_i32(a,uint32(b)+20)
if X<=0{goto e
}
e= *_i32(a,uint32(l1)+4)
y= *_i32(a,uint32(b)+12)
if y!=0{goto k
}
Z= *_i32(a,uint32(b)+16)
aa= *_i32(a,uint32(Z))
f=aa
l:if f&-268435456==1610612736{goto m
}
if 268435455<uint32(f){goto e
}
if f!=0{goto n
}
v=26272368
o:ai= *_i32(a,uint32(v))
l=ai
n=v+4
c: *_i32(a,uint32(b)+8)=n
Fn35513(m,l0,1,b+8,l)
a=m.M
aj=m.ExcPending
if aj!=0{goto d
}
ak= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=ak
goto a
g:p=g&268435455
w= *_i32(a,uint32(o)+28)
if p<w{goto p
}
J= *_i32(a,uint32(o)+8)
c=J+(p-w)<<1
q:h=int32(*_u16(a,uint32(c)))
if h&64512!=56320{goto r
}
if uint32(h)<=57326{goto s
}
if uint32(h)<=57342{goto t
}
N=int32(*_u16(a,uint32(c)+4))
O=int32(*_u16(a,uint32(c)+2))
i=N|O<<16
j=c+6
goto b
p:I= *_i32(a,uint32(o)+24)
c=I+p<<1
goto q
r:q=0
u:x=q+2
K=int32(*_u16(a,uint32(c+q)))
if K!=0{q=x
goto u
}
i=(x-2)>>1
j=c
goto b
s:i=h&1023
j=c+2
goto b
t:L=int32(*_u16(a,uint32(c)+2))
i=L|h<<16+537985024
j=c+4
goto b
i:P= *_i32(a,uint32(o)+4)
r=P+g<<2
goto j
d:return
e: *_i32(a,uint32(l2))=17
goto a
k:s=int32(*_u16(a,uint32(y)))
z= *_i32(a,uint32(e)+32)
if z<=s{goto v
}
A=s
w:f=A|1610612736
goto l
v:Y= *_i32(a,uint32(e)+28)
A=Y+(s-z)
goto w
m:t=f&268435455
B= *_i32(a,uint32(e)+28)
if t<B{goto x
}
ac= *_i32(a,uint32(e)+8)
d=ac+(t-B)<<1
y:k=int32(*_u16(a,uint32(d)))
if k&64512!=56320{goto z
}
if uint32(k)<=57326{goto A
}
if uint32(k)<=57342{goto B
}
af=int32(*_u16(a,uint32(d)+4))
ag=int32(*_u16(a,uint32(d)+2))
l=af|ag<<16
n=d+6
goto c
x:ab= *_i32(a,uint32(e)+24)
d=ab+t<<1
goto y
z:u=0
C:C=u+2
ad=int32(*_u16(a,uint32(d+u)))
if ad!=0{u=C
goto C
}
l=(C-2)>>1
n=d
goto c
A:l=k&1023
n=d+2
goto c
B:ae=int32(*_u16(a,uint32(d)+2))
l=ae|k<<16+537985024
n=d+4
goto c
n:ah= *_i32(a,uint32(e)+4)
v=ah+f<<2
goto o
}
func Fn35925(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,h,x,y,z,A,i,B,j,C,k,l,n,D,o int32
var p,E,F,c,G,q,H,I,J,K,r,s,L,N,O,P int32
var Q,R,S,g,T,U,V,W,X,Y,Z,aa,t,ab,ac,ad int32
var u,ae,af,ag,v,ah,f,w,ai,e,aj,ak,al,am int32
d=m.G0
b=d+ -64
m.G0=b
if l0!=0{goto e
}
Fn37790(m,9260851,9132822,193,8496318)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Fn37790(m,9580171,9132822,262,8496318)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn37790(m,9260433,9132822,195,8496318)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:Fn37790(m,9560263,9132822,194,8496318)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:h= *_i32(a,uint32(l0))
x=int32(*_u16(a,uint32(h)+48))
if x!=2{goto h
}
if l1==0{goto g
}
y=int32(*(*uint8)(unsafe.Add(a,_consts[187])))
if y&1!=0{goto i
}
i=h
j:B= *_i32(a,uint32(i)+56)
if B<=2{goto k
}
C= *_i32(a,uint32(l1)+4)
if C!=120{goto l
}
if l2!=0{goto m
}
n:if l3!=0{goto o
}
p:l=l0+8
n= *_i32(a,uint32(l0)+8)
if n!=0{goto q
}
r:o=l0+12
p= *_i32(a,uint32(l0)+12)
if p!=0{goto s
}
t:F= *_i32(a,uint32(l1)+8)
c=Fn36073(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if c==0{goto u
}
*_i32(a,uint32(b)+40)=l
*_i32(a,uint32(b)+36)=o
*_i32(a,uint32(b)+32)=d+ -12
H=Fn36063(m,c,9332334,d+-32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto v
}
r=0
*_i32(a,uint32(b)+56)=r
*_i32(a,uint32(b)+48)=r
s=Fn36057(m,c,d+-4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if s==163{goto w
}
g=s
x:if g==138{goto y
}
t=g
z:if t!=139{goto c
}
*_i32(a,uint32(b))=d+ -8
ab=Fn36063(m,c,9242667,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!= -1{goto c
}
*_i32(a,uint32(l0)+4)= -4
Fn36070(m,c,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
u= *_i32(a,uint32(b)+48)
if u!=0{goto A
}
B:af= *_i32(a,uint32(l0)+4)
e=af
b:m.G0=b- -64
return e
i:Fn36001(m,1,9727303,0)
a=m.M
z=m.ExcPending
if z==0{A= *_i32(a,uint32(l0))
i=A
goto j
}
a:return 0
k:j= -12
*_i32(a,uint32(l0)+4)=j
e=j
goto b
l:k= -9
*_i32(a,uint32(l0)+4)=k
e=k
goto b
m: *_i32(a,uint32(l2))=0
goto n
o: *_i32(a,uint32(l3))=0
goto p
q:Fn36083(m,n,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l))=0
goto r
s:Fn36083(m,p,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(o))=0
goto t
u:q= -10
*_i32(a,uint32(l0)+4)=q
e=q
goto b
v: *_i32(a,uint32(l0)+4)= -4
Fn36070(m,c,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0)+4)
e=K
goto b
w:N=Fn36063(m,c,8433110,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N== -1{goto C
}
R=Fn36057(m,c,d+-4)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
g=R
goto x
C: *_i32(a,uint32(l0)+4)= -4
Fn36070(m,c,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+4)
e=Q
goto b
c:Fn36070(m,c,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
v= *_i32(a,uint32(b)+48)
if l2!=0{goto D
}
Fn36083(m,v,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
E:f= *_i32(a,uint32(b)+56)
if l3!=0{goto F
}
if f!=0{goto G
}
d:ai= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l0)+4)=ai
e=0
goto b
y: *_i32(a,uint32(b)+16)=d+ -16
T=Fn36063(m,c,9154951,d+-48)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T== -1{goto H
}
X= *_i32(a,uint32(b)+48)
Y=int32(*_u8(a,uint32(X)))
if Y==0{goto f
}
Z=Fn36057(m,c,d+-4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
t=Z
goto z
H: *_i32(a,uint32(l0)+4)= -4
Fn36070(m,c,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+4)
e=W
goto b
A:Fn36083(m,u,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto B
D: *_i32(a,uint32(l2))=v
goto E
F: *_i32(a,uint32(l3))=f
goto d
G:w= *_i32(a,uint32(f)+4)
if w!=0{goto I
}
J:Fn38023(m,f)
a=m.M
goto d
I:Fn38023(m,w)
a=m.M
goto J
}
func Fn36565(m*base.Module,l0 int32)int32{a:=m.M
var f,S,b,u,T,v,U,V,w,l,x,h,W,d,y,X int32
var Y,Z,aa,ab,n,ac,ad,z,g,o,A,ae,B,C,af,D int32
var E,ag,ah,p,F,ai,G,aj,H,q,r,i,ak,j,al,I int32
var J,am,an,ao,e,k,K,ap,L,N,aq,O,P,ar,as,s int32
var Q,at,R,c int32
var t,au int64
_=an
f=0
S=m.G0
b=S-80
m.G0=b
if l0==f{goto e
}
u=Fn36487(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
switch u{case 0,15,21,22,23,24,25,32,42:goto f
default:c=u
}
b:m.G0=b+80
return c
e:c=38
goto b
f:v=int32(*_u16(a,uint32(l0)+1))
if v&1024!=0{goto g
}
if v&2!=0{goto h
}
au= *(*int64)(unsafe.Add(a,_consts[188]))
*_i64(a,uint32(b))=au
if l0==0{goto i
}
aj= *_i32(a,uint32(l0)+36)
H=aj
j:if H==0{goto k
}
q=0
r=f
i=f
l:if l0==0{goto m
}
ak= *_i32(a,uint32(l0)+40)
j=ak+q*16800
n:al=int32(*_u8(a,uint32(j)+92))
if al!=255{e=r
k=i
goto d
}
I=1
J=Fn36455(m,j,b,I,I)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
switch J{case 0,15,21,22,23,24,25,32,42:goto o
default:}
an=Fn36461(m,j,J,9429482)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e=1
k=i
d:K=q+1
if l0==0{goto p
}
ap= *_i32(a,uint32(l0)+36)
L=ap
q:if uint32(K)<uint32(L){q=K
r=e
i=k
goto l
}
if k!=0{goto r
}
if e&1!=0{goto c
}
c=0
goto b
a:return 0
g:c=28
goto b
c:c=19
goto b
h:t=0
*_i64(a,uint32(b)+56)=t
*_i64(a,uint32(b)+72)=t
*_i64(a,uint32(b)+64)=t
U=11
*_u8(a,uint32(b)+57)=uint8(U)
*_i32(a,uint32(b)+52)=24
*_i32(a,uint32(b)+48)=b+56
if l0==0{goto s
}
V= *_i32(a,uint32(l0)+36)
w=V
t:if w==0{goto u
}
l=0
x=f
h=f
v:if l0==0{goto w
}
W= *_i32(a,uint32(l0)+40)
d=W+l*16800
x:y=b+56
X= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=X+1
Y=128
*_u8(a,uint32(y))=uint8(Y)
Z=int32(*_u16(a,uint32(d)+28))
aa=Fn2321(m,Z)
a=m.M
*_i32(a,uint32(y)+12)=aa
ab=int32(*_u8(a,uint32(d)+92))
if ab==255{goto y
}
z=h
z:g=x
o=z
A:A=l+1
if l0==0{goto B
}
ae= *_i32(a,uint32(l0)+36)
B=ae
C:if uint32(A)<uint32(B){l=A
x=g
h=o
goto v
}
if o!=0{goto D
}
if g&1!=0{goto c
}
c=0
goto b
s:w=0
goto t
u:c=0
goto b
w:d=0
goto x
y:n=1
ac=Fn36455(m,d,b+48,n,n)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
switch ac{case 0,15,21,22,23,24,25,32,42:default:g=n
o=h
goto A
}
z=h+1
goto z
B:B=0
goto C
D:C=Fn36503(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C!=0{goto E
}
G=g
F:if G&1!=0{goto c
}
c=0
goto b
E:D=C
E=g
G:ag=Fn36535(m,D,b,32,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
switch ag{case 0,15,21,22,23,24,25,32,42:p=E
goto H
default:}
p=1
H:F=Fn36503(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if F!=0{D=F
E=p
goto G
}
G=p
goto F
i:H=0
goto j
k:c=0
goto b
m:j=0
goto n
o:e=r
k=i+1
goto d
p:L=0
goto q
r:N=Fn36503(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if N!=0{goto I
}
R=e
J:if R&1!=0{goto c
}
c=0
goto b
I:O=N
P=e
K:ar=Fn36534(m,O,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
switch ar{case 0,15,21,22,23,24,25,32,42:s=P
goto L
default:}
s=1
L:Q=Fn36503(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if Q!=0{O=Q
P=s
goto K
}
R=s
goto J
}
func Fn36696(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,F,b,c,p,q,r,j,G,s,e,H,I,J,K,L int32
var N,O,P,Q,k,R,S,t,T,U,u,V,W,f,X,Y int32
var Z,aa,ab,l,ac,ad,v,ae,g,h,af,ag,ah,ai,aj,ak int32
var al,am,an,w,ao,ap,aq,x,y,z,n,ar,A,as,at,au int32
var av,B,aw,ax,ay,az,o,aA,aB,C,aC,aD,D,aE,d int32
var E int64
_,_,_,_,_=X,ai,aq,av,aE
i=0
F=m.G0
b=F-8512
m.G0=b
if l0==i{goto g
}
c=l0+884
if c!=0{goto h
}
d: *_i32(a,uint32(l0)+896)=0
*_i32(a,uint32(b)+32)=438
e=Fn14064(m,l1,67108864,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if e<0{goto i
}
if l2==0{goto j
}
V=Fn36694(m,l0,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f=V
e:if f==0{goto k
}
Y=Fn36688(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<0{goto c
}
*_i32(a,uint32(b)+312)=f
E=4294967300
*_i64(a,uint32(b)+304)=E
*_i32(a,uint32(b)+324)=131072
*_i64(a,uint32(b)+316)=E
aa= *_i32(a,uint32(l0)+768)
ab= *_i32(a,uint32(aa))
l=Fn36661(m,l0,ab,b+48,b+8508,b+304,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if l==0{goto l
}
ad= *_i32(a,uint32(l)+28)
v=ad
m:Fn36628(m,l)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if v!=1{goto c
}
g= *_i32(a,uint32(b)+48)
if g== -1{goto c
}
n:h=Fn14034(m,e,b+304,8192)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if h<=0{goto o
}
ag=Fn36691(m,l0,g,b+304,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==h{goto n
}
ai=Fn14042(m,e)
a=m.M
d=0
b:m.G0=b+8512
return d
g:d=i
goto b
h:p= *_i32(a,uint32(c))
if p!=26626304{goto p
}
r=256
j=Fn38022(m,r)
a=m.M
*_i32(a,uint32(c))=j
if j==0{goto q
}
G=0
*_u8(a,uint32(j))=uint8(G)
s=r
r: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c)+8)=s
goto d
p:q=0
*_i32(a,uint32(c)+4)=q
*_u8(a,uint32(p))=uint8(q)
goto d
q: *_i32(a,uint32(c))=26626304
s=0
goto r
a:return 0
i:I= *(*int32)(unsafe.Add(a,_consts[70]))
J=Fn36871(m,I,b+48,256)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+4)=J
*_i32(a,uint32(b))=l1
Fn36713(m,l0,8632941,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=i
goto b
j:N=Fn36688(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N<0{f=0
goto e
}
*_i32(a,uint32(b)+312)=393216
*_i64(a,uint32(b)+304)=4294967300
P= *_i32(a,uint32(l0)+768)
Q= *_i32(a,uint32(P)+8)
k=Fn36661(m,l0,Q,b+48,b+8508,b+304,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if k==0{goto s
}
S= *_i32(a,uint32(k)+28)
t=S
t:Fn36628(m,k)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+48)
if t==1{goto u
}
u=0
v:f=u
goto e
s:t=7
goto t
u:u=U
goto v
k:X=Fn14042(m,e)
a=m.M
d=0
goto b
c:aE=Fn14042(m,e)
a=m.M
d=0
goto b
l:v=7
goto m
o:if h<0{goto w
}
av=Fn14042(m,e)
a=m.M
B=0
aw=Fn36688(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw<0{d=B
goto b
}
*_i32(a,uint32(b)+56)=g
*_i64(a,uint32(b)+48)=4294967300
ay= *_i32(a,uint32(l0)+768)
az= *_i32(a,uint32(ay)+4)
o=Fn36661(m,l0,az,b+8508,b+8504,b+48,1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if o==0{goto x
}
aB= *_i32(a,uint32(o)+28)
C=aB
y:Fn36628(m,o)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if C!=1{d=B
goto b
}
aD= *_i32(a,uint32(b)+uint32(_consts[189]))
if aD!=0{goto z
}
D=f
A:d=D
goto b
w:aj= *(*int32)(unsafe.Add(a,_consts[70]))
ak=Fn36688(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if 0<=ak{goto B
}
C:aq=Fn14042(m,e)
a=m.M
if c!=0{goto D
}
f: *_i32(a,uint32(l0)+896)=0
as=Fn36871(m,aj,b+48,256)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+20)=as
*_i32(a,uint32(b)+16)=l1
Fn36713(m,l0,8632970,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=0
goto b
B: *_i32(a,uint32(b)+56)=g
*_i64(a,uint32(b)+48)=4294967300
am= *_i32(a,uint32(l0)+768)
an= *_i32(a,uint32(am)+4)
w=Fn36661(m,l0,an,b+8508,b+8504,b+48,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if w!=0{}
Fn36628(m,w)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto C
D:x= *_i32(a,uint32(c))
if x!=26626304{goto E
}
z=256
n=Fn38022(m,z)
a=m.M
*_i32(a,uint32(c))=n
if n==0{goto F
}
ar=0
*_u8(a,uint32(n))=uint8(ar)
A=z
G: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c)+8)=A
goto f
E:y=0
*_i32(a,uint32(c)+4)=y
*_u8(a,uint32(x))=uint8(y)
goto f
F: *_i32(a,uint32(c))=26626304
A=0
goto G
x:C=7
goto y
z:D=0
goto A
}
func Fn36967(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,H,o,I,x,J,p,K,y,L,q,N,r,O,P int32
var z,s,b,c,d,t,W,A,X,u,e,Q,Y,v,Z,f int32
var aa,g,B,ab,R,ac,S,ad,T,h,ae,C,af,D,ag,U int32
var i,E,ah,ai,aj,j,ak,al,am,k,an,ao,ap,l,aq,V int32
var ar,as,n,at,au,av,w,aw,ax,ay,az int32
F= *_i32(a,uint32(l1+32))
G=28
H= *_i32(a,uint32(l1+G))
o=24
I= *_i32(a,uint32(l1+o))
x=20
J= *_i32(a,uint32(l1+x))
p=16
K= *_i32(a,uint32(l1+p))
y=12
L= *_i32(a,uint32(l1+y))
q=8
N= *_i32(a,uint32(l1+q))
r=4
O= *_i32(a,uint32(l1+r))
P= *_i32(a,uint32(l1))
z= *_i32(a,uint32(l1+36))
s=19
b=25
c=26
d=((F+(H+(I+(J+(K+(L+(N+(O+(P+int32(uint32(z*s+16777216)>>(uint(b)%32)))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32)+z)>>(uint(b)%32)*s+P
*_u8(a,uint32(l0))=uint8(d)
t=2
W=int32(uint32(d)>>(uint(p)%32))
*_u8(a,uint32(l0+t))=uint8(W)
A=1
X=int32(uint32(d)>>(uint(q)%32))
*_u8(a,uint32(l0+A))=uint8(X)
u=5
e=O+d>>(uint(c)%32)
Q=14
Y=int32(uint32(e)>>(uint(Q)%32))
*_u8(a,uint32(l0+u))=uint8(Y)
v=6
Z=int32(uint32(e)>>(uint(v)%32))
*_u8(a,uint32(l0+r))=uint8(Z)
f=3
aa=int32(uint32(d)>>(uint(o)%32))&f|e<<(uint(t)%32)
*_u8(a,uint32(l0+f))=uint8(aa)
g=N+e>>(uint(b)%32)
B=13
ab=int32(uint32(g)>>(uint(B)%32))
*_u8(a,uint32(l0+q))=uint8(ab)
R=7
ac=int32(uint32(g)>>(uint(u)%32))
*_u8(a,uint32(l0+R))=uint8(ac)
S=22
ad=g<<(uint(f)%32)|int32(uint32(e&29360128)>>(uint(S)%32))
*_u8(a,uint32(l0+v))=uint8(ad)
T=11
h=L+g>>(uint(c)%32)
ae=int32(uint32(h)>>(uint(T)%32))
*_u8(a,uint32(l0+T))=uint8(ae)
C=10
af=int32(uint32(h)>>(uint(f)%32))
*_u8(a,uint32(l0+C))=uint8(af)
D=21
ag=h<<(uint(u)%32)|int32(uint32(g&65011712)>>(uint(D)%32))
*_u8(a,uint32(l0+9))=uint8(ag)
U=15
i=K+h>>(uint(b)%32)
E=18
ah=int32(uint32(i)>>(uint(E)%32))
*_u8(a,uint32(l0+U))=uint8(ah)
ai=int32(uint32(i)>>(uint(C)%32))
*_u8(a,uint32(l0+Q))=uint8(ai)
aj=int32(uint32(i)>>(uint(t)%32))
*_u8(a,uint32(l0+B))=uint8(aj)
j=J+i>>(uint(c)%32)
*_u8(a,uint32(l0+p))=uint8(j)
ak=i<<(uint(v)%32)|int32(uint32(h&33030144)>>(uint(s)%32))
*_u8(a,uint32(l0+y))=uint8(ak)
al=int32(uint32(j)>>(uint(p)%32))
*_u8(a,uint32(l0+E))=uint8(al)
am=int32(uint32(j)>>(uint(q)%32))
*_u8(a,uint32(l0+17))=uint8(am)
k=I+j>>(uint(b)%32)
an=int32(uint32(k)>>(uint(U)%32))
*_u8(a,uint32(l0+D))=uint8(an)
ao=int32(uint32(k)>>(uint(R)%32))
*_u8(a,uint32(l0+x))=uint8(ao)
ap=int32(uint32(j)>>(uint(o)%32))&A|k<<(uint(A)%32)
*_u8(a,uint32(l0+s))=uint8(ap)
l=H+k>>(uint(c)%32)
aq=int32(uint32(l)>>(uint(B)%32))
*_u8(a,uint32(l0+o))=uint8(aq)
V=23
ar=int32(uint32(l)>>(uint(u)%32))
*_u8(a,uint32(l0+V))=uint8(ar)
as=l<<(uint(f)%32)|int32(uint32(k&58720256)>>(uint(V)%32))
*_u8(a,uint32(l0+S))=uint8(as)
n=F+l>>(uint(b)%32)
at=int32(uint32(n)>>(uint(y)%32))
*_u8(a,uint32(l0+27))=uint8(at)
au=int32(uint32(n)>>(uint(r)%32))
*_u8(a,uint32(l0+c))=uint8(au)
av=n<<(uint(r)%32)|int32(uint32(l&31457280)>>(uint(D)%32))
*_u8(a,uint32(l0+b))=uint8(av)
w=z+n>>(uint(c)%32)
aw=int32(uint32(w)>>(uint(C)%32))
*_u8(a,uint32(l0+30))=uint8(aw)
ax=int32(uint32(w)>>(uint(t)%32))
*_u8(a,uint32(l0+29))=uint8(ax)
ay=int32(uint32(w&33292288)>>(uint(E)%32))
*_u8(a,uint32(l0+31))=uint8(ay)
az=w<<(uint(v)%32)|int32(uint32(n&66060288)>>(uint(x)%32))
*_u8(a,uint32(l0+G))=uint8(az)
return
}
func Fn37571(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,V,s,t,W,f,d,X,g,Y,Z,aa,ab,ac,u,ad int32
var ae,v,w,x,e,b,h,af,y,i,z,A,ag,B,j,C int32
var ah,k,ai,aj,ak,al,am,D,an,E,l,ao,F,G,n,H int32
var ap,c,o,aq int32
var I,ar,as,J,at,K,L,au,N,O,av,aw,ax,p,ay,az int64
var P,aA,Q,R,aB,S,T,U,q int64
r= *_i32(a,uint32(l0)+36)
V= *_i32(a,uint32(l0)+32)
if uint32(r)<uint32(V){goto b
}
c: *_i64(a,uint32(l0)+32)=0
return 0
b:s=l0+252
t=l0+24
W= *_i32(a,uint32(l0)+16)
f=r
d=W
d:if uint32(d)<=16777215{goto e
}
e=f
b=d
f:h=e<<2
af= *_i32(a,uint32(l0+40+h))
switch af{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
default:c=b
}
a:o=e+1
*_i32(a,uint32(l0)+36)=o
aq= *_i32(a,uint32(l0)+32)
if uint32(o)<uint32(aq){f=o
d=c
goto d
}
goto c
e:I= *_i64(a,uint32(l0))
if I&-16777216==4278190080{goto l
}
X= *_i32(a,uint32(l2))
g=X
m:if l3==g{goto n
}
Y=int32(*_u8(a,uint32(l0)+20))
Z=int32(*_u8(a,uint32(l0)+4))
aa=Y+Z
*_u8(a,uint32(l1+g))=uint8(aa)
ab=255
*_u8(a,uint32(l0)+20)=uint8(ab)
ac= *_i32(a,uint32(l2))
u=ac+1
*_i32(a,uint32(l2))=u
as= *_i64(a,uint32(l0)+24)
J=1
*_i64(a,uint32(l0)+24)=as+J
at= *_i64(a,uint32(l0)+8)
K=at-J
*_i64(a,uint32(l0)+8)=K
if K!=0{g=u
goto m
}
L= *_i64(a,uint32(l0))
au=int64(uint64(L)>>24)
*_u8(a,uint32(l0)+20)=uint8(au)
ad= *_i32(a,uint32(l0)+36)
ae= *_i32(a,uint32(l0)+16)
v=ad
w=ae
N=L
O=1
o: *_i64(a,uint32(l0)+8)=O
x=w<<8
*_i32(a,uint32(l0)+16)=x
*_i64(a,uint32(l0))=N<<8&4294967040
e=v
b=x
goto f
l:ar= *_i64(a,uint32(l0)+8)
v=f
w=d
N=I
O=ar+1
goto o
n:return 1
g:G= *_i32(a,uint32(h+s))
n=int32(*_u16(a,uint32(G)))
H=n*int32(uint32(b)>>11)
*_i32(a,uint32(l0)+16)=H
ap=n+int32(uint32(2048-n)>>5)
*_u16(a,uint32(G))=uint16(ap)
c=H
goto a
k: *_i32(a,uint32(l0)+16)= -1
ax= *_i64(a,uint32(l0))
C=e
p=ax
p:if p&-16777216==4278190080{goto q
}
ah= *_i32(a,uint32(l2))
k=ah
r:if l3==k{goto s
}
ai=int32(*_u8(a,uint32(l0)+20))
aj=int32(*_u8(a,uint32(l0)+4))
ak=ai+aj
*_u8(a,uint32(l1+k))=uint8(ak)
al=255
*_u8(a,uint32(l0)+20)=uint8(al)
am= *_i32(a,uint32(l2))
D=am+1
*_i32(a,uint32(l2))=D
az= *_i64(a,uint32(l0)+24)
P=1
*_i64(a,uint32(l0)+24)=az+P
aA= *_i64(a,uint32(l0)+8)
Q=aA-P
*_i64(a,uint32(l0)+8)=Q
if Q!=0{k=D
goto r
}
R= *_i64(a,uint32(l0))
aB=int64(uint64(R)>>24)
*_u8(a,uint32(l0)+20)=uint8(aB)
an= *_i32(a,uint32(l0)+36)
E=an
S=R
T=1
t: *_i64(a,uint32(l0)+8)=T
l=E+1
*_i32(a,uint32(l0)+36)=l
U=S<<8&4294967040
*_i64(a,uint32(l0))=U
ao= *_i32(a,uint32(l0)+32)
if uint32(l)<uint32(ao){C=l
p=U
goto p
}
F=0
*_u8(a,uint32(l0)+20)=uint8(F)
*_i32(a,uint32(l0)+16)= -1
*_i64(a,uint32(l0)+8)=1
q=0
*_i64(a,uint32(l0))=q
*_i64(a,uint32(t))=q
*_i64(a,uint32(t)+8)=q
return F
j:j=int32(uint32(b)>>1)
*_i32(a,uint32(l0)+16)=j
aw= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=aw+base.I64_extend_i32_u(j)
c=j
goto a
i:B=int32(uint32(b)>>1)
*_i32(a,uint32(l0)+16)=B
c=B
goto a
h:y= *_i32(a,uint32(h+s))
i=int32(*_u16(a,uint32(y)))
z=i*int32(uint32(b)>>11)
A=b-z
*_i32(a,uint32(l0)+16)=A
ag=i-int32(uint32(i)>>5)
*_u16(a,uint32(y))=uint16(ag)
av= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=av+base.I64_extend_i32_u(z)
c=A
goto a
q:ay= *_i64(a,uint32(l0)+8)
E=C
S=p
T=ay+1
goto t
s:return 1
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
