//go:build !arm64 && !amd64

package p176
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p175"
"unsafe"
)
func Fn946(m*base.Module,l0 int32){a:=m.M
var p,ar,b,G,H,j,I,k,as,at,au,av,aw,ax,ay,J int32
var K,c,d,L,N,O,q,az,P,Q,aA,e,aB,aC,aD,aE int32
var aF,aG,R,aH,aI,S,r,h,s,aJ,T,t,U,l,n,V int32
var aK,aL,W,u,X,v,w,Y,aM,aN,Z,aO,x,aa,aP,aQ int32
var g,y,o,ab,ac,aR,aS,aT,ad,ae,af,ag,z,ah,A,B int32
var ai,i,aj,aU,aV,aW,aX,aY,ak,al,C,am,an,aZ,D,a0 int32
var a1,a2 int32
var E,ao,f,ap,a3,aq,a4,a5,F,a6,a7,a8,a9,ba,bb int64
_,_=ax,a4
p=0
ar=m.G0
b=ar-208
m.G0=b
G=p
H=p
j=p
E=0
I= -1
k:if I!=1{goto l
}
c=G
d=j
f=E
L=H
m:if L!=0{goto n
}
N= *_i32(a,uint32(c)+16)
if N!=0{goto o
}
p:aP=1
*_u16(a,uint32(l0)+64)=uint16(aP)
aQ= *(*int32)(unsafe.Add(a,_consts[0]))
if aQ==0{goto q
}
r: *(*int32)(unsafe.Add(a,_consts[1]))=d
s:m.G0=b+208
return
t:base.Wasm_trap_unreachable()
for{}
u:goto t
a:aY=int32(m.ExcTag)
ba=int64(m.ExcVals[0])
m.ExcPending=0
if aY==0{goto v
}
m.ExcPending=1
w:return
n:aU=1
*_u16(a,uint32(l0)+64)=uint16(aU)
*(*int32)(unsafe.Add(a,_consts[1]))=d
*_i32(a,uint32(b)+188)=d
*_i64(a,uint32(b)+192)=f
*_i32(a,uint32(b)+204)=c
aV= *(*int32)(unsafe.Add(a,_consts[0]))
if aV==0{goto x
}
y: *(*int32)(unsafe.Add(a,_consts[1]))=d
*_i32(a,uint32(b)+188)=d
*_i64(a,uint32(b)+192)=f
*_i32(a,uint32(b)+204)=c
Fn13860(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto u
l: *_i32(a,uint32(b)+188)=j
*_i64(a,uint32(b)+192)=E
k= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+204)=k
ao=Fn934(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[0]))
if at==0{goto z
}
A:ax=28089328
ay= *(*int32)(unsafe.Add(a,_consts[1]))
*(*int32)(unsafe.Add(a,_consts[1]))=b+16
J=b+16
K=b+12
if K==0{goto B
}
*_i32(a,uint32(J)+4)=1
*_i32(a,uint32(J))=K
c=k
d=ay
f=ao
L=0
goto m
z: *_i32(a,uint32(b)+188)=j
*_i64(a,uint32(b)+192)=ao
*_i32(a,uint32(b)+204)=k
au= *_i32(a,uint32(k))
av=Fn877(m,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{goto s
}
goto A
B:base.Wasm_trap_unreachable()
for{}
o:O=N
q=0
C:az= *_i32(a,uint32(c)+4)
P= *_i32(a,uint32(az+q<<2))
if P!=0{goto D
}
x=O
E:aa=q+1
if uint32(aa)<uint32(x){O=x
q=aa
goto C
}
goto p
D:Q=P
F:aA= *_i32(a,uint32(c))
e=Q+aA
ap= *_i64(a,uint32(e)+8)
if ap!=0{goto G
}
H:aB= *_i32(a,uint32(l0)+48)
if aB!=0{goto I
}
S=1
J:r= *_i32(a,uint32(l0)+52)
if r!=0{goto K
}
Y=S
L:if Y==0{goto d
}
aM= *_i32(a,uint32(l0)+80)
aN= *_i32(a,uint32(e)+64)
*_i32(a,uint32(l0)+80)=aM+aN
a7= *_i64(a,uint32(l0)+72)
a8= *_i64(a,uint32(e)+24)
*_i64(a,uint32(l0)+72)=a7+a8
a9= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(l0)+88)=a9+1
d:Z= *_i32(a,uint32(e))
if Z!=0{Q=Z
goto F
}
aO= *_i32(a,uint32(c)+16)
x=aO
goto E
G:a3= *_i64(a,uint32(e)+32)
if a3+ap<f{goto d
}
goto H
I: *_i32(a,uint32(b)+188)=d
*_i64(a,uint32(b)+192)=f
*_i32(a,uint32(b)+204)=c
aC= *_i32(a,uint32(l0)+40)
aD= *_i32(a,uint32(aC))
*_i32(a,uint32(b)+188)=d
*_i64(a,uint32(b)+192)=f
*_i32(a,uint32(b)+204)=c
aE= *_i32(a,uint32(l0)+44)
aF= *_i32(a,uint32(e)+104)
aG= *(*int32)(unsafe.Add(a,_consts[3]))
*_i64(a,uint32(b)+192)=f
*_i32(a,uint32(b)+188)=d
*_i32(a,uint32(b)+204)=c
R=0
aH=Fn675(m,aD,e+108,aF,R,R,aE,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
S=int32(uint32(aH^-1)>>31)
goto J
K: *_i64(a,uint32(b)+192)=f
*_i32(a,uint32(b)+188)=d
*_i32(a,uint32(b)+204)=c
h=e+88
aq= *_i64(a,uint32(h)+8)
if aq==0{goto M
}
F=aq
N:s= *_i32(a,uint32(r)+16)
aJ= *_i32(a,uint32(r)+12)
T= *_i32(a,uint32(s+(aJ|base.I32_wrap_i64(F))<<2))
if T== -1{goto O
}
t=T+s
U= *_i32(a,uint32(t)+24)
if U==h{v=t
goto e
}
l=t
n=U
P:a6= *_i64(a,uint32(l)+16)
if a6!=F{goto b
}
if n==0{goto b
}
V= *_i32(a,uint32(n)+16)
aK= *_i32(a,uint32(h)+16)
if V!=aK{goto b
}
aL=Fn37983(m,n+20,e+108,V)
a=m.M
if aL==0{v=l
goto e
}
b:W= *_i32(a,uint32(l)+12)
if W== -1{goto Q
}
u=W+s
X= *_i32(a,uint32(u)+24)
if X!=h{l=u
n=X
goto P
}
v=u
e:w=v
f:Y=base.B2i32(w!=0)
goto L
M:a4=Fn13772(m,h)
a=m.M
a5= *_i64(a,uint32(h)+8)
F=a5
goto N
O:w=0
goto f
Q:w=0
goto f
q:g= *_i32(a,uint32(c))
*_i64(a,uint32(b)+192)=f
*_i32(a,uint32(b)+188)=d
*_i32(a,uint32(b)+204)=c
y=0
o= *_i32(a,uint32(g))
ab=o&128
ac=o&15
if ac==y{A=y
B=y
goto c
}
aR=28255056
aS= *(*int32)(unsafe.Add(a,_consts[4]))
if aS!=aR{goto R
}
S:aT= *(*int32)(unsafe.Add(a,_consts[5]))
ad= *_i32(a,uint32(g)+4)
if aT!=ad&1073741823{goto g
}
if o&3!=1{goto h
}
ae= *_i32(a,uint32(g)+20)
if ae==0{goto h
}
*_i32(a,uint32(g)+20)=ae-1
T:goto r
g:goto T
c:ai=g+4
U:i= *_i32(a,uint32(ai))
if i==i{goto V
}
aj=i
W: *_i32(a,uint32(ai))=aj
if i!=i{goto U
}
if ac==0{goto i
}
if ab==0{goto i
}
*_i32(a,uint32(B)+80)=0
i:goto g
R:Fn37797(m)
a=m.M
goto S
h:if ab!=0{goto X
}
Y:af=ad<<1&(o<<29)>>31&2147483647
ag= *_i32(a,uint32(g)+12)
z= *_i32(a,uint32(g)+16)
*_i32(a,uint32(ag))=z
ah=28255056
if z==28255128{A=af
B=ah
goto c
}
*_i32(a,uint32(z-4))=ag
A=af
B=ah
goto c
X: *(*int32)(unsafe.Add(a,_consts[6]))=g+16
goto Y
V:aj=A
goto W
x:aW= *_i32(a,uint32(c))
Fn37808(m,aW)
a=m.M
goto y
v:ak=int32(ba)
m.G0=b
al= *_i32(a,uint32(ak+4))
C= *_i32(a,uint32(ak))
am=b+12
an= *_i32(a,uint32(C)+4)
if an==0{goto j
}
if am==0{goto j
}
aZ= *_i32(a,uint32(C))
if aZ==am{goto Z
}
D=0
aa:if D!=0{goto ab
}
Fn14365(m,C,al)
a=m.M
a2=m.ExcPending
if a2!=0{goto w
}
base.Wasm_trap_unreachable()
for{}
j:base.Wasm_trap_unreachable()
for{}
Z:D=an
goto aa
ab:a0= *_i32(a,uint32(b)+204)
bb= *_i64(a,uint32(b)+192)
a1= *_i32(a,uint32(b)+188)
G=a0
H=al
j=a1
E=bb
I=D
goto k
}
func Fn1531(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var b,i,aA,aB,aC,s,aD,O,j,aE,aF,aG,t,aH,k,P int32
var l,Q,R,S,aI,aJ,T,aK,aL,aM,u,v,w,x,aN,n int32
var U,V,o,W,X,aO,aP,p,aQ,Y,aR,aS,aT,aU,y,z int32
var A,Z,d,c,e,f,B,aa,ab,ac,ad,aV,ae,C,D,E int32
var q,af,ag,ah,ai,aj,aW,ak,al,aX,F,am,an,ao,ap,aq int32
var G,aY,ar,H,I,J,r,as,at,au,av,K,aZ,aw,L,a0 int32
var N,ax,ay,az,g,h,a1 int32
b= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=l5
i= *_i32(a,uint32(l1)+108)
aA= *_i32(a,uint32(i)+20)
if aA!=1{j=10
goto c
}
aB= *_i32(a,uint32(i)+4)
aC= *_i32(a,uint32(aB))
s=Fn4160(m,aC,l4,l3)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(i)+24)=s
O=0
if s==O{j=O
goto c
}
*_i32(a,uint32(i)+20)=4
j=s
c:if j==0{goto f
}
g:return base.B2i32(j==0)
b:return 0
f:aE= *_i32(a,uint32(l0))
if aE==0{goto h
}
i:aG= *_i32(a,uint32(b)+16)
t= *_i32(a,uint32(l6))
aH= *_i32(a,uint32(l2))
k= *_i32(a,uint32(aH)+44)
P= *_i32(a,uint32(k)+8)
if uint32(P)<=uint32(t){w=t
goto d
}
l=t
Q=P
j:R= *_i32(a,uint32(k))
if R==0{w=l
goto d
}
S= *_i32(a,uint32(l0))
if S!=0{goto k
}
u=Q
l:v=l+1
if uint32(v)<uint32(u){l=v
Q=u
goto j
}
w=v
d: *_i32(a,uint32(l6))=w
x= *_i32(a,uint32(l7))
aN= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(aN)+36)
U= *_i32(a,uint32(n)+8)
if uint32(U)<=uint32(x){A=x
goto e
}
V=U
o=x
m:W= *_i32(a,uint32(n))
if W==0{A=o
goto e
}
X= *_i32(a,uint32(l0)+4)
if X!=0{goto n
}
y=V
o:z=o+1
if uint32(z)<uint32(y){V=y
o=z
goto m
}
A=z
e: *_i32(a,uint32(l7))=A
Z= *_i32(a,uint32(b)+12)
if uint32(l5)<uint32(Z){goto p
}
d=Z
q:c= *_i32(a,uint32(b)+28)
e= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(b)+24)
B= *_i32(a,uint32(b)+4)
if B!=0{goto r
}
if uint32(d)<=uint32(c){g=f
h=e
goto a
}
ao=1
ap=c+ao
aq= *_i32(a,uint32(b)+8)
if(d-c)&ao!=0{goto s
}
H=c
I=f
J=e
t:if d==ap{g=I
h=J
goto a
}
r=H+aq
as=d-H
at=I
au=J
u:av=1
K=int32(*_i8(a,uint32(r)))
aZ=base.B2i32(K&255==10)
if K&255==10{goto v
}
aw=at+base.B2i32(-65<K)
w:L=int32(*_i8(a,uint32(r+1)))
a0=base.B2i32(L&255==10)
if L&255==10{goto x
}
N=aw+base.B2i32(-65<L)
y:ax=au+aZ+a0
ay=2
az=as-ay
if az!=0{r=r+ay
as=az
at=N
au=ax
goto u
}
g=N
h=ax
a: *_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+24)=g
z: *_i32(a,uint32(b)+28)=0
a1= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=a1+l5
goto g
h:aF= *_i32(a,uint32(l0)+4)
if aF==0{goto z
}
goto i
k:aI= *_i32(a,uint32(l0)+16)
aJ= *_i32(a,uint32(k)+12)
T=R+aJ*l
aK= *_i32(a,uint32(T))
m.T0[S].(func(*base.Module,int32,int32,int32))(m,aI,T,aG-l4+aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
aM= *_i32(a,uint32(k)+8)
u=aM
goto l
n:aO= *_i32(a,uint32(l0)+16)
aP= *_i32(a,uint32(n)+12)
p=W+aP*o
aQ= *_i32(a,uint32(p)+4)
Y=1
aR= *_i32(a,uint32(p)+8)
aS= *_i32(a,uint32(p)+12)
m.T0[X].(func(*base.Module,int32,int32,int32,int32,int32))(m,aO,p,aQ+Y,aR+Y,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
aU= *_i32(a,uint32(n)+8)
y=aU
goto o
p:d=l5
goto q
r:if uint32(d)<=uint32(c){g=f
h=e
goto a
}
aa=1
ab=c+aa
if(d-c)&aa!=0{goto A
}
C=c
D=f
E=e
B:if d==ab{g=D
h=E
goto a
}
q=B+C<<2
af=d-C
ag=D
ah=E
C:ai=2
aj= *_i32(a,uint32(q))
aW=base.B2i32(aj==10)
if aj==10{goto D
}
ak=ag+ai
E:al= *_i32(a,uint32(q+4))
aX=base.B2i32(al==10)
if al==10{goto F
}
F=ak
G:am=ah+aW+aX
an=af-2
if an!=0{q=q+8
af=an
ag=F
ah=am
goto C
}
g=F
h=am
goto a
A:ac=1
ad= *_i32(a,uint32(B+c<<2))
aV=base.B2i32(ad==10)
if ad==10{goto H
}
ae=f+ac
I:C=ab
D=ae
E=aV+e
goto B
H:ae=ac
goto I
D:ak=ai
goto E
F:F=1
goto G
s:G=int32(*_i8(a,uint32(c+aq)))
aY=base.B2i32(G&255==10)
if G&255==10{goto J
}
ar=f+base.B2i32(-65<G)
K:H=ap
I=ar
J=aY+e
goto t
J:ar=1
goto K
v:aw=av
goto w
x:N=av
goto y
}
func Fn1535(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var H,b,l,n,o,g,p,I,c,d,q,J,r,s,t,u int32
var K,L,h,v,w,x,i,N,O,P,Q,R,S,T,j,U int32
var V,W,X,y,Y,z,k,A,Z,aa,B,C,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,al,am,D,an,E,ao,ap,aq,F,ar int32
var as,at,au,f int32
var G,e int64
_,_=J,ac
H=m.G0
b=H-20608
m.G0=b
l=21380264
n= *_i32(a,uint32(l2)+60)
o=Fn37997(m,n)
a=m.M
g=0
if o==g{c=g
goto d
}
p=Fn3787(m,21380656,n,o)
a=m.M
if p==0{c=g
goto d
}
I= *_i32(a,uint32(p)+4)
c=I
d:if c!=0{goto i
}
j: *_i32(a,uint32(b)+uint32(_consts[12]))=0
e=0
*_i64(a,uint32(b)+uint32(_consts[13]))=e
*_i64(a,uint32(b)+uint32(_consts[14]))=e
*_i64(a,uint32(b)+uint32(_consts[15]))=e
*_i64(a,uint32(b)+uint32(_consts[16]))=e
*_i64(a,uint32(b)+uint32(_consts[17]))=e
*_i32(a,uint32(b)+uint32(_consts[18]))=4096
*_i32(a,uint32(b)+uint32(_consts[19]))=l
*_i32(a,uint32(b)+uint32(_consts[20]))=b+32
*_i32(a,uint32(l0)+4)=l
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+20)=b+16416
*_i32(a,uint32(l0)+16)=b+32
*_i32(a,uint32(l0)+12)=b+20524
*_i32(a,uint32(l0)+8)=b+20580
d= *_i32(a,uint32(c))
*_i32(a,uint32(b)+28)=65533
q=1
*_i32(a,uint32(b)+uint32(_consts[16]))=q
J=base.B2i32(d==27)
if d==27{goto k
}
r=q
l: *_i32(a,uint32(b)+uint32(_consts[7]))=r
if d==27{goto m
}
s=9335841
n: *_i32(a,uint32(b)+uint32(_consts[21]))=s
*_i32(a,uint32(b)+uint32(_consts[22]))=b+28
*_i32(a,uint32(b)+20)=l0
if d==27{goto o
}
t=837
p: *_i32(a,uint32(b)+12)=t
if d==27{goto q
}
u=839
r: *_i32(a,uint32(b)+16)=u
K= *_i32(a,uint32(l1)+4)
L= *_i32(a,uint32(K)+12)
*_i32(a,uint32(b)+24)=L
h= -1
v=b+12
w= *_i32(a,uint32(l3)+4)
if 13<uint32(w){goto e
}
if int32(1)<<(uint(w)%32)&10752==0{goto e
}
x=0
i= *_i32(a,uint32(l3)+12)
if i==x{j=x
goto f
}
N= *_i32(a,uint32(i)+20)
O=Fn1553(m,v,i,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j=O
f:if j!=0{f=h
goto c
}
U= *_i32(a,uint32(b)+uint32(_consts[14]))
if U==0{goto b
}
V= *_i32(a,uint32(b)+uint32(_consts[19]))
W= *_i32(a,uint32(V))
if W==8{goto s
}
t:y= *_i32(a,uint32(b)+uint32(_consts[22]))
if y==0{goto b
}
Y= *_i32(a,uint32(b)+uint32(_consts[18]))
z= *_i32(a,uint32(b)+uint32(_consts[17]))
k= *_i32(a,uint32(b)+uint32(_consts[16]))
if uint32(Y)<uint32(z+k){goto b
}
A=k<<2
if A!=0{goto u
}
v:aa= *_i32(a,uint32(b)+uint32(_consts[17]))
*_i32(a,uint32(b)+uint32(_consts[17]))=aa+k
b:B= *_i32(a,uint32(b)+uint32(_consts[17]))
if B!=0{goto w
}
x:aj= *_i32(a,uint32(b)+uint32(_consts[10]))
ak= *_i32(a,uint32(aj))
if ak==8{goto y
}
z:F= *_i32(a,uint32(b)+uint32(_consts[8]))
if F!=0{goto A
}
g:f=0
c:m.G0=b+20608
return f
i:G=0
*_i64(a,uint32(b)+uint32(_consts[7]))=G
*_i64(a,uint32(b)+uint32(_consts[8]))=G
*_i32(a,uint32(b)+uint32(_consts[9]))=4096
*_i32(a,uint32(b)+uint32(_consts[10]))=c
*_i32(a,uint32(b)+uint32(_consts[11]))=b+16416
goto j
k:r=3
goto l
m:s=8388691
goto n
o:t=836
goto p
q:u=838
goto r
e:Q= *_i32(a,uint32(l3)+24)
*_i32(a,uint32(l3)+24)=0
R= *_i32(a,uint32(l3)+20)
S=Fn1553(m,v,l3,R)
a=m.M
T=m.ExcPending
if T==0{*_i32(a,uint32(l3)+24)=Q
j=S
goto f
}
a:return 0
s:X= *_i32(a,uint32(b)+uint32(_consts[13]))
if X==0{goto b
}
goto t
u:Z= *_i32(a,uint32(b)+uint32(_consts[20]))
base.MemoryCopy(m,Z+z<<2,y,A)
goto v
w:C=b+32
*_i32(a,uint32(b)+8)=C
ab= *_i32(a,uint32(c)+4)
ac=m.T0[ab].(func(*base.Module,int32,int32,int32)int32)(m,b+20580,b+8,C+B<<2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+24)
af= *_i32(a,uint32(b)+uint32(_consts[8]))
ag= *_i32(a,uint32(l0)+28)
ah=m.T0[ag].(func(*base.Module,int32,int32,int32)int32)(m,ae,b+16416,af)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{f=h
goto c
}
goto x
y:al= *_i32(a,uint32(b)+uint32(_consts[23]))
if al==0{goto h
}
am= *_i32(a,uint32(b)+uint32(_consts[9]))
D= *_i32(a,uint32(b)+uint32(_consts[8]))
if uint32(am)<uint32(D+3){goto h
}
an= *_i32(a,uint32(b)+uint32(_consts[11]))
E=an+D
ao=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
*_u8(a,uint32(E)+2)=uint8(ao)
ap=int32(*(*uint16)(unsafe.Add(a,_consts[25])))
*_u16(a,uint32(E))=uint16(ap)
aq= *_i32(a,uint32(b)+uint32(_consts[8]))
*_i32(a,uint32(b)+uint32(_consts[8]))=aq+3
h:goto z
A:ar= *_i32(a,uint32(l0)+24)
as= *_i32(a,uint32(l0)+28)
at=m.T0[as].(func(*base.Module,int32,int32,int32)int32)(m,ar,b+16416,F)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{f=h
goto c
}
goto g
goto g
}
func Fn2394(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,b,n,V,g,W,h,c,X,Y,i,Z,x,aa,o,p int32
var y,z,A,j,B,k,C,ab,q,ac,ad,ae,r,af,ag,D int32
var ah,ai,s,E,aj,F,ak,t,al,am,an,ao,G,H,I,J int32
var ap,K,u,aq,ar,as,L,at,v,au,av,aw,N,ax,ay,d int32
var az,aA,aB,aC,O,P,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,Q,e,R,w,S,l,T,aM,f int64
_,_=aA,aE
U=m.G0
b=U-32
m.G0=b
*_i64(a,uint32(b)+24)=2
*_i64(a,uint32(b)+16)=0
n= *_i32(a,uint32(l0)+28)
if uint32(n-6)<=4294967292{goto l
}
h=l0+48
c= *(*int32)(unsafe.Add(a,_consts[26]))
X=int32(*_u8(a,uint32(l0)+56))
if X==8{goto m
}
q=c
n:if q==0{goto o
}
ad= *_i32(a,uint32(q)+4)
Fn11503(m,3,1,ad+20,0,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:m.G0=b+32
return
l:Fn11502(m,3,5)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
W=m.ExcPending
if W==0{goto b
}
a:return
e:r=l0- -64
af=int32(*_u8(a,uint32(l0)+72))
if af==6{goto p
}
D=Fn11520(m,r,2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if D!=0{s=D
goto g
}
Fn11503(m,9,2,0,4,r)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
m:if c==0{goto e
}
Y= *_i32(a,uint32(h))
i= *_i32(a,uint32(Y)+16)
if i==c{goto e
}
Z=int32(*_u8(a,uint32(c)+16))
if Z&1!=0{goto q
}
A=i
r:j= *_i32(a,uint32(A)+8)
B=base.B2i32(j==c)
if j==c{k=B
goto f
}
if j!=0{A=j
goto r
}
k=B
f:C=k
s:if C!=0{goto e
}
ab= *(*int32)(unsafe.Add(a,_consts[26]))
q=ab
goto n
q:x= *_i32(a,uint32(i)+312)
if x==0{goto t
}
aa= *_i32(a,uint32(i)+328)
o=aa
p=x-1
u:y= *_i32(a,uint32(o))
z=base.B2i32(y==c)
if y==c{k=z
goto f
}
if p!=0{o=o+4
p=p-1
goto u
}
k=z
goto f
t:C=0
goto s
o:Fn11503(m,9,1,0,18,h)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
g:E=l0+80
aj=int32(*_u8(a,uint32(l0)+88))
if aj==9{goto v
}
w:G= *(*int32)(unsafe.Add(a,_consts[27]))
if G!=0{goto x
}
H=9
y:I=0
if G!=0{goto z
}
J=14
A:Fn11503(m,H,3,I,J,E)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
p:ag= *_i32(a,uint32(r))
s=ag
goto g
h:K= *_i32(a,uint32(t)+20)
if n==3{goto c
}
u=l0+96
aq=int32(*_u8(a,uint32(l0)+104))
if aq==4{goto B
}
ar=Fn11526(m,u,b+24,4)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto i
}
L=0
Fn11503(m,9,4,L,L,u)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
v:F= *_i32(a,uint32(s)+16)
ak= *(*int32)(unsafe.Add(a,_consts[28]))
t= *_i32(a,uint32(E))
al= *_i32(a,uint32(t)+16)
if ak==al{goto h
}
am= *(*int32)(unsafe.Add(a,_consts[29]))
an= *_i32(a,uint32(t)+16)
if am==an{goto h
}
Fn11510(m,3,8987137,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto w
x:H=1
goto y
z:J=I
goto A
c:ay= *_i32(a,uint32(h))
d= *_i32(a,uint32(ay-8))
if d==0{goto C
}
Q= *_i64(a,uint32(b)+24)
if uint64(Q-3)<=18446744073709551613{goto D
}
O=s+20
e= *_i64(a,uint32(b)+16)
P= *_i32(a,uint32(d)+uint32(_consts[30]))
if P!=0{goto j
}
if e!= -1{goto j
}
R=0
*_i64(a,uint32(b)+16)=R
f=R
d:aG=Fn2424(m,d,O,F,K,base.I32_wrap_i64(Q),f)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{goto E
}
*_i32(a,uint32(l1)+8)=3
goto b
i:if n!=5{goto c
}
v=l0+112
au=int32(*_u8(a,uint32(l0)+120))
if au==4{goto F
}
av=Fn11526(m,v,b+16,5)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto c
}
N=0
Fn11503(m,9,5,N,N,v)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
B:aK= *_i64(a,uint32(u))
*_i64(a,uint32(b)+24)=aK
goto i
F:aL= *_i64(a,uint32(v))
*_i64(a,uint32(b)+16)=aL
goto c
C:az= *(*int32)(unsafe.Add(a,_consts[31]))
aA=Fn11970(m,az,9048492,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
D:Fn11511(m,4,9168283,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
j:if P==0{f=e
goto d
}
if e==0{f=e
goto d
}
if e== -1{goto G
}
T=e
H:aE=Fn11225(m,K,T,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aM= *_i64(a,uint32(b)+16)
f=aM
goto d
G:w=Fn2426(m,d,O,F)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
S=0
if S<w{goto I
}
l=S
J: *_i64(a,uint32(b)+16)=l
if w<=0{f=l
goto d
}
T=l
goto H
I:l=w
goto J
E:aI=int32(*_u8(a,uint32(d)+148))
if aI!=0{goto K
}
k: *_i32(a,uint32(l1)+8)=2
goto b
K: *_i32(a,uint32(b))=d+148
Fn10898(m,0,2,8635152,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto k
goto k
}
func Fn2450(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,S,x,T,e,U,f,d,V,W,g,X,y,Y,j int32
var k,z,A,B,h,C,i,D,Z,l,aa,n,ab,ac,ad,E int32
var ae,af,ag,o,ah,ai,aj,F,ak,p,al,am,an,G,ao,q int32
var ap,aq,ar,H,as,r,at,au,av,I,aw,s,ax,ay,az,J int32
var aA,t,aB,aC,aD,K,aE,u,aF,aG,aH,L,N,aI,aJ,aK int32
var aL,aM,aN,aO,v,aP,O,w,aQ,P,aR,aS int32
var aT,aU,aV,aW,aX,aY,aZ,Q,a0,R int64
c=m.G0
b=c+ -64
m.G0=b
S= *_i32(a,uint32(l0)+28)
if S!=9{goto l
}
f=l0+48
d= *(*int32)(unsafe.Add(a,_consts[32]))
V=int32(*_u8(a,uint32(l0)+56))
if V==8{goto m
}
l=d
n:if l!=0{goto o
}
Fn11503(m,9,1,0,18,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:m.G0=b- -64
return
l:x=9
Fn11502(m,x,x)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
U=m.ExcPending
if U==0{goto b
}
a:return
e:o=l0+80
ah=int32(*_u8(a,uint32(l0)+88))
if ah==4{goto p
}
ai=Fn11526(m,o,c+-16,3)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto f
}
F=0
Fn11503(m,9,3,F,F,o)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
o:af= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,af+20,0,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
c:n=l0- -64
ab=int32(*_u8(a,uint32(l0)+72))
if ab==4{goto q
}
ac=Fn11526(m,n,c+-8,2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto e
}
E=0
Fn11503(m,9,2,E,E,n)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
m:if d==0{goto c
}
W= *_i32(a,uint32(f))
g= *_i32(a,uint32(W)+16)
if g==d{goto c
}
X=int32(*_u8(a,uint32(d)+16))
if X&1!=0{goto r
}
B=g
s:h= *_i32(a,uint32(B)+8)
C=base.B2i32(h==d)
if h==d{i=C
goto d
}
if h!=0{B=h
goto s
}
i=C
d:D=i
t:if D!=0{goto c
}
Z= *(*int32)(unsafe.Add(a,_consts[32]))
l=Z
goto n
r:y= *_i32(a,uint32(g)+312)
if y==0{goto u
}
Y= *_i32(a,uint32(g)+328)
j=Y
k=y-1
v:z= *_i32(a,uint32(j))
A=base.B2i32(z==d)
if z==d{i=A
goto d
}
if k!=0{j=j+4
k=k-1
goto v
}
i=A
goto d
u:D=0
goto t
q:aT= *_i64(a,uint32(n))
*_i64(a,uint32(b)+56)=aT
goto e
f:p=l0+96
al=int32(*_u8(a,uint32(l0)+104))
if al==4{goto w
}
am=Fn11526(m,p,c+-24,4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto g
}
G=0
Fn11503(m,9,4,G,G,p)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
p:aU= *_i64(a,uint32(o))
*_i64(a,uint32(b)+48)=aU
goto f
g:q=l0+112
ap=int32(*_u8(a,uint32(l0)+120))
if ap==4{goto x
}
aq=Fn11526(m,q,c+-32,5)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto h
}
H=0
Fn11503(m,9,5,H,H,q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
w:aV= *_i64(a,uint32(p))
*_i64(a,uint32(b)+40)=aV
goto g
h:r=l0+128
at=int32(*_u8(a,uint32(l0)+136))
if at==4{goto y
}
au=Fn11526(m,r,c+-40,6)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto i
}
I=0
Fn11503(m,9,6,I,I,r)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
x:aW= *_i64(a,uint32(q))
*_i64(a,uint32(b)+32)=aW
goto h
i:s=l0+144
ax=int32(*_u8(a,uint32(l0)+152))
if ax==4{goto z
}
ay=Fn11526(m,s,c+-48,7)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto j
}
J=0
Fn11503(m,9,7,J,J,s)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
y:aX= *_i64(a,uint32(r))
*_i64(a,uint32(b)+24)=aX
goto i
j:t=l0+160
aB=int32(*_u8(a,uint32(l0)+168))
if aB==4{goto A
}
aC=Fn11526(m,t,c+-56,8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto k
}
K=0
Fn11503(m,9,8,K,K,t)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
z:aY= *_i64(a,uint32(s))
*_i64(a,uint32(b)+16)=aY
goto j
k:u=l0+176
aF=int32(*_u8(a,uint32(l0)+184))
if aF==4{goto B
}
aG=Fn11526(m,u,b,9)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{goto C
}
a0= *_i64(a,uint32(b))
R=a0
D:aJ= *_i32(a,uint32(f))
aK= *_i32(a,uint32(aJ-8))
aL= *_i32(a,uint32(b)+56)
aM= *_i32(a,uint32(b)+48)
aN= *_i32(a,uint32(b)+40)
aO= *_i32(a,uint32(b)+32)
v= *_i32(a,uint32(b)+24)
aP=base.I32_rem_s(v,int32(360))
if v<0{goto E
}
O=v
F:w= *_i32(a,uint32(b)+16)
aQ=base.I32_rem_s(w,int32(360))
if w<0{goto G
}
P=w
H:aR= *_i32(a,uint32(b)+8)
Fn2733(m,aK,aL,aM,aN,aO,O,P,aR,base.I32_wrap_i64(R))
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
A:aZ= *_i64(a,uint32(t))
*_i64(a,uint32(b)+8)=aZ
goto k
B:Q= *_i64(a,uint32(u))
*_i64(a,uint32(b))=Q
R=Q
goto D
C:L=9
N=0
Fn11503(m,L,L,N,N,u)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
E:O=aP
goto F
G:P=aQ
goto H
}
func Fn2533(m*base.Module,l0 int32,l1 int32){a:=m.M
var ad,b,ae,B,af,f,ag,g,c,ah,ai,h,aj,C,ak,p int32
var q,D,E,F,i,G,j,H,I,r,al,d,e,am,an,k int32
var ao,J,ap,s,t,K,L,N,l,O,n,P,aq,u,Q,ar int32
var R,S,T,as,at,au,o,v,av,aw,ax,U,ay,az,aA,w int32
var aB,aC,aD,V,aE,x,aF,aG,aH,W,aI,y,aJ,aK,aL,X int32
var aM,z,aN,aO,aP,Y,aQ,A,aR,aS,aT,Z,aU,aV,aa,aW int32
var aX,aY,aZ,a0,a1,a2,a3 int32
var a4,a5,a6,a7,a8,ab,a9,ac int64
ad=m.G0
b=ad-48
m.G0=b
ae= *_i32(a,uint32(l0)+28)
if ae!=8{goto m
}
g=l0+48
c= *(*int32)(unsafe.Add(a,_consts[32]))
ah=int32(*_u8(a,uint32(l0)+56))
if ah==8{goto n
}
r=c
o:if r!=0{goto p
}
Fn11503(m,9,1,0,18,g)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:m.G0=b+48
return
m:B=8
Fn11502(m,B,B)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
ag=m.ExcPending
if ag==0{goto b
}
a:return
f:w=l0+96
aB=int32(*_u8(a,uint32(l0)+104))
if aB==4{goto q
}
aC=Fn11526(m,w,b,4)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto g
}
V=0
Fn11503(m,9,4,V,V,w)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
p:az= *_i32(a,uint32(r)+4)
Fn11503(m,3,1,az+20,0,g)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
c:v=l0+80
av=int32(*_u8(a,uint32(l0)+88))
if av==4{goto r
}
aw=Fn11526(m,v,b+8,3)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto f
}
U=0
Fn11503(m,9,3,U,U,v)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
s:at= *_i32(a,uint32(u)+4)
Fn11503(m,3,2,at+20,0,e)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
h:Fn11503(m,9,R,0,T,S)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
t:Q=l0- -64
ar=int32(*_u8(a,uint32(l0)+72))
if ar==8{o=Q
goto c
}
R=2
S=Q
T=18
goto h
i:e=l0- -64
am=int32(*_u8(a,uint32(l0)+72))
if am==8{goto u
}
u=d
v:if u!=0{goto s
}
R=2
S=e
T=18
goto h
n:if c==0{goto t
}
ai= *_i32(a,uint32(g))
h= *_i32(a,uint32(ai)+16)
if h==c{d=c
goto i
}
aj=int32(*_u8(a,uint32(c)+16))
if aj&1!=0{goto w
}
F=h
x:i= *_i32(a,uint32(F)+8)
G=base.B2i32(i==c)
if i==c{j=G
goto d
}
if i!=0{F=i
goto x
}
j=G
d:H=j
y:I= *(*int32)(unsafe.Add(a,_consts[32]))
if H!=0{d=I
goto i
}
r=I
goto o
w:C= *_i32(a,uint32(h)+312)
if C==0{goto z
}
ak= *_i32(a,uint32(h)+328)
p=ak
q=C-1
A:D= *_i32(a,uint32(p))
E=base.B2i32(D==c)
if D==c{j=E
goto d
}
if q!=0{p=p+4
q=q-1
goto A
}
j=E
goto d
z:H=0
goto y
u:if d==0{o=e
goto c
}
an= *_i32(a,uint32(e))
k= *_i32(a,uint32(an)+16)
if k==d{o=e
goto c
}
ao=int32(*_u8(a,uint32(d)+16))
if ao&1!=0{goto B
}
N=k
C:l= *_i32(a,uint32(N)+8)
O=base.B2i32(l==d)
if l==d{n=O
goto e
}
if l!=0{N=l
goto C
}
n=O
e:P=n
D:if P!=0{o=e
goto c
}
aq= *(*int32)(unsafe.Add(a,_consts[32]))
u=aq
goto v
B:J= *_i32(a,uint32(k)+312)
if J==0{goto E
}
ap= *_i32(a,uint32(k)+328)
s=ap
t=J-1
F:K= *_i32(a,uint32(s))
L=base.B2i32(K==d)
if K==d{n=L
goto e
}
if t!=0{s=s+4
t=t-1
goto F
}
n=L
goto e
E:P=0
goto D
r:a4= *_i64(a,uint32(v))
*_i64(a,uint32(b)+8)=a4
goto f
g:x=l0+112
aF=int32(*_u8(a,uint32(l0)+120))
if aF==4{goto G
}
aG=Fn11526(m,x,b+40,5)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{goto j
}
W=0
Fn11503(m,9,5,W,W,x)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
q:a5= *_i64(a,uint32(w))
*_i64(a,uint32(b))=a5
goto g
j:y=l0+128
aJ=int32(*_u8(a,uint32(l0)+136))
if aJ==4{goto H
}
aK=Fn11526(m,y,b+32,6)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{goto k
}
X=0
Fn11503(m,9,6,X,X,y)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
G:a6= *_i64(a,uint32(x))
*_i64(a,uint32(b)+40)=a6
goto j
k:z=l0+144
aN=int32(*_u8(a,uint32(l0)+152))
if aN==4{goto I
}
aO=Fn11526(m,z,b+24,7)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!=0{goto l
}
Y=0
Fn11503(m,9,7,Y,Y,z)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
H:a7= *_i64(a,uint32(y))
*_i64(a,uint32(b)+32)=a7
goto k
l:A=l0+160
aR=int32(*_u8(a,uint32(l0)+168))
if aR==4{goto J
}
aS=Fn11526(m,A,b+16,8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto K
}
a9= *_i64(a,uint32(b)+16)
ac=a9
L:aV= *_i32(a,uint32(g))
aa=8
aW= *_i32(a,uint32(aV-aa))
aX= *_i32(a,uint32(o))
aY= *_i32(a,uint32(aX-aa))
aZ= *_i32(a,uint32(b)+8)
a0= *_i32(a,uint32(b))
a1= *_i32(a,uint32(b)+40)
a2= *_i32(a,uint32(b)+32)
a3= *_i32(a,uint32(b)+24)
Fn2740(m,aW,aY,aZ,a0,a1,a2,a3,base.I32_wrap_i64(ac))
a=m.M
*_i32(a,uint32(l1)+8)=3
goto b
I:a8= *_i64(a,uint32(z))
*_i64(a,uint32(b)+24)=a8
goto l
J:ab= *_i64(a,uint32(A))
*_i64(a,uint32(b)+16)=ab
ac=ab
goto L
K:Z=0
Fn11503(m,9,8,Z,Z,A)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
goto b
}
func Fn2940(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,c,r,f,d,s,e,t,u,h,v,w,i,g,x,j int32
var y,z,n,A,k,B,o,F,l,p,q,C,D,G,H,I int32
var b,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au int32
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
aq=int32(*_u8(a,uint32(l1)+31))
*_u8(a,uint32(l0)+28)=uint8(aq)
ar=int32(*_u16(a,uint32(l1)+30))
*_u8(a,uint32(l0)+29)=uint8(ar)
as= *_i32(a,uint32(l1)+28)
at=int32(uint32(as)>>(uint(b)%32))
*_u8(a,uint32(l0)+30)=uint8(at)
au= *_i32(a,uint32(l1)+28)
*_u8(a,uint32(l0)+31)=uint8(au)
base.MemoryFill(m,l1,int32(0),int32(104))
m.G0=c+16
return
}
func Fn3194(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,aj,b,x,ak,n,al,am,y,z,an,o,p,ao,ap,aq int32
var A,B,ar,C,q,as,at,D,E,au,F,G,H,I,h,av int32
var aw,ax,ay,az,J,aA,i,K,L,aB,N,O,P,e,j,Q int32
var R,aC,aD,S,aE,aF,aG,aH,T,aI,k,U,V,aJ,W,X int32
var Y,f,l,Z,aa,aK,aL,ab,aM,aN,aO,aP,ac,aQ,aR,ad int32
var aS,ae,af,c,aT,aU,aV,aW,aX,aY,aZ,a0,ag,d,a1,ah int32
var a2,ai,a3,r,s,t,u,v,w,a4 int32
g=0
aj=m.G0
b=aj-32
m.G0=b
*_i32(a,uint32(b)+28)=g
*_i32(a,uint32(b)+24)=g
x= *_i32(a,uint32(l0)+28)
if uint32(x-5)<=4294967293{goto o
}
n=l0+48
al=int32(*_u8(a,uint32(l0)+56))
if al==6{goto p
}
y=1
z=Fn11520(m,n,y)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if z==0{r=n
s=y
goto e
}
o=z
q:p=l0- -64
ao= *_i32(a,uint32(o)+16)
ap=int32(*_u8(a,uint32(l0)+72))
if ap==6{goto r
}
A=2
B=Fn11520(m,p,A)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if B==0{r=p
s=A
goto e
}
C=B
s:q=l0+80
as=int32(*_u8(a,uint32(l0)+88))
if as==6{goto t
}
D=3
E=Fn11520(m,q,D)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if E==0{r=q
s=D
goto e
}
F=E
u:if x==3{h=0
goto g
}
G=l0+96
H=7
I=int32(*_u8(a,uint32(l0)+104))
if I==H{h=G
goto g
}
if I!=1{goto v
}
h=0
g:Fn3096(m,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn3180(m,0,b+28,F+20)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto h
}
ay=Fn3180(m,0,b+24,C+20)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto h
}
*_i32(a,uint32(b)+20)=0
if h!=0{goto w
}
x:aQ= *_i32(a,uint32(b)+24)
aR= *_i32(a,uint32(b)+28)
ad=Fn3193(m,aQ,aR,o+20,ao,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if ad!=0{goto y
}
z:ae= *_i32(a,uint32(b)+20)
if 0<ae{c=ae
goto d
}
i:ah= *_i32(a,uint32(b)+28)
if ah!=0{goto A
}
j:ai= *_i32(a,uint32(b)+24)
if ai==0{goto k
}
Fn35002(m,ai)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
k:m.G0=b+32
return
f:Fn11503(m,w,v,0,u,t)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto k
o:Fn11502(m,3,4)
a=m.M
ak=m.ExcPending
if ak==0{t=g
u=g
v=g
w=1
goto f
}
a:return
e:t=r
u=4
v=s
w=9
goto f
p:am= *_i32(a,uint32(n))
o=am
goto q
r:aq= *_i32(a,uint32(p))
C=aq
goto s
t:at= *_i32(a,uint32(q))
F=at
goto u
v:t=G
u=H
v=4
w=9
goto f
h: *_i32(a,uint32(l1)+8)=2
goto i
d:if uint32(c)<=31{goto B
}
if uint32(c+128)<=8{goto C
}
if uint32(c-65536)<=34{goto D
}
if uint32(c-65792)<=32{goto E
}
if uint32(c-66048)<=13{goto F
}
if uint32(c-66304)<=21{goto G
}
if uint32(c-66560)<=8{goto H
}
if c&-2==66816{goto I
}
ag=9160398
J:d=ag
b: *_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b))=base.I64_extend_i32_u(c)
Fn3176(m,0,c,8628445,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto i
l:af=1
*_i32(a,uint32(b)+20)=af
c=af
goto d
w:J= *_i32(a,uint32(h))
aA= *_i32(a,uint32(J)+24)
if aA==0{goto c
}
i=Fn13251(m,J,8465378,10)
a=m.M
if i==0{goto m
}
K=int32(*_u8(a,uint32(i)+8))
if K==10{goto K
}
N=i
O=K
L:if O&255!=6{goto m
}
*_i32(a,uint32(b)+20)=0
P= *_i32(a,uint32(N))
e= *_i32(a,uint32(P)+16)
if 127<uint32(e){goto l
}
j= *_i32(a,uint32(b)+28)
Q=20
R=b+Q
aC= *_i32(a,uint32(R))
if aC<=0{goto M
}
n:T= *_i32(a,uint32(b)+20)
if 0<T{c=T
goto d
}
m:aI= *_i32(a,uint32(h))
k=Fn13251(m,aI,8465369,8)
a=m.M
if k==0{goto c
}
U=int32(*_u8(a,uint32(k)+8))
if U==10{goto N
}
W=k
X=U
O:if X&255!=6{goto c
}
*_i32(a,uint32(b)+20)=0
Y= *_i32(a,uint32(W))
f= *_i32(a,uint32(Y)+16)
if 127<uint32(f){goto l
}
l= *_i32(a,uint32(b)+24)
Z=20
aa=b+Z
aK= *_i32(a,uint32(aa))
if aK<=0{goto P
}
c:ac= *_i32(a,uint32(b)+20)
if 0<ac{c=ac
goto d
}
goto x
K:L= *_i32(a,uint32(i))
aB=int32(*_u8(a,uint32(L)+16))
N=L+8
O=aB
goto L
M:aD= *_i32(a,uint32(j)+24)
S= *_i32(a,uint32(aD)+12)
aE=int32(*_i8(a,uint32(S)+71))
if e<=aE{goto Q
}
R: *_i32(a,uint32(R))=1
goto n
S:if e!=0{goto T
}
U:aH=0
*_u8(a,uint32(j)+66)=uint8(aH)
*_u8(a,uint32(j)+61)=uint8(e)
goto n
Q:aF=int32(*_i8(a,uint32(S)+70))
if aF<=e{goto S
}
goto R
T:aG= *_i32(a,uint32(j)+20)
base.MemoryCopy(m,aG,P+Q,e)
goto U
N:V= *_i32(a,uint32(k))
aJ=int32(*_u8(a,uint32(V)+16))
W=V+8
X=aJ
goto O
P:aL= *_i32(a,uint32(l)+24)
ab= *_i32(a,uint32(aL)+12)
aM=int32(*_i8(a,uint32(ab)+71))
if f<=aM{goto V
}
W: *_i32(a,uint32(aa))=1
goto c
X:if f!=0{goto Y
}
Z:aP=0
*_u8(a,uint32(l)+66)=uint8(aP)
*_u8(a,uint32(l)+61)=uint8(f)
goto c
V:aN=int32(*_i8(a,uint32(ab)+70))
if aN<=f{goto X
}
goto W
Y:aO= *_i32(a,uint32(l)+20)
base.MemoryCopy(m,aO,Y+Z,f)
goto Z
y: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=ad
goto z
B:aT= *_i32(a,uint32(c<<2)+uint32(_consts[33]))
d=aT
goto b
C:aU= *_i32(a,uint32(c<<2)+uint32(_consts[34]))
d=aU
goto b
D:aV= *_i32(a,uint32(c<<2)+uint32(_consts[35]))
d=aV
goto b
E:aW= *_i32(a,uint32(c<<2)+uint32(_consts[36]))
d=aW
goto b
F:aX= *_i32(a,uint32(c<<2)+uint32(_consts[37]))
d=aX
goto b
G:aY= *_i32(a,uint32(c<<2)+uint32(_consts[38]))
d=aY
goto b
H:aZ= *_i32(a,uint32(c<<2)+uint32(_consts[39]))
d=aZ
goto b
I:a0= *_i32(a,uint32(c<<2)+uint32(_consts[40]))
ag=a0
goto J
A:Fn35002(m,ah)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto j
goto j
}
func Fn4215(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,N,O,u,v,j,k,w,f,P,x,Q,y,l,z,A int32
var n,o,B,g,R,C,S,D,p,E,T,U,V,W,X,d int32
var F,G,Y,Z,aa,ab,q,ac,ad,ae,H,af,ag,r,ah,ai int32
var c,aj,I,s,t,J,h,ak,i,al,am,an,ao,K,b,ap int32
var e int64
L=m.G0
N=m.G4
if L-N<65536{goto d
}
O=m.G0
m.G0=O-32
u=int32(*_u8(a,uint32(l1)))
switch u-45{case 0:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto f
case 15:goto g
default:}
if u==0{goto h
}
f: *_i32(a,uint32(l0))=3138
K=l1
i:b=K
a:ap=m.G0
m.G0=ap+32
return b
d:base.Wasm_trap_unreachable()
for{}
j: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
h:U=int32(*_u8(a,uint32(l0)+128))
if U==1{goto k
}
I= *_i32(a,uint32(l0)+72)
s= *_i32(a,uint32(l0)+68)
if uint32(I)<uint32(s+3){goto l
}
i=s
m:al=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
*_u8(a,uint32(i)+2)=uint8(al)
am=int32(*(*uint16)(unsafe.Add(a,_consts[42])))
*_u16(a,uint32(i))=uint16(am)
*_i32(a,uint32(l0)+68)=i+3
an= *_i32(a,uint32(l0)+44)
Fn3912(m,an,l1,45)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
*_i32(a,uint32(l0))=3138
b=l1+1
goto a
n: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
o: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
g:A= *_i32(a,uint32(l0)+72)
n= *_i32(a,uint32(l0)+68)
if uint32(A)<uint32(n+1){goto p
}
D=60
p=n
q: *_u8(a,uint32(p))=uint8(D)
E=1
*_i32(a,uint32(l0)+68)=p+E
*_i32(a,uint32(l0))=3137
T= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(T)+4)=l1
b=l1+E
goto a
e:v= *_i32(a,uint32(l0)+72)
j= *_i32(a,uint32(l0)+68)
if uint32(v)<uint32(j+1){goto r
}
y=45
l=j
s: *_u8(a,uint32(l))=uint8(y)
*_i32(a,uint32(l0))=3136
z=1
*_i32(a,uint32(l0)+68)=l+z
b=l1+z
goto a
r:k= *_i32(a,uint32(l0)+64)
w=v-k+4097
f=Fn4328(m,k,w)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(l0)+64)=f
if f==0{goto o
}
*_i32(a,uint32(l0)+72)=f+w
x=f+(j-k)
*_i32(a,uint32(l0)+68)=x
Q=int32(*_u8(a,uint32(l1)))
y=Q
l=x
goto s
b:return 0
p:o= *_i32(a,uint32(l0)+64)
B=A-o+4097
g=Fn4328(m,o,B)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i32(a,uint32(l0)+64)=g
if g==0{goto n
}
*_i32(a,uint32(l0)+72)=g+B
C=g+(n-o)
*_i32(a,uint32(l0)+68)=C
S=int32(*_u8(a,uint32(l1)))
D=S
p=C
goto q
k:V= *_i32(a,uint32(l0)+44)
W= *_i32(a,uint32(l0)+80)
Fn3912(m,V,W,15)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
d= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(d)+40)=2
F= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(d)+16)=F
G= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(d)+20)=G
Y= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(d)+4)=Y
if G==F{c=d
goto c
}
Z=int32(*_u8(a,uint32(l0)+120))
if Z&16==0{goto t
}
q=d
u:ac=int32(*_u8(a,uint32(q)+44))
if ac&1!=0{goto v
}
H=q
w:af= *_i32(a,uint32(l0)+12)
ag= *_i32(a,uint32(l0)+8)
r=m.T0[ag].(func(*base.Module,int32,int32,int32)int32)(m,l0,H,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
*_i32(a,uint32(l0)+32)=r
if r!=0{c=r
goto c
}
ai= *_i32(a,uint32(l0)+124)
if ai!=0{K=l2
goto i
}
*_i32(a,uint32(l0)+124)=1
b=l2
goto a
c:e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
aj= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=aj
b=l2
goto a
t:Fn4163(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab= *_i32(a,uint32(l0)+32)
q=ab
goto u
v:Fn4164(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
ae= *_i32(a,uint32(l0)+32)
H=ae
goto w
l:t= *_i32(a,uint32(l0)+64)
J=I-t+4099
h=Fn4328(m,t,J)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
*_i32(a,uint32(l0)+64)=h
if h==0{goto j
}
*_i32(a,uint32(l0)+72)=h+J
i=h+(s-t)
goto m
}
func Fn4688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aA,ab,ac,h,t,ad,Q,ae,R,C,aB,aC,w,af,D,j int32
var k,E,ag,ah,i,u,ai,S,aj,T,U,aD,x,ak,F,l int32
var n,G,V,y,f,al,am,an,ao,v,ap,aq,ar,W,as,X int32
var Y,aE,z,at,H,o,p,I,au,g,q,av,aw,ax,Z,ay int32
var aa,J,aF,aG,A,az,K,r,s,L,B,N,O,P,c,b int32
var d,e int32
aA= *_i32(a,uint32(l4))
switch aA-1{case 0:goto h
case 1:goto i
default:}
V= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l1))
if uint32(y)<2{goto g
}
f=V+2
al=int32(*_u16(a,uint32(V)))
am=8
an=(al<<(uint(am)%32)|int32(uint32(al)>>(uint(am)%32)))&65535
if an!=65279{goto j
}
*_i32(a,uint32(l0))=f
au=y-2
*_i32(a,uint32(l1))=au
g=f
q=au
k: *_i32(a,uint32(l4))=1
av=0
aw=base.B2i32(l3!=av)
ax=q& -2
Z=g+ax
if l3==av{goto l
}
if ax==0{r=l2
s=g
L=aw
goto b
}
ay=l2+l3<<2
aa=l2
J=g
m:aF=int32(*_u8(a,uint32(J+1)))
aG=int32(*_u8(a,uint32(J)))
*_i32(a,uint32(aa))=aF|aG<<8
A=aa+4
az=base.B2i32(uint32(A)<uint32(ay))
K=J+2
if uint32(Z)<=uint32(K){r=A
s=K
L=az
goto b
}
if uint32(A)<uint32(ay){aa=A
J=K
goto m
}
r=A
s=K
L=az
b:if s!=Z{c=r
b=s
d=g
e=q
goto a
}
if q&1==0{c=r
b=s
d=g
e=q
goto a
}
if L==0{c=r
b=s
d=g
e=q
goto a
}
B=r
N=g
O=Z
P=q
c: *_i32(a,uint32(B))= -1
c=B+4
b=O+1
d=N
e=P
a: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l1))=d+e-b
return(c-l2)>>2
i:ag=0
ah=base.B2i32(l3!=ag)
i= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l1))
ai=u& -2
S=i+ai
if l3==ag{goto n
}
if ai==0{l=l2
n=i
G=ah
goto d
}
aj=l2+l3<<2
T=l2
U=i
o:aD=int32(*_u16(a,uint32(U)))
*_i32(a,uint32(T))=aD
x=T+4
ak=base.B2i32(uint32(x)<uint32(aj))
F=U+2
if uint32(S)<=uint32(F){l=x
n=F
G=ak
goto d
}
if uint32(x)<uint32(aj){T=x
U=F
goto o
}
l=x
n=F
G=ak
d:if n!=S{c=l
b=n
d=i
e=u
goto a
}
if u&1==0{c=l
b=n
d=i
e=u
goto a
}
if G!=0{B=l
N=i
O=S
P=u
goto c
}
c=l
b=n
d=i
e=u
goto a
h:ab=0
ac=base.B2i32(l3!=ab)
h= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l1))
ad=t& -2
Q=h+ad
if l3==ab{goto p
}
if ad==0{j=l2
k=h
E=ac
goto e
}
ae=l2+l3<<2
R=l2
C=h
q:aB=int32(*_u8(a,uint32(C+1)))
aC=int32(*_u8(a,uint32(C)))
*_i32(a,uint32(R))=aB|aC<<8
w=R+4
af=base.B2i32(uint32(w)<uint32(ae))
D=C+2
if uint32(Q)<=uint32(D){j=w
k=D
E=af
goto e
}
if uint32(w)<uint32(ae){R=w
C=D
goto q
}
j=w
k=D
E=af
e:if k!=Q{c=j
b=k
d=h
e=t
goto a
}
if t&1==0{c=j
b=k
d=h
e=t
goto a
}
if E!=0{B=j
N=h
O=Q
P=t
goto c
}
c=j
b=k
d=h
e=t
goto a
p:j=l2
k=h
E=ac
goto e
n:l=l2
n=i
G=ah
goto d
g:g=V
q=y
goto k
j:if an!=65534{goto g
}
*_i32(a,uint32(l0))=f
ao=2
*_i32(a,uint32(l4))=ao
v=y-ao
*_i32(a,uint32(l1))=v
ap=0
aq=base.B2i32(l3!=ap)
ar=v& -2
W=f+ar
if l3==ap{goto r
}
if ar==0{o=l2
p=f
I=aq
goto f
}
as=l2+l3<<2
X=l2
Y=f
s:aE=int32(*_u16(a,uint32(Y)))
*_i32(a,uint32(X))=aE
z=X+4
at=base.B2i32(uint32(z)<uint32(as))
H=Y+2
if uint32(W)<=uint32(H){o=z
p=H
I=at
goto f
}
if uint32(z)<uint32(as){X=z
Y=H
goto s
}
o=z
p=H
I=at
f:if p!=W{c=o
b=p
d=f
e=v
goto a
}
if y&1==0{c=o
b=p
d=f
e=v
goto a
}
if I!=0{B=o
N=f
O=W
P=v
goto c
}
c=o
b=p
d=f
e=v
goto a
r:o=l2
p=f
I=aq
goto f
l:r=l2
s=g
L=aw
goto b
}
func Fn4795(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,af,b,i,ag,D,t,ah,ai,E,F,aj,G,ak,j,H int32
var al,u,am,I,an,ao,v,w,x,y,ap,k,l,J,aq,z int32
var ar,K,as,at,n,o,p,q,au,L,N,O,g,f,P,A int32
var Q,R,av,S,B,T,aw,U,V,e,r,ax,ay,s,W,X int32
var az,h,aA,c,aB,Y,Z,aC,aD,aa,aE,ab,aF,aG,aH,ac int32
var ad,aI,C int32
var aJ,aK,ae,aL,aM int64
_,_=aC,aG
d=0
af=m.G0
b=af-96
m.G0=b
*_i64(a,uint32(b)+88)=0
i= *_i32(a,uint32(l0)+28)
if l2!=0{goto j
}
if uint32(i-3)<=4294967293{goto k
}
j=l0+48
H=9
al=int32(*_u8(a,uint32(l0)+56))
if al!=7{goto l
}
if i==1{g=j
f=d
goto b
}
u=l0- -64
am=int32(*_u8(a,uint32(l0)+72))
if am==4{L=j
N=u
O=d
goto f
}
I=2
an=Fn11526(m,u,b+88,I)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{g=j
f=d
goto b
}
v=u
w=H
x=I
y=d
g:Fn11503(m,w,x,0,y,v)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
e:m.G0=b+96
return
b:P= *_i32(a,uint32(l0)+16)
A=P-16
Q= *_i32(a,uint32(A))
if Q==0{goto m
}
if Q!=0{}
S=P-8
*_i64(a,uint32(S))=0
B= *_i32(a,uint32(g))
T= *_i32(a,uint32(B)+20)
if T==0{C=3
goto h
}
aw= *_i32(a,uint32(B)+16)
U=0
V=T
e=aw
r=d
n:ax=int32(*_u8(a,uint32(B)+8))
if ax&4!=0{goto o
}
ay= *_i32(a,uint32(e)+24)
aK= *_i64(a,uint32(e)+16)
s=ay
W=r
ae=aK
X=e+32
p:az=int32(*_u8(a,uint32(e)+8))
if az==0{goto c
}
if s==0{goto q
}
aM= *_i64(a,uint32(b)+88)
aG=Fn4773(m,A,0,f,s,e,aM)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c:ac=V-1
if ac!=0{U=s
V=ac
e=X
r=W
goto n
}
ad= *_i32(a,uint32(S))
if 32<uint32(ad){C=2
goto h
}
aI=int32(*_u8(a,uint32(ad)+uint32(_consts[43])))
C=aI
h: *_i32(a,uint32(l1)+8)=C
goto e
f:aJ= *_i64(a,uint32(N))
*_i64(a,uint32(b)+88)=aJ
g=L
f=O
goto b
d:Fn11503(m,o,p,0,q,n)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto e
i:l=l0- -64
J=9
aq=int32(*_u8(a,uint32(l0)+72))
if aq!=7{goto r
}
if i==2{g=l
f=k
goto b
}
z=l0+80
ar=int32(*_u8(a,uint32(l0)+88))
if ar==4{L=l
N=z
O=k
goto f
}
K=3
as=Fn11526(m,z,b+88,K)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{g=l
f=k
goto b
}
n=z
o=J
p=K
q=0
goto d
j:if i&-2!=2{goto s
}
t=l0+48
ah=int32(*_u8(a,uint32(l0)+56))
if ah==6{goto t
}
E=1
F=Fn11520(m,t,E)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if F!=0{k=F
goto i
}
n=t
o=9
p=E
q=4
goto d
s:Fn11502(m,2,3)
a=m.M
ag=m.ExcPending
if ag==0{D=0
n=D
o=1
p=d
q=D
goto d
}
a:return
t:ai= *_i32(a,uint32(t))
k=ai
goto i
k:G=1
Fn11502(m,G,2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
v=0
w=G
x=d
y=d
goto g
l:v=j
w=H
x=1
y=6
goto g
r:n=l
o=J
p=2
q=6
goto d
m:R=0
Fn13876(m,R,9058008,R)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto e
o:s=U
W=r+1
ae=base.I64_extend_i32_u(r)
X=e+16
goto p
q: *_i64(a,uint32(b))=ae
h=Fn11088(m,b+16,63,9012999,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=Fn11462(m,(h+28)&-8)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
Y=c+20
if h!=0{goto u
}
v:Z=0
*_u8(a,uint32(h+Y))=uint8(Z)
aL= *_i64(a,uint32(b)+88)
aC=Fn4773(m,A,Z,f,c,e,aL)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aa= *_i32(a,uint32(c)+4)
if aa&64!=0{goto c
}
aE= *_i32(a,uint32(c))
ab=aE-1
*_i32(a,uint32(c))=ab
if ab!=0{goto c
}
if aa&128!=0{goto w
}
Fn11415(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto c
u:base.MemoryCopy(m,Y,b+16,h)
goto v
w:Fn38023(m,c)
a=m.M
goto c
}
func Fn5294(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,A,b,i,n,B,j,C,o,D,E,p,d,k,F,G int32
var q,H,I,h,J,e,K,L,N,r,s,O,P,Q,t,R int32
var S,T,U,c,f,V,W,X,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,g,an,ao,ap,u,v,w,x,aq int32
var ar,as,at,y,z,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int64
var aF,aG,aH,aI,aJ,aK,aL,aM int64
l=0
A=m.G0
b=A-112
m.G0=b
*_i64(a,uint32(b)+104)=0
i= *_i32(a,uint32(l0)+28)
if uint32(i-4)<=4294967292{goto g
}
if i==1{goto h
}
j=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==4{goto i
}
o=2
D=Fn11526(m,j,b+104,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{u=j
v=9
w=o
goto c
}
j:if i==3{goto k
}
p=0
l:d=p
m:k=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==4{goto n
}
at=Fn13641(m,k,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
y=at
o: *_u32(a,uint32(b)+100)=uint32(y)
if d!=0{goto p
}
z= *_i64(a,uint32(b)+104)
if z!=0{goto q
}
T=Fn14079(m,b+100)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=0
f=T
d:if f<0{goto r
}
if f==0{goto b
}
if c==0{goto b
}
au=int64(*_i32(a,uint32(b)+72))
Fn11550(m,c,8809345,10,au)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
av=int64(*_i32(a,uint32(b)+68))
Fn11550(m,c,8809376,10,av)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
aw=int64(*_i32(a,uint32(b)+76))
Fn11550(m,c,9005769,9,aw)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
ax=int64(*_i32(a,uint32(b)+80))
Fn11550(m,c,8438534,9,ax)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
ay=int64(*_i32(a,uint32(b)+40))
Fn11550(m,c,8543699,9,ay)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
az=int64(*_i32(a,uint32(b)+44))
Fn11550(m,c,8543690,8,az)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
aA=int64(*_i32(a,uint32(b)+48))
Fn11550(m,c,8543709,8,aA)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
aB=int64(*_i32(a,uint32(b)+56))
Fn11550(m,c,8497825,9,aB)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
aC=int64(*_i32(a,uint32(b)+60))
Fn11550(m,c,8497835,9,aC)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
aD=int64(*_i32(a,uint32(b)+84))
Fn11550(m,c,8571624,11,aD)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
aE=int64(*_i32(a,uint32(b)+88))
Fn11550(m,c,8433205,8,aE)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
aF=int64(*_i32(a,uint32(b)+92))
Fn11550(m,c,8433214,9,aF)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
aG=int64(*_i32(a,uint32(b)+64))
Fn11550(m,c,8694302,8,aG)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aH= *_i64(a,uint32(b)+16)
Fn11550(m,c,9115809,16,aH)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
aI= *_i64(a,uint32(b)+8)
Fn11550(m,c,9115960,15,aI)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
aJ= *_i64(a,uint32(b)+32)
Fn11550(m,c,9115826,16,aJ)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
aK= *_i64(a,uint32(b)+24)
Fn11550(m,c,9115976,15,aK)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:g= *_i32(a,uint32(k))
an= *_i32(a,uint32(g)+24)
if an!=0{goto s
}
Fn13804(m,g+8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(g)+16)=4
aM=int64(*_i32(a,uint32(b)+100))
*_i64(a,uint32(g)+8)=aM
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(f)
f:m.G0=b+112
return
c:x=0
Fn11503(m,v,w,x,x,u)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto f
g:n=1
Fn11502(m,n,3)
a=m.M
B=m.ExcPending
if B==0{u=l
v=n
w=l
goto c
}
a:return
h:d=0
goto m
i:ar= *_i64(a,uint32(j))
*_i64(a,uint32(b)+104)=ar
goto j
k:p=l0+80
goto l
n:as= *_i64(a,uint32(k))
y=as
goto o
p:q=Fn13254(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(d)+8))
if I==10{goto t
}
e=d
u:Fn13804(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(e)+8)=775
*_i32(a,uint32(e))=q
r=e
v:s=b+8
base.MemoryFill(m,s,int32(0),int32(88))
O= *_i32(a,uint32(b)+104)
P=Fn14077(m,b+100,O,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c=r
f=P
goto d
w:L=Fn11622(m,h,q)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L== -1{goto f
}
r=h+8
goto v
t:h= *_i32(a,uint32(d))
J= *_i32(a,uint32(h)+24)
if J!=0{goto w
}
e=h+8
goto u
q:t=0
R=Fn14077(m,b+100,base.I32_wrap_i64(z),t)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=t
f=R
goto d
r:V= *(*int32)(unsafe.Add(a,_consts[44]))
*(*int32)(unsafe.Add(a,_consts[45]))=V
goto b
s:aL=int64(*_i32(a,uint32(b)+100))
Fn11616(m,g,aL)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto e
goto e
}
func Fn5302(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,U,c,u,V,l,W,v,X,Y,w,x,Z,y,z,A int32
var B,aa,n,o,p,q,ab,C,r,i,ac,s,ad,ae,D,E int32
var af,ag,ah,F,ai,f,G,t,aj,ak,al,d,am,H,an,ao int32
var ap,I,aq,ar,as,g,at,au,J,K,av,L,N,aw,ax,ay int32
var O,b,az,aA,aB,e,P,aC,aD,aE,Q,aF,R,aG,aH,S int32
var aI int32
var aJ,j,aK,k,T,aL,aM int64
_,_,_,_,_=ag,am,an,ar,aC
h=0
U=m.G0
c=U-32
m.G0=c
u= *_i32(a,uint32(l0)+28)
if u&-2!=2{goto h
}
l=l0+48
W=int32(*_u8(a,uint32(l0)+56))
if W==4{goto i
}
v=1
X=Fn11526(m,l,c+24,v)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto e
}
n=l
o=v
p=h
q=9
f:Fn11503(m,q,o,0,p,n)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c:m.G0=c+32
return
d:j= *_i64(a,uint32(c)+24)
if j<=0{goto j
}
s=int32(*(*uint16)(unsafe.Add(a,_consts[46])))
if uint64(base.I64_extend_i32_u(s))<=uint64(j){goto k
}
ae= *(*int32)(unsafe.Add(a,_consts[47]))
if ae!=0{k=j
goto g
}
if s==0{k=j
goto g
}
D=0
l:E=Fn11441(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=27990508
ah= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(E))=ah
*(*int32)(unsafe.Add(a,_consts[47]))=E
F=D+1
ai=int32(*(*uint16)(unsafe.Add(a,_consts[46])))
if uint32(F)<uint32(ai){D=F
goto l
}
aK= *_i64(a,uint32(c)+24)
k=aK
g:f=l0- -64
if k!=14{goto m
}
G=0
n:if r!=0{goto o
}
t=i
p:aj=int32(*_u8(a,uint32(l0)+72))
if aj==4{goto q
}
g=0
at=Fn11607(m,f,g,g,g,g,g)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto r
}
aA= *_i32(a,uint32(c)+24)
aB=m.G0
e=aB-272
m.G0=e
*_i32(a,uint32(e)+136)=3923
base.MemoryFill(m,e+140,int32(255),int32(128))
if t&1!=0{goto s
}
P=134217732
t: *_i32(a,uint32(e)+268)=P
aC=Fn14121(m,aA,e+136,e)
a=m.M
aD= *_i32(a,uint32(e))
m.G0=e+272
if aD== -1{goto u
}
aM= *_i64(a,uint32(c)+24)
R=Fn13303(m,27990432,aM,f)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=int32(*_u8(a,uint32(R)+9))
if aH!=0{goto v
}
w: *_i32(a,uint32(l1)+8)=3
goto c
x:C=0
r=C
i=base.B2i32(B!=C)
goto d
y:r=base.B2i32(z==0)
i=int32(base.Ui32(int32(65536))>>(uint(y<<3&248)%32))
goto d
h:Fn11502(m,2,3)
a=m.M
V=m.ExcPending
if V==0{n=h
o=h
p=h
q=1
goto f
}
a:return
e:if u==2{goto z
}
x=3
Z=int32(*_u8(a,uint32(l0)+88))
y=Z-1
z=y&255
if uint32(z)<uint32(x){goto y
}
A=l0+80
B=Fn11523(m,A,3)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if B!=2{goto x
}
n=A
o=3
p=x
q=9
goto f
i:aJ= *_i64(a,uint32(l))
*_i64(a,uint32(c)+24)=aJ
goto e
z:w=1
r=w
i=w
goto d
j:Fn11511(m,1,9426023,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
k: *_i32(a,uint32(c)+16)=s
Fn11511(m,1,9099411,c+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto c
m:G=i
goto n
o:t=G
goto p
q:T= *_i64(a,uint32(f))
if 2<=uint64(T){goto A
}
al=m.G0
d=al-272
m.G0=d
*_i32(a,uint32(d)+136)=base.I32_wrap_i64(T)
am=Fn14123(m,d+140)
a=m.M
if t&1!=0{goto B
}
H=134217732
C: *_i32(a,uint32(d)+268)=H
an=Fn14121(m,base.I32_wrap_i64(k),d+136,d)
a=m.M
ao= *_i32(a,uint32(d))
m.G0=d+272
if ao== -1{goto D
}
aL= *_i64(a,uint32(c)+24)
ar=Fn13303(m,27990432,aL,f)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto c
A:Fn11511(m,2,8751253,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto c
B:H=402653188
goto C
D:ap= *(*int32)(unsafe.Add(a,_consts[44]))
*(*int32)(unsafe.Add(a,_consts[45]))=ap
I=0
Fn10898(m,I,2,8803612,I)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
r: *(*int32)(unsafe.Add(a,_consts[45]))=28
J=int32(*_u8(a,uint32(f)+8))
if J==10{goto E
}
L=f
N=J
F:switch N&255-2{case 0:goto G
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
default:O=8793884
}
V:b=O
b: *_i32(a,uint32(c))=b
Fn11510(m,2,8752296,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto c
T:O=8787396
goto V
H:b=8879606
goto b
G:b=8905609
goto b
O:base.Wasm_trap_unreachable()
for{}
U:b=8524527
goto b
S:b=9023364
goto b
R:b=9017202
goto b
L:b=8423666
goto b
Q:b=8952703
goto b
P:b=8952984
goto b
N:b=8987399
goto b
K:b=8850815
goto b
J:b=8524692
goto b
I:b=8482294
goto b
M:aw= *_i32(a,uint32(L))
ax= *_i32(a,uint32(aw)+16)
ay= *_i32(a,uint32(ax)+4)
b=ay+20
goto b
E:K= *_i32(a,uint32(f))
av=int32(*_u8(a,uint32(K)+16))
L=K+8
N=av
goto F
s:P=402653188
goto t
u:aE= *(*int32)(unsafe.Add(a,_consts[44]))
*(*int32)(unsafe.Add(a,_consts[45]))=aE
Q=0
Fn10898(m,Q,2,8803612,Q)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
v:S= *_i32(a,uint32(R))
aI= *_i32(a,uint32(S))
*_i32(a,uint32(S))=aI+1
goto w
}
func Fn5309(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,S,b,h,x,T,y,l,U,V,i,n,W,z,X,Y int32
var o,Z,A,aa,ab,p,q,r,B,C,D,E,ac,f,ad,ae int32
var af,ag,ah,d,ai,c,s,aj,ak,F,e,al,am,an,ao,G int32
var j,H,I,J,K,ap,aq,ar,as,L,N,t,at,u int32
var O,au,av,v,w,P,aw,Q,R,g,ax,ay,az,aA,aB,aC int64
k=0
O=0
S=m.G0
b=S-224
m.G0=b
*_i64(a,uint32(b)+216)=O
*_i64(a,uint32(b)+208)=O
h= *_i32(a,uint32(l0)+28)
if uint32(h-5)<=4294967291{goto g
}
y=l0+48
l=9
U=int32(*_u8(a,uint32(l0)+56))
if U!=7{goto h
}
V= *_i32(a,uint32(y))
if h==1{f=k
goto b
}
i=l0- -64
if uint32(h)<3{f=i
goto b
}
n=l0+80
W=int32(*_u8(a,uint32(l0)+88))
if W==4{goto i
}
z=3
X=Fn11526(m,n,b+216,z)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{p=n
q=z
r=l
goto d
}
j:if h!=4{f=i
goto b
}
o=l0+96
Z=int32(*_u8(a,uint32(l0)+104))
if Z==4{goto k
}
A=4
aa=Fn11526(m,o,b+208,A)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{f=i
goto b
}
p=o
q=A
r=l
d:B=p
C=q
D=r
E=0
l:Fn11503(m,D,C,0,E,B)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c:m.G0=b+224
return
b:ad=Fn5307(m,V,b+80,1,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto m
}
v= *_i64(a,uint32(b)+216)
if v<0{goto n
}
w= *_i64(a,uint32(b)+208)
if 1000000000<=uint64(w){goto o
}
if v|w==0{goto p
}
*(*int32)(unsafe.Add(a,_consts[44]))=0
*_u32(a,uint32(b)+24)=uint32(w)
*_i64(a,uint32(b)+16)=v
d=b+32
ai=m.G0
c=ai-48
m.G0=c
s=b+16
if s!=0{goto q
}
F= -1
r:e=Fn14130(m,b+80,F)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if d==0{goto e
}
if e<=0{goto e
}
*_i32(a,uint32(c)+44)=0
g=0
*_i64(a,uint32(c)+36)=g
*_i64(a,uint32(c)+28)=g
*_i64(a,uint32(c)+20)=g
*_i64(a,uint32(c)+12)=g
*_i64(a,uint32(c)+4)=g
*_i32(a,uint32(c))=e
am=Fn14000(m)
a=m.M
*_i32(a,uint32(c)+12)=am
an=Fn14085(m)
a=m.M
*_i32(a,uint32(c)+16)=an
if e==17{goto s
}
t:ax= *_i64(a,uint32(c)+40)
*_i64(a,uint32(d)+40)=ax
ay= *_i64(a,uint32(c)+32)
*_i64(a,uint32(d)+32)=ay
az= *_i64(a,uint32(c)+24)
*_i64(a,uint32(d)+24)=az
aA= *_i64(a,uint32(c)+16)
*_i64(a,uint32(d)+16)=aA
aB= *_i64(a,uint32(c)+8)
*_i64(a,uint32(d)+8)=aB
aC= *_i64(a,uint32(c))
*_i64(a,uint32(d))=aC
e:m.G0=c+48
if e== -1{goto u
}
L= *_i32(a,uint32(b)+32)
if L!=0{goto v
}
N=e
w:if e!=0{goto x
}
t=N
y:Fn5293(m,t,b+32,f)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i64(a,uint32(l1))=base.I64_extend_i32_s(t)
u=4
f: *_i32(a,uint32(l1)+8)=u
goto c
g:x=1
Fn11502(m,x,4)
a=m.M
T=m.ExcPending
if T==0{p=k
q=k
r=x
goto d
}
a:return
h:B=y
C=1
D=l
E=6
goto l
i:au= *_i64(a,uint32(n))
*_i64(a,uint32(b)+216)=au
goto j
k:av= *_i64(a,uint32(o))
*_i64(a,uint32(b)+208)=av
f=i
goto b
m: *_i32(a,uint32(l1)+8)=2
goto c
n:Fn11511(m,3,9434711,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto c
o:Fn11511(m,4,9362763,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto c
p:Fn13880(m,9435346,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto c
q:P=2147483647
aj= *_i32(a,uint32(s)+8)
ak=base.I32_div_s(aj,int32(1000000))
aw= *_i64(a,uint32(s))
Q=base.I64_extend_i32_s(ak)+aw*1000
if P<=Q{goto z
}
R=Q
A:F=base.I32_wrap_i64(R)
goto r
z:R=P
goto A
s:Fn14080(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto t
u:G=2
j= *(*int32)(unsafe.Add(a,_consts[44]))
if j==6{u=G
goto f
}
*(*int32)(unsafe.Add(a,_consts[45]))=j
H= *(*int32)(unsafe.Add(a,_consts[48]))
if H==0{goto B
}
J=H
C:if uint32(j)<=76{goto D
}
K=0
E:ap=int32(*_u16(a,uint32(K<<1)+uint32(_consts[49])))
aq= *_i32(a,uint32(J)+20)
ar=Fn37851(m,ap+26781896,aq)
a=m.M
*_i32(a,uint32(b))=ar
Fn10898(m,0,2,8635152,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
u=G
goto f
B:I=28255024
*(*int32)(unsafe.Add(a,_consts[48]))=I
J=I
goto C
D:K=j
goto E
v:N=L
goto w
x:t=e
goto y
}
func Fn5554(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,O,p,q,P,Q,R,e,S,r,s,T,U,V,f,W int32
var t,b,X,u,v,Y,Z,aa,g,ab,w,x,ac,ad,ae,h int32
var af,ag,y,z,ah,ai,aj,i,ak,A,B,al,am,an,j,ao int32
var ap,C,D,aq,ar,as,k,at,E,F,au,av,aw,l,ax,G int32
var H,d,ay,I,J,az,aA,aB,n,aC,K,L,aD,aE,aF,o int32
var aG,N int32
c= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(c)+28)
if O==0{goto b
}
p= *_i32(a,uint32(c)+40)
if p!=0{goto g
}
h:r= *_i32(a,uint32(c)+44)
if r==0{goto b
}
s= *_i32(a,uint32(l1))
T= *_i32(a,uint32(l1)+4)
if s==T{goto i
}
f=s
j: *_i32(a,uint32(f)+8)=776
*_i32(a,uint32(f))=r
W= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=W+16
b:t= *_i32(a,uint32(c)+20)
if t!=0{goto k
}
l:H= *_i32(a,uint32(c)+24)
if H!=0{goto m
}
n:return
g:q= *_i32(a,uint32(l1))
P= *_i32(a,uint32(l1)+4)
if q==P{goto o
}
e=q
p: *_i32(a,uint32(e)+8)=776
*_i32(a,uint32(e))=p
S= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=S+16
goto h
o:Fn13218(m,l1)
a=m.M
Q=m.ExcPending
if Q==0{R= *_i32(a,uint32(l1))
e=R
goto p
}
a:return
i:Fn13218(m,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1))
f=V
goto j
k:b=t
q:X= *_i32(a,uint32(b)+12)
if X==0{goto c
}
u= *_i32(a,uint32(b)+24)
if u!=0{goto r
}
s:w= *_i32(a,uint32(b)+28)
if w==0{goto c
}
x= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(l1)+4)
if x==ac{goto t
}
h=x
u: *_i32(a,uint32(h)+8)=776
*_i32(a,uint32(h))=w
af= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=af+16
c:ag= *_i32(a,uint32(b)+32)
if ag==0{goto d
}
y= *_i32(a,uint32(b)+44)
if y!=0{goto v
}
w:A= *_i32(a,uint32(b)+48)
if A==0{goto d
}
B= *_i32(a,uint32(l1))
al= *_i32(a,uint32(l1)+4)
if B==al{goto x
}
j=B
y: *_i32(a,uint32(j)+8)=776
*_i32(a,uint32(j))=A
ao= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ao+16
d:ap= *_i32(a,uint32(b)+52)
if ap==0{goto e
}
C= *_i32(a,uint32(b)+64)
if C!=0{goto z
}
A:E= *_i32(a,uint32(b)+68)
if E==0{goto e
}
F= *_i32(a,uint32(l1))
au= *_i32(a,uint32(l1)+4)
if F==au{goto B
}
l=F
C: *_i32(a,uint32(l)+8)=776
*_i32(a,uint32(l))=E
ax= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ax+16
e:G= *_i32(a,uint32(b))
if G!=0{b=G
goto q
}
goto l
r:v= *_i32(a,uint32(l1))
Y= *_i32(a,uint32(l1)+4)
if v==Y{goto D
}
g=v
E: *_i32(a,uint32(g)+8)=776
*_i32(a,uint32(g))=u
ab= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ab+16
goto s
D:Fn13218(m,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l1))
g=aa
goto E
t:Fn13218(m,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l1))
h=ae
goto u
v:z= *_i32(a,uint32(l1))
ah= *_i32(a,uint32(l1)+4)
if z==ah{goto F
}
i=z
G: *_i32(a,uint32(i)+8)=776
*_i32(a,uint32(i))=y
ak= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ak+16
goto w
F:Fn13218(m,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l1))
i=aj
goto G
x:Fn13218(m,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l1))
j=an
goto y
z:D= *_i32(a,uint32(l1))
aq= *_i32(a,uint32(l1)+4)
if D==aq{goto H
}
k=D
I: *_i32(a,uint32(k)+8)=776
*_i32(a,uint32(k))=C
at= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=at+16
goto A
H:Fn13218(m,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l1))
k=as
goto I
B:Fn13218(m,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l1))
l=aw
goto C
m:d=H
J:ay= *_i32(a,uint32(d)+8)
if ay==0{goto f
}
I= *_i32(a,uint32(d)+20)
if I!=0{goto K
}
L:K= *_i32(a,uint32(d)+24)
if K==0{goto f
}
L= *_i32(a,uint32(l1))
aD= *_i32(a,uint32(l1)+4)
if L==aD{goto M
}
o=L
N: *_i32(a,uint32(o)+8)=776
*_i32(a,uint32(o))=K
aG= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aG+16
f:N= *_i32(a,uint32(d))
if N!=0{d=N
goto J
}
goto n
K:J= *_i32(a,uint32(l1))
az= *_i32(a,uint32(l1)+4)
if J==az{goto O
}
n=J
P: *_i32(a,uint32(n)+8)=776
*_i32(a,uint32(n))=I
aC= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aC+16
goto L
O:Fn13218(m,l1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l1))
n=aB
goto P
M:Fn13218(m,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l1))
o=aF
goto N
}
func Fn5820(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,k,E,F,G,b,c,H,n,o,p,I,q,r,J,K int32
var s,t,u,h,i,L,v,w,g,l,N,O,P,Q,R,x int32
var y,j,z,A,B,e,f,S,C,D,T int32
_=L
d= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l1))
switch k-1{case 0:goto j
case 1:goto k
default:}
d:b=d
b:c=int32(*_u8(a,uint32(b)))
if uint32(c)<=91{goto l
}
if 236<uint32(c){goto m
}
if 193<uint32(c){goto n
}
if c==92{goto o
}
if base.I32_extend8_s(c)<0{goto a
}
e:b=b+1
goto b
k:F=int32(*_u8(a,uint32(d)))
if F!=46{goto d
}
G=int32(*_u8(a,uint32(d)+1))
if G!=46{goto d
}
*_i32(a,uint32(l2))=8989741
return 3
j:E=int32(*_u8(a,uint32(d)))
if E!=46{goto d
}
*_i32(a,uint32(l2))=8989713
return 4
p: *_i32(a,uint32(l2))=8660619
return 7
a:goto p
h:D=C+b
T=int32(*_i8(a,uint32(D)+1))
if-64<=T{goto a
}
b=D+2
goto b
f:S=int32(*_i8(a,uint32(b)+2))
if-64<=S{goto a
}
C=2
goto h
g:C=1
goto h
c: *_i32(a,uint32(l2))=f
return e
q:x=4
y=8989713
j=int32(*_u8(a,uint32(b)+2))
if j==0{e=x
f=y
goto c
}
if uint32(j)<46{b=g
goto b
}
if j!=46{goto r
}
z=3
A=8989741
B=int32(*_u8(a,uint32(b)+3))
if B==47{e=z
f=A
goto c
}
if B!=0{b=g
goto b
}
e=z
f=A
goto c
s:R=int32(*_i8(a,uint32(b)+1))
if-64<=R{goto a
}
goto f
t:Q=int32(*_u8(a,uint32(b)+1))
if 48<=uint32((Q+112)&255){goto a
}
goto f
u:P=int32(*_i8(a,uint32(b)+1))
if-96<=P{goto a
}
goto g
i:O=int32(*_i8(a,uint32(b)+1))
if-64<=O{goto a
}
goto g
v:N=int32(*_i8(a,uint32(b)+1))
if-64<=N{goto a
}
b=b+2
goto b
w:g=b+1
l=int32(*_u8(a,uint32(b)+1))
if uint32(l)<46{b=g
goto b
}
if l==46{goto q
}
if 48<=uint32(l){b=g
goto b
}
*_i32(a,uint32(l2))=8829350
return 2
x:K=int32(*_u8(a,uint32(d)))
if K==47{goto y
}
h=d
i=k
z:L=base.B2i32(h^-1+(b+1)==i)
if h^-1+(b+1)==i{goto A
}
v=8660619
B: *_i32(a,uint32(l2))=v
if h^-1+(b+1)==i{goto C
}
w=7
D:return w
m:if uint32(c)<=240{goto E
}
if uint32(c)<244{goto s
}
q=7
r=8660619
if c!=244{e=q
f=r
goto c
}
J=int32(*_i8(a,uint32(b)+1))
if-112<=J{e=q
f=r
goto c
}
goto f
n:if uint32(c)<224{goto v
}
if c!=224{goto i
}
I=int32(*_u8(a,uint32(b)+1))
if I&224!=160{goto a
}
goto g
l:if uint32(c)<=41{goto F
}
if uint32(c)<=47{goto G
}
if c!=63{goto e
}
H=int32(*_u8(a,uint32(d)))
if H==47{goto H
}
o=d
I: *_i32(a,uint32(l1))=o^ -1+(b+1)
p=0
*_i32(a,uint32(l2))=p
return p
F:if uint32(c)<=12{goto J
}
if uint32(c)<26{goto a
}
goto e
J:if c==0{goto x
}
goto a
G:switch c-42{case 0:e=6
f=8682449
goto c
default:goto e
case 5:goto w
}
H:n=d+1
*_i32(a,uint32(l0))=n
o=n
goto I
o: *_i32(a,uint32(l2))=8829299
return 5
E:switch c-237{case 0:goto u
default:goto i
case 3:goto t
}
y:s=1
t=k-s
*_i32(a,uint32(l1))=t
u=d+s
*_i32(a,uint32(l0))=u
h=u
i=t
goto z
A:v=0
goto B
C:w=1
goto D
r:if 48<=uint32(j){b=g
goto b
}
e=x
f=y
goto c
}
func Fn6171(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,T,c,U,V,b,W,X,Y,Z,aa,ab,ac,d,x,ad int32
var y,ae,o,af,z,ag,ah,A,B,C,D,ai,aj,ak,p,e int32
var i,al,E,am,F,an,ao,ap,q,G,aq,ar,as,at,H,au int32
var av,aw,j,ax,I,J,r,f,s,h,K,t,L,N,k,l int32
var O,P,ay,az,aA,u,aB,aC,g,aD,aE,Q,aF,v,aG,R int32
var aH int32
var S,aI,n int64
_,_=X,av
w=0
T=m.G0
c=T-16
m.G0=c
*_i32(a,uint32(c)+8)=w
U=int32(*_u8(a,uint32(l0)+24))
if U==8{goto h
}
i:W= *(*int32)(unsafe.Add(a,_consts[50]))
X=Fn11970(m,W,8421528,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
j: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
k:ac=m.G0
d=ac-16
m.G0=d
*_i64(a,uint32(d)+8)=0
x=1
ad= *_i32(a,uint32(l0)+28)
if ad!=x{goto l
}
o=l0+48
af=int32(*_u8(a,uint32(l0)+56))
if af==4{goto m
}
z=1
ag=Fn11526(m,o,d+8,z)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto n
}
A=z
B=o
C=9
o:D=0
Fn11503(m,C,A,D,D,B)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
p= -1
d:m.G0=d+16
if p== -1{goto p
}
e= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(c))
al=int32(*_u8(a,uint32(b)+148))
if al&2!=0{goto q
}
aq=Fn6489(m,b,i,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<=aq{goto e
}
Fn11415(m,i)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:Z=Fn6590(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if 0<=Z{goto k
}
Fn6055(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto j
h:V= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(V-8))
if b!=0{goto r
}
goto i
a:return
f:if 2147483647<uint64(n){p= -1
goto d
}
*_u32(a,uint32(c+8))=uint32(n)
*_i64(a,uint32(d))=n
aj=Fn6514(m,b,0,c,9196863,9106488,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(c+4))=aj
p=0
goto d
n:aI= *_i64(a,uint32(d)+8)
n=aI
goto f
l:y=1
Fn11502(m,y,y)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
A=0
B=w
C=x
goto o
m:S= *_i64(a,uint32(o))
*_i64(a,uint32(d)+8)=S
n=S
goto f
p: *_i32(a,uint32(l1)+8)=2
goto b
e:Fn11415(m,i)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
H=int32(*_u16(a,uint32(b)+148))
if H==0{goto s
}
if H&2!=0{goto g
}
j=Fn6501(m,b,c+12)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if j!=0{goto t
}
u: *_i32(a,uint32(l1)+8)=2
goto b
q:E= *_i32(a,uint32(b)+164)
if E!=0{goto v
}
w:Fn13748(m,b+164,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+164)
ap= *_i32(a,uint32(b)+168)
q=ap
G=ao
x:if e!=0{goto y
}
z: *_i32(a,uint32(b)+168)=e+q
goto e
v:am= *_i32(a,uint32(b)+172)
F= *_i32(a,uint32(b)+168)
if uint32(e)<uint32(am-F){q=F
G=E
goto x
}
goto w
y:base.MemoryCopy(m,q+G,i,e)
goto z
s:au= *_i32(a,uint32(c)+8)
av=Fn6548(m,l0,l1,b,0,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
g:aA= *_i32(a,uint32(c)+8)
u=Fn6595(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(u)+8)=aA
*_i32(a,uint32(u))=4599
aC=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(u)+4)=uint8(aC)
g= *_i32(a,uint32(l0)+16)
aD=int32(*_u8(a,uint32(l0)+24))
if aD!=10{goto A
}
v= *_i32(a,uint32(g)+8)
aG= *_i32(a,uint32(g)+12)
R= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l1)+8)=R
*_i32(a,uint32(l1)+4)=aG
*_i32(a,uint32(l1))=v
if R&65280==0{goto b
}
aH= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aH+1
goto b
t:I=9314852
J=int32(*_u8(a,uint32(j)))
if J==0{goto B
}
r=j+1
f=I
s=6
h=J
C:K=int32(*_u8(a,uint32(f)))
if h!=K{k=f
l=h
goto c
}
if K==0{k=f
l=h
goto c
}
if s==0{k=f
l=h
goto c
}
t=1
L=f+t
N=int32(*_u8(a,uint32(r)))
if N!=0{r=r+t
f=L
s=s-t
h=N
goto C
}
k=L
l=0
c:O=k
P=l
D:ay=int32(*_u8(a,uint32(O)))
Fn11415(m,j)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if P-ay==0{goto g
}
goto u
B:O=I
P=0
goto D
A:aE= *_i32(a,uint32(l0)+20)
Q= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=Q
*_i32(a,uint32(l1)+4)=aE
*_i32(a,uint32(l1))=g
if Q&65280==0{goto b
}
aF= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aF+1
goto b
}
func Fn6444(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,ac,b,g,ad,j,ae,af,A,B,ag,k,l,ah,ai,C int32
var D,aj,n,o,E,F,G,ak,al,i,p,H,I,J,am,an int32
var e,q,r,ao,K,ap,aq,s,L,N,O,ar,as,h,t,at int32
var P,au,av,Q,R,c,f,S,aw,T,ax,ay,az,aA,aB,aC int32
var aD,aE,aF,aG,U,aH,aI,aJ,u,v,V,W,w,x,y,X int32
var Y,Z,aa,aK,z int32
var ab,aL,aM,aN,aO,aP,aQ,aR int64
d=0
ac=m.G0
b=ac-32
m.G0=b
*_i64(a,uint32(b)+24)= -1
ab=0
*_i64(a,uint32(b)+16)=ab
*_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b))=ab
g= *_i32(a,uint32(l0)+28)
if uint32(g-8)<=4294967289{goto n
}
j=l0+48
ae=int32(*_u8(a,uint32(l0)+56))
if ae==6{goto o
}
A=1
B=Fn11520(m,j,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if B==0{V=j
W=A
goto d
}
k=B
p:l=l0- -64
ah=int32(*_u8(a,uint32(l0)+72))
if ah==6{goto q
}
C=2
D=Fn11520(m,l,C)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if D==0{V=l
W=C
goto d
}
n=D
r:if g==2{goto e
}
o=l0+80
E=int32(*_u8(a,uint32(l0)+88))
if E!=6{goto s
}
al= *_i32(a,uint32(o))
i=al
f:if uint32(g)<4{goto t
}
p=l0+96
H=int32(*_u8(a,uint32(l0)+104))
if H!=6{goto u
}
an= *_i32(a,uint32(p))
e=an
g:q=0
if g==4{c=q
f=e
goto b
}
r=l0+112
ao=int32(*_u8(a,uint32(l0)+120))
if ao==4{goto v
}
K=5
ap=Fn11526(m,r,b+24,K)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{Q=r
R=K
goto w
}
x:if uint32(g)<6{c=q
f=e
goto b
}
s=l0+128
L=int32(*_u8(a,uint32(l0)+136))
if L!=6{goto y
}
as= *_i32(a,uint32(s))
h=as
h:if g!=7{c=h
f=e
goto b
}
t=l0+144
at=int32(*_u8(a,uint32(l0)+152))
if at==4{goto z
}
P=7
au=Fn11526(m,t,b+16,P)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{c=h
f=e
goto b
}
Q=t
R=P
w:w=Q
x=R
y=0
i:X=w
Y=y
Z=x
aa=9
A:Fn11503(m,aa,Z,0,Y,X)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
z= -1
j:m.G0=b+32
return z
n:Fn11502(m,2,7)
a=m.M
ad=m.ExcPending
if ad==0{X=d
Y=d
Z=d
aa=1
goto A
}
a:return 0
d:w=V
x=W
y=4
goto i
o:af= *_i32(a,uint32(j))
k=af
goto p
q:ai= *_i32(a,uint32(l))
n=ai
goto r
c:w=u
x=v
y=5
goto i
k:aI= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=aI
aJ= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=aJ
z=0
goto j
l:Fn6524(m,b,U)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto k
e:Fn6483(m,b,2,9282366,8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn6526(m,b,k,l1,l4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
U=n
goto l
s:if E==1{i=d
goto f
}
F=3
G=Fn11520(m,o,F)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if G!=0{i=G
goto f
}
u=o
v=F
goto c
b:if i==0{goto e
}
if f!=0{goto B
}
C:S=0
Fn10898(m,S,2,8537239,S)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
z= -1
goto j
t:c=0
f=d
goto b
u:if H==1{e=d
goto g
}
I=4
J=Fn11520(m,p,I)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if J==0{u=p
v=I
goto c
}
e=J
goto g
v:aL= *_i64(a,uint32(r))
*_i64(a,uint32(b)+24)=aL
goto x
y:if L==1{h=q
goto h
}
N=6
O=Fn11520(m,s,N)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if O==0{u=s
v=N
goto c
}
h=O
goto h
z:aM= *_i64(a,uint32(t))
*_i64(a,uint32(b)+16)=aM
c=h
f=e
goto b
D:aO= *_i64(a,uint32(b)+16)
if c!=0{goto E
}
T=5
F:Fn6483(m,b,base.B2i32(aO!=0)+T,9282366,8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn6526(m,b,k,l1,l4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn6524(m,b,n)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aP= *_i64(a,uint32(b)+16)
if aP!=0{goto G
}
m:Fn6524(m,b,i)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn6524(m,b,f)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aR= *_i64(a,uint32(b)+24)
Fn6521(m,b,aR)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if c!=0{U=c
goto l
}
goto k
B:aN= *_i64(a,uint32(b)+24)
if 0<=aN{goto D
}
goto C
E:T=6
goto F
G:Fn6484(m,b,9303279,4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aQ= *_i64(a,uint32(b)+16)
Fn6521(m,b,aQ)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto m
goto m
}
func Fn6560(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,b,A,B,C,D,E,F,G,H,I,r,J,s,K,L int32
var N,d,t,O,u,P,Q,R,c,S,T,U,V,i,W,f int32
var X,Y,Z,aa,ab,g,e,v,ac,w,ad,ae,j,af,h,ag int32
var ah,ai,aj,ak,k,al,x,am,y,an,ao,n,ap,o,aq,p int32
var ar,l,as,at,au,av,aw,q int32
var ax,ay,az int64
_=au
z=m.G0
b=z-32
m.G0=b
A=Fn6499(m,l1,b+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<0{goto e
}
C=Fn13254(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=C
ax=int64(*_i32(a,uint32(b)+12))
E=Fn6554(m,l1,ax,0,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto k
}
l:I=int32(*_u8(a,uint32(b)+25))
if I==0{goto e
}
r= *_i32(a,uint32(b)+16)
J= *_i32(a,uint32(r))
s=J-1
*_i32(a,uint32(r))=s
if s!=0{goto e
}
K= *_i32(a,uint32(b)+16)
Fn13802(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e:N=int32(*_u16(a,uint32(l1)+148))
if N!=0{goto m
}
*_i32(a,uint32(l0)+8)=2
n:q= -1
g:m.G0=b+32
return q
m:Fn11567(m,l2,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto n
o:d= *_i32(a,uint32(l1)+140)
if d==0{goto b
}
t= *_i32(a,uint32(d)+4)
if t&64!=0{goto b
}
O= *_i32(a,uint32(d))
u=O-1
*_i32(a,uint32(d))=u
if u!=0{goto b
}
if t&128!=0{goto p
}
Fn11415(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:Q= *_i32(a,uint32(b)+16)
R=Fn13251(m,Q,8740291,17)
a=m.M
if R!=0{goto q
}
V= *_i32(a,uint32(b)+16)
i=Fn13251(m,V,8654641,6)
a=m.M
if i!=0{goto r
}
ab= *(*int32)(unsafe.Add(a,_consts[51]))
g=ab
c: *_i32(a,uint32(l1)+140)=g
e= *_i32(a,uint32(l1)+144)
if e==0{goto d
}
v= *_i32(a,uint32(e)+4)
if v&64!=0{goto d
}
ac= *_i32(a,uint32(e))
w=ac-1
*_i32(a,uint32(e))=w
if w!=0{goto d
}
if v&128!=0{goto s
}
Fn11415(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d:ae= *_i32(a,uint32(b)+16)
j=Fn13251(m,ae,8742621,7)
a=m.M
if j!=0{goto t
}
ak= *(*int32)(unsafe.Add(a,_consts[51]))
k=ak
f: *_i32(a,uint32(l1)+144)=k
al=int32(*_u8(a,uint32(b)+25))
if al==0{goto h
}
x= *_i32(a,uint32(b)+16)
am= *_i32(a,uint32(x))
y=am-1
*_i32(a,uint32(x))=y
if y!=0{goto h
}
an= *_i32(a,uint32(b)+16)
Fn13802(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h:if l3== -559038242{goto u
}
o= *_i32(a,uint32(l1)+144)
*_i32(a,uint32(b)+16)=o
aq=int32(*_u8(a,uint32(o)+4))
if aq&64==0{p=o
goto i
}
l=6
j: *_i32(a,uint32(b)+24)=l
as=int32(*_u16(a,uint32(l1)+148))
if as==0{goto v
}
at= *_i32(a,uint32(l2))
au=Fn13301(m,at,b+16)
a=m.M
av=m.ExcPending
if av==0{q=0
goto g
}
a:return 0
k:G=Fn6561(m,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto o
}
goto l
p:Fn38023(m,d)
a=m.M
goto b
q:c=Fn11437(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(c)+16)=9
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
T=0
*_u8(a,uint32(c)+29)=uint8(T)
ay= *(*int64)(unsafe.Add(a,_consts[52]))
*_i64(a,uint32(c)+20)=ay
U=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
*_u8(a,uint32(c)+28)=uint8(U)
g=c
goto c
r:W=int32(*_u8(a,uint32(i)+8))
if W==6{goto w
}
Z=Fn13655(m,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
g=Z
goto c
w:f= *_i32(a,uint32(i))
X=int32(*_u8(a,uint32(f)+4))
if X&64!=0{g=f
goto c
}
Y= *_i32(a,uint32(f))
*_i32(a,uint32(f))=Y+1
g=f
goto c
s:Fn38023(m,e)
a=m.M
goto d
t:af=int32(*_u8(a,uint32(j)+8))
if af==6{goto x
}
ai=Fn13655(m,j)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
k=ai
goto f
x:h= *_i32(a,uint32(j))
ag=int32(*_u8(a,uint32(h)+4))
if ag&64!=0{k=h
goto f
}
ah= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ah+1
k=h
goto f
i:ar= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ar+1
l=262
goto j
u:n= *_i32(a,uint32(l1)+140)
*_i32(a,uint32(b)+16)=n
ap=int32(*_u8(a,uint32(n)+4))
if ap&64==0{p=n
goto i
}
l=6
goto j
v: *_i32(a,uint32(l0)+8)=l
az= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0))=az
q=0
goto g
}
func Fn6629(m*base.Module,l0 int32)int32{a:=m.M
var aI,aJ,h,b,O,aK,aL,aM,s,d,aN,t,P,aO,aP,aQ int32
var c,e,aR,aS,Q,u,R,v,k,aT,S,i,T,f,aU,U int32
var V,l,W,w,x,aV,aW,X,n,Y,aX,y,Z,aa,ab,ac int32
var z,aY,ad,aZ,ae,o,af,A,B,a0,a1,ag,p,ah,a2,C int32
var ai,aj,ak,al,D,a3,am,a4,an,ao,E,ap,F,G,a5,aq int32
var q,ar,as,H,a6,a7,I,at,au,J,a8,av,a9,g,ba,aw int32
var bb,ax,bc,K,ay,L,bd,be,bf,az,bg,bh,bi,bj,bk,bl int32
var aA,bm,bn,bo,aB,bp,aC,bq,br,bs,bt,bu,bv,bw,bx,r int32
var by,aD,bz,bA,bB,bC,bD,aE,bE,bF,aF,bG,aG,bH,aH,bI int32
var bJ,j int32
var bK,N,bL int64
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto i
}
h=m.G0
b=h+ -64
m.G0=b
O= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+60)=O
if O==0{goto j
}
bK=Fn13411(m,8969165,23)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if bK!=0{goto k
}
bI=Fn7353(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
j=bI
c:m.G0=b- -64
return j
i:base.Wasm_trap_unreachable()
for{}
j:aK=Fn7353(m)
a=m.M
aL=m.ExcPending
if aL==0{j=aK
goto c
}
a:return 0
k:s=2
l:d=Fn7353(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
t= *_i32(a,uint32(d)+16)
P= *_i32(a,uint32(b)+60)
aO= *_i32(a,uint32(P))
aP= *_i32(a,uint32(aO)+136)
aQ= *_i32(a,uint32(aP)+16)
c=t+aQ
e=Fn11462(m,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(P))
Q= *_i32(a,uint32(aS)+136)
u= *_i32(a,uint32(Q)+16)
if u!=0{goto m
}
n:R=d+20
if t!=0{goto o
}
p:v=0
if c<=v{i=v
goto f
}
k=v
q:aT=int32(*_u8(a,uint32(e+k)))
if aT==123{i=k
goto f
}
S=k+1
if c!=S{k=S
goto q
}
r:if c<=0{goto s
}
V=0
if c!=1{goto t
}
ac=e
z=V
u:aY=int32(*_u8(a,uint32(ac)))
ad=8
aZ=int32(*_u16(a,uint32((aY^int32(uint32(z&65280)>>(uint(ad)%32)))<<1)+uint32(_consts[54])))
g=aZ^z<<(uint(ad)%32)
b:N=Fn13411(m,8929809,22)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if 2147483648<=N{goto v
}
if N<=0{goto w
}
K=base.I32_wrap_i64(N)
g: *_i32(a,uint32(h+-16))=K
ay=2
*_i32(a,uint32(h+-20))=ay
*_i32(a,uint32(h+-24))=9175169
*_i32(a,uint32(h+-28))=ay
*_i32(a,uint32(h+-32))=9174092
L=0
*_i32(a,uint32(b)+28)=L
*_i32(a,uint32(b)+24)=9844351
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=e
bd=Fn6514(m,L,L,h+-8,9194927,8997796,h+-48)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn11415(m,e)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
az= *_i32(a,uint32(b)+60)
bg=0
*_u16(a,uint32(az)+16)=uint16(bg)
bh= *_i32(a,uint32(b)+56)
bi=Fn6974(m,az,base.I32_extend16_s(g&16383),bh,bd)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if 0<=bi{goto x
}
y:aA=0
Fn10898(m,aA,8,8953885,aA)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(b)+56)
Fn11415(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
aB= *_i32(a,uint32(d)+4)
if aB&64!=0{goto h
}
bp= *_i32(a,uint32(d))
aC=bp-1
*_i32(a,uint32(d))=aC
if aC!=0{goto h
}
if aB&128!=0{goto z
}
Fn11415(m,d)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
h:bt=Fn7353(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
j=bt
goto c
A:j=0
goto c
m:base.MemoryCopy(m,e,Q+20,u)
goto n
o:base.MemoryCopy(m,e+u,R,t)
goto p
B:if f<=0{goto C
}
an=e+i
ao=0
if f!=1{goto D
}
au=an
J=ao
E:a8=int32(*_u8(a,uint32(au)+1))
av=8
a9=int32(*_u16(a,uint32((a8^int32(uint32(J&65280)>>(uint(av)%32)))<<1)+uint32(_consts[54])))
g=a9^J<<(uint(av)%32)
goto b
d:if c<=0{goto F
}
ae=0
if c!=1{goto G
}
al=e
D=ae
H:a3=int32(*_u8(a,uint32(al)))
am=8
a4=int32(*_u16(a,uint32((a3^int32(uint32(D&65280)>>(uint(am)%32)))<<1)+uint32(_consts[54])))
g=a4^D<<(uint(am)%32)
goto b
I:if i^-1+c==f{goto d
}
if f!=0{goto B
}
goto d
f:if c==i{goto r
}
T=i+1
if c<=T{goto d
}
f=0
J:aU=int32(*_u8(a,uint32(f+(e+T))))
if aU==125{goto I
}
U=f+1
if i^-1+c!=U{f=U
goto J
}
goto d
s:g=0
goto b
t:l=e
W=c&2147483646
w=V
K:x=1
aV=int32(*_u8(a,uint32(l+x)))
aW=int32(*_u8(a,uint32(l)))
X=65280
n=8
Y=int32(*_u16(a,uint32((aW^int32(uint32(w&X)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[54])))
aX=int32(*_u16(a,uint32((aV^int32(uint32((Y^w<<(uint(n)%32))&X)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[54])))
y=aX^Y<<(uint(n)%32)
Z=2
aa=l+Z
ab=W-Z
if ab!=0{l=aa
W=ab
w=y
goto K
}
if c&1==0{g=y
goto b
}
ac=aa
z=y
goto u
F:g=0
goto b
G:o=e
af=c&2147483646
A=ae
L:B=1
a0=int32(*_u8(a,uint32(o+B)))
a1=int32(*_u8(a,uint32(o)))
ag=65280
p=8
ah=int32(*_u16(a,uint32((a1^int32(uint32(A&ag)>>(uint(p)%32)))<<(uint(B)%32))+uint32(_consts[54])))
a2=int32(*_u16(a,uint32((a0^int32(uint32((ah^A<<(uint(p)%32))&ag)>>(uint(p)%32)))<<(uint(B)%32))+uint32(_consts[54])))
C=a2^ah<<(uint(p)%32)
ai=2
aj=o+ai
ak=af-ai
if ak!=0{o=aj
af=ak
A=C
goto L
}
if c&1==0{g=C
goto b
}
al=aj
D=C
goto H
C:g=0
goto b
D:E=an
ap=f&2147483646
F=ao
M:G=1
a5=int32(*_u8(a,uint32(E+G)))
aq=65280
q=8
ar=int32(*_u16(a,uint32((a5^int32(uint32(F&aq)>>(uint(q)%32)))<<(uint(G)%32))+uint32(_consts[54])))
as=2
H=E+as
a6=int32(*_u8(a,uint32(H)))
a7=int32(*_u16(a,uint32((int32(uint32((ar^F<<(uint(q)%32))&aq)>>(uint(q)%32))^a6)<<(uint(G)%32))+uint32(_consts[54])))
I=a7^ar<<(uint(q)%32)
at=ap-as
if at!=0{E=H
ap=at
F=I
goto M
}
if f&1==0{g=I
goto b
}
au=H
J=I
goto E
v:aw=0
Fn10898(m,aw,8,9467125,aw)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
K=2147483647
goto g
w:ax=0
Fn10898(m,ax,8,8599835,ax)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
K=1440
goto g
N:bv= *_i32(a,uint32(b)+56)
Fn11415(m,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(b)+60)
r=Fn6953(m,bx,1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if r==0{goto O
}
bA= *_i32(a,uint32(b)+60)
bB= *_i32(a,uint32(bA)+uint32(_consts[55]))
if bB==0{goto P
}
aE=0
Fn10898(m,aE,8,8903654,aE)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Q:Fn6952(m,r,1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
R:aF= *_i32(a,uint32(d)+4)
if aF&64!=0{goto e
}
bG= *_i32(a,uint32(d))
aG=bG-1
*_i32(a,uint32(d))=aG
if aG!=0{goto e
}
if aF&128!=0{goto S
}
Fn11415(m,d)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
e:aH=s-1
if aH!= -1{s=aH
goto l
}
goto A
x:bk= *_i32(a,uint32(b)+60)
bl= *_i32(a,uint32(bk)+uint32(_consts[55]))
if bl==0{goto N
}
goto y
z:Fn38023(m,d)
a=m.M
bq=Fn7353(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
j=bq
goto c
O:aD=0
Fn10898(m,aD,8,8903654,aD)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto R
P:bL= *_i64(a,uint32(r)+8)
if 0<bL{goto T
}
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=R
Fn10898(m,0,8,9519292,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto Q
T:Fn6952(m,r,1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
j=d
goto c
S:Fn38023(m,d)
a=m.M
goto e
}
func Fn6856(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ac,c,ad,p,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var q,aq,b,r,ar,as,at,s,t,u,au,av,aw,v,ax,ay int32
var l,az,aA,aB,aC,aD,d,w,aE,aF,x,aG,y,aH,z,A int32
var f,aI,B,n,g,e,C,aJ,aK,D,aL,E,aM,F,G,h int32
var aN,H,o,i,I,aO,aP,J,aQ,K,aR,aS,aT,L,aU,N int32
var aV,O,aW,P,aX,aY,aZ,Q,a0,R,a1,a2,a3,S,a4,T int32
var a5,U,a6,a7,a8,a9,V,ba,W,bb,bc,X,bd,be,bf,bg int32
var Y,bh,Z,aa,ab,j,bi,bj,k,bk,bl int64
_=ao
ac=m.G0
c=ac-16
m.G0=c
ad=int32(*_u16(a,uint32(l2)+uint32(_consts[56])))
if ad==65535{goto p
}
af= *_i32(a,uint32(l2))
ag=Fn6378(m,l0,af,l3,c+12,c+8,c+2,c+4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag== -1{goto q
}
ai=int32(*_i16(a,uint32(l2)+uint32(_consts[56])))
aj= *_i32(a,uint32(c)+12)
ak= *_i32(a,uint32(c)+8)
al=Fn6956(m,l2,ai,aj,ak,42)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al== -1{goto r
}
q= *_i32(a,uint32(c)+4)
aq=m.G0
b=aq-32
m.G0=b
Y=0
*_i64(a,uint32(b)+16)=Y
*_i64(a,uint32(b)+8)=Y
r= *_i32(a,uint32(q)+4)
Fn11415(m,q)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn13254(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=as
if r==0{goto h
}
s=1
t=r
s:u=1
*_i32(a,uint32(b)+16)=u
if s&u==0{goto t
}
u:aw= *_i32(a,uint32(l2)+uint32(_consts[57]))
if aw!=42{goto b
}
bh= *_i64(a,uint32(l2)+uint32(_consts[58]))
if bh== -1{goto b
}
v=Fn13254(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=v
Z= *_i64(a,uint32(l2)+uint32(_consts[58]))
if Z!=0{goto v
}
d=v
w:j=1
w=0
aE=int32(*_u8(a,uint32(d)+8))
if aE&4!=0{goto x
}
y= *_i32(a,uint32(d)+16)
aH= *_i32(a,uint32(d)+12)
z= *_i32(a,uint32(y+(aH|base.I32_wrap_i64(j))<<2))
if z== -1{n=w
goto e
}
A=z
y:f=A+y
bj= *_i64(a,uint32(f)+16)
if bj!=j{goto i
}
aI= *_i32(a,uint32(f)+24)
if aI!=0{goto i
}
g=f
j:if g==0{goto b
}
e= *_i32(a,uint32(b)+8)
k=2
C=0
aJ=int32(*_u8(a,uint32(e)+8))
if aJ&4!=0{goto z
}
E= *_i32(a,uint32(e)+16)
aM= *_i32(a,uint32(e)+12)
F= *_i32(a,uint32(E+(aM|base.I32_wrap_i64(k))<<2))
if F== -1{o=C
goto f
}
G=F
A:h=G+E
bl= *_i64(a,uint32(h)+16)
if bl!=k{goto k
}
aN= *_i32(a,uint32(h)+24)
if aN!=0{goto k
}
i=h
l:if i!=0{goto B
}
m:aP=int32(*_u8(a,uint32(b)+17))
if aP==0{goto n
}
J= *_i32(a,uint32(b)+8)
aQ= *_i32(a,uint32(J))
K=aQ-1
*_i32(a,uint32(J))=K
if K!=0{goto n
}
aR= *_i32(a,uint32(b)+8)
Fn13802(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
n:aT=int32(*_u8(a,uint32(l1)+9))
if aT==0{goto c
}
L= *_i32(a,uint32(l1))
aU= *_i32(a,uint32(L))
N=aU-1
*_i32(a,uint32(L))=N
if N!=0{goto c
}
C:bd= *_i32(a,uint32(l1))
Fn13802(m,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
h:m.G0=b+32
bf= *_i32(a,uint32(c)+12)
Fn11415(m,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
g:m.G0=c+16
return
p:p=0
Fn10898(m,p,2,8690036,p)
a=m.M
ae=m.ExcPending
if ae==0{*_i32(a,uint32(l1)+8)=2
goto g
}
a:return
q: *_i32(a,uint32(l1)+8)=2
goto g
r:an= *(*int32)(unsafe.Add(a,_consts[59]))
ao=Fn11970(m,an,9600474,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto g
D:a5= *_i32(a,uint32(g))
U=a5+20
a6=Fn37997(m,U)
a=m.M
a7=int32(*_u8(a,uint32(I)+21))
Fn11552(m,l1,U,a6,base.B2i32(a7==49))
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=int32(*_u8(a,uint32(b)+17))
if a9==0{goto o
}
V= *_i32(a,uint32(b)+8)
ba= *_i32(a,uint32(V))
W=ba-1
*_i32(a,uint32(V))=W
if W!=0{goto o
}
bb= *_i32(a,uint32(b)+8)
Fn13802(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
o:X=t-1
if X!=0{s=0
t=X
goto s
}
goto h
d:a3=int32(*_u8(a,uint32(l1)+9))
if a3==0{goto c
}
S= *_i32(a,uint32(l1))
a4= *_i32(a,uint32(S))
T=a4-1
*_i32(a,uint32(S))=T
if T==0{goto C
}
goto c
b:aZ=int32(*_u8(a,uint32(b)+17))
if aZ==0{goto d
}
Q= *_i32(a,uint32(b)+8)
a0= *_i32(a,uint32(Q))
R=a0-1
*_i32(a,uint32(Q))=R
if R!=0{goto d
}
a1= *_i32(a,uint32(b)+8)
Fn13802(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto d
t:au=Fn6959(m,l2,l2+83032)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au<0{goto b
}
goto u
E:aV=int32(*_u8(a,uint32(b)+17))
if aV==0{goto d
}
O= *_i32(a,uint32(b)+8)
aW= *_i32(a,uint32(O))
P=aW-1
*_i32(a,uint32(O))=P
if P!=0{goto b
}
aX= *_i32(a,uint32(b)+8)
Fn13802(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
v:ay= *_i32(a,uint32(l2)+uint32(_consts[60]))
aa=Z
F:l=Fn6501(m,ay,b+28)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if l==0{goto E
}
aA= *_i32(a,uint32(b)+28)
Fn11572(m,b+8,l,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn11415(m,l)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
ab=aa-1
if ab!=0{aa=ab
goto F
}
aD= *_i32(a,uint32(b)+8)
d=aD
goto w
e:g=n
goto j
x:bi=int64(*_u32(a,uint32(d)+20))
if uint64(j)<uint64(bi){goto G
}
H:g=0
goto j
G:aF= *_i32(a,uint32(d)+16)
x=aF+base.I32_wrap_i64(j)<<4
aG=int32(*_u8(a,uint32(x)+8))
if aG!=0{n=x
goto e
}
goto H
I:n=w
goto e
i:B= *_i32(a,uint32(f)+12)
if B!= -1{A=B
goto y
}
goto I
f:i=o
goto l
z:bk=int64(*_u32(a,uint32(e)+20))
if uint64(k)<uint64(bk){goto J
}
K:i=0
goto l
J:aK= *_i32(a,uint32(e)+16)
D=aK+base.I32_wrap_i64(k)<<4
aL=int32(*_u8(a,uint32(D)+8))
if aL!=0{o=D
goto f
}
goto K
L:o=C
goto f
k:H= *_i32(a,uint32(h)+12)
if H!= -1{G=H
goto A
}
goto L
B:I= *_i32(a,uint32(i))
aO= *_i32(a,uint32(I)+16)
if aO==2{goto D
}
goto m
goto m
}
func Fn7356(m*base.Module)int32{a:=m.M
var E,ai,b,F,aj,ak,al,r,k,G,am,an,ao,l,H,ap int32
var I,f,J,n,aq,ar,c,K,L,as,at,au,N,av,O,s int32
var aw,P,t,Q,o,p,R,ax,ay,S,u,T,v,q,U,w int32
var az,x,aA,y,aB,aC,aD,i,V,W,z,A,aE,aF,aG,X int32
var aH,Y,Z,aa,aI,aJ,ab,aK,aL,aM,B,C,aN,d,e,aO int32
var aP,aQ,j,aR,aS,g,aT,ac,ad,ae,af,aU,aV,aW,h int32
var aX,ag,ah,aY,aZ,D,a0 int64
_,_,_=aB,aF,aY
E=0
ai=m.G0
b=ai-48
m.G0=b
*_i64(a,uint32(b)+40)=0
F=Fn9457(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+36)=F
ak=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if ak==1{goto h
}
i:r= *(*int32)(unsafe.Add(a,_consts[62]))
k= *_i32(a,uint32(r)+8)
G= *_i32(a,uint32(r)+16)
*_i32(a,uint32(b)+24)=G
am= *_i32(a,uint32(r)+12)
*_i32(a,uint32(b)+20)=am
*_i32(a,uint32(b)+16)=k
if G&65280!=0{goto j
}
l=k
k:H= *_i32(a,uint32(l)+20)
if H!=0{goto l
}
m:Fn13803(m,b+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(b)+36)
Fn9459(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
B= *_i32(a,uint32(b)+40)
if B!=0{goto n
}
aW= *(*int32)(unsafe.Add(a,_consts[51]))
h=aW
c:m.G0=b+48
return h
a:return 0
h:al=1
*_u8(a,uint32(F)+60)=uint8(al)
goto i
j:an= *_i32(a,uint32(k))
*_i32(a,uint32(k))=an+1
ao= *_i32(a,uint32(b)+16)
l=ao
goto k
l:ap= *_i32(a,uint32(l)+16)
I=H
f=ap
J=E
n=E
o:aq=int32(*_u8(a,uint32(l)+8))
if aq&4!=0{goto p
}
ar= *_i32(a,uint32(f)+24)
aX= *_i64(a,uint32(f)+16)
c=ar
K=n
ag=aX
L=f+32
q:as=int32(*_u8(a,uint32(f)+8))
if as==0{goto b
}
if c==0{goto r
}
au=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if au!=10{goto b
}
N= *(*int32)(unsafe.Add(a,_consts[62]))
av=int32(*_u8(a,uint32(N)+16))
if av!=7{goto b
}
O= *_i32(a,uint32(N)+8)
ah= *_i64(a,uint32(c)+8)
if ah==0{goto s
}
D=ah
t:s= *_i32(a,uint32(O)+16)
aw= *_i32(a,uint32(O)+12)
P= *_i32(a,uint32(s+(aw|base.I32_wrap_i64(D))<<2))
if P== -1{goto u
}
t=P+s
Q= *_i32(a,uint32(t)+24)
if Q==c{v=t
goto e
}
o=t
p=Q
v:a0= *_i64(a,uint32(o)+16)
if a0!=D{goto d
}
if p==0{goto d
}
R= *_i32(a,uint32(p)+16)
ax= *_i32(a,uint32(c)+16)
if R!=ax{goto d
}
ay=Fn37983(m,p+20,c+20,R)
a=m.M
if ay==0{v=o
goto e
}
d:S= *_i32(a,uint32(o)+12)
if S== -1{goto w
}
u=S+s
T= *_i32(a,uint32(u)+24)
if T!=c{o=u
p=T
goto v
}
v=u
e:q=v
f:if q==0{goto b
}
U= *_i32(a,uint32(c)+16)
if 127<uint32(U){goto b
}
w= *_i32(a,uint32(b)+40)
if w==0{goto x
}
az= *_i32(a,uint32(w)+16)
x=az+1
aA= *_i32(a,uint32(b)+44)
if uint32(x)<uint32(aA){i=x
V=w
goto y
}
y=x
z:aB=Fn13743(m,b+40,y,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(b)+40)
i=y
V=aD
y: *_u8(a,uint32(i+V+19))=uint8(U)
W= *_i32(a,uint32(b)+40)
*_i32(a,uint32(W)+16)=i
z= *_i32(a,uint32(c)+16)
A=z+i
aE= *_i32(a,uint32(b)+44)
if uint32(aE)<=uint32(A){goto A
}
Y=i
Z=W
B:if z!=0{goto C
}
D:aI= *_i32(a,uint32(b)+40)
*_i32(a,uint32(aI)+16)=A
Fn9452(m,b+40,q,b+36)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
b:ab=I-1
if ab!=0{I=ab
f=L
J=c
n=K
goto o
}
goto m
p:c=J
K=n+1
ag=base.I64_extend_i32_u(n)
L=f+16
goto q
r: *_i64(a,uint32(b))=ag
Fn10898(m,0,2,9011131,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
s:aY=Fn13772(m,c)
a=m.M
aZ= *_i64(a,uint32(c)+8)
D=aZ
goto t
u:q=0
goto f
w:q=0
goto f
x:y=1
goto z
A:aF=Fn13743(m,b+40,A,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
X= *_i32(a,uint32(b)+40)
aH= *_i32(a,uint32(X)+16)
Y=aH
Z=X
goto B
C:aa=20
base.MemoryCopy(m,Y+Z+aa,c+aa,z)
goto D
n:C=0
aN= *_i32(a,uint32(B)+16)
*_u8(a,uint32(B+aN)+20)=uint8(C)
d= *_i32(a,uint32(b)+40)
if d==C{h=C
goto c
}
e= *_i32(a,uint32(d)+16)
aO= *_i32(a,uint32(b)+44)
if uint32(aO)<=uint32(e){goto E
}
aP=int32(*_u8(a,uint32(d)+4))
if aP&64!=0{goto g
}
aQ= *_i32(a,uint32(d))
if aQ!=1{goto g
}
j=Fn11467(m,d,1,e,24)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+16)=e
aS= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=aS& -513
h=j
goto c
E:h=d
goto c
g:g=Fn11462(m,(e+28)&-8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(g)+16)=e
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
ac= *_i32(a,uint32(d)+16)
if uint32(e)<uint32(ac){goto F
}
ad=ac
G:ae=ad+1
if ae!=0{goto H
}
I:aU=int32(*_u8(a,uint32(d)+4))
if aU&64!=0{h=g
goto c
}
aV= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aV-1
h=g
goto c
F:ad=e
goto G
H:af=20
base.MemoryCopy(m,g+af,d+af,ae)
goto I
}
func Fn7800(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,b,T,A,U,i,V,j,d,W,r,k,X,B,Y,s int32
var t,C,D,E,l,F,n,G,Z,c,o,u,H,aa,ab,v int32
var ac,ad,ae,w,p,af,ag,x,I,ah,ai,aj,ak,al,am,an int32
var ao,y,ap,J,K,aq,ar,as,L,e,g,f,N,at,au,O int32
var av,P,aw,h,q,ax,ay,Q,az,aA,aB,aC,z,R,aD int32
var aE int64
_,_,_,_=aj,an,ap,aq
S=m.G0
b=S-16
m.G0=b
T= *_i32(a,uint32(l0)+28)
if T!=1{goto h
}
j=l0+48
d= *(*int32)(unsafe.Add(a,_consts[64]))
W=int32(*_u8(a,uint32(l0)+56))
if W==8{goto i
}
v=d
j:if v==0{goto k
}
ad= *_i32(a,uint32(v)+4)
Fn11503(m,3,1,ad+20,0,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:m.G0=b+16
return
h:A=1
Fn11502(m,A,A)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
V=m.ExcPending
if V==0{goto b
}
a:return
l:w=c-16
p=c-8
af=int32(*_u8(a,uint32(p)))
if af!=0{goto m
}
ai= *_i32(a,uint32(c-28))
switch ai-1{case 0,1:goto n
case 2:goto o
default:}
e:au= *_i32(a,uint32(o))
O=Fn10950(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if O!=0{h=O
goto f
}
P=0
Fn10898(m,P,2,8782657,P)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:r= *_i32(a,uint32(j))
if d==0{c=r
goto g
}
k= *_i32(a,uint32(r)+16)
if k==d{c=r
goto g
}
X=int32(*_u8(a,uint32(d)+16))
if X&1!=0{goto p
}
E=k
q:l= *_i32(a,uint32(E)+8)
F=base.B2i32(l==d)
if l==d{n=F
goto d
}
if l!=0{E=l
goto q
}
n=F
d:G=n
r:if G==0{goto s
}
Z= *_i32(a,uint32(j))
c=Z
g:o=c-32
u= *_i32(a,uint32(o))
if 0<=u{goto l
}
H=0
Fn11514(m,H,1,9049039,H)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
s:ab= *(*int32)(unsafe.Add(a,_consts[64]))
v=ab
goto j
p:B= *_i32(a,uint32(k)+312)
if B==0{goto t
}
Y= *_i32(a,uint32(k)+328)
s=Y
t=B-1
u:C= *_i32(a,uint32(s))
D=base.B2i32(C==d)
if C==d{n=D
goto d
}
if t!=0{s=s+4
t=t-1
goto u
}
n=D
goto d
t:G=0
goto r
k:Fn11503(m,9,1,0,18,j)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
m:ag= *_i32(a,uint32(c-12))
x= *_i32(a,uint32(w))
I= *_i32(a,uint32(p))
*_i32(a,uint32(l1)+8)=I
*_i32(a,uint32(l1)+4)=ag
*_i32(a,uint32(l1))=x
if I&65280==0{goto b
}
ah= *_i32(a,uint32(x))
*_i32(a,uint32(x))=ah+1
goto b
f:q= *_i32(a,uint32(h)+4)
ax= *_i32(a,uint32(o))
*_i32(a,uint32(q))=ax
*_i64(a,uint32(q)+16)=0
aE= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(q)+8)=aE
ay= *_i32(a,uint32(c-20))
Q=0
*_u8(a,uint32(q)+4)=uint8(base.B2i32(ay!=Q))
az= *_i32(a,uint32(h)+104)
*_i32(a,uint32(w))=az
*_i32(a,uint32(p))=265
aA=int32(*_u16(a,uint32(h)+80))
aB=aA|16
*_u16(a,uint32(h)+80)=uint16(aB)
aC= *_i32(a,uint32(c-12))
z= *_i32(a,uint32(w))
R= *_i32(a,uint32(p))
*_i32(a,uint32(l1)+8)=R
*_i32(a,uint32(l1)+4)=aC
*_i32(a,uint32(l1))=z
if R&65280==Q{goto b
}
aD= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aD+1
goto b
c:if e==0{goto e
}
f=0
N=Fn11253(m,e,g,f,f,f,f,f,f,f)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if N!=0{h=N
goto f
}
goto e
o: *_i32(a,uint32(b)+8)=4
aq=Fn14029(m,u,2147483647,3,b+12,b+8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+12)
switch as-5{case 0:goto v
case 1:e=9439051
g=7
goto c
default:}
L=0
e=L
g=L
goto c
n: *_i32(a,uint32(b)+8)=4
aj=Fn14029(m,u,2147483647,3,b+12,b+8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(b)+12)
switch al-5{case 0:case 1:goto w
default:e=0
g=0
goto c
}
e=9439247
g=6
goto c
w: *_i32(a,uint32(b)+8)=4
am= *_i32(a,uint32(o))
an=Fn14029(m,am,2147483647,38,b+12,b+8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
y= *_i32(a,uint32(b)+12)
ap=base.B2i32(y==6)
if y==6{goto x
}
J=0
y:if y==6{goto z
}
K=0
A:e=J
g=K
goto c
x:J=9439254
goto y
z:K=6
goto A
v:e=9439279
g=6
goto c
}
func Fn7929(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,b,R,S,T,U,V,W,X,Y,Z,aa,ab,i,ac,ad int32
var ae,e,af,n,u,ag,x,y,ah,c,ai,aj,ak,al,j,f int32
var am,o,an,ao,ap,z,aq,ar,as,at,au,av,k,g,aw,p int32
var ax,ay,az,A,B,aA,d,q,aB,aC,C,aD,aE,D,aF,aG int32
var aH,E,aI,aJ,aK,F,aL,aM,G,aN,aO,aP,aQ,aR,H,aS int32
var l,h,aT,r,aU,aV,aW,I,J,aX,aY,v,w,K,aZ,a0 int32
var a1,a2,a3,L,a4 int32
var N,s,t,O,P int64
_,_,_,_=ad,ai,aX,a2
Q=m.G0
b=Q-80
m.G0=b
R= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+28))=b+40
*_i32(a,uint32(b+24))=b- -64
*_i32(a,uint32(b+20))=b+44
*_i32(a,uint32(b+16))=b+68
*_i32(a,uint32(b)+12)=b+52
*_i32(a,uint32(b)+8)=b+76
*_i32(a,uint32(b)+4)=b+48
*_i32(a,uint32(b))=b+72
S=Fn11538(m,R,8543680,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto d
}
W= *_i32(a,uint32(b)+44)
if W!=8{goto e
}
Z= *_i32(a,uint32(b)+40)
if Z!=32{goto f
}
i= *_i32(a,uint32(b)+48)
if uint32(i)<=15{goto g
}
if 4294967271<=uint32(i){goto h
}
e=Fn11462(m,(i+28)&-8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(e)+16)=i
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
n=e+20
u= *_i32(a,uint32(b)+72)
ag= *_i32(a,uint32(b)+76)
N=int64(*_u32(a,uint32(b)+52))
x= *_i32(a,uint32(b)+68)
y= *_i32(a,uint32(b)+64)
s=int64(*_u32(a,uint32(b)+48))
if 16<=uint64(s){goto i
}
w= -1
j:K=b+56
if K!=0{goto k
}
l:if w!=0{goto m
}
P= *_i64(a,uint32(b)+56)
if uint64(base.I64_extend_i32_u(i))<uint64(P){goto n
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
L=base.I32_wrap_i64(P)
*_i32(a,uint32(e)+16)=L
a4=0
*_u8(a,uint32(L+n))=uint8(a4)
b:m.G0=b+80
return
a:return
d:U= *(*int32)(unsafe.Add(a,_consts[27]))
Fn7880(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
e:X= *(*int32)(unsafe.Add(a,_consts[66]))
Fn11514(m,X,3,8840785,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
f:aa= *(*int32)(unsafe.Add(a,_consts[66]))
Fn11514(m,aa,4,8838445,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=2
goto b
h:ac= *(*int32)(unsafe.Add(a,_consts[66]))
ad=Fn11970(m,ac,8435638,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
i:t=s-16
ah=m.G0
c=ah-352
m.G0=c
ai=Fn37002(m,c+32,64,x,y)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn36941(m,c+96,c+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=m.G0
j=al-16
*_i32(a,uint32(j)+12)=c+32
f=0
o:am= *_i32(a,uint32(j)+12)
o=0
*_u8(a,uint32(am+f))=uint8(o)
an= *_i32(a,uint32(j)+12)
*_u8(a,uint32(an+f+1))=uint8(o)
ao= *_i32(a,uint32(j)+12)
*_u8(a,uint32(ao+f+2))=uint8(o)
ap= *_i32(a,uint32(j)+12)
*_u8(a,uint32(ap+f+3))=uint8(o)
z=f+4
if 64!=z{f=z
goto o
}
Fn36942(m,c+96,ag,N)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i64(a,uint32(c)+24)=N
Fn36942(m,c+96,c+24,8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn36942(m,c+96,u,t)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i64(a,uint32(c)+24)=t
Fn36942(m,c+96,c+24,8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn36943(m,c+96,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=m.G0
k=av-16
*_i32(a,uint32(k)+12)=c+96
g=0
p:aw= *_i32(a,uint32(k)+12)
p=0
*_u8(a,uint32(aw+g))=uint8(p)
ax= *_i32(a,uint32(k)+12)
*_u8(a,uint32(ax+g+1))=uint8(p)
ay= *_i32(a,uint32(k)+12)
*_u8(a,uint32(ay+g+2))=uint8(p)
az= *_i32(a,uint32(k)+12)
*_u8(a,uint32(az+g+3))=uint8(p)
A=g+4
if 256!=A{g=A
goto p
}
B=0
aA=m.G0
d=aA-16
*_i32(a,uint32(d)+12)=c
*_i32(a,uint32(d)+8)=u+base.I32_wrap_i64(s)-16
*_u16(a,uint32(d)+6)=uint16(B)
q=B
q:aB=int32(*_u16(a,uint32(d)+6))
aC= *_i32(a,uint32(d)+12)
C=aC+q
aD=int32(*_u8(a,uint32(C)))
aE= *_i32(a,uint32(d)+8)
D=aE+q
aF=int32(*_u8(a,uint32(D)))
aG=aB|(aD^aF)
*_u16(a,uint32(d)+6)=uint16(aG)
aH=int32(*_u16(a,uint32(d)+6))
E=1
aI=int32(*_u8(a,uint32(C+E)))
aJ=int32(*_u8(a,uint32(D+E)))
aK=aH|(aI^aJ)
*_u16(a,uint32(d)+6)=uint16(aK)
F=q+2
if F!=16{q=F
goto q
}
aL=int32(*_u16(a,uint32(d)+6))
*_u16(a,uint32(d)+6)=uint16(aL)
aM=int32(*_u16(a,uint32(d)+6))
G=1
aN=aM-G
*_u16(a,uint32(d)+6)=uint16(aN)
aO=int32(*(*uint16)(unsafe.Add(a,_consts[67])))
aP=int32(*_u16(a,uint32(d)+6))
aQ=int32(uint32(aO)>>2)^int32(uint32(aP)>>15)
*_u16(a,uint32(d)+6)=uint16(aQ)
aR=int32(*_u16(a,uint32(d)+6))
H=aR-G
aS=m.G0
l=aS-16
*_i32(a,uint32(l)+12)=c
h=0
r:aT= *_i32(a,uint32(l)+12)
r=0
*_u8(a,uint32(aT+h))=uint8(r)
aU= *_i32(a,uint32(l)+12)
*_u8(a,uint32(aU+h+1))=uint8(r)
aV= *_i32(a,uint32(l)+12)
*_u8(a,uint32(aV+h+2))=uint8(r)
aW= *_i32(a,uint32(l)+12)
*_u8(a,uint32(aW+h+3))=uint8(r)
I=h+4
if 16!=I{h=I
goto r
}
if n==0{v=H
goto c
}
if H!=0{goto s
}
aX=Fn37003(m,n,u,t,x,1,y)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
v=0
c:m.G0=c+352
w=v
goto j
s:J=base.I32_wrap_i64(t)
if J!=0{goto t
}
u:v= -1
goto c
t:base.MemoryFill(m,n,int32(0),J)
goto u
k:if w!=0{goto v
}
O=s-16
w: *_i64(a,uint32(K))=O
goto l
v:O=0
goto w
m:Fn11415(m,e)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:Fn11415(m,e)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *(*int32)(unsafe.Add(a,_consts[66]))
a2=Fn11970(m,a1,8435638,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
goto b
}
func Fn8266(m*base.Module,l0 int32,l1 int32){a:=m.M
var aa,g,ab,ac,ad,ae,l,d,f,h,i,af,k,t,n,u int32
var v,w,x,y,c,e,z,A,B,o,ag,C,ah,ai,p,aj int32
var D,E,F,G,q,H,I,J,K,r,L,N,O,s,P,ak int32
var Q,R,al,S,am,an int32
var T,b,j,ao,U,V,W,X,Y,Z int64
aa=m.G0
g=aa-16
m.G0=g
ab= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(g))=g+8
ac=Fn11538(m,ab,8805266,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac== -1{goto c
}
T= *_i64(a,uint32(g)+8)
if T<0{goto f
}
l= *_i32(a,uint32(l0)+16)
d=l-24
f=l-16
h=l-32
b=T
g:j= *_i64(a,uint32(h))
if b==j{goto b
}
ao= *_i64(a,uint32(f))
if 0<=ao{Z=b
goto d
}
if j==0{goto h
}
*_i64(a,uint32(f))=b
if b==0{goto i
}
if j<b{goto j
}
*_i64(a,uint32(h))=b
K= *_i32(a,uint32(d))
r=base.I32_wrap_i64(b)
L=base.I32_wrap_i64(j)
if r!=L{goto k
}
S=K
l:am=Fn11463(m,S,r<<4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(d))=am
e:Y= *_i64(a,uint32(f))
*_i64(a,uint32(f))= -1
if b!=Y{b=Y
goto g
}
b: *_i32(a,uint32(l1)+8)=3
c:m.G0=g+16
return
a:return
f:Fn11511(m,1,9434711,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
m: *_i64(a,uint32(f))= -1
goto c
d: *_i64(a,uint32(f))=Z
goto b
n: *_i32(a,uint32(d))=0
Z= -1
goto d
h:if b==0{goto n
}
*_i64(a,uint32(f))= -1
U=4026531840
if uint64(U)<=uint64(b){goto o
}
V=b
p:i=Fn11476(m,base.I32_wrap_i64(V),16,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(d))=i
if i==0{goto c
}
*_i64(a,uint32(h))=b
k=base.I32_wrap_i64(b)
if k==0{goto b
}
t=k&7
if t!=0{goto q
}
y=i
r:if uint32((k-1)&268435455)<7{goto b
}
c=y
s:e=1
*_i32(a,uint32(c+120))=e
*_i32(a,uint32(c+104))=e
*_i32(a,uint32(c+88))=e
*_i32(a,uint32(c+72))=e
*_i32(a,uint32(c+56))=e
*_i32(a,uint32(c+40))=e
*_i32(a,uint32(c+24))=e
*_i32(a,uint32(c+8))=e
z=c+128
if z!=i+k<<4{c=z
goto s
}
goto b
o:V=U
goto p
q:n=i
u=t
t:v=1
*_i32(a,uint32(n+8))=v
w=n+16
x=u-v
if x!=0{n=w
u=x
goto t
}
y=w
goto r
i: *_i64(a,uint32(h))=0
A= *_i32(a,uint32(d))
*_i32(a,uint32(d))=0
B=base.I32_wrap_i64(j)
if B!=0{goto u
}
v:Fn11415(m,A)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto e
u:o=B<<4
w:Fn13803(m,o+(A-16))
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
C=o-16
if C!=0{o=C
goto w
}
goto v
j:ai= *_i32(a,uint32(d))
W=4026531840
if uint64(W)<=uint64(b){goto x
}
X=b
y:p=Fn11479(m,ai,base.I32_wrap_i64(X),16,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if p==0{goto m
}
*_i32(a,uint32(d))=p
D= *_i32(a,uint32(h))
E=base.I32_wrap_i64(b)
if D!=E{goto z
}
A: *_i64(a,uint32(h))=b
goto e
x:X=W
goto y
z:F=4
G=D<<(uint(F)%32)
q=p+G+8
H=E<<(uint(F)%32)-G
B: *_i32(a,uint32(q))=1
I=16
J=H-I
if J!=0{q=q+I
H=J
goto B
}
goto A
k:N=4
O=r<<(uint(N)%32)
s=K+O
P=L<<(uint(N)%32)-O
C:Fn13803(m,s)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Q=16
R=P-Q
if R!=0{s=s+Q
P=R
goto C
}
al= *_i32(a,uint32(d))
S=al
goto l
}
func Fn9202(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,S,b,k,T,u,U,V,l,W,X,Y,Z,v,w,x int32
var y,n,z,aa,A,ab,ac,B,o,ad,C,ae,af,D,i,ag int32
var ah,ai,e,f,aj,E,d,ak,al,am,an,ao,c,F,G,H int32
var I,ap,aq,ar,as,j,at,J,g,au,av,aw,K,ax,L,ay int32
var az,N,O,p,q,r,s,aA int32
var P,aB,aC,t,Q,R int64
h=0
P=0
S=m.G0
b=S-32
m.G0=b
*_i32(a,uint32(b)+28)=h
*_i64(a,uint32(b)+16)=P
*_i64(a,uint32(b)+8)=P
k= *_i32(a,uint32(l0)+28)
if uint32(k-5)<=4294967292{goto h
}
u=l0+48
U=int32(*_u8(a,uint32(l0)+56))
if U==9{goto i
}
j:v= *(*int32)(unsafe.Add(a,_consts[27]))
if v!=0{goto k
}
w=14
l:x=1
if v!=0{goto m
}
y=9
n:p=u
q=w
r=x
s=y
e:Fn11503(m,s,r,0,q,p)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:m.G0=b+32
return
h:Fn11502(m,2,4)
a=m.M
T=m.ExcPending
if T==0{p=h
q=h
r=h
s=1
goto e
}
a:return
f:n=l0- -64
z= *_i32(a,uint32(l)+20)
aa=int32(*_u8(a,uint32(l0)+72))
if aa==4{goto o
}
A=2
ab=Fn11526(m,n,b+16,A)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{N=n
O=A
goto g
}
p:B=0
if k==2{goto q
}
o=l0+80
ad=int32(*_u8(a,uint32(l0)+88))
if ad==4{goto r
}
C=3
ae=Fn11526(m,o,b+8,C)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{N=o
O=C
goto g
}
s:if k!=4{e=B
f=0
goto c
}
D=l0+96
i= *_i32(a,uint32(l0)+96)
ag= *_i32(a,uint32(i)+24)
if ag!=0{goto t
}
Fn13804(m,i+8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(i)+16)=1
e=b+28
f=D
c:t= *_i64(a,uint32(b)+16)
if t<=0{goto u
}
Q=4026531840
if uint64(Q)<=uint64(t){goto v
}
R=t
w:E=base.I32_wrap_i64(R)
d=Fn11462(m,(E+28)&-8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(d)+16)=E
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
Fn11185(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(b)+16)
an= *_i32(a,uint32(b)+8)
ao=m.G0
c=ao-80
m.G0=c
F=0
base.MemoryFill(m,c+12,F,int32(68))
*_i32(a,uint32(c)+48)=an
*_i32(a,uint32(c)+36)=am
G=d+20
*_i32(a,uint32(c)+32)=G
if e!=0{goto x
}
H=F
y: *_u8(a,uint32(c)+12)=uint8(H)
I=7
*_i32(a,uint32(c)+8)=I
ap=Fn11214(m,z,I,0,c+8)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto z
}
j= -1
A:m.G0=c+80
Fn11188(m,z)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if 0<=j{goto B
}
Fn11415(m,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:V= *(*int32)(unsafe.Add(a,_consts[28]))
l= *_i32(a,uint32(u))
W= *_i32(a,uint32(l)+16)
if V==W{goto f
}
X= *(*int32)(unsafe.Add(a,_consts[29]))
Y= *_i32(a,uint32(l)+16)
if X==Y{goto f
}
Fn11510(m,1,8987137,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto j
k:w=0
goto l
m:y=x
goto n
g:p=N
q=0
r=O
s=9
goto e
o:aB= *_i64(a,uint32(n))
*_i64(a,uint32(b)+16)=aB
goto p
q:e=B
f=0
goto c
r:aC= *_i64(a,uint32(o))
*_i64(a,uint32(b)+8)=aC
goto s
t:Fn11614(m,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e=b+28
f=D
goto c
u:Fn11511(m,2,9435437,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
v:R=Q
goto w
x:H=2
goto y
z:if e!=0{goto C
}
D:as= *_i32(a,uint32(c)+72)
j=as
goto A
C:ar= *_i32(a,uint32(c)+64)
*_i32(a,uint32(e))=ar
goto D
B:if f==0{goto d
}
J= *_i32(a,uint32(b)+28)
if J==0{goto d
}
g= *_i32(a,uint32(f))
au= *_i32(a,uint32(g)+24)
if au!=0{goto E
}
Fn13804(m,g+8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
K= *_i32(a,uint32(b)+28)
*_i32(a,uint32(g)+8)=K
ax= *_i32(a,uint32(K)+4)
if ax&64!=0{goto F
}
L=262
G: *_i32(a,uint32(g)+16)=L
d: *_i32(a,uint32(d)+16)=j
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
ay=0
*_u8(a,uint32(j+G))=uint8(ay)
goto b
E:Fn11619(m,g,J)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto d
F:L=6
goto G
}
func Fn9254(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Z,b,o,aa,v,ab,ac,ad,F,ae,G,H,af,ag,p,c int32
var q,ah,w,ai,aj,ak,I,al,J,am,an,x,r,K,L,j int32
var e,g,N,O,s,P,ao,Q,R,d,y,z,ap,aq,t,S int32
var ar,as,T,U,f,A,B,at,au,C,av,h,k,u,i,aw int32
var ax,ay,l,az,V,aA,n,aB,W,D,X,Y,aC,E,aD int32
Z=m.G0
b=Z-288
m.G0=b
o= *_i32(a,uint32(l1))
aa=int32(*_u8(a,uint32(l1)+8))
if aa==6{p=l1
c=o
goto b
}
*_i32(a,uint32(b)+16)=o
v= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=v
ab= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=ab
if v&65280!=0{goto j
}
F=v
k:if F&255==6{goto l
}
G=b+16
H=Fn11532(m,G,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if H!=0{p=G
c=H
goto b
}
Fn11508(m,1,4,b+16)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
X=b+16
Y=l2
m:Fn13803(m,X)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
E=Y
n:if E==b{goto o
}
f:m.G0=b+288
return
b:q= *_i32(a,uint32(l2))
ah=int32(*_u8(a,uint32(l2)+8))
if ah==6{x=l2
r=q
goto c
}
*_i32(a,uint32(b))=q
w= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=w
ai= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=ai
if w&65280!=0{goto p
}
I=w
q:if I&255==6{goto r
}
J=Fn11532(m,b,2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if J!=0{x=b
r=J
goto c
}
Fn11508(m,2,4,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
D=b
s:if p!=b+16{E=D
goto n
}
X=p
Y=D
goto m
j:ac= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ac+1
ad=int32(*_u8(a,uint32(b)+24))
F=ad
goto k
l:ae= *_i32(a,uint32(b)+16)
p=b+16
c=ae
goto b
a:return
c:K=20
L=r+K
j=c+K
e= *_i32(a,uint32(c)+16)
g=j+e
N= *_i32(a,uint32(r)+16)
if N==1{goto t
}
Fn9251(m,L,N,b+32)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if e==0{f=j
goto g
}
t=j
S=e
u:ar=int32(*_u8(a,uint32(t)))
as=int32(*_u8(a,uint32(ar+(b+32))))
if as==0{f=t
goto g
}
T=1
U=S-T
if U!=0{t=t+T
S=U
goto u
}
f=g
g:if f==g{goto v
}
A=g
w:B=A-1
at=int32(*_u8(a,uint32(B)))
au=int32(*_u8(a,uint32(at+(b+32))))
if au==0{C=A
goto h
}
if f!=B{A=B
goto w
}
C=f
h:av= *_i32(a,uint32(c)+16)
h=f
k=C
u=av
d:i=k-h
if i==u{goto x
}
if h==k{goto y
}
l=Fn11462(m,(i+28)&-8)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l)+16)=i
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
V=l+20
if i!=0{goto z
}
A:aA=0
*_u8(a,uint32(i+V))=uint8(aA)
n=l
e: *_i32(a,uint32(l0))=n
aB= *_i32(a,uint32(n)+4)
if aB&64!=0{goto B
}
W=262
C: *_i32(a,uint32(l0)+8)=W
D=x
goto s
p:aj= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aj+1
ak=int32(*_u8(a,uint32(b)+8))
I=ak
goto q
r:al= *_i32(a,uint32(b))
x=b
r=al
goto c
t:O=int32(*_u8(a,uint32(L)))
if e==0{d=j
goto i
}
s=j
P=e
D:ao=int32(*_u8(a,uint32(s)))
if ao!=O{d=s
goto i
}
Q=1
R=P-Q
if R!=0{s=s+Q
P=R
goto D
}
d=g
i:if d==g{goto E
}
y=g
F:z=y-1
ap=int32(*_u8(a,uint32(z)))
if ap!=O{h=d
k=y
u=e
goto d
}
if d!=z{y=z
goto F
}
h=d
k=d
u=e
goto d
E:h=d
k=d
u=e
goto d
v:C=f
goto h
x:aw=int32(*_u8(a,uint32(c)+4))
if aw&64!=0{n=c
goto e
}
ax= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ax+1
n=c
goto e
y:ay= *(*int32)(unsafe.Add(a,_consts[51]))
n=ay
goto e
z:base.MemoryCopy(m,V,h,i)
goto A
B:W=6
goto C
o:Fn13803(m,E)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto f
goto f
}
func Fn9473(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,l,d,n,ae,o,p,af,q,r,ag,s,t,u,ah,v int32
var ai,w,aj,x,ak,y,al,am,an,ao,ap,aq,ar,as,at,au int32
var z,A,av,B,C,D,f,h,E,i,b,j,F,G,H,I int32
var aw,J,K,L,N,ax,g,ay,O,az,aA,aB,P,aC,aD,aE int32
var aF,e,Q,R,S,c,T,aG,U,V,aH,W,X,aI,Y,aJ int32
var Z,aK,aa,aL,ab,ac,aM,ad,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV int32
_=au
k=l4>>31
l=6
d=1020
n=int32(uint32(l1)>>(uint(l)%32))&d
ae= *_i32(a,uint32(n)+uint32(_consts[68]))
o=14
p=int32(uint32(l1)>>(uint(o)%32))&d
af= *_i32(a,uint32(p)+uint32(_consts[69]))
q=22
r=int32(uint32(l1)>>(uint(q)%32))&d
ag= *_i32(a,uint32(r)+uint32(_consts[70]))
s=255
t=2
u=l0&s<<(uint(t)%32)
ah= *_i32(a,uint32(u)+uint32(_consts[71]))
v=int32(uint32(l0)>>(uint(l)%32))&d
ai= *_i32(a,uint32(v)+uint32(_consts[72]))
w=int32(uint32(l0)>>(uint(o)%32))&d
aj= *_i32(a,uint32(w)+uint32(_consts[73]))
x=int32(uint32(l0)>>(uint(q)%32))&d
ak= *_i32(a,uint32(x)+uint32(_consts[74]))
y=l1&s<<(uint(t)%32)
al= *_i32(a,uint32(y)+uint32(_consts[75]))
am= *_i32(a,uint32(y)+uint32(_consts[76]))
an= *_i32(a,uint32(n)+uint32(_consts[77]))
ao= *_i32(a,uint32(p)+uint32(_consts[78]))
ap= *_i32(a,uint32(r)+uint32(_consts[79]))
aq= *_i32(a,uint32(u)+uint32(_consts[80]))
ar= *_i32(a,uint32(v)+uint32(_consts[81]))
as= *_i32(a,uint32(w)+uint32(_consts[82]))
at= *_i32(a,uint32(x)+uint32(_consts[83]))
au=base.B2i32(0<l4)
if 0<l4{z=76
}else{z=204
}
if 0<l4{A=12
}else{A=140
}
av= *_i32(a,uint32(l5)+4)
B=ae|(af|(ag|(ah|(ai|(aj|ak)))))|al
C=am|(an|(ao|(ap|(aq|(ar|(as|at))))))
D=l4^k-k
for{h=0
i=C
j=B
f=h
E=i
b=j
for{F=16515072
G=258048
H=4032
I=base.I32_rotl(b,int32(23))&F|int32(uint32(b)>>11)&G|int32(uint32(b)>>13)&H|int32(uint32(b)>>15)&63
aw= *_i32(a,uint32(f+(l5+A)))
J=b<<1&62|(b<<3&H|(b<<7&F|(b<<5&G|int32(uint32(b)>>31))))
K=(I^J)&av
L=I^aw^K
N=4095
ax=int32(*_u8(a,uint32(L&N)+uint32(_consts[84])))
g=2
ay= *_i32(a,uint32(ax<<(uint(g)%32))+uint32(_consts[85]))
O=12
az=int32(*_u8(a,uint32(int32(uint32(L)>>(uint(O)%32)))+uint32(_consts[86])))
aA= *_i32(a,uint32(az<<(uint(g)%32))+uint32(_consts[87]))
aB= *_i32(a,uint32(f+(l5+z)))
P=J^aB^K
aC=int32(*_u8(a,uint32(int32(uint32(P)>>(uint(O)%32)))+uint32(_consts[88])))
aD= *_i32(a,uint32(aC<<(uint(g)%32))+uint32(_consts[89]))
aE=int32(*_u8(a,uint32(P&N)+uint32(_consts[90])))
aF= *_i32(a,uint32(aE<<(uint(g)%32))+uint32(_consts[91]))
e=ay|aA|aD|aF^E
Q=f+4
if Q!=64{h=Q
i=b
j=e
f=h
E=i
b=j
continue
}
break
break
}
R=D-1
if R!=0{B=b
C=e
D=R
continue
}
break
break
}
S=6
c=1020
T=int32(uint32(b)>>(uint(S)%32))&c
aG= *_i32(a,uint32(T)+uint32(_consts[92]))
U=14
V=int32(uint32(b)>>(uint(U)%32))&c
aH= *_i32(a,uint32(V)+uint32(_consts[93]))
W=22
X=int32(uint32(b)>>(uint(W)%32))&c
aI= *_i32(a,uint32(X)+uint32(_consts[94]))
Y=int32(uint32(e)>>(uint(S)%32))&c
aJ= *_i32(a,uint32(Y)+uint32(_consts[95]))
Z=int32(uint32(e)>>(uint(U)%32))&c
aK= *_i32(a,uint32(Z)+uint32(_consts[96]))
aa=int32(uint32(e)>>(uint(W)%32))&c
aL= *_i32(a,uint32(aa)+uint32(_consts[97]))
ab=2
ac=e<<(uint(ab)%32)&c
aM= *_i32(a,uint32(ac)+uint32(_consts[98]))
ad=b<<(uint(ab)%32)&c
aN= *_i32(a,uint32(ad)+uint32(_consts[99]))
*_i32(a,uint32(l2))=aG|(aH|(aI|(aJ|(aK|aL)|aM)))|aN
aO= *_i32(a,uint32(ad)+uint32(_consts[100]))
aP= *_i32(a,uint32(T)+uint32(_consts[101]))
aQ= *_i32(a,uint32(V)+uint32(_consts[102]))
aR= *_i32(a,uint32(X)+uint32(_consts[103]))
aS= *_i32(a,uint32(ac)+uint32(_consts[104]))
aT= *_i32(a,uint32(Y)+uint32(_consts[105]))
aU= *_i32(a,uint32(Z)+uint32(_consts[106]))
aV= *_i32(a,uint32(aa)+uint32(_consts[107]))
*_i32(a,uint32(l3))=aO|(aP|(aQ|(aR|(aS|(aT|(aU|aV))))))
return
}
func Fn11545(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,f,j,N,n,O,P,o,g,p,Q,d,e,q,R,k int32
var r,s,S,t,T,u,v,w,h,x,i,y,z,A,B,C int32
var D,b,c,E,F,G,H,I,J,K,L int32
var U,V,W,X,Y,Z,aa,ab,ac,ad int64
l=0
*_i32(a,uint32(l0)+24)=l
f= *_i32(a,uint32(l1)+24)
if f==l{goto a
}
j=l0+32
N=int32(*_u8(a,uint32(l1)+19))
if N&2==0{goto b
}
n= *_i32(a,uint32(l1)+216)
if n==0{goto b
}
O= *(*int32)(unsafe.Add(a,_consts[108]))
P= *_i32(a,uint32(O+n))
o=P
c:g= *_i32(a,uint32(o))
p=g+f<<4
Q=int32(*_u8(a,uint32(l1)))
if Q!=1{goto d
}
w=f&3
if w!=0{goto e
}
C=j
D=g
f:if uint32((f-1)&268435455)<3{goto a
}
b=C
c=D
g:W= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=W
X= *_i64(a,uint32(c))
*_i64(a,uint32(b))=X
E=24
Y= *_i64(a,uint32(c+E))
*_i64(a,uint32(b+E))=Y
F=16
Z= *_i64(a,uint32(c+F))
*_i64(a,uint32(b+F))=Z
G=40
aa= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=aa
H=32
ab= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ab
I=48
ac= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ac
J=56
ad= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ad
K= -64
L=c-K
if L!=p{b=b-K
c=L
goto g
}
a:return
b:o=l1+32
goto c
d:d=j
e=g
h:q=4
R= *_i32(a,uint32(e+q))
k= *_i32(a,uint32(e))
r=8
s= *_i32(a,uint32(e+r))
*_i32(a,uint32(d+r))=s
*_i32(a,uint32(d+q))=R
*_i32(a,uint32(d))=k
if s&65280!=0{goto i
}
j:t=12
T= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=T
u=16
v=e+u
if v!=p{d=d+u
e=v
goto h
}
goto a
i:S= *_i32(a,uint32(k))
*_i32(a,uint32(k))=S+1
goto j
e:h=j
x=w
i=g
k:U= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=U
V= *_i64(a,uint32(i))
*_i64(a,uint32(h))=V
y=16
z=h+y
A=i+y
B=x-1
if B!=0{h=z
x=B
i=A
goto k
}
C=z
D=A
goto f
}
func Fn12109(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aa,d,e,c,A,n,ab,ac,g,f,o,p,q,ad,r,s int32
var t,B,C,D,u,E,v,ae,af,ag,ah,F,w,ai,aj,G int32
var b,H,ak,al,I,am,J,an,K,L,ao,N,ap,j,k,l int32
var aq,O,ar,as,P,at,h,Q,R,S,T,x,U,V,au,W int32
var X,y,z,Y,Z,av,i int32
aa=m.G0
d=aa-48
m.G0=d
e= *_i32(a,uint32(l0))
c= *_i32(a,uint32(e)+12)
A= *_i32(a,uint32(c)+28)
n=A|1
ab= *_i32(a,uint32(l3))
if n==ab{goto i
}
g= *_i32(a,uint32(c)+20)
if g!=0{goto j
}
k:w= *_i32(a,uint32(c)+4)
if w&16384==0{goto l
}
ai=int32(*_u8(a,uint32(c)))
switch ai-1{case 0:goto m
case 1:goto n
default:b=g
}
a:if b!= -1{goto o
}
l: *_i32(a,uint32(d))=l1
H=0
Fn13876(m,H,9200547,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
i=H
c:m.G0=d+48
return i
o:al= *_i32(a,uint32(c)+20)
if al==b{goto p
}
j= *_i32(a,uint32(e)+28)
if uint32(j)<=uint32(b){goto q
}
W=e+b<<4
X=int32(*_u8(a,uint32(W+56)))
if X!=0{goto r
}
y=W+48
z=b+1
f: *_i32(a,uint32(l2))=z
i=y
goto c
i:ac= *_i32(a,uint32(l3)+4)
b=ac
goto a
j:f=0
o=A
s:p= *_i32(a,uint32(o))
if p!=l1{goto t
}
u:ae=int32(*_u8(a,uint32(c)))
switch ae-1{case 0:goto v
case 1:goto w
default:b=f
goto a
}
x:goto k
g:F=f+1
if g!=F{f=F
o=o+20
goto s
}
goto x
t:q= *_i32(a,uint32(l1)+16)
ad= *_i32(a,uint32(p)+16)
if q!=ad{goto g
}
r=0
if q==r{v=r
goto h
}
s=l1+20
t=p+20
B=q
y:C=int32(*_u8(a,uint32(s)))
D=int32(*_u8(a,uint32(t)))
if C==D{goto z
}
v=C-D
h:if v!=0{goto g
}
goto u
z:u=1
E=B-u
if E!=0{s=s+u
t=t+u
B=E
goto y
}
v=r
goto h
d: *_i32(a,uint32(l3)+4)=f
*_i32(a,uint32(l3))=n
b=f
goto a
v:ah=int32(*_u8(a,uint32(c)+6))
if ah&8!=0{b=f
goto a
}
goto d
w:af= *_i32(a,uint32(c)+84)
if af==0{goto d
}
ag=int32(*_u8(a,uint32(c)+6))
if ag&64==0{goto d
}
b=f
goto a
e: *_i32(a,uint32(l3))=n
G= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l3)+4)=G
b=G
goto a
m:if w&524288!=0{b=g
goto a
}
goto e
n:if w&4194304==0{goto e
}
aj= *_i32(a,uint32(c)+84)
if aj==0{goto e
}
b=g
goto a
b:return 0
p:I= *_i32(a,uint32(e)+24)
if I&134217728!=0{goto A
}
*_i32(a,uint32(e)+24)=I|134217728
J=Fn13254(m)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
*_i32(a,uint32(e)+44)=J
K=J
B:L=Fn13298(m,K,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if L==0{goto C
}
*_i32(a,uint32(l2))=b+1
i=L
goto c
A:am= *_i32(a,uint32(e)+44)
K=am
goto B
C: *_i32(a,uint32(d)+16)=l1
N=0
Fn13876(m,N,8486539,d+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
i=N
goto c
r: *_i32(a,uint32(d)+32)=l1
if X==20{goto D
}
Y=8487699
E: *_i32(a,uint32(d)+36)=Y
Z=0
Fn13876(m,Z,8611592,d+32)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
i=Z
goto c
q:k=b+1
*_i32(a,uint32(e)+28)=k
l=k-j
aq= *(*int32)(unsafe.Add(a,_consts[109]))
O= *(*int32)(unsafe.Add(a,_consts[110]))
if uint32(l)<uint32((aq-O)>>4){goto F
}
as= *_i32(a,uint32(l0))
P=Fn12104(m,as,j,l)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
*_i32(a,uint32(l0))=P
h=P
G:Q=b<<4
R=h+Q+48
if uint32(l)<2{y=R
z=k
goto f
}
S=j<<4
T=Q-S
x=S+h+56
H: *_i32(a,uint32(x))=0
U=16
V=T-U
if V!=0{T=V
x=x+U
goto H
}
au= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+24)=au|67108864
y=R
z=k
goto f
F: *(*int32)(unsafe.Add(a,_consts[110]))=O+l<<4
ar= *_i32(a,uint32(l0))
h=ar
goto G
D:Y=8676793
goto E
}
func Fn12301(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,g,h,s,t,u,b,i,J,K,k,L,v,N,w,O int32
var P,Q,R,d,S,T,U,V,l,W,x,X,y,Y,Z,aa int32
var z,ab,A,ac,ad,ae,af,n,ag,B,ah,C,ai,aj,ak,al int32
var e,am,an,ao,ap,aq,D,ar,as,c,f,at,E,au,av,aw int32
var ax,o,ay,j,az,aA,aB,p,aC,aD,q,F,aE,aF,r,aG int32
var G,aH,H,aI,aJ,aK,aL,aM int32
*_i32(a,uint32(l0))=l1
I= *_i32(a,uint32(l1)+4)
g=l0+I
h=int32(*_u8(a,uint32(g)+8))
if h==7{goto k
}
if h==10{goto l
}
b=g
i=h
m:if i!=8{goto n
}
d= *_i32(a,uint32(b))
S= *_i32(a,uint32(d))
*_i32(a,uint32(d))=S+1
T= *_i32(a,uint32(l1)+32)
Fn12278(m,d,0,l0+T,l1,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1)+32)
l=l0+V
W=int32(*_u8(a,uint32(l)+9))
if W==0{goto f
}
x= *_i32(a,uint32(l))
X= *_i32(a,uint32(x))
y=X-1
*_i32(a,uint32(x))=y
if y!=0{goto f
}
Y= *_i32(a,uint32(l))
Fn13802(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f:aa= *_i32(a,uint32(d))
z=aa-1
*_i32(a,uint32(d))=z
if z!=0{goto b
}
Fn13596(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:aM= *_i32(a,uint32(l0))
return aM+56
c:aF= *_i32(a,uint32(l1)+32)
r=l0+aF
aG=int32(*_u8(a,uint32(r)+9))
if aG==0{goto g
}
G= *_i32(a,uint32(r))
aH= *_i32(a,uint32(G))
H=aH-1
*_i32(a,uint32(G))=H
if H!=0{goto g
}
aI= *_i32(a,uint32(r))
Fn13802(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
g:aK=int32(*_u8(a,uint32(l1)+27))
if aK==0{goto b
}
aL= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aL)+8)=1
goto b
d:f= *_i32(a,uint32(c))
at= *_i32(a,uint32(f))
if uint32(at)<2{goto o
}
E=Fn13279(m,f)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=E
av=int32(*_u8(a,uint32(f)+4))
if av&64!=0{o=E
goto h
}
aw= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aw-1
ax= *_i32(a,uint32(c))
o=ax
h:ay= *_i32(a,uint32(l1)+32)
j=Fn13301(m,o,l0+ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if j==0{goto p
}
aB=int32(*_u8(a,uint32(l1)+27))
if aB==0{goto b
}
p= *_i32(a,uint32(j))
aC= *_i32(a,uint32(j)+4)
aD= *_i32(a,uint32(l1)+12)
q=l0+aD
F= *_i32(a,uint32(j)+8)
*_i32(a,uint32(q)+8)=F
*_i32(a,uint32(q)+4)=aC
*_i32(a,uint32(q))=p
if F&65280==0{goto b
}
aE= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aE+1
goto b
k:c=g
goto d
l:s= *_i32(a,uint32(g))
t=s+8
u=int32(*_u8(a,uint32(s)+16))
if u==7{c=t
goto d
}
b=t
i=u
goto m
q:if uint32(i)<=2{goto r
}
Fn12279(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto c
n:if i!=6{goto q
}
Fn12288(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l1)+32)
k=l0+K
L=int32(*_u8(a,uint32(k)+9))
if L==0{goto i
}
v= *_i32(a,uint32(k))
N= *_i32(a,uint32(v))
w=N-1
*_i32(a,uint32(v))=w
if w!=0{goto i
}
O= *_i32(a,uint32(k))
Fn13802(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
i:Q=int32(*_u8(a,uint32(l1)+27))
if Q&6==0{goto b
}
R= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+R)+8)=0
goto b
a:return 0
r:if h!=10{goto e
}
A= *_i32(a,uint32(g))
ac= *_i32(a,uint32(A)+24)
if ac==0{goto e
}
ad=Fn12087(m,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto e
}
af= *_i32(a,uint32(l1)+32)
n=l0+af
ag=int32(*_u8(a,uint32(n)+9))
if ag==0{goto j
}
B= *_i32(a,uint32(n))
ah= *_i32(a,uint32(B))
C=ah-1
*_i32(a,uint32(B))=C
if C!=0{goto j
}
ai= *_i32(a,uint32(n))
Fn13802(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
j:ak=int32(*_u8(a,uint32(l1)+27))
if ak&6==0{goto b
}
al= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+al)+8)=0
goto b
e:e=Fn13254(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b))=e
an=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if an!=2{c=b
goto d
}
ao= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ao+1
Fn13870(m,8192,9041323,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(e))
D=aq-1
*_i32(a,uint32(e))=D
if D!=0{c=b
goto d
}
Fn13315(m,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto c
o:o=f
goto h
p:Fn12079(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
goto c
}
func Fn12351(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,P,k,s,t,Q,l,i,u,v,w,x,f,c int32
var R,y,S,T,U,V,z,d,A,W,X,b,Y,Z,aa,ab int32
var ac,B,ad,ae,g,e,af,ag,j,C,D,ah,ai,h,aj,ak int32
var al,am,an,n,ao,ap,o,E,aq,ar,as,p,at,F,au,G int32
var av,aw,ax,ay,q,az,H,aA,I,aB,aC,aD,aE,aF,r,aG int32
var J,aH,K,aI,aJ,aK,aL int32
_=al
L=m.G0
N=m.G4
if L-N<65536{goto j
}
O=m.G0
m.G0=O-32
*_i32(a,uint32(l0))=l1
P= *_i32(a,uint32(l1)+4)
k=l0+P
s=int32(*_u8(a,uint32(k)+8))
if s==12{goto k
}
l=s
i=k
l:u=l&255
if u!=7{goto m
}
f=i
n:c= *_i32(a,uint32(f))
R= *_i32(a,uint32(c))
if uint32(R)<2{goto o
}
y=Fn13279(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=y
T=int32(*_u8(a,uint32(c)+4))
if T&64!=0{g=y
goto c
}
U= *_i32(a,uint32(c))
*_i32(a,uint32(c))=U-1
V= *_i32(a,uint32(f))
g=V
c:e=Fn13301(m,g,28089048)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if e==0{goto p
}
j= *_i32(a,uint32(l1)+32)
C=int32(*_u8(a,uint32(l1)+53))
if C&6!=0{goto q
}
switch C-1{case 0:goto r
default:h=0
case 7:goto s
}
d:aj= *_i32(a,uint32(l1)+16)
ak= *_i32(a,uint32(aj<<2)+uint32(_consts[111]))
al=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,e,e,h)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=int32(*_u8(a,uint32(l1)+27))
if an==0{goto g
}
n= *_i32(a,uint32(e))
ao= *_i32(a,uint32(e)+4)
ap= *_i32(a,uint32(l1)+12)
o=l0+ap
E= *_i32(a,uint32(e)+8)
*_i32(a,uint32(o)+8)=E
*_i32(a,uint32(o)+4)=ao
*_i32(a,uint32(o))=n
if E&65280==0{goto g
}
aq= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aq+1
g:ar=int32(*_u8(a,uint32(l1)+53))
if ar&6==0{goto b
}
as= *_i32(a,uint32(l1)+32)
p=l0+as
at=int32(*_u8(a,uint32(p)+9))
if at==0{goto b
}
F= *_i32(a,uint32(p))
au= *_i32(a,uint32(F))
G=au-1
*_i32(a,uint32(F))=G
if G!=0{goto b
}
av= *_i32(a,uint32(p))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b:aF= *_i32(a,uint32(l1)+4)
r=l0+aF
aG=int32(*_u8(a,uint32(r)+9))
if aG==0{goto h
}
J= *_i32(a,uint32(r))
aH= *_i32(a,uint32(J))
K=aH-1
*_i32(a,uint32(J))=K
if K!=0{goto h
}
aI= *_i32(a,uint32(r))
Fn13802(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
h:aK= *_i32(a,uint32(l0))
aL=m.G0
m.G0=aL+32
return aK+56
j:base.Wasm_trap_unreachable()
for{}
k:t= *_i32(a,uint32(k))
Q=int32(*_u8(a,uint32(t)+8))
l=Q
i=t
goto l
e:ax=int32(*_u8(a,uint32(l1)+53))
if ax&6==0{goto f
}
ay= *_i32(a,uint32(l1)+32)
q=l0+ay
az=int32(*_u8(a,uint32(q)+9))
if az==0{goto f
}
H= *_i32(a,uint32(q))
aA= *_i32(a,uint32(H))
I=aA-1
*_i32(a,uint32(H))=I
if I!=0{goto f
}
aB= *_i32(a,uint32(q))
Fn13802(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
f:aD=int32(*_u8(a,uint32(l1)+27))
if aD==0{goto b
}
aE= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aE)+8)=1
goto b
i:A=z&255
if A==8{goto t
}
if uint32(A)<=2{goto u
}
Fn12347(m,d,0,l1,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto e
m:if u!=10{z=l
d=i
goto i
}
v= *_i32(a,uint32(i))
w=v+8
x=int32(*_u8(a,uint32(v)+16))
if x!=7{z=x
d=w
goto i
}
f=w
goto n
o:g=c
goto c
a:return 0
t:W= *_i32(a,uint32(d))
Fn12346(m,W,0,l1,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
u:b=Fn13254(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(d))=b
Z=int32(*_u8(a,uint32(d)+8))
*_i32(a,uint32(d)+8)=775
if Z!=2{g=b
goto c
}
aa= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aa+1
Fn13870(m,8192,9041323,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b))
B=ac-1
*_i32(a,uint32(b))=B
if B!=0{g=b
goto c
}
Fn13315(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto e
p:Fn12079(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto e
q:h=l0+j
goto d
s:D=l0+j
ah=int32(*_u8(a,uint32(D)+8))
if ah!=0{h=D
goto d
}
Fn12090(m,j,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
h=28089048
goto d
r:h=j
goto d
}
func Fn12353(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,K,L,N,h,n,u,v,w,f,d,O,x,P,Q,R int32
var S,c,o,T,y,U,z,V,W,X,b,Y,Z,aa,ab,ac int32
var A,ad,ae,af,g,ag,i,ah,j,B,C,ai,aj,e,ak,p int32
var D,al,am,k,an,ao,ap,aq,l,ar,q,as,at,r,E,au int32
var av,aw,s,ax,F,ay,G,az,aA,aB,aC,t,aD,H,aE,I int32
var aF,aG,aH,aI,aJ,aK int32
_=ap
J=m.G0
K=m.G4
if J-K<65536{goto j
}
L=m.G0
m.G0=L-32
*_i32(a,uint32(l0))=l1
N= *_i32(a,uint32(l1)+4)
h=l0+N
n=int32(*_u8(a,uint32(h)+8))
if n!=7{goto k
}
f=h
l:d= *_i32(a,uint32(f))
O= *_i32(a,uint32(d))
if uint32(O)<2{goto m
}
x=Fn13279(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=x
Q=int32(*_u8(a,uint32(d)+4))
if Q&64!=0{g=x
goto c
}
R= *_i32(a,uint32(d))
*_i32(a,uint32(d))=R-1
S= *_i32(a,uint32(f))
g=S
c:ag= *_i32(a,uint32(l1)+8)
i=Fn12348(m,g,ag,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if i==0{goto e
}
j= *_i32(a,uint32(l1)+32)
B=int32(*_u8(a,uint32(l1)+53))
if B&6!=0{goto n
}
switch B-1{case 0:goto o
default:e=0
case 7:goto p
}
d:ak=int32(*_u8(a,uint32(i)+8))
if ak!=10{k=i
goto g
}
p= *_i32(a,uint32(i))
D=p+8
al= *_i32(a,uint32(p)+24)
if al==0{k=D
goto g
}
Fn12339(m,p,e,l1,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
l=D
q:ar=int32(*_u8(a,uint32(l1)+27))
if ar==0{goto h
}
q= *_i32(a,uint32(l))
as= *_i32(a,uint32(l)+4)
at= *_i32(a,uint32(l1)+12)
r=l0+at
E= *_i32(a,uint32(l)+8)
*_i32(a,uint32(r)+8)=E
*_i32(a,uint32(r)+4)=as
*_i32(a,uint32(r))=q
if E&65280==0{goto h
}
au= *_i32(a,uint32(q))
*_i32(a,uint32(q))=au+1
h:av=int32(*_u8(a,uint32(l1)+53))
if av&6==0{goto b
}
aw= *_i32(a,uint32(l1)+32)
s=l0+aw
ax=int32(*_u8(a,uint32(s)+9))
if ax==0{goto b
}
F= *_i32(a,uint32(s))
ay= *_i32(a,uint32(F))
G=ay-1
*_i32(a,uint32(F))=G
if G!=0{goto b
}
az= *_i32(a,uint32(s))
Fn13802(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:aJ= *_i32(a,uint32(l0))
aK=m.G0
m.G0=aK+32
return aJ+56
j:base.Wasm_trap_unreachable()
for{}
e:aB=int32(*_u8(a,uint32(l1)+53))
if aB&6==0{goto f
}
aC= *_i32(a,uint32(l1)+32)
t=l0+aC
aD=int32(*_u8(a,uint32(t)+9))
if aD==0{goto f
}
H= *_i32(a,uint32(t))
aE= *_i32(a,uint32(H))
I=aE-1
*_i32(a,uint32(H))=I
if I!=0{goto f
}
aF= *_i32(a,uint32(t))
Fn13802(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
f:aH=int32(*_u8(a,uint32(l1)+27))
if aH==0{goto b
}
aI= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aI)+8)=1
goto b
i:if o==8{goto r
}
if uint32(o)<=2{goto s
}
ae= *_i32(a,uint32(l1)+8)
Fn12347(m,c,ae,l1,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto e
k:if n!=10{c=h
o=n
goto i
}
u= *_i32(a,uint32(h))
v=u+8
w=int32(*_u8(a,uint32(u)+16))
if w!=7{c=v
o=w
goto i
}
f=v
goto l
m:g=d
goto c
a:return 0
r:T= *_i32(a,uint32(c))
y= *_i32(a,uint32(l1)+8)
U= *_i32(a,uint32(y)+12)
if U==1{goto t
}
z=0
u:Fn12346(m,T,y+z,l1,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
t:z=16
goto u
s:W= *_i32(a,uint32(c)+8)
if W==0{goto v
}
w:b=Fn13254(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(c))=b
Z=int32(*_u8(a,uint32(c)+8))
*_i32(a,uint32(c)+8)=775
if Z!=2{g=b
goto c
}
aa= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aa+1
Fn13870(m,8192,9041323,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b))
A=ac-1
*_i32(a,uint32(b))=A
if A!=0{g=b
goto c
}
Fn13315(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto e
v:Fn12084(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto w
n:e=l0+j
goto d
p:C=l0+j
ai=int32(*_u8(a,uint32(C)+8))
if ai!=0{e=C
goto d
}
Fn12090(m,j,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e=28089048
goto d
o:e=j
goto d
g:an= *_i32(a,uint32(l1)+16)
ao= *_i32(a,uint32(an<<2)+uint32(_consts[111]))
ap=m.T0[ao].(func(*base.Module,int32,int32,int32)int32)(m,k,k,e)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
l=k
goto q
}
func Fn12366(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,I,c,J,K,g,h,u,v,L,N,b,i,w,x int32
var O,y,k,P,Q,R,S,l,T,U,V,n,d,W,X,j int32
var Y,Z,aa,ab,o,z,ac,ad,e,p,ae,af,ag,ah,ai,aj int32
var f,ak,q,al,am,r,A,an,ao,ap,aq,B,ar,as,at,s int32
var au,C,av,D,aw,ax,ay,t,az,E,aA,F,aB,aC,aD int32
_=ai
G=m.G0
H=m.G4
if G-H<65536{goto j
}
I=m.G0
c=I-16
m.G0=c
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
J= *_i32(a,uint32(l1)+8)
K= *_i32(a,uint32(l1)+4)
g=l0+K
h= *_i32(a,uint32(l1)+32)
u=int32(*_u8(a,uint32(l1)+53))
if u&6!=0{goto k
}
switch u-1{case 0:goto l
default:b=0
case 7:goto m
}
d:i=l0+J
w=int32(*_u8(a,uint32(g)+8))
if w!=8{goto n
}
y=g
o:k= *_i32(a,uint32(y))
P=int32(*_u8(a,uint32(i)+8))
if P!=6{goto p
}
Q= *_i32(a,uint32(i))
n=Q
d=0
q:W= *_i32(a,uint32(k)+20)
X= *_i32(a,uint32(W)+36)
j=m.T0[X].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,n,2,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if j!=0{goto r
}
Fn12359(m,k,n,c,b,l1,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c:if d==0{goto b
}
ap=int32(*_u8(a,uint32(d)+4))
if ap&64!=0{goto b
}
aq= *_i32(a,uint32(d))
B=aq-1
*_i32(a,uint32(d))=B
if B!=0{goto b
}
Fn11415(m,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b:as=int32(*_u8(a,uint32(l1)+53))
if as&6==0{goto e
}
at= *_i32(a,uint32(l1)+32)
s=l0+at
au=int32(*_u8(a,uint32(s)+9))
if au==0{goto e
}
C= *_i32(a,uint32(s))
av= *_i32(a,uint32(C))
D=av-1
*_i32(a,uint32(C))=D
if D!=0{goto e
}
aw= *_i32(a,uint32(s))
Fn13802(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e:ay= *_i32(a,uint32(l1)+8)
t=l0+ay
az=int32(*_u8(a,uint32(t)+9))
if az==0{goto g
}
E= *_i32(a,uint32(t))
aA= *_i32(a,uint32(E))
F=aA-1
*_i32(a,uint32(E))=F
if F!=0{goto g
}
aB= *_i32(a,uint32(t))
Fn13802(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g:aD= *_i32(a,uint32(l0))
m.G0=c+16
return aD+56
j:base.Wasm_trap_unreachable()
for{}
k:b=l0+h
goto d
m:v=l0+h
L=int32(*_u8(a,uint32(v)+8))
if L!=0{b=v
goto d
}
Fn12090(m,h,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b=28089048
goto d
l:b=h
goto d
a:return 0
p:l=Fn13649(m,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if l!=0{n=l
d=l
goto q
}
U=int32(*_u8(a,uint32(l1)+27))
if U&6==0{goto b
}
V= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+V)+8)=0
goto b
f:Fn12307(m,g,i,l1,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
s:Fn12084(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto f
n:switch w{case 0:goto s
default:goto f
case 10:}
x= *_i32(a,uint32(g))
O=int32(*_u8(a,uint32(x)+16))
if O!=8{goto f
}
y=x+8
goto o
r:Z=int32(*_u8(a,uint32(j)+8))
switch Z-10{case 0:goto t
default:e=j
case 5:goto u
}
v:p= *_i32(a,uint32(c)+8)
if p==0{goto h
}
ae= *_i32(a,uint32(p)+28)
if ae&33554431==0{goto h
}
Fn12358(m,p,e,b,l1,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f=e
i:ak=int32(*_u8(a,uint32(l1)+27))
if ak==0{goto c
}
q= *_i32(a,uint32(f))
al= *_i32(a,uint32(f)+4)
am= *_i32(a,uint32(l1)+12)
r=l0+am
A= *_i32(a,uint32(f)+8)
*_i32(a,uint32(r)+8)=A
*_i32(a,uint32(r)+4)=al
*_i32(a,uint32(r))=q
if A&65280==0{goto c
}
an= *_i32(a,uint32(q))
*_i32(a,uint32(q))=an+1
goto c
t:o= *_i32(a,uint32(j))
z=o+8
ac= *_i32(a,uint32(o)+24)
if ac==0{e=z
goto v
}
Fn12339(m,o,b,l1,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=z
goto i
u:aa=int32(*_u8(a,uint32(l1)+27))
if aa==0{goto c
}
ab= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ab)+8)=1
goto c
h:ag= *_i32(a,uint32(l1)+16)
ah= *_i32(a,uint32(ag<<2)+uint32(_consts[111]))
ai=m.T0[ah].(func(*base.Module,int32,int32,int32)int32)(m,e,e,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
f=e
goto i
}
func Fn12450(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,J,i,K,d,c,p,L,q,N,O,r,P,Q,s,R int32
var S,T,t,f,U,u,l,V,v,W,w,X,Y,x,Z,e int32
var aa,j,ab,ac,ad,ae,b,y,af,ag,ah,z,ai,A,aj,ak int32
var B,al,C,g,am,D,n,an,E,ao,ap,aq,F,ar,as,G int32
var at,au,o,av,H,aw,I,ax,ay,az,h int32
k= *_i32(a,uint32(l1)+4)
J= *_i32(a,uint32(l1)+8)
i=l0+J
K=int32(*_u8(a,uint32(i)+8))
if K==6{goto f
}
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(k))
aa=int32(*_u8(a,uint32(i)+8))
if aa==6{goto g
}
ad=Fn13655(m,i)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b=ad
d:y= *_i32(a,uint32(b)+16)
if y==0{goto h
}
al= *_i32(a,uint32(e)+16)
C=al+y
g=Fn11462(m,(C+28)&-8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(g)+16)=C
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g))=1
D=g+20
n= *_i32(a,uint32(e)+16)
if n!=0{goto i
}
j:an= *_i32(a,uint32(b)+16)
E=an+1
if E!=0{goto k
}
l:ao= *_i32(a,uint32(b)+4)
ap= *_i32(a,uint32(e)+4)
aq= *_i32(a,uint32(l1)+12)
F=l0+aq
*_i32(a,uint32(F))=g
*_i32(a,uint32(F)+8)=262
*_i32(a,uint32(g)+4)=ap&ao&512|22
ar=int32(*_u8(a,uint32(b)+4))
if ar&64!=0{goto c
}
as= *_i32(a,uint32(b))
G=as-1
*_i32(a,uint32(b))=G
if G!=0{goto c
}
m:Fn11415(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c:au= *_i32(a,uint32(l1)+8)
o=l0+au
av=int32(*_u8(a,uint32(o)+9))
if av==0{goto e
}
H= *_i32(a,uint32(o))
aw= *_i32(a,uint32(H))
I=aw-1
*_i32(a,uint32(H))=I
if I!=0{goto e
}
ax= *_i32(a,uint32(o))
Fn13802(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
e:az= *_i32(a,uint32(l0))
h=az
b:return h+28
f:d= *_i32(a,uint32(k))
c= *_i32(a,uint32(i))
p= *_i32(a,uint32(c)+16)
if p==0{goto n
}
R= *_i32(a,uint32(c)+4)
S= *_i32(a,uint32(d)+4)
T= *_i32(a,uint32(d)+16)
t=T+p
f=Fn11462(m,(t+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(f)+16)=t
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f))=1
u=f+20
l= *_i32(a,uint32(d)+16)
if l!=0{goto o
}
p:V= *_i32(a,uint32(c)+16)
v=V+1
if v!=0{goto q
}
r: *_i32(a,uint32(f)+4)=R&S&512|22
W= *_i32(a,uint32(l1)+12)
w=l0+W
*_i32(a,uint32(w))=f
*_i32(a,uint32(w)+8)=262
X=int32(*_u8(a,uint32(c)+4))
if X&64!=0{h=l1
goto b
}
Y= *_i32(a,uint32(c))
x=Y-1
*_i32(a,uint32(c))=x
if x!=0{h=l1
goto b
}
s:Fn11415(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
h=l1
goto b
n:L= *_i32(a,uint32(l1)+12)
q=l0+L
*_i32(a,uint32(q))=d
N=int32(*_u8(a,uint32(d)+4))
if N&64!=0{goto t
}
O= *_i32(a,uint32(d))
*_i32(a,uint32(d))=O+1
r=262
u: *_i32(a,uint32(q)+8)=r
P=int32(*_u8(a,uint32(c)+4))
if P&64!=0{h=l1
goto b
}
Q= *_i32(a,uint32(c))
s=Q-1
*_i32(a,uint32(c))=s
if s==0{goto s
}
h=l1
goto b
t:r=6
goto u
a:return 0
o:base.MemoryCopy(m,u,d+20,l)
goto p
q:base.MemoryCopy(m,u+l,c+20,v)
goto r
g:j= *_i32(a,uint32(i))
ab=int32(*_u8(a,uint32(j)+4))
if ab&64!=0{b=j
goto d
}
ac= *_i32(a,uint32(j))
*_i32(a,uint32(j))=ac+1
b=j
goto d
h:af=int32(*_u8(a,uint32(k)+9))
if af!=0{goto v
}
w:ah= *_i32(a,uint32(l1)+12)
z=l0+ah
*_i32(a,uint32(z))=e
ai= *_i32(a,uint32(e)+4)
if ai&64!=0{goto x
}
A=262
y: *_i32(a,uint32(z)+8)=A
aj=int32(*_u8(a,uint32(b)+4))
if aj&64!=0{goto c
}
ak= *_i32(a,uint32(b))
B=ak-1
*_i32(a,uint32(b))=B
if B==0{goto m
}
goto c
v:ag= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ag+1
goto w
x:A=6
goto y
i:base.MemoryCopy(m,D,e+20,n)
goto j
k:base.MemoryCopy(m,D+n,b+20,E)
goto l
}
func Fn12787(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,af,i,ag,e,A,B,ah,ai,C,aj,D,ak,E,F,j int32
var al,G,o,p,am,an,ao,h,q,ap,H,r,I,k,l,J int32
var aq,ar,K,s,L,t,u,f,N,as,v,O,at,au,b,P int32
var av,Q,R,w,aw,ax,ay,az,aA,aB,aC,aD,aE,d,aF,aG int32
var S,T,aH,aI,aJ,aK,aL,c,aM,x,aN,U,aO,V,aP,aQ int32
var aR,aS,W,aT,X,aU,aV,Y,Z,aW,aX,aY,aa,ab,aZ,ac int32
var a0,a1,y int32
var n,a2,a3,ad,a4,a5,a6 int64
var z,a7,ae float64
_,_=aU,aX
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+8)
af= *_i32(a,uint32(l1)+4)
i=l0+af
ag=int32(*_u8(a,uint32(i)+8))
if ag==7{goto o
}
aG= *_i32(a,uint32(g)+12)
if aG==1{goto p
}
S=0
q:T=g+S
aH=int32(*_u8(a,uint32(l1)+16))
if aH&1==0{goto r
}
aK=Fn12784(m,i,T,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
c=aK
a:aM= *_i32(a,uint32(l1)+4)
x=l0+aM
aN=int32(*_u8(a,uint32(x)+9))
if aN==0{goto g
}
U= *_i32(a,uint32(x))
aO= *_i32(a,uint32(U))
V=aO-1
*_i32(a,uint32(U))=V
if V!=0{goto g
}
aP= *_i32(a,uint32(x))
Fn13802(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
g:aR= *(*int32)(unsafe.Add(a,_consts[27]))
if aR!=0{goto s
}
W=int32(*_u8(a,uint32(l1)+27))
if W!=18{goto t
}
if c!=0{goto u
}
aU=27830836
aV= *(*int32)(unsafe.Add(a,_consts[112]))
Y=aV-1
*(*int32)(unsafe.Add(a,_consts[112]))=Y
Z= *_i32(a,uint32(l1)+36)
if Y==0{goto v
}
w:aW=int32(*(*uint8)(unsafe.Add(a,_consts[113])))
if aW==1{ac=Z
goto h
}
y=Z
i:return y
o:e= *_i32(a,uint32(i))
A=int32(*_u8(a,uint32(g)+8))
if A!=6{goto x
}
h= *_i32(a,uint32(g))
q= *_i32(a,uint32(e)+16)
ap= *_i32(a,uint32(e)+12)
ad= *_i64(a,uint32(h)+8)
H= *_i32(a,uint32(q+(ap|base.I32_wrap_i64(ad))<<2))
if H== -1{goto y
}
r=H+q
I= *_i32(a,uint32(r)+24)
if I==h{t=r
goto j
}
k=r
l=I
z:a4= *_i64(a,uint32(k)+16)
if a4!=ad{goto e
}
if l==0{goto e
}
J= *_i32(a,uint32(l)+16)
aq= *_i32(a,uint32(h)+16)
if J!=aq{goto e
}
ar=Fn37983(m,l+20,h+20,J)
a=m.M
if ar==0{t=k
goto j
}
e:K= *_i32(a,uint32(k)+12)
if K== -1{goto A
}
s=K+q
L= *_i32(a,uint32(s)+24)
if L!=h{k=s
l=L
goto z
}
t=s
j:u=t
k:f=u
l:N=1
as=int32(*_u8(a,uint32(l1)+16))
if as&N==0{goto B
}
if f==0{c=N
goto a
}
b=f
C:P=int32(*_u8(a,uint32(b)+8))
if P!=10{goto D
}
aF= *_i32(a,uint32(b))
b=aF+8
goto C
x:if A==4{goto E
}
am=Fn12782(m,e,g,l0)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
ao= *(*int32)(unsafe.Add(a,_consts[27]))
if ao==0{f=am
goto l
}
c=0
goto a
E:n= *_i64(a,uint32(g))
B=0
ah=int32(*_u8(a,uint32(e)+8))
if ah&4!=0{goto F
}
D= *_i32(a,uint32(e)+16)
ak= *_i32(a,uint32(e)+12)
E= *_i32(a,uint32(D+(ak|base.I32_wrap_i64(n))<<2))
if E== -1{o=B
goto f
}
F=E
G:j=F+D
a3= *_i64(a,uint32(j)+16)
if a3!=n{goto m
}
al= *_i32(a,uint32(j)+24)
if al!=0{goto m
}
p=j
n:f=p
goto l
f:p=o
goto n
F:a2=int64(*_u32(a,uint32(e)+20))
if uint64(n)<uint64(a2){goto H
}
I:p=0
goto n
H:ai= *_i32(a,uint32(e)+16)
C=ai+base.I32_wrap_i64(n)<<4
aj=int32(*_u8(a,uint32(C)+8))
if aj!=0{o=C
goto f
}
goto I
J:o=B
goto f
m:G= *_i32(a,uint32(j)+12)
if G!= -1{F=G
goto G
}
goto J
c:return 0
y:u=0
goto k
A:u=0
goto k
B:v=0
if f==v{c=v
goto a
}
O=int32(*_u8(a,uint32(f)+8))
if uint32(O)<2{c=v
goto a
}
if O!=10{c=1
goto a
}
at= *_i32(a,uint32(f))
au=int32(*_u8(a,uint32(at)+16))
c=base.B2i32(au!=1)
goto a
D:switch P-3{case 0:goto d
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
default:}
Q:d=0
b:c=d^1
goto a
P:aE= *_i32(a,uint32(b))
a6= *_i64(a,uint32(aE)+8)
d=base.B2i32(a6!=0)
goto b
O:az= *_i32(a,uint32(b))
aA= *_i32(a,uint32(az)+20)
aB= *_i32(a,uint32(aA)+72)
if aB==3658{goto R
}
aC=Fn13669(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto c
}
d=aC
goto b
N:ax= *_i32(a,uint32(b))
ay= *_i32(a,uint32(ax)+24)
d=base.B2i32(ay!=0)
goto b
d:d=1
goto b
M:Q= *_i32(a,uint32(b))
R= *_i32(a,uint32(Q)+16)
if 1<uint32(R){goto d
}
w=0
if R==w{d=w
goto b
}
aw=int32(*_u8(a,uint32(Q)+20))
if aw==48{d=w
goto b
}
goto d
L:z= *_f64(a,uint32(b))
if base.F64_ne(z,z)!=0{goto S
}
ae=z
T:if base.F64_ne(ae,float64(0))!=0{goto d
}
goto Q
K:a5= *_i64(a,uint32(b))
d=base.B2i32(a5!=0)
goto b
S:Fn13644(m,18)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
a7= *_f64(a,uint32(b))
ae=a7
goto T
R:d=1
goto b
p:S=16
goto q
r:aI=Fn12783(m,i,T,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
c=aI
goto a
s:aS= *_i32(a,uint32(l0))
return aS
h:a0=Fn12112(m,l0,ac)
a=m.M
a1=m.ExcPending
if a1!=0{goto c
}
y=a0
goto i
U:if c==0{goto V
}
aX=27830836
aY= *(*int32)(unsafe.Add(a,_consts[112]))
aa=aY-1
*(*int32)(unsafe.Add(a,_consts[112]))=aa
ab= *_i32(a,uint32(l1)+36)
if aa==0{goto W
}
X:aZ=int32(*(*uint8)(unsafe.Add(a,_consts[113])))
if aZ!=1{y=ab
goto i
}
ac=ab
goto h
t:if W==34{goto U
}
aT= *_i32(a,uint32(l1)+12)
if c!=0{goto Y
}
X=2
Z: *_i32(a,uint32(l0+aT)+8)=X
return l1+28
Y:X=3
goto Z
u:return l1+56
v: *(*int32)(unsafe.Add(a,_consts[112]))=65536
m.Gophper.Yield(m)
a=m.M
goto w
V:return l1+56
W: *(*int32)(unsafe.Add(a,_consts[112]))=65536
m.Gophper.Yield(m)
a=m.M
goto X
}
func Fn13606(m*base.Module,l0 int32)int32{a:=m.M
var U,V,W,X,Y,g,x,Z,aa,ab,y,ac,ad,ae,z,af int32
var ag,A,ah,B,ai,C,D,j,aj,E,p,k,ak,d,q,h int32
var al,l,F,r,s,G,am,H,an,I,J,e,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,t,ay,u,i,az,aA,b,aB,K,aC int32
var aD,L,aE,aF,n,v,N,w,O,P,Q,R,c,f,S,aG int32
var T,aH int32
var o,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int64
_,_,_=ae,at,aw
U=m.G0
V=m.G4
if U-V<65536{goto g
}
W=m.G0
m.G0=W-32
X= *_i32(a,uint32(l0)+12)
if 1073741824<=uint32(X){goto h
}
i= *_i32(a,uint32(l0)+16)
az= *_i32(a,uint32(i)+24)
aA= *_i32(a,uint32(i)+16)
b=Fn11462(m,(az-int32(uint32(aA^-1)>>30)&1)<<4+48)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i64(a,uint32(b))=34359738369
*_i32(a,uint32(b)+16)=i
K=0
*_i32(a,uint32(b)+12)=K
*_i32(a,uint32(b)+24)=K
aC= *_i32(a,uint32(i)+280)
*_i32(a,uint32(b)+20)=aC
Fn13595(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
L= *_i32(a,uint32(b)+16)
aE=int32(*_u8(a,uint32(i)+19))
if aE&64!=0{goto i
}
j:n= *_i32(a,uint32(L)+24)
if n==0{goto c
}
v=b+32
N=n&7
if N!=0{goto k
}
R=v
l:if uint32((n-1)&268435455)<7{goto c
}
c=R
m:f=0
*_i32(a,uint32(c+120))=f
*_i32(a,uint32(c+104))=f
*_i32(a,uint32(c+88))=f
*_i32(a,uint32(c+72))=f
*_i32(a,uint32(c+56))=f
*_i32(a,uint32(c+40))=f
*_i32(a,uint32(c+24))=f
*_i32(a,uint32(c+8))=f
S=c+128
if S!=v+n<<4{c=S
goto m
}
c:Fn13604(m,b,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
T=b
n:aH=m.G0
m.G0=aH+32
return T
g:base.Wasm_trap_unreachable()
for{}
h:Y=m.G0
g=Y-16
m.G0=g
x= *_i32(a,uint32(l0)+12)
if x<0{goto o
}
y=x
p:if y&1073741824==0{goto q
}
ae=28089768
o=int64(*_u32(a,uint32(l0)+8))
z=0
af=int32(*(*uint8)(unsafe.Add(a,_consts[114])))
if af&4!=0{goto r
}
B= *(*int32)(unsafe.Add(a,_consts[115]))
ai= *(*int32)(unsafe.Add(a,_consts[116]))
C= *_i32(a,uint32(B+(ai|base.I32_wrap_i64(o))<<2))
if C== -1{p=z
goto b
}
D=C
s:j=D+B
aJ= *_i64(a,uint32(j)+16)
if aJ!=o{goto d
}
aj= *_i32(a,uint32(j)+24)
if aj!=0{goto d
}
k=j
e:if k!=0{goto t
}
d=0
u:q= *_i32(a,uint32(l0)+16)
h=Fn13602(m,q)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
l= *_i32(a,uint32(q)+24)
if 0<l{goto v
}
w:e=Fn11439(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
aK= *_i64(a,uint32(d)+40)
*_i64(a,uint32(e)+40)=aK
aL= *_i64(a,uint32(d)+32)
*_i64(a,uint32(e)+32)=aL
aM= *_i64(a,uint32(d)+24)
*_i64(a,uint32(e)+24)=aM
aN= *_i64(a,uint32(d)+16)
*_i64(a,uint32(e)+16)=aN
aO= *_i64(a,uint32(d)+8)
*_i64(a,uint32(e)+8)=aO
aP= *_i64(a,uint32(d))
*_i64(a,uint32(e))=aP
ap= *_i32(a,uint32(d))
aq=Fn13606(m,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(e))=aq
as= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(h)+12)=as
aQ=int64(*_u32(a,uint32(h)+8))
*_i32(a,uint32(g)+8)=13
*_i32(a,uint32(g))=e
at=Fn13300(m,28089768,aQ,g)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
u=h
f:m.G0=g+16
T=u
goto n
x:av= *_i32(a,uint32(l0)+16)
aw=Fn11547(m,g,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
t= *_i32(a,uint32(g))
ay= *_i32(a,uint32(t)+4)
*_i32(a,uint32(t)+4)=ay|256
u=t
goto f
o:Z=Fn13494(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto x
}
ab= *_i32(a,uint32(l0)+12)
y=ab
goto p
a:return 0
q:ac=Fn13606(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
u=ac
goto f
b:k=p
goto e
r:aI=int64(*(*uint32)(unsafe.Add(a,_consts[117])))
if uint64(o)<uint64(aI){goto y
}
z:k=0
goto e
y:ag= *(*int32)(unsafe.Add(a,_consts[115]))
A=ag+base.I32_wrap_i64(o)<<4
ah=int32(*_u8(a,uint32(A)+8))
if ah!=0{p=A
goto b
}
goto z
A:p=z
goto b
d:E= *_i32(a,uint32(j)+12)
if E!= -1{D=E
goto s
}
goto A
t:ak= *_i32(a,uint32(k))
d=ak
goto u
v:F=4
r=l<<2-F
s=l<<(uint(F)%32)+h+28
G=l+1
B: *_i64(a,uint32(s-4))=0
am= *_i32(a,uint32(q)+224)
H= *_i32(a,uint32(am+r))
if H!=0{goto C
}
D:I=1
J=G-I
if uint32(I)<uint32(J){r=r-4
s=s-16
G=J
goto B
}
goto w
C:an= *_i32(a,uint32(H))
*_i32(a,uint32(h+32+(an-32)&-16)+12)=5
goto D
i:aF= *_i32(a,uint32(L)+24)
*_i64(a,uint32(b+aF<<4+40))=0
goto j
k:w=v
O=N
E: *_i32(a,uint32(w+8))=0
P=w+16
Q=O-1
if Q!=0{w=P
O=Q
goto E
}
R=P
goto l
}
func Fn14269(m*base.Module,l0 int32){a:=m.M
var b,D,d,V,W,X,E,Y,o,p,f,u,k,v,F,q int32
var Z,aa,ab,ac,g,c,h,i,ad,l,j,n,w,x,y,z int32
var G,H,e,I,ae,r,J,A,K,L,N,B,O,af,ag,ah int32
var ai,s,P,Q,aj,R,S,ak,al,am,t,T,C,U,an,ao int32
var ap,aq,ar,as int32
var at,au,av,aw int64
_,_,_,_,_,_,_=Y,ab,ag,ak,am,ao,ar
b=0
D=1
*(*int32)(unsafe.Add(a,_consts[118]))=D
d= *(*int32)(unsafe.Add(a,_consts[119]))
if d!=l0{goto e
}
U=l0
f: *(*int32)(unsafe.Add(a,_consts[124]))=U
return
g:aq= *(*int32)(unsafe.Add(a,_consts[123]))
ar=Fn37951(m,9722571,24,1,aq)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
h:an= *(*int32)(unsafe.Add(a,_consts[123]))
ao=Fn37951(m,9722571,24,1,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
e:V= *(*int32)(unsafe.Add(a,_consts[120]))
if V!=1{goto i
}
E=D
j:Y=base.B2i32(l0<d)
o= *(*int32)(unsafe.Add(a,_consts[121]))
if E==0{goto k
}
p=0
if o<=p{g=p
c=b
h=b
i=b
goto a
}
f= *_i32(a,uint32(o<<2)+uint32(_consts[125]))
if l0<d{g=p
c=f
h=b
i=b
goto a
}
if f==0{g=p
c=f
h=b
i=b
goto a
}
u=1
k=Fn37997(m,f)
a=m.M
v=k<<(uint(u)%32)+2
if uint32(v)<=uint32(u){goto l
}
F=v
m:q=Fn38022(m,F)
a=m.M
if q!=0{goto n
}
aa= *(*int32)(unsafe.Add(a,_consts[123]))
ab=Fn37951(m,9722571,24,1,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
i:Fn14256(m)
a=m.M
W=m.ExcPending
if W==0{X= *(*int32)(unsafe.Add(a,_consts[120]))
E=base.B2i32(X==1)
goto j
}
b:return
a:ad= *(*int32)(unsafe.Add(a,_consts[122]))
if d<l0{goto o
}
l=d
p:if l0<d{goto q
}
j=d
r:n=l-j
w=h+n
x=w+1
if uint32(i)<uint32(x){goto s
}
e=g
I=i
t:if n!=0{goto u
}
v:ae=0
*_u8(a,uint32(e+w))=uint8(ae)
if d<=l0{goto d
}
if c==0{goto d
}
r=Fn37997(m,c)
a=m.M
J=r+x
if uint32(I)<uint32(J){goto w
}
B=e
x:O=B+w
if r!=0{goto y
}
z:af=0
*_u8(a,uint32(r+O))=uint8(af)
Fn38023(m,c)
a=m.M
s=B
c:P= *(*int32)(unsafe.Add(a,_consts[121]))
Q=1
*(*int32)(unsafe.Add(a,_consts[126]))=P-Q
*_i32(a,uint32(P<<2)+uint32(_consts[125]))=s
aj= *(*int32)(unsafe.Add(a,_consts[127]))
R=aj-l+Q
if R!=0{goto A
}
B:ak=28158652
al= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=al-n
am=28158648
t= *(*int32)(unsafe.Add(a,_consts[119]))
if t<j{goto C
}
T=j
D:if t<l{goto E
}
C=t-n
F: *(*int32)(unsafe.Add(a,_consts[119]))=C
U=C
goto f
k:g=0
c=b
h=b
i=b
goto a
l:F=u
goto m
n:if k!=0{goto G
}
H:Z=0
*_u8(a,uint32(q+k))=uint8(Z)
g=q
c=f
h=k
i=v
goto a
G:base.MemoryCopy(m,q,f,k)
goto H
o:l=l0
goto p
q:j=l0
goto r
s:y=1
z=x<<(uint(y)%32)
if uint32(z)<=uint32(y){goto I
}
G=z
J:H=Fn38025(m,g,G)
a=m.M
if H==0{goto h
}
e=H
I=z
goto t
I:G=y
goto J
u:base.MemoryCopy(m,e+h,j+ad,n)
goto v
d:if c!=0{goto K
}
if o==10{goto L
}
*(*int32)(unsafe.Add(a,_consts[121]))=o+1
s=e
goto c
w:A=1
K=J<<(uint(A)%32)
if uint32(K)<=uint32(A){goto M
}
L=K
N:N=Fn38025(m,e,L)
a=m.M
if N==0{goto g
}
B=N
goto x
M:L=A
goto N
y:base.MemoryCopy(m,O,c,r)
goto z
K:Fn38023(m,c)
a=m.M
s=e
goto c
L:ag=28158756
ah= *(*int32)(unsafe.Add(a,_consts[128]))
Fn38023(m,ah)
a=m.M
at= *(*int64)(unsafe.Add(a,_consts[129]))
*(*int64)(unsafe.Add(a,_consts[128]))=at
au= *(*int64)(unsafe.Add(a,_consts[130]))
*(*int64)(unsafe.Add(a,_consts[131]))=au
av= *(*int64)(unsafe.Add(a,_consts[132]))
*(*int64)(unsafe.Add(a,_consts[133]))=av
aw= *(*int64)(unsafe.Add(a,_consts[134]))
*(*int64)(unsafe.Add(a,_consts[135]))=aw
ai= *(*int32)(unsafe.Add(a,_consts[136]))
*(*int32)(unsafe.Add(a,_consts[137]))=ai
s=e
goto c
A:S= *(*int32)(unsafe.Add(a,_consts[122]))
base.MemoryCopy(m,S+j,S+l,R)
goto B
C:T=t
goto D
E:C=T
goto F
}
func Fn14915(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Q,C,s,b,aT,R,S,aU,D,aV,E,T,aW,U,V,x int32
var W,aX,X,i,Y,Z,aY,aa,ab,ac,ad,F,ae,y,af,G int32
var c,ag,d,e,ah,H,ai,aZ,a0,aj,ak,z,al,I,am,an int32
var ao,J,a1,a2,t,ap,A,aq,ar,as,j,at,au,av,aw,ax int32
var u,k,a3,a4,ay,K,l,a5,a6,az,f,B,aA,aB,aC,aD int32
var aE,n,aF,aG,aH,aI,aJ,v,o,a7,a8,aK,L,p,a9,ba int32
var aL,N,aM,q,w,bb,bc,aN,r,O,bd,be,aO,g,h,aP int32
var aQ,P,aR int32
var aS,bf,bg int64
Q= *_i32(a,uint32(l0)+188)
C= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l0)+4)
b=l1-s
aT= *_i32(a,uint32(l0)+184)
R=int32(1)<<(uint(aT)%32)
if uint32(R)<uint32(b-C){goto l
}
S=C
m:aU= *_i32(a,uint32(l0)+24)
if aU!=0{goto n
}
D=S
o:aV= *_i32(a,uint32(l0)+196)
E= *_i32(a,uint32(l0)+12)
T= *_i32(a,uint32(l0)+8)
aW= *_i32(a,uint32(l0)+192)
aS=base.I64_extend_i32_u(64-aW)
U= *_i32(a,uint32(l0)+92)
V= *_i32(a,uint32(l0)+100)
x= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(x){goto d
}
W= -1
aX= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(x){goto p
}
X=b
q:i=x
r:Y=2
bf= *_i64(a,uint32(i+s))
Z=U+base.I32_wrap_i64(int64(uint64(bf*-3523014627271114752)>>(uint(aS)%64)))<<(uint(Y)%32)
aY= *_i32(a,uint32(Z))
*_i32(a,uint32(V+i&int32(int64(W<<(uint(Q)%32))^int64(W))<<(uint(Y)%32)))=aY
*_i32(a,uint32(Z))=i
if aX!=0{goto d
}
if i!=X-1{i=i+1
goto r
}
d: *_i32(a,uint32(l0)+28)=b
bg= *_i64(a,uint32(l1))
aa= *_i32(a,uint32(U+base.I32_wrap_i64(int64(uint64(bg*-3523014627271114752)>>(uint(aS)%64)))<<2))
if uint32(aa)<uint32(D){P=3
goto e
}
ab=int32(1)<<(uint(Q)%32)
ac=b-ab
if uint32(ac)<=uint32(b){goto s
}
ad=0
t:F=1
ae=E+T
y=s+E
af=4
G=3
c=l1+af
ag=l2-G
d=aa
e=G
ah=F<<(uint(aV)%32)
u:if uint32(E)<=uint32(d){goto v
}
J=d+T
a1= *_i32(a,uint32(J))
a2= *_i32(a,uint32(l1))
if a1!=a2{h=e
goto a
}
t=J+4
ap=c+(ae-t)
if uint32(ap)<uint32(l2){goto w
}
A=l2
x:aq=A-3
if uint32(c)<uint32(aq){goto y
}
u=t
k=c
z:if uint32(A-1)<=uint32(k){K=u
l=k
goto f
}
a3=int32(*_u16(a,uint32(u)))
a4=int32(*_u16(a,uint32(k)))
if a3!=a4{K=u
l=k
goto f
}
ay=2
K=u+ay
l=k+ay
f:if uint32(l)<uint32(A){goto A
}
az=l
B:f=az-c
g:if ae==f+t{goto C
}
aM=f
D:g=aM+4
b:if uint32(g)<=uint32(e){h=e
goto a
}
*_i32(a,uint32(l3))=b+G-d
if l1+g==l2{P=g
goto e
}
h=g
a:if uint32(d)<=uint32(ad){goto E
}
aP=ah-1
if aP==0{goto F
}
aQ= *_i32(a,uint32(V+d&(ab-F)<<2))
if uint32(D)<=uint32(aQ){d=aQ
e=h
ah=aP
goto u
}
P=h
e:return P
l:S=b-R
goto m
n:D=C
goto o
p:X=x
goto q
s:ad=ac
goto t
h:if uint32(l2-F)<=uint32(q){r=q
O=w
goto i
}
bb=int32(*_u16(a,uint32(w)))
bc=int32(*_u16(a,uint32(q)))
if bb!=bc{r=q
O=w
goto i
}
aN=2
r=q+aN
O=w+aN
i:if uint32(r)<uint32(l2){goto G
}
aO=r
H:g=aO-l1
goto b
I:g=int32(uint32(base.I32_ctz(aj^ak))>>3)
goto b
v:H=d+s
ai=3
aZ= *_i32(a,uint32(H+e-ai))
a0= *_i32(a,uint32(l1+e-ai))
if aZ!=a0{h=e
goto a
}
if uint32(ag)<=uint32(l1){goto J
}
aj= *_i32(a,uint32(H))
ak= *_i32(a,uint32(l1))
if aj!=ak{goto I
}
z=0
K:al=z+(d+(s+af))
I=c+z
if uint32(ag)<=uint32(I){q=I
w=al
goto h
}
am=z+4
an= *_i32(a,uint32(al))
ao= *_i32(a,uint32(I))
if an==ao{z=am
goto K
}
g=int32(uint32(base.I32_ctz(ao^an))>>3)+am
goto b
J:q=l1
w=H
goto h
L:f=int32(uint32(base.I32_ctz(ar^as))>>3)
goto g
w:A=ap
goto x
y:ar= *_i32(a,uint32(t))
as= *_i32(a,uint32(c))
if ar!=as{goto L
}
aR=8
j=0
M:at=j+(l1+aR)
if uint32(aq)<=uint32(at){goto N
}
au=j+4
av= *_i32(a,uint32(j+(J+aR)))
aw= *_i32(a,uint32(at))
if av==aw{j=au
goto M
}
f=int32(uint32(base.I32_ctz(aw^av))>>3)+au
goto g
N:ax=4
u=t+j+ax
k=c+j+ax
goto z
A:a5=int32(*_u8(a,uint32(K)))
a6=int32(*_u8(a,uint32(l)))
az=l+base.B2i32(a5==a6)
goto B
C:B=c+f
aA=l2-3
if uint32(aA)<=uint32(B){goto O
}
aB= *_i32(a,uint32(y))
aC= *_i32(a,uint32(B))
if aB!=aC{goto P
}
aD=4
aE=c+f
n=0
Q:aF=aE+aD+n
if uint32(aA)<=uint32(aF){goto R
}
aG=n+4
aH= *_i32(a,uint32(n+(y+aD)))
aI= *_i32(a,uint32(aF))
if aH==aI{n=aG
goto Q
}
N=int32(uint32(base.I32_ctz(aH^aI))>>3)+aG
j:aM=N+f
goto D
P:N=int32(uint32(base.I32_ctz(aB^aC))>>3)
goto j
c:if uint32(p)<uint32(l2){goto S
}
aL=p
T:N=aL-B
goto j
k:if uint32(l2-1)<=uint32(o){L=v
p=o
goto c
}
a7=int32(*_u16(a,uint32(v)))
a8=int32(*_u16(a,uint32(o)))
if a7!=a8{L=v
p=o
goto c
}
aK=2
L=v+aK
p=o+aK
goto c
O:v=y
o=B
goto k
R:aJ=4
v=y+n+aJ
o=aE+n+aJ
goto k
S:a9=int32(*_u8(a,uint32(L)))
ba=int32(*_u8(a,uint32(p)))
aL=p+base.B2i32(a9==ba)
goto T
G:bd=int32(*_u8(a,uint32(O)))
be=int32(*_u8(a,uint32(r)))
aO=r+base.B2i32(bd==be)
goto H
E:return h
F:return h
}
func Fn14916(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Q,C,s,b,aT,R,S,aU,D,aV,E,T,aW,U,V,x int32
var W,aX,X,i,Y,Z,aY,aa,ab,ac,ad,F,ae,y,af,G int32
var c,ag,d,e,ah,H,ai,aZ,a0,aj,ak,z,al,I,am,an int32
var ao,J,a1,a2,t,ap,A,aq,ar,as,j,at,au,av,aw,ax int32
var u,k,a3,a4,ay,K,l,a5,a6,az,f,B,aA,aB,aC,aD int32
var aE,n,aF,aG,aH,aI,aJ,v,o,a7,a8,aK,L,p,a9,ba int32
var aL,N,aM,q,w,bb,bc,aN,r,O,bd,be,aO,g,h,aP int32
var aQ,P,aR int32
var aS,bf,bg int64
Q= *_i32(a,uint32(l0)+188)
C= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l0)+4)
b=l1-s
aT= *_i32(a,uint32(l0)+184)
R=int32(1)<<(uint(aT)%32)
if uint32(R)<uint32(b-C){goto l
}
S=C
m:aU= *_i32(a,uint32(l0)+24)
if aU!=0{goto n
}
D=S
o:aV= *_i32(a,uint32(l0)+196)
E= *_i32(a,uint32(l0)+12)
T= *_i32(a,uint32(l0)+8)
aW= *_i32(a,uint32(l0)+192)
aS=base.I64_extend_i32_u(64-aW)
U= *_i32(a,uint32(l0)+92)
V= *_i32(a,uint32(l0)+100)
x= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(x){goto d
}
W= -1
aX= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(x){goto p
}
X=b
q:i=x
r:Y=2
bf= *_i64(a,uint32(i+s))
Z=U+base.I32_wrap_i64(int64(uint64(bf*-3523014627193847808)>>(uint(aS)%64)))<<(uint(Y)%32)
aY= *_i32(a,uint32(Z))
*_i32(a,uint32(V+i&int32(int64(W<<(uint(Q)%32))^int64(W))<<(uint(Y)%32)))=aY
*_i32(a,uint32(Z))=i
if aX!=0{goto d
}
if i!=X-1{i=i+1
goto r
}
d: *_i32(a,uint32(l0)+28)=b
bg= *_i64(a,uint32(l1))
aa= *_i32(a,uint32(U+base.I32_wrap_i64(int64(uint64(bg*-3523014627193847808)>>(uint(aS)%64)))<<2))
if uint32(aa)<uint32(D){P=3
goto e
}
ab=int32(1)<<(uint(Q)%32)
ac=b-ab
if uint32(ac)<=uint32(b){goto s
}
ad=0
t:F=1
ae=E+T
y=s+E
af=4
G=3
c=l1+af
ag=l2-G
d=aa
e=G
ah=F<<(uint(aV)%32)
u:if uint32(E)<=uint32(d){goto v
}
J=d+T
a1= *_i32(a,uint32(J))
a2= *_i32(a,uint32(l1))
if a1!=a2{h=e
goto a
}
t=J+4
ap=c+(ae-t)
if uint32(ap)<uint32(l2){goto w
}
A=l2
x:aq=A-3
if uint32(c)<uint32(aq){goto y
}
u=t
k=c
z:if uint32(A-1)<=uint32(k){K=u
l=k
goto f
}
a3=int32(*_u16(a,uint32(u)))
a4=int32(*_u16(a,uint32(k)))
if a3!=a4{K=u
l=k
goto f
}
ay=2
K=u+ay
l=k+ay
f:if uint32(l)<uint32(A){goto A
}
az=l
B:f=az-c
g:if ae==f+t{goto C
}
aM=f
D:g=aM+4
b:if uint32(g)<=uint32(e){h=e
goto a
}
*_i32(a,uint32(l3))=b+G-d
if l1+g==l2{P=g
goto e
}
h=g
a:if uint32(d)<=uint32(ad){goto E
}
aP=ah-1
if aP==0{goto F
}
aQ= *_i32(a,uint32(V+d&(ab-F)<<2))
if uint32(D)<=uint32(aQ){d=aQ
e=h
ah=aP
goto u
}
P=h
e:return P
l:S=b-R
goto m
n:D=C
goto o
p:X=x
goto q
s:ad=ac
goto t
h:if uint32(l2-F)<=uint32(q){r=q
O=w
goto i
}
bb=int32(*_u16(a,uint32(w)))
bc=int32(*_u16(a,uint32(q)))
if bb!=bc{r=q
O=w
goto i
}
aN=2
r=q+aN
O=w+aN
i:if uint32(r)<uint32(l2){goto G
}
aO=r
H:g=aO-l1
goto b
I:g=int32(uint32(base.I32_ctz(aj^ak))>>3)
goto b
v:H=d+s
ai=3
aZ= *_i32(a,uint32(H+e-ai))
a0= *_i32(a,uint32(l1+e-ai))
if aZ!=a0{h=e
goto a
}
if uint32(ag)<=uint32(l1){goto J
}
aj= *_i32(a,uint32(H))
ak= *_i32(a,uint32(l1))
if aj!=ak{goto I
}
z=0
K:al=z+(d+(s+af))
I=c+z
if uint32(ag)<=uint32(I){q=I
w=al
goto h
}
am=z+4
an= *_i32(a,uint32(al))
ao= *_i32(a,uint32(I))
if an==ao{z=am
goto K
}
g=int32(uint32(base.I32_ctz(ao^an))>>3)+am
goto b
J:q=l1
w=H
goto h
L:f=int32(uint32(base.I32_ctz(ar^as))>>3)
goto g
w:A=ap
goto x
y:ar= *_i32(a,uint32(t))
as= *_i32(a,uint32(c))
if ar!=as{goto L
}
aR=8
j=0
M:at=j+(l1+aR)
if uint32(aq)<=uint32(at){goto N
}
au=j+4
av= *_i32(a,uint32(j+(J+aR)))
aw= *_i32(a,uint32(at))
if av==aw{j=au
goto M
}
f=int32(uint32(base.I32_ctz(aw^av))>>3)+au
goto g
N:ax=4
u=t+j+ax
k=c+j+ax
goto z
A:a5=int32(*_u8(a,uint32(K)))
a6=int32(*_u8(a,uint32(l)))
az=l+base.B2i32(a5==a6)
goto B
C:B=c+f
aA=l2-3
if uint32(aA)<=uint32(B){goto O
}
aB= *_i32(a,uint32(y))
aC= *_i32(a,uint32(B))
if aB!=aC{goto P
}
aD=4
aE=c+f
n=0
Q:aF=aE+aD+n
if uint32(aA)<=uint32(aF){goto R
}
aG=n+4
aH= *_i32(a,uint32(n+(y+aD)))
aI= *_i32(a,uint32(aF))
if aH==aI{n=aG
goto Q
}
N=int32(uint32(base.I32_ctz(aH^aI))>>3)+aG
j:aM=N+f
goto D
P:N=int32(uint32(base.I32_ctz(aB^aC))>>3)
goto j
c:if uint32(p)<uint32(l2){goto S
}
aL=p
T:N=aL-B
goto j
k:if uint32(l2-1)<=uint32(o){L=v
p=o
goto c
}
a7=int32(*_u16(a,uint32(v)))
a8=int32(*_u16(a,uint32(o)))
if a7!=a8{L=v
p=o
goto c
}
aK=2
L=v+aK
p=o+aK
goto c
O:v=y
o=B
goto k
R:aJ=4
v=y+n+aJ
o=aE+n+aJ
goto k
S:a9=int32(*_u8(a,uint32(L)))
ba=int32(*_u8(a,uint32(p)))
aL=p+base.B2i32(a9==ba)
goto T
G:bd=int32(*_u8(a,uint32(O)))
be=int32(*_u8(a,uint32(r)))
aO=r+base.B2i32(bd==be)
goto H
E:return h
F:return h
}
func Fn15339(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var J,K,L,d,e,N,O,P,Q,R,c,n,S,T,o,g int32
var U,h,v,i,w,V,x,j,y,k,W,z,A,p,B,X int32
var q,Y,Z,aa,C,ab,ac,r,s,ad,ae,af,ag,b,ah,ai int32
var aj,ak,al,am,D,an,f,t,ao,E,F,G,H,l,I,u int32
var ap,aq,ar int32
J=m.G0
K=m.G4
if J-K<65536{goto i
}
L=m.G0
m.G0=L-32
if l0==0{goto a
}
d= *_i32(a,uint32(l0)+52)
if d==0{goto a
}
e= *_i32(a,uint32(d)+16)
if e==0{goto e
}
N= *_i32(a,uint32(e)+4)
if N!=l3{goto e
}
if l3==3{goto f
}
O= *_i32(a,uint32(l0)+32)
if O!=0{goto f
}
j:ae= *_i32(a,uint32(d)+32)
af=Fn15388(m,ae,l1,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
b=af
k:if b==0{goto l
}
if e==0{goto m
}
ai= *_i32(a,uint32(l0)+216)
switch ai-1{case 0:goto n
case 1:goto o
default:}
D= *_i32(a,uint32(l0)+52)
if D!=0{f=D
goto c
}
an= *_i32(a,uint32(l0)+8)
f=an
c:t= *_i32(a,uint32(f)+16)
if t==0{goto p
}
*_i32(a,uint32(b)+28)=t
*_i32(a,uint32(t)+24)=b
q: *_i32(a,uint32(b)+20)=f
*_i32(a,uint32(f)+16)=b
ao= *_i32(a,uint32(b)+4)
if ao==3{goto d
}
E= *_i32(a,uint32(l0)+36)
if E==0{goto d
}
F=65535
G= *_i32(a,uint32(E)+28)
if uint32(F)<=uint32(G){goto r
}
H=G
s: *_u16(a,uint32(b)+56)=uint16(H)
d: *_i32(a,uint32(l0)+260)=l2
*_i32(a,uint32(l0)+264)=l2+1
l=b
t:if l3!=3{goto a
}
I= *_i32(a,uint32(l0)+36)
if I==0{goto a
}
u= *_i32(a,uint32(I)+28)
if uint32(u)<=65534{goto u
}
ap=65535
*_u16(a,uint32(l)+56)=uint16(ap)
aq=int32(*_u8(a,uint32(l0)+362))
if aq&64==0{goto a
}
*_i32(a,uint32(l)+52)=u
a:ar=m.G0
m.G0=ar+32
return
i:base.Wasm_trap_unreachable()
for{}
f:c= *_i32(a,uint32(e)+40)
if c!=0{goto v
}
w:Fn15278(m,l0,1,8482947)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto a
e:if l3!=3{goto j
}
P= *_i32(a,uint32(d)+32)
Q=Fn15335(m,l0,P,l1,l2)
a=m.M
R=m.ExcPending
if R==0{b=Q
goto k
}
b:return
x:T=int32(*_u8(a,uint32(l0)+362))
if T&8!=0{goto y
}
o=10000000
z:if l2<=o{goto A
}
B:Fn15278(m,l0,114,9304753)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
goto a
v:n= *_i32(a,uint32(l0)+264)
if 0<n{goto x
}
goto w
C:h=l2+g
if h<n{goto D
}
if 1073741823<uint32(h){goto E
}
v=h<<1
F:if uint32(h)<21{goto G
}
i=v
H:w=e+44
if w!=c{goto I
}
J:X= *(*int32)(unsafe.Add(a,_consts[138]))
q=m.T0[X].(func(*base.Module,int32)int32)(m,i)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if q==0{goto K
}
if g!=0{goto L
}
M: *_i32(a,uint32(w))=0
r=q
N: *_i32(a,uint32(e)+40)=r
*_i32(a,uint32(l0)+264)=i
s=r
O:if l2!=0{goto P
}
Q:ad=0
*_u8(a,uint32(s+h))=uint8(ad)
*_i32(a,uint32(l0)+260)=h
l=e
goto t
y:o=1000000000
goto z
A:g= *_i32(a,uint32(l0)+260)
if g<=o-l2{goto C
}
goto B
D:s=c
goto O
E:v=2147483647
goto F
G:i=40
goto H
g:aa= *(*int32)(unsafe.Add(a,_consts[139]))
C=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,c,i)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if C!=0{r=C
goto N
}
Fn15273(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
goto a
I:if n!=g+1{goto g
}
V= *_i32(a,uint32(l0)+296)
x= -1
if c==0{p=x
goto h
}
j=V
R:if j==0{p=x
goto h
}
y= *_i32(a,uint32(j)+16)
if y!=0{goto S
}
T:A= *_i32(a,uint32(j)+20)
if A!=0{j=A
goto R
}
p=0
h:B=p
U:if B==0{goto g
}
goto J
S:k=y
V:if uint32(c)<uint32(k+20){goto W
}
W= *_i32(a,uint32(k)+4)
if!(uint32(W)<uint32(c)){B=1
goto U
}
W:z= *_i32(a,uint32(k))
if z!=0{k=z
goto V
}
goto T
K:Fn15273(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
goto a
L:base.MemoryCopy(m,q,c,g)
goto M
P:base.MemoryCopy(m,s+g,l1,l2)
goto Q
l:Fn15273(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
goto a
m: *_i32(a,uint32(d)+16)=b
*_i32(a,uint32(d)+12)=b
*_i32(a,uint32(b)+20)=d
goto d
o:al= *_i32(a,uint32(l0)+8)
am= *_i32(a,uint32(al)+48)
f=am
goto c
n:aj= *_i32(a,uint32(l0)+8)
ak= *_i32(a,uint32(aj)+44)
f=ak
goto c
p: *_i32(a,uint32(f)+12)=b
goto q
r:H=F
goto s
u: *_u16(a,uint32(l)+56)=uint16(u)
goto a
}
func Fn15344(m*base.Module){a:=m.M
var u,L,N,O,P,e,Q,l,R,S,f,T,n,U,V,W int32
var X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,g,v int32
var w,o,x,y,z,A,h,al,p,i,am,B,C,D,E,j int32
var k,F,q,an,r,G,s,t,ao,H,ap,I,d,J,K int32
var c,b int64
_,_,_,_=O,P,R,S
u=0
L=int32(*(*uint8)(unsafe.Add(a,_consts[140])))
if L==u{goto b
}
c:return
b:Fn15107(m)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
O=28159904
P=28159900
e= *(*int32)(unsafe.Add(a,_consts[141]))
Q= *(*int32)(unsafe.Add(a,_consts[142]))
l=e^Q
*(*int32)(unsafe.Add(a,_consts[142]))=base.I32_rotl(l,int32(13))
*(*int32)(unsafe.Add(a,_consts[141]))=l<<9^base.I32_rotl(e,int32(26))^l
*(*int32)(unsafe.Add(a,_consts[143]))=(e*-957401248|int32(uint32(e*-1640531525)>>27))*5
R=28159904
S=28159900
f= *(*int32)(unsafe.Add(a,_consts[141]))
T= *(*int32)(unsafe.Add(a,_consts[142]))
n=f^T
*(*int32)(unsafe.Add(a,_consts[142]))=base.I32_rotl(n,int32(13))
*(*int32)(unsafe.Add(a,_consts[141]))=n<<9^base.I32_rotl(f,int32(26))^n
c=0
*(*int64)(unsafe.Add(a,_consts[144]))=c
*(*int32)(unsafe.Add(a,_consts[145]))=(f*-957401248|int32(uint32(f*-1640531525)>>27))*5
*(*int64)(unsafe.Add(a,_consts[146]))=c
*(*int64)(unsafe.Add(a,_consts[147]))=c
*(*int64)(unsafe.Add(a,_consts[148]))=c
*(*int64)(unsafe.Add(a,_consts[149]))=c
*(*int64)(unsafe.Add(a,_consts[150]))=c
*(*int32)(unsafe.Add(a,_consts[151]))=0
U= *(*int32)(unsafe.Add(a,_consts[152]))
*(*int32)(unsafe.Add(a,_consts[153]))=U
V= *(*int32)(unsafe.Add(a,_consts[154]))
*(*int32)(unsafe.Add(a,_consts[155]))=V
W= *(*int32)(unsafe.Add(a,_consts[156]))
*(*int32)(unsafe.Add(a,_consts[157]))=W
X= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[159]))=X
Y= *(*int32)(unsafe.Add(a,_consts[160]))
*(*int32)(unsafe.Add(a,_consts[161]))=Y
Z= *(*int32)(unsafe.Add(a,_consts[162]))
*(*int32)(unsafe.Add(a,_consts[163]))=Z
aa= *(*int32)(unsafe.Add(a,_consts[164]))
*(*int32)(unsafe.Add(a,_consts[165]))=aa
ab= *(*int32)(unsafe.Add(a,_consts[166]))
*(*int32)(unsafe.Add(a,_consts[167]))=ab
ac= *(*int32)(unsafe.Add(a,_consts[168]))
*(*int32)(unsafe.Add(a,_consts[169]))=ac
ad= *(*int32)(unsafe.Add(a,_consts[170]))
*(*int32)(unsafe.Add(a,_consts[171]))=ad
ae= *(*int32)(unsafe.Add(a,_consts[172]))
*(*int32)(unsafe.Add(a,_consts[173]))=ae
af= *(*int32)(unsafe.Add(a,_consts[174]))
*(*int32)(unsafe.Add(a,_consts[175]))=af
ag= *(*int32)(unsafe.Add(a,_consts[176]))
*(*int32)(unsafe.Add(a,_consts[177]))=ag
ah= *(*int32)(unsafe.Add(a,_consts[178]))
*(*int32)(unsafe.Add(a,_consts[179]))=ah
ai= *(*int32)(unsafe.Add(a,_consts[180]))
*(*int32)(unsafe.Add(a,_consts[181]))=ai
aj= *(*int32)(unsafe.Add(a,_consts[182]))
*(*int32)(unsafe.Add(a,_consts[183]))=aj
ak= *(*int32)(unsafe.Add(a,_consts[184]))
*(*int32)(unsafe.Add(a,_consts[185]))=ak
*(*int64)(unsafe.Add(a,_consts[186]))=9218868437227405312
*(*int64)(unsafe.Add(a,_consts[187]))=9221120237041090560
*(*int64)(unsafe.Add(a,_consts[188]))= -4503599627370496
b= -1
*(*int64)(unsafe.Add(a,_consts[189]))=b
*(*int64)(unsafe.Add(a,_consts[190]))=b
*(*int64)(unsafe.Add(a,_consts[191]))=b
*(*int64)(unsafe.Add(a,_consts[192]))=b
*(*int64)(unsafe.Add(a,_consts[193]))=b
*(*int64)(unsafe.Add(a,_consts[194]))=b
*(*int64)(unsafe.Add(a,_consts[195]))=b
*(*int64)(unsafe.Add(a,_consts[196]))=b
g=u
e:v= *_i32(a,uint32(g<<3)+uint32(_consts[197]))
w=int32(*_u8(a,uint32(v)))
if w!=0{goto f
}
h=5
g:al=int32(*_u8(a,uint32(h)+uint32(_consts[189])))
if al==255{goto h
}
p=h
i:if p<=62{goto j
}
i=0
k:am=int32(*_u8(a,uint32(i)+uint32(_consts[189])))
if am!=255{p=i
goto i
}
B=i+28160752
l: *_u8(a,uint32(B))=uint8(g)
C=g+1
if C!=27{g=C
goto e
}
D=10374
*(*int32)(unsafe.Add(a,_consts[198]))=D
E=1
*(*int32)(unsafe.Add(a,_consts[199]))=E
*(*int32)(unsafe.Add(a,_consts[200]))=E
*(*int32)(unsafe.Add(a,_consts[201]))=D
j=9278126
k=0
Fn37763(m)
a=m.M
F=Fn37989(m,j,61)
a=m.M
if j==F{goto m
}
q=F-j
an=int32(*_u8(a,uint32(q)+uint32(_consts[202])))
if an!=0{d=k
goto a
}
r= *(*int32)(unsafe.Add(a,_consts[203]))
if r==0{d=k
goto a
}
G= *_i32(a,uint32(r))
if G==0{d=k
goto a
}
s=G
t=r+4
n:ao=Fn38000(m,j,s,q)
a=m.M
if ao==0{goto o
}
p:I= *_i32(a,uint32(t))
if I!=0{s=I
t=t+4
goto n
}
d=k
a:J=d
q:if J!=0{goto r
}
s:K=1
*(*uint8)(unsafe.Add(a,_consts[140]))=uint8(K)
*(*uint8)(unsafe.Add(a,_consts[204]))=uint8(K)
goto c
d:return
f:o=v+1
x=w
y=5381
t:z=y*33+x&255
A=int32(*_u8(a,uint32(o)))
if A!=0{o=o+1
x=A
y=z
goto t
}
h=z&63
goto g
h:B=h+28160752
goto l
j:i=p+1
goto k
m:J=0
goto q
u:d=H+1
goto a
o:H=s+q
ap=int32(*_u8(a,uint32(H)))
if ap==61{goto u
}
goto p
r: *(*int32)(unsafe.Add(a,_consts[205]))=1
goto s
}
func Fn15522(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bp,b,k,ac,ad,ae,bq,af,ag,ah,br,r,bs,ai,aj,ak int32
var al,bt,am,an,ao,bu,s,t,bv,bw,ap,bx,u,by,bz,v int32
var bA,aq,d,ar,as,w,o,at,au,bB,av,aw,ax,ay,bC,az int32
var aA,aB,bD,x,y,bE,bF,bG,z,bH,bI,p,B,C,aC,bJ int32
var aD,l,g,aE,aF,aG,aH,aI,aJ,D,aK,aL,E,aM,aN,F int32
var aO,aP,aQ,aR,G,H,I,J,aS,aT,K,aU,aV,aW,e,aX int32
var L,aY,bK,bL,bM,bN,bO,bP,aZ,N,O,a0,bQ,h,a1,n int32
var i,a2,a3,a4,a5,a6,a7,P,a8,a9,Q,ba,bb,R,bc,bd int32
var be,bf,S,T,U,V,bg,bh,W,bi,bj,bk,f,bl,X,bm int32
var bR,bS,bT,bU,bV,bW,bn,Y,Z,bo,bX,j,A,bY,bZ,b0 int32
var b1,b2,aa,b3,b4,b5,q,b6,ab,b7,b8,c int32
_,_,_,_,_=bv,by,bE,bH,bY
bp=m.G0
b=bp-80
m.G0=b
k=1
switch l3-5{case 0:goto y
case 1:goto z
default:c=k
case 5:goto A
}
a:m.G0=b+80
return c
h:b7= *(*int32)(unsafe.Add(a,_consts[206]))
m.T0[b7].(func(*base.Module,int32))(m,v)
a=m.M
b8=m.ExcPending
if b8!=0{goto b
}
c=ab
goto a
B:if l0!=0{goto C
}
q=0
Fn15147(m,q,q,q,23,q)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
c=q
goto a
A:aD= *_i32(a,uint32(l1)+44)
if aD==0{goto m
}
l= *_i32(a,uint32(aD)+36)
if l==0{goto m
}
g=0
if l==g{h=g
goto c
}
if l4==0{h=g
goto c
}
aE= *_i32(a,uint32(l)+4)
if aE==0{h=g
goto c
}
aF= *_i32(a,uint32(l)+16)
aG=base.I32_rotl(aF,int32(15))
aH=aF^15104
aI=int32(*_u8(a,uint32(l4)))
if aI!=0{goto D
}
F=aH
aO=aG
E:aP= *_i32(a,uint32(l))
aQ=F*81
aR=7
G=5
H=base.I32_rotl(aQ+base.I32_rotl(aO+F*9,aR)*G,aR)*G
I=H^aQ+base.I32_rotl(H,int32(14))
J=I^H+base.I32_rotl(I,int32(26))
aS=J^I+base.I32_rotl(J,G)
aT=aS^J+base.I32_rotl(aS,int32(24))
K=aE-1
aU=aT&K
aV=aP+aU*20
aW= *_i32(a,uint32(aV))
if aW==0{h=g
goto c
}
e=aV
aX=aW
L=0
F:if aX!=aT|-2147483648{goto i
}
aY= *_i32(a,uint32(e)+4)
bK= *_i32(a,uint32(l)+12)
if bK==0{goto j
}
if l4!=aY{goto j
}
bL= *_i32(a,uint32(e)+8)
if bL!=0{goto j
}
bM= *_i32(a,uint32(e)+12)
if bM==0{goto n
}
j:bN=Fn37990(m,aY,l4)
a=m.M
if bN!=0{goto i
}
bO= *_i32(a,uint32(e)+8)
if bO!=0{goto i
}
bP= *_i32(a,uint32(e)+12)
if bP==0{goto n
}
i:aZ=L+(aU+1)
if aZ&K!=0{goto G
}
N=aP
H:O= *_i32(a,uint32(N))
if O==0{h=g
goto c
}
a0=L+1
if uint32(a0)<=uint32((aZ-O)&K){e=N
aX=O
L=a0
goto F
}
h=g
c:if h!=0{c=k
goto a
}
m:a1= *_i32(a,uint32(l1)+48)
if a1==0{goto o
}
n= *_i32(a,uint32(a1)+36)
if n==0{goto o
}
i=0
if n==i{j=i
goto d
}
if l4==0{j=i
goto d
}
a2= *_i32(a,uint32(n)+4)
if a2==0{j=i
goto d
}
a3= *_i32(a,uint32(n)+16)
a4=base.I32_rotl(a3,int32(15))
a5=a3^15104
a6=int32(*_u8(a,uint32(l4)))
if a6!=0{goto I
}
R=a5
bc=a4
J:bd= *_i32(a,uint32(n))
be=R*81
bf=7
S=5
T=base.I32_rotl(be+base.I32_rotl(bc+R*9,bf)*S,bf)*S
U=T^be+base.I32_rotl(T,int32(14))
V=U^T+base.I32_rotl(U,int32(26))
bg=V^U+base.I32_rotl(V,S)
bh=bg^V+base.I32_rotl(bg,int32(24))
W=a2-1
bi=bh&W
bj=bd+bi*20
bk= *_i32(a,uint32(bj))
if bk==0{j=i
goto d
}
f=bj
bl=bk
X=0
K:if bl!=bh|-2147483648{goto k
}
bm= *_i32(a,uint32(f)+4)
bR= *_i32(a,uint32(n)+12)
if bR==0{goto l
}
if l4!=bm{goto l
}
bS= *_i32(a,uint32(f)+8)
if bS!=0{goto l
}
bT= *_i32(a,uint32(f)+12)
if bT==0{goto p
}
l:bU=Fn37990(m,bm,l4)
a=m.M
if bU!=0{goto k
}
bV= *_i32(a,uint32(f)+8)
if bV!=0{goto k
}
bW= *_i32(a,uint32(f)+12)
if bW==0{goto p
}
k:bn=X+(bi+1)
if bn&W!=0{goto L
}
Y=bd
M:Z= *_i32(a,uint32(Y))
if Z==0{j=i
goto d
}
bo=X+1
if uint32(bo)<=uint32((bn-Z)&W){f=Y
bl=Z
X=bo
goto K
}
j=i
d:if j!=0{c=k
goto a
}
o:A=0
*_i32(a,uint32(b)+8)=A
*_i32(a,uint32(b)+4)=l4
*_i32(a,uint32(b))=l2
bY=Fn15486(m,l0,l1,537,2,l2,l4,A,A,9829539,b)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
c=A
goto a
z:v=Fn15578(m,l4)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
if v==0{goto B
}
aq=int32(*_u8(a,uint32(v)))
if aq==0{goto N
}
d=v
ar=aq
as=k
O:w=ar
o=d
P:at=w&255
switch at{case 0,9,10,13,32:goto Q
default:}
au=o+1
bB=int32(*_u8(a,uint32(au)))
w=bB
o=au
goto P
y:if l1==0{goto e
}
ac= *_i32(a,uint32(l1)+44)
if ac==0{goto q
}
ad= *_i32(a,uint32(ac)+48)
if ad==0{goto q
}
ae=Fn15177(m,ad,l4)
a=m.M
if ae!=0{r=ae
goto r
}
q:bq= *_i32(a,uint32(l1)+40)
if bq==1{goto e
}
af= *_i32(a,uint32(l1)+48)
if af==0{goto e
}
ag= *_i32(a,uint32(af)+48)
if ag==0{goto e
}
ah=Fn15177(m,ag,l4)
a=m.M
if ah!=0{r=ah
goto r
}
e:br=Fn15111(m,l4)
a=m.M
r=br
r:if r!=0{ap=r
goto s
}
bs= *_i32(a,uint32(l1)+40)
if bs==1{goto R
}
S:t=0
*_i32(a,uint32(b)+56)=t
*_i32(a,uint32(b)+52)=l4
*_i32(a,uint32(b)+48)=l2
bv=Fn15486(m,l0,l1,535,2,l2,l4,t,t,9828925,b+48)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
c=t
goto a
s:bx= *_i32(a,uint32(ap)+48)
if bx==3{c=k
goto a
}
u=0
*_i32(a,uint32(b)+72)=u
*_i32(a,uint32(b)+68)=l4
*_i32(a,uint32(b)+64)=l2
by=Fn15486(m,l0,l1,511,2,l2,l4,u,u,9760264,b- -64)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
c=u
goto a
R:ai=0
*_i32(a,uint32(l1)+40)=ai
if l1==ai{goto f
}
aj= *_i32(a,uint32(l1)+44)
if aj==0{goto t
}
ak= *_i32(a,uint32(aj)+48)
if ak==0{goto t
}
al=Fn15177(m,ak,l4)
a=m.M
if al!=0{s=al
goto u
}
t:bt= *_i32(a,uint32(l1)+40)
if bt==1{goto f
}
am= *_i32(a,uint32(l1)+48)
if am==0{goto f
}
an= *_i32(a,uint32(am)+48)
if an==0{goto f
}
ao=Fn15177(m,an,l4)
a=m.M
if ao!=0{s=ao
goto u
}
f:bu=Fn15111(m,l4)
a=m.M
s=bu
u:if s!=0{ap=s
goto s
}
goto S
b:return 0
N:ab=k
goto h
T:av=0
*_u8(a,uint32(o))=uint8(av)
if l1==av{goto g
}
aw= *_i32(a,uint32(l1)+44)
if aw==0{goto v
}
ax= *_i32(a,uint32(aw)+48)
if ax==0{goto v
}
ay=Fn15177(m,ax,d)
a=m.M
if ay!=0{x=ay
goto w
}
v:bC= *_i32(a,uint32(l1)+40)
if bC==1{goto g
}
az= *_i32(a,uint32(l1)+48)
if az==0{goto g
}
aA= *_i32(a,uint32(az)+48)
if aA==0{goto g
}
aB=Fn15177(m,aA,d)
a=m.M
if aB!=0{x=aB
goto w
}
g:bD=Fn15111(m,d)
a=m.M
x=bD
w:if x==0{goto U
}
bG= *_i32(a,uint32(x)+48)
if bG==3{p=as
goto x
}
z=0
*_i32(a,uint32(b)+40)=z
*_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=l2
bH=Fn15486(m,l0,l1,511,2,l2,d,z,z,9760324,b+32)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
p=z
x:if at==0{ab=p
goto h
}
*_u8(a,uint32(o))=uint8(w)
B=o
C=w
V:switch C&255{case 0:ab=p
goto h
default:d=B
ar=C
as=p
goto O
case 9,10,13,32:goto W
}
Q:goto T
U:y=0
*_i32(a,uint32(b)+24)=y
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=l2
bE=Fn15486(m,l0,l1,535,2,l2,d,y,y,9828979,b+16)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
p=y
goto x
W:aC=B+1
bJ=int32(*_u8(a,uint32(aC)))
B=aC
C=bJ
goto V
D:aJ=aI
D=l4+1
aK=aH
aL=aG
X:E=(aK+aJ&255)*9
aM=base.I32_rotl(E+aL,int32(7))*5
aN=int32(*_u8(a,uint32(D)))
if aN!=0{aJ=aN
D=D+1
aK=E
aL=aM
goto X
}
F=E
aO=aM
goto E
Y:bQ= *_i32(a,uint32(e)+16)
h=bQ
goto c
n:goto Y
G:N=e+20
goto H
I:a7=a6
P=l4+1
a8=a5
a9=a4
Z:Q=(a8+a7&255)*9
ba=base.I32_rotl(Q+a9,int32(7))*5
bb=int32(*_u8(a,uint32(P)))
if bb!=0{a7=bb
P=P+1
a8=Q
a9=ba
goto Z
}
R=Q
bc=ba
goto J
aa:bX= *_i32(a,uint32(f)+16)
j=bX
goto d
p:goto aa
L:Y=f+20
goto M
C:b0=int32(*_u8(a,uint32(l0)+28))
if b0&2!=0{goto ab
}
aa=0
b3= *_i32(a,uint32(l0)+4)
b4= *_i32(a,uint32(l0))
Fn15147(m,aa,b3,b4,23,aa)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
c=aa
goto a
ab:b1= *_i32(a,uint32(l0))
Fn15273(m,b1)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
c=0
goto a
}
func Fn15753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var L,N,O,d,v,P,w,x,b,Q,R,j,S,y,T,z int32
var A,c,U,V,k,W,f,X,B,e,C,Y,Z,aa,ab,ac int32
var D,E,g,ad,F,q,ae,af,r,ag,l,ah,ai,G,s,h int32
var aj,ak,H,i,al,I,t,am,an,u,ao,n,ap,aq,J,K int32
var ar,o,as,p,at int32
L=m.G0
N=m.G4
if L-N<65536{goto d
}
O=m.G0
d=O-32
m.G0=d
if l1==0{goto e
}
if l3==0{goto f
}
f= *_i32(a,uint32(l1)+24)
if 0<f{goto g
}
h:g= *_i32(a,uint32(l1)+20)
if f<g{goto i
}
if g<=0{goto j
}
if 107374182<uint32(g){goto k
}
F=1
q=int32(uint32(g+F)>>(uint(F)%32))+g
l:ae= *_i32(a,uint32(l1)+28)
af= *(*int32)(unsafe.Add(a,_consts[139]))
r=m.T0[af].(func(*base.Module,int32,int32)int32)(m,ae,q*20)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if r==0{goto m
}
*_i32(a,uint32(l1)+20)=q
*_i32(a,uint32(l1)+28)=r
ai= *_i32(a,uint32(l1)+24)
G=r
s=ai
n: *_i32(a,uint32(l1)+24)=s+1
h=G+s*20
*_i32(a,uint32(h))=l2
*_i32(a,uint32(h)+16)=0
*_i32(a,uint32(h)+12)=l5
*_i32(a,uint32(h)+8)=l4
aj= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(h)+4)=aj
ak= *_i32(a,uint32(l1)+16)
H= *_i32(a,uint32(l3)+36)
i= *_i32(a,uint32(l3)+32)
if H<i{goto o
}
if i<=0{goto p
}
if 536870911<uint32(i){goto q
}
I=1
t=int32(uint32(i+I)>>(uint(I)%32))+i
r:am= *_i32(a,uint32(l3)+40)
an= *(*int32)(unsafe.Add(a,_consts[139]))
u=m.T0[an].(func(*base.Module,int32,int32)int32)(m,am,t<<2)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if u==0{goto s
}
*_i32(a,uint32(l3)+32)=t
*_i32(a,uint32(l3)+40)=u
aq= *_i32(a,uint32(l3)+36)
J=u
K=aq
t: *_i32(a,uint32(J+K<<2))=ak
ar= *_i32(a,uint32(l3)+36)
*_i32(a,uint32(l3)+36)=ar+1
a:m.G0=d+32
return
d:base.Wasm_trap_unreachable()
for{}
e:v=1450
*_i32(a,uint32(l0)+12)=v
P= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l0))
x=9259862
*_i32(a,uint32(d))=x
b=0
Q=Fn15158(m,b,b,b,b,b,14,v,3,b,x,w,b,P-w,9740734,d)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if 0<=Q{goto a
}
*_i32(a,uint32(l0)+12)=2
j=0
Fn15147(m,j,j,j,14,j)
a=m.M
S=m.ExcPending
if S==0{goto a
}
b:return
f:y=1450
*_i32(a,uint32(l0)+12)=y
T= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(l0))
A=9259706
*_i32(a,uint32(d)+16)=A
c=0
U=Fn15158(m,c,c,c,c,c,14,y,3,c,A,z,c,T-z,9740734,d+16)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if 0<=U{goto a
}
*_i32(a,uint32(l0)+12)=2
k=0
Fn15147(m,k,k,k,14,k)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto a
g:X= *_i32(a,uint32(l1)+28)
B=20
e=X+f*B-B
C=f+1
u:Y= *_i32(a,uint32(e))
if Y!=l2{goto c
}
Z= *_i32(a,uint32(e+4))
aa= *_i32(a,uint32(l3)+16)
if Z!=aa{goto c
}
ab= *_i32(a,uint32(e+8))
if ab!=l4{goto c
}
ac= *_i32(a,uint32(e+12))
if ac==l5{goto a
}
c:D=1
E=C-D
if uint32(D)<uint32(E){e=e-20
C=E
goto u
}
goto h
q: *_i32(a,uint32(l0)+12)=2
p=0
Fn15147(m,p,p,p,14,p)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
goto a
k: *_i32(a,uint32(l0)+12)=2
o=0
Fn15147(m,o,o,o,14,o)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto a
i:ad= *_i32(a,uint32(l1)+28)
G=ad
s=f
goto n
j:q=8
goto l
m: *_i32(a,uint32(l0)+12)=2
l=0
Fn15147(m,l,l,l,14,l)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
goto a
o:al= *_i32(a,uint32(l3)+40)
J=al
K=H
goto t
p:t=8
goto r
s: *_i32(a,uint32(l0)+12)=2
n=0
Fn15147(m,n,n,n,14,n)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
goto a
goto a
}
func Fn16366(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,R,v,e,S,w,T,j,U,V,b,W,X,Y,x,Z int32
var f,aa,ab,ac,k,ad,ae,af,ag,y,ah,z,A,ai,aj,ak int32
var B,al,c,l,am,an,ao,n,ap,aq,ar,C,as,at,au,av int32
var o,aw,ax,ay,D,az,E,p,aA,aB,aC,aD,q,r,aE,aF int32
var s,F,aG,aH,aI,aJ,G,aK,aL,aM,aN,aO,H,aP,I,aQ int32
var aR,J,K,aS,aT,aU,L,aV,N,O,g,aW,aX,aY,P,aZ int32
var Q,a0,a1,a2,t,a3,h,a4,a5,i,a6,u int32
_,_=aK,aQ
d=0
if l1!=0{goto m
}
if l2!=0{goto f
}
return 0
b:return u
f:e= *_i32(a,uint32(l0)+4)
S= *_i32(a,uint32(l0)+1784)
w= *_i32(a,uint32(S)+64)
if w==0{goto n
}
j=w
o:U= *_i32(a,uint32(e))
V= *_i32(a,uint32(e)+672)
b=Fn19918(m,U,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b==0{goto p
}
if l1!=0{goto q
}
z=0
A=Fn19921(m,b,j,z,z)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if A!=0{goto r
}
s:if A!=0{goto g
}
Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9121103,467,8801854)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
B=0
Fn17930(m,20,524299,B,B)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
i=d
c:Fn19920(m,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
u=i
goto b
m:if l1==0{goto t
}
R= *_i32(a,uint32(l1))
v=R
u:if l2!=0{u=d
goto b
}
if v==0{u=d
goto b
}
goto f
t:v= -1
goto u
n:T= *_i32(a,uint32(e)+20)
j=T
goto o
a:return 0
p:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9121103,455,8801854)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
x=0
Fn17930(m,20,524299,x,x)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return 0
g:c= *_i32(a,uint32(b)+20)
l=0
if l0==l{n=l
goto h
}
am= *_i32(a,uint32(l0))
if am!=0{n=l
goto h
}
an= *_i32(a,uint32(l0)+1784)
ao= *_i32(a,uint32(an)+80)
n=ao
h: *_i32(a,uint32(c)+36)=n
ap= *_i32(a,uint32(l0)+1784)
aq= *_i32(a,uint32(ap)+16)
ar= *_i32(a,uint32(b)+20)
Fn19941(m,ar,aq&196608)
a=m.M
C= -1
as=Fn19032(m,28160816,10570)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{o=C
goto i
}
au= *(*int32)(unsafe.Add(a,_consts[207]))
if au==0{o=C
goto i
}
av= *(*int32)(unsafe.Add(a,_consts[208]))
o=av
i:aw= *_i32(a,uint32(l0)+32)
ax=Fn18788(m,b+128,o,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{i=d
goto c
}
D= *_i32(a,uint32(l0)+964)
if D==0{goto v
}
az= *_i32(a,uint32(D))
E=az
w:if 0<E{goto x
}
y:p=0
if l0==p{q=p
goto j
}
aA= *_i32(a,uint32(l0))
if aA!=0{q=p
goto j
}
aB= *_i32(a,uint32(l0)+12)
aC= *_i32(a,uint32(aB)+116)
aD= *_i32(a,uint32(aC)+40)
q=int32(uint32(aD)>>3)&1
j:if q!=0{goto d
}
r=0
if l0==r{s=r
goto k
}
aE= *_i32(a,uint32(l0))
if aE!=0{s=r
goto k
}
aF= *_i32(a,uint32(l0)+36)
s=aF
k:if s<772{goto d
}
F=0
aG=Fn16434(m,l0,127,F,F)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=1{goto d
}
aI= *_i32(a,uint32(l0)+2128)
*_i32(a,uint32(b)+16)=aI
d:aJ= *_i32(a,uint32(l0)+60)
if aJ!=0{goto z
}
G=8653853
A:aK=Fn19930(m,b,G)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+956)
if c==0{goto B
}
I= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=I|1
aQ=Fn19938(m,c,aM)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(c)+16)=I
C:J= *_i32(a,uint32(l0)+1956)
if J!=0{goto D
}
E:K= *_i32(a,uint32(e)+116)
if K!=0{goto F
}
L=Fn19905(m,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
N=0
if N<L{goto G
}
O=N
H:g=O
I:aW= *_i32(a,uint32(b)+100)
*_i32(a,uint32(l0)+1992)=aW
aX= *_i32(a,uint32(l0)+1988)
Fn19522(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
P=0
*_i32(a,uint32(l0)+1988)=P
if l1==P{h=g
goto e
}
aZ= *_i32(a,uint32(b)+84)
if aZ==0{h=g
goto e
}
Q=Fn19915(m,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(l0)+1988)=Q
if Q!=0{h=g
goto e
}
Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9121103,542,8801854)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
t=0
Fn17930(m,20,524299,t,t)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
h=t
e:a4= *_i32(a,uint32(l0)+956)
Fn19943(m,a4,c)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
i=h
goto c
q:f=0
if l1==f{k=f
goto l
}
aa= *_i32(a,uint32(l1))
if aa<=f{k=f
goto l
}
ab= *_i32(a,uint32(l1)+4)
ac= *_i32(a,uint32(ab+0))
k=ac
l:ad=Fn19921(m,b,j,k,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto g
}
Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9121103,462,8801854)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
y=0
Fn17930(m,20,524299,y,y)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i=d
goto c
r: *_i32(a,uint32(b)+144)=l2
goto s
v:E= -1
goto w
x: *_i32(a,uint32(b)+136)=l0+960
goto y
z:G=8493590
goto A
B:Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9126223,500,9413752)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
H=0
Fn17930(m,11,786690,H,H)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto C
D: *_i32(a,uint32(b)+32)=J
goto E
F:aS= *_i32(a,uint32(e)+120)
aT=m.T0[K].(func(*base.Module,int32,int32)int32)(m,b,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
g=aT
goto I
G:O=L
goto H
}
func Fn16580(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32)int32{a:=m.M
var s,N,b,O,t,c,P,Q,R,S,l,u,C,T,v,U int32
var V,w,W,X,x,Y,D,Z,aa,y,ab,n,ac,ad,d,z int32
var ae,E,af,F,e,ag,f,ah,g,ai,h,aj,i,ak,j,G int32
var al,o,am,p,k,H,an,I,ao,q,A,ap,aq,ar,B,as int32
var at,J,au,av,K,aw,ax,ay,r int32
var az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,L,aN int64
var aO int64
s=0
N=m.G0
b=N-224
m.G0=b
O= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l0)+608)
if t==s{goto g
}
c= *_i32(a,uint32(t)+52)
P= *_i32(a,uint32(l0)+12)
Q= *_i32(a,uint32(P)+116)
R=int32(*_u8(a,uint32(Q)+40))
if R&4!=0{goto h
}
S=int32(*_u16(a,uint32(t)+16))
if S&456==0{l=c
goto b
}
if c!=1285{l=c
goto b
}
l=2313
b:u=l
d:C=int32(uint32(u)>>8)&255
if uint32(C)<=14{goto i
}
v=0
j:if v==0{goto k
}
D= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(D))
aa= *_i32(a,uint32(D)+672)
y=Fn18405(m,Z,9284550,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if y==0{B=s
goto e
}
n=Fn18401(m,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn18407(m,y)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if n==0{B=s
goto e
}
d=b+32
z=Fn18080(m,v)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
E=0
if z==E{F=E
goto l
}
af=Fn37997(m,z)
a=m.M
F=af
l: *_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=F
*_i32(a,uint32(d)+8)=z
*_i32(a,uint32(d)+4)=4
*_i32(a,uint32(d))=8464842
e=b+12
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=l10
*_i32(a,uint32(e)+8)=l9
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=8510740
ag= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=ag
az= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=az
aA= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=aA
f=b+12
*_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=l2
*_i32(a,uint32(f)+8)=l1
*_i32(a,uint32(f)+4)=5
*_i32(a,uint32(f))=9072615
ah= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=ah
aB= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=aB
aC= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=aC
g=b+12
*_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=l4
*_i32(a,uint32(g)+8)=l3
*_i32(a,uint32(g)+4)=5
*_i32(a,uint32(g))=9072615
ai= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+108)=ai
aD= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+100)=aD
aE= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+92)=aE
h=b+12
*_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=l6
*_i32(a,uint32(h)+8)=l5
*_i32(a,uint32(h)+4)=5
*_i32(a,uint32(h))=9072615
aj= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+128)=aj
aF= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+120)=aF
aG= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+112)=aG
i=b+12
*_i32(a,uint32(i)+16)= -1
*_i32(a,uint32(i)+12)=l8
*_i32(a,uint32(i)+8)=l7
*_i32(a,uint32(i)+4)=5
*_i32(a,uint32(i))=9072615
ak= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+148)=ak
aH= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+140)=aH
aI= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+132)=aI
j=b+12
G=0
*_i32(a,uint32(j)+16)= -1
*_i32(a,uint32(j)+12)=G
*_i32(a,uint32(j)+8)=G
*_i32(a,uint32(j)+4)=5
*_i32(a,uint32(j))=9072615
al= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+168)=al
aJ= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+160)=aJ
aK= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+152)=aK
o=b+172
am= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(am)+672)
if p!=0{goto m
}
q=o
n:A=b+12
*_i32(a,uint32(A)+16)=0
L=0
*_i64(a,uint32(A)+8)=L
*_i64(a,uint32(A))=L
ap= *_i32(a,uint32(b)+28)
*_i32(a,uint32(q)+16)=ap
aN= *_i64(a,uint32(b)+20)
*_i64(a,uint32(q)+8)=aN
aO= *_i64(a,uint32(b)+12)
*_i64(a,uint32(q))=aO
aq=Fn18403(m,n,l11,l12,b+32)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto o
}
B=n
e:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if l13!=0{goto p
}
Fn17929(m,9133275,91,9284541)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
K=0
Fn17930(m,20,786691,K,K)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f:Fn18402(m,B)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
r=0
c:m.G0=b+224
return r
g:u= -1
goto d
h:if c!=2313{l=c
goto b
}
u=1028
goto d
i:T= *_i32(a,uint32(O+C<<2)+840)
v=T
goto j
k:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l13!=0{goto q
}
Fn17929(m,9133275,46,9284541)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
x=0
Fn17930(m,20,786691,x,x)
a=m.M
Y=m.ExcPending
if Y==0{r=x
goto c
}
a:return 0
q:Fn17929(m,9133275,44,9284541)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
w=0
Fn16899(m,l0,80,786691,w,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
r=w
goto c
o:Fn18402(m,n)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
r=1
goto c
m:k=b+12
H=0
if p==H{I=H
goto r
}
an=Fn37997(m,p)
a=m.M
I=an
r: *_i32(a,uint32(k)+16)= -1
*_i32(a,uint32(k)+12)=I
*_i32(a,uint32(k)+8)=p
*_i32(a,uint32(k)+4)=4
*_i32(a,uint32(k))=8594220
ao= *_i32(a,uint32(b)+28)
*_i32(a,uint32(o)+16)=ao
aL= *_i64(a,uint32(b)+20)
*_i64(a,uint32(o)+8)=aL
aM= *_i64(a,uint32(b)+12)
*_i64(a,uint32(o))=aM
q=b+192
goto n
p:Fn17929(m,9133275,89,9284541)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
J=0
Fn16899(m,l0,80,786691,J,J)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto f
goto f
}
func Fn16702(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var t,p,i,c,O,P,u,v,j,Q,R,S,k,l,w,x int32
var y,z,A,b,T,U,V,W,q,X,Y,Z,r,B,aa,C int32
var h,d,D,E,F,n,G,ab,ac,H,I,ad,ae,af,ag,J int32
var ah,ai,aj,f,ak,al,am,an,ao,ap,aq,ar,s,K,as,L int32
var e,o,at,au,N,g int32
_=ad
t= -1
if l1==0{g=t
goto b
}
p= *_i32(a,uint32(l0)+992)
i=p&7^3
c= *_i32(a,uint32(l0)+1008)
if l3!=0{goto g
}
if c!=0{goto h
}
*_i32(a,uint32(l0)+1004)=i
u=i
i: *_i32(a,uint32(l0)+2448)=0
v=u+p
*_i32(a,uint32(l0)+2444)=v
j=v
j:if j==0{goto k
}
k=p+i
l= *_i32(a,uint32(l0)+2448)
if l4!=1{goto c
}
if j==k{goto c
}
w=c+l
if w!=0{goto l
}
m: *_i32(a,uint32(l0)+1004)=i+l
*_i32(a,uint32(l0)+2444)=k
c:x= *_i32(a,uint32(l0)+8)
if x!=0{goto n
}
b=l1
o:if uint32(b)<=uint32(c){goto p
}
V= *_i32(a,uint32(l0)+1000)
W= *_i32(a,uint32(l0)+1004)
q=V-W
if uint32(q)<uint32(b){goto q
}
if uint32(b)<uint32(l2){goto r
}
r=b
s:if uint32(r)<uint32(q){goto t
}
B=q
u:aa= *_i32(a,uint32(l0)+2464)
if aa|x!=0{goto v
}
C=b
w:h=b
d=c
x:D= *_i32(a,uint32(l0)+36)
if D!=0{goto y
}
E=0
*(*int32)(unsafe.Add(a,_consts[44]))=E
F= *_i32(a,uint32(l0)+40)
if F==E{goto z
}
n=F
A:G=Fn17207(m,n,d+(k+l),C-d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if 0<G{goto B
}
ac= *_i32(a,uint32(n)+28)
if ac&8!=0{goto C
}
af=Fn17216(m,n)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto D
}
J= -2
E:f=J
d: *_i32(a,uint32(l0)+1008)=d
ak=int32(*_u8(a,uint32(l0)+56))
if ak&16==0{g=f
goto b
}
al= *_i32(a,uint32(l0)+8)
if al!=0{g=f
goto b
}
if l!=0-d{g=f
goto b
}
am=int32(*_u8(a,uint32(l0)+48))
if am&2!=0{goto F
}
G:aq= *_i32(a,uint32(l0)+992)
Fn18829(m,aq,9125522,284)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i64(a,uint32(l0)+2444)=0
*_i32(a,uint32(l0)+992)=0
return f
b:return g
g:O= *_i32(a,uint32(l0)+2444)
j=O
goto j
h:P= *_i32(a,uint32(l0)+1004)
u=P
goto i
k:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9125522,332,8767794)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
S=m.ExcPending
if S==0{return-2
}
a:return 0
l:base.MemoryCopy(m,k,j,w)
goto m
n:if c!=0{goto H
}
y=l3
I:if y!=0{g=t
goto b
}
if uint32(l1)<uint32(c){goto J
}
z=c
K:if c!=0{goto L
}
A=l1
M:b=A
goto o
H:y=0
goto I
J:z=l1
goto K
L:A=z
goto M
e: *_i32(a,uint32(l5))=N
g=1
goto b
p: *_i32(a,uint32(l0)+1008)=c-b
T= *_i32(a,uint32(l0)+2448)
*_i32(a,uint32(l0)+2448)=T+b
U= *_i32(a,uint32(l0)+1004)
*_i32(a,uint32(l0)+1004)=U+b
N=b
goto e
q:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9125522,378,8767794)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return-2
r:r=l2
goto s
t:B=r
goto u
v:C=B
goto w
N: *_i32(a,uint32(l0)+1008)=o-e
at= *_i32(a,uint32(l0)+1004)
*_i32(a,uint32(l0)+1004)=at+e
au= *_i32(a,uint32(l0)+2448)
*_i32(a,uint32(l0)+2448)=au+e
N=e
goto e
f:if uint32(o)<uint32(e){h=e
d=o
goto x
}
goto N
B:s=G+d
if uint32(h)<uint32(s){goto O
}
K=s
P:as= *_i32(a,uint32(l0)+8)
if as!=0{goto Q
}
L=h
R:e=L
o=s
goto f
z:Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9125522,427,8767794)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn16699(m,l0,80,211)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
f= -2
goto d
y: *(*int32)(unsafe.Add(a,_consts[44]))=0
n=D
goto A
C:H=0
I= *_i32(a,uint32(l0)+36)
if I==H{f=H
goto d
}
ad=Fn17198(m,I)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
e=h
o=d
goto f
D:J= -3
goto E
F:an= *_i32(a,uint32(l0)+992)
ao= *_i32(a,uint32(l0)+1000)
Fn18832(m,an,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto G
O:K=h
goto P
Q:L=K
goto R
}
func Fn17836(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,L,N,O,P,Q,x,y,g,z,h,k,R,o,S,b int32
var A,T,e,U,f,V,i,W,j,X,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,aP,B,aQ,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,C,bc,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,c,D,bq,E int32
var p,br,l,F,n,q,r,G,H,bs,bt,s,t,u,I,bu int32
var bv,v,bw,bx,J,K,by,w,bz int32
d=0
L=m.G0
N=m.G4
if L-N<65536{goto i
}
O=m.G0
m.G0=O-32
P=Fn17777(m,l0,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto j
}
g= *_i32(a,uint32(l0)+40)
z= *_i32(a,uint32(l0))
h= *_i32(a,uint32(z)+132)
k= *_i32(a,uint32(z)+128)
if l3!=0{b=l3
A=0
goto c
}
R= *_i32(a,uint32(l0)+104)
o=Fn17281(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if o!=0{b=o
A=o
goto c
}
w=0
d:bz=m.G0
m.G0=bz+32
return w
i:base.Wasm_trap_unreachable()
for{}
a:return 0
j:x= *_i32(a,uint32(l1)+16)
y=0
*_i32(a,uint32(x)+4)=y
*_i32(a,uint32(x)+12)=y
*_i32(a,uint32(l1)+20)=0
w=1
goto d
c:Fn17286(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=Fn17288(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
f=Fn17288(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i=Fn17288(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
j=Fn17288(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if j==0{c=d
goto b
}
Y= *_i32(a,uint32(l2)+20)
if Y!=0{goto k
}
aj= *_i32(a,uint32(l0)+76)
if aj!=0{goto l
}
az= *_i32(a,uint32(l2)+8)
aA=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,az,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{c=d
goto b
}
aC=Fn17361(m,f,e,g)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{c=d
goto b
}
aE=Fn17355(m,e,e,f,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{c=d
goto b
}
aG= *_i32(a,uint32(l2)+16)
aH=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,aG,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{c=d
goto b
}
aJ=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,f,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{c=d
goto b
}
aL= *_i32(a,uint32(l0)+68)
aM=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,f,aL,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{c=d
goto b
}
aO=Fn17355(m,f,f,e,g)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{c=d
goto b
}
e:B= *_i32(a,uint32(l2)+12)
aQ= *_i32(a,uint32(l2)+20)
if aQ!=0{goto m
}
aT= *_i32(a,uint32(l2)+16)
aU=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,B,aT,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{c=d
goto b
}
n:aW= *_i32(a,uint32(l1)+16)
aX=Fn17361(m,aW,e,g)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{c=d
goto b
}
*_i32(a,uint32(l1)+20)=0
aZ= *_i32(a,uint32(l2)+12)
a0=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,j,aZ,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{c=d
goto b
}
a2= *_i32(a,uint32(l2)+8)
a3=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,i,a2,j,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{c=d
goto b
}
a5=Fn17362(m,i,i,2,g)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{c=d
goto b
}
a7=Fn17361(m,e,i,g)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{c=d
goto b
}
a9= *_i32(a,uint32(l1)+8)
ba=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,a9,f,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{c=d
goto b
}
C= *_i32(a,uint32(l1)+8)
bc=Fn17358(m,C,C,e,g)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{c=d
goto b
}
be=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,j,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{c=d
goto b
}
bg=Fn17362(m,j,e,3,g)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{c=d
goto b
}
bi= *_i32(a,uint32(l1)+8)
bj=Fn17358(m,e,i,bi,g)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{c=d
goto b
}
bl=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,f,e,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{c=d
goto b
}
bn= *_i32(a,uint32(l1)+12)
bo=Fn17358(m,bn,e,j,g)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
c=base.B2i32(bo!=0)
b:if b!=0{goto o
}
f:Fn17285(m,A)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
w=c
goto d
k:Z= *_i32(a,uint32(l2)+8)
aa=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,Z,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{c=d
goto b
}
ac=Fn17361(m,f,e,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{c=d
goto b
}
ae=Fn17355(m,e,e,f,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{c=d
goto b
}
ag= *_i32(a,uint32(l0)+68)
ah=Fn17355(m,f,e,ag,g)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto e
}
c=d
goto b
l:ak= *_i32(a,uint32(l2)+16)
al=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,ak,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{c=d
goto b
}
an= *_i32(a,uint32(l2)+8)
ao=Fn17355(m,e,an,f,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{c=d
goto b
}
aq= *_i32(a,uint32(l2)+8)
ar=Fn17358(m,i,aq,f,g)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{c=d
goto b
}
at=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,e,i,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{c=d
goto b
}
av=Fn17361(m,e,f,g)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{c=d
goto b
}
ax=Fn17355(m,f,e,f,g)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto e
}
c=d
goto b
m:aR=Fn17312(m,e,B)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto n
}
c=d
goto b
o:D= *_i32(a,uint32(b)+36)
if D!=0{goto p
}
bq= *_i32(a,uint32(b)+24)
E=bq-1
*_i32(a,uint32(b)+24)=E
p= *_i32(a,uint32(b)+32)
br= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(br+E<<2))
if uint32(p)<=uint32(l){goto g
}
F= *_i32(a,uint32(b)+12)
n=p-l
*_i32(a,uint32(b)+12)=F-n
q=1
r=(F-q)&15
if n&q==0{s=n
t=r
goto h
}
G=1
H=n-G
if r!=0{s=H
t=r-G
goto h
}
bs= *_i32(a,uint32(b)+4)
bt= *_i32(a,uint32(bs)+320)
*_i32(a,uint32(b)+4)=bt
s=H
t=15
h:if p==l+q{goto g
}
u=t
I=s
q:if u==0{goto r
}
v=u-1
s:if v!=0{goto t
}
bw= *_i32(a,uint32(b)+4)
bx= *_i32(a,uint32(bw)+320)
*_i32(a,uint32(b)+4)=bx
J=15
u:K=I-2
if K!=0{u=J
I=K
goto q
}
g: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=l
goto f
p: *_i32(a,uint32(b)+36)=D-1
goto f
r:bu= *_i32(a,uint32(b)+4)
bv= *_i32(a,uint32(bu)+320)
*_i32(a,uint32(b)+4)=bv
v=15
goto s
t:J=v-1
goto u
}
func Fn18142(m*base.Module,l0 int32)int32{a:=m.M
var g,g9,ha,hb,l,ac,ad,ae,hc,cU,hd,af,v,cV,cW,cX int32
var ag,cY,cZ,ah,ai,c0,c1,aj,ak,c2,al,am,c3,an,ao,c4 int32
var c5,c6,c7,c8,c9,da,db,he,ap,dc,dd,aq,de,ar,as,df int32
var at,au,dg,av,aw,dh,di,ax,hf,hg,dj,hh,h,ay,az,aA int32
var hi,dk,hj,aB,w,dl,dm,dn,aC,do,dp,aD,aE,dq,dr,aF int32
var aG,ds,aH,aI,dt,aJ,aK,du,dv,dw,dx,dy,dz,dA,dB,hk int32
var aL,dC,dD,aM,dE,aN,aO,dF,aP,aQ,dG,aR,aS,dH,dI,aT int32
var hl,hm,dJ,hn,n,o,aU,aV,aW,ho,dK,hp,aX,x,dL,dM int32
var dN,aY,dO,dP,aZ,a0,dQ,dR,a1,a2,dS,a3,a4,dT,a5,a6 int32
var dU,dV,dW,dX,dY,dZ,d0,d1,hq,a7,d2,d3,a8,d4,a9,ba int32
var d5,bb,bc,d6,bd,be,d7,d8,bf,hr,hs,d9,ht,hu,i,hv int32
var bg,ea,hw,b,eb,ec,hx,c,hy,ed,p,bh,bi,bj,hz,ee int32
var hA,bk,y,ef,eg,eh,bl,ei,ej,bm,bn,ek,el,bo,bp,em int32
var bq,br,en,bs,bt,eo,ep,eq,er,es,et,eu,ev,hB,bu,ew int32
var ex,bv,ey,bw,bx,ez,by,bz,eA,bA,bB,eB,eC,e,bC,eD int32
var eE,hC,eF,hD,eG,hE,eH,hF,eI,hG,eJ,hH,eK,hI,eL,hJ int32
var eM,hK,eN,hL,eO,hM,eP,hN,eQ,hO,eR,hP,eS,hQ,eT,hR int32
var eU,hS,eV,hT,hU,eW,eX,bD,eY,hV,z,j,hW,bE,bF,bG int32
var hX,eZ,hY,bH,A,e0,e1,e2,bI,e3,e4,bJ,bK,e5,e6,bL int32
var bM,e7,bN,bO,e8,bP,bQ,e9,fa,fb,fc,fd,fe,ff,fg,hZ int32
var bR,fh,fi,bS,fj,bT,bU,fk,bV,bW,fl,bX,bY,fm,fn,bZ int32
var h0,h1,h2,h3,q,b0,b1,b2,h4,fo,h5,b3,B,fp,fq,fr int32
var b4,fs,ft,b5,b6,fu,fv,b7,b8,fw,b9,ca,fx,cb,cc,fy int32
var fz,fA,fB,fC,fD,fE,fF,h6,cd,fG,fH,ce,fI,cf,cg,fJ int32
var ch,ci,fK,cj,ck,fL,fM,C,D,cl,fN,fO,fP,h7,h8,cm int32
var fQ,fR,h9,ia,ib,fS,fT,ic,id,ie,fU,ig,cn,ih,fV,E int32
var F,co,ii,fW,cp,fX,cq,ij,ik,il,r,cr,cs,ct,im,fY int32
var in,cu,G,fZ,f0,f1,cv,f2,f3,cw,cx,f4,f5,cy,cz,f6 int32
var cA,cB,f7,cC,cD,f8,f9,ga,gb,gc,gd,ge,gf,io,cE,gg int32
var gh,cF,gi,cG,cH,gj,cI,cJ,gk,cK,cL,gl,gm,cM,ip,iq int32
var ir,is,d,cN,H,it,iu,gn,iv,iw,ix,gp,iy,cO,gq,iz int32
var iA,iB,I,iC int32
var gr,k,cP,gs,s,gt,t,gu,gv,J,gw,gx,K,gy,gz,L int64
var gA,gB,N,gC,gD,O,gE,gF,P,gG,gH,Q,gI,gJ,R,gK int64
var gL,S,gM,gN,T,gO,gP,U,gQ,gR,V,gS,gT,W,gU,gV int64
var X,gW,gX,cQ,gY,f,cR,u,gZ,g0,g1,Y,cS,g2,g3,g4 int64
var Z,g5,aa,g6,g7,ab,g8,cT,iD int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=hC,hD,hE,hF,hG,hH,hI,hJ,hK,hL,hM,hN,hO,hP,hQ,hR
_,_,_=hS,hT,hU
g=0
g9=m.G0
ha=m.G4
if g9-ha<65536{goto r
}
hb=m.G0
m.G0=hb-32
l= *_i32(a,uint32(l0)+8)
ac=0
ad= *_i32(a,uint32(l)+4)
ae=ad-1
hc=int32(*_u8(a,uint32(l)+16))
if hc&4!=0{goto s
}
if ad==0{goto t
}
he= *_i32(a,uint32(l))
ap= *_i32(a,uint32(he+ae<<2))
dc=0
dd=16
aq=int32(uint32(ap)>>(uint(dd)%32))
if aq!=0{goto u
}
de=dc
v:if aq!=0{goto w
}
ar=ap
x:as=int32(uint32(ar)>>8)
if as!=0{goto y
}
df=0
z:if as!=0{goto A
}
at=ar
B:au=int32(uint32(at)>>4)
if au!=0{goto C
}
dg=0
D:if au!=0{goto E
}
av=at
F:aw=int32(uint32(av)>>2)
if aw!=0{goto G
}
dh=0
H:if aw!=0{goto I
}
di=av
J:ax=ae<<5|base.B2i32(ap!=dc)|de|df|dg|dh+base.B2i32(1<uint32(di))
f:if 10001<=ax{goto K
}
h= *_i32(a,uint32(l0)+12)
if h==0{goto g
}
ay=0
az= *_i32(a,uint32(h)+4)
aA=az-1
hi=int32(*_u8(a,uint32(h)+16))
if hi&4!=0{goto L
}
if az==0{goto M
}
hk= *_i32(a,uint32(h))
aL= *_i32(a,uint32(hk+aA<<2))
dC=0
dD=16
aM=int32(uint32(aL)>>(uint(dD)%32))
if aM!=0{goto N
}
dE=dC
O:if aM!=0{goto P
}
aN=aL
Q:aO=int32(uint32(aN)>>8)
if aO!=0{goto R
}
dF=0
S:if aO!=0{goto T
}
aP=aN
U:aQ=int32(uint32(aP)>>4)
if aQ!=0{goto V
}
dG=0
W:if aQ!=0{goto X
}
aR=aP
Y:aS=int32(uint32(aR)>>2)
if aS!=0{goto Z
}
dH=0
aa:if aS!=0{goto ab
}
dI=aR
ac:aT=aA<<5|base.B2i32(aL!=dC)|dE|dF|dG|dH+base.B2i32(1<uint32(dI))
h:if aT<10001{goto g
}
Fn17928(m)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
Fn17929(m,9118804,283,8413872)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
dJ=0
Fn17930(m,5,130,dJ,dJ)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
I=0
d:iC=m.G0
m.G0=iC+32
return I
r:base.Wasm_trap_unreachable()
for{}
s:cU= *_i32(a,uint32(l)+8)
if 0<cU{goto ad
}
da=ac
ae:if ad!=0{goto af
}
db=0
ag:ax=db
goto f
ad:hd= *_i32(a,uint32(l))
af=hd
v=ae
cV=ac
cW=cU
cX=ac
ah:if v!=0{goto ai
}
ag= -1
aj:cY=0
cZ=16
ah= *_i32(a,uint32(af))
ai=int32(uint32(ah)>>(uint(cZ)%32))
if ai!=0{goto ak
}
c0=cY
al:c1=0
if ai!=0{goto am
}
aj=ah
an:ak=int32(uint32(aj)>>8)
if ak!=0{goto ao
}
c2=c1
ap:if ak!=0{goto aq
}
al=aj
ar:am=int32(uint32(al)>>4)
if am!=0{goto as
}
c3=0
at:if am!=0{goto au
}
an=al
av:ao=int32(uint32(an)>>2)
if ao!=0{goto aw
}
c4=0
ax:if ao!=0{goto ay
}
c5=an
az:if v!=0{goto aA
}
c6=c0|base.B2i32(ah!=c1)|c2|c3|c4+base.B2i32(1<uint32(c5))
aB:c7=(ag^-1)&32+cV+c6
c8=1
c9=cW-c8
if c9!=0{af=af+4
v=v-c8
cV=c7
cW=c9
cX=ag
goto ah
}
da=c7
goto ae
ai:ag=cX
goto aj
ak:c0=cZ
goto al
am:aj=ai
goto an
ao:c2=8
goto ap
aq:al=ak
goto ar
as:c3=4
goto at
au:an=am
goto av
aw:c4=2
goto ax
ay:c5=ao
goto az
aA:c6=cY
goto aB
af:db=da
goto ag
t:ax=0
goto f
u:de=dd
goto v
w:ar=aq
goto x
y:df=8
goto z
A:at=as
goto B
C:dg=4
goto D
E:av=au
goto F
G:dh=2
goto H
I:di=aw
goto J
K:Fn17928(m)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
Fn17929(m,9118804,277,8413872)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
dj=0
Fn17930(m,5,103,dj,dj)
a=m.M
hh=m.ExcPending
if hh==0{I=0
goto d
}
a:return 0
g:n=l0+8
o= *_i32(a,uint32(n))
aU=0
aV= *_i32(a,uint32(o)+4)
aW=aV-1
ho=int32(*_u8(a,uint32(o)+16))
if ho&4!=0{goto aC
}
if aV==0{goto aD
}
hq= *_i32(a,uint32(o))
a7= *_i32(a,uint32(hq+aW<<2))
d2=0
d3=16
a8=int32(uint32(a7)>>(uint(d3)%32))
if a8!=0{goto aE
}
d4=d2
aF:if a8!=0{goto aG
}
a9=a7
aH:ba=int32(uint32(a9)>>8)
if ba!=0{goto aI
}
d5=0
aJ:if ba!=0{goto aK
}
bb=a9
aL:bc=int32(uint32(bb)>>4)
if bc!=0{goto aM
}
d6=0
aN:if bc!=0{goto aO
}
bd=bb
aP:be=int32(uint32(bd)>>2)
if be!=0{goto aQ
}
d7=0
aR:if be!=0{goto aS
}
d8=bd
aT:bf=aW<<5|base.B2i32(a7!=d2)|d4|d5|d6|d7+base.B2i32(1<uint32(d8))
i:if bf<=511{goto aU
}
hu= *_i32(a,uint32(l0)+96)
i=Fn17281(m,hu)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
if i==0{cN=g
H=g
goto j
}
bg= *_i32(a,uint32(l0)+72)
if bg==0{goto aV
}
b=bg
aW:eb= *_i32(a,uint32(l0)+68)
if eb!=0{c=eb
goto k
}
ec=Fn17308(m)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if ec!=0{c=ec
goto k
}
d=0
b:cN=b
H=d
j:Fn17928(m)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
Fn17929(m,9118804,380,8413872)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
gn=0
Fn17930(m,5,524291,gn,gn)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
iw= *_i32(a,uint32(l0)+68)
if iw!=H{goto aX
}
aY:cO=cN
gq=g
aZ:iz= *_i32(a,uint32(l0)+72)
if iz!=cO{goto a0
}
l:Fn17285(m,i)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
I=gq
goto d
L:dk= *_i32(a,uint32(h)+8)
if 0<dk{goto a1
}
dA=ay
a2:if az!=0{goto a3
}
dB=0
a4:aT=dB
goto h
a1:hj= *_i32(a,uint32(h))
aB=hj
w=aA
dl=ay
dm=dk
dn=ay
a5:if w!=0{goto a6
}
aC= -1
a7:do=0
dp=16
aD= *_i32(a,uint32(aB))
aE=int32(uint32(aD)>>(uint(dp)%32))
if aE!=0{goto a8
}
dq=do
a9:dr=0
if aE!=0{goto ba
}
aF=aD
bb:aG=int32(uint32(aF)>>8)
if aG!=0{goto bc
}
ds=dr
bd:if aG!=0{goto be
}
aH=aF
bf:aI=int32(uint32(aH)>>4)
if aI!=0{goto bg
}
dt=0
bh:if aI!=0{goto bi
}
aJ=aH
bj:aK=int32(uint32(aJ)>>2)
if aK!=0{goto bk
}
du=0
bl:if aK!=0{goto bm
}
dv=aJ
bn:if w!=0{goto bo
}
dw=dq|base.B2i32(aD!=dr)|ds|dt|du+base.B2i32(1<uint32(dv))
bp:dx=(aC^-1)&32+dl+dw
dy=1
dz=dm-dy
if dz!=0{aB=aB+4
w=w-dy
dl=dx
dm=dz
dn=aC
goto a5
}
dA=dx
goto a2
a6:aC=dn
goto a7
a8:dq=dp
goto a9
ba:aF=aE
goto bb
bc:ds=8
goto bd
be:aH=aG
goto bf
bg:dt=4
goto bh
bi:aJ=aI
goto bj
bk:du=2
goto bl
bm:dv=aK
goto bn
bo:dw=do
goto bp
a3:dB=dA
goto a4
M:aT=0
goto h
N:dE=dD
goto O
P:aN=aM
goto Q
R:dF=8
goto S
T:aP=aO
goto U
V:dG=4
goto W
X:aR=aQ
goto Y
Z:dH=2
goto aa
ab:dI=aS
goto ac
aC:dK= *_i32(a,uint32(o)+8)
if 0<dK{goto bq
}
d0=aU
br:if aV!=0{goto bs
}
d1=0
bt:bf=d1
goto i
bq:hp= *_i32(a,uint32(o))
aX=hp
x=aW
dL=aU
dM=dK
dN=aU
bu:if x!=0{goto bv
}
aY= -1
bw:dO=0
dP=16
aZ= *_i32(a,uint32(aX))
a0=int32(uint32(aZ)>>(uint(dP)%32))
if a0!=0{goto bx
}
dQ=dO
by:dR=0
if a0!=0{goto bz
}
a1=aZ
bA:a2=int32(uint32(a1)>>8)
if a2!=0{goto bB
}
dS=dR
bC:if a2!=0{goto bD
}
a3=a1
bE:a4=int32(uint32(a3)>>4)
if a4!=0{goto bF
}
dT=0
bG:if a4!=0{goto bH
}
a5=a3
bI:a6=int32(uint32(a5)>>2)
if a6!=0{goto bJ
}
dU=0
bK:if a6!=0{goto bL
}
dV=a5
bM:if x!=0{goto bN
}
dW=dQ|base.B2i32(aZ!=dR)|dS|dT|dU+base.B2i32(1<uint32(dV))
bO:dX=(aY^-1)&32+dL+dW
dY=1
dZ=dM-dY
if dZ!=0{aX=aX+4
x=x-dY
dL=dX
dM=dZ
dN=aY
goto bu
}
d0=dX
goto br
bv:aY=dN
goto bw
bx:dQ=dP
goto by
bz:a1=a0
goto bA
bB:dS=8
goto bC
bD:a3=a2
goto bE
bF:dT=4
goto bG
bH:a5=a4
goto bI
bJ:dU=2
goto bK
bL:dV=a6
goto bM
bN:dW=dO
goto bO
bs:d1=d0
goto bt
aD:bf=0
goto i
aE:d4=d3
goto aF
aG:a9=a8
goto aH
aI:d5=8
goto aJ
aK:bb=ba
goto aL
aM:d6=4
goto aN
aO:bd=bc
goto aP
aQ:d7=2
goto aR
aS:d8=be
goto aT
aU:Fn17928(m)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
Fn17929(m,9118804,288,8413872)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
d9=0
Fn17930(m,5,126,d9,d9)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
I=0
goto d
bP: *_i32(a,uint32(l0)+72)=b
*_i32(a,uint32(l0)+68)=c
gp=1
iy= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=iy+gp
cO=b
gq=gp
goto aZ
aV:ea=Fn17309(m)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
if ea==0{cN=g
H=g
goto j
}
b=ea
goto aW
k:if bg!=0{goto c
}
if l0==0{goto bQ
}
hy= *_i32(a,uint32(l0)+36)
ed=hy
bR:if ed!=0{goto bS
}
h3= *_i32(a,uint32(l0)+12)
if h3==0{goto bT
}
ij= *_i32(a,uint32(l0)+96)
ik=Fn18688(m,ij,n,1,0)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
if ik==0{d=c
goto b
}
r= *_i32(a,uint32(l0)+12)
cr=0
cs= *_i32(a,uint32(r)+4)
ct=cs-1
im=int32(*_u8(a,uint32(r)+16))
if im&4!=0{goto bU
}
if cs==0{goto bV
}
io= *_i32(a,uint32(r))
cE= *_i32(a,uint32(io+ct<<2))
gg=0
gh=16
cF=int32(uint32(cE)>>(uint(gh)%32))
if cF!=0{goto bW
}
gi=gg
bX:if cF!=0{goto bY
}
cG=cE
bZ:cH=int32(uint32(cG)>>8)
if cH!=0{goto b0
}
gj=0
b1:if cH!=0{goto b2
}
cI=cG
b3:cJ=int32(uint32(cI)>>4)
if cJ!=0{goto b4
}
gk=0
b5:if cJ!=0{goto b6
}
cK=cI
b7:cL=int32(uint32(cK)>>2)
if cL!=0{goto b8
}
gl=0
b9:if cL!=0{goto ca
}
gm=cK
cb:cM=ct<<5|base.B2i32(cE!=gg)|gi|gj|gk|gl+base.B2i32(1<uint32(gm))
m:ip=Fn18663(m,i,n,cM,80,b)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
if ip==0{d=c
goto b
}
c:ir=Fn18139(m,i,l0,b,c)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
if ir!=0{goto bP
}
d=c
goto b
bQ:ed=0
goto bR
bS:p= *_i32(a,uint32(l0)+8)
bh=0
bi= *_i32(a,uint32(p)+4)
bj=bi-1
hz=int32(*_u8(a,uint32(p)+16))
if hz&4!=0{goto cc
}
if bi==0{goto cd
}
hB= *_i32(a,uint32(p))
bu= *_i32(a,uint32(hB+bj<<2))
ew=0
ex=16
bv=int32(uint32(bu)>>(uint(ex)%32))
if bv!=0{goto ce
}
ey=ew
cf:if bv!=0{goto cg
}
bw=bu
ch:bx=int32(uint32(bw)>>8)
if bx!=0{goto ci
}
ez=0
cj:if bx!=0{goto ck
}
by=bw
cl:bz=int32(uint32(by)>>4)
if bz!=0{goto cm
}
eA=0
cn:if bz!=0{goto co
}
bA=by
cp:bB=int32(uint32(bA)>>2)
if bB!=0{goto cq
}
eB=0
cr:if bB!=0{goto cs
}
eC=bA
ct:e=bj<<5|base.B2i32(bu!=ew)|ey|ez|eA|eB+base.B2i32(1<uint32(eC))
n:bC=base.I32_rotl(e-2048,int32(23))
if base.B2i32(uint32(bC)<=26)&(int32(base.Ui32(int32(67115285))>>(uint(bC)%32))&1)==0{goto cu
}
hV=int32(*_u16(a,uint32(bC<<1)+uint32(_consts[209])))
z=hV
e:j= *_i32(a,uint32(l0)+12)
if j==0{d=c
goto b
}
hW= *_i32(a,uint32(l0)+64)
bE=0
bF= *_i32(a,uint32(j)+4)
bG=bF-1
hX=int32(*_u8(a,uint32(j)+16))
if hX&4!=0{goto cv
}
if bF==0{goto cw
}
hZ= *_i32(a,uint32(j))
bR= *_i32(a,uint32(hZ+bG<<2))
fh=0
fi=16
bS=int32(uint32(bR)>>(uint(fi)%32))
if bS!=0{goto cx
}
fj=fh
cy:if bS!=0{goto cz
}
bT=bR
cA:bU=int32(uint32(bT)>>8)
if bU!=0{goto cB
}
fk=0
cC:if bU!=0{goto cD
}
bV=bT
cE:bW=int32(uint32(bV)>>4)
if bW!=0{goto cF
}
fl=0
cG:if bW!=0{goto cH
}
bX=bV
cI:bY=int32(uint32(bX)>>2)
if bY!=0{goto cJ
}
fm=0
cK:if bY!=0{goto cL
}
fn=bX
cM:bZ=bG<<5|base.B2i32(bR!=fh)|fj|fk|fl|fm+base.B2i32(1<uint32(fn))
o:if bZ<hW{d=c
goto b
}
h0= *_i32(a,uint32(l0)+64)
h1=Fn18663(m,i,n,h0,z&65535,b)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
if h1!=0{goto c
}
d=c
goto b
cc:ee= *_i32(a,uint32(p)+8)
if 0<ee{goto cN
}
eu=bh
cO:if bi!=0{goto cP
}
ev=0
cQ:e=ev
goto n
cN:hA= *_i32(a,uint32(p))
bk=hA
y=bj
ef=bh
eg=ee
eh=bh
cR:if y!=0{goto cS
}
bl= -1
cT:ei=0
ej=16
bm= *_i32(a,uint32(bk))
bn=int32(uint32(bm)>>(uint(ej)%32))
if bn!=0{goto cU
}
ek=ei
cV:el=0
if bn!=0{goto cW
}
bo=bm
cX:bp=int32(uint32(bo)>>8)
if bp!=0{goto cY
}
em=el
cZ:if bp!=0{goto c0
}
bq=bo
c1:br=int32(uint32(bq)>>4)
if br!=0{goto c2
}
en=0
c3:if br!=0{goto c4
}
bs=bq
c5:bt=int32(uint32(bs)>>2)
if bt!=0{goto c6
}
eo=0
c7:if bt!=0{goto c8
}
ep=bs
c9:if y!=0{goto da
}
eq=ek|base.B2i32(bm!=el)|em|en|eo+base.B2i32(1<uint32(ep))
db:er=(bl^-1)&32+ef+eq
es=1
et=eg-es
if et!=0{bk=bk+4
y=y-es
ef=er
eg=et
eh=bl
goto cR
}
eu=er
goto cO
cS:bl=eh
goto cT
cU:ek=ej
goto cV
cW:bo=bn
goto cX
cY:em=8
goto cZ
c0:bq=bp
goto c1
c2:en=4
goto c3
c4:bs=br
goto c5
c6:eo=2
goto c7
c8:ep=bt
goto c9
da:eq=ei
goto db
cP:ev=eu
goto cQ
cd:e=0
goto n
ce:ey=ex
goto cf
cg:bw=bv
goto ch
ci:ez=8
goto cj
ck:by=bx
goto cl
cm:eA=4
goto cn
co:bA=bz
goto cp
cq:eB=2
goto cr
cs:eC=bB
goto ct
cu:if 687736<e{z=1200
goto e
}
if e<8{z=0
goto e
}
gr=base.I64_extend_i32_u(e)*181704
k=gr
eD=0
dc:eE=eD+262144
cP=int64(uint64(k)>>1)
if 1048575<uint64(k){k=cP
eD=eE
goto dc
}
hC=base.B2i32(741455<uint64(k))
if 741455<uint64(k){goto dd
}
eF=0
de:if 741455<uint64(k){goto df
}
gs=18
dg:s=int64(uint64(cP*cP)>>(uint(gs)%64))
hD=base.B2i32(370727<uint64(s))
if 370727<uint64(s){goto dh
}
eG=0
di:if 370727<uint64(s){goto dj
}
gt=18
dk:t=int64(uint64(s*s)>>(uint(gt)%64))
hE=base.B2i32(370727<uint64(t))
if 370727<uint64(t){goto dl
}
eH=0
dm:if 370727<uint64(t){goto dn
}
gu=18
do:gv=int64(uint64(t*t)>>(uint(gu)%64))
J=gv*gv
hF=base.B2i32(137438953471<uint64(J))
if 137438953471<uint64(J){goto dp
}
eI=0
dq:if 137438953471<uint64(J){goto dr
}
gw=18
ds:gx=int64(uint64(J)>>(uint(gw)%64))
K=gx*gx
hG=base.B2i32(137438953471<uint64(K))
if 137438953471<uint64(K){goto dt
}
eJ=0
du:if 137438953471<uint64(K){goto dv
}
gy=18
dw:gz=int64(uint64(K)>>(uint(gy)%64))
L=gz*gz
hH=base.B2i32(137438953471<uint64(L))
if 137438953471<uint64(L){goto dx
}
eK=0
dy:if 137438953471<uint64(L){goto dz
}
gA=18
dA:gB=int64(uint64(L)>>(uint(gA)%64))
N=gB*gB
hI=base.B2i32(137438953471<uint64(N))
if 137438953471<uint64(N){goto dB
}
eL=0
dC:if 137438953471<uint64(N){goto dD
}
gC=18
dE:gD=int64(uint64(N)>>(uint(gC)%64))
O=gD*gD
hJ=base.B2i32(137438953471<uint64(O))
if 137438953471<uint64(O){goto dF
}
eM=0
dG:if 137438953471<uint64(O){goto dH
}
gE=18
dI:gF=int64(uint64(O)>>(uint(gE)%64))
P=gF*gF
hK=base.B2i32(137438953471<uint64(P))
if 137438953471<uint64(P){goto dJ
}
eN=0
dK:if 137438953471<uint64(P){goto dL
}
gG=18
dM:gH=int64(uint64(P)>>(uint(gG)%64))
Q=gH*gH
hL=base.B2i32(137438953471<uint64(Q))
if 137438953471<uint64(Q){goto dN
}
eO=0
dO:if 137438953471<uint64(Q){goto dP
}
gI=18
dQ:gJ=int64(uint64(Q)>>(uint(gI)%64))
R=gJ*gJ
hM=base.B2i32(137438953471<uint64(R))
if 137438953471<uint64(R){goto dR
}
eP=0
dS:if 137438953471<uint64(R){goto dT
}
gK=18
dU:gL=int64(uint64(R)>>(uint(gK)%64))
S=gL*gL
hN=base.B2i32(137438953471<uint64(S))
if 137438953471<uint64(S){goto dV
}
eQ=0
dW:if 137438953471<uint64(S){goto dX
}
gM=18
dY:gN=int64(uint64(S)>>(uint(gM)%64))
T=gN*gN
hO=base.B2i32(137438953471<uint64(T))
if 137438953471<uint64(T){goto dZ
}
eR=0
d0:if 137438953471<uint64(T){goto d1
}
gO=18
d2:gP=int64(uint64(T)>>(uint(gO)%64))
U=gP*gP
hP=base.B2i32(137438953471<uint64(U))
if 137438953471<uint64(U){goto d3
}
eS=0
d4:if 137438953471<uint64(U){goto d5
}
gQ=18
d6:gR=int64(uint64(U)>>(uint(gQ)%64))
V=gR*gR
hQ=base.B2i32(137438953471<uint64(V))
if 137438953471<uint64(V){goto d7
}
eT=0
d8:if 137438953471<uint64(V){goto d9
}
gS=18
ea:gT=int64(uint64(V)>>(uint(gS)%64))
W=gT*gT
hR=base.B2i32(137438953471<uint64(W))
if 137438953471<uint64(W){goto eb
}
eU=0
ec:if 137438953471<uint64(W){goto ed
}
gU=18
ee:gV=int64(uint64(W)>>(uint(gU)%64))
X=gV*gV
hS=base.B2i32(137438953471<uint64(X))
if 137438953471<uint64(X){goto ef
}
eV=0
eg:if 137438953471<uint64(X){goto eh
}
gW=18
ei:gX=int64(uint64(X)>>(uint(gW)%64))
cQ=18
gY=base.I64_div_u_s(base.I64_extend_i32_u(eE|(eF|eG|eH|eI|eJ|eK)+eL+eM+eN+eO+eP+eQ+eR+eS+eT+eU+eV+base.B2i32(137438953471<uint64(gX*gX)))<<(uint(cQ)%64),int64(378193))
f=63
cR=0
u=int64(uint64(int64(uint64(gY*gr)>>(uint(cQ)%64))*gY)>>(uint(cQ)%64))
ej:gZ=1
g0=cR<<(uint(gZ)%64)
g1=g0|gZ
Y=cR*g1*6
hT=base.B2i32(uint64(Y)<uint64(int64(uint64(u)>>(uint(f)%64))))
if uint64(Y)<uint64(int64(uint64(u)>>(uint(f)%64))){goto ek
}
cS=g0
el:g2=1
g3=cS<<(uint(g2)%64)
g4=g3|g2
Z=cS*g4*6
g5= -1
aa=f-3
g6=0
if uint64(Y)<uint64(int64(uint64(u)>>(uint(f)%64))){goto em
}
g7=g6
en:ab=g7+u
hU=base.B2i32(uint64(Z)<uint64(int64(uint64(ab)>>(uint(aa)%64))))
if uint64(Z)<uint64(int64(uint64(ab)>>(uint(aa)%64))){goto eo
}
g8=g6
ep:if uint64(Z)<uint64(int64(uint64(ab)>>(uint(aa)%64))){goto eq
}
cT=g3
er:if 5<f{f=f-6
cR=cT
u=g8+ab
goto ej
}
iD=base.I64_div_u_s(int64(uint64(cT*2064801792)>>18)-1229455,int64(181704))
eW=(base.I32_wrap_i64(iD)+4)&65528
if uint32(e)<15361{goto es
}
eX=1200
et:if uint32(e)<7681{goto eu
}
bD=eX
ev:if uint32(eW)<uint32(bD){goto ew
}
eY=bD
ex:z=eY
goto e
dd:eF=131072
goto de
df:gs=19
goto dg
dh:eG=65536
goto di
dj:gt=19
goto dk
dl:eH=32768
goto dm
dn:gu=19
goto do
dp:eI=16384
goto dq
dr:gw=19
goto ds
dt:eJ=8192
goto du
dv:gy=19
goto dw
dx:eK=4096
goto dy
dz:gA=19
goto dA
dB:eL=2048
goto dC
dD:gC=19
goto dE
dF:eM=1024
goto dG
dH:gE=19
goto dI
dJ:eN=512
goto dK
dL:gG=19
goto dM
dN:eO=256
goto dO
dP:gI=19
goto dQ
dR:eP=128
goto dS
dT:gK=19
goto dU
dV:eQ=64
goto dW
dX:gM=19
goto dY
dZ:eR=32
goto d0
d1:gO=19
goto d2
d3:eS=16
goto d4
d5:gQ=19
goto d6
d7:eT=8
goto d8
d9:gS=19
goto ea
eb:eU=4
goto ec
ed:gU=19
goto ee
ef:eV=2
goto eg
eh:gW=19
goto ei
ek:cS=g1
goto el
em:g7=(Y^g5)<<(uint(f)%64)
goto en
eo:g8=(Z^g5)<<(uint(aa)%64)
goto ep
eq:cT=g4
goto er
es:eX=256
goto et
eu:bD=192
goto ev
ew:eY=eW
goto ex
cv:eZ= *_i32(a,uint32(j)+8)
if 0<eZ{goto ey
}
ff=bE
ez:if bF!=0{goto eA
}
fg=0
eB:bZ=fg
goto o
ey:hY= *_i32(a,uint32(j))
bH=hY
A=bG
e0=bE
e1=eZ
e2=bE
eC:if A!=0{goto eD
}
bI= -1
eE:e3=0
e4=16
bJ= *_i32(a,uint32(bH))
bK=int32(uint32(bJ)>>(uint(e4)%32))
if bK!=0{goto eF
}
e5=e3
eG:e6=0
if bK!=0{goto eH
}
bL=bJ
eI:bM=int32(uint32(bL)>>8)
if bM!=0{goto eJ
}
e7=e6
eK:if bM!=0{goto eL
}
bN=bL
eM:bO=int32(uint32(bN)>>4)
if bO!=0{goto eN
}
e8=0
eO:if bO!=0{goto eP
}
bP=bN
eQ:bQ=int32(uint32(bP)>>2)
if bQ!=0{goto eR
}
e9=0
eS:if bQ!=0{goto eT
}
fa=bP
eU:if A!=0{goto eV
}
fb=e5|base.B2i32(bJ!=e6)|e7|e8|e9+base.B2i32(1<uint32(fa))
eW:fc=(bI^-1)&32+e0+fb
fd=1
fe=e1-fd
if fe!=0{bH=bH+4
A=A-fd
e0=fc
e1=fe
e2=bI
goto eC
}
ff=fc
goto ez
eD:bI=e2
goto eE
eF:e5=e4
goto eG
eH:bL=bK
goto eI
eJ:e7=8
goto eK
eL:bN=bM
goto eM
eN:e8=4
goto eO
eP:bP=bO
goto eQ
eR:e9=2
goto eS
eT:fa=bQ
goto eU
eV:fb=e3
goto eW
eA:fg=ff
goto eB
cw:bZ=0
goto o
cx:fj=fi
goto cy
cz:bT=bS
goto cA
cB:fk=8
goto cC
cD:bV=bU
goto cE
cF:fl=4
goto cG
cH:bX=bW
goto cI
cJ:fm=2
goto cK
cL:fn=bY
goto cM
bT:q= *_i32(a,uint32(l0)+8)
b0=0
b1= *_i32(a,uint32(q)+4)
b2=b1-1
h4=int32(*_u8(a,uint32(q)+16))
if h4&4!=0{goto eX
}
if b1==0{goto eY
}
h6= *_i32(a,uint32(q))
cd= *_i32(a,uint32(h6+b2<<2))
fG=0
fH=16
ce=int32(uint32(cd)>>(uint(fH)%32))
if ce!=0{goto eZ
}
fI=fG
e0:if ce!=0{goto e1
}
cf=cd
e2:cg=int32(uint32(cf)>>8)
if cg!=0{goto e3
}
fJ=0
e4:if cg!=0{goto e5
}
ch=cf
e6:ci=int32(uint32(ch)>>4)
if ci!=0{goto e7
}
fK=0
e8:if ci!=0{goto e9
}
cj=ch
fa:ck=int32(uint32(cj)>>2)
if ck!=0{goto fb
}
fL=0
fc:if ck!=0{goto fd
}
fM=cj
fe:C=b2<<5|base.B2i32(cd!=fG)|fI|fJ|fK|fL+base.B2i32(1<uint32(fM))
p:D= *_i32(a,uint32(l0)+64)
if C<=D{d=c
goto b
}
cl=C-2
if D<cl{goto ff
}
fN=cl
fg:if D!=0{goto fh
}
fO=cl
fi:fP=0
h7=Fn17648(m,b,fO,fP,fP,i)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
if h7==0{d=c
goto b
}
cm= *_i32(a,uint32(l0)+16)
fQ=2
fR= *_i32(a,uint32(cm)+4)
if fR==1{goto fj
}
fk:fS=base.B2i32(fQ|fR==0)
fl:if fS==0{goto c
}
fT= *_i32(a,uint32(n))
ic= *_i32(a,uint32(fT)+4)
if ic<=0{fU=0
goto fm
}
id= *_i32(a,uint32(fT))
ie= *_i32(a,uint32(id+0))
fU=int32(uint32(ie)>>2)&1
fm:if fU!=0{goto c
}
ig= *_i32(a,uint32(b)+4)
if ig<=0{cq=g
goto q
}
cn= *_i32(a,uint32(b))
ih= *_i32(a,uint32(cn))
*_i32(a,uint32(cn))=ih& -2
fV=1
E= *_i32(a,uint32(b)+4)
if 0<E{goto fn
}
fX=E
fo:if fX!=0{cq=fV
goto q
}
*_i32(a,uint32(b)+12)=0
cq=fV
q:if cq!=0{goto c
}
d=c
goto b
eX:fo= *_i32(a,uint32(q)+8)
if 0<fo{goto fp
}
fE=b0
fq:if b1!=0{goto fr
}
fF=0
fs:C=fF
goto p
fp:h5= *_i32(a,uint32(q))
b3=h5
B=b2
fp=b0
fq=fo
fr=b0
ft:if B!=0{goto fu
}
b4= -1
fv:fs=0
ft=16
b5= *_i32(a,uint32(b3))
b6=int32(uint32(b5)>>(uint(ft)%32))
if b6!=0{goto fw
}
fu=fs
fx:fv=0
if b6!=0{goto fy
}
b7=b5
fz:b8=int32(uint32(b7)>>8)
if b8!=0{goto fA
}
fw=fv
fB:if b8!=0{goto fC
}
b9=b7
fD:ca=int32(uint32(b9)>>4)
if ca!=0{goto fE
}
fx=0
fF:if ca!=0{goto fG
}
cb=b9
fH:cc=int32(uint32(cb)>>2)
if cc!=0{goto fI
}
fy=0
fJ:if cc!=0{goto fK
}
fz=cb
fL:if B!=0{goto fM
}
fA=fu|base.B2i32(b5!=fv)|fw|fx|fy+base.B2i32(1<uint32(fz))
fN:fB=(b4^-1)&32+fp+fA
fC=1
fD=fq-fC
if fD!=0{b3=b3+4
B=B-fC
fp=fB
fq=fD
fr=b4
goto ft
}
fE=fB
goto fq
fu:b4=fr
goto fv
fw:fu=ft
goto fx
fy:b7=b6
goto fz
fA:fw=8
goto fB
fC:b9=b8
goto fD
fE:fx=4
goto fF
fG:cb=ca
goto fH
fI:fy=2
goto fJ
fK:fz=cc
goto fL
fM:fA=fs
goto fN
fr:fF=fE
goto fs
eY:C=0
goto p
eZ:fI=fH
goto e0
e1:cf=ce
goto e2
e3:fJ=8
goto e4
e5:ch=cg
goto e6
e7:fK=4
goto e8
e9:cj=ci
goto fa
fb:fL=2
goto fc
fd:fM=ck
goto fe
ff:fN=D
goto fg
fh:fO=fN
goto fi
fO:ib= *_i32(a,uint32(cm)+12)
fS=base.B2i32(ib==0)
goto fl
fj:h9= *_i32(a,uint32(cm))
ia= *_i32(a,uint32(h9))
if ia==fQ{goto fO
}
goto fk
fn:F=E
co=E<<2+cn-4
fP:ii= *_i32(a,uint32(co))
if ii!=0{cp=F
goto fQ
}
fW=1
if fW<F{F=F-fW
co=co-4
goto fP
}
cp=0
fQ: *_i32(a,uint32(b)+4)=cp
fX=cp
goto fo
bU:fY= *_i32(a,uint32(r)+8)
if 0<fY{goto fR
}
ge=cr
fS:if cs!=0{goto fT
}
gf=0
fU:cM=gf
goto m
fR:in= *_i32(a,uint32(r))
cu=in
G=ct
fZ=cr
f0=fY
f1=cr
fV:if G!=0{goto fW
}
cv= -1
fX:f2=0
f3=16
cw= *_i32(a,uint32(cu))
cx=int32(uint32(cw)>>(uint(f3)%32))
if cx!=0{goto fY
}
f4=f2
fZ:f5=0
if cx!=0{goto f0
}
cy=cw
f1:cz=int32(uint32(cy)>>8)
if cz!=0{goto f2
}
f6=f5
f3:if cz!=0{goto f4
}
cA=cy
f5:cB=int32(uint32(cA)>>4)
if cB!=0{goto f6
}
f7=0
f7:if cB!=0{goto f8
}
cC=cA
f9:cD=int32(uint32(cC)>>2)
if cD!=0{goto ga
}
f8=0
gb:if cD!=0{goto gc
}
f9=cC
gd:if G!=0{goto ge
}
ga=f4|base.B2i32(cw!=f5)|f6|f7|f8+base.B2i32(1<uint32(f9))
gf:gb=(cv^-1)&32+fZ+ga
gc=1
gd=f0-gc
if gd!=0{cu=cu+4
G=G-gc
fZ=gb
f0=gd
f1=cv
goto fV
}
ge=gb
goto fS
fW:cv=f1
goto fX
fY:f4=f3
goto fZ
f0:cy=cx
goto f1
f2:f6=8
goto f3
f4:cA=cz
goto f5
f6:f7=4
goto f7
f8:cC=cB
goto f9
ga:f8=2
goto gb
gc:f9=cD
goto gd
ge:ga=f2
goto gf
fT:gf=ge
goto fU
bV:cM=0
goto m
bW:gi=gh
goto bX
bY:cG=cF
goto bZ
b0:gj=8
goto b1
b2:cI=cH
goto b3
b4:gk=4
goto b5
b6:cK=cJ
goto b7
b8:gl=2
goto b9
ca:gm=cL
goto cb
aX:Fn17307(m,H)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
goto aY
a0:Fn17307(m,cO)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
goto l
goto l
}
func Fn18887(m*base.Module,l0 int32)int32{a:=m.M
var j,X,g,Y,Z,C,aa,D,ab,E,F,ac,ad,q,G,ae int32
var af,ag,H,ah,n,I,h,ai,aj,J,ak,o,e,r,s,k int32
var t,p,al,am,an,c,ao,u,b,v,d,K,L,N,w,O int32
var ap,aq,ar,P,as,at,au,Q,R,x,f,av,S,aw,y,T int32
var i,z,A,U,ax,ay,az,B,aA,V,l int32
var W,aB,aC int64
_,_=ap,aq
j=0
X=m.G0
g=X-32
m.G0=g
if l0==j{goto h
}
D= *_i32(a,uint32(l0)+8)
if D==0{goto i
}
ab= *_i32(a,uint32(D))
E=ab
j:F=int32(uint32(E*20+27)>>3)
ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(l0)+4)
q=ad<<3
if q==0{n=j
goto f
}
G=Fn18826(m,q,9132556,469)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if G!=0{n=G
goto f
}
Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9132556,471,8780891)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
H=0
Fn17930(m,15,111,H,H)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
l=j
c:m.G0=g+32
return l
h:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9132556,459,8780891)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
C=0
Fn17930(m,15,786690,C,C)
a=m.M
aa=m.ExcPending
if aa==0{l=j
goto c
}
a:return 0
i:E= -1
goto j
f:I=(F+ac)<<3
h=Fn18826(m,I,9132556,475)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if h==0{goto k
}
J= *_i32(a,uint32(l0)+8)
if J==0{goto l
}
ak= *_i32(a,uint32(J))
o=ak
m:if o<=0{goto n
}
e=h
r=h+F<<3
s=n
k=j
o:t= *_i32(a,uint32(l0)+8)
p=0
if t==p{c=p
goto d
}
if k<0{c=p
goto d
}
al= *_i32(a,uint32(t))
if al<=k{c=p
goto d
}
am= *_i32(a,uint32(t)+4)
an= *_i32(a,uint32(am+k<<2))
c=an
d: *_i32(a,uint32(e+16))= -1
ao= *_i32(a,uint32(c))
*_i32(a,uint32(e))=ao
u= *_i32(a,uint32(c)+4)
*_i32(a,uint32(e+4))=u
b= *_i32(a,uint32(c)+12)
*_i32(a,uint32(e+12))=b
v= *_i32(a,uint32(c)+8)
if v!=0{goto p
}
d=r
q: *_i32(a,uint32(e+8))=d
K= *_i32(a,uint32(c)+16)
if v!=0{goto r
}
L=K
s:if v!=0{goto t
}
N=0
u:w= *_i32(a,uint32(c)+20)
if w!=0{goto v
}
switch u-4{case 0,1:goto w
case 2,3:goto x
default:}
if 9<=uint32(b){goto y
}
if b==0{goto b
}
if b==0{goto b
}
base.MemoryCopy(m,d,c+32,b)
b:Q=k+1
if o!=Q{e=e+20
r=r+L<<3
s=N<<3+s
k=Q
goto o
}
R=o
z:x=g+12
*_i32(a,uint32(x)+16)=0
W=0
*_i64(a,uint32(x)+8)=W
*_i64(a,uint32(x))=W
f=h+R*20
av= *_i32(a,uint32(g)+28)
*_i32(a,uint32(f)+16)=av
aB= *_i64(a,uint32(g)+20)
*_i64(a,uint32(f)+8)=aB
aC= *_i64(a,uint32(g)+12)
*_i64(a,uint32(f))=aC
*_i32(a,uint32(f)+12)=q
*_i64(a,uint32(f))=545460846592
*_i32(a,uint32(f)+8)=n
*_i64(a,uint32(l0))=0
*_i32(a,uint32(f)+16)=I
S= *_i32(a,uint32(l0)+8)
if S==0{goto A
}
aw= *_i32(a,uint32(S))
y=aw
B:if y<=0{l=h
goto c
}
T=y
C:i= *_i32(a,uint32(l0)+8)
z=0
if i==z{B=z
goto g
}
A= *_i32(a,uint32(i))
if A==0{B=z
goto g
}
U=A-1
*_i32(a,uint32(i))=U
ax= *_i32(a,uint32(i)+8)
*_i32(a,uint32(i)+8)=base.B2i32(ax!=0)|base.B2i32(A<3)
ay= *_i32(a,uint32(i)+4)
az= *_i32(a,uint32(ay+U<<2))
B=az
g:Fn18829(m,B,9132556,110)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
V=T-1
if V!=0{T=V
goto C
}
l=h
goto c
k:Fn18829(m,n,9132556,477)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
l=0
goto c
l:o= -1
goto m
n:R=0
goto z
p:d=s
goto q
r:L=0
goto s
t:N=K
goto u
v:if u==2{goto D
}
if b<0{goto E
}
aq=Fn17320(m,w,d,b,1,0)
a=m.M
E:goto b
D:if b<0{goto F
}
O=1
ap=Fn17320(m,w,d,b,O,O)
a=m.M
F:goto b
w:P= *_i32(a,uint32(c)+24)
if P!=0{goto G
}
if b==0{goto e
}
base.MemoryFill(m,d,int32(0),b)
e:as= *_i32(a,uint32(c)+4)
if as!=4{goto b
}
at= *_i32(a,uint32(c)+12)
au=0
*_u8(a,uint32(d+at))=uint8(au)
goto b
x:ar= *_i32(a,uint32(c)+24)
*_i32(a,uint32(d))=ar
goto b
G:if b==0{goto e
}
base.MemoryCopy(m,d,P,b)
goto e
y:if b==0{goto b
}
base.MemoryFill(m,d,int32(0),b)
goto b
A:y= -1
goto B
}
func Fn19410(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,g,C,D,n,E,o,F,c,G,H,I,p,J,b,K int32
var L,N,q,O,P,Q,r,h,i,j,k,R,S,T,U,s int32
var V,t,W,X,Y,Z,aa,u,ab,ac,ad,ae,af,v,ag,ah int32
var ai,aj,ak,w,al,x,l,am,an,ao,ap,y,aq,ar,as,at int32
var au,z,av,aw,ax,A,ay,d,e,az,aA,B int32
f=m.G0
g=f+ -64
m.G0=g
if l6!=l2<<3{goto d
}
o=8
F=l6<<(uint(o)%32)|int32(uint32(l6)>>(uint(o)%32))
*_u16(a,uint32(g)+60)=uint16(F)
c=Fn18693(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if c==0{goto e
}
b=Fn18003(m,l0,9376522,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if b!=0{goto f
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9135599,316,8864272)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
q=0
Fn17930(m,4,786691,q,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
g:d=0
e= -1
b:Fn18694(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17981(m,d)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
B=e
h:m.G0=g- -64
return B
d:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9135599,294,8864272)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
n=0
Fn17930(m,4,786691,n,n)
a=m.M
E=m.ExcPending
if E==0{B= -1
goto h
}
a:return 0
f:P=Fn18689(m,c,l5,32,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if 0<P{goto i
}
Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9135599,321,8864272)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
A=0
Fn17930(m,4,786691,A,A)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d=b
e= -1
goto b
e:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9135599,303,8864272)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
p=0
Fn17930(m,4,786691,p,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto g
i:r=0
h=r
i=r
j=l2
j:k=0
R=Fn18689(m,c,k,k,k)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R<=0{goto k
}
t=8
W=h<<(uint(t)%32)|int32(uint32(h&65280)>>(uint(t)%32))
*_u16(a,uint32(g)+62)=uint16(W)
X=Fn18690(m,c,f+-2,2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X<=0{goto l
}
ac=Fn18690(m,c,l3,l4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<=0{goto m
}
ah=Fn18690(m,c,f+-4,2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah<=0{goto n
}
x=32
*_i32(a,uint32(g)+12)=x
l=i+x
if uint32(l2)<uint32(l){goto o
}
ar=Fn18691(m,c,l1+i,f+-52)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if 0<ar{goto c
}
Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9135599,361,8864272)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
z=0
Fn17930(m,4,786691,z,z)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d=b
e= -1
goto b
p:d=b
e=0
goto b
k:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9135599,327,8864272)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
s=0
Fn17930(m,4,786691,s,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=b
e= -1
goto b
l:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9135599,335,8864272)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
u=0
Fn17930(m,4,786691,u,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d=b
e= -1
goto b
m:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9135599,339,8864272)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
v=0
Fn17930(m,4,786691,v,v)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=b
e= -1
goto b
n:Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9135599,343,8864272)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
w=0
Fn17930(m,4,786691,w,w)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d=b
e= -1
goto b
c:if uint32(l)<uint32(l2){h=h+1
i=l
j=j-32
goto j
}
goto p
o:am=Fn18691(m,c,f+-48,f+-52)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am<=0{goto q
}
if j==0{goto c
}
base.MemoryCopy(m,l1+i,f+-48,j)
goto c
q:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9135599,355,8864272)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
y=0
Fn17930(m,4,786691,y,y)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
d=b
e= -1
goto b
}
func Fn19609(m*base.Module,l0 int32)int32{a:=m.M
var C,d,l,v,dc,bz,dd,bA,D,W,de,df,dg,w,bB,X int32
var bC,aP,dh,di,dj,bD,bE,bF,b,aQ,f,dk,dl,e,dm,bG int32
var dn,bH,E,Y,do,dp,dq,h,F,Z,dr,ds,dt,i,x,aa int32
var p,du,G,ab,bI,dv,bJ,dw,bK,bL,dx,dy,dz,ac,bM,ad int32
var ae,bN,dA,dB,dC,H,af,bO,dD,bP,dE,bQ,bR,dF,dG,dH int32
var ag,bS,dI,ah,ai,bT,dJ,dK,aR,aS,bU,bV,dL,dM,dN,I int32
var bW,q,y,r,dO,J,aj,bX,dP,bY,dQ,bZ,b0,dR,dS,dT int32
var ak,b1,al,am,b2,dU,dV,dW,K,an,b3,dX,b4,dY,b5,b6 int32
var dZ,d0,d1,ao,b7,d2,ap,aq,b8,d3,d4,aT,aU,b9,ca,d5 int32
var d6,d7,L,cb,s,aV,aW,aX,cc,cd,ce,aY,cf,aZ,a0,a1 int32
var a2,cg,ch,ci,a3,cj,a4,a5,a6,a7,ck,cl,cm,a8,cn,a9 int32
var ba,co,cp,d8,cq,bb,bc,bd,cr,cs,ct,be,cu,bf,d9,bg int32
var bh,N,O,ea,eb,cv,n,P,j,ec,ed,cw,ar,as,cx,cy int32
var at,bi,cz,ee,z,cA,ef,cB,eg,cC,bj,au,eh,ei,ej,g int32
var ek,A,av,t,el,Q,aw,cD,em,cE,en,cF,cG,eo,ep,eq int32
var ax,cH,ay,az,cI,er,es,et,R,aA,cJ,eu,cK,ev,cL,cM int32
var ew,ex,ey,aB,cN,ez,aC,aD,cO,eA,eB,bk,bl,cP,cQ,eC int32
var eD,eE,S,cR,u,bm,bn,bo,cS,cT,cU,bp,cV,bq,br,bs int32
var T,U,eF,eG,cW,o,V,k,eH,eI,cX,aE,aF,cY,cZ,aG int32
var bt,c0,eJ,B,c1,c2,c3,eK,c4,aH,eL,eM,eN,aI,aJ,aK int32
var eO,eP,eQ,aL,c5,aM,c6,aN,eR,eS,bu,bv,bw,bx,c7,c8 int32
var c9,by,da,aO,db,c int32
C=0
d=m.G0
l=d+ -64
m.G0=l
if l0==C{goto L
}
v=C
M:if l0==0{goto N
}
dc= *_i32(a,uint32(l0))
bz=dc
O:if bz-1<=v{goto P
}
aH=0
if l0==aH{aI=aH
goto k
}
if v<0{aI=aH
goto k
}
eL= *_i32(a,uint32(l0))
if eL<=v{aI=aH
goto k
}
eM= *_i32(a,uint32(l0)+4)
eN= *_i32(a,uint32(eM+v<<2))
aI=eN
k:aJ=v+1
aK=0
if l0==aK{aL=aK
goto l
}
if aJ<0{aL=aK
goto l
}
eO= *_i32(a,uint32(l0))
if eO<=aJ{aL=aK
goto l
}
eP= *_i32(a,uint32(l0)+4)
eQ= *_i32(a,uint32(eP+aJ<<2))
aL=eQ
l:c5= *_i32(a,uint32(aI))
aM= *_i32(a,uint32(c5))
if aM&-2!=2{c=C
goto a
}
c6= *_i32(a,uint32(aL))
aN= *_i32(a,uint32(c6))
if aN&-2!=2{c=C
goto a
}
eR= *_i32(a,uint32(c5)+8)
eS= *_i32(a,uint32(c6)+8)
if uint32(aM)<uint32(aN){goto Q
}
bu=aN
R:bv=0
if bu==bv{aO=bv
goto t
}
bw=eR
bx=eS
c7=bu
S:c8=int32(*_u8(a,uint32(bw)))
c9=int32(*_u8(a,uint32(bx)))
if c8==c9{goto T
}
aO=c8-c9
t:if aO!=0{goto U
}
db=aM-aN
V:if db<0{v=aJ
goto M
}
c=C
a:m.G0=l- -64
return c
L:c=1
goto a
N:bz= -1
goto O
P:if l0==0{goto W
}
dd= *_i32(a,uint32(l0))
bA=dd
X:if bA<=0{c=1
goto a
}
D=0
Y:W=0
if l0==W{w=W
goto m
}
if D<0{w=W
goto m
}
de= *_i32(a,uint32(l0))
if de<=D{w=W
goto m
}
df= *_i32(a,uint32(l0)+4)
dg= *_i32(a,uint32(df+D<<2))
w=dg
m:if w==0{goto Z
}
bB=0
X= *_i32(a,uint32(w))
if X==bB{b=bB
goto n
}
bC=0
aP= *_i32(a,uint32(X)+8)
if aP==bC{b=bC
goto n
}
dh= *_i32(a,uint32(X))
if dh<2{b=0
goto n
}
di=int32(*_u8(a,uint32(aP)+1))
dj=int32(*_u8(a,uint32(aP)))
bD=di|dj<<8
if bD==2{goto aa
}
bE=0
ab:if bD==1{goto ac
}
bF=bE
ad:b=bF
n:aQ= *_i32(a,uint32(w)+4)
if aQ==0{goto ae
}
f=0
dk= *_i32(a,uint32(aQ))
switch dk{case 0:goto g
case 1:goto af
default:c=f
goto a
}
W:bA= -1
goto X
ag:c=c2
goto a
Z:c=0
goto a
aa:bE=16
goto ab
ac:bF=4
goto ad
ae:c=0
goto a
g:c2=1
c3=D+c2
if l0==0{goto ah
}
eK= *_i32(a,uint32(l0))
c4=eK
ai:if c3<c4{D=c3
goto Y
}
goto ag
af:dl= *_i32(a,uint32(X))
if dl&-2!=2{goto aj
}
e= *_i32(a,uint32(aQ)+4)
if e==0{goto ak
}
dm= *_i32(a,uint32(e))
bG=dm
al:if bG==0{goto am
}
if e==0{goto an
}
dn= *_i32(a,uint32(e))
bH=dn
ao:if 2<=bH{goto ap
}
aq:if e==0{goto ar
}
eg= *_i32(a,uint32(e))
cC=eg
as:bj=cC-1
au=0
if e==au{g=au
goto o
}
if bj<0{g=au
goto o
}
eh= *_i32(a,uint32(e))
if eh<=bj{g=au
goto o
}
ei= *_i32(a,uint32(e)+4)
ej= *_i32(a,uint32(ei+bj<<2))
g=ej
o:if g==0{goto g
}
ek= *_i32(a,uint32(g))
if ek!=1{goto g
}
A=d+ -16
av=d+ -32
t=0
if g==t{u=t
goto b
}
el= *_i32(a,uint32(g))
switch el{case 0:goto at
case 1:goto au
default:u=t
}
b:if u==0{c=f
goto a
}
bm=0
if b==bm{bq=bm
goto u
}
bn=d+ -16
bo=d+ -32
cS=b
av:cT=int32(*_u8(a,uint32(bn)))
cU=int32(*_u8(a,uint32(bo)))
if cT==cU{goto aw
}
bq=cT-cU
u:if 0<bq{c=f
goto a
}
br=d+ -16
bs=d+ -32
T=0
if b==T{o=T
goto v
}
U=T
ax:eF=int32(*_u8(a,uint32(br+U)))
eG=int32(*_u8(a,uint32(bs+U)))
if eF!=eG{o=U
goto v
}
cW=U+1
if b!=cW{U=cW
goto ax
}
o=b
v:V= -1
if b==0{goto ay
}
k=b-1
az:eH=int32(*_u8(a,uint32(br+k)))
if eH!=0{goto aA
}
eI=int32(*_u8(a,uint32(bs+k)))
if eI!=255{goto aB
}
cX=1
if 2<=k+cX{k=k-cX
goto az
}
aE= -1
aF=T
p:if o<aE{B=V
goto e
}
if aF<=o{goto aC
}
cY=int32(*_u8(a,uint32(bs+o)))
cZ=int32(*_u8(a,uint32(br+o)))
aG=cY^cZ
bt=base.I32_rotl(aG-1,int32(31))
if 63<uint32(bt){B=V
goto e
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-9223372034707259253))>>(uint(base.I64_extend_i32_u(bt))%64)))&1==0{B=V
goto e
}
if cZ&aG&255!=0{B=V
goto e
}
c0=255
if aG&cY&c0!=aG&c0{B=V
goto e
}
eJ=int32(*_u8(a,uint32(bt)+uint32(_consts[210])))
B=eJ|o<<3
e:c1=B
aD:if 0<=c1{c=f
goto a
}
goto g
aj:c=f
goto a
ak:bG= -1
goto al
am:c=f
goto a
an:bH= -1
goto ao
ap:E=0
aE:Y=0
if e==Y{h=Y
goto q
}
if E<0{h=Y
goto q
}
do= *_i32(a,uint32(e))
if do<=E{h=Y
goto q
}
dp= *_i32(a,uint32(e)+4)
dq= *_i32(a,uint32(dp+E<<2))
h=dq
q:F=E+1
Z=0
if e==Z{i=Z
goto r
}
if F<0{i=Z
goto r
}
dr= *_i32(a,uint32(e))
if dr<=F{i=Z
goto r
}
ds= *_i32(a,uint32(e)+4)
dt= *_i32(a,uint32(ds+F<<2))
i=dt
r:x=d+ -16
aa=d+ -32
p=0
if h==p{q=p
goto c
}
du= *_i32(a,uint32(h))
switch du{case 0:goto aF
case 1:goto aG
default:q=p
}
c:if q==0{goto aH
}
y=d+ -48
r=0
if i==r{s=r
goto d
}
dO= *_i32(a,uint32(i))
switch dO{case 0:goto aI
case 1:goto aJ
default:s=r
}
d:if s==0{goto aK
}
aV=0
if b==aV{aZ=aV
goto w
}
aW=d+ -16
aX=d+ -48
cc=b
aL:cd=int32(*_u8(a,uint32(aW)))
ce=int32(*_u8(a,uint32(aX)))
if cd==ce{goto aM
}
aZ=cd-ce
w:if 0<=aZ{goto aN
}
a0=0
if b==a0{a4=a0
goto x
}
a1=d+ -16
a2=d+ -32
cg=b
aO:ch=int32(*_u8(a,uint32(a1)))
ci=int32(*_u8(a,uint32(a2)))
if ch==ci{goto aP
}
a4=ch-ci
x:if 0<a4{c=f
goto a
}
a5=0
if b==a5{a9=a5
goto y
}
a6=d+ -48
a7=l
ck=b
aQ:cl=int32(*_u8(a,uint32(a6)))
cm=int32(*_u8(a,uint32(a7)))
if cl==cm{goto aR
}
a9=cl-cm
y:if 0<a9{c=f
goto a
}
if b<=0{goto z
}
ba=b+1
aS:co=ba+l+14
cp=int32(*_u8(a,uint32(co)))
d8=cp-1
*_u8(a,uint32(co))=uint8(d8)
if cp!=0{goto z
}
cq=ba-1
if 2<=cq{ba=cq
goto aS
}
z:bb=0
if b==bb{bf=bb
goto A
}
bc=d+ -32
bd=d+ -48
cr=b
aT:cs=int32(*_u8(a,uint32(bc)))
ct=int32(*_u8(a,uint32(bd)))
if cs==ct{goto aU
}
bf=cs-ct
A:if 0<=bf{c=f
goto a
}
d9= *_i32(a,uint32(h))
if d9==1{goto aV
}
aW:if e==0{goto aX
}
ef= *_i32(a,uint32(e))
cB=ef
aY:if F<cB-1{E=F
goto aE
}
goto aq
h:bW=b-I
if bW!=0{goto aZ
}
a0:q=1
goto c
B:bU= *_i32(a,uint32(aR))
if aS==0{I=bU
goto h
}
bV=aa+bU-1
dL=int32(*_u8(a,uint32(bV)))
dM=dL|int32(base.Ui32(int32(255))>>(uint(8-aS)%32))
*_u8(a,uint32(bV))=uint8(dM)
dN= *_i32(a,uint32(aR))
I=dN
goto h
aG:dC= *_i32(a,uint32(h)+4)
H= *_i32(a,uint32(dC))
af= *_i32(a,uint32(H))
if uint32(b)<uint32(af){q=p
goto c
}
bO=0
if af==bO{ag=bO
goto C
}
if af!=0{goto a1
}
a2:bP= *_i32(a,uint32(H))
dE= *_i32(a,uint32(H)+12)
bQ=dE&7
if bQ==0{ag=bP
goto C
}
bR=x+bP-1
dF=int32(*_u8(a,uint32(bR)))
dG=dF&(int32(-1)<<(uint(bQ)%32))
*_u8(a,uint32(bR))=uint8(dG)
dH= *_i32(a,uint32(H))
ag=dH
C:bS=b-ag
if bS!=0{goto a3
}
a4:dI= *_i32(a,uint32(h)+4)
ah= *_i32(a,uint32(dI)+4)
ai= *_i32(a,uint32(ah))
if uint32(b)<uint32(ai){q=p
goto c
}
bT=0
if ai==bT{I=bT
goto h
}
if ai!=0{goto a5
}
a6:dK= *_i32(a,uint32(ah)+12)
aR=ah
aS=dK&7
goto B
aF:G= *_i32(a,uint32(h)+4)
ab= *_i32(a,uint32(G))
if uint32(b)<uint32(ab){q=p
goto c
}
bI=0
if ab==bI{ac=bI
goto D
}
if ab!=0{goto a7
}
a8:bJ= *_i32(a,uint32(G))
dw= *_i32(a,uint32(G)+12)
bK=dw&7
if bK==0{ac=bJ
goto D
}
bL=x+bJ-1
dx=int32(*_u8(a,uint32(bL)))
dy=dx&(int32(-1)<<(uint(bK)%32))
*_u8(a,uint32(bL))=uint8(dy)
dz= *_i32(a,uint32(G))
ac=dz
D:bM=b-ac
if bM!=0{goto a9
}
ba:ad= *_i32(a,uint32(h)+4)
ae= *_i32(a,uint32(ad))
if uint32(b)<uint32(ae){q=p
goto c
}
bN=0
if ae==bN{I=bN
goto h
}
if ae!=0{goto bb
}
bc:dB= *_i32(a,uint32(ad)+12)
aR=ad
aS=dB&7
goto B
a7:dv= *_i32(a,uint32(G)+8)
base.MemoryCopy(m,x,dv,ab)
goto a8
a9:base.MemoryFill(m,x+ac,int32(0),bM)
goto ba
bb:dA= *_i32(a,uint32(ad)+8)
base.MemoryCopy(m,aa,dA,ae)
goto bc
a1:dD= *_i32(a,uint32(H)+8)
base.MemoryCopy(m,x,dD,af)
goto a2
a3:base.MemoryFill(m,x+ag,int32(0),bS)
goto a4
a5:dJ= *_i32(a,uint32(ah)+8)
base.MemoryCopy(m,aa,dJ,ai)
goto a6
aZ:base.MemoryFill(m,aa+I,int32(255),bW)
goto a0
aH:c=f
goto a
i:cb=b-L
if cb!=0{goto bd
}
be:s=1
goto d
E:b9= *_i32(a,uint32(aT))
if aU==0{L=b9
goto i
}
ca=l+b9-1
d5=int32(*_u8(a,uint32(ca)))
d6=d5|int32(base.Ui32(int32(255))>>(uint(8-aU)%32))
*_u8(a,uint32(ca))=uint8(d6)
d7= *_i32(a,uint32(aT))
L=d7
goto i
aJ:dW= *_i32(a,uint32(i)+4)
K= *_i32(a,uint32(dW))
an= *_i32(a,uint32(K))
if uint32(b)<uint32(an){s=r
goto d
}
b3=0
if an==b3{ao=b3
goto F
}
if an!=0{goto bf
}
bg:b4= *_i32(a,uint32(K))
dY= *_i32(a,uint32(K)+12)
b5=dY&7
if b5==0{ao=b4
goto F
}
b6=y+b4-1
dZ=int32(*_u8(a,uint32(b6)))
d0=dZ&(int32(-1)<<(uint(b5)%32))
*_u8(a,uint32(b6))=uint8(d0)
d1= *_i32(a,uint32(K))
ao=d1
F:b7=b-ao
if b7!=0{goto bh
}
bi:d2= *_i32(a,uint32(i)+4)
ap= *_i32(a,uint32(d2)+4)
aq= *_i32(a,uint32(ap))
if uint32(b)<uint32(aq){s=r
goto d
}
b8=0
if aq==b8{L=b8
goto i
}
if aq!=0{goto bj
}
bk:d4= *_i32(a,uint32(ap)+12)
aT=ap
aU=d4&7
goto E
aI:J= *_i32(a,uint32(i)+4)
aj= *_i32(a,uint32(J))
if uint32(b)<uint32(aj){s=r
goto d
}
bX=0
if aj==bX{ak=bX
goto G
}
if aj!=0{goto bl
}
bm:bY= *_i32(a,uint32(J))
dQ= *_i32(a,uint32(J)+12)
bZ=dQ&7
if bZ==0{ak=bY
goto G
}
b0=y+bY-1
dR=int32(*_u8(a,uint32(b0)))
dS=dR&(int32(-1)<<(uint(bZ)%32))
*_u8(a,uint32(b0))=uint8(dS)
dT= *_i32(a,uint32(J))
ak=dT
G:b1=b-ak
if b1!=0{goto bn
}
bo:al= *_i32(a,uint32(i)+4)
am= *_i32(a,uint32(al))
if uint32(b)<uint32(am){s=r
goto d
}
b2=0
if am==b2{L=b2
goto i
}
if am!=0{goto bp
}
bq:dV= *_i32(a,uint32(al)+12)
aT=al
aU=dV&7
goto E
bl:dP= *_i32(a,uint32(J)+8)
base.MemoryCopy(m,y,dP,aj)
goto bm
bn:base.MemoryFill(m,y+ak,int32(0),b1)
goto bo
bp:dU= *_i32(a,uint32(al)+8)
base.MemoryCopy(m,l,dU,am)
goto bq
bf:dX= *_i32(a,uint32(K)+8)
base.MemoryCopy(m,y,dX,an)
goto bg
bh:base.MemoryFill(m,y+ao,int32(0),b7)
goto bi
bj:d3= *_i32(a,uint32(ap)+8)
base.MemoryCopy(m,l,d3,aq)
goto bk
bd:base.MemoryFill(m,l+L,int32(255),cb)
goto be
aK:c=f
goto a
aM:aY=1
cf=cc-aY
if cf!=0{aW=aW+aY
aX=aX+aY
cc=cf
goto aL
}
aZ=aV
goto w
aN:c=f
goto a
aP:a3=1
cj=cg-a3
if cj!=0{a1=a1+a3
a2=a2+a3
cg=cj
goto aO
}
a4=a0
goto x
aR:a8=1
cn=ck-a8
if cn!=0{a6=a6+a8
a7=a7+a8
ck=cn
goto aQ
}
a9=a5
goto y
aU:be=1
cu=cr-be
if cu!=0{bc=bc+be
bd=bd+be
cr=cu
goto aT
}
bf=bb
goto A
aV:bg=d+ -16
bh=d+ -32
N=0
if b==N{n=N
goto H
}
O=N
br:ea=int32(*_u8(a,uint32(bg+O)))
eb=int32(*_u8(a,uint32(bh+O)))
if ea!=eb{n=O
goto H
}
cv=O+1
if b!=cv{O=cv
goto br
}
n=b
H:P= -1
if b==0{goto bs
}
j=b-1
bt:ec=int32(*_u8(a,uint32(bg+j)))
if ec!=0{goto bu
}
ed=int32(*_u8(a,uint32(bh+j)))
if ed!=255{goto bv
}
cw=1
if 2<=j+cw{j=j-cw
goto bt
}
ar= -1
as=N
s:if n<ar{z=P
goto f
}
if as<=n{goto bw
}
cx=int32(*_u8(a,uint32(bh+n)))
cy=int32(*_u8(a,uint32(bg+n)))
at=cx^cy
bi=base.I32_rotl(at-1,int32(31))
if 63<uint32(bi){z=P
goto f
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-9223372034707259253))>>(uint(base.I64_extend_i32_u(bi))%64)))&1==0{z=P
goto f
}
if cy&at&255!=0{z=P
goto f
}
cz=255
if at&cx&cz!=at&cz{z=P
goto f
}
ee=int32(*_u8(a,uint32(bi)+uint32(_consts[210])))
z=ee|n<<3
f:cA=z
bx:if 0<=cA{c=f
goto a
}
goto aW
bs:ar= -1
as=N
goto s
bu:ar=j
as=j+1
goto s
bv:ar=j
as=j+1
goto s
bw:cA=n<<3
goto bx
aX:cB= -1
goto aY
ar:cC= -1
goto as
j:cR=b-S
if cR!=0{goto by
}
bz:u=1
goto b
I:cP= *_i32(a,uint32(bk))
if bl==0{S=cP
goto j
}
cQ=av+cP-1
eC=int32(*_u8(a,uint32(cQ)))
eD=eC|int32(base.Ui32(int32(255))>>(uint(8-bl)%32))
*_u8(a,uint32(cQ))=uint8(eD)
eE= *_i32(a,uint32(bk))
S=eE
goto j
au:et= *_i32(a,uint32(g)+4)
R= *_i32(a,uint32(et))
aA= *_i32(a,uint32(R))
if uint32(b)<uint32(aA){u=t
goto b
}
cJ=0
if aA==cJ{aB=cJ
goto J
}
if aA!=0{goto bA
}
bB:cK= *_i32(a,uint32(R))
ev= *_i32(a,uint32(R)+12)
cL=ev&7
if cL==0{aB=cK
goto J
}
cM=A+cK-1
ew=int32(*_u8(a,uint32(cM)))
ex=ew&(int32(-1)<<(uint(cL)%32))
*_u8(a,uint32(cM))=uint8(ex)
ey= *_i32(a,uint32(R))
aB=ey
J:cN=b-aB
if cN!=0{goto bC
}
bD:ez= *_i32(a,uint32(g)+4)
aC= *_i32(a,uint32(ez)+4)
aD= *_i32(a,uint32(aC))
if uint32(b)<uint32(aD){u=t
goto b
}
cO=0
if aD==cO{S=cO
goto j
}
if aD!=0{goto bE
}
bF:eB= *_i32(a,uint32(aC)+12)
bk=aC
bl=eB&7
goto I
at:Q= *_i32(a,uint32(g)+4)
aw= *_i32(a,uint32(Q))
if uint32(b)<uint32(aw){u=t
goto b
}
cD=0
if aw==cD{ax=cD
goto K
}
if aw!=0{goto bG
}
bH:cE= *_i32(a,uint32(Q))
en= *_i32(a,uint32(Q)+12)
cF=en&7
if cF==0{ax=cE
goto K
}
cG=A+cE-1
eo=int32(*_u8(a,uint32(cG)))
ep=eo&(int32(-1)<<(uint(cF)%32))
*_u8(a,uint32(cG))=uint8(ep)
eq= *_i32(a,uint32(Q))
ax=eq
K:cH=b-ax
if cH!=0{goto bI
}
bJ:ay= *_i32(a,uint32(g)+4)
az= *_i32(a,uint32(ay))
if uint32(b)<uint32(az){u=t
goto b
}
cI=0
if az==cI{S=cI
goto j
}
if az!=0{goto bK
}
bL:es= *_i32(a,uint32(ay)+12)
bk=ay
bl=es&7
goto I
bG:em= *_i32(a,uint32(Q)+8)
base.MemoryCopy(m,A,em,aw)
goto bH
bI:base.MemoryFill(m,A+ax,int32(0),cH)
goto bJ
bK:er= *_i32(a,uint32(ay)+8)
base.MemoryCopy(m,av,er,az)
goto bL
bA:eu= *_i32(a,uint32(R)+8)
base.MemoryCopy(m,A,eu,aA)
goto bB
bC:base.MemoryFill(m,A+aB,int32(0),cN)
goto bD
bE:eA= *_i32(a,uint32(aC)+8)
base.MemoryCopy(m,av,eA,aD)
goto bF
by:base.MemoryFill(m,av+S,int32(255),cR)
goto bz
aw:bp=1
cV=cS-bp
if cV!=0{bn=bn+bp
bo=bo+bp
cS=cV
goto av
}
bq=bm
goto u
ay:aE= -1
aF=T
goto p
aA:aE=k
aF=k+1
goto p
aB:aE=k
aF=k+1
goto p
aC:c1=o<<3
goto aD
ah:c4= -1
goto ai
Q:bu=aM
goto R
T:by=1
da=c7-by
if da!=0{bw=bw+by
bx=bx+by
c7=da
goto S
}
aO=bv
goto t
U:db=aO
goto V
}
func Fn23274(m*base.Module,l0 int32)int32{a:=m.M
var E,b,j,s,e,F,g,G,H,I,J,t,k,l,K,f int32
var L,h,N,O,P,Q,u,n,v,o,R,w,S,p,T,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,x,ae,y,af,ag,z,ah int32
var ai,aj,A,ak,i,al,am,an,B,ao,d,q,ap,aq,ar,as int32
var at,au,C,av,aw,ax,r,ay,D,az,aA,aB,c int32
_,_=X,Z
E=m.G0
b=E-32
m.G0=b
j=int32(*_i8(a,uint32(l0)+68))
if 0<=j{goto e
}
o= *_i32(a,uint32(l0)+64)
if o==0{goto f
}
w=int32(*_u8(a,uint32(l0)))
if 3<=uint32(w){goto g
}
y=o
h:af= *_i32(a,uint32(l0)+20)
ag=int32(*_u8(a,uint32(l0)+2))
z=Fn23297(m,af,y,l0+116,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if z!=0{goto i
}
aj=0
*_u8(a,uint32(l0)+68)=uint8(aj)
A= *_i32(a,uint32(l0)+116)
ak=int32(*_u8(a,uint32(A)+1))
*_u8(a,uint32(l0)+69)=uint8(ak)
i=A
j:al=int32(*_u8(a,uint32(i)))
if al!=0{goto k
}
l: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=78835
*_i32(a,uint32(b))=8713303
B=11
Fn22847(m,B,9158234,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=B
b:m.G0=b+32
return c
c:c=16
goto b
d:q=0
*_u16(a,uint32(l0)+50)=uint16(q)
*_u16(a,uint32(l0)+70)=uint16(q)
ap=int32(*_u8(a,uint32(l0)+1))
aq=ap&241
*_u8(a,uint32(l0)+1)=uint8(aq)
ar=int32(*_u16(a,uint32(d)+24))
if ar!=0{goto m
}
at=int32(*_u8(a,uint32(d)+8))
if at==0{goto n
}
aB=1
*_u8(a,uint32(l0))=uint8(aB)
goto c
e:s= *_i32(a,uint32(l0)+116)
if j==0{i=s
goto j
}
e= *_i32(a,uint32(s)+72)
F=int32(*_u8(a,uint32(e)+28))
if F&32!=0{goto o
}
Fn22906(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(l0)+68))
t=J
p:k=t-1
*_u8(a,uint32(l0)+68)=uint8(k)
if k&255!=0{goto q
}
r:v= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+116)=v
d=v
goto d
o:g= *_i32(a,uint32(e)+20)
G= *_i32(a,uint32(g)+144)
*_i32(a,uint32(g)+144)=e
*_i32(a,uint32(e)+16)=G
H= *_i32(a,uint32(g)+128)
*_i32(a,uint32(g)+128)=H-1
t=j
goto p
a:return 0
q:l=k
s:K= *_i32(a,uint32(l0+120+base.I32_extend8_s(l)<<2))
f= *_i32(a,uint32(K)+72)
L=int32(*_u8(a,uint32(f)+28))
if L&32!=0{goto t
}
Fn22906(m,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u8(a,uint32(l0)+68))
u=Q
u:n=u-1
*_u8(a,uint32(l0)+68)=uint8(n)
if n&255!=0{l=n
goto s
}
goto r
t:h= *_i32(a,uint32(f)+20)
N= *_i32(a,uint32(h)+144)
*_i32(a,uint32(h)+144)=f
*_i32(a,uint32(f)+16)=N
O= *_i32(a,uint32(h)+128)
*_i32(a,uint32(h)+128)=O-1
u=l
goto u
f:R=1
*_u8(a,uint32(l0))=uint8(R)
goto c
g:if w==4{goto v
}
p= *_i32(a,uint32(l0)+16)
if p!=0{goto w
}
x=o
x:ae=1
*_u8(a,uint32(l0))=uint8(ae)
*_i32(a,uint32(l0)+16)=0
y=x
goto h
v:S= *_i32(a,uint32(l0)+4)
c=S
goto b
w:T= *(*int32)(unsafe.Add(a,_consts[211]))
if T!=0{goto y
}
z:ab= *(*int32)(unsafe.Add(a,_consts[212]))
m.T0[ab].(func(*base.Module,int32))(m,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+64)
x=ad
goto x
y:U= *(*int32)(unsafe.Add(a,_consts[213]))
V=m.T0[U].(func(*base.Module,int32)int32)(m,p)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=28166848
Y= *(*int32)(unsafe.Add(a,_consts[214]))
*(*int32)(unsafe.Add(a,_consts[214]))=Y-V
Z=28166884
aa= *(*int32)(unsafe.Add(a,_consts[215]))
*(*int32)(unsafe.Add(a,_consts[215]))=aa-1
goto z
i:ai=1
*_u8(a,uint32(l0))=uint8(ai)
c=z
goto b
k:am=int32(*_u8(a,uint32(i)+1))
an= *_i32(a,uint32(l0)+112)
if am==base.B2i32(an==0){d=i
goto d
}
goto l
m:as=0
*_u8(a,uint32(l0))=uint8(as)
c=q
goto b
n:au= *_i32(a,uint32(d)+4)
if au!=1{goto A
}
aw= *_i32(a,uint32(d)+56)
ax=int32(*_u8(a,uint32(d)+9))
r= *_i32(a,uint32(aw+ax)+8)
ay=0
*_u8(a,uint32(l0))=uint8(ay)
D=8
az=Fn23290(m,l0,int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(D)%32))^base.I32_rotr(r,D))
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=az
goto b
A: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=78847
*_i32(a,uint32(b)+16)=8713303
C=11
Fn22847(m,C,9158234,b+16)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
c=C
goto b
}
func Fn23482(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,R,j,d,S,T,U,k,l,n,o,p,F,V,W,G int32
var X,e,q,r,s,t,u,v,w,h,i,Y,f,g,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,H,x,y,z,I,A,J,B,C int32
var D,K,ai,aj,L,N,O,E,ak,al,P,am,b int32
var Q int64
c=0
R=m.G0
j=R-16
m.G0=j
d= *_i32(a,uint32(l0))
Q= *_i64(a,uint32(d)+32)
if Q&268435457==1{b=c
goto a
}
S=int32(*_u8(a,uint32(d)+182))
if S&6!=0{b=c
goto a
}
T=int32(*(*uint8)(unsafe.Add(a,_consts[216])))
if T==0{b=c
goto a
}
U=int32(*_u8(a,uint32(d)+181))
if U!=0{goto j
}
X=int32(*_u8(a,uint32(l0)+18))
if X==0{goto k
}
l:if Q&268435456==0{b=c
goto a
}
ab= *_i32(a,uint32(d)+404)
if ab!=0{b=c
goto a
}
ac= *_i32(a,uint32(d)+200)
if ac!=0{b=c
goto a
}
ad= *_i32(a,uint32(d)+384)
if 0<ad{goto m
}
n:af=Fn23488(m,d,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto e
}
if af==0{b=c
goto a
}
g: *_i32(a,uint32(j))=l1
Fn22913(m,l0,8626586,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto e
}
o:b=1
a:m.G0=j+16
return b
c:Fn22913(m,l0,9844351,0)
a=m.M
am=m.ExcPending
if am!=0{goto e
}
goto o
h:H= *_i32(a,uint32(k)+4)
if H==0{goto c
}
x=l1
y=H
p:z=int32(*_u8(a,uint32(x)))
I=int32(*_u8(a,uint32(y)))
if z==I{goto q
}
ak=int32(*_u8(a,uint32(z)+uint32(_consts[217])))
al=int32(*_u8(a,uint32(I)+uint32(_consts[217])))
if ak!=al{goto c
}
r:P=1
x=x+P
y=y+P
goto p
j:k= *_i32(a,uint32(d)+184)
l= *_i32(a,uint32(k))
if l2==0{goto s
}
if l==0{goto c
}
n=l2
o=l
t:p=int32(*_u8(a,uint32(n)))
F=int32(*_u8(a,uint32(o)))
if p==F{goto u
}
V=int32(*_u8(a,uint32(p)+uint32(_consts[217])))
W=int32(*_u8(a,uint32(F)+uint32(_consts[217])))
if V!=W{goto c
}
v:G=1
n=n+G
o=o+G
goto t
s:if l==0{goto h
}
goto c
u:if p!=0{goto v
}
goto h
k:e=0
q=int32(*_u8(a,uint32(l1)))
if q==e{goto w
}
if q&223!=83{goto x
}
r=int32(*_u8(a,uint32(l1)+1))
if r==0{goto y
}
if r&223!=81{goto z
}
s=int32(*_u8(a,uint32(l1)+2))
if s==0{goto A
}
if s&223!=76{goto B
}
t=int32(*_u8(a,uint32(l1)+3))
if t==0{goto C
}
if t&223!=73{goto D
}
u=int32(*_u8(a,uint32(l1)+4))
if u==0{goto E
}
if u&223!=84{goto F
}
v=int32(*_u8(a,uint32(l1)+5))
if v==0{goto G
}
if v&223!=69{goto H
}
w=int32(*_u8(a,uint32(l1)+6))
if w==0{goto I
}
if w==95{goto g
}
h=w+24560192
i=9155380
d:Y=int32(*_u8(a,uint32(h)))
f=Y
g=i
b:Z=int32(*_u8(a,uint32(g)))
aa=int32(*_u8(a,uint32(Z)+uint32(_consts[217])))
if f==aa{goto g
}
goto l
w:f=e
g=9155374
goto b
x:h=q+24560192
i=9155374
goto d
y:f=e
g=9155375
goto b
z:h=r+24560192
i=9155375
goto d
A:f=e
g=9155376
goto b
B:h=s+24560192
i=9155376
goto d
C:f=e
g=9155377
goto b
D:h=t+24560192
i=9155377
goto d
E:f=e
g=9155378
goto b
F:h=u+24560192
i=9155378
goto d
G:f=e
g=9155379
goto b
H:h=v+24560192
i=9155379
goto d
I:f=e
g=9155380
goto b
m:ae= *_i32(a,uint32(d)+408)
if ae==0{b=c
goto a
}
goto n
e:return 0
q:if z!=0{goto r
}
A= *_i32(a,uint32(k)+8)
if l3==0{goto J
}
if A==0{goto K
}
B=l3
C=A
L:D=int32(*_u8(a,uint32(B)))
K=int32(*_u8(a,uint32(C)))
if D==K{goto M
}
ai=int32(*_u8(a,uint32(D)+uint32(_consts[217])))
aj=int32(*_u8(a,uint32(K)+uint32(_consts[217])))
L=ai-aj
if L!=0{O=L
goto i
}
N:N=1
B=B+N
C=C+N
goto L
f:if E!=0{goto c
}
b=c
goto a
i:E=O
goto f
J:if A!=0{goto O
}
J=0
P:O=J
goto i
O:J= -1
goto P
K:E=1
goto f
M:if D!=0{goto N
}
E=0
goto f
}
func Fn23622(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Q,g,c,R,u,S,T,U,V,W,X,Y,Z,aa,ab,v int32
var ac,ad,ae,h,af,ag,ah,ai,aj,k,ak,al,am,l,an,ao int32
var ap,aq,n,b,ar,as,w,x,y,o,p,q,at,au,z,A int32
var r,s,i,av,aw,d,ax,B,C,D,t,ay,az,E,F,G int32
var aA,H,aB,aC,j,aD,I,e,aE int32
var J,K,L,N,f,O,P int64
_=al
Q=l1
g=0
c= *_i32(a,uint32(l0))
R= *_i32(a,uint32(l0)+40)
if R!=0{e=g
goto b
}
u= *_i32(a,uint32(l0)+256)
if u!=0{goto h
}
if c==0{goto i
}
e:Y=Fn22872(m,c,44)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
n=Y
j:if n==0{e=g
goto b
}
b=n
f: *_i32(a,uint32(b)+40)=0
f=0
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
ar=Fn23623(m,c,l2,1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_u8(a,uint32(b))=uint8(Q)
*_i32(a,uint32(b)+12)=ar
w=1
x=l4-l3+w
y=l3-w
k:o=1
p=x-o
q=y+o
at=int32(*_u8(a,uint32(q)))
au=int32(*_u8(a,uint32(at)+uint32(_consts[218])))
if au&o!=0{x=p
y=q
goto k
}
z=1
A=p+z
r=l4-z
O=base.I64_extend_i32_s(p)+2
l:P=O-1
s=1
i=A-s
av=int32(*_u8(a,uint32(r)))
aw=int32(*_u8(a,uint32(av)+uint32(_consts[218])))
if aw&s!=0{A=i
r=r-s
O=P
goto l
}
d=Fn22872(m,c,P)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if d==0{goto g
}
if i!=0{goto m
}
n:B=0
*_u8(a,uint32(i+d))=uint8(B)
C=int32(*_u8(a,uint32(d)))
if C==B{goto g
}
D=C
t=d
o:ay=int32(*_u8(a,uint32(D&255)+uint32(_consts[218])))
if ay&1!=0{goto p
}
q:E=t+1
F=int32(*_u8(a,uint32(E)))
if F!=0{D=F
t=E
goto o
}
g: *_i32(a,uint32(b)+32)=d
G= *_i32(a,uint32(b)+12)
if G==0{goto c
}
aA=int32(*_u8(a,uint32(l0)+220))
if uint32(aA)<2{goto c
}
H= *_i32(a,uint32(l0)+280)
if H==0{goto c
}
aB= *_i32(a,uint32(l2)+8)
aC= *_i32(a,uint32(G)+8)
j=H
r:aD= *_i32(a,uint32(j))
if aB==aD{goto s
}
I= *_i32(a,uint32(j)+12)
if I!=0{j=I
goto r
}
c:e=b
b:Fn23321(m,c,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
return e
i:aa= *(*int32)(unsafe.Add(a,_consts[211]))
if aa!=0{goto t
}
ao= *(*int32)(unsafe.Add(a,_consts[219]))
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,44)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
n=ap
goto j
h:S= *_i32(a,uint32(u)+20)
T= *_i32(a,uint32(c)+16)
U= *_i32(a,uint32(T)+28)
if S==U{goto e
}
V= *_i32(a,uint32(l2)+52)
if V==0{goto e
}
Fn22913(m,l0,8556157,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn23321(m,c,l2)
a=m.M
X=m.ExcPending
if X==0{return 0
}
a:return 0
t:ab= *(*int32)(unsafe.Add(a,_consts[220]))
v=m.T0[ab].(func(*base.Module,int32)int32)(m,44)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[221]))
if uint32(ad)<=43{goto u
}
v:J= *(*int64)(unsafe.Add(a,_consts[222]))
if J<=0{goto d
}
K=base.I64_extend_i32_s(v)
L=int64(*(*uint32)(unsafe.Add(a,_consts[214])))
if J-K<=L{goto w
}
*(*int32)(unsafe.Add(a,_consts[223]))=0
d:ae= *(*int32)(unsafe.Add(a,_consts[219]))
h=m.T0[ae].(func(*base.Module,int32)int32)(m,v)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if h==0{e=g
goto b
}
ag= *(*int32)(unsafe.Add(a,_consts[213]))
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,h)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[214]))
k=ah+aj
*(*int32)(unsafe.Add(a,_consts[214]))=k
ak= *(*int32)(unsafe.Add(a,_consts[224]))
if uint32(ak)<uint32(k){goto x
}
y:al=28166884
am= *(*int32)(unsafe.Add(a,_consts[215]))
l=am+1
*(*int32)(unsafe.Add(a,_consts[215]))=l
an= *(*int32)(unsafe.Add(a,_consts[225]))
if uint32(l)<=uint32(an){b=h
goto f
}
*(*int32)(unsafe.Add(a,_consts[225]))=l
b=h
goto f
u: *(*int32)(unsafe.Add(a,_consts[221]))=44
goto v
w: *(*int32)(unsafe.Add(a,_consts[223]))=1
N= *(*int64)(unsafe.Add(a,_consts[226]))
if N==0{goto d
}
if L<N-K{goto d
}
e=g
goto b
x: *(*int32)(unsafe.Add(a,_consts[224]))=k
goto y
m:base.MemoryCopy(m,d,q,i)
goto n
p:az=32
*_u8(a,uint32(t))=uint8(az)
goto q
s: *_i32(a,uint32(j))=aC
goto c
}
func Fn24230(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var I,J,K,q,L,r,c,s,d,e,i,N,O,P,t,Q int32
var R,S,T,u,U,j,v,V,W,w,k,l,x,X,Y,n int32
var y,Z,aa,b,ab,z,A,ac,ad,ae,o,af,B,ag,ah,C int32
var ai,aj,ak,D,al,am,E,an,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,ay,az,aA,aB,aC,aD,F,aE,G,f,aF,H,aG,aH int32
var g,h,p,aI int32
var aJ int64
_,_,_,_,_=O,ao,av,ax,aG
I=m.G0
J=m.G4
if I-J<65536{goto j
}
K=m.G0
m.G0=K-32
q=l0+112
L=base.I32_rem_u_s(base.I32_wrap_i64(l1),int32(97))
r= *_i32(a,uint32(q+L<<2))
if r!=0{goto k
}
l:d=l0+72
e= *_i32(a,uint32(l0)+72)
if e!=0{goto m
}
n:R= *_i32(a,uint32(l0)+12)
S= *_i32(a,uint32(l0)+32)
T= *_i32(a,uint32(l0)+40)
u=Fn23039(m,R,S,T,9147760,l1,0,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if u==0{goto d
}
j=u
o: *_i32(a,uint32(l3))=0
if j==1{goto p
}
v=j
q:f=v
b:aF= *_i32(a,uint32(d))
H=0
*_i32(a,uint32(d))=H
aG=Fn23062(m,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
g=H
h=f
c: *_i32(a,uint32(l3))=g
p=h
e:aI=m.G0
m.G0=aI+32
return p
j:base.Wasm_trap_unreachable()
for{}
f:g=G
h=0
goto c
d:if l1<=0{goto r
}
w= *_i32(a,uint32(l0)+16)
k=0
l= *_i32(a,uint32(l0)+72)
if l==k{n=k
goto g
}
x=0
X= *_i32(a,uint32(l)+16)
if X==x{n=x
goto g
}
Y= *_i32(a,uint32(l))
n=Y
g:if w!=n{g=k
h=267
goto c
}
y=7
Z=Fn22857(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{f=y
goto b
}
b=Fn22859(m,base.I64_extend_i32_u(w+32))
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if b==0{f=y
goto b
}
*_i32(a,uint32(b))=l2
z=0
*_i32(a,uint32(b)+28)=z
*_i64(a,uint32(b)+16)=1
*_i64(a,uint32(b)+8)=l1
A=b+32
*_i32(a,uint32(b)+24)=A
ac= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=ac+1
ad= *_i32(a,uint32(l0)+72)
ae= *_i32(a,uint32(l0)+16)
o=Fn23064(m,ad,A,ae,z,15578)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if l1!=1{goto h
}
if o!=0{goto h
}
B= *_i32(a,uint32(b)+24)
ag=int32(*_u8(a,uint32(B)))
ah=int32(*_u8(a,uint32(B)+1))
C=ag<<8|ah
*_i32(a,uint32(l0)+28)=C
if uint32(C)<=39{goto i
}
s:E=267
t:an= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=0
ao=Fn23062(m,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=aq-1
ar= *(*int32)(unsafe.Add(a,_consts[211]))
if ar!=0{goto u
}
v:az= *(*int32)(unsafe.Add(a,_consts[212]))
m.T0[az].(func(*base.Module,int32))(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
g=0
h=E
goto c
w:if l2!=0{goto x
}
y:W= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=W+1
G=c
goto f
k:c=r
z:aJ= *_i64(a,uint32(c)+8)
if aJ==l1{goto w
}
s= *_i32(a,uint32(c)+28)
if s!=0{c=s
goto z
}
goto l
m: *_i32(a,uint32(d))=0
i=Fn23070(m,e,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(d))=e
if i==0{goto d
}
*_i32(a,uint32(d))=0
O=Fn23062(m,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
t=7
if i==t{p=t
goto e
}
Q= *_i32(a,uint32(d))
if Q!=0{j=i
goto o
}
goto n
a:return 0
p:v=267
goto q
x:V= *_i32(a,uint32(c))
if l2!=V{p=267
goto e
}
goto y
r:f=267
goto b
A:if l2!=0{goto B
}
C:aC= *_i32(a,uint32(b)+8)
aD=base.I32_rem_u_s(aC,int32(97))
F=q+aD<<2
aE= *_i32(a,uint32(F))
*_i32(a,uint32(b)+28)=aE
*_i32(a,uint32(F))=b
G=b
goto f
i:ai= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+23))
ak=base.I32_div_s(ai-4,aj)
D= *_i32(a,uint32(b)+24)
al=int32(*_u8(a,uint32(D)+2))
am=int32(*_u8(a,uint32(D)+3))
if al<<8|am<=ak{goto A
}
goto s
h:if o!=0{E=o
goto t
}
goto i
u:as= *(*int32)(unsafe.Add(a,_consts[213]))
at=m.T0[as].(func(*base.Module,int32)int32)(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=28166848
aw= *(*int32)(unsafe.Add(a,_consts[214]))
*(*int32)(unsafe.Add(a,_consts[214]))=aw-at
ax=28166884
ay= *(*int32)(unsafe.Add(a,_consts[215]))
*(*int32)(unsafe.Add(a,_consts[215]))=ay-1
goto v
B:aB= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=aB+1
goto C
}
func Fn24467(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,d,i,e,c,J,o,K,L,N,O,P,p,Q,q,R int32
var S,T,U,V,g,W,X,Y,r,j,Z,aa,s,k,ab,ac int32
var t,u,v,ad,ae,w,af,x,ag,ah,ai,aj,h,ak,y,al int32
var am,an,ao,f,ap,z,aq,A,ar,as,at,au,av,B,aw,ax int32
var C,ay,az,aA,D,l,aB,aC,E,n,aD,aE,F,G,H,aF int32
var aG,aH,b int32
I=m.G0
d=I-320
m.G0=d
i= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l2)+8)
c= *_i32(a,uint32(e)+4)
if c==0{goto b
}
J=int32(*_u8(a,uint32(c)+1075))
if J&64==0{goto b
}
o= *_i32(a,uint32(c)+2064)
if o!=0{goto g
}
h:L= *_i32(a,uint32(l2))
N= *_i32(a,uint32(L)+8)
if N<=0{goto b
}
O=Fn24604(m,l1,d- -64)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
p=0
*_u8(a,uint32(O+(d- -64)))=uint8(p)
Q=int32(*_u8(a,uint32(c)+1075))
if Q&64==p{goto b
}
q= *_i32(a,uint32(c)+2064)
if q!=0{goto i
}
j:S= *_i32(a,uint32(l2))
T= *_i32(a,uint32(S)+8)
if T<=0{goto b
}
U= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(d)+48)=U
*_i32(a,uint32(d)+52)=d- -64
Fn24491(m,c,l2,8633552,d+48)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
b:if i==0{goto k
}
aj= *_i32(a,uint32(e)+148)
if aj!=i{goto l
}
f=0
ap=int32(*_u8(a,uint32(l1)+8))
switch ap-1{case 0:goto m
default:b=f
case 2:goto n
case 7:goto o
}
a:m.G0=d+320
return b
g:K= *_i32(a,uint32(o)+4)
if K<=0{goto b
}
goto h
c:return 0
i:R= *_i32(a,uint32(q)+4)
if R<=0{goto b
}
goto j
k:g=0
W=int32(*_u8(a,uint32(l1)+8))
switch W-4{case 0:goto p
default:b=g
goto a
case 3:}
ad=int32(*_u8(a,uint32(e)+172))
ae=ad|2
*_u8(a,uint32(e)+172)=uint8(ae)
w= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(e)+168)=w
if c==0{b=g
goto a
}
af=int32(*_u8(a,uint32(c)+1075))
if af&64==0{b=g
goto a
}
x= *_i32(a,uint32(c)+2064)
if x!=0{goto q
}
r:ah= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d)+4)=w
*_i32(a,uint32(d))=ah
Fn24489(m,c,9093029,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
b=g
goto a
p:X=int32(*_u8(a,uint32(c)+199))
if X&2==0{b=g
goto a
}
Y=int32(*_u8(a,uint32(e)+160))
if Y&6!=0{b=g
goto a
}
r= *_i32(a,uint32(l2)+8)
j= *_i32(a,uint32(r+112))
if j==0{goto s
}
Z= *_i32(a,uint32(j)+8)
aa= *_i32(a,uint32(j)+12)
s=base.B2i32(uint32(aa)<=uint32(Z))
t:if s!=0{goto u
}
v:u= *_i32(a,uint32(c)+20)
if u==0{goto e
}
v= *_i32(a,uint32(c)+4)
if v== -1{goto e
}
Fn25155(m,u+48,v)
a=m.M
e:b=g
goto a
s:s=1
goto t
u:k= *_i32(a,uint32(r+80))
if k==0{goto w
}
ab= *_i32(a,uint32(k)+8)
ac= *_i32(a,uint32(k)+12)
t=base.B2i32(uint32(ac)<=uint32(ab))
x:if t!=0{b=g
goto a
}
goto v
w:t=1
goto x
q:ag= *_i32(a,uint32(x)+4)
if ag<=0{b=g
goto a
}
goto r
l:h= -902
if c==0{b=h
goto a
}
ak=int32(*_u8(a,uint32(c)+1075))
if ak&64==0{b=h
goto a
}
y= *_i32(a,uint32(c)+2064)
if y!=0{goto y
}
z:am= *_i32(a,uint32(l2))
an= *_i32(a,uint32(am)+8)
if an<=0{b=h
goto a
}
*_i32(a,uint32(d)+32)=i
Fn24491(m,c,l2,8798770,d+32)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
b=h
goto a
y:al= *_i32(a,uint32(y)+4)
if al<=0{b=h
goto a
}
goto z
n:aF= *_i32(a,uint32(l1)+12)
if aF==0{b=f
goto a
}
aG=int32(*_u8(a,uint32(e)+160))
aH=aG|4
*_u8(a,uint32(e)+160)=uint8(aH)
b=f
goto a
o:az=int32(*_u8(a,uint32(c)+199))
if az&2==0{b=f
goto a
}
aA=int32(*_u8(a,uint32(e)+160))
if aA&6!=0{b=f
goto a
}
D= *_i32(a,uint32(l2)+8)
l= *_i32(a,uint32(D+112))
if l==0{goto A
}
aB= *_i32(a,uint32(l)+8)
aC= *_i32(a,uint32(l)+12)
E=base.B2i32(uint32(aC)<=uint32(aB))
B:if E!=0{goto C
}
D:G= *_i32(a,uint32(c)+20)
if G==0{goto f
}
H= *_i32(a,uint32(c)+4)
if H== -1{goto f
}
Fn25155(m,G+48,H)
a=m.M
f:b=f
goto a
m:z= *_i32(a,uint32(e)+76)
if z==0{goto E
}
if c==0{goto d
}
aq=int32(*_u8(a,uint32(c)+1075))
if aq&64==0{goto d
}
A= *_i32(a,uint32(c)+2064)
if A!=0{goto F
}
G:as= *_i32(a,uint32(l2))
at= *_i32(a,uint32(as)+8)
if at<=0{goto d
}
au= *_i32(a,uint32(z))
*_i32(a,uint32(d)+20)=au
*_i32(a,uint32(d)+16)=i
Fn24491(m,c,l2,9104709,d+16)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
d:B=int32(*_u8(a,uint32(e)+160))
if B&1!=0{b=f
goto a
}
aw= *_i32(a,uint32(e)+76)
ax= *_i32(a,uint32(aw))
C=100
if uint32(ax-C)<uint32(C){b=f
goto a
}
ay=B|1
*_u8(a,uint32(e)+160)=uint8(ay)
b=f
goto a
E:b= -902
goto a
F:ar= *_i32(a,uint32(A)+4)
if ar<=0{goto d
}
goto G
A:E=1
goto B
C:n= *_i32(a,uint32(D+80))
if n==0{goto H
}
aD= *_i32(a,uint32(n)+8)
aE= *_i32(a,uint32(n)+12)
F=base.B2i32(uint32(aE)<=uint32(aD))
I:if F!=0{b=f
goto a
}
goto D
H:F=1
goto I
}
func Fn24485(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var N,O,P,b,Q,R,x,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,d,ad,ae,y,o,p,q,z,e,g,r,af,A,B int32
var C,D,ag,ah,ai,aj,E,ak,al,am,i,an,c,ao,ap,aq int32
var ar,as,at,au,av,j,aw,ax,ay,az,aA,aB,aC,aD,aE,s int32
var F,G,f,h,t,aF,H,I,J,K,aG,aH,aI,aJ,L,u int32
var k,aK,aL,aM int32
var l,v,n,w int64
_,_,_,_,_=ai,ax,aA,aD,aI
N=m.G0
O=m.G4
if N-O<65536{goto k
}
P=m.G0
b=P-2112
m.G0=b
Q=int32(*_u8(a,uint32(l0)+1075))
if Q&64==0{goto f
}
R= *_i32(a,uint32(l0)+360)
if R!=0{goto l
}
if 2<uint32(l1){goto f
}
E= *_i32(a,uint32(l0)+2064)
if E!=0{goto m
}
am= *(*int32)(unsafe.Add(a,_consts[227]))
if am<=0{goto g
}
n:i=b- -64
an=m.G0
c=an-48
m.G0=c
n= *_i64(a,uint32(l0)+1568)
w= *_i64(a,uint32(l0)+80)
if 0<=w{goto o
}
if 0<=n{goto p
}
au=Fn24725(m,i,2048,9607218,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
j=au
h:m.G0=c+48
aw= *_i32(a,uint32(l0)+280)
ax=Fn37951(m,b- -64,j,1,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
g:az= *_i32(a,uint32(l0)+280)
aA=Fn37951(m,l1*3+24594928,2,1,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l0)+280)
aD=Fn37951(m,l2,l3,1,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
f:m.G0=b+2112
return
k:base.Wasm_trap_unreachable()
for{}
j:L=b+56
u=int32(*_u16(a,uint32(L)+4))
if u==0{goto c
}
k= *_i32(a,uint32(L))
if k==0{goto c
}
aK= *_i32(a,uint32(k))
if aK!=764702{goto c
}
aL=int32(*_u16(a,uint32(k)+84))
if uint32(aL)<uint32(u){goto c
}
aM=u-1
*_u16(a,uint32(k)+84)=uint16(aM)
c:goto f
b:s=b+56
F=0
G=16390
*_u16(a,uint32(s)+4)=uint16(F)
if l0==0{goto d
}
f= *_i32(a,uint32(l0)+20)
if f==0{goto d
}
h=int32(*_u16(a,uint32(f)+84))
if h==0{goto q
}
t=h<<1
r:aF=int32(*_u16(a,uint32(t+(f+84))))
if G==aF{goto d
}
H=t-2
if H!=0{t=H
goto r
}
if 14<uint32(h){goto d
}
I=h
s:J=1
*_u16(a,uint32(f+I<<(uint(J)%32))+86)=uint16(G)
*_i32(a,uint32(s))=f
K=h+J
*_u16(a,uint32(f)+84)=uint16(K)
*_u16(a,uint32(s)+4)=uint16(K)
d:aG= *_i32(a,uint32(l0)+284)
aH= *_i32(a,uint32(l0)+360)
aI=m.T0[aH].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,aG)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto j
l:x= *_i32(a,uint32(l0)+2064)
if x!=0{goto t
}
if 2047<uint32(l3){goto b
}
U= *(*int32)(unsafe.Add(a,_consts[227]))
if U<=0{goto b
}
u:l= *_i64(a,uint32(l0)+1568)
v= *_i64(a,uint32(l0)+80)
if 0<=v{goto v
}
if 0<=l{goto w
}
ab=Fn24725(m,b- -64,2048,9607218,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=ab
i: *_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l3
ad=Fn24725(m,b- -64+d,2048-d,8605243,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
y=ad+d
if 2047<=uint32(y){goto x
}
o=y
y:p=0
*_u8(a,uint32(b- -64+o))=uint8(p)
q=b+56
z=16390
*_u16(a,uint32(q)+4)=uint16(p)
if l0==0{goto e
}
e= *_i32(a,uint32(l0)+20)
if e==0{goto e
}
g=int32(*_u16(a,uint32(e)+84))
if g==0{goto z
}
r=g<<1
A:af=int32(*_u16(a,uint32(r+(e+84))))
if z==af{goto e
}
A=r-2
if A!=0{r=A
goto A
}
if 14<uint32(g){goto e
}
B=g
B:C=1
*_u16(a,uint32(e+B<<(uint(C)%32))+86)=uint16(z)
*_i32(a,uint32(q))=e
D=g+C
*_u16(a,uint32(e)+84)=uint16(D)
*_u16(a,uint32(q)+4)=uint16(D)
e:ag= *_i32(a,uint32(l0)+284)
ah= *_i32(a,uint32(l0)+360)
ai=m.T0[ah].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,b- -64,o,ag)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto j
t:if 2047<uint32(l3){goto b
}
S= *_i32(a,uint32(x)+4)
if S<=0{goto b
}
T= *(*int32)(unsafe.Add(a,_consts[227]))
if 0<T{goto u
}
goto b
v:if 0<=l{goto C
}
*_i64(a,uint32(b)+32)=v
X=Fn24725(m,b- -64,2048,9607225,b+32)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=X
goto i
C: *_i64(a,uint32(b)+24)=l
*_i64(a,uint32(b)+16)=v
V=Fn24725(m,b- -64,2048,9607376,b+16)
a=m.M
W=m.ExcPending
if W==0{d=V
goto i
}
a:return
w: *_i64(a,uint32(b)+48)=l
Z=Fn24725(m,b- -64,2048,9607366,b+48)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d=Z
goto i
x: *_i32(a,uint32(b)+2107)=170798638
o=2047
goto y
z:B=p
goto B
m:ak= *_i32(a,uint32(E)+4)
if ak<=0{goto g
}
al= *(*int32)(unsafe.Add(a,_consts[227]))
if 0<al{goto n
}
goto g
o:if 0<=n{goto D
}
*_i64(a,uint32(c)+16)=w
aq=Fn24725(m,i,2048,9607225,c+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
j=aq
goto h
D: *_i64(a,uint32(c)+8)=n
*_i64(a,uint32(c))=w
ao=Fn24725(m,i,2048,9607376,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
j=ao
goto h
p: *_i64(a,uint32(c)+32)=n
as=Fn24725(m,i,2048,9607366,c+32)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
j=as
goto h
q:I=F
goto s
}
func Fn24788(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aM,bx,e,by,bz,bA,j,bB,bC,bD,z,bE,aN,bF,A,aO int32
var aP,bG,i,aQ,aR,bH,aS,b,B,aT,h,aU,bI,f,aV,bJ int32
var aW,aX,g,C,aY,D,E,F,G,aZ,bK,bL,bM,a0,H,I int32
var l,a1,J,K,L,bN,bO,bP,n,N,a2,O,P,Q,R,a3 int32
var bQ,bR,bS,a4,S,T,o,a5,U,V,W,bT,bU,bV,p,X int32
var a6,Y,Z,aa,ab,a7,bW,bX,bY,a8,ac,ad,q,a9,ae,af int32
var ag,bZ,b0,b1,r,ah,ba,ai,aj,ak,al,bb,b2,b3,b4,bc int32
var am,an,s,bd,ao,ap,aq,b5,b6,b7,t,ar,be,as,at,au int32
var av,bf,b8,b9,ca,bg,aw,ax,u,bh,ay,az,aA,cb,cc,cd int32
var v,aB,bi,aC,aD,aE,aF,bj,ce,cf,cg,bk,aG,aH,w,bl int32
var aI,aJ,aK,ch,ci,cj,x,bm,bn,k,y,bo,aL,bp,ck,bq int32
var br,bs,bt,bu,bv,bw,c,d int32
aM=0
bx=m.G0
e=bx-16
m.G0=e
by=int32(*_u8(a,uint32(l0)+32))
if by==1{goto t
}
j=l0+12
bB= *_i32(a,uint32(j)+4)
if bB!=0{goto u
}
v: *_i32(a,uint32(j)+4)=0
z= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(e)+8)=z
bE=int32(*_u8(a,uint32(z)))
if bE==0{b=z
goto c
}
w:aN=e+8
bF= *_i32(a,uint32(aN))
A=bF
x:aO=int32(*_u8(a,uint32(A)))
if base.B2i32(aO!=32)&base.B2i32(aO!=9)==0{goto y
}
bG= *_i32(a,uint32(e)+8)
i=bG
z:aQ=int32(*_u8(a,uint32(i)))
if aQ!=13{goto A
}
aS=i+1
*_i32(a,uint32(e)+8)=aS
i=aS
goto z
a: *_i32(a,uint32(l0)+8)=c
m.G0=e+16
return d
t:bz=0
*_u8(a,uint32(l0)+32)=uint8(bz)
bA= *_i32(a,uint32(l0)+8)
c=bA
d=aM
goto a
u:bC= *_i32(a,uint32(j))
bD=0
*_u8(a,uint32(bC))=uint8(bD)
goto v
c: *_i32(a,uint32(l0)+8)=b
B=int32(*_u8(a,uint32(b)))
if B!=0{goto B
}
bw=0
*_i32(a,uint32(l0)+28)=bw
c=b
d=bw
goto a
C:b=i+1
goto c
y:aP=A+1
*_i32(a,uint32(aN))=aP
A=aP
goto x
A:if aQ!=10{b=i
goto c
}
aR=i+1
*_i32(a,uint32(e)+8)=aR
bH=int32(*_u8(a,uint32(aR)))
if bH!=0{goto w
}
goto C
B:if B!=34{goto D
}
bm=int32(*_u8(a,uint32(b)+1))
if bm!=0{goto E
}
bt=b+1
F: *_i32(a,uint32(l0)+28)=1
c=bt
d=2
goto a
D:aT=B
h=aM
G:switch aT&255{case 0,9,10,13,32:goto H
default:}
aU=1
bI=int32(*_u8(a,uint32(b+h+aU)))
aT=bI
h=h+aU
goto G
H:f=b+h
if l1!=0{goto I
}
if h!=0{goto J
}
g=2
K:switch h-5{case 0:goto L
case 1:goto M
case 2:goto N
case 3:goto O
default:}
b: *_i32(a,uint32(l0)+28)=8
c=f
d=g
goto a
I: *_i32(a,uint32(l0)+28)=1
aV=Fn25394(m,j,b,h)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto l
}
if aV==27{goto P
}
aW=2
Q:if aV!=0{goto R
}
aX=0
S:c=f
d=aX
goto a
l:return 0
P:aW=4
goto Q
R:aX=aW
goto S
J:g=0
goto K
M:aB=8867879
bi=6
if b==0{goto T
}
aC=int32(*_u8(a,uint32(b)))
if aC==0{goto U
}
aD=b+1
aE=aB
aF=bi
bj=aC
V:ce=int32(*_u8(a,uint32(bj)+uint32(_consts[228])))
cf=int32(*_u8(a,uint32(aE)))
cg=int32(*_u8(a,uint32(cf)+uint32(_consts[228])))
if ce!=cg{goto W
}
bk=1
aG=aE+bk
aH=aF-bk
w=int32(*_u8(a,uint32(aD)))
if w==0{aI=aG
aJ=w
aK=aH
goto m
}
bl=1
if aF!=bl{aD=aD+bl
aE=aG
aF=aH
bj=w
goto V
}
aI=aG
aJ=w
aK=aH
m:if aK==0{goto X
}
ch=int32(*_u8(a,uint32(aJ)+uint32(_consts[228])))
ci=int32(*_u8(a,uint32(aI)))
cj=int32(*_u8(a,uint32(ci)+uint32(_consts[228])))
x=base.B2i32(ch==cj)
d:if x==0{goto b
}
*_i32(a,uint32(l0)+28)=7
c=f
d=g
goto a
O:ar=8998892
be=8
if b==0{goto Y
}
as=int32(*_u8(a,uint32(b)))
if as==0{goto Z
}
at=b+1
au=ar
av=be
bf=as
aa:b8=int32(*_u8(a,uint32(bf)+uint32(_consts[228])))
b9=int32(*_u8(a,uint32(au)))
ca=int32(*_u8(a,uint32(b9)+uint32(_consts[228])))
if b8!=ca{goto ab
}
bg=1
aw=au+bg
ax=av-bg
u=int32(*_u8(a,uint32(at)))
if u==0{ay=aw
az=u
aA=ax
goto n
}
bh=1
if av!=bh{at=at+bh
au=aw
av=ax
bf=u
goto aa
}
ay=aw
az=u
aA=ax
n:if aA==0{goto ac
}
cb=int32(*_u8(a,uint32(az)+uint32(_consts[228])))
cc=int32(*_u8(a,uint32(ay)))
cd=int32(*_u8(a,uint32(cc)+uint32(_consts[228])))
v=base.B2i32(cb==cd)
e:if v==0{goto b
}
*_i32(a,uint32(l0)+28)=6
c=f
d=g
goto a
L:ah=8747453
ba=5
if b==0{goto ad
}
ai=int32(*_u8(a,uint32(b)))
if ai==0{goto ae
}
aj=b+1
ak=ah
al=ba
bb=ai
af:b2=int32(*_u8(a,uint32(bb)+uint32(_consts[228])))
b3=int32(*_u8(a,uint32(ak)))
b4=int32(*_u8(a,uint32(b3)+uint32(_consts[228])))
if b2!=b4{goto ag
}
bc=1
am=ak+bc
an=al-bc
s=int32(*_u8(a,uint32(aj)))
if s==0{ao=am
ap=s
aq=an
goto o
}
bd=1
if al!=bd{aj=aj+bd
ak=am
al=an
bb=s
goto af
}
ao=am
ap=s
aq=an
o:if aq==0{goto ah
}
b5=int32(*_u8(a,uint32(ap)+uint32(_consts[228])))
b6=int32(*_u8(a,uint32(ao)))
b7=int32(*_u8(a,uint32(b6)+uint32(_consts[228])))
t=base.B2i32(b5==b7)
f:if t==0{goto b
}
*_i32(a,uint32(l0)+28)=5
c=f
d=g
goto a
N:C=8928543
aY=7
if b==0{goto ai
}
D=int32(*_u8(a,uint32(b)))
if D==0{goto aj
}
E=b+1
F=C
G=aY
aZ=D
ak:bK=int32(*_u8(a,uint32(aZ)+uint32(_consts[228])))
bL=int32(*_u8(a,uint32(F)))
bM=int32(*_u8(a,uint32(bL)+uint32(_consts[228])))
if bK!=bM{goto al
}
a0=1
H=F+a0
I=G-a0
l=int32(*_u8(a,uint32(E)))
if l==0{J=H
K=l
L=I
goto p
}
a1=1
if G!=a1{E=E+a1
F=H
G=I
aZ=l
goto ak
}
J=H
K=l
L=I
p:if L==0{goto am
}
bN=int32(*_u8(a,uint32(K)+uint32(_consts[228])))
bO=int32(*_u8(a,uint32(J)))
bP=int32(*_u8(a,uint32(bO)+uint32(_consts[228])))
n=base.B2i32(bN==bP)
g:if n!=0{goto an
}
N=8497425
a2=7
if b==0{goto ao
}
O=int32(*_u8(a,uint32(b)))
if O==0{goto ap
}
P=b+1
Q=N
R=a2
a3=O
aq:bQ=int32(*_u8(a,uint32(a3)+uint32(_consts[228])))
bR=int32(*_u8(a,uint32(Q)))
bS=int32(*_u8(a,uint32(bR)+uint32(_consts[228])))
if bQ!=bS{goto ar
}
a4=1
S=Q+a4
T=R-a4
o=int32(*_u8(a,uint32(P)))
if o==0{U=S
V=o
W=T
goto q
}
a5=1
if R!=a5{P=P+a5
Q=S
R=T
a3=o
goto aq
}
U=S
V=o
W=T
q:if W==0{goto as
}
bT=int32(*_u8(a,uint32(V)+uint32(_consts[228])))
bU=int32(*_u8(a,uint32(U)))
bV=int32(*_u8(a,uint32(bU)+uint32(_consts[228])))
p=base.B2i32(bT==bV)
h:if p!=0{goto at
}
X=8477538
a6=7
if b==0{goto au
}
Y=int32(*_u8(a,uint32(b)))
if Y==0{goto av
}
Z=b+1
aa=X
ab=a6
a7=Y
aw:bW=int32(*_u8(a,uint32(a7)+uint32(_consts[228])))
bX=int32(*_u8(a,uint32(aa)))
bY=int32(*_u8(a,uint32(bX)+uint32(_consts[228])))
if bW!=bY{goto ax
}
a8=1
ac=aa+a8
ad=ab-a8
q=int32(*_u8(a,uint32(Z)))
if q==0{ae=ac
af=q
ag=ad
goto r
}
a9=1
if ab!=a9{Z=Z+a9
aa=ac
ab=ad
a7=q
goto aw
}
ae=ac
af=q
ag=ad
r:if ag==0{goto ay
}
bZ=int32(*_u8(a,uint32(af)+uint32(_consts[228])))
b0=int32(*_u8(a,uint32(ae)))
b1=int32(*_u8(a,uint32(b0)+uint32(_consts[228])))
r=base.B2i32(bZ==b1)
i:if r==0{goto b
}
*_i32(a,uint32(l0)+28)=4
c=f
d=g
goto a
ai:n=base.B2i32(b|C==0)&1
goto g
aj:J=C
K=D
L=aY
goto p
al:n=0
goto g
am:n=1
goto g
an: *_i32(a,uint32(l0)+28)=2
c=f
d=g
goto a
ao:p=base.B2i32(b|N==0)&1
goto h
ap:U=N
V=O
W=a2
goto q
ar:p=0
goto h
as:p=1
goto h
at: *_i32(a,uint32(l0)+28)=3
c=f
d=g
goto a
au:r=base.B2i32(b|X==0)&1
goto i
av:ae=X
af=Y
ag=a6
goto r
ax:r=0
goto i
ay:r=1
goto i
ad:t=base.B2i32(b|ah==0)&1
goto f
ae:ao=ah
ap=ai
aq=ba
goto o
ag:t=0
goto f
ah:t=1
goto f
Y:v=base.B2i32(b|ar==0)&1
goto e
Z:ay=ar
az=as
aA=be
goto n
ab:v=0
goto e
ac:v=1
goto e
T:x=base.B2i32(b|aB==0)&1
goto d
U:aI=aB
aJ=aC
aK=bi
goto m
W:x=0
goto d
X:x=1
goto d
az:if bp==27{goto aA
}
bu=2
aB:bv=1
*_i32(a,uint32(l0)+28)=bv
c=k-bv
d=bu
goto a
E:bn=0
k=b+2
y=bm
aC: *_u8(a,uint32(e)+15)=uint8(y)
if bn&1!=0{goto aD
}
bo=y&255
if bo==92{bq=1
goto s
}
if bo!=34{goto j
}
*_i32(a,uint32(l0)+28)=1
c=k
d=0
goto a
aE:bt=bs-1
goto F
s:br=int32(*_u8(a,uint32(k)))
bs=k+1
if br!=0{bn=bq
k=bs
y=br
goto aC
}
goto aE
j:bp=Fn25394(m,j,e+15,1)
a=m.M
ck=m.ExcPending
if ck!=0{goto l
}
if bp!=0{goto az
}
bq=0
goto s
k: *_u8(a,uint32(e)+15)=uint8(aL)
goto j
aF:aL=13
goto k
aD:switch y&255-110{case 0:aL=10
goto k
default:goto j
case 4:goto aF
case 6:}
aL=9
goto k
aA:bu=4
goto aB
}
func Fn25363(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,g,l,n,I,o,e,p,J,K,L,N,j,O,P,q int32
var r,Q,R,S,T,s,U,V,h,W,t,X,u,Y,v,w int32
var Z,aa,x,c,ab,ac,ad,ae,y,af,ag,ah,z,ai,aj,ak int32
var al,A,am,an,i,ao,B,ap,C,aq,D,E,ar,as,F,d int32
var at,au,av,aw,G,ax,ay,az,k,aA,b int32
var f,aB int64
H=m.G0
g=H-16
m.G0=g
l= *_i32(a,uint32(l0)+16)
n=Fn25192(m,l,8746260)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
o=0
*_u8(a,uint32(l1))=uint8(o)
e=2
if n==o{b=e
goto b
}
p=0
*_i32(a,uint32(n)+40)=p
*_i64(a,uint32(l0)+120)= -1
f=0
*_i64(a,uint32(l0)+1128)=f
*_i64(a,uint32(l0)+1240)=f
*_i64(a,uint32(l0)+1136)=f
*_i64(a,uint32(l0)+1232)=f
*_i32(a,uint32(l0)+1560)=p
*_i64(a,uint32(l0)+1584)=f
*_i64(a,uint32(l0)+1336)=f
*_i64(a,uint32(l0)+1592)=f
J=int32(*_u8(a,uint32(l0)+1564))
K=J&249
*_u8(a,uint32(l0)+1564)=uint8(K)
L= *_i32(a,uint32(l)+36)
aB= *_i64(a,uint32(L)+8)
N= *_i32(a,uint32(l0)+16)
j=Fn25192(m,N,8746260)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l0)+1072)
q=P&1073741824
if aB&16!=0{goto j
}
if q==0{goto c
}
z= *_i32(a,uint32(l0)+2064)
if z!=0{goto k
}
ak= *(*int32)(unsafe.Add(a,_consts[229]))
if ak<=0{goto c
}
l:Fn24501(m,l0,8534162,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c:A=0
*_u8(a,uint32(l1))=uint8(A)
if j==A{b=e
goto b
}
Fn25384(m,l0,j,20)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+16)
i=Fn25192(m,an,8746260)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
B=Fn24524(m,l0,8398643)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if i==0{d=e
goto f
}
if B==0{d=e
goto f
}
m:C=Fn25364(m,l0,i,B,g+15)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
D= *_i32(a,uint32(i)+16)
*_u8(a,uint32(l1))=uint8(base.B2i32(D==0))
E=int32(*_u8(a,uint32(g)+15))
if C!=0{goto g
}
if D==0{goto g
}
if E&1==0{goto m
}
g:if E&1!=0{goto n
}
F=0
o: *_i32(a,uint32(i)+44)=F
d=C
f:at= *_i32(a,uint32(l0)+16)
au= *_i32(a,uint32(at+0)+192)
if au==0{}
av=int32(*_u8(a,uint32(l1)))
if av!=1{b=d
goto b
}
aw=int32(*_u8(a,uint32(l0)+1075))
if aw&64==0{b=d
goto b
}
G= *_i32(a,uint32(l0)+2064)
if G!=0{goto p
}
az= *(*int32)(unsafe.Add(a,_consts[229]))
if az<=0{b=d
goto b
}
k=d
e:Fn24501(m,l0,8890301,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b=k
b:m.G0=g+16
return b
a:return 0
j:if q==0{goto d
}
r= *_i32(a,uint32(l0)+2064)
if r!=0{goto q
}
S= *(*int32)(unsafe.Add(a,_consts[229]))
if S<=0{goto d
}
r:Fn24501(m,l0,8534162,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d:s=0
*_u8(a,uint32(l1))=uint8(s)
if j==s{b=e
goto b
}
Fn25384(m,l0,j,48)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+16)
h=Fn25192(m,V,8746260)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
t=Fn24524(m,l0,8398643)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if h==0{c=e
goto h
}
if t==0{c=e
goto h
}
s:u=Fn25364(m,l0,h,t,g+14)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v= *_i32(a,uint32(h)+16)
*_u8(a,uint32(l1))=uint8(base.B2i32(v==0))
w=int32(*_u8(a,uint32(g)+14))
if u!=0{goto i
}
if v==0{goto i
}
if w&1==0{goto s
}
i:if w&1!=0{goto t
}
x=0
u: *_i32(a,uint32(h)+44)=x
c=u
h:ab= *_i32(a,uint32(l0)+16)
ac= *_i32(a,uint32(ab+0)+192)
if ac==0{}
ad=int32(*_u8(a,uint32(l1)))
if ad!=1{b=c
goto b
}
ae=int32(*_u8(a,uint32(l0)+1075))
if ae&64==0{b=c
goto b
}
y= *_i32(a,uint32(l0)+2064)
if y!=0{goto v
}
ah= *(*int32)(unsafe.Add(a,_consts[229]))
if 0<ah{k=c
goto e
}
b=c
goto b
q:Q= *_i32(a,uint32(r)+4)
if Q<=0{goto d
}
R= *(*int32)(unsafe.Add(a,_consts[229]))
if 0<R{goto r
}
goto d
t:Z= *_i32(a,uint32(h)+52)
aa= *_i32(a,uint32(Z)+360)
x=aa&3
goto u
v:af= *_i32(a,uint32(y)+4)
if af<=0{b=c
goto b
}
ag= *(*int32)(unsafe.Add(a,_consts[229]))
if 0<ag{k=c
goto e
}
b=c
goto b
k:ai= *_i32(a,uint32(z)+4)
if ai<=0{goto c
}
aj= *(*int32)(unsafe.Add(a,_consts[229]))
if 0<aj{goto l
}
goto c
n:ar= *_i32(a,uint32(i)+52)
as= *_i32(a,uint32(ar)+360)
F=as&3
goto o
p:ax= *_i32(a,uint32(G)+4)
if ax<=0{b=d
goto b
}
ay= *(*int32)(unsafe.Add(a,_consts[229]))
if 0<ay{k=d
goto e
}
b=d
goto b
}
func Fn25758(m*base.Module,l0 int32)int32{a:=m.M
var W,c,B,X,g,Y,d,C,b,k,D,p,E,Z,q,aa int32
var ab,ac,ad,r,s,t,u,v,ae,af,F,G,H,h,w,x int32
var ag,ah,y,i,e,ai,aj,I,ak,J,al,K,am,an,ao,L int32
var ap,aq,ar,as,N,O,at,j,au,av,aw,ax,ay,az,aA,aB int32
var aC,z,A,P,Q,aD,aE,aF,aG,f,l,n,aH,aI,aJ,aK int32
var aL,aM,aN,R,aO,aP,aQ,S,aR,aS,aT,aU,T,aV,U,aW int32
var o int32
var V,aX,aY int64
_,_,_=Y,az,aB
W=m.G0
c=W-16
m.G0=c
if l0==0{goto f
}
B=16
X=m.G0
g=X-B
m.G0=g
*_i64(a,uint32(g)+8)=0
V=1000000000
Y=Fn37745(m,0,V,g+8)
a=m.M
aX= *_i64(a,uint32(g)+8)
aY=base.I64_div_u_s(aX,V)
m.G0=g+16
g:d= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(d))
b= *_i32(a,uint32(C)+76)
k=0
*_i32(a,uint32(c)+12)=k
D= *_i32(a,uint32(l0)+uint32(_consts[230]))
*_i32(a,uint32(c)+4)=k
p=D+13
E= *_i32(a,uint32(l0)+uint32(_consts[231]))
if E==k{goto h
}
r=k
s=E
i:if s!=2{N=r
O=s
goto j
}
J=r
k:al= *_i32(a,uint32(l0)+uint32(_consts[232]))
K=Fn25601(m,C,al,p)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if K== -37{goto e
}
if K!=p{goto l
}
*_i32(a,uint32(l0)+uint32(_consts[231]))=3
L=J
m:ap= *_i32(a,uint32(l0)+uint32(_consts[232]))
aq= *_i32(a,uint32(b)+12)
m.T0[aq].(func(*base.Module,int32,int32))(m,ap,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[232]))=0
as= *_i32(a,uint32(l0)+uint32(_consts[231]))
N=L
O=as
j:if O!=3{f=N
goto b
}
at= *_i32(a,uint32(l0)+uint32(_consts[233]))
j=Fn25749(m,d,101,at,c+4,c+12,9)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
switch j+38{case 0:goto n
case 1:goto e
default:}
if j!=0{goto o
}
p: *_i32(a,uint32(l0)+uint32(_consts[231]))=4
z= *_i32(a,uint32(c)+4)
if z==0{f=j
goto b
}
A= *_i32(a,uint32(z+5))
P=8
Q=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(P)%32))^base.I32_rotr(A,P)
aD= *_i32(a,uint32(b)+12)
m.T0[aD].(func(*base.Module,int32,int32))(m,z,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if Q==0{f=j
goto b
}
*_i32(a,uint32(l0)+uint32(_consts[231]))=0
*_i32(a,uint32(d)+40)=Q
aF=Fn25714(m,b,-31,8650140)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
f=aF
b:l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l0)+4)
if n!=0{goto q
}
aH= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aH)+4)=l
r:if l!=0{goto s
}
aI= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aI))=n
t:aJ= *_i32(a,uint32(l0)+uint32(_consts[234]))
switch aJ{case 0:goto u
case 1:goto v
default:}
c:Fn25754(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
S=0
*_i32(a,uint32(l0)+uint32(_consts[231]))=S
*_i32(a,uint32(d)+100)=S
aR= *_i32(a,uint32(b)+12)
m.T0[aR].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if f!= -37{o=f
goto d
}
e:aT= *_i32(a,uint32(l0)+12)
aU= *_i32(a,uint32(aT))
T= *_i32(a,uint32(aU)+76)
aV= *_i32(a,uint32(T)+96)
if aV==0{goto w
}
U=Fn25744(m,T,aY)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if U==0{goto g
}
o=U
d:m.G0=c+16
return o
f:o= -39
goto d
x:t=8
u=c+t
v=D+9
ae= *_i32(a,uint32(u))
*_i32(a,uint32(ae))=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(v,t)
af= *_i32(a,uint32(u))
*_i32(a,uint32(u))=af+4
F= *_i32(a,uint32(c)+8)
G=1
*_i32(a,uint32(c)+8)=F+G
H=4
*_u8(a,uint32(F))=uint8(H)
h= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l0)+uint32(_consts[233]))=h
*_i32(a,uint32(d)+4)=h+G
w=8
x=c+w
ag= *_i32(a,uint32(x))
*_i32(a,uint32(ag))=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(h,w)
ah= *_i32(a,uint32(x))
*_i32(a,uint32(x))=ah+H
y=8
i=c+y
e= *_i32(a,uint32(l0)+uint32(_consts[230]))
ai= *_i32(a,uint32(i))
*_i32(a,uint32(ai))=int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(y)%32))^base.I32_rotr(e,y)
aj= *_i32(a,uint32(i))
I=aj+4
*_i32(a,uint32(i))=I
if e!=0{goto y
}
z: *_i32(a,uint32(l0)+uint32(_consts[231]))=2
J=0
goto k
h: *_i32(a,uint32(d)+40)=0
Z= *_i32(a,uint32(b)+4)
q=m.T0[Z].(func(*base.Module,int32,int32)int32)(m,p,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[232]))=q
*_i32(a,uint32(c)+8)=q
if q!=0{goto x
}
*_i32(a,uint32(l0)+uint32(_consts[231]))=0
ab=Fn25714(m,b,-6,8514696)
a=m.M
ac=m.ExcPending
if ac==0{ad= *_i32(a,uint32(l0)+uint32(_consts[231]))
r=ab
s=ad
goto i
}
a:return 0
y:if e!=0{goto A
}
B:ak= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ak+e
goto z
A:base.MemoryCopy(m,I,l0+B,e)
goto B
l: *_i32(a,uint32(l0)+uint32(_consts[231]))=0
an=Fn25714(m,b,-7,9008333)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
L=an
goto m
n:av= *_i32(a,uint32(c)+12)
if av!=0{goto C
}
D:az=Fn25714(m,b,-31,9008295)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[231]))=4
f= -38
goto b
C:aw= *_i32(a,uint32(c)+4)
ax= *_i32(a,uint32(b)+12)
m.T0[ax].(func(*base.Module,int32,int32))(m,aw,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto D
o:aB=Fn25714(m,b,j,8964876)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto p
q: *_i32(a,uint32(n))=l
goto r
s: *_i32(a,uint32(l)+4)=n
goto t
u:R= *_i32(a,uint32(l0)+uint32(_consts[235]))
if R==0{goto c
}
aO= *_i32(a,uint32(b)+12)
m.T0[aO].(func(*base.Module,int32,int32))(m,R,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto c
v:aK= *_i32(a,uint32(l0)+uint32(_consts[236]))
if aK==0{goto c
}
aL= *_i32(a,uint32(l0)+uint32(_consts[237]))
aM= *_i32(a,uint32(b)+12)
m.T0[aM].(func(*base.Module,int32,int32))(m,aL,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto c
w:o= -37
goto d
}
func Fn25879(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aj,d,s,ak,D,al,am,z,an,e,ao,N,O,ap,P,aq int32
var ar,o,as,at,au,av,Q,R,S,E,b,f,aw,T,U,t int32
var V,j,W,g,k,F,X,ax,ay,az,aA,Y,Z,aa,G,c int32
var h,aB,ab,ac,u,ad,l,ae,i,n,aC,aD,aE,aF,af,v int32
var w,A,aG,x,aH,p,aI,ag,aJ,aK,H,B,aL,y,aM,q int32
var aN,ah,aO,aP,I,J,C,aQ,aR,K,L,aS,aT,aU,aV,aW int32
var aX,aY,aZ,ai,a0,a1,a2,r int32
_=a0
aj=m.G0
d=aj-16
m.G0=d
s=l2+1
ak= *_i32(a,uint32(l0)+792)
if uint32(ak)<uint32(s){goto j
}
D= *_i32(a,uint32(l0)+820)
if D!=0{goto o
}
p:z=Fn25827(m,l0,s)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if z==0{goto j
}
if s!=0{goto q
}
r: *_i32(a,uint32(l0)+824)=s
*_i32(a,uint32(l0)+820)=z
e=z
s:Fn25836(m,l0,e,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if l2==0{goto k
}
N= *_i32(a,uint32(l0)+220)
O=768
ap=int32(*_u8(a,uint32(l0)+391))
if ap&32!=0{goto t
}
P=base.B2i32(N&2048==0)
u:if P==0{goto k
}
aq= *_i32(a,uint32(l0)+416)
ar=Fn14991(m,aq,e,l2)
a=m.M
*_i32(a,uint32(l0)+416)=ar
k:o=0
*_u8(a,uint32(l2+e))=uint8(o)
as=Fn25846(m,l0,o,o)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{r=o
goto f
}
au=int32(*_u8(a,uint32(e)))
if 2<=uint32((au-1)&255){goto v
}
*_i32(a,uint32(d)+8)=0
*_i32(a,uint32(d)+12)=1
Q=d+8
R=d+12
S= *_i32(a,uint32(Q))
E= *_i32(a,uint32(R))
if uint32(l2)<=uint32(E){g=S
k=E
goto b
}
b=S
f=E
w:aw=int32(*_u8(a,uint32(e+f)))
T=aw-43
U=T&255
if 58<uint32(U){g=b
k=f
goto b
}
if base.I32_wrap_i64(int64(base.Ui64(int64(288230376218853357))>>(uint(base.I64_extend_i32_u(T))%64)))&1==0{g=b
k=f
goto b
}
t=int32(*_u16(a,uint32(U<<1)+uint32(_consts[238])))
switch t&60|b&3-4{case 0:goto x
default:g=b
k=f
case 2:goto y
case 4:goto z
case 5:goto A
case 6:goto B
case 12:goto C
case 28:goto D
case 29:goto E
}
b: *_i32(a,uint32(R))=k
*_i32(a,uint32(Q))=g
if int32(uint32(g)>>3)&1==0{goto l
}
F= *_i32(a,uint32(d)+12)
if uint32(l2)<=uint32(F){goto l
}
X=F+1
*_i32(a,uint32(d)+12)=X
ax=int32(*_u8(a,uint32(e+F)))
if ax==0{goto F
}
l:Fn25816(m,l0,8525687)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
r=o
f:m.G0=d+16
return r
j:ai=0
a0=Fn25846(m,l0,l2,ai)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn25816(m,l0,8402340)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
r=ai
goto f
o:al= *_i32(a,uint32(l0)+824)
if uint32(s)<=uint32(al){e=D
goto s
}
*_i64(a,uint32(l0)+820)=0
Fn25824(m,l0,D)
a=m.M
am=m.ExcPending
if am==0{goto p
}
a:return 0
q:base.MemoryFill(m,z,int32(0),s)
goto r
t:P=base.B2i32(N&O!=O)
goto u
v:Fn25816(m,l0,8498509)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
r=o
goto f
F:az= *_i32(a,uint32(d)+8)
if az&392!=264{goto G
}
*_i32(a,uint32(d)+8)=0
Y=d+8
Z=d+12
aa= *_i32(a,uint32(Y))
G= *_i32(a,uint32(Z))
if uint32(l2)<=uint32(G){i=aa
n=G
goto c
}
c=aa
h=G
H:aB=int32(*_u8(a,uint32(e+h)))
ab=aB-43
ac=ab&255
if 58<uint32(ac){i=c
n=h
goto c
}
if base.I32_wrap_i64(int64(base.Ui64(int64(288230376218853357))>>(uint(base.I64_extend_i32_u(ab))%64)))&1==0{i=c
n=h
goto c
}
u=int32(*_u16(a,uint32(ac<<1)+uint32(_consts[238])))
switch u&60|c&3-4{case 0:goto I
default:i=c
n=h
case 2:goto J
case 4:goto K
case 5:goto L
case 6:goto M
case 12:goto N
case 28:goto O
case 29:goto P
}
c: *_i32(a,uint32(Z))=n
*_i32(a,uint32(Y))=i
if int32(uint32(i)>>3)&1!=0{goto Q
}
R:Fn25816(m,l0,8525209)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
r=o
goto f
S:g=j
k=l2
goto b
d:W=f+1
if l2!=W{b=j
f=W
goto w
}
goto S
B:j=b|72
goto d
y:if b&60!=0{g=b
k=f
goto b
}
j=b|4
goto d
E:if b&8==0{g=b
k=f
goto b
}
j=b&448|2
goto d
A:j=b|t|64
goto d
D:if b&8==0{g=b
k=f
goto b
}
j=b&448|2
goto d
z:if b&16!=0{goto T
}
V=b
U:j=V|t|64
goto d
C:if b&16!=0{g=b
k=f
goto b
}
if b&8!=0{j=b|t
goto d
}
j=b&448|t|1
goto d
x:if b&60!=0{g=b
k=f
goto b
}
j=b|t
goto d
T:V=b&384|17
goto U
G:Fn25816(m,l0,8826759)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
r=o
goto f
V:aE= *_i32(a,uint32(d)+8)
if aE&392!=264{goto W
}
af=int32(*_u8(a,uint32(e)))
v=e+1
w=e+X
if l0==0{goto g
}
if l1==0{goto g
}
if 4294967293<uint32(af-3){goto X
}
Fn25806(m,l0,8498522)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
Y:i=l
n=l2
goto c
e:ae=h+1
if l2!=ae{c=l
h=ae
goto H
}
goto Y
M:l=c|72
goto e
J:if c&60!=0{i=c
n=h
goto c
}
l=c|4
goto e
P:if c&8==0{i=c
n=h
goto c
}
l=c&448|2
goto e
L:l=c|u|64
goto e
O:if c&8==0{i=c
n=h
goto c
}
l=c&448|2
goto e
K:if c&16!=0{goto Z
}
ad=c
aa:l=ad|u|64
goto e
N:if c&16!=0{i=c
n=h
goto c
}
if c&8!=0{l=c|u
goto e
}
l=c&448|u|1
goto e
I:if c&60!=0{i=c
n=h
goto c
}
l=c|u
goto e
Z:ad=c&384|17
goto aa
Q:aC= *_i32(a,uint32(d)+12)
if aC==l2{goto V
}
goto R
W:Fn25816(m,l0,8504506)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
r=o
goto f
g:r=3
goto f
h:Fn25806(m,l0,8504539)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:Fn25806(m,l0,8826790)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
X:if v==0{goto i
}
A=Fn37997(m,v)
a=m.M
if A==0{goto i
}
aG=int32(*_u8(a,uint32(v)))
if aG==45{goto i
}
x=0
aH=m.G0
p=aH-16
m.G0=p
*_i32(a,uint32(p)+12)=x
*_i32(a,uint32(p)+8)=x
aI=Fn25798(m,v,A,p+12,p+8)
a=m.M
if aI==x{H=x
goto m
}
ag= *_i32(a,uint32(p)+8)
if A!=ag{goto ab
}
ac:aK= *_i32(a,uint32(p)+12)
H=aK
m:m.G0=p+16
if H==0{goto i
}
if w==0{goto h
}
B=Fn37997(m,w)
a=m.M
if B==0{goto h
}
aL=int32(*_u8(a,uint32(w)))
if aL==45{goto h
}
y=0
aM=m.G0
q=aM-16
m.G0=q
*_i32(a,uint32(q)+12)=y
*_i32(a,uint32(q)+8)=y
aN=Fn25798(m,w,B,q+12,q+8)
a=m.M
if aN==y{I=y
goto n
}
ah= *_i32(a,uint32(q)+8)
if B!=ah{goto ad
}
ae:aP= *_i32(a,uint32(q)+12)
I=aP
n:m.G0=q+16
if I==0{goto h
}
*_u8(a,uint32(l1)+220)=uint8(af)
J=A+1
C=Fn25829(m,l0,J)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l1)+224)=C
if C==0{goto af
}
if J!=0{goto ag
}
ah:K=B+1
L=Fn25829(m,l0,K)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l1)+228)=L
if L==0{goto ai
}
if K!=0{goto aj
}
ak:aV= *_i32(a,uint32(l1)+200)
*_i32(a,uint32(l1)+200)=aV|256
aW= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=aW|16384
goto g
ab:aJ=int32(*_u8(a,uint32(v+ag)))
if aJ!=0{H=x
goto m
}
goto ac
ad:aO=int32(*_u8(a,uint32(w+ah)))
if aO!=0{I=y
goto n
}
goto ae
af:Fn25808(m,l0,9265622)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto g
ag:base.MemoryCopy(m,C,v,J)
goto ah
ai:Fn25824(m,l0,C)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1)+224)=0
Fn25808(m,l0,9265622)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto g
aj:base.MemoryCopy(m,L,w,K)
goto ak
}
func Fn26787(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var b,B,C,D,E,F,G,H,I,k,l,n,o,J,c,d int32
var K,ay,az,L,N,O,P,aA,Q,R,S,T,U,p,q,r int32
var s,V,e,f,W,aB,aC,X,Y,Z,aa,aD,ab,ac,ad,ae int32
var af,ag,ah,ai,t,u,v,w,aj,g,h,aE,aF,ak,al,am int32
var an,ao,ap,aq,ar,as,x,y,z,A,at,i,j,aG,aH,au int32
var av,aw,ax int32
b=0
switch l1{case 0:B=1
C=l4<<(uint(B)%32)
D=l2<<(uint(B)%32)
if l8==8{E=0
if E<l6{F=l6
}else{F=E
}
G=0
if G<l7{H=l7
}else{H=G
}
I=1
k=l0
l=C
n=D
o=b
for{if o==F{break
}
J=0
c=J
d=J
for{if H==c{break
}
K=26
ay=int32(*_u16(a,uint32(n+d)))
az=int32(*_u16(a,uint32(l+d)))
L=ay-az
N=L>>31
O=int32(uint32(L^N-N)>>4)
if uint32(K)<=uint32(O){P=K
}else{P=O
}
aA=P+38
*_u8(a,uint32(k+c))=uint8(aA)
c=c+1
d=d+2
continue
break
}
k=k+l7
l=l+l5<<(uint(I)%32)
n=n+l3<<(uint(I)%32)
o=o+1
continue
break
}
}else{Q=0
if Q<l6{R=l6
}else{R=Q
}
S=0
if S<l7{T=l7
}else{T=S
}
U=1
p=l0
q=C
r=D
s=b
for{if s==R{break
}
V=0
e=V
f=V
for{if T==e{break
}
W=26
aB=int32(*_u16(a,uint32(r+f)))
aC=int32(*_u16(a,uint32(q+f)))
X=aB-aC
Y=X>>31
Z=int32(uint32(int32(uint32(X^Y-Y)>>(uint(l8-8)%32)))>>4)
if uint32(W)<=uint32(Z){aa=W
}else{aa=Z
}
aD=aa+38
*_u8(a,uint32(p+e))=uint8(aD)
e=e+1
f=f+2
continue
break
}
p=p+l7
q=q+l5<<(uint(U)%32)
r=l3<<(uint(U)%32)+r
s=s+1
continue
break
}
}
case 1:ab=1
ac=l4<<(uint(ab)%32)
ad=l2<<(uint(ab)%32)
if l8==8{ae=0
if ae<l6{af=l6
}else{af=ae
}
ag=0
if ag<l7{ah=l7
}else{ah=ag
}
ai=1
t=l0
u=ac
v=ad
w=b
for{if w==af{break
}
aj=0
g=aj
h=aj
for{if ah==g{break
}
aE=int32(*_u16(a,uint32(v+h)))
aF=int32(*_u16(a,uint32(u+h)))
ak=aE-aF
al=ak>>31
am=26-int32(uint32(ak^al-al)>>4)
if uint32(am)<=64{an=am
}else{an=0
}
*_u8(a,uint32(t+g))=uint8(an)
g=g+1
h=h+2
continue
break
}
t=t+l7
u=u+l5<<(uint(ai)%32)
v=v+l3<<(uint(ai)%32)
w=w+1
continue
break
}
}else{ao=0
if ao<l6{ap=l6
}else{ap=ao
}
aq=0
if aq<l7{ar=l7
}else{ar=aq
}
as=1
x=l0
y=ac
z=ad
A=b
for{if A==ap{break
}
at=0
i=at
j=at
for{if ar==i{break
}
aG=int32(*_u16(a,uint32(z+j)))
aH=int32(*_u16(a,uint32(y+j)))
au=aG-aH
av=au>>31
aw=26-int32(uint32(int32(uint32(au^av-av)>>(uint(l8-8)%32)))>>4)
if uint32(aw)<=64{ax=aw
}else{ax=0
}
*_u8(a,uint32(x+i))=uint8(ax)
i=i+1
j=j+2
continue
break
}
x=x+l7
y=y+l5<<(uint(as)%32)
z=l3<<(uint(as)%32)+z
A=A+1
continue
break
}
}
default:}
return
}
func Fn26871(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32){a:=m.M
var n,A,an,ao,ap,aq,ar,o,as,f,q,r,b,d,c,e int32
var s,at,g,B,C,au,av,D,aw,ax,E,ay,az,F,aA,aB int32
var aC,h,G,H,aD,aE,I,aF,aG,J,aH,aI,K,aJ,aK,aL int32
var aM,t,aN,aO,L,aP,N,p,u,aQ,aR,aS,v,i,aT,j int32
var k,l,O,P,Q,aU,aV,w,aW,x,aX,y,aY,aZ,a0,a1 int32
var R,S,a2,a3,T,a4,a5,U,a6,a7,V,a8,a9,z,W,X int32
var ba,bb,Y,bc,bd,Z,be,bf,aa,bg,bh,ab,ac,bi,bj,ad int32
var bk,bl,ae,bm,bn,af,bo,bp,ag,ah,bq,br,ai,bs,bt,aj int32
var bu,bv,ak,bw,bx,by,bz,bA,bB,bC,al,bD,bE,am int32
n=0
A=base.B2i32(l12!=n)&base.B2i32(l13!=n)
if n<l11{goto b
}
an=n
c:ao=0
if ao<l10{goto d
}
ap=ao
e:aq=3
ar=l6<<(uint(aq)%32)+25026464
o=n
f:if o!=an{goto g
}
return
b:an=l11
goto c
d:ap=l10
goto e
g:as=l2*o
f=0
h:if f==ap{o=o+1
goto f
}
q=f+o*144
r=l3+q<<1
b=int32(*_i16(a,uint32(r)))
d= -8
c=b
e=b
s=0
i:if d!=0{goto j
}
bB=base.I32_extend16_s(s)
bC=b+int32(uint32(bB+bB>>15+8)>>4)
if A!=0{goto k
}
am=bC
l:if l0!=0{goto m
}
*_u16(a,uint32(l1+as<<1+f<<1))=uint16(am)
n:f=f+1
goto h
j:if l12==0{N=s
goto a
}
at= *_i32(a,uint32(d+ar+24))
g=int32(*_i16(a,uint32(r+at<<1)))
B=g-b
if l4==0{goto o
}
C=0
au=31
av=B>>(uint(au)%32)
D=B^av-av
aw=l7-(base.I32_clz(l4)^au)
if C<aw{goto p
}
ax=C
q:E=l4-int32(uint32(D)>>(uint(ax)%32))
if E<D{goto r
}
ay=D
s:az=0
if az<=E{goto t
}
F=az
u:if B<0{goto v
}
aA=F
w:aB=aA
x:aC= *_i32(a,uint32(d+(int32(uint32(l4)>>(uint(l9)%32))&1<<(uint(aq)%32)+25026608)+8))
h=int32(*_i16(a,uint32(l3+(q-at)<<1)))
G=h-b
if l4==0{goto y
}
H=0
aD=31
aE=G>>(uint(aD)%32)
I=G^aE-aE
aF=l7-(base.I32_clz(l4)^aD)
if H<aF{goto z
}
aG=H
A:J=l4-int32(uint32(I)>>(uint(aG)%32))
if J<I{goto B
}
aH=I
C:aI=0
if aI<=J{goto D
}
K=aI
E:if G<0{goto F
}
aJ=K
G:aK=aJ
H:aL=s+aB*aC+aK*aC
if A==0{N=aL
goto a
}
if g<c{goto I
}
aM=g
J:if g==16384{goto K
}
t=aM
L:if h<t{goto M
}
aN=h
N:if h==16384{goto O
}
aO=aN
P:if e<g{goto Q
}
L=g
R:if L<h{goto S
}
aP=h
T:p=aO
u=aP
aQ=aL
U:aR=d+ar
aS= *_i32(a,uint32(aR+40))
v=1
i=int32(*_i16(a,uint32(r+aS<<(uint(v)%32))))
aT= *_i32(a,uint32(aR+8))
j=int32(*_i16(a,uint32(r+aT<<(uint(v)%32))))
k=int32(*_i16(a,uint32(l3+(q-aT)<<(uint(v)%32))))
l=int32(*_i16(a,uint32(l3+(q-aS)<<(uint(v)%32))))
if A!=0{goto V
}
a0=p
a1=u
W:R=i-b
if l5==0{goto X
}
S=0
a2=31
a3=R>>(uint(a2)%32)
T=R^a3-a3
a4=l8-(base.I32_clz(l5)^a2)
if S<a4{goto Y
}
a5=S
Z:U=l5-int32(uint32(T)>>(uint(a5)%32))
if U<T{goto aa
}
a6=T
ab:a7=0
if a7<=U{goto ac
}
V=a7
ad:if R<0{goto ae
}
a8=V
af:a9=a8
ag:z= *_i32(a,uint32(d)+uint32(_consts[239]))
W=l-b
if l5==0{goto ah
}
X=0
ba=31
bb=W>>(uint(ba)%32)
Y=W^bb-bb
bc=l8-(base.I32_clz(l5)^ba)
if X<bc{goto ai
}
bd=X
aj:Z=l5-int32(uint32(Y)>>(uint(bd)%32))
if Z<Y{goto ak
}
be=Y
al:bf=0
if bf<=Z{goto am
}
aa=bf
an:if W<0{goto ao
}
bg=aa
ap:bh=bg
aq:ab=j-b
if l5==0{goto ar
}
ac=0
bi=31
bj=ab>>(uint(bi)%32)
ad=ab^bj-bj
bk=l8-(base.I32_clz(l5)^bi)
if ac<bk{goto as
}
bl=ac
at:ae=l5-int32(uint32(ad)>>(uint(bl)%32))
if ae<ad{goto au
}
bm=ad
av:bn=0
if bn<=ae{goto aw
}
af=bn
ax:if ab<0{goto ay
}
bo=af
az:bp=bo
aA:ag=k-b
if l5==0{goto aB
}
ah=0
bq=31
br=ag>>(uint(bq)%32)
ai=ag^br-br
bs=l8-(base.I32_clz(l5)^bq)
if ah<bs{goto aC
}
bt=ah
aD:aj=l5-int32(uint32(ai)>>(uint(bt)%32))
if aj<ai{goto aE
}
bu=ai
aF:bv=0
if bv<=aj{goto aG
}
ak=bv
aH:if ag<0{goto aI
}
bw=ak
aJ:bx=bw
aK:by=a0
bz=a1
bA=aQ+a9*z+bh*z+bp*z+bx*z
aL:d=d+4
c=by
e=bz
s=bA
goto i
a:if l13==0{by=c
bz=e
bA=N
goto aL
}
p=c
u=e
aQ=N
goto U
o:aB=0
goto x
p:ax=aw
goto q
r:ay=E
goto s
t:F=ay
goto u
v:aA=C-F
goto w
y:aK=0
goto H
z:aG=aF
goto A
B:aH=J
goto C
D:K=aH
goto E
F:aJ=H-K
goto G
I:aM=c
goto J
K:t=c
goto L
M:aN=t
goto N
O:aO=t
goto P
Q:L=e
goto R
S:aP=L
goto T
V:if u<i{goto aM
}
O=i
aN:if O<l{goto aO
}
P=l
aP:if P<j{goto aQ
}
Q=j
aR:if Q<k{goto aS
}
aU=k
aT:if i<p{goto aU
}
aV=i
aV:if i==16384{goto aW
}
w=aV
aX:if l<w{goto aY
}
aW=l
aZ:if l==16384{goto a0
}
x=aW
a1:if j<x{goto a2
}
aX=j
a3:if j==16384{goto a4
}
y=aX
a5:if k<y{goto a6
}
aY=k
a7:if k==16384{goto a8
}
aZ=aY
a9:a0=aZ
a1=aU
goto W
aM:O=u
goto aN
aO:P=O
goto aP
aQ:Q=P
goto aR
aS:aU=Q
goto aT
aU:aV=p
goto aV
aW:w=p
goto aX
aY:aW=w
goto aZ
a0:x=w
goto a1
a2:aX=x
goto a3
a4:y=x
goto a5
a6:aY=y
goto a7
a8:aZ=y
goto a9
X:a9=0
goto ag
Y:a5=a4
goto Z
aa:a6=U
goto ab
ac:V=a6
goto ad
ae:a8=S-V
goto af
ah:bh=0
goto aq
ai:bd=bc
goto aj
ak:be=Z
goto al
am:aa=be
goto an
ao:bg=X-aa
goto ap
ar:bp=0
goto aA
as:bl=bk
goto at
au:bm=ae
goto av
aw:af=bm
goto ax
ay:bo=ac-af
goto az
aB:bx=0
goto aK
aC:bt=bs
goto aD
aE:bu=aj
goto aF
aG:ak=bu
goto aH
aI:bw=ah-ak
goto aJ
k:al=base.I32_extend16_s(bC)
if al<c{goto ba
}
bD=c
bb:if al<e{goto bc
}
bE=bD
bd:am=bE
goto l
ba:bD=al
goto bb
bc:bE=e
goto bd
m: *_u8(a,uint32(f+(l0+as)))=uint8(am)
goto n
}
func Fn29196(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,q,G,H,e,r,f,g,b,I,c,J,K,h,s,t int32
var u,v,w,x,L,N,d,y,i,z,O,P,Q,j,A,B int32
var k,C,R,l,D,S int32
var n,o,T,U,V,W,E,X,Y,F,Z,aa float64
p=0
if p<l2{q=l2
}else{q=p
}
G=0
if G<l1{H=l1
}else{H=G
}
e=p
r=l0
for{if base.B2i32(e==q)==0{f=0
g=r
for{if f!=H{b= -16
n=float64(0)
for{if b==16{break
}
V= *_f64(a,uint32(b+g))
W= *_f64(a,uint32(b)+uint32(_consts[240]))
b=b+8
n=base.F64_add(base.F64_mul(V,W),n)
continue
break
}
I=l4+l3*e<<3+f<<4
*_f64(a,uint32(I))=base.F64_add(n,n)
c=32
o=float64(0)
for{if c==64{break
}
T= *_f64(a,uint32(c+g-40))
U= *_f64(a,uint32(c)+uint32(_consts[241]))
c=c+8
o=base.F64_add(base.F64_mul(T,U),o)
continue
break
}
J=8
*_f64(a,uint32(I+J))=base.F64_add(o,o)
f=f+1
g=g+J
continue
}
break
break
}
e=e+1
r=r+l3<<3
continue
}
break
break
}
K=4
h=l1<<(uint(K)%32)
s=2
t=l4-l3<<(uint(K)%32)
for{if s==0{break
}
if h!=0{base.MemoryCopy(m,t,l4,h)
}else{}
s=s-1
t=t+l3<<3
continue
break
}
u=3
v=2
w=l4+l2*l3<<(uint(u)%32)
for{if v==0{break
}
if h!=0{base.MemoryCopy(m,w,l4+(l2-1)*l3<<(uint(u)%32),h)
}else{}
v=v-1
w=w+l3<<(uint(u)%32)
continue
break
}
x=0
L=l1<<1
if x<L{N=L
}else{N=x
}
d=l3<<3
y=l4-d
i=x
z=l4-l3<<4
for{if i!=q{O=1
P=i<<(uint(O)%32)
Q=3
j=0
A=y
B=z
for{if j==N{break
}
k= -32
C=B
E=float64(0)
for{if k!=0{X= *_f64(a,uint32(C))
Y= *_f64(a,uint32(k)+uint32(_consts[242]))
k=k+8
C=d+C
E=base.F64_add(base.F64_mul(X,Y),E)
continue
}
break
break
}
R=j<<3
*_f64(a,uint32(l0+P*l3<<(uint(Q)%32)+R))=E
l=32
D=A
F=float64(0)
for{if l==64{break
}
Z= *_f64(a,uint32(D))
aa= *_f64(a,uint32(l)+uint32(_consts[241]))
l=l+8
D=d+D
F=base.F64_add(base.F64_mul(Z,aa),F)
continue
break
}
*_f64(a,uint32(R+(l0+(P|O)*l3<<(uint(Q)%32))))=F
S=8
j=j+1
A=A+S
B=B+S
continue
break
}
y=y+d
i=i+1
z=d+z
continue
}
break
break
}
return
}
func Fn29679(m*base.Module,l0 int32,l1 int64){a:=m.M
var n,ae,af,o,p,f,g,F,ag,c,G,H,q,r,s,t int32
var u,v,w,x,ah,I,J,ai,K,y,h,z,aj,b,ak,al int32
var am,L,N,an,ao,O,ap,aq,ar,as,at,P,au,A,av,Q int32
var aw,R,ax,B,C,D,ay,az,aA int32
var S,E,d float32
var aB,aC,T,aD,aE,aF,e,U,V,W,X,Y int64
var aG,Z,i,j,k,aa,l,ab,ac,ad float64
n=0
ae= *_i32(a,uint32(l0)+uint32(_consts[243]))
af= *_i32(a,uint32(l0)+uint32(_consts[244]))
o=ae*af
p= *_i32(a,uint32(l0))
S=float32(1)
f=n
g=n
F=n
d:ag= *_i32(a,uint32(l0)+uint32(_consts[245]))
if!(g<ag){return
}
c= *_i32(a,uint32(l0)+uint32(_consts[246]))
G=0
if G<c{goto e
}
H=G
f:r=H
t=c*g
v=c*f+13496
x=F
q=r
s=t
u=v
w=x
g:if q!=0{goto h
}
ai= *_i32(a,uint32(l0)+uint32(_consts[247]))
aC= *_i64(a,uint32(ai+w*13568)+uint32(_consts[248]))
K=0
y=c
h=K
z=K
E=S
i:if y<=h{goto j
}
aj= *_i32(a,uint32(l0)+uint32(_consts[247]))
b=aj+y*f+z
*_i64(a,uint32(b)+uint32(_consts[249]))=aC
T= *_i64(a,uint32(b)+uint32(_consts[248]))
if l1!=0{goto k
}
d=E
l:aD= *_i64(a,uint32(p)+uint32(_consts[250]))
*_i64(a,uint32(b)+uint32(_consts[251]))=base.I64_trunc_sat_f32_s(base.F32_mul(d,base.F32_convert_i64_s(aD)))
aE= *_i64(a,uint32(p)+uint32(_consts[252]))
*_i64(a,uint32(b)+uint32(_consts[253]))=base.I64_trunc_sat_f32_s(base.F32_mul(d,base.F32_convert_i64_s(aE)))
aF= *_i64(a,uint32(p)+uint32(_consts[254]))
e=base.I64_trunc_sat_f32_s(base.F32_mul(d,base.F32_convert_i64_s(aF)))
*_i64(a,uint32(b)+uint32(_consts[255]))=e
ak= *_i32(a,uint32(l0)+uint32(_consts[256]))
*_i32(a,uint32(b+532))=ak
al= *_i32(a,uint32(l0)+uint32(_consts[257]))
*_i32(a,uint32(b+648))=al
U= *_i64(a,uint32(b)+uint32(_consts[258]))
if U<e{goto m
}
V=e
n: *_i64(a,uint32(b)+uint32(_consts[258]))=V
W= *_i64(a,uint32(b)+uint32(_consts[259]))
if W<e{goto o
}
X=e
p: *_i64(a,uint32(b)+uint32(_consts[259]))=X
aG= *_f64(a,uint32(l0)+uint32(_consts[260]))
am= *_i32(a,uint32(b)+uint32(_consts[261]))
Z=base.F64_div(aG,base.F64_convert_i32_s(am))
*_f64(a,uint32(b)+uint32(_consts[262]))=Z
i=base.F64_div(base.F64_convert_i64_s(T),Z)
Y=base.I64_reinterpret_f64(i)
L=base.I32_wrap_i64(int64(uint64(Y)>>52))&2047
if uint32(L)<=1074{goto q
}
ac=i
r:ad=ac
s: *_i32(a,uint32(b+524))=base.I32_trunc_sat_f64_s(ad)
N=b+580
an= *_i32(a,uint32(b)+uint32(_consts[263]))
ao= *_i32(a,uint32(an<<2)+uint32(_consts[264]))
*_i32(a,uint32(N))=ao
O=b+584
ap= *_i32(a,uint32(b)+uint32(_consts[265]))
aq= *_i32(a,uint32(ap<<2)+uint32(_consts[264]))
*_i32(a,uint32(O))=aq
ar= *_i32(a,uint32(l0)+uint32(_consts[266]))
if ar!=0{goto t
}
u:if h!=0{goto a
}
P= *_i32(a,uint32(l0)+uint32(_consts[245]))
if P<2{goto a
}
au=int32(*_u8(a,uint32(l0)+uint32(_consts[267])))
if au!=3{goto a
}
A= *_i32(a,uint32(b)+uint32(_consts[268]))
if A!=0{goto v
}
w:Q=0
*_i32(a,uint32(b)+uint32(_consts[269]))=Q
*_i64(a,uint32(b)+uint32(_consts[270]))=0
*_i32(a,uint32(b)+uint32(_consts[271]))=Q
if A!=0{goto x
}
y:R=1
if o!=0{goto z
}
A:B=o*R
C=Fn26112(m,B)
a=m.M
if C==0{goto b
}
if B!=0{goto B
}
C:D=C
D: *_i32(a,uint32(b)+uint32(_consts[268]))=D
if D!=0{goto a
}
ay= *_i32(a,uint32(l0)+uint32(_consts[272]))
Fn26098(m,ay,2,8695204,0)
a=m.M
az=m.ExcPending
if az!=0{goto E
}
a:aA= *_i32(a,uint32(l0)+uint32(_consts[246]))
y=aA
h=h+1
z=z+13568
E=d
goto i
e:H=c
goto f
h:ah= *_i32(a,uint32(l0)+uint32(_consts[247]))
I=ah+u
aB= *_i64(a,uint32(I-16))
*_i64(a,uint32(I))=aB
J=1
r=q-J
t=s+J
v=u+13568
x=s
q=r
s=t
u=v
w=x
goto g
j:S=E
f=f+13568
g=g+1
F=w
goto d
k:d=base.F32_div(base.F32_convert_i64_s(T),base.F32_convert_i64_s(l1))
goto l
m:V=U
goto n
o:X=W
goto p
q:if uint32(L)<=1021{goto F
}
j=base.F64_abs(i)
k=base.F64_sub(base.F64_add(base.F64_add(j,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),j)
if base.F64_gt(k,float64(0.5))!=0{goto G
}
aa=base.F64_add(j,k)
if base.F64_le(k,float64(-0.5))==0{l=aa
goto c
}
l=base.F64_add(aa,float64(1))
c:if Y<0{goto H
}
ab=l
I:ac=ab
goto r
F:ad=base.F64_mul(i,float64(0))
goto s
G:l=base.F64_add(base.F64_add(j,k),float64(-1))
goto c
H:ab=base.F64_neg(l)
goto I
t:as= *_i32(a,uint32(l0)+uint32(_consts[273]))
*_i32(a,uint32(N))=as
at= *_i32(a,uint32(l0)+uint32(_consts[274]))
*_i32(a,uint32(O))=at
goto u
v:av= *_i32(a,uint32(l0)+uint32(_consts[275]))
if av==P{goto a
}
goto w
x:aw= *_i32(a,uint32(A-4))
Fn38023(m,aw)
a=m.M
goto y
b:D=0
goto D
z:ax=base.I32_div_u_s(int32(2147418101),o)
if uint32(ax)<uint32(R){goto b
}
goto A
B:base.MemoryFill(m,C,int32(0),B)
goto C
E:return
}
func Fn30045(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,b,f,k,e,d,c,l,n,o,u,v,w,x,y,z int32
var A,B,g,C,D,E,F,G,H,I,p,J,K,L,N,O int32
var P,Q,R,h,S,T,U,V,W,X,Y,q,Z,aa,ab,ac int32
var ad,ae,af,ag,i,ah,ai,aj,ak,al,am,an,r,ao,ap,aq int32
var ar,as,at,au,av,j,aw,ax,ay,az,aA,aB,aC,s int32
t=m.G0
b=t-32
m.G0=b
f= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+40)
e= *_i32(a,uint32(k-4))
d= *_i32(a,uint32(k))
c=1
*_i32(a,uint32(l0)+124)=int32(uint32(d)>>24)&c
l=23
*_i32(a,uint32(l0)+120)=int32(uint32(d)>>(uint(l)%32))&c
*_i32(a,uint32(l0)+116)=int32(uint32(d)>>22)&c
n=19
*_i32(a,uint32(l0)+112)=int32(uint32(d)>>(uint(n)%32))&c
*_i32(a,uint32(l0)+108)=int32(uint32(d)>>18)&c
o=15
*_i32(a,uint32(l0)+104)=int32(uint32(d)>>(uint(o)%32))&c
*_i32(a,uint32(l0)+100)=int32(uint32(d)>>14)&c
*_i32(a,uint32(l0)+96)=int32(uint32(d)>>13)&c
*_i32(a,uint32(l0)+92)=int32(uint32(d)>>12)&c
*_i32(a,uint32(l0)+156)=int32(uint32(e)>>(uint(l)%32))&c
*_i32(a,uint32(l0)+152)=int32(uint32(e)>>21)&c
*_i32(a,uint32(l0)+148)=int32(uint32(e)>>(uint(n)%32))&c
*_i32(a,uint32(l0)+144)=int32(uint32(e)>>17)&c
*_i32(a,uint32(l0)+140)=int32(uint32(e)>>(uint(o)%32))&c
*_i32(a,uint32(l0)+136)=int32(uint32(e)>>11)&c
*_i32(a,uint32(l0)+132)=int32(uint32(e)>>7)&c
*_i32(a,uint32(l0)+128)=int32(uint32(e)>>3)&c
*_i32(a,uint32(b)+28)=f+22140
*_i32(a,uint32(b)+24)=f+6588
*_i32(a,uint32(b)+20)=f+3948
*_i32(a,uint32(b)+16)=2
u= *_i32(a,uint32(l0)+108)
v= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(b)+4)=0
w= *(*int32)(unsafe.Add(a,_consts[276]))
m.T0[w].(func(*base.Module,int32,int32))(m,l1+584,b+4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[277]))
z=m.T0[y].(func(*base.Module,int32,int32)int32)(m,u+v,b+4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+8)
g=int32(uint32(B^-1)>>31)
*_i32(a,uint32(l0)+144)=g
*_i32(a,uint32(l0)+108)=g
C= *_i32(a,uint32(l0)+112)
D= *(*int32)(unsafe.Add(a,_consts[276]))
m.T0[D].(func(*base.Module,int32,int32))(m,l1+616,b+4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[277]))
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,g+C,b+4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+8)
p=int32(uint32(I^-1)>>31)
*_i32(a,uint32(l0)+144)=p
*_i32(a,uint32(l0)+112)=p
J= *_i32(a,uint32(l0)+108)
K= *_i32(a,uint32(l0)+148)
L= *(*int32)(unsafe.Add(a,_consts[276]))
m.T0[L].(func(*base.Module,int32,int32))(m,l1+648,b+4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[277]))
P=m.T0[O].(func(*base.Module,int32,int32)int32)(m,J+K,b+4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+8)
h=int32(uint32(R^-1)>>31)
*_i32(a,uint32(l0)+148)=h
*_i32(a,uint32(l0)+108)=h
S= *_i32(a,uint32(l0)+112)
T= *(*int32)(unsafe.Add(a,_consts[276]))
m.T0[T].(func(*base.Module,int32,int32))(m,l1+680,b+4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *(*int32)(unsafe.Add(a,_consts[277]))
W=m.T0[V].(func(*base.Module,int32,int32)int32)(m,h+S,b+4)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(b)+8)
q=int32(uint32(Y^-1)>>31)
*_i32(a,uint32(l0)+148)=q
*_i32(a,uint32(l0)+112)=q
Z= *_i32(a,uint32(l0)+116)
aa= *_i32(a,uint32(l0)+152)
ab= *(*int32)(unsafe.Add(a,_consts[276]))
m.T0[ab].(func(*base.Module,int32,int32))(m,l1+712,b+4)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[277]))
ae=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,Z+aa,b+4)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+8)
i=int32(uint32(ag^-1)>>31)
*_i32(a,uint32(l0)+152)=i
*_i32(a,uint32(l0)+116)=i
ah= *_i32(a,uint32(l0)+120)
ai= *(*int32)(unsafe.Add(a,_consts[276]))
m.T0[ai].(func(*base.Module,int32,int32))(m,l1+744,b+4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *(*int32)(unsafe.Add(a,_consts[277]))
al=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,i+ah,b+4)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+8)
r=int32(uint32(an^-1)>>31)
*_i32(a,uint32(l0)+152)=r
*_i32(a,uint32(l0)+120)=r
ao= *_i32(a,uint32(l0)+116)
ap= *_i32(a,uint32(l0)+156)
aq= *(*int32)(unsafe.Add(a,_consts[276]))
m.T0[aq].(func(*base.Module,int32,int32))(m,l1+776,b+4)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[277]))
at=m.T0[as].(func(*base.Module,int32,int32)int32)(m,ao+ap,b+4)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b)+8)
j=int32(uint32(av^-1)>>31)
*_i32(a,uint32(l0)+156)=j
*_i32(a,uint32(l0)+116)=j
aw= *_i32(a,uint32(l0)+120)
ax= *(*int32)(unsafe.Add(a,_consts[276]))
m.T0[ax].(func(*base.Module,int32,int32))(m,l1+808,b+4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[277]))
aA=m.T0[az].(func(*base.Module,int32,int32)int32)(m,j+aw,b+4)
a=m.M
aB=m.ExcPending
if aB==0{aC= *_i32(a,uint32(b)+8)
s=int32(uint32(aC^-1)>>31)
*_i32(a,uint32(l0)+156)=s
*_i32(a,uint32(l0)+120)=s
m.G0=b+32
return aA+(at+(al+(ae+(W+(P+(z+G))))))
}
a:return 0
}
func Fn30447(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,g,h,i,j,k,an,ao,ap,aq,t,u,v,w,x,y int32
var z,A,l,ar,e,B,as,f,P,at,au,Q,av,aw,R,ax int32
var ay,az,aA,aB,C,D,E,F,n,S,o,p,q,G,T,aC int32
var c,H,aD,d,U,aE,aF,V,aG,I,aH,r,W,aI,aJ,J int32
var X,aK,aL,aM,K,aN,Y,aO,aP,Z,aQ,aR,aS,aT,aU,aV int32
var L,aa,ab,ac,ad,ae,af,ag,ah,ai,aW,aj,ak,aX,aY,al int32
var aZ,s,a0,N,a1,am,a2,a3,a4,a5,a6,O int32
if 0<l4{b= *_i32(a,uint32(l0)+324)
g= *_i32(a,uint32(l0)+456)
h= *_i32(a,uint32(g)+32)
i= *_i32(a,uint32(g)+28)
j= *_i32(a,uint32(g)+24)
k= *_i32(a,uint32(g)+20)
an= *_i32(a,uint32(l1)+8)
ao= *_i32(a,uint32(l1)+4)
ap= *_i32(a,uint32(l1))
aq= *_i32(a,uint32(l0)+112)
t=l2
u=l3
v=l4
w=aq
for{x=t<<2
y= *_i32(a,uint32(an+x))
z= *_i32(a,uint32(x+ao))
A= *_i32(a,uint32(x+ap))
l= *_i32(a,uint32(u))
if l&3!=0{ar=int32(*_i16(a,uint32(A)))
e=1
B=ar<<(uint(e)%32)
as=int32(*_i16(a,uint32(y)))
f=2
P=as<<(uint(f)%32)
at= *_i32(a,uint32(i+P))
au=int32(*_i16(a,uint32(z)))
Q=au<<(uint(f)%32)
av= *_i32(a,uint32(h+Q))
aw=int32(*_u16(a,uint32(B+(b+(at+av)>>16<<(uint(e)%32)))))
R=3
ax= *_i32(a,uint32(k+P))
ay=int32(*_u16(a,uint32(b+ax<<(uint(e)%32)+B)))
az= *_i32(a,uint32(Q+j))
aA=int32(*_i16(a,uint32(b+az<<(uint(e)%32)+B)))
aB=aw<<(uint(R)%32)&2016|ay<<8&63488|int32(uint32(aA)>>(uint(R)%32))
*_u16(a,uint32(l))=uint16(aB)
C=y+f
D=z+f
E=A+f
F=l+4
n=w-e
}else{C=y
D=z
E=A
F=l
n=w
}
S=int32(uint32(n)>>1)
if S!=0{o=C
p=D
q=E
G=F
T=S
for{aC=int32(*_i16(a,uint32(q)))
c=1
H=aC<<(uint(c)%32)
aD=int32(*_i16(a,uint32(o)))
d=2
U=aD<<(uint(d)%32)
aE= *_i32(a,uint32(i+U))
aF=int32(*_i16(a,uint32(p)))
V=aF<<(uint(d)%32)
aG= *_i32(a,uint32(h+V))
I=16
aH=int32(*_u16(a,uint32(H+(b+(aE+aG)>>(uint(I)%32)<<(uint(c)%32)))))
r=3
W=2016
aI= *_i32(a,uint32(U+k))
aJ=int32(*_u16(a,uint32(b+aI<<(uint(c)%32)+H)))
J=8
X=63488
aK= *_i32(a,uint32(j+V))
aL=int32(*_i16(a,uint32(b+aK<<(uint(c)%32)+H)))
aM=int32(*_i16(a,uint32(q+d)))
K=aM<<(uint(c)%32)
aN=int32(*_i16(a,uint32(o+d)))
Y=aN<<(uint(d)%32)
aO= *_i32(a,uint32(i+Y))
aP=int32(*_i16(a,uint32(p+d)))
Z=aP<<(uint(d)%32)
aQ= *_i32(a,uint32(h+Z))
aR=int32(*_u16(a,uint32(K+(b+(aO+aQ)>>(uint(I)%32)<<(uint(c)%32)))))
aS= *_i32(a,uint32(Y+k))
aT=int32(*_u16(a,uint32(b+aS<<(uint(c)%32)+K)))
aU= *_i32(a,uint32(j+Z))
aV=int32(*_i16(a,uint32(b+aU<<(uint(c)%32)+K)))
*_i32(a,uint32(G))=aH<<(uint(r)%32)&W|aJ<<(uint(J)%32)&X|int32(uint32(aL)>>(uint(r)%32))|(aR<<(uint(r)%32)&W|aT<<(uint(J)%32)&X|int32(uint32(aV)>>(uint(r)%32)))<<(uint(I)%32)
L=4
aa=o+L
ab=p+L
ac=q+L
ad=G+J
ae=T-c
if ae!=0{o=aa
p=ab
q=ac
G=ad
T=ae
continue
}
break
break
}
af=aa
ag=ab
ah=ac
ai=ad
}else{af=C
ag=D
ah=E
ai=F
}
if n&1!=0{aW=int32(*_i16(a,uint32(af)))
aj=2
ak=aW<<(uint(aj)%32)
aX= *_i32(a,uint32(i+ak))
aY=int32(*_i16(a,uint32(ag)))
al=aY<<(uint(aj)%32)
aZ= *_i32(a,uint32(h+al))
s=1
a0=int32(*_i16(a,uint32(ah)))
N=a0<<(uint(s)%32)
a1=int32(*_u16(a,uint32(b+(aX+aZ)>>16<<(uint(s)%32)+N)))
am=3
a2= *_i32(a,uint32(ak+k))
a3=int32(*_u16(a,uint32(b+a2<<(uint(s)%32)+N)))
a4= *_i32(a,uint32(al+j))
a5=int32(*_i16(a,uint32(b+a4<<(uint(s)%32)+N)))
a6=a1<<(uint(am)%32)&2016|a3<<8&63488|int32(uint32(a5)>>(uint(am)%32))
*_u16(a,uint32(ai))=uint16(a6)
}else{}
O=1
if uint32(O)<uint32(v){t=t+O
u=u+4
v=v-O
w=n
continue
}
break
break
}
}else{}
return
}
func Fn30552(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var C,ao,D,ap,E,aq,F,G,H,r,s,e,i,I,J,K int32
var L,N,O,j,k,l,t,u,P,ar,f,Q,as,at,R,au int32
var av,b,d,aw,n,v,ax,o,ay,p,az,q,S,T,w,aA int32
var U,aB,aC,V,W,c,x,aD,aE,aF,y,aG,aH,aI,X,Y int32
var z,Z,aa,ab,aJ,ac,ad,g,h,ae,af,ag,aK,ah,ai,aL int32
var aM,aj,aN,aO,aP,ak,A,aQ,al,aR,am,aS,an,B,aT,aU int32
var aV int32
C=l2<<2
ao= *_i32(a,uint32(l1)+8)
D= *_i32(a,uint32(C+ao))
ap= *_i32(a,uint32(l1)+4)
E= *_i32(a,uint32(ap+C))
aq= *_i32(a,uint32(l1))
F=aq+l2<<3
G= *_i32(a,uint32(F)+4)
H= *_i32(a,uint32(F))
r= *_i32(a,uint32(l3)+4)
s= *_i32(a,uint32(l3))
e= *_i32(a,uint32(l0)+324)
i= *_i32(a,uint32(l0)+452)
I= *_i32(a,uint32(i)+52)
J= *_i32(a,uint32(i)+48)
K= *_i32(a,uint32(i)+44)
L= *_i32(a,uint32(i)+40)
N= *_i32(a,uint32(l0)+112)
O=int32(uint32(N)>>1)
if O!=0{j=0
k=G
l=H
t=D
u=E
P=O
for{ar=int32(*_u8(a,uint32(u)))
f=2
Q=ar<<(uint(f)%32)
as= *_i32(a,uint32(K+Q))
at=int32(*_u8(a,uint32(t)))
R=at<<(uint(f)%32)
au= *_i32(a,uint32(J+R))
av= *_i32(a,uint32(Q+I))
b=j+s
d=1
aw= *_i32(a,uint32(R+L))
n=e+aw
v=int32(*_u8(a,uint32(l)))
ax=int32(*_u8(a,uint32(n+v)))
*_u8(a,uint32(b+d))=uint8(ax)
o=e+(au+av)>>16
ay=int32(*_u8(a,uint32(v+o)))
*_u8(a,uint32(b+f))=uint8(ay)
p=as+e
az=int32(*_u8(a,uint32(v+p)))
q=255
*_u8(a,uint32(b))=uint8(q)
S=3
*_u8(a,uint32(b+S))=uint8(az)
T=5
w=int32(*_u8(a,uint32(l+d)))
aA=int32(*_u8(a,uint32(n+w)))
*_u8(a,uint32(b+T))=uint8(aA)
U=6
aB=int32(*_u8(a,uint32(w+o)))
*_u8(a,uint32(b+U))=uint8(aB)
aC=int32(*_u8(a,uint32(w+p)))
V=4
*_u8(a,uint32(b+V))=uint8(q)
W=7
*_u8(a,uint32(b+W))=uint8(aC)
c=j+r
x=int32(*_u8(a,uint32(k)))
aD=int32(*_u8(a,uint32(n+x)))
*_u8(a,uint32(c+d))=uint8(aD)
aE=int32(*_u8(a,uint32(x+o)))
*_u8(a,uint32(c+f))=uint8(aE)
aF=int32(*_u8(a,uint32(x+p)))
*_u8(a,uint32(c))=uint8(q)
*_u8(a,uint32(c+S))=uint8(aF)
y=int32(*_u8(a,uint32(k+d)))
aG=int32(*_u8(a,uint32(n+y)))
*_u8(a,uint32(c+T))=uint8(aG)
aH=int32(*_u8(a,uint32(y+o)))
*_u8(a,uint32(c+U))=uint8(aH)
aI=int32(*_u8(a,uint32(y+p)))
*_u8(a,uint32(c+V))=uint8(q)
*_u8(a,uint32(c+W))=uint8(aI)
X=k+f
Y=l+f
z=j+8
Z=t+d
aa=u+d
ab=P-d
if ab!=0{j=z
k=X
l=Y
t=Z
u=aa
P=ab
continue
}
break
break
}
aJ= *_i32(a,uint32(l0)+112)
ac=X
ad=Y
g=z+r
h=z+s
ae=Z
af=aa
ag=aJ
}else{ac=G
ad=H
g=r
h=s
ae=D
af=E
ag=N
}
if ag&1!=0{aK=int32(*_u8(a,uint32(af)))
ah=2
ai=aK<<(uint(ah)%32)
aL= *_i32(a,uint32(K+ai))
aM=int32(*_u8(a,uint32(ae)))
aj=aM<<(uint(ah)%32)
aN= *_i32(a,uint32(J+aj))
aO= *_i32(a,uint32(ai+I))
aP= *_i32(a,uint32(aj+L))
ak=e+aP
A=int32(*_u8(a,uint32(ad)))
aQ=int32(*_u8(a,uint32(ak+A)))
*_u8(a,uint32(h)+1)=uint8(aQ)
al=e+(aO+aN)>>16
aR=int32(*_u8(a,uint32(A+al)))
*_u8(a,uint32(h)+2)=uint8(aR)
am=aL+e
aS=int32(*_u8(a,uint32(A+am)))
an=255
*_u8(a,uint32(h))=uint8(an)
*_u8(a,uint32(h)+3)=uint8(aS)
B=int32(*_u8(a,uint32(ac)))
aT=int32(*_u8(a,uint32(ak+B)))
*_u8(a,uint32(g)+1)=uint8(aT)
aU=int32(*_u8(a,uint32(B+al)))
*_u8(a,uint32(g)+2)=uint8(aU)
aV=int32(*_u8(a,uint32(B+am)))
*_u8(a,uint32(g))=uint8(an)
*_u8(a,uint32(g)+3)=uint8(aV)
}else{}
return
}
func Fn30605(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,q,n,aN,aO,J,h,b,e,K,l,r,s,L,N,aP int32
var t,u,f,v,O,P,Q,w,R,c,S,x,T,U,y,i int32
var V,W,X,Y,Z,z,A,aQ,aR,aa,ab,ac,ad,ae,af,ag int32
var j,ah,k,ai,o,aS,aT,aj,aU,aV,ak,aW,aX,al,aY,aZ int32
var am,an,ao,ap,a0,aq,ar,B,C,as,at,a1,D,E,g,F int32
var au,av,aw,G,ax,d,ay,H,az,aA,I,aB,aC,a2,aD,aE int32
var aF,aG,aH,aI,aJ,aK,a3,a4,aL,aM int32
p=0
q= *_i32(a,uint32(l0)+312)
if q<=p{goto a
}
n= *_i32(a,uint32(l3))
aN= *_i32(a,uint32(l0)+452)
aO= *_i32(a,uint32(l1)+4)
J=aN+aO
h=int32(*_u8(a,uint32(J+174)))
b=h-1
e=int32(*_u8(a,uint32(J+164)))
if e!=0{goto e
}
if 2<=uint32(h){goto f
}
a4= *_i32(a,uint32(l0)+112)
aL=0
g:if a4!=0{goto b
}
aM=aL+h
if aM<q{aL=aM
goto g
}
a:return
b:goto b
e:if 2<=uint32(h){goto h
}
aq=e&7
ar= *_i32(a,uint32(l0)+112)
B=0
C=p
i:if ar!=0{goto j
}
k:aB=C+h
if aB<q{B=B+1
C=aB
goto i
}
goto a
h:K=e&7
l=p
r=0
l:s= *_i32(a,uint32(l0)+112)
if s!=0{goto m
}
n:if b<=0{goto c
}
i=s<<1
V=2
W=n+l<<(uint(V)%32)
X=n+(l+1)<<(uint(V)%32)
Y=b&3
if Y==0{goto o
}
Z=Y
z=X
A=W
p:if i!=0{goto q
}
r:aa=4
ab=z+aa
ac=A+aa
ad=Z-1
if ad!=0{Z=ad
z=ab
A=ac
goto p
}
ae=b& -4
af=ab
ag=ac
s:if uint32(b)<4{goto c
}
j=af
ah=ae+4
k=ag
t:ai=0
o=base.B2i32(i==ai)
if o==ai{goto u
}
v:if o==0{goto w
}
x:if o==0{goto y
}
z:if o==0{goto A
}
B:am=16
an=4
ao=ah-an
if an<ao{j=j+am
ah=ao
k=k+am
goto t
}
c:ap=l+h
a0= *_i32(a,uint32(l0)+312)
if ap<a0{l=ap
r=r+1
goto l
}
goto a
m:L=2
N= *_i32(a,uint32(n+l<<(uint(L)%32)))
aP= *_i32(a,uint32(l2+r<<(uint(L)%32)))
t=N
u=aP
C:f=int32(*_u16(a,uint32(u)))
if K!=0{goto D
}
w=t
R=e
E:if base.B2i32(uint32(e)<8)==0{goto F
}
y=w
G:if uint32(y)<uint32(N+s<<1){t=y
u=u+2
goto C
}
goto n
D:v=t
O=K
H: *_u16(a,uint32(v))=uint16(f)
P=v+2
Q=O-1
if Q!=0{v=P
O=Q
goto H
}
w=P
R=e&248
goto E
F:c=w
S=R+8
I: *_u16(a,uint32(c))=uint16(f)
*_u16(a,uint32(c+14))=uint16(f)
*_u16(a,uint32(c+12))=uint16(f)
*_u16(a,uint32(c+10))=uint16(f)
x=8
*_u16(a,uint32(c+x))=uint16(f)
*_u16(a,uint32(c+6))=uint16(f)
*_u16(a,uint32(c+4))=uint16(f)
*_u16(a,uint32(c+2))=uint16(f)
T=c+16
U=S-x
if x<U{c=T
S=U
goto I
}
y=T
goto G
o:ae=b
af=X
ag=W
goto s
q:aQ= *_i32(a,uint32(z))
aR= *_i32(a,uint32(A))
base.MemoryCopy(m,aQ,aR,i)
goto r
u:aS= *_i32(a,uint32(j))
aT= *_i32(a,uint32(k))
base.MemoryCopy(m,aS,aT,i)
goto v
w:aj=4
aU= *_i32(a,uint32(j+aj))
aV= *_i32(a,uint32(k+aj))
base.MemoryCopy(m,aU,aV,i)
goto x
y:ak=8
aW= *_i32(a,uint32(j+ak))
aX= *_i32(a,uint32(k+ak))
base.MemoryCopy(m,aW,aX,i)
goto z
A:al=12
aY= *_i32(a,uint32(j+al))
aZ= *_i32(a,uint32(k+al))
base.MemoryCopy(m,aY,aZ,i)
goto B
j:as=2
at= *_i32(a,uint32(n+C<<(uint(as)%32)))
a1= *_i32(a,uint32(l2+B<<(uint(as)%32)))
D=at
E=a1
J:g=int32(*_u16(a,uint32(E)))
if aq!=0{goto K
}
G=D
ax=e
L:if base.B2i32(uint32(e)<8)==0{goto M
}
I=G
N:if uint32(I)<uint32(at+ar<<1){D=I
E=E+2
goto J
}
goto k
K:F=D
au=aq
O: *_u16(a,uint32(F))=uint16(g)
av=F+2
aw=au-1
if aw!=0{F=av
au=aw
goto O
}
G=av
ax=e&248
goto L
M:d=G
ay=ax+8
P: *_u16(a,uint32(d))=uint16(g)
*_u16(a,uint32(d+14))=uint16(g)
*_u16(a,uint32(d+12))=uint16(g)
*_u16(a,uint32(d+10))=uint16(g)
H=8
*_u16(a,uint32(d+H))=uint16(g)
*_u16(a,uint32(d+6))=uint16(g)
*_u16(a,uint32(d+4))=uint16(g)
*_u16(a,uint32(d+2))=uint16(g)
az=d+16
aA=ay-H
if H<aA{d=az
ay=aA
goto P
}
I=az
goto N
f:aC=0
Q:a2= *_i32(a,uint32(l0)+112)
if a2!=0{goto b
}
if b<=0{goto d
}
aD=b&3
if aD==0{goto R
}
aE=aD
S:aF=aE-1
if aF!=0{aE=aF
goto S
}
aG=b& -4
T:if uint32(b)<4{goto d
}
aH=aG+4
U:aI=4
aJ=aH-aI
if aI<aJ{aH=aJ
goto U
}
d:aK=aC+h
a3= *_i32(a,uint32(l0)+312)
if aK<a3{aC=aK
goto Q
}
goto a
R:aG=b
goto T
}
func Fn30790(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,P,Q,R,j,S,k,s,t,u,T,U,v,V,W,X int32
var Y,w,h,f,Z,b,aa,x,d,g,ab,c,ac,e,l,y int32
var z,A,ad,ae,af,ag,ah,n,ai,B,o,C,D,p,E,aj int32
var F,G,ak,al,H,i,I,am,q,J,K,an,ao,L,ap,aq int32
var r,ar,N,as,at,au,av,aw,ax int32
O=m.G0
P=m.G4
if O-P<65536{goto j
}
Q=m.G0
m.G0=Q-32
if l0==0{goto k
}
if l1==0{goto d
}
R= *_i32(a,uint32(l1)+16)
if 131087<R{goto b
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto f
}
S= *_i32(a,uint32(l1)+8)
k=l0+20
s=j
l:t= *_i32(a,uint32(k))
u= *_i32(a,uint32(t))
T= *_i32(a,uint32(u)+8)
U=Fn37990(m,T,S)
a=m.M
if U!=0{goto m
}
V= *_i32(a,uint32(l1)+12)
W= *_i32(a,uint32(u)+12)
if V<=W{goto b
}
Fn30791(m,l0,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+16)
w=Y
n:if uint32(w)<=31{goto f
}
b:ax=m.G0
m.G0=ax+32
return
j:base.Wasm_trap_unreachable()
for{}
k:goto b
d:goto b
f:h= *_i32(a,uint32(l1)+4)
if h<=0{goto d
}
f= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(f)+4)
b=m.T0[Z].(func(*base.Module,int32,int32)int32)(m,f,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if b==0{goto b
}
if h!=0{goto o
}
p: *_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=l1
x= *_i32(a,uint32(l1))
if x&2!=0{goto q
}
q=x
J=l1
r:if q&4!=0{goto s
}
t:if q&1!=0{goto u
}
v:K= *_i32(a,uint32(l1)+24)
if K!=0{goto w
}
g:L= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=L+1
*_i32(a,uint32(l0+L<<2)+20)=b
goto b
m:v=s-1
if v!=0{k=k+4
s=v
goto l
}
w=j
goto n
a:return
o:base.MemoryFill(m,b,int32(0),h)
goto p
h:ap= *_i32(a,uint32(b))
aq=int32(*_u8(a,uint32(ap)))
if aq&2==0{goto c
}
r= *_i32(a,uint32(b)+12)
if r==0{goto c
}
ar= *_i32(a,uint32(r)+36)
if ar!=1869968492{goto c
}
N= *_i32(a,uint32(b)+52)
if N==0{goto c
}
as= *_i32(a,uint32(r)+56)
at= *_i32(a,uint32(as)+20)
m.T0[at].(func(*base.Module,int32))(m,N)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c:av= *_i32(a,uint32(f)+8)
m.T0[av].(func(*base.Module,int32,int32))(m,f,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto d
q:d= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(d))
ab= *_i32(a,uint32(g)+4)
c=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,g,12)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if c==0{i=64
goto e
}
e= *_i32(a,uint32(b))
*_i32(a,uint32(b)+12)=e
l= *_i32(a,uint32(e)+36)
*_i32(a,uint32(b)+16)=l
y= *_i32(a,uint32(e)+56)
if y==0{n=l
goto i
}
z= *_i32(a,uint32(y)+4)
if z==0{n=l
goto i
}
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,g,b+52)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if A!=0{goto x
}
ae= *_i32(a,uint32(e)+40)
*_i32(a,uint32(b)+60)=ae
af= *_i32(a,uint32(e)+56)
ag= *_i32(a,uint32(af)+16)
*_i32(a,uint32(b)+56)=ag
ah= *_i32(a,uint32(e)+36)
n=ah
i:if n==1398163232{goto y
}
z: *_i32(a,uint32(c)+8)=b
B=0
*_i32(a,uint32(c)+4)=B
o= *_i32(a,uint32(d)+152)
*_i32(a,uint32(c))=o
if o==B{goto A
}
*_i32(a,uint32(o)+4)=c
*_i32(a,uint32(d)+152)=c
C= *_i32(a,uint32(d)+148)
if C==0{goto B
}
D=C
C:p=D
D:E= *_i32(a,uint32(p)+8)
aj= *_i32(a,uint32(E)+16)
if aj==1869968492{G=E
goto E
}
F= *_i32(a,uint32(p)+4)
if F!=0{p=F
goto D
}
G=0
E: *_i32(a,uint32(d)+156)=G
i=0
e:if i!=0{goto h
}
I= *_i32(a,uint32(b))
am= *_i32(a,uint32(I))
q=am
J=I
goto r
B:H=0
*_i32(a,uint32(d)+156)=H
i=H
goto e
x:ak= *_i32(a,uint32(g)+8)
m.T0[ak].(func(*base.Module,int32,int32))(m,g,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
i=A
goto e
y:ai= *_i32(a,uint32(e)+40)
*_i32(a,uint32(b)+60)=ai
goto z
A: *_i32(a,uint32(d)+152)=c
*_i32(a,uint32(d)+148)=c
D=c
goto C
s: *_i32(a,uint32(l0)+160)=b
goto t
u: *_i32(a,uint32(b)+12)=J
goto v
w:an=m.T0[K].(func(*base.Module,int32)int32)(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto h
}
goto g
goto g
}
func Fn31327(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var W,d,g,l,E,t,h,X,Y,b,u,F,G,n,Z,aa int32
var ab,ac,v,w,x,o,H,p,I,J,K,L,N,y,z,A int32
var B,q,ad,ae,O,C,P,f,e,af,ag,ah,r,ai,Q,aj int32
var R,ak,S,D,al,T,U,am,an,V,ao,ap,aq,i,j,k int32
var s,ar,as,at,c int32
var au,av,aw int64
W=m.G0
d=W-16
m.G0=d
g= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(g)+932)
E=int32(*_u16(a,uint32(l)+2))
if E==0{goto e
}
t=16
h= *_i32(a,uint32(l)+4)
X=int32(*_u8(a,uint32(h)+2))
Y=int32(*_u8(a,uint32(h)+3))
if uint32(l1)<uint32(X<<8|Y){c=t
goto a
}
b= *_i32(a,uint32(l0)+152)
u= *_i32(a,uint32(g)+100)
F=h+2
G=E-1
n=F+G*12
Z=int32(*_u8(a,uint32(n)))
aa=int32(*_u8(a,uint32(n)+1))
if uint32(Z<<8|aa)<=uint32(l1){goto f
}
g:v=G
w=0
h:x=int32(uint32(v+w)>>1)
o=F+x*12
H=int32(*_u16(a,uint32(o)+2))
p=8
I=H<<(uint(p)%32)|int32(uint32(H)>>(uint(p)%32))
J=65535
K=int32(*_u16(a,uint32(o)))
L=K<<(uint(p)%32)|int32(uint32(K)>>(uint(p)%32))
if uint32(l1)<uint32(L&J){goto i
}
N=base.B2i32(uint32(I&J)<uint32(l1))
j:switch N+1{case 0:goto k
default:case 2:goto l
}
A= *_i32(a,uint32(o)+4)
B= *_i32(a,uint32(o)+8)
*_i32(a,uint32(d)+12)=0
q=8
ad= *_i32(a,uint32(l)+12)
ae= *_i32(a,uint32(l)+8)
O=ad+(ae-h)
C=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(A,q)
if uint32(O)<uint32(C){c=q
goto a
}
P=8
f=int32(uint32((B^base.I32_rotr(B,int32(16)))&-16711936)>>(uint(P)%32))^base.I32_rotr(B,P)
if uint32(O-C)<uint32(f){c=q
goto a
}
e=C+h
if uint32(f)<7{goto m
}
af=int32(*_u8(a,uint32(e)))
if af!=31{goto n
}
ag=int32(*_u8(a,uint32(e)+1))
if ag!=139{goto o
}
ah=int32(*_u8(a,uint32(e)+2))
if ah!=8{goto p
}
r=f+e
ai=int32(*_u8(a,uint32(r-2)))
Q=int32(*_u8(a,uint32(r-1)))
aj=int32(*_u8(a,uint32(r-4)))
R=3
ak=int32(*_u8(a,uint32(r-R)))
S=ai<<16|Q<<24|aj|ak<<8
*_i32(a,uint32(d)+8)=S
if uint32(R)<uint32(Q){c=10
goto a
}
D=Fn30775(m,u,S,d+12)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
T= *_i32(a,uint32(d)+12)
if T!=0{c=T
goto a
}
U=Fn31489(m,u,D,d+8,e,f)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
*_i32(a,uint32(d)+12)=U
if U!=0{goto q
}
V= *_i32(a,uint32(l0)+156)
ao= *_i32(a,uint32(V)+4)
*_i32(a,uint32(V)+4)=ao|2
ap= *_i32(a,uint32(d)+8)
aq= *_i32(a,uint32(l0)+4)
i=ap
j=D
k=aq
b: *_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=j
s= *_i32(a,uint32(k)+88)
ar= *_i32(a,uint32(s)+36)
*_i32(a,uint32(b)+32)=ar
au= *_i64(a,uint32(s)+28)
*_i64(a,uint32(b)+24)=au
av= *_i64(a,uint32(s)+20)
*_i64(a,uint32(b)+16)=av
aw= *_i64(a,uint32(s)+12)
*_i64(a,uint32(b)+8)=aw
*_i64(a,uint32(b)+44)=65536
*_i64(a,uint32(b)+52)=281474976710656
*_i64(a,uint32(b)+60)=0
*_u16(a,uint32(b)+40)=uint16(I)
*_u16(a,uint32(b)+38)=uint16(L)
*_i32(a,uint32(l0)+152)=b
as= *_i32(a,uint32(l0)+4)
at=int32(*_u16(a,uint32(as)+68))
*_u16(a,uint32(b)+36)=uint16(at)
c=0
a:m.G0=d+16
return c
e:c=8
goto a
f:ab=int32(*_u8(a,uint32(n)+3))
ac=int32(*_u8(a,uint32(n)+2))
if uint32(ab|ac<<8)<uint32(l1){c=t
goto a
}
goto g
d:if uint32(z)<=uint32(y){v=y
w=z
goto h
}
c=t
goto a
k:y=x-1
z=w
goto d
l:y=v
z=x+1
goto d
i:N= -1
goto j
m:i=f
j=e
k=g
goto b
n:i=f
j=e
k=g
goto b
o:i=f
j=e
k=g
goto b
p:i=f
j=e
k=g
goto b
c:return 0
q:Fn30730(m,u,D)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
c=8
goto a
}
func Fn31586(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,T,aH,aI,aJ,aK,c,g,z,U,r,A,B,V,aL,aM int32
var d,b,aN,aO,e,aP,aQ,h,W,aR,l,C,s,D,E,aS int32
var X,n,t,F,aT,Y,Z,aa,aU,ab,G,aV,aW,u,aX,aY int32
var aZ,ac,ad,a0,o,H,v,I,J,a1,ae,p,w,K,a2,af int32
var ag,ah,a3,ai,L,a4,a5,N,aj,ak,a6,al,a7,f,am,a8 int32
var a9,an,q,x,ao,ap,aq,O,P,ar,Q,ba,as,at,au,av int32
var i,j,aw,bb,ax,R,S,bc,ay,az,bd,k,be int32
var bf,aA,bg,aB,bh,aC,bi,aD,bj,aE,bk,aF,bl,aG,bm,bn int64
var bo,bp,bq,br,bs,bt,bu,bv int64
y=0
T=1
aH= *_i32(a,uint32(l1))
if aH==y{goto m
}
aI= *_i32(a,uint32(l2))
if aI==0{c=l1
g=T
goto b
}
aJ= *_i32(a,uint32(l2)+8)
aK= *_i32(a,uint32(l1)+8)
if aJ<aK{goto a
}
c=l1
g=0
b:z= *_i32(a,uint32(l0)+20)
if z==0{goto n
}
U= *_i32(a,uint32(c)+8)
r=l0+28
A=y
o:B= *_i32(a,uint32(r+8))
if U<=B{goto p
}
V=A+1
if z!=V{r=r+20
A=V
goto o
}
d=z
c:b= *_i32(a,uint32(l0)+4)
aN=int32(*_u8(a,uint32(b)+12))
if aN==0{goto d
}
aO=int32(*_u8(a,uint32(c)))
if aO&16!=0{goto d
}
e= *_i32(a,uint32(c)+8)
if g==0{goto q
}
ad= *_i32(a,uint32(b)+20)
if ad!=0{goto r
}
s:bj=int64(*_i32(a,uint32(b)+16))
aE=bj*base.I64_extend_i32_s(e)
N=base.I32_wrap_i64(int64(uint64(aE+aE>>63+32768)>>16))
e:aj=N
ak=c
t: *_i32(a,uint32(ak)+12)=aj
d:if d!=0{goto u
}
v:f= *_i32(a,uint32(l0)+20)
if uint32(f)<=uint32(d){goto f
}
am= *_i32(a,uint32(l0+d*20)+40)
if g==0{goto w
}
a9= *_i32(a,uint32(c)+12)
if am<a9{goto a
}
f:an=f+1
if g!=0{goto x
}
q=an
y:if 191<uint32(q){goto a
}
x=f-d
if x==0{goto g
}
ao=1
if x&ao==0{goto z
}
ap=l0+28
aq=20
O=ap+q*aq
P=1
ar=f-P
Q=ap+ar*aq
ba= *_i32(a,uint32(Q)+16)
*_i32(a,uint32(O)+16)=ba
bm= *_i64(a,uint32(Q)+8)
*_i64(a,uint32(O)+8)=bm
bn= *_i64(a,uint32(Q))
*_i64(a,uint32(O))=bn
as=q-P
at=ar
au=x-P
A:if d+ao==f{goto g
}
av=20
i=at*av+l0+8
j=as*av+l0+28
aw=au
B:bb= *_i32(a,uint32(i)+16)
*_i32(a,uint32(j)+16)=bb
bo= *_i64(a,uint32(i)+8)
*_i64(a,uint32(j)+8)=bo
bp= *_i64(a,uint32(i))
*_i64(a,uint32(j))=bp
ax=20
R=j-ax
S=i-ax
bq= *_i64(a,uint32(S))
*_i64(a,uint32(R))=bq
br= *_i64(a,uint32(S)+8)
*_i64(a,uint32(R)+8)=br
bc= *_i32(a,uint32(S)+16)
*_i32(a,uint32(R)+16)=bc
ay=40
az=aw-2
if az!=0{i=i-ay
j=j-ay
aw=az
goto B
}
g:bs= *_i64(a,uint32(c))
bt= *_i64(a,uint32(c)+8)
bd= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l0)+20)=an
k=l0+d*20
*_i32(a,uint32(k)+44)=bd
*_i64(a,uint32(k)+36)=bt
*_i64(a,uint32(k)+28)=bs
if g!=0{goto a
}
be= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(k+64))=be
bu= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(k+56))=bu
bv= *_i64(a,uint32(l2))
*_i64(a,uint32(k+48))=bv
*_i32(a,uint32(l0)+20)=f+2
a:return
m:c=l2
g=T
goto b
n:d=y
goto c
p:if U==B{goto a
}
if g==0{goto C
}
D:aM=int32(*_u8(a,uint32(r)))
if aM&8!=0{goto a
}
d=A
goto c
C:aL= *_i32(a,uint32(l2)+8)
if B<=aL{goto a
}
goto D
q:aP= *_i32(a,uint32(l2)+8)
aQ=base.I32_div_s(aP-e,int32(2))
h=aQ+e
W= *_i32(a,uint32(b)+20)
if W!=0{goto E
}
F:bf=int64(*_i32(a,uint32(b)+16))
aA=bf*base.I64_extend_i32_s(h)
u=base.I32_wrap_i64(int64(uint64(aA+aA>>63+32768)>>16))
h:bi=int64(*_i32(a,uint32(l0)+16))
aX= *_i32(a,uint32(l2)+8)
aY= *_i32(a,uint32(c)+8)
aZ=base.I32_div_s(aX-aY,int32(2))
aD=bi*base.I64_extend_i32_s(aZ)
ac=base.I32_wrap_i64(int64(uint64(aD+aD>>63+32768)>>16))
*_i32(a,uint32(c)+12)=u-ac
aj=u+ac
ak=l2
goto t
G:l= *_i32(a,uint32(b)+24)
C=W-1
if uint32(C)<uint32(l){goto H
}
s=C
I:if uint32(C)<=uint32(l){n=s
goto i
}
D=l*20+b+56
E=l
J:aS= *_i32(a,uint32(D))
if aS<=h{goto K
}
n=E
i:if n!=0{goto L
}
M:Z=0
*_i32(a,uint32(b)+24)=Z
aa= *_i32(a,uint32(b)+36)
if aa<=h{ab=Z
goto j
}
aU= *_i32(a,uint32(b)+40)
bg=int64(*_i32(a,uint32(b)+16))
aB=bg*base.I64_extend_i32_s(h-aa)
u=aU+base.I32_wrap_i64(int64(uint64(aB+aB>>63+32768)>>16))
goto h
E:aR=int32(*_u8(a,uint32(b)+13))
if aR!=0{goto G
}
goto F
H:s=l
goto I
K:X=E+1
if X!=s{D=D+20
E=X
goto J
}
n=s
goto i
j:G=b+ab*20
aV= *_i32(a,uint32(G)+40)
bh=int64(*_i32(a,uint32(G)+44))
aW= *_i32(a,uint32(G)+36)
aC=bh*base.I64_extend_i32_s(h-aW)
u=aV+base.I32_wrap_i64(int64(uint64(aC+aC>>63+32768)>>16))
goto h
N: *_i32(a,uint32(b)+24)=t
ab=t
goto j
L:t=n
F=n*20+b+36
O:aT= *_i32(a,uint32(F))
if aT<=h{goto N
}
Y=t-1
if Y!=0{t=Y
F=F-20
goto O
}
goto M
P:o= *_i32(a,uint32(b)+24)
H=ad-1
if uint32(H)<uint32(o){goto Q
}
v=H
R:if uint32(H)<=uint32(o){p=v
goto k
}
I=o*20+b+56
J=o
S:a1= *_i32(a,uint32(I))
if a1<=e{goto T
}
p=J
k:if p!=0{goto U
}
V:ag=0
*_i32(a,uint32(b)+24)=ag
ah= *_i32(a,uint32(b)+36)
if ah<=e{ai=ag
goto l
}
a3= *_i32(a,uint32(b)+40)
bk=int64(*_i32(a,uint32(b)+16))
aF=bk*base.I64_extend_i32_s(e-ah)
N=a3+base.I32_wrap_i64(int64(uint64(aF+aF>>63+32768)>>16))
goto e
r:a0=int32(*_u8(a,uint32(b)+13))
if a0!=0{goto P
}
goto s
Q:v=o
goto R
T:ae=J+1
if ae!=v{I=I+20
J=ae
goto S
}
p=v
goto k
l:L=b+ai*20
a4= *_i32(a,uint32(L)+40)
bl=int64(*_i32(a,uint32(L)+44))
a5= *_i32(a,uint32(L)+36)
aG=bl*base.I64_extend_i32_s(e-a5)
N=a4+base.I32_wrap_i64(int64(uint64(aG+aG>>63+32768)>>16))
goto e
W: *_i32(a,uint32(b)+24)=w
ai=w
goto l
U:w=p
K=p*20+b+36
X:a2= *_i32(a,uint32(K))
if a2<=e{goto W
}
af=w-1
if af!=0{w=af
K=K-20
goto X
}
goto V
u:a6= *_i32(a,uint32(c)+12)
al=20
a7= *_i32(a,uint32(l0+d*al+al))
if a6<a7{goto a
}
goto v
w:a8= *_i32(a,uint32(l2)+12)
if a8<=am{goto f
}
goto a
x:q=f
goto y
z:as=q
at=f
au=x
goto A
}
func Fn31910(m*base.Module,l0 int32){a:=m.M
var d,b,c,e int32
d=1
*_u8(a,uint32(l0)+2116)=uint8(d)
*_u8(a,uint32(l0)+2114)=uint8(d)
b=2
*_u16(a,uint32(l0)+2052)=uint16(b)
*_u16(a,uint32(l0)+1988)=uint16(b)
*_u16(a,uint32(l0)+1924)=uint16(b)
*_u16(a,uint32(l0)+1860)=uint16(b)
*_u8(a,uint32(l0)+1850)=uint8(d)
*_u16(a,uint32(l0)+1788)=uint16(b)
*_u16(a,uint32(l0)+1724)=uint16(b)
*_u16(a,uint32(l0)+1660)=uint16(b)
*_u16(a,uint32(l0)+1596)=uint16(b)
*_u8(a,uint32(l0)+1586)=uint8(d)
*_u16(a,uint32(l0)+1524)=uint16(b)
*_u16(a,uint32(l0)+1460)=uint16(b)
*_u16(a,uint32(l0)+1396)=uint16(b)
*_u16(a,uint32(l0)+1332)=uint16(b)
*_u8(a,uint32(l0)+1322)=uint8(d)
*_u16(a,uint32(l0)+1260)=uint16(b)
*_u16(a,uint32(l0)+1196)=uint16(b)
*_u16(a,uint32(l0)+1132)=uint16(b)
*_u16(a,uint32(l0)+1068)=uint16(b)
*_u8(a,uint32(l0)+1058)=uint8(d)
*_u16(a,uint32(l0)+996)=uint16(b)
*_u16(a,uint32(l0)+932)=uint16(b)
*_u16(a,uint32(l0)+868)=uint16(b)
*_u16(a,uint32(l0)+804)=uint16(b)
*_u8(a,uint32(l0)+794)=uint8(d)
*_u16(a,uint32(l0)+732)=uint16(b)
*_u16(a,uint32(l0)+668)=uint16(b)
*_u16(a,uint32(l0)+604)=uint16(b)
*_u16(a,uint32(l0)+540)=uint16(b)
*_u8(a,uint32(l0)+530)=uint8(d)
*_u16(a,uint32(l0)+468)=uint16(b)
*_u16(a,uint32(l0)+404)=uint16(b)
*_u16(a,uint32(l0)+340)=uint16(b)
*_u16(a,uint32(l0)+276)=uint16(b)
*_u8(a,uint32(l0)+266)=uint8(d)
*_u16(a,uint32(l0)+204)=uint16(b)
*_u16(a,uint32(l0)+140)=uint16(b)
*_u16(a,uint32(l0)+76)=uint16(b)
*_u16(a,uint32(l0)+12)=uint16(b)
c=26254004
*_i32(a,uint32(l0)+2048)=c
*_i32(a,uint32(l0)+1984)=c
*_i32(a,uint32(l0)+1920)=c
*_i32(a,uint32(l0)+1856)=c
e=25857024
*_i32(a,uint32(l0)+1852)=e
*_i32(a,uint32(l0)+1784)=c
*_i32(a,uint32(l0)+1720)=c
*_i32(a,uint32(l0)+1656)=c
*_i32(a,uint32(l0)+1592)=c
*_i32(a,uint32(l0)+1588)=e
*_i32(a,uint32(l0)+1520)=c
*_i32(a,uint32(l0)+1456)=c
*_i32(a,uint32(l0)+1392)=c
*_i32(a,uint32(l0)+1328)=c
*_i32(a,uint32(l0)+1324)=e
*_i32(a,uint32(l0)+1256)=c
*_i32(a,uint32(l0)+1192)=c
*_i32(a,uint32(l0)+1128)=c
*_i32(a,uint32(l0)+1064)=c
*_i32(a,uint32(l0)+1060)=e
*_i32(a,uint32(l0)+992)=c
*_i32(a,uint32(l0)+928)=c
*_i32(a,uint32(l0)+864)=c
*_i32(a,uint32(l0)+800)=c
*_i32(a,uint32(l0)+796)=e
*_i32(a,uint32(l0)+728)=c
*_i32(a,uint32(l0)+664)=c
*_i32(a,uint32(l0)+600)=c
*_i32(a,uint32(l0)+536)=c
*_i32(a,uint32(l0)+532)=e
*_i32(a,uint32(l0)+464)=c
*_i32(a,uint32(l0)+400)=c
*_i32(a,uint32(l0)+336)=c
*_i32(a,uint32(l0)+272)=c
*_i32(a,uint32(l0)+268)=e
*_i32(a,uint32(l0)+200)=c
*_i32(a,uint32(l0)+136)=c
*_i32(a,uint32(l0)+72)=c
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(l0))=25857168
return
}
func Fn32636(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,c,b,v,e,r,w,x,y,z,q,k,A,B,C,D int32
var E,F,G,H,l,f,I,n,J,K,L,N,O,s,P,Q int32
var R,S,i,T,U,V,W,X,Y,Z,aa,ab,ac,o,g,ad int32
var p,ae,af,ag,ah,ai,aj,ak,al,am,j,an,t,h int32
var d int64
_,_=N,ah
u=m.G0
c=u-48
m.G0=c
b=Fn34278(m,164)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto c
}
d=0
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+28)=d
*_i64(a,uint32(b)+36)=d
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+68)=d
*_i64(a,uint32(b)+76)=d
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+116)=d
*_i64(a,uint32(b)+108)=d
e=25857312
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=25858780
*_i32(a,uint32(b)+24)=e
*_i32(a,uint32(b)+44)=e
*_i32(a,uint32(b)+64)=e
*_i32(a,uint32(b)+84)=e
*_i32(a,uint32(b)+104)=e
*_i64(a,uint32(b)+128)=d
*_i32(a,uint32(b)+124)=e
*_i64(a,uint32(b)+136)=d
*_i64(a,uint32(b)+148)=d
*_i32(a,uint32(b)+144)=e
*_i64(a,uint32(b)+156)=d
*_i32(a,uint32(c)+44)=0
r= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(r))
x= *_i32(a,uint32(w)+36)
y=m.T0[x].(func(*base.Module,int32,int32,int32)int32)(m,r,-8,c+44)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto d
}
*_i64(a,uint32(l0)+252)=34359738371
*_i32(a,uint32(c)+4)=25857312
V=Fn32635(m,l0,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i64(a,uint32(l0)+252)=34359738369
*_i32(a,uint32(c)+20)=V
X=Fn32635(m,l0,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i64(a,uint32(l0)+252)=34359738370
*_i32(a,uint32(c)+12)=X
Z=Fn32635(m,l0,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i64(a,uint32(l0)+252)=34359738368
*_i32(a,uint32(c)+16)=Z
ab=Fn32635(m,l0,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(c)+8)=ab
o=b+104
g=c+4
ad= *_i32(a,uint32(g)+4)
*_i32(a,uint32(o)+4)=ad
p=0
*_i32(a,uint32(g)+4)=p
ae= *_i32(a,uint32(g)+8)
*_i32(a,uint32(o)+8)=ae
*_i32(a,uint32(g)+8)=p
af= *_i32(a,uint32(g)+12)
*_i32(a,uint32(o)+12)=af
*_i32(a,uint32(g)+12)=p
ag= *_i32(a,uint32(g)+16)
*_i32(a,uint32(o)+16)=ag
*_i32(a,uint32(g)+16)=p
ah=Fn32574(m,c+4)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l1))
if 0<aj{goto e
}
j=Fn34278(m,16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if j==0{goto f
}
t=0
*_i32(a,uint32(j)+12)=t
*_i32(a,uint32(j)+8)=t
*_i32(a,uint32(j)+4)=b
*_i32(a,uint32(j))=25858528
h=j
b:m.G0=c+48
return h
a:return 0
c: *_i32(a,uint32(l1))=7
h=0
goto b
d:q= -24
g: *_i32(a,uint32(l0)+252)=3
k= *_i32(a,uint32(q)+uint32(_consts[278]))
*_i32(a,uint32(l0)+256)=k
*_i32(a,uint32(c)+24)=25857312
A=Fn32635(m,l0,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+256)=k
*_i32(a,uint32(l0)+252)=1
*_i32(a,uint32(c)+40)=A
C=Fn32635(m,l0,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+256)=k
*_i32(a,uint32(l0)+252)=2
*_i32(a,uint32(c)+32)=C
E=Fn32635(m,l0,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+256)=k
*_i32(a,uint32(l0)+252)=0
*_i32(a,uint32(c)+36)=E
G=Fn32635(m,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c)+28)=G
l=b+4+k*20
f=c+24
I= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l)+4)=I
n=0
*_i32(a,uint32(f)+4)=n
J= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l)+8)=J
*_i32(a,uint32(f)+8)=n
K= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l)+12)=K
*_i32(a,uint32(f)+12)=n
L= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l)+16)=L
*_i32(a,uint32(f)+16)=n
N=Fn32574(m,c+24)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s=q+4
if s!=0{q=s
goto g
}
P= *_i32(a,uint32(l1))
if 0<P{goto h
}
i=Fn34278(m,16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if i==0{goto i
}
U= *_i32(a,uint32(l0)+248)
*_i32(a,uint32(i)+12)=0
*_i32(a,uint32(i)+8)=U
*_i32(a,uint32(i)+4)=b
*_i32(a,uint32(i))=25858528
h=i
goto b
h:Q= *_i32(a,uint32(b))
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32))(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
h=0
goto b
i:h=0
goto b
e:ak= *_i32(a,uint32(b))
al= *_i32(a,uint32(ak)+4)
m.T0[al].(func(*base.Module,int32))(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
h=0
goto b
f:h=0
goto b
}
func Fn32742(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aV,aW,T,aX,aY,aZ,a0,U,f,y,V,z,a1,W,X,A int32
var Y,B,a2,Z,a3,a4,aa,a5,ab,ac,a6,a7,ad,a8,a9,ae int32
var ba,bb,C,bc,r,bd,be,af,g,ag,ah,ai,bf,aj,bg,bh int32
var bi,ak,al,bj,am,c,D,an,E,bk,ao,ap,h,F,G,aq int32
var ar,bl,bm,bn,as,at,au,bo,bp,bq,br,av,bs,bt,bu,bv int32
var i,s,b,bw,H,aw,j,k,bx,l,ax,I,J,n,K,ay int32
var by,bz,d,az,bA,aA,aB,bB,t,L,aC,aD,N,aE,u,aF int32
var O,v,o,p,aG,bC,bD,aH,aI,aJ,e,aK,bE,aL,aM,bF int32
var w,P,aN,q,aO,aP,x,bG,Q,R,aQ,aR,S,aS,aT,aU int32
_=bx
if l2==0{goto a
}
aV= *_i32(a,uint32(l1)+12)
switch aV{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
default:}
a0= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=a0|64
return
e:b=l0+9
if i<=49{goto w
}
H=i
x:aw=25861908
j=l0+10
k=H+b
bx=base.B2i32(uint32(k)<uint32(j))
if uint32(k)<uint32(j){goto y
}
l=k
z:ax=0
if uint32(k)<uint32(j){goto A
}
I=j
B:if uint32(b)<uint32(I){goto C
}
aE=aw
u=b
aF=b
O=ax
D:if uint32(u)<uint32(l){goto E
}
aN=u
q=O
F:if q!=0{goto G
}
c:return
h:i=f
s=1
goto e
a:return
d:am=9
c= *_i32(a,uint32(l0))
D=l0+am
if 2<=uint32(c){goto H
}
h=D
F=c
G=am
I:aq=int32(*_u8(a,uint32(h)))
ar=F<<2
bl= *_i32(a,uint32(ar)+uint32(_consts[279]))
if aq!=bl{goto J
}
bm=int32(*_u8(a,uint32(ar)+uint32(_consts[280])))
bn=bm-1
*_u8(a,uint32(h))=uint8(bn)
if G<10{goto i
}
as=G-9
if as==0{goto i
}
base.MemoryFill(m,D,int32(9),as)
i:at= *_i32(a,uint32(l0)+4)
au=1
*_i32(a,uint32(l0)+4)=at-au
bo= *_i32(a,uint32(l1)+8)
bp= *_i32(a,uint32(l1))
if at!=bo-bp+au{goto a
}
if F==0{goto j
}
bq= *_i32(a,uint32(l0))
if bq!=1{goto j
}
br=0
*_u8(a,uint32(h))=uint8(br)
K:bu= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bu+1
bv= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=bv|14368
goto a
t:if 0<=l2{goto a
}
goto d
b:U=9
f= *_i32(a,uint32(l0))
y=l0+U
if 2<=uint32(f){goto L
}
A=U
Y=f
B=y
M:a2=int32(*_u8(a,uint32(B)))
Z=Y<<2
a3= *_i32(a,uint32(Z)+uint32(_consts[280]))
if a2!=a3-1{goto h
}
a4= *_i32(a,uint32(Z)+uint32(_consts[279]))
*_u8(a,uint32(B))=uint8(a4)
if A<10{goto k
}
aa=A-9
if aa==0{goto k
}
base.MemoryFill(m,y,int32(0),aa)
k:a5= *_i32(a,uint32(l0)+4)
ab=1
ac=a5+ab
*_i32(a,uint32(l0)+4)=ac
a6= *_i32(a,uint32(l0))
a7= *_i32(a,uint32(l1)+4)
if a6+ac<=a7+ab{goto a
}
ad=int32(*_u8(a,uint32(l0)+8))
a8=int32(*_u8(a,uint32(l0)+9))
if a8!=0{goto f
}
a9= *_i32(a,uint32(l0))
if a9!=1{goto f
}
if ad&112!=0{goto f
}
ae= *_i32(a,uint32(l1)+4)
ba=int32(*_u8(a,uint32(l1)+24))
if ba!=0{goto N
}
C=ae
O:bc= *_i32(a,uint32(l0)+4)
if bc<=C{goto P
}
*_i32(a,uint32(l0)+4)=C
al=1024
Q:bj= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=al|bj
P:return
s:if l2<=5{goto a
}
goto b
u:aZ=int32(*_i8(a,uint32(l0)+8))
if 0<=aZ{goto R
}
if 0<l2{goto b
}
goto a
o:aY=int32(*_i8(a,uint32(l0)+8))
if aY<0{goto S
}
if 0<l2{goto b
}
goto a
p:if 0<l2{goto b
}
goto a
q:if 4<l2{goto b
}
goto a
r:if 5<l2{goto b
}
if l2!=5{goto a
}
aX=int32(*_u8(a,uint32(l0)+9))
if aX&1!=0{goto b
}
goto a
v:aW=int32(*_u8(a,uint32(l0)+9))
T=base.I32_rem_u_s(aW,int32(5))
if base.B2i32(T!=1)&base.B2i32(l2<0)!=0{goto d
}
if l2<=0{goto a
}
if T==0{goto b
}
goto a
S:if l2<0{goto d
}
goto a
R:if l2<0{goto d
}
goto a
L:V=f+8
z=0
T:a1=int32(*_u8(a,uint32(z+y)))
if a1!=9{goto h
}
W=1
X=z+W
if f-1!=X{z=X
goto T
}
A=V
Y=W
B=l0+V
goto M
f:r=ad& -128
bd=0
*_u8(a,uint32(l0)+9)=uint8(bd)
*_i64(a,uint32(l0))=1
be= *_i32(a,uint32(l1)+12)
switch be{case 0:goto U
default:case 5,7:goto g
case 6:goto V
}
l:ak=r|64
W: *_u8(a,uint32(l0)+8)=uint8(ak)
al=2592
goto Q
N:bb= *_i32(a,uint32(l1))
C=ae-bb+1
goto O
g:af=l0+9
g= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=g
if 2<=g{goto X
}
ah=g
ai=af
Y:bf=int32(*_u8(a,uint32(ah<<2)+uint32(_consts[280])))
aj=1
bg=bf-aj
*_u8(a,uint32(ai))=uint8(bg)
bh= *_i32(a,uint32(l1)+4)
bi= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+4)=bh-bi+aj
ak=r
goto W
U:if r&255!=0{goto g
}
goto l
V:if r&255!=0{goto l
}
goto g
X:ag=g-1
if ag!=0{goto Z
}
aa:ah=1
ai=l0+g+8
goto Y
Z:base.MemoryFill(m,af,int32(9),ag)
goto aa
H:an=c+8
E=0
ab:bk=int32(*_u8(a,uint32(E+D)))
if bk!=0{i=c
s= -1
goto e
}
ao=1
ap=E+ao
if c-1!=ap{E=ap
goto ab
}
h=l0+an
F=ao
G=an
goto I
J:i=c
s= -1
goto e
j:av=1
bs=aq-av
*_u8(a,uint32(h))=uint8(bs)
bt= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=bt-av
goto K
w:bw=int32(*_u8(a,uint32(i)+uint32(_consts[281])))
H=bw
goto x
y:l=j
goto z
A:I=k
goto B
C:J=aw
n=b
K=b
ay=ax
ac:by=int32(*_u8(a,uint32(K)))
bz=int32(*_u8(a,uint32(J)))
d=ay+by+s*bz
if uint32(d)<=9{goto ad
}
if 0<=d{goto ae
}
aA=d+100
aB=int32(uint32(int32(uint32(aA)>>1)*26215)>>17)
bB=aB*246+aA
*_u8(a,uint32(n))=uint8(bB)
t=aB-10
m:L=1
aC=J+L
aD=K+L
N=n+L
if uint32(N)<uint32(I){J=aC
n=N
K=aD
ay=t
goto ac
}
aE=aC
u=N
aF=aD
O=t
goto D
ad: *_u8(a,uint32(n))=uint8(d)
t=0
goto m
ae:az=int32(uint32(int32(uint32(d)>>1)*26215)>>17)
bA=az*246+d
*_u8(a,uint32(n))=uint8(bA)
t=az
goto m
E:v=aE
o=u
p=aF
aG=O
af:if uint32(p)<uint32(b+H){goto ag
}
bD=int32(*_u8(a,uint32(v)))
aH=v+1
aI=p
aJ=s*bD
ah:e=aG+aJ
if uint32(e)<=9{goto ai
}
if 0<=e{goto aj
}
aL=e+100
aM=int32(uint32(int32(uint32(aL)>>1)*26215)>>17)
bF=aM*246+aL
*_u8(a,uint32(o))=uint8(bF)
w=aM-10
n:P=o+1
if uint32(P)<uint32(l){v=aH
o=P
p=aI
aG=w
goto af
}
aN=P
q=w
goto F
ag:bC=int32(*_u8(a,uint32(p)))
aH=v
aI=p+1
aJ=bC
goto ah
ai: *_u8(a,uint32(o))=uint8(e)
w=0
goto n
aj:aK=int32(uint32(int32(uint32(e)>>1)*26215)>>17)
bE=aK*246+e
*_u8(a,uint32(o))=uint8(bE)
w=aK
goto n
ak: *_u8(a,uint32(aN))=uint8(q)
goto c
G:if 0<q{goto ak
}
aO=1
if uint32(b)<uint32(l){goto al
}
aS=aO
aT=b
am:aU=aS+(q^ -1)
if aU==0{goto c
}
*_u8(a,uint32(aT))=uint8(aU)
goto c
al:aP=aO
x=b
an:bG=int32(*_u8(a,uint32(x)))
Q=9
R=aP-bG+Q
aQ=base.B2i32(Q<R)
if Q<R{goto ao
}
aR=R
ap: *_u8(a,uint32(x))=uint8(aR)
S=x+1
if uint32(S)<uint32(l){aP=aQ
x=S
goto an
}
aS=aQ
aT=S
goto am
ao:aR=0
goto ap
goto c
}
func Fn32963(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aQ,e,aR,aS,aT,aU,W,aV,b,y,c,aW,X,g,Y,aX int32
var Z,aY,aa,ab,aZ,ac,z,a0,ad,j,A,ae,a1,B,af,ag int32
var ah,C,ai,k,a2,aj,ak,l,h,a3,a4,al,a5,am,an,a6 int32
var a7,n,D,a8,E,F,G,a9,ao,ba,f,H,bb,I,ap,J int32
var aq,ar,o,bc,bd,d,be,K,bf,p,as,at,bg,bh,bi,bj int32
var bk,bl,bm,au,q,r,L,s,bn,N,bo,t,av,aw,O,ax int32
var ay,az,aA,aB,aC,aD,aE,bp,aF,aG,u,P,aH,bq,Q,v int32
var aI,aJ,R,aK,w,br,aL,aM,aN,aO,bs,S,T,aP,bt,i int32
var x,U,bu,bv,bw,bx int32
var V int64
_,_,_,_=a6,bc,bg,bi
aQ=m.G0
e=aQ-80
m.G0=e
*_i32(a,uint32(l0)+104)=l1
*_i32(a,uint32(l0)+76)=0
*_i64(a,uint32(l0)+68)=0
aR=2
*_u16(a,uint32(l0)+8)=uint16(aR)
*_i32(a,uint32(l0)+4)=26254004
aS=Fn34278(m,40)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
V=0
*_i64(a,uint32(l0)+80)=V
*_i64(a,uint32(l0)+88)=V
*_i64(a,uint32(l0)+96)=V
aU=1
*_u8(a,uint32(l0)+122)=uint8(aU)
W=0
*_u16(a,uint32(l0)+120)=uint16(W)
*_i64(a,uint32(l0)+112)=42949672960
*_i32(a,uint32(l0)+108)=aS
aV= *_i32(a,uint32(l4))
if W<aV{goto a
}
b=l2+l3<<6
y=int32(*_u16(a,uint32(b)+4))
if uint32(y)<=31{goto i
}
c=l0+4
aW= *_i32(a,uint32(b)+8)
X=base.I32_extend16_s(y)
if X<0{goto j
}
g=X>>5
k:if g==0{goto c
}
Y=b+6
aX= *_i32(a,uint32(b)+16)
if y&2!=0{goto l
}
Z=aX
m:aY=int32(*_u16(a,uint32(Z)))
if aY!=37{goto c
}
aa=58
ab=0
aZ= *_i32(a,uint32(b)+16)
ac=int32(*_u16(a,uint32(b)+4))
if ac&2!=0{goto n
}
z=aZ
o:a0= *_i32(a,uint32(b)+8)
ad=base.I32_extend16_s(ac)
if ad<0{goto p
}
j=ad>>5
q:if ab<j{goto r
}
A=j
s:ae=0
a1=m.G0
B=a1-16
m.G0=B
*_u16(a,uint32(B)+14)=uint16(aa)
af=j-A
if g<af{goto t
}
ag=af
u:ah=0
if ah<=g{goto v
}
C=ah
w:if C<=0{l=ae
goto d
}
ai=C<<1
k=z+A<<1
x:a2=int32(*_u16(a,uint32(k)))
if aa==a2{goto y
}
aj=2
ak=ai-aj
if ak!=0{ai=ak
k=k+aj
goto x
}
l=ae
d:m.G0=B+16
if l!=0{goto z
}
h= -1
A:if h<=1{goto B
}
a3=int32(*_u8(a,uint32(c)+4))
if a3&1!=0{goto C
}
D:al=0
a5= *_i32(a,uint32(l0)+12)
am=int32(*_i16(a,uint32(l0)+8))
if am<al{goto E
}
an=am>>5
F:a6=Fn35558(m,c,al,an,b,0,h)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
n=h
D=h<<1+2
G:a8= *_i32(a,uint32(b)+8)
E=int32(*_i16(a,uint32(b)+4))
if E<0{goto H
}
F=E>>5
I:if n<F{goto J
}
J=n
K:if J==2147483647{goto L
}
o=0
bc=Fn35518(m,b,o,J,o,o,o)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
M:bl=int32(*_u16(a,uint32(b)+4))
if 31<uint32(bl){goto N
}
O: *_i32(a,uint32(l4))=9
a:m.G0=e+80
return l0
b:return 0
i: *_i32(a,uint32(l4))=9
goto a
N:bm= *_i32(a,uint32(l0)+12)
au=int32(*_i16(a,uint32(l0)+8))
if au<0{goto P
}
q=au>>5
Q:r=q&(q>>31)
L=q-r
s=int32(*_i16(a,uint32(c)+4))
if s&1!=0{aD= -1
goto R
}
bn= *_i32(a,uint32(c)+16)
if s&2!=0{goto S
}
N=bn
T:bo= *_i32(a,uint32(c)+8)
if s<0{goto U
}
t=s>>5
V:if r<t{goto W
}
av=t
X:aw=0
if aw<=r{goto Y
}
O=aw
Z:ax=t-O
if L<ax{goto aa
}
ay=ax
ab:az=0
if az<=L{goto ac
}
aA=az
ad:aB=Fn35764(m,N+O<<1,aA,25867584,2)
a=m.M
if aB!=0{goto ae
}
aC= -1
af:aD=aC
R:aE=0
*_u8(a,uint32(l0)+121)=uint8(base.B2i32(aD!=aE))
bp= *_i32(a,uint32(l0)+12)
aF=int32(*_i16(a,uint32(l0)+8))
if aF<aE{goto ag
}
aG=aF>>5
ah:u=8
P=aG-u
aH=int32(*_u16(a,uint32(c)+4))
if aH&1!=0{goto ai
}
bq= *_i32(a,uint32(c)+8)
Q=base.I32_extend16_s(aH)
if Q<0{goto aj
}
v=Q>>5
ak:if P<v{goto al
}
aI=v
am:aJ=0
if aJ<=P{goto an
}
R=aJ
ao:aK=v-R
if u<aK{goto ap
}
w=aK
aq:br= *_i32(a,uint32(c)+16)
aL=25867600
if u!=w{goto ar
}
aM=1
if w==0{S=aM
goto e
}
if Q&2!=0{goto as
}
aN=br
at:aO=R<<1+aN
if aO==aL{S=aM
goto e
}
bs=Fn35777(m,aO,aL,w)
a=m.M
S=base.B2i32(bs==0)
e:T=S
f: *_i32(a,uint32(e)+4)=25867600
if T==0{goto a
}
aP=0
*_u8(a,uint32(l0)+122)=uint8(aP)
bt= *_i32(a,uint32(l0)+12)
i=int32(*_i16(a,uint32(l0)+8))
if i<aP{goto au
}
x=i>>5
av:U=x-8
if U!=0{goto g
}
if i&1==0{goto g
}
bu=int32(*_u8(a,uint32(c)+4))
if bu&1!=0{goto aw
}
ax:goto a
c: *_i32(a,uint32(e)+12)=25867566
d=e+16
be=8
*_u16(a,uint32(d)+4)=uint16(be)
*_i32(a,uint32(d))=26254004
K= *_i32(a,uint32(e+12))
if K==0{goto ay
}
p=Fn35766(m,K)
a=m.M
as=int32(*_u16(a,uint32(d)+4))
if p<=1023{goto az
}
*_i32(a,uint32(d)+8)=p
at=as| -32
aA: *_i32(a,uint32(d)+16)=K
*_u16(a,uint32(d)+4)=uint16(at)
*_i32(a,uint32(d)+12)=p+1
aB:bg=Fn35515(m,c,d,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
bi=Fn35521(m,d)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
bk= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=bk
goto M
j:g=aW
goto k
l:Z=Y
goto m
n:z=b+6
goto o
p:j=a0
goto q
r:A=ab
goto s
t:ag=g
goto u
v:C=ag
goto w
y:l=k
goto d
z:h=(l-z)>>1
goto A
B: *_i32(a,uint32(l4))=9
goto a
C:a4=2
*_u16(a,uint32(c)+4)=uint16(a4)
goto D
E:an=a5
goto F
H:F=a8
goto I
J:G=n+1
if uint32(G)<uint32(F){goto aC
}
f=65535
aD:H=0
if f<H{I=H
goto h
}
if uint32(f)<=255{goto aE
}
if 27<uint32(f-8206){I=H
goto h
}
I=base.B2i32(uint32(f-8232)<4294967272)
h:ap=I
aF:if ap!=0{n=G
D=D+2
goto G
}
J=G
goto K
aC:a9= *_i32(a,uint32(b)+16)
if E&2!=0{goto aG
}
ao=a9
aH:ba=int32(*_u16(a,uint32(ao+D)))
f=ba
goto aD
aG:ao=Y
goto aH
aE:bb=int32(*_u8(a,uint32(f)+uint32(_consts[282])))
ap=int32(uint32(bb)>>2)&1
goto aF
L:aq=int32(*_u16(a,uint32(b)+4))
if aq&1!=0{goto aI
}
ar=aq&30
aJ: *_u16(a,uint32(b)+4)=uint16(ar)
goto O
aI:ar=2
goto aJ
ay:bf=2
*_u16(a,uint32(d)+4)=uint16(bf)
goto aB
az:at=as&31|p<<5
goto aA
P:q=bm
goto Q
S:N=l0+10
goto T
U:t=bo
goto V
W:av=r
goto X
Y:O=av
goto Z
aa:ay=L
goto ab
ac:aA=ay
goto ad
ae:aC=(aB-N)>>1
goto af
ag:aG=bp
goto ah
ai:T=0
goto f
aj:v=bq
goto ak
al:aI=P
goto am
an:R=aI
goto ao
ap:w=u
goto aq
ar:T=0
goto f
as:aN=l0+10
goto at
g:if uint32(x)<8{goto a
}
if x<=1031{goto aK
}
*_i32(a,uint32(l0)+12)=U
bx=i|65504
*_u16(a,uint32(l0)+8)=uint16(bx)
goto a
au:x=bt
goto av
aw:bv=2
*_u16(a,uint32(c)+4)=uint16(bv)
goto ax
aK:bw=i&31|U<<5
*_u16(a,uint32(l0)+8)=uint16(bw)
goto a
}
func Fn35055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var d,H,ab,ac,ad,ae,I,J,y,af,ag,ah,l,K,L,N int32
var ai,aj,z,j,k,s,t,O,P,u,b,c,v,Q,R,S int32
var A,B,T,p,q,U,g,V,h,C,ak,W,X,al,D,am int32
var E,F,an,w,x,Y,e,n,ao,r,Z,i,f,G,aa,o int32
_=an
d=0
if l0==d{o=d
goto b
}
H=l1>>10
ab= *_i32(a,uint32(l0)+44)
if ab<=H{o=d
goto b
}
ac= *_i32(a,uint32(l0)+60)
ad= *_i32(a,uint32(l0)+52)
ae= *_i32(a,uint32(l0)+40)
I=l0+ae
J=3
y=1
af=int32(*_u16(a,uint32(I+H<<(uint(y)%32))))
ag=int32(*_u16(a,uint32(I+int32(uint32(l1)>>(uint(J)%32))&126+af<<(uint(y)%32))))
ah=int32(*_u16(a,uint32(l0+ad+ag<<(uint(J)%32)+l1&15<<(uint(y)%32))))
l= *_i32(a,uint32(l0+ac+ah<<2))
if l==0{o=d
goto b
}
if uint32(l)<=2031615{goto f
}
if l&536870912!=0{o=d
goto b
}
if base.B2i32(l7==0)&(base.B2i32(uint32(l)<1073741824)&base.B2i32(uint32(l1-63744)<4294960896))&base.B2i32(uint32(l1-1114112)<4294836224)!=0{o=d
goto b
}
G=l
aa=2
g:if G== -2147483647{goto h
}
*_i32(a,uint32(l6))=G
o=aa
b:return o
a:if f!=0{G=i
aa=f
goto g
}
return 0
i:if l8!=0{i=b
f=c
goto a
}
Z=j+k
if 19<Z{i=b
f=c
goto a
}
return-2-Z
f:K=base.B2i32(l7==0)
L=l1-63744
N=l1-1114112
ai= *_i32(a,uint32(l0)+24)
aj= *_i32(a,uint32(l0)+20)
z=l
j=d
k=d
s=d
t=d
j:O=l0+aj+z<<1
P=l0+ai+z<<2
u= *_i32(a,uint32(P))
if u==0{b=s
c=t
goto d
}
if u&536870912!=0{b=s
c=t
goto d
}
if base.B2i32(uint32(u)<1073741824)&(K&(base.B2i32(uint32(L)<4294960896)&base.B2i32(uint32(N)<4294836224)))!=0{b=s
c=t
goto d
}
b=u
c=j+k+2
d:v=int32(*_u16(a,uint32(O)))
if j<l3{goto k
}
if l5<=k{goto i
}
R=1
S=l4+k<<(uint(R)%32)
A=j
B=k+R
l:T=2
p=O+T
q=int32(*_u16(a,uint32(S)))
U=0
if uint32(v)<uint32(T){e=U
n=v
goto c
}
g=U
V=v
h=v
m:if uint32(V)<=4{goto n
}
E=base.I32_div_s(g+h,int32(2))
F=int32(*_u16(a,uint32(p+E<<1)))
an=base.B2i32(uint32(q&65535)<uint32(F))
if uint32(q&65535)<uint32(F){goto o
}
w=h
p:if uint32(q&65535)<uint32(F){goto q
}
x=E
r:Y=w-x
if 1<Y{g=x
V=Y
h=w
goto m
}
e=x
n=w
c:if n<=e{i=b
f=c
goto a
}
if e<0{i=b
f=c
goto a
}
ao=int32(*_u16(a,uint32(p+e<<1)))
if ao!=q&65535{i=b
f=c
goto a
}
r= *_i32(a,uint32(P+4+e<<2))
if uint32(r)<16777216{z=r
j=A
k=B
s=b
t=c
goto j
}
if r&536870912!=0{i=b
f=c
goto a
}
if base.B2i32(uint32(r)<1073741824)&base.B2i32(uint32(L)<4294960896)&K&base.B2i32(uint32(N)<4294836224)!=0{i=b
f=c
goto a
}
i=r
f=A+B+2
goto a
k:Q=1
S=l2+j<<(uint(Q)%32)
A=j+Q
B=k
goto l
n:C=q&65535
ak=int32(*_u16(a,uint32(p+g<<1)))
if uint32(C)<=uint32(ak){e=g
n=h
goto c
}
W=1
X=g+W
al=int32(*_u16(a,uint32(p+X<<(uint(W)%32))))
if uint32(C)<=uint32(al){goto s
}
D=g+2
if h<=D{goto e
}
am=int32(*_u16(a,uint32(p+D<<1)))
if uint32(am)<uint32(C){goto e
}
e=D
n=h
goto c
s:e=X
n=h
goto c
e:e=g+3
n=h
goto c
o:w=E
goto p
q:x=g
goto r
h:return 1
}
func Fn35108(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,o,s,t,i,af,J,ag,K,L,ah,N,O,A,p,b int32
var c,d,e,j,P,Q,R,B,C,S,u,T,U,D,E,V int32
var v,W,F,G,H,I,k,w,x,y,X,Y,g,f,h,q int32
var ai,Z,aa,ab,aj,ak,l,n,r,al,ac,ad,ae int32
z=0
o= *_i32(a,uint32(l0)+4)
s=o+37
t= *_i32(a,uint32(l0)+20)
i= *_i32(a,uint32(l0)+12)
af= *_i32(a,uint32(l0)+24)
J= *_i32(a,uint32(l0)+16)
ag= *_i32(a,uint32(l0)+8)
K=int32(*_i8(a,uint32(o)+36))
if K<=z{goto e
}
if uint32(t)<=uint32(J){goto e
}
L=0
*_u8(a,uint32(o)+36)=uint8(L)
ah= *_i32(a,uint32(o)+44)
*_i32(a,uint32(o)+44)=L
N=ah-1
O=1
i:A=O
p=N
b=ag
c=K
d=J
e=af
j=z
f:if A==0{goto j
}
if 3<uint32(c){goto k
}
if uint32(i)<=uint32(b){w=p
x=b
y=c
goto c
}
Q=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(c+s))=uint8(Q)
R=1
B=b+R
C=int32(int64(Q<<(uint(c<<3)%32))|int64(p))
S=4
u=c+R
if u==S{goto l
}
if uint32(i)<=uint32(B){goto m
}
T=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(u+s))=uint8(T)
U=2
D=b+U
E=int32(int64(T<<(uint(u<<3)%32))|int64(C))
V=4
v=c+U
if v==V{goto n
}
if uint32(i)<=uint32(D){goto o
}
W=int32(*_u8(a,uint32(b)+2))
*_u8(a,uint32(v+s))=uint8(W)
F=3
G=b+F
H=int32(int64(W<<(uint(v<<(uint(F)%32))%32))|int64(E))
I=4
k=c+F
if k==I{goto p
}
if uint32(G)<uint32(i){goto q
}
w=H
x=G
y=k
c:X= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(X)+44)=w+1
*_u8(a,uint32(X)+36)=uint8(y)
l=x
n=d
r=e
b:if uint32(i)<=uint32(l){goto d
}
if uint32(n)<uint32(t){goto d
}
al= *_i32(a,uint32(l1))
if 0<al{goto d
}
*_i32(a,uint32(l1))=15
d: *_i32(a,uint32(l0)+24)=r
*_i32(a,uint32(l0)+8)=l
*_i32(a,uint32(l0)+16)=n
return
e:N=z
O=0
goto i
g:A=0
p=f
b=h
c=q
d=ac
e=ad
j=ae
goto f
j:if uint32(i)<=uint32(b){l=b
n=d
r=e
goto b
}
P=0
if uint32(t)<=uint32(d){l=b
n=d
r=e
goto b
}
A=1
p=P
c=P
goto f
a:if 1114111<uint32(f){goto h
}
if f&2095104==55296{goto h
}
if uint32(f)<=65535{goto r
}
*_i32(a,uint32(e))=j
ai=int32(uint32(f)>>10)-10304
*_u16(a,uint32(d))=uint16(ai)
Z=f&1023| -9216
aa=d+2
if uint32(aa)<uint32(t){goto s
}
*_i32(a,uint32(l1))=15
ab= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(ab)+116)=uint16(Z)
aj=1
*_u8(a,uint32(ab)+65)=uint8(aj)
l=h
n=aa
r=e+4
goto b
k:g=c
f=p
h=b
q=c
goto a
q:Y=int32(*_u8(a,uint32(b)+3))
*_u8(a,uint32(k+s))=uint8(Y)
g=I
f=int32(int64(Y<<(uint(k<<3)%32))|int64(H))
h=b+4
q=k
goto a
l:g=S
f=C
h=B
q=c
goto a
m:w=C
x=B
y=u
goto c
n:g=V
f=E
h=D
q=c
goto a
o:w=E
x=D
y=v
goto c
p:g=I
f=H
h=G
q=k
goto a
h: *_i32(a,uint32(l1))=12
ak= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(ak)+36)=uint8(g)
l=h
n=d
r=e
goto b
r: *_i32(a,uint32(e))=j
*_u16(a,uint32(d))=uint16(f)
ac=d+2
ad=e+4
ae=g+j
goto g
s: *_i32(a,uint32(e)+4)=j
*_u16(a,uint32(d)+2)=uint16(Z)
ac=d+4
ad=e+8
ae=g+j
goto g
}
func Fn35124(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,x,F,G,b,H,I,y,Z,aa,J,K,L,N,z int32
var c,A,d,s,k,i,j,f,t,B,u,C,O,ab,ac,D int32
var P,E,l,v,n,ad,w,g,e,h,Q,R,S,T,ae,U int32
var V,W,af,X,Y,o,p,ag int32
q=0
r= *_i32(a,uint32(l0)+20)
x= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(l0)+16)
G= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(b)+24)
I=int32(*_i8(a,uint32(b)+36))
if I<=q{goto d
}
if uint32(r)<=uint32(F){goto d
}
y=0
*_u8(a,uint32(b)+36)=uint8(y)
Z= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=y
aa= *_i32(a,uint32(b)+48)
J=q
K=aa
L=Z
N=y
k:z=N
c=F
A=J
d=K
s=L
k=G
i=I
e:if z==0{goto l
}
g=c
e=A
m:if uint32(x)<=uint32(e){o=g
p=e
goto a
}
if uint32(r)<=uint32(g){o=g
p=e
goto a
}
h=int32(*_i8(a,uint32(e)))
if 0<=h{goto n
}
Q=255
*_u8(a,uint32(b)+37)=uint8(h)
R=1
if uint32((h+62)&Q)<=50{goto o
}
T=0
p:z=0
c=g
A=e
d=T
s=h&Q
k=e+R
i=R
goto e
d:J=G
K=q
L=q
N=1
goto k
a:if uint32(x)<=uint32(p){goto c
}
if uint32(o)<uint32(r){goto c
}
ag= *_i32(a,uint32(l1))
if 0<ag{goto c
}
*_i32(a,uint32(l1))=15
c: *_i32(a,uint32(l0)+8)=p
*_i32(a,uint32(l0)+16)=o
return
f: *_u8(a,uint32(b)+36)=uint8(Y)
o=c
p=X
goto a
q: *_i32(a,uint32(b)+48)=d
*_i32(a,uint32(b)+44)=f
X=B
Y=t
goto f
g: *_i32(a,uint32(l1))=12
X=n
Y=l
goto f
r:af=1
*_u8(a,uint32(b)+65)=uint8(af)
*_u16(a,uint32(b)+116)=uint16(U)
*_i32(a,uint32(l1))=15
o=V
p=n
goto a
h:z=1
c=W
A=n
s=v
goto e
s:ae=int32(uint32(w)>>10)-10304
*_u16(a,uint32(c))=uint16(ae)
U=w&1023| -9216
V=c+2
if uint32(r)<=uint32(V){goto r
}
*_u16(a,uint32(c)+2)=uint16(U)
W=c+4
goto h
l:if d<=i{goto t
}
j=0
f=s
u:t=j+i
B=j+k
if uint32(x)<=uint32(B){goto q
}
u=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(j+(b+i+37)))=uint8(u)
C=base.I32_extend8_s(u)
O=0
if base.B2i32(base.B2i32(uint32(d)<3)==O)&base.B2i32(uint32(t)<2)==O{D=base.B2i32(C< -64)
goto i
}
if d==3{goto v
}
ac=int32(*_u8(a,uint32(int32(uint32(u)>>4))+uint32(_consts[283])))
D=ac&(int32(1)<<(uint(f&7)%32))
i:if D==0{goto w
}
x:P=f<<6+u
E=j+1
if i-d+E!=0{j=E
f=P
goto u
}
l=d
v=P
n=E+k
j:if d!=l{goto g
}
if base.B2i32(H==26239276)&base.B2i32(3<l)!=0{goto g
}
ad= *_i32(a,uint32(d<<2)+uint32(_consts[284]))
w=v-ad
if 65535<uint32(w){goto s
}
*_u16(a,uint32(c))=uint16(w)
W=c+2
goto h
t:l=i
v=s
n=k
goto j
b:l=t
v=f
n=j+k
goto j
v:ab=int32(*_u8(a,uint32(f&15)+uint32(_consts[285])))
D=ab&(int32(1)<<(uint(int32(uint32(C&224)>>5))%32))
goto i
w:if H!=26239276{goto b
}
if t-1!=0{goto b
}
if f!=237{goto b
}
if-65<C{goto b
}
goto x
n: *_u16(a,uint32(g))=uint16(h)
g=g+2
e=e+1
goto m
o:if 4294967279<uint32(h){goto y
}
S=2
z:T=base.B2i32(4294967263<uint32(h))+S
goto p
y:S=3
goto z
}
func Fn35343(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,P,b,Q,R,o,p,q,x,S,y,T,z,U,V,W int32
var A,f,B,X,Y,C,g,D,Z,E,aa,ab,ac,h,ad,r int32
var i,j,F,ae,af,ag,s,G,e,ah,ai,aj,ak,al,am,an int32
var ao,ap,aq,c,ar,H,as,at,au,t,k,I,av,aw,J,K int32
var ax,L,ay,az,aA,u,l,N,aB,aC,v,O,n,d int32
w=0
if l2<w{goto n
}
b=l2
o:Q= *_i32(a,uint32(l0))
switch Q+1{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto d
case 4,5:goto b
default:n=w
case 7:goto s
}
e:return n
n:P=Fn37997(m,l1)
a=m.M
b=P
goto o
a: *_i32(a,uint32(l0))=d
return 1
f:d= -1
goto a
s:if b<0{goto t
}
L=b
u:if L!=2{goto h
}
ay=int32(*_i8(a,uint32(l1)))
if base.B2i32(uint32((ay&223-65)&255)<26)==0{goto h
}
az=int32(*_u8(a,uint32(l1)+1))
if uint32((az-48)&255)<10{goto f
}
h:if b<0{goto v
}
u=b
w:if 5<uint32(u-3){goto x
}
l=l1
N=u
y:aB=int32(*_i8(a,uint32(l)))
if uint32((aB&223-65)&255)<26{goto i
}
aC=int32(*_u8(a,uint32(l)))
if uint32((aC-48)&255)<=9{goto i
}
return 0
p:if b<0{goto z
}
t=b
A:if 5<uint32(t-3){goto B
}
k=l1
I=t
C:av=int32(*_i8(a,uint32(k)))
if uint32((av&223-65)&255)<26{goto j
}
aw=int32(*_u8(a,uint32(k)))
if uint32((aw-48)&255)<=9{goto j
}
return 0
b:if 0<=b{r=b
i=b
goto k
}
h=Fn37997(m,l1)
a=m.M
if 0<=h{goto D
}
ad=Fn37997(m,l1)
a=m.M
r=h
i=ad
k:if 3<uint32(i-5){goto l
}
j=l1
F=i
E:ae=int32(*_i8(a,uint32(j)))
af=Fn34281(m,ae)
a=m.M
if af==0{goto F
}
G:s=1
G=F-s
if G!=0{j=j+s
F=G
goto E
}
c=s
c:if c!=0{d=4
goto a
}
if b<0{goto H
}
H=b
I:if H!=2{goto J
}
as=int32(*_i8(a,uint32(l1)))
if base.B2i32(uint32((as&223-65)&255)<26)==0{goto K
}
at=int32(*_u8(a,uint32(l1)+1))
if uint32((at-48)&255)<10{goto f
}
n=0
goto e
d:if b<0{goto L
}
C=b
M:switch C-2{case 0:goto N
case 1:goto O
default:goto b
}
r:if b<0{goto P
}
A=b
Q:if A!=4{goto d
}
f=0
R:B=int32(*_i8(a,uint32(l1+f)))
X=base.B2i32(uint32((B&223-65)&255)<26)
if uint32((B&223-65)&255)<26{goto S
}
T:if X==0{goto d
}
d=2
goto a
q:if b<0{goto U
}
o=b
V:if 6<uint32(o-2){goto g
}
p=o-1
q=l1
W:x=int32(*_i8(a,uint32(q)))
S=base.B2i32(uint32((x&223-65)&255)<26)
if uint32((x&223-65)&255)<26{goto X
}
Y:if S==0{goto g
}
if b==4{goto g
}
d=1
goto a
U:R=Fn37997(m,l1)
a=m.M
o=R
goto V
g:if b<0{goto Z
}
z=b
aa:if z!=2{goto ab
}
U=int32(*_i8(a,uint32(l1)))
if base.B2i32(uint32((U&223-65)&255)<26)==0{goto ac
}
V=int32(*_u8(a,uint32(l1)+1))
if 10<=uint32((V-48)&255){n=0
goto e
}
goto f
X:y=1
if p!=0{p=p-y
q=q+y
goto W
}
goto Y
Z:T=Fn37997(m,l1)
a=m.M
z=T
goto aa
ab:return 0
ac:return 0
P:W=Fn37997(m,l1)
a=m.M
A=W
goto Q
S:if f!=3{f=f+1
goto R
}
goto T
O:aa=int32(*_u8(a,uint32(l1)))
if 9<uint32((aa-48)&255){goto b
}
ab=int32(*_u8(a,uint32(l1)+1))
if 9<uint32((ab-48)&255){goto b
}
ac=int32(*_u8(a,uint32(l1)+2))
if 10<=uint32((ac-48)&255){goto b
}
d=3
goto a
N:g=0
ad:D=int32(*_i8(a,uint32(l1+g)))
Z=base.B2i32(uint32((D&223-65)&255)<26)
if uint32((D&223-65)&255)<26{goto ae
}
af:if Z==0{goto b
}
d=3
goto a
L:Y=Fn37997(m,l1)
a=m.M
C=Y
goto M
ae:E=1
if g!=E{g=g+E
goto ad
}
goto af
l:e=0
if r!=4{c=e
goto c
}
ah=int32(*_u8(a,uint32(l1)))
if 9<uint32((ah-48)&255){c=e
goto c
}
ai=int32(*_i8(a,uint32(l1)+1))
aj=Fn34281(m,ai)
a=m.M
if aj==0{goto ag
}
ah:al=int32(*_i8(a,uint32(l1)+2))
am=Fn34281(m,al)
a=m.M
if am==0{goto ai
}
aj:ao=int32(*_i8(a,uint32(l1)+3))
ap=Fn34281(m,ao)
a=m.M
if ap==0{goto ak
}
al:c=1
goto c
D:r=h
i=h
goto k
F:ag=int32(*_u8(a,uint32(j)))
if 9<uint32((ag-48)&255){goto l
}
goto G
ag:ak=int32(*_u8(a,uint32(l1)+1))
if 9<uint32((ak-48)&255){c=e
goto c
}
goto ah
ai:an=int32(*_u8(a,uint32(l1)+2))
if 9<uint32((an-48)&255){c=e
goto c
}
goto aj
ak:aq=int32(*_u8(a,uint32(l1)+3))
if 9<uint32((aq-48)&255){c=e
goto c
}
goto al
H:ar=Fn37997(m,l1)
a=m.M
H=ar
goto I
J:return 0
K:return 0
z:au=Fn37997(m,l1)
a=m.M
t=au
goto A
B:return 0
am:d=6
goto a
j:J=1
K=I-J
if K!=0{k=k+J
I=K
goto C
}
goto am
t:ax=Fn37997(m,l1)
a=m.M
L=ax
goto u
v:aA=Fn37997(m,l1)
a=m.M
u=aA
goto w
x:return 0
m:n=v
goto e
i:v=1
O=N-v
if O!=0{l=l+v
N=O
goto y
}
goto m
goto m
}
func Fn36005(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,c,d,v,l,b,h,w,x,Y,Z,aa,n,y,z int32
var A,B,C,D,e,o,E,F,ab,ac,G,ad,p,H,I,J int32
var K,L,N,k,O,P,Q,R,ae,S,q,af,i,f,r,T int32
var U,V,W,ag,X,s,ah,j,g int32
t=int32(*_u8(a,uint32(l0)))
if t!=0{goto g
}
h:return 0
g:u=int32(*_u8(a,uint32(l1)))
c=l0
d=t
i:if u!=0{goto j
}
k:r=c+1
if base.I32_extend8_s(d)<0{goto l
}
s=r
m:ah=int32(*_u8(a,uint32(s)))
j=s
g=ah
a:if g&255!=0{c=j
d=g
goto i
}
goto h
j:v=c+1
l=d&127
b=l1
h=u
n:if 0<=base.I32_extend8_s(d){e=l
goto b
}
w=int32(*_i8(a,uint32(l)+uint32(_consts[286])))
x=(l-126)&255
if 226<=uint32(x){goto o
}
if 196<=uint32(x){goto e
}
e= -2147483648
b:o=h&127
if base.I32_extend8_s(h)<0{goto p
}
if o==e{goto q
}
q=b+1
r:af=int32(*_u8(a,uint32(q)))
i=q
f=af
c:if f&255!=0{b=i
h=f
goto n
}
goto k
e:aa=int32(*_u8(a,uint32(w)+uint32(_consts[287])))
n=v
y=w-1
z=d&aa
s:A=int32(*_u8(a,uint32(n)))
if A&192!=128{goto t
}
B=A&63|z<<6
C=1
D=y-C
if D!=0{n=n+C
y=D
z=B
goto s
}
e=B
goto b
o:Y=int32(*_u8(a,uint32(v)))
Z=int32(*_u8(a,uint32(d&31)+uint32(_consts[288])))
if Y&Z!=0{goto e
}
e= -2147483648
goto b
t:e= -2147483648
goto b
u:O=int32(*_i8(a,uint32(b)+1))
if-65<O{goto v
}
P=int32(*_i8(a,uint32(b)+2))
if-65<P{goto w
}
Q=int32(*_i8(a,uint32(b)+3))
if-65<Q{goto x
}
R=int32(*_i8(a,uint32(b)+4))
if-65<R{goto y
}
ae=int32(*_i8(a,uint32(b)+5))
if ae< -64{goto z
}
S=b+5
A:q=S
goto r
p:E=int32(*_i8(a,uint32(o)+uint32(_consts[286])))
F=(o-126)&255
if 226<=uint32(F){goto B
}
if 196<=uint32(F){goto f
}
k= -2147483648
d:if k!=e{goto u
}
return c
f:G=1
ad=int32(*_u8(a,uint32(E)+uint32(_consts[287])))
p=b+G
H=h&ad
I=E-G
C:J=int32(*_u8(a,uint32(p)))
if J&192!=128{goto D
}
K=J&63|H<<6
L=1
N=I-L
if N!=0{p=p+L
H=K
I=N
goto C
}
k=K
goto d
B:ab=int32(*_u8(a,uint32(b)+1))
ac=int32(*_u8(a,uint32(h&31)+uint32(_consts[288])))
if ab&ac!=0{goto f
}
k= -2147483648
goto d
D:k= -2147483648
goto d
q:return c
v:i=b+1
f=O
goto c
w:i=b+2
f=P
goto c
x:i=b+3
f=Q
goto c
y:i=b+4
f=R
goto c
z:S=b+6
goto A
l:T=int32(*_i8(a,uint32(r)))
if-65<T{j=r
g=T
goto a
}
U=int32(*_i8(a,uint32(c)+2))
if-65<U{goto E
}
V=int32(*_i8(a,uint32(c)+3))
if-65<V{goto F
}
W=int32(*_i8(a,uint32(c)+4))
if-65<W{goto G
}
ag=int32(*_i8(a,uint32(c)+5))
if ag< -64{goto H
}
X=c+5
I:s=X
goto m
E:j=c+2
g=U
goto a
F:j=c+3
g=V
goto a
G:j=c+4
g=W
goto a
H:X=c+6
goto I
}
func Fn36275(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var af,ag,ah,b,v,ai,w,aj,x,l,h,n,y,e,z,A int32
var B,ak,o,C,al,am,D,an,ao,E,ap,F,G,aq,H,I int32
var p,i,q,J,f,K,L,N,ar,r,O,as,at,P,au,av int32
var Q,aw,R,S,ax,T,U,ay,d,s,j,t,V,g,W,X int32
var az,u,Y,aA,aB,Z,aC,aD,aa,aE,ab,ac,aF,ad,ae,k int32
var c int32
af=m.G0
ag=m.G4
if af-ag<65536{goto e
}
ah=m.G0
b=ah-16
m.G0=b
v=Fn36276(m,l0,0,4296,l1,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if v!=0{c=v
goto b
}
w=Fn36276(m,l0,4296,4299,l1,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if w!=0{c=w
goto b
}
x=0
if l0&1073741824==x{c=x
goto b
}
l=0
f:h=l<<2
n= *_i32(a,uint32(h)+uint32(_consts[289]))
if 0<n{goto g
}
H=n
h:I=l+H+3
if I<261{l=I
goto f
}
p=261
i:i=p<<2
q= *_i32(a,uint32(i)+uint32(_consts[289]))
if 0<q{goto j
}
T=q
k:U=p+T+3
if U<265{p=U
goto i
}
ay=m.G0
d=ay-16
m.G0=d
s=0
l:j=s<<2
t= *_i32(a,uint32(j)+uint32(_consts[290]))
if 0<t{goto m
}
ad=t
n:ae=s+ad+4
if ae<72{s=ae
goto l
}
k=0
c:m.G0=d+16
c=k
b:m.G0=b+16
return c
e:base.Wasm_trap_unreachable()
for{}
a:return 0
g:y=h+27951324
e=0
o:z=2
A= *_i32(a,uint32(y+e<<(uint(z)%32)))
*_i32(a,uint32(b)+12)=A
B=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,A,h+27951312,z,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if B!=0{c=B
goto b
}
if e!=0{goto p
}
q:G=e+1
if G!=n{e=G
goto o
}
aq= *_i32(a,uint32(h)+uint32(_consts[289]))
H=aq
goto h
p:o=y
C=e
r:al= *_i32(a,uint32(o))
*_i32(a,uint32(b)+8)=al
am= *_i32(a,uint32(b)+12)
D=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,am,b+8,1,l2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if D!=0{c=D
goto b
}
ao= *_i32(a,uint32(b)+8)
E=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,ao,b+12,1,l2)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if E!=0{c=E
goto b
}
F=C-1
if F!=0{o=o+4
C=F
goto r
}
goto q
j:J=i+27951324
f=0
s:K=2
L= *_i32(a,uint32(J+f<<(uint(K)%32)))
*_i32(a,uint32(b)+12)=L
N=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,L,i+27951312,K,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if N!=0{c=N
goto b
}
if f!=0{goto t
}
u:S=f+1
if S!=q{f=S
goto s
}
ax= *_i32(a,uint32(i)+uint32(_consts[289]))
T=ax
goto k
t:r=J
O=f
v:as= *_i32(a,uint32(r))
*_i32(a,uint32(b)+8)=as
at= *_i32(a,uint32(b)+12)
P=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,at,b+8,1,l2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if P!=0{c=P
goto b
}
av= *_i32(a,uint32(b)+8)
Q=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,av,b+12,1,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if Q!=0{c=Q
goto b
}
R=O-1
if R!=0{r=r+4
O=R
goto v
}
goto u
m:V=j+27952400
g=0
w:W= *_i32(a,uint32(V+g<<2))
*_i32(a,uint32(d)+12)=W
X=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,W,j+27952384,3,l2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if X!=0{k=X
goto c
}
if g!=0{goto x
}
d:ac=g+1
if ac!=t{g=ac
goto w
}
aF= *_i32(a,uint32(j)+uint32(_consts[290]))
ad=aF
goto n
x:u=V
Y=g
y:aA= *_i32(a,uint32(u))
*_i32(a,uint32(d)+8)=aA
aB= *_i32(a,uint32(d)+12)
Z=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,aB,d+8,1,l2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if Z!=0{k=Z
goto c
}
aD= *_i32(a,uint32(d)+8)
aa=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,aD,d+12,1,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aa!=0{k=aa
goto c
}
ab=Y-1
if ab!=0{u=u+4
Y=ab
goto y
}
goto d
goto d
}
func Fn36966(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af int64
var ag,ah,ai,aj,ak,al,am,an,ao,g,c,h,d,i,b,j int64
var e,ap,k,l,n,o,f,p,aq,q,r,ar,s,t,u,v int64
var w,x,y,z,as,at,A,B,C,D,au,E,F,av,aw,G int64
var H,ax,ay int64
var I,J,K,L,N,O,P int32
Q=int64(*_u8(a,uint32(l1+31)))
R=int64(*_u8(a,uint32(l1+30)))
S=int64(*_u8(a,uint32(l1+29)))
T=int64(*_u8(a,uint32(l1+6)))
U=int64(*_u8(a,uint32(l1+5)))
I=4
V=int64(*_u8(a,uint32(l1+I)))
W=int64(*_u8(a,uint32(l1+9)))
J=8
X=int64(*_u8(a,uint32(l1+J)))
Y=int64(*_u8(a,uint32(l1+7)))
K=12
Z=int64(*_u8(a,uint32(l1+K)))
aa=int64(*_u8(a,uint32(l1+11)))
ab=int64(*_u8(a,uint32(l1+10)))
ac=int64(*_u8(a,uint32(l1+15)))
ad=int64(*_u8(a,uint32(l1+14)))
ae=int64(*_u8(a,uint32(l1+13)))
L=28
af=int64(*_u8(a,uint32(l1+L)))
ag=int64(*_u8(a,uint32(l1+27)))
ah=int64(*_u8(a,uint32(l1+26)))
ai=int64(*_u8(a,uint32(l1+25)))
N=24
aj=int64(*_u8(a,uint32(l1+N)))
ak=int64(*_u8(a,uint32(l1+23)))
al=int64(*_u32(a,uint32(l1)))
am=int64(*_u8(a,uint32(l1+21)))
O=20
an=int64(*_u8(a,uint32(l1+O)))
ao=int64(*_u8(a,uint32(l1+22)))
P=16
g=int64(*_u32(a,uint32(l1+P)))
c=16777216
h=g+c
d=25
i=am<<15|an<<7|ao<<23+int64(uint64(h)>>(uint(d)%64))
b=33554432
j=i+b
e=4227858432
ap=i-j&e
*_u32(a,uint32(l0+N))=uint32(ap)
k=13
l=5
n=21
o=aj<<(uint(k)%64)|ak<<(uint(l)%64)|ai<<(uint(n)%64)
f=26
p=o+c
aq=o+int64(uint64(j)>>(uint(f)%64))-p&1040187392
*_u32(a,uint32(l0+L))=uint32(aq)
q=ag<<12|ah<<4|af<<20+int64(uint64(p)>>(uint(d)%64))
r=q+b
ar=q-r&e
*_u32(a,uint32(l0+32))=uint32(ar)
s=10
t=2
u=18
v=19
w=aa<<11|ab<<3|Z<<(uint(v)%64)
x=w+c
y=ad<<(uint(s)%64)|ae<<(uint(t)%64)|ac<<(uint(u)%64)+int64(uint64(x)>>(uint(d)%64))
z=y+b
as=g-h&4261412864+int64(uint64(z)>>(uint(f)%64))
*_u32(a,uint32(l0+O))=uint32(as)
at=y-z&e
*_u32(a,uint32(l0+P))=uint32(at)
A=U<<14|V<<6|T<<22
B=A+c
C=X<<(uint(k)%64)|Y<<(uint(l)%64)|W<<(uint(n)%64)+int64(uint64(B)>>(uint(d)%64))
D=C+b
au=C-D&e
*_u32(a,uint32(l0+J))=uint32(au)
E=Q<<(uint(u)%64)&33292288|(R<<(uint(s)%64)|S<<(uint(t)%64))
F=E+c
av=E+int64(uint64(r)>>(uint(f)%64))-F&b
*_u32(a,uint32(l0+36))=uint32(av)
aw=int64(uint64(D)>>(uint(f)%64))+w-x&234881024
*_u32(a,uint32(l0+K))=uint32(aw)
G=al+int64(uint64(F)>>(uint(d)%64))*v
H=G+b
ax=A-B&2113929216+int64(uint64(H)>>(uint(f)%64))
*_u32(a,uint32(l0+I))=uint32(ax)
ay=G-H&e
*_u32(a,uint32(l0))=uint32(ay)
return
}
func Fn37294(m*base.Module,l0 int32,l1 int32){a:=m.M
var aA,aB,aC,aD,aE,aF,aG,aH,aI,h,j,aJ,aK,R,aL,aM int32
var B,S,aN,e,q,T,aO,C,D,aP,c,aQ,U,r,aR,aS int32
var E,V,k,aT,aU,b,s,W,F,t,u,G,H,v,aV,X int32
var Y,l,Z,aa,ab,ac,ad,n,aW,w,aX,ae,af,aY,aZ,a0 int32
var a1,a2,a3,d,ag,ah,g,ai,aj,f,I,J,K,a4,ak,al int32
var L,x,am,an,ao,a5,a6,a7,a8,a9,ba,bb,ap,N,y,z int32
var O,P,A,bc,aq,ar,o,as,at,au,av,aw,ax,ay,bd,i int32
var Q,be,az,bf,bg,bh,bi,bj,bk,p,bl,bm,bn,bo,bp,bq int32
var br,bs,bt int32
_,_,_,_,_,_=aZ,a2,a6,a9,bg,bj
aA=m.G0
aB=m.G4
if aA-aB<65536{goto o
}
aC=m.G0
m.G0=aC-32
if uint32(l1-3)<=4294967293{goto p
}
if l1==2{goto q
}
aH=Fn15578(m,9718118)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
h=aH
r:if h==0{goto b
}
j=Fn16150(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l0)+8)
if j!=0{goto s
}
R=1
t:if R!=0{goto u
}
B=0
if l0==B{e=B
goto k
}
S= *_i32(a,uint32(l0)+12)
if S==0{e=B
goto k
}
aN= *_i32(a,uint32(S)+100)
e=aN
k:if e==0{goto v
}
c=Fn37140(m,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if c==0{goto w
}
if e==0{goto d
}
if c==0{goto d
}
*_i32(a,uint32(c)+36)=1
U=0
*_i32(a,uint32(c)+28)=U
r= *_i32(a,uint32(e)+240)
if r==U{goto l
}
aR=int32(*_u8(a,uint32(r)+44))
if aR&2==0{goto l
}
aS= *_i32(a,uint32(r)+32)
*_i32(a,uint32(c)+24)=aS
*_i32(a,uint32(r)+32)=c
d:V=0
k=Fn16163(m,V)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if k==0{p=V
goto e
}
aU=int32(*_u8(a,uint32(j)))
if aU==0{goto m
}
b=j
s=j
x:W=0
if b==W{n=W
goto y
}
F=1
t=b
z:u=int32(*_u8(a,uint32(t)))
if u==0{aa=t
goto A
}
G=t+1
if 0<=base.I32_extend8_s(u){l=G
goto f
}
if u&64==0{l=G
goto f
}
H=u
v=G
B:aV=int32(*_u8(a,uint32(v)))
if aV==0{l=v
goto f
}
X=1
Y=v+X
if H&32!=0{H=H<<(uint(X)%32)
v=Y
goto B
}
l=Y
f:Z=1
if Z<F{F=F-Z
t=l
goto z
}
aa=l
A:ab=aa-b
ac=0
if ac<ab{goto C
}
ad=ac
D:n=ad
y:aW=int32(*_u8(a,uint32(h)))
if aW==0{goto E
}
d=h
F:ag=0
if d!=0{goto G
}
ah=ag
H:if b==0{am=ah
goto I
}
g=int32(*_u8(a,uint32(b)))
ai=base.I32_extend8_s(g)
if 0<=ai{f=1
goto c
}
if ai&64==0{x=ag
goto g
}
if g&32==0{f=2
goto c
}
if g&16==0{f=3
goto c
}
if g&8==0{f=4
goto c
}
if g&4==0{f=5
goto c
}
if g&2==0{f=6
goto c
}
if g&1!=0{goto J
}
aj=7
K:f=aj
c:if d==b{goto h
}
if f<=0{goto h
}
if d==0{x=1
goto g
}
I=f-1
J=d
K=b
L:a4=int32(*_u8(a,uint32(K)))
ak=int32(*_u8(a,uint32(J)))
al=a4-ak
if al!=0{x=al
goto g
}
if I==0{goto h
}
L=1
if ak!=0{I=I-L
J=J+L
K=K+L
goto L
}
h:x=0
g:am=x
I:if am==0{goto M
}
ap=0
if d==ap{ax=ap
goto N
}
N=1
y=d
O:z=int32(*_u8(a,uint32(y)))
if z==0{at=y
goto P
}
O=y+1
if 0<=base.I32_extend8_s(z){o=O
goto i
}
if z&64==0{o=O
goto i
}
P=z
A=O
Q:bc=int32(*_u8(a,uint32(A)))
if bc==0{o=A
goto i
}
aq=1
ar=A+aq
if P&32!=0{P=P<<(uint(aq)%32)
A=ar
goto Q
}
o=ar
i:as=1
if as<N{N=N-as
y=o
goto O
}
at=o
P:au=at-d
av=0
if av<au{goto R
}
aw=av
S:ax=aw
N:ay=ax+d
bd=int32(*_u8(a,uint32(ay)))
if bd!=0{d=ay
goto F
}
i=s
j:Q=b+n
be=int32(*_u8(a,uint32(Q)))
if be!=0{b=Q
s=i
goto x
}
if Q==i{goto m
}
az=Fn15380(m,c,0,8763907,i)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=Fn15399(m,c,az)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(k)+4)
bj=Fn16161(m,bi,az)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
m:p=k
e:bl= *(*int32)(unsafe.Add(a,_consts[206]))
m.T0[bl].(func(*base.Module,int32))(m,j)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *(*int32)(unsafe.Add(a,_consts[206]))
m.T0[bn].(func(*base.Module,int32))(m,h)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if p!=0{goto T
}
bq=Fn16163(m,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn16145(m,l0,bq)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
b:bt=m.G0
m.G0=bt+32
return
o:base.Wasm_trap_unreachable()
for{}
p:Fn16139(m,l0,12)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
q:aE=Fn16150(m,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l0)+8)
if aG==0{h=aE
goto r
}
goto b
s:R=aK
goto t
u:aL= *(*int32)(unsafe.Add(a,_consts[206]))
m.T0[aL].(func(*base.Module,int32))(m,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
v:q=0
if l0==q{C=q
goto n
}
T= *_i32(a,uint32(l0)+12)
if T==0{C=q
goto n
}
aO= *_i32(a,uint32(T)+100)
C=aO
n:D=0
Fn37099(m,C,D,D,9775719,D)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
p=q
goto e
w:p=0
goto e
l:E= *_i32(a,uint32(e)+244)
*_i32(a,uint32(c)+24)=E
if E!=0{goto U
}
V: *_i32(a,uint32(e)+244)=c
goto d
U: *_i32(a,uint32(E)+28)=c
goto V
C:ad=ab
goto D
E:w=b+n
aX=int32(*_u8(a,uint32(w)))
ae=0
*_u8(a,uint32(w))=uint8(ae)
af=Fn15380(m,c,ae,8763907,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn15399(m,c,af)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(k)+4)
a2=Fn16161(m,a1,af)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_u8(a,uint32(w))=uint8(aX)
i=w
goto j
G:ah= -1
goto H
J:aj= -1
goto K
M:if b==s{goto W
}
an=0
*_u8(a,uint32(b))=uint8(an)
ao=Fn15380(m,c,an,8763907,s)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=Fn15399(m,c,ao)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(k)+4)
a9=Fn16161(m,a8,ao)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(b))=uint8(bb)
i=b+n
goto j
W:i=b+n
goto j
R:aw=au
goto S
T:Fn16145(m,l0,p)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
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
