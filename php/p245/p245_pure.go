//go:build !arm64 && !amd64

package p245
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p244"
"unsafe"
)
func Fn207(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,e,f,c,j,k,b,g,l,n,o,p,q,h int32
var r,s,t int64
d= *_i32(a,uint32(l1)+20)
if d!=0{goto c
}
d:return
c:i= *_i32(a,uint32(l1)+16)
e=0
f=d
c=i
e:j=int32(*_u8(a,uint32(l1)+8))
if j&4!=0{goto f
}
k= *_i32(a,uint32(c)+24)
b=k
g=c+32
g:if b==0{goto a
}
l=int32(*_u8(a,uint32(c)+8))
switch l{case 0,10:goto a
default:}
n= *_i32(a,uint32(b)+16)
switch n-4{case 0:goto h
default:case 4:goto i
case 9:goto j
}
b:p= *_i32(a,uint32(l0))
Fn208(m,p,b,c)
a=m.M
q=m.ExcPending
if q!=0{goto k
}
a:h=f-1
if h!=0{e=b
f=h
c=g
goto e
}
goto d
f:b=e
g=c+16
goto g
j:s= *_i64(a,uint32(b)+20)
t= *_i64(a,uint32(b+25))
if s^7308901816747256180|(t^7309475735945965167)==0{goto a
}
goto b
i:r= *_i64(a,uint32(b)+20)
if r!=7308901816747256180{goto b
}
goto a
h:o= *_i32(a,uint32(b)+20)
if o!=1702125924{goto b
}
goto a
k:return
}
func Fn818(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,b,k,l,n,o,d,p,q,e,f,r,g,h,c int32
var s,t,u,v int32
i=0
j=m.G0
b=j-48
m.G0=b
*_u8(a,uint32(b)+31)=uint8(i)
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+31
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+36
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+12)=b+32
l=Fn11538(m,k,9136237,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o=int32(*_u8(a,uint32(b)+31))
if o!=0{goto c
}
d=8
d:p= *_i32(a,uint32(b)+40)
q= *_i32(a,uint32(b)+44)
e= *(*int32)(unsafe.Add(a,_consts[0]))
if e==0{goto e
}
g=e
f:h=0
c=Fn863(m,h,q,p,d,h,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if c==0{goto g
}
t= *_i32(a,uint32(c)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=t
u=int32(*_u16(a,uint32(c)+80))
v=u|16
*_u16(a,uint32(c)+80)=uint16(v)
b:m.G0=b+48
return
a:return
c:d=9
goto d
e:f=Fn11243(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=f
g=f
goto f
g: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn1041(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,d,w,b,x,y,j,z,A,k,B,C,D,f,l,E int32
var n,o,F,g,G,H,I,c,p,J,K,L,q,N,h,i int32
var r,s,t,e,u int32
v=m.G0
d=v-16
m.G0=d
w= *_i32(a,uint32(l0))
b=Fn1043(m,w,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=y
*_i32(a,uint32(d)+12)=b
j= *_i32(a,uint32(l0))
if j!=0{goto d
}
e:k= *_i32(a,uint32(l0)+4)
if k==0{goto f
}
B= *_i32(a,uint32(b)+16)
if B==l1^1{goto g
}
C= *_i32(a,uint32(l0)+8)
D= *_i32(a,uint32(l0))
f=C+D
l=k
h:E=int32(*_u8(a,uint32(f)))
if E!=0{goto i
}
n=1
o=l-n
if o!=0{f=f+n
l=o
goto h
}
c=b
b:p=1
J= *(*int32)(unsafe.Add(a,_consts[1]))
if c==J{e=p
goto c
}
K= *_i32(a,uint32(c))
L= *_i32(a,uint32(c)+4)
q=K+L
if q==0{e=p
goto c
}
N= *_i32(a,uint32(c)+8)
h=N
i=q-1
j:r=int32(*_u8(a,uint32(h)))
s=base.B2i32(r==0)
if r!=0{e=s
goto c
}
t=1
if i!=0{h=h+t
i=i-t
goto j
}
e=s
c:u= *_i32(a,uint32(d)+12)
if e!=0{goto k
}
l:m.G0=d+16
return u
a:return 0
d:z= *_i32(a,uint32(b)+8)
A= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,z,A,j)
goto e
f:c=b
goto b
g:c=b
goto b
i:F= *(*int32)(unsafe.Add(a,_consts[2]))
g=Fn1039(m,b,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+16)
*_i32(a,uint32(g)+16)=H
Fn1045(m,d+12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(d)+12)=g
c=g
goto b
k: *_i32(a,uint32(u)+16)=0
goto l
}
func Fn1043(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,c,f,d,g,e,o,p,b,h,i,j,k,q int32
var l int64
n=m.G0
c=n-16
m.G0=c
f=l0+27
l=base.I64_extend_i32_u(f)+base.I64_extend_i32_u(l1)
if uint64(l)<4294967296{goto b
}
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=f
k=1
*_i32(a,uint32(c))=k
Fn13872(m,k,9513995,c)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
b:d=base.I32_wrap_i64(l)& -8
g= *(*int32)(unsafe.Add(a,_consts[3]))
if g==0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[4]))
if uint32(256-e)<uint32(d){goto a
}
*(*int32)(unsafe.Add(a,_consts[4]))=e+d
b=e+g
h=2
d: *_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
i=b+20
*_i32(a,uint32(b)+8)=i
j=l0+l1
if j!=0{goto e
}
f:m.G0=c+16
return b
a:o=Fn11462(m,d)
a=m.M
p=m.ExcPending
if p==0{b=o
h=1
goto d
}
c:return 0
e:base.MemoryFill(m,i,int32(0),j)
goto f
}
func Fn1167(m*base.Module,l0 int32,l1 float64,l2 float64,l3 float64,l4 float64)int32{a:=m.M
var d,i,b,j,e,k,c,l,n,o,p,q,r,f,s,g int32
var t,u,h int64
d=0
i=m.G0
b=i-96
m.G0=b
j= *_i32(a,uint32(l0)+60)
if j==d{goto b
}
e=1
k= *_i32(a,uint32(l0)+504)
*_i32(a,uint32(l0)+504)=k+e
c=4
*_i32(a,uint32(b)+88)=c
*_i32(a,uint32(b)+72)=c
*_i32(a,uint32(b)+56)=c
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+24)=776
*_i64(a,uint32(b)+80)=base.I64_trunc_sat_f64_s(l4)
*_i64(a,uint32(b)+64)=base.I64_trunc_sat_f64_s(l3)
*_i64(a,uint32(b)+48)=base.I64_trunc_sat_f64_s(l2)
*_i64(a,uint32(b)+32)=base.I64_trunc_sat_f64_s(l1)
*_i32(a,uint32(b)+16)=l0+504
Fn1191(m,l0,l0+60,b,5,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(b)+8))
if n!=0{goto c
}
f=e
d:Fn13803(m,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=f
e:m.G0=b+96
return g
b:g=d
goto e
a:return 0
c:Fn1136(m,l0,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+8))
if p==4{goto f
}
u=Fn13641(m,b,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn13803(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h=u
g:f=base.B2i32(h!=0)
goto d
f:t= *_i64(a,uint32(b))
h=t
goto g
}
func Fn1177(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,aj,b,ak,q,al,am,an,J,j,c,r,K,L,s,N int32
var t,O,P,u,Q,v,R,w,x,S,y,T,U,d,e,g int32
var i,ao,z,k,l,A,V,B,W,X,C,n,o,D,Y,Z int32
var aa,E,p,F,ab,G,ac,ad,H,f,h,ap,ae,aq,af,ar int32
var as,ag,at,ah,au,av,aw,ai,ax int32
_=av
I=0
aj=m.G0
b=aj-80
m.G0=b
if l0==I{goto d
}
ak= *_i32(a,uint32(l0))
if ak<=0{goto d
}
q=I
h:al=Fn13254(m)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
*_i32(a,uint32(b)+72)=775
*_i32(a,uint32(b)+64)=al
an= *_i32(a,uint32(l0)+4)
J= *_i32(a,uint32(an+q<<2))
if J!=0{goto i
}
j:au= *_i32(a,uint32(l1))
av=Fn13301(m,au,b- -64)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
ai=q+1
ax= *_i32(a,uint32(l0))
if ai<ax{q=ai
goto h
}
d:m.G0=b+80
return
b:return
i:j=J
k:c= *_i32(a,uint32(j))
r=64
if(b^c)&3!=0{goto l
}
if c&3==0{goto m
}
K=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b))=uint8(K)
if K==0{goto n
}
L=1
s=b+L
N=63
t=c+L
if t&3==0{goto o
}
O=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(s))=uint8(O)
if O==0{f=N
h=s
goto a
}
P=2
u=b+P
Q=62
v=c+P
if v&3==0{goto p
}
R=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(u))=uint8(R)
if R==0{f=Q
h=u
goto a
}
w=3
x=b+w
S=61
y=c+w
if y&w==0{goto q
}
T=int32(*_u8(a,uint32(y)))
*_u8(a,uint32(x))=uint8(T)
if T==0{f=S
h=x
goto a
}
U=4
d=60
e=b+U
g=c+U
i=1
c:if i==0{H=e
goto e
}
ao=int32(*_u8(a,uint32(g)))
if ao==0{goto r
}
if uint32(d)<4{n=d
o=e
D=g
goto f
}
z=d
k=e
l=g
s:A= *_i32(a,uint32(l))
V= -2139062144
if(16843008-A|A)&V!=V{Y=z
Z=k
aa=l
goto t
}
*_i32(a,uint32(k))=A
B=4
W=k+B
X=l+B
C=z-B
if 3<uint32(C){z=C
k=W
l=X
goto s
}
n=C
o=W
D=X
f:if n==0{H=o
goto e
}
Y=n
Z=o
aa=D
t:E=Y
p=Z
F=aa
u:ab=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(p))=uint8(ab)
if ab==0{goto v
}
G=1
ac=p+G
ad=E-G
if ad!=0{E=ad
p=ac
F=F+G
goto u
}
H=ac
e:f=0
h=H
a:if f!=0{goto w
}
x:ap=0
*_u8(a,uint32(b)+63)=uint8(ap)
ae=Fn37982(m,b,58,64)
a=m.M
if ae!=0{goto y
}
ag=0
Fn10898(m,ag,2,8702754,ag)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
g:ah= *_i32(a,uint32(j)+4)
if ah!=0{j=ah
goto k
}
goto j
l:n=r
o=b
D=c
goto f
m:d=r
e=b
g=c
i=1
goto c
n:f=r
h=b
goto a
o:d=N
e=s
g=t
i=1
goto c
p:d=Q
e=u
g=v
i=1
goto c
q:d=S
e=x
g=y
i=1
goto c
r:f=d
h=e
goto a
v:f=E
h=p
goto a
w:base.MemoryFill(m,h,int32(0),f)
goto x
y:aq=0
*_u8(a,uint32(ae))=uint8(aq)
af=Fn37997(m,b)
a=m.M
ar= *_i32(a,uint32(j))
Fn11555(m,b- -64,b,af,af+ar+1)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto g
goto g
}
func Fn1180(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,Q,d,y,R,z,S,e,b,T,i,f,U,A,V,j int32
var k,B,C,D,g,E,h,F,W,l,X,n,o,p,G,H int32
var Y,Z,aa,I,ab,q,J,K,L,N,ac,r,O,ad,ae,s int32
var P,af,t,u,v,w,x,ag int32
c=0
Q=m.G0
d=Q-16
m.G0=d
y=1
R= *_i32(a,uint32(l0)+28)
if R!=y{goto h
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[5]))
T=int32(*_u8(a,uint32(l0)+56))
if T==8{goto i
}
s=b
j:P=1
if s==0{goto k
}
af= *_i32(a,uint32(s)+4)
t=3
u=e
v=P
w=af+20
x=0
b:Fn11503(m,t,v,w,x,u)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
d:m.G0=d+16
return
h:z=1
Fn11502(m,z,z)
a=m.M
S=m.ExcPending
if S==0{t=y
u=c
v=c
w=c
x=0
goto b
}
c:return
i:i= *_i32(a,uint32(e))
if b==0{l=i
goto e
}
f= *_i32(a,uint32(i)+16)
if f==b{l=i
goto e
}
U=int32(*_u8(a,uint32(b)+16))
if U&1!=0{goto l
}
D=f
m:g= *_i32(a,uint32(D)+8)
E=base.B2i32(g==b)
if g==b{h=E
goto a
}
if g!=0{D=g
goto m
}
h=E
a:F=h
n:if F==0{goto o
}
W= *_i32(a,uint32(e))
l=W
e:X=int32(*_u8(a,uint32(l-48)))
if X!=1{goto d
}
n=0
o= *(*int32)(unsafe.Add(a,_consts[6]))
if o==n{r=n
goto f
}
p= *_i32(a,uint32(o)+12)
G=int32(*_u8(a,uint32(p)))
if G==1{N=p
goto g
}
H= *_i32(a,uint32(o))
Y=int32(*_u8(a,uint32(H)+24))
if Y&252==204{goto p
}
q=p
J=G
q:switch J-1{case 0:N=q
goto g
case 1:goto r
default:r=n
}
f:O=r
s: *_i32(a,uint32(d))=O
Fn13876(m,0,8812605,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
goto d
o:ae= *(*int32)(unsafe.Add(a,_consts[5]))
s=ae
goto j
l:A= *_i32(a,uint32(f)+312)
if A==0{goto t
}
V= *_i32(a,uint32(f)+328)
j=V
k=A-1
u:B= *_i32(a,uint32(j))
C=base.B2i32(B==b)
if B==b{h=C
goto a
}
if k!=0{j=j+4
k=k-1
goto u
}
h=C
goto a
t:F=0
goto n
g:ac= *_i32(a,uint32(N)+8)
r=ac+20
goto f
r:K= *_i32(a,uint32(q)+8)
if K!=0{goto v
}
L=8749315
w:O=L
goto s
p:Z= *(*int32)(unsafe.Add(a,_consts[7]))
aa= *_i32(a,uint32(H)+16)
I= *_i32(a,uint32(Z+aa<<2))
ab=int32(*_u8(a,uint32(I)))
q=I
J=ab
goto q
v:L=K+20
goto w
k:t=9
u=e
v=P
w=c
x=18
goto b
}
func Fn1380(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,j,b,k,l,n,o,d,p,q,r,s,t,u,h,c int32
var g,i,v,e,w,x,y,z,A,B int32
_=w
f=0
j=m.G0
b=j-32
m.G0=b
*_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=f
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+16
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+12)=b+20
l=Fn11538(m,k,8543617,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+24)
d=Fn15365(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{goto e
}
r= *_i32(a,uint32(b)+20)
if r!=0{goto f
}
g:h= *_i32(a,uint32(l0)+16)
c=h-16
g=0
if c==g{e=g
goto c
}
i= *_i32(a,uint32(c))
if i==0{e=g
goto c
}
v= *_i32(a,uint32(i))
e=v
c:if e==0{goto d
}
w=Fn444(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn446(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto d
}
*_i32(a,uint32(e))=0
d: *_i32(a,uint32(h-12))=0
Fn445(m,c,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn443(m,c,d,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+32
return
a:return
e:Fn1428(m,11,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:s= *_i32(a,uint32(b)+28)
t=Fn15578(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(d)+60)=t
goto g
}
func Fn1384(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,b,k,l,n,c,o,d,p,e,q,f,r,g,s,h int32
var t int32
var i int64
j=m.G0
b=j-32
m.G0=b
*_i64(a,uint32(b)+16)=0
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b)+8)=b+16
l=Fn11538(m,k,8784306,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
c= *_i32(a,uint32(b)+24)
if c==0{goto c
}
if c<0{goto d
}
i= *_i64(a,uint32(b)+16)
if uint64(i-2147483648)<=18446744069414584319{goto e
}
f=l0+16
r= *_i32(a,uint32(b)+28)
g=Fn1382(m,f,l2,r,c,base.I32_wrap_i64(i),0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g!= -1{goto f
}
h=0
g:Fn1385(m,f,l1,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:m.G0=b+32
return
a:return
c:Fn11516(m,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:d=0
Fn10898(m,d,2,8841462,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e:e=0
Fn10898(m,e,2,8561730,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:h=g
goto g
}
func Fn1431(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,r,b,s,t,u,g,c,d,v,i,j,h,k,w,e int32
var l,x,n,y,z,A,o,B,C,p,q,D,E,F,G,H int32
_=G
f=0
r=m.G0
b=r-48
m.G0=b
*_i32(a,uint32(b)+40)=f
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+28)=f
*_i32(a,uint32(b)+24)=f
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+24
*_i32(a,uint32(b+20))=b+36
*_i32(a,uint32(b))=b+32
*_i32(a,uint32(b)+4)=b+44
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+12)=b+40
t=Fn11538(m,s,8689405,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto b
}
g= *_i32(a,uint32(b)+32)
if g==0{goto d
}
c=1
d=Fn15204(m,g,-1,c)
a=m.M
if d==0{e=c
goto c
}
if g==d{e=c
goto c
}
v=int32(*_u8(a,uint32(d)))
if v==58{goto e
}
k=d
f:w=int32(*_u8(a,uint32(k)))
e=base.B2i32(w&255!=0)
c:l=e
g:if l!=0{goto h
}
n=0
y= *_i32(a,uint32(b)+32)
z= *_i32(a,uint32(b)+28)
A= *_i32(a,uint32(b)+40)
if A!=0{goto i
}
o=n
j:B= *_i32(a,uint32(b)+24)
C= *_i32(a,uint32(b)+36)
if C!=0{goto k
}
p=0
l:q=Fn15361(m,n,y,o,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if q==0{goto m
}
F= *(*int32)(unsafe.Add(a,_consts[8]))
G=Fn1769(m,l1,F,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b+48
return
a:return
d:l= -1
goto g
e:i=1
j=d+i
h=Fn15204(m,j,-1,i)
a=m.M
if h==0{e=c
goto c
}
if j==h{e=c
goto c
}
k=h
goto f
h:Fn1428(m,14,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
i:o=z
goto j
k:p=B
goto l
m:Fn1428(m,11,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn1588(m*base.Module,l0 int32){a:=m.M
var g,h,b,o,p,d,e,q,c,i,j,r,k int32
var f,l,n int64
g= *_i32(a,uint32(l0)+20)
if g!=0{goto c
}
d:return
c:h= *_i32(a,uint32(l0)+16)
b=h
e:o=int32(*_u8(a,uint32(b)+8))
if o==0{goto a
}
f= *_i64(a,uint32(b)+16)
if base.I32_wrap_i64(f&1)!=0{goto f
}
l= *_i64(a,uint32(b))
*_i64(a,uint32(b))=l-1
if l<=0{goto a
}
d=base.I32_wrap_i64(f)
g:e= *_i32(a,uint32(d)+48)
q= *_i32(a,uint32(e))
*_i32(a,uint32(d)+48)=q
c= *_i32(a,uint32(e)+16)
if c==0{goto b
}
i= *_i32(a,uint32(c)+28)
if i!=0{goto h
}
*_i32(a,uint32(d)+44)=c
i:j= *_i32(a,uint32(c)+24)
if j==0{goto b
}
*_i32(a,uint32(j)+28)=c
b:Fn15354(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto j
}
n= *_i64(a,uint32(b))
*_i64(a,uint32(b))=n-1
if 0<n{goto g
}
a:k=b+32
if k!=h+g<<5{b=k
goto e
}
goto d
f:p= *_i32(a,uint32(b))
*_i32(a,uint32(base.I32_wrap_i64(f)&-2)+36)=p
goto a
h: *_i32(a,uint32(i)+24)=c
goto i
j:return
}
func Fn1816(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,b,l,n,f,o,p,q,r,s,e,g,c,d int32
var t,h,u,v,w,x int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l))
f=Fn15437(m,n,8549002,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if f==0{goto b
}
p= *_i32(a,uint32(f)+12)
if p==0{goto b
}
q=Fn449(m,f,b+15)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=q
e:if e!=0{goto f
}
g=9844351
g:c=Fn37997(m,g)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if c!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
u=0
*_u8(a,uint32(c+h))=uint8(u)
v=int32(*_u8(a,uint32(b)+15))
if v==1{goto j
}
c:m.G0=b+16
return 0
d:base.Wasm_trap_unreachable()
for{}
b:s=0
*_u8(a,uint32(b)+15)=uint8(s)
e=0
goto e
a:return 0
f:g=e
goto g
h:base.MemoryCopy(m,h,g,c)
goto i
j:w= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[w].(func(*base.Module,int32))(m,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
goto c
}
func Fn1835(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,d,l,n,o,c,p,q,r,s,t int32
var e,u,f,v,w,x,y,z,A int32
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=5
*_i32(a,uint32(b)+20)=9370927
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+20
*_i32(a,uint32(b)+4)=b+16
*_i32(a,uint32(b))=b+28
i=Fn11538(m,h,8688894,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
k= *_i32(a,uint32(b)+20)
d=Fn15124(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d!=0{goto c
}
Fn11511(m,2,8856320,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b+32
return
a:return
c:Fn15129(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+28)
c=Fn15365(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c!=0{goto d
}
Fn1428(m,11,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
d:q= *_i32(a,uint32(b)+20)
r=Fn15578(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+60)=r
t= *(*int32)(unsafe.Add(a,_consts[10]))
e=Fn1769(m,l1,t,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f= *_i32(a,uint32(e)+4)
*_i32(a,uint32(f)+16)=10420576
v=2
*_u8(a,uint32(f)+24)=uint8(v)
w=Fn1795(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(e)+4)
*_i32(a,uint32(y)+12)=w
goto b
}
func Fn2090(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,l,b,n,o,p,c,q,r,s,t int32
var u,v,e,w,f,x,y,g,d,z int64
h= *_i32(a,uint32(l0)+28)
if h!=0{goto d
}
j= *_i32(a,uint32(l0)+16)
Fn1922(m,j-8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l-8))
u= *_i64(a,uint32(b)+32)
if u==0{goto e
}
v= *_i64(a,uint32(b)+8)
e=1
w= *_i64(a,uint32(b)+24)
f=(v-e)&(w-e)
*_i64(a,uint32(b)+24)=f
p= *_i32(a,uint32(b))
c=p+base.I32_wrap_i64(f)<<4
if l1!=0{goto f
}
r=int32(*_u8(a,uint32(c)+8))
if r==0{goto c
}
Fn13803(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+8)=0
c:y= *_i64(a,uint32(b)+32)
g=y-1
*_i64(a,uint32(b)+32)=g
d= *_i64(a,uint32(b)+8)
z=base.I64_div_s(d,int64(4))
if d<16{goto b
}
if z<g{goto b
}
Fn1925(m,b,int64(uint64(d)>>1))
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:return
d:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
e:n= *(*int32)(unsafe.Add(a,_consts[11]))
Fn1920(m,n,8891695,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
f:x= *_i64(a,uint32(c))
q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=q
*_i64(a,uint32(l1))=x
*_i32(a,uint32(c)+8)=0
goto c
}
func Fn2091(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,b,l,n,o,p,c,q,r,s,t int32
var u,v,w,e,f,d,x,y int64
g= *_i32(a,uint32(l0)+28)
if g!=0{goto d
}
i= *_i32(a,uint32(l0)+16)
Fn1922(m,i-8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(k-8))
u= *_i64(a,uint32(b)+32)
if u==0{goto e
}
o= *_i32(a,uint32(b))
p= *_i32(a,uint32(b)+16)
c=o+p<<4
if l1!=0{goto f
}
r=int32(*_u8(a,uint32(c)+8))
if r==0{goto c
}
Fn13803(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+8)=0
c:w= *_i64(a,uint32(b)+32)
e=1
f=w-e
*_i64(a,uint32(b)+32)=f
d= *_i64(a,uint32(b)+8)
x= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=(d-e)&(x+e)
y=base.I64_div_s(d,int64(4))
if d<16{goto b
}
if y<f{goto b
}
Fn1925(m,b,int64(uint64(d)>>1))
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:return
d:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
e:l= *(*int32)(unsafe.Add(a,_consts[11]))
Fn1920(m,l,8891695,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
f:v= *_i64(a,uint32(c))
q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=q
*_i64(a,uint32(l1))=v
*_i32(a,uint32(c)+8)=0
goto c
}
func Fn2282(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q int32
_=p
c=m.G0
b=c-48
m.G0=b
d= *_i32(a,uint32(l2))
e=int32(*_u16(a,uint32(l2)+4))
f=int32(*_u16(a,uint32(l2)+6))
g=int32(*_u8(a,uint32(l2)+8))
h=int32(*_u8(a,uint32(l2)+9))
i=int32(*_u8(a,uint32(l2)+10))
j=int32(*_u8(a,uint32(l2)+11))
k=int32(*_u8(a,uint32(l2)+12))
l=int32(*_u8(a,uint32(l2)+13))
n=int32(*_u8(a,uint32(l2)+14))
o=int32(*_u8(a,uint32(l2)+15))
*_i32(a,uint32(b+40))=o
*_i32(a,uint32(b+36))=n
*_i32(a,uint32(b+32))=l
*_i32(a,uint32(b+28))=k
*_i32(a,uint32(b+24))=j
*_i32(a,uint32(b+20))=i
*_i32(a,uint32(b+16))=h
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=d
p=Fn11088(m,l0,l1,9173665,b)
a=m.M
q=m.ExcPending
if q!=0{return
}
m.G0=b+48
return
}
func Fn2406(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,n,c,o,p,q,r,d,s,e int32
var t int32
var f,u int64
_=p
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l0)+28)
i= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+16
j=Fn11538(m,h,8805101,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j== -1{goto a
}
l= *_i32(a,uint32(b)+28)
n= *_i32(a,uint32(l))
c= *_i32(a,uint32(n-8))
if c==0{goto c
}
f= *_i64(a,uint32(b)+16)
if uint64(f)<=2{goto d
}
Fn11511(m,2,9207957,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
a:m.G0=b+32
return
b:return
c:o= *(*int32)(unsafe.Add(a,_consts[13]))
p=Fn11970(m,o,9048492,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
d:switch base.I32_wrap_i64(f)-1{case 0:goto e
case 1:goto f
default:}
u= *_i64(a,uint32(c)+uint32(_consts[14]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=u
goto a
f:s= *_i32(a,uint32(c)+uint32(_consts[15]))
if s!=0{goto g
}
e=2
h: *_i32(a,uint32(l1)+8)=e
goto a
e:r= *_i32(a,uint32(c)+uint32(_consts[16]))
if r!=0{goto i
}
d=2
j: *_i32(a,uint32(l1)+8)=d
goto a
i:d=3
goto j
g:e=3
goto h
}
func Fn2491(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,h,i,j,k,l,n,o,p,c,q,r,s int32
var t,u,v,w int32
var d int64
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-48
m.G0=b
*_i64(a,uint32(b)+32)= -1
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=0
i= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b)+12)=b+32
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b))=b+44
j=Fn11538(m,h,8805145,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
l= *_i32(a,uint32(b)+44)
n= *_i32(a,uint32(l))
o= *_i32(a,uint32(n-8))
p= *_i32(a,uint32(b)+28)
c=Fn2485(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c==0{goto d
}
d= *_i64(a,uint32(b)+32)
if uint64(d-101)<=18446744073709551513{goto e
}
Fn2658(m,o,c,base.I32_wrap_i64(d))
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(c)+24)
m.T0[v].(func(*base.Module,int32))(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d: *_i32(a,uint32(l1)+8)=2
goto b
e:Fn11511(m,3,9431720,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(c)+24)
m.T0[s].(func(*base.Module,int32))(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn2587(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,r,s,h,t,u,v,w,x,y,i,z,j,c,d,k int32
var l,e,f,A,B,C,D,E,F,G,H,I,n,o,J,g int32
var p,q,K,L int32
b=Fn2638(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b!=0{goto c
}
d:return
a:return
c:s= *_i32(a,uint32(l0)+uint32(_consts[18]))
if s!=0{goto e
}
h=65535
f:Fn2646(m,h,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+4)
Fn2646(m,u,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+8)
Fn2646(m,w,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn2586(m,l0,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i= *_i32(a,uint32(l0)+8)
if 0<i{goto g
}
h:K= *_i32(a,uint32(b)+24)
m.T0[K].(func(*base.Module,int32))(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
e:h=65534
goto f
g:z= *_i32(a,uint32(l0)+4)
j=i
c=0
d=z
i:if 0<d{goto j
}
g=j
p=d
k:q=c+1
if q<g{j=g
c=q
d=p
goto i
}
goto h
j:k=0
l=c<<2
e=k
f=k
l:A= *_i32(a,uint32(l0)+uint32(_consts[18]))
if A!=0{goto m
}
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F+l))
H=int32(*_u8(a,uint32(G+f)))
Fn2645(m,H,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:n=f+1
o= *_i32(a,uint32(l0)+4)
if n<o{e=e+4
f=n
goto l
}
J= *_i32(a,uint32(l0)+8)
g=J
p=o
goto k
m:B= *_i32(a,uint32(l0)+uint32(_consts[19]))
C= *_i32(a,uint32(B+l))
D= *_i32(a,uint32(C+e))
Fn2647(m,D,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn2609(m*base.Module,l0 float64,l1 float64)float64{var d,e,f,a,g,h,b,i,j,c,k,l float64
if base.F64_gt(l0,float64(2))!=0{l=float64(0)
}else{d=float64(0)
if base.F64_le(l0,d)!=0{e=d
}else{e=base.F64_mul(base.F64_mul(l0,base.F64_mul(l0,l0)),float64(6))
}
f=float64(0)
a=base.F64_add(l0,float64(2))
if base.F64_le(a,f)!=0{g=f
}else{g=base.F64_mul(a,base.F64_mul(a,a))
}
h=float64(0)
b=base.F64_add(l0,float64(1))
if base.F64_le(b,h)!=0{i=h
}else{i=base.F64_mul(base.F64_mul(b,base.F64_mul(b,b)),float64(4))
}
j=float64(0)
c=base.F64_add(l0,float64(-1))
if base.F64_le(c,j)!=0{k=j
}else{k=base.F64_mul(base.F64_mul(c,base.F64_mul(c,c)),float64(4))
}
l=base.F64_mul(base.F64_sub(base.F64_add(e,base.F64_sub(g,i)),k),float64(0.1666666716337204))
}
return l
}
func Fn2637(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,n,g,h,o,p,q,r,s,i,b,d,t,c,u,j int32
var k,v,e,w,x,f,y int32
l= *_i32(a,uint32(l0)+12)
if l==0{goto a
}
n= *_i32(a,uint32(l0)+16)
g=n+l2
h= *_i32(a,uint32(l0)+8)
if g<=h{goto d
}
p= *_i32(a,uint32(l0)+20)
if p==0{goto a
}
q=Fn2686(m,h,2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{goto a
}
s= *_i32(a,uint32(l0))
i=1
b=g<<(uint(i)%32)
d=Fn11479(m,s,i,b,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if d!=0{goto e
}
c=Fn11474(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if c==0{goto f
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l0)+4)
if k!=0{goto g
}
h:Fn11415(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(l0)+8)=b
*_i32(a,uint32(l0))=c
e=c
c:if l2!=0{goto i
}
j:x= *_i32(a,uint32(l0)+16)
f=x+l2
*_i32(a,uint32(l0)+16)=f
y= *_i32(a,uint32(l0)+4)
if f<=y{goto a
}
*_i32(a,uint32(l0)+4)=f
a:return
f: *_i32(a,uint32(l0)+12)=0
return
d:o= *_i32(a,uint32(l0))
e=o
goto c
b:return
e: *_i32(a,uint32(l0))=d
*_i32(a,uint32(l0)+8)=b
e=d
goto c
g:base.MemoryCopy(m,c,j,k)
goto h
i:w= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,e+w,l1,l2)
goto j
}
func Fn2667(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,b,l,c,n,o,e,p,f,q,g,r,s,h int32
var t,u,v,w,x,y,d,z,A int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
b= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(b)+32)
base.MemoryFill(m,l,int32(0),int32(4096))
c=0
e:if 4095<c{d=c
goto b
}
n= *_i32(a,uint32(b)+32)
o= *_i32(a,uint32(b)+28)
e=Fn2655(m,n+c,4096-c,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=1
if uint32(f)<uint32(e+f){c=e+c
goto e
}
if 0<c{d=c
goto b
}
q= *_i32(a,uint32(b)+36)
if q!=0{goto f
}
c:h= *_i32(a,uint32(l0))
*_i32(a,uint32(h)+20)=120
t= *_i32(a,uint32(h)+4)
m.T0[t].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+32)
w=255
*_u8(a,uint32(v))=uint8(w)
x= *_i32(a,uint32(b)+32)
y=217
*_u8(a,uint32(x)+1)=uint8(y)
d=2
b: *_i32(a,uint32(b)+36)=0
*_i32(a,uint32(b)+4)=d
z= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b))=z
A=m.G0
m.G0=A+32
return 1
d:base.Wasm_trap_unreachable()
for{}
a:return 0
f:g= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+20)=42
r= *_i32(a,uint32(g))
m.T0[r].(func(*base.Module,int32))(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
goto c
}
func Fn2690(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,e,f,g,h,i,b,j,l,n,o,p,q,r,s int32
var t,u,k int32
switch l1-15{case 0,1:goto a
default:k=0
case 9:goto b
case 17:goto c
}
d:return k
c: *_i32(a,uint32(l3))=1
r=int32(*_u8(a,uint32(l0)))
s=int32(*_u8(a,uint32(l0)+3))
t=int32(*_u8(a,uint32(l0)+2))
u=int32(*_u8(a,uint32(l0)+1))
k=r|((s^-1)&254<<23|t<<16|u<<8)
goto d
b:o=int32(*_u8(a,uint32(l0)))
p=int32(*_u8(a,uint32(l0)+1))
q=int32(*_u8(a,uint32(l0)+2))
return o|(p<<8|q<<16)
a:d=int32(*_u8(a,uint32(l0)))
c=int32(*_u8(a,uint32(l0)+1))
e=31
f=base.I32_div_u_s(int32(uint32(c)>>2)&e*255,e)
if l2!=0{goto e
}
i=f<<16
f:b=31
j=255
l=base.I32_div_u_s(int32(uint32(d|c<<8)>>5)&b*j,b)
n=base.I32_div_u_s(d&b*j,b)
return i+l<<8+n
e: *_i32(a,uint32(l3))=1
g=0
if g<=base.I32_extend8_s(c){goto g
}
h=g
h:i=f<<16+h
goto f
g:h=2130706432
goto h
}
func Fn2756(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,n,b,o,i,p,q,r,j,z,c,s,A,t,d,u int32
var B,e,k,v,f,w,C,D,x,l,E,F,g,h int32
y=m.G0
n=256
b=y-n
m.G0=b
base.MemoryFill(m,b,int32(0),n)
o=int32(*_u8(a,uint32(l1)))
if o!=0{goto b
}
c:j=0
if l0==j{goto d
}
c=l0
e:s=int32(*_u8(a,uint32(c)))
if s==0{g=c
h=j
goto a
}
A=int32(*_u8(a,uint32(s+b)))
if A!=0{goto f
}
e=c
g:k=e
v=1
h:if v==0{g=k
h=e
goto a
}
f=k+1
w=int32(*_u8(a,uint32(f)))
C=int32(*_u8(a,uint32(b+w)))
if C==0{k=f
v=w
goto h
}
D=0
*_u8(a,uint32(f))=uint8(D)
x=f
i:l=x+1
E=int32(*_u8(a,uint32(l)))
F=int32(*_u8(a,uint32(b+E)))
if F!=0{x=l
goto i
}
g=l
h=e
a: *_i32(a,uint32(l2))=g
m.G0=b+256
return h
b:i=l1+1
p=o
j:q=1
*_u8(a,uint32(p+b))=uint8(q)
r=int32(*_u8(a,uint32(i)))
if r!=0{i=i+q
p=r
goto j
}
goto c
d:z= *_i32(a,uint32(l2))
c=z
goto e
f:t=c
k:d=t+1
u=int32(*_u8(a,uint32(d)))
B=int32(*_u8(a,uint32(b+u)))
if B!=0{t=d
goto k
}
if u==0{g=d
h=j
goto a
}
e=d
goto g
}
func Fn2802(m*base.Module,l0 int32,l1 int32){a:=m.M
var ae,f,af,u,ag,g,ah,ai,v,aj,w,x,ak,y,z,al int32
var am,an,A,b,ao,p,q,B,ap,e,aq,ar,h,as,r,at int32
var C,k,s,au,D,av,aw,E,l,F,ax,i,j,G,ay,t int32
var H,I,az,J,aA,K,L,N,n,O,o,P,Q,R,S,T int32
var U,c,d,V,W,X,Y,Z,aa,ab,ac,aB,aC,aD int32
var ad,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN int64
ae=m.G0
f=ae-16
m.G0=f
af= *_i32(a,uint32(l0)+28)
if af!=1{goto f
}
g=l0+48
ah=Fn2785(m,g,f+12,1,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah!=0{goto g
}
v=1
aj= *(*int32)(unsafe.Add(a,_consts[20]))
if aj!=0{p=g
q=v
goto d
}
w=int32(*_u8(a,uint32(g)+8))
if w==10{goto h
}
y=g
z=w
i:switch z&255-2{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
case 7:goto q
case 8,9,13,15:goto r
case 10:goto s
case 11:goto t
case 12:goto u
case 14:goto v
case 16:goto w
case 17:goto x
default:A=8793884
}
y:b=A
a: *_i32(a,uint32(f))=b
Fn11510(m,1,8752155,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
p=g
q=v
d:B=0
Fn11503(m,1,q,B,B,p)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
z:m.G0=f+16
return
g:e= *(*int32)(unsafe.Add(a,_consts[21]))
aq= *_i32(a,uint32(e)+24)
ar= *_i32(a,uint32(e)+16)
h=Fn11462(m,(aq-int32(uint32(ar^-1)>>30)&1)<<4- -64)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
ad=0
*_i64(a,uint32(h)+8)=ad
*_i64(a,uint32(h))=ad
r=h+16
Fn13598(m,r,e)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
C=0
*_i32(a,uint32(r)+24)=C
k= *_i32(a,uint32(e)+24)
if k==C{goto c
}
s=h+48
au=int32(*_u8(a,uint32(e)+19))
if au&2==0{goto e
}
D= *_i32(a,uint32(e)+216)
if D==0{goto e
}
av= *(*int32)(unsafe.Add(a,_consts[22]))
aw= *_i32(a,uint32(av+D))
E=aw
A:l= *_i32(a,uint32(E))
F=l+k<<4
ax=int32(*_u8(a,uint32(e)))
if ax!=1{goto B
}
N=k&3
if N!=0{goto C
}
T=s
U=l
D:if uint32((k-1)&268435455)<3{goto c
}
c=T
d=U
E:aG= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aG
aH= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aH
V=24
aI= *_i64(a,uint32(d+V))
*_i64(a,uint32(c+V))=aI
W=16
aJ= *_i64(a,uint32(d+W))
*_i64(a,uint32(c+W))=aJ
X=40
aK= *_i64(a,uint32(d+X))
*_i64(a,uint32(c+X))=aK
Y=32
aL= *_i64(a,uint32(d+Y))
*_i64(a,uint32(c+Y))=aL
Z=48
aM= *_i64(a,uint32(d+Z))
*_i64(a,uint32(c+Z))=aM
aa=56
aN= *_i64(a,uint32(d+aa))
*_i64(a,uint32(c+aa))=aN
ab= -64
ac=d-ab
if ac!=F{c=c-ab
d=ac
goto E
}
c:Fn14160(m,h)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=r
aC= *_i32(a,uint32(f)+12)
Fn14176(m,h,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
goto z
f:u=1
Fn11502(m,u,u)
a=m.M
ag=m.ExcPending
if ag==0{p=0
q=0
goto d
}
b:return
w:A=8787396
goto y
k:b=8879606
goto a
j:b=8905609
goto a
r:base.Wasm_trap_unreachable()
for{}
x:b=8524527
goto a
v:b=9023364
goto a
u:b=9017202
goto a
o:b=8423666
goto a
t:b=8952703
goto a
s:b=8952984
goto a
q:b=8987399
goto a
n:b=8850815
goto a
m:b=8524692
goto a
l:b=8482294
goto a
p:al= *_i32(a,uint32(y))
am= *_i32(a,uint32(al)+16)
an= *_i32(a,uint32(am)+4)
b=an+20
goto a
h:x= *_i32(a,uint32(g))
ak=int32(*_u8(a,uint32(x)+16))
y=x+8
z=ak
goto i
e:E=e+32
goto A
B:i=s
j=l
F:G=4
ay= *_i32(a,uint32(j+G))
t= *_i32(a,uint32(j))
H=8
I= *_i32(a,uint32(j+H))
*_i32(a,uint32(i+H))=I
*_i32(a,uint32(i+G))=ay
*_i32(a,uint32(i))=t
if I&65280!=0{goto G
}
H:J=12
aA= *_i32(a,uint32(j+J))
*_i32(a,uint32(i+J))=aA
K=16
L=j+K
if L!=F{i=i+K
j=L
goto F
}
goto c
G:az= *_i32(a,uint32(t))
*_i32(a,uint32(t))=az+1
goto H
C:n=s
O=N
o=l
I:aE= *_i64(a,uint32(o)+8)
*_i64(a,uint32(n)+8)=aE
aF= *_i64(a,uint32(o))
*_i64(a,uint32(n))=aF
P=16
Q=n+P
R=o+P
S=O-1
if S!=0{n=Q
O=S
o=R
goto I
}
T=Q
U=R
goto D
}
func Fn2828(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,F,d,G,q,H,j,e,I,J,K,r,s,L,t,u int32
var N,O,P,v,b,Q,k,f,R,S,T,w,x,U,y,z int32
var V,W,X,A,c,Y,g,h,B,Z,l,n,o,aa,C,D int32
var ab,ac,i,E int32
p=0
F=m.G0
d=F-32
m.G0=d
G= *_i32(a,uint32(l0)+28)
if G!=2{goto f
}
j=1
e=l0+48
I=Fn2785(m,e,d+28,j,0)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
if I==0{goto g
}
k=2
f=l0- -64
R=Fn2785(m,f,d+24,k,0)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
if R!=0{goto h
}
T= *(*int32)(unsafe.Add(a,_consts[20]))
if T!=0{g=f
h=k
goto d
}
w=int32(*_u8(a,uint32(f)+8))
if w==10{goto i
}
y=f
z=w
j:switch z&255-2{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:goto p
case 6:goto q
case 7:goto r
case 8,9,13,15:goto s
case 10:goto t
case 11:goto u
case 12:goto v
case 14:goto w
case 16:goto x
case 17:goto y
default:A=8793884
}
z:c=A
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
g=f
h=k
d:B=0
Fn11503(m,1,h,B,B,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
A:m.G0=d+32
return
h:l= *_i32(a,uint32(d)+28)
n= *_i32(a,uint32(d)+24)
o= *_i32(a,uint32(l)+8)
aa= *_i32(a,uint32(n)+8)
if o!=aa{goto B
}
if o==1{goto C
}
ac=Fn31599(m,l,n)
a=m.M
i=ac
e: *_i32(a,uint32(l1)+8)=4
E=0
*_i64(a,uint32(l1))=base.I64_extend_i32_s(base.B2i32(E<i)-base.B2i32(i<E))
goto A
f:q=2
Fn11502(m,q,q)
a=m.M
H=m.ExcPending
if H==0{g=p
h=p
goto d
}
c:return
g:K= *(*int32)(unsafe.Add(a,_consts[20]))
if K!=0{g=e
h=j
goto d
}
r=int32(*_u8(a,uint32(e)+8))
if r==10{goto D
}
t=e
u=r
E:switch u&255-2{case 0:goto F
case 1:goto G
case 2:goto H
case 3:goto I
case 4:goto J
case 5:goto K
case 6:goto L
case 7:goto M
case 8,9,13,15:goto N
case 10:goto O
case 11:goto P
case 12:goto Q
case 14:goto R
case 16:goto S
case 17:goto T
default:v=8793884
}
U:b=v
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
g=e
h=j
goto d
S:v=8787396
goto U
G:b=8879606
goto b
F:b=8905609
goto b
N:base.Wasm_trap_unreachable()
for{}
T:b=8524527
goto b
R:b=9023364
goto b
Q:b=9017202
goto b
K:b=8423666
goto b
P:b=8952703
goto b
O:b=8952984
goto b
M:b=8987399
goto b
J:b=8850815
goto b
I:b=8524692
goto b
H:b=8482294
goto b
L:N= *_i32(a,uint32(t))
O= *_i32(a,uint32(N)+16)
P= *_i32(a,uint32(O)+4)
b=P+20
goto b
D:s= *_i32(a,uint32(e))
L=int32(*_u8(a,uint32(s)+16))
t=s+8
u=L
goto E
x:A=8787396
goto z
l:c=8879606
goto a
k:c=8905609
goto a
s:base.Wasm_trap_unreachable()
for{}
y:c=8524527
goto a
w:c=9023364
goto a
v:c=9017202
goto a
p:c=8423666
goto a
u:c=8952703
goto a
t:c=8952984
goto a
r:c=8987399
goto a
o:c=8850815
goto a
n:c=8524692
goto a
m:c=8482294
goto a
q:V= *_i32(a,uint32(y))
W= *_i32(a,uint32(V)+16)
X= *_i32(a,uint32(W)+4)
c=X+20
goto a
i:x= *_i32(a,uint32(f))
U=int32(*_u8(a,uint32(x)+16))
y=x+8
z=U
goto j
B:C=1
if o==C{goto V
}
D=C
W:i=D
goto e
V:D= -1
goto W
C:ab=Fn31599(m,n,l)
a=m.M
i=ab
goto e
}
func Fn2830(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,c,t,g,u,d,v,w,h,x,i,j,y,k,l,z int32
var A,B,n,b,C,e,f,o,D,E,F,p,G,H,I,J int32
var K,L,N int32
var O,q,r int64
s=m.G0
c=s-16
m.G0=c
t= *_i32(a,uint32(l0)+28)
if t!=1{goto d
}
d=l0+48
v=Fn2785(m,d,c+4,1,0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!=0{goto e
}
h=1
x= *(*int32)(unsafe.Add(a,_consts[20]))
if x!=0{e=d
f=h
goto c
}
i=int32(*_u8(a,uint32(d)+8))
if i==10{goto f
}
k=d
l=i
g:switch l&255-2{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8,9,13,15:goto p
case 10:goto q
case 11:goto r
case 12:goto s
case 14:goto t
case 16:goto u
case 17:goto v
default:n=8793884
}
w:b=n
a: *_i32(a,uint32(c))=b
Fn11510(m,1,8752155,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
e=d
f=h
c:o=0
Fn11503(m,1,f,o,o,e)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
x:m.G0=c+16
return
e:E=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
if E==0{goto y
}
z:L= *_i32(a,uint32(c)+4)
Fn14199(m,27978404,L)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto x
d:g=1
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{e=0
f=0
goto c
}
b:return
u:n=8787396
goto w
i:b=8879606
goto a
h:b=8905609
goto a
p:base.Wasm_trap_unreachable()
for{}
v:b=8524527
goto a
t:b=9023364
goto a
s:b=9017202
goto a
m:b=8423666
goto a
r:b=8952703
goto a
q:b=8952984
goto a
o:b=8987399
goto a
l:b=8850815
goto a
k:b=8524692
goto a
j:b=8482294
goto a
n:z= *_i32(a,uint32(k))
A= *_i32(a,uint32(z)+16)
B= *_i32(a,uint32(A)+4)
b=B+20
goto a
f:j= *_i32(a,uint32(d))
y=int32(*_u8(a,uint32(j)+16))
k=j+8
l=y
goto g
y:Fn14203(m)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i64(a,uint32(c)+8)=0
p=8
G=Fn5951(m,c+p,p,0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G!= -1{goto A
}
q=Fn5991(m,27992962)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*_i64(a,uint32(c)+8)=q
r=q
B:Fn14198(m,27978404,r)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K=1
*(*uint8)(unsafe.Add(a,_consts[23]))=uint8(K)
goto z
A:O= *_i64(a,uint32(c)+8)
r=O
goto B
}
func Fn3188(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,d,o,p,q,b,h,i,r,s,t,u,v,w,x,y int32
var j,e,z,k,A,c,B,C,D,E,F,G,H,I,l,f int32
var J,g int32
n=m.G0
d=n-48
m.G0=d
o= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(d)+44)=0
p= *(*int32)(unsafe.Add(a,_consts[24]))
if p==o{goto e
}
q= *_i32(a,uint32(d+44))
if q<=0{goto f
}
g:b= *_i32(a,uint32(d)+44)
h=0
i=base.B2i32(b<=h)
if i==h{goto h
}
i:k=0
*_i32(a,uint32(d)+44)=k
A= *_i32(a,uint32(d+44))
if A<=k{goto j
}
k:c= *_i32(a,uint32(d)+44)
if c<=0{g=i
goto c
}
if uint32(c)<=31{goto l
}
if uint32(c+128)<=8{goto m
}
if uint32(c-65536)<=34{goto n
}
if uint32(c-65792)<=32{goto o
}
if uint32(c-66048)<=13{goto p
}
if uint32(c-66304)<=21{goto q
}
if uint32(c-66560)<=8{goto r
}
if c&-2==66816{goto s
}
l=9160398
t:f=l
a: *_i32(a,uint32(d)+8)=f
*_i64(a,uint32(d))=base.I64_extend_i32_u(c)
Fn3176(m,l0,c,8628445,d)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
g=0
c:m.G0=d+48
return g
e:g=1
goto c
f: *_i32(a,uint32(l1)+4)=2344
*_i32(a,uint32(l1)+16)=l0
goto g
h:if uint32(b)<=31{goto u
}
if uint32(b+128)<=8{goto v
}
if uint32(b-65536)<=34{goto w
}
if uint32(b-65792)<=32{goto x
}
if uint32(b-66048)<=13{goto y
}
if uint32(b-66304)<=21{goto z
}
if uint32(b-66560)<=8{goto A
}
if b&-2==66816{goto B
}
j=9160398
C:e=j
b: *_i32(a,uint32(d)+24)=e
*_i64(a,uint32(d)+16)=base.I64_extend_i32_u(b)
Fn3176(m,l0,b,8628445,d+16)
a=m.M
z=m.ExcPending
if z!=0{goto d
}
goto i
u:r= *_i32(a,uint32(b<<2)+uint32(_consts[25]))
e=r
goto b
v:s= *_i32(a,uint32(b<<2)+uint32(_consts[26]))
e=s
goto b
w:t= *_i32(a,uint32(b<<2)+uint32(_consts[27]))
e=t
goto b
x:u= *_i32(a,uint32(b<<2)+uint32(_consts[28]))
e=u
goto b
y:v= *_i32(a,uint32(b<<2)+uint32(_consts[29]))
e=v
goto b
z:w= *_i32(a,uint32(b<<2)+uint32(_consts[30]))
e=w
goto b
A:x= *_i32(a,uint32(b<<2)+uint32(_consts[31]))
e=x
goto b
B:y= *_i32(a,uint32(b<<2)+uint32(_consts[32]))
j=y
goto C
d:return 0
j: *_i32(a,uint32(l1))=2345
*_i32(a,uint32(l1)+12)=l0
goto k
l:B= *_i32(a,uint32(c<<2)+uint32(_consts[25]))
f=B
goto a
m:C= *_i32(a,uint32(c<<2)+uint32(_consts[26]))
f=C
goto a
n:D= *_i32(a,uint32(c<<2)+uint32(_consts[27]))
f=D
goto a
o:E= *_i32(a,uint32(c<<2)+uint32(_consts[28]))
f=E
goto a
p:F= *_i32(a,uint32(c<<2)+uint32(_consts[29]))
f=F
goto a
q:G= *_i32(a,uint32(c<<2)+uint32(_consts[30]))
f=G
goto a
r:H= *_i32(a,uint32(c<<2)+uint32(_consts[31]))
f=H
goto a
s:I= *_i32(a,uint32(c<<2)+uint32(_consts[32]))
l=I
goto t
}
func Fn3217(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,d,o,p,q,r,e,s,t,u,f,g,v int32
var c,h,w,x,y,i,z,A,B,j,C,D,E int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-16
m.G0=b
d=0
*_i32(a,uint32(b)+12)=d
Fn3096(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=b+12
if q==8{goto d
}
e=0
e:s=Fn11539(m,p,e,9242667,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(u))
g=f-32
Fn3096(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= *_i32(a,uint32(f-24))
if c==0{goto f
}
x= *_i32(a,uint32(c))
y= *_i32(a,uint32(x)+88)
i=m.T0[y].(func(*base.Module,int32)int32)(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(i))
B= *_i32(a,uint32(A)+48)
j=m.T0[B].(func(*base.Module,int32)int32)(m,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if j==0{goto g
}
Fn3282(m,j,l1,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:e=l0+16
goto e
f:h=0
Fn13876(m,h,8656298,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:Fn3102(m,g,7,8926340)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3328(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,r,b,s,t,u,v,j,w,x,y,f,k,z,c,l int32
var A,d,B,n,o,C,D,g,E,F,G,H,I int32
var e,p,q,h float64
i=0
r=m.G0
b=r-32
m.G0=b
*_i32(a,uint32(b)+20)=i
Fn3096(m,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+28)
u=int32(*_u8(a,uint32(l0)+24))
v= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if u==8{goto e
}
j=0
f:w=Fn11539(m,t,j,9090598,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto c
}
y= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(y))
k=f-16
Fn3096(m,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c= *_i32(a,uint32(f-8))
if c==0{goto g
}
e= *_f64(a,uint32(b)+24)
d=f-12
B= *_i32(a,uint32(d))
if B<=0{goto h
}
b:G= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[35]))=G
H= *_i32(a,uint32(d))
if 0<H{goto i
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=b+32
return
a:return
e:j=l0+16
goto f
g:l=0
Fn13876(m,l,8684739,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
j: *_i32(a,uint32(d))=1
goto b
h:p=float64(1.838821689216e+17)
if base.F64_gt(e,p)!=0{goto k
}
q=float64(-1.84303902528e+17)
if base.F64_lt(e,q)!=0{goto l
}
C=Fn34592(m,e)
a=m.M
if C!=0{goto j
}
D=int32(*_u8(a,uint32(c)+140))
h=e
g=D
d: *_f64(a,uint32(c)+128)=h
E=g&240|9
*_u8(a,uint32(c)+140)=uint8(E)
base.MemoryFill(m,c+4,int32(0),int32(120))
F=2
*_u8(a,uint32(c)+124)=uint8(F)
goto b
k:n=int32(*_u8(a,uint32(c)+140))
if n&16!=0{h=p
g=n
goto d
}
*_i32(a,uint32(d))=1
goto b
l:o=int32(*_u8(a,uint32(c)+140))
if o&16!=0{h=q
g=o
goto d
}
*_i32(a,uint32(d))=1
goto b
i:Fn3104(m,k,9063042)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn3367(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,b,j,k,l,n,e,o,p,q,f,r,s,g,t int32
var c,h,u,v,w,x int32
var y int64
d=0
i=m.G0
b=i-32
m.G0=b
*_i32(a,uint32(b)+20)=d
Fn3096(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if l==8{goto c
}
e=0
d:o=Fn11539(m,k,e,8805101,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
y= *_i64(a,uint32(b)+24)
if 3<=uint64(y){goto e
}
s= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(s))
Fn3096(m,g-16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c= *_i32(a,uint32(g-8))
if c==0{goto f
}
v=int32(*_u16(a,uint32(c)+141))
w= *_i32(a,uint32(b)+24)
x=v&65528|w&7
*_u16(a,uint32(c)+141)=uint16(x)
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:e=l0+16
goto d
e:q=int32(*_u8(a,uint32(l0)+24))
if q==8{goto g
}
f=2
h:Fn11511(m,f,9313553,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
g:f=1
goto h
f:h=0
Fn13876(m,h,8684739,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn3378(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,j,b,k,l,n,o,f,p,q,r,c,g,s,h,i int32
var t,d,u,v,w,x int32
var y float64
e=0
j=m.G0
b=j-32
m.G0=b
*_i32(a,uint32(b)+20)=e
Fn3096(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if n==8{goto c
}
f=0
d:p=Fn11539(m,l,f,9090598,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(r))
g=c-16
Fn3096(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h= *_i32(a,uint32(c-8))
if h==0{goto e
}
y= *_f64(a,uint32(b)+24)
d=c-12
Fn32119(m,h,y,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[35]))=v
w= *_i32(a,uint32(d))
if 0<w{goto f
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
a:return
c:f=l0+16
goto d
e:i=0
Fn13876(m,i,8684739,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:Fn3104(m,g,9001389)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3602(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,a,n,e,o,p,q,d,f,r,g,h int32
i=m.G0
c=i-16
m.G0=c
Fn3096(m,0)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
k=Fn3572(m,l0,c+12)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[38]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[38]))))
if r&31==f{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3603(m*base.Module,l0 int32,l1 int32){b:=m.M
var h,c,i,j,k,a,l,e,n,o,p,d,q,f,g int32
h=m.G0
c=h-16
m.G0=c
Fn3096(m,0)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
j=Fn3572(m,l0,c+12)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
if j== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[38]))))
d=a&31+p<<2
a:q=int32(*(*uint16)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[38]))))
if q&31==3{goto f
}
f=2
g:g=f
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=g
m.G0=c+16
return
b:return
c:g=1
goto h
d:l=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+l<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
i:e=640
goto j
f:f=3
goto g
}
func Fn3605(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,a,n,e,o,p,q,d,f,r,g,h int32
i=m.G0
c=i-16
m.G0=c
Fn3096(m,0)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
k=Fn3572(m,l0,c+12)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[38]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[38]))))
if int32(base.Ui32(int32(62))>>(uint(r)%32))&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3606(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,a,n,e,o,p,q,d,f,r,g,h int32
i=m.G0
c=i-16
m.G0=c
Fn3096(m,0)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
k=Fn3572(m,l0,c+12)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[38]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[38]))))
if int32(base.Ui32(int32(574))>>(uint(r)%32))&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3609(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,a,n,e,o,p,q,d,f,r,g,h int32
i=m.G0
c=i-16
m.G0=c
Fn3096(m,0)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
k=Fn3572(m,l0,c+12)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[38]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[38]))))
if int32(base.Ui32(int32(-389122))>>(uint(r)%32))&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3611(m*base.Module,l0 int32,l1 int32){b:=m.M
var h,c,i,j,k,a,l,e,n,o,p,d,q,f,g int32
h=m.G0
c=h-16
m.G0=c
Fn3096(m,0)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
j=Fn3572(m,l0,c+12)
b=m.M
k=m.ExcPending
if k!=0{goto b
}
if j== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[38]))))
d=a&31+p<<2
a:q=int32(*(*uint8)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[38]))))
if q&31!=0{goto f
}
f=2
g:g=f
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=g
m.G0=c+16
return
b:return
c:g=1
goto h
d:l=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+l<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
i:e=640
goto j
f:f=3
goto g
}
func Fn3615(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,a,n,e,o,p,q,d,f,r,g,h int32
i=m.G0
c=i-16
m.G0=c
Fn3096(m,0)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
k=Fn3572(m,l0,c+12)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[38]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[38]))))
if int32(base.Ui32(int32(122880))>>(uint(r)%32))&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3617(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,a,n,e,o,p,q,d,f,r,g,h int32
i=m.G0
c=i-16
m.G0=c
Fn3096(m,0)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
k=Fn3572(m,l0,c+12)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[38]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[38]))))
if int32(base.Ui32(int32(-491522))>>(uint(r)%32))&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3618(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,a,n,e,o,p,q,d,f,r,g,h int32
i=m.G0
c=i-16
m.G0=c
Fn3096(m,0)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
k=Fn3572(m,l0,c+12)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[38]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[38]))))
if int32(base.Ui32(int32(4030))>>(uint(r)%32))&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3623(m*base.Module,l0 int32,l1 int32){b:=m.M
var i,c,j,k,l,a,n,e,o,p,q,d,f,r,g,h int32
i=m.G0
c=i-16
m.G0=c
Fn3096(m,0)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
k=Fn3572(m,l0,c+12)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
a= *(*int32)(unsafe.Add(b,uint32(c)+12))
if uint32(a)<=55295{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){d=4756
goto a
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
q=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[38]))))
d=a&31+q<<2
a:f=1
r=int32(*(*uint16)(unsafe.Add(b,uint32(d<<(uint(f)%32))+uint32(_consts[38]))))
if int32(base.Ui32(int32(37748798))>>(uint(r)%32))&f!=0{goto f
}
g=2
g:h=g
h: *(*int32)(unsafe.Add(b,uint32(l1)+8))=h
m.G0=c+16
return
b:return
c:h=1
goto h
d:n=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
d=a&31+n<<2
goto a
e:if uint32(a)<56320{goto i
}
e=0
j:o=int32(*(*uint16)(unsafe.Add(b,uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[38]))))
d=a&31+o<<2
goto a
i:e=640
goto j
f:g=3
goto g
}
func Fn3841(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,h,i,f,j,c,k,l,n,o,p,q,r,b,s,t int32
var u,v,g,d int32
e= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l1)+56)
switch h-10{case 0:goto e
default:case 2:goto f
}
a:t=Fn3808(m,l0,2710,2711,l2,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t!=0{goto g
}
v=0
*_u8(a,uint32(l0)+160)=uint8(v)
*_i32(a,uint32(l0)+164)=2
g=1
h:d=g
d:return d
f:f= *_i32(a,uint32(l1)+12)
switch f-43{case 0:goto i
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto a
case 19:b=2
goto c
default:}
switch f-124{case 0:goto j
default:goto a
case 2:goto k
}
e:Fn3865(m,l0)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(e)+12)=0
d=1
goto d
}
b:return 0
c: *_i32(a,uint32(e)+12)=b
Fn3865(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto a
j:j= *_i32(a,uint32(l0))
c=Fn3911(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if c==0{goto l
}
p= *_i32(a,uint32(c)+56)
if p!=12{goto a
}
q= *_i32(a,uint32(c)+12)
if q!=124{goto a
}
Fn3865(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=5
goto c
k:b=4
goto c
i:b=3
goto c
l:l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l)+52)
o=0
*_u8(a,uint32(l0)+160)=uint8(o)
*_i32(a,uint32(l0)+164)=n
d=1
goto d
g:g=1
goto h
}
func Fn4635(m*base.Module,l0 int32)int32{a:=m.M
var b,u,v,w,c,h,i,e,j,k,x,y,z,l,A,B int32
var C,D,n,E,o,d,f,p,q,F,G,H,r,I,s,g int32
var t,J,K,L,N int32
_=K
b=0
u=m.G0
v=m.G4
if u-v<65536{goto d
}
w=m.G0
m.G0=w-32
c= *_i32(a,uint32(l0)+28)
h=0
*_i32(a,uint32(l0)+28)=h
if c==h{g=b
goto b
}
i= *_i32(a,uint32(l0)+56)
if c!=1{goto e
}
p=b
q=b
f:F=int32(*_u8(a,uint32(p+i)))
G= *_i32(a,uint32(l0)+24)
H= *_i32(a,uint32(l0)+16)
r=m.T0[H].(func(*base.Module,int32,int32)int32)(m,F,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if r!=0{goto g
}
s=q
h:g=s
b:t= *_i32(a,uint32(l0)+20)
if t!=0{goto i
}
c:N=m.G0
m.G0=N+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:e=b
j=b
j:k=e+i
x=int32(*_u8(a,uint32(k)))
y= *_i32(a,uint32(l0)+24)
z= *_i32(a,uint32(l0)+16)
l=m.T0[z].(func(*base.Module,int32,int32)int32)(m,x,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=int32(*_u8(a,uint32(k+1)))
C= *_i32(a,uint32(l0)+24)
D= *_i32(a,uint32(l0)+16)
n=m.T0[D].(func(*base.Module,int32,int32)int32)(m,B,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l!=0{goto k
}
o=j
l:if n!=0{goto m
}
d=o
n:f=e+2
if c&-2!=f{e=f
j=d
goto j
}
if c&1==0{g=d
goto b
}
p=f
q=d
goto f
a:return 0
k:o=l
goto l
m:d=n
goto n
g:s=r
goto h
i:J= *_i32(a,uint32(l0)+24)
K=m.T0[t].(func(*base.Module,int32)int32)(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
goto c
}
func Fn4695(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var p,q,c,f,r,j,s,k,l,n,t,u,d,v,g,e int32
var a,h,w,i,o int32
p=0
q=base.B2i32(l3!=p)
c= *(*int32)(unsafe.Add(b,uint32(l0)))
f= *(*int32)(unsafe.Add(b,uint32(l1)))
r=f& -4
j=c+r
if r==p{goto c
}
if l3==0{e=c
a=l2
h=q
goto a
}
s=l2+l3<<2
k=c
l=l2
d:n= *(*int32)(unsafe.Add(b,uint32(k)))
t=8
*(*int32)(unsafe.Add(b,uint32(l)))=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(n,t)
u=4
d=l+u
v=base.B2i32(uint32(d)<uint32(s))
g=k+u
if uint32(j)<=uint32(g){e=g
a=d
h=v
goto a
}
if uint32(d)<uint32(s){k=g
l=d
goto d
}
e=g
a=d
h=v
a:if e!=j{i=e
o=a
goto b
}
w=0
if h&base.B2i32(f&3!=w)==w{goto e
}
*(*int32)(unsafe.Add(b,uint32(a)))= -1
i=c+f
o=a+4
b: *(*int32)(unsafe.Add(b,uint32(l0)))=i
*(*int32)(unsafe.Add(b,uint32(l1)))=c+f-i
return(o-l2)>>2
c:e=c
a=l2
h=q
goto a
e:i=j
o=a
goto b
}
func Fn4926(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,h,b,i,j,k,l,e,f int32
var n,d int64
g=m.G0
c=g-16
m.G0=c
h=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
*_u8(a,uint32(c)+15)=uint8(h)
b= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+15
j=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
k=Fn11538(m,i,9136266,c)
a=m.M
l=m.ExcPending
if l!=0{return
}
if k!= -1{n=int64(*_u8(a,uint32(c)+15))
*_u8(a,uint32(b-8))=uint8(j)
*_i64(a,uint32(b-16))=n
e=0
*_i32(a,uint32(b-4))=e
*_u8(a,uint32(b-7))=uint8(e)
d=0
*_i64(a,uint32(b-24664))=d
*_i64(a,uint32(b-24688))=d
*_i32(a,uint32(b-16408))=e
*_i64(a,uint32(b-16416))=d
*_i64(a,uint32(b-24640))=d
*_i32(a,uint32(b-24648))=e
f=b-16440
*_i64(a,uint32(f)+8)=d
*_i64(a,uint32(f))=d
*_i32(a,uint32(b-16404))=0
}else{}
m.G0=c+16
return
}
func Fn5290(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,e,u,f,v,c,w,g,x,y,h,i,j,k,z int32
var A,l,n,o,p,q,r int32
var s,B,d int64
t=m.G0
b=t-16
m.G0=b
e=1
u= *_i32(a,uint32(l0)+28)
if u!=e{goto d
}
c=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==4{goto e
}
g=1
x=Fn11526(m,c,b+8,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto f
}
h=g
i=c
j=9
g:k=0
Fn11503(m,j,h,k,k,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+16
return
c:if 4294967296<=uint64(d){goto h
}
l=2147483647
n=base.I32_wrap_i64(d)
if uint32(l)<=uint32(n){goto i
}
o=n
j:p=m.Gophper.Alarm(m,o)
a=m.M
q=0
if q<p{goto k
}
r=q
l: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(r)
goto b
f:B= *_i64(a,uint32(b)+8)
d=B
goto c
d:f=1
Fn11502(m,f,f)
a=m.M
v=m.ExcPending
if v==0{h=0
i=0
j=e
goto g
}
a:return
e:s= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=s
d=s
goto c
h: *_i32(a,uint32(b))= -1
Fn11511(m,1,8446915,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
i:o=l
goto j
k:r=p
goto l
}
func Fn5380(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{h:=m.M
var i,j,k,e,f,d,g,n,o,c,a,l,p,b int32
i=8539722
if 1023<uint64(l1){a=i
goto a
}
j=base.I32_wrap_i64(l1)
k=15
e=j&k
if e!=0{goto f
}
f=l0&k
g:if e!=0{goto h
}
d=l0& -16
i:if d==0{goto c
}
if f==8{goto d
}
if d&896==0{goto d
}
a=9208433
a:l=0
Fn11511(m,l2,a,l)
h=m.M
p=m.ExcPending
if p!=0{goto e
}
b=l
b:return b
f:f=e
goto g
c:c=1
switch f-c{case 0:goto j
case 1,2,3,4,5,6,7,10,11:b=c
goto b
case 8:goto k
case 9:goto l
default:a=i
goto a
}
h:d=j&1008
goto i
d:if d&512==0{goto c
}
g=0
Fn10898(m,g,8192,9044397,g)
h=m.M
n=m.ExcPending
if n!=0{goto e
}
o= *(*int32)(unsafe.Add(h,_consts[20]))
if o!=0{b=g
goto b
}
goto c
e:return 0
k:if l3==0{b=c
goto b
}
a=9555329
goto a
j:if l3==0{b=c
goto b
}
a=9555268
goto a
l:if l3!=0{b=c
goto b
}
a=9555205
goto a
}
func Fn5408(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,c,e,n,f,h,o,p,i,q,b,r,s,j,t,u int32
var k,g,v,w,x,y,z,d int32
l=m.G0
c=l-16
m.G0=c
if l2!=0{goto d
}
f= *_i32(a,uint32(l1))
h=f-32
o= *_i32(a,uint32(h))
if o==0{goto e
}
b=Fn11470(m,1,104)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn13459(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
j= *_i32(a,uint32(l1))
t= *_i32(a,uint32(j))
*_i32(a,uint32(j))=t+1
*_i32(a,uint32(b)+64)=23279584
*_i32(a,uint32(b)+56)=776
u= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+48)=u
k=f-96
g=0
v=Fn5382(m,k,b+88,g,g,0,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{d=b
goto b
}
x=Fn37990(m,f-88,9432357)
a=m.M
if x!=0{goto f
}
c: *_i32(a,uint32(b)+96)=0
*_i64(a,uint32(b)+80)= -1
d=b
b:m.G0=c+16
return d
d:e=0
Fn13876(m,e,8989971,e)
a=m.M
n=m.ExcPending
if n==0{d=e
goto b
}
a:return 0
e:p= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(c))=p+20
i=0
Fn13876(m,i,9022203,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=i
goto b
f:y= *_i32(a,uint32(h))
Fn5343(m,y,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
goto c
}
func Fn5488(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,p,c,b,q,d,f,r,i,s,t,u,v,j int32
var g,w,x,y,h,z,A,k,B,e int32
l=int32(*_u8(a,uint32(l1)+8))
if l!=6{goto d
}
e:p= *_i32(a,uint32(l1))
c= *_i32(a,uint32(p)+16)
b=Fn11462(m,(c+30)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d=b+20
f=c+1
if f!=0{goto f
}
g: *_i32(a,uint32(b)+16)=c
if c==0{goto h
}
i=c+d
s=int32(*_u8(a,uint32(i-1)))
if s==10{g=c
goto c
}
t=10
*_u8(a,uint32(i))=uint8(t)
u=0
*_u8(a,uint32(d+f))=uint8(u)
v= *_i32(a,uint32(b)+16)
j=v+1
*_i32(a,uint32(b)+16)=j
g=j
c:w= *_i32(a,uint32(l0))
x=Fn36659(m,w,d,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=base.B2i32(x==1)
z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{e=h
goto b
}
A= *_i32(a,uint32(b))
k=A-1
*_i32(a,uint32(b))=k
if k!=0{e=h
goto b
}
Fn11415(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=h
b:return e
d:n=Fn13648(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{e=0
goto b
}
goto e
a:return 0
f:r= *_i32(a,uint32(l1))
base.MemoryCopy(m,d,r+20,f)
goto g
h:g=0
goto c
}
func Fn5631(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,n,y,c,z,d,b,A,h,e,B,o,C,i,j,p int32
var q,r,f,s,g,t,D,k,u,v,E,F,l,G,H,I int32
var w,J int32
x= *_i32(a,uint32(l0)+28)
if x!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[41]))
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto e
}
l=b
f:if l==0{goto g
}
H= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,H+20,0,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
d:n=1
Fn11502(m,n,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
z=m.ExcPending
if z==0{return
}
a:return
h:w=Fn36671(m,u)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if w==0{goto i
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(w)
return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
B=int32(*_u8(a,uint32(b)+16))
if B&1!=0{goto j
}
r=e
k:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto k
}
g=s
b:t=g
l:if t==0{goto m
}
D= *_i32(a,uint32(d))
k=D
c:u= *_i32(a,uint32(k-12))
if u!=0{goto h
}
v=0
Fn13876(m,v,9048848,v)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
m:F= *(*int32)(unsafe.Add(a,_consts[41]))
l=F
goto f
j:o= *_i32(a,uint32(e)+312)
if o==0{goto n
}
C= *_i32(a,uint32(e)+328)
i=C
j=o-1
o:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto o
}
g=q
goto b
n:t=0
goto l
g:Fn11503(m,9,1,0,18,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
i: *_i32(a,uint32(l1)+8)=2
return
}
func Fn5759(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,d,n,o,c,p,q,r,s,e,t,f int32
var u,g,v,w,x int32
var y,h int64
_,_=q,w
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
k=Fn11538(m,j,8805266,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto a
}
d= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(d)+20)
o= *_i32(a,uint32(n))
c= *_i32(a,uint32(d-o))
if c==0{goto c
}
y= *_i64(a,uint32(b)+8)
h=y-1
if uint64(h)<=2{goto d
}
v= *(*int32)(unsafe.Add(a,_consts[43]))
w=Fn11991(m,v,0,9069198,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
a:m.G0=b+16
return
b:return
c:p= *(*int32)(unsafe.Add(a,_consts[42]))
q=Fn11991(m,p,0,8520894,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
d:switch base.I32_wrap_i64(h)-1{case 0:goto e
case 1:goto f
default:}
u=int32(*_u16(a,uint32(c)+268))
if u&96!=0{goto g
}
g=3
h: *_i32(a,uint32(l1)+8)=g
goto a
f:t=int32(*_u16(a,uint32(c)+268))
if t&32!=0{goto i
}
f=2
j: *_i32(a,uint32(l1)+8)=f
goto a
e:s=int32(*_u16(a,uint32(c)+268))
if s&64!=0{goto k
}
e=2
l: *_i32(a,uint32(l1)+8)=e
goto a
k:e=3
goto l
i:f=3
goto j
g:g=2
goto h
}
func Fn5812(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,r,f,g,h,s,i,j,k,l,t,u,n,o int32
var v,w,p,x,y,z,b,A,B,q,C,D int32
_,_=y,C
c= *_i32(a,uint32(l0)+28)
if 2<=uint32(c){goto d
}
g=0
if c==g{n=g
goto b
}
h=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==7{goto e
}
i=9
j=1
k=h
l=6
f:Fn11503(m,i,j,0,l,k)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
b:o= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(o)+20)
w= *_i32(a,uint32(v))
p= *_i32(a,uint32(o-w))
if p==0{goto g
}
b=p+24
A=int32(*_u8(a,uint32(b)+8))
if A!=0{goto h
}
B= *_i32(a,uint32(b)+16)
q=base.B2i32(B!=0)
i:if q!=0{goto j
}
c:return
e:u= *_i32(a,uint32(h))
n=u
goto b
d:d=1
e=0
Fn11502(m,e,d)
a=m.M
r=m.ExcPending
if r==0{f=0
i=d
j=e
k=f
l=f
goto f
}
a:return
g:x= *(*int32)(unsafe.Add(a,_consts[42]))
y=Fn11991(m,x,0,8521345,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
h:q=1
goto i
j:C=Fn5835(m,b,l1,n,9142785)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
goto c
}
func Fn5821(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var n,d,o,p,q,r,g,h,s,t,e,i,u,v,j,k int32
var w,x,b,y,z,l,A,B,f,C,D,E,c int32
n=m.G0
d=n-16
m.G0=d
o=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
p=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+16)
if l1==0{goto e
}
g= *_i32(a,uint32(l1)+16)
if g==4{goto f
}
e=g
g:if e==3{goto h
}
j=e
i:if j!=2{goto c
}
k=2
w=Fn13678(m,l1+20,k,8746113,k)
a=m.M
if w!=0{goto c
}
b=1
a: *_u8(a,uint32(d)+15)=uint8(b)
if l5==1{goto j
}
if r==13{goto k
}
l=p
l:if(l^-1|b)&1==0{c= -1
goto b
}
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A)+16)
if B!=13{goto d
}
m:f=0
*(*uint8)(unsafe.Add(a,_consts[46]))=uint8(b)
C=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if C!=1{c=f
goto b
}
D=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if D&8!=0{c=f
goto b
}
Fn13319(m,27992512,4411,d+15)
a=m.M
E=m.ExcPending
if E!=0{goto n
}
c=f
b:m.G0=d+16
return c
e:b=0
goto a
f:h=4
s=Fn13678(m,l1+20,h,8879606,h)
a=m.M
if s!=0{t= *_i32(a,uint32(l1)+16)
e=t
goto g
}
b=1
goto a
c:x=Fn37968(m,l1+20)
a=m.M
b=base.B2i32(x!=0)
goto a
h:i=3
u=Fn13678(m,l1+20,i,8578816,i)
a=m.M
if u!=0{v= *_i32(a,uint32(l1)+16)
j=v
goto i
}
b=1
goto a
d: *(*uint8)(unsafe.Add(a,_consts[49]))=uint8(b)
c=0
goto b
o: *(*uint8)(unsafe.Add(a,_consts[45]))=uint8(b)
goto d
j:y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+16)
if z!=13{goto o
}
*(*uint8)(unsafe.Add(a,_consts[44]))=uint8(b)
goto m
k:l=o
goto l
n:return 0
}
func Fn5925(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,f,r,g,s,c,t,h,u,v,i,j,k,l,w int32
var n,d,e,x int32
var o,y,p int64
q=m.G0
b=q-16
m.G0=b
f=1
r= *_i32(a,uint32(l0)+28)
if r!=f{goto d
}
c=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==4{goto e
}
h=1
u=Fn11526(m,c,b+8,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto f
}
i=h
j=c
k=9
g:l=0
Fn11503(m,k,i,l,l,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+16
return
c:n=0
d=m.Gophper.Process_id(m,int32(2),base.I32_wrap_i64(p),n)
a=m.M
if n<=d{goto h
}
*(*int32)(unsafe.Add(a,_consts[50]))=0-d
e= -1
i:if e<0{goto j
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
goto b
f:y= *_i64(a,uint32(b)+8)
p=y
goto c
d:g=1
Fn11502(m,g,g)
a=m.M
s=m.ExcPending
if s==0{i=0
j=0
k=f
goto g
}
a:return
e:o= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=o
p=o
goto c
h:e=d
goto i
j: *_i32(a,uint32(l1)+8)=2
x= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[51]))=x
goto b
}
func Fn6527(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var at,au,J,av,f,q,K,h,r,aw,s,L,i,ax,N,t int32
var c,b,u,j,ay,O,g,P,d,az,Q,R,k,S,v,w int32
var aA,aB,T,l,U,aC,x,V,W,X,Y,y,aD,Z,aE,aa int32
var n,ab,z,A,aF,aG,ac,o,ad,aH,B,ae,af,ag,ah,C int32
var aI,ai,aJ,aj,ak,D,al,E,F,aK,am,p,an,ao,G,aL int32
var aM,H,ap,aq,I,aN,ar,aO,e,aP,aQ,aR,aS,aT,as,aU int32
at=int32(*_u8(a,uint32(l1)+8))
if at==6{goto h
}
J=Fn13655(m,l1)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
f=J
q=J
i:K=q+20
h= *_i32(a,uint32(q)+16)
r= *_i32(a,uint32(l2)+136)
if r==0{goto j
}
aw= *_i32(a,uint32(r)+16)
s=aw+h
L=1
i=Fn11470(m,s+L,L)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
N= *_i32(a,uint32(l2)+136)
t= *_i32(a,uint32(N)+16)
if t!=0{goto k
}
l:if h==0{c=i
b=s
goto e
}
base.MemoryCopy(m,i+t,K,h)
c=i
b=s
e:if l3!=0{goto m
}
n:Fn6484(m,l0,c,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if r!=0{goto o
}
f:if f==0{goto d
}
aS=int32(*_u8(a,uint32(f)+4))
if aS&64!=0{goto d
}
aT= *_i32(a,uint32(f))
as=aT-1
*_i32(a,uint32(f))=as
if as!=0{goto d
}
Fn11415(m,f)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
d:return
h:au= *_i32(a,uint32(l1))
f=0
q=au
goto i
b:return
j:c=K
b=h
goto e
k:base.MemoryCopy(m,i,N+20,t)
goto l
m:u=0
if b<=u{g=u
goto g
}
j=u
p:ay=int32(*_u8(a,uint32(c+j)))
if ay==123{g=j
goto g
}
O=j+1
if b!=O{j=O
goto p
}
q:if b<=0{goto r
}
R=0
if b!=1{goto s
}
Y=c
y=R
t:aD=int32(*_u8(a,uint32(Y)))
Z=8
aE=int32(*_u16(a,uint32((aD^int32(uint32(y&65280)>>(uint(Z)%32)))<<1)+uint32(_consts[52])))
e=aE^y<<(uint(Z)%32)
a:aP=e&16383
*_u16(a,uint32(l3))=uint16(aP)
goto n
u:if d<=0{goto v
}
aj=c+g
ak=0
if d!=1{goto w
}
aq=aj
I=ak
x:aN=int32(*_u8(a,uint32(aq)+1))
ar=8
aO=int32(*_u16(a,uint32((aN^int32(uint32(I&65280)>>(uint(ar)%32)))<<1)+uint32(_consts[52])))
e=aO^I<<(uint(ar)%32)
goto a
c:if b<=0{goto y
}
aa=0
if b!=1{goto z
}
ah=c
C=aa
A:aI=int32(*_u8(a,uint32(ah)))
ai=8
aJ=int32(*_u16(a,uint32((aI^int32(uint32(C&65280)>>(uint(ai)%32)))<<1)+uint32(_consts[52])))
e=aJ^C<<(uint(ai)%32)
goto a
B:if g^-1+b==d{goto c
}
if d!=0{goto u
}
goto c
g:if b==g{goto q
}
P=g+1
if b<=P{goto c
}
d=0
C:az=int32(*_u8(a,uint32(d+(c+P))))
if az==125{goto B
}
Q=d+1
if g^-1+b!=Q{d=Q
goto C
}
goto c
r:e=0
goto a
s:k=c
S=b&2147483646
v=R
D:w=1
aA=int32(*_u8(a,uint32(k+w)))
aB=int32(*_u8(a,uint32(k)))
T=65280
l=8
U=int32(*_u16(a,uint32((aB^int32(uint32(v&T)>>(uint(l)%32)))<<(uint(w)%32))+uint32(_consts[52])))
aC=int32(*_u16(a,uint32((aA^int32(uint32((U^v<<(uint(l)%32))&T)>>(uint(l)%32)))<<(uint(w)%32))+uint32(_consts[52])))
x=aC^U<<(uint(l)%32)
V=2
W=k+V
X=S-V
if X!=0{k=W
S=X
v=x
goto D
}
if b&1==0{e=x
goto a
}
Y=W
y=x
goto t
y:e=0
goto a
z:n=c
ab=b&2147483646
z=aa
E:A=1
aF=int32(*_u8(a,uint32(n+A)))
aG=int32(*_u8(a,uint32(n)))
ac=65280
o=8
ad=int32(*_u16(a,uint32((aG^int32(uint32(z&ac)>>(uint(o)%32)))<<(uint(A)%32))+uint32(_consts[52])))
aH=int32(*_u16(a,uint32((aF^int32(uint32((ad^z<<(uint(o)%32))&ac)>>(uint(o)%32)))<<(uint(A)%32))+uint32(_consts[52])))
B=aH^ad<<(uint(o)%32)
ae=2
af=n+ae
ag=ab-ae
if ag!=0{n=af
ab=ag
z=B
goto E
}
if b&1==0{e=B
goto a
}
ah=af
C=B
goto A
v:e=0
goto a
w:D=aj
al=d&2147483646
E=ak
F:F=1
aK=int32(*_u8(a,uint32(D+F)))
am=65280
p=8
an=int32(*_u16(a,uint32((aK^int32(uint32(E&am)>>(uint(p)%32)))<<(uint(F)%32))+uint32(_consts[52])))
ao=2
G=D+ao
aL=int32(*_u8(a,uint32(G)))
aM=int32(*_u16(a,uint32((int32(uint32((an^E<<(uint(p)%32))&am)>>(uint(p)%32))^aL)<<(uint(F)%32))+uint32(_consts[52])))
H=aM^an<<(uint(p)%32)
ap=al-ao
if ap!=0{D=G
al=ap
E=H
goto F
}
if d&1==0{e=H
goto a
}
aq=G
I=H
goto x
o:Fn11415(m,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
goto f
goto f
}
func Fn6611(m*base.Module,l0 int32,l1 int64){a:=m.M
var j,b,k,c,f,l,g,n,d,o,e,p,h,q,i int32
j=m.G0
b=j-48
m.G0=b
k=int32(*_u8(a,uint32(l0)+8))
if k!=6{goto a
}
c= *_i32(a,uint32(l0))
f= *_i32(a,uint32(c)+4)
if f&64!=0{goto a
}
l= *_i32(a,uint32(c))
g=l-1
*_i32(a,uint32(c))=g
if g!=0{goto a
}
if f&128!=0{goto c
}
Fn11415(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
a:if l1<0{goto d
}
*_i64(a,uint32(l0))=l1
i=4
e: *_i32(a,uint32(l0)+8)=i
m.G0=b+48
return
c:Fn38023(m,c)
a=m.M
goto a
b:return
d: *_i64(a,uint32(b))=l1
d=Fn11088(m,b+16,21,8442292,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
e=Fn11462(m,(d+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
h=e+20
if d!=0{goto f
}
g: *_i32(a,uint32(l0))=e
q=0
*_u8(a,uint32(d+h))=uint8(q)
i=262
goto e
f:base.MemoryCopy(m,h,b+16,d)
goto g
}
func Fn6638(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,e,b,n,o,p,f,q,r,g,s,t,c,u,v,w int32
var h,d,i,x,j,y,z,k,A int32
l=m.G0
e=16
b=l-e
m.G0=b
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+12
if o==8{goto d
}
f=0
e:q=Fn11539(m,n,f,9242667,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
g= *_i32(a,uint32(b)+12)
s=int32(*_u8(a,uint32(g)+8))
if s!=8{goto b
}
t= *_i32(a,uint32(g))
c= *_i32(a,uint32(t-8))
if c==0{goto b
}
u=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=u
w= *_i32(a,uint32(c))
if w<=0{goto c
}
h=0
d=h
i=h
f:x= *_i32(a,uint32(c)+4)
j= *_i32(a,uint32(x+d))
y= *_i32(a,uint32(j)+16)
Fn11572(m,l1,j+20,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=i+1
A= *_i32(a,uint32(c))
if k<A{d=d+4
i=k
goto f
}
c:m.G0=b+16
return
b: *_i32(a,uint32(l1)+8)=2
goto c
d:f=l0+e
goto e
a:return
}
func Fn6954(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{b:=m.M
var c,h int64
var a,i,j,k,e,l,n,f,g,o,p,q,r,s,d int32
c=l3
a=Fn11470(m,1,40)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=l1
switch l1-36{case 0:goto d
default:case 6:goto e
case 7:goto f
case 9:d=a
goto b
case 22:goto g
}
Fn6952(m,a,1)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
c:d=0
b:return d
a:return 0
e: *(*int64)(unsafe.Add(b,uint32(a)+24))=c
if c<=0{d=a
goto b
}
f=base.I32_wrap_i64(c)
g=Fn11470(m,f,4)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+32))=g
p=Fn6955(m,l0,f,g,base.B2i32(l2!=0))
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if 0<=p{d=a
goto b
}
Fn6952(m,a,1)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
d: *(*int64)(unsafe.Add(b,uint32(a)+8))=c
e=Fn6495(m,l0,base.I32_wrap_i64(c))
b=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=e
h= *(*int64)(unsafe.Add(b,uint32(a)+8))
if h== -1{d=a
goto b
}
if e!=0{d=a
goto b
}
Fn6952(m,a,1)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
goto c
f:if l2==0{d=a
goto b
}
j=Fn11472(m,l2,base.I32_wrap_i64(c))
b=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int32)(unsafe.Add(b,uint32(a)+16))=j
return a
g: *(*uint32)(unsafe.Add(b,uint32(a)+4))=uint32(c)
return a
}
func Fn6957(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,e,c,n,o,p,q,r,s,f,t,u,g,v,w,x int32
var y,z,h,i,A,B,d,C,j,D,E,F,k,b int32
l=m.G0
e=l-1024
m.G0=e
c= -1
if l0==0{b=c
goto a
}
n=Fn6590(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{b=c
goto a
}
p= *_i32(a,uint32(l0))
if p==0{b=c
goto a
}
q=Fn6486(m,l0,0,1)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q!=0{b=c
goto a
}
s= *_i32(a,uint32(l0))
f=Fn11217(m,s,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if 0<f{goto c
}
d:if f!=l2{b=c
goto a
}
g=1
v=Fn6486(m,l0,g,g)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!=0{b=c
goto a
}
x= *_i32(a,uint32(l0))
y=Fn11218(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
h=255
i=y&h
if i==h{b=c
goto a
}
A= *_i32(a,uint32(l0)+196)
*_i32(a,uint32(l0)+196)=A+1
if i!=43{b=c
goto a
}
B=m.G0
d=B-16
m.G0=d
C= *_i32(a,uint32(l0))
j=Fn11221(m,C,e,1024,d+12)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if j!=0{goto e
}
f:m.G0=d+16
if j!=0{goto g
}
k= -1
h:b=k
a:m.G0=e+1024
return b
b:return 0
c:u= *_i32(a,uint32(l0)+192)
*_i32(a,uint32(l0)+192)=u+f
goto d
e:E= *_i32(a,uint32(l0)+196)
F= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0)+196)=E+F
goto f
g:k=0
goto h
}
func Fn6989(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,e,i,j,k,l,n,o,p,c,q,d,r,f,s int32
var t,u,v,w int32
var g,x,y int64
_=v
h=m.G0
b=h-16
m.G0=b
e= *_i32(a,uint32(l2)+uint32(_consts[54]))
i= *_i32(a,uint32(l2))
j=int32(*_u8(a,uint32(i)+186))
*_u8(a,uint32(e)+186)=uint8(j)
g=0
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
k=int32(*_i8(a,uint32(l2)+uint32(_consts[55])))
x= *_i64(a,uint32(l2)+uint32(_consts[56]))
l=Fn6546(m,b,e,k,x,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<0{goto c
}
d:o= *_i32(a,uint32(l2))
p=int32(*_u16(a,uint32(o)+148))
if p!=1{goto e
}
u= *_i32(a,uint32(l2)+uint32(_consts[57]))
v=Fn13301(m,u,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(b)+8)=2
goto d
e:c= *_i32(a,uint32(b))
q=int32(*_u8(a,uint32(b)+8))
if q!=10{goto f
}
d= *_i32(a,uint32(c)+8)
r= *_i32(a,uint32(c)+12)
f= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1)+4)=r
*_i32(a,uint32(l1))=d
if f&65280!=0{goto g
}
h:Fn13803(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:y= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=y
*_i32(a,uint32(l1))=c
goto b
g:s= *_i32(a,uint32(d))
*_i32(a,uint32(d))=s+1
goto h
}
func Fn7008(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,b,h,i,d,j,k,l,n,o,p,q,r,c,s,e int32
var t,f,u,v,w,x,y int32
var z int64
_=x
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l2)+uint32(_consts[54]))
i= *_i32(a,uint32(l2)+uint32(_consts[56]))
d=Fn6495(m,h,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d==0{goto c
}
Fn6537(m,d,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn11415(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l2))
r=int32(*_u16(a,uint32(q)+148))
if r!=1{goto d
}
w= *_i32(a,uint32(l2)+uint32(_consts[57]))
x=Fn13301(m,w,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+16
return
a:return
c:k= *_i32(a,uint32(l2))
l=int32(*_u16(a,uint32(k)+148))
if l!=1{goto e
}
Fn11567(m,l2+81960,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=2
goto b
d:c= *_i32(a,uint32(b))
s=int32(*_u8(a,uint32(b)+8))
if s!=10{goto f
}
e= *_i32(a,uint32(c)+8)
t= *_i32(a,uint32(c)+12)
f= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1)+4)=t
*_i32(a,uint32(l1))=e
if f&65280!=0{goto g
}
h:Fn13803(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f:z= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=z
*_i32(a,uint32(l1))=c
goto b
g:u= *_i32(a,uint32(e))
*_i32(a,uint32(e))=u+1
goto h
}
func Fn7163(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,d,b,e,n,o,f,p,q,g,r,s,t,u,v int32
var w,c,x,h,i,j,y,z int32
k= *_i32(a,uint32(l0)+28)
if k!=0{goto c
}
d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-16))
if b==0{goto d
}
q=int32(*_u8(a,uint32(d)+40))
if q==0{goto e
}
s=int32(*_u8(a,uint32(b)+8))
if s==11{goto f
}
g:c= *_i32(a,uint32(b))
x= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=h
*_i32(a,uint32(l1)+4)=x
*_i32(a,uint32(l1))=c
if h&65280==0{goto b
}
i= *_i32(a,uint32(c)+4)
if i&15!=8{goto h
}
j=0
i:if j==0{goto j
}
Fn13807(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:return
c:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
d:e= *(*int32)(unsafe.Add(a,_consts[20]))
if e!=0{goto k
}
l:f=0
Fn13876(m,f,8521472,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
k:n= *_i32(a,uint32(e)+16)
o= *(*int32)(unsafe.Add(a,_consts[58]))
if n==o{goto b
}
goto l
e:g=0
Fn13876(m,g,8726406,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
f:t= *_i32(a,uint32(d)+32)
u= *_i32(a,uint32(b)+24)
v=Fn11542(m,b,t,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
goto g
h:j=i&128
goto i
j:y= *_i32(a,uint32(c))
*_i32(a,uint32(c))=y+1
return
}
func Fn7261(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,e,f,g,q,r,h,s,i,j,b,t,k,u,v int32
var w,d,l,c,x,y,n int32
_=v
o= *_i32(a,uint32(l0)+28)
if o!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-16))
if f==0{goto c
}
i= *_i32(a,uint32(f))
if i!=0{goto d
}
j=e-12
e:b= *_i32(a,uint32(j))
t= *_i32(a,uint32(b)+16)
if t&268435456!=0{goto f
}
k=27996664
g:u= *_i32(a,uint32(k))
v=Fn11547(m,l1,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d= *_i32(a,uint32(l1))
*_i32(a,uint32(d-8))=0
*_i32(a,uint32(d-16))=b
*_i32(a,uint32(d-12))=b
l= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l)+32)=c
x=int32(*_u8(a,uint32(c)+4))
if x&64!=0{goto h
}
y= *_i32(a,uint32(c))
*_i32(a,uint32(c))=y+1
n=262
i: *_i32(a,uint32(l)+40)=n
j:return
b:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{return
}
a:return
c:g= *(*int32)(unsafe.Add(a,_consts[20]))
if g!=0{goto k
}
l:h=0
Fn13876(m,h,8521472,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
k:q= *_i32(a,uint32(g)+16)
r= *(*int32)(unsafe.Add(a,_consts[58]))
if q==r{goto j
}
goto l
d:j=i+20
goto e
f:k=27996660
goto g
h:n=6
goto i
}
func Fn7344(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,c,o,d,e,p,q,f,r,s,t int32
var u,v,g,w,h int32
var x int64
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
k=Fn11538(m,j,9223099,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[59]))
if n!=2{goto c
}
d= *(*int32)(unsafe.Add(a,_consts[60]))
if d==0{goto d
}
q=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if q==0{goto e
}
s= *_i32(a,uint32(b)+8)
x= *(*int64)(unsafe.Add(a,_consts[62]))
t= *_i32(a,uint32(d)+12)
u=m.T0[t].(func(*base.Module,int32,int32,int32,int64)int32)(m,27996956,s,b+12,x)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto f
}
g= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1))=g
w= *_i32(a,uint32(g)+4)
if w&64!=0{goto g
}
h=262
h: *_i32(a,uint32(l1)+8)=h
b:m.G0=b+16
return
a:return
c:c=0
Fn13876(m,c,8875370,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d:e=0
Fn13876(m,e,8664051,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:f=0
Fn10898(m,f,2,8761821,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
g:h=6
goto h
}
func Fn7432(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,b,v,e,f,w,g,h,i,j,k,x,y,z,A,B int32
var l,C,D,E,n,F,G,d,o,p,q,r,s,H,I,J int32
var K,L,t,N,c int32
var O int64
_=O
u=m.G0
b=u-32
m.G0=b
Fn7430(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e= -1
f= *_i32(a,uint32(l0)+20)
if f<0{c=e
goto b
}
w=Fn14069(m,f,0)
a=m.M
if w!=0{goto c
}
l=0
C= *_i32(a,uint32(l0)+20)
O=Fn14067(m,C,0,l)
a=m.M
D= *_i32(a,uint32(l0)+20)
E= *_i32(a,uint32(l2)+16)
n=Fn14037(m,D,l2+20,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l2)+16)
if n==G{c=l
goto b
}
d= -1
if n==d{goto d
}
t=0
Fn10898(m,t,2,9027977,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=d
b:m.G0=b+32
return c
a:return 0
c:g= *(*int32)(unsafe.Add(a,_consts[50]))
h= *(*int32)(unsafe.Add(a,_consts[63]))
if h==0{goto e
}
j=h
f:if uint32(g)<=76{goto g
}
k=0
h:x=int32(*_u16(a,uint32(k<<1)+uint32(_consts[64])))
y= *_i32(a,uint32(j)+20)
z=Fn37851(m,x+26781896,y)
a=m.M
*_i32(a,uint32(b)+16)=z
A= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(b)+20)=A
Fn10898(m,0,2,9536720,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=e
goto b
e:i=28255024
*(*int32)(unsafe.Add(a,_consts[63]))=i
j=i
goto f
g:k=g
goto h
d:o= *(*int32)(unsafe.Add(a,_consts[50]))
p= *(*int32)(unsafe.Add(a,_consts[63]))
if p==0{goto i
}
r=p
j:if uint32(o)<=76{goto k
}
s=0
l:H=int32(*_u16(a,uint32(s<<1)+uint32(_consts[64])))
I= *_i32(a,uint32(r)+20)
J=Fn37851(m,H+26781896,I)
a=m.M
*_i32(a,uint32(b))=J
K= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(b)+4)=K
Fn10898(m,0,2,9536468,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=d
goto b
i:q=28255024
*(*int32)(unsafe.Add(a,_consts[63]))=q
r=q
goto j
k:s=o
goto l
}
func Fn7445(m*base.Module,l0 int32,l1 int64,l2 int32)int64{a:=m.M
var f,b,g,c,h,e,i,j,k,l,n,o,p,q int32
var r,d,s int64
f=m.G0
b=f-32
m.G0=b
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=l1
g=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if g==1{goto d
}
e=1
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(e)
i=Fn12020(m,0,27997128,b,e,b+16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto e
}
l=int32(*_u8(a,uint32(b)+8))
if l!=0{goto b
}
*_i32(a,uint32(b)+8)=1
b:n=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(n)
f:Fn13803(m,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+8))
switch p-3{case 0:d=1
goto c
case 1:goto g
default:}
d= -1
c: *_i64(a,uint32(l2))=d
Fn13803(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
s= *_i64(a,uint32(l2))
m.G0=b+32
return s
d:c=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(c)
*_i32(a,uint32(b)+8)=c
Fn10898(m,c,2,8662288,c)
a=m.M
h=m.ExcPending
if h==0{goto f
}
a:return 0
e:Fn13803(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
g:r= *_i64(a,uint32(b))
d=r
goto c
}
func Fn7447(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,i,j,d,k,c,l,e,n,o,p,q,r,s int32
var t,u,v,f int32
g=m.G0
b=g-32
m.G0=b
h=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if h!=0{goto c
}
f=0
d:m.G0=b+32
return f
c: *_i32(a,uint32(b)+16)=l1
i=int32(*_u8(a,uint32(l1)+4))
if i&64!=0{goto e
}
j= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=j+1
d=262
f: *_i32(a,uint32(b)+24)=d
k=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if k==1{goto g
}
e=1
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(e)
n=Fn12020(m,0,27997160,b,e,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto h
}
q=int32(*_u8(a,uint32(b)+8))
if q!=0{goto b
}
*_i32(a,uint32(b)+8)=1
b:r=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(r)
i:Fn13803(m,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn7440(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn13803(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=t
goto d
e:d=6
goto f
g:c=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(c)
*_i32(a,uint32(b)+8)=c
Fn10898(m,c,2,8662288,c)
a=m.M
l=m.ExcPending
if l==0{goto i
}
a:return 0
h:Fn13803(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
}
func Fn7492(m*base.Module,l0 int32){a:=m.M
var i,j,b,d,k,e,l,c,f,n,g,o,p,q,r,h int32
var s int32
i=int32(*_u8(a,uint32(l0)+40))
if i!=0{goto d
}
e:b= *_i32(a,uint32(l0)+16)
if b!=0{goto f
}
g:c= *_i32(a,uint32(l0)+20)
if c!=0{goto h
}
i:p=int32(*_u8(a,uint32(l0)+56))
if p!=0{goto j
}
k:Fn448(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
h= *_i32(a,uint32(l0)+12)
if h!=0{goto l
}
m:return
d:Fn13803(m,l0+32)
a=m.M
j=m.ExcPending
if j==0{*_i32(a,uint32(l0)+40)=0
goto e
}
a:return
f:d= *_i32(a,uint32(b)+4)
if d&64!=0{goto b
}
k= *_i32(a,uint32(b))
e=k-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
if d&128!=0{goto n
}
Fn11415(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b: *_i32(a,uint32(l0)+16)=0
goto g
n:Fn38023(m,b)
a=m.M
goto b
h:f= *_i32(a,uint32(c)+4)
if f&64!=0{goto c
}
n= *_i32(a,uint32(c))
g=n-1
*_i32(a,uint32(c))=g
if g!=0{goto c
}
if f&128!=0{goto o
}
Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c: *_i32(a,uint32(l0)+20)=0
goto i
o:Fn38023(m,c)
a=m.M
goto c
j:Fn13803(m,l0+48)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+56)=0
goto k
l:Fn16180(m,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
goto m
}
func Fn7621(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,i,j,d,k,l,e,n,o,p,q,r int32
var f,c,s,g int64
h=m.G0
b=h-32
m.G0=b
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=0
i=int32(*_i8(a,uint32(l0)))
if i<=57{goto d
}
e:e=0
*(*int32)(unsafe.Add(a,_consts[50]))=e
f=Fn37979(m,l0,e,10)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i64(a,uint32(b)+24)=f
o= *_i32(a,uint32(b)+20)
if o==0{goto f
}
g: *_i32(a,uint32(b)+16)=l1
Fn13870(m,1,8961133,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:c= *_i64(a,uint32(b)+24)
if 18446744069414584320<=uint64(c-2147483648){goto h
}
c: *_i32(a,uint32(b))=l1
Fn13870(m,1,8961133,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i64(a,uint32(b)+24)
g=s
i:m.G0=b+32
return base.I32_wrap_i64(g)
d:j=Fn37997(m,l0)
a=m.M
d=0
k=Fn13637(m,l0,j,b+24,d,1,b+20,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==4{goto b
}
goto e
a:return 0
f:p= *(*int32)(unsafe.Add(a,_consts[50]))
if p!=68{goto b
}
if f==0{goto b
}
goto g
h:if(l2^1)&base.B2i32(c<0)==0{g=c
goto i
}
goto c
goto c
}
func Fn7671(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,f,j,k,g,l,h,n,o,p,q,c,e,r,s int32
var t,i,u,v int32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b))
if d!=0{goto f
}
h= *_i32(a,uint32(b)+4)
if h==0{goto b
}
Fn13313(m,h)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l1==0{goto c
}
g:o= *_i32(a,uint32(b)+4)
Fn38023(m,o)
a=m.M
b:c= *_i32(a,uint32(b)+8)
if c!=0{goto h
}
if l1==0{goto d
}
Fn38023(m,b)
a=m.M
return
c:p= *_i32(a,uint32(b)+4)
Fn11415(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
f:if l1!=0{goto i
}
Fn11415(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g= *_i32(a,uint32(b)+4)
if g==0{goto b
}
Fn13313(m,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto c
i:Fn38023(m,d)
a=m.M
f= *_i32(a,uint32(b)+4)
if f==0{goto b
}
Fn13313(m,f)
a=m.M
j=m.ExcPending
if j==0{goto g
}
a:return
d:Fn11415(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
if l1==0{i=c
goto e
}
Fn38023(m,c)
a=m.M
Fn38023(m,b)
a=m.M
return
e:Fn11415(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto d
k:Fn11415(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+8)
i=t
goto e
j:if l1==0{goto k
}
Fn38023(m,e)
a=m.M
r= *_i32(a,uint32(b)+8)
Fn38023(m,r)
a=m.M
Fn38023(m,b)
a=m.M
return
}
func Fn7676(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,s,f,t,g,u,v,w,p,h,q,x,y,z,i,j int32
var A,k,B,r,C,l,D,d,c,E,F,G,n,o,e,H int32
_,_=u,E
b= *_i32(a,uint32(l1))
if l0!=0{goto d
}
if b==0{goto e
}
r=0
C= *_i32(a,uint32(b)+16)
l=C+1
D= *_i32(a,uint32(l1)+4)
if uint32(l)<uint32(D){n=r
o=b
e=l
goto c
}
d=r
c=l
a:E=Fn13743(m,l1,c,0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G= *_i32(a,uint32(l1))
n=d
o=G
e=c
c: *_u8(a,uint32(o+e+19))=uint8(n)
H= *_i32(a,uint32(l1))
*_i32(a,uint32(H)+16)=e
return
d:if b==0{goto f
}
s= *_i32(a,uint32(b)+16)
f=s+1
t= *_i32(a,uint32(l1)+4)
if uint32(f)<uint32(t){p=b
h=f
goto g
}
g=f
h:u=Fn13743(m,l1,g,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *_i32(a,uint32(l1))
p=w
h=g
g:q=1
*_u8(a,uint32(p+h+19))=uint8(q)
x= *_i32(a,uint32(l1))
*_i32(a,uint32(x)+16)=h
y= *_i32(a,uint32(l0))
Fn7647(m,y,l1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
i=int32(*_u8(a,uint32(l0)+4))
j= *_i32(a,uint32(l1))
if j==0{d=i
c=q
goto a
}
A= *_i32(a,uint32(j)+16)
k=A+1
B= *_i32(a,uint32(l1)+4)
if uint32(B)<=uint32(k){d=i
c=k
goto a
}
n=i
o=j
e=k
goto c
f:g=1
goto h
b:return
e:d=0
c=1
goto a
}
func Fn7826(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,l,n,b,e,o,f,g,p,d,c,h,q,r,s,t int32
var u,v,w,i,j int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-48
m.G0=b
e= *_i32(a,uint32(l0))
o= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+12)=b+16
f= *_i32(a,uint32(e)+20)
if f==0{goto b
}
g=l3+72
p= *_i32(a,uint32(e)+16)
d=p
c=1
h=f
d:q=int32(*_u8(a,uint32(d+8)))
if q!=0{goto e
}
i=c
f:j=h-1
if j!=0{d=d+(32-o<<2&16)
c=i
h=j
goto d
}
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(b))=c
r=Fn11088(m,b+16,20,8444882,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if 20<=uint32(r){goto g
}
h:Fn13516(m,g,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
m.T0[l1].(func(*base.Module,int32,int32,int32,int32))(m,d,c,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn13519(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l3)+56)
if w!=0{goto b
}
i=c+1
goto f
a:return
g: *_i64(a,uint32(b)+16)=32772479204551781
goto h
}
func Fn7934(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,n,e,o,p,q,d,c,r,f,s int32
var t,u,v,w,g int32
_=p
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
j=Fn11538(m,i,8635180,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto c
}
e= *_i32(a,uint32(b)+8)
if 2147483635<=uint32(e){goto d
}
d=e<<1
c=Fn11462(m,(d+28)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
s= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(b)+8)
Fn37029(m,f,d|1,s,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1))=c
v=0
*_u8(a,uint32(d+f))=uint8(v)
w= *_i32(a,uint32(c)+4)
if w&64!=0{goto e
}
g=262
f: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[20]))
Fn7880(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
d:o= *(*int32)(unsafe.Add(a,_consts[67]))
p=Fn11970(m,o,8435638,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e:g=6
goto f
}
func Fn8075(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,y,b,z,A,B,k,C,D,d,E,F,G,l,H,h int32
var I,J,K,n,L,e,c,N,o,O,i,j,p,q,r,f int32
var s,g,t,u,P,v,Q,w int32
x= *_i32(a,uint32(l0)+28)
if x!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(b)+12)
if 1073741824<=uint32(z){goto e
}
k= *_i32(a,uint32(b)+24)
if k!=0{d=k
goto c
}
C=Fn13538(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=C
c:E=int32(*_u8(a,uint32(b-29)))
if E&1!=0{goto f
}
l=b-56
H= *_i32(a,uint32(d)+24)
h=Fn13257(m,H+1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn13322(m,h,d,1836)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=int32(*_u8(a,uint32(b-47)))
if K!=0{goto g
}
h:e= *_i32(a,uint32(b)+16)
c= *(*int32)(unsafe.Add(a,_consts[68]))
if e!=c{goto i
}
v=c
j:Fn8291(m,v,8965781,7,h,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
w=h
k: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=w
return
d:Fn11501(m)
a=m.M
y=m.ExcPending
if y==0{return
}
a:return
e:A=Fn13497(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=A
goto c
f:F=Fn13279(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
w=F
goto k
g:n= *_i32(a,uint32(l))
L= *_i32(a,uint32(n))
*_i32(a,uint32(n))=L+1
goto h
i:N=int32(*_u8(a,uint32(c)+16))
if N&1!=0{goto l
}
r=e
m:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==c)
if f==c{g=s
goto b
}
if f!=0{r=f
goto m
}
g=s
b:t=g
n:if t&1!=0{goto o
}
u=27999036
p:P= *_i32(a,uint32(u))
v=P
goto j
l:o= *_i32(a,uint32(e)+312)
if o==0{goto q
}
O= *_i32(a,uint32(e)+328)
i=O
j=o-1
r:p= *_i32(a,uint32(i))
q=base.B2i32(p==c)
if p==c{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto r
}
g=q
goto b
q:t=0
goto n
o:u=27999032
goto p
}
func Fn8172(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,n,c,g,d,o,p,q,r,s,h,t,u,v,f,w int32
var b int32
var i,j,k,l int64
e=Fn8178(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
i= *_i64(a,uint32(l1)+24)
if i&4==0{b=e
goto a
}
if e!=0{b=e
goto a
}
j=i
e:c= *_i32(a,uint32(l1)+72)
g= *_i32(a,uint32(c)+16)
if g==0{goto c
}
d=0
k=9
if j&k!=k{b=d
goto a
}
switch g-1{case 0:goto f
case 1:goto g
default:b=d
}
a:return b
b:return 0
h:b=f
goto a
c:r=int32(*_u8(a,uint32(c)+4))
if r&64!=0{goto d
}
s= *_i32(a,uint32(c))
h=s-1
*_i32(a,uint32(c))=h
if h!=0{goto d
}
Fn11415(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
d: *_i32(a,uint32(l1)+72)=0
u=int32(*_u8(a,uint32(l1)+64))
if u!=0{goto i
}
j:f=Fn8178(m,l0,l1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
l= *_i64(a,uint32(l1)+24)
if l&4==0{b=f
goto a
}
if f==0{j=l
goto e
}
goto h
f:q=int32(*_u8(a,uint32(c)+20))
if q!=10{b=d
goto a
}
goto c
g:o=int32(*_u8(a,uint32(c)+20))
if o!=13{b=d
goto a
}
p=int32(*_u8(a,uint32(c)+21))
if p==10{goto c
}
b=d
goto a
i:Fn13803(m,l1+56)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(l1)+64)=0
goto j
}
func Fn8363(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,o,e,c,f,p,g,q,d,r,s int32
var t int32
var h int64
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+24
l=Fn11538(m,k,9204983,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto c
}
h= *_i64(a,uint32(b)+24)
if 6<=uint64(h){goto d
}
e=j-32
c= *_i32(a,uint32(e+base.I32_wrap_i64(h)<<2))
f= *_i32(a,uint32(c)+4)
if f&64!=0{goto b
}
p= *_i32(a,uint32(c))
g=p-1
*_i32(a,uint32(c))=g
if g!=0{goto b
}
if f&128!=0{goto e
}
Fn11415(m,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:d= *_i32(a,uint32(b)+20)
r=int32(*_u8(a,uint32(d)+4))
if r&64==0{goto f
}
g:t= *_i32(a,uint32(b)+24)
*_i32(a,uint32(e+t<<2))=d
c:m.G0=b+32
return
a:return
d:Fn11511(m,1,8494484,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
e:Fn38023(m,c)
a=m.M
goto b
f:s= *_i32(a,uint32(d))
*_i32(a,uint32(d))=s+1
goto g
}
func Fn8446(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,j,c,k,b,l,n,o,d,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,e,f,F int32
var G int64
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0))
c= *_i32(a,uint32(j)+16)
k= *_i32(a,uint32(c)+296)
b=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,c,l0,0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[20]))
if n==0{goto e
}
if b!=0{goto a
}
f= -1
f:F=m.G0
m.G0=F+32
return f
d:base.Wasm_trap_unreachable()
for{}
b:return 0
a:Fn13460(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *(*int32)(unsafe.Add(a,_consts[20]))
if E!=0{goto g
}
e=0
h:f=e
goto f
e: *_i64(a,uint32(b)+72)=0
o= *_i32(a,uint32(b)+64)
d= *_i32(a,uint32(o)+20)
if d!=0{goto i
}
c:r= *_i32(a,uint32(b)+64)
s= *_i32(a,uint32(r)+4)
t=m.T0[s].(func(*base.Module,int32)int32)(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[20]))
if v!=0{goto a
}
w=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,b,l2)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==2{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[20]))
if y!=0{goto a
}
G= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+72)=G+1
z= *_i32(a,uint32(b)+64)
A= *_i32(a,uint32(z)+16)
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *(*int32)(unsafe.Add(a,_consts[20]))
if C==0{goto c
}
goto a
i:m.T0[d].(func(*base.Module,int32))(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q= *(*int32)(unsafe.Add(a,_consts[20]))
if q!=0{goto a
}
goto c
g:e= -1
goto h
}
func Fn8479(m*base.Module,l0 int32,l1 int32){a:=m.M
var aw,e,ax,u,ay,az,aA,ab,n,aB,ac,b,f,o,aC,aD int32
var x,y,aE,ad,aF,z,A,aG,ae,B,p,q,g,aH,af,aI int32
var C,D,aJ,ag,aK,E,F,aL,ah,v,ai,h,G,aj,aM,aN int32
var aO,aP,aQ,c,i,aR,ak,aS,H,I,aT,al,aU,J,K,aV int32
var am,d,an,aW,aX,L,N,aY,ao,O,P,aZ,ap,j,r,s int32
var k,a0,aq,a1,Q,R,a2,ar,a3,S,T,a4,as,w,at,l int32
var U,V,t,a5,a6,W,X,a7,au,a8,Y,Z,a9,av,aa int32
var ba int64
aw=m.G0
e=aw-16
m.G0=e
ax= *_i32(a,uint32(l0)+28)
u= *_i32(a,uint32(l0)+16)
ay= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(e)+4)=ay
*_i32(a,uint32(e))=e+12
az=Fn11538(m,ax,9242667,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto g
}
if az== -1{goto h
}
ab=88
n=u-ab
aB= *_i32(a,uint32(e)+12)
ac= *_i32(a,uint32(aB))
b=ac-ab
f=ac-56
o= *_i32(a,uint32(b)+20)
aC=int32(*_u8(a,uint32(b)+8))
if aC&4!=0{goto p
}
if o!=0{goto q
}
*_i32(a,uint32(f))=0
i:p=0
q= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(f))
aH= *_i32(a,uint32(b)+8)
af=aH&4
if af!=0{goto r
}
if uint32(q)<=uint32(g){h=p
goto a
}
aK= *_i32(a,uint32(b)+16)
E=g
F=aK+g<<5+8
s:aL=int32(*_u8(a,uint32(F)))
if aL!=0{v=E
goto j
}
ah=E+1
if q!=ah{E=ah
F=F+32
goto s
}
h=p
a:G=h
t:if G!=0{goto u
}
v:V=u-24
t= *_i32(a,uint32(n)+20)
a5=int32(*_u8(a,uint32(n)+8))
if a5&4!=0{goto w
}
if t!=0{goto x
}
*_i32(a,uint32(V))=0
k: *_i64(a,uint32(u-32))=0
ba=int64(*_u32(a,uint32(u+-64)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ba
h:m.G0=e+16
return
g:return
e: *_i32(a,uint32(f))=B
goto i
l:B=o
goto e
q:aF= *_i32(a,uint32(b)+16)
z=0
A=aF+8
y:aG=int32(*_u8(a,uint32(A)))
if aG!=0{B=z
goto e
}
ae=z+1
if o!=ae{z=ae
A=A+32
goto y
}
goto l
z:aD= *_i32(a,uint32(b)+16)
x=0
y=aD+8
A:aE=int32(*_u8(a,uint32(y)))
if aE!=0{B=x
goto e
}
ad=x+1
if o!=ad{x=ad
y=y+16
goto A
}
goto l
p:if o!=0{goto z
}
*_i32(a,uint32(f))=0
goto i
j:if uint32(q)<=uint32(v){h=p
goto a
}
ai= *_i32(a,uint32(b)+16)
if af!=0{goto B
}
h=ai+v<<5
goto a
r:if uint32(q)<=uint32(g){h=p
goto a
}
aI= *_i32(a,uint32(b)+16)
C=g
D=aI+g<<4+8
C:aJ=int32(*_u8(a,uint32(D)))
if aJ!=0{v=C
goto j
}
ag=C+1
if q!=ag{C=ag
D=D+16
goto C
}
h=p
goto a
B:G=ai+v<<4
goto t
u:aj=G
D:aM= *_i32(a,uint32(aj))
aN= *_i32(a,uint32(aM))
aO=Fn8474(m,n,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto g
}
if aO== -1{goto E
}
F:r=0
s= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(f))
a0= *_i32(a,uint32(b)+8)
aq=a0&4
if aq!=0{goto G
}
if uint32(s)<=uint32(k){l=r
goto b
}
a3= *_i32(a,uint32(b)+16)
S=k
T=a3+k<<5+8
H:a4=int32(*_u8(a,uint32(T)))
if a4!=0{w=S
goto m
}
as=S+1
if s!=as{S=as
T=T+32
goto H
}
l=r
b:U=l
I:if U!=0{aj=U
goto D
}
goto v
E:aQ= *(*int32)(unsafe.Add(a,_consts[20]))
if aQ!=0{goto h
}
c= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(f))
aR= *_i32(a,uint32(b)+8)
ak=aR&4
if ak!=0{goto J
}
if uint32(c)<=uint32(i){goto c
}
aU= *_i32(a,uint32(b)+16)
J=i
K=aU+i<<5+8
K:aV=int32(*_u8(a,uint32(K)))
if aV!=0{d=J
goto n
}
am=J+1
if c!=am{J=am
K=K+32
goto K
}
c:goto F
n:if uint32(c)<=uint32(d){goto c
}
an=c-1
if ak!=0{goto L
}
if d==an{j=c
goto d
}
aX= *_i32(a,uint32(b)+16)
O=aX+d<<5+40
P=d+1
M:aZ=int32(*_u8(a,uint32(O)))
if aZ==0{goto N
}
j=P
d: *_i32(a,uint32(f))=j
goto c
J:if uint32(c)<=uint32(i){goto c
}
aS= *_i32(a,uint32(b)+16)
H=i
I=aS+i<<4+8
O:aT=int32(*_u8(a,uint32(I)))
if aT!=0{d=H
goto n
}
al=H+1
if c!=al{H=al
I=I+16
goto O
}
goto c
P:L=aW+d<<4+24
N=d+1
Q:aY=int32(*_u8(a,uint32(L)))
if aY==0{goto R
}
j=N
goto d
L:if d==an{j=c
goto d
}
aW= *_i32(a,uint32(b)+16)
goto P
R:ao=N+1
if ao!=c{L=L+16
N=ao
goto Q
}
j=c
goto d
N:ap=P+1
if ap!=c{O=O+32
P=ap
goto M
}
j=c
goto d
m:if uint32(s)<=uint32(w){l=r
goto b
}
at= *_i32(a,uint32(b)+16)
if aq!=0{goto S
}
l=at+w<<5
goto b
G:if uint32(s)<=uint32(k){l=r
goto b
}
a1= *_i32(a,uint32(b)+16)
Q=k
R=a1+k<<4+8
T:a2=int32(*_u8(a,uint32(R)))
if a2!=0{w=Q
goto m
}
ar=Q+1
if s!=ar{Q=ar
R=R+16
goto T
}
l=r
goto b
S:U=at+w<<4
goto I
f: *_i32(a,uint32(V))=aa
goto k
o:aa=t
goto f
x:a8= *_i32(a,uint32(n)+16)
Y=0
Z=a8+8
U:a9=int32(*_u8(a,uint32(Z)))
if a9!=0{aa=Y
goto f
}
av=Y+1
if t!=av{Y=av
Z=Z+32
goto U
}
goto o
V:a6= *_i32(a,uint32(n)+16)
W=0
X=a6+8
W:a7=int32(*_u8(a,uint32(X)))
if a7!=0{aa=W
goto f
}
au=W+1
if t!=au{W=au
X=X+16
goto W
}
goto o
w:if t!=0{goto V
}
*_i32(a,uint32(V))=0
goto k
}
func Fn8487(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,r,z,A,B,C,s,D,e,f,g,c,E,t,F int32
var j,k,G,u,H,l,n,I,v,i,w,d,o,h,J,p int32
var x,K,q,L,N int32
var O int64
y=m.G0
b=y-32
m.G0=b
r= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
A=Fn11538(m,z,8391991,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A== -1{goto c
}
C= *(*int32)(unsafe.Add(a,_consts[70]))
if C!=0{goto e
}
e=r-88
f=0
g= *_i32(a,uint32(e)+20)
c= *_i32(a,uint32(r-24))
E= *_i32(a,uint32(e)+8)
t=E&4
if t!=0{goto f
}
if uint32(g)<=uint32(c){d=f
goto a
}
H= *_i32(a,uint32(e)+16)
l=c
n=H+c<<5+8
g:I=int32(*_u8(a,uint32(n)))
if I!=0{i=l
goto d
}
v=l+1
if g!=v{l=v
n=n+32
goto g
}
d=f
a:o=d
h:if o==0{goto i
}
h= *_i32(a,uint32(o))
O= *_i64(a,uint32(h)+8)
J= *_i32(a,uint32(h)+16)
*_i32(a,uint32(b)+16)=J
*_i64(a,uint32(b)+8)=O
p= *_i32(a,uint32(b)+28)
x= *_i32(a,uint32(p)+8)
K= *_i32(a,uint32(p)+4)
q= *_i32(a,uint32(p))
*_i32(a,uint32(h)+8)=q
*_i32(a,uint32(h)+12)=K
*_i32(a,uint32(h)+16)=x
if x&65280!=0{goto j
}
k:Fn13803(m,b+8)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
c:m.G0=b+32
return
b:return
e:s=0
Fn13876(m,s,9035678,s)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto c
d:if uint32(g)<=uint32(i){d=f
goto a
}
w= *_i32(a,uint32(e)+16)
if t!=0{goto l
}
d=w+i<<5
goto a
f:if uint32(g)<=uint32(c){d=f
goto a
}
F= *_i32(a,uint32(e)+16)
j=c
k=F+c<<4+8
m:G=int32(*_u8(a,uint32(k)))
if G!=0{i=j
goto d
}
u=j+1
if g!=u{j=u
k=k+16
goto m
}
d=f
goto a
l:o=w+i<<4
goto h
i: *_i32(a,uint32(l1)+8)=1
goto c
j:L= *_i32(a,uint32(q))
*_i32(a,uint32(q))=L+1
goto k
}
func Fn8525(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,j,r,k,s,l,n,o,p,t,u,b,v,c,w,q int32
var x,y,z,A,B,d,C,D,E,f,g,h,i,F int32
e=0
j=1
r= *_i32(a,uint32(l0)+28)
if r!=j{goto d
}
l=l0+48
n=1
o=6
p=9
t=int32(*_u8(a,uint32(l0)+56))
if t==10{goto e
}
b=l
f:v=int32(*_u8(a,uint32(b)+8))
if v!=7{f=b
g=p
h=n
i=o
goto b
}
c= *_i32(a,uint32(b))
w= *_i32(a,uint32(c))
if 2<=uint32(w){goto g
}
h:B= *_i32(a,uint32(b))
d=B
i:C= *_i32(a,uint32(d)+24)
if uint32(C)<=1{goto j
}
Fn13341(m,d,l2,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=3
return
b:Fn11503(m,g,h,0,i,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
d:k=1
Fn11502(m,k,k)
a=m.M
s=m.ExcPending
if s==0{f=e
g=j
h=e
i=e
goto b
}
a:return
e:u= *_i32(a,uint32(l))
b=u+8
goto f
g:q=Fn13279(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=q
y=int32(*_u8(a,uint32(c)+4))
if y&64!=0{d=q
goto i
}
z= *_i32(a,uint32(c))
*_i32(a,uint32(c))=z-1
A=int32(*_u8(a,uint32(b)+8))
if A!=7{f=b
g=p
h=n
i=o
goto b
}
goto h
j:Fn13340(m,d,309,l2,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
goto c
}
func Fn8662(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,h,i,p,j,k,l,q,c,r,n,s,t,d,e int32
var f,g,u,v,w,x,y int32
var z,A,B int64
_=x
o=m.G0
b=o-32
m.G0=b
*_i64(a,uint32(b)+24)=1
h= *_i32(a,uint32(l0)+28)
if uint32(h-3)<=4294967293{goto d
}
k=l0+48
l=9
q=int32(*_u8(a,uint32(l0)+56))
if q!=7{goto e
}
if h==1{goto b
}
c=l0- -64
r=int32(*_u8(a,uint32(l0)+72))
if r==4{goto f
}
n=2
s=Fn11526(m,c,b+24,n)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto b
}
d=n
e=c
f=l
g=0
c:Fn11503(m,f,d,0,g,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g:m.G0=b+32
return
b: *_i32(a,uint32(b)+16)=23313120
v=Fn5987(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+20)=v
A= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+8)=A
B= *_i64(a,uint32(b)+24)
x=Fn8661(m,b+8,k,B,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto g
d:i=1
Fn11502(m,i,2)
a=m.M
p=m.ExcPending
if p==0{j=0
d=j
e=0
f=i
g=j
goto c
}
a:return
e:d=1
e=k
f=l
g=6
goto c
f:z= *_i64(a,uint32(c))
*_i64(a,uint32(b)+24)=z
goto b
}
func Fn8720(m*base.Module){a:=m.M
var g,r,b,h,i,j,s,t,u,d,k,l,c,v,w,x int32
var y,z,A,B,n,o,e,p,q,C,f,D int32
var E int64
_=t
g=0
r=m.G0
b=r-192
m.G0=b
h= -1
i=g
j=g
c:if h!=1{goto d
}
l=i
c=j
e:if l==0{goto f
}
*(*int32)(unsafe.Add(a,_consts[71]))=c
z= *(*int32)(unsafe.Add(a,_consts[72]))
Fn11459(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g: *(*int32)(unsafe.Add(a,_consts[71]))=c
*(*int32)(unsafe.Add(a,_consts[72]))=0
h:m.G0=b+192
return
d:s= *(*int32)(unsafe.Add(a,_consts[72]))
if s==0{goto h
}
t=28089328
u= *(*int32)(unsafe.Add(a,_consts[71]))
d=b+16
*(*int32)(unsafe.Add(a,_consts[71]))=d
k=b+12
if k!=0{*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=k
l=0
c=u
goto e
}
base.Wasm_trap_unreachable()
for{}
a:B=int32(m.ExcTag)
E=int64(m.ExcVals[0])
m.ExcPending=0
if B==0{goto i
}
m.ExcPending=1
j:return
f:v= *(*int32)(unsafe.Add(a,_consts[72]))
Fn13313(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[72]))
Fn11459(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto g
i:n=int32(E)
m.G0=b
o= *_i32(a,uint32(n+4))
e= *_i32(a,uint32(n))
p=b+12
q= *_i32(a,uint32(e)+4)
if q==0{goto b
}
if p==0{goto b
}
C= *_i32(a,uint32(e))
if C==p{goto k
}
f=0
l:if f==0{goto m
}
h=f
i=o
j=c
goto c
b:base.Wasm_trap_unreachable()
for{}
k:f=q
goto l
m:Fn14365(m,e,o)
a=m.M
D=m.ExcPending
if D!=0{goto j
}
base.Wasm_trap_unreachable()
for{}
}
func Fn8834(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,s,e,t,f,g,u,v,c,w,x,y,z,h,i,j int32
var k,l,n,o,A,b,B,p,C,D,E,q,F,G,H,r int32
var I int32
d=1
s= *_i32(a,uint32(l0)+28)
if s!=d{goto c
}
g=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==9{goto d
}
e:h= *(*int32)(unsafe.Add(a,_consts[20]))
if h!=0{goto f
}
i=9
g:if h!=0{goto h
}
j=14
i:k=j
l=i
n=g
o=1
j:Fn11503(m,l,o,0,k,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
b:b= *_i32(a,uint32(c)+20)
Fn11185(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
p=0
C=Fn11214(m,b,14,p,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto k
}
G=Fn11226(m,b,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto l
}
r=3
m: *_i32(a,uint32(l1)+8)=r
Fn11188(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
c:e=1
Fn11502(m,e,e)
a=m.M
t=m.ExcPending
if t==0{f=0
k=f
l=d
n=0
o=f
goto j
}
a:return
d:v= *(*int32)(unsafe.Add(a,_consts[73]))
c= *_i32(a,uint32(g))
w= *_i32(a,uint32(c)+16)
if v==w{goto b
}
x= *(*int32)(unsafe.Add(a,_consts[74]))
y= *_i32(a,uint32(c)+16)
if x==y{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto e
f:i=1
goto g
h:j=0
goto i
k:Fn11188(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=0
Fn10898(m,q,2,9600687,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
l:r=2
goto m
}
func Fn8835(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,s,e,t,f,g,u,v,c,w,x,y,z,h,i,j int32
var k,l,n,o,A,b,B,p,C,D,E,q,F,G,H,r int32
var I int32
d=1
s= *_i32(a,uint32(l0)+28)
if s!=d{goto c
}
g=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==9{goto d
}
e:h= *(*int32)(unsafe.Add(a,_consts[20]))
if h!=0{goto f
}
i=9
g:if h!=0{goto h
}
j=14
i:k=j
l=i
n=g
o=1
j:Fn11503(m,l,o,0,k,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return
b:b= *_i32(a,uint32(c)+20)
Fn11185(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
p=0
C=Fn11214(m,b,14,p,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto k
}
G=Fn11226(m,b,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto l
}
r=3
m: *_i32(a,uint32(l1)+8)=r
Fn11188(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
c:e=1
Fn11502(m,e,e)
a=m.M
t=m.ExcPending
if t==0{f=0
k=f
l=d
n=0
o=f
goto j
}
a:return
d:v= *(*int32)(unsafe.Add(a,_consts[73]))
c= *_i32(a,uint32(g))
w= *_i32(a,uint32(c)+16)
if v==w{goto b
}
x= *(*int32)(unsafe.Add(a,_consts[74]))
y= *_i32(a,uint32(c)+16)
if x==y{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto e
f:i=1
goto g
h:j=0
goto i
k:Fn11188(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
q=0
Fn10898(m,q,2,9600687,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
l:r=2
goto m
}
func Fn9238(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,s,t,u,f,v,g,w,c,x,h,i,y,j,b,z int32
var A,k,l,B,d,C,D,n,o,p,q,r,E,F int32
e=0
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
m.G0=u-32
f=1
v= *_i32(a,uint32(l0)+28)
if v!=f{goto g
}
c=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x!=6{goto h
}
j= *_i32(a,uint32(c))
if j!=0{b=j
goto b
}
l=0
i:B= *(*int32)(unsafe.Add(a,_consts[75]))
d=m.T0[B].(func(*base.Module,int32)int32)(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if d!=0{goto j
}
*_i32(a,uint32(l1)+8)=2
c:F=m.G0
m.G0=F+32
return
f:base.Wasm_trap_unreachable()
for{}
d:Fn11503(m,r,q,0,o,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
g:g=1
Fn11502(m,g,g)
a=m.M
w=m.ExcPending
if w==0{o=0
p=e
q=e
r=f
goto d
}
a:return
e:o=16
p=c
q=k
r=9
goto d
b:z= *_i32(a,uint32(b)+16)
A=Fn37997(m,b+20)
a=m.M
if z==A{l=b
goto i
}
k=1
goto e
h:h=1
i=Fn11520(m,c,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if i==0{k=h
goto e
}
b=i
goto b
j: *_i32(a,uint32(l1))=d
D= *_i32(a,uint32(d)+4)
if D&64!=0{goto k
}
n=262
l: *_i32(a,uint32(l1)+8)=n
goto c
k:n=6
goto l
}
func Fn9438(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,i,d,b,p,j,c,q,r,e,f,k,g,s,l,t int32
var n,h int64
if l0==0{goto a
}
o=int32(*_u8(a,uint32(l1)+9))
if o==0{goto a
}
i= *_i32(a,uint32(l0))
if i==0{goto a
}
d= *_i32(a,uint32(i)+8)
if d!=0{goto b
}
c:b=Fn11454(m,4096)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
j=0
*_i32(a,uint32(b)+8)=j
*_i64(a,uint32(b))=0
c= *_i32(a,uint32(l0))
q= *_i32(a,uint32(c)+4)
if q==j{goto e
}
r= *_i32(a,uint32(c)+8)
*_i32(a,uint32(r)+8)=b
f: *_i32(a,uint32(c)+8)=b
e=b
h=0
g: *_i64(a,uint32(e))=h+1
f=e+base.I32_wrap_i64(h)<<4
k=f+24
*_i64(a,uint32(k))=0
g= *_i32(a,uint32(l1))
s= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(k))=l
*_i32(a,uint32(f+20))=s
*_i32(a,uint32(f+16))=g
if l&65280==0{goto a
}
t= *_i32(a,uint32(g))
*_i32(a,uint32(g))=t+1
a:return
b:n= *_i64(a,uint32(d))
if n<255{e=d
h=n
goto g
}
goto c
d:return
e: *_i32(a,uint32(c)+4)=b
goto f
}
func Fn9530(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,g,b,o,p,q,h,r,s,i,t,u,v,e,j,k int32
var c,w,d,l,x,f int32
n=m.G0
g=16
b=n-g
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=b+12
if p==8{goto c
}
h=0
d:r=Fn11539(m,o,h,9242667,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto e
}
f:m.G0=b+16
return
c:h=l0+g
goto d
a:return
e:i=2
t= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(t))
v= *_i32(a,uint32(u-4))
e= *_i32(a,uint32(v)+4)
if e==0{f=i
goto b
}
j= *_i32(a,uint32(e)+4)
if j==0{f=i
goto b
}
k= *_i32(a,uint32(e)+8)
c=Fn11462(m,(k+27)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=k-1
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
l=c+20
if d!=0{goto g
}
h: *_i32(a,uint32(l1))=c
x=0
*_u8(a,uint32(d+l))=uint8(x)
f=262
b: *_i32(a,uint32(l1)+8)=f
goto f
g:base.MemoryCopy(m,l,j,d)
goto h
}
func Fn9793(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,i,v,d,k,l,w,g,x,y,z,A,B,e,b int32
var j,C,D,E,n,o,p,f,h,F,q,G,H,I,J,r int32
var K,L,N,s,c int32
_=w
t=m.G0
u=m.G4
if t-u<65536{goto i
}
i=23633176
v=m.G0
d=v-16
m.G0=d
k=2
if l0==0{c=k
goto a
}
l=0
if base.B2i32(l1==l)==base.B2i32(l2!=l){c=k
goto a
}
w=23633176
g=0
x= *(*int32)(unsafe.Add(a,_consts[77]))
if x==0{e=g
goto b
}
y= *(*int32)(unsafe.Add(a,_consts[78]))
if y==0{e=g
goto b
}
z= *(*int32)(unsafe.Add(a,_consts[79]))
if z==0{e=g
goto b
}
A= *(*int32)(unsafe.Add(a,_consts[80]))
if A==0{e=g
goto b
}
B= *(*int32)(unsafe.Add(a,_consts[81]))
e=base.B2i32(B!=0)
b:if e!=1{goto j
}
if l1==0{goto f
}
if l1==0{goto k
}
if l2==0{goto l
}
if uint32(l2)<=uint32(l1){f=1
goto c
}
b=l1
m:j=0
C=int32(*_u8(a,uint32(b)))
switch C-33{case 0,3,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:n=b
goto g
default:f=j
case 4:goto n
}
c:h=f
d:if h!=0{goto f
}
c=1
a:m.G0=d+16
return c
i:base.Wasm_trap_unreachable()
for{}
j:c=10
goto a
f:F= *_i32(a,uint32(l0)+76)
if F!=1{goto h
}
q= *_i32(a,uint32(l0)+64)
G= *_i32(a,uint32(l0)+68)
if q==G{goto h
}
H= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[H].(func(*base.Module,int32,int32))(m,i,q)
a=m.M
I=m.ExcPending
if I!=0{goto e
}
h: *_i64(a,uint32(l0)+64)=0
if l1==0{goto o
}
J= *_i32(a,uint32(l0)+76)
if J==0{goto p
}
q: *_i32(a,uint32(d)+12)=l2
*_i32(a,uint32(d)+8)=l1
L=Fn9741(m,l0- -64,d+8,i)
a=m.M
N=m.ExcPending
if N!=0{goto e
}
if L!=0{goto r
}
s=3
s:c=s
goto a
k:h=0
goto d
l:h=0
goto d
t:f=o
goto c
g:o=1
p=n+o
if uint32(p)<uint32(l2){b=p
goto m
}
goto t
n:if l2-b<3{goto u
}
D=int32(*_u8(a,uint32(b)+1))
switch D-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto v
default:f=j
goto c
}
u:h=0
goto d
v:E=int32(*_u8(a,uint32(b)+2))
switch E-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:n=b+2
goto g
default:f=j
goto c
}
e:return 0
o:c=0
goto a
p:r=Fn9771(m,l0,i)
a=m.M
K=m.ExcPending
if K!=0{goto e
}
if r!=0{c=r
goto a
}
goto q
r:s=0
goto s
}
func Fn9804(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,i,v,d,k,l,w,g,x,y,z,A,B,e,b int32
var j,C,D,E,n,o,p,f,h,F,q,G,H,I,J,r int32
var K,L,N,s,c int32
_=w
t=m.G0
u=m.G4
if t-u<65536{goto i
}
i=23633176
v=m.G0
d=v-16
m.G0=d
k=2
if l0==0{c=k
goto a
}
l=0
if base.B2i32(l1==l)==base.B2i32(l2!=l){c=k
goto a
}
w=23633176
g=0
x= *(*int32)(unsafe.Add(a,_consts[77]))
if x==0{e=g
goto b
}
y= *(*int32)(unsafe.Add(a,_consts[78]))
if y==0{e=g
goto b
}
z= *(*int32)(unsafe.Add(a,_consts[79]))
if z==0{e=g
goto b
}
A= *(*int32)(unsafe.Add(a,_consts[80]))
if A==0{e=g
goto b
}
B= *(*int32)(unsafe.Add(a,_consts[81]))
e=base.B2i32(B!=0)
b:if e!=1{goto j
}
if l1==0{goto f
}
if l1==0{goto k
}
if l2==0{goto l
}
if uint32(l2)<=uint32(l1){f=1
goto c
}
b=l1
m:j=0
C=int32(*_u8(a,uint32(b)))
switch C-33{case 0,3,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:n=b
goto g
default:f=j
case 4:goto n
}
c:h=f
d:if h!=0{goto f
}
c=1
a:m.G0=d+16
return c
i:base.Wasm_trap_unreachable()
for{}
j:c=10
goto a
f:F= *_i32(a,uint32(l0)+76)
if F!=1{goto h
}
q= *_i32(a,uint32(l0)+56)
G= *_i32(a,uint32(l0)+60)
if q==G{goto h
}
H= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[H].(func(*base.Module,int32,int32))(m,i,q)
a=m.M
I=m.ExcPending
if I!=0{goto e
}
h: *_i64(a,uint32(l0)+56)=0
if l1==0{goto o
}
J= *_i32(a,uint32(l0)+76)
if J==0{goto p
}
q: *_i32(a,uint32(d)+12)=l2
*_i32(a,uint32(d)+8)=l1
L=Fn9741(m,l0+56,d+8,i)
a=m.M
N=m.ExcPending
if N!=0{goto e
}
if L!=0{goto r
}
s=3
s:c=s
goto a
k:h=0
goto d
l:h=0
goto d
t:f=o
goto c
g:o=1
p=n+o
if uint32(p)<uint32(l2){b=p
goto m
}
goto t
n:if l2-b<3{goto u
}
D=int32(*_u8(a,uint32(b)+1))
switch D-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto v
default:f=j
goto c
}
u:h=0
goto d
v:E=int32(*_u8(a,uint32(b)+2))
switch E-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:n=b+2
goto g
default:f=j
goto c
}
e:return 0
o:c=0
goto a
p:r=Fn9771(m,l0,i)
a=m.M
K=m.ExcPending
if K!=0{goto e
}
if r!=0{c=r
goto a
}
goto q
r:s=0
goto s
}
func Fn9805(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var b,i,d,e,c,j,f,g,a int32
b=0
if l0==b{a=b
goto a
}
if uint32(l1)<=uint32(l0){a=b
goto a
}
i=int32(*(*uint8)(unsafe.Add(h,uint32(l0))))
switch i-65{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57:goto c
default:a=b
}
a:return a
c:d=1
e=l0+d
if uint32(l1)<=uint32(e){a=d
goto a
}
c=e
d:j=int32(*(*uint8)(unsafe.Add(h,uint32(c))))
switch j-43{case 0,2,3,5,6,7,8,9,10,11,12,13,14,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79:goto e
default:a=0
goto a
}
b:a=f
goto a
e:f=1
g=c+f
if g!=l1{c=g
goto d
}
goto b
goto b
}
func Fn9979(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,K,c,d,u,b,k,l,e,v,w,x,y,z,f,A int32
var L,N,B,n,C,o,p,O,D,P,g,Q,R,E,F,h int32
var q,S,G,i,T,U,V,W,X,H,Y,Z,r,j,aa,s int32
var t,ab,ac,ad,ae int32
var I int64
_=aa
J=0
K=m.G0
c=K-32
m.G0=c
*_i32(a,uint32(c)+28)=l0
d=Fn38022(m,20)
a=m.M
*_u8(a,uint32(d)+16)=uint8(J)
*_i64(a,uint32(d)+8)=4294967296
*_i64(a,uint32(d))=0
u=0
b=Fn38022(m,36)
a=m.M
*_i32(a,uint32(b)+24)=1
*_i32(a,uint32(b)+12)=u
*_i64(a,uint32(b)+16)=0
k= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b))=k
l= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(b)+4)=l
e= *(*int32)(unsafe.Add(a,_consts[84]))
*_i32(a,uint32(b)+8)=e
if k== -1{goto h
}
if 0<k{goto i
}
v=u
j: *_i32(a,uint32(b))=v
i:if l== -1{goto k
}
w=0
if w<l{goto l
}
x=w
m: *_i32(a,uint32(b)+4)=x
l:y=1023
if e== -1{f=y
goto e
}
if 1023<e{f=y
goto e
}
z=0
if z<e{A=e
goto n
}
f=z
e: *_i32(a,uint32(b)+8)=f
A=f
n:L=Fn38024(m,A+1,16)
a=m.M
*_i32(a,uint32(b)+32)=0
*_i32(a,uint32(b)+28)=L
if l2!=0{goto f
}
N= *_i32(a,uint32(b)+24)
if N==0{goto f
}
B= *(*int32)(unsafe.Add(a,_consts[85]))
if B!=0{g=B
goto b
}
n=0
C= *(*int32)(unsafe.Add(a,_consts[6]))
if C==n{g=n
goto b
}
o=C
o:p= *_i32(a,uint32(o)+12)
if p!=0{goto p
}
q:D= *_i32(a,uint32(o)+32)
if D!=0{o=D
goto o
}
g=n
b:Fn9866(m,c+24,8869252,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
R= *_i32(a,uint32(c)+24)
E=0
I= *(*int64)(unsafe.Add(a,_consts[86]))
if I== -1{goto r
}
j=base.I32_wrap_i64(I)
d:aa=base.B2i32(l1==1)
if l1==1{goto s
}
s=9844351
t: *_i32(a,uint32(c+20))=s
*_i32(a,uint32(c+16))=j
if l1==1{goto u
}
t=9844351
v: *_i32(a,uint32(c)+12)=t
*_i32(a,uint32(c)+8)=s
*_i32(a,uint32(c)+4)=R
*_i32(a,uint32(c))=t
Fn9948(m,d,9792223,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
ac= *_i32(a,uint32(c)+24)
Fn38023(m,ac)
a=m.M
f:Fn9980(m,c+28,d,l1,1,l2,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
ae= *_i32(a,uint32(b)+28)
Fn38023(m,ae)
a=m.M
Fn38023(m,b)
a=m.M
m.G0=c+32
return d
h:v=2147483647
goto j
k:x=2147483647
goto m
w:P= *_i32(a,uint32(p)+104)
g=P
goto b
p:O=int32(*_u8(a,uint32(p)))
if O!=1{goto w
}
goto q
c:return 0
r:F= *(*int32)(unsafe.Add(a,_consts[6]))
if F==0{r=E
goto g
}
h=F
x:q= *_i32(a,uint32(h)+12)
if q!=0{goto y
}
z:G= *_i32(a,uint32(h)+32)
if G!=0{h=G
goto x
}
r=E
g:j=r
goto d
A:i= *_i32(a,uint32(h))
if i==0{goto B
}
V= *(*int32)(unsafe.Add(a,_consts[20]))
if V==0{goto a
}
W=int32(*_u8(a,uint32(i)+24))
if W!=149{goto a
}
X= *_i32(a,uint32(i)+20)
if X!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[87]))
if H==0{goto a
}
Y= *_i32(a,uint32(H)+20)
j=Y
goto d
y:S=int32(*_u8(a,uint32(q)))
if S!=1{goto A
}
goto z
B:T= *_i32(a,uint32(q)+68)
U= *_i32(a,uint32(T)+20)
j=U
goto d
a:Z= *_i32(a,uint32(i)+20)
r=Z
goto g
s:s=8783828
goto t
u:t=8783834
goto v
}
func Fn10124(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var O,k,P,Q,l,b,c,R,S,x,T,y,d,U,p,z int32
var V,W,A,X,B,e,Y,q,C,r,Z,aa,D,f,ab,s int32
var E,F,ac,t,g,ad,h,n,ae,G,af,u,H,ag,v,I int32
var J,ah,w,i,ai,j,o,aj,K,ak int32
var L,N int64
O=m.G0
k=O-16
m.G0=k
P= *(*int32)(unsafe.Add(a,_consts[88]))
Q=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if Q!=0{goto f
}
l=0
g:if l==0{goto h
}
J= *_i32(a,uint32(l0))
ah=Fn37997(m,l)
a=m.M
w=ah+1
i=Fn38022(m,w)
a=m.M
if i==0{goto a
}
if w==0{goto a
}
base.MemoryCopy(m,i,l,w)
a:ai=Fn37997(m,i)
a=m.M
j=Fn38022(m,16)
a=m.M
*_i64(a,uint32(j)+4)=1
o= *_i32(a,uint32(J)+4)
if o!=0{goto i
}
j: *_i32(a,uint32(j)+12)=ai
*_i32(a,uint32(j))=i
*_i32(a,uint32(J)+4)=j
ak=Fn38006(m,i,9357596)
a=m.M
if ak!=0{goto k
}
b:m.G0=k+16
return
f:l=P
goto g
h:b=Fn38022(m,24)
a=m.M
L=0
*_i64(a,uint32(b)+4)=L
*_i32(a,uint32(b))=8649546
*_i64(a,uint32(b)+12)=L
*_i32(a,uint32(b)+20)=0
c=Fn38022(m,24)
a=m.M
N=0
*_i64(a,uint32(c)+4)=N
*_i32(a,uint32(c))=8965495
*_i64(a,uint32(c)+12)=N
*_i32(a,uint32(c)+20)=0
R= *_i32(a,uint32(l0))
S= *(*int32)(unsafe.Add(a,_consts[90]))
x= *_i32(a,uint32(S<<2)+uint32(_consts[91]))
T=Fn37997(m,x)
a=m.M
y=0
d=Fn38022(m,20)
a=m.M
*_i32(a,uint32(d)+4)=6
*_i32(a,uint32(d))=8530283
U=Fn9952(m,x,T)
a=m.M
*_i32(a,uint32(d)+16)=y
*_i32(a,uint32(d)+12)=y
*_i32(a,uint32(d)+8)=U
p=R+8
l:z= *_i32(a,uint32(p))
if z!=0{p=z+12
goto l
}
*_i32(a,uint32(p))=d
V= *_i32(a,uint32(l0))
W= *(*int32)(unsafe.Add(a,_consts[92]))
A= *_i32(a,uint32(W<<2)+uint32(_consts[93]))
X=Fn37997(m,A)
a=m.M
B=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=6
*_i32(a,uint32(e))=8711517
Y=Fn9952(m,A,X)
a=m.M
*_i32(a,uint32(e)+16)=B
*_i32(a,uint32(e)+12)=B
*_i32(a,uint32(e)+8)=Y
q=V+8
m:C= *_i32(a,uint32(q))
if C!=0{q=C+12
goto m
}
*_i32(a,uint32(q))=e
*_i32(a,uint32(k))=800
r=Fn9949(m,8447544,k)
a=m.M
Z=m.ExcPending
if Z!=0{goto n
}
aa=Fn37997(m,r)
a=m.M
D=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8984818
ab=Fn9952(m,r,aa)
a=m.M
*_i32(a,uint32(f)+16)=D
*_i32(a,uint32(f)+12)=D
*_i32(a,uint32(f)+8)=ab
Fn38023(m,r)
a=m.M
s=b+8
o:E= *_i32(a,uint32(s))
if E!=0{s=E+12
goto o
}
*_i32(a,uint32(s))=f
F=9033889
ac=Fn37997(m,F)
a=m.M
t=ac+1
g=Fn38022(m,t)
a=m.M
if g==0{goto c
}
if t==0{goto c
}
base.MemoryCopy(m,g,F,t)
c:ad=Fn37997(m,g)
a=m.M
h=Fn38022(m,16)
a=m.M
*_i64(a,uint32(h)+4)=1
n= *_i32(a,uint32(c)+4)
if n!=0{goto p
}
q: *_i32(a,uint32(h)+12)=ad
*_i32(a,uint32(h))=g
*_i32(a,uint32(c)+4)=h
af=Fn38006(m,g,9357596)
a=m.M
if af!=0{goto r
}
s:u=b+12
t:H= *_i32(a,uint32(u))
if H!=0{u=H+16
goto t
}
*_i32(a,uint32(u))=c
ag= *_i32(a,uint32(l0))
v=ag+12
u:I= *_i32(a,uint32(v))
if I!=0{v=I+16
goto u
}
*_i32(a,uint32(v))=b
goto b
n:return
p:ae= *_i32(a,uint32(n)+4)
if ae==0{goto d
}
G= *_i32(a,uint32(n))
if G==0{goto d
}
Fn38023(m,G)
a=m.M
d:Fn38023(m,n)
a=m.M
goto q
r: *_i32(a,uint32(h)+8)=1
goto s
i:aj= *_i32(a,uint32(o)+4)
if aj==0{goto e
}
K= *_i32(a,uint32(o))
if K==0{goto e
}
Fn38023(m,K)
a=m.M
e:Fn38023(m,o)
a=m.M
goto j
k: *_i32(a,uint32(j)+8)=1
goto b
}
func Fn10231(m*base.Module,l0 int32)int32{a:=m.M
var k,g,w,c,x,y,z,A,B,C,d,n,D,E,o,F int32
var p,G,q,r,h,H,s,l,b,t,u,I,e,v,f,J int32
var K,L,N,O,i int32
var j,P,Q int64
k=0
g= *_i32(a,uint32(l0)+216)
w=int32(*_u8(a,uint32(g)+16))
if w!=7{i=k
goto a
}
c= *_i32(a,uint32(g)+8)
x= *_i32(a,uint32(c))
if uint32(x)<2{goto c
}
y=Fn13279(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto d
}
*_i32(a,uint32(g)+16)=775
*_i32(a,uint32(g)+8)=y
A=int32(*_u8(a,uint32(c)+4))
if A&64!=0{goto c
}
B= *_i32(a,uint32(c))
*_i32(a,uint32(c))=B-1
c:C= *_i32(a,uint32(l0)+216)
d= *_i32(a,uint32(C)+8)
j= *_i64(a,uint32(l0)+264)
n=0
D=int32(*_u8(a,uint32(d)+8))
if D&4!=0{goto h
}
p= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(d)+12)
q= *_i32(a,uint32(p+(G|base.I32_wrap_i64(j))<<2))
if q== -1{l=n
goto b
}
r=q
i:h=r+p
Q= *_i64(a,uint32(h)+16)
if Q!=j{goto e
}
H= *_i32(a,uint32(h)+24)
if H!=0{goto e
}
b=h
f:if b==0{i=k
goto a
}
t=int32(*_u8(a,uint32(b)+8))
if t==10{goto j
}
e=b
v=t
k:if v&255!=7{i=k
goto a
}
f= *_i32(a,uint32(e))
J= *_i32(a,uint32(f))
if uint32(J)<2{goto g
}
K=Fn13279(m,f)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
*_i32(a,uint32(e)+8)=775
*_i32(a,uint32(e))=K
N=int32(*_u8(a,uint32(f)+4))
if N&64!=0{goto g
}
O= *_i32(a,uint32(f))
*_i32(a,uint32(f))=O-1
g:i=e
a:return i
d:return 0
b:b=l
goto f
h:P=int64(*_u32(a,uint32(d)+20))
if uint64(j)<uint64(P){goto l
}
m:b=0
goto f
l:E= *_i32(a,uint32(d)+16)
o=E+base.I32_wrap_i64(j)<<4
F=int32(*_u8(a,uint32(o)+8))
if F!=0{l=o
goto b
}
goto m
n:l=n
goto b
e:s= *_i32(a,uint32(h)+12)
if s!= -1{r=s
goto i
}
goto n
j:u= *_i32(a,uint32(b))
I=int32(*_u8(a,uint32(u)+16))
e=u+8
v=I
goto k
}
func Fn10306(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,s,b,t,u,v,w,e,n,f,x,y,z,g,A,h int32
var i,j,o,B,p,c,C,k,D,E,d,q,r,F int32
l=0
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+8)=l
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
*_i32(a,uint32(b)+4)=b+12
u=Fn11538(m,t,9599903,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
w= *_i32(a,uint32(l0)+16)
e=w-16
n= *_i32(a,uint32(e))
if n!=0{goto e
}
r=0
Fn13876(m,r,8859449,r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+16
return
a:return
e:f=Fn15705(m,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+8)
if y==0{d=f
goto d
}
if f!=1{d=f
goto d
}
f:z= *_i32(a,uint32(e))
g=Fn15723(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h= *_i32(a,uint32(b)+8)
if g==h{goto g
}
if g==0{goto h
}
if h==0{goto i
}
i=g
j=h
j:o=int32(*_u8(a,uint32(i)))
B=int32(*_u8(a,uint32(j)))
if o!=B{goto k
}
p=1
if o!=0{i=i+p
j=j+p
goto j
}
c=1
c:if c!=0{goto l
}
C= *_i32(a,uint32(e))
k=Fn15705(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+8)
if E==0{d=k
goto d
}
if k==1{goto f
}
d=k
d:if d== -1{goto m
}
if d!=0{goto n
}
q=2
o: *_i32(a,uint32(l1)+8)=q
goto b
g:c=1
goto c
h:c=0
goto c
i:c=0
goto c
k:c=0
goto c
l: *_i32(a,uint32(l1)+8)=3
goto b
m: *_i32(a,uint32(l1)+8)=2
goto b
n:q=3
goto o
}
func Fn10331(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,f,s,t,u,v,g,h,w,c,i,j int32
var d,x,e,k,l,y,z,A,n int32
o=m.G0
b=o-48
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[94]))
*_i32(a,uint32(b)+20)=r
*_i32(a,uint32(b)+16)=b+36
*_i32(a,uint32(b)+24)=b+44
*_i32(a,uint32(b)+28)=b+40
if q==8{goto d
}
f=0
e:s=Fn11539(m,p,f,8603560,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+36)
v= *_i32(a,uint32(u))
g= *_i32(a,uint32(v-8))
if g==0{goto f
}
c= *_i32(a,uint32(b)+44)
if c==0{goto g
}
i=1
j=0
d=Fn15204(m,c,-1,j)
a=m.M
if d==j{e=i
goto c
}
if c==d{e=i
goto c
}
x=int32(*_u8(a,uint32(d)))
e=base.B2i32(x&255!=0)
c:k=e
h:l= *_i32(a,uint32(b)+44)
if k!=0{goto i
}
z=Fn16098(m,g,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto j
}
n=3
k: *_i32(a,uint32(l1)+8)=n
b:m.G0=b+48
return
d:f=l0+16
goto e
a:return
f:h=0
Fn13876(m,h,8520852,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:k= -1
goto h
i: *_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=8938838
Fn11511(m,2,8759905,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:n=2
goto k
}
func Fn10336(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,f,s,t,u,v,g,h,w,c,i,j int32
var d,x,e,k,l,y,z,A,n int32
o=m.G0
b=o-48
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[94]))
*_i32(a,uint32(b)+20)=r
*_i32(a,uint32(b)+16)=b+36
*_i32(a,uint32(b)+24)=b+44
*_i32(a,uint32(b)+28)=b+40
if q==8{goto d
}
f=0
e:s=Fn11539(m,p,f,8603560,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+36)
v= *_i32(a,uint32(u))
g= *_i32(a,uint32(v-8))
if g==0{goto f
}
c= *_i32(a,uint32(b)+44)
if c==0{goto g
}
i=1
j=0
d=Fn15204(m,c,-1,j)
a=m.M
if d==j{e=i
goto c
}
if c==d{e=i
goto c
}
x=int32(*_u8(a,uint32(d)))
e=base.B2i32(x&255!=0)
c:k=e
h:l= *_i32(a,uint32(b)+44)
if k!=0{goto i
}
z=Fn16101(m,g,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto j
}
n=3
k: *_i32(a,uint32(l1)+8)=n
b:m.G0=b+48
return
d:f=l0+16
goto e
a:return
f:h=0
Fn13876(m,h,8520852,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:k= -1
goto h
i: *_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=8937192
Fn11511(m,2,8759905,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:n=2
goto k
}
func Fn10342(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,f,s,t,u,v,g,h,w,c,i,j int32
var d,x,e,k,l,y,z,A,n int32
o=m.G0
b=o-48
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[94]))
*_i32(a,uint32(b)+20)=r
*_i32(a,uint32(b)+16)=b+36
*_i32(a,uint32(b)+24)=b+44
*_i32(a,uint32(b)+28)=b+40
if q==8{goto d
}
f=0
e:s=Fn11539(m,p,f,8603560,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+36)
v= *_i32(a,uint32(u))
g= *_i32(a,uint32(v-8))
if g==0{goto f
}
c= *_i32(a,uint32(b)+44)
if c==0{goto g
}
i=1
j=0
d=Fn15204(m,c,-1,j)
a=m.M
if d==j{e=i
goto c
}
if c==d{e=i
goto c
}
x=int32(*_u8(a,uint32(d)))
e=base.B2i32(x&255!=0)
c:k=e
h:l= *_i32(a,uint32(b)+44)
if k!=0{goto i
}
z=Fn16105(m,g,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto j
}
n=3
k: *_i32(a,uint32(l1)+8)=n
b:m.G0=b+48
return
d:f=l0+16
goto e
a:return
f:h=0
Fn13876(m,h,8520852,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:k= -1
goto h
i: *_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=8514941
Fn11511(m,2,8759905,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:n=2
goto k
}
func Fn10352(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,f,q,r,s,t,c,g,u,v,e,h int32
var w,i,x,j,y,d,k int32
l=m.G0
b=l-32
m.G0=b
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[94]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+12)=b+24
if o==8{goto d
}
f=0
e:q=Fn11539(m,n,f,8603560,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(s))
c= *_i32(a,uint32(t-8))
if c==0{goto f
}
v= *_i32(a,uint32(b)+28)
e= -1
h=Fn16097(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if h<0{d=e
goto b
}
i=Fn16099(m,c,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if i<0{d=e
goto b
}
j=Fn16092(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if j<0{d=e
goto b
}
d=i+h+j
b:if d== -1{goto g
}
k=3
h: *_i32(a,uint32(l1)+8)=k
c:m.G0=b+32
return
d:f=l0+16
goto e
a:return
f:g=0
Fn13876(m,g,8520852,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto c
g:k=2
goto h
}
func Fn10358(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,f,s,t,u,v,g,h,w,c,i,j int32
var d,x,e,k,l,y,z,A,n int32
o=m.G0
b=o-48
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[94]))
*_i32(a,uint32(b)+20)=r
*_i32(a,uint32(b)+16)=b+36
*_i32(a,uint32(b)+24)=b+44
*_i32(a,uint32(b)+28)=b+40
if q==8{goto d
}
f=0
e:s=Fn11539(m,p,f,8603560,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+36)
v= *_i32(a,uint32(u))
g= *_i32(a,uint32(v-8))
if g==0{goto f
}
c= *_i32(a,uint32(b)+44)
if c==0{goto g
}
i=1
j=0
d=Fn15204(m,c,-1,j)
a=m.M
if d==j{e=i
goto c
}
if c==d{e=i
goto c
}
x=int32(*_u8(a,uint32(d)))
e=base.B2i32(x&255!=0)
c:k=e
h:l= *_i32(a,uint32(b)+44)
if k!=0{goto i
}
z=Fn16108(m,g,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto j
}
n=3
k: *_i32(a,uint32(l1)+8)=n
b:m.G0=b+48
return
d:f=l0+16
goto e
a:return
f:h=0
Fn13876(m,h,8520852,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:k= -1
goto h
i: *_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=8937192
Fn11511(m,2,8759905,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:n=2
goto k
}
func Fn10361(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,f,s,t,u,v,g,h,w,c,i,j int32
var d,x,e,k,l,y,z,A,n int32
o=m.G0
b=o-48
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[94]))
*_i32(a,uint32(b)+20)=r
*_i32(a,uint32(b)+16)=b+36
*_i32(a,uint32(b)+24)=b+44
*_i32(a,uint32(b)+28)=b+40
if q==8{goto d
}
f=0
e:s=Fn11539(m,p,f,8603560,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+36)
v= *_i32(a,uint32(u))
g= *_i32(a,uint32(v-8))
if g==0{goto f
}
c= *_i32(a,uint32(b)+44)
if c==0{goto g
}
i=1
j=0
d=Fn15204(m,c,-1,j)
a=m.M
if d==j{e=i
goto c
}
if c==d{e=i
goto c
}
x=int32(*_u8(a,uint32(d)))
e=base.B2i32(x&255!=0)
c:k=e
h:l= *_i32(a,uint32(b)+44)
if k!=0{goto i
}
z=Fn16109(m,g,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto j
}
n=3
k: *_i32(a,uint32(l1)+8)=n
b:m.G0=b+48
return
d:f=l0+16
goto e
a:return
f:h=0
Fn13876(m,h,8520852,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:k= -1
goto h
i: *_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=8937192
Fn11511(m,2,8759905,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:n=2
goto k
}
func Fn10706(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,b,j,c,i,k,p,d,q,l,r,s,t,u,g,v int32
var n,w int32
var h,x,y,z,A,B,e,f int64
o= *_i32(a,uint32(l3))
h= -2
if l2==0{e=h
goto a
}
b= *_i32(a,uint32(l3))
j=int32(*_u8(a,uint32(b)))
if uint32(j)<=250{goto f
}
switch j-251{case 0:goto g
case 1:goto h
case 2:goto i
default:}
if uint32(l2)<9{e=h
goto a
}
*_i32(a,uint32(l3))=b+9
B=int64(*_u32(a,uint32(b)+1))
e=B
a:f=e
b:c=base.I32_wrap_i64(f)
i= *_i32(a,uint32(l3))
if l2==0{goto c
}
if uint32(c)<=uint32(l2+(o-i)){goto c
}
k=0
Fn10898(m,k,2,8513877,k)
a=m.M
p=m.ExcPending
if p!=0{goto d
}
*_i32(a,uint32(l3))=0
return
f: *_i32(a,uint32(l3))=b+1
x=int64(*_u8(a,uint32(b)))
f=x
goto b
i:if uint32(l2)<4{e=h
goto a
}
*_i32(a,uint32(l3))=b+4
z=int64(*_u16(a,uint32(b)+1))
A=int64(*_u8(a,uint32(b)+3))
f=z|A<<16
goto b
h:if uint32(l2)<3{e=h
goto a
}
*_i32(a,uint32(l3))=b+3
y=int64(*_u16(a,uint32(b)+1))
f=y
goto b
g: *_i32(a,uint32(l3))=b+1
f= -1
goto b
c:if 2<=uint32(c){goto j
}
if c==0{goto k
}
t=int32(*_u8(a,uint32(i)))
u= *_i32(a,uint32(t<<2)+uint32(_consts[95]))
g=u
e: *_i32(a,uint32(l0))=g
v= *_i32(a,uint32(g)+4)
if v&64!=0{goto l
}
n=262
m: *_i32(a,uint32(l0)+8)=n
w= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=w+c
return
d:return
j:d=Fn11465(m,c,1,24)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
l=d+20
if c!=0{goto n
}
o:r=0
*_u8(a,uint32(c+l))=uint8(r)
g=d
goto e
n:base.MemoryCopy(m,l,i,c)
goto o
k:s= *(*int32)(unsafe.Add(a,_consts[96]))
g=s
goto e
l:n=6
goto m
}
func Fn10924(m*base.Module,l0 int32)int32{a:=m.M
var c,G,H,I,f,g,J,aA,K,aB,L,h,N,i,aC,j int32
var O,P,k,l,Q,aD,R,aE,S,n,T,o,aF,p,U,V int32
var q,r,W,aG,X,aH,Y,s,Z,t,aI,aa,ab,ac,u,v int32
var ad,aJ,ae,aK,af,w,ag,x,aL,ah,ai,y,z,aj,aM,ak int32
var aN,al,A,am,B,e,d,C,an,ao,ap,aO,aq,ar,as,at int32
var D,au,aP,av,aw,b int32
var ax,ay,az,E,F int64
c=1
if l0==0{b=c
goto a
}
G= *_i32(a,uint32(l0)+16)
if G==2{goto j
}
j=G
k:if j==3{goto l
}
p=j
m:if p==4{goto n
}
aa=p
o:if aa!=6{goto b
}
ab=l0+20
ac=8636954
if ab==ac{goto p
}
u=ab
v=ac
ad=6
q:aJ=int32(*_u8(a,uint32(u)))
ae=int32(*_u8(a,uint32(aJ)+uint32(_consts[97])))
aK=int32(*_u8(a,uint32(v)))
af=int32(*_u8(a,uint32(aK)+uint32(_consts[97])))
if ae==af{goto r
}
x=ae-af
c:if x==0{goto s
}
aL= *_i32(a,uint32(l0)+16)
if aL!=6{goto b
}
ah=l0+20
ai=8453718
if ah==ai{goto t
}
y=ah
z=ai
aj=6
u:aM=int32(*_u8(a,uint32(y)))
ak=int32(*_u8(a,uint32(aM)+uint32(_consts[97])))
aN=int32(*_u8(a,uint32(z)))
al=int32(*_u8(a,uint32(aN)+uint32(_consts[97])))
if ak==al{goto v
}
B=ak-al
d:if B==0{b=c
goto a
}
b:ax=0
e=l0+20
e:d=e+1
C=int32(*_i8(a,uint32(e)))
an=C&255
if an==32{e=d
goto e
}
if 4294967290<uint32(C-14){e=d
goto e
}
ao=1
switch an-43{case 0:ap=ao
goto f
default:case 2:goto w
}
aq=d-1
ar=C
as=ao
x:at=ar-48
if uint32(at)<=9{goto y
}
E=ax
z:if as!=0{goto A
}
F=E
B:if 2<uint64(F&255){goto C
}
aw=base.I32_wrap_i64(F)
D:b=aw
a:return b&255
j:H=l0+20
I=8746113
if H==I{goto E
}
f=H
g=I
J=2
F:aA=int32(*_u8(a,uint32(f)))
K=int32(*_u8(a,uint32(aA)+uint32(_consts[97])))
aB=int32(*_u8(a,uint32(g)))
L=int32(*_u8(a,uint32(aB)+uint32(_consts[97])))
if K==L{goto G
}
i=K-L
g:if i==0{b=c
goto a
}
aC= *_i32(a,uint32(l0)+16)
j=aC
goto k
E:i=0
goto g
H:i=0
goto g
G:h=1
N=J-h
if N!=0{f=f+h
g=g+h
J=N
goto F
}
goto H
l:O=l0+20
P=8578816
if O==P{goto I
}
k=O
l=P
Q=3
J:aD=int32(*_u8(a,uint32(k)))
R=int32(*_u8(a,uint32(aD)+uint32(_consts[97])))
aE=int32(*_u8(a,uint32(l)))
S=int32(*_u8(a,uint32(aE)+uint32(_consts[97])))
if R==S{goto K
}
o=R-S
h:if o==0{b=c
goto a
}
aF= *_i32(a,uint32(l0)+16)
p=aF
goto m
I:o=0
goto h
L:o=0
goto h
K:n=1
T=Q-n
if T!=0{k=k+n
l=l+n
Q=T
goto J
}
goto L
n:U=l0+20
V=8879606
if U==V{goto M
}
q=U
r=V
W=4
N:aG=int32(*_u8(a,uint32(q)))
X=int32(*_u8(a,uint32(aG)+uint32(_consts[97])))
aH=int32(*_u8(a,uint32(r)))
Y=int32(*_u8(a,uint32(aH)+uint32(_consts[97])))
if X==Y{goto O
}
t=X-Y
i:if t==0{b=c
goto a
}
aI= *_i32(a,uint32(l0)+16)
aa=aI
goto o
M:t=0
goto i
P:t=0
goto i
O:s=1
Z=W-s
if Z!=0{q=q+s
r=r+s
W=Z
goto N
}
goto P
p:x=0
goto c
Q:x=0
goto c
r:w=1
ag=ad-w
if ag!=0{u=u+w
v=v+w
ad=ag
goto q
}
goto Q
s:b=2
goto a
t:B=0
goto d
R:B=0
goto d
v:A=1
am=aj-A
if am!=0{y=y+A
z=z+A
aj=am
goto u
}
goto R
f:aO=int32(*_i8(a,uint32(d)))
aq=d
ar=aO
as=ap
goto x
w:ap=0
goto f
y:D=aq+1
au=at
ay=ax
S:az=ay*10-base.I64_extend_i32_u(au)
aP=int32(*_i8(a,uint32(D)))
av=aP-48
if uint32(av)<10{D=D+1
au=av
ay=az
goto S
}
E=az
goto z
A:F=0-E
goto B
C:aw=1
goto D
}
func Fn10974(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,g,e,h,c,i,j,k,d,l,n,o,p,f,q int32
b=Fn11462(m,(l1+28)&-8)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+16)=l1
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
e=b+20
if l1!=0{goto c
}
d:h=0
*_u8(a,uint32(l1+e))=uint8(h)
c=Fn11470(m,1,44)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*_u8(a,uint32(b)+4))
if j&64==0{goto e
}
f: *_i32(a,uint32(c)+12)=l3
*_i32(a,uint32(c))=b
*_i32(a,uint32(c)+4)=l4& -61456
if l3!=0{goto g
}
d=16384
h: *_i32(a,uint32(c)+20)=d
l=Fn11462(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(c)+40)=l2
*_i32(a,uint32(c)+16)=l
o=int32(*_u8(a,uint32(b)+4))
if o&64!=0{goto b
}
p= *_i32(a,uint32(b))
f=p-1
*_i32(a,uint32(b))=f
if f!=0{goto b
}
Fn11415(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:return c
a:return 0
c:base.MemoryCopy(m,e,l0,l1)
goto d
e:k= *_i32(a,uint32(b))
*_i32(a,uint32(b))=k+1
goto f
g:d=(l3+4095)& -4096
goto h
}
func Fn11047(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,r,e,s,f,t,u,b,v,c,g,h,w,i int32
var j,k,x,l,y,z,A,d,B,C,D,n,E,F int32
_=C
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
r=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if r==0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[100]))
s= *_i32(a,uint32(e))
f=s-1
*_i32(a,uint32(e))=f
if f!=0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[100]))
Fn13802(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:b=Fn13254(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[99]))=775
*(*int32)(unsafe.Add(a,_consts[100]))=b
c= *(*int32)(unsafe.Add(a,_consts[101]))
if c==0{d=b
goto c
}
g=69
h=Fn37989(m,c,g)
a=m.M
w=int32(*_u8(a,uint32(h)))
if w==g{goto e
}
i=0
f:if i==0{goto g
}
h:y= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[y].(func(*base.Module,int32))(m,28086424)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[100]))
d=A
c:Fn11050(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn13286(m,28089216,l0,28086424)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[100]))
E= *_i32(a,uint32(n))
*_i32(a,uint32(n))=E+1
F=m.G0
m.G0=F+32
return 0
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:i=h
goto f
g:j=101
k=Fn37989(m,c,j)
a=m.M
x=int32(*_u8(a,uint32(k)))
if x==j{goto i
}
l=0
j:if l==0{d=b
goto c
}
goto h
i:l=k
goto j
}
func Fn11153(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,c,d,l,n,o,g,b,p,h,q,i,r,s,t,j int32
var u,v,w,k,x,y,z,A,B,C,D,E,F,G,H,e int32
var I int64
_,_,_=v,x,D
f= -1
if l1==4{e=f
goto b
}
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c))
if d==0{e=f
goto b
}
l= *_i32(a,uint32(d))
if l==27830688{goto c
}
if l2==0{goto d
}
b=Fn11160(m,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto e
}
s= *_i32(a,uint32(c))
t= *_i32(a,uint32(s)+4)
j= *_i32(a,uint32(t))
u= *_i32(a,uint32(j)+16)
v=Fn11217(m,b,j+20,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k= *_i32(a,uint32(c))
I= *_i64(a,uint32(k)+120)
x=Fn11206(m,k,3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c))=b
*_i32(a,uint32(b)+156)=l0
z=int32(*_u16(a,uint32(b)+80))
A=z|16
*_u16(a,uint32(b)+80)=uint16(A)
B= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+100)=B|128
C= *_i32(a,uint32(c))
D=Fn11225(m,C,I,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(c))
G=Fn11115(m,F,l1,l2,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=G
b:return e
c:n=Fn11115(m,d,l1,l2,0)
a=m.M
o=m.ExcPending
if o==0{return n
}
a:return 0
d:if l1|l2!=0{goto f
}
g=0
g:return g
f:g= -1
goto g
e:h= *_i32(a,uint32(l0)+116)
if h!=0{goto h
}
i=0
i:Fn11192(m,0,i,8,2,1,17,9474082,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return-1
h:q= *_i32(a,uint32(h)+20)
i=q
goto i
}
func Fn11203(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,f,b,g,o,c,h,p,q,d,i,r,e,s,t,j int32
var u,v,w,x,k,l int32
n=Fn37997(m,l0)
a=m.M
f=Fn13251(m,28089568,l0,n)
a=m.M
if f==0{goto a
}
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(b)+16)
o= *(*int32)(unsafe.Add(a,_consts[74]))
if g!=o{goto b
}
if l1!=0{goto c
}
d:return 0
a:return 2
b:return 1
c:c= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1))=c
h= *(*int32)(unsafe.Add(a,_consts[103]))
if h!=0{goto e
}
f:u= *_i32(a,uint32(b))
*_i32(a,uint32(b))=u+1
v=Fn13502(m,c,g)
a=m.M
w=m.ExcPending
if w!=0{goto g
}
x= *_i32(a,uint32(l1))
k=x
l=v
h: *_i32(a,uint32(k)+104)=l
goto d
e:p= *(*int32)(unsafe.Add(a,_consts[104]))
q= *(*int32)(unsafe.Add(a,_consts[105]))
d=q
i=h
i:r=int32(*_u8(a,uint32(d+8)))
if r==0{goto j
}
e= *_i32(a,uint32(d))
s= *_i32(a,uint32(e)+20)
if s==c{t= *_i32(a,uint32(e))
*_i32(a,uint32(e))=t+1
k=c
l=e
goto h
}
j:j=i-1
if j!=0{d=d+(32-p<<2&16)
i=j
goto i
}
goto f
g:return 0
}
func Fn11317(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,e,s,t,G,H,I,u,c,i,f,J,j,k,d,v int32
var l,w,x,y,n,K,z,A,B,L,b,N,O,P,Q,o int32
var p,R,C,S,g int32
var D,q,E,r,h,T int64
F=m.G0
e=F-16
m.G0=e
s= -1
t=int32(*_u8(a,uint32(l0)+8))
if 2<=uint32(t-1){goto e
}
*_i32(a,uint32(l0)+8)=508
G=Fn13254(m)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
*_i32(a,uint32(l0))=G
f:I=int32(*_u8(a,uint32(l2)+8))
if I!=6{g=s
goto d
}
u= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l2))
i=int32(*_i8(a,uint32(c)+20))
if 57<i{goto b
}
f= *_i32(a,uint32(c)+16)
if i<=47{goto g
}
h:j=c+20
k=e+8
d=0
v=int32(*_u8(a,uint32(j)))
l=base.B2i32(v==45)
w=j+l
D=int64(*_i8(a,uint32(w)))
if base.B2i32(1<uint32(f))&base.B2i32(D==48)!=0{b=d
goto a
}
if 19<f-l{b=d
goto a
}
q=D-48
*_i64(a,uint32(k))=q
if v==45{goto i
}
x=1
j:if f!=x{goto k
}
h=q
l:L=int32(*_u8(a,uint32(j)))
if L==45{goto m
}
if h<0{b=d
goto a
}
n:b=1
a:if b==0{goto b
}
T= *_i64(a,uint32(e)+8)
N=Fn13303(m,u,T,l1)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
o=N
o:p=0
R=int32(*_u8(a,uint32(o)+9))
if R==p{g=p
goto d
}
C= *_i32(a,uint32(o))
S= *_i32(a,uint32(C))
*_i32(a,uint32(C))=S+1
g=p
d:m.G0=e+16
return g
e:if t==252{goto f
}
g=s
goto d
c:return 0
b:P=Fn13286(m,u,c,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
o=P
goto o
g:if i!=45{goto b
}
J=int32(*_u8(a,uint32(c)+21))
if uint32((J-58)&255)<246{goto b
}
goto h
i:x=2
goto j
k:y=l^ -1+f
E=q
n=w+1
p:K=int32(*_u8(a,uint32(n)))
z=K-48
if 9<uint32(z&255){b=d
goto a
}
r=E*10+base.I64_extend_i32_u(z)&255
*_i64(a,uint32(k))=r
A=1
B=y-A
if B!=0{y=B
E=r
n=n+A
goto p
}
h=r
goto l
m:if h-1<0{b=d
goto a
}
*_i64(a,uint32(k))=0-h
goto n
}
func Fn11386(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,l,aa,B,n,C,g,h,D,ab,ac,E,o,F,p,i int32
var ad,G,q,ae,H,r,I,j,k,J,af,ag,K,s,L,t int32
var e,ah,N,d,ai,aj,ak,al,am,an,O,f,P,Q,ao,c int32
var R,S,T,u,v,U,ap,V,aq,W,w,X,x,ar,b int32
var Y,as,at,y,au,Z,av,aw,z,ax int64
_,_=as,av
if l0==0{goto k
}
A=l0+216
Y= *_i64(a,uint32(l2)+8)
if Y==0{goto l
}
y=Y
m:l= *_i32(a,uint32(A)+16)
aa= *_i32(a,uint32(A)+12)
B= *_i32(a,uint32(l+(aa|base.I32_wrap_i64(y))<<2))
if B== -1{goto n
}
n=B+l
C= *_i32(a,uint32(n)+24)
if C==l2{p=n
goto f
}
g=n
h=C
o:au= *_i64(a,uint32(g)+16)
if au!=y{goto b
}
if h==0{goto b
}
D= *_i32(a,uint32(h)+16)
ab= *_i32(a,uint32(l2)+16)
if D!=ab{goto b
}
ac=Fn37983(m,h+20,l2+20,D)
a=m.M
if ac==0{p=g
goto f
}
b:E= *_i32(a,uint32(g)+12)
if E== -1{goto p
}
o=E+l
F= *_i32(a,uint32(o)+24)
if F!=l2{g=o
h=F
goto o
}
p=o
f:i=p
g:if i!=0{ad= *_i32(a,uint32(i))
return ad
}
k:G= *(*int32)(unsafe.Add(a,_consts[106]))
Z= *_i64(a,uint32(l2)+8)
if Z==0{goto q
}
z=Z
r:q= *_i32(a,uint32(G)+16)
ae= *_i32(a,uint32(G)+12)
H= *_i32(a,uint32(q+(ae|base.I32_wrap_i64(z))<<2))
if H== -1{goto s
}
r=H+q
I= *_i32(a,uint32(r)+24)
if I==l2{t=r
goto h
}
j=r
k=I
t:ax= *_i64(a,uint32(j)+16)
if ax!=z{goto c
}
if k==0{goto c
}
J= *_i32(a,uint32(k)+16)
af= *_i32(a,uint32(l2)+16)
if J!=af{goto c
}
ag=Fn37983(m,k+20,l2+20,J)
a=m.M
if ag==0{t=j
goto h
}
c:K= *_i32(a,uint32(j)+12)
if K== -1{goto u
}
s=K+q
L= *_i32(a,uint32(s)+24)
if L!=l2{j=s
k=L
goto t
}
t=s
h:e=t
i:if e==0{goto d
}
if l1!=0{goto v
}
N=0
w:d= *_i32(a,uint32(e))
ai=int32(*_u8(a,uint32(d)+17))
if ai&4!=0{goto x
}
y:an=int32(*_u8(a,uint32(d)))
if an!=2{b=d
goto a
}
O= *_i32(a,uint32(d)+360)
if O==0{goto d
}
if O==N{b=d
goto a
}
d:f=0
if l1==f{b=f
goto a
}
P= *_i32(a,uint32(l1)+12)
if P==0{b=f
goto a
}
Q= *_i32(a,uint32(P)+4)
ao= *_i32(a,uint32(Q)+16)
c= *_i32(a,uint32(l2)+16)
if ao!=c{b=f
goto a
}
R=20
S=Q+R
T=l2+R
if S==T{goto z
}
if c==0{goto e
}
u=S
v=T
U=c
A:ap=int32(*_u8(a,uint32(u)))
V=int32(*_u8(a,uint32(ap)+uint32(_consts[97])))
aq=int32(*_u8(a,uint32(v)))
W=int32(*_u8(a,uint32(aq)+uint32(_consts[97])))
if V==W{goto B
}
x=V-W
j:if x!=0{b=f
goto a
}
ar= *_i32(a,uint32(l1)+12)
b=ar
a:return b
l:as=Fn13772(m,l2)
a=m.M
at= *_i64(a,uint32(l2)+8)
y=at
goto m
n:i=0
goto g
p:i=0
goto g
q:av=Fn13772(m,l2)
a=m.M
aw= *_i64(a,uint32(l2)+8)
z=aw
goto r
s:e=0
goto i
u:e=0
goto i
v:ah= *_i32(a,uint32(l1)+104)
N=ah
goto w
x:aj=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if aj&16!=0{goto d
}
ak= *(*int32)(unsafe.Add(a,_consts[108]))
al= *(*int32)(unsafe.Add(a,_consts[109]))
am= *_i32(a,uint32(al)+16)
if uint32((e-am)>>5)<uint32(ak){b=d
goto a
}
goto y
z:x=0
goto j
e:x=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto j
B:w=1
X=U-w
if X!=0{u=u+w
v=v+w
U=X
goto A
}
goto e
goto e
}
func Fn11489(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,n,d,e,j,o,p,q,k,r,c,s,f,g,l int32
var h,t,u,v int32
b= *(*int32)(unsafe.Add(a,_consts[110]))
i=Fn11431(m,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l0!=0{goto c
}
d:return i
a:return 0
e:Fn11412(m,9034478)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Fn11412(m,9034478)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:d=int32(*_u8(a,uint32(b)+240))
e=l0-d
j=e&2097151
if j==0{goto g
}
k=e& -2097152
r= *_i32(a,uint32(k))
if r!=b{goto f
}
c= *_i32(a,uint32(k|int32(uint32(j)>>10)&2044)+432)
if c<0{goto h
}
if uint32(c)<=1073741823{goto e
}
f=c<<12&4190208
g=d
b:l=f-g<<1
if uint32(l)<uint32(l1){goto i
}
h=l1
j:if h!=0{goto k
}
l:Fn11490(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto d
g:o=Fn11432(m,b,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(b)+240))
f=o
g=q
goto b
h:s= *_i32(a,uint32(c&31<<2)+uint32(_consts[111]))
f=s
g=d
goto b
i:h=l
goto j
k:base.MemoryCopy(m,i,l0,h)
goto l
}
func Fn11664(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,k,l,h,d,n,i,o,p,j,c,r,q,f,s,e int32
var g int32
b= *_i32(a,uint32(l0)+8)
if uint32(b)<4{goto b
}
if 1<uint32(base.I32_popcnt(b)){goto c
}
k=b<<2+12
l=b<<3
h=l+16
d= *(*int32)(unsafe.Add(a,_consts[112]))
n= *_i32(a,uint32(d)+4)
i= *_i32(a,uint32(d))
if uint32(h)<=uint32(n-i){goto d
}
o=l+32
p=n-d
if uint32(p)<uint32(o){goto e
}
j=p
f:c=Fn11462(m,j)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
*_i32(a,uint32(c)+8)=d
*(*int32)(unsafe.Add(a,_consts[112]))=c
*_i32(a,uint32(c)+4)=j+c
q=c+16
*_i32(a,uint32(c))=q+h
f=q
h:if k!=0{goto i
}
j:s= *_i32(a,uint32(f)+8)
e=f
g=s
a: *_i32(a,uint32(e)+8)=g+1
*_i32(a,uint32(e+g<<2)+12)=l1
return e
b:e=l0
g=b
goto a
c:e=l0
g=b
goto a
d: *_i32(a,uint32(d))=i+h
f=i
goto h
e:j=o
goto f
g:return 0
i:base.MemoryCopy(m,f,l0,k)
goto j
}
func Fn11954(m*base.Module,l0 int32){a:=m.M
var f,c,b,h,i,j,k,l,e,g,d,n,o,p,q int32
var r,s int64
_,_=k,p
f=0
c=m.G0
b=c+ -64
m.G0=b
h= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=h|8192
*_i32(a,uint32(b)+56)=f
i= *(*int32)(unsafe.Add(a,_consts[113]))
j= *_i32(a,uint32(i)+196)
r= *(*int64)(unsafe.Add(a,_consts[114]))
*_i64(a,uint32(b)+16)=r
k=Fn11611(m,l0,j,c+-16,129,f,c+-48)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
e= *_i32(a,uint32(l0)+348)
if e!=0{goto c
}
d:m.G0=b- -64
return
b:return
c:g=0
*_i32(a,uint32(b)+40)=g
*_i32(a,uint32(b)+24)=g
switch e-13{case 0:goto e
default:case 3:goto f
case 5:d=12
goto a
}
d=int32(1)<<(uint(e)%32)
a: *_i32(a,uint32(b)+28)=d
n= *(*int32)(unsafe.Add(a,_consts[113]))
o= *_i32(a,uint32(n)+92)
s= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=s
p=Fn11611(m,l0,o,c+-32,129,0,c+-56)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto d
f:d=1022
goto a
e:d=2097152
goto a
}
func Fn12307(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,d,q,r,g,s,c,h,e,i,j,t,k,l,u,v int32
var w,n,b,f,x,y,z,o,A,B,C int32
p=m.G0
d=p-16
m.G0=d
q=int32(*_u8(a,uint32(l1)+8))
if q==6{goto g
}
g=Fn13655(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=g
h=g
h:e=int32(*_u8(a,uint32(l2)+24))
i=int32(*_u8(a,uint32(l0)+8))
if i==10{goto i
}
k=l0
l=i
j:switch l&255-2{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:goto p
case 6:goto q
case 7:goto r
case 8,9,13,15:goto s
case 10:goto t
case 11:goto u
case 12:goto v
case 14:goto w
case 16:goto x
case 17:goto y
default:n=8793884
}
z:b=n
a: *_i32(a,uint32(d)+4)=b
*_i32(a,uint32(d))=h
if e<=131{goto A
}
if uint32(e-132)<4{f=8615723
goto d
}
e:f=8615775
d:Fn13876(m,0,f,d)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if c==0{goto c
}
y=int32(*_u8(a,uint32(c)+4))
if y&64!=0{goto c
}
z= *_i32(a,uint32(c))
o=z-1
*_i32(a,uint32(c))=o
if o!=0{goto c
}
Fn11415(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c:B=int32(*_u8(a,uint32(l2)+27))
if B!=0{goto B
}
C:m.G0=d+16
return
g:r= *_i32(a,uint32(l1))
c=0
h=r
goto h
b:return
x:n=8787396
goto z
l:b=8879606
goto a
k:b=8905609
goto a
s:base.Wasm_trap_unreachable()
for{}
y:b=8524527
goto a
w:b=9023364
goto a
v:b=9017202
goto a
p:b=8423666
goto a
u:b=8952703
goto a
t:b=8952984
goto a
r:b=8987399
goto a
o:b=8850815
goto a
n:b=8524692
goto a
m:b=8482294
goto a
q:u= *_i32(a,uint32(k))
v= *_i32(a,uint32(u)+16)
w= *_i32(a,uint32(v)+4)
b=w+20
goto a
i:j= *_i32(a,uint32(l0))
t=int32(*_u8(a,uint32(j)+16))
k=j+8
l=t
goto j
A:switch e-85{case 0,3:goto f
case 1,2:goto e
default:}
if e==32{goto f
}
if e!=94{goto e
}
f:f=8615684
goto d
B:C= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l3+C)+8)=1
goto C
}
func Fn12551(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,s,b,c,h,i,t,d,e,j,u,k,l,v int32
var w,x,y,z,A,B,f,g,C,n,D,o,E,F,G,H int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
*_i32(a,uint32(l0))=l1
s= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(l1)+4)
c=l0+b
h=int32(*_u8(a,uint32(c)+8))
if h==12{goto e
}
d=c
e=h
f:if e!=8{goto g
}
k=d
h:l= *_i32(a,uint32(k))
v= *_i32(a,uint32(s))
w= *_i32(a,uint32(l0)+40)
x= *_i32(a,uint32(l1)+16)
y= *_i32(a,uint32(l)+20)
z= *_i32(a,uint32(y)+44)
m.T0[z].(func(*base.Module,int32,int32,int32))(m,l,v,w+x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l1)+4)
f=B
b:g=l0+f
C=int32(*_u8(a,uint32(g)+9))
if C==0{goto c
}
n= *_i32(a,uint32(g))
D= *_i32(a,uint32(n))
o=D-1
*_i32(a,uint32(n))=o
if o!=0{goto c
}
E= *_i32(a,uint32(g))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *_i32(a,uint32(l0))
H=m.G0
m.G0=H+32
return G+28
d:base.Wasm_trap_unreachable()
for{}
e:i= *_i32(a,uint32(c))
t=int32(*_u8(a,uint32(i)+8))
d=i
e=t
goto f
g:if e!=10{f=b
goto b
}
j= *_i32(a,uint32(d))
u=int32(*_u8(a,uint32(j)+16))
if u!=8{f=b
goto b
}
k=j+8
goto h
a:return 0
}
func Fn12802(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,e,n,o,p,q,b,r,s,t,c,f,u,v,i,j int32
var w,g,k,x,d,y,h int32
var z int64
l=m.G0
e=l-16
m.G0=e
*_i32(a,uint32(l0))=l1
n= *_i32(a,uint32(l1)+8)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(l0)+40)
q= *_i32(a,uint32(l1)+12)
b=Fn12109(m,l0+4,o,e+12,p+q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto d
}
t= *_i32(a,uint32(l1)+4)
c=l0+t
f= *_i32(a,uint32(c)+8)
if f==0{goto e
}
if f&65280==0{d=c
goto b
}
if f&255==10{goto f
}
g=c
g:k= *_i32(a,uint32(g))
x= *_i32(a,uint32(k))
*_i32(a,uint32(k))=x+1
d=g
b:z= *_i64(a,uint32(d))
y= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=y
*_i64(a,uint32(b))=z
h=l1+28
c:m.G0=e+16
return h
a:return 0
d:s= *_i32(a,uint32(l0))
h=s
goto c
e: *_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+8)=1
v= *_i32(a,uint32(l0))
h=v+28
goto c
f:i= *_i32(a,uint32(c))
j=i+8
w=int32(*_u8(a,uint32(i)+17))
if w==0{d=j
goto b
}
g=j
goto g
}
func Fn12865(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,o,c,p,e,f,q,r,s,b,t,g,u,v int32
var w,x,y,h,z,A,d,B,i,C,j,D,E,F,G int32
_,_=r,v
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l1)+4)
c=l0+o
p=int32(*_u8(a,uint32(c)+8))
if p==6{goto f
}
b=Fn13655(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g= *_i32(a,uint32(b)+16)
if g!=0{goto g
}
c:x=int32(*_u8(a,uint32(b)+4))
if x&64!=0{goto b
}
y= *_i32(a,uint32(b))
h=y-1
*_i32(a,uint32(b))=h
if h!=0{goto b
}
Fn11415(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:A= *_i32(a,uint32(l1)+4)
d=l0+A
B=int32(*_u8(a,uint32(d)+9))
if B==0{goto d
}
i= *_i32(a,uint32(d))
C= *_i32(a,uint32(i))
j=C-1
*_i32(a,uint32(i))=j
if j!=0{goto d
}
D= *_i32(a,uint32(d))
Fn13802(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d:F= *_i32(a,uint32(l0))
G=m.G0
m.G0=G+32
return F+28
e:base.Wasm_trap_unreachable()
for{}
f:e= *_i32(a,uint32(c))
f= *_i32(a,uint32(e)+16)
if f==0{goto b
}
q= *(*int32)(unsafe.Add(a,_consts[115]))
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,e+20,f)
a=m.M
s=m.ExcPending
if s==0{goto b
}
a:return 0
g:u= *(*int32)(unsafe.Add(a,_consts[115]))
v=m.T0[u].(func(*base.Module,int32,int32)int32)(m,b+20,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
goto c
}
func Fn12929(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,j,k,l,n,c,d,o,e,p,q,f,r,s,g int32
var h,t int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
i=int32(*_u8(a,uint32(b)+204))
if i&2!=0{goto c
}
Fn13803(m,b+56)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn13803(m,b+72)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+64)=1
c= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(c))
o= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+80)=e
*_i32(a,uint32(b)+76)=o
*_i32(a,uint32(b)+72)=d
if e&65280!=0{goto d
}
f=e
e:if f&255!=4{goto b
}
h= *_i64(a,uint32(b)+72)
t= *_i64(a,uint32(b)+112)
if h<=t{goto b
}
*_i64(a,uint32(b)+112)=h
b:r=int32(*_u8(a,uint32(l1)+27))
if r!=0{goto f
}
*_i32(a,uint32(b)+104)=0
g: *_i32(a,uint32(l0))=l1
return 1
c:j=Fn12917(m,l0,l1)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
d:p= *_i32(a,uint32(d))
*_i32(a,uint32(d))=p+1
q=int32(*_u8(a,uint32(b)+80))
f=q
goto e
f:s= *_i32(a,uint32(l1)+12)
g=l0+s
*_i32(a,uint32(b)+104)=g
*_i32(a,uint32(g)+8)=1
goto g
}
func Fn12946(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,d,h,i,j,k,c,l,n,o,e,p,q,r,f int32
var s,t,u,v int32
var w int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
g=int32(*_u8(a,uint32(b)+204))
if g&2!=0{goto c
}
c= *_i32(a,uint32(l1)+4)
l=int32(*_u8(a,uint32(c)+8))
if l==7{goto d
}
f=0
Fn13876(m,f,8592899,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(l1)+27))
if t&6==0{goto b
}
u= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+u)+8)=0
b:v= *_i32(a,uint32(l0))
return v
c:d=0
Fn13876(m,d,8642639,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=int32(*_u8(a,uint32(l1)+27))
if i&6==0{goto b
}
j= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+j)+8)=0
k= *_i32(a,uint32(l0))
return k
a:return 0
d:w= *_i64(a,uint32(c))
n= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+128)=n
*_i64(a,uint32(b)+120)=w
o=int32(*_u8(a,uint32(c)+9))
if o!=0{goto e
}
f: *_i32(a,uint32(b)+132)=0
q=int32(*_u8(a,uint32(l1)+27))
if q!=0{goto g
}
h: *_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+104)=0
return 1
e:e= *_i32(a,uint32(c))
p= *_i32(a,uint32(e))
*_i32(a,uint32(e))=p+1
goto f
g:r= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+r)+8)=1
goto h
}
func Fn13333(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,s,l,f,t,g,h,u,n,i,v,j,k,w,o int32
var e,p,x,q,r,c int32
var y int64
d= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(l3))
s= *_i32(a,uint32(l0)+8)
l=s&4
if l!=0{goto c
}
i=3
if uint32(d)<=uint32(b){c=i
goto a
}
v= *_i32(a,uint32(l0)+16)
j=b
k=v+b<<5+8
d:w=int32(*_u8(a,uint32(k)))
if w!=0{e=j
p=i
goto b
}
o=j+1
if d!=o{j=o
k=k+32
goto d
}
c=i
a:return c
b:if uint32(d)<=uint32(e){c=p
goto a
}
if l!=0{goto e
}
x= *_i32(a,uint32(l0)+16)
q=x+e<<5
r= *_i32(a,uint32(q)+24)
if r!=0{goto f
}
y= *_i64(a,uint32(q)+16)
*_i64(a,uint32(l2))=y
g:c=2
goto a
c:f=3
if uint32(d)<=uint32(b){c=f
goto a
}
t= *_i32(a,uint32(l0)+16)
g=b
h=t+b<<4+8
h:u=int32(*_u8(a,uint32(h)))
if u!=0{e=g
p=f
goto b
}
n=g+1
if d!=n{g=n
h=h+16
goto h
}
c=f
goto a
e: *_i64(a,uint32(l2))=base.I64_extend_i32_u(e)
goto g
f: *_i32(a,uint32(l1))=r
return 1
}
func Fn13451(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,l,f,n,o,p,d,g,h,i,e,c,q,r,s int32
var t,u,j,v,w,x int32
k=m.G0
b=k-32
m.G0=b
l=int32(*_u8(a,uint32(l1)+16))
if l&64!=0{goto a
}
f= *_i32(a,uint32(l1)+312)
if f==0{goto c
}
n= *(*int32)(unsafe.Add(a,_consts[116]))
o= *(*int32)(unsafe.Add(a,_consts[117]))
p= *_i32(a,uint32(l1)+328)
d=p
g=f
d:h= *_i32(a,uint32(d))
if h==o{goto a
}
if h==n{goto a
}
i=g-1
if i!=0{d=d+4
g=i
goto d
}
c:e= *_i32(a,uint32(l1)+16)
if e&2!=0{goto e
}
if e&1!=0{goto f
}
if e&268435456!=0{goto g
}
c=8549520
b:q= *(*int32)(unsafe.Add(a,_consts[116]))
r= *_i32(a,uint32(q)+4)
s= *(*int32)(unsafe.Add(a,_consts[118]))
t= *_i32(a,uint32(s)+4)
u= *_i32(a,uint32(l1)+4)
j=16
v= *(*int32)(unsafe.Add(a,_consts[117]))
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b+j))=w
*_i32(a,uint32(b))=c
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(b)+12)=r
Fn13872(m,j,9201826,b)
a=m.M
x=m.ExcPending
if x!=0{goto h
}
base.Wasm_trap_unreachable()
for{}
a:m.G0=b+32
return 0
e:c=8502995
goto b
f:c=8996001
goto b
g:c=8771524
goto b
h:return 0
}
func Fn13544(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,A,U,B,o,V,C,p,D,f,g,E,W,X,F,q int32
var G,r,h,H,Y,Z,e,i,I,J,s,t,u,aa,K,v int32
var b,ab,j,L,k,N,w,ac,ad,d,ae,af,x,O,P,l int32
var Q,n,y,R,c int32
var S,ag,ah,z,ai int64
_=ag
T=m.G0
A=T-16
m.G0=A
U= *_i32(a,uint32(l0)+128)
if U!=0{goto l
}
m:H=0
Y=int32(*_u8(a,uint32(l1)+20))
if Y!=0{c=H
goto a
}
Z= *_i32(a,uint32(l1)+16)
if Z==0{c=H
goto a
}
c= -1
a:m.G0=A+16
return c
n:e= *_i32(a,uint32(h))
i= *_i32(a,uint32(e)+4)
if i&14==0{goto c
}
I= *(*int32)(unsafe.Add(a,_consts[119]))
if I==0{goto o
}
b=I
p:ab= *_i32(a,uint32(e)+20)
if ab==b{goto c
}
if i&8!=0{goto q
}
r:if i&4!=0{goto s
}
af= *_i32(a,uint32(e)+32)
x= *_i32(a,uint32(af)+20)
if b==0{goto t
}
O=1
if x==b{y=O
goto e
}
P=x
u:l= *_i32(a,uint32(P)+8)
if l!=0{goto v
}
w:if l!=0{y=O
goto e
}
Q=b
x:n= *_i32(a,uint32(Q)+8)
if x!=n{goto y
}
f:y=base.B2i32(n!=0)
e:R=y
z:if R==0{goto g
}
c:c=e
goto a
l:B=l0+104
S= *_i64(a,uint32(l1)+8)
if S==0{goto A
}
z=S
B:o= *_i32(a,uint32(B)+16)
V= *_i32(a,uint32(B)+12)
C= *_i32(a,uint32(o+(V|base.I32_wrap_i64(z))<<2))
if C== -1{goto C
}
p=C+o
D= *_i32(a,uint32(p)+24)
if D==l1{r=p
goto h
}
f=p
g=D
D:ai= *_i64(a,uint32(f)+16)
if ai!=z{goto d
}
if g==0{goto d
}
E= *_i32(a,uint32(g)+16)
W= *_i32(a,uint32(l1)+16)
if E!=W{goto d
}
X=Fn37983(m,g+20,l1+20,E)
a=m.M
if X==0{r=f
goto h
}
d:F= *_i32(a,uint32(f)+12)
if F== -1{goto E
}
q=F+o
G= *_i32(a,uint32(q)+24)
if G!=l1{f=q
g=G
goto D
}
r=q
h:h=r
i:if h!=0{goto n
}
goto m
A:ag=Fn13772(m,l1)
a=m.M
ah= *_i64(a,uint32(l1)+8)
z=ah
goto B
C:h=0
goto i
E:h=0
goto i
g:c= -1
goto a
o:J= *(*int32)(unsafe.Add(a,_consts[6]))
if J!=0{goto F
}
G:v=0
j:b=v
goto p
F:s=J
H:t= *_i32(a,uint32(s)+12)
if t!=0{goto I
}
J:K= *_i32(a,uint32(s)+32)
if K!=0{s=K
goto H
}
goto G
I:u= *_i32(a,uint32(t)+12)
aa=int32(*_u8(a,uint32(t)))
if aa!=1{v=u
goto j
}
if u!=0{v=u
goto j
}
goto J
q:j=0
if b==j{d=j
goto b
}
if b==l0{d=j
goto b
}
L=l0
K:k= *_i32(a,uint32(L)+8)
if k!=0{goto L
}
M:if k==0{d=j
goto b
}
N=Fn13325(m,b+104,l1)
a=m.M
if N==0{goto k
}
w= *_i32(a,uint32(N))
ac=int32(*_u8(a,uint32(w)+4))
if ac&4==0{goto k
}
ad= *_i32(a,uint32(w)+20)
if ad==b{d=w
goto b
}
k:d=0
b:if d!=0{goto N
}
if i&1!=0{goto c
}
goto r
L:if b!=k{L=k
goto K
}
goto M
N:c=d
goto a
s:ae= *_i32(a,uint32(e)+20)
if ae!=l0{c=0
goto a
}
goto g
t:R=0
goto z
v:if b!=l{P=l
goto u
}
goto w
y:if n!=0{Q=n
goto x
}
goto f
goto f
}
func Fn13595(m*base.Module,l0 int32){a:=m.M
var b,k,f,l,c,n,o,g,h,p,i,q,d,r,e,j int32
_=q
b= *(*int32)(unsafe.Add(a,_consts[120]))
if b== -1{goto a
}
k=int32(*(*uint8)(unsafe.Add(a,_consts[124])))
if k&2!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[123]))
l= *_i32(a,uint32(f+b<<2))
*(*int32)(unsafe.Add(a,_consts[120]))=l>>1
e=b
j=f
b: *_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(j+e<<2))=l0
return
a:c= *(*int32)(unsafe.Add(a,_consts[121]))
n= *(*int32)(unsafe.Add(a,_consts[122]))
if c!=n{*(*int32)(unsafe.Add(a,_consts[121]))=c+1
r= *(*int32)(unsafe.Add(a,_consts[123]))
e=c
j=r
goto b
}
o= *(*int32)(unsafe.Add(a,_consts[123]))
g= *(*int32)(unsafe.Add(a,_consts[122]))
h=Fn11463(m,o,g<<3)
a=m.M
p=m.ExcPending
if p==0{i=1
*(*int32)(unsafe.Add(a,_consts[122]))=g<<(uint(i)%32)
*(*int32)(unsafe.Add(a,_consts[123]))=h
q=28089752
d= *(*int32)(unsafe.Add(a,_consts[121]))
*_i32(a,uint32(l0)+8)=d
*(*int32)(unsafe.Add(a,_consts[121]))=d+i
*_i32(a,uint32(h+d<<2))=l0
return
}
return
}
func Fn13947(m*base.Module,l0 int32)int32{a:=m.M
var b,r,s,t,u,v,w,c,x,h,y,i,j,d,e,k int32
var z,l,A,n,f,o,g,B,C,D int32
var p,q int64
b= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(b)+56)
switch r-1{case 0:goto f
case 1:goto c
default:}
g: *_i32(a,uint32(b)+56)=0
p=int64(*_i32(a,uint32(l0)+8))
if p<=0{goto b
}
q= *(*int64)(unsafe.Add(a,_consts[125]))
if q<=0{goto b
}
if p<=q{goto b
}
u=257
*_u16(a,uint32(b)+44)=uint16(u)
v=int32(*_u16(a,uint32(l0)+14))
w=int32(*_u16(a,uint32(l0)+12))
*_i32(a,uint32(b)+68)=v+w*100
return 2
c:Fn13945(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto h
}
goto g
f:s= *(*int32)(unsafe.Add(a,_consts[96]))
*_i32(a,uint32(b)+52)=s
goto c
h:return 0
b:c=Fn13251(m,b+112,8518831,6)
a=m.M
if c==0{goto a
}
x=int32(*_u8(a,uint32(c)+8))
if x!=6{goto a
}
h= *_i32(a,uint32(c))
y= *_i32(a,uint32(h)+16)
if y!=12{goto a
}
i=h+20
j=8879809
if i==j{goto i
}
d=i
e=j
k=12
j:z=int32(*_u8(a,uint32(d)))
l=int32(*_u8(a,uint32(z)+uint32(_consts[97])))
A=int32(*_u8(a,uint32(e)))
n=int32(*_u8(a,uint32(A)+uint32(_consts[97])))
if l==n{goto k
}
g=l-n
d:if g!=0{goto a
}
B=int32(*_u16(a,uint32(l0)+12))
if B!=1{goto a
}
C=int32(*_u16(a,uint32(l0)+14))
if C!=1{goto a
}
D=1
*_u8(a,uint32(b)+47)=uint8(D)
a:return 0
i:g=0
goto d
e:g=0
goto d
k:f=1
o=k-f
if o!=0{d=d+f
e=e+f
k=o
goto j
}
goto e
goto e
}
func Fn13956(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,c,b,i,e,j,d,k,f,l,n,o,p,q,g int32
_=n
h=m.G0
c=h-16
m.G0=c
b=Fn11413(m,(l1+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+16)=l1
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
e=b+20
if l1!=0{goto c
}
d:j=0
*_u8(a,uint32(l1+e))=uint8(j)
d=Fn11413(m,(l3+28)&-8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(d)+16)=l3
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=644245094401
f=d+20
if l3!=0{goto e
}
f:l=0
*_u8(a,uint32(l3+f))=uint8(l)
*_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=d
n=Fn13284(m,28117168,b,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+4))
if p&64!=0{goto b
}
q= *_i32(a,uint32(b))
g=q-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
Fn38023(m,b)
a=m.M
b:m.G0=c+16
return
a:return
c:base.MemoryCopy(m,e,l0,l1)
goto d
e:base.MemoryCopy(m,f,l2,l3)
goto f
}
func Fn14054(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var S,aI,bx,by,e5,y,d,e6,l,bz,aJ,bA,e7,bB,T,z int32
var bC,e8,aK,bD,bE,bF,U,e9,bG,bH,aL,bI,fa,bJ,V,A int32
var bK,fb,aM,bL,bM,bN,W,fc,bO,bP,aN,bQ,fd,bR,X,B int32
var bS,fe,aO,bT,bU,bV,Y,ff,bW,bX,aP,bY,fg,bZ,Z,C int32
var b0,fh,aQ,b1,b2,b3,fi,b4,fj,b5,j,o,aR,s,b6,b7 int32
var b8,b9,aS,ca,cb,cc,aT,cd,ce,cf,cg,ch,ci,cj,ck,cl int32
var cm,cn,co,cp,cq,cr,aa,ab,aU,ac,aV,cs,ct,fk,aW,cu int32
var cv,D,ad,ae,aX,cw,aY,cx,cy,cz,cA,cB,t,af,cC,e int32
var fl,cD,fm,cE,fn,cF,fo,cG,fp,cH,fq,cI,fr,cJ,fs,ft int32
var cK,cL,cM,g,cN,aZ,cO,fu,cP,ag,E,cQ,fv,a0,cR,cS int32
var cT,ah,fw,cU,cV,a1,cW,fx,cX,ai,F,cY,fy,a2,cZ,c0 int32
var c1,aj,fz,c2,c3,a3,c4,fA,c5,ak,G,c6,fB,a4,c7,c8 int32
var c9,al,fC,da,db,a5,dc,fD,dd,am,H,de,fE,a6,df,dg int32
var dh,fF,b,u,an,di,fG,p,h,fH,n,dj,a7,dk,fI,dl int32
var ao,I,dm,fJ,a8,dn,do,dp,ap,fK,dq,dr,a9,ds,fL,dt int32
var aq,J,du,fM,ba,dv,dw,dx,ar,fN,dy,dz,bb,dA,fO,dB int32
var as,K,dC,fP,bc,dD,dE,dF,at,fQ,dG,dH,bd,dI,fR,dJ int32
var au,L,dK,fS,be,dL,dM,dN,fT,dO,fU,dP,k,q,bf,v int32
var dQ,dR,dS,dT,bg,dU,dV,dW,bh,dX,dY,dZ,d0,d1,d2,d3 int32
var d4,d5,d6,d7,d8,d9,ea,eb,av,aw,bi,ax,bj,ec,ed,fV int32
var bk,ee,ef,N,ay,az,bl,eg,bm,eh,ei,ej,ek,el,w,aA int32
var em,f,fW,en,fX,eo,fY,ep,fZ,eq,f0,er,f1,es,f2,et int32
var f3,f4,eu,ev,ew,i,ex,bn,ey,f5,ez,aB,O,eA,f6,bo int32
var eB,eC,eD,aC,f7,eE,eF,bp,eG,f8,eH,aD,P,eI,f9,bq int32
var eJ,eK,eL,aE,ga,eM,eN,br,eO,gb,eP,aF,Q,eQ,gc,bs int32
var eR,eS,eT,aG,gd,eU,eV,bt,eW,ge,eX,aH,R,eY,gf,bu int32
var eZ,e0,e1,gg,c,r,gh,bv,bw,gi,gj,e2,gk,e3,gl,e4 int32
var x int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=e8,fb,fe,fh,fv,fy,fB,fE,fJ,fM,fP,fS,f6,f9,gc,gf
_=gh
S=m.G0
aI=S+ -64
m.G0=aI
bx=37
by=Fn37989(m,l0,bx)
a=m.M
e5=int32(*_u8(a,uint32(by)))
if e5==bx{goto t
}
y=0
u:d=0
*_i32(a,uint32(l2))=d
e6=m.G0
l=e6-16
switch d{case 0:goto v
case 1:goto w
default:}
*(*int32)(unsafe.Add(a,_consts[50]))=5
u= -1
c:if u==1{x=1
goto e
}
if y!=0{goto x
}
p=l0
y:h=0
fH=m.G0
n=fH-16
switch int32(1){case 0:goto z
case 1:goto A
default:}
*(*int32)(unsafe.Add(a,_consts[50]))=5
r= -1
d:gh=base.B2i32(r!=1)
if r!=1{goto B
}
bv=2
C:if y==0{x=bv
goto e
}
if r!=1{x=bv
goto e
}
bw=y+1
gi=Fn37980(m,bw,S+-52,10)
a=m.M
gj=m.ExcPending
if gj!=0{goto j
}
*_i32(a,uint32(l2))=gi
e2= *_i32(a,uint32(aI)+12)
if e2==bw{goto k
}
gk=int32(*_u8(a,uint32(e2)))
if gk!=0{goto k
}
x=2
e:m.G0=aI- -64
return x
t:y=by
goto u
a:u=b
goto c
w:b4=int32(*_u8(a,uint32(l0)))
if b4==58{goto D
}
b5=l0
E:j=0
o=b5
aR=b4
s= -1
F:b6=0
if base.B2i32(aR&255==58)&base.B2i32(s<b6)==b6{goto G
}
aT=1
cd=0
*_u16(a,uint32(l|j&7<<(uint(aT)%32)))=uint16(cd)
ce=o+aT
cf=int32(*_u8(a,uint32(o)+1))
if cf==cd{goto H
}
if j!=7{cK=cf
cL=ce
cM=j
goto l
}
I:u=0
goto c
v:bz=int32(*_i8(a,uint32(l0)))
aJ=bz-48
if 9<uint32(aJ){b=d
goto a
}
bA=int32(*_i8(a,uint32(l0)+1))
if 9<uint32(bA-48){goto J
}
if bz==48{b=d
goto a
}
e7=int32(*_i8(a,uint32(l0)+2))
bB=48
T=e7-bB
z=10
bC=aJ*z+bA-bB
e8=base.B2i32(uint32(T)<uint32(z))
if uint32(T)<uint32(z){goto K
}
aK=bC
L:if 255<uint32(aK){b=d
goto a
}
if uint32(T)<uint32(z){goto M
}
bD=2
N:bE=aK
bF=bD
O: *_u8(a,uint32(l1))=uint8(bE)
U=l0+bF
e9=int32(*_u8(a,uint32(U)))
if e9!=46{b=d
goto a
}
bG=U+1
bH=int32(*_i8(a,uint32(bG)))
aL=bH-48
if 9<uint32(aL){b=d
goto a
}
bI=int32(*_i8(a,uint32(U)+2))
if 9<uint32(bI-48){goto P
}
if bH==48{b=d
goto a
}
fa=int32(*_i8(a,uint32(U)+3))
bJ=48
V=fa-bJ
A=10
bK=aL*A+bI-bJ
fb=base.B2i32(uint32(V)<uint32(A))
if uint32(V)<uint32(A){goto Q
}
aM=bK
R:if 255<uint32(aM){b=d
goto a
}
if uint32(V)<uint32(A){goto S
}
bL=2
T:bM=aM
bN=bL
U: *_u8(a,uint32(l1)+1)=uint8(bM)
W=bN+bG
fc=int32(*_u8(a,uint32(W)))
if fc!=46{b=d
goto a
}
bO=W+1
bP=int32(*_i8(a,uint32(bO)))
aN=bP-48
if 9<uint32(aN){b=d
goto a
}
bQ=int32(*_i8(a,uint32(W)+2))
if 9<uint32(bQ-48){goto V
}
if bP==48{b=d
goto a
}
fd=int32(*_i8(a,uint32(W)+3))
bR=48
X=fd-bR
B=10
bS=aN*B+bQ-bR
fe=base.B2i32(uint32(X)<uint32(B))
if uint32(X)<uint32(B){goto W
}
aO=bS
X:if 255<uint32(aO){b=d
goto a
}
if uint32(X)<uint32(B){goto Y
}
bT=2
Z:bU=aO
bV=bT
aa: *_u8(a,uint32(l1)+2)=uint8(bU)
Y=bV+bO
ff=int32(*_u8(a,uint32(Y)))
if ff!=46{b=d
goto a
}
bW=Y+1
bX=int32(*_i8(a,uint32(bW)))
aP=bX-48
if 9<uint32(aP){b=d
goto a
}
bY=int32(*_i8(a,uint32(Y)+2))
if uint32(bY-48)<=9{goto ab
}
b2=aP
b3=1
ac: *_u8(a,uint32(l1)+3)=uint8(b2)
fi=int32(*_u8(a,uint32(bW+b3)))
u=base.B2i32(fi==0)
goto c
J:bE=aJ
bF=1
goto O
K:aK=T+bC*z
goto L
M:bD=3
goto N
P:bM=aL
bN=1
goto U
Q:aM=V+bK*A
goto R
S:bL=3
goto T
V:bU=aN
bV=1
goto aa
W:aO=X+bS*B
goto X
Y:bT=3
goto Z
ab:if bX==48{b=d
goto a
}
fg=int32(*_i8(a,uint32(Y)+3))
bZ=48
Z=fg-bZ
C=10
b0=aP*C+bY-bZ
fh=base.B2i32(uint32(Z)<uint32(C))
if uint32(Z)<uint32(C){goto ad
}
aQ=b0
ae:if 255<uint32(aQ){b=d
goto a
}
if uint32(Z)<uint32(C){goto af
}
b1=2
ag:b2=aQ
b3=b1
goto ac
ad:aQ=Z+b0*C
goto ae
af:b1=3
goto ag
D:fj=int32(*_u8(a,uint32(l0)+1))
if fj==58{b5=l0+1
goto E
}
u=0
goto c
ah:g=0
cN=int32(*_i8(a,uint32(t)))
aZ=cN-48
if 9<uint32(aZ){b=g
goto a
}
cO=int32(*_i8(a,uint32(t)+1))
if 9<uint32(cO-48){goto ai
}
if cN==48{b=g
goto a
}
fu=int32(*_i8(a,uint32(t)+2))
cP=48
ag=fu-cP
E=10
cQ=aZ*E+cO-cP
fv=base.B2i32(uint32(ag)<uint32(E))
if uint32(ag)<uint32(E){goto aj
}
a0=cQ
ak:if 255<uint32(a0){b=g
goto a
}
if uint32(ag)<uint32(E){goto al
}
cR=2
am:cS=a0
cT=cR
an: *_u8(a,uint32(l1)+12)=uint8(cS)
ah=t+cT
fw=int32(*_u8(a,uint32(ah)))
if fw!=46{b=g
goto a
}
cU=ah+1
cV=int32(*_i8(a,uint32(cU)))
a1=cV-48
if 9<uint32(a1){b=g
goto a
}
cW=int32(*_i8(a,uint32(ah)+2))
if 9<uint32(cW-48){goto ao
}
if cV==48{b=g
goto a
}
fx=int32(*_i8(a,uint32(ah)+3))
cX=48
ai=fx-cX
F=10
cY=a1*F+cW-cX
fy=base.B2i32(uint32(ai)<uint32(F))
if uint32(ai)<uint32(F){goto ap
}
a2=cY
aq:if 255<uint32(a2){b=g
goto a
}
if uint32(ai)<uint32(F){goto ar
}
cZ=2
as:c0=a2
c1=cZ
at: *_u8(a,uint32(l1)+13)=uint8(c0)
aj=c1+cU
fz=int32(*_u8(a,uint32(aj)))
if fz!=46{b=g
goto a
}
c2=aj+1
c3=int32(*_i8(a,uint32(c2)))
a3=c3-48
if 9<uint32(a3){b=g
goto a
}
c4=int32(*_i8(a,uint32(aj)+2))
if 9<uint32(c4-48){goto au
}
if c3==48{b=g
goto a
}
fA=int32(*_i8(a,uint32(aj)+3))
c5=48
ak=fA-c5
G=10
c6=a3*G+c4-c5
fB=base.B2i32(uint32(ak)<uint32(G))
if uint32(ak)<uint32(G){goto av
}
a4=c6
aw:if 255<uint32(a4){b=g
goto a
}
if uint32(ak)<uint32(G){goto ax
}
c7=2
ay:c8=a4
c9=c7
az: *_u8(a,uint32(l1)+14)=uint8(c8)
al=c9+c2
fC=int32(*_u8(a,uint32(al)))
if fC!=46{b=g
goto a
}
da=al+1
db=int32(*_i8(a,uint32(da)))
a5=db-48
if 9<uint32(a5){b=g
goto a
}
dc=int32(*_i8(a,uint32(al)+2))
if uint32(dc-48)<=9{goto aA
}
dg=a5
dh=1
aB: *_u8(a,uint32(l1)+15)=uint8(dg)
fF=int32(*_u8(a,uint32(da+dh)))
b=base.B2i32(fF==0)
goto a
l:j=j+1
o=cL
aR=cK
s=cM
goto F
aC:ft=int32(*_u8(a,uint32(aU)+1))
cK=ft
cL=aU+1
cM=s
goto l
f:cC=int32(*_u16(a,uint32(l)))
e=8
fl=cC<<(uint(e)%32)|int32(uint32(cC)>>(uint(e)%32))
*_u16(a,uint32(l1))=uint16(fl)
cD=int32(*_u16(a,uint32(l)+2))
fm=cD<<(uint(e)%32)|int32(uint32(cD)>>(uint(e)%32))
*_u16(a,uint32(l1)+2)=uint16(fm)
cE=int32(*_u16(a,uint32(l)+4))
fn=cE<<(uint(e)%32)|int32(uint32(cE)>>(uint(e)%32))
*_u16(a,uint32(l1)+4)=uint16(fn)
cF=int32(*_u16(a,uint32(l)+6))
fo=cF<<(uint(e)%32)|int32(uint32(cF)>>(uint(e)%32))
*_u16(a,uint32(l1)+6)=uint16(fo)
cG=int32(*_u16(a,uint32(l)+8))
fp=cG<<(uint(e)%32)|int32(uint32(cG)>>(uint(e)%32))
*_u16(a,uint32(l1)+8)=uint16(fp)
cH=int32(*_u16(a,uint32(l)+10))
fq=cH<<(uint(e)%32)|int32(uint32(cH)>>(uint(e)%32))
*_u16(a,uint32(l1)+10)=uint16(fq)
cI=int32(*_u16(a,uint32(l)+12))
fr=cI<<(uint(e)%32)|int32(uint32(cI)>>(uint(e)%32))
*_u16(a,uint32(l1)+12)=uint16(fr)
cJ=int32(*_u16(a,uint32(l)+14))
fs=cJ<<(uint(e)%32)|int32(uint32(cJ)>>(uint(e)%32))
*_u16(a,uint32(l1)+14)=uint16(fs)
if af==0{goto ah
}
u=1
goto c
m:cw=1
aY=l+aX<<(uint(cw)%32)
cx=(D-aX)<<(uint(cw)%32)+2
if cx!=0{goto aD
}
aE:if 6<D{t=ad
af=ae
goto f
}
cy=1
cz=7-D
if cz<=cy{goto aF
}
cA=cz
aG:cB=cA<<1
if cB==0{t=ad
af=ae
goto f
}
base.MemoryFill(m,aY,int32(0),cB)
t=ad
af=ae
goto f
g: *_u16(a,uint32(l|j&7<<1))=uint16(aa)
aU=o+ab
ac=int32(*_u8(a,uint32(aU)))
if ac==0{goto aH
}
aV=0
if j==7{b=aV
goto a
}
if ac==58{goto aC
}
if ac!=46{b=aV
goto a
}
if base.B2i32(s<0)&base.B2i32(uint32(j)<=5)!=0{b=aV
goto a
}
cs=1
ct=j+cs
fk=0
*_u16(a,uint32(l|ct&7<<(uint(cs)%32)))=uint16(fk)
aW=ct
n:cu=0
cv=base.B2i32(ac==cu)
if s<cu{t=o
af=cv
goto f
}
D=aW
ad=o
ae=cv
aX=s
goto m
o:ch=4
ci=cg+aS<<(uint(ch)%32)
cj=int32(*_i8(a,uint32(o)+2))
ck=cj-48
if 10<=uint32(ck){goto aI
}
cm=ck
aJ:cn=ci<<(uint(ch)%32)+cm
co=int32(*_i8(a,uint32(o)+3))
cp=co-48
if 10<=uint32(cp){goto aK
}
cr=cp
aL:aa=cn<<4+cr
ab=4
goto g
aM:cg=cc-87
goto o
G:b7=base.I32_extend8_s(aR)
b8=b7-48
if 10<=uint32(b8){goto aN
}
aS=b8
aO:ca=int32(*_i8(a,uint32(o)+1))
cb=ca-48
if uint32(cb)<10{cg=cb
goto o
}
cc=ca|32
if uint32(cc-97)<=5{goto aM
}
aa=aS
ab=1
goto g
aN:b9=b7|32
if 5<uint32(b9-97){goto I
}
aS=b9-87
goto aO
H:D=j
ad=ce
ae=aT
aX=j
goto m
aP:aa=cn
ab=3
goto g
aQ:aa=ci
ab=2
goto g
aI:cl=cj|32
if 5<uint32(cl-97){goto aQ
}
cm=cl-87
goto aJ
aK:cq=co|32
if 5<uint32(cq-97){goto aP
}
cr=cq-87
goto aL
aH:if 0<=s{aW=j
goto n
}
if j==7{aW=j
goto n
}
u=0
goto c
aD:base.MemoryCopy(m,aY-D<<1+14,aY,cx)
goto aE
aF:cA=cy
goto aG
ai:cS=aZ
cT=1
goto an
aj:a0=ag+cQ*E
goto ak
al:cR=3
goto am
ao:c0=a1
c1=1
goto at
ap:a2=ai+cY*F
goto aq
ar:cZ=3
goto as
au:c8=a3
c9=1
goto az
av:a4=ak+c6*G
goto aw
ax:c7=3
goto ay
aA:if db==48{b=g
goto a
}
fD=int32(*_i8(a,uint32(al)+3))
dd=48
am=fD-dd
H=10
de=a5*H+dc-dd
fE=base.B2i32(uint32(am)<uint32(H))
if uint32(am)<uint32(H){goto aR
}
a6=de
aS:if 255<uint32(a6){b=g
goto a
}
if uint32(am)<uint32(H){goto aT
}
df=2
aU:dg=a6
dh=df
goto aB
aR:a6=am+de*H
goto aS
aT:df=3
goto aU
x:an=y-l0
if 45<uint32(an){x=0
goto e
}
if an!=0{goto aV
}
aW:di=S+ -48
fG=0
*_u8(a,uint32(di+an))=uint8(fG)
p=di
goto y
aV:base.MemoryCopy(m,S+-48,l0,an)
goto aW
b:r=c
goto d
A:dO=int32(*_u8(a,uint32(p)))
if dO==58{goto aX
}
dP=p
aY:k=0
q=dP
bf=dO
v= -1
aZ:dQ=0
if base.B2i32(bf&255==58)&base.B2i32(v<dQ)==dQ{goto a0
}
bh=1
dX=0
*_u16(a,uint32(n|k&7<<(uint(bh)%32)))=uint16(dX)
dY=q+bh
dZ=int32(*_u8(a,uint32(q)+1))
if dZ==dX{goto a1
}
if k!=7{eu=dZ
ev=dY
ew=k
goto p
}
a2:r=0
goto d
z:dj=int32(*_i8(a,uint32(p)))
a7=dj-48
if 9<uint32(a7){c=h
goto b
}
dk=int32(*_i8(a,uint32(p)+1))
if 9<uint32(dk-48){goto a3
}
if dj==48{c=h
goto b
}
fI=int32(*_i8(a,uint32(p)+2))
dl=48
ao=fI-dl
I=10
dm=a7*I+dk-dl
fJ=base.B2i32(uint32(ao)<uint32(I))
if uint32(ao)<uint32(I){goto a4
}
a8=dm
a5:if 255<uint32(a8){c=h
goto b
}
if uint32(ao)<uint32(I){goto a6
}
dn=2
a7:do=a8
dp=dn
a8: *_u8(a,uint32(l1))=uint8(do)
ap=p+dp
fK=int32(*_u8(a,uint32(ap)))
if fK!=46{c=h
goto b
}
dq=ap+1
dr=int32(*_i8(a,uint32(dq)))
a9=dr-48
if 9<uint32(a9){c=h
goto b
}
ds=int32(*_i8(a,uint32(ap)+2))
if 9<uint32(ds-48){goto a9
}
if dr==48{c=h
goto b
}
fL=int32(*_i8(a,uint32(ap)+3))
dt=48
aq=fL-dt
J=10
du=a9*J+ds-dt
fM=base.B2i32(uint32(aq)<uint32(J))
if uint32(aq)<uint32(J){goto ba
}
ba=du
bb:if 255<uint32(ba){c=h
goto b
}
if uint32(aq)<uint32(J){goto bc
}
dv=2
bd:dw=ba
dx=dv
be: *_u8(a,uint32(l1)+1)=uint8(dw)
ar=dx+dq
fN=int32(*_u8(a,uint32(ar)))
if fN!=46{c=h
goto b
}
dy=ar+1
dz=int32(*_i8(a,uint32(dy)))
bb=dz-48
if 9<uint32(bb){c=h
goto b
}
dA=int32(*_i8(a,uint32(ar)+2))
if 9<uint32(dA-48){goto bf
}
if dz==48{c=h
goto b
}
fO=int32(*_i8(a,uint32(ar)+3))
dB=48
as=fO-dB
K=10
dC=bb*K+dA-dB
fP=base.B2i32(uint32(as)<uint32(K))
if uint32(as)<uint32(K){goto bg
}
bc=dC
bh:if 255<uint32(bc){c=h
goto b
}
if uint32(as)<uint32(K){goto bi
}
dD=2
bj:dE=bc
dF=dD
bk: *_u8(a,uint32(l1)+2)=uint8(dE)
at=dF+dy
fQ=int32(*_u8(a,uint32(at)))
if fQ!=46{c=h
goto b
}
dG=at+1
dH=int32(*_i8(a,uint32(dG)))
bd=dH-48
if 9<uint32(bd){c=h
goto b
}
dI=int32(*_i8(a,uint32(at)+2))
if uint32(dI-48)<=9{goto bl
}
dM=bd
dN=1
bm: *_u8(a,uint32(l1)+3)=uint8(dM)
fT=int32(*_u8(a,uint32(dG+dN)))
r=base.B2i32(fT==0)
goto d
a3:do=a7
dp=1
goto a8
a4:a8=ao+dm*I
goto a5
a6:dn=3
goto a7
a9:dw=a9
dx=1
goto be
ba:ba=aq+du*J
goto bb
bc:dv=3
goto bd
bf:dE=bb
dF=1
goto bk
bg:bc=as+dC*K
goto bh
bi:dD=3
goto bj
bl:if dH==48{c=h
goto b
}
fR=int32(*_i8(a,uint32(at)+3))
dJ=48
au=fR-dJ
L=10
dK=bd*L+dI-dJ
fS=base.B2i32(uint32(au)<uint32(L))
if uint32(au)<uint32(L){goto bn
}
be=dK
bo:if 255<uint32(be){c=h
goto b
}
if uint32(au)<uint32(L){goto bp
}
dL=2
bq:dM=be
dN=dL
goto bm
bn:be=au+dK*L
goto bo
bp:dL=3
goto bq
aX:fU=int32(*_u8(a,uint32(p)+1))
if fU==58{dP=p+1
goto aY
}
r=0
goto d
br:i=0
ex=int32(*_i8(a,uint32(w)))
bn=ex-48
if 9<uint32(bn){c=i
goto b
}
ey=int32(*_i8(a,uint32(w)+1))
if 9<uint32(ey-48){goto bs
}
if ex==48{c=i
goto b
}
f5=int32(*_i8(a,uint32(w)+2))
ez=48
aB=f5-ez
O=10
eA=bn*O+ey-ez
f6=base.B2i32(uint32(aB)<uint32(O))
if uint32(aB)<uint32(O){goto bt
}
bo=eA
bu:if 255<uint32(bo){c=i
goto b
}
if uint32(aB)<uint32(O){goto bv
}
eB=2
bw:eC=bo
eD=eB
bx: *_u8(a,uint32(l1)+12)=uint8(eC)
aC=w+eD
f7=int32(*_u8(a,uint32(aC)))
if f7!=46{c=i
goto b
}
eE=aC+1
eF=int32(*_i8(a,uint32(eE)))
bp=eF-48
if 9<uint32(bp){c=i
goto b
}
eG=int32(*_i8(a,uint32(aC)+2))
if 9<uint32(eG-48){goto by
}
if eF==48{c=i
goto b
}
f8=int32(*_i8(a,uint32(aC)+3))
eH=48
aD=f8-eH
P=10
eI=bp*P+eG-eH
f9=base.B2i32(uint32(aD)<uint32(P))
if uint32(aD)<uint32(P){goto bz
}
bq=eI
bA:if 255<uint32(bq){c=i
goto b
}
if uint32(aD)<uint32(P){goto bB
}
eJ=2
bC:eK=bq
eL=eJ
bD: *_u8(a,uint32(l1)+13)=uint8(eK)
aE=eL+eE
ga=int32(*_u8(a,uint32(aE)))
if ga!=46{c=i
goto b
}
eM=aE+1
eN=int32(*_i8(a,uint32(eM)))
br=eN-48
if 9<uint32(br){c=i
goto b
}
eO=int32(*_i8(a,uint32(aE)+2))
if 9<uint32(eO-48){goto bE
}
if eN==48{c=i
goto b
}
gb=int32(*_i8(a,uint32(aE)+3))
eP=48
aF=gb-eP
Q=10
eQ=br*Q+eO-eP
gc=base.B2i32(uint32(aF)<uint32(Q))
if uint32(aF)<uint32(Q){goto bF
}
bs=eQ
bG:if 255<uint32(bs){c=i
goto b
}
if uint32(aF)<uint32(Q){goto bH
}
eR=2
bI:eS=bs
eT=eR
bJ: *_u8(a,uint32(l1)+14)=uint8(eS)
aG=eT+eM
gd=int32(*_u8(a,uint32(aG)))
if gd!=46{c=i
goto b
}
eU=aG+1
eV=int32(*_i8(a,uint32(eU)))
bt=eV-48
if 9<uint32(bt){c=i
goto b
}
eW=int32(*_i8(a,uint32(aG)+2))
if uint32(eW-48)<=9{goto bK
}
e0=bt
e1=1
bL: *_u8(a,uint32(l1)+15)=uint8(e0)
gg=int32(*_u8(a,uint32(eU+e1)))
c=base.B2i32(gg==0)
goto b
p:k=k+1
q=ev
bf=eu
v=ew
goto aZ
bM:f4=int32(*_u8(a,uint32(bi)+1))
eu=f4
ev=bi+1
ew=v
goto p
h:em=int32(*_u16(a,uint32(n)))
f=8
fW=em<<(uint(f)%32)|int32(uint32(em)>>(uint(f)%32))
*_u16(a,uint32(l1))=uint16(fW)
en=int32(*_u16(a,uint32(n)+2))
fX=en<<(uint(f)%32)|int32(uint32(en)>>(uint(f)%32))
*_u16(a,uint32(l1)+2)=uint16(fX)
eo=int32(*_u16(a,uint32(n)+4))
fY=eo<<(uint(f)%32)|int32(uint32(eo)>>(uint(f)%32))
*_u16(a,uint32(l1)+4)=uint16(fY)
ep=int32(*_u16(a,uint32(n)+6))
fZ=ep<<(uint(f)%32)|int32(uint32(ep)>>(uint(f)%32))
*_u16(a,uint32(l1)+6)=uint16(fZ)
eq=int32(*_u16(a,uint32(n)+8))
f0=eq<<(uint(f)%32)|int32(uint32(eq)>>(uint(f)%32))
*_u16(a,uint32(l1)+8)=uint16(f0)
er=int32(*_u16(a,uint32(n)+10))
f1=er<<(uint(f)%32)|int32(uint32(er)>>(uint(f)%32))
*_u16(a,uint32(l1)+10)=uint16(f1)
es=int32(*_u16(a,uint32(n)+12))
f2=es<<(uint(f)%32)|int32(uint32(es)>>(uint(f)%32))
*_u16(a,uint32(l1)+12)=uint16(f2)
et=int32(*_u16(a,uint32(n)+14))
f3=et<<(uint(f)%32)|int32(uint32(et)>>(uint(f)%32))
*_u16(a,uint32(l1)+14)=uint16(f3)
if aA==0{goto br
}
r=1
goto d
q:eg=1
bm=n+bl<<(uint(eg)%32)
eh=(N-bl)<<(uint(eg)%32)+2
if eh!=0{goto bN
}
bO:if 6<N{w=ay
aA=az
goto h
}
ei=1
ej=7-N
if ej<=ei{goto bP
}
ek=ej
bQ:el=ek<<1
if el==0{w=ay
aA=az
goto h
}
base.MemoryFill(m,bm,int32(0),el)
w=ay
aA=az
goto h
i: *_u16(a,uint32(n|k&7<<1))=uint16(av)
bi=q+aw
ax=int32(*_u8(a,uint32(bi)))
if ax==0{goto bR
}
bj=0
if k==7{c=bj
goto b
}
if ax==58{goto bM
}
if ax!=46{c=bj
goto b
}
if base.B2i32(v<0)&base.B2i32(uint32(k)<=5)!=0{c=bj
goto b
}
ec=1
ed=k+ec
fV=0
*_u16(a,uint32(n|ed&7<<(uint(ec)%32)))=uint16(fV)
bk=ed
r:ee=0
ef=base.B2i32(ax==ee)
if v<ee{w=q
aA=ef
goto h
}
N=bk
ay=q
az=ef
bl=v
goto q
s:d1=4
d2=d0+bg<<(uint(d1)%32)
d3=int32(*_i8(a,uint32(q)+2))
d4=d3-48
if 10<=uint32(d4){goto bS
}
d6=d4
bT:d7=d2<<(uint(d1)%32)+d6
d8=int32(*_i8(a,uint32(q)+3))
d9=d8-48
if 10<=uint32(d9){goto bU
}
eb=d9
bV:av=d7<<4+eb
aw=4
goto i
bW:d0=dW-87
goto s
a0:dR=base.I32_extend8_s(bf)
dS=dR-48
if 10<=uint32(dS){goto bX
}
bg=dS
bY:dU=int32(*_i8(a,uint32(q)+1))
dV=dU-48
if uint32(dV)<10{d0=dV
goto s
}
dW=dU|32
if uint32(dW-97)<=5{goto bW
}
av=bg
aw=1
goto i
bX:dT=dR|32
if 5<uint32(dT-97){goto a2
}
bg=dT-87
goto bY
a1:N=k
ay=dY
az=bh
bl=k
goto q
bZ:av=d7
aw=3
goto i
b0:av=d2
aw=2
goto i
bS:d5=d3|32
if 5<uint32(d5-97){goto b0
}
d6=d5-87
goto bT
bU:ea=d8|32
if 5<uint32(ea-97){goto bZ
}
eb=ea-87
goto bV
bR:if 0<=v{bk=k
goto r
}
if k==7{bk=k
goto r
}
r=0
goto d
bN:base.MemoryCopy(m,bm-N<<1+14,bm,eh)
goto bO
bP:ek=ei
goto bQ
bs:eC=bn
eD=1
goto bx
bt:bo=aB+eA*O
goto bu
bv:eB=3
goto bw
by:eK=bp
eL=1
goto bD
bz:bq=aD+eI*P
goto bA
bB:eJ=3
goto bC
bE:eS=br
eT=1
goto bJ
bF:bs=aF+eQ*Q
goto bG
bH:eR=3
goto bI
bK:if eV==48{c=i
goto b
}
ge=int32(*_i8(a,uint32(aG)+3))
eX=48
aH=ge-eX
R=10
eY=bt*R+eW-eX
gf=base.B2i32(uint32(aH)<uint32(R))
if uint32(aH)<uint32(R){goto b1
}
bu=eY
b2:if 255<uint32(bu){c=i
goto b
}
if uint32(aH)<uint32(R){goto b3
}
eZ=2
b4:e0=bu
e1=eZ
goto bL
b1:bu=aH+eY*R
goto b2
b3:eZ=3
goto b4
B:bv=0
goto C
j:return 0
k:e3=Fn14050(m,bw)
a=m.M
gl=m.ExcPending
if gl!=0{goto j
}
*_i32(a,uint32(l2))=e3
if e3!=0{goto b5
}
e4=0
b6:x=e4
goto e
b5:e4=2
goto b6
}
func Fn14193(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var l,b,n,o,c,e,f,p,d,g,h,q,i,r,s,t int32
var u,v,w,x,y,z,A int32
var B,C,j,k int64
l=m.G0
b=l-16
m.G0=b
if l3!=0{goto e
}
Fn14189(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Fn14149(m,9722699)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn14149(m,9743235)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:if base.I32_wrap_i64(l3)&1==0{goto h
}
i:o= *_i32(a,uint32(l2))
if o==0{goto j
}
B= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=B
C= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=C
*_i32(a,uint32(b)+8)=0
j=1
k=l3-j
if uint64(k)<=uint64(j){goto k
}
Fn14194(m,l0,b,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:v= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l0)+8)=v
Fn14186(m,l1,l0,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn14157(m,l1,l2,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
l:m.G0=b+16
return
h:n= *_i32(a,uint32(l2)+8)
if n==1{goto g
}
goto i
j:c=0
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+8)=c
e= *_i32(a,uint32(l0)+4)
if e<=c{goto c
}
f=e<<2
if f==0{goto c
}
p= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,p,int32(0),f)
c:d=0
*_i32(a,uint32(l1))=d
*_i32(a,uint32(l1)+8)=d
g= *_i32(a,uint32(l1)+4)
if g<=d{goto d
}
h=g<<2
if h==0{goto d
}
q= *_i32(a,uint32(l1)+12)
base.MemoryFill(m,q,int32(0),h)
d:goto l
k:if base.I32_wrap_i64(k)!=1{goto m
}
Fn14192(m,l0,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
m:i=Fn31601(m,b,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if i==0{goto b
}
if i== -2{goto f
}
Fn14151(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn14387(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var t,H,x,b,I,c,at,J,au,y,K,L,h,N,i,r int32
var O,P,Q,R,S,T,U,V,W,av,X,Y,n,o,d,z int32
var aw,A,u,B,ax,l,C,e,Z,f,ay,aa,az,D,ab,ac int32
var j,ad,k,s,ae,af,ag,ah,ai,aj,ak,al,am,aA,an,ao int32
var p,q,g,E,F,ap,aq,v,ar,w,as int32
var G int64
_,_,_,_=at,au,ay,az
t=0
if l1!=0{goto n
}
B=t
o:if l3<0{goto p
}
l=l3
q:if l!=0{goto r
}
s:g=1
a:E=g
h:if E==0{goto i
}
F=1
ap=l+F
if uint32(ap)<=uint32(F){goto t
}
aq=ap
u:v=Fn38022(m,aq)
a=m.M
if v==0{goto i
}
if l!=0{goto v
}
w:G=0
*_i64(a,uint32(l0)+32)=G
*_i32(a,uint32(l0))=6
ar=0
*_u8(a,uint32(l+v))=uint8(ar)
*_i64(a,uint32(l0)+40)=G
*_i64(a,uint32(l0)+48)=G
*_i32(a,uint32(l0)+28)=l6
*_i32(a,uint32(l0)+24)=l5
*_i32(a,uint32(l0)+20)=l4
*_i32(a,uint32(l0)+16)=l
*_i32(a,uint32(l0)+12)=v
*_i32(a,uint32(l0)+8)=B
*_i32(a,uint32(l0)+4)=ar
as=1
x:return as
e:if w==0{as=t
goto x
}
Fn38023(m,w)
a=m.M
return 0
n:H=Fn37997(m,l1)
a=m.M
if H!=0{goto y
}
z:d=1
b:z=d
j:if z==0{w=t
goto e
}
aw=Fn37997(m,l1)
a=m.M
A=aw+1
u=Fn38022(m,A)
a=m.M
if u==0{goto k
}
if A==0{goto k
}
base.MemoryCopy(m,u,l1,A)
k:if u==0{w=t
goto e
}
B=u
goto o
y:x=l1+H
b=l1
A:I=int32(*_i8(a,uint32(b)))
if I<0{goto B
}
O=b+1
if uint32(O)<=uint32(x){o=O
goto c
}
z=0
goto j
c:if uint32(o)<uint32(x){b=o
goto A
}
goto z
C:P=int32(*_u8(a,uint32(b)+1))
if P&192!=128{d=i
goto b
}
Q=N<<6
if h==2{n=Q
goto f
}
R=int32(*_u8(a,uint32(b)+2))
if R&192!=128{d=i
goto b
}
S=(P&63|Q)<<6
if h==3{n=S
goto f
}
T=int32(*_u8(a,uint32(b)+3))
if T&192!=128{d=i
goto b
}
U=(R&63|S)<<6
if h==4{n=U
goto f
}
V=int32(*_u8(a,uint32(b)+4))
if V&192!=128{d=i
goto b
}
W=int32(*_u8(a,uint32(b)+5))
if W&192!=128{d=i
goto b
}
av=int32(*_i8(a,uint32(b)+6))
if-65<av{d=i
goto b
}
X=63
Y=6
n=(W&X|(V<<(uint(Y)%32)&4032|(T&X|U)<<12))<<(uint(Y)%32)
f:if h!=2{goto l
}
if uint32(n)<=127{goto l
}
o=r
goto c
B:c=I&255
if c&224!=192{goto D
}
h=2
N=c&31
E:i=0
r=b+h
if uint32(x)<uint32(r){d=i
goto b
}
if 2<=uint32(h){goto C
}
o=r
goto c
D:at=base.B2i32(c&248==240)
if c&248==240{goto F
}
J=0
G:au=base.B2i32(c&240==224)
if c&240==224{goto H
}
y=J
I:if c&240==224{goto J
}
if c&248==240{goto K
}
K=0
L:L=K
M:if y!=0{h=y
N=L
goto E
}
z=0
goto j
F:J=4
goto G
H:y=3
goto I
J:L=c&15
goto M
K:K=c&7
goto L
l:if h!=3{goto N
}
if!(uint32(n)<=2047){o=r
goto c
}
N:if h!=4{d=i
goto b
}
if uint32(n)<65536{d=i
goto b
}
o=r
goto c
p:ax=Fn37997(m,l2)
a=m.M
l=ax
goto q
i:w=B
goto e
r:C=l2+l
e=l2
O:Z=int32(*_i8(a,uint32(e)))
if Z<0{goto P
}
ae=e+1
if uint32(ae)<=uint32(C){q=ae
goto d
}
E=0
goto h
d:if uint32(q)<uint32(C){e=q
goto O
}
goto s
Q:af=int32(*_u8(a,uint32(e)+1))
if af&192!=128{g=k
goto a
}
ag=ad<<6
if j==2{p=ag
goto g
}
ah=int32(*_u8(a,uint32(e)+2))
if ah&192!=128{g=k
goto a
}
ai=(af&63|ag)<<6
if j==3{p=ai
goto g
}
aj=int32(*_u8(a,uint32(e)+3))
if aj&192!=128{g=k
goto a
}
ak=(ah&63|ai)<<6
if j==4{p=ak
goto g
}
al=int32(*_u8(a,uint32(e)+4))
if al&192!=128{g=k
goto a
}
am=int32(*_u8(a,uint32(e)+5))
if am&192!=128{g=k
goto a
}
aA=int32(*_i8(a,uint32(e)+6))
if-65<aA{g=k
goto a
}
an=63
ao=6
p=(am&an|(al<<(uint(ao)%32)&4032|(aj&an|ak)<<12))<<(uint(ao)%32)
g:if j!=2{goto m
}
if uint32(p)<=127{goto m
}
q=s
goto d
P:f=Z&255
if f&224!=192{goto R
}
j=2
ad=f&31
S:k=0
s=e+j
if uint32(C)<uint32(s){g=k
goto a
}
if 2<=uint32(j){goto Q
}
q=s
goto d
R:ay=base.B2i32(f&248==240)
if f&248==240{goto T
}
aa=0
U:az=base.B2i32(f&240==224)
if f&240==224{goto V
}
D=aa
W:if f&240==224{goto X
}
if f&248==240{goto Y
}
ab=0
Z:ac=ab
aa:if D!=0{j=D
ad=ac
goto S
}
E=0
goto h
T:aa=4
goto U
V:D=3
goto W
X:ac=f&15
goto aa
Y:ab=f&7
goto Z
m:if j!=3{goto ab
}
if!(uint32(p)<=2047){q=s
goto d
}
ab:if j!=4{g=k
goto a
}
if uint32(p)<65536{g=k
goto a
}
q=s
goto d
t:aq=F
goto u
v:base.MemoryCopy(m,v,l2,l)
goto w
}
func Fn14398(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,p,q,i,z,A,r,B,b,s,C,c,e,t,D,f int32
var j,u,E,k,v,l,w,n,F,G,d,H,I,x,J,K int32
var o,L,g,y int32
h= *_i32(a,uint32(l1))
p= *_i32(a,uint32(l0)+128)
q= *_i32(a,uint32(l0)+136)
if p==q{goto b
}
i=p
d:z= *_i32(a,uint32(i))
A=Fn37990(m,h,z)
a=m.M
if A!=0{goto e
}
if l2!=0{y=1
goto f
}
*_i32(a,uint32(l0)+4)=8874886
*_i32(a,uint32(l0))=7
g:y=0
f:return y
b:if h==0{goto h
}
B=Fn37993(m,h)
a=m.M
b=B
i:s= *_i32(a,uint32(l1)+4)
if s==0{goto j
}
C=Fn37993(m,s)
a=m.M
c=C
k:if b==0{goto a
}
if c==0{goto a
}
e=l0+136
t= *_i32(a,uint32(l0)+136)
D= *_i32(a,uint32(l0)+132)
if t==D{goto l
}
g=t
m: *_i32(a,uint32(g)+4)=c
*_i32(a,uint32(g))=b
*_i32(a,uint32(e))=g+8
return 1
e:r=i+8
if q!=r{i=r
goto d
}
goto b
h:b=0
goto i
j:c=0
goto k
a: *_i32(a,uint32(l0))=1
if b!=0{goto n
}
o:if c!=0{goto p
}
q:goto g
l:f=l0+128
j=l0+132
u=0
E= *_i32(a,uint32(j))
k= *_i32(a,uint32(f))
v=E-k
if 1073741822<v{o=u
goto c
}
l=1
w=v<<(uint(l)%32)
if uint32(w)<=uint32(l){goto r
}
n=w
s:if k!=0{goto t
}
G=Fn38022(m,n)
a=m.M
d=G
u:if d==0{o=u
goto c
}
H= *_i32(a,uint32(e))
I= *_i32(a,uint32(f))
*_i32(a,uint32(e))=d+(H-I)
x=1
J= *_i32(a,uint32(j))
K= *_i32(a,uint32(f))
*_i32(a,uint32(j))=d+(J-K)<<(uint(x)%32)
*_i32(a,uint32(f))=d
o=x
c:if o==0{goto a
}
L= *_i32(a,uint32(e))
g=L
goto m
r:n=l
goto s
t:F=Fn38025(m,k,n)
a=m.M
d=F
goto u
n:Fn38023(m,b)
a=m.M
goto o
p:Fn38023(m,c)
a=m.M
goto q
}
func Fn14661(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,b,g,o,d,h,p,i,q,e,r,c,f,s,t,u int32
var j,k,v,w,x,l,y,z,A,B,C,D int32
n=m.G0
b=n-16
m.G0=b
if l2!=0{goto f
}
g:Fn14611(m,l0,l1,l2,598)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+16
return
h:d=0
if l1==d{e=d
goto c
}
h= *_i32(a,uint32(l1)+28)
if h==0{e=d
goto c
}
p= *_i32(a,uint32(h))
i=p-1
if 63<uint32(i){e=d
goto c
}
q=int32(*_u8(a,uint32(i)+uint32(_consts[126])))
e=q
c:if e==0{goto b
}
r= *_i32(a,uint32(l0)+472)
if r==0{goto d
}
c=g
i:f=int32(*_u8(a,uint32(c)))
if f==0{goto d
}
*_i32(a,uint32(b)+12)=f
if base.I32_extend8_s(f)<0{goto j
}
j=c
k=f
k:v=Fn14711(m,k)
a=m.M
if v!=0{c=j+1
goto i
}
Fn14611(m,l0,l1,l2,555)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:x= *_i32(a,uint32(l2)+24)
l=Fn14657(m,l0,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if l==0{goto e
}
if l1==l{goto e
}
z= *_i32(a,uint32(l1)+60)
if z!=0{goto l
}
Fn14611(m,l0,l1,l2,547)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
f:g= *_i32(a,uint32(l2)+24)
if g!=0{goto h
}
goto g
a:return
j:s=Fn14453(m,c,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+12)
j=s+c
k=u
goto k
e:C= *_i32(a,uint32(l2)+24)
Fn14658(m,l0,C,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
l:Fn14611(m,l0,l1,l2,548)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
goto b
}
func Fn14701(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,c,o,H,p,q,r,d,s,I,t,u,v,w,b,x int32
var e,J,y,f,z,K,A,h,L,B,C,i,g,D,N,E int32
var F,j,G,k,l int32
n= *_i32(a,uint32(l2)+20)
if n!=0{goto d
}
e:q=0
f:if q!=0{goto g
}
h:v=1
w= *_i32(a,uint32(l2)+20)
if w==0{l=v
goto b
}
b=w
i:x= *_i32(a,uint32(b)+4)
if x==0{goto a
}
e= *_i32(a,uint32(x))
if e==0{goto a
}
if base.B2i32(e!=145)&base.B2i32(e!=26)==0{goto j
}
y= *_i32(a,uint32(l1)+20)
if y!=0{goto k
}
l:h=0
m:if h==0{goto a
}
Fn14722(m,l0,l1,h)
a=m.M
L=m.ExcPending
if L!=0{goto n
}
a:B=l2+20
C=B
i=0
o:g= *_i32(a,uint32(C))
if g==0{goto c
}
if g!=b{C=g
i=g
goto o
}
D= *_i32(a,uint32(b))
if i!=0{goto p
}
*_i32(a,uint32(B))=D
c:N= *_i32(a,uint32(b))
E=0
*_i32(a,uint32(b))=E
F= *_i32(a,uint32(l1)+20)
if F==E{goto q
}
j=F
r:G= *_i32(a,uint32(j))
if G!=0{j=G
goto r
}
*_i32(a,uint32(j))=b
s:k=N
t:if k!=0{b=k
goto i
}
l=v
b:return l
d:c=n
u:o= *_i32(a,uint32(c)+4)
if o==0{goto v
}
H= *_i32(a,uint32(o))
if H==64{q=c
goto f
}
v:p= *_i32(a,uint32(c))
if p!=0{c=p
goto u
}
goto e
g:r= *_i32(a,uint32(l1)+20)
if r!=0{goto w
}
x:u=0
y:if u!=0{l=0
goto b
}
goto h
w:d=r
z:s= *_i32(a,uint32(d)+4)
if s==0{goto A
}
I= *_i32(a,uint32(s))
if I==64{u=d
goto y
}
A:t= *_i32(a,uint32(d))
if t!=0{d=t
goto z
}
goto x
j:J= *_i32(a,uint32(b))
k=J
goto t
k:f=y
B:z= *_i32(a,uint32(f)+4)
if z==0{goto C
}
K= *_i32(a,uint32(z))
if K==e{h=f
goto m
}
C:A= *_i32(a,uint32(f))
if A!=0{f=A
goto B
}
goto l
n:return 0
p: *_i32(a,uint32(i))=D
goto c
q: *_i32(a,uint32(l1+20))=b
goto s
}
func Fn14737(m*base.Module,l0 int32)int32{a:=m.M
var c,f,l,n,g,e,o,p,q,h,r,b,i,s,j,t int32
var u,k,v,d,w int32
c= *_i32(a,uint32(l0)+68)
f= *_i32(a,uint32(l0)+484)
if f!=0{goto b
}
l= *_i32(a,uint32(c)+84)
n= *_i32(a,uint32(c)+48)
g=l+n
e=int32(*_i8(a,uint32(g)))
if e<0{goto b
}
o= *_i32(a,uint32(e<<2)+uint32(_consts[127]))
if o&64==0{goto b
}
p=e+32
*_u8(a,uint32(g))=uint8(p)
b:q= *_i32(a,uint32(l0)+uint32(_consts[128]))
h=Fn14467(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if h== -1{goto e
}
b=h
f:if f==0{goto g
}
s=Fn14711(m,b)
a=m.M
if s!=0{j=b
goto d
}
d=b
a:w= *_i32(a,uint32(c)+92)
*_i32(a,uint32(c)+52)=w
return base.I32_extend8_s(d)
c:return 0
e:d=255
goto a
h:d= -1
goto a
d:Fn14717(m,c,j)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
u= *_i32(a,uint32(l0)+uint32(_consts[128]))
k=Fn14467(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
if k!= -1{b=k
goto f
}
goto h
i:j=b+int32(uint32(i)>>1)&32
goto d
g:if 127<uint32(b){goto j
}
i= *_i32(a,uint32(b<<2)+uint32(_consts[127]))
if i&4!=0{goto i
}
d=b
goto a
j:d=b
goto a
}
func Fn15006(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,o,e,f,g,h,p,q,b,r,i,j,s,t int32
var u,v,c,d,w int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
o=int32(*(*uint8)(unsafe.Add(a,_consts[129])))
if o!=49{c= -6
goto b
}
if l0==0{goto e
}
e=0
*_i32(a,uint32(l0)+24)=e
f= *_i32(a,uint32(l0)+32)
if f==e{goto f
}
h=f
g:p= *_i32(a,uint32(l0)+36)
if p==0{goto h
}
i:q= *_i32(a,uint32(l0)+40)
b=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,q,1,7120)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto j
}
i=0
base.MemoryFill(m,b+8,i,int32(7112))
*_i32(a,uint32(b)+4)=16180
*_i32(a,uint32(b))=l0
*_i32(a,uint32(l0)+28)=b
j=Fn15005(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if j==0{c=i
goto b
}
t= *_i32(a,uint32(l0)+40)
u= *_i32(a,uint32(l0)+36)
m.T0[u].(func(*base.Module,int32,int32))(m,t,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
c=j
b:d=c
c:w=m.G0
m.G0=w+32
return d
d:base.Wasm_trap_unreachable()
for{}
e:d= -2
goto c
f: *_i32(a,uint32(l0)+40)=0
g=10271
*_i32(a,uint32(l0)+32)=g
h=g
goto g
h: *_i32(a,uint32(l0)+36)=10272
goto i
a:return 0
j:d= -4
goto c
}
func Fn15007(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,o,e,f,g,h,p,q,b,r,i,j,s,t int32
var u,v,c,d,w int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
o=int32(*(*uint8)(unsafe.Add(a,_consts[129])))
if o!=49{c= -6
goto b
}
if l0==0{goto e
}
e=0
*_i32(a,uint32(l0)+24)=e
f= *_i32(a,uint32(l0)+32)
if f==e{goto f
}
h=f
g:p= *_i32(a,uint32(l0)+36)
if p==0{goto h
}
i:q= *_i32(a,uint32(l0)+40)
b=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,q,1,7120)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto j
}
i=0
base.MemoryFill(m,b+8,i,int32(7112))
*_i32(a,uint32(b)+4)=16180
*_i32(a,uint32(b))=l0
*_i32(a,uint32(l0)+28)=b
j=Fn15005(m,l0,15)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if j==0{c=i
goto b
}
t= *_i32(a,uint32(l0)+40)
u= *_i32(a,uint32(l0)+36)
m.T0[u].(func(*base.Module,int32,int32))(m,t,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
c=j
b:d=c
c:w=m.G0
m.G0=w+32
return d
d:base.Wasm_trap_unreachable()
for{}
e:d= -2
goto c
f: *_i32(a,uint32(l0)+40)=0
g=10271
*_i32(a,uint32(l0)+32)=g
h=g
goto g
h: *_i32(a,uint32(l0)+36)=10272
goto i
a:return 0
j:d= -4
goto c
}
func Fn15196(m*base.Module,l0 int32)int32{a:=m.M
var i,b,j,c,d,f,e,k,o,p,q,r,s,t,l,g int32
var n,h,u,v,w int32
_,_=r,v
i=0
d:b= *_i32(a,uint32(l0)+36)
j= *_i32(a,uint32(b)+16)
c=i
d=j
f=j
e:e=int32(*_u8(a,uint32(d)))
if e==32{goto a
}
if 2<=uint32((e-9)&255){goto f
}
if e!=10{goto a
}
k=1
*_i32(a,uint32(b)+32)=k
o= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=o+k
g:l=c+1
if l<c{goto h
}
g=l
i:n=1
h=d+n
u=int32(*_u8(a,uint32(h)))
if u!=0{c=g
d=h
f=f+n
goto e
}
*_i32(a,uint32(b)+16)=h
v=Fn15280(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
i=g
goto d
a:t= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=t+1
goto g
j: *_i32(a,uint32(b)+16)=d
if c<5{goto b
}
p=int32(*_u8(a,uint32(b)+52))
if p&64!=0{goto b
}
q= *_i32(a,uint32(b)+20)
if 249<q-f{goto b
}
r=Fn15280(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
b:return c
f:if e!=13{goto j
}
goto a
c:return 0
h:g=2147483647
goto i
}
func Fn15254(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,l,n,o,e,f,g,b,h,p,q,c,r,s int32
var t,d,u,v,w,x,y,z,A int32
i= *_i32(a,uint32(l0)+472)
j= *_i32(a,uint32(l0)+36)
k= *_i32(a,uint32(j)+16)
l=1
n= *_i32(a,uint32(l0)+204)
if uint32(n)<=uint32(l){goto b
}
o=n
c:e=k+o
f= *_i32(a,uint32(j)+20)
if uint32(e)<uint32(f){goto d
}
s=i
t=e
e:d=t-k
u=0
if u<d{goto f
}
v=u
g:w=0
if w<=d{goto h
}
x=w
i:y=x
z=v
A=int32(uint32(d)>>31)
j: *_i32(a,uint32(l0)+472)=y
*_i32(a,uint32(l0)+204)=z
return A
k:y=q
z=0
A=1
goto j
b:o=l
goto c
d:g=e
b=i
l:h=int32(*_u8(a,uint32(g)))
if b!=0{goto m
}
q=0
switch h-34{case 0,5:goto n
default:c=q
case 28:goto k
}
a:r=g+1
if uint32(r)<uint32(f){g=r
b=c
goto l
}
s=c
t=f
goto e
m:if b!=h{goto o
}
p=0
p:c=p
goto a
o:p=b
goto p
n:c=h
goto a
f:v=d
goto g
h:x=s
goto i
}
func Fn15328(m*base.Module,l0 int32){a:=m.M
var l,f,g,d,n,e,o,p,b,q,r,s,t,u,c,v int32
var h,w,i,j,k,x,y,z int32
if l0==0{goto a
}
l= *_i32(a,uint32(l0)+32)
if l!=0{goto e
}
p= *_i32(a,uint32(l0)+20)
b=Fn15365(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(l0)+8)=b
if b==0{goto d
}
r= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(b)+92)=int32(uint32(r)>>15)&4
s= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(b)+88)=s
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+40)=t
u= *_i32(a,uint32(l0)+364)
if u==0{goto c
}
c= *_i32(a,uint32(l0)+296)
*_i32(a,uint32(b)+80)=c
if c==0{goto c
}
v= *_i32(a,uint32(c))
*_i32(a,uint32(c))=v+1
c:h= *_i32(a,uint32(l0)+8)
if h==0{goto a
}
w= *_i32(a,uint32(h)+72)
if w!=0{goto a
}
i= *_i32(a,uint32(l0)+36)
if i==0{goto a
}
j= *_i32(a,uint32(i)+4)
if j==0{goto a
}
k=Fn15470(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(y)+72)=k
if k!=0{goto a
}
d:Fn15273(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
a:return
e:f= *_i32(a,uint32(l0)+8)
if f==0{goto f
}
e=f
g: *_i32(a,uint32(e)+92)=128
o= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(e)+88)=o
goto c
f:g=0
d=Fn15635(m,g,g)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
*_i32(a,uint32(l0)+8)=d
if d==0{goto d
}
e=d
goto g
b:return
goto c
}
func Fn15401(m*base.Module,l0 int32){a:=m.M
var f,c,g,h,i,b,j,k,l,n,o,p,q,d,e int32
if l0==0{goto c
}
f= *_i32(a,uint32(l0)+4)
switch f-14{case 0:goto d
default:case 3:goto e
case 4:goto c
}
a:b= *_i32(a,uint32(l0)+20)
if b!=0{goto f
}
g:d= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(l0)+24)
if e!=0{goto h
}
i:if d!=0{goto j
}
k: *_i64(a,uint32(l0)+24)=0
c:return
e:Fn15392(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto l
}
goto a
d:c= *_i32(a,uint32(l0)+32)
if c==0{goto a
}
g= *_i32(a,uint32(c)+44)
if l0==g{goto m
}
n:h= *_i32(a,uint32(c)+48)
if h!=l0{goto a
}
*_i32(a,uint32(c)+48)=0
goto a
m: *_i32(a,uint32(c)+44)=0
goto n
l:return
f:j= *_i32(a,uint32(l0)+4)
if j==2{goto o
}
n= *_i32(a,uint32(b)+12)
if l0==n{goto p
}
q:p= *_i32(a,uint32(b)+16)
if p!=l0{goto b
}
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=q
b: *_i32(a,uint32(l0)+20)=0
goto g
o:k= *_i32(a,uint32(b)+44)
if k!=l0{goto b
}
l= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+44)=l
goto b
p:o= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+12)=o
goto q
h: *_i32(a,uint32(e)+28)=d
goto i
j: *_i32(a,uint32(d)+24)=e
goto k
}
func Fn15450(m*base.Module,l0 int32){a:=m.M
var b,k,l,c,n,o,d,p,q,e,r,s,f,t,u,g int32
var v,w,h,x,y,i,z,A,j,B,C,D,E int32
if l0!=0{goto c
}
d:return
c:b= *_i32(a,uint32(l0))
if b!=0{goto e
}
f:c= *_i32(a,uint32(l0)+12)
if c!=0{goto g
}
h:d= *_i32(a,uint32(l0)+16)
if d!=0{goto i
}
j:e= *_i32(a,uint32(l0)+24)
if e!=0{goto k
}
l:f= *_i32(a,uint32(l0)+32)
if f!=0{goto m
}
n:g= *_i32(a,uint32(l0)+4)
if g!=0{goto o
}
p:h= *_i32(a,uint32(l0)+8)
if h!=0{goto q
}
r:i= *_i32(a,uint32(l0)+28)
if i!=0{goto s
}
t:j= *_i32(a,uint32(l0)+40)
if j!=0{goto u
}
b:D= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[D].(func(*base.Module,int32))(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
e:k= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l==0{goto f
}
a:return
g:n= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto h
i:p= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[p].(func(*base.Module,int32))(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto j
k:r= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[r].(func(*base.Module,int32))(m,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto l
m:t= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[t].(func(*base.Module,int32))(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto n
o:v= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[v].(func(*base.Module,int32))(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto p
q:x= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[x].(func(*base.Module,int32))(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto r
s:z= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[z].(func(*base.Module,int32))(m,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto t
u:B= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[B].(func(*base.Module,int32))(m,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
goto b
}
func Fn15553(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var R,s,b,t,d,e,f,S,T,u,U,v,g,w,x,y int32
var h,i,j,V,W,z,X,A,k,B,C,D,l,n,o,Y int32
var Z,E,aa,F,p,G,H,q,I,ab,c,J,K,L,ac,N int32
var O,ad,P,r,ae,af,Q int32
R=m.G0
s=16
b=R-s
m.G0=b
*_i32(a,uint32(l2))= -1
t=9436976
if l0==t{goto b
}
if l0==0{goto h
}
d=l0
e=t
f=16
i:S=int32(*_u8(a,uint32(d)))
T=int32(*_u8(a,uint32(S)+uint32(_consts[130])))
u=int32(*_u8(a,uint32(e)))
U=int32(*_u8(a,uint32(u)+uint32(_consts[130])))
v=T-U
if v!=0{w=v
goto j
}
if f==0{goto b
}
g=1
if u!=0{d=d+g
e=e+g
f=f-g
goto i
}
b:w=0
j:x=w
k:if x==0{q=s
goto c
}
y=9440385
if l0==y{goto d
}
if l0==0{goto l
}
h=l0
i=y
j=7
m:V=int32(*_u8(a,uint32(h)))
W=int32(*_u8(a,uint32(V)+uint32(_consts[130])))
z=int32(*_u8(a,uint32(i)))
X=int32(*_u8(a,uint32(z)+uint32(_consts[130])))
A=W-X
if A!=0{B=A
goto n
}
if j==0{goto d
}
k=1
if z!=0{h=h+k
i=i+k
j=j-k
goto m
}
d:B=0
n:C=B
o:if C==0{q=7
goto c
}
D=9437777
if l0==D{goto e
}
if l0==0{goto p
}
l=l0
n=D
o=5
q:Y=int32(*_u8(a,uint32(l)))
Z=int32(*_u8(a,uint32(Y)+uint32(_consts[130])))
E=int32(*_u8(a,uint32(n)))
aa=int32(*_u8(a,uint32(E)+uint32(_consts[130])))
F=Z-aa
if F!=0{G=F
goto r
}
if o==0{goto e
}
p=1
if E!=0{l=l+p
n=n+p
o=o-p
goto q
}
e:G=0
r:H=G
s:if H!=0{c=0
goto f
}
q=5
c:I=Fn15458(m,q+l0,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if I!=0{c=I
goto f
}
Q=2
t:m.G0=b+16
return Q
f: *_i32(a,uint32(b))=438
if c!=0{goto u
}
J=l0
v:if l1!=0{goto w
}
K=67108864
x:L=Fn14064(m,J,K,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if L<0{goto y
}
*_i32(a,uint32(l2))=L
r=0
g:ae= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[ae].(func(*base.Module,int32))(m,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Q=r
goto t
h:x= -1
goto k
l:C= -1
goto o
p:H= -1
goto s
a:return 0
u:J=c
goto v
w:K=268472320
goto x
y:N= *(*int32)(unsafe.Add(a,_consts[50]))
switch N-28{case 0,16:r=1524
goto g
default:}
O=N-2
if uint32(O)<=73{goto z
}
P=1500
A:r=P
goto g
z:ad=int32(*_u16(a,uint32(O<<1)+uint32(_consts[131])))
P=ad
goto A
}
func Fn15620(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var o,b,p,d,q,c,r,s,e,i,j,t,u,f,g,v int32
var w,k,x,y,l,h,z,A,n int32
o= *(*int32)(unsafe.Add(a,_consts[132]))
b=m.T0[o].(func(*base.Module,int32)int32)(m,44)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
switch l0-5{case 0,3:goto d
default:}
e:e=0
if l1==e{f=e
g=e
goto b
}
i=e
j=l1
f:t=Fn15578(m,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=i
g=t
b: *_i32(a,uint32(b)+16)=g
if f!=0{goto g
}
h:k=0
if l2!=0{goto i
}
l=k
j: *_i32(a,uint32(b)+20)=l
if l3!=0{goto k
}
h=l2
l:if h!=0{goto m
}
n=k
n: *_i32(a,uint32(b)+40)=l5
*_i64(a,uint32(b)+32)=0
*_i32(a,uint32(b)+28)=l4
*_i32(a,uint32(b)+24)=n
return b
a:return 0
c:d=0
Fn15147(m,d,d,d,20,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return b
d:c=Fn15619(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==0{goto e
}
s=int32(*_u8(a,uint32(c)))
if s==0{f=c
g=0
goto b
}
i=c
j=c
goto f
g:v= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[v].(func(*base.Module,int32))(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
i:x=Fn15578(m,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=x
goto j
k:h=l3
goto l
m:z=Fn15578(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n=z
goto n
}
func Fn15646(m*base.Module,l0 int32)int32{a:=m.M
var s,d,b,e,t,i,u,j,k,v,f,l,w,n,x,o int32
var p,y,g,q,z,h,r,A,c int32
s=int32(*_u8(a,uint32(l0)+362))
if s&8!=0{goto d
}
d=50000
e:b= *_i32(a,uint32(l0)+36)
e= *_i32(a,uint32(b)+16)
t=int32(*_u8(a,uint32(e)))
switch t-34{case 0:goto f
default:c=0
case 5:goto g
}
a:return c
d:d=10000000
goto e
b:A= *_i32(a,uint32(h)+32)
*_i32(a,uint32(h)+32)=A+1
c=r
goto a
g:n=1
*_i32(a,uint32(b)+16)=e+n
x= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=x+n
o=0
p=Fn15643(m,l0,24091852,o,o,d)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
g= *_i32(a,uint32(l0)+36)
q= *_i32(a,uint32(g)+16)
z=int32(*_u8(a,uint32(q)))
if z!=39{c=p
goto a
}
*_i32(a,uint32(g)+16)=q+1
h=g
r=p
goto b
f:i=1
*_i32(a,uint32(b)+16)=e+i
u= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=u+i
j=0
k=Fn15643(m,l0,24091844,j,j,d)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
f= *_i32(a,uint32(l0)+36)
l= *_i32(a,uint32(f)+16)
w=int32(*_u8(a,uint32(l)))
if w!=34{c=k
goto a
}
*_i32(a,uint32(f)+16)=l+1
h=f
r=k
goto b
c:return 0
}
func Fn15769(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,j,b,k,f,l,h,i,n,o,g,p,q,r,s,t int32
var d int32
var c int64
e=0
if l0==e{d=e
goto b
}
if l1==0{d=e
goto b
}
if l3==0{d=e
goto b
}
j= *(*int32)(unsafe.Add(a,_consts[132]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,64)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto c
}
c=0
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
h=0
*_i32(a,uint32(b)+56)=h
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i32(a,uint32(b)+60)=h
*_i32(a,uint32(b)+8)=2
*_i32(a,uint32(b)+4)=5
i=Fn15578(m,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+20)=i
if i==0{goto d
}
q=Fn15770(m,l0,l1,l2,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q<0{goto e
}
if l2!=0{d=l2
goto b
}
t= *_i32(a,uint32(l0)+28)
d=t
b:return d
a:return 0
c: *_i32(a,uint32(l0)+12)=2
f=0
Fn15147(m,f,f,f,14,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
d:Fn15757(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+12)=2
g=0
Fn15147(m,g,g,g,14,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
e:Fn15757(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
}
func Fn15869(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,c,i,j,b,k,l,d,n,o,e,p,q,r,f,s int32
var t,g,u int32
h=m.G0
c=h-16
m.G0=c
if l3==0{goto c
}
if l2==0{goto d
}
r= *_i32(a,uint32(l2))
if r!=4{goto e
}
g=Fn15841(m,l3,l2)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if g==0{goto a
}
*_i32(a,uint32(l3)+112)=g
a:m.G0=c+16
return
c:i= *(*int32)(unsafe.Add(a,_consts[133]))
j= *(*int32)(unsafe.Add(a,_consts[134]))
b=0
*_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c))=l1
k=Fn15158(m,b,i,j,b,b,19,1,2,b,l1,b,b,b,9724551,c)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if 0<=k{goto a
}
d=0
Fn15147(m,d,d,d,19,d)
a=m.M
n=m.ExcPending
if n==0{goto a
}
b:return
d:o=int32(*_u8(a,uint32(l1)))
if o==35{goto a
}
e=0
Fn15833(m,l3,e,1,9760739,l1,e)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q= *_i32(a,uint32(l3)+40)
if q!=0{goto a
}
*_i32(a,uint32(l3)+40)=37
goto a
e:f=0
Fn15833(m,l3,f,1,9726653,l1,f)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l3)+40)
if t!=0{goto a
}
*_i32(a,uint32(l3)+40)=37
goto a
}
func Fn15929(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var f,j,a,k,l,g,h,n,d,c,o,e,p,i,q,r int32
_=k
f=0
j=m.G0
a=j-48
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+44))=f
k=Fn15902(m,a+44,f,l2)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if l4!=0{goto d
}
if l3!=0{goto e
}
d=l2
f:c= *(*int32)(unsafe.Add(b,uint32(a)+44))
if l5!=0{goto g
}
e=0
*(*int32)(unsafe.Add(b,uint32(a)+4))=e
*(*int32)(unsafe.Add(b,uint32(a)))=c
Fn15910(m,l0,d,l1,2,c,e,e,9814399,a)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
b:i= *(*int32)(unsafe.Add(b,uint32(a)+44))
if i!=0{goto h
}
c:m.G0=a+48
return
a:return
d:g= *(*int32)(unsafe.Add(b,uint32(a)+44))
*(*int32)(unsafe.Add(b,uint32(a)+32))=g
*(*int32)(unsafe.Add(b,uint32(a)+36))=l4
if l3!=0{goto i
}
h=l2
j:Fn15910(m,l0,h,l1,2,g,l4,0,9801939,a+32)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
i:h=l3
goto j
e:d=l3
goto f
g: *(*int32)(unsafe.Add(b,uint32(a)+20))=l5
*(*int32)(unsafe.Add(b,uint32(a)+16))=c
Fn15910(m,l0,d,l1,2,c,l5,0,9801735,a+16)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
h:q= *(*int32)(unsafe.Add(b,_consts[9]))
m.T0[q].(func(*base.Module,int32))(m,i)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
goto c
}
func Fn15934(m*base.Module,l0 int32)int32{var a int32
switch l0-1{case 0,3:a=8718872
goto a
case 1:goto b
case 2,8,9,10,11,12,18,19,20:goto c
case 4:goto d
case 5:goto e
case 6:goto f
case 7:goto g
case 13:goto h
case 14:goto i
case 15:goto j
case 16:goto k
case 17:goto l
case 21:goto m
case 22:goto n
case 23:goto o
case 24:goto p
case 25:goto q
default:}
switch l0-2000{case 0:goto r
case 1:goto s
default:}
c:a=8486425
a:return a
s:return 8719903
r:return 8990488
b:return 9512072
o:return 8480609
n:return 8480585
m:return 8480636
p:return 8949671
g:return 9526375
f:return 9530713
e:return 9530657
l:return 8731458
j:return 8718477
k:return 8718454
i:return 8731494
q:return 8901933
h:return 8731438
d:return 8718586
}
func Fn15944(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,G,H,I,w,J,q,f,b,x,n,K,L,g,r,l int32
var y,N,O,P,z,Q,s,h,c,A,o,R,S,i,t,B int32
var C,D,T,U,V,d,j,E,p,W,X,Y,Z,e,k,F int32
var u,aa int32
v=0
G=m.G0
H=m.G4
if G-H<65536{goto f
}
I=m.G0
m.G0=I-32
w= *_i32(a,uint32(l1)+4)
if 0<w{goto g
}
h:u=0
c:aa=m.G0
m.G0=aa+32
return u
f:base.Wasm_trap_unreachable()
for{}
g:J= *_i32(a,uint32(l1))
q=v
f=w
b=J
x=v
i:n= *_i32(a,uint32(q+b))
K= *_i32(a,uint32(n))
if K!=2000{e=f
k=b
goto a
}
L= *_i32(a,uint32(n)+8)
if L!=16{e=f
k=b
goto a
}
g= *_i32(a,uint32(n)+4)
if g==0{e=f
k=b
goto a
}
if l0==g{u=n
goto c
}
r= *_i32(a,uint32(g)+36)
if r&4!=0{e=f
k=b
goto a
}
if r&16==0{e=f
k=b
goto a
}
l= *_i32(a,uint32(g)+56)
if l==0{e=f
k=b
goto a
}
*_i32(a,uint32(g)+36)=r|4
y=0
N=m.G0
O=m.G4
if N-O<65536{goto j
}
P=m.G0
m.G0=P-32
z= *_i32(a,uint32(l)+4)
if 0<z{goto k
}
d:p=0
e:W=m.G0
m.G0=W+32
X= *_i32(a,uint32(g)+36)
*_i32(a,uint32(g)+36)=X^4
if p!=0{u=p
goto c
}
Y= *_i32(a,uint32(l1)+4)
Z= *_i32(a,uint32(l1))
e=Y
k=Z
a:F=x+1
if F<e{q=q+4
f=e
b=k
x=F
goto i
}
goto h
j:base.Wasm_trap_unreachable()
for{}
k:Q= *_i32(a,uint32(l))
s=y
h=z
c=Q
A=y
l:o= *_i32(a,uint32(s+c))
R= *_i32(a,uint32(o))
if R!=2000{d=h
j=c
goto b
}
S= *_i32(a,uint32(o)+8)
if S!=16{d=h
j=c
goto b
}
i= *_i32(a,uint32(o)+4)
if i==0{d=h
j=c
goto b
}
if l0==i{p=o
goto e
}
t= *_i32(a,uint32(i)+36)
if t&4!=0{d=h
j=c
goto b
}
if t&16==0{d=h
j=c
goto b
}
B= *_i32(a,uint32(i)+56)
if B==0{d=h
j=c
goto b
}
C=4
*_i32(a,uint32(i)+36)=t|C
D=Fn15944(m,l0,B)
a=m.M
T= *_i32(a,uint32(i)+36)
*_i32(a,uint32(i)+36)=T^C
if D!=0{p=D
goto e
}
U= *_i32(a,uint32(l)+4)
V= *_i32(a,uint32(l))
d=U
j=V
b:E=A+1
if E<d{s=s+4
h=d
c=j
A=E
goto l
}
goto d
goto d
}
func Fn16046(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var n,o,p,q,b,r,s,t,u,e,f,c,g,h,i,j int32
var v,w,x,y,z,k,A,B,C,l,D,E,d,F,G,H int32
var I,J int32
n=Fn15578(m,9614750)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn15592(m,n,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=Fn15592(m,p,9822789)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+180)
t= *_i32(a,uint32(s))
u= *_i32(a,uint32(l1)+12)
e=2
f=t+u<<(uint(e)%32)
c= *_i32(a,uint32(f))
g=0
h= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(f+4))
if i==g{goto e
}
w=Fn15578(m,8391101)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn15592(m,w,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=Fn15592(m,y,8390771)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c==0{l=k
goto b
}
B=Fn15592(m,k,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=B
f:Fn15894(m,l0,e,1877,g,h,b,d,l3,l4,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if d==0{goto c
}
G= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[G].(func(*base.Module,int32))(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c:if b!=0{goto g
}
d:return
a:return
b:D=Fn15592(m,l,9542285)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=D
goto f
e:if c==0{goto h
}
j=0
Fn15894(m,l0,2,1877,j,h,b,c,l3,l4,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
h:l=0
goto b
g:I= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[I].(func(*base.Module,int32))(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto d
goto d
}
func Fn16497(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,i,e,j,k,f,l,n,b,o,p,q,g,r,s int32
var t,u,v,w,x,y,h,z,A,B int32
d= *_i32(a,uint32(l0)+296)
c=Fn18084(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e=0
if base.B2i32(e<=c)&base.B2i32(uint32(c)<=uint32(l2))==e{goto c
}
b=Fn17984(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{goto d
}
t=Fn17999(m,b,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto e
}
b:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9133944,6367,8829866)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=0
Fn16899(m,l0,80,786691,h,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17985(m,b)
a=m.M
A=m.ExcPending
if A==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9133944,6355,8829866)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=0
Fn16899(m,l0,80,786691,f,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17985(m,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9133944,6361,8829866)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=0
Fn16899(m,l0,80,786691,g,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17985(m,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
f: *_i32(a,uint32(l3))=c
Fn17985(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 1
e:v=Fn17994(m,b,l1,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<v{goto f
}
goto b
goto b
}
func Fn16639(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,u,v,w,e,f,h,k,x,y,z,i,A,B,C,D int32
var l,E,n,c,g,F,G,H,b,o,I,J,K,j,L,N int32
var O,P,p,q,r,Q,s,t int32
if l2!=0{goto d
}
d=0
if l1==d{e=d
goto c
}
u= *_i32(a,uint32(l1))
if u<=d{e=d
goto c
}
v= *_i32(a,uint32(l1)+4)
w= *_i32(a,uint32(v+0))
e=w
c:if e==0{goto e
}
f=e
h=1
f:k=Fn19828(m,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if k!=0{goto g
}
i= -1
h:if l0!=0{goto i
}
C=Fn16384(m,0,393232,i,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
l=C
j:if l==0{goto k
}
if l1==0{goto l
}
E= *_i32(a,uint32(l1))
n=E
m:if n<=h{goto n
}
c=h
o:g=0
if l1==g{b=g
goto b
}
if c<0{b=g
goto b
}
F= *_i32(a,uint32(l1))
if F<=c{b=g
goto b
}
G= *_i32(a,uint32(l1)+4)
H= *_i32(a,uint32(G+c<<2))
b=H
b:o=Fn19828(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if o!=0{goto p
}
j= -1
q:if l0!=0{goto r
}
O=Fn16384(m,0,393233,j,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
p=O
s:if p!=0{goto t
}
t=397
u:return t
e:return 786691
d:f=l2
h=0
goto f
a:return 0
g:y=Fn18558(m,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=y
goto h
i:A=Fn16383(m,l0,393232,i,0,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=A
goto j
k:return 399
l:n= -1
goto m
n:return 1
p:J=Fn18558(m,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j=J
goto q
r:L=Fn16383(m,l0,393233,j,0,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
p=L
goto s
t:q=1
r=c+q
if l1==0{goto v
}
Q= *_i32(a,uint32(l1))
s=Q
w:if s<=r{t=q
goto u
}
c=r
goto o
v:s= -1
goto w
}
func Fn16685(m*base.Module,l0 int32)int32{a:=m.M
var q,b,i,r,s,t,u,v,c,g,d,w,e,j,x,h int32
var y,z,A,B,C,D,E,F,G,k,l,f,H,n,I,J int32
var o,K,L,p int32
q=m.G0
b=q-16
m.G0=b
i= *_i32(a,uint32(l0)+1008)
if i==0{goto b
}
r= *_i32(a,uint32(l0)+44)
s= *_i32(a,uint32(l0)+992)
t= *_i32(a,uint32(l0)+1004)
u=Fn17212(m,r,s+t,i,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+1008)=0
c=u
c:g= *_i32(a,uint32(l0)+2616)
if g!=0{goto d
}
o=c
e:K=Fn16713(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
m.G0=b+16
p=0
return base.B2i32(K!=p)&base.B2i32(o!=p)
b:c=1
goto c
a:return 0
d:d= *_i32(a,uint32(g))
if d!=0{goto f
}
g:if d!=0{goto h
}
n=c
i:I= *_i32(a,uint32(l0)+2616)
Fn16307(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
o=n
goto e
f:w= *_i32(a,uint32(d)+12)
*_i32(a,uint32(g))=w
goto g
h:e=d
j=c
j:x= *_i32(a,uint32(l0)+44)
h= *_i32(a,uint32(e)+8)
y= *_i32(a,uint32(h))
z= *_i32(a,uint32(h)+4)
A=Fn17212(m,x,y,z,b+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(h))
Fn18829(m,C,9128932,563)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(e)+8)
Fn18829(m,E,9128932,564)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn16305(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k=j&A
l= *_i32(a,uint32(l0)+2616)
f= *_i32(a,uint32(l))
if f!=0{goto k
}
l:if f!=0{e=f
j=k
goto j
}
n=k
goto i
k:H= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l))=H
goto l
}
func Fn16783(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,c,k,l,n,o,e,p,q,r,s,t,u,f int32
var v,w,x,y,g,z,A,b,d,B int32
h=m.G0
i=m.G4
if h-i<65536{goto f
}
j=m.G0
m.G0=j-32
c=1
if l2==0{b=c
goto a
}
k= *_i32(a,uint32(l0)+60)
if k==0{goto g
}
q= *_i32(a,uint32(l0)+uint32(_consts[135]))
if q==0{goto b
}
r= *_i32(a,uint32(l0)+952)
if r==0{goto b
}
s= *_i32(a,uint32(l0)+168)
if s!=9{goto b
}
t= *_i32(a,uint32(l0)+2236)
if t==0{goto b
}
u= *_i32(a,uint32(l0)+1856)
if u!=0{goto b
}
f= *_i32(a,uint32(l0)+uint32(_consts[136]))
if f==0{goto d
}
v= *_i32(a,uint32(l0)+32)
w= *_i32(a,uint32(l0)+uint32(_consts[137]))
x=m.T0[f].(func(*base.Module,int32,int32)int32)(m,v,w)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if x!=0{goto d
}
b:g=1
*_i32(a,uint32(l0)+2232)=g
d=g
e:B=m.G0
m.G0=B+32
return d
f:base.Wasm_trap_unreachable()
for{}
a:d=b
goto e
g:if l1!=1024{b=c
goto a
}
l= *_i32(a,uint32(l0)+2236)
if l!=0{b=c
goto a
}
Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
Fn17929(m,9123030,1986,9142953)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
e=0
Fn16899(m,l0,47,233,e,e)
a=m.M
p=m.ExcPending
if p==0{d=0
goto e
}
c:return 0
d: *_i32(a,uint32(l0)+2232)=2
z=Fn16651(m,l0,97)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if z!=0{b=c
goto a
}
b=0
goto a
}
func Fn16849(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,b,f,g,k,l,h,n,o,p,q,i,r,s,t int32
var c,u,j int32
d= *_i32(a,uint32(l1)+8)
if d==0{goto b
}
e= *_i32(a,uint32(l1))
b=int32(*_u8(a,uint32(e)))
if d-1!=b{goto b
}
*_i32(a,uint32(l1)+8)=0
f=1
g=e+f
*_i32(a,uint32(l1))=g+b
if b!=0{goto c
}
b:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9123752,255,8543286)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
h=0
Fn16899(m,l0,50,110,h,h)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
c:o= *_i32(a,uint32(l0)+952)
if o==0{goto d
}
j=f
e:return j
a:return 0
d:p= *_i32(a,uint32(l0)+2152)
Fn18829(m,p,8835380,487)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i64(a,uint32(l0)+2148)=0
i=Fn18843(m,g,b,8835380,496)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+2152)=i
if i!=0{goto f
}
Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9123752,263,8543286)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=0
Fn16899(m,l0,80,786691,c,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=c
goto e
f: *_i32(a,uint32(l0)+2148)=b
return 1
}
func Fn16948(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,n,b,o,c,d,e,f,g,p,q,h,r,s int32
var t,i,u,v,w int32
j=Fn16670(m,l0+2708)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{goto b
}
c= *_i32(a,uint32(l1)+8)
if c!=0{goto c
}
d:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9133899,713,8895634)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h=0
Fn16899(m,l0,50,122,h,h)
a=m.M
r=m.ExcPending
if r==0{return 0
}
a:return 0
b:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9133899,707,8895634)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=0
Fn16899(m,l0,10,182,b,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
e:if 2<=uint32(e){goto f
}
if e==1{goto g
}
h:v=Fn16653(m,l0,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return base.B2i32(v!=0)
c:d= *_i32(a,uint32(l1))
e=int32(*_u8(a,uint32(d)))
f=1
g=c-f
*_i32(a,uint32(l1)+8)=g
*_i32(a,uint32(l1))=d+f
if g==0{goto e
}
goto d
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9133899,723,8895634)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=0
Fn16899(m,l0,47,122,i,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
g: *_i32(a,uint32(l0)+2612)=0
goto h
}
func Fn17060(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,n,o,p,e,q,b,f,r,g,h,s,t,u,i int32
var j,v,w,k,x,y,z,l int32
if l2!=0{goto f
}
g:d=Fn17051(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d!=0{b=d
goto b
}
Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9128311,24,8811233)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=0
Fn17930(m,13,524301,e,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
b:f=0
Fn17053(m,b,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=b+8
h=Fn17089(m,l0,g,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b))=h
if h<=0{goto h
}
t= *_i32(a,uint32(g))
if t==0{goto i
}
if l2==0{goto c
}
u= *_i32(a,uint32(l2))
if u!=0{goto c
}
*_i32(a,uint32(l2))=b
c:l=b
j:return l
f:c= *_i32(a,uint32(l2))
if c!=0{b=c
goto b
}
goto g
a:return 0
d:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9128311,i,8811233)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k=0
Fn17930(m,13,j,k,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l2!=0{goto k
}
e:Fn17052(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
h:i=34
j=112
goto d
i:i=38
j=524301
goto d
k:y= *_i32(a,uint32(l2))
if y!=0{l=0
goto j
}
goto e
goto e
}
func Fn17452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,b,i,o,p,e,q,r,j,s,t,u,f,c,v,g int32
var w,k,x,h,y,z,l,A,B,C,D,E,d int32
_=D
if l0==0{goto d
}
n= *_i32(a,uint32(l0)+44)
b=n
e:i= *_i32(a,uint32(l1)+52)
if i<=0{d=1
goto a
}
if b==0{goto f
}
o= *_i32(a,uint32(l1)+48)
p= *_i32(a,uint32(l1)+56)
e=Fn17210(m,b,o+p,i)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=r& -16
j= *_i32(a,uint32(l0)+44)
s= *_i32(a,uint32(j)+32)
*_i32(a,uint32(l0)+32)=s
t= *_i32(a,uint32(l0)+28)
u= *_i32(a,uint32(j)+28)
*_i32(a,uint32(l0)+28)=t|u&15
if e<=0{d=e
goto a
}
f=l1+52
c=e
g:v= *_i32(a,uint32(f))
g=v-c
*_i32(a,uint32(f))=g
if g<=0{goto h
}
w= *_i32(a,uint32(l1)+56)
k=w+c
*_i32(a,uint32(l1)+56)=k
x= *_i32(a,uint32(l1)+48)
h=Fn17210(m,b,x+k,g)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=z& -16
l= *_i32(a,uint32(l0)+44)
A= *_i32(a,uint32(l)+32)
*_i32(a,uint32(l0)+32)=A
B= *_i32(a,uint32(l0)+28)
C= *_i32(a,uint32(l)+28)
*_i32(a,uint32(l0)+28)=B|C&15
if 0<h{c=h
goto g
}
d=h
a:return d
d:b=0
goto e
f:return 0
b:return 0
h:if l2!=0{goto i
}
c: *_i32(a,uint32(l1)+56)=0
*_i32(a,uint32(l1))=l3
d=c
goto a
i:D=m.T0[l2].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1+48,f,l1+60)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto c
goto c
}
func Fn17474(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,c,u,l,n,j,o,k,p,q,r,b,s,v,t,f int32
var d,w,x,y,z,g,h,i,A,B,C int32
e=0
if l1==e{b=e
goto c
}
c=Fn18840(m,l1,9131723,926)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{goto e
}
n=int32(*_u8(a,uint32(c)))
if n==0{b=c
goto c
}
j=c
o=n
f:k=base.I32_extend8_s(o)
if uint32(k-65)<26{goto g
}
p=k
h: *_u8(a,uint32(j))=uint8(p)
q=j+1
r=int32(*_u8(a,uint32(q)))
if r!=0{j=q
o=r
goto f
}
b=c
c:if l2==0{f=e
goto d
}
s=Fn18840(m,l2,9131723,933)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if s!=0{f=s
goto d
}
t=0
g=t
h=b
i=t
b:Fn18829(m,h,9131723,947)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn18829(m,i,9131723,948)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18829(m,g,9131723,949)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i:return
a:return
e:l=0
g=l
h=l
i=e
goto b
g:p=k^32
goto h
d:d=Fn18826(m,8,9131723,938)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if d==0{goto j
}
*_i32(a,uint32(d)+4)=f
*_i32(a,uint32(d))=b
x= *_i32(a,uint32(l0)+8)
y=Fn19448(m,x,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto i
}
g=d
h=b
i=f
goto b
j:g=0
h=b
i=f
goto b
}
func Fn17772(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,l,n,b,e,o,p,f,q,r,c,g,h,s,i,t int32
var u,v,w,x,j,y,d,z int32
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b)+104)
if e==0{goto f
}
r= *_i32(a,uint32(l1))
if b!=r{goto b
}
c= *_i32(a,uint32(l0)+16)
if c!=0{goto g
}
t= *_i32(a,uint32(l2))
if b!=t{goto b
}
c:u=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=u
d:z=m.G0
m.G0=z+32
return d
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9134136,1046,8691043)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,16,786689,f,f)
a=m.M
q=m.ExcPending
if q==0{d= -1
goto d
}
a:return 0
b:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9134136,1050,8691043)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=0
Fn17930(m,16,101,j,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d= -1
goto d
g:g= *_i32(a,uint32(l1)+4)
if c!=g{goto h
}
h=0
i:if h!=0{goto b
}
s= *_i32(a,uint32(l2))
if b!=s{goto b
}
i= *_i32(a,uint32(l2)+4)
if i==0{goto c
}
if i==c{goto c
}
goto b
h:h=g
goto i
}
func Fn18124(m*base.Module,l0 int32){a:=m.M
var w,H,c,d,e,f,x,g,I,J,y,n,ar,h,K,L int32
var N,as,at,z,A,O,P,Q,R,S,o,p,i,T,U,B int32
var q,au,j,V,W,X,av,aw,C,D,Y,Z,aa,ab,ac,r int32
var s,k,ad,ae,E,t,ax,l,af,ag,ah,ay,az,F,G,ai int32
var aj,ak,al,am,u,v,an,b,aA,aB,ao,aC,ap,aD,aq,aE int32
w=0
if l0==w{goto a
}
H=0
*_i32(a,uint32(l0)+36)=H
c= *_i32(a,uint32(l0)+8)
if c==H{goto a
}
d= *_i32(a,uint32(l0)+16)
if d==0{goto a
}
e= *_i32(a,uint32(l0)+12)
f=w
x=w
m:g= *_i32(a,uint32(f)+uint32(_consts[138]))
if g!=0{goto n
}
I=0
o:if I==0{goto p
}
y= *_i32(a,uint32(c)+12)
if y!=0{goto q
}
n=1
r:ar= *_i32(a,uint32(g)+12)
if y!=ar{o=n
goto b
}
h= *_i32(a,uint32(c)+4)
K= *_i32(a,uint32(g)+4)
if K<h{o=n
goto b
}
if y!=0{goto s
}
L= -1
t:if h<K{goto i
}
if h<=0{goto u
}
N=h<<2-4
as= *_i32(a,uint32(c))
at= *_i32(a,uint32(g))
z=N+as
A=at+N
O=h+1
v:P= *_i32(a,uint32(z))
Q= *_i32(a,uint32(A))
if uint32(Q)<uint32(P){o=n
goto b
}
if uint32(P)<uint32(Q){goto i
}
R=4
S=O-1
if 2<=S{z=z-R
A=A-R
O=S
goto v
}
p=0
e:if p!=0{goto f
}
i= *_i32(a,uint32(f)+uint32(_consts[139]))
if i!=0{goto w
}
T=0
x:if T==0{goto y
}
B= *_i32(a,uint32(d)+12)
if B!=0{goto z
}
q=1
A:au= *_i32(a,uint32(i)+12)
if B!=au{r=q
goto c
}
j= *_i32(a,uint32(d)+4)
V= *_i32(a,uint32(i)+4)
if V<j{r=q
goto c
}
if B!=0{goto B
}
W= -1
C:if j<V{goto j
}
if j<=0{goto D
}
X=j<<2-4
av= *_i32(a,uint32(d))
aw= *_i32(a,uint32(i))
C=X+av
D=aw+X
Y=j+1
E:Z= *_i32(a,uint32(C))
aa= *_i32(a,uint32(D))
if uint32(aa)<uint32(Z){r=q
goto c
}
if uint32(Z)<uint32(aa){goto j
}
ab=4
ac=Y-1
if 2<=ac{C=C-ab
D=D-ab
Y=ac
goto E
}
s=0
g:if s!=0{goto f
}
if e==0{goto F
}
k= *_i32(a,uint32(f)+uint32(_consts[140]))
if k!=0{goto G
}
ad=0
H:if ad==0{goto I
}
E= *_i32(a,uint32(e)+12)
if E!=0{goto J
}
t=1
K:ax= *_i32(a,uint32(k)+12)
if E!=ax{u=t
goto d
}
l= *_i32(a,uint32(e)+4)
af= *_i32(a,uint32(k)+4)
if af<l{u=t
goto d
}
if E!=0{goto L
}
ag= -1
M:if l<af{goto k
}
if l<=0{goto N
}
ah=l<<2-4
ay= *_i32(a,uint32(e))
az= *_i32(a,uint32(k))
F=ah+ay
G=az+ah
ai=l+1
O:aj= *_i32(a,uint32(F))
ak= *_i32(a,uint32(G))
if uint32(ak)<uint32(aj){u=t
goto d
}
if uint32(aj)<uint32(ak){goto k
}
al=4
am=ai-1
if 2<=am{F=F-al
G=G-al
ai=am
goto O
}
v=0
h:if v!=0{goto f
}
b=x*28+24243360
l:if b==0{goto a
}
aA= *_i32(a,uint32(l0)+12)
if aA==0{goto P
}
Q:if b==0{goto R
}
aC= *_i32(a,uint32(b)+4)
ap=aC
S: *_i32(a,uint32(l0)+36)=ap
if b==0{goto T
}
aD= *_i32(a,uint32(b)+12)
aq=aD
U: *_i32(a,uint32(l0)+60)=aq
aE= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=aE+1
a:return
F:b=f+24243360
goto l
V:b=0
goto l
f:an=f+28
if an!=392{f=an
x=x+1
goto m
}
goto V
n:I=c
goto o
p:if c!=0{goto W
}
J=base.B2i32(g!=0)
X:p=J
goto e
W:J= -1
goto X
q:n= -1
goto r
b:p=o
goto e
s:L=1
goto t
i:o=L
goto b
u:p=0
goto e
w:T=d
goto x
y:if d!=0{goto Y
}
U=base.B2i32(i!=0)
Z:s=U
goto g
Y:U= -1
goto Z
z:q= -1
goto A
c:s=r
goto g
B:W=1
goto C
j:r=W
goto c
D:s=0
goto g
G:ad=e
goto H
I:if e!=0{goto aa
}
ae=base.B2i32(k!=0)
ab:v=ae
goto h
aa:ae= -1
goto ab
J:t= -1
goto K
d:v=u
goto h
L:ag=1
goto M
k:u=ag
goto d
N:v=0
goto h
P:if b==0{goto ac
}
aB= *_i32(a,uint32(b)+20)
ao=aB
ad: *_i32(a,uint32(l0)+12)=ao
goto Q
ac:ao=0
goto ad
R:ap=0
goto S
T:aq=0
goto U
}
func Fn18362(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,n,o,f,p,q,r,s,t,e,g,h,u,i,d,j int32
var v,k,w,l,b int32
_=s
switch l1-9{case 0:goto d
case 1:goto e
default:b= -2
}
a:return b
e:e=0
g= *_i32(a,uint32(l0)+12)
if g==e{b=e
goto a
}
h=32
u= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(u))
switch i-1034{case 0:d=h
goto b
case 1:goto f
default:}
if i==1087{d=h
goto b
}
d=57
b:j=Fn18843(m,g+9,d,9128858,235)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
*_i32(a,uint32(l3))=j
if j==0{b=e
goto a
}
k=32
w= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(w))
switch l-1034{case 0:b=k
goto a
case 1:goto g
default:}
if l==1087{b=k
goto a
}
b=57
goto a
d:c=0
n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(n))
f=Fn18349(m,c,l3,l2,o,c,c,c)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
if f==0{b=c
goto a
}
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(q))
s=Fn18579(m,l0,r,f)
a=m.M
t=m.ExcPending
if t==0{return 1
}
c:return 0
f:d=56
goto b
g:return 56
}
func Fn18366(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,h,n,i,f,j,o,k,p,c,d,l,b,g int32
e=0
if l1==e{goto f
}
j= *_i32(a,uint32(l0)+12)
if j==0{g=e
goto d
}
o= *_i32(a,uint32(l2))
k=32
p= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(p))
switch c-1034{case 0:d=k
goto a
case 1:goto g
default:}
if c==1087{d=k
goto a
}
d=57
a:if uint32(o)<uint32(d){g=e
goto d
}
l=32
switch c-1034{case 0:b=l
goto b
case 1:goto h
default:}
if c==1087{b=l
goto b
}
b=57
b: *_i32(a,uint32(l2))=b
if b==0{goto c
}
base.MemoryCopy(m,l1,j+9,b)
c:g=1
d:return g
f:h=32
n= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(n))
switch i-1034{case 0:f=h
goto e
case 1:goto i
default:}
if i==1087{f=h
goto e
}
f=57
e: *_i32(a,uint32(l2))=f
goto c
i: *_i32(a,uint32(l2))=56
goto c
g:d=56
goto a
h:b=56
goto b
}
func Fn18400(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,d,l,n,e,o,p,q,r,f,s,c,t,u int32
var g,v,w,h,x,y,z,A,B,b,C int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
m.G0=k-32
if l2!=0{goto d
}
d=0
e:if d==0{goto f
}
p=int32(*_u8(a,uint32(l0)+1))
if p&8==0{goto g
}
c= *_i32(a,uint32(l0)+24)
if c==0{goto h
}
w= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(w)+32)
if l1==0{goto i
}
z= *_i32(a,uint32(l2))
A=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,l1,l2,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=A
b:C=m.G0
m.G0=C+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:d=l0
goto e
f:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9132003,455,8877749)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=0
Fn17930(m,6,786690,e,e)
a=m.M
o=m.ExcPending
if o==0{b= -1
goto b
}
a:return 0
g:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9132003,460,8877749)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn17930(m,6,151,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b= -1
goto b
h:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9132003,465,8877749)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
Fn17930(m,6,150,g,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b= -2
goto b
i:x=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,l1,l2,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=x
goto b
}
func Fn18519(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,n,e,o,h,p,q,i,r,s,d,t,u,v,w,x int32
var j,y,f,z,A,B,C,g,D,E,F,k,G,H,c,I int32
var l int32
b=0
n= *_i32(a,uint32(l2)+24)
e=Fn18493(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h=0
*_i32(a,uint32(l2)+24)=h
if e==h{goto c
}
s= *_i32(a,uint32(e)+44)
d=Fn17281(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if d!=0{goto d
}
l=b
e:return l
a:return 0
c:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9131175,1675,9116409)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
i=0
Fn17930(m,6,224,i,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
d:u= *_i32(a,uint32(e)+12)
v= *_i32(a,uint32(e)+8)
w= *_i32(a,uint32(l2)+32)
x= *_i32(a,uint32(w)+4)
if x!=2{c=b
goto b
}
j=Fn17288(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=Fn17288(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if f==0{c=b
goto b
}
A=Fn17776(m,v,u,j,f,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{c=b
goto b
}
C= *_i32(a,uint32(l2)+32)
g= *_i32(a,uint32(C))
D=int32(*_u8(a,uint32(g)))
if D!=113{c=b
goto b
}
E=int32(*_u8(a,uint32(g)+1))
if E!=120{goto f
}
k=j
g: *_i32(a,uint32(l2)+24)=k
G=Fn18495(m,l0,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=G
b:Fn17285(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
l=c
goto e
f:F=int32(*_u8(a,uint32(g)+1))
if F!=121{c=b
goto b
}
k=f
goto g
}
func Fn18610(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,g,h,i,b,p,q,r,s,t,u,c,j,d,e,f int32
var v,w,k,x,y,z,A,l,B,n int32
if l0!=0{goto d
}
Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9126013,64,8499187)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l=0
Fn17930(m,6,150,l,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
n= -2
e:return n
d:Fn18624(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0))=l1
g= -2
h=150
i=64
b= *_i32(a,uint32(l0)+16)
if b==0{d=g
e=h
f=i
goto b
}
p= *_i32(a,uint32(b)+56)
if p==0{d=g
e=h
f=i
goto b
}
switch l1-2{case 0:goto f
default:case 2:goto g
}
q= *_i32(a,uint32(l0)+20)
j=q
h:if j!=0{n=1
goto e
}
d=0
e=134
f=51
b:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9126013,f,8499187)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k=0
Fn17930(m,6,e,k,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn18624(m,l0)
a=m.M
y=m.ExcPending
if y==0{*_i32(a,uint32(l0))=0
return d
}
a:return 0
c: *_i32(a,uint32(l0)+20)=c
j=c
goto h
g:t=Fn18440(m,b,3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=t
goto c
f:r=Fn18440(m,b,132)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=r
goto c
}
func Fn18820(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,n,o,p,e,q,r,f,g,d,b,h,i,s int32
var t,c,u,v int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
if l1==0{goto a
}
n=Fn19032(m,28161988,11641)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n==0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[141]))
if p==0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[142]))
if e==0{goto a
}
q= *_i32(a,uint32(e)+4)
r= *_i32(a,uint32(q))
if base.B2i32(r==1)==0{goto a
}
f= *_i32(a,uint32(l1))
if f==0{goto a
}
g=f
d=0
e:b=g
f:h= *_i32(a,uint32(b)+4)
if l0==0{goto c
}
if l0==h{goto c
}
i= *_i32(a,uint32(b)+12)
if i!=0{g=i
d=b
goto e
}
a:v=m.G0
m.G0=v+32
return
d:base.Wasm_trap_unreachable()
for{}
b:return
c:s= *_i32(a,uint32(b)+8)
m.T0[s].(func(*base.Module,int32))(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c= *_i32(a,uint32(b)+12)
if d==0{goto g
}
*_i32(a,uint32(d)+12)=c
h:Fn18829(m,b,9132944,383)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if c!=0{b=c
goto f
}
goto a
g: *_i32(a,uint32(l1))=c
goto h
}
func Fn18885(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,g,h,e,i,j,c,b,k,f,l,n,o,p,q int32
d=0
if l0==d{goto b
}
if l1==0{goto b
}
if l2!=0{goto c
}
b:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9132556,329,8847554)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
e=0
Fn17930(m,15,786690,e,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
c:if l3==0{goto d
}
c=l3
e:b=Fn18827(m,40,9132556,55)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto f
}
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=l1
f=int32(uint32(c+8)>>3)
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+16)=f
l= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=l+f
n= *_i32(a,uint32(l0)+8)
o=Fn19448(m,n,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<=0{goto g
}
*_i32(a,uint32(b)+24)=l2
return 1
a:return 0
d:j=Fn37997(m,l2)
a=m.M
c=j
goto e
f:return 0
g:Fn18829(m,b,9132556,68)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
}
func Fn18969(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,j,e,k,f,l,g,c,n,h,o,p,q,r,i,s int32
var t,u,v,w,x,d int32
b=Fn18827(m,8,9131519,814)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b==0{d=0
goto b
}
e=Fn18840(m,l1,9131519,815)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b))=e
if e==0{goto c
}
f=Fn18840(m,l2,9131519,816)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+4)=f
if f==0{goto c
}
g= *_i32(a,uint32(l0))
if g==0{goto d
}
h=g
e:o=Fn19448(m,h,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if 0<o{d=1
goto b
}
f:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9131519,822,9076497)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=0
Fn17930(m,15,524303,i,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:t= *_i32(a,uint32(b))
Fn18829(m,t,9131519,830)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+4)
Fn18829(m,v,9131519,831)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn18829(m,b,9131519,832)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=0
b:return d
a:return 0
d:c=Fn19435(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c!=0{goto g
}
h: *_i32(a,uint32(l0))=c
if c==0{goto f
}
h=c
goto e
g: *_i32(a,uint32(c)+24)=11657
goto h
}
func Fn19015(m*base.Module,l0 int32){a:=m.M
var p,b,q,c,j,k,g,l,h,r,n,o,s,d int32
var e,i,f int64
p=m.G0
b=p-128
m.G0=b
if l0!=0{goto b
}
c:m.G0=b+128
return
b: *_i32(a,uint32(b)+64)=0
q= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=q
c=0
e=0
d:j=c<<2
k=j+(b- -64)
g= *_i32(a,uint32(k))
if 16<=g{goto e
}
l= *_i32(a,uint32(b+j))
*_i32(a,uint32(k))=g+1
if l==0{d=c
f=e
goto a
}
h= *_i32(a,uint32(l+g<<2))
if h==0{d=c
f=e
goto a
}
i=base.I64_extend_i32_s(g)|e&-16
r= *_i32(a,uint32(l0))
if c<r-1{goto f
}
Fn19231(m,i,h)
a=m.M
s=m.ExcPending
if s!=0{goto g
}
d=c
f=i
a:if 0<=d{c=d
e=f
goto d
}
goto c
e:d=c-1
f=int64(uint64(e)>>4)
goto a
f:n=c+1
o=n<<2
*_i32(a,uint32(b+o))=h
*_i32(a,uint32(b- -64+o))=0
d=n
f=i<<4
goto a
g:return
}
func Fn19103(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,c,f,g,F,r,s,h,G,H,I,i,j,J,K,t int32
var u,v,w,x,y,L,k,z,n,o,l,N,O,P,b,A int32
var p,B,Q,C,R,S,D,T,U,q,E,d int32
e=0
if l0==e{d=e
goto a
}
c= *_i32(a,uint32(l0)+16)
f= -2
g:g=f+2
if c==0{goto h
}
F= *_i32(a,uint32(c))
r=F
i:if r<=g{d=e
goto a
}
s=f+1
h=0
if c==h{i=h
goto b
}
if g<0{i=h
goto b
}
G= *_i32(a,uint32(c))
if G<=g{i=h
goto b
}
H= *_i32(a,uint32(c)+4)
I= *_i32(a,uint32(H+g<<2))
i=I
b:j= *_i32(a,uint32(i))
J= *_i32(a,uint32(l1))
K= *_i32(a,uint32(j))
t=Fn19073(m,J,K)
a=m.M
if t!=0{k=t
goto c
}
u=8
v=Fn17056(m,l1+u,j+u)
a=m.M
if v!=0{k=v
goto c
}
w=24
x=Fn17056(m,l1+w,j+w)
a=m.M
if x!=0{k=x
goto c
}
y=40
L=Fn16995(m,l1+y,j+y)
a=m.M
k=L
c:if k!=0{f=s
goto g
}
z= -1
if s<z{d=e
goto a
}
n= *_i32(a,uint32(l0)+16)
o=f+2
l=0
if n==l{b=l
goto d
}
if o<0{b=l
goto d
}
N= *_i32(a,uint32(n))
if N<=o{b=l
goto d
}
O= *_i32(a,uint32(n)+4)
P= *_i32(a,uint32(O+o<<2))
b=P
d:if b==0{q=z
goto e
}
A= *_i32(a,uint32(b)+4)
p= *_i32(a,uint32(A))
if p!=1{goto f
}
B= *_i32(a,uint32(A)+4)
if l4!=0{goto j
}
k:if l3==0{goto f
}
C= *_i32(a,uint32(B)+4)
if C!=0{goto l
}
D= -1
m: *_i32(a,uint32(l3))=D
f:if l5!=0{goto n
}
o:if l6==0{q=p
goto e
}
U= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l6))=U
q=p
e:E=1
if l2==0{d=E
goto a
}
*_i32(a,uint32(l2))=q
d=E
a:return d
h:r= -1
goto i
j:Q= *_i32(a,uint32(B))
*_i32(a,uint32(l4))=Q
goto k
l:R=Fn17006(m,C)
a=m.M
S=m.ExcPending
if S==0{D=R
goto m
}
return 0
n:T= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l5))=T
goto o
}
func Fn19296(m*base.Module,l0 int32)int32{a:=m.M
var o,b,i,p,j,d,c,q,e,r,s,t,u,v,k,l int32
var n,f,w,x,g,h int32
o=m.G0
b=o-32
m.G0=b
i= *_i32(a,uint32(l0)+32)
p= *_i32(a,uint32(l0)+28)
j=i-p
if uint32(j)<=uint32(i){goto c
}
d=0
d:c=int32(uint32(d+7)>>3)
q= *_i32(a,uint32(l0)+20)
e= *_i32(a,uint32(l0)+4)
if uint32(q-e)<uint32(c){goto e
}
k= *_i32(a,uint32(l0)+16)
l=k-e
if uint32(l)<uint32(c){goto f
}
n=l
g:if uint32(e)<uint32(k){goto h
}
f=c
i:w=Fn19297(m,l0,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{h=f
goto b
}
g=0
*_i32(a,uint32(l0)+20)=g
*_i32(a,uint32(l0)+4)=g
h=g
b:m.G0=b+32
return h
c:d=j
goto d
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9127656,249,9074379)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b+16))=u
*_i32(a,uint32(b)+12)=t
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=1
Fn17930(m,36,125,8439030,b)
a=m.M
v=m.ExcPending
if v==0{h=0
goto b
}
a:return 0
f:n=c
goto g
h:f=n
goto i
}
func Fn19793(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var g,o,p,a,A,B,q,d,c,e,r,s,t,u,v,h int32
var i,j,k,w,x,y,l,z,n,f int32
g=0
if l1!=l3{f=g
goto a
}
if l1==0{goto b
}
o=l0+l1
p=l1+l2
a= -1
e:A=int32(*(*uint8)(unsafe.Add(b,uint32(a+o))))
if A==64{goto c
}
B=int32(*(*uint8)(unsafe.Add(b,uint32(a+p))))
if B==64{goto c
}
q=a-1
if l1+q!= -1{a=q
goto e
}
b:h=l1
f:i=0
if h==i{n=i
goto d
}
j=l0
k=l2
w=h
g:x=int32(*(*uint8)(unsafe.Add(b,uint32(j))))
y=int32(*(*uint8)(unsafe.Add(b,uint32(k))))
if x==y{goto h
}
n=x-y
d:f=base.B2i32(n==0)
a:return f
i:if a!=0{goto j
}
k:v=l1+a
if v!=0{h=v
goto f
}
goto b
c:goto i
j:d=a
l:c=int32(*(*uint8)(unsafe.Add(b,uint32(d+o))))
if c==0{f=g
goto a
}
e=int32(*(*uint8)(unsafe.Add(b,uint32(d+p))))
if e!=c{goto m
}
n:u=d+1
if u!=0{d=u
goto l
}
goto k
m:if uint32((e-65)&255)<26{goto o
}
r=e
p:s=255
if uint32((c-65)&s)<26{goto q
}
t=c
r:if r&s!=t{f=g
goto a
}
goto n
o:r=e|32
goto p
q:t=c|32
goto r
h:l=1
z=w-l
if z!=0{j=j+l
k=k+l
w=z
goto g
}
n=i
goto d
}
func Fn19890(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,h,c,b,i,j,d,k,l,n,o,p,g,q,r int32
var s int32
e=0
if l0|l1==e{goto c
}
if l1==0{goto d
}
f=Fn19072(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if f!=0{c=f
goto b
}
return 0
c:return 0
b:b=Fn18827(m,16,9134375,52)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto e
}
d=Fn19435(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d!=0{goto f
}
g: *_i32(a,uint32(b)+12)=d
if d==0{goto h
}
if l2!=0{goto i
}
j:if c==0{goto k
}
*_i32(a,uint32(b)+4)=c
if l0==0{goto l
}
m:s= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+8)=s
*_i32(a,uint32(l0)+4)=0
l:return b
d:c=e
goto b
a:return 0
e:Fn17014(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
f: *_i32(a,uint32(d)+24)=12235
goto g
h:Fn18829(m,b,9134375,59)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17014(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9134375,61,8436488)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=0
Fn17930(m,34,524303,g,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
i: *_i32(a,uint32(b))=16
goto j
k:r= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(l0))=0
goto m
}
func Fn20185(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,g,h,i,j,k,l,n,c,o,p,q,d,r,s,t int32
var u,v,w,x,y,e,b,z int32
var A int64
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
i=int32(*_u8(a,uint32(l0)+408))
j=i&254|l6
*_u8(a,uint32(l0)+408)=uint8(j)
if l1==0{goto b
}
k= *_i32(a,uint32(l0)+24)
if k!=l2{goto e
}
if l2==0{goto b
}
base.MemoryCopy(m,l0+28,l1,l2)
b:if l3!=0{goto f
}
g:t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t))
v=m.T0[u].(func(*base.Module,int32)int32)(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto h
}
e=0
i:b=e
c:z=m.G0
m.G0=z+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9120663,105,8498903)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=0
Fn17930(m,57,105,c,c)
a=m.M
o=m.ExcPending
if o==0{b=0
goto c
}
a:return 0
f:if l4==12{s= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l0)+148)=s
A= *_i64(a,uint32(l3))
*_i64(a,uint32(l0)+140)=A
goto g
}
Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9120663,112,8498903)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=0
Fn17930(m,57,109,d,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=0
goto c
h:x=Fn20192(m,l0,l5)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=x
goto i
}
func Fn20553(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var g,h,i,j,c,k,l,n,d,o,p,q,r,s,e,t int32
var u,v,w,x,y,z,f,b,A int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j=int32(*_u8(a,uint32(l0)))
c=j&-2|l6
*_u8(a,uint32(l0))=uint8(c)
if l3!=0{goto d
}
e:if l1!=0{goto f
}
g:y=Fn20549(m,l0,l5)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=y
h:b=f
b:A=m.G0
m.G0=A+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:k= *_i32(a,uint32(l0)+4)
if 15-k!=l4{goto i
}
if l4!=0{goto j
}
k:p=c|4
*_u8(a,uint32(l0))=uint8(p)
goto e
i:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9126856,236,8499245)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=0
Fn17930(m,57,109,d,d)
a=m.M
o=m.ExcPending
if o==0{b=0
goto b
}
a:return 0
j:base.MemoryCopy(m,l0+24,l3,l4)
goto k
f:q= *_i32(a,uint32(l0)+12)
if q!=l2{goto l
}
u= *_i32(a,uint32(l0)+108)
v= *_i32(a,uint32(u))
w=m.T0[v].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{f=0
goto h
}
goto g
l:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9126856,244,8499245)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=0
Fn17930(m,57,105,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=0
goto b
}
func Fn20892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var n,c,e,o,b,p,q,r,g,s,h,t,u,v,w,x int32
var y,i,f,z,j,A,B,k,l,d int32
n=m.G0
c=n-16
m.G0=c
e= *_i32(a,uint32(l0))
o= *_i32(a,uint32(e)+144)
b= *_i32(a,uint32(o)+12)
if l3==0{goto d
}
r= *_i32(a,uint32(e)+148)
g= *_i32(a,uint32(r)+28)
s= *_i32(a,uint32(e)+152)
h= *_i32(a,uint32(s)+20)
t=Fn18855(m,l6,b,c+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto b
}
m.T0[g].(func(*base.Module,int32,int32))(m,l5,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(c)+12)
x=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l4,l5,l1,b,w,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto b
}
i=1
if l3==i{d=i
goto c
}
f=l2+1
e:m.T0[g].(func(*base.Module,int32,int32))(m,l5,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j= *_i32(a,uint32(c)+12)
A=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l4,l5,j,b,j,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto b
}
k=1
l=f+k
if uint32(l)<uint32(l2+l3){f=l
goto e
}
d=k
c:m.G0=c+16
return d
d:p=Fn18872(m,l6,l1,b)
a=m.M
q=m.ExcPending
if q==0{d=p
goto c
}
a:return 0
b:d=0
goto c
}
func Fn20921(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,i,c,j,g,k,e,l,n,o,p,q,r,s,t,u int32
var v,w,f,x,h,y,d int32
b=0
i=m.G0
c=i-4096
m.G0=c
if l4==b{d=b
goto b
}
j= *_i32(a,uint32(l4)+32)
if j==0{d=b
goto b
}
if l0==0{d=b
goto b
}
if l3==0{d=b
goto b
}
if l2==0{d=b
goto b
}
g= *_i32(a,uint32(l4))
k= *_i32(a,uint32(g)+20)
if l1!=k{d=b
goto b
}
e=Fn17984(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e==0{d=b
goto b
}
n= *_i32(a,uint32(g)+32)
switch n-1454{case 0:goto d
case 1:goto e
case 2:goto f
default:}
g:Fn18832(m,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=0
h:Fn17985(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=h
b:m.G0=c+4096
return d
a:return 0
c:if f!=0{h=1
goto h
}
goto g
f:u=Fn20922(m,l0,l2,l3,c,e,l4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn18832(m,c,4096)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=u
goto c
e:r=Fn20922(m,l0,l2,l3,c,e,l4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18832(m,c,3072)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=r
goto c
d:o=Fn20922(m,l0,l2,l3,c,e,l4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn18832(m,c,2048)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=o
goto c
}
func Fn21692(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,l,d,n,e,f,o,b,p,q,r,s,t,g,u,v int32
var w,h,x,y,z,A,i,j,B,C,c int32
k=Fn21682(m,l2,base.B2i32(l1==8192))
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{goto d
}
d=Fn21683(m,l0,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d<=0{c=d
goto b
}
if l3!=0{goto e
}
f: *_i32(a,uint32(l0)+20)=l1
B=Fn21684(m,l0,l4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=B
b:return c
a:return 0
d:return 0
e:e= *_i32(a,uint32(l2)+8)
f= *_i32(a,uint32(l3)+8)
o= *_i32(a,uint32(l2)+44)
b=Fn17281(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto g
}
if e==0{goto c
}
if f==0{goto c
}
q=Fn17771(m,e,f,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto h
}
c:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9126502,232,8569753)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
Fn17930(m,57,203,g,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17285(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
g:return 0
h:Fn17285(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=0
x=Fn21682(m,l3,base.B2i32(l1==4096))
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{c=h
goto b
}
z= *_i32(a,uint32(l0)+4)
Fn17726(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=0
*_i32(a,uint32(l0)+4)=i
j= *_i32(a,uint32(l3)+28)
*_i32(a,uint32(l3)+28)=j+1
if base.B2i32(i<j)==0{c=h
goto b
}
*_i32(a,uint32(l0)+4)=l3
goto f
}
func Fn22226(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,b,B,d int32
c=0
if l0==c{d=c
goto c
}
e=Fn18072(m,l0,9420218)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{b=24505808
goto b
}
g=Fn18072(m,l0,9394632)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{b=24505816
goto b
}
i=Fn18072(m,l0,9380767)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{b=24505824
goto b
}
k=Fn18072(m,l0,9392597)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{b=24505832
goto b
}
n=Fn18072(m,l0,9409957)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{b=24505840
goto b
}
p=Fn18072(m,l0,9394448)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{b=24505848
goto b
}
r=Fn18072(m,l0,9380461)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{b=24505856
goto b
}
t=Fn18072(m,l0,9394623)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{b=24505864
goto b
}
v=Fn18072(m,l0,9380731)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{b=24505872
goto b
}
x=Fn18072(m,l0,9392588)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{b=24505880
goto b
}
z=Fn18072(m,l0,9409921)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{d=c
goto c
}
b=24505888
b:B= *_i32(a,uint32(b))
d=B
c:return d
a:return 0
}
func Fn22571(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,c,i,u,v,f,w,g,x,j,k,y,z,h,A,l int32
var B,C,D,E,F,G,H,n,d,o,p,q,e,r,s,I int32
var J,b int32
_=J
t=m.G0
c=t-16
m.G0=c
i= *_i32(a,uint32(l0)+324)
if i!=0{g=i
goto c
}
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l0)+4)
f=Fn18003(m,u,l0+13,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+324)=f
if f!=0{g=f
goto c
}
b=0
b:m.G0=c+16
return b
c:if g==0{goto d
}
x= *_i32(a,uint32(g)+12)
j=1
k=int32(uint32(x)>>(uint(j)%32))&j
e:if k!=0{goto f
}
l=1
if l1==0{b=l
goto b
}
B=Fn37997(m,l1)
a=m.M
if uint32(B)<=49{goto g
}
h:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9130214,113,8935109)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(c))=l1
Fn17930(m,57,122,8607290,c)
a=m.M
H=m.ExcPending
if H==0{b=0
goto b
}
a:return 0
d:k=0
goto e
f:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9130214,104,8935109)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
h=0
Fn17930(m,57,183,h,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=h
goto b
i:n=l0+13
d=0
j:o=n+d
p=l1+d
q=int32(*_u8(a,uint32(p)))
if q==0{goto k
}
*_u8(a,uint32(o))=uint8(q)
e=d+1
if 49!=e{d=e
goto j
}
r=n+e
s=l1+e
l:I=0
*_u8(a,uint32(r))=uint8(I)
J=Fn37997(m,s)
a=m.M
b=l
goto b
g:C= *_i32(a,uint32(l0)+324)
D=Fn18072(m,C,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto i
}
goto h
k:r=o
s=p
goto l
}
func Fn22648(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,i,j,k,d,e,l,n,o,f,p,q,r,g,s,t int32
var u,v,w,x,y,z,A,b,h,B int32
c=0
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
d=0
*_i32(a,uint32(l0)+72)=d
*_i32(a,uint32(l0)+108)=d
e=int32(*_u8(a,uint32(l0)+80))
l=e&253|l6<<1
*_u8(a,uint32(l0)+80)=uint8(l)
if l3!=0{goto e
}
if e&4==0{goto b
}
f= *_i32(a,uint32(l0)+64)
if f==0{goto b
}
base.MemoryCopy(m,l0+32,l0,f)
b:if l1!=0{goto f
}
g:z=Fn20536(m,l0,l5)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=z
c:h=b
h:B=m.G0
m.G0=B+32
return h
d:base.Wasm_trap_unreachable()
for{}
e:n=Fn20546(m,l0,l3,l4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto b
}
b=c
goto c
a:return 0
f:p= *_i32(a,uint32(l0)+60)
if p!=l2{goto i
}
t= *_i32(a,uint32(l0)+112)
u= *_i32(a,uint32(t))
v=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{b=c
goto c
}
x=int32(*_u8(a,uint32(l0)+80))
y=x|8
*_u8(a,uint32(l0)+80)=uint8(y)
goto g
i:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9123446,94,8498979)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=0
Fn17930(m,57,105,g,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=0
goto h
}
func Fn22926(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,j,k,b,c,d,e,l,n,f,o,p,q,g,r,s int32
var t,h,u,v int32
_=u
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(l0)+64)=l1
if l1==3082{goto c
}
if l1&251!=10{goto c
}
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+68)
if d!=0{goto f
}
f=0
g: *_i32(a,uint32(l0)+76)=f
c:if l2==0{goto h
}
q= *_i32(a,uint32(l0)+292)
if q==0{goto i
}
d: *_i32(a,uint32(b)+12)=l3
s=Fn22929(m,l0,l2,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h= *_i32(a,uint32(l0)+292)
if h==0{goto b
}
u=Fn22917(m,h,s,-1,1,15567)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
f:e=0
l=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,c,e,e)
a=m.M
n=m.ExcPending
if n==0{f=l
goto g
}
a:return
h: *_i32(a,uint32(l0)+64)=l1
if l1==0{goto j
}
k:Fn22921(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
l: *_i32(a,uint32(l0)+68)= -1
goto b
j:o= *_i32(a,uint32(l0)+292)
if o==0{goto l
}
goto k
i:g=Fn22928(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+292)=g
if g==0{goto b
}
goto d
goto d
}
func Fn22975(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x int32
_,_=s,u
d= *_i32(a,uint32(l1)+8)
b=d-1
*_i32(a,uint32(l1)+8)=b
if b==0{goto d
}
e:return
d:c= *_i32(a,uint32(l1)+16)
if c!=0{goto f
}
g:if l0==0{goto b
}
g= *_i32(a,uint32(l0)+356)
if uint32(g)<=uint32(l1){goto c
}
h= *_i32(a,uint32(l0)+348)
if uint32(h)<=uint32(l1){goto h
}
j= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(j){goto c
}
k= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=k
*_i32(a,uint32(l0)+336)=l1
return
f:e= *_i32(a,uint32(l1)+12)
m.T0[c].(func(*base.Module,int32))(m,e)
a=m.M
f=m.ExcPending
if f==0{goto g
}
a:return
b:o= *(*int32)(unsafe.Add(a,_consts[143]))
if o!=0{goto i
}
j:w= *(*int32)(unsafe.Add(a,_consts[145]))
m.T0[w].(func(*base.Module,int32))(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto e
c:l= *_i32(a,uint32(l0)+528)
if l==0{goto b
}
Fn22852(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
h:i= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=i
*_i32(a,uint32(l0)+344)=l1
return
i:p= *(*int32)(unsafe.Add(a,_consts[144]))
q=m.T0[p].(func(*base.Module,int32)int32)(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=28166848
t= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=t-q
u=28166884
v= *(*int32)(unsafe.Add(a,_consts[147]))
*(*int32)(unsafe.Add(a,_consts[147]))=v-1
goto j
}
func Fn23157(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var b,i,f,o,p,j,q,k,r,s,d int32
var c,l,t,g,n,h,u,e int64
b= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(b)+36)
if i&4!=0{goto c
}
c=l3+base.I64_extend_i32_s(l2)
l= *_i64(a,uint32(b))
if l<c{goto d
}
e:if l2!=0{goto f
}
g:d=0
a:return d
c:return 778
d:t= *_i64(a,uint32(b)+8)
if t<c{goto h
}
e=l
i:if l3<=e{goto b
}
k=base.I32_wrap_i64(l3-e)
if k==0{goto b
}
r= *_i32(a,uint32(b)+24)
base.MemoryFill(m,r+base.I32_wrap_i64(e),int32(0),k)
b: *_i64(a,uint32(b))=c
goto e
h:f=13
if i&2==0{d=f
goto a
}
o= *_i32(a,uint32(b)+32)
if 0<o{d=f
goto a
}
g= *_i64(a,uint32(b)+16)
if g<c{d=f
goto a
}
p= *_i32(a,uint32(b)+24)
n=c<<1
if n<g{goto j
}
h=g
k:j=Fn22861(m,p,h)
a=m.M
q=m.ExcPending
if q!=0{goto l
}
if j==0{goto m
}
*_i64(a,uint32(b)+8)=h
*_i32(a,uint32(b)+24)=j
u= *_i64(a,uint32(b))
e=u
goto i
j:h=n
goto k
l:return 0
m:return 3082
f:s= *_i32(a,uint32(b)+24)
base.MemoryCopy(m,s+base.I32_wrap_i64(l3),l1,l2)
goto g
}
func Fn23255(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,h,b,i,j,k,l,n,o,p,q,e,d,r int32
var s,t int32
c= *_i32(a,uint32(l0)+20)
f=int32(*_u8(a,uint32(l0)+17))
if f&144==0{goto d
}
e:Fn22978(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
f:b=Fn22872(m,c,32)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto g
}
if c==0{goto b
}
j= *_i32(a,uint32(c)+360)
if uint32(j)<=uint32(b){goto b
}
k= *_i32(a,uint32(c)+348)
if uint32(k)<=uint32(b){e=128
goto c
}
l= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(l){goto b
}
n=int32(*_u16(a,uint32(c)+310))
e=n
c:d=0
*_i32(a,uint32(b)+20)=d
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+28)=d
r=1
*_u16(a,uint32(b)+26)=uint16(r)
*_i32(a,uint32(l0)+36)=15611
s=4112
*_u16(a,uint32(l0)+16)=uint16(s)
*_i32(a,uint32(l0)+8)=b
*_i32(a,uint32(b)+16)=b+32
t=int32(uint32(e+1048544)>>4)
*_u16(a,uint32(b)+24)=uint16(t)
return d
d:g= *_i32(a,uint32(l0)+24)
if g==0{goto f
}
goto e
a:return 0
g:return 7
b:o= *(*int32)(unsafe.Add(a,_consts[144]))
p=m.T0[o].(func(*base.Module,int32)int32)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=p
goto c
}
func Fn23313(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
_,_=s,u
c=m.G0
d=m.G4
if c-d<65536{goto e
}
e=m.G0
m.G0=e-32
Fn22930(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b==0{goto c
}
g= *_i32(a,uint32(b)+356)
if uint32(g)<=uint32(l0){goto d
}
h= *_i32(a,uint32(b)+348)
if uint32(h)<=uint32(l0){goto f
}
j= *_i32(a,uint32(b)+352)
if uint32(l0)<uint32(j){goto d
}
k= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l0))=k
*_i32(a,uint32(b)+336)=l0
b:y=m.G0
m.G0=y+32
return
e:base.Wasm_trap_unreachable()
for{}
a:return
c:o= *(*int32)(unsafe.Add(a,_consts[143]))
if o!=0{goto g
}
h:w= *(*int32)(unsafe.Add(a,_consts[145]))
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
d:l= *_i32(a,uint32(b)+528)
if l==0{goto c
}
Fn22852(m,b,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
f:i= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l0))=i
*_i32(a,uint32(b)+344)=l0
goto b
g:p= *(*int32)(unsafe.Add(a,_consts[144]))
q=m.T0[p].(func(*base.Module,int32)int32)(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=28166848
t= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=t-q
u=28166884
v= *(*int32)(unsafe.Add(a,_consts[147]))
*(*int32)(unsafe.Add(a,_consts[147]))=v-1
goto h
}
func Fn23369(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,c,y int32
_,_=s,u
d=m.G0
e=m.G4
if d-e<65536{goto e
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+12)
if b==0{goto c
}
g= *_i32(a,uint32(b)+356)
if uint32(g)<=uint32(l0){goto d
}
h= *_i32(a,uint32(b)+348)
if uint32(h)<=uint32(l0){goto f
}
j= *_i32(a,uint32(b)+352)
if uint32(l0)<uint32(j){goto d
}
k= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l0))=k
*_i32(a,uint32(b)+336)=l0
c=0
a:y=m.G0
m.G0=y+32
return c
e:base.Wasm_trap_unreachable()
for{}
c:o= *(*int32)(unsafe.Add(a,_consts[143]))
if o!=0{goto g
}
h:w= *(*int32)(unsafe.Add(a,_consts[145]))
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c=0
goto a
d:l= *_i32(a,uint32(b)+528)
if l==0{goto c
}
Fn22852(m,b,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
c=0
goto a
f:i= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l0))=i
*_i32(a,uint32(b)+344)=l0
c=0
goto a
b:return 0
g:p= *(*int32)(unsafe.Add(a,_consts[144]))
q=m.T0[p].(func(*base.Module,int32)int32)(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s=28166848
t= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=t-q
u=28166884
v= *(*int32)(unsafe.Add(a,_consts[147]))
*(*int32)(unsafe.Add(a,_consts[147]))=v-1
goto h
}
func Fn23557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,f,b,g,l,h,n,c,o,p,q,r,i,s,t,d int32
var u,v,j,w,x,y,z,A,B,e,C int32
k= *_i32(a,uint32(l0)+40)
if k!=0{goto a
}
f=1
if uint32(f)<uint32(l1-f){goto a
}
b= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(b))
l=int32(*_u8(a,uint32(g)+87))
if l!=0{goto b
}
h=l3*20
n= *_i32(a,uint32(b)+104)
c=h+n
o=int32(*_i8(a,uint32(c)+1))
p= *_i32(a,uint32(c)+16)
Fn23059(m,g,o,p)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
*_i32(a,uint32(c)+16)=0
r=189
*_u16(a,uint32(c))=uint16(r)
i= *_i32(a,uint32(b))
s=int32(*_u8(a,uint32(i)+87))
if s!=0{goto b
}
t= *_i32(a,uint32(b)+104)
d=t+h
u=int32(*_u8(a,uint32(d+20)))
if u!=190{goto b
}
v=int32(*_i8(a,uint32(d+21)))
j=d+36
w= *_i32(a,uint32(j))
Fn23059(m,i,v,w)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i32(a,uint32(j))=0
y=189
*_u16(a,uint32(d+20))=uint16(y)
b:if l1!=2{goto a
}
z= *_i32(a,uint32(b))
A=int32(*_u8(a,uint32(z)+87))
if A==0{goto d
}
e=28167352
e: *_i32(a,uint32(e)+8)=l2
*_i32(a,uint32(e)+4)=1
C=77
*_u8(a,uint32(e))=uint8(C)
a:return
c:return
d:B= *_i32(a,uint32(b)+104)
e=B+l3*20
goto e
}
func Fn23560(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
_,_=p,r
b= *_i32(a,uint32(l1)+44)
c= *_i32(a,uint32(b))
if l0==0{goto c
}
d= *_i32(a,uint32(l0)+356)
if uint32(d)<=uint32(b){goto d
}
e= *_i32(a,uint32(l0)+348)
if uint32(e)<=uint32(b){goto e
}
g= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(g){goto d
}
h= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=h
*_i32(a,uint32(l0)+336)=b
a: *_i32(a,uint32(l1)+44)=0
v=int32(*_u16(a,uint32(l1)+13))
w=v&65531
*_u16(a,uint32(l1)+13)=uint16(w)
return c
c:k= *(*int32)(unsafe.Add(a,_consts[143]))
if k!=0{goto f
}
g:t= *(*int32)(unsafe.Add(a,_consts[145]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto a
d:i= *_i32(a,uint32(l0)+528)
if i==0{goto c
}
Fn22852(m,l0,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
e:f= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=f
*_i32(a,uint32(l0)+344)=b
goto a
b:return 0
f:l= *(*int32)(unsafe.Add(a,_consts[144]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p=28166848
q= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=q-n
r=28166884
s= *(*int32)(unsafe.Add(a,_consts[147]))
*(*int32)(unsafe.Add(a,_consts[147]))=s-1
goto g
}
func Fn23919(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,h,b,i,j,d,k,c,l,e,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B int32
_,_,_=o,u,w
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-16
m.G0=b
if l1<=0{goto b
}
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(i)+8)
d=int32(uint32(j)>>2)&3
if l1&1==0{goto d
}
A=int32(*_u8(a,uint32(d)+uint32(_consts[149])))
Fn23920(m,l0,l1,l2,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:k= *_i32(a,uint32(d<<2)+uint32(_consts[148]))
*_i32(a,uint32(b))=k
c=Fn22877(m,8536932,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=1
*_i32(a,uint32(l0)+20)=e
n= *_i32(a,uint32(l0))
o=Fn22917(m,n,c,-1,e,-1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{goto b
}
q= *(*int32)(unsafe.Add(a,_consts[143]))
if q!=0{goto e
}
f:y= *(*int32)(unsafe.Add(a,_consts[145]))
m.T0[y].(func(*base.Module,int32))(m,c)
a=m.M
z=m.ExcPending
if z==0{goto b
}
a:return
e:r= *(*int32)(unsafe.Add(a,_consts[144]))
s=m.T0[r].(func(*base.Module,int32)int32)(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=28166848
v= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=v-s
w=28166884
x= *(*int32)(unsafe.Add(a,_consts[147]))
*(*int32)(unsafe.Add(a,_consts[147]))=x-1
goto f
}
func Fn24362(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var j,k,l,n,c,f,o,b,p,g,q,r,s,d,t,h int32
var i,u,v,w,x,y,e int32
j=l4
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
c=n-16
m.G0=c
f=0
*_i32(a,uint32(c)+12)=f
o= *(*int32)(unsafe.Add(a,_consts[150]))
b=m.T0[o].(func(*base.Module,int32,int32)int32)(m,1,320)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto d
}
base.MemoryFill(m,b,int32(0),int32(320))
Fn24797(m,b,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_u8(a,uint32(b)+316)=uint8(j)
*_i32(a,uint32(b)+160)= -1
base.MemoryCopy(m,b+16,l6,int32(144))
d=Fn24308(m,c+12,27920672,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h= *_i32(a,uint32(c)+12)
if d!=0{goto e
}
i=h
f: *_i32(a,uint32(l0))=i
if d==0{e=f
goto b
}
u= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[u].(func(*base.Module,int32))(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+12)=0
Fn24796(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=d
b:m.G0=c+16
return e
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:g=0
*_i32(a,uint32(l0))=g
q= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[q].(func(*base.Module,int32))(m,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=27
goto b
e:i=0
goto f
}
func Fn24363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var j,k,l,n,c,f,o,b,p,g,q,r,s,d,t,h int32
var i,u,v,w,x,y,e int32
j=l4
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
c=n-16
m.G0=c
f=0
*_i32(a,uint32(c)+12)=f
o= *(*int32)(unsafe.Add(a,_consts[150]))
b=m.T0[o].(func(*base.Module,int32,int32)int32)(m,1,320)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{goto d
}
base.MemoryFill(m,b,int32(0),int32(320))
Fn24797(m,b,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_u8(a,uint32(b)+316)=uint8(j)
*_i32(a,uint32(b)+160)= -1
base.MemoryCopy(m,b+16,l6,int32(144))
d=Fn24308(m,c+12,27920728,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h= *_i32(a,uint32(c)+12)
if d!=0{goto e
}
i=h
f: *_i32(a,uint32(l0))=i
if d==0{e=f
goto b
}
u= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[u].(func(*base.Module,int32))(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+12)=0
Fn24796(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=d
b:m.G0=c+16
return e
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:g=0
*_i32(a,uint32(l0))=g
q= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[q].(func(*base.Module,int32))(m,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=27
goto b
e:i=0
goto f
}
func Fn24445(m*base.Module,l0 int32){a:=m.M
var j,ac,ad,ae,af,b,ag,ah,k,f,x,y,ai,aj,ak,z int32
var A,B,C,l,D,n,o,E,c,F,al,am,an,ao,p,g int32
var G,H,ap,aq,ar,I,J,K,L,q,N,r,s,O,d,P int32
var Q,as,at,au,h,av,aw,R,t,i,S,T,ax,ay,az,U int32
var V,W,X,u,Y,v,w,Z,e,aa,ab,aA,aB,aC,aD int32
_,_,_=ag,an,av
j=0
ac=m.G0
ad=m.G4
if ac-ad<65536{goto q
}
ae=m.G0
m.G0=ae-32
if l0==0{goto a
}
af= *_i32(a,uint32(l0))
if af!=2115074590{goto a
}
b=l0+12
ag=Fn37806(m,b)
a=m.M
ah= *_i32(a,uint32(l0)+8)
k=0
f= *_i32(a,uint32(b))
x=f&128
y=f&15
if y==k{n=k
o=k
goto b
}
ai=28255056
aj= *(*int32)(unsafe.Add(a,_consts[152]))
if aj!=ai{goto r
}
s:ak= *(*int32)(unsafe.Add(a,_consts[153]))
z= *_i32(a,uint32(b)+4)
if ak!=z&1073741823{goto g
}
if f&3!=1{goto h
}
A= *_i32(a,uint32(b)+20)
if A==0{goto h
}
*_i32(a,uint32(b)+20)=A-1
t:if 1<uint32(ah){goto a
}
al= *_i32(a,uint32(l0)+40)
if al==0{h=j
goto c
}
am= *_i32(a,uint32(l0)+44)
if am==0{h=j
goto c
}
an=Fn37806(m,b)
a=m.M
ao= *_i32(a,uint32(l0)+36)
p=0
g= *_i32(a,uint32(b))
G=g&128
H=g&15
if H==p{r=p
s=p
goto d
}
ap=28255056
aq= *(*int32)(unsafe.Add(a,_consts[152]))
if aq!=ap{goto u
}
v:ar= *(*int32)(unsafe.Add(a,_consts[153]))
I= *_i32(a,uint32(b)+4)
if ar!=I&1073741823{goto i
}
if g&3!=1{goto j
}
J= *_i32(a,uint32(b)+20)
if J==0{goto j
}
*_i32(a,uint32(b)+20)=J-1
w:if ao==0{h=j
goto c
}
Q=1
as= *_i32(a,uint32(l0)+48)
at= *_i32(a,uint32(l0)+40)
m.T0[at].(func(*base.Module,int32,int32,int32,int32))(m,0,Q,2,as)
a=m.M
au=m.ExcPending
if au!=0{goto e
}
h=Q
c:av=Fn37806(m,b)
a=m.M
aw= *_i32(a,uint32(l0)+8)
R=aw-1
*_i32(a,uint32(l0)+8)=R
t=0
i= *_i32(a,uint32(b))
S=i&128
T=i&15
if T==t{v=t
w=t
goto f
}
ax=28255056
ay= *(*int32)(unsafe.Add(a,_consts[152]))
if ay!=ax{goto x
}
y:az= *(*int32)(unsafe.Add(a,_consts[153]))
U= *_i32(a,uint32(b)+4)
if az!=U&1073741823{goto k
}
if i&3!=1{goto l
}
V= *_i32(a,uint32(b)+20)
if V==0{goto l
}
*_i32(a,uint32(b)+20)=V-1
z:if h==0{goto m
}
ab= *_i32(a,uint32(l0)+44)
if ab==0{goto m
}
aA= *_i32(a,uint32(l0)+48)
m.T0[ab].(func(*base.Module,int32,int32,int32))(m,0,1,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto e
}
m:if R!=0{goto a
}
Fn24443(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto e
}
a:aD=m.G0
m.G0=aD+32
return
q:base.Wasm_trap_unreachable()
for{}
g:goto t
b:E=l0+16
A:c= *_i32(a,uint32(E))
if c==c{goto B
}
F=c
C: *_i32(a,uint32(E))=F
if c!=c{goto A
}
if y==0{goto n
}
if x==0{goto n
}
*_i32(a,uint32(o)+80)=0
n:goto g
r:Fn37797(m)
a=m.M
goto s
h:if x!=0{goto D
}
E:B=z<<1&(f<<29)>>31&2147483647
C= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(b)+16)
*_i32(a,uint32(C))=l
D=28255056
if l==28255128{n=B
o=D
goto b
}
*_i32(a,uint32(l-4))=C
n=B
o=D
goto b
D: *(*int32)(unsafe.Add(a,_consts[154]))=l0+28
goto E
B:F=n
goto C
i:goto w
d:O=l0+16
F:d= *_i32(a,uint32(O))
if d==d{goto G
}
P=d
H: *_i32(a,uint32(O))=P
if d!=d{goto F
}
if H==0{goto o
}
if G==0{goto o
}
*_i32(a,uint32(s)+80)=0
o:goto i
u:Fn37797(m)
a=m.M
goto v
j:if G!=0{goto I
}
J:K=I<<1&(g<<29)>>31&2147483647
L= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(b)+16)
*_i32(a,uint32(L))=q
N=28255056
if q==28255128{r=K
s=N
goto d
}
*_i32(a,uint32(q-4))=L
r=K
s=N
goto d
I: *(*int32)(unsafe.Add(a,_consts[154]))=l0+28
goto J
G:P=r
goto H
e:return
k:goto z
f:Z=l0+16
K:e= *_i32(a,uint32(Z))
if e==e{goto L
}
aa=e
M: *_i32(a,uint32(Z))=aa
if e!=e{goto K
}
if T==0{goto p
}
if S==0{goto p
}
*_i32(a,uint32(w)+80)=0
p:goto k
x:Fn37797(m)
a=m.M
goto y
l:if S!=0{goto N
}
O:W=U<<1&(i<<29)>>31&2147483647
X= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(b)+16)
*_i32(a,uint32(X))=u
Y=28255056
if u==28255128{v=W
w=Y
goto f
}
*_i32(a,uint32(u-4))=X
v=W
w=Y
goto f
N: *(*int32)(unsafe.Add(a,_consts[154]))=l0+28
goto O
L:aa=v
goto M
}
func Fn24456(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,g,h,f,i,j,k,l,d,n,o,p,e,q,r int32
var s,t,u,v,w,x,y,z,A,B int32
if l0==0{goto c
}
c= *_i32(a,uint32(l0)+8)
if c==0{goto c
}
b= *_i32(a,uint32(c))
if b==0{goto c
}
g= *_i32(a,uint32(b)+120)
if g!=5{goto d
}
e:Fn24796(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn25153(m,b+4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn25153(m,b+20)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn24654(m,b+48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(c))=0
c:return
d:if l1==0{goto b
}
h=int32(*_u8(a,uint32(l1)+1075))
if h&64==0{goto b
}
f= *_i32(a,uint32(l1)+2064)
if f!=0{goto f
}
g:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+8)
if k<=0{goto b
}
Fn24491(m,l1,l0,9575067,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b: *_i32(a,uint32(b)+120)=5
d=b+4
n= *_i32(a,uint32(d)+4)
if n!=0{goto h
}
i: *_i32(a,uint32(d)+4)=0
e=b+20
q= *_i32(a,uint32(e)+4)
if q!=0{goto j
}
k: *_i32(a,uint32(e)+4)=0
*_i32(a,uint32(l1)+2332)=0
t= *_i32(a,uint32(l1)+268)
u= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[u].(func(*base.Module,int32))(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+268)=0
goto e
f:i= *_i32(a,uint32(f)+4)
if i<=0{goto b
}
goto g
a:return
h:o= *_i32(a,uint32(d))
p=0
*_u8(a,uint32(o))=uint8(p)
goto i
j:r= *_i32(a,uint32(e))
s=0
*_u8(a,uint32(r))=uint8(s)
goto k
}
func Fn24644(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var h,b,i,j,k,l,e,n,o,p,q,c,f,r,d,s int32
var g,t,u,v,w,x int32
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l2)+132)
if i!=0{goto a
}
j= *_i32(a,uint32(l1)+16)
k= *_i32(a,uint32(j)+36)
l= *_i32(a,uint32(k)+4)
e= *_i32(a,uint32(l)+52)
if e!=0{goto d
}
p=Fn25135(m,l1,l3,l4,l5)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=p
e: *_i32(a,uint32(l2)+132)=c
if l5!=0{d=c
goto c
}
if c!=0{d=c
goto c
}
f=Fn24630(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(l2)+132)=f
d=f
c:if d==0{goto a
}
s=int32(*_u8(a,uint32(l1)+1075))
if s&64==0{goto a
}
g= *_i32(a,uint32(l1)+2064)
if g!=0{goto f
}
if l0==0{goto a
}
g:u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u)+8)
if v<=0{goto a
}
w= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(b)+8)=l4
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=w
Fn24491(m,l1,l0,8557347,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
a:m.G0=b+16
return
d:n=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,l3,l4,l5)
a=m.M
o=m.ExcPending
if o==0{c=n
goto e
}
b:return
f:if l0==0{goto a
}
t= *_i32(a,uint32(g)+4)
if 0<t{goto g
}
goto a
goto a
}
func Fn25005(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,d,k,l,f,n,g,o,p,q,r,h,s,t,u,i int32
var c,e,v,w,x,b int32
j=int32(*_u8(a,uint32(l1)+20))
if j&1!=0{b=23
goto a
}
d=0
k=int32(*_u8(a,uint32(l0)+204))
if k&1!=0{b=d
goto a
}
l= *_i32(a,uint32(l1)+16)
if l==0{b=d
goto a
}
f=l1+16
n=int32(*_u8(a,uint32(l0)+1075))
if n&64==0{goto b
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto e
}
q= *(*int32)(unsafe.Add(a,_consts[155]))
if q<=0{goto b
}
f:Fn24496(m,l0,8828780,0)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
b:h=Fn25007(m,l1,l0,f)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
if h==0{b=d
goto a
}
t=int32(*_u8(a,uint32(l1)+20))
u=t|1
*_u8(a,uint32(l1)+20)=uint8(u)
i= *_i32(a,uint32(l1)+16)
if i!=0{goto g
}
d:b=h
a:return b
e:o= *_i32(a,uint32(g)+4)
if o<=0{goto b
}
p= *(*int32)(unsafe.Add(a,_consts[155]))
if 0<p{goto f
}
goto b
c:return 0
g:c=i
h:e= *_i32(a,uint32(c))
Fn25153(m,c+4)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
w= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[w].(func(*base.Module,int32))(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i32(a,uint32(f))=e
if e!=0{c=e
goto h
}
goto d
goto d
}
func Fn25072(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,c,d,k,e,l,n,o,p,f,q,r,s,b int32
var t,g,u,v,w,x int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
c=j-16
m.G0=c
d=27
k= *(*int32)(unsafe.Add(a,_consts[150]))
e=m.T0[k].(func(*base.Module,int32,int32)int32)(m,1,120)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if e==0{b=d
goto c
}
n=Fn25190(m,l1,8746156,e,16417)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{b=d
goto c
}
p= *(*int32)(unsafe.Add(a,_consts[150]))
f=m.T0[p].(func(*base.Module,int32,int32)int32)(m,1,24)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if f!=0{goto e
}
f:b=27
c:if l0==0{goto a
}
t=int32(*_u8(a,uint32(l0)+1075))
if t&64==0{goto a
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto g
}
w= *(*int32)(unsafe.Add(a,_consts[156]))
if w<=0{goto a
}
h: *_i32(a,uint32(c))=b
Fn24499(m,l0,9104173,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
a:m.G0=c+16
return b
d:base.Wasm_trap_unreachable()
for{}
b:return 0
e:r=Fn24522(m,l0,8398560,f,16418)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r==0{b=0
goto c
}
goto f
g:u= *_i32(a,uint32(g)+4)
if u<=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[156]))
if 0<v{goto h
}
goto a
goto a
}
func Fn25205(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,P,e,u,j,k,v,Q,R,S,w,x,y,z,T int32
var l,f,i,A,n,o,B,U,V,W,C,D,E,F,X,p int32
var Y,Z,aa,q,ab,ac,ad,ae,af,ag,ah,ai,aj,G,g,H int32
var h,I,r,s,J,ak,al,am,K,L,N,O,an,t,ao,c int32
b=0
d= *_i32(a,uint32(l0))
if d==b{c=b
goto a
}
P= *_i32(a,uint32(l0)+16)
if P==0{c=b
goto a
}
e= *_i32(a,uint32(l1))
if e!=0{goto i
}
j:f= *_i32(a,uint32(l1)+16)
if f!=0{goto k
}
ao=int32(*_u8(a,uint32(l1)+38))
if ao&1!=0{c=b
goto a
}
l:c=1
a:return c
i:if d==0{goto b
}
if e==0{goto b
}
u=int32(*_u8(a,uint32(d)))
if u!=0{goto m
}
z=e
n:T=int32(*_u8(a,uint32(z)))
l=base.B2i32(T==0)
c:if l==0{c=b
goto a
}
goto j
b:l=base.B2i32(d|e==0)
goto c
m:j=d+1
k=e
v=u
o:Q=int32(*_u8(a,uint32(v)+uint32(_consts[157])))
R=int32(*_u8(a,uint32(k)))
S=int32(*_u8(a,uint32(R)+uint32(_consts[157])))
if Q!=S{goto p
}
w=1
x=k+w
y=int32(*_u8(a,uint32(j)))
if y!=0{j=j+w
k=x
v=y
goto o
}
z=x
goto n
p:l=0
goto c
k:i= *_i32(a,uint32(l0)+16)
if i==0{goto d
}
if f==0{goto d
}
A=int32(*_u8(a,uint32(i)))
if A!=0{goto q
}
F=f
r:X=int32(*_u8(a,uint32(F)))
p=base.B2i32(X==0)
e:if p==0{c=b
goto a
}
Y=int32(*_u8(a,uint32(l1)+38))
Z=int32(*_u8(a,uint32(l0)+38))
if(Y^Z)&1!=0{goto s
}
ai=int32(*_u16(a,uint32(l0)+36))
aj=int32(*_u16(a,uint32(l1)+36))
if ai!=aj{c=b
goto a
}
f:G= *_i32(a,uint32(l0)+20)
if G!=0{goto t
}
g=9844351
u:H= *_i32(a,uint32(l1)+20)
if H!=0{goto v
}
h=9844351
w:if g==0{goto g
}
if h==0{goto g
}
I=int32(*_u8(a,uint32(g)))
if I!=0{goto x
}
O=h
y:an=int32(*_u8(a,uint32(O)))
t=base.B2i32(an==0)
h:if t!=0{goto l
}
c=b
goto a
d:p=base.B2i32(i|f==0)
goto e
q:n=i+1
o=f
B=A
z:U=int32(*_u8(a,uint32(B)+uint32(_consts[157])))
V=int32(*_u8(a,uint32(o)))
W=int32(*_u8(a,uint32(V)+uint32(_consts[157])))
if U!=W{goto A
}
C=1
D=o+C
E=int32(*_u8(a,uint32(n)))
if E!=0{n=n+C
o=D
B=E
goto z
}
F=D
goto r
A:p=0
goto e
s:aa= *_i32(a,uint32(l0))
q=Fn24954(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto B
}
if q==0{c=b
goto a
}
ac=int32(*_u8(a,uint32(l0)+38))
if ac&1!=0{goto C
}
D:af=int32(*_u8(a,uint32(l1)+38))
if af&1==0{goto f
}
ag=int32(*_u16(a,uint32(l1)+36))
ah=int32(*_u16(a,uint32(q)+28))
if ag==ah{goto f
}
c=b
goto a
B:return 0
C:ad=int32(*_u16(a,uint32(l0)+36))
ae=int32(*_u16(a,uint32(q)+28))
if ad!=ae{c=b
goto a
}
goto D
t:g=G
goto u
v:h=H
goto w
g:t=base.B2i32(g|h==0)
goto h
x:r=g+1
s=h
J=I
E:ak=int32(*_u8(a,uint32(J)+uint32(_consts[157])))
al=int32(*_u8(a,uint32(s)))
am=int32(*_u8(a,uint32(al)+uint32(_consts[157])))
if ak!=am{goto F
}
K=1
L=s+K
N=int32(*_u8(a,uint32(r)))
if N!=0{r=r+K
s=L
J=N
goto E
}
O=L
goto y
F:t=0
goto h
}
func Fn25213(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,x,c,j,y,o,p,z,A,d,k,q,r,s,l,f int32
var B,t,e,C,D,E,g,F,G,u,v,w,h,H,i int32
var n,I int64
b=0
x=m.G0
c=x-16
m.G0=c
*_i32(a,uint32(l5))=b
j= *_i32(a,uint32(l4)+4)
if j==b{d=b
goto a
}
y= *_i32(a,uint32(l4)+8)
if y!=0{d=b
goto a
}
o= *_i32(a,uint32(l4)+16)
p= *_i32(a,uint32(l4)+20)
if uint32(o)<uint32(p){d=b
goto a
}
if uint32(p)<uint32(o){d=1
goto a
}
z= *_i32(a,uint32(j)+12)
A= *_i32(a,uint32(j)+4)
d=base.B2i32(uint32(A)<=uint32(z))
a:if d!=0{i=81
goto b
}
n= *_i64(a,uint32(l0)+8)
k= -1
if 0<=n{goto e
}
s=0
f:l=s
g:if uint32(l)<uint32(l3){goto h
}
f=l3
i:if f==0{h=b
goto c
}
B= *_i32(a,uint32(l0)+16)
t=B
e=b
j:C=int32(*_u8(a,uint32(t+(l0+20))))
D=int32(*_u8(a,uint32(l2+e)))
E=C^D
*_u8(a,uint32(c)+11)=uint8(E)
g=Fn24281(m,l4,c+11,1,c+12)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if g!=0{goto k
}
G= *_i32(a,uint32(l0)+16)
u=1
v=(G+u)&3
*_i32(a,uint32(l0)+16)=v
w=e+u
if f!=w{t=v
e=w
goto j
}
h=f
c: *_i32(a,uint32(l5))=h
I= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=I-base.I64_extend_i32_u(h)
Fn25220(m,l0,l1,9052967)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
i=0
b:m.G0=c+16
return i
e:if 4294967295<uint64(n){goto l
}
q=base.I32_wrap_i64(n)
if uint32(q)<uint32(k){goto m
}
r=k
n:s=r
goto f
l:l=k
goto g
m:r=q
goto n
h:f=l
goto i
d:return 0
k:if e==0{i=g
goto b
}
if g==81{h=e
goto c
}
i=g
goto b
}
func Fn25220(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,b,j,c,k,l,n,d,e,o,f,g,p int32
var q,h int64
i=m.G0
b=i-32
m.G0=b
if l1==0{goto a
}
j=int32(*_u8(a,uint32(l1)+1075))
if j&64==0{goto a
}
c= *_i32(a,uint32(l1)+2064)
if c!=0{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[158]))
if n<=0{goto a
}
c:d=int32(*_u8(a,uint32(l0)+24))
e=d&15
if uint32(e)<=10{goto d
}
f=9335120
e:q= *_i64(a,uint32(l0)+8)
h= *_i64(a,uint32(l0))
*_i64(a,uint32(b+24))=h
*_i64(a,uint32(b+16))=h-q
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=l2
if 0<=base.I32_extend8_s(d){goto f
}
g=9844351
g: *_i32(a,uint32(b)+8)=g
Fn24502(m,l1,9160510,b)
a=m.M
p=m.ExcPending
if p!=0{goto h
}
a:m.G0=b+32
return
b:k= *_i32(a,uint32(c)+4)
if k<=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[158]))
if 0<l{goto c
}
goto a
d:o= *_i32(a,uint32(e<<2)+uint32(_consts[159]))
f=o
goto e
f:g=9249492
goto g
h:return
}
func Fn25292(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,k,b,d,h,l,n,c,e,o,p,i,q,r,s,t int32
var u,v,j,w,x,f int32
g=0
k=m.G0
b=k-16
m.G0=b
d= *_i32(a,uint32(l0)+40)
if l2<g{f=g
goto b
}
h= *_i32(a,uint32(d)+8)
l= *_i32(a,uint32(h)+32)
n= *_i32(a,uint32(d)+4)
c= *_i32(a,uint32(h)+36)
e=Fn24312(m,n,c,l1,l2,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
if c==0{goto a
}
p=int32(*_u8(a,uint32(c)+1075))
if p&64==0{goto a
}
i= *_i32(a,uint32(c)+2064)
if i!=0{goto d
}
e:r= *_i32(a,uint32(d))
s= *_i32(a,uint32(r)+8)
if s<=0{goto a
}
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+4)=e
t= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=t
Fn24491(m,c,d,8441313,b)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
a:v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=v& -16
*_i32(a,uint32(l)+12)=e
if e!=0{goto f
}
x= *_i32(a,uint32(b)+12)
f=x
b:m.G0=b+16
return f
c:return 0
d:q= *_i32(a,uint32(i)+4)
if q<=0{goto a
}
goto e
f:j= -1
if e!=81{f=j
goto b
}
w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=w|10
f=j
goto b
}
func Fn25514(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,d,p,q,g,h,i,r,e,j,b,s,f,t,u,k int32
var v,w,x,y,z,A,B,l,C,n,c int32
o=m.G0
d=o-16
m.G0=d
p= *_i32(a,uint32(l0)+1320)
if p!=0{goto c
}
q= *_i32(a,uint32(l0)+1324)
if q!=0{goto c
}
c=0
b:m.G0=d+16
return c
c: *_i32(a,uint32(d)+12)=l3
g= -901
h=0
i=Fn37964(m,h,h,l2,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if i<0{c=g
goto b
}
e=l0+1332
j=i+1
b=Fn25565(m,e,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{c=g
goto b
}
*_i32(a,uint32(d)+12)=l3
f=Fn37964(m,b,j,l2,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if f<0{goto d
}
k= *_i32(a,uint32(l0)+1324)
if k!=0{goto e
}
y= *_i32(a,uint32(l0)+1352)
z= *_i32(a,uint32(l0)+1320)
A=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,f,y)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=A
f:Fn25566(m,e,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l!=0{goto g
}
n=0
h:c=n
goto b
a:return 0
d:Fn25566(m,e,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=0
goto b
e:v= *_i32(a,uint32(l0)+1352)
w=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,b,f,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
l=w
goto f
g:n= -902
goto h
}
func Fn25828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{e:=m.M
var b,l,n,o,g,h,i,j,p,q,r,a,c,f,k,d int32
var s,t int32
b=0
l=m.G0
n=m.G4
if l-n<65536{goto f
}
o=m.G0
m.G0=o-32
if l2<0{goto a
}
if l3<=0{goto a
}
if l4==0{goto a
}
if l2!=0{goto g
}
g=1
h:if g==0{goto a
}
if uint32(l2^2147483647)<uint32(l3){d=b
goto b
}
h=l2+l3
if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(l4)*base.I64_extend_i32_u(h))>>32))!=0{d=b
goto b
}
i=l4*h
if l0==0{goto c
}
j= *(*int32)(unsafe.Add(e,uint32(l0)+756))
if j==0{goto c
}
p=m.T0[j].(func(*base.Module,int32,int32)int32)(m,l0,i)
e=m.M
q=m.ExcPending
if q!=0{goto d
}
a=p
i:if a==0{d=b
goto b
}
if l2==0{f=b
goto e
}
c=l2*l4
if c==0{f=c
goto e
}
base.MemoryCopy(m,a,l1,c)
f=c
e:k=l3*l4
if k!=0{goto j
}
k:d=a
b:t=m.G0
m.G0=t+32
return d
f:base.Wasm_trap_unreachable()
for{}
a:Fn25806(m,l0,9107783)
e=m.M
s=m.ExcPending
if s!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
g:g=l1
goto h
c:r=Fn38022(m,i)
e=m.M
a=r
goto i
d:return 0
j:base.MemoryFill(m,a+f,int32(0),k)
goto k
}
func Fn26037(m*base.Module,l0 int32){a:=m.M
var U,h,V,e,s,W,d,X,t,i,u,Y,v,Z,w,aa int32
var x,y,ab,j,z,k,A,B,ac,b,ad,ae,af,f,C,ag int32
var ah,ai,aj,ak,al,am,D,an,l,E,ao,F,ap,aq,ar,c int32
var as,at,au,g,G,av,aw,ax,ay,az,aA,aB,H,aC,n,I int32
var aD,J,aE,aF,aG,K,o,L,p,N int32
var O,P,Q,q,r,R,S,T int64
U= *_i32(a,uint32(l0)+8)
if U!=0{goto a
}
b:b= *_i32(a,uint32(l0)+464)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+468)
if c!=0{goto e
}
f:K= *_i32(a,uint32(l0))
if K!=0{goto g
}
h:R=0
*_i64(a,uint32(l0)+8)=R
*_i64(a,uint32(l0))=R
o=l0+16
L= *_i32(a,uint32(o))
if L!=0{goto i
}
j:S=0
*_i64(a,uint32(o)+8)=S
*_i64(a,uint32(o))=S
p=l0+476
N= *_i32(a,uint32(p))
if N!=0{goto k
}
l:T=0
*_i64(a,uint32(p)+8)=T
*_i64(a,uint32(p))=T
Fn38023(m,l0)
a=m.M
return
a:h=0
m:V= *_i32(a,uint32(l0))
e=V+h<<7
s= *_i32(a,uint32(e)+8)
if s!=0{goto n
}
o:d= *_i32(a,uint32(e)+12)
X= *_i32(a,uint32(d)+8)
if X!=0{goto p
}
q:x= *_i32(a,uint32(d))
if x!=0{goto r
}
s:O=0
*_i64(a,uint32(d)+8)=O
*_i64(a,uint32(d))=O
Fn38023(m,d)
a=m.M
y=e+16
ab= *_i32(a,uint32(y))
Fn38023(m,ab)
a=m.M
*_i64(a,uint32(y))=0
j=e- -64
z= *_i32(a,uint32(j))
if z!=0{goto t
}
u:P=0
*_i64(a,uint32(j)+8)=P
*_i64(a,uint32(j))=P
k=e+112
A= *_i32(a,uint32(k))
if A!=0{goto v
}
w:Q=0
*_i64(a,uint32(k)+8)=Q
*_i64(a,uint32(k))=Q
B=h+1
ac= *_i32(a,uint32(l0)+8)
if uint32(B)<uint32(ac){h=B
goto m
}
goto b
n:Fn25941(m,s)
a=m.M
W=m.ExcPending
if W==0{goto o
}
return
p:t=0
i=t
u=t
x:Y= *_i32(a,uint32(d))
v=Y+i
Z= *_i32(a,uint32(v))
Fn38023(m,Z)
a=m.M
*_i64(a,uint32(v))=0
w=u+1
aa= *_i32(a,uint32(d)+8)
if uint32(w)<uint32(aa){i=i+12
u=w
goto x
}
goto q
r:Fn38023(m,x)
a=m.M
goto s
t:Fn38023(m,z)
a=m.M
goto u
v:Fn38023(m,A)
a=m.M
goto w
c:ad=m.G0
ae=m.G4
if ad-ae<65536{goto y
}
af=m.G0
m.G0=af-32
f= *_i32(a,uint32(b)+160)
if f!=0{goto z
}
A:ag= *_i32(a,uint32(b)+12)
if ag!=0{goto B
}
C:al= *_i32(a,uint32(b)+60)
if al!=0{goto D
}
E:D=0
*_i32(a,uint32(b)+60)=D
*_i64(a,uint32(b)+52)=0
Fn25955(m,b+68)
a=m.M
Fn25955(m,b+136)
a=m.M
Fn25955(m,b+144)
a=m.M
an= *_i32(a,uint32(b)+156)
if an!=0{goto F
}
G:aq= *_i32(a,uint32(b)+152)
Fn38023(m,aq)
a=m.M
*_i64(a,uint32(b)+152)=0
Fn38023(m,b)
a=m.M
ar=m.G0
m.G0=ar+32
goto d
y:base.Wasm_trap_unreachable()
for{}
z:C= *_i32(a,uint32(f))
if C!=0{goto H
}
I:Fn25955(m,f+144)
a=m.M
Fn38023(m,f)
a=m.M
goto A
H:Fn25935(m,C)
a=m.M
goto I
B:ah= *_i32(a,uint32(b)+48)
if ah!=0{goto J
}
K: *_i32(a,uint32(b)+48)=0
q=0
*_i64(a,uint32(b)+40)=q
*_i64(a,uint32(b)+32)=q
*_i64(a,uint32(b)+24)=q
goto C
J:ai= *_i32(a,uint32(b)+24)
Fn38023(m,ai)
a=m.M
aj= *_i32(a,uint32(b)+28)
Fn38023(m,aj)
a=m.M
ak= *_i32(a,uint32(b)+32)
Fn38023(m,ak)
a=m.M
goto K
D:am= *_i32(a,uint32(b)+52)
Fn38023(m,am)
a=m.M
goto E
F:l=20
E=D
L:ao= *_i32(a,uint32(b)+152)
Fn25955(m,ao+l)
a=m.M
F=E+1
ap= *_i32(a,uint32(b)+156)
if uint32(F)<uint32(ap){l=l+28
E=F
goto L
}
goto G
e:as=m.G0
at=m.G4
if as-at<65536{goto M
}
au=m.G0
m.G0=au-32
g= *_i32(a,uint32(c)+160)
if g!=0{goto N
}
O:av= *_i32(a,uint32(c)+12)
if av!=0{goto P
}
Q:aA= *_i32(a,uint32(c)+60)
if aA!=0{goto R
}
S:H=0
*_i32(a,uint32(c)+60)=H
*_i64(a,uint32(c)+52)=0
Fn25955(m,c+68)
a=m.M
Fn25955(m,c+136)
a=m.M
Fn25955(m,c+144)
a=m.M
aC= *_i32(a,uint32(c)+156)
if aC!=0{goto T
}
U:aF= *_i32(a,uint32(c)+152)
Fn38023(m,aF)
a=m.M
*_i64(a,uint32(c)+152)=0
Fn38023(m,c)
a=m.M
aG=m.G0
m.G0=aG+32
goto f
M:base.Wasm_trap_unreachable()
for{}
N:G= *_i32(a,uint32(g))
if G!=0{goto V
}
W:Fn25955(m,g+144)
a=m.M
Fn38023(m,g)
a=m.M
goto O
V:Fn25935(m,G)
a=m.M
goto W
P:aw= *_i32(a,uint32(c)+48)
if aw!=0{goto X
}
Y: *_i32(a,uint32(c)+48)=0
r=0
*_i64(a,uint32(c)+40)=r
*_i64(a,uint32(c)+32)=r
*_i64(a,uint32(c)+24)=r
goto Q
X:ax= *_i32(a,uint32(c)+24)
Fn38023(m,ax)
a=m.M
ay= *_i32(a,uint32(c)+28)
Fn38023(m,ay)
a=m.M
az= *_i32(a,uint32(c)+32)
Fn38023(m,az)
a=m.M
goto Y
R:aB= *_i32(a,uint32(c)+52)
Fn38023(m,aB)
a=m.M
goto S
T:n=20
I=H
Z:aD= *_i32(a,uint32(c)+152)
Fn25955(m,aD+n)
a=m.M
J=I+1
aE= *_i32(a,uint32(c)+156)
if uint32(J)<uint32(aE){n=n+28
I=J
goto Z
}
goto U
g:Fn38023(m,K)
a=m.M
goto h
i:Fn38023(m,L)
a=m.M
goto j
k:Fn38023(m,N)
a=m.M
goto l
}
func Fn26041(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,s,t,h,K,j,e,L,b,N,u,O,v,d,P,Q int32
var k,w,R,x,S,l,y,T,U,g,V,z,A,n,W,B int32
var X,Y,Z,f,aa,C,c,o,D,p,E,q,F,ab,ac,ad int32
var G,H,r int32
var I,i int64
J=m.G0
s=J-16
m.G0=s
if base.B2i32(l1==1)|base.B2i32(l1&-2==6)!=0{h=24779825
goto b
}
if l1==2{h=24779820
goto b
}
if 3<uint32(l1){goto e
}
t=24779856
f:h=t
b:K=Fn37997(m,h)
a=m.M
j=0
g:e= *_i32(a,uint32(l0)+348)
L= *_i32(a,uint32(e)+504)
b=Fn26029(m,e)
a=m.M
if b!=0{goto h
}
i:f=0
j:if f==0{goto k
}
aa= *_i32(a,uint32(l0))
C=f+8
*_i32(a,uint32(C))=0
if 1<uint32(aa){q=15
goto l
}
c=Fn25953(m,48)
a=m.M
if c!=0{goto m
}
p=0
n: *_i32(a,uint32(C))=p
if p!=0{goto o
}
E=26
p:q=E
l:if q!=0{r=q
goto c
}
*_i32(a,uint32(f)+40)=l1
F= *_i32(a,uint32(f)+8)
*_i32(a,uint32(F)+8)=l0+92
ab= *_i32(a,uint32(l0)+352)
*_i32(a,uint32(F))=ab
ac= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(f)+104)=ac
ad=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(l2))=uint16(ad)
G=1
H=j+G
if H!=G{j=H
goto g
}
r=0
c:m.G0=s+16
return r
e:t=24779840
goto f
h:N=int32(*_u16(a,uint32(e)+472))
u=N+1
*_u16(a,uint32(b))=uint16(u)
*_u16(a,uint32(e)+472)=uint16(u)
O= *_i32(a,uint32(L))
*_i32(a,uint32(b)+52)=K+1
*_i32(a,uint32(b)+48)=h
*_i32(a,uint32(b)+2)=O
v=0
d=Fn25953(m,16)
a=m.M
if d!=0{goto q
}
r:l=0
s: *_i32(a,uint32(b)+12)=l
if l==0{goto a
}
*_i32(a,uint32(b)+36)=j
y=4
T=Fn26028(m,b- -64,y,y)
a=m.M
if T==0{goto d
}
U=Fn26028(m,b+112,8,4)
a=m.M
if U==0{goto d
}
f=b
goto j
q:I=0
*_i64(a,uint32(d)+8)=I
*_i64(a,uint32(d))=I
P=Fn26028(m,d,12,1)
a=m.M
if P!=0{l=d
goto s
}
Q= *_i32(a,uint32(d)+8)
if Q!=0{goto t
}
u:Fn26031(m,d)
a=m.M
Fn38023(m,d)
a=m.M
goto r
t:k=v
w=v
v:R= *_i32(a,uint32(d))
Fn25955(m,R+k)
a=m.M
x=w+1
S= *_i32(a,uint32(d)+8)
if uint32(x)<uint32(S){k=k+12
w=x
goto v
}
goto u
a:Fn26031(m,b- -64)
a=m.M
Y=int32(*_u16(a,uint32(e)+472))
Z=Y-1
*_u16(a,uint32(e)+472)=uint16(Z)
Fn26030(m,e)
a=m.M
goto i
d:g= *_i32(a,uint32(b)+12)
if g==0{goto a
}
V= *_i32(a,uint32(g)+8)
if V!=0{goto w
}
x:Fn26031(m,g)
a=m.M
Fn38023(m,g)
a=m.M
goto a
w:z=0
A=z
n=z
y:W= *_i32(a,uint32(g))
Fn25955(m,W+n)
a=m.M
B=A+1
X= *_i32(a,uint32(g)+8)
if uint32(B)<uint32(X){A=B
n=n+12
goto y
}
goto x
k:r=26
goto c
m:i=0
*_i64(a,uint32(c)+24)=i
*_i64(a,uint32(c)+16)=i
*_i64(a,uint32(c)+8)=i
*_i64(a,uint32(c))=i
*_i32(a,uint32(c)+44)=16704
*_i32(a,uint32(c)+40)=16705
*_i32(a,uint32(c)+36)=16706
*_i32(a,uint32(c)+32)=16707
o=Fn25953(m,984)
a=m.M
*_i32(a,uint32(c)+4)=o
if o==0{goto z
}
base.MemoryFill(m,o,int32(0),int32(984))
D=c
A:p=D
goto n
z:Fn38023(m,c)
a=m.M
D=0
goto A
o:E=0
goto p
}
func Fn26046(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var as,n,at,o,au,b,G,H,p,I,y,q,z,av,J,A int32
var K,aw,ax,L,N,ay,az,h,aA,f,O,P,B,r,C,aB int32
var Q,D,R,aC,aD,S,T,aE,aF,g,U,aG,V,aH,aI,aJ int32
var s,t,W,aK,i,X,aL,aM,aN,aO,aP,aQ,Y,Z,j,aa int32
var ab,aR,aS,ac,aT,ad,E,ae,k,u,c,aU,v,af,ag,aV int32
var ah,aW,ai,aX,aj,aY,ak,al,am,aZ,an,ao,d,a0,w,a1 int32
var ap,a2,aq,a3,ar,a4,F,a5,x,l,e int32
as=m.G0
n=as-16
m.G0=n
if l3!=0{goto l
}
at= *_i32(a,uint32(l1)+72)
if at!=0{b=l0
goto g
}
c=l0
h:aU=m.G0
v=aU-16
m.G0=v
if l3!=0{goto m
}
n:af=Fn26019(m,c,8651376,v+12)
a=m.M
if af!=0{d=af
goto a
}
ag=Fn26017(m,c,8426646,4)
a=m.M
if ag!=0{d=ag
goto a
}
aV=int32(*_u16(a,uint32(l1)+76))
ah=Fn26022(m,c,aV)
a=m.M
if ah!=0{d=ah
goto a
}
aW=int32(*_u16(a,uint32(l1)+78))
ai=Fn26022(m,c,aW)
a=m.M
if ai!=0{d=ai
goto a
}
aX=int32(*_u16(a,uint32(l1)+80))
aj=Fn26022(m,c,aX)
a=m.M
if aj!=0{d=aj
goto a
}
aY= *_i32(a,uint32(l1)+16)
ak=1
al=Fn26026(m,c,base.B2i32(aY==ak),ak)
a=m.M
if al!=0{d=al
goto a
}
am=Fn26026(m,c,0,7)
a=m.M
if am!=0{d=am
goto a
}
aZ= *_i32(a,uint32(v)+12)
an=Fn26020(m,c,aZ)
a=m.M
if an!=0{d=an
goto a
}
if l3!=0{goto o
}
p:d=0
a:m.G0=v+16
if d!=0{e=d
goto b
}
a0=m.G0
w=a0-16
m.G0=w
a1=int32(*_u8(a,uint32(l1)+88))
if a1&1!=0{goto q
}
r:l=0
c:m.G0=w+16
e=l
b:m.G0=n+16
return e
g:G=0
H=Fn26018(m,b,8651376,G,-1,G,n+12)
a=m.M
if H!=0{e=H
goto b
}
p=4
I=26
y= *_i32(a,uint32(b)+4)
if uint32(y^-1)<uint32(p){h=I
goto f
}
q=p+y
z= *_i32(a,uint32(b))
av= *_i32(a,uint32(z)+4)
if uint32(av)<uint32(q){goto s
}
L=y
N=z
t:ay= *_i32(a,uint32(N))
base.MemoryCopy(m,ay+L,int32(8864655),p)
az= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=az+p
h=0
f:if h!=0{e=h
goto b
}
aA= *_i32(a,uint32(l1)+68)
f= *_i32(a,uint32(l1)+72)
O=0
if f==O{g=O
goto d
}
P=26
B= *_i32(a,uint32(b)+4)
if uint32(B^-1)<uint32(f){g=P
goto d
}
r=f+B
C= *_i32(a,uint32(b))
aB= *_i32(a,uint32(C)+4)
if uint32(aB)<uint32(r){goto u
}
S=B
T=C
v:if f!=0{goto w
}
x:aF= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aF+f
g=0
d:if g!=0{e=g
goto b
}
U= *_i32(a,uint32(n)+12)
aG= *_i32(a,uint32(b)+4)
V=aG-U
if 8<=uint32(V){goto y
}
s=29
z:if l3==0{u=s
goto i
}
if s!=0{u=s
goto i
}
t= *_i32(a,uint32(l3+16)+4)
W= *_i32(a,uint32(l3)+8)
if W!=0{goto A
}
B:j=Fn26029(m,l3)
a=m.M
if j==0{goto C
}
aa=int32(*_u8(a,uint32(l3)+36))
if 126<uint32(aa){goto D
}
*_i32(a,uint32(j)+8)=t
ab=aa+1
*_u8(a,uint32(j))=uint8(ab)
*_u8(a,uint32(l3)+36)=uint8(ab)
aR= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(j)+4)=aR
aS= *_i32(a,uint32(l3)+28)
ac=Fn26017(m,l0,aS,t)
a=m.M
if ac!=0{ae=ac
goto E
}
aT=int32(*_u8(a,uint32(j)))
ad=aT
F:E=Fn26029(m,l2)
a=m.M
if E==0{goto G
}
*_i32(a,uint32(E)+4)=0
*_u8(a,uint32(E))=uint8(ad)
ae=0
E:k=ae
e:u=k
i:if u!=0{e=u
goto b
}
c=b
goto h
H:o=l3+16
au= *_i32(a,uint32(l1)+72)
if au==0{c=o
goto h
}
*_i64(a,uint32(o)+4)=0
*_i32(a,uint32(o))=l3+28
b=o
goto g
l:if l2!=0{goto H
}
e=29
goto b
s:J=q&1048575
if J!=0{goto I
}
A=0
J:if uint32(A^-1)<uint32(q){h=I
goto f
}
K=Fn25954(m,z,A+q)
a=m.M
if K!=0{h=K
goto f
}
aw= *_i32(a,uint32(b))
ax= *_i32(a,uint32(b)+4)
L=ax
N=aw
goto t
I:A=1048576-J
goto J
u:Q=r&1048575
if Q!=0{goto K
}
D=0
L:if uint32(D^-1)<uint32(r){g=P
goto d
}
R=Fn25954(m,C,D+r)
a=m.M
if R!=0{g=R
goto d
}
aC= *_i32(a,uint32(b))
aD= *_i32(a,uint32(b)+4)
S=aD
T=aC
goto v
K:D=1048576-Q
goto L
w:aE= *_i32(a,uint32(T))
base.MemoryCopy(m,aE+S,aA,f)
goto x
y:aH=Fn2322(m,V)
a=m.M
aI= *_i32(a,uint32(b))
aJ= *_i32(a,uint32(aI))
*_i32(a,uint32(aJ+U))=aH
s=0
goto z
A:aK= *_i32(a,uint32(l3))
i=aK
X=W
M:aL= *_i32(a,uint32(i+8))
if aL!=t{goto j
}
aM= *_i32(a,uint32(l0))
aN= *_i32(a,uint32(aM))
aO= *_i32(a,uint32(i+4))
aP= *_i32(a,uint32(l3)+28)
aQ=Fn37983(m,aN+aO,aP,t)
a=m.M
if aQ!=0{goto j
}
Y=int32(*_u8(a,uint32(i)))
if Y!=0{ad=Y
goto F
}
k=29
goto e
j:Z=X-1
if Z!=0{i=i+12
X=Z
goto M
}
goto B
C:k=26
goto e
D:k=24
goto e
G:k=26
goto e
m:Fn26014(m,l3+16,l3+28)
a=m.M
goto n
o:ao=Fn26049(m,l3,l0,l2,0)
a=m.M
if ao!=0{d=ao
goto a
}
goto p
q:if l3!=0{goto N
}
O:ap=Fn26019(m,c,8689029,w+12)
a=m.M
if ap!=0{l=ap
goto c
}
a2= *_i32(a,uint32(l1)+92)
aq=Fn26023(m,c,a2)
a=m.M
if aq!=0{l=aq
goto c
}
a3= *_i32(a,uint32(l1)+96)
ar=Fn26023(m,c,a3)
a=m.M
if ar!=0{l=ar
goto c
}
a4= *_i32(a,uint32(w)+12)
F=Fn26020(m,c,a4)
a=m.M
if l3==0{x=F
goto k
}
if F!=0{x=F
goto k
}
a5=Fn26049(m,l3,l0,l2,0)
a=m.M
x=a5
k:if x!=0{l=x
goto c
}
goto r
N:Fn26014(m,l3+16,l3+28)
a=m.M
goto O
}
func Fn26134(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,n,c,o,p,v,q,r,d,e,f,w,x,s,t int32
var g,u,h,i,j,k,y,z int32
if l2!=0{l=24
}else{l=8
}
b= *_i32(a,uint32(l0+l))
if l2!=0{n=16
}else{n=0
}
c= *_i32(a,uint32(l0+n))
o= *_i32(a,uint32(l1)+40)
p= *_i32(a,uint32(l0)+40)
v=int32(*_u8(a,uint32(l0)+140))
if v&8==0{q=0
if q<b{r=b
}else{r=q
}
d=r
e=o
f=p
for{if d==0{break
}
if c!=0{base.MemoryCopy(m,e,f,c)
}else{}
w= *_i32(a,uint32(l1)+32)
x= *_i32(a,uint32(l0)+32)
d=d-1
e=e+w
f=f+x
continue
break
}
}else{s=0
if s<b{t=b
}else{t=s
}
g=1
u=c<<(uint(g)%32)
h=t
i=o<<(uint(g)%32)
j=p<<(uint(g)%32)
for{if h==0{break
}
if u!=0{base.MemoryCopy(m,i,j,u)
}else{}
k=1
y= *_i32(a,uint32(l1)+32)
z= *_i32(a,uint32(l0)+32)
h=h-k
i=i+y<<(uint(k)%32)
j=j+z<<(uint(k)%32)
continue
break
}
}
return
}
func Fn26135(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,n,c,o,p,v,q,r,d,e,f,w,x,s,t int32
var g,u,h,i,j,k,y,z int32
if l2!=0{l=28
}else{l=12
}
b= *_i32(a,uint32(l0+l))
if l2!=0{n=20
}else{n=4
}
c= *_i32(a,uint32(l0+n))
o= *_i32(a,uint32(l1)+44)
p= *_i32(a,uint32(l0)+44)
v=int32(*_u8(a,uint32(l0)+140))
if v&8==0{q=0
if q<b{r=b
}else{r=q
}
d=r
e=o
f=p
for{if d==0{break
}
if c!=0{base.MemoryCopy(m,e,f,c)
}else{}
w= *_i32(a,uint32(l1)+36)
x= *_i32(a,uint32(l0)+36)
d=d-1
e=e+w
f=f+x
continue
break
}
}else{s=0
if s<b{t=b
}else{t=s
}
g=1
u=c<<(uint(g)%32)
h=t
i=o<<(uint(g)%32)
j=p<<(uint(g)%32)
for{if h==0{break
}
if u!=0{base.MemoryCopy(m,i,j,u)
}else{}
k=1
y= *_i32(a,uint32(l1)+36)
z= *_i32(a,uint32(l0)+36)
h=h-k
i=i+y<<(uint(k)%32)
j=j+z<<(uint(k)%32)
continue
break
}
}
return
}
func Fn26136(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,n,c,o,p,v,q,r,d,e,f,w,x,s,t int32
var g,u,h,i,j,k,y,z int32
if l2!=0{l=28
}else{l=12
}
b= *_i32(a,uint32(l0+l))
if l2!=0{n=20
}else{n=4
}
c= *_i32(a,uint32(l0+n))
o= *_i32(a,uint32(l1)+48)
p= *_i32(a,uint32(l0)+48)
v=int32(*_u8(a,uint32(l0)+140))
if v&8==0{q=0
if q<b{r=b
}else{r=q
}
d=r
e=o
f=p
for{if d==0{break
}
if c!=0{base.MemoryCopy(m,e,f,c)
}else{}
w= *_i32(a,uint32(l1)+36)
x= *_i32(a,uint32(l0)+36)
d=d-1
e=e+w
f=f+x
continue
break
}
}else{s=0
if s<b{t=b
}else{t=s
}
g=1
u=c<<(uint(g)%32)
h=t
i=o<<(uint(g)%32)
j=p<<(uint(g)%32)
for{if h==0{break
}
if u!=0{base.MemoryCopy(m,i,j,u)
}else{}
k=1
y= *_i32(a,uint32(l1)+36)
z= *_i32(a,uint32(l0)+36)
h=h-k
i=i+y<<(uint(k)%32)
j=j+z<<(uint(k)%32)
continue
break
}
}
return
}
func Fn26200(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var n,o,z,A,c,p,q,r,s,B,t,C,D,E,F,g int32
var u,G,d,v,h,i,j,w,b,k,l,H,e,I,f,J int32
var x,y,K int32
n=0
if l6!=0{o=n
}else{o=4
}
z= *_i32(a,uint32(l7+o))
A= *_i32(a,uint32(l7)+8)
c=A<<(uint(l5)%32)
p=1
q=2
r= *_i32(a,uint32(l0+l2<<(uint(q)%32)+40))
if l5!=0{s=r<<(uint(p)%32)
}else{s=r
}
B=base.B2i32(0<l2)
t=l0+B<<2
C= *_i32(a,uint32(t)+32)
D= *_i32(a,uint32(t)+16)
if 0<l2{E= *_i32(a,uint32(l1)+uint32(_consts[160]))
F= *_i32(a,uint32(E)+96)
g=base.B2i32(F!=0)
}else{g=n
}
u= *_i32(a,uint32(l1)+64)
G= *_i32(a,uint32(l1)+48)
if G==u{d=D
}else{d=(u+g)>>(uint(g)%32)
}
v=d<<(uint(l5)%32)
h=l4*c<<(uint(p)%32)+int32(int64(z)+int64(int32(4)<<(uint(l5)%32)))
i=h
j=q
for{if j!=0{if v!=0{base.MemoryCopy(m,i,C<<(uint(l5)%32)*l3+s,v)
}else{}
i=int32(int64(i)+int64(c))
j=j-1
continue
}
break
break
}
w=d<<1
b=h
k=h+w
l=0
for{if base.B2i32(l==2)==0{if l5!=0{H=int32(*_u16(a,uint32(b)))
e= -8
for{if e!=0{*_u16(a,uint32(b+e))=uint16(H)
e=e+2
continue
}
break
break
}
I=int32(*_u16(a,uint32(b+w-2)))
f=0
for{if f==8{break
}
*_u16(a,uint32(f+k))=uint16(I)
f=f+2
continue
break
}
}else{J=int32(*_u8(a,uint32(b)))
x=16843009
*_i32(a,uint32(b-4))=J*x
y=b+d
K=int32(*_u8(a,uint32(y-1)))
*_i32(a,uint32(y))=K*x
}
b=int32(int64(b)+int64(c))
k=int32(int64(c)+int64(k))
l=l+1
continue
}
break
break
}
return
}
func Fn26772(m*base.Module,l0 int32,l1 int32,l2 int32){i:=m.M
var s,a,j,k,l,n,o,b,e,c,d,f,t,p,g,q int32
var r,u,h,v int32
s=m.G0
a=s-272
m.G0=a
if l2==0{}else{j=l1<<1
if j!=0{base.MemoryCopy(m,a,l0,j)
}else{}
k=1
if l1<=k{l=k
}else{l=l1
}
n=1
o=l1-n
b=n
e= -1
for{if b==l{break
}
c= -20
d=e
f=0
for{if c!=0{t= *(*int32)(unsafe.Add(i,uint32(c+(l2*20+24792848))))
p=0
if p<d{g=d
}else{g=p
}
if g<o{q=g
}else{q=o
}
r=1
u=int32(*(*uint16)(unsafe.Add(i,uint32(a+q<<(uint(r)%32)))))
c=c+4
d=d+r
f=f+t*u
continue
}
break
break
}
h=1
v=int32(uint32(f+8)>>4)
*(*uint16)(unsafe.Add(i,uint32(l0+b<<(uint(h)%32))))=uint16(v)
b=b+h
e=e+h
continue
break
}
}
m.G0=a+272
return
}
func Fn27075(m*base.Module,l0 int32){a:=m.M
var l,n,o,b,d,h,p,q,r,i,e,f,s,t,g,j int32
var u,k int32
var c int64
l= *_i32(a,uint32(l0)+uint32(_consts[161]))
n= *_i32(a,uint32(l)+12)
Fn27077(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
b=n
d=0
c:h= *_i32(a,uint32(l0)+uint32(_consts[161]))
p=int32(*_u8(a,uint32(h)+16))
if uint32(d)<uint32(p){goto d
}
i=h+20
e=0
f=4
e:s= *_i32(a,uint32(i))
if e<s{goto f
}
return
b:return
d:q= *_i32(a,uint32(b))
if 0<q{goto g
}
h:c=0
*_i64(a,uint32(b+28))=c
*_i64(a,uint32(b+20))=c
*_i64(a,uint32(b+12))=c
*_i64(a,uint32(b+4))=c
i:b=b+22668
d=d+1
goto c
g:r= *_i32(a,uint32(l0)+216)
if b!=r{goto i
}
goto h
f:t= *_i32(a,uint32(i)+4)
g=t+f
j= *_i32(a,uint32(g-4))
if j==0{goto a
}
u= *_i32(a,uint32(g+4))
if u!=0{goto a
}
k= *_i32(a,uint32(g))
if k==0{goto a
}
base.MemoryFill(m,j,int32(0),k)
a:e=e+1
f=f+12
goto e
}
func Fn27106(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var o,p,d,i,j,b,c,e,f,g,h,k,l,n int32
o= *_i32(a,uint32(l0)+uint32(_consts[162]))
p= *_i32(a,uint32(l0)+uint32(_consts[163]))
d= *_i32(a,uint32(p)+36)
i=1
j=241664
b=l2+(o>>(uint(d)%32)+i)*(l4>>(uint(d)%32))*j+l5>>(uint(d)%32)*j
c=0
e=11164
f=b
g=b+196608
h=11184
for{if c==l3<<(uint(i)%32){break
}
*_i32(a,uint32(l1+h))=g
*_i32(a,uint32(l1+e))=f
k=c+l1
l=0
*_u16(a,uint32(k)+uint32(_consts[164]))=uint16(l)
*_u16(a,uint32(k)+uint32(_consts[165]))=uint16(l)
n=4
c=c+2
e=e+n
f=f+65536
g=g+4096
h=h+n
continue
break
}
*_i32(a,uint32(l1)+uint32(_consts[166]))=0
*_i32(a,uint32(l1)+1464)=b+225280
*_i32(a,uint32(l1)+128)=b+208896
return
}
func Fn27198(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var O,P,u,v,Q,R,b,g,l,S,T,U,V,W,X,Y int32
var Z,h,aa,ab,i,n,w,x,y,z,A,B,C,D,ac,e int32
var E,F,j,G,ad,ae,o,p,q,af,ag,H,I,ah,ai,f int32
var J,K,k,L,aj,ak,r,s,t,al,N,am,an,d,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,c,aE int32
var aF,aG,aH,aI,aJ int32
var aK int64
O= *_i32(a,uint32(l0)+uint32(_consts[160]))
P=int32(*_u8(a,uint32(O)+77))
if 7<uint32(l1){goto c
}
u= *_i32(a,uint32(l0+l1<<2)+396)
if u==0{goto c
}
b=u+1228
g:if l2==0{goto h
}
d=0
ao= *_i32(a,uint32(b)+8)
ap= *_i32(a,uint32(l3)+8)
if ao!=ap{c=d
goto a
}
aq= *_i32(a,uint32(b))
ar= *_i32(a,uint32(l3))
if aq!=ar{c=d
goto a
}
as= *_i32(a,uint32(b)+12)
at= *_i32(a,uint32(l3)+12)
if as!=at{c=d
goto a
}
au= *_i32(a,uint32(b)+4)
av= *_i32(a,uint32(l3)+4)
if au!=av{c=d
goto a
}
aw= *_i32(a,uint32(b)+32)
ax= *_i32(a,uint32(l3)+32)
if aw!=ax{c=d
goto a
}
ay= *_i32(a,uint32(b)+36)
az= *_i32(a,uint32(l3)+36)
if ay!=az{c=d
goto a
}
aA= *_i32(a,uint32(b)+84)
aB= *_i32(a,uint32(l3)+84)
if aA!=aB{c=d
goto a
}
aC= *_i32(a,uint32(l3)+140)
aD= *_i32(a,uint32(b)+140)
c=int32(uint32(aC^aD^-1)>>3)&1
a:if c==0{goto i
}
d:aG= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+56)=aG
aK= *_i64(a,uint32(b)+44)
*_i64(a,uint32(b)+60)=aK
aH= *_i32(a,uint32(l3)+40)
*_i32(a,uint32(b)+40)=aH
aI= *_i32(a,uint32(l3)+44)
*_i32(a,uint32(b)+44)=aI
aJ= *_i32(a,uint32(l3)+48)
*_i32(a,uint32(b)+52)=1
*_i32(a,uint32(b)+48)=aJ
j:return
c:v=0
Q= *_i32(a,uint32(l0)+44)
Fn26098(m,Q,1,8932990,v)
a=m.M
R=m.ExcPending
if R==0{b=v
goto g
}
e:return
h:if P!=0{goto k
}
g=3
l:l=0
S= *_i32(a,uint32(b)+8)
T= *_i32(a,uint32(l3)+8)
if S!=T{h=l
goto b
}
U= *_i32(a,uint32(b))
V= *_i32(a,uint32(l3))
if U!=V{h=l
goto b
}
W= *_i32(a,uint32(b)+12)
X= *_i32(a,uint32(l3)+12)
if W!=X{h=l
goto b
}
Y= *_i32(a,uint32(b)+4)
Z= *_i32(a,uint32(l3)+4)
h=base.B2i32(Y==Z)
b:if h==0{goto m
}
n:i=0
if i<g{goto o
}
n=i
p:w=32
x=b+w
y=l3+w
z=8
A=l3+z
B=40
C=b+B
D=l3+B
ac=int32(*_u8(a,uint32(l3)+140))
if ac&z!=0{goto q
}
f=i
r:if f==n{goto f
}
J=0
K=2
k=base.B2i32(f!=J)<<(uint(K)%32)
L=f<<(uint(K)%32)
aj= *_i32(a,uint32(C+L))
ak= *_i32(a,uint32(L+D))
r=aj
s=ak
t=J
s:al= *_i32(a,uint32(k+A))
if al<=t{goto t
}
N= *_i32(a,uint32(l3+k))
if N!=0{goto u
}
v:am= *_i32(a,uint32(x+k))
an= *_i32(a,uint32(k+y))
r=r+am
s=s+an
t=t+1
goto s
k:g=1
goto l
m:aa= *_i32(a,uint32(l0)+44)
Fn26098(m,aa,1,8565110,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto e
}
goto n
o:n=g
goto p
f:Fn26132(m,b,g)
a=m.M
goto j
q:e=i
w:if e==n{goto f
}
E=0
F=2
j=base.B2i32(e!=E)<<(uint(F)%32)
G=e<<(uint(F)%32)
ad= *_i32(a,uint32(C+G))
ae= *_i32(a,uint32(G+D))
o=ad
p=ae
q=E
x:af= *_i32(a,uint32(j+A))
if af<=q{goto y
}
ag= *_i32(a,uint32(l3+j))
H=ag<<1
if H!=0{goto z
}
A:ah= *_i32(a,uint32(x+j))
ai= *_i32(a,uint32(j+y))
o=o+ah
p=p+ai
q=q+1
goto x
y:e=e+1
goto w
z:I=1
base.MemoryCopy(m,o<<(uint(I)%32),p<<(uint(I)%32),H)
goto A
t:f=f+1
goto r
u:base.MemoryCopy(m,r,s,N)
goto v
i:aE= *_i32(a,uint32(l0)+44)
Fn26098(m,aE,1,8565110,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto e
}
goto d
goto d
}
func Fn27379(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,f,d,g,b,h,i,j,k,p,l,q,c,n,e int32
o= *_i32(a,uint32(l0)+2824)
f= *_i32(a,uint32(o)+228)
d= *_i32(a,uint32(f))
*_i32(a,uint32(d)+uint32(_consts[167]))=1
g= *_i32(a,uint32(l1))
b=0
b:if b==28{goto c
}
h=8
i=b+g
j= *_i32(a,uint32(i))
if 1<uint32(j){e=h
goto a
}
k=i+28
p= *_i32(a,uint32(k))
if 7<uint32(p){e=h
goto a
}
l=b+d
*_i32(a,uint32(l)+uint32(_consts[168]))=j
q= *_i32(a,uint32(k))
*_i32(a,uint32(l)+uint32(_consts[169]))=q
b=b+4
goto b
a:return e
c:c=0
d:if c==32{goto e
}
n= *_i32(a,uint32(c+(g+56)))
if uint32(n)<=1{goto f
}
return 8
e: *_i64(a,uint32(f)+uint32(_consts[170]))=1
e=0
goto a
f: *_i32(a,uint32(c+(d+80292)))=n
c=c+4
goto d
}
func Fn27430(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,o,i,p,j,g,s,t,u,v,k,w,x,y,z,A int32
var B,C,D,q,aK,f,e,b,l,c,n,d,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,h,aL,ae,af,ag,ah,ai,aj,ak,al,am int32
var an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,aM,az,aA,aB int32
var aC,aD,aE,aN,aF,aG,aO,aH,aI,aP,aQ,aR,aS,aJ,aT int32
r=0
o=l2
i=r
p=r
for{if i==16{break
}
D=8
q=1
aK=m.G0
f=aK-384
m.G0=f
e=l1<<(uint(q)%32)
b=f+256
l=0
for{if l==16{break
}
ae=l0+i&D*l1<<(uint(q)%32)+p&D<<(uint(q)%32)+l
af=ae+e
ag=af+e
ah=ag+e
ai=ah+e
aj=ai+e
ak=aj+e
al=int32(*_u16(a,uint32(ak)))
am=int32(*_u16(a,uint32(e+ak)))
an=al-am
ao=int32(*_u16(a,uint32(ai)))
ap=int32(*_u16(a,uint32(aj)))
aq=ao-ap
ar=an+aq
as=int32(*_u16(a,uint32(ag)))
at=int32(*_u16(a,uint32(ah)))
au=as-at
av=int32(*_u16(a,uint32(ae)))
aw=int32(*_u16(a,uint32(af)))
ax=av-aw
ay=au+ax
aM=ar+ay
*_u16(a,uint32(b+14))=uint16(aM)
az=am+al
aA=ao+ap
aB=az+aA
aC=as+at
aD=av+aw
aE=aC+aD
aN=aB+aE
*_u16(a,uint32(b))=uint16(aN)
aF=aq-an
aG=ax-au
aO=aF+aG
*_u16(a,uint32(b+8))=uint16(aO)
aH=aA-az
aI=aD-aC
aP=aH+aI
*_u16(a,uint32(b+6))=uint16(aP)
aQ=ay-ar
*_u16(a,uint32(b+12))=uint16(aQ)
aR=aE-aB
*_u16(a,uint32(b+4))=uint16(aR)
aS=aG-aF
*_u16(a,uint32(b+10))=uint16(aS)
aJ=2
aT=aI-aH
*_u16(a,uint32(b+aJ))=uint16(aT)
b=b+16
l=l+aJ
continue
break
}
c=f+256
n= -256
for{if n!=0{d=n+f
E=int32(*_i16(a,uint32(c+96)))
F=int32(*_i16(a,uint32(c+112)))
G=E-F
H=int32(*_i16(a,uint32(c- -64)))
I=int32(*_i16(a,uint32(c+80)))
J=H-I
K=G+J
L=32
N=int32(*_i16(a,uint32(c+L)))
O=int32(*_i16(a,uint32(c+48)))
P=N-O
Q=int32(*_i16(a,uint32(c)))
R=int32(*_i16(a,uint32(c+16)))
S=Q-R
T=P+S
*_i32(a,uint32(d+284))=K+T
U=E+F
V=I+H
W=U+V
X=N+O
Y=Q+R
Z=X+Y
*_i32(a,uint32(d+256))=W+Z
aa=J-G
ab=S-P
*_i32(a,uint32(d+272))=aa+ab
ac=V-U
ad=Y-X
*_i32(a,uint32(d+268))=ac+ad
*_i32(a,uint32(d+280))=T-K
*_i32(a,uint32(d+264))=Z-W
*_i32(a,uint32(d+276))=ab-aa
*_i32(a,uint32(d+260))=ad-ac
c=c+2
n=n+L
continue
}
break
break
}
h=0
for{if base.B2i32(h==256)==0{aL= *_i32(a,uint32(h+f))
*_i32(a,uint32(h+o))=aL
h=h+4
continue
}
break
break
}
m.G0=f+384
o=o+256
i=i+4
p=p+8
continue
break
}
j=0
for{if base.B2i32(j==256)==0{g=l2+j
s=g+768
t= *_i32(a,uint32(g))
u=g+256
v= *_i32(a,uint32(u))
k=1
w=(t-v)>>(uint(k)%32)
x=g+512
y= *_i32(a,uint32(x))
z= *_i32(a,uint32(s))
A=(y-z)>>(uint(k)%32)
*_i32(a,uint32(s))=w-A
B=(t+v)>>(uint(k)%32)
C=(z+y)>>(uint(k)%32)
*_i32(a,uint32(x))=B-C
*_i32(a,uint32(u))=w+A
*_i32(a,uint32(g))=B+C
j=j+4
continue
}
break
break
}
return
}
func Fn27625(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var Z,h,i,aa,x,j,k,y,z,ab,l,n,o,A,ac,d int32
var B,C,b,p,q,e,r,D,E,F,s,t,G,ad,f,H int32
var I,c,u,v,g,w,J,K,L,ae,N,O,P,Q,R,S int32
var T,U,V,W,X,Y int32
Z=int32(*_u8(a,uint32(l0)+uint32(_consts[171])))
h=int32(*_u16(a,uint32(l3)))
i=int32(*_u16(a,uint32(l4)))
aa=base.B2i32(h==i)
if h==i{x=0
}else{x=2
}
j=int32(*_u16(a,uint32(l3)+2))
k=int32(*_u16(a,uint32(l4)+2))
y=x|base.B2i32(j!=k)
z=4
Fn27472(m,l1+16,y,l5,z)
a=m.M
ab=int32(*_u8(a,uint32(l1)+48))
if ab!=0{Fn27578(m,l5,base.I32_extend8_s(y),z)
a=m.M
}else{}
if Z!=0{l= -1
}else{l=l6
}
if aa==0{n=base.I32_extend16_s(h-i)
o=l5+10
A=base.I32_extend8_s(l)
ac=m.G0
d=ac-16
m.G0=d
B=31
C=n>>(uint(B)%32)
b=Fn27623(m,C^-1+(n^C),d+12)
a=m.M
p= *_i32(a,uint32(d)+12)
Fn27626(m,l1,int32(uint32(n)>>(uint(B)%32)),l5+64,2)
a=m.M
Fn27626(m,l1,b,o,11)
a=m.M
q=p>>3
if b!=0{e=0
r=l5+88
for{if e==b{break
}
D=1
Fn27626(m,l1,int32(uint32(q)>>(uint(e)%32))&D,r,2)
a=m.M
e=e+D
r=r+6
continue
break
}
}else{Fn27626(m,l1,q,l5+82,2)
a=m.M
}
if A<0{}else{if b!=0{E=l5+54
}else{E=o+q*10+24
}
Fn27626(m,l1,int32(uint32(p)>>1)&3,E,4)
a=m.M
if A==0{}else{if b!=0{F=66
}else{F=60
}
Fn27626(m,l1,p&1,o+F,2)
a=m.M
}
}
m.G0=d+16
}else{}
if k!=j{s=base.I32_extend16_s(j-k)
t=l5+148
G=base.I32_extend8_s(l)
ad=m.G0
f=ad-16
m.G0=f
H=31
I=s>>(uint(H)%32)
c=Fn27623(m,I^-1+(s^I),f+12)
a=m.M
u= *_i32(a,uint32(f)+12)
Fn27626(m,l1,int32(uint32(s)>>(uint(H)%32)),l5+202,2)
a=m.M
Fn27626(m,l1,c,t,11)
a=m.M
v=u>>3
if c!=0{g=0
w=l5+226
for{if g==c{break
}
J=1
Fn27626(m,l1,int32(uint32(v)>>(uint(g)%32))&J,w,2)
a=m.M
g=g+J
w=w+6
continue
break
}
}else{Fn27626(m,l1,v,l5+220,2)
a=m.M
}
if G<0{}else{if c!=0{K=l5+192
}else{K=t+v*10+24
}
Fn27626(m,l1,int32(uint32(u)>>1)&3,K,4)
a=m.M
if G==0{}else{if c!=0{L=66
}else{L=60
}
Fn27626(m,l1,u&1,t+L,2)
a=m.M
}
}
m.G0=f+16
}else{}
ae= *_i32(a,uint32(l0)+uint32(_consts[172]))
if ae!=0{N= *_i32(a,uint32(l2)+uint32(_consts[173]))
O=int32(*_u16(a,uint32(l3)))
P=15
Q=base.I32_extend16_s(O)>>(uint(P)%32)
R=65535
S=(O^Q-Q)&R
T=int32(*_u16(a,uint32(l3)+2))
U=base.I32_extend16_s(T)>>(uint(P)%32)
V=(T^U-U)&R
if uint32(V)<uint32(S){W=S
}else{W=V
}
X=int32(uint32(W)>>3)
if X<N{Y=N
}else{Y=X
}
*_i32(a,uint32(l2)+uint32(_consts[173]))=Y
}else{}
return
}
func Fn27949(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){f:=m.M
var g,k,l,n,a,o,h,c,d,i,j,p,q,r,b,e int32
var s,t,u,v int32
g=0
if g<l3{k=l3
}else{k=g
}
l=0
if l<l2{n=l2
}else{n=l
}
a=1
o=l2<<(uint(a)%32)
h=l6
c=l4<<(uint(a)%32)
d=l1<<(uint(a)%32)
i=g
j=l0<<(uint(a)%32)
for{if base.B2i32(i==k)==0{if l8!=0{p=c
}else{p=d
}
if l8!=0{q=d
}else{q=c
}
r=0
b=r
e=r
for{if base.B2i32(e==n)==0{s=int32(*(*uint8)(unsafe.Add(f,uint32(e+h))))
t=int32(*(*uint16)(unsafe.Add(f,uint32(q+b))))
u=int32(*(*uint16)(unsafe.Add(f,uint32(b+p))))
v=int32(uint32(s*t+u*(64-s)+32)>>6)
*(*uint16)(unsafe.Add(f,uint32(b+j)))=uint16(v)
b=b+2
e=e+1
continue
}
break
break
}
h=h+l7
c=l5<<(uint(a)%32)+c
d=d+o
i=i+1
j=j+o
continue
}
break
break
}
return
}
func Fn29105(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){g:=m.M
var h,i,j,k,l,n,c,o,d,e,f,a,p,q,r,s int32
var t,u,b,v,w int32
h=l2+4
i=h<<2+16
if i!=0{base.MemoryFill(m,l3+l1*h,int32(0),i)
}else{}
j=0
if j<l1{k=l1
}else{k=j
}
l=0
if l<l2{n=l2
}else{n=l
}
c=l0
o=l3
d=0
for{if d==k{break
}
e=c
f=n
a=o
for{if f!=0{p=127
q= *(*int32)(unsafe.Add(g,uint32(e)))
r=q>>31
s=q^r-r
if uint32(p)<=uint32(s){t=p
}else{t=s
}
*(*uint8)(unsafe.Add(g,uint32(a)))=uint8(t)
u=1
e=e+4
f=f-u
a=a+u
continue
}
break
break
}
b=0
for{v=b+a
if b==4{break
}
w=0
*(*uint8)(unsafe.Add(g,uint32(v)))=uint8(w)
b=b+1
continue
break
}
c=c+l2<<2
o=v
d=d+1
continue
break
}
return
}
func Fn29267(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g,h,l,n,c,i,j,k,o,p int32
*_i32(a,uint32(l0)+3172)=l1
d=l0
b=0
e=25386400
f=1
for{if b!=11{g=b<<2
*_i32(a,uint32(l0+3084+g))=f
h= *_i32(a,uint32(g)+uint32(_consts[174]))
*_i32(a,uint32(g+(l0+2996)))=h
l=0
if l<h{n=h
}else{n=l
}
c=d
i=n
j=e
for{if i!=0{k= *_i32(a,uint32(j))
*_i32(a,uint32(c))=k
o=4
*_i32(a,uint32(c+o))=l1*base.I32_extend16_s(k)+k>>16
c=c+8
i=i-1
j=j+o
continue
}
break
break
}
p=1
d=d+136
b=b+p
e=e+32
f=f<<(uint(p)%32)
continue
}
break
break
}
*_i32(a,uint32(l0)+2992)=11
return
}
func Fn29332(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){n:=m.M
var g,h,b,i,c,a,d,j,e,f,k,l int32
if base.B2i32(l1==l3)&base.B2i32(l2==l4)!=0{}else{g=0
h=l3-l1
b=l2-1
i=l3*b
c=b
a=l0+i
d=l0+l1*b
for{if c<0{break
}
if l1!=0{base.MemoryCopy(m,a,d,l1)
}else{}
if h!=0{k=l1+a
l=int32(*(*uint8)(unsafe.Add(n,uint32(k-1))))
base.MemoryFill(m,k,l,h)
}else{}
c=c-1
a=a+(g-l3)
d=d+(g-l1)
continue
break
}
if l2<l4{j=l4
}else{j=l2
}
e=j-l2
f=l0+l2*l3
for{if e==0{break
}
if l3!=0{base.MemoryCopy(m,f,l0+i,l3)
}else{}
e=e-1
f=l3+f
continue
break
}
}
return
}
func Fn29459(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,c,b,d,i,j,g,k,l,h,n,o,p int32
e=2
if uint32(e)<uint32(l0){goto a
}
f=4
b:if l0==5{goto c
}
c=f
d:b=base.I32_div_s(l3,c)
*_i32(a,uint32(l1))=b
d=l3-b*c
*_i32(a,uint32(l2))=d
switch l0-1{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
case 4:goto i
default:}
j:return
a:f=e
goto b
c:c=1
goto d
i:p= *_i32(a,uint32(b<<2)+uint32(_consts[179]))
*_i32(a,uint32(l1))=p
*_i32(a,uint32(l2))=0
goto j
h:h=2
n= *_i32(a,uint32(b<<(uint(h)%32))+uint32(_consts[178]))
*_i32(a,uint32(l1))=n
o= *_i32(a,uint32(d<<(uint(h)%32))+uint32(_consts[177]))
*_i32(a,uint32(l2))=o
return
g:g=2
k= *_i32(a,uint32(b<<(uint(g)%32))+uint32(_consts[176]))
*_i32(a,uint32(l1))=k
l= *_i32(a,uint32(d<<(uint(g)%32))+uint32(_consts[177]))
*_i32(a,uint32(l2))=l
return
f:j= *_i32(a,uint32(b<<2)+uint32(_consts[176]))
*_i32(a,uint32(l1))=j
return
e:i= *_i32(a,uint32(b<<2)+uint32(_consts[175]))
*_i32(a,uint32(l1))=i
return
}
func Fn29562(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,b,c,l,n,o,p,q,r,f,g,s,d,h,t,e int32
var u,v,w,x,i,j int32
k=int32(*_u8(a,uint32(l2)+uint32(_consts[180])))
b= *_i32(a,uint32(l1)+4056)
c= *_i32(a,uint32(l1)+4060)
if c==0{goto a
}
l=int32(*_u8(a,uint32(c)+155))
if l&128==0{goto c
}
d:o= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l3))=o
a:if b==0{goto b
}
p=int32(*_u8(a,uint32(b)+155))
if p&128==0{goto e
}
f:r= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=r
b:f=0
g=int32(*_u16(a,uint32(l3)+2))
if g!=255{goto g
}
d=f
h:h=int32(*_u16(a,uint32(l3)))
if h!=255{goto i
}
e=f
j:u= *_i32(a,uint32(l0)+uint32(_consts[181]))
if u!=0{goto k
}
i=0
l:if e|d!=0{goto m
}
j=0
n:return(e<<1|d)*j
c:n=int32(*_i8(a,uint32(c)+16))
if n<=0{goto a
}
goto d
e:q=int32(*_i8(a,uint32(b)+16))
if q<=0{goto b
}
goto f
g:s=int32(*_u16(a,uint32(l4)+2))
d=base.B2i32(g==s)
goto h
i:t=int32(*_u16(a,uint32(l4)))
e=base.B2i32(h==t)
goto j
k:v= *_i32(a,uint32(l0)+uint32(_consts[182]))
w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(l1)+4)
i=(v+int32(uint32(w+x)>>(uint(k)%32)))&1
goto l
m:j=i
goto n
}
func Fn29585(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,h,H,q,d,r,s,t,u,i,v,I,J,K,j,w int32
var L,N,k,e,f,x,b,O,P,l,y,Q,z,R,S,T int32
var A,g,B,C,D,E,n,F,U,V,W,o,G,X,Y,c int32
if l2!=0{goto k
}
p=25567792
l:h=int32(*_u8(a,uint32(p+l1)))
switch h-15{case 0:goto m
case 1:c= -2147450880
goto a
default:}
if h!=13{goto n
}
k=0
o:e=int32(*_i8(a,uint32(l5)))
f=int32(*_i8(a,uint32(l5)+1))
if f<=0{l=e
goto b
}
x=5
if base.B2i32(e<x)&base.B2i32(uint32(x)<=uint32(f))!=0{goto e
}
b=0
p:if b==9{goto e
}
O=int32(*_u8(a,uint32(b)+uint32(_consts[183])))
if O==e&255{goto q
}
r:b=b+1
goto p
f:return 0
a: *_i32(a,uint32(l0))=c
return 1
m:if l4!=0{goto s
}
t:L=int32(*_i8(a,uint32(l2+l5)))
N= *_i32(a,uint32(l6+L<<2+1192))
c=N
goto a
k:p=25567760
goto l
s:H=Fn29575(m,l5)
a=m.M
q=H&255
d=int32(*_u8(a,uint32(l6+q)+1160))
switch int32(2){case 0:j=0
goto g
case 1:goto u
case 2:goto v
default:}
c:j=0
g:w=j
w:if w!=0{goto f
}
goto t
h:w=1
goto w
v:switch d{case 0:j=1
goto g
case 1:goto c
default:}
if l2!=0{goto x
}
r=0
y:s=4
if uint32(s)<=uint32(d){goto z
}
t=d
A:u=t+1
i=l6+q<<5+r
B:v=u-1
if v==0{goto c
}
I= *_i32(a,uint32(i))
J=int32(*_i8(a,uint32(l2+l5)))
K= *_i32(a,uint32(l6+1192+J<<2))
if K!=I{u=v
i=i+8
goto B
}
goto h
u:if 2<=uint32(d){goto c
}
goto h
x:r=4
goto y
z:t=s
goto A
n:k=l3+1
goto o
C:y=base.I32_extend8_s(l)&255
Q=int32(*_u8(a,uint32(l6+y)+1160))
if k<Q{goto D
}
if l4!=0{goto E
}
F:X=int32(*_i8(a,uint32(l2+l5)))
Y= *_i32(a,uint32(l6+X<<2+1192))
c=Y
goto a
b:goto C
e:l=f<<2+e-13
goto b
G:l=b+20
goto b
q:P=int32(*_u8(a,uint32(b)+uint32(_consts[184])))
if P==f&255{goto G
}
goto r
D:z=l6+y<<5+k<<3
if l2!=0{S= *_i32(a,uint32(z)+4)
c=S
goto a
}
R= *_i32(a,uint32(z))
c=R
goto a
E:T=Fn29575(m,l5)
a=m.M
A=T&255
g=int32(*_u8(a,uint32(l6+A)+1160))
switch h-13{case 0:o=0
goto i
case 1:goto H
case 2:goto I
default:}
d:o=0
i:G=o
J:if G!=0{goto f
}
goto F
j:G=1
goto J
I:switch g{case 0:o=1
goto i
case 1:goto d
default:}
if l2!=0{goto K
}
B=0
L:C=4
if uint32(C)<=uint32(g){goto M
}
D=g
N:E=D+1
n=l6+A<<5+B
O:F=E-1
if F==0{goto d
}
U= *_i32(a,uint32(n))
V=int32(*_i8(a,uint32(l2+l5)))
W= *_i32(a,uint32(l6+1192+V<<2))
if W!=U{E=F
n=n+8
goto O
}
goto j
H:if 2<=uint32(g){goto d
}
goto j
K:B=4
goto L
M:D=C
goto N
}
func Fn29590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var f,g,q,b,h,i,r,j,s,k,t,l,n,c,u,o int32
var e,v,w,p,x,y int32
var z int64
var A,B,C float32
var d float64
f=l7
g=0
q= *_i32(a,uint32(l8)+uint32(_consts[185]))
b= *_i32(a,uint32(q))
h= *_i32(a,uint32(l8)+uint32(_consts[186]))
i= *_i32(a,uint32(l8)+uint32(_consts[187]))
if i!=0{goto c
}
j=g
d:if h!=0{goto e
}
k=g
f: *_u8(a,uint32(l1)+200)=uint8(f)
z= *_i64(a,uint32(l4)+16)
*_i64(a,uint32(l1))=z
t=int32(*_u8(a,uint32(b)+132))
base.MemoryCopy(m,l2,l4,int32(40))
base.MemoryCopy(m,l1+24,b,int32(160))
l=base.B2i32(t!=0)&base.B2i32(uint32((f+87)&255)<243)
*_i32(a,uint32(l1)+196)=l
n=int32(*_u8(a,uint32(l4)+32))
*_i32(a,uint32(l1)+192)=n
if l9!=0{goto g
}
h:base.MemoryCopy(m,l1+12880,l5,int32(40))
p= *_i32(a,uint32(l3)+316)
if p!=0{goto i
}
j:return
c:r=int32(*_u8(a,uint32(i)+132))
j=r
goto d
e:s=int32(*_u8(a,uint32(h)+132))
k=s
goto f
g:c= *_i32(a,uint32(l8+(k+j)<<3+(l|base.B2i32(n!=0))<<2)+uint32(_consts[188]))
u=int32(*_u8(a,uint32(b)+24))
switch u-1{case 0:goto k
case 1:goto l
default:}
o=int32(*_u8(a,uint32(b)+2))
if base.B2i32(o!=23)&base.B2i32(o!=15)!=0{e=c
goto a
}
C=Fn29616(m,l0,b)
a=m.M
d=base.F64_promote_f32(C)
b:if base.F64_le(d,float64(0))!=0{e=c
goto a
}
e=c+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d,base.F64_convert_i32_s(c)),float64(0.5)))
a:v= *_i32(a,uint32(l6))
*_i32(a,uint32(l1)+188)=v
w= *_i32(a,uint32(l5))
*_i32(a,uint32(l1)+184)=e+w
goto h
k:B= *_f32(a,uint32(l0)+uint32(_consts[189]))
d=base.F64_div(base.F64_promote_f32(B),float64(100))
goto b
l:A= *_f32(a,uint32(l0)+uint32(_consts[190]))
d=base.F64_div(base.F64_promote_f32(A),float64(100))
goto b
i:x= *_i32(a,uint32(l3)+312)
y= *_i32(a,uint32(l8)+uint32(_consts[191]))
base.MemoryCopy(m,x,y,p)
goto j
}
func Fn29633(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{d:=m.M
var b,c,e,h,q,i,f,j,k int32
var a,g,l,n int64
var o,p float32
b=0
c= -1
a=9223372036854775807
e=l3+l1<<3
for{if b==128{break
}
j= *(*int32)(unsafe.Add(d,uint32(b+(l2+l1<<2))))
if uint32(c)<uint32(j){k=c
}else{k=j
}
l= *(*int64)(unsafe.Add(d,uint32(e)))
if a<l{n=a
}else{n=l
}
b=b+32
c=k
a=n
e=e- -64
continue
break
}
o=base.F32_mul(base.F32_convert_i32_u(c),float32(1.125))
h=l0-13
q= *(*int32)(unsafe.Add(d,uint32(l2+h<<5+l1<<2)))
p=base.F32_convert_i32_u(q)
i=base.F32_lt(o,p)
g= *(*int64)(unsafe.Add(d,uint32(l3+h<<6+l1<<3)))
if g==9223372036854775807{f=i
}else{if a==g{f=i
}else{f=base.F32_lt(o,p)&base.F32_gt(base.F32_convert_i64_s(g),base.F32_mul(base.F32_convert_i64_s(a),float32(1.125)))
}
}
return f
}
func Fn29777(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,s,t,u,g,v,h,w,i,x,d,b,j,c,k,l int32
var n,o,y,p int32
var z,q,e,r int64
f=16
if l4==33{p=f
goto a
}
s= *_i32(a,uint32(l1)+uint32(_consts[185]))
t= *_i32(a,uint32(s))
u=int32(*_u8(a,uint32(t)))
g=l1+l2*1336
v= *_i32(a,uint32(g)+244)
h=1
w= *_i32(a,uint32(g)+248)
i=int32(*_u8(a,uint32(u<<2+24791040+v<<(uint(h)%32)+w)))
z=Fn29797(m,l0,l1,l2,l3,i,16,h,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
d=f
b=0
q=z
d:if b==2{p=d
goto a
}
j= *_i32(a,uint32(b<<2)+uint32(_consts[192]))
c=j-17
k=d
l=33
e=q
e:n=l-1
if n==0{goto c
}
if uint32(c)<4294967263{goto c
}
o=c+33
r=Fn29797(m,l0,l1,l2,l3,i,o,1,0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if r<e{c=c+j
k=o
l=n
e=r
goto e
}
c:d=k
b=b+1
q=e
goto d
a:return p
b:return 0
}
func Fn29870(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,f,b,g,o,h,p,i,q,j,r,e,k,c,l,s int32
var n int32
d=0
if l1<=d{goto a
}
f=l1&3
if 4<=uint32(l1){goto b
}
k=d
c:c=l0+k<<2
l=f
d:s= *_i32(a,uint32(c))
if uint32(s)<=16777215{goto e
}
f:n=l-1
if n!=0{c=c+4
l=n
goto d
}
a:return
b:b=l0
g=d
g:o= *_i32(a,uint32(b))
if uint32(o)<=16777215{goto h
}
i:h=b+4
p= *_i32(a,uint32(h))
if uint32(p)<=16777215{goto j
}
k:i=b+8
q= *_i32(a,uint32(i))
if uint32(q)<=16777215{goto l
}
m:j=b+12
r= *_i32(a,uint32(j))
if uint32(r)<=16777215{goto n
}
o:e=g+4
if l1&2147483644!=e{b=b+16
g=e
goto g
}
if f==0{goto a
}
k=e
goto c
h: *_i32(a,uint32(b))=l2
goto i
j: *_i32(a,uint32(h))=l2
goto k
l: *_i32(a,uint32(i))=l2
goto m
n: *_i32(a,uint32(j))=l2
goto o
e: *_i32(a,uint32(c))=l2
goto f
}
func Fn29895(m*base.Module,l0 int32){a:=m.M
var b,e,f,c,g,h,i,n,d,j,k,o,l int32
b=int32(*_u8(a,uint32(l0)+95))
*_u8(a,uint32(l0)+99)=uint8(b)
*_u8(a,uint32(l0)+98)=uint8(b)
*_u8(a,uint32(l0)+97)=uint8(b)
*_u8(a,uint32(l0)+96)=uint8(b)
e=int32(*_u8(a,uint32(l0)+31))
f=int32(*_u8(a,uint32(l0)+63))
c=1
g=int32(uint32(e+f+c)>>(uint(c)%32))
*_u8(a,uint32(l0)+32)=uint8(g)
h=int32(uint32(b+f+c)>>(uint(c)%32))
*_u8(a,uint32(l0)+64)=uint8(h)
*_u8(a,uint32(l0)+2)=uint8(g)
*_u8(a,uint32(l0)+34)=uint8(h)
i=int32(*_u8(a,uint32(l0-c)))
n=int32(uint32(e+i+c)>>(uint(c)%32))
*_u8(a,uint32(l0))=uint8(n)
d=2
j=int32(uint32(b+e+f<<(uint(c)%32)+d)>>(uint(d)%32))
*_u8(a,uint32(l0)+33)=uint8(j)
k=f+d
o=int32(uint32(i+k+e<<(uint(c)%32))>>(uint(d)%32))
*_u8(a,uint32(l0)+1)=uint8(o)
l=int32(uint32(b+k+b<<(uint(c)%32))>>(uint(d)%32))
*_u8(a,uint32(l0)+65)=uint8(l)
*_u8(a,uint32(l0)+3)=uint8(j)
*_u8(a,uint32(l0)+35)=uint8(l)
*_u8(a,uint32(l0)+67)=uint8(b)
*_u8(a,uint32(l0)+66)=uint8(b)
return
}
func Fn30149(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,c int32
var b,g,h,i,j,k,d,l int64
*_i32(a,uint32(l0)+28)=0
*_i64(a,uint32(l0))=0
*_i64(a,uint32(l0)+8)= -34359738114
*_i32(a,uint32(l0)+16)=l1
e=l1+l2
*_i32(a,uint32(l0)+20)=e
f=7
if uint32(f)<uint32(l2){c=e-f
}else{c=l1
}
*_i32(a,uint32(l0)+24)=c
if uint32(l1)<uint32(c){*_i32(a,uint32(l0)+12)=48
*_i32(a,uint32(l0)+16)=l1+7
b= *_i64(a,uint32(l1))
g=65280
h=40
i=16711680
j=24
k=4278190080
d=8
*_i64(a,uint32(l0))=int64(uint64(b<<56|b&g<<(uint(h)%64)|(b&i<<(uint(j)%64)|b&k<<(uint(d)%64))|(int64(uint64(b)>>(uint(h)%64))&g|(int64(uint64(b)>>(uint(d)%64))&k|int64(uint64(b)>>(uint(j)%64))&i)))>>(uint(d)%64))
return
}
*_i32(a,uint32(l0)+12)=0
if l2!=0{*_i32(a,uint32(l0)+16)=l1+1
l=int64(*_u8(a,uint32(l1)))
*_i64(a,uint32(l0))=l
return
}
*_i32(a,uint32(l0)+28)=1
return
}
func Fn30163(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,h,i,d,s,j,e,c,k,t,b,f,u,v,w,l int32
var n,x,o int32
var p,g,y,q int64
r= *_i32(a,uint32(l0)+12)
if r== -8{goto c
}
o=0
d:return o
c:h= *_i32(a,uint32(l0)+20)
p=base.I64_extend_i32_u(h)+base.I64_extend_i32_u(l2)
if 4294967296<=uint64(p){goto e
}
i= *_i32(a,uint32(l0)+24)
d=base.I32_wrap_i64(p)
if uint32(d)<=uint32(i){goto f
}
g=1
j=i<<1
if uint32(d)<uint32(j){goto g
}
e=d
h:if uint32(e)<=1024{goto i
}
c=e
j:k=0
y=base.I64_div_u_s(int64(2147418112),g)
q=base.I64_extend_i32_u(c)
if 4294967295<uint64(g*q){b=k
goto a
}
if uint64(y)<uint64(q){b=k
goto a
}
t=Fn38022(m,c*base.I32_wrap_i64(g))
a=m.M
b=t
a:if b==0{goto k
}
f= *_i32(a,uint32(l0)+20)
if f==0{goto b
}
if f==0{goto b
}
u= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,b,u,f)
b:v= *_i32(a,uint32(l0)+16)
Fn38023(m,v)
a=m.M
*_i32(a,uint32(l0)+24)=c
*_i32(a,uint32(l0)+16)=b
w= *_i32(a,uint32(l0)+20)
l=w
n=b
l:if l2!=0{goto m
}
n:x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=x+l2
o=1
goto d
e: *_i32(a,uint32(l0)+28)=1
return 0
f:s= *_i32(a,uint32(l0)+16)
l=h
n=s
goto l
g:e=j
goto h
i:c=1024
goto j
k: *_i32(a,uint32(l0)+28)=1
return 0
m:base.MemoryCopy(m,l+n,l1,l2)
goto n
}
func Fn30205(m*base.Module,l0 int32,l1 int32,l2 int32){l:=m.M
var e,h,n,c,d,b,i,f,g,o,a,j,k,p,q,r int32
if 0<l2{e=l0
h=l1
n=l2
for{c= *(*int32)(unsafe.Add(l,uint32(e)))
if uint32(c)<=4278190079{d= *(*int32)(unsafe.Add(l,uint32(h)))
b=int32(uint32(c)>>24)
if b!=0{i=24
f=8
g=int32(uint32((256-b)*int32(uint32(d)>>(uint(i)%32)))>>(uint(f)%32))
o=g+b
a=255
j=base.I32_div_u_s(int32(16777216),o&a)
k=16
p=int32(uint32(j*(g*(d&a)+c&a*b))>>(uint(i)%32))|o<<(uint(i)%32)|int32(uint32(j*(g*(int32(uint32(d)>>(uint(f)%32))&a)+int32(uint32(c)>>(uint(f)%32))&a*b))>>(uint(k)%32))&65280|int32(uint32(j*(g*(int32(uint32(d)>>(uint(k)%32))&a)+int32(uint32(c)>>(uint(k)%32))&a*b))>>(uint(f)%32))&16711680
}else{p=d
}
*(*int32)(unsafe.Add(l,uint32(e)))=p
}else{}
q=4
r=n-1
if r!=0{e=e+q
h=h+q
n=r
continue
}
break
break
}
}else{}
return
}
func Fn30410(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var n,r,c,d,e,f,g,s,t,u,v,w,x,y,h,i int32
var j,k,o,z,l,A,B,C,D,E,F,b,p,q int32
if l4<=0{}else{n= *_i32(a,uint32(l0)+112)
if n==0{}else{r= *_i32(a,uint32(l0)+456)
c= *_i32(a,uint32(r)+36)
d=l2
e=l3
f=l4
for{g=d<<2
s= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(g+s))
u= *_i32(a,uint32(l1)+4)
v= *_i32(a,uint32(u+g))
w= *_i32(a,uint32(l1))
x= *_i32(a,uint32(w+g))
y= *_i32(a,uint32(e))
h=v
i=t
j=x
k=y
o=n
for{z=int32(*_u8(a,uint32(i)))
l=2
A= *_i32(a,uint32(c+z<<(uint(l)%32))+2048)
B=int32(*_u8(a,uint32(h)))
C= *_i32(a,uint32(c+B<<(uint(l)%32))+1024)
D=int32(*_u8(a,uint32(j)))
E= *_i32(a,uint32(c+D<<(uint(l)%32)))
F=int32(uint32(A+(C+E))>>16)
*_u8(a,uint32(k))=uint8(F)
b=1
p=o-b
if p!=0{h=h+b
i=i+b
j=j+b
k=k+b
o=p
continue
}
break
break
}
q=1
if 2<=f{d=d+q
e=e+4
f=f-q
continue
}
break
break
}
}
}
return
}
func Fn30490(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var y,z,e,f,A,B,k,g,l,n,o,p,q,h,r,s int32
var b,c,d,i,C,D,t,u,v,E,F,w,j,x int32
y= *_i32(a,uint32(l2))
z= *_i32(a,uint32(l3))
e=(y+z)&65535
*_i32(a,uint32(l4))=e
f=l5-1
if f==0{}else{if f&1!=0{A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l3)+4)
k=(A+int32(uint32(B+e)>>1))&65535
*_i32(a,uint32(l4)+4)=k
g=4
l=k
n=l5-2
o=l2+g
p=l3+g
q=l4+g
}else{l=e
n=f
o=l2
p=l3
q=l4
}
if l5==2{}else{h=8
r=l
s=n
b=o+h
c=p+h
d=q+h
for{i=4
C= *_i32(a,uint32(b-i))
D= *_i32(a,uint32(c-i))
t=1
u=65535
v=(C+int32(uint32(D+r)>>(uint(t)%32)))&u
*_i32(a,uint32(d-i))=v
E= *_i32(a,uint32(b))
F= *_i32(a,uint32(c))
w=(E+int32(uint32(F+v)>>(uint(t)%32)))&u
*_i32(a,uint32(d))=w
j=8
x=s-2
if x!=0{r=w
s=x
b=b+j
c=c+j
d=d+j
continue
}
break
break
}
}
}
return
}
func Fn31289(m*base.Module,l0 int32){a:=m.M
var b,c,g,e,h,q,r,i,s,j,t,d,k,f,l,u int32
var v,n,w,o,x,p int32
b= *_i32(a,uint32(l0)+100)
c= *_i32(a,uint32(l0)+372)
if c!=0{goto b
}
c:d= *_i32(a,uint32(l0)+380)
if d!=0{goto d
}
e:p=0
*_i32(a,uint32(l0)+376)=p
*_i64(a,uint32(l0)+364)=0
*_u16(a,uint32(l0)+360)=uint16(p)
return
b:g= *_i32(a,uint32(l0)+364)
if g!=0{goto f
}
j=c
g:Fn30730(m,b,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+372)=0
goto c
f:e=c
h:h=e+16
q= *_i32(a,uint32(h))
Fn30730(m,b,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(h))=0
i=e+20
if uint32(i)<uint32(c+g*20){e=i
goto h
}
s= *_i32(a,uint32(l0)+372)
j=s
goto g
a:return
d:k= *_i32(a,uint32(l0)+376)
if k!=0{goto i
}
o=d
j:Fn30730(m,b,o)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+380)=0
goto e
i:f=d
k:l=f+8
u= *_i32(a,uint32(l))
Fn30730(m,b,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l))=0
n=f+12
if uint32(n)<uint32(d+k*12){f=n
goto k
}
w= *_i32(a,uint32(l0)+380)
o=w
goto j
}
func Fn31316(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,l,e,d,i,f,n,o,p,j,q,r,s,t,u int32
var h,v,k,b int32
c=0
g= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(l1))
if g==l{b=c
}else{e= *_i32(a,uint32(l0)+928)
if e==0{b=c
}else{d= *_i32(a,uint32(l1)+8)
i=d-g<<2-4
f= *_i32(a,uint32(e)+28)
if uint32(i)<uint32(f){b=c
}else{if uint32(d)<uint32(f){b=c
}else{n= *_i32(a,uint32(e)+24)
if uint32(f+n<<2+4)<=uint32(i){b=c
}else{o= *_i32(a,uint32(e)+80)
p= *_i32(a,uint32(e)+84)
j=o+p
if uint32(j-4)<uint32(d){b=c
}else{q=int32(*_u8(a,uint32(d)+3))
r=int32(*_u8(a,uint32(d)+2))
s=int32(*_u8(a,uint32(d)))
t=int32(*_u8(a,uint32(d)+1))
u=0
*_u8(a,uint32(l2)+4)=uint8(u)
h=q+(f+s<<24+t<<16+r<<8)
v= *_i32(a,uint32(e)+36)
if uint32(h)<uint32(v){b=c
}else{if uint32(j)<=uint32(h){b=c
}else{*_i32(a,uint32(l2))=h
*_i32(a,uint32(l1)+8)=d+4
k=1
*_i32(a,uint32(l1)+4)=g+k
b=k
}
}
}
}
}
}
}
}
return b
}
func Fn31514(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var S,d,b,T,e,U,g,i,q,V,W,r,o,l,X,Y int32
var D,s,Z,t,u,aa,E,F,ab,ac,ad,v,G,H,ae,af int32
var ag,ah,I,J,ai,aj,K,j,c,ak,f,al,h,k,w,am int32
var an,x,p,n,ao,ap,L,y,aq,z,A,ar,N,O,as,at int32
var au,B,P,Q,av,aw,ax,R,ay,az,C,aA int32
var aB int64
S=m.G0
d=S-32
m.G0=d
*_i32(a,uint32(l3))= -1
b=d+20
T=m.G0
e=T-16
m.G0=e
*_i64(a,uint32(b))=0
*_i32(a,uint32(b)+8)=0
U= *_i32(a,uint32(l0)+8)
Fn31500(m,l0,U)
a=m.M
g= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+12)=g
i= *_i32(a,uint32(l0)+8)
if uint32(g)<uint32(i){goto o
}
p:m.G0=e+16
af= *_i32(a,uint32(d)+28)
if af==3{goto q
}
r:m.G0=d+32
return
o:q=int32(*_u8(a,uint32(g)))
if q!=123{goto s
}
*_i32(a,uint32(b))=g
*_i32(a,uint32(b)+8)=3
W=Fn31502(m,e+12,i)
a=m.M
if W==0{goto c
}
a:ac= *_i32(a,uint32(b)+4)
G=ac
t:if G!=0{goto d
}
H=0
*_i32(a,uint32(b)+8)=H
*_i32(a,uint32(b))=H
d:ae= *_i32(a,uint32(e)+12)
*_i32(a,uint32(l0))=ae
goto p
e: *_i32(a,uint32(b)+4)=v
G=v
goto t
c:ad= *_i32(a,uint32(e)+12)
v=ad
goto e
u: *_i32(a,uint32(b))=g
aa=int32(*_u8(a,uint32(g)))
if aa==47{goto v
}
E=1
w: *_i32(a,uint32(b)+8)=E
Fn31501(m,l0)
a=m.M
F= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+12)=F
ab= *_i32(a,uint32(l0)+12)
if ab==0{v=F
goto e
}
goto a
x: *_i32(a,uint32(b))=g
*_i32(a,uint32(b)+8)=3
*_i32(a,uint32(l0))=g+1
Fn31500(m,l0,i)
a=m.M
r= *_i32(a,uint32(l0))
if uint32(i)<=uint32(r){u=r
goto f
}
o=r
l=1
y:X= *_i32(a,uint32(l0)+12)
if X!=0{u=o
goto f
}
Y=int32(*_u8(a,uint32(o)))
switch Y-91{case 0:goto z
default:s=l
case 2:goto A
}
g:Fn31501(m,l0)
a=m.M
Z= *_i32(a,uint32(l0)+8)
Fn31500(m,l0,Z)
a=m.M
t= *_i32(a,uint32(l0))
if uint32(t)<uint32(i){o=t
l=s
goto y
}
u=t
f: *_i32(a,uint32(e)+12)=u
goto a
s:if q==91{goto x
}
if q!=40{goto u
}
*_i32(a,uint32(b))=g
*_i32(a,uint32(b)+8)=2
V=Fn31503(m,e+12,i)
a=m.M
if V!=0{goto a
}
goto c
z:s=l+1
goto g
A:if!(1<l){D=o+1
*_i32(a,uint32(b)+4)=D
*_i32(a,uint32(e)+12)=D
goto d
}
s=l-1
goto g
v:E=4
goto w
q:ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(d)+20)
I=1
J=ah+I
*_i32(a,uint32(l0))=J
ai= *_i32(a,uint32(l0)+8)
aj= *_i32(a,uint32(d)+24)
K=aj-I
*_i32(a,uint32(l0)+8)=K
if uint32(K)<=uint32(J){C=l1
goto h
}
j=l1
B:c=d+8
ak=m.G0
f=ak-16
m.G0=f
*_i64(a,uint32(c))=0
*_i32(a,uint32(c)+8)=0
al= *_i32(a,uint32(l0)+8)
Fn31500(m,l0,al)
a=m.M
h= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+12)=h
k= *_i32(a,uint32(l0)+8)
if uint32(h)<uint32(k){goto C
}
D:m.G0=f+16
aw= *_i32(a,uint32(d)+16)
if aw==0{C=j
goto h
}
if l1==0{goto i
}
if uint32(l1+l2*12)<=uint32(j){goto i
}
ax= *_i32(a,uint32(d)+16)
*_i32(a,uint32(j)+8)=ax
aB= *_i64(a,uint32(d)+8)
*_i64(a,uint32(j))=aB
i:R=j+12
ay= *_i32(a,uint32(l0))
az= *_i32(a,uint32(l0)+8)
if uint32(ay)<uint32(az){j=R
goto B
}
C=R
h: *_i32(a,uint32(l0)+8)=ai
*_i32(a,uint32(l0))=ag
aA=base.I32_div_s(C-l1,int32(12))
*_i32(a,uint32(l3))=aA
goto r
C:w=int32(*_u8(a,uint32(h)))
if w!=123{goto E
}
*_i32(a,uint32(c))=h
*_i32(a,uint32(c)+8)=3
an=Fn31502(m,f+12,k)
a=m.M
if an==0{goto j
}
b:at= *_i32(a,uint32(c)+4)
P=at
F:if P!=0{goto k
}
Q=0
*_i32(a,uint32(c)+8)=Q
*_i32(a,uint32(c))=Q
k:av= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0))=av
goto D
l: *_i32(a,uint32(c)+4)=B
P=B
goto F
j:au= *_i32(a,uint32(f)+12)
B=au
goto l
G: *_i32(a,uint32(c))=h
ar=int32(*_u8(a,uint32(h)))
if ar==47{goto H
}
N=1
I: *_i32(a,uint32(c)+8)=N
Fn31501(m,l0)
a=m.M
O= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+12)=O
as= *_i32(a,uint32(l0)+12)
if as==0{B=O
goto l
}
goto b
J: *_i32(a,uint32(c))=h
*_i32(a,uint32(c)+8)=3
*_i32(a,uint32(l0))=h+1
Fn31500(m,l0,k)
a=m.M
x= *_i32(a,uint32(l0))
if uint32(k)<=uint32(x){A=x
goto m
}
p=x
n=1
K:ao= *_i32(a,uint32(l0)+12)
if ao!=0{A=p
goto m
}
ap=int32(*_u8(a,uint32(p)))
switch ap-91{case 0:goto L
default:y=n
case 2:goto M
}
n:Fn31501(m,l0)
a=m.M
aq= *_i32(a,uint32(l0)+8)
Fn31500(m,l0,aq)
a=m.M
z= *_i32(a,uint32(l0))
if uint32(z)<uint32(k){p=z
n=y
goto K
}
A=z
m: *_i32(a,uint32(f)+12)=A
goto b
E:if w==91{goto J
}
if w!=40{goto G
}
*_i32(a,uint32(c))=h
*_i32(a,uint32(c)+8)=2
am=Fn31503(m,f+12,k)
a=m.M
if am!=0{goto b
}
goto j
L:y=n+1
goto n
M:if!(1<n){L=p+1
*_i32(a,uint32(c)+4)=L
*_i32(a,uint32(f)+12)=L
goto k
}
y=n-1
goto n
H:N=4
goto I
}
func Fn31851(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32){a:=m.M
var v,w,x,d,e,l,y,z,A,c,B,f,C,n,o,D int32
var E,h,F,G,H,I,J,K,L,N,O,P,b,Q,g,R int32
var p,q,S,T,i,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var r,s,j,t,u,k float64
_,_,_=K,N,Z
v=m.G0
w=m.G4
if v-w<65536{goto h
}
x=m.G0
d=x-272
m.G0=d
e= *_i32(a,uint32(l0)+76)
if e==0{goto d
}
*_i32(a,uint32(d)+268)=0
l= *_i32(a,uint32(e))
y= *_i32(a,uint32(l-4))
z= *_i32(a,uint32(y)+4)
A= *(*int32)(unsafe.Add(a,_consts[193]))
if z==A{goto i
}
P= *_i32(a,uint32(l)+12)
b=m.T0[P].(func(*base.Module,int32)int32)(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b==0{goto d
}
g=d+268
R= *_i32(a,uint32(g))
if R<=0{goto j
}
b:W= *_i32(a,uint32(d)+268)
if W<=0{goto k
}
e:ab= *_i32(a,uint32(b))
ac= *_i32(a,uint32(ab)+4)
m.T0[ac].(func(*base.Module,int32))(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d:m.G0=d+272
return
h:base.Wasm_trap_unreachable()
for{}
i:c=Fn32116(m,d+8,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=d+268
C= *_i32(a,uint32(f))
if C<=0{goto l
}
c:H= *_i32(a,uint32(d)+268)
if H<=0{goto m
}
n:N=Fn31667(m,c)
a=m.M
O=m.ExcPending
if O==0{goto d
}
a:return
o: *_i32(a,uint32(f))=1
goto c
l:r=float64(1.838821689216e+17)
if base.F64_gt(l1,r)!=0{goto p
}
s=float64(-1.84303902528e+17)
if base.F64_lt(l1,s)!=0{goto q
}
D=Fn34592(m,l1)
a=m.M
if D!=0{goto o
}
E=int32(*_u8(a,uint32(c)+140))
j=l1
h=E
f: *_f64(a,uint32(c)+128)=j
F=h&240|9
*_u8(a,uint32(c)+140)=uint8(F)
base.MemoryFill(m,c+4,int32(0),int32(120))
G=2
*_u8(a,uint32(c)+124)=uint8(G)
goto c
p:n=int32(*_u8(a,uint32(c)+140))
if n&16!=0{j=r
h=n
goto f
}
*_i32(a,uint32(f))=1
goto c
q:o=int32(*_u8(a,uint32(c)+140))
if o&16!=0{j=s
h=o
goto f
}
*_i32(a,uint32(f))=1
goto c
m:I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I)+32)
K=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,c,l2,l3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto n
r: *_i32(a,uint32(g))=1
goto b
j:t=float64(1.838821689216e+17)
if base.F64_gt(l1,t)!=0{goto s
}
u=float64(-1.84303902528e+17)
if base.F64_lt(l1,u)!=0{goto t
}
S=Fn34592(m,l1)
a=m.M
if S!=0{goto r
}
T=int32(*_u8(a,uint32(b)+140))
k=l1
i=T
g: *_f64(a,uint32(b)+128)=k
U=i&240|9
*_u8(a,uint32(b)+140)=uint8(U)
base.MemoryFill(m,b+4,int32(0),int32(120))
V=2
*_u8(a,uint32(b)+124)=uint8(V)
goto b
s:p=int32(*_u8(a,uint32(b)+140))
if p&16!=0{k=t
i=p
goto g
}
*_i32(a,uint32(g))=1
goto b
t:q=int32(*_u8(a,uint32(b)+140))
if q&16!=0{k=u
i=q
goto g
}
*_i32(a,uint32(g))=1
goto b
k:X= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(X)+32)
Z=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,l2,l3)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto e
goto e
}
func Fn31999(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,d,e,p,i,f,b,j,q,r,g,k,s,l,t int32
var n,h int32
c=0
o= *_i32(a,uint32(l1)+8)
d=int32(*_i16(a,uint32(l1)+4))
if d<c{goto b
}
e=d>>5
c:if 0<e{goto d
}
e:h=1
a:return h
b:e=o
goto c
d:p= *_i32(a,uint32(l1)+16)
if d&2!=0{goto f
}
i=p
g:f=i
b=l0+20
j=e
h:q=int32(*_u16(a,uint32(f)))
switch q-32{case 0,2,7,12,13,26,60:goto i
default:}
r= *_i32(a,uint32(b-8))
g=int32(*_i16(a,uint32(b-12)))
if g<0{goto j
}
k=g>>5
k:if k==0{h=c
goto a
}
s= *_i32(a,uint32(b))
if g&2!=0{goto l
}
l=s
m:t=int32(*_u16(a,uint32(l)))
if t!=46{h=c
goto a
}
i:n=j-1
if n!=0{f=f+2
b=b- -64
j=n
goto h
}
goto e
f:i=l1+6
goto g
j:k=r
goto k
l:l=b-10
goto m
}
func Fn32084(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,u,i,v,j,k,l,w,n,o,x,p,y,q,d,e int32
var r,f,g,z,A,B,C,b,s,t,h int32
c= *_i32(a,uint32(l0)+128)
u= *_i32(a,uint32(l1)+128)
if c!=u{goto a
}
if c<=0{h=1
goto b
}
i= *_i32(a,uint32(l1)+124)
v= *_i32(a,uint32(l1)+4)
j=int32(*_u8(a,uint32(l1)))
if j!=0{goto c
}
k=l1+4
d:l= *_i32(a,uint32(l0)+124)
w= *_i32(a,uint32(l0)+4)
n=int32(*_u8(a,uint32(l0)))
if n!=0{goto e
}
o=l0+4
f:x= *_i32(a,uint32(l1)+84)
if j!=0{goto g
}
p=l1+84
h:y= *_i32(a,uint32(l0)+84)
if n!=0{goto i
}
q=l0+84
j:d=q+l
e=p+i
r=c
f=i<<1+k
g=l<<1+o
k:z=int32(*_u16(a,uint32(g)))
A=int32(*_u16(a,uint32(f)))
if z!=A{goto a
}
B=int32(*_u8(a,uint32(d)))
C=int32(*_u8(a,uint32(e)))
if B!=C{goto a
}
b=1
s=2
t=r-b
if t!=0{d=d+b
e=e+b
r=t
f=f+s
g=g+s
goto k
}
h=b
b:return h
a:h=0
goto b
c:k=v
goto d
e:o=w
goto f
g:p=x
goto h
i:q=y
goto j
}
func Fn32418(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var j,k,l,n,o,p,e,q int64
var r,s,v,w,f,g,t,c,u,x,b,h,i,y,d,z int32
j=0
r=17
s= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(l0)+44)
f=v+w
g=s+f-1
if r<=g{t=r
}else{t=g
}
if l1!=0{c=t
}else{c=g
}
if 0<=c{u=2
k= *_i64(a,uint32(l0)+48)
x=int32(*_u8(a,uint32(l0)+56))
b=c-f
l=j
h=c<<(uint(u)%32)-f<<(uint(u)%32)
n=base.I64_extend_i32_u(c)+1
for{if x&1!=0{i=0
if b<i{d=i
}else{if s<=b{d=i
}else{y=int32(*_u8(a,uint32(b+base.I32_wrap_i64(k))))
d=y
}
}
}else{if 15<uint32(b){d=0
}else{d=base.I32_wrap_i64(int64(uint64(k)>>(uint(base.I64_extend_i32_u(h))%64)))&15
}
}
o=base.I64_extend8_s(base.I64_extend_i32_u(d))+l*10
p=n-1
if 0<p{b=b-1
l=o
h=h-4
n=p
continue
}
break
break
}
e=o
}else{e=j
}
z=int32(*_u8(a,uint32(l0)+16))
if z&1!=0{q=0-e
}else{q=e
}
return q
}
func Fn32477(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,n,o,p,q,r,s,e,f,g,h,c,t,i,u int32
var v,d,j,w,x,y,z,A,B,C,D int32
var k int64
_=C
l=m.G0
b=l-176
m.G0=b
k= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=k
Fn32465(m,b+24,b+8,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn32466(m,b+112,b+24,l2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn32458(m,b+112,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn32294(m,l0,b+112)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+164)
Fn33742(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e= *_i32(a,uint32(b)+116)
if 0<e{goto c
}
d:w=int32(*_u8(a,uint32(b)+128))
if w!=0{goto e
}
f:z=int32(*_u8(a,uint32(b)+60))
if z!=0{goto g
}
b:C=Fn32234(m,b+36)
a=m.M
D=m.ExcPending
if D==0{m.G0=b+176
return
}
a:return
c:f=0
g=e
h=f
c=f
h:t= *_i32(a,uint32(b)+120)
i= *_i32(a,uint32(t+c))
if i!=0{goto i
}
d=g
j:j=h+1
if j<d{g=d
h=j
c=c+4
goto h
}
goto d
i:Fn33742(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+116)
d=v
goto j
e:x= *_i32(a,uint32(b)+120)
Fn34280(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto f
g:A= *_i32(a,uint32(b)+52)
Fn34280(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn32485(m*base.Module,l0 int32)int32{a:=m.M
var h,c,o,d,e,p,i,f,j,k,q,r,s,t,u,b int32
var v,l,n,w,g int32
h=0
c= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0))
if c==o{goto d
}
e:b=Fn34278(m,56)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b!=0{goto f
}
g:n= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=n+1
w= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(w+n<<2))=b
g=b
b:return g
d:if c==8{goto h
}
d=c<<1
i:if d<=0{g=h
goto b
}
e=Fn34278(m,d<<2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{g=h
goto b
}
if c<=0{goto c
}
i= *_i32(a,uint32(l0)+8)
if c<i{goto j
}
f=i
k:if f<d{goto l
}
j=d
m:k=j<<2
if k==0{goto c
}
q= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,e,q,k)
c:r=int32(*_u8(a,uint32(l0)+12))
if r!=0{goto n
}
o:u=1
*_u8(a,uint32(l0)+12)=uint8(u)
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+4)=e
goto e
h:d=32
goto i
a:return 0
j:f=c
goto k
l:j=f
goto m
n:s= *_i32(a,uint32(l0)+4)
Fn34280(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto o
f:l=0
*_i32(a,uint32(b)+52)=l
*_i32(a,uint32(b)+4)=40
*_u16(a,uint32(b)+8)=uint16(l)
*_i32(a,uint32(b))=b+9
goto g
}
func Fn32677(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,f,K,r,s,L,k,l,N,n,t,b,u,v,w,d int32
var x,j,O,P,g,h,Q,y,z,R,o,p,S,q,A,c int32
var B,C,D,e,E,F,T,U,G,H,I,J,V,W int32
i= *_i32(a,uint32(l0)+396)
f= *_i32(a,uint32(l0)+392)
K= *_i32(a,uint32(f)+8)
r=int32(*_i16(a,uint32(f)+4))
if r<0{goto d
}
s=r>>5
e:if i==s{goto c
}
L= *_i32(a,uint32(f)+8)
k=int32(*_i16(a,uint32(f)+4))
if k<0{goto f
}
l=k>>5
g:if uint32(l)<=uint32(i){d=65535
goto a
}
N= *_i32(a,uint32(f)+16)
if k&2!=0{goto h
}
n=N
i:t=n+i<<1
b=int32(*_u16(a,uint32(t)))
if b&63488!=55296{d=b
goto a
}
if b&1024==0{goto j
}
if i<=0{d=b
goto a
}
w=int32(*_u16(a,uint32(t-2)))
if w&64512!=55296{d=b
goto a
}
d=b+w<<10-56613888
a:x=d
k:if x!=42{goto c
}
j= *_i32(a,uint32(l0)+400)
O=int32(*_u8(a,uint32(j)+48))
if O==1{goto l
}
P=1
*_u8(a,uint32(j)+48)=uint8(P)
*_i32(a,uint32(j)+52)=l1
g= *_i32(a,uint32(l0)+396)
h= *_i32(a,uint32(l0)+392)
Q= *_i32(a,uint32(h)+8)
y=int32(*_i16(a,uint32(h)+4))
if y<0{goto m
}
z=y>>5
n:if g!=z{goto o
}
G=g
H=2
I=j
p:J=G+H
*_i32(a,uint32(I)+152)=J
*_i32(a,uint32(l0)+396)=J
Fn32679(m,l0,l2)
a=m.M
V= *_i32(a,uint32(l0)+400)
W= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(V)+156)=W
c:return
d:s=K
goto e
f:l=L
goto g
h:n=f+6
goto i
j:u=i+1
if u==l{d=b
goto a
}
v=int32(*_u16(a,uint32(n+u<<1)))
if v&64512!=56320{d=b
goto a
}
x=b<<10+v-56613888
goto k
l: *_i32(a,uint32(l2))=65798
return
m:z=Q
goto n
o:R= *_i32(a,uint32(h)+8)
o=int32(*_i16(a,uint32(h)+4))
if o<0{goto q
}
p=o>>5
r:if uint32(p)<=uint32(g){e=65535
goto b
}
S= *_i32(a,uint32(h)+16)
if o&2!=0{goto s
}
q=S
t:A=q+g<<1
c=int32(*_u16(a,uint32(A)))
if c&63488!=55296{e=c
goto b
}
if c&1024==0{goto u
}
if g<=0{e=c
goto b
}
D=int32(*_u16(a,uint32(A-2)))
if D&64512!=55296{e=c
goto b
}
e=c+D<<10-56613888
b:E=e
v:if uint32(E)<65536{goto w
}
F=2
x:T= *_i32(a,uint32(l0)+396)
U= *_i32(a,uint32(l0)+400)
G=T
H=F
I=U
goto p
q:p=R
goto r
s:q=h+6
goto t
u:B=g+1
if B==p{e=c
goto b
}
C=int32(*_u16(a,uint32(q+B<<1)))
if C&64512!=56320{e=c
goto b
}
E=c<<10+C-56613888
goto v
w:F=1
goto x
}
func Fn32732(m*base.Module,l0 int32)int32{a:=m.M
var g,s,t,h,b,i,j,u,k,v,w,c,l,x,y,z int32
var A,B,C,n,o,d,p,q,D,e,E,F,G,f,r,H int32
var I,J int32
_=A
g=0
s= *_i32(a,uint32(l0)+228)
Fn33742(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h= *_i32(a,uint32(l0)+180)
if 0<h{goto c
}
d:x=int32(*_u8(a,uint32(l0)+192))
if x!=0{goto e
}
f:A=Fn35521(m,l0+112)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn32728(m,l0+56)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n= *_i32(a,uint32(l0)+8)
if 0<n{goto g
}
h:H=int32(*_u8(a,uint32(l0)+20))
if H!=0{goto i
}
b:return l0
a:return 0
c:b=g
i=h
j=g
j:u= *_i32(a,uint32(l0)+184)
k= *_i32(a,uint32(u+b))
if k!=0{goto k
}
c=i
l:l=j+1
if l<c{b=b+4
i=c
j=l
goto j
}
goto d
k:Fn33742(m,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+180)
c=w
goto l
e:y= *_i32(a,uint32(l0)+184)
Fn34280(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto f
g:o=0
d=o
p=o
q=n
m:D= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(D+d))
if e!=0{goto n
}
f=q
o:r=p+1
if r<f{d=d+4
p=r
q=f
goto m
}
goto h
n:Fn32729(m,e+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn33742(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+8)
f=G
goto o
i:I= *_i32(a,uint32(l0)+12)
Fn34280(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
goto b
}
func Fn32750(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,f,l,d,b,n,e,o,p,q,r,c,g,s,h,i int32
var t int32
var j,u,v,w,x int64
k=0
*_u8(a,uint32(l0)+8)=uint8(k)
*_i32(a,uint32(l0)+4)=34
f=l0+12
*_i32(a,uint32(l0))=f
j= *_i64(a,uint32(l1)+60)
*_i64(a,uint32(l0)+60)=j
u= *_i64(a,uint32(l1)+68)
*_i64(a,uint32(l0)+68)=u
v= *_i64(a,uint32(l1)+76)
*_i64(a,uint32(l0)+76)=v
l= *_i32(a,uint32(l1)+84)
*_i32(a,uint32(l0)+84)=l
d=base.I32_wrap_i64(j)
if 35<=d{goto b
}
c=f
c:g= *_i32(a,uint32(l1))
s= *_i32(a,uint32(g)+8)
*_i32(a,uint32(c)+8)=s
x= *_i64(a,uint32(g))
*_i64(a,uint32(c))=x
h= *_i32(a,uint32(l1)+4)
if h!=0{goto d
}
e:return
f: *_i32(a,uint32(l2))=7
return
b:b=Fn34278(m,d+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto f
}
e= *_i32(a,uint32(l0))
w= *_i64(a,uint32(e))
*_i64(a,uint32(b))=w
o= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=o
p=int32(*_u8(a,uint32(l0)+8))
if p!=0{goto g
}
h:r=1
*_u8(a,uint32(l0)+8)=uint8(r)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(l0))=b
c=b
goto c
a:return
g:Fn34280(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto h
d:i=12
t= *_i32(a,uint32(l1))
base.MemoryCopy(m,c+i,t+i,h)
goto e
}
func Fn33282(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,q,r,b,e,s,t,u,v,w,f,x,c,j,k,y int32
var g,z,l,h,d,i,A,n,o,B,C,D,E,F int32
_,_=B,E
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
b=r-16
m.G0=b
e= *_i32(a,uint32(l1)+192)
if e!=0{goto d
}
g= *_i32(a,uint32(l1)+112)
if g!=0{goto e
}
f:D=2
*_u16(a,uint32(l0)+4)=uint16(D)
*_i32(a,uint32(l0))=26254004
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:s= *_i32(a,uint32(e))
t= *_i32(a,uint32(s)+16)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,e,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+12)=u
w=8
*_u16(a,uint32(l0)+4)=uint16(w)
*_i32(a,uint32(l0))=26254004
f= *_i32(a,uint32(b+12))
if f==0{goto g
}
c=Fn35766(m,f)
a=m.M
j=int32(*_u16(a,uint32(l0)+4))
if c<=1023{goto h
}
*_i32(a,uint32(l0)+8)=c
k=j| -32
i: *_i32(a,uint32(l0)+16)=f
*_u16(a,uint32(l0)+4)=uint16(k)
*_i32(a,uint32(l0)+12)=c+1
j:y= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=y
goto b
a:return
g:x=2
*_u16(a,uint32(l0)+4)=uint16(x)
goto j
h:k=j&31|c<<5
goto i
k:E=Fn35515(m,l0,h+4,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
e:z=2
*_u16(a,uint32(l0)+4)=uint16(z)
*_i32(a,uint32(l0))=26254004
l= *_i32(a,uint32(g))
if l!=0{goto l
}
m:B=Fn35521(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto f
l:h=l
d=l2
i=g+4
n:A=int32(*_u8(a,uint32(h)+121))
if A!=0{goto o
}
n=d
p:o= *_i32(a,uint32(i))
if o!=0{h=o
d=n
i=i+4
goto n
}
goto m
o:if d==0{goto k
}
n=d-1
goto p
}
func Fn33588(m*base.Module,l0 int32)int32{a:=m.M
var y,b,z,A,B,C,D,l,d,E,j,F,G,H,n,o int32
var c,e,I,p,q,r,s,f,g,t,h,J,u,i,K,v int32
var k,w,L,N,O,x int32
y=m.G0
b=y-128
m.G0=b
z= *_i32(a,uint32(l0))
if 0<z{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[194]))
if A==2{goto c
}
B=Fn35370(m,28248900)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto c
}
Fn33793(m,20,21749)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
l=0
*_i32(a,uint32(b)+124)=l
d=b+12
base.MemoryFill(m,d,l,int32(112))
Fn35680(m,d,9393026,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=Fn35668(m,d,8742975,b+124,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0))
if G<=0{goto f
}
g:Fn35641(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[195]))=N
Fn35371(m,28248900)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=b+128
return 28248784
c:x= *(*int32)(unsafe.Add(a,_consts[195]))
if x<=0{goto b
}
*_i32(a,uint32(l0))=x
goto b
a:return 0
f:H=28248784
n= *_i32(a,uint32(b)+124)
if 16<=n{goto h
}
c=n
i:if c<=0{goto d
}
if c&1!=0{goto j
}
q=j
r=H
s=c
k:if c==1{goto d
}
f=q
g=r
t=s+2
l:h=int32(*_u16(a,uint32(f)))
if uint32(h)<=127{goto m
}
n:u=0
o: *_u8(a,uint32(g))=uint8(u)
i=int32(*_u16(a,uint32(f+2)))
if uint32(i)<=127{goto p
}
e:v=0
q: *_u8(a,uint32(g+1))=uint8(v)
k=2
w=t-k
if k<w{f=f+4
g=g+k
t=w
goto l
}
d:goto g
h:o=15
*_i32(a,uint32(b)+124)=o
c=o
goto i
j:e=int32(*_u16(a,uint32(j)))
if uint32(e)<=127{goto r
}
s:p=0
t: *(*uint8)(unsafe.Add(a,_consts[196]))=uint8(p)
q=j+2
r=28248785
s=c-1
goto k
r:I= *_i32(a,uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[197]))
if int32(uint32(I)>>(uint(e)%32))&1!=0{p=e
goto t
}
goto s
m:J= *_i32(a,uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[197]))
if int32(uint32(J)>>(uint(h)%32))&1!=0{u=h
goto o
}
goto n
p:K= *_i32(a,uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[197]))
if int32(uint32(K)>>(uint(i)%32))&1!=0{v=i
goto q
}
goto e
goto e
}
func Fn34069(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,h,i,j,k,l,c,d,n,o,p,e,q,r int32
var s,t int32
_,_,_=g,k,q
f=m.G0
b=f-16
m.G0=b
g=Fn35870(m,l0+4,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn35870(m,l0+28,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn35870(m,l0+140,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=0
*_i32(a,uint32(l0)+164)=c
*_i32(a,uint32(b)+12)=c
d=l0+168
Fn35243(m,d,20637,20638,c,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+12)
if o<=0{goto c
}
b:p=2
*_u16(a,uint32(l0)+224)=uint16(p)
e=26254004
*_i32(a,uint32(l0)+220)=e
q=Fn35870(m,l0+284,l1)
a=m.M
r=m.ExcPending
if r==0{s=2
*_u16(a,uint32(l0)+316)=uint16(s)
*_i32(a,uint32(l0)+312)=e
*_i32(a,uint32(i)+16)=20621
*_i32(a,uint32(l0)+136)=0
*_i64(a,uint32(l0)+52)=0
t= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(t)+20)=20621
m.G0=b+16
return l0
}
a:return 0
c: *_i32(a,uint32(l0)+164)=d
*_i32(a,uint32(d)+16)=20621
goto b
goto b
}
func Fn34134(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,e,j,c,k,f,l,n,o,p,q,d,r,g,h int32
var s,t,u,v,w,x,y,z,A,B int32
_,_,_,_=s,u,x,z
i=m.G0
b=i-144
m.G0=b
e=Fn34278(m,220)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if e!=0{goto c
}
d:m.G0=b+144
return e
a:return 0
c: *_i32(a,uint32(b)+76)=25893292
c=b+80
k=8
*_u16(a,uint32(c)+4)=uint16(k)
*_i32(a,uint32(c))=26254004
f= *_i32(a,uint32(b+76))
if f==0{goto e
}
n=int32(*_u16(a,uint32(f+4)))
if n!=0{goto f
}
p=72
*_i32(a,uint32(c)+16)=f
*_u16(a,uint32(c)+4)=uint16(p)
*_i32(a,uint32(c)+12)=3
b:q=2
*_u16(a,uint32(b)+16)=uint16(q)
*_i32(a,uint32(b)+12)=26254004
d=Fn34166(m,e,l0,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=2
*_u16(a,uint32(d)+144)=uint16(g)
h=26254004
*_i32(a,uint32(d)+140)=h
*_u16(a,uint32(d)+80)=uint16(g)
*_i32(a,uint32(d)+76)=h
*_i32(a,uint32(d))=25893180
s=Fn35527(m,d+76,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn35527(m,d+140,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(d)+216)=0
w=1
*_u8(a,uint32(d)+212)=uint8(w)
*_i64(a,uint32(d)+204)=17179869200
x=Fn35521(m,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35521(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+8)=B
goto d
e:l=2
*_u16(a,uint32(c)+4)=uint16(l)
goto b
f:o=1
*_u16(a,uint32(c)+4)=uint16(o)
*_i64(a,uint32(c)+12)=0
goto b
}
func Fn34135(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,e,k,c,l,f,n,o,p,q,r,d,s,g,h int32
var t,u,v,w,i,x,y,z,A,B int32
_,_,_,_=t,v,x,z
j=m.G0
b=j-144
m.G0=b
e=Fn34278(m,220)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e!=0{goto c
}
d:m.G0=b+144
return e
a:return 0
c: *_i32(a,uint32(b)+76)=25893298
c=b+80
l=8
*_u16(a,uint32(c)+4)=uint16(l)
*_i32(a,uint32(c))=26254004
f= *_i32(a,uint32(b+76))
if f==0{goto e
}
o=int32(*_u16(a,uint32(f+4)))
if o!=0{goto f
}
q=72
*_i32(a,uint32(c)+16)=f
*_u16(a,uint32(c)+4)=uint16(q)
*_i32(a,uint32(c)+12)=3
b:r=2
*_u16(a,uint32(b)+16)=uint16(r)
*_i32(a,uint32(b)+12)=26254004
d=Fn34166(m,e,l0,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=2
*_u16(a,uint32(d)+144)=uint16(g)
h=26254004
*_i32(a,uint32(d)+140)=h
*_u16(a,uint32(d)+80)=uint16(g)
*_i32(a,uint32(d)+76)=h
*_i32(a,uint32(d))=25893180
t=Fn35527(m,d+76,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn35527(m,d+140,b+12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=0
*_i32(a,uint32(d)+216)=i
*_u8(a,uint32(d)+212)=uint8(i)
*_i64(a,uint32(d)+204)=17179869200
x=Fn35521(m,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35521(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+8)=B
goto d
e:n=2
*_u16(a,uint32(c)+4)=uint16(n)
goto b
f:p=1
*_u16(a,uint32(c)+4)=uint16(p)
*_i64(a,uint32(c)+12)=0
goto b
}
func Fn34307(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,b,g,p,q,d,r,s,t,u,h,i,v,w int32
var x,y,j,z,A,e,B,C,k,D,E,f,F,c int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
b=o-16
m.G0=b
g= *_i32(a,uint32(l0)+116)
p= *_i32(a,uint32(g))
q= *_i32(a,uint32(p)+64)
d=m.T0[q].(func(*base.Module,int32,int32)int32)(m,g,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if uint32(d+1)<2{goto e
}
s= *_i32(a,uint32(l0)+112)
t= *_i32(a,uint32(s)+8)
if t==0{goto f
}
u= *_i32(a,uint32(l0)+120)
h=0
*_i32(a,uint32(l0)+120)=h
*_i32(a,uint32(b)+12)=h
i= *_i32(a,uint32(l0)+116)
v= *_i32(a,uint32(i))
w= *_i32(a,uint32(v)+24)
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,i,u,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j= *_i32(a,uint32(l0)+120)
if j!=0{goto g
}
c: *_i32(a,uint32(l0)+120)=x
A= *_i32(a,uint32(b)+12)
if 0<A{c= -1
goto b
}
e=d
h:B=Fn34303(m,l0,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{c=e
goto b
}
k= *_i32(a,uint32(l0)+116)
D= *_i32(a,uint32(k))
E= *_i32(a,uint32(D)+48)
f=m.T0[E].(func(*base.Module,int32)int32)(m,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if uint32(f-1)<4294967294{e=f
goto h
}
c=f
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:c=d
goto b
f:c=d
goto b
g:Fn35801(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
goto c
}
func Fn34308(m*base.Module,l0 int32)int32{a:=m.M
var l,n,o,b,g,p,q,d,r,s,t,u,h,i,v,w int32
var x,y,j,z,A,e,B,C,k,D,E,f,F,c int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
b=o-16
m.G0=b
g= *_i32(a,uint32(l0)+116)
p= *_i32(a,uint32(g))
q= *_i32(a,uint32(p)+48)
d=m.T0[q].(func(*base.Module,int32)int32)(m,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if uint32(d+1)<2{goto e
}
s= *_i32(a,uint32(l0)+112)
t= *_i32(a,uint32(s)+8)
if t==0{goto f
}
u= *_i32(a,uint32(l0)+120)
h=0
*_i32(a,uint32(l0)+120)=h
*_i32(a,uint32(b)+12)=h
i= *_i32(a,uint32(l0)+116)
v= *_i32(a,uint32(i))
w= *_i32(a,uint32(v)+24)
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,i,u,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
j= *_i32(a,uint32(l0)+120)
if j!=0{goto g
}
c: *_i32(a,uint32(l0)+120)=x
A= *_i32(a,uint32(b)+12)
if 0<A{c= -1
goto b
}
e=d
h:B=Fn34303(m,l0,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{c=e
goto b
}
k= *_i32(a,uint32(l0)+116)
D= *_i32(a,uint32(k))
E= *_i32(a,uint32(D)+48)
f=m.T0[E].(func(*base.Module,int32)int32)(m,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if uint32(f-1)<4294967294{e=f
goto h
}
c=f
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:c=d
goto b
f:c=d
goto b
g:Fn35801(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
goto c
}
func Fn34394(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,r,f,s,g,c,t,h,d,u,i,e,v int32
var j,k,l,n,o,p,q int64
b=Fn34278(m,16)
a=m.M
r=m.ExcPending
if r!=0{return
}
if b==0{f=0
*_u8(a,uint32(l0))=uint8(f)
*_i32(a,uint32(l0)+24)=f
return
}
j=0
*_i64(a,uint32(b)+4)=j
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(l0)+24)=b
s=2
*_u8(a,uint32(l0))=uint8(s)
g=l0+1
k= *_i64(a,uint32(l1))
l=int64(uint64(k)>>32)
c=base.I32_wrap_i64(l)
if l==j{}else{if c==0{}else{base.MemoryCopy(m,g,base.I32_wrap_i64(k),c)
}
}
t=0
*_u8(a,uint32(g+c))=uint8(t)
h=l0+13
n= *_i64(a,uint32(l2))
o=int64(uint64(n)>>32)
d=base.I32_wrap_i64(o)
if o==0{}else{if d==0{}else{base.MemoryCopy(m,h,base.I32_wrap_i64(n),d)
}
}
u=0
*_u8(a,uint32(h+d))=uint8(u)
i=l0+19
p= *_i64(a,uint32(l3))
q=int64(uint64(p)>>32)
e=base.I32_wrap_i64(q)
if q==0{}else{if e==0{}else{base.MemoryCopy(m,i,base.I32_wrap_i64(p),e)
}
}
v=0
*_u8(a,uint32(i+e))=uint8(v)
return
}
func Fn34510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,w,x,y,z,A,e,B,l,C,n,o,h,p,q int32
var D,i,r,s,E,t,F,u,G,f,j,g,k,H,I,J int32
var v,K,L,c int32
d= *_i32(a,uint32(l0)+4)
if l1&-1024==55296{g=1
goto c
}
b= *_i32(a,uint32(d)+32)
w= *_i32(a,uint32(b)+4)
if uint32(l1)<=65535{goto d
}
if uint32(l1)<=1114111{goto e
}
G= *_i32(a,uint32(b)+12)
f=G-1
b:j=int32(*_u16(a,uint32(w+f<<1)))
if uint32(j)<64512{g=j
goto c
}
c=int32(uint32(j)>>1)
a:return c&255
c:k=0
H=int32(*_u16(a,uint32(d)+14))
if uint32(g)<uint32(H){c=k
goto a
}
I=int32(*_u16(a,uint32(d)+22))
if uint32(I)<=uint32(g){c=k
goto a
}
J= *_i32(a,uint32(d)+36)
v=J+g&65534
K=int32(*_u8(a,uint32(v)))
if K&128==0{c=k
goto a
}
L=int32(*_u8(a,uint32(v-2)))
c=L
goto a
d:x= *_i32(a,uint32(b))
y=int32(*_u16(a,uint32(x+int32(uint32(l1)>>5)&134217726)))
f=y+l1&63
goto b
e:z= *_i32(a,uint32(b)+16)
if z<=l1{goto f
}
e= *_i32(a,uint32(b))
B=int32(*_u8(a,uint32(b)+22))
if B!=0{goto g
}
l=2040
h:C=int32(*_u16(a,uint32(e+l1>>14<<1+l)))
n=int32(*_i16(a,uint32(e+int32(uint32(l1)>>8)&62+C<<1)))
o=n&65535
h=int32(uint32(l1)>>4)
p=h&31
if 0<=n{goto i
}
i=1
r=2
s=e+o&32767<<(uint(i)%32)+h&24<<(uint(i)%32)+int32(uint32(p)>>(uint(r)%32))&6
E=int32(*_u16(a,uint32(s)))
t=h&7<<(uint(i)%32)
F=int32(*_u16(a,uint32(s+t)+2))
u=E<<(uint(t+r)%32)&196608|F
j:f=u+l1&15
goto b
f:A= *_i32(a,uint32(b)+12)
f=A-2
goto b
g:l=128
goto h
i:q=1
D=int32(*_u16(a,uint32(e+p<<(uint(q)%32)+o<<(uint(q)%32))))
u=D
goto j
}
func Fn34528(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,t,u,v,w,x,d,y,j,z,k,l,g,n,o,A int32
var h,p,q,B,r,C,s,D,e,f,c,E,F,G,H,i int32
if l1&-1024==55296{goto d
}
b= *_i32(a,uint32(l0)+32)
t= *_i32(a,uint32(b)+4)
if uint32(l1)<=65535{goto e
}
if uint32(l1)<=1114111{goto f
}
D= *_i32(a,uint32(b)+12)
e=D-1
a:f=1
c=int32(*_u16(a,uint32(t+e<<(uint(f)%32))))
if c&f==0{goto g
}
if l2==0{i=f
goto b
}
if c==1{i=f
goto b
}
E=int32(*_u16(a,uint32(l0)+22))
if uint32(c)<uint32(E){goto c
}
F=int32(*_u16(a,uint32(l0)+26))
if uint32(F)<=uint32(c){goto c
}
return base.B2i32(uint32(c&6)<3)
d:return 1
e:u= *_i32(a,uint32(b))
v=int32(*_u16(a,uint32(u+int32(uint32(l1)>>5)&134217726)))
e=v+l1&63
goto a
f:w= *_i32(a,uint32(b)+16)
if w<=l1{goto h
}
d= *_i32(a,uint32(b))
y=int32(*_u8(a,uint32(b)+22))
if y!=0{goto i
}
j=2040
j:z=int32(*_u16(a,uint32(d+l1>>14<<1+j)))
k=int32(*_i16(a,uint32(d+int32(uint32(l1)>>8)&62+z<<1)))
l=k&65535
g=int32(uint32(l1)>>4)
n=g&31
if 0<=k{goto k
}
h=1
p=2
q=d+l&32767<<(uint(h)%32)+g&24<<(uint(h)%32)+int32(uint32(n)>>(uint(p)%32))&6
B=int32(*_u16(a,uint32(q)))
r=g&7<<(uint(h)%32)
C=int32(*_u16(a,uint32(q+r)+2))
s=B<<(uint(r+p)%32)&196608|C
l:e=s+l1&15
goto a
h:x= *_i32(a,uint32(b)+12)
e=x-2
goto a
i:j=128
goto j
k:o=1
A=int32(*_u16(a,uint32(d+n<<(uint(o)%32)+l<<(uint(o)%32))))
s=A
goto l
g:return 0
b:return i
c:G= *_i32(a,uint32(l0)+36)
H=int32(*_u16(a,uint32(G+c&65534)))
i=base.B2i32(uint32(H)<512)
goto b
}
func Fn34529(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,g,b,w,x,y,z,A,e,B,j,C,k,l,h,n int32
var o,D,i,p,q,E,r,F,s,G,f,H,c,t,I,u int32
var J,K,d int32
v=int32(*_u8(a,uint32(l0)+8))
g= *_i32(a,uint32(l0)+4)
if l1&-1024!=55296{b= *_i32(a,uint32(g)+32)
w= *_i32(a,uint32(b)+4)
if uint32(l1)<=65535{x= *_i32(a,uint32(b))
y=int32(*_u16(a,uint32(x+int32(uint32(l1)>>5)&134217726)))
f=y+l1&63
}else{if uint32(l1)<=1114111{z= *_i32(a,uint32(b)+16)
if z<=l1{A= *_i32(a,uint32(b)+12)
f=A-2
}else{e= *_i32(a,uint32(b))
B=int32(*_u8(a,uint32(b)+22))
if B!=0{j=128
}else{j=2040
}
C=int32(*_u16(a,uint32(e+l1>>14<<1+j)))
k=int32(*_i16(a,uint32(e+int32(uint32(l1)>>8)&62+C<<1)))
l=k&65535
h=int32(uint32(l1)>>4)
n=h&31
if 0<=k{o=1
D=int32(*_u16(a,uint32(e+n<<(uint(o)%32)+l<<(uint(o)%32))))
s=D
}else{i=1
p=2
q=e+l&32767<<(uint(i)%32)+h&24<<(uint(i)%32)+int32(uint32(n)>>(uint(p)%32))&6
E=int32(*_u16(a,uint32(q)))
r=h&7<<(uint(i)%32)
F=int32(*_u16(a,uint32(q+r)+2))
s=E<<(uint(r+p)%32)&196608|F
}
f=s+l1&15
}
}else{G= *_i32(a,uint32(b)+12)
f=G-1
}
}
H=int32(*_u16(a,uint32(w+f<<1)))
c=H
}else{c=1
}
t=0
I=int32(*_u16(a,uint32(g)+14))
if uint32(I)<=uint32(c&65535){d=t
}else{if c&1==0{d=t
}else{u=1
if v==0{d=u
}else{if c&65535==1{d=u
}else{J= *_i32(a,uint32(g)+36)
K=int32(*_u16(a,uint32(J+c&65534)))
d=base.B2i32(uint32(K)<512)
}
}
}
}
return d
}
func Fn34588(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var f,b,c,d,g,h,i,j,a int32
f=0
b= -1
if l0<f{a=b
goto a
}
if uint32(l0)<76{c=f
d=3
goto b
}
if uint32(l0)<4096{a=b
goto a
}
if uint32(l0)<4123{goto c
}
if uint32(l0)<8192{a=b
goto a
}
if l0==8192{goto d
}
if uint32(l0)<12288{a=b
goto a
}
if l0==12288{goto e
}
if uint32(l0)<16384{a=b
goto a
}
if uint32(l0)<16398{goto f
}
if l0&2147483646!=28672{a=b
goto a
}
c= -28672
d=251
b:g= *(*int32)(unsafe.Add(e,uint32((l0+c)<<3+d<<2)+uint32(_consts[198])))
if g==0{a=b
goto a
}
h= *(*int32)(unsafe.Add(e,uint32(g<<2)+uint32(_consts[199])))
i=Fn34586(m,h,l1)
e=m.M
j=m.ExcPending
if j!=0{goto g
}
a=i
a:return a
c:c= -4096
d=157
goto b
d:c= -8192
d=213
goto b
e:c= -12288
d=217
goto b
f:c= -16384
d=221
goto b
g:return 0
}
func Fn34726(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
if l1==0{goto a
}
f= *_i32(a,uint32(l1))
b=3
if uint32(f-b)<=uint32(b){goto d
}
j= *_i32(a,uint32(l1)+8)
Fn34726(m,l0,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *_i32(a,uint32(l1)+12)
Fn34726(m,l0,l)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l1))
switch o-8{case 0:goto e
case 1:goto f
case 2,3,4:goto g
default:}
a:L=m.G0
m.G0=L+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(l1)+108)
h= *_i32(a,uint32(l0)+8)
Fn35878(m,g,l1,h)
a=m.M
i=m.ExcPending
if i==0{goto a
}
b:return
g:H= *_i32(a,uint32(l1)+108)
I= *_i32(a,uint32(l1)+8)
J= *_i32(a,uint32(I)+108)
Fn34729(m,l0,H,J)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
goto a
e:x= *_i32(a,uint32(l1)+108)
y= *_i32(a,uint32(l1)+8)
z= *_i32(a,uint32(y)+108)
Fn34729(m,l0,x,z)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(l1)+8)
C=int32(*_u8(a,uint32(B)+96))
if C==0{goto a
}
D= *_i32(a,uint32(l1)+108)
E= *_i32(a,uint32(l1)+12)
F= *_i32(a,uint32(E)+108)
Fn34729(m,l0,D,F)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto a
f:p= *_i32(a,uint32(l1)+108)
q= *_i32(a,uint32(l1)+8)
r= *_i32(a,uint32(q)+108)
Fn34729(m,l0,p,r)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l1)+108)
u= *_i32(a,uint32(l1)+12)
v= *_i32(a,uint32(u)+108)
Fn34729(m,l0,t,v)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
goto a
}
func Fn34727(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
if l1==0{goto a
}
f= *_i32(a,uint32(l1))
b=3
if uint32(f-b)<=uint32(b){goto d
}
j= *_i32(a,uint32(l1)+8)
Fn34727(m,l0,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l= *_i32(a,uint32(l1)+12)
Fn34727(m,l0,l)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l1))
switch o-8{case 0:goto e
case 1:goto f
case 2,3,4:goto g
default:}
a:L=m.G0
m.G0=L+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(l1)+112)
h= *_i32(a,uint32(l0)+8)
Fn35878(m,g,l1,h)
a=m.M
i=m.ExcPending
if i==0{goto a
}
b:return
g:H= *_i32(a,uint32(l1)+112)
I= *_i32(a,uint32(l1)+8)
J= *_i32(a,uint32(I)+112)
Fn34729(m,l0,H,J)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
goto a
e:x= *_i32(a,uint32(l1)+112)
y= *_i32(a,uint32(l1)+12)
z= *_i32(a,uint32(y)+112)
Fn34729(m,l0,x,z)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(l1)+12)
C=int32(*_u8(a,uint32(B)+96))
if C==0{goto a
}
D= *_i32(a,uint32(l1)+112)
E= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(E)+112)
Fn34729(m,l0,D,F)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto a
f:p= *_i32(a,uint32(l1)+112)
q= *_i32(a,uint32(l1)+8)
r= *_i32(a,uint32(q)+112)
Fn34729(m,l0,p,r)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l1)+112)
u= *_i32(a,uint32(l1)+12)
v= *_i32(a,uint32(u)+112)
Fn34729(m,l0,t,v)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
goto a
}
func Fn34751(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,q,r,s,b,t,u,v,w,d,x,h,y,i,z,j int32
var f,A,g,k,l,B,n,C,D,o,E,F,G,H,I,J int32
var e,K,L,p int32
_=K
c=0
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
b=s+ -64
m.G0=b
t= *_i32(a,uint32(l3))
if t<=0{goto d
}
p=c
e:m.G0=b- -64
return p
c:base.Wasm_trap_unreachable()
for{}
d:u=2
*_u16(a,uint32(b)+4)=uint16(u)
*_i32(a,uint32(b))=26254004
v= *_i32(a,uint32(l1))
w= *_i32(a,uint32(v)+20)
d=m.T0[w].(func(*base.Module,int32,int32)int32)(m,l1,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
h=int32(*_u16(a,uint32(l0)+12))
if h&1!=0{goto f
}
i=int32(*_u16(a,uint32(d)+4))
if i&1!=0{e=c
goto a
}
z= *_i32(a,uint32(l0)+16)
j=base.I32_extend16_s(h)
if j<0{goto g
}
f=j>>5
h:A= *_i32(a,uint32(d)+8)
g=base.I32_extend16_s(i)
if g<0{goto i
}
k=g>>5
j:if f!=k{e=c
goto a
}
l=l0+8
B= *_i32(a,uint32(d)+16)
if g&2!=0{goto k
}
n=B
l:C= *_i32(a,uint32(l)+16)
D=int32(*_u16(a,uint32(l)+4))
if D&2!=0{goto m
}
o=C
n:E=Fn37983(m,o,n,f<<1)
a=m.M
if base.B2i32(E==0)==0{e=c
goto a
}
o:F= *_i32(a,uint32(l0)+4)
G= *_i32(a,uint32(l2))
H= *_i32(a,uint32(G)+56)
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,l2,F)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
e=I
a:K=Fn35521(m,b)
a=m.M
L=m.ExcPending
if L==0{p=e
goto e
}
b:return 0
f:y=int32(*_u16(a,uint32(d)+4))
if y&1!=0{goto o
}
e=c
goto a
g:f=z
goto h
i:k=A
goto j
k:n=d+6
goto l
m:o=l0+14
goto n
}
func Fn34780(m*base.Module,l0 int32)int32{a:=m.M
var l,b,g,B,n,c,o,C,h,i,D,d,j,p,q,r int32
var s,t,u,e,v,w,k,E,F,G,x,H,I,J,K,f int32
var y,z,L,A int32
_,_=E,H
l=int32(*_u16(a,uint32(l0)+204))
if l&1!=0{goto b
}
b=l0+200
g=0
B= *_i32(a,uint32(l0)+208)
n=base.I32_extend16_s(l)
if n<g{goto c
}
c=n>>5
d:o=int32(*_u16(a,uint32(b)+4))
if o&1!=0{goto e
}
C= *_i32(a,uint32(b)+16)
h=base.I32_extend16_s(o)
if h&2!=0{goto f
}
i=C
g:D= *_i32(a,uint32(b)+8)
if h<0{goto h
}
d=h>>5
i:if g<d{goto j
}
j=d
k:p=d-j
if c<p{goto l
}
q=p
m:r=0
if r<=c{goto n
}
s=r
o:t=Fn35769(m,i+j<<1,95,s)
a=m.M
if t!=0{goto p
}
u= -1
q:e=u
r:if e!= -1{goto s
}
G=int32(*_u8(a,uint32(l0)+140))
if G&1==0{goto t
}
K= *_i32(a,uint32(l0)+208)
f=int32(*_i16(a,uint32(l0)+204))
if f<0{goto u
}
y=f>>5
v:if 0<y{goto w
}
Fn35503(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
A=0
x:return A
b:A=0
goto x
c:c=B
goto d
e:e= -1
goto r
f:i=l0+206
goto g
h:d=D
goto i
j:j=g
goto k
l:q=c
goto m
n:s=q
goto o
p:u=(t-i)>>1
goto q
s:if e<=0{goto y
}
k=0
E=Fn35518(m,b,e,2147483647,k,k,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return 1
y:v=int32(*_u16(a,uint32(l0)+204))
if v&1!=0{goto z
}
w=v&30
A: *_u16(a,uint32(l0)+204)=uint16(w)
return 1
z:w=2
goto A
a:return 0
t:x=l0+136
H=Fn35527(m,b,x)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn35503(m,x)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return 1
u:y=K
goto v
w:if f&1!=0{goto B
}
z=f&30
C: *_u16(a,uint32(l0)+204)=uint16(z)
return 1
B:z=2
goto C
}
func Fn34920(m*base.Module,l0 int32)int32{a:=m.M
var d,f,e,g,h,i,b,j,c int32
d=1
if base.B2i32(uint32(l0-97)<4294967270)&base.B2i32(uint32(l0-65)<=37)!=0{c=d
}else{if base.B2i32(uint32(l0-65345)<4294967270)&base.B2i32(uint32(l0-65313)<=37)!=0{c=d
}else{if uint32(l0)<=55295{f=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[38])))
b=l0&31+f<<2
}else{if uint32(l0)<=65535{if uint32(l0)<56320{e=640
}else{e=0
}
g=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[38])))
b=l0&31+g<<2
}else{if 1114111<uint32(l0){b=4756
}else{h=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[37])))
i=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[38])))
b=l0&31+i<<2
}
}
}
j=int32(*_u16(a,uint32(b<<1)+uint32(_consts[38])))
c=base.B2i32(j&31==9)
}
}
return c
}
func Fn34954(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,h,b,v,i,c,j,k,w,d,e,l,n,x,o,f int32
var p,q,r,y,s,g,t int32
u= *_i32(a,uint32(l0)+24)
h=int32(*_u16(a,uint32(l0)+12))
if h&2!=0{b=l0+14
}else{b=u
}
v= *_i32(a,uint32(l0)+16)
i=base.I32_extend16_s(h)
if i<0{c=v
}else{c=i>>5
}
j=l2+1
k= *_i32(a,uint32(l0)+72)
w= *_i32(a,uint32(k+l1<<3))
d=l1
e=l3
l=w
for{n=j+l
if uint32(n)<uint32(c){x=int32(*_u16(a,uint32(b+n<<1)))
o=x
}else{o=65535
}
f=k+8+d<<3
p=d
for{q= *_i32(a,uint32(f))
r=q+j
if uint32(r)<uint32(c){y=int32(*_u16(a,uint32(b+r<<1)))
s=y
}else{s=65535
}
g=p+1
if o&65535==s&65535{f=f+8
p=g
continue
}
break
break
}
t=1
if t<e{d=g
e=e-t
l=q
continue
}
break
break
}
return g
}
func Fn35014(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,h,i,e,j,k,l,f,n,g,o,p,q,r int32
var s int32
b= *_i32(a,uint32(l0)+8)
if l1<=1{goto c
}
g=0
*_u16(a,uint32(b)+58)=uint16(g)
*_i32(a,uint32(b)+54)=g
o=int32(*_u8(a,uint32(b)+99))
if o!=107{goto a
}
b:p=int32(*_u8(a,uint32(l0)+63))
if p==0{goto d
}
e:r= *_i32(a,uint32(b)+64)
if r!=1{goto a
}
s= *_i32(a,uint32(b)+40)
*_i64(a,uint32(s)+52)=1
a:return
c:c=0
*_u16(a,uint32(b)+52)=uint16(c)
*_i32(a,uint32(b)+48)=c
*_u8(a,uint32(b)+68)=uint8(c)
*_i32(a,uint32(b)+60)=c
if l1!=1{goto f
}
k=int32(*_u8(a,uint32(b)+99))
if k!=107{goto a
}
l= *_i32(a,uint32(b)+64)
if l!=1{goto a
}
f= *_i32(a,uint32(b)+40)
*_i64(a,uint32(f)+44)=0
n=0
*_u8(a,uint32(f)+36)=uint8(n)
return
f:d=0
*_u16(a,uint32(b)+58)=uint16(d)
*_i32(a,uint32(b)+54)=d
h=int32(*_u8(a,uint32(b)+99))
if h!=107{goto a
}
i= *_i32(a,uint32(b)+64)
if i!=1{goto b
}
e= *_i32(a,uint32(b)+40)
*_i64(a,uint32(e)+44)=0
j=0
*_u8(a,uint32(e)+36)=uint8(j)
goto b
d: *_i32(a,uint32(l0)+76)=1126769691
q=4
*_u8(a,uint32(l0)+63)=uint8(q)
goto e
}
func Fn35235(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,I,J,K,d,q,l,L,r,g,h,N,O,P,Q,R int32
var e,S,s,t,n,f,u,o,p,v,T,w,x,y,z,A int32
var B,C,b,c,D,U,E,V,F,W,G,X,i,Y,Z,aa int32
var ab,H,j,ac int32
k=0
I=m.G0
J=m.G4
if I-J<65536{goto d
}
K=m.G0
d=K-16
m.G0=d
*_i32(a,uint32(d)+12)=0
q= *_i32(a,uint32(l0)+20)
if q!=0{goto e
}
*_i32(a,uint32(l2))=16
j=k
a:if l1!=0{goto f
}
g:m.G0=d+16
return j
d:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(l2))=7
j=k
goto a
e:l=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,l0,d+12,l2)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if l==0{j=k
goto a
}
r= *_i32(a,uint32(d)+12)
g=r<<1
h= *_i32(a,uint32(l0))
if h!=0{goto i
}
Q=Fn34278(m,g+14)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
e=Q
j: *_i32(a,uint32(l0))=e
if e==0{goto h
}
*_i32(a,uint32(e))=g+10
S= *_i32(a,uint32(d)+12)
s=e
t=S
k:n=s+4
f=t+1
if f<=0{goto c
}
u=f&7
if u==0{goto l
}
o=l
p=n
v=u
m:T=int32(*_u8(a,uint32(o)))
*_u16(a,uint32(p))=uint16(T)
w=p+2
x=1
y=o+x
z=v-x
if z!=0{o=y
p=w
v=z
goto m
}
A=y
B=w
C=f& -8
n:if uint32(f)<8{goto c
}
b=A
c=B
D=C+8
o:U=int32(*_u8(a,uint32(b)))
*_u16(a,uint32(c))=uint16(U)
E=2
V=int32(*_u8(a,uint32(b+1)))
*_u16(a,uint32(c+E))=uint16(V)
F=4
W=int32(*_u8(a,uint32(b+E)))
*_u16(a,uint32(c+F))=uint16(W)
G=6
X=int32(*_u8(a,uint32(b+3)))
*_u16(a,uint32(c+G))=uint16(X)
i=8
Y=int32(*_u8(a,uint32(b+F)))
*_u16(a,uint32(c+i))=uint16(Y)
Z=int32(*_u8(a,uint32(b+5)))
*_u16(a,uint32(c+10))=uint16(Z)
aa=int32(*_u8(a,uint32(b+G)))
*_u16(a,uint32(c+12))=uint16(aa)
ab=int32(*_u8(a,uint32(b+7)))
*_u16(a,uint32(c+14))=uint16(ab)
H=D-i
if i<H{b=b+i
c=c+16
D=H
goto o
}
c:j=n
goto a
b:return 0
i:N= *_i32(a,uint32(h))
if g+2<=N{s=h
t=r
goto k
}
O=Fn34279(m,h,g+14)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
e=O
goto j
l:A=l
B=n
C=f
goto n
f:ac= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l1))=ac
goto g
}
func Fn35274(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,u,d,h,l,v,e,i,j,k,n,f,w,o,g,x int32
var p,q,r,s,t,a int32
c=0
if l0==c{a=c
goto a
}
if l1< -1{a=c
goto a
}
if l2==0{a=c
goto a
}
if l3< -1{a=c
goto a
}
if l1<0{goto c
}
d=l1
d:if l3<0{goto e
}
e=l3
f:if d<e{goto g
}
i=e
h:if 0<i{goto i
}
j:a=d-e
a:return a
c:u=Fn37997(m,l0)
b=m.M
d=u
goto d
e:h=0
k:l=h+2
v=int32(*(*uint16)(unsafe.Add(b,uint32(l2+h))))
if v!=0{h=l
goto k
}
e=(l-2)>>1
goto f
g:i=d
goto h
i:j=l0
k=l2
n=i+1
l:f=int32(*(*int8)(unsafe.Add(b,uint32(j))))
if 0<=f{goto m
}
n:o= -1
o:g=int32(*(*uint16)(unsafe.Add(b,uint32(k))))
if uint32(g)<=127{goto p
}
b:p= -2
q:q=o-p
if q!=0{a=q
goto a
}
r=1
s=2
t=n-r
if s<=t{j=j+r
k=k+s
n=t
goto l
}
goto j
m:w= *(*int32)(unsafe.Add(b,uint32(int32(uint32(f)>>3)&536870908)+uint32(_consts[197])))
if int32(uint32(w)>>(uint(f)%32))&1!=0{o=f
goto o
}
goto n
p:x= *(*int32)(unsafe.Add(b,uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[197])))
if int32(uint32(x)>>(uint(g)%32))&1!=0{p=g
goto q
}
goto b
goto b
}
func Fn35351(m*base.Module,l0 int32,l1 int32)int32{var a int32
if l0<l1{a=l0
}else{a=l1
}
return a
}
func Fn35486(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,e,b,g,n,h,o,i,p,f,q,j,r,k,d int32
c=l1+1
l= *_i32(a,uint32(l0)+8)
e=int32(*_i16(a,uint32(l0)+4))
if e<0{goto d
}
b=e>>5
e:if b<=c{goto c
}
if uint32(b)<=uint32(l1){goto c
}
g=1
n= *_i32(a,uint32(l0)+16)
if e&2!=0{goto f
}
h=n
g:o=int32(*_u16(a,uint32(l1<<(uint(g)%32)+h)))
if o==91{d=g
goto a
}
c:if b<l1+5{goto b
}
if uint32(b)<=uint32(l1){goto b
}
i=0
p= *_i32(a,uint32(l0)+16)
if e&2!=0{goto h
}
f=p
i:q=int32(*_u16(a,uint32(f+l1<<1)))
switch q-91{case 0:goto j
case 1:goto k
default:d=i
}
a:return d
d:b=l
goto e
f:h=l0+6
goto g
k:if uint32(b)<=uint32(c){d=i
goto a
}
k=int32(*_u16(a,uint32(f+c<<1)))
d=base.B2i32(k&65503==80)|base.B2i32(k==78)
goto a
b:return 0
j:if uint32(b)<=uint32(c){goto b
}
j=1
r=int32(*_u16(a,uint32(f+c<<(uint(j)%32))))
if r==58{d=j
goto a
}
goto b
h:f=l0+6
goto i
}
func Fn35550(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,x,j,h,y,k,c,l,n,i,o,p,z,d,q,r int32
var s,e,A,t,f,B,u,v,b,w int32
g=l1
x= *_i32(a,uint32(l0)+16)
j=int32(*_u16(a,uint32(l0)+4))
if j&2!=0{goto b
}
h=x
c:y= *_i32(a,uint32(l0)+8)
k=base.I32_extend16_s(j)
if k<0{goto d
}
c=k>>5
e:if l2<c{goto f
}
l=c
g:n=0
if n<=l2{goto h
}
i=n
i:o=h+i<<1
p=0
z=m.G0
d=z-16
m.G0=d
*_u16(a,uint32(d)+14)=uint16(g)
q=c-i
if l3<q{goto j
}
r=q
k:s=0
if s<=l3{goto l
}
e=s
m:if e<=0{b=p
goto a
}
if g&63488==55296{goto n
}
t=e<<1
f=o
o:B=int32(*_u16(a,uint32(f)))
if g==B{goto p
}
u=2
v=t-u
if v!=0{t=v
f=f+u
goto o
}
b=p
a:m.G0=d+16
if b!=0{goto q
}
w= -1
r:return w
b:h=l0+6
goto c
d:c=y
goto e
f:l=l2
goto g
h:i=l
goto i
j:r=l3
goto k
l:e=r
goto m
n:A=Fn35764(m,o,e,d+14,1)
a=m.M
b=A
goto a
p:b=f
goto a
q:w=(b-h)>>1
goto r
}
func Fn35659(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,y,d,r,z,A,n,B,C,k,g,s,t,o,u,D int32
var E,b,h,F,G,H,I,J,p,K,e,f,c,L,N,l int32
var v,O,P,Q,w,i,j,x int32
_=z
q=0
y=m.G0
d=y-128
m.G0=d
r=d+16
base.MemoryFill(m,r,q,int32(112))
z=Fn35660(m,l0,l1,r,l3)
a=m.M
A=m.ExcPending
if A!=0{goto d
}
n=0
if l3==n{c=n
goto c
}
B= *_i32(a,uint32(l3))
if 0<B{c=n
goto c
}
C= *_i32(a,uint32(d)+20)
k=C+20
g= *_i32(a,uint32(d)+104)
s=d+12
t=0
if g&-268435456==1610612736{goto e
}
if 268435455<uint32(g){e=t
f=t
goto a
}
if g!=0{goto f
}
p=26272368
g:K= *_i32(a,uint32(p))
e=p+4
f=K
a:if s!=0{goto h
}
i:if e!=0{c=e
goto c
}
*_i32(a,uint32(l3))=17
c=0
c:Fn35641(m,d+16)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
N= *_i32(a,uint32(l3))
if N<=0{goto j
}
x=q
k:m.G0=d+128
return x
d:return 0
e:o=g&268435455
u= *_i32(a,uint32(k)+28)
if o<u{goto l
}
E= *_i32(a,uint32(k)+8)
b=E+(o-u)<<1
m:h=int32(*_u16(a,uint32(b)))
if h&64512!=56320{goto n
}
if uint32(h)<=57326{goto o
}
if uint32(h)<=57342{goto p
}
H=int32(*_u16(a,uint32(b)+4))
I=int32(*_u16(a,uint32(b)+2))
e=b+6
f=H|I<<16
goto a
l:D= *_i32(a,uint32(k)+24)
b=D+o<<1
goto m
n:F=Fn35766(m,b)
a=m.M
e=b
f=F
goto a
o:e=b+2
f=h&1023
goto a
p:G=int32(*_u16(a,uint32(b)+2))
e=b+4
f=G|h<<16+537985024
goto a
f:J= *_i32(a,uint32(k)+4)
p=J+g<<2
goto g
h: *_i32(a,uint32(s))=f
goto i
j:l=3
v= *_i32(a,uint32(d)+12)
if v!=l{goto q
}
O=int32(*_u16(a,uint32(c)))
if O!=8709{i=c
j=l
goto b
}
P=int32(*_u16(a,uint32(c)+2))
if P!=8709{i=c
j=l
goto b
}
Q=int32(*_u16(a,uint32(c)+4))
if Q!=8709{i=c
j=l
goto b
}
*_i32(a,uint32(l3))=2
w=0
i=w
j=w
b:if l2!=0{goto r
}
s:x=i
goto k
q:i=c
j=v
goto b
r: *_i32(a,uint32(l2))=j
goto s
}
func Fn35868(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b int32
if uint32(l0)<=31{c= *_i32(a,uint32(l0<<2)+uint32(_consts[25]))
return c
}
if uint32(l0+128)<=8{d= *_i32(a,uint32(l0<<2)+uint32(_consts[26]))
return d
}
if uint32(l0-65536)<=34{e= *_i32(a,uint32(l0<<2)+uint32(_consts[27]))
return e
}
if uint32(l0-65792)<=32{f= *_i32(a,uint32(l0<<2)+uint32(_consts[28]))
return f
}
if uint32(l0-66048)<=13{g= *_i32(a,uint32(l0<<2)+uint32(_consts[29]))
return g
}
if uint32(l0-66304)<=21{h= *_i32(a,uint32(l0<<2)+uint32(_consts[30]))
return h
}
if uint32(l0-66560)<=8{i= *_i32(a,uint32(l0<<2)+uint32(_consts[31]))
return i
}
if l0&-2==66816{j= *_i32(a,uint32(l0<<2)+uint32(_consts[32]))
b=j
}else{b=9160398
}
return b
}
func Fn35879(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,p,q,r,e,b,f,g,s,i,c,t,h,u,d,v int32
var w,j,k,l,n,x int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
r= *_i32(a,uint32(l2))
if r<=0{goto e
}
f:v= *_i32(a,uint32(l0)+16)
m.T0[v].(func(*base.Module,int32))(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
g:x=m.G0
m.G0=x+32
return
d:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(l0)+4)=n
*_i32(a,uint32(l+k<<2))=l1
goto g
h: *_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+12)=h
j= *_i32(a,uint32(l0)+4)
k=j
l=h
n=j+1
goto c
e:e=1
b= *_i32(a,uint32(l0)+4)
if b< -1{d=e
goto a
}
f=b+1
g= *_i32(a,uint32(l0)+8)
if b<g{goto i
}
if 1073741823<g{d=e
goto a
}
i=g<<1
if f<i{goto j
}
c=f
k:if 536870911<uint32(c){d=e
goto a
}
t= *_i32(a,uint32(l0)+12)
h=Fn34279(m,t,c<<2)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if h!=0{goto h
}
d=7
a: *_i32(a,uint32(l2))=d
goto f
i:s= *_i32(a,uint32(l0)+12)
k=b
l=s
n=f
goto c
j:c=i
goto k
b:return
}
func Fn35887(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,p,q,r,b,d,s,j,e,f,t,k,u,v,w,x int32
var l,y,n,z,g,h,A,o,c int32
i=0
p=m.G0
q=m.G4
if p-q<65536{goto b
}
r=m.G0
b=r-16
m.G0=b
d= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l0)+20)
if s!=0{goto c
}
n= -1
if d<=0{c=n
goto a
}
z= *_i32(a,uint32(l0)+12)
g=z
h=i
d:A= *_i32(a,uint32(g))
if A==l1{goto e
}
o=h+1
if d!=o{g=g+4
h=o
goto d
}
c=n
a:m.G0=b+16
return c
b:base.Wasm_trap_unreachable()
for{}
c:j= -1
if d<=0{c=j
goto a
}
*_i32(a,uint32(b)+12)=l1
e=0
f=i
f:t= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(t+e))
*_i32(a,uint32(b)+8)=k
u= *_i32(a,uint32(l0)+20)
v= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=k
w=m.T0[u].(func(*base.Module,int32,int32)int32)(m,b+4,b)
a=m.M
x=m.ExcPending
if x!=0{goto g
}
if w!=0{goto h
}
l=f+1
y= *_i32(a,uint32(l0)+4)
if l<y{e=e+4
f=l
goto f
}
c=j
goto a
g:return 0
h:c=f
goto a
e:c=h
goto a
}
func Fn35889(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,j,b,k,d,u,v,f,w,x,l,y,z,n,A int32
var B,o,g,p,q,h,i,r,C,D,s,t int32
e=0
c= *_i32(a,uint32(l0)+4)
if c<=e{goto a
}
j=c&3
if 4<=uint32(c){goto b
}
p=l1
q=e
c:h=p
i=q<<2
r=j
d:C= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(C+i))
*_i32(a,uint32(h))=D
s=4
t=r-1
if t!=0{h=h+s
i=i+s
r=t
goto d
}
a:return
b:b=0
k=e
e:d=l1+b
u= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(u+b))
*_i32(a,uint32(d))=v
f=4
w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(w+b+f))
*_i32(a,uint32(d+f))=x
l=8
y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(y+b+l))
*_i32(a,uint32(d+l))=z
n=12
A= *_i32(a,uint32(l0)+12)
B= *_i32(a,uint32(A+b+n))
*_i32(a,uint32(d+n))=B
o=b+16
g=k+f
if c&2147483644!=g{b=o
k=g
goto e
}
if j==0{goto a
}
p=l1+o
q=g
goto c
}
func Fn36068(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,c,j,d,b,k,e,f,l,n,o,g,p,h,q,r int32
var s int32
i=m.G0
c=i-16
m.G0=c
if l0!=0{goto b
}
Fn37790(m,9260470,9125207,109,8889757)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560245,9125207,111,8889757)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9260748,9125207,110,8889757)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:if l1==0{goto d
}
j=int32(*_u16(a,uint32(l0)))
if j!=2{goto c
}
d= *_i32(a,uint32(l0)+32)
if d!=0{goto e
}
b=l0+24
f:k= *_i32(a,uint32(l0)+28)
if d!=0{goto g
}
e=24
h:f= *_i32(a,uint32(l0+e))
if uint32(k-f)<uint32(l2){goto i
}
g=f
j:if l2!=0{goto k
}
l:p= *_i32(a,uint32(b))
*_i32(a,uint32(b))=p+l2
h=l2
m:m.G0=c+16
return h
e:b=l0+32
goto f
g:e=32
goto h
i:l=Fn36069(m,l0,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{h= -1
goto m
}
o= *_i32(a,uint32(b))
g=o
goto j
a:return 0
k:base.MemoryCopy(m,g,l1,l2)
goto l
}
func Fn36073(m*base.Module,l0 int32)int32{a:=m.M
var e,f,b,g,c,h,i,j,k,l int32
var n,d,o,p,q int64
if l0!=0{goto c
}
Fn37790(m,9260470,9125207,303,8688294)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9560166,9125207,312,8688294)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn37790(m,9560245,9125207,304,8688294)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:e=int32(*_u16(a,uint32(l0)))
if e!=2{goto e
}
f=int32(*_u16(a,uint32(l0)+2))
b=Fn36088(m,44)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto f
}
b:return b
a:return 0
f: *_i32(a,uint32(b)+8)= -1
c=2
*_u16(a,uint32(b))=uint16(c)
*_u16(a,uint32(b)+2)=uint16(f)
h= *(*int32)(unsafe.Add(a,_consts[200]))
*_i32(a,uint32(b)+4)=h
n= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=n
d= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=d
i= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+40)=i
o= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=o
p= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=p
q= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=q
if base.I32_wrap_i64(d)&65535!=c{goto d
}
goto b
goto b
}
func Fn36093(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,c,k,l,e,n,o,b,p,f,q,g,d,r,s,h int32
var t,u,v,w,x,i int32
var y int64
j=m.G0
c=j-16
m.G0=c
if l1==0{goto e
}
if l0!=0{b=c+8
goto b
}
e=Fn38022(m,8)
a=m.M
if e!=0{b=e
goto b
}
n=Fn36077(m)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
*_i32(a,uint32(n))=2
a:m.G0=c+16
return
e:k=Fn36077(m)
a=m.M
l=m.ExcPending
if l==0{*_i32(a,uint32(k))=1
goto a
}
c:return
b:p= *_i32(a,uint32(l1)+4)
if p==0{goto f
}
q= *_i32(a,uint32(l1))
g=q+1
if g!=0{goto g
}
h: *_i32(a,uint32(b)+4)=0
if l0!=0{goto a
}
Fn38023(m,b)
a=m.M
goto a
d: *_i32(a,uint32(b))=i
if l0==0{goto a
}
y= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=y
goto a
f:f=0
*_i32(a,uint32(b)+4)=f
i=f
goto d
i: *_i32(a,uint32(b)+4)=d
h= *_i32(a,uint32(l1))
if h!=0{goto j
}
k:u= *_i32(a,uint32(b)+4)
v= *_i32(a,uint32(l1))
w=0
*_u8(a,uint32(u+v))=uint8(w)
x= *_i32(a,uint32(l1))
i=x
goto d
g:d=Fn38022(m,g)
a=m.M
if d!=0{goto i
}
r=Fn36077(m)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
*_i32(a,uint32(r))=2
goto h
j:t= *_i32(a,uint32(l1)+4)
base.MemoryCopy(m,d,t,h)
goto k
}
func Fn36120(m*base.Module,l0 int32)int32{a:=m.M
var f,d,g,j,k,b,l,n,y,z,A,B,C,D,E,F int32
var c,h,o,p,q,r,s,t,i,u,G,v,w,x,e int32
f=0
d= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+4)
if uint32(g)<=uint32(d){e=f
goto a
}
j=g-d
k=j&7
if uint32(d-g)<=4294967288{goto b
}
r=d
s=f
c:t=k
i=r
u=s
d:G=int32(*_u8(a,uint32(i)))
v=G+u*997
w=1
x=t-w
if x!=0{t=x
i=i+w
u=v
goto d
}
e=v
a:return int32(uint32(e)>>5)+e
b:b=d
l=f
n=j& -8
e:y=int32(*_u8(a,uint32(b+7)))
z=int32(*_u8(a,uint32(b+6)))
A=int32(*_u8(a,uint32(b+5)))
B=int32(*_u8(a,uint32(b+4)))
C=int32(*_u8(a,uint32(b+3)))
D=int32(*_u8(a,uint32(b+2)))
E=int32(*_u8(a,uint32(b+1)))
F=int32(*_u8(a,uint32(b)))
c=997
h=y+(z+(A+(B+(C+(D+(E+(F+l*c)*c)*c)*c)*c)*c)*c)*c
o=8
p=b+o
q=n-o
if q!=0{b=p
l=h
n=q
goto e
}
if k==0{e=h
goto a
}
r=p
s=h
goto c
}
func Fn36203(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,u,v,k,w,l,n,o,p,e,f,g,q,r,s,h int32
var x,b,i,j,y,z,c,A,t int32
_=x
d=0
u= *_i32(a,uint32(l0)+12)
if 1<u{goto b
}
v= *_i32(a,uint32(l0)+24)
k=m.T0[v].(func(*base.Module,int32)int32)(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
if k<0{t=d
goto d
}
if 255<uint32(l1){goto b
}
if uint32(k)<2{goto e
}
b:l= *_i32(a,uint32(l2)+48)
if l==0{goto f
}
n= *_i32(a,uint32(l))
o=n+4
p=0
e= *_i32(a,uint32(n))
if e!=0{goto g
}
j=p
h:if uint32(e)<=uint32(j){c=d
goto a
}
y= *_i32(a,uint32(o+j<<3))
c=base.B2i32(uint32(y)<=uint32(l1))
a:A= *_i32(a,uint32(l2)+12)
t=A&1^c
d:return t
e:z= *_i32(a,uint32(l2+int32(uint32(l1)>>3)&536870908)+16)
c=int32(uint32(z)>>(uint(l1)%32))&1
goto a
c:return 0
f:c=d
goto a
g:f=p
g=e
i:q=f+g
r=1
s=int32(uint32(q)>>(uint(r)%32))
h= *_i32(a,uint32(o+(q<<2|4)))
x=base.B2i32(uint32(h)<uint32(l1))
if uint32(h)<uint32(l1){goto j
}
b=f
k:if uint32(h)<uint32(l1){goto l
}
i=s
m:if uint32(b)<uint32(i){f=b
g=i
goto i
}
j=b
goto h
j:b=s+r
goto k
l:i=g
goto m
}
func Fn36480(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,e,p,f,b,g,q,I,h,i,J,j,c,k,r,K int32
var L,s,N,d,l,O,t,u,v,w,P,Q,x,R,y,z int32
var A,B,C,D,S,E,T,F,n,U,V,W,o,X,G,Y int32
_,_=J,Q
H= *_i32(a,uint32(l0)+4)
switch H{case 0:if l0==0{s=0
}else{L= *_i32(a,uint32(l0)+36)
s=L
}
N=base.I32_rem_u_s(l1,s)
return N
case 1,2,4,5:e= *_i32(a,uint32(l0)+480)
p= *_i32(a,uint32(l0)+464)
f=e+p<<3
if p!=0{b=e
g=f
for{q=3
I=base.I32_div_s((g-b)>>(uint(q)%32),int32(2))
h=b+I<<(uint(q)%32)
i= *_i32(a,uint32(h)+4)
J=base.B2i32(uint32(i)<uint32(l1))
if uint32(i)<uint32(l1){j=h+8
}else{j=b
}
if uint32(i)<uint32(l1){c=g
}else{c=h
}
if uint32(j)<uint32(c){b=j
g=c
continue
}
break
break
}
k=c
}else{k=f
}
if k==f{r=e
}else{r=k
}
K= *_i32(a,uint32(r))
return K
case 3:d= *(*int32)(unsafe.Add(a,_consts[201]))
l= *(*int32)(unsafe.Add(a,_consts[202]))
if l==0{O= *_i32(a,uint32(d))
t=(O*1103515245+12345)&2147483647
*_i32(a,uint32(d))=t
D=t
}else{u= *(*int32)(unsafe.Add(a,_consts[203]))
v=2
w=d+u<<(uint(v)%32)
P= *_i32(a,uint32(w))
Q=28255520
x= *(*int32)(unsafe.Add(a,_consts[204]))
R= *_i32(a,uint32(d+x<<(uint(v)%32)))
y=P+R
*_i32(a,uint32(w))=y
z=x+1
if z!=l{A=z
}else{A=0
}
*(*int32)(unsafe.Add(a,_consts[204]))=A
B=u+1
if l!=B{C=B
}else{C=0
}
*(*int32)(unsafe.Add(a,_consts[203]))=C
D=int32(uint32(y)>>1)
}
if l0==0{E=0
}else{S= *_i32(a,uint32(l0)+36)
E=S
}
T=base.I32_rem_u_s(D,E)
return T
case 6:F=0
if l0==F{o=F
}else{n= *_i32(a,uint32(l0)+488)
if n!=0{U= *_i32(a,uint32(n)+4)
V= *_i32(a,uint32(n+(U-1)&l1<<3)+12)
o=V
}else{W= *_i32(a,uint32(l0)+36)
o=(W-1)&l1
}
}
return o
default:if l0==0{G=0
}else{X= *_i32(a,uint32(l0)+36)
G=X
}
Y=base.I32_rem_u_s(l1,G)
return Y
}
}
func Fn36506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,l,n,e,o,p,q,b,f,g,r,s,t,u,c,h int32
var v,i,j,w,x,k int32
d=0
if l3==d{goto c
}
if l2!=0{goto d
}
e=0
e:if e==0{goto f
}
q=int32(*_u8(a,uint32(l0)+1))
b=d
g:f=b<<2
g= *_i32(a,uint32(l2+f))
if uint32(g-251)<=4294967045{goto h
}
t=int32(*_u8(a,uint32(l0)+2))
if base.B2i32(t&8==0)|int32(uint32(q&2)>>1)!=0{goto a
}
u= *_i32(a,uint32(l1+f))
c=u
h=g
i:v=int32(*_i8(a,uint32(c)))
if uint32(v-33)<94{goto j
}
w=Fn36456(m,l0,33,9400047,9454774,35)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
return w
c:l=Fn36456(m,l0,38,9381292,8698529,33)
a=m.M
n=m.ExcPending
if n==0{return l
}
b:return 0
d:e=l1
goto e
f:o=Fn36456(m,l0,33,9421976,9456646,39)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
return o
k:return 0
h:r=Fn36456(m,l0,33,9386141,9467040,26)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
return r
a:k=b+1
if k!=l3{b=k
goto g
}
goto k
j:i=1
j=h-i
if j!=0{c=c+i
h=j
goto i
}
goto a
goto a
}
func Fn36570(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var c,a,e,b int32
c=4
if l0==0{b=c
goto b
}
switch l1{case 0:goto c
case 1:a=23351
goto a
case 2:goto d
case 3:goto e
case 4:goto f
case 5:goto g
case 6:goto h
case 7:goto i
case 8:goto j
case 9:goto k
case 10:goto l
case 11:b=c
goto b
case 12:goto m
default:}
n:e=0
*(*int32)(unsafe.Add(d,uint32(l0)+4))=e
b=e
b:return b
a: *(*int32)(unsafe.Add(d,uint32(l0)))=a
goto n
d:a=23361
goto a
m: *(*int32)(unsafe.Add(d,uint32(l0)))=23360
return 3
c:a=23360
goto a
k:a=23359
goto a
j:a=23358
goto a
l:a=23357
goto a
i:a=23356
goto a
h:a=23355
goto a
g:a=23354
goto a
f:b=c
goto b
e:b=c
goto b
}
func Fn36628(m*base.Module,l0 int32){a:=m.M
var f,k,l,n,b,o,c,g,h,d,p,q,r,s,t,u int32
var i,v,j,w,x,e,y,z int32
_=s
f=0
k=m.G0
l=m.G4
if k-l<65536{goto b
}
n=m.G0
b=n-16
m.G0=b
if l0==0{goto a
}
if l0==27958992{goto a
}
o= *_i32(a,uint32(l0)+120)
if 0<o{goto c
}
d:x= *_i32(a,uint32(l0)+116)
Fn38023(m,x)
a=m.M
e:e= *_i32(a,uint32(l0)+144)
if e!=0{goto f
}
z= *_i32(a,uint32(l0)+12)
Fn38023(m,z)
a=m.M
Fn38023(m,l0)
a=m.M
a:m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
c:c=f
g=f
g:h= *_i32(a,uint32(l0)+116)
d=h+c
p=int32(*_u8(a,uint32(d+16)))
if p==1{goto h
}
i=h
i:v= *_i32(a,uint32(i+c+4))
Fn38023(m,v)
a=m.M
j=g+1
w= *_i32(a,uint32(l0)+120)
if j<w{c=c+20
g=j
goto g
}
goto d
h: *_i32(a,uint32(b)+12)=l0
q= *_i32(a,uint32(d+8))
r= *_i32(a,uint32(d))
s=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,5,b+12,q)
a=m.M
t=m.ExcPending
if t==0{u= *_i32(a,uint32(l0)+116)
i=u
goto i
}
return
f:y= *_i32(a,uint32(e))
*_i32(a,uint32(l0)+144)=y
Fn38023(m,e)
a=m.M
goto e
}
func Fn36743(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,g,h,i,j,k,l,b,u,n,f,o,p,q,r int32
var s,t,c int32
d=0
if l0==d{c=d
goto a
}
e= *_i32(a,uint32(l0)+8)
if e==0{c=d
goto a
}
g= *_i32(a,uint32(l0)+4)
if uint32(g^2147483647)<=uint32(l1){goto b
}
j=1
k=l1+g+j
if uint32(k)<=uint32(e){c=j
goto a
}
l=e
c:b=l<<1
if uint32(b)<uint32(k){l=b
goto c
}
u= *_i32(a,uint32(l0))
n=2147483647
if uint32(n)<=uint32(b){goto d
}
f=b
e:o=Fn38025(m,u,f)
a=m.M
if o!=0{goto f
}
p= *_i32(a,uint32(l0))
if p!=26626304{goto g
}
h:q=0
*_i32(a,uint32(l0)+4)=q
*_i32(a,uint32(l0))=26626304
r=q
i:s=r
t=0
j: *_i32(a,uint32(l0)+8)=s
c=t
a:return c
b:h= *_i32(a,uint32(l0))
if h!=26626304{goto k
}
l:i=0
*_i32(a,uint32(l0)+4)=i
*_i32(a,uint32(l0))=26626304
r=i
goto i
k:Fn38023(m,h)
a=m.M
goto l
d:f=n
goto e
f: *_i32(a,uint32(l0))=o
s=f
t=1
goto j
g:Fn38023(m,p)
a=m.M
goto h
}
func Fn36799(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var b,i,j,c,g,h,k,f,d,a int32
b=0
switch l1-1{case 0:goto f
case 1:goto c
case 2:goto d
case 3:goto g
default:a=b
}
a:return a
b:a=base.B2i32(uint32(d&255)<245)
goto a
e:if base.I32_extend8_s(f)< -62{a=b
goto a
}
d=f
goto b
f:k=int32(*(*uint8)(unsafe.Add(e,uint32(l0))))
f=k
goto e
c:c=int32(*(*int8)(unsafe.Add(e,uint32(l0)+1)))
g=int32(*(*uint8)(unsafe.Add(e,uint32(l0))))
switch g-224{case 0:goto h
default:case 13:goto i
case 16:goto j
case 20:goto k
}
if c<= -65{f=g
goto e
}
a=b
goto a
d:j=int32(*(*int8)(unsafe.Add(e,uint32(l0)+2)))
if-65<j{a=b
goto a
}
goto c
g:i=int32(*(*int8)(unsafe.Add(e,uint32(l0)+3)))
if-65<i{a=b
goto a
}
goto d
k:if-113<c{a=b
goto a
}
d=244
goto b
j:if uint32((c- -64)&255)<208{a=b
goto a
}
d=240
goto b
i:if-97<c{a=b
goto a
}
d=237
goto b
h:h=224
if uint32(h)<=uint32((c- -64)&255){d=h
goto b
}
a=b
goto a
}
func Fn36923(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,k,c,b,u,d,v,w,l,n,x,y,z,o,p,A int32
var B,C,q,r,D,E,F,g,h,e,i,s,G,H,I,j int32
var t int32
f=0
if l3==f{goto a
}
k=l3&3
if 4<=uint32(l3){goto b
}
h=f
c:e=l0+(l2+h)
i=l1+h
s=k
d:G=int32(*_u8(a,uint32(e)))
H=int32(*_u8(a,uint32(i)))
I=G^H
*_u8(a,uint32(e))=uint8(I)
j=1
t=s-j
if t!=0{e=e+j
i=i+j
s=t
goto d
}
a:return
b:c=f
e:b=c+(l0+l2)
u=int32(*_u8(a,uint32(b)))
d=l1+c
v=int32(*_u8(a,uint32(d)))
w=u^v
*_u8(a,uint32(b))=uint8(w)
l=1
n=b+l
x=int32(*_u8(a,uint32(n)))
y=int32(*_u8(a,uint32(d+l)))
z=x^y
*_u8(a,uint32(n))=uint8(z)
o=2
p=b+o
A=int32(*_u8(a,uint32(p)))
B=int32(*_u8(a,uint32(d+o)))
C=A^B
*_u8(a,uint32(p))=uint8(C)
q=3
r=b+q
D=int32(*_u8(a,uint32(r)))
E=int32(*_u8(a,uint32(d+q)))
F=D^E
*_u8(a,uint32(r))=uint8(F)
g=c+4
if l3&-4!=g{c=g
goto e
}
if k==0{goto a
}
h=g
goto c
}
func Fn36963(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var h,b,d,f,i,j,k,e,c,q,r,s,t,u,l,g int32
var n,o,p int64
h=m.G0
b=h+ -64
m.G0=b
d=Fn37997(m,l0)
a=m.M
if base.B2i32(uint32(d)<128)&base.B2i32(uint64(l1)<=4294967295)==0{goto d
}
f=0
*_i32(a,uint32(b)+60)=f
n=0
*_i64(a,uint32(b)+52)=n
*_i64(a,uint32(b)+44)=n
i=1
if d==f{e=f
goto b
}
o=base.I64_extend_i32_u(d)*base.I64_extend_i32_u(i)
j=base.I32_wrap_i64(o)
if uint32(d|i)<65536{e=j
goto b
}
if base.I32_wrap_i64(int64(uint64(o)>>32))!=0{goto e
}
k=j
f:e=k
b:c=Fn38022(m,e)
a=m.M
if c==0{goto a
}
q=int32(*_u8(a,uint32(c-4)))
if q&3==0{goto a
}
if e==0{goto a
}
base.MemoryFill(m,c,int32(0),e)
a:if c==0{goto g
}
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+24)=d
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b)+16)=d
p=0
*_i64(a,uint32(b)+28)=p
*_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b)+36)=p
r=Fn36957(m,h+-60,l0,l3)
a=m.M
s=m.ExcPending
if s!=0{goto h
}
if r!=0{goto i
}
t= *_i32(a,uint32(b)+44)
u= *_i32(a,uint32(b)+48)
l=base.B2i32(t!=base.I32_wrap_i64(l1))|base.B2i32(u!=int32(uint32(l2)>>10))
j:Fn38023(m,c)
a=m.M
g=l
c:m.G0=b- -64
return g
d: *(*int32)(unsafe.Add(a,_consts[50]))=28
g= -1
goto c
e:k= -1
goto f
g:g= -1
goto c
h:return 0
i: *(*int32)(unsafe.Add(a,_consts[50]))=28
l= -1
goto j
}
func Fn37143(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,c,l,n,o,p,d,q,e,r,b,s int32
var t,f,u,v,w,x,y,z int32
g=m.G0
h=m.G4
if g-h<65536{goto e
}
i=m.G0
m.G0=i-32
if l1!=0{goto f
}
b:z=m.G0
m.G0=z+32
return
e:base.Wasm_trap_unreachable()
for{}
f:if l0==0{goto c
}
j= *_i32(a,uint32(l0)+236)
k= *_i32(a,uint32(j)+4)
if 39<k{goto c
}
c= *_i32(a,uint32(l1))
if c!=0{goto g
}
h:d= *_i32(a,uint32(l1)+12)
if d!=0{goto i
}
j:e= *_i32(a,uint32(l1)+64)
if e!=0{goto k
}
l: *_i32(a,uint32(l1)+36)=0
b= *_i32(a,uint32(l0)+236)
s= *_i32(a,uint32(b))
*_i32(a,uint32(b))=l1
*_i32(a,uint32(l1)+24)=s
t= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=t+1
goto b
c:f= *_i32(a,uint32(l1))
if f!=0{goto m
}
d:Fn15366(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
g:Fn37158(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1))
o= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[o].(func(*base.Module,int32))(m,n)
a=m.M
p=m.ExcPending
if p==0{*_i32(a,uint32(l1))=0
goto h
}
a:return
i:Fn15364(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i64(a,uint32(l1)+12)=0
goto j
k:Fn15506(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l1)+64)=0
goto l
m:Fn37158(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1))
w= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[w].(func(*base.Module,int32))(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
goto d
}
func Fn37544(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,g,e,d,f,h,o,i,p,q,r,b,s,t int32
var j,u int32
var c,v int64
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
g= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(l2)+8)
if g==e{b=e
goto a
}
if g==0{b=e
goto a
}
d=l0+16
f= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+24)
if h!=0{goto f
}
if l1==0{goto b
}
i= *_i32(a,uint32(l1)+4)
if i==0{goto b
}
p= *_i32(a,uint32(l1)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,p,f)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
d:c=0
*_i64(a,uint32(d))=c
*_i64(a,uint32(l0))=c
*_i64(a,uint32(d)+8)=c
*_i64(a,uint32(d)+16)=c
*_i64(a,uint32(d)+24)=c
*_i64(a,uint32(l0)+8)= -1
r= *_i32(a,uint32(l2)+8)
b=r
a: *_i32(a,uint32(l0)+16)=b
v= *_i64(a,uint32(l2))
*_i64(a,uint32(l0)+8)=v
if b==0{goto g
}
s=m.T0[b].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
j=s
h:u=m.G0
m.G0=u+32
return j
e:base.Wasm_trap_unreachable()
for{}
f:m.T0[h].(func(*base.Module,int32,int32))(m,f,l1)
a=m.M
o=m.ExcPending
if o==0{goto d
}
c:return 0
b:Fn38023(m,f)
a=m.M
goto d
g:j=0
goto h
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
