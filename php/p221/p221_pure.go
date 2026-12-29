//go:build !arm64 && !amd64

package p221
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p220"
"math"
"unsafe"
)
func Fn399(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,j,k,l,n,o,p,q int32
var d,e,f,g,r,s,t,u,v,w,x,y,z,A,B,C int64
var D,E,F,G,H,I,J,K,L,N,O,P,Q,R,S,T int64
var U,V,h,i,W,X int64
b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(c)+216)
if j!=3{goto c
}
k= *_i32(a,uint32(b)+216)
if k!=3{goto c
}
l= *_i32(a,uint32(c)+64)
n= *_i32(a,uint32(l))
o= *_i32(a,uint32(b)+64)
p= *_i32(a,uint32(o))
q=Fn37990(m,n,p)
a=m.M
if q!=0{goto c
}
d= *_i64(a,uint32(c))
e= *_i64(a,uint32(b))
if e<d{goto a
}
if d!=e{goto b
}
f= *_i64(a,uint32(c)+8)
g= *_i64(a,uint32(b)+8)
if g<f{goto a
}
if f!=g{goto b
}
r= *_i64(a,uint32(c)+16)
s= *_i64(a,uint32(b)+16)
if s<r{goto a
}
t= *_i64(a,uint32(c)+16)
u= *_i64(a,uint32(b)+16)
if t==u{goto g
}
e:x= *_i64(a,uint32(c)+16)
y= *_i64(a,uint32(b)+16)
if x!=y{goto f
}
z= *_i64(a,uint32(c)+24)
A= *_i64(a,uint32(b)+24)
if z!=A{goto f
}
B= *_i64(a,uint32(c)+32)
C= *_i64(a,uint32(b)+32)
if C<B{goto a
}
f:D= *_i64(a,uint32(c)+16)
E= *_i64(a,uint32(b)+16)
if D!=E{goto d
}
F= *_i64(a,uint32(c)+24)
G= *_i64(a,uint32(b)+24)
if F!=G{goto d
}
H= *_i64(a,uint32(c)+32)
I= *_i64(a,uint32(b)+32)
if H!=I{goto d
}
J= *_i64(a,uint32(c)+40)
K= *_i64(a,uint32(b)+40)
if K<J{goto a
}
d:L= *_i64(a,uint32(c)+16)
N= *_i64(a,uint32(b)+16)
if L!=N{goto b
}
O= *_i64(a,uint32(c)+24)
P= *_i64(a,uint32(b)+24)
if O!=P{goto b
}
Q= *_i64(a,uint32(c)+32)
R= *_i64(a,uint32(b)+32)
if Q!=R{goto b
}
S= *_i64(a,uint32(c)+40)
T= *_i64(a,uint32(b)+40)
if S!=T{goto b
}
U= *_i64(a,uint32(c)+48)
V= *_i64(a,uint32(b)+48)
if V<U{goto a
}
b:return
a: *_i32(a,uint32(l1))=c
*_i32(a,uint32(l2)+68)=1
*_i32(a,uint32(l0))=b
goto b
c:h= *_i64(a,uint32(c)+176)
i= *_i64(a,uint32(b)+176)
if i<h{goto a
}
if h!=i{goto b
}
W= *_i64(a,uint32(c)+48)
X= *_i64(a,uint32(b)+48)
if W<=X{goto b
}
goto a
g:v= *_i64(a,uint32(c)+24)
w= *_i64(a,uint32(b)+24)
if w<v{goto a
}
goto e
goto e
}
func Fn452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,t,c,g,u,v,w,x,h,y,z,l,A,n,B,C int32
var D,E,k,F,o,b,e,G,H,I,i,J,K,f,L,p int32
var q,r,s,N,O,P,d int32
_,_=B,D
j=0
t=m.G0
c=t-16
m.G0=c
*_i64(a,uint32(c)+8)=0
g=Fn15561(m,181,j,c+8,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if g==0{d=j
goto b
}
Fn15683(m,g,l0,l1,l2,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn15551(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w<0{goto e
}
D=Fn15550(m,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k= *_i32(a,uint32(c)+8)
if k!=0{goto f
}
P= *(*int32)(unsafe.Add(a,_consts[0]))
d=P
b:m.G0=c+16
return d
a:return 0
e:h= *_i32(a,uint32(c)+8)
if h!=0{goto g
}
h:n=0
*_i32(a,uint32(c)+12)=n
B=Fn15550(m,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=n
goto b
g:y=int32(*_u8(a,uint32(h)+4))
if y&64!=0{goto c
}
z= *_i32(a,uint32(h))
l=z-1
*_i32(a,uint32(h))=l
if l!=0{goto c
}
Fn11415(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c: *_i32(a,uint32(c)+8)=0
goto h
f:F= *_i32(a,uint32(k)+16)
o=0
*_u8(a,uint32(k+F)+20)=uint8(o)
b= *_i32(a,uint32(c)+8)
if b==o{d=j
goto b
}
e= *_i32(a,uint32(b)+16)
G= *_i32(a,uint32(c)+12)
if uint32(G)<=uint32(e){goto i
}
H=int32(*_u8(a,uint32(b)+4))
if H&64!=0{goto d
}
I= *_i32(a,uint32(b))
if I!=1{goto d
}
i=Fn11467(m,b,1,e,24)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+16)=e
K= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=K& -513
d=i
goto b
i:d=b
goto b
d:f=Fn11462(m,(e+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
p= *_i32(a,uint32(b)+16)
if uint32(e)<uint32(p){goto j
}
q=p
k:r=q+1
if r!=0{goto l
}
m:N=int32(*_u8(a,uint32(b)+4))
if N&64!=0{d=f
goto b
}
O= *_i32(a,uint32(b))
*_i32(a,uint32(b))=O-1
d=f
goto b
j:q=e
goto k
l:s=20
base.MemoryCopy(m,f+s,b+s,r)
goto m
}
func Fn619(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,H,b,n,I,o,p,q,J,K,r,L,N,O,i,P int32
var Q,R,S,T,U,s,V,t,W,X,j,u,Y,v,w,x int32
var Z,aa,y,ab,ac,ad,k,ae,af,l,e,ag,z,ah,c,ai int32
var A,B,aj,ak,C,d,f,al,am,an,g,ao,ap,aq,ar,as int32
var at,au,av,D,aw,E,F,ax,G,ay,az int32
_,_,_=S,ar,au
h=0
H=m.G0
b=H-32
m.G0=b
n= *_i32(a,uint32(l0)+116)
if n!=0{goto h
}
o=h
i:p=8785150
q=8470468
J= *_i32(a,uint32(o)+8)
K=Fn37997(m,p)
a=m.M
r=Fn13251(m,J,p,K)
a=m.M
if r==0{goto j
}
L= *_i32(a,uint32(r))
N=Fn37997(m,q)
a=m.M
O=Fn13251(m,L,q,N)
a=m.M
i=O
k:if i==0{j=h
goto d
}
P=Fn13668(m,i)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{j=h
goto d
}
R= *(*int32)(unsafe.Add(a,_consts[1]))
S=Fn11547(m,b+16,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+16)
*_i32(a,uint32(U-8))=l2
s= *_i32(a,uint32(l0)+116)
if s!=0{goto l
}
t=0
m:Fn11245(m,t,8785150,8897572,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn13803(m,b+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
j=1
d:u= *_i32(a,uint32(l0)+116)
if u!=0{goto n
}
v=0
o:w=8785150
x=8749403
Z= *_i32(a,uint32(v)+8)
aa=Fn37997(m,w)
a=m.M
y=Fn13251(m,Z,w,aa)
a=m.M
if y==0{goto p
}
ab= *_i32(a,uint32(y))
ac=Fn37997(m,x)
a=m.M
ad=Fn13251(m,ab,x,ac)
a=m.M
k=ad
q:if k==0{goto e
}
ae=Fn13668(m,k)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto e
}
l= *_i32(a,uint32(l1)+32)
e=0
if l==e{c=e
goto b
}
ag= *_i32(a,uint32(l))
if ag!=0{c=e
goto b
}
z= *_i32(a,uint32(l)+1896)
if z==0{c=e
goto b
}
ah= *_i32(a,uint32(z)+676)
c=ah
b:if c==0{goto f
}
if c==0{goto r
}
ai= *_i32(a,uint32(c))
A=ai
s:if A<=0{goto f
}
B=Fn13254(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=B
if c==0{goto t
}
ak= *_i32(a,uint32(c))
C=ak
u:if C<=0{goto g
}
d=0
v:f=0
if c==f{g=f
goto c
}
if d<0{g=f
goto c
}
al= *_i32(a,uint32(c))
if al<=d{g=f
goto c
}
am= *_i32(a,uint32(c)+4)
an= *_i32(a,uint32(am+d<<2))
g=an
c:ao=Fn20025(m,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[1]))
ar=Fn11547(m,b+16,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+16)
*_i32(a,uint32(at-8))=ao
au=Fn13301(m,B,b+16)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
D=d+1
if c==0{goto w
}
aw= *_i32(a,uint32(c))
E=aw
x:if D<E{d=D
goto v
}
g:F= *_i32(a,uint32(l0)+116)
if F!=0{goto y
}
G=0
z:Fn11245(m,G,8785150,8749467,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn13803(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e:m.G0=b+32
return j
h:I= *_i32(a,uint32(n)+20)
o=I
goto i
j:i=0
goto k
a:return 0
l:V= *_i32(a,uint32(s)+20)
t=V
goto m
n:Y= *_i32(a,uint32(u)+20)
v=Y
goto o
p:k=0
goto q
f: *_i32(a,uint32(b)+8)=1
goto g
r:A= -1
goto s
t:C= -1
goto u
w:E= -1
goto x
y:ax= *_i32(a,uint32(F)+20)
G=ax
goto z
}
func Fn716(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,D,b,d,E,e,F,G,j,k,H,l,f,I,J,n int32
var o,K,p,g,L,q,N,O,h,P,r,Q,R,s,t,c int32
var S,T,U,V,u,v,w,x,y,z,A,B,C,W int32
var X,Y,Z,aa int64
i=0
D=m.G0
b=D-16
m.G0=b
*_i64(a,uint32(b)+8)= -1
*_i64(a,uint32(b))=0
d= *_i32(a,uint32(l0)+28)
if uint32(d-5)<=4294967292{goto e
}
e=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto f
}
j=1
k=Fn11520(m,e,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if k==0{u=e
v=j
goto c
}
l=k
g:f=l0- -64
I=int32(*_u8(a,uint32(l0)+72))
if I==6{goto h
}
n=2
o=Fn11520(m,f,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if o==0{u=f
v=n
goto c
}
p=o
i:if d==2{goto b
}
g=l0+80
L=int32(*_u8(a,uint32(l0)+88))
if L==4{goto j
}
q=3
N=Fn11526(m,g,b+8,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{s=g
t=q
goto k
}
l:if d!=4{goto b
}
h=l0+96
P=int32(*_u8(a,uint32(l0)+104))
if P==4{goto m
}
r=4
Q=Fn11526(m,h,b,r)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto b
}
s=h
t=r
k:w=s
x=t
y=0
n:z=w
A=y
B=x
C=9
o:Fn11503(m,C,B,0,A,z)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d:m.G0=b+16
return
e:Fn11502(m,2,4)
a=m.M
E=m.ExcPending
if E==0{z=i
A=0
B=i
C=1
goto o
}
a:return
c:w=u
x=v
y=4
goto n
f:G= *_i32(a,uint32(e))
l=G
goto g
h:J= *_i32(a,uint32(f))
p=J
goto i
b:c=Fn691(m,l,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if c==0{goto p
}
T= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=T+1
Z= *_i64(a,uint32(b)+8)
aa= *_i64(a,uint32(b))
Fn717(m,c,p,l1,Z,aa)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=V-1
goto d
j:X= *_i64(a,uint32(g))
*_i64(a,uint32(b)+8)=X
goto l
m:Y= *_i64(a,uint32(h))
*_i64(a,uint32(b))=Y
goto b
p: *_i32(a,uint32(l1)+8)=2
goto d
}
func Fn722(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,d,h,i,j,e,c,f,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=k,n,p,r,t,v,x,z,B,D,F,H,J,L,O,R
_,_,_=T,V,X
Fn13406(m,10380080,l1,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=Fn38022(m,18)
a=m.M
if b==0{goto c
}
switch int32(11){case 0:goto d
case 1,8,13:goto e
default:e= -34
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 9:goto k
case 10:goto l
case 11:goto m
case 12:goto n
case 14:goto o
case 15:goto p
}
q:c=e
b:if c!=0{goto r
}
Fn38023(m,b)
a=m.M
f=0
s: *(*int32)(unsafe.Add(a,_consts[3]))=f
k=Fn11936(m,9233382,18,1,1,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn11936(m,9233367,14,2,1,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn11936(m,9294509,19,256,1,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn11936(m,9259385,22,512,1,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn11936(m,9166870,19,1,1,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn11936(m,9294529,24,2,1,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn11936(m,9294483,25,4,1,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn11936(m,9185063,16,1,1,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn11936(m,9226878,13,0,1,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn11936(m,9227539,19,1,1,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn11936(m,9226401,26,2,1,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn11936(m,9226374,26,3,1,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn11936(m,9228524,19,4,1,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn11936(m,9226454,26,5,1,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn11936(m,9226428,25,6,1,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[3]))
R=Fn11939(m,9247819,12,Q,1,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn11936(m,9228717,18,10,1,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn11936(m,9228694,18,44,1,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn11935(m,9184507,16,0,1,l1)
a=m.M
Y=m.ExcPending
if Y==0{return 0
}
a:return 0
m:j=Fn685(m,b,9373674)
a=m.M
e=j+1
goto q
k: *_i32(a,uint32(b))=1
c=0
goto b
t:c=i+1
goto b
l:h= *(*int32)(unsafe.Add(a,_consts[2]))
i=Fn685(m,b,h)
a=m.M
goto t
c:c=17
goto b
p: *_i32(a,uint32(b))=1088
c=0
goto b
e:d=0
*_i32(a,uint32(b))=d
c=d
goto b
i: *_i32(a,uint32(b))=250
c=0
goto b
h: *_i32(a,uint32(b))=2
c=0
goto b
g: *_i32(a,uint32(b))=10000000
c=0
goto b
f: *_i32(a,uint32(b))=2
c=0
goto b
n: *_i32(a,uint32(b))=20000000
c=0
goto b
j: *_i32(a,uint32(b))=10000000
c=0
goto b
o: *_i32(a,uint32(b))=1
c=0
goto b
d: *_i32(a,uint32(b))=1
c=0
goto b
r:f=b
goto s
}
func Fn1010(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,v,b,g,w,h,x,c,i,j,y,z,k,l,n,o int32
var A,B,p,q,C,D,E,F,d,f,G,H,r,I,J,K int32
var L,s,N,t,u,O,P int32
var Q,R int64
e=0
v=m.G0
b=v-32
m.G0=b
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=0
g=1
w= *_i32(a,uint32(l0)+28)
if w!=g{goto e
}
c=l0+48
i=int32(*_u8(a,uint32(l0)+56))
if i==6{goto f
}
if i==4{goto g
}
j=1
y=Fn11533(m,c,b+24,b+16,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto b
}
k=c
l=j
n=9
o=28
h:Fn11503(m,n,l,0,o,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c:m.G0=b+32
return
b:p= *_i32(a,uint32(l0)+16)
q=p-8
C= *_i32(a,uint32(q))
if C!=0{goto i
}
d=0
*_i32(a,uint32(b)+12)=d
f= *_i32(a,uint32(b)+24)
R= *_i64(a,uint32(b)+16)
*_i32(a,uint32(b)+28)=d
if f==d{goto j
}
r=f+20
I= *_i32(a,uint32(f)+16)
J=Fn1060(m,b+12,r,r+I,0,b+28,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto k
}
s= *_i32(a,uint32(b)+28)
if s<0{goto l
}
N= *_i32(a,uint32(b)+12)
t=s
u=N
m: *_i32(a,uint32(q))=u
*_i32(a,uint32(p-12))=t
goto c
f:B= *_i32(a,uint32(c))
*_i32(a,uint32(b)+24)=B
goto b
e:h=1
Fn11502(m,h,h)
a=m.M
x=m.ExcPending
if x==0{k=e
l=e
n=g
o=0
goto h
}
a:return
g: *_i32(a,uint32(b)+24)=0
Q= *_i64(a,uint32(c))
*_i64(a,uint32(b)+16)=Q
goto b
i:D= *(*int32)(unsafe.Add(a,_consts[4]))
E= *_i32(a,uint32(D)+4)
Fn12053(m,E+20,8884994)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
d:Fn1045(m,b+12)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
l: *_i32(a,uint32(b))=2147483647
Fn11511(m,1,9102204,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
j:G=Fn1042(m,R)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
t=d
u=G
goto m
k:Fn11511(m,1,9057686,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
goto d
}
func Fn1213(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,O,c,P,u,Q,h,b,R,S,e,T,v,U,i,j int32
var w,x,y,f,z,g,A,V,k,B,l,W,C,X,Y,n int32
var D,Z,aa,ab,ac,E,ad,F,ae,G,H,I,J,o,p,q int32
var r,s,af int32
var K,ag,t,L,ah,ai,N int64
d=0
O=m.G0
c=O-16
m.G0=c
P= *_i32(a,uint32(l0)+28)
if P!=3{goto h
}
h=l0+48
b= *(*int32)(unsafe.Add(a,_consts[5]))
R=int32(*_u8(a,uint32(l0)+56))
if R==8{goto i
}
k=b
j:B=1
if k!=0{goto k
}
o=9
p=h
q=d
r=B
s=18
d:Fn11503(m,o,r,q,s,p)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e:m.G0=c+16
return
h:u=3
Fn11502(m,u,u)
a=m.M
Q=m.ExcPending
if Q==0{o=1
p=d
q=d
r=d
s=0
goto d
}
a:return
f:o=J
p=G
q=H
r=I
s=0
goto d
k:ae= *_i32(a,uint32(k)+4)
G=h
H=ae+20
I=B
J=3
goto f
b:l=l0- -64
W=int32(*_u8(a,uint32(l0)+72))
if W==4{goto l
}
C=2
X=Fn11526(m,l,c+8,C)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto m
}
ag= *_i64(a,uint32(c)+8)
t=ag
n:n= *_i32(a,uint32(l0)+48)
L=1
if uint64(t-L)<=uint64(L){goto o
}
Fn11511(m,2,8714234,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(n-4))=1
*_i32(a,uint32(l1)+8)=2
goto e
i:if b==0{goto b
}
S= *_i32(a,uint32(h))
e= *_i32(a,uint32(S)+16)
if e==b{goto b
}
T=int32(*_u8(a,uint32(b)+16))
if T&1!=0{goto p
}
y=e
q:f= *_i32(a,uint32(y)+8)
z=base.B2i32(f==b)
if f==b{g=z
goto c
}
if f!=0{y=f
goto q
}
g=z
c:A=g
r:if A!=0{goto b
}
V= *(*int32)(unsafe.Add(a,_consts[5]))
k=V
goto j
p:v= *_i32(a,uint32(e)+312)
if v==0{goto s
}
U= *_i32(a,uint32(e)+328)
i=U
j=v-1
t:w= *_i32(a,uint32(i))
x=base.B2i32(w==b)
if w==b{g=x
goto c
}
if j!=0{i=i+4
j=j-1
goto t
}
g=x
goto c
s:A=0
goto r
l:K= *_i64(a,uint32(l))
*_i64(a,uint32(c)+8)=K
t=K
goto n
m:G=l
H=d
I=C
J=9
goto f
g: *_i64(a,uint32(c))=N
E=Fn24444(m,Z,base.I32_wrap_i64(t),c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(n-4))=E
if E!=0{goto u
}
F=3
v: *_i32(a,uint32(l1)+8)=F
goto e
w:ai=Fn13641(m,D,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
N=ai
goto g
o:D=l0+80
Z= *_i32(a,uint32(n-8))
aa=int32(*_u8(a,uint32(l0)+88))
if aa!=4{goto w
}
ah= *_i64(a,uint32(D))
N=ah
goto g
u:F=2
goto v
}
func Fn1246(m*base.Module,l0 int32)int32{a:=m.M
var q,am,n,b,B,an,C,ao,ap,aq,ar,as,c,r,at,au int32
var av,aw,ax,ay,o,e,s,D,E,F,az,G,H,I,J,K int32
var t,L,N,O,P,aA,Q,u,f,R,aB,aC,d,v,aD,aE int32
var aF,aG,aH,aI,p,g,w,S,T,U,aJ,V,W,X,Y,Z int32
var x,aa,ab,ac,ad,aK,ae,y,h,af,aL,aM,i,ag,aN,aO int32
var aP,aQ,aR,j,aS,ah,ai,aj,ak,k,l,aT,al,aU,z int32
var aV,aW,A int64
_,_=ar,aE
q=0
am=m.G0
n=am-16
m.G0=n
b= *_i32(a,uint32(l0))
B= *_i32(a,uint32(b)+16)
if B==q{z=q
goto c
}
Fn11415(m,B)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
C=n+8
ao=Fn11452(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+8)
aV=int64(*_u32(a,uint32(b)+12))
ar=Fn11225(m,aq,aV,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=ao
r=1024
h:at= *_i32(a,uint32(b)+8)
au=Fn11213(m,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{j=c
goto b
}
aw= *_i32(a,uint32(b)+8)
ax=Fn11221(m,aw,c,15,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{j=c
goto b
}
o=c
d:e=o+1
s=int32(*_i8(a,uint32(o)))
D=s&255
if D==32{o=e
goto d
}
if 4294967290<uint32(s-14){o=e
goto d
}
E=1
switch D-43{case 0:F=E
goto e
default:case 2:goto i
}
G=e-1
H=s
I=E
j:J=0
K=H-48
if uint32(K)<=9{goto k
}
u=J
l:if I!=0{goto m
}
f=u
n:if uint32(r)<=uint32(f){goto o
}
d=c
v=r
p:aD= *_i32(a,uint32(b)+8)
aE=Fn11211(m,aD,d,f)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(b)+8)
aH=Fn11221(m,aG,d,15,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{j=d
goto b
}
p=d
f:g=p+1
w=int32(*_i8(a,uint32(p)))
S=w&255
if S==32{p=g
goto f
}
if 4294967290<uint32(w-14){p=g
goto f
}
T=1
switch S-43{case 0:U=T
goto g
default:case 2:goto q
}
V=g-1
W=w
X=T
r:Y=0
Z=W-48
if uint32(Z)<=9{goto s
}
y=Y
t:if X!=0{goto u
}
h=y
v:if uint32(v)<=uint32(h){goto w
}
i=d
ag=v
x:aN= *_i32(a,uint32(b)+8)
aO=Fn11211(m,aN,i,h)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=int32(*_u8(a,uint32(i)))
if aQ==0{c=i
r=ag
goto h
}
aR= *_i32(a,uint32(b)+8)
aW= *_i64(a,uint32(aR)+120)
*_u32(a,uint32(b)+12)=uint32(aW)
ai=i
aj=aO
y: *_i32(a,uint32(C)+4)=aj
*_i32(a,uint32(C))=ai
A= *_i64(a,uint32(n)+8)
*_i64(a,uint32(b)+16)=A
ak=base.I32_wrap_i64(A)
if ak==0{z=q
goto c
}
k=base.I32_wrap_i64(int64(uint64(A)>>32))
l=Fn11462(m,(k+28)&-8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l)+16)=k
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
al=l+20
if k!=0{goto z
}
A:aU=0
*_u8(a,uint32(k+al))=uint8(aU)
z=l
c:m.G0=n+16
return z
a:return 0
b:Fn11415(m,j)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
ah=0
ai=ah
aj=ah
goto y
e:az=int32(*_i8(a,uint32(e)))
G=e
H=az
I=F
goto j
i:F=0
goto e
k:t=G+1
L=K
N=J
B:O=10
P=N*O-L
aA=int32(*_i8(a,uint32(t)))
Q=aA-48
if uint32(Q)<uint32(O){t=t+1
L=Q
N=P
goto B
}
u=P
goto l
m:f=0-u
goto n
o:if 4294966271<uint32(f){j=c
goto b
}
R=f+1024
aB=Fn11463(m,c,R)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
d=aB
v=R
goto p
g:aJ=int32(*_i8(a,uint32(g)))
V=g
W=aJ
X=U
goto r
q:U=0
goto g
s:x=V+1
aa=Z
ab=Y
C:ac=10
ad=ab*ac-aa
aK=int32(*_i8(a,uint32(x)))
ae=aK-48
if uint32(ae)<uint32(ac){x=x+1
aa=ae
ab=ad
goto C
}
y=ad
goto t
u:h=0-y
goto v
w:if 4294966271<uint32(h){j=d
goto b
}
af=h+1024
aL=Fn11463(m,d,af)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
i=aL
ag=af
goto x
z:base.MemoryCopy(m,al,ak,k)
goto A
}
func Fn1642(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,aA,R,S,T,r,s,U,aB,V,aC,W,t,X,u int32
var aD,Y,Z,aa,v,w,ab,aE,ac,aF,ad,x,ae,y,j,k int32
var e,af,z,A,B,ag,aG,ah,f,aH,aI,ai,c,g,C,aj int32
var D,ak,aJ,aK,al,aL,l,am,aM,n,an,E,F,ao,aN,ap int32
var o,G,H,I,aq,aO,ar,h,J,as,K,L,at,aP,au,p int32
var av,aw,aQ,ax,N,O,aR,P,aS,ay,q,aT,az,Q,d int32
i=0
b=l0
h:aA= *_i32(a,uint32(b)+4)
switch aA-1{case 0:goto n
default:case 8,12:goto o
case 10,13:d=i
goto a
}
P= *_i32(a,uint32(b)+20)
if P==0{d=i
goto a
}
aS= *_i32(a,uint32(P)+4)
if aS==1{b=P
goto h
}
d=i
a:return d
o:if b==0{goto i
}
ay= *_i32(a,uint32(b)+12)
if ay==0{goto i
}
q=ay
p:aT= *_i32(a,uint32(q)+4)
if aT==1{goto q
}
az= *_i32(a,uint32(q)+24)
if az!=0{q=az
goto p
}
i:Q=0
r:if Q!=0{b=Q
goto h
}
d=i
goto a
n:if l1==0{goto j
}
R= *_i32(a,uint32(l1)+16)
if R==3{goto s
}
Y=R
t:if Y!=5{goto j
}
Z=l1+20
aa=8565601
if Z==aa{goto u
}
v=Z
w=aa
ab=5
v:aE=int32(*_u8(a,uint32(v)))
ac=int32(*_u8(a,uint32(aE)+uint32(_consts[6])))
aF=int32(*_u8(a,uint32(w)))
ad=int32(*_u8(a,uint32(aF)+uint32(_consts[6])))
if ac==ad{goto w
}
y=ac-ad
k:if y==0{return 9437078
}
j:j=l1+20
if l1!=0{goto x
}
k=0
y:e=b
z:af= *_i32(a,uint32(e)+36)
if af==0{goto l
}
z= *_i32(a,uint32(af)+12)
if z==k{goto A
}
if z==0{goto B
}
if k==0{goto C
}
A=z
B=k
D:ag=int32(*_u8(a,uint32(A)))
aG=int32(*_u8(a,uint32(B)))
if ag!=aG{goto E
}
ah=1
if ag!=0{A=A+ah
B=B+ah
goto D
}
f=1
c:if f==0{goto l
}
aH= *_i32(a,uint32(e)+36)
aI= *_i32(a,uint32(aH)+8)
return aI
s:S=l1+20
T=8792038
if S==T{goto F
}
r=S
s=T
U=3
G:aB=int32(*_u8(a,uint32(r)))
V=int32(*_u8(a,uint32(aB)+uint32(_consts[6])))
aC=int32(*_u8(a,uint32(s)))
W=int32(*_u8(a,uint32(aC)+uint32(_consts[6])))
if V==W{goto H
}
u=V-W
m:if u==0{goto I
}
aD= *_i32(a,uint32(l1)+16)
Y=aD
goto t
F:u=0
goto m
J:u=0
goto m
H:t=1
X=U-t
if X!=0{r=r+t
s=s+t
U=X
goto G
}
goto J
I:return 8994066
u:y=0
goto k
K:y=0
goto k
w:x=1
ae=ab-x
if ae!=0{v=v+x
w=w+x
ab=ae
goto v
}
goto K
x:k=j
goto y
L:d=N
goto a
l:ai= *_i32(a,uint32(e)+44)
if ai!=0{goto M
}
N:N=0
O= *_i32(a,uint32(e)+20)
if O==N{d=N
goto a
}
aR= *_i32(a,uint32(O)+4)
if aR==1{e=O
goto z
}
goto L
A:f=1
goto c
B:f=0
goto c
C:f=0
goto c
E:f=0
goto c
M:c=ai
O:g= *_i32(a,uint32(c)+36)
if g==0{goto b
}
C= *(*int32)(unsafe.Add(a,_consts[7]))
aj=0
D= *_i32(a,uint32(g)+16)
if C==D{goto P
}
if D&1!=0{goto Q
}
ak=D
R:if ak!=0{l=aj
goto e
}
aJ= *_i32(a,uint32(g)+8)
aK=Fn15581(m,aJ,C)
a=m.M
if aK==0{l=aj
goto e
}
al=1
aL= *_i32(a,uint32(g)+16)
if aL!=0{l=al
goto e
}
*_i32(a,uint32(g)+16)=C
l=al
e:am=l
S:if am==0{goto b
}
aM= *_i32(a,uint32(c)+36)
n= *_i32(a,uint32(aM)+12)
if l1!=0{goto T
}
if n!=0{goto b
}
J= *_i32(a,uint32(c)+8)
as=8565601
if J==as{goto U
}
if J==0{goto V
}
K=J
L=as
W:at=int32(*_u8(a,uint32(K)))
aP=int32(*_u8(a,uint32(L)))
if at!=aP{goto X
}
au=1
if at!=0{K=K+au
L=L+au
goto W
}
p=1
f:if p==0{goto b
}
Y:av= *_i32(a,uint32(c)+12)
if av!=0{goto Z
}
aa:return 0
b:ax= *_i32(a,uint32(c)+24)
if ax!=0{c=ax
goto O
}
goto N
P:am=1
goto S
Q:ak=0
goto R
T:an=8565601
if n==an{goto ab
}
if n==0{goto ac
}
E=n
F=an
ad:ao=int32(*_u8(a,uint32(E)))
aN=int32(*_u8(a,uint32(F)))
if ao!=aN{goto ae
}
ap=1
if ao!=0{E=E+ap
F=F+ap
goto ad
}
o=1
g:if o==0{goto b
}
G= *_i32(a,uint32(c)+8)
if G==j{goto af
}
if G==0{goto ag
}
if j==0{goto ah
}
H=G
I=j
ai:aq=int32(*_u8(a,uint32(H)))
aO=int32(*_u8(a,uint32(I)))
if aq!=aO{goto aj
}
ar=1
if aq!=0{H=H+ar
I=I+ar
goto ai
}
h=1
d:if h!=0{goto Y
}
goto b
ab:o=1
goto g
ac:o=0
goto g
ae:o=0
goto g
af:h=1
goto d
ag:h=0
goto d
ah:h=0
goto d
aj:h=0
goto d
U:p=1
goto f
V:p=0
goto f
X:p=0
goto f
Z:aw= *_i32(a,uint32(av)+40)
aQ=int32(*_u8(a,uint32(aw)))
if aQ!=0{d=aw
goto a
}
goto aa
q:Q=q
goto r
}
func Fn2425(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,d,n,B,C,e,D,o,E,F,G,p,g,q,r,f int32
var b,H,I,s,J,K,L,h,i,N,O,P,t,j,u,v int32
var Q,w,R,S,T,k,x,y,l,U,V,z,W,X,c int32
A=m.G0
d=A-16
m.G0=d
if l3!=1{goto e
}
p= *_i32(a,uint32(l2)+100)
*_i32(a,uint32(l2)+100)=p& -13
g=l1+4108
q=12
r=p&q
f=l1+q
b=f
f:H=Fn11213(m,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto g
}
y=b
h:l=g-y
i:U= *_i32(a,uint32(l2)+100)
*_i32(a,uint32(l2)+100)=U&-13|r
if 4095<l{goto b
}
V= *_i32(a,uint32(l1)+4)
z=4096-l
W=Fn2414(m,l0,V,f,z)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=z{c= -1
goto c
}
b:c=0
c:m.G0=d+16
return c
e:n=l1+12
j:B=Fn11213(m,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto b
}
e=Fn11211(m,l2,n,4096)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e==0{goto b
}
o= -1
if e<0{c=o
goto c
}
E= *_i32(a,uint32(l1)+4)
F=Fn2414(m,l0,E,n,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=e{c=o
goto c
}
if l4==0{goto j
}
goto b
a:return 0
g:s=g-b
J=Fn11221(m,l2,b,s,d+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{l=s
goto i
}
L= *_i32(a,uint32(d)+12)
h=b+L
i=h-1
N=int32(*_u8(a,uint32(i)))
if N!=10{goto k
}
O=10
*_u8(a,uint32(h))=uint8(O)
P=13
*_u8(a,uint32(i))=uint8(P)
t=h
l:j=1
u=t+j
v=g-u
if j<v{k=u
x=j
goto d
}
Q= *_i32(a,uint32(l1)+4)
w=4096-v
R=Fn2414(m,l0,Q,f,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==w{k=f
x=l4^1
goto d
}
T= *_i32(a,uint32(l2)+100)
*_i32(a,uint32(l2)+100)=T&-13|r
c= -1
goto c
k:t=i
goto l
d:if x!=0{b=k
goto f
}
y=k
goto h
}
func Fn2526(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var I,d,k,J,l,K,n,e,o,p,f,c,L,q,N,i int32
var j,r,s,t,g,u,h,v,O,w,x,P,Q,y,R,S int32
var z,A,B,C,T,D,U,E,V,W,X,Y,Z,aa,F,ab int32
var b int32
var G,H,ac int64
I=m.G0
d=I-16
m.G0=d
*_i64(a,uint32(d)+8)=0
if l2!=0{goto f
}
k=8
g:J= *_i32(a,uint32(l0)+28)
if J!=1{goto h
}
e=l0+48
o=int32(*_u8(a,uint32(l0)+56))
if o==8{goto i
}
w=o
j:if w&255!=4{goto k
}
y=e
l:G= *_i64(a,uint32(y))
H=G-1
if 4<uint64(H){goto m
}
switch base.I32_wrap_i64(H)-1{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
default:}
W= *(*int32)(unsafe.Add(a,_consts[8]))
b=W
a:ac=int64(*_i32(a,uint32(k+b)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ac
r:m.G0=d+16
return
f:k=12
goto g
m:if G<=0{goto s
}
F=26996420
t:ab= *_i32(a,uint32(F))
b=ab
goto a
q:aa= *(*int32)(unsafe.Add(a,_consts[9]))
b=aa
goto a
p:Z= *(*int32)(unsafe.Add(a,_consts[10]))
b=Z
goto a
o:Y= *(*int32)(unsafe.Add(a,_consts[11]))
b=Y
goto a
n:X= *(*int32)(unsafe.Add(a,_consts[12]))
b=X
goto a
c:V= *_i32(a,uint32(E-8))
b=V
goto a
u:D= *_i32(a,uint32(e))
if D!=0{E=D
goto c
}
U= *(*int32)(unsafe.Add(a,_consts[8]))
b=U
goto a
d:Fn11503(m,A,B,C,0,z)
a=m.M
T=m.ExcPending
if T!=0{goto e
}
goto r
h:l=1
Fn11502(m,l,l)
a=m.M
K=m.ExcPending
if K==0{n=0
z=n
A=1
B=0
C=n
goto d
}
e:return
v:R= *(*int32)(unsafe.Add(a,_consts[13]))
S= *_i32(a,uint32(R)+4)
z=e
A=7
B=x
C=S+20
goto d
i:p= *_i32(a,uint32(e))
f= *_i32(a,uint32(p)+16)
c= *(*int32)(unsafe.Add(a,_consts[13]))
if f==c{E=p
goto c
}
L=int32(*_u8(a,uint32(c)+16))
if L&1!=0{goto w
}
t=f
x:g= *_i32(a,uint32(t)+8)
u=base.B2i32(g==c)
if g==c{h=u
goto b
}
if g!=0{t=g
goto x
}
h=u
b:v=h
y:if v!=0{goto u
}
O=int32(*_u8(a,uint32(l0)+56))
w=O
goto j
w:q= *_i32(a,uint32(f)+312)
if q==0{goto z
}
N= *_i32(a,uint32(f)+328)
i=N
j=q-1
A:r= *_i32(a,uint32(i))
s=base.B2i32(r==c)
if r==c{h=s
goto b
}
if j!=0{i=i+4
j=j-1
goto A
}
h=s
goto b
z:v=0
goto y
k:x=1
P=Fn11526(m,e,d+8,x)
a=m.M
Q=m.ExcPending
if Q!=0{goto e
}
if P==0{goto v
}
y=d+8
goto l
s:F=27082820
goto t
}
func Fn3298(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,C,c,D,l,E,n,F,g,G,H,o,p,I,q,r int32
var s,t,J,h,K,u,L,N,O,P,Q,b,i,e,R,S int32
var T,d,U,V,v,j,W,X,w,x,Y,k,Z,y,z,A int32
var aa,ab,ac,ad,B,ae,af int32
_,_=U,ae
f=0
C=m.G0
c=C-80
m.G0=c
Fn3096(m,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
l=1
E= *_i32(a,uint32(l0)+28)
if E!=l{goto d
}
g=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==6{goto e
}
o=1
p=Fn11520(m,g,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if p!=0{h=p
goto c
}
q=g
r=o
s=9
t=4
f:Fn11503(m,s,r,0,t,q)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g:m.G0=c+80
return
a:return
c:K= *_i32(a,uint32(h)+16)
*_i32(a,uint32(c)+76)=0
u=2
*_u16(a,uint32(c)+16)=uint16(u)
*_i32(a,uint32(c)+12)=26254004
L=Fn3115(m,c+12,h+20,K,c+76)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L== -1{goto h
}
Q=m.G0
b=Q-240
m.G0=b
i=0
*_i32(a,uint32(b)+236)=i
*_i32(a,uint32(b)+232)=i
e=b+120
base.MemoryFill(m,e,i,int32(112))
R=Fn33582(m,c+12,e,b+232)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+232)
if T<=0{goto i
}
j:Fn35641(m,R)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+236)
Fn35641(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
m.G0=b+240
*_i64(a,uint32(l1))=base.I64_extend_i32_s(ac)
B=4
k: *_i32(a,uint32(l1)+8)=B
ae=Fn35521(m,c+12)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto g
d:n=1
Fn11502(m,n,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
q=f
r=f
s=l
t=0
goto f
e:H= *_i32(a,uint32(g))
h=H
goto c
h:O= *_i32(a,uint32(c)+76)
Fn3101(m,O,9383050)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
B=u
goto k
i:d=b+8
base.MemoryFill(m,d,int32(0),int32(112))
U=Fn35666(m,e,8572686,d,b+232)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
v=b+236
j=b+232
if j!=0{goto l
}
b:Fn35641(m,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto j
l:W= *_i32(a,uint32(j))
if 0<W{goto b
}
if d!=0{goto m
}
A=1
n: *_i32(a,uint32(j))=A
goto b
m:X= *_i32(a,uint32(d)+4)
w= *_i32(a,uint32(d)+88)
if w&-268435456== -536870912{goto o
}
y=0
z=0
p:if v!=0{goto q
}
r:if z!=0{goto b
}
A=17
goto n
o:x=w&268435455
if x!=0{goto s
}
k=26272376
t:Z= *_i32(a,uint32(k))
y=Z
z=k+4
goto p
s:Y= *_i32(a,uint32(X+20)+4)
k=Y+x<<2
goto t
q: *_i32(a,uint32(v))=y
goto r
}
func Fn3381(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,p,b,q,r,s,t,i,u,v,f,w,c,j,x,d int32
var k,y,l,z,g,A,B,C,D,n,E,F,G int32
var o,H,e float64
h=0
p=m.G0
b=p-32
m.G0=b
*_i32(a,uint32(b)+20)=h
Fn3096(m,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+24))
t= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if s==8{goto e
}
i=0
f:u=Fn11539(m,r,i,8805101,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto c
}
f= *_i32(a,uint32(b)+24)
w= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(w))
j=c-16
Fn3096(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d= *_i32(a,uint32(c-8))
if d==0{goto g
}
if uint32(f)<=19{goto h
}
*_i32(a,uint32(c-12))=16
b:n=c-12
E= *_i32(a,uint32(n))
*(*int32)(unsafe.Add(a,_consts[15]))=E
F= *_i32(a,uint32(n))
if F<=0{goto c
}
Fn3104(m,j,8884090)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c:m.G0=b+32
return
a:return
e:i=l0+16
goto f
g:k=0
Fn13876(m,k,8656183,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
h:if f!=12{goto i
}
o=float64(-1)
if d==0{e=o
goto d
}
g=Fn15043(m,d,25862280,25838992,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if g==0{e=o
goto d
}
B= *_i32(a,uint32(g))
C= *_i32(a,uint32(B)+200)
H=m.T0[C].(func(*base.Module,int32)float64)(m,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=H
d:if base.F64_eq(e,float64(-1))!=0{goto j
}
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=e
goto b
i:l=Fn33866(m,d,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if l!= -1{*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(l)
goto b
}
*_i32(a,uint32(c-12))=16
goto b
j: *_i32(a,uint32(c-12))=16
goto b
}
func Fn3544(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,w,b,x,g,y,h,z,e,A,B,i,j,C,k,l int32
var n,o,D,f,p,E,q,c,F,G,H,I,J,K,L,N int32
var O,P,Q,r,s,R,S,t,T,u,U,V,v,W,X int32
d=0
w=m.G0
b=w-16
m.G0=b
Fn3096(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+8)=0
g=1
y= *_i32(a,uint32(l0)+28)
if y!=g{goto e
}
e=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto f
}
i=1
j=Fn11520(m,e,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if j!=0{f=j
goto c
}
k=e
l=i
n=9
o=4
g:Fn11503(m,n,l,0,o,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+16
return
a:return
c:p= *_i32(a,uint32(f)+16)
if 4096<=uint32(p){goto h
}
if p!=0{goto i
}
q=0
j:c=Fn35681(m,q,b+8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[15]))=G
H= *_i32(a,uint32(b)+8)
if 0<H{goto k
}
Fn35239(m,c,b+8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[15]))=K
L= *_i32(a,uint32(b)+8)
if 0<L{goto l
}
O=Fn35234(m,c,b+8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+8)
if 0<Q{goto m
}
s=O
n:R=Fn13257(m,s)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=R
t=Fn35238(m,c,b+12,b+8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if t!=0{goto o
}
d:Fn35233(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
e:h=1
Fn11502(m,h,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=d
l=d
n=g
o=0
goto g
f:B= *_i32(a,uint32(e))
f=B
goto c
h:Fn11511(m,1,8841766,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
i:q=f+20
goto j
k:Fn3097(m,0,8459926)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:Fn3097(m,0,8459952)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:r=0
*_i32(a,uint32(b)+8)=r
s=r
goto n
o:u=t
p:U= *_i32(a,uint32(b)+12)
Fn11572(m,l1,u,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
v=Fn35238(m,c,b+12,b+8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if v!=0{u=v
goto p
}
goto d
goto d
}
func Fn3589(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,v,b,w,l,x,f,y,n,z,A,g,B,o,C,D int32
var h,E,p,F,G,i,j,q,r,s,t,H,I,J,K,k int32
var c,d,L,u,N,O int32
var P,Q,R int64
e=0
v=m.G0
b=v-32
m.G0=b
Fn3096(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i64(a,uint32(b)+8)=1
l= *_i32(a,uint32(l0)+28)
if l&-2!=2{goto e
}
f=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==4{goto f
}
n=1
z=Fn11526(m,f,b+24,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{i=f
j=n
goto c
}
g:g=l0- -64
B=int32(*_u8(a,uint32(l0)+72))
if B==4{goto h
}
o=2
C=Fn11526(m,g,b+16,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{i=g
j=o
goto c
}
i:if l==2{goto b
}
h=l0+80
E=int32(*_u8(a,uint32(l0)+88))
if E==4{goto j
}
p=3
F=Fn11526(m,h,b+8,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto b
}
i=h
j=p
c:q=i
r=j
s=9
k:t=0
Fn11503(m,s,r,t,t,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d:m.G0=b+32
return
a:return
b:I= *_i32(a,uint32(b)+24)
J= *_i32(a,uint32(b)+16)
K= *_i32(a,uint32(b)+8)
k=Fn34585(m,I,J,K)
a=m.M
if k!=0{goto l
}
*(*int32)(unsafe.Add(a,_consts[15]))=1
Fn3097(m,0,8936886)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
e:Fn11502(m,2,3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
q=e
r=e
s=1
goto k
f:P= *_i64(a,uint32(f))
*_i64(a,uint32(b)+24)=P
goto g
h:Q= *_i64(a,uint32(g))
*_i64(a,uint32(b)+16)=Q
goto i
j:R= *_i64(a,uint32(h))
*_i64(a,uint32(b)+8)=R
goto b
l:c=Fn37997(m,k)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
u=d+20
if c!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
N=0
*_u8(a,uint32(c+u))=uint8(N)
goto d
m:base.MemoryCopy(m,u,k,c)
goto n
}
func Fn3844(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,g,A,B,o,h,C,D,p,q,E,r,F,i,G int32
var H,I,s,J,K,L,j,k,N,O,P,Q,R,f,t,S int32
var T,U,u,V,v,e,w,x,l,y,W,X,Y,Z,n,aa int32
var ab,z,ac,d int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(b)+8)
if g==0{goto f
}
A= *_i32(a,uint32(g)+24)
B= *_i32(a,uint32(g))
if B==7{goto g
}
o=21374400
h:h=A*36+o
if h==0{goto c
}
C=int32(*_u8(a,uint32(h)+33))
D=int32(*_u8(a,uint32(h)+32))
p=C
q=D
i:E=int32(*_u8(a,uint32(b)+25))
if E!=0{goto d
}
r=0
F= *_i32(a,uint32(l0))
i=Fn3907(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if i==0{d=r
goto b
}
H= *_i32(a,uint32(l1)+56)
if H==28{goto j
}
s=l1
k:J=Fn3910(m,l0,s,21374448)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{d=r
goto b
}
d:L=0
*_u8(a,uint32(b)+25)=uint8(L)
if q&1!=0{goto l
}
v= *_i32(a,uint32(b))
if v!=0{goto m
}
n: *_i64(a,uint32(b))=0
if l1==0{goto c
}
n=l1
o:aa= *_i32(a,uint32(n)+56)
if aa==28{d=n
goto b
}
Fn3865(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
z=Fn3864(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if z!=0{n=z
goto o
}
c:d=0
b:return d
f:p=1
q=0
goto i
g:o=21373696
goto h
a:return 0
j:I= *_i32(a,uint32(i)+56)
if I!=27{goto d
}
s=i
goto k
l:j= *_i32(a,uint32(c)+16)
k= *_i32(a,uint32(c)+12)
if k!=0{goto p
}
q:if j!=0{goto r
}
s:N= *_i32(a,uint32(b))
if c==N{goto t
}
u:P= *_i32(a,uint32(b)+4)
if c==P{goto v
}
w:Fn3830(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if l1==0{goto c
}
f=l1
x:t= *_i32(a,uint32(f)+56)
if t==28{d=f
goto b
}
if(p^-1|base.B2i32(t!=20))&1==0{goto y
}
z:Fn3865(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
u=Fn3864(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if u!=0{f=u
goto x
}
goto c
p: *_i32(a,uint32(k)+16)=j
goto q
r: *_i32(a,uint32(j)+12)=k
goto s
t:O= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b))=O
goto u
v:Q= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=Q
goto w
y:S= *_i32(a,uint32(l0)+20)
T= *_i32(a,uint32(S)+36)
if T==0{d=f
goto b
}
goto z
m:e=v
A:w= *_i32(a,uint32(e)+12)
x= *_i32(a,uint32(e))
if x!=0{goto B
}
e:X= *_i32(a,uint32(e)+20)
Y= *_i32(a,uint32(X))
Fn3762(m,Y,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if w!=0{e=w
goto A
}
goto n
B:l=x
C:y= *_i32(a,uint32(l)+40)
Fn3827(m,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if y!=0{l=y
goto C
}
goto e
goto e
}
func Fn4170(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,j,s,t,u,v,k,w,x,y,f,z,A,B int32
var l,C,D,b,E,F,G,n,g,h,o,e,H,i,I,c int32
var J int32
var K,d int64
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
j=int32(*_u8(a,uint32(l1)))
if j!=0{goto e
}
s=int32(*_u8(a,uint32(l0)+128))
if s!=1{goto c
}
t= *_i32(a,uint32(l0)+44)
u= *_i32(a,uint32(l0)+80)
Fn3912(m,t,u,13)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k= *_i32(a,uint32(l0)+32)
K= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(k)+16)=K
w=int32(*_u8(a,uint32(l0)+120))
if w&16==0{goto f
}
f=k
g:z=int32(*_u8(a,uint32(f)+44))
if z&1!=0{goto h
}
l=f
i:C= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(l0)+8)
b=m.T0[D].(func(*base.Module,int32,int32,int32)int32)(m,l0,l,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+32)=b
if b==0{goto j
}
d=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
G= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=G
c=l2
b:J=m.G0
m.G0=J+32
return c
d:base.Wasm_trap_unreachable()
for{}
c:n= *_i32(a,uint32(l0)+72)
g= *_i32(a,uint32(l0)+68)
if uint32(n)<uint32(g+1){goto k
}
i=g
l:I=45
*_u8(a,uint32(i))=uint8(I)
*_i32(a,uint32(l0))=3093
*_i32(a,uint32(l0)+68)=i+1
c=l1
goto b
e:if j!=45{goto c
}
*_i32(a,uint32(l0))=3094
c=l1+1
goto b
a:return 0
f:Fn4163(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+32)
f=y
goto g
h:Fn4164(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+32)
l=B
goto i
j:F= *_i32(a,uint32(l0)+124)
if F==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto b
}
c=l2
goto b
m: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
k:h= *_i32(a,uint32(l0)+64)
o=n-h+4097
e=Fn4328(m,h,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+64)=e
if e==0{goto m
}
*_i32(a,uint32(l0)+72)=e+o
i=e+(g-h)
goto l
}
func Fn4175(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,g,s,h,i,t,u,v,w,e,x,j,y,z int32
var k,A,l,n,B,C,o,D,E,b,F,G,H,I,J,f int32
var d,K int32
var c int64
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
g=int32(*_u8(a,uint32(l0)+128))
if g!=0{goto e
}
h=l1
f:i= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(i)+40)=5
*_i32(a,uint32(i)+4)=h
t=int32(*_u8(a,uint32(l1)))
switch t{case 0:goto g
default:case 9,10,12,13,32:goto h
case 62:f=l1
goto c
}
i:I= *_i32(a,uint32(l0)+44)
Fn3912(m,I,l1,31)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=l1
c: *_i32(a,uint32(l0))=3102
d=f
b:K=m.G0
m.G0=K+32
return d
d:base.Wasm_trap_unreachable()
for{}
e:s= *_i32(a,uint32(l0)+80)
h=s
goto f
g:if g==0{goto i
}
u= *_i32(a,uint32(l0)+44)
v= *_i32(a,uint32(l0)+80)
Fn3912(m,u,v,14)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e= *_i32(a,uint32(l0)+32)
x= *_i32(a,uint32(e)+44)
j=x|4
*_i32(a,uint32(e)+44)=j
y=int32(*_u8(a,uint32(l0)+120))
if y&16!=0{goto j
}
Fn4163(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k= *_i32(a,uint32(l0)+32)
A= *_i32(a,uint32(k)+44)
l=k
n=A
k:if n&1!=0{goto l
}
o=l
m:D= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(l0)+8)
b=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,l0,o,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+32)=b
if b==0{goto n
}
c=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
H= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=H
d=l2
goto b
h:f=l1+1
goto c
a:return 0
j:l=e
n=j
goto k
l:Fn4164(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+32)
o=C
goto m
n:G= *_i32(a,uint32(l0)+124)
if G==0{*_i32(a,uint32(l0)+124)=1
d=l2
goto b
}
d=l2
goto b
}
func Fn4471(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,w,c,n,o,x,g,y,z,p,q,A,b,h,r,s int32
var t,B,i,j,k,l,C,D,e,f,E,F,G,H,I,J int32
var K,u,L,N,O,P,Q,v int32
_=N
d=0
w=m.G0
c=w-16
m.G0=c
n= *_i32(a,uint32(l0)+28)
if uint32(n-3)<=4294967293{goto g
}
g=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==6{goto h
}
p=1
q=Fn11520(m,g,p)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if q!=0{b=q
goto d
}
i=9
j=g
k=p
l=4
e:Fn11503(m,i,k,0,l,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=c+16
return
c:f=Fn4414(m,e,2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if f==0{goto b
}
if f!=23248256{goto f
}
F=int32(*_u8(a,uint32(b)+5))
if F&2==0{goto f
}
*_i32(a,uint32(l1))=b
G=int32(*_u8(a,uint32(b)+4))
if G&64!=0{goto i
}
H= *_i32(a,uint32(b))
*_i32(a,uint32(b))=H+1
*_i32(a,uint32(l1)+8)=262
goto b
j:D= *_i32(a,uint32(h))
e=D
goto c
g:o=1
Fn11502(m,o,2)
a=m.M
x=m.ExcPending
if x==0{i=o
j=d
k=d
l=0
goto e
}
a:return
d:if n==1{e=d
goto c
}
h=l0- -64
r=int32(*_u8(a,uint32(l0)+72))
if r==6{goto j
}
if r==1{e=d
goto c
}
s=2
t=Fn11520(m,h,s)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if t!=0{e=t
goto c
}
i=9
j=h
k=s
l=5
goto e
h:z= *_i32(a,uint32(g))
b=z
goto d
f:I= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+12)=0
J= *(*int32)(unsafe.Add(a,_consts[16]))
K= *(*int32)(unsafe.Add(a,_consts[17]))
u=Fn4756(m,b+20,I,f,f,J,K,c+12)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=27983540
O= *(*int32)(unsafe.Add(a,_consts[18]))
P= *_i32(a,uint32(c)+12)
*(*int32)(unsafe.Add(a,_consts[18]))=O+P
*_i32(a,uint32(l1))=u
Q= *_i32(a,uint32(u)+4)
if Q&64!=0{goto k
}
v=262
l: *_i32(a,uint32(l1)+8)=v
goto b
i: *_i32(a,uint32(l1)+8)=6
goto b
k:v=6
goto l
}
func Fn4641(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,k,l,n,o,f,p,g,q,r,s,t,u,v,w,x int32
var h,i,y,z,A,B,C,D,E,F,G,H,I,j,J,K int32
var L,N,O,P,Q,R,S,T,U,V,b,c,d,W int32
e=0
k=m.G0
l=m.G4
if k-l<65536{goto g
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l1)+28)
switch o-1{case 0:goto h
case 1:goto i
case 2:goto j
default:}
if l0==61{goto k
}
S= *_i32(a,uint32(l1)+24)
T= *_i32(a,uint32(l1)+16)
U=m.T0[T].(func(*base.Module,int32,int32)int32)(m,l0,S)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if 0<=U{goto e
}
d= -1
d:W=m.G0
m.G0=W+32
return d
g:base.Wasm_trap_unreachable()
for{}
c:d=c
goto d
e:c=0
goto c
b: *_i32(a,uint32(l1)+28)=b
goto e
f:b=0
goto b
j:if l0==10{goto f
}
O= *_i32(a,uint32(l1)+24)
P= *_i32(a,uint32(l1)+16)
Q=m.T0[P].(func(*base.Module,int32,int32)int32)(m,l0,O)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if 0<=Q{b=e
goto b
}
d= -1
goto d
i:h= *_i32(a,uint32(l0&255<<2)+uint32(_consts[19]))
if h<0{goto l
}
H= *_i32(a,uint32(l1)+32)
I= *_i32(a,uint32(H<<2)+uint32(_consts[19]))
j=I<<4|h
m:J= *_i32(a,uint32(l1)+24)
K= *_i32(a,uint32(l1)+16)
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,j,J)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{b=e
goto b
}
d= -1
goto d
h:f=2
p= *_i32(a,uint32(l0&255<<(uint(f)%32))+uint32(_consts[19]))
if 0<=p{goto n
}
switch l0-10{case 0:goto f
default:case 3:b=3
goto b
}
g= -1
q= *_i32(a,uint32(l1)+24)
r= *_i32(a,uint32(l1)+16)
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,61,q)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<0{c=g
goto c
}
u= *_i32(a,uint32(l1)+24)
v= *_i32(a,uint32(l1)+16)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,l0,u)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if 0<=w{b=0
goto b
}
c=g
goto c
n: *_i32(a,uint32(l1)+32)=l0
b=f
goto b
a:return 0
l:i= -1
y= *_i32(a,uint32(l1)+24)
z= *_i32(a,uint32(l1)+16)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,61,y)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<0{c=i
goto c
}
C= *_i32(a,uint32(l1)+32)
D= *_i32(a,uint32(l1)+24)
E= *_i32(a,uint32(l1)+16)
F=m.T0[E].(func(*base.Module,int32,int32)int32)(m,C,D)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if 0<=F{j=l0
goto m
}
c=i
goto c
k:b=1
goto b
}
func Fn4756(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,q,r,b,e,j,k,l,f,d,g,s,h,n,t,u int32
var v,w,x,y,z,A,B,C,c,i,o,D,E,F int32
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
b=r-560
m.G0=b
*_i32(a,uint32(b)+552)=l1
*_i32(a,uint32(b)+556)=l0
*_i32(a,uint32(b)+28)=0
if l3==22572928{goto f
}
if l3==23240528{goto g
}
e=23254500
if l2==23240528{goto h
}
j=l3
i:if l2==22572928{goto j
}
k=j
k:if l2==23254368{goto l
}
l=k
m:f=l2
d=l
b: *_i64(a,uint32(b)+8)=0
g=Fn11462(m,l1+21)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+20)=l5
*_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+24)=g
h=g+20
*_i32(a,uint32(b))=h
*_i32(a,uint32(b)+4)=l1+h
if l1!=0{goto c
}
c=g
i=h
o=0
n: *_i32(a,uint32(l6))=o
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
*_i32(a,uint32(c)+16)=i-c-20
D=0
*_u8(a,uint32(i))=uint8(D)
if d!=23248256{goto d
}
E= *_i32(a,uint32(b)+20)
if E==4{goto d
}
F= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=F|512
d:m.G0=b+560
return c
e:base.Wasm_trap_unreachable()
for{}
f:f=23254500
d=l3
goto b
g:f=23254500
d=l3
goto b
h:j=e
goto i
j:k=e
goto k
l:l=e
goto m
a:return 0
c:n=b+32
t= *_i32(a,uint32(f)+32)
u=m.T0[t].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+556,b+552,n,128,b+28)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+552)
x= *_i32(a,uint32(d)+36)
m.T0[x].(func(*base.Module,int32,int32,int32,int32))(m,n,u,b,base.B2i32(w==0))
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+552)
if z!=0{goto c
}
A= *_i32(a,uint32(b))
B= *_i32(a,uint32(b)+12)
C= *_i32(a,uint32(b)+24)
c=C
i=A
o=B
goto n
}
func Fn4777(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var W,b,X,z,Y,Z,aa,A,ab,ac,ad,ae,af,ag,ah,B int32
var k,g,ai,l,n,e,C,o,D,E,F,p,aj,G,H,I int32
var ak,c,al,am,an,ao,ap,J,q,h,aq,r,s,f,K,t int32
var L,N,O,u,ar,P,Q,R,as,d,at,au,av,aw int32
var S,v,T,w,i,ax,U,x,V,y,j,ay int64
_,_,_,_=al,an,at,av
W=m.G0
b=W-32
m.G0=b
X=int32(*_u8(a,uint32(l2)+9))
if X!=0{goto g
}
h:Z=int32(*_u8(a,uint32(l5)))
if Z==1{goto i
}
ap= *_i32(a,uint32(l5)+4)
J= *_i32(a,uint32(ap))
q=int32(*_i8(a,uint32(l1)+20))
if 57<q{goto d
}
h= *_i32(a,uint32(l1)+16)
if q<=47{goto j
}
k:r=l1+20
s=b+8
f=0
K=int32(*_u8(a,uint32(r)))
t=base.B2i32(K==45)
L=r+t
U=int64(*_i8(a,uint32(L)))
if base.B2i32(1<uint32(h))&base.B2i32(U==48)!=0{d=f
goto b
}
if 19<h-t{d=f
goto b
}
x=U-48
*_i64(a,uint32(s))=x
if K==45{goto l
}
N=1
m:if h!=N{goto n
}
j=x
o:as=int32(*_u8(a,uint32(r)))
if as==45{goto p
}
if j<0{d=f
goto b
}
q:d=1
b:if d==0{goto d
}
ay= *_i64(a,uint32(b)+8)
at=Fn13303(m,J,ay,l2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
f:m.G0=b+32
return 1
g:z= *_i32(a,uint32(l2))
Y= *_i32(a,uint32(z))
*_i32(a,uint32(z))=Y+1
goto h
i:aa=int32(*_u8(a,uint32(l3)+9))
if aa!=0{goto r
}
s:ac=Fn13254(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=ac
Fn11557(m,b+8,8884994,5,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn11557(m,b+8,8603347,3,l3)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn11550(m,b+8,8577833,5,base.I64_extend_i32_u(int32(uint32(l4)>>16)))
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l5)+4)
B= *_i32(a,uint32(ah))
k=int32(*_i8(a,uint32(l1)+20))
if 57<k{goto e
}
g= *_i32(a,uint32(l1)+16)
if k<=47{goto t
}
u:l=l1+20
n=b+24
e=0
C=int32(*_u8(a,uint32(l)))
o=base.B2i32(C==45)
D=l+o
S=int64(*_i8(a,uint32(D)))
if base.B2i32(1<uint32(g))&base.B2i32(S==48)!=0{c=e
goto c
}
if 19<g-o{c=e
goto c
}
v=S-48
*_i64(a,uint32(n))=v
if C==45{goto v
}
E=1
w:if g!=E{goto x
}
i=v
y:ak=int32(*_u8(a,uint32(l)))
if ak==45{goto z
}
if i<0{c=e
goto c
}
A:c=1
c:if c==0{goto e
}
ax= *_i64(a,uint32(b)+24)
al=Fn13303(m,B,ax,b+8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto f
r:A= *_i32(a,uint32(l3))
ab= *_i32(a,uint32(A))
*_i32(a,uint32(A))=ab+1
goto s
a:return 0
e:an=Fn13286(m,B,l1,b+8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto f
t:if k!=45{goto e
}
ai=int32(*_u8(a,uint32(l1)+21))
if uint32((ai-58)&255)<246{goto e
}
goto u
v:E=2
goto w
x:F=o^ -1+g
T=v
p=D+1
B:aj=int32(*_u8(a,uint32(p)))
G=aj-48
if 9<uint32(G&255){c=e
goto c
}
w=T*10+base.I64_extend_i32_u(G)&255
*_i64(a,uint32(n))=w
H=1
I=F-H
if I!=0{F=I
T=w
p=p+H
goto B
}
i=w
goto y
z:if i-1<0{c=e
goto c
}
*_i64(a,uint32(n))=0-i
goto A
d:av=Fn13286(m,J,l1,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto f
j:if q!=45{goto d
}
aq=int32(*_u8(a,uint32(l1)+21))
if uint32((aq-58)&255)<246{goto d
}
goto k
l:N=2
goto m
n:O=t^ -1+h
V=x
u=L+1
C:ar=int32(*_u8(a,uint32(u)))
P=ar-48
if 9<uint32(P&255){d=f
goto b
}
y=V*10+base.I64_extend_i32_u(P)&255
*_i64(a,uint32(s))=y
Q=1
R=O-Q
if R!=0{O=R
V=y
u=u+Q
goto C
}
j=y
goto o
p:if j-1<0{d=f
goto b
}
*_i64(a,uint32(s))=0-j
goto q
}
func Fn4983(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,c,b,r,s,t,g,u,v,w,e,f,x,y,z int32
var A,B,C,D,d,h,E,F,G,i,H,I,J,K,L,N int32
var j,O,P,Q,R,S,k,T,U,V,W,X,l,Y,Z,aa int32
var ab,ac,n,ad,ae,af,ag,ah,o int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
c=m.G0
b=c+ -64
m.G0=b
r= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+24))
t= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b)+52)=t
*_i32(a,uint32(b)+48)=c+ -4
if s==8{goto e
}
g=0
f:u=Fn11539(m,r,g,9242667,c+-16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
w= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(w))
f= *_i32(a,uint32(e-8))
if f==0{goto g
}
A= *_i32(a,uint32(f)+8)
if uint32(A)<=1{goto h
}
d= *_i32(a,uint32(f))
h= *_i32(a,uint32(d))
if h==0{goto i
}
i= *_i32(a,uint32(h))
H= *_i32(a,uint32(i)+864)
I= *_i32(a,uint32(H)+48)
J=m.T0[I].(func(*base.Module,int32)int32)(m,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if L&1==0{goto c
}
N= *_i32(a,uint32(d))
j= *_i32(a,uint32(N))
O= *_i32(a,uint32(j)+864)
P= *_i32(a,uint32(O)+68)
Q=m.T0[P].(func(*base.Module,int32)int32)(m,j)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto c
}
S= *_i32(a,uint32(d))
k= *_i32(a,uint32(S))
T= *_i32(a,uint32(k)+864)
U= *_i32(a,uint32(T)+76)
V=m.T0[U].(func(*base.Module,int32)int32)(m,k)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(d))
l= *_i32(a,uint32(X))
Y= *_i32(a,uint32(l)+864)
Z= *_i32(a,uint32(Y)+68)
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,l)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(d))
n= *_i32(a,uint32(ac))
ad= *_i32(a,uint32(n)+864)
ae= *_i32(a,uint32(ad)+72)
af=m.T0[ae].(func(*base.Module,int32)int32)(m,n)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn5089(m,V,aa,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:if J!=0{goto j
}
o=3
k: *_i32(a,uint32(l1)+8)=o
b:m.G0=b- -64
return
d:base.Wasm_trap_unreachable()
for{}
e:g=l0+16
goto f
a:return
g:x= *_i32(a,uint32(e)+16)
y= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b))=y
Fn13876(m,0,9048228,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
h:B= *_i32(a,uint32(e)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b)+16)=C
Fn13876(m,0,9022407,c+-48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
i:E= *_i32(a,uint32(e)+16)
F= *_i32(a,uint32(E)+4)
*_i32(a,uint32(b)+32)=F
Fn13876(m,0,9022407,c+-32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
j:o=2
goto k
}
func Fn5011(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,b,s,t,u,g,v,w,x,d,e,y,z,A int32
var B,C,D,E,c,h,F,G,i,H,I,j,J,K,L,N int32
var k,O,P,Q,R,l,S,T,U,V,n,W,X,Y,Z,aa int32
var f,ab,ac,o,ad int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
b=r-48
m.G0=b
s= *_i32(a,uint32(l0)+28)
t=int32(*_u8(a,uint32(l0)+24))
u= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+36)=u
*_i32(a,uint32(b)+32)=b+44
if t==8{goto e
}
g=0
f:v=Fn11539(m,s,g,9242667,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
x= *_i32(a,uint32(b)+44)
d= *_i32(a,uint32(x))
e= *_i32(a,uint32(d-8))
if e==0{goto g
}
B= *_i32(a,uint32(e)+8)
if uint32(B)<=1{goto h
}
c= *_i32(a,uint32(e))
h= *_i32(a,uint32(c))
F= *_i32(a,uint32(h)+4)
G= *_i32(a,uint32(F)+80)
i=m.T0[G].(func(*base.Module,int32)int32)(m,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if i==0{goto i
}
f=Fn11470(m,1,12)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(f)+8)=2
*_i32(a,uint32(f))=i
ac= *(*int32)(unsafe.Add(a,_consts[23]))
o=Fn5112(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=o
*_i32(a,uint32(o-8))=f
b:m.G0=b+48
return
d:base.Wasm_trap_unreachable()
for{}
e:g=l0+16
goto f
a:return
g:y= *_i32(a,uint32(d)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b))=z
Fn13876(m,0,9048228,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:C= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b)+16)=D
Fn13876(m,0,9022407,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
i:I=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if I&1==0{goto c
}
j= *_i32(a,uint32(c))
J= *_i32(a,uint32(j)+4)
K= *_i32(a,uint32(J)+108)
L=m.T0[K].(func(*base.Module,int32)int32)(m,j)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto c
}
k= *_i32(a,uint32(c))
O= *_i32(a,uint32(k)+4)
P= *_i32(a,uint32(O)+116)
Q=m.T0[P].(func(*base.Module,int32)int32)(m,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
l= *_i32(a,uint32(c))
S= *_i32(a,uint32(l)+4)
T= *_i32(a,uint32(S)+108)
U=m.T0[T].(func(*base.Module,int32)int32)(m,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
n= *_i32(a,uint32(c))
W= *_i32(a,uint32(n)+4)
X= *_i32(a,uint32(W)+112)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,n)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn5089(m,Q,U,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5047(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,b,s,t,u,g,v,w,x,d,e,y,z,A int32
var B,C,D,E,c,h,F,G,i,H,I,j,J,K,L,N int32
var k,O,P,Q,R,l,S,T,U,V,n,W,X,Y,Z,aa int32
var f,ab,ac,o,ad int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
b=r-48
m.G0=b
s= *_i32(a,uint32(l0)+28)
t=int32(*_u8(a,uint32(l0)+24))
u= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+36)=u
*_i32(a,uint32(b)+32)=b+44
if t==8{goto e
}
g=0
f:v=Fn11539(m,s,g,9242667,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
x= *_i32(a,uint32(b)+44)
d= *_i32(a,uint32(x))
e= *_i32(a,uint32(d-8))
if e==0{goto g
}
B= *_i32(a,uint32(e)+8)
if uint32(B)<=1{goto h
}
c= *_i32(a,uint32(e))
h= *_i32(a,uint32(c))
F= *_i32(a,uint32(h)+4)
G= *_i32(a,uint32(F)+20)
i=m.T0[G].(func(*base.Module,int32)int32)(m,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if i==0{goto i
}
f=Fn11470(m,1,12)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(f)+8)=2
*_i32(a,uint32(f))=i
ac= *(*int32)(unsafe.Add(a,_consts[23]))
o=Fn5112(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=o
*_i32(a,uint32(o-8))=f
b:m.G0=b+48
return
d:base.Wasm_trap_unreachable()
for{}
e:g=l0+16
goto f
a:return
g:y= *_i32(a,uint32(d)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b))=z
Fn13876(m,0,9048228,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:C= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b)+16)=D
Fn13876(m,0,9022407,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
i:I=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if I&1==0{goto c
}
j= *_i32(a,uint32(c))
J= *_i32(a,uint32(j)+4)
K= *_i32(a,uint32(J)+108)
L=m.T0[K].(func(*base.Module,int32)int32)(m,j)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto c
}
k= *_i32(a,uint32(c))
O= *_i32(a,uint32(k)+4)
P= *_i32(a,uint32(O)+116)
Q=m.T0[P].(func(*base.Module,int32)int32)(m,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
l= *_i32(a,uint32(c))
S= *_i32(a,uint32(l)+4)
T= *_i32(a,uint32(S)+108)
U=m.T0[T].(func(*base.Module,int32)int32)(m,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
n= *_i32(a,uint32(c))
W= *_i32(a,uint32(n)+4)
X= *_i32(a,uint32(W)+112)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,n)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn5089(m,Q,U,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5460(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var v,w,x,b,d,f,g,y,z,A,B,C,D,E,h,F int32
var G,H,I,J,K,L,N,O,P,Q,l,e,n,i,j,R int32
var o,S,p,T,U,V,k,W,q,r,s,X,t,u,Y,c int32
var Z int64
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
b=x-16
m.G0=b
d= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(d)+4)
if f==0{goto e
}
g= *_i32(a,uint32(d)+28)
if g!=0{goto f
}
h=0
F= *_i32(a,uint32(f)+36)
G=m.T0[F].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,b+8,h,b+15)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G==1{goto g
}
K=int32(*_u8(a,uint32(b)+15))
if K!=1{c=h
goto a
}
L= *_i32(a,uint32(d)+40)
if L==0{goto h
}
i:Q= *_i32(a,uint32(l0)+32)
if Q==0{goto j
}
l=0
e=l
n=l
k:i= *_i32(a,uint32(d)+40)
j=i+e
R=int32(*_u8(a,uint32(j+9)))
if R==0{k=i
goto c
}
o= *_i32(a,uint32(j))
S= *_i32(a,uint32(o))
p=S-1
*_i32(a,uint32(o))=p
if p!=0{k=i
goto c
}
T= *_i32(a,uint32(j))
Fn13802(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
V= *_i32(a,uint32(d)+40)
k=V
c:W= *_i32(a,uint32(b)+8)
q=W+e
Z= *_i64(a,uint32(q))
r=k+e
s=8
X= *_i32(a,uint32(q+s))
*_i32(a,uint32(r+s))=X
*_i64(a,uint32(r))=Z
t=1
u=n+t
Y= *_i32(a,uint32(l0)+32)
if uint32(u)<uint32(Y){e=e+16
n=u
goto k
}
c=t
a:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
e:c=0
goto a
f:y= *_i32(a,uint32(g)+4)
z= *_i32(a,uint32(y)+52)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,g,b+15)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A!=1{goto l
}
m:D= *_i32(a,uint32(l0)+64)
Fn5440(m,D,l0,9121488,562)
a=m.M
E=m.ExcPending
if E==0{c=0
goto a
}
b:return 0
l:C=int32(*_u8(a,uint32(b)+15))
if C&1!=0{c=1
goto a
}
goto m
g:I= *_i32(a,uint32(l0)+64)
Fn5440(m,I,l0,9121488,571)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
c=h
goto a
h:N= *_i32(a,uint32(l0)+32)
O=Fn11470(m,N,16)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(d)+40)=O
goto i
j:c=1
goto a
}
func Fn5466(m*base.Module,l0 int32)int32{a:=m.M
var t,u,v,b,w,x,c,y,z,i,A,d,j,B,e,C int32
var k,D,l,E,F,n,G,H,I,f,J,K,L,g,N,O int32
var P,Q,R,S,o,T,U,V,W,X,Y,p,Z,aa,ab,ac int32
var ad,ae,af,ag,q,ah,ai,h,aj,ak,al,am,an,ao,r,ap int32
var aq,ar,as,s,at int32
_,_,_=K,P,al
t=m.G0
u=m.G4
if t-u<65536{goto e
}
v=m.G0
m.G0=v-32
b= *_i32(a,uint32(l0)+4)
w=int32(*_u8(a,uint32(b)+44))
x=w|2
*_u8(a,uint32(b)+44)=uint8(x)
c= *_i32(a,uint32(b)+4)
if c!=0{goto f
}
g:g= *_i32(a,uint32(b)+28)
if g!=0{goto h
}
i:R= *_i32(a,uint32(b))
S= *_i32(a,uint32(R))
o= *_i32(a,uint32(S))
T= *_i32(a,uint32(o)+864)
U= *_i32(a,uint32(T)+36)
V=m.T0[U].(func(*base.Module,int32)int32)(m,o)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto b
}
j:s=1
k:at=m.G0
m.G0=at+32
return s
e:base.Wasm_trap_unreachable()
for{}
f:y= *_i32(a,uint32(b)+40)
if y!=0{goto l
}
f=c
m:J= *_i32(a,uint32(f)+108)
K=m.T0[J].(func(*base.Module,int32,int32)int32)(m,f,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto g
l:z= *_i32(a,uint32(c)+60)
i=m.T0[z].(func(*base.Module,int32)int32)(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if i!=0{goto n
}
o:G= *_i32(a,uint32(b)+40)
Fn11415(m,G)
a=m.M
H=m.ExcPending
if H==0{*_i32(a,uint32(b)+40)=0
I= *_i32(a,uint32(b)+4)
f=I
goto m
}
a:return 0
n:d=0
j=i
p:B= *_i32(a,uint32(b)+40)
e=B+d
C=int32(*_u8(a,uint32(e+9)))
if C==0{goto c
}
k= *_i32(a,uint32(e))
D= *_i32(a,uint32(k))
l=D-1
*_i32(a,uint32(k))=l
if l!=0{goto c
}
E= *_i32(a,uint32(e))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:n=j-1
if n!=0{d=d+16
j=n
goto p
}
goto o
h:N= *_i32(a,uint32(g)+4)
O= *_i32(a,uint32(N)+32)
P=m.T0[O].(func(*base.Module,int32)int32)(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto i
b:X= *_i32(a,uint32(b))
Y= *_i32(a,uint32(X))
p= *_i32(a,uint32(Y))
Z= *_i32(a,uint32(p)+864)
aa= *_i32(a,uint32(Z)+32)
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto q
}
af= *_i32(a,uint32(b))
ag= *_i32(a,uint32(af))
q= *_i32(a,uint32(ag))
ah= *_i32(a,uint32(q)+864)
ai= *_i32(a,uint32(ah)+28)
h=m.T0[ai].(func(*base.Module,int32)int32)(m,q)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if h!=0{goto r
}
d:an= *_i32(a,uint32(b))
ao= *_i32(a,uint32(an))
r= *_i32(a,uint32(ao))
ap= *_i32(a,uint32(r)+864)
aq= *_i32(a,uint32(ap)+36)
ar=m.T0[aq].(func(*base.Module,int32)int32)(m,r)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto b
}
goto j
q:ad= *_i32(a,uint32(l0)+64)
Fn5440(m,ad,l0,9121488,854)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
s=0
goto k
r:ak= *_i32(a,uint32(h)+108)
al=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,h,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto d
goto d
}
func Fn5948(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,C,b,D,o,E,c,F,p,q,G,r,H,d,s,I int32
var t,u,f,J,v,K,L,w,x,y,g,h,i,j,N,O int32
var k,P,Q,R,z,S,l,T,U,V,A,n,B int32
var W int64
e=0
C=m.G0
b=C-16
m.G0=b
D= *_i32(a,uint32(l0)+28)
if D!=2{goto g
}
c=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F!=6{goto h
}
r= *_i32(a,uint32(c))
if r!=0{d=r
goto c
}
H= *_i32(a,16)
t=0
u=H
i:f=l0- -64
J=int32(*_u8(a,uint32(l0)+72))
if J==4{goto j
}
v=2
K=Fn11526(m,f,b+8,v)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto d
}
w=f
x=v
y=0
k:g=y
h=w
i=x
j=9
e:Fn11503(m,j,i,0,g,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+16
return
d:if u==0{goto l
}
k=t+20
P=Fn10881(m,k)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto m
}
z= *_i32(a,uint32(b)+8)
S=m.G0
l=S-144
m.G0=l
T=Fn14104(m,k,l)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto n
}
n= -1
o:m.G0=l+144
if 0<=n{goto f
}
B= *(*int32)(unsafe.Add(a,_consts[24]))
if B==0{goto f
}
*_i32(a,uint32(l1)+8)=2
*(*int32)(unsafe.Add(a,_consts[25]))=B
goto b
g:o=2
Fn11502(m,o,o)
a=m.M
E=m.ExcPending
if E==0{g=e
h=e
i=e
j=1
goto e
}
a:return
c:s= *_i32(a,uint32(d)+16)
I=Fn37997(m,d+20)
a=m.M
if s==I{t=d
u=s
goto i
}
g=16
h=c
i=1
j=9
goto e
h:p=1
q=Fn11520(m,c,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if q!=0{d=q
goto c
}
w=c
x=p
y=16
goto k
j:W= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=W
goto d
l:Fn11516(m,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
m: *_i32(a,uint32(b))=k
Fn10898(m,0,2,8630355,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:if 21<=uint32(z){goto p
}
V=int32(*_i16(a,uint32(z<<1)+uint32(_consts[26])))
A=V
q:n=A
goto o
p: *(*int32)(unsafe.Add(a,_consts[24]))=28
A= -1
goto q
f: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(n)
goto b
}
func Fn6408(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,x,b,y,l,z,g,A,B,n,o,C,p,q,D,h int32
var i,j,k,E,e,F,r,G,H,s,I,t,J,c,u,K int32
var L,N,O,v,P,Q,w,R,S,f int32
d=0
x=m.G0
b=x-32
m.G0=b
*_i32(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=0
y= *_i32(a,uint32(l0)+28)
if y!=2{goto f
}
g=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto g
}
n=1
o=Fn11520(m,g,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if o!=0{p=o
goto d
}
h=g
i=4
j=n
k=9
e:Fn11503(m,k,j,0,i,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f= -1
b:m.G0=b+32
return f
h:e= *_i32(a,uint32(q))
F= *_i32(a,uint32(e)+24)
r=F+1
if r<2{f= -1
goto b
}
Fn6483(m,b+16,r,l2,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn6526(m,b+16,p,l1,l7)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
s= *_i32(a,uint32(e)+20)
if s!=0{goto i
}
j:R= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l5))=R
S= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l6))=S
f=0
goto b
f:l=2
Fn11502(m,l,l)
a=m.M
z=m.ExcPending
if z==0{h=d
i=d
j=d
k=1
goto e
}
a:return 0
d:q=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D==7{goto h
}
h=q
i=6
j=2
k=9
goto e
g:B= *_i32(a,uint32(g))
p=B
goto d
i:I= *_i32(a,uint32(e)+8)
if l7!=0{goto k
}
t=0
l:J= *_i32(a,uint32(e)+16)
c=J
u=s
m:K=int32(*_u8(a,uint32(c+8)))
if K==0{goto c
}
if l4!=0{goto n
}
Fn6523(m,b+16,c,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c:w=u-1
if w!=0{c=c+(32-I<<2&16)
u=w
goto m
}
goto j
k:t=b+14
goto l
n:Fn6527(m,b+16,c,l1,t)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if l7==0{goto c
}
N=int32(*_u16(a,uint32(l7)))
O=int32(*_u16(a,uint32(b)+14))
if N==O{goto c
}
v=0
Fn10898(m,v,2,9599494,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f= -1
goto b
}
func Fn6878(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,v,g,h,w,d,x,i,y,z,j,k,l,n,A int32
var o,B,e,C,p,D,E,c,F,G,q,H,f,I,r,J int32
var s,K,t int64
u=m.G0
b=u-16
m.G0=b
v= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+8)=1
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto e
}
if g==0{goto c
}
d=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==4{goto f
}
i=1
y=Fn11526(m,d,b+8,i)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y!=0{goto g
}
j=9
k=d
l=i
h:n=0
Fn11503(m,j,l,n,n,k)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
a:m.G0=b+16
return
c:e= *_i32(a,uint32(v-83320))
C=int32(*_u16(a,uint32(e)+148))
if C==1{goto i
}
*_i64(a,uint32(e)+192)=0
E=1
*_u16(a,uint32(e)+148)=uint16(E)
c= *_i32(a,uint32(l0)+16)
F=int32(*_u8(a,uint32(l0)+24))
if F!=10{goto j
}
f= *_i32(a,uint32(c)+8)
I= *_i32(a,uint32(c)+12)
r= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=r
*_i32(a,uint32(l1)+4)=I
*_i32(a,uint32(l1))=f
if r&65280==0{goto a
}
J= *_i32(a,uint32(f))
*_i32(a,uint32(f))=J+1
goto a
d:if t==1{goto c
}
o=0
Fn10898(m,o,2,9281622,o)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto c
g:K= *_i64(a,uint32(b)+8)
t=K
goto d
e:h=1
Fn11502(m,0,h)
a=m.M
w=m.ExcPending
if w==0{j=h
k=0
l=0
goto h
}
b:return
f:s= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=s
t=s
goto d
i:p=0
Fn10898(m,p,2,8851635,p)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto a
j:G= *_i32(a,uint32(l0)+20)
q= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=q
*_i32(a,uint32(l1)+4)=G
*_i32(a,uint32(l1))=c
if q&65280==0{goto a
}
H= *_i32(a,uint32(c))
*_i32(a,uint32(c))=H+1
goto a
}
func Fn7173(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,r,c,h,s,t,i,u,v,w,x,y int32
var z,e,A,B,C,D,E,F,G,H,j,I,J,K,d,k int32
var L,N,O,P,Q,f,g,R,l,S int32
_,_=x,F
n=m.G0
b=n-48
m.G0=b
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+40
*_i32(a,uint32(b)+16)=b+44
p=Fn11538(m,o,8391940,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(r-16))
if c==0{goto d
}
v=Fn11543(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto b
}
x=28089396
y= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=c
z= *_i32(a,uint32(b)+44)
e=Fn13582(m,c,z,1,b+36)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[29]))=y
if e==0{goto e
}
H=int32(*_u8(a,uint32(e)+8))
if H==10{goto f
}
d=e
g:k= *_i32(a,uint32(b)+36)
L= *_i32(a,uint32(k)+28)
if L&33554431!=0{goto h
}
c:Fn13803(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f= *_i32(a,uint32(b)+40)
g= *_i32(a,uint32(f))
R= *_i32(a,uint32(f)+4)
l= *_i32(a,uint32(f)+8)
*_i32(a,uint32(d)+8)=l
*_i32(a,uint32(d)+4)=R
*_i32(a,uint32(d))=g
if l&65280==0{goto b
}
S= *_i32(a,uint32(g))
*_i32(a,uint32(g))=S+1
b:m.G0=b+48
return
a:return
d:h= *(*int32)(unsafe.Add(a,_consts[27]))
if h!=0{goto i
}
j:i=0
Fn13876(m,i,8521472,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
i:s= *_i32(a,uint32(h)+16)
t= *(*int32)(unsafe.Add(a,_consts[28]))
if s==t{goto b
}
goto j
e:Fn11968(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b))=C
D= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+4)=D
E= *(*int32)(unsafe.Add(a,_consts[28]))
F=Fn11991(m,E,0,8456974,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
f:j= *_i32(a,uint32(e))
I= *_i32(a,uint32(b)+40)
J=Fn12091(m,j,I,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto b
}
d=j+8
goto g
h:N= *_i32(a,uint32(b)+40)
O=Fn12057(m,k,N,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto b
}
goto c
goto c
}
func Fn7211(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,b,f,r,c,g,s,t,h,u,v,w,x,i int32
var y,j,z,A,B,C,k,D,E,e,F,G,H,I,J,K int32
var L,l,N,d,O,P,Q,n,R,S,T,U,V int32
_,_,_=B,J,U
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
b=q-48
m.G0=b
f=0
*_i32(a,uint32(b)+44)=f
r= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(r-16))
if c==f{goto d
}
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+44
w=Fn11538(m,v,8821679,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto b
}
i= *_i32(a,uint32(b)+44)
if i!=0{goto e
}
j=1
f:z=Fn11547(m,l1,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto b
}
B=28089396
C= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=c
k= *_i32(a,uint32(l1))
D= *_i32(a,uint32(k)+20)
E= *_i32(a,uint32(D)+64)
e=m.T0[E].(func(*base.Module,int32)int32)(m,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[29]))=C
if e!=0{goto g
}
if j!=0{goto b
}
S= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b))=S
T= *(*int32)(unsafe.Add(a,_consts[28]))
U=Fn11991(m,T,0,8536616,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *(*int32)(unsafe.Add(a,_consts[27]))
if g!=0{goto h
}
i:h=0
Fn13876(m,h,8521472,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
h:s= *_i32(a,uint32(g)+16)
t= *(*int32)(unsafe.Add(a,_consts[28]))
if s==t{goto b
}
goto i
a:return
e:y= *_i32(a,uint32(i)+24)
j=base.B2i32(y==0)
goto f
g:G=int32(*_u8(a,uint32(e)+4))
if G&1==0{goto j
}
l= *_i32(a,uint32(l1))
N= *_i32(a,uint32(l)+16)
d=0
O= *_i32(a,uint32(b)+44)
Fn12023(m,e,l,N,d,d,d,O,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[27]))
if Q==0{goto b
}
n= *_i32(a,uint32(l1))
R= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=R|256
goto b
j:H= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+16)=H
I= *(*int32)(unsafe.Add(a,_consts[28]))
J=Fn11991(m,I,0,9201513,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn13803(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
}
func Fn7227(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,f,V,s,W,g,X,d,t,b,u,h,Y,v,Z,o int32
var p,w,x,y,i,z,j,A,aa,B,ab,C,ac,D,ad,ae int32
var af,E,F,G,H,ag,k,I,ah,ai,aj,ak,c,al,e,J int32
var am,an,K,ao,ap,L,aq,q,r,N,O,P,l,Q,n,R int32
var S,T int32
_=aj
U=m.G0
f=U-16
m.G0=f
V= *_i32(a,uint32(l0)+28)
if V!=1{goto i
}
d=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==8{goto j
}
B=t
k:if B&255==6{goto l
}
C=Fn11520(m,d,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if C!=0{k=C
goto c
}
D= *(*int32)(unsafe.Add(a,_consts[30]))
if D==0{goto m
}
ae= *_i32(a,uint32(D)+4)
Fn11503(m,5,1,ae+20,0,d)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b:m.G0=f+16
return
i:s=1
Fn11502(m,s,s)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
X=m.ExcPending
if X==0{goto b
}
a:return
f:al= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(al-16))
if e==0{goto n
}
if e==c{goto o
}
ap=int32(*_u8(a,uint32(c)+16))
if ap&1!=0{goto p
}
P=e
q:l= *_i32(a,uint32(P)+8)
Q=base.B2i32(l==c)
if l==c{n=Q
goto d
}
if l!=0{P=l
goto q
}
n=Q
d:R=n
r:if R!=0{goto s
}
S=2
t:T=S
u: *_i32(a,uint32(l1)+8)=T
goto b
c:I=Fn12028(m,k)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if I!=0{c=I
goto f
}
*_i32(a,uint32(f))=k
ai= *(*int32)(unsafe.Add(a,_consts[28]))
aj=Fn11991(m,ai,0,8457296,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
g:G= *_i32(a,uint32(F-16))
if G!=0{c=G
goto f
}
H=0
Fn13876(m,H,8521404,H)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
h:E= *_i32(a,uint32(d))
if E!=0{F=E
goto g
}
k=0
goto c
j:b= *(*int32)(unsafe.Add(a,_consts[30]))
if b==0{goto h
}
u= *_i32(a,uint32(d))
h= *_i32(a,uint32(u)+16)
if h==b{F=u
goto g
}
Y=int32(*_u8(a,uint32(b)+16))
if Y&1!=0{goto v
}
y=h
w:i= *_i32(a,uint32(y)+8)
z=base.B2i32(i==b)
if i==b{j=z
goto e
}
if i!=0{y=i
goto w
}
j=z
e:A=j
x:if A!=0{goto h
}
aa=int32(*_u8(a,uint32(l0)+56))
B=aa
goto k
v:v= *_i32(a,uint32(h)+312)
if v==0{goto y
}
Z= *_i32(a,uint32(h)+328)
o=Z
p=v-1
z:w= *_i32(a,uint32(o))
x=base.B2i32(w==b)
if w==b{j=x
goto e
}
if p!=0{o=o+4
p=p-1
goto z
}
j=x
goto e
y:A=0
goto x
l:ab= *_i32(a,uint32(d))
k=ab
goto c
m:Fn11503(m,9,1,0,34,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
n:J= *(*int32)(unsafe.Add(a,_consts[27]))
if J!=0{goto A
}
B:K=0
Fn13876(m,K,8521472,K)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
A:am= *_i32(a,uint32(J)+16)
an= *(*int32)(unsafe.Add(a,_consts[28]))
if am==an{goto b
}
goto B
o:T=2
goto u
p:L= *_i32(a,uint32(e)+312)
if L==0{goto C
}
aq= *_i32(a,uint32(e)+328)
q=aq
r=L-1
D:N= *_i32(a,uint32(q))
O=base.B2i32(N==c)
if N==c{n=O
goto d
}
if r!=0{q=q+4
r=r-1
goto D
}
n=O
goto d
C:R=0
goto r
s:S=3
goto t
}
func Fn7381(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,c,l,n,o,f,p,q,r,s,g,d,e,t,h,i int32
var u,b,v,w,x,y,z,A,B,j,C int32
var D,E,F int64
_=y
k=m.G0
c=k-16
m.G0=c
*_i32(a,uint32(c)+12)=0
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+12
n=Fn11538(m,l,9602890,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
f= *_i32(a,uint32(c)+12)
if f==0{goto c
}
p= *(*int32)(unsafe.Add(a,_consts[32]))
if p!=2{goto c
}
Fn7367(m,2,8875663)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
a:return
c:if f==0{goto d
}
r=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if r&1==0{goto d
}
Fn7365(m,8485333)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
d:g= *(*int32)(unsafe.Add(a,_consts[31]))
d= *_i32(a,uint32(g)+16)
e=Fn11462(m,(d+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
h=e+20
if d!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
i=0
*_u8(a,uint32(d+h))=uint8(i)
u= *_i32(a,uint32(c)+12)
if u==i{goto b
}
b=Fn11439(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+16)=21
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
w=0
*_u8(a,uint32(b)+41)=uint8(w)
D= *(*int64)(unsafe.Add(a,_consts[34]))
*_i64(a,uint32(b)+20)=D
E= *(*int64)(unsafe.Add(a,_consts[35]))
*_i64(a,uint32(b)+28)=E
F= *(*int64)(unsafe.Add(a,_consts[36]))
*_i64(a,uint32(b)+33)=F
x= *_i32(a,uint32(c)+12)
y=Fn13409(m,b,x,1,16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*_u8(a,uint32(b)+4))
if A&64!=0{goto b
}
B= *_i32(a,uint32(b))
j=B-1
*_i32(a,uint32(b))=j
if j!=0{goto b
}
Fn11415(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
e:base.MemoryCopy(m,h,g+20,d)
goto f
}
func Fn7940(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,v,w,x,y,z,A,B,C,d,D,e,E,F,f int32
var g,h,l,i,G,n,H,o,I,p,J,q,r,K,L,s int32
var N,c,k,j,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var t,aa,ab,ac,ad,ae int32
u=m.G0
b=u-32
m.G0=b
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+24
*_i32(a,uint32(b)+16)=b+28
w=Fn11538(m,v,8635180,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto c
}
A= *_i32(a,uint32(b)+24)
if A!=32{goto d
}
d=Fn11440(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d)+16)=32
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
e=d+20
E= *_i32(a,uint32(b)+28)
F=m.G0
f=F-160
m.G0=f
g= -32
e:h=g+e
l=32
i=g+E
G=int32(*_u8(a,uint32(i+l)))
*_u8(a,uint32(h+l))=uint8(G)
n=33
H=int32(*_u8(a,uint32(i+n)))
*_u8(a,uint32(h+n))=uint8(H)
o=34
I=int32(*_u8(a,uint32(i+o)))
*_u8(a,uint32(h+o))=uint8(I)
p=35
J=int32(*_u8(a,uint32(i+p)))
*_u8(a,uint32(h+p))=uint8(J)
q=g+4
if q!=0{g=q
goto e
}
r=d+51
K=int32(*_u8(a,uint32(r)))
L=K&127
*_u8(a,uint32(r))=uint8(L)
Fn36982(m,f,e)
a=m.M
Fn36991(m,e,f)
a=m.M
s=0
N=m.G0
c=N-16
*_u8(a,uint32(c)+15)=uint8(s)
k=s
f:j=e+k
O=int32(*_u8(a,uint32(j)))
P=int32(*_u8(a,uint32(c)+15))
Q=O|P
*_u8(a,uint32(c)+15)=uint8(Q)
R=int32(*_u8(a,uint32(j+1)))
S=int32(*_u8(a,uint32(c)+15))
T=R|S
*_u8(a,uint32(c)+15)=uint8(T)
U=int32(*_u8(a,uint32(j+2)))
V=int32(*_u8(a,uint32(c)+15))
W=U|V
*_u8(a,uint32(c)+15)=uint8(W)
X=int32(*_u8(a,uint32(j+3)))
Y=int32(*_u8(a,uint32(c)+15))
Z=X|Y
*_u8(a,uint32(c)+15)=uint8(Z)
t=k+4
if 32!=t{k=t
goto f
}
aa=int32(*_u8(a,uint32(c)+15))
m.G0=f+160
if int32(uint32(aa-1)>>31)!=0{goto g
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
ae=0
*_u8(a,uint32(d)+52)=uint8(ae)
b:m.G0=b+32
return
a:return
c:y= *(*int32)(unsafe.Add(a,_consts[27]))
Fn7880(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
d:B= *(*int32)(unsafe.Add(a,_consts[37]))
Fn11514(m,B,1,8839805,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
g:Fn11415(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b))=0
ac= *(*int32)(unsafe.Add(a,_consts[37]))
Fn11514(m,ac,1,8698846,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
goto b
}
func Fn7985(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,af,c,ag,ah,ai,aj,ak,al,am,B,e,an,C,q,ao int32
var r,ap,b,aq,s,g,D,h,E,F,G,d,t,H,i,f int32
var ar,j,as,at,I,J,au,av,aw,K,L,ax,ay,az,N,O int32
var aA,aB,aC,u,v,k,w,P,aD,aE,aF,x,Q,aG,R,S int32
var aH,l,aI,T,U,aJ,V,W,X,Y,n,aK,y,o,Z,z int32
var aa,ab,p,aL,ac,ad,aM,aN int32
var ae,aO int64
A=0
af=m.G0
c=af-32
m.G0=c
ag= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+8)=c+12
*_i32(a,uint32(c)+4)=c+28
*_i32(a,uint32(c))=c+16
ah=Fn11538(m,ag,8572097,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah== -1{goto d
}
ae= *_i64(a,uint32(c)+16)
if ae<=0{goto e
}
B=base.I32_wrap_i64(ae)
e=Fn11462(m,(B+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(e)+16)=B
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
C=e+20
q= *_i32(a,uint32(c)+16)
ao= *_i32(a,uint32(c)+28)
aO=int64(*_u32(a,uint32(c)+12))
r=base.I32_wrap_i64(aO)
ap=m.G0
b=ap-240
m.G0=b
base.MemoryFill(m,b,int32(0),int32(200))
aq=7936
*_u16(a,uint32(b)+228)=uint16(aq)
*_i32(a,uint32(b)+224)=0
if r!=0{goto f
}
g:aH=m.G0
l=aH-16
m.G0=l
aI=int32(*_u8(a,uint32(b+228)))
if aI==0{goto h
}
i:if q!=0{goto j
}
k:m.G0=l+16
m.G0=b+240
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
aM= *_i32(a,uint32(c)+16)
aN=0
*_u8(a,uint32(C+aM))=uint8(aN)
b:m.G0=c+32
return
a:return
d:aj= *(*int32)(unsafe.Add(a,_consts[27]))
Fn7880(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
e:al= *(*int32)(unsafe.Add(a,_consts[37]))
Fn11514(m,al,1,9435437,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
f:s=A
g=A
l:if s==168{goto m
}
h=s
n:E=g+ao
F=168-h
G=r-g
if uint32(F)<uint32(G){goto o
}
d=G
p:t=0
if d==t{goto c
}
H=d&3
if 4<=uint32(d){goto q
}
v=t
r:k=b+(h+v)
w=E+v
P=H
s:aD=int32(*_u8(a,uint32(k)))
aE=int32(*_u8(a,uint32(w)))
aF=aD^aE
*_u8(a,uint32(k))=uint8(aF)
x=1
Q=P-x
if Q!=0{k=k+x
w=w+x
P=Q
goto s
}
c:aG= *_i32(a,uint32(b)+224)
R=aG+d
*_i32(a,uint32(b)+224)=R
S=g+d
if uint32(S)<uint32(r){s=R
g=S
goto l
}
goto g
m:Fn36922(m,b)
a=m.M
D=0
*_i32(a,uint32(b)+224)=D
h=D
goto n
o:d=F
goto p
q:i=t
t:f=i+(b+h)
ar=int32(*_u8(a,uint32(f)))
j=E+i
as=int32(*_u8(a,uint32(j)))
at=ar^as
*_u8(a,uint32(f))=uint8(at)
I=1
J=f+I
au=int32(*_u8(a,uint32(J)))
av=int32(*_u8(a,uint32(j+I)))
aw=au^av
*_u8(a,uint32(J))=uint8(aw)
K=2
L=f+K
ax=int32(*_u8(a,uint32(L)))
ay=int32(*_u8(a,uint32(j+K)))
az=ax^ay
*_u8(a,uint32(L))=uint8(az)
N=3
O=f+N
aA=int32(*_u8(a,uint32(O)))
aB=int32(*_u8(a,uint32(j+N)))
aC=aA^aB
*_u8(a,uint32(O))=uint8(aC)
u=i+4
if d&-4!=u{i=u
goto t
}
if H==0{goto c
}
v=u
goto r
h:T=b+224
U= *_i32(a,uint32(T))
switch U-167{case 0:goto u
case 1:goto v
default:W=U
}
w:Fn36923(m,b,b+229,W,1)
a=m.M
X=128
x: *_u8(a,uint32(l)+15)=uint8(X)
Y=1
Fn36923(m,b,l+15,167,Y)
a=m.M
Fn36922(m,b)
a=m.M
*_u8(a,uint32(b+228))=uint8(Y)
*_i32(a,uint32(b+224))=0
goto i
v:Fn36922(m,b)
a=m.M
V=0
*_i32(a,uint32(T))=V
W=V
goto w
u:aJ=int32(*_u8(a,uint32(b+229)))
X=aJ^ -128
goto x
j:n=b+224
aK= *_i32(a,uint32(n))
y=aK
o=0
y:if y==168{goto z
}
z=y
A:aa=168-z
ab=q-o
if uint32(aa)<uint32(ab){goto B
}
p=ab
C:Fn36924(m,b,C+o,z,p)
a=m.M
aL= *_i32(a,uint32(n))
ac=aL+p
*_i32(a,uint32(n))=ac
ad=o+p
if uint32(ad)<uint32(q){y=ac
o=ad
goto y
}
goto k
z:Fn36922(m,b)
a=m.M
Z=0
*_i32(a,uint32(n))=Z
z=Z
goto A
B:p=aa
goto C
}
func Fn7993(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,af,c,ag,ah,ai,aj,ak,al,am,B,e,an,C,q,ao int32
var r,ap,b,aq,s,g,D,h,E,F,G,d,t,H,i,f int32
var ar,j,as,at,I,J,au,av,aw,K,L,ax,ay,az,N,O int32
var aA,aB,aC,u,v,k,w,P,aD,aE,aF,x,Q,aG,R,S int32
var aH,l,aI,T,U,aJ,V,W,X,Y,n,aK,y,o,Z,z int32
var aa,ab,p,aL,ac,ad,aM,aN int32
var ae,aO int64
A=0
af=m.G0
c=af-32
m.G0=c
ag= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+8)=c+12
*_i32(a,uint32(c)+4)=c+28
*_i32(a,uint32(c))=c+16
ah=Fn11538(m,ag,8572097,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah== -1{goto d
}
ae= *_i64(a,uint32(c)+16)
if ae<=0{goto e
}
B=base.I32_wrap_i64(ae)
e=Fn11462(m,(B+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(e)+16)=B
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
C=e+20
q= *_i32(a,uint32(c)+16)
ao= *_i32(a,uint32(c)+28)
aO=int64(*_u32(a,uint32(c)+12))
r=base.I32_wrap_i64(aO)
ap=m.G0
b=ap-240
m.G0=b
base.MemoryFill(m,b,int32(0),int32(200))
aq=7936
*_u16(a,uint32(b)+228)=uint16(aq)
*_i32(a,uint32(b)+224)=0
if r!=0{goto f
}
g:aH=m.G0
l=aH-16
m.G0=l
aI=int32(*_u8(a,uint32(b+228)))
if aI==0{goto h
}
i:if q!=0{goto j
}
k:m.G0=l+16
m.G0=b+240
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
aM= *_i32(a,uint32(c)+16)
aN=0
*_u8(a,uint32(C+aM))=uint8(aN)
b:m.G0=c+32
return
a:return
d:aj= *(*int32)(unsafe.Add(a,_consts[27]))
Fn7880(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
e:al= *(*int32)(unsafe.Add(a,_consts[37]))
Fn11514(m,al,1,9435437,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
f:s=A
g=A
l:if s==168{goto m
}
h=s
n:E=g+ao
F=168-h
G=r-g
if uint32(F)<uint32(G){goto o
}
d=G
p:t=0
if d==t{goto c
}
H=d&3
if 4<=uint32(d){goto q
}
v=t
r:k=b+(h+v)
w=E+v
P=H
s:aD=int32(*_u8(a,uint32(k)))
aE=int32(*_u8(a,uint32(w)))
aF=aD^aE
*_u8(a,uint32(k))=uint8(aF)
x=1
Q=P-x
if Q!=0{k=k+x
w=w+x
P=Q
goto s
}
c:aG= *_i32(a,uint32(b)+224)
R=aG+d
*_i32(a,uint32(b)+224)=R
S=g+d
if uint32(S)<uint32(r){s=R
g=S
goto l
}
goto g
m:Fn36925(m,b)
a=m.M
D=0
*_i32(a,uint32(b)+224)=D
h=D
goto n
o:d=F
goto p
q:i=t
t:f=i+(b+h)
ar=int32(*_u8(a,uint32(f)))
j=E+i
as=int32(*_u8(a,uint32(j)))
at=ar^as
*_u8(a,uint32(f))=uint8(at)
I=1
J=f+I
au=int32(*_u8(a,uint32(J)))
av=int32(*_u8(a,uint32(j+I)))
aw=au^av
*_u8(a,uint32(J))=uint8(aw)
K=2
L=f+K
ax=int32(*_u8(a,uint32(L)))
ay=int32(*_u8(a,uint32(j+K)))
az=ax^ay
*_u8(a,uint32(L))=uint8(az)
N=3
O=f+N
aA=int32(*_u8(a,uint32(O)))
aB=int32(*_u8(a,uint32(j+N)))
aC=aA^aB
*_u8(a,uint32(O))=uint8(aC)
u=i+4
if d&-4!=u{i=u
goto t
}
if H==0{goto c
}
v=u
goto r
h:T=b+224
U= *_i32(a,uint32(T))
switch U-167{case 0:goto u
case 1:goto v
default:W=U
}
w:Fn36923(m,b,b+229,W,1)
a=m.M
X=128
x: *_u8(a,uint32(l)+15)=uint8(X)
Y=1
Fn36923(m,b,l+15,167,Y)
a=m.M
Fn36925(m,b)
a=m.M
*_u8(a,uint32(b+228))=uint8(Y)
*_i32(a,uint32(b+224))=0
goto i
v:Fn36925(m,b)
a=m.M
V=0
*_i32(a,uint32(T))=V
W=V
goto w
u:aJ=int32(*_u8(a,uint32(b+229)))
X=aJ^ -128
goto x
j:n=b+224
aK= *_i32(a,uint32(n))
y=aK
o=0
y:if y==168{goto z
}
z=y
A:aa=168-z
ab=q-o
if uint32(aa)<uint32(ab){goto B
}
p=ab
C:Fn36924(m,b,C+o,z,p)
a=m.M
aL= *_i32(a,uint32(n))
ac=aL+p
*_i32(a,uint32(n))=ac
ad=o+p
if uint32(ad)<uint32(q){y=ac
o=ad
goto y
}
goto k
z:Fn36925(m,b)
a=m.M
Z=0
*_i32(a,uint32(n))=Z
z=Z
goto A
B:p=aa
goto C
}
func Fn7997(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,af,c,ag,ah,ai,aj,ak,al,am,B,e,an,C,q,ao int32
var r,ap,b,aq,s,g,D,h,E,F,G,d,t,H,i,f int32
var ar,j,as,at,I,J,au,av,aw,K,L,ax,ay,az,N,O int32
var aA,aB,aC,u,v,k,w,P,aD,aE,aF,x,Q,aG,R,S int32
var aH,l,aI,T,U,aJ,V,W,X,Y,n,aK,y,o,Z,z int32
var aa,ab,p,aL,ac,ad,aM,aN int32
var ae,aO int64
A=0
af=m.G0
c=af-32
m.G0=c
ag= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+8)=c+12
*_i32(a,uint32(c)+4)=c+28
*_i32(a,uint32(c))=c+16
ah=Fn11538(m,ag,8572097,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah== -1{goto d
}
ae= *_i64(a,uint32(c)+16)
if ae<=0{goto e
}
B=base.I32_wrap_i64(ae)
e=Fn11462(m,(B+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(e)+16)=B
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
C=e+20
q= *_i32(a,uint32(c)+16)
ao= *_i32(a,uint32(c)+28)
aO=int64(*_u32(a,uint32(c)+12))
r=base.I32_wrap_i64(aO)
ap=m.G0
b=ap-240
m.G0=b
base.MemoryFill(m,b,int32(0),int32(200))
aq=7936
*_u16(a,uint32(b)+228)=uint16(aq)
*_i32(a,uint32(b)+224)=0
if r!=0{goto f
}
g:aH=m.G0
l=aH-16
m.G0=l
aI=int32(*_u8(a,uint32(b+228)))
if aI==0{goto h
}
i:if q!=0{goto j
}
k:m.G0=l+16
m.G0=b+240
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
aM= *_i32(a,uint32(c)+16)
aN=0
*_u8(a,uint32(C+aM))=uint8(aN)
b:m.G0=c+32
return
a:return
d:aj= *(*int32)(unsafe.Add(a,_consts[27]))
Fn7880(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
e:al= *(*int32)(unsafe.Add(a,_consts[37]))
Fn11514(m,al,1,9435437,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
f:s=A
g=A
l:if s==136{goto m
}
h=s
n:E=g+ao
F=136-h
G=r-g
if uint32(F)<uint32(G){goto o
}
d=G
p:t=0
if d==t{goto c
}
H=d&3
if 4<=uint32(d){goto q
}
v=t
r:k=b+(h+v)
w=E+v
P=H
s:aD=int32(*_u8(a,uint32(k)))
aE=int32(*_u8(a,uint32(w)))
aF=aD^aE
*_u8(a,uint32(k))=uint8(aF)
x=1
Q=P-x
if Q!=0{k=k+x
w=w+x
P=Q
goto s
}
c:aG= *_i32(a,uint32(b)+224)
R=aG+d
*_i32(a,uint32(b)+224)=R
S=g+d
if uint32(S)<uint32(r){s=R
g=S
goto l
}
goto g
m:Fn36925(m,b)
a=m.M
D=0
*_i32(a,uint32(b)+224)=D
h=D
goto n
o:d=F
goto p
q:i=t
t:f=i+(b+h)
ar=int32(*_u8(a,uint32(f)))
j=E+i
as=int32(*_u8(a,uint32(j)))
at=ar^as
*_u8(a,uint32(f))=uint8(at)
I=1
J=f+I
au=int32(*_u8(a,uint32(J)))
av=int32(*_u8(a,uint32(j+I)))
aw=au^av
*_u8(a,uint32(J))=uint8(aw)
K=2
L=f+K
ax=int32(*_u8(a,uint32(L)))
ay=int32(*_u8(a,uint32(j+K)))
az=ax^ay
*_u8(a,uint32(L))=uint8(az)
N=3
O=f+N
aA=int32(*_u8(a,uint32(O)))
aB=int32(*_u8(a,uint32(j+N)))
aC=aA^aB
*_u8(a,uint32(O))=uint8(aC)
u=i+4
if d&-4!=u{i=u
goto t
}
if H==0{goto c
}
v=u
goto r
h:T=b+224
U= *_i32(a,uint32(T))
switch U-135{case 0:goto u
case 1:goto v
default:W=U
}
w:Fn36923(m,b,b+229,W,1)
a=m.M
X=128
x: *_u8(a,uint32(l)+15)=uint8(X)
Y=1
Fn36923(m,b,l+15,135,Y)
a=m.M
Fn36925(m,b)
a=m.M
*_u8(a,uint32(b+228))=uint8(Y)
*_i32(a,uint32(b+224))=0
goto i
v:Fn36925(m,b)
a=m.M
V=0
*_i32(a,uint32(T))=V
W=V
goto w
u:aJ=int32(*_u8(a,uint32(b+229)))
X=aJ^ -128
goto x
j:n=b+224
aK= *_i32(a,uint32(n))
y=aK
o=0
y:if y==136{goto z
}
z=y
A:aa=136-z
ab=q-o
if uint32(aa)<uint32(ab){goto B
}
p=ab
C:Fn36924(m,b,C+o,z,p)
a=m.M
aL= *_i32(a,uint32(n))
ac=aL+p
*_i32(a,uint32(n))=ac
ad=o+p
if uint32(ad)<uint32(q){y=ac
o=ad
goto y
}
goto k
z:Fn36925(m,b)
a=m.M
Z=0
*_i32(a,uint32(n))=Z
z=Z
goto A
B:p=aa
goto C
}
func Fn8065(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var q,b,h,r,i,s,k,t,u,d,v,w,l,x,n,y int32
var z,f,A,B,C,e,g,D,E,o,F,c,G,p,H,I int32
var J,K,j,L int32
var N int64
q=m.G0
b=q-48
m.G0=b
h=Fn8039(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i= *_i32(a,uint32(h))
s= *(*int32)(unsafe.Add(a,_consts[38]))
k=Fn13251(m,s,l2,l3)
a=m.M
if k==0{goto d
}
u= *_i32(a,uint32(k))
d=Fn11437(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(d)+24)=0
*_i64(a,uint32(d))=111669149697
*_i32(a,uint32(d)+16)=775
*_i32(a,uint32(d)+8)=i
*_i32(a,uint32(b)+24)=778
*_i32(a,uint32(b)+16)=d
w= *_i32(a,uint32(i))
l=1
*_i32(a,uint32(i))=w+l
if l4!=0{goto e
}
n=l
f:y=int32(*_u8(a,uint32(l1)+28))
z=y+1
*_u8(a,uint32(l1)+28)=uint8(z)
f=0
Fn12023(m,u,f,f,l0,n,b+16,f,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=int32(*_u8(a,uint32(l1)+28))
C=B-1
*_u8(a,uint32(l1)+28)=uint8(C)
e= *_i32(a,uint32(b)+16)
g= *_i32(a,uint32(h))
D=int32(*_u8(a,uint32(g)+4))
if D&64!=0{goto b
}
E= *_i32(a,uint32(g))
o=E-1
*_i32(a,uint32(g))=o
if o!=0{goto b
}
Fn13315(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:c= *_i32(a,uint32(e)+8)
G= *_i32(a,uint32(c))
if uint32(G)<2{goto g
}
p=Fn13279(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(e)+16)=775
*_i32(a,uint32(e)+8)=p
I=int32(*_u8(a,uint32(c)+4))
if I&64!=0{j=p
goto c
}
J= *_i32(a,uint32(c))
*_i32(a,uint32(c))=J-1
K= *_i32(a,uint32(e)+8)
j=K
c: *_i32(a,uint32(h))=j
*_i32(a,uint32(e)+16)=1
Fn13803(m,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h:m.G0=b+48
return
a:return
d: *_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l2
Fn13876(m,0,9065662,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto h
e:x= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(b)+40)=x
N= *_i64(a,uint32(l4))
*_i64(a,uint32(b)+32)=N
n=2
goto f
g:j=c
goto c
}
func Fn8085(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,b,k,z,V,W,X,Y,c,A,B,Z,aa,C,ab,D int32
var h,i,d,ac,E,ad,r,s,ae,F,af,t,u,ag,G,l int32
var H,e,j,I,J,ah,v,w,K,ai,f,L,aj,N,n,ak int32
var g,al,O,am,x,y,P,Q,R,o,S,p,T,an,q,ao int32
var ap,aq,ar,as,at,au,av int32
var aw int64
_=au
U=m.G0
b=U-32
m.G0=b
k= *_i32(a,uint32(l0)+16)
z=k-56
V=Fn8039(m,z)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(l0)+28)
if X!=0{goto g
}
c= *_i32(a,uint32(V))
A=k-36
B= *_i32(a,uint32(A))
if B== -1{goto h
}
C=B
i:ab= *(*int32)(unsafe.Add(a,_consts[39]))
D=4
h=0
i= *_i32(a,uint32(c)+20)
d= *_i32(a,uint32(ab+C*12+D))
ac= *_i32(a,uint32(c)+8)
E=ac&D
if E!=0{goto j
}
if uint32(i)<=uint32(d){e=h
goto a
}
af= *_i32(a,uint32(c)+16)
t=d
u=af+d<<5+8
k:ag=int32(*_u8(a,uint32(u)))
if ag!=0{l=t
goto e
}
G=t+1
if i!=G{t=G
u=u+32
goto k
}
e=h
a:j=e
l:if j==0{goto m
}
I=int32(*_u8(a,uint32(j)+8))
if I==12{goto n
}
v=I
w=j
o:if v&255==10{goto p
}
f=w
L=v
q:if L&255!=8{goto f
}
aj=int32(*_u8(a,uint32(k-32)))
if aj&4!=0{goto r
}
N= *_i32(a,uint32(f))
n= *_i32(a,uint32(N)+16)
ak= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(ak)+16)
if n!=g{goto s
}
q=N
t:ao= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ao+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=q
c:m.G0=b+32
return
b:return
g:Fn11501(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto c
h:Fn8050(m,c,z)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *_i32(a,uint32(A))
C=aa
goto i
e:if uint32(i)<=uint32(l){e=h
goto a
}
H= *_i32(a,uint32(c)+16)
if E!=0{goto u
}
e=H+l<<5
goto a
j:if uint32(i)<=uint32(d){e=h
goto a
}
ad= *_i32(a,uint32(c)+16)
r=d
s=ad+d<<4+8
v:ae=int32(*_u8(a,uint32(s)))
if ae!=0{l=r
goto e
}
F=r+1
if i!=F{r=F
s=s+16
goto v
}
e=h
goto a
u:j=H+l<<4
goto l
m: *_i32(a,uint32(l1)+8)=1
goto c
n:J= *_i32(a,uint32(j))
ah=int32(*_u8(a,uint32(J)+8))
v=ah
w=J
goto o
f:ap= *_i32(a,uint32(f))
aq= *_i32(a,uint32(f)+4)
ar= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=ar
*_i32(a,uint32(b)+4)=aq
*_i32(a,uint32(b))=ap
aw=int64(*_i32(a,uint32(k-32)))
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=aw
as= *_i32(a,uint32(l0)+16)
at= *_i32(a,uint32(as)+16)
au=Fn11548(m,l1,at,2,b,0)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
goto c
p:K= *_i32(a,uint32(w))
ai=int32(*_u8(a,uint32(K)+16))
f=K+8
L=ai
goto q
r: *_i32(a,uint32(l1)+8)=1
goto c
s:al=int32(*_u8(a,uint32(g)+16))
if al&1!=0{goto w
}
R=n
x:o= *_i32(a,uint32(R)+8)
S=base.B2i32(o==g)
if o==g{p=S
goto d
}
if o!=0{R=o
goto x
}
p=S
d:T=p
y:if T==0{goto f
}
an= *_i32(a,uint32(f))
q=an
goto t
w:O= *_i32(a,uint32(n)+312)
if O==0{goto z
}
am= *_i32(a,uint32(n)+328)
x=am
y=O-1
A:P= *_i32(a,uint32(x))
Q=base.B2i32(P==g)
if P==g{p=Q
goto d
}
if y!=0{x=x+4
y=y-1
goto A
}
p=Q
goto d
z:T=0
goto y
}
func Fn8186(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,n,b,c,o,p,q,r,s,t,f,u,g,v,w,x int32
var h,i,y,z,A,j,k,B,l,C,D,E,F,G,e,H int32
var I int32
d=0
n=m.G0
b=n-48
m.G0=b
c= *_i32(a,uint32(l0)+16)
o=int32(*_i8(a,uint32(c-4059)))
p=int32(*_i8(a,uint32(c-4060)))
*_i32(a,uint32(b)+44)=d
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=d
*_i32(a,uint32(b)+28)=d
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+28
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+36
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+12)=b+32
r=Fn11538(m,q,9198476,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(c-4128))
if t==0{goto d
}
g= *_i32(a,uint32(b)+44)
if g!=0{goto e
}
h=p
f:i= *_i32(a,uint32(b)+40)
if i!=0{goto g
}
j=o
h:k= *_i32(a,uint32(b)+28)
if k==0{goto i
}
F=Fn8842(m,k,3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=F
j:if e== -500{goto b
}
H=Fn8187(m,c-4168,h,j,e,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!= -1{goto b
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
a:return
d:f=0
Fn13876(m,f,9022530,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
e:v= *_i32(a,uint32(b)+36)
if v==1{x=int32(*_i8(a,uint32(g)))
h=x
goto f
}
Fn11511(m,1,8660953,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:y= *_i32(a,uint32(b)+32)
if y==1{A=int32(*_i8(a,uint32(i)))
j=A
goto h
}
Fn11511(m,2,8660953,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
i:B=int32(*_u8(a,uint32(c-4052)))
if B==1{goto k
}
c:E= *_i32(a,uint32(c-4056))
e=E
goto j
k:l=0
Fn10898(m,l,8192,9555068,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[27]))
if D!=0{goto b
}
goto c
goto c
}
func Fn8407(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,w,x,b,y,i,z,j,A,c,k,B,C,D int32
var e,E,f,F,G,H,I,l,J,K,d,L,g,N,n,O int32
var h,o,P,p,Q,R,S,q,T int32
var U,r,s,V,W int64
t=m.G0
u=m.G4
if t-u<65536{goto d
}
v=m.G0
m.G0=v-32
w= *_i32(a,uint32(l0)+28)
if w!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(b-56))
if y== -1{goto f
}
j=b-128
Fn8376(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=b-104
k= *_i32(a,uint32(c))
B= *_i32(a,uint32(k)+64)
C= *_i32(a,uint32(B)+16)
m.T0[C].(func(*base.Module,int32))(m,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=b+ -64
U= *_i64(a,uint32(e))
r=U+1
*_i64(a,uint32(e))=r
s= *_i64(a,uint32(b-40))
if s!= -1{goto g
}
h:Fn8376(m,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f= *_i32(a,uint32(c))
if f==0{goto b
}
F= *_i32(a,uint32(f)+64)
G= *_i32(a,uint32(F)+4)
H=m.T0[G].(func(*base.Module,int32)int32)(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto b
}
l= *_i32(a,uint32(c))
J= *_i32(a,uint32(l)+64)
K= *_i32(a,uint32(J)+8)
d=m.T0[K].(func(*base.Module,int32)int32)(m,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if d==0{goto c
}
g= *_i32(a,uint32(d))
N= *_i32(a,uint32(d)+4)
n= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b-88))=n
*_i32(a,uint32(b-92))=N
*_i32(a,uint32(b-96))=g
if n&65280==0{goto c
}
O= *_i32(a,uint32(g))
*_i32(a,uint32(g))=O+1
c:h=b-80
o= *_i32(a,uint32(c))
P= *_i32(a,uint32(o)+64)
p= *_i32(a,uint32(P)+12)
if p!=0{goto i
}
W= *_i64(a,uint32(e))
*_i64(a,uint32(h))=W
q=4
j: *_i32(a,uint32(b-72))=q
b:T=m.G0
m.G0=T+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
x=m.ExcPending
if x==0{goto b
}
a:return
f:i=0
Fn13876(m,i,9057933,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
g:V= *_i64(a,uint32(b-48))
if s<=r-V{goto b
}
goto h
i:m.T0[p].(func(*base.Module,int32,int32))(m,o,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[27]))
if R==0{goto b
}
Fn13803(m,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
q=0
goto j
}
func Fn8418(m*base.Module,l0 int32,l1 int32){a:=m.M
var ah,b,ai,aj,ak,h,al,G,am,an,ao,ap,aq,ar,as,d int32
var c,q,i,at,r,s,g,H,t,I,J,K,u,au,L,N int32
var O,av,e,P,aw,ax,Q,ay,R,az,S,T,j,aA,U,v int32
var w,x,aB,V,y,W,k,l,X,aC,aD,Y,z,Z,A,B int32
var f,aE,aF,aa,ab,ac,aG,C,ad,aH,n,aI int32
var ae,D,af,E,o,p,aJ,aK,ag,aL,aM,F,aN,aO int64
_,_=ar,aL
ah=m.G0
b=ah-48
m.G0=b
ai= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+36
aj=Fn11538(m,ai,9223099,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if aj== -1{goto c
}
h= *_i32(a,uint32(l0)+16)
al= *_i32(a,uint32(h-56))
if al== -1{goto l
}
an=int32(*_u8(a,uint32(h-47)))
if an&1==0{goto m
}
d= *_i32(a,uint32(h-16))
c= *_i32(a,uint32(b)+36)
q=int32(*_i8(a,uint32(c)+20))
if 57<q{goto d
}
i= *_i32(a,uint32(c)+16)
if q<=47{goto n
}
o:r=c+20
s=b+40
g=0
H=int32(*_u8(a,uint32(r)))
t=base.B2i32(H==45)
I=r+t
ae=int64(*_i8(a,uint32(I)))
if base.B2i32(1<uint32(i))&base.B2i32(ae==48)!=0{e=g
goto a
}
if 19<i-t{e=g
goto a
}
D=ae-48
*_i64(a,uint32(s))=D
if H==45{goto p
}
J=1
q:if i!=J{goto r
}
o=D
s:av=int32(*_u8(a,uint32(r)))
if av==45{goto t
}
if o<0{e=g
goto a
}
u:e=1
a:if e==0{goto d
}
p= *_i64(a,uint32(b)+40)
P=0
aw=int32(*_u8(a,uint32(d)+8))
if aw&4!=0{goto v
}
R= *_i32(a,uint32(d)+16)
az= *_i32(a,uint32(d)+12)
S= *_i32(a,uint32(R+(az|base.I32_wrap_i64(p))<<2))
if S== -1{v=P
goto e
}
T=S
w:j=T+R
aK= *_i64(a,uint32(j)+16)
if aK!=p{goto g
}
aA= *_i32(a,uint32(j)+24)
if aA!=0{goto g
}
w=j
h:f=w
x:if f==0{goto y
}
aa= *_i32(a,uint32(f)+8)
if aa&65280==0{n=f
goto i
}
if aa&255==10{goto z
}
C=f
A:ad= *_i32(a,uint32(C))
aH= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=aH+1
n=C
i:aO= *_i64(a,uint32(n))
aI= *_i32(a,uint32(n)+8)
*_i32(a,uint32(l1)+8)=aI
*_i64(a,uint32(l1))=aO
c:m.G0=b+48
return
b:return
l:G=0
Fn13876(m,G,9057933,G)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
goto c
m:ao= *_i32(a,uint32(h)+16)
ap= *_i32(a,uint32(ao)+4)
*_i32(a,uint32(b))=ap
aq= *(*int32)(unsafe.Add(a,_consts[40]))
ar=Fn11991(m,aq,0,9516328,b)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto c
d:ag= *_i64(a,uint32(c)+8)
if ag==0{goto B
}
F=ag
C:x= *_i32(a,uint32(d)+16)
aB= *_i32(a,uint32(d)+12)
V= *_i32(a,uint32(x+(aB|base.I32_wrap_i64(F))<<2))
if V== -1{goto D
}
y=V+x
W= *_i32(a,uint32(y)+24)
if W==c{A=y
goto j
}
k=y
l=W
E:aN= *_i64(a,uint32(k)+16)
if aN!=F{goto f
}
if l==0{goto f
}
X= *_i32(a,uint32(l)+16)
aC= *_i32(a,uint32(c)+16)
if X!=aC{goto f
}
aD=Fn37983(m,l+20,c+20,X)
a=m.M
if aD==0{A=k
goto j
}
f:Y= *_i32(a,uint32(k)+12)
if Y== -1{goto F
}
z=Y+x
Z= *_i32(a,uint32(z)+24)
if Z!=c{k=z
l=Z
goto E
}
A=z
j:B=A
k:f=B
goto x
n:if q!=45{goto d
}
at=int32(*_u8(a,uint32(c)+21))
if uint32((at-58)&255)<246{goto d
}
goto o
p:J=2
goto q
r:K=t^ -1+i
af=D
u=I+1
G:au=int32(*_u8(a,uint32(u)))
L=au-48
if 9<uint32(L&255){e=g
goto a
}
E=af*10+base.I64_extend_i32_u(L)&255
*_i64(a,uint32(s))=E
N=1
O=K-N
if O!=0{K=O
af=E
u=u+N
goto G
}
o=E
goto s
t:if o-1<0{e=g
goto a
}
*_i64(a,uint32(s))=0-o
goto u
e:w=v
goto h
v:aJ=int64(*_u32(a,uint32(d)+20))
if uint64(p)<uint64(aJ){goto H
}
I:w=0
goto h
H:ax= *_i32(a,uint32(d)+16)
Q=ax+base.I32_wrap_i64(p)<<4
ay=int32(*_u8(a,uint32(Q)+8))
if ay!=0{v=Q
goto e
}
goto I
J:v=P
goto e
g:U= *_i32(a,uint32(j)+12)
if U!= -1{T=U
goto w
}
goto J
B:aL=Fn13772(m,c)
a=m.M
aM= *_i64(a,uint32(c)+8)
F=aM
goto C
D:B=0
goto k
F:B=0
goto k
y:aE= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+16)=aE
Fn13870(m,2,9595652,b+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
goto c
z:ab= *_i32(a,uint32(f))
ac=ab+8
aG=int32(*_u8(a,uint32(ab)+17))
if aG==0{n=ac
goto i
}
C=ac
goto A
}
func Fn8459(m*base.Module,l0 int32){a:=m.M
var h,q,i,r,s,t,f,u,v,w,x,y,j,z,A,k int32
var g,B,d,C,D,l,E,F,e,G,b,H,n,I,J,K int32
var L,c,N,o,O,P,Q,R int32
var p int64
h=l0-128
Fn8376(m,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
i= *_i32(a,uint32(l0-104))
if i!=0{goto g
}
h:s=int32(*_u8(a,uint32(l0-120)))
if s!=0{goto i
}
j:f=l0-56
u= *_i32(a,uint32(f))
if u!=7{goto e
}
v= *_i32(a,uint32(l0-32))
Fn13460(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(l0-40)))
if x==0{goto e
}
Fn13803(m,l0-48)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e:j= *_i32(a,uint32(f))
if j&-2==2{goto k
}
k=j
l:if k&-2!=8{goto b
}
g= *_i32(a,uint32(l0-32))
if g!=0{goto m
}
n:d= *_i32(a,uint32(l0-28))
if d==0{goto b
}
C=int32(*_u8(a,uint32(d)+4))
if C&64!=0{goto b
}
D= *_i32(a,uint32(d))
l=D-1
*_i32(a,uint32(d))=l
if l!=0{goto b
}
Fn11415(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:F= *_i32(a,uint32(f))
if F&-2!=10{goto f
}
e=l0-48
G= *_i32(a,uint32(e))
if G==0{goto f
}
b= *_i32(a,uint32(l0-36))
if b==0{goto d
}
H= *_i32(a,uint32(b))
n=H-1
*_i32(a,uint32(b))=n
if n==0{goto o
}
J= *_i32(a,uint32(b)+4)
if J&-1008!=0{goto d
}
Fn13207(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d:Fn11603(m,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c= *_i32(a,uint32(l0-32))
if c==0{goto c
}
N= *_i32(a,uint32(c))
o=N-1
*_i32(a,uint32(c))=o
if o==0{goto p
}
P= *_i32(a,uint32(c)+4)
if P&-1008!=0{goto c
}
Fn13207(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c: *_i32(a,uint32(e)+16)=0
p=0
*_i64(a,uint32(e)+8)=p
*_i64(a,uint32(e))=p
f:Fn13600(m,l0)
a=m.M
R=m.ExcPending
if R==0{return
}
a:return
g:Fn13460(m,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto h
i:Fn13803(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto j
k:Fn13803(m,l0-16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(f))
k=A
goto l
m:B= *_i32(a,uint32(g)+24)
*_i32(a,uint32(g)+24)=B-1
goto n
o:Fn13596(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto d
p:Fn13596(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
goto c
}
func Fn8685(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,c,B,h,e,p,d,q,f,C,r,i,s,D,j,t int32
var E,F,u,v,k,l,n,b,w,x,G,y,z,A,H,I int32
var J,K,L,g,N int32
o=base.I32_div_u_s(l1+2,int32(3))
c=Fn11465(m,o,4,24)
a=m.M
B=m.ExcPending
if B!=0{return 0
}
*_i32(a,uint32(c)+16)=o<<2
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if uint32(l1)<3{l=l0
n=l1
b=h
}else{e=l0
p=l1
d=h
for{q=int32(*_u8(a,uint32(e)))
f=2
C=int32(*_u8(a,uint32(int32(uint32(q)>>(uint(f)%32)))+uint32(_consts[41])))
*_u8(a,uint32(d))=uint8(C)
r=1
i=4
s=int32(*_u8(a,uint32(e+r)))
D=int32(*_u8(a,uint32(q<<(uint(i)%32)&48|int32(uint32(s)>>(uint(i)%32)))+uint32(_consts[41])))
*_u8(a,uint32(d+r))=uint8(D)
j=3
t=int32(*_u8(a,uint32(e+f)))
E=int32(*_u8(a,uint32(t&63)+uint32(_consts[41])))
*_u8(a,uint32(d+j))=uint8(E)
F=int32(*_u8(a,uint32(s<<(uint(f)%32)&60|int32(uint32(t)>>6))+uint32(_consts[41])))
*_u8(a,uint32(d+f))=uint8(F)
u=e+j
v=d+i
k=p-j
if uint32(f)<uint32(k){e=u
p=k
d=v
continue
}
break
break
}
l=u
n=k
b=v
}
if n==0{g=b
}else{w=int32(*_u8(a,uint32(l)))
x=2
G=int32(*_u8(a,uint32(int32(uint32(w)>>(uint(x)%32)))+uint32(_consts[41])))
*_u8(a,uint32(b))=uint8(G)
y=w<<4&48
if n==x{z=int32(*_u8(a,uint32(l)+1))
A=4
H=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(A)%32))|y)+uint32(_consts[41])))
*_u8(a,uint32(b)+1)=uint8(H)
I=int32(*_u8(a,uint32(z<<2&60)+uint32(_consts[41])))
*_u8(a,uint32(b)+2)=uint8(I)
J=61
*_u8(a,uint32(b)+3)=uint8(J)
g=b+A
}else{K=int32(*_u8(a,uint32(y)+uint32(_consts[41])))
*_u8(a,uint32(b)+1)=uint8(K)
L=15677
*_u16(a,uint32(b)+2)=uint16(L)
g=b+4
}
}
N=0
*_u8(a,uint32(g))=uint8(N)
*_i32(a,uint32(c)+16)=g-h
return c
}
func Fn8714(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,t,b,i,u,d,v,j,w,x,e,k,l,y,z,n int32
var o,p,A,B,q,C,D,E,c,r,F,G,f,g,s,H int32
var I,J int32
var K,L int64
h=0
t=m.G0
b=t-96
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=h
if i==h{goto d
}
j=l0+48
w=Fn11608(m,j,b+32,b+12,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto e
}
Fn11603(m,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
n=i-1
*_i32(a,uint32(b)+68)=n
o=0
if n!=0{goto f
}
p=o
g: *_i32(a,uint32(b)+60)=p
A=int32(*_u8(a,uint32(l0)+27))
if A&8!=0{goto h
}
q=o
i: *_i32(a,uint32(b)+76)=q
*_i32(a,uint32(b)+56)=b+80
C=Fn12021(m,b+32,b+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto b
}
E=int32(*_u8(a,uint32(b)+88))
switch E{case 0:goto b
default:case 10:goto j
}
c:J= *_i32(a,uint32(b)+88)
*_i32(a,uint32(l1)+8)=J
L= *_i64(a,uint32(b)+80)
*_i64(a,uint32(l1))=L
b:m.G0=b+96
return
d:Fn11502(m,1,-1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return
e:e= *_i32(a,uint32(b)+8)
if e!=0{goto k
}
k=9
l:if e!=0{goto m
}
l=12
n:Fn11503(m,k,1,e,l,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
k:k=2
goto l
m:l=0
goto n
f:p=l0- -64
goto g
h:B= *_i32(a,uint32(l0)+44)
q=B
goto i
j:c= *_i32(a,uint32(b)+80)
r= *_i32(a,uint32(c))
if r==1{goto o
}
*_i32(a,uint32(c))=r-1
f= *_i32(a,uint32(b)+80)
g= *_i32(a,uint32(f)+8)
s= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+88)=s
H= *_i32(a,uint32(f)+12)
*_i32(a,uint32(b)+84)=H
*_i32(a,uint32(b)+80)=g
if s&65280==0{goto c
}
I= *_i32(a,uint32(g))
*_i32(a,uint32(g))=I+1
goto c
o:K= *_i64(a,uint32(c)+8)
F= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+88)=F
*_i64(a,uint32(b)+80)=K
Fn11458(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
goto c
}
func Fn8721(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,s,b,t,u,v,w,l,x,n,f,y,g,z,o,A int32
var B,C,c,p,D,h,d,i,E,F,j,q,G,r,H,I int32
var J int32
var k int64
_=I
e=0
s=m.G0
b=s-112
m.G0=b
*_i32(a,uint32(b)+56)=e
k=0
*_i64(a,uint32(b)+48)=k
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+32)=k
*_i32(a,uint32(b)+28)=e
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+56
*_i32(a,uint32(b))=b- -64
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b)+8)=b+28
u=Fn11538(m,t,9511161,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!= -1{goto c
}
d:m.G0=b+112
return
a:return
c:w= *_i32(a,uint32(b)+32)
if w==28090144{goto e
}
f:f= *_i32(a,uint32(b)+44)
if f!=0{goto g
}
h:g= *_i32(a,uint32(b)+48)
if g!=0{goto i
}
j:o= *_i32(a,uint32(b)+56)
if o==0{goto b
}
A=Fn11465(m,o,16,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+52)=A
C= *_i32(a,uint32(b)+56)
if C==0{goto b
}
c=4
p=e
k:D= *_i32(a,uint32(b)+28)
h=D+c
d=4
i= *_i32(a,uint32(h-d))
E= *_i32(a,uint32(h))
F= *_i32(a,uint32(b)+52)
j=F+c
q= *_i32(a,uint32(h+d))
*_i32(a,uint32(j+d))=q
*_i32(a,uint32(j))=E
*_i32(a,uint32(j-d))=i
if q&65280!=0{goto l
}
m:r=p+1
H= *_i32(a,uint32(b)+56)
if uint32(r)<uint32(H){c=c+16
p=r
goto k
}
b:I=Fn8722(m,b+32)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto d
e:l=Fn11446(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
n= *_i32(a,uint32(b)+32)
base.MemoryCopy(m,l,n,int32(156))
*_i32(a,uint32(n)+8)=0
*_i32(a,uint32(b)+32)=l
goto f
g:y= *_i32(a,uint32(f))
*_i32(a,uint32(f))=y+1
goto h
i:z= *_i32(a,uint32(g))
*_i32(a,uint32(g))=z+1
goto j
l:G= *_i32(a,uint32(i))
*_i32(a,uint32(i))=G+1
goto m
}
func Fn8945(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,t,y,z,j,A,B,k,d,u,q,v,l,r,e int32
var C,D,E,f,g,F,w,G,h,H,I,J,K,b,i,L int32
var N,O,P,x int32
var n,s,c int64
o= *_i32(a,uint32(l0)+28)
if uint32(o)<=2{goto f
}
Fn11502(m,0,2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
c:P=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if P!=0{goto g
}
x=2
h: *_i32(a,uint32(l1)+8)=x
return
b:if b==0{goto c
}
i= *_i32(a,uint32(b))
L= *_i32(a,uint32(i)+24)
if L!=0{goto i
}
Fn13804(m,i+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(i)+16)=4
*_i64(a,uint32(i)+8)=c
goto c
j:h= *_i32(a,uint32(k))
H= *_i32(a,uint32(h)+24)
if H!=0{goto k
}
Fn13804(m,h+8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(h)+16)=6
K= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(h)+8)=K
b=d
c=n
goto b
d:e= *_i32(a,uint32(v))
C= *_i32(a,uint32(e)+24)
if C!=0{goto l
}
Fn13804(m,e+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=Fn37997(m,l)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
w=g+20
if f!=0{goto m
}
n:G=0
*_u8(a,uint32(f+w))=uint8(G)
*_i32(a,uint32(e)+16)=262
*_i32(a,uint32(e)+8)=g
b=r
c=s
goto b
e:n=int64(*(*int32)(unsafe.Add(a,_consts[42])))
u= *(*int32)(unsafe.Add(a,_consts[43]))
if u!=0{goto o
}
q=0
p:if k==0{b=d
c=n
goto b
}
if q==0{goto j
}
v=k
l=q
r=d
s=n
goto d
q:B=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if B!=1{goto c
}
k=0
d=0
goto e
f:if o==0{goto q
}
if o==2{goto r
}
p=0
s:t=l0+48
y=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if y!=0{k=t
d=p
goto e
}
v=t
l=9844351
r=p
s=0
goto d
r:p=l0- -64
goto s
a:return
o:q=u+20
goto p
l:Fn11620(m,e,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=r
c=s
goto b
m:base.MemoryCopy(m,w,l,f)
goto n
k:Fn11618(m,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=d
c=n
goto b
i:Fn11616(m,i,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
g:x=3
goto h
}
func Fn8948(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,f,g,h,w,c,x,i,y,z,j,k,l,n,A int32
var B,C,o,d,D,E,p,F,G,q,H,I,r,s int32
var t,J,e,K,u int64
_=I
v=m.G0
b=v-16
m.G0=b
*_i64(a,uint32(b)+8)=0
f= *_i32(a,uint32(l0)+28)
if 2<=uint32(f){goto f
}
if f==0{goto c
}
c=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==4{goto g
}
i=1
y=Fn11526(m,c,b+8,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto h
}
j=i
k=9
l=c
i:n=0
Fn11503(m,k,j,n,n,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b+16
return
c:s= *(*int32)(unsafe.Add(a,_consts[44]))
if s==0{goto j
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(s)
goto b
d:if e==0{goto c
}
B=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if B!=1{goto e
}
C=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if C&1!=0{goto e
}
o= *(*int32)(unsafe.Add(a,_consts[43]))
if o!=0{goto k
}
d=0
l:D= *(*int32)(unsafe.Add(a,_consts[42]))
if d!=0{goto m
}
p=0
Fn10898(m,p,2,8484644,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n: *_i32(a,uint32(l1)+8)=2
goto b
h:J= *_i64(a,uint32(b)+8)
e=J
goto d
f:g=1
h=0
Fn11502(m,h,g)
a=m.M
w=m.ExcPending
if w==0{j=h
k=g
l=0
goto i
}
a:return
g:t= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=t
e=t
goto d
e:G= *(*int32)(unsafe.Add(a,_consts[46]))
if G!=0{goto o
}
u=e
p:I=28087244
r= *(*int32)(unsafe.Add(a,_consts[44]))
*(*uint32)(unsafe.Add(a,_consts[44]))=uint32(u)
if r!=0{goto q
}
*_i32(a,uint32(l1)+8)=3
goto b
k:d=o+20
goto l
m: *_i32(a,uint32(b)+4)=D
*_i32(a,uint32(b))=d
Fn10898(m,0,2,9534376,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto n
o:q=0
Fn10898(m,q,2,8523220,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
K= *_i64(a,uint32(b)+8)
u=K
goto p
q: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(r)
goto b
j: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn9111(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,Q,h,R,w,S,i,T,x,U,y,z,A,B int32
var C,D,V,W,X,E,j,k,F,Y int32
var Z,l,b,aa,n,d,ab,ac,G,H,e,o,p,I,J,K float64
var q,r,f,L,N,g,ad,ae float64
var c,O,P,s int64
t=0
u= *_i32(a,uint32(l0)+28)
if uint32(u-3)<=4294967293{goto h
}
h=l0+48
R=int32(*_u8(a,uint32(l0)+56))
if R==5{goto i
}
w=1
l=Fn11529(m,h,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if base.F64_ne(l,l)!=0{y=h
z=w
goto j
}
b=l
k:if u==1{goto l
}
i=l0- -64
T=int32(*_u8(a,uint32(l0)+72))
if T==5{goto m
}
x=2
n=Fn11529(m,i,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if base.F64_eq(n,n)!=0{d=n
goto d
}
y=i
z=x
j:A=9
B=y
C=z
D=20
n:Fn11503(m,A,C,0,D,B)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return
o: *_i32(a,uint32(l1)+8)=5
ad=Fn37880(m,b)
a=m.M
ae=Fn37880(m,d)
a=m.M
*_f64(a,uint32(l1))=base.F64_div(ad,ae)
return
e:Fn11511(m,2,9435437,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
p:if base.F64_eq(d,float64(10))!=0{goto q
}
if base.F64_eq(d,float64(1))!=0{goto r
}
if base.F64_le(d,float64(0))==0{goto o
}
goto e
f: *_i32(a,uint32(l1)+8)=5
ac=Fn37880(m,b)
a=m.M
*_f64(a,uint32(l1))=ac
return
d:X= *_i32(a,uint32(l0)+28)
if X==1{goto f
}
if base.F64_ne(d,float64(2))!=0{goto p
}
*_i32(a,uint32(l1)+8)=5
ab=Fn37884(m,b)
a=m.M
*_f64(a,uint32(l1))=ab
return
l:W= *_i32(a,uint32(l0)+28)
if W!=1{goto e
}
goto f
h:v=1
Fn11502(m,v,2)
a=m.M
Q=m.ExcPending
if Q==0{A=v
B=t
C=t
D=0
goto n
}
a:return
i:Z= *_f64(a,uint32(h))
b=Z
goto k
m:aa= *_f64(a,uint32(i))
d=aa
goto d
q: *_i32(a,uint32(l1)+8)=5
c=base.I64_reinterpret_f64(b)
if c<=4503599627370495{goto s
}
if 9218868437227405311<uint64(c){N=b
goto g
}
E= -1023
O=int64(uint64(c)>>32)
if O!=1072693248{goto t
}
if base.I32_wrap_i64(c)!=0{s=c
j=E
k=1072693248
goto b
}
g=float64(0)
c: *_f64(a,uint32(l1))=g
return
g:g=N
goto c
b:F=k+614242
G=base.F64_convert_i32_s(int32(uint32(F)>>20)+j)
H=base.F64_mul(G,float64(0.30102999566361177))
e=base.F64_add(base.F64_reinterpret_i64(s&4294967295|base.I64_extend_i32_u(F&1048575+1072079006)<<32),float64(-1))
o=base.F64_mul(e,base.F64_mul(e,float64(0.5)))
p=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(e,o))& -4294967296)
I=float64(0.4342944818781689)
J=base.F64_mul(p,I)
K=base.F64_add(H,J)
q=base.F64_div(e,base.F64_add(e,float64(2)))
r=base.F64_mul(q,q)
f=base.F64_mul(r,r)
L=base.F64_add(base.F64_mul(q,base.F64_add(o,base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(f,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(r,base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(f,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(e,p),o))
N=base.F64_add(K,base.F64_add(base.F64_add(J,base.F64_sub(H,K)),base.F64_add(base.F64_mul(L,I),base.F64_add(base.F64_mul(G,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(L,p),float64(2.5082946711645275e-11))))))
goto g
u:P=base.I64_reinterpret_f64(base.F64_mul(b,float64(1.8014398509481984e+16)))
s=P
j= -1077
k=base.I32_wrap_i64(int64(uint64(P)>>32))
goto b
s:if base.F64_eq(b,float64(0))!=0{goto v
}
if 0<=c{goto u
}
g=base.F64_div(base.F64_sub(b,b),float64(0))
goto c
v:g=math.Float64frombits(uint64(0xfff0000000000000))
goto c
t:s=c
j=E
k=base.I32_wrap_i64(O)
goto b
r: *_i32(a,uint32(l1)+8)=5
*_i64(a,uint32(l1))=9221120237041090560
return
}
func Fn9156(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,t,b,l,u,v,w,i,x,y,z,A,B,d,C,n int32
var o,D,f,E,F,G,p,H,e,I,J,K,q,L,g,N int32
var r,O,c int32
var s,P,Q,j,k int64
h=0
t=m.G0
b=t-48
m.G0=b
l=l0+20
u= *_i32(a,uint32(l0)+16)
v=Fn37982(m,l,h,u)
a=m.M
if v!=0{goto f
}
s=12
if l1==0{k=s
goto c
}
i=Fn13251(m,l1,8455750,4)
a=m.M
if i==0{k=s
goto c
}
x=int32(*_u8(a,uint32(i)+8))
if x==4{goto g
}
Q=Fn13641(m,i,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=Q
h:if 18446744073709551587<uint64(j-32){k=j
goto c
}
*_i64(a,uint32(b)+16)=j
Fn13880(m,9012942,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=h
b:m.G0=b+48
return c
f:Fn13880(m,8660571,0)
a=m.M
w=m.ExcPending
if w==0{c=h
goto b
}
a:return 0
c: *_i64(a,uint32(b))=k
A=Fn11088(m,b+38,10,9582540,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=Fn9157(m,22,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if d==0{c=h
goto b
}
n=d+20
o= *_i32(a,uint32(d)+16)
D=0
*_u8(a,uint32(n+o))=uint8(D)
f=Fn13785(m,b+38,A,n,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=int32(*_u8(a,uint32(d)+4))
if F&64!=0{goto d
}
G= *_i32(a,uint32(d))
p=G-1
*_i32(a,uint32(d))=p
if p!=0{goto d
}
Fn11415(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d:e=Fn8767(m,l,f+20)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(f)+4))
if J&64!=0{goto e
}
K= *_i32(a,uint32(f))
q=K-1
*_i32(a,uint32(f))=q
if q!=0{goto e
}
Fn11415(m,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e:g=0
if e==g{c=g
goto b
}
N= *_i32(a,uint32(e)+16)
if 12<uint32(N){goto i
}
r= *_i32(a,uint32(e)+4)
if r&64!=0{c=g
goto b
}
if r&128!=0{goto j
}
Fn11415(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=g
goto b
g:P= *_i64(a,uint32(i))
j=P
goto h
i:c=e
goto b
j:Fn38023(m,e)
a=m.M
c=g
goto b
}
func Fn9250(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,q,i,l,e,r,g,n,s,t,b,j,o,p,c,d int32
var f,w,x,y,z,h,A,u,B,k int32
v=m.G0
q=v-256
m.G0=q
i=l0+20
l= *_i32(a,uint32(l0)+16)
e=i+l
if l1&1==0{b=i
goto b
}
if l==0{b=i
goto b
}
r=l
g=i
f:n=int32(*_u8(a,uint32(g)))
if 32<uint32(n){b=g
goto b
}
if n&59==9{goto d
}
switch n{case 0,10,11,12,32:goto d
default:b=g
}
b:if l1&2==0{c=b
d=e
goto a
}
if b==e{c=b
d=e
goto a
}
j=e
g:o=j-1
p=int32(*_u8(a,uint32(o)))
if 32<uint32(p){c=b
d=j
goto a
}
if p&59==9{goto e
}
switch p{case 0,10,11,12,32:goto e
default:c=b
d=j
}
a:f=d-c
w= *_i32(a,uint32(l0)+16)
if f==w{goto h
}
if c==d{goto i
}
h=Fn11462(m,(f+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto j
}
*_i32(a,uint32(h)+16)=f
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
u=h+20
if f!=0{goto k
}
l:B=0
*_u8(a,uint32(f+u))=uint8(B)
k=h
c:m.G0=q+256
return k
m:c=e
d=e
goto a
d:s=1
t=r-s
if t!=0{r=t
g=g+s
goto f
}
goto m
n:c=b
d=b
goto a
e:if o!=b{j=o
goto g
}
goto n
h:x=int32(*_u8(a,uint32(l0)+4))
if x&64!=0{k=l0
goto c
}
y= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=y+1
k=l0
goto c
i:z= *(*int32)(unsafe.Add(a,_consts[0]))
k=z
goto c
j:return 0
k:base.MemoryCopy(m,u,c,f)
goto l
}
func Fn9288(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var H,b,c,I,h,J,K,L,t,N,u,v,O,P,d,e int32
var f,Q,i,R,S,T,w,U,x,V,W,j,g,k,X,y int32
var l,n,o,z,A,B,p,C,q,D,E,r,F,G,Y,s int32
var Z int32
H=m.G0
b=H-32
m.G0=b
c= *_i32(a,uint32(l1))
I=int32(*_u8(a,uint32(l1)+8))
if I==6{d=l1
e=c
goto b
}
*_i32(a,uint32(b)+16)=c
h= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=h
J= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=J
if h&65280!=0{goto f
}
t=h
g:if t&255==6{goto h
}
u=b+16
v=Fn11532(m,u,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if v!=0{d=u
e=v
goto b
}
Fn11508(m,1,4,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
F=b+16
G=l2
i:Fn13803(m,F)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
s=G
j:if s==b{goto k
}
d:m.G0=b+32
return
b:f= *_i32(a,uint32(l2))
Q=int32(*_u8(a,uint32(l2)+8))
if Q==6{j=l2
g=f
goto c
}
*_i32(a,uint32(b))=f
i= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=i
R= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=R
if i&65280!=0{goto l
}
w=i
m:if w&255==6{goto n
}
x=Fn11532(m,b,2)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if x!=0{j=b
g=x
goto c
}
Fn11508(m,2,4,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
r=b
o:if d!=b+16{s=r
goto j
}
F=d
G=r
goto i
f:K= *_i32(a,uint32(c))
*_i32(a,uint32(c))=K+1
L=int32(*_u8(a,uint32(b)+24))
t=L
goto g
h:N= *_i32(a,uint32(b)+16)
d=b+16
e=N
goto b
a:return
c:k= *_i32(a,uint32(g)+16)
X= *_i32(a,uint32(e)+16)
if uint32(k)<=uint32(X){goto p
}
E=2
q: *_i32(a,uint32(l0)+8)=E
r=j
goto o
l:S= *_i32(a,uint32(f))
*_i32(a,uint32(f))=S+1
T=int32(*_u8(a,uint32(b)+8))
w=T
goto m
n:U= *_i32(a,uint32(b))
j=b
g=U
goto c
p:y=20
l=0
if k==l{q=l
goto e
}
n=e+y
o=g+y
z=k
r:A=int32(*_u8(a,uint32(n)))
B=int32(*_u8(a,uint32(o)))
if A==B{goto s
}
q=A-B
e:if q!=0{goto t
}
D=3
u:E=D
goto q
s:p=1
C=z-p
if C!=0{n=n+p
o=o+p
z=C
goto r
}
q=l
goto e
t:D=2
goto u
k:Fn13803(m,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto d
goto d
}
func Fn9428(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var s,b,t,e,u,v,f,w,g,h,i,x,y,j,z,k int32
var l,A,n,B,C,D,E,F,o,c,p,G,H,I,q,J int32
var r,K,L,d int32
s=m.G0
b=s-80
m.G0=b
t=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if t!=0{goto d
}
e=l1+8
u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+16)
f=Fn13251(m,v+48,8808984,4)
a=m.M
if f==0{goto e
}
w= *_i32(a,uint32(f))
g= *_i32(a,uint32(l0)+100)
h=128
*_i32(a,uint32(l0)+100)=g|h
*_i32(a,uint32(b)+12)=0
i=g&h
x=Fn9427(m,l0,e,b+12,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{d= -1
goto c
}
j=4
*_i32(a,uint32(b)+40)=j
*_i32(a,uint32(b)+24)=j
*_i64(a,uint32(b)+16)=l2
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(l3)
z= *_i32(a,uint32(l1)+44)
if z==l0+8{goto f
}
k=2
g: *_i32(a,uint32(b)+56)=4
*_i64(a,uint32(b)+48)=base.I64_extend_i32_s(k)
l= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l)+16)
n=0
Fn12023(m,w,l,A,b- -64,3,b+16,n,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(b)+72))
if C==0{goto h
}
D=Fn13668(m,b- -64)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn13803(m,b- -64)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o=D-1
i:c= *_i32(a,uint32(b)+12)
if c==0{goto b
}
p= *_i32(a,uint32(e))
G= *_i32(a,uint32(p)+16)
H= *_i32(a,uint32(c)+16)
Fn11632(m,G,p,c+20,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
q= *_i32(a,uint32(c)+4)
if q&64!=0{goto b
}
J= *_i32(a,uint32(c))
r=J-1
*_i32(a,uint32(c))=r
if r!=0{goto b
}
if q&128!=0{goto j
}
Fn11415(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:L= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=L&-129|i
d=o
c:m.G0=b+80
return d
d:d= -1
goto c
e:d=0
goto c
a:return 0
f:k=1
goto g
h:o= -1
goto i
j:Fn38023(m,c)
a=m.M
goto b
}
func Fn9478(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bB,bC,c5,c6,e5,c7,c8,c9,da,db,dc,dd,de,bD,bE,bF int64
var bG,bH,bI,bJ,bK,N,b,c,d,e,f,g,h,O,P,Q int64
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,e6,e7,bL,bM int64
var ba,bN,br,bO,bb,bP,df,bQ,aZ,bR,dg,bS,a0,bT,bc,bU int64
var e8,e9,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du int64
var dv,dw,dx,dy,dz,fa,dA,dB,dC,fb,fc,fd,fe,ff,fg,fh int64
var fi,fj,bV,bW,bX,bY,bZ,b0,b1,b2,ad,i,j,k,l,n int64
var o,p,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int64
var as,fk,fl,b3,b4,bd,b5,bs,b6,be,b7,dD,b8,a1,b9,dE int64
var ca,a2,cb,bf,cc,fm,fn,dF,dG,dH,dI,dJ,dK,dL,dM,dN int64
var dO,dP,dQ,dR,fo,dS,dT,dU,dV,dW,dX,dY,dZ,cd,ce,cf int64
var cg,ch,ci,cj,ck,at,q,r,s,t,u,v,w,au,av,aw int64
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,fp,fq,cl,cm int64
var bg,cn,bt,co,bh,cp,d0,cq,a3,cr,d1,cs,a4,ct,bi,cu int64
var fr,fs,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef int64
var eg,eh,ei,ej,ek,el,em,ft,fu,fv,fw,fx,fy,fz,fA,fB int64
var cv,cw,cx,cy,cz,cA,cB,cC,aJ,x,y,z,A,B,C,D int64
var aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,fC int64
var fD,cD,cE,bj,cF,bu,cG,bk,cH,en,cI,a5,cJ,eo,cK,a6 int64
var cL,bl,cM,fE,fF,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez int64
var bv,cN,eA,a7,eB,fG,E,eC,I,eD,cO,bm,eE,eF,bw,cP int32
var eG,eH,eI,a8,a9,eJ,cQ,eK,eL,fH,F,J,eM,cR,bn,eN int32
var eO,bx,cS,eP,eQ,cT,eR,cU,cV,fI,G,eS,K,eT,cW,bo int32
var eU,eV,by,cX,eW,eX,eY,cY,cZ,bp,c0,eZ,c1,fJ,H,L int32
var e0,c2,bq,e1,e2,bz,c3,e3,e4,bA,c4 int32
bB= *_i64(a,uint32(l2)+80)
if bB!=0{goto d
}
a8=l0
a9=l1
e:if 128<=uint32(a9){goto f
}
eY=a8
cY=a9
g:if cY==0{goto h
}
cZ=eY
bp=cY
a:c0=l2+88
eZ= *_i32(a,uint32(l2)+80)
if bp!=0{goto i
}
j:c1=bp+eZ
if uint32(c1)<128{c4=c1
goto b
}
fJ=m.G0
H=fJ-640
m.G0=H
el= *_i64(a,uint32(l2)+64)
em=el+base.I64_extend_i32_u(int32(128))
*_i64(a,uint32(l2)+64)=em
if uint64(em)<uint64(el){goto k
}
l:fu= *_i64(a,uint32(l2)+56)
fv= *_i64(a,uint32(l2)+48)
fw= *_i64(a,uint32(l2)+40)
fx= *_i64(a,uint32(l2)+32)
fy= *_i64(a,uint32(l2)+24)
fz= *_i64(a,uint32(l2)+16)
fA= *_i64(a,uint32(l2)+8)
fB= *_i64(a,uint32(l2))
L=c0
cv=fu
cw=fv
cx=fw
cy=fx
cz=fy
cA=fz
cB=fA
cC=fB
e0=16
m:aJ= *_i64(a,uint32(L))
x=56
y=65280
z=40
A=16711680
B=24
C=4278190080
D=8
*_i64(a,uint32(H))=aJ<<(uint(x)%64)|aJ&y<<(uint(z)%64)|(aJ&A<<(uint(B)%64)|aJ&C<<(uint(D)%64))|(int64(uint64(aJ)>>(uint(D)%64))&C|int64(uint64(aJ)>>(uint(B)%64))&A|(int64(uint64(aJ)>>(uint(z)%64))&y|int64(uint64(aJ)>>(uint(x)%64))))
aK= *_i64(a,uint32(L)+8)
*_i64(a,uint32(H)+8)=aK<<(uint(x)%64)|aK&y<<(uint(z)%64)|(aK&A<<(uint(B)%64)|aK&C<<(uint(D)%64))|(int64(uint64(aK)>>(uint(D)%64))&C|int64(uint64(aK)>>(uint(B)%64))&A|(int64(uint64(aK)>>(uint(z)%64))&y|int64(uint64(aK)>>(uint(x)%64))))
aL= *_i64(a,uint32(L)+16)
*_i64(a,uint32(H)+16)=aL<<(uint(x)%64)|aL&y<<(uint(z)%64)|(aL&A<<(uint(B)%64)|aL&C<<(uint(D)%64))|(int64(uint64(aL)>>(uint(D)%64))&C|int64(uint64(aL)>>(uint(B)%64))&A|(int64(uint64(aL)>>(uint(z)%64))&y|int64(uint64(aL)>>(uint(x)%64))))
aM= *_i64(a,uint32(L)+24)
*_i64(a,uint32(H)+24)=aM<<(uint(x)%64)|aM&y<<(uint(z)%64)|(aM&A<<(uint(B)%64)|aM&C<<(uint(D)%64))|(int64(uint64(aM)>>(uint(D)%64))&C|int64(uint64(aM)>>(uint(B)%64))&A|(int64(uint64(aM)>>(uint(z)%64))&y|int64(uint64(aM)>>(uint(x)%64))))
aN= *_i64(a,uint32(L)+32)
*_i64(a,uint32(H)+32)=aN<<(uint(x)%64)|aN&y<<(uint(z)%64)|(aN&A<<(uint(B)%64)|aN&C<<(uint(D)%64))|(int64(uint64(aN)>>(uint(D)%64))&C|int64(uint64(aN)>>(uint(B)%64))&A|(int64(uint64(aN)>>(uint(z)%64))&y|int64(uint64(aN)>>(uint(x)%64))))
aO= *_i64(a,uint32(L)+40)
*_i64(a,uint32(H)+40)=aO<<(uint(x)%64)|aO&y<<(uint(z)%64)|(aO&A<<(uint(B)%64)|aO&C<<(uint(D)%64))|(int64(uint64(aO)>>(uint(D)%64))&C|int64(uint64(aO)>>(uint(B)%64))&A|(int64(uint64(aO)>>(uint(z)%64))&y|int64(uint64(aO)>>(uint(x)%64))))
aP= *_i64(a,uint32(L)+48)
*_i64(a,uint32(H)+48)=aP<<(uint(x)%64)|aP&y<<(uint(z)%64)|(aP&A<<(uint(B)%64)|aP&C<<(uint(D)%64))|(int64(uint64(aP)>>(uint(D)%64))&C|int64(uint64(aP)>>(uint(B)%64))&A|(int64(uint64(aP)>>(uint(z)%64))&y|int64(uint64(aP)>>(uint(x)%64))))
aQ= *_i64(a,uint32(L)+56)
*_i64(a,uint32(H)+56)=aQ<<(uint(x)%64)|aQ&y<<(uint(z)%64)|(aQ&A<<(uint(B)%64)|aQ&C<<(uint(D)%64))|(int64(uint64(aQ)>>(uint(D)%64))&C|int64(uint64(aQ)>>(uint(B)%64))&A|(int64(uint64(aQ)>>(uint(z)%64))&y|int64(uint64(aQ)>>(uint(x)%64))))
aR= *_i64(a,uint32(L)+64)
*_i64(a,uint32(H)+64)=aR<<(uint(x)%64)|aR&y<<(uint(z)%64)|(aR&A<<(uint(B)%64)|aR&C<<(uint(D)%64))|(int64(uint64(aR)>>(uint(D)%64))&C|int64(uint64(aR)>>(uint(B)%64))&A|(int64(uint64(aR)>>(uint(z)%64))&y|int64(uint64(aR)>>(uint(x)%64))))
aS= *_i64(a,uint32(L)+72)
*_i64(a,uint32(H)+72)=aS<<(uint(x)%64)|aS&y<<(uint(z)%64)|(aS&A<<(uint(B)%64)|aS&C<<(uint(D)%64))|(int64(uint64(aS)>>(uint(D)%64))&C|int64(uint64(aS)>>(uint(B)%64))&A|(int64(uint64(aS)>>(uint(z)%64))&y|int64(uint64(aS)>>(uint(x)%64))))
aT= *_i64(a,uint32(L)+80)
*_i64(a,uint32(H)+80)=aT<<(uint(x)%64)|aT&y<<(uint(z)%64)|(aT&A<<(uint(B)%64)|aT&C<<(uint(D)%64))|(int64(uint64(aT)>>(uint(D)%64))&C|int64(uint64(aT)>>(uint(B)%64))&A|(int64(uint64(aT)>>(uint(z)%64))&y|int64(uint64(aT)>>(uint(x)%64))))
aU= *_i64(a,uint32(L)+88)
*_i64(a,uint32(H)+88)=aU<<(uint(x)%64)|aU&y<<(uint(z)%64)|(aU&A<<(uint(B)%64)|aU&C<<(uint(D)%64))|(int64(uint64(aU)>>(uint(D)%64))&C|int64(uint64(aU)>>(uint(B)%64))&A|(int64(uint64(aU)>>(uint(z)%64))&y|int64(uint64(aU)>>(uint(x)%64))))
aV= *_i64(a,uint32(L)+96)
*_i64(a,uint32(H)+96)=aV<<(uint(x)%64)|aV&y<<(uint(z)%64)|(aV&A<<(uint(B)%64)|aV&C<<(uint(D)%64))|(int64(uint64(aV)>>(uint(D)%64))&C|int64(uint64(aV)>>(uint(B)%64))&A|(int64(uint64(aV)>>(uint(z)%64))&y|int64(uint64(aV)>>(uint(x)%64))))
aW= *_i64(a,uint32(L)+104)
*_i64(a,uint32(H)+104)=aW<<(uint(x)%64)|aW&y<<(uint(z)%64)|(aW&A<<(uint(B)%64)|aW&C<<(uint(D)%64))|(int64(uint64(aW)>>(uint(D)%64))&C|int64(uint64(aW)>>(uint(B)%64))&A|(int64(uint64(aW)>>(uint(z)%64))&y|int64(uint64(aW)>>(uint(x)%64))))
aX= *_i64(a,uint32(L)+112)
*_i64(a,uint32(H)+112)=aX<<(uint(x)%64)|aX&y<<(uint(z)%64)|(aX&A<<(uint(B)%64)|aX&C<<(uint(D)%64))|(int64(uint64(aX)>>(uint(D)%64))&C|int64(uint64(aX)>>(uint(B)%64))&A|(int64(uint64(aX)>>(uint(z)%64))&y|int64(uint64(aX)>>(uint(x)%64))))
aY= *_i64(a,uint32(L)+120)
*_i64(a,uint32(H)+120)=aY<<(uint(x)%64)|aY&y<<(uint(z)%64)|(aY&A<<(uint(B)%64)|aY&C<<(uint(D)%64))|(int64(uint64(aY)>>(uint(D)%64))&C|int64(uint64(aY)>>(uint(B)%64))&A|(int64(uint64(aY)>>(uint(z)%64))&y|int64(uint64(aY)>>(uint(x)%64))))
c2=0
n:bq=H+c2
fC= *_i64(a,uint32(bq))
fD= *_i64(a,uint32(bq+72))
cD= *_i64(a,uint32(bq+112))
e1=8
cE= *_i64(a,uint32(bq+e1))
*_i64(a,uint32(bq+128))=fC+(fD+(base.I64_rotl(cD,int64(45))^base.I64_rotl(cD,int64(3))^int64(uint64(cD)>>6)))+(base.I64_rotl(cE,int64(63))^base.I64_rotl(cE,int64(56))^int64(uint64(cE)>>7))
e2=c2+e1
if e2!=512{c2=e2
goto n
}
c3=0
cF=cB
cG=cx
cH=cA
cI=cz
cJ=cy
cK=cv
cL=cC
cM=cw
bz=c3
bj=cF
bu=cG
bk=cH
en=cI
a5=cJ
eo=cK
a6=cL
bl=cM
o:fE= *_i64(a,uint32(bz+H))
fF= *_i64(a,uint32(bz)+uint32(_consts[48]))
ep=fE+(fF+(eo+(bl^(bl^bu)&a5)+(base.I64_rotl(a5,int64(50))^base.I64_rotl(a5,int64(46))^base.I64_rotl(a5,int64(23)))))
eq=ep+(base.I64_rotl(a6,int64(36))^base.I64_rotl(a6,int64(30))^base.I64_rotl(a6,int64(25))+(a6&(bj^bk)^bj&bk))
er=ep+en
e3=bz+8
if e3!=640{c3=e3
cF=a6
cG=a5
cH=bj
cI=bk
cJ=er
cK=bl
cL=eq
cM=bu
bz=c3
bj=cF
bu=cG
bk=cH
en=cI
a5=cJ
eo=cK
a6=cL
bl=cM
goto o
}
es=cv+bl
et=cw+bu
eu=a5+cx
ev=er+cy
ew=bk+cz
ex=bj+cA
ey=a6+cB
ez=cC+eq
e4=e0-16
if e4!=0{L=L+128
cv=es
cw=et
cx=eu
cy=ev
cz=ew
cA=ex
cB=ey
cC=ez
e0=e4
goto m
}
*_i64(a,uint32(l2)+56)=es
*_i64(a,uint32(l2)+48)=et
*_i64(a,uint32(l2)+40)=eu
*_i64(a,uint32(l2)+32)=ev
*_i64(a,uint32(l2)+24)=ew
*_i64(a,uint32(l2)+16)=ex
*_i64(a,uint32(l2)+8)=ey
*_i64(a,uint32(l2))=ez
m.G0=H+640
bA=c1-128
if bA==0{c4=bA
goto b
}
base.MemoryCopy(m,c0,l2+216,bA)
c4=bA
b: *_i64(a,uint32(l2)+80)=base.I64_extend_i32_u(c4)
h:return
d:bv=l2+88
cN=base.I32_wrap_i64(bB)
eA=256-cN
if uint32(eA)<uint32(l1){goto p
}
a7=l1
q:if a7!=0{goto r
}
s:bC=bB+base.I64_extend_i32_u(a7)
*_i64(a,uint32(l2)+80)=bC
if uint64(bC)<129{goto c
}
eB=base.I32_wrap_i64(bC)& -128
fG=m.G0
E=fG-640
m.G0=E
c5= *_i64(a,uint32(l2)+64)
c6=c5+base.I64_extend_i32_u(eB)
*_i64(a,uint32(l2)+64)=c6
eC=int32(uint32(eB)>>3)
if uint64(c6)<uint64(c5){goto t
}
u:c7= *_i64(a,uint32(l2)+56)
c8= *_i64(a,uint32(l2)+48)
c9= *_i64(a,uint32(l2)+40)
da= *_i64(a,uint32(l2)+32)
db= *_i64(a,uint32(l2)+24)
dc= *_i64(a,uint32(l2)+16)
dd= *_i64(a,uint32(l2)+8)
de= *_i64(a,uint32(l2))
if eC!=0{goto v
}
ds=c7
dt=c8
du=c9
dv=da
dw=db
dx=dc
dy=dd
dz=de
w: *_i64(a,uint32(l2)+56)=ds
*_i64(a,uint32(l2)+48)=dt
*_i64(a,uint32(l2)+40)=du
*_i64(a,uint32(l2)+32)=dv
*_i64(a,uint32(l2)+24)=dw
*_i64(a,uint32(l2)+16)=dx
*_i64(a,uint32(l2)+8)=dy
*_i64(a,uint32(l2))=dz
m.G0=E+640
fa= *_i64(a,uint32(l2)+80)
dA=fa&127
*_i64(a,uint32(l2)+80)=dA
eI=base.I32_wrap_i64(dA)
if eI==0{goto c
}
base.MemoryCopy(m,bv,bv+(a7+cN)&-128,eI)
c:a8=l0+a7
a9=l1-a7
goto e
p:a7=eA
goto q
r:base.MemoryCopy(m,bv+cN,l0,a7)
goto s
t:e5= *_i64(a,uint32(l2)+72)
*_i64(a,uint32(l2)+72)=e5+1
goto u
v:I=bv
bD=c7
bE=c8
bF=c9
bG=da
bH=db
bI=dc
bJ=dd
bK=de
eD=eC
x:N= *_i64(a,uint32(I))
b=56
c=65280
d=40
e=16711680
f=24
g=4278190080
h=8
*_i64(a,uint32(E))=N<<(uint(b)%64)|N&c<<(uint(d)%64)|(N&e<<(uint(f)%64)|N&g<<(uint(h)%64))|(int64(uint64(N)>>(uint(h)%64))&g|int64(uint64(N)>>(uint(f)%64))&e|(int64(uint64(N)>>(uint(d)%64))&c|int64(uint64(N)>>(uint(b)%64))))
O= *_i64(a,uint32(I)+8)
*_i64(a,uint32(E)+8)=O<<(uint(b)%64)|O&c<<(uint(d)%64)|(O&e<<(uint(f)%64)|O&g<<(uint(h)%64))|(int64(uint64(O)>>(uint(h)%64))&g|int64(uint64(O)>>(uint(f)%64))&e|(int64(uint64(O)>>(uint(d)%64))&c|int64(uint64(O)>>(uint(b)%64))))
P= *_i64(a,uint32(I)+16)
*_i64(a,uint32(E)+16)=P<<(uint(b)%64)|P&c<<(uint(d)%64)|(P&e<<(uint(f)%64)|P&g<<(uint(h)%64))|(int64(uint64(P)>>(uint(h)%64))&g|int64(uint64(P)>>(uint(f)%64))&e|(int64(uint64(P)>>(uint(d)%64))&c|int64(uint64(P)>>(uint(b)%64))))
Q= *_i64(a,uint32(I)+24)
*_i64(a,uint32(E)+24)=Q<<(uint(b)%64)|Q&c<<(uint(d)%64)|(Q&e<<(uint(f)%64)|Q&g<<(uint(h)%64))|(int64(uint64(Q)>>(uint(h)%64))&g|int64(uint64(Q)>>(uint(f)%64))&e|(int64(uint64(Q)>>(uint(d)%64))&c|int64(uint64(Q)>>(uint(b)%64))))
R= *_i64(a,uint32(I)+32)
*_i64(a,uint32(E)+32)=R<<(uint(b)%64)|R&c<<(uint(d)%64)|(R&e<<(uint(f)%64)|R&g<<(uint(h)%64))|(int64(uint64(R)>>(uint(h)%64))&g|int64(uint64(R)>>(uint(f)%64))&e|(int64(uint64(R)>>(uint(d)%64))&c|int64(uint64(R)>>(uint(b)%64))))
S= *_i64(a,uint32(I)+40)
*_i64(a,uint32(E)+40)=S<<(uint(b)%64)|S&c<<(uint(d)%64)|(S&e<<(uint(f)%64)|S&g<<(uint(h)%64))|(int64(uint64(S)>>(uint(h)%64))&g|int64(uint64(S)>>(uint(f)%64))&e|(int64(uint64(S)>>(uint(d)%64))&c|int64(uint64(S)>>(uint(b)%64))))
T= *_i64(a,uint32(I)+48)
*_i64(a,uint32(E)+48)=T<<(uint(b)%64)|T&c<<(uint(d)%64)|(T&e<<(uint(f)%64)|T&g<<(uint(h)%64))|(int64(uint64(T)>>(uint(h)%64))&g|int64(uint64(T)>>(uint(f)%64))&e|(int64(uint64(T)>>(uint(d)%64))&c|int64(uint64(T)>>(uint(b)%64))))
U= *_i64(a,uint32(I)+56)
*_i64(a,uint32(E)+56)=U<<(uint(b)%64)|U&c<<(uint(d)%64)|(U&e<<(uint(f)%64)|U&g<<(uint(h)%64))|(int64(uint64(U)>>(uint(h)%64))&g|int64(uint64(U)>>(uint(f)%64))&e|(int64(uint64(U)>>(uint(d)%64))&c|int64(uint64(U)>>(uint(b)%64))))
V= *_i64(a,uint32(I)+64)
*_i64(a,uint32(E)+64)=V<<(uint(b)%64)|V&c<<(uint(d)%64)|(V&e<<(uint(f)%64)|V&g<<(uint(h)%64))|(int64(uint64(V)>>(uint(h)%64))&g|int64(uint64(V)>>(uint(f)%64))&e|(int64(uint64(V)>>(uint(d)%64))&c|int64(uint64(V)>>(uint(b)%64))))
W= *_i64(a,uint32(I)+72)
*_i64(a,uint32(E)+72)=W<<(uint(b)%64)|W&c<<(uint(d)%64)|(W&e<<(uint(f)%64)|W&g<<(uint(h)%64))|(int64(uint64(W)>>(uint(h)%64))&g|int64(uint64(W)>>(uint(f)%64))&e|(int64(uint64(W)>>(uint(d)%64))&c|int64(uint64(W)>>(uint(b)%64))))
X= *_i64(a,uint32(I)+80)
*_i64(a,uint32(E)+80)=X<<(uint(b)%64)|X&c<<(uint(d)%64)|(X&e<<(uint(f)%64)|X&g<<(uint(h)%64))|(int64(uint64(X)>>(uint(h)%64))&g|int64(uint64(X)>>(uint(f)%64))&e|(int64(uint64(X)>>(uint(d)%64))&c|int64(uint64(X)>>(uint(b)%64))))
Y= *_i64(a,uint32(I)+88)
*_i64(a,uint32(E)+88)=Y<<(uint(b)%64)|Y&c<<(uint(d)%64)|(Y&e<<(uint(f)%64)|Y&g<<(uint(h)%64))|(int64(uint64(Y)>>(uint(h)%64))&g|int64(uint64(Y)>>(uint(f)%64))&e|(int64(uint64(Y)>>(uint(d)%64))&c|int64(uint64(Y)>>(uint(b)%64))))
Z= *_i64(a,uint32(I)+96)
*_i64(a,uint32(E)+96)=Z<<(uint(b)%64)|Z&c<<(uint(d)%64)|(Z&e<<(uint(f)%64)|Z&g<<(uint(h)%64))|(int64(uint64(Z)>>(uint(h)%64))&g|int64(uint64(Z)>>(uint(f)%64))&e|(int64(uint64(Z)>>(uint(d)%64))&c|int64(uint64(Z)>>(uint(b)%64))))
aa= *_i64(a,uint32(I)+104)
*_i64(a,uint32(E)+104)=aa<<(uint(b)%64)|aa&c<<(uint(d)%64)|(aa&e<<(uint(f)%64)|aa&g<<(uint(h)%64))|(int64(uint64(aa)>>(uint(h)%64))&g|int64(uint64(aa)>>(uint(f)%64))&e|(int64(uint64(aa)>>(uint(d)%64))&c|int64(uint64(aa)>>(uint(b)%64))))
ab= *_i64(a,uint32(I)+112)
*_i64(a,uint32(E)+112)=ab<<(uint(b)%64)|ab&c<<(uint(d)%64)|(ab&e<<(uint(f)%64)|ab&g<<(uint(h)%64))|(int64(uint64(ab)>>(uint(h)%64))&g|int64(uint64(ab)>>(uint(f)%64))&e|(int64(uint64(ab)>>(uint(d)%64))&c|int64(uint64(ab)>>(uint(b)%64))))
ac= *_i64(a,uint32(I)+120)
*_i64(a,uint32(E)+120)=ac<<(uint(b)%64)|ac&c<<(uint(d)%64)|(ac&e<<(uint(f)%64)|ac&g<<(uint(h)%64))|(int64(uint64(ac)>>(uint(h)%64))&g|int64(uint64(ac)>>(uint(f)%64))&e|(int64(uint64(ac)>>(uint(d)%64))&c|int64(uint64(ac)>>(uint(b)%64))))
cO=0
y:bm=E+cO
e6= *_i64(a,uint32(bm))
e7= *_i64(a,uint32(bm+72))
bL= *_i64(a,uint32(bm+112))
eE=8
bM= *_i64(a,uint32(bm+eE))
*_i64(a,uint32(bm+128))=e6+(e7+(base.I64_rotl(bL,int64(45))^base.I64_rotl(bL,int64(3))^int64(uint64(bL)>>6)))+(base.I64_rotl(bM,int64(63))^base.I64_rotl(bM,int64(56))^int64(uint64(bM)>>7))
eF=cO+eE
if eF!=512{cO=eF
goto y
}
cP=0
bN=bJ
bO=bF
bP=bI
bQ=bH
bR=bG
bS=bD
bT=bK
bU=bE
bw=cP
ba=bN
br=bO
bb=bP
df=bQ
aZ=bR
dg=bS
a0=bT
bc=bU
z:e8= *_i64(a,uint32(bw+E))
e9= *_i64(a,uint32(bw)+uint32(_consts[48]))
dh=e8+(e9+(dg+(bc^(bc^br)&aZ)+(base.I64_rotl(aZ,int64(50))^base.I64_rotl(aZ,int64(46))^base.I64_rotl(aZ,int64(23)))))
di=dh+(base.I64_rotl(a0,int64(36))^base.I64_rotl(a0,int64(30))^base.I64_rotl(a0,int64(25))+(a0&(ba^bb)^ba&bb))
dj=dh+df
eG=bw+8
if eG!=640{cP=eG
bN=a0
bO=aZ
bP=ba
bQ=bb
bR=dj
bS=bc
bT=di
bU=br
bw=cP
ba=bN
br=bO
bb=bP
df=bQ
aZ=bR
dg=bS
a0=bT
bc=bU
goto z
}
dk=bD+bc
dl=bE+br
dm=aZ+bF
dn=dj+bG
do=bb+bH
dp=ba+bI
dq=a0+bJ
dr=bK+di
eH=eD-16
if eH!=0{I=I+128
bD=dk
bE=dl
bF=dm
bG=dn
bH=do
bI=dp
bJ=dq
bK=dr
eD=eH
goto x
}
ds=dk
dt=dl
du=dm
dv=dn
dw=do
dx=dp
dy=dq
dz=dr
goto w
f:if a8&7!=0{goto A
}
cV=a9& -128
fI=m.G0
G=fI-640
m.G0=G
dQ= *_i64(a,uint32(l2)+64)
dR=dQ+base.I64_extend_i32_u(cV)
*_i64(a,uint32(l2)+64)=dR
eS=int32(uint32(cV)>>3)
if uint64(dR)<uint64(dQ){goto B
}
C:dS= *_i64(a,uint32(l2)+56)
dT= *_i64(a,uint32(l2)+48)
dU= *_i64(a,uint32(l2)+40)
dV= *_i64(a,uint32(l2)+32)
dW= *_i64(a,uint32(l2)+24)
dX= *_i64(a,uint32(l2)+16)
dY= *_i64(a,uint32(l2)+8)
dZ= *_i64(a,uint32(l2))
if eS!=0{goto D
}
ed=dS
ee=dT
ef=dU
eg=dV
eh=dW
ei=dX
ej=dY
ek=dZ
E: *_i64(a,uint32(l2)+56)=ed
*_i64(a,uint32(l2)+48)=ee
*_i64(a,uint32(l2)+40)=ef
*_i64(a,uint32(l2)+32)=eg
*_i64(a,uint32(l2)+24)=eh
*_i64(a,uint32(l2)+16)=ei
*_i64(a,uint32(l2)+8)=ej
*_i64(a,uint32(l2))=ek
m.G0=G+640
eY=a8+cV
cY=a9&127
goto g
A:if a9==128{goto F
}
eJ=l2+88
cQ=a8
eK=a9
G:eL=128
base.MemoryCopy(m,eJ,cQ,eL)
fH=m.G0
F=fH-640
m.G0=F
dB= *_i64(a,uint32(l2)+64)
dC=dB+base.I64_extend_i32_u(eL)
*_i64(a,uint32(l2)+64)=dC
if uint64(dC)<uint64(dB){goto H
}
I:fc= *_i64(a,uint32(l2)+56)
fd= *_i64(a,uint32(l2)+48)
fe= *_i64(a,uint32(l2)+40)
ff= *_i64(a,uint32(l2)+32)
fg= *_i64(a,uint32(l2)+24)
fh= *_i64(a,uint32(l2)+16)
fi= *_i64(a,uint32(l2)+8)
fj= *_i64(a,uint32(l2))
J=eJ
bV=fc
bW=fd
bX=fe
bY=ff
bZ=fg
b0=fh
b1=fi
b2=fj
eM=16
J:ad= *_i64(a,uint32(J))
i=56
j=65280
k=40
l=16711680
n=24
o=4278190080
p=8
*_i64(a,uint32(F))=ad<<(uint(i)%64)|ad&j<<(uint(k)%64)|(ad&l<<(uint(n)%64)|ad&o<<(uint(p)%64))|(int64(uint64(ad)>>(uint(p)%64))&o|int64(uint64(ad)>>(uint(n)%64))&l|(int64(uint64(ad)>>(uint(k)%64))&j|int64(uint64(ad)>>(uint(i)%64))))
ae= *_i64(a,uint32(J)+8)
*_i64(a,uint32(F)+8)=ae<<(uint(i)%64)|ae&j<<(uint(k)%64)|(ae&l<<(uint(n)%64)|ae&o<<(uint(p)%64))|(int64(uint64(ae)>>(uint(p)%64))&o|int64(uint64(ae)>>(uint(n)%64))&l|(int64(uint64(ae)>>(uint(k)%64))&j|int64(uint64(ae)>>(uint(i)%64))))
af= *_i64(a,uint32(J)+16)
*_i64(a,uint32(F)+16)=af<<(uint(i)%64)|af&j<<(uint(k)%64)|(af&l<<(uint(n)%64)|af&o<<(uint(p)%64))|(int64(uint64(af)>>(uint(p)%64))&o|int64(uint64(af)>>(uint(n)%64))&l|(int64(uint64(af)>>(uint(k)%64))&j|int64(uint64(af)>>(uint(i)%64))))
ag= *_i64(a,uint32(J)+24)
*_i64(a,uint32(F)+24)=ag<<(uint(i)%64)|ag&j<<(uint(k)%64)|(ag&l<<(uint(n)%64)|ag&o<<(uint(p)%64))|(int64(uint64(ag)>>(uint(p)%64))&o|int64(uint64(ag)>>(uint(n)%64))&l|(int64(uint64(ag)>>(uint(k)%64))&j|int64(uint64(ag)>>(uint(i)%64))))
ah= *_i64(a,uint32(J)+32)
*_i64(a,uint32(F)+32)=ah<<(uint(i)%64)|ah&j<<(uint(k)%64)|(ah&l<<(uint(n)%64)|ah&o<<(uint(p)%64))|(int64(uint64(ah)>>(uint(p)%64))&o|int64(uint64(ah)>>(uint(n)%64))&l|(int64(uint64(ah)>>(uint(k)%64))&j|int64(uint64(ah)>>(uint(i)%64))))
ai= *_i64(a,uint32(J)+40)
*_i64(a,uint32(F)+40)=ai<<(uint(i)%64)|ai&j<<(uint(k)%64)|(ai&l<<(uint(n)%64)|ai&o<<(uint(p)%64))|(int64(uint64(ai)>>(uint(p)%64))&o|int64(uint64(ai)>>(uint(n)%64))&l|(int64(uint64(ai)>>(uint(k)%64))&j|int64(uint64(ai)>>(uint(i)%64))))
aj= *_i64(a,uint32(J)+48)
*_i64(a,uint32(F)+48)=aj<<(uint(i)%64)|aj&j<<(uint(k)%64)|(aj&l<<(uint(n)%64)|aj&o<<(uint(p)%64))|(int64(uint64(aj)>>(uint(p)%64))&o|int64(uint64(aj)>>(uint(n)%64))&l|(int64(uint64(aj)>>(uint(k)%64))&j|int64(uint64(aj)>>(uint(i)%64))))
ak= *_i64(a,uint32(J)+56)
*_i64(a,uint32(F)+56)=ak<<(uint(i)%64)|ak&j<<(uint(k)%64)|(ak&l<<(uint(n)%64)|ak&o<<(uint(p)%64))|(int64(uint64(ak)>>(uint(p)%64))&o|int64(uint64(ak)>>(uint(n)%64))&l|(int64(uint64(ak)>>(uint(k)%64))&j|int64(uint64(ak)>>(uint(i)%64))))
al= *_i64(a,uint32(J)+64)
*_i64(a,uint32(F)+64)=al<<(uint(i)%64)|al&j<<(uint(k)%64)|(al&l<<(uint(n)%64)|al&o<<(uint(p)%64))|(int64(uint64(al)>>(uint(p)%64))&o|int64(uint64(al)>>(uint(n)%64))&l|(int64(uint64(al)>>(uint(k)%64))&j|int64(uint64(al)>>(uint(i)%64))))
am= *_i64(a,uint32(J)+72)
*_i64(a,uint32(F)+72)=am<<(uint(i)%64)|am&j<<(uint(k)%64)|(am&l<<(uint(n)%64)|am&o<<(uint(p)%64))|(int64(uint64(am)>>(uint(p)%64))&o|int64(uint64(am)>>(uint(n)%64))&l|(int64(uint64(am)>>(uint(k)%64))&j|int64(uint64(am)>>(uint(i)%64))))
an= *_i64(a,uint32(J)+80)
*_i64(a,uint32(F)+80)=an<<(uint(i)%64)|an&j<<(uint(k)%64)|(an&l<<(uint(n)%64)|an&o<<(uint(p)%64))|(int64(uint64(an)>>(uint(p)%64))&o|int64(uint64(an)>>(uint(n)%64))&l|(int64(uint64(an)>>(uint(k)%64))&j|int64(uint64(an)>>(uint(i)%64))))
ao= *_i64(a,uint32(J)+88)
*_i64(a,uint32(F)+88)=ao<<(uint(i)%64)|ao&j<<(uint(k)%64)|(ao&l<<(uint(n)%64)|ao&o<<(uint(p)%64))|(int64(uint64(ao)>>(uint(p)%64))&o|int64(uint64(ao)>>(uint(n)%64))&l|(int64(uint64(ao)>>(uint(k)%64))&j|int64(uint64(ao)>>(uint(i)%64))))
ap= *_i64(a,uint32(J)+96)
*_i64(a,uint32(F)+96)=ap<<(uint(i)%64)|ap&j<<(uint(k)%64)|(ap&l<<(uint(n)%64)|ap&o<<(uint(p)%64))|(int64(uint64(ap)>>(uint(p)%64))&o|int64(uint64(ap)>>(uint(n)%64))&l|(int64(uint64(ap)>>(uint(k)%64))&j|int64(uint64(ap)>>(uint(i)%64))))
aq= *_i64(a,uint32(J)+104)
*_i64(a,uint32(F)+104)=aq<<(uint(i)%64)|aq&j<<(uint(k)%64)|(aq&l<<(uint(n)%64)|aq&o<<(uint(p)%64))|(int64(uint64(aq)>>(uint(p)%64))&o|int64(uint64(aq)>>(uint(n)%64))&l|(int64(uint64(aq)>>(uint(k)%64))&j|int64(uint64(aq)>>(uint(i)%64))))
ar= *_i64(a,uint32(J)+112)
*_i64(a,uint32(F)+112)=ar<<(uint(i)%64)|ar&j<<(uint(k)%64)|(ar&l<<(uint(n)%64)|ar&o<<(uint(p)%64))|(int64(uint64(ar)>>(uint(p)%64))&o|int64(uint64(ar)>>(uint(n)%64))&l|(int64(uint64(ar)>>(uint(k)%64))&j|int64(uint64(ar)>>(uint(i)%64))))
as= *_i64(a,uint32(J)+120)
*_i64(a,uint32(F)+120)=as<<(uint(i)%64)|as&j<<(uint(k)%64)|(as&l<<(uint(n)%64)|as&o<<(uint(p)%64))|(int64(uint64(as)>>(uint(p)%64))&o|int64(uint64(as)>>(uint(n)%64))&l|(int64(uint64(as)>>(uint(k)%64))&j|int64(uint64(as)>>(uint(i)%64))))
cR=0
K:bn=F+cR
fk= *_i64(a,uint32(bn))
fl= *_i64(a,uint32(bn+72))
b3= *_i64(a,uint32(bn+112))
eN=8
b4= *_i64(a,uint32(bn+eN))
*_i64(a,uint32(bn+128))=fk+(fl+(base.I64_rotl(b3,int64(45))^base.I64_rotl(b3,int64(3))^int64(uint64(b3)>>6)))+(base.I64_rotl(b4,int64(63))^base.I64_rotl(b4,int64(56))^int64(uint64(b4)>>7))
eO=cR+eN
if eO!=512{cR=eO
goto K
}
cS=0
b5=b1
b6=bX
b7=b0
b8=bZ
b9=bY
ca=bV
cb=b2
cc=bW
bx=cS
bd=b5
bs=b6
be=b7
dD=b8
a1=b9
dE=ca
a2=cb
bf=cc
L:fm= *_i64(a,uint32(bx+F))
fn= *_i64(a,uint32(bx)+uint32(_consts[48]))
dF=fm+(fn+(dE+(bf^(bf^bs)&a1)+(base.I64_rotl(a1,int64(50))^base.I64_rotl(a1,int64(46))^base.I64_rotl(a1,int64(23)))))
dG=dF+(base.I64_rotl(a2,int64(36))^base.I64_rotl(a2,int64(30))^base.I64_rotl(a2,int64(25))+(a2&(bd^be)^bd&be))
dH=dF+dD
eP=bx+8
if eP!=640{cS=eP
b5=a2
b6=a1
b7=bd
b8=be
b9=dH
ca=bf
cb=dG
cc=bs
bx=cS
bd=b5
bs=b6
be=b7
dD=b8
a1=b9
dE=ca
a2=cb
bf=cc
goto L
}
dI=bV+bf
dJ=bW+bs
dK=a1+bX
dL=dH+bY
dM=be+bZ
dN=bd+b0
dO=a2+b1
dP=b2+dG
eQ=eM-16
if eQ!=0{J=J+128
bV=dI
bW=dJ
bX=dK
bY=dL
bZ=dM
b0=dN
b1=dO
b2=dP
eM=eQ
goto J
}
*_i64(a,uint32(l2)+56)=dI
*_i64(a,uint32(l2)+48)=dJ
*_i64(a,uint32(l2)+40)=dK
*_i64(a,uint32(l2)+32)=dL
*_i64(a,uint32(l2)+24)=dM
*_i64(a,uint32(l2)+16)=dN
*_i64(a,uint32(l2)+8)=dO
*_i64(a,uint32(l2))=dP
m.G0=F+640
cT=128
eR=cQ+cT
cU=eK-cT
if uint32(cT)<uint32(cU){cQ=eR
eK=cU
goto G
}
cZ=eR
bp=cU
goto a
F:cZ=a8
bp=128
goto a
H:fb= *_i64(a,uint32(l2)+72)
*_i64(a,uint32(l2)+72)=fb+1
goto I
B:fo= *_i64(a,uint32(l2)+72)
*_i64(a,uint32(l2)+72)=fo+1
goto C
D:K=a8
cd=dS
ce=dT
cf=dU
cg=dV
ch=dW
ci=dX
cj=dY
ck=dZ
eT=eS
M:at= *_i64(a,uint32(K))
q=56
r=65280
s=40
t=16711680
u=24
v=4278190080
w=8
*_i64(a,uint32(G))=at<<(uint(q)%64)|at&r<<(uint(s)%64)|(at&t<<(uint(u)%64)|at&v<<(uint(w)%64))|(int64(uint64(at)>>(uint(w)%64))&v|int64(uint64(at)>>(uint(u)%64))&t|(int64(uint64(at)>>(uint(s)%64))&r|int64(uint64(at)>>(uint(q)%64))))
au= *_i64(a,uint32(K)+8)
*_i64(a,uint32(G)+8)=au<<(uint(q)%64)|au&r<<(uint(s)%64)|(au&t<<(uint(u)%64)|au&v<<(uint(w)%64))|(int64(uint64(au)>>(uint(w)%64))&v|int64(uint64(au)>>(uint(u)%64))&t|(int64(uint64(au)>>(uint(s)%64))&r|int64(uint64(au)>>(uint(q)%64))))
av= *_i64(a,uint32(K)+16)
*_i64(a,uint32(G)+16)=av<<(uint(q)%64)|av&r<<(uint(s)%64)|(av&t<<(uint(u)%64)|av&v<<(uint(w)%64))|(int64(uint64(av)>>(uint(w)%64))&v|int64(uint64(av)>>(uint(u)%64))&t|(int64(uint64(av)>>(uint(s)%64))&r|int64(uint64(av)>>(uint(q)%64))))
aw= *_i64(a,uint32(K)+24)
*_i64(a,uint32(G)+24)=aw<<(uint(q)%64)|aw&r<<(uint(s)%64)|(aw&t<<(uint(u)%64)|aw&v<<(uint(w)%64))|(int64(uint64(aw)>>(uint(w)%64))&v|int64(uint64(aw)>>(uint(u)%64))&t|(int64(uint64(aw)>>(uint(s)%64))&r|int64(uint64(aw)>>(uint(q)%64))))
ax= *_i64(a,uint32(K)+32)
*_i64(a,uint32(G)+32)=ax<<(uint(q)%64)|ax&r<<(uint(s)%64)|(ax&t<<(uint(u)%64)|ax&v<<(uint(w)%64))|(int64(uint64(ax)>>(uint(w)%64))&v|int64(uint64(ax)>>(uint(u)%64))&t|(int64(uint64(ax)>>(uint(s)%64))&r|int64(uint64(ax)>>(uint(q)%64))))
ay= *_i64(a,uint32(K)+40)
*_i64(a,uint32(G)+40)=ay<<(uint(q)%64)|ay&r<<(uint(s)%64)|(ay&t<<(uint(u)%64)|ay&v<<(uint(w)%64))|(int64(uint64(ay)>>(uint(w)%64))&v|int64(uint64(ay)>>(uint(u)%64))&t|(int64(uint64(ay)>>(uint(s)%64))&r|int64(uint64(ay)>>(uint(q)%64))))
az= *_i64(a,uint32(K)+48)
*_i64(a,uint32(G)+48)=az<<(uint(q)%64)|az&r<<(uint(s)%64)|(az&t<<(uint(u)%64)|az&v<<(uint(w)%64))|(int64(uint64(az)>>(uint(w)%64))&v|int64(uint64(az)>>(uint(u)%64))&t|(int64(uint64(az)>>(uint(s)%64))&r|int64(uint64(az)>>(uint(q)%64))))
aA= *_i64(a,uint32(K)+56)
*_i64(a,uint32(G)+56)=aA<<(uint(q)%64)|aA&r<<(uint(s)%64)|(aA&t<<(uint(u)%64)|aA&v<<(uint(w)%64))|(int64(uint64(aA)>>(uint(w)%64))&v|int64(uint64(aA)>>(uint(u)%64))&t|(int64(uint64(aA)>>(uint(s)%64))&r|int64(uint64(aA)>>(uint(q)%64))))
aB= *_i64(a,uint32(K)+64)
*_i64(a,uint32(G)+64)=aB<<(uint(q)%64)|aB&r<<(uint(s)%64)|(aB&t<<(uint(u)%64)|aB&v<<(uint(w)%64))|(int64(uint64(aB)>>(uint(w)%64))&v|int64(uint64(aB)>>(uint(u)%64))&t|(int64(uint64(aB)>>(uint(s)%64))&r|int64(uint64(aB)>>(uint(q)%64))))
aC= *_i64(a,uint32(K)+72)
*_i64(a,uint32(G)+72)=aC<<(uint(q)%64)|aC&r<<(uint(s)%64)|(aC&t<<(uint(u)%64)|aC&v<<(uint(w)%64))|(int64(uint64(aC)>>(uint(w)%64))&v|int64(uint64(aC)>>(uint(u)%64))&t|(int64(uint64(aC)>>(uint(s)%64))&r|int64(uint64(aC)>>(uint(q)%64))))
aD= *_i64(a,uint32(K)+80)
*_i64(a,uint32(G)+80)=aD<<(uint(q)%64)|aD&r<<(uint(s)%64)|(aD&t<<(uint(u)%64)|aD&v<<(uint(w)%64))|(int64(uint64(aD)>>(uint(w)%64))&v|int64(uint64(aD)>>(uint(u)%64))&t|(int64(uint64(aD)>>(uint(s)%64))&r|int64(uint64(aD)>>(uint(q)%64))))
aE= *_i64(a,uint32(K)+88)
*_i64(a,uint32(G)+88)=aE<<(uint(q)%64)|aE&r<<(uint(s)%64)|(aE&t<<(uint(u)%64)|aE&v<<(uint(w)%64))|(int64(uint64(aE)>>(uint(w)%64))&v|int64(uint64(aE)>>(uint(u)%64))&t|(int64(uint64(aE)>>(uint(s)%64))&r|int64(uint64(aE)>>(uint(q)%64))))
aF= *_i64(a,uint32(K)+96)
*_i64(a,uint32(G)+96)=aF<<(uint(q)%64)|aF&r<<(uint(s)%64)|(aF&t<<(uint(u)%64)|aF&v<<(uint(w)%64))|(int64(uint64(aF)>>(uint(w)%64))&v|int64(uint64(aF)>>(uint(u)%64))&t|(int64(uint64(aF)>>(uint(s)%64))&r|int64(uint64(aF)>>(uint(q)%64))))
aG= *_i64(a,uint32(K)+104)
*_i64(a,uint32(G)+104)=aG<<(uint(q)%64)|aG&r<<(uint(s)%64)|(aG&t<<(uint(u)%64)|aG&v<<(uint(w)%64))|(int64(uint64(aG)>>(uint(w)%64))&v|int64(uint64(aG)>>(uint(u)%64))&t|(int64(uint64(aG)>>(uint(s)%64))&r|int64(uint64(aG)>>(uint(q)%64))))
aH= *_i64(a,uint32(K)+112)
*_i64(a,uint32(G)+112)=aH<<(uint(q)%64)|aH&r<<(uint(s)%64)|(aH&t<<(uint(u)%64)|aH&v<<(uint(w)%64))|(int64(uint64(aH)>>(uint(w)%64))&v|int64(uint64(aH)>>(uint(u)%64))&t|(int64(uint64(aH)>>(uint(s)%64))&r|int64(uint64(aH)>>(uint(q)%64))))
aI= *_i64(a,uint32(K)+120)
*_i64(a,uint32(G)+120)=aI<<(uint(q)%64)|aI&r<<(uint(s)%64)|(aI&t<<(uint(u)%64)|aI&v<<(uint(w)%64))|(int64(uint64(aI)>>(uint(w)%64))&v|int64(uint64(aI)>>(uint(u)%64))&t|(int64(uint64(aI)>>(uint(s)%64))&r|int64(uint64(aI)>>(uint(q)%64))))
cW=0
N:bo=G+cW
fp= *_i64(a,uint32(bo))
fq= *_i64(a,uint32(bo+72))
cl= *_i64(a,uint32(bo+112))
eU=8
cm= *_i64(a,uint32(bo+eU))
*_i64(a,uint32(bo+128))=fp+(fq+(base.I64_rotl(cl,int64(45))^base.I64_rotl(cl,int64(3))^int64(uint64(cl)>>6)))+(base.I64_rotl(cm,int64(63))^base.I64_rotl(cm,int64(56))^int64(uint64(cm)>>7))
eV=cW+eU
if eV!=512{cW=eV
goto N
}
cX=0
cn=cj
co=cf
cp=ci
cq=ch
cr=cg
cs=cd
ct=ck
cu=ce
by=cX
bg=cn
bt=co
bh=cp
d0=cq
a3=cr
d1=cs
a4=ct
bi=cu
O:fr= *_i64(a,uint32(by+G))
fs= *_i64(a,uint32(by)+uint32(_consts[48]))
d2=fr+(fs+(d1+(bi^(bi^bt)&a3)+(base.I64_rotl(a3,int64(50))^base.I64_rotl(a3,int64(46))^base.I64_rotl(a3,int64(23)))))
d3=d2+(base.I64_rotl(a4,int64(36))^base.I64_rotl(a4,int64(30))^base.I64_rotl(a4,int64(25))+(a4&(bg^bh)^bg&bh))
d4=d2+d0
eW=by+8
if eW!=640{cX=eW
cn=a4
co=a3
cp=bg
cq=bh
cr=d4
cs=bi
ct=d3
cu=bt
by=cX
bg=cn
bt=co
bh=cp
d0=cq
a3=cr
d1=cs
a4=ct
bi=cu
goto O
}
d5=cd+bi
d6=ce+bt
d7=a3+cf
d8=d4+cg
d9=bh+ch
ea=bg+ci
eb=a4+cj
ec=ck+d3
eX=eT-16
if eX!=0{K=K+128
cd=d5
ce=d6
cf=d7
cg=d8
ch=d9
ci=ea
cj=eb
ck=ec
eT=eX
goto M
}
ed=d5
ee=d6
ef=d7
eg=d8
eh=d9
ei=ea
ej=eb
ek=ec
goto E
i:base.MemoryCopy(m,eZ+c0,cZ,bp)
goto j
k:ft= *_i64(a,uint32(l2)+72)
*_i64(a,uint32(l2)+72)=ft+1
goto l
}
func Fn9717(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,d,t,u,k,l,v,e,w,h,x,y,n,z,j,A int32
var b,f,B,C,D,i,E,F,g,G,o,p,q,r,H,I int32
var J,c int32
_=u
s=m.G0
d=s-16
m.G0=d
*_i64(a,uint32(d)+8)=0
switch l1-1{case 0,2:goto d
default:}
Fn4378(m,0,l0,d+8,l2)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
e:e= *_i32(a,uint32(d)+8)
w= *(*int32)(unsafe.Add(a,_consts[54]))
if w!=0{goto f
}
if e!=0{goto g
}
J= *(*int32)(unsafe.Add(a,_consts[0]))
c=J
a:m.G0=d+16
return c
d:Fn4378(m,28081712,l0,d+8,l2)
a=m.M
t=m.ExcPending
if t==0{u=28081712
k=0
*(*int32)(unsafe.Add(a,_consts[49]))=k
*(*uint16)(unsafe.Add(a,_consts[50]))=uint16(k)
l= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[52]))=l
*(*int32)(unsafe.Add(a,_consts[53]))=l
goto e
}
b:return 0
f:h=0
if e==h{c=h
goto a
}
x=int32(*_u8(a,uint32(e)+4))
if x&64!=0{c=h
goto a
}
y= *_i32(a,uint32(e))
n=y-1
*_i32(a,uint32(e))=n
if n!=0{c=h
goto a
}
Fn11415(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
c=h
goto a
g:j=0
A= *_i32(a,uint32(e)+16)
*_u8(a,uint32(e+A)+20)=uint8(j)
b= *_i32(a,uint32(d)+8)
if b==j{c=j
goto a
}
f= *_i32(a,uint32(b)+16)
B= *_i32(a,uint32(d)+12)
if uint32(B)<=uint32(f){goto h
}
C=int32(*_u8(a,uint32(b)+4))
if C&64!=0{goto c
}
D= *_i32(a,uint32(b))
if D!=1{goto c
}
i=Fn11467(m,b,1,f,24)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+16)=f
F= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=F& -513
c=i
goto a
h:c=b
goto a
c:g=Fn11462(m,(f+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
o= *_i32(a,uint32(b)+16)
if uint32(f)<uint32(o){goto i
}
p=o
j:q=p+1
if q!=0{goto k
}
l:H=int32(*_u8(a,uint32(b)+4))
if H&64!=0{c=g
goto a
}
I= *_i32(a,uint32(b))
*_i32(a,uint32(b))=I-1
c=g
goto a
i:p=f
goto j
k:r=20
base.MemoryCopy(m,g+r,b+r,q)
goto l
}
func Fn10780(m*base.Module,l0 int32){a:=m.M
var t,u,v,b,i,w,x,c,j,k,e,y,l,f,z,n int32
var o,A,B,C,D,E,d,p,g,F,q,h,G,r,s,H int32
var I,J,K int32
var L,N,O,P int64
t=m.G0
u=m.G4
if t-u<65536{goto g
}
v=m.G0
b=v-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i==0{goto a
}
w=int32(*_u8(a,uint32(i)+56))
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+4)
if x==1{goto h
}
c=31
i:j= *_i32(a,uint32(l0))
k=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if k!=1{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[56]))
if e==0{goto b
}
y= *_i32(a,uint32(e))
if c==y{goto b
}
l=e+c<<3
L= *_i64(a,uint32(l)+8)
*_i64(a,uint32(l)+8)=L+1
b:if k==0{goto c
}
f= *_i32(a,uint32(j)+788)
if f==0{goto c
}
z= *_i32(a,uint32(f))
if c==z{goto c
}
n=f+c<<3
N= *_i64(a,uint32(n)+8)
*_i64(a,uint32(n)+8)=N+1
c:o=0
A= *_i32(a,uint32(l0)+36)
B=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,o,o,b+15)
a=m.M
C=m.ExcPending
if C!=0{goto f
}
if B!=0{goto a
}
D=int32(*_u8(a,uint32(b)+15))
if D&1==0{goto a
}
j:E= *_i32(a,uint32(l0)+4)
if E==1{goto k
}
d=46
l:p=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if p!=1{goto d
}
g= *(*int32)(unsafe.Add(a,_consts[56]))
if g==0{goto d
}
F= *_i32(a,uint32(g))
if d==F{goto d
}
q=g+d<<3
O= *_i64(a,uint32(q)+8)
*_i64(a,uint32(q)+8)=O+1
d:if p==0{goto e
}
h= *_i32(a,uint32(j)+788)
if h==0{goto e
}
G= *_i32(a,uint32(h))
if d==G{goto e
}
r=h+d<<3
P= *_i64(a,uint32(r)+8)
*_i64(a,uint32(r)+8)=P+1
e:s=0
H= *_i32(a,uint32(l0)+36)
I=m.T0[H].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,s,s,b+15)
a=m.M
J=m.ExcPending
if J!=0{goto f
}
if I!=0{goto a
}
K=int32(*_u8(a,uint32(b)+15))
if K&1!=0{goto j
}
a:m.G0=b+16
return
g:base.Wasm_trap_unreachable()
for{}
h:c=30
goto i
f:return
k:d=45
goto l
}
func Fn11069(m*base.Module){a:=m.M
var e,n,f,b,g,o,h,d,i,p,q,r,s,t,j,u int32
var v,w,x,y,k,z,A,l,B,C int32
var c int64
_,_,_,_=n,p,z,B
e=0
n=28087216
*(*uint8)(unsafe.Add(a,_consts[57]))=uint8(e)
*(*int32)(unsafe.Add(a,_consts[58]))=8529
*(*int32)(unsafe.Add(a,_consts[59]))=8
*(*int32)(unsafe.Add(a,_consts[60]))=e
*(*int64)(unsafe.Add(a,_consts[61]))=0
f=1
*(*uint8)(unsafe.Add(a,_consts[62]))=uint8(f)
c=0
*(*int64)(unsafe.Add(a,_consts[63]))=c
*(*int64)(unsafe.Add(a,_consts[64]))=c
b=0
*(*int32)(unsafe.Add(a,_consts[65]))=b
*(*int32)(unsafe.Add(a,_consts[66]))=b
*(*int64)(unsafe.Add(a,_consts[67]))=c
*(*int32)(unsafe.Add(a,_consts[68]))=1000
*(*int32)(unsafe.Add(a,_consts[69]))=b
*(*uint8)(unsafe.Add(a,_consts[45]))=uint8(b)
*(*int64)(unsafe.Add(a,_consts[70]))=c
*(*uint16)(unsafe.Add(a,_consts[71]))=uint16(b)
*(*int64)(unsafe.Add(a,_consts[72]))=c
*(*int32)(unsafe.Add(a,_consts[73]))=b
g= *(*int32)(unsafe.Add(a,_consts[74]))
if g!=0{goto d
}
e:h=0
f:d=0
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(d)
*(*int32)(unsafe.Add(a,_consts[76]))=d
*(*uint8)(unsafe.Add(a,_consts[77]))=uint8(h)
base.MemoryFill(m,int32(28087544),d,int32(80))
i= *(*int32)(unsafe.Add(a,_consts[78]))
if i!=0{goto g
}
h:r= *(*int32)(unsafe.Add(a,_consts[79]))
if r!=0{goto i
}
j:k= *(*int32)(unsafe.Add(a,_consts[80]))
if k!=0{goto k
}
l:l= *(*int32)(unsafe.Add(a,_consts[81]))
if l!=0{goto m
}
c:return
d:o=Fn37990(m,g,9319906)
a=m.M
if o==0{h=f
goto f
}
goto e
g:p=m.T0[i].(func(*base.Module)int32)(m)
a=m.M
q=m.ExcPending
if q==0{goto h
}
a:return
i:s=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if s!=1{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[83]))
if t==0{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[74]))
if j==0{goto b
}
u=Fn37990(m,j,9182133)
a=m.M
if u!=0{goto b
}
Fn11067(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
n:w= *(*int32)(unsafe.Add(a,_consts[84]))
x=m.T0[w].(func(*base.Module)int32)(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[85]))=x
goto j
b: *(*int32)(unsafe.Add(a,_consts[86]))=0
goto n
k:z=m.T0[k].(func(*base.Module)int32)(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto l
m:B=m.T0[l].(func(*base.Module)int32)(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
goto c
}
func Fn11409(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,G,b,H,g,p,I,J,q,K,r,L,N,h,i,s int32
var O,d,t,c,j,P,k,Q,u,R,v,w,x,l,y,S int32
var e,z,A,B,C,n,T,D,E,o,U,F int32
f=0
G= *_i32(a,uint32(l0)+8)
b=G+l1*56
H= *_i32(a,uint32(b)+16)
if H!=0{goto c
}
d:r= *_i32(a,uint32(b)+20)
if r!=0{goto e
}
f: *_i64(a,uint32(b)+16)=0
A= *_i32(a,uint32(b)+28)
if A<0{goto a
}
B= *_i32(a,uint32(l0)+8)
C=B+A*56
n= *_i32(a,uint32(C)+40)
if l1==n{goto g
}
if n<0{goto a
}
D=n
h:E=B+D*56
o= *_i32(a,uint32(E)+44)
if o<0{goto a
}
if l1!=o{D=o
goto h
}
U= *_i32(a,uint32(b)+44)
*_i32(a,uint32(E)+44)=U
a:F= -1
*_i32(a,uint32(b)+44)=F
*_i64(a,uint32(b)+36)= -1
*_i32(a,uint32(b)+28)=F
return
c:g=f
p=f
i:I= *_i32(a,uint32(b))
J= *_i32(a,uint32(I+g))
Fn11405(m,l0,l1,J)
a=m.M
q=p+1
K= *_i32(a,uint32(b)+16)
if uint32(q)<uint32(K){g=g+4
p=q
goto i
}
goto d
e:L= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(b)+24)
h=r
i=f
j:s= *_i32(a,uint32(L+N<<2+i<<2))
if s<0{e=h
goto b
}
O= *_i32(a,uint32(l0)+8)
d=O+s*56
t= *_i32(a,uint32(d)+16)
if t==0{e=h
goto b
}
c=0
j=t
k:P= *_i32(a,uint32(d))
k=P+c<<2
Q= *_i32(a,uint32(k))
if l1==Q{goto l
}
x=c
l=j
m:y=x+1
if uint32(y)<uint32(l){c=y
j=l
goto k
}
S= *_i32(a,uint32(b)+20)
e=S
b:z=i+1
if uint32(z)<uint32(e){h=e
i=z
goto j
}
goto f
l:u=(j+(c^ -1))<<2
if u!=0{goto n
}
o:R= *_i32(a,uint32(d)+16)
v=1
w=R-v
*_i32(a,uint32(d)+16)=w
x=c-v
l=w
goto m
n:base.MemoryCopy(m,k,k+4,u)
goto o
g:T= *_i32(a,uint32(b)+44)
*_i32(a,uint32(C)+40)=T
goto a
}
func Fn11601(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,e,p,E,f,F,g,q,G,H,I,J,r,b,s,t int32
var u,i,j,K,L,v,w,N,x,O,P,Q,R,y,c,z int32
var k,l,S,T,A,B,U,n,V,W,d,X,Y,Z,aa,ab int32
var ac,C,ad,o,ae,af,ag,h int32
D=m.G0
e=D-16
m.G0=e
if l3==0{f=l3
goto c
}
p= *(*int32)(unsafe.Add(a,_consts[87]))
if p==0{f=l3
goto c
}
E=int32(*_u8(a,uint32(p)+76))
f=base.B2i32(E!=2)
c:F=int32(*_u8(a,uint32(l0)))
if F==92{goto e
}
x=(l1+28)& -8
if f!=0{goto f
}
Q=Fn11462(m,x)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
y=22
c=Q
g: *_i32(a,uint32(c)+16)=l1
*_i64(a,uint32(c)+8)=0
*_i32(a,uint32(c)+4)=y
*_i32(a,uint32(c))=1
z=c+20
if l1!=0{goto h
}
i:U=0
*_u8(a,uint32(z+l1))=uint8(U)
n=c
j:Fn11816(m,n,8602897)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[88]))
d=m.T0[W].(func(*base.Module,int32)int32)(m,n)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(e)+8)=14
*_i32(a,uint32(e))=l2
Y= *(*int32)(unsafe.Add(a,_consts[89]))
Z=Fn13284(m,Y,d,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=int32(*_u8(a,uint32(d)+4))
if ab&64!=0{goto d
}
ac= *_i32(a,uint32(d))
C=ac-1
*_i32(a,uint32(d))=C
if C!=0{goto d
}
Fn11415(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d:if Z==0{goto k
}
o=0
ae=int32(*_u8(a,uint32(l2)))
if ae!=2{h=o
goto b
}
af=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if af&1==0{h=o
goto b
}
Fn13612(m,l2,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
h=o
b:m.G0=e+16
return h
e:g=l1-1
q=(l1+27)& -8
if f!=0{goto l
}
I=Fn11462(m,q)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
r=22
b=I
m: *_i32(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=r
s=1
*_i32(a,uint32(b))=s
t=b+20
u=l0+s
if g!=0{goto n
}
o:N=0
*_u8(a,uint32(t+g))=uint8(N)
n=b
goto j
l:G=Fn11413(m,q)
a=m.M
H=m.ExcPending
if H==0{r=150
b=G
goto m
}
a:return 0
n:i=u
j=t
p:K=int32(*_u8(a,uint32(i)))
L=int32(*_u8(a,uint32(K)+uint32(_consts[6])))
*_u8(a,uint32(j))=uint8(L)
v=1
w=i+v
if uint32(w)<uint32(u+g){i=w
j=j+v
goto p
}
goto o
f:O=Fn11413(m,x)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
y=150
c=O
goto g
h:k=l0
l=z
q:S=int32(*_u8(a,uint32(k)))
T=int32(*_u8(a,uint32(S)+uint32(_consts[6])))
*_u8(a,uint32(l))=uint8(T)
A=1
B=k+A
if uint32(B)<uint32(l0+l1){k=B
l=l+A
goto q
}
goto i
k:h= -1
goto b
}
func Fn11639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f,g,b,h,i,j,k,l int32
_=f
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f=28089396
g= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=l0
if l3!=0{b=3
}else{b=0
}
h= *_i32(a,uint32(l1)+20)
i= *_i32(a,uint32(h)+20)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,b,0,l4)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
*(*int32)(unsafe.Add(a,_consts[29]))=g
l=m.G0
m.G0=l+32
return j
}
}
func Fn11862(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,p,q,h,r,c,s,t,u,v,f,w,i,g,x int32
var j,y,z,A,d int32
var k,l,B,C,n float64
var D,E,o int64
e=0
b=int32(*_u8(a,uint32(l2)+8))
if b!=5{goto g
}
k= *_f64(a,uint32(l2))
if base.F64_eq(k,k)==0{return 0
}
g:switch l1-4{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
default:d=e
case 14:goto l
}
c:return d
a:d=1
goto c
d: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=o
goto a
e:E=Fn13641(m,l2,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
o=E
goto d
k:g= *_i32(a,uint32(l2))
x= *_i32(a,uint32(l2)+4)
j= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l0)+8)=j
*_i32(a,uint32(l0)+4)=x
*_i32(a,uint32(l0))=g
if j&65280!=0{goto m
}
n:Fn13650(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto a
j:switch b-5{case 0,2:d=e
goto c
case 1:goto o
default:}
u=Fn13655(m,l2)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
f=u
f: *_i32(a,uint32(l0))=f
w= *_i32(a,uint32(f)+4)
if w&64!=0{goto p
}
i=262
q: *_i32(a,uint32(l0)+8)=i
goto a
i:if b==5{goto r
}
C=Fn13654(m,l2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
n=C
s: *_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=n
goto a
h:if b==5{goto t
}
if b!=4{goto e
}
D= *_i64(a,uint32(l2))
o=D
goto d
l:p=Fn13668(m,l2)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{goto u
}
h=2
v: *_i32(a,uint32(l0)+8)=h
goto a
b:return 0
u:h=3
goto v
t:l= *_f64(a,uint32(l2))
if base.F64_ge(l,float64(9.223372036854776e+18))!=0{d=e
goto c
}
if base.F64_lt(l,float64(-9.223372036854776e+18))!=0{d=e
goto c
}
goto e
r:B= *_f64(a,uint32(l2))
n=B
goto s
o:c= *_i32(a,uint32(l2))
s=int32(*_u8(a,uint32(c)+4))
if s&64!=0{f=c
goto f
}
t= *_i32(a,uint32(c))
*_i32(a,uint32(c))=t+1
f=c
goto f
p:i=6
goto q
m:y= *_i32(a,uint32(g))
*_i32(a,uint32(g))=y+1
goto n
}
func Fn11910(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,e,P,f,l,g,Q,n,o,c,x,p,y,z,A,q int32
var R,B,C,D,S,b,d,h,r,E,F,G,s,T,H,U int32
var V,I,J,W,X,i,Y,Z,aa,t,j,u,ab,ac,ad,ae int32
var K,af,ag,ah int32
var L,v,N,w,k,ai,aj int64
_=ab
O=m.G0
e=O-16
m.G0=e
P=int32(*_u8(a,uint32(l1)+16))
if P!=6{goto a
}
f= *_i32(a,uint32(l1)+8)
l=int32(*_i8(a,uint32(f)+20))
if 57<l{goto a
}
g= *_i32(a,uint32(f)+16)
if l<=47{goto d
}
e:n=f+20
o=e+8
c=0
x=int32(*_u8(a,uint32(n)))
p=base.B2i32(x==45)
y=n+p
L=int64(*_i8(a,uint32(y)))
if base.B2i32(1<uint32(g))&base.B2i32(L==48)!=0{b=c
goto b
}
if 19<g-p{b=c
goto b
}
v=L-48
*_i64(a,uint32(o))=v
if x==45{goto f
}
z=1
g:if g!=z{goto h
}
k=v
i:S=int32(*_u8(a,uint32(n)))
if S==45{goto j
}
if k<0{b=c
goto b
}
k:b=1
b:if b==0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[91]))
h= *_i32(a,uint32(d)+116)
*_i32(a,uint32(d)+116)=h+1
r= *(*int32)(unsafe.Add(a,_consts[92]))
if uint32(r)<=uint32(h){goto l
}
V= *_i32(a,uint32(d)+124)
I=V
m:J= *_i32(a,uint32(l1)+8)
W=int32(*_u8(a,uint32(l1)+16))
if W!=6{t=J
goto c
}
X= *(*int32)(unsafe.Add(a,_consts[88]))
i=m.T0[X].(func(*base.Module,int32)int32)(m,J)
a=m.M
Y=m.ExcPending
if Y!=0{goto n
}
*_i32(a,uint32(l1)+8)=i
Z=int32(*_u8(a,uint32(i)+4))
if Z&64==0{t=i
goto c
}
aa=0
*_u8(a,uint32(l1)+17)=uint8(aa)
t=i
c:ai= *_i64(a,uint32(l1)+12)
j=4
u=I+h<<(uint(j)%32)
*_i32(a,uint32(u)+12)=0
*_i64(a,uint32(u)+4)=ai
*_i32(a,uint32(u))=t
aj= *_i64(a,uint32(e)+8)
ab=28088596
ac= *(*int32)(unsafe.Add(a,_consts[91]))
ad= *_i32(a,uint32(ac)+124)
ae= *_i32(a,uint32(l0)+8)
K=ad+ae<<(uint(j)%32)
*_i32(a,uint32(K)+8)=j
*_i64(a,uint32(K))=aj
af= *(*int32)(unsafe.Add(a,_consts[91]))
ag= *_i32(a,uint32(af)+124)
ah= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(ag+ah<<(uint(j)%32))+12)=1
a:m.G0=e+16
return
d:if l!=45{goto a
}
Q=int32(*_u8(a,uint32(f)+21))
if uint32((Q-58)&255)<246{goto a
}
goto e
f:z=2
goto g
h:A=p^ -1+g
N=v
q=y+1
o:R=int32(*_u8(a,uint32(q)))
B=R-48
if 9<uint32(B&255){b=c
goto b
}
w=N*10+base.I64_extend_i32_u(B)&255
*_i64(a,uint32(o))=w
C=1
D=A-C
if D!=0{A=D
N=w
q=q+C
goto o
}
k=w
goto i
j:if k-1<0{b=c
goto b
}
*_i64(a,uint32(o))=0-k
goto k
l:E=r
F=r<<4
p:G=F+256
s=E+16
if uint32(s)<=uint32(h){E=s
F=G
goto p
}
*(*int32)(unsafe.Add(a,_consts[92]))=s
T= *_i32(a,uint32(d)+124)
H=Fn11463(m,T,G)
a=m.M
U=m.ExcPending
if U==0{*_i32(a,uint32(d)+124)=H
I=H
goto m
}
n:return
}
func Fn11919(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,v,S,w,g,T,U,h,V,W,x,X,y,z,i,j int32
var A,Y,B,Z,C,k,D,l,d,E,n,F,o,G,p,H int32
var I,aa,q,r,J,K,ab,s,L,t,ac,N,ad,ae,u,O int32
var P,e,af,ag,ah,ai,aj,f,Q,ak,R,al,b int32
c=0
v=int32(*_u16(a,uint32(l0)))
switch v-768{case 0,2:goto f
case 1:b=c
goto a
default:}
if v!=516{b=c
goto a
}
f:S=int32(*_u16(a,uint32(l0)))
if S!=516{goto g
}
w=12
h:g= *_i32(a,uint32(w+l0))
if g==0{b=c
goto a
}
T=int32(*_u16(a,uint32(g)))
if T!=3{b=c
goto a
}
U=int32(*_u16(a,uint32(l0)))
if U!=516{goto b
}
h= *_i32(a,uint32(l0)+8)
V=int32(*_u16(a,uint32(h)))
if V!=64{goto b
}
W=int32(*_u8(a,uint32(h)+16))
if W!=6{goto b
}
x= *_i32(a,uint32(h)+8)
X= *_i32(a,uint32(x)+16)
if X!=6{goto b
}
y=x+20
z=8469897
if y==z{goto i
}
i=y
j=z
A=6
j:Y=int32(*_u8(a,uint32(i)))
B=int32(*_u8(a,uint32(Y)+uint32(_consts[6])))
Z=int32(*_u8(a,uint32(j)))
C=int32(*_u8(a,uint32(Z)+uint32(_consts[6])))
if B==C{goto k
}
l=B-C
e:if l==0{b=c
goto a
}
b:d= *_i32(a,uint32(g)+16)
E= *_i32(a,uint32(d)+8)
if E==0{goto l
}
n=d+12
F=E
o=c
G=c
m:p= *_i32(a,uint32(n))
H=int32(*_u16(a,uint32(p)))
if H==549{goto n
}
q=p
r=G
J=H
o:if J&65535==4{goto p
}
s=o
q:L=F-1
if L!=0{n=n+4
F=L
o=s
G=r
goto m
}
t=s
r:ac=int32(*_u16(a,uint32(d)))
N=Fn11660(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
ae= *_i32(a,uint32(d)+8)
if ae==0{b=N
goto a
}
u=d+12
O=N
P=0
s:e= *_i32(a,uint32(u))
if e==t{f=l1
goto d
}
af=int32(*_u16(a,uint32(e)))
if af!=549{f=e
goto d
}
ag= *_i32(a,uint32(e)+12)
if t!=ag{f=e
goto d
}
ah= *_i32(a,uint32(e)+8)
ai=Fn11653(m,549,ah,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
f=ai
d:Q=Fn11664(m,O,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
R=P+1
al= *_i32(a,uint32(d)+8)
if uint32(R)<uint32(al){u=u+4
O=Q
P=R
goto s
}
b=Q
a:return b
g:w=16
goto h
i:l=0
goto e
t:l=0
goto e
k:k=1
D=A-k
if D!=0{i=i+k
j=j+k
A=D
goto j
}
goto t
l:t=c
goto r
n:I= *_i32(a,uint32(p)+12)
aa=int32(*_u16(a,uint32(I)))
q=I
r=1
J=aa
goto o
p:K=0
if o!=0{b=K
goto a
}
ab=int32(*_u16(a,uint32(q)+2))
if base.B2i32(ab==1)&r!=0{b=K
goto a
}
s=q
goto q
c:return 0
}
func Fn11948(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32)int32{a:=m.M
var ab,b,ac,ad,ae,af,C,ag,ah,ai,D,c,aj,E,ak,al int32
var F,am,G,an,H,I,f,ao,J,n,o,p,ap,K,q,L int32
var g,h,N,aq,ar,O,r,P,s,t,u,Q,as,at,au,av int32
var aw,ax,R,ay,S,T,az,aA,i,d,v,aB,U,w,V,j int32
var k,W,aC,aD,X,x,Y,y,z,l,aE,aF,aG,aH,aI,e int32
var aJ,aK,Z,aL,aM,A,aN,aa,aO,aP,B,aQ int64
_,_=aL,aO
ab=m.G0
b=ab-32
m.G0=b
ac=int32(*_u8(a,uint32(l1)))
if ac!=2{goto f
}
ad=int32(*_u8(a,uint32(l1)+17))
if ad&16!=0{goto f
}
ae=Fn11543(m,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae== -1{e= -1
goto b
}
f:C= *_i32(a,uint32(l1)+216)
if C==0{goto g
}
ag=int32(*_u8(a,uint32(l1)))
if ag!=2{goto g
}
ah= *(*int32)(unsafe.Add(a,_consts[93]))
ai= *_i32(a,uint32(ah+C))
D=ai+12
q:c= *_i32(a,uint32(D))
if c!=0{goto r
}
s:if l4!=0{goto t
}
as= *_i32(a,uint32(l1)+348)
if as==4{goto u
}
av= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=av
*_i32(a,uint32(b)+16)=l3
Fn13880(m,9202575,b+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e= -1
b:m.G0=b+32
return e
a:return 0
v:ax=int32(*_u8(a,uint32(l1)+19))
if ax&1==0{goto h
}
R= *_i32(a,uint32(l1)+216)
if R==0{goto h
}
ay= *(*int32)(unsafe.Add(a,_consts[93]))
S= *_i32(a,uint32(ay+R))
if S!=0{goto w
}
x:az=Fn11541(m,l1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
i=az
i:d= *_i32(a,uint32(u))
aa= *_i64(a,uint32(d)+8)
if aa==0{goto y
}
B=aa
z:v= *_i32(a,uint32(i)+16)
aB= *_i32(a,uint32(i)+12)
U= *_i32(a,uint32(v+(aB|base.I32_wrap_i64(B))<<2))
if U== -1{goto A
}
w=U+v
V= *_i32(a,uint32(w)+24)
if V==d{y=w
goto j
}
j=w
k=V
B:aQ= *_i64(a,uint32(j)+16)
if aQ!=B{goto c
}
if k==0{goto c
}
W= *_i32(a,uint32(k)+16)
aC= *_i32(a,uint32(d)+16)
if W!=aC{goto c
}
aD=Fn37983(m,k+20,d+20,W)
a=m.M
if aD==0{y=j
goto j
}
c:X= *_i32(a,uint32(j)+12)
if X== -1{goto C
}
x=X+v
Y= *_i32(a,uint32(x)+24)
if Y!=d{j=x
k=Y
goto B
}
y=x
j:z=y
k:l= *_i32(a,uint32(z))
aE=int32(*_u8(a,uint32(l)+8))
if aE==11{goto D
}
l:aI= *_i32(a,uint32(l))
*_i32(a,uint32(l0))=aI
e=0
goto b
g:D=l1+352
goto q
r:aj= *_i32(a,uint32(l1)+348)
if aj==4{goto E
}
Z= *_i64(a,uint32(l3)+8)
if Z==0{goto F
}
A=Z
G:p= *_i32(a,uint32(c)+16)
ap= *_i32(a,uint32(c)+12)
K= *_i32(a,uint32(p+(ap|base.I32_wrap_i64(A))<<2))
if K== -1{goto H
}
q=K+p
L= *_i32(a,uint32(q)+24)
if L==l3{s=q
goto m
}
g=q
h=L
I:aN= *_i64(a,uint32(g)+16)
if aN!=A{goto d
}
if h==0{goto d
}
N= *_i32(a,uint32(h)+16)
aq= *_i32(a,uint32(l3)+16)
if N!=aq{goto d
}
ar=Fn37983(m,h+20,l3+20,N)
a=m.M
if ar==0{s=g
goto m
}
d:O= *_i32(a,uint32(g)+12)
if O== -1{goto J
}
r=O+p
P= *_i32(a,uint32(r)+24)
if P!=l3{g=r
h=P
goto I
}
s=r
m:t=s
n:u=t
K:if u!=0{goto v
}
goto s
E:E=0
ak=int32(*_u8(a,uint32(c)+8))
if ak&4!=0{goto L
}
G= *_i32(a,uint32(c)+16)
an= *_i32(a,uint32(c)+12)
H= *_i32(a,uint32(G+(an|base.I32_wrap_i64(l2))<<2))
if H== -1{n=E
goto e
}
I=H
M:f=I+G
aK= *_i64(a,uint32(f)+16)
if aK!=l2{goto o
}
ao= *_i32(a,uint32(f)+24)
if ao!=0{goto o
}
o=f
p:u=o
goto K
e:o=n
goto p
L:aJ=int64(*_u32(a,uint32(c)+20))
if uint64(l2)<uint64(aJ){goto N
}
O:o=0
goto p
N:al= *_i32(a,uint32(c)+16)
F=al+base.I32_wrap_i64(l2)<<4
am=int32(*_u8(a,uint32(F)+8))
if am!=0{n=F
goto e
}
goto O
P:n=E
goto e
o:J= *_i32(a,uint32(f)+12)
if J!= -1{I=J
goto M
}
goto P
F:aL=Fn13772(m,l3)
a=m.M
aM= *_i64(a,uint32(l3)+8)
A=aM
goto G
H:t=0
goto n
J:t=0
goto n
t:Q=0
*_i32(a,uint32(l0))=Q
e=Q
goto b
u:at= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+8)=at
*_i64(a,uint32(b))=l2
Fn13880(m,9202528,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e= -1
goto b
h:i=l1+160
goto i
w:T= *_i32(a,uint32(S)+4)
if T!=0{i=T
goto i
}
goto x
y:aO=Fn13772(m,d)
a=m.M
aP= *_i64(a,uint32(d)+8)
B=aP
goto z
A:z=0
goto k
C:z=0
goto k
D:aF= *_i32(a,uint32(l)+24)
aG=Fn12019(m,l,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG== -1{e= -1
goto b
}
goto l
goto l
}
func Fn12025(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,b,r,f,g,s,t,h,u,d,v,w,e,x,y,c int32
var z,i,j,A,B,C,k,l,D,n,o,E,F,G,H,p int32
q=m.G0
b=q-144
m.G0=b
*_i32(a,uint32(b)+40)=l1
r= *_i32(a,uint32(l1)+4)
if r&64!=0{goto f
}
f=262
g: *_i32(a,uint32(b)+48)=f
g=0
s=Fn11607(m,b+40,l0,2,g,b+20,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto h
}
h= *_i32(a,uint32(b)+20)
u=int32(*_u8(a,uint32(h)+6))
if u&4==0{c=h
goto b
}
d=Fn11446(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+20)
base.MemoryCopy(m,d,w,int32(156))
e= *_i32(a,uint32(d)+8)
x=int32(*_u8(a,uint32(e)+4))
if x&64!=0{c=d
goto b
}
y= *_i32(a,uint32(e))
*_i32(a,uint32(e))=y+1
c=d
b:z= *_i32(a,uint32(b)+28)
i= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+112)=i
*_i32(a,uint32(b)+80)=48
*_i32(a,uint32(b)+116)=l3
if l2!=0{goto i
}
j=b+128
j: *_i32(a,uint32(b)+104)=j
*_i32(a,uint32(b)+108)=l4
*_i64(a,uint32(b)+120)=0
*_i32(a,uint32(b)+96)=0
*_i32(a,uint32(b)+72)=i
*_i32(a,uint32(b)+60)=c
*_i32(a,uint32(b)+68)=z
A=Fn12021(m,b+80,b+60)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!= -1{goto c
}
C= *(*int32)(unsafe.Add(a,_consts[27]))
if C!=0{goto c
}
k=9844351
l= *_i32(a,uint32(c)+12)
if l!=0{goto k
}
n=k
o=k
l:E= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=n
*_i32(a,uint32(b)+8)=E+20
Fn13872(m,16,8605961,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:f=6
goto g
d:m.G0=b+144
return p
a:return 0
h: *_i32(a,uint32(l2)+8)=0
p= -1
goto d
i:j=l2
goto j
c:if l2==0{goto m
}
e:Fn11603(m,b+20)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
p=0
goto d
k:D= *_i32(a,uint32(l)+4)
n=D+20
o=9362338
goto l
m:Fn13803(m,b+128)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto e
goto e
}
func Fn12489(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,s,b,t,f,g,u,v,w,j,x,c,k,l,y,z int32
var d,A,B,n,C,h,D,o,E,p,F,G,e,H,I,q int32
var J,K,r,L int32
var N,O,P int64
i= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l1)+12)
b=i+s
t= *_i32(a,uint32(l1)+4)
f=l0+t
g=int32(*_u8(a,uint32(f)+8))
u= *_i32(a,uint32(i)+12)
v= *_i32(a,uint32(u))
w= *_i32(a,uint32(l1)+8)
if int32(uint32(v)>>(uint(w<<1+6)%32))&3!=0{goto c
}
e= *_i32(a,uint32(f))
if g&255==10{goto d
}
P= *_i64(a,uint32(f)+4)
*_i64(a,uint32(b)+4)=P
*_i32(a,uint32(b))=e
a:return l1+28
c:if g&255==12{goto e
}
c=f
k=g
f:if k&255==10{goto g
}
d=Fn11437(m)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i64(a,uint32(d))=111669149698
N= *_i64(a,uint32(c))
B= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=B
*_i64(a,uint32(d)+8)=N
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
n=d
h: *_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=n
C= *_i32(a,uint32(l1)+4)
h=l0+C
D=int32(*_u8(a,uint32(h)+9))
if D==0{goto a
}
o= *_i32(a,uint32(h))
E= *_i32(a,uint32(o))
p=E-1
*_i32(a,uint32(o))=p
if p!=0{goto a
}
F= *_i32(a,uint32(h))
Fn13802(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto a
e:j= *_i32(a,uint32(f))
x=int32(*_u8(a,uint32(j)+8))
c=j
k=x
goto f
g:l= *_i32(a,uint32(c))
y= *_i32(a,uint32(l))
*_i32(a,uint32(l))=y+1
z= *_i32(a,uint32(c))
n=z
goto h
b:return 0
d:O= *_i64(a,uint32(e)+8)
H= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+8)=H
*_i64(a,uint32(b))=O
I= *_i32(a,uint32(e))
q=I-1
*_i32(a,uint32(e))=q
if q==0{goto i
}
K=int32(*_u8(a,uint32(b)+9))
if K==0{goto a
}
r= *_i32(a,uint32(b))
L= *_i32(a,uint32(r))
*_i32(a,uint32(r))=L+1
goto a
i:Fn11458(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto a
goto a
}
func Fn12491(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,u,d,v,l,g,n,w,o,x,y,z,b,A,p,B int32
var C,c,D,E,q,F,e,h,G,H,r,s,I,i,t,J int32
var f,K,j int32
var L,N int64
k= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(l1)+12)
d=k+u
v= *_i32(a,uint32(l1)+8)
l=v-1
g= *_i32(a,uint32(k)+12)
n= *_i32(a,uint32(g)+20)
if uint32(n)<=uint32(l){goto e
}
o=l
f:x= *_i32(a,uint32(g)+28)
y=int32(*_u8(a,uint32(x+o*20)+11))
if y&6==0{goto a
}
z= *_i32(a,uint32(l1)+4)
b=l0+z
A=int32(*_u8(a,uint32(b)+8))
switch A{case 0:goto g
default:case 10:goto h
}
i:c=Fn11437(m)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i64(a,uint32(c))=111669149698
*_i32(a,uint32(c)+24)=0
E= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
L= *_i64(a,uint32(b))
*_i32(a,uint32(b))=c
*_i32(a,uint32(c)+16)=E
*_i64(a,uint32(c)+8)=L
q=c
j: *_i32(a,uint32(d)+8)=778
*_i32(a,uint32(d))=q
j=l1
c:return j+28
a:F= *_i32(a,uint32(l1)+4)
e=l0+F
h= *_i32(a,uint32(e)+8)
if h==0{goto k
}
if h&65280==0{f=e
goto d
}
if h&255==10{goto l
}
i=e
m:t= *_i32(a,uint32(i))
J= *_i32(a,uint32(t))
*_i32(a,uint32(t))=J+1
f=i
d:N= *_i64(a,uint32(f))
K= *_i32(a,uint32(f)+8)
*_i32(a,uint32(d)+8)=K
*_i64(a,uint32(d))=N
j=l1
goto c
e:w=int32(*_u8(a,uint32(g)+5))
if w&64==0{goto a
}
o=n
goto f
g: *_i32(a,uint32(b)+8)=1
goto i
h:p= *_i32(a,uint32(b))
B= *_i32(a,uint32(p))
*_i32(a,uint32(p))=B+1
C= *_i32(a,uint32(b))
q=C
goto j
b:return 0
k: *_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*_i32(a,uint32(d)+8)=1
H= *_i32(a,uint32(l0))
j=H
goto c
l:r= *_i32(a,uint32(e))
s=r+8
I=int32(*_u8(a,uint32(r)+17))
if I==0{f=s
goto d
}
i=s
goto m
}
func Fn12632(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,b,k,l,n,v,w,h,o,x,f,y,p,z int32
var c,i,d,A,B,j,C,D,E,e,F,G,g,H,I,J int32
var K,L,q,N,O,r,P,Q int32
var R int64
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
b=u-16
m.G0=b
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+8)
l=l0+k
n=int32(*_u8(a,uint32(l)+8))
if n==0{goto f
}
h=l
o=n
g:x= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
f= *_i32(a,uint32(l0)+16)
if o&255==6{goto h
}
p=Fn13655(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
c=p
i=p
i:d=l0+x
A= *_i32(a,uint32(f)+20)
B= *_i32(a,uint32(A)+36)
j=m.T0[B].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,i,2,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if j==0{goto j
}
L=int32(*_u8(a,uint32(j)+8))
if L!=15{q=j
goto d
}
*_i32(a,uint32(d)+8)=15
a:if c==0{goto c
}
N=int32(*_u8(a,uint32(c)+4))
if N&64!=0{goto c
}
O= *_i32(a,uint32(c))
r=O-1
*_i32(a,uint32(c))=r
if r!=0{goto c
}
Fn11415(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
c:Q= *_i32(a,uint32(l0))
m.G0=b+16
return Q+28
e:base.Wasm_trap_unreachable()
for{}
f:Fn12090(m,k,l0)
a=m.M
v=m.ExcPending
if v==0{w=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
h=28089048
o=w
goto g
}
b:return 0
h:y= *_i32(a,uint32(h))
c=0
i=y
goto i
d: *_i32(a,uint32(d)+8)=12
*_i32(a,uint32(d))=q
goto a
j:D= *_i32(a,uint32(f)+20)
E= *_i32(a,uint32(D)+20)
e=m.T0[E].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,i,2,b,d)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if d==e{goto k
}
K= *(*int32)(unsafe.Add(a,_consts[27]))
if K==0{q=e
goto d
}
*_i32(a,uint32(d)+8)=15
goto a
k:G=int32(*_u8(a,uint32(e)+8))
if G!=10{goto a
}
g= *_i32(a,uint32(e))
H= *_i32(a,uint32(g))
if H!=1{goto a
}
R= *_i64(a,uint32(g)+8)
I= *_i32(a,uint32(g)+16)
*_i32(a,uint32(e)+8)=I
*_i64(a,uint32(e))=R
Fn11458(m,g)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto a
goto a
}
func Fn12814(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,E,f,F,G,g,o,H,b,h,I,p,i,q,c,d int32
var r,J,K,s,j,t,k,e,u,L,N,l,O,P,Q,R int32
var v,w,S,T,x,y,U,V,W,X,z,Y,Z,A,B,aa int32
var ab,ac,ad,n int32
var C,ae int64
_,_=S,Y
D= *_i32(a,uint32(l0)+40)
E= *_i32(a,uint32(l1)+16)
f= *_i32(a,uint32(D+E))
if f!=0{goto h
}
i:g= -1
o= *(*int32)(unsafe.Add(a,_consts[95]))
H= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(H))
h= *_i32(a,uint32(o)+16)
I= *_i32(a,uint32(o)+12)
C= *_i64(a,uint32(b)+8)
p= *_i32(a,uint32(h+(I|base.I32_wrap_i64(C))<<2))
if p==g{goto j
}
i=p+h
q= *_i32(a,uint32(i)+24)
if q==b{k=i
goto c
}
c=i
d=q
k:ae= *_i64(a,uint32(c)+16)
if ae!=C{goto a
}
if d==0{goto a
}
r= *_i32(a,uint32(d)+16)
J= *_i32(a,uint32(b)+16)
if r!=J{goto a
}
K=Fn37983(m,d+20,b+20,r)
a=m.M
if K==0{k=c
goto c
}
a:s= *_i32(a,uint32(c)+12)
if s== -1{goto l
}
j=s+h
t= *_i32(a,uint32(j)+24)
if t!=b{c=j
d=t
goto k
}
k=j
c:e=k
d:if e==0{l=g
goto e
}
u= *_i32(a,uint32(e))
if u==0{l=g
goto e
}
L= *_i32(a,uint32(l0)+40)
N= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(L+N))=u
l=0
e:if l==0{goto f
}
O= *_i32(a,uint32(l0)+40)
P= *_i32(a,uint32(l1)+16)
Q= *(*int32)(unsafe.Add(a,_consts[95]))
R= *_i32(a,uint32(Q)+24)
v=1
*_i32(a,uint32(O+P))=R<<(uint(v)%32)|v
m:w=int32(*_u8(a,uint32(l1)+27))
if w!=34{goto n
}
return l1+56
b:return n
f:z=int32(*_u8(a,uint32(l1)+27))
if z!=34{goto o
}
Y=27830836
Z= *(*int32)(unsafe.Add(a,_consts[96]))
A=Z-1
*(*int32)(unsafe.Add(a,_consts[96]))=A
B= *_i32(a,uint32(l1)+36)
if A==0{goto p
}
q:aa=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if aa!=1{n=B
goto b
}
ab=Fn12112(m,l0,B)
a=m.M
ac=m.ExcPending
if ac!=0{goto g
}
return ab
h:if f&1==0{goto f
}
F= *(*int32)(unsafe.Add(a,_consts[95]))
G= *_i32(a,uint32(F)+24)
if G==int32(uint32(f)>>1){goto m
}
goto i
j:e=0
goto d
l:e=0
goto d
n:if w!=18{X= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+X)+8)=2
return l1+28
}
S=27830836
T= *(*int32)(unsafe.Add(a,_consts[96]))
x=T-1
*(*int32)(unsafe.Add(a,_consts[96]))=x
y= *_i32(a,uint32(l1)+36)
if x==0{goto r
}
s:U=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if U!=1{n=y
goto b
}
V=Fn12112(m,l0,y)
a=m.M
W=m.ExcPending
if W!=0{goto g
}
return V
r: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
g:return 0
t:ad= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ad)+8)=3
n=l1+28
goto b
o:if z!=18{goto t
}
return l1+56
p: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto q
}
func Fn12817(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,u,e,g,h,v,w,x,i,y,z,j,A,k,B int32
var C,l,b,n,D,o,E,F,p,q,G,H,I,r,s,J int32
var t,K,L,f int32
var N int64
_,_=E,H
d=0
c= *_i32(a,uint32(l1)+16)
u= *_i32(a,uint32(l1)+4)
e=l0+u
g=int32(*_u8(a,uint32(e)+8))
if int32(uint32(c)>>(uint(g)%32))&1!=0{j=e
goto b
}
switch g{case 0:goto g
default:b=d
case 10:goto h
}
a:n=int32(*_u8(a,uint32(l1)+27))
if n!=18{goto i
}
if b!=0{goto j
}
E=27830836
F= *(*int32)(unsafe.Add(a,_consts[96]))
p=F-1
*(*int32)(unsafe.Add(a,_consts[96]))=p
q= *_i32(a,uint32(l1)+36)
if p==0{goto k
}
l:G=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if G==1{t=q
goto c
}
f=q
d:return f
b:if c!=512{goto e
}
A= *_i32(a,uint32(j))
N=int64(*_i32(a,uint32(A)+16))
k=Fn13327(m,28094152,N)
a=m.M
if k==0{goto m
}
B= *_i32(a,uint32(k))
C= *_i32(a,uint32(B)+8)
l=C
n:if l!=0{goto e
}
b=d
goto a
g: *_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto f
}
x= *(*int32)(unsafe.Add(a,_consts[27]))
if x==0{goto o
}
y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+y)+8)=0
z= *_i32(a,uint32(l0))
return z
h:h= *_i32(a,uint32(e))
v=int32(*_u8(a,uint32(h)+16))
if int32(uint32(c)>>(uint(v)%32))&1==0{b=d
goto a
}
j=h+8
goto b
f:return 0
o:i=1
b=int32(uint32(c)>>(uint(i)%32))&i
goto a
e:b=1
goto a
m:l=0
goto n
c:K=Fn12112(m,l0,t)
a=m.M
L=m.ExcPending
if L!=0{goto f
}
f=K
goto d
p:if b==0{goto q
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[96]))
r=I-1
*(*int32)(unsafe.Add(a,_consts[96]))=r
s= *_i32(a,uint32(l1)+36)
if r==0{goto r
}
s:J=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if J!=1{f=s
goto d
}
t=s
goto c
i:if n==34{goto p
}
D= *_i32(a,uint32(l1)+12)
if b!=0{goto t
}
o=2
u: *_i32(a,uint32(l0+D)+8)=o
return l1+28
t:o=3
goto u
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
q:return l1+56
r: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
}
func Fn13011(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,f,w,b,g,h,i,x,j,y,k,z,A,B,c,C int32
var d,D,l,E,n,F,G,H,I,o,J,p,K,L,q,r int32
var N,O,P,s,t,Q,u,R,S,e int32
_,_=K,O
*_i32(a,uint32(l0))=l1
v= *_i32(a,uint32(l1)+4)
f=l0+v
w= *_i32(a,uint32(l1)+8)
b=l0+w
g=int32(*_u8(a,uint32(b)+8))
if g==7{k=b
goto b
}
if g==10{goto f
}
j=b
g:Fn13006(m,j,f,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=0
h:C= *_i32(a,uint32(l1)+4)
d=l0+C
D=int32(*_u8(a,uint32(d)+9))
if D==0{goto c
}
l= *_i32(a,uint32(d))
E= *_i32(a,uint32(l))
n=E-1
*_i32(a,uint32(l))=n
if n!=0{goto c
}
F= *_i32(a,uint32(d))
Fn13802(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:H= *(*int32)(unsafe.Add(a,_consts[27]))
if H!=0{goto i
}
o=int32(*_u8(a,uint32(l1)+27))
if o!=18{goto j
}
if c!=0{goto k
}
K=27830836
L= *(*int32)(unsafe.Add(a,_consts[96]))
q=L-1
*(*int32)(unsafe.Add(a,_consts[96]))=q
r= *_i32(a,uint32(l1)+36)
if q==0{goto l
}
m:N=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if N==1{u=r
goto d
}
e=r
e:return e
b:z= *_i32(a,uint32(k))
A=Fn13005(m,z,f,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=A
goto h
f:h= *_i32(a,uint32(b))
i=h+8
x=int32(*_u8(a,uint32(h)+16))
if x==7{k=i
goto b
}
j=i
goto g
a:return 0
i:I= *_i32(a,uint32(l0))
return I
d:R=Fn12112(m,l0,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=R
goto e
n:if c==0{goto o
}
O=27830836
P= *(*int32)(unsafe.Add(a,_consts[96]))
s=P-1
*(*int32)(unsafe.Add(a,_consts[96]))=s
t= *_i32(a,uint32(l1)+36)
if s==0{goto p
}
q:Q=int32(*(*uint8)(unsafe.Add(a,_consts[97])))
if Q!=1{e=t
goto e
}
u=t
goto d
j:if o==34{goto n
}
J= *_i32(a,uint32(l1)+12)
if c!=0{goto r
}
p=2
s: *_i32(a,uint32(l0+J)+8)=p
return l1+28
r:p=3
goto s
k:return l1+56
l: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
o:return l1+56
p: *(*int32)(unsafe.Add(a,_consts[96]))=65536
m.Gophper.Yield(m)
a=m.M
goto q
}
func Fn13564(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,i,f,j,q,d,r,s,k,t,u,v,l,c,n int32
var w,x,g,h,o,y,z,A,B,C,D,E,e int32
var F,G int64
p=m.G0
b=p-32
m.G0=b
i= -1
switch l2-6{case 0:goto g
default:e=i
case 12:goto h
}
b:m.G0=b+32
return e
d:e=0
goto b
h: *_i32(a,uint32(l1)+8)=3
goto d
g:f= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(f)+264)
if j==0{e=i
goto b
}
q= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=q+1
d=0
Fn12023(m,j,l0,f,b+16,d,d,d,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0))
k=s-1
*_i32(a,uint32(l0))=k
if k==0{goto i
}
u= *_i32(a,uint32(l0)+4)
if u&-1008!=0{goto e
}
Fn13207(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e:l=int32(*_u8(a,uint32(b)+24))
if l==6{goto c
}
if l!=10{goto j
}
c= *_i32(a,uint32(b)+16)
n= *_i32(a,uint32(c))
if n==1{goto k
}
*_i32(a,uint32(c))=n-1
g= *_i32(a,uint32(b)+16)
h= *_i32(a,uint32(g)+8)
o= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+24)=o
y= *_i32(a,uint32(g)+12)
*_i32(a,uint32(b)+20)=y
*_i32(a,uint32(b)+16)=h
if o&65280==0{goto c
}
z= *_i32(a,uint32(h))
*_i32(a,uint32(h))=z+1
c:A= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+8)=A
G= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=G
goto d
a:return 0
i:Fn13596(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto e
j:Fn13803(m,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[27]))
if C==0{goto l
}
f:e= -1
goto b
k:F= *_i64(a,uint32(c)+8)
w= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+24)=w
*_i64(a,uint32(b)+16)=F
Fn11458(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
l:D= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b))=D
Fn13876(m,0,8883619,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto f
goto f
}
func Fn13651(m*base.Module,l0 int32){a:=m.M
var o,c,h,p,b,q,r,s,t,u,v,w,e,x,i,y int32
var z,d,j,A,B,f,g,C,k,D,E,F,G,l,H,I int32
var J,K,L,N,O,P int32
var Q,R int64
var n float64
_=O
o=m.G0
c=o-16
m.G0=c
b:h=int32(*_u8(a,uint32(l0)+8))
if h!=10{goto f
}
d= *_i32(a,uint32(l0))
j= *_i32(a,uint32(d))
if j==1{goto g
}
*_i32(a,uint32(d))=j-1
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+8)
C= *_i32(a,uint32(f)+12)
k= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l0)+8)=k
*_i32(a,uint32(l0)+4)=C
*_i32(a,uint32(l0))=g
if k&65280==0{goto b
}
D= *_i32(a,uint32(g))
*_i32(a,uint32(g))=D+1
goto b
c:m.G0=c+16
return
d:F= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c)+8)=F
R= *_i64(a,uint32(l0))
*_i64(a,uint32(c))=R
Fn11549(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l= *_i32(a,uint32(l0))
H= *_i32(a,uint32(l)+20)
I= *_i32(a,uint32(H)+56)
J=m.T0[I].(func(*base.Module,int32)int32)(m,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[98]))
N= *_i32(a,uint32(L)+76)
O=Fn13285(m,J,N,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
h:n= *_f64(a,uint32(l0))
if base.F64_eq(n,n)!=0{goto d
}
Fn13644(m,8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
f:switch h-1{case 0:default:goto d
case 4:goto h
case 6:goto i
case 7:goto c
}
Fn11549(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
i:p= *_i32(a,uint32(l0))
b=Fn13344(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(b)+4))
if r&64!=0{goto j
}
u= *_i32(a,uint32(l0))
if u!=b{goto k
}
w= *_i32(a,uint32(b))
*_i32(a,uint32(b))=w-1
e=b
e:x= *(*int32)(unsafe.Add(a,_consts[99]))
i=Fn13602(m,x)
a=m.M
y=m.ExcPending
if y==0{*_i32(a,uint32(i)+24)=e
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=i
goto c
}
a:return
j:s=Fn13279(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=s
goto e
k:Fn13803(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=b
goto e
g:Q= *_i64(a,uint32(d)+8)
A= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l0)+8)=A
*_i64(a,uint32(l0))=Q
Fn11458(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn14201(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,aj,ak,x,n,j,y,o,p,al,z,k,A,B,q int32
var C,D,am,E,F,f,l,r,G,H,an,I,ao,ap,J,aq int32
var K,ar,as,at,L,N,g,O,P,au,av,s,t,Q,R,S int32
var T,U,d,V,u,aw,W,X,ax,ay,Y,az,Z,aa,h,ab int32
var ac,aA,aB,v,w,ad,ae,af,ag,ah,e,ai,i,aC,aD,aE int32
var aF int64
b=m.G0
c=b+ -64
m.G0=c
Fn14153(m,b+-44,b+-60)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(c)+60)=0
*_i64(a,uint32(c)+52)=1
*_i32(a,uint32(c)+44)=1
*_i64(a,uint32(c)+36)=12884901889
*_i32(a,uint32(c)+48)=b+ -12
Fn14156(m,b+-44,l0,b+-28)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
x=b+ -44
n=0
j= *_i32(a,uint32(x))
if j==n{goto i
}
y= *_i32(a,uint32(x)+12)
if j<=0{k=n
goto f
}
o=y
p=n
j:al= *_i32(a,uint32(o))
if al!=0{k=p
goto f
}
z=p+1
if j!=z{o=o+4
p=z
goto j
}
k=j
f:A=k*28
B= *_i32(a,uint32(y+k<<2))
if B&1==0{goto k
}
F=A
l:f=F
m:aF=int64(*_i32(a,uint32(c)+20))
if uint64(aF*28)<=uint64(base.I64_extend_i32_s(f)){goto n
}
I=Fn31603(m,b+-44,f,b+-60,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if I==0{goto g
}
if I!= -2{goto e
}
Fn14149(m,9722699)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
e:Fn14151(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:J=b+ -60
Fn14187(m,J,l1,J,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
K=1
ar= *_i32(a,uint32(c)+4)
if ar==K{goto o
}
p:L=b+ -60
N=b+ -44
g= *_i32(a,uint32(L))
O= *_i32(a,uint32(N))
if O<g{goto q
}
if g<O{goto r
}
if 0<g{goto s
}
t:d=0
b:V=base.B2i32(d==0)
if f<2{i=V
goto c
}
if d==0{i=V
goto c
}
u=2
u:aw= *_i32(a,uint32(c)+4)
if 38347922<=aw{goto e
}
W=b+ -60
X=Fn31622(m,W,W)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if X!=0{goto v
}
Y=b+ -60
Fn14159(m,Y,Y,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Z=b+ -60
aa=b+ -44
h= *_i32(a,uint32(Z))
ab= *_i32(a,uint32(aa))
if ab<h{goto w
}
if h<ab{goto x
}
if 0<h{goto y
}
z:e=0
d:ai=base.B2i32(e==0)
if f<=u{i=ai
goto c
}
if e!=0{u=u+1
goto u
}
i=ai
c:Fn31597(m,b+-44)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn31597(m,b+-60)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
m.G0=c- -64
return i
i:f=0
goto m
k:q=B
C=A
A:D=q&15
am= *_i32(a,uint32(D<<2)+uint32(_consts[100]))
E=am+C
if D==0{q=int32(uint32(q)>>4)
C=E
goto A
}
F=E
goto l
n:l=b+ -60
r=0
*_i32(a,uint32(l))=r
*_i32(a,uint32(l)+8)=r
G= *_i32(a,uint32(l)+4)
if G<=r{goto h
}
H=G<<2
if H==0{goto h
}
an= *_i32(a,uint32(l)+12)
base.MemoryFill(m,an,int32(0),H)
h:goto g
o:as= *_i32(a,uint32(c)+16)
at= *_i32(a,uint32(as))
if at==1{i=K
goto c
}
goto p
q:d=1
goto b
r:d= -1
goto b
s:P=g<<2-4
au= *_i32(a,uint32(L)+12)
av= *_i32(a,uint32(N)+12)
s=P+au
t=av+P
Q=g
B:R= *_i32(a,uint32(s))
S= *_i32(a,uint32(t))
if uint32(S)<uint32(R){goto C
}
if uint32(R)<uint32(S){goto D
}
T=4
U=Q-1
if U!=0{s=s-T
t=t-T
Q=U
goto B
}
goto t
C:d=1
goto b
D:d= -1
goto b
v:if X!= -2{goto e
}
Fn14149(m,9722699)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:e=1
goto d
x:e= -1
goto d
y:ac=h<<2-4
aA= *_i32(a,uint32(Z)+12)
aB= *_i32(a,uint32(aa)+12)
v=ac+aA
w=aB+ac
ad=h
E:ae= *_i32(a,uint32(v))
af= *_i32(a,uint32(w))
if uint32(af)<uint32(ae){goto F
}
if uint32(ae)<uint32(af){goto G
}
ag=4
ah=ad-1
if ah!=0{v=v-ag
w=w-ag
ad=ah
goto E
}
goto z
F:e=1
goto d
G:e= -1
goto d
}
func Fn14677(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,Q,R,c,S,e,x,h,i,T,y,U,j,z,f,k int32
var V,A,W,l,n,B,C,D,X,Y,o,Z,aa,p,b,E int32
var ab,F,q,r,s,g,G,ac,ad,ae,t,H,I,u,J,v int32
var af,ag,K,d,L,N,ah,ai,aj,ak,O,al,am,an,ao,P int32
var ap,aq,ar int32
w=0
Q=Fn14678(m,l0,w,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=Fn14678(m,l0,Q,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if c!=0{goto e
}
C=1
f:D= *_i32(a,uint32(l0)+uint32(_consts[101]))
X= *_i32(a,uint32(D))
Y= *_i32(a,uint32(X))
o=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,D,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=0
*_u8(a,uint32(o))=uint8(aa)
if c!=0{goto g
}
h:return o
a:return 0
e:e=c
x=w
i:h= *_i32(a,uint32(e))
i=0
if h==i{j=i
goto b
}
T=int32(*_u8(a,uint32(h)))
if T==0{j=i
goto b
}
y=1
U=Fn37997(m,h+y)
a=m.M
j=U+y
b:z=j+x+2
f= *_i32(a,uint32(e)+4)
if f!=0{goto j
}
n=z
k:B= *_i32(a,uint32(e)+8)
if B!=0{e=B
x=n
goto i
}
C=n+1
goto f
j:k=0
if f==k{l=k
goto c
}
V=int32(*_u8(a,uint32(f)))
if V==0{l=k
goto c
}
A=1
W=Fn37997(m,f+A)
a=m.M
l=W+A
c:n=l+z+2
goto k
g:p=o
b=c
l:E=1
ab= *_i32(a,uint32(b))
F=p-E
q=ab
r=p+E
m:s=1
g=F+s
G=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(g))=uint8(G)
if G!=0{F=g
q=q+s
r=r+s
goto m
}
ac= *_i32(a,uint32(b)+4)
if ac==0{goto n
}
ad=8250
*_u16(a,uint32(g))=uint16(ad)
ae= *_i32(a,uint32(b)+4)
t=ae
H=r
o:I=1
u=H+I
J=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(u))=uint8(J)
if J!=0{t=t+I
H=u
goto o
}
v=u
p:af= *_i32(a,uint32(b)+8)
if af!=0{goto q
}
d:d=c
r:L= *_i32(a,uint32(d)+8)
N= *_i32(a,uint32(l0)+uint32(_consts[101]))
ah= *_i32(a,uint32(d))
ai= *_i32(a,uint32(N))
aj= *_i32(a,uint32(ai)+8)
m.T0[aj].(func(*base.Module,int32,int32))(m,N,ah)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
O= *_i32(a,uint32(l0)+uint32(_consts[101]))
al= *_i32(a,uint32(d)+4)
am= *_i32(a,uint32(O))
an= *_i32(a,uint32(am)+8)
m.T0[an].(func(*base.Module,int32,int32))(m,O,al)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
P= *_i32(a,uint32(l0)+uint32(_consts[101]))
ap= *_i32(a,uint32(P))
aq= *_i32(a,uint32(ap)+8)
m.T0[aq].(func(*base.Module,int32,int32))(m,P,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if L!=0{d=L
goto r
}
goto h
n:v=g
goto p
q:ag=8251
*_u16(a,uint32(v))=uint16(ag)
K= *_i32(a,uint32(b)+8)
if K!=0{p=v+2
b=K
goto l
}
goto d
goto d
}
func Fn14773(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,h,y,z,A,i,b,j,B,C,k,g,D,E int32
var F,l,c,n,G,H,o,I,J,K,p,d,q,L,N,r int32
var O,P,Q,s,e,t,R,S,u,f,T int32
v=m.G0
w=m.G4
if v-w<65536{goto e
}
x=m.G0
m.G0=x-32
h= *(*int32)(unsafe.Add(a,_consts[102]))
y= *_i32(a,uint32(h))
z=m.T0[y].(func(*base.Module,int32)int32)(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i= *_i32(a,uint32(h)+12)
if i!=0{goto f
}
g:g= *(*int32)(unsafe.Add(a,_consts[103]))
if g==0{goto c
}
D= *_i32(a,uint32(g))
E=m.T0[D].(func(*base.Module,int32)int32)(m,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l= *_i32(a,uint32(g)+12)
if l==0{goto c
}
c=g+24
n=l
h:G= *_i32(a,uint32(c-20))
if l0==G{goto i
}
j:o= *_i32(a,uint32(c))
if o!=0{c=c+12
n=o
goto h
}
c:I= *(*int32)(unsafe.Add(a,_consts[104]))
J=m.T0[I].(func(*base.Module,int32)int32)(m,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[105]))
if p!=0{goto k
}
l:O= *(*int32)(unsafe.Add(a,_consts[104]))
P=m.T0[O].(func(*base.Module,int32)int32)(m,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[105]))
if s!=0{goto m
}
n:f=0
b:T=m.G0
m.G0=T+32
return f
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:b=h+24
j=i
o:B= *_i32(a,uint32(b-20))
if l0==B{goto p
}
q:k= *_i32(a,uint32(b))
if k!=0{b=b+12
j=k
goto o
}
goto g
p:C= *_i32(a,uint32(b-16))
if C==z{f=j
goto b
}
goto q
i:H= *_i32(a,uint32(c-16))
if H==E{f=n
goto b
}
goto j
k:d=27887684
q=p
r:L= *_i32(a,uint32(d-20))
if l0==L{goto s
}
t:r= *_i32(a,uint32(d))
if r!=0{d=d+12
q=r
goto r
}
goto l
s:N= *_i32(a,uint32(d-16))
if N==J{f=q
goto b
}
goto t
m:e=27887684
t=s
u:R= *_i32(a,uint32(e-20))
if l0==R{goto v
}
d:u= *_i32(a,uint32(e))
if u!=0{e=e+12
t=u
goto u
}
goto n
v:S= *_i32(a,uint32(e-16))
if S==P{f=t
goto b
}
goto d
goto d
}
func Fn14822(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,f,k,p,q,r,l,i,s,t,u,v,w,b,g,E int32
var F,x,c,n,G,H,y,o,z,h,j,d,A,I,J,K int32
var L,B,C,e int32
if l1==1{goto b
}
D=int32(*_u8(a,uint32(l0)))
f=l1&15
if f!=0{goto e
}
h=0
f:if uint32(l1)<16{goto b
}
j=D*16843009
d=l0+f
A=l1& -16
g:I= *_i32(a,uint32(d))
if I!=j{e=h
goto a
}
J= *_i32(a,uint32(d+4))
if J!=j{e=h
goto a
}
K= *_i32(a,uint32(d+8))
if K!=j{e=h
goto a
}
L= *_i32(a,uint32(d+12))
if L!=j{e=h
goto a
}
B=16
C=A-B
if C!=0{d=d+B
A=C
goto g
}
b:e=1
a:return e
e:k=l0+f
p=l0+1
if 5<=uint32(f){goto h
}
b=p
g=l0
i:if uint32(k-1)<=uint32(b){c=b
n=g
goto c
}
E=int32(*_u16(a,uint32(g)))
F=int32(*_u16(a,uint32(b)))
if E!=F{c=b
n=g
goto c
}
x=2
c=b+x
n=g+x
c:if uint32(c)<uint32(k){goto j
}
y=c
k:o=y-p
d:z=0
if o!=f-1{e=z
goto a
}
h=z
goto f
l:o=int32(uint32(base.I32_ctz(q^r))>>3)
goto d
h:q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l0)+1)
if q!=r{goto l
}
l=0
m:i=l0+l
s=i+5
if uint32(k-3)<=uint32(s){goto n
}
t=4
u=l+t
v= *_i32(a,uint32(i+t))
w= *_i32(a,uint32(s))
if v==w{l=u
goto m
}
o=int32(uint32(base.I32_ctz(v^w))>>3)+u
goto d
n:b=i+5
g=i+4
goto i
j:G=int32(*_u8(a,uint32(n)))
H=int32(*_u8(a,uint32(c)))
y=c+base.B2i32(G==H)
goto k
}
func Fn14907(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,f,g,h,D,o,i,j,k,E,p,F,q,r,s int32
var c,t,l,u,G,v,w,e,x,H,y,z,A,I,B int32
var n,J,K,C,L int64
d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+28)
f=d+b
if uint32(f)<=uint32(l1){g=l1-d
if uint32(g)<=uint32(b){}else{h= -1
D= *_i32(a,uint32(l0)+188)
o=1
i=int32(int64(h<<(uint(D-o)%32))^int64(h))
j= *_i32(a,uint32(l0)+100)
k= *_i32(a,uint32(l0)+92)
E= *_i32(a,uint32(l0)+192)
n=base.I64_extend_i32_u(64-E)
if(l1-f)&o!=0{J= *_i64(a,uint32(f))
p=k+base.I32_wrap_i64(int64(uint64(J*-3523014627271114752)>>(uint(n)%64)))<<2
F= *_i32(a,uint32(p))
*_i32(a,uint32(p))=b
q=j+b&i<<3
r=1
*_i32(a,uint32(q)+4)=r
*_i32(a,uint32(q))=F
s=b+r
}else{s=b
}
if b^h+l1==d{}else{c=s
for{t=c+d
K= *_i64(a,uint32(t))
C= -3523014627271114752
l=2
u=k+base.I32_wrap_i64(int64(uint64(K*C)>>(uint(n)%64)))<<(uint(l)%32)
G= *_i32(a,uint32(u))
*_i32(a,uint32(u))=c
v=3
w=j+c&i<<(uint(v)%32)
e=1
*_i32(a,uint32(w)+4)=e
*_i32(a,uint32(w))=G
L= *_i64(a,uint32(t+e))
x=k+base.I32_wrap_i64(int64(uint64(L*C)>>(uint(n)%64)))<<(uint(l)%32)
H= *_i32(a,uint32(x))
y=c+e
*_i32(a,uint32(x))=y
z=j+i&y<<(uint(v)%32)
*_i32(a,uint32(z))=H
*_i32(a,uint32(z)+4)=e
A=c+l
if uint32(A)<uint32(g){c=A
continue
}
break
break
}
}
}
*_i32(a,uint32(l0)+28)=g
I=Fn14935(m,l0,l1,l2,l3,5,0)
a=m.M
B=I
}else{B=0
}
return B
}
func Fn14908(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,f,g,h,D,o,i,j,k,E,p,F,q,r,s int32
var c,t,l,u,G,v,w,e,x,H,y,z,A,I,B int32
var n,J,K,C,L int64
d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+28)
f=d+b
if uint32(f)<=uint32(l1){g=l1-d
if uint32(g)<=uint32(b){}else{h= -1
D= *_i32(a,uint32(l0)+188)
o=1
i=int32(int64(h<<(uint(D-o)%32))^int64(h))
j= *_i32(a,uint32(l0)+100)
k= *_i32(a,uint32(l0)+92)
E= *_i32(a,uint32(l0)+192)
n=base.I64_extend_i32_u(64-E)
if(l1-f)&o!=0{J= *_i64(a,uint32(f))
p=k+base.I32_wrap_i64(int64(uint64(J*-3523014627193847808)>>(uint(n)%64)))<<2
F= *_i32(a,uint32(p))
*_i32(a,uint32(p))=b
q=j+b&i<<3
r=1
*_i32(a,uint32(q)+4)=r
*_i32(a,uint32(q))=F
s=b+r
}else{s=b
}
if b^h+l1==d{}else{c=s
for{t=c+d
K= *_i64(a,uint32(t))
C= -3523014627193847808
l=2
u=k+base.I32_wrap_i64(int64(uint64(K*C)>>(uint(n)%64)))<<(uint(l)%32)
G= *_i32(a,uint32(u))
*_i32(a,uint32(u))=c
v=3
w=j+c&i<<(uint(v)%32)
e=1
*_i32(a,uint32(w)+4)=e
*_i32(a,uint32(w))=G
L= *_i64(a,uint32(t+e))
x=k+base.I32_wrap_i64(int64(uint64(L*C)>>(uint(n)%64)))<<(uint(l)%32)
H= *_i32(a,uint32(x))
y=c+e
*_i32(a,uint32(x))=y
z=j+i&y<<(uint(v)%32)
*_i32(a,uint32(z))=H
*_i32(a,uint32(z)+4)=e
A=c+l
if uint32(A)<uint32(g){c=A
continue
}
break
break
}
}
}
*_i32(a,uint32(l0)+28)=g
I=Fn14935(m,l0,l1,l2,l3,6,0)
a=m.M
B=I
}else{B=0
}
return B
}
func Fn14911(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,f,g,h,D,o,i,j,k,E,p,F,q,r,s int32
var c,t,l,u,G,v,w,e,x,H,y,z,A,I,B int32
var n,J,K,C,L int64
d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+28)
f=d+b
if uint32(f)<=uint32(l1){g=l1-d
if uint32(g)<=uint32(b){}else{h= -1
D= *_i32(a,uint32(l0)+188)
o=1
i=int32(int64(h<<(uint(D-o)%32))^int64(h))
j= *_i32(a,uint32(l0)+100)
k= *_i32(a,uint32(l0)+92)
E= *_i32(a,uint32(l0)+192)
n=base.I64_extend_i32_u(64-E)
if(l1-f)&o!=0{J= *_i64(a,uint32(f))
p=k+base.I32_wrap_i64(int64(uint64(J*-3523014627271114752)>>(uint(n)%64)))<<2
F= *_i32(a,uint32(p))
*_i32(a,uint32(p))=b
q=j+b&i<<3
r=1
*_i32(a,uint32(q)+4)=r
*_i32(a,uint32(q))=F
s=b+r
}else{s=b
}
if b^h+l1==d{}else{c=s
for{t=c+d
K= *_i64(a,uint32(t))
C= -3523014627271114752
l=2
u=k+base.I32_wrap_i64(int64(uint64(K*C)>>(uint(n)%64)))<<(uint(l)%32)
G= *_i32(a,uint32(u))
*_i32(a,uint32(u))=c
v=3
w=j+c&i<<(uint(v)%32)
e=1
*_i32(a,uint32(w)+4)=e
*_i32(a,uint32(w))=G
L= *_i64(a,uint32(t+e))
x=k+base.I32_wrap_i64(int64(uint64(L*C)>>(uint(n)%64)))<<(uint(l)%32)
H= *_i32(a,uint32(x))
y=c+e
*_i32(a,uint32(x))=y
z=j+i&y<<(uint(v)%32)
*_i32(a,uint32(z))=H
*_i32(a,uint32(z)+4)=e
A=c+l
if uint32(A)<uint32(g){c=A
continue
}
break
break
}
}
}
*_i32(a,uint32(l0)+28)=g
I=Fn14935(m,l0,l1,l2,l3,5,2)
a=m.M
B=I
}else{B=0
}
return B
}
func Fn14912(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,f,g,h,D,o,i,j,k,E,p,F,q,r,s int32
var c,t,l,u,G,v,w,e,x,H,y,z,A,I,B int32
var n,J,K,C,L int64
d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+28)
f=d+b
if uint32(f)<=uint32(l1){g=l1-d
if uint32(g)<=uint32(b){}else{h= -1
D= *_i32(a,uint32(l0)+188)
o=1
i=int32(int64(h<<(uint(D-o)%32))^int64(h))
j= *_i32(a,uint32(l0)+100)
k= *_i32(a,uint32(l0)+92)
E= *_i32(a,uint32(l0)+192)
n=base.I64_extend_i32_u(64-E)
if(l1-f)&o!=0{J= *_i64(a,uint32(f))
p=k+base.I32_wrap_i64(int64(uint64(J*-3523014627193847808)>>(uint(n)%64)))<<2
F= *_i32(a,uint32(p))
*_i32(a,uint32(p))=b
q=j+b&i<<3
r=1
*_i32(a,uint32(q)+4)=r
*_i32(a,uint32(q))=F
s=b+r
}else{s=b
}
if b^h+l1==d{}else{c=s
for{t=c+d
K= *_i64(a,uint32(t))
C= -3523014627193847808
l=2
u=k+base.I32_wrap_i64(int64(uint64(K*C)>>(uint(n)%64)))<<(uint(l)%32)
G= *_i32(a,uint32(u))
*_i32(a,uint32(u))=c
v=3
w=j+c&i<<(uint(v)%32)
e=1
*_i32(a,uint32(w)+4)=e
*_i32(a,uint32(w))=G
L= *_i64(a,uint32(t+e))
x=k+base.I32_wrap_i64(int64(uint64(L*C)>>(uint(n)%64)))<<(uint(l)%32)
H= *_i32(a,uint32(x))
y=c+e
*_i32(a,uint32(x))=y
z=j+i&y<<(uint(v)%32)
*_i32(a,uint32(z))=H
*_i32(a,uint32(z)+4)=e
A=c+l
if uint32(A)<uint32(g){c=A
continue
}
break
break
}
}
}
*_i32(a,uint32(l0)+28)=g
I=Fn14935(m,l0,l1,l2,l3,6,2)
a=m.M
B=I
}else{B=0
}
return B
}
func Fn14933(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,f,g,h,D,o,i,j,k,E,p,F,q,r,s int32
var c,t,l,u,G,v,w,e,x,H,y,z,A,I,B int32
var n,J,K,C,L int64
d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+28)
f=d+b
if uint32(f)<=uint32(l1){g=l1-d
if uint32(g)<=uint32(b){}else{h= -1
D= *_i32(a,uint32(l0)+188)
o=1
i=int32(int64(h<<(uint(D-o)%32))^int64(h))
j= *_i32(a,uint32(l0)+100)
k= *_i32(a,uint32(l0)+92)
E= *_i32(a,uint32(l0)+192)
n=base.I64_extend_i32_u(64-E)
if(l1-f)&o!=0{J= *_i64(a,uint32(f))
p=k+base.I32_wrap_i64(int64(uint64(J*-3523014627271114752)>>(uint(n)%64)))<<2
F= *_i32(a,uint32(p))
*_i32(a,uint32(p))=b
q=j+b&i<<3
r=1
*_i32(a,uint32(q)+4)=r
*_i32(a,uint32(q))=F
s=b+r
}else{s=b
}
if b^h+l1==d{}else{c=s
for{t=c+d
K= *_i64(a,uint32(t))
C= -3523014627271114752
l=2
u=k+base.I32_wrap_i64(int64(uint64(K*C)>>(uint(n)%64)))<<(uint(l)%32)
G= *_i32(a,uint32(u))
*_i32(a,uint32(u))=c
v=3
w=j+c&i<<(uint(v)%32)
e=1
*_i32(a,uint32(w)+4)=e
*_i32(a,uint32(w))=G
L= *_i64(a,uint32(t+e))
x=k+base.I32_wrap_i64(int64(uint64(L*C)>>(uint(n)%64)))<<(uint(l)%32)
H= *_i32(a,uint32(x))
y=c+e
*_i32(a,uint32(x))=y
z=j+i&y<<(uint(v)%32)
*_i32(a,uint32(z))=H
*_i32(a,uint32(z)+4)=e
A=c+l
if uint32(A)<uint32(g){c=A
continue
}
break
break
}
}
}
*_i32(a,uint32(l0)+28)=g
I=Fn14935(m,l0,l1,l2,l3,5,1)
a=m.M
B=I
}else{B=0
}
return B
}
func Fn14934(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,f,g,h,D,o,i,j,k,E,p,F,q,r,s int32
var c,t,l,u,G,v,w,e,x,H,y,z,A,I,B int32
var n,J,K,C,L int64
d= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+28)
f=d+b
if uint32(f)<=uint32(l1){g=l1-d
if uint32(g)<=uint32(b){}else{h= -1
D= *_i32(a,uint32(l0)+188)
o=1
i=int32(int64(h<<(uint(D-o)%32))^int64(h))
j= *_i32(a,uint32(l0)+100)
k= *_i32(a,uint32(l0)+92)
E= *_i32(a,uint32(l0)+192)
n=base.I64_extend_i32_u(64-E)
if(l1-f)&o!=0{J= *_i64(a,uint32(f))
p=k+base.I32_wrap_i64(int64(uint64(J*-3523014627193847808)>>(uint(n)%64)))<<2
F= *_i32(a,uint32(p))
*_i32(a,uint32(p))=b
q=j+b&i<<3
r=1
*_i32(a,uint32(q)+4)=r
*_i32(a,uint32(q))=F
s=b+r
}else{s=b
}
if b^h+l1==d{}else{c=s
for{t=c+d
K= *_i64(a,uint32(t))
C= -3523014627193847808
l=2
u=k+base.I32_wrap_i64(int64(uint64(K*C)>>(uint(n)%64)))<<(uint(l)%32)
G= *_i32(a,uint32(u))
*_i32(a,uint32(u))=c
v=3
w=j+c&i<<(uint(v)%32)
e=1
*_i32(a,uint32(w)+4)=e
*_i32(a,uint32(w))=G
L= *_i64(a,uint32(t+e))
x=k+base.I32_wrap_i64(int64(uint64(L*C)>>(uint(n)%64)))<<(uint(l)%32)
H= *_i32(a,uint32(x))
y=c+e
*_i32(a,uint32(x))=y
z=j+i&y<<(uint(v)%32)
*_i32(a,uint32(z))=H
*_i32(a,uint32(z)+4)=e
A=c+l
if uint32(A)<uint32(g){c=A
continue
}
break
break
}
}
}
*_i32(a,uint32(l0)+28)=g
I=Fn14935(m,l0,l1,l2,l3,6,1)
a=m.M
B=I
}else{B=0
}
return B
}
func Fn16106(m*base.Module,l0 int32)int32{a:=m.M
var g,x,f,c,o,y,z,h,A,i,B,p,C,D,j,E int32
var k,F,q,G,r,H,s,t,I,J,u,K,l,L,n,N int32
var O,d,P,Q,R,S,T,U,v,V,w,W,e,X,Y,b int32
_,_,_=P,S,X
g=0
x=m.G0
f=x-32
m.G0=f
c= -1
if l0==g{b=c
goto a
}
o= *_i32(a,uint32(l0)+4)
if o==0{goto e
}
y= *_i32(a,uint32(o))
z= *_i32(a,uint32(y))
h=z
f:if h==0{l=g
goto c
}
if h==0{goto g
}
A= *_i32(a,uint32(h)+8)
i=A
h:if i==0{l=g
goto c
}
B= *_i32(a,uint32(i)+4)
switch B{case 0,3,4,5:l=g
goto c
case 1:s=g
goto d
case 2:goto i
case 6:goto j
default:b=c
}
a:m.G0=f+32
return b
j:W= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(f)+16)=9830851
e=0
X=Fn15158(m,e,e,e,W,e,25,1,3,e,e,e,e,e,8635152,f+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
b=c
goto a
c:L= *(*int32)(unsafe.Add(a,_consts[106]))
n=m.T0[L].(func(*base.Module,int32)int32)(m,8)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if n==0{goto k
}
*_i64(a,uint32(n))=25769803776
R= *_i32(a,uint32(l0)+4)
S=Fn15480(m,R,n)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
U= *_i32(a,uint32(l0))
v=Fn15573(m,U,9165883)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if v<0{goto l
}
w=v+l
m:b=w
goto a
e:h=0
goto f
g:i=0
goto h
d:t=Fn16093(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if t<0{b=c
goto a
}
J= *_i32(a,uint32(l0))
u=Fn15573(m,J,9358281)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if u<0{b=c
goto a
}
*_i32(a,uint32(i)+4)=3
l=t+s+u
goto c
i:p= *_i32(a,uint32(l0)+4)
if p==0{goto n
}
C= *_i32(a,uint32(p))
D= *_i32(a,uint32(C))
j=D
o:if j==0{b=c
goto a
}
if j==0{goto p
}
E= *_i32(a,uint32(j)+8)
k=E
q:if k==0{b=c
goto a
}
F= *_i32(a,uint32(k)+4)
if F!=2{b=c
goto a
}
q=1
*_i32(a,uint32(k)+4)=q
G= *_i32(a,uint32(l0))
r=Fn15539(m,G,q,l0+28)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if r<0{b=c
goto a
}
s=r
goto d
n:j=0
goto o
p:k=0
goto q
b:return 0
k:O= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(f))=9830742
d=0
P=Fn15158(m,d,d,d,O,d,25,2,3,d,d,d,d,d,8635152,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
b=c
goto a
l:w= -1
goto m
}
func Fn16519(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,l,J,s,t,d,c,e,u,K,b,v,i,L,N,O int32
var P,Q,R,w,j,x,S,T,U,V,y,n,W,z,o,A int32
var X,f,B,g,p,C,D,q,E,F,G,H,I,k int32
var r,Y,Z int64
h=0
if l0==h{k=h
goto a
}
l=1
if l1== -1{goto f
}
J=int32(*_u8(a,uint32(l0)))
switch J-43{case 0:goto g
default:d=l0
c=l1
e=l
case 2:goto h
}
b:u= *_i32(a,uint32(l2)+52)
if u==0{k=h
goto a
}
K= *_i32(a,uint32(l2)+48)
b=K
v=h
i=u
i:L= *_i32(a,uint32(l2))
N= *_i32(a,uint32(b+8))
if L&N&12==0{f=i
goto c
}
if base.B2i32(c!= -1)==0{goto j
}
Q= *_i32(a,uint32(b+4))
if Q!=c{f=i
goto c
}
R= *_i32(a,uint32(b))
w=0
if c==w{goto k
}
j=w
l:x=R+j
S=int32(*_i8(a,uint32(x)))
T=Fn18778(m,S)
a=m.M
U=int32(*_i8(a,uint32(d+j)))
V=Fn18778(m,U)
a=m.M
y=T-V
if y!=0{o=y
goto d
}
n=0
W=int32(*_u8(a,uint32(x)))
if W==n{o=n
goto d
}
z=j+1
if uint32(z)<uint32(c){j=z
goto l
}
o=n
d:A=o
m:if A==0{goto e
}
X= *_i32(a,uint32(l2)+52)
f=X
c:B=v+1
if uint32(B)<uint32(f){b=b+24
v=B
i=f
goto i
}
return 0
a:return k
f:d=l0
c= -1
e=l
goto b
h:t=1
d=l0+t
c=l1-t
e=0
goto b
g:s=1
d=l0+s
c=l1-s
e=l
goto b
e:g= *_i32(a,uint32(l2)+20)
if g==0{goto n
}
r= *_i64(a,uint32(b+16))
p=1
C= *_i32(a,uint32(b+8))
D=C&p
q=C&3840
if q!=0{goto o
}
if D!=e{goto p
}
Z= *_i64(a,uint32(g))
*_i64(a,uint32(g))=Z&(r^ -1)
k=p
goto a
j:O= *_i32(a,uint32(b))
P=Fn37990(m,O,d)
a=m.M
if P!=0{f=i
goto c
}
goto e
k:A=0
goto m
n:return 1
o:if q==256{goto q
}
if q!=512{k=p
goto a
}
E=36
r:F= *_i32(a,uint32(E+l2))
G= *_i32(a,uint32(F))
H=base.I32_wrap_i64(r)
if D==e{goto s
}
I=G|H
t: *_i32(a,uint32(F))=I
return 1
q:E=32
goto r
s:I=G&(H^ -1)
goto t
p:Y= *_i64(a,uint32(g))
*_i64(a,uint32(g))=Y|r
return 1
}
func Fn16637(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,v,c,i,j,w,x,k,y,z,g,A,B,C,l,D int32
var E,F,G,H,n,I,o,J,K,e,L,N,p,q,r,O int32
var P,Q,R,h,S,d,s,T,t,U,V,W,u,b int32
_,_=B,F
f=0
v=m.G0
c=v-16
m.G0=c
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l1)+12)
if j!=0{goto e
}
k=f
f:y= *_i32(a,uint32(i))
z= *_i32(a,uint32(i)+672)
g=Fn17984(m)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if g==0{n= -1
goto g
}
B=Fn17932(m)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
l=0
D=Fn18447(m,g,l,k,y,z,l3,l)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F=Fn17933(m)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
Fn17985(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
n=D
g:if n<=0{b=f
goto a
}
I= *_i32(a,uint32(l0)+60)
if I!=0{goto h
}
o=2280
i:J=int32(*_u8(a,uint32(l0+o)))
if J==2{goto d
}
if l2==0{b=f
goto a
}
K= *_i32(a,uint32(l0)+728)
if K==0{b=1
goto a
}
e=0
L=Fn19873(m,l2,c+12,c+8,e,e)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L==0{b=e
goto a
}
p= *_i32(a,uint32(l0)+736)
if p==0{b=e
goto a
}
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(q)+960)
if r==0{b=e
goto a
}
O= *_i32(a,uint32(l0)+728)
P= *_i32(a,uint32(c)+8)
Q= *_i32(a,uint32(c)+12)
R= *_i32(a,uint32(q)+968)
h=0
j:S=int32(*_u16(a,uint32(O+h<<1)))
d=R+20
s=r
k:T=int32(*_u16(a,uint32(d-12)))
if S!=T{goto l
}
U= *_i32(a,uint32(d+16))
if U==0{goto c
}
V= *_i32(a,uint32(d-8))
if Q!=V{goto c
}
W= *_i32(a,uint32(d))
if P==W{goto d
}
c:u=h+1
if u!=p{h=u
goto j
}
b=0
a:m.G0=c+16
return b
e:w=Fn19057(m,j)
a=m.M
x=m.ExcPending
if x==0{k=w
goto f
}
b:return 0
d:b=1
goto a
h:o=2282
goto i
l:t=s-1
if t!=0{d=d+60
s=t
goto k
}
goto c
goto c
}
func Fn16653(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,p,b,q,r,k,s,f,c,t,u,v,l,w,x,y int32
var z,A,n,h,B,C,i,D,E,F,d,G,H,I,J,K int32
var o,L,N,g,O,P,Q,j int32
e=0
p=m.G0
b=p-176
m.G0=b
q= *_i32(a,uint32(l0)+4)
r=Fn16340(m,l0)
a=m.M
k=r&255
if uint32(k)<=14{goto d
}
f=e
e: *_i32(a,uint32(b)+12)=b+16
c=Fn18082(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c<=0{goto f
}
x= *_i32(a,uint32(l0)+668)
y= *_i32(a,uint32(l0)+676)
z= *_i32(a,uint32(l0)+672)
A= *_i32(a,uint32(l0)+60)
if A==l1{goto g
}
n=1528
h:h=l0+n
B=Fn16652(m,l0,f,x,y,z,h,0,24122272,11,b+48,b+112,b+44,b+12,b+40,b+36)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i= *_i32(a,uint32(b)+12)
if B==0{g=e
goto b
}
if c!=0{goto i
}
j:D= *_i32(a,uint32(l0)+36)
E= *_i32(a,uint32(b)+44)
F= *_i32(a,uint32(b)+40)
d=0
G= *_i32(a,uint32(l0)+668)
H= *_i32(a,uint32(b)+36)
I=Fn16668(m,l0,D,base.B2i32(l1!=0),3,h,c,b+112,E,i,F,d,d,G,H,d,d,d,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{g=e
goto b
}
K= *_i32(a,uint32(l0)+60)
if K==l1{goto k
}
o=9242710
l:L=Fn16505(m,l0,o,b+48,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=base.B2i32(L!=0)
b:Fn18832(m,b+112,64)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn18832(m,b+48,64)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if i==b+16{j=g
goto c
}
Fn18829(m,i,9133211,852)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j=g
c:m.G0=b+176
return j
d:s= *_i32(a,uint32(q+k<<2)+840)
f=s
goto e
a:return 0
f:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9133211,808,8413885)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l=0
Fn16899(m,l0,80,786691,l,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=e
goto c
g:n=1592
goto h
i:base.MemoryCopy(m,h,b+48,c)
goto j
k:o=9242734
goto l
}
func Fn16791(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,l,n,o,d,p,e,q,r,s,t,u,v,f,w,x int32
var y,z,A,g,B,C,D,E,F,G,h,H,I,J,K,i int32
var L,N,O,P,Q,j,R,S,T,U,V,W,X,c,Y,b int32
k= *_i32(a,uint32(l0)+2608)
if k==0{goto i
}
if l2!=128{goto c
}
I= *_i32(a,uint32(l0)+60)
if I!=0{goto c
}
J= *_i32(a,uint32(l0)+2284)
if J==0{goto c
}
K= *_i32(a,uint32(l0)+2436)
if K!=0{goto c
}
i=Fn16749(m,l0,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
switch i{case 0:b=i
goto b
case 1:goto g
default:}
c:N=Fn18870(m,l1,65281,2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto e
}
P=Fn18859(m,l1,2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto e
}
j=1
R= *_i32(a,uint32(l0)+828)
S=Fn18873(m,l1,l0+764,R,j)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto e
}
U=Fn18860(m,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{b=j
goto b
}
e:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9121362,75,8894589)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=0
Fn16899(m,l0,80,786691,c,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b=c
b:return b
g:return 1
i:l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l)+116)
o=int32(*_u8(a,uint32(n)+40))
if o&8!=0{goto h
}
d=2
p= *_i32(a,uint32(l0)+2020)
if 771<p{b=d
goto b
}
e=0
q=Fn16383(m,l0,9,e,769,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto h
}
s= *_i32(a,uint32(l0)+2020)
if s<770{b=d
goto b
}
h:if l2!=128{goto d
}
t= *_i32(a,uint32(l0)+60)
if t!=0{goto d
}
u= *_i32(a,uint32(l0)+2284)
if u==0{goto d
}
v= *_i32(a,uint32(l0)+2436)
if v!=0{goto d
}
f=Fn16749(m,l0,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
switch f{case 0:b=f
goto b
case 1:goto g
default:}
d:x=Fn18870(m,l1,65281,2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto f
}
z=Fn18859(m,l1,2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto f
}
g=1
B=Fn18870(m,l1,0,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto f
}
D=Fn18860(m,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{b=g
goto b
}
f:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9121362,58,8894589)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=0
Fn16899(m,l0,80,786691,h,h)
a=m.M
H=m.ExcPending
if H==0{return 0
}
a:return 0
}
func Fn16810(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,f,s,b,t,u,j,v,w,k,x,l,y,c,n,z int32
var o,p,A,B,C,D,E,q,r,F,G,g,h,H,I,i int32
var J,K,L,N,O,e int32
d=l2
f=0
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+12)=f
t= *_i32(a,uint32(l0)+640)
if uint32(l3)<uint32(t){goto e
}
l=Fn16344(m,l0,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if l==0{e=f
goto b
}
c=l
f:n=Fn18596(m,c,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if n==0{goto g
}
o=786691
p=826
A=Fn18870(m,l1,base.I64_extend_i32_u(d),2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{g=p
h=o
goto c
}
C= *_i32(a,uint32(b)+12)
D=Fn18873(m,l1,C,n,2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{g=p
h=o
goto c
}
if l3==0{goto h
}
i:q=1
*_u16(a,uint32(l0+l3<<(uint(q)%32))+632)=uint16(d)
*_i32(a,uint32(l0+l3<<2)+616)=c
r= *_i32(a,uint32(l0)+640)
if uint32(r)<=uint32(l3){goto j
}
k:F= *_i32(a,uint32(b)+12)
Fn18829(m,F,9121362,841)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=q
b:m.G0=b+16
return e
e:u= *_i32(a,uint32(l0)+1856)
if u==1{goto l
}
m:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9121362,800,8914270)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k=0
Fn16899(m,l0,80,786691,k,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=f
goto b
l:j= *_i32(a,uint32(l0+l3<<2)+616)
if j!=0{c=j
goto f
}
goto m
a:return 0
c:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9121362,g,8914270)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
i=0
Fn16899(m,l0,80,h,i,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0+l3<<2)+616)
if K!=c{goto n
}
d:N= *_i32(a,uint32(b)+12)
Fn18829(m,N,9121362,846)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e=i
goto b
g:g=819
h=524304
goto c
h: *_u16(a,uint32(l0)+930)=uint16(d)
*_i32(a,uint32(l0)+612)=c
goto i
j: *_i32(a,uint32(l0)+640)=r+1
goto k
n:Fn18570(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
goto d
}
func Fn17185(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,c,b,n,E,F,G,H,o,I,J,p,e,d,K,L int32
var N,q,r,O,P,Q,R,s,S,T,U,f,i,V,t,u int32
var v,j,w,k,x,W,y,X,Y,g,Z,z,A,B,C,l int32
var h int32
_=T
D=m.G0
c=D-16
m.G0=c
b= *_i32(a,uint32(l0)+40)
if b==0{goto b
}
n= *_i32(a,uint32(b))
if n!=0{goto e
}
f:F= *_i32(a,uint32(b)+4)
if F!=0{goto d
}
if l2!=0{goto g
}
h:if l0==0{goto i
}
H= *_i32(a,uint32(l0)+44)
o=H
j:I=Fn17212(m,o,l1,l2,l3)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=I
c:m.G0=c+16
return h
b:h=0
goto c
d:p=0
*_i32(a,uint32(l3))=p
if l2==p{goto k
}
e=l1
d=l2
l:K= *_i32(a,uint32(b)+8)
if K!=0{goto m
}
n:f=0
o:i=int32(*_u8(a,uint32(e+f)))
V=base.B2i32(i==10)
if i==10{u=f
goto p
}
t=f+1
if d!=t{f=t
goto o
}
u=d
p:v=u+V
if v!=0{goto q
}
C=e
l=d
r:if i==10{goto s
}
t:if l!=0{e=C
d=l
goto l
}
h=1
goto c
e:E=int32(*_u8(a,uint32(n)))
if E!=0{goto d
}
goto f
g:G=int32(*_u8(a,uint32(l1+l2-1)))
*_i32(a,uint32(b)+8)=base.B2i32(G==10)
goto h
i:o=0
goto j
a:return 0
k:h=1
goto c
m:L= *_i32(a,uint32(b))
if L!=0{goto u
}
v:if l0==0{goto w
}
R= *_i32(a,uint32(l0)+44)
s=R
x:S= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+4)=9844351
*_i32(a,uint32(c))=S
T=Fn17237(m,s,8605332,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto n
u:if l0==0{goto y
}
N= *_i32(a,uint32(l0)+44)
q=N
z:r= *_i32(a,uint32(b))
O=Fn37997(m,r)
a=m.M
P=Fn17212(m,q,r,O,c+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto b
}
goto v
y:q=0
goto z
w:s=0
goto x
q:j=e
w=d
k=v
A:x=0
*_i32(a,uint32(c)+12)=x
if l0==x{goto B
}
W= *_i32(a,uint32(l0)+44)
y=W
C:X=Fn17212(m,y,j,k,c+12)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto b
}
g= *_i32(a,uint32(c)+12)
Z= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=g+Z
z=w-g
A=j+g
B=k-g
if B!=0{j=A
w=z
k=B
goto A
}
C=A
l=z
goto r
B:y=0
goto C
s: *_i32(a,uint32(b)+8)=1
goto t
}
func Fn17481(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,i,j,f,k,l,n,o,F,G,p,q,H,I,r,J int32
var K,a int32
var g,d,s,t,u,v,w,h,x,y,z,A,B,e,C,D int64
var E int64
b=0
i= *(*int32)(unsafe.Add(c,uint32(l0)+20))
g=base.I64_extend_i32_s(i)+1900
if 9999<uint64(g){a=b
goto a
}
j= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if j<=0{a=b
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(l0)+16))
d=base.I64_extend_i32_s(f)+1
if 12<uint64(d){a=b
goto a
}
k= *(*int32)(unsafe.Add(c,uint32(l0)))
l= *(*int32)(unsafe.Add(c,uint32(l0)+4))
n= *(*int32)(unsafe.Add(c,uint32(l0)+8))
s=int64(1)<<(uint(d)%64)
if s&5546!=0{h=31
goto b
}
if s&2640==0{goto c
}
h=30
b:x=base.I64_extend_i32_s(j)
if uint64(h)<uint64(x){a=b
goto a
}
if 59<k{a=b
goto a
}
if 59<l{a=b
goto a
}
if 23<n{a=b
goto a
}
y=base.I64_extend_i32_s(k)
z=base.I64_extend_i32_s(l)
A=base.I64_extend_i32_s(n)
if y|(z|A)<0{a=b
goto a
}
p=1
if p<f{goto d
}
B=9
e:q=2
H=base.I32_div_u_s((base.I32_wrap_i64(B+d)*153+q)&65535,int32(5))
e=g-base.I64_extend_i32_u(base.B2i32(f<q))
if e<0{goto f
}
C=e
g:I=base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(C)),int32(400))
D=base.I64_extend16_s(base.I64_extend_i32_u(I))
E=D*-400+e
r=base.I32_extend16_s(base.I32_wrap_i64(E))
J=base.I32_div_s(r,int32(4))
K=base.I32_div_s(r,int32(-100))
*(*int64)(unsafe.Add(c,uint32(l1)))=A*3600+z*60+y+(x+base.I64_extend_i32_u(H)+D*146097+E*365+base.I64_extend16_s(base.I64_extend_i32_u(J))+base.I64_extend16_s(base.I64_extend_i32_u(K)))*86400-62162121600
a=p
a:return a
c:if d!=2{a=b
goto a
}
t=28
o=base.I32_wrap_i64(g)&65535
F=base.I32_rem_u_s(o,int32(100))
if F!=0{goto h
}
u=t
i:if i&3!=0{goto j
}
v=u
k:G=base.I32_rem_u_s(o,int32(400))
if G!=0{goto l
}
w=29
m:h=w
goto b
h:u=29
goto i
j:v=t
goto k
l:w=v
goto m
d:B=65533
goto e
f:C=e+65137
goto g
}
func Fn17482(m*base.Module,l0 int64,l1 int32)int32{a:=m.M
var b,c,f,j,d,k,g,l,n,o,p int64
var q,r,s,t,u,v,w,x,e,y,F,G,H,h,I,J int32
var z,A,B,C,D,i,K,E int32
b=0
*_i64(a,uint32(l1)+40)=b
*_i64(a,uint32(l1)+32)=b
*_i64(a,uint32(l1)+24)=b
*_i64(a,uint32(l1)+16)=b
*_i64(a,uint32(l1)+8)=b
*_i64(a,uint32(l1))=b
if 18446743758140031616<=uint64(l0-253402300800){c=0
*_i64(a,uint32(l1)+24)=c
*_i64(a,uint32(l1)+32)=c
*_i64(a,uint32(l1)+40)=c
f=86400
j=base.I64_div_s(l0,f)
d=l0-j*f
if d<c{k=d+f
}else{k=d
}
q=base.I32_wrap_i64(k)
r=3600
s=base.I32_div_u_s(q,r)
*_i32(a,uint32(l1)+8)=s
t=q-s*r
u=65535
v=60
w=base.I32_div_u_s(t&u,v)
*_i32(a,uint32(l1)+4)=w
*_i32(a,uint32(l1))=(t-w*v)&u
g=d>>63+j
l=g+719468
if-719468<g{n=l
}else{n=g+573372
}
x=base.I32_div_s(base.I32_wrap_i64(n),int32(146097))
o=base.I64_extend_i32_s(x)*-146097+l
e=base.I32_wrap_i64(o)
y= -1460
F=base.I32_div_s(e,y)
G=base.I32_div_s(e,int32(36524))
H=base.I32_div_s(e,int32(-146096))
h=F+e+G+H
I=base.I32_div_s(h,y)
J=base.I32_div_s(h,int32(36500))
z=base.I32_div_s(h,int32(365))
p=o+base.I64_extend_i32_s(I)+base.I64_extend_i32_s(J)+base.I64_extend_i32_s(z)*-365
A=base.I32_wrap_i64(p)
B=base.I32_div_s(A*5+2,int32(153))
if p<306{C=3
}else{C= -9
}
D=B+C
i=1
*_i32(a,uint32(l1)+16)=D-i
*_i32(a,uint32(l1)+20)=x*400+z+base.B2i32(D<3)-1900
K=base.I32_div_s(B*153+2,int32(-5))
*_i32(a,uint32(l1)+12)=A+K+i
E=i
}else{E=0
}
return E
}
func Fn17491(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,e,c,l,n,t,o,u,f,g,p,v,b,w,x,h int32
var q,i,y,z,A,B,C,d,D,j int32
var E,F,r,G,H,s int64
k=0
e=m.G0
c=e+ -64
m.G0=c
l=1
switch l2+l{case 0:goto f
default:d=k
case 24:goto g
case 25:f=l2
g=l
goto c
}
b:if l0==d{goto d
}
Fn17052(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d:j=0
e:m.G0=c- -64
return j
c:if l0==0{goto h
}
b=l0
i:w=Fn17049(m,b,0,20)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{d=b
goto b
}
*_i32(a,uint32(b)+4)=f
h= *_i32(a,uint32(l1)+16)
if h==2147483647{d=b
goto b
}
q= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(l1)+20)
if g!=0{goto j
}
G= *_i64(a,uint32(l1)+8)
H= *_i64(a,uint32(l1))
s=32
*_i64(a,uint32(e+-16))=base.I64_rotl(H,s)
*_i32(a,uint32(c)+36)=h+1
A=base.I32_rem_s(i,int32(100))
*_i32(a,uint32(c)+32)=A
*_i64(a,uint32(c)+40)=base.I64_rotl(G,s)
B=Fn17239(m,q,20,9166105,e+-32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b))=B
j=b
goto e
g:u= *_i32(a,uint32(l1)+20)
if uint32(u-150)<4294967196{d=k
goto b
}
f=23
g=0
goto c
f:n= *_i32(a,uint32(l1)+20)
t=base.B2i32(uint32(n-150)<4294967196)
if uint32(n-150)<4294967196{goto k
}
o=23
l:f=o
g=t
goto c
k:o=24
goto l
h:p=Fn17051(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if p==0{goto d
}
b=p
goto i
a:return 0
j:if 2147481747<i{d=b
goto b
}
E= *_i64(a,uint32(l1)+8)
F= *_i64(a,uint32(l1))
r=32
*_i64(a,uint32(e+-48))=base.I64_rotl(F,r)
*_i32(a,uint32(c)+4)=h+1
*_i32(a,uint32(c))=i+1900
*_i64(a,uint32(c)+8)=base.I64_rotl(E,r)
y=Fn17239(m,q,20,9166079,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b))=y
j=b
goto e
}
func Fn18129(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var a4,a5,a6,g,a7,W,p,h,a8,e,X,Y,Z,a9,ba,q int32
var r,aa,ab,ac,ad,ae,i,j,bb,bc,bd,af,ag,ah,be,bf int32
var bg,ai,aj,ak,bh,bi,bj,al,s,t,u,bk,am,bl,v,k int32
var an,ao,ap,w,aq,ar,x,y,as,at,z,A,au,B,C,av int32
var D,E,aw,ax,ay,az,aA,aB,aC,aD,bm,F,aE,aF,G,aG int32
var H,I,aH,J,K,aI,L,N,aJ,aK,d,aL,l,O,aM,f int32
var c,aN,aO,n,aP,aQ,aR,aS,aT,o,aU,bn,bo,bp,P,aV int32
var aW,bq,aX,br,bs,bt,bu,bv,Q,bw,aY,R,bx,by,bz,S int32
var T,bA,b int32
var aZ,U,a0,bB,bC,a1,bD,V,a2,bE,bF,a3 int64
_=a7
a4=m.G0
a5=m.G4
if a4-a5<65536{goto m
}
a6=m.G0
g=a6-16
m.G0=g
a7=24142280
if l0==0{goto n
}
p= *_i32(a,uint32(l0)+12)
if p!=0{goto o
}
h=1
p:a8= *(*int32)(unsafe.Add(a,_consts[107]))
if p!=a8{i=h
goto c
}
e= *_i32(a,uint32(l0)+4)
X= *(*int32)(unsafe.Add(a,_consts[108]))
if X<e{i=h
goto c
}
if p!=0{goto q
}
Y= -1
r:if e<X{goto g
}
if e<=0{goto s
}
Z=e<<2-4
a9= *_i32(a,uint32(l0))
ba= *(*int32)(unsafe.Add(a,_consts[109]))
q=Z+a9
r=ba+Z
aa=e+1
t:ab= *_i32(a,uint32(q))
ac= *_i32(a,uint32(r))
if uint32(ac)<uint32(ab){i=h
goto c
}
if uint32(ab)<uint32(ac){goto g
}
ad=4
ae=aa-1
if 2<=ae{q=q-ad
r=r-ad
aa=ae
goto t
}
j=0
e:if j<=0{goto u
}
bb= *_i32(a,uint32(l0)+4)
if bb<=0{goto v
}
bc= *_i32(a,uint32(l0))
bd= *_i32(a,uint32(bc))
af=bd&1
w:if af!=0{goto x
}
aj=2
ak= *_i32(a,uint32(l0)+4)
if ak==1{goto y
}
z:al=base.B2i32(aj|ak==0)
A:b=al
a:m.G0=g+16
return b
m:base.Wasm_trap_unreachable()
for{}
n:if l0!=0{goto B
}
W=1
C:j=W
goto e
B:W= -1
goto C
o:h= -1
goto p
c:j=i
goto e
q:Y=1
goto r
g:i=Y
goto c
s:j=0
goto e
u:b=0
goto a
D:if l3==0{goto b
}
s=0
t= *_i32(a,uint32(l0)+4)
u=t-1
bk=int32(*_u8(a,uint32(l0)+16))
if bk&4!=0{goto E
}
if t==0{goto F
}
bm= *_i32(a,uint32(l0))
F= *_i32(a,uint32(bm+u<<2))
aE=0
aF=16
G=int32(uint32(F)>>(uint(aF)%32))
if G!=0{goto G
}
aG=aE
H:if G!=0{goto I
}
H=F
J:I=int32(uint32(H)>>8)
if I!=0{goto K
}
aH=0
L:if I!=0{goto M
}
J=H
N:K=int32(uint32(J)>>4)
if K!=0{goto O
}
aI=0
P:if K!=0{goto Q
}
L=J
R:N=int32(uint32(L)>>2)
if N!=0{goto S
}
aJ=0
T:if N!=0{goto U
}
aK=L
V:d=u<<5|base.B2i32(F!=aE)|aG|aH|aI|aJ+base.B2i32(1<uint32(aK))
h:if d<513{l=64
goto f
}
if uint32(d)<1025{l=128
goto f
}
if uint32(d)<2049{l=384
goto f
}
if uint32(d)<4097{goto W
}
aL=2048
X:l=aL
f:O=24174978
aM=l-1
Y:f=int32(*_u16(a,uint32(O)))
aZ=0
if f==0{goto Z
}
c= *_i32(a,uint32(l0)+4)
if c<=0{goto aa
}
U=base.I64_extend_i32_u(f)
aN= *_i32(a,uint32(l0))
if c!=1{goto ab
}
aT=c
a2=aZ
ac:bE=int64(*_u32(a,uint32(aN+aT<<2-4)))
bF=base.I64_rem_u_s(bE|a2<<32,U)
a3=bF
ad:o=base.I32_wrap_i64(a3)
i:switch o+1{case 0:b=o
goto a
case 1:goto ae
default:}
aV=aM-1
if aV!=0{O=O+2
aM=aV
goto Y
}
if l4==0{goto b
}
aW= -1
bq= *_i32(a,uint32(l4))
switch bq-1{case 0:goto af
case 1:goto ag
default:b=aW
goto a
}
v:af=0
goto w
x:ag=3
ah= *_i32(a,uint32(l0)+4)
if ah==1{goto ah
}
ai:ai=base.B2i32(ag|ah==0)
aj:if ai==0{goto D
}
b=1
goto a
ak:bg= *_i32(a,uint32(l0)+12)
ai=base.B2i32(bg==0)
goto aj
ah:be= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(be))
if bf==ag{goto ak
}
goto ai
al:bj= *_i32(a,uint32(l0)+12)
al=base.B2i32(bj==0)
goto A
y:bh= *_i32(a,uint32(l0))
bi= *_i32(a,uint32(bh))
if bi==aj{goto al
}
goto z
b:if l2!=0{aY=l2
R=0
goto j
}
Q=Fn17282(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto d
}
if Q!=0{aY=Q
R=Q
goto j
}
S=0
T= -1
k:Fn17285(m,S)
a=m.M
bA=m.ExcPending
if bA!=0{goto d
}
b=T
goto a
E:am= *_i32(a,uint32(l0)+8)
if 0<am{goto am
}
aC=s
an:if t!=0{goto ao
}
aD=0
ap:d=aD
goto h
am:bl= *_i32(a,uint32(l0))
v=bl
k=u
an=s
ao=am
ap=s
aq:if k!=0{goto ar
}
w= -1
as:aq=0
ar=16
x= *_i32(a,uint32(v))
y=int32(uint32(x)>>(uint(ar)%32))
if y!=0{goto at
}
as=aq
au:at=0
if y!=0{goto av
}
z=x
aw:A=int32(uint32(z)>>8)
if A!=0{goto ax
}
au=at
ay:if A!=0{goto az
}
B=z
aA:C=int32(uint32(B)>>4)
if C!=0{goto aB
}
av=0
aC:if C!=0{goto aD
}
D=B
aE:E=int32(uint32(D)>>2)
if E!=0{goto aF
}
aw=0
aG:if E!=0{goto aH
}
ax=D
aI:if k!=0{goto aJ
}
ay=as|base.B2i32(x!=at)|au|av|aw+base.B2i32(1<uint32(ax))
aK:az=(w^-1)&32+an+ay
aA=1
aB=ao-aA
if aB!=0{v=v+4
k=k-aA
an=az
ao=aB
ap=w
goto aq
}
aC=az
goto an
ar:w=ap
goto as
at:as=ar
goto au
av:z=y
goto aw
ax:au=8
goto ay
az:B=A
goto aA
aB:av=4
goto aC
aD:D=C
goto aE
aF:aw=2
goto aG
aH:ax=E
goto aI
aJ:ay=aq
goto aK
ao:aD=aC
goto ap
F:d=0
goto h
G:aG=aF
goto H
I:H=G
goto J
K:aH=8
goto L
M:J=I
goto N
O:aI=4
goto P
Q:L=K
goto R
S:aJ=2
goto T
U:aK=N
goto V
W:aL=1024
goto X
ae:aU= *_i32(a,uint32(l0)+4)
if aU==1{goto aL
}
aM:P=base.B2i32(f|aU==0)
l:b=P
goto a
Z:o= -1
goto i
aa:o=0
goto i
ab:aO=c&2147483646
n=c<<2+aN-8
aP=c
a0=aZ
aN:bB=int64(*_u32(a,uint32(n)))
bC=int64(*_u32(a,uint32(n+4)))
a1=32
bD=base.I64_rem_u_s(bC|a0<<(uint(a1)%64),U)
V=base.I64_rem_u_s(bB|bD<<(uint(a1)%64),U)
aQ=2
aR=aP-aQ
aS=aO-aQ
if aS!=0{aO=aS
n=n-8
aP=aR
a0=V
goto aN
}
if c&1==0{a3=V
goto ad
}
aT=aR
a2=V
goto ac
aO:if f==0{goto aP
}
bp= *_i32(a,uint32(l0)+12)
P=base.B2i32(bp==0)
goto l
aL:bn= *_i32(a,uint32(l0))
bo= *_i32(a,uint32(bn))
if bo==f{goto aO
}
goto aM
aP:P=1
goto l
ag:bt= *_i32(a,uint32(l4)+8)
bu=m.T0[bt].(func(*base.Module,int32,int32,int32)int32)(m,1,-1,l4)
a=m.M
bv=m.ExcPending
if bv!=0{goto d
}
if bu==0{b=aW
goto a
}
goto b
af:aX= *_i32(a,uint32(l4)+8)
if aX==0{goto b
}
br= *_i32(a,uint32(l4)+4)
m.T0[aX].(func(*base.Module,int32,int32,int32))(m,1,-1,br)
a=m.M
bs=m.ExcPending
if bs==0{goto b
}
d:return 0
j:bx=Fn18130(m,l0,l1,aY,l4,0,g+12)
a=m.M
by=m.ExcPending
if by!=0{goto d
}
if bx==0{S=R
T= -1
goto k
}
bz= *_i32(a,uint32(g)+12)
S=R
T=base.B2i32(bz==3)
goto k
}
func Fn18518(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,k,b,d,e,l,n,o,p,q,r,s,t,u,v,w int32
var j,x,y,f,z,A,g,B,C,D,E,F,G,H,I,J int32
var h,K,L,N,O,P,Q,R,S,T,U,c int32
i=0
k=m.G0
b=k-16
m.G0=b
d= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=i
*_i32(a,uint32(b)+12)=i
e=Fn18585(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e<=407{goto e
}
if e==408{goto f
}
if e!=920{goto d
}
g:p= *_i32(a,uint32(l2)+32)
q= *_i32(a,uint32(p)+4)
switch q-2{case 0:goto h
default:c=0
case 3:goto i
}
b:m.G0=b+16
return c
c:R=Fn18495(m,l0,l1,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+12)
Fn18829(m,T,9131175,1654)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=R
goto b
i:L=Fn18583(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn18141(m,L,b+12,0,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l2)+28)=O
Q= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l2)+24)=Q
goto c
d:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9131175,1649,8414108)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=0
Fn17930(m,6,224,h,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=h
goto b
f:j=0
x= *_i32(a,uint32(l2)+32)
y= *_i32(a,uint32(x)+4)
if y!=5{c=j
goto b
}
f=Fn18493(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(f)+44)
g=Fn17281(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f)+8)
D= *_i32(a,uint32(f)+12)
if g==0{c=j
goto b
}
E=Fn17795(m,C,D,2,b+12,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l2)+28)=E
G= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l2)+24)=G
Fn17285(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto c
j:u=Fn18581(m,d)
a=m.M
v=m.ExcPending
if v==0{w= *_i32(a,uint32(u)+64)
*_i32(a,uint32(l2)+24)=w
goto c
}
a:return 0
e:if e==28{goto g
}
if e!=116{goto d
}
n= *_i32(a,uint32(l2)+32)
o= *_i32(a,uint32(n)+4)
if o==2{goto j
}
c=0
goto b
h:r=Fn18583(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(r)+68)
*_i32(a,uint32(l2)+24)=t
goto c
}
func Fn18650(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,b,q,r,g,s,h,t,u,i,v,j,w,x,k,y int32
var d,l,e,n,z,A,B,C,D,o,f,E,F,G,H,I int32
var c int32
p=m.G0
b=p-32
m.G0=b
if l0==0{goto d
}
h= *_i32(a,uint32(l0))
if h==16{goto c
}
if h==16384{goto c
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9131334,983,8750529)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
Fn17930(m,6,151,i,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= -1
b:m.G0=b+32
return c
d:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9131334,977,8750529)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
Fn17930(m,6,786690,g,g)
a=m.M
s=m.ExcPending
if s==0{c= -1
goto b
}
a:return 0
c:j= *_i32(a,uint32(l0)+24)
if j==0{goto e
}
d= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(d)+8)
if l!=0{goto f
}
e=9844351
g:n= *_i32(a,uint32(d)+28)
if n==0{goto h
}
if l1!=0{goto i
}
o=0
j:f=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,j,l1,l2,o,l3,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if 0<f{c=f
goto b
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9131334,1003,8750529)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=H
Fn17930(m,6,234,8608788,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=f
goto b
e:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9131334,988,8750529)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=0
Fn17930(m,6,150,k,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c= -2
goto b
f:e=l
goto g
h:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9131334,995,8750529)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=B
Fn17930(m,6,237,8608788,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c= -2
goto b
i:D= *_i32(a,uint32(l2))
o=D
goto j
}
func Fn18652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,p,q,b,r,s,g,t,h,u,v,i,w,j,x,y int32
var k,z,d,l,e,n,A,B,C,D,f,E,F,G,H,I int32
var c int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
b=q-32
m.G0=b
if l0==0{goto e
}
h= *_i32(a,uint32(l0))
if h==32{goto c
}
if h==32768{goto c
}
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9131334,1130,8410883)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
Fn17930(m,6,151,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c= -1
b:m.G0=b+32
return c
d:base.Wasm_trap_unreachable()
for{}
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9131334,1124,8410883)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,6,786690,g,g)
a=m.M
t=m.ExcPending
if t==0{c= -1
goto b
}
a:return 0
c:j= *_i32(a,uint32(l0)+24)
if j==0{goto f
}
d= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(d)+8)
if l!=0{goto g
}
e=9844351
h:n= *_i32(a,uint32(d)+48)
if n==0{goto i
}
f=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,j,l1,l2,l3,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if 0<f{c=f
goto b
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9131334,1150,8410883)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=H
Fn17930(m,6,234,8607972,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=f
goto b
f:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9131334,1135,8410883)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k=0
Fn17930(m,6,150,k,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c= -2
goto b
g:e=l
goto h
i:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9131334,1142,8410883)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=C
Fn17930(m,6,237,8607972,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c= -2
goto b
}
func Fn18680(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,n,o,p,q,r,s,e,t,u,f,v,w,x,y int32
var z,A,B,c,g,C,D,E,F,G,h,H,I,i,j,J int32
var K,L,N,k,O,P,Q,R,S,T,d int32
l=m.G0
b=l-32
m.G0=b
n= *_i32(a,uint32(l1))
o=Fn18163(m,l0,9362180,n,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto b
}
q= *_i32(a,uint32(l1)+8)
r=Fn18163(m,l0,9362243,q,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
e= *_i32(a,uint32(l1)+4)
if e!=0{goto d
}
e:f= *_i32(a,uint32(l1)+12)
if f!=0{goto f
}
g:x= *_i32(a,uint32(l1)+16)
if x!=0{goto h
}
i:k=1
O= *_i32(a,uint32(l1)+24)
if O== -1{d=k
goto c
}
P=Fn17217(m,l0,l2,128)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto b
}
R= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b))=R
S=Fn17237(m,l0,9773181,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if 0<S{d=k
goto c
}
b:d=0
c:m.G0=b+32
return d
a:return 0
d:t=Fn18163(m,l0,9362153,e,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto b
}
goto e
f:v=Fn18163(m,l0,9361102,f,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto b
}
goto g
h:y=Fn17217(m,l0,l2,128)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
A=Fn17213(m,l0,9362010)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<=0{goto b
}
c=0
j:g= *_i32(a,uint32(l1)+20)
if uint32(c)<uint32(g){goto k
}
L=Fn17210(m,l0,9843598,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L<=0{goto b
}
goto i
k:if c&15==0{goto l
}
h=g
m:H= *_i32(a,uint32(l1)+16)
I=int32(*_u8(a,uint32(H+c)))
i=c+1
if i==h{goto n
}
j=9362624
o: *_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+16)=I
J=Fn17237(m,l0,8605389,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if 0<J{c=i
goto j
}
goto b
l:C=Fn17213(m,l0,9843598)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C<=0{goto b
}
E=Fn17217(m,l0,l2+4,128)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto b
}
G= *_i32(a,uint32(l1)+20)
h=G
goto m
n:j=9844351
goto o
}
func Fn19238(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,E,b,p,q,F,r,e,c,h,s,t,i,u,d,f int32
var j,k,G,v,H,I,w,x,y,z,J,A,K,L,N,O int32
var l,B,n,C,P,D,Q,R,S,T,U,V,o int32
g=0
E=m.G0
b=E-144
m.G0=b
p= *_i32(a,uint32(l1))
q=int32(*_i8(a,uint32(p)))
if uint32(q)<=127{goto d
}
r=g
e:if r!=0{goto f
}
g:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9131281,67,8935987)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=N
Fn17930(m,55,103,8607280,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
o=0
c:m.G0=b+144
return o
h:l=0
*_u8(a,uint32(b+32+d))=uint8(l)
if f==l{goto i
}
Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9131281,88,8935987)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+16)=U
Fn17930(m,55,100,8607280,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
o=l
goto c
d:F=int32(*_u16(a,uint32(q<<1)+uint32(_consts[110])))
r=base.B2i32(3&F!=0)
goto e
f:e=g
c=p
h=g
s=g
b:if 98<uint32(e){goto j
}
t=32
i=int32(*_i8(a,uint32(c)))
if uint32(i-65)<26{goto k
}
u=i
l: *_u8(a,uint32(b+t+e))=uint8(u)
d=e+1
f=h
m:j=c+1
k=int32(*_i8(a,uint32(j)))
if k==95{e=d
c=j
h=f
goto b
}
if uint32(k)<=127{goto n
}
v=0
o:if v!=0{e=d
c=j
h=f
goto b
}
H=int32(*_u8(a,uint32(c+1)))
if H!=46{goto h
}
if 98<uint32(d){goto p
}
I=46
*_u8(a,uint32(b+32+d))=uint8(I)
w=d+1
x=f
q:y=c+2
z=int32(*_i8(a,uint32(y)))
if uint32(z)<=127{goto r
}
A=0
s:if A!=0{e=w
c=y
h=x
s=1
goto b
}
goto g
j:d=e
f=1
goto m
k:u=i^t
goto l
n:G=int32(*_u16(a,uint32(k<<1)+uint32(_consts[110])))
v=base.B2i32(7&G!=0)
goto o
p:w=d
x=1
goto q
r:J=int32(*_u16(a,uint32(z<<1)+uint32(_consts[110])))
A=base.B2i32(3&J!=0)
goto s
a:return 0
i:B=c
t:n=B+1
C=int32(*_i8(a,uint32(n)))
if uint32(C)<=127{goto u
}
D=0
v:if D!=0{B=n
goto t
}
*_i32(a,uint32(l1))=n
Q=Fn19253(m,l0,b+32,s)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l2))=Q
o=1
goto c
u:P=int32(*_u16(a,uint32(C<<1)+uint32(_consts[110])))
D=base.B2i32(8&P!=0)
goto v
}
func Fn19524(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,b,s,t,u,j,v,w,x,y,z,A,d,B,e,C int32
var D,k,l,f,E,F,n,G,g,H,I,J,K,o,h,L int32
var p,N,O,P,Q,c int32
var q,i int64
_,_,_=v,z,B
r=m.G0
b=r-96
m.G0=b
s= *_i32(a,uint32(l1))
if s==0{goto c
}
v=Fn17932(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn16997(m,b+88,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn17933(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d= *_i32(a,uint32(l1)+4)
if x!=0{goto d
}
*_i32(a,uint32(b)+32)=l2
k=9844351
*_i32(a,uint32(b)+36)=k
if d==258{goto e
}
l=k
f: *_i32(a,uint32(b)+40)=l
f= -1
E=Fn17237(m,l0,8605478,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E<=0{c=f
goto b
}
n=0
G= *_i32(a,uint32(l1))
if 2<=G{goto g
}
p=n
h:N= *_i32(a,uint32(l1)+8)
O=int32(*_u8(a,uint32(N+p)))
*_i32(a,uint32(b))=O
P=Fn17237(m,l0,8432604,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P<=0{c=f
goto b
}
i:c=0
b:m.G0=b+96
return c
c:t=Fn17213(m,l0,9511359)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t<=0{goto j
}
j=0
k:c=j
goto b
a:return 0
j:j= -1
goto k
d:B=base.B2i32(d==258)
if d==258{goto l
}
e=9844351
m: *_i32(a,uint32(b- -64))=e
q= *_i64(a,uint32(b)+88)
if d==258{goto n
}
i=q
o: *_i64(a,uint32(b+72))=i
*_i32(a,uint32(b)+48)=e
*_i64(a,uint32(b)+56)=i
C=Fn17237(m,l0,9512393,b+48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<C{goto i
}
c= -1
goto b
l:e=9510599
goto m
n:i=0-q
goto o
e:l=9527996
goto f
g:g=n
p:H= *_i32(a,uint32(l1)+8)
I=int32(*_u8(a,uint32(H+g)))
*_i32(a,uint32(b)+20)=58
*_i32(a,uint32(b)+16)=I
J=Fn17237(m,l0,9135801,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<=0{goto q
}
o=1
h=g+o
L= *_i32(a,uint32(l1))
if h<L-o{g=h
goto p
}
p=h
goto h
q:c=f
goto b
}
func Fn19786(m*base.Module,l0 int32)int32{a:=m.M
var r,b,s,t,f,u,j,v,w,x,g,y,k,c,z,A int32
var l,B,C,D,E,n,h,F,G,H,I,J,i,K,L,N int32
var o,p,O,e,P,Q,R,S,T,q,U,V,d int32
r=m.G0
b=r-16
m.G0=b
if l0==0{goto d
}
j=Fn17308(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+12)=j
if j==0{goto e
}
k=int32(*_u8(a,uint32(l0)))
c=l0+base.B2i32(k==45)
z=int32(*_u8(a,uint32(c)))
if z!=48{goto c
}
A=int32(*_u8(a,uint32(c)+1))
if A|32!=120{goto c
}
l=c+2
B=Fn17279(m,b+12,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n=l
h=B
f:if h!=0{goto g
}
h:G= *_i32(a,uint32(b)+12)
Fn17307(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9127126,233,9232744)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
i=0
Fn17930(m,34,100,i,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=i
b:m.G0=b+16
return d
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9127126,204,9232744)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=0
Fn17930(m,34,109,f,f)
a=m.M
u=m.ExcPending
if u==0{d=f
goto b
}
a:return 0
e:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9127126,209,9232744)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
Fn17930(m,34,524291,g,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=g
goto b
i:if k==45{goto j
}
o=1
k:p=0
O= *_i32(a,uint32(b)+12)
e=Fn17002(m,O,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+12)
Fn17307(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if e==0{goto l
}
if o==0{goto m
}
n:d=e
goto b
c:D=Fn17280(m,b+12,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=c
h=D
goto f
g:F=int32(*_u8(a,uint32(n+h)))
if F==0{goto i
}
goto h
j:L= *_i32(a,uint32(b)+12)
N= *_i32(a,uint32(L)+4)
o=base.B2i32(base.B2i32(N==0)!=0)
goto k
l:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9127126,243,9232744)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
q=0
Fn17930(m,34,101,q,q)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=p
goto b
m:V= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=V|256
goto n
}
func Fn20079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var p,q,r,d,s,t,h,u,v,w,i,x,j,k,y,z int32
var e,b,A,l,B,f,C,D,E,F,n,G,o,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,c,g int32
p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(p)+16)
r=Fn17304(m,q)
a=m.M
d=base.I32_div_s(r+7,int32(8))
if d==0{goto d
}
if l1==0{goto e
}
if uint32(l3)<uint32(d){goto f
}
j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l0)+8)
if k==4{goto g
}
T=Fn19362(m,l5,l4,l1,j,k)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=T
h:if c<0{g=c
goto b
}
*_i32(a,uint32(l2))=c
i:g=1
b:return g
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9133150,183,8473157)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
Fn17930(m,57,158,h,h)
a=m.M
u=m.ExcPending
if u==0{return 0
}
a:return 0
e: *_i32(a,uint32(l2))=d
goto i
f:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9133150,193,8473157)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=0
Fn17930(m,57,106,i,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
g:y= *_i32(a,uint32(j)+16)
z=Fn17304(m,y)
a=m.M
e=base.I32_div_s(z+7,int32(8))
b=Fn18826(m,e,9133150,201)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b==0{g=0
goto b
}
l= *_i32(a,uint32(l0)+16)
if l!=0{o=l
goto c
}
B= *_i32(a,uint32(l0))
f=Fn18003(m,B,9425641,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+16)=f
if f!=0{o=f
goto c
}
Fn18829(m,b,9133150,206)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9133150,207,8473157)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n=0
Fn17930(m,57,786691,n,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
c:H= *_i32(a,uint32(l0))
I= *_i32(a,uint32(l0)+24)
J= *_i32(a,uint32(l0)+28)
K= *_i32(a,uint32(l0)+20)
L=Fn19396(m,H,b,e,l4,l5,I,J,o,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto j
}
P= *_i32(a,uint32(l0)+4)
Q=Fn19362(m,e,b,l1,P,3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn18829(m,b,9133150,224)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=Q
goto h
j:Fn18829(m,b,9133150,219)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return 0
}
func Fn20883(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,y,b,h,i,z,n,A,d,q,B,r,o,C,s,D int32
var t,j,k,e,u,E,v,F,l,p,G,w,H,I,J,K int32
var L,N,O,P,Q,R,f,S int32
var c,T,U,x,V,W int64
g=0
y=m.G0
b=y-160
m.G0=b
h= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l0))
z= *_i32(a,uint32(i)+144)
n= *_i32(a,uint32(z)+12)
c=0
*_i64(a,uint32(b)+152)=c
*_i64(a,uint32(b)+144)=c
*_i64(a,uint32(b)+136)=c
*_i64(a,uint32(b)+128)=c
*_i64(a,uint32(b)+120)=c
*_i64(a,uint32(b)+112)=c
*_i64(a,uint32(b)+104)=c
*_i64(a,uint32(b)+96)=c
A= *_i32(a,uint32(l0)+28)
if A!=0{goto c
}
d=b+32
q= *_i32(a,uint32(i)+160)
if q!=0{goto d
}
B= *_i32(a,uint32(i)+156)
r=B
e:o=Fn18080(m,r)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
s=0
if o==s{t=s
goto f
}
D=Fn37997(m,o)
a=m.M
t=D
f: *_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=t
*_i32(a,uint32(d)+8)=o
*_i32(a,uint32(d)+4)=4
*_i32(a,uint32(d))=8464842
j=b+52
k= *_i32(a,uint32(i)+136)
if k!=0{goto g
}
l=j
h:p=b+12
*_i32(a,uint32(p)+16)=0
x=0
*_i64(a,uint32(p)+8)=x
*_i64(a,uint32(p))=x
G= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l)+16)=G
V= *_i64(a,uint32(b)+20)
*_i64(a,uint32(l)+8)=V
W= *_i64(a,uint32(b)+12)
*_i64(a,uint32(l))=W
*_i32(a,uint32(l0)+28)=1
w=b+32
i:H=Fn18462(m,h,l1,n,w)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=1{f=g
goto b
}
J=Fn18463(m,h,l2,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=1{f=g
goto b
}
L=Fn18463(m,h,l3,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=1{f=g
goto b
}
O=Fn18464(m,h,b+96,0,64)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=1{f=g
goto b
}
Q=Fn18872(m,l5,b+96,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f=base.B2i32(Q!=0)
b:Fn18832(m,b+96,64)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
m.G0=b+160
return f
c:w=0
goto i
d:r=q
goto e
a:return 0
g:e=b+12
u=0
if k==u{v=u
goto j
}
E=Fn37997(m,k)
a=m.M
v=E
j: *_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=v
*_i32(a,uint32(e)+8)=k
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8594220
F= *_i32(a,uint32(b)+28)
*_i32(a,uint32(j)+16)=F
T= *_i64(a,uint32(b)+20)
*_i64(a,uint32(j)+8)=T
U= *_i64(a,uint32(b)+12)
*_i64(a,uint32(j))=U
l=b+72
goto h
}
func Fn21100(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var l,b,n,o,e,p,q,r,f,s,t,u,d,v,w,x int32
var y,z,A,B,C,g,j,D,E,k,F,G,H,I,J,K int32
var L,N,O,P,Q,R,h,S,T,U,i,V,c int32
_,_,_=w,G,O
l=m.G0
b=l-16
m.G0=b
if l3!=0{goto c
}
if l4&132!=0{goto d
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9118415,1505,8973863)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i=0
Fn17930(m,57,524550,i,i)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=i
b:m.G0=b+16
return c
c:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9118415,1505,8973863)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
p=m.ExcPending
if p==0{c=e
goto b
}
a:return 0
d:if l2==0{goto e
}
t= *_i32(a,uint32(l2)+76)
if t&4096!=0{goto f
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=0
Fn17930(m,57,524550,h,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=h
goto b
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=f
goto b
f:u= *_i32(a,uint32(l0))
d=Fn20062(m,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d==0{goto g
}
*_i32(a,uint32(b)+12)=0
y= *_i32(a,uint32(l2)+76)
if y&4096!=0{goto h
}
B=Fn18175(m,l2,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=B
i:j=0
if g<=j{goto j
}
I= *_i32(a,uint32(b)+12)
J=Fn17210(m,d,I,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+12)
Fn18829(m,L,9118415,396)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn17198(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=base.B2i32(0<J)
goto b
g:w=Fn17198(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
goto b
h:z=Fn18177(m,l2,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=z
goto i
j:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9118415,391,8700783)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=0
Fn17930(m,57,524345,k,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn17198(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=j
goto b
}
func Fn21344(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var l,b,n,o,e,p,q,r,f,s,t,u,d,v,w,x int32
var y,z,A,B,C,g,j,D,E,k,F,G,H,I,J,K int32
var L,N,O,P,Q,R,h,S,T,U,i,V,c int32
_,_,_=w,G,O
l=m.G0
b=l-16
m.G0=b
if l3!=0{goto c
}
if l4&132!=0{goto d
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9118415,1731,8978070)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i=0
Fn17930(m,57,524550,i,i)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=i
b:m.G0=b+16
return c
c:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9118415,1731,8978070)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
p=m.ExcPending
if p==0{c=e
goto b
}
a:return 0
d:if l2==0{goto e
}
t= *_i32(a,uint32(l2)+76)
if t&4096!=0{goto f
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=0
Fn17930(m,57,524550,h,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=h
goto b
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=f
goto b
f:u= *_i32(a,uint32(l0))
d=Fn20062(m,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d==0{goto g
}
*_i32(a,uint32(b)+12)=0
y= *_i32(a,uint32(l2)+76)
if y&4096!=0{goto h
}
B=Fn18175(m,l2,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=B
i:j=0
if g<=j{goto j
}
I= *_i32(a,uint32(b)+12)
J=Fn17210(m,d,I,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+12)
Fn18829(m,L,9118415,396)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn17198(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=base.B2i32(0<J)
goto b
g:w=Fn17198(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
goto b
h:z=Fn18177(m,l2,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=z
goto i
j:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9118415,391,8700783)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=0
Fn17930(m,57,524345,k,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn17198(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=j
goto b
}
func Fn21356(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var l,b,n,o,e,p,q,r,f,s,t,u,d,v,w,x int32
var y,z,A,B,C,g,j,D,E,k,F,G,H,I,J,K int32
var L,N,O,P,Q,R,h,S,T,U,i,V,c int32
_,_,_=w,G,O
l=m.G0
b=l-16
m.G0=b
if l3!=0{goto c
}
if l4&132!=0{goto d
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9118415,1755,8978222)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i=0
Fn17930(m,57,524550,i,i)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=i
b:m.G0=b+16
return c
c:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9118415,1755,8978222)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,57,524550,e,e)
a=m.M
p=m.ExcPending
if p==0{c=e
goto b
}
a:return 0
d:if l2==0{goto e
}
t= *_i32(a,uint32(l2)+76)
if t&4096!=0{goto f
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9118415,1259,8973020)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=0
Fn17930(m,57,524550,h,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=h
goto b
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,1247,8973020)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=f
goto b
f:u= *_i32(a,uint32(l0))
d=Fn20062(m,u,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if d==0{goto g
}
*_i32(a,uint32(b)+12)=0
y= *_i32(a,uint32(l2)+76)
if y&4096!=0{goto h
}
B=Fn18175(m,l2,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=B
i:j=0
if g<=j{goto j
}
I= *_i32(a,uint32(b)+12)
J=Fn17210(m,d,I,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+12)
Fn18829(m,L,9118415,396)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn17198(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=base.B2i32(0<J)
goto b
g:w=Fn17198(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
goto b
h:z=Fn18177(m,l2,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=z
goto i
j:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9118415,391,8700783)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=0
Fn17930(m,57,524345,k,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn17198(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=j
goto b
}
func Fn21469(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,h,l,n,f,o,c,i,j,k,p,q,r,s,t int32
var u,v,w,x,g,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,d int32
e=m.G0
b=e+ -64
m.G0=b
if l1!=0{goto f
}
h=0
g:if h==0{goto h
}
c= *_i32(a,uint32(l1)+4)
i= *_i32(a,uint32(l1)+148)
j= *_i32(a,uint32(l1)+152)
k= *_i32(a,uint32(l1)+144)
if k==0{goto i
}
if l2&1!=0{goto j
}
if l2&2==0{goto c
}
F= *_i32(a,uint32(c))
*_i32(a,uint32(b)+16)=F
G=Fn17237(m,l0,9791334,e+-48)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if 0<G{goto c
}
d:d=0
b:m.G0=b- -64
return d
f:h=l0
goto g
h:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9123696,419,8450476)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn17930(m,57,786690,f,f)
a=m.M
o=m.ExcPending
if o==0{d=f
goto b
}
a:return 0
c:I= *_i32(a,uint32(c)+52)
J=Fn18104(m,l0,9362091,k,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=base.B2i32(J!=0)
goto b
i:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9123696,429,8450476)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c))
*_i32(a,uint32(b))=r
Fn17930(m,57,128,8954125,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
j:if i==0{goto k
}
x= *_i32(a,uint32(c))
*_i32(a,uint32(b)+48)=x
g=0
y=Fn17237(m,l0,9791314,e+-16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y<=0{d=g
goto b
}
if j!=0{goto l
}
e:C= *_i32(a,uint32(c)+48)
D=Fn18104(m,l0,9360579,i,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{d=g
goto b
}
goto c
k:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9123696,436,8450476)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(c))
*_i32(a,uint32(b)+32)=v
Fn17930(m,57,128,8954125,e+-32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto d
l:A=Fn18104(m,l0,9362010,j,32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{d=g
goto b
}
goto e
goto e
}
func Fn21537(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,n,e,i,o,g,p,q,d,r,s,j,t,f,u,v int32
var k,w,x,y,l,z,A,B,C,D,E,F,h,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,b int32
c=0
n=m.G0
e=n+ -64
m.G0=e
i= *_i32(a,uint32(l0))
if i==c{goto c
}
o= *_i32(a,uint32(i)+4)
g=o
d:p=Fn21538(m,l0,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{b=c
goto b
}
d= *_i32(a,uint32(l0+8))
if d==0{goto e
}
f= *_i32(a,uint32(l0)+24)
if f==0{goto f
}
if l2==0{goto g
}
A= *_i32(a,uint32(l0)+4)
switch A-1{case 0:goto h
case 1:goto i
default:}
B= *_i32(a,uint32(l0)+60)
C= *_i32(a,uint32(l0)+56)
D= *_i32(a,uint32(l0)+28)
E= *_i32(a,uint32(l0)+20)
F= *_i32(a,uint32(l0)+16)
h=Fn18082(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if h<=0{b=c
goto b
}
H=Fn21539(m,g,d,F,E,f,D,e,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{b=c
goto b
}
J=Fn21540(m,d,e,h,C,B,l1,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn18832(m,e,64)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b=J
b:m.G0=e- -64
return b
c:g=0
goto d
a:return 0
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9130851,243,8877616)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j=0
Fn17930(m,57,129,j,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=c
goto b
f:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9130851,247,8877616)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=0
Fn17930(m,57,128,k,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=c
goto b
g:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9130851,251,8877616)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=0
Fn17930(m,57,105,l,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=c
goto b
i:S= *_i32(a,uint32(l0)+28)
T= *_i32(a,uint32(l0)+56)
U= *_i32(a,uint32(l0)+60)
V=Fn21540(m,d,f,S,T,U,l1,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b=V
goto b
h:N= *_i32(a,uint32(l0)+16)
O= *_i32(a,uint32(l0)+20)
P= *_i32(a,uint32(l0)+28)
Q=Fn21539(m,g,d,N,O,f,P,l1,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b=Q
goto b
}
func Fn21540(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,t,b,d,u,o,h,c,v,w,x,y,z,A,B,C int32
var D,E,i,p,j,l,F,n,G,H,I,J,K,L,N,O int32
var P,Q,q,k,r,s,f,R,S,g int32
e=0
t=m.G0
b=t-80
m.G0=b
d=Fn18082(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d<=0{goto e
}
o=base.I32_div_u_s(l6,d)
if l5==0{g=e
goto c
}
h=o+base.B2i32(l6!=o*d)
if 255<uint32(h){g=e
goto c
}
c=Fn18693(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{g=e
goto c
}
w=Fn18689(m,c,l1,l2,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{f=e
goto d
}
if h==0{goto f
}
y=1
*_u8(a,uint32(b)+15)=uint8(y)
z=Fn18690(m,c,l3,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto b
}
B=Fn18690(m,c,b+15,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto b
}
D=Fn18691(m,c,b+16,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto b
}
if uint32(d)<uint32(l6){goto g
}
i=l6
h:if i!=0{goto i
}
j:p=1
if h==p{f=p
goto d
}
j=i
l=1
k:F=l+1
*_u8(a,uint32(b)+15)=uint8(F)
n=0
G=Fn18689(m,c,n,n,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto b
}
I=Fn18690(m,c,b+16,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto b
}
K=Fn18690(m,c,l3,l4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto b
}
N=Fn18690(m,c,b+15,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto b
}
P=Fn18691(m,c,b+16,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto b
}
q=l6-j
if uint32(d)<uint32(q){goto l
}
k=q
m:if k!=0{goto n
}
o:r=1
s=l+r
if uint32(s)<uint32(h){j=j+k
l=s
goto k
}
f=r
d:Fn18832(m,b+16,64)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn18694(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
g=f
c:m.G0=b+80
return g
a:return 0
e:g=e
goto c
f:f=1
goto d
b:f=0
goto d
g:i=d
goto h
i:base.MemoryCopy(m,l5,b+16,i)
goto j
l:k=d
goto m
n:base.MemoryCopy(m,j+l5,b+16,k)
goto o
}
func Fn21659(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var l,v,c,w,x,j,y,i,z,A,B,C,D,q,k,h int32
var E,b,F,G,H,I,r,J,s,d,K,L,N,O,n,P int32
var Q,R,S,T,o,t,p,u,e,f,g,U,V,W int32
l=0
v=m.G0
c=v-80
m.G0=c
w=Fn18462(m,l0,l1,l2,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{p=l
goto c
}
j=Fn18461(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if j==0{goto e
}
i=Fn18460(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if i==0{goto e
}
if l3!=0{goto g
}
h:C=Fn18464(m,i,c+16,c+12,64)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{o=i
goto d
}
q=i
k=l5
h=l6
i:Fn18459(m,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=Fn18460(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if b==0{goto j
}
G= *_i32(a,uint32(c)+12)
H=Fn18463(m,b,c+16,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{p=b
goto c
}
if uint32(h)<=uint32(j){d=0
goto f
}
r=Fn18460(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if r!=0{d=r
goto f
}
s=0
e=s
f=s
g=b
b:Fn18459(m,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn18459(m,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn18832(m,c+16,64)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
m.G0=c+80
return e
c:u=0
e=u
f=u
g=p
goto b
a:return 0
e:p=l
goto c
d:t=0
e=t
f=o
g=t
goto b
g:A=Fn18463(m,i,l3,l4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{o=i
goto d
}
goto h
k:e=n
f=d
g=0
goto b
j:o=0
goto d
f:if l3==0{goto l
}
K=Fn18463(m,b,l3,l4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{e=0
f=d
g=b
goto b
}
l:if uint32(h)<=uint32(j){goto m
}
n=0
P=Fn18464(m,b,k,n,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{e=n
f=d
g=b
goto b
}
Fn18459(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn18464(m,d,c+16,c+12,64)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{q=d
k=k+j
h=h-j
goto i
}
goto k
m:N=Fn18464(m,b,c+16,c+12,64)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto n
}
if h!=0{goto o
}
p:e=1
f=d
g=b
goto b
n:e=0
f=d
g=b
goto b
o:base.MemoryCopy(m,k,c+16,h)
goto p
}
func Fn21743(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,s,h,d,t,u,i,v,w,x,f,y,e,z,A,l int32
var B,n,j,C,c,D,E,F,G,H,I,J,K,L,N,O int32
var P,Q,R,o,b,S,k,T,U,p,V,q,W,X,r,Y int32
var Z int32
g= *_i32(a,uint32(l1))
if g!=0{goto i
}
j:j= *_i32(a,uint32(l1)+4)
if j==0{goto f
}
C= *_i32(a,uint32(j)+4)
if C!=4{goto c
}
c= *_i32(a,uint32(j)+8)
if c==0{goto c
}
D=Fn18852(m,9368489,c)
a=m.M
if D==0{goto k
}
E=Fn18852(m,9406403,c)
a=m.M
if E==0{goto l
}
F=Fn18852(m,9375011,c)
a=m.M
if F==0{goto m
}
G=Fn18852(m,9393785,c)
a=m.M
if G==0{goto n
}
H=Fn18852(m,9405887,c)
a=m.M
if H==0{goto o
}
I=Fn18852(m,9381638,c)
a=m.M
if I==0{goto p
}
J=Fn18852(m,9368499,c)
a=m.M
if J==0{goto q
}
K=Fn18852(m,9406413,c)
a=m.M
if K==0{goto r
}
L=Fn18852(m,9375021,c)
a=m.M
if L==0{goto s
}
N=Fn18852(m,9393795,c)
a=m.M
if N==0{goto t
}
O=Fn18852(m,9405897,c)
a=m.M
if O==0{goto u
}
P=Fn18852(m,9429152,c)
a=m.M
if P==0{goto v
}
Q=Fn18852(m,9394306,c)
a=m.M
if Q==0{goto w
}
R=Fn18852(m,9376529,c)
a=m.M
if R!=0{goto x
}
o=24243724
y:b=o
a:if b==0{goto c
}
if b==0{goto z
}
S= *_i32(a,uint32(b)+4)
k=S
A: *_i32(a,uint32(l0)+12)=k
if k!=0{goto f
}
c:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
Fn17929(m,9121857,642,8569205)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
p=0
Fn17930(m,57,524550,p,p)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
return 0
i:s= *_i32(a,uint32(g)+4)
if s==4{goto B
}
C:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
Fn17929(m,9121857,628,8569205)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
l=0
Fn17930(m,57,524550,l,l)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
return 0
g: *_i32(a,uint32(l0)+36)=n
goto j
B:h= *_i32(a,uint32(l0)+72)
d= *_i32(a,uint32(g)+8)
t=Fn37990(m,d,8497425)
a=m.M
if t==0{goto D
}
u=Fn37990(m,8687675,d)
a=m.M
if u==0{f=24237872
goto d
}
i= -1
if h!=4096{goto E
}
w=Fn37990(m,9389477,d)
a=m.M
if w==0{f=24237896
goto d
}
x=Fn37990(m,9404692,d)
a=m.M
if x!=0{e=i
goto e
}
f=24237908
d:y= *_i32(a,uint32(f)+4)
e=y
e:if e!= -1{n=e
goto g
}
goto C
D:n=base.B2i32(h==4096)
goto g
E:if h!=0{e=i
goto e
}
v=Fn37990(m,8642778,d)
a=m.M
if v!=0{e=i
goto e
}
f=24237884
goto d
b:return 0
f:q= *_i32(a,uint32(l1)+12)
if q==0{goto h
}
W=Fn18900(m,q,l0+16)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if W!=0{goto h
}
return 0
k:b=24243360
goto a
l:b=24243388
goto a
m:b=24243416
goto a
n:b=24243444
goto a
o:b=24243472
goto a
p:b=24243500
goto a
q:b=24243528
goto a
r:b=24243556
goto a
s:b=24243584
goto a
t:b=24243612
goto a
u:b=24243640
goto a
v:b=24243668
goto a
w:b=24243696
goto a
x:o=0
goto y
z:k=0
goto A
h:r= *_i32(a,uint32(l1)+8)
if r==0{goto F
}
Y=Fn18895(m,r,l0+52)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if Y==0{return 0
}
F:return 1
}
func Fn22147(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var b,w,e,x,y,z,f,A,c,g,B,h,C,i,D,j int32
var E,k,F,l,G,n,H,o,I,p,J,q,K,r,L,s int32
var N,t,O,u,P,Q,R,S,v int32
var d int64
if l1==0{goto b
}
b= *_i32(a,uint32(l0)+140)
d=0
*_i64(a,uint32(b)+68)=d
*_i64(a,uint32(b)+60)=d
*_i64(a,uint32(b)+52)=d
*_i64(a,uint32(b)+44)=d
*_i64(a,uint32(b)+36)=d
*_i64(a,uint32(b)+28)=d
w= *_i32(a,uint32(b))
e=0
x=Fn18031(m,w,e,b+28,e,-1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto c
}
v=0
d:return v
b:return 0
a:return 0
c:z=int32(*_u8(a,uint32(b)+75))
f=z+1
*_u8(a,uint32(b)+75)=uint8(f)
A=int32(*_u8(a,uint32(b)+74))
c=8
g=A+int32(uint32(f)>>(uint(c)%32))
*_u8(a,uint32(b)+74)=uint8(g)
B=int32(*_u8(a,uint32(b)+73))
h=B+int32(uint32(g)>>(uint(c)%32))
*_u8(a,uint32(b)+73)=uint8(h)
C=int32(*_u8(a,uint32(b)+72))
i=C+int32(uint32(h)>>(uint(c)%32))
*_u8(a,uint32(b)+72)=uint8(i)
D=int32(*_u8(a,uint32(b)+71))
j=D+int32(uint32(i)>>(uint(c)%32))
*_u8(a,uint32(b)+71)=uint8(j)
E=int32(*_u8(a,uint32(b)+70))
k=E+int32(uint32(j)>>(uint(c)%32))
*_u8(a,uint32(b)+70)=uint8(k)
F=int32(*_u8(a,uint32(b)+69))
l=F+int32(uint32(k)>>(uint(c)%32))
*_u8(a,uint32(b)+69)=uint8(l)
G=int32(*_u8(a,uint32(b)+68))
n=G+int32(uint32(l)>>(uint(c)%32))
*_u8(a,uint32(b)+68)=uint8(n)
H=int32(*_u8(a,uint32(b)+67))
o=H+int32(uint32(n)>>(uint(c)%32))
*_u8(a,uint32(b)+67)=uint8(o)
I=int32(*_u8(a,uint32(b)+66))
p=I+int32(uint32(o)>>(uint(c)%32))
*_u8(a,uint32(b)+66)=uint8(p)
J=int32(*_u8(a,uint32(b)+65))
q=J+int32(uint32(p)>>(uint(c)%32))
*_u8(a,uint32(b)+65)=uint8(q)
K=int32(*_u8(a,uint32(b)+64))
r=K+int32(uint32(q)>>(uint(c)%32))
*_u8(a,uint32(b)+64)=uint8(r)
L=int32(*_u8(a,uint32(b)+63))
s=L+int32(uint32(r)>>(uint(c)%32))
*_u8(a,uint32(b)+63)=uint8(s)
N=int32(*_u8(a,uint32(b)+62))
t=N+int32(uint32(s)>>(uint(c)%32))
*_u8(a,uint32(b)+62)=uint8(t)
O=int32(*_u8(a,uint32(b)+61))
u=O+int32(uint32(t)>>(uint(c)%32))
*_u8(a,uint32(b)+61)=uint8(u)
P=int32(*_u8(a,uint32(b)+60))
Q=P+int32(uint32(u)>>(uint(c)%32))
*_u8(a,uint32(b)+60)=uint8(Q)
R=Fn22162(m,l0,l1,l2,l5,l6,l3,l4)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
v=R
goto d
}
func Fn22194(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,o,v,c,w,x,j,y,z,d,k,A,B,C,D int32
var p,q,E,F,l,G,H,I,J,K,L,r,N,O,P,e int32
var Q,R,S,T,U,V,W,n,s,X,Y,Z,f,aa,t,u int32
var g,ab,ac,h int32
_,_,_,_=w,A,K,U
i=0
b= *_i32(a,uint32(l0)+140)
o= *_i32(a,uint32(l0)+4)
if o==i{goto g
}
v= *_i32(a,uint32(o)+4)
c=v
h:w=Fn17932(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j= *_i32(a,uint32(l1))
if j==0{d=i
goto e
}
y= *_i32(a,uint32(j)+4)
if y!=4{d=i
goto e
}
z= *_i32(a,uint32(j)+8)
d=z
e:if b==0{goto c
}
k= *_i32(a,uint32(l1)+12)
if k==0{goto i
}
C= *_i32(a,uint32(k)+4)
if C!=4{goto c
}
D= *_i32(a,uint32(k)+8)
if d!=0{goto j
}
p=8496992
k:q=Fn18003(m,c,D,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if q==0{goto c
}
Fn17981(m,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l=0
G= *_i32(a,uint32(l1)+12)
H= *_i32(a,uint32(l1))
I=Fn20073(m,b,l,l,G,H,9324027,l,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto l
}
c:K=Fn17933(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
r= *_i32(a,uint32(l1)+12)
if r==0{goto b
}
N= *_i32(a,uint32(l1))
O=Fn20070(m,b+4,r,N,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto m
}
e=0
Q= *_i32(a,uint32(l1)+12)
R= *_i32(a,uint32(l1))
S=Fn20073(m,b,e,e,Q,R,9324027,e,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto b
}
h=e
d:return h
g:c=0
goto h
a:return 0
b:n= *_i32(a,uint32(b+4))
if n==0{goto f
}
s=0
X=Fn22143(m,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{h=s
goto d
}
Z= *_i32(a,uint32(b))
if Z==0{goto f
}
f=Fn18082(m,n)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if f<=0{h=s
goto d
}
*_i32(a,uint32(l0)+132)=f
*_i32(a,uint32(b)+12)=f
t=256
u=f<<3&2147483584
if uint32(t)<=uint32(u){goto n
}
g=u
o: *_i32(a,uint32(l0)+64)=g
*_i32(a,uint32(l0)+80)=int32(uint32(g)>>4)
*_i32(a,uint32(l0)+72)=int32(uint32(g)>>3)
f:ab=Fn22142(m,l0,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
h=ab
goto d
l:U=Fn17935(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn20071(m,b+4,q)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
i:A=Fn17935(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
j:p=d
goto k
m:return 0
n:g=t
goto o
}
func Fn22412(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,Q,b,z,R,S,A,T,B,U,V,W,C,X,Y,j int32
var Z,aa,k,e,l,ab,n,ac,D,E,ad,F,f,o,ae,p int32
var af,G,H,ag,I,g,q,ah,r,ai,J,K,aj,L,s,ak int32
var al,am,an,ao,ap,h,aq,ar,as,t,at,d,u,N,O,P int32
var v,au,av,aw,ax,w,x,ay,y,az,aA,i int32
c=0
Q=m.G0
b=Q-32
m.G0=b
if l0==c{i=c
goto c
}
if l1==0{goto h
}
*_i32(a,uint32(l0))=l1
B=l1
i:U= *_i32(a,uint32(l0)+312)
V= *_i32(a,uint32(B)+4)
W= *_i32(a,uint32(V)+4)
if U!=W{i=c
goto c
}
*_i32(a,uint32(l0)+572)=0
C=l0+316
X=Fn18863(m,b+4,C,256)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto e
}
j=b+4
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z)+4)
k= *_i32(a,uint32(aa))
e=k
l=9393944
j:ab=int32(*_i8(a,uint32(e)))
n=Fn18778(m,ab)
a=m.M
ac=int32(*_i8(a,uint32(l)))
D=Fn18778(m,ac)
a=m.M
if n!=D{F=D
goto k
}
E=1
ad=int32(*_u8(a,uint32(e)))
if ad!=0{e=e+E
l=l+E
goto j
}
F=n
k:if n-F==0{s=24557853
goto f
}
f=k
o=9386335
l:ae=int32(*_i8(a,uint32(f)))
p=Fn18778(m,ae)
a=m.M
af=int32(*_i8(a,uint32(o)))
G=Fn18778(m,af)
a=m.M
if p!=G{I=G
goto m
}
H=1
ag=int32(*_u8(a,uint32(f)))
if ag!=0{f=f+H
o=o+H
goto l
}
I=p
m:if p-I==0{s=24557864
goto f
}
g=k
q=9372050
n:ah=int32(*_i8(a,uint32(g)))
r=Fn18778(m,ah)
a=m.M
ai=int32(*_i8(a,uint32(q)))
J=Fn18778(m,ai)
a=m.M
if r!=J{L=J
goto o
}
K=1
aj=int32(*_u8(a,uint32(g)))
if aj!=0{g=g+K
q=q+K
goto n
}
L=r
o:if r-L!=0{h=c
goto d
}
s=24557875
f:ak=Fn21668(m,j)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{h=c
goto d
}
am=Fn21663(m,j,-1,s,11)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{h=c
goto d
}
ao=Fn21669(m,j)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h=base.B2i32(ao!=0)
d:if h==0{goto e
}
aq=Fn18868(m,b+4)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto p
}
e:Fn18876(m,b+4)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b: *_i32(a,uint32(l0)+580)=l3
*_i32(a,uint32(l0)+576)=0
az=Fn22420(m,l0,l2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
i=az
c:m.G0=b+32
return i
h:z= *_i32(a,uint32(l0))
if z!=0{B=z
goto i
}
Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9130069,187,8499354)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
A=0
Fn17930(m,57,114,A,A)
a=m.M
T=m.ExcPending
if T==0{i=c
goto c
}
a:return 0
p:t=l0+572
if t==0{goto q
}
at= *_i32(a,uint32(b+4)+12)
*_i32(a,uint32(t))=at
q:d=b+4
u=0
N= *_i32(a,uint32(d)+4)
if N==u{goto r
}
v=N
s:au=int32(*_u8(a,uint32(d)+24))
if au&1!=0{goto t
}
ax= *_i32(a,uint32(d)+8)
w=v+ax
g:x=w
u:Fn18876(m,b+4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if x==0{goto b
}
y= *_i32(a,uint32(t))
if y==0{goto b
}
if y==0{goto b
}
base.MemoryCopy(m,C,x,y)
goto b
r:O= *_i32(a,uint32(d))
if O==0{w=u
goto g
}
P= *_i32(a,uint32(O)+4)
if P==0{w=u
goto g
}
v=P
goto s
t:av= *_i32(a,uint32(d)+16)
aw= *_i32(a,uint32(d)+8)
x=v+av-aw
goto u
}
func Fn22577(m*base.Module,l0 int32)int32{a:=m.M
var b,r,e,i,s,j,k,l,t,n,d,u,v,w,o,x int32
var c,y,z,A,B,p,C,D,f,E,g,F,h,G,H,I int32
var J,K,L,N,O,P,Q int32
var q int64
b=Fn18827(m,344,9130214,358)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b!=0{goto e
}
f:return 0
a:return 0
e:base.MemoryCopy(m,b,l0,int32(344))
*_i32(a,uint32(b)+336)=0
q=0
*_i64(a,uint32(b)+324)=q
*_i64(a,uint32(b)+4)=q
e= *_i32(a,uint32(l0)+8)
if e!=0{goto g
}
j=0
h: *_i32(a,uint32(b)+8)=j
k= *_i32(a,uint32(l0)+4)
if k!=0{goto i
}
j:n=0
d= *_i32(a,uint32(l0)+324)
if d!=0{goto k
}
o=n
l: *_i32(a,uint32(b)+324)=o
x= *_i32(a,uint32(l0)+328)
if x!=0{goto m
}
p=n
n:C= *_i32(a,uint32(l0)+336)
if C==0{goto d
}
D= *_i32(a,uint32(l0)+340)
f=Fn18826(m,D,9130214,391)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+336)=f
if f==0{h=p
goto b
}
g= *_i32(a,uint32(l0)+340)
*_i32(a,uint32(b)+340)=g
if g==0{goto d
}
F= *_i32(a,uint32(l0)+336)
base.MemoryCopy(m,f,F,g)
d:return b
b:Fn17985(m,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+324)
Fn17981(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i64(a,uint32(b)+324)=0
J= *_i32(a,uint32(b)+8)
Fn17726(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+4)
Fn18829(m,L,9130214,348)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+336)
Fn18829(m,O,9130214,349)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn18829(m,b,9130214,350)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto f
c:h=0
goto b
g:i= *_i32(a,uint32(e)+28)
*_i32(a,uint32(e)+28)=i+1
if base.B2i32(0<i)==0{goto c
}
s= *_i32(a,uint32(l0)+8)
j=s
goto h
i:l=Fn18840(m,k,9130214,374)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+4)=l
if l==0{goto c
}
goto j
k:u= *_i32(a,uint32(d)+16)
if u==0{goto o
}
p:w= *_i32(a,uint32(l0)+324)
o=w
goto l
o:v= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=v+1
goto p
m:c=Fn17984(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+328)=c
if c==0{goto c
}
z= *_i32(a,uint32(l0)+328)
A=Fn17999(m,c,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{h=c
goto b
}
p=c
goto n
}
func Fn22607(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,b,q,d,r,g,c,s,t,u,v,w,h,x,y,z int32
var A,B,C,D,E,F,G,H,I,J,K,L,N,O,e,P int32
var Q,R,S,i,T,f,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,j,aj,k,l,n,ak,al,o int32
_,_,_,_,_,_,_,_,_=y,D,F,K,U,X,Z,ae,ag
p=m.G0
b=p-16
m.G0=b
q= *_i32(a,uint32(l0))
d=Fn20062(m,q,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b))= -1
g=0
if d==g{f=g
goto b
}
c=Fn17400(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c!=0{goto f
}
g:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9128357,248,8983485)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=0
Fn17930(m,9,524295,h,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=c
b:U=Fn17198(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17401(m,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
o=0
h:m.G0=b+16
return o
a:return 0
c:ak=Fn22603(m,l0,2,8805412,n,l,l3,l4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
o=ak
goto h
i:aj= *_i32(a,uint32(b))
if aj!=0{goto j
}
k=9328761
k:l=c
n=k
goto c
d:Fn17401(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
j=0
l=j
n=j
goto c
l:Z=Fn17932(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(c)+4)
ac=Fn17207(m,d,ab+24,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn17933(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn17198(m,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if e==ac{goto i
}
goto d
e:X=Fn17198(m,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto d
m:y=Fn17932(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(c)+4)
B=Fn17207(m,d,A,24)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn17933(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if B!=24{goto e
}
F=Fn17932(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+12)=H
I=Fn21051(m,b+12,b,b+8,b+4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn17933(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if I<=0{goto e
}
N= *_i32(a,uint32(b)+4)
O= *_i32(a,uint32(b)+8)
e=N+O
P=Fn17402(m,c,e+24)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto l
}
Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9128357,269,8983485)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
i=0
Fn17930(m,9,524295,i,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f=c
goto b
f:t=Fn17402(m,c,24)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto m
}
goto g
j:k=9328846
goto k
}
func Fn22745(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var al,b,c,H,I,J,K,r,C,L,s,t,i,N,am,O int32
var j,an,ao,D,k,ap,u,aq,P,ar,as,Q,at,au,R,av int32
var aw,S,d,g,T,U,V,W,v,E,X,w,x,l,Y,ax int32
var Z,n,F,o,ay,y,az,aa,aA,aB,ab,aC,aD,ac,aE,aF int32
var ad,e,h,ae,af,ag,ah,z,G,ai,A,B,p,aj,aG,ak int32
var q,aH int32
var f int64
_=an
al=m.G0
b=al+ -64
m.G0=b
f=0
*_i64(a,uint32(b)+56)=f
*_i64(a,uint32(b)+48)=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
if 65<=uint32(l2){goto f
}
if l2==0{goto d
}
base.MemoryCopy(m,b,l1,l2)
d:D=0
g:k=D+b
ap=int32(*_u8(a,uint32(k)))
u=54
aq=ap^u
*_u8(a,uint32(k))=uint8(aq)
P=k+1
ar=int32(*_u8(a,uint32(P)))
as=ar^u
*_u8(a,uint32(P))=uint8(as)
Q=k+2
at=int32(*_u8(a,uint32(Q)))
au=at^u
*_u8(a,uint32(Q))=uint8(au)
R=k+3
av=int32(*_u8(a,uint32(R)))
aw=av^u
*_u8(a,uint32(R))=uint8(aw)
S=D+4
if S!=64{D=S
goto g
}
d=l0+392
base.MemoryFill(m,l0+408,int32(0),int32(76))
*_i64(a,uint32(d)+8)=1167088121787636990
*_i64(a,uint32(d))= -1167088121787636991
g=64
T= *_i32(a,uint32(d)+20)
U= *_i32(a,uint32(d)+16)
V=U+512
if uint32(V)<uint32(U){goto h
}
W=T
i: *_i32(a,uint32(d)+16)=V
*_i32(a,uint32(d)+20)=W+0
v= *_i32(a,uint32(d)+88)
if v!=0{goto j
}
x=b
l=g
k:Y=int32(uint32(l)>>6)
if Y!=0{goto l
}
Z=x
n=l
m:if n==0{goto b
}
*_i32(a,uint32(d)+88)=n
if n==0{goto b
}
base.MemoryCopy(m,l0+416,Z,n)
b:F=0
n:o=F+b
ay=int32(*_u8(a,uint32(o)))
y=106
az=ay^y
*_u8(a,uint32(o))=uint8(az)
aa=o+1
aA=int32(*_u8(a,uint32(aa)))
aB=aA^y
*_u8(a,uint32(aa))=uint8(aB)
ab=o+2
aC=int32(*_u8(a,uint32(ab)))
aD=aC^y
*_u8(a,uint32(ab))=uint8(aD)
ac=o+3
aE=int32(*_u8(a,uint32(ac)))
aF=aE^y
*_u8(a,uint32(ac))=uint8(aF)
ad=F+4
if ad!=64{F=ad
goto n
}
e=l0+484
base.MemoryFill(m,l0+500,int32(0),int32(76))
*_i64(a,uint32(e)+8)=1167088121787636990
*_i64(a,uint32(e))= -1167088121787636991
h=64
ae= *_i32(a,uint32(e)+20)
af= *_i32(a,uint32(e)+16)
ag=af+512
if uint32(ag)<uint32(af){goto o
}
ah=ae
p: *_i32(a,uint32(e)+16)=ag
*_i32(a,uint32(e)+20)=ah+0
z= *_i32(a,uint32(e)+88)
if z!=0{goto q
}
B=b
p=h
r:aj=int32(uint32(p)>>6)
if aj!=0{goto s
}
ak=B
q=p
t:if q==0{goto c
}
*_i32(a,uint32(e)+88)=q
if q==0{goto c
}
base.MemoryCopy(m,l0+508,ak,q)
c:Fn18832(m,b,64)
a=m.M
aH=m.ExcPending
if aH!=0{goto e
}
m.G0=b- -64
return
f:c=l0+392
base.MemoryFill(m,l0+408,int32(0),int32(76))
*_i64(a,uint32(c)+8)=1167088121787636990
*_i64(a,uint32(c))= -1167088121787636991
if l2==0{goto a
}
H= *_i32(a,uint32(c)+20)
I= *_i32(a,uint32(c)+16)
J=I+l2<<3
if uint32(J)<uint32(I){goto u
}
K=H
v: *_i32(a,uint32(c)+16)=J
*_i32(a,uint32(c)+20)=K+int32(uint32(l2)>>29)
r= *_i32(a,uint32(c)+88)
if r!=0{goto w
}
t=l1
i=l2
x:N=int32(uint32(i)>>6)
if N!=0{goto y
}
O=t
j=i
z:if j==0{goto a
}
*_i32(a,uint32(c)+88)=j
if j==0{goto a
}
base.MemoryCopy(m,l0+416,O,j)
a:an=Fn20624(m,b,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto e
}
goto d
u:K=H+1
goto v
y:Fn20622(m,c,t,N)
a=m.M
O=t+i&-64
j=i&63
goto z
A:if l2!=0{goto B
}
C:am= *_i32(a,uint32(c)+88)
*_i32(a,uint32(c)+88)=am+l2
goto a
w:C=l0+416
L=C+r
if uint32(l2+r|l2)<64{goto A
}
s=64-r
if s!=0{goto D
}
E:Fn20622(m,c,C,1)
a=m.M
base.MemoryFill(m,C,int32(0),int32(68))
t=l1+s
i=l2-s
goto x
D:base.MemoryCopy(m,L,l1,s)
goto E
B:base.MemoryCopy(m,L,l1,l2)
goto C
e:return
h:W=T+1
goto i
l:Fn20622(m,d,x,Y)
a=m.M
Z=x+l&-64
n=l&63
goto m
F:base.MemoryCopy(m,X,b,g)
ax= *_i32(a,uint32(d)+88)
*_i32(a,uint32(d)+88)=ax+g
goto b
j:E=l0+416
X=E+v
if uint32(g+v|g)<64{goto F
}
w=64-v
if w!=0{goto G
}
H:Fn20622(m,d,E,1)
a=m.M
base.MemoryFill(m,E,int32(0),int32(68))
x=b+w
l=g-w
goto k
G:base.MemoryCopy(m,X,b,w)
goto H
o:ah=ae+1
goto p
s:Fn20622(m,e,B,aj)
a=m.M
ak=B+p&-64
q=p&63
goto t
I:base.MemoryCopy(m,ai,b,h)
aG= *_i32(a,uint32(e)+88)
*_i32(a,uint32(e)+88)=aG+h
goto c
q:G=l0+508
ai=G+z
if uint32(h+z|h)<64{goto I
}
A=64-z
if A!=0{goto J
}
K:Fn20622(m,e,G,1)
a=m.M
base.MemoryFill(m,G,int32(0),int32(68))
B=b+A
p=h-A
goto r
J:base.MemoryCopy(m,ai,b,A)
goto K
}
func Fn23078(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,j,k,e,l,n,f,o,p,q,r,s,t,u,v int32
var g,w,c,h,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,i,K,L int32
b= *_i32(a,uint32(l0)+4)
switch l1-206{case 0,35,36,48,50:goto c
default:case 12,13,42,44,64,75,77,80,87,91,108:goto d
case 17,27,28,40,43,45,49,51,58,65,74,76,107:goto e
case 34,41,53,54,59:goto f
case 37:goto g
case 47,103:goto h
case 60,67:goto i
case 70,104,105,106,109:goto j
case 83,88:goto k
case 85:goto l
case 111,112,113:goto m
}
b:return
m:i= *_i32(a,uint32(l2)+4)
if i==0{goto b
}
K= *_i32(a,uint32(b))
Fn22853(m,K,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
l:H= *_i32(a,uint32(b))
I= *_i32(a,uint32(l2)+4)
Fn22854(m,H,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
k:E= *_i32(a,uint32(b))
F= *_i32(a,uint32(l2))
Fn22851(m,E,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
j:B= *_i32(a,uint32(b))
C= *_i32(a,uint32(l2))
Fn23323(m,B,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
i:y= *_i32(a,uint32(b))
z= *_i32(a,uint32(l2))
Fn22854(m,y,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
h:g= *_i32(a,uint32(l2))
if g==0{goto b
}
w= *_i32(a,uint32(b))
c=g
n:h= *_i32(a,uint32(c)+36)
Fn23323(m,w,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if h!=0{c=h
goto n
}
goto b
g:t= *_i32(a,uint32(b))
u= *_i32(a,uint32(l2))
Fn23325(m,t,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
f:q= *_i32(a,uint32(b))
r= *_i32(a,uint32(l2))
Fn23321(m,q,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
e:f= *_i32(a,uint32(l2))
if f==0{goto b
}
o= *_i32(a,uint32(b))
Fn23061(m,o,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
d:e= *_i32(a,uint32(l2))
if e==0{goto b
}
l= *_i32(a,uint32(b))
Fn22853(m,l,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
c:d= *_i32(a,uint32(l2))
if d==0{goto b
}
j= *_i32(a,uint32(b))
Fn23322(m,j,d,1)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
}
func Fn23276(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var E,e,c,s,F,G,i,b,H,t,u,v,j,k,I,d int32
var w,J,x,K,y,z,f,L,A,g,l,n,o,N,B int32
var p,C,O,P,Q,q,h,r,D int64
E=m.G0
e=E-16
m.G0=e
p= *_i64(a,uint32(l2))
c=2
d:if c<l1{c=c<<1
goto d
}
s= *(*int32)(unsafe.Add(a,_consts[111]))
if s!=0{goto e
}
f:i=c*60+16
b=Fn22859(m,base.I64_extend_i32_u(i))
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b!=0{goto g
}
h:t=0
*_i32(a,uint32(l3))=t
n=7
o=t
r=p
c:Fn23233(m,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l3))=0
B=n
D=r
i: *_i64(a,uint32(l2))=D
m.G0=e+16
return B
g:if i!=0{goto j
}
k:u=b+16
*_i32(a,uint32(b)+12)=u
v=0
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=c
*_i32(a,uint32(l3))=b
*_i32(a,uint32(b)+8)=u+c*56
if l1<=v{g=0
l=1
h=p
goto b
}
j=0
C=p
k=1
l:I= *_i32(a,uint32(b)+12)
d=I+j
w=Fn23338(m,l0,d,l0+48,C)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if w==0{goto m
}
z=w
n:Q= *_i64(a,uint32(d+8))
n=z
o=b
r=Q
goto c
e:F=m.T0[s].(func(*base.Module,int32)int32)(m,100)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto h
}
goto f
a:return 0
j:base.MemoryFill(m,b,int32(0),i)
goto k
b:if l!=0{B=g
D=h
goto i
}
n=g
o=b
r=h
goto c
o:g=f
l=A
h=q
goto b
p:f=Fn23337(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
q= *_i64(a,uint32(y))
A=base.B2i32(f==0)
if l1<=k{g=f
l=A
h=q
goto b
}
if f==0{j=j+56
C=q
k=k+1
goto l
}
goto o
m: *_i64(a,uint32(e)+8)=0
x=Fn23339(m,d,e+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
y=d+8
O= *_i64(a,uint32(e)+8)
P= *_i64(a,uint32(d))
*_i64(a,uint32(y))=O+P
if x==0{goto p
}
z=x
goto n
}
func Fn23604(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,b,i,p,q,r,s,t,u,v,d,j,w,k,l,x int32
var c,y,f,z,A,B,C,e,n,g,D,E,F,G,H,I int32
var h,J int32
_=A
o=m.G0
b=o-16
m.G0=b
i= *_i32(a,uint32(l0)+8)
if i==0{goto d
}
d=i
e:j=int32(*_u8(a,uint32(l0)+19))
if j==0{goto f
}
l=j-1
*_u8(a,uint32(l0)+19)=uint8(l)
x= *_i32(a,uint32(l0+l&255<<2)+136)
c=x
g:if l1<=1{goto h
}
i:f= *_i32(a,uint32(d)+108)
z= *_i32(a,uint32(d)+112)
if z<=f{goto j
}
*_i32(a,uint32(d)+108)=f+1
C= *_i32(a,uint32(d)+104)
e=C+f*20
*_i32(a,uint32(e)+16)=0
*_i32(a,uint32(e)+12)=l2
*_i32(a,uint32(e)+8)=c
*_i32(a,uint32(e)+4)=l1
*_i32(a,uint32(e))=146
k:n= *_i32(a,uint32(l0)+120)
if n!=0{goto l
}
g=l0
m:D=int32(*_u16(a,uint32(g)+27))
E=D|2
*_u16(a,uint32(g)+27)=uint16(E)
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+16)
H= *_i32(a,uint32(G+l2<<4))
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=H
Fn23496(m,l0,9095576,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if c==0{goto b
}
h=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(h){goto b
}
J=h+1
*_u8(a,uint32(l0)+19)=uint8(J)
*_i32(a,uint32(l0+h<<2)+136)=c
b:m.G0=b+16
return
d:p= *_i32(a,uint32(l0)+120)
if p!=0{goto c
}
q= *_i32(a,uint32(l0))
r=int32(*_u8(a,uint32(q)+80))
if r&8!=0{goto c
}
s=int32(*_u16(a,uint32(l0)+27))
t=s|128
*_u16(a,uint32(l0)+27)=uint16(t)
c:u=Fn23043(m,l0)
a=m.M
v=m.ExcPending
if v==0{d=u
goto e
}
a:return
f:w= *_i32(a,uint32(l0)+48)
k=w+1
*_i32(a,uint32(l0)+48)=k
c=k
goto g
h:Fn22913(m,l0,9151438,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto i
j:A=Fn23055(m,d,146,l1,c,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto k
l:g=n
goto m
}
func Fn23797(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,f,n,o,p,q,b,g,r,s,t,u,v,w,x,h int32
var y,i,j,z,A,d,k,B,C,D,E,F,G,H,e,l int32
var I,J,K,L int32
var N,O,P,Q,R int64
_,_=D,K
c= *_i32(a,uint32(l2))
f= *_i32(a,uint32(l0)+8)
n=int32(*_i16(a,uint32(f)+16))
if 0<=n{goto d
}
q= *_i32(a,uint32(f)+8)
b=q
e:if b==0{goto a
}
g=int32(*_u16(a,uint32(b)+16))
N=int64(*_u16(a,uint32(c)+16))
if int64(1)<<(uint(N)%64)&-6148914691236517206!=0{goto f
}
if g&65535!=0{goto g
}
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+20)
*_i32(a,uint32(b)+20)=H
e= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+16)=e
Q= *_i64(a,uint32(c))
*_i64(a,uint32(b))=Q
R= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=R
l=e& -4097
*_u16(a,uint32(b)+16)=uint16(l)
if e&18==0{goto a
}
I=int32(*_u8(a,uint32(c)+17))
if I&32!=0{goto a
}
J=l|16384
*_u16(a,uint32(b)+16)=uint16(J)
K=Fn22989(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
a:return
d:o=Fn23012(m,l0,40)
a=m.M
p=m.ExcPending
if p==0{b=o
goto e
}
b:return
f:if g&65535==0{goto a
}
r=1
*_u8(a,uint32(l0)+25)=uint8(r)
*_i32(a,uint32(l0)+20)= -1
return
g:s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(s)+8)
u= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(u)+104)
w= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(v+w*20-4))
h=Fn23249(m,b,c,x)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
i=0
if t!=0{goto h
}
j=base.B2i32(h<=i)
i:if j==0{goto j
}
F=1
*_u8(a,uint32(l0)+25)=uint8(F)
*_i32(a,uint32(l0)+20)= -1
return
h:j=base.B2i32(i<=h)
goto i
j:z=int32(*_u8(a,uint32(b)+17))
if z&144!=0{goto k
}
c:d= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+16)=d
O= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=O
P= *_i64(a,uint32(c))
*_i64(a,uint32(b))=P
k=d& -4097
*_u16(a,uint32(b)+16)=uint16(k)
if d&18==0{goto a
}
B=int32(*_u8(a,uint32(c)+17))
if B&32!=0{goto a
}
C=k|16384
*_u16(a,uint32(b)+16)=uint16(C)
D=Fn22989(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
return
k:Fn22918(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto c
goto c
}
func Fn23873(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,e,n,o,u,v,w,x,h,b,j,y,z,p,f,A int32
var B,C,D,q,E,F,G,g,r,H,I,s,k,J,d,K int32
var t,L,N,c int64
var l float64
_,_=D,F
i=0
t=0
e= *_i32(a,uint32(l2))
if e==i{h=i
goto c
}
n=int32(*_u16(a,uint32(e)+16))
o=514
if n&o!=o{goto d
}
u=int32(*_u8(a,uint32(e)+18))
if u!=1{goto d
}
v= *_i32(a,uint32(e)+8)
h=v
c:b= *_i32(a,uint32(l2)+4)
j=int32(*_u16(a,uint32(b)+16))
if j&36!=0{goto f
}
if j&8!=0{goto g
}
if j&18==0{c=t
goto a
}
y= *_i32(a,uint32(b)+8)
if y==0{c=t
goto a
}
z=m.G0
p=16
f=z-p
m.G0=f
*_i64(a,uint32(f)+8)=0
A= *_i32(a,uint32(b)+8)
B= *_i32(a,uint32(b)+12)
C=int32(*_u8(a,uint32(b)+18))
D=Fn23037(m,A,f+8,B,C)
a=m.M
N= *_i64(a,uint32(f)+8)
m.G0=f+p
c=N
a:q=1
*_i32(a,uint32(l0)+20)=q
E= *_i32(a,uint32(l0))
F=Fn22917(m,E,h,-1,q,-1)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
g=base.I32_wrap_i64(c)
if g!=0{goto h
}
r= -1
i: *_i32(a,uint32(l0)+20)=r
H= *_i32(a,uint32(l0))
I=int32(*_u8(a,uint32(H)+16))
if I&1!=0{goto j
}
k:return
d:if n&1!=0{h=i
goto c
}
w=Fn22866(m,e,1)
a=m.M
x=m.ExcPending
if x==0{h=w
goto c
}
e:return
f:L= *_i64(a,uint32(b))
c=L
goto a
g:l= *_f64(a,uint32(b))
if base.F64_lt(l,float64(-9.223372036854775e+18))!=0{goto l
}
if base.F64_gt(l,float64(9.223372036854775e+18))!=0{goto m
}
c=base.I64_trunc_sat_f64_s(l)
goto a
l:c=int64(-9223372036854775807-1)
goto a
m:c=9223372036854775807
goto a
h:r=g
goto i
j:switch g-100{case 0:goto n
case 1:goto o
default:}
if g==516{d=9269090
goto b
}
s=8646069
k=g&255
if 28<uint32(k){d=s
goto b
}
if int32(1)<<(uint(k)%32)&21037060!=0{d=s
goto b
}
J= *_i32(a,uint32(k<<2)+uint32(_consts[112]))
d=J
b:Fn22991(m,l0,d,-1,1,0)
a=m.M
K=m.ExcPending
if K!=0{goto e
}
goto k
o:d=8953956
goto b
n:d=8953370
goto b
}
func Fn24045(m*base.Module,l0 int32)int32{a:=m.M
var l,b,g,n,s,t,c,h,o,u,v,d,i,p,w,x int32
var e,j,q,y,z,f,k,r,A,B int32
l=0
if l0==l{goto c
}
b=l
d:g=int32(*_u8(a,uint32(l0+b)))
n=int32(*_u8(a,uint32(b)+uint32(_consts[113])))
if g==n{goto e
}
s=int32(*_u8(a,uint32(g)+uint32(_consts[114])))
t=int32(*_u8(a,uint32(n)+uint32(_consts[114])))
if s==t{goto b
}
c=0
f:h=int32(*_u8(a,uint32(l0+c)))
o=int32(*_u8(a,uint32(c)+uint32(_consts[115])))
if h!=o{goto g
}
if h==0{goto a
}
h:c=c+1
goto f
c:return 0
b:b=b+1
goto d
a:return 1
e:if g==0{goto a
}
goto b
i:d=0
j:i=int32(*_u8(a,uint32(l0+d)))
p=int32(*_u8(a,uint32(d)+uint32(_consts[116])))
if i==p{goto k
}
w=int32(*_u8(a,uint32(i)+uint32(_consts[114])))
x=int32(*_u8(a,uint32(p)+uint32(_consts[114])))
if w!=x{goto l
}
m:d=d+1
goto j
g:u=int32(*_u8(a,uint32(h)+uint32(_consts[114])))
v=int32(*_u8(a,uint32(o)+uint32(_consts[114])))
if u==v{goto h
}
goto i
l:e=0
n:j=int32(*_u8(a,uint32(l0+e)))
q=int32(*_u8(a,uint32(e)+uint32(_consts[117])))
if j==q{goto o
}
y=int32(*_u8(a,uint32(j)+uint32(_consts[114])))
z=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
if y!=z{goto p
}
q:e=e+1
goto n
k:if i==0{goto a
}
goto m
p:f=0
r:k=int32(*_u8(a,uint32(l0+f)))
r=int32(*_u8(a,uint32(f)+uint32(_consts[118])))
if k!=r{goto s
}
if k==0{goto a
}
t:f=f+1
goto r
o:if j==0{goto a
}
goto q
s:A=int32(*_u8(a,uint32(k)+uint32(_consts[114])))
B=int32(*_u8(a,uint32(r)+uint32(_consts[114])))
if A==B{goto t
}
return 0
}
func Fn24075(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,k,y,z,l,n,A,B,C,D,E,F,G,H,I,J int32
var K,L,o,p,c,q,r,f,N,O,s,g,t,h,i,d int32
var u,P,Q,v,e,R,S,w,j,x int32
_,_=G,I
b= *_i32(a,uint32(l0)+36)
k= *_i32(a,uint32(l0))
if k==3{goto a
}
y= *_i32(a,uint32(l1))
if y!=k{goto a
}
z= *_i32(a,uint32(l1)+36)
l=z<<2
if l!=0{goto c
}
d:A= *_i32(a,uint32(l0)+36)
B= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+36)=A+B
C= *(*int32)(unsafe.Add(a,_consts[119]))
if C!=0{goto e
}
f:K= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[K].(func(*base.Module,int32))(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto g
}
o= *_i32(a,uint32(l0)+36)
if o<=b{goto b
}
c=o
h:q=1
r=b+q
f= *_i32(a,uint32(l0)+12)
if(c-b)&q!=0{goto i
}
t=f
h=b
j:if c==r{goto b
}
i=t
d=h<<2+l0+44
u=c-h
k:P= *_i32(a,uint32(d-4))
Q= *_i32(a,uint32(P)+12)
v=Q+1
if v<i{goto l
}
e=v
m: *_i32(a,uint32(l0)+12)=e
R= *_i32(a,uint32(d))
S= *_i32(a,uint32(R)+12)
w=S+1
if w<e{goto n
}
j=w
o: *_i32(a,uint32(l0)+12)=j
x=u-2
if x!=0{i=j
d=d+8
u=x
goto k
}
b:return
a:p=b+1
*_i32(a,uint32(l0)+36)=p
*_i32(a,uint32(l0+b<<2+40))=l1
c=p
goto h
c:n=40
base.MemoryCopy(m,l0+b<<2+n,l1+n,l)
goto d
e:D= *(*int32)(unsafe.Add(a,_consts[121]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,l1)
a=m.M
F=m.ExcPending
if F==0{G=28166848
H= *(*int32)(unsafe.Add(a,_consts[122]))
*(*int32)(unsafe.Add(a,_consts[122]))=H-E
I=28166884
J= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=J-1
goto f
}
g:return
i:N= *_i32(a,uint32(l0+40+b<<2))
O= *_i32(a,uint32(N)+12)
s=O+1
if s<f{goto p
}
g=s
q: *_i32(a,uint32(l0)+12)=g
t=g
h=r
goto j
p:g=f
goto q
l:e=i
goto m
n:j=e
goto o
}
func Fn24189(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var t,i,u,j,d,e,C,k,l,n,o,D,v,w,E,a int32
var x,p,y,q,f,g,F,c,r,s,G,z,H,A,B,h int32
_,_=C,F
if l0<=127{goto c
}
if uint32(l0)<=65535{goto d
}
A=40
if uint32(l0-66560)<uint32(A){goto e
}
B=l0
f:h=B
a:return h
c:if uint32(l0-65)<26{goto g
}
t=l0
h:return t
g:t=l0|32
goto h
d:i=0
u= -1
j=162
i:d=int32(uint32(i+j)>>1)
e=int32(*(*uint16)(unsafe.Add(b,uint32(d<<2)+uint32(_consts[124]))))
C=base.B2i32(uint32(l0)<uint32(e))
if uint32(l0)<uint32(e){goto j
}
k=d
k:if uint32(l0)<uint32(e){goto l
}
l=j
m:if uint32(l0)<uint32(e){goto n
}
n=d+1
o:if n<=l{i=n
u=k
j=l
goto i
}
o=k<<2
D=int32(*(*uint8)(unsafe.Add(b,uint32(o)+uint32(_consts[125]))))
v=int32(*(*uint16)(unsafe.Add(b,uint32(o)+uint32(_consts[124]))))
if uint32(D+v)<=uint32(l0){a=l0
goto b
}
w=int32(*(*uint8)(unsafe.Add(b,uint32(o)+uint32(_consts[126]))))
if w&(l0^v)&1!=0{a=l0
goto b
}
E=int32(*(*uint16)(unsafe.Add(b,uint32(w&254)+uint32(_consts[127]))))
a=(E+l0)&65535
b:if l1==0{h=a
goto a
}
x=0
p=125
y=x
q=x
p:f=base.I32_div_s(p+q,int32(2))
g=int32(*(*uint16)(unsafe.Add(b,uint32(f<<1)+uint32(_consts[128]))))
F=base.B2i32(uint32(a<<3|7)<uint32(g))
if uint32(a<<3|7)<uint32(g){goto q
}
c=f
r:if uint32(a<<3|7)<uint32(g){goto s
}
r=p
t:if uint32(a<<3|7)<uint32(g){goto u
}
s=f+1
v:if s<=r{p=r
y=c
q=s
goto p
}
if l1!=2{goto w
}
x:z=int32(*(*uint16)(unsafe.Add(b,uint32(c<<1)+uint32(_consts[128]))))
if uint32(int32(uint32(z)>>3)+z&7)<uint32(a){h=a
goto a
}
H=int32(*(*uint8)(unsafe.Add(b,uint32(c)+uint32(_consts[129]))))
return H&127
j:k=u
goto k
l:l=d-1
goto m
n:n=i
goto o
q:c=y
goto r
s:r=f-1
goto t
u:s=q
goto v
w:G=int32(*(*int8)(unsafe.Add(b,uint32(c)+uint32(_consts[129]))))
if G<0{h=a
goto a
}
goto x
e:B=l0+A
goto f
}
func Fn24282(m*base.Module,l0 int32)int32{a:=m.M
var r,s,t,f,u,v,d,w,k,x,y,b,e,z,A,l int32
var B,i,C,D,E,n,o,p,F,j,G,H,I,c,q,g int32
var h,J int32
r=m.G0
s=m.G4
if r-s<65536{goto f
}
t=m.G0
m.G0=t-32
f= *_i32(a,uint32(l0)+4)
if f!=0{goto g
}
h:d= *_i32(a,uint32(l0)+8)
if d!=0{goto i
}
k= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(l0)+20)
if uint32(k)<uint32(x){goto d
}
y=int32(*_u8(a,uint32(l0)+28))
if y&1!=0{goto d
}
h=0
b:J=m.G0
m.G0=J+32
return h
f:base.Wasm_trap_unreachable()
for{}
a:h=g
goto b
g:u= *_i32(a,uint32(f)+12)
v= *_i32(a,uint32(f)+4)
if uint32(u)<uint32(v){g=f
goto a
}
goto h
c:q= *_i32(a,uint32(l0)+4)
if q!=0{goto j
}
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+4)=c
k:g=c
goto a
i: *_i64(a,uint32(d)+8)=0
w= *_i32(a,uint32(d))
*_i32(a,uint32(l0)+8)=w
*_i32(a,uint32(d))=0
c=d
goto c
d:b= *_i32(a,uint32(l0)+12)
if b!=0{goto l
}
p= *_i32(a,uint32(l0)+24)
if 4294967275<uint32(p){goto m
}
F= *(*int32)(unsafe.Add(a,_consts[130]))
j=m.T0[F].(func(*base.Module,int32,int32)int32)(m,1,p+20)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
if j==0{g=0
goto a
}
H= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(j)+4)=H
I= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=I+1
c=j
goto c
l:e= *_i32(a,uint32(b))
if e!=0{goto n
}
l= *_i32(a,uint32(b)+4)
if 4294967275<uint32(l){goto o
}
B= *(*int32)(unsafe.Add(a,_consts[130]))
i=m.T0[B].(func(*base.Module,int32,int32)int32)(m,1,l+20)
a=m.M
C=m.ExcPending
if C!=0{goto e
}
if i==0{g=0
goto a
}
D= *_i32(a,uint32(b)+4)
*_i32(a,uint32(i)+4)=D
E= *_i32(a,uint32(l0)+16)
n=i
o=E
p: *_i32(a,uint32(l0)+16)=o+1
c=n
goto c
n: *_i64(a,uint32(e)+8)=0
z= *_i32(a,uint32(e))
*_i32(a,uint32(b))=z
*_i32(a,uint32(e))=0
A= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=A-1
n=e
o=k
goto p
o:h=0
goto b
e:return 0
m:h=0
goto b
j: *_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(q))=c
goto k
}
func Fn24343(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,i,c,y,e,z,A,j,k,B,C,D,l,n,o,E int32
var p,F,f,q,g,r,s,G,t,H,I,h,u,v,w,x int32
var b,J int32
d=l2
i=0
*_u16(a,uint32(l0)+4)=uint16(i)
c=43
if l1==i{b=c
goto a
}
y= *_i32(a,uint32(l1))
if y!= -1059136595{b=c
goto a
}
e= *_i32(a,uint32(l1)+20)
z= *_i32(a,uint32(l1)+4)
if z!= -1{goto d
}
if 17<uint32(d){b=c
goto a
}
if e!=0{b=c
goto a
}
e:n=int32(1)<<(uint(d)%32)
if n&30657==0{goto c
}
o=93
E=int32(*_u16(a,uint32(l1)+24))
if E!=0{b=o
goto a
}
p= *_i32(a,uint32(l1)+20)
if p==0{goto c
}
F=int32(*_u16(a,uint32(p)+84))
if F!=0{b=o
goto a
}
c:if d==5{goto f
}
g:if n&133695!=0{goto b
}
H=Fn25355(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto h
}
if H==0{goto b
}
b=93
a:if l3!=0{goto i
}
j:J=int32(*_u16(a,uint32(l0)+4))
return base.B2i32(J!=0)
d:if e==0{b=c
goto a
}
A= *_i32(a,uint32(e))
if A!=764702{b=c
goto a
}
j=e+16
k= *_i32(a,uint32(l1)+4)
B= *_i32(a,uint32(j)+8)
if uint32(k)<uint32(B){goto k
}
l=0
l:if 17<uint32(d){b=c
goto a
}
if l==l1{goto e
}
b=c
goto a
k:C= *_i32(a,uint32(j))
D= *_i32(a,uint32(C+k<<2))
l=D
goto l
b:h=int32(*_u16(a,uint32(l1)+24))
if 6<uint32(h){goto m
}
u=1
*_u16(a,uint32(l1+h<<(uint(u)%32))+26)=uint16(d)
v=h+u
*_u16(a,uint32(l1)+24)=uint16(v)
w=0
if d!=0{goto n
}
x=w
o: *_i32(a,uint32(l0))=x
*_u16(a,uint32(l0)+4)=uint16(v)
b=w
goto a
f:f= *_i32(a,uint32(l1)+20)
if f==0{goto b
}
q=int32(*_u16(a,uint32(f)+84))
if q==0{goto b
}
g=f+86
r=q
p:s=int32(*_u16(a,uint32(g)))
if 25<uint32((s-16384)&65535){goto q
}
G=int32(*_u8(a,uint32(s<<3)+uint32(_consts[131])))
if G!=0{b=93
goto a
}
q:t=r-1
if t!=0{g=g+2
r=t
goto p
}
goto g
h:return 0
m:b=93
goto a
n:x=l1
goto o
i: *_i32(a,uint32(l3))=b
goto j
}
func Fn24943(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,x,c,d,y,i,f,z,A,B,C,j,D,k,E,F int32
var G,h,H,I,l,J,n,K,e,L,N,O,o,P,Q,p int32
var R,q,r,S,s,T,U,t,V,W,u,X,Y,Z,v,w int32
var b int32
g=0
x=m.G0
c=x-16
m.G0=c
d=Fn25192(m,l1,8746280)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=0
*_i32(a,uint32(c)+12)=i
if d==i{goto e
}
f=d+100
z= *_i32(a,uint32(l0)+16)
A= *_i32(a,uint32(z)+28)
if A!=0{goto f
}
B=int32(*_u16(a,uint32(f)+12))
C=int32(*_u16(a,uint32(f)+14))
j=int32(uint32(B&C&32)>>5)
g:if j==0{goto h
}
F=int32(*_u8(a,uint32(d)+124))
G=int32(*_u8(a,uint32(d)+125))
if F&G&4==0{goto i
}
h=Fn24885(m,f,l0,0,c+12)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if h!=0{e=h
goto c
}
I= *_i32(a,uint32(c)+12)
if I!=1{e=h
goto c
}
l=0
J= *_i32(a,uint32(l0)+16)
n=Fn25192(m,J,8746280)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if n==0{e=l
goto c
}
*_i32(a,uint32(n)+88)=5
e=l
c:L= *_i32(a,uint32(c)+12)
if e|L!=0{b=e
goto b
}
N=int32(*_u8(a,uint32(d)+125))
O=int32(*_u8(a,uint32(d)+124))
o=N&O
if o&2!=0{goto j
}
if o&1!=0{goto k
}
Y=Fn24889(m,f,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
b=Y
b:m.G0=c+16
return b
a:return 0
e:b=2
goto b
f:j=1
goto g
h:D= *_i32(a,uint32(l0)+16)
k=Fn25192(m,D,8746280)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if k!=0{*_i32(a,uint32(k)+88)=0
b=g
goto b
}
b=g
goto b
i:e=g
goto c
j:P=Fn24942(m,l0,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b=P
goto b
d: *_i32(a,uint32(w)+88)=v
b=0
goto b
k:p=Fn25192(m,l1,8746280)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if p==0{goto l
}
q= *_i32(a,uint32(l1)+28)
if q==0{goto m
}
U= *_i32(a,uint32(q))
*_i32(a,uint32(c))=U
t=Fn24833(m,l0,p,8620258,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if t!=0{b=t
goto b
}
W= *_i32(a,uint32(l0)+16)
u=Fn25192(m,W,8746280)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if u!=0{v=7
w=u
goto d
}
b=0
goto b
l:b=2
goto b
m:r=0
S= *_i32(a,uint32(l0)+16)
s=Fn25192(m,S,8746280)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if s==0{b=r
goto b
}
v=r
w=s
goto d
}
func Fn24991(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,B,j,c,d,C,D,h,E,k,b,F,e,l,G int32
var n,o,H,I,p,J,q,K,f,L,N,r,O,s,P,Q int32
var R,S,t,T,U,V,u,i,v,w,g,x,y,W int32
z=m.G0
A=m.G4
if z-A<65536{goto d
}
B=m.G0
m.G0=B-32
j= *_i32(a,uint32(l1)+8)
if j!=0{goto e
}
f:y=0
g:W=m.G0
m.G0=W+32
return y
d:base.Wasm_trap_unreachable()
for{}
e:c=0
d=j
h:C= *_i32(a,uint32(l1)+4)
D=int32(*_u8(a,uint32(C+c)))
h=D&3
if h==0{g=d
goto a
}
E= *_i32(a,uint32(l1))
k= *_i32(a,uint32(E+c<<2))
b= *_i32(a,uint32(l0)+4)
if b<=0{goto b
}
F= *_i32(a,uint32(l0))
e=F+b<<3-8
l=b+1
i:G= *_i32(a,uint32(e))
if G!=k{goto j
}
o=e+4
H=int32(*_u16(a,uint32(o)))
I=H|h
*_u16(a,uint32(o))=uint16(I)
g=d
a:x=c+1
if uint32(x)<uint32(g){c=x
d=g
goto h
}
goto f
b:p= *_i32(a,uint32(l0)+8)
if uint32(b)<uint32(p){goto k
}
q=p+100
K= *(*int32)(unsafe.Add(a,_consts[130]))
f=m.T0[K].(func(*base.Module,int32,int32)int32)(m,q,8)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
if f==0{goto l
}
N= *_i32(a,uint32(l0)+8)
r=N<<3
if r!=0{goto m
}
n:s=int32(*_u8(a,uint32(l0)+12))
if s&1!=0{goto o
}
t=s
p:T=t|1
*_u8(a,uint32(l0)+12)=uint8(T)
*_i32(a,uint32(l0)+8)=q
*_i32(a,uint32(l0))=f
U= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(l1)+8)
u=f
i=U
v=V
q: *_i32(a,uint32(l0)+4)=i+1
w=u+i<<3
*_u16(a,uint32(w)+4)=uint16(h)
*_i32(a,uint32(w))=k
g=v
goto a
j:n=l-1
if 2<=n{e=e-8
l=n
goto i
}
goto b
k:J= *_i32(a,uint32(l0))
u=J
i=b
v=d
goto q
c:return 0
l:y=27
goto g
m:O= *_i32(a,uint32(l0))
base.MemoryCopy(m,f,O,r)
goto n
o:P= *_i32(a,uint32(l0))
Q= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[Q].(func(*base.Module,int32))(m,P)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
S=int32(*_u8(a,uint32(l0)+12))
t=S
goto p
}
func Fn25805(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,j,y,k,h,b,i,z,d,e,A,l,B,n,f,g int32
var o,C,p,q,D,r,s,t int32
var u,v,E,w,x,F float64
c=8-l2
j=Fn25825(m,l0,int32(4)<<(uint(c)%32))
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1))=j
k=int32(base.Ui32(int32(32768))>>(uint(l2)%32))
u=base.F64_mul(base.F64_convert_i32_s(l3),float64(1e-05))
h=int32(base.Ui32(int32(65536))>>(uint(l2)%32))-1
v=base.F64_div(float64(1),base.F64_convert_i32_u(h))
b=0
b:i=Fn25826(m,l0,512)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(j+b<<2))=i
if base.B2i32(uint32(l3-95000)<10001)==0{goto c
}
f=i
g=0
d:o=int32(int64(g<<(uint(c)%32))+int64(b))
if l2!=0{goto e
}
p=o
f: *_u16(a,uint32(f))=uint16(p)
q=int32(int64((g+1)<<(uint(c)%32))+int64(b))
if l2!=0{goto g
}
r=q
h: *_u16(a,uint32(f+2))=uint16(r)
s=g+2
if s!=256{f=f+4
g=s
goto d
}
i:t=b+1
if int32(uint32(t)>>(uint(c)%32))==0{b=t
goto b
}
return
a:return
c:d=i
e=0
j:E=Fn37887(m,base.F64_mul(v,base.F64_convert_i32_u(int32(int64(e<<(uint(c)%32))+int64(b)))),u)
a=m.M
w=float64(65535)
x=float64(0.5)
A=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(E,w),x)))
*_u16(a,uint32(d))=uint16(A)
l=2
F=Fn37887(m,base.F64_mul(v,base.F64_convert_i32_u(int32(int64((e+1)<<(uint(c)%32))+int64(b)))),u)
a=m.M
B=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(F,w),x)))
*_u16(a,uint32(d+l))=uint16(B)
n=e+l
if n!=256{d=d+4
e=n
goto j
}
goto i
e:C=base.I32_div_u_s(o*65535+k,h)
p=C
goto f
g:D=base.I32_div_u_s(q*65535+k,h)
r=D
goto h
}
func Fn26082(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,h,e,c,n,B,o,C,p,q,D,i,E,F,G,j int32
var r,k,s,t,u,v,H,I,J,w,d,x,y,K,z,L int32
var b,N,O,P,Q,l,f,R,S,A,T int32
if l4!=0{goto b
}
if l3!=0{base.MemoryCopy(m,l0,l1,l3)
return
}
a:return
c:if l3<=0{goto a
}
w=0
if l3!=1{goto d
}
f=w
e:R=int32(*_u8(a,uint32(l1+f)))
S=int32(*_u8(a,uint32(f+g)))
A=1
T=int32(uint32(R+S+A)>>(uint(A)%32))
*_u8(a,uint32(l0+f))=uint8(T)
goto a
b:g=l1+l2
if l4==128{goto c
}
if l3<=0{goto a
}
h=256-l4
if l3!=1{goto f
}
t=l0
u=l1
v=g
g:H=int32(*_u8(a,uint32(u)))
I=int32(*_u8(a,uint32(v)))
J=int32(uint32(h*H+l4*I+128)>>8)
*_u8(a,uint32(t))=uint8(J)
return
f:e=l0
c=l1
n=l3&2147483646
h:B=int32(*_u8(a,uint32(c)))
o=c+l2
C=int32(*_u8(a,uint32(o)))
p=128
q=8
D=int32(uint32(h*B+l4*C+p)>>(uint(q)%32))
*_u8(a,uint32(e))=uint8(D)
i=1
E=int32(*_u8(a,uint32(c+i)))
F=int32(*_u8(a,uint32(o+i)))
G=int32(uint32(h*E+l4*F+p)>>(uint(q)%32))
*_u8(a,uint32(e+i))=uint8(G)
j=2
r=e+j
k=c+j
s=n-j
if s!=0{e=r
c=k
n=s
goto h
}
if l3&1==0{goto a
}
t=r
u=k
v=k+l2
goto g
d:d=w
i:x=l0+d
y=l1+d
K=int32(*_u8(a,uint32(y)))
z=d+g
L=int32(*_u8(a,uint32(z)))
b=1
N=int32(uint32(K+L+b)>>(uint(b)%32))
*_u8(a,uint32(x))=uint8(N)
O=int32(*_u8(a,uint32(y+b)))
P=int32(*_u8(a,uint32(z+b)))
Q=int32(uint32(O+P+b)>>(uint(b)%32))
*_u8(a,uint32(x+b))=uint8(Q)
l=d+2
if l3&2147483646!=l{d=l
goto i
}
if l3&1==0{goto a
}
f=l
goto e
}
func Fn26929(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,i,j,k,l,n,o,c,p,x,y,q int32
var z,b,r,s,t,A,B,u,v,w int32
var C,D,E,F int64
d= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l1)+40)=d
e= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l1)+44)=e
f= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l1)+48)=f
g= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l1)+16)=g
h= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+24)=h
C= *_i64(a,uint32(l0)+48)
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1))=i
j= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+8)=j
k= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+4)=int32(uint32(i+k)>>(uint(k)%32))
l= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1)+12)=int32(uint32(j+l)>>(uint(l)%32))
n= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+20)=int32(uint32(g+n)>>(uint(n)%32))
*_i64(a,uint32(l1)+128)=C
o= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1)+28)=int32(uint32(h+o)>>(uint(o)%32))
c= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l1)+32)=c
p= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l1)+36)=p
x= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+104)=x
D= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l1)+108)=D
E= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(l1)+120)=E
y= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(l1)+116)=uint8(y)
q=8
z=int32(*_u8(a,uint32(l0)+1))
if z&q==0{s=c
t=0
}else{b=1
*_i32(a,uint32(l1)+48)=int32(uint32(f)>>(uint(b)%32))
*_i32(a,uint32(l1)+44)=int32(uint32(e)>>(uint(b)%32))
*_i32(a,uint32(l1)+40)=int32(uint32(d)>>(uint(b)%32))
*_i32(a,uint32(l1)+36)=p>>(uint(b)%32)
r=c>>(uint(b)%32)
*_i32(a,uint32(l1)+32)=r
s=r
t=q
}
*_i32(a,uint32(l1)+140)=t
F= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l1)+92)=F
A= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l1)+144)=A
B= *_i32(a,uint32(l0)+28)
u=base.I32_div_s(s-(B+31)&-32,int32(2))
v=0
if v<u{w=u
}else{w=v
}
*_i32(a,uint32(l1)+84)=w
return
}
func Fn27098(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var x,y,z,n,A,B,o,p,q,r,s,d,f,g,h,e int32
var b,i,j,c,t,u,v,C,k,l,D int32
var w int64
x= *_i32(a,uint32(l0)+uint32(_consts[133]))
if l1==x{goto d
}
e:if l0+313320!=0{goto f
}
g: *_i32(a,uint32(l0)+uint32(_consts[133]))=l1
*_i32(a,uint32(l0)+uint32(_consts[134]))=l2
n=Fn26111(m,8,l1*l2<<3)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[136]))=n
if n!=0{goto a
}
A= *_i32(a,uint32(l0)+uint32(_consts[140]))
Fn26098(m,A,2,8885739,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
a: *_i64(a,uint32(l0)+uint32(_consts[135]))=0
if l3<l4{goto h
}
o=l3
i:if l5<l6{goto j
}
p=l5
k:q=21344
r= *_i32(a,uint32(l0)+uint32(_consts[136]))
s=r
d=l3
f=l3<<9+l5<<3+l0+280552
g=l3*q
h=0
l:if d!=o{goto m
}
Fn37972(m,r,h,8,17316)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
return
d:y= *_i32(a,uint32(l0)+uint32(_consts[134]))
if y==l2{goto a
}
goto e
f:z= *_i32(a,uint32(l0)+uint32(_consts[136]))
Fn26114(m,z)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[133]))=0
w=0
*_i64(a,uint32(l0)+uint32(_consts[139]))=w
*_i64(a,uint32(l0)+uint32(_consts[136]))=w
goto g
b:return
h:o=l4
goto i
j:p=l6
goto k
m:e=l5
b=s
i=f
j=l5*q
c=h
n:if e==p{goto o
}
t= *_i32(a,uint32(l0)+uint32(_consts[137]))
u=e+d*t
if u<l7{k=b
l=c
goto c
}
if l8<u{k=b
l=c
goto c
}
*_i32(a,uint32(b))=i
v=c+1
*_i32(a,uint32(l0)+uint32(_consts[135]))=v
C= *_i32(a,uint32(l0)+uint32(_consts[138]))
*_i32(a,uint32(b)+4)=C+g*t+j
k=b+8
l=v
c:e=e+1
b=k
i=i+8
j=j+21344
c=l
goto n
o:s=b
d=d+1
f=f+512
g=g+21344
h=c
goto l
}
func Fn27126(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,an,w,a5,x,y,h,b,i,z,ao,A,ap,a6,B,a7 int32
var a8,C,a9,aq,ar,ba,as,at,D,E,bb,F,au,j,c,k int32
var G,av,H,aw,bc,I,bd,be,J,bf,ax,ay,bg,az,aA,aB int32
var K,bh,L,aC,l,d,n,N,aD,O,aE,bi,P,bj,bk,Q int32
var bl,aF,aG,bm,aH,aI,R,aJ,bn,bo,bp,S,bq,T,U,o int32
var e,p,V,aK,W,aL,br,X,bs,bt,Y,bu,aM,aN,bv,aO int32
var aP,Z,aa,bw,ab,aQ,q,f,r,ac,aR,ad,aS,bx,ae,by int32
var bz,af,bA,aT,aU,bB,aV,aW,aX,ag,bC,ah,aY,s,g,t int32
var ai,aZ,aj,a0,bD,ak,bE,bF,al,bG,a1,a2,bH,a3,a4,am int32
var bI,bJ,bK int32
var u,bL,bM,bN,bO int64
v=0
u=0
*_i64(a,uint32(l1)+24)=u
*_i64(a,uint32(l1)+16)=u
*_i64(a,uint32(l1)+8)=u
*_i64(a,uint32(l1))=u
an=base.B2i32(l0!=7)
if an==v{goto g
}
D=v
h: *_u16(a,uint32(l1))=uint16(D)
*_u16(a,uint32(l1)+12)=uint16(D)
E=32
bb=int32(*_u16(a,uint32(l2)+2))
F=(bb+23)&65535
au=0
j=au
c=au
i:if j!=0{goto j
}
k=2
k:if E<=int32(int64(int32(3)<<(uint(k)%32))+int64(c)){goto l
}
bd=Fn27066(m,l3)
a=m.M
if bd!=0{goto m
}
be=Fn27065(m,l3,k)
a=m.M
J=be+c
n:if uint32(F<<1)<=uint32(E){goto o
}
ax=31
ay=65535
bg=Fn26914(m,(ax-F)&ay,J&ay)
a=m.M
az=ax-bg
p:aB=az&65535-23
*_u16(a,uint32(l1)+2)=uint16(aB)
*_u16(a,uint32(l1)+10)=uint16(aB)
K=64
bh=int32(*_u16(a,uint32(l2)+4))
L=(bh+17)&65535
aC=0
l=aC
d=aC
q:if l!=0{goto r
}
n=3
s:if K<=int32(int64(int32(3)<<(uint(n)%32))+int64(d)){goto t
}
bj=Fn27066(m,l3)
a=m.M
if bj!=0{goto u
}
bk=Fn27065(m,l3,n)
a=m.M
Q=bk+d
v:if uint32(L<<1)<=uint32(K){goto w
}
aF=63
aG=65535
bm=Fn26914(m,(aF-L)&aG,Q&aG)
a=m.M
aH=aF-bm
x:R=aH&65535-17
*_u16(a,uint32(l1)+4)=uint16(R)
*_u16(a,uint32(l1)+8)=uint16(R)
aJ=0
bn=int32(*_u16(a,uint32(l1)+2))
bo=int32(*_u16(a,uint32(l1)))
bp=aJ-(bn+(bo+R))<<1
*_u16(a,uint32(l1)+6)=uint16(bp)
if an==aJ{goto y
}
Z=v
z: *_u16(a,uint32(l1)+16)=uint16(Z)
*_u16(a,uint32(l1)+28)=uint16(Z)
aa=32
bw=int32(*_u16(a,uint32(l2)+18))
ab=(bw+23)&65535
aQ=0
q=aQ
f=aQ
A:if q!=0{goto B
}
r=2
C:if aa<=int32(int64(int32(3)<<(uint(r)%32))+int64(f)){goto D
}
by=Fn27066(m,l3)
a=m.M
if by!=0{goto E
}
bz=Fn27065(m,l3,r)
a=m.M
af=bz+f
F:if uint32(ab<<1)<=uint32(aa){goto G
}
aT=31
aU=65535
bB=Fn26914(m,(aT-ab)&aU,af&aU)
a=m.M
aV=aT-bB
H:aX=aV&65535-23
*_u16(a,uint32(l1)+18)=uint16(aX)
*_u16(a,uint32(l1)+26)=uint16(aX)
ag=64
bC=int32(*_u16(a,uint32(l2)+20))
ah=(bC+17)&65535
aY=0
s=aY
g=aY
I:if s!=0{goto J
}
t=3
K:if ag<=int32(int64(int32(3)<<(uint(t)%32))+int64(g)){goto L
}
bE=Fn27066(m,l3)
a=m.M
if bE!=0{goto M
}
bF=Fn27065(m,l3,t)
a=m.M
al=bF+g
N:if uint32(ah<<1)<=uint32(ag){goto O
}
a1=63
a2=65535
bH=Fn26914(m,(a1-ah)&a2,al&a2)
a=m.M
a3=a1-bH
P:am=a3&65535-17
*_u16(a,uint32(l1)+24)=uint16(am)
*_u16(a,uint32(l1)+20)=uint16(am)
bI=int32(*_u16(a,uint32(l1)+18))
bJ=int32(*_u16(a,uint32(l1)+16))
bK=0-(bI+(bJ+am))<<1
*_u16(a,uint32(l1)+22)=uint16(bK)
bL= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l2)+24)=bL
bM= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l2)+8)=bM
bN= *_i64(a,uint32(l1))
*_i64(a,uint32(l2))=bN
bO= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l2)+16)=bO
return
g:w=16
a5=int32(*_u16(a,uint32(l2)))
x=(a5+5)&65535
y=0
h=y
b=y
Q:if h!=0{goto R
}
i=1
S:if w<=int32(int64(int32(3)<<(uint(i)%32))+int64(b)){goto T
}
a7=Fn27066(m,l3)
a=m.M
if a7!=0{goto U
}
a8=Fn27065(m,l3,i)
a=m.M
C=a8+b
V:if uint32(x<<1)<=uint32(w){goto W
}
aq=15
ar=65535
ba=Fn26914(m,(aq-x)&ar,C&ar)
a=m.M
as=aq-ba
X:D=as&65535-5
goto h
U:at=1
h=h+at
b=int32(int64(at<<(uint(i)%32))+int64(b))
goto Q
R:i=h+y
goto S
T:z=(w-b)&65535
if uint32(z)<2{B=0
goto a
}
ao=base.I32_clz(z)^31
A=Fn27065(m,l3,ao)
a=m.M
ap=int32(2)<<(uint(ao)%32)-z
if A<ap{B=A
goto a
}
a6=Fn27066(m,l3)
a=m.M
B=a6+(A<<1-ap)
a:C=B+b
goto V
W:a9=Fn26914(m,x,C&65535)
a=m.M
as=a9
goto X
m:aA=1
j=j+aA
c=int32(int64(aA<<(uint(k)%32))+int64(c))
goto i
j:k=j+1
goto k
l:G=(E-c)&65535
if uint32(G)<2{I=0
goto b
}
av=base.I32_clz(G)^31
H=Fn27065(m,l3,av)
a=m.M
aw=int32(2)<<(uint(av)%32)-G
if H<aw{I=H
goto b
}
bc=Fn27066(m,l3)
a=m.M
I=bc+(H<<1-aw)
b:J=I+c
goto n
o:bf=Fn26914(m,F,J&65535)
a=m.M
az=bf
goto p
u:aI=1
l=l+aI
d=int32(int64(aI<<(uint(n)%32))+int64(d))
goto q
r:n=l+2
goto s
t:N=(K-d)&65535
if uint32(N)<2{P=0
goto c
}
aD=base.I32_clz(N)^31
O=Fn27065(m,l3,aD)
a=m.M
aE=int32(2)<<(uint(aD)%32)-N
if O<aE{P=O
goto c
}
bi=Fn27066(m,l3)
a=m.M
P=bi+(O<<1-aE)
c:Q=P+d
goto v
w:bl=Fn26914(m,L,Q&65535)
a=m.M
aH=bl
goto x
y:S=16
bq=int32(*_u16(a,uint32(l2)+16))
T=(bq+5)&65535
U=0
o=U
e=U
Y:if o!=0{goto Z
}
p=1
aa:if S<=int32(int64(int32(3)<<(uint(p)%32))+int64(e)){goto ab
}
bs=Fn27066(m,l3)
a=m.M
if bs!=0{goto ac
}
bt=Fn27065(m,l3,p)
a=m.M
Y=bt+e
ad:if uint32(T<<1)<=uint32(S){goto ae
}
aM=15
aN=65535
bv=Fn26914(m,(aM-T)&aN,Y&aN)
a=m.M
aO=aM-bv
af:Z=aO&65535-5
goto z
ac:aP=1
o=o+aP
e=int32(int64(aP<<(uint(p)%32))+int64(e))
goto Y
Z:p=o+U
goto aa
ab:V=(S-e)&65535
if uint32(V)<2{X=0
goto d
}
aK=base.I32_clz(V)^31
W=Fn27065(m,l3,aK)
a=m.M
aL=int32(2)<<(uint(aK)%32)-V
if W<aL{X=W
goto d
}
br=Fn27066(m,l3)
a=m.M
X=br+(W<<1-aL)
d:Y=X+e
goto ad
ae:bu=Fn26914(m,T,Y&65535)
a=m.M
aO=bu
goto af
E:aW=1
q=q+aW
f=int32(int64(aW<<(uint(r)%32))+int64(f))
goto A
B:r=q+1
goto C
D:ac=(aa-f)&65535
if uint32(ac)<2{ae=0
goto e
}
aR=base.I32_clz(ac)^31
ad=Fn27065(m,l3,aR)
a=m.M
aS=int32(2)<<(uint(aR)%32)-ac
if ad<aS{ae=ad
goto e
}
bx=Fn27066(m,l3)
a=m.M
ae=bx+(ad<<1-aS)
e:af=ae+f
goto F
G:bA=Fn26914(m,ab,af&65535)
a=m.M
aV=bA
goto H
M:a4=1
s=s+a4
g=int32(int64(a4<<(uint(t)%32))+int64(g))
goto I
J:t=s+2
goto K
L:ai=(ag-g)&65535
if uint32(ai)<2{ak=0
goto f
}
aZ=base.I32_clz(ai)^31
aj=Fn27065(m,l3,aZ)
a=m.M
a0=int32(2)<<(uint(aZ)%32)-ai
if aj<a0{ak=aj
goto f
}
bD=Fn27066(m,l3)
a=m.M
ak=bD+(aj<<1-a0)
f:al=ak+g
goto N
O:bG=Fn26914(m,ah,al&65535)
a=m.M
a3=bG
goto P
}
func Fn27550(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,D,E,i,F,s,t,G,u,c,v,H,j,k,b,d int32
var e,w,x,l,n,o,I,p,f,q,r,y,g,h,z,J int32
var K,L,A,B int32
C= *_i32(a,uint32(l0)+uint32(_consts[141]))
if C!=0{goto b
}
c:return 0
b:D= *_i32(a,uint32(l0)+uint32(_consts[142]))
if D!=1{goto d
}
i=0
e:F= *_i32(a,uint32(l0)+uint32(_consts[144]))
s=int32(*_u8(a,uint32(F)+28))
t= *_i32(a,uint32(l1)+uint32(_consts[145]))
if t!=0{goto f
}
g:if s==15{goto h
}
u=341
i:if i!=0{goto j
}
c=1
k:v=100
if c!=0{goto l
}
m:j=c*v
k=Fn26112(m,j)
a=m.M
if k==0{goto a
}
if j!=0{goto n
}
o:b=k
p: *_i32(a,uint32(l1)+uint32(_consts[145]))=b
if b==0{goto q
}
if i!=0{goto r
}
L=6
*_u8(a,uint32(b))=uint8(L)
A=b
s:B=100
*_i32(a,uint32(l1)+uint32(_consts[146]))=A+c*B-B
goto c
d:E=int32(*_u8(a,uint32(l0)+uint32(_consts[143])))
i=base.B2i32(E!=1)
goto e
f:G= *_i32(a,uint32(t-4))
Fn38023(m,G)
a=m.M
goto g
h:u=1365
goto i
j:c=u
goto k
a:b=0
goto p
l:H=base.I32_div_u_s(int32(2147418101),c)
if uint32(H)<uint32(v){goto a
}
goto m
n:base.MemoryFill(m,k,int32(0),j)
goto o
q:return-1
r:if s==15{goto t
}
d=256
u:e=0
v:if e==d*100{goto w
}
K=0
*_u8(a,uint32(e+b))=uint8(K)
e=e+100
goto v
t:d=1024
goto u
w:w=b
x=d
l=d
n=1
x:o=int32(uint32(x)>>2)
if o==0{J= *_i32(a,uint32(l1)+uint32(_consts[145]))
A=J
goto s
}
I=int32(*_u8(a,uint32(n)+uint32(_consts[147])))
p=w
f=l
q=l*100+4
r=0
y:if o==r{goto z
}
y= *_i32(a,uint32(l1)+uint32(_consts[145]))
*_u8(a,uint32(y+f*100))=uint8(I)
g=0
h=p
A:if g==16{goto B
}
*_i32(a,uint32(g+(y+q)))=h
g=g+4
h=h+100
goto A
z:w=p
x=o
l=f
n=n+1
goto x
B:z=1
p=h
f=f+z
q=q+100
r=r+z
goto y
}
func Fn29599(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,l,n,o,f,g,h,p,i,q,r,j,s,t int32
var u,v,w,k,x,y,z,A,c int32
d=int32(*_u8(a,uint32(l2)+132))
b=int32(*_u8(a,uint32(l2)+2))
e= *_i32(a,uint32(l0)+uint32(_consts[148]))
switch e-1{case 0:goto f
case 1:goto g
case 2:goto h
default:}
if e<4{goto a
}
q= *_i32(a,uint32(l0)+uint32(_consts[155]))
if 5<=q{goto i
}
if l3|d!=0{goto c
}
a:j=int32(*_u16(a,uint32(l2)+155))
if j&128==0{goto j
}
k:if uint32((b-25)&255)<244{goto b
}
t= *_i32(a,uint32(l0)+uint32(_consts[156]))
if t==2147483647{goto b
}
u=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
if u!=0{goto b
}
return 1
c:return 0
d:return c
h:if int32(1)<<(uint(b)%32)&20512768!=0{goto l
}
g=0
m:if g!=0{goto a
}
if b==22{goto a
}
h=0
p= *_i32(a,uint32(l1)+uint32(_consts[150]))
if p<=127{goto n
}
i=h
o:if i|l3==0{goto a
}
c=h
goto d
g:if int32(1)<<(uint(b)%32)&20512768!=0{goto p
}
f=0
q:if f!=0{goto a
}
if l3==0{goto a
}
if b!=22{goto c
}
goto a
f:l= *_i32(a,uint32(l1)+uint32(_consts[149]))
n= *_i32(a,uint32(l1)+uint32(_consts[150]))
o=base.I32_div_s(n*48,int32(-256))
if uint32(o- -64)<=uint32(l){goto a
}
goto c
p:f=base.B2i32(uint32(b)<=24)
goto q
l:g=base.B2i32(uint32(b)<=24)
goto m
n:i=d
goto o
i:r= *_i32(a,uint32(l1)+uint32(_consts[150]))
if r<71{goto a
}
if l3|d!=0{goto c
}
goto a
b:y= *_i32(a,uint32(l0)+uint32(_consts[152]))
if y==0{goto e
}
z=int32(*_u8(a,uint32(l0+j&7)+uint32(_consts[154])))
switch z{case 0,2:goto e
default:c=1
goto d
}
r:v= *_i32(a,uint32(l0)+uint32(_consts[151]))
if v==0{goto b
}
w=int32(*_u8(a,uint32(l0)+uint32(_consts[158])))
if w!=0{goto b
}
k=1
x=int32(*_u8(a,uint32(l0)+uint32(_consts[159])))
if x!=k{c=k
goto d
}
goto b
j:s=int32(*_i8(a,uint32(l2)+16))
if s<=0{goto r
}
goto k
e:A= *_i32(a,uint32(l0)+uint32(_consts[153]))
c=base.B2i32(A!=0)
goto d
}
func Fn30024(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var K,L,N,b,i,n,O,P,j,o,p,q,r,s,t,u int32
var v,Q,w,x,y,z,A,B,R,C,D,E,F,e,f,g int32
var c,S,G,d,T,k,H,h,I,l,J int32
_,_=S,T
K=m.G0
L=m.G4
if K-L<65536{goto a
}
N=m.G0
b=N-160
m.G0=b
base.MemoryFill(m,b+32,int32(0),int32(128))
if l2<l3{goto b
}
c:E=0
F=1
e=b+32
f=E
g=E
d:c= *_i32(a,uint32(e))
S=base.B2i32(0<c)
if 0<c{goto e
}
G=F
f:d= *_i32(a,uint32(e+4))
T=base.B2i32(0<d)
if 0<d{goto g
}
k=G
h:if f<c{goto i
}
H=f
j:if 0<c{goto k
}
h=f
l:if h<d{goto m
}
I=h
n:if 0<d{goto o
}
l=h
p:J=g+2
if J!=32{F=k
e=e+8
f=l
g=J
goto d
}
*_i32(a,uint32(l4)+4)=k
*_i32(a,uint32(l4))=l
m.G0=b+160
return
a:base.Wasm_trap_unreachable()
for{}
b:i=l2
q:n= *_i32(a,uint32(i<<2)+uint32(_consts[160]))
O= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[O].(func(*base.Module,int32,int32,int32))(m,l0+n,l1+n,b)
a=m.M
P=m.ExcPending
if P!=0{goto r
}
j=0
s:o=31
p=j+b
q=int32(*_u16(a,uint32(p)))
r=base.I32_extend16_s(q)>>15
s=int32(uint32((q^r-r)&65528)>>3)
if uint32(o)<=uint32(s){goto t
}
t=s
u:u=2
v=b+32+t<<(uint(u)%32)
Q= *_i32(a,uint32(v))
*_i32(a,uint32(v))=Q+1
w=31
x=int32(*_u16(a,uint32(p+u)))
y=base.I32_extend16_s(x)>>15
z=int32(uint32((x^y-y)&65528)>>3)
if uint32(w)<=uint32(z){goto v
}
A=z
w:B=b+32+A<<2
R= *_i32(a,uint32(B))
*_i32(a,uint32(B))=R+1
C=j+4
if C!=32{j=C
goto s
}
D=i+1
if D!=l3{i=D
goto q
}
goto c
r:return
t:t=o
goto u
v:A=w
goto w
e:G=g
goto f
g:k=g+1
goto h
i:H=c
goto j
k:h=H
goto l
m:I=d
goto n
o:l=I
goto p
}
func Fn30170(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,c,t,u,v,w,x,y,O,P,j,d,e,k,f,l int32
var g,n,z,A,o,B,Q,b,R,p,S,T,C,h,q,D int32
var E,F,G,H,I,r,J int32
var K,L,s,U,N int64
if 0<l2{goto f
}
g:return
f:i= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+4)
if 32<=c+l2{goto h
}
if c<16{H=l1
I=l2
r=c
J=i
goto b
}
v=l1
w=l2
x=c
y=i
i:O= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(l0)+12)
j=x
d=P
e=O
k=y
j:if uint32(d+2)<=uint32(e){h=d
q=e
goto a
}
f= *_i32(a,uint32(l0)+8)
l=e-f
K=base.I64_extend_i32_s(l)+32768
if 4294967295<uint64(K){p=f
goto c
}
g=d-f
L=K+base.I64_extend_i32_u(g)
if 4294967295<uint64(L){p=f
goto c
}
n=base.I32_wrap_i64(L)
if base.B2i32(f!=e)&base.B2i32(uint32(n)<=uint32(l))!=0{h=d
q=e
goto a
}
s=1
z=int32(uint32(l*3)>>1)
if uint32(n)<uint32(z){goto k
}
A=n
l:o=A&-1024+1024
B=0
U=base.I64_div_u_s(int64(2147418112),s)
N=base.I64_extend_i32_u(o)
if 4294967295<uint64(s*N){b=B
goto d
}
if uint64(U)<uint64(N){b=B
goto d
}
Q=Fn38022(m,o*base.I32_wrap_i64(s))
a=m.M
b=Q
d:if b!=0{goto m
}
R= *_i32(a,uint32(l0)+8)
p=R
c: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=p
return
b: *_i32(a,uint32(l0)+4)=I+r
*_i32(a,uint32(l0))=int32(int64(H<<(uint(r)%32))|int64(J))
goto g
h:t=32
u=t-c
v=int32(uint32(l1)>>(uint(u)%32))
w=l2-u
x=t
y=int32(int64(l1<<(uint(c)%32))|int64(i))
goto i
n:H=v
I=w
r=F
J=G
goto b
a: *_u16(a,uint32(h))=uint16(k)
D=h+2
*_i32(a,uint32(l0)+12)=D
E=16
F=j-E
G=int32(uint32(k)>>(uint(E)%32))
if 31<j{j=F
d=D
e=q
k=G
goto j
}
goto n
m:if f==d{goto e
}
if g==0{goto e
}
S= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,b,S,g)
e:T= *_i32(a,uint32(l0)+8)
Fn38023(m,T)
a=m.M
C=o+b
*_i32(a,uint32(l0)+16)=C
*_i32(a,uint32(l0)+8)=b
h=b+g
q=C
goto a
k:A=z
goto l
}
func Fn30214(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,d,t,u,e,v,w,x,f,g,y,z,A,B,C int32
var h,D,E,c,F,G,H,I,i,J,K,L,j,N,O,P int32
var k,l,Q,R,S,T,U,V,n,o,p,q,W,r,X int32
s=m.G0
b=s-16
m.G0=b
d= *_i32(a,uint32(l0)+56)
t= *_i32(a,uint32(l0)+332)
u= *_i32(a,uint32(t)+20)
if u!=0{goto c
}
if d==8{goto b
}
d:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+24)=d
*_i32(a,uint32(e)+20)=15
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v))
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:f= *_i32(a,uint32(l0)+20)
if f!=101{goto e
}
f:B= *_i32(a,uint32(l0)+224)
C= *_i32(a,uint32(l0)+32)
if uint32(C)<=uint32(B){goto g
}
h:c= *_i32(a,uint32(l0)+8)
if c!=0{goto i
}
j:i= *_i32(a,uint32(l0)+332)
J= *_i32(a,uint32(i)+12)
if J!=0{goto k
}
l:j=0
*_i32(a,uint32(b)+12)=j
N= *_i32(a,uint32(l0)+224)
O= *_i32(a,uint32(l0)+32)
P= *_i32(a,uint32(l0)+336)
k= *_i32(a,uint32(P)+4)
if k==j{goto m
}
n=k
n:o=1
p=O-N
if uint32(o)<uint32(p){goto o
}
q=p
p:m.T0[n].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,b+12,q)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
r= *_i32(a,uint32(b)+12)
X= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=r+X
m.G0=b+16
return r
c:if uint32(d-9)<4294967289{goto d
}
goto b
a:return 0
e:g= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+24)=f
*_i32(a,uint32(g)+20)=20
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y))
m.T0[z].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto f
g:h= *_i32(a,uint32(l0))
*_i32(a,uint32(h)+20)=123
D= *_i32(a,uint32(h)+4)
m.T0[D].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto h
i:F= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(c)+4)=F
G= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(c)+8)=G
H= *_i32(a,uint32(c))
m.T0[H].(func(*base.Module,int32))(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto j
k:K= *_i32(a,uint32(i)+4)
m.T0[K].(func(*base.Module,int32))(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto l
m:l= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l)+24)=Q
*_i32(a,uint32(l)+20)=15
R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R))
m.T0[S].(func(*base.Module,int32))(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+336)
V= *_i32(a,uint32(U)+4)
n=V
goto n
o:q=o
goto p
}
func Fn30304(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var E,j,F,d,o,p,e,q,k,r,l,G,c,s,t,u int32
var v,w,f,b,x,g,y,H,h,I,z,J,K,A,L,i int32
var N,O,P,B,Q,C,n,R,D,S,T,U int32
E=int32(*_u8(a,uint32(l2)))
j=int32(*_u8(a,uint32(l3)))
*_i32(a,uint32(l4))=E-j
F= *_i32(a,uint32(l0)+360)
d=l5-1
if d==0{}else{o=d&3
if o!=0{p=l4
e=0
q=j
for{k=1
r=int32(*_u8(a,uint32(l3+e+k)))
l=p+4
G=int32(*_u8(a,uint32(l2+e+k)))
*_i32(a,uint32(l))=G-q
c=e+k
if o!=c{p=l
e=c
q=r
continue
}
break
break
}
s=l2+c
t=l3+c
u=l
v=r
w=d-c
}else{s=l2
t=l3
u=l4
v=j
w=d
}
if uint32(l5-2)<3{}else{f=0
b=u+16
x=v
for{g=t+f
y=1
H=int32(*_u8(a,uint32(g+y)))
h=s+f
I=int32(*_u8(a,uint32(h+y)))
*_i32(a,uint32(b-12))=I-x
z=2
J=int32(*_u8(a,uint32(g+z)))
K=int32(*_u8(a,uint32(h+z)))
*_i32(a,uint32(b-8))=K-H
A=3
L=int32(*_u8(a,uint32(g+A)))
i=4
N=int32(*_u8(a,uint32(h+A)))
*_i32(a,uint32(b-i))=N-J
O=int32(*_u8(a,uint32(g+i)))
P=int32(*_u8(a,uint32(h+i)))
*_i32(a,uint32(b))=P-L
B=f+i
if w!=B{f=B
b=b+16
x=O
continue
}
break
break
}
}
}
Q= *_i32(a,uint32(l0)+200)
if Q==0{}else{C=F+l1<<2
n=C+52
R= *_i32(a,uint32(n))
D=R-1
*_i32(a,uint32(n))=D
if D!=0{}else{S= *_i32(a,uint32(l0)+200)
T= *_i32(a,uint32(l0)+264)
U=base.I32_div_u_s(S,T)
*_i32(a,uint32(n))=U
*_i32(a,uint32(C+12))=19163
}
}
return
}
func Fn30315(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var H,k,I,c,p,q,d,r,s,l,n,J,t,u,e,v int32
var w,x,y,z,f,b,A,B,g,C,K,h,i,L,j,N int32
var D,O,P,Q,R,S,E,T,F,o,U,G,V,W,X int32
H=int32(*_i16(a,uint32(l2)))
k=int32(*_i16(a,uint32(l3)))
*_i32(a,uint32(l4))=H-k
I= *_i32(a,uint32(l0)+360)
c=l5-1
if c==0{}else{p=c&3
if p!=0{q=l4
d=0
r=k
s=c
for{l=q+4
n=2
J=int32(*_i16(a,uint32(l2+d+n)))
*_i32(a,uint32(l))=J-r
t=s-1
u=int32(*_i16(a,uint32(l3+d+n)))
e=d+n
if e!=p<<1{q=l
d=e
r=u
s=t
continue
}
break
break
}
v=l2+e
w=l3+e
x=l
y=u
z=t
}else{v=l2
w=l3
x=l4
y=k
z=c
}
if uint32(l5-2)<3{}else{f=0
b=x+16
A=y
B=z
for{g=v+f
C=2
K=int32(*_i16(a,uint32(g+C)))
*_i32(a,uint32(b-12))=K-A
h=8
i=4
L=int32(*_i16(a,uint32(g+i)))
j=w+f
N=int32(*_i16(a,uint32(j+C)))
*_i32(a,uint32(b-h))=L-N
D=6
O=int32(*_i16(a,uint32(g+D)))
P=int32(*_i16(a,uint32(j+i)))
*_i32(a,uint32(b-i))=O-P
Q=int32(*_i16(a,uint32(g+h)))
R=int32(*_i16(a,uint32(j+D)))
*_i32(a,uint32(b))=Q-R
S=int32(*_i16(a,uint32(j+h)))
E=B-i
if E!=0{f=f+h
b=b+16
A=S
B=E
continue
}
break
break
}
}
}
T= *_i32(a,uint32(l0)+200)
if T==0{}else{F=I+l1<<2
o=F+52
U= *_i32(a,uint32(o))
G=U-1
*_i32(a,uint32(o))=G
if G!=0{}else{V= *_i32(a,uint32(l0)+200)
W= *_i32(a,uint32(l0)+264)
X=base.I32_div_u_s(V,W)
*_i32(a,uint32(o))=X
*_i32(a,uint32(F+12))=19174
}
}
return
}
func Fn30325(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var H,k,I,c,p,q,d,r,s,l,n,J,t,u,e,v int32
var w,x,y,z,f,b,A,B,g,C,K,h,i,L,j,N int32
var D,O,P,Q,R,S,E,T,F,o,U,G,V,W,X int32
H=int32(*_u16(a,uint32(l2)))
k=int32(*_u16(a,uint32(l3)))
*_i32(a,uint32(l4))=H-k
I= *_i32(a,uint32(l0)+360)
c=l5-1
if c==0{}else{p=c&3
if p!=0{q=l4
d=0
r=k
s=c
for{l=q+4
n=2
J=int32(*_u16(a,uint32(l2+d+n)))
*_i32(a,uint32(l))=J-r
t=s-1
u=int32(*_u16(a,uint32(l3+d+n)))
e=d+n
if e!=p<<1{q=l
d=e
r=u
s=t
continue
}
break
break
}
v=l2+e
w=l3+e
x=l
y=u
z=t
}else{v=l2
w=l3
x=l4
y=k
z=c
}
if uint32(l5-2)<3{}else{f=0
b=x+16
A=y
B=z
for{g=v+f
C=2
K=int32(*_u16(a,uint32(g+C)))
*_i32(a,uint32(b-12))=K-A
h=8
i=4
L=int32(*_u16(a,uint32(g+i)))
j=w+f
N=int32(*_u16(a,uint32(j+C)))
*_i32(a,uint32(b-h))=L-N
D=6
O=int32(*_u16(a,uint32(g+D)))
P=int32(*_u16(a,uint32(j+i)))
*_i32(a,uint32(b-i))=O-P
Q=int32(*_u16(a,uint32(g+h)))
R=int32(*_u16(a,uint32(j+D)))
*_i32(a,uint32(b))=Q-R
S=int32(*_u16(a,uint32(j+h)))
E=B-i
if E!=0{f=f+h
b=b+16
A=S
B=E
continue
}
break
break
}
}
}
T= *_i32(a,uint32(l0)+200)
if T==0{}else{F=I+l1<<2
o=F+52
U= *_i32(a,uint32(o))
G=U-1
*_i32(a,uint32(o))=G
if G!=0{}else{V= *_i32(a,uint32(l0)+200)
W= *_i32(a,uint32(l0)+264)
X=base.I32_div_u_s(V,W)
*_i32(a,uint32(o))=X
*_i32(a,uint32(F+12))=19185
}
}
return
}
func Fn30441(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,G,s,f,g,h,t,u,i,c,b,v,w,j,k,x int32
var l,y,n,o,z,p,A,B,q,d,C,D,r,E,F int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
G= *_i32(a,uint32(l1))
s=e&3
f=l2
g=l3
h=l4
b:t= *_i32(a,uint32(G+f<<2))
u= *_i32(a,uint32(g))
i=0
if base.B2i32(uint32(e)<4)==i{goto c
}
A=u
B=i
d:q=t+B<<1
d=A
C=s
e:D=2
r=int32(*_u16(a,uint32(q)))
*_u16(a,uint32(d+D))=uint16(r)
*_u16(a,uint32(d+4))=uint16(r)
*_u16(a,uint32(d))=uint16(r)
E=C-1
if E!=0{q=q+D
d=d+6
C=E
goto e
}
f:F=1
if 2<=h{f=f+F
g=g+4
h=h-F
goto b
}
a:return
c:c=t
b=u
v=i
g:w=2
j=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(b+w))=uint16(j)
k=4
*_u16(a,uint32(b+k))=uint16(j)
*_u16(a,uint32(b))=uint16(j)
x=8
l=int32(*_u16(a,uint32(c+w)))
*_u16(a,uint32(b+x))=uint16(l)
*_u16(a,uint32(b+10))=uint16(l)
y=6
*_u16(a,uint32(b+y))=uint16(l)
n=int32(*_u16(a,uint32(c+k)))
*_u16(a,uint32(b+14))=uint16(n)
*_u16(a,uint32(b+16))=uint16(n)
*_u16(a,uint32(b+12))=uint16(n)
o=int32(*_u16(a,uint32(c+y)))
*_u16(a,uint32(b+20))=uint16(o)
*_u16(a,uint32(b+22))=uint16(o)
*_u16(a,uint32(b+18))=uint16(o)
z=b+24
p=v+k
if e&-4!=p{c=c+x
b=z
v=p
goto g
}
if s==0{goto f
}
A=z
B=p
goto d
}
func Fn30443(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,G,s,f,g,h,t,u,i,c,b,v,j,k,w,l int32
var x,y,n,o,z,p,A,B,q,d,C,r,D,E,F int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
G= *_i32(a,uint32(l1))
s=e&3
f=l2
g=l3
h=l4
b:t= *_i32(a,uint32(G+f<<2))
u= *_i32(a,uint32(g))
i=0
if base.B2i32(uint32(e)<4)==i{goto c
}
A=u
B=i
d:q=t+B<<1
d=A
C=s
e:r=int32(*_u16(a,uint32(q)))
*_u16(a,uint32(d+4))=uint16(r)
D=2
*_u16(a,uint32(d+D))=uint16(r)
*_u16(a,uint32(d))=uint16(r)
E=C-1
if E!=0{q=q+D
d=d+6
C=E
goto e
}
f:F=1
if 2<=h{f=f+F
g=g+4
h=h-F
goto b
}
a:return
c:c=t
b=u
v=i
g:j=4
k=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(b+j))=uint16(k)
w=2
*_u16(a,uint32(b+w))=uint16(k)
*_u16(a,uint32(b))=uint16(k)
l=int32(*_u16(a,uint32(c+w)))
*_u16(a,uint32(b+10))=uint16(l)
x=8
*_u16(a,uint32(b+x))=uint16(l)
y=6
*_u16(a,uint32(b+y))=uint16(l)
n=int32(*_u16(a,uint32(c+j)))
*_u16(a,uint32(b+16))=uint16(n)
*_u16(a,uint32(b+14))=uint16(n)
*_u16(a,uint32(b+12))=uint16(n)
o=int32(*_u16(a,uint32(c+y)))
*_u16(a,uint32(b+22))=uint16(o)
*_u16(a,uint32(b+20))=uint16(o)
*_u16(a,uint32(b+18))=uint16(o)
z=b+24
p=v+j
if e&-4!=p{c=c+x
b=z
v=p
goto g
}
if s==0{goto f
}
A=z
B=p
goto d
}
func Fn30675(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,b,e,p,f,J,K,L,g,h,i,N,O,P,q,Q int32
var R,c,j,k,r,d,S,s,l,T,U,V,W,X,Y,Z int32
var aa,ab,t,u,v,w,x,y,z,A,n,B,C,D,E,F int32
var G,H,I int32
o=0
if l3<=o{goto a
}
b= *_i32(a,uint32(l0)+460)
e= *_i32(a,uint32(b)+52)
p= *_i32(a,uint32(l0)+112)
if p!=0{goto b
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
f: *_i32(a,uint32(b)+52)=I
a:return
b:f= *_i32(a,uint32(b)+28)
J= *_i32(a,uint32(f)+8)
K= *_i32(a,uint32(f)+4)
L= *_i32(a,uint32(f))
g=e
h=o
g:i=g<<6
N= *_i32(a,uint32(b)+64)
O= *_i32(a,uint32(b)+60)
P= *_i32(a,uint32(b)+56)
q=h<<2
Q= *_i32(a,uint32(l2+q))
R= *_i32(a,uint32(q+l1))
c=R
j=Q
k=0
r=p
h:d=1
S=int32(*_u8(a,uint32(c+d)))
s=2
l=k<<(uint(s)%32)
T= *_i32(a,uint32(O+i+l))
U=int32(*_u8(a,uint32(S+(K+T))))
V=int32(*_u8(a,uint32(c)))
W= *_i32(a,uint32(l+(P+i)))
X=int32(*_u8(a,uint32(V+(L+W))))
Y=int32(*_u8(a,uint32(c+s)))
Z= *_i32(a,uint32(l+(i+N)))
aa=int32(*_u8(a,uint32(Y+(J+Z))))
ab=U+X+aa
*_u8(a,uint32(j))=uint8(ab)
t=r-d
if t!=0{c=c+3
j=j+d
k=(k+d)&15
r=t
goto h
}
u=1
v=(g+u)&15
*_i32(a,uint32(b)+52)=v
w=h+u
if w!=l3{g=v
h=w
goto g
}
goto a
c:y=e&15
z=l3&2147483640
i:A=8
n=y^A
B=z-A
if B!=0{y=n
z=B
goto i
}
if x==0{I=n
goto f
}
C=n
goto d
}
func Fn31068(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,z,A,B,d,b,l,n,C,c,D,o,E,e,p,F int32
var G,H,q,I,J,K,g,r,h,i,f,s,t,u,L,N int32
var v,w,O,P,x,y,Q,j int32
k=0
z=m.G0
A=m.G4
if z-A<65536{goto e
}
B=m.G0
d=B-16
m.G0=d
b= *_i32(a,uint32(l0)+760)
l=0
*_i32(a,uint32(d)+12)=l
if b==l{j=k
goto c
}
n= *_i32(a,uint32(b)+3128)
if n==0{goto f
}
x=k
y=n
g:Q=int32(*_u16(a,uint32(y)))
*_u16(a,uint32(l1))=uint16(Q)
j=x
c:m.G0=d+16
return j
e:base.Wasm_trap_unreachable()
for{}
f:C= *_i32(a,uint32(l0)+100)
c=Fn30775(m,C,2,d+12)
a=m.M
D=m.ExcPending
if D!=0{goto d
}
o= *_i32(a,uint32(d)+12)
if o!=0{j=o
goto c
}
E=0
*_u16(a,uint32(c))=uint16(E)
e= *_i32(a,uint32(b)+1496)
if e==65535{goto a
}
if 391<=uint32(e){goto h
}
q= *_i32(a,uint32(b)+3080)
if q==0{goto a
}
I= *_i32(a,uint32(q)+20)
J=m.T0[I].(func(*base.Module,int32)int32)(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
g=J
i:if g==0{goto a
}
r=Fn38006(m,g,8924394)
a=m.M
if r==0{goto a
}
h=r+7
i=Fn38006(m,h,8867904)
a=m.M
if i==0{goto a
}
if h==i{goto a
}
f=h
j:s=int32(*_u8(a,uint32(f)))
if uint32((s-48)&255)<=9{goto k
}
v=s-10
if 22<uint32(v){goto b
}
if int32(1)<<(uint(v)%32)&4194313==0{goto b
}
l:w=f+1
if w!=i{f=w
goto j
}
a: *_i32(a,uint32(b)+3128)=c
P= *_i32(a,uint32(d)+12)
x=P
y=c
goto g
d:return 0
h:p=e-391
F= *_i32(a,uint32(b)+1356)
if uint32(F)<=uint32(p){goto a
}
G= *_i32(a,uint32(b)+1360)
H= *_i32(a,uint32(G+p<<2))
g=H
goto i
m:O=0
*_u16(a,uint32(c))=uint16(O)
goto a
b:goto m
k:t=int32(*_u16(a,uint32(c)))
if 6551<uint32(t){goto b
}
u=t*10
*_u16(a,uint32(c))=uint16(u)
L=int32(*_i8(a,uint32(f)))
N=u+L-48
*_u16(a,uint32(c))=uint16(N)
goto l
}
func Fn31099(m*base.Module,l0 int32){a:=m.M
var b,f,g,c,h,i,o,d,j,p,q,k,r,s,e,l int32
var t,n,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+100)
f= *_i32(a,uint32(l0)+316)
if f!=0{goto d
}
e:v= *_i32(a,uint32(l0)+164)
Fn30730(m,b,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+164)=0
x= *_i32(a,uint32(l0)+168)
Fn30730(m,b,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+168)=0
z= *_i32(a,uint32(l0)+172)
Fn30730(m,b,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+172)=0
B= *_i32(a,uint32(l0)+176)
Fn30730(m,b,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+176)=0
D= *_i32(a,uint32(l0)+180)
Fn30730(m,b,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+180)=0
F= *_i32(a,uint32(l0)+304)
Fn30730(m,b,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i64(a,uint32(l0)+300)=0
H= *_i32(a,uint32(l0)+140)
Fn30730(m,b,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+140)=0
J= *_i32(a,uint32(l0)+152)
Fn30730(m,b,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+152)=0
L= *_i32(a,uint32(l0)+156)
Fn30730(m,b,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i64(a,uint32(l0)+20)=0
*_i32(a,uint32(l0)+156)=0
O= *_i32(a,uint32(l0)+324)
Fn30730(m,b,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+324)=0
Q= *_i32(a,uint32(l0)+328)
Fn30730(m,b,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+328)=0
goto c
d:g= *_i32(a,uint32(l0)+300)
if g!=0{goto f
}
n=f
g:Fn30730(m,b,n)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+316)=0
goto e
f:c=4
h=g
i=0
h:o= *_i32(a,uint32(l0)+316)
d=o+c
j= *_i32(a,uint32(d))
if j!=0{goto i
}
e=h
j:l=i+1
if uint32(l)<uint32(e){c=c+8
h=e
i=l
goto h
}
t= *_i32(a,uint32(l0)+316)
n=t
goto g
i:p= *_i32(a,uint32(j))
Fn30730(m,b,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
k= *_i32(a,uint32(d))
*_i32(a,uint32(k))=0
Fn30730(m,b,k)
a=m.M
r=m.ExcPending
if r==0{*_i32(a,uint32(d))=0
s= *_i32(a,uint32(l0)+300)
e=s
goto j
}
a:return
}
func Fn31252(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var B,o,b,p,q,C,D,E,c,i,F,G,r,H,I,d int32
var s,t,j,u,f,e,v,k,J,w,K,l,L,x,g,N int32
var O,P,y,n,h,z,Q,R,S,A int32
B=m.G0
o=16
b=B-o
m.G0=b
p= *_i32(a,uint32(l0)+36)
q=int32(*_u8(a,uint32(l1)+3))
C=int32(*_u8(a,uint32(l1)+2))
D=int32(*_u8(a,uint32(l1)+1))
E=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(b)+12)=0
c=q|(D<<(uint(o)%32)|E<<24|C<<8)
i=c+1
if uint32(i)<=uint32(p){goto b
}
*_i32(a,uint32(l0)+44)=l2
G= *_i32(a,uint32(l0)+40)
r=Fn30786(m,l2,4,p,i,G,b+12)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
*_i32(a,uint32(l0)+40)=r
I= *_i32(a,uint32(b)+12)
if I!=0{goto d
}
*_i32(a,uint32(l0)+36)=i
d=r
e:if c==0{goto a
}
s=l1+4
t=0
if c!=1{goto f
}
h=s
z=t
g:Q=int32(*_u8(a,uint32(h)+2))
R=int32(*_u8(a,uint32(h)+1))
S=int32(*_u8(a,uint32(h)))
*_i32(a,uint32(d+z<<2))=Q|(R<<8|S<<16)
a: *_i32(a,uint32(d+c<<2))=0
A=d
h:m.G0=b+16
return A
d:A=0
goto h
b:F= *_i32(a,uint32(l0)+40)
d=F
goto e
c:return 0
f:if l3!=0{goto i
}
j=5
j:u=q&1
f=d
e=s
v=t
k:k=2
J=int32(*_u8(a,uint32(e+k)))
w=1
K=int32(*_u8(a,uint32(e+w)))
l=8
L=int32(*_u8(a,uint32(e)))
x=16
*_i32(a,uint32(f))=J|(K<<(uint(l)%32)|L<<(uint(x)%32))
g=e+j
N=int32(*_u8(a,uint32(g+w)))
O=int32(*_u8(a,uint32(g)))
P=int32(*_u8(a,uint32(g+k)))
*_i32(a,uint32(f+4))=N<<(uint(l)%32)|O<<(uint(x)%32)|P
y=g+j
n=v+k
if c-u!=n{f=f+l
e=y
v=n
goto k
}
if u==0{goto a
}
h=y
z=n
goto g
i:j=6
goto j
}
func Fn31496(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,e,p,D,b,E,q,f,j,g,F,c,G,r,k,l int32
var s,t,h,u,H,v,I,d,w,x,n,y,J,z,K,o int32
var A,L,N,B,i int32
C=m.G0
e=C-16
m.G0=e
p=6
if l1<0{i=p
goto a
}
D= *_i32(a,uint32(l0)+16)
if D<=l1{i=p
goto a
}
b= *_i32(a,uint32(l0))
E= *_i32(a,uint32(l0)+4)
q=E+l3
f= *_i32(a,uint32(l0)+8)
if uint32(q)<=uint32(f){goto c
}
j=f
d:g=(j+int32(uint32(j)>>2)+1024)& -1024
if uint32(g)<uint32(q){j=g
goto d
}
F= *_i32(a,uint32(l0)+28)
c=Fn30732(m,F,1,f,g,b,e+12)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
*_i32(a,uint32(l0))=c
r= *_i32(a,uint32(e)+12)
if r!=0{i=r
goto a
}
k=l2-b
if uint32(f)<=uint32(k){goto f
}
l=k|k>>31
g:if b==0{d=c
goto b
}
if c==b{d=c
goto b
}
s= *_i32(a,uint32(l0)+16)
if s<=0{d=c
goto b
}
t= *_i32(a,uint32(l0)+20)
h=t
h:u= *_i32(a,uint32(h))
if u!=0{goto i
}
j:v=h+4
if uint32(v)<uint32(t+s<<2){h=v
goto h
}
I= *_i32(a,uint32(l0))
d=I
b: *_i32(a,uint32(l0)+8)=g
if l<0{goto k
}
w=d+l
l:x=w
n=d
m:y=l1<<2
J= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(y+J))=l3
z=0
K= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(l0)+4)
if n!=0{goto n
}
A=z
o: *_i32(a,uint32(K+y))=A
if l3!=0{goto p
}
B=o
q: *_i32(a,uint32(l0)+4)=B+l3
i=z
a:m.G0=e+16
return i
c:x=l2
n=b
goto m
e:return 0
f:l= -1
goto g
i:H= *_i32(a,uint32(l0))
*_i32(a,uint32(h))=H+(u-b)
goto j
k:w=l2
goto l
n:A=n+o
goto o
p:if l3!=0{goto r
}
s:N= *_i32(a,uint32(l0)+4)
B=N
goto q
r:L= *_i32(a,uint32(l0))
base.MemoryCopy(m,L+o,x,l3)
goto s
}
func Fn31781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,o,p,b,q,r,s,t,u,d,v,g,w,x,y,z int32
var A,h,e,B,C,D,E,F,G,i,c,f,j,H,k,I int32
var l,J,K,L,N int32
var O float64
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
b=p-16
m.G0=b
if base.B2i32(l1!=23)&base.B2i32(l1!=2)==0{goto d
}
Fn31701(m,l0,l1,l2,l3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:if l2==0{goto b
}
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+232)
m.T0[r].(func(*base.Module,int32,int32,int32))(m,b,l0,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn31686(m,l0,20,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=Fn31686(m,l0,2,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=Fn31686(m,l0,5,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn31686(m,l0,22,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l3))
if 0<z{goto b
}
A=int32(*_u8(a,uint32(l0)+232))
h= *_i32(a,uint32(b))
*_i32(a,uint32(b)+12)=l2
e=t-g-2440587
if A!=0{goto e
}
c=d
f=12
f:j=l2+c
*_i32(a,uint32(b+12))=j
if base.B2i32(c<0)^base.B2i32(j<l2)!=0{goto g
}
H= *_i32(a,uint32(b)+12)
k=base.I32_rem_s(H,f)
I= *_i32(a,uint32(l3))
if 0<I{goto b
}
l=k>>31&f+k
if l==c{goto b
}
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+228)
m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,e,g,l-c,l3)
a=m.M
L=m.ExcPending
if L==0{goto b
}
a:return
e:if x==1{goto h
}
O= *(*float64)(unsafe.Add(a,_consts[162]))
B=Fn31771(m,h,base.F64_convert_i32_s(e-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(d),float64(-0.5)),O))),1,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l3))
if 0<D{goto b
}
E=Fn31778(m,h,B,e,l3)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l3))
if 0<G{goto b
}
i=d+E
i:c=i
f=13
goto f
h:i=d+1
goto i
g: *_i32(a,uint32(l3))=1
goto b
}
func Fn32120(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var K,h,L,N,O,P,Q,R,o,p,i,d,q,S,r,T int32
var s,e,j,t,u,v,w,x,k,U,b,l,y,f,V,W int32
var n,g,z,X,A int32
var B,C,D float64
var c,E,Y,F,Z,G,H,aa,I,ab,J int64
K=m.G0
h=K-16
m.G0=h
L= *_i32(a,uint32(l2))
if L<=0{N= *_i32(a,uint32(l0)+240)
if N<=l1{O= *_i32(a,uint32(l0)+152)
P=int32(*_i8(a,uint32(l0)+157))
Q=int32(*_i8(a,uint32(l0)+156))
R=int32(*_i16(a,uint32(l0)+158))
b=O
l=Q
y=P
f=R
}else{o=l1-1721424
B=base.F64_add(base.F64_mul(base.F64_convert_i32_s(o),float64(4)),float64(1464))
p=h+12
C=base.F64_convert_i32_s(int32(1461))
D=base.F64_floor(base.F64_div(B,C))
if p!=0{*_i32(a,uint32(p))=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(B),base.F64_mul(D,C)))
}else{}
i=base.I32_trunc_sat_f64_s(D)
d=i-1
q=4
if 0<=d{S=base.I32_div_s(d,q)
s=S
}else{r=1
T=base.I32_div_s(d+r,q)
s=T-r
}
e=o-s+d*-365
j=i&3
if j!=0{t=25842960
}else{t=25842928
}
if j!=0{u=2
}else{u=1
}
if j!=0{v=59
}else{v=60
}
if v<=e{w=u
}else{w=0
}
x=base.I32_div_s((e+w)*12+6,int32(367))
k=1
U=int32(*_i16(a,uint32(t+x<<(uint(k)%32))))
b=i
l=x
y=e-U+k
f=e+k
}
V= *_i32(a,uint32(l0)+244)
if b!=V{n=f
}else{W= *_i32(a,uint32(l0)+240)
if l1<W{n=f
}else{c=base.I64_extend_i32_s(b)-1
E=400
if 0<=c{Y=base.I64_div_s(c,E)
G=Y
}else{F=1
Z=base.I64_div_s(c+F,E)
G=Z-F
}
H=100
if 0<=c{aa=base.I64_div_s(c,H)
J=aa
}else{I=1
ab=base.I64_div_s(c+I,H)
J=ab-I
}
n=f+base.I32_wrap_i64(G-J)+2
}
}
g=1
*_u8(a,uint32(l0)+102)=uint8(g)
*_i32(a,uint32(l0)+12)=l
*_u8(a,uint32(l0)+123)=uint8(g)
*_i32(a,uint32(l0)+96)=l
*_i32(a,uint32(l0)+24)=y
z=257
*_u16(a,uint32(l0)+105)=uint16(z)
*_i32(a,uint32(l0)+28)=n
*_u8(a,uint32(l0)+119)=uint8(g)
*_i32(a,uint32(l0)+80)=b
*_u16(a,uint32(l0)+100)=uint16(z)
X=base.B2i32(0<b)
*_i32(a,uint32(l0)+4)=X
if 0<b{A=b
}else{A=g-b
}
*_i32(a,uint32(l0)+8)=A
}else{}
m.G0=h+16
return
}
func Fn32360(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,y,b,z,l,n,c,h,o,i,p,A,j,k,B,q int32
var C,D,r,s,E,t,u,f,F,G,H,v,g,w,x,d int32
var I,J int64
e=0
y=m.G0
b=y-48
m.G0=b
z= *_i32(a,uint32(l0)+8)
l=int32(*_i16(a,uint32(l0)+4))
if l<e{goto e
}
n=l>>5
f:if n==0{d=e
goto a
}
c=0
h=e
o=e
i=e
p=e
g:if c!=0{goto h
}
E= *_i32(a,uint32(l0)+8)
t=int32(*_i16(a,uint32(l0)+4))
if t<0{goto i
}
u=t>>5
j:if u<=0{d=h
goto a
}
b: *_i32(a,uint32(b)+20)=p
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+28)=o
*_i32(a,uint32(b)+24)=i
I= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=I
J= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=J
Fn32357(m,b+32,b,l0,l1)
a=m.M
f=0
F= *_i32(a,uint32(l1))
if f<F{d=f
goto a
}
G= *_i32(a,uint32(b)+40)
H= *_i32(a,uint32(b)+36)
v= *_i32(a,uint32(b)+32)
g= *_i32(a,uint32(b)+44)
if 0<=g{goto c
}
w=5
if uint32(g+w)<uint32(w){goto c
}
x=g+15
if 9<uint32(x){goto d
}
if int32(1)<<(uint(x)%32)&993==0{goto d
}
d=1
a:m.G0=b+48
return d
e:n=z
goto f
k:d=f
goto a
h:switch i{case 0:default:goto b
case 2:goto l
}
D= *_i32(a,uint32(l0)+8)
r=int32(*_i16(a,uint32(l0)+4))
if r<0{goto m
}
s=r>>5
n:if c<s{goto b
}
d=h
goto a
l:A= *_i32(a,uint32(l0)+8)
j=int32(*_i16(a,uint32(l0)+4))
if j<0{goto o
}
k=j>>5
p:if uint32(k)<=uint32(c){goto b
}
if c!=k-1{goto b
}
B= *_i32(a,uint32(l0)+16)
if j&2!=0{goto q
}
q=B
r:C=int32(*_u16(a,uint32(c<<1+q)))
if C!=39{goto b
}
d=0
goto a
o:k=A
goto p
q:q=l0+6
goto r
m:s=D
goto n
i:u=E
goto j
c:if 0<=v{c=v
h=f
o=g
i=G
p=H
goto g
}
goto k
d:base.Wasm_trap_unreachable()
for{}
}
func Fn32454(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,k,f,l,n,o,b,p,q,g,r,s,h,t,u,v int32
var i,w,x,y,c,d,e,z,A,B,C,D,E,F int32
var G,H,I,J,K,L,N int64
_,_,_=l,t,w
if l0==l2{goto e
}
k= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l2)+24)=k
G= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l2)+16)=G
H= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l2)+8)=H
f=28
l=Fn35527(m,l2+f,l0+f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l2)+92)=o
b=96
base.MemoryCopy(m,l2+b,l0+b,b)
I= *_i64(a,uint32(l0)+196)
*_i64(a,uint32(l2)+196)=I
p=int32(*_u8(a,uint32(l0)+208))
*_u8(a,uint32(l2)+208)=uint8(p)
q=int32(*_u8(a,uint32(l0)+216))
*_u8(a,uint32(l2)+216)=uint8(q)
g=224
Fn32604(m,l2+g,l0+g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+236)
*_i32(a,uint32(l2)+236)=s
h=244
t=Fn35527(m,l2+h,l0+h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+332)
*_i32(a,uint32(l2)+332)=v
J= *_i64(a,uint32(l0)+324)
*_i64(a,uint32(l2)+324)=J
K= *_i64(a,uint32(l0)+316)
*_i64(a,uint32(l2)+316)=K
L= *_i64(a,uint32(l0)+308)
*_i64(a,uint32(l2)+308)=L
i=336
w=Fn32290(m,l2+i,l0+i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l0==l2{goto b
}
y= *_i32(a,uint32(l2)+384)
if 0<y{goto b
}
c= *_i32(a,uint32(l0)+356)
if c<=0{goto c
}
d=c<<3
e=Fn34278(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e==0{goto c
}
A=int32(*_u8(a,uint32(l2)+360))
if A!=0{goto f
}
d: *_i32(a,uint32(l2)+352)=e
D=1
*_u8(a,uint32(l2)+360)=uint8(D)
*_i32(a,uint32(l2)+356)=c
if d==0{goto b
}
E= *_i32(a,uint32(l0)+352)
base.MemoryCopy(m,e,E,d)
b:F=int32(*_u8(a,uint32(l0)+400))
*_u8(a,uint32(l2)+400)=uint8(F)
N= *_i64(a,uint32(l0)+392)
*_i64(a,uint32(l2)+392)=N
return
e:j=1
*_u8(a,uint32(l2)+400)=uint8(j)
return
a:return
c: *_i32(a,uint32(l2)+384)=7
goto b
f:B= *_i32(a,uint32(l2)+352)
Fn34280(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
goto d
}
func Fn32501(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,b,F,j,G,H,k,l,n,o,e,I,J,K,p,L int32
var N,O,c,P,q,Q,R,r,s,t,u,f,S,T,U,v int32
var V,W,X,d,Y,w,x,g,y,Z,z,A,B,h,C int32
var i,D int64
E=m.G0
b=E-16
m.G0=b
F=int32(*_u16(a,uint32(l0)+4))
switch F-65533{case 0:goto i
case 1:goto j
default:}
k:y=int32(*_u16(a,uint32(l0)))
if y!=65534{goto l
}
m:if y==65532{goto n
}
z= -1
o:i= *_i64(a,uint32(l1)+72)
A=base.I32_wrap_i64(int64(uint64(i)>>16))
B=65535
if A&B==B{goto p
}
h=base.I32_wrap_i64(i)
q: *_u16(a,uint32(l0))=uint16(h)
D=281470681743360
if i&D==D{goto r
}
C=A
s: *_u16(a,uint32(l0)+2)=uint16(C)
t:m.G0=b+16
return
b: *_u16(a,uint32(l0)+4)=uint16(g)
goto k
i:q=0
*_i32(a,uint32(b)+12)=q
Q=int32(*_u8(a,uint32(l2)+4))
switch Q{case 0:t=9844351
goto c
case 1:goto u
case 2:goto v
default:}
base.Wasm_trap_unreachable()
for{}
j:j=0
*_i32(a,uint32(b)+12)=j
G=int32(*_u8(a,uint32(l2)+4))
switch G{case 0:n=9844351
goto d
case 1:goto w
case 2:goto x
default:}
base.Wasm_trap_unreachable()
for{}
e:e=Fn35658(m,j,o,b+12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+8)=0
J=Fn35659(m,e,8541138,b+8,b+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
p=1
L= *_i32(a,uint32(b)+12)
if 0<L{c=p
goto f
}
N= *_i32(a,uint32(b)+8)
if N!=1{c=p
goto f
}
O=int32(*_u16(a,uint32(J)))
c=O-48
f:if e==0{g=c
goto b
}
Fn35641(m,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
g=c
goto b
d:o=n
goto e
w:n=l2+19
goto d
x:H= *_i32(a,uint32(l2)+28)
k= *_i32(a,uint32(H)+4)
if k!=0{goto y
}
l=9844351
z:o=l
goto e
y:l=k
goto z
a:return
g:f=Fn35658(m,q,u,b+12)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+8)=0
T=Fn35659(m,f,8541138,b+8,b+12)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
v=1
V= *_i32(a,uint32(b)+12)
if 0<V{d=v
goto h
}
W= *_i32(a,uint32(b)+8)
if W!=1{d=v
goto h
}
X=int32(*_u16(a,uint32(T)))
d=base.I32_extend16_s(X-48)
h:if f!=0{goto A
}
B:w=2
if d<w{goto C
}
x=d
D:g=x
goto b
c:u=t
goto g
u:t=l2+19
goto c
v:R= *_i32(a,uint32(l2)+28)
r= *_i32(a,uint32(R)+4)
if r!=0{goto E
}
s=9844351
F:u=s
goto g
E:s=r
goto F
A:Fn35641(m,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto B
C:x=w
goto D
l:Z=int32(*_u16(a,uint32(l0)+2))
if Z!=65532{goto t
}
goto m
n:z=3
goto o
p:h=z
goto q
r:C=h
goto s
}
func Fn32509(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,b,e,i,g,c,h,f,l,n,o,p,q,r,s,t int32
var u,d,v,w,x,y,z,A,B,C,D,E,F,G,j,H int32
var I,J,K int32
var L,N,O,P int64
_,_,_,_,_,_,_=o,y,B,D,F,H,J
k=m.G0
b=k-256
m.G0=b
e=b+96
i=b+32
g=l1
c=l0+76
h=0
e:f=Fn35514(m,b+192,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(b)+196))
if n&1==0{goto b
}
o=Fn35527(m,f,l1+320)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(b)+196))
if q&1==0{goto b
}
*_i32(a,uint32(l3))=5
c:J=Fn35521(m,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d:m.G0=b+256
return
f:H=Fn34827(m,b+124)
a=m.M
I=m.ExcPending
if I==0{goto c
}
a:return
b:r= *_i32(a,uint32(l3))
if 0<r{goto c
}
s=2
*_u16(a,uint32(b)+132)=uint16(s)
*_i32(a,uint32(b)+128)=26254004
Fn34828(m,b+124,f,0,1,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l3))
if!(u<=0){goto f
}
d=b+16
*_i32(a,uint32(d)+8)=h
*_i32(a,uint32(d)+4)=2
*_i32(a,uint32(d))=l0+4
v= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=v
L= *_i64(a,uint32(d))
*_i64(a,uint32(b))=L
w=Fn32577(m,b+28,b+124,l2,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn35529(m,c+-64,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(w))=25857368
A= *_i32(a,uint32(e)+24)
*_i32(a,uint32(c)+24)=A
N= *_i64(a,uint32(e)+16)
*_i64(a,uint32(c)+16)=N
O= *_i64(a,uint32(e)+8)
*_i64(a,uint32(c)+8)=O
P= *_i64(a,uint32(e))
*_i64(a,uint32(c))=P
B=Fn35521(m,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn34827(m,b+124)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn35521(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=h+1
if j!=8{g=g- -64
c=c+96
h=j
goto e
}
goto d
goto d
}
func Fn32902(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var Y,Z,aa,b,ab,ac,ad,ae,g,E,af,F,h,G,u,ag int32
var ah,n,ai,H,v,aj,ak,i,o,I,w,J,al,K,am,an int32
var L,N,d,ao,ap,p,O,x,aq,y,ar,P,as,at,au,av int32
var aw,Q,c,e,q,ax,ay,az,aA,aB,f,r,R,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,j,z,aL,S,k,T,A,aM,aN,s int32
var aO,B,aP,aQ,l,t,U,C,V,aR,W,aS,aT,X,D int32
_,_=aH,aJ
Y=m.G0
Z=m.G4
if Y-Z<65536{goto k
}
aa=m.G0
b=aa-176
m.G0=b
*_i32(a,uint32(b)+164)=l1
ab= *_i32(a,uint32(l2))
ac= *_i32(a,uint32(ab)+44)
m.T0[ac].(func(*base.Module,int32,int32,int32))(m,b+140,l2,l4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l4))
if 0<ae{goto e
}
g=b+140
E=0
af= *_i32(a,uint32(g)+16)
if af<=E{N=E
goto l
}
F= *_i32(a,uint32(g))
if F!=0{goto m
}
n= *_i32(a,uint32(l2)+4)
ai= *_i32(a,uint32(g)+4)
H=0
v= *_i32(a,uint32(ai+H))
if H<=v{goto n
}
ak= *_i32(a,uint32(n)+12)
i=n
o=ak+v&2147483647
b: *_i32(a,uint32(b+164))=o
I= *_i32(a,uint32(g)+8)
if I!=0{goto o
}
am= *_i32(a,uint32(g)+12)
an= *_i32(a,uint32(am+0))
L=an
p: *_i32(a,uint32(l2)+12)=L
N=1
l:if N==0{goto e
}
d=1
q:ao= *_i32(a,uint32(b)+164)
ap=Fn37990(m,ao,8962153)
a=m.M
if ap!=0{goto f
}
p= *_i32(a,uint32(l0)+4)
O=int32(*_u16(a,uint32(p)+8))
x=base.I32_extend16_s(O)
if O&17!=0{y=0
goto g
}
if x&2!=0{y=p+10
goto g
}
aq= *_i32(a,uint32(p)+20)
y=aq
g:ar= *_i32(a,uint32(p)+12)
if x<0{goto r
}
P=x>>5
s:if P!=0{goto t
}
u: *_i32(a,uint32(b)+172)=0
at= *_i32(a,uint32(l2))
au= *_i32(a,uint32(at)+16)
av=m.T0[au].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+172,l4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+168)=av
Q=8
c=b+Q
e= *_i32(a,uint32(b)+172)
*_u16(a,uint32(c)+4)=uint16(Q)
*_i32(a,uint32(c))=26254004
q= *_i32(a,uint32(b+168))
if q==0{goto v
}
if e< -1{goto c
}
if 0&base.B2i32(e== -1)!=0{goto c
}
if e== -1{goto w
}
ay=int32(*_u16(a,uint32(q+e<<1)))
if ay!=0{goto c
}
f=e
r=8
h:if f<=1023{goto x
}
*_i32(a,uint32(c)+8)=f
R=r| -32
y: *_i32(a,uint32(c)+16)=q
*_u16(a,uint32(c)+4)=uint16(R)
*_i32(a,uint32(c)+12)=f+1
i:aC= *_i32(a,uint32(b)+168)
*_i32(a,uint32(b)+4)=aC
aD=2
*_u16(a,uint32(b)+80)=uint16(aD)
*_i32(a,uint32(b)+76)=26254004
Fn34828(m,b+72,c,0,2147483647,l4)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l0)+4)
Fn33565(m,aF,b+72)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn34827(m,b+72)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn35521(m,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
f:j=b+140
z=0
if d<z{D=z
goto j
}
aL= *_i32(a,uint32(j)+16)
if aL<=d{D=z
goto j
}
S= *_i32(a,uint32(j))
if S!=0{goto z
}
s= *_i32(a,uint32(l2)+4)
aO= *_i32(a,uint32(j)+4)
B= *_i32(a,uint32(aO+d<<2))
if 0<=B{goto A
}
aQ= *_i32(a,uint32(s)+12)
l=s
t=aQ+B&2147483647
d: *_i32(a,uint32(b+164))=t
U= *_i32(a,uint32(j)+8)
if U!=0{goto B
}
aS= *_i32(a,uint32(j)+12)
aT= *_i32(a,uint32(aS+d<<2))
X=aT
C: *_i32(a,uint32(l2)+12)=X
D=1
j:if D!=0{d=d+1
goto q
}
e:m.G0=b+176
return
k:base.Wasm_trap_unreachable()
for{}
a:return
m:h= *_i32(a,uint32(l2)+4)
G= *_i32(a,uint32(h)+20)
u=int32(*_u16(a,uint32(F+0)))
if!(u<G){ah= *_i32(a,uint32(h)+12)
i=h
o=ah+u-G
goto b
}
ag= *_i32(a,uint32(h)+4)
i=h
o=ag+u
goto b
n:aj= *_i32(a,uint32(n)+4)
i=n
o=aj+v
goto b
o:w=int32(*_u16(a,uint32(I+0)))
J= *_i32(a,uint32(i)+32)
if J<=w{goto D
}
K=w
E:L=K|1610612736
goto p
D:al= *_i32(a,uint32(i)+28)
K=al+(w-J)
goto E
r:P=ar
goto s
t:as=int32(*_u16(a,uint32(y)))
if as!=0{goto f
}
goto u
v:ax=2
*_u16(a,uint32(c)+4)=uint16(ax)
goto i
w:if e!= -1{f=e
r=8
goto h
}
aA=Fn35766(m,q)
a=m.M
aB=int32(*_u16(a,uint32(c)+4))
f=aA
r=aB
goto h
c:az=1
*_u16(a,uint32(c)+4)=uint16(az)
*_i64(a,uint32(c)+12)=0
goto i
x:R=r&31|f<<5
goto y
z:k= *_i32(a,uint32(l2)+4)
T= *_i32(a,uint32(k)+20)
A=int32(*_u16(a,uint32(S+d<<1)))
if!(A<T){aN= *_i32(a,uint32(k)+12)
l=k
t=aN+A-T
goto d
}
aM= *_i32(a,uint32(k)+4)
l=k
t=aM+A
goto d
A:aP= *_i32(a,uint32(s)+4)
l=s
t=aP+B
goto d
B:C=int32(*_u16(a,uint32(U+d<<1)))
V= *_i32(a,uint32(l)+32)
if V<=C{goto F
}
W=C
G:X=W|1610612736
goto C
F:aR= *_i32(a,uint32(l)+28)
W=aR+(C-V)
goto G
}
func Fn33743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var V,W,X,b,Y,Z,aa,ab,A,ac,B,f,C,q,ad,ae int32
var k,af,D,r,ag,ah,g,l,E,s,F,ai,G,aj,ak,H int32
var I,J,c,al,am,an,ao,h,t,u,n,ap,K,aq,L,ar int32
var d,e,N,as,O,at,au,av,aw,ax,v,ay,P,i,Q,w int32
var az,aA,o,aB,x,aC,aD,j,p,R,y,S,aE,T,aF,aG int32
var U,z int32
V=m.G0
W=m.G4
if V-W<65536{goto i
}
X=m.G0
b=X-32
m.G0=b
*_i32(a,uint32(b)+24)=l1
Y= *_i32(a,uint32(l2))
Z= *_i32(a,uint32(Y)+44)
m.T0[Z].(func(*base.Module,int32,int32,int32))(m,b,l2,l4)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
ab= *_i32(a,uint32(l4))
if 0<ab{goto f
}
A=0
ac= *_i32(a,uint32(b)+16)
if ac<=A{I=A
goto j
}
B= *_i32(a,uint32(b))
if B!=0{goto k
}
k= *_i32(a,uint32(l2)+4)
af= *_i32(a,uint32(b)+4)
D=0
r= *_i32(a,uint32(af+D))
if D<=r{goto l
}
ah= *_i32(a,uint32(k)+12)
g=k
l=ah+r&2147483647
d: *_i32(a,uint32(b+24))=l
E= *_i32(a,uint32(b)+8)
if E!=0{goto m
}
aj= *_i32(a,uint32(b)+12)
ak= *_i32(a,uint32(aj+0))
H=ak
n: *_i32(a,uint32(l2)+12)=H
I=1
j:if I==0{goto f
}
J=l0+4
c=1
o:al= *_i32(a,uint32(l2))
am= *_i32(a,uint32(al)+48)
an=m.T0[am].(func(*base.Module,int32)int32)(m,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
h= -1
t= *_i32(a,uint32(b)+24)
u=int32(*_u8(a,uint32(t)))
if u==0{d=h
goto a
}
n=int32(*_u8(a,uint32(t)+1))
if n==0{d=h
goto a
}
ap=int32(*_u8(a,uint32(t)+2))
if ap!=0{d=h
goto a
}
switch u-108{case 0:goto p
default:case 7:goto q
}
e=0-(base.B2i32(u!=101)|base.B2i32(n!=99))
g:if an!=0{goto r
}
if e== -1{goto b
}
O=J+e<<2
at= *_i32(a,uint32(O))
if at!=0{goto b
}
au= *_i32(a,uint32(l2))
av= *_i32(a,uint32(au)+16)
aw=m.T0[av].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+28,l4)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
*_i32(a,uint32(O))=aw
b:v=0
if c<v{z=v
goto h
}
ay= *_i32(a,uint32(b)+16)
if ay<=c{z=v
goto h
}
P= *_i32(a,uint32(b))
if P!=0{goto s
}
o= *_i32(a,uint32(l2)+4)
aB= *_i32(a,uint32(b)+4)
x= *_i32(a,uint32(aB+c<<2))
if 0<=x{goto t
}
aD= *_i32(a,uint32(o)+12)
j=o
p=aD+x&2147483647
e: *_i32(a,uint32(b+24))=p
R= *_i32(a,uint32(b)+8)
if R!=0{goto u
}
aF= *_i32(a,uint32(b)+12)
aG= *_i32(a,uint32(aF+c<<2))
U=aG
v: *_i32(a,uint32(l2)+12)=U
z=1
h:if z!=0{c=c+1
goto o
}
f:m.G0=b+32
return
i:base.Wasm_trap_unreachable()
for{}
c:return
k:f= *_i32(a,uint32(l2)+4)
C= *_i32(a,uint32(f)+20)
q=int32(*_u16(a,uint32(B+0)))
if!(q<C){ae= *_i32(a,uint32(f)+12)
g=f
l=ae+q-C
goto d
}
ad= *_i32(a,uint32(f)+4)
g=f
l=ad+q
goto d
l:ag= *_i32(a,uint32(k)+4)
g=k
l=ag+r
goto d
m:s=int32(*_u16(a,uint32(E+0)))
F= *_i32(a,uint32(g)+32)
if F<=s{goto w
}
G=s
x:H=G|1610612736
goto n
w:ai= *_i32(a,uint32(g)+28)
G=ai+(s-F)
goto x
a:e=d
goto g
q:L=(n-100)&255
if 16<=uint32(L){d=h
goto a
}
ar= *_i32(a,uint32(L<<2)+uint32(_consts[163]))
d=ar
goto a
p:K=(n-100)&255
if 16<=uint32(K){d=h
goto a
}
aq= *_i32(a,uint32(K<<2)+uint32(_consts[164]))
e=aq
goto g
r:if e== -1{goto b
}
N=J+e<<2
as= *_i32(a,uint32(N))
if as!=0{goto b
}
*_i32(a,uint32(N))=25887386
goto b
s:i= *_i32(a,uint32(l2)+4)
Q= *_i32(a,uint32(i)+20)
w=int32(*_u16(a,uint32(P+c<<1)))
if!(w<Q){aA= *_i32(a,uint32(i)+12)
j=i
p=aA+w-Q
goto e
}
az= *_i32(a,uint32(i)+4)
j=i
p=az+w
goto e
t:aC= *_i32(a,uint32(o)+4)
j=o
p=aC+x
goto e
u:y=int32(*_u16(a,uint32(R+c<<1)))
S= *_i32(a,uint32(j)+32)
if S<=y{goto y
}
T=y
z:U=T|1610612736
goto v
y:aE= *_i32(a,uint32(j)+28)
T=aE+(y-S)
goto z
}
func Fn34192(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,K,c,L,N,d,O,o,p,P,Q,R,i,S,e,T int32
var U,q,r,s,t,u,v,w,V,x,f,j,W,y,g,z int32
var A,X,Y,Z,B,C,D,E,h,aa,ab,F,k,G,ac,ad int32
var l,b,ae,af,H,I,J,ag int32
_=aa
n=0
if l2==n{goto f
}
K= *_i32(a,uint32(l2))
if 0<K{goto a
}
c= *_i32(a,uint32(l0)+28)
L= *_i32(a,uint32(l0)+32)
if c<L{goto g
}
if l1==0{goto a
}
*_i32(a,uint32(l1))=0
a:return 0
f:return 0
g:N=m.G0
d=N-16
m.G0=d
Fn35368(m,28249588)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
o=0
*_i32(a,uint32(d)+12)=o
p= *(*int32)(unsafe.Add(a,_consts[165]))
if p==o{goto h
}
i=p
i:S=m.G0
e=S-16
m.G0=e
if 0<=c{goto j
}
k:q=0
l: *_i32(a,uint32(e)+12)= -1
r=q+1
m:s= *_i32(a,uint32(i)+140)
t=e+12
u= *_i32(a,uint32(t))
v=u+1
w= *_i32(a,uint32(s)+28)
if w<=v{goto n
}
V= *_i32(a,uint32(s))
x=12
f=V+u*x+x
j=v
o:W= *_i32(a,uint32(f))
if 0<=W{goto p
}
y=j+1
if y<w{f=f+12
j=y
goto o
}
g=0
c:if g!=0{goto q
}
A=28249504
X=int32(*(*uint8)(unsafe.Add(a,_consts[166])))
if X!=0{l=A
goto d
}
Y=2
*(*uint16)(unsafe.Add(a,_consts[167]))=uint16(Y)
*(*int32)(unsafe.Add(a,_consts[168]))=26254004
Z=int32(*(*uint8)(unsafe.Add(a,_consts[169])))
if Z!=0{goto e
}
B= *(*int32)(unsafe.Add(a,_consts[170]))
if B==0{goto r
}
D=B
s:E= *(*int32)(unsafe.Add(a,_consts[171]))
if E==32{goto t
}
F=D
k=E
u: *(*int32)(unsafe.Add(a,_consts[171]))=k+1
G=F+k<<2
*_i32(a,uint32(G+132))=0
*_i32(a,uint32(G+4))=22127
e:ac=1
*(*uint8)(unsafe.Add(a,_consts[166]))=uint8(ac)
l=A
d:m.G0=e+16
b=l
v:ae= *(*int32)(unsafe.Add(a,_consts[172]))
Fn37808(m,ae)
a=m.M
m.G0=d+16
*_i32(a,uint32(l0)+28)=c+1
if l1!=0{goto w
}
x:J=int32(*_u16(a,uint32(b)+4))
if J&17!=0{goto a
}
if J&2!=0{goto y
}
ag= *_i32(a,uint32(b)+16)
return ag
b:return 0
h:P=Fn34182(m,d+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P==0{b=n
goto v
}
R= *(*int32)(unsafe.Add(a,_consts[165]))
i=R
goto i
j:T= *_i32(a,uint32(i)+140)
U= *_i32(a,uint32(T)+24)
if c<U{q=c
goto l
}
goto k
z:ad= *_i32(a,uint32(g)+8)
l=ad
goto d
n:g=0
goto c
p: *_i32(a,uint32(t))=j
g=f
goto c
q:z=r-1
if 0<z{r=z
goto m
}
goto z
r:C=28254756
*(*int32)(unsafe.Add(a,_consts[170]))=C
D=C
goto s
t:h=Fn38024(m,260,1)
a=m.M
if h==0{goto e
}
aa=28254744
ab= *(*int32)(unsafe.Add(a,_consts[170]))
*_i32(a,uint32(h))=ab
*(*int32)(unsafe.Add(a,_consts[170]))=h
F=h
k=0
goto u
w:af= *_i32(a,uint32(b)+8)
H=int32(*_i16(a,uint32(b)+4))
if H<0{goto A
}
I=H>>5
B: *_i32(a,uint32(l1))=I
goto x
A:I=af
goto B
y:return b+6
}
func Fn34274(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var v,w,x,f,y,z,A,B,C,D,c,E,F,G,g,H int32
var h,i,I,J,K,L,N,O,P,Q,j,R,S,T,U,V int32
var k,l,n,d,e,o,p,W,q,X,r,s,t int32
var b,u int64
if l1<0{goto c
}
if l1==0{goto d
}
e:b=l1
c=0
f:if b==0{goto g
}
u=base.I64_div_s(b,int64(10))
E= *_i32(a,uint32(l0)+52)
F=Fn34269(m,l0,E+2,0,l2)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F!=0{goto h
}
i:N= *_i32(a,uint32(l2))
if N<=0{b=u
c=c-1
goto f
}
a:return
g:k= *_i32(a,uint32(l0)+52)
l=k+c
n=k-1
if n<=l{goto a
}
d=l
e=n
j:o= *_i32(a,uint32(l0))
p=o+d
W=int32(*_u8(a,uint32(p)))
q=o+e
X=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(p))=uint8(X)
*_u8(a,uint32(q))=uint8(W)
r=1
s=d+r
t=e-r
if s<t{d=s
e=t
goto j
}
goto a
d:O= *_i32(a,uint32(l0)+52)
P=Fn34269(m,l0,O+2,0,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P==0{goto a
}
j= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=j+1
R= *_i32(a,uint32(l0))
S=48
*_u8(a,uint32(j+R))=uint8(S)
T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(l0)+52)
V=0
*_u8(a,uint32(T+U))=uint8(V)
return
c:v= *_i32(a,uint32(l0)+52)
w=Fn34269(m,l0,v+2,0,l2)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w!=0{goto k
}
l:D= *_i32(a,uint32(l2))
if D<=0{goto e
}
goto a
b:return
k:f= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=f+1
y= *_i32(a,uint32(l0))
z=45
*_u8(a,uint32(f+y))=uint8(z)
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(l0)+52)
C=0
*_u8(a,uint32(A+B))=uint8(C)
goto l
h:g= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=g+1
H= *_i32(a,uint32(l0))
h=base.I32_wrap_i64(b-u*10)
i=base.I32_extend8_s(h)>>7
I=h^i-i+48
*_u8(a,uint32(g+H))=uint8(I)
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(l0)+52)
L=0
*_u8(a,uint32(J+K))=uint8(L)
goto i
}
func Fn34505(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var C,b,D,E,q,F,k,f,G,r,H,I,s,J,t,l int32
var K,L,N,u,v,O,P,Q,w,c,R,g,h,S,x,d int32
var T,e,i,U,n,o,y,j,z,V,W,X,A,p,Y,Z int32
var aa,ab int32
var B int64
_,_=Y,aa
C=m.G0
b=C-112
m.G0=b
D= *_i32(a,uint32(l4))
if 0<D{goto b
}
E=int32(*_u8(a,uint32(l1)+4))
if E&1!=0{goto f
}
q=int32(*_u16(a,uint32(l2)+4))
if q&17!=0{goto c
}
if l1==l2{goto c
}
F= *_i32(a,uint32(l2)+16)
k=base.I32_extend16_s(q)
if k&2!=0{goto g
}
f=F
h:if f!=0{goto i
}
c: *_i32(a,uint32(l4))=1
b:m.G0=b+112
return l1
f: *_i32(a,uint32(l4))=1
goto b
i:G= *_i32(a,uint32(l1)+8)
r=int32(*_i16(a,uint32(l1)+4))
H=2
*_u16(a,uint32(b)+52)=uint16(H)
*_i32(a,uint32(b)+48)=26254004
B=0
*_i64(a,uint32(b)+20)=B
*_i32(a,uint32(b)+16)=l1
*_i64(a,uint32(b)+28)=B
I= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+12)=I
s=0
*_u8(a,uint32(b)+36)=uint8(s)
J= *_i32(a,uint32(l2)+8)
if k<s{goto j
}
t=k>>5
k:if r<0{goto l
}
l=r>>5
m:K=Fn34544(m,b+12,t+l,l4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto n
}
o:w= *_i32(a,uint32(b)+20)
if w!=0{goto p
}
q:W= *_i32(a,uint32(l4))
if 0<W{goto r
}
s:aa=Fn35521(m,b+48)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
g:f=l2+6
goto h
j:t=J
goto k
l:l=G
goto m
a:return 0
n:N= *_i32(a,uint32(l2)+8)
u=int32(*_i16(a,uint32(l2)+4))
if u<0{goto t
}
v=u>>5
u:O= *_i32(a,uint32(l0))
P= *_i32(a,uint32(O)+76)
m.T0[P].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,f,f+v<<1,l3,b+48,b+12,l4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto o
t:v=N
goto u
p:c= *_i32(a,uint32(b)+16)
R= *_i32(a,uint32(b)+28)
g=(R-w)>>1
if g< -1{goto d
}
h=int32(*_u16(a,uint32(c)+4))
if h&16==0{goto d
}
S= *_i32(a,uint32(c)+12)
x=h&2
if x!=0{goto v
}
d=S
w:if g== -1{goto x
}
if g<d{goto y
}
y=d
z:j=y
A:if j<=1023{goto B
}
*_i32(a,uint32(c)+8)=j
z=h| -32
C:V=z&65519
*_u16(a,uint32(c)+4)=uint16(V)
d:goto q
v:d=29
goto w
x:T= *_i32(a,uint32(c)+16)
if x!=0{goto D
}
e=T
E:if d<=0{o=e
goto e
}
i=e
F:U=int32(*_u16(a,uint32(i)))
if U==0{o=i
goto e
}
n=i+2
if uint32(n)<uint32(e+d<<1){i=n
goto F
}
o=n
e:j=(o-e)>>1
goto A
D:e=c+6
goto E
y:y=g
goto z
B:z=h&31|j<<5
goto C
r:X= *_i32(a,uint32(b)+56)
A=int32(*_i16(a,uint32(b)+52))
if A<0{goto G
}
p=A>>5
H:Y=Fn35558(m,l1,l-p,2147483647,b+48,0,p)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto s
G:p=X
goto H
}
func Fn35589(m*base.Module,l0 int32)int32{a:=m.M
var j,z,A,B,C,k,c,D,l,d,e,E,b,n,o,f int32
var p,q,r,F,G,g,s,t,H,I,J,u,v,K,L,h int32
var w,N,O,i,P,x,Q,y int32
j=0
z= *_i32(a,uint32(l0))
if z<=j{goto f
}
y=j
g:return y
f:A= *(*int32)(unsafe.Add(a,_consts[173]))
if A==2{goto b
}
B=Fn35370(m,28252856)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto b
}
k=0
c=Fn35224(m,k,8442964,8452724,22936,k,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[175]))=c
l= *_i32(a,uint32(l0))
if 0<l{i=l
goto c
}
d=0
if c==d{b=d
goto d
}
e= *_i32(a,uint32(c)+4)
if e==0{b=d
goto d
}
E=Fn35210(m,e)
a=m.M
b=E+e
d:n= *_i32(a,uint32(b))
if n<=11{goto h
}
f= *_i32(a,uint32(b)+4)
p=n<<2
q=f-p
if 16<=q{goto i
}
j:g= *_i32(a,uint32(b)+8)
s=g-f
if 16<=s{goto k
}
l:J= *_i32(a,uint32(b)+12)
u=J-g
if 16<=u{goto m
}
n:h= *_i32(a,uint32(b)+36)
*(*int32)(unsafe.Add(a,_consts[176]))=int32(uint32(h)>>24)
w=255
*(*int32)(unsafe.Add(a,_consts[177]))=int32(uint32(h)>>16)&w
*(*int32)(unsafe.Add(a,_consts[178]))=int32(uint32(h)>>8)&w
Fn34999(m,19,22937)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0))
i=O
c: *(*int32)(unsafe.Add(a,_consts[174]))=i
Fn35371(m,28252856)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e:Q= *_i32(a,uint32(l0))
y=base.B2i32(Q<=0)
goto g
b:x= *(*int32)(unsafe.Add(a,_consts[174]))
if x<=0{goto e
}
*_i32(a,uint32(l0))=x
goto e
a:return 0
h:o=3
*_i32(a,uint32(l0))=o
i=o
goto c
i:r= -1
F=Fn35189(m,r,r,b+p,q,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[179]))=F
goto j
k:t= -1
H=Fn35189(m,t,t,b+f,s,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[180]))=H
goto l
m:v= -1
K=Fn35189(m,v,v,b+g,u,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[181]))=K
goto n
}
func Fn35836(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var c,J,K,L int32
_,_,_,_,_,_,_,_,_,_,_=f,i,l,p,s,v,y,B,E,H,K
d=m.G0
b=d-16
m.G0=b
e=92
*_u16(a,uint32(b)+14)=uint16(e)
f=Fn35502(m,l0,b+14,0,1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if 65536<=uint32(l1){goto c
}
x=117
*_u16(a,uint32(b)+14)=uint16(x)
y=Fn35502(m,l0,b+14,0,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:A=int32(*_u16(a,uint32(int32(uint32(l1)>>11)&30)+uint32(_consts[182])))
*_u16(a,uint32(b)+14)=uint16(A)
B=Fn35502(m,l0,b+14,0,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u16(a,uint32(int32(uint32(l1)>>7)&30)+uint32(_consts[182])))
*_u16(a,uint32(b)+14)=uint16(D)
E=Fn35502(m,l0,b+14,0,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=int32(*_u16(a,uint32(int32(uint32(l1)>>3)&30)+uint32(_consts[182])))
*_u16(a,uint32(b)+14)=uint16(G)
H=Fn35502(m,l0,b+14,0,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=1
J=int32(*_u16(a,uint32(l1&15<<(uint(c)%32))+uint32(_consts[182])))
*_u16(a,uint32(b)+14)=uint16(J)
K=Fn35502(m,l0,b+14,0,c)
a=m.M
L=m.ExcPending
if L==0{m.G0=b+16
return
}
a:return
c:h=85
*_u16(a,uint32(b)+14)=uint16(h)
i=Fn35502(m,l0,b+14,0,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=int32(*_u16(a,uint32(int32(uint32(l1)>>27)&30)+uint32(_consts[182])))
*_u16(a,uint32(b)+14)=uint16(k)
l=Fn35502(m,l0,b+14,0,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u16(a,uint32(int32(uint32(l1)>>23)&30)+uint32(_consts[182])))
*_u16(a,uint32(b)+14)=uint16(o)
p=Fn35502(m,l0,b+14,0,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u16(a,uint32(int32(uint32(l1)>>19)&30)+uint32(_consts[182])))
*_u16(a,uint32(b)+14)=uint16(r)
s=Fn35502(m,l0,b+14,0,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u16(a,uint32(int32(uint32(l1)>>15)&30)+uint32(_consts[182])))
*_u16(a,uint32(b)+14)=uint16(u)
v=Fn35502(m,l0,b+14,0,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn36197(m*base.Module,l0 int32,l1 int32){a:=m.M
var aN,aO,aP,b,aQ,s,aR,aS,aT,aU,c,aV,t,aW,N,aX int32
var aY,O,aZ,P,Q,R,S,T,U,u,v,w,V,j,f,W int32
var x,a0,a1,X,a2,Y,a3,a4,k,Z,a5,aa,a6,a7,ab,a8 int32
var a9,ba,d,bb,y,bc,ac,bd,be,ad,bf,ae,af,ag,ah,ai int32
var aj,z,A,B,ak,l,g,al,C,bg,bh,am,bi,an,bj,bk int32
var n,ao,bl,bm,ap,bn,bo,bp,e,bq,D,br,aq,bs,bt,ar int32
var bu,as,at,au,av,aw,ax,E,F,G,ay,o,h,az,H,bv int32
var bw,aA,bx,aB,by,bz,p,aC,bA,aD,aE,aF,aG,aH,I,J int32
var K,aI,q,i,aJ,L,bB,bC,aK,bD,aL,bE,bF,r,aM,bG int32
aN=m.G0
aO=m.G4
if aN-aO<65536{goto u
}
aP=m.G0
m.G0=aP-32
b=l0
e:aQ= *_i32(a,uint32(b))
switch aQ-3{case 0:goto v
case 1:goto f
case 2:goto w
case 3:goto x
case 4,5:goto y
default:}
a:bG=m.G0
m.G0=bG+32
return
u:base.Wasm_trap_unreachable()
for{}
v:aE= *_i32(a,uint32(b)+12)
if aE<=0{goto a
}
aF= *_i32(a,uint32(b)+40)
if aF!=0{goto z
}
aG=b+16
A:aH= *_i32(a,uint32(l1)+128)
if aH!=0{goto B
}
I=l1- -64
C:J=0
K=aE
D:aI=aG+J<<2
q= *_i32(a,uint32(aI))
i= *_i32(a,uint32(I+q<<3)+4)
if i==0{r=K
goto g
}
aJ=b
E:L= *_i32(a,uint32(aJ)+8)
if L!=0{goto F
}
if 31<q{goto h
}
if q==0{goto h
}
bB= *_i32(a,uint32(i)+44)
*_i32(a,uint32(i)+44)=int32(int64(bB)|int64(int32(1)<<(uint(q)%32)))
h:bC= *_i32(a,uint32(i)+4)
aK=1048576
*_i32(a,uint32(i)+4)=bC|aK
bD= *_i32(a,uint32(aI))
aL= *_i32(a,uint32(I+bD<<3))
bE= *_i32(a,uint32(aL)+4)
*_i32(a,uint32(aL)+4)=bE|aK
bF= *_i32(a,uint32(b)+12)
r=bF
g:aM=J+1
if aM<r{J=aM
K=r
goto D
}
goto a
w:ab= *_i32(a,uint32(b)+12)
if ab!=0{goto G
}
H:bm= *_i32(a,uint32(b)+16)
if bm!=3{goto a
}
ap= *_i32(a,uint32(b)+20)
if ap!=0{goto I
}
J:aD= *_i32(a,uint32(b)+24)
if aD!=0{b=aD
goto e
}
goto a
f:a7= *_i32(a,uint32(b)+12)
b=a7
goto e
x:a6= *_i32(a,uint32(b)+16)
if 15<a6{goto a
}
goto f
y:s=b
K:aR= *_i32(a,uint32(s)+12)
aS=m.G0
aT=m.G4
if aS-aT<65536{goto L
}
aU=m.G0
m.G0=aU-32
c=aR
i:aV= *_i32(a,uint32(c))
switch aV-3{case 0:goto M
case 1:goto j
case 2:goto N
case 3:goto O
case 4,5:goto P
default:}
b:a5=m.G0
m.G0=a5+32
aa= *_i32(a,uint32(s)+16)
if aa!=0{s=aa
goto K
}
goto a
L:base.Wasm_trap_unreachable()
for{}
M:R= *_i32(a,uint32(c)+12)
if R<=0{goto b
}
S= *_i32(a,uint32(c)+40)
if S!=0{goto Q
}
T=c+16
R:U= *_i32(a,uint32(l1)+128)
if U!=0{goto S
}
u=l1- -64
T:v=0
w=R
U:V=T+v<<2
j= *_i32(a,uint32(V))
f= *_i32(a,uint32(u+j<<3)+4)
if f==0{k=w
goto k
}
W=c
V:x= *_i32(a,uint32(W)+8)
if x!=0{goto W
}
if 31<j{goto l
}
if j==0{goto l
}
a0= *_i32(a,uint32(f)+44)
*_i32(a,uint32(f)+44)=int32(int64(a0)|int64(int32(1)<<(uint(j)%32)))
l:a1= *_i32(a,uint32(f)+4)
X=1048576
*_i32(a,uint32(f)+4)=a1|X
a2= *_i32(a,uint32(V))
Y= *_i32(a,uint32(u+a2<<3))
a3= *_i32(a,uint32(Y)+4)
*_i32(a,uint32(Y)+4)=a3|X
a4= *_i32(a,uint32(c)+12)
k=a4
k:Z=v+1
if Z<k{v=Z
w=k
goto U
}
goto b
N:O= *_i32(a,uint32(c)+12)
if O!=0{goto X
}
Y:aZ= *_i32(a,uint32(c)+16)
if aZ!=3{goto b
}
P= *_i32(a,uint32(c)+20)
if P!=0{goto Z
}
aa:Q= *_i32(a,uint32(c)+24)
if Q!=0{c=Q
goto i
}
goto b
j:aY= *_i32(a,uint32(c)+12)
c=aY
goto i
O:aX= *_i32(a,uint32(c)+16)
if 15<aX{goto b
}
goto j
P:t=c
ab:aW= *_i32(a,uint32(t)+12)
Fn36197(m,aW,l1)
a=m.M
N= *_i32(a,uint32(t)+16)
if N!=0{t=N
goto ab
}
goto b
X:Fn36197(m,O,l1)
a=m.M
goto Y
Z:Fn36197(m,P,l1)
a=m.M
goto aa
Q:T=S
goto R
S:u=U
goto T
W:if x!=f{W=x
goto V
}
k=w
goto k
G:a8=m.G0
a9=m.G4
if a8-a9<65536{goto ac
}
ba=m.G0
m.G0=ba-32
d=ab
m:bb= *_i32(a,uint32(d))
switch bb-3{case 0:goto ad
case 1:goto n
case 2:goto ae
case 3:goto af
case 4,5:goto ag
default:}
c:bl=m.G0
m.G0=bl+32
goto H
ac:base.Wasm_trap_unreachable()
for{}
ad:ag= *_i32(a,uint32(d)+12)
if ag<=0{goto c
}
ah= *_i32(a,uint32(d)+40)
if ah!=0{goto ah
}
ai=d+16
ai:aj= *_i32(a,uint32(l1)+128)
if aj!=0{goto aj
}
z=l1- -64
ak:A=0
B=ag
al:ak=ai+A<<2
l= *_i32(a,uint32(ak))
g= *_i32(a,uint32(z+l<<3)+4)
if g==0{n=B
goto o
}
al=d
am:C= *_i32(a,uint32(al)+8)
if C!=0{goto an
}
if 31<l{goto p
}
if l==0{goto p
}
bg= *_i32(a,uint32(g)+44)
*_i32(a,uint32(g)+44)=int32(int64(bg)|int64(int32(1)<<(uint(l)%32)))
p:bh= *_i32(a,uint32(g)+4)
am=1048576
*_i32(a,uint32(g)+4)=bh|am
bi= *_i32(a,uint32(ak))
an= *_i32(a,uint32(z+bi<<3))
bj= *_i32(a,uint32(an)+4)
*_i32(a,uint32(an)+4)=bj|am
bk= *_i32(a,uint32(d)+12)
n=bk
o:ao=A+1
if ao<n{A=ao
B=n
goto al
}
goto c
ae:ad= *_i32(a,uint32(d)+12)
if ad!=0{goto ao
}
ap:bf= *_i32(a,uint32(d)+16)
if bf!=3{goto c
}
ae= *_i32(a,uint32(d)+20)
if ae!=0{goto aq
}
ar:af= *_i32(a,uint32(d)+24)
if af!=0{d=af
goto m
}
goto c
n:be= *_i32(a,uint32(d)+12)
d=be
goto m
af:bd= *_i32(a,uint32(d)+16)
if 15<bd{goto c
}
goto n
ag:y=d
as:bc= *_i32(a,uint32(y)+12)
Fn36197(m,bc,l1)
a=m.M
ac= *_i32(a,uint32(y)+16)
if ac!=0{y=ac
goto as
}
goto c
ao:Fn36197(m,ad,l1)
a=m.M
goto ap
aq:Fn36197(m,ae,l1)
a=m.M
goto ar
ah:ai=ah
goto ai
aj:z=aj
goto ak
an:if C!=g{al=C
goto am
}
n=B
goto o
I:bn=m.G0
bo=m.G4
if bn-bo<65536{goto at
}
bp=m.G0
m.G0=bp-32
e=ap
q:bq= *_i32(a,uint32(e))
switch bq-3{case 0:goto au
case 1:goto r
case 2:goto av
case 3:goto aw
case 4,5:goto ax
default:}
d:bA=m.G0
m.G0=bA+32
goto J
at:base.Wasm_trap_unreachable()
for{}
au:au= *_i32(a,uint32(e)+12)
if au<=0{goto d
}
av= *_i32(a,uint32(e)+40)
if av!=0{goto ay
}
aw=e+16
az:ax= *_i32(a,uint32(l1)+128)
if ax!=0{goto aA
}
E=l1- -64
aB:F=0
G=au
aC:ay=aw+F<<2
o= *_i32(a,uint32(ay))
h= *_i32(a,uint32(E+o<<3)+4)
if h==0{p=G
goto s
}
az=e
aD:H= *_i32(a,uint32(az)+8)
if H!=0{goto aE
}
if 31<o{goto t
}
if o==0{goto t
}
bv= *_i32(a,uint32(h)+44)
*_i32(a,uint32(h)+44)=int32(int64(bv)|int64(int32(1)<<(uint(o)%32)))
t:bw= *_i32(a,uint32(h)+4)
aA=1048576
*_i32(a,uint32(h)+4)=bw|aA
bx= *_i32(a,uint32(ay))
aB= *_i32(a,uint32(E+bx<<3))
by= *_i32(a,uint32(aB)+4)
*_i32(a,uint32(aB)+4)=by|aA
bz= *_i32(a,uint32(e)+12)
p=bz
s:aC=F+1
if aC<p{F=aC
G=p
goto aC
}
goto d
av:ar= *_i32(a,uint32(e)+12)
if ar!=0{goto aF
}
aG:bu= *_i32(a,uint32(e)+16)
if bu!=3{goto d
}
as= *_i32(a,uint32(e)+20)
if as!=0{goto aH
}
aI:at= *_i32(a,uint32(e)+24)
if at!=0{e=at
goto q
}
goto d
r:bt= *_i32(a,uint32(e)+12)
e=bt
goto q
aw:bs= *_i32(a,uint32(e)+16)
if 15<bs{goto d
}
goto r
ax:D=e
aJ:br= *_i32(a,uint32(D)+12)
Fn36197(m,br,l1)
a=m.M
aq= *_i32(a,uint32(D)+16)
if aq!=0{D=aq
goto aJ
}
goto d
aF:Fn36197(m,ar,l1)
a=m.M
goto aG
aH:Fn36197(m,as,l1)
a=m.M
goto aI
ay:aw=av
goto az
aA:E=ax
goto aB
aE:if H!=h{az=H
goto aD
}
p=G
goto s
z:aG=aF
goto A
B:I=aH
goto C
F:if L!=i{aJ=L
goto E
}
r=K
goto g
}
func Fn36588(m*base.Module,l0 int32)int32{a:=m.M
var r,d,e,c,s,b,h,t,u,i,v,w,j,x,y,k int32
var z,A,l,B,C,f,n,o,D,g,p int32
var q int64
if l0==0{goto c
}
r= *_i32(a,uint32(l0)+332)
if r== -1{goto c
}
d= *_i32(a,uint32(l0)+732)
if d==0{goto e
}
b=Fn38022(m,d+180)
a=m.M
if b==0{goto c
}
base.MemoryCopy(m,b,l0+480,int32(144))
*_i32(a,uint32(b)+164)= -1
q= -1
*_i64(a,uint32(b)+156)=q
*_i64(a,uint32(b)+148)=q
h= *_i32(a,uint32(l0)+16)
if h!=0{goto f
}
g:i= *_i32(a,uint32(l0)+64)
if i!=0{goto h
}
i:j= *_i32(a,uint32(l0)+68)
if j!=0{goto j
}
k:k= *_i32(a,uint32(l0)+72)
if k!=0{goto l
}
m:l= *_i32(a,uint32(l0)+76)
if l!=0{goto n
}
o: *_i32(a,uint32(b)+172)=773247492
f= *_i32(a,uint32(l0)+728)
n=8
*_i32(a,uint32(b)+176)=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(n)%32))^base.I32_rotr(f,n)
o= *_i32(a,uint32(l0)+732)
if o!=0{goto p
}
q:g=d+12
p=8
*_i32(a,uint32(b)+168)=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(p)%32))^base.I32_rotr(g,p)
return b
c:return 0
e:e=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(176)))
c=Fn38022(m,e)
a=m.M
if c==0{goto d
}
s=int32(*_u8(a,uint32(c-4)))
if s&3==0{goto d
}
if e==0{goto d
}
base.MemoryFill(m,c,int32(0),e)
d:return c
a:Fn38023(m,b)
a=m.M
goto c
f:t=Fn36598(m,h,b+148,l0,8453070)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{goto a
}
goto g
b:return 0
h:v=Fn36598(m,i,b+152,l0,8579133)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{goto a
}
goto i
j:x=Fn36598(m,j,b+156,l0,8949172)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x==0{goto a
}
goto k
l:z=Fn36598(m,k,b+160,l0,8800619)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{goto a
}
goto m
n:B=Fn36598(m,l,b+164,l0,8477632)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B==0{goto a
}
goto o
p:D= *_i32(a,uint32(l0)+736)
base.MemoryCopy(m,b+180,D,o)
goto q
}
func Fn36999(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32,l5 int32)int32{a:=m.M
var aX,b,ai,aY,aj,aZ,ak,a0,a1,a2,a3,a4,a5,a6,a7,a8 int32
var a9,O,P,u,v,w,x,al,Q,am,an,ao,ap,R,aq,ar int32
var as,at,c,y,d,S,e,au,z,T,av,f,U,A,V,B int32
var W,X,aw,ax,Y,ay,Z,aa,C,ab,az,aA,ac,D,E,aB int32
var aC,ad,ae,af,aD,aE,aF,aG,F,ba,bb,bc,bd,be,bf,n int32
var g,bg,G,bh,bi,bj,aH,bk,o,h,bl,H,bm,bn,bo,aI int32
var bp,p,i,bq,I,br,bs,bt,aJ,aK,ag,aL,q,aM,aN,aO int32
var bu,r,j,bv,J,bw,bx,by,aP,bz,ah,bA,s,k,bB,K int32
var bC,bD,bE,aQ,bF,t,l,bG,L,bH,bI,bJ,aR,aS int32
var aT,aU,aV,aW,N int64
_,_=ba,bz
aX=m.G0
b=aX-96
m.G0=b
ai=12
aY= *_i32(a,uint32(l4+ai))
aj=8
aZ= *_i32(a,uint32(l4+aj))
ak=4
a0= *_i32(a,uint32(l4+ak))
a1= *_i32(a,uint32(l5+28))
a2= *_i32(a,uint32(l5+24))
a3= *_i32(a,uint32(l5+20))
a4= *_i32(a,uint32(l5+16))
a5= *_i32(a,uint32(l5+ai))
a6= *_i32(a,uint32(l5+aj))
a7= *_i32(a,uint32(l5+ak))
a8= *_i32(a,uint32(l4))
a9= *_i32(a,uint32(l5))
O=a8
P=a9
u=1797285236
v=2036477234
w=857760878
x=1634760805
al=a0
Q=a4
am=aZ
an=a5
ao=a6
ap=a7
R=a3
aq=aY
ar=a2
as=a1
at=22
d:c=7
y=base.I32_rotl(x+R,c)^an
d=9
S=base.I32_rotl(y+x,d)^am
e=13
au=base.I32_rotl(S+y,e)^R
z=base.I32_rotl(u+Q,c)^ao
T=base.I32_rotl(z+u,d)^al
av=base.I32_rotl(T+z,e)^Q
f=18
U=base.I32_rotl(av+T,f)^u
A=as^base.I32_rotl(O+v,c)
V=au^base.I32_rotl(U+A,c)
B=aq^base.I32_rotl(P+w,c)
W=ar^base.I32_rotl(B+w,d)
X=base.I32_rotl(V+U,d)^W
aw=base.I32_rotl(X+V,e)^A
ax=base.I32_rotl(aw+X,f)^U
Y=base.I32_rotl(v+A,d)^ap
ay=base.I32_rotl(A+Y,e)^O
Z=base.I32_rotl(ay+Y,f)^v
aa=base.I32_rotl(Z+B,c)^av
C=base.I32_rotl(aa+Z,d)^S
ab=base.I32_rotl(C+aa,e)^B
az=base.I32_rotl(ab+C,f)^Z
aA=base.I32_rotl(B+W,e)^P
ac=base.I32_rotl(W+aA,f)^w
D=base.I32_rotl(ac+y,c)^ay
E=base.I32_rotl(D+ac,d)^T
aB=base.I32_rotl(E+D,e)^y
aC=base.I32_rotl(aB+E,f)^ac
ad=base.I32_rotl(S+au,f)^x
ae=base.I32_rotl(ad+z,c)^aA
af=base.I32_rotl(ae+ad,d)^Y
aD=base.I32_rotl(af+ae,e)^z
aE=base.I32_rotl(aD+af,f)^ad
aF=2
aG=at-aF
if uint32(aF)<uint32(aG){O=D
P=ae
u=ax
v=az
w=aC
x=aE
al=E
Q=aa
am=C
an=aB
ao=aD
ap=af
R=V
aq=ab
ar=X
as=aw
at=aG
goto d
}
*_i32(a,uint32(b))=aE
*_i32(a,uint32(b+28))=ab
*_i32(a,uint32(b+24))=C
*_i32(a,uint32(b+20))=E
*_i32(a,uint32(b+16))=D
*_i32(a,uint32(b+12))=ax
*_i32(a,uint32(b+8))=az
*_i32(a,uint32(b+4))=aC
F=l4+16
ba=Fn37013(m,b+32,32,F,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *(*int32)(unsafe.Add(a,_consts[183]))
bd=m.T0[bc].(func(*base.Module,int32,int32,int64,int32)int32)(m,l2,l1,l3,b+32)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=0{goto e
}
if l0==0{goto f
}
if base.B2i32(uint32(l0)<uint32(l1))&base.B2i32(uint64(base.I64_extend_i32_u(l1-l0))<uint64(l3))==0{goto g
}
h:aK=base.I32_wrap_i64(l3)
if aK!=0{goto i
}
j:aT=32
if uint64(aT)<=uint64(l3){goto k
}
aU=l3
l:ag=l0
N=aU
m:aL=b- -64
q=base.I32_wrap_i64(N)
aM=0
aN=base.B2i32(q==aM)
if aN==aM{goto n
}
o:aO=b+32
Fn37015(m,aO,aO,N+32,F,b)
a=m.M
if aN==0{goto p
}
q:bu=m.G0
r=bu-16
*_i32(a,uint32(r)+12)=b+32
j=0
r:bv= *_i32(a,uint32(r)+12)
J=0
*_u8(a,uint32(bv+j))=uint8(J)
bw= *_i32(a,uint32(r)+12)
*_u8(a,uint32(bw+j+1))=uint8(J)
bx= *_i32(a,uint32(r)+12)
*_u8(a,uint32(bx+j+2))=uint8(J)
by= *_i32(a,uint32(r)+12)
*_u8(a,uint32(by+j+3))=uint8(J)
aP=j+4
if 64!=aP{j=aP
goto r
}
if uint64(l3)<33{goto b
}
bz=Fn37014(m,l0+q,ag+q,l3-N,F,1,b)
a=m.M
b:bF=m.G0
t=bF-16
*_i32(a,uint32(t)+12)=b
l=0
s:bG= *_i32(a,uint32(t)+12)
L=0
*_u8(a,uint32(bG+l))=uint8(L)
bH= *_i32(a,uint32(t)+12)
*_u8(a,uint32(bH+l+1))=uint8(L)
bI= *_i32(a,uint32(t)+12)
*_u8(a,uint32(bI+l+2))=uint8(L)
bJ= *_i32(a,uint32(t)+12)
*_u8(a,uint32(bJ+l+3))=uint8(L)
aR=l+4
if 32!=aR{l=aR
goto s
}
t:aS=0
u:m.G0=b+96
return aS
a:return 0
e:bf=m.G0
n=bf-16
*_i32(a,uint32(n)+12)=b
g=0
v:bg= *_i32(a,uint32(n)+12)
G=0
*_u8(a,uint32(bg+g))=uint8(G)
bh= *_i32(a,uint32(n)+12)
*_u8(a,uint32(bh+g+1))=uint8(G)
bi= *_i32(a,uint32(n)+12)
*_u8(a,uint32(bi+g+2))=uint8(G)
bj= *_i32(a,uint32(n)+12)
*_u8(a,uint32(bj+g+3))=uint8(G)
aH=g+4
if 32!=aH{g=aH
goto v
}
aS= -1
goto u
f:bk=m.G0
o=bk-16
*_i32(a,uint32(o)+12)=b
h=0
w:bl= *_i32(a,uint32(o)+12)
H=0
*_u8(a,uint32(bl+h))=uint8(H)
bm= *_i32(a,uint32(o)+12)
*_u8(a,uint32(bm+h+1))=uint8(H)
bn= *_i32(a,uint32(o)+12)
*_u8(a,uint32(bn+h+2))=uint8(H)
bo= *_i32(a,uint32(o)+12)
*_u8(a,uint32(bo+h+3))=uint8(H)
aI=h+4
if 32!=aI{h=aI
goto w
}
bp=m.G0
p=bp-16
*_i32(a,uint32(p)+12)=b+32
i=0
x:bq= *_i32(a,uint32(p)+12)
I=0
*_u8(a,uint32(bq+i))=uint8(I)
br= *_i32(a,uint32(p)+12)
*_u8(a,uint32(br+i+1))=uint8(I)
bs= *_i32(a,uint32(p)+12)
*_u8(a,uint32(bs+i+2))=uint8(I)
bt= *_i32(a,uint32(p)+12)
*_u8(a,uint32(bt+i+3))=uint8(I)
aJ=i+4
if 64!=aJ{i=aJ
goto x
}
goto t
y:ah=b+32
Fn37015(m,ah,ah,32,F,b)
a=m.M
bA=m.G0
s=bA-16
*_i32(a,uint32(s)+12)=ah
k=0
z:bB= *_i32(a,uint32(s)+12)
K=0
*_u8(a,uint32(bB+k))=uint8(K)
bC= *_i32(a,uint32(s)+12)
*_u8(a,uint32(bC+k+1))=uint8(K)
bD= *_i32(a,uint32(s)+12)
*_u8(a,uint32(bD+k+2))=uint8(K)
bE= *_i32(a,uint32(s)+12)
*_u8(a,uint32(bE+k+3))=uint8(K)
aQ=k+4
if 64!=aQ{k=aQ
goto z
}
goto b
c:if l3==0{goto y
}
aV=32
if uint64(aV)<=uint64(l3){goto A
}
aW=l3
B:ag=l1
N=aW
goto m
g:if uint32(l0)<=uint32(l1){goto c
}
if uint64(l3)<=uint64(base.I64_extend_i32_u(l0-l1)){goto c
}
goto h
i:base.MemoryCopy(m,l0,l1,aK)
goto j
k:aU=aT
goto l
A:aW=aV
goto B
n:base.MemoryCopy(m,aL,ag,q)
goto o
p:base.MemoryCopy(m,l0,aL,q)
goto q
}
func Fn37167(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ad,ae,af,i,ag,c,ah,ai,g,d,y,z,A,B,C,D int32
var l,E,F,n,G,H,o,I,J,K,L,p,q,r,s,N int32
var O,t,P,Q,R,b,S,u,T,aj,ak,al,am,an,ao,U int32
var v,w,V,ap,e,aq,ar,j,as,at,f,au,k,av,W,X int32
var aw,ax,ay,Y,x,az,Z,aa,aA,aB,aC,ab,aD,aE,aF,aG int32
var aH,ac,aI,aJ,aK,aL,aM,h int32
ad=m.G0
ae=m.G4
if ad-ae<65536{goto j
}
af=m.G0
i=af-16
m.G0=i
if l0==0{goto b
}
if l1==0{goto b
}
if l2==0{goto b
}
ag= *_i32(a,uint32(l1)+4)
if ag== -1{goto b
}
c= *_i32(a,uint32(l0))
if c==0{goto b
}
ah= *_i32(a,uint32(c))
if ah==0{goto b
}
ai= *_i32(a,uint32(l1))
g= *_i32(a,uint32(ai)+52)
d=0
if g==d{e=d
goto c
}
if l2==0{e=d
goto c
}
y= *_i32(a,uint32(g)+4)
if y==0{e=d
goto c
}
z= *_i32(a,uint32(g)+16)
A=base.I32_rotl(z,int32(15))
B=z^15104
C=int32(*_u8(a,uint32(l2)))
if C!=0{goto k
}
o=B
I=A
l:J= *_i32(a,uint32(g))
K=o*81
L=7
p=5
q=base.I32_rotl(K+base.I32_rotl(I+o*9,L)*p,L)*p
r=q^K+base.I32_rotl(q,int32(14))
s=r^q+base.I32_rotl(r,int32(26))
N=s^r+base.I32_rotl(s,p)
O=N^s+base.I32_rotl(N,int32(24))
t=y-1
P=O&t
Q=J+P*20
R= *_i32(a,uint32(Q))
if R==0{e=d
goto c
}
b=Q
S=R
u=0
m:if S!=O|-2147483648{goto e
}
T= *_i32(a,uint32(b)+4)
aj= *_i32(a,uint32(g)+12)
if aj==0{goto f
}
if l2!=T{goto f
}
ak= *_i32(a,uint32(b)+8)
if ak!=0{goto f
}
al= *_i32(a,uint32(b)+12)
if al==0{goto g
}
f:am=Fn37990(m,T,l2)
a=m.M
if am!=0{goto e
}
an= *_i32(a,uint32(b)+8)
if an!=0{goto e
}
ao= *_i32(a,uint32(b)+12)
if ao==0{goto g
}
e:U=u+(P+1)
if U&t!=0{goto n
}
v=J
o:w= *_i32(a,uint32(v))
if w==0{e=d
goto c
}
V=u+1
if uint32(V)<=uint32((U-w)&t){b=v
S=w
u=V
goto m
}
e=d
c:if e!=0{goto b
}
aq= *_i32(a,uint32(l1))
ar= *_i32(a,uint32(c))
j=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,aq,l2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[106]))
f=m.T0[at].(func(*base.Module,int32)int32)(m,8)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if f==0{goto p
}
*_i32(a,uint32(f)+4)=j
*_i32(a,uint32(f))=c
ay= *_i32(a,uint32(l1))
Y= *_i32(a,uint32(ay)+52)
if Y!=0{ab=Y
goto h
}
x=Fn15163(m,10)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Z= *_i32(a,uint32(l1))
*_i32(a,uint32(Z)+52)=x
if x!=0{ab=x
goto h
}
aa= *_i32(a,uint32(c)+4)
if aa!=0{goto q
}
r:aB= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[aB].(func(*base.Module,int32))(m,f)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
h= -1
d: *_i32(a,uint32(l1)+4)=h
b:m.G0=i+16
return
j:base.Wasm_trap_unreachable()
for{}
k:D=C
l=l2+1
E=B
F=A
s:n=(E+D&255)*9
G=base.I32_rotl(n+F,int32(7))*5
H=int32(*_u8(a,uint32(l)))
if H!=0{D=H
l=l+1
E=n
F=G
goto s
}
o=n
I=G
goto l
t:ap= *_i32(a,uint32(b)+16)
e=ap
goto c
g:goto t
n:v=b+20
goto o
a:return
p:k=0
Fn37099(m,k,k,k,9768776,k)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
W= -1
X= *_i32(a,uint32(c)+4)
if X==0{h=W
goto d
}
aw= *_i32(a,uint32(l1))
m.T0[X].(func(*base.Module,int32,int32,int32))(m,aw,l2,j)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
h=W
goto d
h:aD=Fn15172(m,ab,l2,f)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD<0{goto u
}
aM= *_i32(a,uint32(l1)+4)
h=aM+1
goto d
q:m.T0[aa].(func(*base.Module,int32,int32,int32))(m,Z,l2,j)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto r
u: *_i32(a,uint32(i))=l2
aF= *(*int32)(unsafe.Add(a,_consts[185]))
aG= *(*int32)(unsafe.Add(a,_consts[186]))
m.T0[aG].(func(*base.Module,int32,int32,int32))(m,aF,9741105,i)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
ac= *_i32(a,uint32(c)+4)
if ac!=0{goto v
}
i:aK= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[aK].(func(*base.Module,int32))(m,f)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
h= -1
goto d
v:aI= *_i32(a,uint32(l1))
m.T0[ac].(func(*base.Module,int32,int32,int32))(m,aI,l2,j)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto i
goto i
}
func Fn37861(m*base.Module,l0 float64,l1 float64)float64{j:=m.M
var A,B,r,C int64
var s,D,h,k,E,F,p,l,q,i,n,G int32
var e,a,t,b,H,I,Q,R,J,K,u,v,S,f,g,c float64
var w,d,L,N,T,U,O,P,x,y,o,V,z float64
if base.F64_eq(l1,l1)&base.F64_eq(l0,l0)==0{goto h
}
A=base.I64_reinterpret_f64(l1)
s=base.I32_wrap_i64(int64(uint64(A)>>32))
D=base.I32_wrap_i64(A)
if s-1072693248|D==0{goto i
}
F=int32(uint32(s)>>30)&2
r=base.I64_reinterpret_f64(l0)
p=F|base.I32_wrap_i64(int64(uint64(r)>>63))
l=base.I32_wrap_i64(int64(uint64(r)>>32))&2147483647
if l|base.I32_wrap_i64(r)==0{goto j
}
q=s&2147483647
if q|D==0{goto k
}
if q!=2146435072{goto l
}
if l!=2146435072{goto m
}
S= *(*float64)(unsafe.Add(j,uint32(p<<3)+uint32(_consts[189])))
return S
h:return base.F64_add(l0,l1)
i:B=base.I64_reinterpret_f64(l0)
h=base.I32_wrap_i64(int64(uint64(B)>>32))&2147483647
if 1141899264<=uint32(h){goto n
}
if uint32(h)<=1071382527{goto o
}
e=base.F64_abs(l0)
if uint32(h)<=1072889855{goto p
}
if uint32(h)<=1073971199{goto q
}
a=base.F64_div(float64(-1),e)
k=3
a:t=base.F64_mul(a,a)
b=base.F64_mul(t,t)
H=base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(-0.036531572744216916)),float64(-0.058335701337905735))),float64(-0.0769187620504483))),float64(-0.11111110405462356))),float64(-0.19999999999876483)))
I=base.F64_mul(t,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(0.016285820115365782)),float64(0.049768779946159324))),float64(0.06661073137387531))),float64(0.09090887133436507))),float64(0.14285714272503466))),float64(0.3333333333333293)))
if uint32(h)<=1071382527{goto r
}
E=k<<3
Q= *(*float64)(unsafe.Add(j,uint32(E)+uint32(_consts[187])))
R= *(*float64)(unsafe.Add(j,uint32(E)+uint32(_consts[188])))
J=base.F64_sub(Q,base.F64_sub(base.F64_sub(base.F64_mul(a,base.F64_add(H,I)),R),a))
if B<0{goto s
}
K=J
t:u=K
d:v=u
e:return v
n:if base.F64_ne(l0,l0)!=0{u=l0
goto d
}
v=base.F64_copysign(float64(1.5707963267948966),l0)
goto e
o:if 1044381696<=uint32(h){a=l0
k= -1
goto a
}
u=l0
goto d
p:if!(uint32(h)<=1072037887){a=base.F64_div(base.F64_add(e,float64(-1)),base.F64_add(e,float64(1)))
k=1
goto a
}
a=base.F64_div(base.F64_add(base.F64_add(e,e),float64(-1)),base.F64_add(e,float64(2)))
k=0
goto a
q:a=base.F64_div(base.F64_add(e,float64(-1.5)),base.F64_add(base.F64_mul(e,float64(1.5)),float64(1)))
k=2
goto a
r:v=base.F64_sub(a,base.F64_mul(a,base.F64_add(H,I)))
goto e
s:K=base.F64_neg(J)
goto t
c:return z
m:V= *(*float64)(unsafe.Add(j,uint32(p<<3)+uint32(_consts[190])))
z=V
goto c
l:if base.B2i32(l!=2146435072)&base.B2i32(uint32(l)<=uint32(q+67108864))==0{goto u
}
if F!=0{goto v
}
w:f=base.F64_abs(base.F64_div(l0,l1))
C=base.I64_reinterpret_f64(f)
i=base.I32_wrap_i64(int64(uint64(C)>>32))&2147483647
if 1141899264<=uint32(i){goto x
}
if uint32(i)<=1071382527{goto y
}
g=base.F64_abs(f)
if uint32(i)<=1072889855{goto z
}
if uint32(i)<=1073971199{goto A
}
c=base.F64_div(float64(-1),g)
n=3
b:w=base.F64_mul(c,c)
d=base.F64_mul(w,w)
L=base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(-0.036531572744216916)),float64(-0.058335701337905735))),float64(-0.0769187620504483))),float64(-0.11111110405462356))),float64(-0.19999999999876483)))
N=base.F64_mul(w,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(0.016285820115365782)),float64(0.049768779946159324))),float64(0.06661073137387531))),float64(0.09090887133436507))),float64(0.14285714272503466))),float64(0.3333333333333293)))
if uint32(i)<=1071382527{goto B
}
G=n<<3
T= *(*float64)(unsafe.Add(j,uint32(G)+uint32(_consts[187])))
U= *(*float64)(unsafe.Add(j,uint32(G)+uint32(_consts[188])))
O=base.F64_sub(T,base.F64_sub(base.F64_sub(base.F64_mul(c,base.F64_add(L,N)),U),c))
if C<0{goto C
}
P=O
D:x=P
f:y=x
g:o=y
E:switch p-1{case 0:goto F
case 1:goto G
case 2:goto H
default:z=o
goto c
}
I:return float64(-3.141592653589793)
J:return float64(3.141592653589793)
j:switch p-2{case 0:goto J
case 1:goto I
default:z=l0
goto c
}
k:return base.F64_copysign(float64(1.5707963267948966),l0)
u:return base.F64_copysign(float64(1.5707963267948966),l0)
v:if uint32(l+67108864)<uint32(q){o=float64(0)
goto E
}
goto w
x:if base.F64_ne(f,f)!=0{x=f
goto f
}
y=base.F64_copysign(float64(1.5707963267948966),f)
goto g
y:if 1044381696<=uint32(i){c=f
n= -1
goto b
}
x=f
goto f
z:if!(uint32(i)<=1072037887){c=base.F64_div(base.F64_add(g,float64(-1)),base.F64_add(g,float64(1)))
n=1
goto b
}
c=base.F64_div(base.F64_add(base.F64_add(g,g),float64(-1)),base.F64_add(g,float64(2)))
n=0
goto b
A:c=base.F64_div(base.F64_add(g,float64(-1.5)),base.F64_add(base.F64_mul(g,float64(1.5)),float64(1)))
n=2
goto b
B:y=base.F64_sub(c,base.F64_mul(c,base.F64_add(L,N)))
goto g
C:P=base.F64_neg(O)
goto D
H:return base.F64_add(base.F64_add(o,float64(-1.2246467991473532e-16)),float64(-3.141592653589793))
G:return base.F64_sub(float64(3.141592653589793),base.F64_add(o,float64(-1.2246467991473532e-16)))
F:return base.F64_neg(o)
}
func Fn38011(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,T,U,V,b,W,X,Y,Z,aa,ab,l,c,n,w,x int32
var i,y,z,e,A,o,B,d,ac,f,C,ad,ae,af,ag,D int32
var ah,ai,aj,j,E,k,F,G,ak,al,am,p,H,I,q,an int32
var J,K,ao,ap,r,s,L,aq,ar,as,N,at,O,P,Q,t int32
var R,g,S,u int32
var h int64
_,_=ai,ar
v=0
T=m.G0
U=m.G4
if T-U<65536{goto e
}
V=m.G0
b=V-208
m.G0=b
*_i32(a,uint32(b)+204)=l2
h=0
*_i64(a,uint32(b)+192)=h
*_i64(a,uint32(b)+184)=h
*_i64(a,uint32(b)+176)=h
*_i64(a,uint32(b)+168)=h
*_i64(a,uint32(b)+160)=h
*_i32(a,uint32(b)+200)=l2
W=Fn38012(m,0,l1,b+200,b+80,b+160)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if W<0{goto f
}
Y= *_i32(a,uint32(l0)+68)
if Y<0{goto g
}
Z= *_i32(a,uint32(l0)+68)
aa=28255056
ab= *(*int32)(unsafe.Add(a,_consts[191]))
if ab!=aa{goto h
}
i:l= *(*int32)(unsafe.Add(a,_consts[192]))
if Z&-1073741825==l{k=0
goto c
}
c=l0+68
n= *_i32(a,uint32(c))
if n!=0{goto j
}
w=l
k: *_i32(a,uint32(c))=w
x=1
if n==0{k=x
goto c
}
i= *_i32(a,uint32(c))
y=l|1073741824
if i!=0{goto l
}
z=y
m: *_i32(a,uint32(c))=z
if i==0{k=x
goto c
}
e=i
n:if e&1073741824==0{goto o
}
d=e
p:ac=m.G0
f=ac-16
m.G0=f
C= -100
q:ad= *_i32(a,uint32(c))
if ad!=d{goto a
}
*_i32(a,uint32(f)+12)=0
ae= *_i32(a,uint32(c))
if ae!=d{goto a
}
*_i32(a,uint32(f)+12)=0
af= *_i32(a,uint32(c))
if af!=d{goto a
}
*_i32(a,uint32(f)+12)=0
ag= *_i32(a,uint32(c))
if ag!=d{goto a
}
*_i32(a,uint32(f)+12)=0
D=C+4
if D!=0{C=D
goto q
}
ah= *_i32(a,uint32(c))
if ah!=d{goto a
}
r:ai=Fn38010(m,c,d,0)
a=m.M
aj= *_i32(a,uint32(c))
if aj==d{goto r
}
a:m.G0=f+16
s:j= *_i32(a,uint32(c))
if j!=0{goto t
}
E=y
u: *_i32(a,uint32(c))=E
if j!=0{e=j
goto n
}
k=1
c:F=base.B2i32(k==0)
v:G= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=G& -33
ak= *_i32(a,uint32(l0)+44)
if ak==0{goto w
}
am= *_i32(a,uint32(l0)+16)
if am!=0{K=v
goto x
}
p=v
y:H= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=H-1|H
I= *_i32(a,uint32(l0))
if I&8!=0{goto z
}
*_i64(a,uint32(l0)+4)=0
q= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+24)=q
*_i32(a,uint32(l0)+20)=q
an= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+16)=q+an
J=0
A:if J!=0{r= -1
s=p
goto B
}
K=p
x:ao=Fn38012(m,l0,l1,b+200,b+80,b+160)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
r=ao
s=K
B:if s!=0{goto C
}
P=r
D:Q= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=Q|G&32
if Q&32!=0{goto E
}
t=P
F:if F!=0{u=t
goto d
}
R=l0+68
G:g= *_i32(a,uint32(R))
if g!=g{goto H
}
S=0
I: *_i32(a,uint32(R))=S
if g!=g{goto G
}
u=t
d:m.G0=b+208
return u
e:base.Wasm_trap_unreachable()
for{}
b:return 0
f:u= -1
goto d
g:F=1
goto v
h:Fn37797(m)
a=m.M
goto i
j:w=n
goto k
l:z=i
goto m
o:A=e|1073741824
o= *_i32(a,uint32(c))
if e==o{goto J
}
B=o
K: *_i32(a,uint32(c))=B
if e!=o{goto s
}
d=A
goto p
J:B=A
goto K
t:E=j
goto u
w: *_i32(a,uint32(l0)+44)=80
*_i32(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+16)=0
al= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=b
p=al
goto y
z: *_i32(a,uint32(l0))=I|32
J= -1
goto A
C:L=0
aq= *_i32(a,uint32(l0)+32)
ar=m.T0[aq].(func(*base.Module,int32,int32,int32)int32)(m,l0,L,L)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
N=0
*_i32(a,uint32(l0)+44)=N
*_i32(a,uint32(l0)+40)=s
*_i32(a,uint32(l0)+24)=N
at= *_i32(a,uint32(l0)+20)
*_i64(a,uint32(l0)+16)=0
if at!=0{goto L
}
O= -1
M:P=O
goto D
L:O=r
goto M
E:t= -1
goto F
H:S=g
goto I
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
