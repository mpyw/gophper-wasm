//go:build !arm64 && !amd64

package p222
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p221"
"math"
"unsafe"
)
func Fn202(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,y,e,f,z,i,A,g,B,l,n,C,o,D,d,E int32
var F,G,j,h,H,p,I,q,J,K,r,s,t,L,N,O int32
var P,k,Q,u,R,v,S,w,T,U,V,b int32
var W,x int64
_=O
c=0
y=m.G0
e=y-16
m.G0=e
f=Fn13251(m,l1,8897176,4)
a=m.M
if f==c{b=c
goto a
}
z=int32(*_u8(a,uint32(f)+8))
if z!=6{b=c
goto a
}
i=Fn13251(m,l1,8916319,13)
a=m.M
if i==0{b=c
goto a
}
A=int32(*_u8(a,uint32(i)+8))
if A!=4{b=c
goto a
}
g=Fn13251(m,l1,8926112,8)
a=m.M
if g==0{b=c
goto a
}
B=int32(*_u8(a,uint32(g)+8))
if B!=6{b=c
goto a
}
W= *_i64(a,uint32(i))
x=W-1
if 2<uint64(x){b=c
goto a
}
if base.I32_wrap_i64(x)!=2{goto c
}
K= *_i32(a,uint32(g))
r= *(*int32)(unsafe.Add(a,_consts[0]))
if r!=0{goto d
}
s=10236884
e:t=Fn167(m,K+20,s)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if t==0{b=c
goto a
}
N= *(*int32)(unsafe.Add(a,_consts[1]))
O=Fn11547(m,e,N)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
k= *_i32(a,uint32(e))
Q=1
*_u8(a,uint32(k-24))=uint8(Q)
*_i32(a,uint32(k-16))=t
u=20
*_i32(a,uint32(k-u))=3
R= *_i32(a,uint32(l0))
v= *_i32(a,uint32(f))
S= *_i32(a,uint32(v)+16)
w=0
T=Fn187(m,R,v+u,S,w,e,w)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
Fn13803(m,e)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
b=T
a:m.G0=e+16
return b
c:l= *_i32(a,uint32(f))
n=20
C= *_i32(a,uint32(l)+16)
o= *_i32(a,uint32(g))
D= *_i32(a,uint32(o)+16)
d=Fn13786(m,l+n,C,9718121,1,o+n,D)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(d)+16)
j=0
h=Fn187(m,F,d+20,G,j,j,j)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
p= *_i32(a,uint32(d)+4)
if p&64!=0{b=h
goto a
}
I= *_i32(a,uint32(d))
q=I-1
*_i32(a,uint32(d))=q
if q!=0{b=h
goto a
}
if p&128!=0{goto f
}
Fn11415(m,d)
a=m.M
J=m.ExcPending
if J==0{b=h
goto a
}
b:return 0
f:Fn38023(m,d)
a=m.M
b=h
goto a
d:s=r
goto e
}
func Fn630(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,b,w,g,h,x,y,c,z,l,n,d,o,A,e,B int32
var C,i,D,E,j,F,G,p,H,I,J,K,L,N,q,O int32
var r,k,P,Q,s,R,S,f,T,t,u int32
v=m.G0
b=v-48
m.G0=b
w= *(*int32)(unsafe.Add(a,_consts[2]))
g=Fn18785(m,l0+24,w)
a=m.M
if g==0{goto b
}
h= *_i32(a,uint32(g)+4)
if h==0{goto b
}
x= *_i32(a,uint32(h)+96)
if x==0{goto b
}
*_i32(a,uint32(b)+24)=265
y= *_i32(a,uint32(g)+104)
*_i32(a,uint32(b)+16)=y
c=Fn11462(m,(l2+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+16)=l2
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
l=c+20
if l2!=0{goto e
}
f:n=0
*_u8(a,uint32(l2+l))=uint8(n)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=c
d= *_i32(a,uint32(h)+96)
o= *_i32(a,uint32(d)+24)
A=int32(*_u8(a,uint32(o)+6))
if A&4==n{j=o
goto d
}
e=Fn11446(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(d)+24)
base.MemoryCopy(m,e,C,int32(156))
i= *_i32(a,uint32(e)+8)
D=int32(*_u8(a,uint32(i)+4))
if D&64!=0{j=e
goto d
}
E= *_i32(a,uint32(i))
*_i32(a,uint32(i))=E+1
j=e
d:F= *_i32(a,uint32(d)+36)
G= *_i32(a,uint32(d)+32)
p=0
Fn12023(m,j,F,G,b,2,b+16,p,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn13803(m,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(b)+8))
if J==8{goto g
}
q=0
h:if q!=0{goto i
}
s=0
R=int32(*_u8(a,uint32(b)+8))
if R==1{f=s
goto c
}
Fn13878(m,8739666,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=s
c:Fn13803(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l3))=0
u=f
j:m.G0=b+48
return u
b:t=0
*_i32(a,uint32(l3))=t
u=t
goto j
a:return 0
e:base.MemoryCopy(m,l,l1,l2)
goto f
g:K= *_i32(a,uint32(b))
L= *_i32(a,uint32(K)+16)
N= *(*int32)(unsafe.Add(a,_consts[3]))
q=base.B2i32(L==N)
goto h
i:O= *_i32(a,uint32(b))
r=O-8
k= *_i32(a,uint32(r))
if k!=0{P= *_i32(a,uint32(k)+800)
*_i32(a,uint32(k)+800)=P+1
Q= *_i32(a,uint32(r))
f=Q
goto c
}
f=0
goto c
}
func Fn758(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,n,o,p,f,q,r,b,s,c,t,g,u,h,v,w int32
var i,x,y,z,A,d,B,e,C,j,D,k int32
var E int64
var F float64
l=Fn23019(m,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
switch l-1{case 0:goto b
case 1:goto c
case 2:goto d
default:case 4:k=1
goto e
}
h=Fn23016(m,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if h==0{goto f
}
d=Fn23017(m,l1,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=Fn11462(m,(d+28)&-8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
j=e+20
if d!=0{goto g
}
h: *_i32(a,uint32(l3))=e
D=0
*_u8(a,uint32(d+j))=uint8(D)
i:k=262
e: *_i32(a,uint32(l3)+8)=k
return
d:f=Fn22923(m,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{goto j
}
b=Fn23017(m,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=Fn11462(m,(b+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto k
}
l: *_i32(a,uint32(l3))=c
u=0
*_u8(a,uint32(b+g))=uint8(u)
goto i
c:F=Fn23018(m,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_f64(a,uint32(l3))=F
*_i32(a,uint32(l3)+8)=5
return
b:E=Fn22902(m,l1,l2)
a=m.M
o=m.ExcPending
if o==0{*_i64(a,uint32(l3))=E
*_i32(a,uint32(l3)+8)=4
return
}
a:return
j:Fn743(m,l0,7,8402184,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l3)+8)=1
return
k:base.MemoryCopy(m,g,f,b)
goto l
f:if l1==0{goto m
}
w= *_i32(a,uint32(l1))
i=w
n:x=Fn23098(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==7{goto o
}
A= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(l3))=A
*_i32(a,uint32(l3)+8)=6
return
m:i=0
goto n
o:Fn743(m,l0,7,8402184,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l3)+8)=1
return
g:base.MemoryCopy(m,j,h,d)
goto h
}
func Fn892(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,c,u,h,v,d,w,x,e,y,z,A,B,C,D,E int32
var i,F,G,f,j,H,I,b,k,l,n,J,g,o,K,L int32
var N,O,P,Q,R,S,p,T,q,r,U int32
var s int64
_=R
t=m.G0
c=t-16
m.G0=c
u= *_i32(a,uint32(l0)+28)
if u!=1{goto f
}
s=Fn934(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=l0+48
y=int32(*_u8(a,uint32(l0)+56))
switch y-6{case 0:goto d
case 1:goto e
default:}
Fn13646(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*_u8(a,uint32(l0)+56))
switch A-6{case 0:goto d
case 1:goto e
default:}
r=0
Fn10898(m,r,2,9450745,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
f:h=1
Fn11502(m,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
w=m.ExcPending
if w==0{goto b
}
a:return
e: *_i32(a,uint32(c)+8)=3
F=Fn13254(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=F
f= *_i32(a,uint32(e))
j= *_i32(a,uint32(f)+20)
if j==0{goto b
}
H= *_i32(a,uint32(f)+8)
I= *_i32(a,uint32(f)+16)
b=I
k=j
g:l=int32(*_u8(a,uint32(b+8)))
switch l{case 0:goto c
default:g=b
o=l
case 10:goto h
}
i:if o&255==6{goto j
}
p=0
Fn10898(m,p,2,9450745,p)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c:q=k-1
if q!=0{b=b+(32-H<<2&16)
k=q
goto g
}
goto b
d:B= *(*int32)(unsafe.Add(a,_consts[5]))
C= *_i32(a,uint32(e))
D=Fn914(m,B,C,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto k
}
i=2
l: *_i32(a,uint32(l1)+8)=i
goto b
k:i=3
goto l
h:n= *_i32(a,uint32(b))
J=int32(*_u8(a,uint32(n)+16))
g=n+8
o=J
goto i
j:K= *(*int32)(unsafe.Add(a,_consts[5]))
L= *_i32(a,uint32(g))
N=Fn914(m,K,L,s)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto c
}
P= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(g))
R=Fn13285(m,P,Q,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
goto c
}
func Fn1172(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,n,o,d,e,p,h,q,f,g,r,i,s,t,u int32
var v,w,x,y,j,z,A,B,k int32
var C,D,l int64
c=m.G0
b=c+ -64
m.G0=b
n= *_i32(a,uint32(l0)+100)
if n==0{goto b
}
o= *_i32(a,uint32(l0)+504)
*_i32(a,uint32(l0)+504)=o+1
*_i32(a,uint32(b)+24)=776
*_i32(a,uint32(b)+16)=l0+504
d=Fn37997(m,l1)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
h=e+20
if d!=0{goto c
}
d:q=0
*_u8(a,uint32(d+h))=uint8(q)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=e
f=Fn37997(m,l2)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
i=g+20
if f!=0{goto e
}
f:s=0
*_u8(a,uint32(i+f))=uint8(s)
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=g
Fn1191(m,l0,l0+100,b,3,c+-48)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(b)+8))
if u!=0{goto g
}
j=2
h:Fn13803(m,c+-48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn13803(m,c+-32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn13803(m,c+-16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=j
i:m.G0=b- -64
return k
b:k=2
goto i
a:return 0
c:base.MemoryCopy(m,h,l1,d)
goto d
e:base.MemoryCopy(m,i,l2,f)
goto f
g:Fn1136(m,l0,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=int32(*_u8(a,uint32(b)+8))
if w==4{goto j
}
D=Fn13641(m,b,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn13803(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=D
k:j=base.I32_wrap_i64(l)
goto h
j:C= *_i64(a,uint32(b))
l=C
goto k
}
func Fn1199(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,b,O,w,P,f,Q,g,c,R,k,h,S,x,T,l int32
var n,y,z,A,i,B,j,C,U,d,o,D,E,p,q,F int32
var V,W,G,r,H,s,I,t,u,X,Y,v,Z,aa,ab,ac int32
var ad,J,ae,e,af,ag,ah,K int32
var ai,aj,L,ak,al int64
N=m.G0
b=N-16
m.G0=b
O= *_i32(a,uint32(l0)+28)
if O!=2{goto g
}
g=l0+48
c= *(*int32)(unsafe.Add(a,_consts[6]))
R=int32(*_u8(a,uint32(l0)+56))
if R==8{goto h
}
v=c
i:if v==0{goto j
}
aa= *_i32(a,uint32(v)+4)
Fn11503(m,3,1,aa+20,0,g)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:m.G0=b+16
return
g:w=2
Fn11502(m,w,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
Q=m.ExcPending
if Q==0{goto b
}
a:return
d: *_u32(a,uint32(b)+12)=uint32(L)
ad= *_i32(a,uint32(d-56))
J=Fn24759(m,ad,b+12)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e= *_i32(a,uint32(u))
af= *_i32(a,uint32(e)+24)
if af!=0{goto k
}
Fn13804(m,e+8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(e)+16)=4
al=int64(*_i32(a,uint32(b)+12))
*_i64(a,uint32(e)+8)=al
e:K=4
*_i32(a,uint32(d-K))=J
*_i32(a,uint32(l1)+8)=K
*_i64(a,uint32(l1))=base.I64_extend_i32_s(J)
goto b
l:aj=Fn13641(m,u,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
L=aj
goto d
h:k= *_i32(a,uint32(g))
if c==0{d=k
goto f
}
h= *_i32(a,uint32(k)+16)
if h==c{d=k
goto f
}
S=int32(*_u8(a,uint32(c)+16))
if S&1!=0{goto m
}
A=h
n:i= *_i32(a,uint32(A)+8)
B=base.B2i32(i==c)
if i==c{j=B
goto c
}
if i!=0{A=i
goto n
}
j=B
c:C=j
o:if C==0{goto p
}
U= *_i32(a,uint32(g))
d=U
f:o=d-52
D=b+8
if D!=0{goto q
}
E=o+24
r:p= *_i32(a,uint32(o))
*_i32(a,uint32(E))=p
if p!=0{goto s
}
q=0
t:if q!=0{goto u
}
v:u=l0- -64
X=int32(*_u8(a,uint32(l0)+72))
if X!=4{goto l
}
ai= *_i64(a,uint32(u))
L=ai
goto d
p:Y= *(*int32)(unsafe.Add(a,_consts[6]))
v=Y
goto i
m:x= *_i32(a,uint32(h)+312)
if x==0{goto w
}
T= *_i32(a,uint32(h)+328)
l=T
n=x-1
x:y= *_i32(a,uint32(l))
z=base.B2i32(y==c)
if y==c{j=z
goto c
}
if n!=0{l=l+4
n=n-1
goto x
}
j=z
goto c
w:C=0
goto o
q:E=D
goto r
s:q=p+8
goto t
u:F=q
y:V= *_i32(a,uint32(F))
Fn1136(m,V-504,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
G=b+8
if G!=0{goto z
}
r=o+24
A:H= *_i32(a,uint32(r))
if H==0{goto B
}
s= *_i32(a,uint32(H))
*_i32(a,uint32(r))=s
if s!=0{goto C
}
I=0
D:t=I
E:if t!=0{F=t
goto y
}
goto v
z:r=G
goto A
B:t=0
goto E
C:I=s+8
goto D
j:Fn11503(m,9,1,0,18,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
k:ak=int64(*_i32(a,uint32(b)+12))
Fn11616(m,e,ak)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto e
goto e
}
func Fn1319(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var N,b,O,P,Q,e,q,R,S,T,i,r,c,s,t,d int32
var f,u,v,j,U,w,x,V,y,W,g,o,z,A,B,h int32
var k,C,D,E,X,Y,l,Z,F,G,aa,ab,n,H,I,J int32
var ac,ad,K,ae,L,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var p int64
_,_=ai,ak
N=m.G0
b=N-48
m.G0=b
O= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=b+28
*_i32(a,uint32(b)+20)=b+44
*_i32(a,uint32(b)+16)=b+32
P=Fn11538(m,O,8572097,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto b
}
e= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(e-16))
if q==0{goto h
}
i= *_i32(a,uint32(q))
r= *_i32(a,uint32(i)+40)
if r!=0{goto i
}
c=9844351
j:s=0
if c==s{goto k
}
t=int32(*_u8(a,uint32(c)))
if t==0{goto l
}
d=c
f=t
u=s
m:v=d+1
if 0<=base.I32_extend8_s(f){g=v
goto d
}
j= -1
U=int32(*_i8(a,uint32(v)))
if-65<U{h=j
goto c
}
w=d+2
x=224
if f&x!=x{g=w
goto d
}
V=int32(*_i8(a,uint32(w)))
if-65<V{h=j
goto c
}
y=240
if f&y==y{goto n
}
g=d+3
d:o=u+1
z=int32(*_u8(a,uint32(g)))
if z!=0{d=g
f=z
u=o
goto m
}
A=0
if A<o{goto o
}
B=A
p:h=B
c:k=h
e:p= *_i64(a,uint32(b)+32)
if 2147483648<=p{goto q
}
if 0<=p{goto f
}
l= *_i32(a,uint32(e-12))
if l!=0{goto r
}
s:if l!=0{goto t
}
u:G=10401464
v:aa=int32(*_u8(a,uint32(G)+9))
Fn1428(m,1,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
a:return
h:R= *_i32(a,uint32(e)+16)
S= *_i32(a,uint32(R)+4)
*_i32(a,uint32(b))=S
Fn13876(m,0,9202913,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
i:c=r
goto j
k:k= -1
goto e
l:k=0
goto e
n:if f&248!=240{h=j
goto c
}
W=int32(*_i8(a,uint32(d)+3))
if-65<W{h=j
goto c
}
g=d+4
goto d
o:B=o
goto p
q:C= *_i32(a,uint32(e-12))
if C!=0{goto w
}
x:E=10401464
y:X=int32(*_u8(a,uint32(E)+9))
Fn1428(m,1,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
w:D= *_i32(a,uint32(C)+4)
if D!=0{E=D
goto y
}
goto x
f:n=base.I32_wrap_i64(p)
if uint32(k)<uint32(n){goto z
}
K=Fn15598(m,c,n)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
L=Fn15601(m,c,n,k-n)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn15427(m,i,K)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+44)
ai=Fn15430(m,i,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn15430(m,i,L)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[am].(func(*base.Module,int32))(m,K)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ao].(func(*base.Module,int32))(m,L)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if l2==0{goto b
}
*_i32(a,uint32(l1)+8)=3
goto b
r:Z=int32(*_u8(a,uint32(l)+24))
if Z==2{goto f
}
goto s
t:F= *_i32(a,uint32(l)+4)
if F!=0{G=F
goto v
}
goto u
z:H= *_i32(a,uint32(e-12))
if H!=0{goto A
}
g:J=10401464
B:ac=int32(*_u8(a,uint32(J)+9))
Fn1428(m,1,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
A:I= *_i32(a,uint32(H)+4)
if I!=0{J=I
goto B
}
goto g
goto g
}
func Fn1496(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,x,e,k,y,l,z,f,A,B,n,o,C,p,q,r int32
var s,D,g,t,b,u,E,F,G,v,H,c,h,I,J,K int32
var L,N,O,P,Q,i,R,S,d,T,U,w,V int32
_=O
j=0
x=m.G0
e=x-16
m.G0=e
k=1
y= *_i32(a,uint32(l0)+28)
if y!=k{goto e
}
f=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto f
}
n=1
o=Fn11520(m,f,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if o!=0{g=o
goto c
}
p=9
q=f
r=n
s=4
g:Fn11503(m,p,r,0,s,q)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=e+16
return
c:t= *_i32(a,uint32(l0)+16)
b=t-16
u= *_i32(a,uint32(b))
if u==0{goto h
}
v= *_i32(a,uint32(u))
if l2!=0{goto i
}
S=m.G0
d=S-16
m.G0=d
*_i32(a,uint32(d)+12)=0
T=Fn1707(m,v,b,g,874,d+12)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto j
}
d: *_i32(a,uint32(l1)+8)=1
k:m.G0=d+16
goto b
e:l=1
Fn11502(m,l,l)
a=m.M
z=m.ExcPending
if z==0{p=k
q=j
r=j
s=0
goto g
}
a:return
f:B= *_i32(a,uint32(f))
g=B
goto c
h:E= *_i32(a,uint32(t)+16)
F= *_i32(a,uint32(E)+4)
*_i32(a,uint32(e))=F
Fn13876(m,0,9202913,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:H=m.G0
c=H-16
m.G0=c
h=Fn13254(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(c)+12)=b
*_i32(a,uint32(c)+8)=h
J=Fn1707(m,v,b,g,875,c+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto l
}
N= *(*int32)(unsafe.Add(a,_consts[8]))
O=Fn11547(m,l1,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l1))
i= *_i32(a,uint32(Q-16))
R=1
*_u8(a,uint32(i)+58)=uint8(R)
*_i32(a,uint32(i)+16)=h
*_i32(a,uint32(i)+52)=10399752
m:m.G0=c+16
goto b
l:Fn13315(m,h)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto m
n:Fn1735(m,w,l1,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto k
j:w= *_i32(a,uint32(d)+12)
if w!=0{goto n
}
goto d
goto d
}
func Fn1498(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,v,c,g,w,h,x,e,y,z,i,j,A,k,l,n int32
var o,B,p,q,r,s,C,D,E,t,F,b,d,G,H,I int32
var J,K,L,N,O,P,Q,R,u,S,T,U int32
f=0
v=m.G0
c=v-16
m.G0=c
g=1
w= *_i32(a,uint32(l0)+28)
if w!=g{goto e
}
e=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==6{goto f
}
i=1
j=Fn11520(m,e,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if j!=0{p=j
goto b
}
k=e
l=i
n=9
o=4
g:Fn11503(m,n,l,0,o,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:m.G0=c+16
return
b:q= *_i32(a,uint32(l0)+16)
r=q-16
s= *_i32(a,uint32(r))
if s==0{goto h
}
t= *_i32(a,uint32(s))
F=m.G0
b=F-208
m.G0=b
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=t
d=Fn1708(m,b+40,b+16,p,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if d!=0{goto i
}
Fn3831(m,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn1890(m,b+16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn3807(m,b+40)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d:m.G0=b+208
goto c
e:h=1
Fn11502(m,h,h)
a=m.M
x=m.ExcPending
if x==0{k=f
l=f
n=g
o=0
goto g
}
a:return
f:z= *_i32(a,uint32(e))
p=z
goto b
h:C= *_i32(a,uint32(q)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(c))=D
Fn13876(m,0,9202913,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
i:H=Fn1892(m,b+16,t,d,b+8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
switch H{case 0,19:goto j
default:}
Fn11511(m,1,8639750,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn3831(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn1890(m,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn3807(m,b+40)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto d
j:Fn3831(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn1890(m,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn3807(m,b+40)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(b)+12))
if R!=0{goto k
}
u=2
l: *_i32(a,uint32(l1)+8)=u
goto d
k:u=3
goto l
}
func Fn1613(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,j,l,v,c,w,x,h,y,d,e,z,n,A int32
var B,C,o,k,f,g,D,p,q,b,E,r,F,i,G int32
var H int64
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
j=0
if l0==j{c=j
goto c
}
l= *_i32(a,uint32(l0))
if l==0{c=j
goto c
}
v= *_i32(a,uint32(l))
c=v
c:if c==0{goto f
}
x= *_i32(a,uint32(c)+32)
h=Fn15426(m,x,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if h!=0{goto g
}
o= *_i32(a,uint32(c)+32)
if o==0{goto d
}
k= *_i32(a,uint32(o)+72)
if k==0{goto d
}
f=Fn37997(m,k)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
p=g+20
if f!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
q=0
*_u8(a,uint32(f+p))=uint8(q)
i=q
b:G=m.G0
m.G0=G+32
return i
e:base.Wasm_trap_unreachable()
for{}
f:Fn1428(m,11,1)
a=m.M
w=m.ExcPending
if w==0{i= -1
goto b
}
a:return 0
g:d=Fn37997(m,h)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
n=e+20
if d!=0{goto j
}
k: *_i32(a,uint32(l1))=e
A=0
*_u8(a,uint32(d+n))=uint8(A)
*_i32(a,uint32(l1)+8)=262
B= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[B].(func(*base.Module,int32))(m,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i=0
goto b
j:base.MemoryCopy(m,n,h,d)
goto k
d:b=Fn11437(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+16)=11
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
r=0
*_u8(a,uint32(b)+31)=uint8(r)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
H= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(b)+20)=H
F= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(b)+27)=F
i=r
goto b
h:base.MemoryCopy(m,p,k,f)
goto i
}
func Fn1654(m*base.Module,l0 int32,l1 int32){a:=m.M
var aa,c,u,ab,v,ac,w,d,x,y,z,A,B,ad,C,h int32
var e,ae,D,af,o,p,E,F,G,i,H,j,I,q,k,f int32
var ag,J,ah,r,s,K,L,N,l,O,n,P,ai,g,Q,aj int32
var ak,al,R,S,am,an,ao,ap,aq,t,T,U,V,W,ar,X int32
var Y,as,at,au,Z,b,av int32
aa=m.G0
c=aa-48
m.G0=c
u=1
ab= *_i32(a,uint32(l0)+28)
if ab!=u{goto g
}
d=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==8{goto h
}
if x==1{goto i
}
y=1
z=9
A=d
B=19
j:Fn11503(m,z,y,0,B,A)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
b:m.G0=c+48
return
h:C= *_i32(a,uint32(d))
h= *_i32(a,uint32(C)+16)
e= *(*int32)(unsafe.Add(a,_consts[11]))
if h==e{g=C
goto d
}
ae=int32(*_u8(a,uint32(e)+16))
if ae&1!=0{goto k
}
G=h
l:i= *_i32(a,uint32(G)+8)
H=base.B2i32(i==e)
if i==e{j=H
goto e
}
if i!=0{G=i
goto l
}
j=H
e:I=j
m:q= *_i32(a,uint32(d))
if I!=0{g=q
goto d
}
k= *_i32(a,uint32(q)+16)
f= *(*int32)(unsafe.Add(a,_consts[12]))
if k==f{g=q
goto d
}
ag=int32(*_u8(a,uint32(f)+16))
if ag&1!=0{goto n
}
N=k
o:l= *_i32(a,uint32(N)+8)
O=base.B2i32(l==f)
if l==f{n=O
goto f
}
if l!=0{N=l
goto o
}
n=O
f:P=n
p:if P==0{goto q
}
ai= *_i32(a,uint32(d))
g=ai
d:Q= *_i32(a,uint32(g-16))
if Q==0{goto r
}
R= *_i32(a,uint32(l0)+16)
S= *_i32(a,uint32(R-16))
if S==0{goto s
}
ap= *_i32(a,uint32(S))
aq= *_i32(a,uint32(Q))
t=aq
t:if t==ap{U=3
goto u
}
T= *_i32(a,uint32(t)+20)
if T!=0{t=T
goto t
}
U=2
u: *_i32(a,uint32(l1)+8)=U
goto b
i: *_i32(a,uint32(l1)+8)=2
goto b
g:v=1
Fn11502(m,v,v)
a=m.M
ac=m.ExcPending
if ac==0{w=0
y=w
z=u
A=0
B=w
goto j
}
c:return
q:V=int32(*_u8(a,uint32(d)+8))
if V==10{goto v
}
X=d
Y=V
w:switch Y&255-2{case 0:goto x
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
default:Z=8793884
}
M:b=Z
a: *_i32(a,uint32(c)+32)=b
Fn11510(m,1,8756091,c+32)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
goto b
k:D= *_i32(a,uint32(h)+312)
if D==0{goto N
}
af= *_i32(a,uint32(h)+328)
o=af
p=D-1
O:E= *_i32(a,uint32(o))
F=base.B2i32(E==e)
if E==e{j=F
goto e
}
if p!=0{o=o+4
p=p-1
goto O
}
j=F
goto e
N:I=0
goto m
n:J= *_i32(a,uint32(k)+312)
if J==0{goto P
}
ah= *_i32(a,uint32(k)+328)
r=ah
s=J-1
Q:K= *_i32(a,uint32(r))
L=base.B2i32(K==f)
if K==f{n=L
goto f
}
if s!=0{r=r+4
s=s-1
goto Q
}
n=L
goto f
P:P=0
goto p
r:aj= *_i32(a,uint32(g)+16)
ak= *_i32(a,uint32(aj)+4)
*_i32(a,uint32(c))=ak
Fn13876(m,0,9202913,c)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
goto b
s:am= *_i32(a,uint32(R)+16)
an= *_i32(a,uint32(am)+4)
*_i32(a,uint32(c)+16)=an
Fn13876(m,0,9202913,c+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
goto b
K:Z=8787396
goto M
y:b=8879606
goto a
x:b=8905609
goto a
F:base.Wasm_trap_unreachable()
for{}
L:b=8524527
goto a
J:b=9023364
goto a
I:b=9017202
goto a
C:b=8423666
goto a
H:b=8952703
goto a
G:b=8952984
goto a
E:b=8987399
goto a
B:b=8850815
goto a
A:b=8524692
goto a
z:b=8482294
goto a
D:as= *_i32(a,uint32(X))
at= *_i32(a,uint32(as)+16)
au= *_i32(a,uint32(at)+4)
b=au+20
goto a
v:W= *_i32(a,uint32(d))
ar=int32(*_u8(a,uint32(W)+16))
X=W+8
Y=ar
goto w
}
func Fn1668(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,g,u,v,J,e,w,K,L,N,c,l,h,O,n,o int32
var f,x,p,y,z,A,q,P,B,C,D,Q,d,R,i int32
var S,j,E,r,F,s,k,T int64
var b,G,t,H float64
I=m.G0
g=I-16
m.G0=g
u=int32(*_u8(a,uint32(l1)+8))
if u==10{goto g
}
e=l1
w=u
h:switch w&255-4{case 0:goto i
case 1:goto j
case 2:goto k
default:}
*_i32(a,uint32(l0)+8)=0
b:m.G0=g+16
return
l: *_i32(a,uint32(l0)+8)=2
T= *_i64(a,uint32(g)+8)
*_i64(a,uint32(l0))=T
goto b
k:c= *_i32(a,uint32(e))
l=int32(*_i8(a,uint32(c)+20))
if 57<l{i=c
goto c
}
h= *_i32(a,uint32(c)+16)
if l<=47{goto m
}
n:n=c+20
o=g+8
f=0
x=int32(*_u8(a,uint32(n)))
p=base.B2i32(x==45)
y=n+p
E=int64(*_i8(a,uint32(y)))
if base.B2i32(1<uint32(h))&base.B2i32(E==48)!=0{d=f
goto a
}
if 19<h-p{d=f
goto a
}
r=E-48
*_i64(a,uint32(o))=r
if x==45{goto o
}
z=1
p:if h!=z{goto q
}
k=r
r:Q=int32(*_u8(a,uint32(n)))
if Q==45{goto s
}
if k<0{d=f
goto a
}
t:d=1
a:if d!=0{goto l
}
R= *_i32(a,uint32(e))
i=R
c: *_i32(a,uint32(l0))=i
*_i32(a,uint32(l0)+8)=1
goto b
j: *_i32(a,uint32(l0)+8)=2
b= *_f64(a,uint32(e))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto u
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto v
}
j=base.I64_trunc_sat_f64_s(b)
e:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{goto d
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto d
}
if base.F64_eq(b,base.F64_convert_i64_s(j))!=0{goto d
}
Fn13652(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto f
}
d: *_i64(a,uint32(l0))=j
goto b
i: *_i32(a,uint32(l0)+8)=2
S= *_i64(a,uint32(e))
*_i64(a,uint32(l0))=S
goto b
g:v= *_i32(a,uint32(l1))
J=int32(*_u8(a,uint32(v)+16))
e=v+8
w=J
goto h
u:Fn13653(m,b)
a=m.M
K=m.ExcPending
if K==0{j=0
goto e
}
f:return
v:Fn13653(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto f
}
G=float64(1.8446744073709552e+19)
t=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),G)),b)
if base.F64_lt(t,float64(0))!=0{goto w
}
H=t
x:j=base.I64_trunc_sat_f64_u(H)
goto e
w:H=base.F64_add(t,G)
goto x
m:if l!=45{i=c
goto c
}
O=int32(*_u8(a,uint32(c)+21))
if uint32((O-58)&255)<246{i=c
goto c
}
goto n
o:z=2
goto p
q:A=p^ -1+h
F=r
q=y+1
y:P=int32(*_u8(a,uint32(q)))
B=P-48
if 9<uint32(B&255){d=f
goto a
}
s=F*10+base.I64_extend_i32_u(B)&255
*_i64(a,uint32(o))=s
C=1
D=A-C
if D!=0{A=D
F=s
q=q+C
goto y
}
k=s
goto r
s:if k-1<0{d=f
goto a
}
*_i64(a,uint32(o))=0-k
goto t
}
func Fn1805(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,I,J,b,K,L,N,l,o,p,O,P,Q,R,c,q int32
var d,r,s,e,g,t,u,j,S,v,w,T,x,U,h,n int32
var y,z,A,i,k,B,C,V,D,W,X,Y,E,F,Z,aa int32
var ab,f,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,G int64
_=ah
H=m.G0
I=m.G4
if H-I<65536{goto g
}
J=m.G0
b=J-32
m.G0=b
K= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
L=Fn11538(m,K,8805266,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L== -1{goto b
}
l= *_i32(a,uint32(l0)+16)
o=l-16
p= *_i32(a,uint32(o))
if p==0{goto h
}
ak= *_i64(a,uint32(b)+24)
if ak<0{goto i
}
c= *_i32(a,uint32(p))
q= *_i32(a,uint32(c)+40)
if q!=0{goto j
}
d=9844351
k:r=0
if d==r{goto l
}
s=int32(*_u8(a,uint32(d)))
if s==0{goto m
}
e=d
g=s
t=r
n:u=e+1
if 0<=base.I32_extend8_s(g){h=u
goto d
}
j= -1
S=int32(*_i8(a,uint32(u)))
if-65<S{i=j
goto c
}
v=e+2
w=224
if g&w!=w{h=v
goto d
}
T=int32(*_i8(a,uint32(v)))
if-65<T{i=j
goto c
}
x=240
if g&x==x{goto o
}
h=e+3
d:n=t+1
y=int32(*_u8(a,uint32(h)))
if y!=0{e=h
g=y
t=n
goto n
}
z=0
if z<n{goto p
}
A=z
q:i=A
c:k=i
e:G= *_i64(a,uint32(b)+24)
if G<=2147483647{goto r
}
s:C= *_i32(a,uint32(l-12))
if C==0{goto f
}
V=int32(*_u8(a,uint32(C)+24))
if V!=2{goto f
}
D=1
Fn1428(m,D,D)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
g:base.Wasm_trap_unreachable()
for{}
a:return
h:O= *_i32(a,uint32(l)+16)
P= *_i32(a,uint32(O)+4)
*_i32(a,uint32(b))=P
Fn13876(m,0,9202913,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
i:Fn11511(m,1,9434711,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
j:d=q
goto k
l:k= -1
goto e
m:k=0
goto e
o:if g&248!=240{i=j
goto c
}
U=int32(*_i8(a,uint32(e)+3))
if-65<U{i=j
goto c
}
h=e+4
goto d
p:A=n
goto q
t:X=Fn15598(m,d,B)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
E= *_i32(a,uint32(b)+24)
F=Fn15601(m,d,E,k-E)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn15427(m,c,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(c)+40)=X
ab= *_i32(a,uint32(c)+32)
f=Fn15368(m,ab,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if f==0{goto u
}
*_i32(a,uint32(f)+40)=F
ag= *_i32(a,uint32(c)+20)
if ag!=0{goto v
}
w:Fn1735(m,f,l1,o)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
r:B=base.I32_wrap_i64(G)
if B<=k{goto t
}
goto s
u:ad= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ad].(func(*base.Module,int32))(m,F)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn1428(m,11,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
v: *_i32(a,uint32(f)+4)=1
ah=Fn15394(m,c,f)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(f)+4)=3
goto w
}
func Fn2773(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ac,b,ad,ae,r,e,af,ag,f,ah,i,ai,w,j,s,aj int32
var x,ak,al,y,k,z,am,g,h,A,an,t,B,C,ao,D int32
var ap,E,F,G,l,H,n,I,J,K,L,N,O,c,d,P int32
var Q,R,S,T,U,V,W,aq,u,ar,X,as,at,au,Y,av int32
var Z,aw,o,aa,ax,ay,az,aA,aB,p,aC,aD,aE,aF,aG,aH int32
var v,aI,aJ,aK,aL,aM,aN,q,aO,aP int32
var ab,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int64
_,_=aA,aG
ac=m.G0
b=ac-16
m.G0=b
ad=Fn9432(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+8)=ad
r= -1
e= *(*int32)(unsafe.Add(a,_consts[13]))
af= *_i32(a,uint32(e)+24)
ag= *_i32(a,uint32(e)+16)
f=Fn11462(m,(af-int32(uint32(ag^r)>>30)&1)<<4- -64)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ab=0
*_i64(a,uint32(f)+8)=ab
*_i64(a,uint32(f))=ab
i=f+16
Fn13598(m,i,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
w=0
*_i32(a,uint32(i)+24)=w
j= *_i32(a,uint32(e)+24)
if j==w{goto b
}
s=f+48
aj=int32(*_u8(a,uint32(e)+19))
if aj&2==0{goto d
}
x= *_i32(a,uint32(e)+216)
if x==0{goto d
}
ak= *(*int32)(unsafe.Add(a,_consts[14]))
al= *_i32(a,uint32(ak+x))
y=al
g:k= *_i32(a,uint32(y))
z=k+j<<4
am=int32(*_u8(a,uint32(e)))
if am!=1{goto h
}
G=j&3
if G!=0{goto i
}
N=s
O=k
j:if uint32((j-1)&268435455)<3{goto b
}
c=N
d=O
k:aS= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aS
aT= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aT
P=24
aU= *_i64(a,uint32(d+P))
*_i64(a,uint32(c+P))=aU
Q=16
aV= *_i64(a,uint32(d+Q))
*_i64(a,uint32(c+Q))=aV
R=40
aW= *_i64(a,uint32(d+R))
*_i64(a,uint32(c+R))=aW
S=32
aX= *_i64(a,uint32(d+S))
*_i64(a,uint32(c+S))=aX
T=48
aY= *_i64(a,uint32(d+T))
*_i64(a,uint32(c+T))=aY
U=56
aZ= *_i64(a,uint32(d+U))
*_i64(a,uint32(c+U))=aZ
V= -64
W=d-V
if W!=z{c=c-V
d=W
goto k
}
b:Fn14160(m,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=i
*_i32(a,uint32(b)+12)=l2
u=Fn9439(m,b+8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
X=l2+l3
as=Fn9440(m,u,b+12,X,b+8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto e
}
au=int32(*_u8(a,uint32(u)+8))
if au!=6{goto e
}
Y= *_i32(a,uint32(u))
av= *_i32(a,uint32(Y)+16)
Z=Y+20
aw=Fn37997(m,Z)
a=m.M
if av==aw{goto l
}
m:Fn13880(m,8848287,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e:aA=Fn11970(m,0,8679734,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
q=r
c:aO= *_i32(a,uint32(b)+8)
Fn9433(m,aO)
a=m.M
aP=m.ExcPending
if aP==0{m.G0=b+16
return q
}
a:return 0
d:y=e+32
goto g
h:g=s
h=k
n:A=4
an= *_i32(a,uint32(h+A))
t= *_i32(a,uint32(h))
B=8
C= *_i32(a,uint32(h+B))
*_i32(a,uint32(g+B))=C
*_i32(a,uint32(g+A))=an
*_i32(a,uint32(g))=t
if C&65280!=0{goto o
}
p:D=12
ap= *_i32(a,uint32(h+D))
*_i32(a,uint32(g+D))=ap
E=16
F=h+E
if F!=z{g=g+E
h=F
goto n
}
goto b
o:ao= *_i32(a,uint32(t))
*_i32(a,uint32(t))=ao+1
goto p
i:l=s
H=G
n=k
q:aQ= *_i64(a,uint32(n)+8)
*_i64(a,uint32(l)+8)=aQ
aR= *_i64(a,uint32(n))
*_i64(a,uint32(l))=aR
I=16
J=l+I
K=n+I
L=H-1
if L!=0{l=J
H=L
n=K
goto q
}
N=J
O=K
goto j
r:p=Fn9439(m,b+8)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn9440(m,p,b+12,X,b+8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto s
}
f:aG=Fn11970(m,0,8593864,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
q=r
goto c
l:o=Z
t:aa=int32(*_u8(a,uint32(o)))
if base.B2i32(5<=uint32(aa-9))&base.B2i32(aa!=32)==0{goto u
}
ax=Fn14173(m,f,o,10)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!= -1{goto r
}
goto m
u:o=o+1
goto t
v:v=0
aI= *_i32(a,uint32(p))
aJ= *_i32(a,uint32(aI)+24)
if aJ==v{q=v
goto c
}
aK=Fn13540(m,i)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(p))
Fn13322(m,aK,aM,1836)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
q=v
goto c
s:aF=int32(*_u8(a,uint32(p)+8))
if aF==7{goto v
}
goto f
goto f
}
func Fn3444(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,w,x,y,z,h,A,i,B,e,C,D,j,k,E,l int32
var n,o,p,F,b,d,f,G,q,H,r,I,c,s,J,K int32
var L,N,t,O,P,Q,R,S,T,U,u,V,W,X,v,Y int32
var Z int64
g=0
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
m.G0=y-32
Fn3096(m,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
h=1
A= *_i32(a,uint32(l0)+28)
if A!=h{goto e
}
e=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==6{goto f
}
j=1
k=Fn11520(m,e,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if k!=0{b=k
goto c
}
l=9
n=e
o=j
p=4
g:Fn11503(m,l,o,0,p,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:Y=m.G0
m.G0=Y+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
c:d= *_i32(a,uint32(l0)+16)
f=d-40
Fn3096(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
q=d-32
H= *_i32(a,uint32(q))
if H==0{goto h
}
Z=int64(*_u32(a,uint32(b)+16))
c=d-36
s=Fn35802(m,0,b+20,Z,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[15]))=K
L= *_i32(a,uint32(c))
if 0<L{goto i
}
t= *_i32(a,uint32(q))
O= *_i32(a,uint32(t))
P= *_i32(a,uint32(O)+32)
m.T0[P].(func(*base.Module,int32,int32,int32))(m,t,s,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn35801(m,s)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[15]))=S
T= *_i32(a,uint32(c))
if 0<T{goto j
}
u=d-24
Fn13803(m,u)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(u))=b
W=int32(*_u8(a,uint32(b)+4))
if W&64!=0{goto k
}
X= *_i32(a,uint32(b))
*_i32(a,uint32(b))=X+1
v=262
l: *_i32(a,uint32(d-16))=v
*_i32(a,uint32(l1)+8)=3
goto b
e:i=1
Fn11502(m,i,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=h
n=g
o=g
p=0
goto g
f:D= *_i32(a,uint32(e))
b=D
goto c
h:r=0
Fn13876(m,r,8641601,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
i:Fn3104(m,f,8451610)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:Fn3104(m,f,9551355)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
k:v=6
goto l
}
func Fn3482(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,r,s,t,d,u,k,l,n,f,g,v,c,w,o,x int32
var y,z,h,A,B,C,D,p,b,E,q,F,G,H,i,I int32
var J,K,L,e int32
j=0
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
d=t-16
m.G0=d
u= *_i32(a,uint32(l3))
if 0<u{e=j
goto b
}
k= *_i32(a,uint32(l2))
if k<=0{goto e
}
if l1!=0{goto f
}
l=0
g:n=l1&7
if n!=0{goto h
}
f=0
i:if uint32(l-f)<=123{goto j
}
if l1==0{goto k
}
b=Fn34214(m,l1+f,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=0
*_i32(a,uint32(b)+120)=q
*_i64(a,uint32(b)+112)= -4294967296
*_i32(a,uint32(b))=21352072
*_i32(a,uint32(d)+12)=q
if l0==b{e=b
goto b
}
F= *_i32(a,uint32(l0)+112)
G=Fn35799(m,0,F,d+12)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+112)=G
i= *_i32(a,uint32(b)+120)
if i!=0{goto l
}
c: *_i64(a,uint32(b)+116)=4294967295
L= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(b)+116)=L
e=b
b:m.G0=d+16
return e
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l2))=132
e=j
goto b
f:l=k
goto g
h:f=8-n
goto i
j:g=Fn34278(m,124)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g!=0{goto m
}
p=7
n: *_i32(a,uint32(l3))=p
e=g
goto b
a:return 0
m:c=Fn34214(m,g,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
o=0
*_i32(a,uint32(c)+120)=o
*_i64(a,uint32(c)+112)= -4294967296
*_i32(a,uint32(c))=21352072
*_i32(a,uint32(d)+8)=o
if l0!=c{goto o
}
p:p= -126
goto n
o:x= *_i32(a,uint32(l0)+112)
y=Fn35799(m,0,x,d+8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+112)=y
h= *_i32(a,uint32(c)+120)
if h!=0{goto q
}
r: *_i64(a,uint32(c)+116)=4294967295
D= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(c)+116)=D
goto p
q:A= *_i32(a,uint32(h))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto r
k:e=0
goto b
l:I= *_i32(a,uint32(i))
J= *_i32(a,uint32(I)+4)
m.T0[J].(func(*base.Module,int32))(m,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
goto c
}
func Fn3931(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var h,i,j int64
var k,l,n,o,p,q,b,r,s,t,c,u,v,w,d,x int32
var y,z,e,A,B,C,f,D,E,F,g,G,H,I,J,K int32
var L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
_,_,_,_,_,_=K,O,R,U,X,aa
if l0==0{goto c
}
*_i32(a,uint32(l0)+80)=21377928
*_i32(a,uint32(l0)+76)=l4
*_i32(a,uint32(l0)+72)=l3
*_i32(a,uint32(l0)+68)=l2
*_i32(a,uint32(l0)+56)=l5
*_i32(a,uint32(l0)+44)=9
*_i32(a,uint32(l0)+12)=l6
*_i32(a,uint32(l0)+4)=3
if l1!=0{goto d
}
*_i32(a,uint32(l0)+116)=0
b=Fn3747(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+84)=b
s=Fn3776(m,b,32768)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto b
}
c=Fn3747(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+88)=c
v=Fn3776(m,c,49152)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto b
}
d=Fn3767(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+92)=d
y=Fn3768(m,d,128)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto b
}
e=Fn3767(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+104)=e
B=Fn3768(m,e,128)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto b
}
f=Fn3767(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+100)=f
E=Fn3768(m,f,128)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto b
}
g=Fn3767(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0)+96)=g
H=Fn3768(m,g,128)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto b
}
*_i32(a,uint32(l0)+16)=l0
return 0
c:return 3
d:h= *_i64(a,uint32(l1)+96)
*_i64(a,uint32(l0)+96)=h
i= *_i64(a,uint32(l1)+108)
*_i64(a,uint32(l0)+108)=i
j= *_i64(a,uint32(l1)+84)
*_i64(a,uint32(l0)+84)=j
k= *_i32(a,uint32(l1)+92)
*_i32(a,uint32(l0)+92)=k
l= *_i32(a,uint32(l1)+104)
*_i32(a,uint32(l0)+104)=l
n=int32(*_u8(a,uint32(l1)+122))
*_u8(a,uint32(l0)+122)=uint8(n)
o= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+52)=o
*_i32(a,uint32(l0)+16)=l1
p= *_i32(a,uint32(l1)+116)
q=257
*_u16(a,uint32(l0)+120)=uint16(q)
*_i32(a,uint32(l0)+116)=p
return 0
a:return 0
b:J= *_i32(a,uint32(l0)+84)
K=Fn3778(m,J,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+88)
O=Fn3778(m,N,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+92)
R=Fn3770(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0)+104)
U=Fn3770(m,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+96)
X=Fn3770(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0)+100)
aa=Fn3770(m,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return 1
}
func Fn4405(m*base.Module,l0 int32,l1 int32){a:=m.M
var al,h,B,C,D,am,l,E,F,G,an,H,i,b,c,ao int32
var I,J,K,L,N,ap,aq,O,e,f,ar,P,as,Q,R,n int32
var d,o,g,S,p,T,U,j,k,V,W,at,X,au,av,Y int32
var aw,ax,Z,ay,az,aa,aA,aB,ab,aC,aD,aE,aF,ac,ad,ae int32
var af,aG,aH,q,r,s,t,aI,aJ,ag,u,v,w,ah,x,y int32
var aK,aL,ai,aj,z,A,aM,ak,aN int32
al=m.G0
h=al-16
m.G0=h
B= *_i32(a,uint32(l0)+28)
if 2<=uint32(B){goto k
}
if B==0{goto d
}
l=l0+48
E=int32(*_u8(a,uint32(l0)+56))
if E!=6{goto l
}
H= *_i32(a,uint32(l))
if H==0{goto d
}
i=H
m:b= *_i32(a,uint32(i)+16)
c=i+20
ao=Fn37997(m,c)
a=m.M
if b==ao{goto n
}
I=1
o:J=9
K=17
L=l
N=I
p:Fn11503(m,J,N,0,K,L)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
e:m.G0=h+16
return
n:if b!=4{goto g
}
Q=8547355
R=int32(*_u8(a,uint32(c)))
if R==0{goto q
}
n=i+21
d=Q
o=3
g=R
r:S=int32(*_u8(a,uint32(d)))
if g!=S{j=d
k=g
goto f
}
if S==0{j=d
k=g
goto f
}
if o==0{j=d
k=g
goto f
}
p=1
T=d+p
U=int32(*_u8(a,uint32(n)))
if U!=0{n=n+p
d=T
o=o-p
g=U
goto r
}
j=T
k=0
f:V=j
W=k
s:at=int32(*_u8(a,uint32(V)))
if W-at!=0{goto g
}
ak=23254548
t: *(*int32)(unsafe.Add(a,_consts[16]))=ak
aN=1
*(*uint8)(unsafe.Add(a,_consts[17]))=uint8(aN)
*_i32(a,uint32(l1)+8)=3
goto e
d:aq= *(*int32)(unsafe.Add(a,_consts[16]))
O= *_i32(a,uint32(aq)+4)
e=Fn37997(m,O)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
P=f+20
if e!=0{goto u
}
v: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
as=0
*_u8(a,uint32(e+P))=uint8(as)
goto e
k:C=1
D=0
Fn11502(m,D,C)
a=m.M
am=m.ExcPending
if am==0{J=C
K=D
L=0
N=0
goto p
}
a:return
l:F=1
if E==F{goto d
}
G=Fn11520(m,l,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if G!=0{i=G
goto m
}
I=F
goto o
u:base.MemoryCopy(m,P,O,e)
goto v
g:X=b-2
if 21<uint32(X){goto b
}
switch X{case 0:ab=b
goto w
case 1,2:aa=b
goto x
case 3:Z=b
goto y
case 4:Y=b
goto z
default:}
au=int32(*_u8(a,uint32(c)+6))
av=int32(*_u8(a,uint32(au)+uint32(_consts[18])))
Y=b+av
z:aw=int32(*_u8(a,uint32(c)+5))
ax=int32(*_u8(a,uint32(aw)+uint32(_consts[18])))
Z=Y+ax
y:ay=int32(*_u8(a,uint32(c)+4))
az=int32(*_u8(a,uint32(ay)+uint32(_consts[18])))
aa=Z+az
x:aA=int32(*_u8(a,uint32(c)+2))
aB=int32(*_u8(a,uint32(aA)+uint32(_consts[18])))
ab=aa+aB
w:aC=int32(*_u8(a,uint32(c+b-1)))
aD=int32(*_u8(a,uint32(aC)+uint32(_consts[18])))
aE=int32(*_u8(a,uint32(c)))
aF=int32(*_u8(a,uint32(aE)+uint32(_consts[18])))
ac=aD+(ab+aF)
if 108<uint32(ac){goto b
}
ad=int32(*_i8(a,uint32(ac)+uint32(_consts[19])))
if ad<0{goto b
}
ae= *_i32(a,uint32(ad<<2)+uint32(_consts[20]))
af= *_i32(a,uint32(ae)+4)
aG=Fn37997(m,af)
a=m.M
if aG!=b{goto b
}
aH=Fn37998(m,af,c,b)
a=m.M
if aH==0{z=ae
goto h
}
b:q= *(*int32)(unsafe.Add(a,_consts[20]))
if q!=0{goto A
}
B:z=0
h:A=z
C:if A!=0{ak=A
goto t
}
*_i32(a,uint32(h))=c
Fn11511(m,1,8760058,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto e
q:V=Q
W=0
goto s
A:r=q
s=27819700
D:t= *_i32(a,uint32(r)+8)
if t==0{goto i
}
aI=Fn37997(m,t)
a=m.M
if aI!=b{goto i
}
aJ=Fn37998(m,t,c,b)
a=m.M
if aJ==0{z=r
goto h
}
i:ag= *_i32(a,uint32(s))
if ag!=0{r=ag
s=s+4
goto D
}
u=27819696
v=q
E:w= *_i32(a,uint32(v)+12)
if w==0{goto c
}
ah= *_i32(a,uint32(w))
if ah==0{goto c
}
x=ah
y=w+4
F:aK=Fn37997(m,x)
a=m.M
if aK!=b{goto j
}
aL=Fn37998(m,c,x,b)
a=m.M
if aL!=0{goto j
}
A=v
goto C
c:aj= *_i32(a,uint32(u)+4)
if aj!=0{u=u+4
v=aj
goto E
}
goto B
j:ai= *_i32(a,uint32(y))
if ai!=0{x=ai
y=y+4
goto F
}
goto c
goto c
}
func Fn4593(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,g,v,w,h,x,n,e,o,p,q,r,i,y,s,z int32
var A,B,b,j,f,C,c,d,k,D,E,t,l int32
u=base.B2i32(l3!=0)
g= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l1))
w=g+v
h=w-1
if v<2{goto e
}
if l3==0{goto f
}
x=l2+l3<<2
n=l2
e=g
g:o=e+1
p=int32(*_u8(a,uint32(e)))
q=base.I32_extend8_s(p)
if 0<=q{goto h
}
if 88<uint32((q+95)&255){goto i
}
r=e+2
i=int32(*_u8(a,uint32(e)+1))
if uint32((i+-64)&255)<63{goto c
}
if uint32((i+95)&255)<=93{goto c
}
b=r
j= -1
a: *_i32(a,uint32(n))=j
f=n+4
C=base.B2i32(uint32(f)<uint32(x))
if uint32(h)<=uint32(b){c=f
d=b
k=C
goto b
}
if uint32(f)<uint32(x){n=f
e=b
goto g
}
c=f
d=b
k=C
b:if d!=h{goto j
}
if k==0{goto k
}
D=int32(*_i8(a,uint32(h)))
if D<0{goto l
}
E=D&255
m: *_i32(a,uint32(c))=E
t=c+4
l=w
d: *_i32(a,uint32(l0))=l
*_i32(a,uint32(l1))=h-l+1
return(t-l2)>>2
e:c=l2
d=g
k=u
goto b
f:c=l2
d=g
k=u
goto b
h:b=o
j=p
goto a
i:b=o
j= -1
goto a
c:if uint32(i)<127{goto n
}
y= -98
o:s=int32(*_u16(a,uint32((p*157+i+y)<<1)+uint32(_consts[21])))
if s!=0{goto p
}
z=o
q:if q== -56{goto r
}
A=r
s:if s!=0{goto t
}
B= -1
u:b=A
j=B
goto a
n:y= -64
goto o
p:z=r
goto q
r:A=z
goto s
t:B=s
goto u
j:t=c
l=d
goto d
k:t=c
l=d
goto d
l:E= -1
goto m
}
func Fn4769(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,g,s,t,u,v,w,x,j,y,z,e,c,k,l,A int32
var B,f,C,D,b,E,F,n,h,G,H,I,o,J,p,K int32
var d,q,L,N,O,P,Q,R,r int32
i=0
*_i32(a,uint32(l0))=i
g= *_i32(a,uint32(l1)+24)
if g!=0{goto d
}
e:return
d:s=Fn11470(m,g,4)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+4)=s
u=Fn11470(m,g,4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+8)=u
w=Fn11470(m,g,4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+12)=w
j= *_i32(a,uint32(l1)+20)
if j!=0{goto f
}
g:L= *_i32(a,uint32(l0)+4)
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+8)
Fn11415(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+12)
Fn11415(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
r=0
h: *_i32(a,uint32(l0))=r
goto e
a:return
f:y= *_i32(a,uint32(l1)+8)
z= *_i32(a,uint32(l1)+16)
e=z
c=i
k=j
i:l=int32(*_u8(a,uint32(e+8)))
if l!=6{goto j
}
f= *_i32(a,uint32(e))
C=int32(*_u8(a,uint32(f)+4))
if C&64!=0{b=f
goto c
}
D= *_i32(a,uint32(f))
*_i32(a,uint32(f))=D+1
b=f
c:if l2&base.B2i32(l3!=0)!=0{goto k
}
l:n= *_i32(a,uint32(b)+16)
if uint32(n-1)<=249{goto m
}
o= *_i32(a,uint32(b)+4)
if o&64!=0{d=c
goto b
}
J= *_i32(a,uint32(b))
p=J-1
*_i32(a,uint32(b))=p
if p!=0{d=c
goto b
}
if o&128!=0{goto n
}
Fn11415(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=c
b:q=k-1
if q!=0{e=e+(32-y<<2&16)
c=d
k=q
goto i
}
if d!=0{r=d
goto h
}
goto g
j:if l==0{d=c
goto b
}
A=Fn13655(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=A
goto c
k:E= *_i32(a,uint32(b)+16)
Fn11551(m,l3,b+20,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto l
m:h=c<<2
G= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(h+G))=b+20
H= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(H+h))=n
I= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(I+h))=b
d=c+1
goto b
n:Fn38023(m,b)
a=m.M
d=c
goto b
}
func Fn4901(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var w,b,x,n,e,o,p,c,y,q,z,k,d,r,h,A int32
var f,g,B,s,C int32
var D,t,l,i,j,u,v int64
w=m.G0
b=w-32
m.G0=b
D= *_i64(a,uint32(l0)+16)
if D==0{goto b
}
n= *_i32(a,uint32(l0)+uint32(_consts[22]))
if n!=0{goto c
}
p=0
d:c=Fn11454(m,16400)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
q=0
*_i32(a,uint32(c)+8)=q
*_i64(a,uint32(c))=0
z= *_i32(a,uint32(l0)+uint32(_consts[23]))
if z==q{goto e
}
*_i32(a,uint32(p)+8)=c
f: *_i32(a,uint32(l0)+uint32(_consts[22]))=c
k=c
l=0
g: *_i64(a,uint32(k))=l+1
d=k+base.I32_wrap_i64(l)<<4+16
h: *_i32(a,uint32(l2))=d
if 0<=l1{goto i
}
i=0
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b))=i
j=l1
r=b+31
j:h=r-1
u=10
v=base.I64_div_u_s(j,u)
A=base.I32_wrap_i64(j-v*u)|48
*_u8(a,uint32(h))=uint8(A)
if 9<uint64(j){j=v
r=h
goto j
}
f=Fn37997(m,h)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
s=g+20
if f!=0{goto k
}
l:C=0
*_u8(a,uint32(f+s))=uint8(C)
*_i32(a,uint32(d)+8)=262
*_i32(a,uint32(d))=g
m:m.G0=b+32
return 0
b:x= *_i32(a,uint32(l0))
d=x
goto h
c:e=n
n:t= *_i64(a,uint32(e))
if t!=1024{k=e
l=t
goto g
}
o= *_i32(a,uint32(e)+8)
if o!=0{e=o
goto n
}
p=e
goto d
a:return 0
e: *_i32(a,uint32(l0)+uint32(_consts[23]))=c
goto f
i: *_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=l1
goto m
k:base.MemoryCopy(m,s,h,f)
goto l
}
func Fn5010(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,c,b,p,q,r,g,s,t,u,e,f,v,w,x int32
var y,z,A,B,d,h,C,D,E,F,G,H,I,i,J,K int32
var L,N,j,O,P,Q,R,k,S,T,U,V,l,W,X,Y int32
var Z,aa,ab,ac,ad int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
c=m.G0
b=c+ -64
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(b)+36)=r
*_i32(a,uint32(b)+32)=c+ -4
*_i32(a,uint32(b)+40)=c+ -8
*_i32(a,uint32(b)+44)=c+ -12
if q==8{goto e
}
g=0
f:s=Fn11539(m,p,g,8603560,c+-32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(u))
f= *_i32(a,uint32(e-8))
if f==0{goto g
}
y= *_i32(a,uint32(f)+8)
if y==0{goto h
}
d= *_i32(a,uint32(f))
h= *_i32(a,uint32(d))
C= *_i32(a,uint32(b)+56)
D= *_i32(a,uint32(b)+52)
E= *_i32(a,uint32(h)+4)
F= *_i32(a,uint32(E))
G=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,h,C,D)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto i
}
ab= *_i32(a,uint32(b)+60)
ac= *_i32(a,uint32(ab))
ad= *_i32(a,uint32(ac-8))
*_i32(a,uint32(ad)+8)=2
*_i32(a,uint32(l1)+8)=3
b:m.G0=b- -64
return
d:base.Wasm_trap_unreachable()
for{}
e:g=l0+16
goto f
a:return
g:v= *_i32(a,uint32(e)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9048228,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:z= *_i32(a,uint32(e)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+16)=A
Fn13876(m,0,9022407,c+-48)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
i:I=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if I&1==0{goto c
}
i= *_i32(a,uint32(d))
J= *_i32(a,uint32(i)+4)
K= *_i32(a,uint32(J)+108)
L=m.T0[K].(func(*base.Module,int32)int32)(m,i)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto c
}
j= *_i32(a,uint32(d))
O= *_i32(a,uint32(j)+4)
P= *_i32(a,uint32(O)+116)
Q=m.T0[P].(func(*base.Module,int32)int32)(m,j)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
k= *_i32(a,uint32(d))
S= *_i32(a,uint32(k)+4)
T= *_i32(a,uint32(S)+108)
U=m.T0[T].(func(*base.Module,int32)int32)(m,k)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l= *_i32(a,uint32(d))
W= *_i32(a,uint32(l)+4)
X= *_i32(a,uint32(W)+112)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,l)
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
func Fn5184(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,i,w,j,k,b,c,l,x,y,z,A,B,n,d,o int32
var C,D,E,F,G,p,e,q,H,I,J,K,L,r,N,f int32
var s,g,t,O,P,Q,R,S,u,T,v,U int32
h=0
i= *_i32(a,uint32(l0))
if i==h{goto f
}
w= *_i32(a,uint32(l1)+316)
j=i-w
*_i32(a,uint32(l0))=j
k=j
g:b=l3+k
c= *_i32(a,uint32(b))
if c!=0{goto h
}
i:d= *_i32(a,uint32(b)+4)
if d!=0{goto j
}
k:e= *_i32(a,uint32(b)+8)
if e!=0{goto l
}
m:N= *_i32(a,uint32(b)+24)
if N!=0{goto n
}
o:return
f:k=0
goto g
h:l= *(*int32)(unsafe.Add(a,_consts[26]))
x= *_i32(a,uint32(l)+152)
if uint32(c)<uint32(x){goto b
}
y= *_i32(a,uint32(l)+156)
if uint32(y)<=uint32(c){goto b
}
z=Fn5171(m,c,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n=z
p: *_i32(a,uint32(b))=n
goto i
b:B= *_i32(a,uint32(l1)+316)
n=c-B
goto p
a:return
j:o= *(*int32)(unsafe.Add(a,_consts[26]))
C= *_i32(a,uint32(o)+152)
if uint32(d)<uint32(C){goto c
}
D= *_i32(a,uint32(o)+156)
if uint32(D)<=uint32(d){goto c
}
E=Fn5171(m,d,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
p=E
q: *_i32(a,uint32(b)+4)=p
goto k
c:G= *_i32(a,uint32(l1)+316)
p=d-G
goto q
l:q= *(*int32)(unsafe.Add(a,_consts[26]))
H= *_i32(a,uint32(q)+152)
if uint32(e)<uint32(H){goto d
}
I= *_i32(a,uint32(q)+156)
if uint32(I)<=uint32(e){goto d
}
J=Fn5171(m,e,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
r=J
r: *_i32(a,uint32(b)+8)=r
goto m
d:L= *_i32(a,uint32(l1)+316)
r=e-L
goto r
n:f=b+32
s=h
s:g= *_i32(a,uint32(f))
if g!=0{goto t
}
u:Fn5182(m,f+8,l1,l2,l3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
v=s+1
U= *_i32(a,uint32(b)+24)
if uint32(v)<uint32(U){f=f+24
s=v
goto s
}
goto o
t:t= *(*int32)(unsafe.Add(a,_consts[26]))
O= *_i32(a,uint32(t)+152)
if uint32(g)<uint32(O){goto e
}
P= *_i32(a,uint32(t)+156)
if uint32(P)<=uint32(g){goto e
}
Q=Fn5171(m,g,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
u=Q
v: *_i32(a,uint32(f))=u
goto u
e:S= *_i32(a,uint32(l1)+316)
u=g-S
goto v
}
func Fn5249(m*base.Module)int32{a:=m.M
var e,b,d,u,v,g,w,x,y,z,f,c,A,B,C,D int32
var E,h,i,j,k,l,F,G,H,I,J,n,K,L,o,p int32
var q,r,s,N,O,P,Q,R,S int32
var t int64
e=m.G0
b=e+ -64
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[27]))
if d!=0{goto e
}
f:Fn5203(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if y!=1{goto b
}
z=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if z&1==0{goto b
}
f=m.G0
c=f+ -64
m.G0=c
A=int32(*(*uint8)(unsafe.Add(a,_consts[30])))
if A==1{goto g
}
h:m.G0=c- -64
n= *(*int32)(unsafe.Add(a,_consts[31]))
if n== -1{goto c
}
t=0
*_i64(a,uint32(b)+40)=t
*_i32(a,uint32(b)+32)=2
*_i64(a,uint32(b)+48)=t
*_i32(a,uint32(b)+16)=e+ -32
K=Fn14043(m,n,8,e+-48)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!= -1{goto c
}
o= *(*int32)(unsafe.Add(a,_consts[32]))
p= *(*int32)(unsafe.Add(a,_consts[33]))
if p==0{goto i
}
r=p
j:if uint32(o)<=76{goto k
}
s=0
l:N=int32(*_u16(a,uint32(s<<1)+uint32(_consts[34])))
O= *_i32(a,uint32(r)+20)
P=Fn37851(m,N+26781896,O)
a=m.M
*_i32(a,uint32(b))=P
Q= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(b)+4)=Q
Fn5134(m,4,9536913,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c:S=0
*(*uint8)(unsafe.Add(a,_consts[35]))=uint8(S)
b:m.G0=b- -64
return 0
e:u=int32(*_u8(a,uint32(d)+4))
if u&64!=0{goto d
}
v= *_i32(a,uint32(d))
g=v-1
*_i32(a,uint32(d))=g
if g!=0{goto d
}
Fn11415(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[27]))=0
goto f
a:return 0
m:h= *(*int32)(unsafe.Add(a,_consts[32]))
i= *(*int32)(unsafe.Add(a,_consts[33]))
if i==0{goto n
}
k=i
o:if uint32(h)<=76{goto p
}
l=0
q:F=int32(*_u16(a,uint32(l<<1)+uint32(_consts[34])))
G= *_i32(a,uint32(k)+20)
H=Fn37851(m,F+26781896,G)
a=m.M
*_i32(a,uint32(c))=H
I= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(c)+4)=I
Fn5136(m,1,9536836,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:B=0
*(*uint8)(unsafe.Add(a,_consts[30]))=uint8(B)
*_i64(a,uint32(c)+48)=1
*_i64(a,uint32(c)+40)=0
*_i32(a,uint32(c)+32)=2
*_i32(a,uint32(c)+16)=f+ -32
C= *(*int32)(unsafe.Add(a,_consts[31]))
D=Fn14043(m,C,8,f+-48)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto m
}
goto h
n:j=28255024
*(*int32)(unsafe.Add(a,_consts[33]))=j
k=j
goto o
p:l=h
goto q
i:q=28255024
*(*int32)(unsafe.Add(a,_consts[33]))=q
r=q
goto j
k:s=o
goto l
}
func Fn5328(m*base.Module,l0 int32,l1 int32){a:=m.M
var av,aw,d,ax,ay,az,o,p,P,w,aA,x,Q,y,z,aB int32
var R,aC,S,l,b,aD,T,U,V,A,e,B,f,C,aE,aF int32
var D,W,X,Y,q,r,aG,aH,aI,Z,aa,E,g,F,h,G int32
var aJ,aK,H,ab,ac,ad,s,t,aL,aM,aN,aO,ae,aP,af,aQ int32
var ag,c,ah,ai,aR,aS,I,aj,aT,aU,ak,al,aV,aW,n,am int32
var an,ao,J,i,K,j,L,aX,aY,N,ap,aq,ar,u,v,aZ int32
var a0,a1,a2,a3,a4,a5,a6,a7,O,as,a8,a9,at,k,ba,au int32
var bb,bc,bd,be int32
var bf int64
av=0
aw=m.G0
d=aw-16
m.G0=d
*_u8(a,uint32(d)+15)=uint8(av)
ax= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d))=d+15
ay=Fn11538(m,ax,9136266,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto b
}
o=9317794
p=0
Fn37763(m)
a=m.M
P=Fn37989(m,o,61)
a=m.M
if o==P{goto l
}
w=P-o
aA=int32(*_u8(a,uint32(w)+uint32(_consts[36])))
if aA!=0{l=p
goto d
}
x= *(*int32)(unsafe.Add(a,_consts[37]))
if x==0{l=p
goto d
}
Q= *_i32(a,uint32(x))
if Q==0{l=p
goto d
}
y=Q
z=x+4
m:aB=Fn38000(m,o,y,w)
a=m.M
if aB==0{goto n
}
o:S= *_i32(a,uint32(z))
if S!=0{y=S
z=z+4
goto m
}
l=p
d:b=l
p:if b!=0{goto q
}
aO= *(*int32)(unsafe.Add(a,_consts[38]))
ae=Fn13251(m,aO,9066081,12)
a=m.M
if ae==0{goto r
}
aP= *_i32(a,uint32(ae))
af= *_i32(a,uint32(20+aP))
aQ= *(*int32)(unsafe.Add(a,_consts[4]))
if af!=0{goto s
}
ag=aQ
t:c=ag
u:if c==0{goto v
}
ah= *_i32(a,uint32(c)+16)
if ah==4{goto w
}
I=ah
x:if I==3{goto y
}
ak=I
z:if ak!=2{goto i
}
al=2
aV=Fn13678(m,c+20,al,8746113,al)
a=m.M
if aV!=0{goto i
}
n=1
e:if n!=0{goto c
}
b:m.G0=d+16
return
a:return
c:a2=int32(*_u8(a,uint32(d)+15))
if a2!=1{goto j
}
a3= *(*int32)(unsafe.Add(a,_consts[39]))
if a3!=0{goto A
}
B:a5= *(*int32)(unsafe.Add(a,_consts[40]))
if a5==0{goto j
}
Fn13316(m,27990776)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
j:a7= *(*int32)(unsafe.Add(a,_consts[41]))
O=a7
C:as= *_i32(a,uint32(O)+8)
Fn11415(m,O)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if as!=0{O=as
goto C
}
bf=Fn13411(m,8401976,19)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
at=base.I32_wrap_i64(bf)
k=Fn11462(m,at)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
au=0
*_i32(a,uint32(k)+8)=au
*(*int32)(unsafe.Add(a,_consts[41]))=k
*(*int64)(unsafe.Add(a,_consts[42]))=0
*_i32(a,uint32(k)+4)=k+at
*_i32(a,uint32(k))=k+16
*(*int32)(unsafe.Add(a,_consts[43]))=au
bb= *(*int32)(unsafe.Add(a,_consts[44]))
if bb!=0{goto D
}
k:bd= *(*int32)(unsafe.Add(a,_consts[45]))
if bd==0{goto b
}
Fn13316(m,27990832)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
E:am=8746113
an=int32(*_u8(a,uint32(b)))
if an!=0{goto F
}
ar=am
G:u=ar
v=0
f:aZ=Fn37838(m,v)
a=m.M
a0=int32(*_u8(a,uint32(u)))
a1=Fn37838(m,a0)
a=m.M
if aZ-a1!=0{goto b
}
goto c
l:b=0
goto p
H:l=R+1
goto d
n:R=y+w
aC=int32(*_u8(a,uint32(R)))
if aC==61{goto H
}
goto o
q:aD=Fn37997(m,b)
a=m.M
switch aD-1{case 0:goto I
case 1:goto E
case 2:default:goto b
}
U=8866974
V=int32(*_u8(a,uint32(b)))
if V!=0{goto J
}
Y=U
K:q=Y
r=0
g:aG=Fn37838(m,r)
a=m.M
aH=int32(*_u8(a,uint32(q)))
aI=Fn37838(m,aH)
a=m.M
if aG-aI==0{goto b
}
Z=8578816
aa=int32(*_u8(a,uint32(b)))
if aa!=0{goto L
}
ad=Z
M:s=ad
t=0
h:aL=Fn37838(m,t)
a=m.M
aM=int32(*_u8(a,uint32(s)))
aN=Fn37838(m,aM)
a=m.M
if aL-aN==0{goto c
}
goto b
I:T=int32(*_u8(a,uint32(b)))
if T==49{goto c
}
if T==121{goto c
}
goto b
J:A=b+1
e=U
B=2
f=V
N:C=int32(*_u8(a,uint32(e)))
if C==0{q=e
r=f
goto g
}
if B==0{q=e
r=f
goto g
}
if f!=C{goto O
}
P:D=1
W=e+D
X=int32(*_u8(a,uint32(A)))
if X!=0{A=A+D
e=W
B=B-D
f=X
goto N
}
Y=W
goto K
O:aE=Fn37838(m,f)
a=m.M
aF=Fn37838(m,C)
a=m.M
if aE!=aF{q=e
r=f
goto g
}
goto P
L:E=b+1
g=Z
F=2
h=aa
Q:G=int32(*_u8(a,uint32(g)))
if G==0{s=g
t=h
goto h
}
if F==0{s=g
t=h
goto h
}
if h!=G{goto R
}
S:H=1
ab=g+H
ac=int32(*_u8(a,uint32(E)))
if ac!=0{E=E+H
g=ab
F=F-H
h=ac
goto Q
}
ad=ab
goto M
R:aJ=Fn37838(m,h)
a=m.M
aK=Fn37838(m,G)
a=m.M
if aJ!=aK{s=g
t=h
goto h
}
goto S
r:c=0
goto u
s:ag=af
goto t
v:n=0
goto e
w:ai=4
aR=Fn13678(m,c+20,ai,8879606,ai)
a=m.M
if aR!=0{aS= *_i32(a,uint32(c)+16)
I=aS
goto x
}
n=1
goto e
i:aW=Fn37968(m,c+20)
a=m.M
n=base.B2i32(aW!=0)
goto e
y:aj=3
aT=Fn13678(m,c+20,aj,8578816,aj)
a=m.M
if aT!=0{aU= *_i32(a,uint32(c)+16)
ak=aU
goto z
}
n=1
goto e
F:ao=1
J=b+ao
i=am
K=ao
j=an
T:L=int32(*_u8(a,uint32(i)))
if L==0{u=i
v=j
goto f
}
if K==0{u=i
v=j
goto f
}
if j!=L{goto U
}
V:N=1
ap=i+N
aq=int32(*_u8(a,uint32(J)))
if aq!=0{J=J+N
i=ap
K=K-N
j=aq
goto T
}
ar=ap
goto G
U:aX=Fn37838(m,j)
a=m.M
aY=Fn37838(m,L)
a=m.M
if aX!=aY{u=i
v=j
goto f
}
goto V
A:Fn13316(m,27990608)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto B
D:Fn13316(m,27990552)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto k
goto k
}
func Fn5342(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,b,c,k,l,n,g,o,p,e,f,q,r,s,t,d int32
var u,v,h,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,i,P int32
_=w
j=m.G0
b=j-80
m.G0=b
if l1!=0{goto d
}
c=l0+32
e:k=int32(*_u16(a,uint32(l2)+4))
*_u16(a,uint32(c)+4)=uint16(k)
l= *_i32(a,uint32(l2))
*_i32(a,uint32(c))=l
n=int32(*_u8(a,uint32(l0)+18))
if n==0{goto b
}
g=Fn13251(m,27991664,c,5)
a=m.M
if g==0{goto f
}
o= *_i32(a,uint32(g))
p= *_i32(a,uint32(o)+8)
e=p
g:if e!=0{goto h
}
f=9357752
i:if l3!=0{goto j
}
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=c
s=Fn13852(m,0,8631513,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=s
k:u=int32(*_u8(a,uint32(l0)+18))
if u!=2{goto l
}
h= *(*int32)(unsafe.Add(a,_consts[46]))
w=Fn11547(m,b- -64,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[47]))
z= *_i32(a,uint32(b)+64)
Fn11636(m,y,z,8965495,7,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[47]))
C= *_i32(a,uint32(b)+64)
Fn11637(m,B,C,8984818,4,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn13254(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=E
Fn11571(m,b+48,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn11565(m,b+48,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+64)
Fn11631(m,h,I,8705545,9,b+48)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn13803(m,b+48)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn11994(m,b- -64)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c:N=int32(*_u8(a,uint32(d)+4))
if N&64!=0{goto b
}
O= *_i32(a,uint32(d))
i=O-1
*_i32(a,uint32(d))=i
if i!=0{goto b
}
Fn11415(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:m.G0=b+80
return
d:c=l1+8
goto e
f:e=0
goto g
h:f=e
goto i
j: *_i32(a,uint32(b)+40)=l3
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+32)=c
q=Fn13852(m,0,8623243,b+32)
a=m.M
r=m.ExcPending
if r==0{d=q
goto k
}
a:return
l: *_i32(a,uint32(b))=d+20
Fn10898(m,0,2,8635152,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
goto c
}
func Fn5373(m*base.Module,l0 int32)int32{a:=m.M
var s,I,J,K,L,N,O,P,d,h,Q,R,t,S,u,v int32
var w,T,i,U,b,V,W,X,x,Y,y,Z,aa,ab,z,ac int32
var A,ad,j,ae,c,k,af,B,l,C,e,f,D,ag,ah,E int32
var n,F,o,g,ai,p,aj int32
var q,G,ak,al,r,am,H,an int64
_=ak
s=0
I=m.G0
J=m.G4
if I-J<65536{goto i
}
K=m.G0
m.G0=K-32
L= *_i32(a,uint32(l0)+32)
N=Fn11470(m,L,24)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
*_i32(a,uint32(l0)+28)=N
P= *_i32(a,uint32(l0)+32)
if P<=0{p=1
goto d
}
d=s
h=s
q=0
j:Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+12)
t=m.T0[R].(func(*base.Module,int32,int32)int32)(m,l0,h)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
u=0
v=base.B2i32(t!=u)
if t==u{p=v
goto d
}
w= *_i32(a,uint32(l0)+64)
T=int32(*_u8(a,uint32(w)+20))
i=int32(*_u8(a,uint32(w)+21))
if T==i{goto a
}
if i==0{goto a
}
U= *_i32(a,uint32(l0)+28)
b= *_i32(a,uint32(U+d))
if i==2{goto k
}
Z=Fn13713(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(ab+d))=Z
z= *_i32(a,uint32(b)+4)
if z&64!=0{goto a
}
ac= *_i32(a,uint32(b))
A=ac-1
*_i32(a,uint32(b))=A
if A!=0{goto a
}
if z&128==0{goto e
}
Fn38023(m,b)
a=m.M
a:j= *_i32(a,uint32(l0)+24)
if j==0{goto f
}
ae= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(ae+d))
G= *_i64(a,uint32(c)+8)
if G==0{goto l
}
r=G
m:k= *_i32(a,uint32(j)+16)
af= *_i32(a,uint32(j)+12)
B= *_i32(a,uint32(k+(af|base.I32_wrap_i64(r))<<2))
if B== -1{goto n
}
l=B+k
C= *_i32(a,uint32(l)+24)
if C==c{o=l
goto g
}
e=l
f=C
o:am= *_i64(a,uint32(e)+16)
if am!=r{goto c
}
if f==0{goto c
}
D= *_i32(a,uint32(f)+16)
ag= *_i32(a,uint32(c)+16)
if D!=ag{goto c
}
ah=Fn37983(m,f+20,c+20,D)
a=m.M
if ah==0{o=e
goto g
}
c:E= *_i32(a,uint32(e)+12)
if E== -1{goto p
}
n=E+k
F= *_i32(a,uint32(n)+24)
if F!=c{e=n
f=F
goto o
}
o=n
g:g=o
h:if g==0{goto f
}
ai= *_i32(a,uint32(g))
*_i64(a,uint32(ai)+32)=q
f:H=q+1
an=int64(*_i32(a,uint32(l0)+32))
if H<an{d=d+24
h=h+1
q=H
goto j
}
p=v
d:aj=m.G0
m.G0=aj+32
return p
i:base.Wasm_trap_unreachable()
for{}
b:return 0
e:Fn11415(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
goto a
k:V=Fn13712(m,b,0)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(X+d))=V
x= *_i32(a,uint32(b)+4)
if x&64!=0{goto a
}
Y= *_i32(a,uint32(b))
y=Y-1
*_i32(a,uint32(b))=y
if y!=0{goto a
}
if x&128==0{goto e
}
Fn38023(m,b)
a=m.M
goto a
l:ak=Fn13772(m,c)
a=m.M
al= *_i64(a,uint32(c)+8)
r=al
goto m
n:g=0
goto h
p:g=0
goto h
}
func Fn5829(m*base.Module,l0 int32){a:=m.M
var n,d,g,o,p,h,q,r,b,i,s,j,t,u,v,w int32
var e,x,y,z,k,A,c,B,C,D,l,E,f,F,G int32
var H int64
_,_=o,q
n=m.G0
d=n-16
m.G0=d
g= *_i32(a,uint32(l0)+84)
if g!=0{goto e
}
f:h= *_i32(a,uint32(l0)+80)
if h!=0{goto g
}
h:b= *_i32(a,uint32(l0)+40)
if b!=0{goto i
}
j:u=int32(*_u8(a,uint32(l0)+32))
if u!=0{goto k
}
l:e= *_i32(a,uint32(l0)+48)
x=int32(*_u8(a,uint32(e)+4))
if x&64!=0{goto b
}
y=int32(*_u16(a,uint32(l0)+122))
z= *_i32(a,uint32(e))
k=z-1
*_i32(a,uint32(e))=k
if k!=0{goto b
}
if y&256!=0{goto m
}
Fn11415(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:c= *_i32(a,uint32(l0)+108)
if c!=0{goto n
}
o:f= *_i32(a,uint32(l0)+100)
if f!=0{goto p
}
q:m.G0=d+16
return
e:o=Fn11207(m,g,3)
a=m.M
p=m.ExcPending
if p==0{*_i32(a,uint32(l0)+84)=0
goto f
}
a:return
g:q=Fn11207(m,h,3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+80)=0
goto h
i:i= *_i32(a,uint32(b)+4)
if i&64!=0{goto c
}
s= *_i32(a,uint32(b))
j=s-1
*_i32(a,uint32(b))=j
if j!=0{goto c
}
if i&128!=0{goto r
}
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c: *_i32(a,uint32(l0)+40)=0
goto j
r:Fn38023(m,b)
a=m.M
goto c
k:v= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=0
*_i32(a,uint32(d)+8)=v
H= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(d))=H
Fn13803(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto l
m:Fn38023(m,e)
a=m.M
goto b
n:B=int32(*_u8(a,uint32(c)+4))
if B&64!=0{goto d
}
C=int32(*_u16(a,uint32(l0)+122))
D= *_i32(a,uint32(c))
l=D-1
*_i32(a,uint32(c))=l
if l!=0{goto d
}
if C&256!=0{goto s
}
Fn11415(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d: *_i32(a,uint32(l0)+108)=0
goto o
s:Fn38023(m,c)
a=m.M
goto d
p:F=int32(*_u8(a,uint32(l0)+123))
if F&1!=0{goto t
}
Fn11415(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
u: *_i32(a,uint32(l0)+100)=0
goto q
t:Fn38023(m,f)
a=m.M
goto u
}
func Fn6244(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var U,b,V,W,f,w,X,l,x,Y,Z,aa,ab,ac,ad,ae int32
var af,n,g,ag,ah,h,ai,y,z,o,c,p,d,A,q,B int32
var C,i,j,D,E,aj,ak,al,am,an,ao,ap,aq,ar,k,e int32
var r,F,G,H,as,I,J,K,L,s,N,at,O,au,av,t int32
var P,aw,Q int32
var R,S,T,u,v int64
_,_=aa,aq
U=m.G0
b=U-288
m.G0=b
V= *_i32(a,uint32(l2)+156)
if V!=0{goto g
}
h:Q=0
i:m.G0=b+288
return Q
b:Q= -1
goto i
g:W=int32(*_u8(a,uint32(l2)+200))
f=0
j:w=f*12
X= *_i32(a,uint32(l2)+152)
l=w+X
x= *_i32(a,uint32(l))
if x!=0{goto k
}
ac=Fn6487(m,l2,b+16,254,b+284)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<0{goto b
}
ae=int32(*_u16(a,uint32(b)+16))
af=int32(*_u8(a,uint32(b)+18))
if ae^20267|(af^75)!=0{goto b
}
n=w+12
g=f+1
l:ag= *_i32(a,uint32(l2)+152)
ah= *_i32(a,uint32(ag+n))
if ah!=0{goto m
}
al=Fn6487(m,l2,b+16,254,b+284)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al<0{goto b
}
an=Fn13254(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=an
ap= *_i32(a,uint32(l3))
aq=Fn13301(m,ap,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
R=0
k=b+16|1
d:e=k+1
r=int32(*_i8(a,uint32(k)))
F=r&255
if F==32{k=e
goto d
}
if 4294967290<uint32(r-14){k=e
goto d
}
G=1
switch F-43{case 0:H=G
goto e
default:case 2:goto n
}
I=e-1
J=r
K=G
o:L=J-48
if uint32(L)<=9{goto p
}
u=R
q:if K!=0{goto r
}
v=u
s:if base.I32_wrap_i64(v)<=0{t=g
goto f
}
au=Fn6554(m,l2,v&2147483647,0,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto b
}
t=g
f:P=t+1
aw= *_i32(a,uint32(l2)+156)
if uint32(P)<uint32(aw){f=P
goto j
}
goto h
k:Y=int32(*_u8(a,uint32(l)+4))
*_u8(a,uint32(l2)+200)=uint8(Y)
Z= *_i32(a,uint32(l)+8)
aa=m.T0[x].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,Z)
a=m.M
ab=m.ExcPending
if ab==0{*_u8(a,uint32(l2)+200)=uint8(W)
t=f
goto f
}
a:return 0
m:h=Fn6501(m,l2,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if h==0{goto b
}
y=9314852
z=int32(*_u8(a,uint32(h)))
if z==0{goto t
}
o=h+1
c=y
p=6
d=z
u:A=int32(*_u8(a,uint32(c)))
if d!=A{i=c
j=d
goto c
}
if A==0{i=c
j=d
goto c
}
if p==0{i=c
j=d
goto c
}
q=1
B=c+q
C=int32(*_u8(a,uint32(o)))
if C!=0{o=o+q
c=B
p=p-q
d=C
goto u
}
i=B
j=0
c:D=i
E=j
v:aj=int32(*_u8(a,uint32(D)))
Fn11415(m,h)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if E-aj==0{n=n+12
g=g+1
goto l
}
goto b
t:D=y
E=0
goto v
e:as=int32(*_i8(a,uint32(e)))
I=e
J=as
K=H
goto o
n:H=0
goto e
p:s=I+1
N=L
S=R
w:T=S*10-base.I64_extend_i32_u(N)
at=int32(*_i8(a,uint32(s)))
O=at-48
if uint32(O)<10{s=s+1
N=O
S=T
goto w
}
u=T
goto q
r:v=0-u
goto s
}
func Fn6372(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,x,b,d,k,y,e,z,A,l,n,B,f,g,C,o int32
var D,E,p,q,r,s,t,u,v,F,G,h,H,I,J,K int32
var L,N,O,P,Q,i int32
var w,R,j,S int64
c=0
x=m.G0
b=x-32
m.G0=b
*_i32(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=6379
d= *_i32(a,uint32(l0)+28)
if 3<=uint32(d){goto g
}
if d==0{h=c
goto b
}
e=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto h
}
l=1
n=Fn11520(m,e,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if n!=0{f=n
goto c
}
p=e
q=l
r=4
i:s=r
t=p
u=q
v=9
j:Fn11503(m,v,u,0,s,t)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i= -1
d:m.G0=b+32
return i
b:H=Fn37997(m,l1)
a=m.M
Fn6483(m,b+16,2,l1,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+28)
if J==2{goto k
}
Fn6484(m,b+16,9241128,2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn6484(m,b+16,9298368,3)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e:P= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l2))=P
Q= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3))=Q
i=0
goto d
f:if uint64(j)<65536{h=f
goto b
}
*_i64(a,uint32(b))=j
Fn10898(m,0,2,9011216,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i= -1
goto d
l:R= *_i64(a,uint32(b)+8)
j=R
goto f
g:k=0
Fn11502(m,k,2)
a=m.M
y=m.ExcPending
if y==0{s=k
t=c
u=c
v=1
goto j
}
a:return 0
c:if d!=2{h=f
goto b
}
g=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==4{goto m
}
o=2
D=Fn11526(m,g,b+8,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto l
}
p=g
q=o
r=0
goto i
h:A= *_i32(a,uint32(e))
f=A
goto c
m:w= *_i64(a,uint32(g))
*_i64(a,uint32(b)+8)=w
j=w
goto f
k:Fn6524(m,b+16,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
S= *_i64(a,uint32(b)+8)
Fn6521(m,b+16,S)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto e
goto e
}
func Fn6400(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,D,b,E,o,F,h,G,H,p,q,I,r,s,J,i int32
var j,k,l,K,e,t,u,L,N,v,O,w,c,x,y,f int32
var P,Q,g,z,A,R,S,T,U,B,V,W,n int32
var X,C int64
d=0
D=m.G0
b=D-16
m.G0=b
*_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b))=0
E= *_i32(a,uint32(l0)+28)
if E!=2{goto f
}
h=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==6{goto g
}
p=1
q=Fn11520(m,h,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if q!=0{r=q
goto b
}
i=h
j=4
k=p
l=9
c:Fn11503(m,l,k,0,j,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n= -1
d:m.G0=b+16
return n
h:e= *_i32(a,uint32(s))
t= *_i32(a,uint32(e)+24)
if t==0{n= -1
goto d
}
u=1
Fn6483(m,b,t<<(uint(u)%32)|u,9194606,5)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn6526(m,b,r,l1,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
v= *_i32(a,uint32(e)+20)
if v!=0{goto i
}
j:V= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=V
W= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=W
n=0
goto d
f:o=2
Fn11502(m,o,o)
a=m.M
F=m.ExcPending
if F==0{i=d
j=d
k=d
l=1
goto c
}
a:return 0
b:s=l0- -64
J=int32(*_u8(a,uint32(l0)+72))
if J==7{goto h
}
i=s
j=6
k=2
l=9
goto c
g:H= *_i32(a,uint32(h))
r=H
goto b
i:O= *_i32(a,uint32(e)+16)
w=0
c=O
x=v
y=w
f=w
k:P=int32(*_u8(a,uint32(e)+8))
if P&4!=0{goto l
}
Q= *_i32(a,uint32(c)+24)
X= *_i64(a,uint32(c)+16)
g=Q
z=f
C=X
A=c+32
m:R=int32(*_u8(a,uint32(c)+8))
if R!=0{goto n
}
o:B=x-1
if B!=0{c=A
x=B
y=g
f=z
goto k
}
goto j
l:g=y
z=f+1
C=base.I64_extend_i32_u(f)
A=c+16
goto m
n:if g!=0{goto p
}
Fn6521(m,b,C)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e:Fn6523(m,b,c,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto o
p:Fn6524(m,b,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto e
goto e
}
func Fn6667(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,z,A,l,n,B,C,o,D,E,d,g,p,q int32
var F,h,i,r,j,s,G,H,I,t,e,J,f,c,K,L int32
var u,N,k,O,v,P int32
var w int64
x=m.G0
b=x-32
m.G0=b
*_i64(a,uint32(b)+16)=1
y= *_i32(a,uint32(l0)+28)
z=int32(*_u8(a,uint32(l0)+24))
A= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(b)+4)=A
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
l=16
*_i32(a,uint32(b)+12)=b+l
if z==8{goto d
}
n=0
e:B=Fn11539(m,y,n,8784380,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B== -1{goto f
}
o= *_i32(a,uint32(b)+28)
D=int32(*_u8(a,uint32(o)+8))
if D==8{goto g
}
h: *_i32(a,uint32(l1)+8)=2
a:m.G0=b+32
return
d:n=l0+l
goto e
b:return
f: *_i32(a,uint32(l1)+8)=2
goto a
i:g= *_i32(a,uint32(b)+24)
p=0
q= *_i32(a,uint32(d))
if p<q{goto j
}
k:e=0
l:if e==0{goto m
}
w= *_i64(a,uint32(b)+16)
if uint64(w-3)<=18446744073709551613{goto n
}
*_i32(a,uint32(d)+12)=e
Fn6675(m,e,w)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
f= *_i32(a,uint32(b)+28)
c= *_i32(a,uint32(f))
K=int32(*_u8(a,uint32(f)+8))
if K!=10{goto o
}
k= *_i32(a,uint32(c)+8)
O= *_i32(a,uint32(c)+12)
v= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=v
*_i32(a,uint32(l1)+4)=O
*_i32(a,uint32(l1))=k
if v&65280==0{goto a
}
P= *_i32(a,uint32(k))
*_i32(a,uint32(k))=P+1
goto a
g:E= *_i32(a,uint32(o))
d= *_i32(a,uint32(E-8))
if d!=0{goto i
}
goto h
j:F= *_i32(a,uint32(d)+4)
h=F
i=p
r=q
p:j= *_i32(a,uint32(h))
if j!=g{goto q
}
r:I= *_i32(a,uint32(d)+8)
e=I-i
goto l
c:t=r-1
if t!=0{h=h+4
i=i-16
r=t
goto p
}
goto k
q:s= *_i32(a,uint32(g)+16)
G= *_i32(a,uint32(j)+16)
if s!=G{goto c
}
H=Fn37983(m,g+20,j+20,s)
a=m.M
if H!=0{goto c
}
goto r
m: *_i32(a,uint32(l1)+8)=2
goto a
n: *_i32(a,uint32(l1)+8)=2
goto a
o:L= *_i32(a,uint32(f)+4)
u= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l1)+8)=u
*_i32(a,uint32(l1)+4)=L
*_i32(a,uint32(l1))=c
if u&65280==0{goto a
}
N= *_i32(a,uint32(c))
*_i32(a,uint32(c))=N+1
goto a
}
func Fn7283(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,b,N,O,P,t,u,Q,R,v,S,T,U,w,x,V int32
var g,y,W,X,j,Y,d,Z,aa,k,z,e,l,h,ab,n int32
var o,f,A,p,B,C,D,q,ac,E,F,G,ad,c,ae,af int32
var ag,ah,H,I int32
var J,r,K,s,i,ai int64
_,_=ae,ag
L=m.G0
b=L-32
m.G0=b
N= *_i32(a,uint32(l0)+28)
if N!=0{goto g
}
P= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(P-16))
if t==0{goto h
}
T=Fn13254(m)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=T
w= *(*int32)(unsafe.Add(a,_consts[38]))
x= *_i32(a,uint32(w)+20)
if x==0{goto c
}
V= *_i32(a,uint32(w)+16)
g=V
y=x<<5
i:W=int32(*_u8(a,uint32(g+8)))
if W==0{goto e
}
X= *_i32(a,uint32(t)+84)
j= *_i32(a,uint32(g))
Y= *_i32(a,uint32(j)+32)
if X!=Y{goto e
}
d= *_i32(a,uint32(j)+20)
if d==0{k=1
goto f
}
*_i32(a,uint32(b)+8)=d
Z=int32(*_u8(a,uint32(d)+4))
if Z&64!=0{k=6
goto f
}
aa= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aa+1
k=262
f: *_i32(a,uint32(b)+16)=k
z= *_i32(a,uint32(l1))
e= *_i32(a,uint32(j))
l=int32(*_i8(a,uint32(e)+20))
if 57<l{goto d
}
h= *_i32(a,uint32(e)+16)
if l<=47{goto j
}
k:n=e+20
o=b+24
f=0
A=int32(*_u8(a,uint32(n)))
p=base.B2i32(A==45)
B=n+p
J=int64(*_i8(a,uint32(B)))
if base.B2i32(1<uint32(h))&base.B2i32(J==48)!=0{c=f
goto a
}
if 19<h-p{c=f
goto a
}
r=J-48
*_i64(a,uint32(o))=r
if A==45{goto l
}
C=1
m:if h!=C{goto n
}
i=r
o:ad=int32(*_u8(a,uint32(n)))
if ad==45{goto p
}
if i<0{c=f
goto a
}
q:c=1
a:if c==0{goto d
}
ai= *_i64(a,uint32(b)+24)
ae=Fn13303(m,z,ai,b+8)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
e:H=32
I=y-H
if I!=0{g=g+H
y=I
goto i
}
c:m.G0=b+32
return
g:Fn11501(m)
a=m.M
O=m.ExcPending
if O==0{goto c
}
b:return
h:u= *(*int32)(unsafe.Add(a,_consts[49]))
if u!=0{goto r
}
s:v=0
Fn13876(m,v,8521472,v)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto c
r:Q= *_i32(a,uint32(u)+16)
R= *(*int32)(unsafe.Add(a,_consts[50]))
if Q==R{goto c
}
goto s
d:ag=Fn13286(m,z,e,b+8)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
goto e
j:if l!=45{goto d
}
ab=int32(*_u8(a,uint32(e)+21))
if uint32((ab-58)&255)<246{goto d
}
goto k
l:C=2
goto m
n:D=p^ -1+h
K=r
q=B+1
t:ac=int32(*_u8(a,uint32(q)))
E=ac-48
if 9<uint32(E&255){c=f
goto a
}
s=K*10+base.I64_extend_i32_u(E)&255
*_i64(a,uint32(o))=s
F=1
G=D-F
if G!=0{D=G
K=s
q=q+F
goto t
}
i=s
goto o
p:if i-1<0{c=f
goto a
}
*_i64(a,uint32(o))=0-i
goto q
}
func Fn7718(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,b,i,x,y,z,A,B,C,D,E,h,j,F int32
var c,k,G,d,H,I,J,l,n,o,e,p,K,f,q,L int32
var r,N,O,g,P,Q,R,s,t int32
u= *_i32(a,uint32(l0)+28)
if u!=0{goto e
}
w= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(w-8))
if b==0{goto f
}
y=Fn13254(m)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=y
A= *_i32(a,uint32(b)+56)
switch A-1{case 0:goto g
default:case 2:goto h
}
E=int32(*_u8(a,uint32(b)+8))
if E==0{goto i
}
o= *(*int32)(unsafe.Add(a,_consts[51]))
if o==0{goto a
}
e=o
c:p= *_i32(a,uint32(e)+20)
if p==0{goto a
}
K= *_i32(a,uint32(e)+16)
f=K
q=p<<5
j:L=int32(*_u8(a,uint32(f+8)))
if L==0{goto d
}
r= *_i32(a,uint32(f))
N= *_i32(a,uint32(b)+56)
switch N-1{case 0,2:goto k
default:}
l:g= *_i32(a,uint32(r)+8)
P=int32(*_u8(a,uint32(g)+4))
if P&64==0{goto m
}
n:Fn11570(m,l1,g)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
d:s=32
t=q-s
if t!=0{f=f+s
q=t
goto j
}
a:return
e:Fn11501(m)
a=m.M
v=m.ExcPending
if v==0{return
}
b:return
f:i=0
Fn13876(m,i,8520821,i)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
return
g:D= *_i32(a,uint32(b)+12)
e=D+48
goto c
h:B= *_i32(a,uint32(b)+32)
C= *_i32(a,uint32(B)+16)
e=C+48
goto c
i:h= *_i32(a,uint32(b)+4)
if h==0{goto a
}
j= *_i32(a,uint32(h)+20)
if j==0{goto a
}
F= *_i32(a,uint32(h)+16)
c=F
k=j<<5
o:G=int32(*_u8(a,uint32(c+8)))
if G!=0{goto p
}
q:l=32
n=k-l
if n!=0{c=c+l
k=n
goto o
}
goto a
p:d= *_i32(a,uint32(c))
H=int32(*_u8(a,uint32(d)+4))
if H&64==0{goto r
}
s:Fn11570(m,l1,d)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto q
r:I= *_i32(a,uint32(d))
*_i32(a,uint32(d))=I+1
goto s
k:O=int32(*_u8(a,uint32(r)+4))
if O&1==0{goto d
}
goto l
m:Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto n
}
func Fn7771(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,F,g,G,j,p,H,q,I,J,k,d,r,s,t,K int32
var e,u,v,L,w,x,N,y,z,O,P,Q,A,b,R,B int32
var c,S,l,C,n,T,D,U,h,V,o,E,f int32
i=0
F=m.G0
g=F-16
m.G0=g
G=int32(*_u8(a,uint32(l1)+8))
if G!=7{f=i
goto b
}
j= *_i32(a,uint32(l1))
p= *_i32(a,uint32(j)+20)
if p==0{f=i
goto b
}
H= *_i32(a,uint32(j)+8)
q=l2+4
I= *(*int32)(unsafe.Add(a,_consts[52]))
J= *_i32(a,uint32(j)+16)
k=i
d=J
r=p
f:s=int32(*_u8(a,uint32(d)+8))
switch s{case 0:o=k
goto c
default:e=d
u=s
case 10:goto g
}
h:if u&255==8{goto i
}
j:w=int32(*_u8(a,uint32(e)+8))
if w==10{goto k
}
y=e
z=w
l:switch z&255-2{case 0:goto m
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
case 7:goto t
case 8,9,13,15:goto u
case 10:goto v
case 11:goto w
case 12:goto x
case 14:goto y
case 16:goto z
case 17:goto A
default:A=8793884
}
B:b=A
a: *_i32(a,uint32(g))=b
Fn11510(m,l0,8753519,g)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
f= -1
b:m.G0=g+16
return f
C:f=o
goto b
c:E=r-1
if E!=0{k=o
d=d+(32-H<<2&16)
r=E
goto f
}
goto C
g:t= *_i32(a,uint32(d))
K=int32(*_u8(a,uint32(t)+16))
e=t+8
u=K
goto h
D:B=v-32
c= *_i32(a,uint32(B))
if c<0{goto E
}
if 1023<uint32(c){h=c
goto e
}
l= *_i32(a,uint32(l2))
C=q+l<<2
if l!=0{goto F
}
G: *_i32(a,uint32(C))=c
*_i32(a,uint32(l2))=l+1
U= *_i32(a,uint32(B))
h=U
e:V= *_i32(a,uint32(l3))
if V<h{goto H
}
I:o=k+1
goto c
i:v= *_i32(a,uint32(e))
L= *_i32(a,uint32(v)+16)
if L==I{goto D
}
goto j
z:A=8787396
goto B
n:b=8879606
goto a
m:b=8905609
goto a
u:base.Wasm_trap_unreachable()
for{}
A:b=8524527
goto a
y:b=9023364
goto a
x:b=9017202
goto a
r:b=8423666
goto a
w:b=8952703
goto a
v:b=8952984
goto a
t:b=8987399
goto a
q:b=8850815
goto a
p:b=8524692
goto a
o:b=8482294
goto a
s:O= *_i32(a,uint32(y))
P= *_i32(a,uint32(O)+16)
Q= *_i32(a,uint32(P)+4)
b=Q+20
goto a
k:x= *_i32(a,uint32(e))
N=int32(*_u8(a,uint32(x)+16))
y=x+8
z=N
goto l
d:return 0
E:Fn11510(m,l0,8512339,0)
a=m.M
S=m.ExcPending
if S!=0{goto d
}
f= -1
goto b
F:n=q
J:T= *_i32(a,uint32(n))
if T==c{h=c
goto e
}
D=n+4
if uint32(D)<uint32(C){n=D
goto J
}
goto G
H: *_i32(a,uint32(l3))=h
goto I
}
func Fn7844(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,h,n,o,d,p,e,q,r,f,i,c,s,t,u int32
var v,w,x,y,z,A,B,C,D,E,F,j,g,G,H,I int32
var J,K,L,N,k int32
_,_=y,L
l=m.G0
b=l-208
m.G0=b
h=Fn13251(m,l2,8763111,8)
a=m.M
if h==0{goto c
}
o= *_i32(a,uint32(h))
d= *_i32(a,uint32(o))
if uint32(d)<=11{goto d
}
e=int32(uint32(d-12)>>2)
q=Fn13257(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=q
if e==0{goto b
}
f=l0
i=e
e:c= *_i32(a,uint32(f))
s=Fn14066(m,c,b+48)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto f
}
w= *_i32(a,uint32(b)+72)
if w&61440==49152{goto g
}
j=0
g=Fn11161(m,c,8433238,j,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u16(a,uint32(g)+80))
I=H|16
*_u16(a,uint32(g)+80)=uint16(I)
*_i32(a,uint32(b)+200)=265
J= *_i32(a,uint32(g)+104)
*_i32(a,uint32(b)+192)=J
h:K= *_i32(a,uint32(l1))
L=Fn13301(m,K,b+192)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
k=i-1
if k!=0{f=f+4
i=k
goto e
}
b:m.G0=b+208
return
c:Fn7834(m,l2,8763078,0)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
d: *_i64(a,uint32(b)+8)=12
*_i64(a,uint32(b))=base.I64_extend_i32_u(d)
Fn7834(m,l2,9532139,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
f: *_i32(a,uint32(b)+16)=c
u= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(b)+20)=u
Fn7834(m,l2,9098651,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:x= *(*int32)(unsafe.Add(a,_consts[52]))
y=Fn11547(m,b+192,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+192)
B=Fn7798(m,c,A-32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto h
}
*_i32(a,uint32(b)+32)=c
D= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(b)+36)=D
Fn7834(m,l2,9098574,b+32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn13803(m,b+192)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
goto b
}
func Fn7883(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,b,I,J,K,L,N,j,p,q,r,O,c,s,P,Q int32
var R,h,S,T,d,e,U,t,V,W,u,X,Y,Z,k,f int32
var aa,ab,ac,v,w,g,i,x,l,ad,y,ae,z,A,B,af int32
var ag,C,D,E,n,o,F,G,ah,ai,aj int32
_=Q
H=m.G0
b=H-32
m.G0=b
I= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+20
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+28
J=Fn11538(m,I,8527592,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J== -1{goto c
}
j= *_i32(a,uint32(b)+28)
p=int32(*_u8(a,uint32(j)+8))
if p==10{goto d
}
c=j
s=p
e:if s&255!=6{goto f
}
h= *_i32(a,uint32(c))
S=int32(*_u8(a,uint32(c)+9))
if S!=0{goto g
}
h:d= *_i32(a,uint32(h)+16)
e=Fn11462(m,(d+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
t=e+20
if d!=0{goto i
}
j:V=0
*_u8(a,uint32(d+t))=uint8(V)
W=int32(*_u8(a,uint32(c)+9))
if W!=0{goto k
}
l: *_i32(a,uint32(c))=e
*_i32(a,uint32(c)+8)=262
Y= *_i32(a,uint32(b)+28)
Z= *_i32(a,uint32(Y))
k=Z
m:f= *_i32(a,uint32(k)+16)
aa= *_i32(a,uint32(b)+20)
if f!=aa{goto n
}
v=k+20
w= *_i32(a,uint32(b)+24)
g=0
if f==g{goto b
}
if f!=1{goto o
}
o=g
F=g
p:G=v+o
ah=int32(*_u8(a,uint32(w+o)))
ai=int32(*_u8(a,uint32(G)))
aj=ah+(ai+F)
*_u8(a,uint32(G))=uint8(aj)
b:m.G0=b+32
return
a:return
c:L= *(*int32)(unsafe.Add(a,_consts[49]))
Fn7880(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
d:q= *_i32(a,uint32(j))
r=q+8
*_i32(a,uint32(b)+28)=r
O=int32(*_u8(a,uint32(q)+16))
c=r
s=O
goto e
f:P= *(*int32)(unsafe.Add(a,_consts[53]))
Q=Fn11970(m,P,9051441,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
g:T= *_i32(a,uint32(h))
if uint32(T)<2{k=h
goto m
}
goto h
i:base.MemoryCopy(m,t,h+20,d)
goto j
k:u= *_i32(a,uint32(c))
X= *_i32(a,uint32(u))
*_i32(a,uint32(u))=X-1
goto l
n:ab= *(*int32)(unsafe.Add(a,_consts[53]))
Fn11514(m,ab,1,8825874,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
o:i=g
x=g
q:l=v+i
ad=int32(*_u8(a,uint32(l)))
y=w+i
ae=int32(*_u8(a,uint32(y)))
z=x+ad+ae
*_u8(a,uint32(l))=uint8(z)
A=1
B=l+A
af=int32(*_u8(a,uint32(y+A)))
ag=int32(*_u8(a,uint32(B)))
C=8
D=af+(ag+int32(uint32(z)>>(uint(C)%32)))
*_u8(a,uint32(B))=uint8(D)
E=int32(uint32(D)>>(uint(C)%32))
n=i+2
if f&-2!=n{i=n
x=E
goto q
}
if f&1==0{goto b
}
o=n
F=E
goto p
}
func Fn7886(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,p,q,r,s,d,t,u int32
var v,c,w,e,x,y,z,A,B,C,D,E int32
var f int64
_,_=u,B
g=m.G0
b=g-48
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+20))=b+32
*_i32(a,uint32(b+16))=b+44
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+40
i=Fn11538(m,h,8543686,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
n= *_i32(a,uint32(b)+24)
if n!=24{goto d
}
q= *_i32(a,uint32(b)+32)
if q!=32{goto e
}
d= *_i32(a,uint32(b)+28)
if uint32(d+41)<=16{goto f
}
c=Fn11462(m,(d+44)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+16)=d+16
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
x= *_i32(a,uint32(b)+40)
y= *_i32(a,uint32(b)+36)
z= *_i32(a,uint32(b)+44)
f=int64(*_u32(a,uint32(b)+28))
if 4294967280<=uint64(f){goto g
}
B=Fn36998(m,c+36,e,x,f,y,z)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
D= *_i32(a,uint32(b)+28)
E=0
*_u8(a,uint32(e+D+16))=uint8(E)
b:m.G0=b+48
return
a:return
c:k= *(*int32)(unsafe.Add(a,_consts[49]))
Fn7880(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d:o= *(*int32)(unsafe.Add(a,_consts[53]))
Fn11514(m,o,2,8840119,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:r= *(*int32)(unsafe.Add(a,_consts[53]))
Fn11514(m,r,3,8837736,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:t= *(*int32)(unsafe.Add(a,_consts[53]))
u=Fn11970(m,t,8435638,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:Fn37036(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn7887(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,o,p,q,r,s,t,u,d,c,v int32
var e,f,w,x,y,z,g,A,B,C int32
var h int64
i=m.G0
b=i-48
m.G0=b
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+20))=b+32
*_i32(a,uint32(b+16))=b+44
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+40
k=Fn11538(m,j,8543686,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto c
}
p= *_i32(a,uint32(b)+24)
if p!=24{goto d
}
s= *_i32(a,uint32(b)+32)
if s!=32{goto e
}
d= *_i32(a,uint32(b)+28)
if uint32(d)<=15{goto f
}
c=Fn11462(m,(d+12)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+16)=d-16
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
e=c+20
f= *_i32(a,uint32(b)+40)
w= *_i32(a,uint32(b)+36)
x= *_i32(a,uint32(b)+44)
h=int64(*_u32(a,uint32(b)+28))
if 16<=uint64(h){goto g
}
g= -1
h:if g!=0{goto i
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
B= *_i32(a,uint32(b)+28)
C=0
*_u8(a,uint32(e+B-16))=uint8(C)
b:m.G0=b+48
return
a:return
c:n= *(*int32)(unsafe.Add(a,_consts[49]))
Fn7880(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:q= *(*int32)(unsafe.Add(a,_consts[53]))
Fn11514(m,q,2,8840119,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:t= *(*int32)(unsafe.Add(a,_consts[53]))
Fn11514(m,t,3,8837736,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
g:y=Fn36999(m,e,f+16,f,h-16,w,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=y
goto h
i:Fn11415(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn7977(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,c,z,A int32
var B,C,D,E,F,G int64
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
b=f-144
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+128
*_i32(a,uint32(b)+8)=b+132
*_i32(a,uint32(b)+4)=b+136
*_i32(a,uint32(b))=b+140
h=Fn11538(m,g,8549570,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto d
}
l= *_i32(a,uint32(b)+128)
if l!=16{goto e
}
p= *_i32(a,uint32(b)+140)
q= *_i32(a,uint32(b)+136)
r=Fn37033(m,b+112,p,q)
a=m.M
if r!=0{goto f
}
Fn37028(m,b+104,8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+132)
w= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[w].(func(*base.Module,int32,int32,int32,int32))(m,b+80,b+112,b+104,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn37029(m,b+16,49,b+80,24)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=Fn11442(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+16)=48
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
A=0
*_u8(a,uint32(c)+68)=uint8(A)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
B= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+20)=B
C= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+28)=C
D= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+36)=D
E= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+44)=E
F= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+52)=F
G= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c)+60)=G
b:m.G0=b+144
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:j= *(*int32)(unsafe.Add(a,_consts[49]))
Fn7880(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
e:n= *(*int32)(unsafe.Add(a,_consts[53]))
Fn11514(m,n,2,8838336,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
f:s= *(*int32)(unsafe.Add(a,_consts[53]))
Fn11514(m,s,1,8545462,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn8161(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,w,b,g,h,i,j,k,l,x,n,o,p,q int32
var y,c,r,s,z,A,B,C,t,D,E,F,u,G,H,I int32
var J,v int64
d= *_i32(a,uint32(l0)+28)
if 2<=uint32(d){goto g
}
b= *_i32(a,uint32(l0)+16)
g=0
if d==g{c=g
goto b
}
h=int32(*_u8(a,uint32(l0)+56))
if h==3{c=1
goto b
}
i=2
if h==i{goto h
}
j=1
k=l0+48
l=Fn11523(m,k,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l!=2{goto i
}
n=k
o=9
p=j
q=i
j:Fn11503(m,o,p,0,q,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
b:r=int32(*_u8(a,uint32(b-4100)))
if r==0{goto e
}
if r!=46{goto d
}
s=int32(*_u8(a,uint32(b-4099)))
if s==0{goto e
}
if s!=46{goto d
}
z=int32(*_u8(a,uint32(b-4098)))
if z!=0{goto d
}
e: *_i32(a,uint32(l1)+8)=2
return
i:c=base.B2i32(l!=0)
goto b
h:c=0
goto b
g:e=1
f=0
Fn11502(m,f,e)
a=m.M
w=m.ExcPending
if w==0{n=f
o=e
p=0
q=0
goto j
}
a:return
d:A=int32(*_u8(a,uint32(b-4)))
switch A-3{case 0:goto k
case 1:goto l
default:}
B=Fn8125(m,b-4168)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto c
}
t=b-4152
D= *_i32(a,uint32(t))
Fn8864(m,D,18,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=int32(*_u8(a,uint32(l1)+8))
if F==2{goto c
}
J= *_i64(a,uint32(l1))
v=J&61440
if v!=40960{goto m
}
if c!=0{goto f
}
G=int32(*_u8(a,uint32(b-4143)))
if G&64!=0{goto f
}
*_i32(a,uint32(l1)+8)=2
return
l: *_i32(a,uint32(l1)+8)=2
return
k: *_i32(a,uint32(l1)+8)=3
return
c:return
m:if v==16384{goto n
}
u=2
o: *_i32(a,uint32(l1)+8)=u
return
n:u=3
goto o
f:H= *_i32(a,uint32(t))
Fn8864(m,H,13,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
goto c
}
func Fn8594(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,c,E,r,F,d,k,l,G,s,H,I,J,K,e,L int32
var N,n,O,f,t,P,Q,R,S,T,U,u,V,W,g,o int32
var p,X,v,Y,Z,aa,ab,h,ac,ad,q,ae,i,w,af,ag int32
var x,ah,y,ai,b int32
var z,A,aj,B int64
var C,ak,j float64
D=m.G0
c=D-32
m.G0=c
E=int32(*_u8(a,uint32(l0)+8))
switch E-5{case 0:goto h
case 1:goto i
default:}
z= *_i64(a,uint32(l0))
*_i64(a,uint32(l2))=z
*_f64(a,uint32(l3))=base.F64_convert_i64_s(z)
b=4
a:m.G0=c+32
return b
e:if base.F64_eq(base.F64_abs(j),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto j
}
if base.F64_eq(j,j)!=0{b=5
goto a
}
y=0
Fn11511(m,l1,9074239,y)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
b=y
goto a
i:r= *_i32(a,uint32(l0))
F= *_i32(a,uint32(r)+16)
if F==0{goto k
}
R=Fn13703(m,r,l2,l3)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
switch R-4{case 0:goto l
case 1:goto m
default:}
V= *_i32(a,uint32(l0))
W= *_i32(a,uint32(V)+16)
if W!=1{goto n
}
o:B=0
*_i64(a,uint32(l3))=B
*_i64(a,uint32(l2))=B
b=6
goto a
h:C= *_f64(a,uint32(l0))
*_f64(a,uint32(l3))=C
j=C
goto e
k:d=0
k= *(*int32)(unsafe.Add(a,_consts[55]))
if k==d{f=d
goto c
}
l= *_i32(a,uint32(k)+12)
G=int32(*_u8(a,uint32(l)))
if G==1{e=l
goto f
}
s= *_i32(a,uint32(k))
H=int32(*_u8(a,uint32(s)+24))
if H&252!=204{e=l
goto f
}
I= *(*int32)(unsafe.Add(a,_consts[56]))
J= *_i32(a,uint32(s)+16)
K= *_i32(a,uint32(I+J<<2))
e=K
f:if l1==0{f=d
goto c
}
if e==0{f=d
goto c
}
L= *_i32(a,uint32(e)+20)
if uint32(L)<uint32(l1){f=d
goto c
}
N= *_i32(a,uint32(e)+28)
n=20
O= *_i32(a,uint32(N+l1*n-n))
f=O+n
c: *_i32(a,uint32(c)+4)=f
*_i32(a,uint32(c))=l1
t=0
Fn10898(m,t,2,9434746,c)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Q= *(*int32)(unsafe.Add(a,_consts[49]))
if Q!=0{b=t
goto a
}
A=0
*_i64(a,uint32(l3))=A
*_i64(a,uint32(l2))=A
b=4
goto a
b:return 0
m:ak= *_f64(a,uint32(l3))
j=ak
goto e
l:aj= *_i64(a,uint32(l2))
*_f64(a,uint32(l3))=base.F64_convert_i64_s(aj)
T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+16)
if U==1{goto p
}
u=4
q:b=u
goto a
p:u=7
goto q
n:g=0
o= *(*int32)(unsafe.Add(a,_consts[55]))
if o==g{i=g
goto d
}
p= *_i32(a,uint32(o)+12)
X=int32(*_u8(a,uint32(p)))
if X==1{h=p
goto g
}
v= *_i32(a,uint32(o))
Y=int32(*_u8(a,uint32(v)+24))
if Y&252!=204{h=p
goto g
}
Z= *(*int32)(unsafe.Add(a,_consts[56]))
aa= *_i32(a,uint32(v)+16)
ab= *_i32(a,uint32(Z+aa<<2))
h=ab
g:if l1==0{i=g
goto d
}
if h==0{i=g
goto d
}
ac= *_i32(a,uint32(h)+20)
if uint32(ac)<uint32(l1){i=g
goto d
}
ad= *_i32(a,uint32(h)+28)
q=20
ae= *_i32(a,uint32(ad+l1*q-q))
i=ae+q
d: *_i32(a,uint32(c)+20)=i
*_i32(a,uint32(c)+16)=l1
w=0
Fn10898(m,w,2,9050302,c+16)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
ag= *(*int32)(unsafe.Add(a,_consts[49]))
if ag!=0{b=w
goto a
}
goto o
j:x=0
Fn11511(m,l1,9074277,x)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
b=x
goto a
}
func Fn8715(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,h,r,d,s,i,t,u,e,j,k,v,l,w int32
var x,y,z,A,B,C,D,c,n,E,F,f,g,o,G,H int32
var I int32
var J,K int64
p=m.G0
b=p-96
m.G0=b
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=0
if q!=2{goto d
}
i=l0+48
t=Fn11608(m,i,b+32,b+12,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto e
}
l=l0- -64
Fn11603(m,b+12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(l0)+72))
if x!=7{goto f
}
A= *_i32(a,uint32(l))
*_i32(a,uint32(b)+76)=A
*_i32(a,uint32(b)+56)=b+80
B=Fn12021(m,b+32,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto b
}
D=int32(*_u8(a,uint32(b)+88))
switch D{case 0:goto b
default:case 10:goto g
}
c:I= *_i32(a,uint32(b)+88)
*_i32(a,uint32(l1)+8)=I
K= *_i64(a,uint32(b)+80)
*_i64(a,uint32(l1))=K
b:m.G0=b+96
return
d:h=2
Fn11502(m,h,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
s=m.ExcPending
if s==0{goto b
}
a:return
e:e= *_i32(a,uint32(b)+8)
if e!=0{goto h
}
j=9
i:if e!=0{goto j
}
k=12
k:Fn11503(m,j,1,e,k,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
h:j=2
goto i
j:k=0
goto k
f:y= *_i32(a,uint32(b)+8)
Fn11503(m,9,2,y,6,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
g:c= *_i32(a,uint32(b)+80)
n= *_i32(a,uint32(c))
if n==1{goto l
}
*_i32(a,uint32(c))=n-1
f= *_i32(a,uint32(b)+80)
g= *_i32(a,uint32(f)+8)
o= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+88)=o
G= *_i32(a,uint32(f)+12)
*_i32(a,uint32(b)+84)=G
*_i32(a,uint32(b)+80)=g
if o&65280==0{goto c
}
H= *_i32(a,uint32(g))
*_i32(a,uint32(g))=H+1
goto c
l:J= *_i64(a,uint32(c)+8)
E= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+88)=E
*_i64(a,uint32(b)+80)=J
Fn11458(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
goto c
}
func Fn8759(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,f,q,h,r,s,t,u,v,w,x,i,g,y,z int32
var A,B,C,j,k,l,D,E,F,d,n,G,o,H,I,J int32
var e int32
var c int64
_=E
p=m.G0
b=p-128
m.G0=b
c=0
*_i64(a,uint32(b)+80)=c
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
f= -1
if l0==0{e=f
goto c
}
q=int32(*_u8(a,uint32(l0)))
if q==0{e=f
goto c
}
h=Fn37934(m,l0,8685424)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if h==0{goto d
}
Fn13760(m,b+88,h,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if l2!=0{goto e
}
w=Fn11440(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=7206
g=w
f: *_i32(a,uint32(l1))=g
Fn13253(m,g,0,i,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i64(a,uint32(l1)+8)=70368744177664
if l2!=0{goto g
}
B=Fn11454(m,131072)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=B
h: *_i32(a,uint32(l1)+4)=j
*_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+16)=l1
k=0
l=b+32
Fn13253(m,l,8,k,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn13390(m,b+88,l2,1,7207,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d= *_i32(a,uint32(b)+24)
if d==0{goto b
}
n= *_i32(a,uint32(d)+4)
if n&64!=0{goto b
}
G= *_i32(a,uint32(d))
o=G-1
*_i32(a,uint32(d))=o
if o!=0{goto b
}
if n&128!=0{goto i
}
Fn11415(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:Fn13313(m,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn13768(m,b+88)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=k
c:m.G0=b+128
return e
a:return 0
d: *_i32(a,uint32(b))=l0
Fn13870(m,32,8859330,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=f
goto c
e:u=Fn11413(m,56)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=7205
g=u
goto f
g:z=Fn11413(m,131072)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=z
goto h
i:Fn38023(m,d)
a=m.M
goto b
}
func Fn8982(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,J,b,q,r,K,j,L,s,N,O,t,u,v,w,x int32
var P,k,l,n,o,Q,g,R,y,S,T,z,U,A,V,B int32
var C,h,W,D,p,i,X,E,Y,F,G,c,d,Z,H,aa int32
var ab,e,I,ac,ad int64
_=R
f=0
J=m.G0
b=J-16
m.G0=b
q= *_i32(a,uint32(l0)+28)
if uint32(q-3)<=4294967293{goto i
}
j=l0+48
L=int32(*_u8(a,uint32(l0)+56))
if L==4{goto j
}
s=1
N=Fn11526(m,j,b+8,s)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto d
}
k=9
l=j
n=f
o=s
e:Fn11503(m,k,o,0,n,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f:m.G0=b+16
return
b:e= *_i64(a,uint32(b)+8)
I=e-1
if 20<=uint64(I){goto k
}
Y= *_i32(a,uint32(base.I32_wrap_i64(I)<<2)+uint32(_consts[57]))
F=Y
l:G=F+g
c=Fn37997(m,G)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
H=d+20
if c!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
aa=0
*_u8(a,uint32(c+H))=uint8(aa)
goto f
o:g=base.B2i32(x==0)
goto b
p:g=1
goto b
i:r=1
Fn11502(m,r,2)
a=m.M
K=m.ExcPending
if K==0{k=r
l=f
n=f
o=f
goto e
}
a:return
d:t=0
if q==1{g=t
goto b
}
u=int32(*_u8(a,uint32(l0)+72))
if u==3{g=t
goto b
}
v=2
if u==v{goto p
}
w=l0- -64
x=Fn11523(m,w,2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if x!=2{goto o
}
k=9
l=w
n=v
o=2
goto e
j:ab= *_i64(a,uint32(j))
*_i64(a,uint32(b)+8)=ab
goto d
k:R=28010096
y=0
S=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if S&4!=0{goto q
}
A= *(*int32)(unsafe.Add(a,_consts[59]))
V= *(*int32)(unsafe.Add(a,_consts[60]))
B= *_i32(a,uint32(A+(V|base.I32_wrap_i64(e))<<2))
if B== -1{p=y
goto c
}
C=B
r:h=C+A
ad= *_i64(a,uint32(h)+16)
if ad!=e{goto g
}
W= *_i32(a,uint32(h)+24)
if W!=0{goto g
}
i=h
h:if i!=0{goto s
}
t: *_i32(a,uint32(l1)+8)=2
goto f
c:i=p
goto h
q:ac=int64(*(*uint32)(unsafe.Add(a,_consts[61])))
if uint64(e)<uint64(ac){goto u
}
v:i=0
goto h
u:T= *(*int32)(unsafe.Add(a,_consts[59]))
z=T+base.I32_wrap_i64(e)<<4
U=int32(*_u8(a,uint32(z)+8))
if U!=0{p=z
goto c
}
goto v
w:p=y
goto c
g:D= *_i32(a,uint32(h)+12)
if D!= -1{C=D
goto r
}
goto w
s:X= *_i32(a,uint32(i))
E= *_i32(a,uint32(X)+4)
if E!=0{F=E
goto l
}
goto t
m:base.MemoryCopy(m,H,G,c)
goto n
}
func Fn9068(m*base.Module,l0 int32)int32{a:=m.M
var w,x,y,b,n,h,z,o,A,i,e,j,c,k,B,C int32
var D,p,f,q,r,E,F,l,s,G,H,I,t,d,u,v int32
var g int32
w=m.G0
x=m.G4
if w-x<65536{goto g
}
y=m.G0
b=y-48
m.G0=b
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+8)=7261
*_i32(a,uint32(b)+4)=7260
*_i32(a,uint32(b))=l0
n=0
*_i32(a,uint32(b)+24)=n
h=Fn9069(m,n,b,-1,b+24,b+28)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if h==0{goto h
}
if uint32(h)<3{g=1
goto c
}
d=h
b:u=3
if d==u{goto i
}
v=u
j:g=v
c:m.G0=b+48
return g
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:o=4
A= *_i32(a,uint32(b)+32)
if A!=1887007846{d=o
goto b
}
i= *_i32(a,uint32(b)+44)
if uint32(i)<8{d=o
goto b
}
e= *_i32(a,uint32(b))
j= *_i32(a,uint32(b)+4)
c=0
k:k=m.T0[j].(func(*base.Module,int32,int32)int32)(m,e,4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if k==0{goto e
}
if c==4{goto f
}
C= *_i32(a,uint32(k))
if C!=1718187617{goto l
}
m:p=i-4
if p==c{goto d
}
f=p-c
q= *_i32(a,uint32(b)+8)
if q!=0{goto n
}
if 65<=uint32(f){goto o
}
s=f
p:G=m.T0[j].(func(*base.Module,int32,int32)int32)(m,e,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto d
}
e:g=1
goto c
q:d=t
goto b
f:t=4
if uint32(c+8)<=uint32(i){c=c+t
goto k
}
goto q
d:g=0
goto c
n:m.T0[q].(func(*base.Module,int32,int32))(m,e,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto d
r:if uint32(c)<=128{goto f
}
d=3
goto b
l:D= *_i32(a,uint32(k))
if D!=1936291425{goto r
}
goto m
o:r=f
s:E=m.T0[j].(func(*base.Module,int32,int32)int32)(m,e,64)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto e
}
l=r+ -64
if 64<uint32(l){r=l
goto s
}
s=l
goto p
i:v=2
goto j
}
func Fn9590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var n,b,d,o,p,q,r,g,s,t,u,h,v,w,x,e int32
var i,j,y,z,k,l,A,f,B,C,D,E,F,G,H,I int32
var J,c,K,L,N,O,P,Q,R int32
var S int64
_,_=v,D
n=m.G0
b=n-32
m.G0=b
if l5!=0{goto e
}
g= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l0)+12)
t=int32(*_u8(a,uint32(s)+4))
if t&16!=0{goto f
}
u= *_i32(a,uint32(g)+16)
h=u
g:v=Fn11547(m,l1,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l1))
e=x
h:i= *_i32(a,uint32(e-8))
j=0
*_i32(a,uint32(b)+24)=j
y= *_i32(a,uint32(l2)+16)
if l3!=0{goto i
}
k=j
j:if l6!=0{goto k
}
l=0
l:A= *_i32(a,uint32(i)+4)
f=m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l2+20,y,k,l,l4^1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if f==0{goto m
}
I=int32(*_u8(a,uint32(b)+24))
if I==0{goto c
}
if l6==0{goto n
}
c= *_i32(a,uint32(l6))
K= *_i32(a,uint32(c)+24)
if K!=0{goto o
}
Fn13804(m,c+8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
S= *_i64(a,uint32(b)+20)
*_i64(a,uint32(c)+12)=S
O= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+8)=O
d:P= *(*int32)(unsafe.Add(a,_consts[49]))
if P==0{goto c
}
Q= *_i32(a,uint32(i)+16)
m.T0[Q].(func(*base.Module,int32))(m,f)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=b+32
return
e:d= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(d-4))
if o==0{e=d
goto h
}
p= *_i32(a,uint32(d)+16)
q= *_i32(a,uint32(p)+4)
*_i32(a,uint32(b))=q
Fn13876(m,0,9201419,b)
a=m.M
r=m.ExcPending
if r==0{goto b
}
a:return
f:h=g
goto g
i:z= *_i32(a,uint32(l3)+4)
k=z
goto j
k:l=b+16
goto l
m:if l4!=0{goto p
}
F=Fn9591(m,l6,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F== -1{goto b
}
Fn13803(m,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
p:Fn13803(m,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+24)=7
*_i32(a,uint32(b)+16)=23707240
D=Fn9591(m,l6,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
c: *_i32(a,uint32(e-4))=f
goto b
n:Fn13803(m,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
o:Fn11613(m,c,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
goto d
}
func Fn9705(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,u,b,j,k,l,v,c,n,e,f,w,x,o,y,z int32
var A,B,C,p,g,D,i,d,E,F,q,r,s,G,t,H int32
var I,J,K,L,N int32
var O int64
h=0
u=m.G0
b=u-48
m.G0=b
j= *(*int32)(unsafe.Add(a,_consts[62]))
if j!=0{goto d
}
e: *_i32(a,uint32(b)+32)=7
*_i32(a,uint32(b)+24)=23707240
d=h
f:E= *(*int32)(unsafe.Add(a,_consts[63]))
if E!=0{goto g
}
*_i32(a,uint32(b))=l1
if d!=0{goto h
}
q=9844351
i: *_i32(a,uint32(b)+4)=q
if d!=0{goto j
}
r=9844351
k: *_i32(a,uint32(b)+8)=r
if d!=0{goto l
}
s=9844351
m: *_i32(a,uint32(b)+12)=s
G= *(*int32)(unsafe.Add(a,_consts[64]))
t=Fn11991(m,G,0,8605818,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(t)+16)
Fn11631(m,I,t,8551057,6,b+24)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if l0!=0{goto n
}
Fn13803(m,b+24)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+48
return
o:l=Fn13257(m,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+32)=775
*_i32(a,uint32(b)+24)=l
c= *(*int32)(unsafe.Add(a,_consts[62]))
n= *_i32(a,uint32(c)+8)
if n==0{i=h
goto c
}
e=h
f=0
p:w= *_i32(a,uint32(c))
x= *_i32(a,uint32(c)+12)
o=w+x*f
y= *_i32(a,uint32(o)+8)
z= *_i32(a,uint32(o))
A=Fn9701(m,l,y,z,b+44)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+44)
if e!=0{goto q
}
p=C
r:if A!=0{goto s
}
g=e
t:D= *(*int32)(unsafe.Add(a,_consts[63]))
if D!=0{i=g
goto c
}
if f!=n-1{e=g
f=f+1
goto p
}
i=g
c:if c!=0{goto u
}
v:d=i
goto f
d:k= *_i32(a,uint32(j)+8)
if k!=0{goto o
}
goto e
a:return
q:p=e
goto r
s:g=p
goto t
u: *_i32(a,uint32(c)+8)=0
goto v
g:Fn11491(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
h:q=9560758
goto i
j:r=d
goto k
l:s=9560404
goto m
n:Fn13803(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+8)=L
O= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0))=O
goto b
}
func Fn10439(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,w,G,H,j,I,J,k int64
var K,L,N,b,l,n,O,x,o,y,f,g,z,P,Q,A int32
var p,B,q,h,C,r,s,D,R,S,E,T,i,U,c,d int32
var V,F,W,X,e,Y,Z,t,aa,ab,ac,u int32
_=G
v=0
K=m.G0
L=m.G4
if K-L<65536{goto j
}
N=m.G0
b=N-32
m.G0=b
l= *_i32(a,uint32(l0-28))
if l==0{goto d
}
w= *_i64(a,uint32(l1)+8)
if w==0{goto k
}
j=w
l:n= *_i32(a,uint32(l)+16)
O= *_i32(a,uint32(l)+12)
x= *_i32(a,uint32(n+(O|base.I32_wrap_i64(j))<<2))
if x== -1{goto m
}
o=x+n
y= *_i32(a,uint32(o)+24)
if y==l1{q=o
goto e
}
f=o
g=y
n:I= *_i64(a,uint32(f)+16)
if I!=j{goto b
}
if g==0{goto b
}
z= *_i32(a,uint32(g)+16)
P= *_i32(a,uint32(l1)+16)
if z!=P{goto b
}
Q=Fn37983(m,g+20,l1+20,z)
a=m.M
if Q==0{q=f
goto e
}
b:A= *_i32(a,uint32(f)+12)
if A== -1{goto o
}
p=A+n
B= *_i32(a,uint32(p)+24)
if B!=l1{f=p
g=B
goto n
}
q=p
e:h=q
f:if h==0{goto d
}
if l2==2{u=1
goto g
}
C=l0-32
r= *_i32(a,uint32(h))
s=0
*_i32(a,uint32(b)+28)=s
D= *_i32(a,uint32(r)+4)
if D!=0{goto p
}
E= *_i32(a,uint32(r))
if E==0{goto q
}
J=m.T0[E].(func(*base.Module,int32)int64)(m,C)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
i=s
k=J
h:U= *_i32(a,uint32(r)+8)
switch U-4{case 0:goto r
default:e=1
case 2:goto s
}
c: *_i32(a,uint32(b)+16)=e
switch l2{case 0:goto t
case 1:goto u
default:t=0
}
i:Fn13803(m,b+8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
u=t
g:m.G0=b+32
return u
j:base.Wasm_trap_unreachable()
for{}
d:ab=Fn13588(m,l0,l1,l2,l3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
u=base.B2i32(ab!=0)
goto g
k:G=Fn13772(m,l1)
a=m.M
H= *_i64(a,uint32(l1)+8)
j=H
goto l
m:h=0
goto f
o:h=0
goto f
p:R=m.T0[D].(func(*base.Module,int32,int32)int32)(m,C,b+28)
a=m.M
S=m.ExcPending
if S==0{i=R
k=v
goto h
}
a:return 0
q:i=s
k=v
goto h
r: *_i64(a,uint32(b)+8)=k
e=4
goto c
s:if i==0{X= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(b)+8)=X
e=6
goto c
}
c= *_i32(a,uint32(b)+28)
d=Fn11462(m,(c+28)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
F=d+20
if c!=0{goto v
}
w:W=0
*_u8(a,uint32(F+c))=uint8(W)
*_i32(a,uint32(b)+8)=d
e=262
goto c
v:base.MemoryCopy(m,F,i,c)
goto w
t:t=base.B2i32(e&7!=1)
goto i
u:Y=Fn13668(m,b+8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
t=Y
goto i
}
func Fn10964(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,t,u,v,w,c,g,x,y,d,z,h,i,j,A,B int32
var k,l,n,C,D,e,o,E,F,f,G,p,q,r,s int32
var H,I,J int64
b= *_i32(a,uint32(l0))
t=int32(*_u8(a,uint32(b)+5))
if t&32==0{goto e
}
A= *_i32(a,uint32(b)+8)
if A!=0{goto f
}
B= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+20)=B
I= *_i64(a,uint32(l1)+8)
k=0
*_i32(a,uint32(l1)+12)=k
*_i64(a,uint32(l1)+24)=I
*_i64(a,uint32(l1)+4)=0
l= *_i32(a,uint32(l1)+16)
n= -2
*_i32(a,uint32(l1)+16)=l&n
C= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=C&n|l&1
return k
b:return s
g:D= *_i32(a,uint32(b)+8)
if D==0{goto h
}
e= *_i32(a,uint32(l1)+16)
if e&1==0{f=e
goto c
}
o= *_i32(a,uint32(l1)+4)
if o==0{f=e
goto c
}
Fn11415(m,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l1)+16)
f=F
c:G= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+4)=G
J= *_i64(a,uint32(l1)+24)
p=0
*_i32(a,uint32(l1)+28)=p
*_i64(a,uint32(l1)+20)=0
*_i64(a,uint32(l1)+8)=J
q= *_i32(a,uint32(l1)+32)
r= -2
*_i32(a,uint32(l1)+32)=q&r
*_i32(a,uint32(l1)+16)=q&1|f&r
s=p
goto b
e:u=Fn10965(m,b,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
switch u-1{case 0:case 1:s=1
goto b
default:goto g
}
w= *_i32(a,uint32(b)+8)
if w==0{goto i
}
c= *_i32(a,uint32(l1)+16)
if c&1==0{d=c
goto d
}
g= *_i32(a,uint32(l1)+4)
if g==0{d=c
goto d
}
Fn11415(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l1)+16)
d=y
d:z= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+4)=z
H= *_i64(a,uint32(l1)+24)
h=0
*_i32(a,uint32(l1)+28)=h
*_i64(a,uint32(l1)+20)=0
*_i64(a,uint32(l1)+8)=H
i= *_i32(a,uint32(l1)+32)
j= -2
*_i32(a,uint32(l1)+32)=i&j
*_i32(a,uint32(l1)+16)=i&1|d&j
return h
a:return 0
i:return 0
f:return 0
h:return 0
}
func Fn11278(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,h,n,o,e,f,p,i,q,b,r,s,t,u,v int32
var w,x,y,z,j,A,B,C,D,E,F,k,g,G,l int32
d=m.G0
c=d+ -64
m.G0=c
h= *_i32(a,uint32(l0)+4)
Fn11274(m,h,l3,d+-48)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u8(a,uint32(c)+24))
if o==0{goto d
}
e=Fn37997(m,l1)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
i=f+20
if e!=0{goto e
}
f:q=0
*_u8(a,uint32(e+i))=uint8(q)
*_i32(a,uint32(c)+40)=262
*_i32(a,uint32(c)+32)=f
b=Fn11437(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+16)=6
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
s=0
*_u8(a,uint32(b)+26)=uint8(s)
t= *(*int32)(unsafe.Add(a,_consts[65]))
*_i32(a,uint32(b)+20)=t
u=int32(*(*uint16)(unsafe.Add(a,_consts[66])))
*_u16(a,uint32(b)+24)=uint16(u)
v= *_i32(a,uint32(c)+16)
w=Fn12025(m,v,b,d+-16,1,d+-32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=int32(*_u8(a,uint32(b)+4))
if y&64!=0{goto b
}
z= *_i32(a,uint32(b))
j=z-1
*_i32(a,uint32(b))=j
if j!=0{goto b
}
Fn11415(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:Fn13803(m,d+-32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn13803(m,d+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if w== -1{goto g
}
k=int32(*_u8(a,uint32(c)+56))
if k&254!=2{g=0
goto c
}
g=base.B2i32(k==3)
c:Fn13803(m,d+-16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l=g
h:m.G0=c- -64
return l
a:return 0
d:l=0
goto h
e:base.MemoryCopy(m,i,l1,e)
goto f
g:D= *_i32(a,uint32(h)+12)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(c))=E+20
Fn11192(m,l0,l3,8,2,1,39,9602380,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=0
goto c
}
func Fn11797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var y,z,A,b,c,B,C,g,h,D,p,i,j,k,q,r int32
var s,l,t,n,E,u,F,G,d,H,I,J,v,K,L,N int32
var O,P,o,Q,R,w,e,S,T,U,f,V,W,x,X,Y int32
var Z int32
y=m.G0
z=m.G4
if y-z<65536{goto f
}
A=m.G0
b=A-32
m.G0=b
c= *_i32(a,uint32(l1))
if l3!=0{goto g
}
if l4==0{d=0
goto c
}
C= *(*int32)(unsafe.Add(a,_consts[67]))
g= *_i32(a,uint32(C)+84)
if g!=l4{goto h
}
i:E= *_i32(a,uint32(c)+60)
d=E
c:H=Fn11793(m,c,l2,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto b
}
if l2!=0{goto j
}
v=d
k:K= *_i32(a,uint32(c)+52)
L= *_i32(a,uint32(c)+12)
Fn11794(m,l0,c+48,d,v,l2,int32(uint32(K&8388608)>>23),L&805306368)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=int32(*_u8(a,uint32(c)+15))
if O&16==0{goto b
}
P= *_i32(a,uint32(l0))
o= *_i32(a,uint32(P)+120)
if o&1!=0{goto l
}
w=o
m:e= *_i32(a,uint32(w)+16)
Fn11797(m,b+16,e,l2,l3,l4)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+24)
*_i32(a,uint32(e)+8)=T
U= *_i32(a,uint32(b)+20)
*_i32(a,uint32(e)+4)=U
f= *_i32(a,uint32(e))
V= *_i32(a,uint32(b)+16)
*_i32(a,uint32(e))=V
W= *_i32(a,uint32(f))
x=W-1
*_i32(a,uint32(f))=x
if x==0{goto n
}
Y= *_i32(a,uint32(f)+4)
if Y&-1008!=0{goto b
}
Fn13207(m,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
b:m.G0=b+32
return
f:base.Wasm_trap_unreachable()
for{}
g:B= *_i32(a,uint32(l3)+16)
d=B
goto c
d:u=Fn12028(m,l4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if u!=0{d=u
goto c
}
*_i32(a,uint32(b))=l4
Fn13870(m,2,9003118,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0)+8)=1
goto b
h:h= *_i32(a,uint32(l4)+16)
D= *_i32(a,uint32(g)+16)
if h!=D{goto d
}
p=20
i=0
if h==i{n=i
goto e
}
j=l4+p
k=g+p
q=h
o:r=int32(*_u8(a,uint32(j)))
s=int32(*_u8(a,uint32(k)))
if r==s{goto p
}
n=r-s
e:if n!=0{goto d
}
goto i
p:l=1
t=q-l
if t!=0{j=j+l
k=k+l
q=t
goto o
}
n=i
goto e
a:return
j:J= *_i32(a,uint32(l2)+16)
v=J
goto k
l:Q= *(*int32)(unsafe.Add(a,_consts[14]))
R= *_i32(a,uint32(Q+o))
w=R
goto m
n:Fn13596(m,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
goto b
}
func Fn12035(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,s,j,k,f,L,t,N,u,l,n,g,O,v,P,w int32
var Q,R,x,c,o,S,p,T,U,y,z,V,A,B,C,q int32
var D,W,X,Y,d,r,E,Z,F,aa,ab,ac,h,G,H,ad int32
var I,ae,J,e,K,af,ag,b int32
i=l1&15
h:if i!=4{goto i
}
A= *_i32(a,uint32(l0)+16)
B= *(*int32)(unsafe.Add(a,_consts[67]))
C= *_i32(a,uint32(B)+260)
q= *_i32(a,uint32(C)+16)
if A==q{goto j
}
d=A
r=B
k:E= *_i32(a,uint32(r)+264)
Z= *_i32(a,uint32(E)+16)
if Z==d{goto l
}
h=d
G=r
m:H= *_i32(a,uint32(G)+84)
ad= *_i32(a,uint32(H)+16)
if ad!=h{goto n
}
I=20
ae=Fn13678(m,l0+I,h,H+I,h)
a=m.M
if ae!=0{goto o
}
J=3
p:e=J
d:if e!=0{i=e
goto h
}
q:K=Fn12027(m,l0,0,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if K!=0{b=K
goto b
}
Fn12037(m,l0,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b=0
b:return b
i:switch i-1{case 0:goto r
case 1:goto s
case 2:default:goto q
}
x= *(*int32)(unsafe.Add(a,_consts[55]))
if x==0{goto c
}
c=x
t:o= *_i32(a,uint32(c)+16)
S=int32(*_u8(a,uint32(c)+24))
if S==8{goto u
}
if o!=0{b=o
goto b
}
p= *_i32(a,uint32(c)+12)
if p!=0{goto v
}
w:y= *_i32(a,uint32(c)+32)
if y!=0{c=y
goto t
}
c:Fn12036(m,l1,8876329,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return 0
s:u= *(*int32)(unsafe.Add(a,_consts[55]))
if u==0{goto e
}
l=u
x:n= *_i32(a,uint32(l)+12)
if n!=0{goto y
}
z:v= *_i32(a,uint32(l)+32)
if v!=0{l=v
goto x
}
e:Fn12036(m,l1,8875977,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return 0
r:s= *(*int32)(unsafe.Add(a,_consts[55]))
if s==0{goto f
}
j=s
A:k= *_i32(a,uint32(j)+12)
if k!=0{goto B
}
C:t= *_i32(a,uint32(j)+32)
if t!=0{j=t
goto A
}
f:Fn12036(m,l1,8876177,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return 0
D:if f!=0{b=f
goto b
}
goto f
B:f= *_i32(a,uint32(k)+12)
L=int32(*_u8(a,uint32(k)))
if L!=1{goto D
}
if f!=0{b=f
goto b
}
goto C
a:return 0
g:w= *_i32(a,uint32(g)+8)
if w!=0{b=w
goto b
}
Fn12036(m,l1,8485924,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(g)+8)
return R
E:if g!=0{goto g
}
goto e
y:g= *_i32(a,uint32(n)+12)
O=int32(*_u8(a,uint32(n)))
if O!=1{goto E
}
if g!=0{goto g
}
goto z
u:z= *_i32(a,uint32(o)+16)
if z!=0{b=z
goto b
}
goto c
v:T=int32(*_u8(a,uint32(p)))
if T!=1{goto c
}
U= *_i32(a,uint32(p)+12)
if U!=0{goto c
}
goto w
j:D=20
W=Fn13678(m,l0+D,q,C+D,q)
a=m.M
if W!=0{X= *(*int32)(unsafe.Add(a,_consts[67]))
Y= *_i32(a,uint32(l0)+16)
d=Y
r=X
goto k
}
e=1
goto d
l:F=20
aa=Fn13678(m,l0+F,d,E+F,d)
a=m.M
if aa!=0{ab= *(*int32)(unsafe.Add(a,_consts[67]))
ac= *_i32(a,uint32(l0)+16)
h=ac
G=ab
goto m
}
e=2
goto d
n:e=0
goto d
o:J=0
goto p
}
func Fn12320(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,i,y,z,e,A,B,f,C,D,E,b,j,F int32
var G,c,H,I,J,k,K,L,l,n,o,N,g,p,O,d int32
var P,q,r,s,Q,h,R,t,S,u,T,U,V,W int32
var X int64
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
m.G0=x-32
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(l1)+32)
z= *_i32(a,uint32(l1)+8)
e=l0+z
A=int32(*_u8(a,uint32(e)+8))
if A==6{goto h
}
f=Fn13649(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if f!=0{b=f
j=f
goto d
}
D=int32(*_u8(a,uint32(l1)+27))
if D&6==0{goto b
}
E= *_i32(a,uint32(l1)+12)
r=0
s=E
i: *_i32(a,uint32(l0+s)+8)=r
b:Q= *_i32(a,uint32(l1)+8)
h=l0+Q
R=int32(*_u8(a,uint32(h)+9))
if R==0{goto e
}
t= *_i32(a,uint32(h))
S= *_i32(a,uint32(t))
u=S-1
*_i32(a,uint32(t))=u
if u!=0{goto e
}
T= *_i32(a,uint32(h))
Fn13802(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e:V= *_i32(a,uint32(l0))
W=m.G0
m.G0=W+32
return V+56
g:base.Wasm_trap_unreachable()
for{}
d:F= *_i32(a,uint32(i)+20)
G= *_i32(a,uint32(F)+24)
c=m.T0[G].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,j,y,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b==0{goto c
}
I=int32(*_u8(a,uint32(b)+4))
if I&64!=0{goto c
}
J= *_i32(a,uint32(b))
k=J-1
*_i32(a,uint32(b))=k
if k!=0{goto c
}
Fn11415(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c:L=int32(*_u8(a,uint32(l1)+27))
if L==0{goto b
}
if c==0{goto b
}
l= *_i32(a,uint32(c)+8)
if l&65280==0{d=c
goto f
}
if l&255==10{goto j
}
g=c
k:p= *_i32(a,uint32(g))
O= *_i32(a,uint32(p))
*_i32(a,uint32(p))=O+1
d=g
f:P= *_i32(a,uint32(d)+8)
q= *_i32(a,uint32(l1)+12)
X= *_i64(a,uint32(d))
*_i64(a,uint32(l0+q))=X
r=P
s=q
goto i
h:B= *_i32(a,uint32(e))
b=0
j=B
goto d
a:return 0
j:n= *_i32(a,uint32(c))
o=n+8
N=int32(*_u8(a,uint32(n)+17))
if N==0{d=o
goto f
}
g=o
goto k
}
func Fn12839(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,ae,af,h,u,e,ag,j,k,g,ah,ai,v,aj,ak,w int32
var o,x,al,y,z,A,B,f,C,D,l,E,F,G,H,p int32
var I,J,K,L,q,N,O,P,i,Q,R,S,am,an,n,T int32
var U,r,s,V,W,X,Y,Z,c,aa,d,ab,ac,t,ao,ap int32
var ad,aq int32
var ar,as,at int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+4)
ae= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=ae
af= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+32)=l0
h= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(h)+68)
*_i32(a,uint32(b))=u
*_i32(a,uint32(b)+8)=l0+af
e= *_i32(a,uint32(b)+28)
ag= *_i32(a,uint32(h)+20)
if uint32(ag)<uint32(e){goto d
}
an=int32(*_u8(a,uint32(h)+5))
if an&1!=0{goto a
}
*_i32(a,uint32(b))=u+e*28
a:n= *_i32(a,uint32(h)+60)
if uint32(n)<=uint32(e){goto b
}
T=b+e<<4+48
U=n-e
r=U&7
if r!=0{goto e
}
Y=T
Z=U
f:if 4294967288<uint32(e-n){goto b
}
c=Y
aa=Z
g:d=0
*_i32(a,uint32(c+120))=d
*_i32(a,uint32(c+104))=d
*_i32(a,uint32(c+88))=d
*_i32(a,uint32(c+72))=d
*_i32(a,uint32(c+56))=d
*_i32(a,uint32(c+40))=d
*_i32(a,uint32(c+24))=d
ab=8
*_i32(a,uint32(c+ab))=d
ac=aa-ab
if ac!=0{c=c+128
aa=ac
goto g
}
b:t= *_i32(a,uint32(h)+36)
if t&1!=0{goto h
}
ad=t
i: *(*int32)(unsafe.Add(a,_consts[55]))=b
*_i32(a,uint32(b)+40)=ad
aq= *_i32(a,uint32(b))
return aq|1
d:j= *_i32(a,uint32(b)+28)
k= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(k)+20)
ah=int32(*_u8(a,uint32(k)+5))
if ah&1==0{goto j
}
k:v=j<<4
aj= *_i32(a,uint32(k)+44)
ak= *_i32(a,uint32(k)+60)
w=aj+ak
if g==w{goto l
}
z=b+v
A=(w-g)<<4
if g+1==j{goto m
}
B=j-g
f=z
C=0
D=B& -2
n:l=f+A
E=40
F=f+E
G= *_i32(a,uint32(F))
*_i32(a,uint32(l+E))=G
H=0
*_i32(a,uint32(F))=H
p=32
ar= *_i64(a,uint32(f+p))
*_i64(a,uint32(l+p))=ar
I=24
J=f+I
K= *_i32(a,uint32(J))
*_i32(a,uint32(l+I))=K
L=16
as= *_i64(a,uint32(f+L))
*_i64(a,uint32(l+L))=as
*_i32(a,uint32(J))=H
q=K|(C|G)
N=f-p
O=D-2
if O!=0{f=N
C=q
D=O
goto n
}
if B&1==0{S=q
goto o
}
P=q
i=N+32
p:Q=A+i
R= *_i32(a,uint32(i)+8)
*_i32(a,uint32(Q)+8)=R
at= *_i64(a,uint32(i))
*_i64(a,uint32(Q))=at
*_i32(a,uint32(i)+8)=0
S=P|R
o:if S&65280==0{goto c
}
q:am= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=am|524288
c:goto a
j:ai= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ai+g*28
goto k
l:o=b+v+41
x=g-j
r:al=int32(*_u8(a,uint32(o)))
if al!=0{goto q
}
y=x+1
if y!=0{o=o-16
x=y
goto r
}
goto c
m:P=0
i=z+32
goto p
e:s=T
V=r
s: *_i32(a,uint32(s+8))=0
W=s+16
X=V-1
if X!=0{s=W
V=X
goto s
}
Y=W
Z=n-e-r
goto f
h:ao= *(*int32)(unsafe.Add(a,_consts[14]))
ap= *_i32(a,uint32(ao+t))
ad=ap
goto i
}
func Fn12971(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,f,B,j,C,D,E,k,F,l,n,o,p,G,b,q int32
var c,H,r,I,g,J,K,L,N,O,h,s,P,Q,d,R int32
var S,t,u,v,T,i,w,U,e,V,x,y,z,W int32
var X int64
A=m.G0
f=A-16
m.G0=f
*_i32(a,uint32(l0))=l1
B= *_i32(a,uint32(l1)+16)
j=B& -4
C=int32(*_u8(a,uint32(l1)+25))
if C!=1{goto b
}
D=int32(*_u8(a,uint32(l1)+26))
switch D{case 0:goto h
case 1:goto c
default:}
b:o=f+12
p=Fn12088(m,o,j,5,l1,l0)
a=m.M
G=m.ExcPending
if G!=0{goto d
}
if p!=0{b=p
q=o
goto e
}
d=28089048
a:R= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+R))=d
S= *_i32(a,uint32(l1)+12)
y=S
z=12
i: *_i32(a,uint32(l0+y)+8)=z
W= *_i32(a,uint32(l0))
m.G0=f+16
return W+28
j:t= *_i32(a,uint32(b)+8)
if t&65280==0{e=b
goto f
}
if t&255==10{goto k
}
i=b
l:w= *_i32(a,uint32(i))
U= *_i32(a,uint32(w))
*_i32(a,uint32(w))=U+1
e=i
f:V= *_i32(a,uint32(e)+8)
x= *_i32(a,uint32(l1)+12)
X= *_i64(a,uint32(e))
*_i64(a,uint32(l0+x))=X
y=x
z=V
goto i
e:c= *_i32(a,uint32(q))
H=int32(*_u8(a,uint32(c)+5))
if H&28==0{goto m
}
r= *(*int32)(unsafe.Add(a,_consts[68]))
if r==0{goto n
}
g=r
o:J= *_i32(a,uint32(c)+20)
if g==J{goto p
}
K=int32(*_u8(a,uint32(c)+5))
if K&8==0{goto q
}
L= *_i32(a,uint32(c)+32)
N= *_i32(a,uint32(L)+20)
O=Fn13547(m,N,g)
a=m.M
h=O
g:if h!=0{goto r
}
s=28089048
P=int32(*_u8(a,uint32(b)+8))
switch P{case 0:d=s
goto a
default:case 8:goto j
}
Fn12056(m,c,8411317)
a=m.M
Q=m.ExcPending
if Q!=0{goto d
}
d=s
goto a
c:F= *_i32(a,uint32(l0)+40)
l=F+j
n= *_i32(a,uint32(l+4))
if n==0{goto b
}
b=n
q=l+8
goto e
h:E= *_i32(a,uint32(l1)+8)
k=1
if uint32(k)<uint32(E&15-k){goto b
}
goto c
d:return 0
m:d=b
goto a
n:I=Fn12017(m)
a=m.M
g=I
goto o
p:h=1
goto g
q:h=0
goto g
r:d=b
goto a
k:u= *_i32(a,uint32(b))
v=u+8
T=int32(*_u8(a,uint32(u)+17))
if T==0{e=v
goto f
}
i=v
goto l
}
func Fn13290(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,G,q,H,r int64
var I,s,J,K,f,L,t,g,u,c,d,h,N,i,j,k int32
var v,w,x,l,y,n,z,o,A,O,P,Q,R,S,T,U int32
var V,W,B,p,X,C,D,b,Y,E,Z,e int32
_,_,_=J,O,S
F= *_i64(a,uint32(l1)+8)
if F==0{goto g
}
h:s= *_i32(a,uint32(l0)+8)
if s&12!=0{goto i
}
f= *_i32(a,uint32(l0)+16)
L= *_i32(a,uint32(l0)+12)
q= *_i64(a,uint32(l1)+8)
t= *_i32(a,uint32(f+(L|base.I32_wrap_i64(q))<<2))
if t== -1{goto a
}
g=t+f
u= *_i32(a,uint32(g)+24)
if u==l1{e=g
goto b
}
c=g
d=u
j:H= *_i64(a,uint32(c)+16)
if H!=q{goto c
}
if d==0{goto c
}
h= *_i32(a,uint32(d)+16)
N= *_i32(a,uint32(l1)+16)
if h!=N{goto c
}
i=0
if h==i{n=i
goto e
}
j=d+20
k=l1+20
v=h
k:w=int32(*_u8(a,uint32(j)))
x=int32(*_u8(a,uint32(k)))
if w==x{goto l
}
n=w-x
e:if n==0{e=c
goto b
}
c:z= *_i32(a,uint32(c)+12)
if z== -1{goto a
}
o=z+f
A= *_i32(a,uint32(o)+24)
if A!=l1{c=o
d=A
goto j
}
e=o
b:return e
g:I= *_i32(a,uint32(l1)+16)
G=Fn13773(m,l1+20,I)
a=m.M
*_i64(a,uint32(l1)+8)=G
goto h
d:U=int32(*_u8(a,uint32(l1)+4))
if U&64==0{goto m
}
n:B= *_i32(a,uint32(l0)+20)
p=1
*_i32(a,uint32(l0)+20)=B+p
X= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=X+p
C= *_i32(a,uint32(l0)+16)
D=B<<5
b=C+D
Y= *_i32(a,uint32(l0)+12)
r= *_i64(a,uint32(l1)+8)
E=C+(Y|base.I32_wrap_i64(r))<<2
Z= *_i32(a,uint32(E))
*_i32(a,uint32(b)+12)=Z
*_i32(a,uint32(E))=D
*_i32(a,uint32(b)+24)=l1
*_i64(a,uint32(b)+16)=r
*_i32(a,uint32(b)+8)=p
e=b
goto b
a:Q= *_i32(a,uint32(l0)+20)
R= *_i32(a,uint32(l0)+28)
if uint32(Q)<uint32(R){goto d
}
S=Fn13288(m,l0,0)
a=m.M
T=m.ExcPending
if T!=0{goto f
}
goto d
o:O=Fn13267(m,l0,0)
a=m.M
P=m.ExcPending
if P!=0{goto f
}
goto a
i:if s&8==0{goto o
}
J=Fn13266(m,l0,0)
a=m.M
K=m.ExcPending
if K==0{goto d
}
f:return 0
l:l=1
y=v-l
if y!=0{j=j+l
k=k+l
v=y
goto k
}
n=i
goto e
m:V= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=V+1
W= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=W& -17
goto n
}
func Fn13383(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var F,b,c,G,d,H,g,k,l,I,e,n,J,K,o,p int32
var h,L,N,O,q,r,P,i,s,t,Q,f,u,R,j,S int32
var v,T,U,w,x,y,z,V,W,X,A,B,Y,C,Z,aa int32
var ab,D,E,ac,ad,ae int32
F=m.G0
b=F-48
m.G0=b
c=Fn13386(m,l2,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=Fn13386(m,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if l4!=1{goto f
}
i= *_i32(a,uint32(l0)+32)
s=20
if i==0{goto d
}
t= *_i32(a,uint32(i)+20)
if t==0{goto d
}
Q= *_i32(a,uint32(i)+16)
f=Q
u=t<<4
g:R=int32(*_u8(a,uint32(f+8)))
if R==0{goto b
}
j= *_i32(a,uint32(f))
S= *_i32(a,uint32(j)+20)
if S!=0{goto b
}
v= *_i32(a,uint32(j)+4)
T= *_i32(a,uint32(v)+16)
if T!=s{goto b
}
U=Fn37983(m,v+20,8962666,s)
a=m.M
if U==0{y=j
goto h
}
b:w=16
x=u-w
if x!=0{f=f+w
u=x
goto g
}
d:y=0
h:if y!=0{goto c
}
z=0
V=int32(*_u8(a,uint32(l0)))
if V==2{goto i
}
A=z
B=z
j: *_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=d
Fn13867(m,8192,B,A,8992947,b+32)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c:Fn11415(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn11415(m,c)
a=m.M
ae=m.ExcPending
if ae==0{m.G0=b+48
return
}
a:return
k:C=0
Z=int32(*_u8(a,uint32(l0)))
if Z==2{goto l
}
D=C
E=C
m: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=d
Fn13867(m,64,E,D,9202866,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
f:if l4!= -1{goto k
}
g=0
k= *(*int32)(unsafe.Add(a,_consts[69]))
l= *_i32(a,uint32(k)+20)
if l==g{h=g
goto e
}
I= *_i32(a,uint32(k)+16)
e=I+24
n=l<<5
n:J=int32(*_u8(a,uint32(e-16)))
if J!=0{goto o
}
o=32
p=n-o
if p!=0{e=e+o
n=p
goto n
}
h=0
e:L=int32(*_u8(a,uint32(l0)))
if L==2{goto p
}
q=g
r=0
q: *_i32(a,uint32(b)+24)=h
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=d
Fn13867(m,64,q,r,8953699,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
o:K= *_i32(a,uint32(e))
h=K
goto e
p:N= *_i32(a,uint32(l0)+108)
O= *_i32(a,uint32(l0)+104)
q=O
r=N
goto q
i:W= *_i32(a,uint32(l0)+104)
X= *_i32(a,uint32(l0)+108)
A=X
B=W
goto j
l:aa= *_i32(a,uint32(l0)+104)
ab= *_i32(a,uint32(l0)+108)
D=ab
E=aa
goto m
}
func Fn13716(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,b,o,C,D,p,q,E,F,G,r,e,H,s,f,t int32
var u,v,g,I,h,i,j,w,x,y,k,z,l,c int32
var d,J,K,L,N int64
var O,P,Q,R,n,A float64
B=m.G0
b=B-48
m.G0=b
d=0
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
o=l0+20
C=int32(*_i8(a,uint32(l0)+20))
if 57<C{goto b
}
D= *_i32(a,uint32(l0)+16)
p=0
q=Fn13637(m,o,D,b+32,b+16,p,b+44,p)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
if q==0{goto b
}
F=int32(*_i8(a,uint32(l1)+20))
if 57<F{goto b
}
G= *_i32(a,uint32(l1)+16)
r=0
e=Fn13637(m,l1+20,G,b+24,b+8,r,b+40,r)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
if e==0{goto b
}
s= *_i32(a,uint32(b)+40)
f= *_i32(a,uint32(b)+44)
if f==0{goto d
}
if s!=f{goto d
}
O= *_f64(a,uint32(b)+16)
P= *_f64(a,uint32(b)+8)
if base.F64_eq(base.F64_sub(O,P),float64(0))!=0{goto b
}
d:t=5
u=base.B2i32(q==t)
v=0
if base.B2i32(u==v)&base.B2i32(e!=t)==v{goto f
}
L= *_i64(a,uint32(b)+32)
N= *_i64(a,uint32(b)+24)
c=base.B2i32(L==N)
a:m.G0=b+48
return c
b:g= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(l1)+16)
if g!=I{c=0
goto a
}
h=0
if g==h{l=h
goto e
}
i=o
j=l1+20
w=g
g:x=int32(*_u8(a,uint32(i)))
y=int32(*_u8(a,uint32(j)))
if x==y{goto h
}
l=x-y
e:c=base.B2i32(l==0)
goto a
c:return 0
f:if u==0{goto i
}
if e!=5{goto j
}
n= *_f64(a,uint32(b)+16)
A= *_f64(a,uint32(b)+8)
if base.F64_eq(n,A)!=0{goto k
}
l:c=base.F64_eq(n,A)
goto a
i:if s!=0{c=0
goto a
}
Q= *_f64(a,uint32(b)+8)
J= *_i64(a,uint32(b)+32)
c=base.F64_eq(Q,base.F64_convert_i64_s(J))
goto a
j:if f!=0{c=0
goto a
}
R= *_f64(a,uint32(b)+16)
K= *_i64(a,uint32(b)+24)
c=base.F64_eq(R,base.F64_convert_i64_s(K))
goto a
k:if 18437736874454810623<uint64(base.I64_reinterpret_f64(n)<<1){goto b
}
goto l
h:k=1
z=w-k
if z!=0{i=i+k
j=j+k
w=z
goto g
}
l=h
goto e
}
func Fn14027(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var br,fg,h,bs,fh,bt,t,aw,fi,bu,bv,fj,ax,J,u,ay int32
var bw,bx,by,fk,bz,bA,bB,bC,bD,az,bE,bF,bG,bH,fl,bI int32
var aA,bJ,fm,aB,fn,fo,bK,bL,bM,fp,K,bN,fq,fr,fs,bO int32
var bP,bQ,ft,bR,n,b,fu,i,bS,aC,bT,fv,bU,L,v,bV int32
var fw,aD,bW,bX,bY,N,fx,bZ,b0,aE,b1,fy,b2,O,w,b3 int32
var fz,aF,b4,b5,b6,P,fA,b7,b8,aG,b9,fB,ca,Q,x,cb int32
var fC,aH,cc,cd,ce,R,fD,cf,aI,cg,fE,ch,ci,aJ,cj,aK int32
var ck,cl,fF,cm,f,k,aL,o,cn,co,cp,cq,aM,cr,cs,ct int32
var aN,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI int32
var S,T,aO,U,cJ,cK,fG,aP,cL,cM,y,V,W,aQ,cN,aR int32
var cO,cP,cQ,cR,cS,p,X,cT,c,fH,cU,fI,cV,fJ,cW,fK int32
var cX,fL,cY,fM,cZ,fN,c0,fO,fP,c1,c2,c3,c4,aS,c5,fQ int32
var c6,Y,z,c7,fR,aT,c8,c9,da,Z,fS,db,dc,aU,dd,fT int32
var de,aa,A,df,fU,aV,dg,dh,di,ab,fV,dj,dk,aW,dl,fW int32
var dm,ac,B,dn,fX,aX,do,dp,dq,ad,fY,dr,aY,ds,fZ,dt int32
var du,aZ,dv,a0,dw,f0,dx,dy,dz,f1,d,f2,j,dA,a1,dB int32
var f3,dC,ae,C,dD,f4,a2,dE,dF,dG,af,f5,dH,dI,a3,dJ int32
var f6,dK,ag,D,dL,f7,a4,dM,dN,dO,ah,f8,dP,dQ,a5,dR int32
var f9,dS,ai,E,dT,ga,a6,dU,dV,dW,aj,gb,dX,a7,dY,gc int32
var dZ,d0,a8,d1,a9,d2,d3,gd,d4,g,l,ba,q,d5,d6,d7 int32
var d8,bb,d9,ea,eb,bc,ec,ed,ee,ef,eg,eh,ei,ej,ek,el int32
var em,en,eo,ep,eq,ak,al,bd,am,er,es,ge,be,et,eu,F int32
var an,ao,bf,ev,bg,ew,ex,ey,ez,eA,r,ap,eB,e,gf,eC int32
var gg,eD,gh,eE,gi,eF,gj,eG,gk,eH,gl,eI,gm,gn,eJ,eK int32
var eL,eM,bh,eN,gp,eO,aq,G,eP,gq,bi,eQ,eR,eS,ar,gr int32
var eT,eU,bj,eV,gs,eW,as,H,eX,gt,bk,eY,eZ,e0,at,gu int32
var e1,e2,bl,e3,gv,e4,au,I,e5,gw,bm,e6,e7,e8,av,gx int32
var e9,bn,fa,gy,fb,fc,bo,fd,bp,fe,s,ff,bq int32
_,_,_,_,_,_,_,_,_,_,_,_=fw,fz,fC,fR,fU,fX,f4,f7,ga,gq,gt,gw
br=0
fg=m.G0
h=fg-128
m.G0=h
if l3==br{goto j
}
if l4==0{goto j
}
bs=0
base.MemoryFill(m,h,bs,int32(128))
*_u8(a,uint32(l0+l1))=uint8(bs)
if l2==3{goto u
}
if l1<=0{s=br
goto e
}
fj=Fn37997(m,l0)
a=m.M
ax=Fn37984(m,l0,58,fj+1)
a=m.M
if ax==0{goto v
}
J=ax+1
k:u=J+1
ay=int32(*_i8(a,uint32(J)))
bw=ay&255
if bw==32{J=u
goto k
}
if 4294967290<uint32(ay-14){J=u
goto k
}
bx=1
switch bw-43{case 0:by=bx
goto l
default:case 2:goto w
}
bz=u-1
bA=ay
bB=bx
x:bC=0
bD=bA-48
if uint32(bD)<=9{goto y
}
aA=bC
z:if bB!=0{goto A
}
bJ=aA
B:fm=0
*_u8(a,uint32(ax))=uint8(fm)
aB=bJ
C:fn=int32(*_u8(a,uint32(l0)))
if fn==91{goto D
}
f0=1
*_u16(a,uint32(h))=uint16(f0)
dx=65535
dy=aB&dx
dz=8
f1=(dy<<(uint(dz)%32)|int32(uint32(dy)>>(uint(dz)%32)))&dx
*_u16(a,uint32(h)+2)=uint16(f1)
d=h|4
f2=m.G0
j=f2-16
switch int32(0){case 0:goto E
case 1:goto F
default:}
*(*int32)(unsafe.Add(a,_consts[32]))=5
c:s=16
e:ff= *_i32(a,uint32(l4))
if uint32(s)<uint32(ff){goto G
}
bq=ff
H:if bq!=0{goto I
}
J: *_i32(a,uint32(l4))=s
j:m.G0=h+128
return
u:fh=3
*_u16(a,uint32(h))=uint16(fh)
bt=108
if bt<=l1{goto K
}
t=l1
L:if t!=0{goto M
}
N:aw=t+2
if l1<=0{s=aw
goto e
}
fi=int32(*_u8(a,uint32(l0)))
if fi!=0{goto O
}
bu=aw
P:if uint32(l1)<108{goto Q
}
bv=aw
R:s=bv
goto e
K:t=bt
goto L
M:base.MemoryCopy(m,h|2,l0,t)
goto N
O:bu=t+3
goto P
Q:bv=bu
goto R
v:aB=0
goto C
l:fk=int32(*_i8(a,uint32(u)))
bz=u
bA=fk
bB=by
goto x
w:by=0
goto l
y:az=bz+1
bE=bD
bF=bC
S:bG=10
bH=bF*bG-bE
fl=int32(*_i8(a,uint32(az)))
bI=fl-48
if uint32(bI)<uint32(bG){az=az+1
bE=bI
bF=bH
goto S
}
aA=bH
goto z
A:bJ=0-aA
goto B
D:fo=Fn37997(m,l0)
a=m.M
bK=0
*_u8(a,uint32(fo+l0-1))=uint8(bK)
bL=37
bM=Fn37989(m,l0,bL)
a=m.M
fp=int32(*_u8(a,uint32(bM)))
if fp==bL{goto T
}
K=bK
U:if K!=0{goto V
}
W:fs=2
*_u16(a,uint32(h))=uint16(fs)
bO=65535
bP=aB&bO
bQ=8
ft=(bP<<(uint(bQ)%32)|int32(uint32(bP)>>(uint(bQ)%32)))&bO
*_u16(a,uint32(h)+2)=uint16(ft)
bR=1
n=l0+bR
b=h|8
fu=m.G0
i=fu-16
switch bR{case 0:goto X
case 1:goto Y
default:}
*(*int32)(unsafe.Add(a,_consts[32]))=5
d:s=32
goto e
T:K=bM
goto U
V:bN=0
*_u8(a,uint32(K))=uint8(bN)
fq=Fn37980(m,K+1,bN,10)
a=m.M
fr=m.ExcPending
if fr==0{*_i32(a,uint32(h)+24)=fq
goto W
}
return
a:goto d
Y:cl=int32(*_u8(a,uint32(n)))
if cl==58{goto Z
}
cm=n
aa:f=0
k=cm
aL=cl
o= -1
ab:cn=0
if base.B2i32(aL&255==58)&base.B2i32(o<cn)==cn{goto ac
}
aN=1
cu=0
*_u16(a,uint32(i|f&7<<(uint(aN)%32)))=uint16(cu)
cv=k+aN
cw=int32(*_u8(a,uint32(k)+1))
if cw==cu{goto ad
}
if f!=7{c1=cw
c2=cv
c3=f
goto m
}
ae:goto d
X:bS=int32(*_i8(a,uint32(n)))
aC=bS-48
if 9<uint32(aC){goto a
}
bT=int32(*_i8(a,uint32(n)+1))
if 9<uint32(bT-48){goto af
}
if bS==48{goto a
}
fv=int32(*_i8(a,uint32(n)+2))
bU=48
L=fv-bU
v=10
bV=aC*v+bT-bU
fw=base.B2i32(uint32(L)<uint32(v))
if uint32(L)<uint32(v){goto ag
}
aD=bV
ah:if 255<uint32(aD){goto a
}
if uint32(L)<uint32(v){goto ai
}
bW=2
aj:bX=aD
bY=bW
ak: *_u8(a,uint32(b))=uint8(bX)
N=n+bY
fx=int32(*_u8(a,uint32(N)))
if fx!=46{goto a
}
bZ=N+1
b0=int32(*_i8(a,uint32(bZ)))
aE=b0-48
if 9<uint32(aE){goto a
}
b1=int32(*_i8(a,uint32(N)+2))
if 9<uint32(b1-48){goto al
}
if b0==48{goto a
}
fy=int32(*_i8(a,uint32(N)+3))
b2=48
O=fy-b2
w=10
b3=aE*w+b1-b2
fz=base.B2i32(uint32(O)<uint32(w))
if uint32(O)<uint32(w){goto am
}
aF=b3
an:if 255<uint32(aF){goto a
}
if uint32(O)<uint32(w){goto ao
}
b4=2
ap:b5=aF
b6=b4
aq: *_u8(a,uint32(b)+1)=uint8(b5)
P=b6+bZ
fA=int32(*_u8(a,uint32(P)))
if fA!=46{goto a
}
b7=P+1
b8=int32(*_i8(a,uint32(b7)))
aG=b8-48
if 9<uint32(aG){goto a
}
b9=int32(*_i8(a,uint32(P)+2))
if 9<uint32(b9-48){goto ar
}
if b8==48{goto a
}
fB=int32(*_i8(a,uint32(P)+3))
ca=48
Q=fB-ca
x=10
cb=aG*x+b9-ca
fC=base.B2i32(uint32(Q)<uint32(x))
if uint32(Q)<uint32(x){goto as
}
aH=cb
at:if 255<uint32(aH){goto a
}
if uint32(Q)<uint32(x){goto au
}
cc=2
av:cd=aH
ce=cc
aw: *_u8(a,uint32(b)+2)=uint8(cd)
R=ce+b7
fD=int32(*_u8(a,uint32(R)))
if fD!=46{goto a
}
cf=int32(*_i8(a,uint32(R+1)))
aI=cf-48
if 9<uint32(aI){goto a
}
cg=int32(*_i8(a,uint32(R)+2))
if uint32(cg-48)<=9{goto ax
}
ck=aI
ay: *_u8(a,uint32(b)+3)=uint8(ck)
goto d
af:bX=aC
bY=1
goto ak
ag:aD=L+bV*v
goto ah
ai:bW=3
goto aj
al:b5=aE
b6=1
goto aq
am:aF=O+b3*w
goto an
ao:b4=3
goto ap
ar:cd=aG
ce=1
goto aw
as:aH=Q+cb*x
goto at
au:cc=3
goto av
ax:if cf==48{goto a
}
fE=int32(*_i8(a,uint32(R)+3))
ch=48
ci=fE-ch
aJ=10
cj=aI*aJ+cg-ch
if uint32(ci)<uint32(aJ){goto az
}
aK=cj
aA:if 255<uint32(aK){goto a
}
ck=aK
goto ay
az:aK=ci+cj*aJ
goto aA
Z:fF=int32(*_u8(a,uint32(n)+1))
if fF!=58{goto d
}
cm=l0+2
goto aa
aB:c4=int32(*_i8(a,uint32(p)))
aS=c4-48
if 9<uint32(aS){goto a
}
c5=int32(*_i8(a,uint32(p)+1))
if 9<uint32(c5-48){goto aC
}
if c4==48{goto a
}
fQ=int32(*_i8(a,uint32(p)+2))
c6=48
Y=fQ-c6
z=10
c7=aS*z+c5-c6
fR=base.B2i32(uint32(Y)<uint32(z))
if uint32(Y)<uint32(z){goto aD
}
aT=c7
aE:if 255<uint32(aT){goto a
}
if uint32(Y)<uint32(z){goto aF
}
c8=2
aG:c9=aT
da=c8
aH: *_u8(a,uint32(b)+12)=uint8(c9)
Z=p+da
fS=int32(*_u8(a,uint32(Z)))
if fS!=46{goto a
}
db=Z+1
dc=int32(*_i8(a,uint32(db)))
aU=dc-48
if 9<uint32(aU){goto a
}
dd=int32(*_i8(a,uint32(Z)+2))
if 9<uint32(dd-48){goto aI
}
if dc==48{goto a
}
fT=int32(*_i8(a,uint32(Z)+3))
de=48
aa=fT-de
A=10
df=aU*A+dd-de
fU=base.B2i32(uint32(aa)<uint32(A))
if uint32(aa)<uint32(A){goto aJ
}
aV=df
aK:if 255<uint32(aV){goto a
}
if uint32(aa)<uint32(A){goto aL
}
dg=2
aM:dh=aV
di=dg
aN: *_u8(a,uint32(b)+13)=uint8(dh)
ab=di+db
fV=int32(*_u8(a,uint32(ab)))
if fV!=46{goto a
}
dj=ab+1
dk=int32(*_i8(a,uint32(dj)))
aW=dk-48
if 9<uint32(aW){goto a
}
dl=int32(*_i8(a,uint32(ab)+2))
if 9<uint32(dl-48){goto aO
}
if dk==48{goto a
}
fW=int32(*_i8(a,uint32(ab)+3))
dm=48
ac=fW-dm
B=10
dn=aW*B+dl-dm
fX=base.B2i32(uint32(ac)<uint32(B))
if uint32(ac)<uint32(B){goto aP
}
aX=dn
aQ:if 255<uint32(aX){goto a
}
if uint32(ac)<uint32(B){goto aR
}
do=2
aS:dp=aX
dq=do
aT: *_u8(a,uint32(b)+14)=uint8(dp)
ad=dq+dj
fY=int32(*_u8(a,uint32(ad)))
if fY!=46{goto a
}
dr=int32(*_i8(a,uint32(ad+1)))
aY=dr-48
if 9<uint32(aY){goto a
}
ds=int32(*_i8(a,uint32(ad)+2))
if uint32(ds-48)<=9{goto aU
}
dw=aY
aV: *_u8(a,uint32(b)+15)=uint8(dw)
goto a
m:f=f+1
k=c2
aL=c1
o=c3
goto ab
aW:fP=int32(*_u8(a,uint32(aO)+1))
c1=fP
c2=aO+1
c3=o
goto m
f:cT=int32(*_u16(a,uint32(i)))
c=8
fH=cT<<(uint(c)%32)|int32(uint32(cT)>>(uint(c)%32))
*_u16(a,uint32(b))=uint16(fH)
cU=int32(*_u16(a,uint32(i)+2))
fI=cU<<(uint(c)%32)|int32(uint32(cU)>>(uint(c)%32))
*_u16(a,uint32(b)+2)=uint16(fI)
cV=int32(*_u16(a,uint32(i)+4))
fJ=cV<<(uint(c)%32)|int32(uint32(cV)>>(uint(c)%32))
*_u16(a,uint32(b)+4)=uint16(fJ)
cW=int32(*_u16(a,uint32(i)+6))
fK=cW<<(uint(c)%32)|int32(uint32(cW)>>(uint(c)%32))
*_u16(a,uint32(b)+6)=uint16(fK)
cX=int32(*_u16(a,uint32(i)+8))
fL=cX<<(uint(c)%32)|int32(uint32(cX)>>(uint(c)%32))
*_u16(a,uint32(b)+8)=uint16(fL)
cY=int32(*_u16(a,uint32(i)+10))
fM=cY<<(uint(c)%32)|int32(uint32(cY)>>(uint(c)%32))
*_u16(a,uint32(b)+10)=uint16(fM)
cZ=int32(*_u16(a,uint32(i)+12))
fN=cZ<<(uint(c)%32)|int32(uint32(cZ)>>(uint(c)%32))
*_u16(a,uint32(b)+12)=uint16(fN)
c0=int32(*_u16(a,uint32(i)+14))
fO=c0<<(uint(c)%32)|int32(uint32(c0)>>(uint(c)%32))
*_u16(a,uint32(b)+14)=uint16(fO)
if X==0{goto aB
}
goto d
n:cN=1
aR=i+aQ<<(uint(cN)%32)
cO=(y-aQ)<<(uint(cN)%32)+2
if cO!=0{goto aX
}
aY:if 6<y{p=V
X=W
goto f
}
cP=1
cQ=7-y
if cQ<=cP{goto aZ
}
cR=cQ
a0:cS=cR<<1
if cS==0{p=V
X=W
goto f
}
base.MemoryFill(m,aR,int32(0),cS)
p=V
X=W
goto f
g: *_u16(a,uint32(i|f&7<<1))=uint16(S)
aO=k+T
U=int32(*_u8(a,uint32(aO)))
if U==0{goto a1
}
if f==7{goto a
}
if U==58{goto aW
}
if U!=46{goto a
}
if base.B2i32(o<0)&base.B2i32(uint32(f)<=5)!=0{goto a
}
cJ=1
cK=f+cJ
fG=0
*_u16(a,uint32(i|cK&7<<(uint(cJ)%32)))=uint16(fG)
aP=cK
o:cL=0
cM=base.B2i32(U==cL)
if o<cL{p=k
X=cM
goto f
}
y=aP
V=k
W=cM
aQ=o
goto n
p:cy=4
cz=cx+aM<<(uint(cy)%32)
cA=int32(*_i8(a,uint32(k)+2))
cB=cA-48
if 10<=uint32(cB){goto a2
}
cD=cB
a3:cE=cz<<(uint(cy)%32)+cD
cF=int32(*_i8(a,uint32(k)+3))
cG=cF-48
if 10<=uint32(cG){goto a4
}
cI=cG
a5:S=cE<<4+cI
T=4
goto g
a6:cx=ct-87
goto p
ac:co=base.I32_extend8_s(aL)
cp=co-48
if 10<=uint32(cp){goto a7
}
aM=cp
a8:cr=int32(*_i8(a,uint32(k)+1))
cs=cr-48
if uint32(cs)<10{cx=cs
goto p
}
ct=cr|32
if uint32(ct-97)<=5{goto a6
}
S=aM
T=1
goto g
a7:cq=co|32
if 5<uint32(cq-97){goto ae
}
aM=cq-87
goto a8
ad:y=f
V=cv
W=aN
aQ=f
goto n
a9:S=cE
T=3
goto g
ba:S=cz
T=2
goto g
a2:cC=cA|32
if 5<uint32(cC-97){goto ba
}
cD=cC-87
goto a3
a4:cH=cF|32
if 5<uint32(cH-97){goto a9
}
cI=cH-87
goto a5
a1:if 0<=o{aP=f
goto o
}
if f==7{aP=f
goto o
}
goto d
aX:base.MemoryCopy(m,aR-y<<1+14,aR,cO)
goto aY
aZ:cR=cP
goto a0
aC:c9=aS
da=1
goto aH
aD:aT=Y+c7*z
goto aE
aF:c8=3
goto aG
aI:dh=aU
di=1
goto aN
aJ:aV=aa+df*A
goto aK
aL:dg=3
goto aM
aO:dp=aW
dq=1
goto aT
aP:aX=ac+dn*B
goto aQ
aR:do=3
goto aS
aU:if dr==48{goto a
}
fZ=int32(*_i8(a,uint32(ad)+3))
dt=48
du=fZ-dt
aZ=10
dv=aY*aZ+ds-dt
if uint32(du)<uint32(aZ){goto bb
}
a0=dv
bc:if 255<uint32(a0){goto a
}
dw=a0
goto aV
bb:a0=du+dv*aZ
goto bc
b:goto c
F:d3=int32(*_u8(a,uint32(l0)))
if d3==58{goto bd
}
d4=l0
be:g=0
l=d4
ba=d3
q= -1
bf:d5=0
if base.B2i32(ba&255==58)&base.B2i32(q<d5)==d5{goto bg
}
bc=1
ec=0
*_u16(a,uint32(j|g&7<<(uint(bc)%32)))=uint16(ec)
ed=l+bc
ee=int32(*_u8(a,uint32(l)+1))
if ee==ec{goto bh
}
if g!=7{eJ=ee
eK=ed
eL=g
goto q
}
bi:goto c
E:dA=int32(*_i8(a,uint32(l0)))
a1=dA-48
if 9<uint32(a1){goto b
}
dB=int32(*_i8(a,uint32(l0)+1))
if 9<uint32(dB-48){goto bj
}
if dA==48{goto b
}
f3=int32(*_i8(a,uint32(l0)+2))
dC=48
ae=f3-dC
C=10
dD=a1*C+dB-dC
f4=base.B2i32(uint32(ae)<uint32(C))
if uint32(ae)<uint32(C){goto bk
}
a2=dD
bl:if 255<uint32(a2){goto b
}
if uint32(ae)<uint32(C){goto bm
}
dE=2
bn:dF=a2
dG=dE
bo: *_u8(a,uint32(d))=uint8(dF)
af=l0+dG
f5=int32(*_u8(a,uint32(af)))
if f5!=46{goto b
}
dH=af+1
dI=int32(*_i8(a,uint32(dH)))
a3=dI-48
if 9<uint32(a3){goto b
}
dJ=int32(*_i8(a,uint32(af)+2))
if 9<uint32(dJ-48){goto bp
}
if dI==48{goto b
}
f6=int32(*_i8(a,uint32(af)+3))
dK=48
ag=f6-dK
D=10
dL=a3*D+dJ-dK
f7=base.B2i32(uint32(ag)<uint32(D))
if uint32(ag)<uint32(D){goto bq
}
a4=dL
br:if 255<uint32(a4){goto b
}
if uint32(ag)<uint32(D){goto bs
}
dM=2
bt:dN=a4
dO=dM
bu: *_u8(a,uint32(d)+1)=uint8(dN)
ah=dO+dH
f8=int32(*_u8(a,uint32(ah)))
if f8!=46{goto b
}
dP=ah+1
dQ=int32(*_i8(a,uint32(dP)))
a5=dQ-48
if 9<uint32(a5){goto b
}
dR=int32(*_i8(a,uint32(ah)+2))
if 9<uint32(dR-48){goto bv
}
if dQ==48{goto b
}
f9=int32(*_i8(a,uint32(ah)+3))
dS=48
ai=f9-dS
E=10
dT=a5*E+dR-dS
ga=base.B2i32(uint32(ai)<uint32(E))
if uint32(ai)<uint32(E){goto bw
}
a6=dT
bx:if 255<uint32(a6){goto b
}
if uint32(ai)<uint32(E){goto by
}
dU=2
bz:dV=a6
dW=dU
bA: *_u8(a,uint32(d)+2)=uint8(dV)
aj=dW+dP
gb=int32(*_u8(a,uint32(aj)))
if gb!=46{goto b
}
dX=int32(*_i8(a,uint32(aj+1)))
a7=dX-48
if 9<uint32(a7){goto b
}
dY=int32(*_i8(a,uint32(aj)+2))
if uint32(dY-48)<=9{goto bB
}
d2=a7
bC: *_u8(a,uint32(d)+3)=uint8(d2)
goto c
bj:dF=a1
dG=1
goto bo
bk:a2=ae+dD*C
goto bl
bm:dE=3
goto bn
bp:dN=a3
dO=1
goto bu
bq:a4=ag+dL*D
goto br
bs:dM=3
goto bt
bv:dV=a5
dW=1
goto bA
bw:a6=ai+dT*E
goto bx
by:dU=3
goto bz
bB:if dX==48{goto b
}
gc=int32(*_i8(a,uint32(aj)+3))
dZ=48
d0=gc-dZ
a8=10
d1=a7*a8+dY-dZ
if uint32(d0)<uint32(a8){goto bD
}
a9=d1
bE:if 255<uint32(a9){goto b
}
d2=a9
goto bC
bD:a9=d0+d1*a8
goto bE
bd:gd=int32(*_u8(a,uint32(l0)+1))
if gd!=58{goto c
}
d4=l0+1
goto be
bF:eM=int32(*_i8(a,uint32(r)))
bh=eM-48
if 9<uint32(bh){goto b
}
eN=int32(*_i8(a,uint32(r)+1))
if 9<uint32(eN-48){goto bG
}
if eM==48{goto b
}
gp=int32(*_i8(a,uint32(r)+2))
eO=48
aq=gp-eO
G=10
eP=bh*G+eN-eO
gq=base.B2i32(uint32(aq)<uint32(G))
if uint32(aq)<uint32(G){goto bH
}
bi=eP
bI:if 255<uint32(bi){goto b
}
if uint32(aq)<uint32(G){goto bJ
}
eQ=2
bK:eR=bi
eS=eQ
bL: *_u8(a,uint32(d)+12)=uint8(eR)
ar=r+eS
gr=int32(*_u8(a,uint32(ar)))
if gr!=46{goto b
}
eT=ar+1
eU=int32(*_i8(a,uint32(eT)))
bj=eU-48
if 9<uint32(bj){goto b
}
eV=int32(*_i8(a,uint32(ar)+2))
if 9<uint32(eV-48){goto bM
}
if eU==48{goto b
}
gs=int32(*_i8(a,uint32(ar)+3))
eW=48
as=gs-eW
H=10
eX=bj*H+eV-eW
gt=base.B2i32(uint32(as)<uint32(H))
if uint32(as)<uint32(H){goto bN
}
bk=eX
bO:if 255<uint32(bk){goto b
}
if uint32(as)<uint32(H){goto bP
}
eY=2
bQ:eZ=bk
e0=eY
bR: *_u8(a,uint32(d)+13)=uint8(eZ)
at=e0+eT
gu=int32(*_u8(a,uint32(at)))
if gu!=46{goto b
}
e1=at+1
e2=int32(*_i8(a,uint32(e1)))
bl=e2-48
if 9<uint32(bl){goto b
}
e3=int32(*_i8(a,uint32(at)+2))
if 9<uint32(e3-48){goto bS
}
if e2==48{goto b
}
gv=int32(*_i8(a,uint32(at)+3))
e4=48
au=gv-e4
I=10
e5=bl*I+e3-e4
gw=base.B2i32(uint32(au)<uint32(I))
if uint32(au)<uint32(I){goto bT
}
bm=e5
bU:if 255<uint32(bm){goto b
}
if uint32(au)<uint32(I){goto bV
}
e6=2
bW:e7=bm
e8=e6
bX: *_u8(a,uint32(d)+14)=uint8(e7)
av=e8+e1
gx=int32(*_u8(a,uint32(av)))
if gx!=46{goto b
}
e9=int32(*_i8(a,uint32(av+1)))
bn=e9-48
if 9<uint32(bn){goto b
}
fa=int32(*_i8(a,uint32(av)+2))
if uint32(fa-48)<=9{goto bY
}
fe=bn
bZ: *_u8(a,uint32(d)+15)=uint8(fe)
goto b
q:g=g+1
l=eK
ba=eJ
q=eL
goto bf
b0:gn=int32(*_u8(a,uint32(bd)+1))
eJ=gn
eK=bd+1
eL=q
goto q
h:eB=int32(*_u16(a,uint32(j)))
e=8
gf=eB<<(uint(e)%32)|int32(uint32(eB)>>(uint(e)%32))
*_u16(a,uint32(d))=uint16(gf)
eC=int32(*_u16(a,uint32(j)+2))
gg=eC<<(uint(e)%32)|int32(uint32(eC)>>(uint(e)%32))
*_u16(a,uint32(d)+2)=uint16(gg)
eD=int32(*_u16(a,uint32(j)+4))
gh=eD<<(uint(e)%32)|int32(uint32(eD)>>(uint(e)%32))
*_u16(a,uint32(d)+4)=uint16(gh)
eE=int32(*_u16(a,uint32(j)+6))
gi=eE<<(uint(e)%32)|int32(uint32(eE)>>(uint(e)%32))
*_u16(a,uint32(d)+6)=uint16(gi)
eF=int32(*_u16(a,uint32(j)+8))
gj=eF<<(uint(e)%32)|int32(uint32(eF)>>(uint(e)%32))
*_u16(a,uint32(d)+8)=uint16(gj)
eG=int32(*_u16(a,uint32(j)+10))
gk=eG<<(uint(e)%32)|int32(uint32(eG)>>(uint(e)%32))
*_u16(a,uint32(d)+10)=uint16(gk)
eH=int32(*_u16(a,uint32(j)+12))
gl=eH<<(uint(e)%32)|int32(uint32(eH)>>(uint(e)%32))
*_u16(a,uint32(d)+12)=uint16(gl)
eI=int32(*_u16(a,uint32(j)+14))
gm=eI<<(uint(e)%32)|int32(uint32(eI)>>(uint(e)%32))
*_u16(a,uint32(d)+14)=uint16(gm)
if ap==0{goto bF
}
goto c
r:ev=1
bg=j+bf<<(uint(ev)%32)
ew=(F-bf)<<(uint(ev)%32)+2
if ew!=0{goto b1
}
b2:if 6<F{r=an
ap=ao
goto h
}
ex=1
ey=7-F
if ey<=ex{goto b3
}
ez=ey
b4:eA=ez<<1
if eA==0{r=an
ap=ao
goto h
}
base.MemoryFill(m,bg,int32(0),eA)
r=an
ap=ao
goto h
i: *_u16(a,uint32(j|g&7<<1))=uint16(ak)
bd=l+al
am=int32(*_u8(a,uint32(bd)))
if am==0{goto b5
}
if g==7{goto b
}
if am==58{goto b0
}
if am!=46{goto b
}
if base.B2i32(q<0)&base.B2i32(uint32(g)<=5)!=0{goto b
}
er=1
es=g+er
ge=0
*_u16(a,uint32(j|es&7<<(uint(er)%32)))=uint16(ge)
be=es
s:et=0
eu=base.B2i32(am==et)
if q<et{r=l
ap=eu
goto h
}
F=be
an=l
ao=eu
bf=q
goto r
t:eg=4
eh=ef+bb<<(uint(eg)%32)
ei=int32(*_i8(a,uint32(l)+2))
ej=ei-48
if 10<=uint32(ej){goto b6
}
el=ej
b7:em=eh<<(uint(eg)%32)+el
en=int32(*_i8(a,uint32(l)+3))
eo=en-48
if 10<=uint32(eo){goto b8
}
eq=eo
b9:ak=em<<4+eq
al=4
goto i
ca:ef=eb-87
goto t
bg:d6=base.I32_extend8_s(ba)
d7=d6-48
if 10<=uint32(d7){goto cb
}
bb=d7
cc:d9=int32(*_i8(a,uint32(l)+1))
ea=d9-48
if uint32(ea)<10{ef=ea
goto t
}
eb=d9|32
if uint32(eb-97)<=5{goto ca
}
ak=bb
al=1
goto i
cb:d8=d6|32
if 5<uint32(d8-97){goto bi
}
bb=d8-87
goto cc
bh:F=g
an=ed
ao=bc
bf=g
goto r
cd:ak=em
al=3
goto i
ce:ak=eh
al=2
goto i
b6:ek=ei|32
if 5<uint32(ek-97){goto ce
}
el=ek-87
goto b7
b8:ep=en|32
if 5<uint32(ep-97){goto cd
}
eq=ep-87
goto b9
b5:if 0<=q{be=g
goto s
}
if g==7{be=g
goto s
}
goto c
b1:base.MemoryCopy(m,bg-F<<1+14,bg,ew)
goto b2
b3:ez=ex
goto b4
bG:eR=bh
eS=1
goto bL
bH:bi=aq+eP*G
goto bI
bJ:eQ=3
goto bK
bM:eZ=bj
e0=1
goto bR
bN:bk=as+eX*H
goto bO
bP:eY=3
goto bQ
bS:e7=bl
e8=1
goto bX
bT:bm=au+e5*I
goto bU
bV:e6=3
goto bW
bY:if e9==48{goto b
}
gy=int32(*_i8(a,uint32(av)+3))
fb=48
fc=gy-fb
bo=10
fd=bn*bo+fa-fb
if uint32(fc)<uint32(bo){goto cf
}
bp=fd
cg:if 255<uint32(bp){goto b
}
fe=bp
goto bZ
cf:bp=fc+fd*bo
goto cg
G:bq=s
goto H
I:base.MemoryCopy(m,l3,h,bq)
goto J
}
func Fn14209(m*base.Module,l0 int32,l1 int64,l2 int64){a:=m.M
var r,s,t,b,e,f,g,h,i,j,u,v,k,w,x,y int32
var z,A,B,C,D,c,E,F,G,H int32
var l,n,d,o,p,q,I,J int64
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
b=t-32
m.G0=b
if uint64(l2)<=8{goto e
}
k=Fn31610(m,b+4,8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if k!=0{goto f
}
q=int64(uint64(l2)>>1)
Fn14209(m,l0,l1,q)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn14209(m,b+4,l2&-2+l1,l2-q)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
I=int64(*_i32(a,uint32(b)+4))
J=int64(*_i32(a,uint32(l0)))
if 76695843<=I+J{goto b
}
if b+4==l0{goto g
}
C=Fn31618(m,l0,b+4,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=C
h:if c!=0{goto i
}
Fn31597(m,b+4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:m.G0=b+32
return
d:base.Wasm_trap_unreachable()
for{}
b:Fn14151(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:Fn14149(m,9722699)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e: *_i64(a,uint32(b)+8)=3
e=268435455
f=base.I32_wrap_i64(l1)&e
*_i32(a,uint32(b)+20)=f
g=base.I32_wrap_i64(int64(uint64(l1)>>28))&e
*_i32(a,uint32(b)+24)=g
l=int64(uint64(l1)>>56)
*_u32(a,uint32(b)+28)=uint32(l)
if g!=0{goto k
}
h=base.B2i32(f!=0)
l:if l==0{goto m
}
i=3
n: *_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b)+16)=b+20
j=Fn31601(m,b+4,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if j!=0{goto o
}
n=l2-1
if n==0{goto c
}
d=l1+2
o=n
p:Fn14202(m,l0,l0,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
p=o-1
if p!=0{d=d+2
o=p
goto p
}
goto c
k:h=2
goto l
m:i=h
goto n
a:return
o:if j== -2{goto j
}
goto b
f:if k!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:A=Fn31622(m,l0,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=A
goto h
i:if c!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14271(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,D,p,b,q,g,h,r,s,c,i,E,j,t,k,l int32
var u,v,d,w,x,F,G,f,y,n,z,A,B,e,C,H int32
var I,J,K,L,N,O,P,Q,R,S int32
_,_,_=K,O,R
o=0
Fn14256(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[70]))
b=l3-l2
q=b+1
if q!=0{goto b
}
c=o
i=o
c:if b!=0{goto d
}
e:E=0
*_u8(a,uint32(c+b))=uint8(E)
j=l2-l1
t=j+b+1
if uint32(i)<uint32(t){goto f
}
d=c
w=i
g:if j!=0{goto h
}
i:x=l3-l1
F=0
*_u8(a,uint32(d+x))=uint8(F)
G= *(*int32)(unsafe.Add(a,_consts[70]))
f=l3-l0
y=f+1
if uint32(w)<uint32(y){goto j
}
e=d
k:C=l1-l0
if C!=0{goto l
}
m:H=0
*_u8(a,uint32(e+f))=uint8(H)
if f!=0{goto n
}
o:Fn38023(m,e)
a=m.M
*(*int32)(unsafe.Add(a,_consts[72]))=l3
return
a:return
p:Q= *(*int32)(unsafe.Add(a,_consts[71]))
R=Fn37951(m,9722571,24,1,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
q:N= *(*int32)(unsafe.Add(a,_consts[71]))
O=Fn37951(m,9722571,24,1,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:J= *(*int32)(unsafe.Add(a,_consts[71]))
K=Fn37951(m,9722571,24,1,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:g=1
h=q<<(uint(g)%32)
if uint32(h)<=uint32(g){goto s
}
r=h
t:s=Fn38022(m,r)
a=m.M
if s==0{goto r
}
c=s
i=h
goto c
s:r=g
goto t
d:base.MemoryCopy(m,c,l2+p,b)
goto e
f:k=1
l=t<<(uint(k)%32)
if uint32(l)<=uint32(k){goto u
}
u=l
v:v=Fn38025(m,c,u)
a=m.M
if v==0{goto q
}
d=v
w=l
goto g
u:u=k
goto v
h:base.MemoryCopy(m,d+b,l1+p,j)
goto i
j:n=1
z=y<<(uint(n)%32)
if uint32(z)<=uint32(n){goto w
}
A=z
x:B=Fn38025(m,d,A)
a=m.M
if B==0{goto p
}
e=B
goto k
w:A=n
goto x
l:base.MemoryCopy(m,e+x,l0+G,C)
goto m
n:I= *(*int32)(unsafe.Add(a,_consts[70]))
base.MemoryCopy(m,I+l0,e,f)
goto o
}
func Fn14525(m*base.Module,l0 int32)int32{a:=m.M
var K,bW,b,L,g,N,i,O,P,e,Q,j,bX,R,bY,k int32
var bZ,h,S,l,T,f,n,U,V,W,o,X,p,b0,Y,Z int32
var d,aa,ab,b1,b2,b3,ac,ad,ae,af,q,ag,b4,r,b5,b6 int32
var ah,ai,b7,b8,aj,ak,al,am,b9,ca,cb,an,ao,ap,aq,s int32
var ar,cc,t,cd,ce,as,at,cf,cg,au,av,aw,ax,ch,ci,cj int32
var ay,az,aA,aB,u,aC,ck,v,cl,cm,aD,aE,cn,co,aF,aG int32
var aH,aI,cp,cq,cr,aJ,aK,aL,aM,w,aN,cs,x,ct,cu,aO int32
var aP,cv,cw,aQ,aR,aS,aT,cx,cy,cz,aU,aV,aW,aX,y,aY int32
var cA,z,cB,cC,aZ,a0,cD,cE,a1,a2,a3,a4,cF,cG,cH,a5 int32
var a6,a7,a8,A,a9,cI,B,cJ,cK,ba,bb,cL,cM,bc,bd,be int32
var bf,cN,cO,cP,bg,bh,bi,bj,C,bk,cQ,D,cR,cS,bl,bm int32
var cT,cU,bn,bo,bp,bq,cV,cW,cX,br,bs,bt,bu,E,bv,cY int32
var F,cZ,c0,bw,bx,c1,c2,by,bz,bA,bB,c3,c4,c5,bC,bD int32
var bE,bF,G,bG,c6,H,c7,c8,bH,bI,c9,da,bJ,bK,bL,bM int32
var db,dc,dd,bN,bO,bP,bQ,I,bR,de,J,df,dg,bS,bT,dh int32
var di,bU,bV,c int32
K=0
bW=m.G0
b=bW-32
m.G0=b
L=int32(*_u8(a,uint32(l0)))
if L==K{goto c
}
g=L
N=K
i=l0+1
h:switch N-1{case 0:goto i
case 1:goto j
default:}
e=base.B2i32(g&255==58)
d:if e!=3{goto k
}
l:switch e{case 0,3:goto c
default:c=0
}
a:m.G0=b+32
return c
c:j=0
if l0==j{k=j
goto e
}
bX=int32(*_u8(a,uint32(l0)))
if bX==0{k=j
goto e
}
R=1
bY=Fn37997(m,l0+R)
a=m.M
k=bY+R
e:bZ=0
*_u8(a,uint32(b))=uint8(bZ)
h=k
m:S=int32(*_u8(a,uint32(l0-1+h)))
switch S-46{case 0:goto n
case 1:goto b
default:}
if S==92{goto b
}
Y=1
Z=h-Y
if Y<Z{h=Z
goto m
}
b:d=1
aa=8772009
ab=int32(*_i8(a,uint32(b)))
b1=Fn14713(m,ab)
a=m.M
b2=int32(*(*int8)(unsafe.Add(a,_consts[73])))
b3=Fn14713(m,b2)
a=m.M
if b1==b3{goto o
}
ah=b
ai=aa
p:b7=int32(*_i8(a,uint32(ah)))
b8=int32(*_i8(a,uint32(ai)))
if b8<b7{goto q
}
aj= -1
r:ak=aj
s:if ak==0{c=d
goto a
}
al=8792269
am=int32(*_i8(a,uint32(b)))
b9=Fn14713(m,am)
a=m.M
ca=int32(*(*int8)(unsafe.Add(a,_consts[74])))
cb=Fn14713(m,ca)
a=m.M
if b9==cb{goto t
}
as=b
at=al
u:cf=int32(*_i8(a,uint32(as)))
cg=int32(*_i8(a,uint32(at)))
if cg<cf{goto v
}
au= -1
w:av=au
x:if av==0{c=d
goto a
}
aw=8772003
ax=int32(*_i8(a,uint32(b)))
ch=Fn14713(m,ax)
a=m.M
ci=int32(*(*int8)(unsafe.Add(a,_consts[75])))
cj=Fn14713(m,ci)
a=m.M
if ch==cj{goto y
}
aD=b
aE=aw
z:cn=int32(*_i8(a,uint32(aD)))
co=int32(*_i8(a,uint32(aE)))
if co<cn{goto A
}
aF= -1
B:aG=aF
C:if aG==0{c=d
goto a
}
aH=8792209
aI=int32(*_i8(a,uint32(b)))
cp=Fn14713(m,aI)
a=m.M
cq=int32(*(*int8)(unsafe.Add(a,_consts[76])))
cr=Fn14713(m,cq)
a=m.M
if cp==cr{goto D
}
aO=b
aP=aH
E:cv=int32(*_i8(a,uint32(aO)))
cw=int32(*_i8(a,uint32(aP)))
if cw<cv{goto F
}
aQ= -1
G:aR=aQ
H:if aR==0{c=d
goto a
}
aS=8777612
aT=int32(*_i8(a,uint32(b)))
cx=Fn14713(m,aT)
a=m.M
cy=int32(*(*int8)(unsafe.Add(a,_consts[77])))
cz=Fn14713(m,cy)
a=m.M
if cx==cz{goto I
}
aZ=b
a0=aS
J:cD=int32(*_i8(a,uint32(aZ)))
cE=int32(*_i8(a,uint32(a0)))
if cE<cD{goto K
}
a1= -1
L:a2=a1
M:if a2==0{c=d
goto a
}
a3=8792516
a4=int32(*_i8(a,uint32(b)))
cF=Fn14713(m,a4)
a=m.M
cG=int32(*(*int8)(unsafe.Add(a,_consts[78])))
cH=Fn14713(m,cG)
a=m.M
if cF==cH{goto N
}
ba=b
bb=a3
O:cL=int32(*_i8(a,uint32(ba)))
cM=int32(*_i8(a,uint32(bb)))
if cM<cL{goto P
}
bc= -1
Q:bd=bc
R:if bd==0{c=d
goto a
}
be=8689034
bf=int32(*_i8(a,uint32(b)))
cN=Fn14713(m,bf)
a=m.M
cO=int32(*(*int8)(unsafe.Add(a,_consts[79])))
cP=Fn14713(m,cO)
a=m.M
if cN==cP{goto S
}
bl=b
bm=be
T:cT=int32(*_i8(a,uint32(bl)))
cU=int32(*_i8(a,uint32(bm)))
if cU<cT{goto U
}
bn= -1
V:bo=bn
W:if bo==0{c=d
goto a
}
bp=8817756
bq=int32(*_i8(a,uint32(b)))
cV=Fn14713(m,bq)
a=m.M
cW=int32(*(*int8)(unsafe.Add(a,_consts[80])))
cX=Fn14713(m,cW)
a=m.M
if cV==cX{goto X
}
bw=b
bx=bp
Y:c1=int32(*_i8(a,uint32(bw)))
c2=int32(*_i8(a,uint32(bx)))
if c2<c1{goto Z
}
by= -1
aa:bz=by
ab:if bz==0{c=d
goto a
}
bA=8786680
bB=int32(*_i8(a,uint32(b)))
c3=Fn14713(m,bB)
a=m.M
c4=int32(*(*int8)(unsafe.Add(a,_consts[81])))
c5=Fn14713(m,c4)
a=m.M
if c3==c5{goto ac
}
bH=b
bI=bA
ad:c9=int32(*_i8(a,uint32(bH)))
da=int32(*_i8(a,uint32(bI)))
if da<c9{goto ae
}
bJ= -1
af:bK=bJ
ag:if bK==0{c=d
goto a
}
bL=8796992
bM=int32(*_i8(a,uint32(b)))
db=Fn14713(m,bM)
a=m.M
dc=int32(*(*int8)(unsafe.Add(a,_consts[82])))
dd=Fn14713(m,dc)
a=m.M
if db==dd{goto ah
}
bS=b
bT=bL
ai:dh=int32(*_i8(a,uint32(bS)))
di=int32(*_i8(a,uint32(bT)))
if di<dh{goto aj
}
bU= -1
ak:bV=bU
al:c=base.B2i32(bV==0)
goto a
j:if g&255==47{goto am
}
P=3
an:e=P
goto d
i:if g&255==47{goto ao
}
O=1
ap:e=O
goto d
ao:O=2
goto ap
am:P=1
goto an
k:Q=int32(*_u8(a,uint32(i)))
if Q&255!=0{g=Q
N=e
i=i+1
goto h
}
goto l
n:l=l0+h-1
if b==0{goto f
}
if l==0{goto f
}
T=int32(*_u8(a,uint32(l)))
if T==0{p=b
goto g
}
f=b
n=l+1
U=T
V=19
aq: *_u8(a,uint32(f))=uint8(U)
W=int32(*_u8(a,uint32(n)))
if W==0{goto ar
}
o=1
X=V-o
if X!=0{f=f+o
n=n+o
U=W
V=X
goto aq
}
p=f+1
g:b0=0
*_u8(a,uint32(p))=uint8(b0)
f:goto b
ar:p=f+1
goto g
o:ac=b
ad=aa
ae=ab
as:if ae&255==0{goto at
}
af=1
q=ac+af
ag=int32(*_i8(a,uint32(q)))
b4=Fn14713(m,ag)
a=m.M
r=ad+af
b5=int32(*_i8(a,uint32(r)))
b6=Fn14713(m,b5)
a=m.M
if b4==b6{ac=q
ad=r
ae=ag
goto as
}
ah=q
ai=r
goto p
at:ak=0
goto s
q:aj=1
goto r
t:an=b
ao=al
ap=am
au:if ap&255==0{goto av
}
aq=1
s=an+aq
ar=int32(*_i8(a,uint32(s)))
cc=Fn14713(m,ar)
a=m.M
t=ao+aq
cd=int32(*_i8(a,uint32(t)))
ce=Fn14713(m,cd)
a=m.M
if cc==ce{an=s
ao=t
ap=ar
goto au
}
as=s
at=t
goto u
av:av=0
goto x
v:au=1
goto w
y:ay=b
az=aw
aA=ax
aw:if aA&255==0{goto ax
}
aB=1
u=ay+aB
aC=int32(*_i8(a,uint32(u)))
ck=Fn14713(m,aC)
a=m.M
v=az+aB
cl=int32(*_i8(a,uint32(v)))
cm=Fn14713(m,cl)
a=m.M
if ck==cm{ay=u
az=v
aA=aC
goto aw
}
aD=u
aE=v
goto z
ax:aG=0
goto C
A:aF=1
goto B
D:aJ=b
aK=aH
aL=aI
ay:if aL&255==0{goto az
}
aM=1
w=aJ+aM
aN=int32(*_i8(a,uint32(w)))
cs=Fn14713(m,aN)
a=m.M
x=aK+aM
ct=int32(*_i8(a,uint32(x)))
cu=Fn14713(m,ct)
a=m.M
if cs==cu{aJ=w
aK=x
aL=aN
goto ay
}
aO=w
aP=x
goto E
az:aR=0
goto H
F:aQ=1
goto G
I:aU=b
aV=aS
aW=aT
aA:if aW&255==0{goto aB
}
aX=1
y=aU+aX
aY=int32(*_i8(a,uint32(y)))
cA=Fn14713(m,aY)
a=m.M
z=aV+aX
cB=int32(*_i8(a,uint32(z)))
cC=Fn14713(m,cB)
a=m.M
if cA==cC{aU=y
aV=z
aW=aY
goto aA
}
aZ=y
a0=z
goto J
aB:a2=0
goto M
K:a1=1
goto L
N:a5=b
a6=a3
a7=a4
aC:if a7&255==0{goto aD
}
a8=1
A=a5+a8
a9=int32(*_i8(a,uint32(A)))
cI=Fn14713(m,a9)
a=m.M
B=a6+a8
cJ=int32(*_i8(a,uint32(B)))
cK=Fn14713(m,cJ)
a=m.M
if cI==cK{a5=A
a6=B
a7=a9
goto aC
}
ba=A
bb=B
goto O
aD:bd=0
goto R
P:bc=1
goto Q
S:bg=b
bh=be
bi=bf
aE:if bi&255==0{goto aF
}
bj=1
C=bg+bj
bk=int32(*_i8(a,uint32(C)))
cQ=Fn14713(m,bk)
a=m.M
D=bh+bj
cR=int32(*_i8(a,uint32(D)))
cS=Fn14713(m,cR)
a=m.M
if cQ==cS{bg=C
bh=D
bi=bk
goto aE
}
bl=C
bm=D
goto T
aF:bo=0
goto W
U:bn=1
goto V
X:br=b
bs=bp
bt=bq
aG:if bt&255==0{goto aH
}
bu=1
E=br+bu
bv=int32(*_i8(a,uint32(E)))
cY=Fn14713(m,bv)
a=m.M
F=bs+bu
cZ=int32(*_i8(a,uint32(F)))
c0=Fn14713(m,cZ)
a=m.M
if cY==c0{br=E
bs=F
bt=bv
goto aG
}
bw=E
bx=F
goto Y
aH:bz=0
goto ab
Z:by=1
goto aa
ac:bC=b
bD=bA
bE=bB
aI:if bE&255==0{goto aJ
}
bF=1
G=bC+bF
bG=int32(*_i8(a,uint32(G)))
c6=Fn14713(m,bG)
a=m.M
H=bD+bF
c7=int32(*_i8(a,uint32(H)))
c8=Fn14713(m,c7)
a=m.M
if c6==c8{bC=G
bD=H
bE=bG
goto aI
}
bH=G
bI=H
goto ad
aJ:bK=0
goto ag
ae:bJ=1
goto af
ah:bN=b
bO=bL
bP=bM
aK:if bP&255==0{goto aL
}
bQ=1
I=bN+bQ
bR=int32(*_i8(a,uint32(I)))
de=Fn14713(m,bR)
a=m.M
J=bO+bQ
df=int32(*_i8(a,uint32(J)))
dg=Fn14713(m,df)
a=m.M
if de==dg{bN=I
bO=J
bP=bR
goto aK
}
bS=I
bT=J
goto ai
aL:bV=0
goto al
aj:bU=1
goto ak
}
func Fn14687(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aH,aI,aJ,e,b,aK,aL,f,aM,Q,k,R,l,n,o,S int32
var p,q,T,U,r,V,W,X,Y,s,Z,aa,t,u,ab,aN int32
var ac,ad,aO,aP,c,aQ,ae,af,v,ag,aR,ah,aS,ai,aT,w int32
var aj,aU,aV,aW,aX,aY,d,i,aZ,a0,a1,g,a2,ak,x,al int32
var y,z,A,am,B,C,an,ao,D,ap,aq,ar,as,E,at,au int32
var F,av,a3,a4,a5,h,a6,aw,G,ax,H,I,J,ay,K,L int32
var az,aA,N,aB,aC,aD,aE,O,aF,aG,P,a7,a8,j,a9 int32
var ba int64
aH=m.G0
aI=m.G4
if aH-aI<65536{goto k
}
aJ=m.G0
m.G0=aJ-32
e= *_i32(a,uint32(l0)+68)
b=l1
c:aK= *_i32(a,uint32(e)+84)
aL= *_i32(a,uint32(b)+36)
f=aK+aL
aM=8602506
Q=21
if f==0{goto l
}
k=int32(*_u8(a,uint32(f)))
R=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
if k==R{goto m
}
V=Q
W=R
X=k
n:if V==0{goto o
}
if base.I32_extend8_s(W)<base.I32_extend8_s(X){goto p
}
Y= -1
q:s=Y
d:t=s
e:if t!=0{goto f
}
u=b
r:ab= *_i32(a,uint32(u)+28)
if ab!=0{goto s
}
t:ac= *_i32(a,uint32(u))
if ac!=0{u=ac
goto r
}
f:aV= *_i32(a,uint32(b)+44)
if aV==4{goto u
}
aX=Fn14530(m,l0,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
d=aX
v:i=0
if d==i{j=i
goto b
}
aZ= *_i32(a,uint32(d)+44)
if aZ==9{goto w
}
x:if d!=0{b=d
goto c
}
j=i
b:a9=m.G0
m.G0=a9+32
return j
k:base.Wasm_trap_unreachable()
for{}
y:a7=Fn14530(m,l0,d)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
j=a7
goto b
l:if f!=0{goto z
}
Z= -1
A:if f!=aM{goto B
}
aa=0
C:t=aa
goto e
m:l=f+1
n=8602507
o=Q
S=k
D:p=0
if S==p{s=p
goto d
}
if o==0{s=p
goto d
}
q=1
T=o-q
U=int32(*_u8(a,uint32(n)))
r=int32(*_u8(a,uint32(l)))
if U==r{l=l+q
n=n+q
o=T
S=r
goto D
}
V=T
W=U
X=r
goto n
o:t=0
goto e
p:Y=1
goto q
z:Z=1
goto A
B:aa=Z
goto C
E:ad= *_i32(a,uint32(e)+124)
aO= *_i32(a,uint32(ad))
aP= *_i32(a,uint32(aO))
c=m.T0[aP].(func(*base.Module,int32,int32)int32)(m,ad,68)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
base.MemoryFill(m,c,int32(0),int32(68))
*_i32(a,uint32(c)+44)=4
ba= *_i64(a,uint32(e))
*_i64(a,uint32(c)+48)=ba
ae= *_i32(a,uint32(e)+92)
*_i32(a,uint32(c)+36)=ae
af=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if af!=0{goto F
}
ai=ae
G: *_i32(a,uint32(c)+40)=ai
aT= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+4)=aT
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(c)+8)=b
w= *_i32(a,uint32(b))
*_i32(a,uint32(c))=w
aj= *_i32(a,uint32(c)+4)
if aj!=0{goto H
}
I:aU= *_i32(a,uint32(w)+12)
if b==aU{goto J
}
K:goto f
s:aN= *_i32(a,uint32(ab))
if aN==109{goto E
}
goto t
a:return 0
F:v=8389599
ag=af
L:Fn14717(m,e,ag&255)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
ah=int32(*_u8(a,uint32(v)))
if ah!=0{v=v+1
ag=ah
goto L
}
aS= *_i32(a,uint32(e)+92)
ai=aS
goto G
H: *_i32(a,uint32(aj)+8)=c
goto I
J: *_i32(a,uint32(w)+12)=c
goto K
u:aW= *_i32(a,uint32(b)+8)
d=aW
goto v
w:a0= *_i32(a,uint32(e)+84)
a1= *_i32(a,uint32(d)+36)
g=a0+a1
a2=8866693
ak=2
if g==0{goto M
}
x=int32(*_u8(a,uint32(g)))
al=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if x==al{goto N
}
ap=ak
aq=al
ar=x
O:if ap==0{goto P
}
if base.I32_extend8_s(aq)<base.I32_extend8_s(ar){goto Q
}
as= -1
R:E=as
g:F=E
h:if F==0{goto S
}
a4= *_i32(a,uint32(e)+84)
a5= *_i32(a,uint32(d)+36)
h=a4+a5
a6=8866671
aw=5
if h==0{goto T
}
G=int32(*_u8(a,uint32(h)))
ax=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if G==ax{goto U
}
aB=aw
aC=ax
aD=G
V:if aB==0{goto W
}
if base.I32_extend8_s(aC)<base.I32_extend8_s(aD){goto X
}
aE= -1
Y:O=aE
i:P=O
j:if P==0{goto y
}
goto x
M:if g!=0{goto Z
}
at= -1
aa:if g!=a2{goto ab
}
au=0
ac:F=au
goto h
N:y=g+1
z=8866694
A=ak
am=x
ad:B=0
if am==B{E=B
goto g
}
if A==0{E=B
goto g
}
C=1
an=A-C
ao=int32(*_u8(a,uint32(z)))
D=int32(*_u8(a,uint32(y)))
if ao==D{y=y+C
z=z+C
A=an
am=D
goto ad
}
ap=an
aq=ao
ar=D
goto O
P:F=0
goto h
Q:as=1
goto R
Z:at=1
goto aa
ab:au=at
goto ac
S:av=Fn14687(m,l0,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if av!=0{b=av
goto c
}
j=i
goto b
T:if h!=0{goto ae
}
aF= -1
af:if h!=a6{goto ag
}
aG=0
ah:P=aG
goto j
U:H=h+1
I=8866672
J=aw
ay=G
ai:K=0
if ay==K{O=K
goto i
}
if J==0{O=K
goto i
}
L=1
az=J-L
aA=int32(*_u8(a,uint32(I)))
N=int32(*_u8(a,uint32(H)))
if aA==N{H=H+L
I=I+L
J=az
ay=N
goto ai
}
aB=az
aC=aA
aD=N
goto V
W:P=0
goto j
X:aE=1
goto Y
ae:aF=1
goto af
ag:aG=aF
goto ah
}
func Fn15048(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var i,j,k,b,c,l,n,o,d,p,q,r,s,e,t,u int32
var v,w,x,y,f,z,A,B,C,D,E,g,F,G,H,h int32
var I,J,K,L int32
i=m.G0
j=m.G4
if i-j<65536{goto h
}
k=m.G0
m.G0=k-32
b= *_i32(a,uint32(l1)+8)
if l4==0{goto i
}
if l0==b{goto d
}
d= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(b)+4)
q=Fn37990(m,d,p)
a=m.M
if q!=0{goto j
}
d:r= *_i32(a,uint32(l1)+4)
if l2!=r{goto a
}
s= *_i32(a,uint32(l1)+28)
if s==1{goto a
}
*_i32(a,uint32(l1)+28)=l3
b:L=m.G0
m.G0=L+32
return
h:base.Wasm_trap_unreachable()
for{}
e:h= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(h))
J= *_i32(a,uint32(I)+24)
m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32))(m,h,l1,l2,l3,l4)
a=m.M
K=m.ExcPending
if K!=0{goto f
}
goto b
a:goto b
c:v= *_i32(a,uint32(l1)+16)
if v!=l2{goto k
}
l:if l3!=1{goto a
}
*_i32(a,uint32(l1)+32)=1
goto b
j:e= *_i32(a,uint32(l1))
if l0==e{goto c
}
t= *_i32(a,uint32(e)+4)
u=Fn37990(m,d,t)
a=m.M
if u!=0{goto e
}
goto c
i:c= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(b)+4)
if c==l{goto d
}
n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(n)+4)
if c==o{goto c
}
goto e
m: *_i32(a,uint32(l1)+32)=l3
x= *_i32(a,uint32(l1)+44)
if x==4{goto g
}
y=0
*_u16(a,uint32(l1)+52)=uint16(y)
f= *_i32(a,uint32(l0)+8)
z= *_i32(a,uint32(f))
A= *_i32(a,uint32(z)+20)
m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,f,l1,l2,l2,1,l4)
a=m.M
B=m.ExcPending
if B!=0{goto f
}
C=int32(*_u8(a,uint32(l1)+53))
if C==1{goto n
}
*_i32(a,uint32(l1)+44)=4
g: *_i32(a,uint32(l1)+20)=l2
E= *_i32(a,uint32(l1)+40)
g=1
*_i32(a,uint32(l1)+40)=E+g
F= *_i32(a,uint32(l1)+36)
if F!=g{goto a
}
G= *_i32(a,uint32(l1)+24)
if G!=2{goto a
}
H=1
*_u8(a,uint32(l1)+54)=uint8(H)
goto a
k:w= *_i32(a,uint32(l1)+20)
if l2!=w{goto m
}
goto l
f:return
n: *_i32(a,uint32(l1)+44)=3
D=int32(*_u8(a,uint32(l1)+52))
if D==0{goto g
}
goto a
goto a
}
func Fn15141(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var s,k,t,D,l,n,a,c,o,g,h,u,E,F,v,w int32
var G,x,H,y,I,J,z,p,q,A,B,r,i,j,C,d int32
var e,f int32
s=0
if l3==s{goto d
}
t= *(*int32)(unsafe.Add(b,uint32(l4)))
if t<=0{i=l1
j=l3
goto b
}
D= *(*int32)(unsafe.Add(b,uint32(l2)))
l=l1+D
n=l3+t
a=l3
c=s
o=l1
e:g=l1+c
h=int32(*(*int8)(unsafe.Add(b,uint32(a))))
if 0<=h{goto f
}
u=h&255
if uint32(h)<=4294967263{goto g
}
w= -2
if 4294967279<uint32(h){d=a
e=c
f=w
goto a
}
if n-a<3{goto h
}
G=int32(*(*uint8)(unsafe.Add(b,uint32(l0+u&47))))
x=6
H=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
y=63
I=int32(*(*uint8)(unsafe.Add(b,uint32(l0+G<<(uint(x)%32)+H&y)+48)))
J=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
z=int32(*(*uint8)(unsafe.Add(b,uint32(l0+I<<(uint(x)%32)+J&y)+48)))
if z==0{d=a
e=c
f=w
goto a
}
if uint32(l)<=uint32(g){goto i
}
p=z
q=3
c: *(*uint8)(unsafe.Add(b,uint32(g)))=uint8(p)
A=1
B=c+A
r=a+q
if uint32(r)<uint32(n){a=r
c=B
o=o+A
goto e
}
i=l1+B
j=r
b:C=i-l1
d=j
e=C
f=C
a: *(*int32)(unsafe.Add(b,uint32(l2)))=e
*(*int32)(unsafe.Add(b,uint32(l4)))=d-l3
return f
d:k=0
*(*int32)(unsafe.Add(b,uint32(l2)))=k
*(*int32)(unsafe.Add(b,uint32(l4)))=k
return k
f:if uint32(g)<uint32(l){p=h
q=1
goto c
}
d=a
e=c
f= -3
goto a
g:if n-a<2{i=g
j=a
goto b
}
E=int32(*(*uint8)(unsafe.Add(b,uint32(l0+u&31))))
F=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
v=int32(*(*uint8)(unsafe.Add(b,uint32(l0+E<<6+F&63)+48)))
if v==0{goto j
}
if uint32(l)<=uint32(g){goto k
}
p=v
q=2
goto c
j:d=a
e=c
f= -2
goto a
k:d=a
e=c
f= -3
goto a
h:i=o
j=a
goto b
i:d=a
e=c
f= -3
goto a
}
func Fn15169(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var w,x,y,z,e,A,B,C,f,D,E,F,G,H,c,g int32
var I,J,h,K,L,N,i,O,P,j,Q,k,l,n,d,o int32
var R,S,p,T,U,V,q,W,X,r,Y,s,t,b,u,v int32
var Z int32
w=base.I32_rotl(l0,int32(15))
x=l0^15104
y=int32(*_u8(a,uint32(l1)))
if y==0{F=x
G=0
H=w
}else{z=x
e=0
A=w
B=y
for{C=e+1
f=(z+B)*9
D=base.I32_rotl(f+A,int32(7))*5
E=int32(*_u8(a,uint32(l1+1+e)))
if E!=0{z=f
e=C
A=D
B=E
continue
}
break
break
}
F=f
G=C
H=D
}
if l4!=0{*_i32(a,uint32(l4))=G
}else{}
c=F*9
g=base.I32_rotl(H+c,int32(7))*5
if l2==0{l=c
n=g
}else{I=int32(*_u8(a,uint32(l2)))
if I==0{j=c
Q=0
k=g
}else{J=c
h=0
K=g
L=I
for{N=h+1
i=(J+L)*9
O=base.I32_rotl(i+K,int32(7))*5
P=int32(*_u8(a,uint32(l2+1+h)))
if P!=0{J=i
h=N
K=O
L=P
continue
}
break
break
}
j=i
Q=N
k=O
}
if l4==0{l=j
n=k
}else{*_i32(a,uint32(l4)+4)=Q
l=j
n=k
}
}
d=l*9
o=base.I32_rotl(n+d,int32(7))*5
if l3==0{t=d
b=o
}else{R=int32(*_u8(a,uint32(l3)))
if R==0{r=d
Y=0
s=o
}else{S=d
p=0
T=o
U=R
for{V=p+1
q=(S+U)*9
W=base.I32_rotl(q+T,int32(7))*5
X=int32(*_u8(a,uint32(l3+1+p)))
if X!=0{S=q
p=V
T=W
U=X
continue
}
break
break
}
r=q
Y=V
s=W
}
if l4==0{t=r
b=s
}else{*_i32(a,uint32(l4)+8)=Y
t=r
b=s
}
}
u=t^b+base.I32_rotl(b,int32(14))
v=u^b+base.I32_rotl(u,int32(26))
Z=v^u+base.I32_rotl(v,int32(5))
return Z^v+base.I32_rotl(Z,int32(24))
}
func Fn15230(m*base.Module,l0 int32)int32{a:=m.M
var r,s,j,t,u,g,v,w,e,b,c,f,x,y,z,d int32
var k,l,n,o,h,A,p,B,C,D,E,F,G,H,I,i int32
var q,J int32
r= *_i32(a,uint32(l0)+36)
s= *_i32(a,uint32(r)+16)
j=int32(*_u8(a,uint32(s)))
if uint32((j&223-65)&255)<=25{goto d
}
Fn15278(m,l0,79,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return 0
d:t=int32(*_u8(a,uint32(l0)+362))
u= *(*int32)(unsafe.Add(a,_consts[87]))
g=m.T0[u].(func(*base.Module,int32)int32)(m,10)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g==0{goto e
}
if t&8!=0{goto f
}
e=50000
g: *_u8(a,uint32(g))=uint8(j)
b=10
c=g
f=1
h:Fn15283(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+36)
z= *_i32(a,uint32(y)+16)
d=int32(*_u8(a,uint32(z)))
if uint32((d-48)&255)<10{goto b
}
if uint32((d&-33-65)&255)<26{goto b
}
if uint32(d-45)<2{goto b
}
if d!=95{goto i
}
b:k=f+1
if k<b{goto j
}
if 0<b{goto k
}
h=1
l:A= *(*int32)(unsafe.Add(a,_consts[88]))
p=m.T0[A].(func(*base.Module,int32,int32)int32)(m,c,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if p!=0{i=p
q=h
goto c
}
Fn15273(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[D].(func(*base.Module,int32))(m,c)
a=m.M
E=m.ExcPending
if E==0{return 0
}
a:return 0
e:Fn15273(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
f:e=10000000
goto g
c: *_u8(a,uint32(i+f))=uint8(d)
b=q
c=i
f=k
goto h
m:Fn15278(m,l0,110,8940716)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[H].(func(*base.Module,int32))(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return 0
i:F=0
*_u8(a,uint32(c+f))=uint8(F)
return c
j:i=c
q=b
goto c
k:if uint32(e)<=uint32(b){goto m
}
l=1
n=int32(uint32(b+l)>>(uint(l)%32))
if e-n<b{goto n
}
o=n+b
o:h=o
goto l
n:o=e
goto o
}
func Fn15299(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var h,y,d,n,o,p,e,q,i,r,z,A,j,B,s,C int32
var D,t,u,E,v,k,c,F,w,l,x,a,f,G,H,g int32
h=0
y=m.G0
d=y-16
m.G0=d
if l0==h{g=h
goto c
}
if l1==0{g=h
goto c
}
n= *(*int32)(unsafe.Add(b,uint32(l0)+360))
o=16
p=m.G0
e=p+ -64
m.G0=e
q=115
i=d+12
if i==0{c=q
goto d
}
r=0
*(*int32)(unsafe.Add(b,uint32(i)))=r
if l1==r{c=q
goto d
}
z= *(*int32)(unsafe.Add(b,_consts[89]))
if z!=0{goto i
}
s=Fn15552(m,l1,0,int32(uint32(n)>>7)&o|int32(uint32(n)>>21)&8^o,p+-56)
b=m.M
C=m.ExcPending
if C!=0{goto b
}
if s!=0{k=s
goto e
}
D= *(*int32)(unsafe.Add(b,uint32(e)+8))
t=D
j:u=Fn15296(m,t,l1)
b=m.M
E=m.ExcPending
if E!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(i)))=u
if u!=0{goto k
}
v=2
l:k=v
e:c=k
d:m.G0=e- -64
switch c-1524{case 0:goto m
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto f
case 19:l=2
goto g
default:}
if c==0{goto n
}
if c!=1500{goto f
}
m:F= *(*int32)(unsafe.Add(b,uint32(l0)+104))
if F!=0{goto o
}
w=1
p:l=w
g:switch c-1{case 0:goto q
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto r
case 3:goto s
case 4:goto t
case 5:x=8883099
goto u
case 6:goto v
case 7:goto w
case 8:goto x
case 17:goto y
case 18:goto z
case 19:goto A
case 20:goto B
case 22:goto C
case 23:goto D
case 24:goto E
case 31:goto F
case 32:goto G
case 33:goto H
case 35,36:goto I
case 37:goto J
case 38:goto K
case 42:goto L
case 43:goto M
case 45:goto N
case 47:goto O
case 48:goto P
case 49:goto Q
case 50:goto R
case 51:goto S
case 53:goto T
case 54:goto U
case 55:goto V
case 56:goto W
case 58:goto X
case 59:goto Y
case 60:goto Z
case 61:goto aa
case 63:goto ab
case 66:goto ac
case 68:goto ad
case 69:goto ae
case 70:goto af
case 72:goto ag
case 73:goto ah
case 74:goto ai
case 77:goto aj
case 78:goto ak
case 79:goto al
case 80:goto am
case 81:goto an
case 82:goto ao
case 83:goto ap
case 84:goto aq
case 85:goto ar
case 87:goto as
case 88:goto at
case 91:goto au
case 94:goto av
case 95:goto aw
case 109:goto ax
case 113:goto ay
case 114:goto h
case 115:goto az
case 116:goto aA
case 117:goto aB
default:}
switch c-1500{case 0:goto aC
case 1:goto aD
case 2:goto aE
case 3:goto aF
case 4:goto aG
case 5:goto aH
case 6:goto aI
case 7:goto aJ
case 8:goto aK
case 9:goto aL
case 10:goto aM
case 11:goto aN
case 12:goto aO
case 13:goto aP
case 14:goto aQ
case 15:goto h
case 16:goto aR
case 17:goto aS
case 18:goto aT
case 19:goto aU
case 20:goto aV
case 21:goto aW
case 22:goto aX
case 23:goto aY
case 24:goto aZ
case 25:goto a0
case 26:goto a1
case 27:goto a2
case 28:goto a3
case 29:goto a4
case 30:goto a5
case 31:goto a6
case 32:goto a7
case 33:goto a8
case 34:goto a9
case 35:goto ba
case 36:goto bb
case 37:goto bc
case 38:goto bd
case 39:goto be
case 40:goto bf
case 41:goto bg
case 42:goto bh
case 43:goto bi
case 44:goto bj
case 45:goto bk
case 46:goto bl
case 47:goto bm
case 48:goto bn
case 49:goto bo
case 50:goto bp
case 51:goto bq
case 52:goto br
case 53:goto bs
case 54:goto bt
case 55:goto bu
case 56:goto bv
case 57:goto bw
default:}
r:x=8965022
u:a=x
a: *(*int32)(unsafe.Add(b,uint32(d)+4))=a
*(*int32)(unsafe.Add(b,uint32(d)))=l1
f=0
Fn15275(m,l0,8,c,l,l1,f,f,f,9741345,d)
b=m.M
G=m.ExcPending
if G!=0{goto b
}
g=f
c:m.G0=d+16
return g
i:A= *(*int32)(unsafe.Add(b,_consts[89]))
j=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l1,0)
b=m.M
B=m.ExcPending
if B!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(e)+8))=j
if j!=0{t=j
goto j
}
k=1524
goto e
b:return 0
k:v=0
goto l
n:H= *(*int32)(unsafe.Add(b,uint32(d)+12))
g=H
goto c
f:l=3
goto g
o:w=2
goto p
bw:a=8787806
goto a
bv:a=8409473
goto a
bu:a=8901728
goto a
bt:a=8901802
goto a
bs:a=8806164
goto a
br:a=9045684
goto a
bq:a=9039155
goto a
bp:a=8512433
goto a
bo:a=8647886
goto a
bn:a=8794115
goto a
bm:a=8452425
goto a
bl:a=8647964
goto a
bk:a=8647644
goto a
bj:a=8645848
goto a
bi:a=8396465
goto a
bh:a=8807967
goto a
bg:a=8453898
goto a
bf:a=8546509
goto a
be:a=8808976
goto a
bd:a=8778283
goto a
bc:a=8959337
goto a
bb:a=8925436
goto a
ba:a=9027454
goto a
a9:a=8545182
goto a
a8:a=8730351
goto a
a7:a=9032687
goto a
a6:a=8394202
goto a
a5:a=8400999
goto a
a4:a=9035292
goto a
a3:a=8992767
goto a
a2:a=8994910
goto a
a1:a=8954023
goto a
a0:a=8645244
goto a
aZ:a=8400506
goto a
aY:a=8992791
goto a
aX:a=8778210
goto a
aW:a=8842196
goto a
aV:a=8825046
goto a
aU:a=8572677
goto a
aT:a=8592207
goto a
aS:a=8401125
goto a
aR:a=8644837
goto a
aQ:a=8796114
goto a
aP:a=8544986
goto a
aO:a=8959873
goto a
aN:a=8545393
goto a
aM:a=8533453
goto a
aL:a=8646801
goto a
aK:a=9074315
goto a
aJ:a=8586881
goto a
aI:a=9065352
goto a
aH:a=8398486
goto a
aG:a=8965354
goto a
aF:a=8638062
goto a
aE:a=8953029
goto a
aD:a=9067831
goto a
aC:a=8649245
goto a
x:a=8661031
goto a
F:a=8857146
goto a
aA:a=8396496
goto a
az:a=8597662
goto a
h:a=8487519
goto a
ay:a=9074777
goto a
am:a=8856671
goto a
ax:a=8842295
goto a
aw:a=8741849
goto a
ar:a=8807405
goto a
aq:a=9076110
goto a
t:a=8488001
goto a
s:a=8394469
goto a
aj:a=9572346
goto a
ak:a=8938641
goto a
G:a=9599145
goto a
H:a=9581444
goto a
ai:a=9576886
goto a
ah:a=9002826
goto a
Z:a=9039574
goto a
C:a=9577189
goto a
an:a=8926623
goto a
W:a=9038780
goto a
V:a=9051539
goto a
X:a=9048598
goto a
av:a=9038396
goto a
Y:a=8507841
goto a
aB:a=8507981
goto a
ao:a=9038705
goto a
ag:a=9576873
goto a
B:a=8507920
goto a
U:a=9038859
goto a
T:a=9038897
goto a
ad:a=9038742
goto a
S:a=9038819
goto a
R:a=8730860
goto a
ac:a=8730820
goto a
Q:a=8730778
goto a
au:a=9023870
goto a
ap:a=9051353
goto a
P:a=8731552
goto a
O:a=8913724
goto a
ab:a=8939402
goto a
N:a=8937370
goto a
al:a=9525911
goto a
af:a=8845089
goto a
ae:a=8845402
goto a
aa:a=8482982
goto a
M:a=9038962
goto a
L:a=9038932
goto a
J:a=8580054
goto a
K:a=9039038
goto a
as:a=8507878
goto a
I:a=9039009
goto a
at:a=8690002
goto a
E:a=9577214
goto a
D:a=8938179
goto a
A:a=8836639
goto a
z:a=8836601
goto a
y:a=8487946
goto a
q:a=8647430
goto a
w:a=8884539
goto a
v:a=8883134
goto a
}
func Fn15398(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,H,I,e,i,p,J,K,L,q,j,r,N,b,O,P int32
var Q,R,s,t,u,S,v,T,c,w,x,y,f,z,g,U int32
var A,B,k,C,V,l,W,X,D,n,E,Y,h,F,d,G int32
o=0
if l0==o{goto a
}
if l1==0{goto a
}
H= *_i32(a,uint32(l0)+4)
if H==18{goto a
}
I= *_i32(a,uint32(l1)+4)
if I==18{goto a
}
e=l1
i=o
j:p= *_i32(a,uint32(l0)+32)
J= *_i32(a,uint32(e)+32)
if p!=J{goto k
}
j=i
l:r= *_i32(a,uint32(e)+24)
if r!=0{e=r
i=j
goto j
}
if j!=0{goto a
}
N= *_i32(a,uint32(l0)+12)
if N==0{goto m
}
b= *_i32(a,uint32(l0)+16)
O= *_i32(a,uint32(l1)+4)
if O!=3{goto c
}
P= *_i32(a,uint32(b)+4)
if P!=3{goto c
}
Q= *_i32(a,uint32(l1)+8)
R= *_i32(a,uint32(b)+8)
if Q!=R{goto c
}
s=0
t= *_i32(a,uint32(l1)+40)
if t==s{n=s
goto e
}
u= -1
S= *_i32(a,uint32(b)+40)
v=Fn15591(m,S,t,u)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if v==0{n=u
goto e
}
c= *_i32(a,uint32(b)+40)
if c==0{goto d
}
if c==b+44{goto d
}
w= *_i32(a,uint32(b)+32)
if w==0{l=c
goto f
}
x= *_i32(a,uint32(w)+80)
if x==0{l=c
goto f
}
y= -1
if c==0{k=y
goto g
}
f=x
n:if f==0{k=y
goto g
}
z= *_i32(a,uint32(f)+16)
if z!=0{goto o
}
p:B= *_i32(a,uint32(f)+20)
if B!=0{f=B
goto n
}
k=0
g:C=k
q:if C!=0{goto d
}
V= *_i32(a,uint32(b)+40)
l=V
f:W= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[W].(func(*base.Module,int32))(m,l)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
d:D=0
*_i32(a,uint32(b)+44)=D
*_i32(a,uint32(b)+40)=v
n=D
e:if n<0{goto a
}
E= *_i32(a,uint32(l1)+24)
Fn15359(m,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if E!=0{h=E
goto h
}
a:return
i:d=F
r:G= *_i32(a,uint32(d)+24)
if G!=0{goto s
}
*_i32(a,uint32(l0)+16)=d
*_i32(a,uint32(d)+20)=l0
return
h: *_i32(a,uint32(h)+28)=b
*_i32(a,uint32(b)+24)=h
F=h
goto i
c:h=l1
goto h
k:K=Fn15390(m,e,p)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if K<0{goto t
}
q=i
u:j=q
goto l
b:return
t:q=1
goto u
m: *_i32(a,uint32(l0)+12)=l1
F=l1
goto i
o:g=z
v:if uint32(c)<uint32(g+20){goto w
}
U= *_i32(a,uint32(g)+4)
if!(uint32(U)<uint32(c)){C=1
goto q
}
w:A= *_i32(a,uint32(g))
if A!=0{g=A
goto v
}
goto p
s: *_i32(a,uint32(d)+20)=l0
d=G
goto r
}
func Fn15459(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,c,k,l,e,d,f,n,o,z,A,b,g,p,q,r int32
var s,B,C,h,t,D,E,F,G,H,i,u,v,I,J,w int32
var x,K,j int32
y= *_i32(a,uint32(l1))
c=y
h:k=int32(*_u8(a,uint32(c)))
l=0
if l0==l{goto i
}
e=1
d=int32(*_u8(a,uint32(c)))
if uint32((d-48)&255)<10{b=e
goto a
}
if uint32((d&223-65)&255)<26{b=e
goto a
}
if uint32(d-45)<2{b=e
goto a
}
if d==95{b=e
goto a
}
if d==126{b=e
goto a
}
f=base.I32_extend8_s(d)
n= *_i32(a,uint32(l0)+36)
if n&1!=0{goto j
}
if n&4==0{goto k
}
if f<33{b=1
goto a
}
if f==33{b=0
goto a
}
A=int32(*_u8(a,uint32(d)+uint32(_consts[91])))
b=A
a:if b&255!=0{goto b
}
g=k-33
if 31<uint32(g){goto d
}
if int32(1)<<(uint(g)%32)&-704622615!=0{goto b
}
if g!=4{goto d
}
p=int32(*_u8(a,uint32(c)+1))
if uint32((p-48)&255)<10{goto e
}
switch p&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto e
default:}
d:if l0!=0{goto l
}
m: *_i32(a,uint32(l1))=c
j=0
f:return j
b:if k==37{goto n
}
r=1
o:c=c+r
goto h
i:b=l
goto a
j:o=(f-91)&255
if 35<=uint32(o){b=0
goto a
}
z=int32(*_u8(a,uint32(o)+uint32(_consts[90])))
b=z
goto a
k:b=0
goto a
e:q=int32(*_u8(a,uint32(c)+2))
if uint32((q-48)&255)<10{goto b
}
switch q&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto b
default:goto d
}
n:r=3
goto o
l:s= *_i32(a,uint32(l0)+28)
if s!=0{goto p
}
q:h= *_i32(a,uint32(l1))
t=c-h
D=int32(*_u8(a,uint32(l0)+36))
if D&2!=0{goto r
}
G=Fn15458(m,h,t)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
i=G
s: *_i32(a,uint32(l0)+28)=i
u= -1
if i==0{j=u
goto f
}
v= *_i32(a,uint32(l0)+40)
if v!=0{goto t
}
g:w= *_i32(a,uint32(l1))
x=Fn15577(m,w,c-w)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
*_i32(a,uint32(l0)+40)=x
if x==0{j=u
goto f
}
goto m
p:B= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[B].(func(*base.Module,int32))(m,s)
a=m.M
C=m.ExcPending
if C==0{goto q
}
c:return 0
r:E=Fn15577(m,h,t)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
i=E
goto s
t:I= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[I].(func(*base.Module,int32))(m,v)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
goto g
goto g
}
func Fn15552(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var x,d,y,j,b,z,e,c,k,f,g,A,l,B,C,D int32
var h,E,F,G,n,H,o,p,q,r,I,s,J,t,K,L int32
var N,u,O,P,Q,v,w,i int32
var R int64
_,_=D,L
x=m.G0
d=x-16
m.G0=d
Fn15344(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
*_i32(a,uint32(l3))=j
if l0==j{goto e
}
b=Fn15547(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b==0{goto f
}
e= *(*int32)(unsafe.Add(a,_consts[92]))
if 0<e{goto g
}
h:q=1524
i:r= *_i32(a,uint32(b)+20)
if r!=0{goto j
}
k:s= *_i32(a,uint32(b)+12)
if s!=0{goto l
}
m:t= *_i32(a,uint32(b)+8)
if t!=0{goto n
}
o:u= *_i32(a,uint32(b)+16)
if u!=0{goto p
}
q:P= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[P].(func(*base.Module,int32))(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
v=0
w=q
r: *_i32(a,uint32(l3))=v
i=w
c:m.G0=d+16
return i
a:return 0
e:i=115
goto c
f:i=2
goto c
d:v=b
w=0
goto r
g:c=e<<4+28160112
k=e+1
s:f= *_i32(a,uint32(c))
if f==10374{goto t
}
if f==0{goto b
}
E=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto b
}
G= *_i32(a,uint32(c+4))
n=m.T0[G].(func(*base.Module,int32)int32)(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b))=n
if n!=0{R= *_i64(a,uint32(c+8))
*_i64(a,uint32(b)+4)=R
goto d
}
b:o=1
p=k-o
if uint32(o)<uint32(p){c=c-16
k=p
goto s
}
goto h
t:g=Fn15553(m,l0,0,d+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if g==1524{goto b
}
if g==0{goto u
}
h=g
v:if h!=0{q=h
goto i
}
goto d
u:l= *_i32(a,uint32(d)+12)
B=Fn15542(m,b,l,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn14042(m,l)
a=m.M
h=B
goto v
j:Fn15073(m,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+20)=0
goto k
l:Fn15129(m,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto m
n:K= *_i32(a,uint32(b))
L=m.T0[t].(func(*base.Module,int32)int32)(m,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto o
p:Fn15073(m,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+16)=0
goto q
}
func Fn15629(m*base.Module,l0 int32)int32{a:=m.M
var h,z,b,r,i,j,k,A,s,t,l,u,v,w,c,d int32
var n,B,C,D,E,F,G,o,H,f,I,g,p,e,x,q int32
var J,K,L,y int32
h=0
z=m.G0
b=z-2000
m.G0=b
r=9361923
if l0==r{goto d
}
if l0==0{goto g
}
i=l0
j=r
k=12
h:A=int32(*_u8(a,uint32(i)))
s=int32(*_u8(a,uint32(j)))
t=A-s
if t!=0{u=t
goto i
}
if k==0{goto d
}
l=1
if s!=0{i=i+l
j=j+l
k=k-l
goto h
}
d:u=0
i:v=u
j:if v==0{goto k
}
y=h
l:m.G0=b+2000
return y
g:v= -1
goto j
k:w=int32(*_u8(a,uint32(l0)+13))
if w==0{q=h
goto e
}
c=l0+13
d=h
n=w
m:switch n-37{case 0:goto n
default:case 6:goto o
case 21:goto p
case 22:goto q
}
*_u8(a,uint32(d+b))=uint8(n)
g=c+1
c:p=g
e=d+1
r:x=int32(*_u8(a,uint32(p)))
if x==0{q=e
goto e
}
if uint32(e)<=1996{c=p
d=e
n=x
goto m
}
q=e
e:J=0
*_u8(a,uint32(q+b))=uint8(J)
K=Fn15578(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto s
}
y=K
goto l
f:p=c+1
e=d+2
goto r
a:I=37
*_u8(a,uint32(d+b))=uint8(I)
g=c+1
goto c
n:E=int32(*_u8(a,uint32(c)+1))
switch E-50{case 0:goto t
case 1:goto u
default:goto a
}
q:D=14906
*_u16(a,uint32(d+b))=uint16(D)
goto f
p:C=12079
*_u16(a,uint32(d+b))=uint16(C)
goto f
o:B=32
*_u8(a,uint32(d+b))=uint8(B)
g=c+1
goto c
b: *_u8(a,uint32(d+b))=uint8(f)
g=c+3
goto c
t:G=int32(*_u8(a,uint32(c)+2))
o=(G-51)&255
if 20<=uint32(o){goto a
}
if int32(base.Ui32(int32(557077))>>(uint(o)%32))&1==0{goto a
}
H=int32(*_u8(a,uint32(o)+uint32(_consts[93])))
f=H
goto b
u:F=int32(*_u8(a,uint32(c)+2))
switch F-65{case 0:f=58
goto b
case 1:goto v
default:goto a
case 5:}
f=63
goto b
v:f=59
goto b
s:return 0
}
func Fn15641(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,w,d,x,y,e,n,z,o,A,B,C,f,b,i,D int32
var j,E,p,F,g,q,G,r,H,k,I,s,J,h,t,K int32
var u,L,N,O,c int32
var v int64
l=0
w=m.G0
d=w-16
m.G0=d
*_i32(a,uint32(l2))=l
Fn15637(m,d+8,l1,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
v= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l0))=v
if 4294967296<=uint64(v){goto c
}
d:m.G0=d+16
return
a:return
c:Fn15640(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e= *_i32(a,uint32(l1)+36)
n= *_i32(a,uint32(e)+16)
z=int32(*_u8(a,uint32(n)))
if z!=61{c=l
goto b
}
o=1
*_i32(a,uint32(e)+16)=n+o
A= *_i32(a,uint32(e)+32)
*_i32(a,uint32(e)+32)=A+o
Fn15640(m,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(l1)+362))
if C&8!=0{goto e
}
f=10000000
f:b= *_i32(a,uint32(l1)+36)
i= *_i32(a,uint32(b)+16)
D=int32(*_u8(a,uint32(i)))
switch D-34{case 0:goto g
default:case 5:goto h
}
N=Fn15643(m,l1,24066376,0,1,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
b: *_i32(a,uint32(l2))=c
goto d
e:f=1000000000
goto f
h:k=1
*_i32(a,uint32(b)+16)=i+k
I= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=I+k
s=Fn15643(m,l1,24066368,0,k,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h= *_i32(a,uint32(l1)+36)
t= *_i32(a,uint32(h)+16)
K=int32(*_u8(a,uint32(t)))
if K!=39{c=s
goto b
}
u=1
*_i32(a,uint32(h)+16)=t+u
L= *_i32(a,uint32(h)+32)
*_i32(a,uint32(h)+32)=L+u
c=s
goto b
g:j=1
*_i32(a,uint32(b)+16)=i+j
E= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=E+j
p=Fn15643(m,l1,24066360,0,j,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g= *_i32(a,uint32(l1)+36)
q= *_i32(a,uint32(g)+16)
G=int32(*_u8(a,uint32(q)))
if G!=34{c=p
goto b
}
r=1
*_i32(a,uint32(g)+16)=q+r
H= *_i32(a,uint32(g)+32)
*_i32(a,uint32(g)+32)=H+r
c=p
goto b
}
func Fn15756(m*base.Module,l0 int32)int32{a:=m.M
var v,w,x,i,y,b,z,c,A,B,j,k,l,e,n,o int32
var C,d,p,D,E,q,F,G,H,I,J,f,r,K,s,L int32
var N,O,t,u,P,g,h,Q int32
var R,S int64
v=m.G0
w=m.G4
if v-w<65536{goto e
}
x=m.G0
m.G0=x-32
if l0==0{goto f
}
i= *_i32(a,uint32(l0)+28)
if i!= -1{g=i
goto b
}
y= *(*int32)(unsafe.Add(a,_consts[87]))
b=m.T0[y].(func(*base.Module,int32)int32)(m,88)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b==0{g= -1
goto b
}
base.MemoryFill(m,b,int32(0),int32(88))
*_i32(a,uint32(b)+72)= -1
c=Fn15747(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+28)=c
if c==0{goto g
}
j=0
*_i32(a,uint32(b)+24)=j
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(c))=1
*_i32(a,uint32(b)+80)=j
k= *_i32(a,uint32(b)+56)
if k!=0{goto h
}
i: *_i32(a,uint32(b)+72)= -1
R= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(b)+40)=R
S= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(b)+52)=S
O= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+80)=O
t=Fn15760(m,b)
a=m.M
u=0
*_i32(a,uint32(b)+56)=u
*_i32(a,uint32(b)+44)=u
Fn15751(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+28)=t
g=t
b:h=g
c:Q=m.G0
m.G0=Q+32
return h
e:base.Wasm_trap_unreachable()
for{}
f:h= -1
goto c
a:return 0
g:Fn15751(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h= -1
goto c
h:l= *_i32(a,uint32(b)+52)
if 0<l{goto j
}
s=k
k:L= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[L].(func(*base.Module,int32))(m,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto i
j:e=0
n=l
o=0
l:C= *_i32(a,uint32(b)+56)
d= *_i32(a,uint32(C+e))
if d!=0{goto m
}
f=n
n:r=o+1
if r<f{e=e+4
n=f
o=r
goto l
}
K= *_i32(a,uint32(b)+56)
s=K
goto k
m:p= *_i32(a,uint32(d)+28)
if p!=0{goto o
}
p:q= *_i32(a,uint32(d)+40)
if q!=0{goto q
}
d:H= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[H].(func(*base.Module,int32))(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+52)
f=J
goto n
o:D= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[D].(func(*base.Module,int32))(m,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto p
q:F= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[F].(func(*base.Module,int32))(m,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto d
goto d
}
func Fn16029(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,x,l,d,e,y,b,z,f,A,B,C,D,n,o int32
var p,E,F,q,r,g,s,G,H,I,J,c,K,h,L,N int32
var O,P,t,u,v,Q,R,S,w,i int32
j=0
k= -1
if l1==j{i=k
goto b
}
if l2==0{i=k
goto b
}
x= *_i32(a,uint32(l2)+28)
*_i32(a,uint32(l1)+28)=x
l= *_i32(a,uint32(l2)+32)
if l!=0{goto c
}
d:r= *_i32(a,uint32(l1)+36)
if r!=0{goto e
}
f:I= *_i32(a,uint32(l2)+36)
if I!=0{goto g
}
w=0
*_i32(a,uint32(l1)+36)=w
i=w
b:return i
c:d=l
e=j
h:y= *(*int32)(unsafe.Add(a,_consts[87]))
b=m.T0[y].(func(*base.Module,int32)int32)(m,8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if b==0{goto i
}
*_i64(a,uint32(b))=0
F= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+4)=F
if e==0{goto j
}
*_i32(a,uint32(e))=b
k:q= *_i32(a,uint32(d))
if q!=0{d=q
e=b
goto h
}
goto d
a:return 0
i:f=0
if l0!=0{goto l
}
n=f
o=f
p=f
m:Fn15147(m,o,n,p,16,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return-1
l: *_i32(a,uint32(l0)+16)=2
A= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=A+1
B= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(l0)+24)
D= *_i32(a,uint32(l0)+8)
n=D
o=C
p=B
goto m
j: *_i32(a,uint32(l1)+32)=b
goto k
e:g=r
n:s= *_i32(a,uint32(g))
G= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[G].(func(*base.Module,int32))(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if s!=0{g=s
goto n
}
goto f
g:J= *(*int32)(unsafe.Add(a,_consts[87]))
c=m.T0[J].(func(*base.Module,int32)int32)(m,8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c!=0{*_i32(a,uint32(l1)+36)=c
*_i64(a,uint32(c))=0
R= *_i32(a,uint32(l2)+36)
S= *_i32(a,uint32(R)+4)
*_i32(a,uint32(c)+4)=S
return 0
}
h=0
if l0!=0{goto o
}
t=h
u=h
v=h
p:Fn15147(m,u,t,v,16,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+36)=0
return-1
o: *_i32(a,uint32(l0)+16)=2
L= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=L+1
N= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(l0)+24)
P= *_i32(a,uint32(l0)+8)
t=P
u=O
v=N
goto p
}
func Fn16128(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,d,c,e,l,n,o,p,q,r,s,t,u,f int32
var g,v,w,x,y,z,A,B,C,h,i,D,E,F,G,H int32
var I,J,K,L int32
_,_,_,_,_,_,_,_=l,r,v,y,A,D,F,K
j=m.G0
b=j-80
m.G0=b
k= *_i32(a,uint32(l0)+124)
if k!=0{goto c
}
d= *_i32(a,uint32(l0))
if d==0{goto c
}
c= *_i32(a,uint32(l0)+108)
if c<=0{goto c
}
if uint32(c)<50{goto e
}
e=0
f:l=Fn37943(m,l0+e+4,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c:o= *_i32(a,uint32(l1)+4)
if o!=18{goto g
}
t= *_i32(a,uint32(l1)+8)
if t==0{goto h
}
C= *_i32(a,uint32(l0)+124)
if C!=0{goto b
}
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l1)+12)
if i!=0{goto i
}
F=Fn37951(m,9358644,23,1,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d:H= *_i32(a,uint32(l1)+8)
Fn16122(m,l0,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0))
K=Fn37942(m,10,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+80
return
e:e=100-c<<1
goto f
a:return
g:p= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=p+1
q= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+68)=8731516
*_i32(a,uint32(b)+64)=5027
r=Fn37939(m,q,8631356,b- -64)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
h:u= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=u+1
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l1)+12)
if g!=0{goto j
}
*_i32(a,uint32(b)+4)=9775271
*_i32(a,uint32(b))=5028
A=Fn37939(m,f,8631356,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
j: *_i32(a,uint32(b)+32)=5028
v=Fn37939(m,f,9614525,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=g
y=Fn37939(m,x,9775236,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
i: *_i32(a,uint32(b)+48)=i
D=Fn37939(m,h,9358625,b+48)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
goto d
}
func Fn16133(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cO,aI,bq,br,av,cP,c,b,F,I,gj,gk,bs,bt,gl,gm int32
var cQ,aw,gn,cR,cS,bu,gp,bv,cT,gq,gr,cU,cV,aJ,aK,aL int32
var j,aM,aa,aN,aO,gs,cW,ax,gt,cX,cY,bw,gu,bx,cZ,gv int32
var ay,J,am,by,c0,c1,aP,gw,c2,c3,bz,c4,bA,x,gx,gy int32
var bB,bC,gz,gA,o,p,gB,gC,aQ,c5,aR,c6,c7,c8,y,c9 int32
var da,aS,db,dc,dd,de,ab,df,dg,dh,di,dj,dk,dl,dm,dn int32
var bD,do,dp,gD,gE,gF,gG,gH,gI,gJ,dq,dr,bE,an,ds,dt int32
var du,dv,dw,dx,dy,dz,dA,bF,dB,dC,gK,gL,gM,gN,gO,gP int32
var gQ,dD,dE,bG,K,L,bH,bI,gR,gS,gT,gU,bJ,bK,gV,gW int32
var dF,bL,ac,d,w,h,N,gX,gY,bM,bN,gZ,g0,dG,az,g1 int32
var dH,dI,bO,g2,bP,dJ,g3,g4,dK,dL,aT,aU,aV,k,aW,ad int32
var aX,aY,g5,dM,aA,g6,dN,dO,bQ,g7,bR,dP,g8,aB,O,ao int32
var bS,dQ,dR,aZ,g9,dS,dT,bT,dU,bU,z,ha,hb,bV,bW,hc int32
var hd,q,r,he,hf,a0,dV,a1,dW,dX,dY,A,dZ,d0,a2,d1 int32
var d2,d3,d4,ae,d5,d6,d7,d8,d9,ea,eb,ec,ed,bX,ee,ef int32
var hg,hh,hi,hj,hk,hl,hm,eg,eh,bY,ap,ei,ej,ek,el,em int32
var en,eo,ep,eq,bZ,er,es,hn,ho,hp,hq,hr,hs,ht,et,eu int32
var b0,P,Q,b1,b2,hu,hv,hw,hx,b3,b4,hy,hz,ev,b5,af int32
var e,G,R,hA,hB,b6,b7,hC,hD,ew,aC,hE,ex,ey,b8,hF int32
var b9,ez,hG,hH,eA,eB,a3,a4,a5,l,a6,ag,a7,a8,hI,eC int32
var aD,hJ,eD,eE,ca,hK,cb,eF,hL,aE,S,aq,cc,eG,eH,a9 int32
var hM,eI,eJ,cd,eK,ce,B,hN,hO,cf,cg,hP,hQ,s,t,hR int32
var hS,ba,eL,bb,eM,eN,eO,C,eP,eQ,bc,eR,eS,eT,eU,ah int32
var eV,eW,eX,eY,eZ,e0,e1,e2,e3,ch,e4,e5,hT,hU,hV,hW int32
var hX,hY,hZ,e6,e7,ci,ar,e8,e9,fa,fb,fc,fd,fe,ff,fg int32
var cj,fh,fi,h0,h1,h2,h3,h4,h5,h6,fj,fk,ck,T,U,cl int32
var cm,h7,h8,h9,ia,cn,co,ib,ic,fl,cp,ai,f,cq,V,cr int32
var i,H,W,id,ie,cs,ct,ig,ih,fm,aF,ii,fn,fo,cu,ij int32
var cv,fp,ik,il,fq,fr,bd,be,bf,n,bg,aj,bh,bi,im,fs int32
var aG,in,ft,fu,cw,io,cx,fv,ip,aH,X,as,cy,fw,fx,bj int32
var iq,fy,fz,cz,fA,cA,D,ir,is,cB,cC,it,iu,u,v,iv int32
var iw,bk,fB,bl,fC,fD,fE,E,fF,fG,bm,fH,fI,fJ,fK,ak int32
var fL,fM,fN,fO,fP,fQ,fR,fS,fT,cD,fU,fV,ix,iy,iz,iA int32
var iB,iC,iD,fW,fX,cE,at,fY,fZ,f0,f1,f2,f3,f4,f5,f6 int32
var cF,f7,f8,iE,iF,iG,iH,iI,iJ,iK,f9,ga,cG,Y,Z,cH int32
var cI,iL,iM,iN,iO,cJ,cK,iP,iQ,gb,cL,al,g,gc,gd,ge int32
var cM,gf,gg,bn,au,bo,bp,iR,cN,gh,gi int32
if uint32(l1)<uint32(l2){goto aj
}
ak:return
aj:cO=2
aI=l1
bq=l1-cO
br=l1<<(uint(cO)%32)+l0-4
al:av=aI-1
cP=2
c= *_i32(a,uint32(l0+av<<(uint(cP)%32)))
b= *_i32(a,uint32(l0+aI<<(uint(cP)%32)))
F=0
if c==F{goto am
}
if b==0{goto an
}
if c==b{goto ao
}
I=1
gj= *_i32(a,uint32(c)+4)
switch gj-I{case 0:goto ap
case 1:goto aq
case 2,3,6,7:goto ar
default:j=c
aM=F
aa=F
aN=I
case 17:ac=I
goto e
}
C:aO= *_i32(a,uint32(b)+4)
if 18<uint32(aO){ay=F
goto q
}
if int32(1)<<(uint(aO)%32)&408==0{goto as
}
cW= *_i32(a,uint32(b)+28)
if cW!=0{goto at
}
cY=b
au:bw= *_i32(a,uint32(cY)+20)
if bw==0{ay=b
goto q
}
gu= *_i32(a,uint32(bw)+4)
if gu!=1{ay=b
goto q
}
bx=bw
cZ=2
av:gv= *_i32(a,uint32(bx)+40)
if 0<=gv{ay=b
goto q
}
J=bx
am=cZ
by=b
P:if J==j{goto aw
}
if aa<2{goto D
}
if am!=3{goto D
}
c3=j
ax:bz= *_i32(a,uint32(c3)+20)
if bz==0{goto D
}
if bz!=J{c3=bz
goto ax
}
d=1
a:if d== -2{goto Q
}
if 0<=d{goto Q
}
w=0
h= *_i32(a,uint32(l0))
if b==w{goto ay
}
if h==0{goto az
}
if b==h{goto aA
}
N=1
gX= *_i32(a,uint32(b)+4)
switch gX-N{case 0:goto aB
case 1:goto aC
case 2,3,6,7:goto aD
default:k=b
aW=w
ad=w
aX=N
case 17:af=N
goto f
}
E:aY= *_i32(a,uint32(h)+4)
if 18<uint32(aY){aB=w
goto r
}
if int32(1)<<(uint(aY)%32)&408==0{goto aE
}
dM= *_i32(a,uint32(h)+28)
if dM!=0{goto aF
}
dO=h
aG:bQ= *_i32(a,uint32(dO)+20)
if bQ==0{aB=h
goto r
}
g7= *_i32(a,uint32(bQ)+4)
if g7!=1{aB=h
goto r
}
bR=bQ
dP=2
aH:g8= *_i32(a,uint32(bR)+40)
if 0<=g8{aB=h
goto r
}
O=bR
ao=dP
bS=h
R:if O==k{goto aI
}
if ad<2{goto F
}
if ao!=3{goto F
}
dT=k
aJ:bT= *_i32(a,uint32(dT)+20)
if bT==0{goto F
}
if bT!=O{dT=bT
goto aJ
}
e=1
b:if e== -2{au=w
goto G
}
if 0<e{au=w
goto G
}
G=0
if b==G{goto aK
}
if c==0{goto aL
}
if b==c{goto aM
}
R=1
hA= *_i32(a,uint32(b)+4)
switch hA-R{case 0:goto aN
case 1:goto aO
case 2,3,6,7:goto aP
default:l=b
a6=G
ag=G
a7=R
case 17:ai=R
goto g
}
H:a8= *_i32(a,uint32(c)+4)
if 18<uint32(a8){aE=G
goto s
}
if int32(1)<<(uint(a8)%32)&408==0{goto aQ
}
eC= *_i32(a,uint32(c)+28)
if eC!=0{goto aR
}
eE=c
aS:ca= *_i32(a,uint32(eE)+20)
if ca==0{aE=c
goto s
}
hK= *_i32(a,uint32(ca)+4)
if hK!=1{aE=c
goto s
}
cb=ca
eF=2
aT:hL= *_i32(a,uint32(cb)+40)
if 0<=hL{aE=c
goto s
}
S=cb
aq=eF
cc=c
S:if S==l{goto aU
}
if ag<2{goto I
}
if aq!=3{goto I
}
eJ=l
aV:cd= *_i32(a,uint32(eJ)+20)
if cd==0{goto I
}
if cd!=S{eJ=cd
goto aV
}
f=1
c:if f== -2{goto T
}
if 0<=f{goto T
}
au=av
G:bo=br
bp=bq
aW:iR= *_i32(a,uint32(bo))
*_i32(a,uint32(bo+4))=iR
if bp== -1{cN=au
goto U
}
if uint32(au)<=uint32(bp){bo=bo-4
bp=bp-1
goto aW
}
cN=au
U: *_i32(a,uint32(l0+cN<<2))=b
Q:gh=1
gi=aI+gh
if gi!=l2{aI=gi
bq=bq+gh
br=br+4
goto al
}
goto ak
am:d= -2
goto a
an:d= -2
goto a
ao:d=0
goto a
e:d=ac
goto a
h:gB= *_i32(a,uint32(o)+28)
if gB==p{goto aX
}
gC= *_i32(a,uint32(o)+24)
if gC==p{goto aY
}
aQ=0
c5= *_i32(a,uint32(o)+20)
if c5!=0{goto aZ
}
y=aQ
c9=o
a0:da= *_i32(a,uint32(p)+20)
if da!=0{goto a1
}
de=p
ab=aQ
a2:if de!=c9{goto a3
}
if ab<=y{bE=p
an=ab
goto V
}
df=(ab-y)&7
if df==0{goto a4
}
dg=ab
dh=p
di=df
a5:dj=1
dk=dg-dj
dl= *_i32(a,uint32(dh)+20)
dm=di-dj
if dm!=0{dg=dk
dh=dl
di=dm
goto a5
}
dn=dk
bD=dl
a6:if 4294967288<uint32(y-ab){bE=bD
an=y
goto V
}
do=dn
dp=bD
a7:gD= *_i32(a,uint32(dp)+20)
gE= *_i32(a,uint32(gD)+20)
gF= *_i32(a,uint32(gE)+20)
gG= *_i32(a,uint32(gF)+20)
gH= *_i32(a,uint32(gG)+20)
gI= *_i32(a,uint32(gH)+20)
gJ= *_i32(a,uint32(gI)+20)
dq= *_i32(a,uint32(gJ)+20)
dr=do-8
if y<dr{do=dr
dp=dq
goto a7
}
bE=dq
an=y
V:if y<=an{bG=o
goto W
}
ds=(y-an)&7
if ds==0{goto a8
}
dt=y
du=o
dv=ds
a9:dw=1
dx=dt-dw
dy= *_i32(a,uint32(du)+20)
dz=dv-dw
if dz!=0{dt=dx
du=dy
dv=dz
goto a9
}
dA=dx
bF=dy
ba:if 4294967288<uint32(an-y){bG=bF
goto W
}
dB=dA
dC=bF
bb:gK= *_i32(a,uint32(dC)+20)
gL= *_i32(a,uint32(gK)+20)
gM= *_i32(a,uint32(gL)+20)
gN= *_i32(a,uint32(gM)+20)
gO= *_i32(a,uint32(gN)+20)
gP= *_i32(a,uint32(gO)+20)
gQ= *_i32(a,uint32(gP)+20)
dD= *_i32(a,uint32(gQ)+20)
dE=dB-8
if an<dE{dB=dE
dC=dD
goto bb
}
bG=dD
W:K=bG
L=bE
bc:bH= *_i32(a,uint32(L)+20)
bI= *_i32(a,uint32(K)+20)
if bH==bI{goto bd
}
if bH==0{goto be
}
if bI!=0{K=bI
L=bH
goto bc
}
d= -2
goto a
J:o=b
p=c
goto h
u:j=aJ
aM=c
aa=aK
aN=aL
goto C
X:aJ=cU
aK=cV
aL=0
goto u
aq:gr= *_i32(a,uint32(c)+20)
cU=gr
cV=1
goto X
ar:cQ= *_i32(a,uint32(c)+28)
if cQ!=0{goto bf
}
cS=c
bg:bu= *_i32(a,uint32(cS)+20)
if bu==0{goto bh
}
gp= *_i32(a,uint32(bu)+4)
if gp!=1{goto bi
}
bv=bu
cT=2
bj:gq= *_i32(a,uint32(bv)+40)
if gq<0{cU=bv
cV=cT
goto X
}
aJ=c
aK=0
aL=I
goto u
ap:gk= *_i32(a,uint32(b)+4)
if gk!=1{goto bk
}
bs= *_i32(a,uint32(c)+40)
if 0<=bs{goto J
}
bt= *_i32(a,uint32(b)+40)
if 0<=bt{goto J
}
gl= *_i32(a,uint32(c)+32)
gm= *_i32(a,uint32(b)+32)
if gl!=gm{goto J
}
if bt<bs{goto bl
}
if bt<=bs{goto bm
}
d= -1
goto a
bk:j=c
aM=F
aa=F
aN=I
goto C
bl:d=1
goto a
bm:j=c
aM=F
aa=F
aN=I
goto C
bf:aw=cQ
bn:gn= *_i32(a,uint32(aw)+4)
if gn==1{bv=aw
cT=3
goto bj
}
cR= *_i32(a,uint32(aw)+28)
if cR!=0{aw=cR
goto bn
}
cS=aw
goto bg
bh:aJ=c
aK=F
aL=I
goto u
bi:aJ=c
aK=F
aL=I
goto u
v:gx= *_i32(a,uint32(j)+4)
if gx!=1{o=x
p=j
goto h
}
gy= *_i32(a,uint32(x)+4)
if gy!=1{o=x
p=j
goto h
}
bB= *_i32(a,uint32(j)+40)
if 0<=bB{o=x
p=j
goto h
}
bC= *_i32(a,uint32(x)+40)
if 0<=bC{o=x
p=j
goto h
}
gz= *_i32(a,uint32(j)+32)
gA= *_i32(a,uint32(x)+32)
if gz!=gA{o=x
p=j
goto h
}
if bC<bB{goto bo
}
if bC<=bB{o=x
p=j
goto h
}
d= -1
goto a
q:if aN!=0{x=b
goto v
}
J=b
am=0
by=ay
goto P
as:if aO==2{gs= *_i32(a,uint32(b)+20)
J=gs
am=1
by=b
goto P
}
if aO!=18{ay=F
goto q
}
d=1
goto a
at:ax=cW
bp:gt= *_i32(a,uint32(ax)+4)
if gt==1{bx=ax
cZ=3
goto av
}
cX= *_i32(a,uint32(ax)+28)
if cX!=0{ax=cX
goto bp
}
cY=ax
goto au
aw:if am==aa{goto bq
}
if aa<am{goto br
}
c2= -1
bs:d=c2
goto a
bq:c0=by
bt:c1= -1
aP= *_i32(a,uint32(c0)+28)
if aP==0{ac=c1
goto e
}
if aP==aM{goto bu
}
gw= *_i32(a,uint32(aP)+4)
if gw!=1{c0=aP
goto bt
}
ac=c1
goto e
bu:d=1
goto a
br:c2=1
goto bs
D:if aa!=3{x=J
goto v
}
if am<2{x=J
goto v
}
c4=J
bv:bA= *_i32(a,uint32(c4)+20)
if bA==0{x=J
goto v
}
if bA!=j{c4=bA
goto bv
}
ac= -1
goto e
bo:d=1
goto a
aX:d=1
goto a
aY:d= -1
goto a
aZ:aR=c5
c6=aQ
bw:if aR==p{ac=1
goto e
}
c7=c6+1
c8= *_i32(a,uint32(aR)+20)
if c8!=0{aR=c8
c6=c7
goto bw
}
y=c7
c9=aR
goto a0
a1:aS=da
db=aQ
bx:if o==aS{goto by
}
dc=db+1
dd= *_i32(a,uint32(aS)+20)
if dd!=0{aS=dd
db=dc
goto bx
}
de=aS
ab=dc
goto a2
by:d= -1
goto a
a3:d= -2
goto a
a4:dn=ab
bD=p
goto a6
a8:dA=y
bF=o
goto ba
bd:gR= *_i32(a,uint32(K)+28)
if L==gR{ac=1
goto e
}
gS= *_i32(a,uint32(K)+24)
if gS==L{goto bz
}
gT= *_i32(a,uint32(L)+4)
if gT!=1{goto m
}
gU= *_i32(a,uint32(K)+4)
if gU!=1{goto m
}
bJ= *_i32(a,uint32(L)+40)
if 0<=bJ{goto m
}
bK= *_i32(a,uint32(K)+40)
if 0<=bK{goto m
}
gV= *_i32(a,uint32(L)+32)
gW= *_i32(a,uint32(K)+32)
if gV!=gW{goto m
}
if bK<bJ{goto bA
}
if bK<=bJ{goto m
}
d= -1
goto a
be:d= -2
goto a
bz:d= -1
goto a
m:dF=L
bB:bL= *_i32(a,uint32(dF)+24)
if bL==0{goto bC
}
if K!=bL{dF=bL
goto bB
}
ac=1
goto e
bA:d=1
goto a
bC:d= -1
goto a
ay:e= -2
goto b
az:e= -2
goto b
aA:e=0
goto b
f:e=af
goto b
i:he= *_i32(a,uint32(q)+28)
if he==r{goto bD
}
hf= *_i32(a,uint32(q)+24)
if hf==r{goto bE
}
a0=0
dV= *_i32(a,uint32(q)+20)
if dV!=0{goto bF
}
A=a0
dZ=q
bG:d0= *_i32(a,uint32(r)+20)
if d0!=0{goto bH
}
d4=r
ae=a0
bI:if d4!=dZ{goto bJ
}
if ae<=A{bY=r
ap=ae
goto Y
}
d5=(ae-A)&7
if d5==0{goto bK
}
d6=ae
d7=r
d8=d5
bL:d9=1
ea=d6-d9
eb= *_i32(a,uint32(d7)+20)
ec=d8-d9
if ec!=0{d6=ea
d7=eb
d8=ec
goto bL
}
ed=ea
bX=eb
bM:if 4294967288<uint32(A-ae){bY=bX
ap=A
goto Y
}
ee=ed
ef=bX
bN:hg= *_i32(a,uint32(ef)+20)
hh= *_i32(a,uint32(hg)+20)
hi= *_i32(a,uint32(hh)+20)
hj= *_i32(a,uint32(hi)+20)
hk= *_i32(a,uint32(hj)+20)
hl= *_i32(a,uint32(hk)+20)
hm= *_i32(a,uint32(hl)+20)
eg= *_i32(a,uint32(hm)+20)
eh=ee-8
if A<eh{ee=eh
ef=eg
goto bN
}
bY=eg
ap=A
Y:if A<=ap{b0=q
goto Z
}
ei=(A-ap)&7
if ei==0{goto bO
}
ej=A
ek=q
el=ei
bP:em=1
en=ej-em
eo= *_i32(a,uint32(ek)+20)
ep=el-em
if ep!=0{ej=en
ek=eo
el=ep
goto bP
}
eq=en
bZ=eo
bQ:if 4294967288<uint32(ap-A){b0=bZ
goto Z
}
er=eq
es=bZ
bR:hn= *_i32(a,uint32(es)+20)
ho= *_i32(a,uint32(hn)+20)
hp= *_i32(a,uint32(ho)+20)
hq= *_i32(a,uint32(hp)+20)
hr= *_i32(a,uint32(hq)+20)
hs= *_i32(a,uint32(hr)+20)
ht= *_i32(a,uint32(hs)+20)
et= *_i32(a,uint32(ht)+20)
eu=er-8
if ap<eu{er=eu
es=et
goto bR
}
b0=et
Z:P=b0
Q=bY
bS:b1= *_i32(a,uint32(Q)+20)
b2= *_i32(a,uint32(P)+20)
if b1==b2{goto bT
}
if b1==0{goto bU
}
if b2!=0{P=b2
Q=b1
goto bS
}
e= -2
goto b
K:q=h
r=b
goto i
w:k=aT
aW=b
ad=aU
aX=aV
goto E
aa:aT=dK
aU=dL
aV=0
goto w
aC:g4= *_i32(a,uint32(b)+20)
dK=g4
dL=1
goto aa
aD:dG= *_i32(a,uint32(b)+28)
if dG!=0{goto bV
}
dI=b
bW:bO= *_i32(a,uint32(dI)+20)
if bO==0{goto bX
}
g2= *_i32(a,uint32(bO)+4)
if g2!=1{goto bY
}
bP=bO
dJ=2
bZ:g3= *_i32(a,uint32(bP)+40)
if g3<0{dK=bP
dL=dJ
goto aa
}
aT=b
aU=0
aV=N
goto w
aB:gY= *_i32(a,uint32(h)+4)
if gY!=1{goto b0
}
bM= *_i32(a,uint32(b)+40)
if 0<=bM{goto K
}
bN= *_i32(a,uint32(h)+40)
if 0<=bN{goto K
}
gZ= *_i32(a,uint32(b)+32)
g0= *_i32(a,uint32(h)+32)
if gZ!=g0{goto K
}
if bN<bM{goto b1
}
if bN<=bM{goto b2
}
e= -1
goto b
b0:k=b
aW=w
ad=w
aX=N
goto E
b1:e=1
goto b
b2:k=b
aW=w
ad=w
aX=N
goto E
bV:az=dG
b3:g1= *_i32(a,uint32(az)+4)
if g1==1{bP=az
dJ=3
goto bZ
}
dH= *_i32(a,uint32(az)+28)
if dH!=0{az=dH
goto b3
}
dI=az
goto bW
bX:aT=b
aU=w
aV=N
goto w
bY:aT=b
aU=w
aV=N
goto w
x:ha= *_i32(a,uint32(k)+4)
if ha!=1{q=z
r=k
goto i
}
hb= *_i32(a,uint32(z)+4)
if hb!=1{q=z
r=k
goto i
}
bV= *_i32(a,uint32(k)+40)
if 0<=bV{q=z
r=k
goto i
}
bW= *_i32(a,uint32(z)+40)
if 0<=bW{q=z
r=k
goto i
}
hc= *_i32(a,uint32(k)+32)
hd= *_i32(a,uint32(z)+32)
if hc!=hd{q=z
r=k
goto i
}
if bW<bV{goto b4
}
if bW<=bV{q=z
r=k
goto i
}
e= -1
goto b
r:if aX!=0{z=h
goto x
}
O=h
ao=0
bS=aB
goto R
aE:if aY==2{g5= *_i32(a,uint32(h)+20)
O=g5
ao=1
bS=h
goto R
}
if aY!=18{aB=w
goto r
}
e=1
goto b
aF:aA=dM
b5:g6= *_i32(a,uint32(aA)+4)
if g6==1{bR=aA
dP=3
goto aH
}
dN= *_i32(a,uint32(aA)+28)
if dN!=0{aA=dN
goto b5
}
dO=aA
goto aG
aI:if ao==ad{goto b6
}
if ad<ao{goto b7
}
dS= -1
b8:e=dS
goto b
b6:dQ=bS
b9:dR= -1
aZ= *_i32(a,uint32(dQ)+28)
if aZ==0{af=dR
goto f
}
if aZ==aW{goto ca
}
g9= *_i32(a,uint32(aZ)+4)
if g9!=1{dQ=aZ
goto b9
}
af=dR
goto f
ca:e=1
goto b
b7:dS=1
goto b8
F:if ad!=3{z=O
goto x
}
if ao<2{z=O
goto x
}
dU=O
cb:bU= *_i32(a,uint32(dU)+20)
if bU==0{z=O
goto x
}
if bU!=k{dU=bU
goto cb
}
af= -1
goto f
b4:e=1
goto b
bD:e=1
goto b
bE:e= -1
goto b
bF:a1=dV
dW=a0
cc:if a1==r{af=1
goto f
}
dX=dW+1
dY= *_i32(a,uint32(a1)+20)
if dY!=0{a1=dY
dW=dX
goto cc
}
A=dX
dZ=a1
goto bG
bH:a2=d0
d1=a0
cd:if q==a2{goto ce
}
d2=d1+1
d3= *_i32(a,uint32(a2)+20)
if d3!=0{a2=d3
d1=d2
goto cd
}
d4=a2
ae=d2
goto bI
ce:e= -1
goto b
bJ:e= -2
goto b
bK:ed=ae
bX=r
goto bM
bO:eq=A
bZ=q
goto bQ
bT:hu= *_i32(a,uint32(P)+28)
if Q==hu{af=1
goto f
}
hv= *_i32(a,uint32(P)+24)
if hv==Q{goto cf
}
hw= *_i32(a,uint32(Q)+4)
if hw!=1{goto n
}
hx= *_i32(a,uint32(P)+4)
if hx!=1{goto n
}
b3= *_i32(a,uint32(Q)+40)
if 0<=b3{goto n
}
b4= *_i32(a,uint32(P)+40)
if 0<=b4{goto n
}
hy= *_i32(a,uint32(Q)+32)
hz= *_i32(a,uint32(P)+32)
if hy!=hz{goto n
}
if b4<b3{goto cg
}
if b4<=b3{goto n
}
e= -1
goto b
bU:e= -2
goto b
cf:e= -1
goto b
n:ev=Q
ch:b5= *_i32(a,uint32(ev)+24)
if b5==0{goto ci
}
if P!=b5{ev=b5
goto ch
}
af=1
goto f
cg:e=1
goto b
ci:e= -1
goto b
T:cq=0
V=int32(uint32(av)>>1)
cr=av
cj:i= *_i32(a,uint32(l0+V<<2))
H=0
if b==H{goto ck
}
if i==0{goto cl
}
if b==i{goto cm
}
W=1
id= *_i32(a,uint32(b)+4)
switch id-W{case 0:goto cn
case 1:goto co
case 2,3,6,7:goto cp
default:n=b
bg=H
aj=H
bh=W
case 17:al=W
goto j
}
L:bi= *_i32(a,uint32(i)+4)
if 18<uint32(bi){aH=H
goto t
}
if int32(1)<<(uint(bi)%32)&408==0{goto cq
}
fs= *_i32(a,uint32(i)+28)
if fs!=0{goto cr
}
fu=i
cs:cw= *_i32(a,uint32(fu)+20)
if cw==0{aH=i
goto t
}
io= *_i32(a,uint32(cw)+4)
if io!=1{aH=i
goto t
}
cx=cw
fv=2
ct:ip= *_i32(a,uint32(cx)+40)
if 0<=ip{aH=i
goto t
}
X=cx
as=fv
cy=i
ab:if X==n{goto cu
}
if aj<2{goto M
}
if as!=3{goto M
}
fz=n
cv:cz= *_i32(a,uint32(fz)+20)
if cz==0{goto M
}
if cz!=X{fz=cz
goto cv
}
g=1
d:gc=0
if base.B2i32(g!= -2)&base.B2i32(g<=gc)==gc{goto cw
}
ge=cr-V
if uint32(ge)<=1{goto cx
}
cM=V
gf=cr
gg=ge
cy:cq=cM
V=int32(uint32(gg)>>1)+cM
cr=gf
goto cj
aK:f= -2
goto c
aL:f= -2
goto c
aM:f=0
goto c
g:f=ai
goto c
k:hR= *_i32(a,uint32(s)+28)
if hR==t{goto cz
}
hS= *_i32(a,uint32(s)+24)
if hS==t{goto cA
}
ba=0
eL= *_i32(a,uint32(s)+20)
if eL!=0{goto cB
}
C=ba
eP=s
cC:eQ= *_i32(a,uint32(t)+20)
if eQ!=0{goto cD
}
eU=t
ah=ba
cE:if eU!=eP{goto cF
}
if ah<=C{ci=t
ar=ah
goto ac
}
eV=(ah-C)&7
if eV==0{goto cG
}
eW=ah
eX=t
eY=eV
cH:eZ=1
e0=eW-eZ
e1= *_i32(a,uint32(eX)+20)
e2=eY-eZ
if e2!=0{eW=e0
eX=e1
eY=e2
goto cH
}
e3=e0
ch=e1
cI:if 4294967288<uint32(C-ah){ci=ch
ar=C
goto ac
}
e4=e3
e5=ch
cJ:hT= *_i32(a,uint32(e5)+20)
hU= *_i32(a,uint32(hT)+20)
hV= *_i32(a,uint32(hU)+20)
hW= *_i32(a,uint32(hV)+20)
hX= *_i32(a,uint32(hW)+20)
hY= *_i32(a,uint32(hX)+20)
hZ= *_i32(a,uint32(hY)+20)
e6= *_i32(a,uint32(hZ)+20)
e7=e4-8
if C<e7{e4=e7
e5=e6
goto cJ
}
ci=e6
ar=C
ac:if C<=ar{ck=s
goto ad
}
e8=(C-ar)&7
if e8==0{goto cK
}
e9=C
fa=s
fb=e8
cL:fc=1
fd=e9-fc
fe= *_i32(a,uint32(fa)+20)
ff=fb-fc
if ff!=0{e9=fd
fa=fe
fb=ff
goto cL
}
fg=fd
cj=fe
cM:if 4294967288<uint32(ar-C){ck=cj
goto ad
}
fh=fg
fi=cj
cN:h0= *_i32(a,uint32(fi)+20)
h1= *_i32(a,uint32(h0)+20)
h2= *_i32(a,uint32(h1)+20)
h3= *_i32(a,uint32(h2)+20)
h4= *_i32(a,uint32(h3)+20)
h5= *_i32(a,uint32(h4)+20)
h6= *_i32(a,uint32(h5)+20)
fj= *_i32(a,uint32(h6)+20)
fk=fh-8
if ar<fk{fh=fk
fi=fj
goto cN
}
ck=fj
ad:T=ck
U=ci
cO:cl= *_i32(a,uint32(U)+20)
cm= *_i32(a,uint32(T)+20)
if cl==cm{goto cP
}
if cl==0{goto cQ
}
if cm!=0{T=cm
U=cl
goto cO
}
f= -2
goto c
N:s=c
t=b
goto k
y:l=a3
a6=b
ag=a4
a7=a5
goto H
ae:a3=eA
a4=eB
a5=0
goto y
aO:hH= *_i32(a,uint32(b)+20)
eA=hH
eB=1
goto ae
aP:ew= *_i32(a,uint32(b)+28)
if ew!=0{goto cR
}
ey=b
cS:b8= *_i32(a,uint32(ey)+20)
if b8==0{goto cT
}
hF= *_i32(a,uint32(b8)+4)
if hF!=1{goto cU
}
b9=b8
ez=2
cV:hG= *_i32(a,uint32(b9)+40)
if hG<0{eA=b9
eB=ez
goto ae
}
a3=b
a4=0
a5=R
goto y
aN:hB= *_i32(a,uint32(c)+4)
if hB!=1{goto cW
}
b6= *_i32(a,uint32(b)+40)
if 0<=b6{goto N
}
b7= *_i32(a,uint32(c)+40)
if 0<=b7{goto N
}
hC= *_i32(a,uint32(b)+32)
hD= *_i32(a,uint32(c)+32)
if hC!=hD{goto N
}
if b7<b6{goto cX
}
if b7<=b6{goto cY
}
f= -1
goto c
cW:l=b
a6=G
ag=G
a7=R
goto H
cX:f=1
goto c
cY:l=b
a6=G
ag=G
a7=R
goto H
cR:aC=ew
cZ:hE= *_i32(a,uint32(aC)+4)
if hE==1{b9=aC
ez=3
goto cV
}
ex= *_i32(a,uint32(aC)+28)
if ex!=0{aC=ex
goto cZ
}
ey=aC
goto cS
cT:a3=b
a4=G
a5=R
goto y
cU:a3=b
a4=G
a5=R
goto y
z:hN= *_i32(a,uint32(l)+4)
if hN!=1{s=B
t=l
goto k
}
hO= *_i32(a,uint32(B)+4)
if hO!=1{s=B
t=l
goto k
}
cf= *_i32(a,uint32(l)+40)
if 0<=cf{s=B
t=l
goto k
}
cg= *_i32(a,uint32(B)+40)
if 0<=cg{s=B
t=l
goto k
}
hP= *_i32(a,uint32(l)+32)
hQ= *_i32(a,uint32(B)+32)
if hP!=hQ{s=B
t=l
goto k
}
if cg<cf{goto c0
}
if cg<=cf{s=B
t=l
goto k
}
f= -1
goto c
s:if a7!=0{B=c
goto z
}
S=c
aq=0
cc=aE
goto S
aQ:if a8==2{hI= *_i32(a,uint32(c)+20)
S=hI
aq=1
cc=c
goto S
}
if a8!=18{aE=G
goto s
}
f=1
goto c
aR:aD=eC
c1:hJ= *_i32(a,uint32(aD)+4)
if hJ==1{cb=aD
eF=3
goto aT
}
eD= *_i32(a,uint32(aD)+28)
if eD!=0{aD=eD
goto c1
}
eE=aD
goto aS
aU:if aq==ag{goto c2
}
if ag<aq{goto c3
}
eI= -1
c4:f=eI
goto c
c2:eG=cc
c5:eH= -1
a9= *_i32(a,uint32(eG)+28)
if a9==0{ai=eH
goto g
}
if a9==a6{goto c6
}
hM= *_i32(a,uint32(a9)+4)
if hM!=1{eG=a9
goto c5
}
ai=eH
goto g
c6:f=1
goto c
c3:eI=1
goto c4
I:if ag!=3{B=S
goto z
}
if aq<2{B=S
goto z
}
eK=S
c7:ce= *_i32(a,uint32(eK)+20)
if ce==0{B=S
goto z
}
if ce!=l{eK=ce
goto c7
}
ai= -1
goto g
c0:f=1
goto c
cz:f=1
goto c
cA:f= -1
goto c
cB:bb=eL
eM=ba
c8:if bb==t{ai=1
goto g
}
eN=eM+1
eO= *_i32(a,uint32(bb)+20)
if eO!=0{bb=eO
eM=eN
goto c8
}
C=eN
eP=bb
goto cC
cD:bc=eQ
eR=ba
c9:if s==bc{goto da
}
eS=eR+1
eT= *_i32(a,uint32(bc)+20)
if eT!=0{bc=eT
eR=eS
goto c9
}
eU=bc
ah=eS
goto cE
da:f= -1
goto c
cF:f= -2
goto c
cG:e3=ah
ch=t
goto cI
cK:fg=C
cj=s
goto cM
cP:h7= *_i32(a,uint32(T)+28)
if U==h7{ai=1
goto g
}
h8= *_i32(a,uint32(T)+24)
if h8==U{goto db
}
h9= *_i32(a,uint32(U)+4)
if h9!=1{goto o
}
ia= *_i32(a,uint32(T)+4)
if ia!=1{goto o
}
cn= *_i32(a,uint32(U)+40)
if 0<=cn{goto o
}
co= *_i32(a,uint32(T)+40)
if 0<=co{goto o
}
ib= *_i32(a,uint32(U)+32)
ic= *_i32(a,uint32(T)+32)
if ib!=ic{goto o
}
if co<cn{goto dc
}
if co<=cn{goto o
}
f= -1
goto c
cQ:f= -2
goto c
db:f= -1
goto c
o:fl=U
dd:cp= *_i32(a,uint32(fl)+24)
if cp==0{goto de
}
if T!=cp{fl=cp
goto dd
}
ai=1
goto g
dc:f=1
goto c
de:f= -1
goto c
af:if uint32(av)<uint32(bn){cN=bn
goto U
}
au=bn
goto G
cx:bn=V+1
goto af
ck:g= -2
goto d
cl:g= -2
goto d
cm:g=0
goto d
j:g=al
goto d
l:iv= *_i32(a,uint32(u)+28)
if iv==v{goto df
}
iw= *_i32(a,uint32(u)+24)
if iw==v{goto dg
}
bk=0
fB= *_i32(a,uint32(u)+20)
if fB!=0{goto dh
}
E=bk
fF=u
di:fG= *_i32(a,uint32(v)+20)
if fG!=0{goto dj
}
fK=v
ak=bk
dk:if fK!=fF{goto dl
}
if ak<=E{cE=v
at=ak
goto ag
}
fL=(ak-E)&7
if fL==0{goto dm
}
fM=ak
fN=v
fO=fL
dn:fP=1
fQ=fM-fP
fR= *_i32(a,uint32(fN)+20)
fS=fO-fP
if fS!=0{fM=fQ
fN=fR
fO=fS
goto dn
}
fT=fQ
cD=fR
do:if 4294967288<uint32(E-ak){cE=cD
at=E
goto ag
}
fU=fT
fV=cD
dp:ix= *_i32(a,uint32(fV)+20)
iy= *_i32(a,uint32(ix)+20)
iz= *_i32(a,uint32(iy)+20)
iA= *_i32(a,uint32(iz)+20)
iB= *_i32(a,uint32(iA)+20)
iC= *_i32(a,uint32(iB)+20)
iD= *_i32(a,uint32(iC)+20)
fW= *_i32(a,uint32(iD)+20)
fX=fU-8
if E<fX{fU=fX
fV=fW
goto dp
}
cE=fW
at=E
ag:if E<=at{cG=u
goto ah
}
fY=(E-at)&7
if fY==0{goto dq
}
fZ=E
f0=u
f1=fY
dr:f2=1
f3=fZ-f2
f4= *_i32(a,uint32(f0)+20)
f5=f1-f2
if f5!=0{fZ=f3
f0=f4
f1=f5
goto dr
}
f6=f3
cF=f4
ds:if 4294967288<uint32(at-E){cG=cF
goto ah
}
f7=f6
f8=cF
dt:iE= *_i32(a,uint32(f8)+20)
iF= *_i32(a,uint32(iE)+20)
iG= *_i32(a,uint32(iF)+20)
iH= *_i32(a,uint32(iG)+20)
iI= *_i32(a,uint32(iH)+20)
iJ= *_i32(a,uint32(iI)+20)
iK= *_i32(a,uint32(iJ)+20)
f9= *_i32(a,uint32(iK)+20)
ga=f7-8
if at<ga{f7=ga
f8=f9
goto dt
}
cG=f9
ah:Y=cG
Z=cE
du:cH= *_i32(a,uint32(Z)+20)
cI= *_i32(a,uint32(Y)+20)
if cH==cI{goto dv
}
if cH==0{goto dw
}
if cI!=0{Y=cI
Z=cH
goto du
}
g= -2
goto d
O:u=i
v=b
goto l
A:n=bd
bg=b
aj=be
bh=bf
goto L
ai:bd=fq
be=fr
bf=0
goto A
co:il= *_i32(a,uint32(b)+20)
fq=il
fr=1
goto ai
cp:fm= *_i32(a,uint32(b)+28)
if fm!=0{goto dx
}
fo=b
dy:cu= *_i32(a,uint32(fo)+20)
if cu==0{goto dz
}
ij= *_i32(a,uint32(cu)+4)
if ij!=1{goto dA
}
cv=cu
fp=2
dB:ik= *_i32(a,uint32(cv)+40)
if ik<0{fq=cv
fr=fp
goto ai
}
bd=b
be=0
bf=W
goto A
cn:ie= *_i32(a,uint32(i)+4)
if ie!=1{goto dC
}
cs= *_i32(a,uint32(b)+40)
if 0<=cs{goto O
}
ct= *_i32(a,uint32(i)+40)
if 0<=ct{goto O
}
ig= *_i32(a,uint32(b)+32)
ih= *_i32(a,uint32(i)+32)
if ig!=ih{goto O
}
if ct<cs{goto dD
}
if ct<=cs{goto dE
}
g= -1
goto d
dC:n=b
bg=H
aj=H
bh=W
goto L
dD:g=1
goto d
dE:n=b
bg=H
aj=H
bh=W
goto L
dx:aF=fm
dF:ii= *_i32(a,uint32(aF)+4)
if ii==1{cv=aF
fp=3
goto dB
}
fn= *_i32(a,uint32(aF)+28)
if fn!=0{aF=fn
goto dF
}
fo=aF
goto dy
dz:bd=b
be=H
bf=W
goto A
dA:bd=b
be=H
bf=W
goto A
B:ir= *_i32(a,uint32(n)+4)
if ir!=1{u=D
v=n
goto l
}
is= *_i32(a,uint32(D)+4)
if is!=1{u=D
v=n
goto l
}
cB= *_i32(a,uint32(n)+40)
if 0<=cB{u=D
v=n
goto l
}
cC= *_i32(a,uint32(D)+40)
if 0<=cC{u=D
v=n
goto l
}
it= *_i32(a,uint32(n)+32)
iu= *_i32(a,uint32(D)+32)
if it!=iu{u=D
v=n
goto l
}
if cC<cB{goto dG
}
if cC<=cB{u=D
v=n
goto l
}
g= -1
goto d
t:if bh!=0{D=i
goto B
}
X=i
as=0
cy=aH
goto ab
cq:if bi==2{im= *_i32(a,uint32(i)+20)
X=im
as=1
cy=i
goto ab
}
if bi!=18{aH=H
goto t
}
g=1
goto d
cr:aG=fs
dH:in= *_i32(a,uint32(aG)+4)
if in==1{cx=aG
fv=3
goto ct
}
ft= *_i32(a,uint32(aG)+28)
if ft!=0{aG=ft
goto dH
}
fu=aG
goto cs
cu:if as==aj{goto dI
}
if aj<as{goto dJ
}
fy= -1
dK:g=fy
goto d
dI:fw=cy
dL:fx= -1
bj= *_i32(a,uint32(fw)+28)
if bj==0{al=fx
goto j
}
if bj==bg{goto dM
}
iq= *_i32(a,uint32(bj)+4)
if iq!=1{fw=bj
goto dL
}
al=fx
goto j
dM:g=1
goto d
dJ:fy=1
goto dK
M:if aj!=3{D=X
goto B
}
if as<2{D=X
goto B
}
fA=X
dN:cA= *_i32(a,uint32(fA)+20)
if cA==0{D=X
goto B
}
if cA!=n{fA=cA
goto dN
}
al= -1
goto j
dG:g=1
goto d
df:g=1
goto d
dg:g= -1
goto d
dh:bl=fB
fC=bk
dO:if bl==v{al=1
goto j
}
fD=fC+1
fE= *_i32(a,uint32(bl)+20)
if fE!=0{bl=fE
fC=fD
goto dO
}
E=fD
fF=bl
goto di
dj:bm=fG
fH=bk
dP:if u==bm{goto dQ
}
fI=fH+1
fJ= *_i32(a,uint32(bm)+20)
if fJ!=0{bm=fJ
fH=fI
goto dP
}
fK=bm
ak=fI
goto dk
dQ:g= -1
goto d
dl:g= -2
goto d
dm:fT=ak
cD=v
goto do
dq:f6=E
cF=u
goto ds
dv:iL= *_i32(a,uint32(Y)+28)
if Z==iL{al=1
goto j
}
iM= *_i32(a,uint32(Y)+24)
if iM==Z{goto dR
}
iN= *_i32(a,uint32(Z)+4)
if iN!=1{goto p
}
iO= *_i32(a,uint32(Y)+4)
if iO!=1{goto p
}
cJ= *_i32(a,uint32(Z)+40)
if 0<=cJ{goto p
}
cK= *_i32(a,uint32(Y)+40)
if 0<=cK{goto p
}
iP= *_i32(a,uint32(Z)+32)
iQ= *_i32(a,uint32(Y)+32)
if iP!=iQ{goto p
}
if cK<cJ{goto dS
}
if cK<=cJ{goto p
}
g= -1
goto d
dw:g= -2
goto d
dR:g= -1
goto d
p:gb=Z
dT:cL= *_i32(a,uint32(gb)+24)
if cL==0{goto dU
}
if Y!=cL{gb=cL
goto dT
}
al=1
goto j
dS:g=1
goto d
dU:g= -1
goto d
cw:gd=V-cq
if 2<=uint32(gd){cM=cq
gf=V
gg=gd
goto cy
}
bn=V
goto af
}
func Fn16399(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,v,i,j,E,F,w,x,q,y,r,k,G,z,l,H int32
var I,J,A,K,B,h,L,n,o,b,c,d,e,N,O,P int32
var s,C,f,g,t,u,Q,D int32
p=0
v= *_i32(a,uint32(l0))
if v!=0{goto e
}
r=p
f:k=Fn18721(m,r+1,4,9129340,897)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if k!=0{goto g
}
D=p
h:return D
e:i=v
j=p
i:E= *_i32(a,uint32(i)+4)
if E!=0{goto j
}
q=j
k:y= *_i32(a,uint32(i)+12)
if y!=0{i=y
j=q
goto i
}
r=q
goto f
j:F= *_i32(a,uint32(i))
w= *_i32(a,uint32(F)+56)
if j<w{goto l
}
x=j
m:q=x
goto k
l:x=w
goto m
b:return 0
g:z= *_i32(a,uint32(l0))
if z!=0{goto n
}
o:h=r
p:L= *_i32(a,uint32(k+h<<2))
if 0<L{goto q
}
r:if 0<h{h=h-1
goto p
}
Fn18829(m,k,9129340,919)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
D=1
goto h
n:l=z
s:H= *_i32(a,uint32(l)+4)
if H!=0{goto t
}
u:B= *_i32(a,uint32(l)+12)
if B!=0{l=B
goto s
}
goto o
t:I= *_i32(a,uint32(l))
J= *_i32(a,uint32(I)+56)
A=k+J<<2
K= *_i32(a,uint32(A))
*_i32(a,uint32(A))=K+1
goto u
q:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l1))
if o==0{goto c
}
if n==0{goto c
}
b=n
c=o
d=n
v:e= *_i32(a,uint32(b)+12)
N= *_i32(a,uint32(b))
O= *_i32(a,uint32(N)+56)
if h!=O{f=c
g=d
goto a
}
P= *_i32(a,uint32(b)+4)
if P==0{f=c
g=d
goto a
}
if b==c{f=c
g=d
goto a
}
s= *_i32(a,uint32(b)+16)
if s!=0{goto w
}
x:if e!=0{goto y
}
z:if b==d{goto A
}
C=d
B: *_i32(a,uint32(c)+12)=b
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=0
f=b
g=C
a:if b==o{t=f
u=g
goto d
}
if e!=0{b=e
c=f
d=g
goto v
}
t=f
u=g
d: *_i32(a,uint32(l0))=u
*_i32(a,uint32(l1))=t
goto r
c:t=o
u=n
goto d
w: *_i32(a,uint32(s)+12)=e
goto x
y: *_i32(a,uint32(e)+16)=s
goto z
A:C=e
goto B
}
func Fn16448(m*base.Module,l0 int32)int32{a:=m.M
var y,z,A,d,b,B,o,C,p,D,E,F,q,G,H,I int32
var J,K,j,L,r,s,t,N,O,P,Q,k,R,S,l,h int32
var T,U,V,i,W,X,Y,Z,aa,ab,ac,ad,e,ae,af,n int32
var ag,u,v,w,f,g,c int32
var x int64
_=P
y=m.G0
z=m.G4
if y-z<65536{goto i
}
A=m.G0
d=A-32
m.G0=d
b= -1
if l0==0{c=b
goto b
}
B= *_i32(a,uint32(l0))
if B!=0{c=b
goto b
}
o= *_i32(a,uint32(l0)+96)
C=base.B2i32(o==1)
*_i32(a,uint32(l0)+124)=C
if o==1{c=b
goto b
}
p=0
*_i32(a,uint32(l0)+124)=p
D= *_i32(a,uint32(l0)+56)
if D==p{goto j
}
H=Fn16903(m,l0,-1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto k
}
N= *_i32(a,uint32(l0)+12)
O= *_i32(a,uint32(N)+68)
P=m.T0[O].(func(*base.Module,int32,int32)int32)(m,l0,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
k=0
if l0==k{l=k
goto e
}
R= *_i32(a,uint32(l0))
if R!=0{l=k
goto e
}
S= *_i32(a,uint32(l0)+128)
l=S
e:if l!=0{goto f
}
h=0
if l0==h{i=h
goto d
}
T= *_i32(a,uint32(l0))
if T!=0{i=h
goto d
}
U= *_i32(a,uint32(l0)+116)
if U!=0{i=h
goto d
}
V= *_i32(a,uint32(l0)+96)
i=base.B2i32(V==0)
d:if i!=0{goto f
}
e=1
g:ae= *_i32(a,uint32(l0)+96)
if ae!=1{c=e
goto b
}
af= *_i32(a,uint32(l0)+124)
if af!=0{c=e
goto b
}
n=Fn17920(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if n==0{f=e
g=2
goto c
}
u=2
if n&-8388608==16777216{goto l
}
v=1
m:if n<0{goto n
}
w=v
o:f=e
g=w
c: *_i32(a,uint32(l0)+124)=g
c=f
b:m.G0=d+32
return c
i:base.Wasm_trap_unreachable()
for{}
j:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9133944,5169,8956968)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
q=0
Fn17930(m,20,144,q,q)
a=m.M
G=m.ExcPending
if G==0{f=b
g=1
goto c
}
a:return 0
k:J= *_i32(a,uint32(l0)+96)
if J!=1{c=b
goto b
}
K= *_i32(a,uint32(l0)+124)
if K!=0{c=b
goto b
}
j=Fn17920(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if j==0{f=b
g=2
goto c
}
r=2
if j&-8388608==16777216{goto p
}
s=1
q:if j<0{goto r
}
t=s
s:f=b
g=t
goto c
p:s=r
goto q
r:t=r
goto s
f:W=int32(*_u8(a,uint32(l0)+2017))
if W&1==0{goto h
}
X=Fn17176(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto h
}
x=0
*_i64(a,uint32(d)+24)=x
*_i64(a,uint32(d)+16)=x
*_i32(a,uint32(d)+12)=l0
Z=Fn16450(m,l0,d+12,10596)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
e=Z
goto g
h:ab= *_i32(a,uint32(l0)+56)
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e=ac
goto g
l:v=u
goto m
n:w=u
goto o
}
func Fn16545(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,d,l,n,o,b,p,q,r,e,s,t,u,v,w int32
var x,y,f,z,A,B,C,D,E,F,G,H,g,I,J,K int32
var L,N,O,P,Q,R,h,c,S,T,i,U,V,W,X,Y int32
var Z,aa,ab,ac int32
_,_,_,_,_,_=n,t,A,J,V,ab
if l1==0{goto c
}
b=Fn17197(m,24127332)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto d
}
v=Fn17205(m,b,108,3,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<=0{goto e
}
switch l2-1{case 0:goto f
case 1:goto g
default:}
Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9134436,424,8943131)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=0
Fn17930(m,20,124,g,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn17198(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9134436,400,8943131)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=0
Fn17930(m,20,786690,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn17198(m,0)
a=m.M
o=m.ExcPending
if o==0{return 0
}
a:return 0
d:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9134436,406,8943131)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=0
Fn17930(m,20,524295,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn17198(m,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
e:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9134436,411,8943131)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=0
Fn17930(m,20,524290,f,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn17198(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
b:if c==0{goto h
}
X= *_i32(a,uint32(l0)+216)
Y=Fn16541(m,X,c,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn18570(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn17198(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return Y
f:L= *_i32(a,uint32(l0)+124)
N= *_i32(a,uint32(l0)+128)
O= *_i32(a,uint32(l0))
P= *_i32(a,uint32(l0)+672)
Q=Fn19136(m,b,L,N,O,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=524297
c=Q
goto b
g:C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(l0)+672)
E=Fn19959(m,b,C,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=524301
c=E
goto b
h:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9134436,428,8943131)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
i=0
Fn17930(m,20,h,i,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn17198(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return 0
}
func Fn16561(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,q,r,s,e,t,u,v,w,x,y,f,g,z,A,h int32
var B,C,D,c,E,F,i,G,H,I,J,K,L,j,k int32
var l,N,d,n,o,p int64
b=Fn16555(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto e
}
u= *_i32(a,uint32(l0)+2596)
l= *_i64(a,uint32(u)+48)
if l==0{goto f
}
d=l
g: *_i64(a,uint32(b)+688)=d
n= *_i64(a,uint32(b)+696)
o=n+d
if uint64(o)<uint64(n){goto h
}
p=o
i: *_i64(a,uint32(b)+704)=p
x= *_i32(a,uint32(l0)+1896)
Fn16556(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=0
*_i32(a,uint32(l0)+1896)=f
if l1==f{goto b
}
g= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(g)+116)
A=int32(*_u8(a,uint32(z)+40))
if A&8!=0{goto c
}
h= *_i32(a,uint32(g))
if h<772{goto c
}
if h!=65536{goto b
}
c:B=Fn16559(m,l0,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto d
}
Fn16556(m,b)
a=m.M
D=m.ExcPending
if D==0{return 0
}
a:return 0
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9122809,440,8736751)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=0
Fn16899(m,l0,80,524308,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
f:v= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(v)+112)
N=m.T0[w].(func(*base.Module)int64)(m)
a=m.M
d=N
goto g
h:p= -1
goto i
d:c= *_i32(a,uint32(l0)+1860)
if 33<=uint32(c){goto j
}
if c!=0{goto k
}
l: *_i32(a,uint32(b)+680)=0
I= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b))=I
J= *_i32(a,uint32(l0)+1860)
*_i32(a,uint32(b)+620)=J
*_i32(a,uint32(l0)+1896)=b
K=int32(*_u8(a,uint32(l0)+225))
if K&2!=0{goto m
}
k=1
n:return k
b: *_i32(a,uint32(b)+584)=0
goto d
j:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9122809,472,8736751)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i=0
Fn16899(m,l0,80,786691,i,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn16556(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
k:base.MemoryCopy(m,b+624,l0+1864,c)
goto l
m:L= *_i32(a,uint32(b)+784)
j=1
*_i32(a,uint32(b)+784)=L|j
k=j
goto n
}
func Fn16636(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,r,i,j,s,t,u,v,w,c,x,b,y,z,A,B int32
var C,l,e,D,f,g,E,F,G,H,I,n,o,J,k,p int32
var K,L,q,d int32
h=0
r=m.G0
i=r+ -64
m.G0=i
j=Fn19828(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if j==0{goto g
}
t=Fn18588(m,j,9323131)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto c
}
v=Fn18592(m,j,i,50,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<=0{f=h
goto e
}
c=Fn19066(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{f=h
goto e
}
b= -360
h:y= *_i32(a,uint32(b)+uint32(_consts[94]))
if c!=y{goto i
}
e=b+24120072
d:D=int32(*_u16(a,uint32(e)+4))
f=D
e:g=0
E= *_i32(a,uint32(l0)+60)
F=Fn16604(m,l0,f,base.B2i32(E==g))
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{d=g
goto b
}
if l2==0{goto c
}
H= *_i32(a,uint32(l0)+1784)
I=int32(*_u8(a,uint32(H)+18))
if I&3==0{goto c
}
switch f-23{case 0:n=794
goto f
case 1:goto j
default:d=g
}
b:m.G0=i- -64
return d
a:return 0
g:d=h
goto b
c:d=1
goto b
k:e=b+24120080
goto d
l:e=b+24120088
goto d
m:e=b+24120096
goto d
n:e=b+24120104
goto d
i:z= *_i32(a,uint32(b)+uint32(_consts[95]))
if z==c{goto k
}
A= *_i32(a,uint32(b)+uint32(_consts[96]))
if A==c{goto l
}
B= *_i32(a,uint32(b)+uint32(_consts[97]))
if B==c{goto m
}
C= *_i32(a,uint32(b)+uint32(_consts[98]))
if C==c{goto n
}
l=b+40
if l!=0{b=l
goto h
}
f=h
goto e
f:o= *_i32(a,uint32(l0)+uint32(_consts[99]))
if o==0{d=g
goto b
}
J= *_i32(a,uint32(l0)+uint32(_consts[100]))
k=J
p=o
o:K= *_i32(a,uint32(k))
L= *_i32(a,uint32(K)+28)
if n==L{goto c
}
q=p-1
if q!=0{k=k+4
p=q
goto o
}
d=g
goto b
j:n=795
goto f
}
func Fn16999(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,e,t,f,u,v,g,w,x,y,h,z,b,A,B int32
var i,C,c int32
var j,D,k,E,l,F,n,G,o,H,p,I,q,J,d int64
if l1==0{goto c
}
f= *_i32(a,uint32(l1)+4)
if f&-257!=2{goto d
}
if 256<=uint32(f){goto e
}
b= *_i32(a,uint32(l1))
if 9<=uint32(b){goto f
}
c= *_i32(a,uint32(l1)+8)
if c==0{goto g
}
if b==0{d=0
goto b
}
j=int64(*_u8(a,uint32(c)))
if b==1{d=j
goto b
}
D=int64(*_u8(a,uint32(c)+1))
k=D|j<<8
if b==2{d=k
goto b
}
E=int64(*_u8(a,uint32(c)+2))
l=E|k<<8
if b==3{d=l
goto b
}
F=int64(*_u8(a,uint32(c)+3))
n=F|l<<8
if b==4{d=n
goto b
}
G=int64(*_u8(a,uint32(c)+4))
o=G|n<<8
if b==5{d=o
goto b
}
H=int64(*_u8(a,uint32(c)+5))
p=H|o<<8
if b==6{d=p
goto b
}
I=int64(*_u8(a,uint32(c)+6))
q=I|p<<8
if b==7{d=q
goto b
}
J=int64(*_u8(a,uint32(c)+7))
d=J|q<<8
b: *_i64(a,uint32(l0))=d
return 1
c:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9121468,381,9392846)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=0
Fn17930(m,13,786690,e,e)
a=m.M
t=m.ExcPending
if t==0{return 0
}
a:return 0
d:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9121468,385,9392846)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=0
Fn17930(m,13,225,g,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
e:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9121468,389,9392846)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=0
Fn17930(m,13,226,h,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
f:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9121468,228,9392891)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=0
Fn17930(m,13,223,i,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
g:return 0
}
func Fn17030(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,t,a,u,v,f,w,x,g,y,z,h,A,B,i,C int32
var e,D,j,E,F,k,G,H,I,J,l,K,L,n,N,O int32
var o,p,P,Q,q,r,R,S,s,d int32
_,_,_=u,y,K
c=l0
t=m.G0
a=t-48
m.G0=a
if 65536<=uint32(c){goto d
}
if 256<=uint32(c){goto e
}
*(*uint8)(unsafe.Add(b,uint32(a)+47))=uint8(c)
if 128<=uint32(c){goto f
}
C=int32(*(*uint16)(unsafe.Add(b,uint32(c<<1)+uint32(_consts[101]))))
e=C&l1
g:if e&97!=0{goto h
}
if e&1030!=0{goto i
}
if c!=92{goto c
}
if l1&1039==0{goto c
}
p=2
P=Fn17026(m,l3,9165819,p)
b=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto j
}
q= -1
k:d=q
b:m.G0=a+48
return d
d: *(*int32)(unsafe.Add(b,uint32(a)))=c
u=Fn17239(m,a+36,11,9173625,a)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
f=10
w=Fn17026(m,l3,a+36,f)
b=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto l
}
g= -1
m:d=g
goto b
a:return 0
l:g=f
goto m
e: *(*int32)(unsafe.Add(b,uint32(a)+16))=c
y=Fn17239(m,a+36,11,9173633,a+16)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
h=6
A=Fn17026(m,l3,a+36,h)
b=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto n
}
i= -1
o:d=i
goto b
n:i=h
goto o
f:e=l1&4
goto g
h:if e&8!=0{goto p
}
G=Fn17026(m,l3,9165863,1)
b=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{d= -1
goto b
}
I=Fn17026(m,l3,a+47,1)
b=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto q
}
l= -1
r:d=l
goto b
p:if l2!=0{goto s
}
t:j=1
E=Fn17026(m,l3,a+47,j)
b=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto u
}
k= -1
v:d=k
goto b
s:D=1
*(*uint8)(unsafe.Add(b,uint32(l2)))=uint8(D)
goto t
u:k=j
goto v
q:l=2
goto r
i: *(*int32)(unsafe.Add(b,uint32(a)+32))=c
K=Fn17239(m,a+36,11,9176481,a+32)
b=m.M
L=m.ExcPending
if L!=0{goto a
}
n=3
N=Fn17026(m,l3,a+36,n)
b=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto w
}
o= -1
x:d=o
goto b
w:o=n
goto x
c:r=1
R=Fn17026(m,l3,a+47,r)
b=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto y
}
s= -1
z:d=s
goto b
j:q=p
goto k
y:s=r
goto z
}
func Fn17280(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,j,u,k,l,c,n,O,v,o,g,w,P,x,b,y int32
var Q,R,S,z,p,T,A,B,q,C,D,E,U,F,G,V int32
var W,H,X,Y,I,J,r,K,h,Z,i,s,aa,L,t,N int32
var ab,d,ac,ad,e int32
f=0
if l1==f{goto e
}
j=int32(*_u8(a,uint32(l1)))
if j==0{e=j
goto c
}
if j==45{goto f
}
k=l1
l=f
g:c=f
n=28
h:O=int32(*_i8(a,uint32(k+c)))
if uint32(O-48)<10{goto i
}
if c==0{goto d
}
o=c+l
if l0==0{e=o
goto c
}
g= *_i32(a,uint32(l0))
if g==0{goto j
}
x=0
*_i32(a,uint32(g)+4)=x
*_i32(a,uint32(g)+12)=x
b=g
k:if 536870904<uint32(c){d=b
goto a
}
y=int32(uint32(n)>>5)
Q= *_i32(a,uint32(b)+8)
if Q<y{goto l
}
m:z=0
p=9
T=base.I32_div_u_s(c,p)
A=T*p
if c!=A{goto n
}
B=z
o:q=k
C=B
D=z
E=c+1
p:U=int32(*_i8(a,uint32(q)))
F=U+D*10-48
G=C+1
if G!=9{goto q
}
V=Fn17399(m,b,1000000000)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V==0{d=b
goto a
}
H=0
X=Fn17397(m,b,F)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X==0{d=b
goto a
}
I=H
J=H
r:r=1
K=E-r
if uint32(r)<uint32(K){q=q+r
C=I
D=J
E=K
goto p
}
h= *_i32(a,uint32(b)+4)
if 0<h{goto s
}
N=h
t:if N==0{goto u
}
v: *_i32(a,uint32(l0))=b
ab= *_i32(a,uint32(b)+4)
if ab==0{e=o
goto c
}
*_i32(a,uint32(b)+12)=l
e=o
c:return e
e:return 0
f:u=1
k=l1+u
l=u
goto g
a:ac= *_i32(a,uint32(l0))
if ac!=0{e=0
goto c
}
Fn17307(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
return 0
d:d=f
goto a
i:v=c+1
if v!=536870912{c=v
n=n+4
goto h
}
goto d
j:w=Fn17308(m)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if w!=0{b=w
goto k
}
return 0
b:return 0
l:R=Fn17310(m,b,y)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R==0{d=b
goto a
}
goto m
n:B=A-c+p
goto o
q:I=G
J=F
goto r
s:Z= *_i32(a,uint32(b))
i=h
s=Z+h<<2-4
w:aa= *_i32(a,uint32(s))
if aa!=0{t=i
goto x
}
L=1
if L<i{i=i-L
s=s-4
goto w
}
t=0
x: *_i32(a,uint32(b)+4)=t
N=t
goto t
u: *_i32(a,uint32(b)+12)=0
goto v
}
func Fn17350(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,y,a1,z,b,A,h,a2,a3,B,ac,C,D,ad,ae,c int32
var d,e,af,i,E,F,G,ag,ah,ai,l,H,I,J,K,j int32
var aj,n,L,ak,al,k,o,p,q,r,N,O,am,s,t,an int32
var ao,P,Q,R,ap,aq,a4,ar,as,at,au,av,aw,ax,ay,az int32
var S,T,aA,f,g,U,aB,a5,aC,aD,aE,aF,a6,aG,V,a7 int32
var aH,W,a8,aI,X,aJ,aK,aL,Y,u,a9 int32
var aM,aN,ba,bb,aO,bc,bd,v,aP,be,bf,aQ,bg,bh,aR,Z int64
var aS,aT,bi,bj,aU,aa,aV,bk,bl,aW,bm,bn,w,aX,bo,bp int64
var aY,bq,br,aZ,a0,ab int64
_=a1
x= *_i32(a,uint32(l1)+4)
y= *_i32(a,uint32(l2)+4)
a1=base.B2i32(x<y)
if x<y{goto c
}
z=l2
d:b= *_i32(a,uint32(z)+4)
if x<y{goto e
}
A=l1
f:h= *_i32(a,uint32(A)+4)
a2=Fn17313(m,l0,h+1)
a=m.M
a3=m.ExcPending
if a3!=0{goto g
}
if a2==0{goto h
}
*_i32(a,uint32(l0)+4)=h
if h!=0{goto i
}
j: *_i32(a,uint32(l0)+12)=0
return 1
c:z=l1
goto d
e:A=l2
goto f
g:return 0
h:return 0
i:B= *_i32(a,uint32(l0))
ac=b<<2
C=B+ac
D= *_i32(a,uint32(A))
ad= *_i32(a,uint32(z))
aM=0
ae=0
if b<=ae{goto k
}
if 4<=uint32(b){goto l
}
H=B
I=D
J=ad
K=b
aS=aM
m:aT=aS
j=ae
aj=K
n:bi=int64(*_u32(a,uint32(J+j)))
bj=int64(*_u32(a,uint32(I+j)))
aU=bi+(aT+bj)
*_u32(a,uint32(H+j))=uint32(aU)
aa=int64(uint64(aU)>>32)
n=j+4
L=aj-1
if L!=0{aT=aa
j=n
aj=L
goto n
}
if uint32(K)<4{ab=aa
goto a
}
ak=0
al=ak
aV=aa
k=ak
o:o=k+(H+n)
p=k+(J+n)
bk=int64(*_u32(a,uint32(p)))
q=k+(I+n)
bl=int64(*_u32(a,uint32(q)))
aW=bk+(aV+bl)
*_u32(a,uint32(o))=uint32(aW)
r=4
bm=int64(*_u32(a,uint32(p+r)))
bn=int64(*_u32(a,uint32(q+r)))
w=32
aX=bm+(bn+int64(uint64(aW)>>(uint(w)%64)))
*_u32(a,uint32(o+r))=uint32(aX)
N=8
bo=int64(*_u32(a,uint32(p+N)))
bp=int64(*_u32(a,uint32(q+N)))
aY=bo+(bp+int64(uint64(aX)>>(uint(w)%64)))
*_u32(a,uint32(o+N))=uint32(aY)
O=12
bq=int64(*_u32(a,uint32(p+O)))
br=int64(*_u32(a,uint32(q+O)))
aZ=bq+(br+int64(uint64(aY)>>(uint(w)%64)))
*_u32(a,uint32(o+O))=uint32(aZ)
a0=int64(uint64(aZ)>>(uint(w)%64))
am=al+r
if L!=am{al=am
aV=a0
k=k+16
goto o
}
ab=a0
a:s=base.I32_wrap_i64(ab)
p:t=h-b
if t==0{Y=C
u=s
goto b
}
an=D+ac
ao=t&3
if ao!=0{goto q
}
az=an
S=C
T=s
aA=t
r:if 4294967292<uint32(b-h){Y=S
u=T
goto b
}
f=az
g=S
U=T
aB=aA
s:a5= *_i32(a,uint32(f))
aC=a5+U
*_i32(a,uint32(g))=aC
aD=4
aE=0
aF=base.B2i32(aC==aE)&U
a6= *_i32(a,uint32(f+aD))
aG=aF+a6
*_i32(a,uint32(g+aD))=aG
if aG!=0{goto t
}
V=aF
u:a7= *_i32(a,uint32(f+8))
aH=V+a7
*_i32(a,uint32(g+8))=aH
if aH!=0{goto v
}
W=V
w:a8= *_i32(a,uint32(f+12))
aI=W+a8
*_i32(a,uint32(g+12))=aI
if aI!=0{goto x
}
X=W
y:aJ=16
aK=g+aJ
aL=aB-4
if aL!=0{f=f+aJ
g=aK
U=X
aB=aL
goto s
}
Y=aK
u=X
b: *_i32(a,uint32(Y))=u
a9= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=a9+u
goto j
k:s=0
goto p
l:c=B
d=D
e=ad
af=b
aN=aM
z:ba=int64(*_u32(a,uint32(e)))
bb=int64(*_u32(a,uint32(d)))
aO=ba+(aN+bb)
*_u32(a,uint32(c))=uint32(aO)
i=4
bc=int64(*_u32(a,uint32(e+i)))
bd=int64(*_u32(a,uint32(d+i)))
v=32
aP=bc+bd+int64(uint64(aO)>>(uint(v)%64))
*_u32(a,uint32(c+i))=uint32(aP)
E=8
be=int64(*_u32(a,uint32(e+E)))
bf=int64(*_u32(a,uint32(d+E)))
aQ=be+bf+int64(uint64(aP)>>(uint(v)%64))
*_u32(a,uint32(c+E))=uint32(aQ)
F=12
bg=int64(*_u32(a,uint32(e+F)))
bh=int64(*_u32(a,uint32(d+F)))
aR=bg+bh+int64(uint64(aQ)>>(uint(v)%64))
*_u32(a,uint32(c+F))=uint32(aR)
Z=int64(uint64(aR)>>(uint(v)%64))
G=16
ag=c+G
ah=e+G
ai=d+G
l=af-i
if uint32(i)<=uint32(l){c=ag
d=ai
e=ah
af=l
aN=Z
goto z
}
if l==0{ab=Z
goto a
}
H=ag
I=ai
J=ah
K=l
aS=Z
goto m
q:P=an
Q=C
R=s
ap=ao
aq=t
A:a4= *_i32(a,uint32(P))
ar=a4+R
*_i32(a,uint32(Q))=ar
as=4
at=Q+as
au=P+as
av=1
aw=aq-av
ax=base.B2i32(ar==0)&R
ay=ap-av
if ay!=0{P=au
Q=at
R=ax
ap=ay
aq=aw
goto A
}
az=au
S=at
T=ax
aA=aw
goto r
t:V=aE
goto u
v:W=0
goto w
x:X=0
goto y
}
func Fn17476(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,c,b,q,r,s,g,t,h,u,f,v,w,x,d,n int32
var y,z,i,A,B,C,D,E,F,G,H,I,j,J,k,K int32
var L,l,N,o,e int32
p=m.G0
c=p-4112
m.G0=c
b=Fn17468(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto f
}
*_i64(a,uint32(c)+20)=0
*_i32(a,uint32(c)+16)=8916628
h=Fn19446(m,b,c+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
if b==f{d=f
goto c
}
if h<0{d=f
goto c
}
v= *_i32(a,uint32(b))
if v<=h{d=f
goto c
}
w= *_i32(a,uint32(b)+4)
x= *_i32(a,uint32(w+h<<2))
d=x
c:if d!=0{goto g
}
h:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9131723,609,8450609)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
Fn17930(m,13,206,i,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b!=0{goto i
}
j:Fn19451(m,b,11071)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=i
b:m.G0=c+4112
return e
a:return 0
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9131723,604,8450609)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,13,207,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=g
goto b
k:C=Fn37990(m,n,8749369)
a=m.M
if C!=0{goto l
}
if b!=0{goto m
}
n:Fn19451(m,b,11071)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
j=Fn17207(m,l0,c+16,4096)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if 0<j{goto o
}
o=j
p:e=base.B2i32(o==0)
goto b
g:n= *_i32(a,uint32(d)+4)
if n!=0{goto k
}
goto h
i: *_i32(a,uint32(b)+24)=11070
goto j
l:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9131723,614,8450609)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c))=F
Fn17930(m,13,205,8627028,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b!=0{goto q
}
r:Fn19451(m,b,11071)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=0
goto b
q: *_i32(a,uint32(b)+24)=11070
goto r
m: *_i32(a,uint32(b)+24)=11070
goto n
o:k=j
s:if l1==0{goto d
}
K=Fn17210(m,l1,c+16,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==k{goto d
}
e=0
goto b
e:o=l
goto p
d:l=Fn17207(m,l0,c+16,4096)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<l{k=l
goto s
}
goto e
goto e
}
func Fn18192(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,c,p,q,r,g,s,h,i,t,u,v,w,x,d int32
var y,z,j,A,B,C,e,D,E,F,k,G,f,H,I,J int32
var K,l,L,N,O,P,Q,R,S,T,U,V,W,n int32
o=m.G0
b=o-16
m.G0=b
*_i32(a,uint32(b)+12)=0
c=Fn17051(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{goto c
}
h=c+8
i= *_i32(a,uint32(l1)+12)
t= *_i32(a,uint32(l1)+8)
if t==24179644{goto d
}
w=Fn18175(m,i,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=w
e: *_i32(a,uint32(c))=d
if d<=0{goto f
}
*_i32(a,uint32(c)+4)=16
B= *_i32(a,uint32(l1)+12)
C= *_i32(a,uint32(B)+72)
e=Fn17002(m,C,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e==0{goto g
}
f=Fn17111(m,e,b+12)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17055(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if f<=0{goto h
}
N= *_i32(a,uint32(l1)+8)
O= *_i32(a,uint32(N))
P=Fn19055(m,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+12)
S=Fn17072(m,l0,P,16,c,R,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{n=1
goto i
}
U= *_i32(a,uint32(b)+12)
Fn18831(m,U,f,9128737,217)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:Fn17052(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
n=0
i:m.G0=b+16
return n
a:return 0
c:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9128737,187,8973069)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
Fn17930(m,5,524301,g,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
d:u=Fn18177(m,i,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=u
goto e
f:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9128737,193,8973069)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j=0
Fn17930(m,5,524301,j,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9128737,202,8973069)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k=0
Fn17930(m,5,106,k,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
h:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9128737,211,8973069)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l=0
Fn17930(m,5,106,l,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
goto b
}
func Fn18292(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,N,O,P,c,n,e,h,d,Q,b,R,S,T,U,w int32
var x,V,y,W,X,Y,Z,o,z,aa,ab,ac,ad,ae,af,A int32
var B,C,ag,ah,ai,D,i,j,aj,ak,al,am,an,ao,E,ap int32
var F,p,aq,k,G,l,q,r,H,I,ar,as,s,t,u,J int32
var at,au,v,av,aw,K,L,ax,g int32
f=0
N=m.G0
O=m.G4
if N-O<65536{goto h
}
P=m.G0
c=P-16
m.G0=c
n=0
*_i32(a,uint32(c)+12)=n
*_i32(a,uint32(c)+8)=n
if l0==n{g=f
goto c
}
e= *_i32(a,uint32(l0)+12)
if e==0{g=f
goto c
}
h= *_i32(a,uint32(e)+8)
if h==0{g=f
goto c
}
d=Fn18877(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if d==0{g=f
goto c
}
b=Fn17281(m,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if b==0{goto b
}
Fn17286(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn17717(m,h,d,0,b,c+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto i
}
w= *_i32(a,uint32(e)+16)
x= *_i32(a,uint32(e)+12)
if x!=0{goto j
}
o=4
k:if w!=0{goto l
}
B=o
m:C=Fn18887(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=m.T0[l2].(func(*base.Module,int32,int32,int32)int32)(m,l1,B,C)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
i=C
j=ah
d:Fn18878(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn18935(m,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(c)+12)
Fn18829(m,al,9128758,589)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(c)+8)
Fn18829(m,an,9128758,590)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if b!=0{goto n
}
e:Fn17285(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
g=j
c:m.G0=c+16
return g
h:base.Wasm_trap_unreachable()
for{}
a:return 0
b:D=0
i=D
j=D
goto d
i:i=0
j=f
goto d
j:V= *_i32(a,uint32(e)+24)
y=Fn17795(m,h,x,V,c+12,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if y==0{goto b
}
X= *_i32(a,uint32(c)+12)
Y=Fn18886(m,d,9137268,X,y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto b
}
o=6
goto k
l:z=Fn17763(m,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if z<=0{goto b
}
ab=Fn18884(m,d,w,int32(uint32(z+7)>>3))
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto b
}
ad= *_i32(a,uint32(e)+32)
ae=Fn18879(m,d,8862317,int32(uint32(ad)>>12)&1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{B=o|129
goto m
}
A=0
i=A
j=A
goto d
n:E= *_i32(a,uint32(b)+36)
if E!=0{goto o
}
ap= *_i32(a,uint32(b)+24)
F=ap-1
*_i32(a,uint32(b)+24)=F
p= *_i32(a,uint32(b)+32)
aq= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(aq+F<<2))
if uint32(p)<=uint32(k){goto f
}
G= *_i32(a,uint32(b)+12)
l=p-k
*_i32(a,uint32(b)+12)=G-l
q=1
r=(G-q)&15
if l&q==0{s=l
t=r
goto g
}
H=1
I=l-H
if r!=0{s=I
t=r-H
goto g
}
ar= *_i32(a,uint32(b)+4)
as= *_i32(a,uint32(ar)+320)
*_i32(a,uint32(b)+4)=as
s=I
t=15
g:if p==k+q{goto f
}
u=t
J=s
p:if u==0{goto q
}
v=u-1
r:if v!=0{goto s
}
av= *_i32(a,uint32(b)+4)
aw= *_i32(a,uint32(av)+320)
*_i32(a,uint32(b)+4)=aw
K=15
t:L=J-2
if L!=0{u=K
J=L
goto p
}
f: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=k
goto e
o: *_i32(a,uint32(b)+36)=E-1
goto e
q:at= *_i32(a,uint32(b)+4)
au= *_i32(a,uint32(at)+320)
*_i32(a,uint32(b)+4)=au
v=15
goto r
s:K=v-1
goto t
}
func Fn18388(m*base.Module,l0 int32)int32{a:=m.M
var g,u,b,v,n,c,w,x,y,z,A,o,B,C,D,d int32
var E,F,G,h,H,p,q,r,I,J,K,L,s,N,O,P int32
var i,Q,R,S,j,T,e,f,U,k,l,V,t int32
g=0
u=m.G0
b=u-16
m.G0=b
v= *_i32(a,uint32(l0)+48)
if v!=0{goto d
}
d=Fn17099(m,24125804)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if d==0{goto e
}
p= *_i32(a,uint32(l0)+8)
if p!=0{goto f
}
Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9118696,170,9366948)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
j=0
Fn17930(m,6,118,j,j)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=j
f=d
b:Fn17071(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
k=0
l=e
c:Fn18110(m,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
t=k
g:m.G0=b+16
return t
d:n=0
*_i32(a,uint32(b)+12)=n
*_i32(a,uint32(b)+8)=n
c=Fn18118(m,l0,135,9234060,8704223)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{e=c
f=g
goto b
}
x=Fn18100(m,c,b+12,b+8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{e=c
f=g
goto b
}
z= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=z
A= *_i32(a,uint32(b)+8)
o=Fn17069(m,b+4,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+12)
Fn18829(m,C,9118696,149)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if o==0{e=c
f=g
goto b
}
k=o
l=c
goto c
a:return 0
e:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9118696,155,9366948)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=0
Fn17930(m,6,524301,h,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
t=h
goto g
f:q= *_i32(a,uint32(p)+40)
if q!=0{goto h
}
Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9118696,166,9366948)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
i=0
Fn17930(m,6,144,i,i)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e=i
f=d
goto b
h:r=0
I=m.T0[q].(func(*base.Module,int32,int32)int32)(m,d,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto i
}
Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9118696,162,9366948)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
s=0
Fn17930(m,6,146,s,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=r
f=d
goto b
i:k=d
l=r
goto c
}
func Fn18455(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,b,c,o,p,f,q,h,r,s,g,t,u,v,d,w int32
var i,x,y,z,A,B,j,C,D,k,E,F,G,H,I,J int32
var l,K,L,N,O,P,Q,R,e int32
_,_,_=x,z,L
n=m.G0
b=n-16
m.G0=b
c= *_i32(a,uint32(l0)+12)
if c==0{goto f
}
h= *_i32(a,uint32(l0)+8)
if h&2048!=0{goto g
}
u= *_i32(a,uint32(c))
if u!=128{goto b
}
v= *_i32(a,uint32(c)+24)
if v==0{goto b
}
d= *_i32(a,uint32(c)+20)
if d==0{goto b
}
w= *_i32(a,uint32(d)+84)
if w==0{goto b
}
i= *_i32(a,uint32(d)+8)
if l1==0{goto h
}
*_i32(a,uint32(l0)+8)=h|2048
z=Fn17932(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l2))
j=B
i:C= *_i32(a,uint32(c)+24)
D= *_i32(a,uint32(d)+84)
k=m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,C,l1,l2,j,l3,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if 0<k{goto d
}
F=Fn17934(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto d
}
Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9124258,482,8750732)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(d)+4)
if i!=0{goto j
}
l=9844351
k: *_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=J
Fn17930(m,6,234,8608770,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d:L=Fn17935(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=k
c:m.G0=b+16
return e
f:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9124258,459,8750732)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,6,134,f,f)
a=m.M
q=m.ExcPending
if q==0{e=f
goto c
}
a:return 0
g:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9124258,464,8750732)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,6,188,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=g
goto c
b:if l1==0{goto e
}
O=Fn18452(m,l0,l3,l4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if 0<O{goto e
}
e=0
goto c
h:x=Fn17932(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j=0
goto i
j:l=i
goto k
e:Q=Fn18454(m,l0,l1,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=Q
goto c
}
func Fn18653(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,b,p,q,g,r,s,t,u,h,v,i,w,x,j,y int32
var d,k,e,l,z,A,B,C,D,n,f,E,F,G,H,I int32
var c int32
o=m.G0
b=o-32
m.G0=b
if l0==0{goto c
}
s= *_i32(a,uint32(l0))
if s!=64{goto d
}
i= *_i32(a,uint32(l0)+24)
if i==0{goto e
}
d= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(d)+8)
if k!=0{goto f
}
e=9844351
g:l= *_i32(a,uint32(d)+68)
if l==0{goto h
}
if l1!=0{goto i
}
n=0
j:f=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,i,l1,l2,n,l3,l4)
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
Fn17929(m,9131334,1207,8654873)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=H
Fn17930(m,6,234,8608535,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=f
b:m.G0=b+32
return c
c:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9131334,1182,8654873)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=0
Fn17930(m,6,786690,g,g)
a=m.M
r=m.ExcPending
if r==0{c= -1
goto b
}
a:return 0
d:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9131334,1187,8654873)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,6,151,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= -1
goto b
e:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9131334,1192,8654873)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=0
Fn17930(m,6,150,j,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c= -2
goto b
f:e=k
goto g
h:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9131334,1199,8654873)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=B
Fn17930(m,6,237,8608535,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c= -2
goto b
i:D= *_i32(a,uint32(l2))
n=D
goto j
}
func Fn18783(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,h,u,v,w,j,x,k,y,l,c,z,d,A,B,C int32
var D,n,E,F,G,o,H,p,b,I,i,J,K,L,N,O int32
var q,P,Q,r,R,s,S,t,T,U,e,f int32
_=T
g= -1
h=Fn18740(m,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h==0{f=g
goto b
}
if 18<=uint32(l0){goto e
}
k= *_i32(a,uint32(h))
if k==0{f=g
goto b
}
y= *_i32(a,uint32(k))
if base.B2i32(y==1)==0{f=g
goto b
}
l=h+l0<<2
c=l+4
z= *_i32(a,uint32(l)+4)
if z!=0{goto d
}
d=Fn19435(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d!=0{goto f
}
g: *_i32(a,uint32(c))=d
if d!=0{goto h
}
n=0
i:Fn19439(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c))=0
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9134398,175,8429187)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
o=0
Fn17930(m,15,524303,o,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e= -1
c:f=e
b:return f
a:return 0
e:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9134398,37,8809639)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=0
Fn17930(m,15,524550,j,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return-1
d:p= -1
b=Fn18826(m,24,9134398,180)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if b==0{e=p
goto c
}
*_i32(a,uint32(b)+20)=l3
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+4)=l1
i=0
*_i32(a,uint32(b))=i
*_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+8)=i
J= *_i32(a,uint32(c))
K=Fn19448(m,J,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto j
}
r= *_i32(a,uint32(c))
if r==0{goto k
}
R= *_i32(a,uint32(r))
s=R
l:S= *_i32(a,uint32(c))
t=s-1
T=Fn19454(m,S,t,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e=t
goto c
f: *_i32(a,uint32(d)+24)=11621
goto g
h:B=Fn19448(m,d,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto d
}
D= *_i32(a,uint32(c))
n=D
goto i
j:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9134398,191,8429187)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
q=0
Fn17930(m,15,524303,q,q)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn18829(m,b,9134398,192)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e=p
goto c
k:s= -1
goto l
}
func Fn19133(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,t,u,b,d,j,v,k,w,e,x,y,z,l int32
var A,B,C,n,D,f,E,g,h,o,F,G,H,i,I,J int32
var K,L,N,O,p,P,c,Q int32
q=m.G0
r=m.G4
if q-r<65536{goto f
}
s=m.G0
m.G0=s-32
t= *_i32(a,uint32(l0)+48)
if t!=0{goto g
}
h= *_i32(a,uint32(l0)+8)
if h==0{goto c
}
o= *_i32(a,uint32(h)+100)
if o!=0{goto h
}
H= *_i32(a,uint32(h)+40)
if H==0{goto c
}
i=Fn18388(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if i==0{c=0
goto b
}
J=Fn17070(m,i,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17071(m,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=J
b:Q=m.G0
m.G0=Q+32
return c
f:base.Wasm_trap_unreachable()
for{}
g:u=m.G0
b=u-16
m.G0=b
d=24338288
i:j= *_i32(a,uint32(d))
if j!=0{goto j
}
Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9124619,69,9073528)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n=0
Fn17930(m,13,196,n,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k:g= -1
d:m.G0=b+16
c=g
goto b
e:Fn18110(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if f== -1{d=d+8
goto i
}
g=f
goto d
j: *_i32(a,uint32(b)+12)=2147483647
if l1!=0{goto l
}
k=0
m:w= *_i32(a,uint32(d+4))
e=Fn18118(m,l0,135,j,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e==0{goto k
}
y=Fn18100(m,e,l1,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto n
}
l= *_i32(a,uint32(b)+12)
if k==0{f=l
goto e
}
Fn18110(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=l^2147483647
goto d
l:v= *_i32(a,uint32(l1))
k=v
goto m
a:return 0
n:f= -1
goto e
c:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9124619,127,8786642)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
p=0
Fn17930(m,13,167,p,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c= -1
goto b
h:F=m.T0[o].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=F
goto b
}
func Fn19203(m*base.Module,l0 int32){a:=m.M
var e,E,r,s,F,G,H,I,J,K,t,L,N,O,j,P int32
var Q,R,S,T,U,V,W,X,q,Y,Z,aa,ab,ac,ad,ae int32
var af,b,c,d,ag,u,f,k,ah,ai,aj,l,ak,al,v,am int32
var w,an,x,g,n,ao,ap,aq,o,ar,as,at,y,au,z,av int32
var A,B,h,p,aw,ax,ay,i,C,az,D int32
_,_=ak,as
e=0
if l0==e{goto b
}
E= *_i32(a,uint32(l0)+20)
if E==0{goto b
}
r= *_i32(a,uint32(l0)+28)
s= *_i32(a,uint32(l0)+24)
F= *_i32(a,uint32(l0)+16)
G=Fn19065(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=24{goto g
}
t=24
h:L= *_i32(a,uint32(l0)+20)
N= *_i32(a,uint32(L+t))
j=N
i:P= *_i32(a,uint32(l0)+16)
Q=Fn19065(m,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=22{goto j
}
k:V= *_i32(a,uint32(l0)+20)
W= *_i32(a,uint32(V)+16)
q=W
l:Y= *_i32(a,uint32(l0)+16)
Z=Fn19065(m,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=22{goto m
}
n:ae= *_i32(a,uint32(l0)+20)
af= *_i32(a,uint32(ae)+8)
b=j
c=af
d=q
c:if c==0{goto o
}
ag= *_i32(a,uint32(c))
u=ag
p:if 0<u{goto q
}
r:if b==0{goto s
}
an= *_i32(a,uint32(b))
x=an
t:if 0<x{goto u
}
v:if d==0{goto w
}
av= *_i32(a,uint32(d))
A=av
x:if A<=0{goto b
}
if l0!=0{goto y
}
B=0
z:h=0
A:p=0
if d==p{i=p
goto d
}
if h<0{i=p
goto d
}
aw= *_i32(a,uint32(d))
if aw<=h{i=p
goto d
}
ax= *_i32(a,uint32(d)+4)
ay= *_i32(a,uint32(ax+h<<2))
i=ay
d:if i!=0{goto B
}
C:C=h+1
if d==0{goto D
}
az= *_i32(a,uint32(d))
D=az
E:if C<D{h=C
goto A
}
b:return
F:O= *_i32(a,uint32(l0)+20)
if O==0{b=e
c=e
d=e
goto c
}
j=e
goto i
a:return
g:I= *_i32(a,uint32(l0)+16)
J=Fn19065(m,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=23{goto F
}
t=4
goto h
G:X= *_i32(a,uint32(l0)+20)
if X!=0{q=e
goto l
}
b=j
c=e
d=e
goto c
j:S= *_i32(a,uint32(l0)+16)
T=Fn19065(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=24{goto G
}
goto k
m:ab= *_i32(a,uint32(l0)+16)
ac=Fn19065(m,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=24{b=j
c=e
d=q
goto c
}
goto n
o:u= -1
goto p
q:f=0
H:k=0
if c==k{l=k
goto e
}
if f<0{l=k
goto e
}
ah= *_i32(a,uint32(c))
if ah<=f{l=k
goto e
}
ai= *_i32(a,uint32(c)+4)
aj= *_i32(a,uint32(ai+f<<2))
l=aj
e:ak=Fn20026(m,l,s,r)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
v=f+1
if c==0{goto I
}
am= *_i32(a,uint32(c))
w=am
J:if v<w{f=v
goto H
}
goto r
I:w= -1
goto J
s:x= -1
goto t
u:g=0
K:n=0
if b==n{o=n
goto f
}
if g<0{o=n
goto f
}
ao= *_i32(a,uint32(b))
if ao<=g{o=n
goto f
}
ap= *_i32(a,uint32(b)+4)
aq= *_i32(a,uint32(ap+g<<2))
o=aq
f:ar= *_i32(a,uint32(o)+16)
as=Fn20026(m,ar,s,r)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
y=g+1
if b==0{goto L
}
au= *_i32(a,uint32(b))
z=au
M:if y<z{g=y
goto K
}
goto v
L:z= -1
goto M
w:A= -1
goto x
y:B=l0+24
goto z
B: *_i32(a,uint32(i)+32)=B
goto C
D:D= -1
goto E
}
func Fn19240(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,h,x,c,o,b,y,z,A,p,i,B,C,D,e,E int32
var q,r,F,f,k,g,s,l,j,G,H,I,d,J,t,u int32
var K,L,N,O,P,Q,v,n int32
var R,S,T,U,V,W int64
w=m.G0
h=w-16
m.G0=h
if l1==0{goto f
}
x= *_i32(a,uint32(l1))
c=x
g:if c<=1{goto h
}
o=c
i:b=Fn18826(m,o*24+8,9131281,321)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b==0{goto j
}
Fn19455(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*_u8(a,uint32(b)+4))
p=A& -2
*_u8(a,uint32(b)+4)=uint8(p)
if c<=0{goto c
}
i=0
if l1==i{e=i
goto d
}
B= *_i32(a,uint32(l1))
if B<=i{e=i
goto d
}
C= *_i32(a,uint32(l1)+4)
D= *_i32(a,uint32(C+0))
e=D
d:R= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+16)=R
S= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+24)=S
T= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=T
E=int32(*_u8(a,uint32(b)+20))
q=1
r=E&q|p
*_u8(a,uint32(b)+4)=uint8(r)
if c==q{goto c
}
F= *_i32(a,uint32(b)+8)
f=b+44
k=F
g=1
s=r
k:l=f-12
j=0
if l1==j{d=j
goto b
}
if g<0{d=j
goto b
}
G= *_i32(a,uint32(l1))
if G<=g{d=j
goto b
}
H= *_i32(a,uint32(l1)+4)
I= *_i32(a,uint32(H+g<<2))
d=I
b:U= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l)+8)=U
V= *_i64(a,uint32(d)+16)
*_i64(a,uint32(f+4))=V
W= *_i64(a,uint32(d))
*_i64(a,uint32(l))=W
J=int32(*_u8(a,uint32(f)))
t=J&1|s
*_u8(a,uint32(b)+4)=uint8(t)
u= *_i32(a,uint32(l))
if k==u{goto l
}
v=g+1
if c!=v{f=f+24
k=u
g=v
s=t
goto k
}
c: *_i32(a,uint32(b))=c
n=b
e:m.G0=h+16
return n
f:c= -1
goto g
h:o=1
goto i
a:return 0
j:n=0
goto e
l:Fn18829(m,b,9131281,332)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9131281,333,8458192)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn19255(m,l0,k)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(h))=O
Fn17930(m,55,108,9562458,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
n=0
goto e
}
func Fn19244(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,p,q,g,j,k,c,b,d,h,r,x,s,t,y int32
var z,u,A,B,C,D,E,F,i,v,w,l,n,o int32
var G,H int64
e=0
f= *_i32(a,uint32(l0))
if f<=e{goto h
}
p=e
q=e
g=e
i:j=l1+8+g*24
k=p
c=q
j:b=l0+k*24
d=k
k:h= *_i32(a,uint32(b+16))
if h==2{goto l
}
x= *_i32(a,uint32(l1))
if x<=g{goto e
}
s= *_i32(a,uint32(b+8))
t= *_i32(a,uint32(j))
if t<s{l=d
n=c
goto f
}
if s!=t{goto e
}
y= *_i32(a,uint32(b+12))
z= *_i32(a,uint32(j)+4)
if y==z{goto m
}
u=1
n:if u==h{goto o
}
A=int32(*_u8(a,uint32(b+20)))
if A&1!=0{w=c
goto g
}
return-1
h:return 0
p:return o
b:goto p
f:if l<f{p=l
q=n
g=g+1
goto i
}
o=n
goto b
q:l=d+1
n=w
goto f
l:r=d+1
if r<f{b=b+24
d=r
goto k
}
o=c
goto b
g:goto q
e:B= *_i32(a,uint32(b+12))
switch B{case 0:goto r
default:case 2:goto s
}
c:F=int32(*_u8(a,uint32(b+20)))
if F&1!=0{i=c
goto d
}
return-1
m:G= *_i64(a,uint32(b+24))
H= *_i64(a,uint32(j)+16)
u=base.B2i32(G!=H)
goto n
o:w=c+1
goto g
d:v=d+1
if v<f{k=v
c=i
goto j
}
o=i
goto b
a:i=c+1
goto d
r:switch h{case 0:goto t
case 1:goto u
default:goto a
}
s:if h==1{goto a
}
C=int32(*_u8(a,uint32(b+20)))
if C&1!=0{i=c
goto d
}
return-1
t:E= *_i32(a,uint32(b+24))
if E!=2{goto c
}
goto a
u:D= *_i32(a,uint32(b+24))
if D!=2{goto a
}
goto c
goto c
}
func Fn19847(m*base.Module)int32{a:=m.M
var o,c,b,p,q,k,r,f,g,s,h,t,l,u,v,w int32
var n,x,d,e,y,z,i,A,B,C,D,E,F,G,H,I int32
var J,K,L,j int32
var N,O,P int64
o=m.G0
c=o-32
m.G0=c
b=Fn18827(m,84,9120737,202)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[102]))
*_i32(a,uint32(c)+24)=q
N= *(*int64)(unsafe.Add(a,_consts[103]))
*_i64(a,uint32(c)+16)=N
O= *(*int64)(unsafe.Add(a,_consts[104]))
*_i64(a,uint32(c)+8)=O
P= *(*int64)(unsafe.Add(a,_consts[105]))
*_i64(a,uint32(c))=P
if b==0{j=0
goto c
}
k=Fn18752(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+4)=k
f=524303
if k==0{d=f
e=213
goto b
}
g=Fn19438(m,12217)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g!=0{goto d
}
e: *_i32(a,uint32(b)+8)=g
if g==0{d=f
e=217
goto b
}
*_i32(a,uint32(b))=1
h=Fn19435(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if h!=0{goto f
}
g: *_i32(a,uint32(b)+12)=h
if h==0{d=f
e=222
goto b
}
l=Fn19935(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+16)=l
if l==0{goto h
}
v=Fn18786(m,4,b,b+68)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{d=f
e=231
goto b
}
n=Fn19029(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+80)=n
if n!=0{goto i
}
d=f
e=237
b:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9120737,e,8436640)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
Fn17930(m,11,d,i,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+16)
Fn19936(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+8)
Fn19439(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+12)
Fn19439(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+4)
Fn18755(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+80)
Fn19031(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn18829(m,b,9120737,251)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
j=i
c:m.G0=c+32
return j
a:return 0
i: *_i32(a,uint32(b)+76)=1
j=b
goto c
d: *_i32(a,uint32(g)+20)=12218
goto e
f: *_i32(a,uint32(h)+24)=12219
goto g
h:d=524299
e=227
goto b
}
func Fn20003(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,q,b,r,c,s,t,u,h,i,v,w,x,j,d,y int32
var e,z,A,k,B,l,C,D,n,E,F,o,G,H,f,I int32
var J,p int32
g=0
q=m.G0
b=q-16
m.G0=b
*_i32(a,uint32(b)+12)=g
r= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+8)=r
if l2!=0{goto c
}
if l3!=0{goto c
}
if l4==0{j=g
goto e
}
c:c=Fn18827(m,24,9118740,496)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+12)=c
if c==0{goto f
}
*_i32(a,uint32(c)+12)=l2
t= *_i32(a,uint32(c)+16)
Fn18829(m,t,9118740,51)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
*_i32(a,uint32(c)+16)=h
if l3!=0{goto g
}
h:w=int32(*_u8(a,uint32(c)+20))
x=w&254|l4
*_u8(a,uint32(c)+20)=uint8(x)
j=b+12
e:d=Fn17080(m,j,b+8,l1,24363064)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{goto i
}
e= *_i32(a,uint32(d)+8)
if e==0{goto j
}
l= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=l+1
if 0<l{goto k
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9118740,466,8515631)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
n=0
Fn17930(m,11,786691,n,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d:Fn17094(m,d,24363064)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o=0
*_i32(a,uint32(b)+12)=o
f=o
b:I= *_i32(a,uint32(b)+12)
Fn17094(m,I,24363064)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
p=f
l:m.G0=b+16
return p
a:return 0
f:p=0
goto l
g:i=Fn18840(m,l3,9118740,54)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+16)=i
if i==0{f=h
goto b
}
goto h
i:f=0
goto b
k:Fn17094(m,d,24363064)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0))=H
*_i32(a,uint32(b)+12)=0
f=e
goto b
j:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9118740,454,9426752)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k=0
Fn17930(m,6,114,k,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto d
goto d
}
func Fn20600(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,D,b,o,p,q,r,E,c,s,h,t,d,u,e,f int32
var F,i,G,v,H,w,I,j,x,y,k,l,z,J,A,B int32
var C,K,L int32
var g int64
n=0
D=m.G0
b=D-32
m.G0=b
*_i32(a,uint32(l1)+40)= -1
g=0
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
o=l1+48
p= *_i32(a,uint32(l1)+116)
q= *_i32(a,uint32(l1)+112)
r=64-q
if r!=0{goto c
}
d:E= *_i32(a,uint32(l1)+112)
Fn20599(m,l1,o,E)
a=m.M
if p&3!=0{goto e
}
c=l0
f:s=p+3
h=int32(uint32(s)>>2)
if h==0{goto a
}
t=h&3
if 16<=uint32(s){goto g
}
x=n
h:y=x<<2
k=c+y
l=l1+y
z=t
i:J= *_i32(a,uint32(l))
*_i32(a,uint32(k))=J
A=4
B=z-1
if B!=0{k=k+A
l=l+A
z=B
goto i
}
a:if l0!=c{goto j
}
k:Fn18832(m,l1,120)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
m.G0=b+32
return 1
c:base.MemoryFill(m,o+q,int32(0),r)
goto d
e:c=b
goto f
g:d=0
u=n
l:e=d+c
f=l1+d
F= *_i32(a,uint32(f))
*_i32(a,uint32(e))=F
i=4
G= *_i32(a,uint32(f+i))
*_i32(a,uint32(e+i))=G
v=8
H= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=H
w=12
I= *_i32(a,uint32(f+w))
*_i32(a,uint32(e+w))=I
j=u+i
if h&1073741820!=j{d=d+16
u=j
goto l
}
if t==0{goto a
}
x=j
goto h
j:C= *_i32(a,uint32(l1)+116)
if C!=0{goto m
}
n:Fn18832(m,c,32)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
goto k
m:base.MemoryCopy(m,l0,c,C)
goto n
b:return 0
}
func Fn20613(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,v,k,r,l,h,d,e,w,x,y,s,z,A,B,f int32
var g,t,u,i,j,n,C,D,E,F,G,o,H,I,J,K int32
var p,L,N,O,P,Q,q,R,c int32
b=0
v=m.G0
k=v-16
m.G0=k
if l0==b{goto g
}
if l1==0{i=b
j=b
goto d
}
r= *_i32(a,uint32(l1))
if r==0{i=b
j=b
goto d
}
l=l1
h=r
d=b
e=b
h:w=int32(*_u8(a,uint32(h)))
switch w-115{case 0:goto i
default:f=d
g=e
case 5:goto j
}
c:t=l+20
u= *_i32(a,uint32(t))
if u!=0{l=t
h=u
d=f
e=g
goto h
}
i=f
j=g
d:n=1
if i|j==0{c=n
goto b
}
C= *_i32(a,uint32(l0)+12)
if C==0{goto k
}
E= *_i32(a,uint32(l0)+8)
F=Fn18084(m,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
o=F
l:if i==0{goto e
}
H=Fn18902(m,i,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto e
}
Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9119859,465,8568895)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
p=0
Fn17930(m,57,103,p,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=p
b:m.G0=k+16
return c
g:c=0
goto b
f:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9109003,s,8675045)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(k))=h
Fn17930(m,57,252,9040380,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=0
goto b
j:y=Fn37990(m,8762883,h+1)
a=m.M
if y!=0{f=d
g=e
goto c
}
if e==0{f=d
g=l
goto c
}
s=159
goto f
i:x=Fn37990(m,8873217,h+1)
a=m.M
if x!=0{f=d
g=e
goto c
}
if d==0{f=l
g=e
goto c
}
s=148
goto f
a:return 0
k:D= *_i32(a,uint32(l0)+548)
o=D
goto l
e:if j==0{c=n
goto b
}
N=Fn18902(m,j,o)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{c=n
goto b
}
Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9119859,469,8568895)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
q=0
Fn17930(m,57,103,q,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=q
goto b
}
func Fn21478(m*base.Module,l0 int32)int32{a:=m.M
var g,b,u,c,v,h,j,w,d,i,k,x,l,e,y,z int32
var A,n,o,p,q,B,r,s,C,t,f,D,E,F,G,H int32
var I,J,K,L,N int32
var O,P,Q,R int64
g=0
b=Fn18827(m,40,9129468,306)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b!=0{goto e
}
t=g
f:return t
b:Fn18829(m,0,9129468,289)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18147(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+8)
Fn18147(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+20)
Fn17981(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+24)
K= *_i32(a,uint32(b)+28)
Fn18831(m,J,K,9129468,293)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn18829(m,b,9129468,295)
a=m.M
N=m.ExcPending
if N==0{return 0
}
a:return 0
e:O= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=O
P= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=P
Q= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=Q
R= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=R
c=0
*_i32(a,uint32(b)+36)=c
v= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+32)=v
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=c
h= *_i32(a,uint32(l0)+4)
if h!=0{goto g
}
d=g
h: *_i32(a,uint32(b)+4)=d
i= *_i32(a,uint32(l0)+8)
if i!=0{goto i
}
l=0
j: *_i32(a,uint32(b)+8)=l
e= *_i32(a,uint32(l0)+20)
if e!=0{goto k
}
n=0
l: *_i32(a,uint32(b)+20)=n
o= *_i32(a,uint32(l0)+24)
if o==0{goto c
}
p= *_i32(a,uint32(l0)+28)
if p==0{goto c
}
q=Fn18843(m,o,p,9129468,335)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+24)=q
if q==0{f=d
goto b
}
c:r= *_i32(a,uint32(l0)+36)
if r!=0{goto m
}
d:t=b
goto f
g:j= *_i32(a,uint32(h)+84)
*_i32(a,uint32(h)+84)=j+1
if base.B2i32(0<j)==0{f=g
goto b
}
w= *_i32(a,uint32(l0)+4)
d=w
goto h
i:k= *_i32(a,uint32(i)+84)
*_i32(a,uint32(i)+84)=k+1
if base.B2i32(0<k)==0{f=d
goto b
}
x= *_i32(a,uint32(l0)+8)
l=x
goto j
k:y= *_i32(a,uint32(e)+16)
if y==0{goto n
}
o:A= *_i32(a,uint32(l0)+20)
n=A
goto l
n:z= *_i32(a,uint32(e)+40)
*_i32(a,uint32(e)+40)=z+1
goto o
m:s=Fn18840(m,r,9129468,341)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+36)=s
if s==0{f=d
goto b
}
goto d
goto d
}
func Fn21822(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,ad,d,ae,af,ag,ah,h,z,ai,aj,A,ak,al,e,B int32
var C,b,D,am,an,E,ao,c,ap,aq,ar,as,F,q,i,at int32
var f,G,H,I,au,av,r,s,J,K,L,N,O,j,k,P int32
var Q,t,l,aw,g,R,S,T,ax,ay,u,v,U,V,W,X int32
var Y,n,o,az,aA,aB,Z,aC,aD,w,x,aa,ab,aE,aF,p int32
var aG,ac int32
_=as
y=0
if l1&135==y{goto n
}
ad= *_i32(a,uint32(l0)+44)
d=Fn17281(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if d!=0{goto o
}
ac=y
p:return ac
n:return 1
a:return 0
o:if l1&4!=0{goto q
}
h=1
r:if l1&2==0{e=h
goto b
}
if l2==1{goto s
}
A=0
if h==A{e=A
goto b
}
ak=Fn17736(m,l0,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e=base.B2i32(ak!=0)
b:if l1&1!=0{goto t
}
x=e
u:aa=3
if l1&aa!=aa{p=x
goto e
}
ab=0
if x==ab{p=ab
goto e
}
aE=Fn17738(m,l0,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
p=base.B2i32(aE!=0)
e:Fn17285(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
ac=p
goto p
q:af= *_i32(a,uint32(l0)+8)
ag=Fn17633(m,af,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
h=base.B2i32(ag!=0)
goto r
s:z=0
if h==z{e=z
goto b
}
ai=Fn17735(m,l0,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e=base.B2i32(ai!=0)
goto b
t:B=0
if e==B{p=B
goto e
}
if l0==0{goto f
}
C= *_i32(a,uint32(l0)+8)
if C==0{goto f
}
b= *_i32(a,uint32(l0)+16)
if b==0{goto f
}
D= *_i32(a,uint32(C)+8)
if D!=0{goto v
}
f:Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9118933,33,8810319)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
E=0
Fn17930(m,53,786690,E,E)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
w=0
j:x=base.B2i32(w!=0)
goto u
v:c=Fn17311(m,D)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if c==0{goto g
}
aq=Fn17398(m,c,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto g
}
as=24142280
if b==0{goto w
}
q= *_i32(a,uint32(b)+12)
if q!=0{goto x
}
i=1
y:at= *(*int32)(unsafe.Add(a,_consts[106]))
if q!=at{j=i
goto c
}
f= *_i32(a,uint32(b)+4)
G= *(*int32)(unsafe.Add(a,_consts[107]))
if G<f{j=i
goto c
}
if q!=0{goto z
}
H= -1
A:if f<G{goto k
}
if f<=0{goto B
}
I=f<<2-4
au= *_i32(a,uint32(b))
av= *(*int32)(unsafe.Add(a,_consts[108]))
r=I+au
s=av+I
J=f+1
C:K= *_i32(a,uint32(r))
L= *_i32(a,uint32(s))
if uint32(L)<uint32(K){j=i
goto c
}
if uint32(K)<uint32(L){goto k
}
N=4
O=J-1
if 2<=O{r=r-N
s=s-N
J=O
goto C
}
k=0
h:if k<0{goto l
}
if c!=0{goto D
}
P=0
E:if P==0{goto F
}
t= *_i32(a,uint32(b)+12)
if t!=0{goto G
}
l=1
H:aw= *_i32(a,uint32(c)+12)
if t!=aw{n=l
goto d
}
g= *_i32(a,uint32(b)+4)
R= *_i32(a,uint32(c)+4)
if R<g{n=l
goto d
}
if t!=0{goto I
}
S= -1
J:if g<R{goto m
}
if g<=0{goto K
}
T=g<<2-4
ax= *_i32(a,uint32(b))
ay= *_i32(a,uint32(c))
u=T+ax
v=ay+T
U=g+1
L:V= *_i32(a,uint32(u))
W= *_i32(a,uint32(v))
if uint32(W)<uint32(V){n=l
goto d
}
if uint32(V)<uint32(W){goto m
}
X=4
Y=U-1
if 2<=Y{u=u-X
v=v-X
U=Y
goto L
}
o=0
i:if 0<=o{goto l
}
Fn17307(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
w=1
goto j
g:Fn17307(m,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
w=0
goto j
l:Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9118933,43,8810319)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Z=0
Fn17930(m,53,113,Z,Z)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto g
w:if b!=0{goto M
}
F=1
N:k=F
goto h
M:F= -1
goto N
x:i= -1
goto y
c:k=j
goto h
z:H=1
goto A
k:j=H
goto c
B:k=0
goto h
D:P=b
goto E
F:if b!=0{goto O
}
Q=base.B2i32(c!=0)
P:o=Q
goto i
O:Q= -1
goto P
G:l= -1
goto H
d:o=n
goto i
I:S=1
goto J
m:n=S
goto d
K:o=0
goto i
}
func Fn21902(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,q,g,N,O,h,r,P,d,Q,R,S,c,f,T,p int32
var U,s,V,W,X,t,i,Y,u,j,v,w,Z,x,aa,y int32
var ab,ac,z,A,B,ad,ae,C,k,af,D,l,E,F,ag,G int32
var ah,H,ai,aj,I,J,K,L,e,ak,al,n,o int32
b=0
if l0==b{o=b
goto c
}
q=l1&3
if q==0{goto f
}
g=0
if l1&3==g{h=g
goto d
}
N= *_i32(a,uint32(l0)+144)
if N==0{h=g
goto d
}
if l1&1!=0{goto g
}
h:h=1
d:if h==0{o=b
goto c
}
if q!=3{o=1
goto c
}
r=0
P=m.G0
d=P-16
m.G0=d
Q= *_i32(a,uint32(l0)+144)
if Q==r{n=b
goto e
}
R= *_i32(a,uint32(l0)+148)
if R==0{n=b
goto e
}
S= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(S)+24)
f=Fn18720(m,c<<1,1024,9118877,402)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if f==0{n=b
goto e
}
p=Fn17984(m)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if p==0{e=b
goto a
}
*_i32(a,uint32(d)+12)=c
*_i32(a,uint32(d)+4)=c
*_i32(a,uint32(d)+8)=f
s=f+c<<10
*_i32(a,uint32(d))=s
V=Fn20673(m,l0,p,d+8,d)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V==0{e=b
goto a
}
X= *_i32(a,uint32(l0)+164)
if c!=X{e=b
goto a
}
if c!=0{goto i
}
ae= *_i32(a,uint32(l0)+172)
e=base.B2i32(ae==0)
a:Fn17985(m,p)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
Fn18831(m,f,c<<11,9118877,417)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
n=e
e:m.G0=d+16
o=n
c:return o
f:return 1
g:O= *_i32(a,uint32(l0)+148)
if O==0{h=g
goto d
}
goto h
b:return 0
j:C=c
k=0
k:af= *_i32(a,uint32(l0)+168)
D=0
l=D
E=D
l:F=k+s+l
ag=int32(*_u8(a,uint32(F)))
G=af+k+l
ah=int32(*_u8(a,uint32(G)))
H=1
ai=int32(*_u8(a,uint32(F+H)))
aj=int32(*_u8(a,uint32(G+H)))
I=E|(ag^ah)|(ai^aj)
J=l+2
if 1024!=J{l=J
E=I
goto l
}
if I==0{goto m
}
e=0
goto a
i:t=c
i=r
n:Y= *_i32(a,uint32(l0)+160)
u=0
j=u
v=u
o:w=i+f+j
Z=int32(*_u8(a,uint32(w)))
x=Y+i+j
aa=int32(*_u8(a,uint32(x)))
y=1
ab=int32(*_u8(a,uint32(w+y)))
ac=int32(*_u8(a,uint32(x+y)))
z=v|(Z^aa)|(ab^ac)
A=j+2
if 1024!=A{j=A
v=z
goto o
}
if z!=0{e=b
goto a
}
B=t-1
if B!=0{t=B
i=i+1024
goto n
}
ad= *_i32(a,uint32(l0)+172)
if c!=ad{e=b
goto a
}
goto j
m:K=1
L=C-K
if L!=0{C=L
k=k+1024
goto k
}
e=K
goto a
}
func Fn21969(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,k,e,f,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,d,g,h,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,c int32
i=m.G0
b=i-48
m.G0=b
j=Fn21958(m,l0,b+40)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{c=0
goto b
}
e= *_i32(a,uint32(l1)+4)
if e==0{goto d
}
f= *_i32(a,uint32(b)+44)
if f==0{goto d
}
l= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(b)+32)=e+l
n= *_i32(a,uint32(l1)+28)
o=Fn18914(m,f,b+32,n,b+36)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=1{goto c
}
q= *_i32(a,uint32(b)+36)
r= *_i32(a,uint32(l1)+28)
if q!=r{goto e
}
y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=y+1
d:d=1
g= *_i32(a,uint32(l1)+8)
if g==0{c=d
goto b
}
h= *_i32(a,uint32(b)+40)
if h==0{c=d
goto b
}
z= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+32)=g+z
A= *_i32(a,uint32(l1)+32)
B=Fn18914(m,h,b+32,A,b+36)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=1{goto c
}
D= *_i32(a,uint32(b)+36)
E= *_i32(a,uint32(l1)+32)
if D==E{goto f
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9121716,205,9140175)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l1)+32)
I= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=I
J= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+4)=J
*_i32(a,uint32(b)+8)=H
Fn17930(m,57,786691,8440893,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c:c=0
b:m.G0=b+48
return c
a:return 0
f:L= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=L+1
c=d
goto b
e:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9121716,191,9140175)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l1)+28)
v= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+16)=v
w= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+20)=w
*_i32(a,uint32(b)+24)=u
Fn17930(m,57,786691,8442358,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
goto c
}
func Fn22180(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var j,r,b,e,d,s,f,t,k,u,v,w,l,x,y,z int32
var i,g,h,A,B,C,D,E,F,G,H,I,n,J,K,L int32
var N,o,O,P,p,q,Q,R,S,T,U,c int32
j=l2
r=m.G0
b=r-16
m.G0=b
e= *_i32(a,uint32(l0)+140)
d= *_i32(a,uint32(e)+8)
s=1
*_u8(a,uint32(b)+10)=uint8(s)
f= *_i32(a,uint32(l0)+132)
t=f<<3
*_u8(a,uint32(b)+14)=uint8(t)
k=5
u=int32(uint32(f)>>(uint(k)%32))
*_u8(a,uint32(b)+13)=uint8(u)
v=int32(uint32(f)>>13)
*_u8(a,uint32(b)+12)=uint8(v)
w=int32(uint32(f)>>21)
*_u8(a,uint32(b)+11)=uint8(w)
if j!=255{goto d
}
l=k
e:x= *_i32(a,uint32(e))
y=Fn17991(m,d,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto f
}
i=e+238
g=f
h=l1
g:A=Fn17992(m,d,b+10,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto h
}
C=Fn17992(m,d,l3,l4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto i
}
if l5==0{goto c
}
E=Fn17992(m,d,l5,l6)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
c=0
b:m.G0=b+16
return c
d: *_u8(a,uint32(b)+15)=uint8(j)
l=6
goto e
a:return 0
f:c=0
goto b
j:c=0
goto b
h:c=0
goto b
i:c=0
goto b
c:if l7==0{goto k
}
G=Fn17992(m,d,l7,l8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{c=0
goto b
}
k:I= *_i32(a,uint32(e)+12)
if uint32(g)<uint32(I){goto l
}
o=0
O=Fn17993(m,d,h,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{c=o
goto b
}
p= *_i32(a,uint32(e)+12)
q=g-p
if q==0{goto m
}
Q=int32(*_u8(a,uint32(b)+10))
R=Q+1
*_u8(a,uint32(b)+10)=uint8(R)
S= *_i32(a,uint32(e))
T=Fn17991(m,d,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{g=q
h=h+p
goto g
}
goto j
l:n=0
J=Fn17993(m,d,i,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{c=n
goto b
}
if g!=0{goto n
}
o:L= *_i32(a,uint32(e)+12)
Fn18832(m,i,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=1
goto b
n:base.MemoryCopy(m,h,i,g)
goto o
m:c=1
goto b
}
func Fn22603(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var v,w,x,b,f,n,y,o,d,g,p,z,q,A,e,B int32
var h,k,r,C,s,D,c,j,E,i,F,G,H,l,I,J int32
var K,L,t int32
var N,O,P,Q,R,S,T,U,u,V,W int64
v=m.G0
w=m.G4
if v-w<65536{goto b
}
x=m.G0
b=x-160
m.G0=b
*_i32(a,uint32(b)+156)=l1
if l4==0{goto c
}
if l3!=0{goto d
}
d=b+32
e:if l2!=0{goto f
}
e=d
g:B=int32(*_u8(a,uint32(l0)+4))
if B!=0{goto h
}
c=e
i:j=b+12
*_i64(a,uint32(j)+12)= -4294967292
*_i32(a,uint32(j)+8)=b+156
*_i32(a,uint32(j)+4)=1
*_i32(a,uint32(j))=8922776
E= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+16)=E
R= *_i64(a,uint32(b)+20)
*_i64(a,uint32(c)+8)=R
S= *_i64(a,uint32(b)+12)
*_i64(a,uint32(c))=S
i=b+12
F= *_i32(a,uint32(l4)+4)
G= *_i32(a,uint32(l4))
*_i32(a,uint32(i)+16)= -1
*_i32(a,uint32(i)+12)=G
*_i32(a,uint32(i)+8)=F
*_i32(a,uint32(i)+4)=5
*_i32(a,uint32(i))=9147760
H= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+36)=H
T= *_i64(a,uint32(b)+20)
*_i64(a,uint32(c)+28)=T
U= *_i64(a,uint32(b)+12)
*_i64(a,uint32(c)+20)=U
l=b+12
*_i32(a,uint32(l)+16)=0
u=0
*_i64(a,uint32(l)+8)=u
*_i64(a,uint32(l))=u
I= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+56)=I
V= *_i64(a,uint32(b)+20)
*_i64(a,uint32(c)+48)=V
W= *_i64(a,uint32(b)+12)
*_i64(a,uint32(c)+40)=W
J=m.T0[l5].(func(*base.Module,int32,int32)int32)(m,b+32,l6)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17401(m,l4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
t=J
j:m.G0=b+160
return t
b:base.Wasm_trap_unreachable()
for{}
c:t=1
goto j
d:f=b+32
n=0
if l3==n{o=n
goto k
}
y=Fn37997(m,l3)
a=m.M
o=y
k: *_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=o
*_i32(a,uint32(f)+8)=l3
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8916780
d=b+52
goto e
f:g=b+12
p=0
if l2==p{q=p
goto l
}
z=Fn37997(m,l2)
a=m.M
q=z
l: *_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=q
*_i32(a,uint32(g)+8)=l2
*_i32(a,uint32(g)+4)=4
*_i32(a,uint32(g))=8916609
A= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d)+16)=A
N= *_i64(a,uint32(b)+20)
*_i64(a,uint32(d)+8)=N
O= *_i64(a,uint32(b)+12)
*_i64(a,uint32(d))=O
e=d+20
goto g
h:h=b+12
k=l0+4
r=0
if k==r{s=r
goto m
}
C=Fn37997(m,k)
a=m.M
s=C
m: *_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=s
*_i32(a,uint32(h)+8)=k
*_i32(a,uint32(h)+4)=4
*_i32(a,uint32(h))=8908572
D= *_i32(a,uint32(b)+28)
*_i32(a,uint32(e)+16)=D
P= *_i64(a,uint32(b)+20)
*_i64(a,uint32(e)+8)=P
Q= *_i64(a,uint32(b)+12)
*_i64(a,uint32(e))=Q
c=e+20
goto i
a:return 0
}
func Fn22924(m*base.Module,l0 int32)int32{a:=m.M
var o,c,i,j,p,q,r,f,d,k,l,s,t,u,v,g int32
var w,e,n,h,x,b int32
o=m.G0
c=o-32
m.G0=c
i=8402340
if l0==0{b=i
goto a
}
j=int32(*_u8(a,uint32(l0)+97))
switch j-109{case 0,9:goto c
case 1,2,3,4,5,6,7,8:goto g
default:}
if j==186{goto c
}
g: *_i32(a,uint32(c)+16)=9018971
Fn22847(m,21,8657264,c+16)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=190102
*_i32(a,uint32(c))=8900726
Fn22847(m,21,9158234,c)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
b=8900699
a:m.G0=c+32
return b
c:r=int32(*_u8(a,uint32(l0)+87))
if r!=0{b=i
goto a
}
f= *_i32(a,uint32(l0)+64)
if f==0{goto h
}
d= *_i32(a,uint32(l0)+292)
if d==0{e=f
goto d
}
k=int32(*_u16(a,uint32(d)+16))
l=514
if k&l!=l{goto e
}
s=int32(*_u8(a,uint32(d)+18))
if s!=1{goto e
}
t= *_i32(a,uint32(d)+8)
g=t
i:if g!=0{b=g
goto a
}
w= *_i32(a,uint32(l0)+64)
e=w
d:switch e-100{case 0:goto j
case 1:goto k
default:}
if e!=516{goto l
}
b=9269090
goto a
b:return 0
f:if int32(1)<<(uint(h)%32)&21037060!=0{goto m
}
x= *_i32(a,uint32(h<<2)+uint32(_consts[109]))
b=x
goto a
h:h=0
goto f
e:if k&1!=0{e=f
goto d
}
u=Fn22866(m,d,1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
g=u
goto i
l:n=e&255
if uint32(n)<=28{h=n
goto f
}
b=8646069
goto a
k:b=8953956
goto a
j:b=8953370
goto a
m:b=8646069
goto a
}
func Fn23046(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,v,j,k,w,l,n,x,y,o,h,z,e,p,q,A int32
var r,s,B,C,t,i,D,c,E,F,G,d,H,f,I,J int32
var g,K,u,L int32
b=l3
v=int32(*_u8(a,uint32(l1)+1))
if v!=0{goto f
}
g:if b<0{goto h
}
if b==0{goto i
}
if l2!=0{d=b
goto c
}
g=0
b:K=249
*_u8(a,uint32(l1)+1)=uint8(K)
*_i32(a,uint32(l1)+16)=g
a:return
f:j=0
*_i32(a,uint32(l1)+16)=j
*_u8(a,uint32(l1)+1)=uint8(j)
goto g
d:if b== -12{goto a
}
Fn23059(m,u,b,l2)
a=m.M
L=m.ExcPending
if L!=0{goto e
}
goto a
h:k= *_i32(a,uint32(l0))
w=int32(*_u8(a,uint32(k)+87))
if w!=0{u=k
goto d
}
l= *_i32(a,uint32(l0)+104)
n=l1-l
x=base.I32_div_u_s(n,int32(20))
if n<0{goto j
}
o=x
k:h=l+o*20
z=int32(*_u8(a,uint32(h)+1))
if z!=0{goto l
}
c=h
m:if b== -3{goto n
}
if l2==0{goto a
}
*_u8(a,uint32(c)+1)=uint8(b)
*_i32(a,uint32(c)+16)=l2
if b!= -12{goto a
}
F= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=F+1
return
j:y= *_i32(a,uint32(l0)+108)
o=y-1
goto k
l:e=h
o:p=0
*_i32(a,uint32(e)+16)=p
*_u8(a,uint32(e)+1)=uint8(p)
q= *_i32(a,uint32(l0))
A=int32(*_u8(a,uint32(q)+87))
if A!=0{u=q
goto d
}
r= *_i32(a,uint32(l0)+104)
s=e-r
B=base.I32_div_u_s(s,int32(20))
if s<0{goto p
}
t=B
q:i=r+t*20
D=int32(*_u8(a,uint32(i)+1))
if D!=0{e=i
goto o
}
c=i
goto m
p:C= *_i32(a,uint32(l0)+108)
t=C-1
goto q
n:E=253
*_u8(a,uint32(c)+1)=uint8(E)
*_i32(a,uint32(c)+16)=l2
return
c:H= *_i32(a,uint32(l0))
f=Fn22872(m,H,base.I64_extend_i32_u(d+1))
a=m.M
I=m.ExcPending
if I!=0{goto e
}
if f==0{goto r
}
if d!=0{goto s
}
t:J=0
*_u8(a,uint32(f+d))=uint8(J)
g=f
goto b
u:G=Fn37997(m,l2)
a=m.M
d=G&1073741823
goto c
i:if l2!=0{goto u
}
g=0
goto b
e:return
r:g=0
goto b
s:base.MemoryCopy(m,f,l2,d)
goto t
}
func Fn23070(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var h,n,d,i,o,b,j,e,p,c,k,q,r,s,t,u int32
var v,w,x,y,z,A,B,C,D,E,F,G,H,l,I,f int32
var J,K,g int32
_,_=C,E
h=0
n=m.G0
d=n-32
m.G0=d
if l0==h{goto f
}
b= *_i32(a,uint32(l0)+20)
j= *_i32(a,uint32(l0)+16)
if j==0{goto g
}
*_i32(a,uint32(j)+36)=0
e=Fn23048(m,l0,l1,d+28)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e!=0{goto h
}
l=0
I=int32(*_u8(a,uint32(b)+87))
if I==l{g=h
goto c
}
f=l
b:J=Fn22912(m,b,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g=J
c:m.G0=d+32
return g
f: *_i32(a,uint32(d)+8)=9116851
*_i32(a,uint32(d)+4)=106499
*_i32(a,uint32(d))=8900726
i=21
Fn22847(m,i,9158234,d)
a=m.M
o=m.ExcPending
if o==0{g=i
goto c
}
a:return 0
g:f=4
goto b
h:c= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+16)=c
if c!=0{goto i
}
k=0
j:Fn22926(m,b,e,k,d+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c==0{f=e
goto b
}
if b==0{goto d
}
r= *_i32(a,uint32(b)+356)
if uint32(r)<=uint32(c){goto e
}
s= *_i32(a,uint32(b)+348)
if uint32(s)<=uint32(c){goto k
}
u= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(u){goto e
}
v= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=v
*_i32(a,uint32(b)+336)=c
f=e
goto b
i:k=8635152
goto j
d:y= *(*int32)(unsafe.Add(a,_consts[110]))
if y!=0{goto l
}
m:G= *(*int32)(unsafe.Add(a,_consts[111]))
m.T0[G].(func(*base.Module,int32))(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=e
goto b
e:w= *_i32(a,uint32(b)+528)
if w==0{goto d
}
Fn22852(m,b,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=e
goto b
k:t= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=t
*_i32(a,uint32(b)+344)=c
f=e
goto b
l:z= *(*int32)(unsafe.Add(a,_consts[112]))
A=m.T0[z].(func(*base.Module,int32)int32)(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=28166848
D= *(*int32)(unsafe.Add(a,_consts[113]))
*(*int32)(unsafe.Add(a,_consts[113]))=D-A
E=28166884
F= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=F-1
goto m
}
func Fn23137(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,n,o,p,q,d,r,s,t,u,v,e,w,x,y int32
var z,A,f,B,C,g,D,E,h,F,G,i,j,H,I,J int32
var k,c int32
l=m.G0
b=l-112
m.G0=b
*_i64(a,uint32(b)+64)=1
*_i64(a,uint32(b)+56)=128
*_i32(a,uint32(b)+48)=1
n= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+32)=b+48
o= *(*int32)(unsafe.Add(a,_consts[115]))
p=m.T0[o].(func(*base.Module,int32,int32,int32)int32)(m,n,7,b+32)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{c=3850
goto a
}
d=5
r=int32(*_u16(a,uint32(b)+48))
switch r-1{case 0:c=d
goto a
case 1:goto c
default:}
d:h=0
F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(F)+40)
i= *_i32(a,uint32(G)+12)
if i<h{c=h
goto a
}
*_i64(a,uint32(b)+96)=1
*_i64(a,uint32(b)+88)=128
*_i32(a,uint32(b))=b+80
j=0
*_i32(a,uint32(b)+80)=j
H= *(*int32)(unsafe.Add(a,_consts[115]))
I=m.T0[H].(func(*base.Module,int32,int32,int32)int32)(m,i,8,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if I== -1{goto e
}
k=j
f:c=k
a:m.G0=b+112
return c
b:return 0
c:s=int32(*_u8(a,uint32(l1)+22))
if s!=0{goto g
}
u= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(u)+40)
e= *_i32(a,uint32(v)+12)
if 0<=e{goto h
}
i:z= *_i32(a,uint32(l1)+12)
j:A= *(*int32)(unsafe.Add(a,_consts[116]))
f=m.T0[A].(func(*base.Module,int32,int64)int32)(m,z,3)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if f<0{goto k
}
l:if f==0{goto d
}
g=4618
D= *_i32(a,uint32(l1)+8)
Fn23136(m,g,8897231,D,45100)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
c=g
goto a
g:t=1
*_u8(a,uint32(l1)+23)=uint8(t)
c=1288
goto a
h: *_i64(a,uint32(b)+96)=1
*_i64(a,uint32(b)+88)=128
*_i32(a,uint32(b)+80)=1
*_i32(a,uint32(b)+16)=b+80
w= *(*int32)(unsafe.Add(a,_consts[115]))
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,e,8,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x== -1{c=d
goto a
}
goto i
k:C= *(*int32)(unsafe.Add(a,_consts[32]))
if C==27{goto j
}
goto l
e:k=5
goto f
}
func Fn23186(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var o,p,q,g,c,h,r,s,t,u,v,w,x,y,z,A int32
var i,j,b,k,d,l,B,C,D,E,F,G,H,I,J,K int32
var e,L int32
var N,n,f int64
_,_,_,_=v,x,F,H
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
N= *_i64(a,uint32(l0)+16)
if l1<N{goto d
}
e:L=m.G0
m.G0=L+32
return 0
c:base.Wasm_trap_unreachable()
for{}
d:if l1==0{goto f
}
n=int64(*_i32(a,uint32(l0)+4))
j=l0+12
f=n
g:b= *_i32(a,uint32(j))
if b!=0{goto h
}
i:if b==0{goto j
}
k= *_i32(a,uint32(b))
if k!=0{goto k
}
l: *_i32(a,uint32(b))=0
e=b
b: *_i32(a,uint32(l0)+40)=0
*_i64(a,uint32(l0)+16)=l1
*_i32(a,uint32(l0)+24)=e
*_i64(a,uint32(l0)+32)=0
goto e
f:g= *_i32(a,uint32(l0)+12)
if g!=0{goto m
}
n:i=0
*_i32(a,uint32(l0)+12)=i
e=i
goto b
m:c=g
o:h= *_i32(a,uint32(c))
r= *(*int32)(unsafe.Add(a,_consts[110]))
if r!=0{goto p
}
q:z= *(*int32)(unsafe.Add(a,_consts[111]))
m.T0[z].(func(*base.Module,int32))(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if h!=0{c=h
goto o
}
goto n
p:s= *(*int32)(unsafe.Add(a,_consts[112]))
t=m.T0[s].(func(*base.Module,int32)int32)(m,c)
a=m.M
u=m.ExcPending
if u==0{v=28166848
w= *(*int32)(unsafe.Add(a,_consts[113]))
*(*int32)(unsafe.Add(a,_consts[113]))=w-t
x=28166884
y= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=y-1
goto q
}
a:return 0
h:if f<l1{j=b
f=f+n
goto g
}
goto i
j:e=0
goto b
k:d=k
r:l= *_i32(a,uint32(d))
B= *(*int32)(unsafe.Add(a,_consts[110]))
if B!=0{goto s
}
t:J= *(*int32)(unsafe.Add(a,_consts[111]))
m.T0[J].(func(*base.Module,int32))(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if l!=0{d=l
goto r
}
goto l
s:C= *(*int32)(unsafe.Add(a,_consts[112]))
D=m.T0[C].(func(*base.Module,int32)int32)(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=28166848
G= *(*int32)(unsafe.Add(a,_consts[113]))
*(*int32)(unsafe.Add(a,_consts[113]))=G-D
H=28166884
I= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=I-1
goto t
}
func Fn23225(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L int32
_,_,_,_=p,r,G,I
c= *_i32(a,uint32(l1)+24)
if c==0{goto b
}
b= *_i32(a,uint32(l1)+32)
if b==0{goto b
}
if l0==0{goto c
}
d= *_i32(a,uint32(l0)+356)
if uint32(d)<=uint32(b){goto d
}
e= *_i32(a,uint32(l0)+348)
if uint32(e)<=uint32(b){goto f
}
g= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(g){goto d
}
h= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=h
*_i32(a,uint32(l0)+336)=b
b:v= *_i32(a,uint32(l0)+356)
if uint32(v)<=uint32(l1){goto e
}
w= *_i32(a,uint32(l0)+348)
if uint32(w)<=uint32(l1){goto g
}
y= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(y){goto e
}
z= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=z
*_i32(a,uint32(l0)+336)=l1
return
c:k= *(*int32)(unsafe.Add(a,_consts[110]))
if k!=0{goto h
}
i:t= *(*int32)(unsafe.Add(a,_consts[111]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
d:i= *_i32(a,uint32(l0)+528)
if i==0{goto c
}
Fn22852(m,l0,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
f:f= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=f
*_i32(a,uint32(l0)+344)=b
goto b
a:return
h:l= *(*int32)(unsafe.Add(a,_consts[112]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=28166848
q= *(*int32)(unsafe.Add(a,_consts[113]))
*(*int32)(unsafe.Add(a,_consts[113]))=q-n
r=28166884
s= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=s-1
goto i
e:A= *_i32(a,uint32(l0)+528)
if A!=0{goto j
}
C= *(*int32)(unsafe.Add(a,_consts[110]))
if C!=0{goto k
}
l:K= *(*int32)(unsafe.Add(a,_consts[111]))
m.T0[K].(func(*base.Module,int32))(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
g:x= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=x
*_i32(a,uint32(l0)+344)=l1
return
j:Fn22852(m,l0,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
k:D= *(*int32)(unsafe.Add(a,_consts[112]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=28166848
H= *(*int32)(unsafe.Add(a,_consts[113]))
*(*int32)(unsafe.Add(a,_consts[113]))=H-E
I=28166884
J= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=J-1
goto l
}
func Fn23290(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,b,d,h,s,i,j,t,u,v,w,k,x,y,l,z int32
var n,A,f,B,C,D,c,E,e,F,G,H,o,I,p,J int32
var q,K,g int32
r=m.G0
b=r-32
m.G0=b
d=int32(*_i8(a,uint32(l0)+68))
if 19<=d{goto c
}
i=0
*_u16(a,uint32(l0)+50)=uint16(i)
j=1
t=int32(*_u16(a,uint32(l0)+70))
*_u16(a,uint32(l0+d<<(uint(j)%32)+72))=uint16(t)
u=d+j
*_u8(a,uint32(l0)+68)=uint8(u)
v=int32(*_u8(a,uint32(l0)+1))
w=v&249
*_u8(a,uint32(l0)+1)=uint8(w)
k=l0+120
x= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(k+d<<2))=x
*_u16(a,uint32(l0)+70)=uint16(i)
y= *_i32(a,uint32(l0)+20)
l=l0+116
z=int32(*_u8(a,uint32(l0)+2))
n=Fn23297(m,y,l1,l,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if n==0{goto d
}
p=n
e:J=int32(*_u8(a,uint32(l0)+68))
q=J-1
*_u8(a,uint32(l0)+68)=uint8(q)
K= *_i32(a,uint32(k+base.I32_extend8_s(q)<<2))
*_i32(a,uint32(l0)+116)=K
g=p
b:m.G0=b+32
return g
c: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=78686
*_i32(a,uint32(b))=8713303
h=11
Fn22847(m,h,9158234,b)
a=m.M
s=m.ExcPending
if s==0{g=h
goto b
}
a:return 0
d:f= *_i32(a,uint32(l))
B=int32(*_u16(a,uint32(f)+24))
if B!=0{goto f
}
g:c= *_i32(a,uint32(f)+72)
E=int32(*_u8(a,uint32(c)+28))
if E&32!=0{goto h
}
Fn22906(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
i: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=78700
*_i32(a,uint32(b)+16)=8713303
o=11
Fn22847(m,o,9158234,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
p=o
goto e
f:C=int32(*_u8(a,uint32(f)+1))
D=int32(*_u8(a,uint32(l0)+69))
if C==D{g=0
goto b
}
goto g
h:e= *_i32(a,uint32(c)+20)
F= *_i32(a,uint32(e)+144)
*_i32(a,uint32(e)+144)=c
*_i32(a,uint32(c)+16)=F
G= *_i32(a,uint32(e)+128)
*_i32(a,uint32(e)+128)=G-1
goto i
}
func Fn23489(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,H,b,p,j,q,r,s,t,u,c,v,f,k,w,d int32
var I,J,x,K,y,L,N,O,g,P,Q,h,z,A,R,B int32
var C,S,T,l,D,n,o,E,F,G,i int32
_=N
e=0
H=m.G0
b=H-32
m.G0=b
if l1==e{goto b
}
p= *_i32(a,uint32(l0)+24)
j=p& -134254609
*_i32(a,uint32(l0)+24)=j
*_i32(a,uint32(b)+28)=l0
q=0
*_i32(a,uint32(b)+16)=q
*_i32(a,uint32(b)+12)=15643
*_i32(a,uint32(b)+8)=15644
r= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+4)=r
s=p&134254608
t= *_i32(a,uint32(l1))
if q<t{goto c
}
F=j
G=s
d: *_i32(a,uint32(l0)+24)=F|G
i=e
a:m.G0=b+32
return i
b:i=e
goto a
c:u=t
c=r
v=j
f=s
k=l1+8
w=e
e:d= *_i32(a,uint32(k))
if d!=0{goto f
}
l=u
D=c
n=v
o=f
g:E=w+1
if E<l{u=l
c=D
v=n
f=o
k=k+16
w=E
goto e
}
F=n
G=o
goto d
f:I= *_i32(a,uint32(c)+228)
J= *_i32(a,uint32(d)+24)
x=I+J
*_i32(a,uint32(c)+228)=x
K= *_i32(a,uint32(c))
y= *_i32(a,uint32(K)+132)
if y<x{goto h
}
N=Fn23462(m,b+4,d)
a=m.M
O=m.ExcPending
if O!=0{goto i
}
g= *_i32(a,uint32(b)+4)
P= *_i32(a,uint32(g)+228)
Q= *_i32(a,uint32(d)+24)
*_i32(a,uint32(g)+228)=P-Q
h= *_i32(a,uint32(l0)+24)
z=h&134254608
if z==0{goto j
}
A=h& -134254609
*_i32(a,uint32(l0)+24)=A
R= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=R|h&32784
B=A
C=f|z
k:S= *_i32(a,uint32(g)+40)
if 0<S{goto l
}
T= *_i32(a,uint32(l1))
l=T
D=g
n=B
o=C
goto g
h: *_i32(a,uint32(b))=y
Fn22913(m,c,9538071,b)
a=m.M
L=m.ExcPending
if L==0{i=1
goto a
}
i:return 0
j:B=h
C=f
goto k
l:i=1
goto a
}
func Fn23753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,b,h,k,z,l,n,c,A,B,d,C,D,o,E,p int32
var e,f,F,q,i,g,G,r,j,H,I,J,s,t,K,L int32
var N,O,u,P,v,w,Q,x int32
_=L
y=m.G0
b=y-32
m.G0=b
h=l3
f:k=l0+8+h*48
z= *_i32(a,uint32(k)+8)
l= *_i32(a,uint32(z)+8)
if l!=0{goto g
}
h:w=h+1
Q= *_i32(a,uint32(l0))
if w<Q{h=w
goto f
}
x=0
i:m.G0=b+32
return x
g:n= *_i32(a,uint32(k)+16)
c=l
j:A= *_i32(a,uint32(c)+40)
if A==0{goto b
}
B=int32(*_u16(a,uint32(c)+50))
if B==0{goto b
}
d=0
k:C= *_i32(a,uint32(c)+4)
D=int32(*_u16(a,uint32(C+d<<1)))
if D!=65534{goto a
}
o=d<<4
E= *_i32(a,uint32(c)+40)
p= *_i32(a,uint32(o+E)+8)
e=0
if l2==e{i=e
goto c
}
f=l2
l:F=int32(*_u8(a,uint32(f)+5))
if F&32==0{i=f
goto c
}
q= *_i32(a,uint32(f)+12)
if q!=0{f=q
goto l
}
i=0
c:if p==0{j=e
goto d
}
g=p
m:G=int32(*_u8(a,uint32(g)+5))
if G&32==0{goto n
}
r= *_i32(a,uint32(g)+12)
if r!=0{g=r
goto m
}
j=e
d:H=Fn23652(m,0,i,j,n)
a=m.M
I=m.ExcPending
if I!=0{goto e
}
if H!=0{goto a
}
J= *_i32(a,uint32(c)+40)
s= *_i32(a,uint32(J+o)+8)
*_i32(a,uint32(b)+12)=15580
*_i32(a,uint32(b)+8)=15581
t=0
*_i32(a,uint32(b)+4)=t
K=1
*_u16(a,uint32(b)+24)=uint16(K)
if s==t{goto a
}
L=Fn23462(m,b+4,s)
a=m.M
N=m.ExcPending
if N!=0{goto e
}
O=int32(*_u16(a,uint32(b)+24))
if O!=0{goto a
}
*_i32(a,uint32(l1)+4)= -2
*_i32(a,uint32(l1))=n
x=1
goto i
b:v= *_i32(a,uint32(c)+20)
if v!=0{c=v
goto j
}
goto h
a:u=d+1
P=int32(*_u16(a,uint32(c)+50))
if uint32(u)<uint32(P){d=u
goto k
}
goto b
n:j=g
goto d
e:return 0
}
func Fn23831(m*base.Module,l0 int32,l1 int64){a:=m.M
var t,b,i,j,k,l,n,o,p,q,r int32
var s int64
var c,d,u,v,w,x,y,e,f,z,A,B,C,D,g,h float64
var E,F,G,H,I float64
t=m.G0
b=t-32
if uint64(l1-4503599627370496)<=18437736874454810624{s=base.I64_rem_s(l1,int64(16384))
c=base.F64_convert_i64_s(l1-s)
*_f64(a,uint32(b)+24)=c
d= *_f64(a,uint32(l0))
*_f64(a,uint32(b)+16)=d
*_f64(a,uint32(b)+8)=base.F64_add(d,c)
i=base.F64_gt(base.F64_abs(d),base.F64_abs(c))
if i!=0{j=b+16
}else{j=b+24
}
u= *_f64(a,uint32(j))
v= *_f64(a,uint32(l0)+8)
if i!=0{k=b+24
}else{k=b+16
}
w= *_f64(a,uint32(k))
x= *_f64(a,uint32(b)+8)
*_f64(a,uint32(l0)+8)=base.F64_add(v,base.F64_add(w,base.F64_sub(u,x)))
y= *_f64(a,uint32(b)+8)
*_f64(a,uint32(l0))=y
e=base.F64_convert_i64_s(s)
*_f64(a,uint32(b)+24)=e
f= *_f64(a,uint32(l0))
*_f64(a,uint32(b)+16)=f
*_f64(a,uint32(b)+8)=base.F64_add(f,e)
l=base.F64_gt(base.F64_abs(f),base.F64_abs(e))
if l!=0{n=b+16
}else{n=b+24
}
z= *_f64(a,uint32(n))
A= *_f64(a,uint32(l0)+8)
if l!=0{o=b+24
}else{o=b+16
}
B= *_f64(a,uint32(o))
C= *_f64(a,uint32(b)+8)
*_f64(a,uint32(l0)+8)=base.F64_add(A,base.F64_add(B,base.F64_sub(z,C)))
D= *_f64(a,uint32(b)+8)
*_f64(a,uint32(l0))=D
return
}
g=base.F64_convert_i64_s(l1)
*_f64(a,uint32(b)+24)=g
h= *_f64(a,uint32(l0))
*_f64(a,uint32(b)+16)=h
*_f64(a,uint32(b)+8)=base.F64_add(h,g)
p=base.F64_gt(base.F64_abs(h),base.F64_abs(g))
if p!=0{q=b+16
}else{q=b+24
}
E= *_f64(a,uint32(q))
F= *_f64(a,uint32(l0)+8)
if p!=0{r=b+24
}else{r=b+16
}
G= *_f64(a,uint32(r))
H= *_f64(a,uint32(b)+8)
*_f64(a,uint32(l0)+8)=base.F64_add(F,base.F64_add(G,base.F64_sub(E,H)))
I= *_f64(a,uint32(b)+8)
*_f64(a,uint32(l0))=I
return
}
func Fn23987(m*base.Module,l0 int32)int32{a:=m.M
var r,s,t,u,h,d,v,i,w,c,x,b,j,k,l,n int32
var e,o,f,y,z,A,B,C,D,E,F,G,H,I,g,p int32
var J,K,L,N,O,P,Q,R,S,T,U,q,V int32
var W,X int64
_,_,_,_=C,E,O,Q
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
m.G0=t-32
u= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(u)+52)
if h==0{goto b
}
d=h
e:v= *_i32(a,uint32(d))
if l0!=v{goto f
}
q=0
g:V=m.G0
m.G0=V+32
return q
d:base.Wasm_trap_unreachable()
for{}
b:w= *_i32(a,uint32(l0)+20)
c= *_i32(a,uint32(w)+4)
W=Fn24058(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
X= *_i64(a,uint32(c)+96)
if W==X{goto c
}
b= *_i32(a,uint32(c)+104)
if b==0{goto c
}
j= *_i32(a,uint32(b))
k=1
*_i32(a,uint32(b))=j-k
if j<=k{goto h
}
i: *_i32(a,uint32(c)+104)=0
c:U= *_i32(a,uint32(c)+44)
*_i32(a,uint32(c)+44)=0
q=U
goto g
f:i= *_i32(a,uint32(d)+4)
if i!=0{d=i
goto e
}
goto b
a:return 0
h:l= *_i32(a,uint32(b)+28)
if 0<l{goto j
}
k:J= *(*int32)(unsafe.Add(a,_consts[110]))
if J!=0{goto l
}
m:S= *(*int32)(unsafe.Add(a,_consts[111]))
m.T0[S].(func(*base.Module,int32))(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto i
j:n=0
e=b+40
o=l
n:f= *_i32(a,uint32(e))
if f!=0{goto o
}
g=o
p:p=n+1
if p<g{n=p
e=e+12
o=g
goto n
}
goto k
o:y= *(*int32)(unsafe.Add(a,_consts[110]))
if y!=0{goto q
}
r:G= *(*int32)(unsafe.Add(a,_consts[111]))
m.T0[G].(func(*base.Module,int32))(m,f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+28)
g=I
goto p
q:z= *(*int32)(unsafe.Add(a,_consts[112]))
A=m.T0[z].(func(*base.Module,int32)int32)(m,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=28166848
D= *(*int32)(unsafe.Add(a,_consts[113]))
*(*int32)(unsafe.Add(a,_consts[113]))=D-A
E=28166884
F= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=F-1
goto r
l:K= *(*int32)(unsafe.Add(a,_consts[112]))
L=m.T0[K].(func(*base.Module,int32)int32)(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=28166848
P= *(*int32)(unsafe.Add(a,_consts[113]))
*(*int32)(unsafe.Add(a,_consts[113]))=P-L
Q=28166884
R= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=R-1
goto m
}
func Fn24087(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,h,X,c,Y,Z,aa,v,w,x,k,y,ab,z,l,ac int32
var ad,ae,b,A,n,B,C,D,d,o,E,F,G,p,H,f int32
var I,i,J,q,K,L,r,j,N,O,P,Q,R,S,af,T int32
var e,ag,s,t,u,U,V,ah,g int32
W=m.G0
h=W-16
m.G0=h
X= *_i32(a,uint32(l0)+44)
if X==0{goto e
}
f:m.G0=h+16
return
e:c= *_i32(a,uint32(l1)+24)
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y)+68)
if Z==1{goto g
}
ad= *_i32(a,uint32(l1)+12)
ae= *_i32(a,uint32(ad))
b=ae+c
A=int32(*_i8(a,uint32(b)))
n=A&255
if 0<=A{goto h
}
B=int32(*_i8(a,uint32(b)+1))
C=B&255
if 0<=B{goto i
}
D=int32(*_i8(a,uint32(b)+2))
if 0<=D{goto j
}
d=h+8
o=int32(*_i8(a,uint32(b)))
if 0<=o{goto k
}
E=255
F=o&E
G=int32(*_i8(a,uint32(b)+1))
p=G&E
if 0<=G{goto l
}
H=int32(*_i8(a,uint32(b)+2))
f=(H&127|F<<14)&2080895
if 0<=H{goto m
}
I=int32(*_i8(a,uint32(b)+3))
i=(p<<14|I&127)&2080895
if 0<=I{goto n
}
J=int32(*_u8(a,uint32(b)+4))
q=J|f<<14
K=base.I32_extend8_s(J)
if 0<=K{goto o
}
L=int32(*_i8(a,uint32(b)+5))
r=L&255|i<<14
j=i|f<<7
if 0<=L{goto p
}
N=int32(*_i8(a,uint32(b)+6))
O=N&255|q<<14
if 0<=N{goto q
}
Q=int32(*_i8(a,uint32(b)+7))
R=Q&255|r<<14
S=O&2080895
if 0<=Q{goto r
}
af=int32(*_u8(a,uint32(b)+8))
T=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(R<<8&532709120|(af|S<<(uint(T)%32)))|base.I64_extend_i32_u(int32(uint32(K)>>3)&T|j<<4)<<32
e=9
a:ag= *_i32(a,uint32(h)+8)
s=e
t=ag&2147483647
c:u=t
U=s+c
s:V=1
*_i32(a,uint32(l1)+96)=int32(uint32(u)>>(uint(V)%32))
ah=u&V
*_u8(a,uint32(l1)+100)=uint8(ah)
g=U
b: *_i64(a,uint32(l1)+24)=base.I64_extend_i32_s(g)
goto f
g:aa=0
*_u8(a,uint32(l1)+100)=uint8(aa)
*_i32(a,uint32(l1)+96)=1
v= *_i32(a,uint32(l1)+52)
w= *_i32(a,uint32(l1)+12)
x= *_i32(a,uint32(w)+8)
if v<x{goto t
}
k=x
u:if k<=c{goto v
}
y= *_i32(a,uint32(w))
ab=int32(*_u8(a,uint32(y+c)))
if ab!=0{goto w
}
z=1
*_u8(a,uint32(l1)+100)=uint8(z)
l=c+z
if k<=l{goto d
}
ac=int32(*_u8(a,uint32(l+y)))
if ac!=0{goto d
}
*_i32(a,uint32(l1)+96)=1
g=c+2
goto b
t:k=v
goto u
v:g=c
goto b
w:g=c
goto b
d: *_i32(a,uint32(l1)+96)=0
g=l
goto b
h:u=n
U=c+1
goto s
i:s=2
t=n<<7&16256|C
goto c
j:s=3
t=C<<7&16256|n<<14&2080768|D
goto c
k: *_i64(a,uint32(d))=base.I64_extend_i32_u(o)&255
e=1
goto a
l: *_i64(a,uint32(d))=base.I64_extend_i32_u(F<<7&16256|p)
e=2
goto a
m: *_i64(a,uint32(d))=base.I64_extend_i32_u(f|p<<7&16256)
e=3
goto a
n: *_i64(a,uint32(d))=base.I64_extend_i32_u(i|f<<7)
e=4
goto a
o: *_i64(a,uint32(d))=base.I64_extend_i32_u(q|i<<7)|base.I64_extend_i32_u(int32(uint32(f)>>18))<<32
e=5
goto a
p: *_i64(a,uint32(d))=base.I64_extend_i32_u(r|q<<7&266354560)|base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
e=6
goto a
q:P=7
*_i64(a,uint32(d))=base.I64_extend_i32_u(O&-266354561|r<<(uint(P)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(j)>>11))<<32
e=P
goto a
r: *_i64(a,uint32(d))=base.I64_extend_i32_u(R&-266354561|S<<7)|base.I64_extend_i32_u(int32(uint32(j)>>4))<<32
e=8
goto a
}
func Fn24409(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,x,y,b,h,z,i,A,c,j,B,k,C,D,E,F int32
var G,H,l,n,I,J,K,d,o,e,L,p,N,O,P,q int32
var Q,R,S,r,s,T,t,U,V,W,u,X,Y,Z,f,g int32
var aa,v,ab int32
var ac int64
_=I
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
b=y-16
m.G0=b
h=l1+224
ac= *_i64(a,uint32(h))
if ac<=0{goto g
}
i=1
h:if i==0{goto i
}
j:c= *_i32(a,uint32(l1)+440)
if c&2097152==0{goto k
}
e=c
l:if e&4194304!=0{goto m
}
if e&1!=0{goto b
}
p= *_i32(a,uint32(l1+0)+192)
if p!=0{goto n
}
O= *_i32(a,uint32(l1)+36)
P=int32(*_u8(a,uint32(O)+24))
q=int32(uint32(P&16)>>4)
o:if q==0{goto b
}
Q=Fn24301(m,l0,0,b+15)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
r=base.B2i32(Q!=0)
p:s=0
T=int32(*_u8(a,uint32(l1)+440))
if T&1!=0{goto q
}
t= *_i32(a,uint32(l1+4)+192)
if t!=0{goto r
}
V= *_i32(a,uint32(l1)+36)
W=int32(*_u8(a,uint32(V)+24))
u=int32(uint32(W&16)>>4)
s:if u==0{f=s
g=1
goto c
}
X=Fn24301(m,l0,1,b+14)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=int32(*_u8(a,uint32(b)+14))
f=base.B2i32(X!=0)
g=Z
c:aa=int32(*_u8(a,uint32(b)+15))
v=(aa&g|(f|r))&1
*_u8(a,uint32(l2))=uint8(v)
if v==0{goto d
}
ab= *_i32(a,uint32(l1)+440)
*_i32(a,uint32(l1)+440)=ab|4194304
d:m.G0=b+16
return
f:base.Wasm_trap_unreachable()
for{}
g:z= *_i32(a,uint32(h)+8)
i=base.B2i32(0<z)
goto h
i:Fn24397(m,l0,0)
a=m.M
A=m.ExcPending
if A==0{goto j
}
a:return
k:j= *_i32(a,uint32(l1)+36)
if j==0{d=c
goto e
}
B= *_i32(a,uint32(j)+4)
k= *_i32(a,uint32(B)+44)
if k==0{d=c
goto e
}
C=int32(*_u8(a,uint32(l0)+2166))
if C&2!=0{goto t
}
l=k
n=c
u:I=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,int32(uint32(n&524288)>>19))
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l1)+440)
d=K
e:o=d|2097152
*_i32(a,uint32(l1)+440)=o
e=o
goto l
t: *_i64(a,uint32(l0)+952)=2000
Fn24812(m,l0,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l1)+36)
F= *_i32(a,uint32(E)+4)
G= *_i32(a,uint32(F)+44)
H= *_i32(a,uint32(l1)+440)
l=G
n=H
goto u
m:L=1
*_u8(a,uint32(l2))=uint8(L)
goto d
b:S=1
*_u8(a,uint32(b)+15)=uint8(S)
r=0
goto p
n:N=int32(*_u8(a,uint32(p)+17))
q=N&1
goto o
q:f=s
g=1
goto c
r:U=int32(*_u8(a,uint32(t)+17))
u=U&1
goto s
}
func Fn24606(m*base.Module,l0 int32){a:=m.M
var w,x,y,z,i,A,B,C,d,j,e,D,E,F,k,G int32
var b,l,n,o,f,H,g,p,c,I,J,q,r,K,L,N int32
var O,s,P,h,t,Q,u,R,S,v,T,U,V int32
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
m.G0=y-32
if l0==0{goto b
}
z=int32(*_u8(a,uint32(l0)+144))
if z&1==0{goto b
}
i= *_i32(a,uint32(l0))
if i!=0{goto e
}
f:Fn24276(m,l0+8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn24276(m,l0+40)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=l0+72
j= *_i32(a,uint32(d))
if j!=0{goto g
}
h: *_i32(a,uint32(d)+8)=0
Fn25153(m,l0+88)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b=l0+104
l= *_i32(a,uint32(b))
if l!=0{goto i
}
j:v=0
*_i32(a,uint32(b)+8)=v
base.MemoryFill(m,l0,v,int32(148))
b:T= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[T].(func(*base.Module,int32))(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=m.G0
m.G0=V+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn25480(m,i)
a=m.M
A=m.ExcPending
if A==0{goto f
}
a:return
g:e=j
k:D= *_i32(a,uint32(e))
*_i32(a,uint32(d))=D
E= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[E].(func(*base.Module,int32))(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k= *_i32(a,uint32(d))
if k!=0{e=k
goto k
}
goto h
i:n= *_i32(a,uint32(b)+8)
if n!=0{goto l
}
u=l
m:R= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[R].(func(*base.Module,int32))(m,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b))=0
goto j
l:o=n
f=0
n:H= *_i32(a,uint32(b))
g=H+f<<2
p= *_i32(a,uint32(g))
if p!=0{goto o
}
h=o
p:t=f+1
if uint32(t)<uint32(h){o=h
f=t
goto n
}
Q= *_i32(a,uint32(b))
u=Q
goto m
o:c=p
q:I= *_i32(a,uint32(c))
*_i32(a,uint32(g))=I
J= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=J-1
q= *_i32(a,uint32(c)+4)
if q!=0{goto r
}
s:N= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[N].(func(*base.Module,int32))(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s= *_i32(a,uint32(g))
if s!=0{c=s
goto q
}
P= *_i32(a,uint32(b)+8)
h=P
goto p
r:r= *_i32(a,uint32(b)+4)
if r!=0{goto t
}
c: *_i32(a,uint32(c)+4)=0
goto s
t:K= *_i32(a,uint32(c)+8)
m.T0[r].(func(*base.Module,int32,int32))(m,K,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
goto c
}
func Fn24858(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,f,h,r,d,s,i,t,c,e,u,g,v,j,w,x int32
var y,z,A,k,B,C,D,E,l,F,G,H,I,n,o,p int32
var J,K,b int32
q=m.G0
f=q-16
m.G0=f
h=2
r= *_i32(a,uint32(l0)+16)
d=Fn25192(m,r,8746198)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
i=Fn24524(m,l0,8398581)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if d==0{b=h
goto a
}
if i==0{b=h
goto a
}
c=0
e=Fn24830(m,l0,d,c,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
g=int32(*_u8(a,uint32(d)+152))
*_u8(a,uint32(l1))=uint8(base.B2i32(g==0))
if e!=0{goto d
}
if g!=0{b=c
goto a
}
z= *_i32(a,uint32(i)+8)
if z!=0{goto e
}
k= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(k)+440)
*_i32(a,uint32(k)+440)=B|64
f:C=int32(*_u8(a,uint32(d)+155))
D=C|4
*_u8(a,uint32(d)+155)=uint8(D)
E=int32(*_u8(a,uint32(l0)+1075))
if E&64==0{b=c
goto a
}
l= *_i32(a,uint32(l0)+2064)
if l!=0{goto g
}
H= *(*int32)(unsafe.Add(a,_consts[118]))
if H<=0{b=c
goto a
}
h:I=int32(*_u8(a,uint32(d)+152))
n=I
o=9404324
p=0
i:J= *_i32(a,uint32(n<<2)+uint32(_consts[119]))
*_i32(a,uint32(f))=J
Fn24498(m,l0,o,f)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
b=p
a:m.G0=f+16
return b
b:return 0
d:v=int32(*_u8(a,uint32(l0)+1075))
if v&64==0{goto j
}
j= *_i32(a,uint32(l0)+2064)
if j!=0{goto k
}
y= *(*int32)(unsafe.Add(a,_consts[118]))
if 0<y{goto c
}
b=e
goto a
j:b=e
goto a
c:n=g
o=9062682
p=e
goto i
k:w= *_i32(a,uint32(j)+4)
if w<=0{goto l
}
x= *(*int32)(unsafe.Add(a,_consts[118]))
if 0<x{goto c
}
b=e
goto a
l:b=e
goto a
e:Fn25138(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto f
g:F= *_i32(a,uint32(l)+4)
if F<=0{b=c
goto a
}
G= *(*int32)(unsafe.Add(a,_consts[118]))
if 0<G{goto h
}
b=c
goto a
}
func Fn25014(m*base.Module,l0 int32){a:=m.M
var k,l,n,o,d,p,e,q,r,s,t,f,u,v,w,x int32
var y,z,g,b,A,B,C,D,E,F,h,i,c,G,H,I int32
var J,K,L,j,N,O,P int32
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0)+1072)
d=o&1073741824
p=int32(*_u8(a,uint32(l0)+277))
if p&128!=0{goto f
}
if d==0{goto c
}
f= *_i32(a,uint32(l0)+2064)
if f!=0{goto g
}
w= *(*int32)(unsafe.Add(a,_consts[120]))
if w<=0{goto c
}
h:Fn24495(m,l0,8556898,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c:y=int32(*_u8(a,uint32(l0)+279))
z=y&223
*_u8(a,uint32(l0)+279)=uint8(z)
g= *_i32(a,uint32(l0)+208)
if g==0{goto b
}
b=g
i:A= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0)+208)=A
B= *_i32(a,uint32(b))
C= *_i32(a,uint32(B)+12)
m.T0[C].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[E].(func(*base.Module,int32))(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h= *_i32(a,uint32(l0)+208)
if h!=0{b=h
goto i
}
b:i= *_i32(a,uint32(l0)+200)
if i!=0{goto j
}
d: *_i32(a,uint32(l0)+188)=0
*_i64(a,uint32(l0)+136)=0
N=int32(*_u8(a,uint32(l0)+204))
O=N&254
*_u8(a,uint32(l0)+204)=uint8(O)
P=m.G0
m.G0=P+32
return
e:base.Wasm_trap_unreachable()
for{}
f:if d==0{goto b
}
e= *_i32(a,uint32(l0)+2064)
if e!=0{goto k
}
s= *(*int32)(unsafe.Add(a,_consts[120]))
if s<=0{goto b
}
l:Fn24495(m,l0,8677303,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
k:q= *_i32(a,uint32(e)+4)
if q<=0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[120]))
if 0<r{goto l
}
goto b
a:return
g:u= *_i32(a,uint32(f)+4)
if u<=0{goto c
}
v= *(*int32)(unsafe.Add(a,_consts[120]))
if 0<v{goto h
}
goto c
j:c=i
m:G= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l0)+200)=G
H= *_i32(a,uint32(c))
I= *_i32(a,uint32(H)+24)
m.T0[I].(func(*base.Module,int32,int32))(m,l0,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[K].(func(*base.Module,int32))(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
j= *_i32(a,uint32(l0)+200)
if j!=0{c=j
goto m
}
goto d
goto d
}
func Fn25293(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,q,r,s,b,f,g,c,d,k,i,t,u,v,w,e int32
var x,l,y,z,A,B,C,D,E,n,F,G,H,I,o,J int32
var K,L,N,O,p,h int32
j=0
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
b=s-16
m.G0=b
f= *_i32(a,uint32(l0)+40)
if l1==0{h=j
goto b
}
if l2<0{h=j
goto b
}
g= *_i32(a,uint32(f)+8)
c= *_i32(a,uint32(g)+32)
d= *_i32(a,uint32(g)+36)
k=b+12
i= *_i32(a,uint32(f)+4)
if i!=0{goto f
}
*_i32(a,uint32(k))=0
e=56
g:if d==0{goto a
}
x=int32(*_u8(a,uint32(d)+1075))
if x&64==0{goto a
}
l= *_i32(a,uint32(d)+2064)
if l!=0{goto h
}
i:z= *_i32(a,uint32(f))
A= *_i32(a,uint32(z)+8)
if A<=0{goto a
}
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+4)=e
B= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=B
Fn24491(m,d,f,8441354,b)
a=m.M
C=m.ExcPending
if C!=0{goto d
}
a:D= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=D& -16
*_i32(a,uint32(c)+12)=e
if e!=0{goto j
}
n=int32(*_u8(a,uint32(g)+124))
F=n|4
*_u8(a,uint32(g)+124)=uint8(F)
G= *_i32(a,uint32(b)+12)
if G!=0{goto c
}
H=n|5
*_u8(a,uint32(g)+124)=uint8(H)
c:I=int32(*_u8(a,uint32(c)+20))
if I&1==0{goto k
}
l:O= *_i32(a,uint32(b)+12)
if e!=0{goto m
}
p=O
n:h=p
b:m.G0=b+16
return h
e:base.Wasm_trap_unreachable()
for{}
f:t= *_i32(a,uint32(i))
u= *_i32(a,uint32(t)+36)
v=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,i,d,l1,l2,k)
a=m.M
w=m.ExcPending
if w==0{e=v
goto g
}
d:return 0
h:y= *_i32(a,uint32(l)+4)
if y<=0{goto a
}
goto i
j:if e!=81{goto c
}
E= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=E|9
goto c
k:o=Fn25273(m,f,d,c)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
if o==0{L=int32(*_u8(a,uint32(c)+20))
N=L|1
*_u8(a,uint32(c)+20)=uint8(N)
goto l
}
K= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=K& -16
*_i32(a,uint32(c)+12)=o
h= -1
goto b
m:p= -1
goto n
}
func Fn25325(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,c,s,t,u,h,v,b,w,x,i,d,y,z,A,j int32
var B,C,D,k,E,F,G,H,I,J,K,L,N,O,g,P int32
var l,Q,R,S,T,n,o,U,V,W,X,e,p,Y,f int32
var q int64
_=S
r=m.G0
c=r-96
m.G0=c
s= *_i32(a,uint32(l0)+12)
t=int32(*_u8(a,uint32(s)+188))
u= *_i32(a,uint32(l1)+1076)
*_i32(a,uint32(c)+16)=0
h=27
v= *(*int32)(unsafe.Add(a,_consts[121]))
b=m.T0[v].(func(*base.Module,int32,int32)int32)(m,1,128)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b==0{f=h
goto b
}
x= *(*int32)(unsafe.Add(a,_consts[122]))
*_i32(a,uint32(b))=x
if t&255==3{goto c
}
i=u<<21>>31&24609424
d: *_i32(a,uint32(b)+28)=i
d=b+68
*_i32(a,uint32(d)+16)=0
q=0
*_i64(a,uint32(d)+8)=q
*_i64(a,uint32(d))=q
*_i32(a,uint32(d)+24)=65536
*_i32(a,uint32(d)+28)=2
*_i32(a,uint32(d)+20)=1
y= *_i32(a,uint32(b))
z= *_i32(a,uint32(y)+12)
A= *(*int32)(unsafe.Add(a,_consts[121]))
j=m.T0[A].(func(*base.Module,int32,int32)int32)(m,1,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+32)=j
if j==0{goto e
}
k=Fn24308(m,c+16,27921748,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if k!=0{goto f
}
g= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+12)=g
P= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(g)+8)
Q= *_i32(a,uint32(l))
R= *_i32(a,uint32(Q)+24)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,c+16,79)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
n=0
o=Fn25312(m,l+4,l2,n,P+352,c+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if o==0{goto g
}
Fn24299(m,c+12,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
f=o
b:m.G0=c+96
return f
a:return 0
c:i=24609352
goto d
e:C= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[C].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=h
goto b
f:F= *_i32(a,uint32(b)+64)
G= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[G].(func(*base.Module,int32))(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+64)=0
Fn24276(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+32)
K= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[K].(func(*base.Module,int32))(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[N].(func(*base.Module,int32))(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
f=k
goto b
g:V= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=g
W=int32(*_u8(a,uint32(l0)+16))
X= *_i32(a,uint32(l0)+12)
e=g
h: *_u8(a,uint32(e)+16)=uint8(W)
*_i32(a,uint32(e)+12)=X
p= *_i32(a,uint32(e)+4)
if p!=0{e=p
goto h
}
*_i32(a,uint32(e)+4)=V
f=n
goto b
}
func Fn25643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ac,b,F,ad,j,f,g,s,ae,G,o,H,t,p,I,J int32
var k,af,K,L,N,u,h,v,l,O,w,P,Q,q,r,R int32
var S,ag,T,U,c,d,V,n,x,ah,W,y,X,z,A,Y int32
var Z,B,ai,C,e,D,aj,ak,al,am,an,aa,ab,ao,ap,aq int32
var E,ar,i int32
ac=m.G0
b=ac-32
m.G0=b
*_i32(a,uint32(b)+20)=0
F= *_i32(a,uint32(l3))
if F!=0{goto g
}
h:j= -1
if uint32(l2)<19{i=j
goto c
}
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l1
f= -1
g=b+8
if g==0{c=f
goto a
}
s= *_i32(a,uint32(g)+8)
ae= *_i32(a,uint32(g))
G=s+ae
o= *_i32(a,uint32(g)+4)
H=G-o
if uint32(H)<4{c=f
goto a
}
if uint32(s)<uint32(H){c=f
goto a
}
t= *_i32(a,uint32(o))
p=o+4
*_i32(a,uint32(g)+4)=p
I=G-p
if uint32(s)<uint32(I){c=f
goto a
}
J=8
k=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(J)%32))^base.I32_rotr(t,J)
if uint32(I)<uint32(k){c=f
goto a
}
*_i32(a,uint32(g)+4)=k+p
af=Fn37997(m,9364121)
a=m.M
if af!=k{c=f
goto a
}
K=0
L=9364121
if k==K{goto i
}
N=int32(*_u8(a,uint32(p)))
if N==0{goto j
}
u=o+5
h=L
v=k-1
l=N
k:O=int32(*_u8(a,uint32(h)))
if l!=O{q=h
r=l
goto d
}
if O==0{q=h
r=l
goto d
}
if v==0{q=h
r=l
goto d
}
w=1
P=h+w
Q=int32(*_u8(a,uint32(u)))
if Q!=0{u=u+w
h=P
v=v-w
l=Q
goto k
}
q=P
r=0
d:R=q
S=r
l:ag=int32(*_u8(a,uint32(R)))
T=S-ag
m:if T!=0{goto n
}
U=K
o:c=U
a:if c!=0{i=j
goto c
}
d=b+8
V=b+28
n= -1
if d==0{e=n
goto b
}
x= *_i32(a,uint32(d)+8)
ah= *_i32(a,uint32(d))
W=x+ah
y= *_i32(a,uint32(d)+4)
X=W-y
if uint32(X)<4{e=n
goto b
}
if uint32(x)<uint32(X){e=n
goto b
}
z= *_i32(a,uint32(y))
A=y+4
*_i32(a,uint32(d)+4)=A
Y=W-A
if uint32(x)<uint32(Y){e=n
goto b
}
Z=8
B=int32(uint32((z^base.I32_rotr(z,int32(16)))&-16711936)>>(uint(Z)%32))^base.I32_rotr(z,Z)
if uint32(Y)<uint32(B){e=n
goto b
}
*_i32(a,uint32(b+24))=A
ai= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=ai+B
C=0
if V==C{e=C
goto b
}
*_i32(a,uint32(V))=B
e=C
b:if e!=0{i=j
goto c
}
D=b+8
aj= *_i32(a,uint32(D)+4)
ak= *_i32(a,uint32(D))
al= *_i32(a,uint32(D)+8)
if base.B2i32(uint32(ak+al)<=uint32(aj))==0{i=j
goto c
}
am= *_i32(a,uint32(b)+24)
an= *_i32(a,uint32(b)+28)
aa=b+20
if aa==0{E= -1
goto e
}
ab=Fn18576(m,1087,am,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto f
}
if ab==0{goto p
}
*_i32(a,uint32(aa))=ab
E=0
e:if E!=0{i=j
goto c
}
ar= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3))=ar
i=0
c:m.G0=b+32
return i
g:Fn18570(m,F)
a=m.M
ad=m.ExcPending
if ad==0{*_i32(a,uint32(l3))=0
goto h
}
f:return 0
i:T=0
goto m
j:R=L
S=0
goto l
n:U= -1
goto o
p:ap=Fn25714(m,l0,-14,8417397)
a=m.M
aq=m.ExcPending
if aq!=0{goto f
}
E=ap
goto e
}
func Fn25644(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var E,f,r,F,s,G,b,i,H,I,J,K,L,j,N,O int32
var P,t,Q,R,S,d,g,k,T,u,l,v,n,o,w,x int32
var y,U,e,z,V,W,A,X,Y,h,Z,aa,B,C,ab,p int32
var q,ac,c,ad,D int32
_,_,_,_,_=H,K,O,R,V
E=m.G0
f=E-16
m.G0=f
*_i32(a,uint32(f)+12)=0
r= *_i32(a,uint32(l3))
if r!=0{goto d
}
e:s=f+12
G=m.G0
b=G-16
m.G0=b
i=0
*_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=i
if l0==i{goto f
}
J= *(*int32)(unsafe.Add(a,_consts[123]))
if J==0{goto g
}
h:j=Fn37934(m,l1,8685424)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if j==0{goto i
}
t=Fn25739(m,l0,l2,j,b+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn37923(m,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if t!=0{c=t
goto b
}
d= *_i32(a,uint32(b)+8)
g= -1
if d==0{e=g
goto c
}
k= *_i32(a,uint32(d)+8)
T= *_i32(a,uint32(d))
u=k+T
l= *_i32(a,uint32(d)+4)
v=u-l
if uint32(v)<4{e=g
goto c
}
if uint32(k)<uint32(v){e=g
goto c
}
n= *_i32(a,uint32(l))
o=l+4
*_i32(a,uint32(d)+4)=o
w=u-o
if uint32(k)<uint32(w){e=g
goto c
}
x=8
y=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(n,x)
if uint32(w)<uint32(y){e=g
goto c
}
*_i32(a,uint32(b+12))=o
U= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=U+y
e=0
c:if e==0{goto j
}
k:V=Fn25714(m,l0,-14,9002659)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c= -1
b:m.G0=b+16
if c==0{goto l
}
D= -1
m:m.G0=f+16
return D
d:Fn18570(m,r)
a=m.M
F=m.ExcPending
if F==0{*_i32(a,uint32(l3))=0
goto e
}
a:return 0
f:H=Fn25714(m,0,-14,9050870)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c= -1
goto b
g:K=28167996
L= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=L+1
goto h
i:O=Fn25714(m,l0,-16,8944728)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c= -1
goto b
n:A=0
X=Fn37990(m,9364121,z)
a=m.M
if X==A{goto o
}
B=A
p:C= *_i32(a,uint32(b)+8)
if C!=0{goto q
}
r:if B==0{c= -1
goto b
}
p= *_i32(a,uint32(b)+4)
if s!=0{goto s
}
q=0
if p==q{c=q
goto b
}
Fn18570(m,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c=q
goto b
j:z= *_i32(a,uint32(b)+12)
if z!=0{goto n
}
goto k
o:Y= *_i32(a,uint32(b)+8)
h=0
Z=Fn25618(m,l0,Y,h,h,h,h,b+4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
B=base.B2i32(Z==0)
goto p
q:Fn25726(m,l0,C)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto r
s: *_i32(a,uint32(s))=p
c=0
goto b
l:ad= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l3))=ad
D=0
goto m
}
func Fn25649(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,g,s,D,h,E,b,F,G,H,j,I,J,K,L,N int32
var O,k,P,Q,R,S,T,l,U,V,W,t,X,Y,Z,c int32
var f,n,aa,u,o,v,p,q,w,x,y,ab,e,z,ac,ad int32
var ae,af,i,ag,ah,r,A,ai,d,aj,B int32
_,_,_,_,_,_,_=G,L,P,S,V,Y,ac
C=m.G0
g=C-16
m.G0=g
s= *_i32(a,uint32(l3))
if s!=0{goto d
}
e:h=g+12
E=m.G0
b=E-16
m.G0=b
F= *(*int32)(unsafe.Add(a,_consts[123]))
if F==0{goto f
}
g: *_i32(a,uint32(h))=0
j=Fn17250(m,l1,8685424)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if j!=0{goto h
}
i:k=0
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+8)=k
if l0==k{goto j
}
R= *(*int32)(unsafe.Add(a,_consts[123]))
if R==0{goto k
}
l:l=Fn37934(m,l1,8685424)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l==0{goto m
}
t=Fn25739(m,l0,l2,l,b+8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn37923(m,l)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if t!=0{d=t
goto b
}
c= *_i32(a,uint32(b)+8)
f= -1
if c==0{e=f
goto c
}
n= *_i32(a,uint32(c)+8)
aa= *_i32(a,uint32(c))
u=n+aa
o= *_i32(a,uint32(c)+4)
v=u-o
if uint32(v)<4{e=f
goto c
}
if uint32(n)<uint32(v){e=f
goto c
}
p= *_i32(a,uint32(o))
q=o+4
*_i32(a,uint32(c)+4)=q
w=u-q
if uint32(n)<uint32(w){e=f
goto c
}
x=8
y=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(p,x)
if uint32(w)<uint32(y){e=f
goto c
}
*_i32(a,uint32(b+12))=q
ab= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=ab+y
e=0
c:if e==0{goto n
}
o:ac=Fn25714(m,l0,-14,9002659)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d= -1
b:m.G0=b+16
if d==0{goto p
}
B= -1
q:m.G0=g+16
return B
d:Fn18570(m,s)
a=m.M
D=m.ExcPending
if D==0{*_i32(a,uint32(l3))=0
goto e
}
a:return 0
f:G=28167996
H= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=H+1
goto g
h:J=Fn19137(m,j,16573,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(h))=J
L=Fn17198(m,j)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(h))
if O!=0{d=0
goto b
}
goto i
j:P=Fn25714(m,0,-14,9050870)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d= -1
goto b
k:S=28167996
T= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=T+1
goto l
m:V=Fn25714(m,l0,-16,8944638)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d= -1
goto b
r:ae=Fn37990(m,9149530,z)
a=m.M
if ae==0{goto s
}
r= -1
t:A= *_i32(a,uint32(b)+8)
if A==0{d=r
goto b
}
Fn25726(m,l0,A)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=r
goto b
n:z= *_i32(a,uint32(b)+12)
if z!=0{goto r
}
goto o
s:af= *_i32(a,uint32(b)+8)
i=0
ag=Fn25619(m,l0,af,i,i,i,i,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
r=ag
goto t
p:aj= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l3))=aj
B=0
goto q
}
func Fn25675(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var q,r,s,b,t,u,g,h,f,v,i,w,c,d,k,x int32
var y,z,A,B,C,l,n,o,D,E,F,G,p,H,j,I int32
var J,K,L,N,O,P,e,Q int32
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
m.G0=s-32
b= *_i32(a,uint32(l6))
if b==0{goto d
}
*_i32(a,uint32(b)+4)=l5
*_i32(a,uint32(b))=l4
if uint32(l5)<1073741824{goto e
}
g=l3
f:if uint32(g)<=25{goto g
}
h=g
h:if uint32(h)<uint32(l3){goto i
}
f=l3
j:v= *_i32(a,uint32(l0)+4)
i=m.T0[v].(func(*base.Module,int32,int32)int32)(m,f,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=i
if i!=0{goto k
}
O=Fn25714(m,l0,-6,8670522)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=O
b:Q=m.G0
m.G0=Q+32
return e
c:base.Wasm_trap_unreachable()
for{}
d:t=Fn25714(m,l0,-40,9022230)
a=m.M
u=m.ExcPending
if u==0{e=t
goto b
}
a:return 0
e:g=l5<<2
goto f
g:h=25
goto h
i:f=h
goto j
k:c=f
d=i
l:k=Fn15008(m,b,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if k!=0{goto m
}
l= *_i32(a,uint32(b)+16)
if l==0{goto n
}
n=l
o: *_i32(a,uint32(l1))=d
*_i32(a,uint32(l2))=c-n
e=0
goto b
n:o=0
if base.B2i32(o<=c)&base.B2i32(uint32(c)<=uint32(l3))==o{goto p
}
p=c<<1
H= *_i32(a,uint32(l0)+8)
j=m.T0[H].(func(*base.Module,int32,int32,int32)int32)(m,d,p,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if j!=0{goto q
}
J= *_i32(a,uint32(l0)+12)
m.T0[J].(func(*base.Module,int32,int32))(m,d,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn25714(m,l0,-6,8670562)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=L
goto b
m:if k== -5{goto r
}
z= *_i32(a,uint32(l0)+12)
m.T0[z].(func(*base.Module,int32,int32))(m,d,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn25714(m,l0,-29,8911352)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=B
goto b
r:y= *_i32(a,uint32(b)+16)
n=y
goto o
p:D= *_i32(a,uint32(l0)+12)
m.T0[D].(func(*base.Module,int32,int32))(m,d,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn25714(m,l0,-29,8906222)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=F
goto b
q: *_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=j+c
c=p
d=j
goto l
}
func Fn25878(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,w,b,i,x,y,z,f,j,A,B,C,D,k,l,E int32
var n,F,G,o,H,I,p,g,J,q,r,s,K,c,L,N int32
var O,P,Q,t,u,v,h,R,S,T,d int32
_=A
e=0
w=m.G0
b=w-16
m.G0=b
i=3
x=int32(*_u8(a,uint32(l0)+439))
if x!=i{goto f
}
f=8
j=i
g:if j!=l2{goto h
}
*_i32(a,uint32(b)+12)=f&255*16843009
Fn25836(m,l0,b+12,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if l2==0{goto d
}
k= *_i32(a,uint32(l0)+220)
l=768
E=int32(*_u8(a,uint32(l0)+391))
if E&32!=0{goto i
}
n=base.B2i32(k&2048==0)
j:if n==0{goto d
}
F= *_i32(a,uint32(l0)+416)
G=Fn14991(m,F,b+12,l2)
a=m.M
*_i32(a,uint32(l0)+416)=G
d:o=0
H=Fn25846(m,l0,o,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{d=e
goto b
}
if l2==0{goto e
}
p=l2
g=b+12
k:J=int32(*_u8(a,uint32(g)))
q=255
if uint32((J-1)&q)<uint32(f&q){goto l
}
Fn25816(m,l0,9018971)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=e
b:m.G0=b+16
return d
f:y=int32(*_u8(a,uint32(l0)+440))
z=int32(*_u8(a,uint32(l0)+443))
f=y
j=z
goto g
h:A=Fn25846(m,l0,l2,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn25816(m,l0,8826205)
a=m.M
C=m.ExcPending
if C==0{d=e
goto b
}
a:return 0
i:n=base.B2i32(k&l!=l)
goto j
e:c=int32(*_u8(a,uint32(b)+12))
L=int32(*_u8(a,uint32(l0)+439))
if L&2!=0{goto m
}
*_u8(a,uint32(l0)+571)=uint8(c)
Q=int32(*_u8(a,uint32(b)+13))
t=Q
u=c
v=c
n: *_u8(a,uint32(l0)+572)=uint8(t)
*_u8(a,uint32(l0)+570)=uint8(v)
*_u8(a,uint32(l0)+569)=uint8(u)
*_u8(a,uint32(l0)+568)=uint8(c)
h=l0+568
if l0==0{goto c
}
if l1==0{goto c
}
if h==0{goto c
}
R=int32(*_u8(a,uint32(h)+4))
*_u8(a,uint32(l1)+112)=uint8(R)
S= *_i32(a,uint32(h))
*_i32(a,uint32(l1)+108)=S
T= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=T|2
c:d=3
goto b
l:r=1
s=p-r
if s!=0{p=s
g=g+r
goto k
}
goto e
m:N=int32(*_u8(a,uint32(b)+15))
O=int32(*_u8(a,uint32(b)+13))
P=int32(*_u8(a,uint32(b)+14))
t=N
u=O
v=P
goto n
}
func Fn25960(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,c,d,l,n,o,p,e,f,q,r,s,t,g,h int32
var u,v,w,x,y,z,A,B,C,i,D,E,j int32
var F,G,H,I,J,K int64
k=m.G0
b=k-16
m.G0=b
c= *_i32(a,uint32(l0)+8)
if c==0{goto a
}
d= *_i32(a,uint32(l0)+32)
if d==0{goto a
}
l= *_i32(a,uint32(l0)+56)
if l==0{goto a
}
n= *_i32(a,uint32(l0)+80)
if n==0{goto a
}
o= *_i32(a,uint32(l0)+104)
if o==0{goto a
}
F=int64(*_i32(a,uint32(l0)+28))
G=int64(*_i32(a,uint32(l0)+4))
if F*base.I64_extend_i32_u(c)<G*base.I64_extend_i32_u(d){goto d
}
p= *_i32(a,uint32(l0)+52)
if p==0{goto e
}
e= *_i32(a,uint32(l0)+16)
if e==0{goto a
}
f= *_i32(a,uint32(l0)+40)
if f==0{goto a
}
q= *_i32(a,uint32(l0)+64)
if q==0{goto a
}
r= *_i32(a,uint32(l0)+88)
if r==0{goto a
}
s= *_i32(a,uint32(l0)+112)
if s==0{goto a
}
H=int64(*_i32(a,uint32(l0)+36))
I=int64(*_i32(a,uint32(l0)+12))
if H*base.I64_extend_i32_u(e)<I*base.I64_extend_i32_u(f){goto d
}
t= *_i32(a,uint32(l0)+60)
if t==0{goto e
}
g= *_i32(a,uint32(l0)+24)
if g==0{goto a
}
h= *_i32(a,uint32(l0)+48)
if h==0{goto a
}
u= *_i32(a,uint32(l0)+72)
if u==0{goto a
}
v= *_i32(a,uint32(l0)+96)
if v==0{goto a
}
w= *_i32(a,uint32(l0)+120)
if w==0{goto a
}
J=int64(*_i32(a,uint32(l0)+44))
K=int64(*_i32(a,uint32(l0)+20))
if J*base.I64_extend_i32_u(g)<K*base.I64_extend_i32_u(h){goto d
}
x= *_i32(a,uint32(l0)+68)
if x==0{goto e
}
y= *_i32(a,uint32(l0)+128)
if y!=0{goto f
}
g:Fn25952(m,l1,9142403,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c:j=24
h:m.G0=b+16
return j
a:Fn25952(m,l1,9142450,0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto c
i:i= *_i32(a,uint32(l0)+140)
if uint32(i)<2{j=0
goto h
}
*_i32(a,uint32(b))=i
Fn25952(m,l1,9142358,b)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto c
e:Fn25952(m,l1,9142500,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto c
d:Fn25952(m,l1,9142292,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto c
f:z= *_i32(a,uint32(l0)+136)
if z!=0{goto i
}
goto g
b:return 0
}
func Fn25974(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,A,ae,i,B,C,af,D,E,f,ag,ah,d,F,j,G int32
var H,ai,aj,ak,k,al,am,g,l,an,I,n,ao,J,K,b int32
var L,N,o,O,p,P,q,Q,ap,R,r,aq,c,S,T,s int32
var U,t,V,u,e,h,W,X,v,Y,ar,w,as,at,au,x int32
var Z,aa,av,aw,ab,y,ax,ac int32
var ad int64
z=0
*_i32(a,uint32(l2))=z
if l1==z{goto e
}
A= *_i32(a,uint32(l0)+8)
if A==0{goto a
}
ae= *_i32(a,uint32(l0))
i=ae
B=A
f:C= *_i32(a,uint32(i))
af= *_i32(a,uint32(C))
if l1!=af{goto g
}
*_i32(a,uint32(l2))=C
h:ac=0
i:return ac
e:return 29
a:E=0
f= *_i32(a,uint32(l0)+8)
ag= *_i32(a,uint32(l0)+12)
if f==ag{goto j
}
k=f
k: *_i32(a,uint32(l0)+8)=k+1
al= *_i32(a,uint32(l0))
am= *_i32(a,uint32(l0)+4)
g=al+am*k
b:if g==0{ac=26
goto i
}
l=Fn38022(m,180)
a=m.M
*_i32(a,uint32(l2))=l
if l==0{goto l
}
J=0
base.MemoryFill(m,l,J,int32(180))
K= *_i32(a,uint32(l2))
*_i32(a,uint32(g))=K
b=K+92
L=72
N=16
*_i32(a,uint32(b)+12)=N
*_i32(a,uint32(b)+8)=J
*_i32(a,uint32(b)+4)=L
if int64(uint64(base.I64_extend_i32_u(L)*base.I64_extend_i32_u(N))>>32)!=0{goto m
}
O=1152
p=Fn25953(m,O)
a=m.M
*_i32(a,uint32(b))=p
if p==0{goto n
}
base.MemoryFill(m,p,int32(0),O)
q=1
c:Q= *_i32(a,uint32(l2))
if q==0{goto o
}
c=Q+108
S=16
T=1
*_i32(a,uint32(c)+12)=T
*_i32(a,uint32(c)+8)=0
*_i32(a,uint32(c)+4)=S
if int64(uint64(base.I64_extend_i32_u(S)*base.I64_extend_i32_u(T))>>32)!=0{goto p
}
U=16
t=Fn25953(m,U)
a=m.M
*_i32(a,uint32(c))=t
if t==0{goto q
}
base.MemoryFill(m,t,int32(0),U)
u=1
d:e= *_i32(a,uint32(l2))
if u==0{goto r
}
*_i32(a,uint32(e)+4)=l0
*_i32(a,uint32(e))=l1
goto h
g:D=B-1
if D!=0{i=i+4
B=D
goto f
}
goto a
j:ah= *_i32(a,uint32(l0)+4)
d=ah*f
if d|f<0{g=E
goto b
}
F= *_i32(a,uint32(l0))
j=Fn25953(m,d<<1)
a=m.M
if j==0{g=E
goto b
}
*_i32(a,uint32(l0))=j
G=0
H=base.B2i32(d==G)
if H==G{goto s
}
t:if H==0{goto u
}
v:aj= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aj<<1
Fn38023(m,F)
a=m.M
ak= *_i32(a,uint32(l0)+8)
k=ak
goto k
s:base.MemoryFill(m,d+j,int32(0),d)
goto t
u:ai= *_i32(a,uint32(l0))
base.MemoryCopy(m,ai,F,d)
goto v
l:an= *_i32(a,uint32(l0)+8)
I=an-1
*_i32(a,uint32(l0)+8)=I
n= *_i32(a,uint32(l0)+4)
if n!=0{goto w
}
x:return 26
w:ao= *_i32(a,uint32(l0))
base.MemoryFill(m,ao+n*I,int32(0),n)
goto x
m:o=0
*_i32(a,uint32(b)+12)=o
*_i32(a,uint32(b))=o
q=o
goto c
n:P=0
*_i32(a,uint32(b)+12)=P
q=P
goto c
o:Fn38023(m,Q)
a=m.M
*_i32(a,uint32(l2))=0
ap= *_i32(a,uint32(l0)+8)
R=ap-1
*_i32(a,uint32(l0)+8)=R
r= *_i32(a,uint32(l0)+4)
if r!=0{goto y
}
z:return 26
y:aq= *_i32(a,uint32(l0))
base.MemoryFill(m,aq+r*R,int32(0),r)
goto z
p:s=0
*_i32(a,uint32(c)+12)=s
*_i32(a,uint32(c))=s
u=s
goto d
q:V=0
*_i32(a,uint32(c)+12)=V
u=V
goto d
r:h=e+92
W= *_i32(a,uint32(e)+100)
if W!=0{goto A
}
B:aa= *_i32(a,uint32(h))
if aa!=0{goto C
}
D:ad=0
*_i64(a,uint32(h)+8)=ad
*_i64(a,uint32(h))=ad
av= *_i32(a,uint32(l2))
Fn38023(m,av)
a=m.M
*_i32(a,uint32(l2))=0
aw= *_i32(a,uint32(l0)+8)
ab=aw-1
*_i32(a,uint32(l0)+8)=ab
y= *_i32(a,uint32(l0)+4)
if y!=0{goto E
}
F:return 26
A:X=W
v=24
Y=0
G:ar= *_i32(a,uint32(h))
w=ar+v
as= *_i32(a,uint32(w-20))
if as!=0{goto H
}
x=X
I:Z=Y+1
if uint32(Z)<uint32(x){X=x
v=v+72
Y=Z
goto G
}
goto B
H:at= *_i32(a,uint32(w))
Fn38023(m,at)
a=m.M
*_i64(a,uint32(w))=0
au= *_i32(a,uint32(e)+100)
x=au
goto I
C:Fn38023(m,aa)
a=m.M
goto D
E:ax= *_i32(a,uint32(l0))
base.MemoryFill(m,ax+y*ab,int32(0),y)
goto F
}
func Fn29195(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var o,f,a,g,p,q,c,h,r,s,d,i,j,k,t,l int32
var n,e int32
var u,v float64
o=0
if o<l2{f=l2
}else{f=o
}
a=l0-16
g=f
for{if g!=0{u= *(*float64)(unsafe.Add(b,uint32(a+16)))
*(*float64)(unsafe.Add(b,uint32(a+8)))=u
*(*float64)(unsafe.Add(b,uint32(a)))=u
a=a+l3<<3
g=g-1
continue
}
break
break
}
p=3
q=l1<<(uint(p)%32)
c=0
h=l0+q
for{if c==f{break
}
v= *(*float64)(unsafe.Add(b,uint32(l0+l3*c<<3+q-8)))
e=0
for{if e==16{break
}
*(*float64)(unsafe.Add(b,uint32(e+h)))=v
e=e+8
continue
break
}
c=c+1
h=h+l3<<(uint(p)%32)
continue
break
}
r=3
s=16
d=l1<<(uint(r)%32)+32
i=2
j=l0-l3<<4-s
for{if i==0{break
}
if d!=0{base.MemoryCopy(m,j,l0-s,d)
}else{}
i=i-1
j=j+l3<<(uint(r)%32)
continue
break
}
k=3
t=16
l=2
n=l2*l3<<(uint(k)%32)+l0-t
for{if l==0{break
}
if d!=0{base.MemoryCopy(m,n,l0+l3*(l2-1)<<(uint(k)%32)-t,d)
}else{}
l=l-1
n=n+l3<<(uint(k)%32)
continue
break
}
return
}
func Fn29288(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32)int32{a:=m.M
var K,L,N,b,O,v,h,w,P,Q,x,R,S,f,T,U int32
var i,y,j,k,V,z,W,X,Y,A,Z,l,aa,B,n,ab int32
var o,p,q,r,ac,ad,ae,C,af,ag,ah,ai,aj,ak,al,am int32
var c,an,d,D,ao,ap,E,aq,s,F,G,H,ar,as,t,I int32
var J,at,e,g,au,av,aw,ax,u int32
var ay int64
K=m.G0
L=m.G4
if K-L<65536{goto f
}
N=m.G0
b=N-16
m.G0=b
O= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+8)=O
v=b+8
h=0
w=int32(*_i16(a,uint32(v)+2))
P= *_i32(a,uint32(l4))
if w<P{f=h
goto b
}
Q= *_i32(a,uint32(l4)+4)
if Q<w{f=h
goto b
}
x=int32(*_i16(a,uint32(v)))
R= *_i32(a,uint32(l4)+8)
if x<R{f=h
goto b
}
S= *_i32(a,uint32(l4)+12)
f=base.B2i32(x<=S)
b:if f==0{goto g
}
if l11!=0{goto h
}
i= *_i32(a,uint32(l5))
y= *_i32(a,uint32(l5)+12)
j= *_i32(a,uint32(y))
k= *_i32(a,uint32(l5)+8)
V= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+4)=V
z=b+4
W= *_i32(a,uint32(k))
X= *_i32(a,uint32(k)+16)
Y=int32(*_i16(a,uint32(z)))
A=3
Z=int32(*_i16(a,uint32(z)+2))
l=W+X*(Y>>(uint(A)%32))+Z>>(uint(A)%32)
aa=int32(*_u16(a,uint32(l2)))
B=7
n=aa&B
ab=int32(*_u16(a,uint32(l2)+2))
o=ab&B
p= *_i32(a,uint32(k)+16)
q= *_i32(a,uint32(y)+16)
r= *_i32(a,uint32(l5)+16)
if r==0{goto i
}
C= *_i32(a,uint32(l5)+20)
if C!=0{goto j
}
ak= *_i32(a,uint32(i)+20)
al=m.T0[ak].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l,p,o,n,j,q,b+12,r)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
c=al
d:an=m.G0
d=an-16
m.G0=d
D=int32(*_u8(a,uint32(l6)+8))
if D==4{e=0
goto a
}
ay=int64(*_i32(a,uint32(l6)+24))
ao= *_i32(a,uint32(l6)+12)
ap=int32(*_u16(a,uint32(l2)+2))
E= *_i32(a,uint32(l6))
aq=int32(*_u16(a,uint32(E)+2))
s=ap-aq
*_u16(a,uint32(d)+14)=uint16(s)
F=15
G=base.I32_extend16_s(s)>>(uint(F)%32)
H=s^G-G
ar=int32(*_u16(a,uint32(l2)))
as=int32(*_u16(a,uint32(E)))
t=ar-as
*_u16(a,uint32(d)+12)=uint16(t)
I=base.I32_extend16_s(t)>>(uint(F)%32)
J=t^I-I
switch D{case 0:goto k
case 1:goto l
default:e=0
case 3:goto m
}
a:m.G0=d+16
g=e+c
au= *_i32(a,uint32(l7))
if uint32(au)<=uint32(g){u=g
goto e
}
*_i32(a,uint32(l7))=g
av= *_i32(a,uint32(l2))
*_i32(a,uint32(l3))=av
*_i32(a,uint32(l9))=c
aw= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l8))=aw
ax= *_i32(a,uint32(l10))
*_i32(a,uint32(l10))=ax|1
u=g
e:m.G0=b+16
return u
f:base.Wasm_trap_unreachable()
for{}
g:u=2147483647
goto e
h:T=Fn29291(m,l0,l1,l2,l5,b+12)
a=m.M
U=m.ExcPending
if U==0{c=T
goto d
}
c:return 0
i:ac= *_i32(a,uint32(i)+16)
ad=m.T0[ac].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l,p,o,n,j,q,b+12)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
c=ad
goto d
j:af= *_i32(a,uint32(l5)+24)
ag= *_i32(a,uint32(l5)+28)
ah= *_i32(a,uint32(i)+40)
ai=m.T0[ah].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l,p,o,n,j,q,r,C,af,ag,b+12)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
c=ai
goto d
m:e=(base.I32_extend16_s(H)+base.I32_extend16_s(J))>>3
goto a
l:e=(base.I32_extend16_s(H)+base.I32_extend16_s(J))>>2
goto a
k:at=Fn29264(m,d+12,ao,l6+16)
a=m.M
e=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(at)*ay- -8192)>>14))
goto a
}
func Fn29463(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int64{a:=m.M
var ag,G,H,ah,I,J,e,b,ai,c,K,d,f,L,g,N int32
var O,P,Q,R,aj,ak,S,T,U,h,i,j,k,V,W,X int32
var l,n,o,p,q,r,Y,al,am,Z,s,aa,ab,ac,t,u int32
var v,w,x,y,ad,an,ao,ae,z int32
var A,B,C,D,E,F,af int64
ag=int32(*_u8(a,uint32(l5)+uint32(_consts[124])))
G=2
H=ag+G
ah=int32(*_u8(a,uint32(l5)+uint32(_consts[125])))
I=ah+G
J=1
if J<<(uint(l5)%32)&262172!=0{goto c
}
e=3
d:b=int32(*_u8(a,uint32(l5)+uint32(_consts[126])))
ai=base.I32_div_u_s(int32(16),b)
c=int32(*_u8(a,uint32(l5)+uint32(_consts[127])))
K=0
d=K
f=K
A=0
e:if d<l4{goto f
}
return int64(uint64(A)>>(uint(base.I64_extend_i32_u(l6<<1))%64))
c:e=J
goto d
f:L=1
g=l3+d<<(uint(L)%32)
N=int32(*_u8(a,uint32(g)))
O=int32(*_u8(a,uint32(g)+1))
P=int32(int64(l0+l1*l7+l8+N<<(uint(H)%32)*l1)+int64(O<<(uint(I)%32)))
Q=l2+d<<(uint(H+I)%32)<<(uint(L)%32)
if l4<=f+e{goto a
}
R=g+e<<1
aj=int32(*_u8(a,uint32(R)))
if N!=aj{goto a
}
ak=int32(*_u8(a,uint32(R)+1))
if ak!=e+O{goto a
}
S=base.I32_div_s(int32(16),b)
T=0
if T<S{goto g
}
U=T
h:h=P
i=U
B=0
j=Q
i:if i==0{goto j
}
k=0
if k<c{goto k
}
V=k
l:W=0
if W<b{goto m
}
X=W
n:l=h
n=j
o=k
C=0
o:if o!=V{goto p
}
h=b+h
i=i-1
B=C+B
j=j+b*c<<1
goto i
b:d=z+d
f=z+f
A=af+A
goto e
a:s=0
if s<c{goto q
}
aa=s
r:ab=0
if ab<b{goto s
}
ac=ab
t:t=P
u=Q
v=s
E=0
u:if v!=aa{goto v
}
z=1
af=E
goto b
j:z=ai
af=B
goto b
g:U=S
goto h
k:V=c
goto l
m:X=b
goto n
p:p=l
q=n
r=X
D=C
w:if r==0{l=l+l1
n=n+b<<1
o=o+1
C=D
goto o
}
Y=1
al=int32(*_u8(a,uint32(p)))
am=int32(*_u16(a,uint32(q)))
Z=al-am
p=p+Y
q=q+2
r=r-Y
D=D+base.I64_extend_i32_u(Z*Z)
goto w
q:aa=c
goto r
s:ac=b
goto t
v:w=t
x=u
y=ac
F=E
x:if y==0{t=t+l1
u=u+b<<1
v=v+1
E=F
goto u
}
ad=1
an=int32(*_u8(a,uint32(w)))
ao=int32(*_u16(a,uint32(x)))
ae=an-ao
w=w+ad
x=x+2
y=y-ad
F=F+base.I64_extend_i32_u(ae*ae)
goto x
}
func Fn29769(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var i,Z,j,r,aa,ab,s,t,k,ac,ad,u,v,ae,af,b int32
var ag,e,w,ah,d,x,y,z,A,ai,B,C,D,aj,f,ak int32
var al,E,am,F,G,an,c,ao,ap,H,aq,g,l,I,J,K int32
var L,ar,as,N,at,O,au,h,n,P,av,Q,R,S,o,p int32
var q,T,aw,U,V,W,X,Y,ax int32
i=l0+l1*72
Z= *_i32(a,uint32(i)+16)
j=1
r=int32(*_u16(a,uint32(Z+l2<<(uint(j)%32))))
aa=int32(*_u8(a,uint32(l3)+uint32(_consts[128])))
ab=int32(*_u8(a,uint32(l3)+uint32(_consts[129])))
s=0
t=base.B2i32(l1!=s)
k=l0+int32(uint32(aa+ab+j)>>(uint(j)%32))*7552+t*3776+43396
if r==s{goto b
}
u=3
v= *_i32(a,uint32(l3<<7+25324160+l4<<(uint(u)%32)))
ae= *_i32(a,uint32(l5))
af= *_i32(a,uint32(k+ae<<(uint(u)%32)))
b=0
if b<l1{c=b
goto a
}
ag= *_i32(a,uint32(l0)+uint32(_consts[130]))
e= *_i32(a,uint32(ag))
w=int32(*_u16(a,uint32(e)+155))
if w&128==0{goto c
}
d=1
d:x=int32(1)<<(uint(l3)%32)
if x&399376!=0{c=b
goto a
}
y=int32(*_u8(a,uint32(l3)+uint32(_consts[128])))
if x&99848!=0{goto e
}
if l6!=0{goto f
}
A=1
ai=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l3)%32))&A|d<<(uint(A)%32))+uint32(_consts[133])))
B=ai
g:C=B&255
if C==0{c=b
goto a
}
D=C
h:aj= *_i32(a,uint32(l0+224+w&7<<2)+uint32(_consts[131]))
if aj!=0{c=b
goto a
}
f= *_i32(a,uint32(d*24+D<<2)+uint32(_consts[132]))
if d!=0{goto i
}
if f<=0{c=b
goto a
}
ak=int32(*_u8(a,uint32(e)+79))
if ak!=0{goto j
}
E=e+2
k:am=int32(*_u8(a,uint32(E)))
F=l0+f*3328+y*832+33256
G=am
l:an= *_i32(a,uint32(F+G<<6+l4<<2))
c=an
a:ao=int32(*_i8(a,uint32(l3)+uint32(_consts[134])))
ap=int32(*_u8(a,uint32(l4)+uint32(_consts[135])))
H=0
aq=m.G0
g=aq-16
m.G0=g
l=Fn29104(m,r,g+12)
a=m.M
I= *_i32(a,uint32(l0+ao*176+t*88+81156+base.B2i32(ap!=H)*44+l<<2-4))
J=int32(*_i16(a,uint32(l<<1)+uint32(_consts[136])))
if H<J{goto m
}
N=I
n:m.G0=g+16
at= *_i32(a,uint32(i)+8)
O=at+l2<<6
au= *_i32(a,uint32(i)+16)
h=1
n=int32(*_u16(a,uint32(au+l2<<(uint(h)%32))))
P=n-h
av=int32(*_i16(a,uint32(v+P<<(uint(h)%32))))
Q=2
R= *_i32(a,uint32(O+av<<(uint(Q)%32)))
S=R>>31
o=v+n<<(uint(h)%32)-4
p=n-Q
q=(R^S-S)<<11-2048
o:if 0<=p{goto p
}
return c+af+N+P*1251+q
b:ac= *_i32(a,uint32(l5))
ad= *_i32(a,uint32(k+ac<<3)+4)
return ad
c:ah=int32(*_i8(a,uint32(e)+16))
d=base.B2i32(0<ah)
goto d
e:B=d
goto g
f:if d!=0{goto q
}
z=2
r:D=z
goto h
q:z=1
goto r
i:if f<=0{c=b
goto a
}
F=l0+f<<8+32232
G=y
goto l
j:al=int32(*_u8(a,uint32(e)+78))
E=al+25619648
goto k
m:K=1
L=J-K
ar= *_i32(a,uint32(g)+12)
as= *_i32(a,uint32(k+l<<3+int32(uint32(ar)>>(uint(L)%32))&K<<2+1472))
N=L<<9+I+as
goto n
p:T=14
aw=int32(*_i16(a,uint32(o)))
U= *_i32(a,uint32(O+aw<<2))
V=U>>31
W=U^V-V
if uint32(T)<=uint32(W){goto s
}
X=W
t:Y=2
ax= *_i32(a,uint32(X<<(uint(Y)%32))+uint32(_consts[137]))
o=o-Y
p=p-1
q=ax+q
goto o
s:X=T
goto t
}
func Fn29939(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,c,k,e,l,n,o,t,p,f,u,v,g,b,K,q int32
var h,w,L,N,x,O,i,r,y,P,Q,z,A,B,C,D int32
var j,s,E,R,F,G,S,T,H,I,J,U,V int32
d= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+4)
if k!=0{goto b
}
U= *(*int32)(unsafe.Add(a,_consts[138]))
m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,l3,d,l4,l1,l2,c)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
a:return
b:if l2<=l1{goto a
}
if c<=0{goto a
}
e= -1
l=int32(base.Ui32(int32(8))>>(uint(k)%32))
n=int32(int64(e<<(uint(l)%32))^int64(e))
o=int32(int64(e<<(uint(k)%32))^int64(e))
t=l1
p=l3
f=l4
d:u=0
if c==1{goto e
}
v=u
g=p
b=0
f:if b&o!=0{goto g
}
K=int32(*_u8(a,uint32(g)))
q=K
h=g+1
h:w=f+b
L= *_i32(a,uint32(d+q&n<<2))
N=int32(uint32(L)>>8)
*_u8(a,uint32(w))=uint8(N)
x=1
if(b+x)&o!=0{goto i
}
O=int32(*_u8(a,uint32(h)))
i=h+1
r=O
j:y=2
P= *_i32(a,uint32(d+n&r<<(uint(y)%32)))
Q=int32(uint32(P)>>8)
*_u8(a,uint32(w+x))=uint8(Q)
z=int32(uint32(r)>>(uint(l)%32))
A=b+y
if A!=c&2147483646{v=z
g=i
b=A
goto f
}
B=b+2
C=f+B
if c&1==0{H=i
I=C
goto k
}
D=z
j=i
s=C
E=B
l:if E&o==0{goto m
}
F=D
G=j
n:S= *_i32(a,uint32(d+F&n<<2))
T=int32(uint32(S)>>8)
*_u8(a,uint32(s))=uint8(T)
H=G
I=s+1
k:J=t+1
if J!=l2{t=J
p=H
f=I
goto d
}
goto a
e:D=u
j=p
s=f
E=0
goto l
g:q=v
h=g
goto h
i:i=h
r=int32(uint32(q)>>(uint(l)%32))
goto j
m:R=int32(*_u8(a,uint32(j)))
F=R
G=j+1
goto n
c:return
}
func Fn30400(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,f,g,p,q,r,s,c,d,h,b,i,t,u int32
var v,w,j,x,y,z,A,B,C,D,k,E,F,G,H,e int32
var I int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+416)
*_i32(a,uint32(f)+24)=g
*_i32(a,uint32(f)+20)=121
p= *_i32(a,uint32(l0))
*_i32(a,uint32(p)+28)=l1
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+4)
m.T0[r].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=7
d=208
h=1
b=g
f:if b<192{goto b
}
if uint32(b-216)<4294967288{goto c
}
if b==(l1+h)&c|d{goto c
}
if b==(l1+2)&c|d{goto c
}
if b==(l1-h)&c|d{goto b
}
if b==(l1+6)&c|d{goto b
}
i= *_i32(a,uint32(l0))
*_i32(a,uint32(i)+24)=b
*_i32(a,uint32(i)+20)=97
t= *_i32(a,uint32(l0))
*_i32(a,uint32(t)+28)=1
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32,int32))(m,l0,4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+416)=0
e=1
d:I=m.G0
m.G0=I+32
return e
e:base.Wasm_trap_unreachable()
for{}
a:return 0
g:k= *_i32(a,uint32(l0))
*_i32(a,uint32(k)+24)=b
*_i32(a,uint32(k)+20)=97
E= *_i32(a,uint32(l0))
*_i32(a,uint32(E)+28)=3
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+4)
m.T0[G].(func(*base.Module,int32,int32))(m,l0,4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=1
goto d
c:goto g
b:j= *_i32(a,uint32(l0))
*_i32(a,uint32(j)+24)=b
*_i32(a,uint32(j)+20)=97
x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+28)=2
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32,int32))(m,l0,4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn30401(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{e=0
goto d
}
D= *_i32(a,uint32(l0)+416)
b=D
goto f
}
func Fn30658(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,b,g,w,x,y,h,c,z,A,B,i,j,d int32
var C,D,E,k,l,n,o,e,p,F,G,H,q,r,f,s int32
var I,J,K,L int32
t=m.G0
u=m.G4
if t-u<65536{goto d
}
v=m.G0
m.G0=v-32
b= *_i32(a,uint32(l0)+4)
if 2<=uint32(l1){goto e
}
if l1!=1{goto a
}
h= *_i32(a,uint32(b)+68)
if h!=0{goto f
}
g: *_i32(a,uint32(b)+68)=0
j= *_i32(a,uint32(b)+72)
if j!=0{goto h
}
i: *_i32(a,uint32(b)+72)=0
a:l=b+l1<<2
n=l+60
o= *_i32(a,uint32(n))
*_i32(a,uint32(n))=0
if o!=0{goto j
}
k:q=l+52
r= *_i32(a,uint32(q))
*_i32(a,uint32(q))=0
if r!=0{goto l
}
b:L=m.G0
m.G0=L+32
return
d:base.Wasm_trap_unreachable()
for{}
e:g= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+24)=l1
*_i32(a,uint32(g)+20)=14
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w))
m.T0[x].(func(*base.Module,int32))(m,l0)
a=m.M
y=m.ExcPending
if y==0{goto a
}
c:return
f:c=h
m:z= *_i32(a,uint32(c)+40)
if z!=0{goto n
}
o:i= *_i32(a,uint32(c)+44)
if i!=0{c=i
goto m
}
goto g
n: *_i32(a,uint32(c)+40)=0
A= *_i32(a,uint32(c)+56)
m.T0[A].(func(*base.Module,int32,int32))(m,l0,c+48)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
goto o
h:d=j
p:C= *_i32(a,uint32(d)+40)
if C!=0{goto q
}
r:k= *_i32(a,uint32(d)+44)
if k!=0{d=k
goto p
}
goto i
q: *_i32(a,uint32(d)+40)=0
D= *_i32(a,uint32(d)+56)
m.T0[D].(func(*base.Module,int32,int32))(m,l0,d+48)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
goto r
j:e=o
s:p= *_i32(a,uint32(e))
F= *_i32(a,uint32(e)+4)
G= *_i32(a,uint32(e)+8)
Fn38023(m,e)
a=m.M
H= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=H-(F+G+19)
if p!=0{e=p
goto s
}
goto k
l:f=r
t:s= *_i32(a,uint32(f))
I= *_i32(a,uint32(f)+4)
J= *_i32(a,uint32(f)+8)
Fn38023(m,f)
a=m.M
K= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=K-(I+J+19)
if s!=0{f=s
goto t
}
goto b
goto b
}
func Fn31135(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,L,c,N,q,h,r,j,s,d,O,t,i,P,u,v int32
var k,l,w,n,x,y,z,A,B,C,D,E,F,e,f,G int32
var b,o,H,I,J,K,Q,g int32
p=0
L=m.G0
c=L-16
m.G0=c
*_i32(a,uint32(c)+12)=p
N= *_i32(a,uint32(l2)+76)
if N!=0{g=p
goto a
}
q=8
h=l0+1
if uint32(l1)<uint32(h){g=q
goto a
}
r=int32(*_u8(a,uint32(l0)))
j=r&15
s=int32(uint32(r)>>4)
d=j+s
if uint32(l1)<uint32(h+d<<1){g=q
goto a
}
O= *_i32(a,uint32(l2))
t=0
i=Fn30786(m,O,4,t,d,t,c+12)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
u= *_i32(a,uint32(c)+12)
if u!=0{g=u
goto a
}
*_i32(a,uint32(l2)+76)=i
*_i32(a,uint32(l2)+64)=i+j<<2
v=0
if d==v{g=v
goto a
}
k=d&3
if k!=0{goto d
}
C=d
D=i
E=h
e:if 3<=uint32(d-1){goto f
}
b:Q= *_i32(a,uint32(c)+12)
g=Q
a:m.G0=c+16
return g
c:return 0
d:l=i
w=k
n=h
g:x=int32(*_u16(a,uint32(n)))
y=8
*_i32(a,uint32(l))=base.I32_extend16_s(x<<(uint(y)%32)|int32(uint32(x)>>(uint(y)%32)))
z=n+2
A=l+4
B=w-1
if B!=0{l=A
w=B
n=z
goto g
}
C=j+s-k
D=A
E=z
goto e
f:F=C
e=D
f=E
h:G=int32(*_u16(a,uint32(f)))
b=8
*_i32(a,uint32(e))=base.I32_extend16_s(G<<(uint(b)%32)|int32(uint32(G)>>(uint(b)%32)))
o=4
H=int32(*_u16(a,uint32(f+2)))
*_i32(a,uint32(e+o))=base.I32_extend16_s(H<<(uint(b)%32)|int32(uint32(H)>>(uint(b)%32)))
I=int32(*_u16(a,uint32(f+o)))
*_i32(a,uint32(e+b))=base.I32_extend16_s(I<<(uint(b)%32)|int32(uint32(I)>>(uint(b)%32)))
J=int32(*_u16(a,uint32(f+6)))
*_i32(a,uint32(e+12))=base.I32_extend16_s(J<<(uint(b)%32)|int32(uint32(J)>>(uint(b)%32)))
K=F-o
if K!=0{F=K
e=e+16
f=f+b
goto h
}
goto b
goto b
}
func Fn31234(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,G,l,H,n,ar,f,o,p,g,q,r,I,J,j,K int32
var s,L,t,u,v,N,O,P,Q,e,as,R,S,at,au,T int32
var U,av,aw,ax,h,k,b,V,w,W,x,X,y,i,Y,c int32
var ay,az,aA,Z,aa,ab,z,ac,ad,ae,af,ag,ah,ai,d,A int32
var aj,B,ak,aB,al,am,an,ao,C,D,ap,aC,aD,aE,E,aF int32
var aq int32
F=0
G= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(G)+12)
H=8
n=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(l,H)
if n==F{goto f
}
ar= *_i32(a,uint32(l1))
f=ar+l2
o=F
p=n
g:g=int32(uint32(o+p)>>1)
q=G+g*12
r= *_i32(a,uint32(q)+20)
I=16
J= -16711936
j=8
K=int32(uint32((r^base.I32_rotr(r,I))&J)>>(uint(j)%32))^base.I32_rotr(r,j)
s= *_i32(a,uint32(q)+16)
L=int32(uint32((s^base.I32_rotr(s,I))&J)>>(uint(j)%32))^base.I32_rotr(s,j)
if uint32(L)<=uint32(f){goto h
}
t=g
u=o
i:if uint32(u)<uint32(t){o=u
p=t
goto g
}
e=0
j:if l2!=0{goto k
}
aq=e
l:return aq
f:return 0
m:v= *_i32(a,uint32(q)+24)
N=8
O=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(N)%32))^base.I32_rotr(v,N)
P=f-L
if uint32(O)<=uint32(P^-1){goto n
}
Q=0
o:e=Q
goto j
h:if uint32(f)<=uint32(K){goto m
}
t=p
u=g+1
goto i
n:Q=O+P
goto o
k:as= *_i32(a,uint32(l0))
if uint32(f)<=uint32(K){S=g
goto a
}
R=g+1
if R!=n{S=R
goto a
}
return 0
a: *_i32(a,uint32(l0)+44)=S
*_i32(a,uint32(l0)+36)=f
at=1
*_u8(a,uint32(l0)+32)=uint8(at)
if e!=0{goto p
}
q:T= *_i32(a,uint32(l0)+44)
U= *_i32(a,uint32(l0)+48)
if uint32(U)<=uint32(T){goto b
}
av= *_i32(a,uint32(l0)+36)
aw= *_i32(a,uint32(l0)+16)
ax= *_i32(a,uint32(l0))
h=av+1
k=T
r:b=aw+k*12
V=int32(*_u8(a,uint32(b)+17))
w=V<<16
W=int32(*_u8(a,uint32(b)+16))
x=W<<24
X=int32(*_u8(a,uint32(b)+18))
y=X<<8
i=int32(*_u8(a,uint32(b)+19))
Y=w|x|y|i
if uint32(Y)<uint32(h){goto s
}
c=Y
t:ay=int32(*_u8(a,uint32(b)+21))
az=int32(*_u8(a,uint32(b)+20))
aA=int32(*_u8(a,uint32(b)+22))
Z=ay<<16|az<<24|aA<<8
aa=int32(*_u8(a,uint32(b)+23))
ab=Z|aa
if uint32(ab)<uint32(c){goto u
}
z=int32(*_u8(a,uint32(b)+27))
ac=int32(*_u8(a,uint32(b)+26))
ad=ac<<8
ae=int32(*_u8(a,uint32(b)+25))
af=ae<<16
ag=int32(*_u8(a,uint32(b)+24))
ah=ag<<24
ai=c^ -1
d=0
A=ai+(w+x+y+i)
v:if uint32(A)<uint32(z|(ad|(af|ah))){goto c
}
aj=d+(ah+c+af+ad+z-i-y-w-x)
if aj!=0{goto w
}
if d==ai{goto b
}
B=1
ak=d+B
if uint32(c+ak-B)<uint32(ab){d=ak
A=A-B
goto v
}
D=Z+aa+1
d:ap=k+1
if ap!=U{h=D
k=ap
goto r
}
b:aC=0
*_u8(a,uint32(l0)+32)=uint8(aC)
x:aD=int32(*_u8(a,uint32(l0)+32))
if aD==0{goto y
}
aE= *_i32(a,uint32(l0)+40)
E=aE
e:aF= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1))=aF
aq=E
goto l
z: *_i32(a,uint32(l0)+40)=e
E=e
goto e
p:au= *_i32(a,uint32(as)+16)
if uint32(e)<uint32(au){goto z
}
goto q
s:c=h
goto t
u:D=c
goto d
c:D=d+c
goto d
w:aB= *_i32(a,uint32(ax)+16)
if uint32(aB)<=uint32(aj){goto c
}
*_i32(a,uint32(l0)+44)=k
al=X<<8
am=W<<24
an=V<<16
ao=al|(am|an)|i
if uint32(ao)<uint32(h){goto A
}
C=ao
B: *_i32(a,uint32(l0)+36)=C+d
*_i32(a,uint32(l0)+40)=C+ag<<24+ae<<16+ac<<8+z-i-al-an-am+d
goto x
A:C=h
goto B
y:E=0
goto e
}
func Fn31346(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,c,A,b,B,C,D,p,E,F,q,G,h,H,I,i int32
var e,J,K,L,N,r,s,j,t,u,f,d,v,O,P,Q int32
var R,g,w,S,T,U,V,k,x,y,l,W,X,Y,n,Z int32
var aa,o int32
z=m.G0
c=z-16
m.G0=c
A=int32(*_u16(a,uint32(l2)+8))
b=Fn30775(m,l0,A+1,c+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(c)+12)
if C!=0{o=0
goto c
}
D= *_i32(a,uint32(l2)+12)
p=Fn30803(m,l1,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c)+12)=p
if p!=0{goto b
}
F=int32(*_u16(a,uint32(l2)+8))
q=Fn30819(m,l1,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(c)+12)=q
if q!=0{goto b
}
h=int32(*_u16(a,uint32(l2)+8))
if h==0{goto d
}
i=h&65535
e= *_i32(a,uint32(l1)+32)
if h&1==0{goto e
}
J=int32(*_i8(a,uint32(e)))
K=m.T0[l3].(func(*base.Module,int32)int32)(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto f
}
r=b
g:s=1
j=r
t=e+s
u=i-s
h:if i!=1{goto i
}
l=j
j:W=0
*_u8(a,uint32(l))=uint8(W)
Fn30821(m,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if l==b{goto b
}
o=b
c:m.G0=c+16
return o
a:return 0
b:Fn30730(m,l0,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
n=0
*_u16(a,uint32(l2)+8)=uint16(n)
*_i32(a,uint32(l2)+12)=n
Z= *_i32(a,uint32(l2)+16)
Fn30730(m,l0,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l2)+16)=0
o=n
goto c
d:H=0
*_u8(a,uint32(b))=uint8(H)
Fn30821(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
e:j=b
t=e
u=i
goto h
f:N=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(b))=uint8(N)
r=b+1
goto g
i:f=j
d=t
v=u
k:O=int32(*_i8(a,uint32(d)))
P=m.T0[l3].(func(*base.Module,int32)int32)(m,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto l
}
g=f
m:w=d+1
S=int32(*_i8(a,uint32(w)))
T=m.T0[l3].(func(*base.Module,int32)int32)(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto n
}
k=g
o:x=2
y=v-x
if y!=0{f=k
d=d+x
v=y
goto k
}
l=k
goto j
l:R=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(f))=uint8(R)
g=f+1
goto m
n:V=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(g))=uint8(V)
k=g+1
goto o
}
func Fn31632(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,w,j,ae,af,ag,ah,x,ai,y,aj,ak,k,l,z int32
var al,n,e,A,B,C,D,E,F,G,f,am,H,I,an,g int32
var J,h,ao,o,p,ap,K,L,b,N,aq,ar,O,i,as,P int32
var q,r,Q,R,at,S,c,T,U,au,av,s,t,V,W,X int32
var Y,Z,d,aw,ax,aa int32
var ab,ay,az,ac,ad int64
u= *_i32(a,uint32(l1))
v=1
w=u<<(uint(v)%32)
j=w|v
if 511<j{goto b
}
if 255<u{goto b
}
ae= *_i32(a,uint32(l0))
if 512<ae{goto b
}
af=Fn31636(m,l0,l1,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
return af
b:ah= *_i32(a,uint32(l0)+4)
if ah<=w{goto g
}
h: *_i32(a,uint32(l0))=j
y= *_i32(a,uint32(l1))
if 0<y{goto i
}
j:h= *_i32(a,uint32(l0))
if 0<h{goto k
}
if h!=0{goto d
}
l: *_i32(a,uint32(l0)+8)=0
d:b= *_i32(a,uint32(l1))
N=0
if N<b{goto m
}
e:c= *_i32(a,uint32(l0))
T= *_i32(a,uint32(l1))
if T<c{goto n
}
if c<T{goto o
}
if 0<c{goto p
}
q:d=0
a:if d== -1{goto r
}
aw=Fn31639(m,l0,l1,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
aa=aw
s:return aa
c:return 0
g:x=Fn31607(m,l0,j)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
if x!=0{aa=x
goto s
}
goto h
i:aj= *_i32(a,uint32(l1)+12)
ak= *_i32(a,uint32(l0)+12)
k=y
l=0
t:if k<=0{g=k
goto f
}
z=ak+l<<2
al= *_i32(a,uint32(z))
n=aj
e=z
ab=0
A=0
u:ay=int64(*_u32(a,uint32(e)))
az=int64(*_u32(a,uint32(n)))
ac=ay+(az*base.I64_extend_i32_u(al*l2&268435455)+ab&4294967295)
*_i32(a,uint32(e))=base.I32_wrap_i64(ac)&268435455
ad=int64(uint64(ac)>>28)
B=4
C=e+B
D=A+1
E= *_i32(a,uint32(l1))
if D<E{n=n+B
e=C
ab=ad
A=D
goto u
}
F=base.I32_wrap_i64(ad)
if F==0{g=E
goto f
}
G=F
f=C
v:am= *_i32(a,uint32(f))
H=am+G
*_i32(a,uint32(f))=H&268435455
I=int32(uint32(H)>>28)
if I!=0{G=I
f=f+4
goto v
}
an= *_i32(a,uint32(l1))
g=an
f:J=l+1
if J<g{k=g
l=J
goto t
}
goto j
k:ao= *_i32(a,uint32(l0)+12)
o=ao+h<<2-4
p=h+1
w:ap= *_i32(a,uint32(o))
if ap!=0{goto d
}
*_i32(a,uint32(l0))=p-2
K=1
L=p-K
if K<L{o=o-4
p=L
goto w
}
goto l
m:aq= *_i32(a,uint32(l0))
if aq<=b{goto x
}
ar= *_i32(a,uint32(l0)+12)
O=N
i=ar
y:as= *_i32(a,uint32(i+b<<2))
*_i32(a,uint32(i))=as
P=i+4
q=O+1
r= *_i32(a,uint32(l0))
if q<r-b{O=q
i=P
goto y
}
Q=r-q
if 0<Q{goto z
}
S=r
A: *_i32(a,uint32(l0))=S-b
goto e
x:Fn31624(m,l0)
a=m.M
goto e
z:R=Q<<2
if R!=0{goto B
}
C:at= *_i32(a,uint32(l0))
S=at
goto A
B:base.MemoryFill(m,P,int32(0),R)
goto C
n:d=1
goto a
o:d= -1
goto a
p:U=c<<2-4
au= *_i32(a,uint32(l0)+12)
av= *_i32(a,uint32(l1)+12)
s=U+au
t=av+U
V=c
D:W= *_i32(a,uint32(s))
X= *_i32(a,uint32(t))
if uint32(X)<uint32(W){goto E
}
if uint32(W)<uint32(X){goto F
}
Y=4
Z=V-1
if Z!=0{s=s-Y
t=t-Y
V=Z
goto D
}
goto q
E:d=1
goto a
F:d= -1
goto a
r:return 0
}
func Fn31688(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,D,E,d,F,G,H,I,o,J,p,c,b,f,q,g int32
var h,i,j,r,k,s,l,t,u,v,w,e,x,y,z,A int32
var K,B,n,L,N,O int32
C=m.G0
D=m.G4
if C-D<65536{goto a
}
E=m.G0
d=E-16
m.G0=d
if uint32(l1)<=23{goto b
}
c:m.G0=d+16
return
a:base.Wasm_trap_unreachable()
for{}
b:F=int32(*_u8(a,uint32(l0)+140))
if F&8!=0{goto d
}
e: *_i32(a,uint32(l0+l1<<2)+4)=l2
o=int32(*_u8(a,uint32(l0)+124))
if o==127{goto f
}
n=o
g:L=n+1
*_u8(a,uint32(l0)+124)=uint8(L)
*_u8(a,uint32(l0+l1)+100)=uint8(n)
N=int32(*_u8(a,uint32(l0)+140))
O=N&244
*_u8(a,uint32(l0)+140)=uint8(O)
goto c
d: *_i32(a,uint32(d)+12)=0
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+128)
m.T0[H].(func(*base.Module,int32,int32))(m,l0,d+12)
a=m.M
I=m.ExcPending
if I==0{goto e
}
return
f:J=1
*_u8(a,uint32(l0)+124)=uint8(J)
p=0
h:c=int32(*_i8(a,uint32(l0)+124))
b=0
f=127
q= -1
i:g=l0+b
h=int32(*_i8(a,uint32(g+102)))
i=int32(*_i8(a,uint32(g+101)))
j=int32(*_i8(a,uint32(g+100)))
r=base.B2i32(c<j)&base.B2i32(j<f)
if r!=0{goto j
}
k=f
k:s=base.B2i32(c<i)&base.B2i32(i<k)
if s!=0{goto l
}
l=k
m:t=base.B2i32(c<h)&base.B2i32(h<l)
if t!=0{goto n
}
u=l
o:if r!=0{goto p
}
v=q
q:if s!=0{goto r
}
w=v
s:if t!=0{goto t
}
e=w
u:x=b+3
if x!=24{b=x
f=u
q=e
goto i
}
if e<0{B=c
goto v
}
y=1
z=c+y
*_u8(a,uint32(l0)+124)=uint8(z)
*_u8(a,uint32(e+(l0+100)))=uint8(z)
A=p+y
if A!=24{p=A
goto h
}
K=int32(*_u8(a,uint32(l0)+124))
B=K
v:n=B+1
goto g
j:k=j
goto k
l:l=i
goto m
n:u=h
goto o
p:v=b
goto q
r:w=b+1
goto s
t:e=b+2
goto u
}
func Fn32014(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,q,r,d,i,s,t,u,v,w,x,y,z,A,B,C int32
var D,j,b,E,F,G,H,k,c,e,g,I,J,K,L,N int32
var f,h,l,O,P,n,Q,R,o,S,T,U,V,W,X int32
_,_,_=S,U,W
p=m.G0
q=m.G4
if p-q<65536{goto g
}
r=m.G0
d=r-80
m.G0=d
i=0
s=Fn37990(m,9150669,l1)
a=m.M
if s==i{b=i
goto a
}
t=Fn37990(m,8684195,l1)
a=m.M
if t==0{b=1
goto a
}
u=Fn37990(m,8657108,l1)
a=m.M
if u==0{b=2
goto a
}
v=Fn37990(m,8823092,l1)
a=m.M
if v==0{b=3
goto a
}
w=Fn37990(m,8809189,l1)
a=m.M
if w==0{b=4
goto a
}
x=Fn37990(m,9511338,l1)
a=m.M
if x==0{b=5
goto a
}
y=Fn37990(m,8809182,l1)
a=m.M
if y==0{b=6
goto a
}
z=Fn37990(m,8424645,l1)
a=m.M
if z==0{b=9
goto a
}
A=Fn37990(m,8635401,l1)
a=m.M
if A==0{b=11
goto a
}
B=Fn37990(m,8886271,l1)
a=m.M
if B==0{b=12
goto a
}
C=Fn37990(m,9005997,l1)
a=m.M
if C==0{b=13
goto a
}
D=Fn37990(m,8926136,l1)
a=m.M
if D!=0{goto h
}
j=15
i:b=j
a:if b!=16{goto j
}
k:m.G0=d+80
return
g:base.Wasm_trap_unreachable()
for{}
h:j=16
goto i
j: *_i32(a,uint32(d)+76)=0
E= *_i32(a,uint32(l2))
F= *_i32(a,uint32(E)+16)
G=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,l2,d+76,l4)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(d)+72)=G
k=8
c=d+k
e= *_i32(a,uint32(d)+76)
*_u16(a,uint32(c)+4)=uint16(k)
*_i32(a,uint32(c))=26254004
g= *_i32(a,uint32(d+72))
if g==0{goto l
}
if e< -1{goto c
}
if 0&base.B2i32(e== -1)!=0{goto c
}
if e== -1{goto m
}
J=int32(*_u16(a,uint32(g+e<<1)))
if J!=0{goto c
}
f=e
h=8
d:if f<=1023{goto n
}
*_i32(a,uint32(c)+8)=f
l=h| -32
o: *_i32(a,uint32(c)+16)=g
*_u16(a,uint32(c)+4)=uint16(l)
*_i32(a,uint32(c)+12)=f+1
e:O= *_i32(a,uint32(d)+72)
*_i32(a,uint32(d)+4)=O
P= *_i32(a,uint32(l0)+4)
n=P+b<<6
Q=int32(*_u16(a,uint32(n)+60))
if 31<uint32(Q){goto f
}
R=int32(*_u16(a,uint32(c)+4))
if uint32(R)<32{goto f
}
o=n+56
S=Fn35527(m,o,c)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
U=Fn35554(m,o)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
f:W=Fn35521(m,c)
a=m.M
X=m.ExcPending
if X==0{goto k
}
b:return
l:I=2
*_u16(a,uint32(c)+4)=uint16(I)
goto e
m:if e!= -1{f=e
h=8
goto d
}
L=Fn35766(m,g)
a=m.M
N=int32(*_u16(a,uint32(c)+4))
f=L
h=N
goto d
c:K=1
*_u16(a,uint32(c)+4)=uint16(K)
*_i64(a,uint32(c)+12)=0
goto e
n:l=h&31|f<<5
goto o
}
func Fn32211(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,r,s,t,u,v,w,x,g,b,y,z,A,B,h,i int32
var d,C,D,E,F,G,H,I,J,c,j,K int32
var e,f,k,L,l,N,n,O,P,o,Q,p int64
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
m.G0=s-32
t= *_i32(a,uint32(l2))
if 0<t{goto a
}
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u)+236)
w=m.T0[v].(func(*base.Module,int32)int32)(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
g=l1-w
e=base.I64_extend_i32_s(g)
f=e*30+10646
k=10631
if 0<=f{goto d
}
l=1
N=base.I64_div_s(f+l,k)
n=N-l
e:b=base.I32_wrap_i64(n)
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+228)
O=m.T0[z].(func(*base.Module,int32,int32,int32)int64)(m,l0,b,l2)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(l2))
if 0<B{goto a
}
h=11
i=base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_div(base.F64_convert_i64_s(base.I64_extend_i32_s(g-29)-O),float64(29.5))))
if h<=i{goto f
}
d=i
g:C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+232)
P=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int64)(m,l0,b,d,l2)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F= *_i32(a,uint32(l2))
if 0<F{goto a
}
o=e-P
if uint64(o-2147483647)<=18446744069414584319{goto h
}
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+232)
Q=m.T0[H].(func(*base.Module,int32,int32,int32,int32)int64)(m,l0,b,0,l2)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(l2))
if 0<J{goto a
}
p=e-Q
if uint64(p-2147483647)<=18446744069414584319{goto i
}
c=1
*_u8(a,uint32(l0)+100)=uint8(c)
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0)+8)=b
*_u8(a,uint32(l0)+119)=uint8(c)
*_i32(a,uint32(l0)+80)=b
j=257
*_u16(a,uint32(l0)+101)=uint16(j)
*_i32(a,uint32(l0)+12)=d
*_u8(a,uint32(l0)+123)=uint8(c)
*_i32(a,uint32(l0)+96)=d
*_u16(a,uint32(l0)+105)=uint16(j)
*_i32(a,uint32(l0)+24)=base.I32_wrap_i64(o)+c
*_i32(a,uint32(l0)+28)=base.I32_wrap_i64(p)+c
a:K=m.G0
m.G0=K+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
d:L=base.I64_div_s(f,k)
n=L
goto e
f:d=h
goto g
h: *_i32(a,uint32(l2))=1
goto a
i: *_i32(a,uint32(l2))=1
goto a
}
func Fn33314(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,l,L,y,N,O,P,Q,R,n,S,z,T,U int32
var V,W,X,A,Y,B,Z,C,o,aa,p,D,ab,E,ac,d int32
var F,ad,ae,af,ag,ah,e,f,q,ai,b,r,aj,ak,al,j int32
var s,am,an,ao,t,ap,aq,G,ar,g,h,u,as,c,v,at int32
var au,av,k,w,aw,ax,ay,x,az,aA,H,aB,i,aC int32
I=m.G0
J=m.G4
if I-J<65536{goto k
}
K=m.G0
m.G0=K-32
l=1
if l0==l1{i=l
goto b
}
L= *_i32(a,uint32(l0))
y=4
N= *_i32(a,uint32(L-y))
O= *_i32(a,uint32(N)+4)
P= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(P-y))
R= *_i32(a,uint32(Q)+4)
if O!=R{goto a
}
n=0
S= *_i32(a,uint32(l0))
z=4
T= *_i32(a,uint32(S-z))
U= *_i32(a,uint32(T)+4)
V= *_i32(a,uint32(l1))
W= *_i32(a,uint32(V-z))
X= *_i32(a,uint32(W)+4)
if U!=X{d=n
goto c
}
A=int32(*_u16(a,uint32(l0)+8))
if A&1!=0{goto l
}
B=int32(*_u16(a,uint32(l1)+8))
if B&1!=0{d=n
goto c
}
Z= *_i32(a,uint32(l0)+12)
C=base.I32_extend16_s(A)
if C<0{goto m
}
o=C>>5
n:aa= *_i32(a,uint32(l1)+12)
p=base.I32_extend16_s(B)
if p<0{goto o
}
D=p>>5
p:if o!=D{d=n
goto c
}
ab= *_i32(a,uint32(l1)+20)
if p&2!=0{goto q
}
E=ab
r:ac=Fn35533(m,l0+4,E,o)
a=m.M
d=base.B2i32(ac!=0)
c:if d&1==0{goto a
}
F= *_i32(a,uint32(l0)+68)
ad= *_i32(a,uint32(l1)+68)
ae= *_i32(a,uint32(F))
af= *_i32(a,uint32(ae)+20)
ag=m.T0[af].(func(*base.Module,int32,int32)int32)(m,F,ad)
a=m.M
ah=m.ExcPending
if ah!=0{goto d
}
if ag!=0{goto a
}
e= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(l1)+72)
if e|f==0{goto e
}
if e==0{goto a
}
if f==0{goto a
}
q= *_i32(a,uint32(e)+4)
ai= *_i32(a,uint32(f)+4)
if q!=ai{goto a
}
if q<=0{goto e
}
b=0
s:r=0
if b<r{j=r
goto f
}
aj= *_i32(a,uint32(e)+4)
if aj<=b{j=r
goto f
}
ak= *_i32(a,uint32(e)+12)
al= *_i32(a,uint32(ak+b<<2))
j=al
f:s=0
if b<s{t=s
goto g
}
am= *_i32(a,uint32(f)+4)
if am<=b{t=s
goto g
}
an= *_i32(a,uint32(f)+12)
ao= *_i32(a,uint32(an+b<<2))
t=ao
g:ap= *_i32(a,uint32(j))
aq= *_i32(a,uint32(ap)+20)
G=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,j,t)
a=m.M
ar=m.ExcPending
if ar!=0{goto d
}
if G==0{goto t
}
u:if G!=0{goto a
}
e:g= *_i32(a,uint32(l0)+76)
h= *_i32(a,uint32(l1)+76)
if g|h==0{i=l
goto b
}
if g==0{goto a
}
if h==0{goto a
}
u= *_i32(a,uint32(g)+4)
as= *_i32(a,uint32(h)+4)
if u!=as{goto a
}
if u<=0{i=l
goto b
}
c=0
v:v=0
if c<v{k=v
goto h
}
at= *_i32(a,uint32(g)+4)
if at<=c{k=v
goto h
}
au= *_i32(a,uint32(g)+12)
av= *_i32(a,uint32(au+c<<2))
k=av
h:w=0
if c<w{x=w
goto i
}
aw= *_i32(a,uint32(h)+4)
if aw<=c{x=w
goto i
}
ax= *_i32(a,uint32(h)+12)
ay= *_i32(a,uint32(ax+c<<2))
x=ay
i:az= *_i32(a,uint32(k))
aA= *_i32(a,uint32(az)+20)
H=m.T0[aA].(func(*base.Module,int32,int32)int32)(m,k,x)
a=m.M
aB=m.ExcPending
if aB!=0{goto d
}
if H==0{goto w
}
j:if H==0{i=1
goto b
}
a:i=0
b:aC=m.G0
m.G0=aC+32
return i
k:base.Wasm_trap_unreachable()
for{}
l:Y=int32(*_u16(a,uint32(l1)+8))
d=Y
goto c
m:o=Z
goto n
o:D=aa
goto p
q:E=l1+10
goto r
d:return 0
t:if b!=q-1{b=b+1
goto s
}
goto u
w:if c!=u-1{c=c+1
goto v
}
goto j
goto j
}
func Fn33378(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,k,l,n,A,B,C,D,o,E,p,d,j,e,q,F int32
var r,G,f,H,I,J,b,g,K,c,h,s,L,N,t,u int32
var v,O,w,P,i,Q,R,S,x,T,U,V,y,W int32
z= *_i32(a,uint32(l2))
if 0<z{goto d
}
k= -1
if l1!=k{goto e
}
o= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(E)+20)
if o==p{goto f
}
d=o
j=p
e=k
q=l0+8
g:F= *_i32(a,uint32(d)+8)
if F<2{goto h
}
r=Fn34278(m,824)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if r==0{goto i
}
f=Fn33144(m,r,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn34825(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(q))=f
J= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+8)=J+1
b=f
j:g= *_i32(a,uint32(l0)+4)
if l1== -1{goto k
}
c=l1
l:h=0
if c<h{i=h
goto b
}
s= *_i32(a,uint32(g)+60)
if c<s{goto m
}
if c&2147483640!=4096{i=h
goto b
}
N= *_i32(a,uint32(g)+64)
t=1
u=N+s<<(uint(t)%32)+c<<(uint(t)%32)+ -8192
n:v=int32(*_u16(a,uint32(u)))
if v==0{i=h
goto b
}
O= *_i32(a,uint32(g)+68)
w=1
P=int32(*_u16(a,uint32(O+v<<(uint(w)%32))+2))
i=P<<16-w
b:Q= *_i32(a,uint32(j)+16)
R= *_i32(a,uint32(l2))
if R<=0{goto o
}
c:T= *_i32(a,uint32(l2))
if 0<T{goto d
}
*_i32(a,uint32(b)+20)=i
U= *_i32(a,uint32(l0)+4)
V=Fn33162(m,U,b,b+56)
a=m.M
*_i32(a,uint32(b)+52)=V
y= *_i32(a,uint32(l0)+56)
if l1== -1{goto p
}
*_i32(a,uint32(l0)+56)=y|256
d:return l0
i: *_i32(a,uint32(l2))=7
return l0
f:W= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=W& -257
return l0
e:if l1&-4!=4096{goto q
}
l=l1-4096
n= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(n)+16)
if l!=int32(uint32(A)>>4)&7{goto r
}
D= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=D|256
return l0
q: *_i32(a,uint32(l2))=1
return l0
r:B= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(B)+20)
d=n
j=C
e=l
q=l0+8
goto g
h:b=d
goto j
a:return 0
k:K= *_i32(a,uint32(j)+16)
c=int32(uint32(K)>>4)&7|4096
goto l
m:L= *_i32(a,uint32(g)+64)
u=L+c<<1
goto n
s: *_i32(a,uint32(b)+16)=x|e<<4
goto c
o:S= *_i32(a,uint32(b)+16)
x=S& -113
if uint32(e)<4{goto s
}
if e!= -1{*_i32(a,uint32(l2))=1
goto c
}
*_i32(a,uint32(b)+16)=x|Q&112
goto c
p: *_i32(a,uint32(l0)+56)=y& -257
return l0
}
func Fn33437(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var d,s,b,t,u,v,w,x,y,z,A,g,h,i,j,B int32
var C,D,E,F,G,k,l,H,I,J,K,n,L,o,p,N int32
var O,P,Q,c int32
var q,e,f,R,r float64
d=0
s=m.G0
b=s-32
m.G0=b
t=int32(*_u8(a,uint32(l0)+100))
if t==d{c=d
goto a
}
*_i32(a,uint32(b)+28)=0
Fn35368(m,28248324)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v=int32(*_u8(a,uint32(l0)+116))
if v!=0{goto f
}
Fn33436(m,l0,b+28)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *_i32(a,uint32(b)+28)
z= *(*int32)(unsafe.Add(a,_consts[139]))
Fn37808(m,z)
a=m.M
if 0<y{c=d
goto a
}
g:A= *_i32(a,uint32(l0)+124)
q= *_f64(a,uint32(A)+8)
if base.F64_lt(l1,q)!=0{c=d
goto a
}
if base.B2i32(l2==0)&base.F64_eq(l1,q)!=0{c=d
goto a
}
g=l0+132
h=l0+128
i= *_i32(a,uint32(l0)+128)
j= *_i32(a,uint32(l0)+132)
B= *_i32(a,uint32(j)+68)
C= *_i32(a,uint32(j)+72)
D= *_i32(a,uint32(i))
E= *_i32(a,uint32(D)+40)
F=m.T0[E].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,i,l1,B,C,l2,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
k= *_i32(a,uint32(l0)+132)
l= *_i32(a,uint32(l0)+128)
H= *_i32(a,uint32(l)+68)
I= *_i32(a,uint32(l)+72)
J= *_i32(a,uint32(k))
K= *_i32(a,uint32(J)+40)
n=m.T0[K].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,k,l1,H,I,l2,b+8)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if F!=0{goto h
}
if n!=0{goto i
}
c=0
a:m.G0=b+32
return c
b:return 0
f:w= *(*int32)(unsafe.Add(a,_consts[139]))
Fn37808(m,w)
a=m.M
goto g
c:N= *_i32(a,uint32(o))
Fn33788(m,l3,N)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(p))
Fn33789(m,l3,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
c=1
goto a
d: *_f64(a,uint32(l3)+8)=r
o=h
p=g
goto c
i:R= *_f64(a,uint32(b)+8)
r=R
goto d
j:if base.F64_lt(e,f)!=0{r=f
goto d
}
c=0
goto a
h:e= *_f64(a,uint32(b)+16)
if n!=0{goto k
}
e: *_f64(a,uint32(l3)+8)=e
o=g
p=h
goto c
k:f= *_f64(a,uint32(b)+8)
if base.F64_gt(e,f)==0{goto j
}
goto e
goto e
}
func Fn33504(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,b,c,w,x,k,y,z,A,d,B,C,D,E int32
var F,G,H,I,J,K,e,L,N,O,f,g,l,n,P,o int32
var Q,h,p,q,i,R,S,T,r,U,j,V,W,s int32
t=m.G0
u=m.G4
if t-u<65536{goto c
}
v=m.G0
b=v-16
m.G0=b
c= *_i32(a,uint32(l0)+348)
if c!=0{goto d
}
e:k=0
*_i32(a,uint32(l0)+348)=k
y= *_i32(a,uint32(l1))
z= *_i32(a,uint32(y)+104)
m.T0[z].(func(*base.Module,int32,int32))(m,l1,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=Fn15043(m,l1,25862280,25838992,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if d!=0{goto f
}
g:F= *_i32(a,uint32(l1))
G= *_i32(a,uint32(F)+92)
m.T0[G].(func(*base.Module,int32,int32))(m,l1,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l1))
J= *_i32(a,uint32(I)+120)
m.T0[J].(func(*base.Module,int32,int32))(m,l1,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e= *_i32(a,uint32(l0)+80)
if e!=0{goto h
}
i: *_i32(a,uint32(l0)+80)=l1
f= *_i32(a,uint32(l0)+344)
if f!=0{goto j
}
*_i32(a,uint32(b)+12)=0
q=l1
k:i=Fn15043(m,q,25862280,25838992,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if i==0{goto b
}
S= *_i32(a,uint32(i))
T= *_i32(a,uint32(S)+156)
r=m.T0[T].(func(*base.Module,int32)int32)(m,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if r==0{goto b
}
j=Fn34278(m,16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if j==0{goto l
}
Fn33478(m,j,l0+284,r,b+12)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
s=j
m: *_i32(a,uint32(l0)+348)=s
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn33477(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn33742(m,c)
a=m.M
x=m.ExcPending
if x==0{goto e
}
a:return
f:C= *_i32(a,uint32(d))
D= *_i32(a,uint32(C)+264)
m.T0[D].(func(*base.Module,int32,int32))(m,d,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto g
h:L= *_i32(a,uint32(e))
N= *_i32(a,uint32(L)+4)
m.T0[N].(func(*base.Module,int32))(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto i
j:g=0
n:l=g+f
n= *_i32(a,uint32(l))
if n!=0{goto o
}
p:o=g+4
if o!=152{g=o
goto n
}
Fn34280(m,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
h=0
*_i32(a,uint32(l0)+344)=h
p= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(b)+12)=h
if p==h{goto b
}
q=p
goto k
o:Fn34825(m,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l))=0
goto p
l:s=0
goto m
}
func Fn33604(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,b,o,p,q,c,r,s,t,d,u,v,w,e int32
var x,y,z,f,A,B,C,g,D,E,F,h,G,H,I,i int32
var J,K,L,j,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
_,_,_,_,_,_,_,_,_,_,_=Q,S,U,W,Y,aa,ac,ae,ag,ai,ak
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
*_i32(a,uint32(l0))=25885452
b= *_i32(a,uint32(l0)+116)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+120)
if c!=0{goto f
}
g:d= *_i32(a,uint32(l0)+836)
if d!=0{goto h
}
i:e= *_i32(a,uint32(l0)+808)
if e!=0{goto j
}
k:f= *_i32(a,uint32(l0)+812)
if f!=0{goto l
}
m:g= *_i32(a,uint32(l0)+816)
if g!=0{goto n
}
o:h= *_i32(a,uint32(l0)+820)
if h!=0{goto p
}
q:i= *_i32(a,uint32(l0)+824)
if i!=0{goto r
}
s:j= *_i32(a,uint32(l0)+828)
if j!=0{goto t
}
b:Q=Fn35521(m,l0+744)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn35521(m,l0+680)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn35521(m,l0+612)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn35521(m,l0+508)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn35521(m,l0+444)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn35521(m,l0+380)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn35521(m,l0+316)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn35521(m,l0+252)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn35521(m,l0+188)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn35521(m,l0+124)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn34397(m,l0+76)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn32061(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=m.G0
m.G0=ao+32
return am
c:base.Wasm_trap_unreachable()
for{}
d:o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o)+4)
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q==0{goto e
}
a:return 0
f:r= *_i32(a,uint32(c))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto g
h:u= *_i32(a,uint32(d))
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32))(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto i
j:x= *_i32(a,uint32(e))
y= *_i32(a,uint32(x)+4)
m.T0[y].(func(*base.Module,int32))(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto k
l:A= *_i32(a,uint32(f))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto m
n:D= *_i32(a,uint32(g))
E= *_i32(a,uint32(D)+4)
m.T0[E].(func(*base.Module,int32))(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto o
p:G= *_i32(a,uint32(h))
H= *_i32(a,uint32(G)+4)
m.T0[H].(func(*base.Module,int32))(m,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto q
r:J= *_i32(a,uint32(i))
K= *_i32(a,uint32(J)+4)
m.T0[K].(func(*base.Module,int32))(m,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto s
t:N= *_i32(a,uint32(j))
O= *_i32(a,uint32(N)+4)
m.T0[O].(func(*base.Module,int32))(m,j)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
goto b
}
func Fn33945(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,n,y,d,e,i,c,o,z,p,q,A,r,j int32
var B,s,t,u,v,k,l,w,C,x,b int32
f= *_i32(a,uint32(l0)+380)
g= *_i32(a,uint32(l0)+384)
if f==g{b= -1
goto a
}
h= *_i32(a,uint32(l0)+376)
n=h+f
if 0<=g{goto b
}
y=int32(*_u8(a,uint32(n)))
if y!=0{goto b
}
*_i32(a,uint32(l0)+384)=f
return-1
a:return b
b:d=f+1
*_i32(a,uint32(l0)+380)=d
e=int32(*_i8(a,uint32(n)))
i=e&255
if 0<=e{goto c
}
c=65533
if d==g{b=c
goto a
}
if 4294967264<=uint32(e){goto d
}
if uint32(e)<4294967234{b=c
goto a
}
l=d
w=i&31
e:C=int32(*_u8(a,uint32(l+h)))
x=(C^ -128)&255
if 63<uint32(x){b=c
goto a
}
*_i32(a,uint32(l0)+380)=l+1
b=w<<6|x
goto a
c:return i
d:if uint32(e)<=4294967279{goto f
}
if 4294967284<uint32(e){b=c
goto a
}
q=int32(*_u8(a,uint32(d+h)))
A=int32(*_i8(a,uint32(int32(uint32(q)>>4))+uint32(_consts[141])))
r=i-240
if int32(uint32(A)>>(uint(r)%32))&1==0{b=c
goto a
}
j=f+2
*_i32(a,uint32(l0)+380)=j
if j==g{b=c
goto a
}
B=int32(*_u8(a,uint32(j+h)))
s=B^ -128
if 63<uint32(s&255){b=c
goto a
}
t=s
u=j
v=q&63|r<<6
g:k=u+1
*_i32(a,uint32(l0)+380)=k
if k==g{b=c
goto a
}
l=k
w=t&255|v<<6
goto e
f:o=i&15
z=int32(*_u8(a,uint32(o)+uint32(_consts[140])))
p=int32(*_u8(a,uint32(d+h)))
if int32(uint32(z)>>(uint(int32(uint32(p)>>5))%32))&1==0{b=c
goto a
}
t=p&63
u=d
v=o
goto g
}
func Fn33947(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,f,c,d,l,t,e,g,n,o,u,h,v,w,i,x int32
var j,y,k,p,b,q,r int32
if l1<=0{goto b
}
s= *_i32(a,uint32(l0)+380)
f= *_i32(a,uint32(l0)+376)
c= *_i32(a,uint32(l0)+384)
d=s
l=l1+1
d:if c<=d{goto e
}
f:e=d+1
*_i32(a,uint32(l0)+380)=e
g=int32(*_u8(a,uint32(d+f)))
if uint32((g+11)&255)<205{b=e
goto a
}
if e==c{b=e
goto a
}
n=int32(*_u8(a,uint32(e+f)))
o=base.I32_extend8_s(n)
if g&240==224{goto g
}
if uint32(g)<=223{goto h
}
w=int32(*_u8(a,uint32(int32(uint32(n)>>4))+uint32(_consts[141])))
if int32(uint32(w)>>(uint(g&7)%32))&1==0{b=e
goto a
}
i=d+2
*_i32(a,uint32(l0)+380)=i
if i==c{b=c
goto a
}
x=int32(*_i8(a,uint32(i+f)))
if-65<x{b=i
goto a
}
j=d+3
*_i32(a,uint32(l0)+380)=j
if j==c{b=c
goto a
}
y=int32(*_i8(a,uint32(j+f)))
if-65<y{b=j
goto a
}
k=4
c:p=k+d
*_i32(a,uint32(l0)+380)=p
b=p
a:q=1
r=l-q
if q<r{d=b
l=r
goto d
}
b:return
e:if 0<=c{goto b
}
t=int32(*_u8(a,uint32(d+f)))
if t==0{goto b
}
goto f
g:u=int32(*_u8(a,uint32(g&15)+uint32(_consts[140])))
if int32(uint32(u)>>(uint(int32(uint32(o&224)>>5))%32))&1==0{b=e
goto a
}
h=d+2
*_i32(a,uint32(l0)+380)=h
if h==c{b=c
goto a
}
v=int32(*_i8(a,uint32(h+f)))
if-64<=v{b=h
goto a
}
k=3
goto c
h:if-64<=o{b=e
goto a
}
k=2
goto c
}
func Fn34041(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,b,e,o,p,q,d,f,r,g,s,t,h,u int32
var v,w,x,y,z,i,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,j,T,U,V,W,c int32
_,_,_,_=x,L,R,V
k=m.G0
l=m.G4
if k-l<65536{goto f
}
n=m.G0
b=n-16
m.G0=b
e=int32(*_u16(a,uint32(l1)+4))
if e&1!=0{goto g
}
q= *_i32(a,uint32(l1)+8)
d=base.I32_extend16_s(e)
if d<0{goto h
}
f=d>>5
i:if f==0{goto c
}
r=d&30
*_u16(a,uint32(l1)+4)=uint16(r)
c:g= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(g))
t= *_i32(a,uint32(s)+16)
h=m.T0[t].(func(*base.Module,int32)int32)(m,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(h))
w= *_i32(a,uint32(v)+12)
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,h,l1,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+12)
switch z{case 0:goto j
case 1:goto k
default:}
d:K=123
*_u16(a,uint32(b)+10)=uint16(K)
L=Fn35502(m,l1,b+10,0,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+12)
Fn35833(m,l1,O,10,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=44
*_u16(a,uint32(b)+12)=uint16(Q)
R=Fn35502(m,l1,b+12,0,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
if j!=2147483647{goto l
}
e:U=125
*_u16(a,uint32(b)+14)=uint16(U)
V=Fn35502(m,l1,b+14,0,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=l1
b:m.G0=b+16
return c
f:base.Wasm_trap_unreachable()
for{}
g:o=int32(*_u8(a,uint32(l1)+4))
if o&1!=0{goto m
}
n:goto c
m:p=2
*_u16(a,uint32(l1)+4)=uint16(p)
goto n
h:f=q
goto i
a:return 0
k:G= *_i32(a,uint32(l0)+16)
if G!=2147483647{goto d
}
H=43
*_u16(a,uint32(b)+8)=uint16(H)
I=Fn35502(m,l1,b+8,0,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=I
goto b
j:i= *_i32(a,uint32(l0)+16)
if i!=2147483647{goto o
}
D=42
*_u16(a,uint32(b)+6)=uint16(D)
E=Fn35502(m,l1,b+6,0,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=E
goto b
o:if i!=1{goto d
}
A=63
*_u16(a,uint32(b)+4)=uint16(A)
B=Fn35502(m,l1,b+4,0,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=B
goto b
l:Fn35833(m,l1,j,10,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto e
goto e
}
func Fn34184(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,J,K,c,q,L,N,O,j,r,P,Q,R,S,T,d int32
var U,V,s,t,g,W,k,l,X,n,u,e,v,w,x,f int32
var h,Y,y,Z,aa,z,A,ab,B,C,ac,ad,ae,af,ag,ah int32
var ai,aj,o,b,ak,p,al,i,D,E,F,am,G,H,an,ao int32
var ap,aq,ar,as,at,au int32
_,_,_,_,_,_=Z,ac,ai,an,ap,at
I=m.G0
J=m.G4
if I-J<65536{goto d
}
K=m.G0
c=K-80
m.G0=c
if l2!=0{goto e
}
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae)+52)
ag=m.T0[af].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn35527(m,l1,ag)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
f: *_i32(a,uint32(c)+12)=25894452
o=0
b=c+16
ak=8
*_u16(a,uint32(b)+4)=uint16(ak)
*_i32(a,uint32(b))=26254004
p= *_i32(a,uint32(c+12))
if p==o{goto g
}
i=Fn35766(m,p)
a=m.M
D=int32(*_u16(a,uint32(b)+4))
if i<=1023{goto h
}
*_i32(a,uint32(b)+8)=i
E=D| -32
i: *_i32(a,uint32(b)+16)=p
*_u16(a,uint32(b)+4)=uint16(E)
*_i32(a,uint32(b)+12)=i+1
j:F=0
am= *_i32(a,uint32(b)+8)
G=int32(*_i16(a,uint32(b)+4))
if G<F{goto k
}
H=G>>5
l:an=Fn35558(m,l1,o,o,b,F,H)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn35521(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=ar
as=59
*_u16(a,uint32(c)+16)=uint16(as)
at=Fn35502(m,l1,c+16,0,1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
m.G0=c+80
return l1
d:base.Wasm_trap_unreachable()
for{}
e:q=int32(*_u16(a,uint32(l1)+4))
if q&1!=0{goto m
}
O= *_i32(a,uint32(l1)+8)
j=base.I32_extend16_s(q)
if j<0{goto n
}
r=j>>5
o:if r==0{goto c
}
P=j&30
*_u16(a,uint32(l1)+4)=uint16(P)
c:Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+52)
S=m.T0[R].(func(*base.Module,int32)int32)(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d=Fn35514(m,c+16,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(d)+8)
s=int32(*_i16(a,uint32(d)+4))
if s<0{goto p
}
t=s>>5
q:if 0<t{goto r
}
s:ac=Fn35521(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto f
m:L=int32(*_u8(a,uint32(l1)+4))
if L&1!=0{goto t
}
u:goto c
t:N=2
*_u16(a,uint32(l1)+4)=uint16(N)
goto u
n:r=O
goto o
a:return 0
p:t=V
goto q
r:g=0
v:W= *_i32(a,uint32(d)+8)
k=int32(*_i16(a,uint32(d)+4))
if k<0{goto w
}
l=k>>5
x:if uint32(l)<=uint32(g){f=65535
goto b
}
X= *_i32(a,uint32(d)+16)
if k&2!=0{goto y
}
n=X
z:u=n+g<<1
e=int32(*_u16(a,uint32(u)))
if e&63488!=55296{f=e
goto b
}
if e&1024==0{goto A
}
if g<=0{f=e
goto b
}
x=int32(*_u16(a,uint32(u-2)))
if x&64512!=55296{f=e
goto b
}
f=e+x<<10-56613888
b:h=f
B:if 95<=uint32(h-32){goto C
}
y=0
D:if y==0{goto E
}
F:if uint32(h)<65536{goto G
}
z=2
H:A=z+g
ab= *_i32(a,uint32(d)+8)
B=int32(*_i16(a,uint32(d)+4))
if B<0{goto I
}
C=B>>5
J:if A<C{g=A
goto v
}
goto s
w:l=W
goto x
y:n=d+6
goto z
A:v=g+1
if v==l{f=e
goto b
}
w=int32(*_u16(a,uint32(n+v<<1)))
if w&64512!=56320{f=e
goto b
}
h=e<<10+w-56613888
goto B
C:Fn35836(m,l1,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
y=1
goto D
E:Z=Fn35532(m,l1,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto F
G:z=1
goto H
I:C=ab
goto J
g:al=2
*_u16(a,uint32(b)+4)=uint16(al)
goto j
h:E=D&31|i<<5
goto i
k:H=am
goto l
}
func Fn34623(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var k,b,c,l,n,o,p,q,r,s,t,f,u,v,g,w int32
var x,d,y,z,A,B,h,C,D,E,F,G,H,I,J,K int32
var i,e,L,N,O,P,j,Q,R,S int32
var T int64
k=m.G0
b=k-16
m.G0=b
c=l3-l2
if 0<=c{goto d
}
e:n=Fn35902(m,l4,c,l6)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
f:if 0<=c{goto g
}
h:q=Fn35902(m,l5,c,l6)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto b
}
i:s= *_i32(a,uint32(l6))
if 0<s{goto b
}
Fn35793(m,l1,base.I64_extend_i32_s(l2))
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=0
*_i32(a,uint32(b)+8)=f
u= *_i32(a,uint32(l6))
if f<u{goto b
}
j:T=Fn35792(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=base.I32_wrap_i64(T)
if l3<=g{goto b
}
w=Fn35789(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_u16(a,uint32(b)+8)=uint16(w)
d= *_i32(a,uint32(l4)+4)
if-1<=d{goto k
}
l:z=Fn35902(m,l4,d+1,l6)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto m
}
B= *_i32(a,uint32(l4)+4)
h=B
n:C= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(C+h<<2))=g
D= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=D+1
m:E=0
*_u8(a,uint32(b)+15)=uint8(E)
F= *_i32(a,uint32(l0)+4)
G=Fn35251(m,F,b+8,b+15)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(b)+15))
if I==0{goto o
}
i=G
p:e= *_i32(a,uint32(l5)+4)
if-1<=e{goto q
}
c:N=Fn35902(m,l5,e+1,l6)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto r
}
P= *_i32(a,uint32(l5)+4)
j=P
s:Q= *_i32(a,uint32(l5)+16)
*_i32(a,uint32(Q+j<<2))=i
R= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=R+1
r:S= *_i32(a,uint32(l6))
if S<=0{goto j
}
b:m.G0=b+16
return
d:l= *_i32(a,uint32(l4)+8)
if c<=l{goto f
}
goto e
a:return
g:p= *_i32(a,uint32(l5)+8)
if c<=p{goto i
}
goto h
k:y= *_i32(a,uint32(l4)+8)
if d<y{h=d
goto n
}
goto l
o:J= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(J)+24)
i=K
goto p
q:L= *_i32(a,uint32(l5)+8)
if e<L{j=e
goto s
}
goto c
goto c
}
func Fn34700(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,e,i,j,k,l,n,o,p,q,b,r,s,t int32
var c,u,v,w,d,x,y,z,A,B,C int32
_=A
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
e= *_i32(a,uint32(l0)+16)
if e!=0{goto d
}
e: *_i32(a,uint32(l0)+16)=0
l= *_i32(a,uint32(l0))
switch l{case 0,2:goto f
default:}
n= *_i32(a,uint32(l0)+8)
Fn34701(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
p= *_i32(a,uint32(l0)+12)
Fn34701(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
f:b= *_i32(a,uint32(l0)+108)
if b!=0{goto g
}
h:c= *_i32(a,uint32(l0)+112)
if c!=0{goto i
}
j:d= *_i32(a,uint32(l0)+116)
if d!=0{goto k
}
b:A=Fn35521(m,l0+24)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=m.G0
m.G0=C+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:i=Fn35414(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn33742(m,i)
a=m.M
k=m.ExcPending
if k==0{goto e
}
a:return 0
g:r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+4)
m.T0[s].(func(*base.Module,int32))(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto h
i:u= *_i32(a,uint32(c))
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32))(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto j
k:x= *_i32(a,uint32(d))
y= *_i32(a,uint32(x)+4)
m.T0[y].(func(*base.Module,int32))(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn34701(m*base.Module,l0 int32){a:=m.M
var h,b,e,i,j,d,k,l,n,o,p,q,f,r,g,c int32
if l0==0{goto b
}
h= *_i32(a,uint32(l0)+4)
if l0==h{goto b
}
b=l0
f:e= *_i32(a,uint32(b)+8)
if e==0{goto g
}
h:j= *_i32(a,uint32(b))
switch j{case 0,2:goto d
default:}
if e!=0{goto i
}
f= *_i32(a,uint32(b)+12)
if f==0{goto j
}
r= *_i32(a,uint32(f)+4)
if r!=0{c=f
goto a
}
g=f
k: *_i32(a,uint32(g)+4)=b
c=g
a:if c==h{goto b
}
if c!=0{b=c
goto f
}
b:return
d:d= *_i32(a,uint32(b)+4)
if d==0{goto c
}
k= *_i32(a,uint32(d)+8)
if b==k{goto l
}
l= *_i32(a,uint32(d)+12)
if l!=b{goto c
}
*_i32(a,uint32(d)+12)=0
c:n=Fn34700(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
Fn33742(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
c=d
goto a
g:i= *_i32(a,uint32(b)+12)
if i==0{goto d
}
goto h
l: *_i32(a,uint32(d)+8)=0
goto c
e:return
i:q= *_i32(a,uint32(e)+4)
if q==0{g=e
goto k
}
c=e
goto a
j:c=b
goto a
}
func Fn35057(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var p,q,r,s,f,c,t,g,h,i,j,u,v,w,x,k int32
var l,d,e,n,y,b,z,A,B,C,o,D int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l0)+24)
f=l0+s+l7<<2
c= *_i32(a,uint32(f))
t= *_i32(a,uint32(l0)+20)
g=l0+t+l7<<1
h=int32(*_u16(a,uint32(g)))
if l2==0{goto e
}
if c&536870912!=0{goto b
}
f:if uint32(int32(uint32(c)>>24)&31)<uint32(l3){goto b
}
i= *_i32(a,uint32(l1))
if uint32(l4)<65536{goto g
}
j=2
h:if j==l6{goto i
}
w= *_i32(a,uint32(l1)+12)
m.T0[w].(func(*base.Module,int32,int32,int32))(m,i,l5,l6)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
b:if h!=0{goto j
}
k:D=m.G0
m.G0=D+32
return
d:base.Wasm_trap_unreachable()
for{}
e:if c&-1610612736== -2147483648{goto f
}
goto b
g:j=1
goto h
i:u= *_i32(a,uint32(l1)+4)
m.T0[u].(func(*base.Module,int32,int32))(m,i,l4)
a=m.M
v=m.ExcPending
if v==0{goto b
}
c:return
j:k=1
l=l6+k
d=f+4
e=g+2
n=h
l:y=int32(*_u16(a,uint32(e)))
*_u16(a,uint32(l5+l6<<(uint(k)%32)))=uint16(y)
b= *_i32(a,uint32(d))
if b==0{goto a
}
if uint32(b)<=16777215{goto m
}
if l2==0{goto n
}
if b&536870912!=0{goto a
}
o:if uint32(int32(uint32(b)>>24)&31)<uint32(l3){goto a
}
A= *_i32(a,uint32(l1))
B= *_i32(a,uint32(l1)+12)
m.T0[B].(func(*base.Module,int32,int32,int32))(m,A,l5,l)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
a:o=n-1
if o!=0{d=d+4
e=e+2
n=o
goto l
}
goto k
m:Fn35057(m,l0,l1,l2,l3,l4,l5,l,b)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
goto a
n:if b&-1610612736== -2147483648{goto o
}
goto a
goto a
}
func Fn35504(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,c,f,z,j,g,k,A,l,n,o,p,B,C,D,h int32
var d,E,q,r,s,F,G,b,t,H,u,v,w,I,J,K int32
var L,N,e,O,P,Q,R int32
var i,x int64
_,_,_=B,O,Q
y=m.G0
c=y-80
m.G0=c
f= *_i32(a,uint32(l2)+4)
if 0<=f{goto d
}
e:A=1
*_u16(a,uint32(l0)+4)=uint16(A)
*_i64(a,uint32(l0)+12)=0
*_i32(a,uint32(l0))=26254004
f:m.G0=c+80
return
g:l=2147483647
n= *_i32(a,uint32(c)+76)
if n!=l{goto h
}
p=l
i:B=Fn35505(m,c+12,p,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l1)+8)
h=int32(*_i16(a,uint32(l1)+4))
if h<0{goto j
}
d=h>>5
k:if d!=0{goto l
}
b=c+12
m:t=int32(*_u16(a,uint32(b)+4))
if t&17!=0{e=b
goto b
}
i= *_i64(a,uint32(l2))
x=int64(uint64(i)>>32)
if x==0{e=b
goto b
}
if i<0{goto n
}
L=Fn35502(m,b,base.I32_wrap_i64(i),0,base.I32_wrap_i64(x))
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=L
b:O=Fn35514(m,l0,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn35521(m,c+12)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto f
d:z= *_i32(a,uint32(l1)+8)
j=int32(*_i16(a,uint32(l1)+4))
if j<0{goto o
}
g=j>>5
p:k=g+f
*_i32(a,uint32(c+76))=k
if base.B2i32(f<0)^base.B2i32(k<g)==0{goto g
}
goto e
o:g=z
goto p
h:o=n+1
*_i32(a,uint32(c)+76)=o
p=o
goto i
a:return
j:d=D
goto k
l:E= *_i32(a,uint32(l1)+16)
if h&2!=0{goto q
}
q=E
r:r=0
if r<d{goto s
}
s=r
t:F=Fn35502(m,c+12,q,d&(d>>31),s)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b=F
goto m
q:q=l1+6
goto r
s:s=d
goto t
n:if t&4==0{goto c
}
H= *_i32(a,uint32(b)+16)
u=H-4
v= *_i32(a,uint32(u))
w=1
*_i32(a,uint32(u))=v-w
if v!=w{goto c
}
I= *_i32(a,uint32(b)+16)
Fn34280(m,I-4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:K=1
*_u16(a,uint32(b)+4)=uint16(K)
*_i64(a,uint32(b)+12)=0
e=b
goto b
}
func Fn35703(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,o,g,f,h,p,q,i,r,s,t,j,u,k,l,n int32
var c,d,e int32
b=0
o= *_i32(a,uint32(l2))
if b<o{c=b
d=b
e=b
goto a
}
g= *_i32(a,uint32(l1)+12)
f=g&268435455
switch int32(uint32(g)>>28)-8{case 0:goto b
case 1:goto c
default:}
*_i32(a,uint32(l2))=17
k=0
l=k
n=k
d:c=0
d=l
e=n
a: *_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0))=d
return
c:s= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(s)+8)
j=t+f<<1
u=int32(*_u16(a,uint32(j)))
l=j+2
n=u
goto d
b:if f!=0{p= *_i32(a,uint32(l1)+4)
q= *_i32(a,uint32(p)+4)
i=q+f<<2
r= *_i32(a,uint32(i))
c=i+4
d=0
e=r
goto a
}
h=0
c=h
d=h
e=b
goto a
}
func Fn35714(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,v,b,w,d,e,x,f,H,I,y,g,z,h,i int32
var A,J,j,k,l,c,n,K,L,B,C,o,p,q,r,D int32
var s,E,N,F,O,P,G int32
t=0
u= *_i32(a,uint32(l0))
if u!=0{goto b
}
A= *_i32(a,uint32(l0)+16)
if A<=0{goto c
}
J= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l2)+4)
k=A
l=t
d:c=int32(uint32(k+l)>>1)
n= *_i32(a,uint32(J+c<<2))
if 0<=n{goto e
}
L= *_i32(a,uint32(j)+12)
B=L+n&2147483647
f:C=Fn37990(m,l1,B)
a=m.M
if C<0{goto g
}
if C==0{q=c
r=j
goto a
}
o=k
p=c+1
h:if p<o{k=o
l=p
goto d
}
return 0
a:D= *_i32(a,uint32(l0)+8)
if D!=0{goto i
}
O= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(O+q<<2))
G=P
j: *_i32(a,uint32(l2)+12)=G
return 1
b:v= *_i32(a,uint32(l0)+16)
if v<=0{goto k
}
b= *_i32(a,uint32(l2)+4)
w= *_i32(a,uint32(b)+20)
d=v
e=t
l:x=d+e
f=int32(*_u16(a,uint32(u+x&-2)))
if f<w{goto m
}
I= *_i32(a,uint32(b)+12)
y=I+f+(0-w)
n:g=int32(uint32(x)>>1)
z=Fn37990(m,l1,y)
a=m.M
if z<0{goto o
}
if z==0{q=g
r=b
goto a
}
h=d
i=g+1
p:if i<h{d=h
e=i
goto l
}
return 0
k:return 0
m:H= *_i32(a,uint32(b)+4)
y=H+f
goto n
o:h=g
i=e
goto p
c:return 0
e:K= *_i32(a,uint32(j)+4)
B=K+n
goto f
g:o=c
p=l
goto h
i:s=int32(*_u16(a,uint32(D+q<<1)))
E= *_i32(a,uint32(r)+32)
if E<=s{goto q
}
F=s
r:G=F|1610612736
goto j
q:N= *_i32(a,uint32(r)+28)
F=N+(s-E)
goto r
}
func Fn35867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,w,d,x,q,y,i,z,e,r,s,f,j,t,k,A int32
var g,l,B,n,C,u,b,c,v,D,o,E,F,G,H,h int32
_,_=B,E
p=0
w=m.G0
d=w-16
m.G0=d
x= *_i32(a,uint32(l6))
if p<x{h=p
goto a
}
q=int32(*_u16(a,uint32(l1)+4))
if q&17!=0{i=0
goto d
}
if q&2!=0{i=l1+6
goto d
}
y= *_i32(a,uint32(l1)+16)
i=y
d:if 5<=l3{goto e
}
f:D=65533
*_u16(a,uint32(d)+14)=uint16(D)
o=0
E=Fn35518(m,l1,l2+l3,o,d+14,o,1)
a=m.M
F=m.ExcPending
if F!=0{goto g
}
G=int32(*_u8(a,uint32(l1)+4))
if G&1!=0{goto h
}
h=l3+1
a:m.G0=d+16
return h
i:if l3<64{goto b
}
if l4==0{goto b
}
if c&255==0{goto b
}
H= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=H|2
b:h=l3
goto a
e:z= *_i32(a,uint32(l0)+8)
e=1
r=i+l2<<(uint(e)%32)
s=e
f=r+8
j=e
j:t=0
k=int32(*_u16(a,uint32(f)))
if 127<uint32(k){b=t
c=t
goto c
}
if k==46{goto k
}
g=0
l=int32(*_i8(a,uint32(k)+uint32(_consts[142])))
B=base.B2i32(g<=l)
if g<=l{goto l
}
n=g
m:if g<=l{b=n
c=j
goto c
}
if z&2==0{b=n
c=j
goto c
}
n:C=65533
*_u16(a,uint32(f))=uint16(C)
u=0
b=u
c=u
c:v=f+2
if uint32(v)<uint32(r+l3<<(uint(e)%32)){s=b
f=v
j=c
goto j
}
if b&255==0{goto i
}
goto f
k:A= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=A|512
goto n
l:n=s
goto m
g:return 0
h: *_i32(a,uint32(l6))=7
h=o
goto a
}
func Fn35953(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,C,d,l,g,b,h,n,D,E,e,F,i,o,G,H int32
var f,j,p,q,r,I,J,K,L,s,t,u,N,O,P,k int32
var Q,v,w,x,y,z,A,R,B int32
c=0
C=m.G0
d=C-16
m.G0=d
l= *_i32(a,uint32(l0))
if l!=0{goto b
}
A=c
c: *_i32(a,uint32(l3))=A
B=c
d:m.G0=d+16
return B
e:B= -1
goto d
f:Fn37790(m,9260736,9126149,2001,8652327)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:g=c
b=l
h=c
g:n= *_i32(a,uint32(b))
if n!=0{goto h
}
i:E= *_i32(a,uint32(b))
e=E+g
F=61
*_u8(a,uint32(l1+e))=uint8(F)
i=e+1
o= *_i32(a,uint32(b)+16)
if o&2!=0{goto j
}
N=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+8,l1+i,l2|o,d+12)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto e
}
P= *_i32(a,uint32(d)+12)
k=P+i
k:Q= *_i32(a,uint32(l0+h<<2)+4)
if Q!=0{goto l
}
v=44
m: *_u8(a,uint32(k+l1))=uint8(v)
w=1
x=k+w
y=h+w
z= *_i32(a,uint32(l0+y<<2))
if z!=0{g=x
b=z
h=y
goto g
}
A=x
goto c
h:D= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,l1+g,D,n)
goto i
j:G=35
*_u8(a,uint32(l1+i))=uint8(G)
H= *_i32(a,uint32(b)+8)
if H!=0{goto n
}
u=0
o:k=e+2+u
goto k
n:f=e+(l1+3)
j=0
p:p= *_i32(a,uint32(b)+12)
if p==0{goto f
}
q=1
r=p+j
I=int32(*_u8(a,uint32(r)))
J=int32(*_u8(a,uint32(int32(uint32(I)>>4))+uint32(_consts[143])))
*_u8(a,uint32(f-q))=uint8(J)
K=int32(*_u8(a,uint32(r)))
L=int32(*_u8(a,uint32(K&15)+uint32(_consts[143])))
*_u8(a,uint32(f))=uint8(L)
s=j+q
t= *_i32(a,uint32(b)+8)
if uint32(s)<uint32(t){f=f+2
j=s
goto p
}
u=t<<1
goto o
a:return 0
l:v=43
goto m
}
func Fn36149(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,e,t,f,k,l,y,g,z,A,B,C,D,E,F,G int32
var H,I,J,K,L,u,v,w,r,n,x,h,o,p,N,i int32
var O,P,Q,R,S,T,U,s,q,b,c,d int32
j=0
e= -400
switch l4-8{case 0:goto f
default:d=e
case 8:goto g
}
c:return d
b: *_i32(a,uint32(l0))=b
*_i32(a,uint32(l3))=c
d=0
goto c
f:x= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(x){d=e
goto c
}
h=x
o=j
p=j
h:N= *_i32(a,uint32(l2)+20)
i=m.T0[N].(func(*base.Module,int32,int32)int32)(m,h,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l2))
Q=m.T0[P].(func(*base.Module,int32)int32)(m,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if 127<uint32(i){goto d
}
S= *_i32(a,uint32(l2)+48)
T=m.T0[S].(func(*base.Module,int32,int32)int32)(m,i,4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto d
}
if 55<uint32(i){goto d
}
if uint32(int32(uint32(47-i)>>3))<uint32(p){goto i
}
s=p<<3+i-48
q=h+Q
if uint32(l1)<=uint32(q){b=q
c=s
goto b
}
if uint32(o)<10{h=q
o=o+1
p=s
goto h
}
b=q
c=s
goto b
g:t= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(t){d=e
goto c
}
f=t
k=j
l=j
j:y= *_i32(a,uint32(l2)+20)
g=m.T0[y].(func(*base.Module,int32,int32)int32)(m,f,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l2))
B=m.T0[A].(func(*base.Module,int32)int32)(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 127<uint32(g){goto e
}
D= *_i32(a,uint32(l2)+48)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,g,11)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto e
}
G= *_i32(a,uint32(l2)+48)
H=m.T0[G].(func(*base.Module,int32,int32)int32)(m,g,4)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto k
}
J= *_i32(a,uint32(l2)+48)
K=m.T0[J].(func(*base.Module,int32,int32)int32)(m,g,10)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto l
}
u= -87
m:v=u
n:w=v+g
if uint32(int32(uint32(w^-1)>>4))<uint32(l){goto o
}
r=w+l<<4
n=f+B
if uint32(l1)<=uint32(n){b=n
c=r
goto b
}
if uint32(k)<7{f=n
k=k+1
l=r
goto j
}
b=n
c=r
goto b
p:if k!=0{b=f
c=l
goto b
}
d=e
goto c
e:goto p
a:return 0
k:v= -48
goto n
l:u= -55
goto m
o:return-200
q:if o==0{d=e
goto c
}
b=h
c=p
goto b
d:goto q
i:return-200
}
func Fn36655(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,v,e,h,w,x,b,y,i,j,z,A,B,k,C int32
var D,E,F,G,l,f,H,I,d,J,K,L,N,n,O,P int32
var Q,R,o,p,S,T,U,q,V,W,X,Y,Z,aa,ab,ac int32
var g,ad,ae,r,af,ag,s,ah,c int32
t=l1
u=Fn36637(m,l0,1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u==0{c=0
goto c
}
e= *_i32(a,uint32(l0)+328)
if e==0{goto d
}
x= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l0)+328)=x
b=e
e: *_i64(a,uint32(b)+4)=0
y=67
i= *_i32(a,uint32(l0)+820)
j=i+5
z=Fn36699(m,j,l0)
a=m.M
if z!=0{goto f
}
A= *_i32(a,uint32(l0)+812)
B= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(A+B))=uint8(y)
*_i32(a,uint32(l0)+828)=j
*_i32(a,uint32(l0)+824)=i+1
k=0
g:if k<0{goto a
}
C= *_i32(a,uint32(l0)+828)
D=Fn36699(m,C+1,l0)
a=m.M
if D!=0{goto h
}
E= *_i32(a,uint32(l0)+812)
F= *_i32(a,uint32(l0)+828)
*_u8(a,uint32(E+F))=uint8(t)
G= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=G+1
l=0
i:if l<0{goto a
}
if l2!=0{goto j
}
f=9844351
k:H= *_i32(a,uint32(l0)+828)
I=Fn37997(m,f)
a=m.M
d=I+1
J=Fn36699(m,H+d,l0)
a=m.M
if J!=0{goto l
}
if d!=0{goto m
}
n:N= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=N+d
n=0
o:if n<0{goto a
}
O=Fn36709(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O<0{goto a
}
Q= *_i32(a,uint32(l0)+276)
if Q==0{goto p
}
q: *_i32(a,uint32(b))=5
X= *_i32(a,uint32(l0)+276)
if X==1{goto r
}
s:Z=Fn36714(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z<0{goto a
}
t:ab= *_i32(a,uint32(l0)+320)
if ab==0{goto u
}
ac= *_i32(a,uint32(l0)+324)
*_i32(a,uint32(ac)+8)=b
v: *_i32(a,uint32(l0)+324)=b
g=1
ad= *_i32(a,uint32(l0)+276)
switch ad{case 0,1:goto w
case 2:goto x
default:c=g
}
c:return c
b:return 0
d:h=Fn38022(m,12)
a=m.M
if h!=0{b=h
goto e
}
Fn36713(m,l0,8402340,0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
return 0
a:s= *_i32(a,uint32(b)+4)
if s!=0{goto y
}
z:ah= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(b)+8)=ah
*_i32(a,uint32(l0)+328)=b
c=0
goto c
f:k= -1
goto g
h:l= -1
goto i
j:f=l2
goto k
l:n= -1
goto o
m:K= *_i32(a,uint32(l0)+812)
L= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,K+L,f,d)
goto n
p:R=83
o= *_i32(a,uint32(l0)+820)
p=o+5
S=Fn36699(m,p,l0)
a=m.M
if S!=0{goto A
}
T= *_i32(a,uint32(l0)+812)
U= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(T+U))=uint8(R)
*_i32(a,uint32(l0)+828)=p
*_i32(a,uint32(l0)+824)=o+1
q=0
B:if q<0{goto a
}
V=Fn36709(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V<0{goto a
}
goto q
A:q= -1
goto B
r:Y= *_i32(a,uint32(l0)+820)
if Y<65536{goto t
}
goto s
u: *_i32(a,uint32(l0)+320)=b
goto v
x:af= *_i32(a,uint32(l0)+260)
switch af{case 0,7:goto C
default:c=g
goto c
}
w:ae= *_i32(a,uint32(l0)+260)
if ae!=0{c=g
goto c
}
r=1
*_i32(a,uint32(l0)+260)=r
return r
C:Fn36643(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
return 1
y:Fn38023(m,s)
a=m.M
*_i32(a,uint32(b)+4)=0
goto z
}
func Fn36692(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int64{a:=m.M
var d,b,z,A,B,i,C,g,D,E,j,F,G int32
var f,k,h,l,n,o,p,q,r,c,s,t,u,v,w,x int64
var y,e int64
d=m.G0
b=d+ -64
m.G0=b
f= -1
z=Fn36688(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<0{e=f
goto b
}
B= *_i32(a,uint32(l0)+768)
i= *_i32(a,uint32(B)+24)
if i==0{goto c
}
*_i32(a,uint32(b)+24)=l1
k=4294967300
*_i64(a,uint32(b)+16)=k
*_i32(a,uint32(b)+48)=l3
*_i64(a,uint32(b)+40)=k
h=8
*_i64(a,uint32(b)+28)=h
l=56
n=65280
o=40
p=16711680
q=24
r=4278190080
*_i64(a,uint32(b)+56)=l2<<(uint(l)%64)|l2&n<<(uint(o)%64)|(l2&p<<(uint(q)%64)|l2&r<<(uint(h)%64))|(int64(uint64(l2)>>(uint(h)%64))&r|int64(uint64(l2)>>(uint(q)%64))&p|(int64(uint64(l2)>>(uint(o)%64))&n|int64(uint64(l2)>>(uint(l)%64))))
*_i32(a,uint32(b)+36)=d+ -8
g=Fn36662(m,l0,i,d+-56,8,d+-60,0,d+-48,3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if g==0{goto d
}
E= *_i32(a,uint32(g)+28)
j=E
e:F= *_i32(a,uint32(b)+4)
Fn36628(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if j!=1{e=f
goto b
}
if F!=8{e=f
goto b
}
c= *_i64(a,uint32(b)+8)
s=56
t=65280
u=40
v=16711680
w=24
x=4278190080
y=8
e=c<<(uint(s)%64)|c&t<<(uint(u)%64)|(c&v<<(uint(w)%64)|c&x<<(uint(y)%64))|(int64(uint64(c)>>(uint(y)%64))&x|int64(uint64(c)>>(uint(w)%64))&v|(int64(uint64(c)>>(uint(u)%64))&t|int64(uint64(c)>>(uint(s)%64))))
b:m.G0=b- -64
return e
a:return 0
c: *_i32(a,uint32(b))=9393054
Fn36713(m,l0,8615297,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=f
goto b
d:j=7
goto e
}
func Fn36864(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var z,f,b,d,l,n,h,c,A,o,p,B,C,i,q,r int32
var D,E,F,s,t,j,u,e,G,v,w,H,I,k,x,y int32
var J,K,L,N,g int32
if l1!=1{goto e
}
e= *_i32(a,uint32(l2))
G=int32(*_u8(a,uint32(l0)))
v= *_i32(a,uint32(l2)+8)
if v==0{g=e
goto c
}
if uint32(e)<uint32(v){g=e
goto c
}
w= *_i32(a,uint32(l2)+12)
if w==0{goto f
}
I=int32(*_u8(a,uint32(l2)+20))
if I!=0{goto a
}
k= *_i32(a,uint32(l2)+4)
if e==k{goto a
}
x=e-k
y=Fn37951(m,k,1,x,w)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
K= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=y+K
if x==y{goto a
}
L=1
*_u8(a,uint32(l2)+20)=uint8(L)
a:N= *_i32(a,uint32(l2)+4)
g=N
c: *_i32(a,uint32(l2))=g+1
*_u8(a,uint32(g))=uint8(G)
return
e:if 0<l1{goto g
}
h:return
g:z= *_i32(a,uint32(l2))
f=l0
b=l1
d=z
i:l= *_i32(a,uint32(l2)+8)
if l!=0{goto j
}
h=b
k:if uint32(h)<uint32(b){goto l
}
c=b
m:if c!=0{goto n
}
o:A= *_i32(a,uint32(l2))
o=A+c
*_i32(a,uint32(l2))=o
t=f+c
j=b-c
u=o
p:if 0<j{f=t
b=j
d=u
goto i
}
goto h
q:p= *_i32(a,uint32(l2)+12)
if p==0{goto r
}
C=int32(*_u8(a,uint32(l2)+20))
if C!=0{goto b
}
i= *_i32(a,uint32(l2)+4)
if d==i{goto b
}
q=d-i
r=Fn37951(m,i,1,q,p)
a=m.M
D=m.ExcPending
if D!=0{goto d
}
E= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=r+E
if r==q{goto b
}
F=1
*_u8(a,uint32(l2)+20)=uint8(F)
b:s= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2))=s
t=f
j=b
u=s
goto p
j:n=l-d
if n<=0{goto q
}
h=n
goto k
l:c=h
goto m
n:base.MemoryCopy(m,d,f,c)
goto o
r:B= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=B+b
return
d:return
f:H= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=H+1
return
}
func Fn36872(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{var j,k,a,e,l,n,f,g,o,p,q,c,r,s,d,t int32
var u,h,b,v,i,w int32
j=0
k=m.G0
a=(k-192)& -32
m.G0=a
Fn36873(m,l8,l7,a- -64)
if 64<=uint32(l6){e=j
for{l= -64
Fn36874(m,l5+e,a-l)
n=e-l
if uint32(e+128)<=uint32(l6){e=n
continue
}
break
break
}
f=n
}else{f=j
}
if uint32(f|32)<=uint32(l6){g=f
for{o= -64
Fn36875(m,l5+g,a-o)
p=g+32
if uint32(g-o)<=uint32(l6){g=p
continue
}
break
break
}
q=p
}else{q=f
}
c=l6&31
if c!=0{r=32-c
if r!=0{base.MemoryFill(m,a+32|c,int32(0),r)
}else{}
if c!=0{base.MemoryCopy(m,a+32,l5+q,c)
}else{}
Fn36875(m,a+32,a- -64)
}else{}
s=0
if 32<=uint32(l4){d=s
for{t= -64
Fn36876(m,l0+d,l3+d,a-t)
u=d+32
if uint32(d-t)<=uint32(l4){d=u
continue
}
break
break
}
h=u
}else{h=s
}
b=l4&31
if b==0{}else{v=32-b
if v!=0{base.MemoryFill(m,a+32|b,int32(0),v)
}else{}
i=0
w=base.B2i32(b==i)
if w==i{base.MemoryCopy(m,a+32,l3+h,b)
}else{}
Fn36876(m,a,a+32,a- -64)
if b==i{}else{base.MemoryCopy(m,l0+h,a,b)
}
}
Fn36877(m,l1,l2,base.I64_extend_i32_u(l6),base.I64_extend_i32_u(l4),a- -64)
m.G0=k
return 0
}
func Fn37346(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,f,q,r,g,s,b,t,h,u,v,w,c,i,j,k int32
var x,l,n,y,d,z,A,B,e,C,o,D,E,F int32
if l1!=1{goto d
}
f= *_i32(a,uint32(l0)+16)
if f!=0{goto e
}
f:Fn16139(m,l0,11)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
return
c:return
d:Fn16139(m,l0,12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
return
a:return
g:g=0
s=m.G0
b=s-48
m.G0=b
if l0==g{goto h
}
h= *_i32(a,uint32(l0)+16)
if h==0{goto i
}
v= *_i32(a,uint32(h))
if v!=8{goto j
}
c= *_i32(a,uint32(l0)+20)
if 0<c{goto k
}
d=0
l:z= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=0
A= *_i32(a,uint32(l0)+12)
Fn16146(m,A,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=z
b:m.G0=b+48
C= *_i32(a,uint32(l0)+12)
o=Fn16244(m,e,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if o==0{goto m
}
Fn16145(m,l0,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
e:q= *_i32(a,uint32(f))
if q==8{goto g
}
goto f
h: *_i32(a,uint32(b))=9007568
Fn16140(m,0,10,9742251,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=g
goto b
i: *_i32(a,uint32(b)+16)=9007568
Fn16140(m,l0,10,9742251,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+8)=10
e=0
goto b
j: *_i32(a,uint32(b)+32)=8922361
Fn16140(m,l0,11,9742251,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
e=0
goto b
k:i=1
j=c-i
*_i32(a,uint32(l0)+20)=j
k= *_i32(a,uint32(l0)+28)
if c!=i{goto n
}
l=0
o: *_i32(a,uint32(l0)+16)=l
n=k+j<<2
y= *_i32(a,uint32(n))
*_i32(a,uint32(n))=0
d=y
goto l
n:x= *_i32(a,uint32(k+c<<2-8))
l=x
goto o
m:Fn16139(m,l0,7)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+8)=7
return
}
func Fn37419(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var h,U,V,W,X,Y,Z,aa,aH,H,I,ab,J,K,L,ac int32
var N,ad,ae,af,ag,e,ah,y,ai,aI,aJ,aK,d,z,aj,O int32
var aL,q,A,f,B,g,ak,r,P,aM,Q,R,C,aN,aO,al int32
var aP,s,l,n,am,an,ao,i,j,o,ap,aq,ar,as,at,au int32
var av,p,aw,ax,c,aQ,k,ay,D,aR,aS,E,aT,az,aA,v int32
var aB,aC,aD,aU,aV,aW,aX,aE,aF,aY,S,aG,b,t,aZ,a0 int32
var T,a1,a2,F,a3,a4,a5,G,w,a6,x int32
var a7,u int64
_=aM
h=l3
U= -1
V=18
a7= *_i64(a,uint32(l0)+48)
if uint64(a7)<=uint64(l1){H=V
goto f
}
W=base.I32_wrap_i64(l1)
X= *_i32(a,uint32(l0)+64)
Y= *_i32(a,uint32(X+W<<4)+4)
if Y!=0{I=Y
goto g
}
Z=X+W<<4
aa= *_i32(a,uint32(Z))
if aa==0{H=V
goto f
}
aH=int32(*_u8(a,uint32(Z)+12))
if aH&1==0{I=aa
goto g
}
H=23
f:Fn37398(m,l0+8,H,0)
a=m.M
I=0
g:if I==0{x=U
goto a
}
ab= *_i32(a,uint32(l0)+24)
if ab&2!=0{goto o
}
if ab&8!=0{goto p
}
if l2!=0{goto h
}
if h==0{goto h
}
L=l0+8
if L!=0{goto q
}
r:return-1
a:return x
o:J=l0+8
if J!=0{goto s
}
t:return-1
s: *_i32(a,uint32(J)+4)=0
*_i32(a,uint32(J))=25
goto t
p:K=l0+8
if K!=0{goto u
}
v:return-1
u: *_i32(a,uint32(K)+4)=0
*_i32(a,uint32(K))=34
goto v
h:ac=0
if h==ac{c=0
goto i
}
N=l0+8
if h!=0{goto w
}
x:d=0
b:if d==0{x=U
goto a
}
z=0
if d==z{goto y
}
aj= *_i32(a,uint32(d)+8)
if aj==0{goto z
}
aw=aj
A:ax=aw
B:if ax!=3{c=d
goto i
}
*_i32(a,uint32(d)+8)=2
c=d
i:aQ= *_i32(a,uint32(l0)+64)
k=aQ+base.I32_wrap_i64(l1)<<4
ay= *_i32(a,uint32(k)+4)
if ay!=0{goto C
}
az=ac
D:aA= *_i32(a,uint32(k))
if aA==0{goto j
}
v= *_i32(a,uint32(aA)+56)
if v==0{goto j
}
aB=0
if c!=0{goto E
}
aC=aB
F:if aC==0{goto G
}
aD=int32(*_u16(a,uint32(v)+4))
aU=int32(*_u16(a,uint32(c)+4))
if aD==aU{goto H
}
aE=aB
I:aF=aE
J:if aF!=0{goto k
}
aY= *_i32(a,uint32(k)+4)
S=aY
K:if S!=0{F=S
goto l
}
aG= *_i32(a,uint32(k))
b=Fn38022(m,104)
a=m.M
if b!=0{goto L
}
M: *_i32(a,uint32(k)+4)=b
if b!=0{F=b
goto l
}
T=l0+8
if T!=0{goto N
}
O:if c!=0{goto P
}
Q:return-1
q: *_i32(a,uint32(L)+4)=0
*_i32(a,uint32(L))=18
goto r
w:switch int32(-1){case 0:goto R
case 1:goto S
case 2:goto T
default:af=1
ag=0
}
U:e=Fn38022(m,20)
a=m.M
if e==0{goto V
}
y=Fn38022(m,h+1)
a=m.M
*_i32(a,uint32(e))=y
if y==0{goto W
}
if h!=0{goto X
}
Y:ai=0
*_i32(a,uint32(e)+16)=ai
*_i64(a,uint32(e)+8)=0
*_u16(a,uint32(e)+4)=uint16(h)
*_u8(a,uint32(h+y))=uint8(ai)
if af!=0{goto Z
}
aI=Fn37525(m,e,ag)
a=m.M
if aI!=5{goto aa
}
aJ= *_i32(a,uint32(e))
Fn38023(m,aJ)
a=m.M
aK= *_i32(a,uint32(e)+12)
Fn38023(m,aK)
a=m.M
Fn38023(m,e)
a=m.M
Fn37398(m,N,18,0)
a=m.M
goto x
m:af=0
ag=ae
goto U
R:ae=2
goto m
T:ad=0
Fn37398(m,N,18,ad)
a=m.M
d=ad
goto b
S:ae=4
goto m
V:ah=0
Fn37398(m,N,14,ah)
a=m.M
d=ah
goto b
W:Fn38023(m,e)
a=m.M
d=0
goto b
X:base.MemoryCopy(m,y,l2,h)
goto Y
Z:d=e
goto b
aa:d=e
goto b
y:ax=1
goto B
z:O=int32(*_u16(a,uint32(d)+4))
if O==0{goto ab
}
aL= *_i32(a,uint32(d))
q=0
A=1
f=z
ac:B=q+aL
g=int32(*_u8(a,uint32(B)))
if 0<=base.I32_extend8_s(g){goto ad
}
r=1
P=0
aM=base.B2i32(g&224==192)
if g&224==192{Q=P
R=r
goto n
}
if g&240==224{goto ae
}
if g&248!=240{goto af
}
Q=P
R=3
n:C=R+q
if uint32(O)<=uint32(C){goto ag
}
aN=int32(*_i8(a,uint32(B)+1))
if-64<=aN{goto ah
}
if g&224==192{goto ai
}
aO=int32(*_i8(a,uint32(B)+2))
if-65<aO{goto aj
}
if Q!=0{goto ak
}
al=0
aP=int32(*_i8(a,uint32(B)+3))
if-64<=aP{i=al
j=f
o=r
goto c
}
s=C
l=al
n=f
d:am=s+1
if uint32(am)<uint32(O){q=am
A=l
f=n
goto ac
}
an=l
ao=n
al:i=an
j=ao
o=0
c:switch z{case 0:goto am
case 1:goto an
case 2,3:goto ao
default:p=4
case 5:goto ap
}
e: *_i32(a,uint32(d)+8)=p
aw=p
goto A
ab:an=1
ao=z
goto al
ad:if 31<uint32(g){s=q
l=A
n=f
goto d
}
if int32(1)<<(uint(g)%32)&9728!=0{goto aq
}
ak=0
ar:if ak!=0{s=q
l=A
n=f
goto d
}
s=q
l=A
n=1
goto d
aq:ak=base.B2i32(uint32(g)<=13)
goto ar
ae:Q=1
R=2
goto n
af:i=P
j=f
o=r
goto c
ag:i=0
j=f
o=r
goto c
ah:i=0
j=f
o=r
goto c
ai:s=C
l=0
n=f
goto d
aj:i=0
j=f
o=r
goto c
ak:s=C
l=0
n=f
goto d
ap:p=5
goto e
am:as=1
if(i^-1|j)&as==0{p=as
goto e
}
at=4
if i&j!=0{goto as
}
au=3
at:if o!=0{goto au
}
av=au
av:p=av
goto e
an:if j!=0{goto aw
}
aq=1
ax:if i!=0{goto ay
}
ar=5
az:p=ar
goto e
ao:if o!=0{goto aA
}
ap=2
aB:p=ap
goto e
aA:ap=5
goto aB
aw:aq=5
goto ax
ay:ar=aq
goto az
as:au=at
goto at
au:av=at
goto av
C:D= *_i32(a,uint32(ay)+56)
if D!=0{goto aC
}
aD:E= *_i32(a,uint32(k)+4)
*_i32(a,uint32(E)+56)=0
aT= *_i32(a,uint32(E))
*_i32(a,uint32(E))=aT& -5
az=E
goto D
aC:aR= *_i32(a,uint32(D))
Fn38023(m,aR)
a=m.M
aS= *_i32(a,uint32(D)+12)
Fn38023(m,aS)
a=m.M
Fn38023(m,D)
a=m.M
goto aD
k:if c!=0{goto aE
}
aF:G=0
w= *_i32(a,uint32(k)+4)
if w==G{x=G
goto a
}
a6= *_i32(a,uint32(w))
if a6!=0{x=G
goto a
}
if w!=0{goto aG
}
aH: *_i32(a,uint32(k)+4)=0
x=G
goto a
j:if c==0{goto k
}
S=az
goto K
E:aC=v
goto F
G:aF=base.B2i32(v==c)
goto J
H:aV= *_i32(a,uint32(v))
aW= *_i32(a,uint32(c))
aX=Fn37983(m,aV,aW,aD)
a=m.M
aE=base.B2i32(aX==0)
goto I
l: *_i32(a,uint32(F)+56)=c
a3= *_i32(a,uint32(F))
*_i32(a,uint32(F))=a3|4
return 0
L:if aG!=0{goto aI
}
u=0
*_i64(a,uint32(b)+32)=u
*_i64(a,uint32(b)+20)=u
*_i32(a,uint32(b)+16)= -1
t=0
*_u16(a,uint32(b)+12)=uint16(t)
*_i32(a,uint32(b)+8)=656191
aZ=1
*_u16(a,uint32(b)+6)=uint16(aZ)
*_u8(a,uint32(b)+4)=uint8(t)
*_i64(a,uint32(b)+40)=u
*_i64(a,uint32(b)+48)=u
*_i64(a,uint32(b)+56)=u
*_u16(a,uint32(b)+64)=uint16(t)
*_i32(a,uint32(b)+88)=t
*_u16(a,uint32(b)+84)=uint16(t)
*_i32(a,uint32(b)+80)=t
*_i64(a,uint32(b)+72)=u
*_i32(a,uint32(b)+68)= -2118778880
aJ:a0=1
*_u8(a,uint32(b)+5)=uint8(a0)
*_i32(a,uint32(b))=0
goto M
aI:base.MemoryCopy(m,b,aG,int32(104))
goto aJ
N: *_i32(a,uint32(T)+4)=0
*_i32(a,uint32(T))=14
goto O
P:a1= *_i32(a,uint32(c))
Fn38023(m,a1)
a=m.M
a2= *_i32(a,uint32(c)+12)
Fn38023(m,a2)
a=m.M
Fn38023(m,c)
a=m.M
goto Q
aE:a4= *_i32(a,uint32(c))
Fn38023(m,a4)
a=m.M
a5= *_i32(a,uint32(c)+12)
Fn38023(m,a5)
a=m.M
Fn38023(m,c)
a=m.M
goto aF
aG:Fn37382(m,w)
a=m.M
Fn38023(m,w)
a=m.M
goto aH
}
func Fn37677(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,B,h,n,f,o,b,d,c,p,q,e,i,r,s,t int32
var u,v,j,w,x int32
var y,C,k,z,A,g int64
l=0
B=m.G0
h=B-16
if l1==l{goto b
}
f= *_i32(a,uint32(l1))
if f==0{goto c
}
if 8<uint32(f){goto d
}
C= *_i64(a,uint32(l0))
k=C
e:if int64(uint64(k)>>(uint(base.I64_extend_i32_u(f*7))%64))!=0{goto f
}
o= *_i32(a,uint32(l3))
if uint32(o)<uint32(l4){b=l1
d=f
z=k
c=o
goto a
}
return 10
a:p=c+1
if uint32(p)<uint32(l4){goto g
}
q=p
h:e=0
i=d*7
A=z
i:r=e+d
s=int32(*_u8(a,uint32(e+(l2+c))))
g=base.I64_extend_i32_u(s&127)<<(uint(base.I64_extend_i32_u(i))%64)+A
t=base.I32_extend8_s(s)
if 0<=t{goto j
}
if r==8{goto k
}
j=e+1
if uint32(c+j)<uint32(l4){e=j
i=i+7
A=g
goto i
}
*_i32(a,uint32(l3))=q
*_i64(a,uint32(l0))=g
*_i32(a,uint32(b))=j+d
if b==h+12{goto l
}
w=0
m:return w
n:b=h+12
d=l
z=0
c=n
goto a
b: *_i64(a,uint32(l0))=0
n= *_i32(a,uint32(l3))
if uint32(n)<uint32(l4){goto n
}
return 9
c:y=0
*_i64(a,uint32(l0))=y
k=y
goto e
d:return 11
f:return 11
g:q=l4
goto h
k:x=9
*_i32(a,uint32(b))=x
*_i32(a,uint32(l3))=c-d+9
*_i64(a,uint32(l0))=g
return x
j: *_i64(a,uint32(l0))=g
u=1
v=r+u
*_i32(a,uint32(b))=v
*_i32(a,uint32(l3))=e+c+u
if t!=0{goto o
}
if!(uint32(v)<=1){return 9
}
o:return base.B2i32(b!=h+12)
l:w=9
goto m
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
