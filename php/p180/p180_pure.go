//go:build !arm64 && !amd64

package p180
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p179"
"math"
"unsafe"
)
func Fn315(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,J,h,s,K,t,L,j,N,O,u,v,P,w,x,y int32
var z,Q,k,R,l,S,T,A,e,i,U,b,V,W,B,X int32
var Y,d,Z,aa,ab,n,f,ac,g,C,ad,D,ae,E,af,ag int32
var ah,F,ai,aj,ak,al,c,o,am,an,ao,p,ap,q,aq,ar int32
var as,G int32
var at,au,av,aw,ax,ay,H,az,aA,I,aB int64
_,_=ak,an
r=0
J=m.G0
h=J-16
m.G0=h
s=1
K= *_i32(a,uint32(l0)+28)
if K!=s{goto i
}
j=l0+48
N=int32(*_u8(a,uint32(l0)+56))
if N==6{goto j
}
u=1
v=Fn11520(m,j,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if v!=0{k=v
goto e
}
w=j
x=9
y=u
z=4
k:Fn11503(m,x,y,0,z,w)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=h+16
return
e:R= *_i32(a,uint32(k)+16)
l=k+20
S=Fn37997(m,l)
a=m.M
if R!=S{goto l
}
A=12
e=h+A
i=0
U=m.G0
b=U-32
m.G0=b
*_i32(a,uint32(b)+28)=i
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+20)=i
*_i32(a,uint32(b)+16)= -1
V=Fn37997(m,l)
a=m.M
Fn394(m,l,V,b+28,b+24,b+20,b+16,b+A)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
B= *_i32(a,uint32(b)+12)
X= *_i32(a,uint32(B)+8)
if X<=0{goto m
}
n: *_i32(a,uint32(e))=17
g=i
f:C= *_i32(a,uint32(b)+28)
if C!=0{goto o
}
p:D= *_i32(a,uint32(b)+24)
if D!=0{goto q
}
r:E= *_i32(a,uint32(b)+20)
if E!=0{goto s
}
t:ag= *_i32(a,uint32(b)+12)
Fn378(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
m.G0=b+32
F= *_i32(a,uint32(h)+12)
if F!=0{goto u
}
aj= *(*int32)(unsafe.Add(a,_consts[0]))
ak=Fn11547(m,l1,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c= *_i32(a,uint32(l1))
o=c-16
az= *_i64(a,uint32(g)+8)
*_i64(a,uint32(o)+8)=az
aA= *_i64(a,uint32(g))
*_i64(a,uint32(o))=aA
Fn38023(m,g)
a=m.M
I= *_i64(a,uint32(o))
if 9223372036<=uint64(I){goto v
}
p=4
*_i32(a,uint32(c)+40)=p
*_i64(a,uint32(c)+32)=I
*_i32(a,uint32(c)+56)=p
ap= *_i32(a,uint32(c)+44)
q= -4
*_i32(a,uint32(c)+44)=ap&q
aB=int64(*_u32(a,uint32(c-8)))
*_i64(a,uint32(c)+48)=aB
aq= *_i32(a,uint32(c)+60)
*_i32(a,uint32(c)+60)=aq&q
ar= *_i32(a,uint32(c)+76)
*_i32(a,uint32(c)+76)=ar&q
as=int32(*_u8(a,uint32(c-p)))
if as!=0{goto w
}
G=2
x: *_i32(a,uint32(c)+72)=G
goto b
i:t=1
Fn11502(m,t,t)
a=m.M
L=m.ExcPending
if L==0{w=r
x=s
y=r
z=0
goto k
}
a:return
j:O= *_i32(a,uint32(j))
k=O
goto e
l:Fn307(m,17)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
y:d= *_i32(a,uint32(b)+20)
if d==0{goto z
}
Z= *_i32(a,uint32(b)+28)
if Z!=0{goto g
}
aa= *_i32(a,uint32(b)+24)
if aa!=0{goto g
}
ab= *_i32(a,uint32(b)+16)
if ab== -1{goto A
}
g: *_i32(a,uint32(e))=14
c:g=0
goto f
m:Y= *_i32(a,uint32(B)+12)
if Y<=0{goto y
}
goto n
z: *_i32(a,uint32(e))=15
goto c
A:at= *_i64(a,uint32(d))
if 0<at{goto h
}
au= *_i64(a,uint32(d)+8)
if 0<au{goto h
}
av= *_i64(a,uint32(d)+16)
if av<=0{goto B
}
h: *_i32(a,uint32(e))=16
goto c
B:n=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(16)))
f=Fn38022(m,n)
a=m.M
if f==0{goto d
}
ac=int32(*_u8(a,uint32(f-4)))
if ac&3==0{goto d
}
if n==0{goto d
}
base.MemoryFill(m,f,int32(0),n)
d:aw= *_i64(a,uint32(d)+40)
ax= *_i64(a,uint32(d)+32)
ay= *_i64(a,uint32(d)+24)
H=aw+(ax*60+ay*3600)
if!(uint64(H)<=9223372035){*_i32(a,uint32(e))=10
Fn38023(m,f)
a=m.M
goto c
}
*_i32(a,uint32(e))=0
*_i64(a,uint32(f))=H
g=f
goto f
o:Fn369(m,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto p
q:Fn369(m,D)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto r
s:Fn373(m,E)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto t
u:Fn307(m,F)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
v:am= *(*int32)(unsafe.Add(a,_consts[1]))
an=Fn11970(m,am,9517320,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
w:G=3
goto x
}
func Fn519(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,A,b,B,C,D,o,E,F,G,f,H,I,p,J,q int32
var K,r,L,N,O,s,t,P,Q,R,S,T,l,U,V,W int32
var n,X,u,Y,v,w,Z,e,x,aa,g,ab,ac,y,ad,h int32
var ae,z,af,i,j,ag,ah,ai,aj,k,ak,al,am,an int32
var d int64
_=ak
c=0
A=m.G0
b=A-4240
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[2]))=c
*_i32(a,uint32(b)+uint32(_consts[3]))=c
*_i32(a,uint32(b)+uint32(_consts[4]))=c
*_i32(a,uint32(b)+uint32(_consts[5]))=c
*_i32(a,uint32(b)+44)=c
B= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+32))=b+4160
*_i32(a,uint32(b+36))=b+4168
*_i32(a,uint32(b)+16)=b+4172
*_i32(a,uint32(b)+20)=b+4156
*_i32(a,uint32(b)+24)=b+44
*_i32(a,uint32(b)+28)=b+4164
C=Fn11538(m,B,9602854,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto b
}
*_i32(a,uint32(l1)+8)=2
o= *_i32(a,uint32(b)+uint32(_consts[4]))
if o<0{goto f
}
F= *_i32(a,uint32(b)+uint32(_consts[6]))
G= *_i32(a,uint32(b)+uint32(_consts[3]))
f=Fn577(m,F,0,G,o,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if f==0{goto g
}
q= *_i32(a,uint32(b)+44)
if q==0{goto h
}
r= *_i32(a,uint32(b)+uint32(_consts[5]))
L=Fn37997(m,r)
a=m.M
if L!=q{goto i
}
N=Fn10879(m,r,b+48)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto j
}
s=2
t=8827720
k: *_i32(a,uint32(b))=t
Fn494(m,2,s,8635152,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn18570(m,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=b+4240
return
a:return
f:Fn11511(m,3,8841503,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
g:I= *(*int32)(unsafe.Add(a,_consts[7]))
if I==0{goto l
}
m: *_i32(a,uint32(l1)+8)=2
goto b
l:p=0
Fn10898(m,p,2,9425958,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto m
e:l=0
*_i32(a,uint32(b)+uint32(_consts[8]))=l
d=0
*_i64(a,uint32(b)+uint32(_consts[9]))=d
*_i64(a,uint32(b)+uint32(_consts[10]))=d
*_i64(a,uint32(b)+uint32(_consts[11]))=d
*_i64(a,uint32(b)+uint32(_consts[12]))=d
*_i64(a,uint32(b)+uint32(_consts[13]))=d
*_i64(a,uint32(b)+uint32(_consts[14]))=d
*_i64(a,uint32(b)+uint32(_consts[15]))=d
U= *_i32(a,uint32(b)+uint32(_consts[2]))
V=Fn564(m,b+4176,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{k=l
goto c
}
n=Fn17250(m,b+48,8437053)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if n==0{goto n
}
h= *_i32(a,uint32(b)+uint32(_consts[3]))
if h==0{i=h
j=c
goto d
}
ae= *_i32(a,uint32(b)+uint32(_consts[16]))
if ae==0{i=h
j=c
goto d
}
z= *_i32(a,uint32(b)+uint32(_consts[8]))
if z!=0{i=h
j=z
goto d
}
af= *_i32(a,uint32(b)+uint32(_consts[3]))
i=af
j=24170696
d:ag= *_i32(a,uint32(b)+uint32(_consts[4]))
ah=Fn19138(m,n,f,j,i,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto o
}
Fn492(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
p:k=n
c:ak=Fn17198(m,k)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn18570(m,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn565(m,b+4176)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
h:K=0
*_u8(a,uint32(b)+48)=uint8(K)
goto e
j:R=Fn10881(m,b+48)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto e
}
Fn18570(m,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
i:s=1
t=8582139
goto k
n:u=Fn17917(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if u==0{k=l
goto c
}
v= *(*int32)(unsafe.Add(a,_consts[17]))
if v==0{goto q
}
e=v
r:x=u
s:aa= *_i32(a,uint32(e)+64)
g=base.I32_rem_s(aa+1,int32(16))
*_i32(a,uint32(e)+64)=g
ab= *_i32(a,uint32(e)+68)
if ab==g{goto t
}
u: *_i32(a,uint32(e+g<<2))=x
y=Fn17917(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if y!=0{x=y
goto s
}
k=0
goto c
q:w=Fn11492(m,1,72)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[17]))=w
e=w
goto r
t:ac=base.I32_rem_s(base.I32_extend8_s(g+1),int32(16))
*_i32(a,uint32(e)+68)=ac
goto u
o: *_i32(a,uint32(l1)+8)=3
goto p
}
func Fn2501(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,e,b,ac,z,ad,f,ae,g,c,af,ag,h,ah,A,ai int32
var l,n,B,C,D,i,E,j,F,aj,o,ak,al,am,p,an int32
var ao,ap,G,aq,q,ar,as,at,H,au,r,av,aw,ax,I,ay int32
var az,aA,aB,J,K,L,aC,s,aD,N,d,t,u,k,v,aE int32
var aF,O,aG,P,aH,Q,R,S,T,U,V,W,w,X,Y,x int32
var aI,aJ,aK,Z,aa,ab int64
y=0
e=m.G0
b=e+ -64
m.G0=b
ac= *_i32(a,uint32(l0)+28)
if ac!=4{goto i
}
g=l0+48
c= *(*int32)(unsafe.Add(a,_consts[18]))
af=int32(*_u8(a,uint32(l0)+56))
if af==8{goto j
}
o=c
k:if o==0{goto l
}
al= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,al+20,0,g)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:m.G0=b- -64
return
i:z=4
Fn11502(m,z,z)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
ae=m.ExcPending
if ae==0{goto b
}
a:return
c:p=l0- -64
an=int32(*_u8(a,uint32(l0)+72))
if an==4{goto m
}
ao=Fn11526(m,p,e+-8,2)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{goto e
}
G=0
Fn11503(m,9,2,G,G,p)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
j:if c==0{goto c
}
ag= *_i32(a,uint32(g))
h= *_i32(a,uint32(ag)+16)
if h==c{goto c
}
ah=int32(*_u8(a,uint32(c)+16))
if ah&1!=0{goto n
}
D=h
o:i= *_i32(a,uint32(D)+8)
E=base.B2i32(i==c)
if i==c{j=E
goto d
}
if i!=0{D=i
goto o
}
j=E
d:F=j
p:if F!=0{goto c
}
aj= *(*int32)(unsafe.Add(a,_consts[18]))
o=aj
goto k
n:A= *_i32(a,uint32(h)+312)
if A==0{goto q
}
ai= *_i32(a,uint32(h)+328)
l=ai
n=A-1
r:B= *_i32(a,uint32(l))
C=base.B2i32(B==c)
if B==c{j=C
goto d
}
if n!=0{l=l+4
n=n-1
goto r
}
j=C
goto d
q:F=0
goto p
l:Fn11503(m,9,1,0,18,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
e:q=l0+80
ar=int32(*_u8(a,uint32(l0)+88))
if ar==4{goto s
}
as=Fn11526(m,q,e+-16,3)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto f
}
H=0
Fn11503(m,9,3,H,H,q)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
m:aI= *_i64(a,uint32(p))
*_i64(a,uint32(b)+56)=aI
goto e
f:r=l0+96
av=int32(*_u8(a,uint32(l0)+104))
if av==4{goto t
}
aw=Fn11526(m,r,e+-24,4)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto g
}
I=0
Fn11503(m,9,4,I,I,r)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
s:aJ= *_i64(a,uint32(q))
*_i64(a,uint32(b)+48)=aJ
goto f
g:Z= *_i64(a,uint32(b)+56)
if 256<=uint64(Z){goto u
}
aa= *_i64(a,uint32(b)+48)
if 256<=uint64(aa){goto v
}
ab= *_i64(a,uint32(b)+40)
if 256<=uint64(ab){goto w
}
J=base.I32_wrap_i64(Z)
K=base.I32_wrap_i64(aa)
L=base.I32_wrap_i64(ab)
aC= *_i32(a,uint32(g))
s= *_i32(a,uint32(aC-8))
aD= *_i32(a,uint32(s)+uint32(_consts[19]))
if aD==0{goto x
}
x=K<<8+J<<16+L
h: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(x)
goto b
t:aK= *_i64(a,uint32(r))
*_i64(a,uint32(b)+40)=aK
goto g
u: *_i32(a,uint32(b))=255
Fn11511(m,2,9528008,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
v: *_i32(a,uint32(b)+16)=255
Fn11511(m,3,9528008,e+-48)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
w: *_i32(a,uint32(b)+32)=255
Fn11511(m,4,9528008,e+-32)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
y:d=s+6200
t=1
u= -1
k=y
v=y
z:aE= *_i32(a,uint32(d-3112))
if aE==0{goto A
}
W=t
w=u
X=k
B:Y=v+1
if N!=Y{d=d+4
t=W
u=w
k=X
v=Y
goto z
}
x=w
goto h
x:N= *_i32(a,uint32(s)+12)
if 0<N{goto y
}
x= -1
goto h
A:aF= *_i32(a,uint32(d-5160))
O=aF-K
aG= *_i32(a,uint32(d-6184))
P=aG-J
aH= *_i32(a,uint32(d-4136))
Q=aH-L
R= *_i32(a,uint32(d))
S=O*O+P*P+Q*Q+R*R
T=t|base.B2i32(S<k)
if T!=0{goto C
}
U=k
D:if T!=0{goto E
}
V=u
F:W=0
w=V
X=U
goto B
C:U=S
goto D
E:V=v
goto F
}
func Fn2916(m*base.Module,l0 int32,l1 int32){a:=m.M
var ae,x,c,j,g,y,q,k,e,z,h,af,ag,ah,A,ai int32
var B,r,aj,C,D,s,ak,E,F,G,t,H,I,J,K,L int32
var N,O,i,P,b,l,Q,n,o,R,S,T,U,V,W,X int32
var Y,Z,aa,ab,ac,f,p,d,u,v,w int32
var ad int64
ae=m.G0
x=16
c=ae-x
m.G0=c
ad=0
*_i64(a,uint32(c)+8)=ad
*_i64(a,uint32(c))=ad
j= *_i32(a,uint32(l1)+32)
g= *_i32(a,uint32(l1)+12)
y= *_i32(a,uint32(l1))
q= *_i32(a,uint32(l1)+4)
k= *_i32(a,uint32(l1)+8)
e=l1+x
z= *_i32(a,uint32(e)+12)
h=z&15
switch h-1{case 0,1,2,3:goto d
case 4,5,6,7:goto e
case 8,9,10,11:goto f
case 12,13,14:goto g
default:H=y
I=q
J=k
K=g
}
h:L=j^J
N=j^I
O=j^K
i=L+N+O+(H^j)
P=i+N
b=16
l= -2048144789
Q=(int32(uint32(P)>>(uint(b)%32))^P)*l
n=13
o= -1028477387
R=(int32(uint32(Q)>>(uint(n)%32))^Q)*o
S=int32(uint32(R)>>(uint(b)%32))^R
T=(int32(uint32(i)>>(uint(b)%32))^i)*l
U=(int32(uint32(T)>>(uint(n)%32))^T)*o
V=L+i
W=(int32(uint32(V)>>(uint(b)%32))^V)*l
X=(int32(uint32(W)>>(uint(n)%32))^W)*o
Y=int32(uint32(X)>>(uint(b)%32))^X
Z=i+O
aa=(int32(uint32(Z)>>(uint(b)%32))^Z)*l
ab=(int32(uint32(aa)>>(uint(n)%32))^aa)*o
ac=int32(uint32(ab)>>(uint(b)%32))^ab
f=S+(int32(uint32(U)>>(uint(b)%32))^U)+Y+ac
*_i32(a,uint32(c))=f
*_i32(a,uint32(c)+12)=f+ac
*_i32(a,uint32(c)+8)=Y+f
*_i32(a,uint32(c)+4)=f+S
p= -16711936
d=8
*_i32(a,uint32(l0))=int32(uint32((f^base.I32_rotr(f,b))&p)>>(uint(d)%32))^base.I32_rotr(f,d)
u= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l0)+4)=int32(uint32((u^base.I32_rotr(u,b))&p)>>(uint(d)%32))^base.I32_rotr(u,d)
v= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+8)=int32(uint32((v^base.I32_rotr(v,b))&p)>>(uint(d)%32))^base.I32_rotr(v,d)
w= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+12)=int32(uint32((w^base.I32_rotr(w,b))&p)>>(uint(d)%32))^base.I32_rotr(w,d)
m.G0=c+b
return
a:H=y^(t*-888307712|int32(uint32(t*597399067)>>17))*-1425107063
I=E
J=F
K=G
goto h
b:ak= *_i32(a,uint32(e))
E=q^(s*-1752629248|int32(uint32(s*-1425107063)>>16))*951274213
F=C
G=D
t=ak
goto a
c:aj= *_i32(a,uint32(e)+4)
C=k^(r*-1781923840|int32(uint32(r*951274213)>>15))*-1578923117
D=B
s=aj
goto b
g:A=int32(uint32(z)>>(uint(128-h<<3)%32))
ai= *_i32(a,uint32(e)+8)
B=(int32(uint32(A*-1578923117)>>14)|A*776732672)*597399067^g
r=ai
goto c
f:ah= *_i32(a,uint32(e)+8)
B=g
r=int32(uint32(ah)>>(uint(96-h<<3)%32))
goto c
e:ag= *_i32(a,uint32(e)+4)
C=k
D=g
s=int32(uint32(ag)>>(uint(64-h<<3)%32))
goto b
d:af= *_i32(a,uint32(e))
E=q
F=k
G=g
t=int32(uint32(af)>>(uint(32-h<<3)%32))
goto a
}
func Fn2950(m*base.Module,l0 int32,l1 int32){a:=m.M
var R,e,A,f,B,g,h,C,j,D,E,w,F,k,G,l int32
var x,H,y,I,n,d,J,o,K,L,i,N,O int32
var b,P,Q,p,q,r,s,t,u,v,c,z,S,T,U,V int64
var W,X,Y,Z,aa,ab,ac,ad,ae int64
R=m.G0
e=R-16
m.G0=e
A=112
b= *_i64(a,uint32(l1)+64)
f=int32(uint32(base.I32_wrap_i64(b))>>3)&127
if uint32(f)<uint32(A){B=A
}else{B=240
}
g=B-f
P=base.I64_extend_i32_u(g)<<3
Q=P+b
*_i64(a,uint32(l1)+64)=Q
p=56
q=65280
r=40
s=16711680
t=24
u=4278190080
v=8
*_i64(a,uint32(e)+8)=b<<(uint(p)%64)|b&q<<(uint(r)%64)|(b&s<<(uint(t)%64)|b&u<<(uint(v)%64))|(int64(uint64(b)>>(uint(v)%64))&u|int64(uint64(b)>>(uint(t)%64))&s|(int64(uint64(b)>>(uint(r)%64))&q|int64(uint64(b)>>(uint(p)%64))))
c= *_i64(a,uint32(l1)+72)
*_i64(a,uint32(e))=c<<(uint(p)%64)|c&q<<(uint(r)%64)|(c&s<<(uint(t)%64)|c&u<<(uint(v)%64))|(int64(uint64(c)>>(uint(v)%64))&u|int64(uint64(c)>>(uint(t)%64))&s|(int64(uint64(c)>>(uint(r)%64))&q|int64(uint64(c)>>(uint(p)%64))))
if uint64(Q)<uint64(P){*_i64(a,uint32(l1)+72)=c+1
}else{}
h=128-f
if uint32(h)<=uint32(g){C=l1+80
if h!=0{base.MemoryCopy(m,C+f,int32(21277552),h)
}else{}
Fn2945(m,l1,C)
a=m.M
if uint32(f^255)<uint32(g){j=h
for{Fn2945(m,l1,j+21277552)
a=m.M
D=j+128
if uint32(j+255)<uint32(g){j=D
continue
}
break
break
}
E=D
}else{E=h
}
w=E
F=0
}else{w=0
F=f
}
k=l1+80
G=g-w
if G!=0{base.MemoryCopy(m,F+k,w+21277552,G)
}else{}
z= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(l1)+64)=z+128
l=int32(uint32(base.I32_wrap_i64(z))>>3)&127
if 18446744073709551488<=uint64(z){S= *_i64(a,uint32(l1)+72)
*_i64(a,uint32(l1)+72)=S+1
}else{}
if 112<=uint32(l){x=128-l
if x!=0{base.MemoryCopy(m,l+k,e,x)
}else{}
Fn2945(m,l1,k)
a=m.M
H=0
y=x
}else{H=l
y=0
}
I=16-y
if I!=0{base.MemoryCopy(m,H+k,y+e,I)
}else{}
n= -64
for{d=l0+n
J= -64
o=l1+n
K=71
T=int64(*_u8(a,uint32(o+K)))
*_u8(a,uint32(d-J))=uint8(T)
L=70
U=int64(*_u16(a,uint32(o+L)))
*_u8(a,uint32(d+65))=uint8(U)
i=o-J
V= *_i64(a,uint32(i))
W=int64(uint64(V)>>40)
*_u8(a,uint32(d+66))=uint8(W)
N=68
X=int64(*_u32(a,uint32(o+N)))
*_u8(a,uint32(d+67))=uint8(X)
Y= *_i64(a,uint32(i))
Z=int64(uint64(Y)>>24)
*_u8(a,uint32(d+N))=uint8(Z)
aa= *_i64(a,uint32(i))
ab=int64(uint64(aa)>>16)
*_u8(a,uint32(d+69))=uint8(ab)
ac= *_i64(a,uint32(i))
ad=int64(uint64(ac)>>8)
*_u8(a,uint32(d+L))=uint8(ad)
ae= *_i64(a,uint32(i))
*_u8(a,uint32(d+K))=uint8(ae)
O=n+8
if O!=0{n=O
continue
}
break
break
}
base.MemoryFill(m,l1,int32(0),int32(208))
m.G0=e+16
return
}
func Fn3649(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,i,j,c,k,l,n,o,p,d,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=s,u,w,y,A,C,E,G,I,K,N,P,R,T,V,X
_,_,_,_,_,_,_,_,_,_,_,_,_=Z,ab,ad,af,ah,aj,al,an,ap,ar,at,av,ax
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g-384
m.G0=b
base.MemoryFill(m,b+8,int32(0),int32(376))
h= *(*int32)(unsafe.Add(a,_consts[20]))
i=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,8950522,16,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+368)=21360496
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=i
c=Fn11600(m,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[21]))=c
*_i32(a,uint32(c)+292)=2592
l= *(*int32)(unsafe.Add(a,_consts[22]))
base.MemoryFill(m,b+8,int32(0),int32(376))
n= *(*int32)(unsafe.Add(a,_consts[20]))
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,8716024,13,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=o
q=Fn11597(m,b+8,l,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[23]))=q
s=Fn11936(m,9283568,12,1,1,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn11936(m,9238586,12,2,1,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn11936(m,9210976,13,4,1,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn11936(m,9186810,13,8,1,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn11936(m,9197092,17,16,1,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn11936(m,9268808,18,32,1,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn11936(m,9220908,22,64,1,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn11936(m,9187862,17,128,1,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn11936(m,9307410,22,256,1,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn11936(m,9226954,28,512,1,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn11936(m,9245891,27,1024,1,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn11936(m,9209018,31,2048,1,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn11936(m,9172994,20,1,1,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn11936(m,9279449,21,2,1,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn11936(m,9295410,24,1048576,1,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn11936(m,9290776,28,2097152,1,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn11936(m,9226934,19,4194304,1,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn11936(m,9297599,15,0,1,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn11936(m,9272820,16,1,1,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn11936(m,9276908,25,2,1,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn11936(m,9235492,20,3,1,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn11936(m,9175278,17,4,1,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn11936(m,9367127,15,5,1,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn11936(m,9247264,20,6,1,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn11936(m,9251842,21,7,1,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn11936(m,9296613,27,8,1,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn11936(m,9299510,32,9,1,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn11936(m,9382268,16,10,1,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn11936(m,9252949,26,11,1,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
m.G0=b+384
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn3715(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,c,b,C,D,E,F,G,H,I,l,n,J,K,L,o int32
var p,N,O,q,P,r,s,Q,R,S,T,t,d,u,v,U int32
var V,W,X,Y,w,f,g,Z,x,aa,ab,ac,y,e,z,j int32
var ad,ae,af,ag,ah,ai,aj,A,ak,h,i,al,B,am,an,ao int32
var ap,aq,ar int32
k=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+52)=k
*_i32(a,uint32(b)+48)=k
C= *_i32(a,uint32(l0)+28)
D= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(b)+20)=D
E= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b)+28)=E
*_i32(a,uint32(c+-32))=c+ -12
*_i32(a,uint32(c+-28))=c+ -16
*_i32(a,uint32(b)+16)=c+ -4
*_i32(a,uint32(b)+24)=c+ -8
F=Fn11538(m,C,8391140,c+-48)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto b
}
H= *_i32(a,uint32(b)+60)
I= *_i32(a,uint32(H))
l= *_i32(a,uint32(I-24))
if l==0{goto e
}
K= *_i32(a,uint32(b)+56)
L= *_i32(a,uint32(K))
o= *_i32(a,uint32(L-8))
if o==0{goto f
}
O= *_i32(a,uint32(b)+48)
if O!=0{goto g
}
q=0
h:P= *_i32(a,uint32(b)+52)
if P!=0{goto i
}
r=0
j:s=Fn35925(m,l,o,q,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if s!=0{goto k
}
t= *_i32(a,uint32(b)+48)
if t==0{goto c
}
d= *_i32(a,uint32(t))
u= *_i32(a,uint32(d)+24)
v= *_i32(a,uint32(b)+44)
if v==0{goto l
}
if u!=0{goto m
}
Fn13804(m,d+8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
w= *_i32(a,uint32(b)+44)
f=Fn37997(m,w)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
x=g+20
if f!=0{goto n
}
o:aa=0
*_u8(a,uint32(f+x))=uint8(aa)
*_i32(a,uint32(d)+16)=262
*_i32(a,uint32(d)+8)=g
p:ab= *_i32(a,uint32(b)+44)
Fn35945(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c:y= *_i32(a,uint32(b)+52)
if y==0{goto d
}
e= *_i32(a,uint32(y))
z= *_i32(a,uint32(e)+24)
j= *_i32(a,uint32(b)+40)
if j==0{goto q
}
if z!=0{goto r
}
Fn13804(m,e+8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
A= *_i32(a,uint32(b)+40)
ak= *_i32(a,uint32(A)+4)
h= *_i32(a,uint32(A))
i=Fn11462(m,(h+28)&-8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
B=i+20
if h!=0{goto s
}
t:am=0
*_u8(a,uint32(h+B))=uint8(am)
*_i32(a,uint32(e)+16)=262
*_i32(a,uint32(e)+8)=i
u:an= *_i32(a,uint32(b)+40)
ao= *_i32(a,uint32(an)+4)
Fn35945(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+40)
Fn35945(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=3
b:m.G0=b- -64
return
a:return
e:n=0
Fn13876(m,n,9048938,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
f:p=0
Fn13876(m,p,9048812,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
g:q=c+ -20
goto h
i:r=c+ -24
goto j
k:R=Fn35913(m,s)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b))=R
Fn10898(m,0,2,8621738,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:if u!=0{goto v
}
Fn13804(m,d+8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(d)+16)=6
W= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(d)+8)=W
goto c
v:Fn11618(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
m:Fn11620(m,d,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto p
n:base.MemoryCopy(m,x,w,f)
goto o
q:if z!=0{goto w
}
Fn13804(m,e+8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(e)+16)=6
af= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(e)+8)=af
goto d
w:Fn11618(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto d
r:ag= *_i32(a,uint32(j)+4)
ah= *_i32(a,uint32(j))
Fn11621(m,e,ag,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto u
s:base.MemoryCopy(m,B,ak,h)
goto t
}
func Fn3719(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,b,B,C,D,E,F,G,H,d,p,I,J,K,k,q int32
var l,c,L,N,O,e,P,Q,R,f,r,S,s,T,t,U int32
var h,V,W,X,n,u,Y,Z,i,aa,g,ab,ac,ad,v,j int32
var w,x,o,ae,af,y,ag,z,ah int32
var ai,aj,ak,al,am int64
A=m.G0
b=A-48
m.G0=b
B= *_i32(a,uint32(l0)+28)
C= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(b)+4)=C
D= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+12)=D
*_i32(a,uint32(b+16))=b+36
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+8)=b+40
E=Fn11538(m,B,8391943,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto b
}
G= *_i32(a,uint32(b)+44)
H= *_i32(a,uint32(G))
d= *_i32(a,uint32(H-24))
if d==0{goto d
}
J= *_i32(a,uint32(b)+40)
K= *_i32(a,uint32(J))
k= *_i32(a,uint32(K-24))
q=b+32
l=m.G0
c=l+ -64
m.G0=c
*_i32(a,uint32(c)+12)=0
if d!=0{goto e
}
Fn37790(m,9260851,9123493,90,8989206)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+48
return
a:return
d:p=0
Fn13876(m,p,9048938,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
f:if h!=0{goto g
}
n= *_i32(a,uint32(b)+36)
u=Fn13254(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=int32(*_u8(a,uint32(n)+8))
if Z==10{goto h
}
g=n
i:Fn13804(m,g)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(g)+8)=775
*_i32(a,uint32(g))=u
v=g
j: *_i32(a,uint32(b)+36)=v
j= *_i32(a,uint32(b)+32)
if j!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=3
goto b
m:Fn37790(m,9260760,9123493,92,8989206)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:Fn37790(m,9560263,9123493,91,8989206)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:L= *_i32(a,uint32(d))
N=int32(*_u16(a,uint32(L)+48))
if N!=2{goto n
}
if k==0{goto m
}
O= *_i32(a,uint32(k)+4)
if O!=115{goto o
}
e= *_i32(a,uint32(k)+8)
ai= *_i64(a,uint32(e)+8)
aj= *_i64(a,uint32(e)+16)
ak= *_i64(a,uint32(e)+24)
al= *_i64(a,uint32(e)+32)
P= *_i32(a,uint32(e)+40)
am= *_i64(a,uint32(e))
*_i64(a,uint32(c)+16)=am
*_i32(a,uint32(c)+56)=P
*_i64(a,uint32(c)+48)=al
*_i64(a,uint32(c)+40)=ak
*_i64(a,uint32(c)+32)=aj
*_i64(a,uint32(c)+24)=ai
*_i32(a,uint32(c))=l+ -52
Q=Fn36063(m,l+-48,8437055,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q== -1{goto p
}
f=0
q:r= *_i32(a,uint32(c)+12)
if q!=0{goto r
}
Fn36084(m,r,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
s:if f==0{goto t
}
*_i32(a,uint32(d)+4)=f
s= *_i32(a,uint32(d)+12)
if s!=0{goto u
}
v:t= *_i32(a,uint32(d)+8)
if t==0{h=f
goto c
}
Fn36083(m,t,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(d)+8)=0
h=f
c:m.G0=c- -64
goto f
o:h= -9
goto c
p:f= -4
goto q
r: *_i32(a,uint32(q))=r
goto s
t:h=0
goto c
u:Fn36083(m,s,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(d)+12)=0
goto v
g: *_i32(a,uint32(l1)+8)=2
goto b
w:ac=Fn11622(m,i,u)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac== -1{goto b
}
v=i+8
goto j
h:i= *_i32(a,uint32(n))
aa= *_i32(a,uint32(i)+24)
if aa!=0{goto w
}
g=i+8
goto i
k:w= *_i32(a,uint32(j))
if w!=0{goto x
}
z=j
y:Fn35946(m,z)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto l
x:x=w
o=j+4
z:ae= *_i32(a,uint32(b)+36)
Fn11571(m,ae,x)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
y= *_i32(a,uint32(o))
if y!=0{x=y
o=o+4
goto z
}
ag= *_i32(a,uint32(b)+32)
z=ag
goto y
}
func Fn3805(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,Q,p,g,c,q,h,F,l,R,S,T,U,x,y,G int32
var i,j,V,W,X,Y,H,I,f,b,d,k,e,J,n,K int32
var r,z,L,s,t,A,B,C,Z,aa,u,D,E,N,O,v int32
var P,ab,w int32
o=0
Q=m.G0
p=Q-16
m.G0=p
*_i32(a,uint32(p)+12)=l2
g=l1
c=l1
q=o
h=l2
d:F=int32(*_u8(a,uint32(c)))
if F!=37{goto k
}
l=int32(*_u8(a,uint32(c)+1))
if uint32(l)<=82{goto l
}
if l!=83{goto m
}
T= *_i32(a,uint32(h))
U= *_i32(a,uint32(T)+4)
x=h+4
y=U+(c-g)
e:G=c+2
g=G
c=G
q=q+y
h=x
goto d
b:m.G0=p+16
return w
c:if i== -1{w=o
goto b
}
j=Fn3744(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto f
}
if j==0{w=o
goto b
}
W= *_i32(a,uint32(l0)+16)
X=Fn3788(m,j,W,i)
a=m.M
Y=m.ExcPending
if Y!=0{goto f
}
if X==0{goto n
}
*_i32(a,uint32(j)+8)=3
*_i32(a,uint32(p)+12)=l2
I= *_i32(a,uint32(j))
f=i+I
b=I
d=l1
k=l2
e=l1
g:J=int32(*_u8(a,uint32(d)))
if J!=37{goto o
}
n=int32(*_u8(a,uint32(d)+1))
if uint32(n)<=82{goto p
}
if n!=83{goto q
}
t=d-e
if uint32(f-b)<uint32(t){goto a
}
if t!=0{goto r
}
s:A=b+t
B= *_i32(a,uint32(k))
C= *_i32(a,uint32(B)+4)
if uint32(f-A)<uint32(C){goto a
}
if C!=0{goto t
}
u:aa= *_i32(a,uint32(B)+4)
D=k+4
E=A+aa
h:N=d+2
b=E
d=N
k=D
e=N
goto g
v:i=c-g+q
goto c
w:i= -1
goto c
k:if F==0{goto v
}
c=c+1
goto d
i:goto w
x:x=h
y=c-g+1
goto e
l:if l==37{goto x
}
if l!=0{goto i
}
i=c-g+q+1
goto c
m:if l!=115{goto i
}
R= *_i32(a,uint32(h))
S=Fn37997(m,R)
a=m.M
x=h+4
y=S+(c-g)
goto e
f:return 0
n:H= *_i32(a,uint32(l0)+8)
if H==0{goto y
}
*_i32(a,uint32(l0)+8)=H-1
y:w=o
goto b
a: *_i32(a,uint32(j)+4)=i
w=j
goto b
j:if v!=0{goto z
}
A:P=b+v
if 0<f-P{goto B
}
C:goto a
D:O=d-e
if uint32(f-b)<uint32(O){goto a
}
v=O
goto j
o:if J==0{goto D
}
d=d+1
goto g
E:u=d-e+1
if uint32(f-b)<uint32(u){goto a
}
if u!=0{goto F
}
G:D=k
E=b+u
goto h
p:if n==37{goto E
}
if n!=0{goto a
}
K=d-e+1
if uint32(K)<=uint32(f-b){v=K
goto j
}
goto a
q:if n!=115{goto a
}
r=d-e
if uint32(f-b)<uint32(r){goto a
}
if r!=0{goto H
}
I:z=b+r
L= *_i32(a,uint32(k))
s=Fn37997(m,L)
a=m.M
if uint32(f-z)<uint32(s){goto a
}
if s!=0{goto J
}
K:D=k+4
E=s+z
goto h
H:base.MemoryCopy(m,b,e,r)
goto I
J:base.MemoryCopy(m,z,L,s)
goto K
r:base.MemoryCopy(m,b,e,t)
goto s
t:Z= *_i32(a,uint32(B))
base.MemoryCopy(m,A,Z,C)
goto u
F:base.MemoryCopy(m,b,e,u)
goto G
z:base.MemoryCopy(m,b,e,v)
goto A
B:ab=0
*_u8(a,uint32(P))=uint8(ab)
goto C
}
func Fn4939(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,H,I,b,J,K,L,p,N,O,P,g,h,Q,R,S int32
var T,U,V,W,i,X,q,Y,Z,aa,c,r,ab,ac,ad,ae int32
var af,s,ag,j,ah,ai,t,aj,ak,d,al,u,e,k,l,v int32
var am,n,w,an,o,x,ao,y,z,A,ap,aq,ar,as,at,B int32
var au,av,aw,f,ax,C,ay,az,aA,aB,D,aC,aD,aE,aF,E int32
var aG,aH,aI,aJ,F,aK,aL,aM,aN,aO int32
var aP int64
G=m.G0
H=m.G4
if G-H<65536{goto e
}
I=m.G0
b=I-80
m.G0=b
J= *_i32(a,uint32(l0)+28)
K=int32(*_u8(a,uint32(l0)+24))
L= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+36)=L
*_i32(a,uint32(b+48))=b+76
*_i32(a,uint32(b+52))=b+72
*_i32(a,uint32(b)+32)=b+68
*_i32(a,uint32(b)+40)=b- -64
*_i32(a,uint32(b)+44)=b+60
if K==8{goto f
}
p=0
g:N=Fn11539(m,J,p,9510956,b+32)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N== -1{goto b
}
P= *_i32(a,uint32(b)+68)
g= *_i32(a,uint32(P))
h= *_i32(a,uint32(g-8))
if h==0{goto h
}
T= *_i32(a,uint32(h)+8)
if uint32(T)<=1{goto i
}
i= *_i32(a,uint32(b)+60)
if i==0{goto j
}
Z= *_i32(a,uint32(b)+72)
if Z!=i{goto k
}
c= *_i32(a,uint32(h))
r= *_i32(a,uint32(c))
ab= *_i32(a,uint32(r)+4)
ac= *_i32(a,uint32(ab)+96)
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,r)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=i{goto l
}
s= *_i32(a,uint32(b)+72)
if s!=0{goto m
}
n:f=3
c: *_i32(a,uint32(l1)+8)=f
ax=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if ax&1==0{goto b
}
C= *_i32(a,uint32(c))
ay= *_i32(a,uint32(C)+4)
az= *_i32(a,uint32(ay)+108)
aA=m.T0[az].(func(*base.Module,int32)int32)(m,C)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto b
}
D= *_i32(a,uint32(c))
aC= *_i32(a,uint32(D)+4)
aD= *_i32(a,uint32(aC)+116)
aE=m.T0[aD].(func(*base.Module,int32)int32)(m,D)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
E= *_i32(a,uint32(c))
aG= *_i32(a,uint32(E)+4)
aH= *_i32(a,uint32(aG)+108)
aI=m.T0[aH].(func(*base.Module,int32)int32)(m,E)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
F= *_i32(a,uint32(c))
aK= *_i32(a,uint32(F)+4)
aL= *_i32(a,uint32(aK)+112)
aM=m.T0[aL].(func(*base.Module,int32)int32)(m,F)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn5089(m,aE,aI,aM)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
b:m.G0=b+80
return
e:base.Wasm_trap_unreachable()
for{}
f:p=l0+16
goto g
a:return
h:Q= *_i32(a,uint32(g)+16)
R= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(b))=R
Fn13876(m,0,9048228,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
i:U= *_i32(a,uint32(g)+16)
V= *_i32(a,uint32(U)+4)
*_i32(a,uint32(b)+16)=V
Fn13876(m,0,9022407,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
j:X=int32(*_u8(a,uint32(l0)+24))
if X==8{goto o
}
q=2
p:Fn11516(m,q)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
o:q=1
goto p
k:Fn13879(m,8593167,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
l:Fn13879(m,8491289,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
d:Fn11511(m,u,8555673,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
B= *_i32(a,uint32(c))
au= *_i32(a,uint32(B)+4)
av= *_i32(a,uint32(au)+136)
m.T0[av].(func(*base.Module,int32,int32))(m,B,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f=j
goto c
m:ag=int32(*_u8(a,uint32(l0)+24))
j=2
ah= *_i32(a,uint32(b)+64)
ai= *_i32(a,uint32(b)+76)
t= *_i32(a,uint32(c))
aj= *_i32(a,uint32(t)+4)
ak= *_i32(a,uint32(aj)+128)
d=m.T0[ak].(func(*base.Module,int32)int32)(m,t)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if d==0{f=j
goto c
}
if ag==8{goto q
}
u=2
r:e=ai
k=0
l=ah
v=s
s:am=int32(*_u8(a,uint32(l)))
n=(am-98)&255
if 17<uint32(n){goto d
}
if int32(base.Ui32(int32(131205))>>(uint(n)%32))&1==0{goto d
}
w=8
an= *_i32(a,uint32(e+w))
aP= *_i64(a,uint32(e))
o=k+d
x=16
ao=int32(*_u8(a,uint32(n)+uint32(_consts[30])))
*_u8(a,uint32(o+x))=uint8(ao)
*_i32(a,uint32(o+w))=an
*_i64(a,uint32(o))=aP
y=1
z=v-y
if z!=0{e=e+x
k=k+24
l=l+y
v=z
goto s
}
A= *_i32(a,uint32(c))
ap= *_i32(a,uint32(A)+4)
aq= *_i32(a,uint32(ap)+56)
ar=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,A,d)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{f=j
goto c
}
goto n
q:u=1
goto r
}
func Fn4982(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,E,F,b,k,G,H,I,l,J,K,L,e,g,N,O int32
var P,Q,R,S,T,c,h,U,V,W,f,X,n,Y,i,Z int32
var aa,ab,ac,ad,o,p,q,r,ae,af,ag,ah,j,ai,aj,ak int32
var al,am,an,s,t,u,v,ao,ap,aq,ar,as,w,at,au,x int32
var av,aw,ax,ay,y,az,aA,z,aB,aC,aD,aE,aF,A,aG,aH int32
var aI,aJ,aK,B,aL,aM,aN,aO,aP,C,aQ,aR,aS,aT,aU,d int32
var aV int64
D=m.G0
E=m.G4
if D-E<65536{goto f
}
F=m.G0
b=F-96
m.G0=b
k=0
*_i32(a,uint32(b)+92)=k
G= *_i32(a,uint32(l0)+28)
H=int32(*_u8(a,uint32(l0)+24))
I= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+52)=I
*_i32(a,uint32(b)+48)=b+92
*_i32(a,uint32(b)+56)=b+80
*_i32(a,uint32(b)+60)=b+88
if H==8{goto g
}
l=k
h:J=Fn11539(m,G,l,8391713,b+48)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J== -1{goto c
}
L= *_i32(a,uint32(b)+92)
e= *_i32(a,uint32(L))
g= *_i32(a,uint32(e-8))
if g==0{goto i
}
Q= *_i32(a,uint32(g)+8)
if Q==0{goto j
}
c= *_i32(a,uint32(g))
h= *_i32(a,uint32(c))
if h==0{goto k
}
f= *_i32(a,uint32(b)+80)
switch f{case 0,1,2,8,9,11,12,21,37:goto d
case 3,4,5,7,35,43:goto l
case 6,10,13,14,15,16,17,18,19,20,22,23,24,25,26,27,28,29,30,31,32,33,34,36,38,39,40,41,42:goto m
default:}
if uint32(f-201)<3{goto d
}
m:X=int32(*_u8(a,uint32(l0)+24))
if X==8{goto n
}
n=2
o:Fn11511(m,n,8539401,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c:m.G0=b+96
return
f:base.Wasm_trap_unreachable()
for{}
g:l=l0+16
goto h
a:return
i:N= *_i32(a,uint32(e)+16)
O= *_i32(a,uint32(N)+4)
*_i32(a,uint32(b))=O
Fn13876(m,0,9048228,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
j:R= *_i32(a,uint32(e)+16)
S= *_i32(a,uint32(R)+4)
*_i32(a,uint32(b)+16)=S
Fn13876(m,0,9022407,b+16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
k:U= *_i32(a,uint32(e)+16)
V= *_i32(a,uint32(U)+4)
*_i32(a,uint32(b)+32)=V
Fn13876(m,0,9022407,b+32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
b: *_i32(a,uint32(l1)+8)=d
goto c
e:aF= *_i32(a,uint32(c))
A= *_i32(a,uint32(aF))
aG= *_i32(a,uint32(A)+864)
aH= *_i32(a,uint32(aG)+76)
aI=m.T0[aH].(func(*base.Module,int32)int32)(m,A)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(c))
B= *_i32(a,uint32(aK))
aL= *_i32(a,uint32(B)+864)
aM= *_i32(a,uint32(aL)+68)
aN=m.T0[aM].(func(*base.Module,int32)int32)(m,B)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(c))
C= *_i32(a,uint32(aP))
aQ= *_i32(a,uint32(C)+864)
aR= *_i32(a,uint32(aQ)+72)
aS=m.T0[aR].(func(*base.Module,int32)int32)(m,C)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn5089(m,aI,aN,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
d=2
goto b
p:y=2
az=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if az&1==0{d=y
goto b
}
aA= *_i32(a,uint32(c))
z= *_i32(a,uint32(aA))
aB= *_i32(a,uint32(z)+864)
aC= *_i32(a,uint32(aB)+68)
aD=m.T0[aC].(func(*base.Module,int32)int32)(m,z)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{d=y
goto b
}
goto e
l:j= *_i32(a,uint32(b)+88)
ai=int32(*_u8(a,uint32(j)+8))
if ai!=6{goto q
}
s=j
t=f
u=h
r:v= *_i32(a,uint32(u))
ao= *_i32(a,uint32(s))
ap= *_i32(a,uint32(v)+864)
aq= *_i32(a,uint32(ap)+144)
ar=m.T0[aq].(func(*base.Module,int32,int32,int32)int32)(m,v,t,ao+20)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{goto s
}
w=2
at=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if at&1==0{d=w
goto b
}
au= *_i32(a,uint32(c))
x= *_i32(a,uint32(au))
av= *_i32(a,uint32(x)+864)
aw= *_i32(a,uint32(av)+68)
ax=m.T0[aw].(func(*base.Module,int32)int32)(m,x)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto e
}
d=w
goto b
d:i= *_i32(a,uint32(b)+88)
Z=int32(*_u8(a,uint32(i)+8))
if Z!=4{goto t
}
o=f
p=h
q=i
u:aV= *_i64(a,uint32(q))
*_u32(a,uint32(b)+76)=uint32(aV)
r= *_i32(a,uint32(p))
ae= *_i32(a,uint32(r)+864)
af= *_i32(a,uint32(ae)+144)
ag=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,r,o,b+76)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto p
}
d=3
goto b
n:n=1
goto o
t:Fn13640(m,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(c))
ac= *_i32(a,uint32(b)+80)
ad= *_i32(a,uint32(b)+88)
o=ac
p=ab
q=ad
goto u
q:aj=Fn13648(m,j)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto c
}
al= *_i32(a,uint32(c))
am= *_i32(a,uint32(b)+80)
an= *_i32(a,uint32(b)+88)
s=an
t=am
u=al
goto r
s:d=3
goto b
}
func Fn5256(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Z,b,w,x,y,z,i,d,A,j,k,l,n,o,B,p int32
var aa,C,D,h,ab,q,r,s,E,F,G,t,H,u,I,ac int32
var ad,ae,af,ag,ah,ai,c,J,K,aj,ak,al,am,an,ao,ap int32
var aq,e,L,N,ar,O int32
var P,Q,as,at,au,av,aw,ax,ay,az,g,R,f,aA,S,aB int64
var T,aC,U,aD,V,aE,W,aF,X,aG,v,Y,aH int64
Z=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if Z==1{goto l
}
if l2!=0{goto m
}
am=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if am==1{goto n
}
ap=Fn11465(m,l1,1,24)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e=ap
b:if e==0{goto o
}
*_i32(a,uint32(e)+16)=l1
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e))=1
if l2!=0{goto p
}
L=22
q: *_i32(a,uint32(e)+4)=L
N=e+20
if l1!=0{goto r
}
s:ar=0
*_u8(a,uint32(l1+N))=uint8(ar)
O=e
t:return O
l:P=5381
if 8<=uint32(l1){goto u
}
d=l0
f=P
A=l1
v:switch A-1{case 0:B=d
X=f
goto c
case 1:o=d
W=f
goto d
case 2:n=d
V=f
goto e
case 3:l=d
U=f
goto f
case 4:k=d
T=f
goto g
case 5:j=d
S=f
goto h
case 6:goto w
default:v=f
}
x:Y=v|int64(-9223372036854775807-1)
p= *(*int32)(unsafe.Add(a,_consts[34]))
aa= *_i32(a,uint32(p)+144)
C= *_i32(a,uint32(p+aa&base.I32_wrap_i64(v))+168)
if C!=0{goto y
}
z:if l2!=0{goto A
}
ae=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if ae==1{goto B
}
ah=Fn11465(m,l1,1,24)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c=ah
i:if c==0{goto C
}
*_i32(a,uint32(c)+16)=l1
*_i64(a,uint32(c)+8)=0
*_i32(a,uint32(c))=1
if l2!=0{goto D
}
J=22
E: *_i32(a,uint32(c)+4)=J
K=c+20
if l1!=0{goto F
}
G: *_i64(a,uint32(c)+8)=Y
aj=0
*_u8(a,uint32(l1+K))=uint8(aj)
return c
u:b=l0
Q=P
w=l1
H:x=7
as=int64(*_i8(a,uint32(b+x)))
at=int64(*_i8(a,uint32(b+6)))
au=int64(*_i8(a,uint32(b+5)))
av=int64(*_i8(a,uint32(b+4)))
aw=int64(*_i8(a,uint32(b+3)))
ax=int64(*_i8(a,uint32(b+2)))
ay=int64(*_i8(a,uint32(b+1)))
az=int64(*_i8(a,uint32(b)))
g=33
R=as+(at+(au+(av+(aw+(ax+(ay+(az+Q*g)*g)*g)*g)*g)*g)*g)*g
y=8
z=b+y
i=w-y
if uint32(x)<uint32(i){b=z
Q=R
w=i
goto H
}
d=z
f=R
A=i
goto v
c:aG=int64(*_i8(a,uint32(B)))
v=aG+X*33
goto x
d:aF=int64(*_i8(a,uint32(o)))
B=o+1
X=aF+W*33
goto c
e:aE=int64(*_i8(a,uint32(n)))
o=n+1
W=aE+V*33
goto d
f:aD=int64(*_i8(a,uint32(l)))
n=l+1
V=aD+U*33
goto e
g:aC=int64(*_i8(a,uint32(k)))
l=k+1
U=aC+T*33
goto f
h:aB=int64(*_i8(a,uint32(j)))
k=j+1
T=aB+S*33
goto g
w:aA=int64(*_i8(a,uint32(d)))
j=d+1
S=aA+f*33
goto h
y:D=C
I:h=p+144+D<<3
aH= *_i64(a,uint32(h)+8)
if aH!=Y{goto j
}
ab= *_i32(a,uint32(h)+16)
if ab!=l1{goto j
}
q=0
if l1==q{u=q
goto k
}
r=h+20
s=l0
E=l1
J:F=int32(*_u8(a,uint32(r)))
G=int32(*_u8(a,uint32(s)))
if F==G{goto K
}
u=F-G
k:if u==0{O=h
goto t
}
j:I= *_i32(a,uint32(h-4))
if I!=0{D=I
goto I
}
goto z
K:t=1
H=E-t
if H!=0{r=r+t
s=s+t
E=H
goto J
}
u=q
goto k
A:ac=Fn11466(m,l1,1,24)
a=m.M
ad=m.ExcPending
if ad==0{c=ac
goto i
}
a:return 0
B:af=Fn11476(m,l1,1,24)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=af
goto i
C:return 0
D:J=150
goto E
F:base.MemoryCopy(m,K,l0,l1)
goto G
m:ak=Fn11466(m,l1,1,24)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e=ak
goto b
n:an=Fn11476(m,l1,1,24)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e=an
goto b
o:return 0
p:L=150
goto q
r:base.MemoryCopy(m,N,l0,l1)
goto s
}
func Fn5620(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,P,Q,b,f,R,g,S,h,c,T,U,i,V,v,W int32
var p,q,w,x,y,j,z,k,A,X,r,Y,B,C,s,D int32
var E,Z,aa,ab,ac,ad,l,F,ae,af,G,ag,H,ah,ai,aj int32
var d,n,I,J,K,ak,al,am,an,ao,t,ap,aq,ar,as,at int32
var au,av,aw,L,ax,ay,e,az,aA,u,aB,aC,aD,aE,aF,aG int32
var aH,o,aI,aJ,aK int32
var aL,N,aM int64
_=ax
O=m.G0
P=m.G4
if O-P<65536{goto i
}
Q=m.G0
b=Q-48
m.G0=b
*_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+36)=0
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967291{goto j
}
h=l0+48
c= *(*int32)(unsafe.Add(a,_consts[35]))
T=int32(*_u8(a,uint32(l0)+56))
if T==8{goto k
}
r=c
l:if r!=0{goto m
}
Fn11503(m,9,1,0,18,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:m.G0=b+48
return
i:base.Wasm_trap_unreachable()
for{}
j:Fn11502(m,1,4)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
S=m.ExcPending
if S==0{goto b
}
a:return
c:I= *_i32(a,uint32(b)+36)
if I==0{goto n
}
K=I
o:ak=Fn11547(m,l1,K)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak== -1{goto b
}
aM= *_i64(a,uint32(b)+40)
am=Fn5617(m,b+16,h,aM,n,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto p
}
t= *_i32(a,uint32(b)+36)
ap= *_i32(a,uint32(t)+24)
if ap!=0{goto f
}
aq= *_i32(a,uint32(t)+244)
if aq!=0{goto f
}
ar= *_i32(a,uint32(l1))
as= *_i32(a,uint32(b)+16)
*_i32(a,uint32(ar)+24)=as
L=t
q:ax=28089396
ay= *(*int32)(unsafe.Add(a,_consts[36]))
e= *_i32(a,uint32(l1))
*(*int32)(unsafe.Add(a,_consts[36]))=L
az= *_i32(a,uint32(e)+20)
aA= *_i32(a,uint32(az)+64)
u=m.T0[aA].(func(*base.Module,int32)int32)(m,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[36]))=ay
aC= *(*int32)(unsafe.Add(a,_consts[7]))
if aC!=0{goto b
}
if u!=0{goto g
}
if d==0{goto g
}
aD= *_i32(a,uint32(d)+24)
if aD==0{goto b
}
aE= *_i32(a,uint32(b)+36)
aF= *_i32(a,uint32(aE)+4)
*_i32(a,uint32(b))=aF
Fn11511(m,4,8639397,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
h:if uint32(f)<3{d=C
n=l
goto c
}
F=l0+80
ae=Fn11519(m,F,b+36,3,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto r
}
if f!=4{goto s
}
H=l0+96
ah=int32(*_u8(a,uint32(l0)+104))
if ah!=7{goto t
}
aj= *_i32(a,uint32(H))
d=aj
n=l
goto c
m:ac= *_i32(a,uint32(r)+4)
Fn11503(m,3,1,ac+20,0,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
d:B=1
C=0
if f==B{d=C
n=B
goto c
}
s=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D!=4{goto u
}
aL= *_i64(a,uint32(s))
N=aL
E=0
v: *_i64(a,uint32(b)+40)=N
l=E
goto h
k:if c==0{goto d
}
U= *_i32(a,uint32(h))
i= *_i32(a,uint32(U)+16)
if i==c{goto d
}
V=int32(*_u8(a,uint32(c)+16))
if V&1!=0{goto w
}
y=i
x:j= *_i32(a,uint32(y)+8)
z=base.B2i32(j==c)
if j==c{k=z
goto e
}
if j!=0{y=j
goto x
}
k=z
e:A=k
y:if A!=0{goto d
}
X= *(*int32)(unsafe.Add(a,_consts[35]))
r=X
goto l
w:v= *_i32(a,uint32(i)+312)
if v==0{goto z
}
W= *_i32(a,uint32(i)+328)
p=W
q=v-1
A:w= *_i32(a,uint32(p))
x=base.B2i32(w==c)
if w==c{k=x
goto e
}
if q!=0{p=p+4
q=q-1
goto A
}
k=x
goto e
z:A=0
goto y
B:Z=Fn11526(m,s,b+40,2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{l=0
goto h
}
Fn11503(m,9,2,0,1,s)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
u:if D!=1{goto B
}
N=0
E=1
goto v
r:G=0
Fn11503(m,1,3,G,G,F)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
s:d=0
n=l
goto c
t:Fn11503(m,9,4,0,6,H)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
n:J= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+36)=J
K=J
goto o
p:Fn13803(m,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:at= *_i32(a,uint32(b)+16)
Fn11540(m,l1,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn13803(m,b+16)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+36)
L=aw
goto q
g:if u==0{goto b
}
aH= *_i32(a,uint32(b)+36)
o=0
Fn12023(m,u,e,aH,o,o,o,d,o)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *(*int32)(unsafe.Add(a,_consts[7]))
if aJ==0{goto b
}
aK= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=aK|256
goto b
}
func Fn6080(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,d,L,N,b,O,P,Q,R,S,T,U,c,V,W,X int32
var t,Y,Z,aa,u,ab,ac,v,w,e,i,ad,x,ae,y,af int32
var ag,ah,n,z,ai,aj,ak,al,A,am,an,ao,j,ap,B,C int32
var o,f,p,h,D,q,E,F,k,l,G,H,aq,ar,as,r int32
var at,au,g,av,aw,I,ax,s,ay,J,az int32
_,_=P,an
K=m.G0
d=K-16
m.G0=d
*_i32(a,uint32(d)+8)=0
L=int32(*_u8(a,uint32(l0)+24))
if L==8{goto f
}
g:O= *(*int32)(unsafe.Add(a,_consts[38]))
P=Fn11970(m,O,8421528,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=d+16
return
i:U=m.G0
c=U-32
m.G0=c
*_i32(a,uint32(c)+28)=0
V= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+20)=c+24
*_i32(a,uint32(c)+16)=c+28
W=Fn11538(m,V,9599903,c+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!= -1{goto j
}
w= -1
k:m.G0=c+32
if w== -1{goto l
}
e= *_i32(a,uint32(d)+4)
i= *_i32(a,uint32(d))
ad=int32(*_u8(a,uint32(b)+148))
if ad&2!=0{goto m
}
ai=Fn6489(m,b,i,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if 0<=ai{goto d
}
Fn11415(m,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:R=Fn6590(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if 0<=R{goto i
}
Fn6055(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto h
f:N= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(N-8))
if b!=0{goto n
}
goto g
a:return
j:t= *_i32(a,uint32(c)+28)
if t!=0{goto o
}
u=0
ab=Fn6514(m,b,u,d,9281144,9844351,u)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
v=ab
p: *_i32(a,uint32(d+4))=v
w=0
goto k
o: *_i32(a,uint32(c))=t
Y= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+4)=Y
Z=Fn6514(m,b,0,d,9281144,8635180,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
v=Z
goto p
l: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
A=int32(*_u16(a,uint32(b)+148))
if A==0{goto q
}
if A&2!=0{goto e
}
j=Fn6501(m,b,d+12)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if j!=0{goto r
}
s: *_i32(a,uint32(l1)+8)=2
goto b
m:x= *_i32(a,uint32(b)+164)
if x!=0{goto t
}
u:Fn13748(m,b+164,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+164)
ah= *_i32(a,uint32(b)+168)
n=ah
z=ag
v:if e!=0{goto w
}
x: *_i32(a,uint32(b)+168)=e+n
goto d
t:ae= *_i32(a,uint32(b)+172)
y= *_i32(a,uint32(b)+168)
if uint32(e)<uint32(ae-y){n=y
z=x
goto v
}
goto u
w:base.MemoryCopy(m,n+z,i,e)
goto x
q:am= *_i32(a,uint32(d)+8)
an=Fn6508(m,l0,l1,b,0,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
e:as= *_i32(a,uint32(d)+8)
r=Fn6595(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(r)+8)=as
*_i32(a,uint32(r))=4582
au=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(r)+4)=uint8(au)
g= *_i32(a,uint32(l0)+16)
av=int32(*_u8(a,uint32(l0)+24))
if av!=10{goto y
}
s= *_i32(a,uint32(g)+8)
ay= *_i32(a,uint32(g)+12)
J= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l1)+8)=J
*_i32(a,uint32(l1)+4)=ay
*_i32(a,uint32(l1))=s
if J&65280==0{goto b
}
az= *_i32(a,uint32(s))
*_i32(a,uint32(s))=az+1
goto b
r:B=9314852
C=int32(*_u8(a,uint32(j)))
if C==0{goto z
}
o=j+1
f=B
p=6
h=C
A:D=int32(*_u8(a,uint32(f)))
if h!=D{k=f
l=h
goto c
}
if D==0{k=f
l=h
goto c
}
if p==0{k=f
l=h
goto c
}
q=1
E=f+q
F=int32(*_u8(a,uint32(o)))
if F!=0{o=o+q
f=E
p=p-q
h=F
goto A
}
k=E
l=0
c:G=k
H=l
B:aq=int32(*_u8(a,uint32(G)))
Fn11415(m,j)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if H-aq==0{goto e
}
goto s
z:G=B
H=0
goto B
y:aw= *_i32(a,uint32(l0)+20)
I= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=I
*_i32(a,uint32(l1)+4)=aw
*_i32(a,uint32(l1))=g
if I&65280==0{goto b
}
ax= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ax+1
goto b
}
func Fn6412(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,aF,b,aG,n,h,f,aH,o,aI,aJ,O,P,aK,Q,p int32
var aL,aM,R,S,aN,T,q,aO,aP,U,V,aQ,c,r,aR,aS int32
var W,X,aT,d,s,Y,aU,aV,Z,aa,ab,t,u,ac,aW,ad int32
var aX,ae,v,af,w,aY,ag,ah,ai,x,y,aj,aZ,ak,a0,al int32
var z,am,A,an,a1,ao,ap,aq,B,C,ar,a2,as,a3,at,D int32
var au,E,a4,av,aw,ax,F,G,ay,a5,az,a6,aA,H,aB,I int32
var aC,a7,a8,a9,ba,aD,bb,bc,bd,aE,be,bf,bg,bh,bi,bj int32
var bk,bl,J,K,i,j,k,l,bm,g int32
var bn,L,N float64
e=0
aF=m.G0
b=aF-32
m.G0=b
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=0
*_u16(a,uint32(b)+14)=uint16(e)
aG= *_i32(a,uint32(l0)+28)
n=int32(*_i8(a,uint32(l2)))
if uint32(n-97)<26{goto o
}
h=n
p:if h==66{goto q
}
f=4
r:if aG!=f{goto s
}
o=l0+48
aI=int32(*_u8(a,uint32(l0)+56))
if aI==6{goto t
}
O=1
P=Fn11520(m,o,O)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if P==0{J=o
K=O
goto c
}
Q=P
u:p=l0- -64
aL=int32(*_u8(a,uint32(l0)+72))
if aL==6{goto v
}
R=2
S=Fn11520(m,p,R)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if S==0{J=p
K=R
goto c
}
T=S
w:q=l0+80
aO=int32(*_u8(a,uint32(l0)+88))
if aO==6{goto x
}
U=3
V=Fn11520(m,q,U)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if V==0{J=q
K=U
goto c
}
c=V
y:r=l0+96
aR=int32(*_u8(a,uint32(l0)+104))
if aR==6{goto z
}
W=4
X=Fn11520(m,r,W)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if X!=0{d=X
goto f
}
i=r
j=4
k=W
l=9
d:Fn11503(m,l,j,0,k,i)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
g= -1
b:m.G0=b+32
return g
o:h=n&95
goto p
q:f=5
goto r
s:Fn11502(m,f,f)
a=m.M
aH=m.ExcPending
if aH==0{i=e
j=e
k=e
l=1
goto d
}
a:return 0
c:i=J
j=K
k=4
l=9
goto d
t:aJ= *_i32(a,uint32(o))
Q=aJ
goto u
v:aM= *_i32(a,uint32(p))
T=aM
goto w
x:aP= *_i32(a,uint32(q))
c=aP
goto y
f:if h!=66{N=float64(0)
goto e
}
s=l0+112
Y=5
aU=int32(*_u8(a,uint32(l0)+120))
if aU==Y{goto A
}
L=Fn11529(m,s,5)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if base.F64_eq(L,L)!=0{N=L
goto e
}
i=s
j=Y
k=20
l=9
goto d
z:aS= *_i32(a,uint32(r))
d=aS
goto f
e:Z= *_i32(a,uint32(c)+16)
if Z==4{goto B
}
ag=Z
C:if ag==5{goto D
}
E:an=0
Fn10898(m,an,2,9576208,an)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
g= -1
goto b
A:bn= *_f64(a,uint32(s))
N=bn
goto e
g:ao= *_i32(a,uint32(d)+16)
if ao==4{goto F
}
av=ao
G:if av==5{goto H
}
I:aC=0
Fn10898(m,aC,2,9576165,aC)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
g= -1
goto b
B:aa=c+20
ab=9194104
if aa==ab{goto J
}
t=aa
u=ab
ac=4
K:aW=int32(*_u8(a,uint32(t)))
ad=int32(*_u8(a,uint32(aW)+uint32(_consts[39])))
aX=int32(*_u8(a,uint32(u)))
ae=int32(*_u8(a,uint32(aX)+uint32(_consts[39])))
if ad==ae{goto L
}
w=ad-ae
h:if w==0{goto g
}
aY= *_i32(a,uint32(c)+16)
ag=aY
goto C
J:w=0
goto h
M:w=0
goto h
L:v=1
af=ac-v
if af!=0{t=t+v
u=u+v
ac=af
goto K
}
goto M
D:ah=c+20
ai=9193909
if ah==ai{goto N
}
x=ah
y=ai
aj=5
O:aZ=int32(*_u8(a,uint32(x)))
ak=int32(*_u8(a,uint32(aZ)+uint32(_consts[39])))
a0=int32(*_u8(a,uint32(y)))
al=int32(*_u8(a,uint32(a0)+uint32(_consts[39])))
if ak==al{goto P
}
A=ak-al
i:if A==0{goto g
}
goto E
N:A=0
goto i
Q:A=0
goto i
P:z=1
am=aj-z
if am!=0{x=x+z
y=y+z
aj=am
goto O
}
goto Q
j:a8=Fn37997(m,l2)
a=m.M
Fn6483(m,b+16,f,l2,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn6526(m,b+16,Q,l1,l5)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if l5!=0{goto R
}
aD=0
S:Fn6526(m,b+16,T,l1,aD)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if l5==0{goto k
}
bc=int32(*_u16(a,uint32(b)+14))
bd=int32(*_u16(a,uint32(l5)))
if bc==bd{goto k
}
aE=0
Fn10898(m,aE,2,9599531,aE)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+16)
Fn11415(m,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
g= -1
goto b
F:ap=d+20
aq=9194104
if ap==aq{goto T
}
B=ap
C=aq
ar=4
U:a2=int32(*_u8(a,uint32(B)))
as=int32(*_u8(a,uint32(a2)+uint32(_consts[39])))
a3=int32(*_u8(a,uint32(C)))
at=int32(*_u8(a,uint32(a3)+uint32(_consts[39])))
if as==at{goto V
}
E=as-at
l:if E==0{goto j
}
a4= *_i32(a,uint32(d)+16)
av=a4
goto G
T:E=0
goto l
W:E=0
goto l
V:D=1
au=ar-D
if au!=0{B=B+D
C=C+D
ar=au
goto U
}
goto W
H:aw=d+20
ax=9193909
if aw==ax{goto X
}
F=aw
G=ax
ay=5
Y:a5=int32(*_u8(a,uint32(F)))
az=int32(*_u8(a,uint32(a5)+uint32(_consts[39])))
a6=int32(*_u8(a,uint32(G)))
aA=int32(*_u8(a,uint32(a6)+uint32(_consts[39])))
if az==aA{goto Z
}
I=az-aA
m:if I==0{goto j
}
goto I
X:I=0
goto m
aa:I=0
goto m
Z:H=1
aB=ay-H
if aB!=0{F=F+H
G=G+H
ay=aB
goto Y
}
goto aa
R:aD=b+14
goto S
k:Fn6524(m,b+16,c)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn6524(m,b+16,d)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if h==66{goto ab
}
n:bk= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=bk
bl= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=bl
g=0
goto b
ab:Fn6519(m,b+16,N)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto n
goto n
}
func Fn6442(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,ar,b,E,as,q,at,au,F,G,av,H,r,aw,ax,I int32
var J,ay,K,L,N,O,l,P,az,Q,R,e,f,aA,aB,g int32
var S,T,aC,j,U,V,W,s,t,X,aD,Y,aE,Z,u,aa int32
var v,aF,aG,aH,ab,ac,ad,w,x,ae,aI,af,aJ,ag,y,ah int32
var z,aK,aL,d,ai,aj,ak,al,aM,n,o,am,aN,aO,an,aP int32
var aQ,aR,ao,aS,aT,aU,aV,aW,aX,aY,aZ,ap,aq,A,B,C int32
var D,a0,p int32
var h,a1,a2,c,k int64
i=0
ar=m.G0
b=ar-32
m.G0=b
*_i32(a,uint32(b)+24)=i
*_i64(a,uint32(b)+16)=0
E= *_i32(a,uint32(l0)+28)
if E&-2!=2{goto l
}
q=l0+48
at=int32(*_u8(a,uint32(l0)+56))
if at==6{goto m
}
F=1
G=Fn11520(m,q,F)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if G==0{ap=q
aq=F
goto f
}
H=G
n:r=l0- -64
aw=int32(*_u8(a,uint32(l0)+72))
if aw==6{goto o
}
I=2
J=Fn11520(m,r,I)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if J==0{ap=r
aq=I
goto f
}
K=J
p:if E==2{goto c
}
L=l0+80
N=7
O=int32(*_u8(a,uint32(l0)+88))
if O!=N{goto q
}
l= *_i32(a,uint32(L))
if l==0{goto c
}
P= *_i32(a,uint32(l)+20)
if P!=0{goto r
}
c:n=base.B2i32(l4!=0)
k= -1
o=i
g:if 0<=k{goto s
}
am=2
t:Fn6483(m,b+16,o&1|am,9168685,4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn6526(m,b+16,H,l1,l4)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if n!=0{goto u
}
an=0
v:Fn6526(m,b+16,K,l1,an)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if n==0{goto h
}
aQ=int32(*_u16(a,uint32(l4)))
aR=int32(*_u16(a,uint32(b)+14))
if aQ==aR{goto h
}
ao=0
Fn10898(m,ao,2,9599569,ao)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(b)+16)
Fn11415(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
p= -1
d:m.G0=b+32
return p
e:Fn11503(m,D,C,0,B,A)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
p= -1
goto d
l:Fn11502(m,2,3)
a=m.M
as=m.ExcPending
if as==0{A=i
B=0
C=i
D=1
goto e
}
a:return 0
f:A=ap
B=4
C=aq
D=9
goto e
m:au= *_i32(a,uint32(q))
H=au
goto n
o:ax= *_i32(a,uint32(r))
K=ax
goto p
r:az= *_i32(a,uint32(l)+16)
Q=0
R=P
e=az
h= -1
f=i
w:aA=int32(*_u8(a,uint32(l)+8))
if aA&4!=0{goto x
}
aB= *_i32(a,uint32(e)+24)
g=aB
S=e+32
y:T=int32(*_u8(a,uint32(e)+8))
if T==0{c=h
d=f
goto b
}
if g==0{c=h
d=f
goto b
}
if T==10{goto z
}
j=e
A:U= *_i32(a,uint32(g)+16)
if U==2{goto B
}
ab=U
C:if ab!=7{c=h
d=f
goto b
}
ac=g+20
ad=8995438
if ac==ad{goto D
}
w=ac
x=ad
ae=7
E:aI=int32(*_u8(a,uint32(w)))
af=int32(*_u8(a,uint32(aI)+uint32(_consts[39])))
aJ=int32(*_u8(a,uint32(x)))
ag=int32(*_u8(a,uint32(aJ)+uint32(_consts[39])))
if af==ag{goto F
}
z=af-ag
i:if z!=0{c=h
d=f
goto b
}
aK=Fn13668(m,j)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c=h
d=aK
b:ai=R-1
if ai!=0{Q=g
R=ai
e=S
h=c
f=d
goto w
}
aj=0
ak=base.B2i32(l4!=aj)
if l4==aj{n=ak
k=c
o=d
goto g
}
if c== -1{n=ak
k=c
o=d
goto g
}
al=0
Fn10898(m,al,2,8970917,al)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
p= -1
goto d
q:if O==1{goto c
}
A=L
B=N
C=3
D=9
goto e
x:g=Q
S=e+16
goto y
z:aC= *_i32(a,uint32(e))
j=aC+8
goto A
B:V=g+20
W=9139666
if V==W{goto G
}
s=V
t=W
X=2
H:aD=int32(*_u8(a,uint32(s)))
Y=int32(*_u8(a,uint32(aD)+uint32(_consts[39])))
aE=int32(*_u8(a,uint32(t)))
Z=int32(*_u8(a,uint32(aE)+uint32(_consts[39])))
if Y==Z{goto I
}
v=Y-Z
j:if v==0{goto J
}
aH= *_i32(a,uint32(g)+16)
ab=aH
goto C
G:v=0
goto j
K:v=0
goto j
I:u=1
aa=X-u
if aa!=0{s=s+u
t=t+u
X=aa
goto H
}
goto K
J:aF=int32(*_u8(a,uint32(j)+8))
if aF==4{goto L
}
a2=Fn13641(m,j,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c=a2
d=f
goto b
L:a1= *_i64(a,uint32(j))
c=a1
d=f
goto b
D:z=0
goto i
M:z=0
goto i
F:y=1
ah=ae-y
if ah!=0{w=w+y
x=x+y
ae=ah
goto E
}
goto M
s:am=4
goto t
u:an=b+14
goto v
h:if 0<=k{goto N
}
O:if o&1!=0{goto P
}
k:aY= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l2))=aY
aZ= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3))=aZ
p=0
goto d
N:Fn6484(m,b+16,9326517,2)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn6521(m,b+16,k)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto O
P:Fn6484(m,b+16,9308953,7)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto k
goto k
}
func Fn6569(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,D,b,E,F,G,o,g,H,I,J,K,h,i,d,L int32
var N,p,O,P,q,r,s,j,Q,R,f,S,T,U,t,V int32
var W,X,Y,Z,aa,ab,u,ac,v,ad,ae,af,ag,ah,ai,aj int32
var ak,al,am,an,w,ao,ap,aq,ar,as,c,at,x,au,y,av int32
var aw,ax,z,ay,A,az,aA,B,aB,k int32
var l,aC,n,C,aD int64
_,_=aj,ap
e=0
l=0
D=m.G0
b=D-80
m.G0=b
*_i64(a,uint32(b)+24)=l
*_i64(a,uint32(b)+16)=l
*_i64(a,uint32(b)+8)=l
*_i32(a,uint32(l3)+8)=e
*_i32(a,uint32(b)+4)=e
if l2!=0{goto g
}
*_i32(a,uint32(b)+4)=l1
h=l1
i=e
d=0
h:L=Fn13254(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=L
if 0<h{goto i
}
j:if l2!=0{goto k
}
as= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l3)+8)=as
aD= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l3))=aD
l:k=0
c:m.G0=b+80
return k
b:at=int32(*_u8(a,uint32(b)+25))
if at==0{goto d
}
x= *_i32(a,uint32(b)+16)
au= *_i32(a,uint32(x))
y=au-1
*_i32(a,uint32(x))=y
if y!=0{goto d
}
av= *_i32(a,uint32(b)+16)
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d:ax=int32(*_u8(a,uint32(l3)+9))
if ax==0{goto e
}
z= *_i32(a,uint32(l3))
ay= *_i32(a,uint32(z))
A=ay-1
*_i32(a,uint32(z))=A
if A!=0{goto e
}
az= *_i32(a,uint32(l3))
Fn13802(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
e:B= -1
if c==0{k=B
goto c
}
Fn11415(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
k=B
goto c
m:K= *_i32(a,uint32(b)+4)
h=K
i=o
d=g
goto h
g:E=Fn6494(m,l0,b+36,b+8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E<0{c=e
goto b
}
G= *_i32(a,uint32(b)+36)
if G!=36{c=e
goto b
}
aC= *_i64(a,uint32(b)+8)
o=base.I32_wrap_i64(aC)
g=Fn6495(m,l0,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if g==0{c=e
goto b
}
I=Fn6499(m,l0,b+4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if 0<=I{goto m
}
c=g
goto b
a:return 0
i:p=h
n:O=Fn6494(m,l0,b+60,b+40)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O<0{c=d
goto b
}
q= *_i32(a,uint32(b)+60)
switch q-36{case 0,6:goto o
default:c=d
goto b
}
p:goto j
o:r=base.B2i32(q!=36)
n= *_i64(a,uint32(b)+40)
if base.B2i32(r==0)&base.B2i32(n<=0)!=0{c=d
goto b
}
if r==0{goto q
}
if n!=2{c=d
goto b
}
f=Fn6501(m,l0,b+52)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if f==0{c=d
goto b
}
T=Fn6499(m,l0,b+56)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if 0<=T{goto r
}
s:Fn11415(m,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=d
goto b
f:Fn11415(m,u)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
v=p-1
if v!=0{p=v
goto n
}
goto p
q:s=base.I32_wrap_i64(n)
j=Fn6495(m,l0,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if j==0{c=d
goto b
}
Fn11572(m,b+16,j,s)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
u=j
goto f
t:W=Fn13254(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+72)=775
*_i32(a,uint32(b)+64)=W
Fn6500(m,l0,b- -64,t,2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn6551(m,b- -64,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+52)
Fn11557(m,b+16,f,aa,b- -64)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
u=f
goto f
r:t= *_i32(a,uint32(b)+56)
if t&1==0{goto t
}
goto s
k:C=0
*_i64(a,uint32(b)+72)=C
*_i64(a,uint32(b)+64)=C
if l1==3{goto u
}
al=Fn13254(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l3)+8)=775
*_i32(a,uint32(l3))=al
Fn11572(m,l3,d,i)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
w=b+16
v:ao= *_i32(a,uint32(l3))
ap=Fn13301(m,ao,w)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn11415(m,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto l
u:ad=Fn6510(m,l0,b- -64)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{c=d
goto b
}
af=Fn13254(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l3)+8)=775
*_i32(a,uint32(l3))=af
Fn11572(m,l3,d,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l3))
aj=Fn13301(m,ai,b+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
w=b- -64
goto v
}
func Fn7236(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,aJ,aK,aL,c,aM,ae,aN,h,af,aO,ag,ah,aP,aQ,i int32
var e,y,aR,aS,ai,aj,aT,z,A,B,C,aU,b,D,j,aV int32
var aW,aX,aY,k,ak,E,aZ,al,F,am,l,n,an,a0,a1,ao int32
var G,ap,H,o,a2,a3,aq,a4,I,a5,ar,J,as,p,q,at int32
var a6,a7,au,K,av,L,N,aw,O,a8,ax,P,ay,r,s,az int32
var a9,ba,aA,Q,aB,R,t,aC,f,u,bb,bc,v,w,S,T int32
var bd,be,bf,aD,U,bg,V,bh,W,bi,bj,bk,bl,X,bm,Y int32
var bn,Z,aE,aa,x,bo,bp,aF,bq,br,g,bs,bt,bu int32
var aG,bv,bw,ab,bx,aH,by,bz,ac,bA,aI,bB,bC,ad,bD int64
_,_,_,_,_=aX,bk,bv,by,bB
d=0
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto u
}
aL=m.G0
c=aL-32
m.G0=c
aM= *_i32(a,uint32(l0)+28)
if aM!=2{goto v
}
h=l0+48
af=int32(*_u8(a,uint32(l0)+56))
if af!=8{goto w
}
aQ= *_i32(a,uint32(h))
i=d
e=aQ
g:y=l0- -64
aR=int32(*_u8(a,uint32(l0)+72))
if aR==6{goto x
}
ai=2
aj=Fn11520(m,y,ai)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aj!=0{b=aj
goto h
}
z=4
A=y
B=ai
C=9
i:Fn11503(m,C,B,0,z,A)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b:m.G0=c+32
return
u:base.Wasm_trap_unreachable()
for{}
h:D= *_i32(a,uint32(l0)+16)
if e==0{goto y
}
k= *_i32(a,uint32(e)+16)
ak=k+104
aG= *_i64(a,uint32(b)+8)
if aG==0{goto z
}
ab=aG
A:E= *_i32(a,uint32(ak)+16)
aZ= *_i32(a,uint32(ak)+12)
al= *_i32(a,uint32(E+(aZ|base.I32_wrap_i64(ab))<<2))
if al== -1{goto B
}
F=al+E
am= *_i32(a,uint32(F)+24)
if am==b{H=F
goto j
}
l=F
n=am
C:bx= *_i64(a,uint32(l)+16)
if bx!=ab{goto c
}
if n==0{goto c
}
an= *_i32(a,uint32(n)+16)
a0= *_i32(a,uint32(b)+16)
if an!=a0{goto c
}
a1=Fn37983(m,n+20,b+20,an)
a=m.M
if a1==0{H=l
goto j
}
c:ao= *_i32(a,uint32(l)+12)
if ao== -1{goto D
}
G=ao+E
ap= *_i32(a,uint32(G)+24)
if ap!=b{l=G
n=ap
goto C
}
H=G
j:o=H
k:if o!=0{aC=o
f=k
goto l
}
a2= *_i32(a,uint32(e)+20)
a3= *_i32(a,uint32(a2)+56)
aq=m.T0[a3].(func(*base.Module,int32)int32)(m,e)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
aH= *_i64(a,uint32(b)+8)
if aH==0{goto E
}
ac=aH
F:I= *_i32(a,uint32(aq)+16)
a5= *_i32(a,uint32(aq)+12)
ar= *_i32(a,uint32(I+(a5|base.I32_wrap_i64(ac))<<2))
if ar== -1{goto G
}
J=ar+I
as= *_i32(a,uint32(J)+24)
if as==b{L=J
goto m
}
p=J
q=as
H:bA= *_i64(a,uint32(p)+16)
if bA!=ac{goto d
}
if q==0{goto d
}
at= *_i32(a,uint32(q)+16)
a6= *_i32(a,uint32(b)+16)
if at!=a6{goto d
}
a7=Fn37983(m,q+20,b+20,at)
a=m.M
if a7==0{L=p
goto m
}
d:au= *_i32(a,uint32(p)+12)
if au== -1{goto I
}
K=au+I
av= *_i32(a,uint32(K)+24)
if av!=b{p=K
q=av
goto H
}
L=K
m:N=L
n:if N==0{W=k
goto e
}
v=0
w=k
S=1
o:T= *_i32(a,uint32(l0)+16)
Fn13803(m,T+32)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(T)+32)=b
be=int32(*_u8(a,uint32(b)+4))
if be&64!=0{goto J
}
bf= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bf+1
aD=262
K: *_i32(a,uint32(T)+40)=aD
U= *_i32(a,uint32(l0)+16)
if S!=0{goto L
}
bg= *_i32(a,uint32(v)+20)
V= *_i32(a,uint32(bg)+4)
*_i32(a,uint32(U)+48)=V
bh=int32(*_u8(a,uint32(V)+4))
if bh&64==0{Y=V
goto p
}
Z=6
q: *_i32(a,uint32(U)+56)=Z
aE=D-16
aa= *_i32(a,uint32(aE))
if aa!=0{goto M
}
N:g=Fn11436(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(g))=v
bt=int32(*_u8(a,uint32(b)+4))
if bt&64==0{goto O
}
P: *_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=0
*_i32(a,uint32(g)+4)=b
*_i32(a,uint32(D-8))=6
*_i32(a,uint32(D-12))=w
*_i32(a,uint32(aE))=g
goto b
v:ae=2
Fn11502(m,ae,ae)
a=m.M
aN=m.ExcPending
if aN==0{z=d
A=d
B=d
C=1
goto i
}
a:return
w:if af==6{goto Q
}
ag=1
ah=Fn11520(m,h,ag)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if ah!=0{i=ah
e=0
goto g
}
z=34
A=h
B=ag
C=9
goto i
Q:aO= *_i32(a,uint32(h))
i=aO
e=0
goto g
x:aS= *_i32(a,uint32(y))
b=aS
goto h
p:bn= *_i32(a,uint32(Y))
*_i32(a,uint32(Y))=bn+1
Z=262
goto q
L:X= *_i32(a,uint32(w)+4)
*_i32(a,uint32(U)+48)=X
bm=int32(*_u8(a,uint32(X)+4))
if bm&64==0{Y=X
goto p
}
Z=6
goto q
e:bi= *_i32(a,uint32(W)+4)
*_i32(a,uint32(c)+16)=bi
*_i32(a,uint32(c)+20)=b
bj= *(*int32)(unsafe.Add(a,_consts[40]))
bk=Fn11991(m,bj,0,8456974,c+16)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
l:u= *_i32(a,uint32(aC))
bb=int32(*_u8(a,uint32(u)+4))
if bb&4==0{v=u
w=f
S=d
goto o
}
bc= *_i32(a,uint32(u)+20)
if bc!=f{W=f
goto e
}
v=u
w=f
S=d
goto o
R:aw=j+104
aI= *_i64(a,uint32(b)+8)
if aI==0{goto S
}
ad=aI
T:O= *_i32(a,uint32(aw)+16)
a8= *_i32(a,uint32(aw)+12)
ax= *_i32(a,uint32(O+(a8|base.I32_wrap_i64(ad))<<2))
if ax== -1{goto U
}
P=ax+O
ay= *_i32(a,uint32(P)+24)
if ay==b{R=P
goto r
}
r=P
s=ay
V:bD= *_i64(a,uint32(r)+16)
if bD!=ad{goto f
}
if s==0{goto f
}
az= *_i32(a,uint32(s)+16)
a9= *_i32(a,uint32(b)+16)
if az!=a9{goto f
}
ba=Fn37983(m,s+20,b+20,az)
a=m.M
if ba==0{R=r
goto r
}
f:aA= *_i32(a,uint32(r)+12)
if aA== -1{goto W
}
Q=aA+O
aB= *_i32(a,uint32(Q)+24)
if aB!=b{r=Q
s=aB
goto V
}
R=Q
r:t=R
s:if t==0{W=j
goto e
}
aC=t
f=j
goto l
y:j=Fn12028(m,i)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if j!=0{goto R
}
*_i32(a,uint32(c))=i
aW= *(*int32)(unsafe.Add(a,_consts[40]))
aX=Fn11991(m,aW,0,8457296,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
z:bv=Fn13772(m,b)
a=m.M
bw= *_i64(a,uint32(b)+8)
ab=bw
goto A
B:o=0
goto k
D:o=0
goto k
E:by=Fn13772(m,b)
a=m.M
bz= *_i64(a,uint32(b)+8)
ac=bz
goto F
G:N=0
goto n
I:N=0
goto n
S:bB=Fn13772(m,b)
a=m.M
bC= *_i64(a,uint32(b)+8)
ad=bC
goto T
U:t=0
goto s
W:t=0
goto s
J:aD=6
goto K
M:x= *_i32(a,uint32(aa)+4)
bo=int32(*_u8(a,uint32(x)+4))
if bo&64!=0{goto t
}
bp= *_i32(a,uint32(x))
aF=bp-1
*_i32(a,uint32(x))=aF
if aF!=0{goto t
}
Fn11415(m,x)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
t:Fn11415(m,aa)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto N
O:bu= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bu+1
goto P
}
func Fn7652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var O,c,n,P,o,Q,p,R,S,T,u,d,v,U,g,V int32
var W,X,Y,w,x,Z,h,aa,ab,ac,ad,y,z,ae,i,af int32
var ag,ah,ai,A,aj,B,ak,e,C,D,al,am,q,E,an,b int32
var ao,ap,aq,ar,r,as,s,at,t,au,av,aw,F,f,G,ax int32
var ay,j,az,aA,aB,aC,H,I,aD,k,aE,aF,aG,aH,J,K int32
var aI,l,aJ,aK,aL,aM,L,aN,aO,aP,aQ,aR,N int32
_,_,_,_,_,_,_,_=R,W,ab,ag,au,aA,aF,aK
if l0!=0{goto c
}
c=0
d:n= *_i32(a,uint32(l3))
if n==0{goto e
}
P= *_i32(a,uint32(n)+16)
o=P+1
Q= *_i32(a,uint32(l3)+4)
if uint32(o)<uint32(Q){u=n
d=o
goto f
}
p=o
g:R=Fn13743(m,l3,p,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l3))
u=T
d=p
f: *_u8(a,uint32(u+d+19))=uint8(c)
v= *_i32(a,uint32(l3))
*_i32(a,uint32(v)+16)=d
U=int32(uint32(c)>>8)
g=d+1
V= *_i32(a,uint32(l3)+4)
if uint32(V)<=uint32(g){goto h
}
w=v
i: *_u8(a,uint32(g+w+19))=uint8(U)
x= *_i32(a,uint32(l3))
*_i32(a,uint32(x)+16)=g
Z=int32(uint32(c)>>16)
h=d+2
aa= *_i32(a,uint32(l3)+4)
if uint32(aa)<=uint32(h){goto j
}
y=x
k: *_u8(a,uint32(h+y+19))=uint8(Z)
z= *_i32(a,uint32(l3))
*_i32(a,uint32(z)+16)=h
ae=int32(uint32(c)>>24)
i=d+3
af= *_i32(a,uint32(l3)+4)
if uint32(af)<=uint32(i){goto l
}
A=z
m: *_u8(a,uint32(i+A+19))=uint8(ae)
aj= *_i32(a,uint32(l3))
*_i32(a,uint32(aj)+16)=i
if c==0{goto b
}
B= *_i32(a,uint32(l0)+20)
if B==0{goto b
}
ak= *_i32(a,uint32(l0)+16)
e=ak
C=B
D=0
n:al=int32(*_u8(a,uint32(l0)+8))
if al&4!=0{goto o
}
am= *_i32(a,uint32(e)+24)
q=am
E=e+32
p:an=int32(*_u8(a,uint32(e)+8))
if an!=0{goto q
}
r:N=C-1
if N!=0{e=E
C=N
D=q
goto n
}
b:return
c:O= *_i32(a,uint32(l0)+24)
c=O
goto d
e:p=1
goto g
a:return
h:W=Fn13743(m,l3,g,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l3))
w=Y
goto i
j:ab=Fn13743(m,l3,h,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l3))
y=ad
goto k
l:ag=Fn13743(m,l3,i,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l3))
A=ai
goto m
o:q=D
E=e+16
goto p
q:b= *_i32(a,uint32(e))
Fn7648(m,q,l3)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+12)
Fn7647(m,ap,l3)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(b))
r= *_i32(a,uint32(l3))
if r==0{goto s
}
as= *_i32(a,uint32(r)+16)
s=as+1
at= *_i32(a,uint32(l3)+4)
if uint32(s)<uint32(at){F=r
f=s
goto t
}
t=s
u:au=Fn13743(m,l3,t,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l3))
F=aw
f=t
t: *_u8(a,uint32(F+f+19))=uint8(ar)
G= *_i32(a,uint32(l3))
*_i32(a,uint32(G)+16)=f
ax= *_i32(a,uint32(b))
ay=int32(uint32(ax)>>8)
j=f+1
az= *_i32(a,uint32(l3)+4)
if uint32(az)<=uint32(j){goto v
}
H=G
w: *_u8(a,uint32(j+H+19))=uint8(ay)
I= *_i32(a,uint32(l3))
*_i32(a,uint32(I)+16)=j
aD=int32(*_u16(a,uint32(b)+2))
k=f+2
aE= *_i32(a,uint32(l3)+4)
if uint32(aE)<=uint32(k){goto x
}
J=I
y: *_u8(a,uint32(k+J+19))=uint8(aD)
K= *_i32(a,uint32(l3))
*_i32(a,uint32(K)+16)=k
aI=int32(*_u8(a,uint32(b)+3))
l=f+3
aJ= *_i32(a,uint32(l3)+4)
if uint32(aJ)<=uint32(l){goto z
}
L=K
A: *_u8(a,uint32(l+L+19))=uint8(aI)
aN= *_i32(a,uint32(l3))
*_i32(a,uint32(aN)+16)=l
aO= *_i32(a,uint32(b)+8)
Fn7650(m,aO,l1,l3)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(b)+4)
Fn7650(m,aQ,l2,l3)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto r
s:t=1
goto u
v:aA=Fn13743(m,l3,j,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l3))
H=aC
goto w
x:aF=Fn13743(m,l3,k,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l3))
J=aH
goto y
z:aK=Fn13743(m,l3,l,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l3))
L=aM
goto A
}
func Fn7741(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,b,an,ao,ap,L,C,aq,ar,k,as,D,at,au,l int32
var av,E,aw,ax,p,q,r,s,N,ay,az,t,aA,n,aB,aC int32
var aD,O,o,P,F,aE,f,Q,aF,aG,u,R,aH,aI,v,g int32
var aJ,S,aK,G,H,T,U,V,w,W,x,X,Y,aL,y,h int32
var aM,Z,aN,I,J,aa,ab,ac,z,ad,A,ae,aO,B,af,ag int32
var aP,ah,ai,aQ,aR,aS,aj,d,aT,K,aU,ak,aV,aW,aX,aY int32
var al,aZ,am,a0,i,j,a1,a2,a3,a4 int32
_=aX
c=0
e=m.G0
b=e+ -64
m.G0=b
*_i32(a,uint32(b)+60)=c
*_i32(a,uint32(b)+56)=c
*_i32(a,uint32(b)+52)=c
*_i32(a,uint32(b)+48)=c
*_i32(a,uint32(b)+44)=c
an= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(e+-32))=e+ -20
*_i32(a,uint32(b)+16)=e+ -4
*_i32(a,uint32(b)+20)=e+ -8
*_i32(a,uint32(b)+24)=e+ -12
*_i32(a,uint32(b)+28)=e+ -16
ao=Fn11538(m,an,8391188,e+-48)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if ao== -1{goto d
}
L= *_i32(a,uint32(b)+52)
if L==0{p=c
q=c
r=c
goto e
}
C=Fn13251(m,L,8734533,8)
a=m.M
if C==0{k=c
goto i
}
aq=int32(*_u8(a,uint32(C)+8))
if aq!=6{k=c
goto i
}
ar= *_i32(a,uint32(C))
k=ar
i:as= *_i32(a,uint32(b)+52)
D=Fn13251(m,as,8725626,10)
a=m.M
if D==0{l=c
goto j
}
at=int32(*_u8(a,uint32(D)+8))
if at!=6{l=c
goto j
}
au= *_i32(a,uint32(D))
l=au
j:av= *_i32(a,uint32(b)+52)
E=Fn13251(m,av,8814545,3)
a=m.M
if E==0{p=k
q=l
r=c
goto e
}
aw=int32(*_u8(a,uint32(E)+8))
if aw!=6{p=k
q=l
r=c
goto e
}
ax= *_i32(a,uint32(E))
p=k
q=l
r=ax
e:s= *_i32(a,uint32(b)+44)
if s!=0{goto m
}
n:o= *_i32(a,uint32(b)+48)
if o==0{goto o
}
F=0
aE=int32(*_u8(a,uint32(o)+8))
switch aE-1{case 0:i=F
j=F
goto c
default:B=o
case 6:goto p
case 7:goto q
}
r:af=int32(*_u8(a,uint32(B)+8))
if af==10{goto s
}
ah=B
ai=af
t:switch ai&255-2{case 0:goto u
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
default:aj=8793884
}
J:d=aj
a: *_i32(a,uint32(b))=d
Fn11510(m,4,8755797,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
d:m.G0=b- -64
return
b:return
m:N=Fn13254(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
az=int32(*_u8(a,uint32(s)+8))
if az==10{goto K
}
n=s
L:Fn13804(m,n)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
*_i32(a,uint32(n)+8)=775
*_i32(a,uint32(n))=N
O=n
M: *_i32(a,uint32(b)+44)=O
goto n
N:aC=Fn11622(m,t,N)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aC== -1{goto d
}
O=t+8
goto M
K:t= *_i32(a,uint32(s))
aA= *_i32(a,uint32(t)+24)
if aA!=0{goto N
}
n=t+8
goto L
c:a1= *_i32(a,uint32(b)+60)
a2= *_i32(a,uint32(b)+56)
a3= *_i32(a,uint32(b)+44)
Fn7739(m,a1,a2,p,q,r,i,j,a3,l0,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
goto d
o:P=0
i=P
j=P
goto c
k:ak=Fn13254(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
aW= *_i32(a,uint32(b)+48)
aX=Fn13301(m,ak,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
al=1
aZ= *_i32(a,uint32(b)+48)
am= *_i32(a,uint32(aZ))
a0= *_i32(a,uint32(am))
*_i32(a,uint32(am))=a0+al
i=ak
j=al
goto c
l:K=0
Fn10898(m,K,1,8678637,K)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
i=f
j=K
goto c
q:aL= *_i32(a,uint32(o))
y= *_i32(a,uint32(aL)+16)
h= *(*int32)(unsafe.Add(a,_consts[41]))
if y==h{goto k
}
aM=int32(*_u8(a,uint32(h)+16))
if aM&1!=0{goto O
}
ac=y
P:z= *_i32(a,uint32(ac)+8)
ad=base.B2i32(z==h)
if z==h{A=ad
goto f
}
if z!=0{ac=z
goto P
}
A=ad
f:ae=A
Q:if ae!=0{goto k
}
aO= *_i32(a,uint32(b)+48)
B=aO
goto r
p:f= *_i32(a,uint32(o))
Q= *_i32(a,uint32(f)+20)
if Q==0{i=f
j=F
goto c
}
aF= *_i32(a,uint32(f)+8)
aG= *_i32(a,uint32(f)+16)
u=aG
R=Q
R:aH=int32(*_u8(a,uint32(u+8)))
switch aH{case 0:goto g
default:goto l
case 8:goto S
}
T:i=f
j=0
goto c
g:Y=R-1
if Y!=0{u=u+(32-aF<<2&16)
R=Y
goto R
}
goto T
S:aI= *_i32(a,uint32(u))
v= *_i32(a,uint32(aI)+16)
g= *(*int32)(unsafe.Add(a,_consts[41]))
if v==g{goto g
}
aJ=int32(*_u8(a,uint32(g)+16))
if aJ&1!=0{goto U
}
V=v
V:w= *_i32(a,uint32(V)+8)
W=base.B2i32(w==g)
if w==g{x=W
goto h
}
if w!=0{V=w
goto V
}
x=W
h:X=x
W:if X==0{goto l
}
goto g
U:S= *_i32(a,uint32(v)+312)
if S==0{goto X
}
aK= *_i32(a,uint32(v)+328)
G=aK
H=S-1
Y:T= *_i32(a,uint32(G))
U=base.B2i32(T==g)
if T==g{x=U
goto h
}
if H!=0{G=G+4
H=H-1
goto Y
}
x=U
goto h
X:X=0
goto W
O:Z= *_i32(a,uint32(y)+312)
if Z==0{goto Z
}
aN= *_i32(a,uint32(y)+328)
I=aN
J=Z-1
aa:aa= *_i32(a,uint32(I))
ab=base.B2i32(aa==h)
if aa==h{A=ab
goto f
}
if J!=0{I=I+4
J=J-1
goto aa
}
A=ab
goto f
Z:ae=0
goto Q
H:aj=8787396
goto J
v:d=8879606
goto a
u:d=8905609
goto a
C:base.Wasm_trap_unreachable()
for{}
I:d=8524527
goto a
G:d=9023364
goto a
F:d=9017202
goto a
z:d=8423666
goto a
E:d=8952703
goto a
D:d=8952984
goto a
B:d=8987399
goto a
y:d=8850815
goto a
x:d=8524692
goto a
w:d=8482294
goto a
A:aQ= *_i32(a,uint32(ah))
aR= *_i32(a,uint32(aQ)+16)
aS= *_i32(a,uint32(aR)+4)
d=aS+20
goto a
s:ag= *_i32(a,uint32(B))
aP=int32(*_u8(a,uint32(ag)+16))
ah=ag+8
ai=aP
goto t
}
func Fn7773(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,I,b,q,r,J,h,K,s,L,N,i,O,t,P,Q int32
var u,v,w,x,y,z,R,S,T,U,V,f,W,A,X,j int32
var B,C,Y,k,Z,D,g,c,aa,ab,l,E,ac,ad,ae,d int32
var af,ag,n,F,ah,ai,aj,ak,al,am,e,an,ao,o,G,ap int32
var aq,ar,as int32
var at,au,av,H int64
_,_,_=U,aj,ar
p=0
I=m.G0
b=I-96
m.G0=b
*_i64(a,uint32(b)+64)=128
q= *_i32(a,uint32(l0)+28)
if uint32(q-3)<=4294967293{goto g
}
h=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==4{goto h
}
s=1
L=Fn11526(m,h,b+72,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{u=h
v=s
goto i
}
j:if q==1{goto c
}
i=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==4{goto k
}
t=2
P=Fn11526(m,i,b- -64,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto c
}
u=i
v=t
i:w=9
x=u
y=v
l:z=0
Fn11503(m,w,y,z,z,x)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d:m.G0=b+96
return
c:av= *_i64(a,uint32(b)+72)
if 65536<=uint64(av){goto m
}
T= *(*int32)(unsafe.Add(a,_consts[42]))
U=Fn11547(m,l1,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f= *_i32(a,uint32(l1))
W= *_i32(a,uint32(b)+64)
A=int32(*_u16(a,uint32(b)+72))
H=0
*_i64(a,uint32(b)+88)=H
*_i64(a,uint32(b)+80)=H
X=1
*_u16(a,uint32(b)+80)=uint16(X)
j=0
B=8
*_i32(a,uint32(b)+84)=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(B)%32))^base.I32_rotr(j,B)
C=8
Y=(A<<(uint(C)%32)|int32(uint32(A)>>(uint(C)%32)))&65535
*_u16(a,uint32(b)+82)=uint16(Y)
k=Fn14016(m,1,6,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
D=f-20
*_i32(a,uint32(D))=1
g=f-32
*_i32(a,uint32(g))=k
if k<0{goto n
}
*_i32(a,uint32(f-28))=1
ad=Fn14020(m,k,b+80,16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto o
}
ak= *_i32(a,uint32(g))
al=Fn14021(m,ak,W)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto p
}
e= *(*int32)(unsafe.Add(a,_consts[43]))
*(*int32)(unsafe.Add(a,_consts[44]))=e
*_i32(a,uint32(f-24))=e
if e==6{goto e
}
if e==26{goto e
}
if e<= -10001{goto q
}
ao=Fn37789(m,e)
a=m.M
o=ao
r:if o!=0{goto s
}
G=9844351
t: *_i32(a,uint32(b)+40)=G
*_i32(a,uint32(b)+36)=e
*_i32(a,uint32(b)+32)=8511845
Fn10898(m,0,2,8631619,b+32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
e:aq= *_i32(a,uint32(g))
ar=Fn14042(m,aq)
a=m.M
b:Fn13803(m,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
g:r=1
Fn11502(m,r,2)
a=m.M
J=m.ExcPending
if J==0{w=r
x=p
y=p
goto l
}
a:return
h:at= *_i64(a,uint32(h))
*_i64(a,uint32(b)+72)=at
goto j
k:au= *_i64(a,uint32(i))
*_i64(a,uint32(b)+64)=au
goto c
m: *_i32(a,uint32(b))=65535
Fn11511(m,1,8446915,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto d
p: *_i32(a,uint32(D))=1
*_i32(a,uint32(f-24))=0
goto d
n:c= *(*int32)(unsafe.Add(a,_consts[43]))
*(*int32)(unsafe.Add(a,_consts[44]))=c
*_i32(a,uint32(f-24))=c
if c==6{goto b
}
if c==26{goto b
}
if c<= -10001{goto u
}
ab=Fn37789(m,c)
a=m.M
l=ab
v:if l!=0{goto w
}
E=9844351
x: *_i32(a,uint32(b)+24)=E
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=8512096
Fn10898(m,0,2,8631619,b+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
u:aa=Fn14059(m,-10000-c)
a=m.M
l=aa
goto v
w:E=l
goto x
o:d= *(*int32)(unsafe.Add(a,_consts[43]))
*(*int32)(unsafe.Add(a,_consts[44]))=d
*_i32(a,uint32(f-24))=d
if d==6{goto f
}
if d==26{goto f
}
if d<= -10001{goto y
}
ag=Fn37789(m,d)
a=m.M
n=ag
z:if n!=0{goto A
}
F=9844351
B: *_i32(a,uint32(b)+56)=F
*_i32(a,uint32(b)+52)=d
*_i32(a,uint32(b)+48)=8545258
Fn10898(m,0,2,8631619,b+48)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
f:ai= *_i32(a,uint32(g))
aj=Fn14042(m,ai)
a=m.M
goto b
y:af=Fn14059(m,-10000-d)
a=m.M
n=af
goto z
A:F=n
goto B
q:an=Fn14059(m,-10000-e)
a=m.M
o=an
goto r
s:G=o
goto t
}
func Fn7928(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,D,E,F,G,H,I,J,n,K,L int32
var N,d,O,p,j,P,Q,q,r,s,R,c,S,T,U,t int32
var V,h,e,W,k,X,Y,Z,u,aa,ab,ac,ad,ae,af,ag int32
var ah,i,f,ai,l,aj,ak,al,v,am,an,ao,ap,aq,w,ar int32
var x,g,o int64
_,_,_,_=L,S,ac,ap
y=m.G0
b=y-80
m.G0=b
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+28))=b+40
*_i32(a,uint32(b+24))=b- -64
*_i32(a,uint32(b+20))=b+44
*_i32(a,uint32(b+16))=b+68
*_i32(a,uint32(b)+12)=b+52
*_i32(a,uint32(b)+8)=b+76
*_i32(a,uint32(b)+4)=b+48
*_i32(a,uint32(b))=b+72
A=Fn11538(m,z,8543680,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto c
}
E= *_i32(a,uint32(b)+44)
if E!=8{goto d
}
H= *_i32(a,uint32(b)+40)
if H!=32{goto e
}
n= *_i32(a,uint32(b)+48)
if uint32(n+41)<=16{goto f
}
d=Fn11462(m,(n+44)&-8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
p=n+16
*_i32(a,uint32(d)+16)=p
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
P= *_i32(a,uint32(b)+72)
Q= *_i32(a,uint32(b)+76)
x=int64(*_u32(a,uint32(b)+52))
q= *_i32(a,uint32(b)+68)
r= *_i32(a,uint32(b)+64)
g=int64(*_u32(a,uint32(b)+48))
if uint64(g)<4294967280{goto g
}
Fn37036(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+80
return
a:return
c:C= *(*int32)(unsafe.Add(a,_consts[7]))
Fn7880(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
d:F= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,F,3,8840785,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
e:I= *(*int32)(unsafe.Add(a,_consts[45]))
Fn11514(m,I,4,8838445,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
f:K= *(*int32)(unsafe.Add(a,_consts[45]))
L=Fn11970(m,K,8435638,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
h:o= *_i64(a,uint32(b)+56)
if base.B2i32(uint64(o)<=uint64(base.I64_extend_i32_u(p)))&base.B2i32(18446744069414584345<uint64(o-4294967271))==0{goto i
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
w=base.I32_wrap_i64(o)
*_i32(a,uint32(d)+16)=w
ar=0
*_u8(a,uint32(w+j))=uint8(ar)
goto b
g:s=b+56
R=m.G0
c=R-336
m.G0=c
S=Fn37002(m,c+16,64,q,r)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn36941(m,c+80,c+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
t=16
V=m.G0
h=V-t
*_i32(a,uint32(h)+12)=c+t
e=0
j:W= *_i32(a,uint32(h)+12)
k=0
*_u8(a,uint32(W+e))=uint8(k)
X= *_i32(a,uint32(h)+12)
*_u8(a,uint32(X+e+1))=uint8(k)
Y= *_i32(a,uint32(h)+12)
*_u8(a,uint32(Y+e+2))=uint8(k)
Z= *_i32(a,uint32(h)+12)
*_u8(a,uint32(Z+e+3))=uint8(k)
u=e+4
if 64!=u{e=u
goto j
}
Fn36942(m,c+80,Q,x)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i64(a,uint32(c)+8)=x
Fn36942(m,c+80,c+8,8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn37003(m,j,P,g,q,1,r)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn36942(m,c+80,j,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i64(a,uint32(c)+8)=g
Fn36942(m,c+80,c+8,8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn36943(m,c+80,j+base.I32_wrap_i64(g))
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=m.G0
i=ah-16
*_i32(a,uint32(i)+12)=c+80
f=0
k:ai= *_i32(a,uint32(i)+12)
l=0
*_u8(a,uint32(ai+f))=uint8(l)
aj= *_i32(a,uint32(i)+12)
*_u8(a,uint32(aj+f+1))=uint8(l)
ak= *_i32(a,uint32(i)+12)
*_u8(a,uint32(ak+f+2))=uint8(l)
al= *_i32(a,uint32(i)+12)
*_u8(a,uint32(al+f+3))=uint8(l)
v=f+4
if 256!=v{f=v
goto k
}
m.G0=c+336
if s!=0{goto l
}
m:goto h
l: *_i64(a,uint32(s))=g+16
goto m
i:Fn11415(m,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[45]))
ap=Fn11970(m,ao,8435638,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
goto b
}
func Fn8794(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,bc,b,ab,ac,bd,v,be,ad,ae,bf,af,w,bg,bh,H int32
var I,J,K,bi,ag,ah,ai,bj,bk,x,bl,q,bm,bn,bo,L int32
var aj,ak,bp,bq,y,br,r,bs,bt,bu,z,al,c,am,an,ao int32
var ap,aq,ar,k,as,g,A,at,au,B,av,aw,bv,N,ax,ay int32
var az,aA,l,O,h,C,aB,aC,D,n,bw,bx,aD,aE,by,bz int32
var aF,bA,bB,aG,s,aH,P,f,o,p,aI,E,aJ,bC,aK,aL int32
var bD,bE,t,Q,aM,u,F,aN,R,S,T,aO,bF,U,aP,aQ int32
var aR,V,W,aS,d,e,aT,bG,aU,bH,aV,bI,aW,bJ,aX,bK int32
var aY,bL,aZ,bM,a0,bN,X,a1,a2,a3,Y,Z,a4,a5,a6,a7 int32
var i,a8,a9,aa,bO,ba,bP,G,bQ,bR,bb int32
j=0
bc=m.G0
b=bc-66560
m.G0=b
ab=1024
base.MemoryFill(m,b+ab,j,int32(65536))
base.MemoryFill(m,b,j,ab)
ac= *_i32(a,uint32(l0)+28)
if ac&-2!=2{goto n
}
v=l0+48
be=int32(*_u8(a,uint32(l0)+56))
if be!=6{goto o
}
af= *_i32(a,uint32(v))
if af!=0{w=af
goto f
}
ag=0
p:ah=l0- -64
ai=Fn13254(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=int32(*_u8(a,uint32(l0)+72))
if bk==10{goto q
}
q=ah
r:Fn13804(m,q)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(q)+8)=775
*_i32(a,uint32(q))=ai
L=q
s:if ac==2{z=j
goto g
}
aj=l0+80
ak=Fn13254(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=int32(*_u8(a,uint32(l0)+88))
if bq==10{goto t
}
r=aj
u:Fn13804(m,r)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(r)+8)=775
*_i32(a,uint32(r))=ak
z=r
g:al=Fn14112(m,ag+20,15,b+1024)
a=m.M
if al<0{goto v
}
c=b+1024+al
am=b+1036
an= *_i32(a,uint32(b)+1028)
ao=65535
ap=an&ao
aq=8
ar=(ap<<(uint(aq)%32)|int32(uint32(ap)>>(uint(aq)%32)))&ao
if ar!=0{goto w
}
N=am
ax=an
x:ay=int32(uint32(ax)>>16)
az=8
aA=(ay<<(uint(az)%32)|int32(uint32(ay)>>(uint(az)%32)))&65535
if aA==0{goto d
}
if uint32(c)<=uint32(N){goto d
}
l=N
O=aA
y:if uint32(c)<=uint32(l){goto h
}
h=l
z:C=int32(*_u8(a,uint32(h)))
if C==0{goto A
}
if 192<=uint32(C){goto B
}
if c-h<=C{goto h
}
aC=h+C+1
if uint32(aC)<uint32(c){h=aC
goto z
}
h:D= -1
i:if D<0{goto C
}
n=l+D
bw=int32(*_u8(a,uint32(n)+1))
bx=int32(*_u8(a,uint32(n)))
aD=8
aE=n+aD
by=int32(*_u8(a,uint32(aE)+1))
bz=int32(*_u8(a,uint32(aE)))
if(bw|bx<<8)&65535!=15{goto D
}
aF=n+10
bA=int32(*_u8(a,uint32(aF)+1))
bB=int32(*_u8(a,uint32(aF)))
aG=b+1024
s=n+12
aH= -1
if c==s{i=aH
goto c
}
P=c-aG
if P<=0{i=aH
goto c
}
f=s
o=b
p= -1
aI=0
E:E=int32(*_u8(a,uint32(f)))
if 64<=uint32(E){goto F
}
if E==0{goto G
}
if o!=b{goto H
}
t=b
Q=E
I:aM= -1
u=Q&255
F=f+1
if c-F<=u{i=aM
goto c
}
if b+254-t<=u{i=aM
goto c
}
aN=Q&255
if aN==0{Y=F
Z=t
goto j
}
R=u&7
if R!=0{goto J
}
V=F
W=t
aS=u
K:if uint32(aN)<8{Y=V
Z=W
goto j
}
d=V
e=W
aT=aS
L:bG=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(e))=uint8(bG)
aU=1
bH=int32(*_u8(a,uint32(d+aU)))
*_u8(a,uint32(e+aU))=uint8(bH)
aV=2
bI=int32(*_u8(a,uint32(d+aV)))
*_u8(a,uint32(e+aV))=uint8(bI)
aW=3
bJ=int32(*_u8(a,uint32(d+aW)))
*_u8(a,uint32(e+aW))=uint8(bJ)
aX=4
bK=int32(*_u8(a,uint32(d+aX)))
*_u8(a,uint32(e+aX))=uint8(bK)
aY=5
bL=int32(*_u8(a,uint32(d+aY)))
*_u8(a,uint32(e+aY))=uint8(bL)
aZ=6
bM=int32(*_u8(a,uint32(d+aZ)))
*_u8(a,uint32(e+aZ))=uint8(bM)
a0=7
bN=int32(*_u8(a,uint32(d+a0)))
*_u8(a,uint32(e+a0))=uint8(bN)
X=8
a1=e+X
a2=d+X
a3=aT-X
if a3!=0{d=a2
e=a1
aT=a3
goto L
}
Y=a2
Z=a1
j:a4=Y
a5=Z
a6=p
M:a7=aI+2
if a7<P{f=a4
o=a5
p=a6
aI=a7
goto E
}
i= -1
c:aa=i
N:if aa<0{goto O
}
Fn11571(m,L,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
ba=s+aa
if z==0{G=ba
goto k
}
Fn11565(m,z,base.I64_extend_i32_u((bA|bB<<8)&65535))
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
G=ba
k:if uint32(O)<2{goto d
}
if uint32(G)<uint32(c){l=G
O=O-1
goto y
}
d:bQ= *_i32(a,uint32(L))
bR= *_i32(a,uint32(bQ)+24)
if bR!=0{goto P
}
bb=2
Q: *_i32(a,uint32(l1)+8)=bb
b:m.G0=b+66560
return
e:Fn11503(m,K,I,0,J,H)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
n:Fn11502(m,2,3)
a=m.M
bd=m.ExcPending
if bd==0{H=j
I=j
J=j
K=1
goto e
}
a:return
f:bg= *_i32(a,uint32(w)+16)
bh=Fn37997(m,w+20)
a=m.M
if bg==bh{ag=w
goto p
}
H=v
I=1
J=16
K=9
goto e
o:ad=1
ae=Fn11520(m,v,ad)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if ae!=0{w=ae
goto f
}
H=v
I=ad
J=16
K=9
goto e
R:bn=Fn11622(m,x,ai)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn== -1{goto b
}
L=x+8
goto s
q:x= *_i32(a,uint32(ah))
bl= *_i32(a,uint32(x)+24)
if bl!=0{goto R
}
q=x+8
goto r
S:bt=Fn11622(m,y,ak)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt== -1{goto b
}
z=y+8
goto g
t:y= *_i32(a,uint32(aj))
br= *_i32(a,uint32(y)+24)
if br!=0{goto S
}
r=y+8
goto u
v: *_i32(a,uint32(l1)+8)=2
goto b
w:k=am
as=ar
T:if uint32(c)<=uint32(k){goto l
}
g=k
U:A=int32(*_u8(a,uint32(g)))
if A==0{goto V
}
if 192<=uint32(A){goto W
}
if c-g<=A{goto l
}
au=g+A+1
if uint32(au)<uint32(c){g=au
goto U
}
l:B= -1
m:if B<0{goto X
}
av=k+B+4
aw=as-1
if aw!=0{k=av
as=aw
goto T
}
bv= *_i32(a,uint32(b)+1028)
N=av
ax=bv
goto x
V:B=g-k+1
goto m
W:if uint32(c)<=uint32(g+1){goto Y
}
at=g-k+2
Z:B=at
goto m
Y:at= -1
goto Z
X: *_i32(a,uint32(l1)+8)=2
goto b
A:D=h-l+1
goto i
B:if uint32(c)<=uint32(h+1){goto aa
}
aB=h-l+2
ab:D=aB
goto i
aa:aB= -1
goto ab
C: *_i32(a,uint32(l1)+8)=2
goto b
D:G=n+(by|bz<<(uint(aD)%32))+10
goto k
G:a8=0
*_u8(a,uint32(o))=uint8(a8)
if p<a8{goto ac
}
a9=p
ad:aa=a9
goto N
F:aJ= -1
if f+1==c{i=aJ
goto c
}
bC=int32(*_u8(a,uint32(f)+1))
aK=bC|E&63<<8
if P<=aK{i=aJ
goto c
}
if p<0{goto ae
}
aL=p
af:a4=aG+aK
a5=o
a6=aL
goto M
ae:aL=f-s+2
goto af
H:bD=46
*_u8(a,uint32(o))=uint8(bD)
bE=int32(*_u8(a,uint32(f)))
t=o+1
Q=bE
goto I
J:S=F
T=t
aO=R
ag:bF=int32(*_u8(a,uint32(S)))
*_u8(a,uint32(T))=uint8(bF)
U=1
aP=T+U
aQ=S+U
aR=aO-U
if aR!=0{S=aQ
T=aP
aO=aR
goto ag
}
V=aQ
W=aP
aS=u-R
goto K
ac:a9=f-s+1
goto ad
O: *_i32(a,uint32(l1)+8)=2
goto b
P:bb=3
goto Q
}
func Fn9236(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,T,b,k,U,r,V,W,l,X,Y,Z,aa,s,t,u int32
var v,c,w,x,y,z,ab,d,n,A,B,C,ac,ad,o,D int32
var E,F,ae,p,af,ag,ah,ai,aj,G,H,I,e,f,g,h int32
var ak,al,j,am,J,K,L,N,O,an,ao,P,ap,aq,ar,q int32
var as,at,Q,au,av,aw,ax,ay,az int32
var aA,aB,R,S int64
i=0
T=m.G0
b=T-16
m.G0=b
*_i64(a,uint32(b)+8)=0
k= *_i32(a,uint32(l0)+28)
if uint32(k-5)<=4294967292{goto m
}
r=l0+48
V=int32(*_u8(a,uint32(l0)+56))
if V==9{goto n
}
o:s=1
t= *(*int32)(unsafe.Add(a,_consts[7]))
if t!=0{goto p
}
u=9
q:if t!=0{goto r
}
v=14
s:e=u
f=r
g=s
h=v
c:Fn11503(m,e,g,0,h,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:m.G0=b+16
return
d:ax=Fn11255(m,c,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn11188(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
switch ax+1{case 0:goto t
case 1:goto u
default:}
*_i32(a,uint32(l1)+8)=3
goto b
f:au=Fn11254(m,c,base.I32_wrap_i64(S),Q)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if 0<=au{goto d
}
Fn11188(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:K= *_i32(a,uint32(c)+116)
if K==0{goto h
}
L= *_i32(a,uint32(K)+20)
if L==0{goto h
}
N=8785150
O=9000775
an= *_i32(a,uint32(L)+8)
ao=Fn37997(m,N)
a=m.M
P=Fn13251(m,an,N,ao)
a=m.M
if P==0{goto v
}
ap= *_i32(a,uint32(P))
aq=Fn37997(m,O)
a=m.M
ar=Fn13251(m,ap,O,aq)
a=m.M
q=ar
w:if q!=0{goto x
}
h:Fn11188(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn11511(m,3,8712758,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
e:Fn11185(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if d==0{goto d
}
if o!=0{J=j
goto g
}
aB= *_i64(a,uint32(b)+8)
Q=j
S=aB
goto f
y:Fn11185(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if d!=0{J=i
goto g
}
goto d
m:Fn11502(m,2,4)
a=m.M
U=m.ExcPending
if U==0{e=1
f=i
g=i
h=i
goto c
}
a:return
i:c= *_i32(a,uint32(l)+20)
w=int32(*_u8(a,uint32(l0)+72))
if w==3{d=1
goto j
}
x=2
if w!=x{goto z
}
d=0
j:if k==2{goto y
}
n=l0+80
A=int32(*_u8(a,uint32(l0)+88))
if A!=4{goto A
}
aA= *_i64(a,uint32(n))
*_i64(a,uint32(b)+8)=aA
o=0
k:D=0
if k!=4{j=D
goto e
}
E=l0+96
F=int32(*_u8(a,uint32(l0)+104))
if F!=9{goto B
}
ae= *(*int32)(unsafe.Add(a,_consts[46]))
p= *_i32(a,uint32(E))
af= *_i32(a,uint32(p)+16)
if ae!=af{goto C
}
D:ai= *_i32(a,uint32(p)+20)
j=ai
goto e
n:W= *(*int32)(unsafe.Add(a,_consts[46]))
l= *_i32(a,uint32(r))
X= *_i32(a,uint32(l)+16)
if W==X{goto i
}
Y= *(*int32)(unsafe.Add(a,_consts[47]))
Z= *_i32(a,uint32(l)+16)
if Y==Z{goto i
}
Fn11510(m,1,8987137,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto o
p:u=s
goto q
r:v=0
goto s
z:y=l0- -64
z=Fn11523(m,y,2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if z!=2{d=base.B2i32(z!=0)
goto j
}
e=9
f=y
g=2
h=x
goto c
E:C=3
ac=Fn11526(m,n,b+8,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto F
}
o=0
goto k
A:B=1
if A!=B{goto E
}
*_i64(a,uint32(b)+8)=0
o=1
goto k
F:e=9
f=n
g=C
h=B
goto c
l:G= *(*int32)(unsafe.Add(a,_consts[7]))
if G!=0{goto G
}
H=9
H:if G!=0{goto I
}
I=15
J:e=H
f=E
g=4
h=I
goto c
B:if F!=1{goto l
}
j=D
goto e
K:Fn11510(m,4,8987137,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto l
C:ag= *(*int32)(unsafe.Add(a,_consts[47]))
ah= *_i32(a,uint32(p)+16)
if ag!=ah{goto K
}
goto D
G:H=1
goto H
I:I=0
goto J
x:R= *_i64(a,uint32(q))
*_i64(a,uint32(b)+8)=R
Q=J
S=R
goto f
v:q=0
goto w
u: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto b
t: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn9298(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,ae,f,k,A,af,l,ag,ah,B,C,ai,h,D,E,n int32
var aj,F,ak,al,o,am,an,G,H,ao,p,ap,b,i,aq,c int32
var g,ar,I,q,r,as,d,J,s,K,e,at,L,t,N,O int32
var u,v,P,Q,w,j,R,x,S,T,au,av,U,V,W,X int32
var Y,Z,aa,ab,ac,ad,aw int32
var ax,y int64
z=0
ae=m.G0
f=ae-16
m.G0=f
*_i64(a,uint32(f)+8)=76
k= *_i32(a,uint32(l0)+28)
if uint32(k-4)<=4294967292{goto f
}
l=l0+48
ag=int32(*_u8(a,uint32(l0)+56))
if ag==6{goto g
}
B=1
C=Fn11520(m,l,B)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if C==0{V=l
W=B
goto d
}
h=C
h:D=2
E=9836296
if k==1{b=D
i=E
goto c
}
n=l0- -64
aj=int32(*_u8(a,uint32(l0)+72))
if aj==4{goto i
}
F=2
ak=Fn11526(m,n,f+8,F)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto e
}
X=9
Y=n
Z=F
j:aa=X
ab=Y
ac=Z
ad=0
k:Fn11503(m,aa,ac,0,ad,ab)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b:m.G0=f+16
return
f:A=1
Fn11502(m,A,3)
a=m.M
af=m.ExcPending
if af==0{X=A
Y=z
Z=z
goto j
}
a:return
d:aa=9
ab=V
ac=W
ad=4
goto k
g:ah= *_i32(a,uint32(l))
h=ah
goto h
c:y= *_i64(a,uint32(f)+8)
if y<=0{goto l
}
c= *_i32(a,uint32(h)+16)
if uint64(base.I64_extend_i32_u(c))<uint64(y){goto m
}
d=base.I32_wrap_i64(y)
J=base.I32_div_u_s(c,d)
s=d*J
K=J+base.B2i32(c!=s)
e=Fn11476(m,K,b,(c+28)&-8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if e==0{goto b
}
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
*_i32(a,uint32(e)+16)=K*b+c
L=20
t=h+L
N=e+L
O=c-d
if 0<=O{goto n
}
j=N
R=t
o:if c!=s{goto p
}
T=j
q:au=0
*_u8(a,uint32(T))=uint8(au)
*_i32(a,uint32(l1))=e
av= *_i32(a,uint32(e)+4)
if av&64!=0{goto r
}
U=262
s: *_i32(a,uint32(l1)+8)=U
goto b
e:if k!=3{b=D
i=E
goto c
}
o=l0+80
am=int32(*_u8(a,uint32(l0)+88))
if am==6{goto t
}
G=3
H=Fn11520(m,o,G)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if H==0{V=o
W=G
goto d
}
p=H
u:ap= *_i32(a,uint32(p)+16)
b=ap
i=p+20
goto c
i:ax= *_i64(a,uint32(n))
*_i64(a,uint32(f)+8)=ax
goto e
t:an= *_i32(a,uint32(o))
p=an
goto u
l:Fn11511(m,2,9435437,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
m:g=Fn11476(m,c,1,(b+28)&-8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if g==0{goto b
}
*_i64(a,uint32(g))=94489280513
I=c+b
*_i32(a,uint32(g)+16)=I
*_i64(a,uint32(g)+8)=0
q=g+20
r= *_i32(a,uint32(h)+16)
if r!=0{goto v
}
w:if b!=0{goto x
}
y: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
as=0
*_u8(a,uint32(q+I))=uint8(as)
goto b
v:base.MemoryCopy(m,q,h+20,r)
goto w
x:base.MemoryCopy(m,q+r,i,b)
goto y
n:u=N
v=t
z:if d!=0{goto A
}
B:P=d+u
if b!=0{goto C
}
D:Q=P+b
w=d+v
if uint32(w)<uint32(t+O+1){u=Q
v=w
goto z
}
j=Q
R=w
goto o
A:base.MemoryCopy(m,u,v,d)
goto B
C:base.MemoryCopy(m,P,i,b)
goto D
p:x=c-s
if x!=0{goto E
}
F:S=x+j
if b!=0{goto G
}
H:T=S+b
goto q
E:base.MemoryCopy(m,j,R,x)
goto F
G:base.MemoryCopy(m,S,i,b)
goto H
r:U=6
goto s
}
func Fn9330(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var l,J,c,K,L,N,O,P,Q,R,S,T,p,U,q,g int32
var r,b,V,W,h,s,t,u,v,X,n,w,Y,Z,d,aa int32
var ab,ac,ad,x,ae,y,af,ag,ah,ai,z,aj,e,ak,al,am int32
var A,an,B,ao,ap,C,aq,D,ar,as,E,at,F,au,av int32
var G,o,aw,H,ax,i,f,I,j,ay,k int64
_,_=af,ah
l=0
G=0
J=m.G0
c=J-16
m.G0=c
if l2==l{goto f
}
if l3==0{goto f
}
Fn11510(m,2,8849817,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=c+16
return
f:if l1==0{goto g
}
L=int32(*_u8(a,uint32(l1)+4))
if L&64!=0{goto g
}
N= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=N+1
g:if l3==0{goto h
}
O=int32(*_u8(a,uint32(l3)+4))
if O&64!=0{goto h
}
P= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=P+1
h:if l5!=0{goto l
}
ay=Fn9332(m,l2,l1,l4,l3,l6,l0,l8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
k=ay
i:if l7==0{goto j
}
e= *_i32(a,uint32(l7))
ak= *_i32(a,uint32(e)+24)
if ak!=0{goto m
}
Fn13804(m,e+8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(e)+16)=4
*_i64(a,uint32(e)+8)=k
j:if l1==0{goto c
}
A= *_i32(a,uint32(l1)+4)
if A&64!=0{goto c
}
an= *_i32(a,uint32(l1))
B=an-1
*_i32(a,uint32(l1))=B
if B==0{goto n
}
if A&-1008!=0{goto c
}
Fn13207(m,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c:if l3==0{goto d
}
C= *_i32(a,uint32(l3)+4)
if C&64!=0{goto d
}
aq= *_i32(a,uint32(l3))
D=aq-1
*_i32(a,uint32(l3))=D
if D==0{goto o
}
if C&-1008!=0{goto d
}
Fn13207(m,l3)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d:if l5==0{goto b
}
E= *_i32(a,uint32(l5)+4)
if E&64!=0{goto b
}
at= *_i32(a,uint32(l5))
F=at-1
*_i32(a,uint32(l5))=F
if F==0{goto p
}
if E&-1008!=0{goto b
}
Fn13207(m,l5)
a=m.M
av=m.ExcPending
if av==0{goto b
}
a:return
l:Q=int32(*_u8(a,uint32(l5)+4))
if Q&64==0{goto q
}
r:S=Fn13254(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=S
p= *_i32(a,uint32(l5)+20)
if p==0{goto s
}
U= *_i32(a,uint32(l5)+16)
q=l
o=G
g=l
r=p
b=U
t:V=int32(*_u8(a,uint32(l5)+8))
if V&4!=0{goto u
}
W= *_i32(a,uint32(b)+24)
aw= *_i64(a,uint32(b)+16)
h=W
s=g
H=aw
t=b+32
v:u=int32(*_u8(a,uint32(b)+8))
switch u{case 0:j=o
goto k
default:n=b
w=u
case 10:goto w
}
x:if w&255==6{goto y
}
d=Fn13655(m,n)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i=Fn9332(m,l2,l1,l4,l3,d,c,l8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if d==0{f=i
goto e
}
ac=int32(*_u8(a,uint32(d)+4))
if ac&64!=0{f=i
goto e
}
ad= *_i32(a,uint32(d))
x=ad-1
*_i32(a,uint32(d))=x
if x!=0{f=i
goto e
}
Fn11415(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f=i
e:I=o+f
y= *_i32(a,uint32(l0))
if h!=0{goto z
}
ah=Fn13300(m,y,H,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
j=I
k:z=r-1
if z!=0{q=h
o=j
g=s
r=z
b=t
goto t
}
k=j
goto i
q:R= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=R+1
goto r
s:k=G
goto i
u:h=q
s=g+1
H=base.I64_extend_i32_u(g)
t=b+16
goto v
w:v= *_i32(a,uint32(b))
X=int32(*_u8(a,uint32(v)+16))
n=v+8
w=X
goto x
y:Y= *_i32(a,uint32(n))
ax=Fn9332(m,l2,l1,l4,l3,Y,c,l8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f=ax
goto e
z:af=Fn13285(m,y,h,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
j=I
goto k
m:Fn11616(m,e,k)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto j
n:Fn13802(m,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto c
o:Fn13802(m,l3)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto d
p:Fn13802(m,l5)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
goto b
}
func Fn9973(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,b,d,O,P,Q,R,S,T,U,V,W,X,Y,v,w int32
var x,y,Z,aa,z,A,B,C,D,ab,ac,E,ad,e,f,ae int32
var af,ag,F,ah,g,h,ai,aj,ak,G,al,i,j,am,an,ao int32
var H,ap,k,l,aq,ar,as,I,at,n,o,J,au,p,q,K int32
var av,r,s,aw,ax,ay,L,az,t,u,c int32
var aA,aB,aC,aD,aE,aF int64
N=m.G0
b=N-176
m.G0=b
d= *_i32(a,uint32(l0)+16)
switch d-1{case 0:goto n
case 1,2:goto o
default:case 15:goto p
case 16:goto q
case 17:goto r
case 18:goto s
case 19:goto t
case 20:goto u
case 21:goto v
case 31:goto w
}
L=8390120
az=Fn37997(m,L)
a=m.M
t=az+1
u=Fn38022(m,t)
a=m.M
if u==0{goto e
}
if t==0{goto e
}
base.MemoryCopy(m,u,L,t)
e:c=u
a:m.G0=b+176
return c
v:aw= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+160)=aw+20
ax=Fn9949(m,8635152,b+160)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
c=ax
goto a
w:K=8389997
av=Fn37997(m,K)
a=m.M
r=av+1
s=Fn38022(m,r)
a=m.M
if s==0{goto f
}
if r==0{goto f
}
base.MemoryCopy(m,s,K,r)
f:c=s
goto a
u:J=8390131
au=Fn37997(m,J)
a=m.M
p=au+1
q=Fn38022(m,p)
a=m.M
if q==0{goto g
}
if p==0{goto g
}
base.MemoryCopy(m,q,J,p)
g:c=q
goto a
t:if l1&8!=0{goto x
}
I=8988037
at=Fn37997(m,I)
a=m.M
n=at+1
o=Fn38022(m,n)
a=m.M
if o==0{goto h
}
if n==0{goto h
}
base.MemoryCopy(m,o,I,n)
h:c=o
goto a
s:if l1&8!=0{goto y
}
H=8913242
ap=Fn37997(m,H)
a=m.M
k=ap+1
l=Fn38022(m,k)
a=m.M
if l==0{goto i
}
if k==0{goto i
}
base.MemoryCopy(m,l,H,k)
i:c=l
goto a
r:if l1&8!=0{goto z
}
G=8988050
al=Fn37997(m,G)
a=m.M
i=al+1
j=Fn38022(m,i)
a=m.M
if j==0{goto j
}
if i==0{goto j
}
base.MemoryCopy(m,j,G,i)
j:c=j
goto a
q:if l1&8!=0{goto A
}
F=8968106
ah=Fn37997(m,F)
a=m.M
g=ah+1
h=Fn38022(m,g)
a=m.M
if h==0{goto k
}
if g==0{goto k
}
base.MemoryCopy(m,h,F,g)
k:c=h
goto a
p:E=8800869
ad=Fn37997(m,E)
a=m.M
e=ad+1
f=Fn38022(m,e)
a=m.M
if f==0{goto l
}
if e==0{goto l
}
base.MemoryCopy(m,f,E,e)
l:c=f
goto a
o:V=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if V!=1{goto c
}
if l1&2==0{goto c
}
W= *_i32(a,uint32(l0)+20)
if W==0{goto c
}
aD= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+56)=aD
aE= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+48)=aE
aF= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+40)=aF
X=Fn9974(m,b+40)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
c=X
goto a
n:O=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if O!=1{goto d
}
if l1&2==0{goto d
}
P= *_i32(a,uint32(l0)+20)
if P==0{goto d
}
aA= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+24)=aA
aB= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=aB
aC= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+8)=aC
Q=Fn9974(m,b+8)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
c=Q
goto a
d:S= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+32)=S+20
T=Fn9949(m,8635152,b+32)
a=m.M
U=m.ExcPending
if U==0{c=T
goto a
}
b:return 0
c:if l1&4!=0{goto m
}
v= *_i32(a,uint32(l0)+4)
if v==0{goto m
}
w= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+64)=v+20
if d==2{goto B
}
x=9357935
C: *_i32(a,uint32(b)+68)=x
if w!=0{goto D
}
y=9335841
E: *_i32(a,uint32(b)+72)=y
Z=Fn9949(m,8606163,b- -64)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
c=Z
goto a
m:z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(l0)+8)
if d==2{goto F
}
B=9357935
G: *_i32(a,uint32(b)+84)=B
if A!=0{goto H
}
C=9335841
I: *_i32(a,uint32(b)+88)=C
if z!=0{goto J
}
D=9335841
K: *_i32(a,uint32(b)+80)=D
ab=Fn9949(m,8606163,b+80)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
c=ab
goto a
B:x=9362338
goto C
D:y=w+20
goto E
F:B=9362338
goto G
H:C=A+20
goto I
J:D=z+20
goto K
A:ae= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+96)=ae+20
af=Fn9949(m,8390027,b+96)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
c=af
goto a
z:ai= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+112)=ai+20
aj=Fn9949(m,8390058,b+112)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
c=aj
goto a
y:am= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+128)=am+20
an=Fn9949(m,8390014,b+128)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
c=an
goto a
x:aq= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+144)=aq+20
ar=Fn9949(m,8390040,b+144)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
c=ar
goto a
}
func Fn10256(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,b,K,L,N,O,P,c,h,Q,r,s,R,d,t,S int32
var T,i,U,e,V,W,X,j,u,Y,Z,k,aa,f,ab,ac int32
var ad,v,ae,l,n,af,w,ag,ah,x,ai,o,p,aj,y,ak int32
var g,z,A,al,B,am,an,C,ao,ap,q,aq,D,E,ar,as int32
var F,G,H,at,au,av,aw,I int32
J=m.G0
b=J-48
m.G0=b
*_i32(a,uint32(b)+36)=0
K= *_i32(a,uint32(l0)+28)
L= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(b)+4)=L
*_i32(a,uint32(b+16))=b+40
*_i32(a,uint32(b+20))=b+36
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+12)=b+28
N=Fn11538(m,K,8391103,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N== -1{goto b
}
P= *_i32(a,uint32(b)+44)
c= *_i32(a,uint32(P))
h=c-10
Q=int32(*_u8(a,uint32(h)))
if Q==1{goto f
}
d= *_i32(a,uint32(b)+36)
if d==0{goto c
}
t=Fn13254(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=int32(*_u8(a,uint32(d)+8))
if T==10{goto g
}
e=d
h:Fn13804(m,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(e)+8)=775
*_i32(a,uint32(e))=t
c:j= *_i32(a,uint32(b)+40)
u=Fn13254(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=int32(*_u8(a,uint32(j)+8))
if Z==10{goto i
}
f=j
j:Fn13804(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=u
k:v=c-72
Fn13803(m,v)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
l= *_i32(a,uint32(b)+40)
n= *_i32(a,uint32(l))
af= *_i32(a,uint32(l)+4)
w= *_i32(a,uint32(l)+8)
*_i32(a,uint32(c+-64))=w
*_i32(a,uint32(c-68))=af
*_i32(a,uint32(v))=n
if w&65280!=0{goto l
}
m:ah= *_i32(a,uint32(b)+36)
if ah==0{goto d
}
x=c-56
Fn13803(m,x)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
o= *_i32(a,uint32(b)+36)
p= *_i32(a,uint32(o))
aj= *_i32(a,uint32(o)+4)
y= *_i32(a,uint32(o)+8)
*_i32(a,uint32(c-48))=y
*_i32(a,uint32(c-52))=aj
*_i32(a,uint32(x))=p
if y&65280==0{goto d
}
ak= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ak+1
d:g=c-288
*_i32(a,uint32(c-40))=0
z=c-16
A= *_i32(a,uint32(z))
if A!=0{goto n
}
o:B=4
am=Fn11470(m,255,B)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(z))=am
C= *_i32(a,uint32(g))
*_i32(a,uint32(C)+20)=7824
*_i32(a,uint32(C)+16)=7823
ao= *_i32(a,uint32(g))
*_i32(a,uint32(ao)+24)=7825
ap= *_i32(a,uint32(g))
q= *_i32(a,uint32(ap)+12)
aq= *_i32(a,uint32(q)+360)
D=int32(*_u8(a,uint32(c-9)))
if D!=0{goto p
}
E=0
q: *_i32(a,uint32(q)+360)=aq&-524289|E
ar= *_i32(a,uint32(b)+28)
as= *_i32(a,uint32(b)+32)
F= *_i32(a,uint32(q)+296)
if D!=0{goto r
}
G=100000000
s:if F==0{goto e
}
*_i32(a,uint32(F)+28)=G
e:H=1
*_u8(a,uint32(h))=uint8(H)
at= *_i32(a,uint32(g))
au=Fn10268(m,at,as,ar,H)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=0
*_u8(a,uint32(h))=uint8(aw)
*_i64(a,uint32(l1))=base.I64_extend_i32_s(au)
I=B
t: *_i32(a,uint32(l1)+8)=I
b:m.G0=b+48
return
a:return
f:r=2
s=0
Fn10898(m,s,r,8409680,s)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
I=r
goto t
u:W=Fn11622(m,i,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W== -1{goto b
}
goto c
g:i= *_i32(a,uint32(d))
U= *_i32(a,uint32(i)+24)
if U!=0{goto u
}
e=i+8
goto h
v:ac=Fn11622(m,k,u)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac== -1{goto b
}
goto k
i:k= *_i32(a,uint32(j))
aa= *_i32(a,uint32(k)+24)
if aa!=0{goto v
}
f=k+8
goto j
l:ag= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ag+1
goto m
n:Fn11415(m,A)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto o
p:E=524288
goto q
r:G=0
goto s
goto e
}
func Fn11177(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,am,b,C,D,r,e,s,f,t,an,ao,u,E,F,G int32
var l,n,ap,aq,ar,H,o,as,at,au,I,J,K,L,N,O int32
var av,aw,ax,ay,v,az,aA,aB,aC,aD,P,Q,aE,p,R,w int32
var S,aF,T,U,V,aG,W,g,x,X,y,z,q,aH,aI,Y int32
var h,i,aJ,aK,aL,j,Z,aa,ab,ac,ad,A,B,ae,d,aM int32
var aN,aO,af,ag,aP,ah,ai,aj,ak,al,aQ,aR,aS,c int32
k=0
am=m.G0
b=am-4528
m.G0=b
C=9439286
D=int32(*_u8(a,uint32(l1)))
if D!=0{goto h
}
G=C
i:l=G
n=0
d:ap=Fn37838(m,n)
a=m.M
aq=int32(*_u8(a,uint32(l)))
ar=Fn37838(m,aq)
a=m.M
if ap-ar!=0{goto j
}
H=7
k:o=l1+H
if l3&1==0{goto l
}
v=0
az=Fn10877(m,o,b+432,v,v,v)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
if az==0{goto m
}
aC=Fn10881(m,b+432)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aC!=0{c=k
goto a
}
P=Fn37997(m,o)
a=m.M
Q=b+432
aE=Fn37997(m,Q)
a=m.M
p=Fn37982(m,Q,47,P)
a=m.M
if p!=0{goto n
}
R=0
o:if R!=0{j=p
goto c
}
if p!=0{goto p
}
w=0
q:S=w+(b+432)
r:aF=Fn37997(m,S)
a=m.M
T=Fn37984(m,S,47,aF+1)
a=m.M
if T==0{goto s
}
g=T
t:x=0
*_u8(a,uint32(g))=uint8(x)
if uint32(g)<=uint32(b+432){h=g
i=x
goto e
}
X=g-(b+432)
y=g
z=x
u:q=y-1
aH=int32(*_u8(a,uint32(q)))
if aH!=47{h=y
i=z
goto e
}
aI=0
*_u8(a,uint32(q))=uint8(aI)
Y=z+1
if X!=Y{y=q
z=Y
goto u
}
h=q
i=X
e:aJ=Fn14104(m,b+432,b+288)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if aJ!=0{goto r
}
aL=47
*_u8(a,uint32(h))=uint8(aL)
if i==0{goto v
}
if i!=0{goto w
}
x:j=h+i
c:Z=Fn13999(m,b+432,l2)
a=m.M
if Z<0{goto y
}
z:ab=b+432
ac=ab+aE
if j!=0{goto A
}
ad=ab
B:A=ad
B=int32(uint32(Z)>>31)
f:ae=A+1
if ac!=ae{goto C
}
D:ag=1
if B&ag==0{c=ag
goto a
}
if l3&8==0{goto E
}
aP= *(*int32)(unsafe.Add(a,_consts[43]))
al=aP
F:aQ=Fn10949(m,al,b+32,256)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
*_i32(a,uint32(b)+16)=aQ
Fn11192(m,l0,l4,l3,2,1,26,8635152,b+16)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
c=0
a:m.G0=b+4528
return c
h:r=l1+1
e=C
s=6
f=D
G:t=int32(*_u8(a,uint32(e)))
if t==0{l=e
n=f
goto d
}
if s==0{l=e
n=f
goto d
}
if f!=t{goto H
}
I:u=1
E=e+u
F=int32(*_u8(a,uint32(r)))
if F!=0{r=r+u
e=E
s=s-u
f=F
goto G
}
G=E
goto i
H:an=Fn37838(m,f)
a=m.M
ao=Fn37838(m,t)
a=m.M
if an!=ao{l=e
n=f
goto d
}
goto I
j:H=k
goto k
l:as=Fn10881(m,o)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if as!=0{c=k
goto a
}
au=Fn13999(m,o,l2)
a=m.M
if 0<=au{c=1
goto a
}
I=0
J= *(*int32)(unsafe.Add(a,_consts[43]))
K= *(*int32)(unsafe.Add(a,_consts[50]))
if K==I{goto J
}
N=K
K:if uint32(J)<=76{goto L
}
O=0
M:av=int32(*_u16(a,uint32(O<<1)+uint32(_consts[51])))
aw= *_i32(a,uint32(N)+20)
ax=Fn37851(m,av+26781896,aw)
a=m.M
*_i32(a,uint32(b))=ax
Fn11192(m,l0,l4,l3,2,1,26,8635152,b)
a=m.M
ay=m.ExcPending
if ay==0{c=I
goto a
}
b:return 0
J:L=28255024
*(*int32)(unsafe.Add(a,_consts[50]))=L
N=L
goto K
L:O=J
goto M
m:Fn11192(m,l0,l4,l3,2,1,19,8827805,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
c=k
goto a
n:R=base.B2i32(P==1)
goto o
p:w=p-b-431
goto q
s:U=0
if w==1{j=U
goto c
}
V=b+432
aG=Fn37997(m,V)
a=m.M
W=Fn37984(m,V,47,aG+1)
a=m.M
if W==0{j=U
goto c
}
g=W
goto t
v:j=h
goto c
w:base.MemoryFill(m,h+1,int32(47),i)
goto x
g:if l3&8!=0{al=ak
goto F
}
c=0
goto a
y:aa= *(*int32)(unsafe.Add(a,_consts[43]))
if aa!=20{ak=aa
goto g
}
goto z
A:ad=j
goto B
N:ak=aj
goto g
O:ah=Fn13999(m,b+432,l2)
a=m.M
ai=int32(uint32(ah)>>31)
if 0<=ah{A=d
B=ai
goto f
}
aj= *(*int32)(unsafe.Add(a,_consts[43]))
if aj==20{A=d
B=ai
goto f
}
goto N
C:d=ae
P:aM=int32(*_u8(a,uint32(d)))
if aM==0{goto Q
}
R:af=d+1
if af!=ac{d=af
goto P
}
goto D
Q:aN=47
*_u8(a,uint32(d))=uint8(aN)
aO=int32(*_u8(a,uint32(d+1)))
if aO!=0{goto O
}
goto R
E:c=0
goto a
}
func Fn12088(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,O,g,h,y,P,z,Q,R,r,S,A,T,B,U,V int32
var C,W,D,X,Y,o,Z,aa,s,ab,E,ac,F,ad,ae,af int32
var ag,ah,p,ai,t,aj,ak,al,u,am,an,ao,ap,d,v,G int32
var j,H,aq,ar,as,at,au,i,av,q,aw,ax,ay,I,az,e int32
var k,aA,w,aB,J,aC,K,aD,aE,f,l,n,x,aF,L,aG int32
var aH,aI,N,aJ,aK,b int32
c=0
O=m.G0
g=O-16
m.G0=g
h=int32(*_u8(a,uint32(l3)+25))
y=int32(*_u8(a,uint32(l3)+26))
if y!=1{goto l
}
C= *_i32(a,uint32(l3)+8)
if h&255!=1{goto m
}
n:X= *_i32(a,uint32(C))
Y= *_i32(a,uint32(C)+16)
o=Fn12039(m,X,Y,512)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if o==0{goto o
}
if h&255==1{u=o
goto f
}
af= *_i32(a,uint32(l4)+40)
*_i32(a,uint32(af+l1))=o
d=o
g:v= *_i32(a,uint32(l3)+4)
G=int32(*_u8(a,uint32(l3)+25))
if G&6!=0{goto h
}
if G!=1{goto h
}
j=v
p:H=int32(*_u8(a,uint32(j)+8))
if H!=6{goto q
}
i:as= *_i32(a,uint32(j))
at=Fn13582(m,d,as,l2,g+12)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
e=at
c:k=0
if h&6==k{f=e
l=d
n=k
goto d
}
aA= *_i32(a,uint32(l3)+4)
w=l4+aA
aB=int32(*_u8(a,uint32(w)+9))
if aB==0{f=e
l=d
n=k
goto d
}
J= *_i32(a,uint32(w))
aC= *_i32(a,uint32(J))
K=aC-1
*_i32(a,uint32(J))=K
if K!=0{f=e
l=d
n=k
goto d
}
aD= *_i32(a,uint32(w))
Fn13802(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
f=e
l=d
n=k
d:x=0
if f==x{b=x
goto a
}
aF=int32(*_u8(a,uint32(f)+8))
if aF!=0{goto r
}
switch l2-3{case 0,2:b=x
goto a
default:}
r:L= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l0))=L
if n==0{goto j
}
aG= *_i32(a,uint32(L)+20)
aH=int32(*_u8(a,uint32(aG)+16))
if aH&2!=0{goto j
}
aI= *_i32(a,uint32(l4)+40)
N=aI+l1
*_i32(a,uint32(N)+4)=f
*_i32(a,uint32(N))=l
aJ= *_i32(a,uint32(l4)+40)
aK= *_i32(a,uint32(g)+12)
*_i32(a,uint32(aJ+l1+8))=aK
j:b=f
a:m.G0=g+16
return b
f:am= *_i32(a,uint32(l3)+4)
an= *_i32(a,uint32(am))
ao=Fn13582(m,u,an,l2,g+12)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
f=ao
l=u
n=1
goto d
k:if h&255!=1{d=p
goto g
}
ai= *_i32(a,uint32(l4)+40)
t=ai+l1
aj= *_i32(a,uint32(t))
if aj!=p{u=p
goto f
}
ak= *_i32(a,uint32(t+4))
al= *_i32(a,uint32(t+8))
*_i32(a,uint32(l0))=al
b=ak
goto a
s:ag= *_i32(a,uint32(l3)+8)
ah= *_i32(a,uint32(l4+ag))
p=ah
goto k
l:if y!=0{goto s
}
P= *_i32(a,uint32(l3)+8)
z=Fn12035(m,0,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if z!=0{p=z
goto k
}
if h&6==0{b=c
goto a
}
R= *_i32(a,uint32(l3)+4)
r=l4+R
S=int32(*_u8(a,uint32(r)+9))
if S==0{b=c
goto a
}
A= *_i32(a,uint32(r))
T= *_i32(a,uint32(A))
B=T-1
*_i32(a,uint32(A))=B
if B!=0{b=c
goto a
}
U= *_i32(a,uint32(r))
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V==0{b=c
goto a
}
b:return 0
m:W= *_i32(a,uint32(l4)+40)
D= *_i32(a,uint32(W+l1))
if D!=0{d=D
goto g
}
goto n
o:if h&6==0{b=c
goto a
}
aa= *_i32(a,uint32(l3)+4)
s=l4+aa
ab=int32(*_u8(a,uint32(s)+9))
if ab==0{b=c
goto a
}
E= *_i32(a,uint32(s))
ac= *_i32(a,uint32(E))
F=ac-1
*_i32(a,uint32(E))=F
if F!=0{b=c
goto a
}
ad= *_i32(a,uint32(s))
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
b=c
goto a
e:i=Fn13655(m,j)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
q=Fn13582(m,d,i,l2,g+12)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if i==0{e=q
goto c
}
ax=int32(*_u8(a,uint32(i)+4))
if ax&64!=0{e=q
goto c
}
ay= *_i32(a,uint32(i))
I=ay-1
*_i32(a,uint32(i))=I
if I!=0{e=q
goto c
}
Fn11415(m,i)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
e=q
goto c
h:j=l4+v
goto p
q:if h&255!=8{goto e
}
if H!=0{goto e
}
Fn12090(m,v,l4)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
ar=int32(*_u8(a,uint32(j)+8))
if ar!=6{goto e
}
goto i
goto i
}
func Fn12537(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,Z,f,aa,ab,s,ac,b,i,ad,d,ae,af,t,ag,A int32
var u,B,q,r,C,ah,ai,D,v,E,w,x,y,aj,ak,F int32
var al,am,G,an,ao,ap,aq,c,j,ar,as,at,au,H,av,aw int32
var I,ax,ay,J,K,az,aA,aB,aC,aD,k,aE,aF,aG,L,N int32
var O,aH,aI,P,aJ,aK,aL,g,l,aM,aN,aO,Q,aP,aQ,R int32
var aR,aS,aT,aU,aV,aW,aX,aY,S,aZ,a0,T,a1,a2,a3,a4 int32
var a5,e,a6,a7,U,a8,n int32
var V,a9,ba,z,bb,W,o,X,Y,p int64
_,_,_,_=af,aR,aV,a9
h=0
Z=m.G0
f=Z-48
m.G0=f
aa=int32(*_u8(a,uint32(l0)+8))
if aa==6{goto j
}
s=Fn13649(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if s==0{n=h
goto d
}
b=s
i=s
k:switch base.I32_ctz(l1)-1{case 0,2:goto l
case 1,3:goto m
default:}
T=Fn13883(m,8984770)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *(*int32)(unsafe.Add(a,_consts[52]))
a3=m.T0[a2].(func(*base.Module,int32,int32,int32)int32)(m,b,T,2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn11415(m,T)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
e=a3
b:if i==0{n=e
goto d
}
a6=int32(*_u8(a,uint32(i)+4))
if a6&64!=0{n=e
goto d
}
a7= *_i32(a,uint32(i))
U=a7-1
*_i32(a,uint32(i))=U
if U!=0{n=e
goto d
}
Fn11415(m,i)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
n=e
d:m.G0=f+48
return n
j:ab= *_i32(a,uint32(l0))
b=ab
i=h
goto k
a:return 0
l:aI= *_i32(a,uint32(b)+16)
P=b+20
aJ=Fn37997(m,P)
a=m.M
if aI!=aJ{goto n
}
aL=m.G0
g=aL-48
m.G0=g
l=g+8
p=0
*_i64(a,uint32(l)+32)=p
*_i64(a,uint32(l)+24)=p
*_i64(a,uint32(l)+16)=p
*_i64(a,uint32(l)+8)=p
*_i64(a,uint32(l))=p
aM=int32(*_u8(a,uint32(b)+4))
if aM&64==0{goto o
}
p: *_i32(a,uint32(l)+20)=b
aO= *(*int32)(unsafe.Add(a,_consts[53]))
Q=m.T0[aO].(func(*base.Module,int32,int32)int32)(m,g+8,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if Q==0{goto c
}
aQ= *_i32(a,uint32(g)+8)
if aQ==0{goto c
}
R= *_i32(a,uint32(g)+32)
if R!=0{goto q
}
aT=int32(*_u8(a,uint32(b)+4))
if aT&64==0{goto r
}
s: *_i32(a,uint32(g)+32)=b
aV=Fn13298(m,28089272,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=int32(*_u8(a,uint32(b)+4))
if aX&64!=0{goto c
}
aY= *_i32(a,uint32(b))
S=aY-1
*_i32(a,uint32(b))=S
if S!=0{goto c
}
Fn11415(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c:Fn13768(m,g+8)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
m.G0=g+48
e=Q
goto b
m:ad= *(*int32)(unsafe.Add(a,_consts[54]))
d=m.T0[ad].(func(*base.Module,int32)int32)(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if d!=0{goto t
}
al= *(*int32)(unsafe.Add(a,_consts[7]))
if al!=0{e=h
goto b
}
am= *_i32(a,uint32(b)+16)
G=b+20
an=Fn37997(m,G)
a=m.M
if am!=an{goto u
}
ap=int32(*_u8(a,uint32(b)+4))
if ap&64!=0{c=b
goto g
}
aq= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aq+1
c=b
g:j=f+8
o=0
*_i64(a,uint32(j)+32)=o
*_i64(a,uint32(j)+24)=o
*_i64(a,uint32(j)+16)=o
*_i64(a,uint32(j)+8)=o
*_i64(a,uint32(j))=o
ar=int32(*_u8(a,uint32(c)+4))
if ar&64==0{goto v
}
w: *_i32(a,uint32(j)+20)=c
at=Fn13763(m,f+8)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto x
}
aC= *(*int32)(unsafe.Add(a,_consts[7]))
if aC!=0{k=h
goto e
}
if l1==4{goto y
}
X=2
z:Fn13863(m,X,b+20)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
k=h
e:Fn13768(m,f+8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=int32(*_u8(a,uint32(c)+4))
if aF&64!=0{e=k
goto b
}
aG= *_i32(a,uint32(c))
L=aG-1
*_i32(a,uint32(c))=L
if L!=0{e=k
goto b
}
N=c
O=k
A:Fn11415(m,N)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
e=O
goto b
t:af=28089272
V= *_i64(a,uint32(d)+8)
if V==0{goto B
}
z=V
C:t= *(*int32)(unsafe.Add(a,_consts[55]))
ag= *(*int32)(unsafe.Add(a,_consts[56]))
A= *_i32(a,uint32(t+(ag|base.I32_wrap_i64(z))<<2))
if A== -1{goto D
}
u=A+t
B= *_i32(a,uint32(u)+24)
if B==d{w=u
goto h
}
q=u
r=B
E:bb= *_i64(a,uint32(q)+16)
if bb!=z{goto f
}
if r==0{goto f
}
C= *_i32(a,uint32(r)+16)
ah= *_i32(a,uint32(d)+16)
if C!=ah{goto f
}
ai=Fn37983(m,r+20,d+20,C)
a=m.M
if ai==0{w=q
goto h
}
f:D= *_i32(a,uint32(q)+12)
if D== -1{goto F
}
v=D+t
E= *_i32(a,uint32(v)+24)
if E!=d{q=v
r=E
goto E
}
w=v
h:x=w
i:if x==0{c=d
goto g
}
y= -1
aj=int32(*_u8(a,uint32(d)+4))
if aj&64!=0{e=y
goto b
}
ak= *_i32(a,uint32(d))
F=ak-1
*_i32(a,uint32(d))=F
if F==0{N=d
O=y
goto A
}
e=y
goto b
B:a9=Fn13772(m,d)
a=m.M
ba= *_i64(a,uint32(d)+8)
z=ba
goto C
D:x=0
goto i
F:x=0
goto i
u:if l1==4{goto G
}
W=2
H:Fn13863(m,W,G)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e=h
goto b
G:W=1
goto H
v:as= *_i32(a,uint32(c))
*_i32(a,uint32(c))=as+1
goto w
x:H= *_i32(a,uint32(f)+32)
if H!=0{goto I
}
av=int32(*_u8(a,uint32(c)+4))
if av&64==0{goto J
}
K: *_i32(a,uint32(f)+32)=c
I=c
L:ax=Fn13298(m,28089272,I)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{goto M
}
J=8
if l1==4{goto N
}
K=J
O:az= *(*int32)(unsafe.Add(a,_consts[53]))
aA=m.T0[az].(func(*base.Module,int32,int32)int32)(m,f+J,K)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
k=aA
goto e
I:I=H
goto L
J:aw= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aw+1
goto K
M:k= -1
goto e
N:K=2
goto O
y:X=1
goto z
n:if l1==2{goto P
}
Y=2
Q:Fn13863(m,Y,P)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
e=0
goto b
P:Y=1
goto Q
o:aN= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aN+1
goto p
q:aR=Fn13298(m,28089272,R)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto c
r:aU= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aU+1
goto s
}
func Fn12652(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ah,ai,aj,ak,q,G,H,al,I,e,am,an,ao,f,ap,g int32
var aq,ar,j,as,c,J,at,au,k,l,r,av,K,s,t,u int32
var L,N,O,v,P,w,aw,x,y,ax,Q,z,R,n,o,S int32
var ay,az,T,A,U,B,h,aA,aB,aC,V,W,aD,aE,aF,aG int32
var aH,aI,b,aJ,aK,aL,i,X,aM,aN,d,Y,Z,aa,aO,C int32
var ab,aP,p,aQ,ac,aR,D,E,aS,ad,aT,aU,F,aV,ae,aW int32
var af,aX,aY,aZ,a0 int32
var a1,a2,ag,a3,a4,a5 int64
ah=m.G0
ai=m.G4
if ah-ai<65536{goto n
}
aj=m.G0
m.G0=aj-32
*_i32(a,uint32(l0))=l1
ak= *_i32(a,uint32(l1)+4)
q=l0+ak
G=int32(*_u8(a,uint32(q)+8))
if G!=8{goto o
}
I=q
p:e= *_i32(a,uint32(I))
am= *_i32(a,uint32(e)+16)
an= *_i32(a,uint32(l0)+40)
ao= *_i32(a,uint32(l1)+16)
f=an+ao
ap= *_i32(a,uint32(f))
if am!=ap{goto a
}
g= *_i32(a,uint32(f)+4)
if 16<=g{V=g
goto g
}
if 0<g{goto q
}
j= *_i32(a,uint32(e)+24)
if j==0{goto a
}
as= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(as))
if g!= -1{goto r
}
x=j
s:y= *_i32(a,uint32(x)+16)
ax= *_i32(a,uint32(x)+12)
ag= *_i64(a,uint32(c)+8)
Q= *_i32(a,uint32(y+(ax|base.I32_wrap_i64(ag))<<2))
if Q== -1{goto t
}
z=Q+y
R= *_i32(a,uint32(z)+24)
if R==c{B=z
goto h
}
n=z
o=R
u:a3= *_i64(a,uint32(n)+16)
if a3!=ag{goto e
}
if o==0{goto e
}
S= *_i32(a,uint32(o)+16)
ay= *_i32(a,uint32(c)+16)
if S!=ay{goto e
}
az=Fn37983(m,o+20,c+20,S)
a=m.M
if az==0{B=n
goto h
}
e:T= *_i32(a,uint32(n)+12)
if T== -1{goto v
}
A=T+y
U= *_i32(a,uint32(A)+24)
if U!=c{n=A
o=U
goto u
}
B=A
h:h=B
i:if h==0{goto a
}
aA= *_i32(a,uint32(e)+24)
aB= *_i32(a,uint32(aA)+16)
*_i32(a,uint32(f)+4)=aB-h-2
d=h
c:Y= *_i32(a,uint32(d)+8)
if Y&65280==0{p=d
goto j
}
if Y&255==10{goto w
}
C=d
x:ab= *_i32(a,uint32(C))
aP= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=aP+1
p=C
j:a5= *_i64(a,uint32(p))
aQ= *_i32(a,uint32(l1)+12)
ac=l0+aQ
aR= *_i32(a,uint32(p)+8)
*_i32(a,uint32(ac)+8)=aR
*_i64(a,uint32(ac))=a5
b:aU= *_i32(a,uint32(l1)+4)
F=l0+aU
aV=int32(*_u8(a,uint32(F)+9))
if aV==0{goto k
}
ae= *_i32(a,uint32(F))
aW= *_i32(a,uint32(ae))
af=aW-1
*_i32(a,uint32(ae))=af
if af!=0{goto k
}
aX= *_i32(a,uint32(F))
Fn13802(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto f
}
k:aZ= *_i32(a,uint32(l0))
a0=m.G0
m.G0=a0+32
return aZ+28
n:base.Wasm_trap_unreachable()
for{}
y: *_i32(a,uint32(i))=X-1
D= *_i32(a,uint32(b))
E= *_i32(a,uint32(D)+8)
aS= *_i32(a,uint32(D)+12)
ad= *_i32(a,uint32(D)+16)
*_i32(a,uint32(b)+8)=ad
*_i32(a,uint32(b)+4)=aS
*_i32(a,uint32(b))=E
if ad&65280==0{goto b
}
aT= *_i32(a,uint32(E))
*_i32(a,uint32(E))=aT+1
goto b
a:aE= *_i32(a,uint32(l1)+8)
aF= *_i32(a,uint32(aE))
aG= *_i32(a,uint32(l1)+12)
aH= *_i32(a,uint32(e)+20)
aI= *_i32(a,uint32(aH)+20)
b=m.T0[aI].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e,aF,3,f,l0+aG)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto f
}
aK= *_i32(a,uint32(l1)+12)
if b!=l0+aK{d=b
goto c
}
aL=int32(*_u8(a,uint32(b)+8))
if aL!=10{goto b
}
i= *_i32(a,uint32(b))
X= *_i32(a,uint32(i))
if X!=1{goto y
}
a4= *_i64(a,uint32(i)+8)
aM= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b)+8)=aM
*_i64(a,uint32(b))=a4
Fn11458(m,i)
a=m.M
aN=m.ExcPending
if aN!=0{goto f
}
goto b
g:W=V+e
aD=int32(*_u8(a,uint32(W)+8))
if aD!=0{d=W
goto c
}
goto a
l:aC= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aC)+8)=1
goto b
o:if G!=10{goto l
}
H= *_i32(a,uint32(q))
al=int32(*_u8(a,uint32(H)+16))
if al!=8{goto l
}
I=H+8
goto p
q:if g&2==0{goto a
}
aq= *_i32(a,uint32(f)+8)
ar= *_i32(a,uint32(aq))
V=ar
goto g
r:J= -2-g
at= *_i32(a,uint32(j)+20)
if uint32(at<<5)<=uint32(J){goto d
}
au= *_i32(a,uint32(j)+16)
k=au+J
l= *_i32(a,uint32(k)+24)
if l==c{d=k
goto c
}
if l==0{goto d
}
a1= *_i64(a,uint32(k)+16)
a2= *_i64(a,uint32(c)+8)
if a1!=a2{goto d
}
r= *_i32(a,uint32(l)+16)
av= *_i32(a,uint32(c)+16)
if r!=av{goto d
}
K=20
s=0
if r==s{w=s
goto m
}
t=l+K
u=c+K
L=r
z:N=int32(*_u8(a,uint32(t)))
O=int32(*_u8(a,uint32(u)))
if N==O{goto A
}
w=N-O
m:if w==0{d=k
goto c
}
d: *_i32(a,uint32(f)+4)= -1
aw= *_i32(a,uint32(e)+24)
x=aw
goto s
A:v=1
P=L-v
if P!=0{t=t+v
u=u+v
L=P
goto z
}
w=s
goto m
t:h=0
goto i
v:h=0
goto i
f:return 0
w:Z= *_i32(a,uint32(d))
aa=Z+8
aO=int32(*_u8(a,uint32(Z)+17))
if aO==0{p=aa
goto j
}
C=aa
goto x
}
func Fn12896(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var G,d,b,n,h,i,e,o,H,I,J,K,p,L,N,q int32
var O,P,Q,r,R,s,S,T,t,u,v,U,V,W,X,w int32
var Y,Z,x,aa,ab,ac,y,ad,ae,z,af,ag,ah,A,B,ai int32
var g,C,D,aj,ak,al,j,am,an,f,ao,E,ap,aq,ar,as int32
var at,c,F,au,av,aw,ax,k,ay,az,aA,aB,aC,l int32
_,_,_=J,Y,ab
if l2!= -1{goto g
}
h:au= *(*int32)(unsafe.Add(a,_consts[57]))
if au== -1{goto c
}
av= *(*int32)(unsafe.Add(a,_consts[58]))
if l0!=av{goto c
}
Fn13609(m,l0,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c:Fn12106(m,l0,l3,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
k= *_i32(a,uint32(l0)+8)
ay=int32(*_u8(a,uint32(l0)+27))
if ay&1!=0{goto i
}
if k!=0{goto j
}
k:aB=Fn12476(m,l0,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
l=aB
d:return l
g:G= *(*int32)(unsafe.Add(a,_consts[7]))
d=l2<<4|8
b=G
n=l2+1
l:h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(h)+100)
e=i+d
o= *_i32(a,uint32(e-4))
if uint32(o)<=uint32(l3){goto e
}
if b==0{goto e
}
Fn12106(m,l0,l3,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(d+i-4))
J=27830836
K= *(*int32)(unsafe.Add(a,_consts[59]))
p=K-1
*(*int32)(unsafe.Add(a,_consts[59]))=p
L= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(L)+68)
if p==0{goto m
}
n:q=I*28+N
O=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if O!=1{l=q
goto d
}
P=Fn12112(m,l0,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return P
e:r= *_i32(a,uint32(e))
if uint32(l3)<uint32(r){goto o
}
A= *_i32(a,uint32(e+4))
if uint32(A)<uint32(l3){c=b
goto b
}
B= *_i32(a,uint32(h)+68)
ai= *_i32(a,uint32(B+A*28)+4)
g=l0+ai
C= *_i32(a,uint32(g)+12)
if C== -1{goto f
}
D=B+C*28
aj=int32(*_u8(a,uint32(D)+26))
if aj&6==0{goto f
}
ak= *_i32(a,uint32(D)+8)
Fn13803(m,l0+ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f:j= *_i32(a,uint32(g))
if j==0{c=b
goto b
}
if b!=0{goto p
}
*(*int32)(unsafe.Add(a,_consts[7]))=j
c=j
b:F=n-1
if F!=0{d=d-16
b=c
n=F
goto l
}
goto h
a:return 0
m: *(*int32)(unsafe.Add(a,_consts[59]))=65536
m.Gophper.Yield(m)
a=m.M
goto n
o:if b!=0{goto q
}
t=e
u=h
v=r
r:U= *_i32(a,uint32(u)+68)
V= *_i32(a,uint32(e+4))
W= *_i32(a,uint32(U+V*28)+4)
Fn12106(m,l0,l3,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
w=l0+W
Y=28089824
Z= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(w))=Z
x=0
*(*int32)(unsafe.Add(a,_consts[7]))=x
*_i32(a,uint32(w)+12)= -1
aa= *_i32(a,uint32(t))
ab=27830836
ac= *(*int32)(unsafe.Add(a,_consts[59]))
y=ac-1
*(*int32)(unsafe.Add(a,_consts[59]))=y
ad= *_i32(a,uint32(l0)+12)
ae= *_i32(a,uint32(ad)+68)
if y==x{goto s
}
t:z=aa*28+ae
af=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if af!=1{l=z
goto d
}
ag=Fn12112(m,l0,z)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
return ag
q:R= *_i32(a,uint32(b)+16)
if R==28091176{c=b
goto b
}
s=d+i
S= *_i32(a,uint32(s))
T= *_i32(a,uint32(l0)+12)
t=s
u=T
v=S
goto r
s: *(*int32)(unsafe.Add(a,_consts[59]))=65536
m.Gophper.Yield(m)
a=m.M
goto t
p:am= *_i32(a,uint32(b)+16)
if base.B2i32(am==28091176)==0{goto u
}
v:f= *_i32(a,uint32(g))
ao= *_i32(a,uint32(f))
E=ao-1
*_i32(a,uint32(f))=E
if E==0{goto w
}
aq= *_i32(a,uint32(f)+4)
if aq&-1008!=0{c=b
goto b
}
Fn13207(m,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c=b
goto b
x:as= *_i32(a,uint32(g))
Fn11962(m,b,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=b
goto b
u:an= *_i32(a,uint32(b)+16)
if base.B2i32(an==28091552)==0{goto x
}
goto v
w:Fn13596(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c=b
goto b
i:az= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[61]))=az
Fn13221(m,k,1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
return 1
j: *_i32(a,uint32(k)+8)=0
goto k
}
func Fn13358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ay,az,aA,r,o,L,N,aB,aC,O,u,s,aD,aE,v,k int32
var aF,P,aG,t,w,Q,R,S,T,aH,U,V,p,W,q,l int32
var c,X,aI,aJ,aK,Y,g,n,aL,Z,aa,ab,x,y,ac,aM int32
var ad,aN,ae,z,af,A,B,aO,aP,ag,h,aQ,ah,ai,aj,C int32
var D,ak,aR,al,aS,am,E,an,F,ao,aT,i,j,aU,ap,G int32
var H,aq,aV,ar,aW,as,I,at,J,aX,aY,d,au,K,aZ,a0 int32
var a1,a2,a3,av,b,e,aw,ax,a4,a5,f int32
var a6 int64
ay=m.G0
az=m.G4
if ay-az<65536{goto s
}
aA=m.G0
r=aA-16
m.G0=r
o= *_i32(a,uint32(l3)+4)
L=o&256
if L==0{goto g
}
N=Fn13355(m,l0,l1,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if N==0{goto g
}
Fn13385(m,N,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
f=2
c:m.G0=r+16
return f
s:base.Wasm_trap_unreachable()
for{}
g:O=int32(uint32(L)>>8)
u=0
if o&4096==u{v=O
k=u
goto h
}
s=Fn13355(m,l0,l1,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if s==0{goto t
}
aE= *(*int32)(unsafe.Add(a,_consts[62]))
if s==aE{goto u
}
v=O
k=s
h:if o&32768==0{w=k
goto d
}
aF=int32(*_u8(a,uint32(l0)+16))
if aF&32==0{w=k
goto d
}
if k!=0{t=k
goto i
}
P=Fn13355(m,l0,l1,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if P!=0{t=P
goto i
}
Q=1
R=0
v:if o&4194304!=0{goto w
}
U=l3
V=l3+8
x:p=o&524288
W=l1+20
q=U
l=Q
c=R
y:X= *_i32(a,uint32(q+4))
if X&524288!=0{goto z
}
if X&16777216==0{goto A
}
aK= *(*int32)(unsafe.Add(a,_consts[63]))
Y= *_i32(a,uint32(aK)+264)
g= *_i32(a,uint32(Y)+16)
n= *_i32(a,uint32(q))
aL= *_i32(a,uint32(n)+16)
if g!=aL{goto e
}
Z=20
aa=n+Z
ab=Y+Z
if aa==ab{goto B
}
if g==0{goto j
}
x=aa
y=ab
ac=g
C:aM=int32(*_u8(a,uint32(x)))
ad=int32(*_u8(a,uint32(aM)+uint32(_consts[39])))
aN=int32(*_u8(a,uint32(y)))
ae=int32(*_u8(a,uint32(aN)+uint32(_consts[39])))
if ad==ae{goto D
}
A=ad-ae
k:if A!=0{goto e
}
B= *_i32(a,uint32(l2)+8)
if B==0{goto e
}
aO=int32(*_u8(a,uint32(l2)+18))
if aO&2!=0{ao=B
goto l
}
i=B
f:j= *_i32(a,uint32(i)+16)
aU= *_i32(a,uint32(l1)+16)
if j!=aU{goto m
}
ap=i+20
if W==ap{goto E
}
if j==0{goto n
}
G=W
H=ap
aq=j
F:aV=int32(*_u8(a,uint32(G)))
ar=int32(*_u8(a,uint32(aV)+uint32(_consts[39])))
aW=int32(*_u8(a,uint32(H)))
as=int32(*_u8(a,uint32(aW)+uint32(_consts[39])))
if ar==as{goto G
}
J=ar-as
o:if J!=0{goto m
}
if p!=0{b=l
e=c
goto b
}
f=2
goto c
a:return 0
u:Fn13385(m,s,l1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
f=2
goto c
t:v=1
k=u
goto h
H:Fn13385(m,t,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
f=2
goto c
d:Q=v
R=w
goto v
i:if l0==t{goto H
}
w=t
goto d
w:S= *_i32(a,uint32(l3))
T=S+4
aH= *_i32(a,uint32(S))
U=T
V=T+aH<<3
goto x
I:if b&1!=0{goto J
}
ax=int32(uint32(p)>>18)
K:f=ax
goto c
b:aw=q+8
if uint32(aw)<uint32(V){q=aw
l=b
c=e
goto y
}
goto I
p:if p==0{b=l
e=av
goto b
}
f=0
goto c
z:a6= *_i64(a,uint32(q))
*_i64(a,uint32(r)+8)=a6
aI=Fn13358(m,l0,l1,l2,r+8)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
switch aI{case 0:av=c
goto p
case 1:goto L
case 2:default:b=1
e=c
goto b
}
if p!=0{b=l
e=c
goto b
}
f=2
goto c
L:base.Wasm_trap_unreachable()
for{}
A:b=l
e=c
goto b
l:aT= *_i32(a,uint32(ao)+4)
i=aT
goto f
e:aP= *(*int32)(unsafe.Add(a,_consts[63]))
ag= *_i32(a,uint32(aP)+260)
h= *_i32(a,uint32(ag)+16)
aQ= *_i32(a,uint32(n)+16)
if h!=aQ{i=n
goto f
}
ah=20
ai=n+ah
aj=ag+ah
if ai==aj{goto M
}
if h==0{goto q
}
C=ai
D=aj
ak=h
N:aR=int32(*_u8(a,uint32(C)))
al=int32(*_u8(a,uint32(aR)+uint32(_consts[39])))
aS=int32(*_u8(a,uint32(D)))
am=int32(*_u8(a,uint32(aS)+uint32(_consts[39])))
if al==am{goto O
}
F=al-am
r:if F!=0{i=n
goto f
}
ao=l2
goto l
B:A=0
goto k
j:A=base.B2i32(uint32(g)<uint32(g))-base.B2i32(uint32(g)<uint32(g))
goto k
D:z=1
af=ac-z
if af!=0{x=x+z
y=y+z
ac=af
goto C
}
goto j
M:F=0
goto r
q:F=base.B2i32(uint32(h)<uint32(h))-base.B2i32(uint32(h)<uint32(h))
goto r
O:E=1
an=ak-E
if an!=0{C=C+E
D=D+E
ak=an
goto N
}
goto q
m:if c==0{goto P
}
d=c
Q:au=1
K=Fn13355(m,l2,i,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if d==0{b=au
e=d
goto b
}
if K==0{b=au
e=d
goto b
}
a0=Fn13356(m,d,K)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{av=d
goto p
}
Fn13385(m,d,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn13385(m,K,i)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if p!=0{b=l
e=d
goto b
}
f=2
goto c
E:J=0
goto o
n:J=base.B2i32(uint32(j)<uint32(j))-base.B2i32(uint32(j)<uint32(j))
goto o
G:I=1
at=aq-I
if at!=0{G=G+I
H=H+I
aq=at
goto F
}
goto n
P:aX=Fn13355(m,l0,l1,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
d=aX
goto Q
J:ax= -1
goto K
}
func Fn13481(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,b,r,s,t,g,u,v,w,x,y,z,A,B,C,D int32
var E,F,G,e,c,H,h,I,J,i,K,j,L,N,k,O int32
var P,Q,d,R,S,T,U,V,l,W,X,Y,f,n,Z,aa int32
var ab,o int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,p,al,am,an,ao,ap int64
_,_,_,_,_,_,_=u,v,w,y,z,B,O
q=m.G0
b=q-160
m.G0=b
r= *_i32(a,uint32(l0)+16)
if r==0{goto c
}
*_i32(a,uint32(b)+8)=l0
s=int32(*_u8(a,uint32(l0)+4))
if s&64!=0{goto d
}
t= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=t+1
g=262
e: *_i32(a,uint32(b)+16)=g
ac= *(*int64)(unsafe.Add(a,_consts[64]))
*_i64(a,uint32(b)+24)=ac
ad= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(b)+32)=ad
ae= *(*int64)(unsafe.Add(a,_consts[66]))
*_i64(a,uint32(b)+40)=ae
u=28094044
af= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(b)+52)=af
ag= *(*int64)(unsafe.Add(a,_consts[68]))
*_i64(a,uint32(b)+60)=ag
*(*int32)(unsafe.Add(a,_consts[69]))=0
*(*int64)(unsafe.Add(a,_consts[70]))=0
*(*int32)(unsafe.Add(a,_consts[67]))=4
ah= *(*int64)(unsafe.Add(a,_consts[71]))
*_i64(a,uint32(b)+96)=ah
v=28094080
ai= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(b)+88)=ai
*(*int32)(unsafe.Add(a,_consts[73]))=0
*(*int64)(unsafe.Add(a,_consts[74]))=0
*(*int32)(unsafe.Add(a,_consts[72]))=8
w=28094076
x= *(*int32)(unsafe.Add(a,_consts[75]))
*_i32(a,uint32(b)+84)=x
y=28094068
aj= *(*int64)(unsafe.Add(a,_consts[76]))
*_i64(a,uint32(b)+76)=aj
z=28094060
ak= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(b)+68)=ak
A=0
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(A)
p=0
*(*int64)(unsafe.Add(a,_consts[76]))=p
*(*int64)(unsafe.Add(a,_consts[77]))=p
B=28088588
al= *(*int64)(unsafe.Add(a,_consts[78]))
*(*int32)(unsafe.Add(a,_consts[78]))=0
C= *(*int32)(unsafe.Add(a,_consts[79]))
*_i32(a,uint32(b)+104)=C
D= *(*int32)(unsafe.Add(a,_consts[80]))
*_i32(a,uint32(b)+48)=D
E= *(*int32)(unsafe.Add(a,_consts[81]))
*_i32(a,uint32(b)+116)=E
am= *(*int64)(unsafe.Add(a,_consts[82]))
*_i64(a,uint32(b)+120)=am
an= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(b)+128)=an
ao= *(*int64)(unsafe.Add(a,_consts[84]))
*_i64(a,uint32(b)+136)=ao
ap= *(*int64)(unsafe.Add(a,_consts[85]))
*_i64(a,uint32(b)+144)=ap
F= *(*int32)(unsafe.Add(a,_consts[86]))
*_i32(a,uint32(b)+152)=F
*_i64(a,uint32(b)+108)=base.I64_rotl(al,int64(32))
G= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(b)+156)=G
e=Fn37997(m,l1)
a=m.M
c=Fn11462(m,(e+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if e!=0{goto f
}
g:I=0
*_u8(a,uint32(e+h))=uint8(I)
Fn13480(m,b+8,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
i= *_i32(a,uint32(c)+4)
if i&64!=0{goto b
}
K= *_i32(a,uint32(c))
j=K-1
*_i32(a,uint32(c))=j
if j!=0{goto b
}
if i&128!=0{goto h
}
Fn11415(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:if uint32(l2)<=2{goto i
}
j:k=0
*(*int32)(unsafe.Add(a,_consts[86]))=k
O=28088613
P=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
Q=1
*(*uint8)(unsafe.Add(a,_consts[88]))=uint8(Q)
d=Fn11454(m,32768)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(d)+8)=0
*(*int32)(unsafe.Add(a,_consts[87]))=d
*_i32(a,uint32(d)+4)=d+32768
*_i32(a,uint32(d))=d+16
S=Fn13464(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto k
}
l=k
l:W= *(*int32)(unsafe.Add(a,_consts[86]))
Fn11670(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[87]))
f=Y
m:n= *_i32(a,uint32(f)+8)
Fn11415(m,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if n!=0{f=n
goto m
}
*(*uint8)(unsafe.Add(a,_consts[88]))=uint8(P)
Fn13469(m,b+24)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn13803(m,b+8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
o=l
n:m.G0=b+160
return o
c:o=0
goto n
d:g=6
goto e
a:return 0
f:base.MemoryCopy(m,h,l1,e)
goto g
h:Fn38023(m,c)
a=m.M
goto b
i:N=int32(*_u8(a,uint32(l2)+uint32(_consts[89])))
*(*int32)(unsafe.Add(a,_consts[80]))=N
goto j
k:U=Fn13478(m,4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l=U
goto l
}
func Fn13523(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var e,f,g,c,a,h,d,i int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
c= *(*int32)(unsafe.Add(b,uint32(l0)))
if c!=0{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:a=c
d:m.T0[l1].(func(*base.Module,int32,int32))(m,a+8,l2)
b=m.M
h=m.ExcPending
if h!=0{goto e
}
d= *(*int32)(unsafe.Add(b,uint32(a)))
if d!=0{a=d
goto d
}
goto c
e:return
}
func Fn14066(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,l,n,o,I,b,j,J,K,p,L,N,q,f,O int32
var c,P,r,g,Q,s,R,k,t,u,v,w,S,h,x,y int32
var T,z,U,i,V,W,X int32
var d,Y,Z,aa,ab,A,e,B,C,D,E,F,ac,ad,ae,af int64
G=base.B2i32(l0<0)
if l0<0{goto e
}
H= *(*int32)(unsafe.Add(a,_consts[93]))
if H<=l0{goto e
}
l= *(*int32)(unsafe.Add(a,_consts[94]))
if l==0{goto h
}
n=l+l0*20
o= *_i32(a,uint32(n))
if 0<=o{b=o
goto a
}
I=int32(*_u8(a,uint32(n)+8))
if I!=1{b=l0
goto a
}
*(*int32)(unsafe.Add(a,_consts[43]))=8
return-1
a:j=0
if b<j{f=j
goto d
}
J= *(*int32)(unsafe.Add(a,_consts[90]))
if J<=b{f=j
goto d
}
K= *(*int32)(unsafe.Add(a,_consts[91]))
p=K+b*12
L=int32(*_u8(a,uint32(p)))
if L!=1{f=j
goto d
}
N=int32(*_u8(a,uint32(p)+2))
if N!=0{goto i
}
q=1
j:f=q
d:if f==0{goto k
}
base.MemoryFill(m,l1,int32(0),int32(144))
*_i32(a,uint32(l1)+56)=4096
*_i64(a,uint32(l1)+16)=1
if f==2{goto l
}
z=49536
m: *_i32(a,uint32(l1)+24)=z
n:return 0
e:if G==0{b=l0
goto a
}
return-1
h:b=l0
goto a
b:if 2<uint32(b){goto n
}
U=m.G0
i=U-16
m.G0=i
V=m.Gophper.Stdio_stat(m,b,i)
a=m.M
if V==0{goto o
}
X=int32(*_u8(a,uint32(l1)+25))
if X&240!=0{goto f
}
*_i32(a,uint32(l1)+24)=4480
f:m.G0=i+16
return 0
i:q=2
goto j
k:O=m.G0
c=O+ -64
m.G0=c
P=m.Wasi_snapshot_preview1.Fd_filestat_get(m,b,c)
a=m.M
r=P&65535
if r!=0{goto p
}
d=0
*_i64(a,uint32(l1)+24)=d
Y= *_i64(a,uint32(c)+24)
*_i64(a,uint32(l1)+16)=Y
Z= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l1)+8)=Z
aa= *_i64(a,uint32(c))
*_i64(a,uint32(l1))=aa
*_i64(a,uint32(l1)+32)=d
*_i64(a,uint32(l1)+40)=d
*_i64(a,uint32(l1)+56)=d
ab= *_i64(a,uint32(c)+32)
*_i64(a,uint32(l1)+48)=ab
*_i64(a,uint32(l1)+64)=d
g=0
*_i32(a,uint32(l1)+100)=g
*_i32(a,uint32(l1)+84)=g
A= *_i64(a,uint32(c)+56)
e=1000000000
B=base.I64_div_u_s(A,e)
*_i64(a,uint32(l1)+104)=B
C= *_i64(a,uint32(c)+48)
D=base.I64_div_u_s(C,e)
*_i64(a,uint32(l1)+88)=D
E= *_i64(a,uint32(c)+40)
F=base.I64_div_u_s(E,e)
*_i64(a,uint32(l1)+72)=F
ac=E-F*e
*_u32(a,uint32(l1)+80)=uint32(ac)
ad=C-D*e
*_u32(a,uint32(l1)+96)=uint32(ad)
ae=A-B*e
*_u32(a,uint32(l1)+112)=uint32(ae)
*_i32(a,uint32(l1)+140)=g
*_i64(a,uint32(l1)+132)=d
*_i64(a,uint32(l1)+124)=d
*_i64(a,uint32(l1)+116)=d
Q=int32(*_u8(a,uint32(c)+16))
s=(Q-2)&255
if 5<uint32(s){k=g
goto g
}
R=int32(*_u16(a,uint32(s<<1)+uint32(_consts[92])))
*_i32(a,uint32(l1+24))=R
k=g
g:m.G0=c- -64
if k!=0{goto q
}
t= *(*int32)(unsafe.Add(a,_consts[93]))
if t<=b{h=b
goto c
}
u= *(*int32)(unsafe.Add(a,_consts[94]))
if u==0{h=b
goto c
}
v=u+b*20
w= *_i32(a,uint32(v))
if 0<=w{h=w
goto c
}
S=int32(*_u8(a,uint32(v)+8))
if S!=1{h=b
goto c
}
*(*int32)(unsafe.Add(a,_consts[43]))=8
goto b
p: *(*int32)(unsafe.Add(a,_consts[43]))=r
k= -1
goto g
q:return-1
c:if t<=h{goto b
}
x= *(*int32)(unsafe.Add(a,_consts[94]))
if x==0{goto b
}
y= *_i32(a,uint32(x+h*20)+12)
if y==0{goto b
}
Fn14103(m,y,l1,1)
a=m.M
T=m.ExcPending
if T==0{return 0
}
return 0
l:z=4480
goto m
o:W= *_i32(a,uint32(i))
*_i32(a,uint32(l1)+24)=W
af= *_i64(a,uint32(i)+4)
*_i64(a,uint32(l1)+28)=af
goto f
}
func Fn14818(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,W,X,C,e,n,o,D,f,b,Y,p,Z,E,F,aa int32
var q,ab,G,g,H,I,r,ac,s,ad,J,h,ae,af,K,ag int32
var L,t,i,N,u,ah,v,w,x,O,P,j,c,ai,y,aj int32
var Q,R,ak,z,al,S,k,T,U,A,am,B,an,V,l,ao int32
var ap,aq,ar int32
var as,at,au,av,aw int64
d=0
W= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0)+40)=W
as= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l0)+32)=as
at= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+24)=at
au= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=au
av= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=av
aw= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=aw
if l2!=0{goto d
}
e:af= *_i32(a,uint32(l1)+36)
if af==0{goto c
}
K= *_i32(a,uint32(l1)+40)
if base.B2i32(uint32(l2)<=uint32(K))&base.B2i32(uint32(K)<uint32(l3))==0{goto f
}
ag= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=ag-l2
c:L= *_i32(a,uint32(l1))
t=3
i=L+l2<<(uint(t)%32)
*_i32(a,uint32(l0))=i
N= *_i32(a,uint32(l1))
u=N+l3<<(uint(t)%32)
*_i32(a,uint32(l0)+4)=u
ah= *_i32(a,uint32(l1)+4)
if(ah-N)>>(uint(t)%32)!=l3{goto g
}
h:ap= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=ap+l2
aq= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aq+l2
ar= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=ar+l2
return
d:X= *_i32(a,uint32(l1))
C=X+l2<<3
e= *_i32(a,uint32(l0))
if C==e{goto i
}
n= *_i32(a,uint32(l0)+40)
o=C-e
if o!=8{goto j
}
I=d
r=d
k:ac=int32(*_u16(a,uint32(e+r<<3)+4))
s=I+ac
if r!=n{h=s
goto a
}
ad= *_i32(a,uint32(l0)+36)
if ad==1{goto l
}
J=s
m:h=J
a:ae= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ae+h
goto e
i:h=d
goto a
j:D=d
f=e+12
b=0
n:Y=int32(*_u16(a,uint32(f-8)))
p=D+Y
if b==n{goto o
}
F=p
p:aa=int32(*_u16(a,uint32(f)))
q=F+aa
if n==b+1{goto q
}
g=q
r:H=b+2
if H!=o>>3&-2{D=g
f=f+16
b=H
goto n
}
if o&8==0{h=g
goto a
}
I=g
r=b+2
goto k
o:Z= *_i32(a,uint32(l0)+36)
if Z==1{goto s
}
E=p
t:F=E
goto p
s:E=p+65536
goto t
q:ab= *_i32(a,uint32(l0)+36)
if ab==1{goto u
}
G=q
v:g=G
goto r
u:G=q+65536
goto v
l:J=s+65536
goto m
f: *_i32(a,uint32(l0)+36)=0
goto c
g:if u==i{goto w
}
v= *_i32(a,uint32(l0)+40)
w=0
x=u-i
if x!=8{goto x
}
U=w
A=w
y:am=int32(*_u16(a,uint32(i+A<<3)+4))
B=U+am
if A!=v{l=B
goto b
}
an= *_i32(a,uint32(l0)+36)
if an==1{goto z
}
V=B
A:l=V
b:ao= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+12)=ao+l
goto h
w:l=0
goto b
x:O=3
P=w
j=l2<<(uint(O)%32)+L+12
c=0
B:ai=int32(*_u16(a,uint32(j-8)))
y=P+ai
if c==v{goto C
}
R=y
D:ak=int32(*_u16(a,uint32(j)))
z=R+ak
if v==c+1{goto E
}
k=z
F:T=c+2
if T!=x>>(uint(O)%32)&-2{P=k
j=j+16
c=T
goto B
}
if x&8==0{l=k
goto b
}
U=k
A=c+2
goto y
C:aj= *_i32(a,uint32(l0)+36)
if aj==1{goto G
}
Q=y
H:R=Q
goto D
G:Q=y+65536
goto H
E:al= *_i32(a,uint32(l0)+36)
if al==1{goto I
}
S=z
J:k=S
goto F
I:S=z+65536
goto J
z:V=B+65536
goto A
}
func Fn14975(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var H,e,b,q,r,I,J,s,t,K,u,v,l,w,L,x int32
var N,y,z,n,i,o,p,c,A,O,P,Q,j,d,B,C int32
var f int32
var g,R,D,E,S,T,U,V,h,k,F,G int64
H=m.G0
e=H-16
if l1!=0{goto e
}
if l2!=0{return-1
}
e:if l3!=0{goto f
}
b=5
g:if uint32(l2)<uint32(b){goto h
}
g=0
*_i64(a,uint32(l0)+40)=g
*_i64(a,uint32(l0)+32)=g
*_i64(a,uint32(l0)+24)=g
*_i64(a,uint32(l0)+16)=g
*_i64(a,uint32(l0)+8)=g
*_i64(a,uint32(l0))=g
if l3==1{goto d
}
s= *_i32(a,uint32(l1))
if s== -47205080{goto d
}
if s&-16!=407710288{goto i
}
t=8
if uint32(l2)<uint32(t){f=t
goto a
}
*_i32(a,uint32(l0)+20)=1
K= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+24)=8
*_i32(a,uint32(l0)+28)=K-407710288
R=int64(*_u32(a,uint32(l1)+4))
*_i64(a,uint32(l0))=R
return 0
a:return f
f:b=1
goto g
h:if l2==0{f=b
goto a
}
if l3==1{f=b
goto a
}
*_i32(a,uint32(e)+12)= -47205080
q=0
r=base.B2i32(l2==q)
if r==q{goto j
}
k:I= *_i32(a,uint32(e)+12)
if I== -47205080{f=b
goto a
}
*_i32(a,uint32(e)+12)=407710288
if r==0{goto l
}
m:J= *_i32(a,uint32(e)+12)
if J&-16==407710288{f=b
goto a
}
return-10
j:base.MemoryCopy(m,e+12,l1,l2)
goto k
l:base.MemoryCopy(m,e+12,l1,l2)
goto m
d:u=l1+b
v=u-1
l=int32(*_u8(a,uint32(v)))
w=2
L= *_i32(a,uint32(l&3<<(uint(w)%32))+uint32(_consts[95]))
x=int32(uint32(l)>>6)
N= *_i32(a,uint32(x<<(uint(w)%32))+uint32(_consts[96]))
y=int32(uint32(l&32)>>5)
z=0
n=L+b+N+base.B2i32(y==z)+y&base.B2i32(x==z)
if uint32(l2)<uint32(n){goto n
}
*_i32(a,uint32(l0)+24)=n
i=int32(*_u8(a,uint32(v)))
if i&8!=0{goto o
}
o=i&32
if o==0{goto p
}
c=b
E=0
q:A=i&3
switch A-1{case 0:goto r
case 1:goto s
case 2:goto t
default:j=A
d=c
}
c:B=1
switch int32(uint32(i)>>6)-B{case 0:goto u
case 1:goto v
case 2:goto w
default:}
if o==0{h= -1
goto b
}
S=int64(*_u8(a,uint32(l1+d)))
h=S
b: *_i32(a,uint32(l0)+32)=int32(uint32(i)>>2)&B
*_i32(a,uint32(l0)+28)=j
*_i64(a,uint32(l0))=h
C=0
*_i32(a,uint32(l0)+20)=C
if o!=0{goto x
}
k=E
y: *_i64(a,uint32(l0)+8)=k
F=131072
if uint64(F)<=uint64(k){goto z
}
G=k
A: *_u32(a,uint32(l0)+16)=uint32(G)
f=C
goto a
i:return-10
n:return n
o:return-14
p:p=int32(*_u8(a,uint32(u)))
if!(167<uint32(p)){D=int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>3)+10))%64)
c=b+1
E=base.I64_extend_i32_u(p&7)*int64(uint64(D)>>3)+D
goto q
}
return-16
t:Q= *_i32(a,uint32(l1+c))
j=Q
d=c+4
goto c
s:P=int32(*_u16(a,uint32(l1+c)))
j=P
d=c+2
goto c
r:O=int32(*_u8(a,uint32(l1+c)))
j=O
d=c+1
goto c
w:V= *_i64(a,uint32(l1+d))
h=V
goto b
v:U=int64(*_u32(a,uint32(l1+d)))
h=U
goto b
u:T=int64(*_u16(a,uint32(l1+d)))
h=T+256
goto b
x:k=h
goto y
z:G=F
goto A
}
func Fn14988(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var R,p,d,z,e,S,j,A,T,B,C,aV,U,V,W,X int32
var l,q,Y,Z,aa,ab,u,k,ac,ad,ae,D,E,af,aW,F int32
var ag,ah,ai,aj,ak,f,g,aX,al,aY,am,aZ,an,a0,ao,a1 int32
var ap,a2,aq,a3,ar,a4,as,at,au,v,av,aw,ax,r,b,h int32
var w,G,H,a5,ay,az,aA,a6,a7,a8,a9,aB,ba,aC,bb,bc int32
var x,I,aD,i,c,aE,J,K,aF,aG,s,n,aH,aI,aJ,aK int32
var aL,L,N,aM,aN,o,t,aO,aP,aQ,aR,O,aS,P,Q,bd int32
var aT,aU,y int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt int64
var bu,bv,bw,bx,by int64
R= -70
p= *_i32(a,uint32(l3)+4)
d= *_i32(a,uint32(l3))
z=p+d
if uint32(l1-l0)<uint32(z){y=R
goto b
}
e= *_i32(a,uint32(l4))
if uint32(l5-e)<uint32(d){goto f
}
S=e+d
if uint32(S)<uint32(l0+z){y=R
goto b
}
j=l0+d
A= *_i32(a,uint32(l3)+8)
if 8<=uint32(d){goto g
}
h:if d==0{goto c
}
B=l0
C=e
i:aV=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(B))=uint8(aV)
U=1
V=B+U
if uint32(V)<uint32(j){B=V
C=C+U
goto i
}
c:au=j-A
*_i32(a,uint32(l4))=S
if uint32(A)<=uint32(j-l6){goto j
}
if uint32(j-l7)<uint32(A){y= -20
goto b
}
v=au-l6
av=l8+v
aw=v+p
if aw<=0{goto k
}
ax=0-v
if ax!=0{goto l
}
m:r=aw
b=j-v
h=l6
n:w=b+r
if uint32(r)<=7{goto o
}
aA=b-h
if uint32(aA)<=7{goto p
}
bk= *_i64(a,uint32(h))
*_i64(a,uint32(b))=bk
x=h
q:I=8
aD=r-I
i=x+I
c=b+I
if uint32(w)<=uint32(l2){goto r
}
if uint32(l2)<uint32(c){goto s
}
aL=l2-c
if c-i<=15{goto t
}
bt= *_i64(a,uint32(i))
bu= *_i64(a,uint32(i)+8)
*_i64(a,uint32(c)+8)=bu
*_i64(a,uint32(c))=bt
if uint32(aL)<17{goto d
}
o=b+24
t=x+40
u:aO=16
aP=t-aO
bv= *_i64(a,uint32(aP))
bw= *_i64(a,uint32(aP)+8)
*_i64(a,uint32(o)+8)=bw
*_i64(a,uint32(o))=bv
bx= *_i64(a,uint32(t))
by= *_i64(a,uint32(t)+8)
*_i64(a,uint32(o+24))=by
*_i64(a,uint32(o+aO))=bx
aQ=32
aR=o+aQ
if uint32(aR)<uint32(l2){o=aR
t=t+aQ
goto u
}
d:O=l2
aS=i+aL
v:if uint32(w)<=uint32(O){goto a
}
P=O
Q=aS
w:bd=int32(*_u8(a,uint32(Q)))
*_u8(a,uint32(P))=uint8(bd)
aT=1
aU=P+aT
if uint32(aU)<uint32(w){P=aU
Q=Q+aT
goto w
}
a:y=z
b:return y
f:return-20
x:if d<32{goto y
}
if 4294967264<uint32(T){goto z
}
be= *_i64(a,uint32(e))
bf= *_i64(a,uint32(e)+8)
*_i64(a,uint32(l0)+8)=bf
*_i64(a,uint32(l0))=be
W=32
X=d-W
if 49<=uint32(d){goto A
}
B:u=e+X
k=j-W
e:ac=l0+d
ad=ac-k
ae=ad&7
if ae==0{goto C
}
D=k
E=u
af=ae
D:aW=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(D))=uint8(aW)
F=1
ag=D+F
ah=E+F
ai=af-F
if ai!=0{D=ag
E=ah
af=ai
goto D
}
aj=ag
ak=ah
E:if 4294967288<uint32(k-ac){goto c
}
f=aj
g=ak
F:aX=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(f))=uint8(aX)
al=1
aY=int32(*_u8(a,uint32(g+al)))
*_u8(a,uint32(f+al))=uint8(aY)
am=2
aZ=int32(*_u8(a,uint32(g+am)))
*_u8(a,uint32(f+am))=uint8(aZ)
an=3
a0=int32(*_u8(a,uint32(g+an)))
*_u8(a,uint32(f+an))=uint8(a0)
ao=4
a1=int32(*_u8(a,uint32(g+ao)))
*_u8(a,uint32(f+ao))=uint8(a1)
ap=5
a2=int32(*_u8(a,uint32(g+ap)))
*_u8(a,uint32(f+ap))=uint8(a2)
aq=6
a3=int32(*_u8(a,uint32(g+aq)))
*_u8(a,uint32(f+aq))=uint8(a3)
ar=7
a4=int32(*_u8(a,uint32(g+ar)))
*_u8(a,uint32(f+ar))=uint8(a4)
as=8
at=f+as
if at!=ad+k{f=at
g=g+as
goto F
}
goto c
g:T=l0-e
if T< -7{goto x
}
goto h
y:u=e
k=l0
goto e
z:u=e
k=l0
goto e
A:l=l0+16
q=e+32
G:Y=16
Z=q-Y
bg= *_i64(a,uint32(Z))
bh= *_i64(a,uint32(Z)+8)
*_i64(a,uint32(l)+8)=bh
*_i64(a,uint32(l))=bg
bi= *_i64(a,uint32(q))
bj= *_i64(a,uint32(q)+8)
*_i64(a,uint32(l+24))=bj
*_i64(a,uint32(l+Y))=bi
aa=32
ab=l+aa
if uint32(ab)<uint32(l0+X){l=ab
q=q+aa
goto G
}
goto B
C:aj=k
ak=u
goto E
j:r=p
b=j
h=au
goto n
k:if p==0{goto a
}
base.MemoryCopy(m,j,av,p)
goto a
l:base.MemoryCopy(m,j,av,ax)
goto m
o:if r==0{goto a
}
G=b
H=h
H:a5=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(G))=uint8(a5)
ay=1
az=G+ay
if uint32(az)<uint32(w){G=az
H=H+ay
goto H
}
goto a
p:a6=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(b))=uint8(a6)
a7=int32(*_u8(a,uint32(h)+1))
*_u8(a,uint32(b)+1)=uint8(a7)
a8=int32(*_u8(a,uint32(h)+2))
*_u8(a,uint32(b)+2)=uint8(a8)
a9=int32(*_u8(a,uint32(h)+3))
*_u8(a,uint32(b)+3)=uint8(a9)
aB=aA<<2
ba= *_i32(a,uint32(aB)+uint32(_consts[97]))
aC=h+ba
bb= *_i32(a,uint32(aC))
*_i32(a,uint32(b)+4)=bb
bc= *_i32(a,uint32(aB)+uint32(_consts[98]))
x=aC-bc
goto q
r:aE=c+aD
if c-i<=15{goto I
}
bm= *_i64(a,uint32(i))
bn= *_i64(a,uint32(i)+8)
*_i64(a,uint32(c)+8)=bn
*_i64(a,uint32(c))=bm
if uint32(aD)<17{goto a
}
s=x+40
n=b+24
J:aH=16
aI=s-aH
bo= *_i64(a,uint32(aI))
bp= *_i64(a,uint32(aI)+8)
*_i64(a,uint32(n)+8)=bp
*_i64(a,uint32(n))=bo
bq= *_i64(a,uint32(s))
br= *_i64(a,uint32(s)+8)
*_i64(a,uint32(n+24))=br
*_i64(a,uint32(n+aH))=bq
aJ=32
aK=n+aJ
if uint32(aK)<uint32(aE){s=s+aJ
n=aK
goto J
}
goto a
I:J=c
K=i
K:bl= *_i64(a,uint32(K))
*_i64(a,uint32(J))=bl
aF=8
aG=J+aF
if uint32(aG)<uint32(aE){J=aG
K=K+aF
goto K
}
goto a
s:O=c
aS=i
goto v
t:L=c
N=i
L:bs= *_i64(a,uint32(N))
*_i64(a,uint32(L))=bs
aM=8
aN=L+aM
if uint32(aN)<uint32(l2){L=aN
N=N+aM
goto L
}
goto d
goto d
}
func Fn16107(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var H,g,c,I,l,J,K,i,L,n,N,d,O,P,Q,h int32
var R,S,e,T,U,o,V,W,f,X,Y,Z,aa,ab,ac,ad int32
var ae,p,af,ag,q,ah,j,ai,aj,ak,r,s,al,am,t,an int32
var ao,u,v,ap,aq,w,ar,as,x,at,y,au,av,aw,ax,ay int32
var z,A,az,aA,B,aB,aC,aD,k,C,aE,D,E,aF,aG,F int32
var aH,aI,G,aJ,b int32
_,_,_,_=O,T,X,ac
H=m.G0
g=H-48
m.G0=g
c= -1
if l0==0{b=c
goto b
}
if l1==0{b=c
goto b
}
I=int32(*_u8(a,uint32(l1)))
if I==0{b=c
goto b
}
l= *_i32(a,uint32(l0)+4)
if l==0{goto e
}
J= *_i32(a,uint32(l))
K= *_i32(a,uint32(J))
i=K
f:if i==0{goto c
}
if i==0{goto g
}
L= *_i32(a,uint32(i)+8)
n=L
h:if n==0{goto c
}
N= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(g)+32)=9832602
d=0
O=Fn15158(m,d,d,d,N,d,25,1,3,d,d,d,d,d,8635152,g+32)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b=c
b:m.G0=g+48
return b
c:Q= *(*int32)(unsafe.Add(a,_consts[99]))
h=m.T0[Q].(func(*base.Module,int32)int32)(m,8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if h==0{goto i
}
o=Fn15578(m,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(h))=o
if o==0{goto j
}
*_i32(a,uint32(h)+4)=7
ab= *_i32(a,uint32(l0)+4)
ac=Fn15480(m,ab,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0))
p=Fn15573(m,ae,9609053)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if p<0{b=c
goto b
}
ag= *_i32(a,uint32(l0))
q=Fn15573(m,ag,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if q<0{b=c
goto b
}
j=q+p
if l2!=0{goto k
}
if l3==0{goto l
}
ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(l0)+16)
if ay!=0{goto m
}
z=9718121
n:A=Fn15539(m,ax,1,z)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if A<0{b=c
goto b
}
aA= *_i32(a,uint32(l0))
B=Fn15573(m,aA,9608264)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if B<0{b=c
goto b
}
C=j+A+B
o:aE= *_i32(a,uint32(l0))
D=l0+28
E=Fn15539(m,aE,1,D)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if E<0{b=c
goto b
}
aG= *_i32(a,uint32(l0))
F=Fn15573(m,aG,l3)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if F<0{b=c
goto b
}
aI= *_i32(a,uint32(l0))
G=Fn15539(m,aI,1,D)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if G<0{b=c
goto b
}
b=C+E+F+G
goto b
e:i=0
goto f
g:n=0
goto h
a:return 0
i:S= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(g))=9830702
e=0
T=Fn15158(m,e,e,e,S,e,25,2,3,e,e,e,e,e,8635152,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b=c
goto b
j:W= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(g)+16)=9830702
f=0
X=Fn15158(m,f,f,f,W,f,25,2,3,f,f,f,f,f,8635152,g+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[Z].(func(*base.Module,int32))(m,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=c
goto b
d:if k<0{b=c
goto b
}
C=j+s+t+v+w+x+k
goto o
p:aC=Fn15539(m,y,1,9718121)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
k=aC
goto d
k:if l3==0{goto q
}
aj= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(l0)+16)
if ak!=0{goto r
}
r=9718121
s:s=Fn15539(m,aj,1,r)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if s<0{b=c
goto b
}
am= *_i32(a,uint32(l0))
t=Fn15573(m,am,9609297)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if t<0{b=c
goto b
}
ao= *_i32(a,uint32(l0))
u=l0+28
v=Fn15539(m,ao,1,u)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if v<0{b=c
goto b
}
aq= *_i32(a,uint32(l0))
w=Fn15573(m,aq,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if w<0{b=c
goto b
}
as= *_i32(a,uint32(l0))
x=Fn15539(m,as,1,u)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if x<0{b=c
goto b
}
y= *_i32(a,uint32(l0))
au= *_i32(a,uint32(l0)+16)
if au==0{goto p
}
av=Fn15573(m,y,9718041)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
k=av
goto d
q:Fn16086(m,l0,1,9833014)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b=c
goto b
r:r=9843598
goto s
l:b=j
goto b
m:z=9843598
goto n
}
func Fn16190(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,H,I,g,J,h,x,K,p,L,N,i,q,y,r,s int32
var O,z,t,P,j,Q,R,S,T,U,V,A,u,B,k,W int32
var C,v,X,l,Y,Z,aa,ab,ac,D,E,ad,w,F,ae,f int32
var af,ag,n,ah,ai,aj,c,ak,G,al int32
var am,an,ao,d,ap,aq,ar,as,o,e float64
b=0
H= *_i32(a,uint32(l3))
switch H-1{case 0,8:goto h
default:G=b
}
i:Fn16142(m,l4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return G
h:I= *_i32(a,uint32(l4))
switch I-1{case 0,8:goto j
default:c=b
}
b:Fn16142(m,l3)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
G=c
goto i
j:g= *_i32(a,uint32(l3)+4)
if g==0{c=b
goto b
}
J= *_i32(a,uint32(g))
if J<=0{c=b
goto b
}
h= *_i32(a,uint32(l4)+4)
if h==0{c=b
goto b
}
x= *_i32(a,uint32(h))
if x<=0{c=b
goto b
}
K= *(*int32)(unsafe.Add(a,_consts[99]))
p=m.T0[K].(func(*base.Module,int32)int32)(m,x<<3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if p!=0{goto k
}
*_i32(a,uint32(l0)+8)=15
n= *_i32(a,uint32(l0)+12)
if n==0{goto l
}
ah= *_i32(a,uint32(n)+132)
ai= *_i32(a,uint32(n)+128)
Fn15147(m,ah,0,ai,12,n+136)
a=m.M
aj=m.ExcPending
if aj==0{c=b
goto b
}
a:return 0
k:N= *_i32(a,uint32(g))
if N<=0{f=b
goto d
}
i=0
q=base.B2i32(l2!=i)
y=base.B2i32(l1==i)
r=i
s=b
m:O= *_i32(a,uint32(g)+8)
z= *_i32(a,uint32(O+s<<2))
if z==0{goto n
}
t=Fn15408(m,z)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if t==0{goto o
}
ao=Fn16149(m,t)
a=m.M
T= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[T].(func(*base.Module,int32))(m,t)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=ao
f:if base.F64_ne(d,d)!=0{goto p
}
V= *_i32(a,uint32(h))
if V<=0{w=1
goto e
}
A=0
u=A
B=A
k=p
q:if r!=0{goto r
}
W= *_i32(a,uint32(h)+8)
C= *_i32(a,uint32(W+u))
if C==0{goto s
}
v=Fn15408(m,C)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if v==0{goto t
}
as=Fn16149(m,v)
a=m.M
ab= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[ab].(func(*base.Module,int32))(m,v)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
o=as
g: *_f64(a,uint32(k))=o
e=o
u:if base.F64_ne(e,e)!=0{goto c
}
if q&base.B2i32(l1!=i)!=0{goto v
}
if y|q==0{goto w
}
if y&q==0{goto x
}
if base.F64_lt(e,d)==0{goto c
}
f=1
d:af= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[af].(func(*base.Module,int32))(m,p)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=f
goto b
y:f=0
goto d
n:am= *(*float64)(unsafe.Add(a,_consts[101]))
d=am
goto f
o: *_i32(a,uint32(l0)+8)=15
j= *_i32(a,uint32(l0)+12)
if j!=0{goto z
}
A:an= *(*float64)(unsafe.Add(a,_consts[101]))
d=an
goto f
z:Q= *_i32(a,uint32(j)+132)
R= *_i32(a,uint32(j)+128)
Fn15147(m,Q,0,R,12,j+136)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto A
e:F=s+1
ae= *_i32(a,uint32(g))
if F<ae{r=w
s=F
goto m
}
goto y
p:w=r
goto e
B:w=D
goto e
r:ap= *_f64(a,uint32(k))
e=ap
goto u
s:aq= *(*float64)(unsafe.Add(a,_consts[101]))
o=aq
goto g
t: *_i32(a,uint32(l0)+8)=15
l= *_i32(a,uint32(l0)+12)
if l!=0{goto C
}
D:ar= *(*float64)(unsafe.Add(a,_consts[101]))
o=ar
goto g
C:Y= *_i32(a,uint32(l)+132)
Z= *_i32(a,uint32(l)+128)
Fn15147(m,Y,0,Z,12,l+136)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto D
c:D=1
E=B+D
ad= *_i32(a,uint32(h))
if E<ad{u=u+4
B=E
k=k+8
goto q
}
goto B
v:if base.F64_gt(e,d)==0{goto c
}
f=1
goto d
w:if base.F64_ge(e,d)==0{goto c
}
f=1
goto d
x:if l1|l2!=0{goto c
}
if base.F64_le(e,d)==0{goto c
}
f=1
goto d
l:c=b
goto b
}
func Fn16922(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,e,r,s,D,i,E,F,j,G,H,I,t,f,J,g int32
var u,K,L,v,N,k,O,l,h,P,Q,R,w,x,b,S int32
var T,n,U,V,W,o,X,d,Y,Z,aa,p,ab,y,ac,ad int32
var q,ae,af,z,A,ag,ah,ai,aj,B,ak,al,am,an,c int32
_=am
C=m.G0
e=C-16
m.G0=e
r= *_i32(a,uint32(l2)+8)
if r!=0{goto d
}
e:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9121391,3303,8419306)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j=0
Fn16899(m,l0,50,329,j,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=j
b:m.G0=e+16
return c
f:H= *_i32(a,uint32(l0)+2120)
Fn18829(m,H,9121391,3308)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i64(a,uint32(l0)+2120)=0
t= *_i32(a,uint32(l0)+2128)
if t==0{goto g
}
g=t
h:u= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(u)+116)
L=int32(*_u8(a,uint32(K)+40))
if L&8!=0{goto c
}
v= *_i32(a,uint32(u))
if v<772{goto c
}
if v!=65536{goto i
}
c:if g!=0{goto j
}
k:Fn19451(m,g,10557)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
k=Fn19435(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if k!=0{goto l
}
m: *_i32(a,uint32(l0)+2128)=k
i:l= *_i32(a,uint32(l2)+8)
if l==0{c=1
goto b
}
if 3<=uint32(l){goto n
}
o:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9121391,3326,8419306)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
n=0
Fn16899(m,l0,50,159,n,n)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=n
goto b
d:s= *_i32(a,uint32(l2))
D=int32(*_u8(a,uint32(s)))
i=1
*_i32(a,uint32(l2)+8)=r-i
*_i32(a,uint32(l2))=s+i
if D==i{goto f
}
goto e
a:return 0
g:f=Fn19435(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if f!=0{goto p
}
q: *_i32(a,uint32(l0)+2128)=f
g=f
goto h
p: *_i32(a,uint32(f)+24)=10892
goto q
j: *_i32(a,uint32(g)+24)=10892
goto k
l: *_i32(a,uint32(k)+24)=10892
goto m
r:if b==0{goto s
}
d=Fn18826(m,b,9121391,3335)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if d==0{goto t
}
y= *_i32(a,uint32(l2)+8)
if uint32(y)<uint32(b){goto u
}
z= *_i32(a,uint32(l2))
if b!=0{goto v
}
w: *_i32(a,uint32(l2)+8)=y-b
*_i32(a,uint32(l2))=b+z
*_i32(a,uint32(e)+12)=d
A=Fn19086(m,e+12,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn18829(m,d,9121391,3347)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if A==0{goto x
}
al= *_i32(a,uint32(l0)+2128)
am=Fn19443(m,al,A,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c=1
goto b
n:h= *_i32(a,uint32(l2))
P=int32(*_u8(a,uint32(h)+2))
Q=int32(*_u8(a,uint32(h)+1))
R=int32(*_u8(a,uint32(h)))
w=3
x=l-w
*_i32(a,uint32(l2)+8)=x
*_i32(a,uint32(l2))=h+w
b=P|(Q<<8|R<<16)
if x==b{goto r
}
goto o
s:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9121391,3331,8419306)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
o=0
Fn16899(m,l0,50,240,o,o)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=o
goto b
t:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9121391,3336,8419306)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
p=0
Fn16899(m,l0,80,524303,p,p)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c=p
goto b
u:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9121391,3341,8419306)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
q=0
Fn16899(m,l0,50,159,q,q)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn18829(m,d,9121391,3342)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c=q
goto b
v:base.MemoryCopy(m,d,z,b)
goto w
x:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9121391,3350,8419306)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
B=0
Fn16899(m,l0,113,1113,B,B)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=0
goto b
}
func Fn17255(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,d,c,e,E,F,G,H,I,l,i,J,K,L,N,O int32
var P,n,Q,R,S,T,o,p,q,r,s,t,f,g,u,v int32
var w,h,x,y,U,V,W,X,j,Y,z,Z,aa,ab,ac,ad int32
var ae,af,A,ag,ah,ai,aj,ak,al,am,B,an,ao,ap,aq,C int32
var ar,as,at,k,au,b int32
_,_,_=O,S,V
D=m.G0
d=D-16
m.G0=d
c= *_i32(a,uint32(l0)+40)
e=1
switch l1-e{case 0:goto d
case 1:goto i
case 2:goto e
case 3,4,5,6,9:goto j
case 7:goto k
case 8:goto l
case 10:goto m
case 11:b=e
goto b
default:}
switch l1-106{case 0:goto n
case 1:goto o
case 2:goto p
default:case 22:goto d
case 27:goto e
}
j:b=0
b:m.G0=d+16
return b
q:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9131851,315,8785672)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
k=0
Fn17930(m,32,101,k,k)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b=k
goto b
m:aj=Fn37926(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!= -1{b=e
goto b
}
Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9131851,371,8785672)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
B=0
an= *(*int32)(unsafe.Add(a,_consts[43]))
Fn17930(m,2,an,9555619,B)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9131851,373,8785672)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
C=0
Fn17930(m,32,524290,C,C)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b=B
goto b
l: *_i32(a,uint32(l0)+24)=l2
b=e
goto b
k:ai= *_i32(a,uint32(l0)+24)
b=ai
goto b
o:if l3==0{b=e
goto b
}
*_i32(a,uint32(l3))=c
b=e
goto b
p:Q= *_i32(a,uint32(l0)+24)
if Q!=0{goto r
}
s: *_i32(a,uint32(l0)+24)=l2&1
p=d+12
if l2&2!=0{goto t
}
q=9154951
u:if l2&8!=0{f=q
goto f
}
r=6
s=l2&r
if s==r{f=9510924
goto f
}
if s==0{goto q
}
if l2&4!=0{goto v
}
t=8685424
w:f=t
f:g=0
x:u=p+g
v=f+g
w=int32(*_u8(a,uint32(v)))
if w==0{goto y
}
*_u8(a,uint32(u))=uint8(w)
h=g+1
if 3!=h{g=h
goto x
}
x=p+h
y=f+h
z:U=0
*_u8(a,uint32(x))=uint8(U)
V=Fn37997(m,y)
a=m.M
if l3==0{goto A
}
z=Fn18839(m,l3,d+12)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if z==0{goto B
}
*_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+40)=z
ah= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=ah& -1
b=e
goto b
n:L= *_i32(a,uint32(l0)+24)
if L==0{goto c
}
N= *_i32(a,uint32(l0)+20)
if N==0{goto c
}
if c==0{goto c
}
O=Fn37923(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
c: *_i32(a,uint32(l0)+40)=l3
n=1
*_i32(a,uint32(l0)+20)=n
*_i32(a,uint32(l0)+24)=l2&n
b=e
goto b
e:J=Fn37949(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=J
goto b
i:G= *_i32(a,uint32(c)+68)
if G<0{goto C
}
I=Fn37920(m,c)
a=m.M
l= *_i32(a,uint32(c))
if I==0{i=l
goto g
}
Fn37921(m,c)
a=m.M
i=l
g:b=base.B2i32(int32(uint32(i)>>4)&1!=0)
goto b
d:E=Fn37948(m,c,l2,0)
a=m.M
F=m.ExcPending
if F==0{b=E
goto b
}
a:return 0
C:H= *_i32(a,uint32(c))
i=H
goto g
r:R= *_i32(a,uint32(l0)+20)
if R==0{goto h
}
if c==0{goto h
}
S=Fn37923(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
o=0
*_i32(a,uint32(l0)+28)=o
*_i32(a,uint32(l0)+40)=o
h: *_i32(a,uint32(l0)+20)=0
goto s
t:q=9510941
goto u
v:t=8437053
goto w
y:x=u
y=v
goto z
A:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9131851,329,8785672)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
j=0
Fn17930(m,15,786690,j,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b=j
goto b
B:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9131851,335,8785672)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(d))=l3
*_i32(a,uint32(d)+4)=d+12
ac= *(*int32)(unsafe.Add(a,_consts[43]))
Fn17930(m,2,ac,9523255,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9131851,338,8785672)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
A=0
Fn17930(m,32,524290,A,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b=0
goto b
}
func Fn17368(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,f,bU,bV,bW,bX,t,as,Q,d,R,bY,u,v,at int32
var au,bZ,av,b0,aw,b1,S,T,w,U,b2,ax,b3,V,g,ay int32
var az,b4,aA,e,h,aB,x,aC,aD,aE,aF,aG,aH,aI,aJ,y int32
var l,z,n,aK,aL,aM,aN,o,A,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,b5,b6,b7,B,b8,C,W,i,j,k,a0 int32
var X,a1,a2,a3,a4,D,a5,Y,a6,Z,a7,aa,a8,ab,a9,ac int32
var ba,ad,ae,bb,bc,bd,E,F,G,H,p,I,be,bf,bg,af int32
var bh,bi,bj,ag,bk,J,K,L,ah,bl,bm,bn,bo,ai,bp,bq int32
var br,bs,bt,aj,bu,ak,bv,bw,N,al,bx,q,r,by,b9,ca int32
var bz,bA,bB,cb,bC,cc,bD,am,bE,bF,bG,cd,bH,ce,s int32
var bI,O,bJ,cf,cg,bK,ch,ci,P,bL,cj,ck,bM,cl,cm,bN int64
var an,ao,ap,cn,co,bO,aq,bP,cp,cq,bQ,cr,bR,cs,bS,bT int64
var ar int64
c=0
b= *_i32(a,uint32(l2)+24)
if b==c{goto e
}
f=b<<1
bU=Fn17313(m,l1,f)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
if bU==0{s=c
goto a
}
bW= *_i32(a,uint32(l1)+12)
bX= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(l1)+12)=bW^bX
t= *_i32(a,uint32(l2)+20)
if 0<b{goto f
}
*_i32(a,uint32(l1)+4)=f
aZ=c
g:b5=Fn17313(m,l0,b)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
if b5==0{s=c
goto a
}
*_i32(a,uint32(l0)+4)=b
b7= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=b7
B= *_i32(a,uint32(l0))
b8= *_i32(a,uint32(l1))
C=b8+b<<2
W=0
if b<=W{goto h
}
if 4<=uint32(b){goto i
}
F=B
G=C
H=t
p=b
I=W
j:if p&1!=0{goto k
}
bh=F
bi=G
bj=H
ag=I
bk=p
l:if p==1{ak=ag
goto c
}
J=bh
K=bi
L=bj
ah=ag
bl=bk
m:bm= *_i32(a,uint32(K))
bn=bm-ah
bo= *_i32(a,uint32(L))
*_i32(a,uint32(J))=bn-bo
ai=4
bp= *_i32(a,uint32(K+ai))
bq=base.B2i32(uint32(bn)<uint32(bo))+base.B2i32(uint32(bm)<uint32(ah))
br=bp-bq
bs= *_i32(a,uint32(L+ai))
*_i32(a,uint32(J+ai))=br-bs
bt=base.B2i32(uint32(br)<uint32(bs))+base.B2i32(uint32(bp)<uint32(bq))
aj=8
bu=bl-2
if bu!=0{J=J+aj
K=K+aj
L=L+aj
ah=bt
bl=bu
goto m
}
ak=bt
c:bv=ak
n:bw=1
if b<=0{s=bw
goto a
}
N=aZ-bv
al=N^ -1
bx=0
if b!=1{goto o
}
bE=bx
p:bF=bE<<2
bG=B+bF
cd= *_i32(a,uint32(bG))
bH=bF+C
ce= *_i32(a,uint32(bH))
*_i32(a,uint32(bG))=cd&al|ce&N
*_i32(a,uint32(bH))=0
q:s=1
a:return s
e: *_i32(a,uint32(l0)+4)=0
goto q
b:return 0
f:as= *_i32(a,uint32(l1)+4)
Q= *_i32(a,uint32(l1))
if 4<=uint32(f){goto r
}
T=c
s:w=Q+T<<2
U=c
t:b2= *_i32(a,uint32(w))
*_i32(a,uint32(w))=b2&((T-as+U)>>31)
ax=U+1
if ax!=2{w=w+4
U=ax
goto t
}
u: *_i32(a,uint32(l1)+4)=f
b3= *_i32(a,uint32(l2)+60)
V=0
g=Q
ay=b
v:az=g+b<<2
b4= *_i32(a,uint32(g))
aA=b4*b3
bI=0
if b<=0{goto w
}
if 4<=uint32(b){goto x
}
l=g
z=t
n=b
ao=bI
y:ap=base.I64_extend_i32_u(aA)
if n&1!=0{goto z
}
aL=l
aM=z
aq=ao
aN=n
A:if n==1{ar=aq
goto d
}
o=aL
A=aM
bP=aq
aO=aN
B:cp=int64(*_u32(a,uint32(o)))
cq=int64(*_u32(a,uint32(A)))
bQ=bP+cp+cq*ap
*_u32(a,uint32(o))=uint32(bQ)
aP=4
aQ=o+aP
cr=int64(*_u32(a,uint32(aQ)))
bR=32
cs=int64(*_u32(a,uint32(A+aP)))
bS=cr+int64(uint64(bQ)>>(uint(bR)%64))+cs*ap
*_u32(a,uint32(aQ))=uint32(bS)
bT=int64(uint64(bS)>>(uint(bR)%64))
aR=8
aS=aO-2
if aS!=0{o=o+aR
A=A+aR
bP=bT
aO=aS
goto B
}
ar=bT
d:aT=base.I32_wrap_i64(ar)
C:aU=aT+V
aV= *_i32(a,uint32(az))
aW=aU+aV
*_i32(a,uint32(az))=aW
aX=(base.B2i32(aU!=0)|V)&base.B2i32(uint32(aW)<=uint32(aV))
aY=ay-1
if aY!=0{V=aX
g=g+4
ay=aY
goto v
}
aZ=aX
goto g
r:d=Q
R=c
D:bY= *_i32(a,uint32(d))
u=R+(0-as)
v=31
*_i32(a,uint32(d))=bY&(u>>(uint(v)%32))
at=4
au=d+at
bZ= *_i32(a,uint32(au))
*_i32(a,uint32(au))=bZ&((u+1)>>(uint(v)%32))
av=d+8
b0= *_i32(a,uint32(av))
*_i32(a,uint32(av))=b0&((u+2)>>(uint(v)%32))
aw=d+12
b1= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=b1&((u+3)>>(uint(v)%32))
S=R+at
if f&2147483644!=S{d=d+16
R=S
goto D
}
if f&2==0{goto u
}
T=S
goto s
w:aT=0
goto C
x:O=base.I64_extend_i32_u(aA)
e=g
h=t
aB=b
bJ=bI
E:cf=int64(*_u32(a,uint32(e)))
cg=int64(*_u32(a,uint32(h)))
bK=bJ+cf+cg*O
*_u32(a,uint32(e))=uint32(bK)
x=4
aC=e+x
ch=int64(*_u32(a,uint32(aC)))
ci=int64(*_u32(a,uint32(h+x)))
P=32
bL=ch+ci*O+int64(uint64(bK)>>(uint(P)%64))
*_u32(a,uint32(aC))=uint32(bL)
aD=8
aE=e+aD
cj=int64(*_u32(a,uint32(aE)))
ck=int64(*_u32(a,uint32(h+aD)))
bM=cj+ck*O+int64(uint64(bL)>>(uint(P)%64))
*_u32(a,uint32(aE))=uint32(bM)
aF=12
aG=e+aF
cl=int64(*_u32(a,uint32(aG)))
cm=int64(*_u32(a,uint32(h+aF)))
bN=cl+cm*O+int64(uint64(bM)>>(uint(P)%64))
*_u32(a,uint32(aG))=uint32(bN)
an=int64(uint64(bN)>>(uint(P)%64))
aH=16
aI=e+aH
aJ=h+aH
y=aB-x
if uint32(x)<=uint32(y){e=aI
h=aJ
aB=y
bJ=an
goto E
}
if y==0{ar=an
goto d
}
l=aI
z=aJ
n=y
ao=an
goto y
z:cn=int64(*_u32(a,uint32(l)))
co=int64(*_u32(a,uint32(z)))
bO=ao+cn+co*ap
*_u32(a,uint32(l))=uint32(bO)
aK=4
aL=l+aK
aM=z+aK
aq=int64(uint64(bO)>>32)
aN=n-1
goto A
h:bv=0
goto n
i:i=B
j=C
k=t
a0=b
X=W
F:a1= *_i32(a,uint32(j))
a2=a1-X
a3= *_i32(a,uint32(k))
*_i32(a,uint32(i))=a2-a3
if uint32(a1)<uint32(X){goto G
}
a4=0
H:D=4
a5= *_i32(a,uint32(j+D))
Y=a4-base.B2i32(uint32(a2)<uint32(a3))+a5
a6= *_i32(a,uint32(k+D))
*_i32(a,uint32(i+4))=Y-a6
Z=8
a7= *_i32(a,uint32(j+Z))
aa=a7-base.B2i32(uint32(Y)<uint32(a6))-base.B2i32(uint32(a5)<uint32(Y))
a8= *_i32(a,uint32(k+Z))
*_i32(a,uint32(i+Z))=aa-a8
ab=12
a9= *_i32(a,uint32(j+ab))
ac=a9-base.B2i32(uint32(aa)<uint32(a8))-base.B2i32(uint32(a7)<uint32(aa))
ba= *_i32(a,uint32(k+ab))
*_i32(a,uint32(i+ab))=ac-ba
ad=base.B2i32(uint32(ac)<uint32(ba))+base.B2i32(uint32(a9)<uint32(ac))
ae=16
bb=i+ae
bc=k+ae
bd=j+ae
E=a0-D
if uint32(D)<=uint32(E){i=bb
j=bd
k=bc
a0=E
X=ad
goto F
}
if E==0{ak=ad
goto c
}
F=bb
G=bd
H=bc
p=E
I=ad
goto j
G:a4= -1
goto H
k:be= *_i32(a,uint32(G))
bf=be-I
bg= *_i32(a,uint32(H))
*_i32(a,uint32(F))=bf-bg
af=4
bh=F+af
bi=G+af
bj=H+af
ag=base.B2i32(uint32(bf)<uint32(bg))+base.B2i32(uint32(be)<uint32(I))
bk=p-1
goto l
o:q=C
r=B
by=bx
I:b9= *_i32(a,uint32(r))
ca= *_i32(a,uint32(q))
*_i32(a,uint32(r))=b9&al|ca&N
bz=0
*_i32(a,uint32(q))=bz
bA=4
bB=r+bA
cb= *_i32(a,uint32(bB))
bC=q+bA
cc= *_i32(a,uint32(bC))
*_i32(a,uint32(bB))=cb&al|cc&N
*_i32(a,uint32(bC))=bz
bD=8
am=by+2
if b&2147483646!=am{q=q+bD
r=r+bD
by=am
goto I
}
if b&1==0{s=bw
goto a
}
bE=am
goto p
}
func Fn17731(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,r,U,e,V,b,s,z,W,A,c,X,k,d,Y,Z int32
var aa,ab,h,ac,ad,ae,af,ag,ah,B,C,ai,f,aj,ak,al int32
var am,i,an,ao,ap,aq,ar,as,at,au,av,aw,D,ax,ay,E int32
var az,aA,aB,F,G,t,l,aC,j,H,I,J,aD,aE,u,v int32
var K,L,N,O,P,n,o,aF,aG,aH,aI,g,aJ,aK,aL,p int32
var aM,aN,Q,aO,aP,w,aQ,aR,aS,aT,R,aU,aV,aW,aX,S int32
var aY,aZ,q,T,a0,a1,a2,x int32
_=a1
y= *_i32(a,uint32(l0)+16)
if y==0{goto l
}
e=y
m:V=m.G0
b=V-176
m.G0=b
s=0
*_u8(a,uint32(b)+15)=uint8(s)
z= -2
W= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(W)+16)
switch A-713{case 0:goto n
case 1,4,5,6,7,9,11,12,15:k=s
goto h
case 2:goto o
case 3:goto p
case 8:goto q
case 10:c=24172224
goto b
case 13:goto r
case 14:goto s
case 16:goto t
case 17:goto u
case 18:goto v
case 19:goto w
case 20:goto x
case 21:goto y
default:}
switch A-409{case 0:goto z
default:k=s
case 6:goto A
}
h:if k==0{p=z
goto f
}
d=Fn18701(m,k)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if d==0{p=z
goto f
}
Z= *_i32(a,uint32(d)+12)
aa= *_i32(a,uint32(l0)+44)
ab= *_i32(a,uint32(l0)+48)
h=Fn18708(m,9286569,Z,aa,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if h==0{goto B
}
ad= *_i32(a,uint32(d)+28)
if uint32(l2)<uint32(ad){goto C
}
B=int32(*_u16(a,uint32(d)))
C=8
ai=B<<(uint(C)%32)|int32(uint32(B)>>(uint(C)%32))
*_u16(a,uint32(b)+174)=uint16(ai)
f=0
aj= *_i32(a,uint32(d)+16)
ak=Fn18706(m,h,b+96,aj,f,f,24482600,b+174,2,8806148,l1,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{g=f
goto c
}
am= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(am)+8)
an= *_i32(a,uint32(d)+28)
ao= *_i32(a,uint32(d)+16)
ap=Fn18707(m,h,b+16,an,b+96,ao,24482600,b+174,2,8896834,b+15,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{g=f
goto c
}
D:ar=int32(*_u8(a,uint32(b)+16))
as=int32(*_u8(a,uint32(d)+32))
at=ar&as
*_u8(a,uint32(b)+16)=uint8(at)
au= *_i32(a,uint32(d)+28)
av=Fn17317(m,b+16,au,e)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{g=f
goto c
}
D=int32(*_u8(a,uint32(b)+15))
if D==255{goto E
}
aA=D+1
*_u8(a,uint32(b)+15)=uint8(aA)
aB= *_i32(a,uint32(e)+4)
if aB==0{goto i
}
if i!=0{goto F
}
F=0
G:if F==0{goto H
}
t= *_i32(a,uint32(e)+12)
if t!=0{goto I
}
l=1
J:aC= *_i32(a,uint32(i)+12)
if t!=aC{n=l
goto e
}
j= *_i32(a,uint32(e)+4)
H= *_i32(a,uint32(i)+4)
if H<j{n=l
goto e
}
if t!=0{goto K
}
I= -1
L:if j<H{goto j
}
if j<=0{goto M
}
J=j<<2-4
aD= *_i32(a,uint32(e))
aE= *_i32(a,uint32(i))
u=J+aD
v=aE+J
K=j+1
N:L= *_i32(a,uint32(u))
N= *_i32(a,uint32(v))
if uint32(N)<uint32(L){n=l
goto e
}
if uint32(L)<uint32(N){goto j
}
O=4
P=K-1
if 2<=P{u=u-O
v=v-O
K=P
goto N
}
o=0
g:if 0<=o{goto i
}
g=1
c:Fn18832(m,b+96,64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn18832(m,b+16,66)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn18402(m,h)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
p=g
f:m.G0=b+176
if p<=0{goto d
}
aM= *_i32(a,uint32(l0)+12)
if aM==0{goto O
}
P:aP= *_i32(a,uint32(l0)+44)
w=Fn17281(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if w==0{goto d
}
aR= *_i32(a,uint32(l0)+8)
aS= *_i32(a,uint32(l0)+12)
aT= *_i32(a,uint32(l0)+16)
R=0
aU=Fn17781(m,aR,aS,aT,R,R,w)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17285(m,w)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
switch aU{case 0:goto d
case 1:goto Q
default:x=1
}
k:return x
d:aY= *_i32(a,uint32(l0)+16)
Fn17305(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
q=0
*_i32(a,uint32(l0)+16)=q
T= *_i32(a,uint32(l0)+12)
if T==q{x=q
goto k
}
a0= *_i32(a,uint32(l0)+8)
a1=Fn17773(m,a0,T)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
x=q
goto k
l:r=Fn17309(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0)+16)=r
if r==0{goto d
}
e=r
goto m
a:return 0
b:X= *_i32(a,uint32(c))
k=X
goto h
p:c=24172336
goto b
o:c=24172328
goto b
A:c=24172320
goto b
n:c=24172312
goto b
z:c=24172304
goto b
x:c=24172296
goto b
v:c=24172288
goto b
t:c=24172280
goto b
r:c=24172272
goto b
q:c=24172264
goto b
y:c=24172256
goto b
w:c=24172248
goto b
u:c=24172240
goto b
s:c=24172232
goto b
B:p=0
goto f
C:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9126502,404,8890892)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(d)+28)
*_i32(a,uint32(b)+4)=ag
*_i32(a,uint32(b))=l2
Fn17930(m,57,230,8439366,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
g=0
goto c
R:g=f
goto c
E:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9126502,430,8890892)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
E=0
Fn17930(m,57,121,E,E)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
g=f
goto c
i:aF= *_i32(a,uint32(d)+28)
aG= *_i32(a,uint32(d)+16)
aH=Fn18707(m,h,b+16,aF,b+96,aG,24482600,b+174,2,8896834,b+15,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto D
}
goto R
F:F=e
goto G
H:if e!=0{goto S
}
G=base.B2i32(i!=0)
T:o=G
goto g
S:G= -1
goto T
I:l= -1
goto J
e:o=n
goto g
K:I=1
goto L
j:n=I
goto e
M:o=0
goto g
O:aN= *_i32(a,uint32(l0)+8)
Q=Fn17759(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(l0)+12)=Q
if Q==0{goto d
}
goto P
Q:aX= *_i32(a,uint32(l0)+52)
S=1
*_i32(a,uint32(l0)+52)=aX+S
return S
}
func Fn17797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,bd,c,be,bf,b,bg,bh,bi,ah,bj,v,bk,bl,ai,bm int32
var i,bn,w,aj,bo,bp,bq,br,x,bs,bt,ak,bu,bv,bw,bx int32
var by,al,bz,am,d,bA,bB,bC,an,bD,bE,bF,bG,bH,ao,bI int32
var bJ,bK,bL,bM,ap,bN,bO,bP,j,y,z,A,bQ,aq,bR,B int32
var p,ar,as,at,C,au,av,D,E,aw,ax,F,G,ay,H,I int32
var az,J,K,aA,aB,aC,aD,aE,aF,aG,aH,bS,L,aI,aJ,N int32
var aK,O,P,aL,Q,R,aM,S,T,aN,aO,U,q,bT,bU,V int32
var bV,k,bW,aP,aQ,aR,aS,W,l,aT,aU,aV,bX,aW,X,n int32
var Y,aX,aY,bY,bZ,aZ,a0,a1,a2,a3,r,b0,b1,Z,b2,o int32
var a4,e,f,g,h,b3,b4,a5,b5,a6,aa,b6,s,a7,t,ab int32
var ac,a8,a9,b7,b8,ad,ae,af,ba,b9,ca,ag,cb,cc,bb,bc int32
var cd,ce int32
u=0
bd= *_i32(a,uint32(l3)+44)
c=Fn17281(m,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if c==0{goto e
}
Fn17286(m,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
b=Fn17288(m,c)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if b==0{goto l
}
v= *_i32(a,uint32(l3)+16)
if v==0{goto m
}
i= *_i32(a,uint32(l3)+8)
bn= *_i32(a,uint32(l3)+32)
if bn&4096==0{am=v
goto f
}
w=0
aj= *_i32(a,uint32(i)+12)
if aj==w{x=w
goto g
}
bo=Fn17312(m,b,aj)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{x=w
goto g
}
bq= *_i32(a,uint32(i)+12)
br= *_i32(a,uint32(bq)+4)
x=base.B2i32(base.B2i32(br==0)==0)
g:if x==0{goto n
}
bv=Fn17381(m,b,b,v,c)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!=0{am=b
goto f
}
Fn17928(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn17929(m,9127171,88,8413611)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
al=0
Fn17930(m,16,524291,al,al)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
o=b
c:a4=0
e=a4
f=a4
g=o
h=u
b:Fn17314(m,g)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17757(m,f)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if c!=0{goto o
}
h:Fn17285(m,c)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn18829(m,e,9127171,145)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
return h
e:o=0
goto c
a:return 0
l:Fn17928(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn17929(m,9127171,66,8413611)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
ah=0
Fn17930(m,16,524291,ah,ah)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto e
m:Fn17928(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn17929(m,9127171,72,8413611)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ai=0
Fn17930(m,16,125,ai,ai)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
o=b
goto c
f:d=Fn17759(m,i)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if d==0{goto p
}
bE=Fn17781(m,i,d,0,l2,am,c)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{goto q
}
bJ=Fn17776(m,i,d,b,0,c)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto r
}
bO=Fn17770(m,i)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
j=base.I32_div_s(bO+7,int32(8))
y=0
z= *_i32(a,uint32(b)+4)
A=z-1
bQ=int32(*_u8(a,uint32(b)+16))
if bQ&4!=0{goto s
}
if z==0{goto t
}
bS= *_i32(a,uint32(b))
L= *_i32(a,uint32(bS+A<<2))
aI=0
aJ=16
N=int32(uint32(L)>>(uint(aJ)%32))
if N!=0{goto u
}
aK=aI
v:if N!=0{goto w
}
O=L
x:P=int32(uint32(O)>>8)
if P!=0{goto y
}
aL=0
z:if P!=0{goto A
}
Q=O
B:R=int32(uint32(Q)>>4)
if R!=0{goto C
}
aM=0
D:if R!=0{goto E
}
S=Q
F:T=int32(uint32(S)>>2)
if T!=0{goto G
}
aN=0
H:if T!=0{goto I
}
aO=S
J:U=A<<5|base.B2i32(L!=aI)|aK|aL|aM|aN+base.B2i32(1<uint32(aO))
i:q=base.I32_div_s(U+7,int32(8))
if uint32(j)<uint32(q){goto K
}
k=Fn18826(m,j,9127171,124)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if k==0{goto L
}
aQ=j-q
if aQ!=0{goto M
}
N:aR=k+j-q
aS=0
W=Fn17304(m,b)
a=m.M
l=base.I32_div_s(W+7,int32(8))
aT= *_i32(a,uint32(b)+8)
if aT==aS{goto O
}
if uint32(W+14)<15{goto P
}
aU=1
aV=0
bX= *_i32(a,uint32(b)+4)
aW=2
X=aV-bX<<(uint(aW)%32)
n=aV
Y=l
aX=aS
Q:aY=31
bY= *_i32(a,uint32(b))
bZ= *_i32(a,uint32(bY+n&-4))
aZ=255
a0=X>>(uint(aY)%32)&int32(uint32(bZ)>>(uint(n<<3)%32))&aZ
a1=a0+aX
*_u8(a,uint32(Y+(aR-aU)))=uint8(a1)
a2=1
a3=Y-a2
if a3!=0{X=X+a2
n=int32(uint32(n+(aU-aT<<(uint(aW)%32)))>>(uint(aY)%32))+n
Y=a3
aX=base.B2i32(uint32(a1&aZ)<uint32(a0))
goto Q
}
R:r=l
d:if r!=q{goto S
}
*_i32(a,uint32(l1))=j
*_i32(a,uint32(l0))=k
e=0
f=d
g=b
h=1
goto b
n:Fn17928(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn17929(m,9127171,84,8413611)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
ak=0
Fn17930(m,16,524304,ak,ak)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
o=b
goto c
p:Fn17928(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn17929(m,9127171,95,8413611)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
an=0
Fn17930(m,16,524304,an,an)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
o=b
goto c
q:Fn17928(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn17929(m,9127171,100,8413611)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
ao=0
Fn17930(m,16,155,ao,ao)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
e=0
f=d
g=b
h=u
goto b
r:Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9127171,110,8413611)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
ap=0
Fn17930(m,16,155,ap,ap)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
e=0
f=d
g=b
h=u
goto b
s:aq= *_i32(a,uint32(b)+8)
if 0<aq{goto T
}
aG=y
U:if z!=0{goto V
}
aH=0
W:U=aH
goto i
T:bR= *_i32(a,uint32(b))
B=bR
p=A
ar=y
as=aq
at=y
X:if p!=0{goto Y
}
C= -1
Z:au=0
av=16
D= *_i32(a,uint32(B))
E=int32(uint32(D)>>(uint(av)%32))
if E!=0{goto aa
}
aw=au
ab:ax=0
if E!=0{goto ac
}
F=D
ad:G=int32(uint32(F)>>8)
if G!=0{goto ae
}
ay=ax
af:if G!=0{goto ag
}
H=F
ah:I=int32(uint32(H)>>4)
if I!=0{goto ai
}
az=0
aj:if I!=0{goto ak
}
J=H
al:K=int32(uint32(J)>>2)
if K!=0{goto am
}
aA=0
an:if K!=0{goto ao
}
aB=J
ap:if p!=0{goto aq
}
aC=aw|base.B2i32(D!=ax)|ay|az|aA+base.B2i32(1<uint32(aB))
ar:aD=(C^-1)&32+ar+aC
aE=1
aF=as-aE
if aF!=0{B=B+4
p=p-aE
ar=aD
as=aF
at=C
goto X
}
aG=aD
goto U
Y:C=at
goto Z
aa:aw=av
goto ab
ac:F=E
goto ad
ae:ay=8
goto af
ag:H=G
goto ah
ai:az=4
goto aj
ak:J=I
goto al
am:aA=2
goto an
ao:aB=K
goto ap
aq:aC=au
goto ar
V:aH=aG
goto W
t:U=0
goto i
u:aK=aJ
goto v
w:O=N
goto x
y:aL=8
goto z
A:Q=P
goto B
C:aM=4
goto D
E:S=R
goto F
G:aN=2
goto H
I:aO=T
goto J
K:Fn17928(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn17929(m,9127171,121,8413611)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
V=0
Fn17930(m,16,786691,V,V)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
e=0
f=d
g=b
h=V
goto b
L:aP=0
e=aP
f=d
g=b
h=aP
goto b
M:base.MemoryFill(m,k,int32(0),aQ)
goto N
O:if uint32(W+14)<15{goto as
}
if l==0{goto R
}
base.MemoryFill(m,aR,int32(0),l)
r=l
goto d
as:r=0
goto d
P:r=0
goto d
S:Fn17928(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn17929(m,9127171,129,8413611)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Z=0
Fn17930(m,16,524291,Z,Z)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
e=k
f=d
g=b
h=Z
goto b
o:a5= *_i32(a,uint32(c)+36)
if a5!=0{goto at
}
b5= *_i32(a,uint32(c)+24)
a6=b5-1
*_i32(a,uint32(c)+24)=a6
aa= *_i32(a,uint32(c)+32)
b6= *_i32(a,uint32(c)+20)
s= *_i32(a,uint32(b6+a6<<2))
if uint32(aa)<=uint32(s){goto j
}
a7= *_i32(a,uint32(c)+12)
t=aa-s
*_i32(a,uint32(c)+12)=a7-t
ab=1
ac=(a7-ab)&15
if t&ab==0{ad=t
ae=ac
goto k
}
a8=1
a9=t-a8
if ac!=0{ad=a9
ae=ac-a8
goto k
}
b7= *_i32(a,uint32(c)+4)
b8= *_i32(a,uint32(b7)+320)
*_i32(a,uint32(c)+4)=b8
ad=a9
ae=15
k:if aa==s+ab{goto j
}
af=ae
ba=ad
au:if af==0{goto av
}
ag=af-1
aw:if ag!=0{goto ax
}
cb= *_i32(a,uint32(c)+4)
cc= *_i32(a,uint32(cb)+320)
*_i32(a,uint32(c)+4)=cc
bb=15
ay:bc=ba-2
if bc!=0{af=bb
ba=bc
goto au
}
j: *_i32(a,uint32(c)+40)=0
*_i32(a,uint32(c)+32)=s
goto h
at: *_i32(a,uint32(c)+36)=a5-1
goto h
av:b9= *_i32(a,uint32(c)+4)
ca= *_i32(a,uint32(b9)+320)
*_i32(a,uint32(c)+4)=ca
ag=15
goto aw
ax:bb=ag-1
goto ay
}
func Fn17965(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,al,n,b,am,o,P,Q,R,c,an,S,T,U,ao,w int32
var p,q,V,x,W,ap,j,X,y,z,k,g,f,aq,A,Y int32
var r,ar,as,at,B,C,au,av,aw,ax,ay,Z,l,D,az,s int32
var aa,aA,aB,aC,E,ab,ac,ad,ae,aD,af,F,G,H,ag,I int32
var aE,ah,J,aF,aG,aH,ai,aI,aj,K,t,L,N,d,aJ,O int32
var u,v,h,aK,ak,aL,aM,aN,aO,e int32
i=0
al=m.G0
n=al-16
m.G0=n
if l1==i{e=i
goto a
}
b= *_i32(a,uint32(l0)+40)
if l0==0{goto i
}
am= *_i32(a,uint32(l0)+44)
o=am
j:if b==0{e=i
goto a
}
if o==0{e=i
goto a
}
P= *_i32(a,uint32(b))
if P<=0{goto k
}
Q= *_i32(a,uint32(b)+4)
R=P-Q
if R<l2{goto l
}
c=l2
m:if c!=0{goto n
}
o:an= *_i32(a,uint32(b)+4)
S=an+c
*_i32(a,uint32(b)+4)=S
T=l2-c
U=l1+c
ao= *_i32(a,uint32(b))
if ao!=S{w=U
p=T
q=c
goto e
}
*_i64(a,uint32(b))=0
w=U
p=T
q=c
e:V= *_i32(a,uint32(b)+20)
x=0
if V==x{j=x
goto f
}
W= *_i32(a,uint32(V))
if W==0{j=x
goto f
}
ap= *_i32(a,uint32(W)+4)
j=ap
f:if j==0{e=i
goto a
}
if p<=0{goto p
}
if j!=1{goto q
}
X=0
r:y=b+32
z=b+320
k=w
g=p
f=q
s:aq= *_i32(a,uint32(b)+8)
if aq<=0{h=f
goto b
}
A= *_i32(a,uint32(b)+24)
Y= *_i32(a,uint32(b)+28)
if A==Y{goto t
}
B=Y-A
if 0<B{l=B
D=A
goto g
}
C=B
u:au= *_i32(a,uint32(o)+28)
if au&8==0{goto v
}
if f!=0{goto w
}
Z=C
x:h=Z
b:aK= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aK& -16
ak= *_i32(a,uint32(l0)+44)
aL= *_i32(a,uint32(ak)+32)
*_i32(a,uint32(l0)+32)=aL
aM= *_i32(a,uint32(l0)+28)
aN= *_i32(a,uint32(ak)+28)
*_i32(a,uint32(l0)+28)=aM|aN&15
if h!=0{e=h
goto a
}
aO= *_i32(a,uint32(b)+8)
e=aO
a:m.G0=n+16
return e
i:o=0
goto j
k:w=l1
p=l2
q=0
goto e
l:c=R
goto m
n:base.MemoryCopy(m,l1,b+Q+32,c)
goto o
p:h=q
goto b
q:X=j
goto r
y:h=v
goto b
d:if 0<u{k=O
g=u
f=v
goto s
}
goto y
z:aJ= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+24)=aJ
O=ac
u=ab
v=ad
goto d
h:if L<t{goto A
}
d=t
B:if d<=0{h=N
goto b
}
if d!=0{goto C
}
D: *_i32(a,uint32(b)+4)=d
O=K+d
u=t-d
v=d+N
goto d
g:if 257<=uint32(g){goto E
}
F=k
G=g
H=l
ag=D
I=f
F:aE= *_i32(a,uint32(b)+20)
ah=256
if uint32(ah)<=uint32(H){goto G
}
J=H
H:aF=Fn18035(m,aE,y,b,ag,J)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
if aF==0{goto I
}
*_i32(a,uint32(b)+8)=1
aI= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aI+J
aj= *_i32(a,uint32(b))
if aj==0{O=F
u=G
v=I
goto d
}
K=F
t=G
L=aj
N=I
goto h
t: *_i32(a,uint32(b)+28)=z
*_i32(a,uint32(b)+24)=z
r=Fn17207(m,o,z,8192)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
if r<=0{C=r
goto u
}
as= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=as+r
at= *_i32(a,uint32(b)+24)
l=r
D=at
goto g
c:return 0
v: *_i32(a,uint32(b)+12)=1
*_i32(a,uint32(b)+8)=C
av= *_i32(a,uint32(b)+20)
aw=Fn18038(m,av,y,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+16)=aw
ay= *_i32(a,uint32(b))
K=k
t=g
L=ay
N=f
goto h
w:Z=f
goto x
E:az= *_i32(a,uint32(b)+20)
s=g-X
if l<s{goto J
}
aa=s
K:aA=Fn18035(m,az,k,n+12,D,aa)
a=m.M
aB=m.ExcPending
if aB!=0{goto c
}
if aA==0{goto L
}
E= *_i32(a,uint32(n)+12)
ab=g-E
ac=k+E
ad=E+f
ae=l-s
if ae<=0{goto z
}
aD= *_i32(a,uint32(b)+24)
af=aD+s
*_i32(a,uint32(b)+24)=af
F=ac
G=ab
H=ae
ag=af
I=ad
goto F
J:aa=l
goto K
L:aC= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aC& -16
e=0
goto a
G:J=ah
goto H
I:aH= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aH& -16
ai=0
*_i32(a,uint32(b)+16)=ai
e=ai
goto a
A:d=L
goto B
C:base.MemoryCopy(m,K,y,d)
goto D
}
func Fn18312(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,H,d,I,e,J,f,K,g,L,h,N,i,O,j int32
var P,k,Q,l,R,n,S,o,T,p,U,q,V,r,W,s int32
var X,t,Y,u,Z,v,aa,w,ab,x,ac,y,ad,z,ae,A int32
var af,B,ag,C,ah,D,ai,E,aj,F,ak,al,G int32
b=0-l2
c= *_i32(a,uint32(l0))
H= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=b&(c^H)^c
d= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=(d^I)&b^d
e= *_i32(a,uint32(l0)+8)
J= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=(e^J)&b^e
f= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=(f^K)&b^f
g= *_i32(a,uint32(l0)+16)
L= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=(g^L)&b^g
h= *_i32(a,uint32(l0)+20)
N= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+20)=(h^N)&b^h
i= *_i32(a,uint32(l0)+24)
O= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+24)=(i^O)&b^i
j= *_i32(a,uint32(l0)+28)
P= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+28)=(j^P)&b^j
k= *_i32(a,uint32(l0)+32)
Q= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+32)=(k^Q)&b^k
l= *_i32(a,uint32(l0)+36)
R= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+36)=(l^R)&b^l
n= *_i32(a,uint32(l0)+40)
S= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0)+40)=(n^S)&b^n
o= *_i32(a,uint32(l0)+44)
T= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l0)+44)=(o^T)&b^o
p= *_i32(a,uint32(l0)+48)
U= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+48)=(p^U)&b^p
q= *_i32(a,uint32(l0)+52)
V= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+52)=(q^V)&b^q
r= *_i32(a,uint32(l0)+56)
W= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l0)+56)=(r^W)&b^r
s= *_i32(a,uint32(l0)+60)
X= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l0)+60)=(s^X)&b^s
t= *_i32(a,uint32(l0)+64)
Y= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+64)=(t^Y)&b^t
u= *_i32(a,uint32(l0)+68)
Z= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(l0)+68)=(u^Z)&b^u
v= *_i32(a,uint32(l0)+72)
aa= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l0)+72)=(v^aa)&b^v
w= *_i32(a,uint32(l0)+76)
ab= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l0)+76)=(w^ab)&b^w
x= *_i32(a,uint32(l0)+80)
ac= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l0)+80)=(x^ac)&b^x
y= *_i32(a,uint32(l0)+84)
ad= *_i32(a,uint32(l1)+84)
*_i32(a,uint32(l0)+84)=(y^ad)&b^y
z= *_i32(a,uint32(l0)+88)
ae= *_i32(a,uint32(l1)+88)
*_i32(a,uint32(l0)+88)=(z^ae)&b^z
A= *_i32(a,uint32(l0)+92)
af= *_i32(a,uint32(l1)+92)
*_i32(a,uint32(l0)+92)=(A^af)&b^A
B= *_i32(a,uint32(l0)+96)
ag= *_i32(a,uint32(l1)+96)
*_i32(a,uint32(l0)+96)=(B^ag)&b^B
C= *_i32(a,uint32(l0)+100)
ah= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l0)+100)=(C^ah)&b^C
D= *_i32(a,uint32(l0)+104)
ai= *_i32(a,uint32(l1)+104)
*_i32(a,uint32(l0)+104)=(D^ai)&b^D
E= *_i32(a,uint32(l0)+108)
aj= *_i32(a,uint32(l1)+108)
*_i32(a,uint32(l0)+108)=(E^aj)&b^E
F= *_i32(a,uint32(l0)+112)
ak= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(l0)+112)=(F^ak)&b^F
al= *_i32(a,uint32(l1)+116)
G= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=(al^G)&b^G
return
}
func Fn18406(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,c,k,l,n,o,g,p,e,q,r,h,f,d,b,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,i,W,X,Y int32
var Z,aa,ab,ac int32
j= *_i32(a,uint32(l1)+8)
c=Fn18827(m,72,9129057,50)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if c==0{goto f
}
*_i32(a,uint32(c)+4)=l0
*_i32(a,uint32(c)+16)=1
e=Fn18744(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(c)+8)=e
if e==0{goto d
}
r= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+12)=r
h=0
f=h
d=h
b=j
c:s= *_i32(a,uint32(b))
switch s{case 0:goto g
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
a:b=b+8
goto c
b:return 0
f:Fn18829(m,0,9129057,52)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
Fn17929(m,9129057,67,8775614)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
g=0
Fn17930(m,6,524294,g,g)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
return 0
d: *_i32(a,uint32(c)+16)=0
Fn18829(m,e,9129057,40)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *_i32(a,uint32(c))
Fn18963(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
Fn18829(m,c,9129057,43)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
return 0
g:if base.B2i32(f==1)&base.B2i32(d==2)==0{goto u
}
if l2!=0{goto v
}
e: *_i32(a,uint32(c))=l2
return c
t:S= *_i32(a,uint32(c)+68)
if S!=0{goto a
}
T= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+68)=T
goto a
s:Q= *_i32(a,uint32(c)+64)
if Q!=0{goto a
}
R= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+64)=R
b=b+8
goto c
r:O= *_i32(a,uint32(c)+60)
if O!=0{goto a
}
P= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+60)=P
b=b+8
goto c
q:L= *_i32(a,uint32(c)+56)
if L!=0{goto a
}
N= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+56)=N
b=b+8
goto c
p:J= *_i32(a,uint32(c)+52)
if J!=0{goto a
}
K= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+52)=K
b=b+8
goto c
o:H= *_i32(a,uint32(c)+48)
if H!=0{goto a
}
I= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+48)=I
b=b+8
goto c
n:F= *_i32(a,uint32(c)+44)
if F!=0{goto a
}
G= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+44)=G
b=b+8
goto c
m:D= *_i32(a,uint32(c)+40)
if D!=0{goto a
}
E= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+40)=E
b=b+8
goto c
l:B= *_i32(a,uint32(c)+36)
if B!=0{goto a
}
C= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+36)=C
f=f+1
b=b+8
goto c
k:z= *_i32(a,uint32(c)+32)
if z!=0{goto a
}
A= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+32)=A
b=b+8
goto c
j:x= *_i32(a,uint32(c)+28)
if x!=0{goto a
}
y= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+28)=y
d=d+1
b=b+8
goto c
i:v= *_i32(a,uint32(c)+24)
if v!=0{goto a
}
w= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+24)=w
b=b+8
goto c
h:t= *_i32(a,uint32(c)+20)
if t!=0{goto a
}
u= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+20)=u
d=d+1
b=b+8
goto c
u:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
Fn17929(m,9129057,154,8775614)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
i=0
Fn17930(m,6,193,i,i)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto d
v:X=Fn18966(m,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X==0{goto d
}
goto e
goto e
}
func Fn18469(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,c,n,o,p,i,q,h,r,s,j,f,g,b,d,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,e,V,W,k,X,Y int32
var Z,aa,ab,ac,ad int32
l= *_i32(a,uint32(l1)+8)
c=Fn18827(m,72,9129105,49)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if c==0{goto g
}
*_i32(a,uint32(c)+4)=l0
*_i32(a,uint32(c)+16)=1
h=Fn18744(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(c)+8)=h
if h==0{goto d
}
s= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+12)=s
j=0
f=j
g=j
b=l
d=0
c:t= *_i32(a,uint32(b))
switch t{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8:goto p
case 9:goto q
case 10:goto r
case 11:goto s
case 12:goto t
case 13:goto u
default:e=d
}
a:b=b+8
d=e
goto c
b:return 0
g:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
Fn17929(m,9129105,66,8775712)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
i=0
Fn17930(m,6,524294,i,i)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
return 0
d: *_i32(a,uint32(c)+16)=0
Fn18829(m,h,9129105,39)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab= *_i32(a,uint32(c))
Fn18963(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
Fn18829(m,c,9129105,42)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
return 0
h:if base.B2i32(g+d==3)&base.B2i32(f==2)==0{goto v
}
if l2!=0{goto w
}
e: *_i32(a,uint32(c))=l2
return c
f:e=1
goto a
u:T= *_i32(a,uint32(c)+68)
if T!=0{e=d
goto a
}
U= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+68)=U
goto f
q:R= *_i32(a,uint32(c)+64)
if R!=0{e=d
goto a
}
S= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+64)=S
b=b+8
goto c
p:P= *_i32(a,uint32(c)+60)
if P!=0{e=d
goto a
}
Q= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+60)=Q
b=b+8
goto c
o:N= *_i32(a,uint32(c)+56)
if N!=0{e=d
goto a
}
O= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+56)=O
b=b+8
goto c
t:K= *_i32(a,uint32(c)+52)
if K!=0{e=d
goto a
}
L= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+52)=L
b=b+8
goto c
s:I= *_i32(a,uint32(c)+48)
if I!=0{e=d
goto a
}
J= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+48)=J
b=b+8
goto c
r:G= *_i32(a,uint32(c)+44)
if G!=0{e=d
goto a
}
H= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+44)=H
b=b+8
goto c
n:E= *_i32(a,uint32(c)+40)
if E!=0{e=d
goto a
}
F= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+40)=F
g=g+1
b=b+8
goto c
m:C= *_i32(a,uint32(c)+36)
if C!=0{e=d
goto a
}
D= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+36)=D
g=g+1
b=b+8
goto c
l:A= *_i32(a,uint32(c)+32)
if A!=0{e=d
goto a
}
B= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+32)=B
goto f
k:y= *_i32(a,uint32(c)+28)
if y!=0{e=d
goto a
}
z= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+28)=z
f=f+1
b=b+8
goto c
j:w= *_i32(a,uint32(c)+24)
if w!=0{e=d
goto a
}
x= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+24)=x
b=b+8
goto c
i:u= *_i32(a,uint32(c)+20)
if u!=0{e=d
goto a
}
v= *_i32(a,uint32(b+4))
*_i32(a,uint32(c)+20)=v
f=f+1
b=b+8
goto c
v:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
Fn17929(m,9129105,159,8775712)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
k=0
Fn17930(m,6,193,k,k)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto d
w:Y=Fn18966(m,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if Y==0{goto d
}
goto e
goto e
}
func Fn18682(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32)int32{a:=m.M
var as,l,at,c,au,h,av,O,aw,f,ax,d,ay,P,n,az int32
var aA,x,aB,g,aC,aD,Q,o,y,R,aE,z,S,p,aF,aG int32
var aH,aI,aJ,aK,aL,aM,e,A,i,aN,T,aO,U,aP,V,aQ int32
var j,W,aR,B,q,aS,X,C,Y,r,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,Z,aa,D,s,a5,k,ab,ac,ad,a6 int32
var a7,E,F,ae,af,ag,ah,ai,t,u,aj,a8,a9,b,ak,ba int32
var al,G,bb,v,am,w,H,I,an,ao,bc,bd,J,K,L,ap int32
var be,bf,N,bg,bh,aq,ar int32
as=m.G0
l=as+ -64
m.G0=l
Fn17286(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=Fn17288(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
h=Fn17288(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
O=Fn17288(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f=Fn17288(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d=Fn17288(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if d==0{goto k
}
P= -1
n=l8-1
az=Fn17387(m,f,24142280,n)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{b=P
goto b
}
x=Fn18082(m,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if x<=0{b=P
goto b
}
if 0<=l2{goto l
}
m:a9= *_i32(a,uint32(l11))
*_i32(a,uint32(l11))=a9|1
b=0
b:if l0!=0{goto n
}
f:m.G0=l- -64
return b
a:return 0
k:b= -1
goto b
l:g=0
o:if g==0{goto p
}
aC=Fn18127(m,l9,0,g)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{b= -1
goto b
}
p:Q=0
*_i32(a,uint32(c)+4)=Q
*_i32(a,uint32(c)+12)=Q
if 0<=l3{goto q
}
r:e= -1
A=0
if n<A{r=A
goto d
}
i=int32(uint32(n)>>5)
aN= *_i32(a,uint32(c)+4)
if aN<=i{r=A
goto d
}
T=n&31
if T==0{goto s
}
*_i32(a,uint32(c)+4)=i+1
aO= *_i32(a,uint32(c))
U=aO+i<<2
aP= *_i32(a,uint32(U))
V= -1
*_i32(a,uint32(U))=aP&int32(int64(V<<(uint(T)%32))^int64(V))
aQ= *_i32(a,uint32(c)+4)
j=aQ
t:W=1
if 0<j{goto u
}
Y=j
v:if Y!=0{r=W
goto d
}
*_i32(a,uint32(c)+12)=0
r=W
d:if r==0{b=e
goto b
}
aT=Fn17312(m,h,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{b=e
goto b
}
aV=Fn17348(m,h,h,f)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{b=e
goto b
}
aX=Fn17385(m,d,l6)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{b=e
goto b
}
aZ=Fn17297(m,0,O,h,d,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{b=e
goto b
}
a1=Fn17351(m,d,O,24142280)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{b=e
goto b
}
a3=Fn17351(m,l7,h,d)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{b=e
goto b
}
if f!=0{goto w
}
Z=0
x:if Z==0{goto y
}
D= *_i32(a,uint32(l7)+12)
if D!=0{goto z
}
s=1
A:a5= *_i32(a,uint32(f)+12)
if D!=a5{t=s
goto c
}
k= *_i32(a,uint32(l7)+4)
ab= *_i32(a,uint32(f)+4)
if ab<k{t=s
goto c
}
if D!=0{goto B
}
ac= -1
C:if k<ab{goto g
}
if k<=0{goto D
}
ad=k<<2-4
a6= *_i32(a,uint32(l7))
a7= *_i32(a,uint32(f))
E=ad+a6
F=a7+ad
ae=k+1
E:af= *_i32(a,uint32(E))
ag= *_i32(a,uint32(F))
if uint32(ag)<uint32(af){t=s
goto c
}
if uint32(af)<uint32(ag){goto g
}
ah=4
ai=ae-1
if 2<=ai{E=E-ah
F=F-ah
ae=ai
goto E
}
u=0
e:if 0<=u{goto F
}
G:if l2!=g{g=g+1
goto o
}
goto m
q:o=0
H:if l5<=0{goto h
}
y=l5+1
I:R=l4+y-2
aE=int32(*_u8(a,uint32(R)))
z=aE+1
*_u8(a,uint32(R))=uint8(z)
if z&255==z{goto h
}
S=y-1
if 2<=S{y=S
goto I
}
h:p= -1
aF=Fn18001(m,l4,l5,l,0,l1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{b=p
goto b
}
aH=Fn17317(m,l,x,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{b=p
goto b
}
aJ=Fn17387(m,d,d,o*(x<<3))
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{b=p
goto b
}
aL=Fn17348(m,c,c,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{b=p
goto b
}
if base.B2i32(l3==o)==0{o=o+1
goto H
}
goto r
s: *_i32(a,uint32(c)+4)=i
j=i
goto t
u:aR= *_i32(a,uint32(c))
B=aR+j<<2-4
q=j
J:aS= *_i32(a,uint32(B))
if aS!=0{C=q
goto K
}
X=1
if X<q{B=B-4
q=q-X
goto J
}
C=0
K: *_i32(a,uint32(c)+4)=C
Y=C
goto v
w:Z=l7
goto x
y:if l7!=0{goto L
}
aa=base.B2i32(f!=0)
M:u=aa
goto e
L:aa= -1
goto M
z:s= -1
goto A
c:u=t
goto e
B:ac=1
goto C
g:t=ac
goto c
D:u=0
goto e
F:aj=Fn18132(m,l7,l0,l9)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if 0<aj{goto N
}
if aj!=0{b=e
goto b
}
goto G
N: *_i32(a,uint32(l10))=g
b=1
goto b
n:ak= *_i32(a,uint32(l0)+36)
if ak!=0{goto O
}
ba= *_i32(a,uint32(l0)+24)
al=ba-1
*_i32(a,uint32(l0)+24)=al
G= *_i32(a,uint32(l0)+32)
bb= *_i32(a,uint32(l0)+20)
v= *_i32(a,uint32(bb+al<<2))
if uint32(G)<=uint32(v){goto i
}
am= *_i32(a,uint32(l0)+12)
w=G-v
*_i32(a,uint32(l0)+12)=am-w
H=1
I=(am-H)&15
if w&H==0{J=w
K=I
goto j
}
an=1
ao=w-an
if I!=0{J=ao
K=I-an
goto j
}
bc= *_i32(a,uint32(l0)+4)
bd= *_i32(a,uint32(bc)+320)
*_i32(a,uint32(l0)+4)=bd
J=ao
K=15
j:if G==v+H{goto i
}
L=K
ap=J
P:if L==0{goto Q
}
N=L-1
R:if N!=0{goto S
}
bg= *_i32(a,uint32(l0)+4)
bh= *_i32(a,uint32(bg)+320)
*_i32(a,uint32(l0)+4)=bh
aq=15
T:ar=ap-2
if ar!=0{L=aq
ap=ar
goto P
}
i: *_i32(a,uint32(l0)+40)=0
*_i32(a,uint32(l0)+32)=v
goto f
O: *_i32(a,uint32(l0)+36)=ak-1
goto f
Q:be= *_i32(a,uint32(l0)+4)
bf= *_i32(a,uint32(be)+320)
*_i32(a,uint32(l0)+4)=bf
N=15
goto R
S:aq=N-1
goto T
}
func Fn18756(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,Y,c,B,Z,aa,ab,C,b,ac,D,ad,E,o,ae,af int32
var ag,p,F,d,G,q,f,g,e,ah,H,ai,aj,ak,h,al int32
var I,am,J,K,L,r,an,s,t,u,N,O,P,v,Q,w int32
var R,i,ao,S,x,ap,aq,ar,as,T,at,U,au,av,aw,y int32
var ax,j int32
var k,ay,l,n,az,aA,V,W,aB,X,z int64
A=0
Y=m.G0
c=Y-16
m.G0=c
B= *_i32(a,uint32(l2))
if B==A{goto j
}
Z= *_i32(a,uint32(l2)+4)
aa= *_i32(a,uint32(l0)+16)
if aa==1{goto k
}
C=24
l:b=Fn18826(m,C,9131873,695)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if b==0{goto m
}
D=0
*_i32(a,uint32(b)+16)=D
*_i32(a,uint32(b)+4)=Z
*_i32(a,uint32(b))=B
*_i32(a,uint32(b)+20)=l0
ad= *_i32(a,uint32(l0)+16)
if ad==D{goto e
}
E=b+24
*_i32(a,uint32(b)+16)=E
o= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+8)=o
if o==0{goto e
}
ae= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,E,ae,o)
e:af= *_i32(a,uint32(l0)+8)
k=m.T0[af].(func(*base.Module,int32)int64)(m,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
p=A
n: *_i32(a,uint32(c)+12)=b
F= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(l0)+36)
ay= *_i64(a,uint32(d)+8)
l=ay&k
G= -1
n=l
o:q=0
f=G
p:g=base.I32_wrap_i64(n)<<6|8+q<<4
e=q
q:ah= *_i32(a,uint32(d))
H=ah+g
ai= *_i32(a,uint32(l0)+24)
if ai==0{goto r
}
ak= *_i32(a,uint32(H))
h=ak
s:if h==0{goto t
}
al= *_i32(a,uint32(d))
I=al+g-8
am= *_i32(a,uint32(l0)+24)
if am==0{goto u
}
V= *_i64(a,uint32(I))
*_i64(a,uint32(c))=V
W=V
v:if k!=W{goto f
}
J= *_i32(a,uint32(c)+12)
K= *_i32(a,uint32(J)+16)
if K==0{goto b
}
L= *_i32(a,uint32(h)+16)
if L==0{goto b
}
r= *_i32(a,uint32(J)+8)
an= *_i32(a,uint32(h)+8)
if r!=an{goto b
}
s=0
if r==s{w=s
goto g
}
t=K
u=L
N=r
w:O=int32(*_u8(a,uint32(t)))
P=int32(*_u8(a,uint32(u)))
if O==P{goto x
}
w=O-P
g:if w!=0{goto f
}
b:y=0
h:Fn18829(m,b,9131873,715)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
j=y
c:m.G0=c+16
return j
j:j=0
goto c
k:ab= *_i32(a,uint32(l1))
C=ab+24
goto l
a:return 0
m:j= -1
goto c
y:U= -1
if p==5{y=U
goto h
}
au= *_i32(a,uint32(l0)+40)
av=Fn18758(m,l0,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{p=p+1
goto n
}
y=U
goto h
d:ao= *_i32(a,uint32(d))
S=base.I32_wrap_i64(z)
x=ao+S<<6+i<<4
ap= *_i32(a,uint32(l0)+24)
if ap==0{goto z
}
*_i64(a,uint32(x))=k
as= *_i32(a,uint32(c)+12)
*_i32(a,uint32(x)+8)=as
i:T=1
at= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=at+T
j=T
goto c
A:if f== -1{goto y
}
i=f
z=l
goto d
B:if F!=0{goto C
}
D:goto A
f:R=e+1
if R!=4{g=g+16
e=R
goto q
}
goto B
E:if base.B2i32(e==3)==0{q=e+1
f=e
goto p
}
i=3
z=l
goto d
r:aj= *_i32(a,uint32(H))
h=aj
goto s
t:if F==0{goto E
}
i=e
z=n
goto d
u:az= *_i64(a,uint32(I))
*_i64(a,uint32(c))=az
aA= *_i64(a,uint32(c))
W=aA
goto v
x:v=1
Q=N-v
if Q!=0{t=t+v
u=u+v
N=Q
goto w
}
w=s
goto g
C:aB= *_i64(a,uint32(d)+8)
X=aB&(n+1)
if X!=l{G=f
n=X
goto o
}
goto D
z: *_i64(a,uint32(x))=k
aq= *_i32(a,uint32(d))
ar= *_i32(a,uint32(c+12))
*_i32(a,uint32(aq+S<<6+i<<4+8))=ar
goto i
goto i
}
func Fn19313(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,ax,c,d,g,n,o,p,ay,N,az,q,j,O,P,Q int32
var r,R,S,s,t,T,U,u,v,V,w,x,W,y,z,X int32
var Y,Z,aa,ab,ac,ad,ae,aA,A,af,ag,B,ah,C,D,ai int32
var E,F,aj,G,H,ak,al,I,J,am,aB,K,aC,aD,aE,aF int32
var an,aG,aH,aI,ao,ap,aJ,aK,aL,aM,aq,ar,aN,aO,aP,aQ int32
var aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6 int32
var a7,a8,a9,ba,as,bb,at,i,L,k,bc,bd,be,h,bf,bg int32
var l,bh,bi,f,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,bw,bx,by,bz,au,av,bA,aw,bB,bC,bD,bE,bF,b int32
e=0
ax=m.G0
c=ax-96
m.G0=c
d= *_i32(a,uint32(l1)+12)
g= *_i32(a,uint32(d)+16)
if g!=0{goto h
}
J=e
i:am= *_i32(a,uint32(d)+72)
if am==0{goto j
}
aB= *_i32(a,uint32(am))
K=aB
k:aC=Fn17217(m,l0,l2,128)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{b=e
goto b
}
aE= *_i32(a,uint32(l1)+8)
aF= *_i32(a,uint32(aE))
if aF==912{goto l
}
an=9328761
m: *_i32(a,uint32(c)+80)=an
aG=Fn17237(m,l0,9604756,c+80)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG<=0{b=e
goto b
}
if l3==0{goto d
}
aI= *_i32(a,uint32(d)+24)
if aI==0{goto d
}
*_i32(a,uint32(c)+64)=J
ao=0
if ao<K{goto n
}
ap=ao
o: *_i32(a,uint32(c)+68)=ap+2
aJ=Fn17237(m,l0,9823695,c- -64)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ<=0{b=e
goto b
}
aq=9360972
ar=9360807
p:aN= *_i32(a,uint32(d)+16)
aO=Fn18163(m,l0,aq,aN,l2)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{b=e
goto b
}
aQ= *_i32(a,uint32(d)+20)
aR=Fn18163(m,l0,ar,aQ,l2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{b=e
goto b
}
if l3==0{goto e
}
aT= *_i32(a,uint32(d)+24)
aU=Fn18163(m,l0,9360790,aT,l2)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{b=e
goto b
}
aW= *_i32(a,uint32(d)+28)
aX=Fn18163(m,l0,9362405,aW,l2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{b=e
goto b
}
aZ= *_i32(a,uint32(d)+32)
a0=Fn18163(m,l0,9362367,aZ,l2)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{b=e
goto b
}
a2= *_i32(a,uint32(d)+36)
a3=Fn18163(m,l0,9362394,a2,l2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{b=e
goto b
}
a5= *_i32(a,uint32(d)+40)
a6=Fn18163(m,l0,9362356,a5,l2)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{b=e
goto b
}
a8= *_i32(a,uint32(d)+44)
a9=Fn18163(m,l0,9360848,a8,l2)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{b=e
goto b
}
as= *_i32(a,uint32(d)+72)
if as==0{goto q
}
bb= *_i32(a,uint32(as))
at=bb
r:if at<=0{goto e
}
i=e
s:L= *_i32(a,uint32(d)+72)
k=0
if L==k{h=k
goto c
}
if i<0{h=k
goto c
}
bc= *_i32(a,uint32(L))
if bc<=i{h=k
goto c
}
bd= *_i32(a,uint32(L)+4)
be= *_i32(a,uint32(bd+i<<2))
h=be
c:bf=Fn17217(m,l0,l2,128)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf==0{goto t
}
l=i+3
*_i32(a,uint32(c)+32)=l
bh=Fn17237(m,l0,9362055,c+32)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh<=0{goto u
}
f=0
bj= *_i32(a,uint32(h))
bk=Fn18163(m,l0,9844351,bj,l2)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{b=f
goto b
}
bm=Fn17217(m,l0,l2,128)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{b=f
goto b
}
*_i32(a,uint32(c)+16)=l
bo=Fn17237(m,l0,9362028,c+16)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo<=0{b=f
goto b
}
bq= *_i32(a,uint32(h)+4)
br=Fn18163(m,l0,9844351,bq,l2)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br==0{b=f
goto b
}
bt=Fn17217(m,l0,l2,128)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt==0{b=f
goto b
}
*_i32(a,uint32(c))=l
bv=Fn17237(m,l0,9362040,c)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv<=0{b=f
goto b
}
bx= *_i32(a,uint32(h)+8)
by=Fn18163(m,l0,9844351,bx,l2)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by==0{b=f
goto b
}
au=l-2
av= *_i32(a,uint32(d)+72)
if av==0{goto v
}
bA= *_i32(a,uint32(av))
aw=bA
w:if au<aw{i=au
goto s
}
e:bB= *_i32(a,uint32(l1)+8)
bC= *_i32(a,uint32(bB))
if bC==912{goto x
}
f:b=1
b:m.G0=c+96
return b
h:n=0
o= *_i32(a,uint32(g)+4)
p=o-1
ay=int32(*_u8(a,uint32(g)+16))
if ay&4!=0{goto y
}
if o==0{goto z
}
aA= *_i32(a,uint32(g))
A= *_i32(a,uint32(aA+p<<2))
af=0
ag=16
B=int32(uint32(A)>>(uint(ag)%32))
if B!=0{goto A
}
ah=af
B:if B!=0{goto C
}
C=A
D:D=int32(uint32(C)>>8)
if D!=0{goto E
}
ai=0
F:if D!=0{goto G
}
E=C
H:F=int32(uint32(E)>>4)
if F!=0{goto I
}
aj=0
J:if F!=0{goto K
}
G=E
L:H=int32(uint32(G)>>2)
if H!=0{goto M
}
ak=0
N:if H!=0{goto O
}
al=G
P:I=p<<5|base.B2i32(A!=af)|ah|ai|aj|ak+base.B2i32(1<uint32(al))
g:J=I
goto i
y:N= *_i32(a,uint32(g)+8)
if 0<N{goto Q
}
ad=n
R:if o!=0{goto S
}
ae=0
T:I=ae
goto g
Q:az= *_i32(a,uint32(g))
q=az
j=p
O=n
P=N
Q=n
U:if j!=0{goto V
}
r= -1
W:R=0
S=16
s= *_i32(a,uint32(q))
t=int32(uint32(s)>>(uint(S)%32))
if t!=0{goto X
}
T=R
Y:U=0
if t!=0{goto Z
}
u=s
aa:v=int32(uint32(u)>>8)
if v!=0{goto ab
}
V=U
ac:if v!=0{goto ad
}
w=u
ae:x=int32(uint32(w)>>4)
if x!=0{goto af
}
W=0
ag:if x!=0{goto ah
}
y=w
ai:z=int32(uint32(y)>>2)
if z!=0{goto aj
}
X=0
ak:if z!=0{goto al
}
Y=y
am:if j!=0{goto an
}
Z=T|base.B2i32(s!=U)|V|W|X+base.B2i32(1<uint32(Y))
ao:aa=(r^-1)&32+O+Z
ab=1
ac=P-ab
if ac!=0{q=q+4
j=j-ab
O=aa
P=ac
Q=r
goto U
}
ad=aa
goto R
V:r=Q
goto W
X:T=S
goto Y
Z:u=t
goto aa
ab:V=8
goto ac
ad:w=v
goto ae
af:W=4
goto ag
ah:y=x
goto ai
aj:X=2
goto ak
al:Y=z
goto am
an:Z=R
goto ao
S:ae=ad
goto T
z:I=0
goto g
A:ah=ag
goto B
C:C=B
goto D
E:ai=8
goto F
G:E=D
goto H
I:aj=4
goto J
K:G=F
goto L
M:ak=2
goto N
O:al=H
goto P
j:K= -1
goto k
a:return 0
l:an=9207618
goto m
d: *_i32(a,uint32(c)+48)=J
aL=Fn17237(m,l0,9823639,c+48)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL<=0{b=e
goto b
}
aq=9360981
ar=9360813
goto p
n:ap=K
goto o
q:at= -1
goto r
t:b=0
goto b
u:b=0
goto b
v:aw= -1
goto w
x:bD= *_i32(a,uint32(d)+68)
bE=Fn19321(m,l0,1,bD,l2)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{b=0
goto b
}
goto f
goto f
}
func Fn20501(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var aK,b,g,h,i,j,v,I,J,aL,K,aM,k,w,x,L int32
var N,O,P,y,l,n,c,d,f,Q,aN,R,S,T,aO,U int32
var V,W,aP,X,Y,Z,aQ,aa,ab,ac,ad,aR,ae,af,ag,ah int32
var aS,ai,aj,ak,aT,al,am,an,ao,o,p,z,ap,aq,A,ar int32
var B,q,aU,aV,as,at,au,C,av,r,D,E,F,G,e,aW int32
var H,aX,s,aw,aY,ax,ay,aZ,az,aA,aB,aC,a0,aD,aE,a1 int32
var aF,aG,a2,aH,aI,aJ,t,u int32
aK=m.G0
b=aK-16
m.G0=b
g= *_i32(a,uint32(l4)+4)
h= *_i32(a,uint32(l4))
if l5!=0{goto o
}
if 8<=l2{goto p
}
C=l0
av=l1
r=l2
D=h
E=g
q:if r==0{aI=D
aJ=E
goto b
}
F= *_i32(a,uint32(C))
*_i32(a,uint32(b)+8)=F
G= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b)+12)=G
Fn20497(m,b+8,l3,0)
a=m.M
e=av+r
aW= *_i32(a,uint32(b)+12)
H=aW^E
aX= *_i32(a,uint32(b)+8)
s=aX^D
switch r-1{case 0:aH=e
goto c
case 1:aF=e
goto d
case 2:aD=e
goto e
case 3:aB=e
goto f
case 4:az=e
goto g
case 5:ax=e
goto h
case 6:goto r
default:t=G
u=F
}
a: *_i32(a,uint32(l4)+4)=t
*_i32(a,uint32(l4))=u
m.G0=b+16
return
b:t=aJ
u=aI
goto a
o:if 8<=l2{goto s
}
P=l0
y=l1
l=l2
n=h
c=g
t:if l==0{aI=n
aJ=c
goto b
}
d=P+l
f=0
switch l-1{case 0:ai=d
aj=f
ak=c
goto i
case 1:ae=d
af=f
ag=c
goto j
case 2:aa=d
ab=f
ac=c
goto k
case 3:X=d
Y=c
goto l
case 4:U=d
V=f
goto m
case 5:R=d
S=f
goto n
case 6:goto u
default:al=n
am=c
}
v: *_i32(a,uint32(b)+12)=am
*_i32(a,uint32(b)+8)=al
Fn20497(m,b+8,l3,1)
a=m.M
an= *_i32(a,uint32(b)+8)
*_i32(a,uint32(y))=an
ao= *_i32(a,uint32(b)+12)
*_i32(a,uint32(y)+4)=ao
t=ao
u=an
goto a
s:i=l0
j=l1
v=l2
I=h
J=g
w:aL= *_i32(a,uint32(i))
*_i32(a,uint32(b)+8)=aL^I
K=4
aM= *_i32(a,uint32(i+K))
*_i32(a,uint32(b)+12)=aM^J
k=8
Fn20497(m,b+k,l3,1)
a=m.M
w= *_i32(a,uint32(b)+8)
*_i32(a,uint32(j))=w
x= *_i32(a,uint32(b)+12)
*_i32(a,uint32(j+K))=x
L=i+k
N=j+k
O=v-k
if 15<uint32(v){i=L
j=N
v=O
I=w
J=x
goto w
}
P=L
y=N
l=O
n=w
c=x
goto t
i:aT=int32(*_u8(a,uint32(ai-1)))
al=aj|aT^n
am=ak
goto v
j:ah=ae-1
aS=int32(*_u8(a,uint32(ah)))
ai=ah
aj=aS<<8|af
ak=ag
goto i
k:ad=aa-1
aR=int32(*_u8(a,uint32(ad)))
ae=ad
af=aR<<16|ab
ag=ac
goto j
l:Z=X-1
aQ=int32(*_u8(a,uint32(Z)))
aa=Z
ab=aQ<<24
ac=Y
goto k
m:W=U-1
aP=int32(*_u8(a,uint32(W)))
X=W
Y=V|aP^c
goto l
n:T=R-1
aO=int32(*_u8(a,uint32(T)))
U=T
V=aO<<8|S
goto m
u:Q=d-1
aN=int32(*_u8(a,uint32(Q)))
R=Q
S=aN<<16
goto n
p:o=l0
p=l1
z=l2
ap=h
aq=g
x:A= *_i32(a,uint32(o))
*_i32(a,uint32(b)+8)=A
ar=4
B= *_i32(a,uint32(o+ar))
*_i32(a,uint32(b)+12)=B
q=8
Fn20497(m,b+q,l3,0)
a=m.M
aU= *_i32(a,uint32(b)+12)
*_i32(a,uint32(p+ar))=aq^aU
aV= *_i32(a,uint32(b)+8)
*_i32(a,uint32(p))=ap^aV
as=o+q
at=p+q
au=z-q
if 15<uint32(z){o=as
p=at
z=au
ap=A
aq=B
goto x
}
C=as
av=at
r=au
D=A
E=B
goto q
c: *_u8(a,uint32(aH-1))=uint8(s)
t=G
u=F
goto a
d:aG=aF-1
a2=int32(uint32(s)>>8)
*_u8(a,uint32(aG))=uint8(a2)
aH=aG
goto c
e:aE=aD-1
a1=int32(uint32(s)>>16)
*_u8(a,uint32(aE))=uint8(a1)
aF=aE
goto d
f:aC=aB-1
a0=int32(uint32(s)>>24)
*_u8(a,uint32(aC))=uint8(a0)
aD=aC
goto e
g:aA=az-1
*_u8(a,uint32(aA))=uint8(H)
aB=aA
goto f
h:ay=ax-1
aZ=int32(uint32(H)>>8)
*_u8(a,uint32(ay))=uint8(aZ)
az=ay
goto g
r:aw=e-1
aY=int32(uint32(H)>>16)
*_u8(a,uint32(aw))=uint8(aY)
ax=aw
goto h
}
func Fn21492(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,P,B,D,d,b,j,k,l,n,o,q,r,s,t,u int32
var Q,R,S,T,U,V,W,X,Y,E,F,Z,C,A,aa,ab int32
var ac,v,w,x,y,z,e,f,g,h,i,G,H,I,ad,ae int32
var J,af,ag,K,ah,L,ai,aj,N,ak,al,O,am,an,ao,ap int32
var aq,ar,as,at,au,p int32
c=0
P=m.G0
B=P-16
m.G0=B
if l0==c{p=c
goto b
}
if l1==0{goto f
}
D= *_i32(a,uint32(l1))
if D==0{goto f
}
d=l1
b=D
j=c
k=c
l=c
n=c
o=c
q=c
r=c
s=c
t=c
u=c
k:Q=int32(*_u8(a,uint32(b)))
switch Q-101{case 0:goto l
default:v=j
w=k
x=l
y=n
z=o
e=q
f=r
g=s
h=t
i=u
case 6:goto m
}
d:G=d+20
H= *_i32(a,uint32(G))
if H!=0{d=G
b=H
j=v
k=w
l=x
n=y
o=z
q=e
r=f
s=g
t=h
u=i
goto k
}
if e==0{goto g
}
I= *_i32(a,uint32(l0)+12)
if I== -1{goto n
}
J=I
o:af=Fn18897(m,e,J)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto g
}
p=0
b:m.G0=B+16
return p
f:p=1
goto b
c:v=j
w=k
x=l
y=n
z=o
e=q
f=r
g=s
h=t
i=u
goto d
e:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9111179,A,8674708)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(B))=b
Fn17930(m,57,252,9040380,B)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
p=0
goto b
m:S=int32(*_u8(a,uint32(b)+1))
if S!=100{goto c
}
T=int32(*_u8(a,uint32(b)+2))
if T!=102{goto c
}
U=int32(*_u8(a,uint32(b)+3))
if U!=45{goto c
}
V=int32(*_u8(a,uint32(b)+4))
switch V-100{case 0:goto p
default:v=j
w=k
x=l
y=n
z=o
e=q
f=r
g=s
h=t
i=u
goto d
case 11:goto q
case 16:goto r
case 17:goto s
}
l:R=Fn37990(m,8969803,b+1)
a=m.M
if R!=0{goto c
}
if j==0{v=d
w=k
x=l
y=n
z=o
e=d
f=r
g=s
h=t
i=u
goto d
}
A=339
goto e
s:E=int32(*_u8(a,uint32(b)+5))
if E!=107{goto t
}
F=int32(*_u8(a,uint32(b)+6))
if F!=109{goto u
}
Z=int32(*_u8(a,uint32(b)+7))
C=Z
h:if C!=0{goto c
}
if o==0{v=j
w=k
x=l
y=n
z=d
e=q
f=r
g=s
h=t
i=d
goto d
}
A=412
goto e
r:Y=Fn37990(m,8924492,b+5)
a=m.M
if Y!=0{goto c
}
if k==0{v=j
w=d
x=l
y=n
z=o
e=q
f=r
g=s
h=d
i=u
goto d
}
A=401
goto e
q:X=Fn37990(m,8762439,b+5)
a=m.M
if X!=0{goto c
}
if l==0{v=j
w=k
x=d
y=n
z=o
e=q
f=r
g=d
h=t
i=u
goto d
}
A=390
goto e
p:W=Fn37990(m,8464904,b+5)
a=m.M
if W!=0{goto c
}
if n==0{v=j
w=k
x=l
y=d
z=o
e=q
f=d
g=s
h=t
i=u
goto d
}
A=379
goto e
t:C=107-E
goto h
u:C=109-F
goto h
a:return 0
g:if h!=0{goto v
}
w:if f==0{goto i
}
N= *_i32(a,uint32(l0)+20)
if N!=0{goto x
}
O=9844351
y:am=Fn18915(m,f,O)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto i
}
p=0
goto b
n:ad= *_i32(a,uint32(l0)+4)
ae= *_i32(a,uint32(ad)+32)
J=int32(uint32(ae)>>12)&1
goto o
v:K=0
ah= *_i32(a,uint32(l0)+16)
switch ah{case 0:L=9844351
case 1:goto z
default:p=K
goto b
}
A:ai=Fn18915(m,h,L)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{p=K
goto b
}
goto w
z:L=9286588
goto A
i:if g==0{goto j
}
ao= *_i32(a,uint32(l0)+32)
ap=Fn18902(m,g,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto j
}
p=0
goto b
x:ak=Fn18080(m,N)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
O=ak
goto y
j:if i==0{goto f
}
ar= *_i32(a,uint32(l0)+24)
as= *_i32(a,uint32(l0)+28)
at=Fn18924(m,i,ar,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto f
}
p=0
goto b
}
func Fn22128(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var K,L,N,t,O,c,P,u,Q,v,R,S,T,U,e,V int32
var f,W,X,Y,w,Z,aa,g,ab,ac,ad,h,ae,af,ag,ah int32
var i,ai,aj,ak,al,j,am,an,ao,ap,k,aq,ar,l,x,as int32
var y,n,z,A,B,o,at,au,av,aw,C,D,d,ax,ay,az int32
var aA,E,aB,F,G,aC,aD,aE,aF,aG,p,aH,H,aI,b,aJ int32
var q,aK int32
var r,I,aL,aM,s,J int64
_,_,_=P,S,W
K=m.G0
L=m.G4
if K-L<65536{goto e
}
N=m.G0
m.G0=N-32
r= *_i64(a,uint32(l0)+112)
t=Fn14000(m)
a=m.M
if r<=0{goto f
}
O=m.G0
c=O-16
m.G0=c
*_i64(a,uint32(c)+8)=0
I=1000000000
P=Fn37745(m,0,I,c+8)
a=m.M
aL= *_i64(a,uint32(c)+8)
aM=base.I64_div_u_s(aL,I)
m.G0=c+16
s=aM
g:u= *_i32(a,uint32(l0))
if u!=0{goto h
}
i:v= *_i32(a,uint32(l0)+136)
switch v-1{case 0:goto j
case 1:goto k
default:e=v
}
l:if e!=0{goto m
}
V= *_i32(a,uint32(l0)+64)
f=0
W=Fn22129(m,l0,V,f,f,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+136)
w=Y
n:switch w{case 0:goto o
default:case 2:goto p
}
j:af= *_i32(a,uint32(l0)+64)
if uint32(af)<uint32(l3){goto q
}
aj= *_i32(a,uint32(l0)+68)
if uint32(aj)<uint32(l2){goto r
}
an= *_i32(a,uint32(l0)+92)
if uint32(an)<uint32(l6){goto s
}
ar= *_i32(a,uint32(l0)+56)
if t!=ar{goto t
}
l=0
u:x= *_i32(a,uint32(l0)+100)
if x!=0{goto v
}
n=l
w:if 0<r{goto x
}
o=n
y:at= *_i32(a,uint32(l0)+24)
if at!=0{goto z
}
D=o
A:if D|l4==0{goto B
}
d=0
ax=Fn22131(m,l0,l4,d,d,l5,l6)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{F=0
G=d
goto c
}
Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9130260,691,8892872)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
E=0
Fn17930(m,57,197,E,E)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b=d
b:aJ= *_i32(a,uint32(l0))
if aJ==0{q=b
goto d
}
q=b
d:aK=m.G0
m.G0=aK+32
return q
e:base.Wasm_trap_unreachable()
for{}
f:s=0
goto g
h:Q= *_i32(a,uint32(u))
if base.B2i32(Q==1)==0{q=0
goto d
}
goto i
k:R= *_i32(a,uint32(l0)+12)
S=m.T0[R].(func(*base.Module,int32)int32)(m,l0)
a=m.M
T=m.ExcPending
if T==0{U= *_i32(a,uint32(l0)+136)
e=U
goto l
}
a:return 0
o:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9130260,652,8892872)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
h=0
Fn17930(m,57,193,h,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b=h
goto b
p:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9130260,648,8892872)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
g=0
Fn17930(m,57,192,g,g)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b=g
goto b
m:w=e
goto n
q:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9130260,657,8892872)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i=0
Fn17930(m,57,181,i,i)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b=i
goto b
r:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9130260,662,8892872)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
j=0
Fn17930(m,57,196,j,j)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b=j
goto b
s:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9130260,666,8892872)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
k=0
Fn17930(m,57,184,k,k)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b=k
goto b
t: *_i32(a,uint32(l0)+56)=t
l=1
goto u
v:as= *_i32(a,uint32(l0)+96)
if uint32(x)<=uint32(as){goto C
}
y=l
D:n=y
goto w
C:y=1
goto D
x:z=1
J= *_i64(a,uint32(l0)+104)
if r<=s-J{goto E
}
A=n
F:if s<J{goto G
}
B=A
H:o=B
goto y
E:A=z
goto F
G:B=z
goto H
c:aC= *_i32(a,uint32(l0)+20)
aD=m.T0[aC].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,F,G)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto I
}
H=1
aI= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(l0)+96)=aI+H
b=H
goto b
z:au=Fn22130(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l0)+128)
if au!=aw{goto J
}
C=o
K:D=C
goto A
J:C=1
goto K
B:F=l5
G=l6
goto c
I: *_i32(a,uint32(l0)+136)=2
Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9130260,700,8892872)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
p=0
Fn17930(m,57,191,p,p)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b=p
goto b
}
func Fn22131(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var C,D,E,c,q,F,G,H,I,f,J,g,K,L,N,r int32
var O,P,h,Q,R,S,i,T,U,V,W,j,X,Y,Z,aa int32
var k,ab,s,ac,ad,ae,l,af,n,o,t,u,v,w,ag,ah int32
var ai,aj,ak,p,al,x,y,am,an,ao,e,ap,aq,ar,as,at int32
var z,au,av,aw,ax,ay,A,az,d,aA,aB,aC,aD,aE,aF,aG int32
var aH,b int32
var B,aI,aJ int64
_,_,_=G,K,aA
C=m.G0
D=m.G4
if C-D<65536{goto h
}
E=m.G0
c=E-16
m.G0=c
*_i32(a,uint32(c)+12)=0
q= *_i32(a,uint32(l0)+136)
switch q-1{case 0:goto i
case 1:goto j
default:f=q
}
k:if f!=0{goto l
}
J= *_i32(a,uint32(l0)+64)
g=0
K=Fn22129(m,l0,J,g,g,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+136)
r=N
m:switch r{case 0:goto n
default:case 2:goto o
}
i:if l2==0{goto d
}
U= *_i32(a,uint32(l0)+72)
if uint32(l3)<uint32(U){goto p
}
Y= *_i32(a,uint32(l0)+76)
if uint32(l3)<=uint32(Y){goto d
}
Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9130260,514,9067360)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
k=0
Fn17930(m,36,106,k,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+136)=2
b=k
b:m.G0=c+16
return b
h:base.Wasm_trap_unreachable()
for{}
j:F= *_i32(a,uint32(l0)+12)
G=m.T0[F].(func(*base.Module,int32)int32)(m,l0)
a=m.M
H=m.ExcPending
if H==0{I= *_i32(a,uint32(l0)+136)
f=I
goto k
}
a:return 0
n:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9130260,502,9067360)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
i=0
Fn17930(m,57,193,i,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=i
goto b
o:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9130260,498,9067360)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
h=0
Fn17930(m,57,192,h,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b=h
goto b
l:r=f
goto m
d:s=0
if l4==s{n=s
goto e
}
ac= *_i32(a,uint32(l0)+92)
if uint32(l5)<=uint32(ac){n=l5
goto e
}
Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9130260,523,9067360)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
l=0
Fn17930(m,57,184,l,l)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b=l
goto b
p:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9130260,509,9067360)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
j=0
Fn17930(m,36,124,j,j)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+136)=2
b=j
goto b
e: *_i32(a,uint32(l0)+136)=2
o=1
t= *_i32(a,uint32(l0)+120)
u=t+o
if uint32(u)<=uint32(o){goto q
}
v=u
r:if t!=0{goto s
}
w=0
t: *_i32(a,uint32(l0)+124)=w
if l2==0{goto u
}
ag= *_i32(a,uint32(l0)+16)
ah=m.T0[ag].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l2,l3,l4,n)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{x=0
y=0
goto f
}
Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9130260,551,9067360)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
p=0
Fn17930(m,57,204,p,p)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b=p
goto b
q:v=o
goto r
s:w=v
goto t
f:am= *_i32(a,uint32(l0)+64)
an= *_i32(a,uint32(l0)+72)
ao= *_i32(a,uint32(l0)+76)
e=Fn22133(m,l0,c+12,am,an,ao,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+72)
if uint32(aq)<=uint32(e){goto v
}
g:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9130260,566,9067360)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
z=0
Fn17930(m,57,189,z,z)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c:aF= *_i32(a,uint32(c)+12)
Fn22134(m,l0,aF,e)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l0)+136)
b=base.B2i32(aH==1)
goto b
u:x=l4
y=n
goto f
w:av= *_i32(a,uint32(c)+12)
aw= *_i32(a,uint32(l0)+16)
ax=m.T0[aw].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,av,e,x,y)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{goto c
}
A=1
*_i32(a,uint32(l0)+96)=A
*_i32(a,uint32(l0)+136)=A
az=m.G0
d=az-16
m.G0=d
*_i64(a,uint32(d)+8)=0
B=1000000000
aA=Fn37745(m,0,B,d+8)
a=m.M
aI= *_i64(a,uint32(d)+8)
aJ=base.I64_div_u_s(aI,B)
m.G0=d+16
*_i64(a,uint32(l0)+104)=aJ
aB= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(l0)+120)=aB
aC= *_i32(a,uint32(l0)+24)
if aC==0{goto c
}
aD=Fn22130(m,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(l0)+128)=aD
goto c
v:ar= *_i32(a,uint32(l0)+76)
if uint32(e)<=uint32(ar){goto w
}
goto g
goto g
}
func Fn22163(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,s,e,t,U,i,v,j,k,w,V,l,W,X,x int32
var Y,Z,aa,y,ab,ac,ad,z,ae,af,ag,A,B,ah,ai,aj int32
var ak,n,f,C,D,E,c,F,al,o,p,q,G,am,r,an int32
var ao,H,ap,aq,ar,I,as,at,au,J,av,aw,ax,K,L,ay int32
var az,aA,aB,N,O,u,P,g,aC,aD,h int32
var Q,R,aE,aF,S,T,aG,aH int64
d=m.G0
b=d+ -64
m.G0=b
if l1==0{goto b
}
if l2==0{goto b
}
s= *_i32(a,uint32(l0)+92)
if s==0{n=l1
f=l2
goto c
}
e=16-s
if uint32(l2)<uint32(e){n=l1
f=l2
goto c
}
t=l0+76
if e!=0{goto e
}
f:Q= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(b)+8)=Q
R= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(b))=R
*_i64(a,uint32(b)+16)=R
*_i64(a,uint32(b)+24)=Q
U= *_i32(a,uint32(l0)+20)
if U!=16{goto g
}
i=32
h: *_i32(a,uint32(b)+60)=16
v=l0+96
j=0
i:k=l0+j
w=k+96
V=int32(*_u8(a,uint32(w)))
l=b+j
W=int32(*_u8(a,uint32(l)))
X=V^W
*_u8(a,uint32(w))=uint8(X)
x=k+97
Y=int32(*_u8(a,uint32(x)))
Z=int32(*_u8(a,uint32(l+1)))
aa=Y^Z
*_u8(a,uint32(x))=uint8(aa)
y=k+98
ab=int32(*_u8(a,uint32(y)))
ac=int32(*_u8(a,uint32(l+2)))
ad=ab^ac
*_u8(a,uint32(y))=uint8(ad)
z=k+99
ae=int32(*_u8(a,uint32(z)))
af=int32(*_u8(a,uint32(l+3)))
ag=ae^af
*_u8(a,uint32(z))=uint8(ag)
A=j+4
if i!=A{j=A
goto i
}
B=0
ah= *_i32(a,uint32(l0)+8)
ai=Fn18035(m,ah,v,d+-4,v,i)
a=m.M
aj=m.ExcPending
if aj!=0{goto d
}
if ai==0{h=B
goto a
}
ak= *_i32(a,uint32(b)+60)
if ak!=i{h=B
goto a
}
*_i32(a,uint32(l0)+92)=0
n=l1+e
f=l2-e
c:if 16<=uint32(f){goto j
}
P=n
g=f
k:if g==0{goto b
}
if g!=0{goto l
}
m:aD= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=aD+g
b:h=1
a:m.G0=b- -64
return h
e:base.MemoryCopy(m,s+t,l1,e)
goto f
g:aE= *_i64(a,uint32(t)+8)
*_i64(a,uint32(b)+40)=aE
aF= *_i64(a,uint32(t))
*_i64(a,uint32(b)+32)=aF
i=48
goto h
d:return 0
j:C=l0+96
D=d+ -32
E=d+ -48
c=n
F=f
n:S= *_i64(a,uint32(c))
*_i64(a,uint32(E))=S
T= *_i64(a,uint32(c)+8)
*_i64(a,uint32(E)+8)=T
*_i64(a,uint32(b)+8)=T
*_i64(a,uint32(b))=S
al= *_i32(a,uint32(l0)+20)
if al!=16{goto o
}
o=32
p: *_i32(a,uint32(b)+60)=16
p=0
q:q=l0+p
G=q+96
am=int32(*_u8(a,uint32(G)))
r=b+p
an=int32(*_u8(a,uint32(r)))
ao=am^an
*_u8(a,uint32(G))=uint8(ao)
H=q+97
ap=int32(*_u8(a,uint32(H)))
aq=int32(*_u8(a,uint32(r+1)))
ar=ap^aq
*_u8(a,uint32(H))=uint8(ar)
I=q+98
as=int32(*_u8(a,uint32(I)))
at=int32(*_u8(a,uint32(r+2)))
au=as^at
*_u8(a,uint32(I))=uint8(au)
J=q+99
av=int32(*_u8(a,uint32(J)))
aw=int32(*_u8(a,uint32(r+3)))
ax=av^aw
*_u8(a,uint32(J))=uint8(ax)
K=p+4
if o!=K{p=K
goto q
}
L=0
ay= *_i32(a,uint32(l0)+8)
az=Fn18035(m,ay,C,d+-4,C,o)
a=m.M
aA=m.ExcPending
if aA!=0{goto d
}
if az==0{h=L
goto a
}
aB= *_i32(a,uint32(b)+60)
if aB!=o{h=L
goto a
}
N=16
O=c+N
u=F-N
if 15<uint32(u){c=O
F=u
goto n
}
P=O
g=u
goto k
o:aG= *_i64(a,uint32(c)+8)
*_i64(a,uint32(D)+8)=aG
aH= *_i64(a,uint32(c))
*_i64(a,uint32(D))=aH
o=48
goto p
l:aC= *_i32(a,uint32(l0)+92)
base.MemoryCopy(m,l0+aC+76,P,g)
goto m
}
func Fn22713(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var cY,b,D,E,F,G,aq,aT,aU,cZ,c0,H,aV,aW,aX,d int32
var w,ar,I,e,aY,as,c1,c2,J,K,aZ,a0,f,c3,c4,a1 int32
var o,a2,x,a3,L,a4,a5,at,a6,N,O,c5,a7,c6,a8,c7 int32
var a9,c8,ba,bb,au,av,aw,bc,bd,be,bf,ax,P,Q,c,g int32
var y,bg,c9,bh,bi,bj,da,bk,bl,bm,db,bn,bo,bp,dc,bq int32
var br,bs,bt,dd,bu,bv,bw,bx,de,by,bz,bA,df,bB,bC,R int32
var bD,bE,bF,h,z,ay,S,i,bG,az,dg,dh,T,U,bH,bI int32
var j,di,dj,bJ,p,bK,A,bL,V,bM,bN,aA,bO,W,X,dk int32
var bP,dl,bQ,dm,bR,dn,bS,bT,bU,bV,Y,Z,aB,bW,bX,aC int32
var aD,aa,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,k,ab,B int32
var q,aE,b9,do,dp,r,dq,s,ac,ad,ca,cb,dr,aF,aG,cc int32
var cd,ce,cf,aH,cg,ae,af,ds,dt,ch,du,ci,dv,cj,dw,dx int32
var aI,ck,cl,cm,aJ,cn,ag,aK,aL,aM,aN,ah,co,cp,cq,cr int32
var cs,ct,cu,cv,cw,cx,cy,l,ai,C,t,aO,cz,dy,dz,u int32
var dA,v,aj,ak,cA,cB,dB,aP,aQ,cC,cD,cE,cF,aR,cG,al int32
var am,dC,dD,cH,dE,cI,dF,cJ,n,dG,aS,dH,an,cK,dI,cL int32
var cM,dJ,cN,cO,cP,cQ,dK,cR,cS,dL,cT,cU,dM,cV,cW,cX int32
var ao,ap int32
cY=m.G0
b=cY-16
m.G0=b
D= *_i32(a,uint32(l4)+4)
E= *_i32(a,uint32(l4))
if l5!=0{goto q
}
if 8<=l2{goto r
}
aJ=l0
cn=l1
ag=l2
aK=E
aL=D
s:if ag==0{cW=aK
cX=aL
goto b
}
aM= *_i32(a,uint32(aJ))
*_i32(a,uint32(b)+8)=aM
aN= *_i32(a,uint32(aJ)+4)
*_i32(a,uint32(b)+12)=aN
ah=b+8
co= *_i32(a,uint32(ah)+4)
cp=16
cq= *_i32(a,uint32(ah))
cr=cq
cs=co
ct=int32(uint32(cq)>>(uint(cp)%32))
cu=l3+252
cv=int32(uint32(co)>>(uint(cp)%32))
cw=3
cx=5
t:cy=65535
l=cr&cy
ai=cs&cy
C=ct
t=cu
aO=cv
cz=cx
u:dy= *_i32(a,uint32(t-8))
dz= *_i32(a,uint32(t))
u=aO<<11|int32(uint32(aO)>>5)-(dz+((l^C)&ai^l))
dA= *_i32(a,uint32(t-4))
v=ai<<13|int32(uint32(ai)>>3)-(dA+(u^(l^u)&C))
aj=C<<14|int32(uint32(C)>>2)-(dy+((u^v)&l^v))
ak=65535
cA=aj&ak
cB=1
dB= *_i32(a,uint32(t-12))
aP=u&ak
aQ=l<<15|int32(uint32(l)>>(uint(cB)%32))-(dB+(aj&(aP^-1)|u&v))
cC=aQ&ak
cD=v&ak
cE=t-16
cF=cz-cB
if cF!=0{l=cC
ai=cD
C=cA
t=cE
aO=aP
cz=cF
goto u
}
aR=cw-1
if aR!=0{goto v
}
cJ=16
*_i32(a,uint32(ah)+4)=cD|aP<<(uint(cJ)%32)
*_i32(a,uint32(ah))=cC|cA<<(uint(cJ)%32)
n=cn+ag
dG= *_i32(a,uint32(b)+12)
aS=dG^aL
dH= *_i32(a,uint32(b)+8)
an=dH^aK
switch ag-1{case 0:cV=n
goto c
case 1:cT=n
goto d
case 2:cR=n
goto e
case 3:cP=n
goto f
case 4:cN=n
goto g
case 5:cL=n
goto h
case 6:goto w
default:ao=aN
ap=aM
}
a: *_i32(a,uint32(l4)+4)=ao
*_i32(a,uint32(l4))=ap
m.G0=b+16
return
b:ao=cX
ap=cW
goto a
q:if 8<=l2{goto x
}
bf=l0
ax=l1
P=l2
Q=E
c=D
y:if P==0{cW=Q
cX=c
goto b
}
g=bf+P
y=0
switch P-1{case 0:by=g
bz=y
bA=c
goto i
case 1:bu=g
bv=y
bw=c
goto j
case 2:bq=g
br=y
bs=c
goto k
case 3:bn=g
bo=c
goto l
case 4:bk=g
bl=y
goto m
case 5:bh=g
bi=y
goto n
case 6:goto z
default:bB=Q
bC=c
}
A: *_i32(a,uint32(b)+12)=bC
*_i32(a,uint32(b)+8)=bB
R=b+8
bD= *_i32(a,uint32(R)+4)
bE=16
bF= *_i32(a,uint32(R))
h=int32(uint32(bD)>>(uint(bE)%32))
z=bD
ay=bF
S=int32(uint32(bF)>>(uint(bE)%32))
i=l3
bG=3
az=5
o:dg= *_i32(a,uint32(i+12))
dh= *_i32(a,uint32(i))
T= -1
U=65535
bH=(dh+(S&(h^T)+ay+h&z))&U
bI=1
j=bH<<(uint(bI)%32)|int32(uint32(bH)>>15)
di= *_i32(a,uint32(i+8))
dj= *_i32(a,uint32(i+4))
bJ=(dj+S+z&(j^T)+h&j)&U
p=bJ<<2|int32(uint32(bJ)>>14)
bK=(di+z+h&(p^T)+j&p)&U
A=bK<<3|int32(uint32(bK)>>13)
bL=(dg+h+j&(A^T)+A&p)&U
V=bL<<5|int32(uint32(bL)>>11)
bM=i+16
bN=az-bI
if bN!=0{h=V
z=A
ay=j
S=p
i=bM
az=bN
goto o
}
aA=bG-1
if aA!=0{goto B
}
bS=65535
bT=16
*_i32(a,uint32(R)+4)=A&bS|V<<(uint(bT)%32)
*_i32(a,uint32(R))=j&bS|p<<(uint(bT)%32)
bU= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ax))=bU
bV= *_i32(a,uint32(b)+12)
*_i32(a,uint32(ax)+4)=bV
ao=bV
ap=bU
goto a
x:F=l0
G=l1
aq=l2
aT=E
aU=D
C:cZ= *_i32(a,uint32(F))
*_i32(a,uint32(b)+8)=cZ^aT
c0= *_i32(a,uint32(F+4))
*_i32(a,uint32(b)+12)=c0^aU
H=b+8
aV= *_i32(a,uint32(H)+4)
aW=16
aX= *_i32(a,uint32(H))
d=int32(uint32(aV)>>(uint(aW)%32))
w=aV
ar=aX
I=int32(uint32(aX)>>(uint(aW)%32))
e=l3
aY=3
as=5
p:c1= *_i32(a,uint32(e+12))
c2= *_i32(a,uint32(e))
J= -1
K=65535
aZ=(c2+(I&(d^J)+ar+d&w))&K
a0=1
f=aZ<<(uint(a0)%32)|int32(uint32(aZ)>>15)
c3= *_i32(a,uint32(e+8))
c4= *_i32(a,uint32(e+4))
a1=(c4+I+w&(f^J)+d&f)&K
o=a1<<2|int32(uint32(a1)>>14)
a2=(c3+w+d&(o^J)+f&o)&K
x=a2<<3|int32(uint32(a2)>>13)
a3=(c1+d+f&(x^J)+x&o)&K
L=a3<<5|int32(uint32(a3)>>11)
a4=e+16
a5=as-a0
if a5!=0{d=L
w=x
ar=f
I=o
e=a4
as=a5
goto p
}
at=aY-1
if at!=0{goto D
}
ba=65535
bb=16
*_i32(a,uint32(H)+4)=x&ba|L<<(uint(bb)%32)
*_i32(a,uint32(H))=f&ba|o<<(uint(bb)%32)
au= *_i32(a,uint32(b)+8)
*_i32(a,uint32(G))=au
av= *_i32(a,uint32(b)+12)
*_i32(a,uint32(G+4))=av
aw=8
bc=F+aw
bd=G+aw
be=aq-aw
if 15<uint32(aq){F=bc
G=bd
aq=be
aT=au
aU=av
goto C
}
bf=bc
ax=bd
P=be
Q=au
c=av
goto y
D:if at==2{goto E
}
a6=5
F:N=63
O=2
c5= *_i32(a,uint32(l3+L&N<<(uint(O)%32)))
a7=c5+f
c6= *_i32(a,uint32(l3+a7&N<<(uint(O)%32)))
a8=c6+o
c7= *_i32(a,uint32(l3+a8&N<<(uint(O)%32)))
a9=c7+x
c8= *_i32(a,uint32(l3+a9&N<<(uint(O)%32)))
d=c8+L
w=a9
ar=a7
I=a8
e=a4
aY=at
as=a6
goto p
E:a6=6
goto F
i:df=int32(*_u8(a,uint32(by-1)))
bB=bz|df^Q
bC=bA
goto A
j:bx=bu-1
de=int32(*_u8(a,uint32(bx)))
by=bx
bz=de<<8|bv
bA=bw
goto i
k:bt=bq-1
dd=int32(*_u8(a,uint32(bt)))
bu=bt
bv=dd<<16|br
bw=bs
goto j
l:bp=bn-1
dc=int32(*_u8(a,uint32(bp)))
bq=bp
br=dc<<24
bs=bo
goto k
m:bm=bk-1
db=int32(*_u8(a,uint32(bm)))
bn=bm
bo=bl|db^c
goto l
n:bj=bh-1
da=int32(*_u8(a,uint32(bj)))
bk=bj
bl=da<<8|bi
goto m
z:bg=g-1
c9=int32(*_u8(a,uint32(bg)))
bh=bg
bi=c9<<16
goto n
B:if aA==2{goto G
}
bO=5
H:W=63
X=2
dk= *_i32(a,uint32(l3+V&W<<(uint(X)%32)))
bP=dk+j
dl= *_i32(a,uint32(l3+bP&W<<(uint(X)%32)))
bQ=dl+p
dm= *_i32(a,uint32(l3+bQ&W<<(uint(X)%32)))
bR=dm+A
dn= *_i32(a,uint32(l3+bR&W<<(uint(X)%32)))
h=dn+V
z=bR
ay=bP
S=bQ
i=bM
bG=aA
az=bO
goto o
G:bO=6
goto H
r:Y=l0
Z=l1
aB=l2
bW=E
bX=D
I:aC= *_i32(a,uint32(Y))
*_i32(a,uint32(b)+8)=aC
aD= *_i32(a,uint32(Y+4))
*_i32(a,uint32(b)+12)=aD
aa=b+8
bY= *_i32(a,uint32(aa)+4)
bZ=16
b0= *_i32(a,uint32(aa))
b1=b0
b2=bY
b3=int32(uint32(b0)>>(uint(bZ)%32))
b4=l3+252
b5=int32(uint32(bY)>>(uint(bZ)%32))
b6=3
b7=5
J:b8=65535
k=b1&b8
ab=b2&b8
B=b3
q=b4
aE=b5
b9=b7
K:do= *_i32(a,uint32(q-8))
dp= *_i32(a,uint32(q))
r=aE<<11|int32(uint32(aE)>>5)-(dp+((k^B)&ab^k))
dq= *_i32(a,uint32(q-4))
s=ab<<13|int32(uint32(ab)>>3)-(dq+(r^(k^r)&B))
ac=B<<14|int32(uint32(B)>>2)-(do+((r^s)&k^s))
ad=65535
ca=ac&ad
cb=1
dr= *_i32(a,uint32(q-12))
aF=r&ad
aG=k<<15|int32(uint32(k)>>(uint(cb)%32))-(dr+(ac&(aF^-1)|r&s))
cc=aG&ad
cd=s&ad
ce=q-16
cf=b9-cb
if cf!=0{k=cc
ab=cd
B=ca
q=ce
aE=aF
b9=cf
goto K
}
aH=b6-1
if aH!=0{goto L
}
cj=16
*_i32(a,uint32(aa)+4)=cd|aF<<(uint(cj)%32)
*_i32(a,uint32(aa))=cc|ca<<(uint(cj)%32)
dw= *_i32(a,uint32(b)+12)
*_i32(a,uint32(Z+4))=bX^dw
dx= *_i32(a,uint32(b)+8)
*_i32(a,uint32(Z))=bW^dx
aI=8
ck=Y+aI
cl=Z+aI
cm=aB-aI
if 15<uint32(aB){Y=ck
Z=cl
aB=cm
bW=aC
bX=aD
goto I
}
aJ=ck
cn=cl
ag=cm
aK=aC
aL=aD
goto s
L:if aH==2{goto M
}
cg=5
N:ae=63
af=2
ds= *_i32(a,uint32(l3+ac&ae<<(uint(af)%32)))
dt= *_i32(a,uint32(l3+aG&ae<<(uint(af)%32)))
ch=65535
du= *_i32(a,uint32(l3+s&ae<<(uint(af)%32)))
ci=r-du
dv= *_i32(a,uint32(l3+ci&ae<<(uint(af)%32)))
b1=aG-dv
b2=s-ds
b3=(ac-dt)&ch
b4=ce
b5=ci&ch
b6=aH
b7=cg
goto J
M:cg=6
goto N
v:if aR==2{goto O
}
cG=5
P:al=63
am=2
dC= *_i32(a,uint32(l3+aj&al<<(uint(am)%32)))
dD= *_i32(a,uint32(l3+aQ&al<<(uint(am)%32)))
cH=65535
dE= *_i32(a,uint32(l3+v&al<<(uint(am)%32)))
cI=u-dE
dF= *_i32(a,uint32(l3+cI&al<<(uint(am)%32)))
cr=aQ-dF
cs=v-dC
ct=(aj-dD)&cH
cu=cE
cv=cI&cH
cw=aR
cx=cG
goto t
O:cG=6
goto P
c: *_u8(a,uint32(cV-1))=uint8(an)
ao=aN
ap=aM
goto a
d:cU=cT-1
dM=int32(uint32(an)>>8)
*_u8(a,uint32(cU))=uint8(dM)
cV=cU
goto c
e:cS=cR-1
dL=int32(uint32(an)>>16)
*_u8(a,uint32(cS))=uint8(dL)
cT=cS
goto d
f:cQ=cP-1
dK=int32(uint32(an)>>24)
*_u8(a,uint32(cQ))=uint8(dK)
cR=cQ
goto e
g:cO=cN-1
*_u8(a,uint32(cO))=uint8(aS)
cP=cO
goto f
h:cM=cL-1
dJ=int32(uint32(aS)>>8)
*_u8(a,uint32(cM))=uint8(dJ)
cN=cM
goto g
w:cK=n-1
dI=int32(uint32(aS)>>16)
*_u8(a,uint32(cK))=uint8(dI)
cL=cK
goto h
}
func Fn22717(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,d,o,b,p,A,q,B,c,C,h,i,j,aq,D,ar int32
var E,as,F,at,r,s,t,u,G,au,v,H,I,J,K,e int32
var L,N,O,av,P,Q,R,aw,w,S,k,T,U,V,ax,ay int32
var W,X,f,x,Y,az,y,Z,aA,aa,ab,ac,ad,l,ae,af int32
var ag,ah,aB,ai,aj,aC,ak,al,n,z,am,aD,an,aE,ao,ap int32
g=0
d= *_i32(a,uint32(l0)+60)
o= *_i32(a,uint32(l0)+384)
b=l0+128
*_u8(a,uint32(b))=uint8(g)
p=1024
if uint32(p)<=uint32(o){goto c
}
A=o
d:if o<=0{goto e
}
q=A
f:B=128
if B<=d{goto g
}
c=d
h:if 0<d{goto i
}
j:I=int32(*_u8(a,uint32(b+c-1)))
if d!=127{goto k
}
T=I
U=g
V=c
l:ax=int32(*_u8(a,uint32(b+U)))
ay=int32(*_u8(a,uint32((ax+T)&255)+uint32(_consts[102])))
*_u8(a,uint32(V+b))=uint8(ay)
a:W=128
X=7
f=int32(uint32(q+X)>>3)
x=W-f
Y=b+x
az=int32(*_u8(a,uint32(Y)))
y=int32(*_u8(a,uint32(az&int32(base.Ui32(int32(255))>>(uint((0-q)&X)%32)))+uint32(_consts[102])))
*_u8(a,uint32(Y))=uint8(y)
if f==W{goto b
}
if x&1!=0{goto m
}
ab=x
ac=y
n:if f==127{goto b
}
ad=b-2
l=ab
ae=ac
o:af=l+ad
ag=1
ah=ad+f+l
aB=int32(*_u8(a,uint32(ah+ag)))
ai=255
aj=int32(*_u8(a,uint32(aB^ae&ai)+uint32(_consts[102])))
*_u8(a,uint32(af+ag))=uint8(aj)
aC=int32(*_u8(a,uint32(ah)))
ak=int32(*_u8(a,uint32((aj^aC)&ai)+uint32(_consts[102])))
*_u8(a,uint32(af))=uint8(ak)
al=l-2
if al!=0{l=al
ae=ak
goto o
}
b:n=l0+380
z=131
p:am=b+z
aD=int32(*_u16(a,uint32(am-5)))
*_i32(a,uint32(n))=aD
an=4
aE=int32(*_u16(a,uint32(am-7)))
*_i32(a,uint32(n-an))=aE
ao=z-an
if 3<ao{n=n-8
z=ao
goto p
}
return 1
c:A=p
goto d
e:q=p
goto f
g:c=B
goto h
i:C=c&3
if 4<=d{goto q
}
s=g
r:t=l1+s
u=b+s
G=C
s:au=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(u))=uint8(au)
v=1
H=G-v
if H!=0{t=t+v
u=u+v
G=H
goto s
}
t:if 127<uint32(d){goto a
}
goto j
q:h=g
u:i=b+h
j=l1+h
aq=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(i))=uint8(aq)
D=1
ar=int32(*_u8(a,uint32(j+D)))
*_u8(a,uint32(i+D))=uint8(ar)
E=2
as=int32(*_u8(a,uint32(j+E)))
*_u8(a,uint32(i+E))=uint8(as)
F=3
at=int32(*_u8(a,uint32(j+F)))
*_u8(a,uint32(i+F))=uint8(at)
r=h+4
if c&252!=r{h=r
goto u
}
if C==0{goto t
}
s=r
goto r
k:J=128-c
K=0
e=b
L=I
N=K
v:O=e+c
av=int32(*_u8(a,uint32(e)))
P=255
Q=int32(*_u8(a,uint32((av+L)&P)+uint32(_consts[102])))
*_u8(a,uint32(O))=uint8(Q)
R=1
aw=int32(*_u8(a,uint32(e+R)))
w=int32(*_u8(a,uint32((Q+aw)&P)+uint32(_consts[102])))
*_u8(a,uint32(O+R))=uint8(w)
S=2
k=N-S
if K-J&-2!=k{e=e+S
L=w
N=k
goto v
}
if J&1==0{goto a
}
T=w
U=0-k
V=c-k
goto l
m:Z=127-f
ap=255
aA=int32(*_u8(a,uint32(l0+ap)))
aa=int32(*_u8(a,uint32(aA^y&ap)+uint32(_consts[102])))
*_u8(a,uint32(b+Z))=uint8(aa)
ab=Z
ac=aa
goto n
}
func Fn22932(m*base.Module,l0 int32){a:=m.M
var l,n,o,b,d,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,f,c,G,H,I,J,K,L,N,O int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,g,e,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int32
var h,at,i,j,au,k,av,aw int32
_,_,_,_,_,_=A,C,W,Y,an,ap
l=m.G0
n=m.G4
if l-n<65536{goto h
}
o=m.G0
m.G0=o-32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+112)
if d==0{goto b
}
p= *_i32(a,uint32(b)+356)
if uint32(p)<=uint32(d){goto e
}
q= *_i32(a,uint32(b)+348)
if uint32(q)<=uint32(d){goto i
}
s= *_i32(a,uint32(b)+352)
if uint32(d)<uint32(s){goto e
}
t= *_i32(a,uint32(b)+336)
*_i32(a,uint32(d))=t
*_i32(a,uint32(b)+336)=d
b:f= *_i32(a,uint32(l0)+132)
if f!=0{goto j
}
k:e= *_i32(a,uint32(l0)+72)
if e==0{goto c
}
ac= *_i32(a,uint32(b)+356)
if uint32(ac)<=uint32(e){goto f
}
ad= *_i32(a,uint32(b)+348)
if uint32(ad)<=uint32(e){goto l
}
af= *_i32(a,uint32(b)+352)
if uint32(e)<uint32(af){goto f
}
ag= *_i32(a,uint32(b)+336)
*_i32(a,uint32(e))=ag
*_i32(a,uint32(b)+336)=e
c:h= *_i32(a,uint32(l0)+76)
if h!=0{goto m
}
n:i= *_i32(a,uint32(b)+304)
j=int32(*_u8(a,uint32(l0)+21))
*_i32(a,uint32(b)+304)=i-j
if i==j{goto o
}
k=0
p: *_u16(a,uint32(b)+308)=uint16(k)
av= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(b)+268)=av
aw=m.G0
m.G0=aw+32
return
h:base.Wasm_trap_unreachable()
for{}
e:u= *_i32(a,uint32(b)+528)
if u!=0{goto q
}
w= *(*int32)(unsafe.Add(a,_consts[103]))
if w!=0{goto r
}
s:E= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[E].(func(*base.Module,int32))(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
i:r= *_i32(a,uint32(b)+344)
*_i32(a,uint32(d))=r
*_i32(a,uint32(b)+344)=d
goto b
q:Fn22852(m,b,d)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return
r:x= *(*int32)(unsafe.Add(a,_consts[105]))
y=m.T0[x].(func(*base.Module,int32)int32)(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=28166848
B= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=B-y
C=28166884
D= *(*int32)(unsafe.Add(a,_consts[107]))
*(*int32)(unsafe.Add(a,_consts[107]))=D-1
goto s
j:c=f
t:G= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+132)=G
H= *_i32(a,uint32(c)+4)
I= *_i32(a,uint32(c)+8)
m.T0[I].(func(*base.Module,int32,int32))(m,b,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+356)
if uint32(K)<=uint32(c){goto g
}
L= *_i32(a,uint32(b)+348)
if uint32(L)<=uint32(c){goto u
}
O= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(O){goto g
}
P= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=P
*_i32(a,uint32(b)+336)=c
d:g= *_i32(a,uint32(l0)+132)
if g!=0{c=g
goto t
}
goto k
g:Q= *_i32(a,uint32(b)+528)
if Q!=0{goto v
}
S= *(*int32)(unsafe.Add(a,_consts[103]))
if S!=0{goto w
}
x:aa= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[aa].(func(*base.Module,int32))(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto d
u:N= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=N
*_i32(a,uint32(b)+344)=c
goto d
v:Fn22852(m,b,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto d
w:T= *(*int32)(unsafe.Add(a,_consts[105]))
U=m.T0[T].(func(*base.Module,int32)int32)(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=28166848
X= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=X-U
Y=28166884
Z= *(*int32)(unsafe.Add(a,_consts[107]))
*(*int32)(unsafe.Add(a,_consts[107]))=Z-1
goto x
f:ah= *_i32(a,uint32(b)+528)
if ah!=0{goto y
}
aj= *(*int32)(unsafe.Add(a,_consts[103]))
if aj!=0{goto z
}
A:ar= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[ar].(func(*base.Module,int32))(m,e)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto c
l:ae= *_i32(a,uint32(b)+344)
*_i32(a,uint32(e))=ae
*_i32(a,uint32(b)+344)=e
goto c
y:Fn22852(m,b,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
z:ak= *(*int32)(unsafe.Add(a,_consts[105]))
al=m.T0[ak].(func(*base.Module,int32)int32)(m,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=28166848
ao= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=ao-al
ap=28166884
aq= *(*int32)(unsafe.Add(a,_consts[107]))
*(*int32)(unsafe.Add(a,_consts[107]))=aq-1
goto A
m:Fn23061(m,b,h)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto n
o:au=int32(*_u16(a,uint32(b)+310))
k=au
goto p
}
func Fn23208(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var j,aY,b,k,W,aZ,X,a0,Y,a1,a2,a3,a4,e,d,a5 int32
var h,Z,a6,aa,l,ab,ac,n,y,a7,ad,ae,af,ag,ah,a8 int32
var a9,o,p,z,q,ai,A,B,aj,ak,i,C,D,al,am,r int32
var an,E,ba,F,bb,ao,ap,c,aq,G,bc,bd,ar,as,be,bf int32
var at,au,bg,bh,av,aw,bi,bj,ax,ay,bk,bl,az,aA,bm,bn int32
var aB,aC,bo,bp,aD,aE,bq,br,H,aF,aG,I,J,K,aH,aI int32
var s,L,aJ,aK,t,bs,bt,aL,bu,bv,aM,aN,bw,bx,by,bz int32
var u,N,O,aO,bA,bB,bC,bD,v,w,aP,P,bE,bF,aQ,bG int32
var aR,bH,aS,aT,bI,bJ,bK,bL,x,Q,R,aU,bM,bN,bO,bP int32
var g int32
var bQ,aV,f,S,aW,T,U,aX,V int64
j=l2
aY=m.G0
b=aY-32
m.G0=b
k= *_i32(a,uint32(l1)+24)
*_u8(a,uint32(b)+3)=uint8(k)
*_u8(a,uint32(b)+7)=uint8(j)
W=8
aZ=int32(uint32(j)>>(uint(W)%32))
*_u8(a,uint32(b)+6)=uint8(aZ)
X=16
a0=int32(uint32(j)>>(uint(X)%32))
*_u8(a,uint32(b)+5)=uint8(a0)
Y=24
a1=int32(uint32(j)>>(uint(Y)%32))
*_u8(a,uint32(b)+4)=uint8(a1)
a2=int32(uint32(k)>>(uint(W)%32))
*_u8(a,uint32(b)+2)=uint8(a2)
a3=int32(uint32(k)>>(uint(X)%32))
*_u8(a,uint32(b)+1)=uint8(a3)
a4=int32(uint32(k)>>(uint(Y)%32))
*_u8(a,uint32(b))=uint8(a4)
e= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l0))
a5= *_i32(a,uint32(d)+104)
if a5==0{goto g
}
aV=0
*_i64(a,uint32(b)+16)=aV
*_i64(a,uint32(b)+8)=aV
h:f=l3+24
aJ=24
S= *_i64(a,uint32(l0)+8)
if S<=l3{N=b
O=aJ
T=l3
goto c
}
if f<S{N=b
O=aJ
T=l3
goto c
}
aK= *_i32(a,uint32(l0)+4)
aW=S-l3
t=base.I32_wrap_i64(aW)
bs= *_i32(a,uint32(aK))
bt= *_i32(a,uint32(bs)+12)
aL=m.T0[bt].(func(*base.Module,int32,int32,int32,int64)int32)(m,aK,b,t,l3)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if aL!=0{g=aL
goto b
}
bv= *_i32(a,uint32(l0)+16)
aM=bv&3
if aM!=0{goto i
}
u=0
j:if t==24{v=u
goto d
}
if u!=0{v=u
goto d
}
N=t+b
O=24-t
T=base.I64_extend32_s(aW)+l3
c:aO= *_i32(a,uint32(l0)+4)
bA= *_i32(a,uint32(aO))
bB= *_i32(a,uint32(bA)+12)
bC=m.T0[bB].(func(*base.Module,int32,int32,int32,int64)int32)(m,aO,N,O,T)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
v=bC
d:if v!=0{g=v
goto b
}
w= *_i32(a,uint32(l0)+20)
U= *_i64(a,uint32(l0)+8)
if U<=f{Q=w
R=e
V=f
goto e
}
if f+base.I64_extend_i32_s(w)<U{Q=w
R=e
V=f
goto e
}
aP= *_i32(a,uint32(l0)+4)
aX=U-f
P=base.I32_wrap_i64(aX)
bE= *_i32(a,uint32(aP))
bF= *_i32(a,uint32(bE)+12)
aQ=m.T0[bF].(func(*base.Module,int32,int32,int32,int64)int32)(m,aP,e,P,f)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if aQ!=0{g=aQ
goto b
}
aR=w-P
bH= *_i32(a,uint32(l0)+16)
aS=bH&3
if aS!=0{goto k
}
x=0
l:if aR==0{g=x
goto b
}
if x!=0{g=x
goto b
}
Q=aR
R=e+P
V=base.I64_extend32_s(aX)+f
e:aU= *_i32(a,uint32(l0)+4)
bM= *_i32(a,uint32(aU))
bN= *_i32(a,uint32(bM)+12)
bO=m.T0[bN].(func(*base.Module,int32,int32,int32,int64)int32)(m,aU,R,Q,V)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
g=bO
b:m.G0=b+32
return g
g:bQ= *_i64(a,uint32(d)+84)
*_i64(a,uint32(b)+8)=bQ
h=d+76
Z= *_i32(a,uint32(d)+80)
a6= *_i32(a,uint32(d)+76)
aa=int32(*_u8(a,uint32(d)+65))
l= *_i32(a,uint32(b))
if aa!=0{goto m
}
a7= *_i32(a,uint32(b)+4)
ad=l
ae=a7
n:af=ad+(Z+a6)
*_i32(a,uint32(d)+76)=af
*_i32(a,uint32(d)+80)=ae+Z+af
ag= *_i32(a,uint32(d)+36)
ah=0
if h==ah{goto o
}
a8= *_i32(a,uint32(h)+4)
a9= *_i32(a,uint32(h))
o=a8
p=a9
p:z=e+ag
if base.B2i32(aa==0)==0{goto q
}
if ag&63!=0{goto r
}
c=e
aq=p
G=o
s:bc= *_i32(a,uint32(c+4))
bd= *_i32(a,uint32(c))
ar=bd+(aq+G)
as=bc+G+ar
be= *_i32(a,uint32(c+12))
bf= *_i32(a,uint32(c+8))
at=ar+bf+as
au=as+be+at
bg= *_i32(a,uint32(c+20))
bh= *_i32(a,uint32(c+16))
av=at+bh+au
aw=au+bg+av
bi= *_i32(a,uint32(c+28))
bj= *_i32(a,uint32(c+24))
ax=av+bj+aw
ay=aw+bi+ax
bk= *_i32(a,uint32(c+36))
bl= *_i32(a,uint32(c+32))
az=ax+bl+ay
aA=ay+bk+az
bm= *_i32(a,uint32(c+44))
bn= *_i32(a,uint32(c+40))
aB=az+bn+aA
aC=aA+bm+aB
bo= *_i32(a,uint32(c+52))
bp= *_i32(a,uint32(c+48))
aD=aB+bp+aC
aE=aC+bo+aD
bq= *_i32(a,uint32(c+60))
br= *_i32(a,uint32(c+56))
H=aD+br+aE
aF=aE+bq+H
aG=c- -64
if uint32(aG)<uint32(z){c=aG
aq=H
G=aF
goto s
}
I=H
J=aF
f: *_i32(a,uint32(h)+4)=J
*_i32(a,uint32(h))=I
K= *_i32(a,uint32(d)+76)
aH=16
aI= -16711936
s=8
*_i32(a,uint32(b)+16)=int32(uint32((K^base.I32_rotr(K,aH))&aI)>>(uint(s)%32))^base.I32_rotr(K,s)
L= *_i32(a,uint32(d)+80)
*_i32(a,uint32(b)+20)=int32(uint32((L^base.I32_rotr(L,aH))&aI)>>(uint(s)%32))^base.I32_rotr(L,s)
goto h
m:ab=16
ac= -16711936
n=8
y= *_i32(a,uint32(b)+4)
ad=int32(uint32((l^base.I32_rotr(l,ab))&ac)>>(uint(n)%32))^base.I32_rotr(l,n)
ae=int32(uint32((y^base.I32_rotr(y,ab))&ac)>>(uint(n)%32))^base.I32_rotr(y,n)
goto n
o:o=ah
p=0
goto p
q:q=e
ai=p
A=o
t:B= *_i32(a,uint32(q+4))
aj=16
ak= -16711936
i=8
C= *_i32(a,uint32(q))
D=ai+A+(int32(uint32((C^base.I32_rotr(C,aj))&ak)>>(uint(i)%32))^base.I32_rotr(C,i))
al=int32(uint32((B^base.I32_rotr(B,aj))&ak)>>(uint(i)%32))^base.I32_rotr(B,i)+A+D
am=q+i
if uint32(am)<uint32(z){q=am
ai=D
A=al
goto t
}
I=D
J=al
goto f
r:r=e
an=p
E=o
u:ba= *_i32(a,uint32(r))
F=ba+(an+E)
bb= *_i32(a,uint32(r+4))
ao=F+(bb+E)
ap=r+8
if uint32(ap)<uint32(z){r=ap
an=F
E=ao
goto u
}
I=F
J=ao
goto f
a:return 0
i:aN= *_i32(a,uint32(l0)+4)
bw= *_i32(a,uint32(aN))
bx= *_i32(a,uint32(bw)+20)
by=m.T0[bx].(func(*base.Module,int32,int32)int32)(m,aN,aM)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
u=by
goto j
k:aT= *_i32(a,uint32(l0)+4)
bI= *_i32(a,uint32(aT))
bJ= *_i32(a,uint32(bI)+20)
bK=m.T0[bJ].(func(*base.Module,int32,int32)int32)(m,aT,aS)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
x=bK
goto l
}
func Fn23434(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var A,B,C,h,D,i,E,b,F,c,G,o,H,I,J,K int32
var L,p,N,O,P,q,r,Q,R,S,T,s,U,V,W,j int32
var X,Y,Z,aa,ab,k,ac,ad,ae,l,af,ag,ah,ai,n,d int32
var g,t,aj,ak,u int32
var f,v,w,x,y,e,z int64
_=ad
A=m.G0
B=m.G4
if A-B<65536{goto e
}
C=m.G0
h=C-80
m.G0=h
D= *_i32(a,uint32(l0))
i=Fn22872(m,D,68)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if i!=0{goto f
}
b=h+12
g:if l1==0{goto h
}
p=l1
i:N=139
*_u8(a,uint32(b))=uint8(N)
*_i32(a,uint32(b)+20)=p
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=l7
O=0
*_u16(a,uint32(b)+2)=uint16(O)
P= *_i32(a,uint32(l0)+100)
q=P+1
*_i32(a,uint32(l0)+100)=q
*_i32(a,uint32(b)+16)=q
if l2!=0{g=l2
goto b
}
r= *_i32(a,uint32(l0))
if r!=0{goto j
}
S= *(*int32)(unsafe.Add(a,_consts[103]))
if S!=0{goto k
}
ag= *(*int32)(unsafe.Add(a,_consts[108]))
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,56)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
n=ah
l:if n!=0{d=n
goto d
}
g=0
b: *_i32(a,uint32(b)+64)=0
z=0
*_i64(a,uint32(b)+56)=z
*_i32(a,uint32(b)+52)=l8
*_i64(a,uint32(b)+44)=z
*_i32(a,uint32(b)+40)=l6
*_i32(a,uint32(b)+36)=l5
*_i32(a,uint32(b)+32)=l4
*_i32(a,uint32(b)+28)=l3
*_i32(a,uint32(b)+24)=g
t= *_i32(a,uint32(l0))
aj=int32(*_u8(a,uint32(t)+87))
if aj!=0{goto m
}
u=i
n:m.G0=h+80
return u
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:b=i
goto g
h:F= *_i32(a,uint32(l0))
c=Fn22872(m,F,53)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if c!=0{goto o
}
p:J= *_i32(a,uint32(l0))
K=Fn23443(m,J,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
p=K
goto i
o:f=0
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c))=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c)+24)=f
o=0
*_i32(a,uint32(c)+48)=o
*_i64(a,uint32(c)+40)=f
*_i64(a,uint32(c)+16)=f
*_u8(a,uint32(c)+52)=uint8(o)
H=65535
*_u16(a,uint32(c)+34)=uint16(H)
I=180
*_u8(a,uint32(c))=uint8(I)
*_i32(a,uint32(c)+8)=c+52
*_i32(a,uint32(c)+24)=1
goto p
d:e=0
*_i64(a,uint32(d)+48)=e
*_i64(a,uint32(d)+40)=e
*_i64(a,uint32(d)+32)=e
*_i64(a,uint32(d)+24)=e
*_i64(a,uint32(d)+16)=e
*_i64(a,uint32(d)+8)=e
*_i64(a,uint32(d))=e
g=d
goto b
j:Q=Fn22872(m,r,56)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
n=Q
goto l
k:T= *(*int32)(unsafe.Add(a,_consts[109]))
s=m.T0[T].(func(*base.Module,int32)int32)(m,56)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *(*int32)(unsafe.Add(a,_consts[110]))
if uint32(V)<=55{goto q
}
r:v= *(*int64)(unsafe.Add(a,_consts[111]))
if v<=0{goto c
}
w=base.I64_extend_i32_s(s)
x=int64(*(*uint32)(unsafe.Add(a,_consts[106])))
if v-w<=x{goto s
}
*(*int32)(unsafe.Add(a,_consts[112]))=0
c:W= *(*int32)(unsafe.Add(a,_consts[108]))
j=m.T0[W].(func(*base.Module,int32)int32)(m,s)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if j==0{g=0
goto b
}
Y= *(*int32)(unsafe.Add(a,_consts[105]))
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,j)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[106]))
k=Z+ab
*(*int32)(unsafe.Add(a,_consts[106]))=k
ac= *(*int32)(unsafe.Add(a,_consts[113]))
if uint32(ac)<uint32(k){goto t
}
u:ad=28166884
ae= *(*int32)(unsafe.Add(a,_consts[107]))
l=ae+1
*(*int32)(unsafe.Add(a,_consts[107]))=l
af= *(*int32)(unsafe.Add(a,_consts[114]))
if uint32(af)<uint32(l){goto v
}
w:d=j
goto d
q: *(*int32)(unsafe.Add(a,_consts[110]))=56
goto r
s: *(*int32)(unsafe.Add(a,_consts[112]))=1
y= *(*int64)(unsafe.Add(a,_consts[115]))
if y==0{goto c
}
if x<y-w{goto c
}
g=0
goto b
t: *(*int32)(unsafe.Add(a,_consts[113]))=k
goto u
v: *(*int32)(unsafe.Add(a,_consts[114]))=l
goto w
m:Fn23322(m,t,b,base.B2i32(b!=h+12))
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
u=0
goto n
}
func Fn23451(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,c,H,I,J,K,u,L,N,O,g,P,Q,R,S,T int32
var o,U,V,W,p,X,Y,Z,aa,h,q,r,ab,ac,ad,ae int32
var s,af,ag,ah,b,e,v,i,d,ai,w,t,aj,j,k,l int32
var x,y,ak,z,A,B,al,C,am,an,n int32
var D,E,F,G int64
_=V
f=0
c= *_i32(a,uint32(l0))
if l1==f{goto h
}
q= *_i32(a,uint32(l1))
r=q<<2+8
ab= *_i32(a,uint32(c)+356)
if uint32(ab)<=uint32(l1){goto b
}
ac= *_i32(a,uint32(c)+348)
if uint32(ac)<=uint32(l1){goto i
}
ad= *_i32(a,uint32(c)+352)
if uint32(l1)<uint32(ad){goto b
}
ae=int32(*_u16(a,uint32(c)+310))
if uint32(ae)<uint32(r){goto b
}
b=l1
e=q
c: *_i32(a,uint32(b))=e+1
if l2==0{goto e
}
v= *_i32(a,uint32(l2))
if v==0{goto e
}
i= *_i32(a,uint32(l2)+4)
d=Fn22872(m,c,base.I64_extend_i32_u(i)+1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if d==0{goto e
}
if i!=0{goto j
}
k:w=0
*_u8(a,uint32(i+d))=uint8(w)
t=int32(*_u8(a,uint32(d)))
aj=int32(*_i8(a,uint32(t)+uint32(_consts[116])))
if w<=aj{goto g
}
if t==91{goto l
}
j=t
m:k=1
l=d
n:x=int32(*_u8(a,uint32(k+d)))
if j==x{goto o
}
z=k
A=x
p: *_u8(a,uint32(l))=uint8(A)
B=1
k=z+B
l=l+B
goto n
d:return n
q: *_i64(a,uint32(h))=0
b=h
e=f
goto c
h:if c!=0{goto r
}
J= *(*int32)(unsafe.Add(a,_consts[103]))
if J!=0{goto s
}
Y= *(*int32)(unsafe.Add(a,_consts[108]))
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
h=Z
t:if h!=0{goto q
}
return 0
r:H=Fn22872(m,c,8)
a=m.M
I=m.ExcPending
if I==0{h=H
goto t
}
a:return 0
s:K= *(*int32)(unsafe.Add(a,_consts[109]))
u=m.T0[K].(func(*base.Module,int32)int32)(m,8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[110]))
if uint32(N)<=7{goto u
}
v:D= *(*int64)(unsafe.Add(a,_consts[111]))
if D<=0{goto f
}
E=base.I64_extend_i32_s(u)
F=int64(*(*uint32)(unsafe.Add(a,_consts[106])))
if D-E<=F{goto w
}
*(*int32)(unsafe.Add(a,_consts[112]))=0
f:O= *(*int32)(unsafe.Add(a,_consts[108]))
g=m.T0[O].(func(*base.Module,int32)int32)(m,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if g==0{n=f
goto d
}
Q= *(*int32)(unsafe.Add(a,_consts[105]))
R=m.T0[Q].(func(*base.Module,int32)int32)(m,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[106]))
o=R+T
*(*int32)(unsafe.Add(a,_consts[106]))=o
U= *(*int32)(unsafe.Add(a,_consts[113]))
if uint32(U)<uint32(o){goto x
}
y:V=28166884
W= *(*int32)(unsafe.Add(a,_consts[107]))
p=W+1
*(*int32)(unsafe.Add(a,_consts[107]))=p
X= *(*int32)(unsafe.Add(a,_consts[114]))
if uint32(X)<uint32(p){goto z
}
A: *_i64(a,uint32(g))=0
b=g
e=f
goto c
u: *(*int32)(unsafe.Add(a,_consts[110]))=8
goto v
w: *(*int32)(unsafe.Add(a,_consts[112]))=1
G= *(*int64)(unsafe.Add(a,_consts[115]))
if G==0{goto f
}
if F<G-E{goto f
}
n=f
goto d
x: *(*int32)(unsafe.Add(a,_consts[113]))=o
goto y
z: *(*int32)(unsafe.Add(a,_consts[114]))=p
goto A
b:s=Fn22873(m,c,l1,base.I64_extend_i32_u(r))
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if s!=0{goto B
}
Fn22854(m,c,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
return 0
i:if 129<=uint32(r){goto b
}
b=l1
e=q
goto c
B:ag= *_i32(a,uint32(s))
b=s
e=ag
goto c
g:C=2
*_i32(a,uint32(b+e<<(uint(C)%32)+4))=d
am=int32(*_u8(a,uint32(l0)+220))
if uint32(am)<uint32(C){n=b
goto d
}
Fn23440(m,l0,d,l2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
n=b
goto d
C:al=0
*_u8(a,uint32(l))=uint8(al)
goto g
e: *_i32(a,uint32(b+e<<2+4))=0
return b
j:base.MemoryCopy(m,d,v,i)
goto k
l:j=93
goto m
o:y=k+1
ak=int32(*_u8(a,uint32(d+y)))
if j!=ak{goto C
}
z=y
A=j
goto p
}
func Fn23461(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,B,C,q,h,D,r,E,i,j,e,k,s,F,G int32
var H,l,I,t,J,K,n,L,N,O,u,P,Q,v,R,w int32
var x,f,o,y,S,T,g,p,z,U,V,W,X,Y,Z,aa int32
var ab,b,A,ac int32
c=0
d=int32(*_u16(a,uint32(l0)+20))
if d!=2{goto h
}
B=int32(*_u8(a,uint32(l1)+4))
if B&1==0{goto h
}
C=0
*_u16(a,uint32(l0)+20)=uint16(C)
d:b=2
a:return b
i:ac=171
*_u8(a,uint32(l1))=uint8(ac)
*_i32(a,uint32(l1)+4)=A|w
return 1
h:q=int32(*_u8(a,uint32(l1)))
switch q-142{case 0,34,37:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,16,17,18,19,20,21,22,23,24,25,29,31,32,33,35,36:b=c
goto a
case 15:goto o
case 26,27,28:goto e
case 30:goto p
default:}
switch q-60{case 0:goto q
default:b=c
goto a
case 12:}
b:ab=0
*_u16(a,uint32(l0)+20)=uint16(ab)
goto d
e:Y=int32(*_u8(a,uint32(l1)+4))
if Y&32!=0{goto r
}
if d!=3{goto b
}
Z= *_i32(a,uint32(l1)+28)
aa= *_i32(a,uint32(l0)+24)
if Z==aa{b=c
goto a
}
goto b
o:switch d-4{case 0:goto s
case 1:goto t
default:b=c
goto a
}
q:w= *_i32(a,uint32(l1)+4)
if w&67110912!=0{goto e
}
x= *_i32(a,uint32(l1)+8)
f=0
u:o=int32(*_u8(a,uint32(f+x)))
y=int32(*_u8(a,uint32(f)+uint32(_consts[117])))
if o==y{goto v
}
S=int32(*_u8(a,uint32(o)+uint32(_consts[118])))
T=int32(*_u8(a,uint32(y)+uint32(_consts[118])))
if S==T{goto j
}
g=0
w:p=int32(*_u8(a,uint32(g+x)))
z=int32(*_u8(a,uint32(g)+uint32(_consts[119])))
if p==z{goto x
}
U=int32(*_u8(a,uint32(p)+uint32(_consts[118])))
V=int32(*_u8(a,uint32(z)+uint32(_consts[118])))
if U!=V{goto e
}
y:g=g+1
goto w
p:h= *_i32(a,uint32(l1)+4)
if base.B2i32(h&1048576==0)&base.B2i32(uint32(d)<=3)!=0{goto k
}
if h&16777216!=0{goto k
}
if d!=5{b=c
goto a
}
*_i32(a,uint32(l1)+4)=h|1073741824
return 0
k:D= *_i32(a,uint32(l0))
if D==0{R=0
*_u16(a,uint32(l0)+20)=uint16(R)
goto d
}
r=0
E=int32(*_u8(a,uint32(l1)+6))
if E&1!=0{l=r
goto f
}
i= *_i32(a,uint32(l1)+20)
if i==0{l=r
goto f
}
j= *_i32(a,uint32(i))
if j<=0{goto c
}
e=j
k=i+8
z:s= *_i32(a,uint32(k))
if s!=0{goto A
}
if e<2{goto c
}
B:e=e-1
k=k+16
goto z
l:return v
m:v=2
goto l
f:I= *_i32(a,uint32(l0))
t= *_i32(a,uint32(I))
J= *_i32(a,uint32(l1)+8)
K=int32(*_u8(a,uint32(t)+84))
n=Fn23093(m,t,J,l,K,0)
a=m.M
L=m.ExcPending
if L!=0{goto n
}
if n==0{goto g
}
N= *_i32(a,uint32(n)+20)
if N!=0{goto g
}
O=int32(*_u8(a,uint32(n)+5))
if O&40==0{goto g
}
u=1
P=int32(*_u8(a,uint32(l1)+7))
if P&u==0{v=u
goto l
}
g:Q=0
*_u16(a,uint32(l0)+20)=uint16(Q)
goto m
c:H=int32(*_u16(a,uint32(l0)+20))
if H==0{goto m
}
l=j
goto f
A:F=Fn23462(m,l0,s)
a=m.M
G=m.ExcPending
if G!=0{goto n
}
if F!=0{goto c
}
if 1<e{goto B
}
goto c
n:return 0
j:f=f+1
goto u
v:if o!=0{goto j
}
A=268435456
goto i
x:if p!=0{goto y
}
A=536870912
goto i
s:X=0
*_u16(a,uint32(l0)+20)=uint16(X)
goto d
t:W=122
*_u8(a,uint32(l1))=uint8(W)
return 0
r:if d==2{goto b
}
b=c
goto a
}
func Fn26156(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var R,S,T,U,c,b,t,d,u,e,f,v,w,av,aw,V int32
var W,ax,X,Y,Z,x,aa,g,h,i,j,y,z,k,A,B int32
var C,ay,az,aA,ab,ac,D,E,F,G,l,n,H,I,aB,ad int32
var aC,aD,ae,af,ag,J,ah,K,ai,aj,L,ak,o,al,am,N int32
var p,O,q,r,s,P,aE,an,aF,ao,ap,aG,aq,ar,as,Q int32
var at,au int32
R=0
S=4
T=l1+l1&1-S
if S<=T{U=1
c=l2
b=R
t=l0
d=U+l0
u=U
for{if b<4{e= -8
f=b
v=d
w=64
for{if e!=0{av=int32(*_i16(a,uint32(e)+uint32(_consts[120])))
aw=int32(*_u8(a,uint32(v)))
V=0
if V<f{W=f
}else{W=V
}
ax=int32(*_u8(a,uint32(l0+W)))
X=1
e=e+2
f=f-X
v=v+X
w=av*(aw+ax)+w
continue
}
break
break
}
Y=w>>7
Z=0
if Z<Y{x=Y
}else{x=Z
}
if 255<=x{aa=255
}else{aa=x
}
*_u8(a,uint32(c))=uint8(aa)
g=2
c=c+1
b=b+g
t=t+g
d=d+g
u=u+g
continue
}
break
break
}
h=c
i=b
j=t
y=d
z=u
for{if i<T{k= -8
A=y
B=j
C=64
for{if k==0{break
}
ay=int32(*_i16(a,uint32(k)+uint32(_consts[120])))
az=int32(*_u8(a,uint32(A)))
aA=int32(*_u8(a,uint32(B)))
ab=1
k=k+2
A=A+ab
B=B-ab
C=ay*(az+aA)+C
continue
break
}
ai=C>>7
aj=0
if aj<ai{L=ai
}else{L=aj
}
if 255<=L{ak=255
}else{ak=L
}
*_u8(a,uint32(h))=uint8(ak)
o=2
h=h+1
i=i+o
j=j+o
y=y+o
z=z+o
continue
}
break
break
}
ac=l1-1
D=h
E=i
F=j
G=z
for{if l1<=E{break
}
l= -8
n=G
H=F
I=64
for{if l!=0{aB=int32(*_i16(a,uint32(l)+uint32(_consts[120])))
if n<ac{ad=n
}else{ad=ac
}
aC=int32(*_u8(a,uint32(l0+ad)))
aD=int32(*_u8(a,uint32(H)))
ae=1
l=l+2
n=n+ae
H=H-ae
I=aB*(aC+aD)+I
continue
}
break
break
}
af=I>>7
ag=0
if ag<af{J=af
}else{J=ag
}
if 255<=J{ah=255
}else{ah=J
}
*_u8(a,uint32(D))=uint8(ah)
K=2
D=D+1
E=E+K
F=F+K
G=G+K
continue
break
}
}else{al=1
am=l1-al
N=l2
p=R
O=al
for{if l1<=p{break
}
q= -8
r=O
s=p
P=64
for{if q!=0{aE=int32(*_i16(a,uint32(q)+uint32(_consts[120])))
if r<am{an=r
}else{an=am
}
aF=int32(*_u8(a,uint32(l0+an)))
ao=0
if ao<s{ap=s
}else{ap=ao
}
aG=int32(*_u8(a,uint32(l0+ap)))
aq=1
q=q+2
r=r+aq
s=s-aq
P=aE*(aF+aG)+P
continue
}
break
break
}
ar=P>>7
as=0
if as<ar{Q=ar
}else{Q=as
}
if 255<=Q{at=255
}else{at=Q
}
*_u8(a,uint32(N))=uint8(at)
au=2
N=N+1
p=p+au
O=O+au
continue
break
}
}
return
}
func Fn26996(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,aA,b,aB,G,aC,c,aD,H,aE,I,aF,J,aG,l,K int32
var aH,aI,aJ,L,N,aK,O,q,f,r,P,Q,R,S,s,T int32
var U,aL,d,g,t,V,n,h,u,W,o,aM,X,Y,Z,aa int32
var aN,ab,ac,ad,ae,af,ag,aO,v,ah,ai,aj,w,aP,x,ak int32
var al,am,y,an,ao,ap,z,A,aq,B,aQ,ar,i,aR,C,D int32
var as,E,at,j,aS,au,aT,av,F,aU,aV,aW,aw,ax,aX,ay int32
var az,k int32
var p int64
_=aQ
e=0
aA=m.G0
b=aA-48
m.G0=b
aB= *_i32(a,uint32(l0)+uint32(_consts[121]))
p=0
*_i64(a,uint32(b)+40)=p
*_i64(a,uint32(b)+32)=p
*_i64(a,uint32(b)+24)=p
*_i64(a,uint32(b)+16)=p
if 7<uint32((l1-1)&255){c=e
}else{G= *_i32(a,uint32(l0+l1<<2+216))
if G== -1{c=e
}else{aC= *_i32(a,uint32(l0+G<<2+396))
c=aC
}
}
if c==0{k=e
}else{aD=int32(*_u8(a,uint32(c)+1384))
switch aD{case 0,2:k=e
default:H= *_i32(a,uint32(c)+256)
aE= *_i32(a,uint32(l0)+480)
if H!=aE{k=e
}else{I= *_i32(a,uint32(c)+260)
aF= *_i32(a,uint32(l0)+484)
if I!=aF{k=e
}else{J=0
aG= *_i32(a,uint32(l0)+uint32(_consts[122]))
l=aG+40
K= *_i32(a,uint32(c)+4)
aH= *_i32(a,uint32(l0)+216)
aI= *_i32(a,uint32(aH)+4)
aJ= *_i32(a,uint32(l))
if aJ==J{q=0
}else{L=K-aI
N=1
aK= *_i32(a,uint32(l)+4)
O=N<<(uint(aK)%32)
q=L&(O-N)-O&L
}
f=J
for{if f==28{break
}
aV= *_i32(a,uint32(f+(c+8)))
aW= *_i32(a,uint32(l))
if aW==0{az=0
}else{aw=K-aV
ax=1
aX= *_i32(a,uint32(l)+4)
ay=ax<<(uint(aX)%32)
az=aw&(ay-ax)-ay&aw
}
*_i32(a,uint32(f+(b+16|4)))=az
f=f+4
continue
break
}
r=1
P=(H+r)>>(uint(r)%32)
Q=0
if Q<P{R=P
}else{R=Q
}
S=1
s=(I+S)>>(uint(S)%32)
T=0
if T<s{U=s
}else{U=T
}
aL= *_i32(a,uint32(c)+76)
if l2==2{d=0-q
}else{d=q
}
g=0
t=aL
for{if g==R{k=r
break
}
V=g&2147483640
n=t
h=0
for{if h==U{break
}
u= *_i32(a,uint32(n))
*_i32(a,uint32(b)+12)=u
W=int32(*_i8(a,uint32(n+4)))
if W<=0{}else{o= *_i32(a,uint32(b+16+W<<2))
if 30<uint32(o-1){}else{if 62<uint32(d+31){}else{aM= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=aM
X=b+8
Y=b+4
Z=31
if Z<=o{aa=Z
}else{aa=o
}
aN= *_i32(a,uint32(aa<<2)+uint32(_consts[123]))
ab=31
if uint32(ab)<=uint32(d){ac=ab
}else{ac=d
}
ad= -31
if d<=ad{ae=ad
}else{ae=d
}
if 0<d{af=ac
}else{af=ae
}
ag=aN*af
aO=int32(*_i16(a,uint32(Y)))
v=ag*aO
if v<0{ah= -16383
ai=0-int32(uint32(8192-v)>>14)
if ai<=ah{aj=ah
}else{aj=ai
}
w=aj
}else{w=int32(uint32(v- -8192)>>14)
}
aP=int32(*_i16(a,uint32(Y)+2))
x=ag*aP
if x<0{ak= -16383
al=0-int32(uint32(8192-x)>>14)
if al<=ak{am=ak
}else{am=al
}
y=am
}else{y=int32(uint32(x- -8192)>>14)
}
if 16383<=y{an=16383
}else{an=y
}
*_u16(a,uint32(X)+2)=uint16(an)
ao=16383
if ao<=w{ap=ao
}else{ap=w
}
*_u16(a,uint32(X))=uint16(ap)
z=0
A=int32(*_i16(a,uint32(b)+8))
aq=6
if A<z{B=z-int32(uint32(z-A)>>(uint(aq)%32))
}else{B=int32(uint32(A)>>(uint(aq)%32))
}
aQ=base.B2i32(uint32(l2)<2)
if uint32(l2)<2{ar=B
}else{ar=0-B
}
i=ar+g
if i<0{}else{aR= *_i32(a,uint32(l0)+480)
if aR>>1<=i{}else{C=0
D=int32(*_i16(a,uint32(b)+10))
as=6
if D<C{E=C-int32(uint32(C-D)>>(uint(as)%32))
}else{E=int32(uint32(D)>>(uint(as)%32))
}
if uint32(l2)<2{at=E
}else{at=0-E
}
j=at+h
if j<0{}else{aS= *_i32(a,uint32(l0)+484)
if aS>>1<=j{}else{if i<V{}else{if V+8<=i{}else{au=h&2147483640
if j<au-8{}else{if uint32(au+16)<=uint32(j){}else{aT= *_i32(a,uint32(l0)+512)
av=3
F=aB+int32(uint32(aT)>>1)*i<<(uint(av)%32)+j<<(uint(av)%32)
aU=int32(uint32(u)>>16)
*_u16(a,uint32(F)+2)=uint16(aU)
*_u16(a,uint32(F))=uint16(u)
*_u8(a,uint32(F+4))=uint8(o)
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
n=n+8
h=h+1
continue
break
}
g=g+1
t=t+s<<3
continue
break
}
}
}
}
}
m.G0=b+48
return k
}
func Fn29082(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,s,t,u,z,g,h,n,A,v,w,B,o,p int32
var c,C,i,D,E,F,G,b,H,x,d,I,f,J,K,L int32
var N,O,P,Q,R,S,e,q,y,T,U,r,V,W,X,Y int32
var Z,aa,ab,ac int32
*_i32(a,uint32(l0)+uint32(_consts[124]))=127
if l1&8323072!=0{goto c
}
u= *_i32(a,uint32(l0))
z= *_i32(a,uint32(u)+uint32(_consts[125]))
if z==0{goto b
}
g=0
h=127
n=u+80236
d:if base.B2i32(g==7)==0{goto e
}
if 127<h{goto b
}
w=h
f: *_i32(a,uint32(l0)+uint32(_consts[124]))=w
b:if l1&58720256!=0{goto g
}
b= *_i32(a,uint32(l0))
H= *_i32(a,uint32(b)+uint32(_consts[125]))
if H!=0{goto h
}
U=0
*_u8(a,uint32(l0)+uint32(_consts[126]))=uint8(U)
a:r=1
V=int32(uint32(l1)>>30)&r
*_u8(a,uint32(l0)+uint32(_consts[127]))=uint8(V)
W=int32(*_u8(a,uint32(l0)+uint32(_consts[128])))
X=W&(int32(uint32(l1)>>27)^ -1)
*_u8(a,uint32(l0)+uint32(_consts[129]))=uint8(X)
Y=int32(*_u8(a,uint32(l0)+uint32(_consts[130])))
Z=Y|int32(uint32(l1)>>28)&r
*_u8(a,uint32(l0)+uint32(_consts[131]))=uint8(Z)
aa=int32(*_u8(a,uint32(l0)+uint32(_consts[132])))
ab=aa|int32(uint32(l1)>>29)&r
*_u8(a,uint32(l0)+uint32(_consts[133]))=uint8(ab)
if l1&67108864!=0{goto i
}
j:return
c:if l1&65536!=0{goto k
}
j=127
l:if l1&131072!=0{goto m
}
k=j
n:if l1&262144!=0{goto o
}
l=k
p:if l1&524288!=0{goto q
}
s=l
r:if l1&1048576!=0{goto s
}
t=int32(uint32(l1)>>17)&48
t:w=s^t
goto f
k:j=126
goto l
m:k=j&125
goto n
o:l=k&123
goto p
q:s=l&119
goto r
s:t=112
goto t
e:A= *_i32(a,uint32(n))
if A!=0{goto u
}
v=int32(1)<<(uint(g)%32)
v:g=g+1
h=v^h
n=n+4
goto d
u:v=0
goto v
g:B=1
*_u8(a,uint32(l0)+uint32(_consts[126]))=uint8(B)
if l1&8388608!=0{goto w
}
o=127
x:if l1&16777216!=0{goto y
}
p=o
z:if l1&33554432!=0{goto A
}
c=p
B:C=int32(uint32(c)>>6)
*_u8(a,uint32(l0)+uint32(_consts[134]))=uint8(C)
i=1
D=c&i
*_u8(a,uint32(l0)+uint32(_consts[135]))=uint8(D)
E=int32(uint32(c)>>3)&i
*_u8(a,uint32(l0)+uint32(_consts[136]))=uint8(E)
F=int32(uint32(c)>>5)&i
*_u8(a,uint32(l0)+uint32(_consts[137]))=uint8(F)
G=int32(uint32(c)>>4)&i
*_u8(a,uint32(l0)+uint32(_consts[138]))=uint8(G)
goto a
w:o=126
goto x
y:p=o&119
goto z
A:c=p&15
goto B
h:x=1
*_u8(a,uint32(l0)+uint32(_consts[126]))=uint8(x)
d=b+80292
I= *_i32(a,uint32(b)+uint32(_consts[139]))
f=2
J= *_i32(a,uint32(d+I<<(uint(f)%32)))
K= *_i32(a,uint32(b)+uint32(_consts[140]))
L= *_i32(a,uint32(d+K<<(uint(f)%32)))
N= *_i32(a,uint32(b)+uint32(_consts[141]))
O= *_i32(a,uint32(d+N<<(uint(f)%32)))
P= *_i32(a,uint32(b)+uint32(_consts[142]))
Q= *_i32(a,uint32(d+P<<(uint(f)%32)))
R= *_i32(a,uint32(b)+uint32(_consts[143]))
S= *_i32(a,uint32(d+R<<(uint(f)%32)))
*_i32(a,uint32(b)+uint32(_consts[144]))=x
e=0
*_u8(a,uint32(l0)+uint32(_consts[135]))=uint8(base.B2i32(S!=e))
*_u8(a,uint32(l0)+uint32(_consts[136]))=uint8(base.B2i32(Q!=e))
*_u8(a,uint32(l0)+uint32(_consts[138]))=uint8(base.B2i32(O!=e))
*_u8(a,uint32(l0)+uint32(_consts[137]))=uint8(base.B2i32(L!=e))
*_u8(a,uint32(l0)+uint32(_consts[134]))=uint8(base.B2i32(J!=e))
q=e
C:y=q+4
if y==36{goto a
}
T= *_i32(a,uint32(q+d))
if T!=1{q=y
goto C
}
*_i32(a,uint32(b)+uint32(_consts[144]))=0
goto a
i:ac=256
*_u16(a,uint32(l0)+uint32(_consts[145]))=uint16(ac)
goto j
}
func Fn29188(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var E,k,c,F,d,b,l,n,G,H,o,p,e,I,q,g int32
var r,J,f,s,t,K,u,v,L,w,h,i,x,N,O,P int32
var Q,y,z,A,j,B,C,R,S int32
var T,D,W,X,Y,Z,aa,ab,ac,ad,ae,U,af,V,ag,ah float64
var ai,aj float64
E=0
k=3
c=l3<<(uint(k)%32)
F=E-c
d=l3-1
b=E
l=l0+c
n=l0
b:if d==b{goto c
}
f=d
s=l0+l3*(l3-2)<<(uint(k)%32)
t=l0+l3*d<<(uint(k)%32)
d:if f<=b{goto e
}
v=3
L=b<<(uint(v)%32)
w=f-1
Z= *_f64(a,uint32(L+(l0+w*l3<<(uint(v)%32))))
aa= *_f64(a,uint32(l0+l3*f<<(uint(v)%32)+L))
if base.F64_lt(base.F64_abs(Z),base.F64_abs(aa))!=0{goto f
}
g:f=w
s=s+F
t=t+F
goto d
h:return 0
a:goto h
c:G=3
H=l3<<(uint(G)%32)
o=l0+l3*l3<<(uint(G)%32)
p=0
e=d
i:if e<0{goto j
}
I=3
q=e<<(uint(I)%32)
T= *_f64(a,uint32(q+(l0+l3*e<<(uint(I)%32))))
if base.F64_lt(base.F64_abs(T),float64(1e-16))!=0{goto a
}
g=p
r=o
D=float64(0)
k:if g!=0{goto l
}
Y= *_f64(a,uint32(l1+q))
*_f64(a,uint32(l2+q))=base.F64_div(base.F64_sub(Y,D),T)
o=o+(H^ -8)
p=p-8
e=e-1
goto i
j:return 1
l:W= *_f64(a,uint32(r))
X= *_f64(a,uint32(g+(l2+H)))
J=8
g=g+J
r=r+J
D=base.F64_add(base.F64_mul(W,X),D)
goto k
m:y=b
z=l
n:if y!=d{goto o
}
b=b+1
l=c+l
n=c+n
goto b
e:K=3
u=b<<(uint(K)%32)
goto m
f:h=s
i=t
x=l3
p:if x==0{O=3
P=l1+f<<(uint(O)%32)
ad= *_f64(a,uint32(P))
Q=l1+w<<(uint(O)%32)
ae= *_f64(a,uint32(Q))
*_f64(a,uint32(P))=ae
*_f64(a,uint32(Q))=ad
goto g
}
ab= *_f64(a,uint32(i))
ac= *_f64(a,uint32(h))
*_f64(a,uint32(i))=ac
*_f64(a,uint32(h))=ab
N=8
h=h+N
i=i+N
x=x-1
goto p
q:S=l1+A<<3
ai= *_f64(a,uint32(l1+u))
aj= *_f64(a,uint32(S))
*_f64(a,uint32(S))=base.F64_add(base.F64_mul(V,ai),aj)
y=A
z=z+c
goto n
o:U= *_f64(a,uint32(u+(l0+l3*b<<(uint(K)%32))))
if base.F64_lt(base.F64_abs(U),float64(1e-16))!=0{goto a
}
A=y+1
af= *_f64(a,uint32(l0+A*l3<<3+u))
V=base.F64_div(base.F64_neg(af),U)
j=z
B=l3
C=n
r:if B==0{goto q
}
ag= *_f64(a,uint32(C))
ah= *_f64(a,uint32(j))
*_f64(a,uint32(j))=base.F64_add(base.F64_mul(V,ag),ah)
R=8
j=j+R
B=B-1
C=C+R
goto r
}
func Fn29243(m*base.Module,l0 int32){a:=m.M
var e,B,c,l,C,o,p,i,f,b,g,D,E,F,G,q int32
var d,H,r,I,s,t,u,j,k,J,K,L,N,O,v,P int32
var n int32
var w,x,Q,R,y float64
var h,z,A,S int64
e=0
c:if e!=32{goto d
}
return
a:e=e+1
goto c
d:B= *_i32(a,uint32(l0))
c= *_i32(a,uint32(B+e<<2)+uint32(_consts[146]))
if c==0{goto a
}
l=0
base.MemoryFill(m,c,l,int32(65488))
*_i32(a,uint32(c)+28)=2147483647
*_i64(a,uint32(c)+12)=9223372034707292159
C=31
*_u8(a,uint32(c)+56)=uint8(C)
*_i32(a,uint32(c)+uint32(_consts[147]))=l
*_i64(a,uint32(c)+48)=4726483295884279808
*_i64(a,uint32(c)+20)=9223372032559808513
o= *_i32(a,uint32(l0)+uint32(_consts[148]))
p= *_i32(a,uint32(l0)+uint32(_consts[149]))
i=c
f=l
e:if f==28{goto a
}
b=c+10384+f*1968
g=f*80
D= *_i32(a,uint32(g)+uint32(_consts[150]))
if D<p{goto b
}
E= *_i32(a,uint32(g)+uint32(_consts[151]))
if E<o{goto b
}
F= *_i32(a,uint32(g)+uint32(_consts[152]))
if o*p<=F{goto f
}
b:G=7
*_u8(a,uint32(b))=uint8(G)
g:i=i+1968
f=f+1
goto e
f: *_u8(a,uint32(b)+3)=uint8(f)
q=0
*_u8(a,uint32(b))=uint8(q)
d= *_i32(a,uint32(l0)+uint32(_consts[153]))
H=int32(*_u8(a,uint32(d+e)+321))
r=int32(*_i8(a,uint32(d)+69))
if r==1{goto h
}
w=float64(3)
i:if r!=0{goto j
}
x=float64(1)
k:I=int32(*_u8(a,uint32(g)+uint32(_consts[154])))
if uint32(I)<8{goto l
}
s=56
m:if H!=0{goto n
}
t=48
o:Q= *_f64(a,uint32(g+25383696+t))
*_i64(a,uint32(b)+4)=300647710740000
*_f64(a,uint32(b)+56)=base.F64_mul(x,base.F64_mul(Q,float64(1e+06)))
h=0
*_i64(a,uint32(b)+1904)=h
u=0
*_u16(a,uint32(b)+1)=uint16(u)
*_i64(a,uint32(b)+1912)=h
*_i32(a,uint32(b)+1920)=u
*_i64(a,uint32(b)+1944)=h
z= -4616189618054758400
*_i64(a,uint32(b)+1936)=z
*_i64(a,uint32(b)+1928)=z
*_i64(a,uint32(b)+1952)=h
*_i64(a,uint32(b)+1960)=h
*_i32(a,uint32(b)+72)= -1
*_i64(a,uint32(b)+64)= -1
*_i64(a,uint32(b)+40)=h
j=q
p:if j==240{goto q
}
n=j+i
*_i64(a,uint32(n)+uint32(_consts[155]))= -4616189618054758400
*_i32(a,uint32(n)+uint32(_consts[156]))= -1
*_i64(a,uint32(n)+uint32(_consts[157]))=0
j=j+24
goto p
h:w=float64(2)
goto i
j:x=w
goto k
l:s=48
goto m
n:t=s
goto o
q:k=10460
r:if base.B2i32(k==10492)==0{goto s
}
A=0
*_i64(a,uint32(b)+360)=A
*_i64(a,uint32(b)+352)=A
J= *_i32(a,uint32(d)+248)
if J!=0{goto t
}
R= *_f64(a,uint32(l0)+uint32(_consts[158]))
y=base.F64_div(float64(1),R)
v=1
u: *_f64(a,uint32(b)+32)=y
*_i32(a,uint32(b)+12)=v
*_i64(a,uint32(b)+48)= -4616189618054758400
S= *_i64(a,uint32(g)+uint32(_consts[159]))
*_i64(a,uint32(b)+24)=S
P= *_i32(a,uint32(d+e*48+400))
*_i32(a,uint32(b)+16)=P
goto g
s: *_i32(a,uint32(k+i))= -1
k=k+4
goto r
t:K= *_i32(a,uint32(d)+252)
L= *_i32(a,uint32(d)+256)
N=base.I32_div_u_s(K,L)
O= *_i32(a,uint32(d)+264)
y=base.F64_convert_i32_u(N)
v=O
goto u
}
func Fn29566(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){a:=m.M
var p,i,j,q,r,s,t,u,P,b,Q,R,S,T,U,V int64
var W,X,aF,Y,Z,aa,ab,ac,ad int64
var aG,c,v,ae,aH,aI,aJ,f,d,e,w,x,y,aK,af,aL int32
var aM,z,k,l,ag,ah,ai,aj,aN,aO,aP,A,ak,al,am,n int32
var B,C,D,E,o,aQ,aR,an,F,ao,ap,aq,G,H,I,g int32
var aS,aT,ar,J,as,aU,aV,aW,K,aX,aY,aZ,L,at,au,a0 int32
var a1,av,aw,ax,ay,az,h,a2,N,O,aA,a3,a4,aB,a5,a6 int32
var aC,aD,aE int32
p=0
aG=m.G0
c=aG-16
m.G0=c
v=2
ae=l4<<3
aH= *_i32(a,uint32(l3)+4048)
aI= *_i32(a,uint32(aH))
aJ=int32(*_i8(a,uint32(aI)+16))
f=l4
d=l3+l4*1336
e=l2+l4*72
i=p
j=p
w=l10+l4<<(uint(v)%32)
x=l11+ae
y=l12+ae
q=p
b:if l5<f{goto a
}
if f!=0{goto c
}
d:af=24
aL= *_i32(a,uint32(d+af))
aM= *_i32(a,uint32(d+20))
z=int32(*_u8(a,uint32(aL+(l1<<(uint(v)%32)+24791040+aM<<1))))
k=int32(*_u8(a,uint32(z)+uint32(_consts[160])))
l=int32(*_u8(a,uint32(z)+uint32(_consts[161])))
ag= *_i32(a,uint32(d+44))
ah= *_i32(a,uint32(d+28))
ai= *_i32(a,uint32(e+40))
aj= *_i32(a,uint32(e+af))
aN= *_i32(a,uint32(l3)+uint32(_consts[162]))
aO= *_i32(a,uint32(l3)+uint32(_consts[163]))
aP=int32(*_u8(a,uint32(aO)+140))
if aP&8!=0{goto e
}
F=0
if F<k{goto f
}
ao=F
g:ap=0
if ap<l{goto h
}
aq=ap
i:G=aj
H=ah
I=F
t=0
j:if base.B2i32(I==ao)==0{goto k
}
P=t
l:J=1
as=aN<<(uint(J)%32)-16
aU= *_i32(a,uint32(l2)+uint32(_consts[164]))
aV=int32(*_u8(a,uint32(aU)+140))
if aV&8!=0{goto m
}
K=3
n:b=(P+base.I64_extend_i32_u(int32(uint32(J<<(uint(as)%32))>>(uint(J)%32))))>>(uint(base.I64_extend_i32_u(as))%64)
aX= *_i32(a,uint32(l0)+uint32(_consts[166]))
if aX!=0{goto o
}
au=int32(*_u8(a,uint32(z)+uint32(_consts[167])))
a0= *_i32(a,uint32(e+68))
a1=int32(*_i16(a,uint32(a0)+2))
if b==0{goto p
}
T=245727
U=base.I64_extend_i32_u(a1>>(uint(K)%32))
V=base.I64_div_u_s(U*U<<(uint(base.I64_extend_i32_u(au+10))%64)+b>>1,b)
if uint64(T)<=uint64(V){goto q
}
W=V
r:av=base.I32_wrap_i64(W)
aw=2
ax=int32(uint32(av)>>(uint(aw)%32))+8
ay=base.I32_clz(ax)
az=28-ay
h=az<<5|int32(uint32(ax)>>(uint(az)%32))&7<<(uint(aw)%32)
a2= *_i32(a,uint32(h)+uint32(_consts[168]))
N=10
O=(av-a2)<<(uint(N)%32)>>(uint(30-ay)%32)
aA=1024-O
a3= *_i32(a,uint32(h)+uint32(_consts[169]))
a4= *_i32(a,uint32(h)+uint32(_consts[170]))
aB=1
a5= *_i32(a,uint32(h)+uint32(_consts[171]))
a6= *_i32(a,uint32(h)+uint32(_consts[172]))
aC=int32(int64((aA*a3+O*a4)>>(uint(N)%32)<<(uint(au)%32))+int64(aB))>>(uint(aB)%32)
X=(b*base.I64_extend_i32_s((aA*a5+O*a6)>>(uint(N)%32))+512)>>10
s: *_i64(a,uint32(c))=X
*_i32(a,uint32(c+12))=aC
aF= *_i64(a,uint32(c))
Y=aF
t:if f==0{goto u
}
v:aD= *_i32(a,uint32(c)+12)
if l10!=0{goto w
}
x:if l11!=0{goto y
}
z:ab=Y<<4
if l12!=0{goto A
}
B:aE=8
f=f+1
d=d+1336
e=e+72
i=b+i
j=base.I64_extend_i32_s(aD)+j
w=w+4
x=x+aE
y=y+aE
q=ab+q
goto b
C:if l8!=0{goto D
}
E:if l9!=0{goto F
}
G: *_i64(a,uint32(l7))=q
ac=2147483647
if ac<=j{goto H
}
ad=j
I: *_u32(a,uint32(l6))=uint32(ad)
m.G0=c+16
return
a:goto C
c:aK=int32(*_u8(a,uint32(l3)+12))
if aK!=1{goto a
}
goto d
e:A=0
if A<k{goto J
}
ak=A
K:al=0
if al<l{goto L
}
am=al
M:n=1
B=ah<<(uint(n)%32)
C=aj<<(uint(n)%32)
D=A
r=0
N:if base.B2i32(D==ak)==0{goto O
}
P=r
goto l
J:ak=k
goto K
L:am=l
goto M
O:E=am
o=0
s=r
P:if E==0{B=B+ag<<(uint(n)%32)
C=C+ai<<(uint(n)%32)
D=D+1
r=s
goto N
}
aQ=int32(*_u16(a,uint32(C+o)))
aR=int32(*_u16(a,uint32(B+o)))
an=aQ-aR
E=E-1
o=o+2
s=s+base.I64_extend_i32_u(an*an)
goto P
f:ao=k
goto g
h:aq=l
goto i
k:g=0
u=t
Q:if base.B2i32(g==aq)!=0{G=G+ai
H=H+ag
I=I+1
t=u
goto j
}
aS=int32(*_u8(a,uint32(G+g)))
aT=int32(*_u8(a,uint32(H+g)))
ar=aS-aT
g=g+1
u=u+base.I64_extend_i32_u(ar*ar)
goto Q
m:aW= *_i32(a,uint32(l2)+uint32(_consts[165]))
K=aW-5
goto n
o:aY= *_i32(a,uint32(e+68))
aZ=int32(*_i16(a,uint32(aY)+2))
L=aZ>>(uint(K)%32)
if L<=119{goto R
}
at=0
S: *_i32(a,uint32(c)+12)=at
Y=b*base.I64_extend_i32_s(L)>>8
goto t
R:Q=2147483647
R=b*base.I64_extend_i32_u(280-L)>>7
if Q<=R{goto T
}
S=R
U:at=base.I32_wrap_i64(S)
goto S
T:S=Q
goto U
p:aC=0
X=0
goto s
q:W=T
goto r
u:Z=4294967295
if Z<=b{goto V
}
aa=b
W: *_u32(a,uint32(l2+aJ<<(uint(v)%32))+uint32(_consts[173]))=uint32(aa)
goto v
V:aa=Z
goto W
w: *_i32(a,uint32(w))=aD
goto x
y: *_i64(a,uint32(x))=b
goto z
A: *_i64(a,uint32(y))=ab
goto B
D: *_u8(a,uint32(l8))=uint8(base.B2i32(i==0))
goto E
F: *_i64(a,uint32(l9))=i<<4
goto G
H:ad=ac
goto I
}
func Fn29620(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){a:=m.M
var p,i,j,q,r,s,t,u,P,b,Q,R,S,T,U,V int64
var W,X,aF,Y,Z,aa,ab,ac,ad int64
var aG,c,v,ae,aH,aI,aJ,f,d,e,w,x,y,aK,af,aL int32
var aM,z,k,l,ag,ah,ai,aj,aN,aO,aP,A,ak,al,am,n int32
var B,C,D,E,o,aQ,aR,an,F,ao,ap,aq,G,H,I,g int32
var aS,aT,ar,J,as,aU,aV,aW,K,aX,aY,aZ,L,at,au,a0 int32
var a1,av,aw,ax,ay,az,h,a2,N,O,aA,a3,a4,aB,a5,a6 int32
var aC,aD,aE int32
p=0
aG=m.G0
c=aG-16
m.G0=c
v=2
ae=l4<<3
aH= *_i32(a,uint32(l3)+4048)
aI= *_i32(a,uint32(aH))
aJ=int32(*_i8(a,uint32(aI)+16))
f=l4
d=l3+l4*1336
e=l2+l4*72
i=p
j=p
w=l10+l4<<(uint(v)%32)
x=l11+ae
y=l12+ae
q=p
b:if l5<f{goto a
}
if f!=0{goto c
}
d:af=24
aL= *_i32(a,uint32(d+af))
aM= *_i32(a,uint32(d+20))
z=int32(*_u8(a,uint32(aL+(l1<<(uint(v)%32)+24791040+aM<<1))))
k=int32(*_u8(a,uint32(z)+uint32(_consts[174])))
l=int32(*_u8(a,uint32(z)+uint32(_consts[175])))
ag= *_i32(a,uint32(d+44))
ah= *_i32(a,uint32(d+28))
ai= *_i32(a,uint32(e+40))
aj= *_i32(a,uint32(e+af))
aN= *_i32(a,uint32(l3)+uint32(_consts[162]))
aO= *_i32(a,uint32(l3)+uint32(_consts[163]))
aP=int32(*_u8(a,uint32(aO)+140))
if aP&8!=0{goto e
}
F=0
if F<k{goto f
}
ao=F
g:ap=0
if ap<l{goto h
}
aq=ap
i:G=aj
H=ah
I=F
t=0
j:if base.B2i32(I==ao)==0{goto k
}
P=t
l:J=1
as=aN<<(uint(J)%32)-16
aU= *_i32(a,uint32(l2)+uint32(_consts[164]))
aV=int32(*_u8(a,uint32(aU)+140))
if aV&8!=0{goto m
}
K=3
n:b=(P+base.I64_extend_i32_u(int32(uint32(J<<(uint(as)%32))>>(uint(J)%32))))>>(uint(base.I64_extend_i32_u(as))%64)
aX= *_i32(a,uint32(l0)+uint32(_consts[166]))
if aX!=0{goto o
}
au=int32(*_u8(a,uint32(z)+uint32(_consts[176])))
a0= *_i32(a,uint32(e+68))
a1=int32(*_i16(a,uint32(a0)+2))
if b==0{goto p
}
T=245727
U=base.I64_extend_i32_u(a1>>(uint(K)%32))
V=base.I64_div_u_s(U*U<<(uint(base.I64_extend_i32_u(au+10))%64)+b>>1,b)
if uint64(T)<=uint64(V){goto q
}
W=V
r:av=base.I32_wrap_i64(W)
aw=2
ax=int32(uint32(av)>>(uint(aw)%32))+8
ay=base.I32_clz(ax)
az=28-ay
h=az<<5|int32(uint32(ax)>>(uint(az)%32))&7<<(uint(aw)%32)
a2= *_i32(a,uint32(h)+uint32(_consts[168]))
N=10
O=(av-a2)<<(uint(N)%32)>>(uint(30-ay)%32)
aA=1024-O
a3= *_i32(a,uint32(h)+uint32(_consts[169]))
a4= *_i32(a,uint32(h)+uint32(_consts[170]))
aB=1
a5= *_i32(a,uint32(h)+uint32(_consts[171]))
a6= *_i32(a,uint32(h)+uint32(_consts[172]))
aC=int32(int64((aA*a3+O*a4)>>(uint(N)%32)<<(uint(au)%32))+int64(aB))>>(uint(aB)%32)
X=(b*base.I64_extend_i32_s((aA*a5+O*a6)>>(uint(N)%32))+512)>>10
s: *_i64(a,uint32(c))=X
*_i32(a,uint32(c+12))=aC
aF= *_i64(a,uint32(c))
Y=aF
t:if f==0{goto u
}
v:aD= *_i32(a,uint32(c)+12)
if l10!=0{goto w
}
x:if l11!=0{goto y
}
z:ab=Y<<4
if l12!=0{goto A
}
B:aE=8
f=f+1
d=d+1336
e=e+72
i=b+i
j=base.I64_extend_i32_s(aD)+j
w=w+4
x=x+aE
y=y+aE
q=ab+q
goto b
C:if l8!=0{goto D
}
E:if l9!=0{goto F
}
G: *_i64(a,uint32(l7))=q
ac=2147483647
if ac<=j{goto H
}
ad=j
I: *_u32(a,uint32(l6))=uint32(ad)
m.G0=c+16
return
a:goto C
c:aK=int32(*_u8(a,uint32(l3)+12))
if aK!=1{goto a
}
goto d
e:A=0
if A<k{goto J
}
ak=A
K:al=0
if al<l{goto L
}
am=al
M:n=1
B=ah<<(uint(n)%32)
C=aj<<(uint(n)%32)
D=A
r=0
N:if base.B2i32(D==ak)==0{goto O
}
P=r
goto l
J:ak=k
goto K
L:am=l
goto M
O:E=am
o=0
s=r
P:if E==0{B=B+ag<<(uint(n)%32)
C=C+ai<<(uint(n)%32)
D=D+1
r=s
goto N
}
aQ=int32(*_u16(a,uint32(C+o)))
aR=int32(*_u16(a,uint32(B+o)))
an=aQ-aR
E=E-1
o=o+2
s=s+base.I64_extend_i32_u(an*an)
goto P
f:ao=k
goto g
h:aq=l
goto i
k:g=0
u=t
Q:if base.B2i32(g==aq)!=0{G=G+ai
H=H+ag
I=I+1
t=u
goto j
}
aS=int32(*_u8(a,uint32(G+g)))
aT=int32(*_u8(a,uint32(H+g)))
ar=aS-aT
g=g+1
u=u+base.I64_extend_i32_u(ar*ar)
goto Q
m:aW= *_i32(a,uint32(l2)+uint32(_consts[165]))
K=aW-5
goto n
o:aY= *_i32(a,uint32(e+68))
aZ=int32(*_i16(a,uint32(aY)+2))
L=aZ>>(uint(K)%32)
if L<=119{goto R
}
at=0
S: *_i32(a,uint32(c)+12)=at
Y=b*base.I64_extend_i32_s(L)>>8
goto t
R:Q=2147483647
R=b*base.I64_extend_i32_u(280-L)>>7
if Q<=R{goto T
}
S=R
U:at=base.I32_wrap_i64(S)
goto S
T:S=Q
goto U
p:aC=0
X=0
goto s
q:W=T
goto r
u:Z=4294967295
if Z<=b{goto V
}
aa=b
W: *_u32(a,uint32(l2+aJ<<(uint(v)%32))+uint32(_consts[173]))=uint32(aa)
goto v
V:aa=Z
goto W
w: *_i32(a,uint32(w))=aD
goto x
y: *_i64(a,uint32(x))=b
goto z
A: *_i64(a,uint32(y))=ab
goto B
D: *_u8(a,uint32(l8))=uint8(base.B2i32(i==0))
goto E
F: *_i64(a,uint32(l9))=i<<4
goto G
H:ad=ac
goto I
}
func Fn29792(m*base.Module,l0 int32,l1 int32,l2 int32)float64{a:=m.M
var w,Q,x,y,z,A,B,R,S,b,C,p,T,U,V,f float64
var W,X,D,Y,E,g,Z,j,aa,c,F,q,ab,ac,ad,h float64
var ae,af,G,ag,H,i,ah,r,ai,aj,d,s,ak,I,al,am float64
var e,an,ao,ap float64
var aq,aJ,t,aK,aL,aM,J,aN,ar,as,at,au,av,aw,aO,ax int32
var ay,aP,aQ,az,aR,aA,K,L,aS,aT,aB,k,N,l,O,aU int32
var P,aC,aD,aV,aE,aF,aW,u,aX,aG,aY,aZ,v,a0 int32
var n,aH,o,aI int64
w=float64(0)
aq=0
aJ=m.G0
t=aJ-16
m.G0=t
Q=float64(1)
aK= *_i32(a,uint32(l0)+uint32(_consts[177]))
x=base.F64_add(base.F64_mul(base.F64_convert_i32_s(aK),float64(-0.25)),Q)
if base.F64_le(x,w)==aq{goto j
}
ap=Q
k:m.G0=t+16
return ap
j:aL= *_i32(a,uint32(l1)+uint32(_consts[164]))
aM=int32(*_u8(a,uint32(aL)+140))
if aM&8!=0{goto l
}
J=25619984
m:aN=int32(*_u8(a,uint32(l2)+uint32(_consts[178])))
ar=2
as= *_i32(a,uint32(l1)+uint32(_consts[179]))
at=31
au=0
av=3
aw=aN<<(uint(ar)%32)-as>>(uint(at)%32)&int32(uint32(au-as)>>(uint(av)%32))
aO=int32(*_u8(a,uint32(l2)+uint32(_consts[180])))
ax= *_i32(a,uint32(l1)+uint32(_consts[181]))
ay=aO<<(uint(ar)%32)-ax>>(uint(at)%32)&int32(uint32(au-ax)>>(uint(av)%32))
aP= *_i32(a,uint32(l1)+224)
aQ= *_i32(a,uint32(l0)+uint32(_consts[153]))
az=int32(*_u8(a,uint32(aQ)+28))
aR=int32(*_u8(a,uint32(az)+uint32(_consts[178])))
aA=1
K=int32(*_u8(a,uint32(az)+uint32(_consts[180])))
L=4
aS= *_i32(a,uint32(l1)+228)
aT= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(aT)+uint32(_consts[182]))
y=w
z=w
k=aq
N=aP&(aR-aA)*K<<(uint(L)%32)+aS&(K-aA)<<(uint(L)%32)
n:if k<aw{goto o
}
a0=base.I32_div_s(aw*ay,int32(16))
ai=base.F64_convert_i32_s(a0)
aj=float64(1e-06)
d=base.F64_add(base.F64_div(z,ai),aj)
s=base.F64_add(base.F64_div(y,ai),aj)
if base.F64_ge(d,s)!=0{goto p
}
al=float64(1)
if base.F64_lt(d,x)==0{e=al
goto a
}
am=base.F64_sub(s,d)
if base.F64_gt(am,float64(0.5))==0{e=al
goto a
}
e=base.F64_add(base.F64_div(am,base.F64_add(d,d)),float64(1))
a:an=float64(3)
if base.F64_gt(e,an)!=0{goto q
}
ao=e
r:ap=ao
goto k
l:J=12809864
goto m
o:l=0
O=N
A=y
B=z
s:if ay<=l{goto t
}
aU= *_i32(a,uint32(l1)+uint32(_consts[183]))
P=aU+O
aC=P+8
aD= *_i32(a,uint32(aC))
if aD<0{goto u
}
R= *_f64(a,uint32(P))
if base.F64_lt(R,float64(0))==0{aa=R
goto v
}
S=base.F64_convert_i32_u(aD)
w:b=base.F64_mul(S,float64(0.0625))
C=float64(0)
n=base.I64_reinterpret_f64(b)
if n<=4601133429810003967{goto x
}
if uint64(n)<=9218868437227405311{goto d
}
j=b
b: *_f64(a,uint32(P))=j
aa=j
v:aX= *_i32(a,uint32(l1)+252)
aG= *_i32(a,uint32(l1)+268)
aY=m.T0[aB].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aX+k*aG+l,aG,J,0,t+12)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto y
}
c=base.F64_mul(base.F64_convert_i32_s(aY),float64(0.0625))
F=float64(0)
o=base.I64_reinterpret_f64(c)
if o<=4601133429810003967{goto z
}
if uint64(o)<=9218868437227405311{goto e
}
r=c
c:l=l+4
O=O+16
A=base.F64_add(A,r)
B=base.F64_add(B,aa)
goto s
t:y=A
z=B
k=k+4
N=N+K<<(uint(L)%32)
goto n
u:aV= *_i32(a,uint32(l1)+24)
aE= *_i32(a,uint32(l1)+40)
aF=m.T0[aB].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aV+k*aE+l,aE,J,0,t+8)
a=m.M
aW=m.ExcPending
if aW==0{*_i32(a,uint32(aC))=aF
S=base.F64_convert_i32_s(aF)
goto w
}
y:return float64(0)
f:j=Z
goto b
g:D=base.F64_div(f,base.F64_add(f,float64(2)))
Y=base.F64_mul(f,base.F64_mul(f,float64(0.5)))
E=base.F64_mul(D,D)
g=base.F64_mul(E,E)
Z=base.F64_add(base.F64_mul(W,float64(0.6931471803691238)),base.F64_add(f,base.F64_sub(base.F64_add(base.F64_mul(D,base.F64_add(Y,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(E,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),X),Y)))
goto f
d:p=base.F64_add(b,float64(1))
aH=base.I64_reinterpret_f64(p)
u=base.I32_wrap_i64(int64(uint64(aH)>>32))+614242
if uint32(u)<=1129316351{goto A
}
U=C
B:V=base.F64_convert_i32_s(int32(uint32(u)>>20)-1023)
f=base.F64_add(base.F64_reinterpret_i64(aH&4294967295|base.I64_extend_i32_u(u&1048575+1072079006)<<32),float64(-1))
W=V
X=base.F64_add(base.F64_mul(V,float64(1.9082149292705877e-10)),U)
goto g
x:if 13830554455654793216<=uint64(n){goto C
}
if uint32(base.I32_wrap_i64(int64(uint64(n)>>31)))<2034237440{goto D
}
if 13822319959671308288<=uint64(n){goto d
}
f=b
W=C
X=C
goto g
C:if base.F64_eq(b,float64(-1))!=0{Z=math.Float64frombits(uint64(0xfff0000000000000))
goto f
}
j=base.F64_div(base.F64_sub(b,b),float64(0))
goto b
D:j=b
goto b
A:if 1074790399<uint32(u){goto E
}
T=base.F64_sub(b,base.F64_add(p,float64(-1)))
F:U=base.F64_div(T,p)
goto B
E:T=base.F64_add(base.F64_sub(b,p),float64(1))
goto F
h:r=ah
goto c
i:G=base.F64_div(h,base.F64_add(h,float64(2)))
ag=base.F64_mul(h,base.F64_mul(h,float64(0.5)))
H=base.F64_mul(G,G)
i=base.F64_mul(H,H)
ah=base.F64_add(base.F64_mul(ae,float64(0.6931471803691238)),base.F64_add(h,base.F64_sub(base.F64_add(base.F64_mul(G,base.F64_add(ag,base.F64_add(base.F64_mul(i,base.F64_add(base.F64_mul(i,base.F64_add(base.F64_mul(i,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(H,base.F64_add(base.F64_mul(i,base.F64_add(base.F64_mul(i,base.F64_add(base.F64_mul(i,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),af),ag)))
goto h
e:q=base.F64_add(c,float64(1))
aI=base.I64_reinterpret_f64(q)
v=base.I32_wrap_i64(int64(uint64(aI)>>32))+614242
if uint32(v)<=1129316351{goto G
}
ac=F
H:ad=base.F64_convert_i32_s(int32(uint32(v)>>20)-1023)
h=base.F64_add(base.F64_reinterpret_i64(aI&4294967295|base.I64_extend_i32_u(v&1048575+1072079006)<<32),float64(-1))
ae=ad
af=base.F64_add(base.F64_mul(ad,float64(1.9082149292705877e-10)),ac)
goto i
z:if 13830554455654793216<=uint64(o){goto I
}
if uint32(base.I32_wrap_i64(int64(uint64(o)>>31)))<2034237440{goto J
}
if 13822319959671308288<=uint64(o){goto e
}
h=c
ae=F
af=F
goto i
I:if base.F64_eq(c,float64(-1))!=0{ah=math.Float64frombits(uint64(0xfff0000000000000))
goto h
}
r=base.F64_div(base.F64_sub(c,c),float64(0))
goto c
J:r=c
goto c
G:if 1074790399<uint32(v){goto K
}
ab=base.F64_sub(c,base.F64_add(q,float64(-1)))
L:ac=base.F64_div(ab,q)
goto H
K:ab=base.F64_add(base.F64_sub(c,q),float64(1))
goto L
p:ak=float64(1)
if base.F64_lt(s,x)==0{e=ak
goto a
}
I=base.F64_sub(d,s)
if base.F64_gt(I,float64(0.5))==0{e=ak
goto a
}
e=base.F64_add(base.F64_div(base.F64_add(I,I),d),float64(1))
goto a
q:ao=an
goto r
}
func Fn30109(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,K,ai,r,aj,L,b,i,N,O,P,j,ak,c,Q,s int32
var t,R,k,u,S,v,al,T,U,w,x,V,y,W,l,z int32
var X,am,A,an,Y,Z,ao,f,aa,ap,aq,d,ar,B,C,D int32
var ab,as,at,n,o,ac,au,E,av,ad,ae,aw,g,ax,ay,e int32
var az,F,G,H,aA,p,q,af,aB int32
var aC,I,aD,ag,J,aE,ah int64
h=l0*l1
K= *_i32(a,uint32(l4)+12)
if K!=0{goto f
}
g:r=0
*_i32(a,uint32(l4)+20)=r
aj= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(l4)+16)=aj
*_i32(a,uint32(l4)+12)=l4+8
*_i32(a,uint32(l4)+8)=r
if r<h{goto h
}
i:aB= *_i32(a,uint32(l4)+4)
return base.B2i32(aB==0)
f:ai= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(K))=ai
goto g
h:L=h-1
b=0
i= -1
j:N= *_i32(a,uint32(l3))
O=b<<2
P= *_i32(a,uint32(N+O))
j=P&4095
if uint32(j)<=3{goto k
}
if i<b{goto l
}
c=i
m:Q=b+j
if Q<L{goto n
}
s=L
o:if s<=c{goto p
}
t=N+c<<2+4
R=j
k=c
u=0
q:S=1
v=k+S
al= *_i32(a,uint32(t))
T=al&4095
if uint32(T)<=3{goto r
}
U=T
s:w=v+U
if u<w{goto t
}
x=R
V=u
u:if v!=s{t=t+4
R=x
k=v
u=V
goto q
}
y=x
v:W= *_i32(a,uint32(l4)+20)
if y!=1{n=y
o=W
goto b
}
l=W
z=c
w:aC=int64(*_u32(a,uint32(l2+O)))
if l!=0{goto x
}
y:A= *_i32(a,uint32(l4)+16)
if A==0{goto z
}
aq= *_i32(a,uint32(A))
*_i32(a,uint32(l4)+16)=aq
d=A
A:ar= *_i32(a,uint32(l4)+12)
*_i32(a,uint32(ar))=d
B=0
*_i32(a,uint32(d)+8)=B
*_i32(a,uint32(l4)+12)=d
*_i32(a,uint32(d))=B
*_i32(a,uint32(l4)+20)=d
C=d
D=B
B:ab=1
*_i32(a,uint32(C)+8)=D+ab
as= *_i32(a,uint32(C)+4)
*_i64(a,uint32(as+D<<3))=aC<<32|65536
p=ab
q=z
a:af=b+p
if af<h{b=af
i=q
goto j
}
goto i
c: *_i32(a,uint32(G)+8)=H+1
aA= *_i32(a,uint32(G)+4)
*_i64(a,uint32(aA+H<<3))=base.I64_extend_i32_u(n<<16)|base.I64_extend_i32_u(int32(uint32(P)>>12))<<32|2
p=n
q=c
goto a
b:if o!=0{goto C
}
D:E= *_i32(a,uint32(l4)+16)
if E==0{goto E
}
ay= *_i32(a,uint32(E))
*_i32(a,uint32(l4)+16)=ay
e=E
F:az= *_i32(a,uint32(l4)+12)
*_i32(a,uint32(az))=e
F=0
*_i32(a,uint32(e)+8)=F
*_i32(a,uint32(l4)+12)=e
*_i32(a,uint32(e))=F
*_i32(a,uint32(l4)+20)=e
G=e
H=F
goto c
p:at= *_i32(a,uint32(l4)+20)
n=j
o=at
goto b
k:ak= *_i32(a,uint32(l4)+20)
l=ak
z=i
goto w
l:c=b
goto m
n:s=Q
goto o
G:y=k-b+1
goto v
r:U=S
goto s
t:if h<=w{goto G
}
x=k+(1-b)
V=w
goto u
x:X= *_i32(a,uint32(l)+8)
am= *_i32(a,uint32(l4))
if X!=am{C=l
D=X
goto B
}
goto y
z:I=1
an= *_i32(a,uint32(l4))
Y=an<<3+12
Z=0
aD=base.I64_div_u_s(int64(2147418112),I)
ag=base.I64_extend_i32_u(Y)
if 4294967295<uint64(I*ag){f=Z
goto d
}
if uint64(aD)<uint64(ag){f=Z
goto d
}
ao=Fn38022(m,Y*base.I32_wrap_i64(I))
a=m.M
f=ao
d:if f!=0{*_i32(a,uint32(f)+4)=f+12
d=f
goto A
}
aa=1
ap= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=ap|aa
p=aa
q=z
goto a
C:ac= *_i32(a,uint32(o)+8)
au= *_i32(a,uint32(l4))
if ac!=au{G=o
H=ac
goto c
}
goto D
E:J=1
av= *_i32(a,uint32(l4))
ad=av<<3+12
ae=0
aE=base.I64_div_u_s(int64(2147418112),J)
ah=base.I64_extend_i32_u(ad)
if 4294967295<uint64(J*ah){g=ae
goto e
}
if uint64(aE)<uint64(ah){g=ae
goto e
}
aw=Fn38022(m,ad*base.I32_wrap_i64(J))
a=m.M
g=aw
e:if g!=0{*_i32(a,uint32(g)+4)=g+12
e=g
goto F
}
ax= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=ax|1
p=n
q=c
goto a
}
func Fn30131(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,u,i,ax,f,v,L,w,N,ay,O,x,P,Q,R,az int32
var d,S,T,U,V,W,y,X,z,e,A,B,C,Y,n,Z int32
var aa,D,o,p,ab,ac,E,F,ad,ae,af,G,ag,ah,k,H int32
var q,aA,b,ai,aj,aB,c,ak,I,g,J,al,aC,l,aD,aE int32
var aF,aG,aH,aI,am,r,s,an,ao,ap,aq,ar,as int32
var at,j,aJ,au,K,aK,av,t,aL,aw int64
h=0
u=1
i= *_i32(a,uint32(l0))
if h<i{goto h
}
S=Fn38024(m,base.I32_wrap_i64(int64(0)),3)
a=m.M
if S!=0{k=h
H=S
goto b
}
T=h
i:U=0
an=T
ao=U
ap=U
aq=h
ar=u
j:Fn38023(m,ap)
a=m.M
Fn38023(m,ao)
a=m.M
if ar==0{goto d
}
Fn38023(m,an)
a=m.M
as=i*60
if as==0{goto d
}
base.MemoryFill(m,l1,int32(0),as)
d:return aq
b:q=0
K=1
aK=base.I64_div_u_s(int64(2147418112),K)
av=base.I64_extend_i32_u(k)
if 4294967295<uint64(K*av){b=q
goto e
}
if uint64(aK)<uint64(av){b=q
goto e
}
aA=Fn38022(m,k*base.I32_wrap_i64(K))
a=m.M
b=aA
e:t=base.I64_extend_i32_u(k)*3
ai=16
aj=0
if t!=0{goto k
}
l:aB=Fn38022(m,ai*base.I32_wrap_i64(t))
a=m.M
c=aB
f:if b==0{r=q
s=u
goto c
}
if c==0{r=q
s=u
goto c
}
ak=1
I=0
if i<=I{r=ak
s=I
goto c
}
g=l1
J=0
al=i
m:aC= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(aC+J))
aD= *_i32(a,uint32(l))
Fn30175(m,aD,15,b,c,g)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn30175(m,l+4,15,b,c,g+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn30175(m,l+1028,15,b,c,g+24)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn30175(m,l+2052,15,b,c,g+36)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn30175(m,l+3076,15,b,c,g+48)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
am=al-1
if am!=0{g=g+60
J=J+4
al=am
goto m
}
r=ak
s=I
c:an=H
ao=b
ap=c
aq=r
ar=s
goto j
n:V=d+base.I32_wrap_i64(j)<<1
W=0
y=i*5
if y<2{goto o
}
X=1
if y<=X{goto p
}
z=y
q:e=l1
A=W
B=V
C=d
Y=h
r: *_i32(a,uint32(e+8))=C
*_i32(a,uint32(e+4))=B
n= *_i32(a,uint32(e))
Z=B+n
*_i32(a,uint32(e+16))=Z
aa=C+n<<1
*_i32(a,uint32(e+20))=aa
if n<A{goto s
}
D=n
t:o= *_i32(a,uint32(e+12))
if o<D{goto u
}
p=o
v:ab=o+Z
ac=aa+o<<1
E=Y+2
if z&2147483646!=E{e=e+24
A=p
B=ab
C=ac
Y=E
goto r
}
if z&1==0{k=p
H=d
goto b
}
F=p
ad=ab
ae=ac
af=E
w:G=l1+af*12
*_i32(a,uint32(G)+8)=ae
*_i32(a,uint32(G)+4)=ad
ag= *_i32(a,uint32(G))
if ag<F{goto x
}
ah=ag
y:k=ah
H=d
goto b
h:ax= *_i32(a,uint32(l0)+8)
f=l1
v=ax
L=i
at=0
z: *_i32(a,uint32(f+48))=40
w=256
*_i32(a,uint32(f+36))=w
*_i32(a,uint32(f+24))=w
*_i32(a,uint32(f+12))=w
N=280
ay= *_i32(a,uint32(v))
O= *_i32(a,uint32(ay)+3236)
if O<=0{goto A
}
x=int32(int64(int32(1)<<(uint(O)%32))+int64(N))
B: *_i32(a,uint32(f))=x
j=at+base.I64_extend_i32_s(x)+808
P=L-1
if P!=0{f=f+60
v=v+4
L=P
at=j
goto z
}
Q=3
R=0
if j!=0{goto C
}
D:az=Fn38024(m,base.I32_wrap_i64(j),Q)
a=m.M
d=az
g:if d!=0{goto n
}
T=0
goto i
A:x=N
goto B
C:aJ=base.I64_div_u_s(int64(2147418112),j)
au=base.I64_extend_i32_u(Q)
if 4294967295<uint64(j*au){d=R
goto g
}
if uint64(aJ)<uint64(au){d=R
goto g
}
goto D
o:F=W
ad=V
ae=d
af=h
goto w
p:z=X
goto q
s:D=A
goto t
u:p=D
goto v
x:ah=F
goto y
k:aL=base.I64_div_u_s(int64(2147418112),t)
aw=base.I64_extend_i32_u(ai)
if 4294967295<uint64(t*aw){c=aj
goto f
}
if uint64(aL)<uint64(aw){c=aj
goto f
}
goto l
a:return 0
}
func Fn30350(m*base.Module,l0 int32){a:=m.M
var X,n,l,c,o,p,q,r,s,t,Y,u,Z,aa,ab,ac int32
var v,ad,ae,h,w,af,ag,ah,x,ai,y,aj,f,d,b,g int32
var i,e,ak,z,A,al,B,C,am,D,an,ao,E,F,G,H int32
var I,J,K,L,j,k,N,O,P,Q,R,S,ap,T,U,aq int32
var V,W int32
X= *_i32(a,uint32(l0)+332)
n= *_i32(a,uint32(X)+20)
l= *_i32(a,uint32(l0)+244)
if l==1{goto c
}
if uint32(l-5)<=4294967291{goto d
}
e:v=0
ad= *_i32(a,uint32(l0)+28)
ae= *_i32(a,uint32(l0)+232)
if n!=0{goto f
}
h=3
g:w=ae<<(uint(h)%32)
af=base.I32_div_s(int32(int64(ad)+int64(w))-1,w)
*_i32(a,uint32(l0)+264)=af
ag= *_i32(a,uint32(l0)+32)
ah= *_i32(a,uint32(l0)+236)
x=ah<<(uint(h)%32)
ai=base.I32_div_s(int32(int64(ag)+int64(x))-1,x)
y=0
*_i32(a,uint32(l0)+272)=y
*_i32(a,uint32(l0)+268)=ai
aj= *_i32(a,uint32(l0)+244)
if aj<=y{goto a
}
f=l0+276
d=v
h:b= *_i32(a,uint32(l0+248+d<<2))
g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+52)=g
i= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+56)=i
*_i32(a,uint32(b)+64)=g<<(uint(h)%32)
e=g*i
*_i32(a,uint32(b)+60)=e
ak= *_i32(a,uint32(b)+28)
z=base.I32_rem_u_s(ak,g)
if z!=0{goto i
}
A=g
j: *_i32(a,uint32(b)+68)=A
al= *_i32(a,uint32(b)+32)
B=base.I32_rem_u_s(al,i)
if B!=0{goto k
}
C=i
l: *_i32(a,uint32(b)+72)=C
am= *_i32(a,uint32(l0)+272)
if 11<=am+e{goto m
}
n:if e<=0{goto b
}
E=e&3
if E!=0{goto o
}
J=e
p:if uint32(e)<4{goto b
}
K=J+4
q:L= *_i32(a,uint32(l0)+272)
j=1
*_i32(a,uint32(l0)+272)=L+j
k=2
*_i32(a,uint32(f+L<<(uint(k)%32)))=d
N= *_i32(a,uint32(l0)+272)
*_i32(a,uint32(l0)+272)=N+j
*_i32(a,uint32(f+N<<(uint(k)%32)))=d
O= *_i32(a,uint32(l0)+272)
*_i32(a,uint32(l0)+272)=O+j
*_i32(a,uint32(f+O<<(uint(k)%32)))=d
P= *_i32(a,uint32(l0)+272)
*_i32(a,uint32(l0)+272)=P+j
*_i32(a,uint32(f+P<<(uint(k)%32)))=d
Q=4
R=K-Q
if Q<R{K=R
goto q
}
b:S=d+1
ap= *_i32(a,uint32(l0)+244)
if S<ap{d=S
goto h
}
a:T= *_i32(a,uint32(l0)+204)
if 0<T{goto r
}
s:return
c:c= *_i32(a,uint32(l0)+248)
o=1
*_i32(a,uint32(c)+68)=o
if n!=0{goto t
}
p=8
u: *_i32(a,uint32(c)+64)=p
*_i32(a,uint32(c)+60)=1
*_i64(a,uint32(c)+52)=4294967297
q= *_i32(a,uint32(c)+32)
r= *_i32(a,uint32(c)+12)
s=base.I32_rem_u_s(q,r)
if s!=0{goto v
}
t=r
w: *_i32(a,uint32(c)+72)=t
*_i32(a,uint32(l0)+272)=1
Y= *_i32(a,uint32(c)+28)
*_i32(a,uint32(l0)+264)=Y
*_i32(a,uint32(l0)+268)=q
*_i32(a,uint32(l0)+276)=0
goto a
t:p=o
goto u
v:t=s
goto w
d:u= *_i32(a,uint32(l0))
*_i32(a,uint32(u)+24)=l
*_i32(a,uint32(u)+20)=26
Z= *_i32(a,uint32(l0))
*_i32(a,uint32(Z)+28)=4
aa= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(aa))
m.T0[ab].(func(*base.Module,int32))(m,l0)
a=m.M
ac=m.ExcPending
if ac==0{goto e
}
x:return
f:h=v
goto g
i:A=z
goto j
k:C=B
goto l
m:D= *_i32(a,uint32(l0))
*_i32(a,uint32(D)+20)=13
an= *_i32(a,uint32(D))
m.T0[an].(func(*base.Module,int32))(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto x
}
goto n
o:F=E
y:G= *_i32(a,uint32(l0)+272)
H=1
*_i32(a,uint32(l0)+272)=G+H
*_i32(a,uint32(f+G<<2))=d
I=F-H
if I!=0{F=I
goto y
}
J=e& -4
goto p
r:U=65535
aq= *_i32(a,uint32(l0)+264)
V=aq*T
if U<=V{goto z
}
W=V
A: *_i32(a,uint32(l0)+200)=W
goto s
z:W=U
goto A
}
func Fn30418(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,d,e,f,g,h,al,am,an,ao,r,s,t,u,v,w int32
var x,y,i,z,ap,A,L,aq,ar,N,as,at,O,au,av,aw int32
var ax,ay,j,B,C,D,E,k,P,l,n,o,F,Q,G,az int32
var c,R,aA,aB,S,aC,H,aD,p,T,aE,aF,U,V,aG,aH int32
var q,I,aI,W,aJ,aK,aL,aM,X,aN,aO,aP,aQ,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,aR,ah,ai,aS,aT,aj,aU,J,aV,ak int32
var aW,aX,aY,aZ,a0,K int32
if 0<l4{b= *_i32(a,uint32(l0)+324)
d= *_i32(a,uint32(l0)+456)
e= *_i32(a,uint32(d)+32)
f= *_i32(a,uint32(d)+28)
g= *_i32(a,uint32(d)+24)
h= *_i32(a,uint32(d)+20)
al= *_i32(a,uint32(l1)+8)
am= *_i32(a,uint32(l1)+4)
an= *_i32(a,uint32(l1))
ao= *_i32(a,uint32(l0)+112)
r=l2
s=l3
t=l4
u=ao
for{v=r<<2
w= *_i32(a,uint32(al+v))
x= *_i32(a,uint32(v+am))
y= *_i32(a,uint32(v+an))
i= *_i32(a,uint32(s))
if i&3!=0{z=int32(*_u8(a,uint32(y)))
ap=int32(*_u8(a,uint32(w)))
A=2
L=ap<<(uint(A)%32)
aq= *_i32(a,uint32(f+L))
ar=int32(*_u8(a,uint32(x)))
N=ar<<(uint(A)%32)
as= *_i32(a,uint32(e+N))
at=int32(*_u8(a,uint32(z+(b+(aq+as)>>16))))
O=3
au= *_i32(a,uint32(h+L))
av=int32(*_u8(a,uint32(b+au+z)))
aw= *_i32(a,uint32(N+g))
ax=int32(*_u8(a,uint32(b+aw+z)))
ay=at<<(uint(O)%32)&2016|av<<8&63488|int32(uint32(ax)>>(uint(O)%32))
*_u16(a,uint32(i))=uint16(ay)
j=1
B=w+j
C=x+j
D=y+j
E=i+A
k=u-j
}else{B=w
C=x
D=y
E=i
k=u
}
P=int32(uint32(k)>>1)
if P!=0{l=B
n=C
o=D
F=E
Q=P
for{G=int32(*_u8(a,uint32(o)))
az=int32(*_u8(a,uint32(l)))
c=2
R=az<<(uint(c)%32)
aA= *_i32(a,uint32(f+R))
aB=int32(*_u8(a,uint32(n)))
S=aB<<(uint(c)%32)
aC= *_i32(a,uint32(e+S))
H=16
aD=int32(*_u8(a,uint32(G+(b+(aA+aC)>>(uint(H)%32)))))
p=3
T=2016
aE= *_i32(a,uint32(R+h))
aF=int32(*_u8(a,uint32(b+aE+G)))
U=8
V=63488
aG= *_i32(a,uint32(g+S))
aH=int32(*_u8(a,uint32(b+aG+G)))
q=1
I=int32(*_u8(a,uint32(o+q)))
aI=int32(*_u8(a,uint32(l+q)))
W=aI<<(uint(c)%32)
aJ= *_i32(a,uint32(h+W))
aK=int32(*_u8(a,uint32(I+(b+aJ))))
aL= *_i32(a,uint32(W+f))
aM=int32(*_u8(a,uint32(n+q)))
X=aM<<(uint(c)%32)
aN= *_i32(a,uint32(e+X))
aO=int32(*_u8(a,uint32(b+(aL+aN)>>(uint(H)%32)+I)))
aP= *_i32(a,uint32(X+g))
aQ=int32(*_u8(a,uint32(b+aP+I)))
*_i32(a,uint32(F))=aD<<(uint(p)%32)&T|aF<<(uint(U)%32)&V|int32(uint32(aH)>>(uint(p)%32))|(aK<<(uint(U)%32)&V|aO<<(uint(p)%32)&T|int32(uint32(aQ)>>(uint(p)%32)))<<(uint(H)%32)
Y=l+c
Z=n+c
aa=o+c
ab=F+4
ac=Q-q
if ac!=0{l=Y
n=Z
o=aa
F=ab
Q=ac
continue
}
break
break
}
ad=Y
ae=Z
af=aa
ag=ab
}else{ad=B
ae=C
af=D
ag=E
}
if k&1!=0{aR=int32(*_u8(a,uint32(ad)))
ah=2
ai=aR<<(uint(ah)%32)
aS= *_i32(a,uint32(f+ai))
aT=int32(*_u8(a,uint32(ae)))
aj=aT<<(uint(ah)%32)
aU= *_i32(a,uint32(e+aj))
J=int32(*_u8(a,uint32(af)))
aV=int32(*_u8(a,uint32(b+(aS+aU)>>16+J)))
ak=3
aW= *_i32(a,uint32(ai+h))
aX=int32(*_u8(a,uint32(b+aW+J)))
aY= *_i32(a,uint32(aj+g))
aZ=int32(*_u8(a,uint32(b+aY+J)))
a0=aV<<(uint(ak)%32)&2016|aX<<8&63488|int32(uint32(aZ)>>(uint(ak)%32))
*_u16(a,uint32(ag))=uint16(a0)
}else{}
K=1
if uint32(K)<uint32(t){r=r+K
s=s+4
t=t-K
u=k
continue
}
break
break
}
}else{}
return
}
func Fn31039(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var I,aD,b,J,K,f,L,aE,aF,aG,N,aH,aI,aJ,O,aK int32
var h,P,Q,R,i,p,S,T,U,V,q,W,X,aL,Y,Z int32
var aa,j,ab,ac,aM,aN,ad,aO,k,ae,r,af,l,s,t,ag int32
var ah,ai,u,aj,ak,aP,al,am,an,v,ao,aQ,w,ap,x,aq int32
var y,ar,as,n,o,aR,z,A,at,aS,B,aT,C,D,E,F int32
var au,av,aw,ax,ay,G,H,e,g,az,aA,aU,aB,aV,aW,aX int32
var aC,c,d int32
I=0
aD=m.G0
b=aD-16
m.G0=b
J=6
if l0==I{c=J
d=b
goto a
}
K= *_i32(a,uint32(l0)+12)
if uint32(K)<=uint32(l1){c=J
d=b
goto a
}
f= *_i32(a,uint32(l0))
L= *_i32(a,uint32(l0)+28)
if L==0{goto g
}
w=0
ap=L+l1<<2
x= *_i32(a,uint32(ap))
if x==w{goto h
}
aq=K-l1
y=ap+4
i:ar= *_i32(a,uint32(y))
if ar!=0{z=ar
A=x
goto d
}
as=aq-1
if as!=0{aq=as
y=y+4
goto i
}
n=w
o=x
c:aR= *_i32(a,uint32(f)+4)
C=aR+1
D=0
E=n
F=o
j:au= *_i32(a,uint32(l0)+20)
if uint32(au)<=uint32(C-D){G=D
H=E
e=F
g=b
goto k
}
av=au
aw=C
ax=E
ay=F
l:G=aw-av
H=ax
e=ay
g=b
k:if e==0{goto e
}
if uint32(G)<=uint32(e){goto e
}
az=G-e
*_i32(a,uint32(l3))=az
aA= *_i32(a,uint32(l0)+32)
if aA!=0{goto m
}
aU= *_i32(a,uint32(l0)+20)
aB=Fn30803(m,f,e+aU-1)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if aB!=0{c=aB
d=g
goto a
}
aW=Fn30818(m,f,az,l2)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
c=aW
d=g
a:m.G0=d+16
return c
d:at=0
aS= *_i32(a,uint32(f)+4)
B=aS+1
if uint32(z)<=uint32(B){C=B
D=z
E=at
F=A
goto j
}
aT= *_i32(a,uint32(l0)+20)
av=aT
aw=B
ax=at
ay=A
goto l
g:aE= *_i32(a,uint32(l0)+8)
aF= *_i32(a,uint32(l0)+4)
aG=int32(*_u8(a,uint32(l0)+16))
N=Fn30803(m,f,aE+aF+l1*aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if N!=0{c=N
d=b
goto a
}
aI= *_i32(a,uint32(l0))
aJ=int32(*_u8(a,uint32(l0)+16))
O=Fn30801(m,aI,b+8,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if O!=0{c=O
d=b
goto a
}
h=int32(*_u8(a,uint32(l0)+16))
if h!=0{goto n
}
o:ab=0
n=ab
o=ab
goto c
b:return 0
p:ac=l1
q:aM= *_i32(a,uint32(l0))
aN=int32(*_u8(a,uint32(l0)+16))
ad=Fn30801(m,aM,b+12,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if ad!=0{goto f
}
k=int32(*_u8(a,uint32(l0)+16))
if k==0{goto f
}
ae=k&3
r=0
if 4<=uint32(k){goto r
}
ah=r
ai=r
s:u=b+12+ah
aj=ai
ak=ae
t:aP=int32(*_u8(a,uint32(u)))
al=aP|aj<<8
am=1
an=ak-am
if an!=0{u=u+am
aj=al
ak=an
goto t
}
v=al
u:if v!=0{z=v
A=j
goto d
}
f:ao=ac+1
aQ= *_i32(a,uint32(l0)+12)
if uint32(ao)<uint32(aQ){ac=ao
goto q
}
n=ad
o=j
goto c
n:P=h&3
Q=0
if 4<=uint32(h){goto v
}
U=Q
V=I
w:q=b+8+U
W=P
X=V
x:aL=int32(*_u8(a,uint32(q)))
Y=aL|X<<8
Z=1
aa=W-Z
if aa!=0{q=q+Z
W=aa
X=Y
goto x
}
j=Y
y:if j!=0{goto p
}
goto o
v:R=Q
z:i=R+4
if h&252!=i{R=i
goto z
}
p= *_i32(a,uint32(i+b+4))
S=8
T=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(S)%32))^base.I32_rotr(p,S)
if P==0{j=T
goto y
}
U=i
V=T
goto w
r:af=r
A:l=af+4
if k&252!=l{af=l
goto A
}
s=8
t= *_i32(a,uint32(l+b+s))
ag=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(s)%32))^base.I32_rotr(t,s)
if ae==0{v=ag
goto u
}
ah=l
ai=ag
goto s
h:n=w
o=0
goto c
e:aC=0
*_i32(a,uint32(l3))=aC
*_i32(a,uint32(l2))=aC
c=H
d=g
goto a
m: *_i32(a,uint32(l2))=aA+e-1
c=H
d=g
goto a
}
func Fn31477(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var T,U,n,b,g,e,h,o,i,f,j,p,w,x,V,y int32
var W,z,q,X,A,Y,B,Z,C,D,r,aa,E,ab,F,G int32
var ac,H,ad,I,ae,J,af,ag,K,L,ah,ai,aj,c,ak,N int32
var d,al,O,P,am,k int32
var s,u,Q,t,R,l,v,S,an int64
T=m.G0
U=m.G4
if T-U<65536{goto d
}
n=m.G0
b=n+ -64
m.G0=b
s= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=s
u= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=u
Q= *_i64(a,uint32(l1)+16)
t=32
g=base.I32_wrap_i64(int64(uint64(Q)>>(uint(t)%64)))
e=base.I32_wrap_i64(int64(uint64(u)>>(uint(t)%64)))
R= *_i64(a,uint32(l1)+8)
h=base.I32_wrap_i64(int64(uint64(R)>>(uint(t)%64)))
o=base.I32_wrap_i64(int64(uint64(s)>>(uint(t)%64)))
i=base.I32_wrap_i64(Q)
f=base.I32_wrap_i64(u)
j=base.I32_wrap_i64(R)
p=base.I32_wrap_i64(s)
if 30<uint32(f+(j*-3+p<<1)+15){goto a
}
if 30<uint32(h*-3+o<<1+e+15){goto a
}
if 30<uint32(p+f<<1+i*-3+15){goto a
}
if 30<uint32(o+e<<1+g*-3+15){goto a
}
*_i32(a,uint32(b)+48)=f
w=i+j
x=8
V=base.I32_div_s(w+(j+p)+(i+f+w),x)
*_i32(a,uint32(b)+24)=V
*_i32(a,uint32(b)+52)=e
y=h+g
W=base.I32_div_s(y+(h+o)+(e+g+y),x)
*_i32(a,uint32(b)+28)=W
e: *_i32(a,uint32(b)+60)=0
c=Fn30775(m,l0,40,n+-4)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
N= *_i32(a,uint32(b)+60)
if N!=0{k=N
goto b
}
l=0
*_i64(a,uint32(c)+32)=l
*_i64(a,uint32(c)+24)=l
*_i64(a,uint32(c)+16)=l
*_i64(a,uint32(c)+8)=l
*_i64(a,uint32(c))=l
*_i32(a,uint32(b)+60)=0
d=Fn30775(m,l0,40,n+-4)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
O= *_i32(a,uint32(b)+60)
if O!=0{k=O
goto b
}
v=0
*_i64(a,uint32(d)+32)=v
*_i64(a,uint32(d)+24)=v
*_i64(a,uint32(d)+16)=v
P=1
*_i32(a,uint32(c)+32)=P
S= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+8)=S
*_i64(a,uint32(c))=s
*_i64(a,uint32(d))=S
an= *_i64(a,uint32(b)+48)
*_i64(a,uint32(d)+8)=an
*_i32(a,uint32(c)+36)=d
am= *_i32(a,uint32(l3))
*_i32(a,uint32(d)+36)=am
*_i32(a,uint32(d)+32)=P
*_i32(a,uint32(l3))=c
k=0
b:m.G0=b- -64
return k
d:base.Wasm_trap_unreachable()
for{}
a:z=j+p
q=2
X=base.I32_div_s(z,q)
*_i32(a,uint32(b)+8)=X
A=h+o
Y=base.I32_div_s(A,q)
*_i32(a,uint32(b)+12)=Y
*_i32(a,uint32(b)+48)=f
B=i+f
Z=base.I32_div_s(B,q)
*_i32(a,uint32(b)+40)=Z
C=i+j
D=C+z
r=4
aa=base.I32_div_s(D,r)
*_i32(a,uint32(b)+16)=aa
*_i32(a,uint32(b)+52)=e
E=e+g
ab=base.I32_div_s(E,q)
*_i32(a,uint32(b)+44)=ab
F=h+g
G=F+A
ac=base.I32_div_s(G,r)
*_i32(a,uint32(b)+20)=ac
H=C+B
ad=base.I32_div_s(H,r)
*_i32(a,uint32(b)+32)=ad
I=F+E
ae=base.I32_div_s(I,r)
*_i32(a,uint32(b)+36)=ae
J=8
af=base.I32_div_s(H+D,J)
*_i32(a,uint32(b)+24)=af
ag=base.I32_div_s(I+G,J)
*_i32(a,uint32(b)+28)=ag
if uint32(l2)<3{goto e
}
K=int32(uint32(l2)>>1)
L=Fn31477(m,l0,b,K,l3)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
if L!=0{k=L
goto b
}
ai=Fn31477(m,l0,n+-40,K,l3)
a=m.M
aj=m.ExcPending
if aj==0{k=ai
goto b
}
c:return 0
}
func Fn33299(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var at,au,av,b,aw,ax,o,p,ay,az,aA,aB,c,aC,q,aD int32
var j,I,J,aE,aF,r,K,f,s,L,aG,N,aH,O,t,aI int32
var u,P,Q,aJ,R,aK,aL,S,aM,T,h,aN,aO,aP,d,aQ int32
var v,aR,k,U,V,aS,W,X,Y,w,aT,x,e,aU,y,Z int32
var z,aa,aV,A,l,B,ab,ac,ad,i,aW,ae,C,aX,af,ag int32
var ah,ai,aY,D,n,aj,aZ,a0,a1,a2,a3,a4,a5,E,ak,g int32
var F,al,a6,am,a7,an,G,a8,H,ao,ap,a9,aq,ba,bb,ar int32
var bc,as int32
_,_,_=aN,aZ,a2
at=m.G0
au=m.G4
if at-au<65536{goto j
}
av=m.G0
b=av-96
m.G0=b
aw= *_i32(a,uint32(l2))
if 0<aw{goto a
}
ax=int32(*_u16(a,uint32(l1)+4))
if uint32(ax)<=31{goto k
}
*_i32(a,uint32(b)+24)=25879844
d=b+32
aQ=8
*_u16(a,uint32(d)+4)=uint16(aQ)
*_i32(a,uint32(d))=26254004
v= *_i32(a,uint32(b+24))
if v==0{goto l
}
k=Fn35766(m,v)
a=m.M
U=int32(*_u16(a,uint32(d)+4))
if k<=1023{goto m
}
*_i32(a,uint32(d)+8)=k
V=U| -32
n: *_i32(a,uint32(d)+16)=v
*_u16(a,uint32(d)+4)=uint16(V)
*_i32(a,uint32(d)+12)=k+1
o:aS=int32(*_u16(a,uint32(l1)+4))
W=1
X=aS&W
Y=int32(*_u16(a,uint32(d)+4))
if Y&W!=0{goto p
}
if X!=0{goto q
}
w=0
aT= *_i32(a,uint32(d)+8)
x=base.I32_extend16_s(Y)
if x<w{goto r
}
e=x>>5
s:aU= *_i32(a,uint32(d)+16)
if x&2!=0{goto t
}
y=aU
u:Z=0
if Z<e{goto v
}
z=Z
w:aa=int32(*_u16(a,uint32(l1)+4))
if aa&1!=0{goto x
}
aV= *_i32(a,uint32(l1)+8)
A=base.I32_extend16_s(aa)
if A<0{goto y
}
l=A>>5
z:if w<l{goto A
}
B=l
B:ab=l-B
if e<ab{goto C
}
ac=ab
D:ad=0
if ad<=e{goto E
}
i=ad
F:if y==0{goto G
}
aW= *_i32(a,uint32(l1)+16)
ae=e&(e>>31)<<1
C=y+ae
if z<0{goto H
}
af=z
I:if af!=i{goto J
}
ag=1
if i==0{D=ag
goto g
}
if A&2!=0{goto K
}
ah=aW
L:ai=B<<1+ah
if ai==C{D=ag
goto g
}
aY=Fn35777(m,ai,C,i)
a=m.M
D=base.B2i32(aY==0)
g:n=D
d:aj=base.B2i32(n==0)
M:aZ=Fn35521(m,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
a1= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+12)=a1
if aj!=0{goto h
}
*_i32(a,uint32(l2))=1
a:m.G0=b+96
return
j:base.Wasm_trap_unreachable()
for{}
k:o= *_i32(a,uint32(l0)+192)
if o!=0{goto N
}
Fn33273(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
goto a
N:p=0
ay= *_i32(a,uint32(o))
az= *_i32(a,uint32(ay)+16)
aA=m.T0[az].(func(*base.Module,int32,int32)int32)(m,o,p)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
*_i32(a,uint32(b)+28)=aA
c=b+32
aC=8
*_u16(a,uint32(c)+4)=uint16(aC)
*_i32(a,uint32(c))=26254004
q= *_i32(a,uint32(b+28))
if q==0{goto O
}
j=Fn35766(m,q)
a=m.M
I=int32(*_u16(a,uint32(c)+4))
if j<=1023{goto P
}
*_i32(a,uint32(c)+8)=j
J=I| -32
Q: *_i32(a,uint32(c)+16)=q
*_u16(a,uint32(c)+4)=uint16(J)
*_i32(a,uint32(c)+12)=j+1
R:aE= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+20)=aE
aF= *_i32(a,uint32(l2))
if 0<aF{h=p
goto c
}
r= *_i32(a,uint32(l0)+112)
if r==0{h=p
goto c
}
K= *_i32(a,uint32(r))
if K!=0{goto S
}
T: *_i32(a,uint32(l2))=1
h=0
c: *_i32(a,uint32(l0)+124)=h
aN=Fn35521(m,c)
a=m.M
aO=m.ExcPending
if aO==0{goto a
}
b:return
O:aD=2
*_u16(a,uint32(c)+4)=uint16(aD)
goto R
P:J=I&31|j<<5
goto Q
S:f=K
s=r+4
U:L=int32(*_u16(a,uint32(f)+8))
if L&1!=0{goto V
}
N=int32(*_u16(a,uint32(c)+4))
if N&1!=0{goto e
}
aH= *_i32(a,uint32(f)+12)
O=base.I32_extend16_s(L)
if O<0{goto W
}
t=O>>5
X:aI= *_i32(a,uint32(c)+8)
u=base.I32_extend16_s(N)
if u<0{goto Y
}
P=u>>5
Z:if t!=P{goto e
}
Q=f+4
aJ= *_i32(a,uint32(c)+16)
if u&2!=0{goto aa
}
R=aJ
ab:aK= *_i32(a,uint32(Q)+16)
aL=int32(*_u16(a,uint32(Q)+4))
if aL&2!=0{goto ac
}
S=aK
ad:aM=Fn37983(m,S,R,t<<1)
a=m.M
if aM==0{h=f
goto c
}
e:T= *_i32(a,uint32(s))
if T!=0{f=T
s=s+4
goto U
}
goto T
V:aG=int32(*_u16(a,uint32(c)+4))
if aG&1==0{goto e
}
h=f
goto c
W:t=aH
goto X
Y:P=aI
goto Z
aa:R=b+38
goto ab
ac:S=f+10
goto ad
l:aR=2
*_u16(a,uint32(d)+4)=uint16(aR)
goto o
m:V=U&31|k<<5
goto n
h:a5= *_i32(a,uint32(l2))
if 0<a5{goto a
}
E= *_i32(a,uint32(l0)+112)
if E==0{goto a
}
ak= *_i32(a,uint32(E))
if ak!=0{goto ae
}
af: *_i32(a,uint32(l2))=1
goto a
q:a2=Fn35521(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
a4= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+16)=a4
goto h
p:aj=base.B2i32(X==0)
goto M
r:e=aT
goto s
t:y=b+38
goto u
v:z=e
goto w
x:n=0
goto d
y:l=aV
goto z
A:B=w
goto B
C:ac=e
goto D
E:i=ac
goto F
G:n=base.B2i32(i==0)
goto d
H:aX=Fn35766(m,C+ae)
a=m.M
af=aX
goto I
J:n=0
goto d
K:ah=l1+6
goto L
i: *_i32(a,uint32(l0)+124)=g
goto a
ae:g=ak
F=E+4
ag:al=int32(*_u16(a,uint32(g)+8))
if al&1!=0{goto ah
}
am=int32(*_u16(a,uint32(l1)+4))
if am&1!=0{goto f
}
a7= *_i32(a,uint32(g)+12)
an=base.I32_extend16_s(al)
if an<0{goto ai
}
G=an>>5
aj:a8= *_i32(a,uint32(l1)+8)
H=base.I32_extend16_s(am)
if H<0{goto ak
}
ao=H>>5
al:if G!=ao{goto f
}
ap=g+4
a9= *_i32(a,uint32(l1)+16)
if H&2!=0{goto am
}
aq=a9
an:ba= *_i32(a,uint32(ap)+16)
bb=int32(*_u16(a,uint32(ap)+4))
if bb&2!=0{goto ao
}
ar=ba
ap:bc=Fn37983(m,ar,aq,G<<1)
a=m.M
if bc==0{goto i
}
f:as= *_i32(a,uint32(F))
if as!=0{g=as
F=F+4
goto ag
}
goto af
ah:a6=int32(*_u16(a,uint32(l1)+4))
if a6&1==0{goto f
}
goto i
ai:G=a7
goto aj
ak:ao=a8
goto al
am:aq=l1+6
goto an
ao:ar=g+10
goto ap
}
func Fn35149(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,ao,q,F,ap,r,G,h,H,I,b,c,aq,J,s,ar int32
var K,as,L,at,N,au,av,aw,ax,j,k,O,t,d,e,P int32
var Q,R,u,S,T,U,V,v,l,w,x,W,n,X,o,Y int32
var i,y,z,Z,ay,aa,A,ab,ac,ad,B,C,ae,af,ag,ah int32
var ai,aj,D,f,g,ak,al,am,an,E int32
p= *_i32(a,uint32(l0)+24)
ao= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(l0)+8)
F=ao-q
ap= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+16)
G=(ap-r)>>1
if G<F{goto d
}
h=F
e:if h<8{goto f
}
H=int32(uint32(h)>>3)
I=H+1
b=q
c=r
g:aq=int32(*_u8(a,uint32(b)))
*_u16(a,uint32(c))=uint16(aq)
J=2
s=1
ar=int32(*_u8(a,uint32(b+s)))
*_u16(a,uint32(c+J))=uint16(ar)
K=4
as=int32(*_u8(a,uint32(b+J)))
*_u16(a,uint32(c+K))=uint16(as)
L=6
at=int32(*_u8(a,uint32(b+3)))
*_u16(a,uint32(c+L))=uint16(at)
N=8
au=int32(*_u8(a,uint32(b+K)))
*_u16(a,uint32(c+N))=uint16(au)
av=int32(*_u8(a,uint32(b+5)))
*_u16(a,uint32(c+10))=uint16(av)
aw=int32(*_u8(a,uint32(b+L)))
*_u16(a,uint32(c+12))=uint16(aw)
ax=int32(*_u8(a,uint32(b+7)))
*_u16(a,uint32(c+14))=uint16(ax)
j=b+N
k=c+16
O=I-s
if uint32(s)<uint32(O){I=O
b=j
c=k
goto g
}
t=h&7
if p==0{goto h
}
d=0
e=p
P=H+1
i: *_i32(a,uint32(e))=d
*_i32(a,uint32(e+28))=d+7
*_i32(a,uint32(e+24))=d+6
*_i32(a,uint32(e+20))=d+5
Q=4
*_i32(a,uint32(e+16))=d+Q
*_i32(a,uint32(e+12))=d+3
R=8
*_i32(a,uint32(e+R))=d+2
u=1
*_i32(a,uint32(e+Q))=d+u
S=d+R
T=e+32
U=P-u
if uint32(u)<uint32(U){d=S
e=T
P=U
goto i
}
V=S
v=j
l=T
w=k
x=t
j:if 0<x{n=V
X=v
o=l
Y=w
i=x
goto b
}
*_i32(a,uint32(l0)+16)=w
*_i32(a,uint32(l0)+8)=v
if l!=0{E=l
goto a
}
c:return
d: *_i32(a,uint32(l1))=15
h=G
goto e
k: *_i32(a,uint32(l0)+16)=k
*_i32(a,uint32(l0)+8)=j
return
a: *_i32(a,uint32(l0)+24)=E
goto c
b:y=X
z=Y
Z=i+1
l:ay=int32(*_u8(a,uint32(y)))
*_u16(a,uint32(z))=uint16(ay)
aa=z+2
A=1
ab=y+A
ac=Z-A
if uint32(A)<uint32(ac){y=ab
z=aa
Z=ac
goto l
}
*_i32(a,uint32(l0)+16)=aa
*_i32(a,uint32(l0)+8)=ab
if o==0{goto c
}
ad=i&7
if ad==0{goto m
}
B=n
C=o
ae=ad
n: *_i32(a,uint32(C))=B
af=C+4
ag=1
ah=B+ag
ai=ae-ag
if ai!=0{B=ah
C=af
ae=ai
goto n
}
aj=ah
D=af
o:if uint32(i)<8{E=D
goto a
}
f=aj
g=D
p: *_i32(a,uint32(g))=f
*_i32(a,uint32(g+28))=f+7
*_i32(a,uint32(g+24))=f+6
*_i32(a,uint32(g+20))=f+5
ak=4
*_i32(a,uint32(g+16))=f+ak
*_i32(a,uint32(g+12))=f+3
al=8
*_i32(a,uint32(g+al))=f+2
*_i32(a,uint32(g+ak))=f+1
am=g+32
an=f+al
if an!=n+i{f=an
g=am
goto p
}
E=am
goto a
h:W=0
if t==W{goto k
}
n=W
X=j
o=0
Y=k
i=t
goto b
f:V=0
v=q
l=p
w=r
x=h
goto j
m:aj=n
D=o
goto o
}
func Fn36071(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,w,x,b,y,z,i,j,e,A,c,k,B,C,l,D int32
var E,F,G,H,f,g,I,J,n,K,L,d,N,O,P,Q int32
var R,S,T,o,U,V,W,p,q,X,r,Y,Z,s,t,u int32
var aa,ab,h,ac,ad,ae,af,ag,ah int32
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
b=x-16
m.G0=b
if l0!=0{goto e
}
Fn37790(m,9260885,9125207,227,9404110)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:base.Wasm_trap_unreachable()
for{}
f:Fn37790(m,9560245,9125207,191,8863710)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn37790(m,9560245,9125207,191,8863710)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:Fn37790(m,9560245,9125207,230,9404110)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:Fn37790(m,9560313,9125207,229,9404110)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:Fn37790(m,9260470,9125207,228,9404110)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:if l1==0{goto j
}
y=int32(*_u16(a,uint32(l0)))
if y!=3{goto i
}
z=int32(*_u16(a,uint32(l1)))
if z!=2{goto h
}
i= *_i32(a,uint32(l1)+36)
if i==0{goto k
}
e=i
l:A= *_i32(a,uint32(l1)+24)
c=A-e
k= *_i32(a,uint32(l0)+4)
if k!=0{goto m
}
n:if c!=0{goto o
}
p:if l2&1==0{goto q
}
X=int32(*_u16(a,uint32(l1)))
if X!=2{goto f
}
r= *_i32(a,uint32(l1)+20)
if r!=0{goto r
}
b:s=0
*_i32(a,uint32(l1)+20)=s
t=s
s:u=0
*_u16(a,uint32(l1))=uint16(u)
*_i32(a,uint32(l1)+32)=u
aa= *_i32(a,uint32(l1)+40)
Fn36083(m,l1,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
h=t
c:m.G0=b+16
return h
k:j= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+36)=j
e=j
goto l
m:B= *_i32(a,uint32(l1)+20)
C= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+4)=C
*_i32(a,uint32(b))=c
if e==B{goto t
}
l=9527048
u: *_i32(a,uint32(b)+8)=l
Fn36079(m,1,k,9732859,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+4)
F= *_i32(a,uint32(l1)+36)
Fn36080(m,16,E,F,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto n
t:l=9844351
goto u
a:return 0
o:H= *_i32(a,uint32(l1)+36)
f=c
g=H
v:if g!=0{goto w
}
Fn37790(m,9260748,9130324,439,8889829)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:goto p
y:if d<=0{goto z
}
W= *_i32(a,uint32(l1)+36)
p=W+d
*_i32(a,uint32(l1)+36)=p
q=f-d
if q!=0{f=q
g=p
goto v
}
goto x
A:Fn37790(m,9560313,9130324,442,8889829)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
B:Fn37790(m,9260832,9130324,441,8889829)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
C:Fn37790(m,9260885,9130324,440,8889829)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:if l0==0{goto C
}
I= *_i32(a,uint32(l0)+8)
if I==0{goto B
}
J=int32(*_u16(a,uint32(l0)))
if J!=3{goto A
}
D:n= *_i32(a,uint32(l0)+8)
K= *_i32(a,uint32(n)+8)
L= *_i32(a,uint32(K)+16)
d=m.T0[L].(func(*base.Module,int32,int32,int32)int32)(m,n,g,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if d<0{goto E
}
F:goto y
E:O= *(*int32)(unsafe.Add(a,_consts[43]))
if O==27{goto D
}
goto F
z:if l2&2==0{goto G
}
T=int32(*_u16(a,uint32(l1)))
if T!=2{goto g
}
o= *_i32(a,uint32(l1)+20)
if o!=0{goto H
}
I: *_i32(a,uint32(l1)+20)=0
t= -1
goto s
G:h= -1
goto c
H:U= *_i32(a,uint32(l1)+40)
Fn36083(m,o,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto I
q:h=0
goto c
r:Y= *_i32(a,uint32(l1)+40)
Fn36083(m,r,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
goto b
}
func Fn36182(m*base.Module,l0 int32){a:=m.M
var p,E,F,b,q,h,G,i,H,al,am,k,an,ao,l,ap int32
var aq,ar,as,r,at,j,au,d,I,av,J,aw,K,L,N,e int32
var O,c,ax,P,Q,R,s,ay,S,t,T,az,u,U,aA,f int32
var V,v,w,x,n,aB,W,y,z,A,X,aC,Y,aD,o,Z int32
var aa,ab,ac,ad,aE,g,ae,af,ag,B,aF,ah,C,ai,aG,D int32
var aj,aH int32
var ak int64
p=0
if l0!=0{goto h
}
i:return
h:E= *_i32(a,uint32(l0))
if E!=0{goto j
}
k:K= *_i32(a,uint32(l0)+20)
if K!=0{goto l
}
m:L= *_i32(a,uint32(l0)+112)
if L!=0{goto n
}
o:N= *_i32(a,uint32(l0)+64)
if N!=0{goto p
}
q:e= *_i32(a,uint32(l0)+388)
if e!=0{goto r
}
s:ad= *_i32(a,uint32(l0)+84)
if ad==0{goto e
}
Fn36273(m,ad,23154,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto f
}
g= *_i32(a,uint32(l0)+84)
if g==0{goto e
}
ae=0
af= *_i32(a,uint32(g)+4)
if ae<af{goto t
}
u:aH= *_i32(a,uint32(g)+12)
Fn38023(m,aH)
a=m.M
Fn38023(m,g)
a=m.M
e: *_i32(a,uint32(l0)+84)=0
goto i
j:F= *_i32(a,uint32(l0)+12)
if 0<F{goto v
}
J=E
w:Fn38023(m,J)
a=m.M
aw= *_i32(a,uint32(l0)+4)
Fn38023(m,aw)
a=m.M
*_i32(a,uint32(l0)+16)=0
ak=0
*_i64(a,uint32(l0)+8)=ak
*_i64(a,uint32(l0))=ak
goto k
v:b=4
q=p
h=F
G=p
x:i= *_i32(a,uint32(l0))
H=4
al= *_i32(a,uint32(l0)+4)
am= *_i32(a,uint32(al+q))
switch am-7{case 0,4,5:goto y
default:d=h
case 6:goto z
case 7,8,10,11:r=H
goto c
case 9,12:goto A
case 38,39,40,41,42,43:goto B
}
b:I=G+1
if I<d{b=b+20
q=q+4
h=d
G=I
goto x
}
av= *_i32(a,uint32(l0))
J=av
goto w
a:Fn38023(m,j)
a=m.M
au= *_i32(a,uint32(l0)+12)
d=au
goto b
c:at= *_i32(a,uint32(i+r+b-4))
j=at
goto a
B:as= *_i32(a,uint32(b+i+4))
if as==1{d=h
goto b
}
r=H
goto c
A:ar= *_i32(a,uint32(b+i))
Fn38023(m,ar)
a=m.M
r=8
goto c
y:l= *_i32(a,uint32(b+i))
ap= *_i32(a,uint32(l0)+20)
if uint32(l)<uint32(ap){j=l
goto a
}
aq= *_i32(a,uint32(l0)+24)
if uint32(aq)<=uint32(l){j=l
goto a
}
d=h
goto b
z:k= *_i32(a,uint32(b+i))
an= *_i32(a,uint32(l0)+20)
if uint32(k)<uint32(an){j=k
goto a
}
ao= *_i32(a,uint32(l0)+24)
if uint32(ao)<=uint32(k){j=k
goto a
}
d=h
goto b
l:Fn38023(m,K)
a=m.M
*_i64(a,uint32(l0)+20)=0
goto m
n:Fn38023(m,L)
a=m.M
goto o
p:Fn38023(m,N)
a=m.M
goto q
r:O= *_i32(a,uint32(e))
if O!=0{goto C
}
D:c= *_i32(a,uint32(e)+8)
if c!=0{goto E
}
F:f= *_i32(a,uint32(e)+20)
if f!=0{goto G
}
H:Fn38023(m,e)
a=m.M
*_i32(a,uint32(l0)+388)=0
goto s
C:Fn38023(m,O)
a=m.M
goto D
E:Fn36273(m,c,23158,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto f
}
P=0
Q= *_i32(a,uint32(c)+4)
if P<Q{goto I
}
J:aA= *_i32(a,uint32(c)+12)
Fn38023(m,aA)
a=m.M
Fn38023(m,c)
a=m.M
goto F
f:return
I:R=Q
s=P
K:ay= *_i32(a,uint32(c)+12)
S= *_i32(a,uint32(ay+s<<2))
if S!=0{goto L
}
u=R
M:U=s+1
if U<u{R=u
s=U
goto K
}
goto J
L:t=S
N:T= *_i32(a,uint32(t)+12)
Fn38023(m,t)
a=m.M
if T!=0{t=T
goto N
}
az= *_i32(a,uint32(c)+4)
u=az
goto M
G:V= *_i32(a,uint32(e)+12)
if f!=0{goto O
}
P:goto H
O:if 0<V{goto Q
}
R:Fn38023(m,f)
a=m.M
goto P
Q:v=f+60
w=f+44
x=p
S:n=f+x*92
aB= *_i32(a,uint32(n)+4)
if aB==1{goto T
}
aa= *_i32(a,uint32(n)+36)
if aa==0{goto d
}
Fn38023(m,aa)
a=m.M
d:ab=92
ac=x+1
if ac!=V{v=v+ab
w=w+ab
x=ac
goto S
}
goto R
T:W= *_i32(a,uint32(n)+40)
if W<=0{goto d
}
y=w
z=v
A=W
X=0
U:aC= *_i32(a,uint32(y))
if aC!=4{o=A
goto g
}
Y= *_i32(a,uint32(z))
if Y==0{o=A
goto g
}
Fn38023(m,Y)
a=m.M
aD= *_i32(a,uint32(n)+40)
o=aD
g:Z=X+1
if Z<o{y=y+4
z=z+8
A=o
X=Z
goto U
}
goto d
t:ag=af
B=ae
V:aF= *_i32(a,uint32(g)+12)
ah= *_i32(a,uint32(aF+B<<2))
if ah!=0{goto W
}
D=ag
X:aj=B+1
if aj<D{ag=D
B=aj
goto V
}
goto u
W:C=ah
Y:ai= *_i32(a,uint32(C)+12)
Fn38023(m,C)
a=m.M
if ai!=0{C=ai
goto Y
}
aG= *_i32(a,uint32(g)+4)
D=aG
goto X
}
func Fn36189(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var E,F,G,g,b,d,j,H,k,I,n,J,o,K,p,L int32
var N,O,P,Q,R,S,q,T,r,s,U,t,u,V,W,v int32
var X,w,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,x,ai,e,y int32
var z,aj,ak,h,l,al,f,A,am,an,ao,B,C,D,i,ap int32
var aq,ar,c,as int32
_=aj
E=m.G0
F=m.G4
if E-F<65536{goto i
}
G=m.G0
g=G-16
m.G0=g
b=l0
d=l2
j=0
b:H= *_i32(a,uint32(b))
switch H-4{case 0:goto j
case 1:goto k
case 2:goto l
case 3,4:goto m
case 5:goto n
default:c=j
}
a:m.G0=g+16
return c
i:base.Wasm_trap_unreachable()
for{}
e:as= *_i32(a,uint32(b)+12)
b=as
goto b
f:c=0
goto a
n:if 16<=uint32(d){goto o
}
p:v= *_i32(a,uint32(l1)+128)
X= *_i32(a,uint32(b)+16)
if X!=0{goto q
}
af= *_i32(a,uint32(l1)+44)
ag= *_i32(a,uint32(b)+24)
ah= *_i32(a,uint32(b)+28)
x=g+12
ai=m.G0
e=ai-16
m.G0=e
y=0
*_i32(a,uint32(e)+4)=y
z= *_i32(a,uint32(af)+84)
if z==y{goto r
}
*_i32(a,uint32(e)+12)=ah
*_i32(a,uint32(e)+8)=ag
aj=Fn36271(m,z,e+8,e+4)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
h= *_i32(a,uint32(e)+4)
if h==0{goto s
}
l= *_i32(a,uint32(h)+8)
switch l{case 0:f=l
goto d
case 1:goto t
default:}
al= *_i32(a,uint32(h)+20)
*_i32(a,uint32(x))=al
f=l
d:m.G0=e+16
if f<=0{goto u
}
if f==1{goto v
}
A= -220
w:am= *_i32(a,uint32(b)+24)
an= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+40)=an
*_i32(a,uint32(l1)+36)=am
c=A
goto a
k:O= *_i32(a,uint32(b)+16)
switch O{case 0:goto x
default:goto e
case 3:goto y
}
l:N= *_i32(a,uint32(b)+16)
if 15<N{c=j
goto a
}
goto e
j:K= *_i32(a,uint32(b)+20)
if K!=0{goto z
}
p=d|16
A:L= *_i32(a,uint32(b)+12)
b=L
d=p
goto b
m:k=b
B:I= *_i32(a,uint32(k)+12)
n=Fn36189(m,I,l1,d)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
if n!=0{c=n
goto a
}
o= *_i32(a,uint32(k)+16)
if o!=0{k=o
goto B
}
goto f
c:return 0
z:p=d
goto A
y:S= *_i32(a,uint32(b)+12)
q=Fn36189(m,S,l1,d)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
if q!=0{c=q
goto a
}
r= *_i32(a,uint32(b)+20)
if r!=0{goto C
}
D:t=0
u= *_i32(a,uint32(b)+24)
if u!=0{b=u
j=t
goto b
}
c=t
goto a
x:if uint32(d)<16{goto e
}
P= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=P|2048
Q= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Q-1
R= *_i32(a,uint32(b)+12)
b=R
goto b
C:s=Fn36189(m,r,l1,d)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
if s!=0{c=s
goto a
}
goto D
o:V= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=V|2048
W= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=W-1
goto p
g:if v!=0{goto E
}
D=l1- -64
F:i= *_i32(a,uint32(C<<3+D))
*_i32(a,uint32(b)+12)=i
if i==0{goto G
}
ar= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=ar|67108864
goto f
q:w= *_i32(a,uint32(b)+20)
Y= *_i32(a,uint32(l1)+56)
if Y<=0{goto h
}
Z= *_i32(a,uint32(l1)+12)
aa=int32(*_u8(a,uint32(Z)+8))
if aa&128==0{goto h
}
ab=int32(*_u8(a,uint32(l1)+1))
if ab&1==0{c= -209
goto a
}
h:ac= *_i32(a,uint32(l1)+52)
if w<=ac{C=w
goto g
}
ad= *_i32(a,uint32(b)+24)
ae= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+40)=ae
*_i32(a,uint32(l1)+36)=ad
c= -218
goto a
r:f= -217
goto d
s:f= -217
goto d
t: *_i32(a,uint32(x))=h+16
f=1
goto d
v:ao= *_i32(a,uint32(g)+12)
B= *_i32(a,uint32(ao))
*_i32(a,uint32(b)+20)=B
C=B
goto g
u:A= -217
goto w
E:D=v
goto F
G:ap= *_i32(a,uint32(b)+24)
aq= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+40)=aq
*_i32(a,uint32(l1)+36)=ap
c= -217
goto a
}
func Fn36266(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,K,L,N,b,z,A,p,j,k,q,O,e,c,P,d int32
var Q,l,R,S,T,U,V,W,X,Y,B,Z,aa,ab,ac,h int32
var ad,ae,af,C,r,s,D,t,n,i,u,ag,E,f,g,v int32
var F,o,ah,ai,G,aj,H,I,J,ak,w,x,al,am int32
_,_,_,_,_,_=R,T,V,X,Z,ab
y=0
K=m.G0
L=m.G4
if K-L<65536{goto h
}
N=m.G0
b=N-128
m.G0=b
*_i32(a,uint32(b)+92)=l2
if base.B2i32(l1!= -223)&base.B2i32(6<=uint32(l1+220))==0{goto i
}
if 4294966796<=uint32(l1){goto j
}
w=8984311
k:x=Fn36244(m,27952672,w)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if x!=0{goto l
}
m:am=0
*_u8(a,uint32(l0+x))=uint8(am)
n:m.G0=b+128
return
h:base.Wasm_trap_unreachable()
for{}
i:z= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=z+4
A=0
p= *_i32(a,uint32(z))
j= *_i32(a,uint32(p)+4)
if j==A{i=y
u=A
goto b
}
k= *_i32(a,uint32(p)+8)
q= *_i32(a,uint32(p))
O= *_i32(a,uint32(q)+12)
if 2<=O{goto o
}
D=27
t=k-j
if D<=t{goto p
}
n=t
q:if n!=0{goto r
}
s:i=n
u=base.B2i32(27<t)
b:if 4294966796<=uint32(l1){goto t
}
E=8984311
u:f=E
g=l0
c:v=int32(*_u8(a,uint32(f)))
if v!=37{goto v
}
F=int32(*_u8(a,uint32(f)+1))
if F!=110{goto w
}
if i!=0{goto x
}
y:o=g+i
if u!=0{goto z
}
G=o
A:f=f+2
g=G
goto c
o:e=j
c=y
B:if uint32(k)<=uint32(e){r=e
s=c
goto d
}
P= *_i32(a,uint32(q)+20)
d=m.T0[P].(func(*base.Module,int32,int32)int32)(m,e,k)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if 128<=uint32(d){goto C
}
*_u8(a,uint32(b+96+c))=uint8(d)
h=c+1
e:ad= *_i32(a,uint32(q))
ae=m.T0[ad].(func(*base.Module,int32)int32)(m,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
C=ae+e
if h<27{e=C
c=h
goto B
}
r=C
s=h
d:i=s
u=base.B2i32(uint32(r)<uint32(k))
goto b
a:return
C:if uint32(d)<65536{goto f
}
if 17<c{goto f
}
*_i32(a,uint32(b)+48)=int32(uint32(d)>>24)
l=b+96+c
R=Fn37958(m,l,5,8432143,b+48)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+32)=int32(uint32(d)>>16)&255
T=Fn37958(m,l+4,3,8432604,b+32)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+16)=int32(uint32(d)>>8)&255
V=Fn37958(m,l+6,3,8432604,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b))=d&255
X=Fn37958(m,l+8,3,8432604,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h=c+10
goto e
f:if 21<c{r=e
s=c
goto d
}
*_i32(a,uint32(b)+80)=int32(uint32(d)>>8)&255
B=b+96+c
Z=Fn37958(m,B,5,8432143,b+80)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+64)=d&255
ab=Fn37958(m,B+4,3,8432604,b- -64)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
h=c+6
goto e
p:n=D
goto q
r:base.MemoryCopy(m,b+96,j,n)
goto s
t:ag= *_i32(a,uint32(l1<<2)+uint32(_consts[184]))
E=ag
goto u
g: *_u8(a,uint32(g))=uint8(I)
J=1
f=H+J
g=g+J
goto c
D:aj=0
*_u8(a,uint32(g))=uint8(aj)
goto n
v:if v==0{goto D
}
H=f
I=v
goto g
w:H=f+1
I=F
goto g
x:base.MemoryCopy(m,g,b+96,i)
goto y
z:ah=int32(*(*uint8)(unsafe.Add(a,_consts[185])))
*_u8(a,uint32(o)+2)=uint8(ah)
ai=int32(*(*uint16)(unsafe.Add(a,_consts[186])))
*_u16(a,uint32(o))=uint16(ai)
G=o+3
goto A
j:ak= *_i32(a,uint32(l1<<2)+uint32(_consts[184]))
w=ak
goto k
l:base.MemoryCopy(m,l0,w,x)
goto m
}
func Fn37032(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var b,ap,Q,R,aq,f,g,d,o,C,c,w,p,h,q,S int32
var T,U,x,V,W,ar,X,Y,Z,aa,y,D,as,E,F,G int32
var i,r,j,s,t,e,ab,H,ac,ad,I,ae,af,z,ag,u int32
var J,K,ah,at,ai,L,aj,k,ak,A,al,am,au,an,ao,B int32
var N,O,l,n,v,P int32
_=ap
b=0
if l7&-7==1{goto j
}
Fn37036(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto k
}
base.Wasm_trap_unreachable()
for{}
a:if l6!=0{goto l
}
if l3==l{P=n
goto e
}
*(*int32)(unsafe.Add(a,_consts[43]))=28
P= -1
e:if l5!=0{goto m
}
n:return P
f:I= -1
if ab!=0{l=e
n=I
v=b
goto a
}
ae= -1
if ad&int32(int64(ae<<(uint(H)%32))^int64(ae))!=0{l=e
n=I
v=b
goto a
}
if l7&2!=0{k=e
goto c
}
af=int32(uint32(H)>>1)
if af==0{k=e
goto c
}
if uint32(l3)<uint32(e){goto o
}
z=l3
p:ag=68
if uint32(l3)<=uint32(e){goto q
}
u=e
J=af
r:K=int32(*_i8(a,uint32(l2+u)))
if K==61{goto s
}
if l4!=0{goto t
}
u:N=u
O=28
g: *(*int32)(unsafe.Add(a,_consts[43]))=O
l=N
n=I
v=b
goto a
v:f=b
g=b
d=b
o=b
C=b
h:c=int32(*_u8(a,uint32(l2+f)))
w=1
p= -1
h=8
q=255
S=c-65
T=int32(uint32(Q^c+w^p)>>(uint(h)%32))&63|int32(uint32(c^R+w^p)>>(uint(h)%32))&62|(c+185)&int32(uint32((c-123)&(c+65439^p))>>(uint(h)%32))&q|(c+4)&int32(uint32((c-58)&(c+65488^p))>>(uint(h)%32))&q|int32(uint32((c-91)&(S^p))>>(uint(h)%32))&S&q
U=int32(uint32((T-w)&(c^65470+w))>>(uint(h)%32))&q|T
if U==q{goto w
}
y=U+o<<6
if uint32(g)<2{goto x
}
D=g-2
if uint32(l1)<=uint32(d){goto y
}
as=int32(uint32(y)>>(uint(D)%32))
*_u8(a,uint32(l0+d))=uint8(as)
E=D
F=d+1
z:G=f+1
if uint32(G)<uint32(l3){goto A
}
i=f+1
r=0
j=E
s=F
t=y
b:if uint32(j)<=4{e=i
ab=r
H=j
ac=s
ad=t
goto f
}
l=i
n= -1
v=b
goto a
j:if l3==0{goto B
}
ap=base.B2i32(uint32(l7)<4)
if uint32(l7)<4{goto C
}
Q=16288
D:if uint32(l7)<4{goto E
}
R=16338
F:goto v
B:e=b
ab=b
H=b
ac=b
ad=b
goto f
C:Q=16336
goto D
E:R=16340
goto F
k:return 0
w:x=0
if l4==x{goto G
}
V=base.I32_extend8_s(c)
W=Fn37989(m,l4,V)
a=m.M
ar=int32(*_u8(a,uint32(W)))
if ar==V&255{goto H
}
X=0
I:if X==0{i=f
r=x
j=g
s=d
t=o
goto b
}
Y=f+1
if uint32(Y)<uint32(l3){f=Y
goto h
}
Z=C+1
if uint32(Z)<uint32(l3){goto J
}
aa=Z
K:i=aa
r=x
j=g
s=d
t=o
goto b
G:i=C
r=x
j=g
s=d
t=o
goto b
H:X=W
goto I
J:aa=l3
goto K
x:E=g+6
F=d
goto z
y: *(*int32)(unsafe.Add(a,_consts[43]))=68
i=f
r=1
j=D
s=d
t=y
goto b
A:f=G
g=E
d=F
o=y
C=G
goto h
c:ak=0
if l4==ak{B=k
goto d
}
if uint32(l3)<=uint32(k){B=k
goto d
}
A=k
L:al=int32(*_i8(a,uint32(l2+A)))
am=Fn37989(m,l4,al)
a=m.M
au=int32(*_u8(a,uint32(am)))
if au==al&255{goto M
}
an=0
N:if an==0{B=A
goto d
}
ao=A+1
if l3!=ao{A=ao
goto L
}
B=l3
d:l=B
n=ak
v=ac
goto a
o:z=e
goto p
q:N=z
O=ag
goto g
O:k=u+1
goto c
P:N=z
O=ag
goto g
i:if L==0{goto O
}
aj=u+1
if z!=aj{u=aj
J=L
goto r
}
goto P
s:L=J-1
goto i
t:ah=Fn37989(m,l4,K)
a=m.M
at=int32(*_u8(a,uint32(ah)))
if at==K&255{goto Q
}
ai=0
R:if ai!=0{L=J
goto i
}
goto u
Q:ai=ah
goto R
M:an=am
goto N
l: *_i32(a,uint32(l6))=l2+l
P=n
goto e
m: *_i32(a,uint32(l5))=v
goto n
}
func Fn37123(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var av,p,T,y,aw,ax,ay,U,az,d,aA,q,aB,z,A,V int32
var aC,W,e,X,Y,aD,r,s,f,aE,g,aF,t,aG,B,C int32
var Z,aH,aa,h,i,ab,D,E,F,ac,aI,ad,j,G,aJ,H int32
var ae,k,af,ag,ah,ai,c,aK,I,aL,aM,aN,J,aO,aj,aP int32
var ak,K,aQ,al,u,aR,am,aS,v,w,L,N,an,aT,ao,l int32
var aU,ap,aV,x,O,P,Q,aq,aW,ar,n,aX,aY,aZ,as,a0 int32
var R,S,at,a1,au,o,a2,b int32
av=m.G0
p=av-16
m.G0=p
T= *_i32(a,uint32(l2))
switch T-1{case 0:goto k
case 1:goto l
case 2:goto m
default:case 5:goto n
case 6:goto o
case 7:goto p
case 8:goto q
case 9:goto r
case 10:goto s
case 11:goto t
case 12:goto u
}
*_i32(a,uint32(p))=T
Fn37099(m,l0,0,l1,9770823,p)
a=m.M
a0=m.ExcPending
if a0!=0{goto j
}
b= -1
a:m.G0=p+16
return b
v:a2=int32(*_u8(a,uint32(as)+uint32(_consts[187])))
b=a2
goto a
b:b=1
goto a
w:if s==r{goto x
}
if s==0{goto y
}
if r==0{goto z
}
R=s
S=r
A:at=int32(*_u8(a,uint32(R)))
a1=int32(*_u8(a,uint32(S)))
if at!=a1{goto B
}
au=1
if at!=0{R=R+au
S=S+au
goto A
}
o=1
c:if o==0{b=0
goto a
}
goto b
u:aZ= *_i32(a,uint32(l1)+4)
as=aZ-1
if uint32(as)<8{goto v
}
b=0
goto a
t:aY= *_i32(a,uint32(l1)+4)
if uint32(aY-3)<2{goto b
}
b=0
goto a
s:aX= *_i32(a,uint32(l1)+4)
if aX==8{goto b
}
b=0
goto a
r:ap=0
aV= *_i32(a,uint32(l1)+4)
if aV!=7{b=ap
goto a
}
x= *_i32(a,uint32(l2)+4)
if x==0{goto b
}
O= *_i32(a,uint32(l1)+8)
if x==O{goto C
}
if x==0{goto D
}
if O==0{goto E
}
P=x
Q=O
F:aq=int32(*_u8(a,uint32(P)))
aW=int32(*_u8(a,uint32(Q)))
if aq!=aW{goto G
}
ar=1
if aq!=0{P=P+ar
Q=Q+ar
goto F
}
n=1
d:if n!=0{goto b
}
b=ap
goto a
q:aU= *_i32(a,uint32(l1)+4)
if aU==1{goto b
}
b=0
goto a
p:u=0
aR= *_i32(a,uint32(l1)+4)
if aR!=1{b=u
goto a
}
am= *_i32(a,uint32(l1)+36)
if am==0{goto H
}
v= *_i32(a,uint32(am)+8)
if v==0{goto b
}
w= *_i32(a,uint32(l2)+4)
if w==0{b=u
goto a
}
if w==v{goto I
}
if w==0{goto J
}
if v==0{goto K
}
L=w
N=v
L:an=int32(*_u8(a,uint32(L)))
aT=int32(*_u8(a,uint32(N)))
if an!=aT{goto M
}
ao=1
if an!=0{L=L+ao
N=N+ao
goto L
}
l=1
e:if l!=0{goto b
}
b=u
goto a
o:I=0
aL= *_i32(a,uint32(l2)+4)
aM= *_i32(a,uint32(l2)+12)
aN= *_i32(a,uint32(l2)+8)
J=Fn37155(m,l0,aL,aM,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto j
}
if J==0{b=I
goto a
}
aj= *_i32(a,uint32(J))
if aj<=0{b=I
goto a
}
aP= *_i32(a,uint32(J)+8)
ak=aj
K=aP
N:aQ= *_i32(a,uint32(K))
if aQ==l1{goto b
}
al=ak-1
if al!=0{ak=al
K=K+4
goto N
}
b=I
goto a
n:G=0
aJ= *_i32(a,uint32(l1)+4)
if aJ!=1{b=G
goto a
}
H= *_i32(a,uint32(l1)+32)
ae= *_i32(a,uint32(l2)+4)
k=0
if H==k{c=k
goto f
}
if ae==0{c=k
goto f
}
af= *_i32(a,uint32(H)+64)
if af==0{c=k
goto f
}
ag=Fn15177(m,af,ae)
a=m.M
if ag==0{c=k
goto f
}
ah= *_i32(a,uint32(ag)+8)
if ah!=0{goto O
}
ai=H
P:c=ai
f:if c==0{b=G
goto a
}
aK= *_i32(a,uint32(c)+20)
if aK==l1{goto b
}
b=G
goto a
m:f=0
aE= *_i32(a,uint32(l1)+4)
if aE!=2{b=f
goto a
}
g= *_i32(a,uint32(l2)+4)
if g!=0{goto Q
}
R:i= *_i32(a,uint32(l2)+8)
ab= *_i32(a,uint32(l1)+36)
if ab==0{goto S
}
if i==0{goto b
}
D= *_i32(a,uint32(ab)+8)
if i==D{goto T
}
if i==0{goto U
}
if D==0{goto V
}
E=i
F=D
W:ac=int32(*_u8(a,uint32(E)))
aI=int32(*_u8(a,uint32(F)))
if ac!=aI{goto X
}
ad=1
if ac!=0{E=E+ad
F=F+ad
goto W
}
j=1
g:if j!=0{goto b
}
b=f
goto a
l:U=1
az= *_i32(a,uint32(l1)+4)
if az!=U{goto Y
}
d= *_i32(a,uint32(l2)+4)
if d==0{b=U
goto a
}
aA=int32(*_u8(a,uint32(d)))
q= *_i32(a,uint32(l1)+8)
aB=int32(*_u8(a,uint32(q)))
if aA!=aB{goto Z
}
if d==q{goto aa
}
if d==0{goto ab
}
if q==0{goto ac
}
z=d
A=q
ad:V=int32(*_u8(a,uint32(z)))
aC=int32(*_u8(a,uint32(A)))
if V!=aC{goto ae
}
W=1
if V!=0{z=z+W
A=A+W
goto ad
}
e=1
h:if e==0{goto af
}
X= *_i32(a,uint32(l1)+36)
if X==0{goto ag
}
r= *_i32(a,uint32(X)+8)
if r==0{goto b
}
s= *_i32(a,uint32(l2)+8)
if s!=0{goto w
}
b=0
goto a
k:y=1
aw= *_i32(a,uint32(l1)+4)
switch aw-y{case 0:goto ah
default:case 8,12:b=y
goto a
}
ai:b=0
goto a
ah:ax= *_i32(a,uint32(l1)+8)
ay=int32(*_u8(a,uint32(ax)))
if ay==32{b=y
goto a
}
goto ai
Y:b=0
goto a
Z:b=0
goto a
aa:e=1
goto h
ab:e=0
goto h
ac:e=0
goto h
ae:e=0
goto h
af:b=0
goto a
ag:Y=0
aD= *_i32(a,uint32(l2)+8)
if aD==Y{goto b
}
b=Y
goto a
Q:aF=int32(*_u8(a,uint32(g)))
t= *_i32(a,uint32(l1)+8)
aG=int32(*_u8(a,uint32(t)))
if aF!=aG{b=f
goto a
}
if g==t{goto aj
}
if g==0{goto ak
}
if t==0{goto al
}
B=g
C=t
am:Z=int32(*_u8(a,uint32(B)))
aH=int32(*_u8(a,uint32(C)))
if Z!=aH{goto an
}
aa=1
if Z!=0{B=B+aa
C=C+aa
goto am
}
h=1
i:if h==0{b=f
goto a
}
goto R
aj:h=1
goto i
ak:h=0
goto i
al:h=0
goto i
an:h=0
goto i
S:if i==0{goto b
}
b=f
goto a
T:j=1
goto g
U:j=0
goto g
V:j=0
goto g
X:j=0
goto g
O:ai=ah
goto P
j:return 0
H:aS= *_i32(a,uint32(l2)+4)
if aS==0{goto b
}
b=u
goto a
I:l=1
goto e
J:l=0
goto e
K:l=0
goto e
M:l=0
goto e
C:n=1
goto d
D:n=0
goto d
E:n=0
goto d
G:n=0
goto d
x:o=1
goto c
y:o=0
goto c
z:o=0
goto c
B:o=0
goto c
}
func Fn37563(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,I,aC,j,y,aD,J,aE,k,z,aF,aG,b,aH,aI,e int32
var aJ,aK,K,L,aL,aM,N,O,aN,f,P,A,l,B,Q,R int32
var C,S,g,D,n,o,p,q,T,U,h,V,c,W,X,Y int32
var i,Z,E,r,aO,aP,aa,ab,d,aQ,aR,F,ac,ad,ae,af int32
var ag,s,t,ah,ai,aj,ak,al,u,v,am,aS,aT,aU,an,ao int32
var aV,ap,aW,aq,aX,aY,G,aZ,a0,w,ar,as,at,au,av,a1 int32
var a2,a3,x,aw,ax,ay,az,aA,a4,a5,aB int32
H=l1
e:I= *_i32(a,uint32(l0)+72)
aC= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(l0)+20)
y=aC-j
if uint32(I)<=uint32(y){k=I
goto b
}
if 4<=uint32(y){goto f
}
g:J=1
*_i32(a,uint32(l0)+20)=j+J
aE= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aE+J
c:aB=H-1
if aB!=0{H=aB
goto e
}
return
b:z= *_i32(a,uint32(l0)+48)
aF= *_i32(a,uint32(l0)+64)
aG= *_i32(a,uint32(l0))
b=aG+j
aH=int32(*_u8(a,uint32(b)+2))
aI=int32(*_u8(a,uint32(b)))
e=2
aJ= *_i32(a,uint32(aI<<(uint(e)%32))+uint32(_consts[188]))
aK=int32(*_u8(a,uint32(b)+1))
K=aJ^aK
L=aH<<8^K
aL=int32(*_u8(a,uint32(b)+3))
aM= *_i32(a,uint32(aL<<(uint(e)%32))+uint32(_consts[188]))
N=z+aF&(L^aM<<5)<<(uint(e)%32)
O= *_i32(a,uint32(N)+uint32(_consts[189]))
aN= *_i32(a,uint32(l0)+16)
f=aN+j
*_i32(a,uint32(z+K&1023<<(uint(e)%32)))=f
*_i32(a,uint32(z+L&65535<<(uint(e)%32))+uint32(_consts[190]))=f
*_i32(a,uint32(N)+uint32(_consts[189]))=f
P= *_i32(a,uint32(l0)+52)
A= *_i32(a,uint32(l0)+56)
l=P+A<<3
B=l+4
Q= *_i32(a,uint32(l0)+68)
if Q==0{u=l
v=B
goto a
}
R=f-O
C= *_i32(a,uint32(l0)+60)
if uint32(C)<=uint32(R){u=l
v=B
goto a
}
S=0
g=R
D=O
n=l
o=B
p=S
q=S
T=Q
h:if uint32(A)<uint32(g){goto i
}
U=0
j:h=P+(A-g+U)<<3
V=b-g
if uint32(q)<uint32(p){goto k
}
c=p
l:W=int32(*_u8(a,uint32(V+c)))
X=int32(*_u8(a,uint32(c+b)))
if W!=X{goto m
}
Y=c+1
if uint32(Y)<uint32(k){goto n
}
i=Y
o:if c==i-1{d=i
goto d
}
Z=0
E=c^ -1
r=c+(b+1)
p:aO=int32(*_u8(a,uint32(r+(Z-g))))
aP=int32(*_u8(a,uint32(r)))
if aO==aP{goto q
}
d=0-E
d:if d==k{goto r
}
aQ=int32(*_u8(a,uint32(d+b)))
aR=int32(*_u8(a,uint32(d+V)))
F=d
ac=aR
ad=aQ
s:ae=255
if uint32(ac&ae)<uint32(ad&ae){goto t
}
*_i32(a,uint32(o))=D
ag=h
s=n
t=h
ah=p
ai=F
u:aj=T-1
if aj==0{u=s
v=t
goto a
}
ak= *_i32(a,uint32(ag))
al=f-ak
if uint32(al)<uint32(C){g=al
D=ak
n=s
o=t
p=ah
q=ai
T=aj
goto h
}
u=s
v=t
a:am=0
*_i32(a,uint32(v))=am
*_i32(a,uint32(u))=am
v:aU= *_i32(a,uint32(l0)+20)
an=1
ao=aU+an
*_i32(a,uint32(l0)+20)=ao
aV= *_i32(a,uint32(l0)+56)
ap=aV+an
aW= *_i32(a,uint32(l0)+60)
if ap!=aW{goto w
}
aq=0
x: *_i32(a,uint32(l0)+56)=aq
aX= *_i32(a,uint32(l0)+16)
if aX+ao!= -1{goto c
}
aY= *_i32(a,uint32(l0)+60)
G=aY^ -1
aZ= *_i32(a,uint32(l0)+84)
if aZ!=0{goto y
}
z:a2= *_i32(a,uint32(l0)+88)
if a2!=0{goto A
}
B:a5= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=a5-G
goto c
f:aD= *_i32(a,uint32(l0)+80)
if aD!=1{k=y
goto b
}
goto g
r:aS= *_i32(a,uint32(h))
*_i32(a,uint32(n))=aS
aT= *_i32(a,uint32(h)+4)
*_i32(a,uint32(o))=aT
goto v
i:U=C
goto j
k:c=q
goto l
m:F=c
ac=W
ad=X
goto s
n:i=k
goto o
q:aa=1
ab=E-aa
if ab!=Z-i{E=ab
r=r+aa
goto p
}
d=i
goto d
t: *_i32(a,uint32(n))=D
af=h+4
ag=af
s=af
t=o
ah=F
ai=q
goto u
w:aq=ap
goto x
y:a0= *_i32(a,uint32(l0)+48)
w=a0
ar=0
C:as= *_i32(a,uint32(w))
at=as-G
if uint32(at)<=uint32(as){goto D
}
au=0
E: *_i32(a,uint32(w))=au
av=ar+1
a1= *_i32(a,uint32(l0)+84)
if uint32(av)<uint32(a1){w=w+4
ar=av
goto C
}
goto z
D:au=at
goto E
A:a3= *_i32(a,uint32(l0)+52)
x=a3
aw=0
F:ax= *_i32(a,uint32(x))
ay=ax-G
if uint32(ay)<=uint32(ax){goto G
}
az=0
H: *_i32(a,uint32(x))=az
aA=aw+1
a4= *_i32(a,uint32(l0)+88)
if uint32(aA)<uint32(a4){x=x+4
aw=aA
goto F
}
goto B
G:az=ay
goto H
}
func Fn37640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var ah,ai,aj,B,n,C,o,D,b,c,E,F,G,p,H,e int32
var g,h,ak,I,J,K,al,q,L,am,N,an,O,r,s,i int32
var t,P,ao,Q,ap,R,S,j,aq,ar,as,u,d,T,U,v int32
var V,w,f,k,at,x,W,au,X,Y,av,Z,aa,aw,ab,y int32
var z,ac,l,ad,ax,ae,af,ay,ag,A,az int32
ah=m.G0
ai=m.G4
if ah-ai<65536{goto b
}
aj=m.G0
m.G0=aj-32
B= *_i32(a,uint32(l0)+20)
if B==0{goto c
}
j= *_i32(a,uint32(l6))
aq= *_i32(a,uint32(l0))
ar=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,aq,l1,l2,l3,l4,l5,l6,l7,l8)
a=m.M
as=m.ExcPending
if as!=0{goto d
}
u= *_i32(a,uint32(l6))
if u!=j{goto e
}
f:A=ar
a:az=m.G0
m.G0=az+32
return A
b:base.Wasm_trap_unreachable()
for{}
c:n= *_i32(a,uint32(l3))
C=l4-n
o= *_i32(a,uint32(l6))
D=l7-o
if uint32(C)<uint32(D){goto g
}
b=D
h:if b!=0{goto i
}
j: *_i32(a,uint32(l6))=b+o
S=b+n
*_i32(a,uint32(l3))=S
if l8==0{goto k
}
A=base.B2i32(l4==S)
goto a
g:b=C
goto h
i:c=l0+53
E=l5+o
F=l2+n
G=int32(*_u8(a,uint32(l0)+52))
p= *_i32(a,uint32(l0)+48)
H=0
if b!=1{goto l
}
i=G
t=H
m:P=255
ao=int32(*_u8(a,uint32(c+(i+p)&P)))
Q=int32(*_u8(a,uint32(t+F)))
*_u8(a,uint32(c+i&P))=uint8(Q)
ap=Q-ao
*_u8(a,uint32(t+E))=uint8(ap)
R=i-1
n: *_u8(a,uint32(l0)+52)=uint8(R)
goto j
l:e=G
g=H
o:h=255
ak=int32(*_u8(a,uint32(c+(e+p)&h)))
I=g+F
J=int32(*_u8(a,uint32(I)))
*_u8(a,uint32(c+e&h))=uint8(J)
K=g+E
al=J-ak
*_u8(a,uint32(K))=uint8(al)
q=1
L=e-q
am=int32(*_u8(a,uint32(c+(p+L)&h)))
N=int32(*_u8(a,uint32(I+q)))
*_u8(a,uint32(c+L&h))=uint8(N)
an=N-am
*_u8(a,uint32(K+q))=uint8(an)
O=2
r=e-O
s=g+O
if b&-2!=s{e=r
g=s
goto o
}
if b&1==0{R=r
goto n
}
i=r
t=s
goto m
k:A=0
goto a
d:return 0
e:d=l0+53
T=l5+j
U=int32(*_u8(a,uint32(l0)+52))
v= *_i32(a,uint32(l0)+48)
if j+1!=u{goto p
}
ac=0
l=U
q:ad=255
ax=int32(*_u8(a,uint32(d+(v+l)&ad)))
ae=ac+T
af=int32(*_u8(a,uint32(ae)))
*_u8(a,uint32(d+l&ad))=uint8(af)
ay=af-ax
*_u8(a,uint32(ae))=uint8(ay)
ag=l-1
r: *_u8(a,uint32(l0)+52)=uint8(ag)
goto f
p:V=u-j
w=0
f=U
s:k=255
at=int32(*_u8(a,uint32(d+(v+f)&k)))
x=w+T
W=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(d+f&k))=uint8(W)
au=W-at
*_u8(a,uint32(x))=uint8(au)
X=1
Y=f-X
av=int32(*_u8(a,uint32(d+(v+Y)&k)))
Z=x+X
aa=int32(*_u8(a,uint32(Z)))
*_u8(a,uint32(d+Y&k))=uint8(aa)
aw=aa-av
*_u8(a,uint32(Z))=uint8(aw)
ab=2
y=f-ab
z=w+ab
if V&-2!=z{w=z
f=y
goto s
}
if V&1==0{ag=y
goto r
}
ac=z
l=y
goto q
}
func Fn37676(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var p,R,S,T,c,U,q,f,d,h,r,s,i,t,u,v int32
var j,e,k,w,x,V,W,g,X,y,z,A,B,C,D,E int32
var F,G,l,n,H,I,J,K,Y,Z,L,N,aa,ab,ac,ad int32
var ae,af,b int32
var ag,ah,ai,o,aj,O,P,ak,Q int64
p=0
R=m.G0
S=m.G4
if R-S<65536{goto i
}
T=m.G0
c=T-32
m.G0=c
U= *_i32(a,uint32(l6))
if uint32(l7)<=uint32(U){goto j
}
q= *_i32(a,uint32(l0)+48)
if q!=4{goto k
}
l:ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(l0)+20)
ae=m.T0[ad].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,ac,l1,l2,l3,l4,l5,l6,l7,l8)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
b=ae
a:m.G0=c+32
return b
i:base.Wasm_trap_unreachable()
for{}
j:b=p
goto a
k:f= *_i32(a,uint32(l3))
if uint32(l4)<=uint32(f){goto m
}
d=l0+88
switch q{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
default:b=11
goto a
}
m:b=p
goto a
d:ak= *_i64(a,uint32(l0)+72)
if uint64(ak)<uint64(P){goto r
}
L=c+16
Q=0
*_i64(a,uint32(L))=Q
*_i64(a,uint32(L)+8)=Q
*_i32(a,uint32(c)+12)=d
*_i32(a,uint32(c)+8)=23747
*_i64(a,uint32(c))=4611686018427387906
N=Fn37544(m,l0,l1,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if N!=0{goto s
}
*_i32(a,uint32(l0)+48)=4
goto l
e:l=G
n=F
f:if l==0{goto t
}
I=1
*_i32(a,uint32(l3))=n+I
J= *_i32(a,uint32(l0)+56)
K=J+I
*_i32(a,uint32(l0)+56)=K
ah= *_i64(a,uint32(l0)+64)
ai=int64(*_u8(a,uint32(l2+n)))
o=ah|ai<<(uint(base.I64_extend_i32_u(J<<3))%64)
*_i64(a,uint32(l0)+64)=o
if 8<=uint32(K){goto u
}
l=0
goto f
g:j=v
e=f
h:if j==0{goto v
}
w= *_i32(a,uint32(l0)+56)
x=w+1
*_i32(a,uint32(l0)+56)=x
V= *_i32(a,uint32(l0)+88)
W=int32(*_u8(a,uint32(l2+e)))
g=int32(int64(V)|int64(W<<(uint(w<<3)%32)))
*_i32(a,uint32(l0)+88)=g
if x==4{goto w
}
j=0
goto h
x: *_i32(a,uint32(l0)+48)=1
v=0
goto g
p:F=f
G=1
goto e
o:v=1
goto g
n:h=int32(*_u8(a,uint32(l2+f)))
if uint32(h)<=224{goto y
}
u=1
z:if u==0{goto x
}
b=7
goto a
q:ag= *_i64(a,uint32(l0)+80)
P=ag
goto d
y:r=base.I32_div_u_s(h,int32(45))
*_i32(a,uint32(d)+20)=r
s=(r*-45+h)&255
i=base.I32_div_u_s(s,int32(9))
*_i32(a,uint32(d)+16)=i
t=i*-9+s
*_i32(a,uint32(d)+12)=t
u=base.B2i32(4<uint32(i+t))
goto z
A: *_i32(a,uint32(l0)+48)=2
E=0
*_i32(a,uint32(l0)+56)=E
*_i32(a,uint32(l3))=e+1
F=e
G=E
goto e
c:goto A
B:j=1
e=k
goto h
v:k=e+1
*_i32(a,uint32(l3))=k
if uint32(k)<uint32(l4){goto B
}
b=0
goto a
w:X=int32(*_u8(a,uint32(l0)+52))
if X!=1{goto c
}
if g== -1{goto c
}
y=1
z=g-y
A=int32(uint32(z)>>2)|z
B=int32(uint32(A)>>3)|A
C=int32(uint32(B)>>4)|B
D=int32(uint32(C)>>8)|C
if int32(uint32(D)>>16)|D+y==g{goto c
}
b=7
goto a
C:l=1
n=H
goto f
t:H= *_i32(a,uint32(l3))
if uint32(H)<uint32(l4){goto C
}
b=0
goto a
u:Y=int32(*_u8(a,uint32(l0)+52))
if Y!=1{goto D
}
if!(18446743798831644671<=uint64(o-274877906944)){b=7
goto a
}
D: *_i64(a,uint32(l0)+132)=o
*_i32(a,uint32(l0)+128)=1
Z= *_i32(a,uint32(d))
aj=Fn37664(m,Z)
a=m.M
*_i32(a,uint32(l0)+56)=0
*_i32(a,uint32(l0)+48)=3
O=aj+28352+32768
*_i64(a,uint32(l0)+80)=O
P=O
goto d
r:b=6
goto a
b:return 0
s:Fn37545(m,l0,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
b=N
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
