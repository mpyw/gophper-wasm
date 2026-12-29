//go:build !arm64 && !amd64

package p198
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p197"
"unsafe"
)
func Fn651(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var D,E,F,G,e,q,H,b,i,I,J,K,L,N,O,P int32
var Q,r,R,S,T,s,j,t,U,V,W,k,X,l,u,v int32
var Y,h,Z,aa,n,ab,c,o,ac,ad,ae,af,ag,ah,ai,aj int32
var w,ak,al,am,an,p,d,ao,x,ap,aq,y,z,ar,as,at int32
var au,f,av,aw,ax,A,ay,az,B,aA,g,C,aB int32
D=m.G0
E=m.G4
if D-E<65536{goto i
}
F=m.G0
m.G0=F-32
G=int32(*_u8(a,uint32(l0)))
e=l0
q=G
j:H=int32(*_u8(a,uint32(q)+uint32(_consts[0])))
b=e+H
b:i=int32(*_u8(a,uint32(b)))
switch i-4{case 0,1,165,166:default:case 114,141,142,143,144,145,146:goto k
case 115:goto l
case 124,125,126,128:case 135,140:goto m
case 150,152,154,156,158:goto n
case 163:goto o
}
f:s=int32(*_u8(a,uint32(b)))
if s==139{goto p
}
p=s
d=b
q:switch p&255-85{case 0,1,9:goto r
default:case 42,46:goto s
case 48:goto t
case 50,51,55,56:goto u
case 52,53,57,58:goto v
}
if uint32((p-29)&255)<254{goto a
}
c:A=120
ay=int32(*_u8(a,uint32(e)+2))
az=int32(*_u8(a,uint32(e)+1))
B=ay+(e+az<<8)
aA=int32(*_u8(a,uint32(B)))
if aA==A{e=B
q=A
goto j
}
C=1
w:aB=m.G0
m.G0=aB+32
return C
i:base.Wasm_trap_unreachable()
for{}
d:C=g
goto w
a:g=0
goto d
n:S=int32(*_u8(a,uint32(i)+uint32(_consts[0])))
T=int32(*_u8(a,uint32(b)+1))
b=S+(b+T)
goto b
m:O=int32(*_u8(a,uint32(b)+3))
if O!=149{goto f
}
P=int32(*_u8(a,uint32(b)+2))
Q=int32(*_u8(a,uint32(b)+1))
r=P+(b+Q<<8)
R=int32(*_u8(a,uint32(r)))
if R!=121{goto f
}
b=r+3
goto b
o:L=int32(*_u8(a,uint32(b)+3))
N=int32(*_u8(a,uint32(b)+2))
b=L+(b+N<<8)+4
goto b
l:J=int32(*_u8(a,uint32(b)+6))
K=int32(*_u8(a,uint32(b)+5))
b=J+(b+K<<8)
goto b
k:I=int32(*_u8(a,uint32(i)+uint32(_consts[0])))
b=b+I
goto b
p:j=b+3
t=int32(*_u8(a,uint32(b)+3))
switch t-118{case 0:goto x
case 1:goto y
default:l=j
u=t
}
z:v=(u+111)&255
if base.B2i32(uint32(v)<19)&(int32(base.Ui32(int32(262207))>>(uint(v)%32))&1)!=0{goto a
}
Y=Fn651(m,l,l1,l2,l3,1)
a=m.M
if Y==0{goto a
}
h=l
A:Z=int32(*_u8(a,uint32(h)+2))
aa=int32(*_u8(a,uint32(h)+1))
n=Z+(h+aa<<8)
ab=int32(*_u8(a,uint32(n)))
if ab==120{h=n
goto A
}
c=n+3
e:o=int32(*_u8(a,uint32(c)))
switch o-4{case 0,1,165,166:default:case 114,141,142,143,144,145,146:goto B
case 115:goto C
case 124,125,126,128:case 135,140:goto D
case 150,152,154,156,158:goto E
case 163:goto F
}
g:an=int32(*_u8(a,uint32(c)))
p=an
d=c
goto q
h:X=int32(*_u8(a,uint32(k)))
l=k
u=X
goto z
y:V=int32(*_u8(a,uint32(b)+9))
W=int32(*_u8(a,uint32(b)+8))
k=V+(j+W<<8)
goto h
x:U=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
k=j+U
goto h
E:al=int32(*_u8(a,uint32(o)+uint32(_consts[0])))
am=int32(*_u8(a,uint32(c)+1))
c=al+(c+am)
goto e
D:ah=int32(*_u8(a,uint32(c)+3))
if ah!=149{goto g
}
ai=int32(*_u8(a,uint32(c)+2))
aj=int32(*_u8(a,uint32(c)+1))
w=ai+(c+aj<<8)
ak=int32(*_u8(a,uint32(w)))
if ak!=121{goto g
}
c=w+3
goto e
F:af=int32(*_u8(a,uint32(c)+3))
ag=int32(*_u8(a,uint32(c)+2))
c=af+(c+ag<<8)+4
goto e
C:ad=int32(*_u8(a,uint32(c)+6))
ae=int32(*_u8(a,uint32(c)+5))
c=ad+(c+ae<<8)
goto e
B:ac=int32(*_u8(a,uint32(o)+uint32(_consts[0])))
c=c+ac
goto e
r:au=int32(*_u8(a,uint32(d)+1))
if au!=12{goto a
}
f=0
if f<l3{g=f
goto d
}
av= *_i32(a,uint32(l2)+136)
if av&l1!=0{g=f
goto d
}
aw= *_i32(a,uint32(l2)+176)
if aw|l4!=0{g=f
goto d
}
ax=int32(*_u8(a,uint32(l2)+105))
if ax&128==0{goto c
}
g=f
goto d
t:at=Fn651(m,d,l1,l2,l3+1,l4)
a=m.M
if at!=0{goto c
}
goto a
s:as=Fn651(m,d,l1,l2,l3,1)
a=m.M
if as!=0{goto c
}
goto a
v:x=1
ap=int32(*_u8(a,uint32(d)+4))
aq=int32(*_u8(a,uint32(d)+3))
y=ap|aq<<8
if 32<=uint32(y){goto G
}
z=x<<(uint(y)%32)
H:ar=Fn651(m,d,z|l1,l2,l3,l4)
a=m.M
if ar!=0{goto c
}
goto a
u:ao=Fn651(m,d,l1,l2,l3,l4)
a=m.M
if ao!=0{goto c
}
goto a
G:z=x
goto H
}
func Fn759(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,q,r int64
var s,b,e,t,u,v,w,x,y,j,z,A,B,C,c,D int32
var E,F,G,H,k,I,J,f,K,L,N,l,O,n,o,g int32
var P,h,Q,p,R,S,T int32
d=0
s=m.G0
b=s-128
m.G0=b
*_i64(a,uint32(b)+112)=d
*_i64(a,uint32(b)+104)=d
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i32(a,uint32(b)+64)=0
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)= -1
*_i64(a,uint32(b)+32)=d
e= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+32
*_i32(a,uint32(b)+12)=b+40
*_i32(a,uint32(b)+8)=b+48
*_i32(a,uint32(b)+4)=b+72
*_i32(a,uint32(b))=b+124
u=Fn11538(m,t,8792731,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto c
}
x=int32(*_u8(a,uint32(e-72)))
if x==0{goto d
}
A= *_i32(a,uint32(b)+124)
B= *_i32(a,uint32(A)+16)
if B==0{goto e
}
c=Fn11470(m,1,76)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c)+72)=e-36
E= *_i32(a,uint32(e-68))
F= *_i32(a,uint32(b)+124)
G= *_i32(a,uint32(b)+40)
H= *_i32(a,uint32(b)+32)
k=0
I=Fn23090(m,E,F+20,G,H|1,c,364,k,k)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto f
}
Fn11415(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn11603(m,b+48)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+128
return
a:return
c:Fn11603(m,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
d:Fn11603(m,b+48)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
Fn13876(m,j,9048417,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
e:Fn11603(m,b+48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:f= *_i32(a,uint32(b)+124)
K=int32(*_u8(a,uint32(f)+4))
if K&64==0{goto g
}
h: *_i32(a,uint32(c)+4)=f
i= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+12)=i
q= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c)+20)=q
N= *_i32(a,uint32(b)+64)
*_i32(a,uint32(c)+28)=N
if base.I32_wrap_i64(i)==28090144{goto i
}
j:g= *_i32(a,uint32(c)+24)
if g!=0{goto k
}
l:h= *_i32(a,uint32(c)+28)
if h!=0{goto m
}
n:p=e+ -64
R= *_i32(a,uint32(p))
*_i32(a,uint32(p))=c
r= *_i64(a,uint32(b)+40)
*_u32(a,uint32(c)+8)=uint32(r)
*_i32(a,uint32(c))=R
*_i32(a,uint32(l1)+8)=3
goto b
g:L= *_i32(a,uint32(f))
*_i32(a,uint32(f))=L+1
goto h
i:l=Fn11446(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n=c+12
o= *_i32(a,uint32(n))
base.MemoryCopy(m,l,o,int32(156))
*_i32(a,uint32(o)+8)=0
*_i32(a,uint32(n))=l
goto j
k:P= *_i32(a,uint32(g))
*_i32(a,uint32(g))=P+1
goto l
m:Q= *_i32(a,uint32(h))
*_i32(a,uint32(h))=Q+1
goto n
}
func Fn815(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,A,B,C,D,E,l,F,G,H,I,J,K,L,n,b int32
var o,p,N,c,O,P,Q,q,R,e,r,S,T,U,f,V int32
var g,s,W,X,t,Y,Z,aa,u,v,w,x,y,ab,ac,ad int32
var ae,d,z,af,ag,h,ah,ai,aj,ak,i,al,am,an,j,ao int32
var ap int32
_,_,_,_,_=F,P,ad,am,ao
k= *_i32(a,uint32(l1))
if k&1!=0{goto d
}
l=k
e:if l&2!=0{goto f
}
b= *_i32(a,uint32(l1)+12)
if b!=0{goto g
}
g=23
h: *_i32(a,uint32(l1)+24)=g
s=Fn11462(m,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=X|1
*_i32(a,uint32(l1)+20)=s
t=0
*_i32(a,uint32(l1)+28)=t
Y= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+16)=Y
*_i32(a,uint32(l0)+12)=s
Z= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+4)=Z
aa= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0))=aa
u=4
v= *_i32(a,uint32(l1))
if v&u!=0{goto i
}
w=2
j:x=v&8
if x!=0{goto k
}
y=w
l:ab=Fn14998(m,l0,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
switch ab{case 0:goto m
case 1:goto c
default:}
ao=Fn14995(m,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
return-1
b:return j
d:A= *(*int32)(unsafe.Add(a,_consts[2]))
B= *(*int32)(unsafe.Add(a,_consts[3]))
C=Fn14994(m,l0,A,8,B,9,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto n
}
E= *_i32(a,uint32(l1))
l=E
goto e
a:return 0
n:return-1
f:F=Fn14995(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u8(a,uint32(l1)))
if H&8!=0{j=0
goto b
}
I= *(*int32)(unsafe.Add(a,_consts[2]))
J= *(*int32)(unsafe.Add(a,_consts[3]))
K=Fn14994(m,l0,I,8,J,9,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{n=0
*_i32(a,uint32(l0)+76)=n
return n
}
return-1
g:o= *_i32(a,uint32(l0)+68)
p= *_i32(a,uint32(l0)+80)
if uint32(p)<uint32(b){goto o
}
e=b
r=o
p:if e!=0{goto q
}
r:U= *_i32(a,uint32(l0)+80)
f= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+80)=U-f
V= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=f+V
g=base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(f),float64(1.015)))+23
goto h
o:N= *_i32(a,uint32(l0)+76)
c=Fn11463(m,o,N+(b+p))
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l0)+72)=c
if c!=0{*_i32(a,uint32(l0)+68)=c
q= *_i32(a,uint32(l1)+12)
R= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l0)+80)=q+R
e=q
r=c
goto p
}
P=Fn14995(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return-1
q:S= *_i32(a,uint32(l0)+76)
T= *_i32(a,uint32(l1)+4)
base.MemoryCopy(m,r+S,T,e)
goto r
c:d= *_i32(a,uint32(l0)+4)
if d!=0{goto s
}
h=t
t:ah= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=h
ai= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l0)+80)=ai+(ah-h)
aj= *_i32(a,uint32(l1)+24)
ak= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+28)=aj-ak
i=0
al=int32(*_u8(a,uint32(l1)))
if al&8==i{j=i
goto b
}
am=Fn14995(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
j=i
goto b
m:if x==0{goto c
}
ad=Fn14995(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return-1
i:w=3
goto j
k:y=u
goto l
s:if d!=0{goto u
}
v:ag= *_i32(a,uint32(l0)+4)
h=ag
goto t
u:z= *_i32(a,uint32(l0)+68)
af= *_i32(a,uint32(l0)+76)
base.MemoryCopy(m,z,z+af-d,d)
goto v
}
func Fn994(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,I,b,k,J,d,K,L,l,n,N,e,f,O,P,o int32
var p,Q,g,h,q,r,R,s,S,T,U,i,t,V,u,W int32
var X,Y,v,Z,w,aa,ab,ac,ad,ae,x,af,ag,ah,ai,aj int32
var ak,y,z,A,B,C,D,E,F,G,al int32
var H,am,j int64
c=0
I=m.G0
b=I-304
m.G0=b
*_i32(a,uint32(b)+292)=c
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+284)=c
k= *_i32(a,uint32(l0)+28)
if k&-2!=2{goto h
}
d=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto i
}
l=1
n=Fn11520(m,d,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if n==0{y=d
z=l
goto c
}
e=n
j:f=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==6{goto k
}
o=2
p=Fn11520(m,f,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if p==0{y=f
z=o
goto c
}
g=p
l:if k!=2{goto m
}
n:R= *(*int32)(unsafe.Add(a,_consts[4]))
i=R
o: *(*int32)(unsafe.Add(a,_consts[5]))=b+16
t=e+20
V= *_i32(a,uint32(e)+16)
u=0
W=Fn1060(m,b+292,t,t+V,u,u,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto p
}
v=g+20
Z= *_i32(a,uint32(g)+16)
w=0
aa=Fn1060(m,b+288,v,v+Z,w,w,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto q
}
ad= *_i32(a,uint32(b)+292)
ae= *_i32(a,uint32(b)+288)
x=Fn1030(m,ad,ae,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+284)=x
ag=Fn1051(m,x,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=ag
b:Fn1045(m,b+292)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn1045(m,b+288)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn1045(m,b+284)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[5]))=0
d:m.G0=b+304
return
e:Fn11503(m,G,F,0,E,D)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto d
h:Fn11502(m,2,3)
a=m.M
J=m.ExcPending
if J==0{D=c
E=0
F=c
G=1
goto e
}
a:return
f:D=A
E=B
F=C
G=9
goto e
c:A=y
B=4
C=z
goto f
i:L= *_i32(a,uint32(d))
e=L
goto j
k:P= *_i32(a,uint32(f))
g=P
goto l
g:if 2147483648<=uint64(j){goto r
}
i=base.I32_wrap_i64(j)
goto o
s:am= *_i64(a,uint32(b)+296)
j=am
goto g
t:H= *_i64(a,uint32(h))
*_i64(a,uint32(b)+296)=H
j=H
goto g
u:s=3
S=Fn11526(m,h,b+296,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto s
}
A=h
B=r
C=s
goto f
m:h=l0+80
q=int32(*_u8(a,uint32(l0)+88))
if q==4{goto t
}
r=1
if q!=r{goto u
}
*_i64(a,uint32(b)+296)=0
goto n
r: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9102204,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto d
p:Fn11511(m,1,9057686,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
q:Fn11511(m,2,9057686,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
goto b
}
func Fn995(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,I,b,k,J,d,K,L,l,n,N,e,f,O,P,o int32
var p,Q,g,h,q,r,R,s,S,T,U,i,t,V,u,W int32
var X,Y,v,Z,w,aa,ab,ac,ad,ae,x,af,ag,ah,ai,aj int32
var ak,y,z,A,B,C,D,E,F,G,al int32
var H,am,j int64
c=0
I=m.G0
b=I-304
m.G0=b
*_i32(a,uint32(b)+292)=c
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+284)=c
k= *_i32(a,uint32(l0)+28)
if k&-2!=2{goto h
}
d=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto i
}
l=1
n=Fn11520(m,d,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if n==0{y=d
z=l
goto c
}
e=n
j:f=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==6{goto k
}
o=2
p=Fn11520(m,f,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if p==0{y=f
z=o
goto c
}
g=p
l:if k!=2{goto m
}
n:R= *(*int32)(unsafe.Add(a,_consts[4]))
i=R
o: *(*int32)(unsafe.Add(a,_consts[5]))=b+16
t=e+20
V= *_i32(a,uint32(e)+16)
u=0
W=Fn1060(m,b+292,t,t+V,u,u,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto p
}
v=g+20
Z= *_i32(a,uint32(g)+16)
w=0
aa=Fn1060(m,b+288,v,v+Z,w,w,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto q
}
ad= *_i32(a,uint32(b)+292)
ae= *_i32(a,uint32(b)+288)
x=Fn1061(m,ad,ae,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+284)=x
ag=Fn1051(m,x,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=ag
b:Fn1045(m,b+292)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn1045(m,b+288)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn1045(m,b+284)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[5]))=0
d:m.G0=b+304
return
e:Fn11503(m,G,F,0,E,D)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto d
h:Fn11502(m,2,3)
a=m.M
J=m.ExcPending
if J==0{D=c
E=0
F=c
G=1
goto e
}
a:return
f:D=A
E=B
F=C
G=9
goto e
c:A=y
B=4
C=z
goto f
i:L= *_i32(a,uint32(d))
e=L
goto j
k:P= *_i32(a,uint32(f))
g=P
goto l
g:if 2147483648<=uint64(j){goto r
}
i=base.I32_wrap_i64(j)
goto o
s:am= *_i64(a,uint32(b)+296)
j=am
goto g
t:H= *_i64(a,uint32(h))
*_i64(a,uint32(b)+296)=H
j=H
goto g
u:s=3
S=Fn11526(m,h,b+296,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto s
}
A=h
B=r
C=s
goto f
m:h=l0+80
q=int32(*_u8(a,uint32(l0)+88))
if q==4{goto t
}
r=1
if q!=r{goto u
}
*_i64(a,uint32(b)+296)=0
goto n
r: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9102204,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto d
p:Fn11511(m,1,9057686,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
q:Fn11511(m,2,9057686,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
goto b
}
func Fn996(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,I,b,k,J,d,K,L,l,n,N,e,f,O,P,o int32
var p,Q,g,h,q,r,R,s,S,T,U,i,t,V,u,W int32
var X,Y,v,Z,w,aa,ab,ac,ad,ae,x,af,ag,ah,ai,aj int32
var ak,y,z,A,B,C,D,E,F,G,al int32
var H,am,j int64
c=0
I=m.G0
b=I-304
m.G0=b
*_i32(a,uint32(b)+292)=c
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+284)=c
k= *_i32(a,uint32(l0)+28)
if k&-2!=2{goto h
}
d=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto i
}
l=1
n=Fn11520(m,d,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if n==0{y=d
z=l
goto c
}
e=n
j:f=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==6{goto k
}
o=2
p=Fn11520(m,f,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if p==0{y=f
z=o
goto c
}
g=p
l:if k!=2{goto m
}
n:R= *(*int32)(unsafe.Add(a,_consts[4]))
i=R
o: *(*int32)(unsafe.Add(a,_consts[5]))=b+16
t=e+20
V= *_i32(a,uint32(e)+16)
u=0
W=Fn1060(m,b+292,t,t+V,u,u,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto p
}
v=g+20
Z= *_i32(a,uint32(g)+16)
w=0
aa=Fn1060(m,b+288,v,v+Z,w,w,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto q
}
ad= *_i32(a,uint32(b)+292)
ae= *_i32(a,uint32(b)+288)
x=Fn1054(m,ad,ae,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+284)=x
ag=Fn1051(m,x,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=ag
b:Fn1045(m,b+292)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn1045(m,b+288)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn1045(m,b+284)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[5]))=0
d:m.G0=b+304
return
e:Fn11503(m,G,F,0,E,D)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto d
h:Fn11502(m,2,3)
a=m.M
J=m.ExcPending
if J==0{D=c
E=0
F=c
G=1
goto e
}
a:return
f:D=A
E=B
F=C
G=9
goto e
c:A=y
B=4
C=z
goto f
i:L= *_i32(a,uint32(d))
e=L
goto j
k:P= *_i32(a,uint32(f))
g=P
goto l
g:if 2147483648<=uint64(j){goto r
}
i=base.I32_wrap_i64(j)
goto o
s:am= *_i64(a,uint32(b)+296)
j=am
goto g
t:H= *_i64(a,uint32(h))
*_i64(a,uint32(b)+296)=H
j=H
goto g
u:s=3
S=Fn11526(m,h,b+296,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto s
}
A=h
B=r
C=s
goto f
m:h=l0+80
q=int32(*_u8(a,uint32(l0)+88))
if q==4{goto t
}
r=1
if q!=r{goto u
}
*_i64(a,uint32(b)+296)=0
goto n
r: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9102204,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto d
p:Fn11511(m,1,9057686,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
q:Fn11511(m,2,9057686,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
goto b
}
func Fn1067(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,e,b,D,j,r,f,c,s,E,g,F,G,H,t,k int32
var u,v,l,n,I,o,w,J,K,x,y,L,N,O,h,P int32
var Q,R,z,p,S,d,T,i,A,q,B int32
C= *_i32(a,uint32(l0)+4)
e=0
h:b= *_i32(a,uint32(C))
D=m.G0
j=D-16
m.G0=j
r=l2-e
if r<0{goto i
}
f=r
j:c=j+12
if c!=0{goto k
}
l:if b==0{goto c
}
s=0
*_i32(a,uint32(b)+uint32(_consts[6]))=s
if l1==s{goto c
}
if 0<=f{goto m
}
c:if c!=0{goto n
}
o:if b==0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[6]))= -2
a:T= *_i32(a,uint32(j)+12)
m.G0=j+16
if T!=0{goto p
}
i=f
q:if i<0{goto r
}
q=e+i
if uint32(q)<uint32(l2){goto s
}
B=0
t:if B!=0{e=q
goto h
}
return q
i:f=2147483647
goto j
k: *_i32(a,uint32(c))=0
goto l
m:E=int32(*_u8(a,uint32(b)+uint32(_consts[7])))
if E==0{goto u
}
g= *_i32(a,uint32(b))
F= *_i32(a,uint32(g)+68)
if F<0{goto v
}
H=Fn37920(m,g)
a=m.M
t= *_i32(a,uint32(g))
if H==0{k=t
goto d
}
Fn37921(m,g)
a=m.M
k=t
d:if int32(uint32(k)>>5)&1!=0{goto w
}
if f==0{goto x
}
*_i32(a,uint32(b)+uint32(_consts[8]))=l1
*_i32(a,uint32(b)+uint32(_consts[9]))=f
u=b+4
v=b+5012
y: *_i32(a,uint32(b)+uint32(_consts[10]))=u
*_i32(a,uint32(b)+uint32(_consts[11]))=5000
l= -2
n= *_i32(a,uint32(b)+uint32(_consts[12]))
if n==0{d=l
goto b
}
I= *_i32(a,uint32(n))
if I!=v{d=l
goto b
}
o= *_i32(a,uint32(n)+4)
if o!=2{goto z
}
J=Fn15059(m,v)
a=m.M
K=m.ExcPending
if K!=0{goto e
}
if J==0{d=l
goto b
}
x= *_i32(a,uint32(b)+uint32(_consts[11]))
if 4999<uint32(x){goto f
}
y=5000-x
L= *_i32(a,uint32(b))
N=Fn37951(m,u,1,y,L)
a=m.M
O=m.ExcPending
if O!=0{goto e
}
if N==y{goto A
}
B:if c!=0{goto C
}
D: *_i32(a,uint32(b)+uint32(_consts[6]))= -6
goto a
n: *_i32(a,uint32(c))= -2
goto o
u:if c!=0{goto E
}
F: *_i32(a,uint32(b)+uint32(_consts[6]))= -1
goto a
E: *_i32(a,uint32(c))= -1
goto F
v:G= *_i32(a,uint32(g))
k=G
goto d
w:if c!=0{goto G
}
H: *_i32(a,uint32(b)+uint32(_consts[6]))= -6
goto a
G: *_i32(a,uint32(c))= -6
goto H
x:if c!=0{goto I
}
J: *_i32(a,uint32(b)+uint32(_consts[6]))=0
goto a
I: *_i32(a,uint32(c))=0
goto J
b:if c!=0{goto K
}
L: *_i32(a,uint32(b)+uint32(_consts[6]))=d
goto a
M:if c!=0{goto N
}
O: *_i32(a,uint32(b)+uint32(_consts[6]))=0
goto a
z:w=0
if 4<uint32(o){d=w
goto b
}
if int32(1)<<(uint(o)%32)&26==0{d=w
goto b
}
d= -1
goto b
e:return 0
f:S= *_i32(a,uint32(b)+uint32(_consts[9]))
if S!=0{goto y
}
goto M
A:h= *_i32(a,uint32(b))
P= *_i32(a,uint32(h)+68)
if P<0{goto P
}
R=Fn37920(m,h)
a=m.M
z= *_i32(a,uint32(h))
if R==0{p=z
goto g
}
Fn37921(m,h)
a=m.M
p=z
g:if int32(uint32(p)>>5)&1==0{goto f
}
goto B
P:Q= *_i32(a,uint32(h))
p=Q
goto g
C: *_i32(a,uint32(c))= -6
goto D
N: *_i32(a,uint32(c))=0
goto O
K: *_i32(a,uint32(c))=d
goto L
p:i= -1
goto q
r:if e!=0{goto Q
}
A=i
R:return A
Q:A=e
goto R
s:B=i
goto t
}
func Fn1233(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,b,X,w,l,c,h,Y,i,x,y,e,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,z,A,f,B,C,ai,aj,ak,al,j,n int32
var D,E,F,G,H,o,I,J,am,K,L,N,O,P,p,Q int32
var g,an,R,ao,q,r,S,T,s,ap,t,k,U,d,V,W int32
var u int32
v= -1
if l3==0{u=v
goto c
}
b= *_i32(a,uint32(l0))
X= *_i32(a,uint32(b)+uint32(_consts[13]))
if X==0{u=v
goto c
}
w=20
l=l1+w
c= *_i32(a,uint32(l1)+16)
h= *_i32(a,uint32(l2)+16)
Y=m.G0
i=Y-16
m.G0=i
x=8
y=i+x
*_i32(a,uint32(y))=c
*_i32(a,uint32(i+12))=h
e= -1
Z= *_i32(a,uint32(b)+uint32(_consts[14]))
aa=Fn11217(m,Z,y,x)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa!=8{d=e
goto a
}
ac= *_i32(a,uint32(b)+uint32(_consts[14]))
ad=Fn11217(m,ac,l,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad!=c{d=e
goto a
}
af= *_i32(a,uint32(b)+uint32(_consts[14]))
ag=Fn11217(m,af,l2+w,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ag!=h{d=e
goto a
}
if c!=0{goto d
}
P=5381
e:p= *_i32(a,uint32(b)+uint32(_consts[15]))
if p!=0{goto f
}
g:g=Fn11454(m,8008)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if g==0{d=e
goto a
}
R=0
*_i32(a,uint32(g)+uint32(_consts[16]))=R
ao= *_i32(a,uint32(b)+uint32(_consts[15]))
*_i32(a,uint32(b)+uint32(_consts[15]))=g
*_i32(a,uint32(g)+uint32(_consts[17]))=ao
q=g
r=R
h:S=1
*_i32(a,uint32(q)+uint32(_consts[16]))=r+S
T=q+r<<3
*_i32(a,uint32(T))=P
s= *_i32(a,uint32(b)+uint32(_consts[18]))
*_i32(a,uint32(T)+4)=s
ap= *_i32(a,uint32(b)+uint32(_consts[19]))
*_i32(a,uint32(b)+uint32(_consts[19]))=ap+S
if 4294967288<=uint32(s){goto i
}
t=s+8
*_i32(a,uint32(b)+uint32(_consts[18]))=t
k=t+c
if uint32(k)<uint32(t){goto j
}
*_i32(a,uint32(b)+uint32(_consts[18]))=k
U=k+h
if uint32(k)<=uint32(U){goto k
}
*(*int32)(unsafe.Add(a,_consts[20]))=48
d=e
a:m.G0=i+16
V= -1
if d==V{goto l
}
W=0
m:u=W
c:return u
b:return 0
d:z=c&3
A=5381
if 4<=uint32(c){goto n
}
G=l
H=A
o:o=G
I=H
J=z
p:am=int32(*_u8(a,uint32(o)))
K=am^I*33
L=1
N=J-L
if N!=0{o=o+L
I=K
J=N
goto p
}
O=K
q:P=O
goto e
n:f=l
B=c& -4
C=A
r:ai=int32(*_u8(a,uint32(f+3)))
aj=int32(*_u8(a,uint32(f+2)))
ak=int32(*_u8(a,uint32(f+1)))
al=int32(*_u8(a,uint32(f)))
j=33
n=ai^(aj^(ak^(al^C*j)*j)*j)*j
D=4
E=f+D
F=B-D
if F!=0{f=E
B=F
C=n
goto r
}
if z==0{O=n
goto q
}
G=E
H=n
goto o
f:Q= *_i32(a,uint32(p)+uint32(_consts[16]))
if Q<1000{q=p
r=Q
goto h
}
goto g
i: *(*int32)(unsafe.Add(a,_consts[20]))=48
d=e
goto a
j: *(*int32)(unsafe.Add(a,_consts[20]))=48
d=e
goto a
k: *_i32(a,uint32(b)+uint32(_consts[18]))=U
d=0
goto a
l:W=V
goto m
}
func Fn1778(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var N,c,d,e,O,v,w,l,x,P,f,y,b,Q,R,g int32
var S,T,z,n,o,A,U,B,h,V,W,X,Y,p,C,q int32
var r,D,Z,E,i,F,G,H,aa,ab,ac,s,I,t,u,J int32
var ad,K,j,L,ae,af,ag,k int32
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int64
N= *(*int32)(unsafe.Add(a,_consts[21]))
c=l1+20
if c==0{goto k
}
d=1
e=Fn15204(m,c,-1,d)
a=m.M
if e==0{f=d
goto a
}
if c==e{f=d
goto a
}
O=int32(*_u8(a,uint32(e)))
if O==58{goto l
}
x=e
m:P=int32(*_u8(a,uint32(x)))
f=base.B2i32(P&255!=0)
a:y=f
n:if y!=0{goto o
}
if l0!=0{goto p
}
b=N
q:Q=Fn15347(m,c,l3)
a=m.M
R=m.ExcPending
if R!=0{goto g
}
*_i32(a,uint32(l2))=Q
g= *_i32(a,uint32(l3))
if g==0{goto h
}
S=int32(*_u8(a,uint32(b)+20))
if S!=0{goto h
}
return 14
k:y= -1
goto n
l:v=1
w=e+v
l=Fn15204(m,w,-1,v)
a=m.M
if l==0{f=d
goto a
}
if w==l{f=d
goto a
}
x=l
goto m
o:return 5
p:b=l0
goto q
g:return 0
h:T= *_i32(a,uint32(b)+16)
if T==36{goto r
}
s:z=8792038
if g==z{goto t
}
if g==0{goto u
}
n=g
o=z
v:A=int32(*_u8(a,uint32(n)))
U=int32(*_u8(a,uint32(o)))
if A!=U{goto w
}
B=1
if A!=0{n=n+B
o=o+B
goto v
}
h=1
c:if h!=0{return 14
}
x:V= *_i32(a,uint32(l1)+16)
if V!=5{goto i
}
W= *_i32(a,uint32(c))
X=int32(*_u8(a,uint32(l1+24)))
if W^1852599672|(X^115)!=0{goto i
}
Y= *_i32(a,uint32(b)+16)
G=Y
y:H=14
if G!=29{k=H
goto d
}
am= *_i64(a,uint32(b)+20)
an= *_i64(a,uint32(b+28))
ao= *_i64(a,uint32(b+36))
ap= *_i64(a,uint32(b+41))
if am^8588134942460114024|(an^8245860241316411255)|(ao^8660193591981911911|(ap^3419197954076454704))==0{goto j
}
k=H
d:return k
r:ah= *_i64(a,uint32(b)+20)
ai= *_i64(a,uint32(b+28))
aj= *_i64(a,uint32(b+36))
ak= *_i64(a,uint32(b+44))
al=int64(*_u32(a,uint32(b+52)))
if ah^8588134942460114024|(ai^8245860241316411255)|(aj^4121127138782359399|(ak^8315172552237332537))|(al^1701011824)==0{goto x
}
goto s
t:h=1
goto c
u:h=0
goto c
w:h=0
goto c
b:L=0
ae= *_i32(a,uint32(l2))
if ae!=0{k=L
goto d
}
af=Fn15578(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto g
}
*_i32(a,uint32(l2))=af
k=L
goto d
j:aq= *_i64(a,uint32(b)+20)
ar= *_i64(a,uint32(b+28))
as= *_i64(a,uint32(b+36))
at= *_i64(a,uint32(b+41))
if aq^8588134942460114024|(ar^8245860241316411255)|(as^8660193591981911911|(at^3419197954076454704))!=0{goto b
}
aa= *_i32(a,uint32(l1)+16)
if aa==5{goto z
}
A:s= *_i32(a,uint32(l3))
I=8565601
if s==I{goto B
}
if s==0{goto C
}
t=s
u=I
D:J=int32(*_u8(a,uint32(t)))
ad=int32(*_u8(a,uint32(u)))
if J!=ad{goto E
}
K=1
if J!=0{t=t+K
u=u+K
goto D
}
j=1
e:if j!=0{goto b
}
return 14
F:if F!=29{goto b
}
goto j
i:p= *_i32(a,uint32(l3))
C=8565601
if p==C{goto G
}
if p==0{goto H
}
q=p
r=C
I:D=int32(*_u8(a,uint32(q)))
Z=int32(*_u8(a,uint32(r)))
if D!=Z{goto J
}
E=1
if D!=0{q=q+E
r=r+E
goto I
}
i=1
f:F= *_i32(a,uint32(b)+16)
if i==0{goto F
}
G=F
goto y
G:i=1
goto f
H:i=0
goto f
J:i=0
goto f
z:ab= *_i32(a,uint32(c))
ac=int32(*_u8(a,uint32(l1+24)))
if ab^1852599672|(ac^115)==0{goto b
}
goto A
B:j=1
goto e
C:j=0
goto e
E:j=0
goto e
}
func Fn2438(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,s,P,b,Q,t,u,v,w,x,n,y,o,z int32
var i,p,q,A,R,S,T,U,B,c,h,f,C,D,E,F int32
var r,g,V,G,j,k,W,X,Y,Z,d,aa,e,H,l,I int32
var J,ab,ac,K,ad,ae,af int32
L=m.G0
N=m.G4
if L-N<65536{goto e
}
O=m.G0
m.G0=O-32
s= *(*int32)(unsafe.Add(a,_consts[22]))
if s!=0{goto f
}
g:af=m.G0
m.G0=af+32
return 0
e:base.Wasm_trap_unreachable()
for{}
f:Fn2748(m,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[22]))=0
b= *(*int32)(unsafe.Add(a,_consts[23]))
if b!=0{goto h
}
i:goto g
a:return 0
h:Q= *_i32(a,uint32(b))
if b!=0{goto j
}
k:Fn38023(m,Q)
a=m.M
goto i
j:t= *_i32(a,uint32(b)+204)
u=1
*_i32(a,uint32(b)+204)=t-u
if t<=u{goto l
}
m:goto k
l:v=b+16
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(b)+16)
n=x
y=x
o=0
z=1
n:if y==0{goto o
}
i=n
p=0
p:q= *_i32(a,uint32(b+20+p<<2))
A= *_i32(a,uint32(q))
if o&1==0{goto q
}
r:U=int32(*_u8(a,uint32(A)))
if U&1==0{e=i
goto c
}
B= *_i32(a,uint32(q)+16)
if B==0{e=i
goto c
}
c=B
s:h= *_i32(a,uint32(c)+8)
if h==0{d=c
goto b
}
f= *_i32(a,uint32(h)+96)
if f==0{d=c
goto b
}
C= *_i32(a,uint32(h)+128)
D= *_i32(a,uint32(C)+64)
E=1
*_i32(a,uint32(C)+64)=D-E
if E<D{d=c
goto b
}
F= *_i32(a,uint32(f)+16)
if F==0{d=c
goto b
}
r= *_i32(a,uint32(f)+8)
g=F
t:V= *_i32(a,uint32(g)+8)
if h!=V{goto u
}
j= *_i32(a,uint32(g)+4)
k= *_i32(a,uint32(g))
if k!=0{goto v
}
*_i32(a,uint32(f)+16)=j
w:if j!=0{goto x
}
*_i32(a,uint32(f)+20)=k
y:W= *_i32(a,uint32(r)+8)
m.T0[W].(func(*base.Module,int32,int32))(m,r,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn30773(m,r,h,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(q)+16)
d=Z
b:if d!=0{c=d
goto s
}
aa= *_i32(a,uint32(v))
e=aa
c:H=p+1
if uint32(H)<uint32(e){i=e
p=H
goto p
}
l=e
I=e
z:if z!=0{n=l
y=I
o=1
z=0
goto n
}
if l!=0{goto A
}
d:ad= *_i32(a,uint32(w)+8)
m.T0[ad].(func(*base.Module,int32,int32))(m,w,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto m
o:l=n
I=0
goto z
q:R= *_i32(a,uint32(A)+8)
S= *_i32(a,uint32(o<<2)+uint32(_consts[24]))
T=Fn37990(m,R,S)
a=m.M
if T!=0{e=i
goto c
}
goto r
u:G= *_i32(a,uint32(g)+4)
if G!=0{g=G
goto t
}
d=c
goto b
v: *_i32(a,uint32(k)+4)=j
goto w
x: *_i32(a,uint32(j))=k
goto y
A:J=l
B:ab= *_i32(a,uint32(v+J<<2))
Fn30791(m,b,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
K= *_i32(a,uint32(b)+16)
if K!=0{J=K
goto B
}
goto d
goto d
}
func Fn2904(m*base.Module,l0 int32,l1 int32){a:=m.M
var dx,at,dd,de,u,df,v,dg,dh,dy,au,d,ce,cf,cg,ch int32
var di,w,bh,av,k,aw,ci,bi,ax,o,ay,bj,az,aA,cj,ck int32
var cl,cm,aB,aC,aD,aE,cn,co,cp,cq,aF,aG,aH,aI,cr,cs int32
var ct,aJ,x,y,e,z,bk,A,p,B,bl,C,D,E,F,G int32
var H,I,J,K,L,aK,cu,cv,dj,f,bm,bn,bo,bp,bq,br int32
var bs,bt,bu,bv,bw,bx,by,bz,cw,dk,b,cx,cy,cz,cA,dl int32
var N,bA,aL,l,aM,cB,bB,aN,q,aO,bC,aP,aQ,cC,cD,cE int32
var cF,aR,aS,aT,aU,cG,cH,cI,cJ,aV,aW,aX,aY,cK,cL,cM int32
var aZ,O,P,g,Q,bD,R,r,S,bE,T,U,V,W,X,Y int32
var Z,aa,ab,ac,a0,cN,cO,dm,h,bF,bG,bH,bI,bJ,bK,bL int32
var bM,bN,bO,bP,bQ,bR,bS,cP,dn,do,dp,cQ,dq,c,dr,cR int32
var dz,bT,cS,cT,cU,cV,cW,ds,ad,bU,a1,n,a2,cX,bV,a3 int32
var s,a4,bW,a5,a6,cY,cZ,c0,c1,a7,a8,a9,ba,c2,c3,c4 int32
var c5,bb,bc,bd,be,c6,c7,c8,bf,ae,af,i,ag,bX,ah,t int32
var ai,bY,aj,ak,al,am,an,ao,ap,aq,ar,as,bg,c9,da,dt int32
var j,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,db int32
var du,dc,dv,dw,dA,dB,cd,dC,dD,dE,dF,dG,dH,dI,dJ,dK int32
var dL,dM,dN,dO,dP,dQ,dR,dS,dT int32
var dU int64
dx=m.G0
at=dx-16
m.G0=at
dU= *_i64(a,uint32(l1)+16)
dd=56
de= *_i32(a,uint32(l1)+16)
u=int32(uint32(de)>>3)&63
if uint32(u)<uint32(dd){df=dd
}else{df=120
}
v=df-u
dg=v<<3
dh=dg+de
*_i32(a,uint32(l1)+16)=dh
dy= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=dy+int32(uint32(v)>>29)+base.B2i32(uint32(dh)<uint32(dg))
*_i64(a,uint32(at)+8)=dU
au=64-u
if uint32(au)<=uint32(v){d=l1+24
if au!=0{base.MemoryCopy(m,d+u,int32(21275776),au)
}else{}
ce= *_i32(a,uint32(d)+12)
cf= *_i32(a,uint32(d)+4)
cg= *_i32(a,uint32(d)+8)
ch= *_i32(a,uint32(d))
di= *_i32(a,uint32(l1))
w= *_i32(a,uint32(l1)+4)
bh= *_i32(a,uint32(l1)+12)
av= *_i32(a,uint32(l1)+8)
k=3
aw=base.I32_rotl(ch+di+(w&(bh^av)^bh),k)
ci= *_i32(a,uint32(d)+16)
bi=7
ax=base.I32_rotl(bh+cf+(aw&(w^av)^av),bi)
o=11
ay=base.I32_rotl(av+cg+(ax&(aw^w)^w),o)
bj=19
az=base.I32_rotl(w+ce+(ay&(aw^ax)^aw),bj)
aA=base.I32_rotl(aw+ci+(az&(ax^ay)^ax),k)
cj= *_i32(a,uint32(d)+32)
ck= *_i32(a,uint32(d)+28)
cl= *_i32(a,uint32(d)+24)
cm= *_i32(a,uint32(d)+20)
aB=base.I32_rotl(ax+cm+(aA&(az^ay)^ay),bi)
aC=base.I32_rotl(ay+cl+(aB&(az^aA)^az),o)
aD=base.I32_rotl(az+ck+(aC&(aB^aA)^aA),bj)
aE=base.I32_rotl(aA+cj+(aD&(aC^aB)^aB),k)
cn= *_i32(a,uint32(d)+48)
co= *_i32(a,uint32(d)+44)
cp= *_i32(a,uint32(d)+40)
cq= *_i32(a,uint32(d)+36)
aF=base.I32_rotl(aB+cq+(aE&(aC^aD)^aC),bi)
aG=base.I32_rotl(aC+cp+(aF&(aD^aE)^aD),o)
aH=base.I32_rotl(aD+co+(aG&(aF^aE)^aE),bj)
aI=base.I32_rotl(aE+cn+(aH&(aF^aG)^aF),k)
cr= *_i32(a,uint32(d)+60)
cs= *_i32(a,uint32(d)+56)
ct= *_i32(a,uint32(d)+52)
aJ=base.I32_rotl(aF+ct+(aI&(aG^aH)^aG),bi)
x=base.I32_rotl(aG+cs+(aJ&(aH^aI)^aH),o)
y=base.I32_rotl(aH+cr+(x&(aI^aJ)^aI),bj)
e=1518500249
z=base.I32_rotl(ch+aI+(y&(x|aJ)|x&aJ)+e,k)
bk=5
A=base.I32_rotl(aJ+ci+(z&(x|y)|x&y)+e,bk)
p=9
B=base.I32_rotl(x+cj+(A&(y|z)|y&z)+e,p)
bl=13
C=base.I32_rotl(y+cn+(B&(A|z)|A&z)+e,bl)
D=base.I32_rotl(cf+z+(C&(A|B)|A&B)+e,k)
E=base.I32_rotl(A+cm+(D&(B|C)|B&C)+e,bk)
F=base.I32_rotl(B+cq+(E&(C|D)|C&D)+e,p)
G=base.I32_rotl(C+ct+(F&(E|D)|E&D)+e,bl)
H=base.I32_rotl(cg+D+(G&(E|F)|E&F)+e,k)
I=base.I32_rotl(E+cl+(H&(F|G)|F&G)+e,bk)
J=base.I32_rotl(F+cp+(I&(G|H)|G&H)+e,p)
K=base.I32_rotl(G+cs+(J&(I|H)|I&H)+e,bl)
L=base.I32_rotl(ce+H+(K&(I|J)|I&J)+e,k)
aK=base.I32_rotl(I+ck+(L&(J|K)|J&K)+e,bk)
cu=base.I32_rotl(J+co+(aK&(K|L)|K&L)+e,p)
cv=base.I32_rotl(K+cr+(cu&(aK|L)|aK&L)+e,bl)
dj=cv^cu
f=1859775393
bm=base.I32_rotl(ch+L+(dj^aK)+f,k)
bn=base.I32_rotl(aK+cj+(bm^dj)+f,p)
bo=base.I32_rotl(cu+ci+(bn^(bm^cv))+f,o)
bp=15
bq=base.I32_rotl(cv+cn+(bn^bm^bo)+f,bp)
br=base.I32_rotl(cg+bm+(bo^bn^bq)+f,k)
bs=base.I32_rotl(bn+cp+(bq^bo^br)+f,p)
bt=base.I32_rotl(bo+cl+(bs^(bq^br))+f,o)
bu=base.I32_rotl(bq+cs+(bs^br^bt)+f,bp)
bv=base.I32_rotl(cf+br+(bt^bs^bu)+f,k)
bw=base.I32_rotl(bs+cq+(bu^bt^bv)+f,p)
bx=base.I32_rotl(bt+cm+(bw^(bu^bv))+f,o)
by=base.I32_rotl(bu+ct+(bw^bv^bx)+f,bp)
bz=base.I32_rotl(ce+bv+(bx^bw^by)+f,k)
*_i32(a,uint32(l1))=bz+di
cw=base.I32_rotl(bw+co+(by^bx^bz)+f,p)
*_i32(a,uint32(l1)+12)=bh+cw
dk=base.I32_rotl(bx+ck+(by^bz^cw)+f,o)
*_i32(a,uint32(l1)+8)=av+dk
*_i32(a,uint32(l1)+4)=w+base.I32_rotl(by+cr+(cw^bz^dk)+f,bp)
if uint32(u^127)<uint32(v){b=au
for{cx= *_i32(a,uint32(b)+uint32(_consts[25]))
cy= *_i32(a,uint32(b)+uint32(_consts[26]))
cz= *_i32(a,uint32(b)+uint32(_consts[27]))
cA= *_i32(a,uint32(b)+uint32(_consts[28]))
dl= *_i32(a,uint32(l1))
N= *_i32(a,uint32(l1)+4)
bA= *_i32(a,uint32(l1)+12)
aL= *_i32(a,uint32(l1)+8)
l=3
aM=base.I32_rotl(cA+dl+(N&(bA^aL)^bA),l)
cB= *_i32(a,uint32(b)+uint32(_consts[29]))
bB=7
aN=base.I32_rotl(bA+cy+(aM&(N^aL)^aL),bB)
q=11
aO=base.I32_rotl(aL+cz+(aN&(aM^N)^N),q)
bC=19
aP=base.I32_rotl(N+cx+(aO&(aM^aN)^aM),bC)
aQ=base.I32_rotl(aM+cB+(aP&(aN^aO)^aN),l)
cC= *_i32(a,uint32(b)+uint32(_consts[30]))
cD= *_i32(a,uint32(b)+uint32(_consts[31]))
cE= *_i32(a,uint32(b)+uint32(_consts[32]))
cF= *_i32(a,uint32(b)+uint32(_consts[33]))
aR=base.I32_rotl(aN+cF+(aQ&(aP^aO)^aO),bB)
aS=base.I32_rotl(aO+cE+(aR&(aP^aQ)^aP),q)
aT=base.I32_rotl(aP+cD+(aS&(aR^aQ)^aQ),bC)
aU=base.I32_rotl(aQ+cC+(aT&(aS^aR)^aR),l)
cG= *_i32(a,uint32(b)+uint32(_consts[34]))
cH= *_i32(a,uint32(b)+uint32(_consts[35]))
cI= *_i32(a,uint32(b)+uint32(_consts[36]))
cJ= *_i32(a,uint32(b)+uint32(_consts[37]))
aV=base.I32_rotl(aR+cJ+(aU&(aS^aT)^aS),bB)
aW=base.I32_rotl(aS+cI+(aV&(aT^aU)^aT),q)
aX=base.I32_rotl(aT+cH+(aW&(aV^aU)^aU),bC)
aY=base.I32_rotl(aU+cG+(aX&(aV^aW)^aV),l)
cK= *_i32(a,uint32(b)+uint32(_consts[38]))
cL= *_i32(a,uint32(b)+uint32(_consts[39]))
cM= *_i32(a,uint32(b)+uint32(_consts[40]))
aZ=base.I32_rotl(aV+cM+(aY&(aW^aX)^aW),bB)
O=base.I32_rotl(aW+cL+(aZ&(aX^aY)^aX),q)
P=base.I32_rotl(aX+cK+(O&(aY^aZ)^aY),bC)
g=1518500249
Q=base.I32_rotl(cA+aY+(P&(O|aZ)|O&aZ)+g,l)
bD=5
R=base.I32_rotl(aZ+cB+(Q&(O|P)|O&P)+g,bD)
r=9
S=base.I32_rotl(O+cC+(R&(P|Q)|P&Q)+g,r)
bE=13
T=base.I32_rotl(P+cG+(S&(R|Q)|R&Q)+g,bE)
U=base.I32_rotl(cy+Q+(T&(R|S)|R&S)+g,l)
V=base.I32_rotl(R+cF+(U&(S|T)|S&T)+g,bD)
W=base.I32_rotl(S+cJ+(V&(T|U)|T&U)+g,r)
X=base.I32_rotl(T+cM+(W&(V|U)|V&U)+g,bE)
Y=base.I32_rotl(cz+U+(X&(V|W)|V&W)+g,l)
Z=base.I32_rotl(V+cE+(Y&(W|X)|W&X)+g,bD)
aa=base.I32_rotl(W+cI+(Z&(X|Y)|X&Y)+g,r)
ab=base.I32_rotl(X+cL+(aa&(Z|Y)|Z&Y)+g,bE)
ac=base.I32_rotl(cx+Y+(ab&(Z|aa)|Z&aa)+g,l)
a0=base.I32_rotl(Z+cD+(ac&(aa|ab)|aa&ab)+g,bD)
cN=base.I32_rotl(aa+cH+(a0&(ab|ac)|ab&ac)+g,r)
cO=base.I32_rotl(ab+cK+(cN&(a0|ac)|a0&ac)+g,bE)
dm=cO^cN
h=1859775393
bF=base.I32_rotl(cA+ac+(dm^a0)+h,l)
bG=base.I32_rotl(a0+cC+(bF^dm)+h,r)
bH=base.I32_rotl(cN+cB+(bG^(bF^cO))+h,q)
bI=15
bJ=base.I32_rotl(cO+cG+(bG^bF^bH)+h,bI)
bK=base.I32_rotl(cz+bF+(bH^bG^bJ)+h,l)
bL=base.I32_rotl(bG+cI+(bJ^bH^bK)+h,r)
bM=base.I32_rotl(bH+cE+(bL^(bJ^bK))+h,q)
bN=base.I32_rotl(bJ+cL+(bL^bK^bM)+h,bI)
bO=base.I32_rotl(cy+bK+(bM^bL^bN)+h,l)
bP=base.I32_rotl(bL+cJ+(bN^bM^bO)+h,r)
bQ=base.I32_rotl(bM+cF+(bP^(bN^bO))+h,q)
bR=base.I32_rotl(bN+cM+(bP^bO^bQ)+h,bI)
bS=base.I32_rotl(cx+bO+(bQ^bP^bR)+h,l)
*_i32(a,uint32(l1))=bS+dl
cP=base.I32_rotl(bP+cH+(bR^bQ^bS)+h,r)
*_i32(a,uint32(l1)+12)=bA+cP
dn=base.I32_rotl(bQ+cD+(bR^bS^cP)+h,q)
*_i32(a,uint32(l1)+8)=aL+dn
*_i32(a,uint32(l1)+4)=N+base.I32_rotl(bR+cK+(cP^bS^dn)+h,bI)
do=b- -64
if uint32(b+127)<uint32(v){b=do
continue
}
break
break
}
dp=do
}else{dp=au
}
cQ=dp
dq=0
}else{cQ=0
dq=u
}
c=l1+24
dr=v-cQ
if dr!=0{base.MemoryCopy(m,dq+c,cQ+21275776,dr)
}else{}
cR= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=cR- -64
dz= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=dz+base.B2i32(4294967231<uint32(cR))
bT=int32(uint32(cR)>>3)&63
if 56<=uint32(bT){cS=64-bT
if cS!=0{base.MemoryCopy(m,bT+c,at+8,cS)
}else{}
cT= *_i32(a,uint32(c)+12)
cU= *_i32(a,uint32(c)+4)
cV= *_i32(a,uint32(c)+8)
cW= *_i32(a,uint32(c))
ds= *_i32(a,uint32(l1))
ad= *_i32(a,uint32(l1)+4)
bU= *_i32(a,uint32(l1)+12)
a1= *_i32(a,uint32(l1)+8)
n=3
a2=base.I32_rotl(cW+ds+(ad&(bU^a1)^bU),n)
cX= *_i32(a,uint32(c)+16)
bV=7
a3=base.I32_rotl(bU+cU+(a2&(ad^a1)^a1),bV)
s=11
a4=base.I32_rotl(a1+cV+(a3&(a2^ad)^ad),s)
bW=19
a5=base.I32_rotl(ad+cT+(a4&(a2^a3)^a2),bW)
a6=base.I32_rotl(a2+cX+(a5&(a3^a4)^a3),n)
cY= *_i32(a,uint32(c)+32)
cZ= *_i32(a,uint32(c)+28)
c0= *_i32(a,uint32(c)+24)
c1= *_i32(a,uint32(c)+20)
a7=base.I32_rotl(a3+c1+(a6&(a5^a4)^a4),bV)
a8=base.I32_rotl(a4+c0+(a7&(a5^a6)^a5),s)
a9=base.I32_rotl(a5+cZ+(a8&(a7^a6)^a6),bW)
ba=base.I32_rotl(a6+cY+(a9&(a8^a7)^a7),n)
c2= *_i32(a,uint32(c)+48)
c3= *_i32(a,uint32(c)+44)
c4= *_i32(a,uint32(c)+40)
c5= *_i32(a,uint32(c)+36)
bb=base.I32_rotl(a7+c5+(ba&(a8^a9)^a8),bV)
bc=base.I32_rotl(a8+c4+(bb&(a9^ba)^a9),s)
bd=base.I32_rotl(a9+c3+(bc&(bb^ba)^ba),bW)
be=base.I32_rotl(ba+c2+(bd&(bb^bc)^bb),n)
c6= *_i32(a,uint32(c)+60)
c7= *_i32(a,uint32(c)+56)
c8= *_i32(a,uint32(c)+52)
bf=base.I32_rotl(bb+c8+(be&(bc^bd)^bc),bV)
ae=base.I32_rotl(bc+c7+(bf&(bd^be)^bd),s)
af=base.I32_rotl(bd+c6+(ae&(be^bf)^be),bW)
i=1518500249
ag=base.I32_rotl(cW+be+(af&(ae|bf)|ae&bf)+i,n)
bX=5
ah=base.I32_rotl(bf+cX+(ag&(ae|af)|ae&af)+i,bX)
t=9
ai=base.I32_rotl(ae+cY+(ah&(af|ag)|af&ag)+i,t)
bY=13
aj=base.I32_rotl(af+c2+(ai&(ah|ag)|ah&ag)+i,bY)
ak=base.I32_rotl(cU+ag+(aj&(ah|ai)|ah&ai)+i,n)
al=base.I32_rotl(ah+c1+(ak&(ai|aj)|ai&aj)+i,bX)
am=base.I32_rotl(ai+c5+(al&(aj|ak)|aj&ak)+i,t)
an=base.I32_rotl(aj+c8+(am&(al|ak)|al&ak)+i,bY)
ao=base.I32_rotl(cV+ak+(an&(al|am)|al&am)+i,n)
ap=base.I32_rotl(al+c0+(ao&(am|an)|am&an)+i,bX)
aq=base.I32_rotl(am+c4+(ap&(an|ao)|an&ao)+i,t)
ar=base.I32_rotl(an+c7+(aq&(ap|ao)|ap&ao)+i,bY)
as=base.I32_rotl(cT+ao+(ar&(ap|aq)|ap&aq)+i,n)
bg=base.I32_rotl(ap+cZ+(as&(aq|ar)|aq&ar)+i,bX)
c9=base.I32_rotl(aq+c3+(bg&(ar|as)|ar&as)+i,t)
da=base.I32_rotl(ar+c6+(c9&(bg|as)|bg&as)+i,bY)
dt=da^c9
j=1859775393
bZ=base.I32_rotl(cW+as+(dt^bg)+j,n)
b0=base.I32_rotl(bg+cY+(bZ^dt)+j,t)
b1=base.I32_rotl(c9+cX+(b0^(bZ^da))+j,s)
b2=15
b3=base.I32_rotl(da+c2+(b0^bZ^b1)+j,b2)
b4=base.I32_rotl(cV+bZ+(b1^b0^b3)+j,n)
b5=base.I32_rotl(b0+c4+(b3^b1^b4)+j,t)
b6=base.I32_rotl(b1+c0+(b5^(b3^b4))+j,s)
b7=base.I32_rotl(b3+c7+(b5^b4^b6)+j,b2)
b8=base.I32_rotl(cU+b4+(b6^b5^b7)+j,n)
b9=base.I32_rotl(b5+c5+(b7^b6^b8)+j,t)
ca=base.I32_rotl(b6+c1+(b9^(b7^b8))+j,s)
cb=base.I32_rotl(b7+c8+(b9^b8^ca)+j,b2)
cc=base.I32_rotl(cT+b8+(ca^b9^cb)+j,n)
*_i32(a,uint32(l1))=cc+ds
db=base.I32_rotl(b9+c3+(cb^ca^cc)+j,t)
*_i32(a,uint32(l1)+12)=bU+db
du=base.I32_rotl(ca+cZ+(cb^cc^db)+j,s)
*_i32(a,uint32(l1)+8)=a1+du
*_i32(a,uint32(l1)+4)=ad+base.I32_rotl(cb+c6+(db^cc^du)+j,b2)
dc=cS
dv=0
}else{dc=0
dv=bT
}
dw=8-dc
if dw!=0{base.MemoryCopy(m,dv+c,at+8+dc,dw)
}else{}
dA= *_i32(a,uint32(l1))
*_u8(a,uint32(l0))=uint8(dA)
dB= *_i32(a,uint32(l1))
cd=8
dC=int32(uint32(dB)>>(uint(cd)%32))
*_u8(a,uint32(l0)+1)=uint8(dC)
dD=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(dD)
dE=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+3)=uint8(dE)
dF= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+4)=uint8(dF)
dG= *_i32(a,uint32(l1)+4)
dH=int32(uint32(dG)>>(uint(cd)%32))
*_u8(a,uint32(l0)+5)=uint8(dH)
dI=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+6)=uint8(dI)
dJ=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+7)=uint8(dJ)
dK= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+8)=uint8(dK)
dL= *_i32(a,uint32(l1)+8)
dM=int32(uint32(dL)>>(uint(cd)%32))
*_u8(a,uint32(l0)+9)=uint8(dM)
dN=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(dN)
dO=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+11)=uint8(dO)
dP= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+12)=uint8(dP)
dQ= *_i32(a,uint32(l1)+12)
dR=int32(uint32(dQ)>>(uint(cd)%32))
*_u8(a,uint32(l0)+13)=uint8(dR)
dS=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+14)=uint8(dS)
dT=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+15)=uint8(dT)
base.MemoryFill(m,l1,int32(0),int32(88))
m.G0=at+16
return
}
func Fn2924(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,p,j,c,q,d,r,s,t,e,u,f,v,w,k int32
var x,g,y,l,C,h,n,o,z,A,D,E,F,i,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X int32
B=m.G0
b=B-16
m.G0=b
p=56
j= *_i32(a,uint32(l1)+16)
c=int32(uint32(j)>>3)&63
if uint32(c)<uint32(p){q=p
}else{q=120
}
d=q-c
r=d<<3
s=r+j
*_i32(a,uint32(l1)+16)=s
t= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=t+int32(uint32(d)>>29)+base.B2i32(uint32(s)<uint32(r))
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+12)=t
e=64-c
if uint32(e)<=uint32(d){u=l1+24
if e!=0{base.MemoryCopy(m,u+c,int32(21276864),e)
}else{}
Fn2923(m,l1,u)
a=m.M
if uint32(c^127)<uint32(d){f=e
for{Fn2923(m,l1,f+21276864)
a=m.M
v=f- -64
if uint32(f+127)<uint32(d){f=v
continue
}
break
break
}
w=v
}else{w=e
}
k=w
x=0
}else{k=0
x=c
}
g=l1+24
y=d-k
if y!=0{base.MemoryCopy(m,x+g,k+21276864,y)
}else{}
l= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=l- -64
C= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=C+base.B2i32(4294967231<uint32(l))
h=int32(uint32(l)>>3)&63
if 56<=uint32(h){n=64-h
if n!=0{base.MemoryCopy(m,h+g,b+8,n)
}else{}
Fn2923(m,l1,g)
a=m.M
o=n
z=0
}else{o=0
z=h
}
A=8-o
if A!=0{base.MemoryCopy(m,z+g,b+8+o,A)
}else{}
D=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+3)=uint8(D)
E=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(E)
F= *_i32(a,uint32(l1))
i=8
G=int32(uint32(F)>>(uint(i)%32))
*_u8(a,uint32(l0)+1)=uint8(G)
H= *_i32(a,uint32(l1))
*_u8(a,uint32(l0))=uint8(H)
I=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+7)=uint8(I)
J=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+6)=uint8(J)
K= *_i32(a,uint32(l1)+4)
L=int32(uint32(K)>>(uint(i)%32))
*_u8(a,uint32(l0)+5)=uint8(L)
N= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+4)=uint8(N)
O=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+11)=uint8(O)
P=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(P)
Q= *_i32(a,uint32(l1)+8)
R=int32(uint32(Q)>>(uint(i)%32))
*_u8(a,uint32(l0)+9)=uint8(R)
S= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+8)=uint8(S)
T=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+15)=uint8(T)
U=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+14)=uint8(U)
V= *_i32(a,uint32(l1)+12)
W=int32(uint32(V)>>(uint(i)%32))
*_u8(a,uint32(l0)+13)=uint8(W)
X= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+12)=uint8(X)
base.MemoryFill(m,l1,int32(0),int32(88))
m.G0=b+16
return
}
func Fn3412(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,D,b,E,l,F,d,G,H,n,o,I,e,f,p,J int32
var K,q,r,L,g,h,s,N,O,t,u,P,i,j,v,w int32
var x,y,Q,k,R,S,T,U,V,W,X,z,Y,Z,aa,ab int32
var A,ac,ad,B,ae,af,ag,ah,C,ai,aj,ak,al,am,an,ao int32
_=R
c=0
D=m.G0
b=D-96
m.G0=b
*_i32(a,uint32(b)+92)=c
*_i32(a,uint32(b)+88)=c
E= *_i32(a,uint32(l0)+28)
if E!=3{goto f
}
d=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==6{goto g
}
n=1
o=Fn11520(m,d,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if o==0{i=d
j=n
goto c
}
e=o
h:f=l0- -64
p= *_i32(a,uint32(e)+16)
J=int32(*_u8(a,uint32(l0)+72))
if J==6{goto i
}
q=2
r=Fn11520(m,f,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if r==0{i=f
j=q
goto c
}
g=r
j:h=l0+80
s= *_i32(a,uint32(g)+16)
N=int32(*_u8(a,uint32(l0)+88))
if N==6{goto k
}
t=3
u=Fn11520(m,h,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if u!=0{k=u
goto d
}
i=h
j=t
c:v=i
w=4
x=j
y=9
l:Fn11503(m,y,x,0,w,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=b+96
return
d:if 157<=uint32(p){goto m
}
X= *_i32(a,uint32(k)+16)
z=b+8
base.MemoryFill(m,z,int32(0),int32(80))
Fn3405(m,z)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if s!=0{goto n
}
A=0
*_i32(a,uint32(b)+92)=A
*_i32(a,uint32(b)+88)=A
o:if p!=0{goto p
}
ac=Fn3107(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
B=ac
q:ae= *_i32(a,uint32(b)+92)
af= *_i32(a,uint32(b)+88)
ag=Fn33842(m,ae,af,B,0,b+8|4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+16)=ag
C= *_i32(a,uint32(b)+92)
if C==0{goto e
}
ai= *_i32(a,uint32(b)+88)
if ai==0{goto e
}
Fn11415(m,C)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e:ak= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[41]))=ak
al= *_i32(a,uint32(b)+12)
if 0<al{goto r
}
Fn3411(m,b+8,k+20,X,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
s:Fn3406(m,b+8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
f:l=3
Fn11502(m,l,l)
a=m.M
F=m.ExcPending
if F==0{v=c
w=c
x=c
y=1
goto l
}
a:return
g:H= *_i32(a,uint32(d))
e=H
goto h
i:K= *_i32(a,uint32(f))
g=K
goto j
k:O= *_i32(a,uint32(h))
k=O
goto d
m: *_i32(a,uint32(b))=156
R=Fn13850(m,b+8,0,8553833,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+8)
Fn3101(m,1,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+8)
Fn11415(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
n:Fn3088(m,b+92,b+88,g+20,s,b+8|4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+12)
if aa<=0{goto o
}
Fn3101(m,1,9382704)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p:B=e+20
goto q
r:Fn3104(m,b+8,9059731)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto s
}
func Fn3568(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,L,s,N,t,O,k,P,Q,u,v,R,w,x,y,z int32
var S,d,f,e,T,l,U,A,V,B,C,W,n,o,c,p int32
var X,q,Y,Z,g,aa,r,ab,b,ac,ad,ae,D,E,F,G int32
var af,h,H,ag,I,ah,ai,i,aj,J,ak,K int32
j=0
Fn3096(m,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
s=1
N= *_i32(a,uint32(l0)+28)
if N!=s{goto g
}
k=l0+48
P=int32(*_u8(a,uint32(l0)+56))
if P==6{goto h
}
u=1
v=Fn11520(m,k,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if v!=0{d=v
goto d
}
w=k
x=9
y=u
z=4
i:Fn11503(m,x,y,0,z,w)
a=m.M
S=m.ExcPending
if S==0{return
}
a:return
d:f= *_i32(a,uint32(l0)+16)
e=f-16
Fn3096(m,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l=f-8
U= *_i32(a,uint32(l))
if U==0{goto j
}
B= *_i32(a,uint32(d)+16)
if B<0{goto k
}
n=0
o=d+20
c=f-12
Fn35784(m,n,n,n,o,B,-1,c)
a=m.M
p= *_i32(a,uint32(c))
if p<=0{goto e
}
if p==15{goto e
}
Fn3102(m,e,p,9382774)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b: *_i32(a,uint32(l1)+8)=2
return
g:t=1
Fn11502(m,t,t)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
w=j
x=s
y=j
z=0
goto i
h:Q= *_i32(a,uint32(k))
d=Q
goto d
j:A=0
Fn13876(m,A,8664634,A)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return
l: *_i32(a,uint32(b)+16)=G
J=0
*_i32(a,uint32(c))=J
*_u8(a,uint32(G+D))=uint8(J)
*_i32(a,uint32(l1))=b
ak= *_i32(a,uint32(b)+4)
if ak&64!=0{goto m
}
K=262
n: *_i32(a,uint32(l1)+8)=K
return
k:C=15
*_i32(a,uint32(f-12))=C
Fn3102(m,e,C,9382774)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
e:q=0
*_i32(a,uint32(c))=q
Y= *_i32(a,uint32(l))
Z= *_i32(a,uint32(d)+16)
g=Fn33904(m,Y,o,Z,q,q,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
r= *_i32(a,uint32(c))
if r<=0{goto f
}
if r==15{goto f
}
Fn3102(m,e,r,8710443)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
f:b=Fn11462(m,(g+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i64(a,uint32(b))=94489280513
*_i32(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(c))=0
ad= *_i32(a,uint32(l))
ae= *_i32(a,uint32(d)+16)
D=b+20
E=g+1
if E<g{goto o
}
F=E
p:G=Fn33904(m,ad,o,ae,D,F,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
h= *_i32(a,uint32(c))
if h<=0{goto l
}
H= *_i32(a,uint32(b)+4)
if H&64!=0{i=h
goto c
}
ag= *_i32(a,uint32(b))
I=ag-1
*_i32(a,uint32(b))=I
if I!=0{i=h
goto c
}
if H&128!=0{goto q
}
Fn11415(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(c))
i=ai
c:Fn3102(m,e,i,8710443)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
o:F=2147483647
goto p
q:Fn38023(m,b)
a=m.M
i=h
goto c
m:K=6
goto n
}
func Fn5040(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,s,b,t,u,v,i,w,x,j,k,d,y,z,A,B int32
var l,C,D,E,n,F,G,g,h,H,I,J,K,L,N,O int32
var P,Q,R,S,T,U,V,c,W,X,o,Y,Z,aa,ab,ac int32
var ad,p,ae,af,q,r,ag,e,ah,ai,aj int32
var ak int64
_=T
f=0
s=m.G0
b=s-112
m.G0=b
*_i32(a,uint32(b)+104)=f
*_i32(a,uint32(b)+100)=f
t= *_i32(a,uint32(l0)+28)
u=int32(*_u8(a,uint32(l0)+24))
v= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(b)+68)=v
*_i32(a,uint32(b)+64)=b+108
*_i32(a,uint32(b)+72)=b+104
*_i32(a,uint32(b)+76)=b+100
if u==8{goto f
}
i=f
g:w=Fn11539(m,t,i,8835358,b- -64)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto b
}
j= *_i32(a,uint32(b)+104)
if j==0{goto h
}
d=j
i:y=int32(*_u8(a,uint32(d)+16))
if y&83!=0{goto j
}
B= *_i32(a,uint32(d)+228)
if B!=0{goto d
}
l= *_i32(a,uint32(b)+100)
if l==0{goto d
}
C= *_i32(a,uint32(l)+24)
if C==0{goto d
}
D=int32(*_u8(a,uint32(l0)+24))
E= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+32)=E
if D==8{goto k
}
n=3
l:Fn11511(m,n,8639397,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+112
return
f:i=l0+16
goto g
a:return
h:k= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(b)+104)=k
d=k
goto i
j:z= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+48)=z
Fn13876(m,0,9040137,b+48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
d:G= *_i32(a,uint32(b)+108)
g= *_i32(a,uint32(G))
h= *_i32(a,uint32(g-8))
if h==0{goto m
}
K= *_i32(a,uint32(h)+8)
if uint32(K)<=1{goto n
}
P= *_i32(a,uint32(h))
Fn5127(m,b+80,P,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(b)+88))
if R==7{goto o
}
aj= *_i32(a,uint32(b)+88)
*_i32(a,uint32(l1)+8)=aj
ak= *_i64(a,uint32(b)+80)
*_i64(a,uint32(l1))=ak
goto b
k:n=2
goto l
m:H= *_i32(a,uint32(g)+16)
I= *_i32(a,uint32(H)+4)
*_i32(a,uint32(b))=I
Fn13876(m,0,9048228,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
n:L= *_i32(a,uint32(g)+16)
N= *_i32(a,uint32(L)+4)
*_i32(a,uint32(b)+16)=N
Fn13876(m,0,9022407,b+16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
o:S= *_i32(a,uint32(b)+104)
T=Fn11547(m,l1,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+80)
c=Fn13344(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn13803(m,b+80)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
o= *_i32(a,uint32(b)+104)
Y= *_i32(a,uint32(o)+24)
if Y!=0{goto e
}
Z= *_i32(a,uint32(o)+244)
if Z!=0{goto e
}
aa= *_i32(a,uint32(l1))
*_i32(a,uint32(aa)+24)=c
c:af= *_i32(a,uint32(b)+104)
q= *_i32(a,uint32(af)+228)
if q==0{goto b
}
r= *_i32(a,uint32(l1))
ag= *_i32(a,uint32(r)+16)
e=0
ah= *_i32(a,uint32(b)+100)
Fn12023(m,q,r,ag,e,e,e,ah,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
e:Fn11540(m,l1,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=int32(*_u8(a,uint32(c)+4))
if ac&64!=0{goto c
}
ad= *_i32(a,uint32(c))
p=ad-1
*_i32(a,uint32(c))=p
if p!=0{goto c
}
Fn13315(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
goto c
}
func Fn5264(m*base.Module,l0 int32)int32{a:=m.M
var c,h,i,j,k,l,n,o,p,q,r,s,t,u,v,w int32
var x,y,z,A,B,C,D,E,F,G,H,I,d,J,K,L int32
var e,b,N,O,P,Q,R,S,T,U,V,W,f,X,g,Y int32
var Z int32
var aa float64
_,_,_,_,_,_,_,_,_,_,_,_=i,l,o,q,s,u,w,y,D,J,R,T
c=0
h=1
*(*uint8)(unsafe.Add(a,_consts[44]))=uint8(h)
i=28087036
j= *(*int32)(unsafe.Add(a,_consts[45]))
*(*int32)(unsafe.Add(a,_consts[45]))=c
k= *(*int32)(unsafe.Add(a,_consts[46]))
l=28086988
n= *(*int32)(unsafe.Add(a,_consts[47]))
*(*int64)(unsafe.Add(a,_consts[47]))=0
o=28087024
p= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[48]))=3911
q=28087020
r= *(*int32)(unsafe.Add(a,_consts[49]))
*(*int32)(unsafe.Add(a,_consts[49]))=3912
s=28087016
t= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=3913
u=28087008
v= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=c
w=28087000
x= *(*int32)(unsafe.Add(a,_consts[52]))
*(*int32)(unsafe.Add(a,_consts[52]))=3914
y=28086996
z= *(*int32)(unsafe.Add(a,_consts[53]))
*(*int32)(unsafe.Add(a,_consts[53]))=3915
A= *(*int32)(unsafe.Add(a,_consts[54]))
*(*int32)(unsafe.Add(a,_consts[55]))=A
B= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[57]))=B
C= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[59]))=C
D=28089332
E= *(*int32)(unsafe.Add(a,_consts[60]))
*(*int32)(unsafe.Add(a,_consts[60]))=0
F=Fn10905(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=0
*(*uint8)(unsafe.Add(a,_consts[61]))=uint8(H)
I= *(*int32)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(I)+248)=0
*(*int32)(unsafe.Add(a,_consts[60]))=E
if F==0{goto b
}
Fn5223(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g= -1
c: *(*int32)(unsafe.Add(a,_consts[45]))=j
*(*int32)(unsafe.Add(a,_consts[46]))=k
*(*int32)(unsafe.Add(a,_consts[47]))=n
*(*int32)(unsafe.Add(a,_consts[48]))=p
*(*int32)(unsafe.Add(a,_consts[49]))=r
*(*int32)(unsafe.Add(a,_consts[50]))=t
*(*int32)(unsafe.Add(a,_consts[51]))=v
*(*int32)(unsafe.Add(a,_consts[52]))=x
*(*int32)(unsafe.Add(a,_consts[53]))=z
Y=0
*(*uint8)(unsafe.Add(a,_consts[44]))=uint8(Y)
Fn11069(m)
a=m.M
Z=m.ExcPending
if Z==0{return g
}
a:return 0
b:d=1
*(*uint8)(unsafe.Add(a,_consts[63]))=uint8(d)
*(*uint8)(unsafe.Add(a,_consts[64]))=uint8(d)
J=28086648
K= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=K&-16|0
*(*int32)(unsafe.Add(a,_consts[66]))=0
aa=Fn11081(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[67]))=0
e=1
*(*uint8)(unsafe.Add(a,_consts[68]))=uint8(e)
*(*uint8)(unsafe.Add(a,_consts[69]))=uint8(e)
*(*int64)(unsafe.Add(a,_consts[70]))=base.I64_trunc_sat_f64_s(aa)
b=0
*(*int32)(unsafe.Add(a,_consts[71]))=b
*(*int32)(unsafe.Add(a,_consts[72]))=b
*(*int32)(unsafe.Add(a,_consts[73]))=b
N= *(*int32)(unsafe.Add(a,_consts[74]))
O=Fn5271(m,N,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[75]))
R=Fn37926(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=28086136
U=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
V=0
*(*uint8)(unsafe.Add(a,_consts[76]))=uint8(V)
Fn10906(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[77]))=0
*(*uint8)(unsafe.Add(a,_consts[76]))=uint8(U)
if O!=0{goto d
}
f=0
e:g=f
goto c
d:f= -1
goto e
}
func Fn5306(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,G,b,s,H,h,I,t,J,K,L,i,j,k,l,N int32
var O,u,n,P,Q,R,S,T,o,v,w,x,y,U,V,W int32
var X,p,z,q,Y,Z,c,aa,d,ab,ac,ad,ae,A,B,af int32
var ag,g,C,D,ah,E,ai,e,aj int32
var ak,al,am,r,F,an int64
f=0
G=m.G0
b=G-288
m.G0=b
s= *_i32(a,uint32(l0)+28)
if s&-2!=2{goto g
}
h=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I==4{goto h
}
t=1
J=Fn11526(m,h,b+280,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto d
}
i=h
j=f
k=t
l=9
e:Fn11503(m,l,k,0,j,i)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c:m.G0=b+288
return
i:al= *_i64(a,uint32(b)+280)
if uint64(al)<=2{goto j
}
Fn11511(m,1,9266326,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto c
g:Fn11502(m,2,3)
a=m.M
H=m.ExcPending
if H==0{i=f
j=f
k=f
l=1
goto e
}
a:return
d:L=int32(*_u8(a,uint32(l0)+72))
if L==7{goto i
}
i=l0- -64
j=6
k=2
l=9
goto e
h:ak= *_i64(a,uint32(h))
*_i64(a,uint32(b)+280)=ak
goto d
j:O= *_i32(a,uint32(l0)+64)
u=0
*(*int32)(unsafe.Add(a,_consts[20]))=u
base.MemoryFill(m,b+152,u,int32(128))
n=2
am= *_i64(a,uint32(b)+280)
P=Fn5307(m,O,b+24,n,base.B2i32(am==2))
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{e=n
goto b
}
R= *_i32(a,uint32(b)+280)
S=Fn14127(m,R,b+24,b+152)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto k
}
p=3
if s==2{e=p
goto b
}
z=l0+80
q=Fn13254(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=int32(*_u8(a,uint32(l0)+88))
if Z==10{goto l
}
d=z
m:Fn13804(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=q
A=d
B=q
n:Fn13263(m,B)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=int32(*(*uint16)(unsafe.Add(a,_consts[78])))
if uint32(ag)<2{e=p
goto b
}
g=1
r=1
o:if uint32(g-1025)<=4294966271{goto p
}
C=1
D=g-C
ah=int32(*_u8(a,uint32(b+152+int32(uint32(D)>>3))))
E=int32(uint32(ah)>>(uint(D&7)%32))&C
q:if E==1{goto r
}
f:F=r+1
an=int64(*(*uint16)(unsafe.Add(a,_consts[78])))
if uint64(F)<uint64(an){g=g+1
r=F
goto o
}
e=p
b: *_i32(a,uint32(l1)+8)=e
goto c
k:o= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[79]))=o
v= *(*int32)(unsafe.Add(a,_consts[80]))
if v==0{goto s
}
x=v
t:if uint32(o)<=76{goto u
}
y=0
v:U=int32(*_u16(a,uint32(y<<1)+uint32(_consts[81])))
V= *_i32(a,uint32(x)+20)
W=Fn37851(m,U+26781896,V)
a=m.M
*_i32(a,uint32(b))=W
Fn10898(m,0,2,8635152,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=n
goto b
s:w=28255024
*(*int32)(unsafe.Add(a,_consts[80]))=w
x=w
goto t
u:y=o
goto v
w:ac=Fn11622(m,c,q)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac== -1{goto c
}
ae= *_i32(a,uint32(c)+8)
A=c+8
B=ae
goto n
l:c= *_i32(a,uint32(z))
aa= *_i32(a,uint32(c)+24)
if aa!=0{goto w
}
d=c+8
goto m
p: *(*int32)(unsafe.Add(a,_consts[20]))=28
E= -1
goto q
r:Fn11565(m,A,r)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto f
goto f
}
func Fn5379(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,A,b,d,B,g,C,p,D,E,h,F,q,G,H,i int32
var I,r,J,K,j,k,s,t,u,v,L,c,l,N,O,P int32
var Q,e,R,S,T,U,V,f,w,W,X,Y,Z,aa,x,ab int32
var y,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am int32
var n,an,ao,ap,aq,z,ar,as int64
o=0
n=0
A=m.G0
b=A-32
m.G0=b
*_i64(a,uint32(b)+24)=n
*_i64(a,uint32(b)+16)=n
*_i64(a,uint32(b)+8)=n
d= *_i32(a,uint32(l0)+28)
if 4<=uint32(d){goto g
}
if d==0{goto c
}
g=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==4{goto h
}
p=1
D=Fn11526(m,g,b+24,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{j=g
k=p
goto d
}
i:if d==1{goto c
}
h=l0- -64
F=int32(*_u8(a,uint32(l0)+72))
if F==4{goto j
}
q=2
G=Fn11526(m,h,b+16,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{j=h
k=q
goto d
}
k:if d!=3{goto c
}
i=l0+80
I=int32(*_u8(a,uint32(l0)+88))
if I==4{goto l
}
r=3
J=Fn11526(m,i,b+8,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto c
}
j=i
k=r
d:s=j
t=k
u=9
m:v=0
Fn11503(m,u,t,v,v,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+32
return
c:c= *_i32(a,uint32(l0)+16)
l=c-32
N= *_i32(a,uint32(l))
if N==0{goto n
}
e=c-88
R=int32(*(*uint16)(unsafe.Add(a,_consts[82])))
*_u16(a,uint32(e)+4)=uint16(R)
S= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(e))=S
T= *_i32(a,uint32(c-60))
aq= *_i64(a,uint32(b)+24)
U=Fn5380(m,T,aq,1,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto b
}
f=c-96
z= *_i64(a,uint32(b)+24)
if z&15==12{goto o
}
ah= *_i32(a,uint32(b)+16)
as= *_i64(a,uint32(b)+8)
ai=Fn5382(m,f,l1,base.I32_wrap_i64(z),ah,as,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto b
}
ak=Fn37990(m,e,9432357)
a=m.M
if ak!=0{goto p
}
e: *_i32(a,uint32(l1)+8)=2
goto b
g:Fn11502(m,0,3)
a=m.M
B=m.ExcPending
if B==0{s=o
t=o
u=1
goto m
}
a:return
h:an= *_i64(a,uint32(g))
*_i64(a,uint32(b)+24)=an
goto i
j:ao= *_i64(a,uint32(h))
*_i64(a,uint32(b)+16)=ao
goto k
l:ap= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=ap
goto c
n:O= *_i32(a,uint32(c)+16)
P= *_i32(a,uint32(O)+4)
*_i32(a,uint32(b))=P+20
Fn13876(m,0,9022203,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
o:w=Fn13254(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=w
X= *_i32(a,uint32(b)+16)
ar= *_i64(a,uint32(b)+8)
Y=Fn5381(m,f,X,ar,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto b
}
aa=int32(*_u8(a,uint32(l1)+9))
if aa==0{goto f
}
x= *_i32(a,uint32(l1))
ab= *_i32(a,uint32(x))
y=ab-1
*_i32(a,uint32(x))=y
if y!=0{goto f
}
ac= *_i32(a,uint32(l1))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f:ae=Fn37990(m,e,9432357)
a=m.M
if ae!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=2
goto b
q:af= *_i32(a,uint32(l))
Fn5343(m,af,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto r
p:al= *_i32(a,uint32(l))
Fn5343(m,al,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto e
goto e
}
func Fn5534(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,y,b,z,n,A,f,B,g,C,D,o,E,F,e,p int32
var G,H,h,q,r,I,s,t,J,K,L,N,O,i,c,P int32
var Q,R,S,T,U,V,u,W,v,w,j,X,k,Y,Z,aa int32
var ab int32
var d,x,ac int64
l=0
d=0
y=m.G0
b=y-80
m.G0=b
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i32(a,uint32(b)+24)=l
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=l
if z!=2{goto d
}
g=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==6{goto e
}
o=Fn11520(m,g,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if o!=0{e=o
goto c
}
Fn11503(m,9,1,0,4,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+80
return
d:n=2
Fn11502(m,n,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
B=m.ExcPending
if B==0{goto b
}
a:return
c:p=l0- -64
G=Fn11608(m,p,b+32,b+8,b+4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto f
}
s= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(s-8))
J= *_i32(a,uint32(t)+60)
if J==0{goto g
}
i= *_i32(a,uint32(t)+4)
c=Fn11470(m,1,28)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(i))
R=Fn23107(m,Q,e+20,c,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto h
}
Fn11603(m,b+8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn11415(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e:D= *_i32(a,uint32(g))
e=D
goto c
f:h= *_i32(a,uint32(b)+4)
if h!=0{goto i
}
q=9
j:if h!=0{goto k
}
r=12
l:Fn11503(m,q,2,h,r,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
i:q=2
goto j
k:r=0
goto l
g:K= *_i32(a,uint32(s)+16)
L= *_i32(a,uint32(K)+4)
*_i32(a,uint32(b))=L+20
Fn13876(m,0,9022203,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn11603(m,b+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
h:T=int32(*_u8(a,uint32(e)+4))
if T&64==0{goto m
}
n: *_i32(a,uint32(c)+4)=e
x= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=x
ac= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+16)=ac
V= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+24)=V
if base.I32_wrap_i64(x)==28090144{goto o
}
p:j= *_i32(a,uint32(c)+20)
if j!=0{goto q
}
r:k= *_i32(a,uint32(c)+24)
if k!=0{goto s
}
t:Z= *_i32(a,uint32(i)+24)
*_i32(a,uint32(i)+24)=c
*_i32(a,uint32(c))=Z
*_i32(a,uint32(l1)+8)=3
goto b
m:U= *_i32(a,uint32(e))
*_i32(a,uint32(e))=U+1
goto n
o:u=Fn11446(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
v=c+8
w= *_i32(a,uint32(v))
base.MemoryCopy(m,u,w,int32(156))
*_i32(a,uint32(w)+8)=0
*_i32(a,uint32(v))=u
goto p
q:X= *_i32(a,uint32(j))
*_i32(a,uint32(j))=X+1
goto r
s:Y= *_i32(a,uint32(k))
*_i32(a,uint32(k))=Y+1
goto t
}
func Fn5657(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,c,t,n,O,P,u,Q,R,v,S,e,T,f,b,U int32
var V,g,W,w,X,o,p,x,y,z,h,A,i,B,Y,q int32
var Z,aa,ab,r,ac,ad,C,ae,af,D,ag,E,F,ah,j,G int32
var H,ai,aj,I,s,ak,al,am,J,an,ao,ap,aq,k,ar,as int32
var K,d,at,l,L,au int32
N=m.G0
c=N-16
m.G0=c
t= *_i32(a,uint32(l0)+28)
switch t{case 0:goto i
case 1:goto j
default:}
if uint32(t)<3{goto k
}
i:v=2
Fn11502(m,v,v)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=c+16
return
e:if k==0{goto l
}
K= *_i32(a,uint32(c)+12)
d=Fn11462(m,(K+27)&-8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
l=K-1
*_i32(a,uint32(d)+16)=l
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
L=d+20
if l!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
au=0
*_u8(a,uint32(l+L))=uint8(au)
Fn38023(m,k)
a=m.M
goto b
o:J=0
an= *_i32(a,uint32(j)+16)
ao=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
ap=Fn36685(m,J,j+20,an,c+12,ao,J)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
k=ap
goto e
f:ak= *_i32(a,uint32(s)+16)
al=Fn36684(m,I,s+20,ak,c+12)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
k=al
goto e
g:G= *(*int32)(unsafe.Add(a,_consts[85]))
H=0
Fn10898(m,H,8192,9042920,H)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if G==0{goto o
}
aj= *_i32(a,uint32(G-16))
I=aj
s=j
goto f
k:f=l0+48
b= *(*int32)(unsafe.Add(a,_consts[86]))
U=int32(*_u8(a,uint32(l0)+56))
if U==8{goto p
}
q=b
q:if q==0{goto r
}
aa= *_i32(a,uint32(q)+4)
Fn11503(m,3,1,aa+20,0,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
j:n=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==6{goto s
}
u=Fn11520(m,n,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if u!=0{j=u
goto g
}
Fn11503(m,9,1,0,4,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
s:P= *_i32(a,uint32(n))
j=P
goto g
a:return
c:r=l0- -64
ac=int32(*_u8(a,uint32(l0)+72))
if ac==6{goto t
}
C=Fn11520(m,r,2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if C!=0{D=C
goto h
}
Fn11503(m,9,2,0,4,r)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
p:if b==0{goto c
}
V= *_i32(a,uint32(f))
g= *_i32(a,uint32(V)+16)
if g==b{goto c
}
W=int32(*_u8(a,uint32(b)+16))
if W&1!=0{goto u
}
z=g
v:h= *_i32(a,uint32(z)+8)
A=base.B2i32(h==b)
if h==b{i=A
goto d
}
if h!=0{z=h
goto v
}
i=A
d:B=i
w:if B!=0{goto c
}
Y= *(*int32)(unsafe.Add(a,_consts[86]))
q=Y
goto q
u:w= *_i32(a,uint32(g)+312)
if w==0{goto x
}
X= *_i32(a,uint32(g)+328)
o=X
p=w-1
y:x= *_i32(a,uint32(o))
y=base.B2i32(x==b)
if x==b{i=y
goto d
}
if p!=0{o=o+4
p=p-1
goto y
}
i=y
goto d
x:B=0
goto w
r:Fn11503(m,9,1,0,18,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
h:ag= *_i32(a,uint32(f))
E= *_i32(a,uint32(ag-16))
if E!=0{I=E
s=D
goto f
}
F=0
Fn13876(m,F,9048978,F)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
t:ad= *_i32(a,uint32(r))
D=ad
goto h
l:ar= *_i32(a,uint32(l0)+28)
Fn11511(m,ar,8911768,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
m:base.MemoryCopy(m,L,k,l)
goto n
}
func Fn5994(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,aC,b,q,aD,r,P,Q,aE,aF,i,s,aG,R,aH,aI int32
var t,u,v,w,aJ,aK,aL,S,x,y,g,z,h,A,B,C int32
var D,E,F,G,H,T,U,V,W,X,aM,c,Y,aN,j,Z int32
var e,aa,ab,aO,ac,I,ad,ae,k,af,ag,aP,l,ah,ai,aQ int32
var aj,ak,aR,J,al,d,K,aS,am,an,n,aT,ao,ap,f,aq int32
var L,aU,ar,o,as,at,N,au,av,aV,p,aw,ax,aW,ay,aX int32
var aY int32
var az,aZ,aA,a0,aB int64
O=0
az=0
aC=m.G0
b=aC-16
m.G0=b
*_i64(a,uint32(b)+8)=az
*_i64(a,uint32(b))=az
q= *_i32(a,uint32(l0)+28)
if 3<=uint32(q){goto j
}
if q==0{goto k
}
r=l0+48
P=int32(*_u8(a,uint32(l0)+56))
if P!=4{goto l
}
aZ= *_i64(a,uint32(r))
*_i64(a,uint32(b)+8)=aZ
i=0
c:if q!=2{goto d
}
s=l0- -64
aG=int32(*_u8(a,uint32(l0)+72))
if aG==4{goto m
}
R=2
aH=Fn11526(m,s,b,R)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto n
}
t=0
u=s
v=R
w=9
e:Fn11503(m,w,v,0,t,u)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
o:m.G0=b+16
return
f:aY=1
*(*uint8)(unsafe.Add(a,_consts[87]))=uint8(aY)
goto o
g:S= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[88]))=S
y=S
z=4
A=27993016
C=1
x=y
g=z
h=A
B=C
p:D=30
E=1812433253
F=g+(int32(uint32(x)>>(uint(D)%32))^x)*E-3
*_i32(a,uint32(h-12))=F
G=g+(int32(uint32(F)>>(uint(D)%32))^F)*E-2
*_i32(a,uint32(h-8))=G
H=g+(int32(uint32(G)>>(uint(D)%32))^G)*E-1
*_i32(a,uint32(h-4))=H
if g!=624{goto q
}
V=27992992
*(*int32)(unsafe.Add(a,_consts[89]))=624
W=0
X= *(*int32)(unsafe.Add(a,_consts[88]))
aM= *(*int32)(unsafe.Add(a,_consts[90]))
if aM!=0{goto r
}
c=W
Y=X
s:aN= *_i32(a,uint32(c)+uint32(_consts[91]))
j= *_i32(a,uint32(c)+uint32(_consts[92]))
Z=1
*_i32(a,uint32(c)+uint32(_consts[88]))=aN^int32(uint32(j&2147483646|Y&-2147483648)>>(uint(Z)%32))^(0-j&Z)&-1727483681
if c==904{goto t
}
aR= *_i32(a,uint32(c)+uint32(_consts[93]))
J= *_i32(a,uint32(c)+uint32(_consts[94]))
al=1
*_i32(a,uint32(c)+uint32(_consts[92]))=aR^int32(uint32(J&2147483646|j&-2147483648)>>(uint(al)%32))^(0-J&al)&-1727483681
c=c+8
Y=J
goto s
b:Fn5958(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto f
u: *(*int32)(unsafe.Add(a,_consts[90]))=1
Fn13870(m,8192,9045075,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if i==0{goto g
}
goto b
d: *(*int32)(unsafe.Add(a,_consts[90]))=0
if i!=0{goto b
}
goto g
h:if aB==1{goto u
}
goto d
n:a0= *_i64(a,uint32(b))
aB=a0
goto h
j:Fn11502(m,0,2)
a=m.M
aD=m.ExcPending
if aD==0{t=0
u=O
v=O
w=1
goto e
}
a:return
k: *(*int32)(unsafe.Add(a,_consts[90]))=0
goto b
v:aE=Fn11526(m,r,b+8,1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto w
}
i=0
goto c
l:Q=1
if P!=Q{goto v
}
*_i64(a,uint32(b)+8)=0
i=1
goto c
w:t=1
u=r
v=Q
w=9
goto e
m:aA= *_i64(a,uint32(s))
*_i64(a,uint32(b))=aA
aB=aA
goto h
q:T=(int32(uint32(H)>>30)^H)*1812433253
*_i32(a,uint32(h))=g+T
U=4
y=T+(B+3)
z=g+U
A=h+16
C=B+U
x=y
g=z
h=A
B=C
goto p
i: *(*int32)(unsafe.Add(a,_consts[89]))=0
goto f
r:d=W
K=X
x:aS= *_i32(a,uint32(d)+uint32(_consts[91]))
am=0
an=1
n= *_i32(a,uint32(d)+uint32(_consts[92]))
*_i32(a,uint32(d)+uint32(_consts[88]))=aS^(am-K&an)&-1727483681^int32(uint32(n&2147483646|K&-2147483648)>>(uint(an)%32))
if base.B2i32(d==904)==am{goto y
}
f=V+d-896
aq= -396
L=n
z:aU= *_i32(a,uint32(f))
ar=0
o=1
as= -1727483681
at=f+912
N= *_i32(a,uint32(at))
au=2147483646
av= -2147483648
*_i32(a,uint32(f+908))=aU^(ar-L&o)&as^int32(uint32(N&au|L&av)>>(uint(o)%32))
aV= *_i32(a,uint32(f+4))
p= *_i32(a,uint32(f+916))
*_i32(a,uint32(at))=aV^(ar-N&o)&as^int32(uint32(p&au|N&av)>>(uint(o)%32))
aw=f+8
ax=aq+2
if ax!=0{f=aw
aq=ax
L=p
goto z
}
aW= *_i32(a,uint32(aw))
ay=1
aX= *(*int32)(unsafe.Add(a,_consts[88]))
*_i32(a,uint32(f+916))=aW^(0-p&ay)&-1727483681^int32(uint32(aX&2147483646|p&-2147483648)>>(uint(ay)%32))
goto i
t:e=V+c-896
aa= -396
ab=j
A:aO= *_i32(a,uint32(e))
ac=e+912
I= *_i32(a,uint32(ac))
ad=2147483646
ae= -2147483648
k=1
af=0
ag= -1727483681
*_i32(a,uint32(e+908))=aO^int32(uint32(I&ad|ab&ae)>>(uint(k)%32))^(af-I&k)&ag
aP= *_i32(a,uint32(e+4))
l= *_i32(a,uint32(e+916))
*_i32(a,uint32(ac))=aP^int32(uint32(l&ad|I&ae)>>(uint(k)%32))^(af-l&k)&ag
ah=e+8
ai=aa+2
if ai!=0{e=ah
aa=ai
ab=l
goto A
}
aQ= *_i32(a,uint32(ah))
aj= *(*int32)(unsafe.Add(a,_consts[88]))
ak=1
*_i32(a,uint32(e+916))=aQ^int32(uint32(aj&2147483646|l&-2147483648)>>(uint(ak)%32))^(0-aj&ak)&-1727483681
goto i
y:aT= *_i32(a,uint32(d)+uint32(_consts[93]))
ao=1
ap= *_i32(a,uint32(d)+uint32(_consts[94]))
*_i32(a,uint32(d)+uint32(_consts[92]))=aT^(0-n&ao)&-1727483681^int32(uint32(ap&2147483646|n&-2147483648)>>(uint(ao)%32))
d=d+8
K=ap
goto x
}
func Fn6404(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,J,b,h,K,j,L,N,p,q,O,r,s,t,u,v int32
var P,k,l,Q,w,R,S,n,T,x,U,V,y,z,A,B int32
var C,W,c,D,X,E,Y,Z,aa,ab,ac,ad,ae,af,ag,F int32
var G,d,e,f,g,ah,H int32
var I,o,ai,aj,ak,al int64
i=0
I=0
J=m.G0
b=J-32
m.G0=b
*_i64(a,uint32(b)+24)=I
*_i64(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+8)=i
*_i64(a,uint32(b))=I
h= *_i32(a,uint32(l0)+28)
if uint32(h-6)<=4294967291{goto h
}
j=l0+48
L=int32(*_u8(a,uint32(l0)+56))
if L==6{goto i
}
p=1
q=Fn11520(m,j,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if q!=0{r=q
goto d
}
d=j
e=4
f=p
g=9
c:Fn11503(m,g,f,0,e,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
H= -1
j:m.G0=b+32
return H
h:Fn11502(m,2,5)
a=m.M
K=m.ExcPending
if K==0{d=i
e=0
f=i
g=1
goto c
}
a:return 0
d:s=int32(*_u8(a,uint32(l0)+72))
if s==3{o=1
goto e
}
t=2
if s!=t{goto k
}
o=0
e:k=0
if h==2{c=k
goto b
}
l=l0+80
Q=int32(*_u8(a,uint32(l0)+88))
if Q==4{goto l
}
w=3
R=Fn11526(m,l,b+24,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{F=l
G=w
goto f
}
m:if uint32(h)<4{c=k
goto b
}
n=l0+96
T=int32(*_u8(a,uint32(l0)+104))
if T==4{goto n
}
x=4
U=Fn11526(m,n,b+16,x)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{F=n
G=x
goto f
}
o:if h!=5{c=k
goto b
}
y=int32(*_u8(a,uint32(l0)+120))
if y==3{c=1
goto b
}
z=2
if y!=z{goto p
}
c=0
b:D=2
X= *_i32(a,uint32(l0)+28)
if uint32(D)<uint32(X){goto q
}
E=D
r:Fn6483(m,b,E|c,9210957,6)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn6526(m,b,r,l1,l4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn6521(m,b,o)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+28)
if 3<=uint32(ab){goto s
}
t:if c!=0{goto u
}
g:af= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=af
ag= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=ag
H=0
goto j
i:N= *_i32(a,uint32(j))
r=N
goto d
k:u=l0- -64
v=Fn11523(m,u,2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if v!=2{o=base.I64_extend_i32_u(base.B2i32(v!=0))
goto e
}
d=u
e=2
f=t
g=9
goto c
f:d=F
e=0
f=G
g=9
goto c
l:ai= *_i64(a,uint32(l))
*_i64(a,uint32(b)+24)=ai
goto m
n:aj= *_i64(a,uint32(n))
*_i64(a,uint32(b)+16)=aj
goto o
v:c=base.B2i32(C!=0)
goto b
p:A=5
B=l0+112
C=Fn11523(m,B,A)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if C!=2{goto v
}
d=B
e=z
f=A
g=9
goto c
q:E=4
goto r
s:ak= *_i64(a,uint32(b)+24)
Fn6521(m,b,ak)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
al= *_i64(a,uint32(b)+16)
Fn6521(m,b,al)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto t
u:Fn6484(m,b,9193539,3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto g
goto g
}
func Fn6484(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var L,b,s,N,t,O,P,Q,f,u,R,v,S,g,T,h int32
var U,V,w,i,W,j,c,x,X,y,Y,Z,aa,k,z,l int32
var A,ab,ac,ad,ae,n,B,af,o,C,ag,ah,ai,aj,p,D int32
var q,E,ak,al,am,an,r,F,ao int32
var G,d,H,I,e,J,K int64
L=m.G0
b=L-32
m.G0=b
s= *_i32(a,uint32(l0))
if s!=0{goto c
}
d:Fn13748(m,l0,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(l0)+4)
f=Q
u=P
e: *_i32(a,uint32(l0)+4)=f+1
R=36
*_u8(a,uint32(f+u))=uint8(R)
v=b+31
G=base.I64_extend_i32_s(l2)
if l2<0{goto f
}
V=0
*_u8(a,uint32(b)+31)=uint8(V)
w=v
e=G
g:i=w-1
J=10
K=base.I64_div_u_s(e,J)
W=base.I32_wrap_i64(e-K*J)|48
*_u8(a,uint32(i))=uint8(W)
if 9<uint64(e){w=i
e=K
goto g
}
j=i
h:c=v-j
x= *_i32(a,uint32(l0))
if x!=0{goto i
}
j:Fn13748(m,l0,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(l0)+4)
k=aa
z=Z
k:if c!=0{goto l
}
m:l=c+k
*_i32(a,uint32(l0)+4)=l
A= *_i32(a,uint32(l0))
if A!=0{goto n
}
o:Fn13748(m,l0,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(l0)+4)
n=ae
B=ad
p:af=2573
*_u16(a,uint32(n+B))=uint16(af)
o=n+2
*_i32(a,uint32(l0)+4)=o
C= *_i32(a,uint32(l0))
if C!=0{goto q
}
r:Fn13748(m,l0,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(l0)+4)
p=aj
D=ai
s:if l2!=0{goto t
}
u:q=l2+p
*_i32(a,uint32(l0)+4)=q
E= *_i32(a,uint32(l0))
if E!=0{goto v
}
b:Fn13748(m,l0,2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(l0)+4)
r=an
F=am
w:ao=2573
*_u16(a,uint32(r+F))=uint16(ao)
*_i32(a,uint32(l0)+4)=r+2
m.G0=b+32
return
c:N= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+4)
if 1<uint32(N-t){f=t
u=s
goto e
}
goto d
a:return
f:S=0
*_u8(a,uint32(b)+31)=uint8(S)
g=b+30
d=0-G
x:H=10
I=base.I64_div_u_s(d,H)
T=base.I32_wrap_i64(d-I*H)|48
*_u8(a,uint32(g))=uint8(T)
h=g-1
if 9<uint64(d){g=h
d=I
goto x
}
U=45
*_u8(a,uint32(h))=uint8(U)
j=h
goto h
i:X= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(X-y){k=y
z=x
goto k
}
goto j
l:base.MemoryCopy(m,k+z,j,c)
goto m
n:ab= *_i32(a,uint32(l0)+8)
if 2<uint32(ab-l){n=l
B=A
goto p
}
goto o
q:ag= *_i32(a,uint32(l0)+8)
if uint32(l2)<uint32(ag-o){p=o
D=C
goto s
}
goto r
t:base.MemoryCopy(m,p+D,l1,l2)
goto u
v:ak= *_i32(a,uint32(l0)+8)
if 2<uint32(ak-q){r=q
F=E
goto w
}
goto b
goto b
}
func Fn6502(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,c,w,x,y,z,j,A,B,l,C,n,D,E,o,e int32
var F,G,p,d,H,b,I,J,K,L,f,N,q,O,P,Q int32
var g,R,r,S,T,U,V,h,W,s,X,Y,Z,k,aa,t int32
var ab,ac,u,i int64
var ad float64
v=m.G0
c=v-16
m.G0=c
w= *_i32(a,uint32(l0)+112)
if w==0{goto g
}
h:y=int32(*_u8(a,uint32(l0)+116))
if y!=1{goto c
}
if 510<uint32(l2-1){goto c
}
z=int32(*_i8(a,uint32(l1)))
if 57<z{goto d
}
j=0
A=Fn13637(m,l1,l2,c+8,c,j,j,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
switch A-4{case 0:goto i
case 1:goto j
default:}
d:D= *_i32(a,uint32(l0)+120)
if D!=2{goto e
}
E=m.G0
o=48
e=E-o
m.G0=e
F=Fn14975(m,e,l1,l2,0)
a=m.M
G= *_i32(a,uint32(e)+20)
ac= *_i64(a,uint32(e))
m.G0=e+o
if G!=1{goto k
}
u=0
l:if F!=0{goto m
}
i=u
n:if 2147483647<uint64(i){goto e
}
p=base.I32_wrap_i64(i)
d=Fn11462(m,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=Fn14978(m,d,p,l1,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if base.B2i32(base.B2i32(4294967176<uint32(b))==0)&base.B2i32(i==base.I64_extend_i32_u(b))!=0{goto o
}
Fn11415(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e:K=Fn6593(m,l0,l1,l2,l3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto b
}
if uint32(l2)<2{goto p
}
f=Fn11465(m,l2,1,24)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(f)+16)=l2
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
q=f+20
if l2!=0{goto q
}
r:O=0
*_u8(a,uint32(l2+q))=uint8(O)
k=f
s: *_i32(a,uint32(l3))=k
aa= *_i32(a,uint32(k)+4)
if aa&64!=0{goto t
}
t=262
u: *_i32(a,uint32(l3)+8)=t
b:m.G0=c+16
return
c:if l2!=0{goto d
}
l= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(l3))=l
C= *_i32(a,uint32(l)+4)
if C&64!=0{goto v
}
n=262
w: *_i32(a,uint32(l3)+8)=n
goto b
g:x= *_i32(a,uint32(l0)+120)
if x==0{goto c
}
goto h
j: *_i32(a,uint32(l3)+8)=5
ad= *_f64(a,uint32(c))
*_f64(a,uint32(l3))=ad
goto b
i: *_i32(a,uint32(l3)+8)=4
ab= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l3))=ab
goto b
a:return
v:n=6
goto w
p:Y=int32(*_u8(a,uint32(l1)))
Z= *_i32(a,uint32(Y<<2)+uint32(_consts[95]))
k=Z
goto s
o:P=Fn6593(m,l0,d,b,l3)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto x
}
y:Fn11415(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
k:u=ac
goto l
m:i= -2
goto n
q:base.MemoryCopy(m,q,l1,l2)
goto r
x:if 2<=uint32(b){goto z
}
if b==0{goto A
}
U=int32(*_u8(a,uint32(d)))
V= *_i32(a,uint32(U<<2)+uint32(_consts[95]))
h=V
f: *_i32(a,uint32(l3))=h
W= *_i32(a,uint32(h)+4)
if W&64!=0{goto B
}
s=262
C: *_i32(a,uint32(l3)+8)=s
goto y
z:g=Fn11465(m,b,1,24)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(g)+16)=b
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
r=g+20
if b!=0{goto D
}
E:S=0
*_u8(a,uint32(r+b))=uint8(S)
h=g
goto f
D:base.MemoryCopy(m,r,d,b)
goto E
A:T= *(*int32)(unsafe.Add(a,_consts[21]))
h=T
goto f
B:s=6
goto C
t:t=6
goto u
}
func Fn6970(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,Y,b,e,Z,x,c,d,y,z,l,n,o,p,A,B int32
var C,h,i,aa,ab,D,E,ac,F,q,ad,ae,j,af,G,k int32
var f,r,H,I,J,ag,K,L,N,O,P,s,Q,R,S,T int32
var ah,U,t,V,u,ai,g,aj,v,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,W,av int32
var aw,X int64
var ax,ay float64
_,_=aa,at
w=0
Y=m.G0
b=Y-1056
m.G0=b
e=Fn11470(m,l2,4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if l2!=0{goto d
}
e:Fn11415(m,e)
a=m.M
av=m.ExcPending
if av==0{m.G0=b+1056
return
}
a:return
d:x=l2&7
if 8<=uint32(l2){goto f
}
n=w
g:o=n
p=e+n<<2
A=x
h: *_i32(a,uint32(p))=o
B=1
C=A-B
if C!=0{o=o+B
p=p+4
A=C
goto h
}
i:if 2<=l2{goto j
}
k:F=l2
q=e
l:ad= *_i32(a,uint32(q))
ae= *_i32(a,uint32(l1+ad<<2))
j=ae+20
af=Fn37997(m,j)
a=m.M
G=Fn37984(m,j,58,af+1)
a=m.M
k=G+1
b:f=k+1
r=int32(*_i8(a,uint32(k)))
H=r&255
if H==32{k=f
goto b
}
if 4294967290<uint32(r-14){k=f
goto b
}
I=1
switch H-43{case 0:J=I
goto c
default:case 2:goto m
}
K=f-1
L=r
N=I
n:O=0
P=L-48
if uint32(P)<=9{goto o
}
t=O
p:if N!=0{goto q
}
V=t
r:u= *_i32(a,uint32(l0))
ax= *_f64(a,uint32(u)+24)
ay= *_f64(a,uint32(u)+32)
ai=int32(*_u8(a,uint32(u)+92))
g=Fn6589(m,j,G-j,V,ax,ay,ai,0,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
v= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(v)+4)
*_i32(a,uint32(g)+4)=ak
al= *_i32(a,uint32(v)+16)
am= *_i32(a,uint32(v)+20)
Fn6479(m,g,al,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(g)+8)
ap= *_i32(a,uint32(g)+12)
*_i32(a,uint32(b)+4)=ap
*_i32(a,uint32(b))=ao+20
aq=Fn11088(m,b+16,1024,8444626,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+1048)=13
*_i32(a,uint32(b)+1040)=g
at=Fn13293(m,as,b+16,aq,b+1040)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
W=F-1
if W!=0{F=W
q=q+4
goto l
}
goto e
f:c=w
d=e
s: *_i32(a,uint32(d))=c
*_i32(a,uint32(d+28))=c+7
*_i32(a,uint32(d+24))=c+6
*_i32(a,uint32(d+20))=c+5
y=4
*_i32(a,uint32(d+16))=c+y
*_i32(a,uint32(d+12))=c+3
z=8
*_i32(a,uint32(d+z))=c+2
*_i32(a,uint32(d+y))=c+1
l=c+z
if l!=l2&-8{c=l
d=d+32
goto s
}
if x==0{goto i
}
n=l
goto g
j:h=l2<<2+e-4
i=l2
t:aa=28255512
aw= *(*int64)(unsafe.Add(a,_consts[96]))
X=aw*6364136223846793005+1
*(*int64)(unsafe.Add(a,_consts[96]))=X
ab= *_i32(a,uint32(h))
D=2
E=e+base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(X)>>33))),float64(4.656612873077393e-10)),base.F64_convert_i32_u(i)))<<(uint(D)%32)
ac= *_i32(a,uint32(E))
*_i32(a,uint32(h))=ac
*_i32(a,uint32(E))=ab
if uint32(D)<uint32(i){h=h-4
i=i-1
goto t
}
goto k
c:ag=int32(*_i8(a,uint32(f)))
K=f
L=ag
N=J
goto n
m:J=0
goto c
o:s=K+1
Q=P
R=O
u:S=10
T=R*S-Q
ah=int32(*_i8(a,uint32(s)))
U=ah-48
if uint32(U)<uint32(S){s=s+1
Q=U
R=T
goto u
}
t=T
goto p
q:V=0-t
goto r
}
func Fn7196(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,D,E,c,l,F,G,n,H,I,o int32
var J,p,q,K,L,d,N,O,P,r,Q,e,s,R,f,g int32
var S,T,U,i,V,j,t,W,X,Y,k,u,Z,h,aa,ab int32
var v,ac,ad,ae,w,x int32
var af,ag int64
_,_=T,ad
y=m.G0
b=y-48
m.G0=b
z=1
*_u8(a,uint32(b)+39)=uint8(z)
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+40
*_i32(a,uint32(b)+4)=b+39
B=Fn11538(m,A,9600723,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto b
}
D=int32(*_u8(a,uint32(b)+39))
if D==1{goto f
}
g:E= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(E-16))
if c==0{goto h
}
I=int32(*_u8(a,uint32(c)+19))
if I&1==0{goto c
}
o= *_i32(a,uint32(c)+216)
if o==0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[97]))
p= *_i32(a,uint32(J+o))
if p!=0{goto i
}
j:K=Fn11541(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=K
d:N= *_i32(a,uint32(d)+24)
if N==0{goto k
}
O=Fn13254(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=O
r= *_i32(a,uint32(d)+20)
if r==0{goto b
}
Q= *_i32(a,uint32(d)+16)
e=Q
s=r<<5
l:R=int32(*_u8(a,uint32(e+8)))
if R==0{goto e
}
af= *_i64(a,uint32(b)+40)
f= *_i32(a,uint32(e))
ag=int64(*_u32(a,uint32(f)+12))
if af&ag==0{goto e
}
g= *_i32(a,uint32(e+24))
S= *(*int32)(unsafe.Add(a,_consts[98]))
T=Fn11547(m,b+16,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i= *_i32(a,uint32(b)+16)
*_i32(a,uint32(i-8))=7
*_i32(a,uint32(i-16))=f
V= *_i32(a,uint32(f)+24)
*_i32(a,uint32(i-12))=V
j= *_i32(a,uint32(b)+16)
*_i32(a,uint32(j)+32)=g
t=6
W=int32(*_u8(a,uint32(g)+4))
if W&64==0{goto m
}
k=j
u=t
n: *_i32(a,uint32(j)+40)=u
Z= *_i32(a,uint32(f)+24)
h= *_i32(a,uint32(Z)+4)
*_i32(a,uint32(k)+48)=h
aa=int32(*_u8(a,uint32(h)+4))
if aa&64!=0{goto o
}
ab= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ab+1
v=262
p: *_i32(a,uint32(k)+56)=v
ac= *_i32(a,uint32(l1))
ad=Fn13302(m,ac,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e:w=32
x=s-w
if x!=0{e=e+w
s=x
goto l
}
b:m.G0=b+48
return
a:return
f: *_i64(a,uint32(b)+40)=7
goto g
h:l= *(*int32)(unsafe.Add(a,_consts[99]))
if l!=0{goto q
}
r:n=0
Fn13876(m,n,8521472,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
q:F= *_i32(a,uint32(l)+16)
G= *(*int32)(unsafe.Add(a,_consts[100]))
if F==G{goto b
}
goto r
c:d=c+160
goto d
i:q= *_i32(a,uint32(p)+4)
if q!=0{d=q
goto d
}
goto j
k: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
m:X= *_i32(a,uint32(g))
*_i32(a,uint32(g))=X+1
Y= *_i32(a,uint32(b)+16)
k=Y
u=262
goto n
o:v=t
goto p
}
func Fn7461(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,c,ao,ap,S,p,d,aq,x,ar,y,z,A,T,as,U int32
var i,q,at,B,C,D,V,au,W,j,X,av,Y,r,e,aw int32
var E,ax,F,G,H,Z,ay,aa,k,s,az,I,J,K,ab,aA int32
var ac,l,ad,ae,t,f,aB,u,aC,L,N,O,af,aD,ag,n int32
var ah,ai,v,g,aE,w,aF,P,Q,R,aj,aG,ak,o,al,b int32
var am,aH,an int32
h= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(l0)+20)
ao= *_i32(a,uint32(l0)+28)
switch ao-1{case 0:goto m
default:case 2:goto n
}
o:if l1==0{goto b
}
if h!=0{goto p
}
ae=8
q:if c!=0{goto r
}
t=0
s:f=l1
t:aB= *_i32(a,uint32(f)+4)
if aB!=1{goto k
}
u= *_i32(a,uint32(f)+36)
if c==0{goto u
}
if u==0{goto k
}
v:L= *_i32(a,uint32(u+ae))
if L==t{goto w
}
if L==0{goto x
}
if t==0{goto y
}
N=L
O=t
z:af=int32(*_u8(a,uint32(N)))
aD=int32(*_u8(a,uint32(O)))
if af!=aD{goto A
}
ag=1
if af!=0{N=N+ag
O=O+ag
goto z
}
n=1
c:if n!=0{b=f
goto a
}
k:ah= *_i32(a,uint32(f)+24)
if ah!=0{f=ah
goto t
}
b:an=0
B:return an
a:if l2==0{an=b
goto B
}
am=0
Fn7466(m,l0,b,l0+32,am,am,c,h)
a=m.M
aH=m.ExcPending
if aH!=0{goto C
}
return b
D:if l1==0{goto b
}
if h!=0{goto E
}
ai=8
F:if c!=0{goto G
}
v=0
H:g=l1
I:aE= *_i32(a,uint32(g)+4)
if aE!=2{goto l
}
w= *_i32(a,uint32(g)+36)
if c==0{goto J
}
if w==0{goto l
}
K:P= *_i32(a,uint32(w+ai))
if P==v{goto L
}
if P==0{goto M
}
if v==0{goto N
}
Q=P
R=v
O:aj=int32(*_u8(a,uint32(Q)))
aG=int32(*_u8(a,uint32(R)))
if aj!=aG{goto P
}
ak=1
if aj!=0{Q=Q+ak
R=R+ak
goto O
}
o=1
d:if o!=0{b=g
goto a
}
l:al= *_i32(a,uint32(g)+24)
if al!=0{g=al
goto I
}
goto b
m:av= *_i32(a,uint32(l0)+16)
if av==0{goto o
}
if l1==0{goto b
}
if h!=0{goto Q
}
Y=8
R:if c!=0{goto S
}
r=0
T:e=l1
U:aw= *_i32(a,uint32(e)+4)
if aw!=1{goto i
}
E= *_i32(a,uint32(e)+8)
ax= *_i32(a,uint32(l0)+16)
F=ax+20
if E==F{goto V
}
if E==0{goto W
}
if F==0{goto X
}
G=E
H=F
Y:Z=int32(*_u8(a,uint32(G)))
ay=int32(*_u8(a,uint32(H)))
if Z!=ay{goto Z
}
aa=1
if Z!=0{G=G+aa
H=H+aa
goto Y
}
k=1
e:if k==0{goto i
}
s= *_i32(a,uint32(e)+36)
if c==0{goto aa
}
if s==0{goto i
}
ab:I= *_i32(a,uint32(s+Y))
if I==r{goto ac
}
if I==0{goto ad
}
if r==0{goto ae
}
J=I
K=r
af:ab=int32(*_u8(a,uint32(J)))
aA=int32(*_u8(a,uint32(K)))
if ab!=aA{goto ag
}
ac=1
if ab!=0{J=J+ac
K=K+ac
goto af
}
l=1
f:if l!=0{b=e
goto a
}
i:ad= *_i32(a,uint32(e)+24)
if ad!=0{e=ad
goto U
}
goto b
n:ap= *_i32(a,uint32(l0)+16)
if ap==0{goto D
}
if l1==0{goto b
}
if h!=0{goto ah
}
S=8
ai:if c!=0{goto aj
}
p=0
ak:d=l1
al:aq= *_i32(a,uint32(d)+4)
if aq!=2{goto j
}
x= *_i32(a,uint32(d)+8)
ar= *_i32(a,uint32(l0)+16)
y=ar+20
if x==y{goto am
}
if x==0{goto an
}
if y==0{goto ao
}
z=x
A=y
ap:T=int32(*_u8(a,uint32(z)))
as=int32(*_u8(a,uint32(A)))
if T!=as{goto aq
}
U=1
if T!=0{z=z+U
A=A+U
goto ap
}
i=1
g:if i==0{goto j
}
q= *_i32(a,uint32(d)+36)
if c==0{goto ar
}
if q==0{goto j
}
as:B= *_i32(a,uint32(q+S))
if B==p{goto at
}
if B==0{goto au
}
if p==0{goto av
}
C=B
D=p
aw:V=int32(*_u8(a,uint32(C)))
au=int32(*_u8(a,uint32(D)))
if V!=au{goto ax
}
W=1
if V!=0{C=C+W
D=D+W
goto aw
}
j=1
h:if j!=0{b=d
goto a
}
j:X= *_i32(a,uint32(d)+24)
if X!=0{d=X
goto al
}
goto b
ah:S=12
goto ai
aj:p=c+20
goto ak
am:i=1
goto g
an:i=0
goto g
ao:i=0
goto g
aq:i=0
goto g
ar:if q==0{b=d
goto a
}
at= *_i32(a,uint32(q)+12)
if at!=0{goto as
}
b=d
goto a
at:j=1
goto h
au:j=0
goto h
av:j=0
goto h
ax:j=0
goto h
Q:Y=12
goto R
S:r=c+20
goto T
V:k=1
goto e
W:k=0
goto e
X:k=0
goto e
Z:k=0
goto e
aa:if s==0{b=e
goto a
}
az= *_i32(a,uint32(s)+12)
if az==0{b=e
goto a
}
goto ab
ac:l=1
goto f
ad:l=0
goto f
ae:l=0
goto f
ag:l=0
goto f
p:ae=12
goto q
r:t=c+20
goto s
u:if u==0{b=f
goto a
}
aC= *_i32(a,uint32(u)+12)
if aC==0{b=f
goto a
}
goto v
w:n=1
goto c
x:n=0
goto c
y:n=0
goto c
A:n=0
goto c
E:ai=12
goto F
G:v=c+20
goto H
J:if w==0{b=g
goto a
}
aF= *_i32(a,uint32(w)+12)
if aF==0{b=g
goto a
}
goto K
L:o=1
goto d
M:o=0
goto d
N:o=0
goto d
P:o=0
goto d
C:return 0
}
func Fn7535(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,k,n,r,b,s,I,o,J,K,t,p,c,L,N,d int32
var O,u,v,w,x,y,P,l,Q,R,S,T,U,z,V,W int32
var q,e,f,X,A,Y,Z,aa,g,h,ab,B,ac,ad,C,i int32
var j,ae,D,af,E,F,G,ag,ah int32
H=m.G0
k=H-16
m.G0=k
*_i32(a,uint32(l0)+8)=1
if l2==0{goto b
}
n= *_i32(a,uint32(l2)+44)
if n==0{goto d
}
r=8991167
if n!=0{goto g
}
h:p=0
e:if p==0{goto d
}
*_i32(a,uint32(l0)+8)=1
b:m.G0=k+16
return l0
d:c= *_i32(a,uint32(l2)+12)
if c!=0{goto i
}
*_i32(a,uint32(l0)+8)=6
ah= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(l0))=ah
goto b
g:b=n
j:s= *_i32(a,uint32(b)+8)
if s==0{goto c
}
I=Fn37990(m,s,8796988)
a=m.M
if I!=0{goto c
}
o= *_i32(a,uint32(b)+36)
if o==0{goto k
}
J= *_i32(a,uint32(o)+8)
K=Fn37990(m,J,r)
a=m.M
if K==0{p=b
goto e
}
c:t= *_i32(a,uint32(b)+24)
if t!=0{b=t
goto j
}
goto h
k:if r|o!=0{goto c
}
p=b
goto e
i:L= *_i32(a,uint32(c)+4)
switch L-3{case 0:goto l
case 1:goto m
default:}
f:if l1!=0{goto n
}
G=8707918
o: *_i32(a,uint32(k))=G
Fn13870(m,1,8968961,k)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
m:ad= *_i32(a,uint32(c)+24)
if ad!=0{goto f
}
C= *_i32(a,uint32(c)+40)
i=Fn37997(m,C)
a=m.M
j=Fn11462(m,(i+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
D=j+20
if i!=0{goto p
}
q: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=j
af=0
*_u8(a,uint32(D+i))=uint8(af)
goto b
l:N= *_i32(a,uint32(c)+24)
if N!=0{goto f
}
d= *_i32(a,uint32(c)+40)
O= *(*int32)(unsafe.Add(a,_consts[101]))
if O!=0{goto r
}
g=Fn37997(m,d)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
B=h+20
if g!=0{goto s
}
t: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=h
ac=0
*_u8(a,uint32(g+B))=uint8(ac)
goto b
r:if d==0{goto u
}
u=Fn37997(m,d)
a=m.M
v=0
if v<u{goto v
}
w=v
w:x=w
x:y=Fn15089(m,d,x)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
l=Fn15087(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[101]))
S=Fn15128(m,R,l,y)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if 0<=S{goto y
}
V= *_i32(a,uint32(l2)+12)
W= *_i32(a,uint32(V)+40)
q=W
z:e=Fn37997(m,q)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
A=f+20
if e!=0{goto A
}
B: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=f
Y=0
*_u8(a,uint32(e+A))=uint8(Y)
Fn15092(m,l)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn15092(m,y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
u:x=0
goto x
v:w=u
goto w
a:return 0
y:if l==0{goto C
}
U= *_i32(a,uint32(l))
z=U
D:q=z
goto z
C:z=0
goto D
A:base.MemoryCopy(m,A,q,e)
goto B
s:base.MemoryCopy(m,B,d,g)
goto t
p:base.MemoryCopy(m,D,C,i)
goto q
n:E= *_i32(a,uint32(l1)+4)
if E!=0{goto E
}
F=8707918
F:G=F
goto o
E:F=E
goto F
}
func Fn7567(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,D,b,E,c,F,G,H,I,J,K,L,N,O,n,o int32
var P,Q,R,S,T,U,V,W,d,p,X,q,r,i,e,s int32
var Y,g,Z,t,u,j,k,l,v,w,x,aa,ab,y,z,A int32
var ac,ad,ae,af,ag,ah,ai,B,aj,ak,al,am,an,ao,ap,aq int32
var ar,f,as,at,C,au int32
_,_,_,_=G,N,af,aq
h=0
D=m.G0
b=D-32
m.G0=b
E= *_i32(a,uint32(l3)+32)
c=Fn15378(m,E,h,9205761,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn15399(m,l3,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if l1==0{goto c
}
I=int32(*_u8(a,uint32(l1)+8))
switch I-1{case 0:goto c
default:case 5:goto f
case 7:goto g
}
h:V=Fn13655(m,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=V
d: *_i32(a,uint32(b)+8)=d
p=6
X= *_i32(a,uint32(d)+4)
q=int32(uint32(X&64)>>(uint(p)%32))
if q!=0{goto i
}
r=262
j: *_i32(a,uint32(b)+16)=r
i=b+8
e=d
s=q
k:Y= *_i32(a,uint32(e)+16)
g=Fn11465(m,Y,2,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
t=0
u= *_i32(a,uint32(i))
j= *_i32(a,uint32(u)+16)
if j!=0{goto l
}
A=t
m:ac=0
*_u8(a,uint32(A+g))=uint8(ac)
ad=Fn15385(m,g,j<<1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn15399(m,c,ad)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn11415(m,g)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if s|base.B2i32(i!=b+8)!=0{goto e
}
ai= *_i32(a,uint32(e))
B=ai-1
*_i32(a,uint32(e))=B
if B!=0{goto e
}
Fn11415(m,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e:if l2!=1{goto b
}
ak= *_i32(a,uint32(l0)+4)
al= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+24)=0
Fn7537(m,c,al,ak,b+24)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+24)
ao=Fn7534(m,c,8991167)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn15420(m,c,ao,8922776,an+20)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f= *_i32(a,uint32(b)+24)
if f==0{goto b
}
as=int32(*_u8(a,uint32(f)+4))
if as&64!=0{goto b
}
at= *_i32(a,uint32(f))
C=at-1
*_i32(a,uint32(f))=C
if C!=0{goto b
}
Fn11415(m,f)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:m.G0=b+32
return c
a:return 0
g:n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(n)+16)
P=int32(*_u8(a,uint32(o)+19))
if P&16==0{goto h
}
Q= *_i32(a,uint32(o)+348)
if Q==0{goto n
}
T=Fn13655(m,n+48)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=T
goto d
c:if l2!=1{goto b
}
K=Fn7534(m,c,8991167)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn15420(m,c,K,8796988,8879606)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
f:J= *_i32(a,uint32(l1))
i=l1
e=J
s=h
goto k
n:Fn13880(m,8726849,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[21]))
d=S
goto d
i:r=p
goto j
l:k=t
l=0
o:v=k+g
w=1
x=int32(*_u8(a,uint32(l+(u+20))))
aa=int32(*_u8(a,uint32(x&15)+uint32(_consts[102])))
*_u8(a,uint32(v+w))=uint8(aa)
ab=int32(*_u8(a,uint32(int32(uint32(x)>>4))+uint32(_consts[102])))
*_u8(a,uint32(v))=uint8(ab)
y=k+2
z=l+w
if uint32(z)<uint32(j){k=y
l=z
goto o
}
A=y
goto m
}
func Fn7966(m*base.Module,l0 int32,l1 int32){a:=m.M
var b3,g,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,t,cf,U int32
var V,W,cg,b,as,X,at,ag,ch,au,ci,av,aw,ax,cj,ck int32
var ay,az,aA,aB,cl,aC,aD,ah,r,aE,ai,aF,s,aG,aj,aH int32
var ak,aI,aJ,aK,aL,aM,al,aN,aO,aP,aQ,aR,aS,aT,aU,am int32
var an,aV,aW,cm,L,u,cn,Y,co,cp,cq,aX,cr int32
var q,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG int64
var cH,v,h,cI,cJ,o,ao,aY,d,aZ,c,w,cK,x,e,y int64
var i,cL,p,cM,z,A,j,cN,cO,B,k,cP,Z,C,l,cQ int64
var cR,N,D,n,a0,a1,f,cS,cT,a2,a3,a4,a5,a6,a7,cU int64
var cV,O,a8,a9,ba,bb,E,cW,cX,bc,bd,be,bf,F,bg,bh int64
var bi,bj,cY,cZ,bk,bl,bm,bn,G,H,bo,bp,bq,br,c0,c1 int64
var c2,bs,bt,I,bu,bv,bw,bx,by,bz,J,c3,c4,c5,bA,bB int64
var bC,bD,c6,c7,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP int64
var bQ,bR,bS,ap,K,aa,c8,P,bT,c9,da,bU,aq,db,ab,dc int64
var bV,bW,dd,Q,bX,de,df,bY,bZ,dg,R,dh,b0,di,b1,dj int64
var ac,dk,dl,S,dm,dn,do,ad,dp,dq,ae,dr,ds,T,dt,du int64
var dv,af,dw,dx,b2,ar,dy,dz,dA,dB,dC,dD,dE,dF int64
b3=m.G0
g=b3-32
m.G0=g
b4= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(g)+12)=g+16
*_i32(a,uint32(g)+8)=g+24
*_i32(a,uint32(g)+4)=g+20
*_i32(a,uint32(g))=g+28
b5=Fn11538(m,b4,8549570,g)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5== -1{goto c
}
b9= *_i32(a,uint32(g)+20)
if b9!=32{goto d
}
cc= *_i32(a,uint32(g)+16)
if cc!=32{goto e
}
t=Fn11440(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(t)+16)=32
q=0
*_i64(a,uint32(t)+8)=q
*_i64(a,uint32(t))=94489280513
U=t+20
V= *_i32(a,uint32(g)+28)
W= *_i32(a,uint32(g)+24)
cg=m.G0
b=cg-192
m.G0=b
*_i64(a,uint32(b)+96)=q
*_i64(a,uint32(b)+104)=q
*_i64(a,uint32(b)+112)=q
*_i64(a,uint32(b)+120)=q
*_i64(a,uint32(b)+32)=q
*_i64(a,uint32(b)+40)=q
*_i64(a,uint32(b)+48)=q
*_i64(a,uint32(b)+56)=q
cs= *_i64(a,uint32(V))
*_i64(a,uint32(b)+64)=cs
ct= *_i64(a,uint32(V)+8)
*_i64(a,uint32(b)+72)=ct
cu= *_i64(a,uint32(V)+16)
*_i64(a,uint32(b)+80)=cu
cv= *_i64(a,uint32(V)+24)
*_i64(a,uint32(b)+88)=cv
cw= *_i64(a,uint32(W))
*_i64(a,uint32(b))=cw
cx= *_i64(a,uint32(W)+8)
*_i64(a,uint32(b)+8)=cx
cy= *_i64(a,uint32(W)+16)
*_i64(a,uint32(b)+16)=cy
cz= *_i64(a,uint32(W)+24)
*_i64(a,uint32(b)+24)=cz
as=0
X=as
at=as
f:ag=b- -64+X
ch=int32(*_u8(a,uint32(ag)))
au=b+X
ci=int32(*_u8(a,uint32(au)))
av=at+ch+ci
*_u8(a,uint32(ag))=uint8(av)
aw=1
ax=ag+aw
cj=int32(*_u8(a,uint32(au+aw)))
ck=int32(*_u8(a,uint32(ax)))
ay=8
az=cj+(ck+int32(uint32(av)>>(uint(ay)%32)))
*_u8(a,uint32(ax))=uint8(az)
aA=X+2
if 32!=aA{X=aA
at=int32(uint32(az)>>(uint(ay)%32))
goto f
}
cA= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+184)=cA
cB= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+176)=cB
cC= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+168)=cC
cD= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+160)=cD
cE= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+152)=cE
cF= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+144)=cF
cG= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+136)=cG
cH= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+128)=cH
aB=b+128
cl= *_i32(a,uint32(b+188))
v=base.I64_extend_i32_u(int32(uint32(cl)>>3))
h= -683901
cI=int64(*_u16(a,uint32(b+170)))
aC=b+172
cJ=int64(*_u8(a,uint32(aC)))
o=16
ao=2031616
aY=v*h+(cI|cJ<<(uint(o)%64)&ao)
d= -1048576
aZ=aY-d
c=21
aD= *_i32(a,uint32(aC))
ah=5
r=2097151
w=aZ>>(uint(c)%64)+base.I64_extend_i32_u(int32(uint32(aD)>>(uint(ah)%32))&r)
aE=b+177
cK=int64(*_u32(a,uint32(aE)))
x=7
e=2097151
y=int64(uint64(cK)>>(uint(x)%64))&e
i= -997805
ai=b+151
aF= *_i32(a,uint32(ai))
s=24
aG=b+155
cL=int64(*_u8(a,uint32(aG)))
p=8
aj=b+156
cM=int64(*_u8(a,uint32(aj)))
z=2
aH= *_i32(a,uint32(b+180))
ak=4
A=base.I64_extend_i32_u(int32(uint32(aH)>>(uint(ak)%32))&r)
j=654183
cN=int64(*_u8(a,uint32(b+176)))
cO=int64(*_u8(a,uint32(aE)))
B=int64(uint64(base.I64_extend_i32_u(int32(uint32(aD)>>(uint(s)%32)))|cN<<(uint(p)%64)|cO<<(uint(o)%64))>>(uint(z)%64))&e
k=136657
aI=b+185
cP=int64(*_u32(a,uint32(aI)))
Z=6
C=int64(uint64(cP)>>(uint(Z)%64))&e
l=666643
cQ=int64(*_u8(a,uint32(b+184)))
cR=int64(*_u8(a,uint32(aI)))
N=1
D=int64(uint64(base.I64_extend_i32_u(int32(uint32(aH)>>(uint(s)%32)))|cQ<<(uint(p)%64)|cR<<(uint(o)%64))>>(uint(N)%64))&e
n=470296
a0=y*i+int64(uint64(base.I64_extend_i32_u(int32(uint32(aF)>>(uint(s)%32)))|cL<<(uint(p)%64)|cM<<(uint(o)%64))>>(uint(z)%64))&e+A*j+B*k+C*l+D*n
a1=a0-d
f= -2097152
aJ=b+149
cS=int64(*_u16(a,uint32(aJ)))
cT=int64(*_u8(a,uint32(ai)))
a2=y*n+(cS|cT<<(uint(o)%64)&ao)+A*l+B*j
a3=a2-d
a4=base.I64_extend_i32_u(int32(uint32(aF)>>(uint(ah)%32))&r)+y*j+A*n+B*i+D*l+int64(uint64(a3)>>(uint(c)%64))
a5=a4-d
a6=w*h+a0-a1&f+a5>>(uint(c)%64)
a7=a6-d
aK=b+164
aL= *_i32(a,uint32(aK))
cU=int64(*_u8(a,uint32(b+168)))
cV=int64(*_u8(a,uint32(b+169)))
O=3
aM=6
a8=base.I64_extend_i32_u(int32(uint32(aL)>>(uint(aM)%32))&r)+v*i+C*k+D*h
a9=a8-d
ba=v*k+int64(uint64(base.I64_extend_i32_u(int32(uint32(aL)>>(uint(s)%32)))|cU<<(uint(p)%64)|cV<<(uint(o)%64))>>(uint(O)%64))+C*h+a9>>(uint(c)%64)
bb=ba-d
E=aY-aZ&f+bb>>(uint(c)%64)
al=b+143
aN= *_i32(a,uint32(al))
aO=b+147
cW=int64(*_u8(a,uint32(aO)))
aP=b+148
cX=int64(*_u8(a,uint32(aP)))
bc=base.I64_extend_i32_u(int32(uint32(aN)>>(uint(aM)%32))&r)+B*l
bd=bc-d
be=y*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aN)>>(uint(s)%32)))|cW<<(uint(p)%64)|cX<<(uint(o)%64))>>(uint(O)%64))+B*n+int64(uint64(bd)>>(uint(c)%64))
bf=be-d
F=ba-bb&f
bg=a2-a3&17592183947264+int64(uint64(bf)>>(uint(c)%64))+w*i+E*k+F*h
bh=bg-d
bi=a4+w*k-a5&f+E*h+bh>>(uint(c)%64)
bj=bi-d
aQ=b+159
aR= *_i32(a,uint32(aQ))
cY=int64(*_u8(a,uint32(b+163)))
cZ=int64(*_u8(a,uint32(aK)))
bk=base.I64_extend_i32_u(int32(uint32(aR)>>(uint(ak)%32))&r)+y*h+A*k+v*n+C*j+D*i
bl=bk-d
bm=A*h+int64(uint64(base.I64_extend_i32_u(int32(uint32(aR)>>(uint(s)%32)))|cY<<(uint(p)%64)|cZ<<(uint(o)%64))>>(uint(N)%64))&e+v*j+C*i+D*k+bl>>(uint(c)%64)
bn=bm-d
G=a8-a9&f+bn>>(uint(c)%64)
H=bm-bn&f
bo=bc-bd&8796090925056+w*n+E*j+F*i+G*k+H*h
bp=bo-d
bq=be-bf&9223372036852678656+w*j+E*i+F*k+G*h+bp>>(uint(c)%64)
br=bq-d
aS=b+138
aT= *_i32(a,uint32(aS))
aU=b+142
c0=int64(*_u8(a,uint32(aU)))
c1=int64(*_u8(a,uint32(al)))
c2=int64(*_u32(a,uint32(aj)))
bs=y*k+int64(uint64(c2)>>(uint(x)%64))&e+A*i+B*h+v*l+C*n+D*j+a1>>(uint(c)%64)
bt=bs-d
I=bk-bl&f+bt>>(uint(c)%64)
bu=base.I64_extend_i32_u(int32(uint32(aT)>>(uint(ak)%32))&r)+E*l+F*n+G*j+H*i+I*k
bv=bu-d
bw=w*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aT)>>(uint(s)%32)))|c0<<(uint(p)%64)|c1<<(uint(o)%64))>>(uint(N)%64))&e+E*n+F*j+G*i+H*k+I*h+bv>>(uint(c)%64)
bx=bw-d
by=bs-bt&f+a7>>(uint(c)%64)
bz=by-d
J=bz>>(uint(c)%64)
am=b+135
c3=int64(*_u32(a,uint32(am)))
an=b+130
aV= *_i32(a,uint32(an))
aW=b+134
c4=int64(*_u8(a,uint32(aW)))
c5=int64(*_u8(a,uint32(am)))
bA=G*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aV)>>(uint(s)%32)))|c4<<(uint(p)%64)|c5<<(uint(o)%64))>>(uint(z)%64))&e+H*n+I*j
bB=bA-d
bC=F*l+int64(uint64(c3)>>(uint(x)%64))&e+G*n+H*j+I*i+bB>>(uint(c)%64)
bD=bC-d
c6=int64(*_u16(a,uint32(aB)))
c7=int64(*_u8(a,uint32(an)))
bE=I*l+(c6|c7<<(uint(o)%64)&ao)
bF=bE-d
bG=base.I64_extend_i32_u(int32(uint32(aV)>>(uint(ah)%32))&r)+H*l+I*n+bF>>(uint(c)%64)
bH=bG-d
bI=bE-bF&f+J*l
bJ=J*n+bG-bH&f+bI>>(uint(c)%64)
bK=J*j+bA-bB&f+bH>>(uint(c)%64)+bJ>>(uint(c)%64)
bL=bC+J*i-bD&f+bK>>(uint(c)%64)
bM=J*k+bu-bv&f+bD>>(uint(c)%64)+bL>>(uint(c)%64)
bN=bw+J*h-bx&f+bM>>(uint(c)%64)
bO=bo-bp&f+bx>>(uint(c)%64)+bN>>(uint(c)%64)
bP=bq-br&f+bO>>(uint(c)%64)
bQ=bg-bh&f+br>>(uint(c)%64)+bP>>(uint(c)%64)
bR=bi-bj&f+bQ>>(uint(c)%64)
bS=a6-a7&f+bj>>(uint(c)%64)+bR>>(uint(c)%64)
ap=bS>>(uint(c)%64)+(by-bz&f)
K=ap>>(uint(c)%64)
aa=K*l+bI&e
*_u8(a,uint32(aB))=uint8(aa)
c8=int64(uint64(aa)>>(uint(p)%64))
*_u8(a,uint32(b+129))=uint8(c8)
P=K*n+bJ&e+aa>>(uint(c)%64)
bT=11
c9=int64(uint64(P)>>(uint(bT)%64))
*_u8(a,uint32(b+132))=uint8(c9)
da=int64(uint64(P)>>(uint(O)%64))
*_u8(a,uint32(b+131))=uint8(da)
bU=31
aq=5
db=int64(uint64(aa)>>(uint(o)%64))&bU|P<<(uint(aq)%64)
*_u8(a,uint32(an))=uint8(db)
ab=K*j+bK&e+P>>(uint(c)%64)
dc=int64(uint64(ab)>>(uint(Z)%64))
*_u8(a,uint32(aW))=uint8(dc)
bV=1572864
bW=19
dd=ab<<(uint(z)%64)|int64(uint64(P&bV)>>(uint(bW)%64))
*_u8(a,uint32(b+133))=uint8(dd)
Q=K*i+bL&e+ab>>(uint(c)%64)
bX=9
de=int64(uint64(Q)>>(uint(bX)%64))
*_u8(a,uint32(b+137))=uint8(de)
df=int64(uint64(Q)>>(uint(N)%64))
*_u8(a,uint32(b+136))=uint8(df)
bY=2080768
bZ=14
dg=Q<<(uint(x)%64)|int64(uint64(ab&bY)>>(uint(bZ)%64))
*_u8(a,uint32(am))=uint8(dg)
R=K*k+bM&e+Q>>(uint(c)%64)
dh=int64(uint64(R)>>12)
*_u8(a,uint32(b+140))=uint8(dh)
b0=4
di=int64(uint64(R)>>(uint(b0)%64))
*_u8(a,uint32(b+139))=uint8(di)
b1=17
dj=R<<(uint(b0)%64)|int64(uint64(Q&1966080)>>(uint(b1)%64))
*_u8(a,uint32(aS))=uint8(dj)
ac=K*h+bN&e+R>>(uint(c)%64)
dk=int64(uint64(ac)>>(uint(x)%64))
*_u8(a,uint32(aU))=uint8(dk)
dl=ac<<(uint(N)%64)|int64(uint64(R&1048576)>>20)
*_u8(a,uint32(b+141))=uint8(dl)
S=bO&e+ac>>(uint(c)%64)
dm=int64(uint64(S)>>10)
*_u8(a,uint32(b+145))=uint8(dm)
dn=int64(uint64(S)>>(uint(z)%64))
*_u8(a,uint32(b+144))=uint8(dn)
do=S<<(uint(Z)%64)|int64(uint64(ac&2064384)>>15)
*_u8(a,uint32(al))=uint8(do)
ad=bP&e+S>>(uint(c)%64)
dp=int64(uint64(ad)>>13)
*_u8(a,uint32(aP))=uint8(dp)
dq=int64(uint64(ad)>>(uint(aq)%64))
*_u8(a,uint32(aO))=uint8(dq)
ae=bQ&e+ad>>(uint(c)%64)
*_u8(a,uint32(aJ))=uint8(ae)
dr=ad<<(uint(O)%64)|int64(uint64(S&1835008)>>18)
*_u8(a,uint32(b+146))=uint8(dr)
ds=int64(uint64(ae)>>(uint(p)%64))
*_u8(a,uint32(b+150))=uint8(ds)
T=bR&e+ae>>(uint(c)%64)
dt=int64(uint64(T)>>(uint(bT)%64))
*_u8(a,uint32(b+153))=uint8(dt)
du=int64(uint64(T)>>(uint(O)%64))
*_u8(a,uint32(b+152))=uint8(du)
dv=int64(uint64(ae)>>(uint(o)%64))&bU|T<<(uint(aq)%64)
*_u8(a,uint32(ai))=uint8(dv)
af=bS&e+T>>(uint(c)%64)
dw=int64(uint64(af)>>(uint(Z)%64))
*_u8(a,uint32(aG))=uint8(dw)
dx=af<<(uint(z)%64)|int64(uint64(T&bV)>>(uint(bW)%64))
*_u8(a,uint32(b+154))=uint8(dx)
b2=af>>(uint(c)%64)
ar=b2+ap&e
dy=int64(uint64(ar)>>(uint(b1)%64))
*_u8(a,uint32(aQ))=uint8(dy)
dz=int64(uint64(ar)>>(uint(bX)%64))
*_u8(a,uint32(b+158))=uint8(dz)
dA=ar<<(uint(x)%64)|int64(uint64(af&bY)>>(uint(bZ)%64))
*_u8(a,uint32(aj))=uint8(dA)
dB=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(b2)+base.I32_wrap_i64(ap))>>1))
*_u8(a,uint32(b+157))=uint8(dB)
dC= *_i64(a,uint32(b)+152)
*_i64(a,uint32(U)+24)=dC
dD= *_i64(a,uint32(b)+144)
*_i64(a,uint32(U)+16)=dD
dE= *_i64(a,uint32(b)+136)
*_i64(a,uint32(U)+8)=dE
dF= *_i64(a,uint32(b)+128)
*_i64(a,uint32(U))=dF
cm=m.G0
L=cm-16
*_i32(a,uint32(L)+12)=b+128
u=0
g:cn= *_i32(a,uint32(L)+12)
Y=0
*_u8(a,uint32(cn+u))=uint8(Y)
co= *_i32(a,uint32(L)+12)
*_u8(a,uint32(co+u+1))=uint8(Y)
cp= *_i32(a,uint32(L)+12)
*_u8(a,uint32(cp+u+2))=uint8(Y)
cq= *_i32(a,uint32(L)+12)
*_u8(a,uint32(cq+u+3))=uint8(Y)
aX=u+4
if 64!=aX{u=aX
goto g
}
m.G0=b+192
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=t
cr=0
*_u8(a,uint32(t)+52)=uint8(cr)
b:m.G0=g+32
return
a:return
c:b7= *(*int32)(unsafe.Add(a,_consts[99]))
Fn7880(m,b7)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto b
d:ca= *(*int32)(unsafe.Add(a,_consts[103]))
Fn11514(m,ca,1,8839874,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto b
e:cd= *(*int32)(unsafe.Add(a,_consts[103]))
Fn11514(m,cd,2,8839874,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto b
goto b
}
func Fn8002(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,e,K,L,N,O,P,Q,R,S,c,T,p,j,U,b int32
var w,x,V,d,W,y,q,A,z,B,C,r,X,D,E,Y int32
var Z,aa,ab,ac,k,f,ad,s,ae,af,ag,F,ah,l,g,ai int32
var t,aj,ak,al,G,am,n,h,an,u,ao,ap,aq,H,ar,o int32
var i,as,v,at,au,av,I,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int64
var aN,aO,aP,aQ int64
_,_,_=Y,Z,aa
J=m.G0
e=J-16
m.G0=e
K= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(e)+4)=e+8
*_i32(a,uint32(e))=e+12
L=Fn11538(m,K,8635180,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L== -1{goto c
}
Q= *_i32(a,uint32(e)+8)
if Q!=32{goto d
}
c=Fn11453(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(c)+16)=1248
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
p=c+20
j= *_i32(a,uint32(e)+12)
U=m.G0
b=U-3808
m.G0=b
w=0
x=base.I32_wrap_i64(int64(32))
V=m.G0
d=V-240
m.G0=d
Fn2843(m,d)
a=m.M
W=7936
*_u16(a,uint32(d)+228)=uint16(W)
*_i32(a,uint32(d)+224)=w
if x!=0{goto e
}
f:Y=Fn37024(m,d,b+3712,96)
a=m.M
m.G0=d+240
ax= *_i64(a,uint32(b)+3768)
*_i64(a,uint32(b)+3704)=ax
ay= *_i64(a,uint32(b)+3760)
*_i64(a,uint32(b)+3696)=ay
az= *_i64(a,uint32(b)+3752)
*_i64(a,uint32(b)+3688)=az
aA= *_i64(a,uint32(b)+3744)
*_i64(a,uint32(b)+3680)=aA
aB= *_i64(a,uint32(b)+3736)
*_i64(a,uint32(b)+3672)=aB
aC= *_i64(a,uint32(b)+3728)
*_i64(a,uint32(b)+3664)=aC
aD= *_i64(a,uint32(b)+3720)
*_i64(a,uint32(b)+3656)=aD
aE= *_i64(a,uint32(b)+3712)
*_i64(a,uint32(b)+3648)=aE
aF= *_i64(a,uint32(b)+3776)
*_i64(a,uint32(b))=aF
aG= *_i64(a,uint32(b)+3784)
*_i64(a,uint32(b)+8)=aG
aH= *_i64(a,uint32(b)+3792)
*_i64(a,uint32(b)+16)=aH
aI= *_i64(a,uint32(b)+3800)
*_i64(a,uint32(b)+24)=aI
Z=Fn36931(m,b+2464,b- -64,b+3648)
a=m.M
aa=Fn36997(m,b+32,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=m.G0
k=ac-16
*_i32(a,uint32(k)+12)=b+3712
f=0
g:ad= *_i32(a,uint32(k)+12)
s=0
*_u8(a,uint32(ad+f))=uint8(s)
ae= *_i32(a,uint32(k)+12)
*_u8(a,uint32(ae+f+1))=uint8(s)
af= *_i32(a,uint32(k)+12)
*_u8(a,uint32(af+f+2))=uint8(s)
ag= *_i32(a,uint32(k)+12)
*_u8(a,uint32(ag+f+3))=uint8(s)
F=f+4
if 96!=F{f=F
goto g
}
ah=m.G0
l=ah-16
*_i32(a,uint32(l)+12)=b+3648
g=0
h:ai= *_i32(a,uint32(l)+12)
t=0
*_u8(a,uint32(ai+g))=uint8(t)
aj= *_i32(a,uint32(l)+12)
*_u8(a,uint32(aj+g+1))=uint8(t)
ak= *_i32(a,uint32(l)+12)
*_u8(a,uint32(ak+g+2))=uint8(t)
al= *_i32(a,uint32(l)+12)
*_u8(a,uint32(al+g+3))=uint8(t)
G=g+4
if 64!=G{g=G
goto h
}
base.MemoryCopy(m,c+52,b+2464,int32(1184))
aJ= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c+1260))=aJ
aK= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c+1252))=aK
aL= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c+1244))=aL
aM= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c+1236))=aM
aN= *_i64(a,uint32(j))
*_i64(a,uint32(p))=aN
aO= *_i64(a,uint32(j)+8)
*_i64(a,uint32(p)+8)=aO
aP= *_i64(a,uint32(j)+16)
*_i64(a,uint32(p)+16)=aP
aQ= *_i64(a,uint32(j)+24)
*_i64(a,uint32(p)+24)=aQ
am=m.G0
n=am-16
*_i32(a,uint32(n)+12)=b- -64
h=0
i:an= *_i32(a,uint32(n)+12)
u=0
*_u8(a,uint32(an+h))=uint8(u)
ao= *_i32(a,uint32(n)+12)
*_u8(a,uint32(ao+h+1))=uint8(u)
ap= *_i32(a,uint32(n)+12)
*_u8(a,uint32(ap+h+2))=uint8(u)
aq= *_i32(a,uint32(n)+12)
*_u8(a,uint32(aq+h+3))=uint8(u)
H=h+4
if 2400!=H{h=H
goto i
}
ar=m.G0
o=ar-16
*_i32(a,uint32(o)+12)=b
i=0
j:as= *_i32(a,uint32(o)+12)
v=0
*_u8(a,uint32(as+i))=uint8(v)
at= *_i32(a,uint32(o)+12)
*_u8(a,uint32(at+i+1))=uint8(v)
au= *_i32(a,uint32(o)+12)
*_u8(a,uint32(au+i+2))=uint8(v)
av= *_i32(a,uint32(o)+12)
*_u8(a,uint32(av+i+3))=uint8(v)
I=i+4
if 32!=I{i=I
goto j
}
m.G0=b+3808
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
aw=0
*_u8(a,uint32(c)+1268)=uint8(aw)
b:m.G0=e+16
return
a:return
c:O= *(*int32)(unsafe.Add(a,_consts[99]))
Fn7880(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
d:R= *(*int32)(unsafe.Add(a,_consts[103]))
Fn11514(m,R,1,8840426,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
e:y=w
q=w
k:if y==136{goto l
}
z=y
m:B=136-z
C=x-q
if uint32(B)<uint32(C){goto n
}
r=C
o:Fn36923(m,d,j+q,z,r)
a=m.M
X= *_i32(a,uint32(d)+224)
D=X+r
*_i32(a,uint32(d)+224)=D
E=r+q
if uint32(E)<uint32(x){y=D
q=E
goto k
}
goto f
l:Fn36922(m,d)
a=m.M
A=0
*_i32(a,uint32(d)+224)=A
z=A
goto m
n:r=B
goto o
}
func Fn8262(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,d,F,G,H,e,l,I,f,n,o,p,J,K,L int32
var i,q,N,c,r,s,O,P,g,t,Q,u,v,w,R,j int32
var x,S,h,T,U,y,V,W,z,X,Y,Z,aa,A,B,ab int32
var ac,ad,C,ae,af,ag,ah,ai int32
var aj,ak,D,al,am,k int64
_=Z
E=m.G0
b=E-32
m.G0=b
d= *_i32(a,uint32(l0)+16)
F= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
G=Fn11538(m,F,8835491,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto b
}
e=d-32
aj= *_i64(a,uint32(e))
if aj!=0{goto b
}
l=d-16
ak= *_i64(a,uint32(l))
if 0<=ak{goto b
}
*_i64(a,uint32(l))= -1
I= *_i32(a,uint32(b)+28)
f= *_i32(a,uint32(I)+24)
if f!=0{goto g
}
*_i32(a,uint32(d-24))=0
b:m.G0=b+32
return
a:return
g:n= -268435456
if uint32(n)<=uint32(f){goto h
}
o=f
i:p=Fn11476(m,o,16,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(d-24))=p
if p==0{goto b
}
D=base.I64_extend_i32_u(f)
*_i64(a,uint32(e))=D
K=Fn13254(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=K
*_i64(a,uint32(e))=0
i= *_i32(a,uint32(b)+28)
q= *_i32(a,uint32(i)+20)
if q==0{goto c
}
N= *_i32(a,uint32(i)+16)
c=N
r=0
s=q
j:O=int32(*_u8(a,uint32(i)+8))
if O&4!=0{goto k
}
P= *_i32(a,uint32(c)+24)
g=P
t=c+32
l:Q=int32(*_u8(a,uint32(c)+8))
if Q==0{goto d
}
if g==0{goto m
}
W=int32(*_u8(a,uint32(c)+9))
if W!=0{goto n
}
o:Y= *_i32(a,uint32(b)+8)
Z=Fn13284(m,Y,g,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d:A=s-1
if A!=0{c=t
r=g
s=A
goto j
}
k= *_i64(a,uint32(e))
if k==D{goto e
}
if k==0{goto c
}
B=d-24
ab= *_i32(a,uint32(B))
ac=Fn11463(m,ab,base.I32_wrap_i64(k)<<4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(B))=ac
e:ag= *_i32(a,uint32(b)+8)
Fn11546(m,d,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn13803(m,b+8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
h:o=n
goto i
c:C=d-24
ae= *_i32(a,uint32(C))
Fn11415(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(C))=0
goto e
k:g=r
t=c+16
goto l
m:u= *_i32(a,uint32(c)+8)
if u&65280==0{h=c
goto f
}
if u&255==10{goto p
}
j=c
q:x= *_i32(a,uint32(j))
S= *_i32(a,uint32(x))
*_i32(a,uint32(x))=S+1
h=j
f:al= *_i64(a,uint32(h))
T= *_i32(a,uint32(d-24))
U= *_i32(a,uint32(e))
y=T+U<<4
V= *_i32(a,uint32(h)+8)
*_i32(a,uint32(y)+8)=V
*_i64(a,uint32(y))=al
am= *_i64(a,uint32(e))
*_i64(a,uint32(e))=am+1
goto d
p:v= *_i32(a,uint32(c))
w=v+8
R=int32(*_u8(a,uint32(v)+17))
if R==0{h=w
goto f
}
j=w
goto q
n:z= *_i32(a,uint32(c))
X= *_i32(a,uint32(z))
*_i32(a,uint32(z))=X+1
goto o
}
func Fn8570(m*base.Module,l0 int32,l1 int32){a:=m.M
var aG,aH,aI,s,R,aJ,S,aK,T,U,aL,aM,d,V,i,aN int32
var aO,aP,aQ,aR,W,X,Y,Z,aa,ab,aS,aT,w,x,y,ac int32
var ad,aU,aV,aW,ae,aX,z,af,ag,ah,ai,aY,A,aj,aZ,t int32
var j,ak,a0,a1,a2,a3,a4,a5,a6,b,a7,k,c,a8,a9,ba int32
var B,C,bb,al,am,D,E,bc,an,ao,l,F,bd,be,bf,bg int32
var ap,n,o,f,bh,aq,bi,G,H,bj,ar,bk,I,J,bl,as int32
var u,at,g,p,au,av,bm,q,aw,e,r,bn,bo,bp,K,L int32
var bq,ax,ay,N,O,br,az,aA,h,aB,aC,aD,aE,bs,P,aF int32
var bt,v,bu,Q int32
var bv int64
aG=m.G0
aH=m.G4
if aG-aH<65536{goto o
}
aI=m.G0
s=aI-16
m.G0=s
R=1
aJ= *_i32(a,uint32(l0)+28)
if aJ!=R{goto p
}
U=l0+48
aL=int32(*_u8(a,uint32(l0)+56))
if aL==10{goto q
}
d=U
r:V=int32(*_u8(a,uint32(d)+8))
if V==7{goto s
}
X=V
t:if X==8{goto u
}
Y=1
Z=d
aa=9
ab=6
v:Fn11503(m,aa,Y,0,ab,Z)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
e:m.G0=s+16
return
o:base.Wasm_trap_unreachable()
for{}
h:a7= *_i32(a,uint32(b)+24)
if a7==0{goto w
}
k=b+32
c= *_i32(a,uint32(b)+20)
a8=int32(*_u8(a,uint32(b)+8))
if a8&4!=0{goto x
}
if c==0{l=c
goto d
}
ba= *_i32(a,uint32(b)+16)
D=ba+c<<5-24
E=1-c
y:bc=int32(*_u8(a,uint32(D)))
if bc==0{goto z
}
l=0-E
d: *_i32(a,uint32(k))=l
A:F= *_i32(a,uint32(l0)+32)
if F==0{goto f
}
bd= *_i32(a,uint32(F)+12)
be=int32(*_u8(a,uint32(bd)))
if be==1{goto f
}
bf= *_i32(a,uint32(F))
bg=int32(*_u8(a,uint32(bf)+27))
if bg==0{goto e
}
f:ap=2
n=0
o= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(k))
bh= *_i32(a,uint32(b)+8)
aq=bh&4
if aq!=0{goto B
}
if uint32(o)<=uint32(f){g=n
goto b
}
bk= *_i32(a,uint32(b)+16)
I=f
J=bk+f<<5+8
C:bl=int32(*_u8(a,uint32(J)))
if bl!=0{u=I
goto i
}
as=I+1
if o!=as{I=as
J=J+32
goto C
}
g=n
b:p=g
D:if p==0{Q=ap
goto j
}
au=int32(*_u8(a,uint32(p)+8))
if au==12{goto E
}
q=p
aw=au
F:if aw&255==0{goto G
}
aC= *_i32(a,uint32(q)+8)
if aC&65280==0{v=q
goto k
}
if aC&255==10{goto H
}
P=q
I:aF= *_i32(a,uint32(P))
bt= *_i32(a,uint32(aF))
*_i32(a,uint32(aF))=bt+1
v=P
k:bu= *_i32(a,uint32(v)+8)
bv= *_i64(a,uint32(v))
*_i64(a,uint32(l1))=bv
Q=bu
j: *_i32(a,uint32(l1)+8)=Q
goto e
u:w=0
x= *(*int32)(unsafe.Add(a,_consts[104]))
if x==w{A=w
goto l
}
y= *_i32(a,uint32(x)+12)
ac=int32(*_u8(a,uint32(y)))
if ac==1{ai=y
goto m
}
ad= *_i32(a,uint32(x))
aU=int32(*_u8(a,uint32(ad)+24))
if aU&252==204{goto J
}
z=y
af=ac
K:switch af-1{case 0:ai=z
goto m
case 1:goto L
default:A=w
}
l:aj=A
M: *_i32(a,uint32(s))=aj
Fn10898(m,0,8192,9041755,s)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
t= *_i32(a,uint32(d))
j= *_i32(a,uint32(t)+24)
if j==0{goto n
}
ak= *_i32(a,uint32(j))
if uint32(ak)<2{goto n
}
a0=int32(*_u8(a,uint32(j)+4))
if a0&64==0{goto N
}
O:a1=Fn13279(m,j)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(t)+24)=a1
n:a3= *_i32(a,uint32(t)+20)
a4= *_i32(a,uint32(a3)+56)
a5=m.T0[a4].(func(*base.Module,int32)int32)(m,t)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
b=a5
goto h
g:aT= *_i32(a,uint32(d))
b=aT
goto h
p:S=1
Fn11502(m,S,S)
a=m.M
aK=m.ExcPending
if aK==0{T=0
Y=T
Z=0
aa=R
ab=T
goto v
}
a:return
q:aM= *_i32(a,uint32(U))
d=aM+8
goto r
s:i= *_i32(a,uint32(d))
aN= *_i32(a,uint32(i))
if uint32(aN)<2{goto g
}
aO=Fn13279(m,i)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=aO
aQ=int32(*_u8(a,uint32(i)+4))
if aQ&64!=0{goto g
}
aR= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aR-1
W=int32(*_u8(a,uint32(d)+8))
if W==7{goto g
}
X=W
goto t
m:aY= *_i32(a,uint32(ai)+8)
A=aY+20
goto l
L:ag= *_i32(a,uint32(z)+8)
if ag!=0{goto P
}
ah=8749315
Q:aj=ah
goto M
J:aV= *(*int32)(unsafe.Add(a,_consts[105]))
aW= *_i32(a,uint32(ad)+16)
ae= *_i32(a,uint32(aV+aW<<2))
aX=int32(*_u8(a,uint32(ae)))
z=ae
af=aX
goto K
P:ah=ag+20
goto Q
N: *_i32(a,uint32(j))=ak-1
goto O
w: *_i32(a,uint32(l1)+8)=2
goto e
R:B=a9+c<<4-8
C=1-c
S:bb=int32(*_u8(a,uint32(B)))
if bb==0{goto T
}
*_i32(a,uint32(k))=0-C
goto A
x:if c==0{l=c
goto d
}
a9= *_i32(a,uint32(b)+16)
goto R
T:al=1
am=C+al
if am!=al{B=B-16
C=am
goto S
}
l=c
goto d
z:an=1
ao=E+an
if ao!=an{D=D-32
E=ao
goto y
}
l=c
goto d
i:if uint32(o)<=uint32(u){g=n
goto b
}
at= *_i32(a,uint32(b)+16)
if aq!=0{goto U
}
g=at+u<<5
goto b
B:if uint32(o)<=uint32(f){g=n
goto b
}
bi= *_i32(a,uint32(b)+16)
G=f
H=bi+f<<4+8
V:bj=int32(*_u8(a,uint32(H)))
if bj!=0{u=G
goto i
}
ar=G+1
if o!=ar{G=ar
H=H+16
goto V
}
g=n
goto b
U:p=at+u<<4
goto D
E:av= *_i32(a,uint32(p))
bm=int32(*_u8(a,uint32(av)+8))
q=av
aw=bm
goto F
G:e= *_i32(a,uint32(k))
r= *_i32(a,uint32(b)+20)
if uint32(e)<uint32(r){goto W
}
aB= -1
X:if aB==0{goto f
}
Q=ap
goto j
W:bn=int32(*_u8(a,uint32(b)+8))
if bn&4!=0{goto Y
}
if e==0{h=r
goto c
}
bp= *_i32(a,uint32(b)+16)
N=bp+e<<5-24
O=1-e
Z:br=int32(*_u8(a,uint32(N)))
if br==0{goto aa
}
h=0-O
c: *_i32(a,uint32(k))=h
aB=0
goto X
ab:K=bo+e<<4-8
L=1-e
ac:bq=int32(*_u8(a,uint32(K)))
if bq==0{goto ad
}
h=0-L
goto c
Y:if e==0{h=r
goto c
}
bo= *_i32(a,uint32(b)+16)
goto ab
ad:ax=1
ay=L+ax
if ay!=ax{K=K-16
L=ay
goto ac
}
h=r
goto c
aa:az=1
aA=O+az
if aA!=az{N=N-32
O=aA
goto Z
}
h=r
goto c
H:aD= *_i32(a,uint32(q))
aE=aD+8
bs=int32(*_u8(a,uint32(aD)+17))
if bs==0{v=aE
goto k
}
P=aE
goto I
}
func Fn8571(m*base.Module,l0 int32,l1 int32){a:=m.M
var aH,aI,aJ,t,S,aK,T,aL,U,V,aM,aN,c,W,j,aO int32
var aP,aQ,aR,aS,X,Y,Z,aa,ab,ac,aT,aU,x,y,z,ad int32
var ae,aV,aW,aX,af,aY,A,ag,ah,ai,aj,aZ,B,ak,a0,u int32
var k,al,a1,a2,a3,a4,a5,a6,a7,b,a8,l,d,n,a9,ba int32
var bb,C,D,bc,am,an,E,F,bd,ao,ap,f,G,be,bf,bg int32
var bh,aq,o,p,g,bi,ar,bj,H,I,bk,as,bl,J,K,bm int32
var at,v,au,h,q,av,aw,bn,r,ax,e,s,bo,bp,bq,L int32
var N,br,ay,az,O,P,bs,aA,aB,i,aC,aD,aE,aF,bt,Q int32
var aG,bu,w,bv,R int32
var bw int64
aH=m.G0
aI=m.G4
if aH-aI<65536{goto o
}
aJ=m.G0
t=aJ-16
m.G0=t
S=1
aK= *_i32(a,uint32(l0)+28)
if aK!=S{goto p
}
V=l0+48
aM=int32(*_u8(a,uint32(l0)+56))
if aM==10{goto q
}
c=V
r:W=int32(*_u8(a,uint32(c)+8))
if W==7{goto s
}
Y=W
t:if Y==8{goto u
}
Z=1
aa=c
ab=9
ac=6
v:Fn11503(m,ab,Z,0,ac,aa)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
e:m.G0=t+16
return
o:base.Wasm_trap_unreachable()
for{}
h:a8= *_i32(a,uint32(b)+24)
if a8==0{goto w
}
l=b+32
d= *_i32(a,uint32(l))
n= *_i32(a,uint32(b)+20)
if uint32(d)<uint32(n){goto x
}
y:G= *_i32(a,uint32(l0)+32)
if G==0{goto f
}
be= *_i32(a,uint32(G)+12)
bf=int32(*_u8(a,uint32(be)))
if bf==1{goto f
}
bg= *_i32(a,uint32(G))
bh=int32(*_u8(a,uint32(bg)+27))
if bh==0{goto e
}
f:aq=2
o=0
p= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(l))
bi= *_i32(a,uint32(b)+8)
ar=bi&4
if ar!=0{goto z
}
if uint32(p)<=uint32(g){h=o
goto b
}
bl= *_i32(a,uint32(b)+16)
J=g
K=bl+g<<5+8
A:bm=int32(*_u8(a,uint32(K)))
if bm!=0{v=J
goto i
}
at=J+1
if p!=at{J=at
K=K+32
goto A
}
h=o
b:q=h
B:if q==0{R=aq
goto j
}
av=int32(*_u8(a,uint32(q)+8))
if av==12{goto C
}
r=q
ax=av
D:if ax&255==0{goto E
}
aD= *_i32(a,uint32(r)+8)
if aD&65280==0{w=r
goto k
}
if aD&255==10{goto F
}
Q=r
G:aG= *_i32(a,uint32(Q))
bu= *_i32(a,uint32(aG))
*_i32(a,uint32(aG))=bu+1
w=Q
k:bv= *_i32(a,uint32(w)+8)
bw= *_i64(a,uint32(w))
*_i64(a,uint32(l1))=bw
R=bv
j: *_i32(a,uint32(l1)+8)=R
goto e
u:x=0
y= *(*int32)(unsafe.Add(a,_consts[104]))
if y==x{B=x
goto l
}
z= *_i32(a,uint32(y)+12)
ad=int32(*_u8(a,uint32(z)))
if ad==1{aj=z
goto m
}
ae= *_i32(a,uint32(y))
aV=int32(*_u8(a,uint32(ae)+24))
if aV&252==204{goto H
}
A=z
ag=ad
I:switch ag-1{case 0:aj=A
goto m
case 1:goto J
default:B=x
}
l:ak=B
K: *_i32(a,uint32(t))=ak
Fn10898(m,0,8192,9041755,t)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
u= *_i32(a,uint32(c))
k= *_i32(a,uint32(u)+24)
if k==0{goto n
}
al= *_i32(a,uint32(k))
if uint32(al)<2{goto n
}
a1=int32(*_u8(a,uint32(k)+4))
if a1&64==0{goto L
}
M:a2=Fn13279(m,k)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(u)+24)=a2
n:a4= *_i32(a,uint32(u)+20)
a5= *_i32(a,uint32(a4)+56)
a6=m.T0[a5].(func(*base.Module,int32)int32)(m,u)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
b=a6
goto h
g:aU= *_i32(a,uint32(c))
b=aU
goto h
p:T=1
Fn11502(m,T,T)
a=m.M
aL=m.ExcPending
if aL==0{U=0
Z=U
aa=0
ab=S
ac=U
goto v
}
a:return
q:aN= *_i32(a,uint32(V))
c=aN+8
goto r
s:j= *_i32(a,uint32(c))
aO= *_i32(a,uint32(j))
if uint32(aO)<2{goto g
}
aP=Fn13279(m,j)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=aP
aR=int32(*_u8(a,uint32(j)+4))
if aR&64!=0{goto g
}
aS= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aS-1
X=int32(*_u8(a,uint32(c)+8))
if X==7{goto g
}
Y=X
goto t
m:aZ= *_i32(a,uint32(aj)+8)
B=aZ+20
goto l
J:ah= *_i32(a,uint32(A)+8)
if ah!=0{goto N
}
ai=8749315
O:ak=ai
goto K
H:aW= *(*int32)(unsafe.Add(a,_consts[105]))
aX= *_i32(a,uint32(ae)+16)
af= *_i32(a,uint32(aW+aX<<2))
aY=int32(*_u8(a,uint32(af)))
A=af
ag=aY
goto I
N:ai=ah+20
goto O
L: *_i32(a,uint32(k))=al-1
goto M
w: *_i32(a,uint32(l1)+8)=2
goto e
x:a9=int32(*_u8(a,uint32(b)+8))
if a9&4!=0{goto P
}
if d==0{f=n
goto c
}
bb= *_i32(a,uint32(b)+16)
E=bb+d<<5-24
F=1-d
Q:bd=int32(*_u8(a,uint32(E)))
if bd==0{goto R
}
f=0-F
c: *_i32(a,uint32(l))=f
goto y
S:C=ba+d<<4-8
D=1-d
T:bc=int32(*_u8(a,uint32(C)))
if bc==0{goto U
}
f=0-D
goto c
P:if d==0{f=n
goto c
}
ba= *_i32(a,uint32(b)+16)
goto S
U:am=1
an=D+am
if an!=am{C=C-16
D=an
goto T
}
f=n
goto c
R:ao=1
ap=F+ao
if ap!=ao{E=E-32
F=ap
goto Q
}
f=n
goto c
i:if uint32(p)<=uint32(v){h=o
goto b
}
au= *_i32(a,uint32(b)+16)
if ar!=0{goto V
}
h=au+v<<5
goto b
z:if uint32(p)<=uint32(g){h=o
goto b
}
bj= *_i32(a,uint32(b)+16)
H=g
I=bj+g<<4+8
W:bk=int32(*_u8(a,uint32(I)))
if bk!=0{v=H
goto i
}
as=H+1
if p!=as{H=as
I=I+16
goto W
}
h=o
goto b
V:q=au+v<<4
goto B
C:aw= *_i32(a,uint32(q))
bn=int32(*_u8(a,uint32(aw)+8))
r=aw
ax=bn
goto D
E:e= *_i32(a,uint32(l))
s= *_i32(a,uint32(b)+20)
if uint32(e)<uint32(s){goto X
}
aC= -1
Y:if aC==0{goto f
}
R=aq
goto j
X:bo=int32(*_u8(a,uint32(b)+8))
if bo&4!=0{goto Z
}
if e==0{i=s
goto d
}
bq= *_i32(a,uint32(b)+16)
O=bq+e<<5-24
P=1-e
aa:bs=int32(*_u8(a,uint32(O)))
if bs==0{goto ab
}
i=0-P
d: *_i32(a,uint32(l))=i
aC=0
goto Y
ac:L=bp+e<<4-8
N=1-e
ad:br=int32(*_u8(a,uint32(L)))
if br==0{goto ae
}
i=0-N
goto d
Z:if e==0{i=s
goto d
}
bp= *_i32(a,uint32(b)+16)
goto ac
ae:ay=1
az=N+ay
if az!=ay{L=L-16
N=az
goto ad
}
i=s
goto d
ab:aA=1
aB=P+aA
if aB!=aA{O=O-32
P=aB
goto aa
}
i=s
goto d
F:aE= *_i32(a,uint32(r))
aF=aE+8
bt=int32(*_u8(a,uint32(aE)+17))
if bt==0{w=aF
goto k
}
Q=aF
goto G
}
func Fn8572(m*base.Module,l0 int32,l1 int32){a:=m.M
var aY,aZ,a0,w,af,a1,ag,a2,ah,ai,a3,a4,e,aj,p,a5 int32
var a6,a7,a8,a9,ak,al,am,an,ao,ap,ba,bb,A,B,C,aq int32
var ar,bc,bd,be,as,bf,D,at,au,av,aw,bg,E,ax,bh,x int32
var q,ay,bi,bj,bk,bl,bm,bn,bo,b,bp,r,c,h,bq,az int32
var br,F,G,bs,aA,bt,H,I,bu,aB,f,aC,bv,bw,J,K int32
var bx,aD,L,N,by,aE,i,O,bz,bA,bB,bC,aF,s,t,j int32
var bD,aG,bE,P,Q,bF,aH,bG,R,S,bH,aI,y,aJ,k,u int32
var aK,aL,bI,v,aM,d,l,bJ,aN,T,bK,U,V,bL,aO,W int32
var bM,X,Y,bN,aP,g,aQ,aR,bO,bP,Z,aa,bQ,aS,ab,ac int32
var bR,aT,n,o,aU,aV,aW,bS,ad,aX,bT,z,bU,ae int32
var bV int64
aY=m.G0
aZ=m.G4
if aY-aZ<65536{goto s
}
a0=m.G0
w=a0-16
m.G0=w
af=1
a1= *_i32(a,uint32(l0)+28)
if a1!=af{goto t
}
ai=l0+48
a3=int32(*_u8(a,uint32(l0)+56))
if a3==10{goto u
}
e=ai
v:aj=int32(*_u8(a,uint32(e)+8))
if aj==7{goto w
}
al=aj
x:if al==8{goto y
}
am=1
an=e
ao=9
ap=6
z:Fn11503(m,ao,am,0,ap,an)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
g:m.G0=w+16
return
s:base.Wasm_trap_unreachable()
for{}
j:bp= *_i32(a,uint32(b)+24)
if bp==0{goto A
}
r=b+32
c= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(r))
bq= *_i32(a,uint32(b)+8)
az=bq&4
if az!=0{goto B
}
if uint32(c)<=uint32(h){goto b
}
bt= *_i32(a,uint32(b)+16)
H=h
I=bt+h<<5+8
C:bu=int32(*_u8(a,uint32(I)))
if bu!=0{f=H
goto k
}
aB=H+1
if c!=aB{H=aB
I=I+32
goto C
}
b:O= *_i32(a,uint32(l0)+32)
if O==0{goto h
}
bz= *_i32(a,uint32(O)+12)
bA=int32(*_u8(a,uint32(bz)))
if bA==1{goto h
}
bB= *_i32(a,uint32(O))
bC=int32(*_u8(a,uint32(bB)+27))
if bC==0{goto g
}
h:aF=2
s=0
t= *_i32(a,uint32(b)+20)
j= *_i32(a,uint32(r))
bD= *_i32(a,uint32(b)+8)
aG=bD&4
if aG!=0{goto D
}
if uint32(t)<=uint32(j){k=s
goto c
}
bG= *_i32(a,uint32(b)+16)
R=j
S=bG+j<<5+8
E:bH=int32(*_u8(a,uint32(S)))
if bH!=0{y=R
goto l
}
aI=R+1
if t!=aI{R=aI
S=S+32
goto E
}
k=s
c:u=k
F:if u==0{ae=aF
goto m
}
aK=int32(*_u8(a,uint32(u)+8))
if aK==12{goto G
}
v=u
aM=aK
H:if aM&255==0{goto I
}
aU= *_i32(a,uint32(v)+8)
if aU&65280==0{z=v
goto n
}
if aU&255==10{goto J
}
ad=v
K:aX= *_i32(a,uint32(ad))
bT= *_i32(a,uint32(aX))
*_i32(a,uint32(aX))=bT+1
z=ad
n:bU= *_i32(a,uint32(z)+8)
bV= *_i64(a,uint32(z))
*_i64(a,uint32(l1))=bV
ae=bU
m: *_i32(a,uint32(l1)+8)=ae
goto g
y:A=0
B= *(*int32)(unsafe.Add(a,_consts[104]))
if B==A{E=A
goto o
}
C= *_i32(a,uint32(B)+12)
aq=int32(*_u8(a,uint32(C)))
if aq==1{aw=C
goto p
}
ar= *_i32(a,uint32(B))
bc=int32(*_u8(a,uint32(ar)+24))
if bc&252==204{goto L
}
D=C
at=aq
M:switch at-1{case 0:aw=D
goto p
case 1:goto N
default:E=A
}
o:ax=E
O: *_i32(a,uint32(w))=ax
Fn10898(m,0,8192,9041755,w)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
x= *_i32(a,uint32(e))
q= *_i32(a,uint32(x)+24)
if q==0{goto q
}
ay= *_i32(a,uint32(q))
if uint32(ay)<2{goto q
}
bi=int32(*_u8(a,uint32(q)+4))
if bi&64==0{goto P
}
Q:bj=Fn13279(m,q)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(x)+24)=bj
q:bl= *_i32(a,uint32(x)+20)
bm= *_i32(a,uint32(bl)+56)
bn=m.T0[bm].(func(*base.Module,int32)int32)(m,x)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
b=bn
goto j
i:bb= *_i32(a,uint32(e))
b=bb
goto j
t:ag=1
Fn11502(m,ag,ag)
a=m.M
a2=m.ExcPending
if a2==0{ah=0
am=ah
an=0
ao=af
ap=ah
goto z
}
a:return
u:a4= *_i32(a,uint32(ai))
e=a4+8
goto v
w:p= *_i32(a,uint32(e))
a5= *_i32(a,uint32(p))
if uint32(a5)<2{goto i
}
a6=Fn13279(m,p)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(e)+8)=775
*_i32(a,uint32(e))=a6
a8=int32(*_u8(a,uint32(p)+4))
if a8&64!=0{goto i
}
a9= *_i32(a,uint32(p))
*_i32(a,uint32(p))=a9-1
ak=int32(*_u8(a,uint32(e)+8))
if ak==7{goto i
}
al=ak
goto x
p:bg= *_i32(a,uint32(aw)+8)
E=bg+20
goto o
N:au= *_i32(a,uint32(D)+8)
if au!=0{goto R
}
av=8749315
S:ax=av
goto O
L:bd= *(*int32)(unsafe.Add(a,_consts[105]))
be= *_i32(a,uint32(ar)+16)
as= *_i32(a,uint32(bd+be<<2))
bf=int32(*_u8(a,uint32(as)))
D=as
at=bf
goto M
R:av=au+20
goto S
P: *_i32(a,uint32(q))=ay-1
goto Q
A: *_i32(a,uint32(l1)+8)=2
goto g
k:if uint32(c)<=uint32(f){goto b
}
aC=c-1
if az!=0{goto T
}
if f==aC{i=c
goto d
}
bw= *_i32(a,uint32(b)+16)
L=bw+f<<5+40
N=f+1
U:by=int32(*_u8(a,uint32(L)))
if by==0{goto V
}
i=N
d: *_i32(a,uint32(r))=i
goto b
B:if uint32(c)<=uint32(h){goto b
}
br= *_i32(a,uint32(b)+16)
F=h
G=br+h<<4+8
W:bs=int32(*_u8(a,uint32(G)))
if bs!=0{f=F
goto k
}
aA=F+1
if c!=aA{F=aA
G=G+16
goto W
}
goto b
X:J=bv+f<<4+24
K=f+1
Y:bx=int32(*_u8(a,uint32(J)))
if bx==0{goto Z
}
i=K
goto d
T:if f==aC{i=c
goto d
}
bv= *_i32(a,uint32(b)+16)
goto X
Z:aD=K+1
if aD!=c{J=J+16
K=aD
goto Y
}
i=c
goto d
V:aE=N+1
if aE!=c{L=L+32
N=aE
goto U
}
i=c
goto d
l:if uint32(t)<=uint32(y){k=s
goto c
}
aJ= *_i32(a,uint32(b)+16)
if aG!=0{goto aa
}
k=aJ+y<<5
goto c
D:if uint32(t)<=uint32(j){k=s
goto c
}
bE= *_i32(a,uint32(b)+16)
P=j
Q=bE+j<<4+8
ab:bF=int32(*_u8(a,uint32(Q)))
if bF!=0{y=P
goto l
}
aH=P+1
if t!=aH{P=aH
Q=Q+16
goto ab
}
k=s
goto c
aa:u=aJ+y<<4
goto F
G:aL= *_i32(a,uint32(u))
bI=int32(*_u8(a,uint32(aL)+8))
v=aL
aM=bI
goto H
I:d= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(r))
bJ= *_i32(a,uint32(b)+8)
aN=bJ&4
if aN!=0{goto ac
}
W= -1
if uint32(d)<=uint32(l){o=W
goto e
}
bM= *_i32(a,uint32(b)+16)
X=l
Y=bM+l<<5+8
ad:bN=int32(*_u8(a,uint32(Y)))
if bN!=0{g=X
aQ=W
goto r
}
aP=X+1
if d!=aP{X=aP
Y=Y+32
goto ad
}
o=W
e:if o==0{goto h
}
ae=aF
goto m
r:if uint32(d)<=uint32(g){o=aQ
goto e
}
aR=d-1
if aN!=0{goto ae
}
if g==aR{n=d
goto f
}
bP= *_i32(a,uint32(b)+16)
ab=bP+g<<5+40
ac=g+1
af:bR=int32(*_u8(a,uint32(ab)))
if bR==0{goto ag
}
n=ac
f: *_i32(a,uint32(r))=n
o=0
goto e
ac:T= -1
if uint32(d)<=uint32(l){o=T
goto e
}
bK= *_i32(a,uint32(b)+16)
U=l
V=bK+l<<4+8
ah:bL=int32(*_u8(a,uint32(V)))
if bL!=0{g=U
aQ=T
goto r
}
aO=U+1
if d!=aO{U=aO
V=V+16
goto ah
}
o=T
goto e
ai:Z=bO+g<<4+24
aa=g+1
aj:bQ=int32(*_u8(a,uint32(Z)))
if bQ==0{goto ak
}
n=aa
goto f
ae:if g==aR{n=d
goto f
}
bO= *_i32(a,uint32(b)+16)
goto ai
ak:aS=aa+1
if aS!=d{Z=Z+16
aa=aS
goto aj
}
n=d
goto f
ag:aT=ac+1
if aT!=d{ab=ab+32
ac=aT
goto af
}
n=d
goto f
J:aV= *_i32(a,uint32(v))
aW=aV+8
bS=int32(*_u8(a,uint32(aV)+17))
if bS==0{z=aW
goto n
}
ad=aW
goto K
}
func Fn8573(m*base.Module,l0 int32,l1 int32){a:=m.M
var aO,aP,aQ,t,Z,aR,aa,aS,ab,ac,aT,aU,d,ad,l,aV int32
var aW,aX,aY,aZ,ae,af,ag,ah,ai,aj,a0,a1,x,y,z,ak int32
var al,a2,a3,a4,am,a5,A,an,ao,ap,aq,a6,B,ar,a7,u int32
var n,as,a8,a9,ba,bb,bc,bd,be,b,bf,f,o,bg,bh,C int32
var D,bi,at,bj,E,F,bk,au,G,H,bl,bm,bn,bo,av,p int32
var q,g,bp,aw,bq,I,J,br,ax,bs,K,L,bt,ay,v,az int32
var h,r,aA,aB,bu,s,aC,c,i,bv,aD,N,bw,O,P,bx int32
var aE,Q,by,R,S,bz,aF,e,aG,aH,bA,bB,T,U,bC,aI int32
var V,W,bD,aJ,j,k,aK,aL,aM,bE,X,aN,bF,w,bG,Y int32
var bH int64
aO=m.G0
aP=m.G4
if aO-aP<65536{goto s
}
aQ=m.G0
t=aQ-16
m.G0=t
Z=1
aR= *_i32(a,uint32(l0)+28)
if aR!=Z{goto t
}
ac=l0+48
aT=int32(*_u8(a,uint32(l0)+56))
if aT==10{goto u
}
d=ac
v:ad=int32(*_u8(a,uint32(d)+8))
if ad==7{goto w
}
af=ad
x:if af==8{goto y
}
ag=1
ah=d
ai=9
aj=6
z:Fn11503(m,ai,ag,0,aj,ah)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
e:m.G0=t+16
return
s:base.Wasm_trap_unreachable()
for{}
i:bf= *_i32(a,uint32(b)+24)
if bf==0{goto A
}
f=b+32
o= *_i32(a,uint32(b)+20)
bg=int32(*_u8(a,uint32(b)+8))
if bg&4!=0{goto B
}
if o!=0{goto C
}
*_i32(a,uint32(f))=0
j:H= *_i32(a,uint32(l0)+32)
if H==0{goto f
}
bl= *_i32(a,uint32(H)+12)
bm=int32(*_u8(a,uint32(bl)))
if bm==1{goto f
}
bn= *_i32(a,uint32(H))
bo=int32(*_u8(a,uint32(bn)+27))
if bo==0{goto e
}
f:av=2
p=0
q= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(f))
bp= *_i32(a,uint32(b)+8)
aw=bp&4
if aw!=0{goto D
}
if uint32(q)<=uint32(g){h=p
goto b
}
bs= *_i32(a,uint32(b)+16)
K=g
L=bs+g<<5+8
E:bt=int32(*_u8(a,uint32(L)))
if bt!=0{v=K
goto k
}
ay=K+1
if q!=ay{K=ay
L=L+32
goto E
}
h=p
b:r=h
F:if r==0{Y=av
goto l
}
aA=int32(*_u8(a,uint32(r)+8))
if aA==12{goto G
}
s=r
aC=aA
H:if aC&255==0{goto I
}
aK= *_i32(a,uint32(s)+8)
if aK&65280==0{w=s
goto m
}
if aK&255==10{goto J
}
X=s
K:aN= *_i32(a,uint32(X))
bF= *_i32(a,uint32(aN))
*_i32(a,uint32(aN))=bF+1
w=X
m:bG= *_i32(a,uint32(w)+8)
bH= *_i64(a,uint32(w))
*_i64(a,uint32(l1))=bH
Y=bG
l: *_i32(a,uint32(l1)+8)=Y
goto e
y:x=0
y= *(*int32)(unsafe.Add(a,_consts[104]))
if y==x{B=x
goto n
}
z= *_i32(a,uint32(y)+12)
ak=int32(*_u8(a,uint32(z)))
if ak==1{aq=z
goto o
}
al= *_i32(a,uint32(y))
a2=int32(*_u8(a,uint32(al)+24))
if a2&252==204{goto L
}
A=z
an=ak
M:switch an-1{case 0:aq=A
goto o
case 1:goto N
default:B=x
}
n:ar=B
O: *_i32(a,uint32(t))=ar
Fn10898(m,0,8192,9041755,t)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
u= *_i32(a,uint32(d))
n= *_i32(a,uint32(u)+24)
if n==0{goto p
}
as= *_i32(a,uint32(n))
if uint32(as)<2{goto p
}
a8=int32(*_u8(a,uint32(n)+4))
if a8&64==0{goto P
}
Q:a9=Fn13279(m,n)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(u)+24)=a9
p:bb= *_i32(a,uint32(u)+20)
bc= *_i32(a,uint32(bb)+56)
bd=m.T0[bc].(func(*base.Module,int32)int32)(m,u)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
b=bd
goto i
g:a1= *_i32(a,uint32(d))
b=a1
goto i
t:aa=1
Fn11502(m,aa,aa)
a=m.M
aS=m.ExcPending
if aS==0{ab=0
ag=ab
ah=0
ai=Z
aj=ab
goto z
}
a:return
u:aU= *_i32(a,uint32(ac))
d=aU+8
goto v
w:l= *_i32(a,uint32(d))
aV= *_i32(a,uint32(l))
if uint32(aV)<2{goto g
}
aW=Fn13279(m,l)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=aW
aY=int32(*_u8(a,uint32(l)+4))
if aY&64!=0{goto g
}
aZ= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aZ-1
ae=int32(*_u8(a,uint32(d)+8))
if ae==7{goto g
}
af=ae
goto x
o:a6= *_i32(a,uint32(aq)+8)
B=a6+20
goto n
N:ao= *_i32(a,uint32(A)+8)
if ao!=0{goto R
}
ap=8749315
S:ar=ap
goto O
L:a3= *(*int32)(unsafe.Add(a,_consts[105]))
a4= *_i32(a,uint32(al)+16)
am= *_i32(a,uint32(a3+a4<<2))
a5=int32(*_u8(a,uint32(am)))
A=am
an=a5
goto M
R:ap=ao+20
goto S
P: *_i32(a,uint32(n))=as-1
goto Q
A: *_i32(a,uint32(l1)+8)=2
goto e
h: *_i32(a,uint32(f))=G
goto j
q:G=o
goto h
C:bj= *_i32(a,uint32(b)+16)
E=0
F=bj+8
T:bk=int32(*_u8(a,uint32(F)))
if bk!=0{G=E
goto h
}
au=E+1
if o!=au{E=au
F=F+32
goto T
}
goto q
U:bh= *_i32(a,uint32(b)+16)
C=0
D=bh+8
V:bi=int32(*_u8(a,uint32(D)))
if bi!=0{G=C
goto h
}
at=C+1
if o!=at{C=at
D=D+16
goto V
}
goto q
B:if o!=0{goto U
}
*_i32(a,uint32(f))=0
goto j
k:if uint32(q)<=uint32(v){h=p
goto b
}
az= *_i32(a,uint32(b)+16)
if aw!=0{goto W
}
h=az+v<<5
goto b
D:if uint32(q)<=uint32(g){h=p
goto b
}
bq= *_i32(a,uint32(b)+16)
I=g
J=bq+g<<4+8
X:br=int32(*_u8(a,uint32(J)))
if br!=0{v=I
goto k
}
ax=I+1
if q!=ax{I=ax
J=J+16
goto X
}
h=p
goto b
W:r=az+v<<4
goto F
G:aB= *_i32(a,uint32(r))
bu=int32(*_u8(a,uint32(aB)+8))
s=aB
aC=bu
goto H
I:c= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(f))
bv= *_i32(a,uint32(b)+8)
aD=bv&4
if aD!=0{goto Y
}
Q= -1
if uint32(c)<=uint32(i){k=Q
goto c
}
by= *_i32(a,uint32(b)+16)
R=i
S=by+i<<5+8
Z:bz=int32(*_u8(a,uint32(S)))
if bz!=0{e=R
aG=Q
goto r
}
aF=R+1
if c!=aF{R=aF
S=S+32
goto Z
}
k=Q
c:if k==0{goto f
}
Y=av
goto l
r:if uint32(c)<=uint32(e){k=aG
goto c
}
aH=c-1
if aD!=0{goto aa
}
if e==aH{j=c
goto d
}
bB= *_i32(a,uint32(b)+16)
V=bB+e<<5+40
W=e+1
ab:bD=int32(*_u8(a,uint32(V)))
if bD==0{goto ac
}
j=W
d: *_i32(a,uint32(f))=j
k=0
goto c
Y:N= -1
if uint32(c)<=uint32(i){k=N
goto c
}
bw= *_i32(a,uint32(b)+16)
O=i
P=bw+i<<4+8
ad:bx=int32(*_u8(a,uint32(P)))
if bx!=0{e=O
aG=N
goto r
}
aE=O+1
if c!=aE{O=aE
P=P+16
goto ad
}
k=N
goto c
ae:T=bA+e<<4+24
U=e+1
af:bC=int32(*_u8(a,uint32(T)))
if bC==0{goto ag
}
j=U
goto d
aa:if e==aH{j=c
goto d
}
bA= *_i32(a,uint32(b)+16)
goto ae
ag:aI=U+1
if aI!=c{T=T+16
U=aI
goto af
}
j=c
goto d
ac:aJ=W+1
if aJ!=c{V=V+32
W=aJ
goto ab
}
j=c
goto d
J:aL= *_i32(a,uint32(s))
aM=aL+8
bE=int32(*_u8(a,uint32(aL)+17))
if bE==0{w=aM
goto m
}
X=aM
goto K
}
func Fn9365(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,e,o,h,p,f,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,i,b,F,j,c,d,G,k,H,I,J int32
var K,l,L,N,g,O,P,Q,R,S,T int32
var U int64
n=m.G0
e=n-16
m.G0=e
o= *_i32(a,uint32(l0)+28)
if o!=1{goto c
}
r=int32(*_u8(a,uint32(l0)+56))
switch r-1{case 0:goto d
case 1,2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
default:}
S= *(*int32)(unsafe.Add(a,_consts[106]))
T= *_i32(a,uint32(S)+40)
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=T
a:m.G0=e+16
return
c:h=1
Fn11502(m,h,h)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
q=m.ExcPending
if q==0{goto a
}
b:return
k:K= *_i32(a,uint32(l0)+48)
U=int64(*_i32(a,uint32(K)+16))
l=Fn13327(m,28094152,U)
a=m.M
if l==0{goto l
}
L= *_i32(a,uint32(l))
N= *_i32(a,uint32(L)+8)
g=N
m:if g!=0{goto n
}
Q= *(*int32)(unsafe.Add(a,_consts[106]))
R= *_i32(a,uint32(Q)+192)
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=R
goto a
j:E= *_i32(a,uint32(l0)+48)
i= *_i32(a,uint32(E)+16)
b= *_i32(a,uint32(i)+4)
F=int32(*_u8(a,uint32(i)+16))
if F&4!=0{goto o
}
*_i32(a,uint32(l1))=b
I=int32(*_u8(a,uint32(b)+4))
if I&64!=0{goto p
}
J= *_i32(a,uint32(b))
*_i32(a,uint32(b))=J+1
*_i32(a,uint32(l1)+8)=262
goto a
i:C= *(*int32)(unsafe.Add(a,_consts[106]))
D= *_i32(a,uint32(C)+184)
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=D
goto a
h:A= *(*int32)(unsafe.Add(a,_consts[106]))
B= *_i32(a,uint32(A)+120)
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=B
goto a
g:y= *(*int32)(unsafe.Add(a,_consts[106]))
z= *_i32(a,uint32(y)+220)
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=z
goto a
f:w= *(*int32)(unsafe.Add(a,_consts[106]))
x= *_i32(a,uint32(w)+216)
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=x
goto a
e:u= *(*int32)(unsafe.Add(a,_consts[106]))
v= *_i32(a,uint32(u)+212)
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=v
goto a
d:s= *(*int32)(unsafe.Add(a,_consts[106]))
t= *_i32(a,uint32(s)+248)
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=t
goto a
o:j=b+20
c=Fn37997(m,j)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
H=0
*_u8(a,uint32(c+k))=uint8(H)
goto a
q:base.MemoryCopy(m,k,j,c)
goto r
p: *_i32(a,uint32(l1)+8)=6
goto a
l:g=0
goto m
n: *_i32(a,uint32(e))=g
O=Fn13852(m,0,9521608,e)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=O
goto a
}
func Fn9648(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,L,c,s,N,t,O,h,u,v,w,P,Q,R,S,T int32
var b,U,i,V,j,W,X,x,k,Y,d,y,Z,l,z,n int32
var aa,A,o,ab,ac,ad,B,C,ae,af,p,ag,D,ah,E,F int32
var q,ai int32
var aj,G,e,f,H,I,g,J,K,ak int64
_=ac
r=0
L=m.G0
c=L-16
m.G0=c
s=1
N= *_i32(a,uint32(l0)+28)
if N!=s{goto f
}
h=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u!=4{goto g
}
G= *_i64(a,uint32(h))
*_i64(a,uint32(c)+8)=G
e=G
h:T=m.G0
b=T-48
m.G0=b
if e<0{goto i
}
X=0
*_u8(a,uint32(b)+36)=uint8(X)
x=b+36
g=e
j:k=x-1
J=10
K=base.I64_div_u_s(g,J)
Y=base.I32_wrap_i64(g-K*J)|48
*_u8(a,uint32(k))=uint8(Y)
if 9<uint64(g){x=k
g=K
goto j
}
d=k
k:y=0
Z=Fn37997(m,d)
a=m.M
l=Z+d
if d==y{goto b
}
if l==0{goto b
}
z=1
if uint32(l)<=uint32(d){o=z
goto d
}
n=d
l:aa=int32(*_u8(a,uint32(n)))
if 10<=uint32((aa-48)&255){goto b
}
A=n+1
if l!=A{n=A
goto l
}
o=z
d:if o==0{goto m
}
B=y
n:m.G0=b+48
if B== -1{goto c
}
C= *_i32(a,uint32(l0)+16)
ae= *_i32(a,uint32(C)+16)
ak= *_i64(a,uint32(c)+8)
Fn11635(m,ae,C,8468567,4,ak)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
o:p= *_i32(a,uint32(l0)+16)
ag= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ag
*_i32(a,uint32(l1))=p
if D&65280==0{goto c
}
ah= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ah+1
c:m.G0=c+16
return
e:Fn11503(m,F,q,0,q,E)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
f:t=1
Fn11502(m,t,t)
a=m.M
O=m.ExcPending
if O==0{E=r
F=s
q=r
goto e
}
a:return
g:v=1
if u==v{goto p
}
R=Fn11526(m,h,c+8,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{E=h
F=9
q=v
goto e
}
aj= *_i64(a,uint32(c)+8)
e=aj
goto h
p:w= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(w)+16)
Fn11632(m,P,w,8468567,4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto o
i:U=0
*_u8(a,uint32(b)+36)=uint8(U)
i=b+35
f=0-e
q:H=10
I=base.I64_div_u_s(f,H)
V=base.I32_wrap_i64(f-I*H)|48
*_u8(a,uint32(i))=uint8(V)
j=i-1
if 9<uint64(f){i=j
f=I
goto q
}
W=45
*_u8(a,uint32(j))=uint8(W)
d=j
goto k
b:o=0
goto d
m: *_i32(a,uint32(b))=8468567
ab= *(*int32)(unsafe.Add(a,_consts[107]))
ac=Fn11991(m,ab,0,9057210,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
B= -1
goto n
}
func Fn10237(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,F,b,c,G,H,I,i,J,K,j,k,L,N,l,O int32
var P,n,o,Q,R,p,S,T,q,r,U,V,s,W,X,t int32
var u,v,Y,d,Z,aa,g,ab,ac,h,ad,ae,w,af,ag,x int32
var ah,y,ai,aj,ak,z,al,A,am,an,ao,B,ap,C,aq,ar int32
var as,D,at,E,au,av,aw,ax,ay,e int32
f=0
F=m.G0
b=F-96
m.G0=b
c= *_i32(a,uint32(l0)+8)
if c==f{e=f
goto b
}
G= *_i32(a,uint32(c)+152)
if G==0{e=f
goto b
}
*_i32(a,uint32(b)+24)=776
*_i32(a,uint32(b)+16)=c+288
if l1!=0{goto h
}
k=2
i: *_i32(a,uint32(b)+40)=k
if l2!=0{goto j
}
o=2
k: *_i32(a,uint32(b)+56)=o
if l3!=0{goto l
}
r=2
m: *_i32(a,uint32(b)+72)=r
if l4!=0{goto n
}
u=2
o: *_i32(a,uint32(b)+88)=u
v= *_i32(a,uint32(c)+152)
Y=int32(*_u8(a,uint32(v)+6))
if Y&4==0{h=v
goto c
}
d=Fn11446(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(c)+152)
base.MemoryCopy(m,d,aa,int32(156))
g= *_i32(a,uint32(d)+8)
ab=int32(*_u8(a,uint32(g)+4))
if ab&64!=0{h=d
goto c
}
ac= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ac+1
h=d
c:ad= *_i32(a,uint32(c)+164)
ae= *_i32(a,uint32(c)+160)
w=0
Fn12023(m,h,ad,ae,b,5,b+16,w,w)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=int32(*_u8(a,uint32(b)+41))
if ag==0{goto d
}
x= *_i32(a,uint32(b)+32)
ah= *_i32(a,uint32(x))
y=ah-1
*_i32(a,uint32(x))=y
if y!=0{goto d
}
ai= *_i32(a,uint32(b)+32)
Fn11415(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d:ak=int32(*_u8(a,uint32(b)+57))
if ak==0{goto e
}
z= *_i32(a,uint32(b)+48)
al= *_i32(a,uint32(z))
A=al-1
*_i32(a,uint32(z))=A
if A!=0{goto e
}
am= *_i32(a,uint32(b)+48)
Fn11415(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
e:ao=int32(*_u8(a,uint32(b)+73))
if ao==0{goto f
}
B= *_i32(a,uint32(b)+64)
ap= *_i32(a,uint32(B))
C=ap-1
*_i32(a,uint32(B))=C
if C!=0{goto f
}
aq= *_i32(a,uint32(b)+64)
Fn11415(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f:as=int32(*_u8(a,uint32(b)+89))
if as==0{goto g
}
D= *_i32(a,uint32(b)+80)
at= *_i32(a,uint32(D))
E=at-1
*_i32(a,uint32(D))=E
if E!=0{goto g
}
au= *_i32(a,uint32(b)+80)
Fn11415(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
g:aw=int32(*_u8(a,uint32(b)+8))
if aw==0{goto p
}
Fn13640(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b))
e=ay
b:m.G0=b+96
return e
h:H=Fn37997(m,l1)
a=m.M
I= *_i32(a,uint32(c)+4)
i=Fn10228(m,l1,H,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+32)=i
K=int32(*_u8(a,uint32(i)+4))
if K&64!=0{goto q
}
j=262
r:k=j
goto i
a:return 0
q:j=6
goto r
j:L=Fn37997(m,l2)
a=m.M
N= *_i32(a,uint32(c)+4)
l=Fn10228(m,l2,L,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+48)=l
P=int32(*_u8(a,uint32(l)+4))
if P&64!=0{goto s
}
n=262
t:o=n
goto k
s:n=6
goto t
l:Q=Fn37997(m,l3)
a=m.M
R= *_i32(a,uint32(c)+4)
p=Fn10228(m,l3,Q,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+64)=p
T=int32(*_u8(a,uint32(p)+4))
if T&64!=0{goto u
}
q=262
v:r=q
goto m
u:q=6
goto v
n:U=Fn37997(m,l4)
a=m.M
V= *_i32(a,uint32(c)+4)
s=Fn10228(m,l4,U,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+80)=s
X=int32(*_u8(a,uint32(s)+4))
if X&64!=0{goto w
}
t=262
x:u=t
goto o
w:t=6
goto x
p:e=0
goto b
}
func Fn10519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,b,j,w,x,y,z,A,B,C,D,g,h,E,F,k int32
var G,l,H,I,J,K,L,N,O,P,n,Q,d,R,o,p int32
var S,q,f,T,e,U,r,i,V,W,X,Y,s,t,u,Z int32
var aa,ab,ac,c,ad,ae,af int32
var ag,ah int64
v=m.G0
b=v-128
m.G0=b
*_i64(a,uint32(b)+112)=0
if l2!=0{goto f
}
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+112
*_i32(a,uint32(b))=b+120
B=Fn11538(m,A,8784366,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto b
}
d:D= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(D-32))
if g!=0{goto g
}
h:Fn13880(m,8521288,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+128
return
f:j= *_i32(a,uint32(l0)+28)
if l3!=0{goto i
}
*_i32(a,uint32(b)+32)=b+44
y=Fn11538(m,j,9240643,b+32)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!= -1{goto d
}
goto b
i: *_i32(a,uint32(b)+20)=b+112
*_i32(a,uint32(b)+16)=b+44
w=Fn11538(m,j,8784385,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!= -1{goto d
}
goto b
a:return
j:F=int32(*_u8(a,uint32(g)+14))
if F==1{goto k
}
if l2!=0{goto l
}
ag= *_i64(a,uint32(b)+120)
N= *_i32(a,uint32(b)+112)
O=Fn37510(m,h,ag,N,b+48)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto e
}
*_i32(a,uint32(l1)+8)=2
goto b
g:h= *_i32(a,uint32(g))
if h!=0{goto j
}
goto h
k:k=0
Fn13876(m,k,9049254,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
e:n=b+48
Q= *_i32(a,uint32(b)+112)
d=0
R= *_i32(a,uint32(l0)+16)
o=R-32
p= *_i32(a,uint32(o))
if p==d{c=d
goto c
}
S=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
if S!=114{c=d
goto c
}
q= *_i32(a,uint32(p))
if q==0{c=d
goto c
}
ah= *_i64(a,uint32(n)+16)
f=Fn37423(m,q,ah,Q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if f==0{c=d
goto c
}
e=Fn11436(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(e)+4)=f
r=0
*_i32(a,uint32(e))=r
*_i64(a,uint32(e)+8)=0
i= *_i32(a,uint32(o))
*_i32(a,uint32(e)+16)=i
V= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=V+1
if f==r{goto m
}
W= *_i32(a,uint32(f)+12)
X= *_i32(a,uint32(W))
Y= *_i32(a,uint32(X)+24)
s=int32(uint32(Y)>>6)&1
n:if 0<s{goto o
}
t=23656436
p:u=Fn11205(m,t,e,0,9137603)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(n)+8)
ab=Fn11471(m,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(u)+112)=ab
c=u
c:if c!=0{goto q
}
*_i32(a,uint32(l1)+8)=2
goto b
l:l= *_i32(a,uint32(b)+44)
H= *_i32(a,uint32(l)+16)
if H==0{goto r
}
J= *_i32(a,uint32(b)+112)
K=Fn37509(m,h,l+20,J,b+48)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto e
}
*_i32(a,uint32(l1)+8)=2
goto b
r:Fn11516(m,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
m:s= -1
goto n
o:t=23656400
goto p
q:ad= *_i32(a,uint32(c)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=ad
ae=int32(*_u16(a,uint32(c)+80))
af=ae|16
*_u16(a,uint32(c)+80)=uint16(af)
goto b
}
func Fn11060(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,k,K,ai,aj,p,e,ak,L,al,N,O,q,am,an,l int32
var ao,P,r,ap,Q,b,f,g,s,t,u,h,v,w,x,y int32
var z,R,S,T,A,U,B,C,V,W,n,o,D,E,F,G int32
var X,Y,Z,H,aa,I,ab,ac,ad,i,J,ae,c,af,aq,ar int32
var ag,as,j,at,au int32
var ah,av,aw int64
_=ap
d= *_i32(a,uint32(l0)+12)
if 5119<uint32(d){b=d
goto a
}
k= *_i32(a,uint32(l0))
if d==0{goto h
}
K= *_i32(a,uint32(l0)+4)
if K==k{p=k
e=d
goto b
}
if d!=0{goto i
}
j:ai= *_i32(a,uint32(l0)+12)
aj= *_i32(a,uint32(l0))
p=aj
e=ai
b: *_i32(a,uint32(l0)+4)=p
ak=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if ak&1!=0{goto k
}
L=320
l:ah= *_i64(a,uint32(L)+uint32(_consts[110]))
if 0<ah{goto m
}
n:al= *_i32(a,uint32(l0)+8)
N=al-e
if N<=0{b=e
goto a
}
O=e
q=N
o:am= *_i32(a,uint32(l0))
an= *(*int32)(unsafe.Add(a,_consts[111]))
l=m.T0[an].(func(*base.Module,int32,int32)int32)(m,am+O,q)
a=m.M
ao=m.ExcPending
if ao!=0{goto p
}
P= *_i32(a,uint32(l0)+12)
if l<=0{b=P
goto a
}
r=l+P
*_i32(a,uint32(l0)+12)=r
ap=28087264
aw= *(*int64)(unsafe.Add(a,_consts[112]))
*(*int64)(unsafe.Add(a,_consts[112]))=aw+base.I64_extend_i32_u(l)
Q=q-l
if 0<Q{O=r
q=Q
goto o
}
b=r
a:f= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l0)+20)
t=int32(*_i8(a,uint32(s)))
u=Fn37982(m,g,t,b)
a=m.M
if u==0{goto q
}
h=u
r:v=g-h+b
if f<v{goto s
}
w=v
t:x=0
if w==x{B=x
goto c
}
y=s
z=h
R=w
u:S=int32(*_u8(a,uint32(y)))
T=int32(*_u8(a,uint32(z)))
if S==T{goto v
}
B=S-T
c:if B!=0{goto w
}
W=0
if l2==W{goto d
}
n=u
x:o=g-n+b
if f<o{goto y
}
D=o
z:E=0
if D==E{I=E
goto e
}
F=s
G=n
X=D
A:Y=int32(*_u8(a,uint32(F)))
Z=int32(*_u8(a,uint32(G)))
if Y==Z{goto B
}
I=Y-Z
e:ab=0
if base.B2i32(I==ab)&base.B2i32(f<=o)==ab{goto C
}
*_i32(a,uint32(l2))=1
d:i=h-g
J=W
f:if i==0{goto D
}
ae=5119
if uint32(ae)<=uint32(i){goto E
}
c=i
F:if c!=0{goto G
}
H:af=l1+c
aq=0
*_u8(a,uint32(af))=uint8(aq)
if J!=0{j=c
goto g
}
ar=int32(*_u8(a,uint32(af-1)))
if ar!=13{j=c
goto g
}
ag=c-1
as=0
*_u8(a,uint32(l1+ag))=uint8(as)
j=ag
g:at= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=at-j
au= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=au+j
return j
h:p=k
e=0
goto b
i:base.MemoryCopy(m,k,K,d)
goto j
k:L=480
goto l
m:av= *(*int64)(unsafe.Add(a,_consts[112]))
if ah<av{b=e
goto a
}
goto n
p:return 0
q:i=b
J=1
goto f
s:w=f
goto t
v:A=1
U=R-A
if U!=0{y=y+A
z=z+A
R=U
goto u
}
B=x
goto c
w:C=1
V=Fn37982(m,h+C,t,v-C)
a=m.M
if V!=0{h=V
goto r
}
i=b
J=C
goto f
y:D=f
goto z
B:H=1
aa=X-H
if aa!=0{F=F+H
G=G+H
X=aa
goto A
}
I=E
goto e
C:ac=1
ad=Fn37982(m,n+ac,t,o-ac)
a=m.M
if ad!=0{n=ad
goto x
}
goto d
D:return 0
E:c=ae
goto F
G:base.MemoryCopy(m,l1,g,c)
goto H
}
func Fn11384(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,p,q,r,s,t,u,v,e,c,g,f,d,w,x,h int32
var i,b,j,y,z,k,A,l,B,n,C int32
o=int32(*_u8(a,uint32(l1)+24))
switch o-42{case 0,120:goto c
case 1,2,4,5,35,83,109,110,127,156,161,166:goto d
default:case 36,84:goto e
case 65:goto f
case 145,146,153:goto g
}
a:return
g:u= *_i32(a,uint32(l0)+124)
v= *_i32(a,uint32(l2)+8)
e= *_i32(a,uint32(u+v<<4))
c= *_i32(a,uint32(e)+20)
if c==0{goto b
}
g= *_i32(a,uint32(e)+8)
f=32-g<<2&16
d= *_i32(a,uint32(e)+16)
if c&1!=0{goto h
}
h=d
i=c
i:if c==1{goto b
}
b=h
j=i
j:y=int32(*_u8(a,uint32(b+8)))
if y!=0{goto k
}
l:k=b+(0-g<<2&16)
A=int32(*_u8(a,uint32(k+40)))
if A!=0{goto m
}
n:n=j-2
if n!=0{b=b+f+f
j=n
goto j
}
b:C= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l1)+16)=l2+C-l1
goto a
f:s=int32(*_u8(a,uint32(l2)+16))
if s&1!=0{goto a
}
t= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l1)+8)=t
return
e:r= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l1)+16)=l2+r-l1
return
d:q= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l1)+8)=q
return
c:p= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l1)+4)=p
return
h:w=int32(*_u8(a,uint32(d)+8))
if w!=0{goto o
}
p:h=d+f
i=c-1
goto i
o:x= *_i32(a,uint32(d))
*_i64(a,uint32(d))=base.I64_extend_i32_s(l2+x-l1)
goto p
k:z= *_i32(a,uint32(b))
*_i64(a,uint32(b))=base.I64_extend_i32_s(l2+z-l1)
goto l
m:l=k+32
B= *_i32(a,uint32(l))
*_i64(a,uint32(l))=base.I64_extend_i32_s(l2+B-l1)
goto n
}
func Fn12806(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,b,q,r,K,L,s,h,N,O,P,Q,t,c,u,v int32
var R,i,w,x,e,S,f,j,y,k,T,U,z,A,V,W int32
var X,Y,Z,aa,ab,ac,ad,ae,B,l,af,C,D,g,ag,E int32
var F,G,H,n,ah,o,ai,aj,d,I,ak,p int32
J=m.G0
b=J-32
m.G0=b
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+8)=0
q= *_i32(a,uint32(l1)+8)
r=l0+q
K=int32(*_u8(a,uint32(r)+8))
if K!=0{goto h
}
Fn12090(m,q,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
s=28089048
i:h=0
N=Fn11607(m,s,h,h,h,b+12,b+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto j
}
W= *_i32(a,uint32(l1)+4)
X= *_i32(a,uint32(W))
*_i32(a,uint32(b))=X
Y= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=Y
Fn13878(m,8633979,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+8)
Fn11415(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l0))
p=ac
b:m.G0=b+32
return p
c: *_i32(a,uint32(d)+28)=G
*_i32(a,uint32(d)+24)=I
*_i32(a,uint32(d)+16)=j
*_i32(a,uint32(d)+12)=c
ak= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+32)=ak
p=l1+28
goto b
d:n=H<<4
ah= *(*int32)(unsafe.Add(a,_consts[113]))
o= *(*int32)(unsafe.Add(a,_consts[114]))
if uint32(ah-o)<uint32(n){goto k
}
*(*int32)(unsafe.Add(a,_consts[114]))=o+n
d=o
I=f
goto c
e:ag= *_i32(a,uint32(c)+60)
E= *_i32(a,uint32(c)+20)
if uint32(E)<uint32(g){goto l
}
F=g
m:G=g
H=ag+D-F
goto d
f:l= *_i32(a,uint32(l1)+16)
af= *_i32(a,uint32(c)+44)
C=l+af+3
if B&255==1{G=l
H=C
goto d
}
D=C
g=l
goto e
n:Fn12102(m,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*_u8(a,uint32(c)))
B=ae
goto f
h:s=r
goto i
a:return 0
j:P= *(*int32)(unsafe.Add(a,_consts[99]))
if P!=0{goto o
}
t= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(c)+4)
if u&4194304!=0{goto p
}
e= *_i32(a,uint32(b)+24)
if e==0{goto q
}
S= *_i32(a,uint32(e))
*_i32(a,uint32(e))=S+1
f=35652360
j=e
g:y=int32(*_u8(a,uint32(c)))
if y!=2{B=y
goto f
}
k= *_i32(a,uint32(c)+36)
if k&1!=0{goto r
}
z=k
s:if z==0{goto n
}
A= *_i32(a,uint32(l1)+16)
V= *_i32(a,uint32(c)+44)
D=A+V+3
g=A
goto e
o:Q= *_i32(a,uint32(l0))
p=Q
goto b
p:v=c-48
R= *_i32(a,uint32(v))
*_i32(a,uint32(v))=R+1
i= *_i32(a,uint32(b)+24)
if i!=0{goto t
}
w=37748736
u:if i!=0{goto v
}
x=t
w:f=u&8388608|w
j=x
goto g
t:w=37749512
goto u
v:x=i
goto w
q:f=33554432
j=t
goto g
r:T= *(*int32)(unsafe.Add(a,_consts[97]))
U= *_i32(a,uint32(T+k))
z=U
goto s
l:F=E
goto m
k:ai=Fn12045(m,n)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=ai
I=f|262144
goto c
}
func Fn12831(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,g,B,e,l,C,D,E,F,G,H,I,J,K,L,N int32
var O,n,o,P,p,q,Q,R,S,r,b,s,T,c,U,j int32
var V,t,W,u,X,Y,Z,h,aa,i,ab,ac,v,ad,ae,k int32
var af,ag,ah,d,w,ai,x,y,aj,ak,al,am,an,z,ao,ap int32
var aq,ar,as,at,au,av,aw,f int32
var ax int64
_,_,_=ah,aj,ap
A=m.G0
g=A-16
m.G0=g
*_i32(a,uint32(l0))=l1
B= *_i32(a,uint32(l1)+8)
e=l0+B
l=int32(*_u8(a,uint32(e)+8))
if l!=6{goto h
}
C= *_i32(a,uint32(e))
D= *_i32(a,uint32(l1)+16)
E=Fn12832(m,C,D)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
c=E
d:U= *_i32(a,uint32(l1)+8)
j=l0+U
V=int32(*_u8(a,uint32(j)+9))
if V==0{goto e
}
t= *_i32(a,uint32(j))
W= *_i32(a,uint32(t))
u=W-1
*_i32(a,uint32(t))=u
if u!=0{goto e
}
X= *_i32(a,uint32(j))
Fn13802(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
e:Z= *(*int32)(unsafe.Add(a,_consts[99]))
if Z!=0{goto i
}
av= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(c)+32)=av
*_i32(a,uint32(l0)+4)=c
aw= *_i32(a,uint32(l0))
f=aw+28
c:m.G0=g+16
return f
j:n=int32(*_u8(a,uint32(e)+8))
if n==10{goto k
}
p=e
q=n
l:switch q&255-2{case 0,1,16:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8,9,13,15:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 14:goto x
case 17:goto y
default:r=8793884
}
z:b=r
a: *_i32(a,uint32(g))=b
s=0
Fn13876(m,s,8952886,g)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
c=s
goto d
A:K= *_i32(a,uint32(e))
L= *_i32(a,uint32(l1)+16)
N=Fn12830(m,K,L)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
c=N
goto d
B:G= *_i32(a,uint32(e))
H= *_i32(a,uint32(l1)+16)
I=Fn12833(m,G,H)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
c=I
goto d
h:switch l-7{case 0:goto A
case 1:goto B
default:goto j
}
b:return 0
m:r=8787396
goto z
t:base.Wasm_trap_unreachable()
for{}
y:b=8524527
goto a
x:b=9023364
goto a
w:b=9017202
goto a
q:b=8423666
goto a
v:b=8952703
goto a
u:b=8952984
goto a
s:b=8987399
goto a
p:b=8850815
goto a
o:b=8524692
goto a
n:b=8482294
goto a
r:Q= *_i32(a,uint32(p))
R= *_i32(a,uint32(Q)+16)
S= *_i32(a,uint32(R)+4)
b=S+20
goto a
k:o= *_i32(a,uint32(e))
P=int32(*_u8(a,uint32(o)+16))
p=o+8
q=P
goto l
i:if c!=0{goto C
}
D:au= *_i32(a,uint32(l0))
f=au
goto c
C:h= *_i32(a,uint32(c)+12)
aa=int32(*_u8(a,uint32(h)+6))
if aa&4!=0{goto E
}
F:ag=int32(*_u8(a,uint32(c)+26))
if ag&4!=0{goto G
}
*(*int32)(unsafe.Add(a,_consts[114]))=c
goto D
E:i= *_i32(a,uint32(h)+8)
ab=int32(*_u8(a,uint32(i)+4))
if ab&64!=0{k=h
goto f
}
ac= *_i32(a,uint32(i))
v=ac-1
*_i32(a,uint32(i))=v
if v!=0{k=h
goto f
}
Fn11415(m,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
ae= *_i32(a,uint32(c)+12)
k=ae
f:Fn13573(m,k)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto F
G:ah=28089384
d= *(*int32)(unsafe.Add(a,_consts[115]))
w= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[115]))=w
ax= *_i64(a,uint32(w))
*(*int64)(unsafe.Add(a,_consts[114]))=ax
ai= *_i32(a,uint32(d)+4)
x=ai-d
if x==16384{goto H
}
z= *(*int32)(unsafe.Add(a,_consts[116]))
if 31<uint32(z){goto g
}
ao= *(*int32)(unsafe.Add(a,_consts[117]))
if x!=ao{goto g
}
ap=28090640
aq= *(*int32)(unsafe.Add(a,_consts[118]))
*_i32(a,uint32(d)+8)=aq
*(*int32)(unsafe.Add(a,_consts[116]))=z+1
*(*int32)(unsafe.Add(a,_consts[118]))=d
ar= *_i32(a,uint32(l0))
f=ar
goto c
H:y= *(*int32)(unsafe.Add(a,_consts[119]))
if uint32(y)<=31{goto I
}
Fn11415(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
an= *_i32(a,uint32(l0))
f=an
goto c
I:aj=28090648
ak= *(*int32)(unsafe.Add(a,_consts[120]))
*_i32(a,uint32(d)+8)=ak
*(*int32)(unsafe.Add(a,_consts[119]))=y+1
*(*int32)(unsafe.Add(a,_consts[120]))=d
al= *_i32(a,uint32(l0))
f=al
goto c
g:Fn11415(m,d)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
at= *_i32(a,uint32(l0))
f=at
goto c
}
func Fn12933(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,v,w,x,y,z,l,c,f,A,B,n,C,D,d,E int32
var F,o,G,H,e,p,g,h,I,q,J,K,L,r,N,i int32
var j,O,k,P,Q,s,R,S,t int32
var T,U,u,V int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
v=int32(*_u8(a,uint32(b)+204))
if v&2!=0{goto d
}
Fn13803(m,b+56)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13803(m,b+72)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
l= *_i32(a,uint32(l1)+4)
c=l0+l
f=int32(*_u8(a,uint32(c)+8))
A= *_i32(a,uint32(l0)+12)
B=int32(*_u8(a,uint32(A)+5))
if B&16!=0{goto e
}
if f==0{goto f
}
e=c
p=f
g:if p&255==10{goto h
}
U= *_i64(a,uint32(e))
K= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+64)=K
*_i64(a,uint32(b)+56)=U
L=int32(*_u8(a,uint32(e)+9))
if L==0{goto b
}
r= *_i32(a,uint32(e))
N= *_i32(a,uint32(r))
*_i32(a,uint32(r))=N+1
b:i= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(i))
O= *_i32(a,uint32(i)+4)
k= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+80)=k
*_i32(a,uint32(b)+76)=O
*_i32(a,uint32(b)+72)=j
if k&65280!=0{goto i
}
s=k
j:if s&255!=4{goto c
}
u= *_i64(a,uint32(b)+72)
V= *_i64(a,uint32(b)+112)
if u<=V{goto c
}
*_i64(a,uint32(b)+112)=u
c:R=int32(*_u8(a,uint32(l1)+27))
if R!=0{goto k
}
*_i32(a,uint32(b)+104)=0
l: *_i32(a,uint32(l0))=l1
return 1
d:w=Fn12917(m,l0,l1)
a=m.M
x=m.ExcPending
if x==0{return w
}
a:return 0
e:switch f{case 0:goto m
default:case 10:goto n
}
o:d=Fn11437(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i64(a,uint32(d))=111669149698
*_i32(a,uint32(d)+24)=0
F= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=778
T= *_i64(a,uint32(c))
*_i32(a,uint32(c))=d
*_i32(a,uint32(d)+16)=F
*_i64(a,uint32(d)+8)=T
o=d
p: *_i32(a,uint32(b)+64)=778
*_i32(a,uint32(b)+56)=o
goto b
m: *_i32(a,uint32(c)+8)=1
goto o
n:n= *_i32(a,uint32(c))
C= *_i32(a,uint32(n))
*_i32(a,uint32(n))=C+1
D= *_i32(a,uint32(c))
o=D
goto p
f:Fn12090(m,l,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*(*uint8)(unsafe.Add(a,_consts[121])))
e=28089048
p=H
goto g
h:g= *_i32(a,uint32(e))
h= *_i32(a,uint32(g)+8)
I= *_i32(a,uint32(g)+12)
q= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+64)=q
*_i32(a,uint32(b)+60)=I
*_i32(a,uint32(b)+56)=h
if q&65280==0{goto b
}
J= *_i32(a,uint32(h))
*_i32(a,uint32(h))=J+1
goto b
i:P= *_i32(a,uint32(j))
*_i32(a,uint32(j))=P+1
Q=int32(*_u8(a,uint32(b)+80))
s=Q
goto j
k:S= *_i32(a,uint32(l1)+12)
t=l0+S
*_i32(a,uint32(b)+104)=t
*_i32(a,uint32(t)+8)=1
goto l
}
func Fn12965(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,U,d,b,V,W,u,X,Y,g,h,i,v,n,w,o int32
var x,y,Z,e,p,z,aa,ab,A,ac,ad,B,C,D,E,F int32
var G,ae,H,af,I,j,q,J,f,k,K,L,r,N,ag,s int32
var l,O,ah,ai,P,Q,R,S,t,aj,T int32
var ak int64
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
aj= *_i32(a,uint32(l1)+12)
T=l0+aj
*_i32(a,uint32(T)+8)=7
*_i32(a,uint32(T))=23707240
c:return l1+28
b: *_i32(a,uint32(l0))=l1
U= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(U)+20)
b=Fn13257(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l1)+12)
u=l0+W
*_i32(a,uint32(u)+8)=775
*_i32(a,uint32(u))=b
Fn13263(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(b)+16)
g= *_i32(a,uint32(b)+20)
h=Y+g<<4
if uint32(c)<=uint32(d){goto d
}
if d!=0{goto e
}
E=h
F=g
f:G= *_i32(a,uint32(l0)+12)
ae= *_i32(a,uint32(G)+60)
H=4
af= *_i32(a,uint32(G)+44)
I=E
j=d
q=F
J=l0+ae<<(uint(H)%32)+af<<(uint(H)%32)+48
g:if uint32(j)<uint32(c){goto h
}
t=q
i: *_i32(a,uint32(b)+20)=t
*_i32(a,uint32(b)+32)=0
*_i32(a,uint32(b)+24)=c
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(t)
goto c
a:return 0
d:I=h
j=0
q=g
J=l0+48
goto g
e:i=0
v=d
j:n=h+i
w=l0+i
o= *_i32(a,uint32(w+56))
if o!=0{goto k
}
B=1
l: *_i32(a,uint32(n+8))=B
C=i+16
D=v-1
if D!=0{i=C
v=D
goto j
}
E=h+C
F=d+g
goto f
k:x=w+48
if o&255!=10{goto m
}
y= *_i32(a,uint32(x))
Z= *_i32(a,uint32(y)+16)
e=y+8
p=Z
n:if p&65280!=0{goto o
}
A=p
p:ac= *_i32(a,uint32(e)+4)
ad= *_i32(a,uint32(e))
*_i32(a,uint32(n))=ad
*_i32(a,uint32(n+4))=ac
B=A
goto l
m:e=x
p=o
goto n
o:z= *_i32(a,uint32(e))
aa= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aa+1
ab= *_i32(a,uint32(e)+8)
A=ab
goto p
h:f=J
k=I
K=c-j
q:L=8
r= *_i32(a,uint32(f+L))
if r!=0{goto r
}
Q=1
s: *_i32(a,uint32(k+L))=Q
R=16
S=K-1
if S!=0{f=f+R
k=k+R
K=S
goto q
}
t=c+q-j
goto i
r:if r&255==10{goto t
}
s=r
l=f
u:if s&65280!=0{goto v
}
P=s
w:ak= *_i64(a,uint32(l))
*_i64(a,uint32(k))=ak
Q=P
goto s
t:N= *_i32(a,uint32(f))
ag= *_i32(a,uint32(N)+16)
s=ag
l=N+8
goto u
v:O= *_i32(a,uint32(l))
ah= *_i32(a,uint32(O))
*_i32(a,uint32(O))=ah+1
ai= *_i32(a,uint32(l)+8)
P=ai
goto w
}
func Fn13005(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ak,d,e,l,f,t,n,al,u,v,i,J,w,K,L,N int32
var x,am,O,P,Q,an,g,ao,ap,aq,ar,as,at,au,av,R int32
var aw,S,ax,ay,az,aA,aB,aC,aD,c,y,aE,T,z,U,o int32
var p,V,aF,aG,W,A,X,B,C,aH,Y,aI,aJ,Z,aK,aa int32
var aL,ab,ac,q,aM,ad,D,E,r int32
var ae,F,af,G,s,aN,aO,j,ag,aP,ah,aQ,aR,H,aS,k int64
var h,aT,aU int64
var b,ai,I,aj float64
_=aQ
ak=m.G0
d=ak-32
m.G0=d
e=l1
r:l=int32(*_u8(a,uint32(e)+8))
if l!=6{goto s
}
f= *_i32(a,uint32(e))
t=int32(*_i8(a,uint32(f)+20))
if 57<t{c=f
goto b
}
n= *_i32(a,uint32(f)+16)
if t<=47{goto t
}
u:u=f+20
v=d+24
i=0
J=int32(*_u8(a,uint32(u)))
w=base.B2i32(J==45)
K=u+w
ae=int64(*_i8(a,uint32(K)))
if base.B2i32(1<uint32(n))&base.B2i32(ae==48)!=0{g=i
goto c
}
if 19<n-w{g=i
goto c
}
F=ae-48
*_i64(a,uint32(v))=F
if J==45{goto v
}
L=1
w:if n!=L{goto x
}
s=F
y:an=int32(*_u8(a,uint32(u)))
if an==45{goto z
}
if s<0{g=i
goto c
}
A:g=1
c:if g==0{c=f
goto b
}
aN= *_i64(a,uint32(d)+24)
h=aN
i:Y=0
aI=int32(*_u8(a,uint32(l0)+8))
if aI&4!=0{goto B
}
aa= *_i32(a,uint32(l0)+16)
aL= *_i32(a,uint32(l0)+12)
ab= *_i32(a,uint32(aa+(aL|base.I32_wrap_i64(h))<<2))
if ab== -1{D=Y
goto e
}
ac=ab
C:q=ac+aa
aU= *_i64(a,uint32(q)+16)
if aU!=h{goto j
}
aM= *_i32(a,uint32(q)+24)
if aM!=0{goto j
}
E=q
k:r=base.B2i32(E!=0)
f:m.G0=d+32
return r
d: *_i64(a,uint32(d)+24)=k
h=k
goto i
l:r=0
goto f
D:Fn12533(m,e)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto l
b:ah= *_i64(a,uint32(c)+8)
if ah==0{goto E
}
H=ah
F:y= *_i32(a,uint32(l0)+16)
aE= *_i32(a,uint32(l0)+12)
T= *_i32(a,uint32(y+(aE|base.I32_wrap_i64(H))<<2))
if T== -1{goto G
}
z=T+y
U= *_i32(a,uint32(z)+24)
if U==c{B=z
goto m
}
o=z
p=U
H:aS= *_i64(a,uint32(o)+16)
if aS!=H{goto g
}
if p==0{goto g
}
V= *_i32(a,uint32(p)+16)
aF= *_i32(a,uint32(c)+16)
if V!=aF{goto g
}
aG=Fn37983(m,p+20,c+20,V)
a=m.M
if aG==0{B=o
goto m
}
g:W= *_i32(a,uint32(o)+12)
if W== -1{goto I
}
A=W+y
X= *_i32(a,uint32(A)+24)
if X!=c{o=A
p=X
goto H
}
B=A
m:C=B
n:r=base.B2i32(C!=0)
goto f
J:if 1<uint32(l){goto D
}
if l==0{goto K
}
Fn13870(m,8192,9081325,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
L:aD= *(*int32)(unsafe.Add(a,_consts[21]))
c=aD
goto b
M:ay= *_i32(a,uint32(e))
ag= *_i64(a,uint32(ay)+8)
*_i64(a,uint32(d)+8)=ag
*_i64(a,uint32(d))=ag
Fn13870(m,2,9531794,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(e))
aP= *_i64(a,uint32(aA)+8)
k=aP
goto d
N:k=1
goto d
O:k=0
goto d
P:ap=int32(*_u8(a,uint32(l0)+4))
if ap&64==0{goto Q
}
R:b= *_f64(a,uint32(e))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto S
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto T
}
j=base.I64_trunc_sat_f64_s(b)
o:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{goto h
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto h
}
if base.F64_eq(b,base.F64_convert_i64_s(j))!=0{goto h
}
Fn13652(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
h: *_i64(a,uint32(d)+24)=j
au=int32(*_u8(a,uint32(l0)+4))
if au&64!=0{goto p
}
av= *_i32(a,uint32(l0))
R=av-1
*_i32(a,uint32(l0))=R
if R!=0{goto p
}
Fn13315(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto l
U:ao= *_i32(a,uint32(e))
e=ao+8
goto r
V:aO= *_i64(a,uint32(e))
k=aO
goto d
s:switch l-2{case 0:goto O
case 1:goto N
case 2:goto V
case 3:goto P
default:goto J
case 7:goto M
case 8:goto U
}
t:if t!=45{c=f
goto b
}
al=int32(*_u8(a,uint32(f)+21))
if uint32((al-58)&255)<246{c=f
goto b
}
goto u
v:L=2
goto w
x:N=w^ -1+n
af=F
x=K+1
W:am=int32(*_u8(a,uint32(x)))
O=am-48
if 9<uint32(O&255){g=i
goto c
}
G=af*10+base.I64_extend_i32_u(O)&255
*_i64(a,uint32(v))=G
P=1
Q=N-P
if Q!=0{N=Q
af=G
x=x+P
goto W
}
s=G
goto y
z:if s-1<0{g=i
goto c
}
*_i64(a,uint32(v))=0-s
goto A
Q:aq= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aq+1
goto R
S:Fn13653(m,b)
a=m.M
ar=m.ExcPending
if ar==0{j=0
goto o
}
a:return 0
T:Fn13653(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
ai=float64(1.8446744073709552e+19)
I=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),ai)),b)
if base.F64_lt(I,float64(0))!=0{goto X
}
aj=I
Y:j=base.I64_trunc_sat_f64_u(aj)
goto o
X:aj=base.F64_add(I,ai)
goto Y
p:S=0
ax= *(*int32)(unsafe.Add(a,_consts[99]))
if ax==S{h=j
goto i
}
r=S
goto f
K:Fn12084(m,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto L
E:aQ=Fn13772(m,c)
a=m.M
aR= *_i64(a,uint32(c)+8)
H=aR
goto F
G:C=0
goto n
I:C=0
goto n
e:E=D
goto k
B:aT=int64(*_u32(a,uint32(l0)+20))
if uint64(h)<uint64(aT){goto Z
}
aa:E=0
goto k
Z:aJ= *_i32(a,uint32(l0)+16)
Z=aJ+base.I32_wrap_i64(h)<<4
aK=int32(*_u8(a,uint32(Z)+8))
if aK!=0{D=Z
goto e
}
goto aa
q:D=Y
goto e
j:ad= *_i32(a,uint32(q)+12)
if ad!= -1{ac=ad
goto C
}
goto q
goto q
}
func Fn13381(m*base.Module,l0 int32){a:=m.M
var I,J,K,c,d,p,L,N,q,O,r,P,s,t,f,Q int32
var u,j,k,l,v,R,S,g,w,T,b,U,n,x,V,W int32
var X,y,Y,z,Z,A,aa,ab,ac,ad,o,h,ae,af,ag,ah int32
var ai,aj,ak,B,C,al,am,an,D,ao,i,ap,E,aq,ar,as int32
var F,at,au,av,aw,G,ax,ay,H,az,aA,aB,aC int32
var e,aD,aE,aF,aG,aH,aI int64
_,_,_=V,ax,aB
I=m.G0
J=m.G4
if I-J<65536{goto f
}
K=m.G0
c=K-32
m.G0=c
d= *(*int32)(unsafe.Add(a,_consts[122]))
e=base.I64_extend_i32_u(l0)
p=0
L=int32(*_u8(a,uint32(d)+8))
if L&4!=0{goto g
}
r= *_i32(a,uint32(d)+16)
P= *_i32(a,uint32(d)+12)
s= *_i32(a,uint32(r+(P|base.I32_wrap_i64(e))<<2))
if s== -1{j=p
goto c
}
t=s
h:f=t+r
aE= *_i64(a,uint32(f)+16)
if aE!=e{goto d
}
Q= *_i32(a,uint32(f)+24)
if Q!=0{goto d
}
k=f
e:l= *_i32(a,uint32(k))
v= *_i32(a,uint32(l)+20)
if v!=0{goto i
}
j:Fn13373(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aA&-524297|8
aB=Fn13312(m,d,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
m.G0=c+32
return
f:base.Wasm_trap_unreachable()
for{}
c:k=j
goto e
g:aD=int64(*_u32(a,uint32(d)+20))
if uint64(e)<uint64(aD){goto k
}
l:k=0
goto e
k:N= *_i32(a,uint32(d)+16)
q=N+base.I32_wrap_i64(e)<<4
O=int32(*_u8(a,uint32(q)+8))
if O!=0{j=q
goto c
}
goto l
m:j=p
goto c
d:u= *_i32(a,uint32(f)+12)
if u!= -1{t=u
goto h
}
goto m
i:R= *_i32(a,uint32(l)+8)
S= *_i32(a,uint32(l)+16)
g=S
w=v
n:T=int32(*_u8(a,uint32(g+8)))
if T==0{goto b
}
b= *_i32(a,uint32(g))
U= *_i32(a,uint32(b))
switch U{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
default:}
an= *_i32(a,uint32(b)+8)
D= *_i32(a,uint32(an)+28)
ao= *_i32(a,uint32(D)+8)
if ao&33554431==0{goto b
}
i= *_i32(a,uint32(b)+4)
ap= *_i32(a,uint32(i)+28)
if ap&33554431!=0{goto s
}
F=i
t:Fn13353(m,F)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:goto j
b:H=w-1
if H!=0{g=g+(32-R<<2&16)
w=H
goto n
}
goto u
q:au= *_i32(a,uint32(b)+4)
av= *_i32(a,uint32(b)+8)
aw= *_i32(a,uint32(b)+12)
G=1
ax=Fn13366(m,au,av,aw,G,G)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
r:o= *_i32(a,uint32(b)+8)
h= *_i32(a,uint32(b)+12)
ae= *_i32(a,uint32(h)+32)
if ae&33554431!=0{goto v
}
B=o
C=h
w:al= *_i32(a,uint32(b)+4)
Fn13371(m,C,B,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p:y=b+160
Y= *_i32(a,uint32(b)+316)
z=b+4
Z= *_i32(a,uint32(b)+320)
A=Fn13382(m,y,Y,z,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if A==2{goto b
}
ab= *_i32(a,uint32(b)+316)
ac= *_i32(a,uint32(b)+320)
Fn13383(m,y,ab,z,ac,A)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
o:n= *_i32(a,uint32(b)+4)
x= *_i32(a,uint32(n)+16)
if x&524288==0{goto b
}
V=28088952
W= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=x<<8>>31&n
Fn13381(m,n)
a=m.M
X=m.ExcPending
if X==0{*(*int32)(unsafe.Add(a,_consts[123]))=W
goto b
}
a:return
v:af= *_i32(a,uint32(o)+24)
ag= *_i32(a,uint32(h)+24)
aF= *_i64(a,uint32(h)+28)
*_i64(a,uint32(c)+24)=aF
aG= *_i64(a,uint32(o)+28)
*_i64(a,uint32(c)+16)=aG
ah=Fn13354(m,ag,c+24,af,c+16)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==2{goto b
}
aj= *_i32(a,uint32(b)+12)
ak= *_i32(a,uint32(b)+8)
B=ak
C=aj
goto w
s:E= *_i32(a,uint32(i)+20)
aH= *_i64(a,uint32(i)+24)
*_i64(a,uint32(c)+8)=aH
aI= *_i64(a,uint32(D+4))
*_i64(a,uint32(c))=aI
aq=Fn13354(m,E,c+8,E,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==2{goto b
}
as= *_i32(a,uint32(b)+4)
F=as
goto t
}
func Fn13478(m*base.Module,l0 int32)int32{a:=m.M
var k,b,e,l,c,n,o,p,f,q,r,s,t,u,v,w int32
var d,x,y,g,z,A,B,C,h,D,i,E,F,G,H int32
var I,J,K,L,N,O,P,j,Q,R,S,T,U,V,W int64
_,_,_,_,_=t,u,v,w,x
k=m.G0
b=k-144
m.G0=b
e= *(*int32)(unsafe.Add(a,_consts[124]))
l= *(*int32)(unsafe.Add(a,_consts[125]))
c=Fn11446(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn13616(m,c,l0&255,64)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[125]))=c
p= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=p|67108864
f= *(*int32)(unsafe.Add(a,_consts[126]))
if f!=0{goto b
}
c:Fn11817(m,b+56)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
I= *(*int64)(unsafe.Add(a,_consts[127]))
*_i64(a,uint32(b)+48)=I
J= *(*int64)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(b)+40)=J
K= *(*int64)(unsafe.Add(a,_consts[129]))
*_i64(a,uint32(b)+32)=K
t=28088692
L= *(*int64)(unsafe.Add(a,_consts[130]))
*_i64(a,uint32(b)+24)=L
u=28088684
N= *(*int64)(unsafe.Add(a,_consts[131]))
*_i64(a,uint32(b)+16)=N
v=28088676
O= *(*int64)(unsafe.Add(a,_consts[132]))
*_i64(a,uint32(b)+8)=O
w=28088668
P= *(*int64)(unsafe.Add(a,_consts[133]))
*_i64(a,uint32(b))=P
d=0
*(*uint8)(unsafe.Add(a,_consts[134]))=uint8(d)
*(*int64)(unsafe.Add(a,_consts[130]))= -1
*(*int64)(unsafe.Add(a,_consts[131]))= -4294967296
*(*int64)(unsafe.Add(a,_consts[132]))=64
*(*uint16)(unsafe.Add(a,_consts[135]))=uint16(d)
x=28088672
y= *(*int32)(unsafe.Add(a,_consts[136]))
*(*int32)(unsafe.Add(a,_consts[136]))=c
if y!=0{goto d
}
g=d
e: *(*int32)(unsafe.Add(a,_consts[133]))=g
j=0
*(*int64)(unsafe.Add(a,_consts[128]))=j
*(*int64)(unsafe.Add(a,_consts[129]))=j
*(*int32)(unsafe.Add(a,_consts[127]))= -1
z= *(*int32)(unsafe.Add(a,_consts[137]))
Fn11867(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[124]))=e
Fn11846(m,base.B2i32(l0==2))
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(c)+112)=e
*_i32(a,uint32(c)+108)=1
Fn13631(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[138]))
if h!=0{goto f
}
g:i= *(*int32)(unsafe.Add(a,_consts[128]))
if i!=0{goto h
}
i:Q= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[127]))=Q
R= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[128]))=R
S= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[129]))=S
T= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[130]))=T
U= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[131]))=U
V= *_i64(a,uint32(b)+8)
*(*int64)(unsafe.Add(a,_consts[132]))=V
W= *_i64(a,uint32(b))
*(*int64)(unsafe.Add(a,_consts[133]))=W
Fn11818(m,b+56)
a=m.M
H=m.ExcPending
if H==0{*(*int32)(unsafe.Add(a,_consts[125]))=l
m.G0=b+144
return c
}
a:return 0
b:q= *(*int32)(unsafe.Add(a,_consts[137]))
m.T0[f].(func(*base.Module,int32))(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
d:g=b
goto e
f:Fn11415(m,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[138]))=0
goto g
h:Fn13313(m,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[128]))
Fn11459(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[128]))=0
goto i
}
func Fn13591(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,P,Q,i,R,s,c,S,T,U,V,W,X,Y,t,Z int32
var u,v,aa,ab,w,ac,ad,f,ae,af,ag,ah,x,d,ai,aj int32
var ak,al,am,j,an,y,z,A,ao,ap,B,aq,ar,as,p,g int32
var at,au,av,aw,C,ax,ay,D,az,E,aA,F,G,k,aB,H int32
var q,r,aC,aD,aE,I,e,aF,aG,aH,aI,aJ,l,aK,J,K int32
var L,aL,aM,N,aN,aO,aP,aQ,aR,aS,aT,n,h,aU,aV,b int32
var aW,o,aX,aY,aZ int64
_,_,_=aq,aw,aN
O=m.G0
P=m.G4
if O-P<65536{goto l
}
Q=m.G0
i=Q-16
m.G0=i
switch l1-1{case 0:goto m
case 1:goto n
case 2,3,4:goto d
default:}
R= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(R)+80)
if s==0{goto d
}
c=m.T0[s].(func(*base.Module,int32,int32)int32)(m,l0,i+12)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if c==0{b=c
goto a
}
T= *_i32(a,uint32(i)+12)
if T!=0{b=c
goto a
}
U=int32(*_u8(a,uint32(c)+4))
if U&64!=0{b=c
goto a
}
V= *_i32(a,uint32(c))
*_i32(a,uint32(c))=V+1
b=c
a:m.G0=i+16
return b
l:base.Wasm_trap_unreachable()
for{}
n:av= *_i32(a,uint32(l0)+12)
if uint32(av)<1073741824{goto e
}
aw=28089768
o=int64(*_u32(a,uint32(l0)+8))
C=0
ax=int32(*(*uint8)(unsafe.Add(a,_consts[139])))
if ax&4!=0{goto o
}
E= *(*int32)(unsafe.Add(a,_consts[140]))
aA= *(*int32)(unsafe.Add(a,_consts[141]))
F= *_i32(a,uint32(E+(aA|base.I32_wrap_i64(o))<<2))
if F== -1{q=C
goto c
}
G=F
p:k=G+E
aY= *_i64(a,uint32(k)+16)
if aY!=o{goto f
}
aB= *_i32(a,uint32(k)+24)
if aB!=0{goto f
}
r=k
g:aC= *_i32(a,uint32(r))
aD=int32(*_u8(a,uint32(aC)+40))
if aD&8==0{goto e
}
aE= *_i32(a,uint32(l0)+20)
I= *_i32(a,uint32(aE)+56)
if I==2583{goto q
}
K=l0
L=I
r:aL=m.T0[L].(func(*base.Module,int32)int32)(m,K)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
n=aL
h:if n!=0{h=n
goto i
}
b=0
goto a
m:ah= *_i32(a,uint32(l0)+20)
x= *_i32(a,uint32(ah)+56)
if x==2583{goto s
}
z=l0
A=x
t:ao=m.T0[A].(func(*base.Module,int32)int32)(m,z)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
p=ao
u:if p!=0{g=p
goto j
}
b=0
goto a
d:W= *_i32(a,uint32(l0)+16)
X= *_i32(a,uint32(W)+320)
if X!=0{goto v
}
ac= *_i32(a,uint32(l0)+20)
ad= *_i32(a,uint32(ac)+56)
f=m.T0[ad].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if f==0{goto w
}
af=int32(*_u8(a,uint32(f)+4))
if af&64!=0{b=f
goto a
}
ag= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ag+1
b=f
goto a
b:return 0
v:Y= *_i32(a,uint32(l0)+12)
if uint32(Y)<1073741824{u=l0
goto k
}
t=Fn13494(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if t!=0{u=t
goto k
}
w=23707240
x:b=w
goto a
k:v=0
aa=Fn13730(m,u,v,v,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
w=aa
goto x
w:b=0
goto a
j:at=int32(*_u8(a,uint32(g)+4))
if at&64!=0{b=g
goto a
}
au= *_i32(a,uint32(g))
*_i32(a,uint32(g))=au+1
b=g
goto a
y:B= *_i32(a,uint32(d)+24)
if B!=0{g=B
goto j
}
aq=Fn13538(m,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
as= *_i32(a,uint32(d)+24)
p=as
goto u
s:d=l0
z:ai= *_i32(a,uint32(d)+12)
if ai&-1073741824!=1073741824{goto y
}
aj=int32(*_u8(a,uint32(d)+15))
if aj&64!=0{goto A
}
j=d
B:an= *_i32(a,uint32(j)+20)
y= *_i32(a,uint32(an)+56)
if y==2583{d=j
goto z
}
z=j
A=y
goto t
A:aW=int64(*_u32(a,uint32(d)+8))
ak=Fn13327(m,28089768,aW)
a=m.M
al= *_i32(a,uint32(ak))
am= *_i32(a,uint32(al))
j=am
goto B
i:aU=int32(*_u8(a,uint32(h)+4))
if aU&64!=0{b=h
goto a
}
aV= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aV+1
b=h
goto a
e:aQ= *_i32(a,uint32(l0)+20)
aR= *_i32(a,uint32(aQ)+56)
aS=m.T0[aR].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
n=aS
goto h
c:r=q
goto g
o:aX=int64(*(*uint32)(unsafe.Add(a,_consts[142])))
if uint64(o)<uint64(aX){goto C
}
D:r=0
goto g
C:ay= *(*int32)(unsafe.Add(a,_consts[140]))
D=ay+base.I32_wrap_i64(o)<<4
az=int32(*_u8(a,uint32(D)+8))
if az!=0{q=D
goto c
}
goto D
E:q=C
goto c
f:H= *_i32(a,uint32(k)+12)
if H!= -1{G=H
goto p
}
goto E
F:N= *_i32(a,uint32(e)+24)
if N!=0{h=N
goto i
}
aN=Fn13538(m,e)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
aP= *_i32(a,uint32(e)+24)
n=aP
goto h
q:e=l0
G:aF= *_i32(a,uint32(e)+12)
if aF&-1073741824!=1073741824{goto F
}
aG=int32(*_u8(a,uint32(e)+15))
if aG&64!=0{goto H
}
l=e
I:aK= *_i32(a,uint32(l)+20)
J= *_i32(a,uint32(aK)+56)
if J==2583{e=l
goto G
}
K=l
L=J
goto r
H:aZ=int64(*_u32(a,uint32(e)+8))
aH=Fn13327(m,28089768,aZ)
a=m.M
aI= *_i32(a,uint32(aH))
aJ= *_i32(a,uint32(aI))
l=aJ
goto I
}
func Fn13726(m*base.Module,l0 int32)int32{a:=m.M
var ao,ap,aq,e,b,f,z,l,ar,A,B,C,r,D,as,at int32
var E,au,F,c,av,aw,G,ax,H,I,J,s,K,ay,az,aA int32
var h,t,L,aB,N,aC,aD,aE,n,O,P,aF,Q,aG,R,o int32
var aH,aI,i,S,aJ,aK,T,aL,aM,aN,aO,U,V,j,u,aP int32
var aQ,aR,aS,v,W,aT,X,Y,Z,w,aa,aU,aV,ab,aW,ac int32
var d,aX,aY,ad,aZ,ae,af,ag,x,ah,a0,a1,a2,k,y,ai int32
var a3,aj,a4,a5,a6,p,ak,al,a7,am,a8,an,q,a9,ba,g int32
var bb,bc int64
ao=m.G0
ap=m.G4
if ao-ap<65536{goto h
}
aq=m.G0
e=aq-16
m.G0=e
b= *_i32(a,uint32(l0)+4)
if b&33554431==0{goto i
}
if b&262144!=0{goto g
}
f=b&262143
if f!=0{goto j
}
z=0
k:if z!=0{goto g
}
if f&(f-1)==0{goto c
}
if f==12{goto c
}
if f==1022{goto c
}
g:l=Fn11660(m,144)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if b&4194304!=0{goto l
}
if b&16777216==0{i=l
goto d
}
c= *_i32(a,uint32(l0))
av=int32(*_u8(a,uint32(c)+4))
if av&64==0{goto m
}
n:G=Fn11649(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
H= *_i32(a,uint32(c)+16)
I= *(*int32)(unsafe.Add(a,_consts[106]))
J= *_i32(a,uint32(I)+260)
s= *_i32(a,uint32(J)+16)
if H==s{goto o
}
h=H
t=I
p:L= *_i32(a,uint32(t)+264)
aB= *_i32(a,uint32(L)+16)
if aB==h{goto q
}
n=h
O=t
r:P= *_i32(a,uint32(O)+84)
aF= *_i32(a,uint32(P)+16)
if aF!=n{goto s
}
Q=20
aG=Fn13678(m,c+Q,n,P+Q,n)
a=m.M
if aG!=0{goto t
}
R=3
u:o=R
e: *_u16(a,uint32(G)+2)=uint16(base.B2i32(o!=0))
aH=Fn11664(m,l,G)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
i=aH
d:S=12
if b&S!=S{goto v
}
aJ= *(*int32)(unsafe.Add(a,_consts[106]))
aK= *_i32(a,uint32(aJ)+212)
T=Fn11649(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=1
*_u16(a,uint32(T)+2)=uint16(aM)
aN=Fn11664(m,i,T)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
U=aN
V=b&262131
w:j=1
u=U
x:if j&V!=0{goto y
}
v=u
z:if uint32(j)<131072{j=j<<1
u=v
goto x
}
g=v
b:m.G0=e+16
return g
h:base.Wasm_trap_unreachable()
for{}
i:g=0
goto b
c:if b&524288!=0{goto A
}
if b&16777216!=0{goto B
}
a9=Fn13729(m,f)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
g=a9
goto b
j:z=b&29360128
goto k
a:return 0
l:A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A))
if B==0{i=l
goto d
}
C=A+4
r=C
D=l
C:bb= *_i64(a,uint32(r))
*_i64(a,uint32(e)+8)=bb
as=Fn13726(m,e+8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
E=Fn11664(m,D,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
F=r+8
if uint32(F)<uint32(C+B<<3){r=F
D=E
goto C
}
i=E
goto d
m:aw= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aw+1
goto n
o:K=20
ay=Fn13678(m,c+K,s,J+K,s)
a=m.M
if ay!=0{az= *(*int32)(unsafe.Add(a,_consts[106]))
aA= *_i32(a,uint32(c)+16)
h=aA
t=az
goto p
}
o=1
goto e
q:N=20
aC=Fn13678(m,c+N,h,L+N,h)
a=m.M
if aC!=0{aD= *(*int32)(unsafe.Add(a,_consts[106]))
aE= *_i32(a,uint32(c)+16)
n=aE
O=aD
goto r
}
o=2
goto e
s:o=0
goto e
t:R=0
goto u
v:U=i
V=b&262143
goto w
y:aP=Fn13729(m,j)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn11664(m,u,aP)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
v=aR
goto z
A:W=Fn11660(m,145)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
X= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(X))
if Y==0{g=W
goto b
}
Z=X+4
w=Z
aa=W
D:bc= *_i64(a,uint32(w))
*_i64(a,uint32(e))=bc
aU=Fn13726(m,e)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
ab=Fn11664(m,aa,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ac=w+8
if uint32(ac)<uint32(Z+Y<<3){w=ac
aa=ab
goto D
}
g=ab
goto b
B:d= *_i32(a,uint32(l0))
aX=int32(*_u8(a,uint32(d)+4))
if aX&64==0{goto E
}
F:ad=Fn11649(m,d)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
ae= *_i32(a,uint32(d)+16)
af= *(*int32)(unsafe.Add(a,_consts[106]))
ag= *_i32(a,uint32(af)+260)
x= *_i32(a,uint32(ag)+16)
if ae==x{goto G
}
k=ae
y=af
H:ai= *_i32(a,uint32(y)+264)
a3= *_i32(a,uint32(ai)+16)
if a3==k{goto I
}
p=k
ak=y
J:al= *_i32(a,uint32(ak)+84)
a7= *_i32(a,uint32(al)+16)
if a7!=p{goto K
}
am=20
a8=Fn13678(m,d+am,p,al+am,p)
a=m.M
if a8!=0{goto L
}
an=3
M:q=an
f: *_u16(a,uint32(ad)+2)=uint16(base.B2i32(q!=0))
g=ad
goto b
E:aY= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aY+1
goto F
G:ah=20
a0=Fn13678(m,d+ah,x,ag+ah,x)
a=m.M
if a0!=0{a1= *(*int32)(unsafe.Add(a,_consts[106]))
a2= *_i32(a,uint32(d)+16)
k=a2
y=a1
goto H
}
q=1
goto f
I:aj=20
a4=Fn13678(m,d+aj,k,ai+aj,k)
a=m.M
if a4!=0{a5= *(*int32)(unsafe.Add(a,_consts[106]))
a6= *_i32(a,uint32(d)+16)
p=a6
ak=a5
goto J
}
q=2
goto f
K:q=0
goto f
L:an=0
goto M
}
func Fn13812(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,b,c,D,f,q,j,r,E,k,F,s,G,l,n,t int32
var d,g,u,H,o,v,p,I,w,J,e,x,K,L,h,N int32
var O,y,P,Q,z,i int32
var A,R,B int64
C=m.G0
b=C-4112
m.G0=b
c=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(b)+12)=0
if uint32(c-4095)<=4294963201{goto f
}
D=int32(*_u8(a,uint32(l1)))
if D!=47{goto g
}
n=1
t=c+n
if t==0{d=c
g=n
goto a
}
base.MemoryCopy(m,b+16,l1,t)
d=c
g=n
a:if l2==2{o=0
goto c
}
u=0
if d==u{o=u
goto c
}
H=int32(*_u8(a,uint32(d+b+15)))
o=base.B2i32(H==47)
c:A=0
R= *(*int64)(unsafe.Add(a,_consts[143]))
if R==A{goto h
}
B=A
i: *_i64(a,uint32(b))=B
v=0
p=Fn13813(m,b+16,g,d,b+12,b,l2,v,v)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
if p== -1{goto j
}
w=0
if g|base.B2i32(p!=w)==w{goto k
}
e=p
l:if base.B2i32(e==0)|(o^1)!=0{h=e
goto e
}
x=b+16+e
K=int32(*_u8(a,uint32(x-1)))
if K==47{h=e
goto e
}
if 4094<uint32(e){i= -1
goto b
}
L=47
*_u8(a,uint32(x))=uint8(L)
h=e+1
e:N=0
*_u8(a,uint32(b+16+h))=uint8(N)
*_i32(a,uint32(l0)+4)=h
O= *_i32(a,uint32(l0))
y=Fn11463(m,O,h+1)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
*_i32(a,uint32(l0))=y
Q= *_i32(a,uint32(l0)+4)
z=Q+1
if z!=0{goto m
}
n:i=0
b:m.G0=b+4112
return i
f: *(*int32)(unsafe.Add(a,_consts[20]))=28
i=1
goto b
g:f= *_i32(a,uint32(l0)+4)
if f==0{goto o
}
j=1
r=c+f
if uint32(r+j)<=4094{goto p
}
*(*int32)(unsafe.Add(a,_consts[20]))=37
i=j
goto b
o:q=c+1
if q!=0{goto q
}
r:d=c
g=0
goto a
q:base.MemoryCopy(m,b+16,l1,q)
goto r
p:if f!=0{goto s
}
t:k=b+16+f
F=int32(*_u8(a,uint32(k-1)))
if F==47{goto u
}
G=47
*_u8(a,uint32(k))=uint8(G)
l=c+1
if l!=0{goto v
}
w:d=l+f
g=j
goto a
s:E= *_i32(a,uint32(l0))
base.MemoryCopy(m,b+16,E,f)
goto t
u:s=c+1
if s!=0{goto x
}
y:d=r
g=j
goto a
x:base.MemoryCopy(m,k,l1,s)
goto y
v:base.MemoryCopy(m,k+1,l1,l)
goto w
h:B= -1
goto i
d:return 0
j: *(*int32)(unsafe.Add(a,_consts[20]))=44
i=1
goto b
k:J=46
*_u8(a,uint32(b)+16)=uint8(J)
e=1
goto l
m:base.MemoryCopy(m,y,b+16,z)
goto n
}
func Fn14019(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,b,g,y,z,A,l,n,B,C,D,E,o,p,q,r int32
var F,G,H,I,s,h,d,J,e,t,f,K,u,i,v,L int32
var N,w,j,O,P,Q,R,k,c int32
x=m.G0
b=x-4176
m.G0=b
if l0==0{goto f
}
g= -1
y=int32(*_u16(a,uint32(l0)))
switch y-1{case 0:goto g
case 1:goto h
case 2:goto i
default:}
*(*int32)(unsafe.Add(a,_consts[20]))=5
c=g
a:m.G0=b+4176
return c
f: *(*int32)(unsafe.Add(a,_consts[20]))=21
c= -1
goto a
i:s=l1-2
if uint32(s)<=uint32(l1){goto j
}
h=0
k:if 108<=uint32(h){goto l
}
d=h
m:if uint32(l1)<3{goto c
}
J=int32(*_u8(a,uint32(l0)+2))
if J!=0{goto c
}
if d==0{c=d
goto a
}
base.MemoryCopy(m,l2,l0+2,d)
c=d
goto a
h:if 32<=uint32(l1){goto n
}
o: *(*int32)(unsafe.Add(a,_consts[20]))=28
c=g
goto a
g:if 16<=uint32(l1){goto p
}
q: *(*int32)(unsafe.Add(a,_consts[20]))=28
c=g
goto a
r:l=int32(*_u16(a,uint32(l0)+2))
n=8
*_i32(a,uint32(b)+4)=(l<<(uint(n)%32)|int32(uint32(l)>>(uint(n)%32)))&65535
*_i32(a,uint32(b))=b+80
B=Fn37958(m,l2,512,8444626,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
c=B
goto a
p:z=Fn14060(m,1,l0+4,b+80,46)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z!=0{goto r
}
goto q
b:return 0
s:o=int32(*_u16(a,uint32(l0)+2))
p=8
q=(o<<(uint(p)%32)|int32(uint32(o)>>(uint(p)%32)))&65535
r= *_i32(a,uint32(l0)+24)
if r!=0{goto t
}
*_i32(a,uint32(b)+20)=q
*_i32(a,uint32(b)+16)=b+80
H=Fn37958(m,l2,512,8444650,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
c=H
goto a
n:D=Fn14060(m,2,l0+8,b+80,46)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D!=0{goto s
}
goto o
t: *_i32(a,uint32(b)+40)=q
*_i32(a,uint32(b)+36)=r
*_i32(a,uint32(b)+32)=b+80
F=Fn37958(m,l2,512,8444632,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
c=F
goto a
j:h=s
goto k
l:d=108
goto m
c:e=l0+2
t=Fn37982(m,e,0,d)
a=m.M
if t!=0{goto u
}
f=d
v:if f<=0{goto d
}
K=int32(*_u8(a,uint32(e)))
if K==47{goto d
}
u=b+80
i= *(*int32)(unsafe.Add(a,_consts[144]))
if u==0{goto w
}
L=Fn37997(m,i)
a=m.M
if 4096<uint32(L+1){goto x
}
N=Fn37991(m,u,i)
a=m.M
w=N
y:j=w
e:if j==0{goto z
}
*_i32(a,uint32(b)+76)=e
*_i32(a,uint32(b)+72)=f
*_i32(a,uint32(b)+68)=0
*_i32(a,uint32(b)+64)=b+80
O=Fn37958(m,l2,512,8604544,b- -64)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
k=O
A:if uint32(k)<512{c=k
goto a
}
*(*int32)(unsafe.Add(a,_consts[20]))=37
z:c= -1
goto a
d: *_i32(a,uint32(b)+52)=e
*_i32(a,uint32(b)+48)=f
Q=Fn37958(m,l2,512,8605243,b+48)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
k=Q
goto A
u:f=t-e
goto v
w:v=Fn37993(m,i)
a=m.M
if v!=0{w=v
goto y
}
*(*int32)(unsafe.Add(a,_consts[20]))=48
j=0
goto e
x: *(*int32)(unsafe.Add(a,_consts[20]))=68
j=0
goto e
}
func Fn14082(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,b,e,w,x,n,o,y,g,c,p,q,i,r,s,z int32
var t,A,B,h,C,D,d,u,j,E,F,G,k,H,I,J int32
var K,L,f int32
var l int64
_,_,_,_=C,D,F,K
v=m.G0
b=v-80
m.G0=b
e=int32(*_u8(a,uint32(l1)))
switch e-114{case 0,5:goto e
default:}
*(*int32)(unsafe.Add(a,_consts[20]))=28
f=0
a:m.G0=b+80
return f
e:w=Fn14073(m,b+40)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w!=0{f=0
goto a
}
n= *_i32(a,uint32(b)+44)
o= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+24)=0
y=base.B2i32(e==114)
if e==114{goto f
}
g=o
g:if g<0{goto c
}
c=Fn38022(m,192)
a=m.M
if c==0{goto c
}
*_i32(a,uint32(c)+20)=0
*_i64(a,uint32(c)+12)=0
*_i32(a,uint32(c)+8)=y
*_i32(a,uint32(c)+4)=g
p=1
*_i32(a,uint32(c))=p
*_i32(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=34359738369
i=c
r=p
h:s=0
*_i32(a,uint32(b)+16)=s
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=9135777
*_i32(a,uint32(b)+4)=8830434
z= *(*int32)(unsafe.Add(a,_consts[145]))
t=Fn14076(m,b+20,8830412,s,b+24,b+4,z)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if r!=0{goto i
}
j:if e==114{goto k
}
h=n
l:Fn38023(m,i)
a=m.M
C=Fn14042(m,g)
a=m.M
if t!=0{goto m
}
d=Fn38022(m,12)
a=m.M
if d!=0{goto n
}
o:Fn38023(m,d)
a=m.M
F=Fn14042(m,h)
a=m.M
G= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+76)=0
l=0
*_i64(a,uint32(b)+64)=l
*_i64(a,uint32(b)+56)=l
*_i64(a,uint32(b)+48)=l
p:k=m.Gophper.Proc_wait(m,G,int32(0),b+76,b+48)
a=m.M
if k== -27{goto q
}
if 0<=k{goto r
}
d: *(*int32)(unsafe.Add(a,_consts[20]))=0-k
r: *(*int32)(unsafe.Add(a,_consts[20]))=48
f=0
goto a
b:return 0
c:q=0
i=q
r=q
goto h
f:g=n
goto g
i:B= *_i32(a,uint32(i)+12)
Fn38023(m,B)
a=m.M
goto j
k:h=o
goto l
m:D=Fn14042(m,h)
a=m.M
*(*int32)(unsafe.Add(a,_consts[20]))=t
f=0
goto a
s:J= *_i32(a,uint32(b)+20)
*_i32(a,uint32(d)+4)=J
*_i32(a,uint32(d))=j
K=28119984
L= *(*int32)(unsafe.Add(a,_consts[146]))
*_i32(a,uint32(d)+8)=L
*(*int32)(unsafe.Add(a,_consts[146]))=d
f=j
goto a
n:if e==114{goto t
}
u=8437053
u:j=Fn37915(m,h,u)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if j!=0{goto s
}
goto o
t:u=8685424
goto u
q:H=Fn14117(m)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H!=0{goto p
}
goto d
goto d
}
func Fn14936(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,b,d,I,q,r,s,J,t,u,v,K,w,x,i,y int32
var L,z,A,e,f,g,N,B,C,D int32
var c,E,F,O,j,P,k,Q,l,R,h,n,G,S,o,H int64
p=0
c= *_i64(a,uint32(l0)+8)
E= *_i64(a,uint32(l0))
if 4<=uint32(l2){goto c
}
e=p
n=E
d:if uint32(l2)<=uint32(e){D=e
H=n
goto b
}
f=e
G=n
e:g=f+1
N=int32(*_u8(a,uint32(l1+f)))
S= *_i64(a,uint32(N<<3)+uint32(_consts[147]))
o=S+G<<1
if o&c==0{goto f
}
if uint32(l2)<=uint32(g){goto a
}
g:f=g
G=o
goto e
a: *_i64(a,uint32(l0))=o
return f+1
b: *_i64(a,uint32(l0))=H
return D
h:D=b+4
H=h
goto b
i: *_i64(a,uint32(l0))=l
return b+3
j: *_i64(a,uint32(l0))=j
return b+1
k: *_i64(a,uint32(l0))=k
return b+2
c:F=E
b=p
l:d=l1+b
I=int32(*_u8(a,uint32(d)))
O= *_i64(a,uint32(I<<3)+uint32(_consts[147]))
j=O+F<<1
if j&c==0{goto m
}
n:J=int32(*_u8(a,uint32(d+1)))
P= *_i64(a,uint32(J<<3)+uint32(_consts[147]))
k=P+j<<1
if k&c==0{goto o
}
p:K=int32(*_u8(a,uint32(d+2)))
Q= *_i64(a,uint32(K<<3)+uint32(_consts[147]))
l=Q+k<<1
if l&c==0{goto q
}
r:i=b+4
y=3
L=int32(*_u8(a,uint32(d+y)))
R= *_i64(a,uint32(L<<(uint(y)%32))+uint32(_consts[147]))
h=R+l<<1
if h&c==0{goto s
}
t:if uint32(b+7)<uint32(l2){F=h
b=i
goto l
}
e=i
n=h
goto d
m:q= *_i32(a,uint32(l4))
r=1
s=q+r
*_i32(a,uint32(l4))=s
*_i32(a,uint32(l3+q<<2))=b+r
if s==64{goto j
}
goto n
o:t= *_i32(a,uint32(l4))
u=t+1
*_i32(a,uint32(l4))=u
v=2
*_i32(a,uint32(l3+t<<(uint(v)%32)))=b+v
if u==64{goto k
}
goto p
q:w= *_i32(a,uint32(l4))
x=w+1
*_i32(a,uint32(l4))=x
*_i32(a,uint32(l3+w<<2))=b+3
if x==64{goto i
}
goto r
s:z= *_i32(a,uint32(l4))
A=z+1
*_i32(a,uint32(l4))=A
*_i32(a,uint32(l3+z<<2))=i
if A==64{goto h
}
goto t
f:B= *_i32(a,uint32(l4))
C=B+1
*_i32(a,uint32(l4))=C
*_i32(a,uint32(l3+B<<2))=g
if C==64{goto a
}
if uint32(g)<uint32(l2){goto g
}
goto a
goto a
}
func Fn14942(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,e,q,r,d,s,f,t,g,h,i,I,J,u,v int32
var K,L,w,x,y,z,A,B,C,j,k,l,N,O,D,E int32
var F,n,o,p,P,Q,G,H int32
c= *_i32(a,uint32(l0)+12)
if c!=0{goto d
}
e: *_i64(a,uint32(l0)+20)= -1
return
f:e= *_i32(a,uint32(l0))
q=e+b*12
r= *_i32(a,uint32(q)+4)
d= *_i32(a,uint32(l0)+8)
s=r-d
if uint32(s)<=uint32(r){goto g
}
f=0
h:if uint32(l2)<=uint32(f){goto i
}
K= *_i32(a,uint32(q)+8)
L= *_i32(a,uint32(q))
*_i32(a,uint32(l0)+28)=L
w=l1+f
*_i32(a,uint32(l0)+20)=w
x=d-r
if uint32(x)<=uint32(d){goto j
}
y=0
k:z=K-y
A=w+z
*_i32(a,uint32(l0)+24)=A
B=l1+l2
if uint32(B)<uint32(A){goto l
}
F=d+f+z
if F==0{goto a
}
if b==c{goto a
}
n=b+1
o=b*12+e+8
p=F
m:P= *_i32(a,uint32(o))
Q= *_i32(a,uint32(o-4))
G=P+Q
if uint32(p)<uint32(G){goto n
}
*_i32(a,uint32(l0)+4)=n
H=p-G
if H==0{goto a
}
if base.B2i32(n==c)==0{n=n+1
o=o+12
p=H
goto m
}
a: *_i32(a,uint32(l0)+8)=0
return
d:b= *_i32(a,uint32(l0)+4)
if uint32(b)<uint32(c){goto f
}
goto e
n: *_i32(a,uint32(l0)+8)=p
return
o: *_i32(a,uint32(l0)+8)=l
return
p: *_i32(a,uint32(l0)+8)=i
return
g:f=s
goto h
i: *_i64(a,uint32(l0)+20)= -1
t=l2+d
if t==0{goto b
}
if b==c{goto b
}
g=b+1
h=b*12+e+8
i=t
q:I= *_i32(a,uint32(h))
J= *_i32(a,uint32(h-4))
u=I+J
if uint32(i)<uint32(u){goto p
}
*_i32(a,uint32(l0)+4)=g
v=i-u
if v==0{goto b
}
if base.B2i32(g==c)==0{g=g+1
h=h+12
i=v
goto q
}
b: *_i32(a,uint32(l0)+8)=0
return
j:y=x
goto k
l: *_i32(a,uint32(l0)+24)=B
C=l2+d
if C==0{goto c
}
if b==c{goto c
}
j=b+1
k=b*12+e+8
l=C
r:N= *_i32(a,uint32(k))
O= *_i32(a,uint32(k-4))
D=N+O
if uint32(l)<uint32(D){goto o
}
*_i32(a,uint32(l0)+4)=j
E=l-D
if E==0{goto c
}
if base.B2i32(j==c)==0{j=j+1
k=k+12
l=E
goto r
}
c: *_i32(a,uint32(l0)+8)=0
return
}
func Fn15002(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,s,Z,v,t,aa,w,x,y,o,z,A,b,B,ab,ac int32
var ad,ae,p,c,C,h,i,q,D,af,ag,ah,ai,aj,ak,l int32
var d,E,F,al,e,am,G,H,an,ao,I,J,ap,aq,K,L int32
var ar,as,N,O,at,au,P,Q,av,aw,R,S,ax,ay,T,U int32
var az,aA,f,V,n,aB,aC,g,j,k,W,X,r,Y int32
u= *_i32(a,uint32(l0)+124)
s= *_i32(a,uint32(l0)+120)
Z= *_i32(a,uint32(l0)+140)
if uint32(s)<uint32(Z){goto d
}
v=int32(uint32(u)>>2)
e:t= *_i32(a,uint32(l0)+108)
aa= *_i32(a,uint32(l0)+44)
w=t-aa+262
if uint32(w)<=uint32(t){goto f
}
x=0
g:y= *_i32(a,uint32(l0)+144)
o= *_i32(a,uint32(l0)+116)
if uint32(y)<uint32(o){goto h
}
z=o
i:A= *_i32(a,uint32(l0)+56)
b=A+t
B=s+b
ab=int32(*_u8(a,uint32(B)))
ac=int32(*_u8(a,uint32(B-1)))
ad= *_i32(a,uint32(l0)+52)
ae= *_i32(a,uint32(l0)+64)
p=l1
c=s
C=v
h=ab
i=ac
j:q=p+A
D=q+c
af=int32(*_u8(a,uint32(D)))
if af!=h{g=c
j=h
k=i
goto b
}
ag=int32(*_u8(a,uint32(D-1)))
if ag!=i{g=c
j=h
k=i
goto b
}
ah=int32(*_u8(a,uint32(q)))
ai=int32(*_u8(a,uint32(b)))
if ah!=ai{g=c
j=h
k=i
goto b
}
aj=int32(*_u8(a,uint32(q)+1))
ak=int32(*_u8(a,uint32(b)+1))
if aj!=ak{g=c
j=h
k=i
goto b
}
l=0
k:d=b+l
E=3
F=d+E
al=int32(*_u8(a,uint32(F)))
e=l+q
am=int32(*_u8(a,uint32(e+E)))
if al!=am{f=F
goto a
}
G=4
H=d+G
an=int32(*_u8(a,uint32(H)))
ao=int32(*_u8(a,uint32(e+G)))
if an!=ao{f=H
goto a
}
I=5
J=d+I
ap=int32(*_u8(a,uint32(J)))
aq=int32(*_u8(a,uint32(e+I)))
if ap!=aq{f=J
goto a
}
K=6
L=d+K
ar=int32(*_u8(a,uint32(L)))
as=int32(*_u8(a,uint32(e+K)))
if ar!=as{f=L
goto a
}
N=7
O=d+N
at=int32(*_u8(a,uint32(O)))
au=int32(*_u8(a,uint32(e+N)))
if at!=au{f=O
goto a
}
P=8
Q=d+P
av=int32(*_u8(a,uint32(Q)))
aw=int32(*_u8(a,uint32(e+P)))
if av!=aw{f=Q
goto a
}
R=9
S=d+R
ax=int32(*_u8(a,uint32(S)))
ay=int32(*_u8(a,uint32(e+R)))
if ax!=ay{f=S
goto a
}
T=l+8
U=10
az=int32(*_u8(a,uint32(d+U)))
aA=int32(*_u8(a,uint32(e+U)))
if az==aA{goto l
}
m:f=T+b+2
a:V=f-(b+258)
n=V+258
if n<=c{g=c
j=h
k=i
goto b
}
*_i32(a,uint32(l0)+112)=p
if z<=n{goto n
}
aB=int32(*_u8(a,uint32(n+b)))
aC=int32(*_u8(a,uint32(V+b+257)))
g=n
j=aB
k=aC
b:W=int32(*_u16(a,uint32(ae+p&ad<<1)))
if uint32(W)<=uint32(x){r=g
goto c
}
X=C-1
if X!=0{p=W
c=g
C=X
h=j
i=k
goto j
}
r=g
c:if uint32(r)<uint32(o){goto o
}
Y=o
p:return Y
d:v=u
goto e
f:x=w
goto g
h:z=y
goto i
l:if uint32(l+2)<250{l=T
goto k
}
goto m
n:r=n
goto c
o:Y=r
goto p
}
func Fn15655(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,p,i,G,q,r,s,X,Y,H,Z,I,t,J,K,e int32
var u,j,L,f,k,b,N,g,d,h,O,P,v,w,x,y int32
var l,Q,R,z,S,T,A,B,n,o,U,V,aa,W,C,D int32
var E,F,ab int32
c=l0
a:p=int32(*_u8(a,uint32(c)))
if p==67{goto d
}
if p==99{goto d
}
if p==0{goto e
}
c=c+1
goto a
b: *_i32(a,uint32(l1)+4)=F
*_i32(a,uint32(l1))=D
ab=Fn37997(m,C)
a=m.M
*_i32(a,uint32(l1)+8)=ab+E
return 1
f:return W
e:W=0
goto f
m:f=e+1
k=u
n:b=int32(*_u8(a,uint32(f)))
if b!=32{goto o
}
p:N=1
f=f+N
k=k+N
goto n
d:i=c+1
G=8506381
if i==G{goto g
}
if i==0{goto q
}
q=i
r=G
s=5
r:X=int32(*_u8(a,uint32(q)))
Y=int32(*_u8(a,uint32(X)+uint32(_consts[148])))
H=int32(*_u8(a,uint32(r)))
Z=int32(*_u8(a,uint32(H)+uint32(_consts[148])))
I=Y-Z
if I!=0{J=I
goto s
}
if s==0{goto g
}
t=1
if H!=0{q=q+t
r=r+t
s=s-t
goto r
}
g:J=0
s:K=J
t:if K!=0{c=i
goto a
}
e=c+7
u=c+(9-l0)
u:j=int32(*_u8(a,uint32(e)))
if j!=32{goto v
}
w:L=1
e=e+L
u=u+L
goto u
q:K= -1
goto t
x:if j!=61{c=e
goto a
}
goto m
h:goto x
v:if j==11{goto h
}
if uint32((j-14)&255)<251{goto h
}
goto w
y:switch b-34{case 0,5:goto z
case 1,2,3,4:goto A
default:}
if b==0{W=b
goto f
}
A:T=k-1
A=f
B=b
n=T
B:o=B&255
if o==0{goto c
}
if o==32{goto c
}
if o==59{goto c
}
if o==11{goto i
}
if uint32((B-14)&255)<=250{goto i
}
c:C=A
D=T
E=n
F=n
goto b
j:goto y
o:if b==11{goto j
}
if uint32((b-14)&255)<251{goto j
}
goto p
z:g=f+1
d=k
C:h=int32(*_u8(a,uint32(g)))
if h!=32{goto D
}
E:O=1
g=g+O
d=d+O
goto C
F:if b==h{goto G
}
P=g
v=h
w=d
x=d
H:y=v&255
if y==32{l=x
goto k
}
if y==0{goto e
}
if y!=11{goto I
}
J:l=w+1
k:Q=1
R=w+Q
z=P+Q
S=int32(*_u8(a,uint32(z)))
if S!=b{P=z
v=S
w=R
x=l
goto H
}
C=z
D=d
E=R
F=l
goto b
l:goto F
D:if h==11{goto l
}
if uint32((h-14)&255)<251{goto l
}
goto E
G:C=g
D=d
E=d
F=d
goto b
I:if 250<uint32((v-14)&255){l=x
goto k
}
goto J
i:U=1
V=A+U
aa=int32(*_u8(a,uint32(V)))
A=V
B=aa
n=n+U
goto B
}
func Fn15828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var G,H,I,k,J,K,e,l,L,N,f,g,O,n,P,o int32
var Q,h,R,p,S,q,T,U,V,i,r,W,X,c,Y,s int32
var t,Z,u,aa,ab,ac,v,w,x,y,z,d,A,ad,ae,af int32
var b,ag,ah,ai,aj,B,C,j,D,ak,al,E,F,am,an int32
G=m.G0
H=m.G4
if G-H<65536{goto d
}
I=m.G0
m.G0=I-32
if l0==0{goto b
}
k= *_i32(a,uint32(l0)+28)
if k&8!=0{goto b
}
if k&3!=1{goto e
}
o= *_i32(a,uint32(l0)+56)
if o==0{goto f
}
i=o
g:r= *_i32(a,uint32(l0)+48)
W= *_i32(a,uint32(l0)+52)
if r<W{goto h
}
c=Fn15576(m,i,24,l0+52,8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if c==0{goto i
}
*_i32(a,uint32(l0)+56)=c
v= *_i32(a,uint32(l0)+48)
w=24
x=c+v*w-w
*_i32(a,uint32(l0)+44)=x
y=c
z=v
d=x
j:if d==0{goto c
}
A= *_i32(a,uint32(l0)+60)
if A==0{goto c
}
ad= *_i32(a,uint32(d)+8)
ae= *_i32(a,uint32(A))
if ad!=ae{goto c
}
af= *_i32(a,uint32(d))
if af==l1{goto b
}
c:b=y+z*24
*_i32(a,uint32(b))=l1
if l4!=0{goto k
}
*_i32(a,uint32(b)+16)=l2
B=0
C=l3
l: *_i32(a,uint32(b)+4)=B
*_i32(a,uint32(b)+20)=C
j= *_i32(a,uint32(l0)+60)
if j==0{goto m
}
ak= *_i32(a,uint32(j)+4)
al= *_i32(a,uint32(j))
E=ak
F=al
n: *_i32(a,uint32(b)+12)=E
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(l0)+44)=b
am= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=am+1
b:an=m.G0
m.G0=an+32
return
d:base.Wasm_trap_unreachable()
for{}
e:J= *_i32(a,uint32(l0)+48)
if J!=0{goto o
}
p:e= *_i32(a,uint32(l0)+60)
if e==0{goto q
}
L= *_i32(a,uint32(e)+4)
N= *_i32(a,uint32(e))
f=L
g=N
r:if g|f!=0{goto s
}
O= *_i32(a,uint32(l0)+104)
n=O
t:Fn15832(m,l0,l1,n,f,l2,l3)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
o:Fn15831(m,l0)
a=m.M
K=m.ExcPending
if K==0{goto p
}
a:return
q:l=0
f=l
g=l
goto r
s:n=g
goto t
f: *_i64(a,uint32(l0)+48)=34359738368
Q= *(*int32)(unsafe.Add(a,_consts[149]))
h=m.T0[Q].(func(*base.Module,int32)int32)(m,192)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+56)=h
if h!=0{*_i32(a,uint32(l0)+44)=0
i=h
goto g
}
p= *_i32(a,uint32(l0)+12)
if p==0{goto u
}
q=0
v:T= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=T+1
U= *_i32(a,uint32(l0))
Fn15147(m,p,q,U,19,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
u:S= *_i32(a,uint32(l0)+4)
q=S
goto v
h:X= *_i32(a,uint32(l0)+44)
y=i
z=r
d=X
goto j
i:s=0
t= *_i32(a,uint32(l0)+12)
if t==s{goto w
}
u=s
x:aa= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aa+1
ab= *_i32(a,uint32(l0))
Fn15147(m,t,u,ab,19,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
w:Z= *_i32(a,uint32(l0)+4)
u=Z
goto x
k:ag=Fn15578(m,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+16)=ag
ai=Fn15578(m,l3)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
B=1
C=ai
goto l
m:D=0
E=D
F=D
goto n
}
func Fn15852(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var K,L,N,c,O,p,e,q,P,b,Q,v,r,s,w,R int32
var x,h,y,S,T,z,t,u,A,U,B,i,V,W,X,Y int32
var f,Z,aa,ab,ac,j,C,D,ad,d,ae,E,g,k,l,af int32
var ag,n,ah,ai,o,F,G,aj,H,ak,al,I,am,J,an,ao int32
var ap,aq,ar,as,at int32
_=an
K=m.G0
L=m.G4
if K-L<65536{goto g
}
N=m.G0
c=N-48
m.G0=c
O= *_i32(a,uint32(l0)+44)
if O==0{goto b
}
p=l0
e= -1
q=0
h:P= *_i32(a,uint32(p)+4)
b=Fn15438(m,P,8928935)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b!=0{goto i
}
if q!=0{goto j
}
k:j=e
C=1
l:D= *_i32(a,uint32(p)+44)
if D!=0{p=D
e=j
q=C
goto h
}
ad= *_i32(a,uint32(l0)+4)
d=Fn15814(m,l1,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if d==0{goto b
}
if j==1{goto m
}
E=19
n: *_i32(a,uint32(d))=E
g=l0
k=0
o:l= *_i32(a,uint32(g)+24)
if l!=0{goto p
}
F=k
q: *_i32(a,uint32(g)+24)=d
G= *_i32(a,uint32(g)+44)
if G!=0{g=G
k=F
goto o
}
r: *_i32(a,uint32(l0)+24)=d
if j==1{goto b
}
aj= *_i32(a,uint32(l1)+56)
if aj!=0{goto f
}
H=Fn15163(m,10)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+56)=H
if H!=0{goto f
}
al= *_i32(a,uint32(l0)+4)
I=0
Fn15809(m,l1,al,1046,9761838,I,I)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:m.G0=c+48
return
g:base.Wasm_trap_unreachable()
for{}
a:return
i:v=8993268
if b==v{goto s
}
if b==0{goto t
}
r=b
s=v
u:w=int32(*_u8(a,uint32(r)))
R=int32(*_u8(a,uint32(s)))
if w!=R{goto v
}
x=1
if w!=0{r=r+x
s=s+x
goto u
}
h=1
d:if h!=0{goto w
}
z=8879441
if b==z{goto x
}
if b==0{goto y
}
t=b
u=z
z:A=int32(*_u8(a,uint32(t)))
U=int32(*_u8(a,uint32(u)))
if A!=U{goto A
}
B=1
if A!=0{t=t+B
u=u+B
goto z
}
i=1
e:if i!=0{goto B
}
X= *_i32(a,uint32(l0)+4)
Fn15809(m,l1,X,1114,9828780,l2,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
f=e
c:Z= *(*int32)(unsafe.Add(a,_consts[150]))
m.T0[Z].(func(*base.Module,int32))(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
j=f
C=q
goto l
s:h=1
goto d
t:h=0
goto d
v:h=0
goto d
w:if e!=0{goto C
}
y=0
S= *_i32(a,uint32(l0)+4)
Fn15809(m,l1,S,1010,9827967,l2,y)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f=y
goto c
C:f=1
goto c
x:i=1
goto e
y:i=0
goto e
A:i=0
goto e
B:if e!=1{goto D
}
V= *_i32(a,uint32(l0)+4)
Fn15809(m,l1,V,1010,9827967,l2,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f=1
goto c
D:f=0
goto c
j:ab= *_i32(a,uint32(l0)+4)
Fn15809(m,l1,ab,1054,9759212,l2,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto k
m:E=17
goto n
p:af= *_i32(a,uint32(l)+32)
if af!=0{goto E
}
o=l
F:if k==0{goto G
}
*_i32(a,uint32(k)+32)=o
H:F=o
goto q
E:ag= *_i32(a,uint32(l)+4)
n=Fn15814(m,l1,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if n==0{goto r
}
*_i32(a,uint32(n))=18
ai= *_i32(a,uint32(g)+24)
*_i32(a,uint32(n)+24)=ai
o=n
goto F
G: *_i32(a,uint32(d)+24)=o
goto H
f:J= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l1)+52)=J+1
*_i32(a,uint32(c))=J
an=Fn37958(m,c+16,32,9091778,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l1)+56)
aq=Fn15172(m,ap,c+16,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<=aq{goto b
}
as= *_i32(a,uint32(l0)+4)
Fn15809(m,l1,as,1046,9761879,c+16,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
goto b
}
func Fn16219(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,j,c,V,s,W,v,X,w,Y,Z,x,aa,ab,k,y int32
var z,A,B,t,C,ac,D,E,l,F,e,n,G,ad,ae,af int32
var d,H,I,J,ag,K,L,f,N,ah,o,p,ai,aj,ak,al int32
var am,q,g,O,u,P,Q,R,an,b,S,h,T,ao,U,i int32
var ap,aq,ar,as,at,au,av int32
r=0
j=m.G0
c=j+ -64
m.G0=c
if l0==r{goto b
}
if l1!=2{goto k
}
s= *_i32(a,uint32(l0)+20)
if s<=1{goto l
}
v= *_i32(a,uint32(l0)+16)
if v==0{goto f
}
X= *_i32(a,uint32(v))
if X==4{goto m
}
Fn16215(m,l0,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
x= *_i32(a,uint32(l0)+16)
if x==0{goto f
}
aa= *_i32(a,uint32(x))
if aa==4{goto n
}
f: *_i32(a,uint32(c)+16)=8922361
Fn16140(m,l0,11,9742251,j+-48)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:m.G0=c- -64
return
k: *_i32(a,uint32(c)+48)=8536904
Fn16140(m,l0,12,9742251,j+-16)
a=m.M
V=m.ExcPending
if V==0{goto b
}
a:return
l: *_i32(a,uint32(c))=8648501
Fn16140(m,l0,23,9742251,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
o:q= *_i32(a,uint32(f)+24)
g= *_i32(a,uint32(e)+24)
O=0
if q==O{goto c
}
if g==0{goto c
}
u=Fn37997(m,g)
a=m.M
if u<=0{goto p
}
P=int32(*_u8(a,uint32(q)))
if P==0{goto c
}
Q=0
if Q<u{goto q
}
R=Q
r:an=int32(*_u8(a,uint32(g)))
b=q
S=P
s:if S&255!=an{goto g
}
if b==g{goto t
}
h=0
u:T=int32(*_u8(a,uint32(b+h)))
ao=int32(*_u8(a,uint32(g+h)))
if T!=ao{goto g
}
if h==R-1{goto v
}
if T!=0{h=h+1
goto u
}
i=b
d:ap=Fn16220(m,l0,base.B2i32(i!=0))
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn16145(m,l0,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l0)+12)
Fn16146(m,as,f)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0)+12)
Fn16146(m,au,e)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
e:ai= *_i32(a,uint32(l0)+12)
Fn16146(m,ai,o)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l0)+12)
Fn16146(m,ak,p)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(c)+32)=8922361
Fn16140(m,l0,11,9742251,j+-32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
h: *_i32(a,uint32(l0)+16)=D
F=E+l<<2
e= *_i32(a,uint32(F))
n=0
*_i32(a,uint32(F))=n
G= *_i32(a,uint32(l0)+16)
if G==n{d=l
goto i
}
ad= *_i32(a,uint32(G))
if ad==4{d=l
goto i
}
Fn16215(m,l0,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0)+20)
d=af
i:if d<=0{o=n
p=e
goto e
}
H=1
I=d-H
*_i32(a,uint32(l0)+20)=I
J= *_i32(a,uint32(l0)+28)
if d!=H{goto w
}
K=0
x: *_i32(a,uint32(l0)+16)=K
L=J+I<<2
f= *_i32(a,uint32(L))
N=0
*_i32(a,uint32(L))=N
if f==N{o=n
p=e
goto e
}
ah= *_i32(a,uint32(f))
if ah==4{goto o
}
o=f
p=e
goto e
j:ac= *_i32(a,uint32(t+B<<2-8))
D=ac
E=t
l=C
goto h
n:k= *_i32(a,uint32(l0)+20)
if k<=0{goto y
}
y=1
z=k-y
*_i32(a,uint32(l0)+20)=z
A= *_i32(a,uint32(l0)+28)
if k==y{D=r
E=A
l=0
goto h
}
B=k
t=A
C=z
goto j
m:w=s-1
*_i32(a,uint32(l0)+20)=w
Y= *_i32(a,uint32(l0)+28)
B=s
t=Y
C=w
goto j
y:o=0
p=r
goto e
w:ag= *_i32(a,uint32(J+d<<2-8))
K=ag
goto x
c:i=O
goto d
p:i=q
goto d
q:R=u
goto r
g:U=int32(*_u8(a,uint32(b)+1))
if U!=0{b=b+1
S=U
goto s
}
goto c
t:i=b
goto d
v:i=b
goto d
}
func Fn16245(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var B,C,D,f,i,E,j,F,G,b,H,I,J,K,L,l int32
var N,O,P,Q,R,S,T,U,g,V,e,W,n,o,p,X int32
var q,r,Y,c,Z,s,t,aa,u,v,k,ab,w,x,ac,ad int32
var y,ae,af,z,ag,ah,A,ai,aj,ak,h int32
var d int64
B=m.G0
C=m.G4
if B-C<65536{goto f
}
D=m.G0
f=D-16
m.G0=f
i= -1
if l0==0{h=i
goto c
}
Fn15344(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=l1+136
Fn15149(m,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[149]))
b=m.T0[G].(func(*base.Module,int32)int32)(m,48)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b==0{goto g
}
d=0
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
*_i32(a,uint32(b)+24)=10
L= *(*int32)(unsafe.Add(a,_consts[149]))
l=m.T0[L].(func(*base.Module,int32)int32)(m,40)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+28)=l
if l==0{goto h
}
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+12)=l1
T=Fn16246(m,b,l3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
g=0
V= *_i32(a,uint32(b)+8)
if V!=0{c=g
goto b
}
e= *_i32(a,uint32(b)+20)
if e^l3!=1{goto i
}
if l3!=0{c=g
goto b
}
if e<=0{c=g
goto b
}
n=1
o=e-n
*_i32(a,uint32(b)+20)=o
p= *_i32(a,uint32(b)+28)
if e!=n{goto j
}
q=0
k: *_i32(a,uint32(b)+16)=q
r=p+o<<2
Y= *_i32(a,uint32(r))
*_i32(a,uint32(r))=0
c=Y
b:if l2!=0{goto l
}
Fn16146(m,l1,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
m:s=0
*_i32(a,uint32(b)+32)=s
t= *_i32(a,uint32(b)+28)
if t==s{goto d
}
aa= *_i32(a,uint32(b)+20)
if 0<aa{goto n
}
z=t
o:ag= *(*int32)(unsafe.Add(a,_consts[150]))
m.T0[ag].(func(*base.Module,int32))(m,z)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
A= *_i32(a,uint32(b)+32)
if A==0{goto d
}
Fn16141(m,A)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d:aj= *(*int32)(unsafe.Add(a,_consts[150]))
m.T0[aj].(func(*base.Module,int32))(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h=T
c:m.G0=f+16
return h
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:I= *_i32(a,uint32(l1)+132)
J= *_i32(a,uint32(l1)+128)
Fn15147(m,I,0,J,12,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h=i
goto c
h:O= *(*int32)(unsafe.Add(a,_consts[150]))
m.T0[O].(func(*base.Module,int32))(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l1)+132)
R= *_i32(a,uint32(l1)+128)
Fn15147(m,Q,0,R,12,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
h=i
goto c
i: *_i32(a,uint32(f))=8648501
Fn16140(m,b,23,9742251,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=g
goto b
j:X= *_i32(a,uint32(p+e<<2-8))
q=X
goto k
l: *_i32(a,uint32(l2))=c
goto m
n:u=0
v=u
k=u
p:ab= *_i32(a,uint32(b)+28)
w= *_i32(a,uint32(ab+k))
x= *_i32(a,uint32(b)+12)
if x!=0{goto q
}
Fn16142(m,w)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e:y=v+1
ae= *_i32(a,uint32(b)+20)
if y<ae{v=y
k=k+4
goto p
}
af= *_i32(a,uint32(b)+28)
z=af
goto o
q:Fn16146(m,x,w)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto e
goto e
}
func Fn16634(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,I,e,J,p,l,b,f,K,d,q,r,L,N,O,P int32
var s,Q,t,h,R,u,v,w,x,S,T,U,V,W,y,X int32
var z,A,B,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var al,i,C,D,am,an,ao,ap,j,E,aq,ar,F,as,k,at int32
var au,av,aw,ax,ay,c,n,az,g,aA,G,H int32
o=0
I=m.G0
e=I+ -64
m.G0=e
J= *_i32(a,uint32(l0)+uint32(_consts[13]))
if J!=0{goto f
}
H=0
g:m.G0=e- -64
return H
f:p= *_i32(a,uint32(l0)+4)
l=o
b= -1
f=o
h:K= *_i32(a,uint32(l0)+uint32(_consts[151]))
d= *_i32(a,uint32(K+l))
q= *_i32(a,uint32(d)+12)
if q==64{c=b
goto a
}
if q==675{c=b
goto a
}
r= *_i32(a,uint32(d)+20)
if r==6{c=b
goto a
}
if r==116{c=b
goto a
}
L=Fn16612(m,l0,d)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L==0{c=b
goto a
}
O= *_i32(a,uint32(d)+12)
if O!=0{goto i
}
j:if l2==0{goto k
}
af= *_i32(a,uint32(l0)+4)
ag=Fn16385(m,l2,e,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ag==0{c=b
goto a
}
ai= *_i32(a,uint32(e))
aj= *_i32(a,uint32(d)+24)
if ai!=aj{c=b
goto a
}
ak=Fn16637(m,l0,d,l1,l2)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if ak==0{c=b
goto a
}
i=l2
l:C= *_i32(a,uint32(d)+20)
if C!=912{goto m
}
if i==0{c=b
goto a
}
aq= *_i32(a,uint32(d)+12)
if aq==0{c=b
goto a
}
ar= *_i32(a,uint32(d)+16)
F=ar&255
if uint32(F)<=14{goto n
}
k=0
o:if k==0{c=b
goto a
}
at=Fn18082(m,k)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at<=0{c=b
goto a
}
av=Fn18600(m,i)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
ax=Fn18082(m,k)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if ax<<1+2<=av{g=f
goto c
}
c=b
a:n=f+1
az= *_i32(a,uint32(l0)+uint32(_consts[13]))
if uint32(n)<uint32(az){l=l+4
b=c
f=n
goto h
}
g=n
c:aA= *_i32(a,uint32(l0)+uint32(_consts[13]))
if g!=aA{goto p
}
G=0
q:H=G
goto g
b:return 0
i:P= *_i32(a,uint32(d)+16)
s=P&255
if uint32(s)<=14{goto r
}
t=0
s:if t==0{c=b
goto a
}
goto j
r:Q= *_i32(a,uint32(p+s<<2)+840)
t=Q
goto s
k:h= *_i32(a,uint32(d)+24)
if h<0{c=b
goto a
}
R= *_i32(a,uint32(l0)+188)
if R<=h{c=b
goto a
}
u= *_i32(a,uint32(l0)+60)
if u!=0{goto t
}
v=4160
u:w= *_i32(a,uint32(l0+v))
if w==0{goto d
}
if u!=0{goto v
}
x=4164
w:S= *_i32(a,uint32(l0+x))
T=Fn37982(m,w,2,S)
a=m.M
if T==0{goto d
}
U= *_i32(a,uint32(l0)+1784)
V= *_i32(a,uint32(U)+20)
z=V
x:A=z+h*20
B= *_i32(a,uint32(A)+4)
if B==0{c=b
goto a
}
Y= *_i32(a,uint32(A))
Z=Fn16637(m,l0,d,Y,B)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z==0{c=b
goto a
}
ab= *_i32(a,uint32(l0)+1784)
ac= *_i32(a,uint32(ab)+20)
ad= *_i32(a,uint32(d)+24)
ae= *_i32(a,uint32(ac+ad*20)+4)
i=ae
goto l
d:W= *_i32(a,uint32(l0)+1784)
y= *_i32(a,uint32(W)+20)
X= *_i32(a,uint32(y+h*20))
if X==0{c=b
goto a
}
z=y
goto x
t:v=4168
goto u
v:x=4172
goto w
m:if C!=408{g=f
goto c
}
if b!= -1{j=b
goto e
}
D=0
am=Fn18592(m,i,e,50,D)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if am<=0{j=D
goto e
}
ao=Fn19066(m,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
j=ao
e:E= *_i32(a,uint32(d)+32)
if E==0{g=f
goto c
}
if E!=j{c=j
goto a
}
g=f
goto c
n:as= *_i32(a,uint32(p+F<<2)+840)
k=as
goto o
p:G=d
goto q
}
func Fn17464(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,G,c,w,H,I,o,J,p,K,L,N,q,O,d,P int32
var h,Q,x,R,S,T,U,y,V,r,z,e,s,f,i,t int32
var j,A,k,l,B,W,X,C,Y,Z,D,u,aa,ab,ac,ad int32
var g,E,ae,b,F,af,ag,ah,ai,aj,ak,v int32
_,_=ah,aj
n=0
G=m.G0
c=G-1024
m.G0=c
if l1!=0{goto h
}
w=n
i:if w==0{goto j
}
p=Fn17197(m,24127164)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if p==0{goto k
}
d=Fn17220(m,p,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if l2&128!=0{goto e
}
if l2&1!=0{goto l
}
m:y=Fn17214(m,l0,c,1024)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if y<=0{b=1
goto b
}
r=l2&524288
z=y
e=n
n:s=0
f=z
o:i=1
t=0
j=int32(*_u8(a,uint32(c+f-i)))
if j==10{k=i
l=t
goto d
}
if s!=0{goto p
}
if j!=13{goto f
}
k=0
l=1
d:B=1
if B<f{s=k
f=f-B
goto o
}
if r!=0{goto q
}
if l!=0{g=e
goto c
}
W=Fn17213(m,d,9836296)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W<0{b=0
goto b
}
g=e
c:E=Fn17214(m,l0,c,1024)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if 0<E{z=E
e=g
goto n
}
b=1
b:F=0
af=Fn17205(m,d,11,F,F)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn17221(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn17198(m,p)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
v=b&base.B2i32(0<af)
g:m.G0=c+1024
return v
h:w=l0
goto i
j:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9131723,538,8406007)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
o=0
Fn17930(m,13,786690,o,o)
a=m.M
J=m.ExcPending
if J==0{v=o
goto g
}
a:return 0
k:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9131723,548,8406007)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
q=0
Fn17930(m,13,524320,q,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
v=q
goto g
e:h=Fn17207(m,l0,c,1024)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
x=base.B2i32(h<=0)
if h<=0{b=x
goto b
}
R=Fn17210(m,d,c,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==h{goto e
}
b=x
goto b
l:T=Fn17213(m,d,9836234)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T<0{b=n
goto b
}
goto m
f:if r!=0{goto r
}
u=e
s:aa=Fn17210(m,d,c,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=f{goto t
}
if s==0{g=u
goto c
}
ac=Fn17213(m,d,9836296)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<0{b=0
goto b
}
g=u
goto c
p:if j==13{k=i
l=t
goto d
}
A=0
if base.B2i32(r==A)|base.B2i32(j!=32)==A{k=i
l=t
goto d
}
goto f
q:g=e+1
goto c
r:if 0<e{goto u
}
v:u=0
goto s
u:C=e
w:Y=Fn17213(m,d,9836296)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<0{b=0
goto b
}
D=C-1
if D!=0{C=D
goto w
}
goto v
t:b=0
goto b
}
func Fn19518(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,D,c,E,w,i,k,F,G,H,l,I,J,x,K,y int32
var L,j,f,N,O,P,Q,R,S,g,T,U,V,b,z,n int32
var W,o,X,Y,Z,p,d,aa,ab,s,t,A,ac,ad,ae,af int32
var ag,B,q,ah,ai,u,v,C,aj,ak,al,am,an,r,ao,ap int32
var h,aq int32
_,_=U,ab
e=Fn18827(m,24,9134088,947)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e!=0{goto l
}
m:c= *_i32(a,uint32(l0)+12)
if c==0{goto n
}
E= *_i32(a,uint32(c))
w=E
o:if w<=0{goto f
}
i=0
p:k=0
if c==k{l=k
goto c
}
if i<0{l=k
goto c
}
F= *_i32(a,uint32(c))
if F<=i{l=k
goto c
}
G= *_i32(a,uint32(c)+4)
H= *_i32(a,uint32(G+i<<2))
l=H
c:I=Fn19519(m,l0,l,e,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto q
}
Fn19472(m,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
j=0
f= *_i32(a,uint32(l0)+16)
N= *_i32(a,uint32(f)+80)
O=Fn19030(m,N)
a=m.M
if O==0{h=j
goto b
}
P= *_i32(a,uint32(f)+4)
if P!=0{goto r
}
S= *_i32(a,uint32(f)+8)
g=S
s:if g==0{goto t
}
V=m.G0
b=V-384
m.G0=b
*_i32(a,uint32(b)+376)=l1
switch l1-1{case 0:goto u
case 1:goto v
default:}
d=0
g:m.G0=b+384
aa= *_i32(a,uint32(f)+80)
ab=Fn19030(m,aa)
a=m.M
if d==0{h=j
goto b
}
switch l1-1{case 0:goto w
case 1:goto x
default:h=j
}
b:return h
a:return 0
l: *_i32(a,uint32(e)+4)=l2
*_i32(a,uint32(e))=1
goto m
f:Fn19472(m,e)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
return 0
n:w= -1
goto o
q:x=i+1
if c==0{goto y
}
K= *_i32(a,uint32(c))
y=K
z:if x<y{i=x
goto p
}
goto f
y:y= -1
goto z
r:Q=Fn19856(m,f,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
g=Q
goto s
t:T= *_i32(a,uint32(f)+80)
U=Fn19030(m,T)
a=m.M
return 0
h:z=0
n=Fn19447(m,g,b+376,z)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if n== -1{d=z
goto g
}
o=0
if g==o{p=o
goto d
}
if n<0{p=o
goto d
}
X= *_i32(a,uint32(g))
if X<=n{p=o
goto d
}
Y= *_i32(a,uint32(g)+4)
Z= *_i32(a,uint32(Y+n<<2))
p=Z
d:d=p
goto g
v: *_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+380)=b+8
goto h
u: *_i32(a,uint32(b)+192)=l2
*_i32(a,uint32(b)+380)=b+152
goto h
x:u= *_i32(a,uint32(d)+4)
v=0
if l3==v{r=v
goto i
}
C= *_i32(a,uint32(u)+68)
*_i32(a,uint32(u)+68)=C+1
if base.B2i32(0<C)==0{r=v
goto i
}
aj= *_i32(a,uint32(l3))
switch aj-1{case 0:goto A
case 1:goto B
default:}
e: *_i32(a,uint32(l3)+4)=u
*_i32(a,uint32(l3))=2
r=1
i:if r==0{h=j
goto b
}
ao= *_i32(a,uint32(d)+4)
Fn19968(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h=r
goto b
w:s= *_i32(a,uint32(d)+4)
t=0
if l3==t{q=t
goto j
}
A= *_i32(a,uint32(s)+112)
*_i32(a,uint32(s)+112)=A+1
if base.B2i32(0<A)==0{q=t
goto j
}
ac= *_i32(a,uint32(l3))
switch ac-1{case 0:goto C
case 1:goto D
default:}
k: *_i32(a,uint32(l3)+4)=s
B=1
*_i32(a,uint32(l3))=B
q=B
j:if q==0{h=j
goto b
}
ah= *_i32(a,uint32(d)+4)
Fn20024(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return q
D:af= *_i32(a,uint32(l3)+4)
Fn19968(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto k
C:ad= *_i32(a,uint32(l3)+4)
Fn20024(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto k
B:am= *_i32(a,uint32(l3)+4)
Fn19968(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto e
A:ak= *_i32(a,uint32(l3)+4)
Fn20024(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto e
goto e
}
func Fn20414(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,n,z,o,A,p,B,ac,ad,ae,af,ag,C,c,D,E int32
var F,G,H,I,J,K,d,q,r,L,e,f,N,s,t,O int32
var u,P,v,Q,R,S int32
var T,w,U,x,g,ah,ai,aj,V,b,W,X,y,h,i,j int64
var k,Y,Z,aa,ab int64
l= *_i32(a,uint32(l0)+24)
n=2
z=int32(uint32(l)>>(uint(n)%32))+l
o= *_i32(a,uint32(l0)+28)
A=int32(uint32(o)>>(uint(n)%32))+o
T=base.I64_extend_i32_u(A)
p= *_i32(a,uint32(l0)+32)
B=int32(uint32(p)>>(uint(n)%32))+p
w=base.I64_extend_i32_u(B)
ac= *_i32(a,uint32(l0)+16)
ad= *_i32(a,uint32(l0)+12)
ae= *_i32(a,uint32(l0)+8)
af= *_i32(a,uint32(l0)+4)
ag= *_i32(a,uint32(l0))
U=base.I64_extend_i32_u(o)
x=base.I64_extend_i32_u(l)
C= *_i32(a,uint32(l0)+20)
g=base.I64_extend_i32_u(C)
c=l1
D=l2
E=ad
F=ac
G=ag
H=ae
I=af
for{ah=int64(*_u32(a,uint32(c+12)))
ai=int64(*_u32(a,uint32(c+8)))
J= *_i32(a,uint32(c))
K=J+G
aj=int64(*_u32(a,uint32(c+4)))
V=base.I64_extend_i32_u(base.B2i32(uint32(K)<uint32(J)))+(aj+base.I64_extend_i32_u(I))
b=32
W=ai+base.I64_extend_i32_u(H)+int64(uint64(V)>>(uint(b)%64))
X=ah+base.I64_extend_i32_u(E)+int64(uint64(W)>>(uint(b)%64))
d=l3+F+base.I32_wrap_i64(int64(uint64(X)>>(uint(b)%64)))
y=4294967295
h=V&y
i=base.I64_extend_i32_u(K)
j=W&y
k=X&y
Y=h*w+i*g+j*T+k*base.I64_extend_i32_u(z)
Z=base.I64_extend_i32_u(d*z)+(h*g+i*x+j*w+k*T+int64(uint64(Y)>>(uint(b)%64)))
aa=base.I64_extend_i32_u(d*A)+(h*x+i*U+j*g+k*w)+int64(uint64(Z)>>(uint(b)%64))
ab=base.I64_extend_i32_u(d*B)+(h*U+i*base.I64_extend_i32_u(p)+j*x+k*g)+int64(uint64(aa)>>(uint(b)%64))
q=d*C+base.I32_wrap_i64(int64(uint64(ab)>>(uint(b)%64)))
r=int32(uint32(q)>>2)+q&-4
L=base.I32_wrap_i64(Y)
e=r+L
f=31
N=base.I32_wrap_i64(Z)
s=int32(uint32(e^r|(r^L)^e)>>(uint(f)%32))+N
t= -1
O=base.I32_wrap_i64(aa)
u=int32(uint32((s^t)&N)>>(uint(f)%32))+O
P=base.I32_wrap_i64(ab)
v=int32(uint32((u^t)&O)>>(uint(f)%32))+P
Q=int32(uint32((v^t)&P)>>(uint(f)%32))+q&3
R=16
S=D-R
if 15<uint32(S){c=c+R
D=S
E=v
F=Q
G=e
H=u
I=s
continue
}
break
break
}
*_i32(a,uint32(l0)+16)=Q
*_i32(a,uint32(l0)+12)=v
*_i32(a,uint32(l0)+8)=u
*_i32(a,uint32(l0)+4)=s
*_i32(a,uint32(l0))=e
return
}
func Fn20471(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,h,w,i,e,x,y,z,f,j,A,B,C,D,E int32
var F,G,H,I,J,K,L,k,N,g,l,n,o,O,P,p int32
var d,Q,Z,aa,ab,q,R,S,c,ac,r,s,T,b,t,ad int32
var ae,af,U,V,W,ag,X,Y int32
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l0)+4)
h=4
w=(u^int32(uint32(v)>>(uint(h)%32)))&252645135
i=w<<(uint(h)%32)^v
e=18
x= -859045888
y=(i<<(uint(e)%32)^i)&x
z=int32(uint32(y)>>(uint(e)%32))|y^i
f=1
j=u^w
A=(j<<(uint(e)%32)^j)&x
B=int32(uint32(A)>>(uint(e)%32))|A^j
C=1431655765
D=(int32(uint32(z)>>(uint(f)%32))^B)&C
E=D^B
F=8
G=D<<(uint(f)%32)^z
H=(int32(uint32(E)>>(uint(F)%32))^G)&16711935
I=H^G
J=H<<(uint(F)%32)^E
K=(int32(uint32(I)>>(uint(f)%32))^J)&C
L=K^J
k=K<<(uint(f)%32)^I
N=16
g=l1
l=int32(uint32(L)>>(uint(h)%32))&251658240|k&65280|k<<(uint(N)%32)&16711680|int32(uint32(k)>>(uint(N)%32))&255
n=L
o=0
for{O=1
P=O<<(uint(o)%32)&33027
if P!=0{p=O
}else{p=2
}
d=int32(uint32(l)>>(uint(p)%32))
Q=2
Z= *_i32(a,uint32((int32(uint32(d)>>7)&3|int32(uint32(d)>>8)&60)<<(uint(Q)%32))+uint32(_consts[152]))
aa= *_i32(a,uint32(d&63<<(uint(Q)%32))+uint32(_consts[153]))
ab= *_i32(a,uint32(int32(uint32(d)>>13)&252)+uint32(_consts[154]))
if P!=0{q=27
}else{q=26
}
R=int32(int64(d)|int64(l<<(uint(q)%32)))
S=48
c=2
ac= *_i32(a,uint32((int32(uint32(d)>>21)&15|int32(uint32(R)>>22)&S)<<(uint(c)%32))+uint32(_consts[155]))
r=Z|aa|ab|ac
s=16
T=268435455
b=int32(uint32(n&T)>>(uint(p)%32))
t=6
ad= *_i32(a,uint32((int32(uint32(b)>>(uint(t)%32))&3|int32(uint32(b)>>7)&60)<<(uint(c)%32))+uint32(_consts[156]))
ae= *_i32(a,uint32(b&63<<(uint(c)%32))+uint32(_consts[157]))
af= *_i32(a,uint32((int32(uint32(b)>>13)&15|int32(uint32(b)>>14)&S)<<(uint(c)%32))+uint32(_consts[158]))
U=int32(int64(b)|int64(n<<(uint(q)%32)))
V=20
W=1
ag= *_i32(a,uint32(int32(uint32(U)>>(uint(V)%32))&224|(int32(uint32(b)>>(uint(V)%32))&W|int32(uint32(b)>>21)&t)<<(uint(c)%32))+uint32(_consts[159]))
X=ad|ae|af|ag
*_i32(a,uint32(g))=base.I32_rotl(r<<(uint(s)%32),c)|X&65535<<(uint(c)%32)
*_i32(a,uint32(g+4))=(r&67043328|int32(uint32(X)>>(uint(s)%32)))<<(uint(t)%32)|int32(uint32(r)>>26)
Y=o+W
if Y!=s{g=g+8
l=R&T
n=U
o=Y
continue
}
break
break
}
return
}
func Fn21047(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,D,y,z,c,V,q,b,W,E,e,X,F,f,Y,A int32
var s,B,G,Z,g,aa,ab,r,ac,H,t,ad,ae,af,ag,u int32
var v,I,w,ah,ai,aj,ak,J,al,x,am,an,C,K,L,N int32
var O,P,Q,R,S,T,h,i,j,k,l,n,o,p,ao,ap int32
var U,aq,ar,as,at,au,av,aw,ax int32
d=0
D= *_i32(a,uint32(l0))
y=524298
z=431
c=Fn18225(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if c!=0{goto f
}
K=z
L=y
N=d
g:O=d
P=0
Q=K
R=L
S=N
h:T=0
h=T
i=T
j=O
k=P
l=Q
n=R
o=S
p=d
b:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9122138,l,8677509)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
U=0
Fn17930(m,9,n,U,U)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn18226(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17307(m,o)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17307(m,j)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17307(m,k)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17307(m,i)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17307(m,h)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17285(m,p)
a=m.M
ax=m.ExcPending
if ax==0{return 0
}
a:return 0
f:q=int32(uint32(l1+7)>>3)
b=Fn17322(m,D,q,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b==0{goto d
}
E=D+q
e=Fn17322(m,E,20,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if e==0{goto d
}
F=E+20
f=Fn17322(m,F,q,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if f==0{goto i
}
s=F+q
if l2!=0{goto j
}
g=Fn17322(m,s,20,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if g==0{goto k
}
ab= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=ab|4
r=Fn17308(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if r!=0{goto l
}
H=g
m:h=H
i=0
j=e
k=f
l=434
n=524291
o=b
p=d
goto b
d:K=434
L=524291
N=b
goto g
i:A=0
h=A
i=A
j=e
k=A
l=434
n=524291
o=b
p=d
goto b
e:w=0
ah= *_i32(a,uint32(c)+8)
if b|ah==w{x=w
goto c
}
ai= *_i32(a,uint32(c)+12)
if e|ai==0{x=w
goto c
}
aj= *_i32(a,uint32(c)+16)
if f|aj==0{x=w
goto c
}
Fn18669(m,c+8,b,e,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
J=1
al= *_i32(a,uint32(c)+104)
*_i32(a,uint32(c)+104)=al+J
x=J
c:if x==0{goto n
}
am=Fn18229(m,c,v,u)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto o
}
*_i32(a,uint32(l0))=I
return c
l:t=Fn17282(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if t==0{goto p
}
ae=Fn17298(m,r,f,g,b,t)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto q
}
Fn17285(m,t)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
u=g
v=r
I=s+20
goto e
j:B=0
G=Fn17322(m,s,q,B)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if G==0{H=B
goto m
}
u=B
v=G
I=s+q
goto e
k:O=e
P=f
Q=434
R=524291
S=b
goto h
p:h=g
i=r
j=e
k=f
l=434
n=524291
o=b
p=d
goto b
q:h=g
i=r
j=e
k=f
l=434
n=524291
o=b
p=t
goto b
n:h=u
i=v
j=e
k=f
l=z
n=y
o=b
p=d
goto b
o:C=0
h=u
i=v
j=C
k=C
l=z
n=y
o=C
p=d
goto b
}
func Fn21578(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,K,w,D,c,e,d,f,g,h,n,o,p,q,L,N int32
var O,P,E,F,Q,A,R,x,S,T,U,r,s,t,u,i int32
var j,k,l,G,H,y,z,B,C,I,V,J,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,v int32
b=0
K=m.G0
w=K-16
m.G0=w
if l0==b{v=b
goto c
}
if l1==0{y=b
z=b
B=b
C=b
goto f
}
D= *_i32(a,uint32(l1))
if D==0{y=b
z=b
B=b
C=b
goto f
}
c=l1
e=b
d=D
f=b
g=b
h=b
n=b
o=b
p=b
q=b
i:L=int32(*_u8(a,uint32(d)))
switch L-99{case 0:goto j
default:r=e
s=f
t=g
u=h
i=n
j=o
k=p
l=q
case 8:goto k
case 13:goto l
}
b:G=c+20
H= *_i32(a,uint32(G))
if H!=0{c=G
e=r
d=H
f=s
g=t
h=u
n=i
o=j
p=k
q=l
goto i
}
y=i
z=j
B=k
C=l
f:I= *_i32(a,uint32(l0))
if I==0{goto m
}
V= *_i32(a,uint32(I)+4)
J=V
n:W=Fn20066(m,l0+4,B,C,J)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{v=b
goto c
}
if z!=0{goto o
}
p:if y!=0{goto q
}
g:v=1
c:m.G0=w+16
return v
d:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9112051,x,8673492)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(w))=d
Fn17930(m,57,252,9040380,w)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
v=b
goto c
r:if h==0{r=e
s=f
t=g
u=c
i=n
j=o
k=p
l=c
goto b
}
x=86
goto d
e:r=e
s=f
t=g
u=h
i=n
j=o
k=p
l=q
goto b
l:R=Fn37990(m,8594314,d+1)
a=m.M
if R==0{goto r
}
goto e
k:E=int32(*_u8(a,uint32(d)+1))
if E!=101{goto s
}
F=int32(*_u8(a,uint32(d)+2))
if F!=121{goto t
}
Q=int32(*_u8(a,uint32(d)+3))
A=Q
h:if A!=0{goto e
}
if g==0{r=e
s=f
t=c
u=h
i=n
j=c
k=p
l=q
goto b
}
x=75
goto d
j:N=int32(*_u8(a,uint32(d)+1))
switch N-105{case 0:goto u
default:r=e
s=f
t=g
u=h
i=n
j=o
k=p
l=q
goto b
case 6:}
P=Fn37990(m,8494928,d+2)
a=m.M
if P!=0{goto e
}
if f==0{r=e
s=c
t=g
u=h
i=c
j=o
k=p
l=q
goto b
}
x=63
goto d
u:O=Fn37990(m,8667493,d+2)
a=m.M
if O!=0{goto e
}
if e==0{r=c
s=f
t=g
u=h
i=n
j=o
k=c
l=q
goto b
}
x=52
goto d
s:A=101-E
goto h
t:A=121-F
goto h
a:return 0
m:J=0
goto n
o:Y= *_i32(a,uint32(l0)+12)
Z= *_i32(a,uint32(l0)+16)
Fn18831(m,Y,Z,9130974,99)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i64(a,uint32(l0)+12)=0
ab=Fn18914(m,z,l0+12,0,l0+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{v=b
goto c
}
goto p
q:ad= *_i32(a,uint32(l0)+20)
ae= *_i32(a,uint32(l0)+24)
Fn18831(m,ad,ae,9130974,99)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i64(a,uint32(l0)+20)=0
ag=Fn18914(m,y,l0+20,0,l0+24)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{v=b
goto c
}
goto g
goto g
}
func Fn21842(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,I,s,z,c,h,l,i,j,k,n,o,J,K,L,N int32
var u,O,P,Q,b,p,q,r,d,e,A,B,R,C,S,T int32
var t,v,U,w,V,D,E,W,F,X,Y,x,Z,G,aa,ab int32
var ac,ad,H,ae,af,ag,ah,ai,y,aj,ak,g int32
f=0
I=m.G0
s=I-16
m.G0=s
if l0==f{goto k
}
if l1==0{goto b
}
z= *_i32(a,uint32(l1))
if z==0{goto b
}
c=l1
h=z
l=f
i=f
j=f
k=f
n=f
o=f
l:J=int32(*_u8(a,uint32(h)))
switch J-100{case 0:goto m
default:b=l
p=i
q=j
r=k
d=n
e=o
case 3:goto n
case 12:goto o
}
d:A=c+20
B= *_i32(a,uint32(A))
if B!=0{c=A
h=B
l=b
i=p
j=q
k=r
n=d
o=e
goto l
}
if d==0{goto g
}
R= *_i32(a,uint32(l0)+8)
switch R{case 0:C=9363848
goto h
case 1:goto p
default:}
i:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9121762,596,8569230)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
x=0
Fn17930(m,57,524550,x,x)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
g=x
c:m.G0=s+16
return g
k:g=0
goto c
b:g=1
goto c
e:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9109731,u,8675767)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(s))=h
Fn17930(m,57,252,9040380,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g=0
goto c
q:if k==0{b=l
p=i
q=j
r=c
d=n
e=c
goto d
}
u=552
goto e
f:b=l
p=i
q=j
r=k
d=n
e=o
goto d
o:N=Fn37990(m,8594314,h+1)
a=m.M
if N==0{goto q
}
goto f
n:L=Fn37990(m,8687890,h+1)
a=m.M
if L!=0{goto f
}
if j==0{b=l
p=i
q=c
r=k
d=c
e=o
goto d
}
u=541
goto e
m:K=Fn37990(m,8775062,h+1)
a=m.M
if K!=0{goto f
}
if i==0{b=c
p=c
q=j
r=k
d=n
e=o
goto d
}
u=530
goto e
a:return 0
g:if e!=0{goto r
}
j:if b==0{goto b
}
af= *_i32(a,uint32(b)+12)
if af==0{goto b
}
ag= *_i32(a,uint32(b)+8)
if ag==0{goto b
}
ah= *_i32(a,uint32(l0)+16)
Fn18829(m,ah,9121762,612)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
y=0
*_i32(a,uint32(l0)+16)=y
aj=Fn18914(m,b,l0+16,y,l0+20)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{g=y
goto c
}
goto b
h:S= *_i32(a,uint32(d)+4)
if S!=4{goto i
}
T= *_i32(a,uint32(d)+8)
t=T
v=C
s:U=int32(*_i8(a,uint32(t)))
w=Fn18778(m,U)
a=m.M
V=int32(*_i8(a,uint32(v)))
D=Fn18778(m,V)
a=m.M
if w!=D{F=D
goto t
}
E=1
W=int32(*_u8(a,uint32(t)))
if W!=0{t=t+E
v=v+E
goto s
}
F=w
t:if w-F==0{goto g
}
goto i
p:C=9368415
goto h
r:G=0
aa= *_i32(a,uint32(e)+4)
if aa!=4{g=G
goto c
}
ab= *_i32(a,uint32(l0)+4)
Fn18829(m,ab,9121762,604)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(e)+8)
H=Fn18840(m,ad,9121762,605)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l0)+4)=H
if H==0{g=G
goto c
}
goto j
goto j
}
func Fn23448(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var F,b,G,t,u,e,k,H,v,w,I,x,J,K,l,L int32
var c,y,n,g,h,N,O,P,Q,o,R,S,T,U,p,q int32
var i,V,W,z,j,A,r,d,B,X,Y,C,f,D,Z,aa int32
var ab,ac,ad,s,ae int32
var E int64
_=aa
F=m.G0
b=F-48
m.G0=b
if l1!=0{goto h
}
t=0
i:u= *_i32(a,uint32(l0))
if l2==0{goto c
}
if l3==0{goto c
}
e= *_i32(a,uint32(l2))
k=int32(*_u8(a,uint32(l3)))
if k==139{goto d
}
if k==176{goto j
}
v=k
k:w=v&255
if w!=177{goto l
}
x=l3
m:J= *_i32(a,uint32(x)+20)
K= *_i32(a,uint32(J))
l=K
n:if l==e{goto d
}
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=e
Fn22913(m,l0,8580642,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=l1
b:D=int32(*_u8(a,uint32(l0)+220))
if 2<=uint32(D){goto o
}
p:ac= *_i32(a,uint32(l0))
Fn22853(m,ac,l3)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
s=f
e:Fn22854(m,u,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
m.G0=b+48
return s
h:G= *_i32(a,uint32(l1))
t=G
goto i
c:if l3==0{s=l1
goto e
}
f=l1
goto b
d:if 0<e{goto q
}
d=l1
B=e
r:X=int32(*_u8(a,uint32(u)+87))
if X!=0{f=d
goto b
}
Y=int32(*_u8(a,uint32(l3)))
if Y!=139{f=d
goto b
}
if d==0{f=d
goto b
}
C= *_i32(a,uint32(d+t<<4+8))
*_i32(a,uint32(C)+28)=B
*_i32(a,uint32(C)+16)=l3
s=d
goto e
j:H=int32(*_u8(a,uint32(l3)+2))
v=H
goto k
l:if w!=139{l=1
goto n
}
I= *_i32(a,uint32(l3)+20)
x=I
goto m
a:return 0
q:c=l1
y=e
n=0
g=l2+4
s:h=Fn23598(m,l0,l3,n,y)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if h==0{j=c
goto f
}
if c==0{goto t
}
o= *_i32(a,uint32(c))
R= *_i32(a,uint32(c)+4)
if o<R{goto u
}
S= *_i32(a,uint32(l0))
T=Fn23509(m,S,c,h)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p=T
v:if p!=0{i=p
goto g
}
j=0
f:A=n+1
r= *_i32(a,uint32(l2))
if A<r{c=j
y=r
n=A
g=g+4
goto s
}
d=j
B=r
goto r
g:V= *_i32(a,uint32(g))
*_i32(a,uint32(g))=0
W= *_i32(a,uint32(i))
z=4
*_i32(a,uint32(i+W<<(uint(z)%32)-z))=V
j=i
goto f
u: *_i32(a,uint32(c))=o+1
q=c+o<<4
*_i32(a,uint32(q+20))=0
*_i64(a,uint32(q+12))=0
*_i32(a,uint32(q+8))=h
i=c
goto g
t:O= *_i32(a,uint32(l0))
P=Fn23443(m,O,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
p=P
goto v
o:Z=3
*_u8(a,uint32(l0)+220)=uint8(Z)
E=0
*_i64(a,uint32(b)+40)=E
*_i64(a,uint32(b)+32)=E
*_i32(a,uint32(b)+28)=15620
*_i32(a,uint32(b)+24)=15621
*_i32(a,uint32(b)+20)=l0
aa=Fn23462(m,b+20,l3)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_u8(a,uint32(l0)+220)=uint8(D)
goto p
}
func Fn23500(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,n,L,N,o,v,p,w,x,O,y,e,P,z,A,f int32
var B,q,c,r,d,Q,g,R,C,h,S,T,U,V,i,D int32
var E,s,F,W,j,X,G,Y,k,Z,H,t,I,aa,l,ab int32
var J,b,K,ac int32
_=T
u=0
n= *_i32(a,uint32(l0))
L= *_i32(a,uint32(n)+40)
if L!=0{goto f
}
N=int32(*_u16(a,uint32(l1)+6))
if N&1056!=0{goto g
}
o= *_i32(a,uint32(l1)+20)
if o==0{goto c
}
v= *_i32(a,uint32(o))
if v<=0{goto c
}
p=u
h:w=o+8+p<<4
x= *_i32(a,uint32(w)+4)
if x==0{goto b
}
O=int32(*_u8(a,uint32(w)+9))
if O&3!=0{goto b
}
y= *_i32(a,uint32(n)+280)
if y==0{goto b
}
e=y
i:P= *_i32(a,uint32(e))
if x==P{goto j
}
z= *_i32(a,uint32(e)+12)
if z!=0{e=z
goto i
}
b:A=p+1
if A!=v{p=A
goto h
}
c:f= *_i32(a,uint32(l1)+24)
if f==0{goto d
}
B= *_i32(a,uint32(f))
if B<=0{goto d
}
q=u
c=B
k:r=f+8+q*48
d= *_i32(a,uint32(n)+280)
if d==0{goto e
}
Q= *_i32(a,uint32(r))
g=d
l:R= *_i32(a,uint32(g))
if Q==R{goto m
}
C= *_i32(a,uint32(g)+12)
if C!=0{g=C
goto l
}
e:h= *_i32(a,uint32(r)+40)
S=int32(*_u8(a,uint32(r)+14))
if S&8==0{goto n
}
i= *_i32(a,uint32(h))
if i<=0{b=c
goto a
}
if d==0{b=c
goto a
}
D=h+4
E=0
if i!=1{goto o
}
I=E
p:aa= *_i32(a,uint32(D+I<<2))
l=d
q:ab= *_i32(a,uint32(l))
if aa!=ab{goto r
}
*_i32(a,uint32(l))=0
b=c
a:K=q+1
if K<b{q=K
c=b
goto k
}
d:Fn23699(m,l0,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto s
}
return 0
f:return 2
g:return 1
j: *_i32(a,uint32(e))=0
goto b
m: *_i32(a,uint32(g))=0
goto e
n:if h==0{b=c
goto a
}
T=Fn23462(m,l0,h)
a=m.M
U=m.ExcPending
if U==0{V= *_i32(a,uint32(f))
b=V
goto a
}
s:return 0
o:s=E
t:F=D+s<<2
W= *_i32(a,uint32(F))
j=d
u:X= *_i32(a,uint32(j))
if W==X{goto v
}
G= *_i32(a,uint32(j)+12)
if G!=0{j=G
goto u
}
w:Y= *_i32(a,uint32(F)+4)
k=d
x:Z= *_i32(a,uint32(k))
if Y!=Z{goto y
}
*_i32(a,uint32(k))=0
z:t=s+2
if t!=i&2147483646{s=t
goto t
}
if i&1==0{b=c
goto a
}
I=t
goto p
v: *_i32(a,uint32(j))=0
goto w
y:H= *_i32(a,uint32(k)+12)
if H!=0{k=H
goto x
}
goto z
r:J= *_i32(a,uint32(l)+12)
if J!=0{l=J
goto q
}
b=c
goto a
}
func Fn23580(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,C,t,k,u,D,v,l,w,E,b,c,F,g,h,G int32
var H,I,J,K,L,N,O,P,Q,x,n,i,e,o,R,S int32
var j,T,y,p,U,V,W,X,d,q,Y,z,Z,aa,r,A int32
var B,s,ab int32
_=V
f=l2
C=int32(*_u8(a,uint32(l1)+43))
if C==1{goto f
}
k= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l1)+60)
if u==0{goto g
}
D= *_i32(a,uint32(k)+16)
v= -1
l=D+12
h:w=v+1
E= *_i32(a,uint32(l))
if u!=E{v=w
l=l+16
goto h
}
b=w
i:c= *_i32(a,uint32(l0)+8)
if l4<0{goto j
}
g=l4
k: *_i32(a,uint32(l6))=g
h=g+1
G=int32(*_u8(a,uint32(l1)+28))
if G&128!=0{goto c
}
if l5!=0{goto l
}
m:Fn23479(m,l0,g,b,l1,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b: *_i32(a,uint32(l7))=h
x= *_i32(a,uint32(l1)+8)
if x==0{goto n
}
n=l3
i=0
e=x
o:o=i+h
R=int32(*_u16(a,uint32(e)+55))
if R&3!=2{j=n
goto d
}
S=int32(*_u8(a,uint32(l1)+28))
if S&128==0{j=n
goto d
}
*_i32(a,uint32(l6))=o
j=0
d:if l5!=0{goto p
}
q:y= *_i32(a,uint32(e)+44)
p= *_i32(a,uint32(c)+108)
U= *_i32(a,uint32(c)+112)
if U<=p{goto r
}
*_i32(a,uint32(c)+108)=p+1
X= *_i32(a,uint32(c)+104)
d=X+p*20
q=0
*_i32(a,uint32(d)+16)=q
*_i32(a,uint32(d)+12)=b
*_i32(a,uint32(d)+8)=y
*_i32(a,uint32(d)+4)=o
*_u16(a,uint32(d)+2)=uint16(q)
*_u8(a,uint32(d))=uint8(f)
*_u8(a,uint32(d)+1)=uint8(q)
s:Fn23578(m,l0,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
z= *_i32(a,uint32(c)+108)
if z<=0{goto e
}
Z= *_i32(a,uint32(c)+104)
aa=j&255
*_u16(a,uint32(Z+z*20-18))=uint16(aa)
e:r=i+1
A= *_i32(a,uint32(e)+20)
if A!=0{n=j
i=r
e=A
goto o
}
B=r
s=r+h
t:ab= *_i32(a,uint32(l0)+44)
if ab<s{goto u
}
v:return B
f:t= -999
*_i32(a,uint32(l7))=t
*_i32(a,uint32(l6))=t
return 0
g:b= -32768
goto i
j:F= *_i32(a,uint32(l0)+44)
g=F
goto k
c:J=int32(*_u8(a,uint32(k)+95))
if J!=0{goto b
}
if b==1{goto b
}
K= *_i32(a,uint32(k)+16)
L= *_i32(a,uint32(K+b<<4)+4)
N=int32(*_u8(a,uint32(L)+9))
if N==0{goto b
}
O= *_i32(a,uint32(l1)+20)
P= *_i32(a,uint32(l1))
Fn23638(m,l0,b,O,base.B2i32(f==116),P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
l:H=int32(*_u8(a,uint32(l5)))
if H==0{goto c
}
goto m
a:return 0
n:B=0
s=h
goto t
p:T=int32(*_u8(a,uint32(i+(l5+1))))
if T==0{goto e
}
goto q
r:V=Fn23055(m,c,f,o,y,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto s
u: *_i32(a,uint32(l0)+44)=s
goto v
}
func Fn23639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var x,b,o,p,e,y,z,A,B,q,c,r,f,j,C,k int32
var D,E,l,s,t,u,F,G,g,d,H,I,J,K,L,N int32
var O,P,Q,R,h,S,T,U,V,i,n,W,X,Y,Z,v int32
var aa,ab,ac,ad,ae,w,af,ag int32
_=P
x= *_i32(a,uint32(l0)+40)
b= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+56)
if o<=0{goto g
}
p=o-1
e= *_i32(a,uint32(b)+108)
y= *_i32(a,uint32(b)+112)
if y<=e{goto h
}
*_i32(a,uint32(b)+108)=e+1
B= *_i32(a,uint32(b)+104)
q=20
c=B+e*q
r=0
*_i32(a,uint32(c)+16)=r
*_i32(a,uint32(c)+12)=l3
*_i32(a,uint32(c)+8)=r
*_i32(a,uint32(c)+4)=p
*_i32(a,uint32(c))=q
f=e
d:j=int32(*_u16(a,uint32(l2)+8))
if j==0{goto b
}
C=int32(*_u8(a,uint32(l1)+43))
if C!=0{goto b
}
k= *_i32(a,uint32(l1)+52)
if k==0{goto b
}
D= *_i32(a,uint32(k))
if j<=D{goto i
}
b:E= *_i32(a,uint32(l0))
g=E
d=0
e:H=int32(*_u8(a,uint32(g)+87))
if H==0{goto j
}
k:if d!=0{goto l
}
m:K=int32(*_u8(a,uint32(l2)+10))
if K&32==0{goto f
}
L=int32(*_u8(a,uint32(l1)+30))
if L&1==0{goto f
}
N= *_i32(a,uint32(l1)+4)
O=base.I32_div_s(l2-N,int32(12))
P=Fn23478(m,b,97,l3,1,O+2,l1,-5)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c:if f!=0{goto n
}
o:af= *_i32(a,uint32(l0)+40)
if x<af{goto p
}
q:return
g:f=0
goto d
h:z=Fn23055(m,b,20,p,0,l3)
a=m.M
A=m.ExcPending
if A==0{f=z
goto d
}
a:return
i:l= *_i32(a,uint32(l0))
s=0
t= *_i32(a,uint32(k+j<<4-8))
if t==s{g=l
d=s
goto e
}
u=0
F=Fn23499(m,l,t,u,u)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=l
d=F
goto e
j:Fn23480(m,l0,d,l3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto k
l:Fn22853(m,g,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto m
f:R=int32(*_i8(a,uint32(l2)+5))
if R<66{goto c
}
h= *_i32(a,uint32(b)+108)
S= *_i32(a,uint32(b)+112)
if S<=h{goto r
}
*_i32(a,uint32(b)+108)=h+1
V= *_i32(a,uint32(b)+104)
i=V+h*20
*_i32(a,uint32(i)+16)=0
*_i64(a,uint32(i)+8)=1
*_i32(a,uint32(i)+4)=l3
*_i32(a,uint32(i))=98
n=h
s:W= *_i32(a,uint32(b))
X=int32(*_u8(a,uint32(W)+87))
if X!=0{goto c
}
Y= *_i32(a,uint32(b)+104)
if n<0{goto t
}
v=n
u:Fn23046(m,b,Y+v*20,l2+5,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
r:T=Fn23055(m,b,98,l3,1,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
n=T
goto s
t:Z= *_i32(a,uint32(b)+108)
v=Z-1
goto u
n:ab= *_i32(a,uint32(b)+108)
ac= *_i32(a,uint32(b))
ad=int32(*_u8(a,uint32(ac)+87))
if ad!=0{goto v
}
ae= *_i32(a,uint32(b)+104)
w=ae+f*20
w: *_i32(a,uint32(w)+8)=ab
goto o
v:w=28167352
goto w
p:ag= *_i32(a,uint32(l0))
*_i32(a,uint32(ag)+68)= -1
goto q
}
func Fn23679(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,i,d,s,e,t,O,u,v,w,x,b,y,P,Q,z int32
var R,S,A,B,f,T,j,U,V,W,k,l,X,Y,C,D int32
var Z,E,aa,F,ab,n,o,G,p,g,H,I,ac,ad,q,J int32
var K,h,ae,r,af int32
var L,N int64
c=0
i= *_i32(a,uint32(l1))
d=int32(*_u8(a,uint32(l2)))
if d!=0{goto d
}
b=c
y=c
e:if b<2{goto b
}
P=int32(*_u8(a,uint32(l2+b-1)))
Q=int32(*_u8(a,uint32(P)+uint32(_consts[160])))
z=int32(*_u8(a,uint32(l2)))
R=int32(*_u8(a,uint32(z)+uint32(_consts[160])))
S=base.I32_rem_u_s(Q*3^R<<2^b,int32(127))
A=int32(*_u8(a,uint32(S)+uint32(_consts[161])))
if A==0{goto b
}
B=A
f:f=B&255
T=int32(*_u8(a,uint32(f)+uint32(_consts[162])))
if b!=T{goto a
}
j=int32(*_u16(a,uint32(f<<1)+uint32(_consts[163])))
U=int32(*_u8(a,uint32(j)+uint32(_consts[164])))
if z&223!=U{goto a
}
V=int32(*_u8(a,uint32(j)+uint32(_consts[165])))
W=int32(*_u8(a,uint32(l2)+1))
if V!=W&223{goto a
}
if b==2{goto g
}
k=l2+2
l=j+24560834
L=base.I64_extend_i32_u(b)-2
h:X=int32(*_u8(a,uint32(l)))
Y=int32(*_u8(a,uint32(k)))
if X!=Y&223{goto a
}
C=1
N=L-1
if N!=0{k=k+C
l=l+C
L=N
goto h
}
g:Z=int32(*_u8(a,uint32(f)+uint32(_consts[166])))
E=Z
i:if y!=0{goto c
}
if b==0{goto c
}
if E==60{n=i
o=d
G=c
goto j
}
c:aa=34
*_u8(a,uint32(l0+i))=uint8(aa)
F=1
ab=int32(*_u8(a,uint32(l2)))
n=i+F
o=ab
G=F
j:if o&255!=0{goto k
}
h=n
l:if G!=0{goto m
}
r=h
n:af=0
*_u8(a,uint32(l0+r))=uint8(af)
*_i32(a,uint32(l1))=r
return
d:s=d
e=c
o:t=s&255
O=int32(*_u8(a,uint32(t)+uint32(_consts[167])))
u=base.B2i32(t!=95)&base.B2i32(O&6==0)
if u!=0{goto p
}
v=e+1
w=int32(*_u8(a,uint32(l2+1+e)))
if w!=0{s=w
e=v
goto o
}
x=v
q:if 245<uint32((d-58)&255){goto c
}
b=x
y=u
goto e
p:x=e
goto q
b:E=60
goto i
a:D=int32(*_u8(a,uint32(f)+uint32(_consts[168])))
if D!=0{B=D
goto f
}
goto b
k:p=l2
g=n
H=o
r: *_u8(a,uint32(l0+g))=uint8(H)
I=g+1
ac=int32(*_u8(a,uint32(p)))
if ac!=34{goto s
}
ad=34
*_u8(a,uint32(l0+I))=uint8(ad)
q=g+2
t:J=p+1
K=int32(*_u8(a,uint32(J)))
if K!=0{p=J
g=q
H=K
goto r
}
h=q
goto l
s:q=I
goto t
m:ae=34
*_u8(a,uint32(l0+h))=uint8(ae)
r=h+1
goto n
}
func Fn24048(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,v,w,x,h,y,z,A,B,l,C,D,E,c,F,G int32
var H,I,J,i,K,L,N,j,O,P,n,Q,b,R,o,S int32
var p,T,q,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,d,e int32
var k,af int32
var r,s,t,u,f,ag,ah,ai int64
_,_,_=L,Z,ab
g=0
v=m.G0
w=m.G4
if v-w<65536{goto f
}
x=m.G0
m.G0=x-32
h=7
y=Fn22857(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{d=g
e=h
goto b
}
A= *(*int32)(unsafe.Add(a,_consts[169]))
if A!=0{goto g
}
P= *(*int32)(unsafe.Add(a,_consts[171]))
n=m.T0[P].(func(*base.Module,int32)int32)(m,36)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if n==0{d=g
e=h
goto b
}
b=n
d: *_i32(a,uint32(b)+32)=0
f=0
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
R= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+12)=R
ag= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(b)+4)=ag
ah= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+16)=ah
ai= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+24)=ai
o= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b))=o
S= *_i32(a,uint32(l0)+4)
if o!=0{goto h
}
p=12
i:T= *_i32(a,uint32(l0+p))
q=m.T0[T].(func(*base.Module,int32,int32,int32,int32)int32)(m,S,l1,l2,b+32)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if q==0{goto j
}
V= *(*int32)(unsafe.Add(a,_consts[169]))
if V!=0{goto k
}
l:ad= *(*int32)(unsafe.Add(a,_consts[172]))
m.T0[ad].(func(*base.Module,int32))(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d=0
e=q
b: *_i32(a,uint32(l3))=d
k=e
e:af=m.G0
m.G0=af+32
return k
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:B= *(*int32)(unsafe.Add(a,_consts[170]))
l=m.T0[B].(func(*base.Module,int32)int32)(m,36)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[173]))
if uint32(D)<=35{goto m
}
n:r= *(*int64)(unsafe.Add(a,_consts[174]))
if r<=0{goto c
}
s=base.I64_extend_i32_s(l)
t=int64(*(*uint32)(unsafe.Add(a,_consts[175])))
if r-s<=t{goto o
}
*(*int32)(unsafe.Add(a,_consts[176]))=0
c:E= *(*int32)(unsafe.Add(a,_consts[171]))
c=m.T0[E].(func(*base.Module,int32)int32)(m,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if c==0{d=g
e=h
goto b
}
G= *(*int32)(unsafe.Add(a,_consts[177]))
H=m.T0[G].(func(*base.Module,int32)int32)(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[175]))
i=H+J
*(*int32)(unsafe.Add(a,_consts[175]))=i
K= *(*int32)(unsafe.Add(a,_consts[178]))
if uint32(K)<uint32(i){goto p
}
q:L=28166884
N= *(*int32)(unsafe.Add(a,_consts[179]))
j=N+1
*(*int32)(unsafe.Add(a,_consts[179]))=j
O= *(*int32)(unsafe.Add(a,_consts[180]))
if uint32(j)<=uint32(O){b=c
goto d
}
*(*int32)(unsafe.Add(a,_consts[180]))=j
b=c
goto d
m: *(*int32)(unsafe.Add(a,_consts[173]))=36
goto n
o: *(*int32)(unsafe.Add(a,_consts[176]))=1
u= *(*int64)(unsafe.Add(a,_consts[181]))
if u==0{goto c
}
if t<u-s{goto c
}
*_i32(a,uint32(l3))=0
k=7
goto e
p: *(*int32)(unsafe.Add(a,_consts[178]))=i
goto q
h:p=28
goto i
j: *_i32(a,uint32(l3))=b
k=0
goto e
k:W= *(*int32)(unsafe.Add(a,_consts[177]))
X=m.T0[W].(func(*base.Module,int32)int32)(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=28166848
aa= *(*int32)(unsafe.Add(a,_consts[175]))
*(*int32)(unsafe.Add(a,_consts[175]))=aa-X
ab=28166884
ac= *(*int32)(unsafe.Add(a,_consts[179]))
*(*int32)(unsafe.Add(a,_consts[179]))=ac-1
goto l
}
func Fn24627(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,c,s,f,t,u,k,v,P,Q,w,h,R,S,b,x int32
var T,U,y,V,i,W,z,X,Y,Z,j,A,aa,ab,ac,ad int32
var ae,af,B,ag,ah,ai,aj,ak,C,D,e,l,al,am,E,F int32
var g,an,G,ao,ap,aq,ar,as,H,I,n,at,J,K,L,o int32
var au,av,N,p,aw,ax,q,O,ay,az,aA,aB,r int32
_=ac
d=m.G0
c=d+ -64
m.G0=c
s=16
if l1==0{r=s
goto f
}
f= *_i32(a,uint32(l0)+8)
t=f+104
u= *_i32(a,uint32(l1)+4)
k=0
v= *_i32(a,uint32(t))
if v==k{b=k
goto g
}
P= *_i32(a,uint32(t)+8)
Q=base.I32_rem_u_s(u,P)
w=v+Q<<2
l:h= *_i32(a,uint32(w))
if h==0{b=k
goto g
}
R= *_i32(a,uint32(h)+8)
if u!=R{w=h
goto l
}
S= *_i32(a,uint32(h)+4)
b=S
g:x=0
*_i32(a,uint32(l4))=x
if b==x{goto m
}
y= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(y)+4)
*_i32(a,uint32(y)+4)=l1
i=Fn24628(m,l0,l1,b,l3,l4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if i!=0{goto n
}
j=i
o:A= *_i32(a,uint32(l4))
if A==0{e=j
goto b
}
aa= *_i32(a,uint32(f))
ab= *_i32(a,uint32(b)+140)
ac=Fn25516(m,aa,ab,A)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*_u8(a,uint32(b)+144))
if ae&2==0{e=j
goto b
}
af=int32(*_u8(a,uint32(l1)+1075))
if af&64==0{goto c
}
B= *_i32(a,uint32(l1)+2064)
if B!=0{goto p
}
q:ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+8)
if ai<=0{goto c
}
aj= *_i32(a,uint32(b)+140)
*_i32(a,uint32(c)+48)=aj
Fn24491(m,l1,l0,8783064,d+-16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c:C= *_i32(a,uint32(l1)+20)
if C==0{goto h
}
D= *_i32(a,uint32(l1)+4)
if D== -1{goto h
}
Fn25155(m,C+48,D)
a=m.M
h:e=j
b:l=Fn24619(m,l0,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if l==0{g=e
goto d
}
if l==81{goto r
}
g=l
d:an=int32(*_u8(a,uint32(l1)+1075))
if an&64==0{goto e
}
G= *_i32(a,uint32(l1)+2064)
if G!=0{goto s
}
t:ap= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(ap)+8)
if aq<=0{goto e
}
ar= *_i32(a,uint32(l4))
as= *_i32(a,uint32(f))
H= *_i32(a,uint32(b)+140)
I= -1
n=Fn25435(m,as,base.I64_extend_i32_s(H))
a=m.M
if n==0{o=I
goto i
}
at=int32(*_u8(a,uint32(n)+92))
if at&2!=0{o=I
goto i
}
J= *_i32(a,uint32(n)+64)
K=0
if K<J{goto u
}
L=K
v:o=L
i:au= *_i32(a,uint32(f))
av= *_i32(a,uint32(b)+140)
N= -1
p=Fn25435(m,au,base.I64_extend_i32_s(av))
a=m.M
if p==0{q=N
goto j
}
aw=int32(*_u8(a,uint32(p)+92))
if aw&2!=0{q=N
goto j
}
ax= *_i32(a,uint32(p)+76)
q=ax
j:O= *_i32(a,uint32(f))
ay= *_i32(a,uint32(O)+1532)
az= *_i32(a,uint32(O)+1520)
*_i32(a,uint32(d+-20))=1048576000
*_i32(a,uint32(d+-24))=ay-az
*_i32(a,uint32(d+-28))=q
*_i32(a,uint32(d+-32))=o
*_i32(a,uint32(c)+28)=ar
*_i32(a,uint32(c)+24)=g
*_i32(a,uint32(c)+20)=l3
*_i32(a,uint32(c)+16)=H
Fn24491(m,l1,l0,9095028,d+-48)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
e:aB= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aB)+4)=V
r=g
f:m.G0=c- -64
return r
m:T= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c))=T
Fn24486(m,l1,8443922,c)
a=m.M
U=m.ExcPending
if U==0{r=s
goto f
}
a:return 0
n:if i!=81{e=i
goto b
}
z=Fn24618(m,l0,l1,l3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if z!=0{e=z
goto b
}
Y=Fn24628(m,l0,l1,b,l3,l4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
j=Y
goto o
p:ag= *_i32(a,uint32(B)+4)
if ag<=0{goto c
}
goto q
r:am=int32(*_u8(a,uint32(l1)+199))
if am&2!=0{g=e
goto d
}
E= *_i32(a,uint32(l1)+20)
if E==0{goto k
}
F= *_i32(a,uint32(l1)+4)
if F== -1{goto k
}
Fn25155(m,E+48,F)
a=m.M
k:g=e
goto d
s:ao= *_i32(a,uint32(G)+4)
if ao<=0{goto e
}
goto t
u:L=J
goto v
}
func Fn24628(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,f,b,l,g,i,x,h,y,n,z,A,B,C,D,E int32
var o,F,p,G,H,I,J,K,L,N,q,j,O,P,r,Q int32
var s,t,R,S,T,u,U,V,W,X,Y,v,c,e,Z,w int32
var aa,ab,ac,ad,ae,af,d int32
var ag int64
k=0
f=m.G0
b=f+ -64
m.G0=b
*_i32(a,uint32(l4))=k
l= *_i32(a,uint32(l2)+132)
if l==k{goto h
}
h=l
i:y=int32(*_u8(a,uint32(l1)+1075))
if y&64==0{c=h
goto c
}
n= *_i32(a,uint32(l1)+2064)
if n!=0{goto j
}
k:A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A)+8)
if B<=0{c=h
goto c
}
C= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(b)+48)=C
Fn24491(m,l1,l0,9062463,f+-16)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *_i32(a,uint32(l2)+132)
c=E
c:if c==0{d=c
goto a
}
if c==81{d=c
goto a
}
e=c
l:Z=int32(*_u8(a,uint32(l1)+1075))
if Z&64==0{d=e
goto a
}
w= *_i32(a,uint32(l1)+2064)
if w!=0{goto m
}
f:ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+8)
if ac<=0{d=e
goto a
}
ad= *_i32(a,uint32(l2)+140)
ae= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+12)=ae
*_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=ad
Fn24491(m,l1,l0,8441102,b)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
d=e
a:m.G0=b- -64
return d
n:o=int32(*_u8(a,uint32(l2)+144))
if o&2!=0{goto o
}
if o&4!=0{goto g
}
q=int32(*_u8(a,uint32(g)+144))
if q&4!=0{goto p
}
s=q
q:t=81
if s&8==0{d=t
goto a
}
R= *_i32(a,uint32(g)+136)
S= *_i32(a,uint32(l2)+140)
if S<=R{d=t
goto a
}
g:T=int32(*_u8(a,uint32(l1)+1075))
if T&64==0{goto d
}
u= *_i32(a,uint32(l1)+2064)
if u!=0{goto r
}
s:V= *_i32(a,uint32(l0))
W= *_i32(a,uint32(V)+8)
if W<=0{goto d
}
X= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(b)+16)=X
Fn24491(m,l1,l0,9224935,f+-48)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
d:ag= *_i64(a,uint32(l1)+136)
if ag==0{goto t
}
v=18
u:e=v
goto l
h:g= *_i32(a,uint32(l0)+8)
i=Fn24630(m,l0,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(l2)+132)=i
if i==0{goto n
}
h=i
goto i
b:return 0
j:z= *_i32(a,uint32(n)+4)
if z<=0{c=h
goto c
}
goto k
o:F=int32(*_u8(a,uint32(l1)+1075))
if F&64==0{goto e
}
p= *_i32(a,uint32(l1)+2064)
if p!=0{goto v
}
w:H= *_i32(a,uint32(l0))
I= *_i32(a,uint32(H)+8)
if I<=0{goto e
}
J= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(b)+32)=J
Fn24491(m,l1,l0,9293663,f+-32)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
e:L=Fn24626(m,l0,l1,l2,l4)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
c=L
goto c
v:G= *_i32(a,uint32(p)+4)
if G<=0{goto e
}
goto w
p:j= *_i32(a,uint32(g+8))
if j==0{goto x
}
O= *_i32(a,uint32(j)+8)
P= *_i32(a,uint32(j)+12)
r=base.B2i32(uint32(P)<=uint32(O))
y:if r!=0{goto g
}
Q=int32(*_u8(a,uint32(g)+144))
s=Q
goto q
x:r=1
goto y
r:U= *_i32(a,uint32(u)+4)
if U<=0{goto d
}
goto s
t:v=16
goto u
m:aa= *_i32(a,uint32(w)+4)
if aa<=0{d=e
goto a
}
goto f
goto f
}
func Fn25011(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var x,L,N,O,c,d,P,Q,y,R,S,z,j,T,q,f int32
var r,A,B,e,C,U,V,D,W,k,s,X,Y,l,n,o int32
var h,t,p,E,u,Z,aa,i,ab,b,F,ac,G,v,ad,ae int32
var H,af,ag,ah,ai,aj,ak,w,al,I,g int32
var J,K int64
x=0
L=m.G0
N=m.G4
if L-N<65536{goto g
}
O=m.G0
c=O-32
m.G0=c
d= *_i32(a,uint32(l1)+8)
P= *_i32(a,uint32(d)+16)
if P==0{goto f
}
Q=int32(*_u8(a,uint32(l0)+204))
if Q&1==0{goto h
}
i:l=l3
n=l4
o=x
h=l2&1
d:t=l
p=n
j:E=0
*_i32(a,uint32(c)+28)=E
u= *_i32(a,uint32(d)+16)
if u==E{goto e
}
if h==0{goto e
}
Z= *_i32(a,uint32(u)+36)
if Z!=l2{goto e
}
G=u+4
k:v=Fn24281(m,G,t,p,c+28)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*_u8(a,uint32(l0)+1075))
if ae&64==0{goto b
}
H= *_i32(a,uint32(l0)+2064)
if H!=0{goto l
}
ah= *(*int32)(unsafe.Add(a,_consts[182]))
if ah<=0{goto b
}
m:ai= *_i32(a,uint32(d)+20)
aj= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c))=aj
*_i32(a,uint32(c)+4)=l2
*_i32(a,uint32(c)+12)=v
*_i32(a,uint32(c)+8)=ai+o
Fn24496(m,l0,9102813,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:if v!=0{g=v
goto c
}
w= *_i32(a,uint32(c)+28)
al= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=w+al
I=p-w
if I!=0{t=t+w
p=I
goto j
}
n:g=0
c:m.G0=c+32
return g
g:base.Wasm_trap_unreachable()
for{}
f:z=1
j=l2&z
T=int32(*_u8(a,uint32(l0)+204))
if T&z!=0{l=l3
n=l4
o=x
h=j
goto d
}
q=l3
f=l4
o:r= *_i32(a,uint32(l1)+4)
if r==0{goto p
}
A=4096
if uint32(A)<=uint32(f){goto q
}
B=f
r:if j!=0{goto s
}
e=f
t:if uint32(e)<uint32(f){goto u
}
C=l2
v:U= *_i32(a,uint32(r))
V= *_i32(a,uint32(U)+16)
D=m.T0[V].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,r,C,q,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if D!=0{g=D
goto c
}
k=f-e
if k==0{goto n
}
s=q+e
X= *_i32(a,uint32(d)+16)
if X!=0{l=s
n=k
o=e
h=j
goto d
}
Y=int32(*_u8(a,uint32(l0)+204))
if Y&1==0{q=s
f=k
goto o
}
l=s
n=k
o=e
h=j
goto d
h:y=Fn25012(m,l0,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if y!=0{g=y
goto c
}
S= *_i32(a,uint32(d)+16)
if S==0{goto f
}
goto i
a:return 0
p:g=23
goto c
q:B=A
goto r
s:e=B
goto t
u:C=l2& -129
goto v
e:aa= *(*int32)(unsafe.Add(a,_consts[183]))
i=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,1,40)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if i==0{goto w
}
*_i32(a,uint32(i)+36)=l2
b=i+4
if h!=0{goto x
}
F=0
*_i32(a,uint32(b)+16)=F
K=0
*_i64(a,uint32(b)+8)=K
*_i64(a,uint32(b))=K
*_i32(a,uint32(b)+24)=p
*_i32(a,uint32(b)+28)=F
*_i32(a,uint32(b)+20)=1
y:ac= *_i32(a,uint32(d)+16)
*_i32(a,uint32(i))=ac
*_i32(a,uint32(d)+16)=i
G=b
goto k
w:g=27
goto c
x: *_i32(a,uint32(b)+16)=0
J=0
*_i64(a,uint32(b)+8)=J
*_i64(a,uint32(b))=J
*_i32(a,uint32(b)+24)=16384
*_i32(a,uint32(b)+28)=3
*_i32(a,uint32(b)+20)=1
goto y
l:af= *_i32(a,uint32(H)+4)
if af<=0{goto b
}
ag= *(*int32)(unsafe.Add(a,_consts[182]))
if 0<ag{goto m
}
goto b
goto b
}
func Fn25076(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var R,b,c,j,S,T,s,U,V,W,t,d,X,u,v,k int32
var l,w,x,y,z,f,n,A,B,o,p,C,D,E,F,g int32
var G,e,h,q,H,I,Y,Z,aa,ab,ac,ad,J,K,ae,af int32
var ag,ah,L,N,ai,aj,i,O,ak,P,al,am,an,ao,ap,r int32
var Q int64
R=m.G0
b=R-96
m.G0=b
c= *_i32(a,uint32(l2)+4)
j= *_i32(a,uint32(l2)+8)
if j!=0{goto h
}
if c!=0{goto i
}
N=9238689
j: *_i32(a,uint32(b)+16)=N
ai=Fn24833(m,l0,l1,8635152,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
i=ai
f:if i!=0{r=i
goto g
}
if l0==0{goto a
}
O= *_i32(a,uint32(l1)+108)
if O==7{goto a
}
ak=int32(*_u8(a,uint32(l0)+1075))
if ak&64==0{goto a
}
P= *_i32(a,uint32(l0)+2064)
if P!=0{goto k
}
an= *(*int32)(unsafe.Add(a,_consts[184]))
if an<=0{goto a
}
l: *_i32(a,uint32(b)+4)=9312286
ao= *_i32(a,uint32(O<<2)+uint32(_consts[185]))
*_i32(a,uint32(b))=ao
Fn24499(m,l0,8614281,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
a: *_i32(a,uint32(l1)+108)=7
r=0
g:m.G0=b+96
return r
h:if c!=0{goto m
}
n: *_i32(a,uint32(b)+92)=0
Q=0
*_i64(a,uint32(b)+80)=Q
*_i64(a,uint32(b)+72)=Q
T= *_i32(a,uint32(j))
s=Fn25075(m,l0,T,b+92,b+72,b+68)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if s!=0{r=s
goto g
}
V=int32(*_u8(a,uint32(l1)+116))
if V&8==0{goto o
}
t=9367161
d= *_i32(a,uint32(b)+92)
X= *_i32(a,uint32(b)+76)
if X!=0{e=d
h=t
goto c
}
u=1
if d==0{f=u
goto d
}
v=Fn37997(m,d)
a=m.M
if v==0{f=u
goto d
}
k=d
l=v-1
p:w=int32(*_i8(a,uint32(k)))
x=0
y=base.B2i32(x<=w)
if w<x{f=y
goto d
}
z=1
if l!=0{k=k+z
l=l-z
goto p
}
f=y
d:if f==0{e=d
h=t
goto c
}
n= *_i32(a,uint32(b)+80)
A=1
if n==0{g=A
goto e
}
B=Fn37997(m,n)
a=m.M
if B==0{g=A
goto e
}
o=n
p=B-1
q:C=int32(*_i8(a,uint32(o)))
D=0
E=base.B2i32(D<=C)
if C<D{g=E
goto e
}
F=1
if p!=0{o=o+F
p=p-F
goto q
}
g=E
e:if g!=0{goto r
}
G=9367161
s:e=d
h=G
c: *_i32(a,uint32(b)+32)=e
*_i32(a,uint32(b)+44)=h
q= *_i32(a,uint32(b)+80)
if q!=0{goto t
}
H=9844351
u: *_i32(a,uint32(b)+36)=H
if q!=0{goto v
}
I=9844351
w: *_i32(a,uint32(b)+40)=I
Y=Fn24833(m,l0,l1,8605735,b+32)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *(*int32)(unsafe.Add(a,_consts[186]))
m.T0[aa].(func(*base.Module,int32))(m,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
i=Y
goto f
x:ac=int32(*_u8(a,uint32(l1)+116))
if ac&8!=0{goto y
}
K=9844351
z:ae= *_i32(a,uint32(j))
*_i32(a,uint32(b)+56)=K
*_i32(a,uint32(b)+52)=ae
*_i32(a,uint32(b)+48)=c
af=Fn24833(m,l0,l1,8606562,b+48)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
i=af
goto f
m:S=int32(*_u8(a,uint32(c)))
if S!=0{goto x
}
goto n
b:return 0
o:W= *_i32(a,uint32(b)+92)
e=W
h=9844351
goto c
r:G=9844351
goto s
t:H=9332731
goto u
v:I=q
goto w
y:ad=Fn37990(m,c,9243741)
a=m.M
if ad!=0{goto A
}
J=9367161
B:K=J
goto z
A:J=9844351
goto B
i:ah=int32(*_u8(a,uint32(c)))
if ah!=0{goto C
}
L=9238689
D:N=L
goto j
C:L=c
goto D
k:al= *_i32(a,uint32(P)+4)
if al<=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[184]))
if 0<am{goto l
}
goto a
goto a
}
func Fn25495(m*base.Module,l0 int32){a:=m.M
var c,d,G,H,h,I,J,l,K,n,L,N,O,P,Q,R int32
var S,T,U,o,V,p,q,r,W,s,X,t,f,Y,Z,u int32
var v,w,aa,b,ab,e,i,x,ac,ad,ae,af,j,ag,ah,ai int32
var aj,ak,g,y,z,al,am,an,A,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,B,aA,aB,aC,aD,aE,aF,aG,aH int32
var C,aI,D,k,E,F,aJ int64
c=l0+1332
d= *_i32(a,uint32(l0)+328)
G=int32(*_u8(a,uint32(d)+8))
switch G{case 0:goto k
case 1,5:goto l
default:n=d
}
m:Fn25462(m,n,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+328)
Fn25566(m,c,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l0)+328)=0
Fn25443(m,l0+332)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+364)=0
return
n:Fn37790(m,9214071,9125777,915,8874198)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:aC= *_i32(a,uint32(l0)+328)
Fn25462(m,aC,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l0)+328)
Fn25566(m,c,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+328)=0
Fn25443(m,l0+332)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l0)+364)=0
return
d: *_i32(a,uint32(b)+48)=0
av=int32(*_u8(a,uint32(b)+92))
aw=av&243
*_u8(a,uint32(b)+92)=uint8(aw)
ax=int32(*_u8(a,uint32(b)+94))
switch ax{case 0:goto b
case 1:goto o
default:}
Fn37790(m,9426600,9125777,911,8874198)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p:Fn37790(m,8783558,9125777,1854,9006307)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
q:goto b
r:as= *_i32(a,uint32(l0)+336)
at= *_i32(a,uint32(as))
*_i32(a,uint32(l0)+336)=at
return
k:Q=int32(*_u8(a,uint32(d)+69))
if Q!=0{goto s
}
o=0
*_u8(a,uint32(d)+70)=uint8(o)
C=int64(*_i32(a,uint32(d)+4))
V= *_i32(a,uint32(l0)+24)
if V==o{goto g
}
p= *_i32(a,uint32(l0)+4)
aI= *_i64(a,uint32(l0)+16)
D=aI^C
k=33
E=(int64(uint64(D)>>(uint(k)%64))^D)* -49064778989728563
F=(int64(uint64(E)>>(uint(k)%64))^E)* -4265267296055464877
q= *_i32(a,uint32(l0)+28)
r=base.I32_wrap_i64(int64(uint64(int64(uint64(F)>>(uint(k)%64))^F)>>(uint(base.I64_extend_i32_u(64-q))%64)))
W= *_i32(a,uint32(p+r<<2))
if W==0{goto g
}
s= -1
X= *_i32(a,uint32(l0))
t=1
f=r
t:aJ= *_i64(a,uint32(X+f<<3))
if C==aJ{goto u
}
u=1
v=t+u
w=(f+u)&int32(int64(s<<(uint(q)%32))^int64(s))
aa= *_i32(a,uint32(p+w<<2))
if uint32(v)<=uint32(aa){t=v
f=w
goto t
}
g:b=0
v:if b==0{goto q
}
ab=int32(*_u8(a,uint32(b)+92))
if ab&2!=0{goto w
}
e=b
x:if e==0{goto y
}
i= -530
x=int32(*_u8(a,uint32(l0)+1624))
if x&1!=0{g=i
goto e
}
ac= *_i32(a,uint32(l0)+492)
if ac==15{g=i
goto e
}
if x&2!=0{goto f
}
ad= *_i32(a,uint32(l0)+24)
ae= *_i32(a,uint32(l0)+1452)
if ad!=ae{goto c
}
af=int32(*_u8(a,uint32(l0)+1623))
j=int32(*_u8(a,uint32(l0)+1624))
if af|j&8!=0{goto h
}
ag= *_i32(a,uint32(l0)+56)
if ag==0{goto h
}
ah= *_i32(a,uint32(l0)+1548)
ai= *_i32(a,uint32(l0)+1432)
if uint32(ai)<uint32(ah){goto c
}
if j&4!=0{goto f
}
c:ak=int32(*_u8(a,uint32(e)+93))
g=ak<<30>>31& -512
e:y=g
z:if y==0{goto A
}
if e==0{goto b
}
goto d
l:H= *_i32(a,uint32(l0+332)+4)
h= *_i32(a,uint32(H))
if h==0{goto B
}
I= *_i32(a,uint32(h)+16)
J= *_i32(a,uint32(h)+12)
l=base.B2i32(I!=J)
C:if l!=0{goto r
}
K= *_i32(a,uint32(l0)+328)
n=K
goto m
B:l=0
goto C
a:return
s:Fn25462(m,d,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+328)
Fn25566(m,c,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+328)=0
Fn25443(m,l0+332)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0)+364)=0
return
u:Y= *_i32(a,uint32(l0)+8)
Z= *_i32(a,uint32(Y+f<<2))
b=Z
goto v
i:A=0
*_i32(a,uint32(l0)+328)=A
Fn25462(m,A,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0)+328)
Fn25566(m,c,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l0)+328)=0
Fn25443(m,l0+332)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l0)+364)=0
return
j:an= *_i32(a,uint32(b))
if an!=2{goto d
}
goto i
w:e=0
goto x
y:y= -510
goto z
f:aj=Fn25489(m,l0)
a=m.M
if aj==0{g=i
goto e
}
goto c
h:if j&12==0{goto c
}
goto f
A:if e==0{goto p
}
z= *_i32(a,uint32(b)+56)
if z==0{goto j
}
al=int32(*_u8(a,uint32(l0)+1623))
if(base.B2i32(al==0)^z)&1!=0{goto j
}
am= *_i32(a,uint32(b))
if 4294967294<=uint32(am-5){goto d
}
goto i
o:az=int32(*_u8(a,uint32(b)+96))
B=az&127
if 8<=uint32(B){goto n
}
Fn25467(m,l0+B<<5+72,b+4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=0
*_u8(a,uint32(b)+94)=uint8(aB)
goto b
}
func Fn27458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32){a:=m.M
var t,u,v,w,i,d,e,f,j,x,U,y,z,b,k,A int32
var V,l,B,C,D,E,F,G,n,W,X,o,g,h,H,p int32
var q,I,c,J,K,L,N,r,O,P,Q,R,S,Y int32
var Z,s,T,aa,ab int64
t=0
if l9|l10!=0{u=0
if u<l1{v=l1
}else{v=u
}
w=1
i=l8
d=t
e= -1
for{if d==v{S=e
break
}
f=int32(*_i16(a,uint32(i)))
j=f<<2
if l9!=0{Z=int64(*_u8(a,uint32(l9+f)))
s=Z
}else{s=32
}
x= *_i32(a,uint32(l0+j))
if l10!=0{U=int32(*_u8(a,uint32(l10+f)))
y=U
}else{y=32
}
z=0
b=x>>31
T=base.I64_extend_i32_s(x^b-b)
k=base.B2i32(f!=z)<<1
A=int32(*_i16(a,uint32(l6+k)))
if s*T<base.I64_extend_i32_s(A<<(uint(4-l11)%32)){C=e
D=z
E=0
}else{V=int32(*_i16(a,uint32(l2+k)))
aa=int64(*_i16(a,uint32(l3+k)))
l=base.I32_wrap_i64((base.I64_extend_i32_s((w<<(uint(l11)%32)>>(uint(w)%32)+V)>>(uint(l11)%32))+T)*(s*aa)>>(uint(base.I64_extend_i32_u(21-l11))%64))
if l!=0{B=d
}else{B=e
}
C=B
D=b^l-b
E=(A*y+16)>>5*l>>(uint(l11)%32)^b-b
}
*_i32(a,uint32(l4+j))=D
*_i32(a,uint32(l5+j))=E
i=i+2
d=d+1
e=C
continue
break
}
}else{F=0
if F<l1{G=l1
}else{G=F
}
n=1
W=int32(*_u16(a,uint32(l2)+2))
X=int32(*_u16(a,uint32(l2)))
o=l8
g=t
h= -1
for{if g==G{S=h
break
}
H=0
p=int32(*_u16(a,uint32(o)))
q=base.I32_extend16_s(p)<<2
I= *_i32(a,uint32(l0+q))
c=I>>31
J=I^c-c
K=base.B2i32(p!=H)<<1
L=int32(*_i16(a,uint32(l6+K)))
if J<<(uint(l11+n)%32)<L{P=h
Q=H
R=0
}else{ab=int64(*_i16(a,uint32(l3+K)))
if p!=0{N=W
}else{N=X
}
r=base.I32_wrap_i64(ab*(base.I64_extend_i32_s((n<<(uint(l11)%32)>>(uint(n)%32)+base.I32_extend16_s(N))>>(uint(l11)%32))+base.I64_extend_i32_s(J))>>(uint(base.I64_extend_i32_u(16-l11))%64))
if r!=0{O=g
}else{O=h
}
P=O
Q=c^r-c
R=L*r>>(uint(l11)%32)^c-c
}
*_i32(a,uint32(l4+q))=Q
*_i32(a,uint32(l5+q))=R
o=o+2
g=g+1
h=P
continue
break
}
}
Y=S+1
*_u16(a,uint32(l7))=uint16(Y)
return
}
func Fn29498(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,n,y,z,o,c,d,Y,p,f,A,B,C,Z,aa,ab int32
var D,q,e,E,r,F,G,g,ac,H,I,h,J,s,i,K int32
var L,N,O,j,k,ad,t,u,ae,P,Q,R,S,T,v,af int32
var U,ag,V,W,ah,X,ai,w,x,aj,l int32
var ak float32
_=ae
b= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(b+l3+256)))
y= *_i32(a,uint32(l0)+uint32(_consts[187]))
z= *_i32(a,uint32(l0)+uint32(_consts[188]))
if y<z{o=y
}else{o=z
}
c=base.B2i32(607<o)
d=int32(*_u8(a,uint32(l0)+uint32(_consts[189])))
Y= *_i32(a,uint32(l0)+uint32(_consts[190]))
p= *_i32(a,uint32(Y)+72)
switch p-8{case 0:f=base.B2i32(d==1)<<11|c<<10+28187024
default:f=0
case 2:f=base.B2i32(d==1)<<11|c<<10+28208528
case 4:f=base.B2i32(d==1)<<11|c<<10+28230032
}
A=n&254
B=base.B2i32(n!=6)
if A!=2{C=B
}else{C=0
}
Z= *_i32(a,uint32(l0)+uint32(_consts[191]))
if Z==0{q=C
}else{aa=int32(*_u8(a,uint32(l0)+uint32(_consts[192])))
if aa!=0{q=0
}else{ab=int32(*_u8(a,uint32(l0)+uint32(_consts[193])))
if ab!=0{D=0
}else{D=B
}
q=D
}
}
e= *_i32(a,uint32(l0)+uint32(_consts[194]))
E=0
if base.B2i32(q==E)&base.B2i32(A!=4)==E{if e==3{l=l2
}else{r= *_i32(a,uint32(f+l1<<2))
if l2<r{F=r
}else{F=l2
}
if e==2{G=F
}else{G=r
}
l=G
}
}else{g=base.B2i32(479<o)+c
ac= *_i32(a,uint32(l0)+uint32(_consts[195]))
if 2<=ac{H= *_i32(a,uint32(b)+uint32(_consts[196]))
if H<l1{I=H
}else{I=l1
}
h=I
}else{h=l1
}
if l2<h{J=h
}else{J=l2
}
if e==2{s=J
}else{s=h
}
i=base.B2i32(d==1)
K=0
switch p-8{case 0:L=i<<11|base.B2i32(1<uint32(g))<<10
j=L+28178832
k=L+28182928
default:j=K
k=K
case 2:N=i<<11|base.B2i32(1<uint32(g))<<10
j=N+28200336
k=N+28204432
case 4:O=i<<11|base.B2i32(1<uint32(g))<<10
j=O+28221840
k=O+28225936
}
ad= *_i32(a,uint32(b)+uint32(_consts[197]))
if d==1{R=2400
S=300
}else{t= *_i32(a,uint32(b)+uint32(_consts[198]))
u= *_i32(a,uint32(g<<2)+uint32(_consts[199]))
ae=base.B2i32(t<u)
if t<u{P=2875
}else{P=4994
}
if t<u{Q=562
}else{Q=100
}
R=P
S=Q
}
T=Fn29519(m,s,ad,S,R,j,k)
a=m.M
v=2
af= *_i32(a,uint32(p<<(uint(v)%32))+uint32(_consts[200]))
U= *_i32(a,uint32(af+i<<11+c<<10+s<<(uint(v)%32)))
ak= *_f32(a,uint32(b)+uint32(_consts[201]))
if e==v{ag=base.I32_div_s(T*15,int32(16))
V=ag
}else{V=T
}
W=U-base.I32_trunc_sat_f32_s(base.F32_mul(ak,base.F32_convert_i32_s(U-V)))
if n!=6{l=W
}else{if e&-2==2{ah= *_i32(a,uint32(b)+uint32(_consts[202]))
X=ah
}else{X=W
}
ai= *_i32(a,uint32(b+l3<<2+1008))
w=ai
x=X
for{if w<2{l=x
break
}
aj=base.I32_div_s(x+(l1+1),int32(2))
w=w-1
x=aj
continue
break
}
}
}
return l
}
func Fn29538(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var s,G,H,I,J,t,u,h,v,i,b,c,j,w,K,L int32
var x,o,y,z,A,p,N,O,P,B,d,e,k,l,n,C int32
var f,g,D int32
var q,E,r,F int64
s=0
G= *_i32(a,uint32(l2)+40)
*_i32(a,uint32(l1))=G
H= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(l1)+16)=H
I= *_i32(a,uint32(l2)+44)
*_i32(a,uint32(l1)+20)=I
J= *_i32(a,uint32(l2)+48)
*_i32(a,uint32(l1)+40)=J
t= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(l1)+36)=t
*_i32(a,uint32(l1)+56)=t
if s<l5{u=l5
}else{u=s
}
h= *_i32(a,uint32(l0)+4)
v=1
i= *_i32(a,uint32(l0))
b=l1
c=0
j=l0+24
for{if base.B2i32(c==u)==0{w= *_i32(a,uint32(j))
K= *_i32(a,uint32(l0)+4048)
L= *_i32(a,uint32(K))
x=int32(*_u8(a,uint32(L)))
if i&v==0{o=i
}else{if w==0{o=i
}else{o=i-base.B2i32(int32(1)<<(uint(x)%32)&131077!=0)
}
}
if c!=0{y=28
}else{y=24
}
if c!=0{z=20
}else{z=16
}
A= *_i32(a,uint32(j-4))
if h&v==0{p=h
}else{if A==0{p=h
}else{p=h-base.B2i32(int32(1)<<(uint(x)%32)&65539!=0)
}
}
N= *_i32(a,uint32(l2+y))
O= *_i32(a,uint32(l2+z))
P= *_i32(a,uint32(b+16))
B=2
d=o<<(uint(B)%32)>>(uint(w)%32)
e=p<<(uint(B)%32)>>(uint(A)%32)
if c!=0{k=l4
}else{k=l3
}
if k==0{f=e
g=d
}else{l= *_i32(a,uint32(k))
if l== -1{f=e
g=d
}else{n= *_i32(a,uint32(k)+4)
if n== -1{f=e
g=d
}else{C=16384
if base.B2i32(l==C)&base.B2i32(n==C)!=0{f=e
g=d
}else{q=base.I64_extend_i32_s(l<<3-131072)+base.I64_extend_i32_s(l)*base.I64_extend_i32_s(e)
if q<0{E=0-int64(uint64(128-q)>>8)
}else{E=int64(uint64(q+128)>>8)
}
r=base.I64_extend_i32_s(n<<3-131072)+base.I64_extend_i32_s(n)*base.I64_extend_i32_s(d)
if r<0{F=0-int64(uint64(128-r)>>8)
}else{F=int64(uint64(r+128)>>8)
}
f=base.I32_wrap_i64(E)>>6
g=base.I32_wrap_i64(F)>>6
}
}
}
}
D= *_i32(a,uint32(b))
*_i32(a,uint32(b+12))=N
*_i32(a,uint32(b+8))=O
*_i32(a,uint32(b+4))=D
*_i32(a,uint32(b))=D+g*P+f
b=b+20
c=c+1
j=j+1336
continue
}
break
break
}
return
}
func Fn29917(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var k,g,q,F,d,h,c,b,r,s,i,t,j,u,G,l int32
var e,f,H,I,v,J,K,w,L,x,N,O,y,n,P,z int32
var o,Q,R,S,T,p,U,A,B,C,V,W,X,Y,D,E int32
k=0
g=1
q=l1<<(uint(g)%32)
F= *(*int32)(unsafe.Add(a,_consts[203]))
d= *(*int32)(unsafe.Add(a,_consts[204]))
h= *(*int32)(unsafe.Add(a,_consts[205]))
c= *(*int32)(unsafe.Add(a,_consts[206]))
b=l0
r=l3+g
for{s=b+(k-q)
i=int32(*_u8(a,uint32(s)))
t=b+l1
j=int32(*_u8(a,uint32(t)))
u=i-j
G=int32(*_u8(a,uint32(c+u)))
l=b+(k-l1)
e=int32(*_u8(a,uint32(l)))
f=int32(*_u8(a,uint32(b)))
H=int32(*_u8(a,uint32(c+(e-f))))
if l4<<(uint(g)%32)|g<G+H<<2{}else{I=int32(*_u8(a,uint32(b+(k-l1<<2))))
v=int32(*_u8(a,uint32(b+l1*-3)))
J=int32(*_u8(a,uint32(c+(I-v))))
if l5<J{}else{K=int32(*_u8(a,uint32(c+(v-i))))
if uint32(l5)<uint32(K){}else{w=int32(*_u8(a,uint32(c+(i-e))))
if uint32(l5)<uint32(w){}else{L=int32(*_u8(a,uint32(b+l1*3)))
x=int32(*_u8(a,uint32(b+q)))
N=int32(*_u8(a,uint32(c+(L-x))))
if uint32(l5)<uint32(N){}else{O=int32(*_u8(a,uint32(c+(x-j))))
if uint32(l5)<uint32(O){}else{y=int32(*_u8(a,uint32(c+(j-f))))
if uint32(l5)<uint32(y){}else{n=(f-e)*3
if base.B2i32(w<=l6)&base.B2i32(uint32(y)<=uint32(l6))==0{P=int32(*_i8(a,uint32(u+F)))
z=n+P
o=3
Q=int32(*_i8(a,uint32(h+(z+4)>>(uint(o)%32))))
R=int32(*_i8(a,uint32(h+(z+o)>>(uint(o)%32))))
S=int32(*_u8(a,uint32(R+(d+e))))
*_u8(a,uint32(l))=uint8(S)
T=int32(*_u8(a,uint32(d+(f-Q))))
*_u8(a,uint32(b))=uint8(T)
}else{p=3
U=int32(*_i8(a,uint32(h+(n+p)>>(uint(p)%32))))
A=int32(*_i8(a,uint32(h+(n+4)>>(uint(p)%32))))
B=1
C=(A+B)>>(uint(B)%32)
V=int32(*_u8(a,uint32(d+C+i)))
*_u8(a,uint32(s))=uint8(V)
W=int32(*_u8(a,uint32(U+(d+e))))
*_u8(a,uint32(l))=uint8(W)
X=int32(*_u8(a,uint32(d+(f-A))))
*_u8(a,uint32(b))=uint8(X)
Y=int32(*_u8(a,uint32(d+(j-C))))
*_u8(a,uint32(t))=uint8(Y)
}
}
}
}
}
}
}
}
D=1
E=r-D
if uint32(D)<uint32(E){b=b+l2
r=E
continue
}
break
break
}
return
}
func Fn30044(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,b,f,n,e,d,c,o,p,q,w,x,y,z,A,B int32
var C,g,r,i,h,D,E,F,G,H,I,J,K,j,L,N int32
var O,P,Q,R,S,k,T,U,V,W,X,Y,Z,l,aa,ab int32
var ac,ad,ae,af,ag,s,t,u int32
v=m.G0
b=v-32
m.G0=b
f= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l0)+40)
e= *_i32(a,uint32(n-4))
d= *_i32(a,uint32(n))
c=1
*_i32(a,uint32(l0)+124)=int32(uint32(d)>>24)&c
o=23
*_i32(a,uint32(l0)+120)=int32(uint32(d)>>(uint(o)%32))&c
*_i32(a,uint32(l0)+116)=int32(uint32(d)>>22)&c
p=19
*_i32(a,uint32(l0)+112)=int32(uint32(d)>>(uint(p)%32))&c
*_i32(a,uint32(l0)+108)=int32(uint32(d)>>18)&c
q=15
*_i32(a,uint32(l0)+104)=int32(uint32(d)>>(uint(q)%32))&c
*_i32(a,uint32(l0)+100)=int32(uint32(d)>>14)&c
*_i32(a,uint32(l0)+96)=int32(uint32(d)>>13)&c
*_i32(a,uint32(l0)+92)=int32(uint32(d)>>12)&c
*_i32(a,uint32(l0)+156)=int32(uint32(e)>>(uint(o)%32))&c
*_i32(a,uint32(l0)+152)=int32(uint32(e)>>21)&c
*_i32(a,uint32(l0)+148)=int32(uint32(e)>>(uint(p)%32))&c
*_i32(a,uint32(l0)+144)=int32(uint32(e)>>17)&c
*_i32(a,uint32(l0)+140)=int32(uint32(e)>>(uint(q)%32))&c
*_i32(a,uint32(l0)+136)=int32(uint32(e)>>11)&c
*_i32(a,uint32(l0)+132)=int32(uint32(e)>>7)&c
*_i32(a,uint32(l0)+128)=int32(uint32(e)>>3)&c
*_i32(a,uint32(b)+28)=f+21948
*_i32(a,uint32(b)+24)=f+5532
*_i32(a,uint32(b)+20)=f+3684
*_i32(a,uint32(b)+16)=1
*_i32(a,uint32(b)+4)=0
w= *(*int32)(unsafe.Add(a,_consts[207]))
m.T0[w].(func(*base.Module,int32,int32))(m,l1+40,b+4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+160)
z= *_i32(a,uint32(l0)+124)
A= *(*int32)(unsafe.Add(a,_consts[208]))
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,y+z,b+4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+28)=f+21756
*_i32(a,uint32(b)+24)=f+4476
*_i32(a,uint32(b)+20)=f+3420
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+4)=1
g=l1+168
r=B
i=0
b:h=i+(l0+128)
D= *_i32(a,uint32(h))
E= *_i32(a,uint32(l0)+92)
F= *(*int32)(unsafe.Add(a,_consts[207]))
m.T0[F].(func(*base.Module,int32,int32))(m,g-96,b+4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[208]))
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,D+E,b+4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+8)
j=int32(uint32(K^-1)>>31)
*_i32(a,uint32(h))=j
*_i32(a,uint32(l0)+92)=j
L= *_i32(a,uint32(l0)+96)
N= *(*int32)(unsafe.Add(a,_consts[207]))
m.T0[N].(func(*base.Module,int32,int32))(m,g+-64,b+4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[208]))
Q=m.T0[P].(func(*base.Module,int32,int32)int32)(m,j+L,b+4)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+8)
k=int32(uint32(S^-1)>>31)
*_i32(a,uint32(h))=k
*_i32(a,uint32(l0)+96)=k
T= *_i32(a,uint32(l0)+100)
U= *(*int32)(unsafe.Add(a,_consts[207]))
m.T0[U].(func(*base.Module,int32,int32))(m,g-32,b+4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[208]))
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,k+T,b+4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+8)
l=int32(uint32(Z^-1)>>31)
*_i32(a,uint32(h))=l
*_i32(a,uint32(l0)+100)=l
aa= *_i32(a,uint32(l0)+104)
ab= *(*int32)(unsafe.Add(a,_consts[207]))
m.T0[ab].(func(*base.Module,int32,int32))(m,g,b+4)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[208]))
ae=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,l+aa,b+4)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+8)
s=int32(uint32(ag^-1)>>31)
*_i32(a,uint32(h))=s
*_i32(a,uint32(l0)+104)=s
t=ae+(X+(Q+(r+I)))
u=i+4
if u!=16{g=g+128
r=t
i=u
goto b
}
m.G0=b+32
return t
a:return 0
}
func Fn30055(m*base.Module,l0 int32){a:=m.M
var v,ad,ae,w,b,af,i,j,k,x,ag,l,y,g,n,ah int32
var ai,z,aj,A,o,B,p,C,D,ak,d,E,e,F,G,H int32
var I,J,c,K,q,r,L,N,O,P,Q,R,S,s,f,T int32
var U,h,V,W,X,Y,Z,al,t,u,aa,ab,ac int32
v= *_i32(a,uint32(l0)+24)
ad= *_i32(a,uint32(v))
ae= *_i32(a,uint32(ad)+64)
if ae==0{}else{w=16
b= *_i32(a,uint32(v)+4)
af= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(l0)+4)
j=af-i<<4
if w<=j{k=w
}else{k=j
}
x=16
ag= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(l0))
y=ag-l<<4
if x<=y{g=x
}else{g=y
}
n= *_i32(a,uint32(l0)+12)
ah= *_i32(a,uint32(b)+24)
ai= *_i32(a,uint32(b)+20)
z= *_i32(a,uint32(b)+32)
if 0<j{aj= *_i32(a,uint32(b)+16)
A= *_i32(a,uint32(b)+28)
o=aj+(A*i+l)<<4
B=k+1
p=n
for{if g!=0{base.MemoryCopy(m,o,p,g)
}else{}
C=1
D=B-C
if uint32(C)<uint32(D){o=o+A
B=D
p=p+32
continue
}
break
break
}
ak= *_i32(a,uint32(b)+32)
d=ak
}else{d=z
}
E=1
e=(k+E)>>(uint(E)%32)
if e<=0{}else{F=n+16
G=3
H=(i*z+l)<<(uint(G)%32)
I=ai+H
J=1
c=(g+J)>>(uint(J)%32)
K=e&G
if K==0{Q=I
R=F
S=e
}else{q=I
r=F
L=K
for{if c!=0{base.MemoryCopy(m,q,r,c)
}else{}
N=r+32
O=q+d
P=L-1
if P!=0{q=O
r=N
L=P
continue
}
break
break
}
Q=O
R=N
S=e& -4
}
if 4<=uint32(e){s=Q
f=R
T=S+4
for{U=0
h=base.B2i32(c==U)
if h==U{base.MemoryCopy(m,s,f,c)
}else{}
V=s+d
if h==0{base.MemoryCopy(m,V,f+32,c)
}else{}
W=V+d
if h==0{base.MemoryCopy(m,W,f- -64,c)
}else{}
X=W+d
if h==0{base.MemoryCopy(m,X,f+96,c)
}else{}
Y=4
Z=T-Y
if Y<Z{s=X+d
f=f+128
T=Z
continue
}
break
break
}
}else{}
al= *_i32(a,uint32(b)+32)
t=H+ah
u=n+24
aa=e+1
for{if c!=0{base.MemoryCopy(m,t,u,c)
}else{}
ab=1
ac=aa-ab
if uint32(ab)<uint32(ac){t=t+al
u=u+32
aa=ac
continue
}
break
break
}
}
}
return
}
func Fn30546(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var u,j,ag,v,ah,w,ai,x,aj,y,z,b,d,A,B,C int32
var D,E,F,e,f,g,k,l,G,H,n,ak,h,I,al,J int32
var o,am,an,K,ao,ap,L,N,c,aq,ar,O,as,p,q,r int32
var at,i,P,au,Q,av,aw,ax,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,s,ay,ac,ad,az,aA,ae,aB,t,aC,af,aD,aE int32
var aF,aG,aH int32
u=2
j=l2<<(uint(u)%32)
ag= *_i32(a,uint32(l1)+8)
v= *_i32(a,uint32(j+ag))
ah= *_i32(a,uint32(l1)+4)
w= *_i32(a,uint32(ah+j))
ai= *_i32(a,uint32(l1))
x= *_i32(a,uint32(ai+j))
aj= *_i32(a,uint32(l0)+140)
y= *_i32(a,uint32(aj&3<<(uint(u)%32))+uint32(_consts[209]))
z= *_i32(a,uint32(l3))
b= *_i32(a,uint32(l0)+324)
d= *_i32(a,uint32(l0)+452)
A= *_i32(a,uint32(d)+52)
B= *_i32(a,uint32(d)+48)
C= *_i32(a,uint32(d)+44)
D= *_i32(a,uint32(d)+40)
E= *_i32(a,uint32(l0)+112)
F=int32(uint32(E)>>1)
if F!=0{e=x
f=y
g=z
k=v
l=w
G=F
for{H=255
n=f&H
ak=int32(*_u8(a,uint32(l)))
h=2
I=ak<<(uint(h)%32)
al= *_i32(a,uint32(C+I))
J=b+al
o=int32(*_u8(a,uint32(e)))
am=int32(*_u8(a,uint32(n+(J+o))))
an=int32(*_u8(a,uint32(k)))
K=an<<(uint(h)%32)
ao= *_i32(a,uint32(B+K))
ap= *_i32(a,uint32(I+A))
L=16
N=b+(ao+ap)>>(uint(L)%32)
c=1
aq=int32(*_u8(a,uint32(N+o+int32(uint32(n)>>(uint(c)%32)))))
ar= *_i32(a,uint32(K+D))
O=b+ar
as=int32(*_u8(a,uint32(O+o+n)))
p=int32(*_u8(a,uint32(e+c)))
q=8
r=int32(uint32(f)>>(uint(q)%32))&H
at=int32(*_u8(a,uint32(N+p+int32(uint32(r)>>(uint(c)%32)))))
i=3
P=2016
au=int32(*_u8(a,uint32(p+O+r)))
Q=63488
av=int32(*_u8(a,uint32(p+J+r)))
aw=at<<(uint(i)%32)&P|au<<(uint(q)%32)&Q|int32(uint32(av)>>(uint(i)%32))
*_u16(a,uint32(g+h))=uint16(aw)
ax=aq<<(uint(i)%32)&P|as<<(uint(q)%32)&Q|int32(uint32(am)>>(uint(i)%32))
*_u16(a,uint32(g))=uint16(ax)
R=e+h
S=g+4
T=base.I32_rotl(f,L)
U=k+c
V=l+c
W=G-c
if W!=0{e=R
f=T
g=S
k=U
l=V
G=W
continue
}
break
break
}
X=R
Y=T
Z=S
aa=U
ab=V
}else{X=x
Y=y
Z=z
aa=v
ab=w
}
if E&1!=0{s=int32(*_u8(a,uint32(X)))
ay=int32(*_u8(a,uint32(aa)))
ac=2
ad=ay<<(uint(ac)%32)
az= *_i32(a,uint32(B+ad))
aA=int32(*_u8(a,uint32(ab)))
ae=aA<<(uint(ac)%32)
aB= *_i32(a,uint32(A+ae))
t=Y&255
aC=int32(*_u8(a,uint32(s+(b+(az+aB)>>16)+int32(uint32(t)>>1))))
af=3
aD= *_i32(a,uint32(ad+D))
aE=int32(*_u8(a,uint32(b+aD+s+t)))
aF= *_i32(a,uint32(ae+C))
aG=int32(*_u8(a,uint32(b+aF+s+t)))
aH=aC<<(uint(af)%32)&2016|aE<<8&63488|int32(uint32(aG)>>(uint(af)%32))
*_u16(a,uint32(Z))=uint16(aH)
}else{}
return
}
func Fn30600(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,l,w,g,x,n,o,y,h,i,z,ad,A,p,ae,af int32
var B,C,ag,D,E,q,j,F,b,d,G,ah,ai,H,I,aj int32
var J,ak,r,al,am,an,s,K,L,t,e,f,N,O,u,ao int32
var c,P,ap,Q,R,S,aq,k,ar,as,T,at,au,U,av,aw int32
var ax,V,W,X,Y,Z,ay,aa,ab,az,ac int32
v=0
l= *_i32(a,uint32(l0)+312)
if l<=v{}else{w= *_i32(a,uint32(l3))
g= *_i32(a,uint32(l1)+40)
x=g-2
if x==0{n=l2
o=w
y=l
for{h= *_i32(a,uint32(o))
i= *_i32(a,uint32(n))
z=int32(*_i16(a,uint32(i)))
*_u16(a,uint32(h))=uint16(z)
ad=int32(*_i16(a,uint32(i)+2))
A=3
p=2
ae=int32(uint32(ad+z*A+p)>>(uint(p)%32))
*_u16(a,uint32(h)+2)=uint16(ae)
af=int32(*_i16(a,uint32(i)))
B=int32(*_i16(a,uint32(i)+2))
*_u16(a,uint32(h)+6)=uint16(B)
C=1
ag=int32(uint32(af+B*A+C)>>(uint(p)%32))
*_u16(a,uint32(h)+4)=uint16(ag)
D=4
E=y-C
if E!=0{n=n+D
o=o+D
y=E
continue
}
break
break
}
}else{q=v
for{j=2
F=q<<(uint(j)%32)
b= *_i32(a,uint32(w+F))
d= *_i32(a,uint32(F+l2))
G=int32(*_i16(a,uint32(d)))
*_u16(a,uint32(b))=uint16(G)
ah=int32(*_i16(a,uint32(d)+2))
ai=int32(uint32(ah+G*3+j)>>(uint(j)%32))
*_u16(a,uint32(b)+2)=uint16(ai)
H=b+4
I=d+j
if g&1==0{s=H
K=b
L=x
t=I
}else{aj=int32(*_i16(a,uint32(d)+2))
J=aj*3
ak=int32(*_i16(a,uint32(d)))
r=2
al=int32(uint32(J+ak+1)>>(uint(r)%32))
*_u16(a,uint32(b)+4)=uint16(al)
am=int32(*_i16(a,uint32(d)+4))
an=int32(uint32(J+am+r)>>(uint(r)%32))
*_u16(a,uint32(b)+6)=uint16(an)
s=b+8
K=H
L=g-3
t=d+4
}
if g!=3{e=t-2
f=s-8
N=K
O=L
for{u=f+8
ao=int32(*_i16(a,uint32(e)))
c=2
P=e+c
ap=int32(*_i16(a,uint32(P)))
Q=3
R=ap*Q
S=1
aq=int32(uint32(ao+R+S)>>(uint(c)%32))
*_u16(a,uint32(u))=uint16(aq)
k=e+4
ar=int32(*_i16(a,uint32(k)))
as=int32(uint32(R+ar+c)>>(uint(c)%32))
*_u16(a,uint32(N)+6)=uint16(as)
T=f+12
at=int32(*_i16(a,uint32(P)))
au=int32(*_i16(a,uint32(k)))
U=au*Q
av=int32(uint32(at+U+S)>>(uint(c)%32))
*_u16(a,uint32(T))=uint16(av)
aw=int32(*_i16(a,uint32(e+6)))
ax=int32(uint32(U+aw+c)>>(uint(c)%32))
*_u16(a,uint32(f+14))=uint16(ax)
V=O-c
if V!=0{e=k
f=u
N=T
O=V
continue
}
break
break
}
W=e+6
X=f+16
Y=k
Z=u
}else{W=t
X=s
Y=I
Z=b
}
ay=int32(*_i16(a,uint32(Y)))
aa=int32(*_i16(a,uint32(W)))
ab=1
az=int32(uint32(ay+aa*3+ab)>>2)
*_u16(a,uint32(X))=uint16(az)
*_u16(a,uint32(Z)+10)=uint16(aa)
ac=q+ab
if ac!=l{q=ac
continue
}
break
break
}
}
}
return
}
func Fn30607(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,l,w,g,x,n,o,y,h,i,z,ad,A,p,ae,af int32
var B,C,ag,D,E,q,j,F,b,d,G,ah,ai,H,I,aj int32
var J,ak,r,al,am,an,s,K,L,t,e,f,N,O,u,ao int32
var c,P,ap,Q,R,S,aq,k,ar,as,T,at,au,U,av,aw int32
var ax,V,W,X,Y,Z,ay,aa,ab,az,ac int32
v=0
l= *_i32(a,uint32(l0)+312)
if l<=v{}else{w= *_i32(a,uint32(l3))
g= *_i32(a,uint32(l1)+40)
x=g-2
if x==0{n=l2
o=w
y=l
for{h= *_i32(a,uint32(o))
i= *_i32(a,uint32(n))
z=int32(*_u16(a,uint32(i)))
*_u16(a,uint32(h))=uint16(z)
ad=int32(*_u16(a,uint32(i)+2))
A=3
p=2
ae=int32(uint32(ad+z*A+p)>>(uint(p)%32))
*_u16(a,uint32(h)+2)=uint16(ae)
af=int32(*_u16(a,uint32(i)))
B=int32(*_u16(a,uint32(i)+2))
*_u16(a,uint32(h)+6)=uint16(B)
C=1
ag=int32(uint32(af+B*A+C)>>(uint(p)%32))
*_u16(a,uint32(h)+4)=uint16(ag)
D=4
E=y-C
if E!=0{n=n+D
o=o+D
y=E
continue
}
break
break
}
}else{q=v
for{j=2
F=q<<(uint(j)%32)
b= *_i32(a,uint32(w+F))
d= *_i32(a,uint32(F+l2))
G=int32(*_u16(a,uint32(d)))
*_u16(a,uint32(b))=uint16(G)
ah=int32(*_u16(a,uint32(d)+2))
ai=int32(uint32(ah+G*3+j)>>(uint(j)%32))
*_u16(a,uint32(b)+2)=uint16(ai)
H=b+4
I=d+j
if g&1==0{s=H
K=b
L=x
t=I
}else{aj=int32(*_u16(a,uint32(d)+2))
J=aj*3
ak=int32(*_u16(a,uint32(d)))
r=2
al=int32(uint32(J+ak+1)>>(uint(r)%32))
*_u16(a,uint32(b)+4)=uint16(al)
am=int32(*_u16(a,uint32(d)+4))
an=int32(uint32(J+am+r)>>(uint(r)%32))
*_u16(a,uint32(b)+6)=uint16(an)
s=b+8
K=H
L=g-3
t=d+4
}
if g!=3{e=t-2
f=s-8
N=K
O=L
for{u=f+8
ao=int32(*_u16(a,uint32(e)))
c=2
P=e+c
ap=int32(*_u16(a,uint32(P)))
Q=3
R=ap*Q
S=1
aq=int32(uint32(ao+R+S)>>(uint(c)%32))
*_u16(a,uint32(u))=uint16(aq)
k=e+4
ar=int32(*_u16(a,uint32(k)))
as=int32(uint32(R+ar+c)>>(uint(c)%32))
*_u16(a,uint32(N)+6)=uint16(as)
T=f+12
at=int32(*_u16(a,uint32(P)))
au=int32(*_u16(a,uint32(k)))
U=au*Q
av=int32(uint32(at+U+S)>>(uint(c)%32))
*_u16(a,uint32(T))=uint16(av)
aw=int32(*_u16(a,uint32(e+6)))
ax=int32(uint32(U+aw+c)>>(uint(c)%32))
*_u16(a,uint32(f+14))=uint16(ax)
V=O-c
if V!=0{e=k
f=u
N=T
O=V
continue
}
break
break
}
W=e+6
X=f+16
Y=k
Z=u
}else{W=t
X=s
Y=I
Z=b
}
ay=int32(*_u16(a,uint32(Y)))
aa=int32(*_u16(a,uint32(W)))
ab=1
az=int32(uint32(ay+aa*3+ab)>>2)
*_u16(a,uint32(X))=uint16(az)
*_u16(a,uint32(Z)+10)=uint16(aa)
ac=q+ab
if ac!=l{q=ac
continue
}
break
break
}
}
}
return
}
func Fn30964(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var J,p,q,ao,d,K,r,e,L,j,f,b,s,t,u,ap int32
var v,N,O,w,x,P,g,y,Q,R,S,T,k,U,z,A int32
var aq,V,W,B,X,Y,l,h,c,C,D,E,ar,F,Z,aa int32
var G,H,ab,i,I,ac,ad int32
var ae,n,af,ag,as,ah,ai,aj,o,ak,al,at,am,an int64
_,_=ao,aq
if uint32(l1)<uint32(l0){}else{J=3
p= *_i32(a,uint32(l4+l2<<(uint(J)%32)))
q= *_i32(a,uint32(l4+l3<<(uint(J)%32)))
ao=base.B2i32(q<p)
if q<p{d=l2
}else{d=l3
}
K=d<<3
r= *_i32(a,uint32(l5+K))
if q<p{e=l3
}else{e=l2
}
L=e<<3
j= *_i32(a,uint32(l5+L))
f= *_i32(a,uint32(l4+K))
b= *_i32(a,uint32(L+l4))
if base.B2i32(f==b)&base.B2i32(r!=j)==0{if b!=f{s=r-j
t=f-b
u=0
ae=base.I64_extend_i32_s(t)
ap=base.B2i32(t<u)
if t<u{n=0-ae
}else{n=ae
}
if n==0{v=2147483647
}else{af=base.I64_extend_i32_s(s)
if s<0{ag=0-af
}else{ag=af
}
as=base.I64_div_u_s(ag<<16+int64(uint64(n)>>1),n)
v=base.I32_wrap_i64(as)
}
if base.B2i32(s<0)^ap!=0{N=u-v
}else{N=v
}
ah=base.I64_extend_i32_s(N)
}else{ah=0
}
O=l0<<3
w=O+l5
x=l4+O
P=l1-l0+1
for{g= *_i32(a,uint32(x))
if g<=b{y=g+(j-b)
}else{if f<=g{y=g+(r-f)
}else{ai=ah*base.I64_extend_i32_s(g-b)
y=j+base.I32_wrap_i64(int64(uint64(ai+ai>>63+32768)>>16))
}
}
*_i32(a,uint32(w))=y
Q=8
R=P-1
if R!=0{w=w+Q
x=x+Q
P=R
continue
}
break
break
}
}else{}
S=4
T=l5+S
k=l4+S
U=3
z= *_i32(a,uint32(k+e<<(uint(U)%32)))
A= *_i32(a,uint32(k+d<<(uint(U)%32)))
aq=base.B2i32(A<z)
if A<z{V=e
}else{V=d
}
W=V<<3
B= *_i32(a,uint32(T+W))
if A<z{X=d
}else{X=e
}
Y=X<<3
l= *_i32(a,uint32(T+Y))
h= *_i32(a,uint32(k+W))
c= *_i32(a,uint32(k+Y))
if base.B2i32(h==c)&base.B2i32(B!=l)!=0{}else{if c!=h{C=B-l
D=h-c
E=0
aj=base.I64_extend_i32_s(D)
ar=base.B2i32(D<E)
if D<E{o=0-aj
}else{o=aj
}
if o==0{F=2147483647
}else{ak=base.I64_extend_i32_s(C)
if C<0{al=0-ak
}else{al=ak
}
at=base.I64_div_u_s(al<<16+int64(uint64(o)>>1),o)
F=base.I32_wrap_i64(at)
}
if base.B2i32(C<0)^ar!=0{Z=E-F
}else{Z=F
}
am=base.I64_extend_i32_s(Z)
}else{am=0
}
aa=l0<<3|4
G=aa+l5
H=l4+aa
ab=l1-l0+1
for{i= *_i32(a,uint32(H))
if i<=c{I=i+(l-c)
}else{if h<=i{I=i+(B-h)
}else{an=am*base.I64_extend_i32_s(i-c)
I=l+base.I32_wrap_i64(int64(uint64(an+an>>63+32768)>>16))
}
}
*_i32(a,uint32(G))=I
ac=8
ad=ab-1
if ad!=0{G=G+ac
H=H+ac
ab=ad
continue
}
break
break
}
}
}
return
}
func Fn31094(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var H,b,I,J,K,L,N,O,P,Q,c,s,j,f,R,S int32
var T,U,t,V,u,k,W,d,X,Y,v,Z,g,w,x,y int32
var h,l,n,z,A,B,o,C,D,aa,E,F,G,e,ab,p int32
var ac,ad,ae,af,q,ag,ah,ai,r int32
var i int64
H=m.G0
b=H-16
m.G0=b
*_i32(a,uint32(l0))=l1
I= *_i32(a,uint32(l1)+28)
i=0
*_i64(a,uint32(l0)+28)=i
*_i64(a,uint32(l0)+20)=i
*_i64(a,uint32(l0)+12)=i
*_i64(a,uint32(l0)+4)=i
J= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+4)=J
if l3!=0{goto f
}
O=Fn30802(m,l1,b+12)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+12)
if Q!=0{goto b
}
c=O
s=3
g: *_i32(a,uint32(l0)+8)=s
j=0
if c==j{r=j
goto d
}
f=Fn30827(m,l1,b+12)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+12)
if S!=0{goto b
}
if uint32((f-5)&255)<252{goto e
}
*_u8(a,uint32(l0)+16)=uint8(f)
*_i32(a,uint32(l0)+12)=c
T= *_i32(a,uint32(l0)+8)
U= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+20)=T+(U+(c+1)*f)
t=Fn30804(m,l1,c*f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+12)=t
if t!=0{goto b
}
u=12
k=0
W=m.G0
d=W-16
m.G0=d
X= *_i32(a,uint32(l0))
Y=int32(*_u8(a,uint32(l0)+16))
v=Fn30801(m,X,d+u,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if v!=0{e=k
goto c
}
g=int32(*_u8(a,uint32(l0)+16))
if g==0{e=k
goto c
}
w=g&3
x=0
if 4<=uint32(g){goto h
}
A=x
B=k
i:o=d+12+A
C=B
D=w
j:aa=int32(*_u8(a,uint32(o)))
E=aa|C<<8
F=1
G=D-F
if G!=0{o=o+F
C=E
D=G
goto j
}
e=E
c: *_i32(a,uint32(b+u))=v
m.G0=d+16
ab= *_i32(a,uint32(b)+12)
if ab!=0{goto b
}
if e==0{goto e
}
p=e-1
*_i32(a,uint32(l0)+24)=p
if l2!=0{goto k
}
ae=Fn30804(m,l1,p)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
q=ae
l: *_i32(a,uint32(b)+12)=q
if q!=0{goto b
}
r=j
d:m.G0=b+16
return r
b:ag= *_i32(a,uint32(l0)+28)
Fn30730(m,I,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
ai= *_i32(a,uint32(b)+12)
r=ai
goto d
f:K=Fn30806(m,l1,b+12)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+12)
if N!=0{goto b
}
c=K
s=5
goto g
a:return 0
e: *_i32(a,uint32(b)+12)=8
goto b
h:y=x
m:h=y+4
if g&252!=h{y=h
goto m
}
l=8
n= *_i32(a,uint32(h+d+l))
z=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(l)%32))^base.I32_rotr(n,l)
if w==0{e=z
goto c
}
A=h
B=z
goto i
k:ac=Fn30818(m,l1,p,l0+32)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
q=ac
goto l
}
func Fn31253(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,ai,y,f,aj,ak,al,z,j,g,A,k,B,d,C,D int32
var am,an,l,ao,ap,n,E,F,G,H,o,I,J,aq,K,L int32
var N,O,h,P,ar,as,Q,at,au,i,e,p,R,av,aw,ax int32
var S,q,T,r,s,t,U,V,W,X,Y,Z,u,aa,b,c int32
var ab,ac,v,ad,ae,w,af,ag,ah int32
x=0
ai=m.G0
y=16
f=ai-y
m.G0=f
aj=int32(*_u8(a,uint32(l1)+1))
ak=int32(*_u8(a,uint32(l1)))
al=int32(*_u8(a,uint32(l1)+2))
z=aj<<(uint(y)%32)|ak<<24|al<<8
j=int32(*_u8(a,uint32(l1)+3))
g=z|j
if g!=0{goto a
}
h=1
b:P= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(f)+12)=0
if uint32(h)<=uint32(P){goto c
}
*_i32(a,uint32(l0)+44)=l2
as= *_i32(a,uint32(l0)+40)
Q=Fn30786(m,l2,4,P,h,as,f+12)
a=m.M
at=m.ExcPending
if at!=0{goto d
}
*_i32(a,uint32(l0)+40)=Q
au= *_i32(a,uint32(f)+12)
if au!=0{goto e
}
*_i32(a,uint32(l0)+36)=h
i=Q
f:if g!=0{goto g
}
ag=i
h: *_i32(a,uint32(ag))=0
ah=i
i:m.G0=f+16
return ah
a:A=3
k=j&A
B=l1+7
if uint32(A)<=uint32(j|z-1){goto j
}
G=B
H=x
k:o=G
I=H
J=k
l:aq=int32(*_u8(a,uint32(o)))
K=1
L=I+aq+K
N=J-K
if N!=0{o=o+4
I=L
J=N
goto l
}
O=L
m:h=O+1
goto b
j:d=B
C=x
D=g-k
n:am=int32(*_u8(a,uint32(d+12)))
an=int32(*_u8(a,uint32(d+8)))
l=4
ao=int32(*_u8(a,uint32(d+l)))
ap=int32(*_u8(a,uint32(d)))
n=am+(an+(ao+(C+ap)))+l
E=d+16
F=D-l
if F!=0{d=E
C=n
D=F
goto n
}
if k==0{O=n
goto m
}
G=E
H=n
goto k
e:ah=0
goto i
c:ar= *_i32(a,uint32(l0)+40)
i=ar
goto f
d:return 0
g:e=l1
p=i
R=g
o:av=int32(*_u8(a,uint32(e)+6))
aw=int32(*_u8(a,uint32(e)+5))
ax=int32(*_u8(a,uint32(e)+4))
S=av|(aw<<8|ax<<16)
q=int32(*_u8(a,uint32(e)+7))
T=q+1
r=T&7
if r!=0{goto p
}
Z=S
u=p
aa=T
q:if 7<=uint32(q){goto r
}
w=u
s:af=R-1
if af!=0{e=e+4
p=w
R=af
goto o
}
ag=w
goto h
p:s=S
t=p
U=r
t: *_i32(a,uint32(t))=s
V=t+4
W=1
X=s+W
Y=U-W
if Y!=0{s=X
t=V
U=Y
goto t
}
Z=X
u=V
aa=q-r+1
goto q
r:b=Z
c=u
ab=aa
u: *_i32(a,uint32(c))=b
*_i32(a,uint32(c+28))=b+7
*_i32(a,uint32(c+24))=b+6
*_i32(a,uint32(c+20))=b+5
ac=4
*_i32(a,uint32(c+16))=b+ac
*_i32(a,uint32(c+12))=b+3
v=8
*_i32(a,uint32(c+v))=b+2
*_i32(a,uint32(c+ac))=b+1
ad=c+32
ae=ab-v
if ae!=0{b=b+v
c=ad
ab=ae
goto u
}
w=ad
goto s
}
func Fn31899(m*base.Module,l0 int32,l1 int32){a:=m.M
var ab,c,v,d,w,x,y,z,A,ac,B,g,l,ad,C,h int32
var D,n,ae,af,ag,E,F,G,H,I,ah,J,i,o,ai,K int32
var j,L,aj,ak,b,N,al,O,am,e,an,P,Q,R,S,T int32
var ao,U,k,p,ap,V,f,aq,ar,W,as,at,q,au,av,X int32
var aw,ax,r,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,s,aJ int32
var aK,aL,t,aM,aN,aO,Y,Z,aP,aa,u,aQ,aR,aS,aT int32
_,_=az,aC
ab=m.G0
c=ab-16
m.G0=c
if l0==l1{goto b
}
v= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=v
if 0<v{goto b
}
d= *_i32(a,uint32(l0)+4)
if d!=0{goto i
}
j:b=l0+16
N=Fn31900(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l0)+4)=N
O= *_i32(a,uint32(l1)+4)
am=m.G0
e=am-80
m.G0=e
an= *_i32(a,uint32(b))
if 0<an{goto c
}
*_i32(a,uint32(e)+76)= -1
if O==0{goto c
}
k:P= *_i32(a,uint32(O))
Q=e+76
R= *_i32(a,uint32(Q))
S=R+1
T= *_i32(a,uint32(P)+28)
if T<=S{goto l
}
ao= *_i32(a,uint32(P))
U=12
k=ao+R*U+U
p=S
m:ap= *_i32(a,uint32(k))
if 0<=ap{goto n
}
V=p+1
if V<T{k=k+12
p=V
goto m
}
f=0
d:if f==0{goto c
}
aq= *_i32(a,uint32(f)+4)
ar= *_i32(a,uint32(f)+8)
W=Fn34278(m,64)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if W==0{goto o
}
q=Fn35514(m,W,aq)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b))
if av<=0{goto p
}
aF= *_i32(a,uint32(q))
aG= *_i32(a,uint32(aF)+4)
m.T0[aG].(func(*base.Module,int32))(m,q)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c:m.G0=e+80
aI= *_i32(a,uint32(l0)+16)
if 0<aI{goto b
}
s= *_i32(a,uint32(l0)+8)
if s!=0{goto q
}
r: *_i32(a,uint32(l0)+8)=0
t= *_i32(a,uint32(l0)+12)
if t!=0{goto s
}
t: *_i32(a,uint32(l0)+12)=0
Y= *_i32(a,uint32(l1)+8)
if Y!=0{goto u
}
e:aa= *_i32(a,uint32(l1)+12)
if aa==0{goto b
}
u=Fn34406(m,aa)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l0)+12)=u
if u==0{goto f
}
aR= *_i32(a,uint32(l1)+12)
aS=int32(*_u8(a,uint32(aR)+4))
if aS==0{goto b
}
aT=int32(*_u8(a,uint32(u)+4))
if aT!=0{goto b
}
f: *_i32(a,uint32(b))=7
b:m.G0=c+16
return
i: *_i32(a,uint32(c)+12)= -1
w= *_i32(a,uint32(d))
x=c+12
y= *_i32(a,uint32(x))
z=y+1
A= *_i32(a,uint32(w)+28)
if A<=z{goto v
}
ac= *_i32(a,uint32(w))
B=12
g=ac+y*B+B
l=z
w:ad= *_i32(a,uint32(g))
if 0<=ad{goto x
}
C=l+1
if C<A{g=g+12
l=C
goto w
}
h=0
g:if h!=0{goto y
}
z:L= *_i32(a,uint32(d))
if L!=0{goto A
}
B:Fn33742(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto j
v:h=0
goto g
x: *_i32(a,uint32(x))=l
h=g
goto g
y:D=h
C:n= *_i32(a,uint32(D)+4)
if n!=0{goto D
}
E:E= *_i32(a,uint32(d))
F=c+12
G= *_i32(a,uint32(F))
H=G+1
I= *_i32(a,uint32(E)+28)
if I<=H{goto F
}
ah= *_i32(a,uint32(E))
J=12
i=ah+G*J+J
o=H
G:ai= *_i32(a,uint32(i))
if 0<=ai{goto H
}
K=o+1
if K<I{i=i+12
o=K
goto G
}
j=0
h:if j!=0{D=j
goto C
}
goto z
D:ae= *_i32(a,uint32(n))
af= *_i32(a,uint32(ae)+4)
m.T0[af].(func(*base.Module,int32))(m,n)
a=m.M
ag=m.ExcPending
if ag==0{goto E
}
a:return
F:j=0
goto h
H: *_i32(a,uint32(F))=o
j=i
goto h
A:Fn35245(m,L)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto B
l:f=0
goto d
n: *_i32(a,uint32(Q))=p
f=k
goto d
o:at= *_i32(a,uint32(b))
if 0<at{goto c
}
*_i32(a,uint32(b))=7
goto c
p:X=Fn35514(m,e+12,ar)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(N))
r=Fn34278(m,64)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if r!=0{goto I
}
J:Fn35252(m,ax,r,q,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn35521(m,X)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b))
if aE<=0{goto k
}
goto c
I:az=Fn35514(m,r,X)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto J
q:aJ= *_i32(a,uint32(s))
aK= *_i32(a,uint32(aJ)+4)
m.T0[aK].(func(*base.Module,int32))(m,s)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto r
s:aM= *_i32(a,uint32(t))
aN= *_i32(a,uint32(aM)+4)
m.T0[aN].(func(*base.Module,int32))(m,t)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto t
u:Z=Fn33109(m,Y)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l0)+8)=Z
if Z==0{goto f
}
goto e
goto e
}
func Fn32437(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,D,u,E,F,G,H,I,j,v,h int32
var w,x,c,J,K,L,d,k,N,O,l,n,P,o,Q,R int32
var S,e,T,U,p,i,V,W,X,f,q,Y,Z,r,s,aa int32
var t,ab,ac,ad,g,ae,af int32
var ag,ah int64
_,_,_,_,_,_=C,F,K,T,W,ae
y=m.G0
b=y-16
m.G0=b
z=2
*_u16(a,uint32(l0)+4)=uint16(z)
*_i32(a,uint32(l0))=26254004
A=int32(*_u8(a,uint32(l1)+16))
if A&1!=0{goto e
}
f:u= *_i32(a,uint32(l1)+12)
if u==0{goto g
}
H= *_i32(a,uint32(l1)+44)
I= *_i32(a,uint32(l1)+8)
j=H+I
v= *_i32(a,uint32(l1)+40)
if j<v{goto h
}
h=v
i:w=u+j
x= *_i32(a,uint32(l1)+36)
if x<w{goto j
}
c=x
k:if c<=0{goto l
}
d=c-1
k=c<<2-4
m:N= *_i32(a,uint32(l1)+8)
O= *_i32(a,uint32(l1)+44)
l=N+O
n=d-l
P=int32(*_u8(a,uint32(l1)+56))
if P==1{goto n
}
if 15<uint32(n){e=0
goto b
}
ag= *_i64(a,uint32(l1)+48)
e=base.I32_wrap_i64(int64(uint64(ag)>>(uint(base.I64_extend_i32_u(k-l<<2))%64)))&15
b:T=Fn35532(m,l0,base.I32_extend8_s(e)+48)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p=1
if p<d+p{d=d-p
k=k-4
goto m
}
i= -1
o:if h<0{goto p
}
q:if i<h{goto d
}
f=i
q=i<<2
r:Y= *_i32(a,uint32(l1)+8)
Z= *_i32(a,uint32(l1)+44)
r=Y+Z
s=f-r
aa=int32(*_u8(a,uint32(l1)+56))
if aa==1{goto s
}
if 15<uint32(s){g=0
goto c
}
ah= *_i64(a,uint32(l1)+48)
g=base.I32_wrap_i64(int64(uint64(ah)>>(uint(base.I64_extend_i32_u(q-r<<2))%64)))&15
c:ae=Fn35532(m,l0,base.I32_extend8_s(g)+48)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if h<f{f=f-1
q=q-4
goto r
}
d:m.G0=b+16
return
e:B=45
*_u16(a,uint32(b)+8)=uint16(B)
C=Fn35502(m,l0,b+8,0,1)
a=m.M
D=m.ExcPending
if D==0{goto f
}
a:return
g:E=48
*_u16(a,uint32(b)+10)=uint16(E)
F=Fn35502(m,l0,b+10,0,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto d
h:h=j
goto i
j:c=w
goto k
l:J=48
*_u16(a,uint32(b)+12)=uint16(J)
K=Fn35502(m,l0,b+12,0,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=c-1
goto o
n:o=0
if n<o{e=o
goto b
}
Q= *_i32(a,uint32(l1)+12)
if Q<=n{e=o
goto b
}
R= *_i32(a,uint32(l1)+48)
S=int32(*_u8(a,uint32(R-l+d)))
e=S
goto b
p:V=46
*_u16(a,uint32(b)+14)=uint16(V)
W=Fn35502(m,l0,b+14,0,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto q
s:t=0
if s<t{g=t
goto c
}
ab= *_i32(a,uint32(l1)+12)
if ab<=s{g=t
goto c
}
ac= *_i32(a,uint32(l1)+48)
ad=int32(*_u8(a,uint32(ac-r+f)))
g=ad
goto c
}
func Fn32488(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aX,aY,b,c,aZ,a0,a1,a2,h,ad,a3,ae,i,af,F,a4 int32
var a5,v,a6,ag,G,a7,a8,j,w,ah,H,ai,a9,aj,ba,bb int32
var ak,al,am,bc,bd,d,be,an,bf,bg,bh,bi,k,ao,bj,ap int32
var l,aq,I,bk,bl,x,bm,ar,J,bn,bo,n,y,as,K,at int32
var bp,au,bq,br,av,aw,ax,z,ay,bs,bt,az,L,bu,aA,bv int32
var bw,bx,by,aB,bz,bA,N,O,aC,P,aD,Q,bB,aE,R,o int32
var aF,bC,A,aG,aH,aI,g,p,e,S,bD,aJ,q,aK,T,bE int32
var bF,B,bG,U,bH,bI,r,C,aL,V,aM,bJ,aN,bK,bL,aO int32
var W,aP,bM,aQ,bN,X,bO,bP,s,f,Y,bQ,aR,t,aS,Z int32
var bR,bS,D,bT,aa,bU,bV,u,E,aT,ab,aU,bW,aV,bX,bY int32
var aW,ac int32
aX=m.G0
aY=m.G4
if aX-aY<65536{goto m
}
b=m.G0
c=b+ -64
m.G0=c
*_i32(a,uint32(c)+60)=l1
aZ= *_i32(a,uint32(l2))
a0= *_i32(a,uint32(aZ)+44)
m.T0[a0].(func(*base.Module,int32,int32,int32))(m,b+-28,l2,l4)
a=m.M
a1=m.ExcPending
if a1!=0{goto c
}
a2= *_i32(a,uint32(l4))
if 0<a2{goto a
}
h=b+ -28
ad=0
a3= *_i32(a,uint32(h)+16)
if a3<=ad{al=ad
goto n
}
ae= *_i32(a,uint32(h))
if ae!=0{goto o
}
v= *_i32(a,uint32(l2)+4)
a6= *_i32(a,uint32(h)+4)
ag=0
G= *_i32(a,uint32(a6+ag))
if ag<=G{goto p
}
a8= *_i32(a,uint32(v)+12)
j=v
w=a8+G&2147483647
d: *_i32(a,uint32(b+-4))=w
ah= *_i32(a,uint32(h)+8)
if ah!=0{goto q
}
ba= *_i32(a,uint32(h)+12)
bb= *_i32(a,uint32(ba+0))
ak=bb
r: *_i32(a,uint32(l2)+12)=ak
al=1
n:if al==0{goto a
}
am=0
s:bc= *_i32(a,uint32(c)+60)
bd=Fn37997(m,bc)
a=m.M
d=base.I32_extend8_s(bd-1)
if 19<d{goto h
}
be= *_i32(a,uint32(l0)+4)
an=int32(*_u8(a,uint32(be+d+676)))
bf= *_i32(a,uint32(l2))
bg= *_i32(a,uint32(bf)+44)
m.T0[bg].(func(*base.Module,int32,int32,int32))(m,b+-52,l2,l4)
a=m.M
bh=m.ExcPending
if bh!=0{goto c
}
bi= *_i32(a,uint32(l4))
if 0<bi{goto a
}
k=b+ -52
ao=0
bj= *_i32(a,uint32(k)+16)
if bj<=ao{aw=ao
goto t
}
ap= *_i32(a,uint32(k))
if ap!=0{goto u
}
x= *_i32(a,uint32(l2)+4)
bm= *_i32(a,uint32(k)+4)
ar=0
J= *_i32(a,uint32(bm+ar))
if ar<=J{goto v
}
bo= *_i32(a,uint32(x)+12)
n=x
y=bo+J&2147483647
e: *_i32(a,uint32(b+-4))=y
as= *_i32(a,uint32(k)+8)
if as!=0{goto w
}
bq= *_i32(a,uint32(k)+12)
br= *_i32(a,uint32(bq+0))
av=br
x: *_i32(a,uint32(l2)+12)=av
aw=1
t:if aw!=0{goto y
}
aP=an
z:bM= *_i32(a,uint32(l0)+4)
aQ=bM+d+676
bN=int32(*_u8(a,uint32(aQ)))
if bN!=0{goto h
}
*_u8(a,uint32(aQ))=uint8(aP)
X= *_i32(a,uint32(l0)+4)
bO=int32(*_i8(a,uint32(X)+697))
if bO<d{goto A
}
B:bP=0
*_u8(a,uint32(X)+698)=uint8(bP)
h:s=b+ -28
f=am+1
Y=0
if f<Y{ac=Y
goto i
}
bQ= *_i32(a,uint32(s)+16)
if bQ<=f{ac=Y
goto i
}
aR= *_i32(a,uint32(s))
if aR!=0{goto C
}
D= *_i32(a,uint32(l2)+4)
bT= *_i32(a,uint32(s)+4)
aa= *_i32(a,uint32(bT+f<<2))
if 0<=aa{goto D
}
bV= *_i32(a,uint32(D)+12)
u=D
E=bV+aa&2147483647
f: *_i32(a,uint32(b+-4))=E
aT= *_i32(a,uint32(s)+8)
if aT!=0{goto E
}
bX= *_i32(a,uint32(s)+12)
bY= *_i32(a,uint32(bX+f<<2))
aW=bY
F: *_i32(a,uint32(l2)+12)=aW
ac=1
i:if ac!=0{am=f
goto s
}
a:m.G0=c- -64
return
m:base.Wasm_trap_unreachable()
for{}
c:return
o:i= *_i32(a,uint32(l2)+4)
af= *_i32(a,uint32(i)+20)
F=int32(*_u16(a,uint32(ae+0)))
if!(F<af){a5= *_i32(a,uint32(i)+12)
j=i
w=a5+F-af
goto d
}
a4= *_i32(a,uint32(i)+4)
j=i
w=a4+F
goto d
p:a7= *_i32(a,uint32(v)+4)
j=v
w=a7+G
goto d
q:H=int32(*_u16(a,uint32(ah+0)))
ai= *_i32(a,uint32(j)+32)
if ai<=H{goto G
}
aj=H
H:ak=aj|1610612736
goto r
G:a9= *_i32(a,uint32(j)+28)
aj=a9+(H-ai)
goto H
u:l= *_i32(a,uint32(l2)+4)
aq= *_i32(a,uint32(l)+20)
I=int32(*_u16(a,uint32(ap+0)))
if!(I<aq){bl= *_i32(a,uint32(l)+12)
n=l
y=bl+I-aq
goto e
}
bk= *_i32(a,uint32(l)+4)
n=l
y=bk+I
goto e
v:bn= *_i32(a,uint32(x)+4)
n=x
y=bn+J
goto e
w:K=int32(*_u16(a,uint32(as+0)))
at= *_i32(a,uint32(n)+32)
if at<=K{goto I
}
au=K
J:av=au|1610612736
goto x
I:bp= *_i32(a,uint32(n)+28)
au=bp+(K-at)
goto J
y:ax=d^ -1
z=an
ay=0
K:bs= *_i32(a,uint32(c)+60)
bt= *_i32(a,uint32(l4))
if 0<bt{L=5
goto j
}
az=Fn33533(m,bs)
a=m.M
if 0<=az{L=az
goto j
}
*_i32(a,uint32(l4))=1
L=5
j:bu= *_i32(a,uint32(l4))
if 0<bu{goto a
}
aA=(L+d<<3)<<2
bv= *_i32(a,uint32(l0)+4)
bw= *_i32(a,uint32(aA+bv+4))
if bw!=0{g=z
goto b
}
bx= *_i32(a,uint32(l2))
by= *_i32(a,uint32(bx)+16)
aB=m.T0[by].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+-56,l4)
a=m.M
bz=m.ExcPending
if bz!=0{goto c
}
bA= *_i32(a,uint32(l4))
if 0<bA{goto a
}
N=aB
O=25856040
L:aC=int32(*_u16(a,uint32(O)))
P=int32(*_u16(a,uint32(N)))
if P==0{goto M
}
aD=2
if aC==P{N=N+aD
O=O+aD
goto L
}
M:if P-aC==0{goto N
}
Q=aB
O:bB= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bB+aA+4))=Q
if z&255!=0{g=z
goto b
}
aE= *_i32(a,uint32(c)+8)
if aE<=0{goto P
}
R=Q
o=0
aF=aE
Q:bC=int32(*_u16(a,uint32(R)))
if bC==48{goto R
}
if o<=0{A=o
goto k
}
g=o+ax
b:p=b+ -52
e=ay+1
S=0
if e<S{W=S
goto l
}
bD= *_i32(a,uint32(p)+16)
if bD<=e{W=S
goto l
}
aJ= *_i32(a,uint32(p))
if aJ!=0{goto S
}
B= *_i32(a,uint32(l2)+4)
bG= *_i32(a,uint32(p)+4)
U= *_i32(a,uint32(bG+e<<2))
if 0<=U{goto T
}
bI= *_i32(a,uint32(B)+12)
r=B
C=bI+U&2147483647
g: *_i32(a,uint32(b+-4))=C
aL= *_i32(a,uint32(p)+8)
if aL!=0{goto U
}
bK= *_i32(a,uint32(p)+12)
bL= *_i32(a,uint32(bK+e<<2))
aO=bL
V: *_i32(a,uint32(l2)+12)=aO
W=1
l:if W!=0{z=g
ay=e
goto K
}
aP=g
goto z
N: *_i32(a,uint32(c)+8)=0
Q=25856270
goto O
P:g=0
goto b
W:aH=0
if aH<A{goto X
}
aI=aH
Y:g=aI
goto b
k:aG=aF-1
if aG!=0{R=R+2
o=A
aF=aG
goto Q
}
goto W
R:A=o+1
goto k
X:aI=A+ax
goto Y
S:q= *_i32(a,uint32(l2)+4)
aK= *_i32(a,uint32(q)+20)
T=int32(*_u16(a,uint32(aJ+e<<1)))
if!(T<aK){bF= *_i32(a,uint32(q)+12)
r=q
C=bF+T-aK
goto g
}
bE= *_i32(a,uint32(q)+4)
r=q
C=bE+T
goto g
T:bH= *_i32(a,uint32(B)+4)
r=B
C=bH+U
goto g
U:V=int32(*_u16(a,uint32(aL+e<<1)))
aM= *_i32(a,uint32(r)+32)
if aM<=V{goto Z
}
aN=V
aa:aO=aN|1610612736
goto V
Z:bJ= *_i32(a,uint32(r)+28)
aN=bJ+(V-aM)
goto aa
A: *_u8(a,uint32(X)+697)=uint8(d)
goto B
C:t= *_i32(a,uint32(l2)+4)
aS= *_i32(a,uint32(t)+20)
Z=int32(*_u16(a,uint32(aR+f<<1)))
if!(Z<aS){bS= *_i32(a,uint32(t)+12)
u=t
E=bS+Z-aS
goto f
}
bR= *_i32(a,uint32(t)+4)
u=t
E=bR+Z
goto f
D:bU= *_i32(a,uint32(D)+4)
u=D
E=bU+aa
goto f
E:ab=int32(*_u16(a,uint32(aT+f<<1)))
aU= *_i32(a,uint32(u)+32)
if aU<=ab{goto ab
}
aV=ab
ac:aW=aV|1610612736
goto F
ab:bW= *_i32(a,uint32(u)+28)
aV=bW+(ab-aU)
goto ac
}
func Fn32681(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ar,b,u,g,v,w,as,at,x,au,y,z,av,aw,A,ax int32
var B,C,D,E,ay,F,G,H,h,I,az,i,e,j,J,c int32
var aA,K,f,aB,k,l,L,N,n,O,o,P,Q,R,S,T int32
var d,U,aC,aD,aE,V,aF,aG,aH,p,W,X,Y,q,r,Z int32
var aa,aI,ab,ac,ad,aJ,aK,ae,af,aL,aM,ag,ah,ai,aN,s int32
var aj,ak,aO,al,aP,aQ,t,aR,am,an,aS,aT,ao,aU,ap,aq int32
_,_,_,_,_,_,_=av,aC,aF,aJ,aL,aP,aS
ar=m.G0
b=ar-16
m.G0=b
u= *_i32(a,uint32(l0)+8)
g=int32(*_i16(a,uint32(l0)+4))
v=g>>5
if g<0{goto d
}
w=v
e:if w==0{goto f
}
B=g
C=u
D=v
g:E=1
ay= *_i32(a,uint32(l1)+8)
F=int32(*_i16(a,uint32(l1)+4))
if B<0{goto h
}
G=D
i:if G==1{goto j
}
aE=39
*_u16(a,uint32(b)+14)=uint16(aE)
V=0
aF=Fn35518(m,l1,l2,V,b+14,V,1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l0)+8)
p=int32(*_i16(a,uint32(l0)+4))
if p<0{goto k
}
W=p>>5
l:if 0<W{goto m
}
ak=E
n:aO=39
*_u16(a,uint32(b)+14)=uint16(aO)
al=0
aP=Fn35518(m,l1,l2+ak,al,b+14,al,1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
c:ao=int32(*_i16(a,uint32(l1)+4))
aU= *_i32(a,uint32(l1)+8)
m.G0=b+16
if ao<0{goto o
}
ap=ao>>5
p:if F<0{goto q
}
aq=F>>5
r:return ap-aq
d:w=u
goto e
f:as=int32(*_u8(a,uint32(l0)+4))
if as&1!=0{goto s
}
t:x=0
au= *_i32(a,uint32(l0)+8)
y=int32(*_i16(a,uint32(l0)+4))
if y<x{goto u
}
z=y>>5
v:av=Fn35518(m,l0,x,z,25858874,0,-1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
A=int32(*_i16(a,uint32(l0)+4))
ax= *_i32(a,uint32(l0)+8)
B=A
C=ax
D=A>>5
goto g
s:at=2
*_u16(a,uint32(l0)+4)=uint16(at)
goto t
u:z=au
goto v
a:return 0
w:t=0
aR= *_i32(a,uint32(l0)+8)
am=int32(*_i16(a,uint32(l0)+4))
if am<t{goto x
}
an=am>>5
y:aS=Fn35558(m,l1,l2,t,l0,t,an)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto c
h:G=C
goto i
j:H=0
h=1
I=int32(*_u16(a,uint32(l0)+4))
if I&h!=0{d=255
goto b
}
az= *_i32(a,uint32(l0)+8)
i=base.I32_extend16_s(I)
if i<0{goto z
}
e=i>>5
A:if H<e{goto B
}
j=e
C:J=e-j
if h<J{goto D
}
c=J
E:aA= *_i32(a,uint32(l0)+16)
K=25858870
f=Fn35766(m,25858870)
a=m.M
aB=base.B2i32(c<f)
k=base.B2i32(f<c)-aB
if c<f{goto F
}
l=f
G:if l<=0{d=k
goto b
}
if i&2!=0{goto H
}
L=aA
I:N=j<<1+L
if N==K{d=k
goto b
}
n=N
O=l+1
o=K
J:P=int32(*_u16(a,uint32(n)))
Q=int32(*_u16(a,uint32(o)))
if P==Q{goto K
}
d=int32(uint32(P-Q)>>15)|1
b: *_i32(a,uint32(b)+4)=25858870
if base.I32_extend8_s(d)!=0{goto w
}
U=0
aC=Fn35518(m,l1,l2,U,25858878,U,-1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b))=25858878
goto c
z:e=az
goto A
B:j=H
goto C
D:c=h
goto E
F:l=c
goto G
H:L=l0+6
goto I
K:R=2
S=1
T=O-S
if S<T{n=n+R
O=T
o=o+R
goto J
}
d=k
goto b
k:W=aH
goto l
m:X=0
Y=p
q=E
r=X
Z=X
L:aa=l2+q
aI= *_i32(a,uint32(l0)+16)
if Y&2!=0{goto M
}
ab=aI
N:ac=int32(*_u16(a,uint32(ab+r)))
if ac==39{goto O
}
*_u16(a,uint32(b)+14)=uint16(ac)
ae=1
af=0
aL=Fn35518(m,l1,aa,af,b+14,af,ae)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
ag=ae
P:ah=ag+q
ai=Z+1
aN= *_i32(a,uint32(l0)+8)
s=int32(*_i16(a,uint32(l0)+4))
if s<0{goto Q
}
aj=s>>5
R:if ai<aj{Y=s
q=ah
r=r+2
Z=ai
goto L
}
ak=ah
goto n
M:ab=l0+6
goto N
O:ad=0
aJ=Fn35518(m,l1,aa,ad,25858878,ad,-1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+8)=25858878
ag=2
goto P
Q:aj=aN
goto R
x:an=aR
goto y
o:ap=aU
goto p
q:aq=ay
goto r
}
func Fn33279(m*base.Module,l0 int32)int32{a:=m.M
var u,v,w,f,x,b,y,l,z,A,d,B,C,c,D,E int32
var F,n,g,h,i,o,p,q,G,H,I,J,r,K,L,N int32
var O,P,Q,e,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,j,ak,al,am,an,s,ao int32
var t,k,ap,aq int64
_,_=z,Z
u=m.G0
v=m.G4
if u-v<65536{goto b
}
w=m.G0
m.G0=w-32
f=Fn34278(m,268)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f!=0{goto c
}
d:ao=m.G0
m.G0=ao+32
return f
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:b=Fn32759(m,f,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
t=0
*_i64(a,uint32(b)+112)=t
*_i32(a,uint32(b))=25879640
*_i64(a,uint32(b)+120)=t
l=128
z=Fn34402(m,b+l,l0+l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k=0
*_i64(a,uint32(b)+172)=k
*_i64(a,uint32(b)+164)=k
d=0
*_i32(a,uint32(b)+264)=d
*_u8(a,uint32(b)+262)=uint8(d)
*_u16(a,uint32(b)+260)=uint16(d)
B=2
*_u16(a,uint32(b)+200)=uint16(B)
*_i32(a,uint32(b)+196)=26254004
*_i64(a,uint32(b)+188)=k
*_u8(a,uint32(b)+184)=uint8(d)
*_i32(a,uint32(b)+180)=7
C=m.G0
c=C-144
m.G0=c
if l0!=b{goto e
}
f:m.G0=c+144
goto d
e:if l0!=b{goto g
}
h: *_i32(a,uint32(c)+140)=0
Fn33276(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
r=128
Fn34404(m,b+r,l0+r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(l0)+184))
*_u8(a,uint32(b)+184)=uint8(L)
N= *_i32(a,uint32(l0)+168)
O= *_i32(a,uint32(b))
P= *_i32(a,uint32(O)+200)
m.T0[P].(func(*base.Module,int32,int32))(m,b,N)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e= *_i32(a,uint32(l0)+192)
if e!=0{goto i
}
j:Fn33270(m,b,l0+196,e,c+68,c+140)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+192)
m.T0[U].(func(*base.Module,int32,int32))(m,c+4,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b))
X= *_i32(a,uint32(W)+188)
m.T0[X].(func(*base.Module,int32,int32,int32))(m,b,c+4,c+140)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn35521(m,c+4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+136)
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b))
ag= *_i32(a,uint32(af)+140)
m.T0[ag].(func(*base.Module,int32,int32))(m,b,ad)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u16(a,uint32(l0)+260))
*_u16(a,uint32(b)+260)=uint16(ai)
aj=int32(*_u8(a,uint32(l0)+262))
*_u8(a,uint32(b)+262)=uint8(aj)
j= *_i32(a,uint32(l0)+264)
if j!=0{goto k
}
s=0
l: *_i32(a,uint32(b)+264)=s
goto f
g:Fn32063(m,b,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_u8(a,uint32(l0)+76))
*_u8(a,uint32(b)+76)=uint8(E)
ap= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(b)+80)=ap
aq= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(b)+88)=aq
F=int32(*_u8(a,uint32(l0)+96))
*_u8(a,uint32(b)+96)=uint8(F)
n=98
g=b+n
h=l0+n
i=3
m:o=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(g))=uint16(o)
if o==0{goto n
}
p=2
q=1
if uint32(q)<uint32(i){g=g+p
h=h+p
i=i-q
goto m
}
n:G=0
*_u16(a,uint32(b)+104)=uint16(G)
H=int32(*_u8(a,uint32(l0)+97))
*_u8(a,uint32(b)+97)=uint8(H)
I= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b)+108)=I
goto h
i:R= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=R+1
goto j
k:ak= *_i32(a,uint32(j))
al= *_i32(a,uint32(ak)+16)
am=m.T0[al].(func(*base.Module,int32)int32)(m,j)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
s=am
goto l
}
func Fn33382(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,J,K,L,w,n,h,o,N,O,P,p,x,c,Q,y int32
var q,r,s,R,z,d,S,T,U,V,W,X,Y,Z,A,i int32
var b,j,k,B,aa,ab,C,D,E,ac,F,ad,f,g,ae,af int32
var G,ag,l,ah,ai,aj,e,t,ak,al,am,an,ao,H,ap,aq int32
var ar,u,I,as,at,au int32
v=0
J= *_i32(a,uint32(l2))
if v<J{goto f
}
K= *_i32(a,uint32(l0)+8)
L= *_i32(a,uint32(K)+20)
if l1==L{u=l1
goto g
}
w= -1
n=int32(uint32(l1)>>16)
h= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(h)+68)
N=int32(*_u16(a,uint32(o)+2))
if uint32(n)<uint32(N){i=w
goto b
}
O= *_i32(a,uint32(h)+72)
P=int32(*_u16(a,uint32(o+O<<1-2)))
if uint32(P)<=uint32(n){i=w
goto b
}
p=o+4
x=v
h:c=x+1
Q=int32(*_u16(a,uint32(p)))
if uint32(Q)<=uint32(n){p=p+2
x=c
goto h
}
y= *_i32(a,uint32(h)+64)
q= *_i32(a,uint32(h)+60)
if 0<q{goto i
}
j:d=y+q<<1
S=int32(*_u16(a,uint32(d)))
if c==S{b=4096
goto a
}
T=int32(*_u16(a,uint32(d+2)))
if c==T{b=4097
goto a
}
U=int32(*_u16(a,uint32(d+4)))
if c==U{b=4098
goto a
}
V=int32(*_u16(a,uint32(d+6)))
if c==V{b=4099
goto a
}
W=int32(*_u16(a,uint32(d+8)))
if c==W{b=4100
goto a
}
X=int32(*_u16(a,uint32(d+10)))
if c==X{b=4101
goto a
}
Y=int32(*_u16(a,uint32(d+12)))
if c==Y{b=4102
goto a
}
Z=int32(*_u16(a,uint32(d+14)))
if Z==c{goto k
}
A= -1
l:i=A
b:b=i
a:if uint32(b-4100)<=4294967291{goto m
}
j= *_i32(a,uint32(l0)+4)
k=0
if b<k{f=k
goto c
}
B= *_i32(a,uint32(j)+60)
if b<B{goto n
}
if b&2147483640!=4096{f=k
goto c
}
ab= *_i32(a,uint32(j)+64)
C=1
D=ab+B<<(uint(C)%32)+b<<(uint(C)%32)+ -8192
o:E=int32(*_u16(a,uint32(D)))
if E==0{f=k
goto c
}
ac= *_i32(a,uint32(j)+68)
F=1
ad=int32(*_u16(a,uint32(ac+E<<(uint(F)%32))+2))
f=ad<<16-F
c:g= *_i32(a,uint32(l0)+8)
ae= *_i32(a,uint32(g)+20)
if f==ae{u=f
goto g
}
af= *_i32(a,uint32(g)+8)
if af<2{goto p
}
G=Fn34278(m,824)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
if G==0{goto q
}
l=Fn33144(m,G,g)
a=m.M
ah=m.ExcPending
if ah!=0{goto d
}
Fn34825(m,g)
a=m.M
ai=m.ExcPending
if ai!=0{goto d
}
*_i32(a,uint32(l0)+8)=l
aj= *_i32(a,uint32(l)+8)
*_i32(a,uint32(l)+8)=aj+1
e=l
r:t=b-4096
ak= *_i32(a,uint32(l0)+12)
al= *_i32(a,uint32(ak)+20)
am= *_i32(a,uint32(al)+16)
an= *_i32(a,uint32(l2))
if an<=0{goto s
}
e:ap= *_i32(a,uint32(l2))
if 0<ap{goto f
}
*_i32(a,uint32(e)+20)=f
aq= *_i32(a,uint32(l0)+4)
ar=Fn33162(m,aq,e,e+56)
a=m.M
*_i32(a,uint32(e)+52)=ar
u=f
g:I= *_i32(a,uint32(l0)+56)
as= *_i32(a,uint32(l0)+12)
at= *_i32(a,uint32(as)+20)
au= *_i32(a,uint32(at)+20)
if au==u{goto t
}
*_i32(a,uint32(l0)+56)=I|256
f:return
q: *_i32(a,uint32(l2))=7
return
i:r=y
s=0
u:R=int32(*_u16(a,uint32(r)))
if R==c{i=s
goto b
}
z=s+1
if q!=z{r=r+2
s=z
goto u
}
goto j
k:A=4103
goto l
m: *_i32(a,uint32(l2))=1
return
n:aa= *_i32(a,uint32(j)+64)
D=aa+b<<1
goto o
p:e=g
goto r
d:return
v: *_i32(a,uint32(e)+16)=H|t<<4
goto e
s:ao= *_i32(a,uint32(e)+16)
H=ao& -113
if uint32(t)<4{goto v
}
if t!= -1{*_i32(a,uint32(l2))=1
goto e
}
*_i32(a,uint32(e)+16)=H|am&112
goto e
t: *_i32(a,uint32(l0)+56)=I& -257
return
}
func Fn33481(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,D,c,E,F,G,H,I,e,J,g,K,L,N,O,h int32
var P,Q,R,S,T,U,V,r,s,W,X,t,u,v,w,j int32
var Y,x,k,l,Z,b,aa,ab,ac,ad,n,ae,af,o,ag,ah int32
var y,p,z,ai,f,A,aj,i,ak,al,am,an,ao,ap,aq,B int32
var ar,C,d int32
_,_=aa,ak
q=0
D=m.G0
c=D-224
m.G0=c
E= *_i32(a,uint32(l1))
if q<E{d=q
goto b
}
F= *(*int32)(unsafe.Add(a,_consts[210]))
if F==2{goto e
}
G=Fn35370(m,28248364)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto e
}
I=m.G0
e=I-128
m.G0=e
J= *_i32(a,uint32(l1))
if 0<J{goto f
}
g=Fn34278(m,12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if g!=0{goto j
}
k: *(*int32)(unsafe.Add(a,_consts[211]))=g
L=Fn35240(m,20633,20634,0,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[211]))
*_i32(a,uint32(O))=L
h=Fn35679(m,0,8599138,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(e)+124)=25883680
Fn35664(m,h,8591349,e+124,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(e)+8)=25883608
base.MemoryFill(m,e+12,int32(0),int32(100))
Fn35664(m,h,9844351,e+8,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn33793(m,25,21707)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if h==0{goto f
}
Fn35641(m,h)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f:m.G0=e+128
U= *_i32(a,uint32(l1))
*(*int32)(unsafe.Add(a,_consts[212]))=U
Fn35371(m,28248364)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l:s=0
W= *_i32(a,uint32(l1))
if s<W{d=s
goto b
}
X=int32(*_u8(a,uint32(l0)+4))
switch X{case 0:k=9844351
goto c
case 1:goto m
case 2:goto n
default:}
base.Wasm_trap_unreachable()
for{}
b:m.G0=c+224
return d
e:r= *(*int32)(unsafe.Add(a,_consts[212]))
if r<=0{goto l
}
*_i32(a,uint32(l1))=r
d=0
goto b
a:return 0
j: *_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=0
goto k
g:Z=Fn37997(m,l)
a=m.M
if uint32(Z)<=156{goto o
}
*_i32(a,uint32(l1))=15
d=0
goto b
c:l=k
goto g
m:k=l0+19
goto c
n:t= *_i32(a,uint32(l0)+28)
u= *_i32(a,uint32(t)+8)
if u!=0{k=u
goto c
}
v=9844351
w= *_i32(a,uint32(t)+4)
if w!=0{goto p
}
j=v
q:Y=int32(*_u8(a,uint32(j)))
if Y==64{goto r
}
x=j
s:l=x
goto g
p:j=w
goto q
r:x=v
goto s
o:b=c- -64
aa=Fn37985(m,b,l)
a=m.M
ab=int32(*_u8(a,uint32(b)))
if ab==0{goto t
}
h:n=0
ae= *(*int32)(unsafe.Add(a,_consts[211]))
af= *_i32(a,uint32(ae))
o=Fn35250(m,af,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if o!=0{goto u
}
Fn35311(m,c+8,b,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
y= *_i32(a,uint32(c)+60)
if y!=0{goto v
}
w:al=int32(*_u8(a,uint32(c)+16))
if al!=0{goto x
}
y:if y==0{d=n
goto b
}
ao=int32(*_u8(a,uint32(b)))
if ao!=0{goto h
}
d=n
goto b
t:ac=int32(*(*uint8)(unsafe.Add(a,_consts[213])))
*_u8(a,uint32(b)+4)=uint8(ac)
ad= *(*int32)(unsafe.Add(a,_consts[214]))
*_i32(a,uint32(b))=ad
goto h
u:if o<=0{d=n
goto b
}
ap= *(*int32)(unsafe.Add(a,_consts[211]))
aq= *_i32(a,uint32(ap)+4)
B=aq+o*100
ar= *_i32(a,uint32(B)+4)
if ar!= -1{goto z
}
C=0
A:d=C
goto b
v:p=c+8
z=157
ai= *_i32(a,uint32(l1))
if 0<ai{goto i
}
if b!=0{goto B
}
*_i32(a,uint32(l1))=1
i:goto w
B:f= *_i32(a,uint32(p)+52)
A= *_i32(a,uint32(p))
if A==b{i=f
goto d
}
if f<=0{i=f
goto d
}
if z<f{i=f
goto d
}
if f!=0{goto C
}
D:aj= *_i32(a,uint32(p)+52)
i=aj
d:ak=Fn35781(m,b,z,i,l1)
a=m.M
goto i
C:base.MemoryCopy(m,b,A,f)
goto D
x:am= *_i32(a,uint32(c)+8)
Fn34280(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto y
z:C=B
goto A
}
func Fn34239(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var F,b,G,H,n,o,p,q,I,J,K,L,N,e,O,c int32
var P,Q,R,r,s,S,h,t,T,f,U,d,V,W,X,i int32
var u,v,w,j,x,k,Y,y,Z,aa,l,z,A,ab,B,ac int32
var C,g,ad,ae,af,D,ag,ah,ai,aj,ak,E,al,am int32
var an int64
F=m.G0
b=F-16
m.G0=b
G= *_i32(a,uint32(l2))
if 0<G{goto a
}
H= *_i32(a,uint32(l1)+24)
n=0
o= *_i32(a,uint32(l1)+32)
if n<o{goto e
}
p=n
f:if p!=0{goto a
}
if o!=0{goto c
}
q= *_i32(a,uint32(l1)+20)
if q==0{goto g
}
I= *_i32(a,uint32(l1)+12)
J= *_i32(a,uint32(l1)+8)
Fn34868(m,I,q,8,22242,J,0,l2)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
L= *_i32(a,uint32(l2))
if 0<L{goto a
}
N= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(N))
O= *_i32(a,uint32(l1)+12)
c= *_i32(a,uint32(O))
if 0<=c{goto h
}
Q=int32(*_u8(a,uint32(e-c)))
R=int32(*_u8(a,uint32(e+(c^-1))))
r=Q|R<<8
s=1-c
i: *_i32(a,uint32(b)+12)=r
*_i32(a,uint32(b)+8)=e+s
S= *_i32(a,uint32(l1)+20)
if S<2{goto c
}
h=8
t=1
j:T= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(T))
U= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(U+h))
if 0<=d{goto k
}
W=int32(*_u8(a,uint32(f-d)))
X=int32(*_u8(a,uint32(f+(d^-1))))
i=W|X<<8
u=1-d
l: *_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=f+u
v=b+8
w=0
j= *_i32(a,uint32(v)+4)
if j!=i{l=w
goto d
}
if j==0{goto m
}
x= *_i32(a,uint32(v))
k=j-1
Y=int32(*_u8(a,uint32(x+k)))
y= *_i32(a,uint32(b))
Z=int32(*_u8(a,uint32(y+k)))
if Y!=Z{l=w
goto d
}
aa=Fn37983(m,x,y,k)
a=m.M
l=base.B2i32(aa==0)
d:z=l
n:if z!=0{goto o
}
an= *_i64(a,uint32(b))
*_i64(a,uint32(b)+8)=an
A=t+1
ab= *_i32(a,uint32(l1)+20)
if A<ab{h=h+8
t=A
goto j
}
c: *_i32(a,uint32(l1)+32)=0
B=1024
ac= *_i32(a,uint32(l1)+8)
C= *_i32(a,uint32(ac)+52)
if C<=B{goto p
}
g=C
q:ad= *_i32(a,uint32(l1)+28)
if ad<g{goto r
}
s:ah= *_i32(a,uint32(l1)+20)
Fn34848(m,l1,0,ah,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
aj= *_i32(a,uint32(l1)+24)
if aj!=0{goto a
}
*_i32(a,uint32(l2))=7
a:m.G0=b+16
*_i64(a,uint32(l0))=0
ak= *_i32(a,uint32(l2))
if ak<=0{goto t
}
u:return
e:p=H
goto f
o: *_i32(a,uint32(l2))=1
goto a
g: *_i32(a,uint32(l2))=8
goto a
b:return
h:P=int32(*_u8(a,uint32(e+c)))
r=P
s=c+1
goto i
k:V=int32(*_u8(a,uint32(f+d)))
i=V
u=d+1
goto l
m:z=1
goto n
p:g=B
goto q
r:ae= *_i32(a,uint32(l1)+24)
Fn34280(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
D=Fn34278(m,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(l1)+24)=D
if D!=0{*_i32(a,uint32(l1)+28)=g
goto s
}
*_i32(a,uint32(l1)+28)=0
*_i32(a,uint32(l2))=7
goto a
t:E= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+4)=E
al= *_i32(a,uint32(l1)+24)
am= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0))=al+(am-E)
goto u
}
func Fn34674(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,e,Q,R,S,T,s,U,V,t,b,c,u,W int32
var X,f,d,v,w,g,x,y,h,i,z,A,B,C,D,k int32
var Y,j,l,E,F,Z,aa,n,ab,o,ac,G,ad,ae,af,p int32
var H,ag,ah,ai,I,q,J,K,L,aj,ak,al,r int32
var am int64
_=Y
N=m.G0
O=m.G4
if N-O<65536{goto g
}
P=m.G0
e=P-16
m.G0=e
if l1<0{goto h
}
s=l0+112
Fn35793(m,s,base.I64_extend_i32_u(l1))
a=m.M
U=m.ExcPending
if U!=0{goto a
}
am=Fn35792(m,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
t=0
*_i32(a,uint32(e)+12)=t
b= *_i32(a,uint32(l0)+240)
c=base.I32_wrap_i64(am)
u=e+12
W= *_i32(a,uint32(u))
if t<W{goto b
}
X= *_i32(a,uint32(b)+16)
if c==X{goto c
}
f=b+24
d= *_i32(a,uint32(b)+8)
v=f+d<<2
w= *_i32(a,uint32(v))
if c<w{goto d
}
g= *_i32(a,uint32(b)+12)
x=f+g<<2
y= *_i32(a,uint32(x))
if y<c{goto d
}
if c==w{goto i
}
if c==y{goto j
}
if d!=g{goto k
}
E=d
l:F=(E-1)&127
*_i32(a,uint32(b)+20)=F
n=f+F<<2
e:ab= *_i32(a,uint32(n))
*_i32(a,uint32(b)+16)=ab
c:o= *_i32(a,uint32(b)+4)
ac=0
*_u8(a,uint32(o)+288)=uint8(ac)
G= *_i32(a,uint32(b)+20)
ad= *_i32(a,uint32(b)+12)
if G==ad{goto m
}
I=1
q=(G+I)&127
*_i32(a,uint32(b)+20)=q
J= *_i32(a,uint32(b+q<<2)+24)
*_i32(a,uint32(o)+232)=J
*_i32(a,uint32(b)+16)=J
K=o
L=b+q<<(uint(I)%32)+536
n:aj=int32(*_u16(a,uint32(L)))
*_i32(a,uint32(K)+236)=aj
b:ak=int32(*_u8(a,uint32(l0)+288))
if ak!=0{r= -1
goto f
}
al= *_i32(a,uint32(l0)+232)
r=al
f:m.G0=e+16
return r
g:base.Wasm_trap_unreachable()
for{}
h:Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+40)
S=m.T0[R].(func(*base.Module,int32)int32)(m,l0)
a=m.M
T=m.ExcPending
if T==0{r=S
goto f
}
a:return 0
j: *_i32(a,uint32(b)+20)=g
n=x
goto e
d:Z=Fn34693(m,b,c,u)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto b
}
goto c
i: *_i32(a,uint32(b)+20)=d
n=v
goto e
k:h=d
i=g
o:if i<h{goto p
}
z=0
q:A=2
B=base.I32_div_s(h+i+z,A)
C=127
D=B&C
k= *_i32(a,uint32(f+D<<(uint(A)%32)))
Y=base.B2i32(c<k)
if c<k{goto r
}
j=(B+1)&C
s:if c<k{goto t
}
l=i
u:if j!=l{h=j
i=l
goto o
}
E=j
goto l
p:z=128
goto q
r:j=h
goto s
t:l=D
goto u
m:ae=Fn34694(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
p= *_i32(a,uint32(b)+4)
H=1
ag=ae^H
*_u8(a,uint32(p)+288)=uint8(ag)
ah= *_i32(a,uint32(b)+16)
*_i32(a,uint32(p)+232)=ah
ai= *_i32(a,uint32(b)+20)
K=p
L=b+ai<<(uint(H)%32)+536
goto n
}
func Fn34702(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,s,t,b,u,v,w,x,g,y,z,A,B,C int32
var D,e,E,F,G,f,H,I,J,c,K,L,N,O,P,Q int32
var R,S,T,U,V,h,i,W,X,Y,Z,aa,j,k,ab,ac int32
var ad,ae,af,ag,ah,ai,l,aj,n,o,d,ak int32
var al,am int64
_,_,_,_=y,F,I,L
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l1))
if 0<s{goto b
}
if 3501<=l2{goto g
}
t= *_i32(a,uint32(l0))
switch t-1{case 0:o=l0
goto h
case 1:goto i
default:}
b=Fn34278(m,120)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b!=0{goto j
}
V= *_i32(a,uint32(l1))
if 0<V{goto b
}
*_i32(a,uint32(l1))=7
b:o=0
h:d=o
c:ak=m.G0
m.G0=ak+32
return d
f:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l1))=31
goto b
i:ag= *_i32(a,uint32(l0)+8)
ah=Fn34702(m,ag,l1,l2+1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
l=0
aj= *_i32(a,uint32(l1))
if aj<=l{goto k
}
n=l
l:d=n
goto c
m:h= *_i32(a,uint32(l0)+8)
if h!=0{goto n
}
o:j= *_i32(a,uint32(l0)+12)
if j==0{goto p
}
k=Fn34702(m,j,l1,l2+1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+12)=k
ac= *_i32(a,uint32(l1))
if 0<ac{goto q
}
*_i32(a,uint32(k)+4)=b
d=b
goto c
a:return 0
j:v=2
*_u16(a,uint32(b)+28)=uint16(v)
*_i32(a,uint32(b)+24)=26254004
w= *_i32(a,uint32(l1))
if 0<w{goto d
}
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=0
x= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=x
al= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=al
g=24
y=Fn35527(m,b+g,l0+g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=0
*_u8(a,uint32(b)+105)=uint8(A)
am= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(b)+88)=am
B=int32(*_u8(a,uint32(l0)+96))
*_u8(a,uint32(b)+96)=uint8(B)
C= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(b)+100)=C
D=int32(*_u8(a,uint32(l0)+106))
*_u8(a,uint32(b)+106)=uint8(D)
e=Fn34278(m,24)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if e!=0{goto r
}
s: *_i32(a,uint32(b)+108)=e
f=Fn34278(m,24)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if f!=0{goto t
}
u: *_i32(a,uint32(b)+112)=f
c=Fn34278(m,24)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c!=0{goto v
}
w: *_i32(a,uint32(b)+116)=c
O= *_i32(a,uint32(l1))
if 0<O{goto d
}
P= *_i32(a,uint32(b)+108)
if P==0{goto e
}
if c==0{goto e
}
Q= *_i32(a,uint32(b)+112)
if Q!=0{goto d
}
e: *_i32(a,uint32(l1))=7
d:R= *_i32(a,uint32(l1))
if R<=0{goto m
}
S=Fn34700(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn33742(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
r:F=Fn35870(m,e,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto s
t:I=Fn35870(m,f,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto u
v:L=Fn35870(m,c,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto w
n:i=Fn34702(m,h,l1,l2+1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+8)=i
X= *_i32(a,uint32(l1))
if!(0<X){*_i32(a,uint32(i)+4)=b
goto o
}
Y=Fn34700(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn33742(m,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
p:d=b
goto c
q:ad=Fn34700(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn33742(m,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
k:n=ah
goto l
}
func Fn34706(m*base.Module,l0 int32)int32{a:=m.M
var L,N,O,z,A,P,Q,R,i,B,d,S,T,U,C,j int32
var V,W,X,g,k,Y,Z,aa,e,D,h,E,l,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,c,F,n,ak,o,f,p,al,am,an int32
var b,q,ao,ap,aq,r,ar,as,at,s,au,av,aw,ax,G,t int32
var ay,u,az,aA,aB,v,aC,aD,aE,w,aF,aG,aH,aI,H,aJ int32
var aK,aL,I,aM,aN,aO,J,aP,aQ,aR,K,aS,aT,aU,x,aV int32
var aW,aX,y,aY,aZ,a0,a1,a2,a3 int32
_=a1
L=m.G0
N=m.G4
if L-N<65536{goto e
}
O=m.G0
m.G0=O-32
*_i32(a,uint32(l0))=25985888
z= *_i32(a,uint32(l0)+116)
A=0
P= *_i32(a,uint32(z)+4)
if P<=A{i=A
goto f
}
Q= *_i32(a,uint32(z)+12)
R= *_i32(a,uint32(Q+0))
i=R
f:if i!=0{goto g
}
h:k= *_i32(a,uint32(l0)+116)
if k!=0{goto i
}
j:e= *_i32(a,uint32(l0)+112)
if e!=0{goto k
}
l:c= *_i32(a,uint32(l0)+120)
if c!=0{goto m
}
n:H= *_i32(a,uint32(l0)+88)
if H!=0{goto o
}
p:I= *_i32(a,uint32(l0)+92)
if I!=0{goto q
}
r:J= *_i32(a,uint32(l0)+96)
if J!=0{goto s
}
t:K= *_i32(a,uint32(l0)+100)
if K!=0{goto u
}
v:x= *_i32(a,uint32(l0)+84)
if x!=0{goto w
}
x:y= *_i32(a,uint32(l0)+124)
if y!=0{goto y
}
b:a1=Fn35521(m,l0+20)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=m.G0
m.G0=a3+32
return l0
e:base.Wasm_trap_unreachable()
for{}
g:B=i
d=1
z:S=Fn34700(m,B)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn33742(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
C= *_i32(a,uint32(l0)+116)
j=0
if d<j{g=j
goto c
}
V= *_i32(a,uint32(C)+4)
if V<=d{g=j
goto c
}
W= *_i32(a,uint32(C)+12)
X= *_i32(a,uint32(W+d<<2))
g=X
c:if g!=0{B=g
d=d+1
goto z
}
goto h
a:return 0
i:Y= *_i32(a,uint32(k))
Z= *_i32(a,uint32(Y)+4)
m.T0[Z].(func(*base.Module,int32))(m,k)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto j
k:D= *_i32(a,uint32(e)+8)
if D!=0{goto A
}
B:af= *_i32(a,uint32(e)+16)
Fn34280(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(e)+12)
Fn35353(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn33742(m,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto l
A:h=D
C:E= *_i32(a,uint32(h)+20)
l= *_i32(a,uint32(h)+16)
if l!=0{goto D
}
E:Fn33742(m,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if E!=0{h=E
goto C
}
goto B
D:ab= *_i32(a,uint32(l))
ac= *_i32(a,uint32(ab)+4)
m.T0[ac].(func(*base.Module,int32))(m,l)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto E
m:F=0
n= *_i32(a,uint32(c)+12)
ak= *_i32(a,uint32(n)+4)
if F<ak{goto F
}
u=n
G:az= *_i32(a,uint32(u))
aA= *_i32(a,uint32(az)+4)
m.T0[aA].(func(*base.Module,int32))(m,u)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
v= *_i32(a,uint32(c)+16)
if v!=0{goto H
}
I:w= *_i32(a,uint32(c)+20)
if w!=0{goto J
}
K:Fn33742(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto n
F:o=n
f=F
L:p=0
if f<p{b=p
goto d
}
al= *_i32(a,uint32(o)+4)
if al<=f{b=p
goto d
}
am= *_i32(a,uint32(o)+12)
an= *_i32(a,uint32(am+f<<2))
b=an
d:if b!=0{goto M
}
N:G=f+1
t= *_i32(a,uint32(c)+12)
ay= *_i32(a,uint32(t)+4)
if G<ay{o=t
f=G
goto L
}
u=t
goto G
M:q= *_i32(a,uint32(b)+20)
if q!=0{goto O
}
P:r= *_i32(a,uint32(b)+24)
if r!=0{goto Q
}
R:s= *_i32(a,uint32(b)+12)
if s!=0{goto S
}
T:Fn33742(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto N
O:ao= *_i32(a,uint32(q))
ap= *_i32(a,uint32(ao)+4)
m.T0[ap].(func(*base.Module,int32))(m,q)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto P
Q:ar= *_i32(a,uint32(r))
as= *_i32(a,uint32(ar)+4)
m.T0[as].(func(*base.Module,int32))(m,r)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto R
S:au= *_i32(a,uint32(s))
av= *_i32(a,uint32(au)+4)
m.T0[av].(func(*base.Module,int32))(m,s)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto T
H:aC= *_i32(a,uint32(v))
aD= *_i32(a,uint32(aC)+4)
m.T0[aD].(func(*base.Module,int32))(m,v)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto I
J:aF= *_i32(a,uint32(w))
aG= *_i32(a,uint32(aF)+4)
m.T0[aG].(func(*base.Module,int32))(m,w)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto K
o:aJ=Fn34700(m,H)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn33742(m,aJ)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto p
q:aM=Fn34700(m,I)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn33742(m,aM)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto r
s:aP=Fn34700(m,J)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn33742(m,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto t
u:aS=Fn34700(m,K)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn33742(m,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto v
w:aV= *_i32(a,uint32(x))
aW= *_i32(a,uint32(aV)+4)
m.T0[aW].(func(*base.Module,int32))(m,x)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto x
y:aY= *_i32(a,uint32(y))
aZ= *_i32(a,uint32(aY)+4)
m.T0[aZ].(func(*base.Module,int32))(m,y)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
goto b
}
func Fn35005(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,E,F,G,b,H,n,o,e,I,J,K,p,L,N,q int32
var O,i,r,P,j,s,t,u,v,f,Q,R,w,x,y,S int32
var T,z,A,k,l,c,g,U,B,V,C,D,h int32
var W,X,Y int64
d=0
E=m.G0
F=m.G4
if E-F<65536{goto g
}
G=m.G0
b=G-1040
m.G0=b
*_i32(a,uint32(b)+1028)=l3
*_i32(a,uint32(b)+1032)=l1
if l5==0{goto h
}
H= *_i32(a,uint32(l5))
if 0<H{h=d
goto c
}
if l0==0{goto a
}
if l2<0{goto a
}
n=0
if base.B2i32(l1==n)&base.B2i32(l2!=n)!=0{goto a
}
if l4< -1{goto a
}
if l3!=0{goto e
}
if l4==0{goto e
}
a: *_i32(a,uint32(l5))=1
h=d
c:m.G0=b+1040
return h
g:base.Wasm_trap_unreachable()
for{}
h:h=d
goto c
e:o= *_i32(a,uint32(l0))
if o!=22693{goto i
}
j:p=0
*_u8(a,uint32(l0)+253)=uint8(p)
*_i32(a,uint32(l0)+180)= -1
*_u16(a,uint32(l0)+63)=uint16(p)
*_i64(a,uint32(l0)+52)=0
L= *_i32(a,uint32(l0)+24)
N= *_i32(a,uint32(L)+20)
q= *_i32(a,uint32(N)+20)
if q!=0{goto k
}
l:if l4== -1{goto m
}
j=l4
n:if j<=0{goto o
}
s=l3+j<<1
*_i32(a,uint32(b)+1036)=0
if l2!=0{goto p
}
f=d
q:Fn35006(m,l0,b+1032,l1+f,b+1028,s,1,b+1036)
a=m.M
Q=m.ExcPending
if Q!=0{goto d
}
R= *_i32(a,uint32(b)+1032)
w=R-l1
x= *_i32(a,uint32(b)+1036)
if x==15{goto r
}
k=w
l=x
s:if l<=0{c=k
g=f
goto f
}
*_i32(a,uint32(l5))=l
c=k
g=f
f:if l5==0{goto b
}
if c<0{goto b
}
U= *_i32(a,uint32(l5))
if 0<U{goto b
}
if c<g{goto t
}
if g==c{goto u
}
C=15
v:D=C
w: *_i32(a,uint32(l5))=D
b:h=c
goto c
i:W= *(*int64)(unsafe.Add(a,_consts[215]))
*_i64(a,uint32(b))=W
e=0
*_i32(a,uint32(b)+1036)=e
I= *(*int32)(unsafe.Add(a,_consts[216]))
*_i32(a,uint32(b)+24)=I
X= *(*int64)(unsafe.Add(a,_consts[217]))
*_i64(a,uint32(b)+16)=X
Y= *(*int64)(unsafe.Add(a,_consts[218]))
*_i64(a,uint32(b)+8)=Y
*_i32(a,uint32(b)+4)=l0
J= *_i32(a,uint32(l0)+12)
m.T0[o].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,J,b,e,e,e,3,b+1036)
a=m.M
K=m.ExcPending
if K==0{goto j
}
d:return 0
k:m.T0[q].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
goto l
m:i=0
x:r=i+2
P=int32(*_u16(a,uint32(l3+i)))
if P!=0{i=r
goto x
}
j=(r-2)>>1
goto n
o:c=0
g=l2
goto f
p:if 2147483648<uint32(l1){goto y
}
t=l1+2147483647
z:u=t-l1
if l2<u{goto A
}
v=u
B:f=v
goto q
y:t= -1
goto z
A:v=l2
goto B
r:y=w
C: *_i32(a,uint32(b)+1036)=0
*_i32(a,uint32(b)+1032)=b
Fn35006(m,l0,b+1032,b+1024,b+1028,s,1,b+1036)
a=m.M
S=m.ExcPending
if S!=0{goto d
}
T= *_i32(a,uint32(b)+1032)
z=T-b+y
A= *_i32(a,uint32(b)+1036)
if A==15{y=z
goto C
}
k=z
l=A
goto s
t:B=0
*_u8(a,uint32(l1+c))=uint8(B)
V= *_i32(a,uint32(l5))
if V== -124{D=B
goto w
}
goto b
u:C= -124
goto v
}
func Fn35071(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,b,t,L,N,u,g,h,c,O,P,v,i,e,j,w int32
var x,d,Q,R,y,k,l,z,A,S,T,U,B,V,n,f int32
var o,p,C,D,E,q,F,W,X,r,G,H,I,Y,s,J int32
K=m.G0
b=K-16
m.G0=b
t= *_i32(a,uint32(l1))
if 0<t{goto e
}
u= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l0)+8)
if uint32(u)<=uint32(g){goto a
}
h=u
c=g
f:O= *_i32(a,uint32(l0)+20)
P= *_i32(a,uint32(l0)+16)
if uint32(P)<uint32(O){goto g
}
W= *_i32(a,uint32(l0)+20)
X= *_i32(a,uint32(l0)+16)
if uint32(X)<uint32(W){goto a
}
J=15
h: *_i32(a,uint32(l1))=J
a:m.G0=b+16
return
c:J=0
goto h
b:if s!=11{goto a
}
goto c
e:L= *_i32(a,uint32(l0)+4)
N=0
*_u8(a,uint32(L)+36)=uint8(N)
s=t
goto b
d:H= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(H)+36)=uint8(f)
if base.I32_extend8_s(f)<=0{s=G
goto b
}
I=f&255
if I!=0{goto i
}
j:Y= *_i32(a,uint32(l1))
s=Y
goto b
k:if D==65534{goto l
}
r=12
m: *_i32(a,uint32(l1))=r
G=r
goto d
g:v= *_i32(a,uint32(l0)+4)
i=int32(*_u8(a,uint32(v)+36))
if i!=0{goto n
}
U=Fn35072(m,l0,l1)
a=m.M
B= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(l1))
n=V
f=B-c
o=U
p=B
C=c
o:if 0<n{G=n
goto d
}
D=o&65535
if 65533<uint32(D){goto k
}
E= *_i32(a,uint32(l0)+16)
*_u16(a,uint32(E))=uint16(o)
*_i32(a,uint32(l0)+16)=E+2
q= *_i32(a,uint32(l0)+24)
if q!=0{goto p
}
q:F= *_i32(a,uint32(l0)+12)
if uint32(p)<uint32(F){h=F
c=p
goto f
}
goto a
n:e=base.I32_extend8_s(i)
if e!=0{goto r
}
s:j=b+13+e
w=3-e
x=h-c
if uint32(w)<uint32(x){goto t
}
d=x
u:if d!=0{goto v
}
w: *_i32(a,uint32(l0)+12)=d+j
*_i32(a,uint32(l0)+8)=b+13
Q=Fn35072(m,l0,l1)
a=m.M
*_i32(a,uint32(l0)+12)=h
R= *_i32(a,uint32(l0)+8)
y=c+(R-j)
*_i32(a,uint32(l0)+8)=y
k=d+i
l= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(l1))
if z==11{goto x
}
T=0
*_u8(a,uint32(l)+36)=uint8(T)
n=z
f=k
o=Q
p=y
C=b+13
goto o
r:base.MemoryCopy(m,b+13,v+37,e)
goto s
t:d=w
goto u
v:base.MemoryCopy(m,j,c,d)
goto w
x: *_u8(a,uint32(l)+36)=uint8(k)
A=base.I32_extend8_s(k)
if A!=0{goto y
}
z:S= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+8)=S
goto c
y:base.MemoryCopy(m,l+37,b+13,A)
goto z
p: *_i32(a,uint32(q))=c-g
*_i32(a,uint32(l0)+24)=q+4
goto q
l:r=10
goto m
i:base.MemoryCopy(m,H+37,C,I)
goto j
}
func Fn35216(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var as,b,d,at,au,av,I,J,aw,h,ax,c,K,ay,az,aA int32
var i,aB,L,aC,aD,N,O,P,w,e,x,j,Q,y,R,S int32
var n,o,T,U,aE,p,V,z,W,X,A,f,B,k,Y,C int32
var Z,aa,q,r,ab,ac,aF,ad,aG,D,aH,ae,af,ag,E,g int32
var F,l,ah,G,ai,aj,s,t,ak,al,aI,u,aJ,aK,am,an int32
var v,aL,aM,aN,aO,aP,aQ,ao,aR,aS,aT,ap,aU,H,aV,aW int32
var aX,aY,aq,aZ,a0,a1,a2,a3,a4,a5,a6,a7 int32
var ar int64
_,_,_,_=az,aO,aS,a4
as= *_i32(a,uint32(l1))
if 0<as{goto e
}
b=l0+80
l:d= *_i32(a,uint32(l0)+4)
if d==0{goto e
}
at= *_i32(a,uint32(l0)+24)
if at==d{goto m
}
I=58
J=Fn37989(m,d,I)
a=m.M
aw=int32(*_u8(a,uint32(J)))
if aw==I{goto n
}
h=0
o: *_i32(a,uint32(l0)+4)=h
if h==0{goto p
}
*_i32(a,uint32(l0)+4)=h+1
c=h-d
i:if c==0{goto j
}
K=0
*_i32(a,uint32(l0)+132)=K
ay= *_i32(a,uint32(l0)+80)
*_u8(a,uint32(ay))=uint8(K)
az=Fn34270(m,b,d,c,l1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
i= *_i32(a,uint32(l0)+80)
aB=Fn37997(m,i)
a=m.M
L=Fn37984(m,i,47,aB+1)
a=m.M
aC=base.B2i32(c<4)
if c<4{goto b
}
aD=int32(*_u8(a,uint32(l0)+192))
if aD==0{goto b
}
N=i+c-4
O= *_i32(a,uint32(l0)+12)
P=int32(*_u8(a,uint32(N)))
if P==0{goto q
}
w=N+1
e=O
x=3
j=P
r:Q=int32(*_u8(a,uint32(e)))
if j!=Q{n=e
o=j
goto f
}
if Q==0{n=e
o=j
goto f
}
if x==0{n=e
o=j
goto f
}
y=1
R=e+y
S=int32(*_u8(a,uint32(w)))
if S!=0{w=w+y
e=R
x=x-y
j=S
goto r
}
n=R
o=0
f:T=n
U=o
s:aE=int32(*_u8(a,uint32(T)))
if U-aE!=0{goto b
}
if L!=0{goto t
}
p=i
u:V= *_i32(a,uint32(l0)+8)
z= *_i32(a,uint32(l0)+20)
if z==0{goto v
}
W=int32(*_u8(a,uint32(p)))
if W==0{goto w
}
X=1
A=p+X
f=V
B=z-X
k=W
x:Y=int32(*_u8(a,uint32(f)))
if k!=Y{q=f
r=k
goto g
}
if Y==0{q=f
r=k
goto g
}
if B==0{q=f
r=k
goto g
}
C=1
Z=f+C
aa=int32(*_u8(a,uint32(A)))
if aa!=0{A=A+C
f=Z
B=B-C
k=aa
goto x
}
q=Z
r=0
g:ab=q
ac=r
y:aF=int32(*_u8(a,uint32(ab)))
ad=ac-aF
z:if ad!=0{goto b
}
aG=Fn37997(m,p)
a=m.M
if aG==z+4{goto k
}
b:D=i+c
aH=int32(*_u8(a,uint32(D-1)))
if aH!=47{goto A
}
B:aQ= *_i32(a,uint32(l0)+136)
ao=1
aR= *_i32(a,uint32(l0)+188)
aS=Fn34270(m,b,aQ+ao,aR-ao,l1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
ap= *_i32(a,uint32(l0)+16)
if ap==0{goto k
}
if 5<=ap{goto C
}
D:ar= *_i64(a,uint32(l0)+12)
a4=Fn34270(m,b,base.I32_wrap_i64(ar),base.I32_wrap_i64(int64(uint64(ar)>>32)),l1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
k:a6= *_i32(a,uint32(b))
return a6
e:return 0
j:a7= *_i32(a,uint32(l0))
if a7!=0{goto l
}
goto e
m:au= *_i32(a,uint32(l0))
*_i32(a,uint32(l0)+4)=au
av=Fn37997(m,d)
a=m.M
c=av
goto i
n:h=J
goto o
p:ax=Fn37997(m,d)
a=m.M
c=ax
goto i
a:return 0
q:T=O
U=0
goto s
t:p=L+1
goto u
v:ad=0
goto z
w:ab=V
ac=0
goto y
A:if aC==0{goto E
}
F:u= *_i32(a,uint32(l0)+188)
if u==0{goto c
}
if c<=u{goto c
}
aJ= *_i32(a,uint32(l0)+136)
aK=Fn37990(m,D-u,aJ)
a=m.M
if aK!=0{goto c
}
am=c-u
an=0
if an<am{goto G
}
v=an
H:aL= *_i32(a,uint32(b)+52)
if v<aL{goto I
}
c:aO=Fn34273(m,b,47,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto B
E:ae=D-4
af=8527000
ag=int32(*_u8(a,uint32(ae)))
if ag==0{goto J
}
E=ae+1
g=af
F=3
l=ag
K:ah=int32(*_u8(a,uint32(g)))
if l!=ah{s=g
t=l
goto h
}
if ah==0{s=g
t=l
goto h
}
if F==0{s=g
t=l
goto h
}
G=1
ai=g+G
aj=int32(*_u8(a,uint32(E)))
if aj!=0{E=E+G
g=ai
F=F-G
l=aj
goto K
}
s=ai
t=0
h:ak=s
al=t
L:aI=int32(*_u8(a,uint32(ak)))
if al-aI==0{goto j
}
goto F
J:ak=af
al=0
goto L
G:v=am
goto H
I: *_i32(a,uint32(b)+52)=v
aM= *_i32(a,uint32(b))
aN=0
*_u8(a,uint32(aM+v))=uint8(aN)
goto c
C:aU= *_i32(a,uint32(l1))
if 0<aU{goto d
}
H= *_i32(a,uint32(b)+52)
if H<=0{goto d
}
aV= *_i32(a,uint32(b))
aW=int32(*_u8(a,uint32(aV+H-1)))
if aW==47{goto d
}
aX=Fn34269(m,b,H+2,0,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{goto d
}
aq= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=aq+1
aZ= *_i32(a,uint32(b))
a0=47
*_u8(a,uint32(aq+aZ))=uint8(a0)
a1= *_i32(a,uint32(b))
a2= *_i32(a,uint32(b)+52)
a3=0
*_u8(a,uint32(a1+a2))=uint8(a3)
d:goto D
}
func Fn35376(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,ah,j,ai,A,k,g,l,B,C,D,n,o,E,F,G int32
var c,p,H,b,aj,q,r,s,I,J,K,h,d,t,L,u int32
var v,N,O,P,Q,R,S,T,w,i,x,U,V,W,y,z int32
var X,Y,Z,aa,ab,ac,ad,ae,ak,af,al,ag,e int32
f=0
ah=m.G0
j=ah-16
m.G0=j
if l2&-3!=0{goto d
}
ai=int32(*_u8(a,uint32(l0)+8))
switch ai{case 0:goto e
case 1:goto f
default:}
if l4!=0{goto b
}
e=0
a:m.G0=j+16
return e&65535
b:ag=0
*_u8(a,uint32(l3))=uint8(ag)
e=ag
goto a
d:if l4!=0{goto b
}
e=0
goto a
f:O=l0+12
P=int32(*_u8(a,uint32(l0)+9))
Q=1
R=O+P<<(uint(Q)%32)
S=R+Q
T=int32(*_u8(a,uint32(R)))
if T==0{goto g
}
w=S
i=l3
x=l4
U=T
V=f
h:if x&65535!=0{goto i
}
y=i
z=0
j:X=1
Y=V+X
Z=int32(*_u8(a,uint32(w)))
aa=w+X
if Z!=0{w=aa
i=y
x=z
U=Z
V=Y
goto h
}
ab=y
ac=z
ad=aa
ae=Y
k:ak= *_i32(a,uint32(l0))
af=0
al=Fn35379(m,O,P,ad,l1-ak,j,af,af,ab,ac&65535)
a=m.M
e=al+ae
goto a
e:A=int32(*_u8(a,uint32(l0)+12))
if A==0{goto l
}
k=l0+13
g=l3
l=l4
B=A
C=f
m:if l&65535!=0{goto n
}
n=g
o=0
o:E=1
F=C+E
G=int32(*_u8(a,uint32(k)))
if G!=0{k=k+E
g=n
l=o
B=G
C=F
goto m
}
c=n
p=o
H=F
p:b=int32(*_u8(a,uint32(l0)+9))
if uint32(b)<uint32(p&65535){goto q
}
r:if b==0{goto c
}
q=p&65535
if b&1==0{goto s
}
r=b-1
if uint32(r)<uint32(q){goto t
}
u:J=int32(uint32(l1)>>4)
K=r
v:if b==1{goto c
}
h=J
d=K
w:if uint32(d-1)<uint32(q){goto x
}
y:u=d-2
if uint32(u)<uint32(q){goto z
}
A:if u!=0{h=int32(uint32(h)>>8)
d=u
goto w
}
c:e=b+H
goto a
l:c=l3
p=l4
H=f
goto p
n: *_u8(a,uint32(g))=uint8(B)
D=1
n=g+D
o=l-D
goto o
q:aj=0
*_u8(a,uint32(c+b))=uint8(aj)
goto r
s:J=l1
K=b
goto v
t:s=l1&15
if uint32(s)<10{goto B
}
I=s+55
C: *_u8(a,uint32(c+r))=uint8(I)
goto u
B:I=s|48
goto C
x:t=h&15
if uint32(t)<10{goto D
}
L=t+55
E: *_u8(a,uint32(c+d-1))=uint8(L)
goto y
D:L=t|48
goto E
z:v=int32(uint32(h)>>4)&15
if uint32(v)<10{goto F
}
N=v+55
G: *_u8(a,uint32(c+d-2))=uint8(N)
goto A
F:N=v|48
goto G
g:ab=l3
ac=l4
ad=S
ae=f
goto k
i: *_u8(a,uint32(i))=uint8(U)
W=1
y=i+W
z=x-W
goto j
}
func Fn35686(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,C,b,l,w,D,x,E,F,G,y,H,I,J,K,d int32
var z,L,N,O,P,Q,R,S,T,U,V,A,e,n,W,f int32
var X,g,Y,Z,o,p,q,aa,ab,ac,h,r,ad,i,ae,j int32
var af,ag,s,t,ah,ai,aj,k,u,ak,c,al,am,an,ao,ap int32
var B int64
_,_,_,_,_=E,T,Z,ag,ao
v=0
C=m.G0
b=C-96
m.G0=b
*_i32(a,uint32(b)+92)=v
l=b+80
w=8708758
*_i32(a,uint32(l))=w
D=Fn37997(m,w)
a=m.M
*_i32(a,uint32(l)+4)=D
x=0
*_i32(a,uint32(l0)+52)=x
*_i32(a,uint32(l0)+4)=40
*_i32(a,uint32(l0))=l0+9
*_u16(a,uint32(l0)+8)=uint16(x)
B= *_i64(a,uint32(l))
E=Fn34270(m,l0,base.I32_wrap_i64(B),base.I32_wrap_i64(int64(uint64(B)>>32)),b+92)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l2)+52)
if G!=0{goto d
}
e:ac= *_i32(a,uint32(l1))
h=26263824
r=26272352
f:ad=base.I32_div_s((r-h)>>2,int32(4))
i=h+ad<<3
ae= *_i32(a,uint32(i))
j=Fn37990(m,ac,ae+26258912)
a=m.M
if j==0{goto g
}
ag=base.B2i32(j<0)
if j<0{goto h
}
s=i+8
i:if j<0{goto j
}
t=r
k:if uint32(s)<uint32(t){h=s
r=t
goto f
}
b:m.G0=b+96
return
a:return
c:u=0
*_i32(a,uint32(l0)+52)=u
ak= *_i32(a,uint32(l0))
*_u8(a,uint32(ak))=uint8(u)
c=b+8
*_i32(a,uint32(c))=k
if k==u{goto l
}
al=Fn37997(m,k)
a=m.M
*_i32(a,uint32(c)+4)=al
m:am= *_i32(a,uint32(c))
an= *_i32(a,uint32(c)+4)
ao=Fn34270(m,l0,am,an,b+92)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
n:ah=int32(*_u8(a,uint32(b)+32))
if ah==0{goto b
}
ai= *_i32(a,uint32(b)+24)
Fn34280(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
d:y=0
*_i32(a,uint32(b)+76)=y
*_i32(a,uint32(b)+28)=40
*_u16(a,uint32(b)+32)=uint16(y)
*_i32(a,uint32(b)+24)=b+33
H= *_i32(a,uint32(l1))
I= *_i32(a,uint32(l1)+52)
J=Fn34270(m,b+24,H,I,b+92)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=b+16
z=9155648
*_i32(a,uint32(d))=z
L=Fn37997(m,z)
a=m.M
*_i32(a,uint32(d)+4)=L
N= *_i32(a,uint32(d))
O= *_i32(a,uint32(d)+4)
P=Fn34270(m,J,N,O,b+92)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l2))
S= *_i32(a,uint32(l2)+52)
T=Fn34270(m,P,R,S,b+92)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+92)
if 0<V{goto n
}
A= *_i32(a,uint32(b)+24)
e=26263824
n=26272352
o:W=base.I32_div_s((n-e)>>2,int32(4))
f=e+W<<3
X= *_i32(a,uint32(f))
g=Fn37990(m,A,X+26258912)
a=m.M
if g==0{goto p
}
Z=base.B2i32(g<0)
if g<0{goto q
}
o=f+8
r:if g<0{goto s
}
p=n
t:if uint32(o)<uint32(p){e=o
n=p
goto o
}
q=v
u:aa=int32(*_u8(a,uint32(b)+32))
if aa!=0{goto v
}
w:if q!=0{k=q
goto c
}
goto e
p:Y= *_i32(a,uint32(f)+4)
q=Y+26263232
goto u
q:o=e
goto r
s:p=f
goto t
v:Fn34280(m,A)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto w
g:af= *_i32(a,uint32(i)+4)
k=af+26263232
goto c
h:s=h
goto i
j:t=i
goto k
l: *_i32(a,uint32(c)+4)=0
goto m
}
func Fn35845(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,c,n,g,o,p,q,r,s,t,d,u,h,v,w,x int32
var i,y,z,A,j,B,C,e,D,E,b,F,G,H,I,J int32
var K,k,f,L,N int32
l= *_i32(a,uint32(l0)+4)
if l!=0{c= *_i32(a,uint32(l0))
if uint32(l1)<=55295{n=int32(*_u16(a,uint32(c+int32(uint32(l1)>>4)&268435454)))
d=l1&31+n<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{g=640
}else{g=0
}
o=int32(*_u16(a,uint32(c+g+int32(uint32(l1)>>4)&268435454)))
d=l1&31+o<<2
}else{if 1114112<=uint32(l1){p= *_i32(a,uint32(l0)+12)
d=p+128
}else{q= *_i32(a,uint32(l0)+32)
if q<=l1{r= *_i32(a,uint32(l0)+36)
d=r
}else{s=int32(*_u16(a,uint32(c+int32(uint32(l1)>>10)&4194302)+uint32(_consts[219])))
t=int32(*_u16(a,uint32(c+int32(uint32(l1)>>4)&126+s<<1)))
d=l1&31+t<<2
}
}
}
}
u=int32(*_u16(a,uint32(c+d<<1)))
return u
}
h= *_i32(a,uint32(l0)+8)
if h!=0{if uint32(l1)<=55295{v= *_i32(a,uint32(l0))
w=int32(*_u16(a,uint32(v+int32(uint32(l1)>>4)&268435454)))
e=l1&31+w<<2
}else{if uint32(l1)<=65535{x= *_i32(a,uint32(l0))
if uint32(l1)<56320{i=640
}else{i=0
}
y=int32(*_u16(a,uint32(x+i+int32(uint32(l1)>>4)&268435454)))
e=l1&31+y<<2
}else{if 1114111<uint32(l1){e=128
}else{z= *_i32(a,uint32(l0)+32)
if z<=l1{A= *_i32(a,uint32(l0)+36)
e=A
}else{j= *_i32(a,uint32(l0))
B=int32(*_u16(a,uint32(j+int32(uint32(l1)>>10)&4194302)+uint32(_consts[219])))
C=int32(*_u16(a,uint32(j+int32(uint32(l1)>>4)&126+B<<1)))
e=l1&31+C<<2
}
}
}
}
D= *_i32(a,uint32(h+e<<2))
return D
}
if 1114112<=uint32(l1){E= *_i32(a,uint32(l0)+28)
return E
}
b= *_i32(a,uint32(l0)+52)
F= *_i32(a,uint32(b)+uint32(_consts[220]))
if F<=l1{G= *_i32(a,uint32(b)+uint32(_consts[221]))
H= *_i32(a,uint32(b)+uint32(_consts[222]))
I= *_i32(a,uint32(G+H<<2-16))
return I
}
J= *_i32(a,uint32(b)+uint32(_consts[221]))
if l1&2096128==55296{k=int32(uint32(l1)>>5)+320
}else{K= *_i32(a,uint32(b+int32(uint32(l1)>>9)&8388604))
k=K+int32(uint32(l1)>>5)&63
}
f=2
L= *_i32(a,uint32(b+k<<(uint(f)%32)+2176))
N= *_i32(a,uint32(J+L<<(uint(f)%32)+l1&31<<(uint(f)%32)))
return N
}
func Fn36286(m*base.Module)int32{a:=m.M
var J,b,h,i,K,L,d,j,N,k,l,O,P,e,n,Q int32
var o,p,R,S,f,q,T,r,s,U,V,t,W,u,v,X int32
var Y,g,w,Z,x,y,aa,ab,z,A,ac,B,C,ad,ae,D int32
var E,af,F,G,ag,ah,H,I,ai,c int32
J=m.G0
b=J-48
m.G0=b
h=27952672
i=9262921
K=Fn36244(m,h,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=0
j=Fn36130(m,h,i,K+9262921,1,23165,d,d,d,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if j<0{c=j
goto b
}
k=27952672
l=9276992
O=Fn36244(m,k,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=0
n=Fn36130(m,k,l,O+9276992,1,23166,e,e,e,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if n<0{c=n
goto b
}
o=27952672
p=9239261
R=Fn36244(m,o,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=0
q=Fn36130(m,o,p,R+9239261,1,23167,f,f,f,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if q<0{c=q
goto b
}
*_i32(a,uint32(b))=88
*_i64(a,uint32(b)+32)=8589934609
r=27952672
s=9176236
U=Fn36244(m,r,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
t=Fn36130(m,r,s,U+9176236,3,23168,2,b+32,1,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if t<0{c=t
goto b
}
*_i32(a,uint32(b))= -3
*_i32(a,uint32(b)+32)=1
u=27952672
v=9228676
X=Fn36244(m,u,v)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
g=1
w=Fn36130(m,u,v,X+9228676,g,23169,g,b+32,g,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if w<0{c=w
goto b
}
*_i32(a,uint32(b))=62
*_i32(a,uint32(b)+32)=2
x=27952672
y=9187542
aa=Fn36244(m,x,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
z=1
A=Fn36130(m,x,y,aa+9187542,3,23170,z,b+32,z,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if A<0{c=A
goto b
}
*_i32(a,uint32(b))=62
*_i32(a,uint32(b)+32)=2
B=27952672
C=9187286
ad=Fn36244(m,B,C)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
D=1
E=Fn36130(m,B,C,ad+9187286,3,23171,D,b+32,D,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if E<0{c=E
goto b
}
*_i32(a,uint32(b)+40)=17
*_i64(a,uint32(b)+32)=17179869201
F=27952672
G=9238536
ag=Fn36244(m,F,G)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
H=0
I=Fn36130(m,F,G,ag+9238536,1,23172,3,b+32,H,H)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c=I&(I>>31)
b:m.G0=b+48
return c
a:return 0
}
func Fn36304(m*base.Module)int32{a:=m.M
var J,b,h,i,K,L,d,j,N,k,l,O,P,e,n,Q int32
var o,p,R,S,f,q,T,r,s,U,V,t,W,u,v,X int32
var Y,g,w,Z,x,y,aa,ab,z,A,ac,B,C,ad,ae,D int32
var E,af,F,G,ag,ah,H,I,ai,c int32
J=m.G0
b=J-48
m.G0=b
h=27952848
i=26579648
K=Fn36244(m,h,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=0
j=Fn36130(m,h,i,K+26579648,1,23165,d,d,d,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if j<0{c=j
goto b
}
k=27952848
l=26579659
O=Fn36244(m,k,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=0
n=Fn36130(m,k,l,O+26579659,1,23166,e,e,e,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if n<0{c=n
goto b
}
o=27952848
p=26579678
R=Fn36244(m,o,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=0
q=Fn36130(m,o,p,R+26579678,1,23167,f,f,f,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if q<0{c=q
goto b
}
*_i32(a,uint32(b))=88
*_i64(a,uint32(b)+32)=8589934609
r=27952848
s=26579689
U=Fn36244(m,r,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
t=Fn36130(m,r,s,U+26579689,3,23168,2,b+32,1,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if t<0{c=t
goto b
}
*_i32(a,uint32(b))= -3
*_i32(a,uint32(b)+32)=1
u=27952848
v=26579698
X=Fn36244(m,u,v)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
g=1
w=Fn36130(m,u,v,X+26579698,g,23169,g,b+32,g,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if w<0{c=w
goto b
}
*_i32(a,uint32(b))=62
*_i32(a,uint32(b)+32)=2
x=27952848
y=26579711
aa=Fn36244(m,x,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
z=1
A=Fn36130(m,x,y,aa+26579711,3,23170,z,b+32,z,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if A<0{c=A
goto b
}
*_i32(a,uint32(b))=62
*_i32(a,uint32(b)+32)=2
B=27952848
C=26579724
ad=Fn36244(m,B,C)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
D=1
E=Fn36130(m,B,C,ad+26579724,3,23171,D,b+32,D,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if E<0{c=E
goto b
}
*_i32(a,uint32(b)+40)=17
*_i64(a,uint32(b)+32)=17179869201
F=27952848
G=26579749
ag=Fn36244(m,F,G)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
H=0
I=Fn36130(m,F,G,ag+26579749,1,23172,3,b+32,H,H)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c=I&(I>>31)
b:m.G0=b+48
return c
a:return 0
}
func Fn36313(m*base.Module)int32{a:=m.M
var J,b,h,i,K,L,d,j,N,k,l,O,P,e,n,Q int32
var o,p,R,S,f,q,T,r,s,U,V,t,W,u,v,X int32
var Y,g,w,Z,x,y,aa,ab,z,A,ac,B,C,ad,ae,D int32
var E,af,F,G,ag,ah,H,I,ai,c int32
J=m.G0
b=J-48
m.G0=b
h=27952936
i=26580784
K=Fn36244(m,h,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=0
j=Fn36130(m,h,i,K+26580784,1,23165,d,d,d,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if j<0{c=j
goto b
}
k=27952936
l=26580795
O=Fn36244(m,k,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=0
n=Fn36130(m,k,l,O+26580795,1,23166,e,e,e,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if n<0{c=n
goto b
}
o=27952936
p=26580814
R=Fn36244(m,o,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=0
q=Fn36130(m,o,p,R+26580814,1,23167,f,f,f,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if q<0{c=q
goto b
}
*_i32(a,uint32(b))=88
*_i64(a,uint32(b)+32)=8589934609
r=27952936
s=26580825
U=Fn36244(m,r,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
t=Fn36130(m,r,s,U+26580825,3,23168,2,b+32,1,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if t<0{c=t
goto b
}
*_i32(a,uint32(b))= -3
*_i32(a,uint32(b)+32)=1
u=27952936
v=26580834
X=Fn36244(m,u,v)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
g=1
w=Fn36130(m,u,v,X+26580834,g,23169,g,b+32,g,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if w<0{c=w
goto b
}
*_i32(a,uint32(b))=62
*_i32(a,uint32(b)+32)=2
x=27952936
y=26580847
aa=Fn36244(m,x,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
z=1
A=Fn36130(m,x,y,aa+26580847,3,23170,z,b+32,z,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if A<0{c=A
goto b
}
*_i32(a,uint32(b))=62
*_i32(a,uint32(b)+32)=2
B=27952936
C=26580860
ad=Fn36244(m,B,C)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
D=1
E=Fn36130(m,B,C,ad+26580860,3,23171,D,b+32,D,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if E<0{c=E
goto b
}
*_i32(a,uint32(b)+40)=17
*_i64(a,uint32(b)+32)=17179869201
F=27952936
G=26580885
ag=Fn36244(m,F,G)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
H=0
I=Fn36130(m,F,G,ag+26580885,1,23172,3,b+32,H,H)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c=I&(I>>31)
b:m.G0=b+48
return c
a:return 0
}
func Fn37281(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,N,O,P,f,Q,R,d,S,T,U,w,x,V,W,X int32
var Y,Z,e,aa,b,ab,y,g,z,ac,h,n,A,ad,k,ae int32
var B,af,o,p,q,r,C,ag,D,i,E,j,F,s,G,ah int32
var H,l,I,t,u,ai,aj,ak,v,al,am,J,an,K,c,ao int32
var ap,aq,ar,as,at int32
L=m.G0
N=m.G4
if L-N<65536{goto i
}
O=m.G0
m.G0=O-32
if l1!=2{goto j
}
f=Fn16153(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0)+8)
if R!=0{goto d
}
d=Fn16153(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0)+8)
if T!=0{goto k
}
if f==0{goto h
}
w= *_i32(a,uint32(f))
if w==0{goto h
}
x= *_i32(a,uint32(f)+8)
if x!=0{goto l
}
h:V=Fn16165(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn16145(m,l0,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn16157(m,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e:at=m.G0
m.G0=at+32
return
i:base.Wasm_trap_unreachable()
for{}
d:goto e
j:Fn16139(m,l0,12)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if l0==0{goto d
}
*_i32(a,uint32(l0)+8)=12
goto e
a:return
k:Fn16157(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto e
l:if w<=0{goto m
}
Z= *_i32(a,uint32(x))
e=Z
n:if e==0{c=d
goto b
}
aa= *(*int32)(unsafe.Add(a,_consts[149]))
b=m.T0[aa].(func(*base.Module,int32)int32)(m,12)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if b!=0{goto o
}
K=0
p:c=K
b:Fn16157(m,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn16157(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn16165(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn16145(m,l0,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto d
m:e=0
goto n
o:y=0
*_i32(a,uint32(b)+8)=y
*_i64(a,uint32(b))=0
if d==y{c=b
goto b
}
g= *_i32(a,uint32(d))
if g==0{c=b
goto b
}
z= *_i32(a,uint32(d)+8)
if z==0{c=b
goto b
}
ac= *_i32(a,uint32(e)+4)
if ac!=18{goto q
}
if g<=0{c=b
goto b
}
h=g
n=0
A=0
r:ad= *_i32(a,uint32(d)+8)
k= *_i32(a,uint32(ad+n))
ae= *_i32(a,uint32(k)+4)
if ae!=18{j=h
goto f
}
if k==e{l=h
goto g
}
B= *_i32(a,uint32(e))
if B==0{j=h
goto f
}
af= *_i32(a,uint32(k))
if af!=B{j=h
goto f
}
o= *_i32(a,uint32(e)+12)
p= *_i32(a,uint32(k)+12)
if o==p{goto s
}
if o==0{goto t
}
if p==0{goto u
}
q=o
r=p
v:C=int32(*_u8(a,uint32(q)))
ag=int32(*_u8(a,uint32(r)))
if C!=ag{goto w
}
D=1
if C!=0{q=q+D
r=r+D
goto v
}
i=1
c:E= *_i32(a,uint32(d))
if i!=0{l=E
goto g
}
j=E
f:F=A+1
if F<j{h=j
n=n+4
A=F
goto r
}
c=b
goto b
g:if l<=0{c=b
goto b
}
I=0
t=I
u=I
x:ai= *_i32(a,uint32(d))
if t<ai{goto y
}
v=0
z:if v==e{c=b
goto b
}
al=Fn16161(m,b,v)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al<0{goto A
}
J=t+1
if l!=J{t=J
u=u+4
goto x
}
c=b
goto b
B:s=z
G=g
C:ah= *_i32(a,uint32(s))
if ah==e{l=g
goto g
}
H=G-1
if H!=0{s=s+4
G=H
goto C
}
c=b
goto b
q:if 0<g{goto B
}
c=b
goto b
s:i=1
goto c
t:i=0
goto c
u:i=0
goto c
w:i=0
goto c
A:Fn16157(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
K=0
goto p
y:aj= *_i32(a,uint32(d)+8)
ak= *_i32(a,uint32(aj+u))
v=ak
goto z
}
func Fn37651(m*base.Module,l0 int32,l1 int32){a:=m.M
var jc,jd,fj,je,fk,o,p,b,ge,gf,av,e7,eh,q,r,s int32
var gg,am,e8,dp,t,u,v,aw,fl,gh,gi,b0,gj,ax,fm,gk int32
var b1,gl,ay,fn,gm,b2,gn,az,fo,gp,b3,gq,aA,fp,gr,b4 int32
var gs,aB,fq,gt,b5,gu,aC,fr,gv,b6,gw,aD,fs,gx,b7,gy int32
var aE,ft,gz,b8,gA,aF,fu,gB,b9,gC,aG,fv,gD,ca,gE,aH int32
var fw,gF,cb,gG,aI,fx,gH,cc,gI,dj,fy,gJ,dq,gK,ei,fz int32
var gL,ej,gM,aJ,an,gN,dr,e9,k,gO,ek,fa,el,em,ds,dt int32
var du,aK,dv,dw,aL,en,eo,ep,eq,gP,er,es,gQ,w,c,x int32
var y,d,z,aM,gR,jf,A,B,C,gS,D,aN,dx,jg,cd,gT int32
var aO,dy,jh,ce,gU,aP,dz,ji,cf,gV,aQ,dA,jj,cg,gW,aR int32
var dB,jk,ch,gX,aS,dC,jl,ci,gY,aT,dD,jm,cj,gZ,aU,dE int32
var jn,ck,g0,aV,et,jo,cl,g1,aW,eu,jp,cm,g2,aX,ev,jq int32
var cn,g3,aY,ew,jr,co,g4,ao,ex,js,aZ,g5,cp,g6,jt,dk int32
var g7,dF,g8,ju,dG,g9,ha,hb,hc,hd,ey,jv,fA,E,F,e int32
var he,hf,a0,fb,ez,G,H,I,hg,ap,fc,dH,J,K,L,a1 int32
var fB,hh,hi,cq,hj,a2,fC,hk,cr,hl,a3,fD,hm,cs,hn,a4 int32
var fE,ho,ct,hp,a5,fF,hq,cu,hr,a6,fG,hs,cv,ht,a7,fH int32
var hu,cw,hv,a8,fI,hw,cx,hx,a9,fJ,hy,cy,hz,ba,fK,hA int32
var cz,hB,bb,fL,hC,cA,hD,bc,fM,hE,cB,hF,bd,fN,hG,cC int32
var hH,dl,fO,hI,dI,hJ,eA,fP,hK,eB,hL,be,aq,hM,dJ,fd int32
var l,hN,eC,fe,eD,eE,dK,dL,dM,bf,dN,dO,bg,eF,eG,eH int32
var eI,hO,eJ,eK,hP,N,f,O,P,g,Q,bh,hQ,jw,R,S int32
var T,hR,U,bi,dP,jx,cD,hS,bj,dQ,jy,cE,hT,bk,dR,jz int32
var cF,hU,bl,dS,jA,cG,hV,bm,dT,jB,cH,hW,bn,dU,jC,cI int32
var hX,bo,dV,jD,cJ,hY,bp,dW,jE,cK,hZ,bq,eL,jF,cL,h0 int32
var br,eM,jG,cM,h1,bs,eN,jH,cN,h2,bt,eO,jI,cO,h3,ar int32
var eP,jJ,bu,h4,cP,h5,jK,dm,h6,dX,h7,jL,dY,h8,h9,ia int32
var ib,fQ,V,W,h,ic,id,bv,ff,eQ,X,Y,Z,ie,as,fg int32
var dZ,aa,ab,ac,bw,fR,ig,ih,cQ,ii,bx,fS,ij,cR,ik,by int32
var fT,il,cS,im,bz,fU,in,cT,io,bA,fV,ip,cU,iq,bB,fW int32
var ir,cV,is,bC,fX,it,cW,iu,bD,fY,iv,cX,iw,bE,fZ,ix int32
var cY,iy,bF,f0,iz,cZ,iA,bG,f1,iB,c0,iC,bH,f2,iD,c1 int32
var iE,bI,f3,iF,c2,iG,dn,f4,iH,d0,iI,eR,f5,iJ,eS,iK int32
var bJ,at,iL,d1,fh,n,iM,eT,fi,eU,eV,d2,d3,d4,bK,d5 int32
var d6,bL,eW,eX,eY,eZ,iN,e0,e1,iO,ad,i,ae,af,j,ag int32
var bM,iP,jM,ah,ai,aj,iQ,ak,bN,d7,jN,c3,iR,bO,d8,jO int32
var c4,iS,bP,d9,jP,c5,iT,bQ,ea,jQ,c6,iU,bR,eb,jR,c7 int32
var iV,bS,ec,jS,c8,iW,bT,ed,jT,c9,iX,bU,ee,jU,da,iY int32
var bV,e2,jV,db,iZ,bW,e3,jW,dc,i0,bX,e4,jX,dd,i1,bY int32
var e5,jY,de,i2,au,e6,jZ,bZ,i3,df,i4,j0,do,i5,ef,i6 int32
var j1,eg,i7,i8,i9,ja,f6,dg,dh,al,f7,f8,f9,ga,gb,gc int32
var gd int32
var j2,di,jb int64
switch l1-1{case 0:goto c
default:case 3:goto d
case 9:goto e
}
f:return
e:jd= *_i32(a,uint32(l0)+96)
fj=jd&63
je=128
*_u8(a,uint32(l0+fj))=uint8(je)
switch fj-55{case 0:goto a
default:hd=fj+1
case 8:goto g
}
h:ey=hd
b:jv=0
*_u8(a,uint32(l0+ey))=uint8(jv)
switch ey-55{case 0:goto a
default:ey=ey+1
goto b
case 8:goto i
}
d:j2= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0))=j2
return
c:jc= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0))=jc
return
a:di= *_i64(a,uint32(l0)+96)
jb=di<<3
*_i64(a,uint32(l0)+96)=jb
*_i64(a,uint32(l0)+56)=di<<43&71776119061217280|di<<59|(di<<27&280375465082880|di<<11&1095216660480)|(int64(uint64(di)>>5)&4278190080|int64(uint64(di)>>21)&16711680|(int64(uint64(di)>>37)&65280|int64(uint64(jb)>>56)))
fQ= *_i32(a,uint32(l0))
V=16
W= -16711936
h=8
ic=int32(uint32((fQ^base.I32_rotr(fQ,V))&W)>>(uint(h)%32))^base.I32_rotr(fQ,h)
id= *_i32(a,uint32(l0)+92)
bv= *_i32(a,uint32(l0)+80)
ff= *_i32(a,uint32(l0)+88)
eQ= *_i32(a,uint32(l0)+84)
X=18
Y=27
Z=26
ie=ic+(id+(bv&(ff^eQ)^ff)+base.I32_rotl(base.I32_rotl(base.I32_rotl(bv,X)^bv,Y)^bv,Z))+1116352408
as= *_i32(a,uint32(l0)+64)
fg= *_i32(a,uint32(l0)+72)
dZ= *_i32(a,uint32(l0)+68)
aa=23
ab=21
ac=30
bw=ie+(as&(fg^dZ)+dZ&fg+base.I32_rotl(base.I32_rotl(base.I32_rotl(as,aa)^as,ab)^as,ac))
fR= *_i32(a,uint32(l0)+4)
ig=int32(uint32((fR^base.I32_rotr(fR,V))&W)>>(uint(h)%32))^base.I32_rotr(fR,h)
ih= *_i32(a,uint32(l0)+76)
cQ=ie+ih
ii=ff+ig+(cQ&(bv^eQ)^eQ)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cQ,X)^cQ,Y)^cQ,Z)+1899447441
bx=bw&(as^dZ)+as&dZ+base.I32_rotl(base.I32_rotl(base.I32_rotl(bw,aa)^bw,ab)^bw,ac)+ii
fS= *_i32(a,uint32(l0)+8)
ij=int32(uint32((fS^base.I32_rotr(fS,V))&W)>>(uint(h)%32))^base.I32_rotr(fS,h)
cR=ii+fg
ik=eQ+ij+(cR&(cQ^bv)^bv)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cR,X)^cR,Y)^cR,Z)-1245643825
by=bx&(bw^as)+bw&as+base.I32_rotl(base.I32_rotl(base.I32_rotl(bx,aa)^bx,ab)^bx,ac)+ik
fT= *_i32(a,uint32(l0)+12)
il=int32(uint32((fT^base.I32_rotr(fT,V))&W)>>(uint(h)%32))^base.I32_rotr(fT,h)
cS=ik+dZ
im=bv+il+(cS&(cR^cQ)^cQ)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cS,X)^cS,Y)^cS,Z)-373957723
bz=by&(bx^bw)+bx&bw+base.I32_rotl(base.I32_rotl(base.I32_rotl(by,aa)^by,ab)^by,ac)+im
fU= *_i32(a,uint32(l0)+16)
in=int32(uint32((fU^base.I32_rotr(fU,V))&W)>>(uint(h)%32))^base.I32_rotr(fU,h)
cT=im+as
io=in+cQ+(cT&(cR^cS)^cR)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cT,X)^cT,Y)^cT,Z)+961987163
bA=bz&(bx^by)+bx&by+base.I32_rotl(base.I32_rotl(base.I32_rotl(bz,aa)^bz,ab)^bz,ac)+io
fV= *_i32(a,uint32(l0)+20)
ip=int32(uint32((fV^base.I32_rotr(fV,V))&W)>>(uint(h)%32))^base.I32_rotr(fV,h)
cU=bw+io
iq=ip+cR+(cU&(cS^cT)^cS)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cU,X)^cU,Y)^cU,Z)+1508970993
bB=bA&(by^bz)+by&bz+base.I32_rotl(base.I32_rotl(base.I32_rotl(bA,aa)^bA,ab)^bA,ac)+iq
fW= *_i32(a,uint32(l0)+24)
ir=int32(uint32((fW^base.I32_rotr(fW,V))&W)>>(uint(h)%32))^base.I32_rotr(fW,h)
cV=bx+iq
is=ir+cS+(cV&(cU^cT)^cT)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cV,X)^cV,Y)^cV,Z)-1841331548
bC=bB&(bA^bz)+bA&bz+base.I32_rotl(base.I32_rotl(base.I32_rotl(bB,aa)^bB,ab)^bB,ac)+is
fX= *_i32(a,uint32(l0)+28)
it=int32(uint32((fX^base.I32_rotr(fX,V))&W)>>(uint(h)%32))^base.I32_rotr(fX,h)
cW=by+is
iu=it+cT+(cW&(cU^cV)^cU)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cW,X)^cW,Y)^cW,Z)-1424204075
bD=bC&(bA^bB)+bA&bB+base.I32_rotl(base.I32_rotl(base.I32_rotl(bC,aa)^bC,ab)^bC,ac)+iu
fY= *_i32(a,uint32(l0)+32)
iv=int32(uint32((fY^base.I32_rotr(fY,V))&W)>>(uint(h)%32))^base.I32_rotr(fY,h)
cX=bz+iu
iw=iv+cU+(cX&(cV^cW)^cV)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cX,X)^cX,Y)^cX,Z)-670586216
bE=bD&(bC^bB)+bC&bB+base.I32_rotl(base.I32_rotl(base.I32_rotl(bD,aa)^bD,ab)^bD,ac)+iw
fZ= *_i32(a,uint32(l0)+36)
ix=int32(uint32((fZ^base.I32_rotr(fZ,V))&W)>>(uint(h)%32))^base.I32_rotr(fZ,h)
cY=bA+iw
iy=ix+cV+(cY&(cX^cW)^cW)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cY,X)^cY,Y)^cY,Z)+310598401
bF=bE&(bC^bD)+bC&bD+base.I32_rotl(base.I32_rotl(base.I32_rotl(bE,aa)^bE,ab)^bE,ac)+iy
f0= *_i32(a,uint32(l0)+40)
iz=int32(uint32((f0^base.I32_rotr(f0,V))&W)>>(uint(h)%32))^base.I32_rotr(f0,h)
cZ=bB+iy
iA=iz+cW+(cZ&(cX^cY)^cX)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cZ,X)^cZ,Y)^cZ,Z)+607225278
bG=bF&(bD^bE)+bD&bE+base.I32_rotl(base.I32_rotl(base.I32_rotl(bF,aa)^bF,ab)^bF,ac)+iA
f1= *_i32(a,uint32(l0)+44)
iB=int32(uint32((f1^base.I32_rotr(f1,V))&W)>>(uint(h)%32))^base.I32_rotr(f1,h)
c0=bC+iA
iC=iB+cX+(c0&(cY^cZ)^cY)+base.I32_rotl(base.I32_rotl(base.I32_rotl(c0,X)^c0,Y)^c0,Z)+1426881987
bH=bG&(bF^bE)+bF&bE+base.I32_rotl(base.I32_rotl(base.I32_rotl(bG,aa)^bG,ab)^bG,ac)+iC
f2= *_i32(a,uint32(l0)+48)
iD=int32(uint32((f2^base.I32_rotr(f2,V))&W)>>(uint(h)%32))^base.I32_rotr(f2,h)
c1=bD+iC
iE=iD+cY+(c1&(c0^cZ)^cZ)+base.I32_rotl(base.I32_rotl(base.I32_rotl(c1,X)^c1,Y)^c1,Z)+1925078388
bI=bH&(bF^bG)+bF&bG+base.I32_rotl(base.I32_rotl(base.I32_rotl(bH,aa)^bH,ab)^bH,ac)+iE
f3= *_i32(a,uint32(l0)+52)
iF=int32(uint32((f3^base.I32_rotr(f3,V))&W)>>(uint(h)%32))^base.I32_rotr(f3,h)
c2=bE+iE
iG=iF+cZ+(c2&(c0^c1)^c0)+base.I32_rotl(base.I32_rotl(base.I32_rotl(c2,X)^c2,Y)^c2,Z)-2132889090
dn=bI&(bH^bG)+bH&bG+base.I32_rotl(base.I32_rotl(base.I32_rotl(bI,aa)^bI,ab)^bI,ac)+iG
f4= *_i32(a,uint32(l0)+56)
iH=int32(uint32((f4^base.I32_rotr(f4,V))&W)>>(uint(h)%32))^base.I32_rotr(f4,h)
d0=bF+iG
iI=iH+c0+(d0&(c2^c1)^c1)+base.I32_rotl(base.I32_rotl(base.I32_rotl(d0,X)^d0,Y)^d0,Z)-1680079193
eR=dn&(bH^bI)+bH&bI+base.I32_rotl(base.I32_rotl(base.I32_rotl(dn,aa)^dn,ab)^dn,ac)+iI
f5= *_i32(a,uint32(l0)+60)
iJ=int32(uint32((f5^base.I32_rotr(f5,V))&W)>>(uint(h)%32))^base.I32_rotr(f5,h)
eS=bG+iI
iK=iJ+c1+(eS&(c2^d0)^c2)+base.I32_rotl(base.I32_rotl(base.I32_rotl(eS,X)^eS,Y)^eS,Z)-1046744716
bJ=bH+iK
at=eR&(bI^dn)+bI&dn+base.I32_rotl(base.I32_rotl(base.I32_rotl(eR,aa)^eR,ab)^eR,ac)+iK
iL=bI
d1=eR
fh=dn
n=26772960
iM=c2
eT=eS
fi=d0
eU=it
eV=iv
d2=iz
d3=iB
d4=iF
bK=iH
d5=ix
d6=iD
bL=iJ
eW=in
eX=ip
eY=ir
eZ=ig
iN=ic
e0=ij
e1=il
iO=0
j:ad=3
i=21
ae=25
af=10
j=30
ag=15
bM=int32(uint32(eZ)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(eZ,i)^eZ,ae)+iN+d5+(int32(uint32(bK)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(bK,j)^bK,ag))
iP=n- -64
jM= *_i32(a,uint32(iP))
ah=18
ai=27
aj=26
iQ=bM+(jM+((eT^fi)&bJ^fi+iM+base.I32_rotl(base.I32_rotl(base.I32_rotl(bJ,ah)^bJ,ai)^bJ,aj)))
ak=23
bN=iQ+((d1^fh)&at+d1&fh+base.I32_rotl(base.I32_rotl(base.I32_rotl(at,ak)^at,i)^at,j))
d7=int32(uint32(e0)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(e0,i)^e0,ae)+eZ+d2+(int32(uint32(bL)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(bL,j)^bL,ag))
jN= *_i32(a,uint32(n+68))
c3=iL+iQ
iR=d7+(jN+fi)+(c3&(bJ^eT)^eT)+base.I32_rotl(base.I32_rotl(base.I32_rotl(c3,ah)^c3,ai)^c3,aj)
bO=bN&(at^d1)+at&d1+base.I32_rotl(base.I32_rotl(base.I32_rotl(bN,ak)^bN,i)^bN,j)+iR
d8=int32(uint32(e1)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(e1,i)^e1,ae)+e0+d3+(int32(uint32(bM)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(bM,j)^bM,ag))
jO= *_i32(a,uint32(n+72))
c4=fh+iR
iS=d8+(jO+eT)+(c4&(bJ^c3)^bJ)+base.I32_rotl(base.I32_rotl(base.I32_rotl(c4,ah)^c4,ai)^c4,aj)
bP=bO&(at^bN)+at&bN+base.I32_rotl(base.I32_rotl(base.I32_rotl(bO,ak)^bO,i)^bO,j)+iS
d9=int32(uint32(eW)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(eW,i)^eW,ae)+e1+d6+(int32(uint32(d7)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(d7,j)^d7,ag))
jP= *_i32(a,uint32(n+76))
c5=d1+iS
iT=d9+(jP+bJ)+(c5&(c3^c4)^c3)+base.I32_rotl(base.I32_rotl(base.I32_rotl(c5,ah)^c5,ai)^c5,aj)
bQ=bP&(bO^bN)+bO&bN+base.I32_rotl(base.I32_rotl(base.I32_rotl(bP,ak)^bP,i)^bP,j)+iT
ea=int32(uint32(eX)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(eX,i)^eX,ae)+eW+d4+(int32(uint32(d8)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(d8,j)^d8,ag))
jQ= *_i32(a,uint32(n+80))
c6=iT+at
iU=ea+(c3+jQ)+(c6&(c5^c4)^c4)+base.I32_rotl(base.I32_rotl(base.I32_rotl(c6,ah)^c6,ai)^c6,aj)
bR=bQ&(bO^bP)+bO&bP+base.I32_rotl(base.I32_rotl(base.I32_rotl(bQ,ak)^bQ,i)^bQ,j)+iU
eb=int32(uint32(eY)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(eY,i)^eY,ae)+eX+bK+(int32(uint32(d9)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(d9,j)^d9,ag))
jR= *_i32(a,uint32(n+84))
c7=iU+bN
iV=eb+jR+c4+(c7&(c6^c5)^c5)+base.I32_rotl(base.I32_rotl(base.I32_rotl(c7,ah)^c7,ai)^c7,aj)
bS=bR&(bQ^bP)+bQ&bP+base.I32_rotl(base.I32_rotl(base.I32_rotl(bR,ak)^bR,i)^bR,j)+iV
ec=int32(uint32(eU)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(eU,i)^eU,ae)+eY+bL+(int32(uint32(ea)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(ea,j)^ea,ag))
jS= *_i32(a,uint32(n+88))
c8=bO+iV
iW=ec+jS+c5+(c8&(c6^c7)^c6)+base.I32_rotl(base.I32_rotl(base.I32_rotl(c8,ah)^c8,ai)^c8,aj)
bT=bS&(bR^bQ)+bR&bQ+base.I32_rotl(base.I32_rotl(base.I32_rotl(bS,ak)^bS,i)^bS,j)+iW
ed=int32(uint32(eV)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(eV,i)^eV,ae)+eU+bM+(int32(uint32(eb)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(eb,j)^eb,ag))
jT= *_i32(a,uint32(n+92))
c9=bP+iW
iX=ed+jT+c6+(c9&(c7^c8)^c7)+base.I32_rotl(base.I32_rotl(base.I32_rotl(c9,ah)^c9,ai)^c9,aj)
bU=bT&(bS^bR)+bS&bR+base.I32_rotl(base.I32_rotl(base.I32_rotl(bT,ak)^bT,i)^bT,j)+iX
ee=int32(uint32(d5)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(d5,i)^d5,ae)+eV+d7+(int32(uint32(ec)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(ec,j)^ec,ag))
jU= *_i32(a,uint32(n+96))
da=bQ+iX
iY=ee+jU+c7+(da&(c9^c8)^c8)+base.I32_rotl(base.I32_rotl(base.I32_rotl(da,ah)^da,ai)^da,aj)
bV=bU&(bS^bT)+bS&bT+base.I32_rotl(base.I32_rotl(base.I32_rotl(bU,ak)^bU,i)^bU,j)+iY
e2=int32(uint32(d2)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(d2,i)^d2,ae)+d5+d8+(int32(uint32(ed)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(ed,j)^ed,ag))
jV= *_i32(a,uint32(n+100))
db=bR+iY
iZ=e2+jV+c8+(db&(c9^da)^c9)+base.I32_rotl(base.I32_rotl(base.I32_rotl(db,ah)^db,ai)^db,aj)
bW=bV&(bT^bU)+bT&bU+base.I32_rotl(base.I32_rotl(base.I32_rotl(bV,ak)^bV,i)^bV,j)+iZ
e3=int32(uint32(d3)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(d3,i)^d3,ae)+d2+d9+(int32(uint32(ee)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(ee,j)^ee,ag))
jW= *_i32(a,uint32(n+104))
dc=bS+iZ
i0=e3+jW+c9+(dc&(da^db)^da)+base.I32_rotl(base.I32_rotl(base.I32_rotl(dc,ah)^dc,ai)^dc,aj)
bX=bW&(bV^bU)+bV&bU+base.I32_rotl(base.I32_rotl(base.I32_rotl(bW,ak)^bW,i)^bW,j)+i0
e4=int32(uint32(d6)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(d6,i)^d6,ae)+d3+ea+(int32(uint32(e2)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(e2,j)^e2,ag))
jX= *_i32(a,uint32(n+108))
dd=bT+i0
i1=e4+jX+da+(dd&(dc^db)^db)+base.I32_rotl(base.I32_rotl(base.I32_rotl(dd,ah)^dd,ai)^dd,aj)
bY=bX&(bW^bV)+bW&bV+base.I32_rotl(base.I32_rotl(base.I32_rotl(bX,ak)^bX,i)^bX,j)+i1
e5=int32(uint32(d4)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(d4,i)^d4,ae)+d6+eb+(int32(uint32(e3)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(e3,j)^e3,ag))
jY= *_i32(a,uint32(n+112))
de=i1+bU
i2=e5+jY+db+(de&(dc^dd)^dc)+base.I32_rotl(base.I32_rotl(base.I32_rotl(de,ah)^de,ai)^de,aj)
au=bY&(bX^bW)+bX&bW+base.I32_rotl(base.I32_rotl(base.I32_rotl(bY,ak)^bY,i)^bY,j)+i2
e6=int32(uint32(bK)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(bK,i)^bK,ae)+d4+ec+(int32(uint32(e4)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(e4,j)^e4,ag))
jZ= *_i32(a,uint32(n+116))
bZ=bV+i2
i3=e6+jZ+dc+(bZ&(dd^de)^dd)+base.I32_rotl(base.I32_rotl(base.I32_rotl(bZ,ah)^bZ,ai)^bZ,aj)
df=au&(bX^bY)+bX&bY+base.I32_rotl(base.I32_rotl(base.I32_rotl(au,ak)^au,i)^au,j)+i3
i4=int32(uint32(bL)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(bL,i)^bL,ae)+bK+ed+(int32(uint32(e5)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(e5,j)^e5,ag))
j0= *_i32(a,uint32(n+120))
do=bW+i3
i5=i4+j0+dd+(do&(bZ^de)^de)+base.I32_rotl(base.I32_rotl(base.I32_rotl(do,ah)^do,ai)^do,aj)
ef=df&(au^bY)+au&bY+base.I32_rotl(base.I32_rotl(base.I32_rotl(df,ak)^df,i)^df,j)+i5
i6=int32(uint32(bM)>>(uint(ad)%32))^base.I32_rotl(base.I32_rotl(bM,i)^bM,ae)+bL+ee+(int32(uint32(e6)>>(uint(af)%32))^base.I32_rotl(base.I32_rotl(e6,j)^e6,ag))
j1= *_i32(a,uint32(n+124))
eg=bX+i5
i7=i6+j1+de+(eg&(bZ^do)^bZ)+base.I32_rotl(base.I32_rotl(base.I32_rotl(eg,ah)^eg,ai)^eg,aj)
i8=ef&(au^df)+au&df+base.I32_rotl(base.I32_rotl(base.I32_rotl(ef,ak)^ef,i)^ef,j)+i7
i9=i7+bY
ja=iO+16
if uint32(ja)<48{bJ=i9
at=i8
iL=au
d1=ef
fh=df
n=iP
iM=bZ
eT=eg
fi=do
eU=ed
eV=ee
d2=e3
d3=e4
d4=e6
bK=i4
d5=e2
d6=e5
bL=i6
eW=ea
eX=eb
eY=ec
eZ=d7
iN=bM
e0=d8
e1=d9
iO=ja
goto j
}
*_i32(a,uint32(l0)+92)=bZ+id
*_i32(a,uint32(l0)+88)=do+ff
*_i32(a,uint32(l0)+84)=eg+eQ
*_i32(a,uint32(l0)+80)=i9+bv
*_i32(a,uint32(l0)+76)=au+ih
*_i32(a,uint32(l0)+72)=df+fg
*_i32(a,uint32(l0)+68)=ef+dZ
*_i32(a,uint32(l0)+64)=i8+as
f6= *_i32(a,uint32(l0)+64)
dg=16
dh= -16711936
al=8
*_i32(a,uint32(l0))=int32(uint32((f6^base.I32_rotr(f6,dg))&dh)>>(uint(al)%32))^base.I32_rotr(f6,al)
f7= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+4)=int32(uint32((f7^base.I32_rotr(f7,dg))&dh)>>(uint(al)%32))^base.I32_rotr(f7,al)
f8= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+8)=int32(uint32((f8^base.I32_rotr(f8,dg))&dh)>>(uint(al)%32))^base.I32_rotr(f8,al)
f9= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+12)=int32(uint32((f9^base.I32_rotr(f9,dg))&dh)>>(uint(al)%32))^base.I32_rotr(f9,al)
ga= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l0)+16)=int32(uint32((ga^base.I32_rotr(ga,dg))&dh)>>(uint(al)%32))^base.I32_rotr(ga,al)
gb= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+20)=int32(uint32((gb^base.I32_rotr(gb,dg))&dh)>>(uint(al)%32))^base.I32_rotr(gb,al)
gc= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+24)=int32(uint32((gc^base.I32_rotr(gc,dg))&dh)>>(uint(al)%32))^base.I32_rotr(gc,al)
gd= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+28)=int32(uint32((gd^base.I32_rotr(gd,dg))&dh)>>(uint(al)%32))^base.I32_rotr(gd,al)
goto f
g:fk= *_i32(a,uint32(l0))
o=16
p= -16711936
b=8
ge=int32(uint32((fk^base.I32_rotr(fk,o))&p)>>(uint(b)%32))^base.I32_rotr(fk,b)
gf= *_i32(a,uint32(l0)+92)
av= *_i32(a,uint32(l0)+80)
e7= *_i32(a,uint32(l0)+88)
eh= *_i32(a,uint32(l0)+84)
q=18
r=27
s=26
gg=ge+(gf+(av&(e7^eh)^e7)+base.I32_rotl(base.I32_rotl(base.I32_rotl(av,q)^av,r)^av,s))+1116352408
am= *_i32(a,uint32(l0)+64)
e8= *_i32(a,uint32(l0)+72)
dp= *_i32(a,uint32(l0)+68)
t=23
u=21
v=30
aw=gg+(am&(e8^dp)+dp&e8+base.I32_rotl(base.I32_rotl(base.I32_rotl(am,t)^am,u)^am,v))
fl= *_i32(a,uint32(l0)+4)
gh=int32(uint32((fl^base.I32_rotr(fl,o))&p)>>(uint(b)%32))^base.I32_rotr(fl,b)
gi= *_i32(a,uint32(l0)+76)
b0=gg+gi
gj=e7+gh+(b0&(av^eh)^eh)+base.I32_rotl(base.I32_rotl(base.I32_rotl(b0,q)^b0,r)^b0,s)+1899447441
ax=aw&(am^dp)+am&dp+base.I32_rotl(base.I32_rotl(base.I32_rotl(aw,t)^aw,u)^aw,v)+gj
fm= *_i32(a,uint32(l0)+8)
gk=int32(uint32((fm^base.I32_rotr(fm,o))&p)>>(uint(b)%32))^base.I32_rotr(fm,b)
b1=gj+e8
gl=eh+gk+(b1&(b0^av)^av)+base.I32_rotl(base.I32_rotl(base.I32_rotl(b1,q)^b1,r)^b1,s)-1245643825
ay=ax&(aw^am)+aw&am+base.I32_rotl(base.I32_rotl(base.I32_rotl(ax,t)^ax,u)^ax,v)+gl
fn= *_i32(a,uint32(l0)+12)
gm=int32(uint32((fn^base.I32_rotr(fn,o))&p)>>(uint(b)%32))^base.I32_rotr(fn,b)
b2=gl+dp
gn=av+gm+(b2&(b1^b0)^b0)+base.I32_rotl(base.I32_rotl(base.I32_rotl(b2,q)^b2,r)^b2,s)-373957723
az=ay&(ax^aw)+ax&aw+base.I32_rotl(base.I32_rotl(base.I32_rotl(ay,t)^ay,u)^ay,v)+gn
fo= *_i32(a,uint32(l0)+16)
gp=int32(uint32((fo^base.I32_rotr(fo,o))&p)>>(uint(b)%32))^base.I32_rotr(fo,b)
b3=gn+am
gq=gp+b0+(b3&(b1^b2)^b1)+base.I32_rotl(base.I32_rotl(base.I32_rotl(b3,q)^b3,r)^b3,s)+961987163
aA=az&(ax^ay)+ax&ay+base.I32_rotl(base.I32_rotl(base.I32_rotl(az,t)^az,u)^az,v)+gq
fp= *_i32(a,uint32(l0)+20)
gr=int32(uint32((fp^base.I32_rotr(fp,o))&p)>>(uint(b)%32))^base.I32_rotr(fp,b)
b4=aw+gq
gs=gr+b1+(b4&(b2^b3)^b2)+base.I32_rotl(base.I32_rotl(base.I32_rotl(b4,q)^b4,r)^b4,s)+1508970993
aB=aA&(ay^az)+ay&az+base.I32_rotl(base.I32_rotl(base.I32_rotl(aA,t)^aA,u)^aA,v)+gs
fq= *_i32(a,uint32(l0)+24)
gt=int32(uint32((fq^base.I32_rotr(fq,o))&p)>>(uint(b)%32))^base.I32_rotr(fq,b)
b5=ax+gs
gu=gt+b2+(b5&(b4^b3)^b3)+base.I32_rotl(base.I32_rotl(base.I32_rotl(b5,q)^b5,r)^b5,s)-1841331548
aC=aB&(aA^az)+aA&az+base.I32_rotl(base.I32_rotl(base.I32_rotl(aB,t)^aB,u)^aB,v)+gu
fr= *_i32(a,uint32(l0)+28)
gv=int32(uint32((fr^base.I32_rotr(fr,o))&p)>>(uint(b)%32))^base.I32_rotr(fr,b)
b6=ay+gu
gw=gv+b3+(b6&(b4^b5)^b4)+base.I32_rotl(base.I32_rotl(base.I32_rotl(b6,q)^b6,r)^b6,s)-1424204075
aD=aC&(aA^aB)+aA&aB+base.I32_rotl(base.I32_rotl(base.I32_rotl(aC,t)^aC,u)^aC,v)+gw
fs= *_i32(a,uint32(l0)+32)
gx=int32(uint32((fs^base.I32_rotr(fs,o))&p)>>(uint(b)%32))^base.I32_rotr(fs,b)
b7=az+gw
gy=gx+b4+(b7&(b5^b6)^b5)+base.I32_rotl(base.I32_rotl(base.I32_rotl(b7,q)^b7,r)^b7,s)-670586216
aE=aD&(aC^aB)+aC&aB+base.I32_rotl(base.I32_rotl(base.I32_rotl(aD,t)^aD,u)^aD,v)+gy
ft= *_i32(a,uint32(l0)+36)
gz=int32(uint32((ft^base.I32_rotr(ft,o))&p)>>(uint(b)%32))^base.I32_rotr(ft,b)
b8=aA+gy
gA=gz+b5+(b8&(b7^b6)^b6)+base.I32_rotl(base.I32_rotl(base.I32_rotl(b8,q)^b8,r)^b8,s)+310598401
aF=aE&(aC^aD)+aC&aD+base.I32_rotl(base.I32_rotl(base.I32_rotl(aE,t)^aE,u)^aE,v)+gA
fu= *_i32(a,uint32(l0)+40)
gB=int32(uint32((fu^base.I32_rotr(fu,o))&p)>>(uint(b)%32))^base.I32_rotr(fu,b)
b9=aB+gA
gC=gB+b6+(b9&(b7^b8)^b7)+base.I32_rotl(base.I32_rotl(base.I32_rotl(b9,q)^b9,r)^b9,s)+607225278
aG=aF&(aD^aE)+aD&aE+base.I32_rotl(base.I32_rotl(base.I32_rotl(aF,t)^aF,u)^aF,v)+gC
fv= *_i32(a,uint32(l0)+44)
gD=int32(uint32((fv^base.I32_rotr(fv,o))&p)>>(uint(b)%32))^base.I32_rotr(fv,b)
ca=aC+gC
gE=gD+b7+(ca&(b8^b9)^b8)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ca,q)^ca,r)^ca,s)+1426881987
aH=aG&(aF^aE)+aF&aE+base.I32_rotl(base.I32_rotl(base.I32_rotl(aG,t)^aG,u)^aG,v)+gE
fw= *_i32(a,uint32(l0)+48)
gF=int32(uint32((fw^base.I32_rotr(fw,o))&p)>>(uint(b)%32))^base.I32_rotr(fw,b)
cb=aD+gE
gG=gF+b8+(cb&(ca^b9)^b9)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cb,q)^cb,r)^cb,s)+1925078388
aI=aH&(aF^aG)+aF&aG+base.I32_rotl(base.I32_rotl(base.I32_rotl(aH,t)^aH,u)^aH,v)+gG
fx= *_i32(a,uint32(l0)+52)
gH=int32(uint32((fx^base.I32_rotr(fx,o))&p)>>(uint(b)%32))^base.I32_rotr(fx,b)
cc=aE+gG
gI=gH+b9+(cc&(ca^cb)^ca)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cc,q)^cc,r)^cc,s)-2132889090
dj=aI&(aH^aG)+aH&aG+base.I32_rotl(base.I32_rotl(base.I32_rotl(aI,t)^aI,u)^aI,v)+gI
fy= *_i32(a,uint32(l0)+56)
gJ=int32(uint32((fy^base.I32_rotr(fy,o))&p)>>(uint(b)%32))^base.I32_rotr(fy,b)
dq=aF+gI
gK=gJ+ca+(dq&(cc^cb)^cb)+base.I32_rotl(base.I32_rotl(base.I32_rotl(dq,q)^dq,r)^dq,s)-1680079193
ei=dj&(aH^aI)+aH&aI+base.I32_rotl(base.I32_rotl(base.I32_rotl(dj,t)^dj,u)^dj,v)+gK
fz= *_i32(a,uint32(l0)+60)
gL=int32(uint32((fz^base.I32_rotr(fz,o))&p)>>(uint(b)%32))^base.I32_rotr(fz,b)
ej=aG+gK
gM=gL+cb+(ej&(cc^dq)^cc)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ej,q)^ej,r)^ej,s)-1046744716
aJ=aH+gM
an=ei&(aI^dj)+aI&dj+base.I32_rotl(base.I32_rotl(base.I32_rotl(ei,t)^ei,u)^ei,v)+gM
gN=aI
dr=ei
e9=dj
k=26772960
gO=cc
ek=ej
fa=dq
el=gv
em=gx
ds=gB
dt=gD
du=gH
aK=gJ
dv=gz
dw=gF
aL=gL
en=gp
eo=gr
ep=gt
eq=gh
gP=ge
er=gk
es=gm
gQ=0
k:w=3
c=21
x=25
y=10
d=30
z=15
aM=int32(uint32(eq)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(eq,c)^eq,x)+gP+dv+(int32(uint32(aK)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(aK,d)^aK,z))
gR=k- -64
jf= *_i32(a,uint32(gR))
A=18
B=27
C=26
gS=aM+(jf+((ek^fa)&aJ^fa+gO+base.I32_rotl(base.I32_rotl(base.I32_rotl(aJ,A)^aJ,B)^aJ,C)))
D=23
aN=gS+((dr^e9)&an+dr&e9+base.I32_rotl(base.I32_rotl(base.I32_rotl(an,D)^an,c)^an,d))
dx=int32(uint32(er)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(er,c)^er,x)+eq+ds+(int32(uint32(aL)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(aL,d)^aL,z))
jg= *_i32(a,uint32(k+68))
cd=gN+gS
gT=dx+(jg+fa)+(cd&(aJ^ek)^ek)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cd,A)^cd,B)^cd,C)
aO=aN&(an^dr)+an&dr+base.I32_rotl(base.I32_rotl(base.I32_rotl(aN,D)^aN,c)^aN,d)+gT
dy=int32(uint32(es)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(es,c)^es,x)+er+dt+(int32(uint32(aM)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(aM,d)^aM,z))
jh= *_i32(a,uint32(k+72))
ce=e9+gT
gU=dy+(jh+ek)+(ce&(aJ^cd)^aJ)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ce,A)^ce,B)^ce,C)
aP=aO&(an^aN)+an&aN+base.I32_rotl(base.I32_rotl(base.I32_rotl(aO,D)^aO,c)^aO,d)+gU
dz=int32(uint32(en)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(en,c)^en,x)+es+dw+(int32(uint32(dx)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(dx,d)^dx,z))
ji= *_i32(a,uint32(k+76))
cf=dr+gU
gV=dz+(ji+aJ)+(cf&(cd^ce)^cd)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cf,A)^cf,B)^cf,C)
aQ=aP&(aO^aN)+aO&aN+base.I32_rotl(base.I32_rotl(base.I32_rotl(aP,D)^aP,c)^aP,d)+gV
dA=int32(uint32(eo)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(eo,c)^eo,x)+en+du+(int32(uint32(dy)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(dy,d)^dy,z))
jj= *_i32(a,uint32(k+80))
cg=gV+an
gW=dA+(cd+jj)+(cg&(cf^ce)^ce)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cg,A)^cg,B)^cg,C)
aR=aQ&(aO^aP)+aO&aP+base.I32_rotl(base.I32_rotl(base.I32_rotl(aQ,D)^aQ,c)^aQ,d)+gW
dB=int32(uint32(ep)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(ep,c)^ep,x)+eo+aK+(int32(uint32(dz)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(dz,d)^dz,z))
jk= *_i32(a,uint32(k+84))
ch=gW+aN
gX=dB+jk+ce+(ch&(cg^cf)^cf)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ch,A)^ch,B)^ch,C)
aS=aR&(aQ^aP)+aQ&aP+base.I32_rotl(base.I32_rotl(base.I32_rotl(aR,D)^aR,c)^aR,d)+gX
dC=int32(uint32(el)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(el,c)^el,x)+ep+aL+(int32(uint32(dA)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(dA,d)^dA,z))
jl= *_i32(a,uint32(k+88))
ci=aO+gX
gY=dC+jl+cf+(ci&(cg^ch)^cg)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ci,A)^ci,B)^ci,C)
aT=aS&(aR^aQ)+aR&aQ+base.I32_rotl(base.I32_rotl(base.I32_rotl(aS,D)^aS,c)^aS,d)+gY
dD=int32(uint32(em)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(em,c)^em,x)+el+aM+(int32(uint32(dB)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(dB,d)^dB,z))
jm= *_i32(a,uint32(k+92))
cj=aP+gY
gZ=dD+jm+cg+(cj&(ch^ci)^ch)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cj,A)^cj,B)^cj,C)
aU=aT&(aS^aR)+aS&aR+base.I32_rotl(base.I32_rotl(base.I32_rotl(aT,D)^aT,c)^aT,d)+gZ
dE=int32(uint32(dv)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(dv,c)^dv,x)+em+dx+(int32(uint32(dC)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(dC,d)^dC,z))
jn= *_i32(a,uint32(k+96))
ck=aQ+gZ
g0=dE+jn+ch+(ck&(cj^ci)^ci)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ck,A)^ck,B)^ck,C)
aV=aU&(aS^aT)+aS&aT+base.I32_rotl(base.I32_rotl(base.I32_rotl(aU,D)^aU,c)^aU,d)+g0
et=int32(uint32(ds)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(ds,c)^ds,x)+dv+dy+(int32(uint32(dD)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(dD,d)^dD,z))
jo= *_i32(a,uint32(k+100))
cl=aR+g0
g1=et+jo+ci+(cl&(cj^ck)^cj)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cl,A)^cl,B)^cl,C)
aW=aV&(aT^aU)+aT&aU+base.I32_rotl(base.I32_rotl(base.I32_rotl(aV,D)^aV,c)^aV,d)+g1
eu=int32(uint32(dt)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(dt,c)^dt,x)+ds+dz+(int32(uint32(dE)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(dE,d)^dE,z))
jp= *_i32(a,uint32(k+104))
cm=aS+g1
g2=eu+jp+cj+(cm&(ck^cl)^ck)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cm,A)^cm,B)^cm,C)
aX=aW&(aV^aU)+aV&aU+base.I32_rotl(base.I32_rotl(base.I32_rotl(aW,D)^aW,c)^aW,d)+g2
ev=int32(uint32(dw)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(dw,c)^dw,x)+dt+dA+(int32(uint32(et)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(et,d)^et,z))
jq= *_i32(a,uint32(k+108))
cn=aT+g2
g3=ev+jq+ck+(cn&(cm^cl)^cl)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cn,A)^cn,B)^cn,C)
aY=aX&(aW^aV)+aW&aV+base.I32_rotl(base.I32_rotl(base.I32_rotl(aX,D)^aX,c)^aX,d)+g3
ew=int32(uint32(du)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(du,c)^du,x)+dw+dB+(int32(uint32(eu)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(eu,d)^eu,z))
jr= *_i32(a,uint32(k+112))
co=g3+aU
g4=ew+jr+cl+(co&(cm^cn)^cm)+base.I32_rotl(base.I32_rotl(base.I32_rotl(co,A)^co,B)^co,C)
ao=aY&(aX^aW)+aX&aW+base.I32_rotl(base.I32_rotl(base.I32_rotl(aY,D)^aY,c)^aY,d)+g4
ex=int32(uint32(aK)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(aK,c)^aK,x)+du+dC+(int32(uint32(ev)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(ev,d)^ev,z))
js= *_i32(a,uint32(k+116))
aZ=aV+g4
g5=ex+js+cm+(aZ&(cn^co)^cn)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aZ,A)^aZ,B)^aZ,C)
cp=ao&(aX^aY)+aX&aY+base.I32_rotl(base.I32_rotl(base.I32_rotl(ao,D)^ao,c)^ao,d)+g5
g6=int32(uint32(aL)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(aL,c)^aL,x)+aK+dD+(int32(uint32(ew)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(ew,d)^ew,z))
jt= *_i32(a,uint32(k+120))
dk=aW+g5
g7=g6+jt+cn+(dk&(aZ^co)^co)+base.I32_rotl(base.I32_rotl(base.I32_rotl(dk,A)^dk,B)^dk,C)
dF=cp&(ao^aY)+ao&aY+base.I32_rotl(base.I32_rotl(base.I32_rotl(cp,D)^cp,c)^cp,d)+g7
g8=int32(uint32(aM)>>(uint(w)%32))^base.I32_rotl(base.I32_rotl(aM,c)^aM,x)+aL+dE+(int32(uint32(ex)>>(uint(y)%32))^base.I32_rotl(base.I32_rotl(ex,d)^ex,z))
ju= *_i32(a,uint32(k+124))
dG=aX+g7
g9=g8+ju+co+(dG&(aZ^dk)^aZ)+base.I32_rotl(base.I32_rotl(base.I32_rotl(dG,A)^dG,B)^dG,C)
ha=dF&(ao^cp)+ao&cp+base.I32_rotl(base.I32_rotl(base.I32_rotl(dF,D)^dF,c)^dF,d)+g9
hb=g9+aY
hc=gQ+16
if uint32(hc)<48{aJ=hb
an=ha
gN=ao
dr=dF
e9=cp
k=gR
gO=aZ
ek=dG
fa=dk
el=dD
em=dE
ds=eu
dt=ev
du=ex
aK=g6
dv=et
dw=ew
aL=g8
en=dA
eo=dB
ep=dC
eq=dx
gP=aM
er=dy
es=dz
gQ=hc
goto k
}
*_i32(a,uint32(l0)+92)=aZ+gf
*_i32(a,uint32(l0)+88)=dk+e7
*_i32(a,uint32(l0)+84)=dG+eh
*_i32(a,uint32(l0)+80)=hb+av
*_i32(a,uint32(l0)+76)=ao+gi
*_i32(a,uint32(l0)+72)=cp+e8
*_i32(a,uint32(l0)+68)=dF+dp
*_i32(a,uint32(l0)+64)=ha+am
hd=0
goto h
i:fA= *_i32(a,uint32(l0))
E=16
F= -16711936
e=8
he=int32(uint32((fA^base.I32_rotr(fA,E))&F)>>(uint(e)%32))^base.I32_rotr(fA,e)
hf= *_i32(a,uint32(l0)+92)
a0= *_i32(a,uint32(l0)+80)
fb= *_i32(a,uint32(l0)+88)
ez= *_i32(a,uint32(l0)+84)
G=18
H=27
I=26
hg=he+(hf+(a0&(fb^ez)^fb)+base.I32_rotl(base.I32_rotl(base.I32_rotl(a0,G)^a0,H)^a0,I))+1116352408
ap= *_i32(a,uint32(l0)+64)
fc= *_i32(a,uint32(l0)+72)
dH= *_i32(a,uint32(l0)+68)
J=23
K=21
L=30
a1=hg+(ap&(fc^dH)+dH&fc+base.I32_rotl(base.I32_rotl(base.I32_rotl(ap,J)^ap,K)^ap,L))
fB= *_i32(a,uint32(l0)+4)
hh=int32(uint32((fB^base.I32_rotr(fB,E))&F)>>(uint(e)%32))^base.I32_rotr(fB,e)
hi= *_i32(a,uint32(l0)+76)
cq=hg+hi
hj=fb+hh+(cq&(a0^ez)^ez)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cq,G)^cq,H)^cq,I)+1899447441
a2=a1&(ap^dH)+ap&dH+base.I32_rotl(base.I32_rotl(base.I32_rotl(a1,J)^a1,K)^a1,L)+hj
fC= *_i32(a,uint32(l0)+8)
hk=int32(uint32((fC^base.I32_rotr(fC,E))&F)>>(uint(e)%32))^base.I32_rotr(fC,e)
cr=hj+fc
hl=ez+hk+(cr&(cq^a0)^a0)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cr,G)^cr,H)^cr,I)-1245643825
a3=a2&(a1^ap)+a1&ap+base.I32_rotl(base.I32_rotl(base.I32_rotl(a2,J)^a2,K)^a2,L)+hl
fD= *_i32(a,uint32(l0)+12)
hm=int32(uint32((fD^base.I32_rotr(fD,E))&F)>>(uint(e)%32))^base.I32_rotr(fD,e)
cs=hl+dH
hn=a0+hm+(cs&(cr^cq)^cq)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cs,G)^cs,H)^cs,I)-373957723
a4=a3&(a2^a1)+a2&a1+base.I32_rotl(base.I32_rotl(base.I32_rotl(a3,J)^a3,K)^a3,L)+hn
fE= *_i32(a,uint32(l0)+16)
ho=int32(uint32((fE^base.I32_rotr(fE,E))&F)>>(uint(e)%32))^base.I32_rotr(fE,e)
ct=hn+ap
hp=ho+cq+(ct&(cr^cs)^cr)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ct,G)^ct,H)^ct,I)+961987163
a5=a4&(a2^a3)+a2&a3+base.I32_rotl(base.I32_rotl(base.I32_rotl(a4,J)^a4,K)^a4,L)+hp
fF= *_i32(a,uint32(l0)+20)
hq=int32(uint32((fF^base.I32_rotr(fF,E))&F)>>(uint(e)%32))^base.I32_rotr(fF,e)
cu=a1+hp
hr=hq+cr+(cu&(cs^ct)^cs)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cu,G)^cu,H)^cu,I)+1508970993
a6=a5&(a3^a4)+a3&a4+base.I32_rotl(base.I32_rotl(base.I32_rotl(a5,J)^a5,K)^a5,L)+hr
fG= *_i32(a,uint32(l0)+24)
hs=int32(uint32((fG^base.I32_rotr(fG,E))&F)>>(uint(e)%32))^base.I32_rotr(fG,e)
cv=a2+hr
ht=hs+cs+(cv&(cu^ct)^ct)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cv,G)^cv,H)^cv,I)-1841331548
a7=a6&(a5^a4)+a5&a4+base.I32_rotl(base.I32_rotl(base.I32_rotl(a6,J)^a6,K)^a6,L)+ht
fH= *_i32(a,uint32(l0)+28)
hu=int32(uint32((fH^base.I32_rotr(fH,E))&F)>>(uint(e)%32))^base.I32_rotr(fH,e)
cw=a3+ht
hv=hu+ct+(cw&(cu^cv)^cu)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cw,G)^cw,H)^cw,I)-1424204075
a8=a7&(a5^a6)+a5&a6+base.I32_rotl(base.I32_rotl(base.I32_rotl(a7,J)^a7,K)^a7,L)+hv
fI= *_i32(a,uint32(l0)+32)
hw=int32(uint32((fI^base.I32_rotr(fI,E))&F)>>(uint(e)%32))^base.I32_rotr(fI,e)
cx=a4+hv
hx=hw+cu+(cx&(cv^cw)^cv)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cx,G)^cx,H)^cx,I)-670586216
a9=a8&(a7^a6)+a7&a6+base.I32_rotl(base.I32_rotl(base.I32_rotl(a8,J)^a8,K)^a8,L)+hx
fJ= *_i32(a,uint32(l0)+36)
hy=int32(uint32((fJ^base.I32_rotr(fJ,E))&F)>>(uint(e)%32))^base.I32_rotr(fJ,e)
cy=a5+hx
hz=hy+cv+(cy&(cx^cw)^cw)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cy,G)^cy,H)^cy,I)+310598401
ba=a9&(a7^a8)+a7&a8+base.I32_rotl(base.I32_rotl(base.I32_rotl(a9,J)^a9,K)^a9,L)+hz
fK= *_i32(a,uint32(l0)+40)
hA=int32(uint32((fK^base.I32_rotr(fK,E))&F)>>(uint(e)%32))^base.I32_rotr(fK,e)
cz=a6+hz
hB=hA+cw+(cz&(cx^cy)^cx)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cz,G)^cz,H)^cz,I)+607225278
bb=ba&(a8^a9)+a8&a9+base.I32_rotl(base.I32_rotl(base.I32_rotl(ba,J)^ba,K)^ba,L)+hB
fL= *_i32(a,uint32(l0)+44)
hC=int32(uint32((fL^base.I32_rotr(fL,E))&F)>>(uint(e)%32))^base.I32_rotr(fL,e)
cA=a7+hB
hD=hC+cx+(cA&(cy^cz)^cy)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cA,G)^cA,H)^cA,I)+1426881987
bc=bb&(ba^a9)+ba&a9+base.I32_rotl(base.I32_rotl(base.I32_rotl(bb,J)^bb,K)^bb,L)+hD
fM= *_i32(a,uint32(l0)+48)
hE=int32(uint32((fM^base.I32_rotr(fM,E))&F)>>(uint(e)%32))^base.I32_rotr(fM,e)
cB=a8+hD
hF=hE+cy+(cB&(cA^cz)^cz)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cB,G)^cB,H)^cB,I)+1925078388
bd=bc&(ba^bb)+ba&bb+base.I32_rotl(base.I32_rotl(base.I32_rotl(bc,J)^bc,K)^bc,L)+hF
fN= *_i32(a,uint32(l0)+52)
hG=int32(uint32((fN^base.I32_rotr(fN,E))&F)>>(uint(e)%32))^base.I32_rotr(fN,e)
cC=a9+hF
hH=hG+cz+(cC&(cA^cB)^cA)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cC,G)^cC,H)^cC,I)-2132889090
dl=bd&(bc^bb)+bc&bb+base.I32_rotl(base.I32_rotl(base.I32_rotl(bd,J)^bd,K)^bd,L)+hH
fO= *_i32(a,uint32(l0)+56)
hI=int32(uint32((fO^base.I32_rotr(fO,E))&F)>>(uint(e)%32))^base.I32_rotr(fO,e)
dI=ba+hH
hJ=hI+cA+(dI&(cC^cB)^cB)+base.I32_rotl(base.I32_rotl(base.I32_rotl(dI,G)^dI,H)^dI,I)-1680079193
eA=dl&(bc^bd)+bc&bd+base.I32_rotl(base.I32_rotl(base.I32_rotl(dl,J)^dl,K)^dl,L)+hJ
fP= *_i32(a,uint32(l0)+60)
hK=int32(uint32((fP^base.I32_rotr(fP,E))&F)>>(uint(e)%32))^base.I32_rotr(fP,e)
eB=bb+hJ
hL=hK+cB+(eB&(cC^dI)^cC)+base.I32_rotl(base.I32_rotl(base.I32_rotl(eB,G)^eB,H)^eB,I)-1046744716
be=bc+hL
aq=eA&(bd^dl)+bd&dl+base.I32_rotl(base.I32_rotl(base.I32_rotl(eA,J)^eA,K)^eA,L)+hL
hM=bd
dJ=eA
fd=dl
l=26772960
hN=cC
eC=eB
fe=dI
eD=hu
eE=hw
dK=hA
dL=hC
dM=hG
bf=hI
dN=hy
dO=hE
bg=hK
eF=ho
eG=hq
eH=hs
eI=hh
hO=he
eJ=hk
eK=hm
hP=0
l:N=3
f=21
O=25
P=10
g=30
Q=15
bh=int32(uint32(eI)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(eI,f)^eI,O)+hO+dN+(int32(uint32(bf)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(bf,g)^bf,Q))
hQ=l- -64
jw= *_i32(a,uint32(hQ))
R=18
S=27
T=26
hR=bh+(jw+((eC^fe)&be^fe+hN+base.I32_rotl(base.I32_rotl(base.I32_rotl(be,R)^be,S)^be,T)))
U=23
bi=hR+((dJ^fd)&aq+dJ&fd+base.I32_rotl(base.I32_rotl(base.I32_rotl(aq,U)^aq,f)^aq,g))
dP=int32(uint32(eJ)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(eJ,f)^eJ,O)+eI+dK+(int32(uint32(bg)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(bg,g)^bg,Q))
jx= *_i32(a,uint32(l+68))
cD=hM+hR
hS=dP+(jx+fe)+(cD&(be^eC)^eC)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cD,R)^cD,S)^cD,T)
bj=bi&(aq^dJ)+aq&dJ+base.I32_rotl(base.I32_rotl(base.I32_rotl(bi,U)^bi,f)^bi,g)+hS
dQ=int32(uint32(eK)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(eK,f)^eK,O)+eJ+dL+(int32(uint32(bh)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(bh,g)^bh,Q))
jy= *_i32(a,uint32(l+72))
cE=fd+hS
hT=dQ+(jy+eC)+(cE&(be^cD)^be)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cE,R)^cE,S)^cE,T)
bk=bj&(aq^bi)+aq&bi+base.I32_rotl(base.I32_rotl(base.I32_rotl(bj,U)^bj,f)^bj,g)+hT
dR=int32(uint32(eF)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(eF,f)^eF,O)+eK+dO+(int32(uint32(dP)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(dP,g)^dP,Q))
jz= *_i32(a,uint32(l+76))
cF=dJ+hT
hU=dR+(jz+be)+(cF&(cD^cE)^cD)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cF,R)^cF,S)^cF,T)
bl=bk&(bj^bi)+bj&bi+base.I32_rotl(base.I32_rotl(base.I32_rotl(bk,U)^bk,f)^bk,g)+hU
dS=int32(uint32(eG)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(eG,f)^eG,O)+eF+dM+(int32(uint32(dQ)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(dQ,g)^dQ,Q))
jA= *_i32(a,uint32(l+80))
cG=hU+aq
hV=dS+(cD+jA)+(cG&(cF^cE)^cE)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cG,R)^cG,S)^cG,T)
bm=bl&(bj^bk)+bj&bk+base.I32_rotl(base.I32_rotl(base.I32_rotl(bl,U)^bl,f)^bl,g)+hV
dT=int32(uint32(eH)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(eH,f)^eH,O)+eG+bf+(int32(uint32(dR)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(dR,g)^dR,Q))
jB= *_i32(a,uint32(l+84))
cH=hV+bi
hW=dT+jB+cE+(cH&(cG^cF)^cF)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cH,R)^cH,S)^cH,T)
bn=bm&(bl^bk)+bl&bk+base.I32_rotl(base.I32_rotl(base.I32_rotl(bm,U)^bm,f)^bm,g)+hW
dU=int32(uint32(eD)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(eD,f)^eD,O)+eH+bg+(int32(uint32(dS)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(dS,g)^dS,Q))
jC= *_i32(a,uint32(l+88))
cI=bj+hW
hX=dU+jC+cF+(cI&(cG^cH)^cG)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cI,R)^cI,S)^cI,T)
bo=bn&(bm^bl)+bm&bl+base.I32_rotl(base.I32_rotl(base.I32_rotl(bn,U)^bn,f)^bn,g)+hX
dV=int32(uint32(eE)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(eE,f)^eE,O)+eD+bh+(int32(uint32(dT)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(dT,g)^dT,Q))
jD= *_i32(a,uint32(l+92))
cJ=bk+hX
hY=dV+jD+cG+(cJ&(cH^cI)^cH)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cJ,R)^cJ,S)^cJ,T)
bp=bo&(bn^bm)+bn&bm+base.I32_rotl(base.I32_rotl(base.I32_rotl(bo,U)^bo,f)^bo,g)+hY
dW=int32(uint32(dN)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(dN,f)^dN,O)+eE+dP+(int32(uint32(dU)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(dU,g)^dU,Q))
jE= *_i32(a,uint32(l+96))
cK=bl+hY
hZ=dW+jE+cH+(cK&(cJ^cI)^cI)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cK,R)^cK,S)^cK,T)
bq=bp&(bn^bo)+bn&bo+base.I32_rotl(base.I32_rotl(base.I32_rotl(bp,U)^bp,f)^bp,g)+hZ
eL=int32(uint32(dK)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(dK,f)^dK,O)+dN+dQ+(int32(uint32(dV)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(dV,g)^dV,Q))
jF= *_i32(a,uint32(l+100))
cL=bm+hZ
h0=eL+jF+cI+(cL&(cJ^cK)^cJ)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cL,R)^cL,S)^cL,T)
br=bq&(bo^bp)+bo&bp+base.I32_rotl(base.I32_rotl(base.I32_rotl(bq,U)^bq,f)^bq,g)+h0
eM=int32(uint32(dL)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(dL,f)^dL,O)+dK+dR+(int32(uint32(dW)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(dW,g)^dW,Q))
jG= *_i32(a,uint32(l+104))
cM=bn+h0
h1=eM+jG+cJ+(cM&(cK^cL)^cK)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cM,R)^cM,S)^cM,T)
bs=br&(bq^bp)+bq&bp+base.I32_rotl(base.I32_rotl(base.I32_rotl(br,U)^br,f)^br,g)+h1
eN=int32(uint32(dO)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(dO,f)^dO,O)+dL+dS+(int32(uint32(eL)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(eL,g)^eL,Q))
jH= *_i32(a,uint32(l+108))
cN=bo+h1
h2=eN+jH+cK+(cN&(cM^cL)^cL)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cN,R)^cN,S)^cN,T)
bt=bs&(br^bq)+br&bq+base.I32_rotl(base.I32_rotl(base.I32_rotl(bs,U)^bs,f)^bs,g)+h2
eO=int32(uint32(dM)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(dM,f)^dM,O)+dO+dT+(int32(uint32(eM)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(eM,g)^eM,Q))
jI= *_i32(a,uint32(l+112))
cO=h2+bp
h3=eO+jI+cL+(cO&(cM^cN)^cM)+base.I32_rotl(base.I32_rotl(base.I32_rotl(cO,R)^cO,S)^cO,T)
ar=bt&(bs^br)+bs&br+base.I32_rotl(base.I32_rotl(base.I32_rotl(bt,U)^bt,f)^bt,g)+h3
eP=int32(uint32(bf)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(bf,f)^bf,O)+dM+dU+(int32(uint32(eN)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(eN,g)^eN,Q))
jJ= *_i32(a,uint32(l+116))
bu=bq+h3
h4=eP+jJ+cM+(bu&(cN^cO)^cN)+base.I32_rotl(base.I32_rotl(base.I32_rotl(bu,R)^bu,S)^bu,T)
cP=ar&(bs^bt)+bs&bt+base.I32_rotl(base.I32_rotl(base.I32_rotl(ar,U)^ar,f)^ar,g)+h4
h5=int32(uint32(bg)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(bg,f)^bg,O)+bf+dV+(int32(uint32(eO)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(eO,g)^eO,Q))
jK= *_i32(a,uint32(l+120))
dm=br+h4
h6=h5+jK+cN+(dm&(bu^cO)^cO)+base.I32_rotl(base.I32_rotl(base.I32_rotl(dm,R)^dm,S)^dm,T)
dX=cP&(ar^bt)+ar&bt+base.I32_rotl(base.I32_rotl(base.I32_rotl(cP,U)^cP,f)^cP,g)+h6
h7=int32(uint32(bh)>>(uint(N)%32))^base.I32_rotl(base.I32_rotl(bh,f)^bh,O)+bg+dW+(int32(uint32(eP)>>(uint(P)%32))^base.I32_rotl(base.I32_rotl(eP,g)^eP,Q))
jL= *_i32(a,uint32(l+124))
dY=bs+h6
h8=h7+jL+cO+(dY&(bu^dm)^bu)+base.I32_rotl(base.I32_rotl(base.I32_rotl(dY,R)^dY,S)^dY,T)
h9=dX&(ar^cP)+ar&cP+base.I32_rotl(base.I32_rotl(base.I32_rotl(dX,U)^dX,f)^dX,g)+h8
ia=h8+bt
ib=hP+16
if uint32(ib)<48{be=ia
aq=h9
hM=ar
dJ=dX
fd=cP
l=hQ
hN=bu
eC=dY
fe=dm
eD=dV
eE=dW
dK=eM
dL=eN
dM=eP
bf=h5
dN=eL
dO=eO
bg=h7
eF=dS
eG=dT
eH=dU
eI=dP
hO=bh
eJ=dQ
eK=dR
hP=ib
goto l
}
*_i32(a,uint32(l0)+92)=bu+hf
*_i32(a,uint32(l0)+88)=dm+fb
*_i32(a,uint32(l0)+84)=dY+ez
*_i32(a,uint32(l0)+80)=ia+a0
*_i32(a,uint32(l0)+76)=ar+hi
*_i32(a,uint32(l0)+72)=cP+fc
*_i32(a,uint32(l0)+68)=dX+dH
*_i32(a,uint32(l0)+64)=h9+ap
ey=0
goto b
}
func Fn38013(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,t,f,g,h,i,j,u,k,l,v,n,w int32
var o,p,q,x,r,y,s,z int32
var A,B,C,D,E,F,G,H,I,J,K,L,N,O,P int64
var Q float64
switch l1-9{case 0:goto a
case 1:goto b
case 2:goto c
case 3:goto d
case 4:goto e
case 5:goto f
case 6:goto g
case 7:goto h
case 8:goto i
case 9:goto j
case 10:goto k
case 11:goto l
case 12:goto m
case 13:goto n
case 14:goto o
case 15:goto p
case 16:goto q
case 17:goto r
default:}
s:return
a:s= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=s+4
z= *_i32(a,uint32(s))
*_i32(a,uint32(l0))=z
goto s
r:Fn38015(m)
a=m.M
y=m.ExcPending
if y!=0{goto t
}
base.Wasm_trap_unreachable()
for{}
q:x= *_i32(a,uint32(l2))
r=(x+7)& -8
*_i32(a,uint32(l2))=r+8
Q= *_f64(a,uint32(r))
*_f64(a,uint32(l0))=Q
return
p:q= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=q+4
P=int64(*_u32(a,uint32(q)))
*_i64(a,uint32(l0))=P
return
o:p= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=p+4
O=int64(*_i32(a,uint32(p)))
*_i64(a,uint32(l0))=O
return
n:w= *_i32(a,uint32(l2))
o=(w+7)& -8
*_i32(a,uint32(l2))=o+8
N= *_i64(a,uint32(o))
*_i64(a,uint32(l0))=N
return
m:v= *_i32(a,uint32(l2))
n=(v+7)& -8
*_i32(a,uint32(l2))=n+8
L= *_i64(a,uint32(n))
*_i64(a,uint32(l0))=L
return
l:l= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=l+4
K=int64(*_u32(a,uint32(l)))
*_i64(a,uint32(l0))=K
return
k:u= *_i32(a,uint32(l2))
k=(u+7)& -8
*_i32(a,uint32(l2))=k+8
J= *_i64(a,uint32(k))
*_i64(a,uint32(l0))=J
return
j:j= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=j+4
I=int64(*_u8(a,uint32(j)))
*_i64(a,uint32(l0))=I
return
i:i= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=i+4
H=int64(*_i8(a,uint32(i)))
*_i64(a,uint32(l0))=H
return
h:h= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=h+4
G=int64(*_u16(a,uint32(h)))
*_i64(a,uint32(l0))=G
return
g:g= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=g+4
F=int64(*_i16(a,uint32(g)))
*_i64(a,uint32(l0))=F
return
d:t= *_i32(a,uint32(l2))
f=(t+7)& -8
*_i32(a,uint32(l2))=f+8
E= *_i64(a,uint32(f))
*_i64(a,uint32(l0))=E
return
f:e= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=e+4
D=int64(*_u32(a,uint32(e)))
*_i64(a,uint32(l0))=D
return
e:d= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=d+4
C=int64(*_i32(a,uint32(d)))
*_i64(a,uint32(l0))=C
return
c:c= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=c+4
B=int64(*_u32(a,uint32(c)))
*_i64(a,uint32(l0))=B
return
b:b= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=b+4
A=int64(*_i32(a,uint32(b)))
*_i64(a,uint32(l0))=A
return
t:return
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
