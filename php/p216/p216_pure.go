//go:build !arm64 && !amd64

package p216
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p215"
"unsafe"
)
func Fn247(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,e,d,f,g,n,h,o,p,q,r,s,t,u,v int32
var w,x,y,z,i,A,B,C,D,E,F,j,k,G,H,I int32
var J,K,L,N,c int32
var O,P,Q int64
_,_,_=o,w,A
l=m.G0
b=l-272
m.G0=b
e=b+48
base.MemoryFill(m,e,int32(0),int32(224))
d=l1+20
*_i32(a,uint32(b)+36)=d
f= *(*int32)(unsafe.Add(a,_consts[0]))
if f!=0{goto e
}
g=10236884
f:O=Fn335(m,b+36,b+44,e,b+40,g)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h=base.I32_wrap_i64(O)
*_i32(a,uint32(b)+104)=h
if uint32(h-360000)<=4294247296{goto g
}
s= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+116)=s
t= *_i32(a,uint32(b)+40)
if t==0{goto h
}
if l2==0{goto i
}
*_i32(a,uint32(b)+32)=d
i=0
A=Fn13850(m,l2,i,9521542,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=i
b:m.G0=b+272
return c
e:g=f
goto f
a:return 0
g:if l2!=0{goto j
}
k:q= *_i32(a,uint32(b)+108)
Fn11415(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=0
goto b
j: *_i32(a,uint32(b))=d
o=Fn13850(m,l2,0,9521571,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto k
l:C=int32(*_u8(a,uint32(l0)))
if C!=1{goto d
}
D= *_i32(a,uint32(l0)+4)
if D!=2{goto d
}
E= *_i32(a,uint32(l0)+16)
Fn11415(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d:j=1
*_u8(a,uint32(l0))=uint8(j)
k= *_i32(a,uint32(b)+264)
*_i32(a,uint32(l0)+4)=k
switch k-j{case 0:goto m
case 1:goto n
case 2:goto o
default:}
c:L= *_i32(a,uint32(b)+108)
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=1
goto b
h:u= *_i32(a,uint32(b)+36)
v=int32(*_u8(a,uint32(u)))
if v==0{goto l
}
if l2!=0{goto p
}
q:y= *_i32(a,uint32(b)+108)
Fn11415(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=0
goto b
p: *_i32(a,uint32(b)+16)=d
w=Fn13850(m,l2,0,9521542,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto q
i:c=0
goto b
n:Q=int64(*_i32(a,uint32(b)+104))
*_i64(a,uint32(l0)+8)=Q
H= *_i32(a,uint32(b)+116)
*_i32(a,uint32(l0)+20)=H
I= *_i32(a,uint32(b)+108)
J=Fn11471(m,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+16)=J
goto c
m:P=int64(*_i32(a,uint32(b)+104))
*_i64(a,uint32(l0)+8)=P
goto c
o:G= *_i32(a,uint32(b)+112)
*_i32(a,uint32(l0)+8)=G
goto c
}
func Fn396(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var h,i,c,j,r,k,s,l,n,b,e,t,A,f,u,v int32
var w,o,g,x,p,B,q,C,y,D,E int32
var d,z,F int64
h= *_i32(a,uint32(l0))
i=int32(*_u8(a,uint32(h)))
if 245<uint32((i-58)&255){l=h
n=i
goto b
}
c=h+1
j=i
c:r=j&255
switch r-43{case 0,2:goto d
case 1:goto e
default:}
if r==0{goto f
}
e: *_i32(a,uint32(l0))=c
k=int32(*_u8(a,uint32(c)))
s=c+1
if uint32((k-58)&255)<246{c=s
j=k
goto c
}
l=s-1
n=k
b:b=l+1
e=n
d=1
g:t=e&255
switch t-43{case 0,2:goto h
default:}
if 245<uint32((e-58)&255){goto i
}
f=b
u=e
j:if u&255==0{goto k
}
*_i32(a,uint32(l0))=f
v=int32(*_u8(a,uint32(f)))
w=f+1
if uint32((v-58)&255)<246{f=w
u=v
goto j
}
o=w-1
l:g=1
m:x=g+o
*_i32(a,uint32(l0))=x
p=g+1
B=int32(*_u8(a,uint32(x)))
if 9<uint32((B-48)&255){goto n
}
if uint32(g)<uint32(l1){g=p
goto m
}
n:q=Fn11470(m,1,p)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
y=p-1
if y!=0{goto o
}
p:F=Fn37979(m,q,0,10)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn11415(m,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return d*F
f:return-9999999
d:l=c-1
n=j
goto b
h: *_i32(a,uint32(l0))=b
if t==45{goto q
}
z=d
r:A=int32(*_u8(a,uint32(b)))
b=b+1
e=A
d=z
goto g
q:z=0-d
goto r
k:return d* -9999999
i:o=b-1
goto l
a:return 0
o:base.MemoryCopy(m,q,o,y)
goto p
}
func Fn767(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,i,q,r,j,s,k,t,f,u,v,w,x,y int32
var z,A,B,C,D,E,F,G,c,H,d,e,I,J,g,l int32
var h,K,L,N,O int32
var P,Q,n,R int64
o=m.G0
b=o-96
m.G0=b
*_i32(a,uint32(b)+84)=8749315
*_i64(a,uint32(b)+56)=1
*_i32(a,uint32(b)+52)=0
p= *_i32(a,uint32(l0)+28)
i= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b+44))=b+56
*_i32(a,uint32(b+40))=b+72
*_i32(a,uint32(b+36))=b+84
*_i32(a,uint32(b+32))=b- -64
*_i32(a,uint32(b)+28)=b+76
*_i32(a,uint32(b)+24)=b+88
*_i32(a,uint32(b)+20)=b+80
*_i32(a,uint32(b)+16)=b+92
q=Fn11538(m,p,8786566,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
j=i-72
s=int32(*_u8(a,uint32(j)))
if s==0{goto d
}
f=i-68
u= *_i32(a,uint32(f))
v= *_i32(a,uint32(b)+84)
w= *_i32(a,uint32(b)+92)
x= *_i32(a,uint32(b)+88)
P= *_i64(a,uint32(b)+64)
Q= *_i64(a,uint32(b)+56)
n=Q&2
y=Fn23039(m,u,v,w,x,P,base.I32_wrap_i64(int64(uint64(n)>>1)),b+52)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto e
}
c=Fn11435(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=0
*_i32(a,uint32(c)+4)=d
e= *_i32(a,uint32(b)+52)
*_i32(a,uint32(c))=e
R= *_i64(a,uint32(b)+56)
*_u32(a,uint32(c)+12)=uint32(R)
if e==d{g=d
goto c
}
I= *_i32(a,uint32(e)+16)
if I==0{g=d
goto c
}
J= *_i32(a,uint32(e))
g=J
c: *_i32(a,uint32(c)+8)=g
if n==0{goto f
}
l=9140525
g:h=Fn11205(m,10380212,c,0,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(h)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=L
N=int32(*_u16(a,uint32(h)+80))
O=N|16
*_u16(a,uint32(h)+80)=uint16(O)
b:m.G0=b+96
return
a:return
d:k=0
Fn13876(m,k,9048417,k)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
e:A= *_i32(a,uint32(f))
B=Fn23098(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(f))
E=Fn22924(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b))=E
Fn743(m,j,B,8631369,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:l=9137603
goto g
}
func Fn1053(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var V,b,W,X,Y,Z,v,aa,ab,ac,w,ad,k,l,x,y int32
var z,e,ae,af,A,ag,ah,ai,aj,ak,d,al,am,n,an,o int32
var ao,B,ap,aq,ar,C,as,p,q,D,E,F,f,at,au,av int32
var aw,g,G,ax,ay,az,H,aA,r,s,I,J,K,h,aB,aC int32
var L,aD,aE,aF,aG,N,O,aH,aI,aJ,aK,i,P,aL,aM,aN int32
var Q,aO,t,u,R,S,T,j,aP,aQ,aR,aS,aT,aU,U,c int32
_,_,_=av,aF,aJ
V=m.G0
b=V-32
m.G0=b
W= *_i32(a,uint32(l0)+4)
if W!=0{c=1
goto b
}
X= *_i32(a,uint32(l1)+4)
if X!=0{c=2
goto b
}
Y= *_i32(a,uint32(l1)+16)
if Y==1{c=3
goto b
}
Z= *_i32(a,uint32(l2)+4)
if Z!=0{c=4
goto b
}
v=1
aa= *(*int32)(unsafe.Add(a,_consts[1]))
if l2==aa{e=v
goto c
}
ab= *_i32(a,uint32(l2))
ac= *_i32(a,uint32(l2)+4)
w=ab+ac
if w==0{e=v
goto c
}
ad= *_i32(a,uint32(l2)+8)
k=ad
l=w-1
i:x=int32(*_u8(a,uint32(k)))
y=base.B2i32(x==0)
if x!=0{e=y
goto c
}
z=1
if l!=0{k=k+z
l=l-z
goto i
}
e=y
c:if e!=0{c=5
goto b
}
ae= *(*int32)(unsafe.Add(a,_consts[2]))
af= *_i32(a,uint32(l2)+4)
A=0
ag=Fn1031(m,l2,ae,af,A)
a=m.M
if ag==A{goto j
}
ak= *_i32(a,uint32(l0)+12)
d=1
*_i32(a,uint32(l0)+12)=ak+d
al= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=al+d
am= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=am+d
n= *(*int32)(unsafe.Add(a,_consts[2]))
an= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+12)=an+d
*_i32(a,uint32(b)+28)=l0
*_i32(a,uint32(b)+24)=l1
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+12)=n
o= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(b+16))=o
ao= *_i32(a,uint32(o)+12)
*_i32(a,uint32(o)+12)=ao+d
B=1
ap= *(*int32)(unsafe.Add(a,_consts[1]))
if l1==ap{f=B
goto d
}
aq= *_i32(a,uint32(l1))
ar= *_i32(a,uint32(l1)+4)
C=aq+ar
if C==0{f=B
goto d
}
as= *_i32(a,uint32(l1)+8)
p=as
q=C-1
k:D=int32(*_u8(a,uint32(p)))
E=base.B2i32(D==0)
if D!=0{f=E
goto d
}
F=1
if q!=0{p=p+F
q=q-F
goto k
}
f=E
d:if f==0{goto g
}
l:Fn1045(m,b+28)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn1045(m,b+24)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn1045(m,b+20)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn1045(m,l3)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn1045(m,b+16)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(b)+12)
U=aU
m: *_i32(a,uint32(l3))=U
c=0
b:m.G0=b+32
return c
j:Fn1045(m,l3)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn1043(m,1,l4)
a=m.M
aj=m.ExcPending
if aj==0{U=ai
goto m
}
a:return 0
g:at= *_i32(a,uint32(b)+24)
au= *(*int32)(unsafe.Add(a,_consts[3]))
av=Fn1037(m,at,au,b+24,b+16,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
g= *_i32(a,uint32(b)+16)
G=1
ax= *(*int32)(unsafe.Add(a,_consts[1]))
if g==ax{h=G
goto e
}
ay= *_i32(a,uint32(g))
az= *_i32(a,uint32(g)+4)
H=ay+az
if H==0{h=G
goto e
}
aA= *_i32(a,uint32(g)+8)
r=aA
s=H-1
n:I=int32(*_u8(a,uint32(r)))
J=base.B2i32(I==0)
if I!=0{h=J
goto e
}
K=1
if s!=0{r=r+K
s=s-K
goto n
}
h=J
e:if h==0{goto o
}
h:N= *_i32(a,uint32(b)+28)
O=Fn1054(m,N,N,l4)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn1045(m,b+28)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+28)=O
aJ=Fn1038(m,O,l2,b+28,l4)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
i= *_i32(a,uint32(b)+24)
P=1
aL= *(*int32)(unsafe.Add(a,_consts[1]))
if i==aL{j=P
goto f
}
aM= *_i32(a,uint32(i))
aN= *_i32(a,uint32(i)+4)
Q=aM+aN
if Q==0{j=P
goto f
}
aO= *_i32(a,uint32(i)+8)
t=aO
u=Q-1
p:R=int32(*_u8(a,uint32(t)))
S=base.B2i32(R==0)
if R!=0{j=S
goto f
}
T=1
if u!=0{t=t+T
u=u-T
goto p
}
j=S
f:if j==0{goto g
}
goto l
o:aB= *_i32(a,uint32(b)+12)
aC= *_i32(a,uint32(b)+28)
L=Fn1054(m,aB,aC,l4)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn1045(m,b+12)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+12)=L
aF=Fn1038(m,L,l2,b+12,l4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto h
goto h
}
func Fn1430(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,w,x,b,c,y,z,A,B,C,D,E,F,G,h,H int32
var i,I,e,J,K,L,N,j,d,O,k,f,l,n,o,p int32
var P,Q,R,S,T,U,V,q,W,g,r,s,t,u,X,Y int32
var Z,aa,ab int32
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
b=x-48
m.G0=b
c=0
*_i32(a,uint32(b)+44)=c
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=c
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+24)=c
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+24
*_i32(a,uint32(b+20))=b+36
*_i32(a,uint32(b))=b+32
*_i32(a,uint32(b)+4)=b+44
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+12)=b+40
z=Fn11538(m,y,8543616,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
B= *_i32(a,uint32(b)+44)
if B==0{goto e
}
D= *_i32(a,uint32(b)+36)
E= *_i32(a,uint32(b)+24)
F= *_i32(a,uint32(b)+40)
G= *_i32(a,uint32(b)+28)
h= *_i32(a,uint32(b)+32)
H=Fn38006(m,h,9432372)
a=m.M
if H!=0{goto f
}
e=Fn15461(m,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if e==0{goto g
}
j= *_i32(a,uint32(e)+4)
if j!=0{goto h
}
T= *_i32(a,uint32(b)+32)
U=Fn15578(m,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
q=U
i:Fn15450(m,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g=q
j:r=0
if F!=0{goto k
}
s=r
l:if D!=0{goto m
}
t=0
n:u=Fn15361(m,r,g,s,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[Y].(func(*base.Module,int32))(m,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if u==0{goto o
}
Fn1735(m,u,l1,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:m.G0=b+48
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:Fn11516(m,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
f:i=0
Fn10898(m,i,2,8583696,i)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:K= *_i32(a,uint32(b)+32)
L=Fn15578(m,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=L
goto j
h:d=Fn15578(m,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if d==0{goto c
}
k=int32(*_u8(a,uint32(d)))
if k==0{goto c
}
f=d
l=k
p:if 58==l{goto q
}
n=f+1
o=int32(*_u8(a,uint32(n)))
if o!=0{f=n
l=o
goto p
}
c:p=0
r:if p==0{q=d
goto i
}
Fn1428(m,14,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn15450(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[R].(func(*base.Module,int32))(m,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
q:p=f
goto r
k:s=G
goto l
m:t=E
goto n
o:Fn1428(m,11,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
goto b
}
func Fn1808(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ad,n,o,aH,g,y,aI,z,A,ae,aJ,af,ag,ah,B,C int32
var aK,D,ai,E,F,aj,aL,G,ak,aM,b,p,q,r,aN,d int32
var H,aO,aP,I,J,al,aQ,am,an,ao,K,L,aR,N,ap,s int32
var e,O,aS,aT,aU,P,k,Q,R,S,aV,aW,aq,ar,aX,as int32
var aY,aZ,l,T,h,a0,i,t,a1,j,U,a2,V,W,at,a3 int32
var au,av,aw,X,Y,a4,Z,ax,aa,ab,ay,a5,ac,az,a6,u int32
var aA,f,aB,aC,aD,a7,a8,a9,aE,c,ba,bb,bc,bd,aF,be int32
var bf,aG int32
var v,w,x int64
ad=m.G0
n= *_i32(a,uint32(l0)+24)
o= *(*int32)(unsafe.Add(a,_consts[5]))
aH=m.G0
g=aH-32
v=0
*_i64(a,uint32(g)+24)=v
*_i64(a,uint32(g)+16)=v
*_i64(a,uint32(g)+8)=v
*_i64(a,uint32(g))=v
y=int32(*_u8(a,uint32(o)))
if y==0{goto m
}
aI=int32(*_u8(a,uint32(o)+1))
if aI!=0{goto n
}
F=0
o:aj=F+1
aL=int32(*_u8(a,uint32(l1+F)))
if aL==y{F=aj
goto o
}
G=aj-1
c:ak=G+l1
aM=int32(*_u8(a,uint32(ak)))
if aM==0{u=n
goto a
}
if n==0{u=n
goto a
}
b=ak
p=o
q=n
r=ad
p:aN=m.G0
d=aN-32
m.G0=d
H=int32(*_u8(a,uint32(p)))
if H!=0{goto q
}
r:aP=Fn37989(m,b,base.I32_extend8_s(H))
a=m.M
s=aP
b:m.G0=d+32
e=s-b
if l2!=0{goto s
}
aZ=Fn13251(m,l0,b,e)
a=m.M
l=aZ
T=r
d:h=b+e
if l==0{i=q
goto e
}
a0= *_i32(a,uint32(l))
if a0==0{i=q
goto e
}
*_i32(a,uint32(l))=0
i=q-1
e:t= *(*int32)(unsafe.Add(a,_consts[5]))
a1=m.G0
j=a1-32
x=0
*_i64(a,uint32(j)+24)=x
*_i64(a,uint32(j)+16)=x
*_i64(a,uint32(j)+8)=x
*_i64(a,uint32(j))=x
U=int32(*_u8(a,uint32(t)))
if U==0{goto t
}
a2=int32(*_u8(a,uint32(t)+1))
if a2!=0{goto u
}
ab=0
v:ay=ab+1
a5=int32(*_u8(a,uint32(h+ab)))
if a5==U{ab=ay
goto v
}
ac=ay-1
f:az=ac+h
a6=int32(*_u8(a,uint32(az)))
if a6==0{u=i
goto a
}
if i!=0{b=az
p=t
q=i
r=T
goto p
}
u=i
a:aA= *_i32(a,uint32(l0)+20)
if aA==0{goto g
}
f= *_i32(a,uint32(l0)+16)
aB=aA<<5
aC=32
aD=aB-aC
if aD&aC==0{goto w
}
aE=f
x:if aD==0{goto g
}
c=aE
y:ba=int32(*_u8(a,uint32(c+8)))
if ba==0{goto h
}
bb= *_i32(a,uint32(c))
if bb!=0{goto h
}
bc= *_i32(a,uint32(c+24))
*_i32(a,uint32(c))=bc
h:bd=int32(*_u8(a,uint32(c+40)))
if bd==0{goto i
}
aF=c+32
be= *_i32(a,uint32(aF))
if be!=0{goto i
}
bf= *_i32(a,uint32(c+56))
*_i32(a,uint32(aF))=bf
i:aG=c- -64
if aG!=aB+f{c=aG
goto y
}
g:m.G0=ad
return base.B2i32(u==0)
m:G=0
goto c
n:z=o+1
A=y
z:ae=g+int32(uint32(A)>>3)&28
aJ= *_i32(a,uint32(ae))
af=1
*_i32(a,uint32(ae))=int32(int64(aJ)|int64(af<<(uint(A)%32)))
ag=int32(*_u8(a,uint32(z)))
if ag!=0{z=z+af
A=ag
goto z
}
ah=int32(*_u8(a,uint32(l1)))
if ah==0{E=l1
goto j
}
B=l1
C=ah
A:aK= *_i32(a,uint32(g+int32(uint32(C)>>3)&28))
if int32(uint32(aK)>>(uint(C)%32))&1==0{E=B
goto j
}
D=B+1
ai=int32(*_u8(a,uint32(D)))
if ai!=0{B=D
C=ai
goto A
}
E=D
j:G=E-l1
goto c
B:w=0
*_i64(a,uint32(d)+24)=w
*_i64(a,uint32(d)+16)=w
*_i64(a,uint32(d)+8)=w
*_i64(a,uint32(d))=w
I=p+1
J=H
C:al=d+int32(uint32(J)>>3)&28
aQ= *_i32(a,uint32(al))
am=1
*_i32(a,uint32(al))=int32(int64(aQ)|int64(am<<(uint(J)%32)))
an=int32(*_u8(a,uint32(I)))
if an!=0{I=I+am
J=an
goto C
}
ao=int32(*_u8(a,uint32(b)))
if ao==0{s=b
goto b
}
K=b
L=ao
D:aR= *_i32(a,uint32(d+int32(uint32(L)>>3)&28))
if int32(uint32(aR)>>(uint(L)%32))&1!=0{s=K
goto b
}
N=K+1
ap=int32(*_u8(a,uint32(N)))
if ap!=0{K=N
L=ap
goto D
}
s=N
goto b
q:aO=int32(*_u8(a,uint32(p)+1))
if aO!=0{goto B
}
goto r
s:O=e+1
aS=base.B2i32(uint32(O)<32769)
if aS==0{goto E
}
P=r-(e+16)&-16
m.G0=P
k=P
Q=P
F:if e!=0{goto G
}
H:aX=0
*_u8(a,uint32(k+e))=uint8(aX)
as=Fn13251(m,l0,k,e)
a=m.M
if uint32(O)<32769{l=as
T=Q
goto d
}
Fn11415(m,k)
a=m.M
aY=m.ExcPending
if aY!=0{goto I
}
l=as
T=Q
goto d
E:aT=Fn11462(m,O)
a=m.M
aU=m.ExcPending
if aU==0{k=aT
Q=r
goto F
}
I:return 0
G:R=b
S=k
J:aV=int32(*_u8(a,uint32(R)))
aW=int32(*_u8(a,uint32(aV)+uint32(_consts[6])))
*_u8(a,uint32(S))=uint8(aW)
aq=1
ar=R+aq
if uint32(ar)<uint32(b+e){R=ar
S=S+aq
goto J
}
goto H
t:ac=0
goto f
u:V=t+1
W=U
K:at=j+int32(uint32(W)>>3)&28
a3= *_i32(a,uint32(at))
au=1
*_i32(a,uint32(at))=int32(int64(a3)|int64(au<<(uint(W)%32)))
av=int32(*_u8(a,uint32(V)))
if av!=0{V=V+au
W=av
goto K
}
aw=int32(*_u8(a,uint32(h)))
if aw==0{aa=h
goto k
}
X=h
Y=aw
L:a4= *_i32(a,uint32(j+int32(uint32(Y)>>3)&28))
if int32(uint32(a4)>>(uint(Y)%32))&1==0{aa=X
goto k
}
Z=X+1
ax=int32(*_u8(a,uint32(Z)))
if ax!=0{X=Z
Y=ax
goto L
}
aa=Z
k:ac=aa-h
goto f
w:a7=int32(*_u8(a,uint32(f)+8))
if a7==0{goto l
}
a8= *_i32(a,uint32(f))
if a8!=0{goto l
}
a9= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f))=a9
l:aE=f+32
goto x
}
func Fn2349(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var o,A,t,b,c,B,f,g,C,D,E,u,p,F,d,G int32
var h,H,i,q,j,r,v,w,I,k,x,J,l,s,n,y int32
var z,K,e,L,N int32
o=0
A=m.G0
t=1024
b=A-t
m.G0=b
base.MemoryFill(m,b,o,t)
c= -84
b:B=int32(*_u8(a,uint32(c)+uint32(_consts[7])))
f=2
g=1
*_i32(a,uint32(b+B<<(uint(f)%32)))=g
C=int32(*_u8(a,uint32(c)+uint32(_consts[8])))
*_i32(a,uint32(b+C<<(uint(f)%32)))=g
D=int32(*_u8(a,uint32(c)+uint32(_consts[9])))
*_i32(a,uint32(b+D<<(uint(f)%32)))=g
E=int32(*_u8(a,uint32(c)+uint32(_consts[10])))
*_i32(a,uint32(b+E<<(uint(f)%32)))=g
u=c+4
if u!=0{c=u
goto b
}
p= *_i32(a,uint32(l0))
F= *_i32(a,uint32(p)+16)
d=Fn11462(m,(F+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
*_i64(a,uint32(d))=94489280513
*_i64(a,uint32(d)+8)=0
h=0
H= *_i32(a,uint32(l0))
i= *_i32(a,uint32(H)+16)
if i==h{e=h
goto a
}
q=d+20
if i!=1{goto d
}
n=h
y=o
e:z=int32(*_u8(a,uint32(p+20+y)))
K= *_i32(a,uint32(b+z<<2))
if K==0{e=n
goto a
}
*_u8(a,uint32(n+q))=uint8(z)
e=n+1
a: *_i32(a,uint32(d)+16)=e
L=0
*_u8(a,uint32(e+d)+20)=uint8(L)
Fn13803(m,l0)
a=m.M
N=m.ExcPending
if N==0{*_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=d
m.G0=b+1024
return 0
}
c:return 0
d:j=h
r=o
f:v=r+p
w=int32(*_u8(a,uint32(v+20)))
I= *_i32(a,uint32(b+w<<2))
if I!=0{goto g
}
k=j
h:x=int32(*_u8(a,uint32(v+21)))
J= *_i32(a,uint32(b+x<<2))
if J!=0{goto i
}
l=k
j:s=r+2
if i&-2!=s{j=l
r=s
goto f
}
if i&1==0{e=l
goto a
}
n=l
y=s
goto e
g: *_u8(a,uint32(j+q))=uint8(w)
k=j+1
goto h
i: *_u8(a,uint32(k+q))=uint8(x)
l=k+1
goto j
}
func Fn2378(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,l,c,n,o,p,q,r,s,b,t,u,v,w,x,y int32
var z,A,B,f,g,h,i,C,D,E,j,k,d,F,G int32
_=u
e=0
l=m.G0
c=l-48
m.G0=c
n= *_i32(a,uint32(l0)+28)
o= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(c)+20)=o
*_i32(a,uint32(c)+16)=c+44
*_i32(a,uint32(c)+24)=c+40
*_i32(a,uint32(c)+28)=c+36
p=Fn11538(m,n,8603560,c+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto c
}
r= *_i32(a,uint32(c)+44)
s= *_i32(a,uint32(r))
b= *_i32(a,uint32(s-8))
if b==0{goto f
}
w= *_i32(a,uint32(c)+40)
x= *_i32(a,uint32(c)+36)
if b==0{d=e
goto b
}
y=Fn2415(m,b,9322993,9,w,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{d=e
goto b
}
*_i32(a,uint32(b)+144)=0
A=Fn2408(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{d=e
goto b
}
f=b+148
g:g=int32(*_u8(a,uint32(f)))
if 9<uint32((g-48)&255){goto d
}
h=int32(*_u8(a,uint32(b)+149))
if 9<uint32((h-48)&255){goto d
}
i=int32(*_u8(a,uint32(b)+150))
if 9<uint32((i-48)&255){goto d
}
C=int32(*_u8(a,uint32(b)+151))
if C==32{goto h
}
d:D=Fn2408(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto g
}
d=e
b:if d==0{goto i
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=c+48
return
a:return
f:t= *(*int32)(unsafe.Add(a,_consts[12]))
u=Fn11970(m,t,9048492,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
h:j=g*100+h*10+i-5328
*_i32(a,uint32(b)+144)=j
base.MemoryCopy(m,f,b+152,int32(4092))
k= *_i32(a,uint32(b)+uint32(_consts[13]))
if k!=0{goto j
}
k:d=base.B2i32(j==200)
goto b
j: *_i32(a,uint32(b)+uint32(_consts[13]))=k-4
goto k
i:F=int32(*_u8(a,uint32(b)+148))
if F!=0{goto l
}
e: *_i32(a,uint32(l1)+8)=2
goto c
l: *_i32(a,uint32(c))=b+148
Fn10898(m,0,2,8635152,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto e
goto e
}
func Fn2381(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,l,c,n,o,p,q,r,s,b,t,u,v,w,x,y int32
var z,A,B,f,g,h,i,C,D,E,j,k,d,F,G int32
_=u
e=0
l=m.G0
c=l-48
m.G0=c
n= *_i32(a,uint32(l0)+28)
o= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(c)+20)=o
*_i32(a,uint32(c)+16)=c+44
*_i32(a,uint32(c)+24)=c+40
*_i32(a,uint32(c)+28)=c+36
p=Fn11538(m,n,8603560,c+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto c
}
r= *_i32(a,uint32(c)+44)
s= *_i32(a,uint32(r))
b= *_i32(a,uint32(s-8))
if b==0{goto f
}
w= *_i32(a,uint32(c)+40)
x= *_i32(a,uint32(c)+36)
if b==0{d=e
goto b
}
y=Fn2415(m,b,9312339,3,w,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{d=e
goto b
}
*_i32(a,uint32(b)+144)=0
A=Fn2408(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{d=e
goto b
}
f=b+148
g:g=int32(*_u8(a,uint32(f)))
if 9<uint32((g-48)&255){goto d
}
h=int32(*_u8(a,uint32(b)+149))
if 9<uint32((h-48)&255){goto d
}
i=int32(*_u8(a,uint32(b)+150))
if 9<uint32((i-48)&255){goto d
}
C=int32(*_u8(a,uint32(b)+151))
if C==32{goto h
}
d:D=Fn2408(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto g
}
d=e
b:if d==0{goto i
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=c+48
return
a:return
f:t= *(*int32)(unsafe.Add(a,_consts[12]))
u=Fn11970(m,t,9048492,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
h:j=g*100+h*10+i-5328
*_i32(a,uint32(b)+144)=j
base.MemoryCopy(m,f,b+152,int32(4092))
k= *_i32(a,uint32(b)+uint32(_consts[13]))
if k!=0{goto j
}
k:d=base.B2i32(j==250)
goto b
j: *_i32(a,uint32(b)+uint32(_consts[13]))=k-4
goto k
i:F=int32(*_u8(a,uint32(b)+148))
if F!=0{goto l
}
e: *_i32(a,uint32(l1)+8)=2
goto c
l: *_i32(a,uint32(c))=b+148
Fn10898(m,0,2,8635152,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto e
goto e
}
func Fn2402(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,l,c,n,o,p,q,r,s,b,t,u,v,w,x,y int32
var z,A,B,f,g,h,i,C,D,E,j,k,d,F,G int32
_=u
e=0
l=m.G0
c=l-48
m.G0=c
n= *_i32(a,uint32(l0)+28)
o= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(c)+20)=o
*_i32(a,uint32(c)+16)=c+44
*_i32(a,uint32(c)+24)=c+40
*_i32(a,uint32(c)+28)=c+36
p=Fn11538(m,n,8603560,c+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto c
}
r= *_i32(a,uint32(c)+44)
s= *_i32(a,uint32(r))
b= *_i32(a,uint32(s-8))
if b==0{goto f
}
w= *_i32(a,uint32(c)+40)
x= *_i32(a,uint32(c)+36)
if b==0{d=e
goto b
}
y=Fn2415(m,b,9303117,4,w,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{d=e
goto b
}
*_i32(a,uint32(b)+144)=0
A=Fn2408(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{d=e
goto b
}
f=b+148
g:g=int32(*_u8(a,uint32(f)))
if 9<uint32((g-48)&255){goto d
}
h=int32(*_u8(a,uint32(b)+149))
if 9<uint32((h-48)&255){goto d
}
i=int32(*_u8(a,uint32(b)+150))
if 9<uint32((i-48)&255){goto d
}
C=int32(*_u8(a,uint32(b)+151))
if C==32{goto h
}
d:D=Fn2408(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto g
}
d=e
b:if d==0{goto i
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=c+48
return
a:return
f:t= *(*int32)(unsafe.Add(a,_consts[12]))
u=Fn11970(m,t,9048492,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
h:j=g*100+h*10+i-5328
*_i32(a,uint32(b)+144)=j
base.MemoryCopy(m,f,b+152,int32(4092))
k= *_i32(a,uint32(b)+uint32(_consts[13]))
if k!=0{goto j
}
k:d=base.B2i32(j==250)
goto b
j: *_i32(a,uint32(b)+uint32(_consts[13]))=k-4
goto k
i:F=int32(*_u8(a,uint32(b)+148))
if F!=0{goto l
}
e: *_i32(a,uint32(l1)+8)=2
goto c
l: *_i32(a,uint32(c))=b+148
Fn10898(m,0,2,8635152,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto e
goto e
}
func Fn2407(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var x,c,b,y,f,d,e,z,g,h,i,A,B,j,k,l int32
var n,o,C,D,E,F,G,H,I,p,q,r,s,J,K,L int32
var t,u,v,N,O,w int32
_=N
x=m.G0
c=x-32
m.G0=c
b=Fn11470(m,1,4448)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i64(a,uint32(c)+16)=0
*_i64(a,uint32(c)+8)=l2
if l1!=0{goto e
}
f=21
f:d=0
e=Fn10947(m,l0,f&65535,6,d,c+8,d,d,d,d,1,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b))=e
if e== -1{goto d
}
g=0
*_u8(a,uint32(b)+uint32(_consts[14]))=uint8(g)
*_i64(a,uint32(b)+uint32(_consts[15]))=l2
h=128
*_i32(a,uint32(c)+28)=h
i=b+16
base.MemoryFill(m,i,g,h)
A=Fn14026(m,e,i,c+28)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto g
}
*_i32(a,uint32(b)+144)=0
H=Fn2408(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto b
}
p=b+148
h:q=int32(*_u8(a,uint32(p)))
if 9<uint32((q-48)&255){goto c
}
r=int32(*_u8(a,uint32(b)+149))
if 9<uint32((r-48)&255){goto c
}
s=int32(*_u8(a,uint32(b)+150))
if 9<uint32((s-48)&255){goto c
}
J=int32(*_u8(a,uint32(b)+151))
if J==32{goto i
}
c:K=Fn2408(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto h
}
b:v= *_i32(a,uint32(b))
if v== -1{goto d
}
N=Fn14042(m,v)
a=m.M
d:Fn11415(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
w=0
j:m.G0=c+32
return w
a:return 0
e:f=l1
goto f
g:j= *(*int32)(unsafe.Add(a,_consts[16]))
k= *(*int32)(unsafe.Add(a,_consts[17]))
if k==0{goto k
}
n=k
l:if uint32(j)<=76{goto m
}
o=0
n:C=int32(*_u16(a,uint32(o<<1)+uint32(_consts[18])))
D= *_i32(a,uint32(n)+20)
E=Fn37851(m,C+26781896,D)
a=m.M
*_i32(a,uint32(c))=E
F= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(c)+4)=F
Fn10898(m,0,2,9536490,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
k:l=28255024
*(*int32)(unsafe.Add(a,_consts[17]))=l
n=l
goto l
m:o=j
goto n
i:t=q*100+r*10+s-5328
*_i32(a,uint32(b)+144)=t
base.MemoryCopy(m,p,b+152,int32(4092))
u= *_i32(a,uint32(b)+uint32(_consts[13]))
if u!=0{goto o
}
p:if t!=220{goto b
}
w=b
goto j
o: *_i32(a,uint32(b)+uint32(_consts[13]))=u-4
goto p
}
func Fn2545(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,aj,ak,c,al,am,an,D,ao,ap,b,E,aq,F,ar,q int32
var G,i,j,e,as,at,r,k,au,av,aw,ax,H,I,f,J int32
var l,K,n,o,L,ay,g,s,t,az,N,u,h,O,v,w int32
var aA,P,d,x,y,p,z,aB,aC,Q,aD,R,aE,S,aF,T int32
var U,V,W,X,Y,A,Z,aa,B,ab,ac,ad,aG,ae,C,af int32
var ag,ah int32
ai=m.G0
aj=m.G4
if ai-aj<65536{goto c
}
ak=m.G0
c=ak-16
m.G0=c
al= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(c)+4)=al
*_i32(a,uint32(c))=c+12
am=Fn11538(m,1,9242667,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!= -1{goto d
}
e:m.G0=c+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:D=0
ao= *_i32(a,uint32(c)+12)
ap= *_i32(a,uint32(ao))
b= *_i32(a,uint32(ap-8))
if b==D{ag=D
goto f
}
E= *_i32(a,uint32(b)+8)
if 0<E{goto g
}
h:ag=1
f:if ag==1{goto i
}
ah=2
j: *_i32(a,uint32(l1)+8)=ah
goto e
g:aq= *_i32(a,uint32(b)+uint32(_consts[20]))
if aq!=0{goto k
}
F=1752
l:ar= *_i32(a,uint32(b)+4)
q=ar
G=E
i=0
m:if 0<q{goto n
}
ae=q
C=G
o:af=i+1
if af<C{q=ae
G=C
i=af
goto m
}
goto h
k:F=1751
goto l
n:j=0
p:e=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,b,j,i)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+uint32(_consts[20]))
if at!=0{goto q
}
k=e<<2
au= *_i32(a,uint32(b+6200+k))
av= *_i32(a,uint32(k+(b+2064)))
aw= *_i32(a,uint32(k+(b+1040)))
ax= *_i32(a,uint32(k+(b+16)))
H=av
I=aw
f=au
J=ax
r:l=255-J
K=255
n=K-I
o=K-H
L=0
ay= *_i32(a,uint32(b)+uint32(_consts[20]))
if ay==L{goto s
}
v=n<<8+l<<16+o+f<<24
t:if v== -1{goto u
}
ab=v
v:Fn2721(m,b,j,i,ab)
a=m.M
ac=j+1
ad= *_i32(a,uint32(b)+4)
if ac<ad{j=ac
goto p
}
aG= *_i32(a,uint32(b)+8)
ae=ad
C=aG
goto o
q:r=255
H=e&r
I=int32(uint32(e)>>8)&r
f=int32(uint32(e)>>24)&127
J=int32(uint32(e)>>16)&r
goto r
s:g= *_i32(a,uint32(b)+12)
if 0<g{goto w
}
x: *_i32(a,uint32(b)+12)=g+1
u=g
y:h=b+u<<2
*_i32(a,uint32(h+1040))=n
*_i32(a,uint32(h+16))=l
*_i32(a,uint32(h+2064))=o
*_i32(a,uint32(h)+uint32(_consts[21]))=f
*_i32(a,uint32(h+3088))=0
O=u
z:v=O
goto t
w:s=b+3088
t=L
A:az= *_i32(a,uint32(s))
if az!=0{goto B
}
N=t+1
if g!=N{s=s+4
t=N
goto A
}
if g==256{O= -1
goto z
}
goto x
B:u=t
goto y
u:w=0
aA= *_i32(a,uint32(b)+uint32(_consts[20]))
if aA==w{goto C
}
B=n<<8+l<<16+o+f<<24
b:ab=B
goto v
D:d=b+6200
x=1
y= -1
p=w
z=w
E:aB= *_i32(a,uint32(d-3112))
if aB==0{goto F
}
Y=x
A=y
Z=p
G:aa=z+1
if P!=aa{d=d+4
x=Y
y=A
p=Z
z=aa
goto E
}
B=A
goto b
C:P= *_i32(a,uint32(b)+12)
if 0<P{goto D
}
B= -1
goto b
F:aC= *_i32(a,uint32(d-5160))
Q=aC-n
aD= *_i32(a,uint32(d-6184))
R=aD-l
aE= *_i32(a,uint32(d-4136))
S=aE-o
aF= *_i32(a,uint32(d))
T=aF-f
U=Q*Q+R*R+S*S+T*T
V=x|base.B2i32(U<p)
if V!=0{goto H
}
W=p
I:if V!=0{goto J
}
X=y
K:Y=0
A=X
Z=W
goto G
H:W=U
goto I
J:X=z
goto K
i:ah=3
goto j
}
func Fn2762(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,n,o,C,p,k,q,r,s,D,t,u,v,w,E,x int32
var h,y,F,G,H,I,b,d,J,z,K,L,N,l,i,j int32
var c,A,O,e,f,P,B,Q int32
g=0
n= *_i32(a,uint32(l0)+28)
if 2<=uint32(n){goto g
}
if n==0{b=g
goto b
}
k=l0+48
q=int32(*_u8(a,uint32(l0)+56))
if q==6{goto h
}
r=1
if q==r{b=g
goto b
}
s=Fn11520(m,k,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if s!=0{h=s
goto e
}
t=9
u=k
v=r
w=5
i:Fn11503(m,t,v,0,w,u)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
b:d= *(*int32)(unsafe.Add(a,_consts[22]))
if b==0{c=d
goto c
}
J=Fn37990(m,b,d)
a=m.M
if J==0{c=d
goto c
}
z=27832116
K=int32(*_u8(a,uint32(b)))
if K==0{j=z
goto d
}
L=Fn37990(m,b,8596751)
a=m.M
if L==0{j=z
goto d
}
N=Fn37997(m,b)
a=m.M
l=N+1
i=Fn38022(m,l)
a=m.M
if i==0{goto f
}
if l==0{goto f
}
base.MemoryCopy(m,i,b,l)
f:if i!=0{j=i
goto d
}
c=0
c:if c==0{goto j
}
e=Fn37997(m,c)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
B=f+20
if e!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
Q=0
*_u8(a,uint32(e+B))=uint8(Q)
return
e:y= *_i32(a,uint32(h)+16)
if 1025<=uint32(y){goto m
}
switch y{case 0:goto n
case 1:goto o
default:}
p:b=h+20
goto b
h:x= *_i32(a,uint32(k))
if x==0{b=g
goto b
}
h=x
goto e
g:o=1
Fn11502(m,0,o)
a=m.M
C=m.ExcPending
if C==0{p=0
t=o
u=p
v=g
w=p
goto i
}
a:return
m:Fn11511(m,1,8841766,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
o:H=int32(*_u8(a,uint32(h)+20))
if H!=48{goto p
}
Fn11511(m,1,8698814,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
n:Fn11516(m,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
d:if d!=27832116{goto q
}
r: *(*int32)(unsafe.Add(a,_consts[22]))=j
c=j
goto c
q:Fn38023(m,d)
a=m.M
goto r
j:A=0
Fn13876(m,A,8748999,A)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
k:base.MemoryCopy(m,B,c,e)
goto l
}
func Fn3382(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,x,b,y,z,A,B,o,C,D,E,h,i,F,p,q int32
var r,G,s,c,e,H,j,k,t,u,l,I,J,v,K,w int32
var L,N,f,g,d,O,P,Q,R,S,T,U,V int32
n=0
x=m.G0
b=x-160
m.G0=b
*_i32(a,uint32(b)+12)=n
Fn3096(m,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+28)
A=int32(*_u8(a,uint32(l0)+24))
B= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+4)=B
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+8)=b+152
if A==8{goto d
}
o=0
e:C=Fn11539(m,z,o,8805101,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto b
}
E= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(E))
i=h-16
Fn3096(m,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
p=h-8
q= *_i32(a,uint32(p))
if q==0{goto f
}
s= *_i32(a,uint32(b)+152)
c=h-12
e=Fn33867(m,q,s,b+16,64,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j=b+16
k= *_i32(a,uint32(c))
if k!=15{f=e
g=k
d=j
goto c
}
if e<64{f=e
g=k
d=j
goto c
}
t=0
*_i32(a,uint32(c))=t
u=e+1
l=Fn11465(m,u,2,t)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(p))
v=Fn33867(m,J,s,l,u,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
w= *_i32(a,uint32(c))
if w<=0{goto g
}
Fn11415(m,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(c))
f=v
g=N
d=j
c: *(*int32)(unsafe.Add(a,_consts[24]))=g
O= *_i32(a,uint32(c))
if 0<O{goto h
}
Q=Fn3090(m,d,f,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if b+16!=d{goto i
}
j:T= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[24]))=T
U= *_i32(a,uint32(c))
if 0<U{goto k
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=Q
b:m.G0=b+160
return
a:return
d:o=l0+16
goto e
f:r=0
Fn13876(m,r,8656183,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
g:f=v
g=w
d=l
goto c
h:Fn3104(m,i,8884090)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:Fn11415(m,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto j
k:Fn3104(m,i,9370580)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn4760(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,aq,ar,N,as,at,O,au,av,P,aw,ax,Q,ay,az,aA int32
var aB,R,S,T,q,aC,U,V,r,b,s,c,t,aD,aE,u int32
var W,X,Y,h,i,aF,aG,aH,Z,v,w,x,j,aI,aa,ab int32
var y,d,z,e,A,aJ,aK,B,ac,ad,ae,k,l,aL,aM,aN int32
var af,ag,C,D,E,ah,n,F,aO,ai,aj,G,f,H,g,I int32
var aP,aQ,J,ak,al,am,o,p,aR,aS,aT,an,ao,ap,K int32
L=l1-2
if 21<uint32(L){goto a
}
switch L{case 0:Q=l1
goto j
case 1,2:P=l1
goto k
case 3:O=l1
goto l
case 4:N=l1
goto m
default:}
aq=int32(*_u8(a,uint32(l0)+6))
ar=int32(*_u8(a,uint32(aq)+uint32(_consts[25])))
N=l1+ar
m:as=int32(*_u8(a,uint32(l0)+5))
at=int32(*_u8(a,uint32(as)+uint32(_consts[25])))
O=N+at
l:au=int32(*_u8(a,uint32(l0)+4))
av=int32(*_u8(a,uint32(au)+uint32(_consts[25])))
P=O+av
k:aw=int32(*_u8(a,uint32(l0)+2))
ax=int32(*_u8(a,uint32(aw)+uint32(_consts[25])))
Q=P+ax
j:ay=int32(*_u8(a,uint32(l0+l1-1)))
az=int32(*_u8(a,uint32(ay)+uint32(_consts[25])))
aA=int32(*_u8(a,uint32(l0)))
aB=int32(*_u8(a,uint32(aA)+uint32(_consts[25])))
R=az+(Q+aB)
if 108<uint32(R){goto a
}
S=int32(*_i8(a,uint32(R)+uint32(_consts[26])))
if S<0{goto a
}
T= *_i32(a,uint32(S<<2)+uint32(_consts[27]))
q= *_i32(a,uint32(T)+4)
aC=Fn37997(m,q)
a=m.M
if aC!=l1{goto a
}
if l1==0{goto n
}
U=int32(*_u8(a,uint32(q)))
if U!=0{goto o
}
Y=l0
p:h=Y
i=0
b:aF=Fn37838(m,i)
a=m.M
aG=int32(*_u8(a,uint32(h)))
aH=Fn37838(m,aG)
a=m.M
Z=aF-aH
q:if Z==0{K=T
goto f
}
a:v= *(*int32)(unsafe.Add(a,_consts[27]))
if v!=0{goto r
}
s:K=0
f:return K
n:Z=0
goto q
o:V=1
r=q+V
b=l0
s=l1-V
c=U
t:t=int32(*_u8(a,uint32(b)))
if t==0{h=b
i=c
goto b
}
if s==0{h=b
i=c
goto b
}
if c!=t{goto u
}
v:u=1
W=b+u
X=int32(*_u8(a,uint32(r)))
if X!=0{r=r+u
b=W
s=s-u
c=X
goto t
}
Y=W
goto p
u:aD=Fn37838(m,c)
a=m.M
aE=Fn37838(m,t)
a=m.M
if aD!=aE{h=b
i=c
goto b
}
goto v
r:w=v
x=27819700
w:j= *_i32(a,uint32(w)+8)
if j==0{goto g
}
aI=Fn37997(m,j)
a=m.M
if aI!=l1{goto g
}
if l1==0{goto x
}
aa=int32(*_u8(a,uint32(j)))
if aa!=0{goto y
}
ae=l0
z:k=ae
l=0
c:aL=Fn37838(m,l)
a=m.M
aM=int32(*_u8(a,uint32(k)))
aN=Fn37838(m,aM)
a=m.M
af=aL-aN
A:if af==0{K=w
goto f
}
g:ag= *_i32(a,uint32(x))
if ag!=0{w=ag
x=x+4
goto w
}
C=27819696
D=v
B:E= *_i32(a,uint32(D)+12)
if E==0{goto d
}
ah= *_i32(a,uint32(E))
if ah==0{goto d
}
n=ah
F=E+4
C:aO=Fn37997(m,n)
a=m.M
if aO!=l1{goto h
}
if l1==0{goto D
}
ai=int32(*_u8(a,uint32(l0)))
if ai!=0{goto E
}
am=n
F:o=am
p=0
e:aR=Fn37838(m,p)
a=m.M
aS=int32(*_u8(a,uint32(o)))
aT=Fn37838(m,aS)
a=m.M
an=aR-aT
G:if an!=0{goto h
}
return D
x:af=0
goto A
y:ab=1
y=j+ab
d=l0
z=l1-ab
e=aa
H:A=int32(*_u8(a,uint32(d)))
if A==0{k=d
l=e
goto c
}
if z==0{k=d
l=e
goto c
}
if e!=A{goto I
}
J:B=1
ac=d+B
ad=int32(*_u8(a,uint32(y)))
if ad!=0{y=y+B
d=ac
z=z-B
e=ad
goto H
}
ae=ac
goto z
I:aJ=Fn37838(m,e)
a=m.M
aK=Fn37838(m,A)
a=m.M
if aJ!=aK{k=d
l=e
goto c
}
goto J
d:ap= *_i32(a,uint32(C)+4)
if ap!=0{C=C+4
D=ap
goto B
}
goto s
h:ao= *_i32(a,uint32(F))
if ao!=0{n=ao
F=F+4
goto C
}
goto d
D:an=0
goto G
E:aj=1
G=l0+aj
f=n
H=l1-aj
g=ai
K:I=int32(*_u8(a,uint32(f)))
if I==0{o=f
p=g
goto e
}
if H==0{o=f
p=g
goto e
}
if g!=I{goto L
}
i:J=1
ak=f+J
al=int32(*_u8(a,uint32(G)))
if al!=0{G=G+J
f=ak
H=H-J
g=al
goto K
}
am=ak
goto F
L:aP=Fn37838(m,g)
a=m.M
aQ=Fn37838(m,I)
a=m.M
if aP!=aQ{o=f
p=g
goto e
}
goto i
goto i
}
func Fn4820(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,H,b,k,I,c,J,K,l,n,L,o,d,N,p,O int32
var P,e,Q,q,R,S,r,s,t,u,v,w,x,y,z,T int32
var f,g,A,B,U,C,V,W,X,D,Y,E,F,h,G,Z int32
var i int32
var aa,ab int64
j=0
H=m.G0
b=H-16
m.G0=b
*_i64(a,uint32(b))=0
k= *_i32(a,uint32(l0)+28)
if k&-2!=2{goto f
}
c=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J==6{goto g
}
l=1
n=Fn11520(m,c,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if n!=0{o=n
goto d
}
t=c
u=l
v=4
h:w=v
x=t
y=u
z=9
i:Fn11503(m,z,y,0,w,x)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=b+16
return
c:f= *_i32(a,uint32(l0)+16)
g=f-16
A= *_i32(a,uint32(g))
if A==0{goto j
}
if A!=0{}
C=f-8
*_i64(a,uint32(C))=0
V= *_i32(a,uint32(g))
W=int32(*_u16(a,uint32(b)+8))
X= *_i32(a,uint32(b))
D=Fn36486(m,V,o+20,W,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
E=f-4
*_i32(a,uint32(E))=0
*_i32(a,uint32(C))=D
switch D{case 0,15,21,22,24,32:goto k
default:}
F= *_i32(a,uint32(g))
h=0
if F==h{i=h
goto e
}
G= *_i32(a,uint32(F)+540)
if G==0{i=h
goto e
}
Z= *_i32(a,uint32(G)+24)
i=Z
e: *_i32(a,uint32(E))=i
*_i32(a,uint32(l1)+8)=2
goto b
f:Fn11502(m,2,3)
a=m.M
I=m.ExcPending
if I==0{w=0
x=j
y=j
z=1
goto i
}
a:return
d:d=l0- -64
N=int32(*_u8(a,uint32(l0)+72))
if N==4{goto l
}
p=2
O=Fn11526(m,d,b+8,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{r=d
s=p
goto m
}
n:if k==2{goto c
}
e=l0+80
Q=int32(*_u8(a,uint32(l0)+88))
if Q==4{goto o
}
q=3
R=Fn11526(m,e,b,q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto c
}
r=e
s=q
m:t=r
u=s
v=0
goto h
g:K= *_i32(a,uint32(c))
o=K
goto d
l:aa= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=aa
goto n
o:ab= *_i64(a,uint32(e))
*_i64(a,uint32(b))=ab
goto c
j:B=0
Fn13876(m,B,9058008,B)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
k: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn5050(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,b,q,r,s,f,t,u,v,d,e,w,x,y int32
var z,A,B,C,c,g,D,E,F,h,G,H,I,J,K,L int32
var N,i,O,P,Q,R,S,j,T,U,V,W,X,k,Y,Z int32
var aa,ab,ac,l,ad,ae,af,ag,ah int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
b=p-80
m.G0=b
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+52)=s
*_i32(a,uint32(b)+48)=b+76
*_i32(a,uint32(b)+56)=b+72
*_i32(a,uint32(b)+60)=b+68
if r==8{goto e
}
f=0
f:t=Fn11539(m,q,f,8603560,b+48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+76)
d= *_i32(a,uint32(v))
e= *_i32(a,uint32(d-8))
if e==0{goto g
}
z= *_i32(a,uint32(e)+8)
if uint32(z)<=1{goto h
}
c= *_i32(a,uint32(e))
g= *_i32(a,uint32(c))
if g==0{goto i
}
h= *_i32(a,uint32(g))
G= *_i32(a,uint32(b)+72)
H= *_i32(a,uint32(h)+864)
I= *_i32(a,uint32(H)+8)
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,h,G)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto j
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+80
return
d:base.Wasm_trap_unreachable()
for{}
e:f=l0+16
goto f
a:return
g:w= *_i32(a,uint32(d)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b))=x
Fn13876(m,0,9048228,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:A= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+16)=B
Fn13876(m,0,9022407,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:D= *_i32(a,uint32(d)+16)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(b)+32)=E
Fn13876(m,0,9022407,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
j:L=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if L&1==0{goto c
}
N= *_i32(a,uint32(c))
i= *_i32(a,uint32(N))
O= *_i32(a,uint32(i)+864)
P= *_i32(a,uint32(O)+68)
Q=m.T0[P].(func(*base.Module,int32)int32)(m,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto c
}
S= *_i32(a,uint32(c))
j= *_i32(a,uint32(S))
T= *_i32(a,uint32(j)+864)
U= *_i32(a,uint32(T)+76)
V=m.T0[U].(func(*base.Module,int32)int32)(m,j)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(c))
k= *_i32(a,uint32(X))
Y= *_i32(a,uint32(k)+864)
Z= *_i32(a,uint32(Y)+68)
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(c))
l= *_i32(a,uint32(ac))
ad= *_i32(a,uint32(l)+864)
ae= *_i32(a,uint32(ad)+72)
af=m.T0[ae].(func(*base.Module,int32)int32)(m,l)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn5089(m,V,aa,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5051(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,o,p,q,g,r,s,t,e,f,u,v,w,x,y int32
var z,A,B,h,C,D,E,F,d,i,G,j,k,H,l,I int32
var n,J,K,L,N,O,P int32
var Q,R int64
c=m.G0
b=c+ -64
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+52)=q
*_i32(a,uint32(b)+48)=c+ -4
if p==8{goto c
}
g=0
d:r=Fn11539(m,o,g,9242667,c+-16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(t))
f= *_i32(a,uint32(e-8))
if f==0{goto e
}
x= *_i32(a,uint32(f)+8)
if uint32(x)<=1{goto f
}
B= *_i32(a,uint32(f))
h= *_i32(a,uint32(B))
if h==0{goto g
}
F= *_i32(a,uint32(h))
d= *_i32(a,uint32(F)+48)
if d==0{goto h
}
Q=int64(*_u32(a,uint32(d)+16))
R=int64(*_u32(a,uint32(d)+12))
j= *_i32(a,uint32(d)+8)
k= *_i32(a,uint32(d)+4)
Fn11549(m,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if k!=0{goto i
}
l=9844351
j:Fn11577(m,l1,8506380,7,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if j!=0{goto k
}
n=9844351
l:Fn11577(m,l1,8733193,9,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn11577(m,l1,8651901,3,9844351)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn11574(m,l1,8823875,10,R)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn11574(m,l1,8823703,10,Q)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn11574(m,l1,8680183,6,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn11574(m,l1,8892664,5,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:m.G0=b- -64
return
c:g=l0+16
goto d
a:return
e:u= *_i32(a,uint32(e)+16)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b))=v
Fn13876(m,0,9048228,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f:y= *_i32(a,uint32(e)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b)+16)=z
Fn13876(m,0,9022407,c+-48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g:C= *_i32(a,uint32(e)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b)+32)=D
Fn13876(m,0,9022407,c+-32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
h:i=0
Fn10898(m,i,2,9040213,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
i:l=k
goto j
k:n=j
goto l
}
func Fn5471(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,c,r,s,t,i,b,u,v,w,x,y,z,A,j,d int32
var B,k,C,D,E,F,l,n,G,o,H,g,I,h,J,K int32
var L,e,f,N,p,O int32
q=m.G0
c=q-32
m.G0=c
*_i32(a,uint32(c)+28)=0
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+16)=c+28
s=Fn11538(m,r,9223099,c+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-8))
u= *_i32(a,uint32(b)+60)
if u==0{goto d
}
y=int32(*(*uint16)(unsafe.Add(a,_consts[30])))
*_u16(a,uint32(b)+36)=uint16(y)
z= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+32)=z
A= *_i32(a,uint32(b)+88)
if A!=0{goto e
}
f:F= *_i32(a,uint32(b)+4)
l= *_i32(a,uint32(F))
if l==0{goto g
}
o= *_i32(a,uint32(c)+28)
H= *_i32(a,uint32(o)+16)
g=Fn36683(m,l,o+20,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if g==0{goto h
}
e=Fn37997(m,g)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
p=f+20
if e!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
O=0
*_u8(a,uint32(e+p))=uint8(O)
Fn38023(m,g)
a=m.M
b:m.G0=c+32
return
a:return
d:v= *_i32(a,uint32(i)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(c))=w+20
Fn13876(m,0,9022203,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
e:j=0
*_i32(a,uint32(b)+88)=j
d= *_i32(a,uint32(b)+92)
B= *_i32(a,uint32(d))
k=B-1
*_i32(a,uint32(d))=k
if k==j{goto k
}
D= *_i32(a,uint32(d)+4)
if D&-1008!=0{goto c
}
Fn13207(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c: *_i32(a,uint32(b)+92)=0
goto f
k:Fn13596(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
g:n=0
Fn13876(m,n,9048978,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
h:h=0
Fn5482(m,b,h,7,h,h,9127531,83)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn37990(m,b+32,9432357)
a=m.M
if K==0{goto b
}
Fn5343(m,b,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
i:base.MemoryCopy(m,p,g,e)
goto j
}
func Fn5886(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,k,A,l,n,f,B,C,e,D,E,o,F,h,G,p int32
var H,q,I,i,J,K,L,r,s,c,t,N,O,P,u,v int32
var Q,R,S,T,w,g,U,V,W,X,Y,Z,aa,ab,x,j int32
var ac,y,z,ad,d int32
b=l0
k=l1
f:if k&1==0{goto b
}
A= *_i32(a,uint32(b)+108)
if A==0{goto b
}
l=b
n=b
g:f=Fn5885(m,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if f==0{goto b
}
C= *_i32(a,uint32(f)+108)
if C==0{h=f
goto d
}
e=Fn5885(m,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e==0{goto b
}
E= *_i32(a,uint32(e)+108)
if E==0{h=e
goto d
}
o=Fn5885(m,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if o!=e{l=e
n=o
goto g
}
b:G=int32(*_u8(a,uint32(b)+123))
if G&1==0{goto h
}
H= *(*int32)(unsafe.Add(a,_consts[32]))
q= *_i32(a,uint32(b)+104)
I= *_i32(a,uint32(q)+264)
i=H+I*12
J= *_i32(a,uint32(i)+8)
K= *_i32(a,uint32(b)+116)
L= *_i32(a,uint32(J+K<<4))
switch L{case 0:s=i
c=q
goto e
case 1:goto i
default:}
ab= *_i32(a,uint32(b)+88)
x=ab
j:j= *_i32(a,uint32(b)+80)
if x==2{d=j
goto c
}
if j!=0{d=j
goto c
}
ac= *_i32(a,uint32(b)+100)
y=0
z=Fn11241(m,ac,9137603,16,y,y)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+80)=z
d=z
c:return d
k:if h!=b{b=h
k=1
goto f
}
goto b
a:return 0
d:goto k
i:aa= *_i32(a,uint32(i+4))
return aa
l:Y= *_i32(a,uint32(b)+104)
Z= *_i32(a,uint32(Y+224))
return Z
e:t= *_i32(a,uint32(s))
if t!=0{d=t
goto c
}
N=int32(*_u8(a,uint32(c)+269))
if N&1!=0{goto m
}
u=c+220
n:v= *_i32(a,uint32(u))
if v!=0{d=v
goto c
}
Q= *_i32(a,uint32(c))
R=Fn10881(m,Q+20)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{d=0
goto c
}
T= *_i32(a,uint32(c))
w=0
g=Fn11241(m,T+20,9137603,18,w,w)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(c)+269))
if V&1==0{goto o
}
W= *(*int32)(unsafe.Add(a,_consts[32]))
X= *_i32(a,uint32(c)+264)
*_i32(a,uint32(W+X*12))=g
return g
p:r= *_i32(a,uint32(b)+104)
s=r+220
c=r
goto e
h:p= *_i32(a,uint32(b)+88)
switch p{case 0:goto p
case 1:goto l
default:x=p
goto j
}
m:O= *(*int32)(unsafe.Add(a,_consts[32]))
P= *_i32(a,uint32(c)+264)
u=O+P*12
goto n
o: *_i32(a,uint32(c)+220)=g
return g
}
func Fn5960(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,c,v,w,l,x,y,z,A,B,n,b,C,g int32
var d,h,D int32
var i,o,f,e,E,F,G,H,p,j,k,q,I,r int64
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
c=u-16
m.G0=c
v= *_i32(a,uint32(l0)+28)
if v!=0{goto e
}
l= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(l-4))
y= *_i32(a,uint32(l-8))
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32,int32))(m,c,x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[33]))
if B!=0{goto b
}
n= *_i32(a,uint32(c)+8)
b=Fn11462(m,(n+28)&-8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+16)=n
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
g= *_i32(a,uint32(c)+8)
if g==0{goto c
}
i=base.I64_extend_i32_u(g)
o=i&3
f= *_i64(a,uint32(c))
if 4<=uint32(g){goto f
}
j=0
g:h=base.I32_wrap_i64(j)+b+20
k=j<<3
q=o
h:I=int64(uint64(f)>>(uint(k&4294967288)%64))
*_u8(a,uint32(h))=uint8(I)
r=q-1
if r!=0{h=h+1
k=k+8
q=r
goto h
}
c: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
D=0
*_u8(a,uint32(b+g)+20)=uint8(D)
b:m.G0=c+16
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
w=m.ExcPending
if w==0{goto b
}
a:return
f:d=b+23
e=0
i:E=int64(uint64(f)>>(uint(e&4294967264)%64))
*_u8(a,uint32(d-3))=uint8(E)
F=int64(uint64(f)>>(uint((e+24)&4294967288)%64))
*_u8(a,uint32(d))=uint8(F)
G=int64(uint64(f)>>(uint((e+16)&4294967280)%64))
*_u8(a,uint32(d-1))=uint8(G)
H=int64(uint64(f)>>(uint((e+8)&4294967272)%64))
*_u8(a,uint32(d-2))=uint8(H)
p=e+32
if i<<3&34359738336!=p{d=d+4
e=p
goto i
}
if o==0{goto c
}
j=i&4294967292
goto g
}
func Fn7197(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,c,L,N,O,P,e,s,Q,R,t,S,T,u,U,v int32
var w,V,W,d,x,X,f,y,Y,k,Z,aa,ab,ac,ad,z int32
var A,b,l,ae,B,n,C,g,h,D,af,ag,E,o,F,p int32
var i,ah,q,j,ai,G,H,I,aj,ak int32
var J,al,am,r,an int64
_=al
K=m.G0
c=K-16
m.G0=c
L= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+12
N=Fn11538(m,L,9223099,c)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N== -1{goto a
}
P= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(P-16))
if e==0{goto i
}
T=int32(*_u8(a,uint32(e)+19))
if T&1==0{goto d
}
u= *_i32(a,uint32(e)+216)
if u==0{goto d
}
U= *(*int32)(unsafe.Add(a,_consts[34]))
v= *_i32(a,uint32(U+u))
if v!=0{goto j
}
k:V=Fn11541(m,e)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
d=V
e:x= *_i32(a,uint32(d)+20)
if x!=0{goto l
}
m:b= *_i32(a,uint32(c)+12)
J= *_i64(a,uint32(b)+8)
if J==0{goto n
}
r=J
o:l= *_i32(a,uint32(d)+16)
ae= *_i32(a,uint32(d)+12)
B= *_i32(a,uint32(l+(ae|base.I32_wrap_i64(r))<<2))
if B== -1{goto p
}
n=B+l
C= *_i32(a,uint32(n)+24)
if C==b{p=n
goto f
}
g=n
h=C
q:an= *_i64(a,uint32(g)+16)
if an!=r{goto c
}
if h==0{goto c
}
D= *_i32(a,uint32(h)+16)
af= *_i32(a,uint32(b)+16)
if D!=af{goto c
}
ag=Fn37983(m,h+20,b+20,D)
a=m.M
if ag==0{p=g
goto f
}
c:E= *_i32(a,uint32(g)+12)
if E== -1{goto r
}
o=E+l
F= *_i32(a,uint32(o)+24)
if F!=b{g=o
h=F
goto q
}
p=o
f:i=p
g:if i==0{goto s
}
q= *_i32(a,uint32(i))
j= *_i32(a,uint32(q))
ai= *_i32(a,uint32(q)+4)
G= *_i32(a,uint32(q)+8)
*_i32(a,uint32(l1)+8)=G
*_i32(a,uint32(l1)+4)=ai
*_i32(a,uint32(l1))=j
if G&65280==0{goto a
}
H= *_i32(a,uint32(j)+4)
if H&15!=8{goto t
}
I=0
u:if I==0{goto v
}
Fn13807(m,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
a:m.G0=c+16
return
b:return
i:s= *(*int32)(unsafe.Add(a,_consts[33]))
if s!=0{goto w
}
x:t=0
Fn13876(m,t,8521472,t)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto a
w:Q= *_i32(a,uint32(s)+16)
R= *(*int32)(unsafe.Add(a,_consts[35]))
if Q==R{goto a
}
goto x
d:d=e+160
goto e
j:w= *_i32(a,uint32(v)+4)
if w!=0{d=w
goto e
}
goto k
l:X= *_i32(a,uint32(d)+16)
f=X
y=x<<5
y:Y=int32(*_u8(a,uint32(f+8)))
if Y==0{goto h
}
k= *_i32(a,uint32(f))
Z=int32(*_u8(a,uint32(k)+8))
if Z!=11{goto h
}
aa= *_i32(a,uint32(f+24))
ab= *_i32(a,uint32(k)+24)
ac=Fn11542(m,k,aa,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac!=0{goto a
}
h:z=32
A=y-z
if A!=0{f=f+z
y=A
goto y
}
goto m
n:al=Fn13772(m,b)
a=m.M
am= *_i64(a,uint32(b)+8)
r=am
goto o
p:i=0
goto g
r:i=0
goto g
s:Fn13870(m,8192,8532980,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto a
t:I=H&128
goto u
v:aj= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aj+1
goto a
}
func Fn7308(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,c,j,z,A,k,B,C,D,E,F,l int32
var G,g,d,h,H,I,i,e,J,n,o,p,K,L,q,N int32
var O,P,Q,f,r,R,s,S,T,U,V,t,u,W int32
_,_=S,U
v=m.G0
b=v-16
m.G0=b
w= *_i32(a,uint32(l0)+28)
if w!=0{goto f
}
y= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(y-16))
if c==0{goto g
}
C= *_i32(a,uint32(c)+4)
D= *_i32(a,uint32(C)+24)
if D==0{goto h
}
E=Fn13254(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=E
l= *_i32(a,uint32(c)+4)
G= *_i32(a,uint32(l)+24)
if G==0{goto b
}
g=l
d=0
h=32
i:H= *_i32(a,uint32(c)+8)
I= *_i32(a,uint32(g)+24)
if uint32(I)<=uint32(d){f= -1
goto c
}
i=g+d*24
e= *_i32(a,uint32(i)+40)
J= *_i32(a,uint32(i)+44)
n= *_i32(a,uint32(i)+48)
*_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b)+4)=J
*_i32(a,uint32(b))=e
if n&65280==0{goto d
}
o= *_i32(a,uint32(e)+4)
if o&15!=8{goto j
}
p=0
k:if p==0{goto l
}
Fn13807(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d:q=0
N=int32(*_u8(a,uint32(b)+8))
if N!=11{f=q
goto c
}
O=Fn12019(m,b,H)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{f=q
goto c
}
Fn13803(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f= -1
c:if f== -1{goto b
}
r= *_i32(a,uint32(l1))
R= *_i32(a,uint32(c)+4)
s= *_i32(a,uint32(R+h))
if s!=0{goto m
}
U=Fn13301(m,r,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e:t=d+1
u= *_i32(a,uint32(c)+4)
W= *_i32(a,uint32(u)+24)
if uint32(t)<uint32(W){g=u
d=t
h=h+24
goto i
}
b:m.G0=b+16
return
f:Fn11501(m)
a=m.M
x=m.ExcPending
if x==0{goto b
}
a:return
g:j= *(*int32)(unsafe.Add(a,_consts[33]))
if j!=0{goto n
}
o:k=0
Fn13876(m,k,8521472,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
n:z= *_i32(a,uint32(j)+16)
A= *(*int32)(unsafe.Add(a,_consts[35]))
if z==A{goto b
}
goto o
h: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
j:p=o&128
goto k
l:K= *_i32(a,uint32(e))
*_i32(a,uint32(e))=K+1
goto d
m:S=Fn13285(m,r,s,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto e
goto e
}
func Fn7374(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,q,r,s,t,u,v,w,f,d int32
var e,x,g,h,y,c,z,A,B,C,D,E,F,G,i,H int32
var I int64
_,_,_=q,u,D
j=m.G0
b=j-304
m.G0=b
*_i32(a,uint32(b)+44)=0
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+44
l=Fn11538(m,k,9602934,b+32)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+44)
if o==0{goto c
}
p= *(*int32)(unsafe.Add(a,_consts[37]))
if p==2{goto d
}
t=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if t!=1{goto c
}
*_i32(a,uint32(b)+16)=8939413
u=Fn11088(m,b+48,256,8485267,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn7365(m,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+304
return
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[36]))
d= *_i32(a,uint32(f)+16)
e=Fn11462(m,(d+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
g=e+20
if d!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
h=0
*_u8(a,uint32(d+g))=uint8(h)
y= *_i32(a,uint32(b)+44)
if y==h{goto b
}
c=Fn11438(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+16)=12
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
A=0
*_u8(a,uint32(c)+32)=uint8(A)
I= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(c)+20)=I
B= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(c)+28)=B
C= *_i32(a,uint32(b)+44)
D=Fn13409(m,c,C,1,16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=int32(*_u8(a,uint32(c)+4))
if F&64!=0{goto b
}
G= *_i32(a,uint32(c))
i=G-1
*_i32(a,uint32(c))=i
if i!=0{goto b
}
Fn11415(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
d: *_i32(a,uint32(b))=8939413
q=Fn11088(m,b+48,256,8875609,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn7367(m,2,b+48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto e
f:base.MemoryCopy(m,g,f+20,d)
goto g
}
func Fn7542(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var al,i,s,t,J,c,K,am,u,an,ao,L,v,j,ap,aq int32
var N,O,P,ar,as,Q,k,l,at,au,R,w,x,S,y,z int32
var n,av,A,B,T,U,V,W,X,Y,C,aw,d,Z,ax,aa int32
var D,ab,E,e,f,F,ay,az,ac,ad,ae,o,p,aA,aB,aC int32
var af,G,ag,H,g,h,I,aD,aE,ah,ai,aj,q,r,aF,aG int32
var aH,ak,b int32
al=m.G0
i=al-16
m.G0=i
s=1
if l2==0{b=s
goto a
}
t= *_i32(a,uint32(l2)+44)
if t!=0{goto i
}
j:j= *_i32(a,uint32(l2)+12)
if j==0{b=s
goto a
}
ap= *_i32(a,uint32(j)+4)
if ap==3{goto k
}
l:if l1!=0{goto m
}
P=8707918
n: *_i32(a,uint32(i))=P
Fn13870(m,1,8968961,i)
a=m.M
ar=m.ExcPending
if ar!=0{goto o
}
as= *_i32(a,uint32(l2)+12)
Q=as
p:k= *_i32(a,uint32(Q)+40)
l=k
q:at=int32(*_u8(a,uint32(l)))
switch at{case 0:goto r
default:case 9,10,13:goto s
}
t:l=l+1
goto q
a: *_i32(a,uint32(l0)+8)=b
m.G0=i+16
return l0
i:J=8991167
if t!=0{goto u
}
v:v=0
e:if v!=0{b=s
goto a
}
goto j
u:c=t
w:K= *_i32(a,uint32(c)+8)
if K==0{goto b
}
am=Fn37990(m,K,8796988)
a=m.M
if am!=0{goto b
}
u= *_i32(a,uint32(c)+36)
if u==0{goto x
}
an= *_i32(a,uint32(u)+8)
ao=Fn37990(m,an,J)
a=m.M
if ao==0{v=c
goto e
}
b:L= *_i32(a,uint32(c)+24)
if L!=0{c=L
goto w
}
goto v
x:if J|u!=0{goto b
}
v=c
goto e
k:aq= *_i32(a,uint32(j)+24)
if aq==0{Q=j
goto p
}
goto l
m:N= *_i32(a,uint32(l1)+4)
if N!=0{goto y
}
O=8707918
z:P=O
goto n
y:O=N
goto z
o:return 0
r:R=k-1
A:w=R+1
x=int32(*_u8(a,uint32(w)))
if x==32{R=w
goto A
}
if x!=0{goto B
}
W=k
X=0
C:Y=0
*_u8(a,uint32(X+W))=uint8(Y)
C=2
aw= *_i32(a,uint32(l2)+12)
d= *_i32(a,uint32(aw)+40)
Z=int32(*_u8(a,uint32(d)))
if Z==Y{b=C
goto a
}
if Z==48{goto D
}
E:aa=8869253
D=0
ab=int32(*_u8(a,uint32(d)))
if ab==D{o=aa
p=D
goto c
}
E=d+1
e=aa
f=ab
F:F=int32(*_u8(a,uint32(e)))
if F==0{goto G
}
if f==F{goto f
}
ay=Fn37838(m,f)
a=m.M
az=Fn37838(m,F)
a=m.M
if ay==az{goto f
}
o=e
p=f
c:aA=Fn37838(m,p)
a=m.M
aB=int32(*_u8(a,uint32(o)))
aC=Fn37838(m,aB)
a=m.M
if aA-aC==0{b=C
goto a
}
af=8905609
G=0
ag=int32(*_u8(a,uint32(d)))
if ag==G{q=af
r=G
goto d
}
H=d+1
g=af
h=ag
H:I=int32(*_u8(a,uint32(g)))
if I==0{goto I
}
if h==I{goto g
}
aD=Fn37838(m,h)
a=m.M
aE=Fn37838(m,I)
a=m.M
if aD==aE{goto g
}
q=g
r=h
d:aF=Fn37838(m,r)
a=m.M
aG=int32(*_u8(a,uint32(q)))
aH=Fn37838(m,aG)
a=m.M
if aF-aH!=0{goto J
}
ak=2
K:b=ak
goto a
s:au=32
*_u8(a,uint32(l))=uint8(au)
goto t
B:S=0
y=w
z=x
n=k
L:if z&255!=32{goto h
}
if S&255!=32{goto h
}
A=n
B=32
M:T=y+1
U=int32(*_u8(a,uint32(T)))
if U!=0{S=B
y=T
z=U
n=A
goto L
}
if B&255==32{goto N
}
V=0
O:W=A
X=V
goto C
h: *_u8(a,uint32(n))=uint8(z)
av=int32(*_u8(a,uint32(y)))
A=n+1
B=av
goto M
N:V= -1
goto O
D:ax=int32(*_u8(a,uint32(d)+1))
if ax==0{b=C
goto a
}
goto E
P:o=ad
p=D
goto c
G:o=e
p=f
goto c
f:ac=1
ad=e+ac
ae=int32(*_u8(a,uint32(E)))
if ae!=0{E=E+ac
e=ad
f=ae
goto F
}
goto P
Q:q=ai
r=G
goto d
I:q=g
r=h
goto d
g:ah=1
ai=g+ah
aj=int32(*_u8(a,uint32(H)))
if aj!=0{H=H+ah
g=ai
h=aj
goto H
}
goto Q
J:ak=3
goto K
}
func Fn7739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var k,D,e,E,F,g,l,G,H,c,n,o,I,p,J,K int32
var L,q,r,s,t,b,u,h,v,i,N,w,O,P,d,f int32
var x,Q,R,j,y,S,z,A,T,U,B,V,C,W,X int32
var Y int64
_=K
k= *_i32(a,uint32(l8)+16)
D=int32(*_u8(a,uint32(k)+504))
if D==7{goto c
}
r=l5
s=l6
d:t=s
b=r
e:u=l8+16
h= *_i32(a,uint32(l1)+24)
if h!=0{goto f
}
B=0
Fn7740(m,l8,u,l0,B,B,l9,l2,l3,l4,b,l7)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g:C=0
if base.B2i32(b==C)|(t^1)==C{goto h
}
b:return
c:e= *_i32(a,uint32(k)+496)
if l5==0{goto i
}
if l6==0{goto j
}
g=l5
k:l= *_i32(a,uint32(e)+20)
if l!=0{goto l
}
m:r=g
s=1
goto d
i:t=0
b=e
goto e
j:E=Fn13279(m,l5)
a=m.M
F=m.ExcPending
if F==0{g=E
goto k
}
a:return
l:G= *_i32(a,uint32(e)+8)
H= *_i32(a,uint32(e)+16)
c=H
n=l
n:o=8
I=int32(*_u8(a,uint32(c+o)))
if I==o{goto o
}
p:q=n-1
if q!=0{c=c+(32-G<<2&16)
n=q
goto n
}
goto m
o:p= *_i32(a,uint32(c))
J= *_i32(a,uint32(p))
*_i32(a,uint32(p))=J+1
K=Fn13301(m,g,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto p
f:v=0
i=Fn11465(m,16,h,v)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
w= *_i32(a,uint32(l1)+20)
if w!=0{goto q
}
r:Fn7740(m,l8,u,l0,h,i,l9,l2,l3,l4,b,l7)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn11415(m,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto g
q:O= *_i32(a,uint32(l1)+8)
P= *_i32(a,uint32(l1)+16)
d=P
f=v
x=w
s:Q=int32(*_u8(a,uint32(d+8)))
switch Q{case 0:z=f
goto t
default:j=d
case 10:goto u
}
v:Y= *_i64(a,uint32(j))
y=i+f<<4
S= *_i32(a,uint32(j)+8)
*_i32(a,uint32(y)+8)=S
*_i64(a,uint32(y))=Y
z=f+1
t:A=x-1
if A!=0{d=d+(32-O<<2&16)
f=z
x=A
goto s
}
goto r
u:R= *_i32(a,uint32(d))
j=R+8
goto v
h:Fn13313(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn11415(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
goto b
}
func Fn8162(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,c,t,u,v,j,w,x,f,y,z,k,A,B,C int32
var D,E,l,F,n,G,H,g,h,d,i,o,I,J,e,K int32
var p,L,q,r,N int32
var O,P int64
s=m.G0
b=s-48
m.G0=b
c= *_i32(a,uint32(l0)+16)
t=47
*_u8(a,uint32(b)+47)=uint8(t)
u= *_i32(a,uint32(l0)+28)
if u!=0{goto e
}
j=c-4168
w=Fn8125(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto b
}
f= *_i32(a,uint32(c-4152))
*_i32(a,uint32(b))=f
y=int32(*_u8(a,uint32(f)+4))
if y&64!=0{goto f
}
z= *_i32(a,uint32(f))
*_i32(a,uint32(f))=z+1
k=262
g: *_i32(a,uint32(b)+8)=k
O= *_i64(a,uint32(c-4144))
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=O
A= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(A)+16)
C=Fn11548(m,l1,B,2,b,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_u8(a,uint32(b)+9))
if E==0{goto c
}
l= *_i32(a,uint32(b))
F= *_i32(a,uint32(l))
n=F-1
*_i32(a,uint32(l))=n
if n!=0{goto c
}
G= *_i32(a,uint32(b))
Fn11415(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c:if C== -1{goto b
}
g= *_i32(a,uint32(l1))
h=c-4100
d=Fn37997(m,h)
a=m.M
i= *_i32(a,uint32(c-4124))
if i==0{goto d
}
o= *_i32(a,uint32(i)+16)
if o==0{goto d
}
I=Fn13786(m,i+20,o,b+47,1,h,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
q=I
h: *_i32(a,uint32(g-4124))=q
r=4136
P= *_i64(a,uint32(c-r))
*_i64(a,uint32(g-r))=P
N= *_i32(a,uint32(j))
*_i32(a,uint32(g-4168))=N
b:m.G0=b+48
return
e:Fn11501(m)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return
f:k=6
goto g
d:e=Fn11462(m,(d+28)&-8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
p=e+20
if d!=0{goto i
}
j:L=0
*_u8(a,uint32(d+p))=uint8(L)
q=e
goto h
i:base.MemoryCopy(m,p,h,d)
goto j
}
func Fn8233(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,d,t,u,v,i,c,l,w,x,y,n,e,o,f,b int32
var g,j,z,A,B,p,C,D,q,E,F,G,r,H,I,J int32
var h,k int64
s=m.G0
d=s-16
m.G0=d
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d))=d+8
u=Fn11538(m,t,8805266,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
h= *_i64(a,uint32(d)+8)
if 0<=h{goto e
}
f:w= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,w,1,8961243,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=d+16
return
a:return
g:y= *_i32(a,uint32(i-12))
n=y<<1&4
e= *_i32(a,uint32(c+n))
if h==0{b=e
goto c
}
if e==0{b=e
goto c
}
o=e
k=1
h:f= *_i32(a,uint32(o+(n^4)))
if f==0{b=f
goto c
}
if k<h{o=f
k=k+1
goto h
}
b=f
c:if b!=0{goto i
}
I= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11514(m,I,1,8507177,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
e:i= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(i-24))
l= *_i32(a,uint32(c)+8)
if h<base.I64_extend_i32_s(l){goto g
}
goto f
i:g= *_i32(a,uint32(b)+4)
j= *_i32(a,uint32(b))
if j!=0{goto j
}
k:if g!=0{goto l
}
m:z= *_i32(a,uint32(c))
if z==b{goto n
}
o:A= *_i32(a,uint32(c)+4)
if A==b{goto p
}
q: *_i64(a,uint32(b))=0
*_i32(a,uint32(c)+8)=l-1
p=i-20
C= *_i32(a,uint32(p))
if b==C{goto r
}
s:Fn13803(m,b+8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+16)=0
G= *_i32(a,uint32(b)+20)
r=G-1
*_i32(a,uint32(b)+20)=r
if r!=0{goto b
}
Fn11415(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
j: *_i32(a,uint32(j)+4)=g
goto k
l: *_i32(a,uint32(g))=j
goto m
n: *_i32(a,uint32(c))=g
goto o
p:B= *_i32(a,uint32(b))
*_i32(a,uint32(c)+4)=B
goto q
r:D= *_i32(a,uint32(b)+20)
q=D-1
*_i32(a,uint32(b)+20)=q
if q==0{goto t
}
d: *_i32(a,uint32(p))=0
goto s
t:Fn11415(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
goto d
}
func Fn8635(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,j,P,y,Q,k,R,l,S,T,z,n,U,o,p int32
var d,q,V,A,W,r,X,s,Y,Z,B,t,aa,u,v,e int32
var ab,C,D,E,F int32
var w,f,G,H,g,I,J,x,h,K,L,i,N,O int64
c=m.G0
b=c+ -64
m.G0=b
j= *_i32(a,uint32(l0)+24)
if j!=0{P= *_i32(a,uint32(j)+16)
p=j+20
d=P
}else{y=c+ -12
w= *_i64(a,uint32(l0)+16)
if w<0{Q=0
*_u8(a,uint32(b)+52)=uint8(Q)
k=c+ -13
f=0-w
for{G=10
H=base.I64_div_u_s(f,G)
R=base.I32_wrap_i64(f-H*G)|48
*_u8(a,uint32(k))=uint8(R)
l=k-1
if 9<uint64(f){k=l
f=H
continue
}
break
break
}
S=45
*_u8(a,uint32(l))=uint8(S)
o=l
}else{T=0
*_u8(a,uint32(b)+52)=uint8(T)
z=y
g=w
for{n=z-1
I=10
J=base.I64_div_u_s(g,I)
U=base.I32_wrap_i64(g-J*I)|48
*_u8(a,uint32(n))=uint8(U)
if 9<uint64(g){z=n
g=J
continue
}
break
break
}
o=n
}
p=o
d=y-o
}
q= *_i32(a,uint32(l1)+24)
if q!=0{V= *_i32(a,uint32(q)+16)
v=q+20
e=V
}else{A=c+ -44
x= *_i64(a,uint32(l1)+16)
if x<0{W=0
*_u8(a,uint32(b)+20)=uint8(W)
h=0-x
r=c+ -45
for{K=10
L=base.I64_div_u_s(h,K)
X=base.I32_wrap_i64(h-L*K)|48
*_u8(a,uint32(r))=uint8(X)
s=r-1
if 9<uint64(h){h=L
r=s
continue
}
break
break
}
Y=45
*_u8(a,uint32(s))=uint8(Y)
u=s
}else{Z=0
*_u8(a,uint32(b)+20)=uint8(Z)
i=x
B=A
for{t=B-1
N=10
O=base.I64_div_u_s(i,N)
aa=base.I32_wrap_i64(i-O*N)|48
*_u8(a,uint32(t))=uint8(aa)
if 9<uint64(i){i=O
B=t
continue
}
break
break
}
u=t
}
v=u
e=A-u
}
if p==v{F=0
}else{ab=base.B2i32(uint32(d)<uint32(e))
if uint32(d)<uint32(e){C=d
}else{C=e
}
D=Fn37983(m,p,v,C)
a=m.M
if D!=0{E=D
}else{E=base.B2i32(uint32(e)<uint32(d))-ab
}
F=E
}
m.G0=b- -64
return F
}
func Fn8676(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,h,K,u,L,i,N,j,O,P,v,k,Q,l,w int32
var x,n,R,y,S,o,T,p,U,V,z,q,W,r,A,B int32
var X int32
var s,d,C,D,e,E,F,t,f,G,H,g,I,J int64
c=m.G0
b=c+ -64
m.G0=b
h= *_i32(a,uint32(l0)+24)
if h!=0{K= *_i32(a,uint32(h)+16)
w=h+20
x=K
}else{u=c+ -12
s= *_i64(a,uint32(l0)+16)
if s<0{L=0
*_u8(a,uint32(b)+52)=uint8(L)
i=c+ -13
d=0-s
for{C=10
D=base.I64_div_u_s(d,C)
N=base.I32_wrap_i64(d-D*C)|48
*_u8(a,uint32(i))=uint8(N)
j=i-1
if 9<uint64(d){i=j
d=D
continue
}
break
break
}
O=45
*_u8(a,uint32(j))=uint8(O)
l=j
}else{P=0
*_u8(a,uint32(b)+52)=uint8(P)
v=u
e=s
for{k=v-1
E=10
F=base.I64_div_u_s(e,E)
Q=base.I32_wrap_i64(e-F*E)|48
*_u8(a,uint32(k))=uint8(Q)
if 9<uint64(e){v=k
e=F
continue
}
break
break
}
l=k
}
w=l
x=u-l
}
n= *_i32(a,uint32(l1)+24)
if n!=0{R= *_i32(a,uint32(n)+16)
A=n+20
B=R
}else{y=c+ -44
t= *_i64(a,uint32(l1)+16)
if t<0{S=0
*_u8(a,uint32(b)+20)=uint8(S)
f=0-t
o=c+ -45
for{G=10
H=base.I64_div_u_s(f,G)
T=base.I32_wrap_i64(f-H*G)|48
*_u8(a,uint32(o))=uint8(T)
p=o-1
if 9<uint64(f){f=H
o=p
continue
}
break
break
}
U=45
*_u8(a,uint32(p))=uint8(U)
r=p
}else{V=0
*_u8(a,uint32(b)+20)=uint8(V)
g=t
z=y
for{q=z-1
I=10
J=base.I64_div_u_s(g,I)
W=base.I32_wrap_i64(g-J*I)|48
*_u8(a,uint32(q))=uint8(W)
if 9<uint64(g){g=J
z=q
continue
}
break
break
}
r=q
}
A=r
B=y-r
}
X=Fn9360(m,w,x,A,B,l2)
a=m.M
m.G0=b- -64
return X
}
func Fn8717(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,G,r,H,g,I,s,J,K,j,t,u,L,N,O int32
var P,Q,R,e,k,S,T,l,U,V,v,w,c,d,W,x int32
var X,n,o,y,z,A,h,B,i,C,Y,Z,aa,f,D,ab int32
var ac,p,q,E,ad,ae,af int32
var ag,ah int64
F=m.G0
b=F-96
m.G0=b
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=0
if G!=2{goto g
}
s=l0+48
J=Fn11608(m,s,b+32,b+12,b+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto h
}
Fn11603(m,b+12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=int32(*_u8(a,uint32(l0)+72))
if O!=7{goto i
}
R= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+76)=R
*_i32(a,uint32(b)+56)=b+80
if l0==0{goto d
}
e=l0
j:k= *_i32(a,uint32(e)+16)
S=int32(*_u8(a,uint32(e)+24))
if S==8{goto k
}
if k!=0{w=k
goto l
}
l= *_i32(a,uint32(e)+12)
if l!=0{goto m
}
n:v= *_i32(a,uint32(e)+32)
if v!=0{e=v
goto j
}
d:w=0
l:c=w
o:if c==0{goto e
}
d= *_i32(a,uint32(b)+16)
if d==0{goto e
}
if c!=d{goto p
}
q: *_i32(a,uint32(b)+20)=c
e:Y=Fn12021(m,b+32,b+12)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto b
}
aa=int32(*_u8(a,uint32(b)+88))
switch aa{case 0:goto b
default:case 10:goto r
}
c:af= *_i32(a,uint32(b)+88)
*_i32(a,uint32(l1)+8)=af
ah= *_i64(a,uint32(b)+80)
*_i64(a,uint32(l1))=ah
b:m.G0=b+96
return
g:r=2
Fn11502(m,r,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
I=m.ExcPending
if I==0{goto b
}
a:return
h:j= *_i32(a,uint32(b)+8)
if j!=0{goto s
}
t=9
t:if j!=0{goto u
}
u=12
v:Fn11503(m,t,1,j,u,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
s:t=2
goto t
u:u=0
goto v
i:P= *_i32(a,uint32(b)+8)
Fn11503(m,9,2,P,6,l0- -64)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
k:T= *_i32(a,uint32(k)+16)
c=T
goto o
m:U=int32(*_u8(a,uint32(l)))
if U!=1{goto d
}
V= *_i32(a,uint32(l)+12)
if V!=0{goto d
}
goto n
p:W=int32(*_u8(a,uint32(d)+16))
if W&1!=0{goto w
}
A=c
x:h= *_i32(a,uint32(A)+8)
B=base.B2i32(h==d)
if h==d{i=B
goto f
}
if h!=0{A=h
goto x
}
i=B
f:C=i
y:if C==0{goto e
}
goto q
w:x= *_i32(a,uint32(c)+312)
if x==0{goto z
}
X= *_i32(a,uint32(c)+328)
n=X
o=x-1
A:y= *_i32(a,uint32(n))
z=base.B2i32(y==d)
if y==d{i=z
goto f
}
if o!=0{n=n+4
o=o-1
goto A
}
i=z
goto f
z:C=0
goto y
r:f= *_i32(a,uint32(b)+80)
D= *_i32(a,uint32(f))
if D==1{goto B
}
*_i32(a,uint32(f))=D-1
p= *_i32(a,uint32(b)+80)
q= *_i32(a,uint32(p)+8)
E= *_i32(a,uint32(p)+16)
*_i32(a,uint32(b)+88)=E
ad= *_i32(a,uint32(p)+12)
*_i32(a,uint32(b)+84)=ad
*_i32(a,uint32(b)+80)=q
if E&65280==0{goto c
}
ae= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ae+1
goto c
B:ag= *_i64(a,uint32(f)+8)
ab= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+88)=ab
*_i64(a,uint32(b)+80)=ag
Fn11458(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
goto c
}
func Fn8768(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,A,b,B,j,C,e,D,E,k,l,F,n,f,G,H int32
var o,p,I,q,r,s,t,u,v,J,g,w,x,y,d,K int32
var h,L,N,O,c,P,Q,R,S,T,U,z int32
i=0
A=m.G0
b=A-128
m.G0=b
B= *_i32(a,uint32(l0)+28)
if B!=2{goto d
}
e=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==6{goto e
}
k=1
l=Fn11520(m,e,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if l==0{q=e
r=k
goto f
}
n=l
g:f=l0- -64
G=int32(*_u8(a,uint32(l0)+72))
if G==6{goto h
}
o=2
p=Fn11520(m,f,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if p!=0{g=p
goto c
}
q=f
r=o
f:s=4
t=q
u=r
v=9
i:Fn11503(m,v,u,0,s,t)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b+128
return
c:w=0
*_u8(a,uint32(b))=uint8(w)
x= *_i32(a,uint32(g)+16)
*_u8(a,uint32(b)+123)=uint8(w)
base.MemoryFill(m,b|1,int32(36),int32(122))
y=123
if uint32(y)<=uint32(x){goto j
}
d=x
k:if d!=0{goto l
}
m:K=0
*_u8(a,uint32(d+b))=uint8(K)
h=Fn8767(m,n+20,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if h==0{goto n
}
*_i32(a,uint32(l1))=h
U= *_i32(a,uint32(h)+4)
if U&64!=0{goto o
}
z=262
p: *_i32(a,uint32(l1)+8)=z
goto b
d:j=2
Fn11502(m,j,j)
a=m.M
C=m.ExcPending
if C==0{s=0
t=i
u=i
v=1
goto i
}
a:return
e:E= *_i32(a,uint32(e))
n=E
goto g
h:H= *_i32(a,uint32(f))
g=H
goto c
j:d=y
goto k
l:base.MemoryCopy(m,b,g+20,d)
goto m
n:N=int32(*_u8(a,uint32(b)+1))
O=int32(*_u8(a,uint32(b)))
c=Fn11436(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(c)+16)=2
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
if O!=42{goto q
}
if N&255==48{Q=0
*_u8(a,uint32(c)+22)=uint8(Q)
R=12586
*_u16(a,uint32(c)+20)=uint16(R)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
goto b
}
q:S=0
*_u8(a,uint32(c)+22)=uint8(S)
T=12330
*_u16(a,uint32(c)+20)=uint16(T)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
goto b
o:z=6
goto p
}
func Fn8780(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,X,e,u,Y,v,Z,l,aa,w,x,ab,ac,n,ad,i int32
var ae,y,z,A,B,C,D,af,ag,ah,o,ai,j,aj,ak,al int32
var d,f,E,am,an,ao,p,q,k,ap,aq,F,G,H,ar,I int32
var as,J,K,r,L,N,g,at,au,av,aw,ax,ay,az,aA,h int32
var s,O,P,Q,R,S,aB,aC,aD,aE,aF,b,aG,T,aH,U int32
var aI,c,aJ,V,aK,W,aL int32
_,_=aw,ax
t=0
X=m.G0
e=X-16
m.G0=e
u=1
Y= *_i32(a,uint32(l0)+28)
if Y!=u{goto j
}
l=l0+48
aa=int32(*_u8(a,uint32(l0)+56))
if aa!=6{goto k
}
ac= *_i32(a,uint32(l))
n=ac
l:ad= *_i32(a,uint32(n)+16)
i=n+20
ae=Fn37997(m,i)
a=m.M
if ad==ae{goto m
}
y=1
z=9
n:A=l
B=z
C=y
D=16
o:Fn11503(m,B,C,0,D,A)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c:m.G0=e+16
return
m:ag=Fn10881(m,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto p
}
o=0
ai=m.G0
j=ai-4096
m.G0=j
aj=int32(*_u8(a,uint32(i)))
if aj==o{goto q
}
ak=Fn37794(m,i,j)
a=m.M
if ak==0{s= -1
goto f
}
al=m.G0
d=al-160
m.G0=d
f= -1
E=Fn14097(m,j,d+156,28254672,28254676,1)
a=m.M
if E==f{h=f
goto b
}
am= *(*int32)(unsafe.Add(a,_consts[42]))
an=Fn37762(m,E,am,d+8,0)
a=m.M
if an== -1{h=f
goto b
}
ao= *_i32(a,uint32(d)+32)
if ao&61440!=16384{goto r
}
p= *_i32(a,uint32(d)+156)
q=Fn37997(m,p)
a=m.M
k= *(*int32)(unsafe.Add(a,_consts[42]))
ap=int32(*_u8(a,uint32(k)))
if ap!=46{goto g
}
aq=int32(*_u8(a,uint32(k)+1))
if aq!=0{goto g
}
F=1
G=q+F
J=G
K=G
r=o
L=F
N=0
s:g=Fn38022(m,J+N+1)
a=m.M
if g==0{goto t
}
at=47
*_u8(a,uint32(g))=uint8(at)
au=Fn37991(m,g+1,p)
a=m.M
if r!=0{goto u
}
v:if L==0{goto w
}
x:ax=27962932
ay= *(*int32)(unsafe.Add(a,_consts[43]))
*(*int32)(unsafe.Add(a,_consts[43]))=g
az=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if az!=0{goto y
}
z:aA=1
*(*uint8)(unsafe.Add(a,_consts[44]))=uint8(aA)
h=0
b:m.G0=d+160
s=h
f:m.G0=j+4096
if s!=0{goto A
}
b= *(*int32)(unsafe.Add(a,_consts[45]))
if b==0{goto h
}
aG=int32(*_u8(a,uint32(b)+20))
if aG==47{goto h
}
T= *_i32(a,uint32(b)+4)
if T&64!=0{goto d
}
aH= *_i32(a,uint32(b))
U=aH-1
*_i32(a,uint32(b))=U
if U!=0{goto d
}
if T&128!=0{goto B
}
Fn11415(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[45]))=0
h:c= *(*int32)(unsafe.Add(a,_consts[46]))
if c==0{goto i
}
aJ=int32(*_u8(a,uint32(c)+20))
if aJ==47{goto i
}
V= *_i32(a,uint32(c)+4)
if V&64!=0{goto e
}
aK= *_i32(a,uint32(c))
W=aK-1
*_i32(a,uint32(c))=W
if W!=0{goto e
}
if V&128!=0{goto C
}
Fn11415(m,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
e: *(*int32)(unsafe.Add(a,_consts[46]))=0
i: *_i32(a,uint32(l1)+8)=3
goto c
j:v=1
Fn11502(m,v,v)
a=m.M
Z=m.ExcPending
if Z==0{A=t
B=u
C=t
D=0
goto o
}
a:return
k:w=1
x=Fn11520(m,l,w)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if x!=0{n=x
goto l
}
y=w
z=9
goto n
p: *_i32(a,uint32(l1)+8)=2
goto c
q: *(*int32)(unsafe.Add(a,_consts[16]))=44
s= -1
goto f
r: *(*int32)(unsafe.Add(a,_consts[16]))=54
h=f
goto b
g:H=q+1
ar=int32(*_u8(a,uint32(p)))
I=base.B2i32(ar!=0)
as=Fn37997(m,k)
a=m.M
J=H+I
K=H
r=I
L=o
N=as
goto s
t: *(*int32)(unsafe.Add(a,_consts[16]))=48
h=f
goto b
u:av=47
*_u8(a,uint32(g+K))=uint8(av)
goto v
w:aw=Fn37991(m,au+q+r,k)
a=m.M
goto x
y:Fn38023(m,ay)
a=m.M
goto z
A:O= *(*int32)(unsafe.Add(a,_consts[16]))
P= *(*int32)(unsafe.Add(a,_consts[17]))
if P==0{goto D
}
R=P
E:if uint32(O)<=76{goto F
}
S=0
G:aB=int32(*_u16(a,uint32(S<<1)+uint32(_consts[18])))
aC= *_i32(a,uint32(R)+20)
aD=Fn37851(m,aB+26781896,aC)
a=m.M
*_i32(a,uint32(e))=aD
aE= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(e)+4)=aE
Fn10898(m,0,2,9537900,e)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
D:Q=28255024
*(*int32)(unsafe.Add(a,_consts[17]))=Q
R=Q
goto E
F:S=O
goto G
B:Fn38023(m,b)
a=m.M
goto d
C:Fn38023(m,c)
a=m.M
goto e
}
func Fn8788(m*base.Module,l0 int32,l1 int32){a:=m.M
var bz,fg,d,bA,fh,bB,fi,aL,fj,bC,bD,fk,fl,B,fm,e int32
var fn,bE,bF,bG,bH,bI,fo,f,k,fp,q,bJ,aM,bK,fq,bL int32
var X,C,bM,fr,aN,bN,bO,bP,Y,fs,bQ,bR,aO,bS,ft,bT int32
var Z,D,bU,fu,aP,bV,bW,bX,aa,fv,bY,bZ,aQ,b0,fw,b1 int32
var ab,E,b2,fx,aR,b3,b4,b5,ac,fy,b6,b7,aS,b8,fz,b9 int32
var ad,F,ca,fA,aT,cb,cc,cd,fB,ce,fC,cf,o,s,aU,u int32
var cg,ch,ci,cj,aV,ck,cl,cm,aW,cn,co,cp,cq,cr,cs,ct int32
var cu,cv,cw,cx,cy,cz,cA,cB,ae,af,aX,ag,aY,cC,cD,fD int32
var aZ,cE,cF,G,ah,ai,a0,cG,a1,cH,cI,cJ,cK,cL,v,aj int32
var cM,g,fE,cN,fF,cO,fG,cP,fH,cQ,fI,cR,fJ,cS,fK,cT int32
var fL,fM,cU,cV,cW,l,cX,a2,cY,fN,cZ,ak,H,c0,fO,a3 int32
var c1,c2,c3,al,fP,c4,c5,a4,c6,fQ,c7,am,I,c8,fR,a5 int32
var c9,da,db,an,fS,dc,dd,a6,de,fT,df,ao,J,dg,fU,a7 int32
var dh,di,dj,ap,fV,dk,dl,a8,dm,fW,dn,aq,K,do,fX,a9 int32
var dp,dq,dr,fY,b,w,fZ,ds,f0,f1,h,i,f2,r,dt,ba int32
var du,f3,dv,ar,L,dw,f4,bb,dx,dy,dz,as,f5,dA,dB,bc int32
var dC,f6,dD,at,N,dE,f7,bd,dF,dG,dH,au,f8,dI,dJ,be int32
var dK,f9,dL,av,O,dM,ga,bf,dN,dO,dP,aw,gb,dQ,dR,bg int32
var dS,gc,dT,ax,P,dU,gd,bh,dV,dW,dX,ge,dY,gf,dZ,p int32
var t,bi,x,d0,d1,d2,d3,bj,d4,d5,d6,bk,d7,d8,d9,ea int32
var eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,ay,az,bl,aA,bm int32
var em,en,gg,bn,eo,ep,Q,aB,aC,bo,eq,bp,er,es,et,eu int32
var ev,y,aD,ew,j,gh,ex,gi,ey,gj,ez,gk,eA,gl,eB,gm int32
var eC,gn,eD,gp,gq,eE,eF,eG,n,eH,bq,eI,gr,eJ,aE,R int32
var eK,gs,br,eL,eM,eN,aF,gt,eO,eP,bs,eQ,gu,eR,aG,S int32
var eS,gv,bt,eT,eU,eV,aH,gw,eW,eX,bu,eY,gx,eZ,aI,T int32
var e0,gy,bv,e1,e2,e3,aJ,gz,e4,e5,bw,e6,gA,e7,aK,U int32
var e8,gB,bx,e9,fa,fb,gC,c,z,gD,fc,gE,gF,fd,by,V int32
var W,gG,fe,gH,ff,gI int32
var A int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=fr,fu,fx,fA,fO,fR,fU,fX,f4,f7,ga,gd,gs,gv,gy,gB
bz=0
fg=m.G0
d=fg-304
m.G0=d
bA=1
fh= *_i32(a,uint32(l0)+28)
if fh!=bA{goto s
}
aL=l0+48
fj=int32(*_u8(a,uint32(l0)+56))
if fj!=6{goto t
}
fl= *_i32(a,uint32(aL))
B=fl
u:fm= *_i32(a,uint32(B)+16)
e=B+20
fn=Fn37997(m,e)
a=m.M
if fm==fn{goto v
}
bE=1
w:bF=aL
bG=9
bH=bE
bI=16
x:Fn11503(m,bG,bH,0,bI,bF)
a=m.M
fo=m.ExcPending
if fo!=0{goto c
}
j:m.G0=d+304
return
v:A=0
*_i64(a,uint32(d)+288)=A
*_i64(a,uint32(d)+296)=A
*_i64(a,uint32(d)+256)=A
*_i64(a,uint32(d)+264)=A
*_i64(a,uint32(d)+272)=A
*_i64(a,uint32(d)+280)=A
f=d+256|8
k=0
fp=m.G0
q=fp-16
switch int32(1){case 0:goto y
case 1:goto z
default:}
*(*int32)(unsafe.Add(a,_consts[16]))=5
w= -1
d:if w!=0{goto A
}
h=d+288|4
i=0
f2=m.G0
r=f2-16
switch i{case 0:goto B
case 1:goto C
default:}
*(*int32)(unsafe.Add(a,_consts[16]))=5
z= -1
e:if z==0{goto D
}
gD=1
*_u16(a,uint32(d)+288)=uint16(gD)
fc=0
gE=Fn14056(m,d+288,d,255,fc,fc,8)
a=m.M
gF=m.ExcPending
if gF!=0{goto c
}
fd=gE
E:if fd!=0{goto F
}
by=d
G:V=Fn37997(m,by)
a=m.M
W=Fn11462(m,(V+28)&-8)
a=m.M
gG=m.ExcPending
if gG!=0{goto c
}
*_i32(a,uint32(W)+16)=V
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
fe=W+20
if V!=0{goto H
}
I:gH=0
*_u8(a,uint32(V+fe))=uint8(gH)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=W
goto j
s:bB=1
Fn11502(m,bB,bB)
a=m.M
fi=m.ExcPending
if fi==0{bF=bz
bG=bA
bH=bz
bI=0
goto x
}
c:return
t:bC=1
bD=Fn11520(m,aL,bC)
a=m.M
fk=m.ExcPending
if fk!=0{goto c
}
if bD!=0{B=bD
goto u
}
bE=bC
goto w
D:ff=0
Fn10898(m,ff,2,8545489,ff)
a=m.M
gI=m.ExcPending
if gI!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
goto j
a:w=b
goto d
z:ce=int32(*_u8(a,uint32(e)))
if ce==58{goto J
}
cf=e
K:o=0
s=cf
aU=ce
u= -1
L:cg=0
if base.B2i32(aU&255==58)&base.B2i32(u<cg)==cg{goto M
}
aW=1
cn=0
*_u16(a,uint32(q|o&7<<(uint(aW)%32)))=uint16(cn)
co=s+aW
cp=int32(*_u8(a,uint32(s)+1))
if cp==cn{goto N
}
if o!=7{cU=cp
cV=co
cW=o
goto k
}
O:w=0
goto d
y:bJ=int32(*_i8(a,uint32(e)))
aM=bJ-48
if 9<uint32(aM){b=k
goto a
}
bK=int32(*_i8(a,uint32(e)+1))
if 9<uint32(bK-48){goto P
}
if bJ==48{b=k
goto a
}
fq=int32(*_i8(a,uint32(e)+2))
bL=48
X=fq-bL
C=10
bM=aM*C+bK-bL
fr=base.B2i32(uint32(X)<uint32(C))
if uint32(X)<uint32(C){goto Q
}
aN=bM
R:if 255<uint32(aN){b=k
goto a
}
if uint32(X)<uint32(C){goto S
}
bN=2
T:bO=aN
bP=bN
U: *_u8(a,uint32(f))=uint8(bO)
Y=e+bP
fs=int32(*_u8(a,uint32(Y)))
if fs!=46{b=k
goto a
}
bQ=Y+1
bR=int32(*_i8(a,uint32(bQ)))
aO=bR-48
if 9<uint32(aO){b=k
goto a
}
bS=int32(*_i8(a,uint32(Y)+2))
if 9<uint32(bS-48){goto V
}
if bR==48{b=k
goto a
}
ft=int32(*_i8(a,uint32(Y)+3))
bT=48
Z=ft-bT
D=10
bU=aO*D+bS-bT
fu=base.B2i32(uint32(Z)<uint32(D))
if uint32(Z)<uint32(D){goto W
}
aP=bU
X:if 255<uint32(aP){b=k
goto a
}
if uint32(Z)<uint32(D){goto Y
}
bV=2
Z:bW=aP
bX=bV
aa: *_u8(a,uint32(f)+1)=uint8(bW)
aa=bX+bQ
fv=int32(*_u8(a,uint32(aa)))
if fv!=46{b=k
goto a
}
bY=aa+1
bZ=int32(*_i8(a,uint32(bY)))
aQ=bZ-48
if 9<uint32(aQ){b=k
goto a
}
b0=int32(*_i8(a,uint32(aa)+2))
if 9<uint32(b0-48){goto ab
}
if bZ==48{b=k
goto a
}
fw=int32(*_i8(a,uint32(aa)+3))
b1=48
ab=fw-b1
E=10
b2=aQ*E+b0-b1
fx=base.B2i32(uint32(ab)<uint32(E))
if uint32(ab)<uint32(E){goto ac
}
aR=b2
ad:if 255<uint32(aR){b=k
goto a
}
if uint32(ab)<uint32(E){goto ae
}
b3=2
af:b4=aR
b5=b3
ag: *_u8(a,uint32(f)+2)=uint8(b4)
ac=b5+bY
fy=int32(*_u8(a,uint32(ac)))
if fy!=46{b=k
goto a
}
b6=ac+1
b7=int32(*_i8(a,uint32(b6)))
aS=b7-48
if 9<uint32(aS){b=k
goto a
}
b8=int32(*_i8(a,uint32(ac)+2))
if uint32(b8-48)<=9{goto ah
}
cc=aS
cd=1
ai: *_u8(a,uint32(f)+3)=uint8(cc)
fB=int32(*_u8(a,uint32(b6+cd)))
w=base.B2i32(fB==0)
goto d
P:bO=aM
bP=1
goto U
Q:aN=X+bM*C
goto R
S:bN=3
goto T
V:bW=aO
bX=1
goto aa
W:aP=Z+bU*D
goto X
Y:bV=3
goto Z
ab:b4=aQ
b5=1
goto ag
ac:aR=ab+b2*E
goto ad
ae:b3=3
goto af
ah:if b7==48{b=k
goto a
}
fz=int32(*_i8(a,uint32(ac)+3))
b9=48
ad=fz-b9
F=10
ca=aS*F+b8-b9
fA=base.B2i32(uint32(ad)<uint32(F))
if uint32(ad)<uint32(F){goto aj
}
aT=ca
ak:if 255<uint32(aT){b=k
goto a
}
if uint32(ad)<uint32(F){goto al
}
cb=2
am:cc=aT
cd=cb
goto ai
aj:aT=ad+ca*F
goto ak
al:cb=3
goto am
J:fC=int32(*_u8(a,uint32(e)+1))
if fC==58{cf=B+21
goto K
}
w=0
goto d
an:l=0
cX=int32(*_i8(a,uint32(v)))
a2=cX-48
if 9<uint32(a2){b=l
goto a
}
cY=int32(*_i8(a,uint32(v)+1))
if 9<uint32(cY-48){goto ao
}
if cX==48{b=l
goto a
}
fN=int32(*_i8(a,uint32(v)+2))
cZ=48
ak=fN-cZ
H=10
c0=a2*H+cY-cZ
fO=base.B2i32(uint32(ak)<uint32(H))
if uint32(ak)<uint32(H){goto ap
}
a3=c0
aq:if 255<uint32(a3){b=l
goto a
}
if uint32(ak)<uint32(H){goto ar
}
c1=2
as:c2=a3
c3=c1
at: *_u8(a,uint32(f)+12)=uint8(c2)
al=v+c3
fP=int32(*_u8(a,uint32(al)))
if fP!=46{b=l
goto a
}
c4=al+1
c5=int32(*_i8(a,uint32(c4)))
a4=c5-48
if 9<uint32(a4){b=l
goto a
}
c6=int32(*_i8(a,uint32(al)+2))
if 9<uint32(c6-48){goto au
}
if c5==48{b=l
goto a
}
fQ=int32(*_i8(a,uint32(al)+3))
c7=48
am=fQ-c7
I=10
c8=a4*I+c6-c7
fR=base.B2i32(uint32(am)<uint32(I))
if uint32(am)<uint32(I){goto av
}
a5=c8
aw:if 255<uint32(a5){b=l
goto a
}
if uint32(am)<uint32(I){goto ax
}
c9=2
ay:da=a5
db=c9
az: *_u8(a,uint32(f)+13)=uint8(da)
an=db+c4
fS=int32(*_u8(a,uint32(an)))
if fS!=46{b=l
goto a
}
dc=an+1
dd=int32(*_i8(a,uint32(dc)))
a6=dd-48
if 9<uint32(a6){b=l
goto a
}
de=int32(*_i8(a,uint32(an)+2))
if 9<uint32(de-48){goto aA
}
if dd==48{b=l
goto a
}
fT=int32(*_i8(a,uint32(an)+3))
df=48
ao=fT-df
J=10
dg=a6*J+de-df
fU=base.B2i32(uint32(ao)<uint32(J))
if uint32(ao)<uint32(J){goto aB
}
a7=dg
aC:if 255<uint32(a7){b=l
goto a
}
if uint32(ao)<uint32(J){goto aD
}
dh=2
aE:di=a7
dj=dh
aF: *_u8(a,uint32(f)+14)=uint8(di)
ap=dj+dc
fV=int32(*_u8(a,uint32(ap)))
if fV!=46{b=l
goto a
}
dk=ap+1
dl=int32(*_i8(a,uint32(dk)))
a8=dl-48
if 9<uint32(a8){b=l
goto a
}
dm=int32(*_i8(a,uint32(ap)+2))
if uint32(dm-48)<=9{goto aG
}
dq=a8
dr=1
aH: *_u8(a,uint32(f)+15)=uint8(dq)
fY=int32(*_u8(a,uint32(dk+dr)))
b=base.B2i32(fY==0)
goto a
k:o=o+1
s=cV
aU=cU
u=cW
goto L
aI:fM=int32(*_u8(a,uint32(aX)+1))
cU=fM
cV=aX+1
cW=u
goto k
f:cM=int32(*_u16(a,uint32(q)))
g=8
fE=cM<<(uint(g)%32)|int32(uint32(cM)>>(uint(g)%32))
*_u16(a,uint32(f))=uint16(fE)
cN=int32(*_u16(a,uint32(q)+2))
fF=cN<<(uint(g)%32)|int32(uint32(cN)>>(uint(g)%32))
*_u16(a,uint32(f)+2)=uint16(fF)
cO=int32(*_u16(a,uint32(q)+4))
fG=cO<<(uint(g)%32)|int32(uint32(cO)>>(uint(g)%32))
*_u16(a,uint32(f)+4)=uint16(fG)
cP=int32(*_u16(a,uint32(q)+6))
fH=cP<<(uint(g)%32)|int32(uint32(cP)>>(uint(g)%32))
*_u16(a,uint32(f)+6)=uint16(fH)
cQ=int32(*_u16(a,uint32(q)+8))
fI=cQ<<(uint(g)%32)|int32(uint32(cQ)>>(uint(g)%32))
*_u16(a,uint32(f)+8)=uint16(fI)
cR=int32(*_u16(a,uint32(q)+10))
fJ=cR<<(uint(g)%32)|int32(uint32(cR)>>(uint(g)%32))
*_u16(a,uint32(f)+10)=uint16(fJ)
cS=int32(*_u16(a,uint32(q)+12))
fK=cS<<(uint(g)%32)|int32(uint32(cS)>>(uint(g)%32))
*_u16(a,uint32(f)+12)=uint16(fK)
cT=int32(*_u16(a,uint32(q)+14))
fL=cT<<(uint(g)%32)|int32(uint32(cT)>>(uint(g)%32))
*_u16(a,uint32(f)+14)=uint16(fL)
if aj==0{goto an
}
w=1
goto d
l:cG=1
a1=q+a0<<(uint(cG)%32)
cH=(G-a0)<<(uint(cG)%32)+2
if cH!=0{goto aJ
}
aK:if 6<G{v=ah
aj=ai
goto f
}
cI=1
cJ=7-G
if cJ<=cI{goto aL
}
cK=cJ
aM:cL=cK<<1
if cL==0{v=ah
aj=ai
goto f
}
base.MemoryFill(m,a1,int32(0),cL)
v=ah
aj=ai
goto f
g: *_u16(a,uint32(q|o&7<<1))=uint16(ae)
aX=s+af
ag=int32(*_u8(a,uint32(aX)))
if ag==0{goto aN
}
aY=0
if o==7{b=aY
goto a
}
if ag==58{goto aI
}
if ag!=46{b=aY
goto a
}
if base.B2i32(u<0)&base.B2i32(uint32(o)<=5)!=0{b=aY
goto a
}
cC=1
cD=o+cC
fD=0
*_u16(a,uint32(q|cD&7<<(uint(cC)%32)))=uint16(fD)
aZ=cD
m:cE=0
cF=base.B2i32(ag==cE)
if u<cE{v=s
aj=cF
goto f
}
G=aZ
ah=s
ai=cF
a0=u
goto l
n:cr=4
cs=cq+aV<<(uint(cr)%32)
ct=int32(*_i8(a,uint32(s)+2))
cu=ct-48
if 10<=uint32(cu){goto aO
}
cw=cu
aP:cx=cs<<(uint(cr)%32)+cw
cy=int32(*_i8(a,uint32(s)+3))
cz=cy-48
if 10<=uint32(cz){goto aQ
}
cB=cz
aR:ae=cx<<4+cB
af=4
goto g
aS:cq=cm-87
goto n
M:ch=base.I32_extend8_s(aU)
ci=ch-48
if 10<=uint32(ci){goto aT
}
aV=ci
aU:ck=int32(*_i8(a,uint32(s)+1))
cl=ck-48
if uint32(cl)<10{cq=cl
goto n
}
cm=ck|32
if uint32(cm-97)<=5{goto aS
}
ae=aV
af=1
goto g
aT:cj=ch|32
if 5<uint32(cj-97){goto O
}
aV=cj-87
goto aU
N:G=o
ah=co
ai=aW
a0=o
goto l
aV:ae=cx
af=3
goto g
aW:ae=cs
af=2
goto g
aO:cv=ct|32
if 5<uint32(cv-97){goto aW
}
cw=cv-87
goto aP
aQ:cA=cy|32
if 5<uint32(cA-97){goto aV
}
cB=cA-87
goto aR
aN:if 0<=u{aZ=o
goto m
}
if o==7{aZ=o
goto m
}
w=0
goto d
aJ:base.MemoryCopy(m,a1-G<<1+14,a1,cH)
goto aK
aL:cK=cI
goto aM
ao:c2=a2
c3=1
goto at
ap:a3=ak+c0*H
goto aq
ar:c1=3
goto as
au:da=a4
db=1
goto az
av:a5=am+c8*I
goto aw
ax:c9=3
goto ay
aA:di=a6
dj=1
goto aF
aB:a7=ao+dg*J
goto aC
aD:dh=3
goto aE
aG:if dl==48{b=l
goto a
}
fW=int32(*_i8(a,uint32(ap)+3))
dn=48
aq=fW-dn
K=10
do=a8*K+dm-dn
fX=base.B2i32(uint32(aq)<uint32(K))
if uint32(aq)<uint32(K){goto aX
}
a9=do
aY:if 255<uint32(a9){b=l
goto a
}
if uint32(aq)<uint32(K){goto aZ
}
dp=2
a0:dq=a9
dr=dp
goto aH
aX:a9=aq+do*K
goto aY
aZ:dp=3
goto a0
A:fZ=2
*_u16(a,uint32(d)+256)=uint16(fZ)
ds=0
f0=Fn14056(m,d+256,d,255,ds,ds,8)
a=m.M
f1=m.ExcPending
if f1!=0{goto c
}
fd=f0
goto E
b:z=c
goto e
C:dY=int32(*_u8(a,uint32(e)))
if dY==58{goto a1
}
dZ=e
a2:p=0
t=dZ
bi=dY
x= -1
a3:d0=0
if base.B2i32(bi&255==58)&base.B2i32(x<d0)==d0{goto a4
}
bk=1
d7=0
*_u16(a,uint32(r|p&7<<(uint(bk)%32)))=uint16(d7)
d8=t+bk
d9=int32(*_u8(a,uint32(t)+1))
if d9==d7{goto a5
}
if p!=7{eE=d9
eF=d8
eG=p
goto o
}
a6:z=0
goto e
B:dt=int32(*_i8(a,uint32(e)))
ba=dt-48
if 9<uint32(ba){c=i
goto b
}
du=int32(*_i8(a,uint32(e)+1))
if 9<uint32(du-48){goto a7
}
if dt==48{c=i
goto b
}
f3=int32(*_i8(a,uint32(e)+2))
dv=48
ar=f3-dv
L=10
dw=ba*L+du-dv
f4=base.B2i32(uint32(ar)<uint32(L))
if uint32(ar)<uint32(L){goto a8
}
bb=dw
a9:if 255<uint32(bb){c=i
goto b
}
if uint32(ar)<uint32(L){goto ba
}
dx=2
bb:dy=bb
dz=dx
bc: *_u8(a,uint32(h))=uint8(dy)
as=e+dz
f5=int32(*_u8(a,uint32(as)))
if f5!=46{c=i
goto b
}
dA=as+1
dB=int32(*_i8(a,uint32(dA)))
bc=dB-48
if 9<uint32(bc){c=i
goto b
}
dC=int32(*_i8(a,uint32(as)+2))
if 9<uint32(dC-48){goto bd
}
if dB==48{c=i
goto b
}
f6=int32(*_i8(a,uint32(as)+3))
dD=48
at=f6-dD
N=10
dE=bc*N+dC-dD
f7=base.B2i32(uint32(at)<uint32(N))
if uint32(at)<uint32(N){goto be
}
bd=dE
bf:if 255<uint32(bd){c=i
goto b
}
if uint32(at)<uint32(N){goto bg
}
dF=2
bh:dG=bd
dH=dF
bi: *_u8(a,uint32(h)+1)=uint8(dG)
au=dH+dA
f8=int32(*_u8(a,uint32(au)))
if f8!=46{c=i
goto b
}
dI=au+1
dJ=int32(*_i8(a,uint32(dI)))
be=dJ-48
if 9<uint32(be){c=i
goto b
}
dK=int32(*_i8(a,uint32(au)+2))
if 9<uint32(dK-48){goto bj
}
if dJ==48{c=i
goto b
}
f9=int32(*_i8(a,uint32(au)+3))
dL=48
av=f9-dL
O=10
dM=be*O+dK-dL
ga=base.B2i32(uint32(av)<uint32(O))
if uint32(av)<uint32(O){goto bk
}
bf=dM
bl:if 255<uint32(bf){c=i
goto b
}
if uint32(av)<uint32(O){goto bm
}
dN=2
bn:dO=bf
dP=dN
bo: *_u8(a,uint32(h)+2)=uint8(dO)
aw=dP+dI
gb=int32(*_u8(a,uint32(aw)))
if gb!=46{c=i
goto b
}
dQ=aw+1
dR=int32(*_i8(a,uint32(dQ)))
bg=dR-48
if 9<uint32(bg){c=i
goto b
}
dS=int32(*_i8(a,uint32(aw)+2))
if uint32(dS-48)<=9{goto bp
}
dW=bg
dX=1
bq: *_u8(a,uint32(h)+3)=uint8(dW)
ge=int32(*_u8(a,uint32(dQ+dX)))
z=base.B2i32(ge==0)
goto e
a7:dy=ba
dz=1
goto bc
a8:bb=ar+dw*L
goto a9
ba:dx=3
goto bb
bd:dG=bc
dH=1
goto bi
be:bd=at+dE*N
goto bf
bg:dF=3
goto bh
bj:dO=be
dP=1
goto bo
bk:bf=av+dM*O
goto bl
bm:dN=3
goto bn
bp:if dR==48{c=i
goto b
}
gc=int32(*_i8(a,uint32(aw)+3))
dT=48
ax=gc-dT
P=10
dU=bg*P+dS-dT
gd=base.B2i32(uint32(ax)<uint32(P))
if uint32(ax)<uint32(P){goto br
}
bh=dU
bs:if 255<uint32(bh){c=i
goto b
}
if uint32(ax)<uint32(P){goto bt
}
dV=2
bu:dW=bh
dX=dV
goto bq
br:bh=ax+dU*P
goto bs
bt:dV=3
goto bu
a1:gf=int32(*_u8(a,uint32(e)+1))
if gf==58{dZ=B+21
goto a2
}
z=0
goto e
bv:n=0
eH=int32(*_i8(a,uint32(y)))
bq=eH-48
if 9<uint32(bq){c=n
goto b
}
eI=int32(*_i8(a,uint32(y)+1))
if 9<uint32(eI-48){goto bw
}
if eH==48{c=n
goto b
}
gr=int32(*_i8(a,uint32(y)+2))
eJ=48
aE=gr-eJ
R=10
eK=bq*R+eI-eJ
gs=base.B2i32(uint32(aE)<uint32(R))
if uint32(aE)<uint32(R){goto bx
}
br=eK
by:if 255<uint32(br){c=n
goto b
}
if uint32(aE)<uint32(R){goto bz
}
eL=2
bA:eM=br
eN=eL
bB: *_u8(a,uint32(h)+12)=uint8(eM)
aF=y+eN
gt=int32(*_u8(a,uint32(aF)))
if gt!=46{c=n
goto b
}
eO=aF+1
eP=int32(*_i8(a,uint32(eO)))
bs=eP-48
if 9<uint32(bs){c=n
goto b
}
eQ=int32(*_i8(a,uint32(aF)+2))
if 9<uint32(eQ-48){goto bC
}
if eP==48{c=n
goto b
}
gu=int32(*_i8(a,uint32(aF)+3))
eR=48
aG=gu-eR
S=10
eS=bs*S+eQ-eR
gv=base.B2i32(uint32(aG)<uint32(S))
if uint32(aG)<uint32(S){goto bD
}
bt=eS
bE:if 255<uint32(bt){c=n
goto b
}
if uint32(aG)<uint32(S){goto bF
}
eT=2
bG:eU=bt
eV=eT
bH: *_u8(a,uint32(h)+13)=uint8(eU)
aH=eV+eO
gw=int32(*_u8(a,uint32(aH)))
if gw!=46{c=n
goto b
}
eW=aH+1
eX=int32(*_i8(a,uint32(eW)))
bu=eX-48
if 9<uint32(bu){c=n
goto b
}
eY=int32(*_i8(a,uint32(aH)+2))
if 9<uint32(eY-48){goto bI
}
if eX==48{c=n
goto b
}
gx=int32(*_i8(a,uint32(aH)+3))
eZ=48
aI=gx-eZ
T=10
e0=bu*T+eY-eZ
gy=base.B2i32(uint32(aI)<uint32(T))
if uint32(aI)<uint32(T){goto bJ
}
bv=e0
bK:if 255<uint32(bv){c=n
goto b
}
if uint32(aI)<uint32(T){goto bL
}
e1=2
bM:e2=bv
e3=e1
bN: *_u8(a,uint32(h)+14)=uint8(e2)
aJ=e3+eW
gz=int32(*_u8(a,uint32(aJ)))
if gz!=46{c=n
goto b
}
e4=aJ+1
e5=int32(*_i8(a,uint32(e4)))
bw=e5-48
if 9<uint32(bw){c=n
goto b
}
e6=int32(*_i8(a,uint32(aJ)+2))
if uint32(e6-48)<=9{goto bO
}
fa=bw
fb=1
bP: *_u8(a,uint32(h)+15)=uint8(fa)
gC=int32(*_u8(a,uint32(e4+fb)))
c=base.B2i32(gC==0)
goto b
o:p=p+1
t=eF
bi=eE
x=eG
goto a3
bQ:gq=int32(*_u8(a,uint32(bl)+1))
eE=gq
eF=bl+1
eG=x
goto o
h:ew=int32(*_u16(a,uint32(r)))
j=8
gh=ew<<(uint(j)%32)|int32(uint32(ew)>>(uint(j)%32))
*_u16(a,uint32(h))=uint16(gh)
ex=int32(*_u16(a,uint32(r)+2))
gi=ex<<(uint(j)%32)|int32(uint32(ex)>>(uint(j)%32))
*_u16(a,uint32(h)+2)=uint16(gi)
ey=int32(*_u16(a,uint32(r)+4))
gj=ey<<(uint(j)%32)|int32(uint32(ey)>>(uint(j)%32))
*_u16(a,uint32(h)+4)=uint16(gj)
ez=int32(*_u16(a,uint32(r)+6))
gk=ez<<(uint(j)%32)|int32(uint32(ez)>>(uint(j)%32))
*_u16(a,uint32(h)+6)=uint16(gk)
eA=int32(*_u16(a,uint32(r)+8))
gl=eA<<(uint(j)%32)|int32(uint32(eA)>>(uint(j)%32))
*_u16(a,uint32(h)+8)=uint16(gl)
eB=int32(*_u16(a,uint32(r)+10))
gm=eB<<(uint(j)%32)|int32(uint32(eB)>>(uint(j)%32))
*_u16(a,uint32(h)+10)=uint16(gm)
eC=int32(*_u16(a,uint32(r)+12))
gn=eC<<(uint(j)%32)|int32(uint32(eC)>>(uint(j)%32))
*_u16(a,uint32(h)+12)=uint16(gn)
eD=int32(*_u16(a,uint32(r)+14))
gp=eD<<(uint(j)%32)|int32(uint32(eD)>>(uint(j)%32))
*_u16(a,uint32(h)+14)=uint16(gp)
if aD==0{goto bv
}
z=1
goto e
p:eq=1
bp=r+bo<<(uint(eq)%32)
er=(Q-bo)<<(uint(eq)%32)+2
if er!=0{goto bR
}
bS:if 6<Q{y=aB
aD=aC
goto h
}
es=1
et=7-Q
if et<=es{goto bT
}
eu=et
bU:ev=eu<<1
if ev==0{y=aB
aD=aC
goto h
}
base.MemoryFill(m,bp,int32(0),ev)
y=aB
aD=aC
goto h
i: *_u16(a,uint32(r|p&7<<1))=uint16(ay)
bl=t+az
aA=int32(*_u8(a,uint32(bl)))
if aA==0{goto bV
}
bm=0
if p==7{c=bm
goto b
}
if aA==58{goto bQ
}
if aA!=46{c=bm
goto b
}
if base.B2i32(x<0)&base.B2i32(uint32(p)<=5)!=0{c=bm
goto b
}
em=1
en=p+em
gg=0
*_u16(a,uint32(r|en&7<<(uint(em)%32)))=uint16(gg)
bn=en
q:eo=0
ep=base.B2i32(aA==eo)
if x<eo{y=t
aD=ep
goto h
}
Q=bn
aB=t
aC=ep
bo=x
goto p
r:eb=4
ec=ea+bj<<(uint(eb)%32)
ed=int32(*_i8(a,uint32(t)+2))
ee=ed-48
if 10<=uint32(ee){goto bW
}
eg=ee
bX:eh=ec<<(uint(eb)%32)+eg
ei=int32(*_i8(a,uint32(t)+3))
ej=ei-48
if 10<=uint32(ej){goto bY
}
el=ej
bZ:ay=eh<<4+el
az=4
goto i
b0:ea=d6-87
goto r
a4:d1=base.I32_extend8_s(bi)
d2=d1-48
if 10<=uint32(d2){goto b1
}
bj=d2
b2:d4=int32(*_i8(a,uint32(t)+1))
d5=d4-48
if uint32(d5)<10{ea=d5
goto r
}
d6=d4|32
if uint32(d6-97)<=5{goto b0
}
ay=bj
az=1
goto i
b1:d3=d1|32
if 5<uint32(d3-97){goto a6
}
bj=d3-87
goto b2
a5:Q=p
aB=d8
aC=bk
bo=p
goto p
b3:ay=eh
az=3
goto i
b4:ay=ec
az=2
goto i
bW:ef=ed|32
if 5<uint32(ef-97){goto b4
}
eg=ef-87
goto bX
bY:ek=ei|32
if 5<uint32(ek-97){goto b3
}
el=ek-87
goto bZ
bV:if 0<=x{bn=p
goto q
}
if p==7{bn=p
goto q
}
z=0
goto e
bR:base.MemoryCopy(m,bp-Q<<1+14,bp,er)
goto bS
bT:eu=es
goto bU
bw:eM=bq
eN=1
goto bB
bx:br=aE+eK*R
goto by
bz:eL=3
goto bA
bC:eU=bs
eV=1
goto bH
bD:bt=aG+eS*S
goto bE
bF:eT=3
goto bG
bI:e2=bu
e3=1
goto bN
bJ:bv=aI+e0*T
goto bK
bL:e1=3
goto bM
bO:if e5==48{c=n
goto b
}
gA=int32(*_i8(a,uint32(aJ)+3))
e7=48
aK=gA-e7
U=10
e8=bw*U+e6-e7
gB=base.B2i32(uint32(aK)<uint32(U))
if uint32(aK)<uint32(U){goto b5
}
bx=e8
b6:if 255<uint32(bx){c=n
goto b
}
if uint32(aK)<uint32(U){goto b7
}
e9=2
b8:fa=bx
fb=e9
goto bP
b5:bx=aK+e8*U
goto b6
b7:e9=3
goto b8
F:by=e
goto G
H:base.MemoryCopy(m,fe,by,V)
goto I
}
func Fn8839(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,F,g,G,o,p,H,q,h,I,J,r,i,K,s int32
var t,L,u,j,N,O,v,w,x,y,P,Q,R,S,T,z int32
var A,U,b,k,B,V,W,X,Y,Z,aa,ab,C,ac,D,E int32
var c,d,e,f,ad int32
l=0
n= *_i32(a,uint32(l0)+28)
if n&-2!=2{goto i
}
g=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G!=6{goto j
}
q= *_i32(a,uint32(g))
if q!=0{h=q
goto c
}
r=0
k:i=l0- -64
K=int32(*_u8(a,uint32(l0)+72))
if K!=6{goto l
}
u= *_i32(a,uint32(i))
if u!=0{j=u
goto d
}
v=0
m:if n==2{goto e
}
w=l0+80
x=9
y=int32(*_u8(a,uint32(l0)+88))
if y!=x{goto n
}
Fn11185(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[47]))
R=Fn13505(m,w,8450230,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b=R
f:k=r+20
B=0
V=Fn11236(m,k,B,B)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=27830676{goto g
}
X=Fn10881(m,k)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto g
}
Fn11186(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
b:Fn11503(m,d,e,0,f,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return
i:Fn11502(m,2,3)
a=m.M
F=m.ExcPending
if F==0{c=l
d=1
e=l
f=0
goto b
}
a:return
h:c=D
d=9
e=E
f=16
goto b
c:I= *_i32(a,uint32(h)+16)
J=Fn37997(m,h+20)
a=m.M
if I==J{r=h
goto k
}
c=g
d=9
e=1
f=16
goto b
j:o=1
p=Fn11520(m,g,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if p!=0{h=p
goto c
}
D=g
E=o
goto h
d:N= *_i32(a,uint32(j)+16)
O=Fn37997(m,j+20)
a=m.M
if N==O{v=j
goto m
}
c=i
d=9
e=2
f=16
goto b
l:s=2
t=Fn11520(m,i,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if t==0{D=i
E=s
goto h
}
j=t
goto d
e:Fn11185(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[48]))
if z!=0{b=z
goto f
}
A=Fn11243(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[48]))=A
b=A
goto f
n:if y==1{goto e
}
c=w
d=x
e=3
f=15
goto b
g:aa=Fn8840(m,k,v+20,0,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto o
}
C=3
p: *_i32(a,uint32(l1)+8)=C
Fn11186(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return
o:C=2
goto p
}
func Fn9244(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,E,l,F,n,e,G,H,o,p,I,q,r,s,t,J int32
var f,g,u,K,c,b,L,d,h,i,v,w,x,y,j,z int32
var A,B,N,C,O,P,D,Q int32
k=1
E= *_i32(a,uint32(l0)+28)
if E!=k{goto e
}
e=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==6{goto f
}
o=1
p=Fn11520(m,e,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if p!=0{f=p
goto b
}
q=o
r=9
s=e
t=4
g:Fn11503(m,r,q,0,t,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
b:g= *_i32(a,uint32(f)+16)
if g&1!=0{goto h
}
c=int32(uint32(g)>>1)
b=Fn11462(m,(c+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
if g!=0{goto i
}
c: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
O=0
*_u8(a,uint32(b+20+c))=uint8(O)
return
e:l=1
Fn11502(m,l,l)
a=m.M
F=m.ExcPending
if F==0{n=0
q=n
r=k
s=0
t=n
goto g
}
a:return
f:H= *_i32(a,uint32(e))
f=H
goto b
h:u=0
Fn10898(m,u,2,8825249,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:Fn11415(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
D=0
Fn10898(m,D,2,8848961,D)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
i:d=f+21
h=0
j:i=int32(*_u8(a,uint32(d-1)))
v=i&223
w=v-65^(v-71)
x=31
if int32(uint32(w)>>(uint(x)%32))|(i^48-10)>>(uint(x)%32)==0{goto d
}
y=int32(*_u8(a,uint32(d)))
j=y&223
z=j-65^(j-71)
A=31
if int32(uint32(z)>>(uint(A)%32))|(y^48-10)>>(uint(A)%32)==0{goto d
}
B=31
N=j+z>>(uint(B)%32)&217-16|(w>>(uint(B)%32)&9+i)<<4
*_u8(a,uint32(h+b+20))=uint8(N)
C=h+1
if c!=C{d=d+2
h=C
goto j
}
goto c
goto c
}
func Fn9276(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,ac,e,y,z,ad,q,ae,af,A,B,ag,j,r,ah,C int32
var ai,aj,D,E,F,G,H,I,J,ak,f,c,al,b,am,s int32
var K,k,t,L,N,an,u,O,ao,P,ap,l,aq,Q,ar,R int32
var S,as,at,g,h,T,n,v,U,V,au,w,W,av,X,aw int32
var o,ax,Y,ay,Z,aa,az,aA,d,aB,aC int32
var ab,aD,i,x int64
p=0
ac=m.G0
e=ac-16
m.G0=e
*_i64(a,uint32(e)+8)=1
y= *_i32(a,uint32(l0)+28)
if uint32(y-3)<=4294967293{goto h
}
q=l0+48
ae=int32(*_u8(a,uint32(l0)+56))
if ae==6{goto i
}
A=1
B=Fn11520(m,q,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if B!=0{j=B
goto e
}
D=q
E=A
F=4
j:G=9
H=D
I=F
J=E
k:Fn11503(m,G,J,0,I,H)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
f:m.G0=e+16
return
d:f= *_i32(a,uint32(j)+16)
c=Fn11462(m,(f+28)&-8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
b=c+20
if f!=0{goto l
}
m:am=0
*_u8(a,uint32(f+b))=uint8(am)
if i==1{goto n
}
if i<=0{goto o
}
h=f
x=i-1
p:T=0
if h==T{goto q
}
n=b+h
v=T
r:U=v+(n-1)
if uint32(U)<uint32(b){goto s
}
V=v-1
au=int32(*_u8(a,uint32(U)))
if au==47{v=V
goto r
}
w=V
t:W=w+(n-1)
if uint32(W)<uint32(b){goto u
}
X=w-1
aw=int32(*_u8(a,uint32(W)))
if aw!=47{w=X
goto t
}
o=X
v:ax=int32(*_u8(a,uint32(o+n)))
if ax!=47{goto w
}
Y=o-1
if uint32(b)<=uint32(n+Y){o=Y
goto v
}
ay=47
*_u16(a,uint32(b))=uint16(ay)
d=1
b: *_i32(a,uint32(c)+16)=d
if uint32(h)<=uint32(d){goto g
}
if x!=0{h=d
x=x-1
goto p
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
goto f
x:aD= *_i64(a,uint32(e)+8)
i=aD
goto d
h:z=1
Fn11502(m,z,2)
a=m.M
ad=m.ExcPending
if ad==0{G=z
H=p
I=p
J=p
goto k
}
a:return
e:if y==1{goto y
}
r=l0- -64
ah=int32(*_u8(a,uint32(l0)+72))
if ah==4{goto z
}
C=2
ai=Fn11526(m,r,e+8,C)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto x
}
D=r
E=C
F=0
goto j
i:af= *_i32(a,uint32(q))
j=af
goto e
y:i=1
goto d
z:ab= *_i64(a,uint32(r))
*_i64(a,uint32(e)+8)=ab
i=ab
goto d
l:base.MemoryCopy(m,b,j+20,f)
goto m
o:Fn11511(m,2,9426023,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn11415(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto f
n:s= *_i32(a,uint32(j)+16)
K=0
if s==K{goto A
}
k=b+s
t=K
B:L=t+(k-1)
if uint32(L)<uint32(b){goto C
}
N=t-1
an=int32(*_u8(a,uint32(L)))
if an==47{t=N
goto B
}
u=N
D:O=u+(k-1)
if uint32(O)<uint32(b){goto E
}
P=u-1
ap=int32(*_u8(a,uint32(O)))
if ap!=47{u=P
goto D
}
l=P
F:aq=int32(*_u8(a,uint32(l+k)))
if aq!=47{goto G
}
Q=l-1
if uint32(b)<=uint32(k+Q){l=Q
goto F
}
ar=47
*_u16(a,uint32(b))=uint16(ar)
g=1
c: *_i32(a,uint32(c)+16)=g
goto g
A:g=0
goto c
C:at=47
*_u16(a,uint32(b))=uint16(at)
g=1
goto c
E:ao=46
*_u16(a,uint32(b))=uint16(ao)
g=1
goto c
G:R=s+l
S=1
as=0
*_u8(a,uint32(R+b+S))=uint8(as)
g=R+S
goto c
q:d=0
goto b
s:aA=47
*_u16(a,uint32(b))=uint16(aA)
d=1
goto b
u:av=46
*_u16(a,uint32(b))=uint16(av)
d=1
goto b
w:Z=h+o
aa=1
az=0
*_u8(a,uint32(Z+b+aa))=uint8(az)
d=Z+aa
goto b
}
func Fn9404(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,p,g,k,d,c,q,r,s,t,h,l,u,n,v,w int32
var i,x,e,y,z,j,f,A,o,B,C int32
b=Fn11465(m,3,l1,24)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(b)+16)=l1*3
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
g=b+20
if l1!=0{goto e
}
w=0
*_u8(a,uint32(g))=uint8(w)
i=0
f:x= *_i32(a,uint32(b))
if x!=1{j=i
goto c
}
e=Fn11467(m,b,1,i,24)
a=m.M
y=m.ExcPending
if y==0{*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+16)=i
z= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=z& -513
return e
}
b:return 0
c:f=Fn11462(m,(j+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(f)+16)=j
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
o=j+1
if o!=0{goto g
}
h:B=int32(*_u8(a,uint32(b)+4))
if B&64==0{goto i
}
j:return f
e:k=l0
d=g
k:c=int32(*_u8(a,uint32(k)))
if c==32{goto l
}
if uint32((c-58)&255)<7{goto a
}
if base.B2i32(uint32(c)<48)&base.B2i32(uint32((c-47)&255)<254)!=0{goto a
}
if 122<uint32(c){goto a
}
if base.B2i32(c==95)|base.B2i32(uint32((c-97)&255)<250)!=0{goto m
}
a:r=37
*_u8(a,uint32(d))=uint8(r)
s=int32(*_u8(a,uint32(c&15)+uint32(_consts[49])))
*_u8(a,uint32(d)+2)=uint8(s)
t=int32(*_u8(a,uint32(int32(uint32(c)>>4))+uint32(_consts[49])))
*_u8(a,uint32(d)+1)=uint8(t)
h=d+3
n:l=k+1
if uint32(l)<uint32(l0+l1){k=l
d=h
goto k
}
u=0
*_u8(a,uint32(h))=uint8(u)
n=h-g
v= *_i32(a,uint32(b)+4)
if v&64!=0{j=n
goto c
}
i=n
goto f
d:h=d+1
goto n
l:q=43
*_u8(a,uint32(d))=uint8(q)
goto d
m: *_u8(a,uint32(d))=uint8(c)
goto d
g:base.MemoryCopy(m,f+20,g,o)
goto h
i:C= *_i32(a,uint32(b))
*_i32(a,uint32(b))=C-1
goto j
}
func Fn9427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,p,q,c,r,e,s,t,b,u,f,v,w,g,x,y int32
var z,A,d,B,C,D,h,E,F,G,i,H,j,I,J,k int32
var K,l,L,n int32
_=r
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
c=q-16
m.G0=c
r=28089396
e= *(*int32)(unsafe.Add(a,_consts[50]))
s= *_i32(a,uint32(l1))
t= *_i32(a,uint32(s)+16)
*(*int32)(unsafe.Add(a,_consts[50]))=t
b=Fn11437(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i64(a,uint32(b))=94489280513
f=0
*_u8(a,uint32(b)+26)=uint8(f)
v= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(b)+20)=v
w=int32(*(*uint16)(unsafe.Add(a,_consts[52])))
*_u16(a,uint32(b)+24)=uint16(w)
*_i32(a,uint32(b)+16)=6
*_i64(a,uint32(b)+8)=0
g= *_i32(a,uint32(l1))
x= *_i32(a,uint32(g)+20)
y= *_i32(a,uint32(x)+40)
z=m.T0[y].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,b,2,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto f
}
k= *_i32(a,uint32(b)+4)
if k&64!=0{goto b
}
K= *_i32(a,uint32(b))
l=K-1
*_i32(a,uint32(b))=l
if l!=0{goto b
}
if k&128!=0{goto g
}
Fn11415(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[50]))=e
n=0
h:m.G0=c+16
return n
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:d= *_i32(a,uint32(l0)+104)
if d==0{goto d
}
B= *_i32(a,uint32(d)+16)
if B<0{goto d
}
C=int32(*_u16(a,uint32(l0)+80))
D=C|16
*_u16(a,uint32(l0)+80)=uint16(D)
*_i32(a,uint32(c)+8)=265
*_i32(a,uint32(c))=d
i:h= *_i32(a,uint32(l1))
E= *_i32(a,uint32(h)+16)
Fn11630(m,E,h,b,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[33]))
if G!=0{goto j
}
*_i32(a,uint32(l2))=b
goto b
d: *_i32(a,uint32(c)+8)=1
goto i
c:J= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=J&-129|l3
n= -1
goto h
k:Fn11415(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
j: *(*int32)(unsafe.Add(a,_consts[50]))=e
i= *_i32(a,uint32(b)+4)
if i&64!=0{goto c
}
H= *_i32(a,uint32(b))
j=H-1
*_i32(a,uint32(b))=j
if j!=0{goto c
}
if i&128==0{goto k
}
Fn38023(m,b)
a=m.M
goto c
g:Fn38023(m,b)
a=m.M
goto b
}
func Fn9475(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ab,ac,cQ,I,am,an,eM,f,cR,cS,cT,eN,cU,cV,cW,cX int32
var cY,cZ,c0,c1,j,ao,ap,aq,ar,as,at,au,av,c2,aw,o int32
var p,b,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK int32
var aL,aM,J,eO,eP,aN,c3,aO,c4,K,aP,ad,aQ,L,aR,c5 int32
var aS,y,aT,ae,aU,c6,aV,z,aW,N,aX,eQ,eR,c7,c8,c9 int32
var da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp int32
var dq,dr,eS,aY,A,B,x,w,ds,eT,g,dt,du,eU,eV,eW int32
var eX,eY,eZ,e0,e1,e2,k,aZ,a0,a1,a2,a3,a4,a5,a6,dv int32
var a7,q,r,c,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj int32
var bk,bl,bm,bn,O,e3,e4,bo,dw,bp,dx,P,bq,af,br,Q int32
var bs,dy,bt,C,bu,ag,bv,dz,bw,D,bx,R,by,e5,e6,dA int32
var dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,bz,bA int32
var e7,h,dP,dQ,dR,e8,dS,dT,dU,dV,dW,dX,dY,dZ,l,bB int32
var bC,bD,bE,bF,bG,bH,bI,d0,bJ,s,t,d,bK,bL,bM,bN int32
var bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,S,e9,fa,b0 int32
var d1,b1,d2,T,b2,ah,b3,U,b4,d3,b5,E,b6,ai,b7,d4 int32
var b8,F,b9,V,ca,fb,fc,d5,d6,d7,d8,d9,ea,eb,ec,ed int32
var ee,ef,eg,eh,ei,ej,ek,el,em,en,eo,ep,eq,cb,cc,W int32
var cd,er,ce,fd,i,es,et,fe,ff,fg,fh,fi,fj,fk,fl,fm int32
var n,cf,cg,ch,ci,cj,ck,cl,cm,eu,cn,u,v,e,co,cp int32
var cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,X,fn int32
var fo,cE,ev,cF,ew,Y,cG,aj,cH,Z,cI,ex,cJ,G,cK,ak int32
var cL,ey,cM,H,cN,aa,cO,fp,fq,ez,eA,eB,eC,eD,eE,eF int32
var eG,eH,eI,eJ,eK,eL,al,cP int32
var fr,fs,ft,fu,fv,fw,fx,fy int64
ab= *_i32(a,uint32(l2)+40)
if ab!=0{goto d
}
A=l0
B=l1
e:if 64<=uint32(B){goto f
}
eq=A
cb=B
g:if cb==0{goto h
}
cc=eq
W=cb
a:cd=l2+44
er= *_i32(a,uint32(l2)+40)
if W!=0{goto i
}
j:ce=W+er
if uint32(ce)<64{cP=ce
goto b
}
fd=m.G0
i=fd-256
m.G0=i
es= *_i32(a,uint32(l2)+32)
et=es+64
*_i32(a,uint32(l2)+32)=et
if uint32(et)<uint32(es){goto k
}
l:ff= *_i32(a,uint32(l2)+28)
fg= *_i32(a,uint32(l2)+24)
fh= *_i32(a,uint32(l2)+20)
fi= *_i32(a,uint32(l2)+16)
fj= *_i32(a,uint32(l2)+12)
fk= *_i32(a,uint32(l2)+8)
fl= *_i32(a,uint32(l2)+4)
fm= *_i32(a,uint32(l2))
n=cd
cf=ff
cg=fg
ch=fh
ci=fi
cj=fj
ck=fk
cl=fl
cm=fm
eu=16
m:cn= *_i32(a,uint32(n))
u=16
v= -16711936
e=8
*_i32(a,uint32(i))=int32(uint32((cn^base.I32_rotr(cn,u))&v)>>(uint(e)%32))^base.I32_rotr(cn,e)
co= *_i32(a,uint32(n)+4)
*_i32(a,uint32(i)+4)=int32(uint32((co^base.I32_rotr(co,u))&v)>>(uint(e)%32))^base.I32_rotr(co,e)
cp= *_i32(a,uint32(n)+8)
*_i32(a,uint32(i)+8)=int32(uint32((cp^base.I32_rotr(cp,u))&v)>>(uint(e)%32))^base.I32_rotr(cp,e)
cq= *_i32(a,uint32(n)+12)
*_i32(a,uint32(i)+12)=int32(uint32((cq^base.I32_rotr(cq,u))&v)>>(uint(e)%32))^base.I32_rotr(cq,e)
cr= *_i32(a,uint32(n)+16)
*_i32(a,uint32(i)+16)=int32(uint32((cr^base.I32_rotr(cr,u))&v)>>(uint(e)%32))^base.I32_rotr(cr,e)
cs= *_i32(a,uint32(n)+20)
*_i32(a,uint32(i)+20)=int32(uint32((cs^base.I32_rotr(cs,u))&v)>>(uint(e)%32))^base.I32_rotr(cs,e)
ct= *_i32(a,uint32(n)+24)
*_i32(a,uint32(i)+24)=int32(uint32((ct^base.I32_rotr(ct,u))&v)>>(uint(e)%32))^base.I32_rotr(ct,e)
cu= *_i32(a,uint32(n)+28)
*_i32(a,uint32(i)+28)=int32(uint32((cu^base.I32_rotr(cu,u))&v)>>(uint(e)%32))^base.I32_rotr(cu,e)
cv= *_i32(a,uint32(n)+32)
*_i32(a,uint32(i)+32)=int32(uint32((cv^base.I32_rotr(cv,u))&v)>>(uint(e)%32))^base.I32_rotr(cv,e)
cw= *_i32(a,uint32(n)+36)
*_i32(a,uint32(i)+36)=int32(uint32((cw^base.I32_rotr(cw,u))&v)>>(uint(e)%32))^base.I32_rotr(cw,e)
cx= *_i32(a,uint32(n)+40)
*_i32(a,uint32(i)+40)=int32(uint32((cx^base.I32_rotr(cx,u))&v)>>(uint(e)%32))^base.I32_rotr(cx,e)
cy= *_i32(a,uint32(n)+44)
*_i32(a,uint32(i)+44)=int32(uint32((cy^base.I32_rotr(cy,u))&v)>>(uint(e)%32))^base.I32_rotr(cy,e)
cz= *_i32(a,uint32(n)+48)
*_i32(a,uint32(i)+48)=int32(uint32((cz^base.I32_rotr(cz,u))&v)>>(uint(e)%32))^base.I32_rotr(cz,e)
cA= *_i32(a,uint32(n)+52)
*_i32(a,uint32(i)+52)=int32(uint32((cA^base.I32_rotr(cA,u))&v)>>(uint(e)%32))^base.I32_rotr(cA,e)
cB= *_i32(a,uint32(n)+56)
*_i32(a,uint32(i)+56)=int32(uint32((cB^base.I32_rotr(cB,u))&v)>>(uint(e)%32))^base.I32_rotr(cB,e)
cC= *_i32(a,uint32(n)+60)
*_i32(a,uint32(i)+60)=int32(uint32((cC^base.I32_rotr(cC,u))&v)>>(uint(e)%32))^base.I32_rotr(cC,e)
cD=0
n:X=i+cD
fn= *_i32(a,uint32(X))
fo= *_i32(a,uint32(X+36))
cE= *_i32(a,uint32(X+56))
ev=4
cF= *_i32(a,uint32(X+ev))
*_i32(a,uint32(X- -64))=fn+(fo+(base.I32_rotl(cE,int32(15))^base.I32_rotl(cE,int32(13))^int32(uint32(cE)>>10)))+(base.I32_rotl(cF,int32(25))^base.I32_rotl(cF,int32(14))^int32(uint32(cF)>>3))
ew=cD+ev
if ew!=192{cD=ew
goto n
}
cG=cl
cH=ch
cI=ck
cJ=cj
cK=ci
cL=0
cM=cf
cN=cm
cO=cg
Y=cG
aj=cH
Z=cI
ex=cJ
G=cK
ak=cL
ey=cM
H=cN
aa=cO
o:fp= *_i32(a,uint32(i+ak))
fq= *_i32(a,uint32(ak)+uint32(_consts[53]))
ez=fp+(fq+(ey+(aa^(aa^aj)&G)+(base.I32_rotl(G,int32(26))^base.I32_rotl(G,int32(21))^base.I32_rotl(G,int32(7)))))
eA=ez+(base.I32_rotl(H,int32(30))^base.I32_rotl(H,int32(19))^base.I32_rotl(H,int32(10))+(H&(Y^Z)^Y&Z))
eB=ez+ex
eC=ak+4
if eC!=256{cG=H
cH=G
cI=Y
cJ=Z
cK=eB
cL=eC
cM=aa
cN=eA
cO=aj
Y=cG
aj=cH
Z=cI
ex=cJ
G=cK
ak=cL
ey=cM
H=cN
aa=cO
goto o
}
eD=cf+aa
eE=cg+aj
eF=G+ch
eG=eB+ci
eH=Z+cj
eI=Y+ck
eJ=H+cl
eK=cm+eA
eL=eu-16
if eL!=0{n=n- -64
cf=eD
cg=eE
ch=eF
ci=eG
cj=eH
ck=eI
cl=eJ
cm=eK
eu=eL
goto m
}
*_i32(a,uint32(l2)+28)=eD
*_i32(a,uint32(l2)+24)=eE
*_i32(a,uint32(l2)+20)=eF
*_i32(a,uint32(l2)+16)=eG
*_i32(a,uint32(l2)+12)=eH
*_i32(a,uint32(l2)+8)=eI
*_i32(a,uint32(l2)+4)=eJ
*_i32(a,uint32(l2))=eK
m.G0=i+256
al=ce+ -64
if al==0{cP=al
goto b
}
base.MemoryCopy(m,cd,l2+108,al)
cP=al
b: *_i32(a,uint32(l2)+40)=cP
h:return
d:ac=l2+44
cQ=128-ab
if uint32(cQ)<uint32(l1){goto p
}
I=l1
q:if I!=0{goto r
}
s:am=I+ab
*_i32(a,uint32(l2)+40)=am
if uint32(am)<65{goto c
}
an=am& -64
eM=m.G0
f=eM-256
m.G0=f
cR= *_i32(a,uint32(l2)+32)
cS=cR+an
*_i32(a,uint32(l2)+32)=cS
cT=int32(uint32(an)>>2)
if uint32(cS)<uint32(cR){goto t
}
u:cU= *_i32(a,uint32(l2)+28)
cV= *_i32(a,uint32(l2)+24)
cW= *_i32(a,uint32(l2)+20)
cX= *_i32(a,uint32(l2)+16)
cY= *_i32(a,uint32(l2)+12)
cZ= *_i32(a,uint32(l2)+8)
c0= *_i32(a,uint32(l2)+4)
c1= *_i32(a,uint32(l2))
if cT!=0{goto v
}
dk=cU
dl=cV
dm=cW
dn=cX
do=cY
dp=cZ
dq=c0
dr=c1
w: *_i32(a,uint32(l2)+28)=dk
*_i32(a,uint32(l2)+24)=dl
*_i32(a,uint32(l2)+20)=dm
*_i32(a,uint32(l2)+16)=dn
*_i32(a,uint32(l2)+12)=do
*_i32(a,uint32(l2)+8)=dp
*_i32(a,uint32(l2)+4)=dq
*_i32(a,uint32(l2))=dr
m.G0=f+256
eS= *_i32(a,uint32(l2)+40)
aY=eS&63
*_i32(a,uint32(l2)+40)=aY
if aY==0{goto c
}
base.MemoryCopy(m,ac,ac+an,aY)
c:A=l0+I
B=l1-I
goto e
p:I=cQ
goto q
r:base.MemoryCopy(m,ab+ac,l0,I)
goto s
t:eN= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(l2)+36)=eN+1
goto u
v:j=ac
ao=cU
ap=cV
aq=cW
ar=cX
as=cY
at=cZ
au=c0
av=c1
c2=cT
x:aw= *_i32(a,uint32(j))
o=16
p= -16711936
b=8
*_i32(a,uint32(f))=int32(uint32((aw^base.I32_rotr(aw,o))&p)>>(uint(b)%32))^base.I32_rotr(aw,b)
ax= *_i32(a,uint32(j)+4)
*_i32(a,uint32(f)+4)=int32(uint32((ax^base.I32_rotr(ax,o))&p)>>(uint(b)%32))^base.I32_rotr(ax,b)
ay= *_i32(a,uint32(j)+8)
*_i32(a,uint32(f)+8)=int32(uint32((ay^base.I32_rotr(ay,o))&p)>>(uint(b)%32))^base.I32_rotr(ay,b)
az= *_i32(a,uint32(j)+12)
*_i32(a,uint32(f)+12)=int32(uint32((az^base.I32_rotr(az,o))&p)>>(uint(b)%32))^base.I32_rotr(az,b)
aA= *_i32(a,uint32(j)+16)
*_i32(a,uint32(f)+16)=int32(uint32((aA^base.I32_rotr(aA,o))&p)>>(uint(b)%32))^base.I32_rotr(aA,b)
aB= *_i32(a,uint32(j)+20)
*_i32(a,uint32(f)+20)=int32(uint32((aB^base.I32_rotr(aB,o))&p)>>(uint(b)%32))^base.I32_rotr(aB,b)
aC= *_i32(a,uint32(j)+24)
*_i32(a,uint32(f)+24)=int32(uint32((aC^base.I32_rotr(aC,o))&p)>>(uint(b)%32))^base.I32_rotr(aC,b)
aD= *_i32(a,uint32(j)+28)
*_i32(a,uint32(f)+28)=int32(uint32((aD^base.I32_rotr(aD,o))&p)>>(uint(b)%32))^base.I32_rotr(aD,b)
aE= *_i32(a,uint32(j)+32)
*_i32(a,uint32(f)+32)=int32(uint32((aE^base.I32_rotr(aE,o))&p)>>(uint(b)%32))^base.I32_rotr(aE,b)
aF= *_i32(a,uint32(j)+36)
*_i32(a,uint32(f)+36)=int32(uint32((aF^base.I32_rotr(aF,o))&p)>>(uint(b)%32))^base.I32_rotr(aF,b)
aG= *_i32(a,uint32(j)+40)
*_i32(a,uint32(f)+40)=int32(uint32((aG^base.I32_rotr(aG,o))&p)>>(uint(b)%32))^base.I32_rotr(aG,b)
aH= *_i32(a,uint32(j)+44)
*_i32(a,uint32(f)+44)=int32(uint32((aH^base.I32_rotr(aH,o))&p)>>(uint(b)%32))^base.I32_rotr(aH,b)
aI= *_i32(a,uint32(j)+48)
*_i32(a,uint32(f)+48)=int32(uint32((aI^base.I32_rotr(aI,o))&p)>>(uint(b)%32))^base.I32_rotr(aI,b)
aJ= *_i32(a,uint32(j)+52)
*_i32(a,uint32(f)+52)=int32(uint32((aJ^base.I32_rotr(aJ,o))&p)>>(uint(b)%32))^base.I32_rotr(aJ,b)
aK= *_i32(a,uint32(j)+56)
*_i32(a,uint32(f)+56)=int32(uint32((aK^base.I32_rotr(aK,o))&p)>>(uint(b)%32))^base.I32_rotr(aK,b)
aL= *_i32(a,uint32(j)+60)
*_i32(a,uint32(f)+60)=int32(uint32((aL^base.I32_rotr(aL,o))&p)>>(uint(b)%32))^base.I32_rotr(aL,b)
aM=0
y:J=f+aM
eO= *_i32(a,uint32(J))
eP= *_i32(a,uint32(J+36))
aN= *_i32(a,uint32(J+56))
c3=4
aO= *_i32(a,uint32(J+c3))
*_i32(a,uint32(J- -64))=eO+(eP+(base.I32_rotl(aN,int32(15))^base.I32_rotl(aN,int32(13))^int32(uint32(aN)>>10)))+(base.I32_rotl(aO,int32(25))^base.I32_rotl(aO,int32(14))^int32(uint32(aO)>>3))
c4=aM+c3
if c4!=192{aM=c4
goto y
}
aP=au
aQ=aq
aR=at
aS=as
aT=ar
aU=0
aV=ao
aW=av
aX=ap
K=aP
ad=aQ
L=aR
c5=aS
y=aT
ae=aU
c6=aV
z=aW
N=aX
z:eQ= *_i32(a,uint32(f+ae))
eR= *_i32(a,uint32(ae)+uint32(_consts[53]))
c7=eQ+(eR+(c6+(N^(N^ad)&y)+(base.I32_rotl(y,int32(26))^base.I32_rotl(y,int32(21))^base.I32_rotl(y,int32(7)))))
c8=c7+(base.I32_rotl(z,int32(30))^base.I32_rotl(z,int32(19))^base.I32_rotl(z,int32(10))+(z&(K^L)^K&L))
c9=c7+c5
da=ae+4
if da!=256{aP=z
aQ=y
aR=K
aS=L
aT=c9
aU=da
aV=N
aW=c8
aX=ad
K=aP
ad=aQ
L=aR
c5=aS
y=aT
ae=aU
c6=aV
z=aW
N=aX
goto z
}
db=ao+N
dc=ap+ad
dd=y+aq
de=c9+ar
df=L+as
dg=K+at
dh=z+au
di=av+c8
dj=c2-16
if dj!=0{j=j- -64
ao=db
ap=dc
aq=dd
ar=de
as=df
at=dg
au=dh
av=di
c2=dj
goto x
}
dk=db
dl=dc
dm=dd
dn=de
do=df
dp=dg
dq=dh
dr=di
goto w
f:if A&3!=0{goto A
}
bA=B& -64
e7=m.G0
h=e7-256
m.G0=h
dP= *_i32(a,uint32(l2)+32)
dQ=dP+bA
*_i32(a,uint32(l2)+32)=dQ
dR=int32(uint32(bA)>>2)
if uint32(dQ)<uint32(dP){goto B
}
C:dS= *_i32(a,uint32(l2)+28)
dT= *_i32(a,uint32(l2)+24)
dU= *_i32(a,uint32(l2)+20)
dV= *_i32(a,uint32(l2)+16)
dW= *_i32(a,uint32(l2)+12)
dX= *_i32(a,uint32(l2)+8)
dY= *_i32(a,uint32(l2)+4)
dZ= *_i32(a,uint32(l2))
if dR!=0{goto D
}
ei=dS
ej=dT
ek=dU
el=dV
em=dW
en=dX
eo=dY
ep=dZ
E: *_i32(a,uint32(l2)+28)=ei
*_i32(a,uint32(l2)+24)=ej
*_i32(a,uint32(l2)+20)=ek
*_i32(a,uint32(l2)+16)=el
*_i32(a,uint32(l2)+12)=em
*_i32(a,uint32(l2)+8)=en
*_i32(a,uint32(l2)+4)=eo
*_i32(a,uint32(l2))=ep
m.G0=h+256
eq=A+bA
cb=B&63
goto g
A:if B==64{goto F
}
x=l2+44
w=A
ds=B
G:fr= *_i64(a,uint32(w)+56)
*_i64(a,uint32(x)+56)=fr
fs= *_i64(a,uint32(w)+48)
*_i64(a,uint32(x)+48)=fs
ft= *_i64(a,uint32(w)+40)
*_i64(a,uint32(x)+40)=ft
fu= *_i64(a,uint32(w)+32)
*_i64(a,uint32(x)+32)=fu
fv= *_i64(a,uint32(w)+24)
*_i64(a,uint32(x)+24)=fv
fw= *_i64(a,uint32(w)+16)
*_i64(a,uint32(x)+16)=fw
fx= *_i64(a,uint32(w)+8)
*_i64(a,uint32(x)+8)=fx
fy= *_i64(a,uint32(w))
*_i64(a,uint32(x))=fy
eT=m.G0
g=eT-256
m.G0=g
dt= *_i32(a,uint32(l2)+32)
du=dt+64
*_i32(a,uint32(l2)+32)=du
if uint32(du)<uint32(dt){goto H
}
I:eV= *_i32(a,uint32(l2)+28)
eW= *_i32(a,uint32(l2)+24)
eX= *_i32(a,uint32(l2)+20)
eY= *_i32(a,uint32(l2)+16)
eZ= *_i32(a,uint32(l2)+12)
e0= *_i32(a,uint32(l2)+8)
e1= *_i32(a,uint32(l2)+4)
e2= *_i32(a,uint32(l2))
k=x
aZ=eV
a0=eW
a1=eX
a2=eY
a3=eZ
a4=e0
a5=e1
a6=e2
dv=16
J:a7= *_i32(a,uint32(k))
q=16
r= -16711936
c=8
*_i32(a,uint32(g))=int32(uint32((a7^base.I32_rotr(a7,q))&r)>>(uint(c)%32))^base.I32_rotr(a7,c)
a8= *_i32(a,uint32(k)+4)
*_i32(a,uint32(g)+4)=int32(uint32((a8^base.I32_rotr(a8,q))&r)>>(uint(c)%32))^base.I32_rotr(a8,c)
a9= *_i32(a,uint32(k)+8)
*_i32(a,uint32(g)+8)=int32(uint32((a9^base.I32_rotr(a9,q))&r)>>(uint(c)%32))^base.I32_rotr(a9,c)
ba= *_i32(a,uint32(k)+12)
*_i32(a,uint32(g)+12)=int32(uint32((ba^base.I32_rotr(ba,q))&r)>>(uint(c)%32))^base.I32_rotr(ba,c)
bb= *_i32(a,uint32(k)+16)
*_i32(a,uint32(g)+16)=int32(uint32((bb^base.I32_rotr(bb,q))&r)>>(uint(c)%32))^base.I32_rotr(bb,c)
bc= *_i32(a,uint32(k)+20)
*_i32(a,uint32(g)+20)=int32(uint32((bc^base.I32_rotr(bc,q))&r)>>(uint(c)%32))^base.I32_rotr(bc,c)
bd= *_i32(a,uint32(k)+24)
*_i32(a,uint32(g)+24)=int32(uint32((bd^base.I32_rotr(bd,q))&r)>>(uint(c)%32))^base.I32_rotr(bd,c)
be= *_i32(a,uint32(k)+28)
*_i32(a,uint32(g)+28)=int32(uint32((be^base.I32_rotr(be,q))&r)>>(uint(c)%32))^base.I32_rotr(be,c)
bf= *_i32(a,uint32(k)+32)
*_i32(a,uint32(g)+32)=int32(uint32((bf^base.I32_rotr(bf,q))&r)>>(uint(c)%32))^base.I32_rotr(bf,c)
bg= *_i32(a,uint32(k)+36)
*_i32(a,uint32(g)+36)=int32(uint32((bg^base.I32_rotr(bg,q))&r)>>(uint(c)%32))^base.I32_rotr(bg,c)
bh= *_i32(a,uint32(k)+40)
*_i32(a,uint32(g)+40)=int32(uint32((bh^base.I32_rotr(bh,q))&r)>>(uint(c)%32))^base.I32_rotr(bh,c)
bi= *_i32(a,uint32(k)+44)
*_i32(a,uint32(g)+44)=int32(uint32((bi^base.I32_rotr(bi,q))&r)>>(uint(c)%32))^base.I32_rotr(bi,c)
bj= *_i32(a,uint32(k)+48)
*_i32(a,uint32(g)+48)=int32(uint32((bj^base.I32_rotr(bj,q))&r)>>(uint(c)%32))^base.I32_rotr(bj,c)
bk= *_i32(a,uint32(k)+52)
*_i32(a,uint32(g)+52)=int32(uint32((bk^base.I32_rotr(bk,q))&r)>>(uint(c)%32))^base.I32_rotr(bk,c)
bl= *_i32(a,uint32(k)+56)
*_i32(a,uint32(g)+56)=int32(uint32((bl^base.I32_rotr(bl,q))&r)>>(uint(c)%32))^base.I32_rotr(bl,c)
bm= *_i32(a,uint32(k)+60)
*_i32(a,uint32(g)+60)=int32(uint32((bm^base.I32_rotr(bm,q))&r)>>(uint(c)%32))^base.I32_rotr(bm,c)
bn=0
K:O=g+bn
e3= *_i32(a,uint32(O))
e4= *_i32(a,uint32(O+36))
bo= *_i32(a,uint32(O+56))
dw=4
bp= *_i32(a,uint32(O+dw))
*_i32(a,uint32(O- -64))=e3+(e4+(base.I32_rotl(bo,int32(15))^base.I32_rotl(bo,int32(13))^int32(uint32(bo)>>10)))+(base.I32_rotl(bp,int32(25))^base.I32_rotl(bp,int32(14))^int32(uint32(bp)>>3))
dx=bn+dw
if dx!=192{bn=dx
goto K
}
bq=a5
br=a1
bs=a4
bt=a3
bu=a2
bv=0
bw=aZ
bx=a6
by=a0
P=bq
af=br
Q=bs
dy=bt
C=bu
ag=bv
dz=bw
D=bx
R=by
L:e5= *_i32(a,uint32(g+ag))
e6= *_i32(a,uint32(ag)+uint32(_consts[53]))
dA=e5+(e6+(dz+(R^(R^af)&C)+(base.I32_rotl(C,int32(26))^base.I32_rotl(C,int32(21))^base.I32_rotl(C,int32(7)))))
dB=dA+(base.I32_rotl(D,int32(30))^base.I32_rotl(D,int32(19))^base.I32_rotl(D,int32(10))+(D&(P^Q)^P&Q))
dC=dA+dy
dD=ag+4
if dD!=256{bq=D
br=C
bs=P
bt=Q
bu=dC
bv=dD
bw=R
bx=dB
by=af
P=bq
af=br
Q=bs
dy=bt
C=bu
ag=bv
dz=bw
D=bx
R=by
goto L
}
dE=aZ+R
dF=a0+af
dG=C+a1
dH=dC+a2
dI=Q+a3
dJ=P+a4
dK=D+a5
dL=a6+dB
dM=dv-16
if dM!=0{k=k- -64
aZ=dE
a0=dF
a1=dG
a2=dH
a3=dI
a4=dJ
a5=dK
a6=dL
dv=dM
goto J
}
*_i32(a,uint32(l2)+28)=dE
*_i32(a,uint32(l2)+24)=dF
*_i32(a,uint32(l2)+20)=dG
*_i32(a,uint32(l2)+16)=dH
*_i32(a,uint32(l2)+12)=dI
*_i32(a,uint32(l2)+8)=dJ
*_i32(a,uint32(l2)+4)=dK
*_i32(a,uint32(l2))=dL
m.G0=g+256
dN= -64
dO=w-dN
bz=ds+dN
if 64<uint32(bz){w=dO
ds=bz
goto G
}
cc=dO
W=bz
goto a
F:cc=A
W=64
goto a
H:eU= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(l2)+36)=eU+1
goto I
B:e8= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(l2)+36)=e8+1
goto C
D:l=A
bB=dS
bC=dT
bD=dU
bE=dV
bF=dW
bG=dX
bH=dY
bI=dZ
d0=dR
M:bJ= *_i32(a,uint32(l))
s=16
t= -16711936
d=8
*_i32(a,uint32(h))=int32(uint32((bJ^base.I32_rotr(bJ,s))&t)>>(uint(d)%32))^base.I32_rotr(bJ,d)
bK= *_i32(a,uint32(l)+4)
*_i32(a,uint32(h)+4)=int32(uint32((bK^base.I32_rotr(bK,s))&t)>>(uint(d)%32))^base.I32_rotr(bK,d)
bL= *_i32(a,uint32(l)+8)
*_i32(a,uint32(h)+8)=int32(uint32((bL^base.I32_rotr(bL,s))&t)>>(uint(d)%32))^base.I32_rotr(bL,d)
bM= *_i32(a,uint32(l)+12)
*_i32(a,uint32(h)+12)=int32(uint32((bM^base.I32_rotr(bM,s))&t)>>(uint(d)%32))^base.I32_rotr(bM,d)
bN= *_i32(a,uint32(l)+16)
*_i32(a,uint32(h)+16)=int32(uint32((bN^base.I32_rotr(bN,s))&t)>>(uint(d)%32))^base.I32_rotr(bN,d)
bO= *_i32(a,uint32(l)+20)
*_i32(a,uint32(h)+20)=int32(uint32((bO^base.I32_rotr(bO,s))&t)>>(uint(d)%32))^base.I32_rotr(bO,d)
bP= *_i32(a,uint32(l)+24)
*_i32(a,uint32(h)+24)=int32(uint32((bP^base.I32_rotr(bP,s))&t)>>(uint(d)%32))^base.I32_rotr(bP,d)
bQ= *_i32(a,uint32(l)+28)
*_i32(a,uint32(h)+28)=int32(uint32((bQ^base.I32_rotr(bQ,s))&t)>>(uint(d)%32))^base.I32_rotr(bQ,d)
bR= *_i32(a,uint32(l)+32)
*_i32(a,uint32(h)+32)=int32(uint32((bR^base.I32_rotr(bR,s))&t)>>(uint(d)%32))^base.I32_rotr(bR,d)
bS= *_i32(a,uint32(l)+36)
*_i32(a,uint32(h)+36)=int32(uint32((bS^base.I32_rotr(bS,s))&t)>>(uint(d)%32))^base.I32_rotr(bS,d)
bT= *_i32(a,uint32(l)+40)
*_i32(a,uint32(h)+40)=int32(uint32((bT^base.I32_rotr(bT,s))&t)>>(uint(d)%32))^base.I32_rotr(bT,d)
bU= *_i32(a,uint32(l)+44)
*_i32(a,uint32(h)+44)=int32(uint32((bU^base.I32_rotr(bU,s))&t)>>(uint(d)%32))^base.I32_rotr(bU,d)
bV= *_i32(a,uint32(l)+48)
*_i32(a,uint32(h)+48)=int32(uint32((bV^base.I32_rotr(bV,s))&t)>>(uint(d)%32))^base.I32_rotr(bV,d)
bW= *_i32(a,uint32(l)+52)
*_i32(a,uint32(h)+52)=int32(uint32((bW^base.I32_rotr(bW,s))&t)>>(uint(d)%32))^base.I32_rotr(bW,d)
bX= *_i32(a,uint32(l)+56)
*_i32(a,uint32(h)+56)=int32(uint32((bX^base.I32_rotr(bX,s))&t)>>(uint(d)%32))^base.I32_rotr(bX,d)
bY= *_i32(a,uint32(l)+60)
*_i32(a,uint32(h)+60)=int32(uint32((bY^base.I32_rotr(bY,s))&t)>>(uint(d)%32))^base.I32_rotr(bY,d)
bZ=0
N:S=h+bZ
e9= *_i32(a,uint32(S))
fa= *_i32(a,uint32(S+36))
b0= *_i32(a,uint32(S+56))
d1=4
b1= *_i32(a,uint32(S+d1))
*_i32(a,uint32(S- -64))=e9+(fa+(base.I32_rotl(b0,int32(15))^base.I32_rotl(b0,int32(13))^int32(uint32(b0)>>10)))+(base.I32_rotl(b1,int32(25))^base.I32_rotl(b1,int32(14))^int32(uint32(b1)>>3))
d2=bZ+d1
if d2!=192{bZ=d2
goto N
}
b2=bH
b3=bD
b4=bG
b5=bF
b6=bE
b7=0
b8=bB
b9=bI
ca=bC
T=b2
ah=b3
U=b4
d3=b5
E=b6
ai=b7
d4=b8
F=b9
V=ca
O:fb= *_i32(a,uint32(h+ai))
fc= *_i32(a,uint32(ai)+uint32(_consts[53]))
d5=fb+(fc+(d4+(V^(V^ah)&E)+(base.I32_rotl(E,int32(26))^base.I32_rotl(E,int32(21))^base.I32_rotl(E,int32(7)))))
d6=d5+(base.I32_rotl(F,int32(30))^base.I32_rotl(F,int32(19))^base.I32_rotl(F,int32(10))+(F&(T^U)^T&U))
d7=d5+d3
d8=ai+4
if d8!=256{b2=F
b3=E
b4=T
b5=U
b6=d7
b7=d8
b8=V
b9=d6
ca=ah
T=b2
ah=b3
U=b4
d3=b5
E=b6
ai=b7
d4=b8
F=b9
V=ca
goto O
}
d9=bB+V
ea=bC+ah
eb=E+bD
ec=d7+bE
ed=U+bF
ee=T+bG
ef=F+bH
eg=bI+d6
eh=d0-16
if eh!=0{l=l- -64
bB=d9
bC=ea
bD=eb
bE=ec
bF=ed
bG=ee
bH=ef
bI=eg
d0=eh
goto M
}
ei=d9
ej=ea
ek=eb
el=ec
em=ed
en=ee
eo=ef
ep=eg
goto E
i:base.MemoryCopy(m,er+cd,cc,W)
goto j
k:fe= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(l2)+36)=fe+1
goto l
}
func Fn9509(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,A,B,C,D,E,F,j,t,u,G,d,v,n,o int32
var H,w,p,I,J,h,e,K,k,L,N,O,P,Q,R,S int32
var T,U,V,x,W,y,X,Y int32
var Z,f,aa,ab,ac,z,q,i,l,r,ad,ae,s,c,af int64
g=m.G0
b=g+ -64
m.G0=b
A= *_i32(a,uint32(l0)+28)
B= *(*int32)(unsafe.Add(a,_consts[54]))
*_i32(a,uint32(b)+20)=B
*_i32(a,uint32(b)+16)=g+ -4
*_i32(a,uint32(b)+24)=g+ -16
C=Fn11538(m,A,8805101,g+-48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto c
}
E= *_i32(a,uint32(b)+60)
F= *_i32(a,uint32(E))
j=F-8
t= *_i32(a,uint32(j))
if t==0{goto e
}
Fn14141(m,t)
a=m.M
d= *_i32(a,uint32(j))
Z= *_i64(a,uint32(b)+48)
Fn14139(m,d,0,40)
a=m.M
f= -1
aa= *_i64(a,uint32(d)+8)
if uint64(aa)<40{c=f
goto b
}
ab= *_i64(a,uint32(d)+16)
ac=Fn14138(m,d)
a=m.M
if uint64(ac)<uint64(ab){c=f
goto b
}
z= *_i64(a,uint32(d)+16)
q= *_i64(a,uint32(d)+8)
if uint64(z)<=uint64(q){c=f
goto b
}
if uint64(z-q)<32{c=f
goto b
}
i=q
f:v=base.I32_wrap_i64(i)
Fn14139(m,d,v,24)
a=m.M
n=d+v
l= *_i64(a,uint32(n)+16)
if uint64(l)<32{c=f
goto b
}
r= *_i64(a,uint32(d)+16)
if uint64(r-i)<uint64(l){c=f
goto b
}
ad= *_i64(a,uint32(n)+8)
if uint64(l-24)<uint64(ad){c=f
goto b
}
ae= *_i64(a,uint32(n))
if Z!=ae{goto g
}
c=i
b:o= *_i32(a,uint32(j))
if c== -1{goto h
}
w=base.I32_wrap_i64(c)
p=o+w
I= *_i32(a,uint32(p)+8)
Fn14139(m,o,w,I+24)
a=m.M
J= *_i32(a,uint32(j))
Fn14142(m,J)
a=m.M
h= *_i32(a,uint32(p)+8)
e=Fn11462(m,(h+28)&-8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
k=e+20
if h!=0{goto i
}
j:L=0
*_u8(a,uint32(h+k))=uint8(L)
*_i32(a,uint32(b)+44)=k
N=Fn9432(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+40)=N
P= *_i32(a,uint32(e)+16)
Q=Fn9440(m,l1,g+-20,k+P,g+-24)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+40)
Fn9433(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=int32(*_u8(a,uint32(e)+4))
if U&64!=0{goto d
}
V= *_i32(a,uint32(e))
x=V-1
*_i32(a,uint32(e))=x
if x!=0{goto d
}
Fn11415(m,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d:if Q==1{goto c
}
y=0
Fn10898(m,y,2,9034434,y)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn13803(m,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c:m.G0=b- -64
return
a:return
e:u=0
Fn13876(m,u,9023170,u)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
g:s=i+l
if uint64(r)<=uint64(s){c=f
goto b
}
if uint64(r-s)<32{c=f
goto b
}
i=s
goto f
h:Fn14142(m,o)
a=m.M
af= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b))=af
Fn10898(m,0,2,8457390,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
i:base.MemoryCopy(m,k,p+24,h)
goto j
}
func Fn9633(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,l,n,g,f,o,b,p,q,c,r,d,e int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax int32
_,_,_,_,_,_,_,_=x,E,L,T,aa,ah,ao,av
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0)+28)
if k!=0{goto e
}
n= *_i32(a,uint32(l0)+16)
g=8
f=n-g
o=m.G0
b=o-16
m.G0=b
p=Fn13540(m,f+g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=Fn13279(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d= *_i32(a,uint32(f)+4)
if d==0{goto b
}
e= *_i32(a,uint32(f))
s= *_i32(a,uint32(e)+20)
t=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,d,0,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto f
}
g:z= *_i32(a,uint32(e)+28)
A=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,d,0,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto h
}
i:G= *_i32(a,uint32(e)+36)
H=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,d,0,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto j
}
k:O= *_i32(a,uint32(e)+44)
P=m.T0[O].(func(*base.Module,int32,int32,int32)int32)(m,d,0,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto l
}
m:V= *_i32(a,uint32(e)+52)
W=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,d,0,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto n
}
o:ac= *_i32(a,uint32(e)+60)
ad=m.T0[ac].(func(*base.Module,int32,int32,int32)int32)(m,d,0,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto p
}
q:aj= *_i32(a,uint32(e)+68)
ak=m.T0[aj].(func(*base.Module,int32,int32,int32)int32)(m,d,0,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto r
}
c:aq= *_i32(a,uint32(e)+76)
ar=m.T0[aq].(func(*base.Module,int32,int32,int32)int32)(m,d,0,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto b
}
at= *(*int32)(unsafe.Add(a,_consts[55]))
au= *_i32(a,uint32(at)+164)
av=Fn13286(m,c,au,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b:m.G0=b+16
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=c
s:ax=m.G0
m.G0=ax+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto s
}
a:return
f:v= *(*int32)(unsafe.Add(a,_consts[55]))
w= *_i32(a,uint32(v)+128)
x=Fn13286(m,c,w,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto g
h:C= *(*int32)(unsafe.Add(a,_consts[55]))
D= *_i32(a,uint32(C)+144)
E=Fn13286(m,c,D,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto i
j:J= *(*int32)(unsafe.Add(a,_consts[55]))
K= *_i32(a,uint32(J)+152)
L=Fn13286(m,c,K,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto k
l:R= *(*int32)(unsafe.Add(a,_consts[55]))
S= *_i32(a,uint32(R)+132)
T=Fn13286(m,c,S,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto m
n:Y= *(*int32)(unsafe.Add(a,_consts[55]))
Z= *_i32(a,uint32(Y)+136)
aa=Fn13286(m,c,Z,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto o
p:af= *(*int32)(unsafe.Add(a,_consts[55]))
ag= *_i32(a,uint32(af)+156)
ah=Fn13286(m,c,ag,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto q
r:am= *(*int32)(unsafe.Add(a,_consts[55]))
an= *_i32(a,uint32(am)+160)
ao=Fn13286(m,c,an,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto c
goto c
}
func Fn9812(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,i,j,k,l,n,o,p,q,r,s,t,u int32
var v,w,c,x,d,y,z,A,B,C,D,E,F,G,e,H int32
_,_=B,F
b= *(*int32)(unsafe.Add(a,_consts[56]))
if b!=0{goto c
}
d:return 0
c:if b&1!=0{goto e
}
c=b
f:if c&8!=0{goto g
}
h:H=0
*(*uint8)(unsafe.Add(a,_consts[60]))=uint8(H)
goto d
e: *(*int32)(unsafe.Add(a,_consts[57]))=0
f= *(*int32)(unsafe.Add(a,_consts[58]))
if f!=0{goto i
}
j:h= *(*int32)(unsafe.Add(a,_consts[59]))
if h!=0{goto k
}
l:j= *(*int32)(unsafe.Add(a,_consts[61]))
if j!=0{goto m
}
n:l= *(*int32)(unsafe.Add(a,_consts[62]))
if l!=0{goto o
}
p:o= *(*int32)(unsafe.Add(a,_consts[63]))
if o!=0{goto q
}
r:q= *(*int32)(unsafe.Add(a,_consts[64]))
if q!=0{goto s
}
t:s= *(*int32)(unsafe.Add(a,_consts[65]))
if s!=0{goto u
}
v:u= *(*int32)(unsafe.Add(a,_consts[66]))
if u!=0{goto w
}
x:w= *(*int32)(unsafe.Add(a,_consts[56]))
c=w
goto f
i: *(*int32)(unsafe.Add(a,_consts[58]))=0
Fn13803(m,28082368)
a=m.M
g=m.ExcPending
if g==0{goto j
}
a:return 0
k: *(*int32)(unsafe.Add(a,_consts[59]))=0
Fn13803(m,28082384)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto l
m: *(*int32)(unsafe.Add(a,_consts[61]))=0
Fn13803(m,28082400)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto n
o: *(*int32)(unsafe.Add(a,_consts[62]))=0
Fn13803(m,28082416)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto p
q: *(*int32)(unsafe.Add(a,_consts[63]))=0
Fn13803(m,28082432)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto r
s: *(*int32)(unsafe.Add(a,_consts[64]))=0
Fn13803(m,28082448)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto t
u: *(*int32)(unsafe.Add(a,_consts[65]))=0
Fn13803(m,28082464)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto v
w: *(*int32)(unsafe.Add(a,_consts[66]))=0
Fn13803(m,28082480)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto x
g:x=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if x!=1{goto b
}
d=0
*(*uint8)(unsafe.Add(a,_consts[67]))=uint8(d)
y= *(*int32)(unsafe.Add(a,_consts[68]))
if y==d{goto b
}
z=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if z==0{goto y
}
z:E= *(*int32)(unsafe.Add(a,_consts[68]))
F=Fn37923(m,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[68]))=0
b:e= *(*int32)(unsafe.Add(a,_consts[70]))
if e!=0{goto A
}
B:goto h
y:A= *(*int32)(unsafe.Add(a,_consts[68]))
B=Fn37951(m,9763568,32,1,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn9927(m,3,1,9317785,8475272,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto z
A:Fn38023(m,e)
a=m.M
goto B
}
func Fn9822(m*base.Module,l0 int32){a:=m.M
var r,s,t,u,v,b,w,x,f,y,g,z,c,A,B,i int32
var C,D,j,k,E,F,G,H,d,e,I,l,h,J,K,L int32
var N,n,O,P,Q,o,p,R,q,S,T int32
var U int64
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
m.G0=t-32
u=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if u&2!=0{goto e
}
f:T=m.G0
m.G0=T+32
return
d:base.Wasm_trap_unreachable()
for{}
e:v=m.G0
b=v-160
m.G0=b
U= *(*int64)(unsafe.Add(a,_consts[71]))
if U!=0{goto g
}
o=0
h:p=l0+132
R= *(*int32)(unsafe.Add(a,_consts[72]))
q=2
*_i32(a,uint32(p+R<<(uint(q)%32)))=o
S= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(p+S<<(uint(q)%32)))=0
m.G0=b+160
goto f
g:w= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(b)+72)=w
Fn10026(m,b,l0)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
f=b+56
y= *(*int32)(unsafe.Add(a,_consts[71]))
g= *(*int32)(unsafe.Add(a,_consts[74]))
z=m.G0
c=z-160
m.G0=c
A= *_i32(a,uint32(g))
switch y-1{case 0:goto i
case 1:goto j
default:case 16:goto k
case 17:goto l
}
b:m.G0=c+160
Fn9833(m,b)
a=m.M
P=m.ExcPending
if P==0{Q=int32(*_u8(a,uint32(b)+56))
o=Q
goto h
}
c:return
a:I= *_i32(a,uint32(g)+12)
if I==0{goto b
}
l=0
h=A
m:J= *_i32(a,uint32(h))
K=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,d,f,J)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
if K!=0{goto b
}
N= *_i32(a,uint32(h)+8)
n=l+1
O= *_i32(a,uint32(g)+12)
if uint32(n)<uint32(O){l=n
h=N
goto m
}
goto b
l:H=0
*_u8(a,uint32(f))=uint8(H)
d=b
e=7673
goto a
k:G=1
*_u8(a,uint32(f))=uint8(G)
d=b
e=7672
goto a
j:j=0
*_u8(a,uint32(f))=uint8(j)
k=7671
E=int32(*_u8(a,uint32(b)+16))
if E&16==j{d=b
e=k
goto a
}
F= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+72)=F
d=c
e=k
goto a
i:B=1
*_u8(a,uint32(f))=uint8(B)
i=7670
C=int32(*_u8(a,uint32(b)+16))
if C&16==0{d=b
e=i
goto a
}
D= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+72)=D
d=c
e=i
goto a
}
func Fn10082(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var at,d,b,L,e,au,t,N,O,f,av,u,P,Q,g,aw int32
var v,R,c,ax,ay,az,S,T,aA,U,h,aB,w,V,x,aC int32
var aD,W,i,aE,y,X,n,Y,aF,Z,aG,z,aH,aI,aa,j int32
var aJ,A,ab,B,aK,aL,ac,k,aM,C,ad,aN,D,o,aO,ae int32
var l,aP,E,af,aQ,aR,ag,F,ah,G,aS,ai,aj,ak,aT,aU int32
var H,aV,I,J,q,aW,p,r,aX,al,aY,K,am,aZ,a0,a1 int32
var a2,an,ao,ap,a3,a4,s,a5,aq,a6 int32
var ar,as int64
at=m.G0
d=at-32
m.G0=d
b=Fn38022(m,24)
a=m.M
ar=0
*_i64(a,uint32(b)+4)=ar
*_i32(a,uint32(b))=8410325
*_i64(a,uint32(b)+12)=ar
*_i32(a,uint32(b)+20)=0
L=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=8565601
au=Fn9952(m,9413470,24)
a=m.M
*_i32(a,uint32(e)+16)=L
*_i32(a,uint32(e)+12)=L
*_i32(a,uint32(e)+8)=au
t=b+8
g:N= *_i32(a,uint32(t))
if N!=0{t=N+12
goto g
}
*_i32(a,uint32(t))=e
O=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=12
*_i32(a,uint32(f))=8835609
av=Fn9952(m,8835622,30)
a=m.M
*_i32(a,uint32(f)+16)=O
*_i32(a,uint32(f)+12)=O
*_i32(a,uint32(f)+8)=av
u=b+8
h:P= *_i32(a,uint32(u))
if P!=0{u=P+12
goto h
}
*_i32(a,uint32(u))=f
Q=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=4
*_i32(a,uint32(g))=8939413
aw=Fn9952(m,8649546,5)
a=m.M
*_i32(a,uint32(g)+16)=Q
*_i32(a,uint32(g)+12)=Q
*_i32(a,uint32(g)+8)=aw
v=b+8
i:R= *_i32(a,uint32(v))
if R!=0{v=R+12
goto i
}
*_i32(a,uint32(v))=g
c=Fn38022(m,24)
a=m.M
as=0
*_i64(a,uint32(c)+4)=as
*_i32(a,uint32(c))=8964579
*_i64(a,uint32(c)+12)=as
*_i32(a,uint32(c)+20)=0
if l1==0{goto b
}
*_i32(a,uint32(d)+28)=0
ax=Fn10054(m,l1,d+28)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto j
}
z=Fn9862(m,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=Fn37997(m,z)
a=m.M
aa=0
j=Fn38022(m,20)
a=m.M
*_i32(a,uint32(j)+4)=8
*_i32(a,uint32(j))=8934998
aJ=Fn9952(m,z,aI)
a=m.M
*_i32(a,uint32(j)+16)=aa
*_i32(a,uint32(j)+12)=aa
*_i32(a,uint32(j)+8)=aJ
Fn38023(m,z)
a=m.M
A=c+8
k:ab= *_i32(a,uint32(A))
if ab!=0{A=ab+12
goto k
}
*_i32(a,uint32(A))=j
*_i32(a,uint32(d)+16)=l2
B=Fn9949(m,8442666,d+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn37997(m,B)
a=m.M
ac=0
k=Fn38022(m,20)
a=m.M
*_i32(a,uint32(k)+4)=6
*_i32(a,uint32(k))=8699416
aM=Fn9952(m,B,aL)
a=m.M
*_i32(a,uint32(k)+16)=ac
*_i32(a,uint32(k)+12)=ac
*_i32(a,uint32(k)+8)=aM
Fn38023(m,B)
a=m.M
C=c+8
l:ad= *_i32(a,uint32(C))
if ad!=0{C=ad+12
goto l
}
*_i32(a,uint32(C))=k
b:if l4!=0{goto m
}
n:if l5!=0{goto o
}
p:K=b+12
q:am= *_i32(a,uint32(K))
if am!=0{K=am+16
goto q
}
*_i32(a,uint32(K))=c
Fn10068(m,l0,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=m.G0
a1=m.G4
if a0-a1<65536{goto r
}
a2=m.G0
m.G0=a2-32
an= *_i32(a,uint32(b)+16)
if an!=0{goto s
}
t:ao= *_i32(a,uint32(b)+12)
if ao!=0{goto u
}
v:ap= *_i32(a,uint32(b)+8)
if ap!=0{goto w
}
x:a3= *_i32(a,uint32(b)+20)
if a3!=0{goto y
}
z:s= *_i32(a,uint32(b)+4)
if s!=0{goto A
}
B:Fn38023(m,b)
a=m.M
a6=m.G0
m.G0=a6+32
m.G0=d+32
return 1
a:return 0
j:az= *_i32(a,uint32(d)+28)
S=20
T=az+S
aA=Fn37997(m,T)
a=m.M
U=0
h=Fn38022(m,S)
a=m.M
*_i32(a,uint32(h)+4)=8
*_i32(a,uint32(h))=8934998
aB=Fn9952(m,T,aA)
a=m.M
*_i32(a,uint32(h)+16)=U
*_i32(a,uint32(h)+12)=U
*_i32(a,uint32(h)+8)=aB
w=c+8
C:V= *_i32(a,uint32(w))
if V!=0{w=V+12
goto C
}
*_i32(a,uint32(w))=h
*_i32(a,uint32(d))=l2
x=Fn9949(m,8442666,d)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn37997(m,x)
a=m.M
W=0
i=Fn38022(m,20)
a=m.M
*_i32(a,uint32(i)+4)=6
*_i32(a,uint32(i))=8699416
aE=Fn9952(m,x,aD)
a=m.M
*_i32(a,uint32(i)+16)=W
*_i32(a,uint32(i)+12)=W
*_i32(a,uint32(i)+8)=aE
Fn38023(m,x)
a=m.M
y=c+8
D:X= *_i32(a,uint32(y))
if X!=0{y=X+12
goto D
}
*_i32(a,uint32(y))=i
n= *_i32(a,uint32(d)+28)
Y= *_i32(a,uint32(n)+4)
if Y&64!=0{goto b
}
aF= *_i32(a,uint32(n))
Z=aF-1
*_i32(a,uint32(n))=Z
if Z!=0{goto b
}
if Y&128!=0{goto E
}
Fn11415(m,n)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
E:Fn38023(m,n)
a=m.M
goto b
m:aN=Fn37997(m,l4)
a=m.M
D=aN+1
o=Fn38022(m,D)
a=m.M
if o==0{goto c
}
if D==0{goto c
}
base.MemoryCopy(m,o,l4,D)
c:aO=Fn37997(m,o)
a=m.M
ae=0
l=Fn38022(m,20)
a=m.M
*_i32(a,uint32(l)+4)=4
*_i32(a,uint32(l))=8922776
aP=Fn9952(m,o,aO)
a=m.M
*_i32(a,uint32(l)+16)=ae
*_i32(a,uint32(l)+12)=ae
*_i32(a,uint32(l)+8)=aP
Fn38023(m,o)
a=m.M
E=c+8
F:af= *_i32(a,uint32(E))
if af!=0{E=af+12
goto F
}
*_i32(a,uint32(E))=l
goto n
o:if l3==1{goto G
}
H:aV=Fn37997(m,l5)
a=m.M
I=aV+1
J=Fn38022(m,I)
a=m.M
if J==0{goto d
}
if I==0{goto d
}
base.MemoryCopy(m,J,l5,I)
d:q=J
I:aW=Fn37997(m,q)
a=m.M
p=Fn38022(m,16)
a=m.M
*_i64(a,uint32(p)+4)=1
r= *_i32(a,uint32(c)+4)
if r!=0{goto J
}
K: *_i32(a,uint32(p)+12)=aW
*_i32(a,uint32(p))=q
*_i32(a,uint32(c)+4)=p
aY=Fn38006(m,q,9357596)
a=m.M
if aY!=0{goto L
}
M:goto p
G:aQ=Fn38000(m,l5,9604375,9)
a=m.M
if aQ!=0{goto N
}
aR=Fn37988(m,l5,10)
a=m.M
if aR!=0{goto O
}
P:aS=Fn37997(m,l5)
a=m.M
ai=aS+l5
Q:aj=ai-l5
ak=1
aT=Fn38024(m,aj+ak,ak)
a=m.M
aU=Fn38001(m,aT,l5,aj)
a=m.M
H=aU
R:if H!=0{q=H
goto I
}
goto H
N:H=0
goto R
O:ag=Fn38006(m,l5,9605497)
a=m.M
if ag!=0{goto S
}
G=0
T:if G!=0{ai=G
goto Q
}
goto P
S:F=ag
U:ah=Fn38006(m,F+1,9605497)
a=m.M
if ah!=0{F=ah
goto U
}
G=F
goto T
J:aX= *_i32(a,uint32(r)+4)
if aX==0{goto e
}
al= *_i32(a,uint32(r))
if al==0{goto e
}
Fn38023(m,al)
a=m.M
e:Fn38023(m,r)
a=m.M
goto K
L: *_i32(a,uint32(p)+8)=1
goto M
r:base.Wasm_trap_unreachable()
for{}
s:Fn9997(m,an)
a=m.M
goto t
u:Fn9997(m,ao)
a=m.M
goto v
w:Fn9998(m,ap)
a=m.M
goto x
y:a4= *_i32(a,uint32(b))
Fn38023(m,a4)
a=m.M
goto z
A:a5= *_i32(a,uint32(s)+4)
if a5==0{goto f
}
aq= *_i32(a,uint32(s))
if aq==0{goto f
}
Fn38023(m,aq)
a=m.M
f:Fn38023(m,s)
a=m.M
goto B
}
func Fn10319(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,w,b,x,y,z,j,d,A,k,l,n,o,B,C,D int32
var E,F,e,G,H,g,I,J,K,L,N,O,P,p,h,Q int32
var R,S,T,U,q,V,W,i,r,s,t,X,u,Y,f,Z int32
var v,aa int32
_,_,_,_,_=G,I,K,N,P
c=0
w=m.G0
b=w-4128
m.G0=b
*_i32(a,uint32(b)+12)=c
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+12
*_i32(a,uint32(b))=b+8
y=Fn11538(m,x,9600560,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
j= *_i32(a,uint32(b)+12)
d= *_i32(a,uint32(b)+8)
if d==0{goto d
}
if j!=0{goto d
}
Fn11516(m,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b+4128
return
a:return
d:k= *_i32(a,uint32(l0)+16)
l=k-16
n= *_i32(a,uint32(l))
if n!=0{goto f
}
u=0
Fn13876(m,u,8859413,u)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
c:Fn15790(m,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=0
Fn10898(m,v,2,8550737,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:if d!=0{goto g
}
q=0
V=Fn15735(m,n,q)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
i=q
r=V
h:if r!=0{goto i
}
s=k-8
t= *_i32(a,uint32(s))
if t!=0{goto j
}
e: *_i32(a,uint32(s))=i
*_i32(a,uint32(l1)+8)=3
goto b
g:if l2==1{goto k
}
E=Fn15806(m,d,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=E
l:if e==0{f=c
goto c
}
G=28160004
H= *(*int32)(unsafe.Add(a,_consts[75]))
g=0
*(*int32)(unsafe.Add(a,_consts[75]))=g
I=28159992
J= *(*int32)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[76]))=g
K=28160008
L= *(*int32)(unsafe.Add(a,_consts[77]))
*(*int32)(unsafe.Add(a,_consts[77]))=g
N=28160012
O= *(*int32)(unsafe.Add(a,_consts[78]))
*(*int32)(unsafe.Add(a,_consts[78]))=0
P=28160000
p= *(*int32)(unsafe.Add(a,_consts[79]))
*(*int32)(unsafe.Add(a,_consts[79]))=1
h=Fn15808(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn15807(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[75]))=H
*(*int32)(unsafe.Add(a,_consts[76]))=J
*(*int32)(unsafe.Add(a,_consts[77]))=L
*(*int32)(unsafe.Add(a,_consts[78]))=O
*(*int32)(unsafe.Add(a,_consts[79]))=p
if p==0{goto m
}
n:if h==0{f=c
goto c
}
S= *_i32(a,uint32(l))
T=Fn15735(m,S,h)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i=h
r=T
goto h
k:o=Fn1381(m,d,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if o==0{f=c
goto c
}
C=Fn15805(m,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=C
goto l
m: *(*int32)(unsafe.Add(a,_consts[80]))=1
goto n
i:f=i
goto c
j:Fn15790(m,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto e
goto e
}
func Fn10777(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,t,u,c,i,j,v,w,x,y,z,A,B,e,C,k int32
var f,D,E,F,d,g,G,b,H,I,J,l,K,L,n,N int32
var O,P,Q,R,S,T,U,o,V,p,W,X,q int32
var h,Y,r,Z int64
_,_=Q,S
s=m.G0
t=m.G4
if s-t<65536{goto g
}
u=m.G0
c=u-16
m.G0=c
i= *_i32(a,uint32(l0))
if i!=0{goto h
}
i:y= *_i32(a,uint32(l0)+36)
z=m.T0[y].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,c+8,l1,c+15)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==1{q=2
goto d
}
B=int32(*_u8(a,uint32(c)+15))
if B==0{q=1
goto d
}
e= *_i32(a,uint32(l0)+20)
C= *_i32(a,uint32(e)+12)
k=3
f=Fn13257(m,C<<(uint(base.B2i32(l1&k==k))%32))
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l2)+8)=775
*_i32(a,uint32(l2))=f
E= *_i32(a,uint32(e)+12)
if E==0{goto e
}
F= *_i32(a,uint32(e))
d=F
g=0
h=0
j:G= *_i32(a,uint32(c)+8)
b=G+g
if l1&2==0{goto b
}
H=Fn13297(m,f,h,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto b
}
J=int32(*_u8(a,uint32(b+9)))
if J==0{goto b
}
l= *_i32(a,uint32(b))
K= *_i32(a,uint32(l))
*_i32(a,uint32(l))=K+1
b:if l1&1==0{goto c
}
L=int32(*_u8(a,uint32(b+9)))
if L!=0{goto k
}
l:O=int32(*_u8(a,uint32(d+4)))
if O==0{goto m
}
Y= *_i64(a,uint32(d+8))
S=Fn13303(m,f,Y,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c:U=int32(*_u8(a,uint32(b+9)))
if U==0{goto f
}
o= *_i32(a,uint32(b))
V= *_i32(a,uint32(o))
p=V-1
*_i32(a,uint32(o))=p
if p!=0{goto f
}
W= *_i32(a,uint32(b))
Fn13802(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f:r=h+1
Z=int64(*_u32(a,uint32(e)+12))
if uint64(r)<uint64(Z){d=d+112
g=g+16
h=r
goto j
}
e:m.G0=c+16
return
g:base.Wasm_trap_unreachable()
for{}
h:j= *_i32(a,uint32(i)+136)
v= *_i32(a,uint32(j)+556)
w= *_i32(a,uint32(v))
m.T0[w].(func(*base.Module,int32))(m,j)
a=m.M
x=m.ExcPending
if x==0{goto i
}
a:return
d: *_i32(a,uint32(l2)+8)=q
goto e
k:n= *_i32(a,uint32(b))
N= *_i32(a,uint32(n))
*_i32(a,uint32(n))=N+1
goto l
m:P= *_i32(a,uint32(d))
Q=Fn13286(m,f,P,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
goto c
}
func Fn10904(m*base.Module){a:=m.M
var b,q,h,C,D,i,r,j,s,E,t,k,c,l,f,F int32
var n,u,G,v,w,x,y,d,H,o,z,p,A,g,I,J int32
var K,L,N,B,O int32
var e int64
b= *(*int32)(unsafe.Add(a,_consts[81]))
e=0
*_i64(a,uint32(b)+256)=e
*_i64(a,uint32(b)+264)=e
*_i64(a,uint32(b)+272)=e
*_i64(a,uint32(b)+280)=e
*_i64(a,uint32(b)+288)=e
*_i64(a,uint32(b)+296)=e
q= *_i32(a,uint32(b)+16)
h=b+16
C= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[C].(func(*base.Module,int32,int32,int32))(m,b+256,h,4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=0
d:r=i<<2
j= *_i32(a,uint32(b+20+r))
if j==0{goto b
}
s= *_i32(a,uint32(j))
if s==0{goto b
}
E= *_i32(a,uint32(r)+uint32(_consts[83]))
k=j
l=s
t=k
c=l
e:f=t+E-4
F= *_i32(a,uint32(f))
n=q^F^f
u=8
if int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(n,u)!=c{goto f
}
G= *_i32(a,uint32(h))
v=8
*_i32(a,uint32(f))=G^(int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(v)%32))^base.I32_rotr(c,v))^f
w= *_i32(a,uint32(c))
if w!=0{k=c
l=w
t=k
c=l
goto e
}
b:x=i+1
if x!=30{i=x
goto d
}
y= *_i32(a,uint32(b)+184)
if y!=0{goto g
}
c:B=0
Fn8856(m,1,B,B)
a=m.M
O=m.ExcPending
if O==0{return
}
a:return
f:Fn11412(m,9034478)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:Fn11412(m,9034478)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:Fn11412(m,9034478)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:d=y
j:H= *_i32(a,uint32(d)+12)
o=q^H
z=d+12
p=o^z
A=8
g=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(A)%32))^base.I32_rotr(p,A)
if g&2097151!=0{goto i
}
I= *_i32(a,uint32(d)+4)
if I!=g{goto h
}
*_i32(a,uint32(d)+4)=g
J= *_i32(a,uint32(h))
*_i32(a,uint32(d)+12)=J^o
if o!=z{d=g
goto j
}
goto c
goto c
}
func Fn10946(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var A,b,h,i,o,B,C,p,D,d,E,F,G,q,r,H int32
var I,J,s,j,t,K,L,N,c,e,k,l,u,O,v,w int32
var n,f,g,P,x,Q int32
var y,z,R,S int64
_,_=H,K
A=m.G0
b=A-1168
m.G0=b
*_i32(a,uint32(b)+148)=12289
*_i32(a,uint32(b)+144)=l0
h= -1
if l4==0{i=h
goto c
}
y= *_i64(a,uint32(l4))
if 2147482<uint64(y){i= -1
goto c
}
z=1000
R= *_i64(a,uint32(l4)+8)
S=base.I64_div_s(R,z)
i=base.I32_wrap_i64(y*z+S)
c:o=Fn14047(m,b+144,1,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_i16(a,uint32(b)+150))
if 0<o{goto d
}
p=o
e:switch p+1{case 0:goto f
case 1:c=73
e=h
goto b
default:}
*_i32(a,uint32(b)+12)=128
d=Fn14022(m,l0,b+16,b+12)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if d!= -1{goto g
}
N= *(*int32)(unsafe.Add(a,_consts[16]))
c=N
e= -1
b:if l6!=0{goto h
}
i:if l5!=0{goto j
}
k:m.G0=b+1168
return e
a:return 0
f:D= *(*int32)(unsafe.Add(a,_consts[16]))
c=D
e=h
goto b
d:p=C
goto e
g:F= *_i32(a,uint32(b)+12)
Fn10945(m,b+16,F,l1,l2,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
q= *_i32(a,uint32(l7))
if q&1!=0{goto l
}
s=q
m:j=0
if s&2==j{c=j
e=d
goto b
}
t=4
K=Fn14030(m,d,6,t,l7+20,t)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=j
e=d
goto b
l:r=1
*_i32(a,uint32(b)+144)=r
H=Fn14030(m,d,6,r,b+144,4)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l7))
s=J
goto m
h: *_i32(a,uint32(l6))=c
goto i
j:k=b+144
l=Fn37789(m,c)
a=m.M
u=Fn37997(m,l)
a=m.M
if 1024<=uint32(u){goto n
}
v=u+1
if v!=0{goto o
}
p:w=0
q:if w!=0{goto r
}
n=k
s:f=Fn37997(m,n)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
x=g+20
if f!=0{goto t
}
u:Q=0
*_u8(a,uint32(x+f))=uint8(Q)
*_i32(a,uint32(l5))=g
goto k
n:base.MemoryCopy(m,k,l,int32(1023))
O=0
*_u8(a,uint32(b+1167))=uint8(O)
w=68
goto q
o:base.MemoryCopy(m,k,l,v)
goto p
r:n=8646096
goto s
t:base.MemoryCopy(m,x,n,f)
goto u
}
func Fn11038(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,b,d,x,y,z,A,l,c,B,i,n,j,C,k,D int32
var E,o,F,p,q,r,e,G,H,I,s,J,K,f,L,N int32
var t,O,P,Q,R,S,g,T,U,u,V,v,W int32
var h int64
_,_=D,R
w=m.G0
b=w-1056
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[84]))
if d==0{goto a
}
x=Fn11225(m,d,0,0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x!=0{goto a
}
h=0
*_i64(a,uint32(b)+1048)=h
*_i64(a,uint32(b)+1040)=h
*_i64(a,uint32(b)+1032)=h
*_i64(a,uint32(b)+1024)=h
z=Fn11213(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z!=0{goto c
}
e:l=1024
base.MemoryFill(m,b,int32(0),l)
c=Fn11211(m,d,b,l)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if c<=0{goto c
}
i= *_i32(a,uint32(b)+1024)
if i!=0{goto f
}
k=c
g:D=Fn13743(m,b+1024,k,0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
o= *_i32(a,uint32(b)+1024)
F= *_i32(a,uint32(o)+16)
p=o
q=k
r=F
h:if c!=0{goto i
}
j:e= *_i32(a,uint32(b)+1024)
*_i32(a,uint32(e)+16)=q
G= *(*int32)(unsafe.Add(a,_consts[85]))
if G!=0{goto k
}
J=Fn11039(m,l1,b+1024,0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J!=0{goto l
}
if c!=1024{goto c
}
O=Fn11213(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O==0{goto e
}
c:Q= *_i32(a,uint32(b)+1024)
if Q==0{goto a
}
R=Fn11039(m,l1,b+1024,1)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
g= *_i32(a,uint32(b)+1024)
if g==0{goto a
}
T=int32(*_u8(a,uint32(g)+4))
if T&64!=0{goto a
}
U= *_i32(a,uint32(g))
u=U-1
*_i32(a,uint32(g))=u
if u!=0{goto a
}
Fn11415(m,g)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
a:m.G0=b+1056
return
b:return
d:Fn11415(m,v)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto a
f:n= *_i32(a,uint32(i)+16)
j=n+c
C= *_i32(a,uint32(b)+1028)
if uint32(j)<uint32(C){p=i
q=j
r=n
goto h
}
k=j
goto g
i:base.MemoryCopy(m,p+r+20,b,c)
goto j
k:H=int32(*_u8(a,uint32(e)+4))
if H&64!=0{goto a
}
I= *_i32(a,uint32(e))
s=I-1
*_i32(a,uint32(e))=s
if s!=0{goto a
}
v=e
goto d
l:f= *_i32(a,uint32(b)+1024)
if f==0{goto a
}
L=int32(*_u8(a,uint32(f)+4))
if L&64!=0{goto a
}
N= *_i32(a,uint32(f))
t=N-1
*_i32(a,uint32(f))=t
if t==0{v=f
goto d
}
goto a
goto a
}
func Fn11592(m*base.Module,l0 int32){a:=m.M
var o,p,q,r,s,t,c,u,f,v,w,d,x,y,g,e int32
var z,A,b,h,B,i,C,D,E,F,G,j,H,k,I,J int32
var K,L,N,O,P,Q,R,S,l,T,U,V,n,W,X,Y int32
var Z int32
_=K
o=m.G0
p=m.G4
if o-p<65536{goto h
}
q=m.G0
m.G0=q-32
r=int32(*_u8(a,uint32(l0)+76))
if r!=2{goto d
}
s= *_i32(a,uint32(l0)+84)
t=m.G0
c=t-16
m.G0=c
*_i32(a,uint32(c)+12)=s
Fn13319(m,28094152,9884,c+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=16
m.G0=c+f
v= *_i32(a,uint32(l0)+84)
w=m.G0
d=w-f
m.G0=d
*_i32(a,uint32(d)+12)=v
x= *(*int32)(unsafe.Add(a,_consts[86]))
Fn13319(m,x,8761,d+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
m.G0=d+16
g= *(*int32)(unsafe.Add(a,_consts[87]))
e= *_i32(a,uint32(g)+20)
if e==0{goto d
}
z= *_i32(a,uint32(l0)+84)
A= *_i32(a,uint32(g)+16)
b=A+e<<5-32
h=e
i:B=int32(*_u8(a,uint32(b+8)))
if B==0{goto c
}
i= *_i32(a,uint32(b))
C=int32(*_u8(a,uint32(i)))
if C!=1{goto c
}
D= *_i32(a,uint32(i)+364)
E= *_i32(a,uint32(D)+84)
if E!=z{goto c
}
F= *(*int32)(unsafe.Add(a,_consts[87]))
Fn13308(m,F,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:j=h-1
if j!=0{b=b-32
h=j
goto i
}
d:H= *_i32(a,uint32(l0)+72)
if H==0{goto b
}
k= *_i32(a,uint32(l0)+32)
if k!=0{goto j
}
e:P=int32(*_u8(a,uint32(l0)+76))
if P!=2{goto b
}
Q= *_i32(a,uint32(l0)+84)
Fn13408(m,Q,2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:S= *_i32(a,uint32(l0)+52)
if S==0{goto f
}
l= *_i32(a,uint32(l0)+64)
if l==0{goto f
}
T= *_i32(a,uint32(l0)+56)
m.T0[l].(func(*base.Module,int32))(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
f: *_i32(a,uint32(l0)+72)=0
V=int32(*_u8(a,uint32(l0)+76))
if V!=2{goto g
}
n= *_i32(a,uint32(l0)+24)
if n==0{goto g
}
Fn11584(m,n,-1,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[88]))
Fn13319(m,X,8650,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
g:Z=m.G0
m.G0=Z+32
return
h:base.Wasm_trap_unreachable()
for{}
a:return
j:I=int32(*_u8(a,uint32(l0)+76))
J= *_i32(a,uint32(l0)+84)
K=m.T0[k].(func(*base.Module,int32,int32)int32)(m,I,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+72)
if N==0{goto b
}
O= *_i32(a,uint32(l0)+32)
if O!=0{goto b
}
goto e
goto e
}
func Fn11751(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,S,b,w,T,x,U,e,y,z,A,B,V,W,X,C int32
var Y,k,l,n,o,Z,f,aa,ab,D,p,q,r,ac,E,c int32
var F,ad,g,G,ae,d,H,af,I,J,s,t,K,u,L,N int32
var v,h,ag,ah,O,ai,aj,ak,P,Q,al,am,i,an,ao,R int32
var ap,aq,ar int32
_,_=aj,aq
j=0
S=m.G0
b=S-16
m.G0=b
w=1
T= *_i32(a,uint32(l0)+28)
if T!=w{goto i
}
e=l0+48
y=9
z=32
A=1
B=int32(*_u8(a,uint32(l0)+56))
if B!=6{goto j
}
X= *_i32(a,uint32(e))
C=Fn12028(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if C!=0{f=C
goto c
}
k=y
l=e
n=z
o=A
d:Fn11503(m,k,o,0,n,l)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e:m.G0=b+16
return
c:aa=Fn13254(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aa
D= *(*int32)(unsafe.Add(a,_consts[89]))
if D!=0{goto k
}
l:c=0
f:F= *_i32(a,uint32(f)+68)
if F!=0{goto m
}
n:al= *(*int32)(unsafe.Add(a,_consts[90]))
if f!=al{goto e
}
am= *(*int32)(unsafe.Add(a,_consts[55]))
i= *_i32(a,uint32(am)+100)
*_i32(a,uint32(b))=i
an=int32(*_u8(a,uint32(i)+4))
if an&64!=0{goto o
}
ao= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ao+1
R=262
p: *_i32(a,uint32(b)+8)=R
ap= *_i32(a,uint32(l1))
aq=Fn13302(m,ap,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto e
i:x=1
Fn11502(m,x,x)
a=m.M
U=m.ExcPending
if U==0{k=w
l=j
n=j
o=j
goto d
}
a:return
j:if B!=8{k=y
l=e
n=z
o=A
goto d
}
V= *_i32(a,uint32(e))
W= *_i32(a,uint32(V)+16)
f=W
goto c
k:p=D
q:q= *_i32(a,uint32(p)+12)
if q!=0{goto r
}
s:E= *_i32(a,uint32(p)+32)
if E!=0{p=E
goto q
}
goto l
r:r= *_i32(a,uint32(q)+12)
ac=int32(*_u8(a,uint32(q)))
if ac!=1{c=r
goto f
}
if r!=0{c=r
goto f
}
goto s
m:ad= *_i32(a,uint32(f)+64)
g=ad
G=F<<5
t:ae=int32(*_u8(a,uint32(g+8)))
if ae==0{goto b
}
d= *_i32(a,uint32(g))
H= *_i32(a,uint32(d)+4)
if H&1!=0{goto g
}
af= *_i32(a,uint32(d)+12)
if af==c{goto g
}
if H&4!=0{goto b
}
I= *_i32(a,uint32(d)+16)
if I!=0{goto u
}
J=d
v:s= *_i32(a,uint32(J)+12)
if s!=0{goto w
}
x:if c==0{goto y
}
u=c
z:L=base.B2i32(s==u)
if L==0{goto A
}
B:v=L
h:if v==0{goto b
}
g:h= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b))=h
ag=int32(*_u8(a,uint32(h)+4))
if ag&64!=0{goto C
}
ah= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ah+1
O=262
D: *_i32(a,uint32(b)+8)=O
ai= *_i32(a,uint32(l1))
aj=Fn13302(m,ai,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:P=32
Q=G-P
if Q!=0{g=g+P
G=Q
goto t
}
goto n
u:J=I
goto v
w:t=s
E:if c==t{goto F
}
K= *_i32(a,uint32(t)+8)
if K!=0{t=K
goto E
}
goto x
F:v=1
goto h
y:v=0
goto h
A:N= *_i32(a,uint32(u)+8)
if N!=0{u=N
goto z
}
goto B
C:O=6
goto D
o:R=6
goto p
}
func Fn11759(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,b,d,z,g,A,B,C,j,D,k,E,F,e,c,l int32
var n,G,o,H,h,I,J,p,K,q,L,r,s,N,O,P int32
var Q,R,S,T,U,f,t,u,v,w,i,x,V int32
y=m.G0
b=y-16
m.G0=b
d= *_i32(a,uint32(l1))
z=int32(*_u8(a,uint32(l1)+8))
if z==6{e=l1
c=d
goto b
}
*_i32(a,uint32(b))=d
g= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=g
A= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=A
if g&65280!=0{goto h
}
j=g
i:if j&255==6{goto j
}
k=Fn11532(m,b,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if k!=0{e=b
c=k
goto b
}
Fn11508(m,1,4,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
x=b
k:Fn13803(m,x)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l:m.G0=b+16
return
b:l=int32(*_u8(a,uint32(l2)+8))
if l==3{h=1
goto d
}
if l!=2{goto m
}
h=0
d:I=int32(*_u8(a,uint32(c)+4))
if I&32==0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[91]))
p= *_i32(a,uint32(c))
if uint32(J)<=uint32(int32(uint32(p-1)>>2)){goto c
}
K= *(*int32)(unsafe.Add(a,_consts[34]))
q= *_i32(a,uint32(K+p))
if q==0{goto c
}
L= *_i32(a,uint32(q)+16)
if L&11==8{goto n
}
r=2
o: *_i32(a,uint32(l0)+8)=r
e:if e!=b{goto l
}
x=e
goto k
h:B= *_i32(a,uint32(d))
*_i32(a,uint32(d))=B+1
C=int32(*_u8(a,uint32(b)+8))
j=C
goto i
j:D= *_i32(a,uint32(b))
e=b
c=D
goto b
a:return
m:n=Fn11524(m,l2,2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if n!=2{goto p
}
o=2
Fn11508(m,o,o,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto e
p:h=base.B2i32(n!=0)
goto d
c:if h==0{goto q
}
T=Fn12028(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
f=T
f:t=2
if f==0{i=t
goto g
}
u= *_i32(a,uint32(f)+16)
if u&8==0{i=t
goto g
}
v=3
if u&v!=0{goto r
}
w=v
s:i=w
g: *_i32(a,uint32(l0)+8)=i
goto e
n:r=3
goto o
q:s= *(*int32)(unsafe.Add(a,_consts[87]))
N=int32(*_u8(a,uint32(c)+20))
if N==92{goto t
}
R=Fn13252(m,s,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=R
goto f
t:O= *_i32(a,uint32(c)+16)
P=Fn13250(m,s,c+21,O-1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f=P
goto f
r:w=2
goto s
}
func Fn11793(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,D,c,f,E,o,p,F,q,G,r,H,I,s,J,k int32
var e,h,K,t,L,l,n,u,v,w,i,x,j,y,N,O int32
var P,Q,R,S,d,T,U,V,W,z,A,B,X,C,Y,b int32
g=0
D=m.G0
c=D-32
m.G0=c
f= *_i32(a,uint32(l0)+52)
if f&8388608==g{goto h
}
if l1==0{goto f
}
if f&16==0{goto g
}
i:p=0
Fn13870(m,2,9365377,p)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
b=p
a:m.G0=c+32
return b
b:if l2==0{goto d
}
T= *_i32(a,uint32(l0)+60)
if l2==T{goto d
}
U=int32(*_u8(a,uint32(l2)))
if U!=1{goto d
}
V= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(c))=V
Fn13870(m,2,9365659,c)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
b=0
goto a
g:k=1
e= *_i32(a,uint32(l0)+60)
if e==0{d=k
goto b
}
h= *_i32(a,uint32(l1)+16)
if h==e{d=k
goto b
}
K=int32(*_u8(a,uint32(e)+16))
if K&1!=0{goto j
}
w=h
k:i= *_i32(a,uint32(w)+8)
x=base.B2i32(i==e)
if i==e{j=x
goto e
}
if i!=0{w=i
goto k
}
j=x
e:y=j
l:if y!=0{d=k
goto b
}
N= *_i32(a,uint32(l0)+60)
O= *_i32(a,uint32(N)+4)
P= *_i32(a,uint32(l0)+56)
Q= *_i32(a,uint32(l1)+16)
R= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(c)+24)=R
*_i32(a,uint32(c)+20)=P
*_i32(a,uint32(c)+16)=O
Fn13870(m,2,9365742,c+16)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
b=0
goto a
m:if f&131072==0{d=g
goto b
}
I= *_i32(a,uint32(l0)+204)
if I==0{d=g
goto b
}
s=0
Fn13870(m,2,9365217,s)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
b=s
goto a
f:q=1
if f&16!=0{d=q
goto b
}
G= *_i32(a,uint32(l0)+60)
if G==0{d=q
goto b
}
r=0
Fn13870(m,2,9365536,r)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
b=r
goto a
n:if o==0{goto m
}
goto f
h:E= *_i32(a,uint32(l0)+12)
o=E&536870912
if l1==0{goto n
}
if f&16!=0{goto i
}
if o==0{d=g
goto b
}
goto g
c:return 0
j:t= *_i32(a,uint32(h)+312)
if t==0{goto o
}
L= *_i32(a,uint32(h)+328)
l=L
n=t-1
p:u= *_i32(a,uint32(l))
v=base.B2i32(u==e)
if u==e{j=v
goto e
}
if n!=0{l=l+4
n=n-1
goto p
}
j=v
goto e
o:y=0
goto l
d:z=1
if d==0{b=z
goto a
}
A= *_i32(a,uint32(l0)+60)
if l2==A{b=z
goto a
}
if A==0{goto q
}
C=0
Fn13870(m,2,9365453,C)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
b=C
goto a
q:B=0
Fn13870(m,2,9365292,B)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
b=B
goto a
}
func Fn11846(m*base.Module,l0 int32){a:=m.M
var t,c,b,k,u,f,g,h,v,i,j,w,x,l,y,n int32
var d,z,o,p,q,A,B,C,r,D,s,e,E int32
t=m.G0
c=t-32
m.G0=c
b= *(*int32)(unsafe.Add(a,_consts[92]))
k= *_i32(a,uint32(b)+4)
if k&16785408!=8192{goto a
}
u= *_i32(a,uint32(b)+28)
f= *_i32(a,uint32(u-12))
if f&131072!=0{goto d
}
if f&33423359==0{goto a
}
if f&16384!=0{goto a
}
i= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=i+1
j= *(*int32)(unsafe.Add(a,_consts[93]))
if uint32(i)<uint32(j){goto e
}
*(*int32)(unsafe.Add(a,_consts[93]))=j<<2
x= *_i32(a,uint32(b)+68)
l=Fn11463(m,x,j*112)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(b)+68)=l
n=l
f:d=n+i*28
*_i32(a,uint32(d)+24)=124
*_i64(a,uint32(d)+4)= -1
*_i64(a,uint32(d)+12)=4294967295
z= *(*int32)(unsafe.Add(a,_consts[94]))
*_i32(a,uint32(d)+20)=z
a:o=1
*_u8(a,uint32(c)+8)=uint8(o)
if l0!=0{goto g
}
p=o
h: *_i32(a,uint32(c)+24)=p
if k&4096!=0{goto i
}
q=62
j:A=Fn11847(m,0,q,c+8,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
*_i32(a,uint32(A)+16)= -1
k:m.G0=c+32
return
c:e=s+g*28
*_i32(a,uint32(e)+24)=201
*_i64(a,uint32(e)+4)= -1
*_i64(a,uint32(e)+12)=4294967295
E= *(*int32)(unsafe.Add(a,_consts[94]))
*_i32(a,uint32(e)+20)=E
goto k
l: *(*int32)(unsafe.Add(a,_consts[93]))=h<<2
C= *_i32(a,uint32(b)+68)
r=Fn11463(m,C,h*112)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(b)+68)=r
s=r
goto c
d:g= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=g+1
h= *(*int32)(unsafe.Add(a,_consts[93]))
if uint32(h)<=uint32(g){goto l
}
v= *_i32(a,uint32(b)+68)
s=v
goto c
e:w= *_i32(a,uint32(b)+68)
n=w
goto f
b:return
g: *_i64(a,uint32(c)+16)=1
p=4
goto h
i:q=111
goto j
}
func Fn12062(m*base.Module,l0 int32){a:=m.M
var c,b,f,g,u,v,h,d,i,w,j,k,x,y,z,A int32
var B,C,l,n,D,E,o,e,p,F,q,r,G,H,I,s int32
var t,J int32
c=m.G0
b=c+ -64
m.G0=b
f= *_i32(a,uint32(l0)+32)
if f==0{goto a
}
g= *_i32(a,uint32(f)+12)
if g==0{goto a
}
u=int32(*_u8(a,uint32(g)))
if u==1{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[95]))
h=9844351
d= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(d)+12)
if i!=0{goto c
}
j=h
k=h
d:x= *_i32(a,uint32(d)+8)
y= *_i32(a,uint32(l0)+28)
z= *_i32(a,uint32(d)+20)
A= *_i32(a,uint32(g)+104)
B= *_i32(a,uint32(f))
C= *_i32(a,uint32(B)+20)
l= *_i32(a,uint32(d)+24)
*_i32(a,uint32(c+-4))=l
*_i32(a,uint32(c+-12))=C
*_i32(a,uint32(c+-16))=A
if l==z{goto e
}
n=8465638
f: *_i32(a,uint32(c+-8))=n
*_i32(a,uint32(b)+44)=y
*_i32(a,uint32(b)+40)=x
*_i32(a,uint32(b)+36)=k
*_i32(a,uint32(b)+32)=j
Fn13876(m,v,9038521,c+-32)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
g:m.G0=b- -64
return
a:E= *(*int32)(unsafe.Add(a,_consts[95]))
o=9844351
e= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(e)+12)
if p!=0{goto h
}
q=o
r=o
i:G= *_i32(a,uint32(e)+8)
H= *_i32(a,uint32(l0)+28)
I= *_i32(a,uint32(e)+20)
s= *_i32(a,uint32(e)+24)
*_i32(a,uint32(c+-44))=s
if s==I{goto j
}
t=8465638
k: *_i32(a,uint32(c+-48))=t
*_i32(a,uint32(b)+12)=H
*_i32(a,uint32(b)+8)=G
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=q
Fn13876(m,E,9038451,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto g
c:w= *_i32(a,uint32(i)+4)
j=w+20
k=9362338
goto d
e:n=8406670
goto f
b:return
h:F= *_i32(a,uint32(p)+4)
q=F+20
r=9362338
goto i
j:t=8406670
goto k
}
func Fn12162(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,e,v,f,w,x,b,c,l,y,h,z,A,n,B,i int32
var C,D,E,F,o,d,G,p,j,H,q,I,r,k,J,K int32
var s,L,N,t,O,P,Q,R,g int32
_=P
u= *_i32(a,uint32(l1)+8)
e=l0+u
v= *_i32(a,uint32(l1)+4)
f=l0+v
w=int32(*_u8(a,uint32(f)+8))
if w!=6{goto c
}
x=int32(*_u8(a,uint32(e)+8))
if x!=6{goto c
}
b= *_i32(a,uint32(e))
c= *_i32(a,uint32(f))
l= *_i32(a,uint32(c)+16)
if l==0{goto e
}
n= *_i32(a,uint32(b)+16)
if n==0{goto f
}
E= *_i32(a,uint32(c)+4)
F= *_i32(a,uint32(b)+4)
o=l+n
d=Fn11462(m,(o+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(d)+16)=o
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d))=1
p=d+20
j= *_i32(a,uint32(c)+16)
if j!=0{goto g
}
h:H= *_i32(a,uint32(b)+16)
q=H+1
if q!=0{goto i
}
j: *_i32(a,uint32(d)+4)=E&F&512|22
I= *_i32(a,uint32(l1)+12)
r=l0+I
*_i32(a,uint32(r))=d
k=r
d: *_i32(a,uint32(k)+8)=262
g=l1
b:return g+28
c: *_i32(a,uint32(l0))=l1
J=int32(*_u8(a,uint32(f)+8))
if J==0{goto k
}
s=f
l:L=int32(*_u8(a,uint32(e)+8))
if L==0{goto m
}
t=e
n:O= *_i32(a,uint32(l1)+12)
P=Fn13677(m,l0+O,s,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0))
g=R
goto b
e:y= *_i32(a,uint32(l1)+12)
h=l0+y
*_i32(a,uint32(h))=b
z=int32(*_u8(a,uint32(b)+4))
if z&64==0{A= *_i32(a,uint32(b))
*_i32(a,uint32(b))=A+1
k=h
goto d
}
*_i32(a,uint32(h)+8)=6
g=l1
goto b
f:B= *_i32(a,uint32(l1)+12)
i=l0+B
*_i32(a,uint32(i))=c
C=int32(*_u8(a,uint32(c)+4))
if C&64==0{D= *_i32(a,uint32(c))
*_i32(a,uint32(c))=D+1
k=i
goto d
}
*_i32(a,uint32(i)+8)=6
g=l1
goto b
a:return 0
g:base.MemoryCopy(m,p,c+20,j)
goto h
i:base.MemoryCopy(m,p+j,b+20,q)
goto j
k:Fn12084(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
s=28089048
goto l
m:Fn12086(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
t=28089048
goto n
}
func Fn12200(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,d,v,w,x,c,j,e,k,y,z,A,B,b,f,g int32
var C,l,D,n,E,F,G,H,o,I,p,J,K,q,r,L int32
var N,O,s,t,P,u,Q,R,h int32
_,_=J,N
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(l1)+4)
d=l0+i
v=int32(*_u8(a,uint32(d)+8))
switch v{case 0:goto g
default:c=d
case 10:goto h
}
b:j=int32(*_u8(a,uint32(c)+8))
e= *_i32(a,uint32(l1)+8)
k=l0+e
y=int32(*_u8(a,uint32(k)+8))
if j!=y{goto i
}
if uint32(j)<4{goto j
}
z=Fn13691(m,c,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l1)+8)
b=z
f=B
c:g=l0+f
C=int32(*_u8(a,uint32(g)+9))
if C==0{goto d
}
l= *_i32(a,uint32(g))
D= *_i32(a,uint32(l))
n=D-1
*_i32(a,uint32(l))=n
if n!=0{goto d
}
E= *_i32(a,uint32(g))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d:G= *(*int32)(unsafe.Add(a,_consts[33]))
if G!=0{goto k
}
o=int32(*_u8(a,uint32(l1)+27))
if o!=18{goto l
}
if b!=0{goto m
}
J=27830836
K= *(*int32)(unsafe.Add(a,_consts[96]))
q=K-1
*(*int32)(unsafe.Add(a,_consts[96]))=q
r= *_i32(a,uint32(l1)+36)
if q==0{goto n
}
o:L=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if L==1{u=r
goto e
}
h=r
f:return h
h:x= *_i32(a,uint32(d))
c=x+8
goto b
g:Fn12090(m,i,l0)
a=m.M
w=m.ExcPending
if w==0{c=28089048
goto b
}
a:return 0
i:b=0
f=e
goto c
j:b=1
f=e
goto c
k:H= *_i32(a,uint32(l0))
return H
e:Q=Fn12112(m,l0,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=Q
goto f
p:if b==0{goto q
}
N=27830836
O= *(*int32)(unsafe.Add(a,_consts[96]))
s=O-1
*(*int32)(unsafe.Add(a,_consts[96]))=s
t= *_i32(a,uint32(l1)+36)
if s==0{goto r
}
s:P=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if P!=1{h=t
goto f
}
u=t
goto e
l:if o==34{goto p
}
I= *_i32(a,uint32(l1)+12)
if b!=0{goto t
}
p=2
u: *_i32(a,uint32(l0+I)+8)=p
return l1+28
t:p=3
goto u
m:return l1+56
n: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
q:return l1+56
r: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
}
func Fn12206(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,d,v,w,x,c,j,e,k,y,z,A,B,b,f,g int32
var C,l,D,n,E,F,G,H,o,I,p,J,K,q,r,L int32
var N,O,s,t,P,u,Q,R,h int32
_,_=J,N
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(l1)+4)
d=l0+i
v=int32(*_u8(a,uint32(d)+8))
switch v{case 0:goto g
default:c=d
case 10:goto h
}
b:j=int32(*_u8(a,uint32(c)+8))
e= *_i32(a,uint32(l1)+8)
k=l0+e
y=int32(*_u8(a,uint32(k)+8))
if j!=y{goto i
}
if uint32(j)<4{goto j
}
z=Fn13691(m,c,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l1)+8)
b=z^1
f=B
c:g=l0+f
C=int32(*_u8(a,uint32(g)+9))
if C==0{goto d
}
l= *_i32(a,uint32(g))
D= *_i32(a,uint32(l))
n=D-1
*_i32(a,uint32(l))=n
if n!=0{goto d
}
E= *_i32(a,uint32(g))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d:G= *(*int32)(unsafe.Add(a,_consts[33]))
if G!=0{goto k
}
o=int32(*_u8(a,uint32(l1)+27))
if o!=18{goto l
}
if b!=0{goto m
}
J=27830836
K= *(*int32)(unsafe.Add(a,_consts[96]))
q=K-1
*(*int32)(unsafe.Add(a,_consts[96]))=q
r= *_i32(a,uint32(l1)+36)
if q==0{goto n
}
o:L=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if L==1{u=r
goto e
}
h=r
f:return h
h:x= *_i32(a,uint32(d))
c=x+8
goto b
g:Fn12090(m,i,l0)
a=m.M
w=m.ExcPending
if w==0{c=28089048
goto b
}
a:return 0
i:b=1
f=e
goto c
j:b=0
f=e
goto c
k:H= *_i32(a,uint32(l0))
return H
e:Q=Fn12112(m,l0,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=Q
goto f
p:if b==0{goto q
}
N=27830836
O= *(*int32)(unsafe.Add(a,_consts[96]))
s=O-1
*(*int32)(unsafe.Add(a,_consts[96]))=s
t= *_i32(a,uint32(l1)+36)
if s==0{goto r
}
s:P=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if P!=1{h=t
goto f
}
u=t
goto e
l:if o==34{goto p
}
I= *_i32(a,uint32(l1)+12)
if b!=0{goto t
}
p=2
u: *_i32(a,uint32(l0+I)+8)=p
return l1+28
t:p=3
goto u
m:return l1+56
n: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
q:return l1+56
r: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
}
func Fn12220(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,b,D,c,p,q,r,E,d,e,F,G,g,H,s,h int32
var i,j,t,u,v,k,w,l,I,J,f,K,x,L,y,N int32
var O,P,Q,R,S,z,A,T,U,V,B int32
var W,X,Y,Z int64
var aa,ab,ac,ad,n,o float64
_=R
C= *_i32(a,uint32(l1)+8)
b=l0+C
D= *_i32(a,uint32(l1)+4)
c=l0+D
p=int32(*_u8(a,uint32(c)+8))
if p!=4{goto j
}
q=int32(*_u8(a,uint32(b)+8))
if q!=4{goto k
}
X= *_i64(a,uint32(c))
Y= *_i64(a,uint32(b))
if X!=Y{goto c
}
f:return l1+56
g:return B
c:R=27830836
S= *(*int32)(unsafe.Add(a,_consts[96]))
z=S-1
*(*int32)(unsafe.Add(a,_consts[96]))=z
A= *_i32(a,uint32(l1)+36)
if z==0{goto l
}
m:T=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if T!=1{B=A
goto g
}
U=Fn12112(m,l0,A)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return U
b:P=Fn12209(m,l0,l1,c,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
B=P
goto g
n:E=int32(*_u8(a,uint32(b)+8))
if E!=6{goto b
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{f=1
goto d
}
F=int32(*_i8(a,uint32(d)+20))
if F<=57{goto o
}
p:g= *_i32(a,uint32(d)+16)
H= *_i32(a,uint32(e)+16)
if g!=H{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto h
}
i=d+s
j=e+s
t=g
q:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto r
}
l=u-v
h:f=base.B2i32(l==0)
d:K=int32(*_u8(a,uint32(b)+9))
if K==0{goto i
}
x= *_i32(a,uint32(b))
L= *_i32(a,uint32(x))
y=L-1
*_i32(a,uint32(x))=y
if y!=0{goto i
}
N= *_i32(a,uint32(b))
Fn11415(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i:if f!=0{goto f
}
goto c
e:if base.F64_eq(o,n)!=0{goto f
}
goto c
s:r=int32(*_u8(a,uint32(b)+8))
if r!=5{goto t
}
ac= *_f64(a,uint32(c))
ad= *_f64(a,uint32(b))
n=ac
o=ad
goto e
j:switch p-5{case 0:goto s
case 1:goto n
default:goto b
}
k:if q!=5{goto b
}
W= *_i64(a,uint32(c))
aa= *_f64(a,uint32(b))
n=base.F64_convert_i64_s(W)
o=aa
goto e
t:if r!=4{goto b
}
ab= *_f64(a,uint32(c))
Z= *_i64(a,uint32(b))
n=ab
o=base.F64_convert_i64_s(Z)
goto e
u:I=Fn13716(m,d,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=I
goto d
o:G=int32(*_i8(a,uint32(e)+20))
if G<58{goto u
}
goto p
r:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto q
}
l=h
goto h
a:return 0
l: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn12237(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,b,D,c,p,q,r,E,d,e,F,G,g,H,s,h int32
var i,j,t,u,v,k,w,l,I,J,f,K,x,L,y,N int32
var O,P,Q,R,S,z,A,T,U,V,B int32
var W,X,Y,Z int64
var aa,ab,ac,ad,n,o float64
_=R
C= *_i32(a,uint32(l1)+8)
b=l0+C
D= *_i32(a,uint32(l1)+4)
c=l0+D
p=int32(*_u8(a,uint32(c)+8))
if p!=4{goto j
}
q=int32(*_u8(a,uint32(b)+8))
if q!=4{goto k
}
X= *_i64(a,uint32(c))
Y= *_i64(a,uint32(b))
if X==Y{goto c
}
f:return l1+56
g:return B
c:R=27830836
S= *(*int32)(unsafe.Add(a,_consts[96]))
z=S-1
*(*int32)(unsafe.Add(a,_consts[96]))=z
A= *_i32(a,uint32(l1)+36)
if z==0{goto l
}
m:T=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if T!=1{B=A
goto g
}
U=Fn12112(m,l0,A)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return U
b:P=Fn12226(m,l0,l1,c,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
B=P
goto g
n:E=int32(*_u8(a,uint32(b)+8))
if E!=6{goto b
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{f=1
goto d
}
F=int32(*_i8(a,uint32(d)+20))
if F<=57{goto o
}
p:g= *_i32(a,uint32(d)+16)
H= *_i32(a,uint32(e)+16)
if g!=H{f=0
goto d
}
s=20
h=0
if g==h{l=h
goto h
}
i=d+s
j=e+s
t=g
q:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto r
}
l=u-v
h:f=base.B2i32(l==0)
d:K=int32(*_u8(a,uint32(b)+9))
if K==0{goto i
}
x= *_i32(a,uint32(b))
L= *_i32(a,uint32(x))
y=L-1
*_i32(a,uint32(x))=y
if y!=0{goto i
}
N= *_i32(a,uint32(b))
Fn11415(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i:if f==0{goto f
}
goto c
e:if base.F64_ne(o,n)!=0{goto f
}
goto c
s:r=int32(*_u8(a,uint32(b)+8))
if r!=5{goto t
}
ac= *_f64(a,uint32(c))
ad= *_f64(a,uint32(b))
n=ac
o=ad
goto e
j:switch p-5{case 0:goto s
case 1:goto n
default:goto b
}
k:if q!=5{goto b
}
W= *_i64(a,uint32(c))
aa= *_f64(a,uint32(b))
n=base.F64_convert_i64_s(W)
o=aa
goto e
t:if r!=4{goto b
}
ab= *_f64(a,uint32(c))
Z= *_i64(a,uint32(b))
n=ab
o=base.F64_convert_i64_s(Z)
goto e
u:I=Fn13716(m,d,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=I
goto d
o:G=int32(*_i8(a,uint32(e)+20))
if G<58{goto u
}
goto p
r:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto q
}
l=h
goto h
a:return 0
l: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
}
func Fn12322(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,B,j,k,C,D,d,l,E,f,F,G,g,H,I int32
var J,b,n,K,L,o,N,O,c,P,Q,R,p,S,T,q int32
var r,s,U,h,t,V,e,W,u,v,w,X,i,Y,x,Z int32
var y,aa,ab,ac,ad int32
var ae int64
z=m.G0
A=m.G4
if z-A<65536{goto g
}
B=m.G0
m.G0=B-32
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+32)
k=l0+j
C=int32(*_u8(a,uint32(k)+8))
if C==0{goto h
}
d=k
i:l= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(l1)+8)
f=l0+E
F=int32(*_u8(a,uint32(f)+8))
if F==6{goto j
}
g=Fn13649(m,f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if g!=0{b=g
n=g
goto d
}
I=int32(*_u8(a,uint32(l1)+27))
if I&6==0{goto b
}
J= *_i32(a,uint32(l1)+12)
v=0
w=J
k: *_i32(a,uint32(l0+w)+8)=v
b:X= *_i32(a,uint32(l1)+8)
i=l0+X
Y=int32(*_u8(a,uint32(i)+9))
if Y==0{goto e
}
x= *_i32(a,uint32(i))
Z= *_i32(a,uint32(x))
y=Z-1
*_i32(a,uint32(x))=y
if y!=0{goto e
}
aa= *_i32(a,uint32(i))
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
e:ac= *_i32(a,uint32(l0))
ad=m.G0
m.G0=ad+32
return ac+56
g:base.Wasm_trap_unreachable()
for{}
h:Fn12090(m,j,l0)
a=m.M
D=m.ExcPending
if D==0{d=28089048
goto i
}
a:return 0
d:K=int32(*_u8(a,uint32(d)+8))
if K==10{goto l
}
o=d
m:N= *_i32(a,uint32(l)+20)
O= *_i32(a,uint32(N)+24)
c=m.T0[O].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,n,o,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if b==0{goto c
}
Q=int32(*_u8(a,uint32(b)+4))
if Q&64!=0{goto c
}
R= *_i32(a,uint32(b))
p=R-1
*_i32(a,uint32(b))=p
if p!=0{goto c
}
Fn11415(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c:T=int32(*_u8(a,uint32(l1)+27))
if T==0{goto b
}
if c==0{goto b
}
q= *_i32(a,uint32(c)+8)
if q&65280==0{e=c
goto f
}
if q&255==10{goto n
}
h=c
o:t= *_i32(a,uint32(h))
V= *_i32(a,uint32(t))
*_i32(a,uint32(t))=V+1
e=h
f:W= *_i32(a,uint32(e)+8)
u= *_i32(a,uint32(l1)+12)
ae= *_i64(a,uint32(e))
*_i64(a,uint32(l0+u))=ae
v=W
w=u
goto k
j:G= *_i32(a,uint32(f))
b=0
n=G
goto d
l:L= *_i32(a,uint32(d))
o=L+8
goto m
n:r= *_i32(a,uint32(c))
s=r+8
U=int32(*_u8(a,uint32(r)+17))
if U==0{e=s
goto f
}
h=s
goto o
}
func Fn12441(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,t,b,u,f,g,l,v,n,w,x,y,h,z,A,B int32
var i,o,C,p,D,E,e,F,G,q,H,I,J,j,d,K int32
var L,N,r,O,P,s,Q,c int32
var R,S,T,U int64
k= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l1)+12)
b=k+t
u= *_i32(a,uint32(l1)+8)
f=u-1
g= *_i32(a,uint32(k)+12)
l= *_i32(a,uint32(g)+20)
if uint32(l)<=uint32(f){goto d
}
n=f
e:w= *_i32(a,uint32(g)+28)
x=int32(*_u8(a,uint32(w+n*20)+11))
if x&6==0{goto c
}
y= *_i32(a,uint32(l1)+4)
h=l0+y
R= *_i64(a,uint32(h))
z= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b)+8)=z
*_i64(a,uint32(b))=R
A=int32(*_u8(a,uint32(h)+8))
if A==10{c=l1
goto a
}
B= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(B)+12)
o= *_i32(a,uint32(i)+20)
if uint32(o)<=uint32(f){goto f
}
p=f
g:D= *_i32(a,uint32(i)+28)
E=int32(*_u8(a,uint32(D+p*20)+11))
if E&4!=0{c=l1
goto a
}
h: *_i32(a,uint32(l0))=l1
e=Fn11437(m)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i64(a,uint32(e))=111669149697
S= *_i64(a,uint32(b))
G= *_i32(a,uint32(b)+8)
q=0
*_i32(a,uint32(e)+24)=q
*_i32(a,uint32(e)+16)=G
*_i64(a,uint32(e)+8)=S
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=e
Fn13870(m,8,8990083,q)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(l0))
c=I
a:return c+28
c:J= *_i32(a,uint32(l1)+4)
j=l0+J
d= *_i32(a,uint32(j))
K=int32(*_u8(a,uint32(j)+8))
if K==10{goto i
}
U= *_i64(a,uint32(j)+4)
*_i64(a,uint32(b)+4)=U
*_i32(a,uint32(b))=d
c=l1
goto a
d:v=int32(*_u8(a,uint32(g)+5))
if v&64==0{goto c
}
n=l
goto e
f:C=int32(*_u8(a,uint32(i)+5))
if C&64==0{goto h
}
p=o
goto g
b:return 0
i:T= *_i64(a,uint32(d)+8)
L= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=L
*_i64(a,uint32(b))=T
N= *_i32(a,uint32(d))
r=N-1
*_i32(a,uint32(d))=r
if r==0{goto j
}
P=int32(*_u8(a,uint32(b)+9))
if P==0{c=l1
goto a
}
s= *_i32(a,uint32(b))
Q= *_i32(a,uint32(s))
*_i32(a,uint32(s))=Q+1
c=l1
goto a
j:Fn11458(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
c=l1
goto a
}
func Fn12488(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,x,b,y,k,f,l,z,n,A,B,C,g,o,p,D int32
var c,q,r,E,F,d,G,H,s,I,h,J,t,K,u,L int32
var N,O,i,e,P,Q,R,v,S,T,w,U int32
var V,W,X int64
j= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(l1)+12)
b=j+x
y= *_i32(a,uint32(l1)+8)
k=y-1
f= *_i32(a,uint32(j)+12)
l= *_i32(a,uint32(f)+20)
if uint32(l)<=uint32(k){goto d
}
n=k
e:A= *_i32(a,uint32(f)+28)
B=int32(*_u8(a,uint32(A+n*20)+11))
if B&6==0{goto c
}
C= *_i32(a,uint32(l1)+4)
g=l0+C
o=int32(*_u8(a,uint32(g)+8))
if o==12{goto f
}
c=g
q=o
g:if q&255==10{goto h
}
d=Fn11437(m)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*_i64(a,uint32(d))=111669149698
V= *_i64(a,uint32(c))
H= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=H
*_i64(a,uint32(d)+8)=V
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
s=d
i: *_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=s
I= *_i32(a,uint32(l1)+4)
h=l0+I
J=int32(*_u8(a,uint32(h)+9))
if J==0{goto a
}
t= *_i32(a,uint32(h))
K= *_i32(a,uint32(t))
u=K-1
*_i32(a,uint32(t))=u
if u!=0{goto a
}
L= *_i32(a,uint32(h))
Fn13802(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
a:return l1+28
c:O= *_i32(a,uint32(l1)+4)
i=l0+O
e= *_i32(a,uint32(i))
P=int32(*_u8(a,uint32(i)+8))
if P==10{goto j
}
X= *_i64(a,uint32(i)+4)
*_i64(a,uint32(b)+4)=X
*_i32(a,uint32(b))=e
goto a
d:z=int32(*_u8(a,uint32(f)+5))
if z&64==0{goto c
}
n=l
goto e
f:p= *_i32(a,uint32(g))
D=int32(*_u8(a,uint32(p)+8))
c=p
q=D
goto g
h:r= *_i32(a,uint32(c))
E= *_i32(a,uint32(r))
*_i32(a,uint32(r))=E+1
F= *_i32(a,uint32(c))
s=F
goto i
b:return 0
j:W= *_i64(a,uint32(e)+8)
Q= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+8)=Q
*_i64(a,uint32(b))=W
R= *_i32(a,uint32(e))
v=R-1
*_i32(a,uint32(e))=v
if v==0{goto k
}
T=int32(*_u8(a,uint32(b)+9))
if T==0{goto a
}
w= *_i32(a,uint32(b))
U= *_i32(a,uint32(w))
*_i32(a,uint32(w))=U+1
goto a
k:Fn11458(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto a
goto a
}
func Fn12886(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,f,g,y,z,h,A,B,i,j,C,D,E,F int32
var G,H,k,c,d,I,l,J,n,K,L,N,O,o,P,p int32
var Q,R,q,r,S,T,U,s,t,V,u,W,X,e,b,Y int32
_,_=Q,T
v=m.G0
w=m.G4
if v-w<65536{goto f
}
x=m.G0
m.G0=x-32
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+4)
g=l0+f
y=int32(*_u8(a,uint32(g)+8))
if y!=8{goto g
}
h= *_i32(a,uint32(g))
A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(A))
i= *_i32(a,uint32(l1)+16)
j=i&1
C= *_i32(a,uint32(l0)+40)
D= *_i32(a,uint32(h)+20)
E= *_i32(a,uint32(D)+40)
F=m.T0[E].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,B,j,C+i&-2)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H= *_i32(a,uint32(l1)+4)
k=H
c=F^j
h:d=l0+k
I=int32(*_u8(a,uint32(d)+9))
if I==0{goto c
}
l= *_i32(a,uint32(d))
J= *_i32(a,uint32(l))
n=J-1
*_i32(a,uint32(l))=n
if n!=0{goto c
}
K= *_i32(a,uint32(d))
Fn13802(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
c:N= *(*int32)(unsafe.Add(a,_consts[33]))
if N!=0{goto i
}
o=int32(*_u8(a,uint32(l1)+27))
if o!=18{goto j
}
if c!=0{goto k
}
Q=27830836
R= *(*int32)(unsafe.Add(a,_consts[96]))
q=R-1
*(*int32)(unsafe.Add(a,_consts[96]))=q
r= *_i32(a,uint32(l1)+36)
if q==0{goto l
}
m:S=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if S==1{u=r
goto d
}
e=r
e:b=e
a:Y=m.G0
m.G0=Y+32
return b
f:base.Wasm_trap_unreachable()
for{}
g:z= *_i32(a,uint32(l1)+16)
k=f
c=z&1
goto h
b:return 0
i:O= *_i32(a,uint32(l0))
b=O
goto a
d:W=Fn12112(m,l0,u)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
e=W
goto e
n:if c==0{goto o
}
T=27830836
U= *(*int32)(unsafe.Add(a,_consts[96]))
s=U-1
*(*int32)(unsafe.Add(a,_consts[96]))=s
t= *_i32(a,uint32(l1)+36)
if s==0{goto p
}
q:V=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if V!=1{e=t
goto e
}
u=t
goto d
j:if o==34{goto n
}
P= *_i32(a,uint32(l1)+12)
if c!=0{goto r
}
p=2
s: *_i32(a,uint32(l0+P)+8)=p
b=l1+28
goto a
r:p=3
goto s
k:b=l1+56
goto a
l: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
o:b=l1+56
goto a
p: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto q
}
func Fn12918(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,s,t,u,v,w,x,y,z,c,i,A,j,d,k,B int32
var l,e,C,D,f,g,E,n,F,G,h,H,o,I,p,J int32
var K,L,N,O,q int32
var r,P int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
s=int32(*_u8(a,uint32(b)+204))
if s&2!=0{goto e
}
Fn13803(m,b+56)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn13803(m,b+72)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+12)
y=int32(*_u8(a,uint32(x)+5))
if y&16!=0{goto f
}
d= *_i32(a,uint32(l1)+4)
k= *_i32(a,uint32(d))
B= *_i32(a,uint32(d)+4)
l= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+64)=l
*_i32(a,uint32(b)+60)=B
*_i32(a,uint32(b)+56)=k
if l&65280==0{goto b
}
e=k
g:C= *_i32(a,uint32(e))
*_i32(a,uint32(e))=C+1
b:D= *_i32(a,uint32(l1)+8)
f=l0+D
g= *_i32(a,uint32(f))
E= *_i32(a,uint32(f)+4)
n= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+80)=n
*_i32(a,uint32(b)+76)=E
*_i32(a,uint32(b)+72)=g
if n&65280!=0{goto h
}
i:G= *_i32(a,uint32(l1)+8)
h=l0+G
H=int32(*_u8(a,uint32(h)+9))
if H==0{goto c
}
o= *_i32(a,uint32(h))
I= *_i32(a,uint32(o))
p=I-1
*_i32(a,uint32(o))=p
if p!=0{goto c
}
J= *_i32(a,uint32(h))
Fn13802(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c:L=int32(*_u8(a,uint32(b)+80))
if L!=4{goto d
}
r= *_i64(a,uint32(b)+72)
P= *_i64(a,uint32(b)+112)
if r<=P{goto d
}
*_i64(a,uint32(b)+112)=r
d:N=int32(*_u8(a,uint32(l1)+27))
if N!=0{goto j
}
*_i32(a,uint32(b)+104)=0
k: *_i32(a,uint32(l0))=l1
return 1
e:t=Fn12917(m,l0,l1)
a=m.M
u=m.ExcPending
if u==0{return t
}
a:return 0
f:Fn13870(m,8,8990232,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c= *_i32(a,uint32(l1)+4)
i= *_i32(a,uint32(c))
A= *_i32(a,uint32(c)+4)
j= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+64)=j
*_i32(a,uint32(b)+60)=A
*_i32(a,uint32(b)+56)=i
if j&65280!=0{e=i
goto g
}
goto b
h:F= *_i32(a,uint32(g))
*_i32(a,uint32(g))=F+1
goto i
j:O= *_i32(a,uint32(l1)+12)
q=l0+O
*_i32(a,uint32(b)+104)=q
*_i32(a,uint32(q)+8)=1
goto k
}
func Fn12993(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,S,T,b,f,U,V,d,W,s,X,Y,Z,t,u,v int32
var w,aa,k,l,x,ab,y,ac,z,ad,e,n,ae,A,o,B int32
var g,h,C,af,ag,D,p,E,q,i,ah,F,ai,aj,j,ak int32
var al,G,am,an,ao,ap,aq,ar,as,H,I,at,J,K,au,av int32
var aw,L,c,N,ax,ay,O,az int32
var aA,P,aB,aC,r,aD,aE,aF,Q,aG int64
_=aB
R=m.G0
S=m.G4
if R-S<65536{goto i
}
T=m.G0
b=T-32
m.G0=b
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+4)
U=int32(*_u8(a,uint32(f)+8))
switch U-7{case 0:goto j
case 1:goto k
default:}
l: *_i64(a,uint32(b)+24)=0
as= *_i32(a,uint32(l1)+16)
H=int32(*_u8(a,uint32(f)+8))
if H==10{goto m
}
J=f
K=H
n:switch K&255-2{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
case 8,9,13,15:goto w
case 10:goto x
case 11:goto y
case 12:goto z
case 14:goto A
case 16:goto B
case 17:goto C
default:L=8793884
}
D:c=L
a: *_i32(a,uint32(b)+4)=c
if as!=0{goto E
}
N=8478461
F: *_i32(a,uint32(b))=N
Fn13878(m,8751468,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
c:ay= *_i32(a,uint32(l1)+12)
O=l0+ay
*_i32(a,uint32(O)+8)=4
aG= *_i64(a,uint32(b)+24)
*_i64(a,uint32(O))=aG
az= *_i32(a,uint32(l0))
m.G0=b+32
return az+28
i:base.Wasm_trap_unreachable()
for{}
k:d= *_i32(a,uint32(f))
W= *_i32(a,uint32(d)+20)
s= *_i32(a,uint32(W)+76)
if s==0{goto e
}
X=m.T0[s].(func(*base.Module,int32,int32)int32)(m,d,b+24)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X==0{goto c
}
Z= *(*int32)(unsafe.Add(a,_consts[33]))
if Z==0{goto e
}
*_i64(a,uint32(b)+24)=0
goto c
j:V= *_i32(a,uint32(f))
aA=int64(*_u32(a,uint32(V)+24))
*_i64(a,uint32(b)+24)=aA
goto c
e:t=0
u= *_i32(a,uint32(d)+16)
v= *(*int32)(unsafe.Add(a,_consts[98]))
w= *_i32(a,uint32(u)+312)
if w==t{goto G
}
aa= *_i32(a,uint32(u)+328)
k=aa
l=w-1
H:x= *_i32(a,uint32(k))
ab=base.B2i32(x==v)
if x==v{goto I
}
if l!=0{k=k+4
l=l-1
goto H
}
I:y=ab
J:if y==0{goto l
}
ac= *_i32(a,uint32(d)+16)
z=ac+48
ad= *(*int32)(unsafe.Add(a,_consts[55]))
e= *_i32(a,uint32(ad)+304)
P= *_i64(a,uint32(e)+8)
if P==0{goto K
}
r=P
L:n= *_i32(a,uint32(z)+16)
ae= *_i32(a,uint32(z)+12)
A= *_i32(a,uint32(n+(ae|base.I32_wrap_i64(r))<<2))
if A== -1{goto M
}
o=A+n
B= *_i32(a,uint32(o)+24)
if B==e{q=o
goto f
}
g=o
h=B
N:aD= *_i64(a,uint32(g)+16)
if aD!=r{goto d
}
if h==0{goto d
}
C= *_i32(a,uint32(h)+16)
af= *_i32(a,uint32(e)+16)
if C!=af{goto d
}
ag=Fn37983(m,h+20,e+20,C)
a=m.M
if ag==0{q=g
goto f
}
d:D= *_i32(a,uint32(g)+12)
if D== -1{goto O
}
p=D+n
E= *_i32(a,uint32(p)+24)
if E!=e{g=p
h=E
goto N
}
q=p
f:i=q
g:if i!=0{goto P
}
F=t
Q:ai= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ai+1
aj= *_i32(a,uint32(d)+16)
j=0
Fn12023(m,F,d,aj,b+8,j,j,j,j)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
al= *_i32(a,uint32(d))
G=al-1
*_i32(a,uint32(d))=G
if G==0{goto R
}
an= *_i32(a,uint32(d)+4)
if an&-1008!=0{goto h
}
Fn13207(m,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
h:ap=int32(*_u8(a,uint32(b)+16))
if ap==4{goto S
}
aF=Fn13641(m,b+8,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
Q=aF
T: *_i64(a,uint32(b)+24)=Q
Fn13803(m,b+8)
a=m.M
ar=m.ExcPending
if ar==0{goto c
}
b:return 0
G:y=0
goto J
K:aB=Fn13772(m,e)
a=m.M
aC= *_i64(a,uint32(e)+8)
r=aC
goto L
M:i=0
goto g
O:i=0
goto g
P:ah= *_i32(a,uint32(i))
F=ah
goto Q
R:Fn13596(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
goto h
S:aE= *_i64(a,uint32(b)+8)
Q=aE
goto T
B:L=8787396
goto D
p:c=8879606
goto a
o:c=8905609
goto a
w:base.Wasm_trap_unreachable()
for{}
C:c=8524527
goto a
A:c=9023364
goto a
z:c=9017202
goto a
t:c=8423666
goto a
y:c=8952703
goto a
x:c=8952984
goto a
v:c=8987399
goto a
s:c=8850815
goto a
r:c=8524692
goto a
q:c=8482294
goto a
u:au= *_i32(a,uint32(J))
av= *_i32(a,uint32(au)+16)
aw= *_i32(a,uint32(av)+4)
c=aw+20
goto a
m:I= *_i32(a,uint32(f))
at=int32(*_u8(a,uint32(I)+16))
J=I+8
K=at
goto n
E:N=8864736
goto F
}
func Fn13269(m*base.Module,l0 int32){a:=m.M
var A,j,B,g,C,D,E,F,G,h,i,H,d,k,b,c int32
var l,n,I,o,p,J,q,K,L,r,s,t,u,v,e,f int32
var w,x,N,y,z,O,P int32
var Q,R,S,T,U int64
A= *_i32(a,uint32(l0)+28)
j=A<<4|8
B= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l0)+16)
C=int32(*_u8(a,uint32(l0)+4))
if C&128!=0{goto c
}
F=Fn11462(m,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=F
d: *_i32(a,uint32(l0)+12)= -2
*_i64(a,uint32(h))= -1
i=h+8
*_i32(a,uint32(l0)+16)=i
H= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=H|20
d= *_i32(a,uint32(l0)+20)
if d==0{goto b
}
k=d&3
if uint32(d)<4{goto e
}
b=i
c=g
l=d& -4
f:Q= *_i64(a,uint32(c))
n=8
I= *_i32(a,uint32(c+n))
*_i32(a,uint32(b+n))=I
*_i64(a,uint32(b))=Q
o=32
R= *_i64(a,uint32(c+o))
p=40
J= *_i32(a,uint32(c+p))
*_i32(a,uint32(b+24))=J
*_i64(a,uint32(b+16))=R
q= -64
S= *_i64(a,uint32(c-q))
K= *_i32(a,uint32(c+72))
*_i32(a,uint32(b+p))=K
*_i64(a,uint32(b+o))=S
T= *_i64(a,uint32(c+96))
L= *_i32(a,uint32(c+104))
*_i32(a,uint32(b+56))=L
*_i64(a,uint32(b+48))=T
r=c+128
s=b-q
t=l-4
if t!=0{b=s
c=r
l=t
goto f
}
if k==0{goto b
}
u=s
v=r
g:e=u
f=v
w=k
h:U= *_i64(a,uint32(f))
x=8
N= *_i32(a,uint32(f+x))
*_i32(a,uint32(e+x))=N
*_i64(a,uint32(e))=U
y=w-1
if y!=0{e=e+16
f=f+32
w=y
goto h
}
b:z=g+B<<2
O=int32(*_u8(a,uint32(l0)+4))
if O&128!=0{goto i
}
Fn11415(m,z)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return
c:D=Fn11413(m,j)
a=m.M
E=m.ExcPending
if E==0{h=D
goto d
}
a:return
e:u=i
v=g
goto g
i:Fn38023(m,z)
a=m.M
return
}
func Fn13295(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,y,ad,ae,af,ag,ah,ai,aj,ak,e,z,c,al,A,am int64
var B,an,C,ao,D,ap,E,aq,F,ar,G,g,as int64
var b,H,I,J,K,j,d,L,k,l,n,o,p,N,O,at int32
var au,av,P,aw,Q,R,i,q,ax,r,s,t,S,T,U,u int32
var V,v,W,ay,az,aA,aB,w,X,aC,Y,aD,aE,Z,aF,aG int32
var aH,aI,f,h,aa,aJ,aK,aL,ab,aM,aN,aO,ac int32
_,_=au,aA
x=5381
if 8<=uint32(l2){goto l
}
d=l1
L=l2
c=x
m:switch L-1{case 0:N=d
F=c
goto c
case 1:p=d
E=c
goto d
case 2:o=d
D=c
goto e
case 3:n=d
C=c
goto f
case 4:l=d
B=c
goto g
case 5:k=d
A=c
goto h
case 6:goto n
default:G=c
}
o:g=G|int64(-9223372036854775807-1)
O= *_i32(a,uint32(l0)+8)
if O&12!=0{goto p
}
P= *_i32(a,uint32(l0)+16)
aw= *_i32(a,uint32(l0)+12)
Q= *_i32(a,uint32(P+(aw|base.I32_wrap_i64(g))<<2))
if Q== -1{goto i
}
R=Q
q:i=R+P
as= *_i64(a,uint32(i)+16)
if as!=g{goto b
}
q= *_i32(a,uint32(i)+24)
if q==0{goto b
}
ax= *_i32(a,uint32(q)+16)
if ax!=l2{goto b
}
r=0
if l2==r{v=r
goto j
}
s=q+20
t=l1
S=l2
r:T=int32(*_u8(a,uint32(s)))
U=int32(*_u8(a,uint32(t)))
if T==U{goto s
}
v=T-U
j:if v==0{ac=i
goto t
}
b:W= *_i32(a,uint32(i)+12)
if W!= -1{R=W
goto q
}
i:ay= *_i32(a,uint32(l0)+20)
az= *_i32(a,uint32(l0)+28)
if uint32(ay)<uint32(az){goto k
}
aA=Fn13288(m,l0,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
k:w= *_i32(a,uint32(l0)+20)
X=1
*_i32(a,uint32(l0)+20)=w+X
aC= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aC+X
Y=(l2+28)& -8
aD= *_i32(a,uint32(l0)+16)
aE= *_i32(a,uint32(l0)+4)
Z=aE&128
if Z!=0{goto u
}
aH=Fn11462(m,Y)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
f=aH
v:h=w<<5+aD
*_i32(a,uint32(f)+16)=l2
*_i32(a,uint32(f))=1
*_i32(a,uint32(f)+4)=Z|22
aa=f+20
if l2!=0{goto w
}
x:aJ=0
*_u8(a,uint32(l2+aa))=uint8(aJ)
*_i32(a,uint32(h)+24)=f
*_i64(a,uint32(h)+16)=g
*_i64(a,uint32(f)+8)=g
aK= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aK& -17
*_i32(a,uint32(h)+8)=1
aL= *_i32(a,uint32(l0)+12)
ab=(aL|base.I32_wrap_i64(g))<<2
aM= *_i32(a,uint32(l0)+16)
aN= *_i32(a,uint32(ab+aM))
*_i32(a,uint32(h)+12)=aN
aO= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aO+ab))=w<<5
ac=h
t:return ac
l:b=l1
H=l2
y=x
y:I=7
ad=int64(*_i8(a,uint32(b+I)))
ae=int64(*_i8(a,uint32(b+6)))
af=int64(*_i8(a,uint32(b+5)))
ag=int64(*_i8(a,uint32(b+4)))
ah=int64(*_i8(a,uint32(b+3)))
ai=int64(*_i8(a,uint32(b+2)))
aj=int64(*_i8(a,uint32(b+1)))
ak=int64(*_i8(a,uint32(b)))
e=33
z=ad+(ae+(af+(ag+(ah+(ai+(aj+(ak+y*e)*e)*e)*e)*e)*e)*e)*e
J=8
K=b+J
j=H-J
if uint32(I)<uint32(j){b=K
H=j
y=z
goto y
}
d=K
L=j
c=z
goto m
c:ar=int64(*_i8(a,uint32(N)))
G=ar+F*33
goto o
d:aq=int64(*_i8(a,uint32(p)))
N=p+1
F=aq+E*33
goto c
e:ap=int64(*_i8(a,uint32(o)))
p=o+1
E=ap+D*33
goto d
f:ao=int64(*_i8(a,uint32(n)))
o=n+1
D=ao+C*33
goto e
g:an=int64(*_i8(a,uint32(l)))
n=l+1
C=an+B*33
goto f
h:am=int64(*_i8(a,uint32(k)))
l=k+1
B=am+A*33
goto g
n:al=int64(*_i8(a,uint32(d)))
k=d+1
A=al+c*33
goto h
p:if O&8!=0{goto z
}
au=Fn13267(m,l0,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto i
z:Fn13265(m,l0)
a=m.M
at=m.ExcPending
if at==0{goto k
}
a:return 0
s:u=1
V=S-u
if V!=0{s=s+u
t=t+u
S=V
goto r
}
v=r
goto j
u:aF=Fn11413(m,Y)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
f=aF
goto v
w:base.MemoryCopy(m,aa,l1,l2)
goto x
}
func Fn13713(m*base.Module,l0 int32)int32{a:=m.M
var c,g,j,b,k,l,o,z,d,A,p,n,q,h,B,C int32
var i,r,s,e,f,D,E,t,F,G,u,H,I,v,J,K int32
var w,x,L,y,N,O int32
c= *_i32(a,uint32(l0)+16)
if c!=0{goto b
}
c:N=int32(*_u8(a,uint32(l0)+4))
if N&64==0{goto d
}
e:return l0
b:g=l0+20
j=g+c
b=0
k=c
f:l=g+b
o=int32(*_u8(a,uint32(l)))
z=int32(*_u8(a,uint32(o)+uint32(_consts[99])))
if o!=z{goto g
}
y=b+1
if uint32(g+y)<uint32(j){b=y
k=k+3
goto f
}
goto c
g:d=Fn11462(m,(c+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto h
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d)+4)=22
*_i32(a,uint32(d))=1
p=d+20
if b!=0{goto i
}
j:if uint32(j)<=uint32(l){goto a
}
n=d+b
if(c-b)&3!=0{goto k
}
r=l
s=n+20
l:if 4294967292<uint32(b-c){goto a
}
e=s
f=r
m:D=int32(*_u8(a,uint32(f)))
E=int32(*_u8(a,uint32(D)+uint32(_consts[99])))
*_u8(a,uint32(e))=uint8(E)
t=1
F=int32(*_u8(a,uint32(f+t)))
G=int32(*_u8(a,uint32(F)+uint32(_consts[99])))
*_u8(a,uint32(e+t))=uint8(G)
u=2
H=int32(*_u8(a,uint32(f+u)))
I=int32(*_u8(a,uint32(H)+uint32(_consts[99])))
*_u8(a,uint32(e+u))=uint8(I)
v=3
J=int32(*_u8(a,uint32(f+v)))
K=int32(*_u8(a,uint32(J)+uint32(_consts[99])))
*_u8(a,uint32(e+v))=uint8(K)
w=4
x=f+w
if x!=j{e=e+w
f=x
goto m
}
a:L=0
*_u8(a,uint32(c+p))=uint8(L)
return d
h:return 0
i:base.MemoryCopy(m,p,g,b)
goto j
k:q=g+b
h=0
n:B=int32(*_u8(a,uint32(h+q)))
C=int32(*_u8(a,uint32(B)+uint32(_consts[99])))
*_u8(a,uint32(h+n+20))=uint8(C)
i=h+1
if k&3!=i{h=i
goto n
}
r=i+q
s=i+n+20
goto l
d:O= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=O+1
goto e
}
func Fn13792(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,g,K,d,s,t,u,v,w,x,c,y,h,L,e,b int32
var z,i,j,k,N,A,l,n,o,O,B,C,D,f,p,P int32
var E,F,Q,q,G,H,I,J,R,S int32
r= *_i32(a,uint32(l0)+4)
g=l1>>5
K= *_i32(a,uint32(l0)+16)
d=g+K
s= *_i32(a,uint32(l0)+8)
if s<=d{goto b
}
c=r
c:if 7<c{goto a
}
y=c<<2
h= *_i32(a,uint32(y)+uint32(_consts[100]))
if h==0{goto a
}
L= *_i32(a,uint32(h))
*_i32(a,uint32(y)+uint32(_consts[100]))=L
b=h
d: *_i64(a,uint32(b)+12)=0
z=b+20
if 0<g{goto e
}
j=z
f:k=l0+20
N= *_i32(a,uint32(l0)+16)
A=k+N<<2
l=l1&31
if l==0{goto g
}
D=0
f=k
p=j
h:P= *_i32(a,uint32(f))
*_i32(a,uint32(p))=int32(int64(P<<(uint(l)%32))|int64(D))
E=4
F=p+E
Q= *_i32(a,uint32(f))
q=int32(uint32(Q)>>(uint(32-l)%32))
G=f+E
if uint32(G)<uint32(A){D=q
f=G
p=F
goto h
}
*_i32(a,uint32(F))=q
H=d+base.B2i32(q!=0)
i: *_i32(a,uint32(b)+16)=H
I= *_i32(a,uint32(l0)+4)
if 8<=I{goto j
}
J=I<<2
R= *_i32(a,uint32(J)+uint32(_consts[100]))
*_i32(a,uint32(l0))=R
*_i32(a,uint32(J)+uint32(_consts[100]))=l0
return b
b:t=r
u=s
k:v=1
w=t+v
x=u<<(uint(v)%32)
if x<=d{t=w
u=x
goto k
}
c=w
goto c
l:Fn13872(m,1,8402509,0)
a=m.M
S=m.ExcPending
if S!=0{goto m
}
base.Wasm_trap_unreachable()
for{}
a:e=Fn38022(m,int32(int64(int32(4)<<(uint(c)%32))+int64(int32(20))))
a=m.M
if e==0{goto l
}
*_i32(a,uint32(e)+4)=c
*_i32(a,uint32(e)+8)=int32(1)<<(uint(c)%32)
b=e
goto d
e:i=g<<2
if i!=0{goto n
}
o:j=i+b+20
goto f
n:base.MemoryFill(m,z,int32(0),i)
goto o
g:n=k
o=j
p:O= *_i32(a,uint32(n))
*_i32(a,uint32(o))=O
B=4
C=n+B
if uint32(C)<uint32(A){n=C
o=o+B
goto p
}
H=d
goto i
j:Fn38023(m,l0)
a=m.M
return b
m:return 0
}
func Fn13954(m*base.Module)int32{a:=m.M
var l,b,n,o,c,p,q,d,r,s,t,u,v,w,g,x int32
var f,y,z,A,h,e,i,B,C,D,E,F,j,G,k int32
var H,I int64
_,_,_,_,_=t,B,C,D,F
l=m.G0
b=l-400
m.G0=b
n=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if n==0{goto c
}
G=int32(*(*uint8)(unsafe.Add(a,_consts[102])))
k=G
d:m.G0=b+400
return k
c: *_i32(a,uint32(b)+12)=112
Fn13253(m,28117168,8,10053,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=Fn11413(m,40)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=15
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=644245094401
q=0
*_u8(a,uint32(c)+35)=uint8(q)
H= *(*int64)(unsafe.Add(a,_consts[103]))
*_i64(a,uint32(c)+20)=H
I= *(*int64)(unsafe.Add(a,_consts[104]))
*_i64(a,uint32(c)+27)=I
d=Fn11413(m,24)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=48
*_u16(a,uint32(d)+20)=uint16(s)
*_i32(a,uint32(d)+16)=1
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=644245094401
*_i32(a,uint32(b)+272)=262
*_i32(a,uint32(b)+264)=d
t=Fn13284(m,28117168,c,b+264)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=int32(*_u8(a,uint32(c)+4))
if v&64!=0{goto b
}
w= *_i32(a,uint32(c))
g=w-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
Fn38023(m,c)
a=m.M
b:x=1
*(*uint8)(unsafe.Add(a,_consts[101]))=uint8(x)
f=0
*(*int32)(unsafe.Add(a,_consts[16]))=f
y=Fn14028(m,f,b+16,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[16]))
h=base.B2i32(y!=0)&base.B2i32(A==53)
if h!=0{goto e
}
j=f
f: *(*uint8)(unsafe.Add(a,_consts[102]))=uint8(h)
k=j
goto d
a:return 0
e:base.MemoryFill(m,b+268,int32(0),int32(128))
*_i32(a,uint32(b)+264)=10054
e=0
*_i32(a,uint32(b)+396)=e
i=b+264
B=Fn14121(m,10,i,e)
a=m.M
C=Fn14121(m,15,i,e)
a=m.M
D=Fn14121(m,13,e,b+128)
a=m.M
E= *_i32(a,uint32(b)+128)
if E==e{goto g
}
h:j=1
goto f
g:F=Fn14121(m,13,b+264,0)
a=m.M
goto h
}
func Fn14098(m*base.Module,l0 int32)int32{a:=m.M
var h,F,f,G,H,I,b,c,i,j,q,r,J,K,k,s int32
var t,L,N,u,O,v,P,l,n,g,Q,R,w,x,y,S int32
var z,T,A,B,o,C,D,d,U,E,V,W,X,Y,Z,aa int32
var ab,e,p int32
_,_,_=V,X,Y
h=0
F=m.G0
f=F-4096
m.G0=f
G=int32(*_u8(a,uint32(l0)))
if G==h{goto d
}
H=Fn37794(m,l0,f)
a=m.M
if H==0{p= -1
goto b
}
I=m.G0
b=I-160
m.G0=b
c= -1
i=Fn14097(m,f,b+156,28254672,28254676,1)
a=m.M
if i==c{e=c
goto a
}
j= *(*int32)(unsafe.Add(a,_consts[42]))
q=b+8
r=0
if i!= -2{goto e
}
f:K=m.G0
k=K-16
m.G0=k
s=Fn14097(m,j,k+12,28254700,28254704,1)
a=m.M
t= -1
if s==t{goto g
}
L= *(*int32)(unsafe.Add(a,_consts[105]))
N=Fn37758(m,s,L,q,r)
a=m.M
u=N
h:m.G0=k+16
v=u
i:if v== -1{e=c
goto a
}
P= *_i32(a,uint32(b)+32)
if P&61440!=16384{goto j
}
l= *_i32(a,uint32(b)+156)
n=Fn37997(m,l)
a=m.M
g= *(*int32)(unsafe.Add(a,_consts[42]))
Q=int32(*_u8(a,uint32(g)))
if Q!=46{goto c
}
R=int32(*_u8(a,uint32(g)+1))
if R!=0{goto c
}
w=1
x=n+w
A=x
B=x
o=h
C=w
D=0
k:d=Fn38022(m,A+D+1)
a=m.M
if d==0{goto l
}
U=47
*_u8(a,uint32(d))=uint8(U)
E=d+1
V=Fn37985(m,E,l)
a=m.M
if o!=0{goto m
}
n:if C==0{goto o
}
p:Y=27962932
Z= *(*int32)(unsafe.Add(a,_consts[43]))
*(*int32)(unsafe.Add(a,_consts[43]))=d
aa=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if aa!=0{goto q
}
r:ab=1
*(*uint8)(unsafe.Add(a,_consts[44]))=uint8(ab)
e=0
a:m.G0=b+160
p=e
b:m.G0=f+4096
return p
d: *(*int32)(unsafe.Add(a,_consts[16]))=44
p= -1
goto b
s:O=Fn37758(m,i,j,q,r)
a=m.M
v=O
goto i
e:J=int32(*_u8(a,uint32(j)))
if J!=47{goto s
}
goto f
g: *(*int32)(unsafe.Add(a,_consts[16]))=44
u=t
goto h
j: *(*int32)(unsafe.Add(a,_consts[16]))=54
e=c
goto a
c:y=n+1
S=int32(*_u8(a,uint32(l)))
z=base.B2i32(S!=0)
T=Fn37997(m,g)
a=m.M
A=y+z
B=y
o=z
C=h
D=T
goto k
l: *(*int32)(unsafe.Add(a,_consts[16]))=48
e=c
goto a
m:W=47
*_u8(a,uint32(d+B))=uint8(W)
goto n
o:X=Fn37985(m,E+n+o,g)
a=m.M
goto p
q:Fn38023(m,Z)
a=m.M
goto r
}
func Fn14341(m*base.Module,l0 int32){a:=m.M
var K,b,L,p,N,q,O,r,P,Q,R,S,T,U,V,W int32
var s,X,c,t,Y,Z,u,aa,v,ab,w,x,g,ac,y,k int32
var d,l,ad,z,ae,e,A,af,ag,B,ah,C,ai,D,E,h int32
var aj,F,n,f,o,ak,G,al,am int32
var an,ao,H,i,ap,aq,j,ar,as,I,J int64
K=m.G0
b=K-48
m.G0=b
L=int32(*_u8(a,uint32(l0)+10))
if L==1{goto l
}
q=1
*_u8(a,uint32(l0)+10)=uint8(q)
*_u8(a,uint32(l0)+8)=uint8(q)
O= *_i32(a,uint32(l0)+24)
r=0
*_i32(a,uint32(l0)+24)=r
P= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=r
*_i32(a,uint32(b)+24)=O
an= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=an
*_i32(a,uint32(b)+40)=P
ao= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=ao
Fn13803(m,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn13803(m,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
H= *_i64(a,uint32(l0))
if H!=0{goto m
}
n:T=0
*_u8(a,uint32(l0)+10)=uint8(T)
e:m.G0=b+48
return
l:p=0
Fn13876(m,p,8640542,p)
a=m.M
N=m.ExcPending
if N==0{goto e
}
a:return
o: *_i64(a,uint32(b)+8)=0
Fn14317(m,b+8,H)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn14307(m,-2,b+8,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
s=0
*_u8(a,uint32(l0)+10)=uint8(s)
if V==s{goto f
}
X=int32(*_u8(a,uint32(b)+24))
if X!=7{goto f
}
c= *_i32(a,uint32(b)+16)
i=0
t=0
Y=int32(*_u8(a,uint32(c)+8))
if Y&4!=0{goto p
}
v= *_i32(a,uint32(c)+16)
ab= *_i32(a,uint32(c)+12)
w= *_i32(a,uint32(v+(ab|base.I32_wrap_i64(i))<<2))
if w== -1{k=t
goto b
}
x=w
q:g=x+v
aq= *_i64(a,uint32(g)+16)
if aq!=i{goto g
}
ac= *_i32(a,uint32(g)+24)
if ac!=0{goto g
}
d=g
h:l= *_i32(a,uint32(d))
ad= *_i32(a,uint32(d)+4)
z= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l0)+24)=z
*_i32(a,uint32(l0)+20)=ad
*_i32(a,uint32(l0)+16)=l
if z&65280!=0{goto r
}
s:e= *_i32(a,uint32(b)+16)
j=1
A=0
af=int32(*_u8(a,uint32(e)+8))
if af&4!=0{goto t
}
C= *_i32(a,uint32(e)+16)
ai= *_i32(a,uint32(e)+12)
D= *_i32(a,uint32(C+(ai|base.I32_wrap_i64(j))<<2))
if D== -1{n=A
goto c
}
E=D
u:h=E+C
as= *_i64(a,uint32(h)+16)
if as!=j{goto i
}
aj= *_i32(a,uint32(h)+24)
if aj!=0{goto i
}
f=h
j:o= *_i32(a,uint32(f))
ak= *_i32(a,uint32(f)+4)
G= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l0)+40)=G
*_i32(a,uint32(l0)+36)=ak
*_i32(a,uint32(l0)+32)=o
if G&65280==0{goto d
}
al= *_i32(a,uint32(o))
*_i32(a,uint32(o))=al+1
d:Fn13803(m,b+16)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto e
m:S= *(*int32)(unsafe.Add(a,_consts[33]))
if S==0{goto o
}
goto n
f:I= *_i64(a,uint32(l0))
J=0
*_i64(a,uint32(l0))=J
if I==J{goto d
}
m.Gophper.Obj_release(m,I)
a=m.M
goto d
b:d=k
goto h
p:ap=int64(*_u32(a,uint32(c)+20))
if uint64(i)<uint64(ap){goto v
}
w:d=0
goto h
v:Z= *_i32(a,uint32(c)+16)
u=Z+base.I32_wrap_i64(i)<<4
aa=int32(*_u8(a,uint32(u)+8))
if aa!=0{k=u
goto b
}
goto w
x:k=t
goto b
g:y= *_i32(a,uint32(g)+12)
if y!= -1{x=y
goto q
}
goto x
r:ae= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ae+1
goto s
c:f=n
goto j
t:ar=int64(*_u32(a,uint32(e)+20))
if uint64(j)<uint64(ar){goto y
}
z:f=0
goto j
y:ag= *_i32(a,uint32(e)+16)
B=ag+base.I32_wrap_i64(j)<<4
ah=int32(*_u8(a,uint32(B)+8))
if ah!=0{n=B
goto c
}
goto z
k:n=A
goto c
i:F= *_i32(a,uint32(h)+12)
if F!= -1{E=F
goto u
}
goto k
goto k
}
func Fn14361(m*base.Module)int32{a:=m.M
var B,b,l,n,h,o,p,C,q,D,i,f,d,c,E,F int32
var G,H,r,I,J,K,L,N,e,g,s,O,P,Q,t,R int32
var S,u,v,T,U,V,W,X,Y,w,x,j,y,z,Z,k int32
var aa,ab int32
var A,ac,ad int64
_,_=T,W
B=m.G0
b=B-224
m.G0=b
l=0
n= -1
e:if n!=1{goto f
}
p=l
g:if p!=0{goto b
}
Fn10904(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[106]))
if 2<=uint32(q){goto h
}
i: *_i32(a,uint32(b)+216)=4
A=0
*_i64(a,uint32(b)+208)=A
ac= *_i64(a,uint32(b)+216)
*_i64(a,uint32(b)+16)=ac
*_i64(a,uint32(b)+8)=A
Fn14360(m,b+8,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[85]))
if P!=0{goto j
}
k:t= *(*int32)(unsafe.Add(a,_consts[33]))
if t==0{goto b
}
R=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if R!=0{goto l
}
v=t
m:T=Fn11966(m,v,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[108]))=0
Fn10906(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn37926(m,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[109]))
m.G0=b+224
return ab
f:h=b+32
*(*int32)(unsafe.Add(a,_consts[108]))=h
o=b+28
if o!=0{*_i32(a,uint32(h)+4)=1
*_i32(a,uint32(h))=o
p=0
goto g
}
base.Wasm_trap_unreachable()
for{}
a:Y=int32(m.ExcTag)
ad=int64(m.ExcVals[0])
m.ExcPending=0
if Y==0{goto n
}
m.ExcPending=1
o:return 0
h:D= *(*int32)(unsafe.Add(a,_consts[110]))
i=1
f=q
d=D
p:c= *_i32(a,uint32(d+i<<2))
if c&1!=0{e=f
g=d
goto c
}
E= *_i32(a,uint32(c)+16)
F= *(*int32)(unsafe.Add(a,_consts[111]))
if E!=F{e=f
g=d
goto c
}
G= *_i32(a,uint32(c)+72)
if G!=2{e=f
g=d
goto c
}
H= *_i32(a,uint32(c)+80)
r=H& -16
I= *_i32(a,uint32(c)+68)
J= *_i32(a,uint32(I))
K=Fn14131(m,r,r-J)
a=m.M
*_i32(a,uint32(c)+52)=K
L= *(*int32)(unsafe.Add(a,_consts[106]))
N= *(*int32)(unsafe.Add(a,_consts[110]))
e=L
g=N
c:s=i+1
if uint32(s)<uint32(e){i=s
f=e
d=g
goto p
}
goto i
j:Fn11491(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto k
l:Fn13881(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[33]))
if u==0{goto b
}
v=u
goto m
n:w=int32(ad)
m.G0=b
x= *_i32(a,uint32(w+4))
j= *_i32(a,uint32(w))
y=b+28
z= *_i32(a,uint32(j)+4)
if z==0{goto d
}
if y==0{goto d
}
Z= *_i32(a,uint32(j))
if Z==y{goto q
}
k=0
r:if k==0{goto s
}
l=x
n=k
goto e
d:base.Wasm_trap_unreachable()
for{}
q:k=z
goto r
s:Fn14365(m,j,x)
a=m.M
aa=m.ExcPending
if aa!=0{goto o
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14401(m*base.Module,l0 int32)int32{a:=m.M
var w,x,i,j,y,z,k,l,b,A,B,C,D,d,c,n int32
var E,o,p,F,q,G,r,g,H,s,I,t,J,e,f,u int32
var h,K,v int32
w= *_i32(a,uint32(l0)+184)
if w!=0{goto c
}
d:v=1
e:return v
c:x= *_i32(a,uint32(l0)+192)
if x!=0{goto f
}
i=9582293
g:j=0
y=Fn14393(m,l0,i,1,j,j)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y==0{v=0
goto e
}
k= *_i32(a,uint32(l0)+188)
if k!=0{goto h
}
i: *_i64(a,uint32(l0)+172)=0
goto d
f:i=9511338
goto g
b:return 0
h:l= *_i32(a,uint32(l0)+184)
b=l
j:A= *_i32(a,uint32(l0)+32)
B= *_i32(a,uint32(l0)+36)
if uint32(B+5)<uint32(A){goto k
}
C=Fn14424(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C==0{return 0
}
k:d=int32(*_u8(a,uint32(b)))
c=base.I32_extend8_s(d)
if 0<=c{e=c
f=b+1
goto a
}
if d&224==192{goto l
}
if d&240==224{goto m
}
if d&248!=240{h=b
goto n
}
r= *_i32(a,uint32(l0)+36)
g=1
*_i32(a,uint32(l0)+36)=r+g
*_u8(a,uint32(r))=uint8(c)
H=int32(*_u8(a,uint32(b)+1))
s= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=s+g
*_u8(a,uint32(s))=uint8(H)
I=int32(*_u8(a,uint32(b)+2))
t= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=t+g
*_u8(a,uint32(t))=uint8(I)
J=int32(*_u8(a,uint32(b)+3))
e=J
f=b+4
a:u= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=u+1
*_u8(a,uint32(u))=uint8(e)
h=f
n:K= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=K+1
if h!=l+k{b=h
goto j
}
goto i
l:n= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=n+1
*_u8(a,uint32(n))=uint8(c)
E=int32(*_u8(a,uint32(b)+1))
e=E
f=b+2
goto a
m:o= *_i32(a,uint32(l0)+36)
p=1
*_i32(a,uint32(l0)+36)=o+p
*_u8(a,uint32(o))=uint8(c)
F=int32(*_u8(a,uint32(b)+1))
q= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=q+p
*_u8(a,uint32(q))=uint8(F)
G=int32(*_u8(a,uint32(b)+2))
e=G
f=b+3
goto a
}
func Fn14551(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,B,C,D,E,q,F,b,r,g,G,H,I,J,s,i int32
var K,L,t,j,c,u,h,N,k,d,O,P,Q,l,R,S int32
var n,e,f,T,v,o,p,w,x,U,y,V,W,X,Y,z int32
var Z,aa int32
A=m.G0
B=m.G4
if A-B<65536{goto n
}
C=m.G0
m.G0=C-32
D= *_i32(a,uint32(l1)+28)
E=int32(*_u8(a,uint32(D)+16))
if E&1!=0{goto d
}
q=Fn14735(m,l0,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if q==0{goto d
}
b=q
o:r= *_i32(a,uint32(b)+44)
g= *_i32(a,uint32(b)+28)
G= *_i32(a,uint32(l1)+28)
if g==G{goto p
}
if r!=6{goto f
}
if g==0{goto i
}
I= *_i32(a,uint32(g))
if I!=37{goto i
}
J= *_i32(a,uint32(l0)+uint32(_consts[112]))
*_i32(a,uint32(l0)+uint32(_consts[112]))=J|1
j:Fn14607(m,l0,l1,b,565,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:z=Fn14735(m,l0,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if z!=0{b=z
goto o
}
d:aa=m.G0
m.G0=aa+32
return
n:base.Wasm_trap_unreachable()
for{}
a:return
g:W= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(W)+12)=1
goto d
f:if b==0{goto q
}
L= *_i32(a,uint32(b)+44)
t=base.B2i32(L==4)
r:if t!=0{goto g
}
j= *_i32(a,uint32(b)+44)
if 13<uint32(j){goto e
}
if int32(1)<<(uint(j)%32)&7948==0{goto s
}
*_i32(a,uint32(b))=l1
k= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=k
if k==0{goto k
}
*_i32(a,uint32(k)+8)=b
l: *_i32(a,uint32(l1)+16)=b
t:e=1
c:if e!=0{goto b
}
f= *_i32(a,uint32(b)+28)
if f==0{goto j
}
T= *_i32(a,uint32(f))
if T!=23{goto g
}
v= *_i32(a,uint32(b)+44)
if v==6{goto j
}
*_i32(a,uint32(b))=l1
o= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=o
if o!=0{goto u
}
*_i32(a,uint32(l1)+12)=b
v: *_i32(a,uint32(l1)+16)=b
p= *_i32(a,uint32(l0)+68)
w= *_i32(a,uint32(f)+16)
if w&1!=0{goto w
}
if w&16!=0{goto h
}
*_i32(a,uint32(p)+16)=0
h:if v==7{goto b
}
y= *_i32(a,uint32(f)+20)
if y==0{goto b
}
*_i32(a,uint32(p)+72)=b
m.T0[y].(func(*base.Module,int32,int32,int32))(m,l0,b,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
p:if r!=6{goto f
}
Fn14716(m,l0,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+56)=1
goto d
i:s=l1
x:i= *_i32(a,uint32(s))
if i==0{goto f
}
K= *_i32(a,uint32(i)+28)
if g!=K{s=i
goto x
}
goto g
q:t=0
goto r
m: *_i32(a,uint32(b))=c
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(c)+12)=b
goto t
y: *_i32(a,uint32(c)+16)=b
goto m
k: *_i32(a,uint32(l1)+12)=b
goto l
e:d=0
O= *_i32(a,uint32(b)+28)
if O==d{e=d
goto c
}
P=Fn14580(m,b)
a=m.M
if P==0{e=d
goto c
}
Q=Fn14583(m,b)
a=m.M
if Q==0{e=d
goto c
}
l= *_i32(a,uint32(b)+28)
if l!=0{goto z
}
A:S=int32(*_u8(a,uint32(l)+9))
if S&224==0{e=d
goto c
}
*_i32(a,uint32(b))=l1
n= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=n
if n==0{goto k
}
*_i32(a,uint32(n)+8)=b
goto l
s:if j!=13{goto e
}
c=l1
B:if c==0{goto e
}
u= *_i32(a,uint32(c))
if u!=0{c=u
goto B
}
h= *_i32(a,uint32(c)+12)
if h==0{goto y
}
N= *_i32(a,uint32(h)+44)
if N==13{goto e
}
*_i32(a,uint32(h)+4)=b
goto m
z:R= *_i32(a,uint32(l))
if R!=0{e=d
goto c
}
goto A
u: *_i32(a,uint32(o)+8)=b
goto v
w:x=0
*_i32(a,uint32(p)+8)=x
U= *_i32(a,uint32(f)+20)
if U==x{goto b
}
goto h
goto h
}
func Fn15146(m*base.Module,l0 int32){a:=m.M
var u,ae,b,C,af,D,E,ag,h,o,d,i,p,ah,F,c int32
var j,q,ai,G,v,w,H,I,r,aj,x,e,s,ak,J,f int32
var k,g,K,L,al,am,N,O,P,Q,R,S,y,an,T,U int32
var ao,l,V,z,n,ap,aq,W,ar,as,X,at,au,Y,av,aw int32
var A,Z,t,aa,ax,ay,ab,ac,B,ad,az,aA int32
u=0
ae=m.G0
b=ae-128
m.G0=b
C= *(*int32)(unsafe.Add(a,_consts[113]))
if l0==u{goto a
}
af= *_i32(a,uint32(l0)+16)
if af==0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[114]))
*_i32(a,uint32(b)+120)=80
E=b+120
ag=m.G0
h=ag-16
m.G0=h
o= *_i32(a,uint32(E))
d= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(l0)+12)
if uint32(d)<=uint32(i){c=d
goto d
}
p=d
h:ah=int32(*_u8(a,uint32(p)))
switch ah-10{case 0,3:goto i
default:c=p
}
d:if o<=0{goto e
}
if uint32(c)<=uint32(i){goto e
}
j=c
q=0
j:ai=int32(*_u8(a,uint32(j)))
switch ai-10{case 0,3:goto k
default:}
G=1
v=q+G
w=j-G
if base.B2i32(v<o)&base.B2i32(uint32(i)<uint32(w))!=0{j=w
q=v
goto j
}
I=c-v
r=w
l:aj=int32(*_u8(a,uint32(r)))
switch aj-10{case 0,3:goto m
default:x=I
e=r
}
f:if uint32(d)<=uint32(e){f=e
goto b
}
s=e
n:ak=int32(*_i8(a,uint32(s)))
if-65<ak{f=s
goto b
}
J=s+1
if J!=d{s=J
goto n
}
f=e+(d-x)
b:k=f
g=0
o:K=int32(*_u8(a,uint32(k)))
if int32(1)<<(uint(K)%32)&9217!=0{goto p
}
L=0
q:if L!=0{goto c
}
al= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(h)+12)=al-k
am=Fn15595(m,k,h+12)
a=m.M
if am<0{goto c
}
N= *_i32(a,uint32(h)+12)
O=N+g
if o<O{goto c
}
k=k+N
g=O
goto o
a:m.G0=b+128
return
r:y= *_i32(a,uint32(b)+120)
if y!=0{goto s
}
t:T=0
U=b+32
*_u8(a,uint32(U+y))=uint8(T)
*_i32(a,uint32(b)+16)=U
m.T0[C].(func(*base.Module,int32,int32,int32))(m,D,9742251,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto g
}
l= *_i32(a,uint32(b)+116)
if 0<l{goto u
}
B=T
v:ad=b+32
az=94
*_u16(a,uint32(ad+B))=uint16(az)
*_i32(a,uint32(b)+120)=B+1
*_i32(a,uint32(b))=ad
m.T0[C].(func(*base.Module,int32,int32,int32))(m,D,9742251,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto g
}
goto a
w:c=i
goto d
i:F=p-1
if uint32(i)<uint32(F){p=F
goto h
}
goto w
e:x=c
e=c
goto f
k:H=c-q
if q==0{x=H
e=j
goto f
}
I=H
r=j
goto l
m:f=r+1
goto b
x: *_i32(a,uint32(E))=g
*_i32(a,uint32(b+124))=f
P=d-f
Q=o-1
if g<Q{goto y
}
R=Q
z:if P<g{goto A
}
S=R
B: *_i32(a,uint32(b+116))=S
m.G0=h+16
goto r
c:goto x
p:L=base.B2i32(uint32(K)<=13)
goto q
y:R=g
goto z
A:S=P
goto B
s:an= *_i32(a,uint32(b)+124)
base.MemoryCopy(m,b+32,an,y)
goto t
g:return
u:V=l&3
if 4<=uint32(l){goto C
}
Z=u
D:t=b+32+Z
aa=V
E:ax=int32(*_u8(a,uint32(t)))
if ax!=9{goto F
}
G:ab=1
ac=aa-ab
if ac!=0{t=t+ab
aa=ac
goto E
}
H:B=l
goto v
C:z=u
I:n=b+32+z
ap=int32(*_u8(a,uint32(n)))
if ap!=9{goto J
}
K:W=n+1
ar=int32(*_u8(a,uint32(W)))
if ar!=9{goto L
}
M:X=n+2
at=int32(*_u8(a,uint32(X)))
if at!=9{goto N
}
O:Y=n+3
av=int32(*_u8(a,uint32(Y)))
if av!=9{goto P
}
Q:A=z+4
if l&2147483644!=A{z=A
goto I
}
if V==0{goto H
}
Z=A
goto D
J:aq=32
*_u8(a,uint32(n))=uint8(aq)
goto K
L:as=32
*_u8(a,uint32(W))=uint8(as)
goto M
N:au=32
*_u8(a,uint32(X))=uint8(au)
goto O
P:aw=32
*_u8(a,uint32(Y))=uint8(aw)
goto Q
F:ay=32
*_u8(a,uint32(t))=uint8(ay)
goto G
}
func Fn15229(m*base.Module,l0 int32)int32{a:=m.M
var v,w,c,x,y,z,A,k,B,C,D,E,F,G,H,I int32
var J,K,L,N,l,e,b,d,g,n,h,o,p,q,i,O int32
var r,P,Q,R,S,T,U,V,f,s,W,X,Y,t,j,u int32
var Z int32
v= *_i32(a,uint32(l0)+360)
w= *(*int32)(unsafe.Add(a,_consts[115]))
c=m.T0[w].(func(*base.Module,int32)int32)(m,10)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{goto d
}
z= *_i32(a,uint32(l0)+36)
A= *_i32(a,uint32(z)+16)
k=int32(*_u8(a,uint32(A)))
if 10<=uint32((k-48)&255){goto e
}
*_u8(a,uint32(c))=uint8(k)
Fn15283(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+36)
F= *_i32(a,uint32(E)+16)
G=int32(*_u8(a,uint32(F)))
if G!=46{goto f
}
J=46
*_u8(a,uint32(c)+1)=uint8(J)
Fn15283(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+36)
N= *_i32(a,uint32(L)+16)
l=int32(*_u8(a,uint32(N)))
if 9<uint32((l-48)&255){goto g
}
if v&524288!=0{goto h
}
e=50000
i:b=10
d=c
g=2
n=l
j:h=g+1
if h<b{goto k
}
if 0<b{goto l
}
i=1
m:O= *(*int32)(unsafe.Add(a,_consts[116]))
r=m.T0[O].(func(*base.Module,int32,int32)int32)(m,d,i)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if r!=0{f=r
s=i
goto b
}
Fn15273(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[R].(func(*base.Module,int32))(m,d)
a=m.M
S=m.ExcPending
if S==0{return 0
}
a:return 0
d:Fn15273(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
e:B= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
f:H= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[H].(func(*base.Module,int32))(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
c:Z=0
*_u8(a,uint32(j+u))=uint8(Z)
return j
g:j=c
u=2
goto c
h:e=10000000
goto i
n:j=f
u=h
goto c
b: *_u8(a,uint32(f+g))=uint8(n)
Fn15283(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0)+36)
Y= *_i32(a,uint32(X)+16)
t=int32(*_u8(a,uint32(Y)))
if uint32((t-48)&255)<10{b=s
d=f
g=h
n=t
goto j
}
goto n
k:f=d
s=b
goto b
o:Fn15278(m,l0,110,8771942)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[U].(func(*base.Module,int32))(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return 0
l:if uint32(e)<=uint32(b){goto o
}
o=1
p=int32(uint32(b+o)>>(uint(o)%32))
if e-p<b{goto p
}
q=p+b
q:i=q
goto m
p:q=e
goto q
}
func Fn15279(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var S,i,n,e,j,o,T,A,c,k,p,U,B,v,w,C int32
var D,q,V,x,f,r,W,E,g,b,h,F,G,X,d,l int32
var s,t,Y,Z,aa,H,ab,y,ac,I,ad,ae,J,af,K,ag int32
var z,u,L,N,O,P,Q,R int32
S=m.G0
i=S-16
m.G0=i
n= *_i32(a,uint32(l2))
e= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(l0)+12)
if uint32(e)<=uint32(j){c=e
goto f
}
o=e
k:T=int32(*_u8(a,uint32(o)))
switch T-10{case 0,3:goto l
default:c=o
}
f:if n<=0{goto g
}
if uint32(c)<=uint32(j){goto g
}
k=c
p=0
m:U=int32(*_u8(a,uint32(k)))
switch U-10{case 0,3:goto n
default:}
B=1
v=p+B
w=k-B
if base.B2i32(v<n)&base.B2i32(uint32(j)<uint32(w))!=0{k=w
p=v
goto m
}
D=c-v
q=w
o:V=int32(*_u8(a,uint32(q)))
switch V-10{case 0,3:goto p
default:x=D
f=q
}
h:if uint32(e)<=uint32(f){g=f
goto b
}
r=f
q:W=int32(*_i8(a,uint32(r)))
if-65<W{g=r
goto b
}
E=r+1
if E!=e{r=E
goto q
}
g=f+(e-x)
b:b=g
h=0
r:F=int32(*_u8(a,uint32(b)))
if int32(1)<<(uint(F)%32)&9217!=0{goto s
}
G=0
t:if G!=0{goto c
}
X= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(i)+12)=X-b
d=i+12
if b==0{goto i
}
if d==0{goto i
}
l=int32(*_i8(a,uint32(b)))
s=l&255
t= *_i32(a,uint32(d))
if 0<=l{goto u
}
if t<2{goto a
}
Y=int32(*_i8(a,uint32(b)+1))
if-65<Y{goto a
}
if uint32(l)<=4294967263{goto v
}
if t==2{goto a
}
aa=int32(*_i8(a,uint32(b)+2))
if-65<aa{goto a
}
if uint32(l)<=4294967279{goto w
}
if uint32(t)<4{goto a
}
ad=int32(*_i8(a,uint32(b)+3))
if-65<ad{goto a
}
*_i32(a,uint32(d))=4
ae=int32(*_u8(a,uint32(b)+1))
J=s<<18&1835008|ae&63<<12
if uint32(J-1114112)<4293918720{goto a
}
af=int32(*_u8(a,uint32(b)+3))
K=63
ag=int32(*_u8(a,uint32(b)+2))
u=af&K|ag&K<<6|J
d:if u<0{goto c
}
L= *_i32(a,uint32(i)+12)
N=L+h
if n<N{goto c
}
b=b+L
h=N
goto r
x:c=j
goto f
l:A=o-1
if uint32(j)<uint32(A){o=A
goto k
}
goto x
g:x=c
f=c
goto h
n:C=c-p
if p==0{x=C
f=k
goto h
}
D=C
q=k
goto o
p:g=q+1
goto b
y: *_i32(a,uint32(l2))=h
*_i32(a,uint32(l1))=g
O=e-g
P=n-1
if h<P{goto z
}
Q=P
A:if O<h{goto B
}
R=Q
C: *_i32(a,uint32(l3))=R
m.G0=i+16
return
c:goto y
s:G=base.B2i32(uint32(F)<=13)
goto t
e:u=z
goto d
j:z= -1
goto e
a: *_i32(a,uint32(d))=0
goto j
i:if d==0{goto j
}
goto a
u:if t<=0{goto a
}
*_i32(a,uint32(d))=1
u=s
goto d
v:if uint32(l)<4294967234{goto a
}
*_i32(a,uint32(d))=2
Z=int32(*_u8(a,uint32(b)+1))
u=s<<6&1984|Z&63
goto d
w: *_i32(a,uint32(d))=3
H=s<<12&61440
ab=int32(*_u8(a,uint32(b)+1))
y=H|ab&63<<6
if uint32(y)<2048{goto a
}
ac=int32(*_u8(a,uint32(b)+2))
I=y|ac&63
if uint32(y)<55296{z=I
goto e
}
if uint32(H)<57344{goto a
}
z=I
goto e
z:Q=h
goto A
B:R=O
goto C
}
func Fn15391(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,Q,g,R,h,i,t,u,j,v,k,S,w,x,p int32
var y,z,T,U,V,W,q,A,e,l,X,B,n,C,o,Y int32
var D,E,r,F,Z,G,aa,H,b,ab,ac,ad,I,ae,af,s int32
var J,K,L,ag,N,O,P,ah,f,ai,aj,ak,al int32
c=0
d= *_i32(a,uint32(l0)+32)
if d!=0{goto j
}
g=c
k:if l1!=0{goto l
}
h=c
m:if g==0{b=c
goto b
}
if g==h{b=c
goto b
}
i= *_i32(a,uint32(l0)+8)
if i==0{e=c
goto c
}
t= *_i32(a,uint32(l0)+4)
if 7<uint32(t){e=c
goto c
}
if int32(1)<<(uint(t)%32)&166==0{e=c
goto c
}
u= -1
if i==0{p=u
goto f
}
j=g
n:if j==0{p=u
goto f
}
v= *_i32(a,uint32(j)+16)
if v!=0{goto o
}
p:x= *_i32(a,uint32(j)+20)
if x!=0{j=x
goto n
}
p=0
f:y=p
q:if y==0{e=c
goto c
}
z= *_i32(a,uint32(l0)+8)
if h!=0{goto r
}
V=Fn15578(m,z)
a=m.M
W=m.ExcPending
if W!=0{goto d
}
q=V
s: *_i32(a,uint32(l0)+8)=q
if q!=0{goto t
}
A= -1
u:e=A
c:l= *_i32(a,uint32(l0)+40)
if l==0{b=e
goto b
}
X= *_i32(a,uint32(l0)+4)
if 1<uint32(X-3){b=e
goto b
}
B= -1
if l==0{r=B
goto g
}
n=g
v:if n==0{r=B
goto g
}
C= *_i32(a,uint32(n)+16)
if C!=0{goto w
}
x:E= *_i32(a,uint32(n)+20)
if E!=0{n=E
goto v
}
r=0
g:F=r
y:if F==0{b=e
goto b
}
Z= *_i32(a,uint32(l0)+40)
G=Fn15578(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto d
}
*_i32(a,uint32(l0)+40)=G
if G!=0{goto z
}
H= -1
A:b=H
b:ab= *_i32(a,uint32(l0)+4)
switch ab-2{case 0:goto B
default:case 3:goto C
case 12:goto D
case 15:goto E
}
a: *_i32(a,uint32(l0)+32)=l1
return b
j:Q= *_i32(a,uint32(d)+80)
g=Q
goto k
l:R= *_i32(a,uint32(l1)+80)
h=R
goto m
o:k=v
F:if uint32(i)<uint32(k+20){goto G
}
S= *_i32(a,uint32(k)+4)
if!(uint32(S)<uint32(i)){y=1
goto q
}
G:w= *_i32(a,uint32(k))
if w!=0{k=w
goto F
}
goto p
r:T=Fn15102(m,h,z,-1)
a=m.M
U=m.ExcPending
if U==0{q=T
goto s
}
d:return 0
t:A=0
goto u
w:o=C
H:if uint32(l)<uint32(o+20){goto I
}
Y= *_i32(a,uint32(o)+4)
if!(uint32(Y)<uint32(l)){F=1
goto y
}
I:D= *_i32(a,uint32(o))
if D!=0{o=D
goto H
}
goto x
z:H=e
goto A
E:Fn15392(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto d
}
goto a
D:if d==0{goto a
}
aj= *_i32(a,uint32(d)+44)
if l0==aj{goto J
}
K:ak= *_i32(a,uint32(d)+48)
if ak!=l0{goto a
}
*_i32(a,uint32(d)+48)=0
*_i32(a,uint32(l0)+32)=l1
return b
C:I=0
*_i32(a,uint32(l0)+40)=I
*_i64(a,uint32(l0)+12)=0
if l1==I{goto a
}
ae= *_i32(a,uint32(l1)+44)
if ae==0{goto L
}
M:s= *_i32(a,uint32(l0)+8)
if l1==0{goto e
}
J= *_i32(a,uint32(l1)+44)
if J==0{goto h
}
K= *_i32(a,uint32(J)+48)
if K==0{goto h
}
L=Fn15177(m,K,s)
a=m.M
if L!=0{f=L
goto i
}
h:ag= *_i32(a,uint32(l1)+40)
if ag==1{goto e
}
N= *_i32(a,uint32(l1)+48)
if N==0{goto e
}
O= *_i32(a,uint32(N)+48)
if O==0{goto e
}
P=Fn15177(m,O,s)
a=m.M
if P!=0{f=P
goto i
}
e:ah=Fn15111(m,s)
a=m.M
f=ah
i:if f==0{goto a
}
*_i32(a,uint32(l0)+16)=f
*_i32(a,uint32(l0)+12)=f
ai= *_i32(a,uint32(f)+40)
*_i32(a,uint32(l0)+40)=ai
*_i32(a,uint32(l0)+32)=l1
return b
B:ac= *_i32(a,uint32(l0)+48)
if ac==0{goto a
}
Fn15509(m,d,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto d
}
*_i32(a,uint32(l0)+32)=l1
return b
L:af= *_i32(a,uint32(l1)+48)
if af==0{goto a
}
goto M
J: *_i32(a,uint32(d)+44)=0
goto K
}
func Fn15446(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,G,c,H,r,I,s,J,t,K,L,u,N,O,P,Q int32
var v,w,d,e,h,i,j,x,R,y,f,k,l,n,z,S int32
var A,g,B,T,b,U,C,V,D,W,E,X,Y,F,Z,aa int32
var ab,ac int32
var o,p int64
q= *_i32(a,uint32(l0)+52)
if q==0{goto h
}
w=q
i:d=w
d:e= *_i32(a,uint32(d))
if e==0{goto j
}
h= *_i32(a,uint32(e)+12)
if l2!=h{goto k
}
l:k= *_i32(a,uint32(e)+8)
if k==l1{goto m
}
if k==0{goto n
}
if l1==0{goto o
}
l=k
n=l1
p:z=int32(*_u8(a,uint32(l)))
S=int32(*_u8(a,uint32(n)))
if z!=S{goto q
}
A=1
if z!=0{l=l+A
n=n+A
goto p
}
g=1
b:if g==0{d=e
goto d
}
return e
h:G= *(*int32)(unsafe.Add(a,_consts[115]))
c=m.T0[G].(func(*base.Module,int32)int32)(m,24)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if c!=0{goto r
}
s:v=0
*_i32(a,uint32(l0)+52)=v
return v
t: *_i32(a,uint32(l0)+52)=c
w=c
goto i
a:return 0
r:o=0
*_i64(a,uint32(c))=o
*_i64(a,uint32(c)+16)=o
*_i64(a,uint32(c)+8)=o
*_i32(a,uint32(c)+4)=18
r=Fn15578(m,8994066)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(c)+8)=r
if r!=0{goto u
}
v:u= *_i32(a,uint32(c)+12)
if u==0{goto e
}
N= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[N].(func(*base.Module,int32))(m,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e:P= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[P].(func(*base.Module,int32))(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto s
u:s=Fn15578(m,8792038)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(c)+12)=s
if s!=0{goto t
}
t= *_i32(a,uint32(c)+8)
if t==0{goto e
}
K= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[K].(func(*base.Module,int32))(m,t)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto v
j:B=0
T= *(*int32)(unsafe.Add(a,_consts[115]))
b=m.T0[T].(func(*base.Module,int32)int32)(m,24)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if b!=0{goto w
}
x: *_i32(a,uint32(d))=B
return B
k:if h==l2{goto y
}
if h==0{goto z
}
if l2==0{goto A
}
i=h
j=l2
B:x=int32(*_u8(a,uint32(i)))
R=int32(*_u8(a,uint32(j)))
if x!=R{goto C
}
y=1
if x!=0{i=i+y
j=j+y
goto B
}
f=1
c:if f==0{d=e
goto d
}
goto l
y:f=1
goto c
z:f=0
goto c
A:f=0
goto c
C:f=0
goto c
m:g=1
goto b
n:g=0
goto b
o:g=0
goto b
q:g=0
goto b
w:p=0
*_i64(a,uint32(b))=p
*_i64(a,uint32(b)+16)=p
*_i64(a,uint32(b)+8)=p
*_i32(a,uint32(b)+4)=18
if l1!=0{goto D
}
E:if l2==0{goto F
}
D=Fn15578(m,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+12)=D
if D!=0{goto G
}
E= *_i32(a,uint32(b)+8)
if E==0{goto f
}
X= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[X].(func(*base.Module,int32))(m,E)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
f:F= *_i32(a,uint32(b)+12)
if F!=0{goto H
}
g:ab= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[ab].(func(*base.Module,int32))(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto x
D:C=Fn15578(m,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+8)=C
if C==0{goto f
}
goto E
F: *_i32(a,uint32(d))=b
return b
G: *_i32(a,uint32(d))=b
return b
H:Z= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[Z].(func(*base.Module,int32))(m,F)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto g
goto g
}
func Fn15773(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,p,c,q,b,r,h,s,t,u,v,j,i,l,w,g int32
var x,y,n,z,A,k,B,C,o,D,E,F,G,H,I,J int32
var d int32
var e int64
_=B
f=0
p=m.G0
c=p-224
m.G0=c
if l0==f{d=f
goto b
}
if l1==0{d=f
goto b
}
q= *(*int32)(unsafe.Add(a,_consts[115]))
b=m.T0[q].(func(*base.Module,int32)int32)(m,64)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto c
}
e=0
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+24)=e
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+16)=e
*_i32(a,uint32(b)+60)=l4
*_i32(a,uint32(b)+8)=2
*_i32(a,uint32(b)+4)=5
*_i32(a,uint32(b)+28)=1
if l3!=0{goto d
}
e:u=Fn15578(m,9511338)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=u
f: *_i32(a,uint32(b)+20)=k
*_i32(a,uint32(c))=k
B=Fn37958(m,c+16,199,8611420,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
o=0
*_u8(a,uint32(c)+215)=uint8(o)
D=Fn15578(m,c+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+24)=D
F=Fn15770(m,l0,l1,l2,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<0{goto g
}
I= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=I+1
if l2!=0{d=l2
goto b
}
J= *_i32(a,uint32(l0)+28)
d=J
b:m.G0=c+224
return d
a:return 0
c: *_i32(a,uint32(l0)+12)=2
h=0
Fn15147(m,h,h,h,14,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=f
goto b
h:j=Fn37997(m,l3)
a=m.M
i=Fn37997(m,9511338)
a=m.M
l=j+i
w= *(*int32)(unsafe.Add(a,_consts[115]))
g=m.T0[w].(func(*base.Module,int32)int32)(m,l+2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g==0{goto i
}
if i!=0{goto j
}
k:n=g+i
z=124
*_u8(a,uint32(n))=uint8(z)
if j!=0{goto l
}
m:A=0
*_u8(a,uint32(g+l+1))=uint8(A)
k=g
goto f
d:t=int32(*_u8(a,uint32(l3)))
if t!=0{goto h
}
goto e
i:Fn15757(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=f
goto b
j:base.MemoryCopy(m,g,int32(9511338),i)
goto k
l:base.MemoryCopy(m,n+1,l3,j)
goto m
g:Fn15757(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=o
goto b
}
func Fn15826(m*base.Module,l0 int32)int32{a:=m.M
var bc,bd,be,v,o,S,e,bf,bg,bh,w,p,T,bi,bj,U int32
var F,V,W,bk,X,bl,Y,Z,bm,bn,bo,bp,aa,G,ab,ac int32
var ad,H,ae,af,x,bq,ag,br,bs,ah,bt,f,q,bu,ai,b int32
var bv,bw,bx,y,r,aj,by,bz,ak,I,al,am,bA,an,bB,ao int32
var ap,bC,bD,bE,bF,aq,J,ar,as,at,K,au,av,z,bG,aw int32
var bH,bI,ax,bJ,g,h,bK,ay,bL,az,bM,aA,aB,bN,bO,bP int32
var bQ,aC,c,bR,bS,bT,A,s,aD,bU,bV,aE,L,aF,aG,bW int32
var aH,bX,aI,aJ,bY,bZ,b0,b1,aK,N,aL,aM,aN,O,aO,aP int32
var B,b2,aQ,b3,b4,aR,b5,i,j,b6,aS,aT,d,b7,b8,b9 int32
var C,t,aU,ca,cb,aV,P,aW,aX,cc,aY,cd,aZ,a0,ce,cf int32
var cg,ch,a1,Q,a2,a3,a4,R,a5,a6,D,ci,a7,cj,ck,a8 int32
var cl,k,l,cm,a9,E,cn,ba,co,cp,bb,cq,n,u,cr int32
bc=m.G0
bd=m.G4
if bc-bd<65536{goto O
}
be=m.G0
m.G0=be-32
v= -1
if l0==0{n=v
goto a
}
o=int32(*_u16(a,uint32(l0)+50))
S= *_i32(a,uint32(l0))
if S!=4{goto P
}
if o&192!=0{goto k
}
ai= *_i32(a,uint32(l0)+24)
if ai==0{goto k
}
b=ai
Q:bv=m.G0
bw=m.G4
if bv-bw<65536{goto R
}
bx=m.G0
m.G0=bx-32
y= -1
if b==0{g=y
goto b
}
r=int32(*_u16(a,uint32(b)+50))
aj= *_i32(a,uint32(b))
if aj!=4{goto S
}
if r&192!=0{goto l
}
ak= *_i32(a,uint32(b)+24)
if ak==0{goto l
}
I=ak
T:al=Fn15826(m,I)
a=m.M
if al==1{goto U
}
if al!=0{goto l
}
bA=int32(*_u16(a,uint32(b)+50))
ap=bA&-193|128
V: *_u16(a,uint32(b)+50)=uint16(ap)
l:bC= *_i32(a,uint32(b)+40)
if bC!=0{goto W
}
bD= *_i32(a,uint32(b)+8)
h=base.B2i32(bD!=0)
f:bK=m.G0
m.G0=bK+32
if h==1{goto X
}
if h!=0{goto k
}
bL=int32(*_u16(a,uint32(l0)+50))
aB=bL&-193|128
Y: *_u16(a,uint32(l0)+50)=uint16(aB)
k:bN= *_i32(a,uint32(l0)+40)
if bN!=0{goto Z
}
bO= *_i32(a,uint32(l0)+8)
u=base.B2i32(bO!=0)
g:cr=m.G0
m.G0=cr+32
return u
O:base.Wasm_trap_unreachable()
for{}
a:u=n
goto g
m:n=1
goto a
E:cq=bb|64
*_u16(a,uint32(l0)+50)=uint16(cq)
goto m
n:cp=int32(*_u16(a,uint32(l0)+50))
bb=cp
goto E
F:co=ba|128
*_u16(a,uint32(l0)+50)=uint16(co)
u=0
goto g
o:switch E{case 0:goto aa
case 1:goto n
default:n=E
goto a
}
ab:aT= *_i32(a,uint32(l0)+24)
if aT==0{n=v
goto a
}
d=aT
ac:b7=m.G0
b8=m.G4
if b7-b8<65536{goto ad
}
b9=m.G0
m.G0=b9-32
C= -1
if d==0{k=C
goto c
}
t=int32(*_u16(a,uint32(d)+50))
aU= *_i32(a,uint32(d))
if aU!=4{goto ae
}
if t&192!=0{goto p
}
aV= *_i32(a,uint32(d)+24)
if aV==0{goto p
}
P=aV
af:aW=Fn15826(m,P)
a=m.M
if aW==1{goto ag
}
if aW!=0{goto p
}
cc=int32(*_u16(a,uint32(d)+50))
a0=cc&-193|128
ah: *_u16(a,uint32(d)+50)=uint16(a0)
p:ce= *_i32(a,uint32(d)+40)
if ce!=0{goto ai
}
cf= *_i32(a,uint32(d)+8)
l=base.B2i32(cf!=0)
h:cm=m.G0
m.G0=cm+32
if l!=1{E=l
goto o
}
a9= *_i32(a,uint32(d)+32)
if a9!=0{d=a9
goto ac
}
goto n
aj:bP=int32(*_u16(a,uint32(l0)+48))
if bP==65516{goto m
}
bQ=65516
*_u16(a,uint32(l0)+48)=uint16(bQ)
aC= *_i32(a,uint32(l0)+24)
if aC==0{n=v
goto a
}
c=aC
ak:bR=m.G0
bS=m.G4
if bR-bS<65536{goto al
}
bT=m.G0
m.G0=bT-32
A= -1
if c==0{i=A
goto d
}
s=int32(*_u16(a,uint32(c)+50))
aD= *_i32(a,uint32(c))
if aD!=4{goto am
}
if s&192!=0{goto q
}
aE= *_i32(a,uint32(c)+24)
if aE==0{goto q
}
L=aE
an:aF=Fn15826(m,L)
a=m.M
if aF==1{goto ao
}
if aF!=0{goto q
}
bW=int32(*_u16(a,uint32(c)+50))
aJ=bW&-193|128
ap: *_u16(a,uint32(c)+50)=uint16(aJ)
q:bY= *_i32(a,uint32(c)+40)
if bY!=0{goto aq
}
bZ= *_i32(a,uint32(c)+8)
j=base.B2i32(bZ!=0)
i:b6=m.G0
m.G0=b6+32
if j!=1{E=j
goto o
}
aS= *_i32(a,uint32(c)+32)
if aS!=0{c=aS
goto ak
}
goto n
P:if o&64!=0{goto m
}
if o&128!=0{goto ar
}
switch S+1{case 0:goto as
case 1,4:bb=o
goto E
case 2,3,6,7,8,9,10,20:ba=o
goto F
default:n=v
goto a
case 11,15,16,17,18,19,21:goto ab
case 12,13,14:goto aj
}
ar:u=0
goto g
as:e= *_i32(a,uint32(l0)+24)
bf=m.G0
bg=m.G4
if bf-bg<65536{goto at
}
bh=m.G0
m.G0=bh-32
w= -1
if e==0{f=w
goto e
}
p=int32(*_u16(a,uint32(e)+50))
T= *_i32(a,uint32(e))
if T!=4{goto au
}
if p&192!=0{goto r
}
U= *_i32(a,uint32(e)+24)
if U==0{goto r
}
F=U
av:V=Fn15826(m,F)
a=m.M
if V==1{goto aw
}
if V!=0{goto r
}
bk=int32(*_u16(a,uint32(e)+50))
Z=bk&-193|128
ax: *_u16(a,uint32(e)+50)=uint16(Z)
r:bm= *_i32(a,uint32(e)+40)
if bm!=0{goto ay
}
bn= *_i32(a,uint32(e)+8)
q=base.B2i32(bn!=0)
j:bu=m.G0
m.G0=bu+32
E=q
goto o
at:base.Wasm_trap_unreachable()
for{}
e:q=f
goto j
s:f=1
goto e
G:bt=ah|64
*_u16(a,uint32(e)+50)=uint16(bt)
goto s
t:bs=int32(*_u16(a,uint32(e)+50))
ah=bs
goto G
H:br=ag|128
*_u16(a,uint32(e)+50)=uint16(br)
q=0
goto j
u:switch x{case 0:goto az
case 1:goto t
default:f=x
goto e
}
aA:ad= *_i32(a,uint32(e)+24)
if ad==0{f=w
goto e
}
H=ad
aB:ae=Fn15826(m,H)
a=m.M
if ae!=1{x=ae
goto u
}
af= *_i32(a,uint32(H)+32)
if af!=0{H=af
goto aB
}
goto t
aC:bo=int32(*_u16(a,uint32(e)+48))
if bo==65516{goto s
}
bp=65516
*_u16(a,uint32(e)+48)=uint16(bp)
aa= *_i32(a,uint32(e)+24)
if aa==0{f=w
goto e
}
G=aa
aD:ab=Fn15826(m,G)
a=m.M
if ab!=1{x=ab
goto u
}
ac= *_i32(a,uint32(G)+32)
if ac!=0{G=ac
goto aD
}
goto t
au:if p&64!=0{goto s
}
if p&128!=0{goto aE
}
switch T+1{case 0:goto aF
case 1,4:ah=p
goto G
case 2,3,6,7,8,9,10,20:ag=p
goto H
default:f=w
goto e
case 11,15,16,17,18,19,21:goto aA
case 12,13,14:goto aC
}
aE:q=0
goto j
aF:bi= *_i32(a,uint32(e)+24)
bj=Fn15826(m,bi)
a=m.M
x=bj
goto u
aG:X=128
bl=int32(*_u8(a,uint32(e)+50))
if bl&X!=0{goto aH
}
Y=64
aI:Z=Y
goto ax
aw:W= *_i32(a,uint32(F)+32)
if W!=0{F=W
goto av
}
goto aG
aH:Y=X
goto aI
ay:q=0
goto j
az:bq=int32(*_u16(a,uint32(e)+50))
ag=bq
goto H
aJ:az=128
bM=int32(*_u8(a,uint32(l0)+50))
if bM&az!=0{goto aK
}
aA=64
aL:aB=aA
goto Y
R:base.Wasm_trap_unreachable()
for{}
b:h=g
goto f
v:g=1
goto b
I:bJ=ax|64
*_u16(a,uint32(b)+50)=uint16(bJ)
goto v
w:bI=int32(*_u16(a,uint32(b)+50))
ax=bI
goto I
J:bH=aw|128
*_u16(a,uint32(b)+50)=uint16(bH)
h=0
goto f
x:switch z{case 0:goto aM
case 1:goto w
default:g=z
goto b
}
aN:at= *_i32(a,uint32(b)+24)
if at==0{g=y
goto b
}
K=at
aO:au=Fn15826(m,K)
a=m.M
if au!=1{z=au
goto x
}
av= *_i32(a,uint32(K)+32)
if av!=0{K=av
goto aO
}
goto w
aP:bE=int32(*_u16(a,uint32(b)+48))
if bE==65516{goto v
}
bF=65516
*_u16(a,uint32(b)+48)=uint16(bF)
aq= *_i32(a,uint32(b)+24)
if aq==0{g=y
goto b
}
J=aq
aQ:ar=Fn15826(m,J)
a=m.M
if ar!=1{z=ar
goto x
}
as= *_i32(a,uint32(J)+32)
if as!=0{J=as
goto aQ
}
goto w
S:if r&64!=0{goto v
}
if r&128!=0{goto aR
}
switch aj+1{case 0:goto aS
case 1,4:ax=r
goto I
case 2,3,6,7,8,9,10,20:aw=r
goto J
default:g=y
goto b
case 11,15,16,17,18,19,21:goto aN
case 12,13,14:goto aP
}
aR:h=0
goto f
aS:by= *_i32(a,uint32(b)+24)
bz=Fn15826(m,by)
a=m.M
z=bz
goto x
aT:an=128
bB=int32(*_u8(a,uint32(b)+50))
if bB&an!=0{goto aU
}
ao=64
aV:ap=ao
goto V
U:am= *_i32(a,uint32(I)+32)
if am!=0{I=am
goto T
}
goto aT
aU:ao=an
goto aV
W:h=0
goto f
aM:bG=int32(*_u16(a,uint32(b)+50))
aw=bG
goto J
X:ay= *_i32(a,uint32(b)+32)
if ay!=0{b=ay
goto Q
}
goto aJ
aK:aA=az
goto aL
Z:u=0
goto g
al:base.Wasm_trap_unreachable()
for{}
d:j=i
goto i
y:i=1
goto d
K:b5=aR|64
*_u16(a,uint32(c)+50)=uint16(b5)
goto y
z:b4=int32(*_u16(a,uint32(c)+50))
aR=b4
goto K
L:b3=aQ|128
*_u16(a,uint32(c)+50)=uint16(b3)
j=0
goto i
A:switch B{case 0:goto aW
case 1:goto z
default:i=B
goto d
}
aX:aN= *_i32(a,uint32(c)+24)
if aN==0{i=A
goto d
}
O=aN
aY:aO=Fn15826(m,O)
a=m.M
if aO!=1{B=aO
goto A
}
aP= *_i32(a,uint32(O)+32)
if aP!=0{O=aP
goto aY
}
goto z
aZ:b0=int32(*_u16(a,uint32(c)+48))
if b0==65516{goto y
}
b1=65516
*_u16(a,uint32(c)+48)=uint16(b1)
aK= *_i32(a,uint32(c)+24)
if aK==0{i=A
goto d
}
N=aK
a0:aL=Fn15826(m,N)
a=m.M
if aL!=1{B=aL
goto A
}
aM= *_i32(a,uint32(N)+32)
if aM!=0{N=aM
goto a0
}
goto z
am:if s&64!=0{goto y
}
if s&128!=0{goto a1
}
switch aD+1{case 0:goto a2
case 1,4:aR=s
goto K
case 2,3,6,7,8,9,10,20:aQ=s
goto L
default:i=A
goto d
case 11,15,16,17,18,19,21:goto aX
case 12,13,14:goto aZ
}
a1:j=0
goto i
a2:bU= *_i32(a,uint32(c)+24)
bV=Fn15826(m,bU)
a=m.M
B=bV
goto A
a3:aH=128
bX=int32(*_u8(a,uint32(c)+50))
if bX&aH!=0{goto a4
}
aI=64
a5:aJ=aI
goto ap
ao:aG= *_i32(a,uint32(L)+32)
if aG!=0{L=aG
goto an
}
goto a3
a4:aI=aH
goto a5
aq:j=0
goto i
aW:b2=int32(*_u16(a,uint32(c)+50))
aQ=b2
goto L
ad:base.Wasm_trap_unreachable()
for{}
c:l=k
goto h
B:k=1
goto c
M:cl=a8|64
*_u16(a,uint32(d)+50)=uint16(cl)
goto B
C:ck=int32(*_u16(a,uint32(d)+50))
a8=ck
goto M
N:cj=a7|128
*_u16(a,uint32(d)+50)=uint16(cj)
l=0
goto h
D:switch D{case 0:goto a6
case 1:goto C
default:k=D
goto c
}
a7:a4= *_i32(a,uint32(d)+24)
if a4==0{k=C
goto c
}
R=a4
a8:a5=Fn15826(m,R)
a=m.M
if a5!=1{D=a5
goto D
}
a6= *_i32(a,uint32(R)+32)
if a6!=0{R=a6
goto a8
}
goto C
a9:cg=int32(*_u16(a,uint32(d)+48))
if cg==65516{goto B
}
ch=65516
*_u16(a,uint32(d)+48)=uint16(ch)
a1= *_i32(a,uint32(d)+24)
if a1==0{k=C
goto c
}
Q=a1
ba:a2=Fn15826(m,Q)
a=m.M
if a2!=1{D=a2
goto D
}
a3= *_i32(a,uint32(Q)+32)
if a3!=0{Q=a3
goto ba
}
goto C
ae:if t&64!=0{goto B
}
if t&128!=0{goto bb
}
switch aU+1{case 0:goto bc
case 1,4:a8=t
goto M
case 2,3,6,7,8,9,10,20:a7=t
goto N
default:k=C
goto c
case 11,15,16,17,18,19,21:goto a7
case 12,13,14:goto a9
}
bb:l=0
goto h
bc:ca= *_i32(a,uint32(d)+24)
cb=Fn15826(m,ca)
a=m.M
D=cb
goto D
bd:aY=128
cd=int32(*_u8(a,uint32(d)+50))
if cd&aY!=0{goto be
}
aZ=64
bf:a0=aZ
goto ah
ag:aX= *_i32(a,uint32(P)+32)
if aX!=0{P=aX
goto af
}
goto bd
be:aZ=aY
goto bf
ai:l=0
goto h
a6:ci=int32(*_u16(a,uint32(d)+50))
a7=ci
goto N
aa:cn=int32(*_u16(a,uint32(l0)+50))
ba=cn
goto F
}
func Fn16324(m*base.Module,l0 int32)int32{a:=m.M
var b,n,o,p,q,r,s,t,u,v,w,x,y,z,A,B int32
var C,D,E,F,g,c,h,i,e,G,H,I,f,j,k,l int32
var J,K,L,N,O,P,Q,R,S,T,U,d int32
b=0
if l0==b{d=b
goto b
}
n= *_i32(a,uint32(l0))
if n!=0{d=b
goto b
}
Fn16313(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+648)
Fn18829(m,p,9134262,3887)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+656)
Fn19451(m,r,10555)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+692)
Fn18829(m,t,9134262,3889)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+700)
w= *_i32(a,uint32(l0)+704)
Fn18831(m,v,w,9134262,3890)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+724)
Fn18829(m,y,9134262,3891)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+728)
Fn18829(m,A,9134262,3892)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+744)
Fn18829(m,C,9134262,3893)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+932)
Fn18570(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g= *_i32(a,uint32(l0)+640)
if g!=0{goto c
}
d:k=0
*_i32(a,uint32(l0)+640)=k
l= *_i32(a,uint32(l0)+612)
if l!=0{goto e
}
f:Fn16315(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+908)
Fn18829(m,L,9134262,3914)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+916)
Fn18829(m,O,9134262,3915)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+224)
base.MemoryFill(m,l0+224,int32(0),int32(716))
*_i32(a,uint32(l0)+224)=Q&24576
R=Fn16437(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{d=k
goto b
}
*_i32(a,uint32(l0)+36)=769
T= *_i32(a,uint32(l0)+2216)
Fn18829(m,T,9134262,3931)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i64(a,uint32(l0)+2216)=0
d=1
b:return d
a:return 0
c:c=l0+616
h=b
i=g
g:e= *_i32(a,uint32(c))
if e!=0{goto h
}
f=i
i:j=h+1
if uint32(j)<uint32(f){c=c+4
h=j
i=f
goto g
}
goto d
h:G= *_i32(a,uint32(l0)+612)
if e==G{goto j
}
k:Fn18570(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c))=0
I= *_i32(a,uint32(l0)+640)
f=I
goto i
j: *_i32(a,uint32(l0)+612)=0
goto k
e:Fn18570(m,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+612)=0
goto f
}
func Fn16537(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,z,b,e,A,q,r,B,f,s,C,D,E,F,G,H int32
var I,J,K,t,i,j,u,v,k,w,L,l,n,g,h,N int32
var x,y,o,p,d,O int32
c=0
z=m.G0
b=z-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=c
e=Fn18840(m,l1,9130459,674)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if e==0{d=c
goto a
}
q=44
r=Fn37989(m,e,q)
a=m.M
B=int32(*_u8(a,uint32(r)))
if B==q{goto j
}
f=0
k:if f!=0{goto l
}
H=Fn18846(m,e,b+4,b+12)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H==0{d=c
goto a
}
J= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=J
m:K= *_i32(a,uint32(l0)+12)
if K!=0{goto n
}
w=0
o:L= *_i32(a,uint32(l0)+16)
if L==0{d=w
goto a
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(b)+8)
g=0
h= *_i32(a,uint32(l0)+16)
if h==g{o=g
goto c
}
N= *_i32(a,uint32(h))
if N!=0{o=g
goto c
}
if l==1{x=g
goto d
}
if uint32(l)<=16384{x=l
goto d
}
p=0
e:d=p
a:Fn18829(m,e,9130459,719)
a=m.M
O=m.ExcPending
if O==0{m.G0=b+16
return d
}
b:return 0
j:f=r
goto k
l:s=0
*_u8(a,uint32(f))=uint8(s)
C=int32(*_u8(a,uint32(f)+1))
if C==s{d=c
goto a
}
D=Fn18846(m,f+1,b+4,b+8)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D==0{d=c
goto a
}
F=Fn18846(m,e,b+4,b+12)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F!=0{goto m
}
d=c
goto a
n:t= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(b)+12)
if j==1{u=c
goto f
}
if uint32(j)<=16384{u=j
goto f
}
k=0
g:w=k
goto o
f: *_i32(a,uint32(t)+628)=u
if i==1{v=c
goto h
}
if uint32(i)<=16384{v=i
goto h
}
k=0
goto g
h: *_i32(a,uint32(t)+632)=v
k=1
goto g
c:p=o
goto e
d: *_i32(a,uint32(h)+2788)=x
if n==1{y=g
goto i
}
if uint32(n)<=16384{y=n
goto i
}
p=0
goto e
i: *_i32(a,uint32(h)+2792)=y
o=1
goto c
}
func Fn18963(m*base.Module,l0 int32){a:=m.M
var i,j,k,l,e,n,f,o,p,q,b,r,s,t,g,u int32
var v,c,w,x,y,h,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,d,O,P,Q,R,S,T,U,V,W,X,Y int32
_=x
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
if l0==0{goto c
}
l= *_i32(a,uint32(l0)+8)
e=l-1
*_i32(a,uint32(l0)+8)=e
if e==0{goto f
}
W=int32(*_u8(a,uint32(l0)+104))
if W&1==0{goto c
}
Fn18953(m,l0,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c:Y=m.G0
m.G0=Y+32
return
e:base.Wasm_trap_unreachable()
for{}
f:n=int32(*_u8(a,uint32(l0)))
if n&1!=0{goto g
}
h:Fn18822(m,l0,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+28)
Fn17629(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+20)
Fn18829(m,J,9131519,780)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+24)
Fn18829(m,L,9131519,781)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d= *_i32(a,uint32(l0)+36)
if d!=0{goto i
}
j:Fn19451(m,d,11658)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l0)+96)
Fn19031(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0)+4)
Fn19031(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0)+12)
Fn19031(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn18829(m,l0,9131519,787)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto c
g:f= *_i32(a,uint32(l0)+56)
if f==0{goto d
}
o=int32(*_u8(a,uint32(l0)+104))
if o&1!=0{goto d
}
p= *_i32(a,uint32(l0)+108)
m.T0[f].(func(*base.Module,int32))(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d:b= *_i32(a,uint32(l0)+52)
if b!=0{goto k
}
l:C= *_i32(a,uint32(l0)+88)
Fn18829(m,C,9131519,765)
a=m.M
D=m.ExcPending
if D==0{*_i64(a,uint32(l0)+88)=0
E=int32(*_u8(a,uint32(l0)))
F=E&254
*_u8(a,uint32(l0))=uint8(F)
goto h
}
a:return
k:r=Fn19032(m,28160892,11285)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[117]))
if t==0{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[118]))
if g!=0{goto m
}
b:A= *_i32(a,uint32(l0)+52)
Fn18829(m,A,9131519,760)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+52)=0
goto l
m:u= *_i32(a,uint32(g))
if base.B2i32(u==1)==0{goto b
}
v= *_i32(a,uint32(b))
if v!=0{goto n
}
o:goto b
n:c=b
p:w= *(*int32)(unsafe.Add(a,_consts[119]))
x=Fn18715(m,w,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=c+8
z= *_i32(a,uint32(h))
if z!=0{c=h
goto p
}
goto o
i: *_i32(a,uint32(d)+24)=11657
goto j
}
func Fn19359(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,t,g,u,v,w,b,x,y,h,z,i,j,A int32
var B,d,C,D,E,k,l,F,G,e,H,I,J,n,K,L int32
var N,f,O,P,Q,c,R,o,p,S,T,U,V,W int32
q= *_i32(a,uint32(l1))
if q!=0{goto f
}
g:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9132351,138,8429359)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
Fn17930(m,3,107,g,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
h:v= *_i32(a,uint32(l1)+20)
if v== -1{goto i
}
w= *_i32(a,uint32(l1))
if w!=0{goto j
}
k:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9132351,96,8896035)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=0
Fn17930(m,3,107,h,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=0
b:R= *_i32(a,uint32(l1)+20)
if R==32{goto l
}
m:if c!=0{goto e
}
return 0
f:r= *_i32(a,uint32(l1)+4)
if r!=0{goto h
}
goto g
a:return 0
e:o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(l1)+28)
if p!=0{goto n
}
U= *_i32(a,uint32(l1)+12)
V=Fn17359(m,l0,l0,o,U,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return V
i: *_i32(a,uint32(l1)+20)=0
goto e
o:i= *_i32(a,uint32(l1)+20)
if i== -1{goto p
}
j=i+1
*_i32(a,uint32(l1)+20)=j
if j!=32{goto c
}
A= *_i32(a,uint32(l1)+8)
if A==0{goto c
}
B=int32(*_u8(a,uint32(l1)+24))
if B&2!=0{goto c
}
d=0
C=Fn19358(m,l1,d,d,l2,d,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto d
}
c=d
goto b
j:b= *_i32(a,uint32(l1)+4)
if b!=0{goto o
}
goto k
d:c=1
goto b
c:E=int32(*_u8(a,uint32(l1)+24))
if E&1!=0{goto d
}
k= *_i32(a,uint32(l1)+28)
if k!=0{goto q
}
n=0
K= *_i32(a,uint32(l1)+12)
L=Fn17359(m,b,b,b,K,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{c=n
goto b
}
f= *_i32(a,uint32(l1))
O= *_i32(a,uint32(l1)+12)
P=Fn17359(m,f,f,f,O,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{c=n
goto b
}
goto d
p: *_i32(a,uint32(l1)+20)=1
goto c
q:l=0
F=Fn17367(m,b,b,b,k,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{c=l
goto b
}
e= *_i32(a,uint32(l1))
H= *_i32(a,uint32(l1)+28)
I=Fn17367(m,e,e,e,H,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto d
}
c=l
goto b
l: *_i32(a,uint32(l1)+20)=0
goto m
n:S=Fn17366(m,l0,l0,o,p,l2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return S
}
func Fn19461(m*base.Module,l0 int32)int32{a:=m.M
var E,F,G,c,h,i,H,n,j,I,J,K,L,N,O,P int32
var Q,R,S,T,U,V,o,p,q,b,g,r,k,W,s,t int32
var u,v,w,x,X,l,y,z,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,d,A,al,B,am,an,ao,e,C,D,ap int32
var f int32
E=m.G0
F=m.G4
if E-F<65536{goto i
}
G=m.G0
c=G-16
m.G0=c
*_i32(a,uint32(l0)+28)=1
h=l0+40
c:i= *_i32(a,uint32(l0)+36)
if i==0{goto d
}
if i==0{goto j
}
H= *_i32(a,uint32(i))
n=H
k:j= *_i32(a,uint32(l0)+36)
if n==0{goto l
}
if j!=0{b=j
goto m
}
d:J= *_i32(a,uint32(l0)+4)
if J!=0{goto n
}
o:R= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(S)+28)
U=m.T0[T].(func(*base.Module,int32)int32)(m,R)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
o=U
p:p=0
if o!=0{f=p
goto b
}
q= *_i32(a,uint32(l0)+36)
if q==0{goto q
}
b=q
m:g=0
if b==g{l=g
goto e
}
r= *_i32(a,uint32(b))
if r==0{l=g
goto e
}
k= *_i32(a,uint32(b)+4)
W= *_i32(a,uint32(k))
s=1
t=r-s
if t!=0{goto r
}
w=s
x=g
s: *_i32(a,uint32(b))=x
X= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=w|base.B2i32(X!=0)
l=W
e:d=l
f:A= *_i32(a,uint32(l0)+12)
if A==0{goto g
}
if d==0{goto g
}
al= *_i32(a,uint32(l0)+16)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,d,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if B==0{goto c
}
Fn18938(m,h)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
e=B
t:C= *_i32(a,uint32(l0)+20)
if C==0{f=e
goto b
}
D= *_i32(a,uint32(e))
if uint32(D)<2{f=e
goto b
}
if C==D{f=e
goto b
}
Fn19459(m,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto c
i:base.Wasm_trap_unreachable()
for{}
u:m.G0=c+16
return f
b:goto u
q:y= *_i32(a,uint32(l0)+4)
if y==0{goto h
}
z=0
*_i32(a,uint32(l0)+32)=z
*_i32(a,uint32(c)+12)=l0
*_i32(a,uint32(c)+8)=z
Y= *_i32(a,uint32(l0)+8)
Z= *_i32(a,uint32(y)+80)
aa=m.T0[Z].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,Y,11919,c+8,11249,h)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto v
}
ac= *_i32(a,uint32(l0)+4)
if ac==0{goto h
}
ad= *_i32(a,uint32(c)+8)
d=ad
goto f
j:n= -1
goto k
l:Fn19439(m,j)
a=m.M
I=m.ExcPending
if I==0{*_i32(a,uint32(l0)+36)=0
goto d
}
a:return 0
n:K= *_i32(a,uint32(l0)+8)
L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L)+84)
O=m.T0[N].(func(*base.Module,int32)int32)(m,K)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+4)
if Q!=0{o=O
goto p
}
goto o
r:u=t<<2
if u!=0{goto w
}
x:v= *_i32(a,uint32(b))
w=base.B2i32(v<3)
x=v-1
goto s
w:base.MemoryCopy(m,k,k+4,u)
goto x
h:ae= *_i32(a,uint32(l0)+8)
af= *_i32(a,uint32(l0)+44)
ag= *_i32(a,uint32(l0)+48)
ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+24)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,ae,af,ag)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d=aj
goto f
v: *_i32(a,uint32(l0)+32)=1
f=p
goto b
g:Fn18938(m,h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if d!=0{e=d
goto t
}
f=0
goto b
}
func Fn19567(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,b,f,g,c,t,u,v,h,w,x,y,i,j,z,A int32
var B,C,D,k,E,F,l,G,n,H,I,J,o,K,p,d int32
var L,N,O,q,P,Q,R,S,T,U,r,V,W,e int32
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
f= *_i32(a,uint32(l1))
if f!=0{goto d
}
e:l= *_i32(a,uint32(l1)+4)
if l!=0{goto f
}
g:p= *_i32(a,uint32(l1)+8)
if p!=0{goto h
}
i:U= *_i32(a,uint32(b)+12)
e=U
c:m.G0=b+16
return e
b:r=0
if l2!=0{e=r
goto c
}
V= *_i32(a,uint32(b)+12)
Fn19451(m,V,11122)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=r
goto c
d:g=0
c=Fn19750(m,g,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c==0{goto j
}
x= *_i32(a,uint32(l1)+4)
if x!=0{goto k
}
y= *_i32(a,uint32(l1)+8)
if y!=0{goto l
}
i=0
m:j=i
n:z=Fn19780(m,j,c,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto o
}
Fn18829(m,c,9132691,58)
a=m.M
F=m.ExcPending
if F==0{goto e
}
a:return 0
j:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9132691,49,9313097)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
Fn17930(m,34,524301,h,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=g
goto c
k:j=9016520
goto n
l:i=9016520
goto m
o:Fn18829(m,c,9132691,54)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9132691,55,9313097)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k=0
Fn17930(m,34,524299,k,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
f:G= *_i32(a,uint32(b)+12)
n=Fn19739(m,0,l,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if n!=0{*_i32(a,uint32(b)+12)=n
goto g
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9132691,63,9313097)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
o=0
Fn17930(m,34,524299,o,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
h:d=Fn19785(m,0,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if d==0{goto p
}
Q=Fn19780(m,8804147,d,b+12)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto q
}
Fn18829(m,d,9132691,79)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto i
p:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9132691,72,9313097)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
q=0
Fn17930(m,34,524301,q,q)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
q:Fn18829(m,d,9132691,76)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
goto b
}
func Fn19655(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,l,n,o,e,p,q,c,r,s,t,u,v int32
var w,f,g,h,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,d int32
_=v
i=m.G0
b=i-208
m.G0=b
j= *_i32(a,uint32(l0))
if j!=0{goto c
}
k= *_i32(a,uint32(l0)+8)
if k!=0{goto c
}
l= *_i32(a,uint32(l0)+4)
if l==0{goto b
}
c: *_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=l2
n=Fn17237(m,l1,9791290,b- -64)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n<=0{goto b
}
e= *_i32(a,uint32(l0))
if e!=0{goto f
}
g:z= *_i32(a,uint32(l0)+8)
if z!=0{goto h
}
d:H= *_i32(a,uint32(l0)+4)
if H==0{d=1
goto e
}
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l2
I=Fn17237(m,l1,9613489,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I<=0{goto b
}
K= *_i32(a,uint32(l0)+4)
L=Fn19520(m,l1,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L<=0{goto b
}
O=Fn17237(m,l1,9843598,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O<=0{goto b
}
d=1
e:m.G0=b+208
return d
b:d=0
goto e
a:return 0
f:p=Fn19065(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=Fn19058(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=l2
s=Fn17237(m,l1,9614404,b+48)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<=0{goto b
}
u= *_i32(a,uint32(l0))
v=Fn19064(m,b+80,128,u,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c!=0{goto i
}
f=9844351
j: *_i32(a,uint32(b)+44)=f
if c!=0{goto k
}
g=9844351
l: *_i32(a,uint32(b)+36)=g
if c!=0{goto m
}
h=9844351
n: *_i32(a,uint32(b)+32)=h
*_i32(a,uint32(b)+40)=b+80
x=Fn17237(m,l1,9732694,b+32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<=0{goto b
}
goto g
i:f=9560404
goto j
k:g=9560758
goto l
m:h=c
goto n
h: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l2
A=Fn17237(m,l1,9612312,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<=0{goto b
}
C= *_i32(a,uint32(l0)+8)
D=Fn19520(m,l1,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D<=0{goto b
}
F=Fn17237(m,l1,9843598,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<=0{goto b
}
goto d
goto d
}
func Fn19748(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,y,c,z,k,A,l,n,e,f,B,C,D,b,o,E int32
var g,F,G,H,p,I,J,K,L,N,O,P,Q,R,S,q int32
var T,U,r,h,i,V,W,X,Y,Z,aa,s,ab,ac,t,ad int32
var ae,u,v,af,w,x,ag,ah,d int32
j=0
y=m.G0
c=y-48
m.G0=c
if l1==j{goto g
}
if l1==0{goto h
}
z= *_i32(a,uint32(l1))
k=z
i:if k==0{goto j
}
if l1==0{goto k
}
A= *_i32(a,uint32(l1))
l=A
l:if l<=0{d=1
goto b
}
n=l3+4
e=j
m:f=0
if l1==f{b=f
goto c
}
if e<0{b=f
goto c
}
B= *_i32(a,uint32(l1))
if B<=e{b=f
goto c
}
C= *_i32(a,uint32(l1)+4)
D= *_i32(a,uint32(C+e<<2))
b=D
c:o=Fn19815(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=Fn19065(m,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if l3==0{goto e
}
*_i32(a,uint32(c)+36)=9844351
*_i32(a,uint32(c)+32)=l3
G=Fn17237(m,l2,8605332,c+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if 0<G{goto e
}
d=0
b:m.G0=c+48
return d
f:ag=Fn17237(m,l2,x,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d=base.B2i32(0<ag)
goto b
g:x=9777806
goto f
h:k= -1
goto i
j:x=9777786
goto f
k:l= -1
goto l
n:d=u
goto b
a:return 0
e:if g==0{goto o
}
N=Fn19058(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(c)+16)=N
P=Fn17237(m,l2,9792234,c+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if!(0<P){d=0
goto b
}
p:if b==0{goto q
}
R= *_i32(a,uint32(b)+4)
S=Fn19452(m,R)
a=m.M
q=S
r:if q!=0{goto s
}
*_i32(a,uint32(c)+4)=9844351
*_i32(a,uint32(c))=n
ad=Fn17237(m,l2,9777770,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if 0<ad{goto d
}
d=0
goto b
o:p=0
I=Fn17011(m,l2,o)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I<=0{d=p
goto b
}
K=Fn17213(m,l2,9792998)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<=0{d=p
goto b
}
goto p
d:u=1
v=e+u
if l1==0{goto t
}
af= *_i32(a,uint32(l1))
w=af
u:if v<w{e=v
goto m
}
goto n
q:q=0
goto r
s:if b==0{goto v
}
T= *_i32(a,uint32(b)+4)
U=Fn19452(m,T)
a=m.M
r=U
w:if r<=0{goto d
}
h=0
i=h
x:V=Fn19816(m,b,i)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn19962(m,l2,g,V,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X<=0{d=h
goto b
}
Z=Fn17213(m,l2,9843598)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z<=0{d=h
goto b
}
s=i+1
if b==0{goto y
}
ab= *_i32(a,uint32(b)+4)
ac=Fn19452(m,ab)
a=m.M
t=ac
z:if s<t{i=s
goto x
}
goto d
v:r=0
goto w
y:t=0
goto z
t:w= -1
goto u
}
func Fn20655(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,J,b,K,c,j,r,s,d,L,k,e,t,u,v,w int32
var f,l,g,x,h,i,y,z,n,A,B,C,D,o,E,F int32
var G,p,H,I int32
q=0
J=m.G0
b=J-16
K= *_i32(a,uint32(l1)+8)
c=q
j=K
a:if uint32(j)<9{I=q
goto b
}
r=9
s=j-r
*_i32(a,uint32(l1)+8)=s
d= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=d+r
L=int32(*_u8(a,uint32(d)+8))
k= *_i32(a,uint32(d)+4)
e=131072
t= *_i32(a,uint32(d))
u=262143
v=t&u
w=e-v
f=31
l=w>>(uint(f)%32)
*_i32(a,uint32(b)+12)=l
g= -1
x=l^g
*_i32(a,uint32(b)+12)=x
h=l0+c
i=8511489
*_i32(a,uint32(h))=x&w|l&(i-v)
y=k<<14&245760|int32(uint32(t)>>18)
z=e-y
n=z>>(uint(f)%32)
*_i32(a,uint32(b)+12)=n
A=n^g
*_i32(a,uint32(b)+12)=A
B=4
*_i32(a,uint32(h+B))=A&z|n&(i-y)
C=int32(uint32(k)>>(uint(B)%32))&u
D=e-C
o=D>>(uint(f)%32)
*_i32(a,uint32(b)+12)=o
E=o^g
*_i32(a,uint32(b)+12)=E
*_i32(a,uint32(h+8))=E&D|o&(i-C)
F=L<<10|int32(uint32(k)>>22)
G=e-F
p=G>>(uint(f)%32)
*_i32(a,uint32(b)+12)=p
H=p^g
*_i32(a,uint32(b)+12)=H
*_i32(a,uint32(h+12))=H&G|p&(i-F)
if uint32(c)<1008{c=c+16
j=s
goto a
}
I=1
b:return I
}
func Fn21565(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,h,d,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T int32
var U,c,e int64
f= *_i32(a,uint32(l0))
b=Fn18827(m,60,9130889,132)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
c:return 0
a:return 0
d: *_i32(a,uint32(b)+56)=1
*_i32(a,uint32(b)+12)=32
*_i32(a,uint32(b))=f
*_i64(a,uint32(b)+48)=1
h= *_i32(a,uint32(l0)+8)
d=Fn18460(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+8)=d
if d==0{goto b
}
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+20)
l=Fn20074(m,j,k,b+16,b+20)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
o= *_i32(a,uint32(l0)+24)
p= *_i32(a,uint32(l0)+28)
q=Fn20074(m,o,p,b+24,b+28)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
s= *_i32(a,uint32(l0)+32)
t= *_i32(a,uint32(l0)+36)
u=Fn20074(m,s,t,b+32,b+36)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto b
}
w= *_i32(a,uint32(l0)+40)
x= *_i32(a,uint32(l0)+44)
y=Fn20074(m,w,x,b+40,b+44)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{A= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=A
B= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=B
C= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b)+48)=C
U= *_i64(a,uint32(l0)+52)
*_i64(a,uint32(b)+52)=U
return b
}
b:D= *_i32(a,uint32(b))
E= *_i32(a,uint32(b)+8)
Fn18459(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+32)
H= *_i32(a,uint32(b)+36)
Fn18831(m,G,H,9130889,158)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+24)
K= *_i32(a,uint32(b)+28)
Fn18831(m,J,K,9130889,159)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+16)
O= *_i32(a,uint32(b)+20)
Fn18831(m,N,O,9130889,160)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+40)
R= *_i32(a,uint32(b)+44)
Fn18831(m,Q,R,9130889,161)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=0
*_i64(a,uint32(b)+12)=c
*_i64(a,uint32(b)+36)=c
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+4)=c
e=4294967296
*_i64(a,uint32(b)+44)=e
*_i32(a,uint32(b))=D
*_i64(a,uint32(b)+52)=e
*_i32(a,uint32(b)+12)=32
Fn18829(m,b,9130889,148)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
goto c
}
func Fn22012(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,v,w,b,x,c,y,l,f,z,d,A,g,h int32
var i,n,B,C,D,E,F,G,H,I,J,e,j,K,o,L int32
var N,O,P,Q,p,R,S,T,U,V,W,X,k,Y,q,Z int32
var aa,ab,r,ac int32
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
m.G0=u-32
v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l0)+8)
b=Fn20895(m,v,w,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b!=0{goto g
}
h:r=0
i:ac=m.G0
m.G0=ac+32
return r
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:c=Fn20890(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if c==0{goto d
}
l= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+108)
z=m.G0
d=z-32
m.G0=d
A= *_i32(a,uint32(b)+144)
g= *_i32(a,uint32(A)+12)
h=g<<1
i=b+h
n=l0+12
if n==0{goto e
}
if f==0{goto e
}
if f!=g*3{goto b
}
if f==0{goto c
}
base.MemoryCopy(m,b,n,f)
c:F= *_i32(a,uint32(c))
G= *_i32(a,uint32(F)+152)
H= *_i32(a,uint32(G))
I=m.T0[H].(func(*base.Module,int32,int32,int32)int32)(m,c,i,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto b
}
e= *_i32(a,uint32(c))
j= *_i32(a,uint32(e)+144)
K= *_i32(a,uint32(j)+12)
o= *_i32(a,uint32(e)+148)
L= *_i32(a,uint32(o)+36)
m.T0[L].(func(*base.Module,int32))(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(j)+20)
P= *_i32(a,uint32(o))
m.T0[P].(func(*base.Module,int32,int32))(m,d,O-1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
p=1
R= *_i32(a,uint32(j)+24)
S= *_i32(a,uint32(e)+144)
T= *_i32(a,uint32(S)+12)
U= *_i32(a,uint32(b)+144)
V= *_i32(a,uint32(U)+12)
W=Fn20893(m,c,e,0,R,e+T<<(uint(p)%32),d,b+V*3,K)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto b
}
*_i32(a,uint32(b)+140)=1
*_i32(a,uint32(b)+128)=i
q=p
j:m.G0=d+32
if q==0{goto d
}
Fn20891(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
r=b
goto i
d:Fn20891(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn20896(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto h
b:k=0
*_i32(a,uint32(b)+140)=k
*_i32(a,uint32(b)+128)=k
Fn18832(m,b,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
q=k
goto j
e:B=Fn19278(m,l,b,h,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<=0{goto b
}
D=Fn19282(m,l,i,g,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D<=0{goto b
}
goto c
goto c
}
func Fn22161(m*base.Module,l0 int32)int32{a:=m.M
var b,d,i,l,g,e,n,o,p,q,j,r,s,t,u,v int32
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,h,f,Y,Z,aa int32
var ab,k,ac,c,ad int32
b=0
d= *_i32(a,uint32(l0)+140)
i= *_i32(a,uint32(l0))
if i==b{goto b
}
l= *_i32(a,uint32(i))
if l!=1{return 0
}
b:g=b
c:e=d+g
n=int32(*_u8(a,uint32(e+28)))
if n!=0{c=b
goto a
}
o=int32(*_u8(a,uint32(e+29)))
if o!=0{c=b
goto a
}
p=int32(*_u8(a,uint32(e+30)))
if p!=0{c=b
goto a
}
q=int32(*_u8(a,uint32(e+31)))
if q!=0{c=b
goto a
}
j=g+4
if j!=32{g=j
goto c
}
r=int32(*_u8(a,uint32(d)+60))
if r!=0{c=b
goto a
}
s=int32(*_u8(a,uint32(d)+61))
if s!=0{c=b
goto a
}
t=int32(*_u8(a,uint32(d)+62))
if t!=0{c=b
goto a
}
u=int32(*_u8(a,uint32(d)+63))
if u!=0{c=b
goto a
}
v=int32(*_u8(a,uint32(d)+64))
if v!=0{c=b
goto a
}
w=int32(*_u8(a,uint32(d)+65))
if w!=0{c=b
goto a
}
x=int32(*_u8(a,uint32(d)+66))
if x!=0{c=b
goto a
}
y=int32(*_u8(a,uint32(d)+67))
if y!=0{c=b
goto a
}
z=int32(*_u8(a,uint32(d)+68))
if z!=0{c=b
goto a
}
A=int32(*_u8(a,uint32(d)+69))
if A!=0{c=b
goto a
}
B=int32(*_u8(a,uint32(d)+70))
if B!=0{c=b
goto a
}
C=int32(*_u8(a,uint32(d)+71))
if C!=0{c=b
goto a
}
D=int32(*_u8(a,uint32(d)+72))
if D!=0{c=b
goto a
}
E=int32(*_u8(a,uint32(d)+73))
if E!=0{c=b
goto a
}
F=int32(*_u8(a,uint32(d)+74))
if F!=0{c=b
goto a
}
G=int32(*_u8(a,uint32(d)+75))
if G!=0{c=b
goto a
}
H=int32(*_u8(a,uint32(d)+76))
if H!=0{c=b
goto a
}
I=int32(*_u8(a,uint32(d)+77))
if I!=0{c=b
goto a
}
J=int32(*_u8(a,uint32(d)+78))
if J!=0{c=b
goto a
}
K=int32(*_u8(a,uint32(d)+79))
if K!=0{c=b
goto a
}
L=int32(*_u8(a,uint32(d)+80))
if L!=0{c=b
goto a
}
N=int32(*_u8(a,uint32(d)+81))
if N!=0{c=b
goto a
}
O=int32(*_u8(a,uint32(d)+82))
if O!=0{c=b
goto a
}
P=int32(*_u8(a,uint32(d)+83))
if P!=0{c=b
goto a
}
Q=int32(*_u8(a,uint32(d)+84))
if Q!=0{c=b
goto a
}
R=int32(*_u8(a,uint32(d)+85))
if R!=0{c=b
goto a
}
S=int32(*_u8(a,uint32(d)+86))
if S!=0{c=b
goto a
}
T=int32(*_u8(a,uint32(d)+87))
if T!=0{c=b
goto a
}
U=int32(*_u8(a,uint32(d)+88))
if U!=0{c=b
goto a
}
V=int32(*_u8(a,uint32(d)+89))
if V!=0{c=b
goto a
}
W=int32(*_u8(a,uint32(d)+90))
if W!=0{c=b
goto a
}
X=int32(*_u8(a,uint32(d)+91))
if X!=0{c=b
goto a
}
h=0
d:f=d+h
Y=int32(*_u8(a,uint32(f+96)))
if Y!=0{c=b
goto a
}
Z=int32(*_u8(a,uint32(f+97)))
if Z!=0{c=b
goto a
}
aa=int32(*_u8(a,uint32(f+98)))
if aa!=0{c=b
goto a
}
ab=int32(*_u8(a,uint32(f+99)))
if ab!=0{c=b
goto a
}
k=h+4
if k!=48{h=k
goto d
}
ac= *_i32(a,uint32(d)+92)
c=base.B2i32(ac==0)
a:ad= *_i32(a,uint32(l0))
if ad==0{}
e:return c
goto e
}
func Fn22892(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,q,b,r,s,c,t,u,v,w,x,y,z,A,B int32
var g,C,d,D,E,h,F,G,H,I,J,K,L,N,O,P int32
var Q,e,i,j,k,l,R,S,T,U,f int32
var n,V,W,X int64
_,_,_=w,D,H
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
b=q-80
m.G0=b
if l1!=0{goto e
}
f:r=Fn14000(m)
a=m.M
*(*int32)(unsafe.Add(a,_consts[120]))=r
b:s= *(*int32)(unsafe.Add(a,_consts[121]))
c=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,8773550,67108864,420)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c<0{goto g
}
if 2<uint32(c){goto h
}
v= *(*int32)(unsafe.Add(a,_consts[122]))
w=m.T0[v].(func(*base.Module,int32)int32)(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+68)=c
*_i32(a,uint32(b)+64)=8773550
Fn22847(m,28,9097449,b- -64)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[121]))
A=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,8793292,67108864,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if 0<=A{goto b
}
i:g=b+72
C=m.G0
d=C-16
m.G0=d
*_i64(a,uint32(d)+8)=0
n=1000000000
D=Fn37745(m,0,n,d+8)
a=m.M
V= *_i64(a,uint32(d)+8)
W=base.I64_div_u_s(V,n)
if g!=0{goto j
}
k:m.G0=d+16
X= *_i64(a,uint32(b)+72)
*_i64(a,uint32(l2))=X
E= *(*int32)(unsafe.Add(a,_consts[120]))
*_i32(a,uint32(l2)+8)=E
f=12
c:m.G0=b+80
return f
d:base.Wasm_trap_unreachable()
for{}
e:base.MemoryFill(m,l2,int32(0),l1)
goto f
h: *_i32(a,uint32(b)+48)=0
h= *(*int32)(unsafe.Add(a,_consts[123]))
F=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,c,1,b+48)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+32)=F|1
H=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,c,2,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
l:J= *(*int32)(unsafe.Add(a,_consts[124]))
K=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,c,l2,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<0{goto m
}
n:O= *(*int32)(unsafe.Add(a,_consts[122]))
P=m.T0[O].(func(*base.Module,int32)int32)(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{f=l1
goto c
}
e= *(*int32)(unsafe.Add(a,_consts[16]))
i= *(*int32)(unsafe.Add(a,_consts[17]))
if i==0{goto o
}
k=i
p:if uint32(e)<=76{goto q
}
l=0
r:R=int32(*_u16(a,uint32(l<<1)+uint32(_consts[18])))
S= *_i32(a,uint32(k)+20)
T=Fn37851(m,R+26781896,S)
a=m.M
*_i32(a,uint32(b+16))=T
*_i32(a,uint32(b)+12)=9844351
*_i32(a,uint32(b)+8)=8903133
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=47327
Fn22847(m,4106,8633691,b)
a=m.M
U=m.ExcPending
if U==0{f=l1
goto c
}
a:return 0
g:u= *(*int32)(unsafe.Add(a,_consts[16]))
if u==27{goto b
}
goto i
j: *_i64(a,uint32(g))=W
goto k
m:N= *(*int32)(unsafe.Add(a,_consts[16]))
if N==27{goto l
}
goto n
o:j=28255024
*(*int32)(unsafe.Add(a,_consts[17]))=j
k=j
goto p
q:l=e
goto r
}
func Fn23051(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,e,h,f,b,o,p,q,c,r,s,t,u,v,w,x int32
var y,g,z,A,B,C,D,E,F,G,H,I,J,K,L,N int32
var O,P,Q,d,i,j,k int32
var l int64
_,_=K,N
n=m.G0
e=n-16
m.G0=e
h= *_i32(a,uint32(l1)+44)
f=h<<2+8
b= *_i32(a,uint32(l0))
o= *_i32(a,uint32(b)+128)
if o<=h+3{goto f
}
g:l=base.I64_extend_i32_u(f)
c= *_i32(a,uint32(l1)+48)
if c==0{goto h
}
t= *_i32(a,uint32(b)+356)
if uint32(t)<=uint32(c){goto c
}
u= *_i32(a,uint32(b)+348)
if uint32(u)<=uint32(c){goto i
}
v= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(v){goto c
}
w=int32(*_u16(a,uint32(b)+310))
if uint32(f)<=uint32(w){d=c
goto d
}
c:x=Fn22873(m,b,c,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=x
j:if g!=0{d=g
goto d
}
if l2==0{goto b
}
z= *_i32(a,uint32(b)+356)
if uint32(z)<=uint32(l2){goto e
}
A= *_i32(a,uint32(b)+348)
if uint32(A)<=uint32(l2){goto k
}
C= *_i32(a,uint32(b)+352)
if uint32(l2)<uint32(C){goto e
}
D= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l2))=D
*_i32(a,uint32(b)+336)=l2
b:m.G0=e+16
return
f:p= *_i32(a,uint32(l1))
*_i32(a,uint32(e))=p
Fn22913(m,l0,8615596,e)
a=m.M
q=m.ExcPending
if q==0{goto g
}
a:return
d:i= *_i32(a,uint32(l1)+44)
j=i+1
*_i32(a,uint32(l1)+44)=j
k=2
*_i32(a,uint32(d+i<<(uint(k)%32)))=l2
*_i32(a,uint32(d+j<<(uint(k)%32)))=0
*_i32(a,uint32(l1)+48)=d
goto b
h:r=Fn22872(m,b,l)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=r
goto j
i:if 129<=uint32(f){goto c
}
d=c
goto d
e:E= *_i32(a,uint32(b)+528)
if E!=0{goto l
}
G= *(*int32)(unsafe.Add(a,_consts[125]))
if G!=0{goto m
}
n:P= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[P].(func(*base.Module,int32))(m,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
k:B= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l2))=B
*_i32(a,uint32(b)+344)=l2
goto b
l:Fn22852(m,b,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
m:H= *(*int32)(unsafe.Add(a,_consts[127]))
I=m.T0[H].(func(*base.Module,int32)int32)(m,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=28166848
L= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=L-I
N=28166884
O= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=O-1
goto n
}
func Fn23299(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,I,J,K,t,e,i,j,L,u,v,c,f,N,O,P int32
var Q,R,S,w,T,U,V,W,X,Y,k,x,y,z,Z,g int32
var l,A,o,p,B,C,D,q,E,r,d,h,aa,ab,ac,ad int32
var ae,af,F,ag,ah,ai,aj,ak,al,n,am,G,b,H,an int32
s=0
I=m.G0
J=m.G4
if I-J<65536{goto h
}
K=m.G0
m.G0=K-32
t= *_i32(a,uint32(l2)+28)
e=t-l3
if e<=0{goto i
}
if l4<=e{goto j
}
z=Fn23299(m,l0,l1+e,l2,t,l4-e)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if z!=0{b=z
goto a
}
g=e
k:l=0
A= *_i32(a,uint32(l2)+16)
if g==l{r=l
goto c
}
o=l1
p=A+l3
B=g
l:C=int32(*_u8(a,uint32(o)))
D=int32(*_u8(a,uint32(p)))
if C==D{goto m
}
r=C-D
c:if r==0{b=l
goto a
}
d= *_i32(a,uint32(l0)+72)
h= *_i32(a,uint32(d)+20)
aa=int32(*_u8(a,uint32(d)+28))
if aa&4==0{goto d
}
ab= *_i32(a,uint32(h)+28)
ac= *_i32(a,uint32(d)+24)
if uint32(ab)<uint32(ac){goto d
}
ad= *_i32(a,uint32(h)+104)
if ad==0{G=A
goto n
}
ae=Fn22942(m,d)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
n=ae
e:if n!=0{b=n
goto a
}
am= *_i32(a,uint32(l2)+16)
G=am
n:if g!=0{goto o
}
p:b=0
a:H=b
q:an=m.G0
m.G0=an+32
return H
h:base.Wasm_trap_unreachable()
for{}
i:if l4<=0{b=s
goto a
}
i=l1
j=l4
r:L=int32(*_u8(a,uint32(i)))
if L==0{goto s
}
c= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(c)+20)
N=int32(*_u8(a,uint32(c)+28))
if N&4==0{goto f
}
O= *_i32(a,uint32(f)+28)
P= *_i32(a,uint32(c)+24)
if uint32(O)<uint32(P){goto f
}
Q= *_i32(a,uint32(f)+104)
if Q==0{goto t
}
R=Fn22942(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
k=R
g:if k!=0{b=k
goto a
}
t:x=0
if j==x{b=x
goto a
}
y=0
base.MemoryFill(m,i,y,j)
H=y
goto q
s:u=1
v=j-u
if v!=0{i=i+u
j=v
goto r
}
b=s
goto a
f:w= *_i32(a,uint32(f)+44)
if w!=0{b=w
goto a
}
T= *_i32(a,uint32(f)+156)
U= *_i32(a,uint32(f)+168)
if uint32(U)<uint32(T){goto u
}
X=Fn22944(m,c)
a=m.M
Y=m.ExcPending
if Y==0{k=X
goto g
}
b:return 0
u:V=Fn22943(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
k=V
goto g
j:g=l4
goto k
m:q=1
E=B-q
if E!=0{o=o+q
p=p+q
B=E
goto l
}
r=l
goto c
d:F= *_i32(a,uint32(h)+44)
if F!=0{b=F
goto a
}
ag= *_i32(a,uint32(h)+156)
ah= *_i32(a,uint32(h)+168)
if uint32(ah)<uint32(ag){goto v
}
ak=Fn22944(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
n=ak
goto e
v:ai=Fn22943(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
n=ai
goto e
o:base.MemoryCopy(m,l1,l3+G,g)
goto p
}
func Fn23665(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,o,p,q,r,b,e,f,s,t,g,j,u,v,w,k int32
var x,y,z,h,A,B,C,D,c,d,l,E,F,G,i,H int32
n=m.G0
o=m.G4
if n-o<65536{goto f
}
p=m.G0
m.G0=p-32
q=Fn23652(m,l0,l1,l2,l3)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if q!=0{goto g
}
h:G=int32(*_u8(a,uint32(l2)))
i=base.B2i32(G!=122)
d:H=m.G0
m.G0=H+32
return i
f:base.Wasm_trap_unreachable()
for{}
c:return 0
g:b=l1
e=l4
i:f=0
s=int32(*_u8(a,uint32(b)))
switch s-19{case 0,96:goto j
default:c=f
case 30:goto k
case 31:goto l
case 34,35,36,37,38,39,85,86,87,88,89,93:goto m
case 84,90,91,92:h=e
goto e
case 95,154,155,162:d=e
goto a
case 156:goto n
}
b:i=c
goto d
a:l= *_i32(a,uint32(b)+12)
E=Fn23652(m,l0,l,l2,l3)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
if E!=0{b=l
e=d
goto i
}
goto h
j:d=1
goto a
n:if e!=0{c=f
goto b
}
D=int32(*_u8(a,uint32(b)+2))
if D==45{d=1
goto a
}
c=f
goto b
e:A= *_i32(a,uint32(b)+16)
B=Fn23665(m,l0,A,l2,l3,h)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
if B==0{d=h
goto a
}
i=1
goto d
m:h=1
goto e
k:if e!=0{c=f
goto b
}
g=1
j= *_i32(a,uint32(b)+20)
u= *_i32(a,uint32(j)+8)
v=Fn23665(m,l0,u,l2,l3,g)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
if v!=0{c=g
goto b
}
k=1
x= *_i32(a,uint32(j)+24)
y=Fn23665(m,l0,x,l2,l3,k)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if y==0{d=k
goto a
}
c=g
goto b
l:if e==0{goto o
}
t=int32(*_u8(a,uint32(b)+5))
if t&16!=0{c=f
goto b
}
d=1
goto a
o:d=1
goto a
}
func Fn23697(m*base.Module,l0 int32)int32{a:=m.M
var C,ai,aj,ak,g,c,i,al,b,am,p,an,D,t,E,u int32
var ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD int32
var F,aE,v,aF,aG,q,G,H,r,I,w,J,K,L,N,aH int32
var aI,aJ,h,d,j,aK,O,P,Q,s,R,x,S,T,aL,aM int32
var U,V,W,y,z,X,Y,Z,aa,k,l,e,aN,ab,ac,ad int32
var A,B,ae,af,ag,ah,n,o,f,aO int32
C=0
ai=m.G0
aj=m.G4
if ai-aj<65536{goto m
}
ak=m.G0
m.G0=ak-32
if l0==0{goto n
}
g=l0
c=C
i=C
g:al=int32(*_u8(a,uint32(g)))
switch al-36{case 0,103,132,134,141,142:goto o
default:case 76:goto p
case 78,137,143:goto q
case 82:goto r
case 86:n=c
o=i
goto c
case 119:goto s
case 121,133,136:goto t
case 122:goto u
}
n=c
o=1
c:f=n|o
a:aO=m.G0
m.G0=aO+32
return f
m:base.Wasm_trap_unreachable()
for{}
n:f=0
goto a
t:f=c|7
goto a
p:f=c|6
goto a
s:f=c|4
goto a
r:f=c|2
goto a
q:ah= *_i32(a,uint32(g)+12)
if ah!=0{g=ah
goto g
}
n=c
o=i
goto c
u:r= *_i32(a,uint32(g)+20)
I= *_i32(a,uint32(r))
if 2<=I{goto v
}
A=i
B=I
w:if B&1==0{n=c
o=A
goto c
}
ae=c|A
af=0
ag= *_i32(a,uint32(r+B<<4-8))
if ag!=0{g=ag
c=ae
i=af
goto g
}
n=ae
o=af
goto c
o:b=g
d:am=int32(*_u8(a,uint32(b)))
p=am
x:switch p-139{case 0:goto y
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto f
case 29:goto z
case 31:goto A
case 33:goto B
case 38:goto h
case 39:goto C
default:}
if p==36{goto D
}
f:aC=int32(*_u16(a,uint32(b)+5))
if aC&1056!=0{goto E
}
if p==176{goto F
}
G:aE=int32(*_u8(a,uint32(b)+1))
v=aE
i:q=base.I32_extend8_s(v)
j:if q==66{goto H
}
G=7
I:if 66<q{goto J
}
H=G
K:f=H|c
goto a
D:aF= *_i32(a,uint32(b)+8)
aG=Fn23415(m,aF,0)
a=m.M
q=base.I32_extend8_s(aG)
goto j
h:aA= *_i32(a,uint32(b)+20)
aB= *_i32(a,uint32(aA+8))
b=aB
goto d
B:az=int32(*_u8(a,uint32(b)+1))
if az!=88{goto f
}
goto h
C:au= *_i32(a,uint32(b)+12)
av= *_i32(a,uint32(au)+20)
aw= *_i32(a,uint32(av)+20)
ax=int32(*_i16(a,uint32(b)+32))
ay= *_i32(a,uint32(aw+ax<<4+8))
b=ay
goto d
y:ar= *_i32(a,uint32(b)+20)
as= *_i32(a,uint32(ar)+20)
at= *_i32(a,uint32(as+8))
b=at
goto d
k:E=68
u=int32(*_i16(a,uint32(b)+32))
if u<0{v=E
goto i
}
ao=int32(*_i16(a,uint32(t)+34))
if ao<=u{v=E
goto i
}
ap= *_i32(a,uint32(t)+4)
aq=int32(*_u8(a,uint32(ap+u*12)+5))
q=base.I32_extend8_s(aq)
goto j
A:D= *_i32(a,uint32(b)+44)
if D==0{goto f
}
t=D
goto k
z:an= *_i32(a,uint32(b)+44)
t=an
goto k
E:aD= *_i32(a,uint32(b+12))
b=aD
goto d
F:F=int32(*_u8(a,uint32(b)+2))
if F!=176{p=F
goto x
}
goto G
H:G=6
goto I
J:H=5
goto K
v:w=r+24
J=i
K=1
L:L= *_i32(a,uint32(w))
N=0
aH=m.G0
aI=m.G4
if aH-aI<65536{goto M
}
aJ=m.G0
m.G0=aJ-32
if L==0{goto N
}
h=L
d=N
j=N
l:aK=int32(*_u8(a,uint32(h)))
switch aK-36{case 0,103,132,134,141,142:goto O
default:case 76:goto P
case 78,137,143:goto Q
case 82:goto R
case 86:k=d
l=j
goto e
case 119:goto S
case 121,133,136:goto T
case 122:goto U
}
k=d
l=1
e:e=k|l
b:aN=m.G0
m.G0=aN+32
ab=e|J
ac=K+2
ad= *_i32(a,uint32(r))
if ac<ad{w=w+32
J=ab
K=ac
goto L
}
A=ab
B=ad
goto w
M:base.Wasm_trap_unreachable()
for{}
N:e=0
goto b
T:e=d|7
goto b
P:e=d|6
goto b
S:e=d|4
goto b
R:e=d|2
goto b
Q:aa= *_i32(a,uint32(h)+12)
if aa!=0{h=aa
goto l
}
k=d
l=j
goto e
U:s= *_i32(a,uint32(h)+20)
R= *_i32(a,uint32(s))
if 2<=R{goto V
}
y=j
z=R
W:if z&1==0{k=d
l=y
goto e
}
X=d|y
Y=0
Z= *_i32(a,uint32(s+z<<4-8))
if Z!=0{h=Z
d=X
j=Y
goto l
}
k=X
l=Y
goto e
O:O=Fn23572(m,h)
a=m.M
if O==66{goto X
}
P=7
Y:if 66<O{goto Z
}
Q=P
aa:e=Q|d
goto b
X:P=6
goto Y
Z:Q=5
goto aa
V:x=s+24
S=j
T=1
ab:aL= *_i32(a,uint32(x))
aM=Fn23697(m,aL)
a=m.M
U=aM|S
V=T+2
W= *_i32(a,uint32(s))
if V<W{x=x+32
S=U
T=V
goto ab
}
y=U
z=W
goto W
}
func Fn23748(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,l,E,s,t,F,u,G,H,I,J,v,K,L,f,n int32
var o,b,N,g,O,w,p,x,q,P,Q,R,S,T,U,V int32
var W,X,Y,Z,aa,ab,ac,ad,ae,y,af,r,ag,ah,c,z int32
var h,i,d,j,ai,A,B,aj,k,C,ak,al,D int32
if l1!=0{goto m
}
n:return
m:e=0
o:l=int32(*_u8(a,uint32(l0)))
if l==176{goto p
}
s=l
q:t=s&255
if t!=177{goto r
}
u=l0
s:G= *_i32(a,uint32(u)+20)
H= *_i32(a,uint32(G))
if H<2{f=l0
goto g
}
if l!=139{goto t
}
u:J= *_i32(a,uint32(l0)+20)
v=J
v:K= *_i32(a,uint32(v)+20)
L= *_i32(a,uint32(K+e<<4)+8)
f=L
g:n=l2+e
o=int32(*_i8(a,uint32(n)))
b=f
a:N=int32(*_u8(a,uint32(b)))
g=N
w:switch g-139{case 0:goto x
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto c
case 29:goto y
case 31:goto z
case 33:goto A
case 38:goto h
case 39:goto B
default:}
if g==36{goto C
}
c:ad=int32(*_u16(a,uint32(b)+5))
if ad&1056!=0{goto D
}
if g==176{goto E
}
F:af=int32(*_u8(a,uint32(b)+1))
r=af
i:c=base.I32_extend8_s(r)
j:if o<65{goto k
}
if c<65{goto k
}
if 66<uint32(o){goto d
}
if 66<uint32(c){goto d
}
e:al=65
*_u8(a,uint32(n))=uint8(al)
b:D=e+1
if D!=l1{e=D
goto o
}
goto n
p:E=int32(*_u8(a,uint32(l0)+2))
s=E
goto q
r:if t!=139{f=l0
goto g
}
F= *_i32(a,uint32(l0)+20)
u=F
goto s
t:I=int32(*_u8(a,uint32(l0)+2))
if I!=139{v=l0
goto v
}
goto u
C:ag= *_i32(a,uint32(b)+8)
ah=Fn23415(m,ag,0)
a=m.M
c=base.I32_extend8_s(ah)
goto j
h:ab= *_i32(a,uint32(b)+20)
ac= *_i32(a,uint32(ab+8))
b=ac
goto a
A:aa=int32(*_u8(a,uint32(b)+1))
if aa!=88{goto c
}
goto h
B:V= *_i32(a,uint32(b)+12)
W= *_i32(a,uint32(V)+20)
X= *_i32(a,uint32(W)+20)
Y=int32(*_i16(a,uint32(b)+32))
Z= *_i32(a,uint32(X+Y<<4+8))
b=Z
goto a
x:S= *_i32(a,uint32(b)+20)
T= *_i32(a,uint32(S)+20)
U= *_i32(a,uint32(T+8))
b=U
goto a
l:x=68
q=int32(*_i16(a,uint32(b)+32))
if q<0{r=x
goto i
}
P=int32(*_i16(a,uint32(p)+34))
if P<=q{r=x
goto i
}
Q= *_i32(a,uint32(p)+4)
R=int32(*_u8(a,uint32(Q+q*12)+5))
c=base.I32_extend8_s(R)
goto j
z:w= *_i32(a,uint32(b)+44)
if w==0{goto c
}
p=w
goto l
y:O= *_i32(a,uint32(b)+44)
p=O
goto l
D:ae= *_i32(a,uint32(b+12))
b=ae
goto a
E:y=int32(*_u8(a,uint32(b)+2))
if y!=176{g=y
goto w
}
goto F
d:h=int32(*_i8(a,uint32(n)))
if h==65{goto e
}
i=0
d=f
G:j=int32(*_u8(a,uint32(d)))
if 2<=uint32(j-173){goto H
}
if j==174{goto I
}
C=i
J:ak= *_i32(a,uint32(d)+12)
i=C
d=ak
goto G
k:if c<65{goto K
}
z=c
L:if z&-65==1{goto e
}
goto d
K:z=o
goto L
H:if j==176{goto M
}
A=j
N:B=A&255
switch B-154{case 0,2:goto O
case 1:goto P
case 3,4,5,6,7,8,9,10,11,12,13:goto b
case 14:goto Q
default:}
if B!=118{goto b
}
k=base.B2i32(i==0)&base.B2i32(h==66)
f:if k==0{goto b
}
goto e
Q:if h<67{goto b
}
aj=int32(*_u16(a,uint32(d)+32))
k=int32(uint32(aj)>>15)
goto f
P:k=i^1
goto f
O:k=base.B2i32(66<h)
goto f
M:ai=int32(*_u8(a,uint32(d)+2))
A=ai
goto N
I:C=1
goto J
}
func Fn23808(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,q,r,d,e,s int64
var b,c,t,u,v,o,g,w,x,y,z,p,A,B,C,i int32
var D,E,F,k,G,H,I,J,h,K,L,N,O int32
var l,P,Q,f,j float64
_,_=z,B
n=0
b= *_i32(a,uint32(l2))
c=int32(*_u16(a,uint32(b)+16))
t=int32(*_u8(a,uint32(c&63)+uint32(_consts[130])))
switch t-1{case 0:goto e
default:case 4:goto f
}
if c&8!=0{goto g
}
if c&36!=0{goto h
}
if c&18==0{f=float64(0)
goto c
}
Q=Fn22865(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=Q
c:if base.F64_lt(f,float64(0))!=0{goto i
}
j=f
j:h= *_i32(a,uint32(l0))
K=int32(*_u8(a,uint32(h)+17))
if K&144!=0{goto k
}
N=1
*_u16(a,uint32(h)+16)=uint16(N)
l:if base.F64_eq(j,j)!=0{goto m
}
n:return
f:k= *_i32(a,uint32(l0))
G=int32(*_u8(a,uint32(k)+17))
if G&144!=0{goto o
}
I=1
*_u16(a,uint32(k)+16)=uint16(I)
return
e:if c&36!=0{goto p
}
if c&8!=0{goto q
}
if c&18==0{e=n
goto b
}
u= *_i32(a,uint32(b)+8)
if u==0{e=n
goto b
}
v=m.G0
o=16
g=v-o
m.G0=g
*_i64(a,uint32(g)+8)=0
w= *_i32(a,uint32(b)+8)
x= *_i32(a,uint32(b)+12)
y=int32(*_u8(a,uint32(b)+18))
z=Fn23037(m,w,g+8,x,y)
a=m.M
r= *_i64(a,uint32(g)+8)
m.G0=g+o
d=r
d:if 0<=d{e=d
goto b
}
if d!=int64(-9223372036854775807-1){goto r
}
s:p=1
*_i32(a,uint32(l0)+20)=p
A= *_i32(a,uint32(l0))
B=Fn22917(m,A,8435032,-1,p,-1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return
b:i= *_i32(a,uint32(l0))
D=int32(*_u8(a,uint32(i)+17))
if D&144!=0{goto t
}
F=4
*_u16(a,uint32(i)+16)=uint16(F)
*_i64(a,uint32(i))=e
return
r:e=0-d
goto b
p:q= *_i64(a,uint32(b))
d=q
goto d
q:l= *_f64(a,uint32(b))
if base.F64_lt(l,float64(-9.223372036854775e+18))!=0{goto s
}
if base.F64_gt(l,float64(9.223372036854775e+18))!=0{e=9223372036854775807
goto b
}
d=base.I64_trunc_sat_f64_s(l)
goto d
a:return
t:Fn22916(m,i,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
o:Fn22918(m,k)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
g:P= *_f64(a,uint32(b))
f=P
goto c
h:s= *_i64(a,uint32(b))
f=base.F64_convert_i64_s(s)
goto c
i:j=base.F64_neg(f)
goto j
k:Fn22918(m,h)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto l
m:O=8
*_u16(a,uint32(h)+16)=uint16(O)
*_f64(a,uint32(h))=j
goto n
}
func Fn23812(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,n,B,c,f,C,D,o,E,F,G,b,p,H,I,J int32
var d,K,L,e,q,g,r,s,t,N,j,O,u,P,k,Q int32
var l,v,w,h,x,y,R,S,i,T,U int32
var z,V int64
_=I
A= *_i32(a,uint32(l2))
n=Fn22979(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c= *_i32(a,uint32(l2))
f=int32(*_u16(a,uint32(c)+16))
if f&2==0{goto d
}
C=int32(*_u8(a,uint32(c)+18))
if C!=1{goto d
}
D= *_i32(a,uint32(c)+12)
b=D
b:z=base.I64_extend_i32_s(b)<<1
p= *_i32(a,uint32(l0))
H= *_i32(a,uint32(p)+20)
V=int64(*_i32(a,uint32(H)+120))
if V<=z{goto f
}
d=Fn22859(m,z|1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if d!=0{goto g
}
Fn22993(m,l0)
a=m.M
L=m.ExcPending
if L==0{return
}
a:return
d:if f&16!=0{goto h
}
if f&1!=0{b=0
goto b
}
F=Fn22983(m,c,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b=F
goto b
h:o= *_i32(a,uint32(c)+12)
if f&1024==0{b=o
goto b
}
E= *_i32(a,uint32(c))
b=E+o
goto b
f: *_i32(a,uint32(l0)+20)=18
I=Fn22917(m,p,8861223,-1,1,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
c:T=0
*_u8(a,uint32(i))=uint8(T)
Fn23000(m,l0,d,base.I64_extend_i32_s(i-d),15565,16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return
e:y=int32(*_u8(a,uint32(x)))
R=int32(*_u8(a,uint32(y&15)+uint32(_consts[131])))
*_u8(a,uint32(h)+1)=uint8(R)
S=int32(*_u8(a,uint32(int32(uint32(y)>>4))+uint32(_consts[131])))
*_u8(a,uint32(h))=uint8(S)
i=h+2
goto c
i:e=d
q=b&2147483646
g=n
j:r=1
s=int32(*_u8(a,uint32(g)))
t=15
N=int32(*_u8(a,uint32(s&t)+uint32(_consts[131])))
*_u8(a,uint32(e+r))=uint8(N)
j=4
O=int32(*_u8(a,uint32(int32(uint32(s)>>(uint(j)%32)))+uint32(_consts[131])))
*_u8(a,uint32(e))=uint8(O)
u=int32(*_u8(a,uint32(g+r)))
P=int32(*_u8(a,uint32(u&t)+uint32(_consts[131])))
*_u8(a,uint32(e+3))=uint8(P)
k=2
Q=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(j)%32)))+uint32(_consts[131])))
*_u8(a,uint32(e+k))=uint8(Q)
l=e+j
v=g+k
w=q-k
if w!=0{e=l
q=w
g=v
goto j
}
if b&1==0{i=l
goto c
}
h=l
x=v
goto e
g:if b<=0{i=d
goto c
}
if b!=1{goto i
}
h=d
x=n
goto e
}
func Fn23914(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,r,s,e,t,c,u,g,j,d,k,l,v,w,x,y int32
var b,z,A,h,n,i,B,o,C,D,f,E,p,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U int32
_,_,_=G,N,P
q=m.G0
r=m.G4
if q-r<65536{goto f
}
s=m.G0
e=s-16
m.G0=e
if l1<=0{goto c
}
t= *_i32(a,uint32(l2))
c=Fn23915(m,l0,t,base.B2i32(l1!=1))
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{goto c
}
if l1==1{goto d
}
g=l2+4
j=l1-1
g:d= *_i32(a,uint32(g))
if d==0{goto b
}
k=int32(*_u16(a,uint32(d)+16))
l=514
if k&l!=l{goto e
}
v=int32(*_u8(a,uint32(d)+18))
if v!=1{goto e
}
w= *_i32(a,uint32(d)+8)
b=w
h:if b==0{goto b
}
z=int32(*_u8(a,uint32(b)))
if z!=36{goto i
}
A=int32(*_u8(a,uint32(b)+1))
if A==0{goto b
}
h=0
*_i32(a,uint32(c)+40)=h
n=1
*_u8(a,uint32(c)+39)=uint8(n)
i=Fn23378(m,c,h,b+n,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if base.B2i32(4294967291<=uint32(i))&base.B2i32(i!= -2)==0{goto j
}
Fn23388(m,l0,b,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:Fn23411(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c:m.G0=e+16
return
f:base.Wasm_trap_unreachable()
for{}
a:return
i: *_i32(a,uint32(e))=b
f=Fn22877(m,9236457,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l0==0{goto b
}
if f!=0{goto k
}
Fn22993(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
d:Fn23916(m,l0,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
e:if k&1!=0{goto b
}
x=Fn22866(m,d,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=x
goto h
j:o=j-1
if o==0{goto d
}
g=g+4
j=o
goto g
k:p=1
*_i32(a,uint32(l0)+20)=p
F= *_i32(a,uint32(l0))
G=Fn22917(m,F,f,-1,p,-1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[125]))
if I!=0{goto l
}
m:R= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[R].(func(*base.Module,int32))(m,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
l:J= *(*int32)(unsafe.Add(a,_consts[127]))
K=m.T0[J].(func(*base.Module,int32)int32)(m,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=28166848
O= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=O-K
P=28166884
Q= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=Q-1
goto m
}
func Fn23938(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,k,r,s,t,u,b,c,l,n,v,w,o,x,y,e int32
var z,g,h,i,p,A,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P int32
var f,Q,j,R,S,q,T int64
d=0
k= *_i32(a,uint32(l0)+8)
r=int32(*_i16(a,uint32(k)+16))
if d<=r{goto f
}
u= *_i32(a,uint32(k)+8)
b=u
g:if b!=0{goto h
}
i:return
f:s=Fn23012(m,l0,128)
a=m.M
t=m.ExcPending
if t==0{b=s
goto g
}
a:return
h:c= *_i32(a,uint32(l2))
if c==0{goto c
}
l=int32(*_u16(a,uint32(c)+16))
n=514
if l&n!=n{goto d
}
v=int32(*_u8(a,uint32(c)+18))
if v!=1{goto d
}
w= *_i32(a,uint32(c)+8)
e=w
j:if e==0{goto c
}
z=Fn37997(m,e)
a=m.M
g=e
h=z&1073741823
i=0
e:p= *_i32(a,uint32(b)+4)
if p==0{goto k
}
f= *_i64(a,uint32(b)+16)
if uint64(f)<2{goto b
}
Q= *_i64(a,uint32(b)+8)
if uint64(Q)<=uint64(f){goto l
}
*_i64(a,uint32(b)+16)=f+1
D=44
*_u8(a,uint32(p+base.I32_wrap_i64(f)))=uint8(D)
b: *_i32(a,uint32(b))=l0
if i==0{goto m
}
K= *_i32(a,uint32(b)+4)
L=64
*_u8(a,uint32(K))=uint8(L)
S= *_i64(a,uint32(b)+8)
q= *_i64(a,uint32(b)+16)
if uint64(S)<=uint64(q+1){goto n
}
O= *_i32(a,uint32(b)+4)
P=64
*_u8(a,uint32(O+base.I32_wrap_i64(q)))=uint8(P)
T= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=T+1
goto i
c:g=0
h=d
i=1
goto e
d:o=1
if l&o!=0{g=d
h=d
i=o
goto e
}
x=Fn22866(m,c,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=x
goto j
k:A=1
*_u8(a,uint32(b)+24)=uint8(A)
*_i64(a,uint32(b)+8)=100
B=31488
*_u16(a,uint32(b)+25)=uint16(B)
*_i64(a,uint32(b)+16)=1
*_i32(a,uint32(b)+4)=b+26
goto b
l:Fn23405(m,b,44)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
m:Fn23407(m,b,g,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j= *_i64(a,uint32(b)+16)
R= *_i64(a,uint32(b)+8)
if uint64(R)<=uint64(j){goto o
}
*_i64(a,uint32(b)+16)=j+1
G= *_i32(a,uint32(b)+4)
H=58
*_u8(a,uint32(G+base.I32_wrap_i64(j)))=uint8(H)
p:I= *_i32(a,uint32(l2)+4)
Fn23918(m,b,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
o:Fn23405(m,b,58)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto p
n:Fn23379(m,b,9332731,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return
}
func Fn24023(m*base.Module,l0 int32)int32{a:=m.M
var D,c,q,d,g,e,r,f,s,h,i,j,t,E,F,u int32
var v,w,G,k,H,b,x,I,J,K,y,L,z,l,N,A int32
var O,P,B,Q,R,C,n,S,o,p int32
D=m.G0
c=D-16
m.G0=c
q= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+88)
g= *_i32(a,uint32(l0)+92)
if g==0{goto e
}
e= *_i32(a,uint32(d))
if e==0{goto e
}
r= *_i32(a,uint32(q)+44)
if r==0{k=e
goto a
}
f=r
i:s= *_i32(a,uint32(f))
if s==0{goto f
}
h=s
i=e
j:j=int32(*_u8(a,uint32(i)))
t=int32(*_u8(a,uint32(h)))
if j==t{goto k
}
E=int32(*_u8(a,uint32(j)+uint32(_consts[132])))
F=int32(*_u8(a,uint32(t)+uint32(_consts[132])))
if E!=F{goto f
}
l:u=1
h=h+u
i=i+u
goto j
b:m.G0=c+16
return p
c: *_i32(a,uint32(l0)+84)=0
*_i64(a,uint32(l0)+76)=0
p=o
goto b
g:x=l0+76
I= *_i32(a,uint32(b)+8)
if I!=0{goto m
}
*_i32(a,uint32(l0)+84)=b+12
K= *_i32(a,uint32(b)+12)
y=K
n:L= *_i32(a,uint32(b)+4)
if d!=0{goto o
}
z=0
p:l=m.T0[y].(func(*base.Module,int32,int32,int32,int32)int32)(m,L,z,g-base.B2i32(g!=0),x)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
switch l{case 0:goto q
default:case 7:o=l
goto c
}
Fn24032(m,l0,8639020,0)
a=m.M
S=m.ExcPending
if S!=0{goto d
}
o=l
goto c
a: *_i32(a,uint32(c))=k
Fn24032(m,l0,8623809,c)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
o=1
goto c
e:w= *_i32(a,uint32(q)+48)
if w!=0{b=w
goto g
}
G= *_i32(a,uint32(d))
k=G
goto a
r:k=e
goto a
f:v= *_i32(a,uint32(f)+44)
if v!=0{f=v
goto i
}
goto r
k:if j!=0{goto l
}
b=f
goto g
d:return 0
m: *_i32(a,uint32(l0)+80)=b+24
J= *_i32(a,uint32(b)+28)
y=J
goto n
q:A=0
O= *_i32(a,uint32(b)+8)
if O!=0{p=A
goto b
}
P= *_i32(a,uint32(b)+12)
if P!=15697{n=0
goto h
}
B= *_i32(a,uint32(x))
Q= *_i32(a,uint32(B)+4)
if Q!=0{n=0
goto h
}
R= *_i32(a,uint32(B))
if R!=0{goto s
}
C=66
t:n=C
h: *_i32(a,uint32(l0)+96)=n
p=A
goto b
o:z=d+4
goto p
s:C=65
goto t
}
func Fn24058(m*base.Module,l0 int32)int64{a:=m.M
var c,v,g,w,n,d,j int64
var x,h,y,i,o,z,A,e,B,p,C,D,q,r,E,s int32
var F,G,H,I,J,K,L,N,O,P,Q,R,t,S,T,U int32
var V,b,k,W,u,X,l,Y,Z,aa,ab,ac,f int32
_,_=J,L
c=0
x=m.G0
h=x-16
m.G0=h
y= *_i32(a,uint32(l0)+44)
if y!=0{j=c
goto c
}
i=l0+88
o= *_i32(a,uint32(l0)+88)
if o==0{goto f
}
t=o
g:S=Fn22901(m,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==100{goto h
}
g=c
i:b= *_i32(a,uint32(i))
if b==0{goto j
}
k= *_i32(a,uint32(b))
w= *_i64(a,uint32(b)+136)
if 0<w{goto k
}
l:u=Fn22911(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
l=0
*_i32(a,uint32(b)+36)=l
Y=1
*_u8(a,uint32(b)+151)=uint8(Y)
n=0
*_i64(a,uint32(b)+40)=n
Z=65282
*_u16(a,uint32(b)+148)=uint16(Z)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=n
*_i32(a,uint32(b)+48)=l
if u==l{goto m
}
d:ab=Fn22912(m,k,u)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f=ab
d=g
b: *_i32(a,uint32(l0)+44)=f
j=d
c:m.G0=h+16
return j
f:z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z)+8)
*_i32(a,uint32(h))=A
e=Fn22877(m,8740736,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
p= *_i32(a,uint32(l0)+44)
if p==0{goto n
}
if e!=0{goto e
}
f=p
d=c
goto b
a:return 0
e:F= *(*int32)(unsafe.Add(a,_consts[125]))
if F!=0{goto o
}
p:O= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[O].(func(*base.Module,int32))(m,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+44)
if Q!=0{j=c
goto c
}
R= *_i32(a,uint32(i))
t=R
goto g
q:C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C))
q=0
r=Fn22900(m,D,e,-1,133,q,i,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if r==1{goto r
}
s=r
s: *_i32(a,uint32(l0)+44)=s
goto e
n:if e!=0{goto q
}
f=7
d=c
goto b
r:s=11
goto s
o:G= *(*int32)(unsafe.Add(a,_consts[127]))
H=m.T0[G].(func(*base.Module,int32)int32)(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=28166848
K= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=K-H
L=28166884
N= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=N-1
goto p
h:U= *_i32(a,uint32(i))
v=Fn22902(m,U,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g=v
goto i
j:f=0
d=g
goto b
k:Fn22910(m,k,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto l
m:aa=int32(*_u8(a,uint32(k)+87))
if aa==0{f=0
d=g
goto b
}
goto d
goto d
}
func Fn24060(m*base.Module,l0 int32){a:=m.M
var i,f,g,j int64
var b,k,l,h,c,n,o,p,q,r,s,t,u,v,w,d int32
var x,y,z,A,B,C,D,E,F,G,e,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
_,_,_,_,_,_,_,_=r,t,B,D,L,O,W,Y
if l0!=0{goto b
}
c:return
b:i= *_i64(a,uint32(l0)+32)
if 0<i{goto d
}
e:h=l0+20
c= *_i32(a,uint32(l0)+20)
if c!=0{goto f
}
g: *_i32(a,uint32(h)+8)=0
*_i64(a,uint32(h))=0
d= *_i32(a,uint32(l0)+48)
if d!=0{goto h
}
i:e= *_i32(a,uint32(l0)+16)
if e!=0{goto j
}
k:S= *(*int32)(unsafe.Add(a,_consts[125]))
if S!=0{goto l
}
m:aa= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aa].(func(*base.Module,int32))(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto c
d:b=l0+56
f=0
n:k= *_i32(a,uint32(b))
Fn24061(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
g=f+1
j= *_i64(a,uint32(l0)+32)
if g<j{b=b+4
f=g
goto n
}
goto e
a:return
f:n= *(*int32)(unsafe.Add(a,_consts[125]))
if n!=0{goto o
}
p:v= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[v].(func(*base.Module,int32))(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto g
o:o= *(*int32)(unsafe.Add(a,_consts[127]))
p=m.T0[o].(func(*base.Module,int32)int32)(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=28166848
s= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=s-p
t=28166884
u= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=u-1
goto p
h:x= *(*int32)(unsafe.Add(a,_consts[125]))
if x!=0{goto q
}
r:F= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[F].(func(*base.Module,int32))(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto i
q:y= *(*int32)(unsafe.Add(a,_consts[127]))
z=m.T0[y].(func(*base.Module,int32)int32)(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=28166848
C= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=C-z
D=28166884
E= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=E-1
goto r
j:H= *(*int32)(unsafe.Add(a,_consts[125]))
if H!=0{goto s
}
t:Q= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[Q].(func(*base.Module,int32))(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto k
s:I= *(*int32)(unsafe.Add(a,_consts[127]))
J=m.T0[I].(func(*base.Module,int32)int32)(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=28166848
N= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=N-J
O=28166884
P= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=P-1
goto t
l:T= *(*int32)(unsafe.Add(a,_consts[127]))
U=m.T0[T].(func(*base.Module,int32)int32)(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=28166848
X= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=X-U
Y=28166884
Z= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=Z-1
goto m
}
func Fn24482(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,f,c,l,h,A,B,C,D,E,g,F,G,n,H,I int32
var J,K,L,j,N,o,p,a,O,q,P,k,Q,R,r,S int32
var s,T,U,V,W,X,t,Y,Z,aa,u,v,i,w,ab,ac int32
var x,y,z,ad,ae,af,d int32
e=0
f=m.G0
c=f+ -64
m.G0=c
l= *(*int32)(unsafe.Add(b,uint32(l0)+8))
h=l+8
A=Fn24285(m,h,f+-4,f+-8)
b=m.M
B=m.ExcPending
if B!=0{goto b
}
if A==0{d=e
goto c
}
f:C= *(*int32)(unsafe.Add(b,uint32(l)))
D= *(*int32)(unsafe.Add(b,uint32(c)+60))
E= *(*int32)(unsafe.Add(b,uint32(c)+56))
g=Fn25513(m,C,D,E)
b=m.M
F=m.ExcPending
if F!=0{goto b
}
if l1==0{goto d
}
G=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+1075)))
if G&64==0{goto d
}
n= *(*int32)(unsafe.Add(b,uint32(l1)+2064))
if n!=0{goto g
}
h:I= *(*int32)(unsafe.Add(b,uint32(l0)))
J= *(*int32)(unsafe.Add(b,uint32(I)+8))
if J<=0{goto d
}
K= *(*int32)(unsafe.Add(b,uint32(c)+56))
*(*int32)(unsafe.Add(b,uint32(c)+32))=K
*(*int32)(unsafe.Add(b,uint32(c)+36))=g
Fn24491(m,l1,l0,8996671,f+-32)
b=m.M
L=m.ExcPending
if L!=0{goto b
}
d:j=0
N=base.B2i32(j<=g)
if j<=g{goto i
}
o=j
j: *(*int32)(unsafe.Add(b,uint32(f+-12)))=o
if N==0{goto k
}
q= *(*int32)(unsafe.Add(b,uint32(c)+52))
if q==0{d=e
goto c
}
Fn24286(m,h,q)
b=m.M
P=m.ExcPending
if P!=0{goto b
}
k= *(*int32)(unsafe.Add(b,uint32(h)))
if k==0{goto l
}
Q= *(*int32)(unsafe.Add(b,uint32(k)+8))
R= *(*int32)(unsafe.Add(b,uint32(k)+12))
r=base.B2i32(uint32(R)<=uint32(Q))
m:if r!=0{goto n
}
if l1==0{goto e
}
X=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+1075)))
if X&64==0{goto e
}
t= *(*int32)(unsafe.Add(b,uint32(l1)+2064))
if t!=0{goto o
}
p:Z= *(*int32)(unsafe.Add(b,uint32(l0)))
aa= *(*int32)(unsafe.Add(b,uint32(Z)+8))
if aa<=0{goto e
}
u=0
v= *(*int32)(unsafe.Add(b,uint32(h)))
if v==u{goto q
}
i=v
w=u
r:ab= *(*int32)(unsafe.Add(b,uint32(i)+12))
ac= *(*int32)(unsafe.Add(b,uint32(i)+8))
x=ab+w-ac
y= *(*int32)(unsafe.Add(b,uint32(i)))
if y!=0{i=y
w=x
goto r
}
z=x
s: *(*int32)(unsafe.Add(b,uint32(c)))=z
Fn24491(m,l1,l0,8670377,c)
b=m.M
ad=m.ExcPending
if ad!=0{goto b
}
e:ae=Fn24285(m,h,f+-4,f+-8)
b=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae!=0{goto f
}
d=e
c:m.G0=c- -64
return d
b:return 0
g:H= *(*int32)(unsafe.Add(b,uint32(n)+4))
if H<=0{goto d
}
goto h
i:o=g
goto j
k:switch g+905{case 0:goto t
case 1:goto u
case 2:goto v
case 3:goto w
case 4:goto x
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto y
case 368:goto z
case 369:goto A
case 370:goto B
case 371:goto C
case 372:goto D
case 373:goto E
case 374:goto F
case 375:goto G
case 376:goto H
case 377:goto I
case 378:goto J
case 379:goto K
case 380:goto L
case 381:goto M
case 382:goto N
case 383:goto O
case 384:goto P
case 386:goto Q
case 387:goto R
case 388:goto S
case 389:goto T
case 390:goto U
case 391:goto V
case 392:goto W
case 393:goto X
case 394:goto Y
case 395:goto Z
case 396:goto aa
case 397:goto ab
case 398:goto ac
case 399:goto ad
case 400:goto ae
case 401:goto af
case 402:goto ag
case 403:goto ah
case 404:goto ai
default:}
if g==0{p=8546698
goto aj
}
y:p=8984268
aj:a=p
a: *(*int32)(unsafe.Add(b,uint32(c)+20))=a
*(*int32)(unsafe.Add(b,uint32(c)+16))=g
Fn24486(m,l1,8609282,f+-48)
b=m.M
O=m.ExcPending
if O!=0{goto b
}
d=56
goto c
t:a=8933204
goto a
z:a=8595096
goto a
u:a=9049275
goto a
v:a=8849130
goto a
w:a=9060292
goto a
x:a=8402354
goto a
A:a=8932834
goto a
B:a=8799831
goto a
C:a=8647445
goto a
D:a=9045665
goto a
E:a=8941492
goto a
F:a=9026714
goto a
G:a=8846342
goto a
H:a=8782736
goto a
I:a=8671278
goto a
J:a=9215392
goto a
K:a=8735527
goto a
L:a=8720935
goto a
M:a=8646998
goto a
N:a=8646745
goto a
O:a=9018200
goto a
P:a=8647198
goto a
Q:a=8892496
goto a
R:a=8809508
goto a
S:a=8484807
goto a
T:a=9024240
goto a
U:a=9049827
goto a
V:a=8892233
goto a
W:a=9018330
goto a
X:a=8782116
goto a
Y:a=8846373
goto a
Z:a=9018546
goto a
aa:a=8954436
goto a
ab:a=9049804
goto a
ac:a=9285035
goto a
ad:a=8541680
goto a
ae:a=8647063
goto a
af:a=8809529
goto a
ag:a=8742246
goto a
ah:a=8994827
goto a
ai:a=8487519
goto a
l:r=1
goto m
n:if l1==0{d=e
goto c
}
S=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+1075)))
if S&64==0{d=e
goto c
}
s= *(*int32)(unsafe.Add(b,uint32(l1)+2064))
if s!=0{goto ak
}
al:U= *(*int32)(unsafe.Add(b,uint32(l0)))
V= *(*int32)(unsafe.Add(b,uint32(U)+8))
if V<=0{d=e
goto c
}
Fn24491(m,l1,l0,9046922,0)
b=m.M
W=m.ExcPending
if W!=0{goto b
}
d=e
goto c
ak:T= *(*int32)(unsafe.Add(b,uint32(s)+4))
if T<=0{d=e
goto c
}
goto al
o:Y= *(*int32)(unsafe.Add(b,uint32(t)+4))
if Y<=0{goto e
}
goto p
q:z=0
goto s
}
func Fn24632(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,x,y,z,c,o,f,A,B,k,C,D,E,F,p,G int32
var q,H,l,I,J,r,K,L,N,O,P,Q,R,s,S,d int32
var T,t,U,V,W,u,X,Y,Z,h,b,aa,i,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,v,an,ao,ap,g,n,e int32
var aq,w,ar,as,at,au,av,aw int32
j=0
x=m.G0
y=m.G4
if x-y<65536{goto l
}
z=m.G0
c=z-32
m.G0=c
o=0
*_u8(a,uint32(l2))=uint8(o)
f= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=l1
B= *_i32(a,uint32(f))
if B==o{e=j
goto b
}
k= *_i32(a,uint32(l0)+4)
if k==0{e=j
goto b
}
C= *_i32(a,uint32(k))
D= *_i32(a,uint32(C)+44)
E=m.T0[D].(func(*base.Module,int32,int32,int32)int32)(m,k,l1,l2)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if E==0{e=j
goto b
}
p=1
G=int32(*_u8(a,uint32(l2)))
if G!=p{e=p
goto b
}
q=0
*_u8(a,uint32(l2))=uint8(q)
H= *_i32(a,uint32(l0)+4)
l=Fn24304(m,H,l1,f+8,q,c+28)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
if l1==0{goto e
}
J=int32(*_u8(a,uint32(l1)+1075))
if J&64==0{goto e
}
r= *_i32(a,uint32(l1)+2064)
if r!=0{goto m
}
n:L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L)+8)
if N<=0{goto e
}
*_i32(a,uint32(c)+16)=l
O= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+20)=O
Fn24491(m,l1,l0,8440967,c+16)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
e:if l==81{goto o
}
if l!=0{goto h
}
Q=Fn24633(m,l0,l1)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
if Q!=0{goto h
}
s=0
S= *_i32(a,uint32(f)+120)
if S!=0{n=s
goto i
}
d= *_i32(a,uint32(f))
T=int32(*_u8(a,uint32(d)+1624))
if T&2!=0{h=0
goto g
}
t=1
U= *_i32(a,uint32(d)+24)
V= *_i32(a,uint32(d)+1452)
if U!=V{h=t
goto g
}
W=int32(*_u8(a,uint32(d)+1623))
u=int32(*_u8(a,uint32(d)+1624))
if W|u&8!=0{goto j
}
X= *_i32(a,uint32(d)+56)
if X==0{goto j
}
Y= *_i32(a,uint32(d)+1548)
Z= *_i32(a,uint32(d)+1432)
if uint32(Z)<uint32(Y){h=t
goto g
}
j:h=base.B2i32(u&12==0)
g:if h!=0{n=s
goto i
}
b= *_i32(a,uint32(f))
aa=int32(*_u8(a,uint32(b)+1624))
if aa&2!=0{g=0
goto c
}
i=1
ab= *_i32(a,uint32(b)+328)
if ab!=0{g=i
goto c
}
ac= *_i32(a,uint32(b)+32)
if ac!=0{g=i
goto c
}
ad= *_i32(a,uint32(b)+44)
if ad!=0{g=i
goto c
}
ae=Fn25468(m,b+72)
a=m.M
if ae==0{goto a
}
af=Fn25468(m,b+104)
a=m.M
if af==0{goto a
}
ag=Fn25468(m,b+136)
a=m.M
if ag==0{goto a
}
ah=Fn25468(m,b+168)
a=m.M
if ah==0{goto a
}
ai=Fn25468(m,b+200)
a=m.M
if ai==0{goto a
}
aj=Fn25468(m,b+232)
a=m.M
if aj==0{goto a
}
ak=Fn25468(m,b+264)
a=m.M
if ak==0{goto a
}
al=Fn25468(m,b+296)
a=m.M
if al!=0{goto p
}
a:am= *_i32(a,uint32(b)+1516)
if 0<am{g=i
goto c
}
p:v=0
an= *_i32(a,uint32(b)+56)
if an==v{g=v
goto c
}
ao= *_i32(a,uint32(b)+1548)
ap= *_i32(a,uint32(b)+1432)
g=base.B2i32(uint32(ap)<uint32(ao))
c:n=base.B2i32(g==0)
i:e=base.B2i32(n==0)
b:if l1==0{goto f
}
aq=int32(*_u8(a,uint32(l1)+1075))
if aq&64==0{goto f
}
w= *_i32(a,uint32(l1)+2064)
if w!=0{goto q
}
k:as= *_i32(a,uint32(l0))
at= *_i32(a,uint32(as)+8)
if at<=0{goto f
}
au=int32(*_u8(a,uint32(l2)))
*_i32(a,uint32(c)+4)=au
*_i32(a,uint32(c))=e
Fn24491(m,l1,l0,9093288,c)
a=m.M
av=m.ExcPending
if av!=0{goto d
}
f:aw= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aw)+4)=A
m.G0=c+32
return e
l:base.Wasm_trap_unreachable()
for{}
d:return 0
m:K= *_i32(a,uint32(r)+4)
if K<=0{goto e
}
goto n
o:e=1
goto b
h:e=0
goto b
q:ar= *_i32(a,uint32(w)+4)
if ar<=0{goto f
}
goto k
goto k
}
func Fn24670(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aw,b,ax,o,p,h,ay,q,d,i,e,r,s,t,az,u int32
var v,aA,j,w,x,k,aB,aC,y,z,aD,A,B,aE,l,C int32
var D,aF,aG,E,F,c,G,aH,f,n,H,I,J,K,aI,g int32
var L,N,aJ,O,P,Q,aK,aL,aM,R,S,T,U,V,aN,aO int32
var aP,W,aQ,X,Y,Z,aa,aR,aS,aT,ab,aU,ac,ad,ae,aV int32
var aW,aX,af,ag,ah,ai,aY,aZ,a0,aj,ak,al,am,a1,a2,a3 int32
var an,ao,ap,aq,a4,a5,a6,ar,a7,a8,a9,ba,as,bb,bc,at int32
var bd,au,av int32
aw=m.G0
b=aw-16
m.G0=b
ax=int32(*_u8(a,uint32(l0)+1072))
if ax&64!=0{goto c
}
o=488
d:p= *_i32(a,uint32(l0+o))
if p!=0{goto e
}
f:av=0
g:m.G0=b+16
return av
c:o=712
goto d
e:h=p
h:ay= *_i32(a,uint32(h))
*_i32(a,uint32(b)+4)=ay
q=b+4
d=b+8
i= *_i32(a,uint32(q))
e=Fn37992(m,i,9362314)
a=m.M
if e!=0{goto i
}
*_i32(a,uint32(d))=0
*_i32(a,uint32(d)+4)=e
r=2
j:if r!=0{goto a
}
s=b+4
t= *_i32(a,uint32(s))
az=int32(*_u8(a,uint32(t)))
if az==58{goto k
}
u=5
l:if u==0{goto m
}
y=b+4
z= *_i32(a,uint32(y))
aD=int32(*_u8(a,uint32(z)))
if aD==59{goto n
}
A=5
o:if A!=0{goto a
}
B=b+4
aE= *_i32(a,uint32(B))
l=aE
p:C=int32(*_u8(a,uint32(l)))
if base.B2i32(C!=32)&base.B2i32(C!=9)==0{goto q
}
aF= *_i32(a,uint32(b)+4)
aG=int32(*_u8(a,uint32(aF)))
if aG!=0{goto a
}
E=9844351
F=0
r:c=b+8
G= *_i32(a,uint32(c)+4)
if G==0{goto b
}
aH= *_i32(a,uint32(c))
f=G-1
n=aH
s:H=int32(*_u8(a,uint32(n)))
if base.B2i32(H!=32)&base.B2i32(H!=9)==0{goto t
}
aI= *_i32(a,uint32(c))
g=f
u:L=int32(*_u8(a,uint32(g+aI)))
if base.B2i32(L!=32)&base.B2i32(L!=9)!=0{goto b
}
*_i32(a,uint32(c)+4)=g
N=g-1
if N!= -1{g=N
goto u
}
b:aJ= *_i32(a,uint32(l0)+2100)
if aJ!=0{goto v
}
w:S=int32(*_u8(a,uint32(l0)+2163))
if S==2{goto x
}
X=S
y:if X==3{goto z
}
A:aU=int32(*_u8(a,uint32(l0)+279))
if aU&2!=0{goto B
}
C:if base.B2i32(uint32(l1)<20)==0{goto D
}
E:ak=b+8
al=8725768
am=Fn37997(m,al)
a=m.M
a1= *_i32(a,uint32(ak)+4)
if am==a1{goto F
}
an=0
G:if an==0{goto H
}
I:a7=int32(*_u8(a,uint32(l0)+1075))
if a7&2!=0{goto J
}
a8= *_i32(a,uint32(l0)+1576)
a9= *_i32(a,uint32(l0)+1580)
ba=Fn24798(m,a8,a9)
a=m.M
as=ba
K:if as==0{goto a
}
L:bb= *_i32(a,uint32(b)+8)
bc= *_i32(a,uint32(b)+12)
at=Fn24507(m,l2,bb,bc,E,F)
a=m.M
bd=m.ExcPending
if bd!=0{goto M
}
if at!=0{av=at
goto g
}
a:au= *_i32(a,uint32(h)+4)
if au!=0{h=au
goto h
}
goto f
i: *_i32(a,uint32(d))=i
*_i32(a,uint32(q))=e+i
*_i32(a,uint32(d)+4)=e
r=0
goto j
k: *_i32(a,uint32(s))=t+1
u=0
goto l
m:v=b+4
aA= *_i32(a,uint32(v))
j=aA
N:w=int32(*_u8(a,uint32(j)))
if base.B2i32(w!=32)&base.B2i32(w!=9)==0{goto O
}
k= *_i32(a,uint32(b)+4)
aB=int32(*_u8(a,uint32(k)))
if aB==0{goto a
}
aC=Fn37997(m,k)
a=m.M
E=k
F=aC
goto r
O:x=j+1
*_i32(a,uint32(v))=x
j=x
goto N
n: *_i32(a,uint32(y))=z+1
A=0
goto o
q:D=l+1
*_i32(a,uint32(B))=D
l=D
goto p
t: *_i32(a,uint32(c)+4)=f
I=1
J=n+I
*_i32(a,uint32(c))=J
K=f-I
if K!= -1{f=K
n=J
goto s
}
goto b
v:O=b+8
P=8455890
Q=Fn37997(m,P)
a=m.M
aK= *_i32(a,uint32(O)+4)
if Q==aK{goto P
}
R=0
Q:if R!=0{goto a
}
goto w
P:aL= *_i32(a,uint32(O))
aM=Fn25110(m,aL,P,Q)
a=m.M
R=base.B2i32(aM!=0)
goto Q
x:T=b+8
U=8924402
V=Fn37997(m,U)
a=m.M
aN= *_i32(a,uint32(T)+4)
if V==aN{goto R
}
W=0
S:if W!=0{goto a
}
aQ=int32(*_u8(a,uint32(l0)+2163))
X=aQ
goto y
R:aO= *_i32(a,uint32(T))
aP=Fn25110(m,aO,U,V)
a=m.M
W=base.B2i32(aP!=0)
goto S
z:Y=b+8
Z=8924402
aa=Fn37997(m,Z)
a=m.M
aR= *_i32(a,uint32(Y)+4)
if aa==aR{goto T
}
ab=0
U:if ab!=0{goto a
}
goto A
T:aS= *_i32(a,uint32(Y))
aT=Fn25110(m,aS,Z,aa)
a=m.M
ab=base.B2i32(aT!=0)
goto U
B:ac=b+8
ad=8826541
ae=Fn37997(m,ad)
a=m.M
aV= *_i32(a,uint32(ac)+4)
if ae==aV{goto V
}
af=0
W:if af!=0{goto a
}
goto C
V:aW= *_i32(a,uint32(ac))
aX=Fn25110(m,aW,ad,ae)
a=m.M
af=base.B2i32(aX!=0)
goto W
D:ag=b+8
ah=8857894
ai=Fn37997(m,ah)
a=m.M
aY= *_i32(a,uint32(ag)+4)
if ai==aY{goto X
}
aj=0
Y:if aj!=0{goto a
}
goto E
X:aZ= *_i32(a,uint32(ag))
a0=Fn25110(m,aZ,ah,ai)
a=m.M
aj=base.B2i32(a0!=0)
goto Y
F:a2= *_i32(a,uint32(ak))
a3=Fn25110(m,a2,al,am)
a=m.M
an=base.B2i32(a3!=0)
goto G
H:ao=b+8
ap=8957696
aq=Fn37997(m,ap)
a=m.M
a4= *_i32(a,uint32(ao)+4)
if aq==a4{goto Z
}
ar=0
aa:if ar==0{goto L
}
goto I
Z:a5= *_i32(a,uint32(ao))
a6=Fn25110(m,a5,ap,aq)
a=m.M
ar=base.B2i32(a6!=0)
goto aa
J:as=1
goto K
M:return 0
}
func Fn25242(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,U,c,V,u,i,W,d,f,e,X,Y,v,w,x,y int32
var z,A,Z,aa,B,ab,ac,ad,ae,b,s,af,ag,C,ah,ai int32
var aj,ak,al,am,an,ao,D,ap,aq,E,k,l,ar,F,G,H int32
var as,t,I,j,at,au,J,n,o,av,K,L,N,O,p,q int32
var aw,P,Q,R,r,S,T,g int32
h=0
U=m.G0
c=U-32
m.G0=c
V= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(V+l2<<2+192))
if u==h{g=h
goto b
}
i=u
h:W= *_i32(a,uint32(i))
if W!=27921624{goto d
}
d= *_i32(a,uint32(i)+8)
f= *_i32(a,uint32(d)+4)
e=0
if f==l1{goto i
}
if f==0{b=e
goto a
}
if l1==0{b=e
goto a
}
X=int32(*_u16(a,uint32(f)+20))
Y=int32(*_u16(a,uint32(l1)+20))
if X!=Y{b=e
goto a
}
v=int32(*_u8(a,uint32(f)+22))
w=1
x=v&w
y=int32(*_u8(a,uint32(l1)+22))
if x!=y&w{b=e
goto a
}
if(v^y)&6!=0{b=e
goto a
}
z= *_i32(a,uint32(l1)+4)
A= *_i32(a,uint32(f)+4)
if x==0{goto j
}
aa=Fn37990(m,A,z)
a=m.M
if aa!=0{b=e
goto a
}
k:B= *_i32(a,uint32(f)+16)
ab= *_i32(a,uint32(l1)+16)
if B!=ab{b=e
goto a
}
if B!=0{goto l
}
ac= *_i32(a,uint32(f)+8)
ad= *_i32(a,uint32(l1)+8)
ae=Fn25109(m,ac,ad)
a=m.M
b=base.B2i32(ae!=0)
a:s=b
f:if s==0{goto d
}
af=int32(*_u8(a,uint32(d)+28))
if af&3==0{goto d
}
if l0==0{goto c
}
ag=int32(*_u8(a,uint32(l0)+1075))
if ag&64==0{goto c
}
C= *_i32(a,uint32(l0)+2064)
if C!=0{goto m
}
n:ai= *_i32(a,uint32(i))
aj= *_i32(a,uint32(ai)+8)
if aj<=0{goto c
}
ak= *_i32(a,uint32(l1)+4)
al=int32(*_u16(a,uint32(l1)+20))
am= *_i32(a,uint32(d))
*_i32(a,uint32(c+16))=base.B2i32(am!=0)
*_i32(a,uint32(c)+12)=l3
*_i32(a,uint32(c)+8)=al
*_i32(a,uint32(c)+4)=ak
*_i32(a,uint32(c))=l4
Fn24491(m,l0,i,9092794,c)
a=m.M
an=m.ExcPending
if an!=0{goto o
}
c:ao= *_i32(a,uint32(d)+8)
if ao!=0{g=h
goto b
}
D= *_i32(a,uint32(d))
if D!=0{goto p
}
as= *_i32(a,uint32(d)+24)
t=0
I=l0+1744
q:j= *_i32(a,uint32(I))
if j==0{r=t
goto e
}
at= *_i32(a,uint32(j)+64)
if at!=as{I=j
goto q
}
au=int32(*_u8(a,uint32(j)+68))
if au&3==0{r=t
goto e
}
switch l3-1{case 0:goto r
case 1:goto s
default:r=t
}
e:S=r
t:g=S
b:m.G0=c+32
return g
u:g=h
goto b
d:T= *_i32(a,uint32(i)+4)
if T!=0{i=T
goto h
}
goto u
i:s=1
goto f
j:Z=Fn25109(m,A,z)
a=m.M
if Z!=0{goto k
}
b=e
goto a
l:s=1
goto f
m:ah= *_i32(a,uint32(C)+4)
if ah<=0{goto c
}
goto n
o:return 0
p:switch l3-1{case 0:goto v
case 1:goto w
default:}
g:E= *_i32(a,uint32(D))
if E!=0{goto x
}
y:H=0
z:g=H
goto b
w:aq=int32(*_u8(a,uint32(d)+28))
if aq&2==0{g=h
goto b
}
goto g
v:ap=int32(*_u8(a,uint32(d)+28))
if ap&1!=0{goto g
}
g=h
goto b
x:k=E
l=0
A:ar= *_i32(a,uint32(k)+4)
if l3==ar{goto B
}
F=l
C:G= *_i32(a,uint32(k)+28)
if G!=0{k=G
l=F
goto A
}
goto y
B:if l4==l{H=k
goto z
}
F=l+1
goto C
s:O= *_i32(a,uint32(j)+12)
if O!=0{goto D
}
E:R=0
F:r=R
goto e
r:J= *_i32(a,uint32(j)+8)
if J!=0{goto G
}
H:N=0
I:S=N
goto t
G:n=J
o=0
J:av= *_i32(a,uint32(n)+4)
if 1==av{goto K
}
K=o
L:L= *_i32(a,uint32(n)+28)
if L!=0{n=L
o=K
goto J
}
goto H
K:if l4==o{N=n
goto I
}
K=o+1
goto L
D:p=O
q=0
M:aw= *_i32(a,uint32(p)+4)
if 2==aw{goto N
}
P=q
O:Q= *_i32(a,uint32(p)+28)
if Q!=0{p=Q
q=P
goto M
}
goto E
N:if l4==q{R=p
goto F
}
P=q+1
goto O
}
func Fn25613(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,F,b,j,G,s,c,H,f,I,l,J,t,d,e,K int32
var u,g,v,L,w,h,N,n,O,x,P,Q,R,S,y,z int32
var o,p,q,k,T,U,A,B,C,V,i,W,D int32
var X,Y,E,Z,aa int64
r=0
F=m.G0
b=F-96
m.G0=b
j=Fn18626(m,408)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
s=0
switch l3-713{case 0:goto j
case 1,4,5,6,7,9,11,12,15:f=s
goto e
case 2:goto k
case 3:goto l
case 8:goto m
case 10:c=24172224
goto a
case 13:goto n
case 14:goto o
case 16:goto p
case 17:goto q
case 18:goto r
case 19:goto s
case 20:goto t
case 21:goto u
default:}
switch l3-409{case 0:goto v
default:f=s
case 6:goto w
}
e:if j==0{goto x
}
if f!=0{goto y
}
if l2!=0{d=r
goto f
}
i= -1
c:Fn18622(m,j)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
D=i
z:m.G0=b+96
return D
b:return 0
a:H= *_i32(a,uint32(c))
f=H
goto e
l:c=24172336
goto a
k:c=24172328
goto a
w:c=24172320
goto a
j:c=24172312
goto a
v:c=24172304
goto a
t:c=24172296
goto a
r:c=24172288
goto a
p:c=24172280
goto a
n:c=24172272
goto a
m:c=24172264
goto a
u:c=24172256
goto a
s:c=24172248
goto a
q:c=24172240
goto a
o:c=24172232
goto a
x:D= -1
goto z
g:Fn18831(m,C,l2,9127305,843)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
i=B
goto c
A:A= -1
if e==0{i=A
goto c
}
B=A
C=e
goto g
d:T=Fn37997(m,f)
a=m.M
Fn18831(m,p,T,9127305,840)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if o!=0{B=k
C=q
goto g
}
i=k
goto c
f:e=Fn18826(m,l2,9127305,811)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if d==0{goto h
}
if e==0{goto h
}
u=Fn37997(m,f)
a=m.M
if u!=0{goto B
}
C:if l2!=0{goto D
}
E:g=b+32
v=0
if d==v{w=v
goto F
}
L=Fn37997(m,d)
a=m.M
w=L
F: *_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=w
*_i32(a,uint32(g)+8)=d
*_i32(a,uint32(g)+4)=4
*_i32(a,uint32(g))=8687675
h=b+12
*_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=l2
*_i32(a,uint32(h)+8)=e
*_i32(a,uint32(h)+4)=5
*_i32(a,uint32(h))=9137268
N= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=N
X= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=X
Y= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=Y
n=b+12
*_i32(a,uint32(n)+16)=0
E=0
*_i64(a,uint32(n)+8)=E
*_i64(a,uint32(n))=E
O= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=O
Z= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=Z
aa= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=aa
x=1
P=Fn18616(m,j)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P<=0{z=x
goto i
}
R=Fn18617(m,j,l0,134,b+32)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R!=1{goto G
}
y=0
H:o=x
p=d
q=e
k=y
goto d
y:I=Fn37997(m,f)
a=m.M
l=Fn18827(m,I+1,9127305,807)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if l2!=0{d=l
goto f
}
t= -1
if l!=0{o=0
p=l
q=r
k=t
goto d
}
i=t
goto c
i:o=z
p=d
q=e
k= -1
goto d
h:if d==0{goto A
}
z=base.B2i32(e!=0)
goto i
B:base.MemoryCopy(m,d,f,u)
goto C
D:base.MemoryCopy(m,e,l1,l2)
goto E
G:y= -1
goto H
}
func Fn25782(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,F,f,g,h,j,k,l,n,o,G,H,p,q,e,r int32
var s,I,t,u,v,J,K,w,x,c,y,i,L,z,A,B int32
var N,C,D,E,O,P,d int32
b=int32(*_i8(a,uint32(l0)))
if 0<=b{goto b
}
f=1
if uint32(b)<4294967232{d=f
goto a
}
g=l2&32767-l2&32768+16777216
h=b&255
if uint32(b)<=4294967263{goto c
}
if uint32(b)<=4294967279{goto d
}
if 4294967287<uint32(b){d=f
goto a
}
if l1<4{d=l1
goto a
}
w=18
x=int32(*_u8(a,uint32(l0)+3))
c=63
y=h<<(uint(w)%32)&1835008+g+x&c
i=192
L=y&c|x&i
*_u8(a,uint32(l0)+3)=uint8(L)
z=int32(*_u8(a,uint32(l0)+2))
A=6
B=y+z&c<<(uint(A)%32)
N=int32(uint32(B)>>(uint(A)%32))&c|z&i
*_u8(a,uint32(l0)+2)=uint8(N)
C=int32(*_u8(a,uint32(l0)+1))
D=12
E=B+C&c<<(uint(D)%32)
O=int32(uint32(E)>>(uint(D)%32))&c|C&i
*_u8(a,uint32(l0)+1)=uint8(O)
P=int32(uint32(E)>>(uint(w)%32))&7|240
*_u8(a,uint32(l0))=uint8(P)
d=4
a:return d
b:F=(l2+b)&127
*_u8(a,uint32(l0))=uint8(F)
return 1
c:if l1<2{d=f
goto a
}
j=6
k=int32(*_u8(a,uint32(l0)+1))
l=63
n=h<<(uint(j)%32)&1984|k&l+g
o=192
G=n&l|k&o
*_u8(a,uint32(l0)+1)=uint8(G)
H=int32(uint32(n)>>(uint(j)%32))&31|o
*_u8(a,uint32(l0))=uint8(H)
return 2
d:if l1<3{d=l1
goto a
}
p=12
q=int32(*_u8(a,uint32(l0)+2))
e=63
r=h<<(uint(p)%32)&61440+g+q&e
s=192
I=r&e|q&s
*_u8(a,uint32(l0)+2)=uint8(I)
t=int32(*_u8(a,uint32(l0)+1))
u=6
v=r+t&e<<(uint(u)%32)
J=int32(uint32(v)>>(uint(u)%32))&e|t&s
*_u8(a,uint32(l0)+1)=uint8(J)
K=int32(uint32(v)>>(uint(p)%32))&15|224
*_u8(a,uint32(l0))=uint8(K)
return 3
}
func Fn25968(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var x,P,b,Q,R,S,c,p,q,y,T,e,U,V,W,X int32
var Y,Z,z,A,aa,i,ab,ac,B,ad,ae,af,C,ag,ah,ai int32
var D,E,F,r,G,aj,ak,s,j,al,am,H,an,ao,ap,I int32
var aq,ar,as,f,at,au,k,t,u,av,aw,J,ax,l,ay,az int32
var aA,aB,K,L,aC,d,aD,g,aE,aF,n,v,w,aG,aH,N int32
var aI,o,O,aJ,h int32
var aK int64
x=0
P=m.G0
b=P-48
m.G0=b
Q= *_i32(a,uint32(l0)+20)
if Q!=0{goto l
}
m:S= *_i32(a,uint32(l1)+8)
if S==0{goto c
}
c=l2+136
p=l0+144
q=x
y=x
n:T= *_i32(a,uint32(l1))
e= *_i32(a,uint32(T+q))
U= *_i32(a,uint32(e)+12)
if U==0{goto a
}
V= *_i32(a,uint32(e)+168)
if V!=0{goto a
}
if l3!=0{goto o
}
p:X= *_i32(a,uint32(l0)+20)
if X!=0{goto e
}
Y= *_i32(a,uint32(e)+8)
if Y!=1718188101{goto e
}
Z= *_i32(a,uint32(l0)+400)
z=0
A=Fn25966(m,e,Z,b+40,z,z,p)
a=m.M
aa=m.ExcPending
if aa!=0{goto d
}
if A!=0{h=A
goto b
}
aK= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+12)=aK
i=b+20
*_i32(a,uint32(i)+16)=8678204
*_i32(a,uint32(i)+12)=p
*_i64(a,uint32(i)+4)=0
*_i32(a,uint32(i))=b+12
ab=Fn26004(m,b+20,b+8)
a=m.M
ac=m.ExcPending
if ac!=0{goto d
}
if ab==0{goto q
}
B=b+20
ad= *_i32(a,uint32(B))
ae= *_i32(a,uint32(ad))
af= *_i32(a,uint32(B)+4)
C=b+20
ag= *_i32(a,uint32(C))
ah= *_i32(a,uint32(ag)+4)
ai= *_i32(a,uint32(C)+4)
D=ah-ai
E=b+4
F=0
*_i32(a,uint32(E))=F
if uint32(D)<5{goto r
}
r=F
s:G=ae+af+r
aj= *_i32(a,uint32(G))
if aj==704662861{goto f
}
ak= *_i32(a,uint32(G))
if ak==2771273{goto f
}
s=r+1
*_i32(a,uint32(E))=s
if s!=D-4{r=s
goto s
}
j=17
g:if j!=0{h=j
goto b
}
al= *_i32(a,uint32(b)+8)
am= *_i32(a,uint32(b)+4)
if al!=am{goto t
}
H=b+20
an= *_i32(a,uint32(H))
ao= *_i32(a,uint32(an))
ap= *_i32(a,uint32(H)+4)
I=b+20
aq= *_i32(a,uint32(I))
ar= *_i32(a,uint32(aq)+4)
as= *_i32(a,uint32(I)+4)
f=ar-as
if f!=0{goto u
}
ax= *_i32(a,uint32(c))
Fn38023(m,ax)
a=m.M
*_i64(a,uint32(c))=0
v:l=0
h:if l==0{goto a
}
h=l
b:m.G0=b+48
return h
c:h=0
goto b
l:R= *_i32(a,uint32(l0)+24)
if R!=0{goto c
}
goto m
a:O=y+1
aJ= *_i32(a,uint32(l1)+8)
if uint32(O)<uint32(aJ){q=q+4
y=O
goto n
}
goto c
o:W= *_i32(a,uint32(e)+148)
if W!=l3{goto a
}
goto p
e:ay= *_i32(a,uint32(l0)+24)
if ay!=0{goto a
}
az= *_i32(a,uint32(e)+8)
if az!=1701669229{goto a
}
aA=Fn37990(m,e+28,8791107)
a=m.M
if aA!=0{goto a
}
aB= *_i32(a,uint32(l0)+400)
K=0
L=Fn25966(m,e,aB,b+20,K,K,p)
a=m.M
aC=m.ExcPending
if aC!=0{goto d
}
if L!=0{h=L
goto b
}
d=l2+144
aD= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(b)+24)
if g!=0{goto w
}
aI= *_i32(a,uint32(d))
Fn38023(m,aI)
a=m.M
*_i64(a,uint32(d))=0
x:o=0
i:if o!=0{h=o
goto b
}
goto a
d:return 0
q:h=17
goto b
r:j=17
goto g
f:j=0
goto g
t:h=17
goto b
u:at= *_i32(a,uint32(c)+4)
if f==at{goto y
}
k=Fn25953(m,f)
a=m.M
if k==0{goto z
}
t= *_i32(a,uint32(c)+4)
if t==0{goto j
}
if uint32(t)<uint32(f){goto A
}
u=f
B:if u==0{goto j
}
av= *_i32(a,uint32(c))
base.MemoryCopy(m,k,av,u)
j:aw= *_i32(a,uint32(c))
Fn38023(m,aw)
a=m.M
*_i32(a,uint32(c)+4)=f
*_i32(a,uint32(c))=k
J=k
C:if f==0{goto v
}
base.MemoryCopy(m,J,ao+ap,f)
l=0
goto h
y:au= *_i32(a,uint32(c))
J=au
goto C
z:l=26
goto h
A:u=t
goto B
w:aE= *_i32(a,uint32(d)+4)
if g==aE{goto D
}
n=Fn25953(m,g)
a=m.M
if n==0{goto E
}
v= *_i32(a,uint32(d)+4)
if v==0{goto k
}
if uint32(v)<uint32(g){goto F
}
w=g
G:if w==0{goto k
}
aG= *_i32(a,uint32(d))
base.MemoryCopy(m,n,aG,w)
k:aH= *_i32(a,uint32(d))
Fn38023(m,aH)
a=m.M
*_i32(a,uint32(d)+4)=g
*_i32(a,uint32(d))=n
N=n
H:if g==0{goto x
}
base.MemoryCopy(m,N,aD,g)
o=0
goto i
D:aF= *_i32(a,uint32(d))
N=aF
goto H
E:o=26
goto i
F:w=v
goto G
}
func Fn25988(m*base.Module,l0 int32){a:=m.M
var k,l,n,d,P,Q,o,b,R,p,c,e,q,f,r,s int32
var t,u,v,w,x,y,z,A,B,g,C,D,E,F,S,T int32
var U,G,H,h,I,J,i,V,W,K,L,X,j,N,Y,O int32
k=0
l= *_i32(a,uint32(l0)+28)
if 9<=uint32(l){goto b
}
F= *_i32(a,uint32(l0)+4)
if F==0{goto a
}
S= *_i32(a,uint32(l0)+32)
T= *_i32(a,uint32(l0)+40)
U= *_i32(a,uint32(l0))
G=F
H=U
h=S+T
I=k
c:if H!=0{goto d
}
j=G
N=0
e:Y= *_i32(a,uint32(l0)+36)
O=I+1
if uint32(O)<uint32(j){G=j
H=N
h=h+Y
I=O
goto c
}
a:return
b:n= *_i32(a,uint32(l0)+4)
if n==0{goto a
}
d= *_i32(a,uint32(l0))
if d==0{goto a
}
P= *_i32(a,uint32(l0)+32)
Q= *_i32(a,uint32(l0)+40)
o= -1
b=int32(int64(o<<(uint(l)%32))^int64(o))
R= *_i32(a,uint32(l0)+36)
p=d&7
c= *_i32(a,uint32(l0)+44)
e=P+Q
q=k
f:if base.B2i32(uint32(d)<8)==0{goto g
}
B=e
h:g=B
C=p
i: *_u16(a,uint32(g))=uint16(b)
D=C-1
if D!=0{g=c+g
C=D
goto i
}
j:E=q+1
if E!=n{e=e+R
q=E
goto f
}
goto a
g:f=e
r=d& -8
k: *_u16(a,uint32(f))=uint16(b)
s=c+f
*_u16(a,uint32(s))=uint16(b)
t=c+s
*_u16(a,uint32(t))=uint16(b)
u=c+t
*_u16(a,uint32(u))=uint16(b)
v=c+u
*_u16(a,uint32(v))=uint16(b)
w=c+v
*_u16(a,uint32(w))=uint16(b)
x=c+w
*_u16(a,uint32(x))=uint16(b)
y=c+x
*_u16(a,uint32(y))=uint16(b)
z=c+y
A=r-8
if A!=0{f=z
r=A
goto k
}
if p==0{goto j
}
B=z
goto h
d:J=0
i=h
l:V=255
*_u8(a,uint32(i))=uint8(V)
W= *_i32(a,uint32(l0)+44)
K=J+1
L= *_i32(a,uint32(l0))
if uint32(K)<uint32(L){J=K
i=i+W
goto l
}
X= *_i32(a,uint32(l0)+4)
j=X
N=L
goto e
}
func Fn26887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var I,J,j,K,k,l,n,h,o,L,N,p,O,P,q,r int32
var s,t,c,d,e,u,f,Q,b,v,w,x,g,R,i,y int32
var z,A,B,S,T,U,C,D,E,F,G,V,W,X,H int32
I= *_i32(a,uint32(l0)+480)
J= *_i32(a,uint32(l0)+484)
*_i32(a,uint32(l2)+560)=base.B2i32(l6==0)
j= *_i32(a,uint32(l0)+uint32(_consts[133]))
K=int32(*_u8(a,uint32(j)+77))
if K!=0{k=1
}else{k=3
}
l=16
n=l6<<4+l
h=1
o=base.I32_div_s(I+15,l)
L=base.B2i32(l6==o-h)
if l6==o-h{p=h
}else{N= *_i32(a,uint32(l0)+480)
p=base.B2i32(n==N)
}
*_i32(a,uint32(l2)+568)=p
*_i32(a,uint32(l2))=l4
O= *_i32(a,uint32(l0)+uint32(_consts[134]))
*_i32(a,uint32(l2)+576)=O
P= *_i32(a,uint32(j)+72)
*_i32(a,uint32(l2)+580)=P-8
q=0
base.MemoryFill(m,l2+596,q,int32(2048))
r=2
s=l6<<1&r
t=s^r
c=l2+16
d=l3
e=q
for{if e!=k*1336{u= *_i32(a,uint32(d))
f=l1+e
Q= *_i32(a,uint32(f+20))
b=(J<<2+12)& -16>>(uint(Q)%32)
*_i32(a,uint32(c))=u+b<<3
if L==0{v=u+b*s<<1
w=f+28
x= *_i32(a,uint32(w))
g=2
R= *_i32(a,uint32(f+24))
i=n<<(uint(g-R)%32)
y=i-g
z=0
A=f+44
B= *_i32(a,uint32(A))
S= *_i32(a,uint32(l0)+uint32(_consts[133]))
T=int32(*_u8(a,uint32(S)+76))
if T!=0{Fn26885(m,v,b,x,y,z,B,g,b)
a=m.M
}else{Fn26884(m,v,b,x,y,z,B,g,b)
a=m.M
}
U= *_i32(a,uint32(d))
*_i32(a,uint32(c-12))=U+b*t<<1
C= *_i32(a,uint32(c))
D= *_i32(a,uint32(w))
E=0
F= *_i32(a,uint32(A))
G=2
V= *_i32(a,uint32(l0)+uint32(_consts[133]))
W=int32(*_u8(a,uint32(V)+76))
if W!=0{Fn26885(m,C,b,D,i,E,F,G,b)
a=m.M
}else{Fn26884(m,C,b,D,i,E,F,G,b)
a=m.M
}
}else{X= *_i32(a,uint32(d))
*_i32(a,uint32(c-12))=X+b*t<<1
}
H=4
c=c+H
d=d+H
e=e+1336
continue
}
break
break
}
return
}
func Fn26995(m*base.Module,l0 int32){a:=m.M
var o,b,p,O,c,P,q,Q,r,s,t,R,g,j,S,T int32
var k,d,h,u,v,w,U,e,V,x,W,X,y,Y,i,Z int32
var aa,z,A,ab,B,C,ac,l,ad,ae,D,E,af,F,G,ag int32
var f,ah,ai,H,I,aj,J,K,L,ak,n,N,al int32
_,_=Y,al
o=m.G0
b=o+ -64
m.G0=b
p= *_i32(a,uint32(l0)+uint32(_consts[133]))
O= *_i32(a,uint32(p)+40)
if O==0{goto a
}
c=p+40
P= *_i32(a,uint32(l0)+480)
q=1
Q= *_i32(a,uint32(l0)+512)
r=(P>>(uint(q)%32)+16)*(Q>>(uint(q)%32))
s=0
if s<r{goto e
}
t=s
f:R= *_i32(a,uint32(l0)+uint32(_consts[135]))
g=R
j=t
g:if j!=0{goto h
}
T= *_i32(a,uint32(l0)+216)
k= *_i32(a,uint32(T)+4)
d=1
h=0
i:if d==8{goto j
}
v=0
if 7<uint32((d-1)&255){e=v
goto c
}
w= *_i32(a,uint32(l0+d<<2+216))
if w== -1{e=v
goto c
}
U= *_i32(a,uint32(l0+w<<2+396))
e=U
c:if e!=0{goto k
}
x=0
l: *_i32(a,uint32(b+h))=x
*_i32(a,uint32(o+-32+h))=e
d=d+1
h=h+4
goto i
a:m.G0=b- -64
return
e:t=r
goto f
h: *_i32(a,uint32(g))= -2147450880
S=0
*_u8(a,uint32(g+4))=uint8(S)
g=g+8
j=j-1
goto g
b:Z= *_i32(a,uint32(b)+16)
aa= *_i32(a,uint32(c))
if aa==0{goto m
}
z=Z-k
A=1
ab= *_i32(a,uint32(c)+4)
B=A<<(uint(ab)%32)
C=z&(B-A)-B&z
n:if 0<C{goto o
}
l=i
p:ad= *_i32(a,uint32(b)+20)
ae= *_i32(a,uint32(c))
if ae==0{goto q
}
D=ad-k
E=1
af= *_i32(a,uint32(c)+4)
F=E<<(uint(af)%32)
G=D&(F-E)-F&D
r:if 0<G{goto s
}
f=l
t:ah= *_i32(a,uint32(b)+24)
ai= *_i32(a,uint32(c))
if ai==0{goto u
}
H=ah-k
I=1
aj= *_i32(a,uint32(c)+4)
J=I<<(uint(aj)%32)
K=H&(J-I)-J&H
v:if K<=0{n=f
goto d
}
if f<0{n=f
goto d
}
L=0
ak=Fn26996(m,l0,7,L)
a=m.M
if ak==L{goto w
}
n=f-1
d:if n<0{goto a
}
w:N=2
al=Fn26996(m,l0,N,N)
a=m.M
goto a
x:W= *_i32(a,uint32(u)+32)
X= *_i32(a,uint32(b)+12)
if W==X{goto y
}
y=1
Y=Fn26996(m,l0,y,2)
a=m.M
i=y
goto b
j:u= *_i32(a,uint32(b)+32)
if u!=0{goto x
}
i=2
goto b
k:V= *_i32(a,uint32(e)+4)
x=V
goto l
y:i=1
goto b
m:C=0
goto n
o:ac=Fn26996(m,l0,5,0)
a=m.M
l=i-ac
goto p
q:G=0
goto r
s:ag=Fn26996(m,l0,6,0)
a=m.M
f=l-ag
goto t
u:K=0
goto v
}
func Fn27240(m*base.Module,l0 int32){a:=m.M
var p,q,i,r,s,t,u,v,w,d,b,j,c,h,x,y int32
var z,A,B,k,C,D,e,E,F,G,H,l,I,J,K,n int32
var o,f,g,L int32
base.MemoryCopy(m,l0+257552,l0+381960,int32(48))
p= *_i32(a,uint32(l0)+uint32(_consts[136]))
*_i32(a,uint32(l0)+uint32(_consts[137]))=p
q= *_i32(a,uint32(l0)+uint32(_consts[138]))
*_i32(a,uint32(l0)+uint32(_consts[139]))=q
i=64
base.MemoryCopy(m,l0+257952,l0+382072,i)
base.MemoryCopy(m,l0+258016,l0+382136,i)
r= *_i32(a,uint32(l0)+uint32(_consts[140]))
*_i32(a,uint32(l0)+uint32(_consts[141]))=r
base.MemoryCopy(m,l0+383424,l0+382360,int32(712))
s= *_i32(a,uint32(l0))
base.MemoryCopy(m,s+69512,l0+383072,int32(76))
t= *_i32(a,uint32(l0)+uint32(_consts[142]))
*_i32(a,uint32(l0)+uint32(_consts[143]))=t
u= *_i32(a,uint32(l0)+uint32(_consts[144]))
*_i32(a,uint32(l0)+uint32(_consts[145]))=u
v=int32(*_u8(a,uint32(l0)+uint32(_consts[146])))
if v&253==0{goto c
}
w=int32(*_u8(a,uint32(l0)+uint32(_consts[147])))
d=261936
b=1
f:if d==261964{goto c
}
j=l0+d
c= *_i32(a,uint32(j))
if d!=261948{f=1
g=b
goto b
}
h=0
x= *_i32(a,uint32(l0)+uint32(_consts[148]))
if x!=0{e=h
goto a
}
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+uint32(_consts[149]))
if z!=0{goto g
}
h:B= *_i32(a,uint32(l0)+uint32(_consts[151]))
if B!=0{e=h
goto a
}
k=1
C=int32(*_u8(a,uint32(l0)+uint32(_consts[150])))
if C==k{e=k
goto a
}
D= *_i32(a,uint32(l0)+uint32(_consts[152]))
e=base.B2i32(1<D)
a:if e==0{goto d
}
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E)+uint32(_consts[153]))
if F!=0{goto d
}
if c==0{f=b
g=b
goto b
}
G= *_i32(a,uint32(c)+1244)
H= *_i32(a,uint32(l0)+uint32(_consts[154]))
l= *_i32(a,uint32(l0+244140+H<<2))
I= *_i32(a,uint32(l)+1244)
if G==I{goto i
}
n=0
j:o=n|w
f=o
g=o
b:if c==0{goto e
}
if f&1==0{goto e
}
*_i32(a,uint32(j))=0
L= *_i32(a,uint32(c))
*_i32(a,uint32(c))=L-1
e:d=d+4
b=g
goto f
c:return
d:f=b
g=b
goto b
g:A=int32(*_u8(a,uint32(l0)+uint32(_consts[150])))
if A!=1{e=h
goto a
}
goto h
i:J= *_i32(a,uint32(c)+1252)
K= *_i32(a,uint32(l)+1252)
n=base.B2i32(J==K)
goto j
}
func Fn29249(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){d:=m.M
var e,s,t,u,f,v,w,a,b,g,h,i,j,C,k,l int32
var n,D,x,y,z,c,o,p,A,B,q,r,E int32
e=0
if e<l5{s=l5
}else{s=e
}
t=0
if t<l4{u=l4
}else{u=t
}
f=0-l7
v=1
w=l2-l7
a=l0
b=w
g=e
h=l2+l4
i=l0+l10*(l4-v)
j=l2
for{if g!=s{if l7!=0{C=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
base.MemoryFill(m,b,C,l7)
}else{}
if l10==v{if l4==0{}else{base.MemoryCopy(m,l7+b,a,l4)
}
}else{k=u
l=a
n=j
for{if k==0{break
}
D=int32(*(*uint8)(unsafe.Add(d,uint32(l))))
*(*uint8)(unsafe.Add(d,uint32(n)))=uint8(D)
x=1
k=k-x
l=l+2
n=n+x
continue
break
}
}
if l9!=0{E=int32(*(*uint8)(unsafe.Add(d,uint32(i))))
base.MemoryFill(m,h,E,l9)
}else{}
a=a+l1
b=l3+b
g=g+1
h=l3+h
i=l1+i
j=l3+j
continue
}
break
break
}
y=0
if y<l6{z=l6
}else{z=y
}
c=l4+l7+l9
o=z
p=l2-l3*l6+f
for{if o==0{break
}
if c!=0{base.MemoryCopy(m,p,w,c)
}else{}
o=o-1
p=l3+p
continue
break
}
A=0
if A<l8{B=l8
}else{B=A
}
q=B
r=l2+l3*l5+f
for{if q==0{break
}
if c!=0{base.MemoryCopy(m,r,l2+(l5-1)*l3+f,c)
}else{}
q=q-1
r=l3+r
continue
break
}
return
}
func Fn30316(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,l,V,c,s,t,d,u,v,w,n,o,p,q,x,e int32
var y,z,A,B,C,D,f,b,E,F,G,g,H,I,h,J int32
var i,j,K,L,N,O,P,Q,R,S,W,T,r,X,U,Y int32
var Z,aa int32
k=int32(*_i16(a,uint32(l2)))
l=int32(*_i16(a,uint32(l3)))
*_i32(a,uint32(l4))=k-l
V= *_i32(a,uint32(l0)+360)
c=l5-1
if c==0{}else{s=c&3
if s!=0{t=l4
d=0
u=k
v=l
w=c
for{n=t+4
o=2
p=int32(*_i16(a,uint32(l3+d+o)))
q=int32(*_i16(a,uint32(l2+d+o)))
*_i32(a,uint32(n))=v-(u+p)+q
x=w-1
e=d+o
if s<<1!=e{t=n
d=e
u=q
v=p
w=x
continue
}
break
break
}
y=l2+e
z=l3+e
A=n
B=q
C=p
D=x
}else{y=l2
z=l3
A=l4
B=k
C=l
D=c
}
if uint32(l5-2)<3{}else{f=0
b=A+16
E=B
F=C
G=D
for{g=z+f
H=2
I=int32(*_i16(a,uint32(g+H)))
h=y+f
J=int32(*_i16(a,uint32(h+H)))
*_i32(a,uint32(b-12))=F-(E+I)+J
i=8
j=4
K=int32(*_i16(a,uint32(g+j)))
L=int32(*_i16(a,uint32(h+j)))
*_i32(a,uint32(b-i))=I-(J+K)+L
N=6
O=int32(*_i16(a,uint32(g+N)))
P=int32(*_i16(a,uint32(h+N)))
*_i32(a,uint32(b-j))=K-(L+O)+P
Q=int32(*_i16(a,uint32(h+i)))
R=int32(*_i16(a,uint32(g+i)))
*_i32(a,uint32(b))=Q+(O-(P+R))
S=G-j
if S!=0{f=f+i
b=b+16
E=Q
F=R
G=S
continue
}
break
break
}
}
}
W= *_i32(a,uint32(l0)+200)
if W==0{}else{T=V+l1<<2
r=T+52
X= *_i32(a,uint32(r))
U=X-1
*_i32(a,uint32(r))=U
if U!=0{}else{Y= *_i32(a,uint32(l0)+200)
Z= *_i32(a,uint32(l0)+264)
aa=base.I32_div_u_s(Y,Z)
*_i32(a,uint32(r))=aa
*_i32(a,uint32(T+12))=19174
}
}
return
}
func Fn30326(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,l,V,c,s,t,d,u,v,w,n,o,p,q,x,e int32
var y,z,A,B,C,D,f,b,E,F,G,g,H,I,h,J int32
var i,j,K,L,N,O,P,Q,R,S,W,T,r,X,U,Y int32
var Z,aa int32
k=int32(*_u16(a,uint32(l2)))
l=int32(*_u16(a,uint32(l3)))
*_i32(a,uint32(l4))=k-l
V= *_i32(a,uint32(l0)+360)
c=l5-1
if c==0{}else{s=c&3
if s!=0{t=l4
d=0
u=k
v=l
w=c
for{n=t+4
o=2
p=int32(*_u16(a,uint32(l3+d+o)))
q=int32(*_u16(a,uint32(l2+d+o)))
*_i32(a,uint32(n))=v-(u+p)+q
x=w-1
e=d+o
if s<<1!=e{t=n
d=e
u=q
v=p
w=x
continue
}
break
break
}
y=l2+e
z=l3+e
A=n
B=q
C=p
D=x
}else{y=l2
z=l3
A=l4
B=k
C=l
D=c
}
if uint32(l5-2)<3{}else{f=0
b=A+16
E=B
F=C
G=D
for{g=z+f
H=2
I=int32(*_u16(a,uint32(g+H)))
h=y+f
J=int32(*_u16(a,uint32(h+H)))
*_i32(a,uint32(b-12))=F-(E+I)+J
i=8
j=4
K=int32(*_u16(a,uint32(g+j)))
L=int32(*_u16(a,uint32(h+j)))
*_i32(a,uint32(b-i))=I-(J+K)+L
N=6
O=int32(*_u16(a,uint32(g+N)))
P=int32(*_u16(a,uint32(h+N)))
*_i32(a,uint32(b-j))=K-(L+O)+P
Q=int32(*_u16(a,uint32(h+i)))
R=int32(*_u16(a,uint32(g+i)))
*_i32(a,uint32(b))=Q+(O-(P+R))
S=G-j
if S!=0{f=f+i
b=b+16
E=Q
F=R
G=S
continue
}
break
break
}
}
}
W= *_i32(a,uint32(l0)+200)
if W==0{}else{T=V+l1<<2
r=T+52
X= *_i32(a,uint32(r))
U=X-1
*_i32(a,uint32(r))=U
if U!=0{}else{Y= *_i32(a,uint32(l0)+200)
Z= *_i32(a,uint32(l0)+264)
aa=base.I32_div_u_s(Y,Z)
*_i32(a,uint32(r))=aa
*_i32(a,uint32(T+12))=19185
}
}
return
}
func Fn30480(m*base.Module,l0 int32){a:=m.M
var h,s,t,u,e,i,v,w,j,x,k,y,z,A,B,C int32
var D,E,F,G,d,l,b,n,c,f,o,g,p,q,H,r int32
var I int32
h=0
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
m.G0=u-32
e= *_i32(a,uint32(l0)+448)
i= *_i32(a,uint32(l0)+400)
if uint32(i-8)<4294967289{goto a
}
v= *_i32(a,uint32(l0)+404)
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+408)
if w!=0{goto a
}
j= *_i32(a,uint32(l0)+412)
if j<0{goto a
}
x= *_i32(a,uint32(l0)+212)
if j<x{goto d
}
a:k= *_i32(a,uint32(l0))
*_i32(a,uint32(k)+24)=i
*_i32(a,uint32(k)+20)=16
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(l0)+404)
*_i32(a,uint32(y)+28)=z
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(l0)+408)
*_i32(a,uint32(A)+32)=B
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(l0)+412)
*_i32(a,uint32(C)+36)=D
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E))
m.T0[F].(func(*base.Module,int32))(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
d:d= *_i32(a,uint32(l0)+36)
if d<=0{goto b
}
l=d&7
if 8<=uint32(d){goto f
}
o=h
g:g=o<<2+e+96
p=l
h: *_i32(a,uint32(g))=19358
q=p-1
if q!=0{g=g+4
p=q
goto h
}
b:H= *_i32(a,uint32(l0)+412)
if H!=0{goto i
}
r=19360
j: *_i32(a,uint32(e)+136)=r
I=m.G0
m.G0=I+32
return
c:base.Wasm_trap_unreachable()
for{}
e:return
f:b=e
n=h
k:c=19358
*_i32(a,uint32(b+124))=c
*_i32(a,uint32(b+120))=c
*_i32(a,uint32(b+116))=c
*_i32(a,uint32(b+112))=c
*_i32(a,uint32(b+108))=c
*_i32(a,uint32(b+104))=c
*_i32(a,uint32(b+100))=c
*_i32(a,uint32(b+96))=c
f=n+8
if d&2147483640!=f{b=b+32
n=f
goto k
}
if l==0{goto b
}
o=f
goto g
i:r=19359
goto j
}
func Fn30491(m*base.Module,l0 int32){a:=m.M
var h,s,t,u,e,i,v,w,j,x,k,y,z,A,B,C int32
var D,E,F,G,d,l,b,n,c,f,o,g,p,q,H,r int32
var I int32
h=0
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
m.G0=u-32
e= *_i32(a,uint32(l0)+448)
i= *_i32(a,uint32(l0)+400)
if uint32(i-8)<4294967289{goto a
}
v= *_i32(a,uint32(l0)+404)
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+408)
if w!=0{goto a
}
j= *_i32(a,uint32(l0)+412)
if j<0{goto a
}
x= *_i32(a,uint32(l0)+212)
if j<x{goto d
}
a:k= *_i32(a,uint32(l0))
*_i32(a,uint32(k)+24)=i
*_i32(a,uint32(k)+20)=16
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(l0)+404)
*_i32(a,uint32(y)+28)=z
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(l0)+408)
*_i32(a,uint32(A)+32)=B
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(l0)+412)
*_i32(a,uint32(C)+36)=D
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E))
m.T0[F].(func(*base.Module,int32))(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
d:d= *_i32(a,uint32(l0)+36)
if d<=0{goto b
}
l=d&7
if 8<=uint32(d){goto f
}
o=h
g:g=o<<2+e+96
p=l
h: *_i32(a,uint32(g))=19369
q=p-1
if q!=0{g=g+4
p=q
goto h
}
b:H= *_i32(a,uint32(l0)+412)
if H!=0{goto i
}
r=19371
j: *_i32(a,uint32(e)+136)=r
I=m.G0
m.G0=I+32
return
c:base.Wasm_trap_unreachable()
for{}
e:return
f:b=e
n=h
k:c=19369
*_i32(a,uint32(b+124))=c
*_i32(a,uint32(b+120))=c
*_i32(a,uint32(b+116))=c
*_i32(a,uint32(b+112))=c
*_i32(a,uint32(b+108))=c
*_i32(a,uint32(b+104))=c
*_i32(a,uint32(b+100))=c
*_i32(a,uint32(b+96))=c
f=n+8
if d&2147483640!=f{b=b+32
n=f
goto k
}
if l==0{goto b
}
o=f
goto g
i:r=19370
goto j
}
func Fn30495(m*base.Module,l0 int32){a:=m.M
var h,s,t,u,e,i,v,w,j,x,k,y,z,A,B,C int32
var D,E,F,G,d,l,b,n,c,f,o,g,p,q,H,r int32
var I int32
h=0
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
m.G0=u-32
e= *_i32(a,uint32(l0)+448)
i= *_i32(a,uint32(l0)+400)
if uint32(i-8)<4294967289{goto a
}
v= *_i32(a,uint32(l0)+404)
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+408)
if w!=0{goto a
}
j= *_i32(a,uint32(l0)+412)
if j<0{goto a
}
x= *_i32(a,uint32(l0)+212)
if j<x{goto d
}
a:k= *_i32(a,uint32(l0))
*_i32(a,uint32(k)+24)=i
*_i32(a,uint32(k)+20)=16
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(l0)+404)
*_i32(a,uint32(y)+28)=z
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(l0)+408)
*_i32(a,uint32(A)+32)=B
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(l0)+412)
*_i32(a,uint32(C)+36)=D
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E))
m.T0[F].(func(*base.Module,int32))(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
d:d= *_i32(a,uint32(l0)+36)
if d<=0{goto b
}
l=d&7
if 8<=uint32(d){goto f
}
o=h
g:g=o<<2+e+96
p=l
h: *_i32(a,uint32(g))=19380
q=p-1
if q!=0{g=g+4
p=q
goto h
}
b:H= *_i32(a,uint32(l0)+412)
if H!=0{goto i
}
r=19382
j: *_i32(a,uint32(e)+136)=r
I=m.G0
m.G0=I+32
return
c:base.Wasm_trap_unreachable()
for{}
e:return
f:b=e
n=h
k:c=19380
*_i32(a,uint32(b+124))=c
*_i32(a,uint32(b+120))=c
*_i32(a,uint32(b+116))=c
*_i32(a,uint32(b+112))=c
*_i32(a,uint32(b+108))=c
*_i32(a,uint32(b+104))=c
*_i32(a,uint32(b+100))=c
*_i32(a,uint32(b+96))=c
f=n+8
if d&2147483640!=f{b=b+32
n=f
goto k
}
if l==0{goto b
}
o=f
goto g
i:r=19381
goto j
}
func Fn30682(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,c,e,q,f,J,K,L,N,O,P,g,h,i,r,Q int32
var R,d,j,k,s,l,n,S,b,T,U,V,W,X,Y,Z int32
var aa,ab,t,u,v,w,x,y,z,A,o,B,C,D,E,F int32
var G,H,I int32
p=0
if l3<=p{goto a
}
c= *_i32(a,uint32(l0)+460)
e= *_i32(a,uint32(c)+52)
q= *_i32(a,uint32(l0)+112)
if q!=0{goto b
}
x=l3&7
if 8<=uint32(l3){goto c
}
C=e
d:D=x
E=C
e:F=1
G=(E+F)&15
H=D-F
if H!=0{D=H
E=G
goto e
}
I=G
f: *_i32(a,uint32(c)+52)=I
a:return
b:f= *_i32(a,uint32(c)+28)
J= *_i32(a,uint32(f)+8)
K= *_i32(a,uint32(f)+4)
L= *_i32(a,uint32(f))
N= *_i32(a,uint32(c)+64)
O= *_i32(a,uint32(c)+60)
P= *_i32(a,uint32(c)+56)
g=e
h=p
g:i=g<<6
r=h<<2
Q= *_i32(a,uint32(l2+r))
R= *_i32(a,uint32(r+l1))
d=R
j=Q
k=0
s=q
h:l=2
n=k<<(uint(l)%32)
S= *_i32(a,uint32(i+O+n))
b=1
T=int32(*_i16(a,uint32(d+l)))
U=int32(*_u16(a,uint32(K+S<<(uint(b)%32)+T<<(uint(b)%32))))
V= *_i32(a,uint32(n+(i+P)))
W=int32(*_i16(a,uint32(d)))
X=int32(*_u16(a,uint32(L+V<<(uint(b)%32)+W<<(uint(b)%32))))
Y= *_i32(a,uint32(n+(N+i)))
Z=int32(*_i16(a,uint32(d+4)))
aa=int32(*_u16(a,uint32(J+Y<<(uint(b)%32)+Z<<(uint(b)%32))))
ab=U+X+aa
*_u16(a,uint32(j))=uint16(ab)
t=s-b
if t!=0{d=d+6
j=j+l
k=(k+b)&15
s=t
goto h
}
u=1
v=(g+u)&15
*_i32(a,uint32(c)+52)=v
w=h+u
if w!=l3{g=v
h=w
goto g
}
goto a
c:y=e&15
z=l3&2147483640
i:A=8
o=y^A
B=z-A
if B!=0{y=o
z=B
goto i
}
if x==0{I=o
goto f
}
C=o
goto d
}
func Fn30779(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,H,k,c,q,r,I,d,J,K,s,t,e,L,u,v int32
var l,n,w,o,f,x,N int32
var g,y,z,A,O,B,C,P,p,Q,D,h,i,j,R,E int64
var S,F,T,G int64
_=L
b= *_i32(a,uint32(l0)+88)
H= *_i32(a,uint32(l0)+32)
k=H+l1<<4
c= *_i32(a,uint32(k)+8)
q=32
r=6
I=int32(uint32(c+q)>>(uint(r)%32))
*_u16(a,uint32(b)+12)=uint16(I)
d= *_i32(a,uint32(k)+12)
J=int32(uint32(d+q)>>(uint(r)%32))
*_u16(a,uint32(b)+14)=uint16(J)
K=int32(*_u8(a,uint32(l0)+8))
if K&1!=0{g=int64(*_u16(a,uint32(l0)+68))
if g==0{s=2147483647
if c<0{t= -2147483647
}else{t=s
}
l=t
n=s
w=int32(uint32(d)>>31)
}else{e=0
y=int64(uint64(g)>>1)
z=base.I64_extend_i32_s(c)
L=base.B2i32(c<e)
if c<e{A=0-z
}else{A=z
}
O=base.I64_div_u_s(y|A<<16,g)
u=base.I32_wrap_i64(O)
if c<e{v=e-u
}else{v=u
}
B=base.I64_extend_i32_s(d)
if d<0{C=0-B
}else{C=B
}
P=base.I64_div_u_s(y|C<<16,g)
l=v
n=base.I32_wrap_i64(P)
w=int32(uint32(d)>>31)
}
*_i32(a,uint32(b)+16)=l
if w!=0{o=0-n
}else{o=n
}
*_i32(a,uint32(b)+20)=o
p=base.I64_extend_i32_s(o)
Q=int64(*_i16(a,uint32(l0)+72))
D=p*Q
h=63
i=32768
j=16
f= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(D+D>>(uint(h)%64)+i)>>(uint(j)%64)))&f
R=int64(*_i16(a,uint32(l0)+70))
E=R*p
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(E+E>>(uint(h)%64)+i)>>(uint(j)%64)))+63)&f
S=int64(*_i16(a,uint32(l0)+74))
F=S*p
x=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(F+F>>(uint(h)%64)+i)>>(uint(j)%64)))+x)&f
T=int64(*_i16(a,uint32(l0)+76))
G=T*base.I64_extend_i32_s(l)
*_i32(a,uint32(b)+36)=(base.I32_wrap_i64(int64(uint64(G+G>>(uint(h)%64)+i)>>(uint(j)%64)))+x)&f
return
}
*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=281474976776192
N=int32(*_i16(a,uint32(k)))
*_i32(a,uint32(b)+32)=N<<6
*_i32(a,uint32(b)+36)=c
return
}
func Fn30832(m*base.Module,l0 int32)int32{ai:=m.M
var l,n,o,B,p,q,r,C,D,s,E,af,F,G,H,I int32
var J,K,L,N,O,t,u,v,P,w,Q,x,R,S,T,c int32
var d,e,U,f,g,h,i,j,y,V,W,X,a,b,Y,Z int32
var aa,z,ag,A,ab int32
var ac,k,ad,ae,ah int64
l=0
if l0<= -2949121{goto b
}
s=16777216
if l0<2949121{c=l0
d=s
e=l
goto a
}
E=l0-2949121
af=base.I32_div_u_s(E,int32(5898240))
F=af+1
G=F&7
if 41287680<=uint32(E){goto c
}
N=l0
d:t=N
v=s
w=0
x=G
O=t
u=v
P=w
Q=x
e:R=O-5898240
S=0-P
T=Q-1
if T!=0{t=R
v=S
w=u
x=T
O=t
u=v
P=w
Q=x
goto e
}
c=R
d=S
e=u
a:U=1
f=c
g=d
h=U
i=e
j=U
y=25723680
f:V=(g+j)>>(uint(h)%32)
W=(i+j)>>(uint(h)%32)
X= *(*int32)(unsafe.Add(ai,uint32(y)))
if f<0{goto g
}
a=g-W
b=i+V
Y=f-X
h:Z=1
aa=h+Z
if aa!=23{f=Y
g=a
h=aa
i=b
j=j<<(uint(Z)%32)
y=y+4
goto f
}
z=0
ac=base.I64_extend_i32_s(a)
ag=base.B2i32(a<z)
if a<z{goto i
}
k=ac
j:if k==0{goto k
}
ad=base.I64_extend_i32_s(b)
if b<0{goto l
}
ae=ad
m:ah=base.I64_div_u_s(ae<<16+int64(uint64(k)>>1),k)
A=base.I32_wrap_i64(ah)
n:if ag^base.B2i32(b<0)!=0{goto o
}
ab=A
p:return ab
b:o=l0
p=16777216
r=l
n=o
B=p
q=r
q:C=n+5898240
D=0-B
if uint32(n)<4286119936{o=C
p=q
r=D
n=o
B=p
q=r
goto q
}
c=C
d=q
e=D
goto a
c:H=F&2040
I=47185920
J=l0-int32(uint32(H-8)>>3)*I-I
K=H
r:L=K-8
if L!=0{K=L
goto r
}
if G==0{c=J
d=s
e=l
goto a
}
N=J
goto d
g:a=g+W
b=i-V
Y=f+X
goto h
i:k=0-ac
goto j
k:A=2147483647
goto n
l:ae=0-ad
goto m
o:ab=z-A
goto p
}
func Fn31345(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,c,z,p,b,A,B,C,q,D,E,r,F,G,f,H int32
var I,g,J,K,L,N,O,j,s,k,t,d,h,u,P,v int32
var Q,R,S,T,e,U,w,V,W,X,Y,i,x,l,Z,aa int32
var ab,n,ac,ad,o int32
y=m.G0
c=y-16
m.G0=c
z=int32(*_u16(a,uint32(l2)+8))
p=1
b=Fn30775(m,l0,int32(uint32(z)>>(uint(p)%32))+p,c+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(c)+12)
if B!=0{o=0
goto c
}
C= *_i32(a,uint32(l2)+12)
q=Fn30803(m,l1,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c)+12)=q
if q!=0{goto b
}
E=int32(*_u16(a,uint32(l2)+8))
r=Fn30819(m,l1,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(c)+12)=r
if r!=0{goto b
}
G=int32(*_u16(a,uint32(l2)+8))
f=int32(uint32(G&65534)>>1)
if f==0{goto g
}
g= *_i32(a,uint32(l1)+32)
if f&1==0{goto h
}
J=int32(*_u8(a,uint32(g)))
if J!=0{j=b
goto d
}
K=int32(*_i8(a,uint32(g)+1))
L=m.T0[l3].(func(*base.Module,int32)int32)(m,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{j=b
goto d
}
O=int32(*_u8(a,uint32(g)+1))
*_u8(a,uint32(b))=uint8(O)
j=b+1
d:s=g+2
k=j
t=f-1
i:if f!=1{goto j
}
l=k
k:Z=0
*_u8(a,uint32(l))=uint8(Z)
Fn30821(m,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if l==b{goto b
}
o=b
c:m.G0=c+16
return o
a:return 0
b:Fn30730(m,l0,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
n=0
*_i32(a,uint32(l2)+12)=n
*_u16(a,uint32(l2)+8)=uint16(n)
ac= *_i32(a,uint32(l2)+16)
Fn30730(m,l0,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l2)+16)=0
o=n
goto c
g:H=0
*_u8(a,uint32(b))=uint8(H)
Fn30821(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
h:s=g
k=b
t=f
goto i
j:d=s
h=k
u=t
l:P=int32(*_u8(a,uint32(d)))
if P!=0{e=h
goto e
}
v=d+1
Q=int32(*_i8(a,uint32(v)))
R=m.T0[l3].(func(*base.Module,int32)int32)(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{e=h
goto e
}
T=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(h))=uint8(T)
e=h+1
e:U=int32(*_u8(a,uint32(d+2)))
if U!=0{i=e
goto f
}
w=d+3
V=int32(*_i8(a,uint32(w)))
W=m.T0[l3].(func(*base.Module,int32)int32)(m,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{i=e
goto f
}
Y=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(e))=uint8(Y)
i=e+1
f:x=u-2
if x!=0{d=d+4
h=i
u=x
goto l
}
l=i
goto k
}
func Fn31396(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,b,p,d,f,h,q,i,j,r,s,t,u,v,w,x int32
var y,e,g,k,z,l,n,A,B,C,D,E,F,G,H,I int32
var J,K,L,c int32
o=m.G0
b=o-16
m.G0=b
p=Fn37990(m,l1,8695340)
a=m.M
if p==0{goto d
}
s=Fn37990(m,l1,8475002)
a=m.M
if s==0{goto e
}
w=Fn37990(m,l1,8474987)
a=m.M
if w==0{goto f
}
y=Fn37990(m,l1,8504348)
a=m.M
if y==0{goto g
}
B=Fn37990(m,l1,8552139)
a=m.M
if B==0{goto h
}
K=Fn37990(m,l1,8853346)
a=m.M
if K!=0{c=12
goto a
}
L=int32(*_u8(a,uint32(l0)+20))
*_u8(a,uint32(l2))=uint8(L)
b:c=0
a:m.G0=b+16
return c
d:d= *_i32(a,uint32(l2))
if d==0{goto i
}
f= *_i32(a,uint32(d)+116)
*_i32(a,uint32(b)+8)=f
if f==0{goto j
}
j=f
k:r= *_i32(a,uint32(j)+8)
*_i32(a,uint32(l2)+4)=r
goto b
i:c=35
goto a
j:h=Fn31388(m,d,b+8,l0)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
if h!=0{c=h
goto a
}
*_i32(a,uint32(d)+120)=20097
i= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+116)=i
j=i
goto k
c:return 0
e:t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(t<<2)+uint32(_consts[155]))
v= *_i32(a,uint32(u)+8)
*_i32(a,uint32(l2))=v
goto b
f:x= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l2))=x
goto b
g:e= *_i32(a,uint32(l2))
if e==0{goto l
}
g= *_i32(a,uint32(e)+116)
*_i32(a,uint32(b)+12)=g
if g==0{goto m
}
n=g
n:A= *_i32(a,uint32(n)+12)
*_i32(a,uint32(l2)+4)=A
goto b
l:c=35
goto a
m:k=Fn31388(m,e,b+12,l0)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if k!=0{c=k
goto a
}
*_i32(a,uint32(e)+120)=20097
l= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+116)=l
n=l
goto n
h:C= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l2))=C
D= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l2)+4)=D
E= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l2)+8)=E
F= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l2)+12)=F
G= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l2)+16)=G
H= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l2)+20)=H
I= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l2)+24)=I
J= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l2)+28)=J
goto b
}
func Fn31633(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,s,Z,t,aa,j,f,u,c,v,w,x,y,g,z,h int32
var A,B,k,C,ab,D,E,i,ac,l,n,ad,F,G,d,H int32
var I,ae,af,o,p,J,K,L,N,O,e,P,ag,Q int32
var q,R,ah,S,ai,T,aj,U,ak,V,r,W,al,am,X,Y int64
b= *_i32(a,uint32(l1))
s=b<<1
Z= *_i32(a,uint32(l0)+4)
if Z<s{goto e
}
f:j=b<<2
q=base.I64_extend_i32_u(l2)
g:f= *_i32(a,uint32(l0)+12)
if b<=0{goto h
}
if b==1{goto i
}
u=b&2147483646
c=f
R=0
j:ah=int64(*_u32(a,uint32(c)))
S=4294967295
v=c+j
ai=int64(*_u32(a,uint32(v)))
T=ah+R&S+ai*q
w=268435455
*_i32(a,uint32(c))=base.I32_wrap_i64(T)&w
x=4
y=c+x
aj=int64(*_u32(a,uint32(y)))
U=28
ak=int64(*_u32(a,uint32(v+x)))
V=aj+int64(uint64(T)>>(uint(U)%64))&S+ak*q
*_i32(a,uint32(y))=base.I32_wrap_i64(V)&w
r=int64(uint64(V)>>(uint(U)%64))
g=c+8
z=u-2
if z!=0{u=z
c=g
R=r
goto j
}
if b&1==0{B=g
Y=r
goto k
}
h=g
W=r
A=g+j
l:al=int64(*_u32(a,uint32(h)))
am=int64(*_u32(a,uint32(A)))
X=al+W&4294967295+am*q
*_i32(a,uint32(h))=base.I32_wrap_i64(X)&268435455
B=h+4
Y=int64(uint64(X)>>28)
k:k=B
C=base.I32_wrap_i64(Y)
m: *_i32(a,uint32(k))=C
ab= *_i32(a,uint32(l0))
D=ab+(b^ -1)
if D<=0{goto b
}
E=D<<2
if E==0{goto b
}
base.MemoryFill(m,k+4,int32(0),E)
b:i= *_i32(a,uint32(l0))
if 0<i{goto n
}
if i!=0{goto c
}
o: *_i32(a,uint32(l0)+8)=0
c:d= *_i32(a,uint32(l0))
H= *_i32(a,uint32(l1))
if H<d{goto p
}
if d<H{goto q
}
if 0<d{goto r
}
s:e=0
a:if e== -1{goto t
}
P=Fn31639(m,l0,l1,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
if P==0{goto g
}
Q=P
u:return Q
e:t=Fn31607(m,l0,s)
a=m.M
aa=m.ExcPending
if aa!=0{goto d
}
if t!=0{Q=t
goto u
}
goto f
d:return 0
h:k=f
C=0
goto m
i:h=f
W=0
A=f+j
goto l
n:ac= *_i32(a,uint32(l0)+12)
l=ac+i<<2-4
n=i+1
v:ad= *_i32(a,uint32(l))
if ad!=0{goto c
}
*_i32(a,uint32(l0))=n-2
F=1
G=n-F
if F<G{l=l-4
n=G
goto v
}
goto o
p:e=1
goto a
q:e= -1
goto a
r:I=d<<2-4
ae= *_i32(a,uint32(l0)+12)
af= *_i32(a,uint32(l1)+12)
o=I+ae
p=af+I
J=d
w:K= *_i32(a,uint32(o))
L= *_i32(a,uint32(p))
if uint32(L)<uint32(K){goto x
}
if uint32(K)<uint32(L){goto y
}
N=4
O=J-1
if O!=0{o=o-N
p=p-N
J=O
goto w
}
goto s
x:e=1
goto a
y:e= -1
goto a
t:return 0
}
func Fn32382(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var P,Q,h,k,e,l,C,n,D,o,f,d,E,g,p,F int32
var i,G,c,R,H,I,q,j,J,b,r,s,t,K,S,u int32
var v,T,w,U,x,y,z,L,A,N,O,B int32
P=int32(*_u16(a,uint32(l0)+2))
Q=int32(*_u16(a,uint32(l0)))
k=l0
l=l1
n=P
o=Q
h=k
e=l
C=n
D=o
e:f=base.I32_extend16_s(C)
d=int32(*_i16(a,uint32(e)+2))
E=int32(*_i16(a,uint32(e)))
g=base.I32_extend16_s(D)+f
p=d+E
if g<p{k=e
l=h
n=d
o=E
h=k
e=l
C=n
D=o
goto e
}
F=1
i=int32(*_i16(a,uint32(l2)+2))
G=int32(*_i16(a,uint32(l2)))
c=i+G
if g+F<c{goto f
}
if c<g{B=F
goto a
}
if p<=f{goto g
}
h:R=int32(*_u16(a,uint32(h)+2))
if d<f{goto i
}
H=R
j:I=base.I32_extend16_s(H)
if i<I{goto k
}
q=I
l:if c<=q{goto m
}
j=2
J=c<<(uint(j)%32)
b=c
r=l2+G<<(uint(j)%32)
s=h+J-f<<(uint(j)%32)
t=J+e-d<<(uint(j)%32)
K=0
n:if b<=f{u=0
goto b
}
if g<b{u=0
goto b
}
S= *_i32(a,uint32(s))
u=S
b:v=0
if b<=d{w=v
goto c
}
if p<b{w=0
goto c
}
T= *_i32(a,uint32(t))
w=T
c:if b<=i{x=v
goto d
}
if c<b{x=v
goto d
}
U= *_i32(a,uint32(r))
x=U
d:y=x+K
z=u+w
if uint32(y)<uint32(z){goto o
}
L=y-z
if 1<uint32(L){goto p
}
A=4
N=b-1
if q<N{b=N
r=r-A
s=s-A
t=t-A
K=L<<28
goto n
}
if z!=y{goto q
}
O=0
r:B=O
a:return B
f:return-1
g:if g<c{B= -1
goto a
}
goto h
i:H=d
goto j
k:q=i
goto l
m:return 0
o:return 1
p:return-1
q:O= -1
goto r
}
func Fn32629(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var z,A,B,C,D,E,F,G,g,H,I,J,h,K,L,i int32
var b,j,N,O,k,P,Q,R,S,T,c,f,l,n,U,V int32
var o,p,W,X,q,d,r,Y,Z,aa,ab,s,ac,ad,ae,af int32
var e,t,u,ag,ah,v,w,ai,aj,x,y int32
_,_,_,_=U,W,ag,ai
z= *_i32(a,uint32(l1))
A= *_i32(a,uint32(z)+16)
B=m.T0[A].(func(*base.Module,int32)int32)(m,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l2))
E= *_i32(a,uint32(D)+16)
F=m.T0[E].(func(*base.Module,int32)int32)(m,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g= *_i32(a,uint32(l0))
H= *_i32(a,uint32(l3)+124)
I= *_i32(a,uint32(l3)+4)
J=int32(*_u8(a,uint32(l3)))
if J!=0{goto c
}
h=l3+4
d:K= *_i32(a,uint32(l3)+128)
L=Fn35775(m,H<<1+h,K)
a=m.M
i=L+(B+F)
b=g-i
if b<=0{goto e
}
c= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+8)
switch f-1{case 0:goto f
case 1:goto g
default:d=0
}
b:r=0
Y= *_i32(a,uint32(l1))
Z= *_i32(a,uint32(Y)+8)
aa=m.T0[Z].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l3,r,l4+d,l5)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
s=aa+d
ac= *_i32(a,uint32(l2))
ad= *_i32(a,uint32(ac)+8)
ae=m.T0[ad].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l2,l3,r,s+l4,l5)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e=ae+s
switch f{case 0:goto h
default:y=e
case 3:goto i
}
j:return y
a:return 0
c:h=I
goto d
e:j=0
N= *_i32(a,uint32(l1))
O= *_i32(a,uint32(N)+8)
k=m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l3,j,l4,l5)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l2))
R= *_i32(a,uint32(Q)+8)
S=m.T0[R].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l2,l3,j,k+l4,l5)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return S+k
g:p=b
k:W=Fn32075(m,l3,l4,c,0,l5)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
q=p-1
if q!=0{p=q
goto k
}
d=b<<(uint(base.B2i32(65535<uint32(c)))%32)
goto b
f:l=b
l:n=0
U=Fn32075(m,l3,n,c,n,l5)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
o=l-1
if o!=0{l=o
goto l
}
d=b<<(uint(base.B2i32(65535<uint32(c)))%32)
goto b
i:w=b
m:ai=Fn32075(m,l3,e+l4,c,0,l5)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
x=w-1
if x!=0{w=x
goto m
}
y=int32(int64(e)+int64(b<<(uint(base.B2i32(65535<uint32(c)))%32)))
goto j
h:t=g-f-i
n:u=0
ag=Fn32075(m,l3,u,c,u,l5)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
v=t-1
if v!=0{t=v
goto n
}
return int32(int64(e)+int64(b<<(uint(base.B2i32(65535<uint32(c)))%32)))
}
func Fn32698(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var H,c,I,J,s,K,L,N,O,P,b,j,t,Q,R,u int32
var S,T,U,V,W,X,v,Y,Z,aa,ab,ac,d,f,k,w int32
var ad,x,e,g,h,i,l,y,z,n,o,p,A,ae,af,B int32
var ag,ah,C,D,E,q,r,ai,F,G int32
_,_,_=O,V,ab
H=m.G0
c=H+ -64
m.G0=c
I= *_i32(a,uint32(l0)+8)
J= *_i32(a,uint32(I)+16)
s=Fn35514(m,c,J+708)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn32077(m,l1,l3,s,35,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn35521(m,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b=l3+L
j= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(j)+12)
Q= *_i32(a,uint32(l0)+4)
if Q<0{goto d
}
if t!=1{d=b
goto b
}
X= *_i32(a,uint32(j)+16)
v=Fn35514(m,c,X+452)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn32077(m,l1,b,v,36,l4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn35521(m,v)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=b+Z
b:f=0
k= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l0)+8)
ad=int32(*_i16(a,uint32(w)+10))
if base.B2i32(k==f)&base.B2i32(ad<=f)==f{goto e
}
G=d
f:m.G0=c- -64
return G-l3
a:return 0
d:if t==2{d=b
goto b
}
R= *_i32(a,uint32(j)+16)
u=Fn35514(m,c,R+388)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn32077(m,l1,b,u,36,l4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn35521(m,u)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=b+T
goto b
e:x=k>>31
e=k^x-x
g=1
h=d
i=f
l=w
c:y=h+i
z=10
n=base.I32_div_u_s(e,z)
o=e-n*z
p= *_i32(a,uint32(l)+16)
A= *_i32(a,uint32(p)+1924)
if A!= -1{goto g
}
if o!=0{goto h
}
B=p+260
i:ag=Fn32077(m,l1,y,B,37,l4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
C=ag
j:D=1
E=i-D
q=h+C
r= *_i32(a,uint32(l0)+8)
ai=int32(*_i16(a,uint32(r)+10))
F=g+D
if g<ai{e=n
g=F
h=q
i=E
l=r
goto c
}
if 9<uint32(e){e=n
g=F
h=q
i=E
l=r
goto c
}
G=q
goto f
g:ae=Fn32075(m,l1,y,o+A,37,l4)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
C=ae
goto j
h:B=p+o<<6+1092
goto i
}
func Fn32744(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,G,H,I,J,i,K,c,j,e,p,q,r,f,L int32
var k,N,s,t,O,u,v,w,P,Q,g,x,y,z,A,R int32
var B,l,C,D,n,d,E,o,S,F int32
h=0
if l2==h{goto c
}
b=l1+l2
if b<=1{goto d
}
if l1<=49{goto e
}
i=l1
f:if l2<=49{goto g
}
c=l2
h:j=1
e=l0+i-j
p=c+e
q=l2-c
r=q+j
if r==j{goto i
}
if uint32(b)<=49{goto j
}
s=b
k:if i==0{goto l
}
t=2
O= *_i32(a,uint32(r<<(uint(t)%32))+uint32(_consts[156]))
u=0
v=u-q
w=v<<(uint(t)%32)
P= *_i32(a,uint32(w)+uint32(_consts[156]))
Q= *_i32(a,uint32(w)+uint32(_consts[158]))
g=e
x=u
m:y=int32(*_u8(a,uint32(g)))
z=int32(uint32(int32(uint32(y)>>(uint(v)%32))*Q)>>17)
A=g+c
if uint32(A)<=uint32(l0+s-1){goto n
}
o:B=(y-z*P)*O
l=g-1
if uint32(l0)<=uint32(l){g=l
x=B
goto m
}
C=l
D=B
p:n=D
d=C+c
a:if uint32(d)<uint32(l0){goto b
}
*_u8(a,uint32(d))=uint8(n)
E=d-1
if uint32(E)<uint32(l0){goto b
}
o=E
q:S=0
*_u8(a,uint32(o))=uint8(S)
F=o-1
if uint32(l0)<=uint32(F){o=F
goto q
}
b:return b
c:return l1
d:G=int32(*_u8(a,uint32(l0)))
H=int32(*_u8(a,uint32(l2<<2)+uint32(_consts[156])))
I=G*H
*_u8(a,uint32(l0))=uint8(I)
return b
e:J=int32(*_u8(a,uint32(l1)+uint32(_consts[157])))
i=J
goto f
g:K=int32(*_u8(a,uint32(l2)+uint32(_consts[157])))
c=K
goto h
i:if uint32(e)<uint32(l0){n=h
d=p
goto a
}
f=e
r:L=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(f+c))=uint8(L)
k=f-1
if uint32(l0)<=uint32(k){f=k
goto r
}
C=k
D=h
goto p
j:N=int32(*_u8(a,uint32(b)+uint32(_consts[157])))
s=N
goto k
l:n=0
d=p
goto a
n:R=z+x
*_u8(a,uint32(A))=uint8(R)
goto o
}
func Fn33224(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var E,aa,b,ab,F,ac,ad,ae,af,ag,ah,z,ai,G,aj,H int32
var I,ak,al,am,f,J,i,j,K,e,k,l,n,c,o,L int32
var g,an,p,A,q,h,r,ao,ap,B,aq,s,C,N,O,P int32
var Q,R,S,T,d,U,V,W,ar,as,t,u,v,w,x,y int32
var X,Y,at,au,Z,D,av,aw,ax,ay int32
_,_,_,_,_=af,ak,at,av,ax
E=l1
aa=m.G0
b=aa-128
m.G0=b
ab=2
*_u16(a,uint32(b)+68)=uint16(ab)
F=26254004
*_i32(a,uint32(b)+64)=F
ac=int32(uint32(E)>>16)
*_u16(a,uint32(b))=uint16(ac)
ad=Fn35502(m,b- -64,b,0,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_u16(a,uint32(b))=uint16(E)
af=Fn35502(m,ad,b,0,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=2
*_u16(a,uint32(b)+4)=uint16(ah)
*_i32(a,uint32(b))=F
z=Fn34948(m,l2,1,b,l3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
G=0
aj= *_i32(a,uint32(z)+8)
H=int32(*_i16(a,uint32(z)+4))
if H<G{goto e
}
I=H>>5
f:ak=Fn35560(m,b- -64,z,G,I)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l3))
if 0<am{D= -1
goto d
}
f=int32(*_i16(a,uint32(l0)+240))
J=5
i=f>>(uint(J)%32)
j= *_i32(a,uint32(l0)+244)
K=int32(*_u16(a,uint32(b)+68))
e=base.I32_extend16_s(K)
k=e>>(uint(J)%32)
l= *_i32(a,uint32(b)+72)
n=l0+236
if K&1!=0{t=e
u=l
v=k
w=f
x=i
y=j
goto c
}
if e<0{goto g
}
c=k
h:if c<0{t=e
u=l
v=k
w=f
x=i
y=j
goto c
}
o=c&(c>>31)
L=c-o
if uint32(c)<uint32(L){goto i
}
g=L
j:if g==0{t=e
u=l
v=k
w=f
x=i
y=j
goto c
}
an= *_i32(a,uint32(b)+80)
if e&2!=0{goto k
}
p=an
l:A=0
if f<A{goto m
}
q=i
n:h= -1
if g==0{d=h
goto b
}
if o<0{d=h
goto b
}
if p==0{d=h
goto b
}
r=int32(*_i16(a,uint32(n)+4))
if r&1!=0{d=h
goto b
}
if g<0{goto o
}
p:ap= *_i32(a,uint32(n)+16)
if r&2!=0{goto q
}
B=ap
r:aq= *_i32(a,uint32(n)+8)
if r<0{goto s
}
s=r>>5
t:if A<s{goto u
}
C=s
v:N=s-C
if q<N{goto w
}
O=N
x:P=0
if P<=q{goto y
}
Q=P
z:R=1
S=Fn35764(m,B+C<<1,Q,p+o<<(uint(R)%32),g)
a=m.M
if S!=0{goto A
}
T= -1
B:d=T
b:if 0<=d{D=d
goto d
}
U=int32(*_i16(a,uint32(b)+68))
V=5
W=int32(*_i16(a,uint32(l0)+240))
ar= *_i32(a,uint32(l0)+244)
as= *_i32(a,uint32(b)+72)
t=U
u=as
v=U>>(uint(V)%32)
w=W
x=W>>(uint(V)%32)
y=ar
c:X=0
if t<X{goto C
}
Y=v
D:at=Fn35560(m,n,b- -64,X,Y)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if w<0{goto E
}
Z=x
F:D=Z
d:av=Fn35521(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn35521(m,b- -64)
a=m.M
ay=m.ExcPending
if ay==0{m.G0=b+128
return D
}
a:return 0
e:I=aj
goto f
g:c=l
goto h
i:g=c
goto j
k:p=b+70
goto l
m:q=j
goto n
o:ao=int32(*_u16(a,uint32(p+o<<1)))
if ao==0{d=h
goto b
}
goto p
q:B=l0+242
goto r
s:s=aq
goto t
u:C=A
goto v
w:O=q
goto x
y:Q=O
goto z
A:T=(S-B)>>(uint(R)%32)
goto B
C:Y=u
goto D
E:Z=y
goto F
}
func Fn33236(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,w,c,x,k,l,b,f,y,n,g,h,i,z,o,A int32
var p,q,r,j,s,B,e,C,D,E,F,t,G,H,u,v int32
d=0
w= *_i32(a,uint32(l3))
if w<=d{goto c
}
v=d
d:return v
a:return l2<<8|b<<13|197
c:c= *_i32(a,uint32(l0)+24)
if l2<=c{goto e
}
f:if c<=524287{goto g
}
*_i32(a,uint32(l3))=15
return 0
h: *_i32(a,uint32(l3))=15
v=0
goto d
e:x= *_i32(a,uint32(l1))
k=4
l= *_i32(a,uint32(l0)+36)
b=d
f=l+k
i:if b<c{goto j
}
n=0
k:if n!=x{goto b
}
if 524287<uint32(b){goto h
}
if l2==1{goto a
}
g=1
h=l1+k
i=f
l:if g+b<c{goto m
}
o=d
n:A= *_i32(a,uint32(h))
if o!=A{goto b
}
p=4
q=g+1
if q!=l2{g=q
h=h+p
i=i+p
goto l
}
goto a
b:r=b+1
if r!=c-l2+1{b=r
f=f+4
goto i
}
goto f
j:y= *_i32(a,uint32(l+b<<2))
n=y
goto k
m:z= *_i32(a,uint32(i))
o=z
goto n
g:if 0<l2{goto o
}
p:return l2<<8|c<<13|197
o:j=l1
s=l2
q:B= *_i32(a,uint32(j))
e= *_i32(a,uint32(l0)+24)
if-1<=e{goto r
}
s:D=Fn35902(m,l0+20,e+1,l3)
a=m.M
E=m.ExcPending
if E!=0{goto t
}
if D==0{goto u
}
F= *_i32(a,uint32(l0)+24)
t=F
v:G= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(G+t<<2))=B
H= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=H+1
u:u=s-1
if u!=0{j=j+4
s=u
goto q
}
goto p
r:C= *_i32(a,uint32(l0)+28)
if e<C{t=e
goto v
}
goto s
t:return 0
}
func Fn33301(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var L,N,O,P,Q,R,S,b,e,f,g,T,r,U,V,s int32
var t,i,W,X,u,v,j,Y,Z,w,x,y,z,k,aa,A int32
var l,B,C,ab,ac,D,E,ad,F,ae,c,af,ag,n,G,o int32
var ah,ai,H,I,aj,p,ak,J,q,K,d,al,am,an,ao,ap int32
var aq,ar,as,at,h,au,av,aw,ax,ay,az int32
_=ab
L=m.G0
N=m.G4
if L-N<65536{goto m
}
O=m.G0
m.G0=O-32
P= *_i32(a,uint32(l2))
if P<=0{goto n
}
i:Q= *_i32(a,uint32(l2))
if 0<Q{goto b
}
if 1<uint32(l1-259){goto d
}
R=int32(*_u8(a,uint32(l0)+260))
if R!=0{goto d
}
S=m.G0
b=S-48
m.G0=b
e=l0+128
f=0
g=Fn34401(m,b+12,f,f,f,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
r=9844351
U=int32(*_u8(a,uint32(g)+4))
switch U{case 0:i=r
goto e
case 1:goto o
case 2:goto p
default:}
q:base.Wasm_trap_unreachable()
for{}
m:base.Wasm_trap_unreachable()
for{}
r:az=m.G0
m.G0=az+32
return
n:if l1&-256!=256{*_i32(a,uint32(l2))=1
goto i
}
*_i32(a,uint32(l0)+108)=l1
goto i
b:goto r
d:ar= *_i32(a,uint32(l0)+264)
if ar!=0{goto b
}
switch l1-258{case 0:goto f
case 1:goto s
case 2:goto t
default:goto b
}
a:return
u:if base.B2i32(Y==0)==0{goto v
}
C=0
w:ab=Fn34397(m,g)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
D=0
*_i32(a,uint32(b)+12)=D
E=Fn35658(m,D,C,b+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
F=Fn35660(m,E,8566425,E,b+12)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=Fn35660(m,F,8452765,F,b+12)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+12)
if 0<ag{goto c
}
if c==0{goto c
}
n=0
*_i32(a,uint32(b)+8)=n
G=b+8
o=b+12
if o!=0{goto x
}
y:d=0
j:al= *_i32(a,uint32(b)+12)
if 0<al{goto c
}
if d==0{goto c
}
am= *_i32(a,uint32(b)+8)
if am<2{goto c
}
an= *_i32(a,uint32(d))
*_u8(a,uint32(l0)+261)=uint8(an)
ao= *_i32(a,uint32(d)+4)
*_u8(a,uint32(l0)+262)=uint8(ao)
c:Fn35641(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
m.G0=b+48
aq=1
*_u8(a,uint32(l0)+260)=uint8(aq)
goto d
g:Y=Fn37990(m,i,j)
a=m.M
goto u
z:j=l0+147
goto g
e:W=int32(*_u8(a,uint32(e)+4))
switch W{case 0:j=r
goto g
case 1:goto z
case 2:goto A
default:goto q
}
o:i=g+19
goto e
p:V= *_i32(a,uint32(g)+28)
s= *_i32(a,uint32(V)+4)
if s!=0{goto B
}
t=9844351
C:i=t
goto e
B:t=s
goto C
A:X= *_i32(a,uint32(e)+28)
u= *_i32(a,uint32(X)+4)
if u!=0{goto D
}
v=9844351
E:j=v
goto g
D:v=u
goto E
v:Z=int32(*_u8(a,uint32(e)+4))
switch Z{case 0:l=9844351
goto h
case 1:goto F
case 2:goto G
default:}
base.Wasm_trap_unreachable()
for{}
k:C=B
goto w
h:B=l
goto k
F:l=l0+147
goto h
G:w= *_i32(a,uint32(e)+28)
x= *_i32(a,uint32(w)+8)
if x!=0{l=x
goto h
}
y=9844351
z= *_i32(a,uint32(w)+4)
if z!=0{goto H
}
k=y
I:aa=int32(*_u8(a,uint32(k)))
if aa==64{goto J
}
A=k
K:B=A
goto k
H:k=z
goto I
J:A=y
goto K
x:ah= *_i32(a,uint32(o))
if 0<ah{d=n
goto j
}
if c!=0{goto L
}
K=1
M: *_i32(a,uint32(o))=K
goto y
L:ai= *_i32(a,uint32(c)+4)
H= *_i32(a,uint32(c)+88)
if H&-268435456== -536870912{goto N
}
J=0
q=n
O:if G!=0{goto P
}
Q:if q!=0{d=q
goto j
}
K=17
goto M
N:I=H&268435455
if I!=0{goto R
}
p=26272376
S:ak= *_i32(a,uint32(p))
J=ak
q=p+4
goto O
R:aj= *_i32(a,uint32(ai+20)+4)
p=aj+I<<2
goto S
P: *_i32(a,uint32(G))=J
goto Q
f: *_i32(a,uint32(l2))=0
h=Fn34212(m,l0+128,l2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l0)+264)=h
av= *_i32(a,uint32(l2))
if av<=0{goto b
}
if h!=0{goto T
}
l: *_i32(a,uint32(l0)+264)=0
goto b
t:at=int32(*_u8(a,uint32(l0)+262))
if at==0{goto b
}
goto f
s:as=int32(*_u8(a,uint32(l0)+261))
if as!=0{goto f
}
goto b
T:aw= *_i32(a,uint32(h))
ax= *_i32(a,uint32(aw)+4)
m.T0[ax].(func(*base.Module,int32))(m,h)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto l
goto l
}
func Fn33334(m*base.Module)int32{a:=m.M
var o,p,q,c,r,s,t,d,u,v,w,e,x,y,z,f int32
var A,B,C,g,D,E,F,h,G,H,I,i,J,K,L,k int32
var N,l,O,n,P,j,Q,R,S,b,T int32
o=m.G0
p=m.G4
if o-p<65536{goto b
}
q=m.G0
m.G0=q-32
c= *(*int32)(unsafe.Add(a,_consts[159]))
if c!=0{goto c
}
d:d= *(*int32)(unsafe.Add(a,_consts[160]))
if d!=0{goto e
}
f:e= *(*int32)(unsafe.Add(a,_consts[161]))
if e!=0{goto g
}
h:f= *(*int32)(unsafe.Add(a,_consts[162]))
if f!=0{goto i
}
j:g= *(*int32)(unsafe.Add(a,_consts[163]))
if g!=0{goto k
}
l:h= *(*int32)(unsafe.Add(a,_consts[164]))
if h!=0{goto m
}
n:i= *(*int32)(unsafe.Add(a,_consts[165]))
if i!=0{goto o
}
p:k= *(*int32)(unsafe.Add(a,_consts[166]))
if k!=0{goto q
}
r:l= *(*int32)(unsafe.Add(a,_consts[167]))
if l!=0{goto s
}
t:n= *(*int32)(unsafe.Add(a,_consts[168]))
if n!=0{goto u
}
v:j= *(*int32)(unsafe.Add(a,_consts[169]))
if j!=0{goto w
}
x:b=0
*(*int32)(unsafe.Add(a,_consts[167]))=b
*(*int32)(unsafe.Add(a,_consts[168]))=b
*(*int32)(unsafe.Add(a,_consts[166]))=b
*(*int32)(unsafe.Add(a,_consts[170]))=b
T=m.G0
m.G0=T+32
return 1
b:base.Wasm_trap_unreachable()
for{}
c:r= *_i32(a,uint32(c))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,c)
a=m.M
t=m.ExcPending
if t==0{*(*int32)(unsafe.Add(a,_consts[159]))=0
goto d
}
a:return 0
e:u= *_i32(a,uint32(d))
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32))(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[160]))=0
goto f
g:x= *_i32(a,uint32(e))
y= *_i32(a,uint32(x)+4)
m.T0[y].(func(*base.Module,int32))(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[161]))=0
goto h
i:A= *_i32(a,uint32(f))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[162]))=0
goto j
k:D= *_i32(a,uint32(g))
E= *_i32(a,uint32(D)+4)
m.T0[E].(func(*base.Module,int32))(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[163]))=0
goto l
m:G= *_i32(a,uint32(h))
H= *_i32(a,uint32(G)+4)
m.T0[H].(func(*base.Module,int32))(m,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[164]))=0
goto n
o:J= *_i32(a,uint32(i))
K= *_i32(a,uint32(J)+4)
m.T0[K].(func(*base.Module,int32))(m,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[165]))=0
goto p
q:Fn35245(m,k)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto r
s:Fn35245(m,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto t
u:Fn35245(m,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto v
w:Q= *_i32(a,uint32(j))
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32))(m,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[169]))=0
goto x
}
func Fn33510(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var L,ah,b,ai,x,c,N,o,h,p,i,aj,d,q,ak,y int32
var al,O,P,z,am,A,r,an,Q,R,ao,S,ap,B,s,T int32
var aq,U,ar,as,f,at,j,t,V,W,X,au,av,aw,ax,ay int32
var g,k,az,e,u,aA,C,aB,Y,Z,D,aC,E,v,aD,aa int32
var ab,aE,ac,aF,F,w,ad,aG,ae,aH,aI,l,G,H,I,aJ int32
var aK,n,J,K,af,aL,aM,aN,aO,aP,aQ,aR,ag,aS,aT int32
_,_,_,_,_,_=ao,at,aw,aE,aJ,aS
L=0
ah=m.G0
b=ah-208
m.G0=b
ai=2
*_u16(a,uint32(b)+148)=uint16(ai)
*_i32(a,uint32(b)+144)=26254004
x=base.B2i32(l2==7)
if l4<=x{goto e
}
c=l3+x<<6
N= -1
o=x
h=L
p=L
m:i=0
aj=m.G0
d=aj-16
m.G0=d
*_i32(a,uint32(d)+12)=i
*_i32(a,uint32(d)+8)=i
*_i32(a,uint32(d)+4)=i
q=int32(*_i16(a,uint32(l0)+4))
if q&17!=0{y=i
goto f
}
if q&2!=0{y=l0+6
goto f
}
ak= *_i32(a,uint32(l0)+16)
y=ak
f:al= *_i32(a,uint32(l0)+8)
if q<0{goto n
}
O=q>>5
o:P=int32(*_u16(a,uint32(c)+4))
z=base.I32_extend16_s(P)
if P&17!=0{A=i
goto g
}
if z&2!=0{goto p
}
am= *_i32(a,uint32(c)+16)
A=am
g:r=0
an= *_i32(a,uint32(c)+8)
if z<r{goto q
}
Q=z>>5
r:R=0
ao=Fn35747(m,y+l1<<1,O-l1,A,Q,R,d+8,d+4,d+12)
a=m.M
S= *_i32(a,uint32(d)+4)
ap= *_i32(a,uint32(c)+8)
B=int32(*_i16(a,uint32(c)+4))
if B<R{goto s
}
s=B>>5
t:if S!=s{goto u
}
v:as= *_i32(a,uint32(d)+8)
f=as
b:m.G0=d+16
at=base.B2i32(h<f)
if h<f{goto w
}
j=h
x:if h<f{goto y
}
t=N
z:if l5!=0{goto A
}
n=t
J=j
K=p
B:af=o+1
if l4!=af{c=c- -64
N=n
o=af
h=J
p=K
goto m
}
if n<0{goto e
}
if 23<l2{goto h
}
if l2!=2{goto c
}
aL= *_i32(a,uint32(l6))
aM= *_i32(a,uint32(aL-4))
aN= *_i32(a,uint32(aM)+4)
aO= *(*int32)(unsafe.Add(a,_consts[171]))
if aN!=aO{goto c
}
if n!=13{goto c
}
Fn31688(m,l6,2,6)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
i:if l5==0{goto h
}
Fn31688(m,l6,22,K)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
h:ag=l1+J
C:aS=Fn35521(m,b+144)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
m.G0=b+208
return ag
e:ag=0-l1
goto C
n:O=al
goto o
p:A=c+6
goto g
q:Q=an
goto r
s:s=ap
goto t
u:if s==0{f=r
goto b
}
T=s-1
if S!=T{f=r
goto b
}
aq= *_i32(a,uint32(c)+16)
if B&2!=0{goto D
}
U=aq
E:ar=int32(*_u16(a,uint32(T<<1+U)))
if ar!=46{f=r
goto b
}
goto v
D:U=c+6
goto E
w:j=f
goto x
y:t=o
goto z
A: *_i32(a,uint32(b)+140)=0
V=2
*_u16(a,uint32(b)+80)=uint16(V)
W=26254004
*_i32(a,uint32(b)+76)=W
*_u16(a,uint32(b)+16)=uint16(V)
*_i32(a,uint32(b)+12)=W
X=1
Fn34828(m,b+8,l5,X,X,b+140)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn34829(m,b+8,c,b+76,b+140)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn34827(m,b+8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b)+140)
if 0<ay{G=t
H=j
I=p
goto j
}
g=b+76
k=0
az=m.G0
e=az-16
m.G0=e
*_i32(a,uint32(e)+12)=k
*_i32(a,uint32(e)+8)=k
*_i32(a,uint32(e)+4)=k
u=int32(*_i16(a,uint32(l0)+4))
if u&17!=0{C=k
goto k
}
if u&2!=0{C=l0+6
goto k
}
aA= *_i32(a,uint32(l0)+16)
C=aA
k:aB= *_i32(a,uint32(l0)+8)
if u<0{goto F
}
Y=u>>5
G:Z=int32(*_u16(a,uint32(g)+4))
D=base.I32_extend16_s(Z)
if Z&17!=0{E=k
goto l
}
if D&2!=0{goto H
}
aC= *_i32(a,uint32(g)+16)
E=aC
l:v=0
aD= *_i32(a,uint32(g)+8)
if D<v{goto I
}
aa=D>>5
J:ab=0
aE=Fn35747(m,C+l1<<1,Y-l1,E,aa,ab,e+8,e+4,e+12)
a=m.M
ac= *_i32(a,uint32(e)+4)
aF= *_i32(a,uint32(g)+8)
F=int32(*_i16(a,uint32(g)+4))
if F<ab{goto K
}
w=F>>5
L:if ac!=w{goto M
}
N:aI= *_i32(a,uint32(e)+8)
l=aI
d:m.G0=e+16
if l<=j{G=t
H=j
I=p
goto j
}
G=o
H=l
I=1
j:aJ=Fn35521(m,b+76)
a=m.M
aK=m.ExcPending
if aK==0{n=G
J=H
K=I
goto B
}
a:return 0
F:Y=aB
goto G
H:E=b+82
goto l
I:aa=aD
goto J
K:w=aF
goto L
M:if w==0{l=v
goto d
}
ad=w-1
if ac!=ad{l=v
goto d
}
aG= *_i32(a,uint32(g)+16)
if F&2!=0{goto O
}
ae=aG
P:aH=int32(*_u16(a,uint32(ad<<1+ae)))
if aH!=46{l=v
goto d
}
goto N
O:ae=b+82
goto P
c:Fn31688(m,l6,l2,n+base.B2i32(l2==1))
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto i
goto i
}
func Fn34388(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,k,c,b,p,f,q,l,r,g,d,s,t,h,u,v int32
var n,w,i,e,x,y,z,A,j,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q int32
var R int64
o=m.G0
k=16
c=o-k
m.G0=c
*_i32(a,uint32(c)+12)=0
b=Fn34278(m,k)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto e
}
f= *_i32(a,uint32(l1)+24)
*_i64(a,uint32(b)+4)=0
q= *_i32(a,uint32(f)+12)
*_i32(a,uint32(b)+12)=q
l=c+12
r= *_i32(a,uint32(l))
if 0<r{goto c
}
g= *_i32(a,uint32(f)+4)
if g==0{goto c
}
d=Fn37997(m,g)
a=m.M
if d==0{goto f
}
Fn33742(m,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=Fn34278(m,d+1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+4)=h
if h==0{goto b
}
if d!=0{goto g
}
h:v= *_i32(a,uint32(b)+4)
n=0
*_u8(a,uint32(v+d))=uint8(n)
w= *_i32(a,uint32(b)+4)
if w==n{goto b
}
i= *_i32(a,uint32(f)+8)
if i==0{goto c
}
e=Fn37997(m,i)
a=m.M
if e==0{goto i
}
z= *_i32(a,uint32(b)+8)
Fn33742(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=Fn34278(m,e+1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+8)=j
if j==0{goto b
}
if e!=0{goto j
}
k:C= *_i32(a,uint32(b)+8)
D=0
*_u8(a,uint32(C+e))=uint8(D)
E= *_i32(a,uint32(b)+8)
if E!=0{goto c
}
b: *_i32(a,uint32(l))=7
c: *_i32(a,uint32(l0)+24)=b
F= *_i32(a,uint32(c)+12)
if 0<F{goto l
}
L=2
*_u8(a,uint32(l0))=uint8(L)
N= *_i32(a,uint32(l1)+9)
*_i32(a,uint32(l0)+9)=N
R= *_i64(a,uint32(l1)+1)
*_i64(a,uint32(l0)+1)=R
O= *_i32(a,uint32(l1)+13)
*_i32(a,uint32(l0)+13)=O
P=int32(*_u16(a,uint32(l1)+17))
*_u16(a,uint32(l0)+17)=uint16(P)
Q= *_i32(a,uint32(l1)+19)
*_i32(a,uint32(l0)+19)=Q
d:m.G0=c+16
return
a:return
e: *_i32(a,uint32(l0)+24)=0
goto d
f:Fn33742(m,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto b
g:base.MemoryCopy(m,h,g,d)
goto h
i:x= *_i32(a,uint32(b)+8)
Fn33742(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
j:base.MemoryCopy(m,j,i,e)
goto k
l:G= *_i32(a,uint32(b)+8)
Fn33742(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+4)
Fn33742(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn33742(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto d
goto d
}
func Fn35197(m*base.Module)int32{a:=m.M
var b,r,s,d,t,e,u,f,v,g,w,h,x,i,y,j int32
var z,k,A,l,B,n,C,o,D,c,p,E,F,q int32
c:b= *(*int32)(unsafe.Add(a,_consts[172]))
if b!=0{goto d
}
d= *(*int32)(unsafe.Add(a,_consts[173]))
if d!=0{goto e
}
f:e= *(*int32)(unsafe.Add(a,_consts[174]))
if e!=0{goto g
}
h:f= *(*int32)(unsafe.Add(a,_consts[175]))
if f!=0{goto i
}
j:g= *(*int32)(unsafe.Add(a,_consts[176]))
if g!=0{goto k
}
l:h= *(*int32)(unsafe.Add(a,_consts[177]))
if h!=0{goto m
}
n:i= *(*int32)(unsafe.Add(a,_consts[178]))
if i!=0{goto o
}
p:j= *(*int32)(unsafe.Add(a,_consts[179]))
if j!=0{goto q
}
r:k= *(*int32)(unsafe.Add(a,_consts[180]))
if k!=0{goto s
}
t:l= *(*int32)(unsafe.Add(a,_consts[181]))
if l!=0{goto u
}
v:n= *(*int32)(unsafe.Add(a,_consts[182]))
if n!=0{goto w
}
x:o= *(*int32)(unsafe.Add(a,_consts[183]))
if o!=0{goto y
}
z: *(*int32)(unsafe.Add(a,_consts[184]))=0
c= *(*int32)(unsafe.Add(a,_consts[185]))
if c!=0{goto A
}
B:q=0
*(*int32)(unsafe.Add(a,_consts[186]))=q
*(*int32)(unsafe.Add(a,_consts[185]))=q
return 1
d:r= *_i32(a,uint32(b))
*(*int32)(unsafe.Add(a,_consts[172]))=r
Fn33742(m,b)
a=m.M
s=m.ExcPending
if s==0{goto c
}
a:return 0
e:Fn35202(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[173]))=0
goto f
g:Fn35202(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[174]))=0
goto h
i:Fn35202(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[175]))=0
goto j
k:Fn35202(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[176]))=0
goto l
m:Fn35202(m,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[177]))=0
goto n
o:Fn35202(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[178]))=0
goto p
q:Fn35202(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[179]))=0
goto r
s:Fn35202(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[180]))=0
goto t
u:Fn35202(m,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[181]))=0
goto v
w:Fn35202(m,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[182]))=0
goto x
y:Fn35245(m,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[183]))=0
goto z
A:p= *_i32(a,uint32(c))
if p!=0{goto C
}
b:Fn33742(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto B
C:Fn35245(m,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn35217(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,p,q,r,s,t,e,b,u,f,v,g,w,h,x,i int32
var y,j,z,k,A,l,B,n,C,o,D,E,F,G,c,H int32
var I int32
var J,K,L int64
d=Fn35229(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
q= *_i32(a,uint32(l1))
if q<=0{goto d
}
e:return
c:return
a: *_i32(a,uint32(c))=d
H= *(*int32)(unsafe.Add(a,_consts[187]))
Fn37808(m,H)
a=m.M
Fn34999(m,23,22841)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
return
d:r=int32(*_u8(a,uint32(d)+12))
J= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(d)+8)=J
K= *_i64(a,uint32(l0))
*_i64(a,uint32(d))=K
L= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(d)+16)=L
s= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(d)+24)=s
*_u8(a,uint32(d)+12)=uint8(r)
Fn35368(m,0)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[188]))
if e==0{goto f
}
b= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(e)+4)
if b==u{goto b
}
f= *(*int32)(unsafe.Add(a,_consts[189]))
if f==0{goto g
}
v= *_i32(a,uint32(f)+4)
if v==b{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[190]))
if g==0{goto h
}
w= *_i32(a,uint32(g)+4)
if w==b{goto b
}
h= *(*int32)(unsafe.Add(a,_consts[191]))
if h==0{goto i
}
x= *_i32(a,uint32(h)+4)
if x==b{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[192]))
if i==0{goto j
}
y= *_i32(a,uint32(i)+4)
if y==b{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[193]))
if j==0{goto k
}
z= *_i32(a,uint32(j)+4)
if z==b{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[194]))
if k==0{goto l
}
A= *_i32(a,uint32(k)+4)
if A==b{goto b
}
l= *(*int32)(unsafe.Add(a,_consts[195]))
if l==0{goto m
}
B= *_i32(a,uint32(l)+4)
if B==b{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[196]))
if n==0{goto n
}
C= *_i32(a,uint32(n)+4)
if C==b{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[197]))
if o==0{goto o
}
D= *_i32(a,uint32(o)+4)
if D==b{goto b
}
E= *(*int32)(unsafe.Add(a,_consts[187]))
Fn37808(m,E)
a=m.M
p:Fn34280(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
goto e
f:c=28251328
goto a
b:F= *(*int32)(unsafe.Add(a,_consts[187]))
Fn37808(m,F)
a=m.M
goto p
g:c=28251332
goto a
h:c=28251336
goto a
i:c=28251340
goto a
j:c=28251344
goto a
k:c=28251348
goto a
l:c=28251352
goto a
m:c=28251356
goto a
n:c=28251360
goto a
o:c=28251364
goto a
}
func Fn35259(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
Fn35254(m,a+12,l0,a+4)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn35398(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,G,H,t,u,o,v,w,d,I,b,J,x,y,h,z int32
var p,K,i,j,A,f,q,e,L,c,N,B,k,C,D,r int32
var O,l,n,E,g,s int32
_,_=K,O
if uint32(l1)<=255{goto d
}
if uint32(l1)<=2047{goto e
}
if base.B2i32(l1&-8192!=57344)&base.B2i32(55296<=uint32(l1))==0{goto f
}
if 1114111<uint32(l1){s=0
goto c
}
q= *_i32(a,uint32(l0)+848)
e= *_i32(a,uint32(l0)+828)
L= *_i32(a,uint32(q+e<<2))
if l1<L{goto g
}
c= *_i32(a,uint32(l0)+844)
if c<=e{g=c
goto a
}
N= *_i32(a,uint32(q+c<<2-4))
if N<=l1{g=c
goto a
}
B=(e+c)>>1
if B==e{g=c
goto a
}
k=B
C=e
D=c
h:r= *_i32(a,uint32(q+k<<2))
O=base.B2i32(l1<r)
if l1<r{goto i
}
l=k
j:if l1<r{goto k
}
n=D
l:E=(l+n)>>1
if l!=E{k=E
C=l
D=n
goto h
}
g=n
a:s=g&1
c:return base.I32_extend8_s(s)
d:F=int32(*_u8(a,uint32(l0+l1)+4))
return base.I32_extend8_s(F)
e:G= *_i32(a,uint32(l0+l1&63<<2)+264)
return base.I32_extend8_s(int32(uint32(G)>>(uint(int32(uint32(l1)>>6))%32))&1)
f:H= *_i32(a,uint32(l0+int32(uint32(l1)>>4)&252)+520)
t=int32(uint32(l1)>>12)
u=int32(uint32(H)>>(uint(t)%32))&65537
if uint32(u)<=1{s=u
goto c
}
o= *_i32(a,uint32(l0)+848)
v=2
w=l0+t<<(uint(v)%32)
d= *_i32(a,uint32(w)+776)
I= *_i32(a,uint32(o+d<<(uint(v)%32)))
if l1<I{goto m
}
b= *_i32(a,uint32(w+780))
if b<=d{f=b
goto b
}
J= *_i32(a,uint32(o+b<<2-4))
if J<=l1{f=b
goto b
}
x=(d+b)>>1
if x==d{f=b
goto b
}
y=d
h=x
z=b
n:p= *_i32(a,uint32(o+h<<2))
K=base.B2i32(l1<p)
if l1<p{goto o
}
i=h
p:if l1<p{goto q
}
j=z
r:A=(i+j)>>1
if i!=A{y=i
h=A
z=j
goto n
}
f=j
b:return base.I32_extend8_s(f&1)
m:f=d
goto b
o:i=y
goto p
q:j=h
goto r
g:g=e
goto a
i:l=C
goto j
k:n=k
goto l
}
func Fn35661(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var r,G,b,H,I,J,K,c,u,v,h,f,i,L,w,j int32
var N,x,y,d,O,k,g,l,z,n,A,P,B,C,o,s int32
var p,t,D,Q,e,q,R,E,F,S,T,U,V int32
_,_=I,U
r=0
G=m.G0
b=G-16
m.G0=b
*_i32(a,uint32(l5)+52)=r
H= *_i32(a,uint32(l5))
*_u8(a,uint32(H))=uint8(r)
if r<l3{goto h
}
*_i32(a,uint32(b))=l4
if l4==0{goto i
}
O=Fn37997(m,l4)
a=m.M
*_i32(a,uint32(b)+4)=O
j:E=b+4
F=b
k:S= *_i32(a,uint32(F))
T= *_i32(a,uint32(E))
U=Fn34270(m,l5,S,T,l6)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
m.G0=b+16
return
a:q=b+8
*_i32(a,uint32(q))=e
if e==0{goto l
}
R=Fn37997(m,e)
a=m.M
*_i32(a,uint32(q)+4)=R
m:E=b+12
F=q
goto k
b:if uint32(c)<=uint32(k){e=l4
goto a
}
g=k
l=l4
n:z=int32(*_u8(a,uint32(l)))
if z==0{e=l
goto a
}
if uint32(c)<=uint32(g){o=g
goto d
}
n=g
A=c-g
o:P=int32(*_u8(a,uint32(n)))
if P==47{goto p
}
B=1
C=A-B
if C!=0{n=n+B
A=C
goto o
}
o=c
d:s=z
p=l
q:t=s&255
if t==0{goto e
}
if t==47{goto e
}
D=p+1
Q=int32(*_u8(a,uint32(D)))
s=Q
p=D
goto q
h:I=Fn34270(m,l5,l2,l3,l6)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
K= *_i32(a,uint32(l6))
if 0<K{e=l4
goto a
}
c=l2+l3
if l1<=0{k=l2
goto b
}
u=l0+l1
v=l2+l3
h=l0
f=l2
f:i=h+1
L=int32(*_u8(a,uint32(h)))
if L!=47{goto r
}
s:if uint32(c)<=uint32(f){d=f
goto g
}
w=v-f
j=f
t:N=int32(*_u8(a,uint32(j)))
if N==47{goto u
}
x=1
y=w-x
if y!=0{w=y
j=j+x
goto t
}
d=v
g:if uint32(u)<=uint32(i){k=d
goto b
}
if uint32(d)<uint32(c){h=i
f=d
goto f
}
k=d
goto b
c:return
r:if uint32(i)<uint32(u){h=i
goto f
}
goto s
u:d=j+1
goto g
i: *_i32(a,uint32(b)+4)=0
goto j
v:e=p+base.B2i32(s&255==47)
goto a
p:o=n+1
goto d
w:if uint32(o)<uint32(c){g=o
l=p+base.B2i32(t==47)
goto n
}
goto v
e:goto w
l: *_i32(a,uint32(q)+4)=0
goto m
}
func Fn36821(m*base.Module,l0 int32)int32{b:=m.M
var s,c,w,x,t,y,e,f,z,a,g,h,i,j,u,A int32
var B,k,l,n,o,p,v,C,D,q,r,d int32
s=int32(*(*int8)(unsafe.Add(b,uint32(l0))))
c=s&255
if s<0{goto c
}
a=c
d:if a==0{goto e
}
g= -1
if uint32(a)<32{d=g
goto a
}
if 1114111<uint32(a){d=g
goto a
}
if uint32(a-127)<33{d=g
goto a
}
if uint32(a-918000)<4294049469{goto f
}
h=0
i=333
g:j=base.I32_div_s(h+i,int32(2))
u=j<<3
A= *(*int32)(unsafe.Add(b,uint32(u)+uint32(_consts[198])))
if uint32(A)<uint32(a){goto h
}
B= *(*int32)(unsafe.Add(b,uint32(u)+uint32(_consts[199])))
if uint32(B)<=uint32(a){goto i
}
k=h
l=j-1
j:if k<=l{h=k
i=l
goto g
}
if uint32(a-262142)<4294709506{goto k
}
n=0
o=121
l:p=base.I32_div_s(n+o,int32(2))
v=p<<3
C= *(*int32)(unsafe.Add(b,uint32(v)+uint32(_consts[200])))
if uint32(C)<uint32(a){goto m
}
D= *(*int32)(unsafe.Add(b,uint32(v)+uint32(_consts[201])))
if uint32(D)<=uint32(a){goto n
}
q=n
r=p-1
o:if q<=r{n=q
o=r
goto l
}
d=1
a:return d
c:if c&224==192{goto p
}
if c&240==224{goto q
}
if c&248!=240{goto r
}
x=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
t=63
y=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
e=3
f=c<<18&1835008|x&t<<12|y&t<<6
b:z=int32(*(*uint8)(unsafe.Add(b,uint32(l0+e))))
a=f|z&63
goto d
p:e=1
f=c<<6&1984
goto b
q:w=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
e=2
f=c<<12&61440|w&63<<6
goto b
r:return-1
e:return 0
f:return 1
h:k=j+1
l=i
goto j
i:return 0
k:return 1
m:q=p+1
r=o
goto o
n:return 2
}
func Fn36935(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bH,k,l,H,n,o,y,T,bI,p,U,bJ,V,h,b,e int32
var W,X,Y,bK,bL,Z,bM,aa,bN,bO,ab,ac,bP,bQ,ad,bR int32
var I,ae,J,af,bS,ag,bT,ah,ai,aj,ak,bU,al,bV,am,bW int32
var an,bX,bY,ao,ap,bZ,b0,aq,b1,ar,as,q,K,r,s,z int32
var at,b2,t,au,b3,av,i,c,f,aw,ax,ay,b4,b5,az,b6 int32
var aA,b7,b8,aB,aC,b9,ca,aD,cb,L,aE,N,aF,cc,aG,cd int32
var aH,aI,aJ,aK,ce,aL,cf,aM,cg,aN,ch,ci,aO,aP,cj,ck int32
var aQ,cl,aR,A,B,aS,aT,C,cm,cn,co,aU,aV,cp,cq,cr int32
var aW,aX,cs,ct,cu,aY,aZ,cv,cw,cx,a0,a1,u,O,v,w int32
var D,a2,cy,x,a3,cz,a4,j,d,g,a5,a6,a7,cA,cB,a8 int32
var cC,a9,cD,cE,ba,bb,cF,cG,bc,cH,P,bd,Q,be,cI,bf int32
var cJ,bg,bh,bi,bj,cK,bk,cL,bl,cM,bm,cN,cO,bn,bo,cP int32
var cQ,bp,cR,bq,E,F,br,bs,G,cS,cT,cU,bt,bu,cV,cW int32
var cX,bv,bw,cY,cZ,c0,bx,by,c1,c2,c3,bz,R,S,bA,bB int32
var bC,bD,c4,bE,bF,c5,bG int32
bH=m.G0
k=bH-512
m.G0=k
l=0
H=26718864
for{n=l0+l
o=l2+l
y=2
T=o+y
bI=int32(*_i16(a,uint32(T)))
p=l1+l
U=p+y
bJ=int32(*_i16(a,uint32(U)))
V=bI*bJ
h= -218038272
b=16
e= -3329
W=int32(*_i16(a,uint32(H)))
X=(V*h>>(uint(b)%32)*e+V)>>(uint(b)%32)*W
Y=int32(uint32(X*h>>(uint(b)%32)*e+X)>>(uint(b)%32))
*_u16(a,uint32(n))=uint16(Y)
bK=int32(*_i16(a,uint32(o)))
bL=int32(*_i16(a,uint32(p)))
Z=bK*bL
bM=Y+int32(uint32(Z*h>>(uint(b)%32)*e+Z)>>(uint(b)%32))
*_u16(a,uint32(n))=uint16(bM)
aa=n+y
bN=int32(*_i16(a,uint32(T)))
bO=int32(*_i16(a,uint32(p)))
ab=bN*bO
ac=int32(uint32(ab*h>>(uint(b)%32)*e+ab)>>(uint(b)%32))
*_u16(a,uint32(aa))=uint16(ac)
bP=int32(*_i16(a,uint32(o)))
bQ=int32(*_i16(a,uint32(U)))
ad=bP*bQ
bR=int32(uint32(ad*h>>(uint(b)%32)*e+ad)>>(uint(b)%32))+ac
*_u16(a,uint32(aa))=uint16(bR)
I=4
ae=n+I
J=6
af=o+J
bS=int32(*_i16(a,uint32(af)))
ag=p+J
bT=int32(*_i16(a,uint32(ag)))
ah=bS*bT
ai=W*((ah*h>>(uint(b)%32)*e+ah)>>(uint(b)%32))
aj=int32(uint32(ai*218038272>>(uint(b)%32)*e-ai)>>(uint(b)%32))
*_u16(a,uint32(ae))=uint16(aj)
ak=o+I
bU=int32(*_i16(a,uint32(ak)))
al=p+I
bV=int32(*_i16(a,uint32(al)))
am=bU*bV
bW=aj+int32(uint32(am*h>>(uint(b)%32)*e+am)>>(uint(b)%32))
*_u16(a,uint32(ae))=uint16(bW)
an=n+J
bX=int32(*_i16(a,uint32(af)))
bY=int32(*_i16(a,uint32(al)))
ao=bX*bY
ap=int32(uint32(ao*h>>(uint(b)%32)*e+ao)>>(uint(b)%32))
*_u16(a,uint32(an))=uint16(ap)
bZ=int32(*_i16(a,uint32(ak)))
b0=int32(*_i16(a,uint32(ag)))
aq=bZ*b0
b1=int32(uint32(aq*h>>(uint(b)%32)*e+aq)>>(uint(b)%32))+ap
*_u16(a,uint32(an))=uint16(b1)
ar=l+8
if ar!=512{l=ar
H=H+y
continue
}
break
break
}
as=512
q=0
K=26718864
for{r=k+q
s=l2+as+q
z=2
at=s+z
b2=int32(*_i16(a,uint32(at)))
t=l1+as+q
au=t+z
b3=int32(*_i16(a,uint32(au)))
av=b2*b3
i= -218038272
c=16
f= -3329
aw=int32(*_i16(a,uint32(K)))
ax=(av*i>>(uint(c)%32)*f+av)>>(uint(c)%32)*aw
ay=int32(uint32(ax*i>>(uint(c)%32)*f+ax)>>(uint(c)%32))
*_u16(a,uint32(r))=uint16(ay)
b4=int32(*_i16(a,uint32(s)))
b5=int32(*_i16(a,uint32(t)))
az=b4*b5
b6=ay+int32(uint32(az*i>>(uint(c)%32)*f+az)>>(uint(c)%32))
*_u16(a,uint32(r))=uint16(b6)
aA=r+z
b7=int32(*_i16(a,uint32(at)))
b8=int32(*_i16(a,uint32(t)))
aB=b7*b8
aC=int32(uint32(aB*i>>(uint(c)%32)*f+aB)>>(uint(c)%32))
*_u16(a,uint32(aA))=uint16(aC)
b9=int32(*_i16(a,uint32(s)))
ca=int32(*_i16(a,uint32(au)))
aD=b9*ca
cb=int32(uint32(aD*i>>(uint(c)%32)*f+aD)>>(uint(c)%32))+aC
*_u16(a,uint32(aA))=uint16(cb)
L=4
aE=r+L
N=6
aF=s+N
cc=int32(*_i16(a,uint32(aF)))
aG=t+N
cd=int32(*_i16(a,uint32(aG)))
aH=cc*cd
aI=aw*((aH*i>>(uint(c)%32)*f+aH)>>(uint(c)%32))
aJ=int32(uint32(aI*218038272>>(uint(c)%32)*f-aI)>>(uint(c)%32))
*_u16(a,uint32(aE))=uint16(aJ)
aK=s+L
ce=int32(*_i16(a,uint32(aK)))
aL=t+L
cf=int32(*_i16(a,uint32(aL)))
aM=ce*cf
cg=aJ+int32(uint32(aM*i>>(uint(c)%32)*f+aM)>>(uint(c)%32))
*_u16(a,uint32(aE))=uint16(cg)
aN=r+N
ch=int32(*_i16(a,uint32(aF)))
ci=int32(*_i16(a,uint32(aL)))
aO=ch*ci
aP=int32(uint32(aO*i>>(uint(c)%32)*f+aO)>>(uint(c)%32))
*_u16(a,uint32(aN))=uint16(aP)
cj=int32(*_i16(a,uint32(aK)))
ck=int32(*_i16(a,uint32(aG)))
aQ=cj*ck
cl=int32(uint32(aQ*i>>(uint(c)%32)*f+aQ)>>(uint(c)%32))+aP
*_u16(a,uint32(aN))=uint16(cl)
aR=q+8
if aR!=512{q=aR
K=K+z
continue
}
break
break
}
A= -512
for{B=l0+A
aS=512
aT=B+aS
C=A+k
cm=int32(*_u16(a,uint32(C+aS)))
cn=int32(*_u16(a,uint32(aT)))
co=cm+cn
*_u16(a,uint32(aT))=uint16(co)
aU=514
aV=B+aU
cp=int32(*_u16(a,uint32(C+aU)))
cq=int32(*_u16(a,uint32(aV)))
cr=cp+cq
*_u16(a,uint32(aV))=uint16(cr)
aW=516
aX=B+aW
cs=int32(*_u16(a,uint32(C+aW)))
ct=int32(*_u16(a,uint32(aX)))
cu=cs+ct
*_u16(a,uint32(aX))=uint16(cu)
aY=518
aZ=B+aY
cv=int32(*_u16(a,uint32(C+aY)))
cw=int32(*_u16(a,uint32(aZ)))
cx=cv+cw
*_u16(a,uint32(aZ))=uint16(cx)
a0=A+8
if a0!=0{A=a0
continue
}
break
break
}
a1=1024
u=0
O=26718864
for{v=k+u
w=l2+a1+u
D=2
a2=w+D
cy=int32(*_i16(a,uint32(a2)))
x=l1+a1+u
a3=x+D
cz=int32(*_i16(a,uint32(a3)))
a4=cy*cz
j= -218038272
d=16
g= -3329
a5=int32(*_i16(a,uint32(O)))
a6=(a4*j>>(uint(d)%32)*g+a4)>>(uint(d)%32)*a5
a7=int32(uint32(a6*j>>(uint(d)%32)*g+a6)>>(uint(d)%32))
*_u16(a,uint32(v))=uint16(a7)
cA=int32(*_i16(a,uint32(w)))
cB=int32(*_i16(a,uint32(x)))
a8=cA*cB
cC=a7+int32(uint32(a8*j>>(uint(d)%32)*g+a8)>>(uint(d)%32))
*_u16(a,uint32(v))=uint16(cC)
a9=v+D
cD=int32(*_i16(a,uint32(a2)))
cE=int32(*_i16(a,uint32(x)))
ba=cD*cE
bb=int32(uint32(ba*j>>(uint(d)%32)*g+ba)>>(uint(d)%32))
*_u16(a,uint32(a9))=uint16(bb)
cF=int32(*_i16(a,uint32(w)))
cG=int32(*_i16(a,uint32(a3)))
bc=cF*cG
cH=int32(uint32(bc*j>>(uint(d)%32)*g+bc)>>(uint(d)%32))+bb
*_u16(a,uint32(a9))=uint16(cH)
P=4
bd=v+P
Q=6
be=w+Q
cI=int32(*_i16(a,uint32(be)))
bf=x+Q
cJ=int32(*_i16(a,uint32(bf)))
bg=cI*cJ
bh=a5*((bg*j>>(uint(d)%32)*g+bg)>>(uint(d)%32))
bi=int32(uint32(bh*218038272>>(uint(d)%32)*g-bh)>>(uint(d)%32))
*_u16(a,uint32(bd))=uint16(bi)
bj=w+P
cK=int32(*_i16(a,uint32(bj)))
bk=x+P
cL=int32(*_i16(a,uint32(bk)))
bl=cK*cL
cM=bi+int32(uint32(bl*j>>(uint(d)%32)*g+bl)>>(uint(d)%32))
*_u16(a,uint32(bd))=uint16(cM)
bm=v+Q
cN=int32(*_i16(a,uint32(be)))
cO=int32(*_i16(a,uint32(bk)))
bn=cN*cO
bo=int32(uint32(bn*j>>(uint(d)%32)*g+bn)>>(uint(d)%32))
*_u16(a,uint32(bm))=uint16(bo)
cP=int32(*_i16(a,uint32(bj)))
cQ=int32(*_i16(a,uint32(bf)))
bp=cP*cQ
cR=int32(uint32(bp*j>>(uint(d)%32)*g+bp)>>(uint(d)%32))+bo
*_u16(a,uint32(bm))=uint16(cR)
bq=u+8
if bq!=512{u=bq
O=O+D
continue
}
break
break
}
E= -512
for{F=l0+E
br=512
bs=F+br
G=E+k
cS=int32(*_u16(a,uint32(G+br)))
cT=int32(*_u16(a,uint32(bs)))
cU=cS+cT
*_u16(a,uint32(bs))=uint16(cU)
bt=514
bu=F+bt
cV=int32(*_u16(a,uint32(G+bt)))
cW=int32(*_u16(a,uint32(bu)))
cX=cV+cW
*_u16(a,uint32(bu))=uint16(cX)
bv=516
bw=F+bv
cY=int32(*_u16(a,uint32(G+bv)))
cZ=int32(*_u16(a,uint32(bw)))
c0=cY+cZ
*_u16(a,uint32(bw))=uint16(c0)
bx=518
by=F+bx
c1=int32(*_u16(a,uint32(G+bx)))
c2=int32(*_u16(a,uint32(by)))
c3=c1+c2
*_u16(a,uint32(by))=uint16(c3)
bz=E+8
if bz!=0{E=bz
continue
}
break
break
}
R=0
for{S=l0+R
bA=int32(*_i16(a,uint32(S)))
bB=20159
bC=26
bD= -3329
c4=bA*bB>>(uint(bC)%32)*bD+bA
*_u16(a,uint32(S))=uint16(c4)
bE=S+2
bF=int32(*_i16(a,uint32(bE)))
c5=bF*bB>>(uint(bC)%32)*bD+bF
*_u16(a,uint32(bE))=uint16(c5)
bG=R+4
if bG!=512{R=bG
continue
}
break
break
}
m.G0=k+512
return
}
func Fn37145(m*base.Module,l0 int32){a:=m.M
var q,r,s,d,j,t,k,l,b,u,v,w,x,e,n,f int32
var y,z,i,A,B,C,D,o,p,g,E,F,h,G,H,I int32
var J int32
var c int64
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
d=s-16
m.G0=d
if l0==0{goto d
}
j= *_i32(a,uint32(l0)+28)
if j!=0{goto f
}
g:k= *_i32(a,uint32(l0)+40)
if k==0{goto a
}
l= *_i32(a,uint32(l0)+32)
if l!=0{goto h
}
g=k
i:E= *_i32(a,uint32(g)+236)
F= *_i32(a,uint32(E)+12)
if 49<F{goto a
}
c=0
*_i64(a,uint32(l0)+40)=c
*_i64(a,uint32(l0)+32)=c
*_i64(a,uint32(l0)+24)=c
*_i64(a,uint32(l0)+16)=c
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0))=c
*_i32(a,uint32(l0)+40)=g
h= *_i32(a,uint32(g)+236)
G= *_i32(a,uint32(h)+8)
*_i32(a,uint32(h)+8)=l0
*_i32(a,uint32(l0))=G
H= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+12)=H+1
d:m.G0=d+16
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn16142(m,j)
a=m.M
t=m.ExcPending
if t==0{goto g
}
b:return
a:I= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[I].(func(*base.Module,int32))(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto d
h:b=l
j:u= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+32)=u
v= *_i32(a,uint32(b)+36)
switch v-1{case 0:goto k
case 1:goto l
default:}
A= *(*int32)(unsafe.Add(a,_consts[113]))
B= *(*int32)(unsafe.Add(a,_consts[114]))
C= *_i32(a,uint32(b)+36)
*_i32(a,uint32(d))=C
m.T0[A].(func(*base.Module,int32,int32,int32))(m,B,9771119,d)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
c:o= *_i32(a,uint32(l0)+32)
if o!=0{b=o
goto j
}
p= *_i32(a,uint32(l0)+40)
if p==0{goto a
}
g=p
goto i
l:e= *_i32(a,uint32(l0)+40)
if e!=0{goto m
}
n: *_i32(a,uint32(b)+36)=2
goto c
k:w= *_i32(a,uint32(l0)+40)
Fn37143(m,w,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto c
m:n=0
*_i32(a,uint32(b)+28)=n
f= *_i32(a,uint32(e)+240)
if f==n{goto o
}
y=int32(*_u8(a,uint32(f)+44))
if y&2!=0{z= *_i32(a,uint32(f)+32)
*_i32(a,uint32(b)+24)=z
*_i32(a,uint32(f)+32)=b
*_i32(a,uint32(b)+36)=2
goto c
}
o:i= *_i32(a,uint32(e)+244)
*_i32(a,uint32(b)+24)=i
if i!=0{goto p
}
q: *_i32(a,uint32(e)+244)=b
goto n
p: *_i32(a,uint32(i)+28)=b
goto q
}
func Fn37204(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var p,b,c,ae,af,ag,ah,ai,q,aj,r,s,t,u,P,ak int32
var Q,h,v,w,x,y,z,A,R,al,S,i,T,am,U,g int32
var d,an,ao,V,ap,B,C,D,E,W,aq,X,j,F,G,H int32
var I,J,K,Y,ar,Z,k,aa,e,ab,L,l,as,ac,n,N int32
var at,au,O,f int32
var ad,o float64
p=0
if l1==p{f=p
goto a
}
b=l1
c=p
k:ae= *_i32(a,uint32(b)+4)
if ae==9{f=c
goto a
}
if l3!=0{goto l
}
m:if l2!=0{goto n
}
q= *_i32(a,uint32(b)+4)
aj= *_i32(a,uint32(l1)+4)
if q!=aj{ac=q
n=c
goto o
}
if q==18{o=float64(1)
goto h
}
r= *_i32(a,uint32(b)+8)
s= *_i32(a,uint32(l1)+8)
if r==s{goto p
}
if r==0{goto q
}
if s==0{goto r
}
t=r
u=s
s:P=int32(*_u8(a,uint32(t)))
ak=int32(*_u8(a,uint32(u)))
if P!=ak{goto t
}
Q=1
if P!=0{t=t+Q
u=u+Q
goto s
}
h=1
c:if h==0{l=c
goto d
}
v= *_i32(a,uint32(b)+36)
w= *_i32(a,uint32(l1)+36)
if v==w{goto u
}
if v==0{l=c
goto d
}
if w==0{l=c
goto d
}
x= *_i32(a,uint32(v)+8)
y= *_i32(a,uint32(w)+8)
if x==y{goto v
}
if x==0{goto w
}
if y==0{goto x
}
z=x
A=y
y:R=int32(*_u8(a,uint32(z)))
al=int32(*_u8(a,uint32(A)))
if R!=al{goto z
}
S=1
if R!=0{z=z+S
A=A+S
goto y
}
i=1
e:T=i
A:if T==0{l=c
goto d
}
u:ad=float64(1)
am= *_i32(a,uint32(b)+4)
if am==18{o=ad
goto h
}
U= *_i32(a,uint32(b)+28)
if U==0{o=ad
goto h
}
g=U
d=1
B:if l2!=0{goto C
}
V= *_i32(a,uint32(g)+4)
ap= *_i32(a,uint32(l1)+4)
if V!=ap{e=d
goto b
}
if V==18{goto j
}
B= *_i32(a,uint32(g)+8)
C= *_i32(a,uint32(l1)+8)
if B==C{goto D
}
if B==0{goto E
}
if C==0{goto F
}
D=B
E=C
G:W=int32(*_u8(a,uint32(D)))
aq=int32(*_u8(a,uint32(E)))
if W!=aq{goto H
}
X=1
if W!=0{D=D+X
E=E+X
goto G
}
j=1
f:if j==0{e=d
goto b
}
F= *_i32(a,uint32(g)+36)
G= *_i32(a,uint32(l1)+36)
if F==G{goto j
}
if F==0{e=d
goto b
}
if G==0{e=d
goto b
}
H= *_i32(a,uint32(F)+8)
I= *_i32(a,uint32(G)+8)
if H==I{goto I
}
if H==0{goto J
}
if I==0{goto K
}
J=H
K=I
L:Y=int32(*_u8(a,uint32(J)))
ar=int32(*_u8(a,uint32(K)))
if Y!=ar{goto M
}
Z=1
if Y!=0{J=J+Z
K=K+Z
goto L
}
k=1
g:aa=k
N:if aa==0{e=d
goto b
}
j:e=d+1
b:ab= *_i32(a,uint32(g)+28)
if ab!=0{g=ab
d=e
goto B
}
o=base.F64_convert_i32_s(e)
h: *_f64(a,uint32(l4+c<<3))=o
L=c+1
if l5<=L{f=L
goto a
}
l=L
d:as= *_i32(a,uint32(b)+4)
ac=as
n=l
o:if ac==18{goto O
}
au= *_i32(a,uint32(b)+20)
O=au
P:if O!=0{b=O
c=n
goto k
}
f=n
a:return f
l:af=Fn37121(m,l0,b,l3)
a=m.M
ag=m.ExcPending
if ag!=0{goto i
}
if af!=0{f=c
goto a
}
goto m
i:return 0
n:ah=Fn37121(m,l0,b,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto i
}
T=ah
goto A
p:h=1
goto c
q:h=0
goto c
r:h=0
goto c
t:h=0
goto c
v:i=1
goto e
w:i=0
goto e
x:i=0
goto e
z:i=0
goto e
C:an=Fn37121(m,l0,g,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto i
}
aa=an
goto N
D:j=1
goto f
E:j=0
goto f
F:j=0
goto f
H:j=0
goto f
I:k=1
goto g
J:k=0
goto g
K:k=0
goto g
M:k=0
goto g
O:N= *_i32(a,uint32(b))
if N==0{f=n
goto a
}
at= *_i32(a,uint32(N)+4)
if at!=18{O=N
goto P
}
f=n
goto a
}
func Fn37234(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,E,af,ag,F,l,G,n,o,H,ah,I,e,p,J,q int32
var r,K,ai,L,f,b,aj,N,s,O,t,u,P,ak,Q,g int32
var v,R,w,x,S,al,T,h,i,am,U,V,an,c,ao,ap int32
var aq,W,ar,X,y,Y,z,A,Z,as,aa,j,B,ab,C,D int32
var ac,at,ad,k,au,av,aw,ae,ax int32
var ay,az,aA int64
if l0==0{goto a
}
if l1==0{goto a
}
if l2==0{goto a
}
d= *_i32(a,uint32(l2)+12)
if d==0{goto m
}
ag= *_i32(a,uint32(d)+4)
if ag!=1{goto b
}
F= *_i32(a,uint32(d)+36)
if F==0{goto b
}
l= *_i32(a,uint32(F)+8)
G=8772801
if l==G{goto n
}
if l==0{goto o
}
n=l
o=G
p:H=int32(*_u8(a,uint32(n)))
ah=int32(*_u8(a,uint32(o)))
if H!=ah{goto q
}
I=1
if H!=0{n=n+I
o=o+I
goto p
}
e=1
d:if e==0{goto b
}
p= *_i32(a,uint32(d)+8)
J=8764008
if p==J{goto r
}
if p==0{goto s
}
q=p
r=J
t:K=int32(*_u8(a,uint32(q)))
ai=int32(*_u8(a,uint32(r)))
if K!=ai{goto u
}
L=1
if K!=0{q=q+L
r=r+L
goto t
}
f=1
e:if f==0{goto b
}
b=d
v:aj= *_i32(a,uint32(b)+4)
if aj!=1{goto a
}
N= *_i32(a,uint32(b)+36)
if N==0{goto f
}
s= *_i32(a,uint32(N)+8)
O=8772801
if s==O{goto w
}
if s==0{goto x
}
t=s
u=O
y:P=int32(*_u8(a,uint32(t)))
ak=int32(*_u8(a,uint32(u)))
if P!=ak{goto z
}
Q=1
if P!=0{t=t+Q
u=u+Q
goto y
}
g=1
g:if g==0{goto f
}
v= *_i32(a,uint32(b)+8)
R=8764008
if v==R{goto A
}
if v==0{goto B
}
w=v
x=R
C:S=int32(*_u8(a,uint32(w)))
al=int32(*_u8(a,uint32(x)))
if S!=al{goto D
}
T=1
if S!=0{w=w+T
x=x+T
goto C
}
h=1
h:if h==0{goto f
}
i= *_i32(a,uint32(b)+52)
if i==0{goto k
}
am= *_i32(a,uint32(i)+92)
if am==0{goto k
}
U= *_i32(a,uint32(i)+168)
if U!=0{goto E
}
k:V=0
Fn37099(m,l0,V,b,9814886,V)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
return
b:ae=0
Fn37099(m,l0,ae,l2,9725080,ae)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
return
a:return
m:E=0
Fn37099(m,l0,E,l2,9794972,E)
a=m.M
af=m.ExcPending
if af==0{return
}
c:return
n:e=1
goto d
o:e=0
goto d
q:e=0
goto d
r:f=1
goto e
s:f=0
goto e
u:f=0
goto e
l:au= *_i32(a,uint32(l0)+72)
av= *_i32(a,uint32(b)+12)
Fn37243(m,l0,au,av,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
goto a
F:ar= *_i32(a,uint32(b)+4)
if ar!=1{goto a
}
X= *_i32(a,uint32(b)+36)
if X==0{goto a
}
y= *_i32(a,uint32(X)+8)
Y=8772801
if y==Y{goto G
}
if y==0{goto H
}
z=y
A=Y
I:Z=int32(*_u8(a,uint32(z)))
as=int32(*_u8(a,uint32(A)))
if Z!=as{goto J
}
aa=1
if Z!=0{z=z+aa
A=A+aa
goto I
}
j=1
i:if j==0{goto a
}
B= *_i32(a,uint32(b)+8)
ab=8905629
if B==ab{goto K
}
if B==0{goto L
}
C=B
D=ab
M:ac=int32(*_u8(a,uint32(C)))
at=int32(*_u8(a,uint32(D)))
if ac!=at{goto N
}
ad=1
if ac!=0{C=C+ad
D=D+ad
goto M
}
k=1
j:if k==0{goto a
}
goto l
f:goto F
w:g=1
goto g
x:g=0
goto g
z:g=0
goto g
A:h=1
goto h
B:h=0
goto h
D:h=0
goto h
E:c= *_i32(a,uint32(l0)+88)
ao= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=l1
ay= *_i64(a,uint32(c)+56)
az= *_i64(a,uint32(i)+172)
*_i64(a,uint32(c)+56)=az
aA= *_i64(a,uint32(c)+68)
ap=Fn16247(m,U,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto c
}
*_i32(a,uint32(c)+4)=ao
*_i64(a,uint32(c)+68)=aA
*_i64(a,uint32(c)+56)=ay
switch ap+1{case 0:goto O
default:case 2:goto l
}
W= *_i32(a,uint32(b)+24)
if W!=0{b=W
goto v
}
goto a
O: *_i32(a,uint32(l0)+92)=2
return
G:j=1
goto i
H:j=0
goto i
J:j=0
goto i
K:k=1
goto j
L:k=0
goto j
N:k=0
goto j
}
func Fn37576(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32)int32{a:=m.M
var g,d,A,b,e,B,C,h,i,f,j,k,l,D,n,o int32
var p,q,r,E,s,t,u,F,v,G,H,w,x,y,I,c int32
var z int64
g= *_i32(a,uint32(l0))
if g!=0{b=g
goto b
}
d=Fn37541(m,249320,l1)
a=m.M
A=m.ExcPending
if A!=0{goto d
}
*_i32(a,uint32(l0))=d
if d!=0{b=d
goto b
}
return 5
b:e=8
B= *_i32(a,uint32(l3)+24)
switch B-1{case 0:goto e
case 1:goto f
default:c=e
}
a:return c
d:return 0
c:r= *_i32(a,uint32(l3)+4)
if r!=0{goto g
}
s=0
h:t=0
*_u8(a,uint32(b)+2706)=uint8(t)
*_u8(a,uint32(b)+2705)=uint8(s)
z=0
*_i64(a,uint32(b)+464)=z
*_i64(a,uint32(b)+472)=z
*_i32(a,uint32(b)+480)=t
*_u8(a,uint32(b)+2707)=uint8(base.B2i32(l2==4611686018427387905))
if l2==4611686018427387906{goto i
}
j: *_i32(a,uint32(l4))=4096
*_i64(a,uint32(l4)+8)=1172526075905
*_i32(a,uint32(l4)+28)=r
F= *_i32(a,uint32(l3))
*_i32(a,uint32(l4)+4)=F
v= *_i32(a,uint32(l3)+32)
*_i32(a,uint32(l4)+20)=v
G= *_i32(a,uint32(l3)+36)
*_i32(a,uint32(l4)+24)=G
H= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l4)+32)=H
w=v&15
x= *_i32(a,uint32(l3)+28)
if uint32(x)<uint32(w){goto k
}
y=x
l: *_i32(a,uint32(l4)+16)=y
I=Fn37574(m,b,l3)
a=m.M
c=I
goto a
f:h=0
*_u8(a,uint32(b)+2704)=uint8(h)
i= *_i32(a,uint32(l3))
if 1610612736<uint32(i){c=e
goto a
}
f=h
j= -2
m:k=j+2
l=1
if uint32(l<<(uint(f)%32))<uint32(i){f=f+l
j=k
goto m
}
*_i32(a,uint32(b)+uint32(_consts[202]))=k
D= *_i32(a,uint32(l3)+32)
n=D&15
o= *_i32(a,uint32(l3)+28)
if uint32(o)<uint32(n){goto n
}
p=o
o:q=p-1
*_i32(a,uint32(b)+uint32(_consts[203]))=q
*_i32(a,uint32(b)+uint32(_consts[204]))=q
goto c
e:C=1
*_u8(a,uint32(b)+2704)=uint8(C)
goto c
n:p=n
goto o
g:E= *_i32(a,uint32(l3)+8)
s=base.B2i32(E!=0)
goto h
i:u= *_i32(a,uint32(l3)+40)
if 1<uint32(u){c=e
goto a
}
*_u8(a,uint32(b)+2707)=uint8(u)
goto j
k:y=w
goto l
}
func Fn37973(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var H,c,j,u,k,l,f,v,w,I,n,J,K,L,N,o int32
var O,P,p,x,y,q,d,z,g,A,B,b,C,h,Q,D int32
var e,r,E,s,t,i,F,R,G int32
_=P
H=m.G0
c=H-496
m.G0=c
*_i32(a,uint32(c))=l0
if l3<=1{goto a
}
j=l3
u=l0
k=c|4
l=1
c:f=u+(0-l1)
v=2
w=j-v
I= *_i32(a,uint32(l4+w<<(uint(v)%32)))
n=f-I
J=Fn16372(m,l0,n,l2)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if 0<=J{goto d
}
e:o=Fn16372(m,n,f,l2)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P=base.B2i32(0<=o)
if 0<=o{goto f
}
p=f
g: *_i32(a,uint32(k))=p
x=1
y=l+x
if 0<=o{goto h
}
q=w
i:if 1<q{j=q
u=p
k=k+4
l=y
goto c
}
d=y
j:if uint32(d)<2{goto a
}
z=c+d<<2
*_i32(a,uint32(z))=c+240
if l1==0{goto a
}
g=l1
k:A= *_i32(a,uint32(c))
B=256
if uint32(B)<=uint32(g){goto l
}
b=g
m:C=0
h=base.B2i32(b==C)
if h==C{goto n
}
o:D=d& -2
e=c
r=A
p:E=e+4
s= *_i32(a,uint32(E))
if h==0{goto q
}
r: *_i32(a,uint32(e))=b+r
t=e+8
i= *_i32(a,uint32(t))
if h==0{goto s
}
t: *_i32(a,uint32(E))=b+s
F=D-2
if F!=0{D=F
e=t
r=i
goto p
}
if d&1!=0{goto u
}
v:G=g-b
if G!=0{g=G
goto k
}
a:m.G0=c+496
return
b:return
d:L=Fn16372(m,l0,f,l2)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if 0<=L{d=l
goto j
}
goto e
f:p=n
goto g
h:q=j-x
goto i
l:b=B
goto m
n:Q= *_i32(a,uint32(z))
base.MemoryCopy(m,Q,A,b)
goto o
q:base.MemoryCopy(m,r,s,b)
goto r
s:base.MemoryCopy(m,s,i,b)
goto t
u:if h==0{goto w
}
x: *_i32(a,uint32(t))=b+i
goto v
w:R= *_i32(a,uint32(e+12))
base.MemoryCopy(m,i,R,b)
goto x
}
func Fn38027(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aO,L,af,u,G,N,q,al,aP,aQ,aR,aS,t,H,am,b4 int32
var b5,O,aT,aU,b6,b7,f,b8,aV,ag,o,d,b9,v,an,ca int32
var cb,P,aW,aX,aY,aZ,a0,w,Q,ao,R,a1,a2,a3,a4,j int32
var a5,a6,cc,cd,ce,cf,ap,aq,b,h,S,cg,ch,ci,a7,cj int32
var a8,a9,ck,cl,ah,T,x,ar,cm,cn,U,ba,bb,bc,bd,be int32
var y,V,as,W,bf,bg,k,bh,bi,co,cp,cq,cr,at,au,r int32
var av,bj,bk,bl,cs,aw,bm,bn,I,ax,bo,bp,bq,ct,ay,z int32
var cu,br,bs,bt,A,az,aA,aB,J,ai,bu,cv,g,bv,aj,p int32
var e,cw,B,aC,cx,cy,X,bw,bx,by,bz,bA,C,Y,aD,Z int32
var bB,bC,bD,bE,l,bF,bG,cz,cA,cB,cC,aE,aF,c,i,aa int32
var cD,cE,cF,bH,cG,bI,bJ,cH,cI,ak,ab,D,aG,cJ,cK,ac int32
var bK,bL,bM,bN,bO,E,ad,aH,ae,bP,bQ,n,bR,bS,cL,cM int32
var cN,cO,aI,aJ,s,aK,bT,bU,bV,cP,aL,bW,bX,K,aM,bY int32
var bZ,b0,cQ,aN,F,cR,b1,b2,b3 int32
_,_,_,_,_,_,_,_,_,_,_,_=ca,cd,ch,ck,cm,cp,cx,cA,cE,cH,cJ,cM
aO=16
if uint32(l0)<=uint32(aO){goto r
}
L=l0
s:if L&(L-1)==0{goto t
}
af=32
u:if uint32(af)<uint32(L){af=af<<1
goto u
}
u=af
v:if uint32(-64-u)<=uint32(l1){goto w
}
if uint32(l1)<11{goto x
}
G=(l1+19)& -16
y:N=Fn38022(m,u+G+12)
a=m.M
if N==0{goto z
}
q=N-8
if(u-1)&N==0{goto A
}
al=N-4
aP= *_i32(a,uint32(al))
aQ=0
aR=(u+N-1)&(aQ-u)-8
if uint32(aR-q)<=15{goto B
}
aS=aQ
C:t=aR+aS
H=t-q
am=aP&-8-H
if aP&3==0{goto D
}
b5= *_i32(a,uint32(t)+4)
O=1
aT=2
*_i32(a,uint32(t)+4)=am|b5&O|aT
aU=t+am
b6= *_i32(a,uint32(aU)+4)
*_i32(a,uint32(aU)+4)=b6|O
b7= *_i32(a,uint32(al))
*_i32(a,uint32(al))=H|b7&O|aT
f=H+q
b8= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=b8|O
aV= *_i32(a,uint32(q)+4)
if aV&O!=0{b=q
h=H
goto a
}
if aV&2==0{goto g
}
ag= *_i32(a,uint32(q))
o=ag+H
d=q-ag
b9= *(*int32)(unsafe.Add(a,_consts[205]))
if d!=b9{goto E
}
a3= *_i32(a,uint32(f)+4)
a4=3
if a3&a4!=a4{b=d
h=o
goto a
}
*_i32(a,uint32(f)+4)=a3& -2
*(*int32)(unsafe.Add(a,_consts[206]))=o
*_i32(a,uint32(f))=o
*_i32(a,uint32(d)+4)=o|1
d:A=t
m:az= *_i32(a,uint32(A)+4)
if az&3==0{goto b
}
aA=az& -8
if uint32(aA)<=uint32(G+16){goto b
}
aB=1
*_i32(a,uint32(A)+4)=G|az&aB|2
J=A+G
ai=aA-G
*_i32(a,uint32(J)+4)=ai|3
bu=A+aA
cv= *_i32(a,uint32(bu)+4)
*_i32(a,uint32(bu)+4)=cv|aB
g=J+ai
bv= *_i32(a,uint32(J)+4)
if bv&aB!=0{c=J
i=ai
goto c
}
if bv&2==0{goto h
}
aj= *_i32(a,uint32(J))
p=aj+ai
e=J-aj
cw= *(*int32)(unsafe.Add(a,_consts[205]))
if e!=cw{goto F
}
bD= *_i32(a,uint32(g)+4)
bE=3
if bD&bE!=bE{c=e
i=p
goto c
}
*_i32(a,uint32(g)+4)=bD& -2
*(*int32)(unsafe.Add(a,_consts[206]))=p
*_i32(a,uint32(g))=p
*_i32(a,uint32(e)+4)=p|1
b:return A+8
r:L=aO
goto s
t:u=L
goto v
w: *(*int32)(unsafe.Add(a,_consts[16]))=48
return 0
x:G=16
goto y
z:return 0
A:A=q
goto m
B:aS=u
goto C
D: *_i32(a,uint32(t)+4)=am
b4= *_i32(a,uint32(q))
*_i32(a,uint32(t))=b4+H
A=t
goto m
g:goto d
a:S= *_i32(a,uint32(f)+4)
if S&2==0{goto G
}
*_i32(a,uint32(f)+4)=S& -2
*_i32(a,uint32(b+h))=h
*_i32(a,uint32(b)+4)=h|1
r=h
H:if uint32(r)<=255{goto I
}
if uint32(r)<=16777215{goto J
}
I=31
K: *_i32(a,uint32(b)+28)=I
*_i64(a,uint32(b)+16)=0
ax=I<<2
bo= *(*int32)(unsafe.Add(a,_consts[207]))
bp=int32(1)<<(uint(I)%32)
if bo&bp==0{goto L
}
if I!=31{goto M
}
bq=0
N:ct= *_i32(a,uint32(ax)+uint32(_consts[208]))
ay=r<<(uint(bq)%32)
z=ct
O:cu= *_i32(a,uint32(z)+4)
if cu&-8==r{goto P
}
br=z+int32(uint32(ay)>>29)&4
bs= *_i32(a,uint32(br)+16)
if bs!=0{ay=ay<<1
z=bs
goto O
}
*_i32(a,uint32(br+16))=b
*_i32(a,uint32(b)+24)=z
*_i32(a,uint32(b)+12)=b
*_i32(a,uint32(b)+8)=b
goto d
i:if P==0{b=d
h=o
goto a
}
a5= *_i32(a,uint32(d)+28)
a6=a5<<2
cc= *_i32(a,uint32(a6)+uint32(_consts[208]))
if cc==d{goto Q
}
cf= *_i32(a,uint32(P)+16)
if d==cf{goto R
}
*_i32(a,uint32(P)+20)=j
S:if j==0{b=d
h=o
goto a
}
T: *_i32(a,uint32(j)+24)=P
ap= *_i32(a,uint32(d)+16)
if ap!=0{goto U
}
V:aq= *_i32(a,uint32(d)+20)
if aq==0{b=d
h=o
goto a
}
*_i32(a,uint32(j)+20)=aq
*_i32(a,uint32(aq)+24)=j
b=d
h=o
goto a
W:j=0
goto i
X: *_i32(a,uint32(v)+8)=an
*_i32(a,uint32(an)+12)=v
b=d
h=o
goto a
E:v= *_i32(a,uint32(d)+12)
if uint32(ag)<=255{goto Y
}
P= *_i32(a,uint32(d)+24)
if d!=v{goto Z
}
aX= *_i32(a,uint32(d)+20)
if aX!=0{goto aa
}
aY= *_i32(a,uint32(d)+16)
if aY==0{goto W
}
aZ=aY
a0=d+16
ab:Q=aZ
R=a0
w=Q
ao=R
n:a1= *_i32(a,uint32(w)+20)
if a1!=0{Q=a1
R=w+20
w=Q
ao=R
goto n
}
a2= *_i32(a,uint32(w)+16)
if a2!=0{Q=a2
R=w+16
w=Q
ao=R
goto n
}
*_i32(a,uint32(ao))=0
j=w
goto i
Y:an= *_i32(a,uint32(d)+8)
if v!=an{goto X
}
ca=28257612
cb= *(*int32)(unsafe.Add(a,_consts[209]))
*(*int32)(unsafe.Add(a,_consts[209]))=cb&base.I32_rotl(int32(-2),int32(uint32(ag)>>3))
b=d
h=o
goto a
Z:aW= *_i32(a,uint32(d)+8)
*_i32(a,uint32(aW)+12)=v
*_i32(a,uint32(v)+8)=aW
j=v
goto i
aa:aZ=aX
a0=d+20
goto ab
Q: *_i32(a,uint32(a6)+uint32(_consts[208]))=j
if j!=0{goto T
}
cd=28257616
ce= *(*int32)(unsafe.Add(a,_consts[207]))
*(*int32)(unsafe.Add(a,_consts[207]))=ce&base.I32_rotl(int32(-2),a5)
b=d
h=o
goto a
R: *_i32(a,uint32(P)+16)=j
goto S
U: *_i32(a,uint32(j)+16)=ap
*_i32(a,uint32(ap)+24)=j
goto V
e: *_i32(a,uint32(b+T))=T
*_i32(a,uint32(b)+4)=T|1
if b!=a9{r=T
goto H
}
*(*int32)(unsafe.Add(a,_consts[206]))=T
goto d
j:if U==0{goto e
}
bh= *_i32(a,uint32(f)+28)
bi=bh<<2
co= *_i32(a,uint32(bi)+uint32(_consts[208]))
if co==f{goto ac
}
cr= *_i32(a,uint32(U)+16)
if f==cr{goto ad
}
*_i32(a,uint32(U)+20)=k
ae:if k==0{goto e
}
af: *_i32(a,uint32(k)+24)=U
at= *_i32(a,uint32(f)+16)
if at!=0{goto ag
}
ah:au= *_i32(a,uint32(f)+20)
if au==0{goto e
}
*_i32(a,uint32(k)+20)=au
*_i32(a,uint32(au)+24)=k
goto e
ai:k=0
goto j
G:cg= *(*int32)(unsafe.Add(a,_consts[210]))
if cg==f{goto aj
}
a9= *(*int32)(unsafe.Add(a,_consts[205]))
if a9==f{goto ak
}
T=S&-8+h
x= *_i32(a,uint32(f)+12)
if uint32(S)<=255{goto al
}
U= *_i32(a,uint32(f)+24)
if x!=f{goto am
}
bb= *_i32(a,uint32(f)+20)
if bb!=0{goto an
}
bc= *_i32(a,uint32(f)+16)
if bc==0{goto ai
}
bd=bc
be=f+16
ao:V=bd
W=be
y=V
as=W
o:bf= *_i32(a,uint32(y)+20)
if bf!=0{V=bf
W=y+20
y=V
as=W
goto o
}
bg= *_i32(a,uint32(y)+16)
if bg!=0{V=bg
W=y+16
y=V
as=W
goto o
}
*_i32(a,uint32(as))=0
k=y
goto j
aj: *(*int32)(unsafe.Add(a,_consts[210]))=b
ch=28257624
ci= *(*int32)(unsafe.Add(a,_consts[211]))
a7=ci+h
*(*int32)(unsafe.Add(a,_consts[211]))=a7
*_i32(a,uint32(b)+4)=a7|1
cj= *(*int32)(unsafe.Add(a,_consts[205]))
if b!=cj{goto g
}
a8=0
*(*int32)(unsafe.Add(a,_consts[206]))=a8
*(*int32)(unsafe.Add(a,_consts[205]))=a8
goto d
ak: *(*int32)(unsafe.Add(a,_consts[205]))=b
ck=28257620
cl= *(*int32)(unsafe.Add(a,_consts[206]))
ah=cl+h
*(*int32)(unsafe.Add(a,_consts[206]))=ah
*_i32(a,uint32(b)+4)=ah|1
*_i32(a,uint32(b+ah))=ah
goto d
al:ar= *_i32(a,uint32(f)+8)
if ar!=x{*_i32(a,uint32(x)+8)=ar
*_i32(a,uint32(ar)+12)=x
goto e
}
cm=28257612
cn= *(*int32)(unsafe.Add(a,_consts[209]))
*(*int32)(unsafe.Add(a,_consts[209]))=cn&base.I32_rotl(int32(-2),int32(uint32(S)>>3))
goto e
am:ba= *_i32(a,uint32(f)+8)
*_i32(a,uint32(ba)+12)=x
*_i32(a,uint32(x)+8)=ba
k=x
goto j
an:bd=bb
be=f+20
goto ao
ac: *_i32(a,uint32(bi)+uint32(_consts[208]))=k
if k!=0{goto af
}
cp=28257616
cq= *(*int32)(unsafe.Add(a,_consts[207]))
*(*int32)(unsafe.Add(a,_consts[207]))=cq&base.I32_rotl(int32(-2),bh)
goto e
ad: *_i32(a,uint32(U)+16)=k
goto ae
ag: *_i32(a,uint32(k)+16)=at
*_i32(a,uint32(at)+24)=k
goto ah
I:av=r&248
bj=av+28257652
bk= *(*int32)(unsafe.Add(a,_consts[209]))
bl=int32(1)<<(uint(int32(uint32(r)>>3))%32)
if bk&bl==0{goto ap
}
cs= *_i32(a,uint32(av)+uint32(_consts[212]))
aw=cs
aq: *_i32(a,uint32(aw)+12)=b
*_i32(a,uint32(av)+uint32(_consts[212]))=b
*_i32(a,uint32(b)+12)=bj
*_i32(a,uint32(b)+8)=aw
goto d
ap: *(*int32)(unsafe.Add(a,_consts[209]))=int32(int64(bl)|int64(bk))
aw=bj
goto aq
J:bm=base.I32_clz(int32(uint32(r)>>8))
bn=1
I=int32(uint32(r)>>(uint(38-bm)%32))&bn|bm<<(uint(bn)%32)^62
goto K
L: *_i32(a,uint32(ax)+uint32(_consts[208]))=b
*(*int32)(unsafe.Add(a,_consts[207]))=int32(int64(bp)|int64(bo))
*_i32(a,uint32(b)+24)=ax+28257916
*_i32(a,uint32(b)+8)=b
*_i32(a,uint32(b)+12)=b
goto d
M:bq=25-int32(uint32(I)>>1)
goto N
P:bt= *_i32(a,uint32(z)+8)
*_i32(a,uint32(bt)+12)=b
*_i32(a,uint32(z)+8)=b
*_i32(a,uint32(b)+24)=0
*_i32(a,uint32(b)+12)=z
*_i32(a,uint32(b)+8)=bt
goto g
h:goto b
c:aa= *_i32(a,uint32(g)+4)
if aa&2==0{goto ar
}
*_i32(a,uint32(g)+4)=aa& -2
*_i32(a,uint32(c+i))=i
*_i32(a,uint32(c)+4)=i|1
s=i
as:if uint32(s)<=255{goto at
}
if uint32(s)<=16777215{goto au
}
K=31
av: *_i32(a,uint32(c)+28)=K
*_i64(a,uint32(c)+16)=0
aM=K<<2
bY= *(*int32)(unsafe.Add(a,_consts[207]))
bZ=int32(1)<<(uint(K)%32)
if bY&bZ==0{goto aw
}
if K!=31{goto ax
}
b0=0
ay:cQ= *_i32(a,uint32(aM)+uint32(_consts[208]))
aN=s<<(uint(b0)%32)
F=cQ
az:cR= *_i32(a,uint32(F)+4)
if cR&-8==s{goto aA
}
b1=F+int32(uint32(aN)>>29)&4
b2= *_i32(a,uint32(b1)+16)
if b2!=0{aN=aN<<1
F=b2
goto az
}
*_i32(a,uint32(b1+16))=c
*_i32(a,uint32(c)+24)=F
*_i32(a,uint32(c)+12)=c
*_i32(a,uint32(c)+8)=c
goto b
k:if X==0{c=e
i=p
goto c
}
bF= *_i32(a,uint32(e)+28)
bG=bF<<2
cz= *_i32(a,uint32(bG)+uint32(_consts[208]))
if cz==e{goto aB
}
cC= *_i32(a,uint32(X)+16)
if e==cC{goto aC
}
*_i32(a,uint32(X)+20)=l
aD:if l==0{c=e
i=p
goto c
}
aE: *_i32(a,uint32(l)+24)=X
aE= *_i32(a,uint32(e)+16)
if aE!=0{goto aF
}
aG:aF= *_i32(a,uint32(e)+20)
if aF==0{c=e
i=p
goto c
}
*_i32(a,uint32(l)+20)=aF
*_i32(a,uint32(aF)+24)=l
c=e
i=p
goto c
aH:l=0
goto k
aI: *_i32(a,uint32(B)+8)=aC
*_i32(a,uint32(aC)+12)=B
c=e
i=p
goto c
F:B= *_i32(a,uint32(e)+12)
if uint32(aj)<=255{goto aJ
}
X= *_i32(a,uint32(e)+24)
if e!=B{goto aK
}
bx= *_i32(a,uint32(e)+20)
if bx!=0{goto aL
}
by= *_i32(a,uint32(e)+16)
if by==0{goto aH
}
bz=by
bA=e+16
aM:Y=bz
Z=bA
C=Y
aD=Z
p:bB= *_i32(a,uint32(C)+20)
if bB!=0{Y=bB
Z=C+20
C=Y
aD=Z
goto p
}
bC= *_i32(a,uint32(C)+16)
if bC!=0{Y=bC
Z=C+16
C=Y
aD=Z
goto p
}
*_i32(a,uint32(aD))=0
l=C
goto k
aJ:aC= *_i32(a,uint32(e)+8)
if B!=aC{goto aI
}
cx=28257612
cy= *(*int32)(unsafe.Add(a,_consts[209]))
*(*int32)(unsafe.Add(a,_consts[209]))=cy&base.I32_rotl(int32(-2),int32(uint32(aj)>>3))
c=e
i=p
goto c
aK:bw= *_i32(a,uint32(e)+8)
*_i32(a,uint32(bw)+12)=B
*_i32(a,uint32(B)+8)=bw
l=B
goto k
aL:bz=bx
bA=e+20
goto aM
aB: *_i32(a,uint32(bG)+uint32(_consts[208]))=l
if l!=0{goto aE
}
cA=28257616
cB= *(*int32)(unsafe.Add(a,_consts[207]))
*(*int32)(unsafe.Add(a,_consts[207]))=cB&base.I32_rotl(int32(-2),bF)
c=e
i=p
goto c
aC: *_i32(a,uint32(X)+16)=l
goto aD
aF: *_i32(a,uint32(l)+16)=aE
*_i32(a,uint32(aE)+24)=l
goto aG
f: *_i32(a,uint32(c+ab))=ab
*_i32(a,uint32(c)+4)=ab|1
if c!=bJ{s=ab
goto as
}
*(*int32)(unsafe.Add(a,_consts[206]))=ab
goto b
l:if ac==0{goto f
}
bR= *_i32(a,uint32(g)+28)
bS=bR<<2
cL= *_i32(a,uint32(bS)+uint32(_consts[208]))
if cL==g{goto aN
}
cO= *_i32(a,uint32(ac)+16)
if g==cO{goto aO
}
*_i32(a,uint32(ac)+20)=n
aP:if n==0{goto f
}
aQ: *_i32(a,uint32(n)+24)=ac
aI= *_i32(a,uint32(g)+16)
if aI!=0{goto aR
}
aS:aJ= *_i32(a,uint32(g)+20)
if aJ==0{goto f
}
*_i32(a,uint32(n)+20)=aJ
*_i32(a,uint32(aJ)+24)=n
goto f
aT:n=0
goto l
ar:cD= *(*int32)(unsafe.Add(a,_consts[210]))
if cD==g{goto aU
}
bJ= *(*int32)(unsafe.Add(a,_consts[205]))
if bJ==g{goto aV
}
ab=aa&-8+i
D= *_i32(a,uint32(g)+12)
if uint32(aa)<=255{goto aW
}
ac= *_i32(a,uint32(g)+24)
if D!=g{goto aX
}
bL= *_i32(a,uint32(g)+20)
if bL!=0{goto aY
}
bM= *_i32(a,uint32(g)+16)
if bM==0{goto aT
}
bN=bM
bO=g+16
aZ:ad=bN
ae=bO
E=ad
aH=ae
q:bP= *_i32(a,uint32(E)+20)
if bP!=0{ad=bP
ae=E+20
E=ad
aH=ae
goto q
}
bQ= *_i32(a,uint32(E)+16)
if bQ!=0{ad=bQ
ae=E+16
E=ad
aH=ae
goto q
}
*_i32(a,uint32(aH))=0
n=E
goto l
aU: *(*int32)(unsafe.Add(a,_consts[210]))=c
cE=28257624
cF= *(*int32)(unsafe.Add(a,_consts[211]))
bH=cF+i
*(*int32)(unsafe.Add(a,_consts[211]))=bH
*_i32(a,uint32(c)+4)=bH|1
cG= *(*int32)(unsafe.Add(a,_consts[205]))
if c!=cG{goto h
}
bI=0
*(*int32)(unsafe.Add(a,_consts[206]))=bI
*(*int32)(unsafe.Add(a,_consts[205]))=bI
goto b
aV: *(*int32)(unsafe.Add(a,_consts[205]))=c
cH=28257620
cI= *(*int32)(unsafe.Add(a,_consts[206]))
ak=cI+i
*(*int32)(unsafe.Add(a,_consts[206]))=ak
*_i32(a,uint32(c)+4)=ak|1
*_i32(a,uint32(c+ak))=ak
goto b
aW:aG= *_i32(a,uint32(g)+8)
if aG!=D{*_i32(a,uint32(D)+8)=aG
*_i32(a,uint32(aG)+12)=D
goto f
}
cJ=28257612
cK= *(*int32)(unsafe.Add(a,_consts[209]))
*(*int32)(unsafe.Add(a,_consts[209]))=cK&base.I32_rotl(int32(-2),int32(uint32(aa)>>3))
goto f
aX:bK= *_i32(a,uint32(g)+8)
*_i32(a,uint32(bK)+12)=D
*_i32(a,uint32(D)+8)=bK
n=D
goto l
aY:bN=bL
bO=g+20
goto aZ
aN: *_i32(a,uint32(bS)+uint32(_consts[208]))=n
if n!=0{goto aQ
}
cM=28257616
cN= *(*int32)(unsafe.Add(a,_consts[207]))
*(*int32)(unsafe.Add(a,_consts[207]))=cN&base.I32_rotl(int32(-2),bR)
goto f
aO: *_i32(a,uint32(ac)+16)=n
goto aP
aR: *_i32(a,uint32(n)+16)=aI
*_i32(a,uint32(aI)+24)=n
goto aS
at:aK=s&248
bT=aK+28257652
bU= *(*int32)(unsafe.Add(a,_consts[209]))
bV=int32(1)<<(uint(int32(uint32(s)>>3))%32)
if bU&bV==0{goto a0
}
cP= *_i32(a,uint32(aK)+uint32(_consts[212]))
aL=cP
a1: *_i32(a,uint32(aL)+12)=c
*_i32(a,uint32(aK)+uint32(_consts[212]))=c
*_i32(a,uint32(c)+12)=bT
*_i32(a,uint32(c)+8)=aL
goto b
a0: *(*int32)(unsafe.Add(a,_consts[209]))=int32(int64(bV)|int64(bU))
aL=bT
goto a1
au:bW=base.I32_clz(int32(uint32(s)>>8))
bX=1
K=int32(uint32(s)>>(uint(38-bW)%32))&bX|bW<<(uint(bX)%32)^62
goto av
aw: *_i32(a,uint32(aM)+uint32(_consts[208]))=c
*(*int32)(unsafe.Add(a,_consts[207]))=int32(int64(bZ)|int64(bY))
*_i32(a,uint32(c)+24)=aM+28257916
*_i32(a,uint32(c)+8)=c
*_i32(a,uint32(c)+12)=c
goto b
ax:b0=25-int32(uint32(K)>>1)
goto ay
aA:b3= *_i32(a,uint32(F)+8)
*_i32(a,uint32(b3)+12)=c
*_i32(a,uint32(F)+8)=c
*_i32(a,uint32(c)+24)=0
*_i32(a,uint32(c)+12)=F
*_i32(a,uint32(c)+8)=b3
goto h
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
