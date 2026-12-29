//go:build !arm64 && !amd64

package p230
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p229"
"math"
"unsafe"
)
func Fn163(m*base.Module,l0 int32){a:=m.M
var t,b,n,c,u,v,w,x,y,z,o,A,f,B,g,d int32
var C,p,D,q,h,i,E,j,F,r,k,l,s,G,H,e int32
var I,J,K int32
t=m.G0
b=t-80
m.G0=b
n= *(*int32)(unsafe.Add(a,_consts[0]))
if n==0{goto d
}
c=n
e:Fn9005(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+68)=9066992
*_i32(a,uint32(b)+64)=8466790
Fn9007(m,2,b- -64)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+52)=9401735
*_i32(a,uint32(b)+48)=8742155
Fn9007(m,2,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(c))
*_i32(a,uint32(b)+36)=x
*_i32(a,uint32(b)+32)=8743408
Fn9007(m,2,b+32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+16)=8907712
z= *(*int32)(unsafe.Add(a,_consts[1]))
if z!=0{goto f
}
o=8802553
g: *_i32(a,uint32(b)+20)=o
Fn9007(m,2,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[2]))
if f!=0{goto h
}
i:g= *(*int32)(unsafe.Add(a,_consts[3]))
if g==0{goto j
}
H=int32(*_u8(a,uint32(g)))
if H!=0{e=g
goto c
}
b:e=9320635
c: *_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=8926017
Fn9007(m,2,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn9008(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn11006(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
m.G0=b+80
return
d:c=10236884
goto e
a:return
f:o=8801832
goto g
h:B=int32(*_u8(a,uint32(f)))
if B!=0{e=f
goto c
}
goto i
j:d=Fn13251(m,28086840,8926003,14)
a=m.M
if d==0{goto b
}
C=int32(*_u8(a,uint32(d)+8))
if C!=6{goto b
}
p= *_i32(a,uint32(d))
D= *_i32(a,uint32(p)+16)
if D==0{goto b
}
q= *_i32(a,uint32(c)+4)
if q!=0{goto k
}
l:s=0
m:if s==0{goto b
}
G= *_i32(a,uint32(d))
e=G+20
goto c
k:h=0
i=q-1
n:E= *_i32(a,uint32(c)+8)
j=int32(uint32(h+i)>>1)
F= *_i32(a,uint32(E+j<<3))
r=Fn382(m,p+20,F)
a=m.M
if r<0{goto o
}
if r==0{goto p
}
k=j+1
l=i
q:if k<=l{h=k
i=l
goto n
}
goto l
o:k=h
l=j-1
goto q
p:s=1
goto m
}
func Fn228(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,e,c,o,p,q,f,r,s,t,g,h,i,u,v,w int32
var x,y,z,d,b,j,A,B,C,D,k,l,E,F,G,H int32
var I int32
var J,K int64
_=y
n=m.G0
e=16
c=n-e
m.G0=c
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(c)+4)=q
*_i32(a,uint32(c))=c+12
if p==8{goto d
}
f=0
e:r=Fn11539(m,o,f,9242667,c)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r== -1{goto a
}
t= *_i32(a,uint32(c)+12)
g= *_i32(a,uint32(t))
h=g-8
i= *_i32(a,uint32(h))
if i==0{goto f
}
w= *_i32(a,uint32(i)+212)
if w!=0{goto g
}
*_i32(a,uint32(l1)+8)=2
a:m.G0=c+16
return
d:f=l0+e
goto e
b:return
f:u= *_i32(a,uint32(g)+16)
Fn195(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
g:x= *(*int32)(unsafe.Add(a,_consts[5]))
y=Fn11547(m,l1,x)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d= *_i32(a,uint32(h))
b= *_i32(a,uint32(l1))
j=b-24
A=int32(*_u8(a,uint32(j)))
if A!=1{goto c
}
B= *_i32(a,uint32(b-20))
if B!=2{goto c
}
C= *_i32(a,uint32(b-8))
Fn11415(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
c:k=1
*_u8(a,uint32(j))=uint8(k)
l= *_i32(a,uint32(d)+216)
*_i32(a,uint32(b-20))=l
switch l-k{case 0:goto h
case 1:case 2:goto i
default:goto a
}
K=int64(*_i32(a,uint32(d)+56))
*_i64(a,uint32(b-16))=K
F= *_i32(a,uint32(d)+68)
*_i32(a,uint32(b-4))=F
G= *_i32(a,uint32(d)+60)
H=Fn11471(m,G)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*_i32(a,uint32(b-8))=H
goto a
h:J=int64(*_i32(a,uint32(d)+56))
*_i64(a,uint32(b-16))=J
goto a
i:E= *_i32(a,uint32(d)+64)
*_i32(a,uint32(b-16))=E
goto a
}
func Fn570(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,A,c,B,C,f,D,E,F,G,H,b,I,J,K,L int32
var n,e,N,O,o,k,p,l,P,q,r,s,t,u,v,Q int32
var j,w,R,S,T,U,x,V,y,z,W,X,Y,g,h,i int32
var Z,aa,ab int32
_,_=R,Z
d=0
A=m.G0
c=A-4144
m.G0=c
B=Fn493(m,l0,l1,c+48,l2,d,d,d,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{g=d
h=d
i=d
goto b
}
f=Fn17250(m,c+48,8685424)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f==0{goto e
}
G= *(*int32)(unsafe.Add(a,_consts[6]))
H= *(*int32)(unsafe.Add(a,_consts[7]))
b=Fn19112(m,f,0,G,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if b==0{goto f
}
if b==0{goto g
}
L= *_i32(a,uint32(b))
n=L
h:e=Fn19436(m,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if e!=0{goto i
}
j:if e!=0{goto k
}
Fn492(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
g=b
h=d
i=f
b:Z=Fn17198(m,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn19439(m,g)
a=m.M
ab=m.ExcPending
if ab==0{m.G0=c+4144
return h
}
a:return 0
e:Fn492(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c))=c+48
Fn10898(m,0,2,8634067,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=d
h=d
i=0
goto b
f:Fn492(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(c)+16)=c+48
Fn10898(m,0,2,8634094,c+16)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g=0
h=d
i=f
goto b
g:n= -1
goto h
i: *_i32(a,uint32(e)+20)=302
goto j
k:if b==0{goto l
}
O= *_i32(a,uint32(b))
o=O
m:if o!=0{goto c
}
n:if e==0{goto o
}
V= *_i32(a,uint32(e))
y=V
p:if y!=0{goto q
}
*_i32(a,uint32(c)+32)=c+48
z=0
Fn10898(m,z,2,8634039,c+32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn19439(m,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g=b
h=z
i=f
goto b
l:o= -1
goto m
c:k=0
if b==k{j=k
goto d
}
p= *_i32(a,uint32(b))
if p==0{j=k
goto d
}
l= *_i32(a,uint32(b)+4)
P= *_i32(a,uint32(l))
q=1
r=p-q
if r!=0{goto r
}
u=q
v=k
s: *_i32(a,uint32(b))=v
Q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=u|base.B2i32(Q!=0)
j=P
d:w= *_i32(a,uint32(j))
if w!=0{goto t
}
u:Fn17152(m,j)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if b==0{goto v
}
U= *_i32(a,uint32(b))
x=U
w:if x!=0{goto c
}
goto n
r:s=r<<2
if s!=0{goto x
}
y:t= *_i32(a,uint32(b))
u=base.B2i32(t<3)
v=t-1
goto s
x:base.MemoryCopy(m,l,l+4,s)
goto y
t:R=Fn19448(m,e,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(j))=0
goto u
v:x= -1
goto w
o:y= -1
goto p
q:g=b
h=e
i=f
goto b
}
func Fn574(m*base.Module,l0 int32)int32{a:=m.M
var o,w,d,b,x,y,g,p,z,A,e,q,B,h,C,D int32
var r,E,i,F,G,s,j,H,I,t,J,k,K,L,u,N int32
var O,l,n,v,P,Q,R,f,S,T,U,c int32
o=0
w=m.G0
d=w-16
m.G0=d
b=Fn19435(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b!=0{goto g
}
h:if b==0{c=o
goto b
}
y=int32(*_u8(a,uint32(l0)+8))
if y==7{goto i
}
j=Fn568(m,l0,d+15,5,0,8533887)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if j==0{goto j
}
I=int32(*_u8(a,uint32(d)+15))
if I==0{goto k
}
k=j
l:K=Fn19448(m,b,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<=0{u=k
goto c
}
c=b
b:m.G0=d+16
return c
a:return 0
g: *_i32(a,uint32(b)+24)=303
goto h
d:Fn492(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=b
goto b
c:Fn20024(m,u)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn492(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e:l=0
if b==l{f=l
goto f
}
n= *_i32(a,uint32(b))
if n==0{f=l
goto f
}
v=n-1
*_i32(a,uint32(b))=v
P= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=base.B2i32(P!=0)|base.B2i32(n<3)
Q= *_i32(a,uint32(b)+4)
R= *_i32(a,uint32(Q+v<<2))
f=R
f:if f!=0{goto m
}
Fn19439(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=o
goto b
i:g= *_i32(a,uint32(l0))
p= *_i32(a,uint32(g)+20)
if p==0{goto n
}
z= *_i32(a,uint32(g)+8)
A= *_i32(a,uint32(g)+16)
e=A
q=p
o:B=int32(*_u8(a,uint32(e+8)))
if B!=0{goto p
}
q:s=q-1
if s!=0{e=e+(32-z<<2&16)
q=s
goto o
}
c=b
goto b
n:c=b
goto b
p:h=Fn568(m,e,d+15,5,1,8533887)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if h==0{goto r
}
D=int32(*_u8(a,uint32(d)+15))
if D==0{goto s
}
i=h
t:F=Fn19448(m,b,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<=0{u=i
goto c
}
goto q
r:c=b
goto b
s:r=Fn20025(m,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if r==0{goto d
}
i=r
goto t
j:c=b
goto b
k:t=Fn20025(m,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if t==0{goto d
}
k=t
goto l
m:Fn20024(m,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto e
goto e
}
func Fn643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,u,f,A,l,v,w,x,c,n,o,p,B,C,j,q int32
var y,k,r,e,d,s,z,g,h,i,t int32
_=B
b=0
u=65535
*_i32(a,uint32(l4))=b
f= *_i32(a,uint32(l0))
if l2<b{goto c
}
if uint32(l1)<=uint32(f){goto c
}
A=int32(*_u8(a,uint32(f)))
switch A-43{case 0:goto g
default:c=f
n=u
o=b
p=b
case 2:goto h
}
d:B=base.B2i32(uint32(l1)<=uint32(c))
if uint32(l1)<=uint32(c){t=b
goto e
}
C=int32(*_u8(a,uint32(c)))
if 9<uint32((C-48)&255){t=b
goto e
}
if uint32(l1)<=uint32(c){e=c
d=b
goto b
}
j=c
q=b
i:y=int32(*_u8(a,uint32(j)))
if 9<uint32((y-48)&255){e=j
d=q
goto b
}
k=q*10+y-48
if uint32(k)<=uint32(n){goto j
}
*_i32(a,uint32(l4))=161
g=j+1
h=k
i=0
a: *_i32(a,uint32(l0))=g
*_i32(a,uint32(l3))=h
t=i
e:return t
f:c=w
n=u
o=x
p=b
goto d
c:w=f
x=0
goto f
h:v=1
w=f+v
x=v
goto f
g:l=1
c=f+l
n=65535-l2
o=l
p=l
goto d
b:s=1
if o==0{g=e
h=d
i=s
goto a
}
if d==0{goto k
}
if p!=0{goto l
}
if l2<d{goto m
}
g=e
h=l2-d+1
i=s
goto a
j:r=j+1
if uint32(l1)<=uint32(r){e=r
d=k
goto b
}
j=r
q=k
goto i
k: *_i32(a,uint32(l4))=126
z=0
g=e
h=z
i=z
goto a
l:g=e
h=l2+d
i=s
goto a
m: *_i32(a,uint32(l4))=115
g=e
h=d
i=0
goto a
}
func Fn1171(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,b,n,d,o,c,p,f,q,g,r,s,t,u,h,v int32
var i,w,x,e,y,z,j int32
var k int64
l=m.G0
b=l-80
m.G0=b
n= *_i32(a,uint32(l0)+160)
if n==0{goto c
}
d=1
o= *_i32(a,uint32(l0)+504)
*_i32(a,uint32(l0)+504)=o+d
*_i32(a,uint32(b)+40)=4
*_i32(a,uint32(b)+24)=776
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(l1)
*_i32(a,uint32(b)+16)=l0+504
c=Fn11462(m,(l3+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=l3
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
if l3!=0{goto d
}
e:q=0
*_u8(a,uint32(l3+f))=uint8(q)
g=4
*_i32(a,uint32(b)+72)=g
*_i64(a,uint32(b)+64)=base.I64_extend_i32_u(l3)
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=c
Fn1191(m,l0,l0+160,b,g,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(b)+8))
if s==0{e=d
goto b
}
Fn1136(m,l0,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(b)+8))
if u==4{goto f
}
i=0
Fn13876(m,i,9276768,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn13803(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=d
b:Fn13803(m,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13803(m,b+48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j=e
g:m.G0=b+80
return j
c:j=1
goto g
a:return 0
d:base.MemoryCopy(m,f,l2,l3)
goto e
f:k= *_i64(a,uint32(b))
if uint64(k)<=1{goto h
}
h=0
Fn13876(m,h,9276768,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=d
goto b
h:e=base.I32_wrap_i64(k)
goto b
}
func Fn1208(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,b,d,A,B,o,p,C,D,E,e,F,q,r,G,H int32
var I,f,J,g,s,t,h,i,c,K,u,L,N,O,j,P int32
var Q,v,k,w,l,x,n,y,R int32
var S int64
z=m.G0
b=z-16
m.G0=b
d=28090392
A= *(*int32)(unsafe.Add(a,_consts[8]))
*(*int32)(unsafe.Add(a,_consts[9]))=A
B= *_i32(a,uint32(l0-24))
if B==0{goto a
}
o= *_i32(a,uint32(l0-12))
if o!=0{goto c
}
d:q= *_i32(a,uint32(l0-8))
if q==0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[9]))
G= *(*int32)(unsafe.Add(a,_consts[10]))
if r==G{goto e
}
f=r
f: *_i32(a,uint32(f)+8)=776
*_i32(a,uint32(f))=q
J= *(*int32)(unsafe.Add(a,_consts[9]))
*(*int32)(unsafe.Add(a,_consts[9]))=J+16
a:g=l0-52
s=b+12
if s!=0{goto g
}
t=g+24
h:h= *_i32(a,uint32(g))
*_i32(a,uint32(t))=h
if h!=0{goto i
}
i=0
j:if i!=0{goto k
}
l:y= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(l1))=y
R= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l2))=(R-y)>>4
m.G0=b+16
return 0
c:p= *(*int32)(unsafe.Add(a,_consts[9]))
C= *(*int32)(unsafe.Add(a,_consts[10]))
if p==C{goto m
}
e=p
n: *_i32(a,uint32(e)+8)=776
*_i32(a,uint32(e))=o
F= *(*int32)(unsafe.Add(a,_consts[9]))
*(*int32)(unsafe.Add(a,_consts[9]))=F+16
goto d
m:Fn13218(m,d)
a=m.M
D=m.ExcPending
if D==0{E= *(*int32)(unsafe.Add(a,_consts[9]))
e=E
goto n
}
b:return 0
e:Fn13218(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *(*int32)(unsafe.Add(a,_consts[9]))
f=I
goto f
g:t=s
goto h
i:i=h+8
goto j
k:c=i
o:K=int32(*_u8(a,uint32(c)+9))
if K!=0{goto p
}
q:v=b+12
if v!=0{goto r
}
k=g+24
s:w= *_i32(a,uint32(k))
if w==0{goto t
}
l= *_i32(a,uint32(w))
*_i32(a,uint32(k))=l
if l!=0{goto u
}
x=0
v:n=x
w:if n!=0{c=n
goto o
}
goto l
p:u= *(*int32)(unsafe.Add(a,_consts[9]))
L= *(*int32)(unsafe.Add(a,_consts[10]))
if u==L{goto x
}
j=u
y:S= *_i64(a,uint32(c))
P= *_i32(a,uint32(c)+8)
*_i32(a,uint32(j)+8)=P
*_i64(a,uint32(j))=S
Q= *(*int32)(unsafe.Add(a,_consts[9]))
*(*int32)(unsafe.Add(a,_consts[9]))=Q+16
goto q
x:Fn13218(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
O= *(*int32)(unsafe.Add(a,_consts[9]))
j=O
goto y
r:k=v
goto s
t:n=0
goto w
u:x=l+8
goto v
}
func Fn1232(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,t,k,u,v,w,l,x,y,z,n,f,b,A,o int32
var B,C,D,h,i,E,g,F,G,p,q,j,r,H,I,s int32
var J,K,e int32
var L int64
d=0
c= *_i32(a,uint32(l0))
t= *_i32(a,uint32(c)+uint32(_consts[11]))
if t!=0{e=d
goto b
}
k=l1+20
u= *_i32(a,uint32(l1)+16)
v=Fn1288(m,c,k,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=1{e=d
goto b
}
if l2!=0{goto f
}
g:f= *_i32(a,uint32(c)+28)
b=Fn11462(m,(f+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i64(a,uint32(b))=94489280513
*_i32(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=0
o=b+20
B= *_i32(a,uint32(c))
L=int64(*_u32(a,uint32(c)+24))
C=Fn11225(m,B,L,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto d
}
if f==0{j=d
goto c
}
h=o
i=f
e:E= *_i32(a,uint32(c))
g=Fn11211(m,E,h,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if g== -1{goto h
}
i:p= -1
if g==p{j=p
goto c
}
if g==0{goto d
}
q=i-g
if q!=0{h=g+h
i=q
goto e
}
r=0
j:if r== -1{goto k
}
K=0
*_u8(a,uint32(f+o))=uint8(K)
e=b
b:return e
a:return 0
f:l=l2
l:x= *_i32(a,uint32(l1)+16)
y=Fn1287(m,c,k,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=1{e=d
goto b
}
n=l-1
if n!=0{l=n
goto l
}
goto g
c:r=j
goto j
d: *(*int32)(unsafe.Add(a,_consts[12]))=65
j= -1
goto c
h:G= *(*int32)(unsafe.Add(a,_consts[12]))
if G==27{goto e
}
goto i
k:H=int32(*_u8(a,uint32(b)+4))
if H&64!=0{e=d
goto b
}
I= *_i32(a,uint32(b))
s=I-1
*_i32(a,uint32(b))=s
if s!=0{e=d
goto b
}
Fn11415(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return 0
}
func Fn1634(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,c,A,k,B,d,C,e,l,b,D,f,E,n,F,i int32
var j,o,p,q,g,r,h,s,G,t,u,H,I,J,v,w int32
var K,L,N,x,y,O,P,Q,R,S int32
z=m.G0
c=z-32
m.G0=c
A= *_i32(a,uint32(l0)+28)
if A!=1{goto e
}
e=l0+48
l=int32(*_u8(a,uint32(l0)+56))
if l==8{goto f
}
t=l
g:if t&255!=1{goto h
}
*_i32(a,uint32(l1)+8)=2
a:m.G0=c+32
return
e:k=1
Fn11502(m,k,k)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
C=m.ExcPending
if C==0{goto a
}
b:return
c:v= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(v-16))
if w==0{goto i
}
x= *_i32(a,uint32(e))
y= *_i32(a,uint32(x-16))
if y==0{goto j
}
R= *_i32(a,uint32(w))
S= *_i32(a,uint32(y))
if R==S{goto k
}
*_i32(a,uint32(l1)+8)=2
goto a
f:b= *(*int32)(unsafe.Add(a,_consts[13]))
if b==0{goto c
}
D= *_i32(a,uint32(e))
f= *_i32(a,uint32(D)+16)
if f==b{goto c
}
E=int32(*_u8(a,uint32(b)+16))
if E&1!=0{goto l
}
q=f
m:g= *_i32(a,uint32(q)+8)
r=base.B2i32(g==b)
if g==b{h=r
goto d
}
if g!=0{q=g
goto m
}
h=r
d:s=h
n:if s!=0{goto c
}
G=int32(*_u8(a,uint32(l0)+56))
t=G
goto g
l:n= *_i32(a,uint32(f)+312)
if n==0{goto o
}
F= *_i32(a,uint32(f)+328)
i=F
j=n-1
p:o= *_i32(a,uint32(i))
p=base.B2i32(o==b)
if o==b{h=p
goto d
}
if j!=0{i=i+4
j=j-1
goto p
}
h=p
goto d
o:s=0
goto n
h:u= *(*int32)(unsafe.Add(a,_consts[13]))
if u==0{goto q
}
I= *_i32(a,uint32(u)+4)
Fn11503(m,4,1,I+20,0,e)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto a
q:Fn11503(m,9,1,0,19,e)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto a
i:K= *_i32(a,uint32(v)+16)
L= *_i32(a,uint32(K)+4)
*_i32(a,uint32(c))=L
Fn13876(m,0,9202913,c)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto a
j:O= *_i32(a,uint32(x)+16)
P= *_i32(a,uint32(O)+4)
*_i32(a,uint32(c)+16)=P
Fn13876(m,0,9202913,c+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
goto a
k: *_i32(a,uint32(l1)+8)=3
goto a
}
func Fn1754(m*base.Module,l0 int32)int32{a:=m.M
var i,C,b,D,j,d,E,k,e,l,n,o,h,p,q,r int32
var s,t,u,F,v,f,G,w,H,x,I,J,K,y,L,c int32
var N,g,z,O,A,P,Q,R,B,S,T,U,V int32
i=l0-16
C= *_i32(a,uint32(l0)+16)
b=Fn1757(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=l0-24
d= *_i32(a,uint32(j))
if d!=0{goto c
}
d:k= *_i32(a,uint32(i))
if k==0{goto b
}
e= *_i32(a,uint32(k))
if e==0{goto b
}
l= *_i32(a,uint32(j))
if l!=0{goto e
}
f:o=e+32
s=0
t=o
u=o
g:F= *_i32(a,uint32(u))
v=0
f= *_i32(a,uint32(e)+36)
G= *_i32(a,uint32(f)+8)
w=Fn15353(m,v,G,v)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
x= *_i32(a,uint32(f)+12)
if x!=0{goto h
}
y=8565601
i:L= *_i32(a,uint32(f)+8)
c=Fn15378(m,F,0,y,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(c)+36)=w
*_i32(a,uint32(c)+20)=s
*_i32(a,uint32(c)+4)=18
g=b-16
z= *_i32(a,uint32(c)+32)
O= *_i32(a,uint32(t))
if z==O{goto j
}
k:Fn445(m,g,z)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn443(m,g,c,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
B=12
S= *_i32(a,uint32(l0-B))
T= *_i32(a,uint32(b-B))
if S==T{goto b
}
Fn1737(m,i,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:Fn13604(m,b,l0)
a=m.M
V=m.ExcPending
if V==0{return b
}
a:return 0
c: *_i32(a,uint32(b-24))=d
E= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=E+1
goto d
l:h= *_i32(a,uint32(n))
p=32
q=e+p
if h!=0{goto m
}
r=q
n:s=h
t=q
u=r
goto g
e:n= *_i32(a,uint32(l))
if n!=0{goto l
}
goto f
m:r=h+p
goto n
h:I=Fn15578(m,x)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(w)+12)=I
K= *_i32(a,uint32(f)+12)
y=K
goto i
j:A=12
P= *_i32(a,uint32(l0-A))
*_i32(a,uint32(b-A))=P
goto k
}
func Fn1814(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ad,c,ae,af,ag,ah,ai,b,aj,p,k,ak,al,q,r,am int32
var I,an,s,t,ao,J,u,K,d,f,ap,L,aq,v,w,ar int32
var N,as,x,y,at,O,e,P,au,av,z,A,aw,Q,B,C int32
var ax,R,g,ay,l,h,az,S,aA,D,E,aB,T,aC,F,G int32
var aD,U,n,aE,V,W,o,aF,aG,X,H,aH,aI,Y,aJ,Z int32
var aK,aL,aM,i int32
var j,aN,aa,ab,ac,aO,aP int64
_=ay
ad=m.G0
c=ad-32
m.G0=c
j=Fn1811(m,l1,c+23)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(c)+23))
if af==1{goto l
}
b=l0-80
if l2!=0{goto m
}
Fn1813(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if j<0{goto n
}
aP=int64(*_u32(a,uint32(l0-56)))
i=base.B2i32(uint64(j)<uint64(aP))
c:m.G0=c+32
return i
a:return 0
l:ag= *_i32(a,uint32(l0)+16)
ah= *_i32(a,uint32(ag)+4)
Fn13877(m,ah,l1,3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
i=0
goto c
m:Fn1813(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if j<0{goto g
}
aN=int64(*_u32(a,uint32(l0-56)))
if uint64(aN)<=uint64(j){goto g
}
p=c+28
k= *_i32(a,uint32(b)+20)
ak=int32(*_u8(a,uint32(b)+8))
if ak&4!=0{goto o
}
if k!=0{goto p
}
*_i32(a,uint32(p))=0
h:if j!=0{goto q
}
r:ay=0
l= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(c+28))
az= *_i32(a,uint32(b)+8)
S=az&4
if S!=0{goto s
}
if uint32(l)<=uint32(h){goto b
}
aC= *_i32(a,uint32(b)+16)
F=h
G=aC+h<<5+8
t:aD=int32(*_u8(a,uint32(G)))
if aD!=0{n=F
goto i
}
U=F+1
if l!=U{F=U
G=G+32
goto t
}
b:o= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c))=o
aF=int32(*_u8(a,uint32(o)+4))
if aF&64!=0{goto u
}
aG= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aG+1
X=262
v: *_i32(a,uint32(c)+8)=X
w:H=Fn13668(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=int32(*_u8(a,uint32(c)+9))
if aI==0{i=H
goto c
}
Y= *_i32(a,uint32(c))
aJ= *_i32(a,uint32(Y))
Z=aJ-1
*_i32(a,uint32(Y))=Z
if Z!=0{i=H
goto c
}
aK= *_i32(a,uint32(c))
Fn13802(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
i=H
goto c
g: *_i32(a,uint32(c)+8)=1
goto w
f: *_i32(a,uint32(p))=u
goto h
j:u=k
goto f
p:an= *_i32(a,uint32(b)+16)
s=0
t=an+8
x:ao=int32(*_u8(a,uint32(t)))
if ao!=0{u=s
goto f
}
J=s+1
if k!=J{s=J
t=t+32
goto x
}
goto j
y:al= *_i32(a,uint32(b)+16)
q=0
r=al+8
z:am=int32(*_u8(a,uint32(r)))
if am!=0{u=q
goto f
}
I=q+1
if k!=I{q=I
r=r+16
goto z
}
goto j
o:if k!=0{goto y
}
*_i32(a,uint32(p))=0
goto h
q:aa=j+1
A:K=c+28
d= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(K))
ap= *_i32(a,uint32(b)+8)
L=ap&4
if L!=0{goto B
}
if uint32(d)<=uint32(f){goto d
}
as= *_i32(a,uint32(b)+16)
x=f
y=as+f<<5+8
C:at=int32(*_u8(a,uint32(y)))
if at!=0{e=x
goto k
}
O=x+1
if d!=O{x=O
y=y+32
goto C
}
d:ab=1
ac=aa-ab
if uint64(ab)<uint64(ac){aa=ac
goto A
}
goto r
k:if uint32(d)<=uint32(e){goto d
}
P=d-1
if L!=0{goto D
}
if e==P{g=d
goto e
}
av= *_i32(a,uint32(b)+16)
B=av+e<<5+40
C=e+1
E:ax=int32(*_u8(a,uint32(B)))
if ax==0{goto F
}
g=C
e: *_i32(a,uint32(K))=g
goto d
B:if uint32(d)<=uint32(f){goto d
}
aq= *_i32(a,uint32(b)+16)
v=f
w=aq+f<<4+8
G:ar=int32(*_u8(a,uint32(w)))
if ar!=0{e=v
goto k
}
N=v+1
if d!=N{v=N
w=w+16
goto G
}
goto d
H:z=au+e<<4+24
A=e+1
I:aw=int32(*_u8(a,uint32(z)))
if aw==0{goto J
}
g=A
goto e
D:if e==P{g=d
goto e
}
au= *_i32(a,uint32(b)+16)
goto H
J:Q=A+1
if Q!=d{z=z+16
A=Q
goto I
}
g=d
goto e
F:R=C+1
if R!=d{B=B+32
C=R
goto E
}
g=d
goto e
i:if uint32(l)<=uint32(n){goto b
}
if S!=0{goto K
}
aE= *_i32(a,uint32(b)+16)
V=aE+n<<5
W= *_i32(a,uint32(V)+24)
if W!=0{goto L
}
aO= *_i64(a,uint32(V)+16)
*_i64(a,0)=aO
M:goto b
s:if uint32(l)<=uint32(h){goto b
}
aA= *_i32(a,uint32(b)+16)
D=h
E=aA+h<<4+8
N:aB=int32(*_u8(a,uint32(E)))
if aB!=0{n=D
goto i
}
T=D+1
if l!=T{D=T
E=E+16
goto N
}
goto b
K: *_i64(a,0)=base.I64_extend_i32_u(n)
goto M
L: *_i32(a,uint32(c+24))=W
goto b
u:X=6
goto v
n:i=0
goto c
}
func Fn1925(m*base.Module,l0 int32,l1 int64){a:=m.M
var b,s,c,h,d,i,j,t,u int64
var v,k,l,n,e,o,p,q,f,w,g,x,r,y,z,A int32
var B,C,D int32
b= *_i64(a,uint32(l0)+16)
if b==0{goto c
}
c= *_i64(a,uint32(l0)+24)
if b<c{goto d
}
h= *_i64(a,uint32(l0)+8)
d=h-b
if d<b-c{goto e
}
f=Fn1910(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
g=base.I32_wrap_i64(d)<<4
if g!=0{goto f
}
g:r=base.I32_wrap_i64(c)<<4
if r!=0{goto h
}
i:z= *_i32(a,uint32(l0))
Fn11415(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l0))=f
a: *_i64(a,uint32(l0)+16)=0
i= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+24)=i
j=i
j:B= *_i32(a,uint32(l0))
t= *_i64(a,uint32(l0)+8)
C=Fn1912(m,B,l1,t,j)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i64(a,uint32(l0)+16)=0
*_i64(a,uint32(l0)+8)=l1
*_i32(a,uint32(l0))=C
u= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+24)=u
return
c:s= *_i64(a,uint32(l0)+32)
j=s
goto j
d:v= *_i32(a,uint32(l0)+32)
k=v<<4
if k==0{goto a
}
l= *_i32(a,uint32(l0))
base.MemoryCopy(m,l,l+base.I32_wrap_i64(b)<<4,k)
goto a
e:n=4
e=base.I32_wrap_i64(d)<<(uint(n)%32)
o=base.I32_wrap_i64(c)<<(uint(n)%32)
if o!=0{goto k
}
l:if e==0{goto a
}
q= *_i32(a,uint32(l0))
base.MemoryCopy(m,q,q+base.I32_wrap_i64(b)<<4,e)
goto a
k:p= *_i32(a,uint32(l0))
base.MemoryCopy(m,p+e,p,o)
goto l
b:return
f:x= *_i32(a,uint32(l0))
base.MemoryCopy(m,f,x+base.I32_wrap_i64(b)<<4,g)
goto g
h:y= *_i32(a,uint32(l0))
base.MemoryCopy(m,f+g,y,r)
goto i
}
func Fn2311(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int64)int32{a:=m.M
var j,c,e,k,l,n,o,h,f,p,q,r,s,d int32
var i,t,u,b,g int64
_,_=n,r
j=m.G0
c=j-32
m.G0=c
i=4294967295
if base.B2i32(18446744067267100673<uint64(l4-i))&base.B2i32(18446744067267100674<=uint64(l3-i))==0{goto c
}
h=int32(*_u8(a,uint32(l1)+8))
if l4==0{b=l3
goto a
}
switch h&7-1{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
case 6:goto j
default:}
b=l3&l4
a:f=1
g=b^base.I64_extend_i32_s(base.I32_extend8_s(h<<(uint(f)%32))>>7)
if 4294967295<=g{goto k
}
*_u32(a,uint32(l2))=uint32(g)
d=0
b:m.G0=c+32
return d
c:e=1
k=int32(*_u8(a,uint32(l0)+40))
if k&e==0{d=e
goto b
}
*_i64(a,uint32(c)+8)=l4
*_i64(a,uint32(c))=l3
l= *(*int32)(unsafe.Add(a,_consts[14]))
n=Fn37939(m,l,9764104,c)
a=m.M
o=m.ExcPending
if o==0{d=e
goto b
}
l:return 0
j:u=base.I64_rem_s(l3,l4)
b=u
goto a
i:t=base.I64_div_s(l3,l4)
b=t
goto a
h:b=l3*l4
goto a
g:b=l3-l4
goto a
f:b=l3+l4
goto a
e:b=l3^l4
goto a
d:b=l3|l4
goto a
k:p=int32(*_u8(a,uint32(l0)+40))
if p&1==0{d=f
goto b
}
*_i64(a,uint32(c)+16)=g
q= *(*int32)(unsafe.Add(a,_consts[14]))
r=Fn37939(m,q,9764083,c+16)
a=m.M
s=m.ExcPending
if s!=0{goto l
}
d=f
goto b
}
func Fn2412(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,i,F,j,G,k,H,I,f,J,K,l,n,d,L int32
var N,O,o,p,q,P,Q,r,e,R,S,T,s,t,u,U int32
var V,v,W,X,Y,g,c,w,x,Z,aa,ab,y,ac,z,ad int32
var ae,af,ag,h,A,B,C,D,ah,ai,aj,ak,al,am int32
E=m.G0
b=E-560
m.G0=b
i=Fn16462(m,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if i<0{goto i
}
if i!=0{goto c
}
k=Fn2413(m,l0,12289,1000)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if 0<k{goto f
}
z=k
j:if z==0{goto c
}
ad= *(*int32)(unsafe.Add(a,_consts[12]))
ae=Fn10949(m,ad,b+304,256)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+32)=ae
Fn10898(m,0,2,8635152,b+32)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c:Fn16430(m,l1)
a=m.M
am=m.ExcPending
if am==0{m.G0=b+560
return
}
a:return
i:j=0
Fn10898(m,j,2,9060137,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
k:h= *(*int32)(unsafe.Add(a,_consts[12]))
if h==0{goto c
}
A= *(*int32)(unsafe.Add(a,_consts[15]))
if A==0{goto l
}
C=A
m:if uint32(h)<=76{goto n
}
D=0
o:ah=int32(*_u16(a,uint32(D<<1)+uint32(_consts[16])))
ai= *_i32(a,uint32(C)+20)
aj=Fn37851(m,ah+26781896,ai)
a=m.M
*_i32(a,uint32(b))=aj
ak= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b)+4)=ak
Fn10898(m,0,2,9536034,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
f:Fn17914(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=Fn16457(m,l1,b+48,256)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if 0<f{goto g
}
if l1!=0{goto p
}
c=base.B2i32(f<=0)
b:if c==2{goto g
}
if int32(1)<<(uint(c)%32)&105!=0{goto q
}
w=0
r:if w!=0{goto c
}
x=Fn17917(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if x==0{goto k
}
Fn17924(m,x,b+48,256)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+16)=b+48
Fn10898(m,0,2,8624479,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto c
s:z=y
goto j
g:y=Fn2413(m,l0,12289,1000)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if 0<y{goto f
}
goto s
p:if 0<f{g=0
goto d
}
K= *_i32(a,uint32(l1))
if K!=0{goto t
}
l= *_i32(a,uint32(l1)+124)
switch l-1{case 0:g=l
goto d
case 1:goto e
default:}
n= *_i32(a,uint32(l1)+52)
if n==3{goto u
}
r=n
v:if r==2{goto w
}
x:V= *_i32(a,uint32(l1)+52)
v=V-4
if uint32(v)<5{goto y
}
h:W=int32(*_u8(a,uint32(l1)+72))
if W&2==0{goto e
}
X= *_i32(a,uint32(l1)+304)
if X!=0{goto e
}
c=6
goto b
d:c=g
goto b
t:c=1
goto b
y:Y=int32(*_u8(a,uint32(v)+uint32(_consts[17])))
g=Y
goto d
e:c=5
goto b
u:d= *_i32(a,uint32(l1)+40)
L=Fn17203(m,d,1)
a=m.M
if L!=0{goto z
}
N=Fn17203(m,d,2)
a=m.M
if N!=0{goto A
}
O=Fn17203(m,d,4)
a=m.M
if O!=0{goto B
}
P= *_i32(a,uint32(l1))
if P!=0{goto h
}
Q= *_i32(a,uint32(l1)+52)
r=Q
goto v
z:c=2
goto b
A:c=3
goto b
B:o= *_i32(a,uint32(d)+32)
if o==3{goto C
}
p=5
D:if o==2{goto E
}
q=p
F:c=q
goto b
C:p=8
goto D
E:q=7
goto F
w:e= *_i32(a,uint32(l1)+44)
R=Fn17203(m,e,2)
a=m.M
if R!=0{goto G
}
S=Fn17203(m,e,1)
a=m.M
if S!=0{goto H
}
T=Fn17203(m,e,4)
a=m.M
if T!=0{goto I
}
U= *_i32(a,uint32(l1))
if U!=0{goto h
}
goto x
G:c=3
goto b
H:c=2
goto b
I:s= *_i32(a,uint32(e)+32)
if s==3{goto J
}
t=5
K:if s==2{goto L
}
u=t
M:c=u
goto b
J:t=8
goto K
L:u=7
goto M
q:w=base.B2i32(uint32(c)<=6)
goto r
l:B=28255024
*(*int32)(unsafe.Add(a,_consts[15]))=B
C=B
goto m
n:D=h
goto o
}
func Fn2718(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,w,e,p,b,c,i,j,f,x,y,z,q,A,r,B int32
var s,C,t,l,d,g,k,u,n,h,v int32
o=0
w= *_i32(a,uint32(l0)+uint32(_consts[18]))
if w!=o{return l2<<8+l1<<16+l3+l4<<24
}
e= *_i32(a,uint32(l0)+12)
if 0<e{goto c
}
d: *_i32(a,uint32(l0)+12)=e+1
n=e
e:h=l0+n<<2
*_i32(a,uint32(h+1040))=l2
*_i32(a,uint32(h+16))=l1
*_i32(a,uint32(h+2064))=l3
*_i32(a,uint32(h)+uint32(_consts[19]))=l4
*_i32(a,uint32(h+3088))=0
return n
b:return v
c:p= -1
b=l0+6200
c=o
i=p
j=p
f=260100
f:x= *_i32(a,uint32(b-3112))
if x!=0{goto g
}
y= *_i32(a,uint32(l0)+uint32(_consts[20]))
if c==y{d=i
g=j
k=f
goto a
}
z= *_i32(a,uint32(b-5160))
q=z-l2
A= *_i32(a,uint32(b-6184))
r=A-l1
B= *_i32(a,uint32(b-4136))
s=B-l3
C= *_i32(a,uint32(b))
t=C-l4
l=q*q+r*r+s*s+t*t
if f<=l{d=i
g=j
k=f
goto a
}
if l!=0{d=i
g=c
k=l
goto a
}
v=c
goto b
h:if d!= -1{n=d
goto e
}
if e==256{v=g
goto b
}
goto d
a:u=c+1
if e!=u{b=b+4
c=u
i=d
j=g
f=k
goto f
}
goto h
g:d=c
g=j
k=f
goto a
}
func Fn3127(m*base.Module,l0 int32)int32{a:=m.M
var n,e,o,f,p,q,c,r,s,t,u,i,h,v,b,w int32
var j,x,g,k,y,l,z,d int32
var A,B,C,D,E int64
n=m.G0
e=n-16
m.G0=e
o=int32(*_u8(a,uint32(l0)+8))
if o==6{goto c
}
c=Fn13649(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if c==0{goto d
}
*_i32(a,uint32(e)+12)=0
s= *_i32(a,uint32(c)+16)
t=Fn3089(m,c+20,s,e+12)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
i= *_i32(a,uint32(e)+12)
if 0<i{goto e
}
g=t
f:k= *_i32(a,uint32(c)+4)
if k&64!=0{d=g
goto a
}
y= *_i32(a,uint32(c))
l=y-1
*_i32(a,uint32(c))=l
if l!=0{d=g
goto a
}
if k&128!=0{goto g
}
Fn11415(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
d=g
a:m.G0=e+16
return d
c:f= *_i32(a,uint32(l0))
p=int32(*_u8(a,uint32(f)+4))
if p&64!=0{d=f
goto a
}
q= *_i32(a,uint32(f))
*_i32(a,uint32(f))=q+1
d=f
goto a
b:return 0
d:d=0
goto a
e:h= *(*int32)(unsafe.Add(a,_consts[21]))
Fn3096(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(h)+4)=i
b=Fn11442(m)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i64(a,uint32(b))=94489280513
j=0
*_u8(a,uint32(b)+64)=uint8(j)
A= *(*int64)(unsafe.Add(a,_consts[22]))
*_i64(a,uint32(b)+20)=A
B= *(*int64)(unsafe.Add(a,_consts[23]))
*_i64(a,uint32(b)+28)=B
C= *(*int64)(unsafe.Add(a,_consts[24]))
*_i64(a,uint32(b)+36)=C
D= *(*int64)(unsafe.Add(a,_consts[25]))
*_i64(a,uint32(b)+44)=D
E= *(*int64)(unsafe.Add(a,_consts[26]))
*_i64(a,uint32(b)+52)=E
x= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+60)=x
*_i32(a,uint32(b)+16)=44
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(h))=b
g=j
goto f
g:Fn38023(m,c)
a=m.M
d=g
goto a
}
func Fn3199(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,c,s,t,u,v,e,w,x,y,i,f,j,z,A,g int32
var k,l,n,B,C,D,E,F,o,G,h,b,H,I,J,K int32
var L,N,O,P,p,d,Q,R,S,T,q int32
r=m.G0
c=r-32
m.G0=c
s= *_i32(a,uint32(l0)+28)
if s!=0{goto e
}
Fn3096(m,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=m.G0
e=v-16
m.G0=e
*_i32(a,uint32(e)+12)=0
w=Fn35060(m,e+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=int32(*(*uint16)(unsafe.Add(a,_consts[28])))
m.G0=e+16
if w!=0{goto f
}
i=0
g:f=i&65535
j=Fn13257(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
Fn13263(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if f==0{goto c
}
g=0
h:k=0
*_i32(a,uint32(c)+28)=k
l=g&65535
n=c+28
B=Fn35060(m,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{h=k
goto d
}
D= *(*int32)(unsafe.Add(a,_consts[28]))
if uint32(l)<uint32(D-1){goto i
}
*_i32(a,uint32(n))=8
h=0
d:b= *_i32(a,uint32(c)+28)
if 0<b{goto j
}
Fn11571(m,l1,h)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
q=g+1
if uint32(q&65535)<uint32(f){g=q
goto h
}
c:m.G0=c+32
return
e:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto c
}
a:return
f:i=y-1
goto g
i:E= *(*int32)(unsafe.Add(a,_consts[29]))
F= *(*int32)(unsafe.Add(a,_consts[30]))
o=1
G=int32(*_u16(a,uint32(F+l<<(uint(o)%32))))
h=E+G<<(uint(o)%32)
goto d
j:if uint32(b)<=31{goto k
}
if uint32(b+128)<=8{goto l
}
if uint32(b-65536)<=34{goto m
}
if uint32(b-65792)<=32{goto n
}
if uint32(b-66048)<=13{goto o
}
if uint32(b-66304)<=21{goto p
}
if uint32(b-66560)<=8{goto q
}
if b&-2==66816{goto r
}
p=9160398
s:d=p
b: *_i32(a,uint32(c)+8)=d
*_i64(a,uint32(c))=base.I64_extend_i32_u(b)
Fn3176(m,0,b,8628445,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l1))
Fn13315(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
k:H= *_i32(a,uint32(b<<2)+uint32(_consts[31]))
d=H
goto b
l:I= *_i32(a,uint32(b<<2)+uint32(_consts[32]))
d=I
goto b
m:J= *_i32(a,uint32(b<<2)+uint32(_consts[33]))
d=J
goto b
n:K= *_i32(a,uint32(b<<2)+uint32(_consts[34]))
d=K
goto b
o:L= *_i32(a,uint32(b<<2)+uint32(_consts[35]))
d=L
goto b
p:N= *_i32(a,uint32(b<<2)+uint32(_consts[36]))
d=N
goto b
q:O= *_i32(a,uint32(b<<2)+uint32(_consts[37]))
d=O
goto b
r:P= *_i32(a,uint32(b<<2)+uint32(_consts[38]))
p=P
goto s
}
func Fn3346(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,r,s,b,d,e,f,t,u,v,w,g,x,y,z,h int32
var A,B,c,i,C,j,k,D,l,n,E,F,G,o,H,I int32
var p,J,K,L int32
var N int64
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
b=s-32
m.G0=b
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0))
f=0
*_i32(a,uint32(b)+20)=f
Fn3096(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l1)+28)
v=int32(*_u8(a,uint32(l1)+24))
w= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(b)+4)=w
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if v==8{goto d
}
g=0
e:x=Fn11539(m,u,g,8805101,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto b
}
N= *_i64(a,uint32(b)+24)
if 24<=uint64(N){goto f
}
B= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(B))
i=c-16
Fn3096(m,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j= *_i32(a,uint32(c-8))
if j==0{goto g
}
l=1
n=j+d>>(uint(l)%32)
E= *_i32(a,uint32(b)+24)
if d&l!=0{goto h
}
o=e
i:H=m.T0[o].(func(*base.Module,int32,int32)int32)(m,n,E)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
p=c-12
J= *_i32(a,uint32(p))
*(*int32)(unsafe.Add(a,_consts[40]))=J
K= *_i32(a,uint32(p))
if 0<K{goto j
}
*_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=base.I64_extend_i32_s(H)
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:g=l1+16
goto e
f:z=int32(*_u8(a,uint32(l1)+24))
if z==8{goto k
}
h=2
l:Fn11511(m,h,9015892,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
k:h=1
goto l
g:k=0
Fn13876(m,k,8684739,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
h:F= *_i32(a,uint32(n))
G= *_i32(a,uint32(F+e))
o=G
goto i
j:Fn3104(m,i,9059163)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto b
}
func Fn3687(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,s,t,u,v,g,h,w,x,i,f,j int32
var k,y,z,e,A,l,B,c,d,C,n,D,E int32
o=m.G0
b=o-32
m.G0=b
p= *_i32(a,uint32(l0)+28)
q= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(b)+4)=q
r= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(b)+12)=r
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
s=Fn11538(m,p,9241041,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto b
}
u= *_i32(a,uint32(b)+28)
v= *_i32(a,uint32(u))
g= *_i32(a,uint32(v-24))
if g==0{goto c
}
x= *_i32(a,uint32(b)+24)
i= *_i32(a,uint32(x))
f=i-20
j= *_i32(a,uint32(f))
if j==0{goto d
}
z= *_i32(a,uint32(i-24))
e=Fn35960(m,g,z,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if e==0{goto e
}
c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
n=d+20
if c!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
D=0
*_u8(a,uint32(c+n))=uint8(D)
Fn35945(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+32
return
a:return
c:h=0
Fn13876(m,h,9048938,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
d:k=0
Fn10898(m,k,2,8399237,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e:l= *_i32(a,uint32(f))
if l!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=2
goto b
h:Fn36070(m,l,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(f))=0
goto i
f:base.MemoryCopy(m,n,e,c)
goto g
}
func Fn3794(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,p,f,y,g,z,A,h,i,q,r,s,b,c,d,B int32
var C,t,D,E,u,F,G,v,H,I,j,k,l,n,w,J int32
var K,o,x,L,N int32
e= *_i32(a,uint32(l0)+4)
if uint32(-2-l3)<uint32(e){goto a
}
p=l3+e+1
f= *_i32(a,uint32(l0))
y= *_i32(a,uint32(f-4))
if uint32(y)<uint32(p){goto c
}
h=e
i=f
d:q=h+i
if l3==0{goto b
}
r=l3&3
s=0
if 4<=uint32(l3){goto e
}
k=s
f:l=l2+k
n=i+(k+h)
w=r
g:J=int32(*_u8(a,uint32(l)))
K=int32(*_u8(a,uint32(J)+uint32(_consts[43])))
*_u8(a,uint32(n))=uint8(K)
o=1
x=w-o
if x!=0{l=l+o
n=n+o
w=x
goto g
}
b:L=0
*_u8(a,uint32(l3+q))=uint8(L)
N= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=N+l3
a:return
c:g=Fn3781(m,l1,f,p)
a=m.M
z=m.ExcPending
if z!=0{goto h
}
if g==0{goto a
}
*_i32(a,uint32(l0))=g
A= *_i32(a,uint32(l0)+4)
h=A
i=g
goto d
h:return
e:b=s
i:c=b+q
d=l2+b
B=int32(*_u8(a,uint32(d)))
C=int32(*_u8(a,uint32(B)+uint32(_consts[43])))
*_u8(a,uint32(c))=uint8(C)
t=1
D=int32(*_u8(a,uint32(d+t)))
E=int32(*_u8(a,uint32(D)+uint32(_consts[43])))
*_u8(a,uint32(c+t))=uint8(E)
u=2
F=int32(*_u8(a,uint32(d+u)))
G=int32(*_u8(a,uint32(F)+uint32(_consts[43])))
*_u8(a,uint32(c+u))=uint8(G)
v=3
H=int32(*_u8(a,uint32(d+v)))
I=int32(*_u8(a,uint32(H)+uint32(_consts[43])))
*_u8(a,uint32(c+v))=uint8(I)
j=b+4
if l3&-4!=j{b=j
goto i
}
if r==0{goto b
}
k=j
goto f
}
func Fn4465(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,g,C,e,j,D,k,l,E,F,c,d,n,h,o,p int32
var q,G,r,s,t,u,v,w,x,H,I,f,i,J,K,L int32
var y,N,O,z,P,Q,A,R,S,B int32
b=0
g= *_i32(a,uint32(l0)+28)
if 3<=uint32(g){goto f
}
if g==0{goto g
}
e=l0+48
j=int32(*_u8(a,uint32(l0)+56))
if j!=6{goto h
}
F= *_i32(a,uint32(e))
c=b
d=F
c:n=0
if g!=2{f=n
goto b
}
h=l0- -64
o=int32(*_u8(a,uint32(l0)+72))
if o==6{goto i
}
if o==1{f=n
goto b
}
p=2
q=Fn11520(m,h,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if q!=0{f=q
goto b
}
r=h
s=p
t=5
j:u=r
v=t
w=s
x=9
k:Fn11503(m,x,w,0,v,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
d:return
e:A=0
Fn10898(m,A,8192,9041511,A)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[44]))
if S!=0{goto l
}
B=3
m: *_i32(a,uint32(l1)+8)=B
goto d
g:P=Fn4414(m,0,2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto d
}
goto e
b:i=Fn4414(m,f,2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if i==0{goto d
}
if c!=0{goto n
}
if d==0{goto e
}
N=Fn4467(m,d,i)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto o
}
z=2
p: *_i32(a,uint32(l1)+8)=z
return
i:I= *_i32(a,uint32(h))
f=I
goto b
f:Fn11502(m,0,2)
a=m.M
C=m.ExcPending
if C==0{u=b
v=0
w=b
x=1
goto k
}
a:return
h:switch j-1{case 0:c=b
d=b
goto c
default:case 6:goto q
}
k=1
l=Fn11520(m,e,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l!=0{c=b
d=l
goto c
}
r=e
s=k
t=27
goto j
q:D= *_i32(a,uint32(e))
c=D
d=b
goto c
n:K=Fn4466(m,c,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto r
}
y=2
s: *_i32(a,uint32(l1)+8)=y
return
r:y=3
goto s
o:z=3
goto p
l:B=2
goto m
}
func Fn4479(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var T,d,U,A,V,W,c,X,B,Y,s,h,Z,t,i,aa int32
var j,ab,ac,C,ad,D,E,ae,f,u,af,v,ag,b,ah,ai int32
var aj,F,ak,w,k,al,x,l,am,n,an,ao,G,ap,H,I int32
var aq,g,J,ar,as,y,o,at,p,au,av,K,aw,L,N,ax int32
var e,ay,z,q,az,r,aA,aB,O,aC,P,Q,R,S int32
T=m.G0
d=T-32
m.G0=d
if l1==0{goto j
}
Fn10898(m,8846738,8192,9044072,0)
a=m.M
U=m.ExcPending
if U!=0{goto d
}
if l1!=0{goto k
}
A=0
l: *_i32(a,uint32(l2+l3))=A
V= *_i32(a,uint32(l1)+16)
if V==0{goto f
}
W=1
*(*uint8)(unsafe.Add(a,_consts[45]))=uint8(W)
c=l1+20
X=Fn37997(m,c)
a=m.M
B=Fn4760(m,c,X)
a=m.M
if B==0{goto m
}
s=B
n: *(*int32)(unsafe.Add(a,_consts[46]))=s
*(*int32)(unsafe.Add(a,_consts[47]))=s
h= -1
if c==0{f=h
goto b
}
Z=int32(*_u8(a,uint32(c)))
if Z==0{f=h
goto b
}
t=22570104
i=22569872
o:aa=int32(*_u8(a,uint32(t)))
if aa!=0{goto p
}
q:D= *_i32(a,uint32(i)+8)
if D!=0{t=D
i=i+8
goto o
}
f=h
b:if f!= -1{e=c
goto g
}
J=c
r:ar=9370927
as=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if as==0{goto e
}
y=22570104
o=22569872
s:at=int32(*_u8(a,uint32(y)))
if at!=0{goto t
}
u:L= *_i32(a,uint32(o)+8)
if L!=0{y=L
o=o+8
goto s
}
e:e=J
g:if e==0{goto a
}
ay=int32(*_u8(a,uint32(e)))
if ay==0{goto a
}
z=22570104
q=22569872
v:az=int32(*_u8(a,uint32(z)))
if az!=0{goto w
}
h:P= *_i32(a,uint32(q)+8)
if P!=0{z=P
q=q+8
goto v
}
a:m.G0=d+32
return 0
f:u= *(*int32)(unsafe.Add(a,_consts[49]))
if u!=0{goto x
}
y:v= *(*int32)(unsafe.Add(a,_consts[50]))
if v!=0{goto z
}
A:b=9370927
i:ah=0
*(*uint8)(unsafe.Add(a,_consts[45]))=uint8(ah)
ai=int32(*_u8(a,uint32(b)))
if ai!=0{goto B
}
C: *_i32(a,uint32(d))=b
Fn10898(m,8846738,2,8843259,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto d
}
w=23248256
D: *(*int32)(unsafe.Add(a,_consts[46]))=w
*(*int32)(unsafe.Add(a,_consts[47]))=w
k= -1
if b==0{g=k
goto c
}
al=int32(*_u8(a,uint32(b)))
if al==0{g=k
goto c
}
x=22570104
l=22569872
E:am=int32(*_u8(a,uint32(x)))
if am!=0{goto F
}
G:H= *_i32(a,uint32(l)+8)
if H!=0{x=H
l=l+8
goto E
}
g=k
c:if g!= -1{e=b
goto g
}
J=b
goto r
j: *_i32(a,uint32(l2+l3))=0
goto f
d:return 0
k:A=l1+20
goto l
m: *_i32(a,uint32(d)+16)=c
Fn10898(m,8846738,2,8843259,d+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto d
}
s=23248256
goto n
H:E= *_i32(a,uint32(i)+4)
if E==0{f=h
goto b
}
ae= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(ae))=E
f=0
goto b
p:j=t
I:ab=Fn37986(m,j,c)
a=m.M
if ab==0{goto H
}
ac=Fn37997(m,j)
a=m.M
C=ac+j+1
ad=int32(*_u8(a,uint32(C)))
if ad!=0{j=C
goto I
}
goto q
x:af=int32(*_u8(a,uint32(u)))
if af!=0{b=u
goto i
}
goto y
z:ag=int32(*_u8(a,uint32(v)))
if ag!=0{b=v
goto i
}
goto A
B:aj=Fn37997(m,b)
a=m.M
F=Fn4760(m,b,aj)
a=m.M
if F!=0{w=F
goto D
}
goto C
J:I= *_i32(a,uint32(l)+4)
if I==0{g=k
goto c
}
aq= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(aq))=I
g=0
goto c
F:n=x
K:an=Fn37986(m,n,b)
a=m.M
if an==0{goto J
}
ao=Fn37997(m,n)
a=m.M
G=ao+n+1
ap=int32(*_u8(a,uint32(G)))
if ap!=0{n=G
goto K
}
goto G
L:N= *_i32(a,uint32(o)+4)
if N==0{goto e
}
ax= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(ax))=N
goto e
t:p=y
M:au=Fn37986(m,p,ar)
a=m.M
if au==0{goto L
}
av=Fn37997(m,p)
a=m.M
K=av+p+1
aw=int32(*_u8(a,uint32(K)))
if aw!=0{p=K
goto M
}
goto u
N:Q= *_i32(a,uint32(q)+4)
if Q==0{goto a
}
R=Fn4759(m,e)
a=m.M
if R==0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(S)+8)=R
*_i32(a,uint32(S)+4)=Q
goto a
w:r=z
O:aA=Fn37986(m,r,e)
a=m.M
if aA==0{goto N
}
aB=Fn37997(m,r)
a=m.M
O=aB+r+1
aC=int32(*_u8(a,uint32(O)))
if aC!=0{r=O
goto O
}
goto h
goto h
}
func Fn4613(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,b,c,n,o,p,h,q,r,s,t,i,d,e int32
var f,u,v,w,x,y,z,g,A int32
_,_,_=s,u,y
j=m.G0
k=m.G4
if j-k<65536{goto g
}
l=m.G0
m.G0=l-32
b= *_i32(a,uint32(l1)+32)
if b!=0{goto h
}
if l0==0{goto i
}
*_i32(a,uint32(l1)+32)=l0
c:g=0
d:A=m.G0
m.G0=A+32
return g
g:base.Wasm_trap_unreachable()
for{}
a: *_i32(a,uint32(l1)+8)=3361
*_i32(a,uint32(l1)+32)=f
u=Fn4614(m,d,l1)
a=m.M
v=m.ExcPending
if v!=0{goto e
}
*_i32(a,uint32(l1)+8)=3362
if l0!=0{goto c
}
if e!=0{goto c
}
w= *_i32(a,uint32(l1)+24)
x= *_i32(a,uint32(l1)+16)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,0,w)
a=m.M
z=m.ExcPending
if z!=0{goto e
}
g=0
goto d
f:d=i
e=1
f=0
goto a
h:if uint32(b-65377)<=62{goto j
}
h=b
k:d=h
e=0
f=l0
goto a
j:c=b-65376
if 62<uint32(l0-65377){goto b
}
if l0==65438{goto l
}
if l0!=65439{goto b
}
if!(4<uint32(b-65418)){o=int32(*_u8(a,uint32(c)+uint32(_consts[52])))
i=o+12290
goto f
}
b:p=int32(*_u8(a,uint32(c)+uint32(_consts[52])))
h=p|12288
goto k
l:if base.B2i32(4<uint32(b-65418))&base.B2i32(15<=uint32(b-65398))==0{goto m
}
if c!=19{goto b
}
d=12532
e=1
f=0
goto a
m:n=int32(*_u8(a,uint32(c)+uint32(_consts[52])))
i=n+12289
goto f
i:q= *_i32(a,uint32(l1)+24)
r= *_i32(a,uint32(l1)+16)
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,0,q)
a=m.M
t=m.ExcPending
if t==0{g=0
goto d
}
e:return 0
}
func Fn4956(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,n,o,p,c,d,q,r,e,f,s,t,g,h,u,v int32
var i,j,w,x,k,l,y,z,A,B,C,D,E,F,G int32
var H,I,J,K,L int64
b= *_i32(a,uint32(l1))
n=int32(*_u8(a,uint32(b)+4))
if n&64==0{goto b
}
c:Fn11576(m,l0,8939413,4,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c= *_i32(a,uint32(l1)+20)
if c!=0{goto d
}
d=9844351
e:q= *_i32(a,uint32(l1)+60)
Fn11578(m,l0,8934274,7,d,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e= *_i32(a,uint32(l1)+24)
if e!=0{goto f
}
f=9844351
g:s= *_i32(a,uint32(l1)+64)
Fn11578(m,l0,8952291,5,f,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g= *_i32(a,uint32(l1)+28)
if g!=0{goto h
}
h=9844351
i:u= *_i32(a,uint32(l1)+68)
Fn11578(m,l0,8951235,8,h,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i= *_i32(a,uint32(l1)+40)
if i!=0{goto j
}
j=9844351
k:w= *_i32(a,uint32(l1)+80)
Fn11578(m,l0,8867904,3,j,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k= *_i32(a,uint32(l1)+32)
if k!=0{goto l
}
l=9844351
m:y= *_i32(a,uint32(l1)+72)
Fn11578(m,l0,9139666,2,l,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn11577(m,l0,8836803,7,8867904)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn11574(m,l0,8823703,10,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
H= *_i64(a,uint32(l1)+48)
Fn11574(m,l0,8826332,6,H)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
I=int64(*_u32(a,uint32(l1)+92))
Fn11574(m,l0,8651317,9,I)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
J=int64(*_u32(a,uint32(l1)+84))
Fn11574(m,l0,8577833,5,J)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
K=int64(*_u32(a,uint32(l1)+96))
Fn11574(m,l0,8922776,4,K)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
L=int64(*_u32(a,uint32(l1)+88))
Fn11574(m,l0,8571686,8,L)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
b:o= *_i32(a,uint32(b))
*_i32(a,uint32(b))=o+1
goto c
a:return
d:d=c
goto e
f:f=e
goto g
h:h=g
goto i
j:j=i
goto k
l:l=k
goto m
}
func Fn5108(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var H,I,J,b,l,n,K,u,o,v,g,h,w,L,N,x int32
var p,y,q,i,d,r,O,P,Q,z,R,A,S,B,C,T int32
var U,e,j,D,V,k,W,E,X,Y,Z,aa,c,ab,F,ac int32
var s,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,f int32
var G,at,au,t,av int64
_,_,_=ak,ap,at
H=m.G0
I=m.G4
if H-I<65536{goto k
}
J=m.G0
b=J-32
m.G0=b
l= *_i32(a,uint32(l0-4))
if l==0{goto f
}
G= *_i64(a,uint32(l1)+8)
if G==0{goto l
}
t=G
m:n= *_i32(a,uint32(l)+16)
K= *_i32(a,uint32(l)+12)
u= *_i32(a,uint32(n+(K|base.I32_wrap_i64(t))<<2))
if u== -1{goto n
}
o=u+n
v= *_i32(a,uint32(o)+24)
if v==l1{q=o
goto g
}
g=o
h=v
o:av= *_i64(a,uint32(g)+16)
if av!=t{goto d
}
if h==0{goto d
}
w= *_i32(a,uint32(h)+16)
L= *_i32(a,uint32(l1)+16)
if w!=L{goto d
}
N=Fn37983(m,h+20,l1+20,w)
a=m.M
if N==0{q=g
goto g
}
d:x= *_i32(a,uint32(g)+12)
if x== -1{goto p
}
p=x+n
y= *_i32(a,uint32(p)+24)
if y!=l1{g=p
h=y
goto o
}
q=p
g:i=q
h:if i==0{goto f
}
d= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(i))
O= *_i32(a,uint32(r)+4)
if O==0{goto q
}
z=l0-8
R=m.G0
A=R-16
m.G0=A
S= *_i32(a,uint32(d)+128)
if S!=0{goto r
}
s:C=0
T=int32(*_u8(a,uint32(l1)+20))
if T!=0{c=C
goto a
}
U= *_i32(a,uint32(l1)+16)
if U==0{c=C
goto a
}
c= -1
a:m.G0=A+16
if c==0{goto i
}
ab= *_i32(a,uint32(c)+28)
if ab&33554431==0{goto i
}
F= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+24)=F
ac= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+20)=ac
s= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+16)=s
if F&65280!=0{goto t
}
u:ae= *(*int32)(unsafe.Add(a,_consts[53]))
af= *_i32(a,uint32(ae)+12)
ag= *_i32(a,uint32(af)+4)
ah=Fn12057(m,c,b+16,int32(uint32(ag)>>31))
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah!=0{goto v
}
Fn13803(m,b+16)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
f=28089064
c:m.G0=b+32
return f
k:base.Wasm_trap_unreachable()
for{}
f:ar=Fn13558(m,l0,l1,l2,l3)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
f=ar
goto c
l:at=Fn13772(m,l1)
a=m.M
au= *_i64(a,uint32(l1)+8)
t=au
goto m
n:i=0
goto h
p:i=0
goto h
q:P= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=P
Fn13876(m,0,9199618,b)
a=m.M
Q=m.ExcPending
if Q==0{f=28089064
goto c
}
b:return 0
i:ao= *_i32(a,uint32(r)+4)
ap=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,z,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
f=l2
goto c
w:e= *_i32(a,uint32(B))
j= *_i32(a,uint32(e)+4)
if j&14==0{goto e
}
D= *(*int32)(unsafe.Add(a,_consts[54]))
if D==0{goto x
}
k=D
y:W= *_i32(a,uint32(e)+20)
if W==k{goto e
}
if j&8!=0{goto z
}
A:if j&4!=0{goto B
}
Y= *_i32(a,uint32(e)+32)
Z= *_i32(a,uint32(Y)+20)
aa=Fn13547(m,Z,k)
a=m.M
if aa==0{goto j
}
e:c=e
goto a
r:B=Fn13325(m,d+104,l1)
a=m.M
if B!=0{goto w
}
goto s
j:c= -1
goto a
x:V=Fn12017(m)
a=m.M
k=V
goto y
z:E=Fn13546(m,k,d,l1)
a=m.M
if E!=0{goto C
}
if j&1!=0{goto e
}
goto A
C:c=E
goto a
B:X= *_i32(a,uint32(e)+20)
if X!=d{c=0
goto a
}
goto j
t:ad= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ad+1
goto u
v:aj= *_i32(a,uint32(r)+4)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,z,b+16)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
Fn13803(m,b+16)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
f=l2
goto c
}
func Fn5492(m*base.Module,l0 int32){a:=m.M
var b,c,e,q,f,r,h,d,i,s,j,t,u,k,v,l int32
var w,n,x,y,o,z,A,B,p,C,g,D,E,F,G int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
d:return
c:c= *_i32(a,uint32(b)+36)
if c!=0{goto e
}
f:o= *_i32(a,uint32(b)+40)
if o!=0{goto g
}
h:Fn5483(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
p= *_i32(a,uint32(b))
if p!=0{goto i
}
j:g= *_i32(a,uint32(b)+20)
if g!=0{goto k
}
l:F=int32(*_u8(a,uint32(l0)+16))
if F&1!=0{goto m
}
Fn11415(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n: *_i32(a,uint32(l0)+4)=0
goto d
e:e= *_i32(a,uint32(c)+20)
if e!=0{goto o
}
l=c
p:Fn13313(m,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
n= *_i32(a,uint32(b)+36)
x=int32(*_u8(a,uint32(l0)+16))
if x&1!=0{goto q
}
Fn11415(m,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
r: *_i32(a,uint32(b)+36)=0
goto f
o:q= *_i32(a,uint32(c)+8)
f=q<<2&16
r= *_i32(a,uint32(c)+16)
h=32
d=r+((h-f)*e+f)-h
i=e
s:s=int32(*_u8(a,uint32(d+8)))
if s==0{goto b
}
j= *_i32(a,uint32(d))
t= *_i32(a,uint32(j)+16)
if t<0{goto b
}
Fn13501(m,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:k=i-1
if k!=0{d=d+(f| -32)
i=k
goto s
}
v= *_i32(a,uint32(b)+36)
l=v
goto p
a:return
q:Fn38023(m,n)
a=m.M
goto r
g:Fn13313(m,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+40)
Fn38023(m,A)
a=m.M
*_i32(a,uint32(b)+40)=0
goto h
i:Fn36601(m,p)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b))=0
goto j
k:D=int32(*_u8(a,uint32(l0)+16))
if D&1!=0{goto t
}
Fn11415(m,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
u: *_i32(a,uint32(b)+20)=0
goto l
t:Fn38023(m,g)
a=m.M
goto u
m:Fn38023(m,b)
a=m.M
goto n
}
func Fn5618(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,r,A,d int64
var B,c,s,C,e,D,f,b,E,F,g,G,t,H,l,n int32
var u,v,w,h,x,i,y,I,o,J,p,q,z,K,L,N int32
var O,P,j,Q,R int32
k=0
B=m.G0
c=B-16
m.G0=c
*_i64(a,uint32(c)+8)=k
s= *_i32(a,uint32(l0)+28)
if uint32(s-3)<=4294967293{goto f
}
f=l0+48
b= *(*int32)(unsafe.Add(a,_consts[55]))
E=int32(*_u8(a,uint32(l0)+56))
if E==8{goto g
}
o=b
h:if o!=0{goto i
}
Fn11503(m,9,1,0,18,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=c+16
return
f:Fn11502(m,1,2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
D=m.ExcPending
if D==0{goto b
}
a:return
c:Q=Fn5617(m,l1,f,d,j,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto b
j:A= *_i64(a,uint32(c)+8)
j=0
d=A
goto c
i:O= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,O+20,0,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
d:p=1
if s==p{goto k
}
q=l0- -64
z=int32(*_u8(a,uint32(l0)+72))
if z!=4{goto l
}
r= *_i64(a,uint32(q))
*_i64(a,uint32(c)+8)=r
j=0
d=r
goto c
g:if b==0{goto d
}
F= *_i32(a,uint32(f))
g= *_i32(a,uint32(F)+16)
if g==b{goto d
}
G=int32(*_u8(a,uint32(b)+16))
if G&1!=0{goto m
}
w=g
n:h= *_i32(a,uint32(w)+8)
x=base.B2i32(h==b)
if h==b{i=x
goto e
}
if h!=0{w=h
goto n
}
i=x
e:y=i
o:if y!=0{goto d
}
I= *(*int32)(unsafe.Add(a,_consts[55]))
o=I
goto h
m:t= *_i32(a,uint32(g)+312)
if t==0{goto p
}
H= *_i32(a,uint32(g)+328)
l=H
n=t-1
q:u= *_i32(a,uint32(l))
v=base.B2i32(u==b)
if u==b{i=v
goto e
}
if n!=0{l=l+4
n=n-1
goto q
}
i=v
goto e
p:y=0
goto o
k:j=p
d=k
goto c
r:K=Fn11526(m,q,c+8,2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto j
}
Fn11503(m,9,2,0,1,q)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
l:if z!=1{goto r
}
*_i64(a,uint32(c)+8)=0
j=p
d=k
goto c
}
func Fn5624(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,c,B,o,C,d,D,e,b,E,F,f,G,p,H,i int32
var j,q,r,s,g,t,h,u,I,k,J,K,L,l,N,O int32
var P,v,Q,w,n,x,R,S,y int32
var T,z,U int64
A=m.G0
c=A-16
m.G0=c
B= *_i32(a,uint32(l0)+28)
if B!=2{goto f
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[55]))
E=int32(*_u8(a,uint32(l0)+56))
if E==8{goto g
}
k=b
h:if k==0{goto i
}
K= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,K+20,0,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=c+16
return
f:o=2
Fn11502(m,o,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
D=m.ExcPending
if D==0{goto b
}
a:return
c:l=l0- -64
N=int32(*_u8(a,uint32(l0)+72))
if N==4{goto j
}
O=Fn11526(m,l,c+8,2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto e
}
v=0
Fn11503(m,9,2,v,v,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
g:if b==0{goto c
}
F= *_i32(a,uint32(e))
f= *_i32(a,uint32(F)+16)
if f==b{goto c
}
G=int32(*_u8(a,uint32(b)+16))
if G&1!=0{goto k
}
s=f
l:g= *_i32(a,uint32(s)+8)
t=base.B2i32(g==b)
if g==b{h=t
goto d
}
if g!=0{s=g
goto l
}
h=t
d:u=h
m:if u!=0{goto c
}
I= *(*int32)(unsafe.Add(a,_consts[55]))
k=I
goto h
k:p= *_i32(a,uint32(f)+312)
if p==0{goto n
}
H= *_i32(a,uint32(f)+328)
i=H
j=p-1
o:q= *_i32(a,uint32(i))
r=base.B2i32(q==b)
if q==b{h=r
goto d
}
if j!=0{i=i+4
j=j-1
goto o
}
h=r
goto d
n:u=0
goto m
i:Fn11503(m,9,1,0,18,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
e:w= *_i32(a,uint32(e))
n= *_i32(a,uint32(w-12))
if n==0{goto p
}
z= *_i64(a,uint32(c)+8)
if 0<=z{goto q
}
r: *_i32(a,uint32(l1)+8)=2
goto b
j:T= *_i64(a,uint32(l))
*_i64(a,uint32(c)+8)=T
goto e
p:x=0
Fn13876(m,x,9048848,x)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
s:U= *_i64(a,uint32(c)+8)
*_u32(a,uint32(w-8))=uint32(U)
*_i32(a,uint32(l1)+8)=3
goto b
q:if n==0{goto t
}
S= *_i32(a,uint32(n))
y=S
u:if z<base.I64_extend_i32_s(y){goto s
}
goto r
t:y=0
goto u
}
func Fn5844(m*base.Module){a:=m.M
var o,b,d,p,q,r,s,e,t,f,u,v,w,g,x,h int32
var y,c,i,z,j,A,B,C,D,k,l,n int32
o=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if o==0{goto b
}
c:return
b: *(*int64)(unsafe.Add(a,_consts[57]))=0
b=0
*(*int32)(unsafe.Add(a,_consts[58]))=b
d=28088176
p=Fn13251(m,d,9402912,3)
a=m.M
*(*uint8)(unsafe.Add(a,_consts[59]))=uint8(base.B2i32(p!=b))
q=Fn13251(m,d,9138593,4)
a=m.M
r=1
*(*uint8)(unsafe.Add(a,_consts[56]))=uint8(r)
*(*uint8)(unsafe.Add(a,_consts[60]))=uint8(base.B2i32(q!=b))
*(*uint16)(unsafe.Add(a,_consts[61]))=uint16(b)
Fn13253(m,27992512,5,4412,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=0
Fn13253(m,27992456,5,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=0
Fn13253(m,27992576,5,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if v==1{goto d
}
e: *(*int64)(unsafe.Add(a,_consts[63]))=0
n=0
*(*int32)(unsafe.Add(a,_consts[64]))=n
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(n)
goto c
a:return
d:w= *(*int32)(unsafe.Add(a,_consts[66]))
g=Fn11470(m,w,12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[67]))
if h!=0{goto f
}
g: *(*int32)(unsafe.Add(a,_consts[68]))=g
goto e
f:y= *(*int32)(unsafe.Add(a,_consts[69]))
c=y
i=h<<5
h:z=int32(*_u8(a,uint32(c+8)))
if z!=0{goto i
}
j:k=32
l=i-k
if l!=0{c=c+k
i=l
goto h
}
goto g
i:j= *_i32(a,uint32(c))
A= *_i32(a,uint32(j)+64)
B=Fn11470(m,A,16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(j)+264)
*_i32(a,uint32(g+D*12)+8)=B
goto j
}
func Fn5854(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,f,g,d,h,i,e,j,k,l,q,r,n,s,t int32
var o,u,v,c int32
_,_=s,u
p=m.G0
b=p-80
m.G0=b
if l2!=0{goto c
}
d:f=9
g=8693427
if l0!=0{goto e
}
h=g
i=f
f:if l1!=0{goto g
}
j=f
k=g
h: *_i32(a,uint32(b+32))=23307088
*_i32(a,uint32(b+28))=23305120
*_i32(a,uint32(b+20))=23305104
*_i32(a,uint32(b+16))=h
l=j+i+6643
*_i32(a,uint32(b+24))=l
*_i32(a,uint32(b)+12)=23304352
*_i32(a,uint32(b)+8)=23302368
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=23302352
q=Fn13852(m,l,8605485,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
c=q
a:m.G0=b+80
return c
c: *_i32(a,uint32(l2))=0
goto d
i:if l2==0{goto j
}
*_i32(a,uint32(b)+48)=e
o=0
u=Fn13850(m,l2,o,9025009,b+48)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
c=o
goto a
k:if l2==0{goto l
}
*_i32(a,uint32(b)+64)=d
n=0
s=Fn13850(m,l2,n,9024906,b- -64)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c=n
goto a
e:d= *_i32(a,uint32(l0)+16)
if 401<=uint32(d){goto k
}
h=l0+20
i=d
goto f
g:e= *_i32(a,uint32(l1)+16)
if 401<=uint32(e){goto i
}
j=e
k=l1+20
goto h
b:return 0
l:c=0
goto a
j:c=0
goto a
}
func Fn5866(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,o,p,q,r,s,e,t,b,f,g,h,u,v,w,c int32
var i,x,y,z,j,A,B,k,C,D,l,E,F,n,G,H int32
var I int32
_,_=u,x
d=1
*(*uint8)(unsafe.Add(a,_consts[70]))=uint8(d)
o=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if o==d{goto c
}
d:I=1
*(*uint8)(unsafe.Add(a,_consts[61]))=uint8(I)
return 0
c:p=0
*(*uint8)(unsafe.Add(a,_consts[71]))=uint8(p)
Fn13313(m,27992576)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[72]))=8
Fn13313(m,27992512)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[73]))=8
Fn13313(m,27992456)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[74]))=8
*(*int32)(unsafe.Add(a,_consts[64]))=0
e= *(*int32)(unsafe.Add(a,_consts[68]))
if e!=0{goto e
}
f:F=0
*(*uint8)(unsafe.Add(a,_consts[56]))=uint8(F)
n= *(*int32)(unsafe.Add(a,_consts[63]))
if n!=0{goto g
}
b: *(*int64)(unsafe.Add(a,_consts[63]))=0
H=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(H)
goto d
a:return 0
e:t= *(*int32)(unsafe.Add(a,_consts[66]))
if t!=0{goto h
}
l=e
i:Fn11415(m,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[68]))=0
goto f
h:b=8
f=0
j:g= *(*int32)(unsafe.Add(a,_consts[68]))
h= *_i32(a,uint32(g+b-8))
if h!=0{goto k
}
c=g
l:i= *_i32(a,uint32(b+c-4))
if i!=0{goto m
}
j=c
n:A= *_i32(a,uint32(j+b))
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=f+1
C= *(*int32)(unsafe.Add(a,_consts[66]))
if uint32(k)<uint32(C){b=b+12
f=k
goto j
}
D= *(*int32)(unsafe.Add(a,_consts[68]))
l=D
goto i
k:u=Fn11207(m,h,3)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[68]))
c=w
goto l
m:x=Fn11207(m,i,3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[68]))
j=z
goto n
g:Fn11415(m,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
goto b
}
func Fn5930(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,c,q,g,r,e,s,d,t,u,v,w,x,h,i,y int32
var j,k,z,A,B,l,b,C,D,E,F,G,H int32
var n,o,I,f int64
_=G
p=m.G0
c=p-32
m.G0=c
*_i64(a,uint32(c)+24)=0
q= *_i32(a,uint32(l0)+28)
if q!=1{goto f
}
d=l0+48
t=int32(*_u8(a,uint32(l0)+56))
switch t-4{case 0:goto g
default:case 5:goto h
}
w=Fn11526(m,d,c+24,1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w!=0{goto i
}
h=int32(*_u8(a,uint32(d)+8))
if h==10{goto j
}
j=d
k=h
k:switch k&255-2{case 0:goto l
case 1:goto m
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
case 16:goto y
case 17:goto z
default:l=8793884
}
A:b=l
a: *_i32(a,uint32(c)+16)=b
Fn10898(m,0,2,8757006,c+16)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D=int32(*_u8(a,uint32(l0)+56))
if D!=4{goto B
}
g:n= *_i64(a,uint32(d))
*_i64(a,uint32(c)+24)=n
f=n
d:if uint64(f)<2147483648{goto e
}
*_i32(a,uint32(c))=2147483647
Fn10898(m,0,2,9102127,c)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
*(*int32)(unsafe.Add(a,_consts[75]))=8
c:m.G0=c+32
return
f:g=1
Fn11502(m,g,g)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
s=m.ExcPending
if s==0{goto c
}
b:return
e:G=28254668
*(*int32)(unsafe.Add(a,_consts[12]))=59
*_i32(a,uint32(l1)+8)=2
H= *(*int32)(unsafe.Add(a,_consts[12]))
*(*int32)(unsafe.Add(a,_consts[75]))=H
goto c
i:I= *_i64(a,uint32(c)+24)
f=I
goto d
B:o=Fn13641(m,d,0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i64(a,uint32(c)+24)=o
f=o
goto d
h:u=Fn5931(m,d,c+24)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u!= -1{goto e
}
*_i32(a,uint32(l1)+8)=2
goto c
y:l=8787396
goto A
m:b=8879606
goto a
l:b=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:b=8524527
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
r:z= *_i32(a,uint32(j))
A= *_i32(a,uint32(z)+16)
B= *_i32(a,uint32(A)+4)
b=B+20
goto a
j:i= *_i32(a,uint32(d))
y=int32(*_u8(a,uint32(i)+16))
j=i+8
k=y
goto k
}
func Fn6036(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,q,r,s,i,t,e,u,f,g,c,j int32
var k,d,v,h,w,x,y,z,A,B int32
_,_=w,A
l=m.G0
b=l-96
m.G0=b
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+20
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+4)=b+16
*_i32(a,uint32(b))=b+92
o=Fn11538(m,n,8864221,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!= -1{goto b
}
c:m.G0=b+96
return
a:return
b:q=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if q!=0{goto d
}
e:i= *_i32(a,uint32(b)+56)
*(*int32)(unsafe.Add(a,_consts[76]))=i
t= *_i32(a,uint32(b)+52)
*(*int32)(unsafe.Add(a,_consts[77]))=t
e= *_i32(a,uint32(b)+48)
*(*int32)(unsafe.Add(a,_consts[78]))=e
if i&65280!=0{goto f
}
g:f= *_i32(a,uint32(b)+92)
if f!=0{goto h
}
h=0
i:w=28158636
x= *(*int32)(unsafe.Add(a,_consts[79]))
Fn38023(m,x)
a=m.M
*(*int32)(unsafe.Add(a,_consts[80]))=4548
*(*int32)(unsafe.Add(a,_consts[79]))=h
Fn14247(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto c
d:Fn14260(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn13803(m,27996072)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto e
f:u= *_i32(a,uint32(e))
*_i32(a,uint32(e))=u+1
goto g
j:z= *(*int32)(unsafe.Add(a,_consts[14]))
A=Fn37951(m,9722571,24,1,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:g=1
c=Fn37997(m,f)
a=m.M
j=c+g
if uint32(j)<=uint32(g){goto k
}
k=j
l:d=Fn38022(m,k)
a=m.M
if d==0{goto j
}
if c!=0{goto m
}
n:v=0
*_u8(a,uint32(d+c))=uint8(v)
h=d
goto i
k:k=g
goto l
m:base.MemoryCopy(m,d,f,c)
goto n
}
func Fn6051(m*base.Module,l0 int32){a:=m.M
var b,t,g,u,c,v,i,h,j,w,d,k,x,l,y,n int32
var z,e,o,A,p,B,C,D,q,E,f,r,F,s,G,H int32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto e
}
f:return
e:t= *_i32(a,uint32(b)+8)
if t!=0{goto g
}
h:f= *_i32(a,uint32(b))
r= *_i32(a,uint32(f)+4)
if r&64!=0{goto a
}
F= *_i32(a,uint32(f))
s=F-1
*_i32(a,uint32(f))=s
if s!=0{goto a
}
if r&128!=0{goto i
}
Fn11415(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
a:H= *_i32(a,uint32(b)+4)
Fn38023(m,H)
a=m.M
Fn38023(m,b)
a=m.M
goto f
g:g=0
j:u= *_i32(a,uint32(b)+4)
c=u+g*24
v= *_i32(a,uint32(c)+20)
if v!=0{goto k
}
l:e= *_i32(a,uint32(c))
o= *_i32(a,uint32(e)+4)
if o&64!=0{goto c
}
A= *_i32(a,uint32(e))
p=A-1
*_i32(a,uint32(e))=p
if p!=0{goto c
}
if o&128!=0{goto m
}
Fn11415(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
c:C= *_i32(a,uint32(c)+16)
Fn38023(m,C)
a=m.M
D= *_i32(a,uint32(c)+8)
Fn38023(m,D)
a=m.M
q=g+1
E= *_i32(a,uint32(b)+8)
if uint32(q)<uint32(E){g=q
goto j
}
goto h
k:i=0
h=i
j=i
n:w= *_i32(a,uint32(c)+16)
d= *_i32(a,uint32(w+h))
k= *_i32(a,uint32(d)+4)
if k&64!=0{goto d
}
x= *_i32(a,uint32(d))
l=x-1
*_i32(a,uint32(d))=l
if l!=0{goto d
}
if k&128!=0{goto o
}
Fn11415(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
d:n=j+1
z= *_i32(a,uint32(c)+20)
if uint32(n)<uint32(z){h=h+8
j=n
goto n
}
goto l
o:Fn38023(m,d)
a=m.M
goto d
b:return
m:Fn38023(m,e)
a=m.M
goto c
i:Fn38023(m,f)
a=m.M
goto a
}
func Fn6055(m*base.Module,l0 int32){a:=m.M
var i,b,j,c,k,l,n,o,d,p,q,e,r,s,t,f int32
var g,u,v,w,x,y,z,A,B,C,D int32
var h int64
_,_,_,_,_,_,_=k,n,p,r,u,w,A
i=m.G0
b=i-80
m.G0=b
*_i32(a,uint32(b)+76)=0
j= *_i32(a,uint32(l0)+88)
switch j-1{case 0:goto c
case 1:goto d
default:}
t= *_i32(a,uint32(l0)+8)
f=t+20
g= *_i32(a,uint32(l0)+12)
if g<0{goto e
}
*_i32(a,uint32(b)+20)=g
*_i32(a,uint32(b)+16)=f
w=Fn13850(m,b+76,0,8421551,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *(*int32)(unsafe.Add(a,_consts[81]))
z= *_i32(a,uint32(b)+76)
A=Fn11970(m,y,z,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+76)
Fn11415(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
m.G0=b+80
return
c:d= *_i32(a,uint32(l0)+176)
if d!=0{goto f
}
e=0
r=Fn13850(m,b+76,e,8897308,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
d:h= *_i64(a,uint32(l0)+128)
c= *_i32(a,uint32(l0)+176)
if c!=0{goto g
}
*_i64(a,uint32(b)+32)=h
n=Fn13850(m,b+76,0,9012283,b+32)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
g: *_i64(a,uint32(b)+48)=h
*_i32(a,uint32(b)+56)=c+20
k=Fn13850(m,b+76,0,9570175,b+48)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
f: *_i32(a,uint32(b)+64)=d+20
p=Fn13850(m,b+76,0,9568251,b- -64)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e: *_i32(a,uint32(b))=f
u=Fn13850(m,b+76,0,8421502,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
goto b
}
func Fn6357(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,z,b,A,g,B,e,C,D,h,i,E,j,f,F,G int32
var k,l,H,n,o,p,q,r,s,I,t,J,K,L,u,v int32
var N,O,P,w,Q,x,y,R,S,T,c int32
d=0
z=m.G0
b=z-32
m.G0=b
*_i32(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=0
A= *_i32(a,uint32(l0)+28)
if A!=2{goto e
}
e=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==6{goto f
}
h=1
i=Fn11520(m,e,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if i==0{n=e
o=h
goto g
}
j=i
h:f=l0- -64
F=int32(*_u8(a,uint32(l0)+72))
if F==6{goto i
}
k=2
l=Fn11520(m,f,k)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if l!=0{t=l
goto c
}
n=f
o=k
g:p=4
q=n
r=o
s=9
j:Fn11503(m,s,r,0,p,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c= -1
b:m.G0=b+32
return c
c:J=Fn37997(m,l2)
a=m.M
Fn6483(m,b+16,2,l2,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn6526(m,b+16,j,l1,l5)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
u=0
if l5!=0{goto k
}
v=u
l:Fn6526(m,b+16,t,l1,v)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if l5==0{goto d
}
O=int32(*_u16(a,uint32(l5)))
P=int32(*_u16(a,uint32(b)+14))
if O==P{goto d
}
w=0
Fn10898(m,w,2,8476503,w)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
x= -1
y= *_i32(a,uint32(b)+16)
if y==0{c=x
goto b
}
Fn11415(m,y)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=x
goto b
e:g=2
Fn11502(m,g,g)
a=m.M
B=m.ExcPending
if B==0{p=0
q=d
r=d
s=1
goto j
}
a:return 0
f:D= *_i32(a,uint32(e))
j=D
goto h
i:G= *_i32(a,uint32(f))
t=G
goto c
k:v=b+14
goto l
d:S= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=S
T= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=T
c=u
goto b
}
func Fn6405(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var R,b,c,f,S,n,T,g,o,p,h,i,q,r,U,s int32
var t,u,v,w,x,y,d,e,z,A,V,B,C,W,D,E int32
var X,F,G,Y,H,I,j,Z,aa,ab,J,ac,K,ad,ae,k int32
var L,af,N,O,P,ag,ah,ai,aj,Q,ak,al,am,l int32
var an,ao,ap,aq,ar int64
R=m.G0
b=R-32
m.G0=b
c= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=0
f=Fn11462(m,c<<4)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[53]))
T= *_i32(a,uint32(n)+28)
if uint32(T)<uint32(c){j= -1
goto b
}
g=0
if c==g{j=g
goto b
}
o=n+48
p=c&3
if p==0{goto f
}
h=f
i=o
q=p
g:an= *_i64(a,uint32(i))
r=8
U= *_i32(a,uint32(i+r))
*_i32(a,uint32(h+r))=U
*_i64(a,uint32(h))=an
s=16
t=i+s
u=h+s
v=q-1
if v!=0{h=u
i=t
q=v
goto g
}
w=u
x=t
y=c& -4
h:if uint32(c)<4{j=g
goto b
}
d=w
e=x
z=y
i:ao= *_i64(a,uint32(e))
A=8
V= *_i32(a,uint32(e+A))
*_i32(a,uint32(d+A))=V
*_i64(a,uint32(d))=ao
B=16
ap= *_i64(a,uint32(e+B))
C=24
W= *_i32(a,uint32(e+C))
*_i32(a,uint32(d+C))=W
*_i64(a,uint32(d+B))=ap
D=32
aq= *_i64(a,uint32(e+D))
E=40
X= *_i32(a,uint32(e+E))
*_i32(a,uint32(d+E))=X
*_i64(a,uint32(d+D))=aq
F=48
ar= *_i64(a,uint32(e+F))
G=56
Y= *_i32(a,uint32(e+G))
*_i32(a,uint32(d+G))=Y
*_i64(a,uint32(d+F))=ar
H= -64
I=z-4
if I!=0{d=d-H
e=e-H
z=I
goto i
}
j=g
b:if j== -1{goto c
}
if c<3{goto c
}
Z=int32(*_u8(a,uint32(f)+8))
if Z==6{goto j
}
c:Fn11415(m,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
l= -1
d:m.G0=b+32
return l
j:if l4!=0{goto k
}
J=0
l:Fn6483(m,b+16,c,9237906,5)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
K= *_i32(a,uint32(f))
ad= *_i32(a,uint32(K)+16)
Fn6484(m,b+16,K+20,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
k=f+16
L=c-1
m:Fn6527(m,b+16,k,l1,J)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if l4!=0{goto n
}
o:Q=L-1
if Q!=0{k=k+16
L=Q
goto m
}
Fn11415(m,f)
a=m.M
ak=m.ExcPending
if ak==0{al= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l2))=al
am= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3))=am
l=0
goto d
}
a:return 0
f:w=f
x=o
y=c
goto h
k:ab=65535
*_u16(a,uint32(l4))=uint16(ab)
J=b+14
goto l
n:N=int32(*_u16(a,uint32(b)+14))
O=int32(*_u16(a,uint32(l4)))
if O==65535{goto e
}
if N==O{goto e
}
P=0
Fn10898(m,P,2,9599697,P)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn11415(m,f)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+16)
Fn11415(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
l= -1
goto d
e: *_u16(a,uint32(l4))=uint16(N)
goto o
}
func Fn6420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,z,b,d,g,A,e,B,C,h,i,D,j,f,E,k int32
var F,G,l,n,o,p,q,r,s,H,t,u,I,J,K,v int32
var L,w,N,O,x int32
var y,P,Q int64
c=0
z=m.G0
b=z-32
m.G0=b
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=c
y=0
*_i64(a,uint32(b)+16)=y
*_i64(a,uint32(b)+8)=y
if uint32(d-3)<=4294967293{goto d
}
e=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B==6{goto e
}
h=1
i=Fn11520(m,e,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if i!=0{j=i
goto c
}
l=e
n=h
o=4
f:p=9
q=l
r=o
s=n
g:Fn11503(m,p,s,0,r,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
x= -1
h:m.G0=b+32
return x
b:t=2
if d==t{goto i
}
u=1
j:I=Fn37997(m,l2)
a=m.M
Fn6483(m,b+16,u,l2,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn6526(m,b+16,j,l1,l5)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
v=0
if d==2{goto k
}
w=v
l:N= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=N
O= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=O
*_i32(a,uint32(l6))=w
x=v
goto h
d:g=1
Fn11502(m,g,2)
a=m.M
A=m.ExcPending
if A==0{p=g
q=c
r=c
s=c
goto g
}
a:return 0
c:if d==1{goto b
}
f=l0- -64
E=int32(*_u8(a,uint32(l0)+72))
if E==4{goto m
}
k=2
F=Fn11526(m,f,b+8,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto b
}
l=f
n=k
o=0
goto f
e:C= *_i32(a,uint32(e))
j=C
goto c
m:P= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=P
goto b
i:u=t
goto j
k:Q= *_i64(a,uint32(b)+8)
Fn6521(m,b+16,Q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
w= -559038242
goto l
}
func Fn7061(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,b,u,v,e,w,g,x,y,h,z,A,i,B int32
var j,C,D,k,l,n,c,E,o,F,G,H,f,p,d,I int32
var J,q int32
_=G
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
b=t-16
m.G0=b
u= *_i32(a,uint32(l0)+28)
if u!=0{goto d
}
e= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(e-16))
if w==0{goto e
}
A=int32(*_u8(a,uint32(e-24)))
if A==0{goto a
}
i= *_i32(a,uint32(e-32))
B= *_i32(a,uint32(i)+20)
j= *_i32(a,uint32(B)+84)
if j==0{goto a
}
C=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,i,b+12,b+8,b+4,1)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C!=0{goto a
}
k= *_i32(a,uint32(b)+8)
if k==0{goto a
}
l= *_i32(a,uint32(b)+12)
if l==0{goto f
}
c=l
g:E= *_i32(a,uint32(c)+16)
if E&268435456!=0{goto h
}
o=27996664
i:F= *_i32(a,uint32(o))
G=Fn11547(m,l1,F)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
f= *_i32(a,uint32(l1))
*_i32(a,uint32(f-8))=0
*_i32(a,uint32(f-16))=c
*_i32(a,uint32(f-12))=c
p= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+4)
*_i32(a,uint32(p)+32)=d
I=int32(*_u8(a,uint32(d)+4))
if I&64!=0{goto j
}
J= *_i32(a,uint32(d))
*_i32(a,uint32(d))=J+1
q=262
k: *_i32(a,uint32(p)+40)=q
a:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
v=m.ExcPending
if v==0{goto a
}
b:return
e:g= *(*int32)(unsafe.Add(a,_consts[82]))
if g!=0{goto l
}
m:h=0
Fn13876(m,h,8521472,h)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto a
l:x= *_i32(a,uint32(g)+16)
y= *(*int32)(unsafe.Add(a,_consts[83]))
if x==y{goto a
}
goto m
f:n= *_i32(a,uint32(k)+12)
if n==0{goto a
}
c=n
goto g
h:o=27996660
goto i
j:q=6
goto k
}
func Fn7282(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,f,g,v,w,h,x,y,z,i,j,A int32
var d,k,B,C,c,D,e,E,l,n,o,F,G,H,I,J int32
var K,p,q int32
_=J
r=m.G0
b=r-16
m.G0=b
s= *_i32(a,uint32(l0)+28)
if s!=0{goto e
}
u= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(u-16))
if f==0{goto f
}
y=Fn13254(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=y
i= *(*int32)(unsafe.Add(a,_consts[84]))
j= *_i32(a,uint32(i)+20)
if j==0{goto b
}
A= *_i32(a,uint32(i)+16)
d=A
k=j<<5
g:B=int32(*_u8(a,uint32(d+8)))
if B==0{goto c
}
C= *_i32(a,uint32(f)+84)
c= *_i32(a,uint32(d))
D= *_i32(a,uint32(c)+12)
if C!=int32(uint32(D)>>8){goto c
}
e= *_i32(a,uint32(c))
E= *_i32(a,uint32(c)+4)
l= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=l
*_i32(a,uint32(b)+4)=E
*_i32(a,uint32(b))=e
if l&65280==0{goto d
}
n= *_i32(a,uint32(e)+4)
if n&15!=8{goto h
}
o=0
i:if o==0{goto j
}
Fn13807(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d:H= *_i32(a,uint32(l1))
I= *_i32(a,uint32(c)+16)
J=Fn13286(m,H,I,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c:p=32
q=k-p
if q!=0{d=d+p
k=q
goto g
}
b:m.G0=b+16
return
e:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto b
}
a:return
f:g= *(*int32)(unsafe.Add(a,_consts[82]))
if g!=0{goto k
}
l:h=0
Fn13876(m,h,8521472,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
k:v= *_i32(a,uint32(g)+16)
w= *(*int32)(unsafe.Add(a,_consts[83]))
if v==w{goto b
}
goto l
h:o=n&128
goto i
j:F= *_i32(a,uint32(e))
*_i32(a,uint32(e))=F+1
goto d
}
func Fn7417(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,b,h,e,i,j,k,l,n,o,p,d,q,r,s,t int32
var f,u,v,w,x,c int32
var y int64
g=m.G0
b=g-48
m.G0=b
if l5!=16{goto c
}
h=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if h&1==0{goto c
}
e=0
Fn13876(m,e,8767830,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c= -1
b:m.G0=b+48
return c
c:j= *(*int32)(unsafe.Add(a,_consts[85]))
if j==2{goto f
}
if l5==8{goto d
}
l=int32(*(*uint8)(unsafe.Add(a,_consts[87])))
if l&1==0{goto d
}
Fn7365(m,8485191)
a=m.M
n=m.ExcPending
if n==0{c= -1
goto b
}
a:return 0
f:Fn7367(m,2,8875545)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c= -1
goto b
d: *_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+36)=0
o=int32(*_i8(a,uint32(l1)+20))
if 57<o{goto e
}
p= *_i32(a,uint32(l1)+16)
d=0
q=Fn13637(m,l1+20,p,b+40,d,d,b+36,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==4{goto g
}
s= *_i32(a,uint32(b)+36)
if s==0{goto e
}
*_i64(a,uint32(b)+16)=9223372034707292159
Fn10898(m,0,2,9012513,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c= -1
goto b
g:y= *_i64(a,uint32(b)+40)
if 9223372034707292160<=uint64(y){goto h
}
w=Fn13427(m,l0,l1,l2,l3,l4,l5)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=w
goto b
e:f=0
Fn10898(m,f,2,8482185,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c= -1
goto b
h: *_i64(a,uint32(b))=9223372034707292159
Fn10898(m,0,2,9012513,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= -1
goto b
}
func Fn7541(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,k,c,l,b,n,o,p,q,r,s,t,u,v,g,e int32
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,K,d int32
var L,N,h,O int32
var P,Q,i float64
var j int64
_,_,_,_=o,t,y,J
f=0
k=m.G0
c=k-16
m.G0=c
l= *_i32(a,uint32(l3)+32)
b=Fn15378(m,l,f,9205761,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn15399(m,l3,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if l1==0{goto c
}
q=int32(*_u8(a,uint32(l1)+8))
switch q-1{case 0:goto c
default:case 4:goto d
}
Q=Fn13654(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=Q
e:j= *(*int64)(unsafe.Add(a,_consts[88]))
if j<0{goto f
}
g=base.I32_wrap_i64(j)
g:e=Fn11465(m,g,1,33)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[88]))
y=Fn13800(m,i,x,46,69,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn37997(m,e)
a=m.M
Fn15428(m,b,e,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn11415(m,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l2!=1{goto b
}
D= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(c)+8)=0
Fn7537(m,b,E,D,c+8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(c)+8)
H=Fn7534(m,b,8991167)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn15420(m,b,H,8922776,G+20)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d= *_i32(a,uint32(c)+8)
if d==0{goto b
}
L=int32(*_u8(a,uint32(d)+4))
if L&64!=0{goto b
}
N= *_i32(a,uint32(d))
h=N-1
*_i32(a,uint32(d))=h
if h!=0{goto b
}
Fn11415(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=c+16
return b
a:return 0
d:P= *_f64(a,uint32(l1))
i=P
goto e
c:if l2!=1{goto b
}
r=Fn7534(m,b,8991167)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn15420(m,b,r,8796988,8879606)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f:g=17
goto g
}
func Fn7785(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,j,A,k,B,f,C,l,D,E,n,o,p,q,F int32
var G,g,r,H,s,t,u,v,w,I,J,K,h,i,c,d int32
var L,x,N int32
var y,O,e int64
z=m.G0
b=z-16
m.G0=b
j=1
A= *_i32(a,uint32(l0)+28)
if A!=j{goto d
}
f=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==4{goto e
}
l=1
D=Fn11526(m,f,b+8,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto f
}
n=l
o=f
p=9
g:q=0
Fn11503(m,p,n,q,q,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+16
return
c:if uint64(e-2147483648)<=18446744069414584319{goto h
}
g=base.I32_wrap_i64(e)
if e<= -10001{goto i
}
t= *(*int32)(unsafe.Add(a,_consts[15]))
if t==0{goto j
}
v=t
k:if uint32(g)<=76{goto l
}
w=0
m:I=int32(*_u16(a,uint32(w<<1)+uint32(_consts[16])))
J= *_i32(a,uint32(v)+20)
K=Fn37851(m,I+26781896,J)
a=m.M
h=K
n:if h!=0{goto o
}
i=9844351
p:c=Fn37997(m,i)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
x=d+20
if c!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
N=0
*_u8(a,uint32(c+x))=uint8(N)
goto b
f:O= *_i64(a,uint32(b)+8)
e=O
goto c
d:k=1
Fn11502(m,k,k)
a=m.M
B=m.ExcPending
if B==0{n=0
o=0
p=j
goto g
}
a:return
e:y= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=y
e=y
goto c
h: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,1,9101494,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:r= -10000-g-1
if uint32(r)<=3{goto s
}
s=8646096
t:h=s
goto n
s:H= *_i32(a,uint32(r<<2)+uint32(_consts[89]))
s=H
goto t
j:u=28255024
*(*int32)(unsafe.Add(a,_consts[15]))=u
v=u
goto k
l:w=g
goto m
o:i=h
goto p
q:base.MemoryCopy(m,x,i,c)
goto r
}
func Fn7798(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,o,b,p,q,r,s,t,u,i,j,v,c,w,x,g int32
var k,y,d,z,A,h,l,B,n,e int32
f=0
o=m.G0
b=o-176
m.G0=b
*_i32(a,uint32(b)+168)=4
*_i32(a,uint32(l1))=l0
*_i32(a,uint32(b)+28)=128
p=Fn14029(m,l0,2147483647,39,b+172,b+168)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{goto c
}
s=Fn14026(m,l0,b+32,b+28)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s!=0{goto d
}
u=int32(*_u16(a,uint32(b)+32))
i=u
e: *_i32(a,uint32(l1)+4)=i
j=Fn14043(m,l0,3,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if j!= -1{goto f
}
c= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(l1)+8)=c
*(*int32)(unsafe.Add(a,_consts[90]))=c
if c==6{e=f
goto a
}
if c==26{e=f
goto a
}
if c<= -10001{goto g
}
x=Fn37789(m,c)
a=m.M
g=x
h:if g!=0{goto i
}
k=9844351
j: *_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=8892280
Fn10898(m,0,2,8631619,b)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
e=f
a:m.G0=b+176
return e
f:n=1
*_i32(a,uint32(l1)+12)=int32(uint32(j^-1)>>2)&n
e=n
goto a
d:d= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(l1)+8)=d
*(*int32)(unsafe.Add(a,_consts[90]))=d
if d==6{e=f
goto a
}
if d==26{e=f
goto a
}
if d<= -10001{goto k
}
A=Fn37789(m,d)
a=m.M
h=A
l:if h!=0{goto m
}
l=9844351
n: *_i32(a,uint32(b)+24)=l
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=8409442
Fn10898(m,0,2,8631619,b+16)
a=m.M
B=m.ExcPending
if B==0{e=f
goto a
}
b:return 0
c:r= *_i32(a,uint32(b)+172)
i=r
goto e
g:w=Fn14059(m,-10000-c)
a=m.M
g=w
goto h
i:k=g
goto j
k:z=Fn14059(m,-10000-d)
a=m.M
h=z
goto l
m:l=h
goto n
}
func Fn7935(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,h,b,i,j,k,l,n,o,d,c,p,g,q,r,s int32
var t,u,v,w,x,y,z,e,A,B,C,D,E int32
_=C
f=0
h=m.G0
b=h-48
m.G0=b
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+24)=f
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+40
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+12)=b+24
j=Fn11538(m,i,8527515,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto c
}
o= *_i32(a,uint32(b)+28)
d=int32(uint32(o)>>1)
c=Fn11462(m,(d+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
q= *_i32(a,uint32(b)+40)
r= *_i32(a,uint32(b)+28)
s= *_i32(a,uint32(b)+36)
t=Fn37030(m,g,d,q,r,s,b+32,b+44)
a=m.M
if t==0{goto d
}
e:Fn11415(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[91]))
Fn11514(m,y,1,8849001,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+48
return
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[82]))
Fn7880(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
f:e= *_i32(a,uint32(b)+32)
if uint32(d)<uint32(e){goto g
}
*_i32(a,uint32(c)+16)=e
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
E=0
*_u8(a,uint32(e+g))=uint8(E)
goto b
d:u= *_i32(a,uint32(b)+44)
v= *_i32(a,uint32(b)+40)
w= *_i32(a,uint32(b)+28)
if u==v+w{goto f
}
goto e
g:Fn11415(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[91]))
C=Fn11970(m,B,8435638,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
goto b
}
func Fn8020(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,s,t,u,d,v,w,f,g,h,i,j,x,k int32
var y,z,A,l,B,C,n,e,D,c,E,F,o,G,H,p int32
_=G
q=m.G0
b=q-48
m.G0=b
r=1
*_u8(a,uint32(b)+27)=uint8(r)
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
*_i32(a,uint32(b)+20)=b+27
t=Fn11538(m,s,9136227,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
d= *_i32(a,uint32(b)+28)
v=int32(*_u8(a,uint32(d)+8))
switch v-6{case 0:goto d
default:case 2:goto e
}
Fn11508(m,1,34,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+48
return
a:return
c:B=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=B
n= *_i32(a,uint32(l)+8)
if n==0{goto b
}
e=n
f:D= *_i32(a,uint32(l1))
c= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+32)=c
E=int32(*_u8(a,uint32(c)+4))
if E&64!=0{goto g
}
F= *_i32(a,uint32(c))
*_i32(a,uint32(c))=F+1
o=262
h: *_i32(a,uint32(b)+40)=o
G=Fn13284(m,D,c,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
p= *_i32(a,uint32(e)+8)
if p!=0{e=p
goto f
}
goto b
e:z= *_i32(a,uint32(d))
A= *_i32(a,uint32(z)+16)
l=A
goto c
d:f= *_i32(a,uint32(d))
g=0
h=int32(*_u8(a,uint32(b)+27))
if h!=0{goto i
}
i=128
j:j=Fn12027(m,f,g,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if j!=0{l=j
goto c
}
*_i32(a,uint32(b))=f
if h!=0{goto k
}
k=9844351
l: *_i32(a,uint32(b)+4)=k
Fn10898(m,0,2,8605433,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:i=g
goto j
k:k=9075974
goto l
g:o=6
goto h
}
func Fn8026(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,c,g,r,s,h,t,u,d,i,v,w int32
var f,j,x,y,k,e,z,A,B,l int32
var C int64
n=m.G0
b=n-16
m.G0=b
*_i32(a,uint32(b)+12)=0
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
p=Fn11538(m,o,9602890,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!= -1{goto c
}
d:m.G0=b+16
return
a:return
c:c= *(*int32)(unsafe.Add(a,_consts[92]))
g= *_i32(a,uint32(b)+12)
if g!=0{goto e
}
if c==0{goto f
}
w= *_i32(a,uint32(c)+4)
f=c
j=w
g:if j&64==0{goto h
}
i: *_i32(a,uint32(l1))=f
y=int32(*_u8(a,uint32(f)+4))
if y&64!=0{goto j
}
k=262
k:l=k
l: *_i32(a,uint32(l1)+8)=l
goto d
f:e=Fn11437(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(e)+16)=9
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
A=0
*_u8(a,uint32(e)+29)=uint8(A)
*_i32(a,uint32(l1))=e
C= *(*int64)(unsafe.Add(a,_consts[93]))
*_i64(a,uint32(e)+20)=C
B=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
*_u8(a,uint32(e)+28)=uint8(B)
l=262
goto l
e:if c==0{d=g
goto b
}
r=int32(*_u8(a,uint32(c)+4))
if r&64!=0{d=g
goto b
}
s= *_i32(a,uint32(c))
h=s-1
*_i32(a,uint32(c))=h
if h!=0{d=g
goto b
}
Fn11415(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+12)
d=u
b:i= *_i32(a,uint32(d)+4)
if i&64==0{goto m
}
n: *(*int32)(unsafe.Add(a,_consts[92]))=d
f=d
j=i
goto g
m:v= *_i32(a,uint32(d))
*_i32(a,uint32(d))=v+1
goto n
h:x= *_i32(a,uint32(f))
*_i32(a,uint32(f))=x+1
goto i
j:k=6
goto k
}
func Fn8088(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,e,f,g,h,p,q,r,i,j,k,s,l,t,u,n int32
var v,w,b,x,y,d,z,A,B,C,D,E,c int32
var F int64
o=m.G0
e=o-16
m.G0=e
f=l0-56
g=l0-24
h= *_i32(a,uint32(g))
if h==0{goto d
}
if l2!=3{j=h
goto e
}
f:q=Fn8038(m,1,l0,l1,0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q==0{c=28089048
goto a
}
i= *_i32(a,uint32(g))
if i==0{goto c
}
j=i
e:if l1==0{goto g
}
k=l1
h:s= *_i32(a,uint32(l0)+16)
l=0
Fn12023(m,j,l0,s,l3,1,k,l,l)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u=int32(*_u8(a,uint32(l3)+8))
if u!=0{goto i
}
n=28089048
j:c=n
a:m.G0=e+16
return c
c:B= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(B)+4)
D=Fn8042(m,f,C,l1,l2)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
c=D
goto a
k:v= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(v)+4)
b=Fn8042(m,f,w,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if 5<uint32(l2){c=b
goto a
}
if int32(1)<<(uint(l2)%32)&38==0{c=b
goto a
}
y=int32(*_u8(a,uint32(b)+8))
if y==10{c=b
goto a
}
if b==28089048{c=b
goto a
}
d=Fn11437(m)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i64(a,uint32(d))=111669149697
F= *_i64(a,uint32(b))
A= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=A
*_i64(a,uint32(d)+8)=F
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=d
c=b
goto a
d:if l2!=3{goto k
}
p= *_i32(a,uint32(l0-16))
if p!=0{goto f
}
goto c
b:return 0
g: *_i32(a,uint32(e)+8)=0
k=e
goto h
i:n=l3
goto j
}
func Fn8202(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,c,r,s,t,u,e,v,w,f,g,x,y,z,A int32
var h,i,d,B,C,j,D,k,E,F int32
var G,H,l,n,o,I,p,J int64
q=m.G0
b=q-16
m.G0=b
c= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
s=Fn11538(m,r,8805266,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(c-4128))
if u==0{goto d
}
G= *_i64(a,uint32(b)+8)
if G<0{goto e
}
f=l0+16
g=c-4168
Fn8171(m,f,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
H= *_i64(a,uint32(b)+8)
if H<=0{goto b
}
l=0
f:y=Fn8172(m,f,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!= -1{goto g
}
I= *_i64(a,uint32(b)+8)
p=I
h:if p<=0{goto b
}
A=int32(*_u8(a,uint32(c-4144)))
if A&2!=0{goto b
}
h=c-4088
J= *_i64(a,uint32(h))
*_i64(a,uint32(h))=J+1
i=c-4096
d= *_i32(a,uint32(i))
if d!=0{goto i
}
j:k=c-4104
E=int32(*_u8(a,uint32(k)))
if E==0{goto b
}
Fn13803(m,c-4112)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(k))=0
b:m.G0=b+16
return
a:return
d:e=0
Fn13876(m,e,9022530,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
e:Fn11511(m,1,9434711,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:n=l+1
o= *_i64(a,uint32(b)+8)
if n<o{l=n
goto f
}
p=o
goto h
i:B=int32(*_u8(a,uint32(d)+4))
if B&64!=0{goto c
}
C= *_i32(a,uint32(d))
j=C-1
*_i32(a,uint32(d))=j
if j!=0{goto c
}
Fn11415(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c: *_i32(a,uint32(i))=0
goto j
}
func Fn8492(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,s,c,t,u,v,h,w,i,x,y,d,e,j int32
var z,f,g,A,B,C,k,D,l,E,n,F,G,o,p,H int32
var I,J,K,L,N,O,P,Q,R int32
_,_,_,_=B,F,I,Q
q=m.G0
b=q-32
m.G0=b
r= *_i32(a,uint32(l0)+28)
if r!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
t=Fn13254(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=t
v= *_i32(a,uint32(c+-64))
h=Fn13257(m,v<<1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=h
i= *_i32(a,uint32(c-68))
if i!=0{goto c
}
d:H= *_i32(a,uint32(l1))
I=Fn13301(m,H,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn13540(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn13345(m,K,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=N
P= *_i32(a,uint32(l1))
Q=Fn13301(m,P,b+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e:m.G0=b+32
return
b:Fn11501(m)
a=m.M
s=m.ExcPending
if s==0{goto e
}
a:return
c:x= *_i32(a,uint32(c-80))
y= *_i32(a,uint32(c-72))
d=y
e=h
j=i
f:z=int32(*_u8(a,uint32(d+8)))
if z!=0{goto g
}
o=e
h:p=j-1
if p!=0{d=d+(32-x<<2&16)
e=o
j=p
goto f
}
goto d
g:f= *_i32(a,uint32(d))
g= *_i32(a,uint32(f))
A= *_i32(a,uint32(g))
*_i32(a,uint32(g))=A+1
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=g
B=Fn13301(m,e,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k=f+8
D=int32(*_u8(a,uint32(f)+17))
if D!=0{goto i
}
j:n= *_i32(a,uint32(b)+16)
F=Fn13301(m,n,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
o=n
goto h
i:l= *_i32(a,uint32(k))
E= *_i32(a,uint32(l))
*_i32(a,uint32(l))=E+1
goto j
}
func Fn8821(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,z,c,o,d,A,p,e,B,f,C,D,q,r,E,s int32
var g,F,t,u,v,w,h,i,j,k,G,H,I,J,l,K int32
var L,x,n,N,O,y,P,Q,R,S int32
b=0
z=m.G0
c=z-16
m.G0=c
o=1
d= *_i32(a,uint32(l0)+28)
if uint32(d)<=uint32(o){goto e
}
p=l0+48
e=9
B=int32(*_u8(a,uint32(l0)+56))
if B!=e{goto f
}
f=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==6{goto g
}
q=2
r=Fn11520(m,f,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if r!=0{s=r
goto c
}
u=q
v=e
w=4
h:h=u
i=f
j=v
k=w
d:Fn11503(m,j,h,0,k,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=c+16
return
i:H= *_i32(a,uint32(p))
I= *(*int32)(unsafe.Add(a,_consts[95]))
J= *(*int32)(unsafe.Add(a,_consts[96]))
l=Fn13503(m,H,8949147,I,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if l==0{goto b
}
Fn11185(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
x=0
n=Fn11221(m,l,x,x,c+12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn11188(m,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if n==0{goto j
}
if g!=0{goto k
}
y=0
l:P=Fn9189(m,n,s+20,g,y,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn11415(m,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if P!= -3{goto b
}
Fn11495(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
e:Fn11502(m,2,-1)
a=m.M
A=m.ExcPending
if A==0{h=0
i=b
j=1
k=b
goto d
}
a:return
f:h=o
i=p
j=e
k=14
goto d
c:g=d-2
F=int32(*_u8(a,uint32(l0)+27))
if F&8==0{goto i
}
if g!=0{goto m
}
t=2
n:u=t
v=10
w=b
goto h
g:D= *_i32(a,uint32(f))
s=D
goto c
m:t=d
goto n
j: *_i32(a,uint32(l1)+8)=2
goto b
k:y=l0+80
goto l
}
func Fn9088(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,k,l,n,o,p,q,r,s,b,t,e,u,v,w,c int32
var x,f,y,d,z,g,A int32
var h,i float64
j=int32(*_u8(a,uint32(l2)+8))
if j!=5{goto c
}
h= *_f64(a,uint32(l2))
if base.F64_eq(h,h)!=0{goto c
}
Fn11511(m,2,9251891,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
c:l=int32(*_u8(a,uint32(l3)+8))
if l!=5{goto d
}
i= *_f64(a,uint32(l3))
if base.F64_eq(i,i)!=0{goto d
}
Fn11511(m,3,9251891,0)
a=m.M
n=m.ExcPending
if n==0{return
}
a:return
d:o=Fn13685(m,l3,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto e
}
r=Fn13685(m,l3,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto f
}
v=Fn13685(m,l1,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto g
}
d= *_i32(a,uint32(l1))
z= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=g
*_i32(a,uint32(l0)+4)=z
*_i32(a,uint32(l0))=d
if g&65280==0{goto b
}
A= *_i32(a,uint32(d))
*_i32(a,uint32(d))=A+1
b:return
e:Fn11511(m,2,9512607,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
f:b= *_i32(a,uint32(l3))
t= *_i32(a,uint32(l3)+4)
e= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+4)=t
*_i32(a,uint32(l0))=b
if e&65280==0{goto b
}
u= *_i32(a,uint32(b))
*_i32(a,uint32(b))=u+1
return
g:c= *_i32(a,uint32(l2))
x= *_i32(a,uint32(l2)+4)
f= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0)+4)=x
*_i32(a,uint32(l0))=c
if f&65280==0{goto b
}
y= *_i32(a,uint32(c))
*_i32(a,uint32(c))=y+1
return
}
func Fn9511(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,D,E,i,s,t,F,d,u,l,e int32
var n,o,g,v,G,H int32
var I,f,J,K,L,w,p,h,j,q,N,O,r,c,k,P int64
var x,Q int64
y=m.G0
b=y-48
m.G0=b
z= *_i32(a,uint32(l0)+28)
A= *(*int32)(unsafe.Add(a,_consts[97]))
*_i32(a,uint32(b)+20)=A
*_i32(a,uint32(b)+16)=b+44
*_i32(a,uint32(b)+24)=b+32
B=Fn11538(m,z,8805101,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B!=0{goto c
}
D= *_i32(a,uint32(b)+44)
E= *_i32(a,uint32(D))
i=E-8
s= *_i32(a,uint32(i))
if s==0{goto d
}
Fn14141(m,s)
a=m.M
d= *_i32(a,uint32(i))
I= *_i64(a,uint32(b)+32)
Fn14139(m,d,0,40)
a=m.M
f= -1
J= *_i64(a,uint32(d)+8)
if uint64(J)<40{c=f
goto a
}
K= *_i64(a,uint32(d)+16)
L=Fn14138(m,d)
a=m.M
if uint64(L)<uint64(K){c=f
goto a
}
w= *_i64(a,uint32(d)+16)
p= *_i64(a,uint32(d)+8)
if uint64(w)<=uint64(p){c=f
goto a
}
if uint64(w-p)<32{c=f
goto a
}
h=p
e:u=base.I32_wrap_i64(h)
Fn14139(m,d,u,24)
a=m.M
l=d+u
j= *_i64(a,uint32(l)+16)
if uint64(j)<32{c=f
goto a
}
q= *_i64(a,uint32(d)+16)
if uint64(q-h)<uint64(j){c=f
goto a
}
N= *_i64(a,uint32(l)+8)
if uint64(j-24)<uint64(N){c=f
goto a
}
O= *_i64(a,uint32(l))
if I!=O{goto f
}
c=h
a:e= *_i32(a,uint32(i))
if c!= -1{goto g
}
Fn14142(m,e)
a=m.M
Q= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b))=Q
Fn10898(m,0,2,8457390,b)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
c:m.G0=b+48
return
b:return
d:t=0
Fn13876(m,t,9023170,t)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto c
f:r=h+j
if uint64(q)<=uint64(r){c=f
goto a
}
if uint64(q-r)<32{c=f
goto a
}
h=r
goto e
g:n=base.I32_wrap_i64(c)
o=e+n
k= *_i64(a,uint32(o)+16)
P= *_i64(a,uint32(e)+24)
*_i64(a,uint32(e)+24)=k+P
x= *_i64(a,uint32(e)+16)
*_i64(a,uint32(e)+16)=x-k
g=base.I32_wrap_i64(x-(c+k))
if g!=0{goto h
}
i:Fn14140(m,e,0,40)
a=m.M
G= *_i32(a,uint32(i))
Fn14142(m,G)
a=m.M
*_i32(a,uint32(l1)+8)=3
goto c
h:v=base.I32_wrap_i64(k)
Fn14139(m,e,v+n,g)
a=m.M
if g!=0{goto j
}
k:Fn14140(m,e,n,g)
a=m.M
goto i
j:base.MemoryCopy(m,o,o+v,g)
goto k
}
func Fn9539(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,h,q,r,s,e,t,u,i,f,v,w int32
var j,x,y,z,A,B,C,g,c,d,D,k,E int32
l=m.G0
b=l-48
m.G0=b
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[98]))
*_i32(a,uint32(b)+20)=p
*_i32(a,uint32(b)+16)=b+36
*_i32(a,uint32(b)+24)=b+44
*_i32(a,uint32(b)+28)=b+40
if o==8{goto c
}
h=0
d:q=Fn11539(m,n,h,8603560,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto b
}
s= *_i32(a,uint32(b)+44)
e= -32
e:t= *_i32(a,uint32(e)+uint32(_consts[99]))
u=Fn14444(m,s,t)
a=m.M
if u==0{goto f
}
i=e+32
if uint32(i)<=3295{e=i
goto e
}
f=0
g:if f==0{goto h
}
if f==0{goto i
}
A= *_i32(a,uint32(f))
B=Fn14774(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=B
j:if g!=0{goto k
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
c:h=l0+16
goto d
a:return
f:f=e+24002336
goto g
h:v=int32(*_u8(a,uint32(l0)+24))
w= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b))=w
if v==8{goto l
}
j=2
m:Fn11511(m,j,8759936,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
l:j=1
goto m
i:y=Fn14774(m,104)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=y
goto j
k:c=Fn37997(m,g)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
E=0
*_u8(a,uint32(c+k))=uint8(E)
goto b
n:base.MemoryCopy(m,k,g,c)
goto o
}
func Fn9860(m*base.Module,l0 int32)int32{a:=m.M
var j,G,k,b,s,h,e,i,t,c,d,u,l,v,n,w int32
var x,y,z,H,A,o,B,C,D,E,f,p,I,J,K,F int32
var g,L,q,r int32
j=l0+20
G=Fn37997(m,j)
a=m.M
k=G+1
b=Fn38022(m,k)
a=m.M
if b==0{goto c
}
if k==0{goto c
}
base.MemoryCopy(m,b,j,k)
c:s=Fn37997(m,b)
a=m.M
if s!=0{goto e
}
D=b
f:E=0
*_u8(a,uint32(D))=uint8(E)
f=Fn38006(m,b,9439286)
a=m.M
if f==E{g=j
goto b
}
p=f+7
I=int32(*_u8(a,uint32(f)+7))
if I!=47{g=p
goto b
}
J=int32(*_u8(a,uint32(f)+8))
if J==0{g=p
goto b
}
K=int32(*_u8(a,uint32(f)+9))
if K==58{goto g
}
F=p
h:g=F
b:L=Fn37997(m,g)
a=m.M
q=L+1
r=Fn38022(m,q)
a=m.M
if r==0{goto d
}
if q==0{goto d
}
base.MemoryCopy(m,r,g,q)
d:Fn38023(m,b)
a=m.M
return r
e:h=b
e=b
i=s
i:t=int32(*_u8(a,uint32(e)))
if i<3{goto a
}
if t&255!=37{goto a
}
c=int32(*_i8(a,uint32(e)+1))
if base.B2i32(uint32(c-48)<10)|base.B2i32(uint32(c|32-97)<6)==0{goto a
}
d=int32(*_i8(a,uint32(e)+2))
if base.B2i32(uint32(d-48)<10)|base.B2i32(uint32(d|32-97)<6)==0{goto a
}
if uint32(c-65)<=25{goto j
}
l=c
k:if uint32(d-65)<=25{goto l
}
n=d
m:w=n-48
if uint32(w)<10{goto n
}
x=n+169
o:y=l-48
if uint32(y)<10{goto p
}
z=l-87
q:H=x+z<<4
*_u8(a,uint32(h))=uint8(H)
A=e+2
o=i-3
r:B=1
C=h+B
if o!=0{h=C
e=A+B
i=o
goto i
}
D=C
goto f
a: *_u8(a,uint32(h))=uint8(t)
A=e
o=i-1
goto r
j:if uint32(c-65)<26{goto s
}
u=c
t:l=u
goto k
s:u=c|32
goto t
l:if uint32(d-65)<26{goto u
}
v=d
v:n=v
goto m
u:v=d|32
goto v
n:x=w
goto o
p:z=y
goto q
g:F=f+8
goto h
}
func Fn10040(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,c,G,H,d,I,J,K,L,o,N,p,O,P,g int32
var q,Q,R,S,T,r,h,e,j,s,k,U,t,u,v,V int32
var W,X,Y,Z,aa,l,i,w,ab,x,n,f,y,ac,ad,ae int32
var z,af,ag,ah,A,ai,aj,B,C,ak,D,al int32
var E int64
_=S
F=m.G0
b=F-32
m.G0=b
*_i32(a,uint32(b)+16)=l1
c=Fn13852(m,0,8390383,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+20)
if H!=3{goto c
}
*_i32(a,uint32(b))=l0
d=Fn13852(m,0,8390383,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[100]))
K= *_i32(a,uint32(d)+16)
Fn9888(m,J,d+20,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
o= *_i32(a,uint32(d)+4)
if o&64!=0{goto c
}
N= *_i32(a,uint32(d))
p=N-1
*_i32(a,uint32(d))=p
if p!=0{goto c
}
if o&128!=0{goto f
}
Fn11415(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:P= *_i32(a,uint32(l1)+20)
if P==0{goto g
}
r=0
*_i32(a,uint32(b)+28)=r
h= *(*int32)(unsafe.Add(a,_consts[100]))
e=c+20
j= *_i32(a,uint32(c)+16)
if e!=0{goto h
}
Y= *_i32(a,uint32(h))
Z= *_i32(a,uint32(h)+12)
aa=base.I32_rem_u_s(int32(-1237862857),Z)
l=0
i=r
w=Y+aa<<2
i:ab= *_i32(a,uint32(w))
x= *_i32(a,uint32(ab))
if x==0{goto e
}
n=x
j:f= *_i32(a,uint32(n))
y= *_i32(a,uint32(f)+12)
if e==0{goto k
}
if y==1{goto b
}
ad= *_i32(a,uint32(f)+8)
if l!=ad{goto b
}
ae=int32(*_u8(a,uint32(i)))
z= *_i32(a,uint32(f)+4)
af=int32(*_u8(a,uint32(z)))
if ae!=af{goto b
}
ag=Fn37983(m,i,z,l)
a=m.M
if ag!=0{goto b
}
l:ah= *_i32(a,uint32(f))
*_i32(a,uint32(b+28))=ah
e:ai= *_i32(a,uint32(b)+28)
aj= *_i32(a,uint32(ai))
B=aj
m: *(*int32)(unsafe.Add(a,_consts[101]))=B
C= *_i32(a,uint32(c)+4)
if C&64!=0{goto d
}
ak= *_i32(a,uint32(c))
D=ak-1
*_i32(a,uint32(c))=D
if D!=0{goto d
}
if C&128!=0{goto n
}
Fn11415(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d:m.G0=b+32
return
a:return
f:Fn38023(m,d)
a=m.M
goto c
g:g=Fn38022(m,16)
a=m.M
E=0
*_i64(a,uint32(g)+8)=E
*_i64(a,uint32(g))=E
q=Fn38022(m,4)
a=m.M
*_i32(a,uint32(q))=g
Q= *(*int32)(unsafe.Add(a,_consts[100]))
R= *_i32(a,uint32(c)+16)
S=Fn9887(m,Q,c+20,R,q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
B=g
goto m
h:if j==0{goto o
}
s=5381
k=e
p:U=int32(*_i8(a,uint32(k)))
t=U^s*33
u=k+1
if uint32(u)<uint32(e+j){s=t
k=u
goto p
}
v=t
q:V= *_i32(a,uint32(h))
W= *_i32(a,uint32(h)+12)
X=base.I32_rem_u_s(v,W)
l=j
i=e
w=V+X<<2
goto i
o:v=5381
goto q
b:A= *_i32(a,uint32(n)+8)
if A!=0{n=A
goto j
}
goto e
k:if y==0{goto b
}
ac= *_i32(a,uint32(f)+4)
if ac==i{goto l
}
goto b
n:Fn38023(m,c)
a=m.M
goto d
}
func Fn10055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,v,c,w,n,x,y,f,z,d,o,p,i,A,q int32
var B,r,g,C,e,s,t,j,D,E,F,G,H,u,k,l int32
h=m.G0
b=h+ -64
m.G0=b
v=int32(*(*uint8)(unsafe.Add(a,_consts[102])))
if v!=0{goto c
}
d:r=20
g= *_i32(a,uint32(l0)+16)
C=0
e=Fn38022(m,r)
a=m.M
*_u8(a,uint32(e)+16)=uint8(C)
s=1
*_i32(a,uint32(e)+12)=s
t=g+s
*_i32(a,uint32(e)+4)=t
*_i32(a,uint32(e))=g
j=Fn38022(m,t)
a=m.M
*_i32(a,uint32(e)+8)=j
if g!=0{goto e
}
f:D=0
*_u8(a,uint32(g+j))=uint8(D)
*_i32(a,uint32(l3))=l1
*_i32(a,uint32(l2))=e
k=1
l=2
b: *_u8(a,uint32(l4))=uint8(k)
m.G0=b- -64
return l
g:E= *_i32(a,uint32(l2))
F= *_i32(a,uint32(E)+8)
G= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+28)=G
*_i32(a,uint32(b)+24)=F
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=c
Fn9927(m,8,7,9267171,8996499,h+-48)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
u=0
k=u
l=u
goto b
c: *_i32(a,uint32(b)+52)=l1
c=l0+20
*_i32(a,uint32(b)+48)=c
Fn9927(m,8,7,9317826,9094893,h+-16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
n=Fn10003(m,c,l1,l2,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if n!=0{goto h
}
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=c
Fn9927(m,8,7,9262917,9094786,b)
a=m.M
B=m.ExcPending
if B==0{goto d
}
a:return 0
h:if n&16==0{goto g
}
*_i32(a,uint32(b)+36)=l1
*_i32(a,uint32(b)+32)=c
Fn9927(m,8,7,9239257,9053664,h+-32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
z=0
d=Fn38022(m,20)
a=m.M
*_u8(a,uint32(d)+16)=uint8(z)
o=1
*_i32(a,uint32(d)+12)=o
p=f+o
*_i32(a,uint32(d)+4)=p
*_i32(a,uint32(d))=f
i=Fn38022(m,p)
a=m.M
*_i32(a,uint32(d)+8)=i
if f!=0{goto i
}
j:A=0
*_u8(a,uint32(f+i))=uint8(A)
*_i32(a,uint32(l3))=l1
*_i32(a,uint32(l2))=d
q=1
k=q
l=q
goto b
i:base.MemoryCopy(m,i,c,f)
goto j
e:base.MemoryCopy(m,j,l0+r,g)
goto f
}
func Fn10113(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var O,i,v,P,k,Q,R,S,T,U,V,W,l,X,Y,Z int32
var n,w,x,aa,ab,b,c,ac,ad,y,ae,z,d,af,o,A int32
var ag,ah,B,ai,C,e,aj,p,D,q,ak,al,E,f,am,r int32
var F,G,an,s,g,ao,h,j,ap,H,aq,t,I,J,ar,u int32
var K int32
var L,N int64
O=m.G0
i=O-16
m.G0=i
v= *_i32(a,uint32(l2)+12)
if v!=0{goto g
}
V= *(*int32)(unsafe.Add(a,_consts[103]))
W= *_i32(a,uint32(V)+4)
if W==0{goto b
}
l=0
h:X=Fn10114(m,l)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0))
n=Z+12
i:w= *_i32(a,uint32(n))
if w!=0{n=w+16
goto i
}
*_i32(a,uint32(n))=X
x=l+1
aa= *(*int32)(unsafe.Add(a,_consts[103]))
ab= *_i32(a,uint32(aa)+4)
if uint32(x)<uint32(ab){l=x
goto h
}
b:m.G0=i+16
return
c:ar= *_i32(a,uint32(l0))
u=ar+12
j:K= *_i32(a,uint32(u))
if K!=0{u=K+16
goto j
}
*_i32(a,uint32(u))=J
goto b
d:b=Fn38022(m,24)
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
ac= *_i32(a,uint32(l0))
ad= *(*int32)(unsafe.Add(a,_consts[104]))
y= *_i32(a,uint32(ad<<2)+uint32(_consts[105]))
ae=Fn37997(m,y)
a=m.M
z=0
d=Fn38022(m,20)
a=m.M
*_i32(a,uint32(d)+4)=6
*_i32(a,uint32(d))=8530283
af=Fn9952(m,y,ae)
a=m.M
*_i32(a,uint32(d)+16)=z
*_i32(a,uint32(d)+12)=z
*_i32(a,uint32(d)+8)=af
o=ac+8
k:A= *_i32(a,uint32(o))
if A!=0{o=A+12
goto k
}
*_i32(a,uint32(o))=d
ag= *_i32(a,uint32(l0))
ah= *(*int32)(unsafe.Add(a,_consts[106]))
B= *_i32(a,uint32(ah<<2)+uint32(_consts[107]))
ai=Fn37997(m,B)
a=m.M
C=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=6
*_i32(a,uint32(e))=8711517
aj=Fn9952(m,B,ai)
a=m.M
*_i32(a,uint32(e)+16)=C
*_i32(a,uint32(e)+12)=C
*_i32(a,uint32(e)+8)=aj
p=ag+8
l:D= *_i32(a,uint32(p))
if D!=0{p=D+12
goto l
}
*_i32(a,uint32(p))=e
*_i32(a,uint32(i))=301
q=Fn9949(m,8447544,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn37997(m,q)
a=m.M
E=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8984818
am=Fn9952(m,q,al)
a=m.M
*_i32(a,uint32(f)+16)=E
*_i32(a,uint32(f)+12)=E
*_i32(a,uint32(f)+8)=am
Fn38023(m,q)
a=m.M
r=b+8
m:F= *_i32(a,uint32(r))
if F!=0{r=F+12
goto m
}
*_i32(a,uint32(r))=f
G=9018704
an=Fn37997(m,G)
a=m.M
s=an+1
g=Fn38022(m,s)
a=m.M
if g==0{goto e
}
if s==0{goto e
}
base.MemoryCopy(m,g,G,s)
e:ao=Fn37997(m,g)
a=m.M
h=Fn38022(m,16)
a=m.M
*_i64(a,uint32(h)+4)=1
j= *_i32(a,uint32(c)+4)
if j!=0{goto n
}
o: *_i32(a,uint32(h)+12)=ao
*_i32(a,uint32(h))=g
*_i32(a,uint32(c)+4)=h
aq=Fn38006(m,g,9357596)
a=m.M
if aq!=0{goto p
}
q:t=b+12
r:I= *_i32(a,uint32(t))
if I!=0{t=I+16
goto r
}
*_i32(a,uint32(t))=c
J=b
goto c
g:P= *_i32(a,uint32(v)+8)
k=Fn37981(m,P,0,10)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if k<0{goto d
}
R= *(*int32)(unsafe.Add(a,_consts[103]))
S= *_i32(a,uint32(R)+4)
if S<=k{goto d
}
T=Fn10114(m,k)
a=m.M
U=m.ExcPending
if U==0{J=T
goto c
}
a:return
n:ap= *_i32(a,uint32(j)+4)
if ap==0{goto f
}
H= *_i32(a,uint32(j))
if H==0{goto f
}
Fn38023(m,H)
a=m.M
f:Fn38023(m,j)
a=m.M
goto o
p: *_i32(a,uint32(h)+8)=1
goto q
}
func Fn10208(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var a9,b,ba,c,s,G,H,bb,bc,av,t,bd,aw,ax,I,J int32
var be,bf,bg,bh,ay,d,u,K,L,bi,bj,az,v,bk,aA,aB int32
var N,O,bl,bm,bn,bo,aC,aD,bp,e,w,P,Q,bq,br,aE int32
var x,bs,aF,aG,R,S,bt,bu,bv,bw,f,o,T,U,bx,by int32
var aH,y,bz,aI,aJ,V,W,bA,bB,bC,bD,bE,g,bF,X,Y int32
var aK,bG,bH,aL,z,bI,aM,aN,Z,aa,bJ,bK,aO,bL,bM,h int32
var p,ab,ac,bN,bO,aP,A,bP,aQ,aR,ad,ae,bQ,bR,bS,bT int32
var i,bU,af,ag,aS,bV,bW,aT,B,bX,aU,aV,ah,ai,bY,bZ int32
var aW,b0,b1,j,q,aj,ak,b2,b3,aX,C,b4,aY,aZ,al,am int32
var b5,b6,b7,b8,a0,n,b9,k,r,ca,an,ao,cb,cc,a1,D int32
var cd,a2,a3,ap,aq,ce,cf,cg,ch,ci,a4,a5,l,E,ar,as int32
var cj,ck,a6,F,cl,a7,a8,at,au,cm,cn,co,cp,cq,cr,cs int32
var ct,cu,cv,cw int32
var cx,cy int64
a9=m.G0
b=a9-48
m.G0=b
ba= *(*int32)(unsafe.Add(a,_consts[108]))
*_i32(a,uint32(b)+40)=ba
cx= *(*int64)(unsafe.Add(a,_consts[109]))
*_i64(a,uint32(b)+32)=cx
cy= *(*int64)(unsafe.Add(a,_consts[110]))
*_i64(a,uint32(b)+24)=cy
c=b+24
s=20
G= *_i32(a,uint32(c)+4)
if G==0{goto b
}
H= *_i32(a,uint32(c))
if H==0{goto b
}
if uint32(G-1)<uint32(s+H){goto b
}
bb= *_i32(a,uint32(c)+8)
I=bb
J=H
m:base.MemoryCopy(m,I+J,int32(9718020),s)
be= *_i32(a,uint32(c)+8)
bf= *_i32(a,uint32(c))
bg=0
*_u8(a,uint32(be+bf+s))=uint8(bg)
bh= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bh+s
ay= -1
w:d=b+24
u=2
K= *_i32(a,uint32(d)+4)
if K==0{goto c
}
L= *_i32(a,uint32(d))
if L==0{goto c
}
if uint32(K-1)<uint32(u+L){goto c
}
bi= *_i32(a,uint32(d)+8)
N=bi
O=L
n:base.MemoryCopy(m,N+O,int32(9718109),u)
bl= *_i32(a,uint32(d)+8)
bm= *_i32(a,uint32(d))
bn=0
*_u8(a,uint32(bl+bm+u))=uint8(bn)
bo= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bo+u
aC=1
aD=ay+aC
bp=int32(*_u16(a,uint32(l1)+28))
if uint32(aD)<uint32(int32(uint32(bp)>>(uint(aC)%32))){ay=aD
goto w
}
e=b+24
w=6
P= *_i32(a,uint32(e)+4)
if P==0{goto d
}
Q= *_i32(a,uint32(e))
if Q==0{goto d
}
if uint32(P-1)<uint32(w+Q){goto d
}
bq= *_i32(a,uint32(e)+8)
R=bq
S=Q
o:base.MemoryCopy(m,R+S,int32(9611022),w)
bt= *_i32(a,uint32(e)+8)
bu= *_i32(a,uint32(e))
bv=0
*_u8(a,uint32(bt+bu+w))=uint8(bv)
bw= *_i32(a,uint32(e))
*_i32(a,uint32(e))=bw+w
f=b+24
o=Fn37997(m,l2)
a=m.M
T= *_i32(a,uint32(f)+4)
if T==0{goto e
}
U= *_i32(a,uint32(f))
if U==0{goto e
}
if uint32(T-1)<uint32(o+U){goto e
}
bx= *_i32(a,uint32(f)+8)
V=bx
W=U
p:if o!=0{goto x
}
y:bA= *_i32(a,uint32(f)+8)
bB= *_i32(a,uint32(f))
bC=0
*_u8(a,uint32(bA+bB+o))=uint8(bC)
bD= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bD+o
bE=int32(*_u8(a,uint32(l5)))
if bE==0{goto f
}
g=b+24
bF=32
X= *_i32(a,uint32(g)+4)
if X==0{goto g
}
Y= *_i32(a,uint32(g))
if Y==0{goto g
}
aK=1
if uint32(X-aK)<uint32(Y+aK){goto g
}
bG= *_i32(a,uint32(g)+8)
Z=bG
aa=Y
q: *_u8(a,uint32(Z+aa))=uint8(bF)
bJ= *_i32(a,uint32(g)+8)
bK= *_i32(a,uint32(g))
aO=1
bL=0
*_u8(a,uint32(bJ+bK+aO))=uint8(bL)
bM= *_i32(a,uint32(g))
*_i32(a,uint32(g))=bM+aO
h=b+24
p=Fn37997(m,l5)
a=m.M
ab= *_i32(a,uint32(h)+4)
if ab==0{goto h
}
ac= *_i32(a,uint32(h))
if ac==0{goto h
}
if uint32(ab-1)<uint32(p+ac){goto h
}
bN= *_i32(a,uint32(h)+8)
ad=bN
ae=ac
r:if p!=0{goto z
}
A:bQ= *_i32(a,uint32(h)+8)
bR= *_i32(a,uint32(h))
bS=0
*_u8(a,uint32(bQ+bR+p))=uint8(bS)
bT= *_i32(a,uint32(h))
*_i32(a,uint32(h))=bT+p
i=b+24
bU=32
af= *_i32(a,uint32(i)+4)
if af==0{goto i
}
ag= *_i32(a,uint32(i))
if ag==0{goto i
}
aS=1
if uint32(af-aS)<uint32(ag+aS){goto i
}
bV= *_i32(a,uint32(i)+8)
ah=bV
ai=ag
s: *_u8(a,uint32(ah+ai))=uint8(bU)
bY= *_i32(a,uint32(i)+8)
bZ= *_i32(a,uint32(i))
aW=1
b0=0
*_u8(a,uint32(bY+bZ+aW))=uint8(b0)
b1= *_i32(a,uint32(i))
*_i32(a,uint32(i))=b1+aW
if l4!=0{goto B
}
a0=0
n=Fn9978(m,l3,a0,a0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if n!=0{goto C
}
l=b+24
E=4
ar= *_i32(a,uint32(l)+4)
if ar==0{goto j
}
as= *_i32(a,uint32(l))
if as==0{goto j
}
if uint32(ar-1)<uint32(E+as){goto j
}
cj= *_i32(a,uint32(l)+8)
at=cj
au=as
t:base.MemoryCopy(m,at+au,int32(9260975),E)
cm= *_i32(a,uint32(l)+8)
cn= *_i32(a,uint32(l))
co=0
*_u8(a,uint32(cm+cn+E))=uint8(co)
cp= *_i32(a,uint32(l))
*_i32(a,uint32(l))=cp+E
f: *_i32(a,uint32(b)+20)=l7
*_i32(a,uint32(b)+16)=l6
Fn9948(m,b+24,9770376,b+16)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *_i32(a,uint32(l0))
cs= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b))=cs
Fn9881(m,cr,8635152,b)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *_i32(a,uint32(l0))
Fn9882(m,cu)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(b)+32)
Fn38023(m,cw)
a=m.M
m.G0=b+48
return
b:bc= *_i32(a,uint32(c)+8)
av=1044
t=Fn38025(m,bc,G+av)
a=m.M
*_i32(a,uint32(c)+8)=t
bd= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=bd+av
aw= *_i32(a,uint32(c))
if aw!=0{I=t
J=aw
goto m
}
ax=0
*_u8(a,uint32(t))=uint8(ax)
I=t
J=ax
goto m
c:bj= *_i32(a,uint32(d)+8)
az=1026
v=Fn38025(m,bj,K+az)
a=m.M
*_i32(a,uint32(d)+8)=v
bk= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=bk+az
aA= *_i32(a,uint32(d))
if aA!=0{N=v
O=aA
goto n
}
aB=0
*_u8(a,uint32(v))=uint8(aB)
N=v
O=aB
goto n
d:br= *_i32(a,uint32(e)+8)
aE=1030
x=Fn38025(m,br,P+aE)
a=m.M
*_i32(a,uint32(e)+8)=x
bs= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bs+aE
aF= *_i32(a,uint32(e))
if aF!=0{R=x
S=aF
goto o
}
aG=0
*_u8(a,uint32(x))=uint8(aG)
R=x
S=aG
goto o
e:by= *_i32(a,uint32(f)+8)
aH=o+1024
y=Fn38025(m,by,T+aH)
a=m.M
*_i32(a,uint32(f)+8)=y
bz= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bz+aH
aI= *_i32(a,uint32(f))
if aI!=0{V=y
W=aI
goto p
}
aJ=0
*_u8(a,uint32(y))=uint8(aJ)
V=y
W=aJ
goto p
x:base.MemoryCopy(m,V+W,l2,o)
goto y
g:bH= *_i32(a,uint32(g)+8)
aL=1025
z=Fn38025(m,bH,X+aL)
a=m.M
*_i32(a,uint32(g)+8)=z
bI= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=bI+aL
aM= *_i32(a,uint32(g))
if aM!=0{Z=z
aa=aM
goto q
}
aN=0
*_u8(a,uint32(z))=uint8(aN)
Z=z
aa=aN
goto q
h:bO= *_i32(a,uint32(h)+8)
aP=p+1024
A=Fn38025(m,bO,ab+aP)
a=m.M
*_i32(a,uint32(h)+8)=A
bP= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=bP+aP
aQ= *_i32(a,uint32(h))
if aQ!=0{ad=A
ae=aQ
goto r
}
aR=0
*_u8(a,uint32(A))=uint8(aR)
ad=A
ae=aR
goto r
z:base.MemoryCopy(m,ad+ae,l5,p)
goto A
i:bW= *_i32(a,uint32(i)+8)
aT=1025
B=Fn38025(m,bW,af+aT)
a=m.M
*_i32(a,uint32(i)+8)=B
bX= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=bX+aT
aU= *_i32(a,uint32(i))
if aU!=0{ah=B
ai=aU
goto s
}
aV=0
*_u8(a,uint32(B))=uint8(aV)
ah=B
ai=aV
goto s
B:j=b+24
q=Fn37997(m,l4)
a=m.M
aj= *_i32(a,uint32(j)+4)
if aj==0{goto k
}
ak= *_i32(a,uint32(j))
if ak==0{goto k
}
if uint32(aj-1)<uint32(q+ak){goto k
}
b2= *_i32(a,uint32(j)+8)
al=b2
am=ak
u:if q!=0{goto D
}
E:b5= *_i32(a,uint32(j)+8)
b6= *_i32(a,uint32(j))
b7=0
*_u8(a,uint32(b5+b6+q))=uint8(b7)
b8= *_i32(a,uint32(j))
*_i32(a,uint32(j))=b8+q
goto f
k:b3= *_i32(a,uint32(j)+8)
aX=q+1024
C=Fn38025(m,b3,aj+aX)
a=m.M
*_i32(a,uint32(j)+8)=C
b4= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=b4+aX
aY= *_i32(a,uint32(j))
if aY!=0{al=C
am=aY
goto u
}
aZ=0
*_u8(a,uint32(C))=uint8(aZ)
al=C
am=aZ
goto u
D:base.MemoryCopy(m,al+am,l4,q)
goto E
a:return
C:k=b+24
r= *_i32(a,uint32(n))
ca= *_i32(a,uint32(n)+8)
an= *_i32(a,uint32(k)+4)
if an==0{goto l
}
ao= *_i32(a,uint32(k))
if ao==0{goto l
}
if uint32(an-1)<uint32(ao+r){goto l
}
cb= *_i32(a,uint32(k)+8)
ap=ao
aq=cb
v:if r!=0{goto F
}
G:ce= *_i32(a,uint32(k)+8)
cf= *_i32(a,uint32(k))
cg=0
*_u8(a,uint32(ce+cf+r))=uint8(cg)
ch= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ch+r
ci= *_i32(a,uint32(n)+12)
a4=ci-1
*_i32(a,uint32(n)+12)=a4
if a4==0{goto H
}
I:goto f
l:cc= *_i32(a,uint32(k)+8)
a1=r+1024
D=Fn38025(m,cc,an+a1)
a=m.M
*_i32(a,uint32(k)+8)=D
cd= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=cd+a1
a2= *_i32(a,uint32(k))
if a2!=0{ap=a2
aq=D
goto v
}
a3=0
*_u8(a,uint32(D))=uint8(a3)
ap=a3
aq=D
goto v
F:base.MemoryCopy(m,ap+aq,ca,r)
goto G
H:a5= *_i32(a,uint32(n)+8)
if a5!=0{goto J
}
K:Fn38023(m,n)
a=m.M
goto I
J:Fn38023(m,a5)
a=m.M
goto K
j:ck= *_i32(a,uint32(l)+8)
a6=1028
F=Fn38025(m,ck,ar+a6)
a=m.M
*_i32(a,uint32(l)+8)=F
cl= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=cl+a6
a7= *_i32(a,uint32(l))
if a7!=0{at=F
au=a7
goto t
}
a8=0
*_u8(a,uint32(F))=uint8(a8)
at=F
au=a8
goto t
}
func Fn10367(m*base.Module,l0 int32,l1 int32){a:=m.M
var X,b,s,Y,Z,aa,ab,i,ac,ad,ae,t,af,u,ag,o int32
var ah,v,ai,e,aj,ak,h,al,p,am,w,j,q,an,x,ao int32
var ap,y,k,z,aq,f,g,A,ar,r,B,C,as,D,at,E int32
var F,G,l,H,n,I,J,K,L,N,O,c,d,P,Q,R int32
var S,T,U,V,W int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD int64
X=m.G0
b=X-4128
m.G0=b
s=int32(*_u8(a,uint32(l0)+24))
Y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+12
*_i32(a,uint32(b))=b+4124
Z=Fn11538(m,Y,8696614,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z== -1{goto b
}
if s&255==8{goto e
}
i=0
f:ac= *_i32(a,uint32(b)+12)
if ac==0{goto g
}
ae= *_i32(a,uint32(b)+uint32(_consts[111]))
t=Fn10368(m,ae,b+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if t==0{goto h
}
o=Fn16087(m,t)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if o==0{goto i
}
if s&255==8{goto j
}
e= *(*int32)(unsafe.Add(a,_consts[112]))
aj= *_i32(a,uint32(e)+24)
ak= *_i32(a,uint32(e)+16)
h=Fn11462(m,(aj-int32(uint32(ak^-1)>>30)&1)<<4+56)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i64(a,uint32(h))=0
p=h+8
Fn13598(m,p,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
w=0
*_i32(a,uint32(p)+24)=w
j= *_i32(a,uint32(e)+24)
if j==w{goto c
}
q=h+40
an=int32(*_u8(a,uint32(e)+19))
if an&2==0{goto d
}
x= *_i32(a,uint32(e)+216)
if x==0{goto d
}
ao= *(*int32)(unsafe.Add(a,_consts[113]))
ap= *_i32(a,uint32(ao+x))
y=ap
k:k= *_i32(a,uint32(y))
z=k+j<<4
aq=int32(*_u8(a,uint32(e)))
if aq!=1{goto l
}
G=j&3
if G!=0{goto m
}
N=q
O=k
n:if uint32((j-1)&268435455)<3{goto c
}
c=N
d=O
o:aw= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aw
ax= *_i64(a,uint32(d))
*_i64(a,uint32(c))=ax
P=24
ay= *_i64(a,uint32(d+P))
*_i64(a,uint32(c+P))=ay
Q=16
az= *_i64(a,uint32(d+Q))
*_i64(a,uint32(c+Q))=az
R=40
aA= *_i64(a,uint32(d+R))
*_i64(a,uint32(c+R))=aA
S=32
aB= *_i64(a,uint32(d+S))
*_i64(a,uint32(c+S))=aB
T=48
aC= *_i64(a,uint32(d+T))
*_i64(a,uint32(c+T))=aC
U=56
aD= *_i64(a,uint32(d+U))
*_i64(a,uint32(c+U))=aD
V= -64
W=d-V
if W!=z{c=c-V
d=W
goto o
}
c: *_i32(a,uint32(h)+4)=0
*_i32(a,uint32(h))=o
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=p
b:m.G0=b+4128
return
a:return
e:ab= *_i32(a,uint32(l0)+16)
i=ab-8
goto f
g:Fn11516(m,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
h:u=0
Fn10898(m,u,2,8827658,u)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i: *_i32(a,uint32(l1)+8)=2
goto b
j:v= *_i32(a,uint32(i))
if v!=0{goto p
}
q: *_i32(a,uint32(i)+4)=0
*_i32(a,uint32(i))=o
*_i32(a,uint32(l1)+8)=3
goto b
p:Fn16088(m,v)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto q
d:y=e+32
goto k
l:f=q
g=k
r:A=4
ar= *_i32(a,uint32(g+A))
r= *_i32(a,uint32(g))
B=8
C= *_i32(a,uint32(g+B))
*_i32(a,uint32(f+B))=C
*_i32(a,uint32(f+A))=ar
*_i32(a,uint32(f))=r
if C&65280!=0{goto s
}
t:D=12
at= *_i32(a,uint32(g+D))
*_i32(a,uint32(f+D))=at
E=16
F=g+E
if F!=z{f=f+E
g=F
goto r
}
goto c
s:as= *_i32(a,uint32(r))
*_i32(a,uint32(r))=as+1
goto t
m:l=q
H=G
n=k
u:au= *_i64(a,uint32(n)+8)
*_i64(a,uint32(l)+8)=au
av= *_i64(a,uint32(n))
*_i64(a,uint32(l))=av
I=16
J=l+I
K=n+I
L=H-1
if L!=0{l=J
H=L
n=K
goto u
}
N=J
O=K
goto n
}
func Fn10382(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,g,h,i,j,k,d,l,n,o,p,q,e,r,s int32
var t,c int32
var u,v,w,x,y,z,A,B int64
_,_=h,n
f=m.G0
b=f-32
m.G0=b
g= *_i32(a,uint32(l1)+16)
switch g-15{case 0:goto d
case 1:goto e
default:}
c:s=Fn13558(m,l0,l1,l2,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=s
b:m.G0=b+32
return c
d:y= *_i64(a,uint32(l1)+20)
z= *_i64(a,uint32(l1+27))
if y^7813865635464110445|(z^8318818485403935084)!=0{goto c
}
A= *_i64(a,uint32(l0)+80)
n=Fn13558(m,l0,l1,l2,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
B= *_i64(a,uint32(l0)+80)
if 0<=B{c=l0+80
goto b
}
*_i64(a,uint32(l0)+80)=A
p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(p)+4)
e=20
*_i32(a,uint32(b)+20)=l1+e
*_i32(a,uint32(b)+16)=q+e
Fn13880(m,9434484,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=28089064
goto b
e:u= *_i64(a,uint32(l1)+20)
v= *_i64(a,uint32(l1+28))
if u^7813865635464110445|(v^7526764457484448865)!=0{goto c
}
w= *_i64(a,uint32(l0)+64)
h=Fn13558(m,l0,l1,l2,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
x= *_i64(a,uint32(l0)+64)
if 0<=x{c=l0- -64
goto b
}
*_i64(a,uint32(l0)+64)=w
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j)+4)
d=20
*_i32(a,uint32(b)+4)=l1+d
*_i32(a,uint32(b))=k+d
Fn13880(m,9434484,b)
a=m.M
l=m.ExcPending
if l==0{c=28089064
goto b
}
a:return 0
}
func Fn10466(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,p,e,b,d,j,q,r,s,t,k,u,f,v,w,x int32
var y,g,l,z,A,B,C,c,n,D,o,E,i,F,G,H int32
var I int32
h=0
p=m.G0
e=p-16
m.G0=e
b= *_i32(a,uint32(l0))
if b==h{g=h
goto c
}
d= *_i32(a,uint32(b))
if d==0{g=h
goto c
}
j=1
*_u8(a,uint32(b)+14)=uint8(j)
q=Fn37372(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto e
}
*_i64(a,uint32(l0)+24)=0
g=j
c:l= *_i32(a,uint32(l0)+8)
if l!=0{goto f
}
g:if b==0{goto d
}
c= *_i32(a,uint32(b)+8)
if c!=0{goto h
}
i:i=0
*_i32(a,uint32(b))=i
*_i32(a,uint32(l0))=i
F=int32(*_u8(a,uint32(b)+13))
*_u16(a,uint32(b)+13)=uint16(i)
G=Fn10433(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G|F&1==0{goto d
}
Fn13860(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
e:s=Fn37513(m,d)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(e))=s
k=0
Fn10898(m,k,2,8635152,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=d+8
v= *_i32(a,uint32(f))
*_i32(a,uint32(l0)+24)=v
w= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l0)+28)=w
x= *_i32(a,uint32(f)+8)
Fn38023(m,x)
a=m.M
*_i32(a,uint32(f)+8)=0
Fn37391(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=k
goto c
f:z= *_i32(a,uint32(l0)+12)
Fn8856(m,1,l,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+8)
Fn11415(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i64(a,uint32(l0)+8)=0
goto g
d:m.G0=e+16
return g
h:if l1!=0{goto j
}
n= *_i32(a,uint32(c)+4)
if n&64!=0{goto b
}
D= *_i32(a,uint32(c))
o=D-1
*_i32(a,uint32(c))=o
if o!=0{goto b
}
if n&128!=0{goto k
}
Fn11415(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b: *_i32(a,uint32(b)+8)=0
goto i
j: *_i32(a,uint32(l1))=c
goto b
k:Fn38023(m,c)
a=m.M
goto b
}
func Fn10475(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,g,j,k,h,l,y,c,d,z,n,o,A int32
var p,q,i,B,C,r,D,e,f,E,s,t,u,F int32
v=m.G0
b=v-16
m.G0=b
w= *_i32(a,uint32(l0)+28)
if w!=0{goto d
}
g= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(g-32))
if j==0{goto b
}
k= *_i32(a,uint32(j))
if k==0{goto b
}
h=k+8
l=Fn37402(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=Fn37997(m,l)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
n=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
o=0
*_u8(a,uint32(c+n))=uint8(o)
A= *_i32(a,uint32(h)+8)
Fn38023(m,A)
a=m.M
*_i32(a,uint32(h)+8)=o
c:m.G0=b+16
return
d:Fn11501(m)
a=m.M
x=m.ExcPending
if x==0{goto c
}
a:return
b:p=b+4
*_i32(a,uint32(p)+8)=0
*_i64(a,uint32(p))=0
q=4
i=b+q
B= *_i32(a,uint32(g-8))
C= *_i32(a,uint32(g-q))
if i!=0{goto g
}
h:r=Fn37402(m,b+4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=Fn37997(m,r)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
s=f+20
if e!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
t=0
*_u8(a,uint32(e+s))=uint8(t)
u=b+4
F= *_i32(a,uint32(u)+8)
Fn38023(m,F)
a=m.M
*_i32(a,uint32(u)+8)=t
goto c
e:base.MemoryCopy(m,n,l,c)
goto f
g: *_i32(a,uint32(i)+4)=C
*_i32(a,uint32(i))=B
goto h
i:base.MemoryCopy(m,s,r,e)
goto j
}
func Fn10500(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,z,A,B,C,D,h,c,E,F,n,G int32
var H,I,f,J,o,p,q,r,d,K,i,s,L,j,t,N int32
var k,g,O,e,u int32
var P,Q,l,R int64
v=m.G0
b=v-80
m.G0=b
*_i64(a,uint32(b)+56)=0
w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+72
*_i32(a,uint32(b)+36)=b+76
*_i32(a,uint32(b)+40)=b- -64
*_i32(a,uint32(b)+44)=b+56
x=Fn11538(m,w,8784325,b+32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto b
}
z= *_i32(a,uint32(b)+76)
if z==0{goto g
}
P= *_i64(a,uint32(b)+64)
if uint64(P-2147483648)<=18446744071562067966{goto h
}
Q= *_i64(a,uint32(b)+56)
if 65536<=uint64(Q){goto i
}
D= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(D-32))
if h!=0{goto j
}
k:Fn13880(m,8521288,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+80
return
a:return
g:Fn11516(m,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h: *_i32(a,uint32(b))=2147483647
Fn11511(m,2,9101560,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
i: *_i32(a,uint32(b)+16)=65535
Fn11511(m,3,8446915,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
l:F=int32(*_u8(a,uint32(h)+14))
if F==1{goto m
}
H= *_i32(a,uint32(b)+72)
l=Fn37439(m,c,H,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if l<0{goto n
}
f= *_i32(a,uint32(b)+64)
J= *_i32(a,uint32(b)+56)
o=0
R= *_i64(a,uint32(c)+48)
if uint64(R)<=uint64(l){goto o
}
p= *_i32(a,uint32(c)+24)
if p&2!=0{goto p
}
if p&8!=0{goto q
}
if f==0{s=1
goto r
}
q=26754544
if 4294967293<uint32(f){d=q
goto c
}
if f&65535==8{d=q
goto c
}
r=f&65535
switch r-12{case 0:d=26754556
goto c
case 1:i=o
goto e
case 2:goto s
default:}
switch r-93{case 0:goto t
default:i=o
case 2:goto u
}
e:s=i
r:if s==0{goto v
}
L= *_i32(a,uint32(c)+64)
j=L+base.I32_wrap_i64(l)<<4
t= *_i32(a,uint32(j)+4)
if t!=0{g=t
goto f
}
N= *_i32(a,uint32(j))
k=Fn37381(m,N)
a=m.M
*_i32(a,uint32(j)+4)=k
if k!=0{g=k
goto f
}
Fn37398(m,c+8,14,0)
a=m.M
e= -1
d:if e!=0{goto w
}
u=3
x: *_i32(a,uint32(l1)+8)=u
goto b
j:c= *_i32(a,uint32(h))
if c!=0{goto l
}
goto k
m:n=0
Fn13876(m,n,9049254,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
n: *_i32(a,uint32(l1)+8)=2
goto b
o:Fn37398(m,c+8,18,0)
a=m.M
e= -1
goto d
p:Fn37398(m,c+8,25,0)
a=m.M
e= -1
goto d
q:Fn37398(m,c+8,34,0)
a=m.M
e= -1
goto d
c:K= *_i32(a,uint32(d+4))
i=base.B2i32(K!=0)
goto e
t:d=26754592
goto c
u:d=26754580
goto c
s:d=26754568
goto c
v:Fn37398(m,c+8,16,0)
a=m.M
e= -1
goto d
f: *_i32(a,uint32(g)+16)=f
*_i32(a,uint32(g)+80)=J&65535
O= *_i32(a,uint32(g))
*_i32(a,uint32(g))=O|1
e=0
goto d
w:u=2
goto x
}
func Fn10643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var f,b,c,I,q,r,i,d,j,e,k,J,K,l,s,t int32
var u,g,h,L,N,O,v,w,x,P,Q,R,n,S,y,z int32
var T,o,A,B,U,C,V,W,D,E,X,p,Y,F,G,Z int32
var H,aa,ab,ac,ad int32
f=m.G0
b=f+ -64
m.G0=b
c= *_i32(a,uint32(l2))
I= *_i32(a,uint32(l2)+4)
if I!=9{goto d
}
q=8454998
r=int32(*_u8(a,uint32(c)))
if r!=0{goto h
}
u=q
i:g=u
h=0
b:L=Fn37838(m,h)
a=m.M
N=int32(*_u8(a,uint32(g)))
O=Fn37838(m,N)
a=m.M
if L-O!=0{goto d
}
v= *_i32(a,uint32(l3))
if v!=0{goto j
}
*_i32(a,uint32(l3)+4)=15
w=8809278
*_i32(a,uint32(l3))=w
x=w
k: *_i32(a,uint32(b))=x
P=Fn13850(m,l0,0,8609701,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=1
*_u8(a,uint32(l5))=uint8(R)
*_i32(a,uint32(l0)+4)=P
c:m.G0=b- -64
return
d:if l4!=0{goto l
}
n=3306
m:S=int32(*_u8(a,uint32(c)))
if S!=91{goto n
}
D=93
E=Fn37989(m,c,D)
a=m.M
X=int32(*_u8(a,uint32(E)))
if X==D{goto o
}
p=0
p:if p==0{goto e
}
Y=int32(*_u8(a,uint32(p)+1))
if Y==58{goto f
}
e: *_i32(a,uint32(b)+20)=n
*_i32(a,uint32(b)+16)=c
ac=Fn13850(m,l0,0,8444094,f+-48)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+4)=ac
goto c
h:i=c+1
d=q
j=8
e=r
q:k=int32(*_u8(a,uint32(d)))
if k==0{g=d
h=e
goto b
}
if j==0{g=d
h=e
goto b
}
if e!=k{goto r
}
s:l=1
s=d+l
t=int32(*_u8(a,uint32(i)))
if t!=0{i=i+l
d=s
j=j-l
e=t
goto q
}
u=s
goto i
r:J=Fn37838(m,e)
a=m.M
K=Fn37838(m,k)
a=m.M
if J!=K{g=d
h=e
goto b
}
goto s
j:x=v
goto k
a:return
l:n=l4
goto m
f: *_i32(a,uint32(b)+32)=c
aa=Fn13850(m,l0,0,8609719,f+-32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+4)=aa
goto c
g:F=58
G=Fn37989(m,c,F)
a=m.M
Z=int32(*_u8(a,uint32(G)))
if Z==F{goto t
}
H=0
u:if H==0{goto e
}
goto f
n:y=58
z=Fn37989(m,c,y)
a=m.M
T=int32(*_u8(a,uint32(z)))
if T==y{goto v
}
o=0
w:if o==0{goto g
}
A=58
B=Fn37989(m,o+1,A)
a=m.M
U=int32(*_u8(a,uint32(B)))
if U==A{goto x
}
C=0
y:if C==0{goto g
}
*_i32(a,uint32(b)+52)=n
*_i32(a,uint32(b)+48)=c
V=Fn13850(m,l0,0,8444644,f+-16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0)+4)=V
goto c
v:o=z
goto w
x:C=B
goto y
o:p=E
goto p
t:H=G
goto u
}
func Fn10648(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var n,b,o,i,p,j,q,k,l,r,s,d,t,f,u,v int32
var w,x,c,y,z,g,A,B,h,C,D,E,e int32
var F,G,H,I,J int64
_,_=w,B
n=m.G0
b=n-80
m.G0=b
*_i32(a,uint32(b)+72)=l1
if l1!=0{goto d
}
i=0
e: *_i32(a,uint32(b)+76)=i
*_i32(a,uint32(b)+64)=l2
if l2!=0{goto f
}
j=0
g: *_i32(a,uint32(b)+68)=j
*_i32(a,uint32(b)+60)=l4
*_i32(a,uint32(b)+56)=l3
*_i32(a,uint32(b)+52)=l6
*_i32(a,uint32(b)+48)=l5
*_i32(a,uint32(b)+40)=l8
if l8!=0{goto h
}
k=0
i: *_i32(a,uint32(b)+44)=k
if l0!=0{c=l0
goto c
}
l=0
r=27829656
s= *(*int32)(unsafe.Add(a,_consts[114]))
d=m.T0[s].(func(*base.Module,int32,int32)int32)(m,r,l)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if d==0{e=l
goto b
}
f= *_i32(a,uint32(d))
if f==0{c=d
goto c
}
u= *_i32(a,uint32(f)+864)
v= *_i32(a,uint32(u)+244)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,f,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=d
c:y= *_i32(a,uint32(c)+8)
z= *_i32(a,uint32(y))
F= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+32)=F
G= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+24)=G
H= *_i64(a,uint32(b)+56)
*_i64(a,uint32(b)+16)=H
I= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b)+8)=I
J= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b))=J
g=m.T0[z].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,c,b+32,b+24,b+16,b+8,l7,b,l9)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=base.B2i32(g!=1)
if g!=1{goto j
}
h=0
k:if l0!=0{e=h
goto b
}
if g!=1{e=h
goto b
}
C= *_i32(a,uint32(c)+8)
D= *_i32(a,uint32(C)+8)
m.T0[D].(func(*base.Module,int32))(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=0
b:m.G0=b+80
return e
d:o=Fn37997(m,l1)
a=m.M
i=o
goto e
f:p=Fn37997(m,l2)
a=m.M
j=p
goto g
h:q=Fn37997(m,l8)
a=m.M
k=q
goto i
a:return 0
j:h=c
goto k
}
func Fn11061(m*base.Module,l0 int32){a:=m.M
var f,g,y,n,o,z,p,d,h,q,r,s,A,i,t,j int32
var b,c,B,u,v,w,C,k,D,l,E,x,e,F,G,H int32
f=0
d:g=f+1
y=int32(*_u8(a,uint32(l0+f)))
if y==32{f=g
goto d
}
if g==1{goto b
}
n=1
o=l0+g-n
z=Fn37997(m,o)
a=m.M
p=z+n
if p==0{goto b
}
base.MemoryCopy(m,l0,o,p)
b:d=l0
e:h=int32(*_u8(a,uint32(d)))
switch h-32{case 0,14:goto f
case 1,2,3,4,5,6,7,8,9,10,11,12,13:goto a
default:}
if h!=91{goto g
}
q=0
h:if q!=0{goto a
}
r=91
s=Fn37989(m,l0,r)
a=m.M
A=int32(*_u8(a,uint32(s)))
if A==r{goto i
}
i=0
j:if i!=0{goto k
}
l:return
a:d=d+1
goto e
f:H=95
*_u8(a,uint32(d))=uint8(H)
goto a
g:q=h
goto h
i:i=s
goto j
k:t=i
m:j=t+1
b=0
n:c=b+j
B=int32(*_u8(a,uint32(c)))
u=B-9
if 23<uint32(u){goto c
}
if int32(1)<<(uint(u)%32)&8388627==0{goto c
}
b=b+1
goto n
o:G=0
*_u8(a,uint32(e))=uint8(G)
goto l
p:v=93
w=Fn37989(m,c,v)
a=m.M
C=int32(*_u8(a,uint32(w)))
if C==v{goto q
}
k=0
r:if k!=0{goto s
}
D=Fn37997(m,c)
a=m.M
l=D+j+b
t:if b!=0{goto u
}
e=l
v:F=int32(*_u8(a,uint32(e)))
if F==91{t=e
goto m
}
goto o
c:goto p
q:k=w
goto r
s:l=k+1
goto t
u:E=Fn37997(m,c)
a=m.M
x=E+1
if x!=0{goto w
}
x:e=l-b
goto v
w:base.MemoryCopy(m,j,c,x)
goto x
}
func Fn11164(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,g,k,h,q,r,s,t,u,c,d,v,w,x,l int32
var y,z,n,A,B,C,D,E,F,G,e,H,I,J,o,i int32
var K,L,f,N,j,O int32
p=m.G0
b=p-272
m.G0=b
g= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(g)+4)
if 0<=k{goto g
}
E= *_i32(a,uint32(g))
F=Fn37944(m,l1,1,l2,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e= *_i32(a,uint32(g))
H= *_i32(a,uint32(e)+68)
if H<0{goto h
}
J=Fn37920(m,e)
a=m.M
o= *_i32(a,uint32(e))
if J==0{i=o
goto c
}
Fn37921(m,e)
a=m.M
i=o
c:K=int32(*_u16(a,uint32(l0)+80))
L=int32(uint32(i)>>4)&1<<3&8|K&65527
*_u16(a,uint32(l0)+80)=uint16(L)
f=F
b:N=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
if N==1{goto i
}
d:m.G0=b+272
return f
g:h=Fn14034(m,k,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h!= -1{c=h
goto e
}
r= *(*int32)(unsafe.Add(a,_consts[12]))
if r!=27{c=h
goto e
}
s= *_i32(a,uint32(g)+4)
t=Fn14034(m,s,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=t
e:if c<0{goto j
}
if c!=0{f=c
goto b
}
C=int32(*_u16(a,uint32(l0)+80))
D=C|8
*_u16(a,uint32(l0)+80)=uint16(D)
f=0
goto b
a:return 0
j:d= *(*int32)(unsafe.Add(a,_consts[12]))
if d==6{f=0
goto b
}
if d==27{goto f
}
v=int32(*_u8(a,uint32(l0)+101))
if v&1!=0{goto k
}
w=Fn10949(m,d,b+16,256)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+8)=w
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=l2
l=0
Fn11193(m,l0,l,8,l,3,8619364,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[12]))
n=z
l:if n==8{goto f
}
A=int32(*_u16(a,uint32(l0)+80))
B=A|8
*_u16(a,uint32(l0)+80)=uint16(B)
f:f=c
goto b
k:n=d
goto l
h:I= *_i32(a,uint32(e))
i=I
goto c
i:j=0
Fn8856(m,j,j,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
goto d
}
func Fn11184(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,c,o,p,q,f,r,d,s,g,e,t,u int32
var v,w,x,y,z,A,B,C,D,E,h,i,F,G,H,I int32
var J,K,L,N,O,P,j int32
var Q,R int64
_,_=p,O
k=m.G0
b=k-32
m.G0=b
l=Fn13254(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=l
if l1!=0{goto b
}
c:m.G0=b+32
return
a:return
b:c=l1
d:o= *(*int32)(unsafe.Add(a,_consts[116]))
p=Fn11547(m,b,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f= *_i32(a,uint32(c)+4)
if uint32(f-1)<=77{goto e
}
d=0
f:s= *(*int32)(unsafe.Add(a,_consts[117]))
if d!=0{goto g
}
g=9113802
h:e=Fn11959(m,s,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(e))
*_i32(a,uint32(e))=u+1
*_i32(a,uint32(b)+24)=776
*_i32(a,uint32(b)+16)=e
v= *(*int32)(unsafe.Add(a,_consts[116]))
w= *_i32(a,uint32(b))
Fn11631(m,v,w,8984818,4,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn13803(m,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[116]))
A= *_i32(a,uint32(b))
B= *_i32(a,uint32(c))
Fn11636(m,z,A,8965495,7,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[116]))
E= *_i32(a,uint32(b))
h= *_i32(a,uint32(c)+8)
if h!=0{goto i
}
i=9844351
j:Fn11637(m,D,E,8939996,11,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[116]))
H= *_i32(a,uint32(b))
Q=int64(*_i32(a,uint32(c)+16))
Fn11635(m,G,H,8396971,8,Q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[116]))
K= *_i32(a,uint32(b))
R=int64(*_u8(a,uint32(c)+20))
Fn11634(m,J,K,8844464,11,R)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0))
O=Fn13302(m,N,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j= *_i32(a,uint32(c)+24)
if j!=0{c=j
goto d
}
goto c
e:r= *_i32(a,uint32(f<<2)+uint32(_consts[118]))
d=r
goto f
g:g=d
goto h
i:i=h
goto j
}
func Fn11274(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,n,o,p,q,r,e,s,t,c,b,u,f,g,h,v int32
var w,x,y,z,A,i,B,C,D,E,F,G,j,k,H,d int32
var I,J int32
_=x
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
p= *_i32(a,uint32(l0)+12)
q=Fn11547(m,l2,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto e
}
if l1!=0{goto f
}
Fn11575(m,l2,8450068,7)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
g:E= *(*int32)(unsafe.Add(a,_consts[82]))
if E!=0{goto h
}
G= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(G)+228)
if j!=0{goto i
}
b:J=m.G0
m.G0=J+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e: *_i32(a,uint32(l2)+8)=0
goto b
f:e= *_i32(a,uint32(l1)+24)
s= *_i32(a,uint32(e))
*_i32(a,uint32(e))=s+1
t=m.G0
c=t-16
m.G0=c
*_i32(a,uint32(c)+8)=265
*_i32(a,uint32(c))=e
b=Fn11462(m,32)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=7
*_i32(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
base.MemoryCopy(m,b+20,int32(8450068),f)
g=0
*_u8(a,uint32(b+27))=uint8(g)
h= *_i32(a,uint32(l2))
v= *_i32(a,uint32(h)+20)
w= *_i32(a,uint32(v)+24)
x=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,b,c,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{goto c
}
A= *_i32(a,uint32(b))
i=A-1
*_i32(a,uint32(b))=i
if i!=0{goto c
}
Fn11415(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:Fn13803(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
m.G0=c+16
goto g
h:Fn13803(m,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l2)+8)=0
goto b
i:k= *_i32(a,uint32(l2))
H= *_i32(a,uint32(k)+16)
d=0
Fn12023(m,j,k,H,d,d,d,d,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
goto b
}
func Fn11331(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,t,u,d,v,w,e,g,x,f,h,i,y,b,z,j int32
var A,k,B,l,C,n,c,D,o,p,E,F,q,G int32
var r,H,I,J int64
s=m.G0
t=m.G4
if s-t<65536{goto b
}
u=m.G0
m.G0=u-32
d= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(d)+12)
w= *_i32(a,uint32(d)+8)
e= *_i32(a,uint32(w+l2*56)+24)
g=v+e<<2
x= *_i32(a,uint32(g))
if l1!=x{goto c
}
b=e
d:z= *_i32(a,uint32(l0)+24)
j=z+int32(uint32(b)>>3)&536870904
r= *_i64(a,uint32(j))
if base.I32_wrap_i64(int64(uint64(r)>>(uint(base.I64_extend_i32_u(b))%64)))&1!=0{goto a
}
*_i64(a,uint32(j))=r|int64(1)<<(uint(base.I64_extend_i32_u(b&63))%64)
A= *_i32(a,uint32(l0)+20)
k=int32(uint32(l2)>>6)
H= *_i64(a,uint32(A+k<<3))
if base.I32_wrap_i64(int64(uint64(H)>>(uint(base.I64_extend_i32_u(l2))%64)))&1==0{goto e
}
C= *_i32(a,uint32(d)+32)
n= *_i32(a,uint32(C+l2<<2))
if n==0{goto a
}
c=n
f:D= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(c)+60)
p=D+int32(uint32(o)>>3)&536870904
J= *_i64(a,uint32(p))
*_i64(a,uint32(p))=J&base.I64_rotl(int64(-2),base.I64_extend_i32_u(o))
E= *_i32(a,uint32(l0)+44)
m.T0[E].(func(*base.Module,int32,int32))(m,l0,c)
a=m.M
F=m.ExcPending
if F!=0{goto g
}
q= *_i32(a,uint32(c))
if q!=0{c=q
goto f
}
a:G=m.G0
m.G0=G+32
return
b:base.Wasm_trap_unreachable()
for{}
c:f=g+4
h=e
h:i=h+1
y= *_i32(a,uint32(f))
if l1!=y{f=f+4
h=i
goto h
}
b=i
goto d
e:B= *_i32(a,uint32(l0)+16)
l=B+k<<3
I= *_i64(a,uint32(l))
*_i64(a,uint32(l))=I|int64(1)<<(uint(base.I64_extend_i32_u(l2&63))%64)
goto a
g:return
}
func Fn11596(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,b,k,l,n,o,p,e,q,g,r,s,t,u,h int32
var v,w,x,y,z,d,A,B,C,D,E,F,i,G,f,H int32
var I,J,K int32
var L,N int64
_,_=s,C
j=m.G0
c=j-16
m.G0=c
b=Fn11413(m,376)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.MemoryCopy(m,b,l0,int32(376))
l=1
*_u8(a,uint32(b))=uint8(l)
Fn11842(m,b,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+4)
Fn13886(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[119]))
*_i32(a,uint32(b)+364)=e
q= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=l1|q|397320
g= *_i32(a,uint32(b)+360)
if g!=0{goto e
}
h=e
f:v= *_i32(a,uint32(l0)+4)
w=int32(*_u8(a,uint32(h)+76))
x=Fn13712(m,v,base.B2i32(w==1))
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[120]))
d=m.T0[z].(func(*base.Module,int32)int32)(m,x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[121]))
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
C=Fn13286(m,B,d,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=int32(*_u8(a,uint32(d)+4))
if E&64!=0{goto c
}
F= *_i32(a,uint32(d))
i=F-1
*_i32(a,uint32(d))=i
if i!=0{goto c
}
Fn38023(m,d)
a=m.M
c:G= *_i32(a,uint32(b)+264)
if G==0{goto b
}
f= *_i32(a,uint32(b)+4)
H= *_i32(a,uint32(f)+16)
if H==10{goto g
}
d:I=int32(*_u8(a,uint32(b)+16))
if I&2!=0{goto b
}
J= *(*int32)(unsafe.Add(a,_consts[122]))
Fn13369(m,b,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=c+16
return b
a:return 0
e:r=int32(*_u8(a,uint32(e)+76))
s=Fn11583(m,b,g,b+48,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[119]))
h=u
goto f
g:L= *_i64(a,uint32(f)+20)
N=int64(*_u16(a,uint32(f+28)))
if L^7089061012371043411|(N^25964)==0{goto b
}
goto d
goto d
}
func Fn11716(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,aK,d,b,aL,ah,B,o,aM,aN,C,D,aO,ai,aP,E int32
var F,aQ,aj,G,p,q,f,aR,ak,aS,H,I,aT,al,aU,J int32
var K,aV,am,s,an,g,L,ao,t,ap,aW,u,aX,aY,N,aZ int32
var a0,O,v,a1,a2,a3,a4,a5,a6,aq,a7,ar,as,P,a8,at int32
var Q,au,w,x,av,a9,ba,aw,R,ax,S,y,bb,ay,c,h int32
var bc,az,bd,T,U,be,aA,bf,V,W,bg,aB,e,aC,bh,bi int32
var X,Y,bj,aD,Z,aa,bk,aE,i,j,r,k,bl,aF,bm,ab int32
var ac,bn,aG,bo,ad,ae,bp,aH,z,aI,l,af,n int32
var aJ,bq,br,ag,bs int64
_=bq
A=0
aK=m.G0
d=aK-32
m.G0=d
b= *(*int32)(unsafe.Add(a,_consts[123]))
if b==A{n=A
goto a
}
*_i32(a,uint32(d)+16)=l0
aL= *_i32(a,uint32(l0)+4)
if aL&64!=0{goto r
}
ah=262
s: *_i32(a,uint32(d)+24)=ah
B=d+12
o= *_i32(a,uint32(b)+20)
aM=int32(*_u8(a,uint32(b)+8))
if aM&4!=0{goto t
}
if o!=0{goto u
}
*_i32(a,uint32(B))=0
h:p=0
q= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(d+12))
aR= *_i32(a,uint32(b)+8)
ak=aR&4
if ak!=0{goto v
}
if uint32(q)<=uint32(f){g=p
goto b
}
aU= *_i32(a,uint32(b)+16)
J=f
K=aU+f<<5+8
w:aV=int32(*_u8(a,uint32(K)))
if aV!=0{s=J
goto i
}
am=J+1
if q!=am{J=am
K=K+32
goto w
}
g=p
b:L=g
x:if L==0{goto y
}
ao=L
z:t= *_i32(a,uint32(ao))
ap= *_i32(a,uint32(t))
aW=int32(*_u8(a,uint32(ap)+6))
if aW&4==0{O=ap
goto j
}
u=Fn11446(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto k
}
aY= *_i32(a,uint32(t))
base.MemoryCopy(m,u,aY,int32(156))
N= *_i32(a,uint32(u)+8)
aZ=int32(*_u8(a,uint32(N)+4))
if aZ&64!=0{O=u
goto j
}
a0= *_i32(a,uint32(N))
*_i32(a,uint32(N))=a0+1
O=u
j:v=0
a1= *_i32(a,uint32(t)+12)
a2= *_i32(a,uint32(t)+8)
Fn12023(m,O,a1,a2,v,1,d+16,v,v)
a=m.M
a3=m.ExcPending
if a3!=0{goto k
}
a4= *(*int32)(unsafe.Add(a,_consts[82]))
if a4!=0{n=v
goto a
}
a5=int32(*_u8(a,uint32(l0)+4))
if a5&32==0{goto l
}
a6= *(*int32)(unsafe.Add(a,_consts[124]))
aq= *_i32(a,uint32(l0))
if uint32(a6)<=uint32(int32(uint32(aq-1)>>2)){goto l
}
a7= *(*int32)(unsafe.Add(a,_consts[113]))
ar= *_i32(a,uint32(a7+aq))
if ar!=0{n=ar
goto a
}
l:as= *(*int32)(unsafe.Add(a,_consts[125]))
aJ= *_i64(a,uint32(l1)+8)
if aJ==0{goto A
}
ag=aJ
B:P= *_i32(a,uint32(as)+16)
a8= *_i32(a,uint32(as)+12)
at= *_i32(a,uint32(P+(a8|base.I32_wrap_i64(ag))<<2))
if at== -1{goto C
}
Q=at+P
au= *_i32(a,uint32(Q)+24)
if au==l1{S=Q
goto m
}
w=Q
x=au
D:bs= *_i64(a,uint32(w)+16)
if bs!=ag{goto f
}
if x==0{goto f
}
av= *_i32(a,uint32(x)+16)
a9= *_i32(a,uint32(l1)+16)
if av!=a9{goto f
}
ba=Fn37983(m,x+20,l1+20,av)
a=m.M
if ba==0{S=w
goto m
}
f:aw= *_i32(a,uint32(w)+12)
if aw== -1{goto E
}
R=aw+P
ax= *_i32(a,uint32(R)+24)
if ax!=l1{w=R
x=ax
goto D
}
S=R
m:y=S
n:if y!=0{goto F
}
ay=d+12
c= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(ay))
bc= *_i32(a,uint32(b)+8)
az=bc&4
if az!=0{goto G
}
if uint32(c)<=uint32(h){goto c
}
bf= *_i32(a,uint32(b)+16)
V=h
W=bf+h<<5+8
H:bg=int32(*_u8(a,uint32(W)))
if bg!=0{e=V
goto o
}
aB=V+1
if c!=aB{V=aB
W=W+32
goto H
}
c:j=0
r= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(d+12))
bl= *_i32(a,uint32(b)+8)
aF=bl&4
if aF!=0{goto I
}
if uint32(r)<=uint32(k){l=j
goto d
}
bo= *_i32(a,uint32(b)+16)
ad=k
ae=bo+k<<5+8
J:bp=int32(*_u8(a,uint32(ae)))
if bp!=0{z=ad
goto p
}
aH=ad+1
if r!=aH{ad=aH
ae=ae+32
goto J
}
l=j
d:af=l
K:if af!=0{ao=af
goto z
}
n=j
a:m.G0=d+32
return n
r:ah=6
goto s
g: *_i32(a,uint32(B))=G
goto h
q:G=o
goto g
u:aP= *_i32(a,uint32(b)+16)
E=0
F=aP+8
L:aQ=int32(*_u8(a,uint32(F)))
if aQ!=0{G=E
goto g
}
aj=E+1
if o!=aj{E=aj
F=F+32
goto L
}
goto q
M:aN= *_i32(a,uint32(b)+16)
C=0
D=aN+8
N:aO=int32(*_u8(a,uint32(D)))
if aO!=0{G=C
goto g
}
ai=C+1
if o!=ai{C=ai
D=D+16
goto N
}
goto q
t:if o!=0{goto M
}
*_i32(a,uint32(B))=0
goto h
i:if uint32(q)<=uint32(s){g=p
goto b
}
an= *_i32(a,uint32(b)+16)
if ak!=0{goto O
}
g=an+s<<5
goto b
v:if uint32(q)<=uint32(f){g=p
goto b
}
aS= *_i32(a,uint32(b)+16)
H=f
I=aS+f<<4+8
P:aT=int32(*_u8(a,uint32(I)))
if aT!=0{s=H
goto i
}
al=H+1
if q!=al{H=al
I=I+16
goto P
}
g=p
goto b
O:L=an+s<<4
goto x
y:n=A
goto a
k:return 0
A:bq=Fn13772(m,l1)
a=m.M
br= *_i64(a,uint32(l1)+8)
ag=br
goto B
C:y=0
goto n
E:y=0
goto n
F:bb= *_i32(a,uint32(y))
n=bb
goto a
o:if uint32(c)<=uint32(e){goto c
}
aC=c-1
if az!=0{goto Q
}
if e==aC{i=c
goto e
}
bi= *_i32(a,uint32(b)+16)
Z=bi+e<<5+40
aa=e+1
R:bk=int32(*_u8(a,uint32(Z)))
if bk==0{goto S
}
i=aa
e: *_i32(a,uint32(ay))=i
goto c
G:if uint32(c)<=uint32(h){goto c
}
bd= *_i32(a,uint32(b)+16)
T=h
U=bd+h<<4+8
T:be=int32(*_u8(a,uint32(U)))
if be!=0{e=T
goto o
}
aA=T+1
if c!=aA{T=aA
U=U+16
goto T
}
goto c
U:X=bh+e<<4+24
Y=e+1
V:bj=int32(*_u8(a,uint32(X)))
if bj==0{goto W
}
i=Y
goto e
Q:if e==aC{i=c
goto e
}
bh= *_i32(a,uint32(b)+16)
goto U
W:aD=Y+1
if aD!=c{X=X+16
Y=aD
goto V
}
i=c
goto e
S:aE=aa+1
if aE!=c{Z=Z+32
aa=aE
goto R
}
i=c
goto e
p:if uint32(r)<=uint32(z){l=j
goto d
}
aI= *_i32(a,uint32(b)+16)
if aF!=0{goto X
}
l=aI+z<<5
goto d
I:if uint32(r)<=uint32(k){l=j
goto d
}
bm= *_i32(a,uint32(b)+16)
ab=k
ac=bm+k<<4+8
Y:bn=int32(*_u8(a,uint32(ac)))
if bn!=0{z=ab
goto p
}
aG=ab+1
if r!=aG{ab=aG
ac=ac+16
goto Y
}
l=j
goto d
X:af=aI+z<<4
goto K
}
func Fn11733(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,S,c,T,p,U,g,V,W,q,r,X,h,i,Y,Z int32
var s,t,aa,j,k,ab,u,ac,ad,ae,v,w,d,x,e,b int32
var l,y,z,n,A,B,C,D,E,F,G,H,I,J,K,L int32
var N,O,af int32
var P,ag,f,Q,R int64
o=0
S=m.G0
c=S-16
m.G0=c
T= *_i32(a,uint32(l0)+28)
if T!=3{goto f
}
g=l0+48
V=int32(*_u8(a,uint32(l0)+56))
if V==6{goto g
}
q=1
r=Fn11520(m,g,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if r==0{F=g
G=q
goto b
}
h=r
h:i=l0- -64
Y=int32(*_u8(a,uint32(l0)+72))
if Y==6{goto i
}
s=2
t=Fn11520(m,i,s)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if t==0{F=i
G=s
goto b
}
j=t
j:k=l0+80
ab=int32(*_u8(a,uint32(l0)+88))
if ab==4{goto k
}
u=3
ac=Fn11526(m,k,c+8,u)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{H=k
I=u
J=0
goto c
}
ag= *_i64(a,uint32(c)+8)
f=ag
l:if f<0{goto m
}
v=20
w=h+v
d= *_i32(a,uint32(h)+16)
x=j+v
e= *_i32(a,uint32(j)+16)
Q=4026531840
if uint64(Q)<=uint64(f){goto n
}
R=f
o:b=base.I32_wrap_i64(R)
if w==x{goto p
}
if uint32(d)<uint32(e){goto q
}
l=e
r:if uint32(b)<uint32(l){goto s
}
y=l
t:z=Fn37983(m,w,x,y)
a=m.M
if z!=0{goto u
}
if uint32(b)<uint32(e){goto v
}
n=e
w:if uint32(d)<uint32(n){goto x
}
A=1
y:if uint32(b)<uint32(d){goto z
}
B=d
A:if B!=n{goto B
}
C=0
C:D=C
D:E=D
E: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(E)
d:m.G0=c+16
return
e:Fn11503(m,O,N,0,K,L)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto d
f:p=3
Fn11502(m,p,p)
a=m.M
U=m.ExcPending
if U==0{K=0
L=o
N=o
O=1
goto e
}
a:return
c:K=J
L=H
N=I
O=9
goto e
b:H=F
I=G
J=4
goto c
g:W= *_i32(a,uint32(g))
h=W
goto h
i:Z= *_i32(a,uint32(i))
j=Z
goto j
k:P= *_i64(a,uint32(k))
*_i64(a,uint32(c)+8)=P
f=P
goto l
m:Fn11511(m,3,9434711,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto d
n:R=Q
goto o
p:E=0
goto E
q:l=d
goto r
s:y=b
goto t
u:D=z
goto D
v:n=b
goto w
x:A= -1
goto y
z:B=b
goto A
B:C=A
goto C
}
func Fn11735(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,X,c,Y,u,Z,g,aa,ab,v,w,ac,h,i,ad,ae int32
var x,y,af,j,k,ag,z,ah,ai,aj,A,B,d,C,e,b int32
var l,n,o,p,D,ak,E,al,F,q,G,r,H,I,J,s int32
var K,L,N,O,P,Q,R,S,T,am int32
var U,an,f,V,W int64
t=0
X=m.G0
c=X-16
m.G0=c
Y= *_i32(a,uint32(l0)+28)
if Y!=3{goto h
}
g=l0+48
aa=int32(*_u8(a,uint32(l0)+56))
if aa==6{goto i
}
v=1
w=Fn11520(m,g,v)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if w==0{K=g
L=v
goto b
}
h=w
j:i=l0- -64
ad=int32(*_u8(a,uint32(l0)+72))
if ad==6{goto k
}
x=2
y=Fn11520(m,i,x)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if y==0{K=i
L=x
goto b
}
j=y
l:k=l0+80
ag=int32(*_u8(a,uint32(l0)+88))
if ag==4{goto m
}
z=3
ah=Fn11526(m,k,c+8,z)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{N=k
O=z
P=0
goto c
}
an= *_i64(a,uint32(c)+8)
f=an
n:if f<0{goto o
}
A=20
B=h+A
d= *_i32(a,uint32(h)+16)
C=j+A
e= *_i32(a,uint32(j)+16)
V=4026531840
if uint64(V)<=uint64(f){goto p
}
W=f
q:b=base.I32_wrap_i64(W)
if B==C{goto r
}
if uint32(d)<uint32(e){goto s
}
l=e
t:if uint32(b)<uint32(l){goto u
}
n=l
v:if n==0{goto d
}
o=B
p=C
D=n
w:ak=int32(*_u8(a,uint32(o)))
E=int32(*_u8(a,uint32(ak)+uint32(_consts[126])))
al=int32(*_u8(a,uint32(p)))
F=int32(*_u8(a,uint32(al)+uint32(_consts[126])))
if E==F{goto x
}
s=E-F
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(s)
f:m.G0=c+16
return
g:Fn11503(m,T,S,0,Q,R)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto f
h:u=3
Fn11502(m,u,u)
a=m.M
Z=m.ExcPending
if Z==0{Q=0
R=t
S=t
T=1
goto g
}
a:return
c:Q=P
R=N
S=O
T=9
goto g
b:N=K
O=L
P=4
goto c
i:ab= *_i32(a,uint32(g))
h=ab
goto j
k:ae= *_i32(a,uint32(i))
j=ae
goto l
m:U= *_i64(a,uint32(k))
*_i64(a,uint32(c)+8)=U
f=U
goto n
o:Fn11511(m,3,9434711,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto f
p:W=V
goto q
r:s=0
goto e
d:if uint32(b)<uint32(e){goto y
}
r=e
z:if uint32(d)<uint32(r){goto A
}
H=1
B:if uint32(b)<uint32(d){goto C
}
I=d
D:if I!=r{goto E
}
J=0
F:s=J
goto e
s:l=d
goto t
u:n=b
goto v
x:q=1
G=D-q
if G!=0{o=o+q
p=p+q
D=G
goto w
}
goto d
y:r=b
goto z
A:H= -1
goto B
C:I=b
goto D
E:J=H
goto F
}
func Fn12419(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,e,i,p,q,r,s,t,c,u,v,w,x,b,y,f int32
var z,A,g,j,B int32
var d,k,l,C,n int64
var o float64
h=int32(*_u8(a,uint32(l0)+8))
if h!=4{goto f
}
d= *_i64(a,uint32(l0))
r=int32(*_u8(a,uint32(l2)+24))
if r&1==0{goto g
}
l=d-1
if l<d{n=l
goto c
}
o=float64(-9.223372036854776e+18)
h: *_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=o
if l1==0{b=l0
goto a
}
s=int32(*_u8(a,uint32(l1)+28))
if s&32!=0{b=l0
goto a
}
C=Fn13170(m,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=C
b=l0
a:y=int32(*_u8(a,uint32(l2)+27))
if y==0{goto d
}
f= *_i32(a,uint32(b))
z= *_i32(a,uint32(b)+4)
A= *_i32(a,uint32(l2)+12)
g=l3+A
j= *_i32(a,uint32(b)+8)
*_i32(a,uint32(g)+8)=j
*_i32(a,uint32(g)+4)=z
*_i32(a,uint32(g))=f
if j&65280==0{goto d
}
B= *_i32(a,uint32(f))
*_i32(a,uint32(f))=B+1
d:return
c: *_i64(a,uint32(l0))=n
b=l0
goto a
e:if l1!=0{goto i
}
v=int32(*_u8(a,uint32(l2)+24))
if v&1==0{goto j
}
Fn13704(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
b=c
goto a
f:if h!=10{c=l0
goto e
}
e= *_i32(a,uint32(l0))
i=e+8
p= *_i32(a,uint32(e)+24)
if p==0{c=i
goto e
}
Fn13169(m,e,0,l2,l3)
a=m.M
q=m.ExcPending
if q==0{b=i
goto a
}
b:return
g:k=d+1
if d<=k{n=k
goto c
}
o=float64(9.223372036854776e+18)
goto h
i:Fn13171(m,l1,c,0,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=c
goto a
j:Fn13702(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
b=c
goto a
}
func Fn12809(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,r,c,s,b,i,j,e,k,t,l,u,v,w,x,n int32
var y,d,z,A,f,B,o,C,D,g,E,p,F,q,G,H int32
var I int32
var J int64
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l1)+12)
c=h+r
s= *_i32(a,uint32(l1)+4)
b=l0+s
i= *_i32(a,uint32(l1)+8)
j=i-1
e= *_i32(a,uint32(h)+12)
k= *_i32(a,uint32(e)+20)
if uint32(k)<=uint32(j){goto e
}
l=j
f:u= *_i32(a,uint32(e)+28)
v=int32(*_u8(a,uint32(u+l*20)+11))
if v&2==0{goto b
}
Fn12078(m,e,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(b)+9))
if x!=0{goto g
}
h:d=Fn11437(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i64(a,uint32(d))=111669149697
*_i32(a,uint32(d)+24)=0
A= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+16)=A
J= *_i64(a,uint32(b))
*_i64(a,uint32(d)+8)=J
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
c:D= *_i32(a,uint32(l1)+4)
g=l0+D
E=int32(*_u8(a,uint32(g)+9))
if E==0{goto d
}
p= *_i32(a,uint32(g))
F= *_i32(a,uint32(p))
q=F-1
*_i32(a,uint32(p))=q
if q!=0{goto d
}
G= *_i32(a,uint32(g))
Fn13802(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d:I= *_i32(a,uint32(l0))
return I+28
b:f= *_i32(a,uint32(b))
B= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=o
*_i32(a,uint32(c)+4)=B
*_i32(a,uint32(c))=f
if o&65280==0{goto c
}
C= *_i32(a,uint32(f))
*_i32(a,uint32(f))=C+1
goto c
e:t=int32(*_u8(a,uint32(e)+5))
if t&64==0{goto b
}
l=k
goto f
a:return 0
g:n= *_i32(a,uint32(b))
y= *_i32(a,uint32(n))
*_i32(a,uint32(n))=y+1
goto h
}
func Fn12823(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,e,d,s,t,c,u,g,h,i,v,w,x,y,j,k int32
var z,l,n,A,B,C,o,b,D,E,F,G,H,I,J,p int32
var q,K,L,N,f int32
var O int64
_=I
r=m.G0
e=r-16
m.G0=e
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+4)
s=int32(*_u8(a,uint32(d)+8))
if s==7{goto d
}
j=int32(*_u8(a,uint32(d)+8))
if j==10{goto e
}
l=d
n=j
f:switch n&255-2{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
case 7:goto n
case 8,9,13,15:goto o
case 10:goto p
case 11:goto q
case 12:goto r
case 14:goto s
case 16:goto t
case 17:goto u
default:o=8793884
}
v:b=o
a: *_i32(a,uint32(e))=b
Fn13870(m,2,8753679,e)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+E)+8)=0
F= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+F)+12)= -1
G= *(*int32)(unsafe.Add(a,_consts[82]))
if G!=0{goto w
}
I=27830836
J= *(*int32)(unsafe.Add(a,_consts[127]))
p=J-1
*(*int32)(unsafe.Add(a,_consts[127]))=p
q= *_i32(a,uint32(l1)+8)
if p==0{goto x
}
y:K=int32(*(*uint8)(unsafe.Add(a,_consts[128])))
if K!=1{f=q
goto c
}
L=Fn12112(m,l0,q)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
f=L
c:m.G0=e+16
return f
d:t= *_i32(a,uint32(l1)+12)
c=Fn11437(m)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i64(a,uint32(c))=111669149697
g= *_i32(a,uint32(d))
O= *_i64(a,uint32(d)+4)
*_i32(a,uint32(c)+24)=0
*_i64(a,uint32(c)+12)=O
h=l0+t
*_i32(a,uint32(h)+8)=778
*_i32(a,uint32(h))=c
*_i32(a,uint32(c)+8)=g
i=Fn13279(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(c)+16)=775
*_i32(a,uint32(c)+8)=i
w=Fn13275(m,i,0)
a=m.M
x=m.ExcPending
if x==0{y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+y)+12)=w
f=l1+28
goto c
}
b:return 0
t:o=8787396
goto v
h:b=8879606
goto a
g:b=8905609
goto a
o:base.Wasm_trap_unreachable()
for{}
u:b=8524527
goto a
s:b=9023364
goto a
r:b=9017202
goto a
l:b=8423666
goto a
q:b=8952703
goto a
p:b=8952984
goto a
n:b=8987399
goto a
k:b=8850815
goto a
j:b=8524692
goto a
i:b=8482294
goto a
m:A= *_i32(a,uint32(l))
B= *_i32(a,uint32(A)+16)
C= *_i32(a,uint32(B)+4)
b=C+20
goto a
e:k= *_i32(a,uint32(d))
z=int32(*_u8(a,uint32(k)+16))
l=k+8
n=z
goto f
w:H= *_i32(a,uint32(l0))
f=H
goto c
x: *(*int32)(unsafe.Add(a,_consts[127]))=65536
m.Gophper.Yield(m)
a=m.M
goto y
}
func Fn12922(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,l,n,o,p,q,r,s,t,u,f,v,w,c,d,x int32
var g,y,z,e,A,h,B,i,C,D,E,F,G,j int32
var H,k,I int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
l=int32(*_u8(a,uint32(b)+204))
if l&2!=0{goto d
}
Fn13803(m,b+56)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn13803(m,b+72)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+12)
s=int32(*_u8(a,uint32(r)+5))
if s&16!=0{goto e
}
f:u= *_i32(a,uint32(l1)+4)
f=l0+u
H= *_i64(a,uint32(f))
v= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+64)=v
*_i64(a,uint32(b)+56)=H
w= *_i32(a,uint32(l1)+8)
c=l0+w
d= *_i32(a,uint32(c))
x= *_i32(a,uint32(c)+4)
g= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+80)=g
*_i32(a,uint32(b)+76)=x
*_i32(a,uint32(b)+72)=d
if g&65280!=0{goto g
}
h:z= *_i32(a,uint32(l1)+8)
e=l0+z
A=int32(*_u8(a,uint32(e)+9))
if A==0{goto b
}
h= *_i32(a,uint32(e))
B= *_i32(a,uint32(h))
i=B-1
*_i32(a,uint32(h))=i
if i!=0{goto b
}
C= *_i32(a,uint32(e))
Fn13802(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:E=int32(*_u8(a,uint32(b)+80))
if E!=4{goto c
}
k= *_i64(a,uint32(b)+72)
I= *_i64(a,uint32(b)+112)
if k<=I{goto c
}
*_i64(a,uint32(b)+112)=k
c:F=int32(*_u8(a,uint32(l1)+27))
if F!=0{goto i
}
*_i32(a,uint32(b)+104)=0
j: *_i32(a,uint32(l0))=l1
return 1
d:n=Fn12917(m,l0,l1)
a=m.M
o=m.ExcPending
if o==0{return n
}
a:return 0
e:Fn13870(m,8,8990232,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto f
g:y= *_i32(a,uint32(d))
*_i32(a,uint32(d))=y+1
goto h
i:G= *_i32(a,uint32(l1)+12)
j=l0+G
*_i32(a,uint32(b)+104)=j
*_i32(a,uint32(j)+8)=1
goto j
}
func Fn13348(m*base.Module){a:=m.M
var l,b,d,f,n,g,h,o,p,q,r,s,t,u,v,w int32
var x,y,z,A,B,C,i,D,E,F,e,G,H,I,J,K int32
var L,N,j,O,k,P,Q,R,c int32
_,_,_,_,_=p,u,B,E,J
l=m.G0
b=l-16
m.G0=b
d=0
c:f=Fn13483(m,b,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=f-392
switch g{case 0,1:c=d
goto b
case 2,3,4,6:goto e
case 5:goto f
case 7:goto g
default:}
if f==0{goto h
}
e:e=0
G= *(*int32)(unsafe.Add(a,_consts[129]))
H= *(*int32)(unsafe.Add(a,_consts[130]))
I= *(*int32)(unsafe.Add(a,_consts[131]))
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,G,H)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if uint32(g)<6{c=e
goto b
}
L=int32(*_u8(a,uint32(b)+8))
if L!=6{c=e
goto b
}
N=int32(*_u8(a,uint32(b)+9))
if N==0{c=e
goto b
}
j= *_i32(a,uint32(b))
O= *_i32(a,uint32(j))
k=O-1
*_i32(a,uint32(j))=k
if k!=0{c=e
goto b
}
P= *_i32(a,uint32(b))
Fn11415(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+8)=0
d=e
goto c
b: *_i32(a,uint32(b)+8)=0
d=c
goto c
h:Fn11968(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
m.G0=b+16
return
g:r= *(*int32)(unsafe.Add(a,_consts[129]))
s= *(*int32)(unsafe.Add(a,_consts[130]))
t= *(*int32)(unsafe.Add(a,_consts[131]))
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,r,s)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn13483(m,b,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=397{goto i
}
d:i=1
D= *(*int32)(unsafe.Add(a,_consts[131]))
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,9843598,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+8)=0
d=i
goto c
f:h=1
if d!=0{c=h
goto b
}
o= *(*int32)(unsafe.Add(a,_consts[131]))
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,9718121,1)
a=m.M
q=m.ExcPending
if q==0{c=h
goto b
}
a:return
i:y= *(*int32)(unsafe.Add(a,_consts[129]))
z= *(*int32)(unsafe.Add(a,_consts[130]))
A= *(*int32)(unsafe.Add(a,_consts[131]))
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,y,z)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
goto d
}
func Fn13355(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,e,A,l,B,C,f,D,E,F,b,G,n,H,o,p int32
var I,g,J,K,q,L,N,O,P,Q,R,S,d,r,T,s int32
var t,u,h,i,v,U,w,V,x,j,y,k,c int32
_=L
z=m.G0
e=z-16
m.G0=e
A= *(*int32)(unsafe.Add(a,_consts[132]))
l=A&32768
B=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
if B!=0{goto e
}
if l!=0{goto e
}
C= *(*int32)(unsafe.Add(a,_consts[121]))
f=Fn13252(m,C,l1)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if l2==0{c=f
goto a
}
if f!=0{c=f
goto a
}
E= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(e)+4)=E
*_i32(a,uint32(e))=l1
Fn13872(m,64,9203116,e)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
a:m.G0=e+16
return c
e:b=Fn12027(m,l1,0,1152)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
n=0
H=int32(*(*uint8)(unsafe.Add(a,_consts[133])))
if base.B2i32(l==n)&base.B2i32(H==1)==n{goto h
}
if b==0{goto f
}
O=int32(*_u8(a,uint32(b)))
if O==1{goto i
}
Q=int32(*(*uint8)(unsafe.Add(a,_consts[134])))
if Q&32==0{c=b
goto a
}
R= *_i32(a,uint32(b)+360)
S= *(*int32)(unsafe.Add(a,_consts[135]))
if R==S{c=b
goto a
}
f:d= *_i32(a,uint32(l1)+16)
r= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(r)+16)
if d!=T{goto c
}
s=20
t=r+s
u=l1+s
if t==u{goto j
}
if d==0{goto d
}
h=t
i=u
v=d
k:U=int32(*_u8(a,uint32(h)))
w=int32(*_u8(a,uint32(U)+uint32(_consts[126])))
V=int32(*_u8(a,uint32(i)))
x=int32(*_u8(a,uint32(V)+uint32(_consts[126])))
if w==x{goto l
}
k=w-x
g:if k==0{c=l0
goto a
}
c:c=0
goto a
b:return 0
h:if b!=0{c=b
goto a
}
if l2==0{goto c
}
o= *(*int32)(unsafe.Add(a,_consts[136]))
if o!=0{goto m
}
p=Fn11440(m)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[136]))=p
g=0
Fn13253(m,p,g,g,g)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K= *(*int32)(unsafe.Add(a,_consts[136]))
q=K
n:L=Fn13298(m,q,l1)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto c
m:q=o
goto n
i:P=int32(*(*uint8)(unsafe.Add(a,_consts[132])))
if P&16!=0{goto f
}
c=b
goto a
j:k=0
goto g
d:k=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto g
l:j=1
y=v-j
if y!=0{h=h+j
i=i+j
v=y
goto k
}
goto d
goto d
}
func Fn13435(m*base.Module,l0 int32)int32{a:=m.M
var o,d,p,q,r,h,s,e,t,b,i,u,j,k,f,v int32
var w,x,y,z,A,B,C,D,c,E,F,l int32
var G,H int64
var g,I,n float64
o=m.G0
d=o-16
m.G0=d
if l0==0{goto e
}
p= *_i32(a,uint32(l0)+80)
q= *_i32(a,uint32(p)+284)
r= *_i32(a,uint32(q)+4)
h= *_i32(a,uint32(l0)+48)
s= *_i32(a,uint32(h)+16)
e=0
Fn12023(m,r,h,s,d,e,e,e,e)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
b=d
f:i=int32(*_u8(a,uint32(b)+8))
if i!=10{goto g
}
F= *_i32(a,uint32(b))
b=F+8
goto f
d:m.G0=d+16
return l
e:l= -1
goto d
b:return 0
h:l=c-1
goto d
g:switch i-3{case 0:goto c
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
default:}
o:c=0
a:Fn13803(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto h
n:D= *_i32(a,uint32(b))
H= *_i64(a,uint32(D)+8)
c=base.B2i32(H!=0)
goto a
m:y= *_i32(a,uint32(b))
z= *_i32(a,uint32(y)+20)
A= *_i32(a,uint32(z)+72)
if A==3658{goto p
}
B=Fn13669(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
c=B
goto a
l:w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+24)
c=base.B2i32(x!=0)
goto a
c:c=1
goto a
k:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+16)
if 1<uint32(k){goto c
}
f=0
if k==f{c=f
goto a
}
v=int32(*_u8(a,uint32(j)+20))
if v==48{c=f
goto a
}
goto c
j:g= *_f64(a,uint32(b))
if base.F64_ne(g,g)!=0{goto q
}
n=g
r:if base.F64_ne(n,float64(0))!=0{goto c
}
goto o
i:G= *_i64(a,uint32(b))
c=base.B2i32(G!=0)
goto a
q:Fn13644(m,18)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
I= *_f64(a,uint32(b))
n=I
goto r
p:c=1
goto a
}
func Fn13522(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,z,l,e,f,n,A,B,o,p,c,q,r,g,d int32
var h,C,s,D,i,E,t,F,u,v,j,G,w,H,x,y int32
var I,J,K int32
k= *_i32(a,uint32(l0)+8)
if k!=0{goto b
}
c:return
b:b=Fn11462(m,k<<2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
l= *_i32(a,uint32(l0))
if l!=0{goto d
}
e:A= *_i32(a,uint32(l0)+8)
Fn13751(m,b,A,4,l1,9887)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
o= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=o
*_i32(a,uint32(o)+4)=0
p=1
c= *_i32(a,uint32(l0)+8)
if 2<=uint32(c){goto f
}
x=p
g:y=b+x<<2-4
I= *_i32(a,uint32(y))
*_i32(a,uint32(I))=0
J= *_i32(a,uint32(y))
*_i32(a,uint32(l0)+4)=J
Fn11415(m,b)
a=m.M
K=m.ExcPending
if K==0{goto c
}
a:return
d:e=l
f=b
h: *_i32(a,uint32(f))=e
n= *_i32(a,uint32(e))
if n!=0{e=n
f=f+4
goto h
}
goto e
f:if c!=2{goto i
}
v=p
j:j=b+v<<2
G= *_i32(a,uint32(j))
w= *_i32(a,uint32(j-4))
*_i32(a,uint32(G)+4)=w
H= *_i32(a,uint32(j))
*_i32(a,uint32(w))=H
k:x=c
goto g
i:q=1
r=c-q
g=0
d=b
l:h=d+4
C= *_i32(a,uint32(h))
s= *_i32(a,uint32(d))
*_i32(a,uint32(C)+4)=s
D= *_i32(a,uint32(h))
*_i32(a,uint32(s))=D
i=d+8
E= *_i32(a,uint32(i))
t= *_i32(a,uint32(h))
*_i32(a,uint32(E)+4)=t
F= *_i32(a,uint32(i))
*_i32(a,uint32(t))=F
u=g+2
if r&-2!=u{g=u
d=i
goto l
}
if r&q==0{goto k
}
v=g+3
goto j
}
func Fn13549(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,H,c,I,J,K,L,g,b,N,s,O,j,P,t,Q int32
var u,v,R,S,h,k,w,T,l,U,x,V,W,X,Y,d int32
var Z,aa,y,ab,n,ac,z,ad,ae,A,af,ag,o,ah,B,ai int32
var C,D,aj,ak,i,p,E,al,q,am,F,an,ao,ap,aq,e int32
var ar,G,f int32
_=J
r=0
H=m.G0
c=H-16
m.G0=c
*_i32(a,uint32(c)+12)=r
I=int32(*_u8(a,uint32(l1)+20))
if I==r{goto j
}
o= *_i32(a,uint32(l0)+16)
ah=m.G0
B=ah-16
m.G0=B
ai= *_i32(a,uint32(o)+128)
if ai!=0{goto k
}
l:D=0
aj=int32(*_u8(a,uint32(l1)+20))
if aj!=0{e=D
goto b
}
ak= *_i32(a,uint32(l1)+16)
if ak==0{e=D
goto b
}
e= -1
b:m.G0=B+16
switch e+1{case 0:f=e
goto a
case 1:goto m
default:}
ar= *_i32(a,uint32(e)+4)
G=1
f=ar&G-G
a:m.G0=c+16
return f
j:if l2!=0{f=r
goto a
}
J=Fn11837(m,l1,c+12,c+8,c+4)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
L= *_i32(a,uint32(c)+8)
g= *_i32(a,uint32(c)+4)
b=Fn11462(m,(g+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
*_i32(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
s=b+20
if g!=0{goto n
}
o:O=0
*_u8(a,uint32(g+s))=uint8(O)
j= *_i32(a,uint32(l0)+16)
P=m.G0
t=P-16
m.G0=t
Q= *_i32(a,uint32(j)+128)
if Q!=0{goto p
}
q:v=0
R=int32(*_u8(a,uint32(b)+20))
if R!=0{d=v
goto c
}
S= *_i32(a,uint32(b)+16)
if S==0{d=v
goto c
}
d= -1
c:m.G0=t+16
Z=int32(*_u8(a,uint32(b)+4))
if Z&64!=0{goto h
}
aa= *_i32(a,uint32(b))
y=aa-1
*_i32(a,uint32(b))=y
if y!=0{goto h
}
Fn11415(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto d
}
h:n= -1
if 4294967293<uint32(d-1){f=n
goto a
}
ac= *_i32(a,uint32(d)+4)
z=ac&4
ad= *_i32(a,uint32(c)+12)
ae=int32(*_u8(a,uint32(ad)))
if ae!=42{goto r
}
if z!=0{f=n
goto a
}
s:f=0
goto a
d:return 0
n:base.MemoryCopy(m,s,L,g)
goto o
t:h= *_i32(a,uint32(u))
k= *_i32(a,uint32(h)+4)
if k&14==0{goto e
}
w= *(*int32)(unsafe.Add(a,_consts[54]))
if w==0{goto u
}
l=w
v:U= *_i32(a,uint32(h)+20)
if U==l{goto e
}
if k&8!=0{goto w
}
x:if k&4!=0{goto y
}
W= *_i32(a,uint32(h)+32)
X= *_i32(a,uint32(W)+20)
Y=Fn13547(m,X,l)
a=m.M
if Y==0{goto i
}
e:d=h
goto c
p:u=Fn13325(m,j+104,b)
a=m.M
if u!=0{goto t
}
goto q
i:d= -1
goto c
u:T=Fn12017(m)
a=m.M
l=T
goto v
w:x=Fn13546(m,l,j,b)
a=m.M
if x!=0{goto z
}
if k&1!=0{goto e
}
goto x
z:d=x
goto c
y:V= *_i32(a,uint32(h)+20)
if V!=j{d=0
goto c
}
goto i
r:if z==0{f=n
goto a
}
A=21
af= *_i32(a,uint32(d)+8)
ag=Fn37990(m,l1+A,af+A)
a=m.M
if ag==0{goto s
}
f=n
goto a
m:f=0
goto a
A:i= *_i32(a,uint32(C))
p= *_i32(a,uint32(i)+4)
if p&14==0{goto f
}
E= *(*int32)(unsafe.Add(a,_consts[54]))
if E==0{goto B
}
q=E
C:am= *_i32(a,uint32(i)+20)
if am==q{goto f
}
if p&8!=0{goto D
}
E:if p&4!=0{goto F
}
ao= *_i32(a,uint32(i)+32)
ap= *_i32(a,uint32(ao)+20)
aq=Fn13547(m,ap,q)
a=m.M
if aq==0{goto g
}
f:e=i
goto b
k:C=Fn13325(m,o+104,l1)
a=m.M
if C!=0{goto A
}
goto l
g:e= -1
goto b
B:al=Fn12017(m)
a=m.M
q=al
goto C
D:F=Fn13546(m,q,o,l1)
a=m.M
if F!=0{goto G
}
if p&1!=0{goto f
}
goto E
G:e=F
goto b
F:an= *_i32(a,uint32(i)+20)
if an!=o{e=0
goto b
}
goto g
goto g
}
func Fn13665(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,e,f,g,d int32
var b,h,i,j,r,c,k,l,s int64
var n,t,u,o float64
p=int32(*_u8(a,uint32(l2)+8))
q=int32(*_u8(a,uint32(l1)+8))
e=p|q<<4&240
if e!=68{goto c
}
b= *_i64(a,uint32(l2))
h=1
i=b+h
if uint64(i)<=uint64(h){goto d
}
r= *_i64(a,uint32(l1))
c=r
e:k=base.I64_div_s(c,b)
if k*b==c{goto f
}
*_f64(a,uint32(l0))=base.F64_div(base.F64_convert_i64_s(c),base.F64_convert_i64_s(b))
a:g=5
g: *_i32(a,uint32(l0)+8)=g
d=0
b:return d
h:o= *_f64(a,uint32(l2))
if base.F64_eq(o,float64(0))!=0{goto i
}
s= *_i64(a,uint32(l1))
*_f64(a,uint32(l0))=base.F64_div(base.F64_convert_i64_s(s),o)
goto a
j:l= *_i64(a,uint32(l2))
if l==0{goto k
}
u= *_f64(a,uint32(l1))
*_f64(a,uint32(l0))=base.F64_div(u,base.F64_convert_i64_s(l))
goto a
l:n= *_f64(a,uint32(l2))
if base.F64_eq(n,float64(0))!=0{goto m
}
t= *_f64(a,uint32(l1))
*_f64(a,uint32(l0))=base.F64_div(t,n)
goto a
c:switch e-69{case 0:goto h
default:d=2
goto b
case 15:goto j
case 16:goto l
}
d:f=1
if base.I32_wrap_i64(i)==f{d=f
goto b
}
j= *_i64(a,uint32(l1))
if j!=int64(-9223372036854775807-1){c=j
goto e
}
*_i64(a,uint32(l0))=4890909195324358656
goto a
f: *_i64(a,uint32(l0))=k
g=4
goto g
m:return 1
k:return 1
i:return 1
}
func Fn13790(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,z,A,B,f,o,p,g,C,h,d,D,q,r,s,t int32
var i,j,b,k,c,E,F,u,v,G,e,l,w,x,H,y int32
n=l1&3
if n!=0{goto e
}
f=l0
f:o=int32(uint32(l1)>>2)
if o==0{y=f
goto b
}
p= *(*int32)(unsafe.Add(a,_consts[137]))
if p==0{goto g
}
q=p
r=1
h:s=f
t=o
i=q
j=r
c:if j==0{goto i
}
b=s
k=t
c=i
j:if k&1!=0{goto k
}
e=b
l:l=int32(uint32(k)>>1)
if l==0{y=e
goto b
}
w= *_i32(a,uint32(c))
if w!=0{b=e
k=l
c=w
goto j
}
x=Fn13791(m,c,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c))=x
s=e
t=l
i=x
j=0
goto c
e:z= *_i32(a,uint32(n<<2)+uint32(_consts[138]))
A=Fn13788(m,l0,z,0)
a=m.M
B=m.ExcPending
if B==0{f=A
goto f
}
a:return 0
b:return y
g:g= *(*int32)(unsafe.Add(a,_consts[139]))
if g!=0{goto m
}
h=Fn38022(m,28)
a=m.M
if h==0{goto n
}
*_i64(a,uint32(h)+4)=8589934593
d=h
o: *_i32(a,uint32(d)+20)=625
*_i64(a,uint32(d)+12)=4294967296
*(*int32)(unsafe.Add(a,_consts[137]))=d
q=d
r=0
goto h
n:Fn13872(m,1,8402509,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:C= *_i32(a,uint32(g))
*(*int32)(unsafe.Add(a,_consts[139]))=C
d=g
goto o
i: *_i32(a,uint32(i))=0
j=1
goto c
k:E=Fn13791(m,b,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if b==0{goto d
}
u= *_i32(a,uint32(b)+4)
if 8<=u{goto p
}
v=u<<2
G= *_i32(a,uint32(v)+uint32(_consts[140]))
*_i32(a,uint32(b))=G
*_i32(a,uint32(v)+uint32(_consts[140]))=b
d:e=E
goto l
p:Fn38023(m,b)
a=m.M
goto d
}
func Fn13943(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,p,d,q,i,r,j,e,s,t,f,u,v,c,w int32
var x,k,l,y,z,g,n,A,o int32
h= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(h)+72)
if b==0{goto d
}
j= *_i32(a,uint32(b)+16)
e=j+l2
s=int32(*_u8(a,uint32(b)+4))
if s&64!=0{goto b
}
t= *_i32(a,uint32(b))
if t!=1{goto b
}
f=Fn11468(m,b,1,e,24)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f)+16)=e
v= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=v& -513
g=f
c:n=g+20
if l2!=0{goto e
}
f:A=0
*_u8(a,uint32(n+e))=uint8(A)
o=g
g: *_i32(a,uint32(h)+72)=o
return 0
d:p=int32(*_u8(a,uint32(l0)+18))
*_i32(a,uint32(h)+64)=p
d=Fn11413(m,(l2+28)&-8)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(d)+16)=l2
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=644245094401
i=d+20
if l2!=0{goto h
}
i:r=0
*_u8(a,uint32(l2+i))=uint8(r)
o=d
goto g
a:return 0
h:base.MemoryCopy(m,i,l1,l2)
goto i
b:c=Fn11413(m,(e+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=644245094401
x= *_i32(a,uint32(b)+16)
k=x+1
if k!=0{goto j
}
k:y=int32(*_u8(a,uint32(b)+4))
if y&64!=0{g=c
goto c
}
z= *_i32(a,uint32(b))
*_i32(a,uint32(b))=z-1
g=c
goto c
j:l=20
base.MemoryCopy(m,c+l,b+l,k)
goto k
e:base.MemoryCopy(m,j+n,l1,l2)
goto f
}
func Fn14033(m*base.Module,l0 int32)int32{a:=m.M
var y,b,k,z,g,A,B,l,C,n,d,o,D,p,q,r int32
var E,e,s,t,u,F,f,v,G,w,h,H,I,x,J,i int32
var K,L,j,c int32
_=D
y=m.G0
b=y-48
m.G0=b
*_i32(a,uint32(b)+44)=l0
if uint32(l0)<=1023{goto f
}
g:g=1
A=Fn37746(m,l0,b+16)
a=m.M
if A!=0{c=g
goto a
}
B=int32(*_u8(a,uint32(b)+16))
if uint32((B-3)&255)<=1{goto h
}
n=1
if uint32(n)<uint32(l0-n){goto d
}
d=0
o= *(*int32)(unsafe.Add(a,_consts[141]))
D=base.B2i32(l0<d)
if l0<d{goto e
}
if o<=l0{goto e
}
p= *(*int32)(unsafe.Add(a,_consts[142]))
if p==0{goto i
}
q=p+l0*20
r= *_i32(a,uint32(q))
if 0<=r{e=r
goto c
}
E=int32(*_u8(a,uint32(q)+8))
if E!=1{e=l0
goto c
}
*(*int32)(unsafe.Add(a,_consts[12]))=8
v=0
j:if v!=0{goto d
}
G=m.G0
w=16
h=G-w
m.G0=h
H=m.Gophper.Stdio_stat(m,l0,h)
a=m.M
I= *_i32(a,uint32(h)+12)
m.G0=h+w
if H!=0{goto k
}
x=I
l:if x!=0{goto d
}
*(*int32)(unsafe.Add(a,_consts[12]))=8
c=0
a:m.G0=b+48
return c
f:k=1
z= *_i32(a,uint32(int32(uint32(l0)>>3)&536870908)+uint32(_consts[143]))
if int32(uint32(z)>>(uint(l0)%32))&k!=0{c=k
goto a
}
goto g
h:if 1023<uint32(l0){c=g
goto a
}
l=int32(uint32(l0)>>3)&536870908
C= *_i32(a,uint32(l)+uint32(_consts[143]))
*_i32(a,uint32(l)+uint32(_consts[143]))=int32(int64(C)|int64(int32(1)<<(uint(l0)%32)))
c=g
goto a
d:J=int32(*_u8(a,uint32(b)+18))
if J&4!=0{c=g
goto a
}
*_i32(a,uint32(b)+8)=33
*_i32(a,uint32(b)+4)=0
m:i=m.Gophper.Sock_poll(m,b+44,b+8,b+4,int32(1),int32(-1))
a=m.M
if i== -27{goto n
}
o:j=base.B2i32(i== -58)|base.B2i32(0<=i)
if j!=0{c=j
goto a
}
*(*int32)(unsafe.Add(a,_consts[12]))=0-i
c=j
goto a
b:v=f
goto j
c:if o<=e{f=d
goto b
}
s= *(*int32)(unsafe.Add(a,_consts[142]))
if s==0{f=d
goto b
}
t=s+e*20
u= *_i32(a,uint32(t)+12)
if u==0{f=d
goto b
}
F= *_i32(a,uint32(t)+16)
*_i32(a,uint32(b+12))=F
f=u
goto b
e:if l0<d{f=d
goto b
}
e=l0
goto c
i:e=l0
goto c
k:x=base.B2i32(l0==0)
goto l
n:K=Fn14117(m)
a=m.M
L=m.ExcPending
if L!=0{goto p
}
if K!=0{goto m
}
goto o
p:return 0
}
func Fn14704(m*base.Module,l0 int32)int32{a:=m.M
var o,k,h,A,B,C,c,l,p,q,r,s,t,u,n,d int32
var b,i,e,v,D,j,E,w,x,f,g,y,F,z int32
_=E
o= *_i32(a,uint32(l0)+128)
k= *_i32(a,uint32(l0)+68)
h= *_i32(a,uint32(k)+36)
A= *_i32(a,uint32(l0)+472)
if A!=0{goto b
}
B= *_i32(a,uint32(k)+28)
if B!=0{goto b
}
c=0
c:l=0
p=base.B2i32(h&8188!=l)|base.B2i32(uint32(o-3)<2)
if p!=0{goto d
}
q=base.B2i32(o&-3==l)
e:if h==0{goto f
}
if base.B2i32(h!=393216)|c!=0{goto g
}
z=131072
h:return z
b:C= *_i32(a,uint32(l0)+204)
c=base.B2i32(C==0)
goto c
d:q=l
goto e
f:r=131072
if c!=0{goto i
}
s=r
j:if h!=0{goto k
}
t=s
l:return t
i:s=262144
goto j
k:t=r
goto l
g:u= *_i32(a,uint32(k)+32)
if q&c==0{goto m
}
if u&393216==262144{return 262144
}
m:n=0
d=n
b=n
i=24027152
e=n
n:if int32(1)<<(uint(d)%32)&659455!=0{goto o
}
v=0
p:if v!=0{f=b
g=e
goto a
}
if p&base.B2i32(uint32(d-17)<4294967285)!=0{f=b
g=e
goto a
}
D= *_i32(a,uint32(i+4))
if D&u==0{f=b
g=e
goto a
}
j= *_i32(a,uint32(i))
E=base.B2i32(uint32(b-1)<uint32(j))
if uint32(b-1)<uint32(j){goto q
}
w=d
r:if uint32(b-1)<uint32(j){goto s
}
x=j
t:f=x
g=w
a:y=d+1
if y!=19{d=y
b=f
i=i+28
e=g
goto n
}
if f==0{goto u
}
F= *_i32(a,uint32(g*28)+uint32(_consts[144]))
z=F
goto h
o:v=c
goto p
q:w=e
goto r
s:x=b
goto t
u:return 0
}
func Fn14748(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,k,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,b,K,c,d,e,f,L,N,l,g,O,P,n,o int32
var h,p,Q,q,R,i,r,s,S,j,T int32
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
m.G0=v-32
if l0==0{j= -28
goto d
}
k=0
w=Fn14444(m,l1,8817607)
a=m.M
if w==k{b=23817200
goto a
}
x=Fn14444(m,l1,9426785)
a=m.M
if x==0{b=23817212
goto a
}
y=Fn14444(m,l1,9417986)
a=m.M
if y==0{b=23817224
goto a
}
z=Fn14444(m,l1,9366198)
a=m.M
if z==0{b=23817236
goto a
}
A=Fn14444(m,l1,9118166)
a=m.M
if A==0{b=23817248
goto a
}
B=Fn14444(m,l1,9406865)
a=m.M
if B==0{b=23817260
goto a
}
C=Fn14444(m,l1,9368257)
a=m.M
if C==0{b=23817272
goto a
}
D=Fn14444(m,l1,8956711)
a=m.M
if D==0{b=23817284
goto a
}
E=Fn14444(m,l1,8996192)
a=m.M
if E==0{b=23817296
goto a
}
F=Fn14444(m,l1,9382076)
a=m.M
if F==0{b=23817308
goto a
}
G=Fn14444(m,l1,9384744)
a=m.M
if G==0{b=23817320
goto a
}
H=Fn14444(m,l1,8573942)
a=m.M
if H==0{b=23817332
goto a
}
I=Fn14444(m,l1,9408296)
a=m.M
if I==0{b=23817344
goto a
}
J=Fn14444(m,l1,8436996)
a=m.M
if J!=0{c= -1
goto g
}
b=23817356
a:K= *_i32(a,uint32(b))
c=K
g:if 0<=c{goto h
}
i:Fn14612(m,l0,8856141)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
j= -28
d:T=m.G0
m.G0=T+32
return j
f:base.Wasm_trap_unreachable()
for{}
h:if 13<uint32(c){i=0
goto c
}
d=int32(*_u8(a,uint32(c)+uint32(_consts[145])))
e=int32(*_u8(a,uint32(c)+uint32(_consts[146])))
f= *_i32(a,uint32(l0)+uint32(_consts[147]))
if f!=0{goto j
}
*_i32(a,uint32(l0)+104)=c
k: *_i32(a,uint32(l0)+208)=d
r=l0+312
l: *_i32(a,uint32(r))=e
s=1
m:if s!=0{j=k
goto d
}
goto i
c:s=i
goto m
e:Q= *_i32(a,uint32(h))
*_i32(a,uint32(h))=e
q=1
if e==Q{i=q
goto c
}
m.T0[p].(func(*base.Module,int32,int32))(m,l0,24004224)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
i=q
goto c
n:m.T0[g].(func(*base.Module,int32,int32))(m,l0,24003392)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
n=l0+312
o= *_i32(a,uint32(l0)+uint32(_consts[147]))
if o==0{r=n
goto l
}
h=n
p=o
goto e
j:L= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(l0)+104)=c
if c!=L{goto o
}
g=f
p:O= *_i32(a,uint32(l0)+208)
*_i32(a,uint32(l0)+208)=d
if O!=d{goto n
}
h=l0+312
p=g
goto e
o:m.T0[f].(func(*base.Module,int32,int32))(m,l0,24002560)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
l= *_i32(a,uint32(l0)+uint32(_consts[147]))
if l==0{goto k
}
g=l
goto p
b:return 0
}
func Fn15034(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,s,t,u,v,w,x,g,e,k,y,z,h,l,n,A int32
var o,p,b,B,i,C,D,E,F,G,j,H,I,f,q,J int32
var r,d int32
var K,L,N int64
c=0
if l2==c{d=c
goto a
}
s= *_i32(a,uint32(l0)+28)
if s==0{goto d
}
e:K= *_i64(a,uint32(l0)+96)
if K!=0{goto f
}
g:x= *_i32(a,uint32(l0)+28)
if uint32(l2)<uint32(x){goto h
}
E= *_i32(a,uint32(l0)+116)
if E!=0{goto i
}
j: *_i32(a,uint32(l0)+112)=l1
j=l2
k: *_i32(a,uint32(l0)+116)=j
H=Fn15037(m,l0,0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
N= *_i64(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+116)
*_i64(a,uint32(l0)+8)=N+base.I64_extend_i32_u(j-f)
if H== -1{q=f
goto c
}
if f!=0{j=f
goto k
}
return l2
a:return d
d:t=Fn15035(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t== -1{d=c
goto a
}
goto e
b:return 0
f:v=Fn15036(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v== -1{d=c
goto a
}
goto g
c:J= *_i32(a,uint32(l0)+56)
if J!=0{goto l
}
r=0
m:d=r
goto a
h:g=l1
e=l2
n:k= *_i32(a,uint32(l0)+116)
if k!=0{goto o
}
h= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+112)=h
l=h
n=h
p:A= *_i32(a,uint32(l0)+28)
o=k+n
p=A+(l-o)
if uint32(p)<uint32(e){goto q
}
b=e
r:if b!=0{goto s
}
t:B= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=b+B
L= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=L+base.I64_extend_i32_u(b)
i=e-b
if i==0{goto u
}
C=Fn15037(m,l0,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C!= -1{g=g+b
e=i
goto n
}
q=i
goto c
o:y= *_i32(a,uint32(l0)+36)
z= *_i32(a,uint32(l0)+112)
l=y
n=z
goto p
q:b=p
goto r
s:base.MemoryCopy(m,o,g,b)
goto t
u:return l2
i:F=Fn15037(m,l0,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F== -1{d=c
goto a
}
goto j
l:r=l2-q
goto m
}
func Fn15227(m*base.Module,l0 int32)int32{a:=m.M
var c,b,g,h,i,j,k,l,n,d,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,e,F,G,H,I int32
var J,K,L,f,N,O,P,Q,R,S,T int32
_,_,_=q,s,z
c= *_i32(a,uint32(l0)+36)
b= *_i32(a,uint32(c)+16)
g=int32(*_u8(a,uint32(b)))
if g!=118{goto b
}
h=int32(*_u8(a,uint32(b)+1))
if h!=101{goto b
}
i=int32(*_u8(a,uint32(b)+2))
if i!=114{goto b
}
j=int32(*_u8(a,uint32(b)+3))
if j!=115{goto b
}
k=int32(*_u8(a,uint32(b)+4))
if k!=105{goto b
}
l=int32(*_u8(a,uint32(b)+5))
if l!=111{goto b
}
n=int32(*_u8(a,uint32(b)+6))
if n!=110{goto b
}
d=7
*_i32(a,uint32(c)+16)=b+d
o= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=o+d
p=int32(*_u8(a,uint32(b)+7))
if p==0{goto c
}
d:s=Fn15196(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+36)
v= *_i32(a,uint32(u)+16)
w=int32(*_u8(a,uint32(v)))
if w!=61{goto e
}
Fn15283(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn15196(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+36)
C= *_i32(a,uint32(B)+16)
D=int32(*_u8(a,uint32(C)))
switch D-34{case 0:goto f
default:case 5:goto g
}
Fn15278(m,l0,33,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:return 0
c:q=Fn15280(m,l0)
a=m.M
r=m.ExcPending
if r==0{goto d
}
a:return 0
e:Fn15278(m,l0,75,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
g:Fn15283(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=Fn15229(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+36)
P= *_i32(a,uint32(O)+16)
Q=int32(*_u8(a,uint32(P)))
if Q!=39{goto h
}
Fn15283(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return f
f:Fn15283(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=Fn15229(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+36)
H= *_i32(a,uint32(G)+16)
I=int32(*_u8(a,uint32(H)))
if I!=34{goto i
}
Fn15283(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return e
i:Fn15278(m,l0,34,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return e
h:Fn15278(m,l0,34,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return f
}
func Fn15686(m*base.Module,l0 int32){a:=m.M
var b,h,c,i,s,t,j,u,v,w,k,x,y,e,z,A int32
var f,l,B,n,o,C,D,p,E,F,q,G,H,g,I,J int32
var r,K,L,N int32
var d int64
if l0!=0{goto d
}
e:return
d:b=l0
f:h= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=0
c= *_i32(a,uint32(b)+32)
if c!=0{goto g
}
h:k= *_i32(a,uint32(b)+12)
if k!=0{goto i
}
j:e= *_i32(a,uint32(b)+28)
if e!=0{goto k
}
l:r= *_i32(a,uint32(b)+4)
if r!=0{goto m
}
b: *_i32(a,uint32(b)+32)= -1
d= -1
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
L= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[L].(func(*base.Module,int32))(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if h!=0{b=h
goto f
}
goto e
g:i= *_i32(a,uint32(c)+12)
if i!=0{goto n
}
o:j= *_i32(a,uint32(c))
if j!=0{goto p
}
q:v= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[v].(func(*base.Module,int32))(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
n:s= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[s].(func(*base.Module,int32))(m,i)
a=m.M
t=m.ExcPending
if t==0{goto o
}
a:return
p:Fn15097(m,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto q
i:x= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[x].(func(*base.Module,int32))(m,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto j
k:z= *_i32(a,uint32(b)+4)
if z!=0{g=e
goto c
}
A= *_i32(a,uint32(b)+20)
if A<=0{g=e
goto c
}
f=8
l=0
r:B= *_i32(a,uint32(b)+28)
n=B+f
o= *_i32(a,uint32(n-4))
if o!=0{goto s
}
t:p= *_i32(a,uint32(n))
if p!=0{goto u
}
v:q=l+1
G= *_i32(a,uint32(b)+20)
if q<G{f=f+12
l=q
goto r
}
H= *_i32(a,uint32(b)+28)
g=H
c:I= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[I].(func(*base.Module,int32))(m,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto l
s:C= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[C].(func(*base.Module,int32))(m,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto t
u:E= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[E].(func(*base.Module,int32))(m,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto v
m:Fn15097(m,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
goto b
}
func Fn15734(m*base.Module,l0 int32)int32{a:=m.M
var c,D,E,F,e,G,f,H,s,b,I,n,t,o,p,u int32
var J,v,g,K,h,w,q,r,x,L,y,i,z,A,N,O int32
var P,Q,R,S,d,j,T,B,U,C,V,k,W,X,Y,l int32
var Z int32
c=0
D=m.G0
E=m.G4
if D-E<65536{goto j
}
F=m.G0
m.G0=F-32
if l0==0{l=c
goto c
}
e= *_i32(a,uint32(l0)+64)
if e==0{l=c
goto c
}
if e==0{d=c
goto b
}
G= *_i32(a,uint32(e)+4)
if G==18{d=c
goto b
}
f=e
k:H= *_i32(a,uint32(f)+4)
if H!=1{goto f
}
s= *_i32(a,uint32(f)+44)
if s==0{goto f
}
b=s
l:I= *_i32(a,uint32(b)+36)
if I==0{goto g
}
n= *_i32(a,uint32(b)+8)
t=8859716
if n==t{goto m
}
if n==0{goto n
}
o=n
p=t
o:u=int32(*_u8(a,uint32(o)))
J=int32(*_u8(a,uint32(p)))
if u!=J{goto p
}
v=1
if u!=0{o=o+v
p=p+v
goto o
}
g=1
d:if g==0{goto g
}
K= *_i32(a,uint32(b)+36)
h= *_i32(a,uint32(K)+8)
if h==8994066{goto h
}
w=8994066
if h==w{goto q
}
if h==0{goto r
}
q=h
r=w
s:x=int32(*_u8(a,uint32(q)))
L=int32(*_u8(a,uint32(r)))
if x!=L{goto t
}
y=1
if x!=0{q=q+y
r=r+y
goto s
}
i=1
e:if i!=0{goto h
}
g:z= *_i32(a,uint32(b)+24)
if z!=0{b=z
goto l
}
f:A= *_i32(a,uint32(f)+20)
if A!=0{f=A
goto k
}
d=c
b:j=d
u:if j==0{l=c
goto c
}
T= *_i32(a,uint32(l0)+88)
B=Fn15102(m,T,j,-1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if B==0{goto v
}
w:X= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[X].(func(*base.Module,int32))(m,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
l=B
c:Z=m.G0
m.G0=Z+32
return l
j:base.Wasm_trap_unreachable()
for{}
x:N= *_i32(a,uint32(b)+4)
switch N-2{case 0:goto y
default:d=c
goto b
case 14:goto z
}
h:goto x
m:g=1
goto d
n:g=0
goto d
p:g=0
goto d
q:i=1
goto e
r:i=0
goto e
t:i=0
goto e
z:Q= *_i32(a,uint32(b)+48)
R=Fn15578(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=R
goto b
y:O=Fn15408(m,b)
a=m.M
P=m.ExcPending
if P==0{j=O
goto u
}
a:return 0
v:C= *_i32(a,uint32(l0)+20)
if C!=0{goto A
}
k=0
Fn15147(m,k,k,k,1,k)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
i: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
goto w
A:Fn15273(m,C)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto i
goto i
}
func Fn15740(m*base.Module,l0 int32){a:=m.M
var x,y,z,b,A,h,c,i,j,B,k,C,D,E,d,l int32
var F,e,G,H,n,I,J,o,p,q,f,r,s,K,t,L int32
var N,O,g,u,P,v,Q,R,w,S,T,U,V,W int32
x=m.G0
y=m.G4
if x-y<65536{goto d
}
z=m.G0
m.G0=z-32
if l0!=0{goto e
}
f:W=m.G0
m.G0=W+32
return
d:base.Wasm_trap_unreachable()
for{}
e:b= *_i32(a,uint32(l0)+40)
if b!=0{goto g
}
h:n= *_i32(a,uint32(l0)+44)
if n!=0{goto i
}
j:o= *_i32(a,uint32(l0)+68)
if o!=0{goto k
}
l:w= *_i32(a,uint32(l0)+80)
if w!=0{goto m
}
b:U= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[U].(func(*base.Module,int32))(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto f
g:A= *_i32(a,uint32(l0)+44)
if A==0{e=b
goto c
}
h= *_i32(a,uint32(l0)+32)
if h<=0{e=b
goto c
}
c=12
i=h
j=0
n:B= *_i32(a,uint32(l0)+40)
k= *_i32(a,uint32(B+c))
if k!=0{goto o
}
d=i
p:l=j+1
if l<d{c=c+16
i=d
j=l
goto n
}
F= *_i32(a,uint32(l0)+40)
e=F
c:G= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[G].(func(*base.Module,int32))(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto h
o:C= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[C].(func(*base.Module,int32))(m,k)
a=m.M
D=m.ExcPending
if D==0{E= *_i32(a,uint32(l0)+32)
d=E
goto p
}
a:return
i:I= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[I].(func(*base.Module,int32))(m,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto j
k:p= *_i32(a,uint32(l0)+52)
if 0<p{goto q
}
v=o
r:Q= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[Q].(func(*base.Module,int32))(m,v)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto l
q:q=0
f=q
r=p
s=q
s:K= *_i32(a,uint32(l0)+68)
t= *_i32(a,uint32(K+f))
if t!=0{goto t
}
g=r
u:u=s+1
if u<g{f=f+8
r=g
s=u
goto s
}
P= *_i32(a,uint32(l0)+68)
v=P
goto r
t:L= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[L].(func(*base.Module,int32))(m,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+52)
g=O
goto u
m:S= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[S].(func(*base.Module,int32))(m,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
goto b
}
func Fn15772(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,n,b,o,g,p,q,r,s,i,h,j,t,d,u,v int32
var k,w,x,l,y,z,A,B,e int32
var c int64
f=0
if l0==f{e=f
goto b
}
if l1==0{e=f
goto b
}
if l3==0{e=f
goto b
}
n= *(*int32)(unsafe.Add(a,_consts[149]))
b=m.T0[n].(func(*base.Module,int32)int32)(m,64)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{goto c
}
c=0
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i32(a,uint32(b)+60)=l5
*_i32(a,uint32(b)+8)=2
*_i32(a,uint32(b)+4)=5
if l4!=0{goto d
}
e:r=Fn15578(m,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
l=r
f: *_i32(a,uint32(b)+20)=l
y=Fn15770(m,l0,l1,l2,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y<0{goto g
}
if l2!=0{e=l2
goto b
}
B= *_i32(a,uint32(l0)+28)
e=B
b:return e
a:return 0
c: *_i32(a,uint32(l0)+12)=2
g=0
Fn15147(m,g,g,g,14,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
h:i=Fn37997(m,l4)
a=m.M
h=Fn37997(m,l3)
a=m.M
j=i+h
t= *(*int32)(unsafe.Add(a,_consts[149]))
d=m.T0[t].(func(*base.Module,int32)int32)(m,j+2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d==0{goto i
}
if h!=0{goto j
}
k:k=d+h
w=124
*_u8(a,uint32(k))=uint8(w)
if i!=0{goto l
}
m:x=0
*_u8(a,uint32(d+j+1))=uint8(x)
l=d
goto f
d:q=int32(*_u8(a,uint32(l4)))
if q!=0{goto h
}
goto e
i:Fn15757(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
j:base.MemoryCopy(m,d,l3,h)
goto k
l:base.MemoryCopy(m,k+1,l4,i)
goto m
g:Fn15757(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
}
func Fn15803(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,w,x,e,y,b,k,l,n,c,f,d,o,g,p,z int32
var q,h,A,B,i,r,C,s,D,E,t,u,v,F int32
j=0
if l1==j{goto c
}
w=Fn37997(m,l1)
a=m.M
x= *(*int32)(unsafe.Add(a,_consts[149]))
e=m.T0[x].(func(*base.Module,int32)int32)(m,w+1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if e!=0{goto d
}
i=0
if l0!=0{goto e
}
t=i
u=j
v=i
f:Fn15147(m,u,t,v,19,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return 0
c:return 0
a:return 0
d:b=l1
g:k=int32(*_u8(a,uint32(b)))
l=k-9
if int32(1)<<(uint(l)%32)&8388627!=0{goto h
}
n=0
i:if n!=0{goto j
}
c=k
f=b
d=e
k:switch c&255{case 0:goto b
default:case 9,10,13,32:goto l
}
q=c
h=f+1
m: *_u8(a,uint32(d))=uint8(q)
A=int32(*_u8(a,uint32(h)))
c=A
f=h
d=d+1
goto k
h:n=base.B2i32(uint32(l)<=23)
goto i
j:b=b+1
goto g
n:B=0
*_u8(a,uint32(d))=uint8(B)
return e
b:goto n
o:q=32
h=g
goto m
l:o=c
g=f
p:switch o&255{case 0:goto b
default:goto o
case 9,10,13,32:}
p=g+1
z=int32(*_u8(a,uint32(p)))
o=z
g=p
goto p
e:r= *_i32(a,uint32(l0)+12)
if r==0{goto q
}
s=i
r:D= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=D+1
E= *_i32(a,uint32(l0))
t=s
u=r
v=E
goto f
q:C= *_i32(a,uint32(l0)+4)
s=C
goto r
}
func Fn15831(m*base.Module,l0 int32){a:=m.M
var s,D,E,F,G,c,d,H,b,h,t,I,J,g,K,L int32
var N,i,j,k,l,u,O,v,e,n,o,p,q,w,P,x int32
var f,y,Q,R,S,T,U,V,r,W,z,X,Y,A,Z,aa int32
var B,C,ab,ac int32
s=0
D=m.G0
E=m.G4
if D-E<65536{goto g
}
F=m.G0
m.G0=F-32
G= *_i32(a,uint32(l0)+48)
if 0<G{goto h
}
i: *_i32(a,uint32(l0)+48)=0
ac=m.G0
m.G0=ac+32
return
g:base.Wasm_trap_unreachable()
for{}
h:c=s
d=s
j:H= *_i32(a,uint32(l0)+56)
b=H+c*24
if 4<d{r=d
goto e
}
if c!=0{goto k
}
l:Q= *_i32(a,uint32(b))
R= *_i32(a,uint32(b)+8)
S= *_i32(a,uint32(b)+12)
T= *_i32(a,uint32(b)+16)
U= *_i32(a,uint32(b)+20)
Fn15832(m,l0,Q,R,S,T,U)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
r=d+1
e:W=int32(*_u8(a,uint32(b)+4))
if W&1!=0{goto m
}
n:C=c+1
ab= *_i32(a,uint32(l0)+48)
if C<ab{c=C
d=r
goto j
}
goto i
k:h=20
t=c
o:I= *_i32(a,uint32(b))
J= *_i32(a,uint32(l0)+56)
g=J+h
K= *_i32(a,uint32(g-20))
if I!=K{goto d
}
L= *_i32(a,uint32(b)+8)
N= *_i32(a,uint32(g-12))
if L!=N{goto d
}
i= *_i32(a,uint32(b)+16)
j= *_i32(a,uint32(g-4))
if i==j{goto p
}
if i==0{goto q
}
if j==0{goto r
}
k=i
l=j
s:u=int32(*_u8(a,uint32(k)))
O=int32(*_u8(a,uint32(l)))
if u!=O{goto t
}
v=1
if u!=0{k=k+v
l=l+v
goto s
}
e=1
a:if e==0{goto d
}
n= *_i32(a,uint32(b)+20)
o= *_i32(a,uint32(g))
if n==o{goto u
}
if n==0{goto v
}
if o==0{goto w
}
p=n
q=o
x:w=int32(*_u8(a,uint32(p)))
P=int32(*_u8(a,uint32(q)))
if w!=P{goto y
}
x=1
if w!=0{p=p+x
q=q+x
goto x
}
f=1
b:if f!=0{r=d
goto e
}
d:y=t-1
if y!=0{h=h+24
t=y
goto o
}
goto l
p:e=1
goto a
q:e=0
goto a
r:e=0
goto a
t:e=0
goto a
u:f=1
goto b
v:f=0
goto b
w:f=0
goto b
y:f=0
goto b
c:return
m:z= *_i32(a,uint32(b)+16)
if z!=0{goto z
}
A: *_i32(a,uint32(b)+16)=0
A= *_i32(a,uint32(b)+20)
if A!=0{goto B
}
f:B=0
*_i32(a,uint32(b)+4)=B
*_i32(a,uint32(b)+20)=B
goto n
z:X= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[X].(func(*base.Module,int32))(m,z)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
goto A
B:Z= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[Z].(func(*base.Module,int32))(m,A)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
goto f
goto f
}
func Fn15896(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,n,c,A,d,o,e,p,q,r,f,g,h,s,B,t int32
var b,C,u,D,E,i,v,w,x,j,F,G,H,I,J,K int32
var L,k,N,O,y,P,Q,l int32
z= *_i32(a,uint32(l0)+36)
if z!=0{goto e
}
x= *_i32(a,uint32(l0)+160)
if x!=0{goto f
}
L= *_i32(a,uint32(l0)+108)
k= *_i32(a,uint32(L)+4)
if k!=0{goto g
}
h:Fn15891(m,l0,8994444,8954320)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return 0
c:return l
e:n= *_i32(a,uint32(l0)+96)
if n<0{l=0
goto c
}
c=n
i:A= *_i32(a,uint32(l0)+100)
d= *_i32(a,uint32(A+c<<2))
o= *_i32(a,uint32(d)+68)
if 0<o{goto j
}
k:w=0
if w<c{c=c-1
goto i
}
l=w
goto c
j:e=4
p=o
q=0
l:r= *_i32(a,uint32(d)+64)
f= *_i32(a,uint32(r+e-4))
if l1==0{goto m
}
if l1==f{goto n
}
if l1==0{goto o
}
if f==0{goto p
}
g=l1
h=f
q:s=int32(*_u8(a,uint32(g)))
B=int32(*_u8(a,uint32(h)))
if s!=B{goto r
}
t=1
if s!=0{g=g+t
h=h+t
goto q
}
b=1
b:if b==0{goto s
}
C= *_i32(a,uint32(d)+64)
u=C
t:D= *_i32(a,uint32(e+u))
return D
d:v=q+2
if v<i<<1{e=e+8
p=i
q=v
goto l
}
goto k
s:E= *_i32(a,uint32(d)+68)
i=E
goto d
m:if f==0{u=r
goto t
}
i=p
goto d
n:b=1
goto b
o:b=0
goto b
p:b=0
goto b
r:b=0
goto b
f:j=Fn15719(m,x,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if j==0{goto u
}
G= *_i32(a,uint32(l0)+156)
H=Fn15102(m,G,j,-1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[J].(func(*base.Module,int32))(m,j)
a=m.M
K=m.ExcPending
if K==0{return H
}
a:return 0
u:return 0
v:y=Fn15433(m,k,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if y==0{goto w
}
Q= *_i32(a,uint32(y)+8)
l=Q
goto c
g:N= *_i32(a,uint32(k)+32)
if N!=0{goto v
}
goto h
w:return 0
}
func Fn16230(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,c,p,q,r,i,f,d,j,s,t,k,u,b int32
var v,g,w,x,y,h,z int32
var e int64
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
c=o-32
m.G0=c
if l0==0{goto b
}
if l1!=0{goto f
}
q= *_i32(a,uint32(l0)+20)
if q<0{goto g
}
i= *_i32(a,uint32(l0)+12)
if i==0{goto c
}
f= *_i32(a,uint32(i)+200)
if f==0{goto c
}
d= *_i32(a,uint32(f)+4)
if d==0{goto c
}
j=0
*_i32(a,uint32(d)+8)=j
*_i32(a,uint32(d))=2
s= *_i32(a,uint32(d)+24)
*_i32(a,uint32(f)+4)=s
*_i32(a,uint32(d)+24)=j
t= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=t-1
h=d
d:Fn16145(m,l0,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=c+32
return
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(c)+16)=8536904
Fn16140(m,l0,12,9742251,c+16)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return
g: *_i32(a,uint32(c))=8648501
Fn16140(m,l0,23,9742251,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
c:k=0
u= *(*int32)(unsafe.Add(a,_consts[149]))
b=m.T0[u].(func(*base.Module,int32)int32)(m,48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b!=0{goto h
}
*_i32(a,uint32(l0)+8)=15
g= *_i32(a,uint32(l0)+12)
if g==0{h=k
goto d
}
w= *_i32(a,uint32(g)+132)
x= *_i32(a,uint32(g)+128)
Fn15147(m,w,0,x,12,g+136)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=k
goto d
h:e=0
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i32(a,uint32(b))=2
h=b
goto d
}
func Fn16317(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,c,o,p,g,q,r,s,h,t,i,u,v,w,d,x int32
var y,z,j,A,e,B,C,f,D,E,F,G,H,I,J,K int32
var L,N,k,O,l,P,Q,R,b int32
_=Q
n=m.G0
c=n-16
m.G0=c
o= *_i32(a,uint32(l0)+296)
if o!=0{goto c
}
p= *_i32(a,uint32(l0)+292)
g=Fn17205(m,p,3,0,c+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if g<=0{goto e
}
i=Fn17984(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+296)=i
if i==0{goto f
}
y= *_i32(a,uint32(l0)+4)
z=Fn16340(m,l0)
a=m.M
j=z&255
if uint32(j)<=14{goto g
}
e=0
h:if e==0{goto i
}
E= *_i32(a,uint32(l0)+296)
F=Fn17991(m,E,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto j
}
d:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9133198,104,8598850)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
k=0
Fn16899(m,l0,80,786691,k,k)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=0
b:m.G0=c+16
return b
c:l=1
if l1!=0{b=l
goto b
}
P= *_i32(a,uint32(l0)+292)
Q=Fn17198(m,P)
a=m.M
R=m.ExcPending
if R==0{*_i32(a,uint32(l0)+292)=0
b=l
goto b
}
a:return 0
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9133198,86,8598850)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=0
Fn16899(m,l0,80,332,h,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=0
goto b
f:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9133198,92,8598850)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=0
Fn16899(m,l0,80,524294,d,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=d
goto b
g:A= *_i32(a,uint32(y+j<<2)+840)
e=A
goto h
i:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9133198,99,8598850)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f=0
Fn16899(m,l0,80,297,f,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=f
goto b
j:H= *_i32(a,uint32(l0)+296)
I= *_i32(a,uint32(c)+12)
J=Fn17992(m,H,I,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto c
}
goto d
goto d
}
func Fn16462(m*base.Module,l0 int32)int32{a:=m.M
var r,s,t,b,e,u,k,v,w,x,y,l,z,f,A,B int32
var g,C,D,E,F,G,H,I,J,K,n,L,N,O,P,Q int32
var d,R,S,h,T,o,p,q,i,j,c int32
r=m.G0
s=m.G4
if r-s<65536{goto g
}
t=m.G0
b=t-32
m.G0=b
e= -1
if l0==0{c=e
goto b
}
u= *_i32(a,uint32(l0))
if u!=0{c=e
goto b
}
k= *_i32(a,uint32(l0)+96)
v=base.B2i32(k==1)
*_i32(a,uint32(l0)+124)=v
if k==1{c=e
goto b
}
w= *_i32(a,uint32(l0)+56)
if w==0{goto h
}
f=0
if l0==f{g=f
goto c
}
A= *_i32(a,uint32(l0))
if A!=0{g=f
goto c
}
B= *_i32(a,uint32(l0)+128)
g=B
c:if g==0{goto i
}
Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9133944,2979,8708182)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n=0
Fn17930(m,20,407,n,n)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
j:i=e
j=1
d: *_i32(a,uint32(l0)+124)=j
c=i
b:m.G0=b+32
return c
g:base.Wasm_trap_unreachable()
for{}
h:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9133944,2960,8708182)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=0
Fn17930(m,20,276,l,l)
a=m.M
z=m.ExcPending
if z==0{goto j
}
a:return 0
e:R= *_i32(a,uint32(l0)+96)
if R!=1{c=d
goto b
}
S= *_i32(a,uint32(l0)+124)
if S!=0{c=d
goto b
}
h=Fn17920(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if h==0{i=d
j=2
goto d
}
o=2
if h&-8388608==16777216{goto k
}
p=1
l:if h<0{goto m
}
q=p
n:i=d
j=q
goto d
f:N= *_i32(a,uint32(l0)+12)
O= *_i32(a,uint32(N)+60)
P=m.T0[O].(func(*base.Module,int32)int32)(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d=P
goto e
i:C=int32(*_u8(a,uint32(l0)+2017))
if C&1==0{goto f
}
D=Fn17176(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto f
}
*_i32(a,uint32(b)+24)=2
*_i32(a,uint32(b)+12)=l0
*_i64(a,uint32(b)+16)=0
F= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(F)+60)
*_i32(a,uint32(b)+28)=G
H=Fn16450(m,l0,b+12,10598)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=H
goto e
k:p=o
goto l
m:q=o
goto n
}
func Fn16565(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,o,p,q,r,s,t,u,v,k,w,x,b,y,c,d int32
var e,g,l,z,h,j,n,A,B,i,C int32
f=0
o=m.G0
p=m.G4
if o-p<65536{goto f
}
q=m.G0
m.G0=q-32
if l1==0{i=f
goto b
}
r= *_i32(a,uint32(l1)+584)
if r==0{i=f
goto b
}
s= *_i32(a,uint32(l0)+604)
t= *_i32(a,uint32(s))
if base.B2i32(t==1)==0{i=f
goto b
}
u= *_i32(a,uint32(l1)+584)
if u==0{goto g
}
v= *_i32(a,uint32(l0)+24)
k=Fn18716(m,v,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if k==0{goto h
}
x= *_i32(a,uint32(l0)+24)
b=Fn18715(m,x,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c= *_i32(a,uint32(b)+796)
if c==0{h=b
goto c
}
d= *_i32(a,uint32(b)+792)
if d==0{h=b
goto c
}
e=l0+32
g=l0+36
if g==c{goto i
}
if d==e{goto j
}
*_i32(a,uint32(c)+792)=d
z= *_i32(a,uint32(b)+792)
*_i32(a,uint32(z)+796)=c
d: *_i32(a,uint32(b)+796)=0
*_i64(a,uint32(b)+788)=0
h=b
c: *_i32(a,uint32(l1)+664)=1
j=h
k:n= *_i32(a,uint32(l0)+60)
if n!=0{goto l
}
e:Fn16556(m,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=base.B2i32(j!=0)
b:C=m.G0
m.G0=C+32
return i
f:base.Wasm_trap_unreachable()
for{}
g:j=f
goto k
a:return 0
h:h=0
goto c
i:if d!=e{*_i32(a,uint32(d)+796)=g
*_i32(a,uint32(g))=d
goto d
}
l=0
*_i32(a,uint32(g))=l
*_i32(a,uint32(e))=l
goto d
j: *_i32(a,uint32(c)+792)=e
*_i32(a,uint32(e))=c
goto d
l:m.T0[n].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto e
goto e
}
func Fn16862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,b,i,e,q,j,d,r,k,l,s,t,f,u,v,g int32
var n,w,x,o,y,z,A,B,C,D,h,E,c int32
p=m.G0
b=p-16
m.G0=b
i= *_i32(a,uint32(l1)+8)
if uint32(i)<2{goto c
}
e= *_i32(a,uint32(l1))
q=int32(*_u8(a,uint32(e)))
j=int32(*_u8(a,uint32(e)+1))
d=q<<8|j
if i-2!=d{goto c
}
r= *_i32(a,uint32(l1)+4)
k=0
*_i32(a,uint32(l1)+8)=k
l=e+2
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(l1))=l+d
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=r
if d==k{goto c
}
if j&1==0{goto e
}
c:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9123752,1221,8558546)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=0
Fn16899(m,l0,50,110,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=f
b:m.G0=b+16
return c
e:v= *_i32(a,uint32(l0)+952)
if v!=0{goto f
}
d:y= *_i32(a,uint32(l0)+2168)
Fn18829(m,y,9123752,1226)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i64(a,uint32(l0)+2164)=0
A=Fn16627(m,b+4,l0+2168,l0+2164)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{c=1
goto b
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9123752,1239,8558546)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=0
Fn16899(m,l0,80,786691,h,h)
a=m.M
E=m.ExcPending
if E==0{c=h
goto b
}
a:return 0
f:g=1
n= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(n)+116)
x=int32(*_u8(a,uint32(w)+40))
if x&8!=0{c=g
goto b
}
o= *_i32(a,uint32(n))
if o<772{c=g
goto b
}
if o==65536{c=g
goto b
}
goto d
goto d
}
func Fn17042(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,b,e,p,h,q,r,f,s,i,n,o,t,u,v,g int32
var w,j,k,l,x,y,z,A,d int32
_,_,_=p,s,w
a=l2
if l0!=0{goto c
}
if 128<=uint32(a){b=4
goto b
}
return 1
b:if uint32(a)<=2047{goto d
}
if uint32(a)<=65535{goto e
}
if 1114111<uint32(a){goto f
}
g=4
w=base.B2i32(uint32(b)<uint32(g))
if uint32(b)<uint32(g){goto g
}
j=g
h:if l0==0{d=j
goto a
}
if uint32(b)<uint32(g){d=j
goto a
}
k=63
l=128
x=a&k|l
*(*uint8)(unsafe.Add(c,uint32(l0)+3))=uint8(x)
y=int32(uint32(a)>>18)|240
*(*uint8)(unsafe.Add(c,uint32(l0)))=uint8(y)
z=int32(uint32(a)>>6)&k|l
*(*uint8)(unsafe.Add(c,uint32(l0)+2))=uint8(z)
A=int32(uint32(a)>>12)&k|l
*(*uint8)(unsafe.Add(c,uint32(l0)+1))=uint8(A)
d=4
a:return d
i:if 127<uint32(a){b=l1
goto b
}
*(*uint8)(unsafe.Add(c,uint32(l0)))=uint8(a)
return 1
c:if 0<l1{goto i
}
return-1
d:e=2
p=base.B2i32(uint32(b)<uint32(e))
if uint32(b)<uint32(e){goto j
}
h=e
k:if l0==0{d=h
goto a
}
if uint32(b)<uint32(e){d=h
goto a
}
q=a&63|128
*(*uint8)(unsafe.Add(c,uint32(l0)+1))=uint8(q)
r=int32(uint32(a)>>6)|192
*(*uint8)(unsafe.Add(c,uint32(l0)))=uint8(r)
return 2
j:h= -1
goto k
e:if a&63488==55296{goto l
}
f=3
s=base.B2i32(uint32(b)<uint32(f))
if uint32(b)<uint32(f){goto m
}
i=f
n:if l0==0{d=i
goto a
}
if uint32(b)<uint32(f){d=i
goto a
}
n=63
o=128
t=a&n|o
*(*uint8)(unsafe.Add(c,uint32(l0)+2))=uint8(t)
u=int32(uint32(a)>>12)|224
*(*uint8)(unsafe.Add(c,uint32(l0)))=uint8(u)
v=int32(uint32(a)>>6)&n|o
*(*uint8)(unsafe.Add(c,uint32(l0)+1))=uint8(v)
return 3
l:return-2
m:i= -1
goto n
f:return-2
g:j= -1
goto h
}
func Fn17178(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,G,H,I,l,f,p,h,c,J,K,L,N,v,n int32
var i,e,w,x,q,O,y,r,j,z,s,P,A,B,t,Q int32
var R,k,S,C,T,U,V,D,u,o,E,W,X,Y,F,d int32
g=0
if l1==g{d=g
goto a
}
b= *_i32(a,uint32(l0)+40)
if b==0{d=g
goto a
}
G= *_i32(a,uint32(l0)+44)
if G==0{d=g
goto a
}
H= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=H& -16
I= *_i32(a,uint32(b)+12)
l=l1
f=l2
p=g
h=I
d:if h!=0{goto e
}
n=l
i=f
e=p
f:w= *_i32(a,uint32(l0)+44)
x= *_i32(a,uint32(b))
if x<i{goto g
}
R= *_i32(a,uint32(b)+8)
k=Fn17207(m,w,R,x)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if k<=0{goto h
}
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+16)=0
l=n
f=i
p=e
h=k
goto d
a:return d
i:E= *_i32(a,uint32(l0)+44)
W= *_i32(a,uint32(E)+32)
*_i32(a,uint32(l0)+32)=W
X= *_i32(a,uint32(l0)+28)
Y= *_i32(a,uint32(E)+28)
*_i32(a,uint32(l0)+28)=X|Y&15
if 0<=u{d=o
goto a
}
if 0<o{goto j
}
F=u
k:return F
e:if h<f{goto l
}
c=f
m:if c!=0{goto n
}
o:L= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=L+c
N= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=N-c
v=p+c
if f<=h{d=v
goto a
}
n=l+c
i=f-c
e=v
goto f
l:c=h
goto m
n:J= *_i32(a,uint32(b)+8)
K= *_i32(a,uint32(b)+16)
base.MemoryCopy(m,l,J+K,c)
goto o
c:goto i
g:q=Fn17207(m,w,n,i)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if q<=0{u=q
o=e
goto c
}
y=n
r=i
j=q
z=e
p:s=j+z
if r==j{d=s
goto a
}
P= *_i32(a,uint32(l0)+44)
A=y+j
B=r-j
t=Fn17207(m,P,A,B)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if 0<t{y=A
r=B
j=t
z=s
goto p
}
u=t
o=s
goto c
b:return 0
h:C= *_i32(a,uint32(l0)+44)
T= *_i32(a,uint32(C)+32)
*_i32(a,uint32(l0)+32)=T
U= *_i32(a,uint32(l0)+28)
V= *_i32(a,uint32(C)+28)
*_i32(a,uint32(l0)+28)=U|V&15
if 0<=k{d=e
goto a
}
if 0<e{goto q
}
D=k
r:d=D
goto a
q:D=e
goto r
j:F=o
goto k
}
func Fn17304(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,Y,y,Z,f,b,z,A,B,g,C,D,h,i int32
var E,F,j,k,G,l,n,H,o,p,I,J,K,L,N,O int32
var P,Q,aa,q,R,S,r,T,s,t,U,u,v,V,w,x int32
var W,X int32
c=0
d= *_i32(a,uint32(l0)+4)
e=d-1
Y=int32(*_u8(a,uint32(l0)+16))
if Y&4!=0{y= *_i32(a,uint32(l0)+8)
if 0<y{Z= *_i32(a,uint32(l0))
f=Z
b=e
z=c
A=y
B=c
for{if b!=0{g=B
}else{g= -1
}
C=0
D=16
h= *_i32(a,uint32(f))
i=int32(uint32(h)>>(uint(D)%32))
if i!=0{E=D
}else{E=C
}
F=0
if i!=0{j=i
}else{j=h
}
k=int32(uint32(j)>>8)
if k!=0{G=8
}else{G=F
}
if k!=0{l=k
}else{l=j
}
n=int32(uint32(l)>>4)
if n!=0{H=4
}else{H=0
}
if n!=0{o=n
}else{o=l
}
p=int32(uint32(o)>>2)
if p!=0{I=2
}else{I=0
}
if p!=0{J=p
}else{J=o
}
if b!=0{K=C
}else{K=E|base.B2i32(h!=F)|G|H|I+base.B2i32(1<uint32(J))
}
L=(g^-1)&32+z+K
N=1
O=A-N
if O!=0{f=f+4
b=b-N
z=L
A=O
B=g
continue
}
break
break
}
P=L
}else{P=c
}
if d!=0{Q=P
}else{Q=0
}
return Q
}
if d==0{return 0
}
aa= *_i32(a,uint32(l0))
q= *_i32(a,uint32(aa+e<<2))
R=0
S=16
r=int32(uint32(q)>>(uint(S)%32))
if r!=0{T=S
}else{T=R
}
if r!=0{s=r
}else{s=q
}
t=int32(uint32(s)>>8)
if t!=0{U=8
}else{U=0
}
if t!=0{u=t
}else{u=s
}
v=int32(uint32(u)>>4)
if v!=0{V=4
}else{V=0
}
if v!=0{w=v
}else{w=u
}
x=int32(uint32(w)>>2)
if x!=0{W=2
}else{W=0
}
if x!=0{X=x
}else{X=w
}
return e<<5|base.B2i32(q!=R)|T|U|V|W+base.B2i32(1<uint32(X))
}
func Fn17339(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,x,b,y,d,j,z,e,p,k,q,r,f,l,s,A int32
var g,t,B,h,n,u,v,w,C,i,c int32
o=0
x=m.G0
b=x-16
y= *_i32(a,uint32(l0)+12)
if y!=0{c=o
goto a
}
d= *_i32(a,uint32(l0)+4)
if d==0{c=o
goto a
}
j= *_i32(a,uint32(l0))
z= *_i32(a,uint32(j))
if z==l1{goto b
}
e=0
c: *_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+12)=e^ -1
p=1
k=e&p
if d<2{c=k
goto a
}
if d!=2{goto d
}
v=k
w=p
e:C= *_i32(a,uint32(j+w<<2))
if C!=0{goto f
}
i= -1
g: *_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+12)=i^ -1
c=i&v
a:return c
b:e= -1
goto c
d:q=1
r=d-q
f=j+8
l=0
s=k
h:A= *_i32(a,uint32(f-4))
if A!=0{goto i
}
g= -1
j: *_i32(a,uint32(b)+12)=g
t= -1
*_i32(a,uint32(b)+12)=g^t
B= *_i32(a,uint32(f))
if B!=0{goto k
}
h=t
l: *_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+12)=h^ -1
n=h&(s&g)
u=l+2
if r&-2!=u{f=f+8
l=u
s=n
goto h
}
if r&q==0{c=n
goto a
}
v=n
w=l+3
goto e
i:g=0
goto j
k:h=0
goto l
f:i=0
goto g
}
func Fn17386(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,k,f,b,I,J,K,g,h,i,l,n,c,L,o,p int32
var q,r,s,t,j,u,v,d,e,w,x,y,z,A,B,C int32
var D,E,F,N,G int32
H= *_i32(a,uint32(l1)+4)
if H==0{goto a
}
f= *_i32(a,uint32(l1))
b= *_i32(a,uint32(l1)+4)
if l0!=l1{goto b
}
c: *_i32(a,uint32(l0)+4)=b
g= *_i32(a,uint32(l0))
h=1
i=b-h
l=2
n=i<<(uint(l)%32)
c= *_i32(a,uint32(n+f))
*_i32(a,uint32(g+n))=int32(uint32(c)>>(uint(h)%32))
L= *_i32(a,uint32(l0)+4)
o=L-base.B2i32(c==h)
*_i32(a,uint32(l0)+4)=o
if l<=b{goto d
}
G=o
e:if G==0{goto f
}
g:return 1
a:k=0
*_i32(a,uint32(l0)+4)=k
*_i32(a,uint32(l0)+12)=k
return 1
b:I=Fn17313(m,l0,b)
a=m.M
J=m.ExcPending
if J!=0{goto h
}
if I==0{goto i
}
K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=K
goto c
h:return 0
i:return 0
d:if i&1!=0{goto j
}
t=c
j=i
k:if b!=2{goto l
}
m:N= *_i32(a,uint32(l0)+4)
G=N
goto e
j:p=2
q=b-p
r=q<<(uint(p)%32)
s= *_i32(a,uint32(r+f))
*_i32(a,uint32(g+r))=c<<31|int32(uint32(s)>>1)
t=s
j=q
goto k
l:u=2
v=j<<(uint(u)%32)-8
d=f+v
e=v+g
w=t
x=j+u
n:y=4
z=31
A= *_i32(a,uint32(d+y))
B=1
*_i32(a,uint32(e+y))=w<<(uint(z)%32)|int32(uint32(A)>>(uint(B)%32))
C= *_i32(a,uint32(d))
*_i32(a,uint32(e))=A<<(uint(z)%32)|int32(uint32(C)>>(uint(B)%32))
D=8
E=2
F=x-E
if E<F{d=d-D
e=e-D
w=C
x=F
goto n
}
goto m
f: *_i32(a,uint32(l0)+12)=0
goto g
}
func Fn17953(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,b,n,o,e,p,q,r,s,f,t,u,v,w,g,x int32
var d,h,y,z,A,B,C,i,j,D,E,F,G,H,I,k int32
var J,K,L,c int32
_,_=y,K
l=m.G0
b=l-16
m.G0=b
if l0==0{goto d
}
q= *_i32(a,uint32(l0))
if q!=512{goto e
}
u= *_i32(a,uint32(l0)+24)
if u==0{goto f
}
d= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(d)+8)
y=Fn17932(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+24)
B= *_i32(a,uint32(d)+28)
if l1!=0{goto g
}
i=0
h:j=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,A,l1,l2,i,l3,l4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<j{goto c
}
E=Fn17934(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9124327,240,8473169)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(d)+4)
if h!=0{goto i
}
k=9844351
j: *_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=I
Fn17930(m,6,232,8608033,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:K=Fn17935(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=j
b:m.G0=b+16
return c
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9124327,222,8473169)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,6,150,e,e)
a=m.M
p=m.ExcPending
if p==0{c= -2
goto b
}
a:return 0
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9124327,227,8473169)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn17930(m,6,151,f,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c= -1
goto b
f:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9124327,232,8473169)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=0
Fn17930(m,6,150,g,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c= -2
goto b
g:C= *_i32(a,uint32(l2))
i=C
goto h
i:k=h
goto j
}
func Fn17955(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,b,n,o,e,p,q,r,s,f,t,u,v,w,g,x int32
var d,h,y,z,A,B,C,i,j,D,E,F,G,H,I,k int32
var J,K,L,c int32
_,_=y,K
l=m.G0
b=l-16
m.G0=b
if l0==0{goto d
}
q= *_i32(a,uint32(l0))
if q!=1024{goto e
}
u= *_i32(a,uint32(l0)+24)
if u==0{goto f
}
d= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(d)+8)
y=Fn17932(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+24)
B= *_i32(a,uint32(d)+36)
if l1!=0{goto g
}
i=0
h:j=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,A,l1,l2,i,l3,l4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<j{goto c
}
E=Fn17934(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9124327,284,8473940)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(d)+4)
if h!=0{goto i
}
k=9844351
j: *_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=I
Fn17930(m,6,232,8608047,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:K=Fn17935(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=j
b:m.G0=b+16
return c
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9124327,265,8473940)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=0
Fn17930(m,6,150,e,e)
a=m.M
p=m.ExcPending
if p==0{c= -2
goto b
}
a:return 0
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9124327,270,8473940)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn17930(m,6,151,f,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c= -1
goto b
f:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9124327,275,8473940)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=0
Fn17930(m,6,150,g,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c= -2
goto b
g:C= *_i32(a,uint32(l2))
i=C
goto h
i:k=h
goto j
}
func Fn18348(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,i,j,k,c,d,l,n,o,p,q,r,s,t,u int32
var v,e,w,x,f,y,z,g int32
var A,B,C,D,E,F,G,H int64
b=Fn18827(m,84,9132372,105)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto e
}
g=0
f:return g
a:return 0
e: *_i32(a,uint32(b)+80)=1
i= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=i
A= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(b)+72)=A
j=int32(*_u8(a,uint32(b)+8))
k=j&254
*_u8(a,uint32(b)+8)=uint8(k)
c= *_i32(a,uint32(l0)+4)
if c!=0{goto g
}
c:if l1&2==0{goto d
}
n=int32(*_u8(a,uint32(l0)+8))
if n&1==0{goto d
}
o=int32(*_u8(a,uint32(l0)+65))
*_u8(a,uint32(b)+65)=uint8(o)
B= *_i64(a,uint32(l0)+57)
*_i64(a,uint32(b)+57)=B
C= *_i64(a,uint32(l0)+49)
*_i64(a,uint32(b)+49)=C
D= *_i64(a,uint32(l0)+41)
*_i64(a,uint32(b)+41)=D
E= *_i64(a,uint32(l0)+33)
*_i64(a,uint32(b)+33)=E
F= *_i64(a,uint32(l0)+25)
*_i64(a,uint32(b)+25)=F
G= *_i64(a,uint32(l0)+17)
*_i64(a,uint32(b)+17)=G
H= *_i64(a,uint32(l0)+9)
*_i64(a,uint32(b)+9)=H
p=int32(*_u8(a,uint32(b)+8))
q=p|1
*_u8(a,uint32(b)+8)=uint8(q)
d:if l1&1==0{goto b
}
r= *_i32(a,uint32(l0)+68)
if r==0{goto b
}
s=Fn18344(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto h
}
Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9132372,133,8688248)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=0
Fn17930(m,16,524304,e,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i:Fn18343(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
b:g=b
goto f
h:f= *_i32(a,uint32(b)+72)
if f==0{goto b
}
y= *_i32(a,uint32(b)+68)
z= *_i32(a,uint32(l0)+68)
base.MemoryCopy(m,y,z,f)
goto b
g:d=Fn18840(m,c,9132372,119)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d==0{goto i
}
goto c
goto c
}
func Fn18590(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,A,b,k,l,n,B,C,D,o,p,g,E,F,q,G int32
var d,r,s,t,e,u,v,H,I,c,J,w,K,h,i,L int32
var N,O,P,Q,R,x,S,T,y,U,V,W,X,f,z,Y int32
var Z int32
_,_,_=I,L,Q
if l0==0{goto d
}
j= *_i32(a,uint32(l0)+8)
if j==0{goto e
}
z= *_i32(a,uint32(j)+92)
if z==0{goto f
}
Y=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,3,0,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return Y
d:return 0
e:A=m.G0
b=A-96
m.G0=b
k= *_i32(a,uint32(l0)+48)
if k==0{goto g
}
l=0
base.MemoryFill(m,b,l,int32(80))
n= *_i32(a,uint32(l0)+8)
if n==l{goto h
}
o=0
*_i32(a,uint32(b)+92)=o
p= *_i32(a,uint32(n)+92)
if p==o{goto i
}
g=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,3,0,b+92)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if g<=0{c=g
goto b
}
F= *_i32(a,uint32(b)+92)
q=Fn19057(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=0
j:r=b+d
s=q+d
t=int32(*_u8(a,uint32(s)))
if t==0{goto k
}
*_u8(a,uint32(r))=uint8(t)
e=d+1
if 79!=e{d=e
goto j
}
u=b+e
v=q+e
l:H=0
*_u8(a,uint32(u))=uint8(H)
I=Fn37997(m,v)
a=m.M
c=g
b:if 0<c{goto m
}
n:f=c
c:m.G0=b+96
return f
g:f=0
goto c
h:B= *_i32(a,uint32(l0)+52)
C=Fn18428(m,k,B,b,80)
a=m.M
D=m.ExcPending
if D==0{c=C
goto b
}
a:return 0
i:c= -2
goto b
k:u=r
v=s
goto l
m:J= *_i32(a,uint32(l0)+48)
w= *_i32(a,uint32(J)+20)
if w==0{goto o
}
K= *_i32(a,uint32(w)+40)
h=K
p:i=0
*_i32(a,uint32(b)+92)=i
L=Fn17932(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn18003(m,h,b,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn17933(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
x=Fn18764(m,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17981(m,O)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
y=Fn18763(m,x,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if y==0{f=i
goto c
}
V=Fn18762(m,x,y,11588,b+92)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{f=i
goto c
}
X= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l1))=X
goto n
o:h=0
goto p
f:return-2
}
func Fn18726(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,d,x,o,p,q,r,i,j,f,s,k,t,u,y int32
var z,l,v,g,h,n,w,A,B,C,c int32
b=0
e= *_i32(a,uint32(l0)+8)
if e==b{c=b
goto a
}
d= *_i32(a,uint32(l0))
x=int32(*_u8(a,uint32(d)))
o=1
p=e-o
*_i32(a,uint32(l0)+8)=p
*_i32(a,uint32(l0))=d+o
if x!=2{c=b
goto a
}
if p==0{c=b
goto a
}
q=int32(*_i8(a,uint32(d)+1))
r=2
i=e-r
*_i32(a,uint32(l0)+8)=i
j=d+r
*_i32(a,uint32(l0))=j
f=q&255
if 0<=q{goto d
}
switch f-129{case 0:goto e
case 1:goto f
default:c=b
}
a:return c
b: *_i32(a,uint32(l0)+8)=n
if g==0{c=b
goto a
}
w=int32(*_i8(a,uint32(h)))
if w<0{c=b
goto a
}
if g==1{goto c
}
if w!=0{goto c
}
A=int32(*_i8(a,uint32(h)+1))
if 0<=A{c=b
goto a
}
c:B=Fn17317(m,h,g,l1)
a=m.M
C=m.ExcPending
if C!=0{goto g
}
c=base.B2i32(B!=0)
goto a
d:if uint32(i)<uint32(f){c=b
goto a
}
*_i32(a,uint32(l0))=f+j
g=f
h=j
n=i-f
goto b
f:if uint32(e)<4{c=b
goto a
}
u=e-4
y=int32(*_u8(a,uint32(d)+3))
z=int32(*_u8(a,uint32(d)+2))
l=y|z<<8
if uint32(u)<uint32(l){c=b
goto a
}
v=d+4
*_i32(a,uint32(l0))=v+l
g=l
h=v
n=u-l
goto b
e:if i==0{c=b
goto a
}
s=e-3
k=int32(*_u8(a,uint32(j)))
if uint32(s)<uint32(k){c=b
goto a
}
t=d+3
*_i32(a,uint32(l0))=t+k
g=k
h=t
n=s-k
goto b
g:return 0
}
func Fn18727(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,q,b,e,r,k,l,h,n,f,i,o,s,t,j,p int32
var g,u,v,w,x,y,z,d int32
c=0
q=m.G0
b=q-16
m.G0=b
if l3<=c{d=c
goto a
}
if l3==1{d=c
goto a
}
e= *_i32(a,uint32(l2))
r=int32(*_u8(a,uint32(e)))
if r!=48{d=c
goto a
}
k=2
l=l3-k
h=e+k
n=int32(*_i8(a,uint32(e)+1))
f=n&255
if 0<=n{goto d
}
switch f-129{case 0:goto e
case 1:goto f
default:d=c
}
a:m.G0=b+16
return d
b:u=Fn18726(m,b+4,l0)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
if u==0{d=c
goto a
}
w=Fn18726(m,b+4,l1)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
if w==0{d=c
goto a
}
y= *_i32(a,uint32(b)+12)
if y!=0{d=c
goto a
}
z= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=g
d=g-z
goto a
d:if uint32(l)<uint32(f){d=c
goto a
}
*_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b)+12)=f
g=f+h
goto b
f:if uint32(l3)<4{d=c
goto a
}
s=int32(*_u8(a,uint32(e)+3))
t=int32(*_u8(a,uint32(e)+2))
j=s|t<<8
if uint32(l3-4)<uint32(j){d=c
goto a
}
*_i32(a,uint32(b)+8)=e
p=e+4
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b)+12)=j
g=j+p
goto b
e:if l==0{d=c
goto a
}
i=int32(*_u8(a,uint32(h)))
if uint32(l3-3)<uint32(i){d=c
goto a
}
*_i32(a,uint32(b)+8)=e
o=e+3
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b)+12)=i
g=i+o
goto b
c:return 0
}
func Fn19044(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,p,q,r,s,t,u,b,v,w,x,y,z,c,A,i int32
var B,l,d,j,e,C,D,E,f,F,G,H,I,J,K,n int32
var L,N,O,k,g,o,P int32
h=0
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
s=Fn19032(m,28164064,11728)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{g=h
goto b
}
u= *(*int32)(unsafe.Add(a,_consts[150]))
if u==0{g=h
goto b
}
b=Fn18826(m,16,9123421,200)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{g=h
goto b
}
*_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+4)=l1&32768
*_i32(a,uint32(b))=l1& -32769
w= *(*int32)(unsafe.Add(a,_consts[151]))
x= *_i32(a,uint32(w))
if base.B2i32(x==1)==0{goto g
}
z= *(*int32)(unsafe.Add(a,_consts[152]))
c=Fn18714(m,z,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c!=0{goto h
}
n=0
L= *(*int32)(unsafe.Add(a,_consts[152]))
N= *_i32(a,uint32(L)+56)
if N==n{goto i
}
Fn18829(m,b,9123421,232)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k=n
d:g=k
b:o=g
j:P=m.G0
m.G0=P+32
return o
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:Fn18829(m,b,9123421,210)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
o=0
goto j
h:i= *(*int32)(unsafe.Add(a,_consts[153]))
if i==0{goto e
}
if i==0{goto k
}
B= *_i32(a,uint32(i))
l=B
l:d= *_i32(a,uint32(c))
if l<=d{goto e
}
j= *(*int32)(unsafe.Add(a,_consts[153]))
e=0
if j==e{f=e
goto c
}
if d<0{f=e
goto c
}
C= *_i32(a,uint32(j))
if C<=d{f=e
goto c
}
D= *_i32(a,uint32(j)+4)
E= *_i32(a,uint32(D+d<<2))
f=E
c:F= *_i32(a,uint32(c)+8)
G= *_i32(a,uint32(c))
H= *_i32(a,uint32(c)+12)
I= *_i32(a,uint32(f)+8)
m.T0[I].(func(*base.Module,int32,int32,int32))(m,F,G,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e:Fn18829(m,c,9123421,228)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
k=1
goto d
k:l= -1
goto l
i:k=1
goto d
}
func Fn19246(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,z,A,l,d,B,j,n,o,C,p,q,D,b,c,f int32
var k,r,s,t,u,v,w,e,g,h,E,x,y int32
var F,G,H int64
i=0
z= *_i32(a,uint32(l1))
A= *_i32(a,uint32(l0))
l=z+A
d=Fn18826(m,(l-base.B2i32(l!=i))*24+32,9131281,549)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if d!=0{goto c
}
d:return d
b:return 0
c:j=8
n=l1+j
o=l0+j
C=int32(*_u8(a,uint32(d)+4))
p=C& -2
*_u8(a,uint32(d)+4)=uint8(p)
q= *_i32(a,uint32(l1))
D= *_i32(a,uint32(l0))
b=0
c=i
f=d+j
k=i
r=p
e:if D<=c{goto f
}
if q<=b{goto g
}
s=24
t=o+c*s
u= *_i32(a,uint32(t))
v=n+b*s
w= *_i32(a,uint32(v))
if u<=w{goto h
}
e=v
g=b+1
h=c
a:F= *_i64(a,uint32(e)+16)
*_i64(a,uint32(f)+16)=F
G= *_i64(a,uint32(e)+8)
*_i64(a,uint32(f)+8)=G
H= *_i64(a,uint32(e))
*_i64(a,uint32(f))=H
E=int32(*_u8(a,uint32(e)+12))
x=1
y=E&x|r
*_u8(a,uint32(d)+4)=uint8(y)
b=g
c=h
f=f+24
k=k+x
r=y
goto e
i: *_i32(a,uint32(d))=k
goto d
f:if q<=b{goto i
}
e=n+b*24
g=b+1
h=c
goto a
g:e=o+c*24
g=b
h=c+1
goto a
h:e=t
g=b+base.B2i32(u==w)
h=c+1
goto a
}
func Fn19328(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,p,b,q,r,s,h,t,u,v,w,x,i,j,y,z int32
var k,A,B,g,C,l,D,c,E,F,G,n,e,f,H,o int32
d=0
p=m.G0
b=p-16
m.G0=b
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=d
q= *_i32(a,uint32(l1))
r=Fn19065(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==912{goto e
}
o=d
f:m.G0=b+16
return o
a:return 0
e:h=Fn19352(m,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+12)=0
u=Fn19353(m,h,b,b+4,b+8,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{f=d
goto b
}
w= *_i32(a,uint32(b)+8)
if w<0{goto g
}
x= *_i32(a,uint32(b)+12)
if x==1{goto h
}
i=604
j=139
i:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9128779,i,8780798)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=0
Fn17930(m,4,j,k,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=d
b:Fn19337(m,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=f
goto f
h:B= *_i32(a,uint32(b))
g=Fn18082(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if g<=0{f=d
goto b
}
l=2
D= *_i32(a,uint32(b))
c= *_i32(a,uint32(D))
if uint32(l)<uint32(c-672){goto d
}
E= *_i32(a,uint32(b)+4)
F= *_i32(a,uint32(E))
if c!=F{goto d
}
G= *_i32(a,uint32(b)+8)
if G==g{n=l
goto j
}
d:n=0
j:if c!=4{goto k
}
e=39
c: *_i32(a,uint32(l0)+12)=n
*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+4)=912
*_i32(a,uint32(l0))=c
f=1
goto b
g:i=596
j=150
goto i
l:e=g<<2
goto c
k:if c==64{e=c
goto c
}
if c!=114{goto l
}
e=68
goto c
}
func Fn19333(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,b,w,x,c,y,d,z,A,f,B,C,D,E,F,G int32
var g,H,I,h,i,J,K,j,k,L,l,n,N,o,p,O int32
var q,P,Q,R,S,T,U,V,W,r,X,Y,Z,s,t,aa int32
var ab,e int32
var u,ac,ad,ae,af,ag,ah,ai,aj int64
v=m.G0
b=v-32
m.G0=b
w= *_i32(a,uint32(l1)+64)
x= *_i32(a,uint32(l1)+4)
c=Fn19368(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=0
*_i32(a,uint32(b)+24)=d
u=0
*_i64(a,uint32(b)+16)=u
*_i64(a,uint32(b)+8)=u
*_i32(a,uint32(b)+4)=d
if c==d{goto e
}
C= *_i32(a,uint32(c)+88)
*_i32(a,uint32(c)+88)=C& -61441
D= *_i32(a,uint32(c)+88)
*_i32(a,uint32(c)+88)=D|l2
E= *_i32(a,uint32(l1)+4)
F=Fn19350(m,b+8,b+4,l0,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto b
}
if l2!=4096{goto f
}
i=b+8
if i==0{goto g
}
J= *_i32(a,uint32(b+24))
K= *(*int32)(unsafe.Add(a,_consts[154]))
ag= *_i64(a,uint32(i))
ah= *(*int64)(unsafe.Add(a,_consts[155]))
ai= *_i64(a,uint32(b+16))
aj= *(*int64)(unsafe.Add(a,_consts[156]))
j=base.B2i32(base.I64_extend_i32_u(J^K)|(ag^ah|(ai^aj))==0)
h:if j!=0{goto c
}
k=b+8
if k==0{goto i
}
L= *_i32(a,uint32(k))
l=L
j:n=b+8
if n==0{goto k
}
N= *_i32(a,uint32(n)+8)
o=N
l:p=b+8
if p==0{goto m
}
O= *_i32(a,uint32(p)+12)
q=O
n:P=Fn19057(m,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn18477(m,P)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn19057(m,o)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn18477(m,T)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
r=Fn19306(m,R,V,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(c)+68)=r
if r==0{goto b
}
c:Y=Fn19346(m,c,l0,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto b
}
if l2!=0{goto o
}
s=6
p:t=Fn18579(m,w,s,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if t!=0{e=t
goto d
}
b:Fn19369(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
e=0
d:m.G0=b+32
return e
a:return 0
e:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9128779,862,8773383)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
Fn17930(m,5,524292,f,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=0
goto d
f:if l2!=0{goto b
}
g=b+8
if g==0{goto q
}
H= *_i32(a,uint32(b+24))
I= *(*int32)(unsafe.Add(a,_consts[154]))
ac= *_i64(a,uint32(g))
ad= *(*int64)(unsafe.Add(a,_consts[155]))
ae= *_i64(a,uint32(b+16))
af= *(*int64)(unsafe.Add(a,_consts[156]))
h=base.B2i32(base.I64_extend_i32_u(H^I)|(ac^ad|(ae^af))==0)
r:if h!=0{goto c
}
goto b
q:h=1
goto r
g:j=1
goto h
i:l=64
goto j
k:o=64
goto l
m:q=20
goto n
o:if l2!=4096{goto b
}
s=912
goto p
}
func Fn19526(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,u,b,c,k,v,w,x,y,l,z,A,n,o,p,g int32
var h,i,j,q,r,B,C,D,E,F,G,s,H,I,f,t int32
var J,K,e int32
_=y
d=0
u=m.G0
b=u-32
m.G0=b
c= *_i32(a,uint32(l1))
if c<=d{goto c
}
k= *_i32(a,uint32(l1)+8)
v=Fn17217(m,l0,l2,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<=0{e=d
goto b
}
x=int32(*_u8(a,uint32(k)))
*_i32(a,uint32(b)+16)=x
y=base.B2i32(c==1)
if c==1{goto d
}
l=9362624
e: *_i32(a,uint32(b)+20)=l
z=Fn17237(m,l0,8605389,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<=0{e=d
goto b
}
if c==1{goto c
}
n=0
if n<c{goto f
}
o=n
g:p=1
g= -1
h=p
i=k+1
j=c-2
q=o-p
h:r=24
B=base.I32_div_u_s(h,r)
if g+B*r==0{goto i
}
j:G=int32(*_u8(a,uint32(i)))
if j!=0{goto k
}
s=9844351
l: *_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=G
H=Fn17237(m,l0,8605389,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H<=0{e=d
goto b
}
f=1
t=q-f
if t!=0{g=g-f
h=h+f
i=i+f
j=j-f
q=t
goto h
}
c:J=Fn17210(m,l0,9843598,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=base.B2i32(J==1)
b:m.G0=b+32
return e
a:return 0
d:l=9844351
goto e
f:o=c
goto g
i:C=Fn17210(m,l0,9843598,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C<=0{e=d
goto b
}
E=Fn17217(m,l0,l2,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E<=0{e=d
goto b
}
goto j
k:s=9362624
goto l
}
func Fn19553(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,v,b,w,q,j,c,h,x,y,z,g,A,d,B,C int32
var D,r,E,i,F,G,H,e,I,J,K,L,N,O,s,k int32
var P,Q,R,S,T,U,t,V,u,l,W,n,o,X,f int32
_,_=J,R
p=0
v=m.G0
b=v-96
m.G0=b
if l1==p{goto f
}
w= *_i32(a,uint32(l1))
q=w
g:if 0<q{goto h
}
if l2!=0{f=l2
goto b
}
l=Fn19435(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if l!=0{goto i
}
j:f=l
b:m.G0=b+96
return f
e:o=0
if l2!=0{f=o
goto b
}
if n==0{f=o
goto b
}
Fn19451(m,n,11122)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f=o
goto b
f:q= -1
goto g
h:j=l2
c=p
k:h=0
if l1==h{g=h
goto c
}
if c<0{g=h
goto c
}
x= *_i32(a,uint32(l1))
if x<=c{g=h
goto c
}
y= *_i32(a,uint32(l1)+4)
z= *_i32(a,uint32(y+c<<2))
g=z
c:A= *_i32(a,uint32(g)+4)
d=Fn19740(m,A,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if d==0{goto l
}
i=0
if d==i{e=i
goto d
}
if c<0{e=i
goto d
}
F= *_i32(a,uint32(d))
if F<=c{e=i
goto d
}
G= *_i32(a,uint32(d)+4)
H= *_i32(a,uint32(G+c<<2))
e=H
d:I= *_i32(a,uint32(g))
J=Fn17010(m,b+16,80,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn37997(m,b+16)
a=m.M
N= *_i32(a,uint32(e)+4)
O=Fn37997(m,N)
a=m.M
s=L+O+4
k=Fn18826(m,s,9125255,84)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if k==0{goto m
}
Q= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+4)=Q
*_i32(a,uint32(b))=b+16
R=Fn17239(m,k,s,8633577,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(e)+4)
Fn18829(m,T,9125255,88)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(e)+4)=k
t=c+1
if l1==0{goto n
}
V= *_i32(a,uint32(l1))
u=V
o:if t<u{j=d
c=t
goto k
}
f=d
goto b
a:return 0
l:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9125255,77,9208190)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
r=0
Fn17930(m,34,524301,r,r)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=j
goto e
m:n=d
goto e
n:u= -1
goto o
i: *_i32(a,uint32(l)+24)=11988
goto j
}
func Fn19572(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,q,r,s,j,e,f,t,u,v,g,c,k,h,w,l int32
var x,y,z,A,B,C,D,E,F,d,G,H,I,n,o,J int32
var p,i,K int32
b=Fn19790(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
if b==0{goto f
}
r= *_i32(a,uint32(l0))
if r!=0{goto b
}
if b==0{goto g
}
s= *_i32(a,uint32(b))
j=s
h:if j<=0{i=1
goto e
}
e=0
i:f=0
if b==f{g=f
goto d
}
if e<0{g=f
goto d
}
t= *_i32(a,uint32(b))
if t<=e{g=f
goto d
}
u= *_i32(a,uint32(b)+4)
v= *_i32(a,uint32(u+e<<2))
g=v
d:c= *_i32(a,uint32(g)+4)
k= *_i32(a,uint32(l0))
if k==0{goto j
}
l=k
k:x=Fn37990(m,9045651,c)
a=m.M
if x==0{d=24351424
goto a
}
y=Fn37990(m,8905716,c)
a=m.M
if y==0{d=24351436
goto a
}
z=Fn37990(m,8905756,c)
a=m.M
if z==0{d=24351448
goto a
}
A=Fn37990(m,9071916,c)
a=m.M
if A==0{d=24351460
goto a
}
B=Fn37990(m,9074341,c)
a=m.M
if B==0{d=24351472
goto a
}
C=Fn37990(m,8730572,c)
a=m.M
if C==0{d=24351484
goto a
}
D=Fn37990(m,9010362,c)
a=m.M
if D==0{d=24351496
goto a
}
E=Fn37990(m,8708477,c)
a=m.M
if E==0{d=24351508
goto a
}
F=Fn37990(m,8905769,c)
a=m.M
if F!=0{goto b
}
d=24351520
a:G= *_i32(a,uint32(d))
H=Fn17075(m,l,G)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
if H==0{goto b
}
n=1
o=e+n
if b==0{goto l
}
J= *_i32(a,uint32(b))
p=J
m:if o<p{e=o
goto i
}
i=n
e:Fn19451(m,b,11122)
a=m.M
K=m.ExcPending
if K==0{return i
}
c:return 0
f:return 0
b:i=0
goto e
g:j= -1
goto h
j:h=Fn17054(m,3)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
*_i32(a,uint32(l0))=h
if h==0{goto b
}
l=h
goto k
l:p= -1
goto m
}
func Fn20787(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,ag,k,r,s,ah,t,ai,aj,u,l,v,f,g,w int32
var n,x,y,z,A,B,C,D,E,F,G,H,I,o,J,K int32
var L,N,O,P,h,Q,R,S,T,U,V,W,X,d,ak,Y int32
var Z,aa,ab,i,e,p,q,ac,ad,j,ae,af int32
var al int64
b= *_i32(a,uint32(l0)+368)
c= *_i32(a,uint32(l0)+376)
ag= *_i32(a,uint32(l0)+396)
if ag!=3{goto b
}
if c==0{goto c
}
if uint32(l2)<uint32(c){goto d
}
d=c
e:if d!=0{goto f
}
g:ak= *_i32(a,uint32(l0)+376)
Y=l1+d
Z=l2-d
aa=ak-d
ab=1
h: *_i32(a,uint32(l0)+376)=aa
i=Y
e=Z
p=ab
i:if e==0{goto a
}
if uint32(e)<uint32(b){goto j
}
q=base.I32_rem_u_s(e,b)
ac=e-q
Fn20779(m,l0,i,ac,b,p)
a=m.M
if q==0{goto a
}
ad=i+ac
j=q
ae=1
k:af=l0+200
Fn20779(m,l0,af,b,b,ae)
a=m.M
if j!=0{goto l
}
m: *_i32(a,uint32(l0)+376)=b-j
a:return 1
b:k=l0+200
r=k+c
s=b-c
if s!=0{goto n
}
o:ah=int32(*_u8(a,uint32(l0)+380))
*_u8(a,uint32(r))=uint8(ah)
t=k+b-1
ai=int32(*_u8(a,uint32(t)))
aj=ai|128
*_u8(a,uint32(t))=uint8(aj)
if uint32(b)<=uint32(b){goto p
}
q:Y=l1
Z=l2
aa=0
ab=0
goto h
n:base.MemoryFill(m,r,int32(0),s)
goto o
p:u=int32(uint32(b)>>3)
l=k
v=b
r:if u!=0{goto s
}
W=l
t:Fn20777(m,l0)
a=m.M
X=v-b
if uint32(b)<=uint32(X){l=W
v=X
goto r
}
goto q
s:f=l
g=l0
w=u
u:al= *_i64(a,uint32(g))
n=4
x= *_i32(a,uint32(f+n))
y= -1431655766
z=3
A= -858993460
B=5
C= -252645136
D=x&y*z&A*B&C
E=17
F= *_i32(a,uint32(f))
G=16
H=1431655765
I=x&H
o=1
J=858993459
K=(int32(uint32(I)>>(uint(o)%32))|I)&J
L=2
N=252645135
O=(int32(uint32(K)>>(uint(L)%32))|K)&N
P=(int32(uint32(O)>>(uint(n)%32))|O)&16711935
h=8
Q=F&H
R=(int32(uint32(Q)>>(uint(o)%32))|Q)&J
S=(int32(uint32(R)>>(uint(L)%32))|R)&N
T=int32(uint32(S)>>(uint(n)%32))|S
*_i64(a,uint32(g))=al^(base.I64_extend_i32_u(D*E&-16777216|int32(uint32(F&y*z&A*B&C*E&-16711936*257)>>(uint(G)%32))|D*4352&16711680)<<32|base.I64_extend_i32_u((int32(uint32(P)>>(uint(h)%32))|P)<<(uint(G)%32)|(T&255|int32(uint32(T)>>(uint(h)%32))&65280)))
U=f+h
V=w-o
if V!=0{f=U
g=g+h
w=V
goto u
}
W=U
goto t
c:i=l1
e=l2
p=1
goto i
d:d=l2
goto e
f:base.MemoryCopy(m,l1,l0+b-c+200,d)
goto g
j:ad=i
j=e
ae=p
goto k
l:base.MemoryCopy(m,ad,af,j)
goto m
}
func Fn21490(m*base.Module,l0 int32)int32{a:=m.M
var f,b,s,t,c,g,j,u,d,h,k,v,l,e,w,x int32
var y,n,o,p,q,z,r,i,A,B,C,D,E,F,G,H int32
var I int32
var J,K,L,N int64
f=0
b=Fn18827(m,36,9129421,205)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b!=0{goto d
}
r=f
e:return r
b:Fn17726(m,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+8)
Fn17726(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+20)
Fn17981(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+24)
G= *_i32(a,uint32(b)+28)
Fn18831(m,F,G,9129421,192)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn18829(m,b,9129421,194)
a=m.M
I=m.ExcPending
if I==0{return 0
}
a:return 0
d:J= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=J
K= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=K
L= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=L
N= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=N
t= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+32)=t
c=0
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=c
g= *_i32(a,uint32(l0)+4)
if g!=0{goto f
}
d=f
g: *_i32(a,uint32(b)+4)=d
h= *_i32(a,uint32(l0)+8)
if h!=0{goto h
}
l=0
i: *_i32(a,uint32(b)+8)=l
e= *_i32(a,uint32(l0)+20)
if e!=0{goto j
}
n=0
k: *_i32(a,uint32(b)+20)=n
o= *_i32(a,uint32(l0)+24)
if o==0{goto c
}
p= *_i32(a,uint32(l0)+28)
if p==0{goto c
}
q=Fn18843(m,o,p,9129421,238)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+24)=q
if q==0{i=d
goto b
}
c:r=b
goto e
f:j= *_i32(a,uint32(g)+28)
*_i32(a,uint32(g)+28)=j+1
if base.B2i32(0<j)==0{i=f
goto b
}
u= *_i32(a,uint32(l0)+4)
d=u
goto g
h:k= *_i32(a,uint32(h)+28)
*_i32(a,uint32(h)+28)=k+1
if base.B2i32(0<k)==0{i=d
goto b
}
v= *_i32(a,uint32(l0)+8)
l=v
goto i
j:w= *_i32(a,uint32(e)+16)
if w==0{goto l
}
m:y= *_i32(a,uint32(l0)+20)
n=y
goto k
l:x= *_i32(a,uint32(e)+40)
*_i32(a,uint32(e)+40)=x+1
goto m
}
func Fn21507(m*base.Module,l0 int32)int32{a:=m.M
var k,l,n,c,o,p,d,q,r,s,b,t,f,u,v,w int32
var x,g,y,z,A,B,C,D,E,e,h,F,G,i,H int32
var I,j int64
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
c=Fn18827(m,12,9129513,149)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c!=0{goto d
}
e:i=0
f:H=m.G0
m.G0=H+32
return i
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:p= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c)+8)=p
I= *_i64(a,uint32(l0))
*_i64(a,uint32(c))=I
d= *_i32(a,uint32(l0)+4)
if d==0{goto b
}
q= *_i32(a,uint32(d)+4)
if q==0{goto b
}
r= *_i32(a,uint32(d))
s= *_i32(a,uint32(r)+24)
if s==0{goto b
}
b=Fn18826(m,8,9134067,63)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b==0{goto b
}
j= *_i64(a,uint32(d))
*_i64(a,uint32(b))=j
f=base.I32_wrap_i64(j)
u= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=u+1
v= *_i32(a,uint32(d)+4)
w= *_i32(a,uint32(d))
x= *_i32(a,uint32(w)+24)
g=m.T0[x].(func(*base.Module,int32)int32)(m,v)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+4)=g
if g!=0{e=b
goto g
}
z= *_i32(a,uint32(b))
A= *_i32(a,uint32(z)+28)
m.T0[A].(func(*base.Module,int32))(m,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+4)=0
C= *_i32(a,uint32(b))
Fn18407(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18829(m,b,9134067,53)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:e=0
g: *_i32(a,uint32(c)+4)=e
if e!=0{goto h
}
Fn18829(m,c,9129513,157)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto e
h:h= *_i32(a,uint32(c)+8)
F= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=F+1
i=c
goto f
}
func Fn22100(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,r,d,h,e,i,s,t,c,j,b,u,v,k,w,l int32
var n,x,o,y,z,p,q,A,B,C,D,E,F,f,G int32
g=0
r=m.G0
d=r-16
m.G0=d
h= *_i32(a,uint32(l0)+4)
e=d+8
i=1
s= *_i32(a,uint32(l0)+28)
if s!=0{goto e
}
t= *_i32(a,uint32(l0)+16)
c=t<<3
f:if c==0{b=i
goto b
}
if uint32(c)<256{b=i
goto b
}
if uint32(c)<65536{b=2
goto b
}
if uint32(c)<16777216{goto g
}
j=4
h:b=j
b:if 4<=uint32(b){goto i
}
l=b-1
*_u8(a,uint32(e+l))=uint8(c)
if l==0{goto c
}
n=b-2
x=int32(uint32(c)>>8)
*_u8(a,uint32(e+n))=uint8(x)
if n==0{goto c
}
o=b-3
y=int32(uint32(c)>>16)
*_u8(a,uint32(e+o))=uint8(y)
if o==0{goto c
}
z=int32(uint32(c)>>24)
*_u8(a,uint32(b+e-4))=uint8(z)
c: *_u8(a,uint32(b+e))=uint8(b)
p=1
*_i32(a,uint32(d+12))=b+p
q=p
j:if q==0{f=g
goto d
}
A= *_i32(a,uint32(d)+12)
B=Fn17992(m,h,d+8,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{f=g
goto d
}
D= *_i32(a,uint32(l0)+16)
E=Fn17995(m,h,l1,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f=base.B2i32(E!=0)
d:G= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l2))=G
m.G0=d+16
return f
e:c=0
goto f
g:j=3
goto h
i:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9132071,54,8973835)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=0
Fn17930(m,57,202,k,k)
a=m.M
w=m.ExcPending
if w==0{q=0
goto j
}
a:return 0
}
func Fn22140(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,n,o,p,c,q,r,s,d,t,u,v,e,w,x,y int32
var f,z,A,B,g,C,D,E,h,F,G,H,i,I,J,K int32
var j,L,N,O,k,P,Q,l,R,S int32
var T,U int64
b= *_i32(a,uint32(l1))
if b==0{goto c
}
n= *_i32(a,uint32(l0)+136)
o=Fn18897(m,b,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{return 0
}
c:c= *_i32(a,uint32(l1)+4)
if c==0{goto b
}
q= *_i32(a,uint32(l0)+64)
r=Fn18897(m,c,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto b
}
return 0
a:return 0
b:d= *_i32(a,uint32(l1)+12)
if d==0{goto d
}
t= *_i32(a,uint32(l0)+72)
u=Fn18902(m,d,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{return 0
}
d:e= *_i32(a,uint32(l1)+16)
if e==0{goto e
}
w= *_i32(a,uint32(l0)+76)
x=Fn18902(m,e,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{return 0
}
e:f= *_i32(a,uint32(l1)+20)
if f==0{goto f
}
z= *_i32(a,uint32(l0)+80)
A=Fn18902(m,f,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{return 0
}
f:g= *_i32(a,uint32(l1)+24)
if g==0{goto g
}
C= *_i32(a,uint32(l0)+84)
D=Fn18902(m,g,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{return 0
}
g:h= *_i32(a,uint32(l1)+28)
if h==0{goto h
}
F= *_i32(a,uint32(l0)+88)
G=Fn18902(m,h,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{return 0
}
h:i= *_i32(a,uint32(l1)+32)
if i==0{goto i
}
I= *_i32(a,uint32(l0)+92)
J=Fn18902(m,i,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{return 0
}
i:j= *_i32(a,uint32(l1)+44)
if j==0{goto j
}
L= *_i32(a,uint32(l0)+100)
N=Fn18902(m,j,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{return 0
}
j:k= *_i32(a,uint32(l1)+40)
if k==0{goto k
}
T= *_i64(a,uint32(l0)+104)
P=Fn18908(m,k,T)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{return 0
}
k:l= *_i32(a,uint32(l1)+48)
if l==0{goto l
}
U= *_i64(a,uint32(l0)+112)
R=Fn18908(m,l,U)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{return 0
}
l:return 1
}
func Fn22885(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,e,f,i,c,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,g,D,E,F,G,d int32
var H int64
_,_,_,_=n,q,B,F
h=m.G0
b=h-192
m.G0=b
if l2!=0{goto f
}
e=420
g:f=20480
c:i= *(*int32)(unsafe.Add(a,_consts[157]))
c=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c<0{goto h
}
if 2<uint32(c){goto i
}
if base.B2i32(l1&f!=f)==0{goto j
}
d:p= *(*int32)(unsafe.Add(a,_consts[158]))
q=m.T0[p].(func(*base.Module,int32)int32)(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=l0
Fn22847(m,28,9097449,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[157]))
u=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,8793292,67108864,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if 0<=u{goto c
}
d= -1
e:m.G0=b+192
return d
f:e=l2
goto g
i:if l2==0{goto b
}
w= *(*int32)(unsafe.Add(a,_consts[159]))
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,c,b+48)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto b
}
H= *_i64(a,uint32(b)+96)
if H!=0{goto b
}
z= *_i32(a,uint32(b)+72)
if z&511==l2{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[160]))
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,c,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b: *_i32(a,uint32(b)+16)=0
g= *(*int32)(unsafe.Add(a,_consts[161]))
D=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,c,1,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b))=D|1
F=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,c,2,b)
a=m.M
G=m.ExcPending
if G==0{d=c
goto e
}
a:return 0
h:k= *(*int32)(unsafe.Add(a,_consts[12]))
if k==27{goto c
}
d=c
goto e
j:l= *(*int32)(unsafe.Add(a,_consts[162]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto d
goto d
}
func Fn22906(m*base.Module,l0 int32){a:=m.M
var n,o,p,b,f,q,r,s,t,u,c,g,h,d,v,i int32
var e,j,w,x,y int32
var z,k,l,A int64
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
z= *_i64(a,uint32(l0)+32)
k=1
l=z-k
*_i64(a,uint32(l0)+32)=l
b= *_i32(a,uint32(l0)+12)
A= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=A-k
if l!=0{goto a
}
f=int32(*_u16(a,uint32(l0)+28))
if f&1!=0{goto f
}
c= *_i32(a,uint32(l0)+44)
g= *_i32(a,uint32(b)+8)
if l0==g{goto g
}
h=g
h:d= *_i32(a,uint32(l0)+40)
if d==0{goto i
}
*_i32(a,uint32(d)+44)=c
if c!=0{goto b
}
*_i32(a,uint32(l0)+40)=d
*_i32(a,uint32(l0)+44)=0
j=d
j: *_i32(a,uint32(j)+44)=l0
c: *_i32(a,uint32(b))=l0
if f&8!=0{goto a
}
if h!=0{goto a
}
*_i32(a,uint32(b)+8)=l0
a:y=m.G0
m.G0=y+32
return
e:base.Wasm_trap_unreachable()
for{}
f:q=int32(*_u8(a,uint32(b)+40))
if q==0{goto a
}
r= *_i32(a,uint32(b)+52)
s= *_i32(a,uint32(l0))
t= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[t].(func(*base.Module,int32,int32,int32))(m,r,s,0)
a=m.M
u=m.ExcPending
if u==0{goto a
}
return
g: *_i32(a,uint32(b)+8)=c
h=c
goto h
d: *_i32(a,uint32(b)+4)=l0
w=int32(*_u8(a,uint32(b)+40))
if w==0{goto c
}
x=1
*_u8(a,uint32(b)+41)=uint8(x)
goto c
b: *_i32(a,uint32(c)+40)=d
i=0
*_i32(a,uint32(l0)+44)=i
e= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+40)=e
if e==i{goto d
}
j=e
goto j
i: *_i32(a,uint32(b)+4)=c
if c!=0{goto b
}
*_i32(a,uint32(l0)+44)=0
v=2
*_u8(a,uint32(b)+41)=uint8(v)
goto d
}
func Fn22967(m*base.Module,l0 int32)int32{a:=m.M
var d,f,n,o,g,p,q,r,e,h,s,i,j,t,u,b int32
var k,c,v,w,x,l,y,z,A,B,C,D,E,F,G,H int32
var I,J,K int32
_,_=E,G
if l0==0{goto c
}
d= *_i32(a,uint32(l0)+28)
f= *_i32(a,uint32(d)+4)
n= *_i32(a,uint32(d))
*_i32(a,uint32(f)+4)=n
o= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0))
if g!=0{goto d
}
e:q= *_i32(a,uint32(l0)+44)
if q!=0{goto f
}
g:i= *_i32(a,uint32(l0)+8)
if i!=0{goto h
}
b=g
i:k= *_i32(a,uint32(l0)+32)
if k!=101{goto j
}
c=0
k:if b==0{goto b
}
*_i32(a,uint32(b)+64)=c
if c==0{goto l
}
m:Fn22921(m,b,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0))
l=x
n:Fn22925(m,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0))
if z==0{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[164]))
if A!=0{goto o
}
p:I= *(*int32)(unsafe.Add(a,_consts[165]))
m.T0[I].(func(*base.Module,int32))(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:Fn22925(m,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return c
c:return 0
d:p= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=p-1
goto e
f:r= *_i32(a,uint32(f))
e=r+96
q:h= *_i32(a,uint32(e))
if l0!=h{e=h+48
goto q
}
s= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(e))=s
goto g
h:j=0
Fn22968(m,i,j,j)
a=m.M
t=m.ExcPending
if t==0{u= *_i32(a,uint32(l0))
b=u
goto i
}
a:return 0
j:c=k
goto k
r: *_i32(a,uint32(b)+68)= -1
l=b
goto n
l:v= *_i32(a,uint32(b)+292)
if v==0{goto r
}
goto m
o:B= *(*int32)(unsafe.Add(a,_consts[166]))
C=m.T0[B].(func(*base.Module,int32)int32)(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=28166848
F= *(*int32)(unsafe.Add(a,_consts[167]))
*(*int32)(unsafe.Add(a,_consts[167]))=F-C
G=28166884
H= *(*int32)(unsafe.Add(a,_consts[168]))
*(*int32)(unsafe.Add(a,_consts[168]))=H-1
goto p
}
func Fn22968(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var u,d,b,v,h,e,i,w,j,k,x,y,z,A,B,l int32
var C,D,E,f,c,F,G,H,n,o,g,p,q,I,J,r int32
var s,t,K,L,N,O,P,Q,R int32
var S int64
_=x
u=m.G0
d=u-16
m.G0=d
b= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+4)=v
if l1==0{goto d
}
j=l1
k=l2
e:x=Fn22969(m,l0,j,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:z=int32(*_u8(a,uint32(l0)+8))
if z==2{goto f
}
g:Fn22963(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
m.G0=d+16
return
d:h= *_i32(a,uint32(b)+8)
if h==0{goto b
}
e=0
i=Fn22964(m,h,e,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if i==0{goto b
}
j=i
k=e
goto e
a:return
f:A= *_i32(a,uint32(b))
Fn22966(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l= *_i32(a,uint32(b))
C= *_i32(a,uint32(l)+220)
D=m.T0[C].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,1,d+12,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto c
}
f= *_i32(a,uint32(d)+12)
c= *_i32(a,uint32(f)+8)
F= *_i32(a,uint32(c)+4)
if F==1{goto h
}
*_i32(a,uint32(c)+72)=f
*_i32(a,uint32(c)+52)=b
H=100
*_u8(a,uint32(c)+9)=uint8(H)
*_i32(a,uint32(c)+4)=1
n= *_i32(a,uint32(f)+4)
*_i32(a,uint32(c)+56)=n
o=n
i:g= *_i32(a,uint32(o)+28)
p=8
q=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(p)%32))^base.I32_rotr(g,p)
if q!=0{goto j
}
I= *_i32(a,uint32(b))
J= *_i32(a,uint32(I)+28)
r=J
k: *_i32(a,uint32(b)+48)=r
s= *_i32(a,uint32(c)+72)
t= *_i32(a,uint32(s)+20)
Fn22906(m,s)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(t)+228)
S= *_i64(a,uint32(L)+16)
if S!=0{goto c
}
Fn22970(m,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c:O=1
*_u8(a,uint32(b)+20)=uint8(O)
P= *_i32(a,uint32(b)+64)
Fn22962(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+64)=0
goto g
h:G= *_i32(a,uint32(c)+56)
o=G
goto i
j:r=q
goto k
}
func Fn22991(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d int64
var b,k,l,n,o,p,q,r,s,e,t,u,v,w,g,f int32
var h,x,y,z,A,c,i,B,j,C,D,E,F,G int32
_,_,_=u,y,F
d=base.I64_extend_i32_s(l2)
b= *_i32(a,uint32(l0))
switch l3-1{case 0:goto e
default:case 15:goto f
}
r=Fn22917(m,b,l1,d,l3,l4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=r
b:switch e{case 0:goto g
default:case 18:goto h
}
Fn22993(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
f:n=Fn22992(m,b,l1,d,l4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u16(a,uint32(b)+16))
q=p|512
*_u16(a,uint32(b)+16)=uint16(q)
e=n
goto b
e:k=Fn22992(m,b,l1,d,l4)
a=m.M
l=m.ExcPending
if l==0{e=k
goto b
}
a:return
g:g=int32(*_u8(a,uint32(l0)+24))
f=int32(*_u16(a,uint32(b)+16))
if f&2==0{goto i
}
h=g&255
x=int32(*_u8(a,uint32(b)+18))
if h==x{c=f
goto c
}
y=Fn22994(m,b,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*_u16(a,uint32(b)+16))
c=A
c:if c&18==0{goto d
}
i= *_i32(a,uint32(b)+12)
if c&1024!=0{goto j
}
j=i
k:C= *_i32(a,uint32(b)+20)
D= *_i32(a,uint32(C)+120)
if j<=D{goto d
}
*_i32(a,uint32(l0)+20)=18
E= *_i32(a,uint32(l0))
F=Fn22917(m,E,8861223,-1,1,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d:return
h: *_i32(a,uint32(l0)+20)=18
t= *_i32(a,uint32(l0))
u=Fn22917(m,t,8861223,-1,1,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
i: *_u8(a,uint32(b)+18)=uint8(g)
c=f
goto c
j:B= *_i32(a,uint32(b))
j=B+i
goto k
}
func Fn23256(m*base.Module,l0 int32,l1 int64){a:=m.M
var i,b,l,n,o,p,e,q,f,r,s,j,t,u,g,k int32
var v,d,w,x,c,h,y,z int32
var A int64
i=int32(*_u16(a,uint32(l0)+24))
if i==0{goto e
}
u=i-1
*_u16(a,uint32(l0)+24)=uint16(u)
g= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=g+16
if g==0{goto a
}
c=g
f: *_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=l1
h= *_i32(a,uint32(l0)+12)
if h!=0{goto g
}
*_i32(a,uint32(l0)+8)=c
h: *_i32(a,uint32(l0)+12)=c
a:return
b:w=62
*_u16(a,uint32(l0)+24)=uint16(w)
x= *_i32(a,uint32(l0))
*_i32(a,uint32(d))=x
*_i32(a,uint32(l0))=d
*_i32(a,uint32(l0)+16)=d+24
c=d+8
goto f
c:v= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+320)=v+1
d=k
goto b
e:b= *_i32(a,uint32(l0)+4)
l=int32(*_u16(a,uint32(b)+308))
if uint32(l)<=1015{goto i
}
e= *_i32(a,uint32(b)+336)
if e!=0{goto j
}
f= *_i32(a,uint32(b)+332)
if f!=0{goto k
}
s= *_i32(a,uint32(b)+328)
*_i32(a,uint32(b)+328)=s+1
d:j=Fn23054(m,b,1016)
a=m.M
t=m.ExcPending
if t!=0{goto l
}
if j==0{goto a
}
d=j
goto b
i:n= *_i32(a,uint32(b)+304)
if n==0{goto m
}
p=int32(*_u8(a,uint32(b)+87))
if p==0{goto d
}
goto a
m:o= *_i32(a,uint32(b)+324)
*_i32(a,uint32(b)+324)=o+1
goto d
j:q= *_i32(a,uint32(e))
*_i32(a,uint32(b)+336)=q
k=e
goto c
k:r= *_i32(a,uint32(f))
*_i32(a,uint32(b)+332)=r
k=f
goto c
l:return
g:A= *_i64(a,uint32(h))
if l1<=A{goto n
}
o: *_i32(a,uint32(h)+8)=c
goto h
n:y=int32(*_u16(a,uint32(l0)+26))
z=y&65534
*_u16(a,uint32(l0)+26)=uint16(z)
goto o
}
func Fn23286(m*base.Module,l0 int32)int32{a:=m.M
var b,k,d,l,n,h,o,p,q,r,f,s,e,t,u,v int32
var w,x,y,z,g,A,c,B,i,j,C int32
_,_,_=n,q,y
b= *_i32(a,uint32(l0)+36)
k= *(*int32)(unsafe.Add(a,_consts[169]))
if k<b{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[170]))
if d==0{goto b
}
l= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[170]))=l
n=28167308
h= *(*int32)(unsafe.Add(a,_consts[171]))
*(*int32)(unsafe.Add(a,_consts[171]))=h-1
o= *(*int32)(unsafe.Add(a,_consts[172]))
*(*int32)(unsafe.Add(a,_consts[173]))=base.B2i32(h<=o)
p= *(*int32)(unsafe.Add(a,_consts[174]))
if uint32(p)<uint32(b){goto d
}
e:q=28166852
r= *(*int32)(unsafe.Add(a,_consts[175]))
f=r+1
*(*int32)(unsafe.Add(a,_consts[175]))=f
s= *(*int32)(unsafe.Add(a,_consts[176]))
if uint32(f)<=uint32(s){c=d
goto a
}
*(*int32)(unsafe.Add(a,_consts[176]))=f
c=d
a: *_i32(a,uint32(l0)+84)=c
*_i64(a,uint32(c))=0
B= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=B+4
return 0
f:i=0
*_i32(a,uint32(l0)+84)=i
j= *_i32(a,uint32(l0)+8)
C= *_i32(a,uint32(j)+24)
*_i32(a,uint32(l0)+8)=C
base.MemoryFill(m,j,i,int32(200))
return 7
b:e=Fn22859(m,base.I64_extend_i32_s(b))
a=m.M
t=m.ExcPending
if t!=0{goto c
}
if e==0{goto f
}
u= *(*int32)(unsafe.Add(a,_consts[166]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
x= *(*int32)(unsafe.Add(a,_consts[174]))
if uint32(x)<uint32(b){goto g
}
h:y=28166856
z= *(*int32)(unsafe.Add(a,_consts[177]))
g=z+v
*(*int32)(unsafe.Add(a,_consts[177]))=g
A= *(*int32)(unsafe.Add(a,_consts[178]))
if uint32(g)<=uint32(A){c=e
goto a
}
*(*int32)(unsafe.Add(a,_consts[178]))=g
c=e
goto a
d: *(*int32)(unsafe.Add(a,_consts[174]))=b
goto e
c:return 0
g: *(*int32)(unsafe.Add(a,_consts[174]))=b
goto h
}
func Fn23362(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,i,b,j,k,l,n,o,p,q,r,s int32
var t,c,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P int32
_,_,_,_,_,_,_=h,o,q,y,A,I,K
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+4)
h=Fn22907(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=0
b= *_i32(a,uint32(l0)+16)
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+16)=0
c= *_i32(a,uint32(l0)+20)
if c!=0{goto e
}
f: *_i32(a,uint32(l0)+20)=0
E= *(*int32)(unsafe.Add(a,_consts[164]))
if E!=0{goto g
}
h:N= *(*int32)(unsafe.Add(a,_consts[165]))
m.T0[N].(func(*base.Module,int32))(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=m.G0
m.G0=P+32
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:j= *(*int32)(unsafe.Add(a,_consts[164]))
if j!=0{goto i
}
j:s= *(*int32)(unsafe.Add(a,_consts[165]))
m.T0[s].(func(*base.Module,int32))(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto d
i:k= *(*int32)(unsafe.Add(a,_consts[166]))
l=m.T0[k].(func(*base.Module,int32)int32)(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=28166848
p= *(*int32)(unsafe.Add(a,_consts[167]))
*(*int32)(unsafe.Add(a,_consts[167]))=p-l
q=28166884
r= *(*int32)(unsafe.Add(a,_consts[168]))
*(*int32)(unsafe.Add(a,_consts[168]))=r-1
goto j
e:u= *(*int32)(unsafe.Add(a,_consts[164]))
if u!=0{goto k
}
l:C= *(*int32)(unsafe.Add(a,_consts[165]))
m.T0[C].(func(*base.Module,int32))(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto f
k:v= *(*int32)(unsafe.Add(a,_consts[166]))
w=m.T0[v].(func(*base.Module,int32)int32)(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=28166848
z= *(*int32)(unsafe.Add(a,_consts[167]))
*(*int32)(unsafe.Add(a,_consts[167]))=z-w
A=28166884
B= *(*int32)(unsafe.Add(a,_consts[168]))
*(*int32)(unsafe.Add(a,_consts[168]))=B-1
goto l
g:F= *(*int32)(unsafe.Add(a,_consts[166]))
G=m.T0[F].(func(*base.Module,int32)int32)(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=28166848
J= *(*int32)(unsafe.Add(a,_consts[167]))
*(*int32)(unsafe.Add(a,_consts[167]))=J-G
K=28166884
L= *(*int32)(unsafe.Add(a,_consts[168]))
*(*int32)(unsafe.Add(a,_consts[168]))=L-1
goto h
}
func Fn23368(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,B,h,n,C,b,i,c,d,o,p,q,D,E,e,f int32
var r,s,F,t,G,H,j,u,v,w,k,x,y,z,I,l int32
var A int32
g=0
B=m.G0
h=B-16
*_i64(a,uint32(h)+8)= -1
n= *_i32(a,uint32(l1))
if g<n{C= *_i32(a,uint32(l1)+4)
b=C
i=g
c=g
d=g
for{o= *_i32(a,uint32(b))
if o<8{e=c
f=d
}else{p=o-8
q=int32(1)<<(uint(p)%32)
D=int32(*_u8(a,uint32(b+5)))
if D==0{e=c
f=int32(int64(q)|int64(d))
}else{E=int32(*_u8(a,uint32(b+4)))
if E!=2{e=c
f=d
}else{*_i32(a,uint32(h+8+p<<2))=i
e=int32(int64(q)|int64(c))
f=d
}
}
}
r=i+1
if n!=r{b=b+12
i=r
c=e
d=f
continue
}
break
break
}
s=base.B2i32(f&(e^-1)==0)
}else{s=1
}
F= *_i32(a,uint32(l1)+8)
if F<=0{}else{t= *_i32(a,uint32(l1)+12)
G= *_i32(a,uint32(t))
if 0<=G{}else{H=int32(*_u8(a,uint32(t)+4))
if H!=0{}else{*_i32(a,uint32(l1)+32)=1
}
}
}
if s!=0{j=0
u= *_i32(a,uint32(h)+8)
if u<j{l=j
}else{*_i64(a,uint32(l1)+40)=4607182418800017408
v= *_i32(a,uint32(l1)+16)
w=v+u<<3
k=1
*_u8(a,uint32(w)+4)=uint8(k)
*_i32(a,uint32(w))=k
x= *_i32(a,uint32(h)+12)
if x<0{l=k
}else{y=3
z=v+x<<(uint(y)%32)
I=1
*_u8(a,uint32(z)+4)=uint8(I)
*_i32(a,uint32(z))=2
l=y
}
}
*_i32(a,uint32(l1)+20)=l
A=j
}else{A=19
}
return A
}
func Fn23422(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,e,b,v,d,c,j,k,w,f,x,l,g,h,i int32
var n,o,y,p,q,r,z,A,B int32
var s int64
t=l1
u= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l2)+4)
b=Fn22872(m,u,base.I64_extend_i32_u(e+53))
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+4)=8388608
*_u8(a,uint32(b))=uint8(t)
d=0
*_i32(a,uint32(b)+40)=d
s=0
*_i64(a,uint32(b)+12)=s
*_i64(a,uint32(b)+44)=s
*_i32(a,uint32(b)+20)=d
*_u16(a,uint32(b)+32)=uint16(d)
*_i32(a,uint32(b)+28)=d
*_u16(a,uint32(b)+1)=uint16(d)
c=b+52
*_i32(a,uint32(b)+8)=c
j= *_i32(a,uint32(l2))
if e!=0{goto c
}
d:k=0
*_u8(a,uint32(e+c))=uint8(k)
w= *_i32(a,uint32(l0)+244)
*_i32(a,uint32(b)+36)=j-w
f=int32(*_u8(a,uint32(b)+52))
x=int32(*_i8(a,uint32(f)+uint32(_consts[179])))
if x<k{goto e
}
f: *_i32(a,uint32(b)+24)=1
A=int32(*_u8(a,uint32(l0)+220))
if uint32(A)<2{goto b
}
Fn23440(m,l0,b,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:return b
a:return 0
c:base.MemoryCopy(m,c,j,e)
goto d
e:if f==34{goto g
}
l=75497472
h: *_i32(a,uint32(b)+4)=l
if f==91{goto i
}
g=f
j:h=c
i=1
k:n=int32(*_u8(a,uint32(i+c)))
if g==n{goto l
}
p=i
q=n
m: *_u8(a,uint32(h))=uint8(q)
r=1
h=h+r
i=p+r
goto k
g:l=75497600
goto h
i:g=93
goto j
n:z=0
*_u8(a,uint32(h))=uint8(z)
goto f
l:o=i+1
y=int32(*_u8(a,uint32(c+o)))
if y!=g{goto n
}
p=o
q=g
goto m
}
func Fn23617(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,b,p,e,f,q,g,r,j,k,s,t,u,v,c,h int32
var w,x,y,z,A,B,l,C,D,E,i,F,n,G,H,I int32
var d int32
_,_=u,G
o=m.G0
b=o-16
m.G0=b
p= *_i32(a,uint32(l1)+4)
e=p+l2*12
f=int32(*_u16(a,uint32(e)+8))
if f==0{goto a
}
*_i32(a,uint32(b)+12)=0
q=int32(*_u8(a,uint32(l1)+43))
if q!=0{goto a
}
g= *_i32(a,uint32(l1)+52)
if g==0{goto a
}
r= *_i32(a,uint32(g))
if r<f{goto a
}
j= *_i32(a,uint32(g+f<<4-8))
if j==0{goto a
}
k= *_i32(a,uint32(l0))
s=int32(*_u8(a,uint32(k)+84))
t=int32(*_u8(a,uint32(e)+5))
u=Fn23082(m,k,j,s,t,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
h= *_i32(a,uint32(l0))
w=int32(*_u8(a,uint32(h)+87))
if w!=0{goto d
}
A= *_i32(a,uint32(l0)+104)
B= *_i32(a,uint32(l0)+108)
l=A+B*20
*_i32(a,uint32(l-4))=c
C=245
*_u8(a,uint32(l-19))=uint8(C)
a:D=int32(*_u8(a,uint32(e)+5))
if D!=69{goto c
}
E=int32(*_u8(a,uint32(l1)+43))
if E==1{goto c
}
i= *_i32(a,uint32(l0)+108)
F= *_i32(a,uint32(l0)+112)
if F<=i{goto e
}
*_i32(a,uint32(l0)+108)=i+1
I= *_i32(a,uint32(l0)+104)
d=I+i*20
*_i32(a,uint32(d)+16)=0
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d)+4)=l3
*_i32(a,uint32(d))=89
c:m.G0=b+16
return
b:return
d:x= *_i32(a,uint32(h)+528)
if x==0{goto f
}
Fn23225(m,h,c)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto a
f:Fn22976(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto a
e:n=0
G=Fn23055(m,l0,89,l3,n,n)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto c
goto c
}
func Fn23625(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,i,b,j,e,u,v,w,f,k,x,l,y,z int32
var g,A,B,n,o,C,D,E,F,G,p,H,c,h,I,q int32
var J,K,L,d int32
_,_=u,J
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+16)
t= *_i32(a,uint32(s+l1<<4)+12)
i= *_i32(a,uint32(l0)+120)
if i!=0{goto d
}
b=l0
e:j= *_i32(a,uint32(b)+92)
e=int32(1)<<(uint(l1)%32)
if j&e!=0{goto b
}
*_i32(a,uint32(b)+92)=int32(int64(e)|int64(j))
if l1!=1{goto b
}
u=Fn22931(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:w= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=int32(int64(w)|int64(e))
f= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=f+3
k=0
Fn23626(m,l0,l1,f,k,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
l= *_i32(a,uint32(t)+16)
if l!=0{goto f
}
g:o= *_i32(a,uint32(l0)+8)
if o==0{goto h
}
c=o
i:h= *_i32(a,uint32(c)+108)
I= *_i32(a,uint32(c)+112)
if I<=h{goto j
}
*_i32(a,uint32(c)+108)=h+1
L= *_i32(a,uint32(c)+104)
d=L+h*20
*_i32(a,uint32(d)+16)=0
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d)+4)=l1
*_i32(a,uint32(d))=152
k:return
d:b=i
goto e
a:return
f:y= *_i32(a,uint32(l0)+48)
z= *_i32(a,uint32(l0)+44)
g=l
l:A= *_i32(a,uint32(g)+8)
Fn23627(m,l0,A,0,f,y+1,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
n= *_i32(a,uint32(g))
if n!=0{g=n
goto l
}
goto g
h:C= *_i32(a,uint32(l0)+120)
if C!=0{goto c
}
D= *_i32(a,uint32(l0))
E=int32(*_u8(a,uint32(D)+80))
if E&8!=0{goto c
}
F=int32(*_u16(a,uint32(l0)+27))
G=F|128
*_u16(a,uint32(l0)+27)=uint16(G)
c:p=Fn23043(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if p==0{goto k
}
c=p
goto i
j:q=0
J=Fn23055(m,c,152,l1,q,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
}
func Fn23955(m*base.Module,l0 int32){a:=m.M
var g,h,i,c,j,k,b,l,n,o,p,q,r,d,s,t int32
var e,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,f,K,L int32
_,_,_,_,_,_=o,q,s,y,E,G
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
c= *_i32(a,uint32(l0)+20)
j=int32(*_u16(a,uint32(l0)+12))
if j!=0{goto e
}
b= *_i32(a,uint32(l0))
if b==0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[180]))
if uint32(b)<uint32(l){goto b
}
n= *(*int32)(unsafe.Add(a,_consts[181]))
if uint32(n)<=uint32(b){goto b
}
o=28167304
p= *(*int32)(unsafe.Add(a,_consts[170]))
*_i32(a,uint32(b))=p
*(*int32)(unsafe.Add(a,_consts[170]))=b
q=28166852
r= *(*int32)(unsafe.Add(a,_consts[175]))
d=1
*(*int32)(unsafe.Add(a,_consts[175]))=r-d
s=28167308
t= *(*int32)(unsafe.Add(a,_consts[171]))
e=t+d
*(*int32)(unsafe.Add(a,_consts[171]))=e
u= *(*int32)(unsafe.Add(a,_consts[172]))
*(*int32)(unsafe.Add(a,_consts[173]))=base.B2i32(e<u)
a:f= *_i32(a,uint32(c)+4)
K= *_i32(a,uint32(f))
*_i32(a,uint32(f))=K-1
L=m.G0
m.G0=L+32
return
d:base.Wasm_trap_unreachable()
for{}
e:k= *_i32(a,uint32(c)+60)
*_i32(a,uint32(l0)+16)=k
*_i32(a,uint32(c)+60)=l0
goto a
b:v= *(*int32)(unsafe.Add(a,_consts[166]))
w=m.T0[v].(func(*base.Module,int32)int32)(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
y=28166856
z= *(*int32)(unsafe.Add(a,_consts[177]))
*(*int32)(unsafe.Add(a,_consts[177]))=z-w
A= *(*int32)(unsafe.Add(a,_consts[164]))
if A!=0{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[165]))
m.T0[I].(func(*base.Module,int32))(m,b)
a=m.M
J=m.ExcPending
if J==0{goto a
}
c:return
f:B= *(*int32)(unsafe.Add(a,_consts[166]))
C=m.T0[B].(func(*base.Module,int32)int32)(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
E=28166848
F= *(*int32)(unsafe.Add(a,_consts[167]))
*(*int32)(unsafe.Add(a,_consts[167]))=F-C
G=28166884
H= *(*int32)(unsafe.Add(a,_consts[168]))
*(*int32)(unsafe.Add(a,_consts[168]))=H-1
goto g
}
func Fn24093(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var u,R,S,d,v,T,U,e,w,V int64
var ax,x,W,ay,az,aA,b,X,aB,aC,aD,j,k,y,o,aE int32
var z,A,aF,aG,Y,Z,h,B,p,aa,aH,ab,ac,aI,aJ,aK int32
var ad,q,ae,af,C,D,ag,aL,E,ah,F,f,aM,aN,aO,aP int32
var aQ,aR,aS,aT,ai,G,aU,aj,ak,aV,c,al,aW,aX,aY,l int32
var n,H,r,aZ,I,J,a0,a1,am,an,i,K,s,ao,a2,ap int32
var aq,a3,a4,a5,ar,t,as,at,L,N,au,a6,O,av,P,g int32
var a7,a8,a9,ba,bb,bc,bd,be,aw,Q,bf int32
u= *_i64(a,uint32(l1))
if u<=l2{goto c
}
d:return
c:R=9223372032559808512
S=l2&R
if S==u&R{goto e
}
x=1
W= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=W+x
ay= *_i32(a,uint32(l0))
*_u8(a,uint32(W+ay))=uint8(x)
az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(l0)+4)
b=az+aA
d=l2>>32
if uint64(d)<=127{goto f
}
if uint64(d)<=16383{goto g
}
if uint64(d)<=72057594037927935{goto h
}
*_u8(a,uint32(b)+8)=uint8(d)
F=base.I32_wrap_i64(d)
f=128
aM=int32(uint32(F)>>8)|f
*_u8(a,uint32(b)+7)=uint8(aM)
aN=int32(uint32(F)>>15)|f
*_u8(a,uint32(b)+6)=uint8(aN)
aO=int32(uint32(F)>>22)|f
*_u8(a,uint32(b)+5)=uint8(aO)
aP=base.I32_wrap_i64(int64(uint64(d)>>29))|f
*_u8(a,uint32(b)+4)=uint8(aP)
aQ=base.I32_wrap_i64(int64(uint64(d)>>36))|f
*_u8(a,uint32(b)+3)=uint8(aQ)
aR=base.I32_wrap_i64(int64(uint64(d)>>43))|f
*_u8(a,uint32(b)+2)=uint8(aR)
aS=base.I32_wrap_i64(int64(uint64(d)>>50))|f
*_u8(a,uint32(b)+1)=uint8(aS)
aT=base.I32_wrap_i64(int64(uint64(d)>>57))|f
*_u8(a,uint32(b))=uint8(aT)
ai=9
i:G=ai
a:aU= *_i32(a,uint32(l0)+4)
aj=aU+G
*_i32(a,uint32(l0)+4)=aj
ak=aj
U=S
j:aV= *_i32(a,uint32(l0))
c=aV+ak
e=l2-U+2
if uint64(e)<=127{goto k
}
if uint64(e)<=16383{goto l
}
if uint64(e)<=72057594037927935{goto m
}
*_u8(a,uint32(c)+8)=uint8(e)
P=base.I32_wrap_i64(e)
g=128
a7=int32(uint32(P)>>8)|g
*_u8(a,uint32(c)+7)=uint8(a7)
a8=int32(uint32(P)>>15)|g
*_u8(a,uint32(c)+6)=uint8(a8)
a9=int32(uint32(P)>>22)|g
*_u8(a,uint32(c)+5)=uint8(a9)
ba=base.I32_wrap_i64(int64(uint64(e)>>29))|g
*_u8(a,uint32(c)+4)=uint8(ba)
bb=base.I32_wrap_i64(int64(uint64(e)>>36))|g
*_u8(a,uint32(c)+3)=uint8(bb)
bc=base.I32_wrap_i64(int64(uint64(e)>>43))|g
*_u8(a,uint32(c)+2)=uint8(bc)
bd=base.I32_wrap_i64(int64(uint64(e)>>50))|g
*_u8(a,uint32(c)+1)=uint8(bd)
be=base.I32_wrap_i64(int64(uint64(e)>>57))|g
*_u8(a,uint32(c))=uint8(be)
aw=9
n:Q=aw
b: *_i64(a,uint32(l1))=l2
bf= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bf+Q
goto d
e:ax= *_i32(a,uint32(l0)+4)
ak=ax
U=u
goto j
f: *_u8(a,uint32(b))=uint8(d)
G=x
goto a
g:X=base.I32_wrap_i64(d)
aB=X&127
*_u8(a,uint32(b)+1)=uint8(aB)
aC=int32(uint32(X)>>7)|128
*_u8(a,uint32(b))=uint8(aC)
G=2
goto a
h:aD=m.G0
j=aD-16
v=d
k=1
y=j+3
o=0
o:aE=base.I32_wrap_i64(v)|128
*_u8(a,uint32(o+(j+6)))=uint8(aE)
z=1
A=o+z
T=int64(uint64(v)>>7)
if T!=0{v=T
k=k+z
y=y+z
o=A
goto o
}
aF=int32(*_u8(a,uint32(j)+6))
aG=aF&127
*_u8(a,uint32(j)+6)=uint8(aG)
Y=k&3
Z=0
if 4<=uint32(k){goto p
}
ae=o
af=Z
q:C=b+af
D=j+6+ae
ag=Y
r:aL=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(C))=uint8(aL)
E=1
ah=ag-E
if ah!=0{C=C+E
D=D-E
ag=ah
goto r
}
s:ai=A
goto i
p:h=y
B=Z
t:p=b+B
aa=3
aH=int32(*_u8(a,uint32(h+aa)))
*_u8(a,uint32(p))=uint8(aH)
ab=1
ac=2
aI=int32(*_u8(a,uint32(h+ac)))
*_u8(a,uint32(p+ab))=uint8(aI)
aJ=int32(*_u8(a,uint32(h+ab)))
*_u8(a,uint32(p+ac))=uint8(aJ)
aK=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(p+aa))=uint8(aK)
ad=4
q=B+ad
if k&-4!=q{h=h-ad
B=q
goto t
}
if Y==0{goto s
}
ae=q^ -1+A
af=q
goto q
k: *_u8(a,uint32(c))=uint8(e)
Q=1
goto b
l:al=base.I32_wrap_i64(e)
aW=al&127
*_u8(a,uint32(c)+1)=uint8(aW)
aX=int32(uint32(al)>>7)|128
*_u8(a,uint32(c))=uint8(aX)
Q=2
goto b
m:aY=m.G0
l=aY-16
w=e
n=1
H=l+3
r=0
u:aZ=base.I32_wrap_i64(w)|128
*_u8(a,uint32(r+(l+6)))=uint8(aZ)
I=1
J=r+I
V=int64(uint64(w)>>7)
if V!=0{w=V
n=n+I
H=H+I
r=J
goto u
}
a0=int32(*_u8(a,uint32(l)+6))
a1=a0&127
*_u8(a,uint32(l)+6)=uint8(a1)
am=n&3
an=0
if 4<=uint32(n){goto v
}
as=r
at=an
w:L=c+at
N=l+6+as
au=am
x:a6=int32(*_u8(a,uint32(N)))
*_u8(a,uint32(L))=uint8(a6)
O=1
av=au-O
if av!=0{L=L+O
N=N-O
au=av
goto x
}
y:aw=J
goto n
v:i=H
K=an
z:s=c+K
ao=3
a2=int32(*_u8(a,uint32(i+ao)))
*_u8(a,uint32(s))=uint8(a2)
ap=1
aq=2
a3=int32(*_u8(a,uint32(i+aq)))
*_u8(a,uint32(s+ap))=uint8(a3)
a4=int32(*_u8(a,uint32(i+ap)))
*_u8(a,uint32(s+aq))=uint8(a4)
a5=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(s+ao))=uint8(a5)
ar=4
t=K+ar
if n&-4!=t{i=i-ar
K=t
goto z
}
if am==0{goto y
}
as=t^ -1+J
at=t
goto w
}
func Fn24287(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,D,E,c,q,r,d,s,t,F,e,G,H,u,f,j int32
var k,I,J,v,w,l,x,g,b,n,o,y,h,z,p,K int32
var A,B,i int32
C=m.G0
D=m.G4
if C-D<65536{goto e
}
E=m.G0
c=E-16
m.G0=c
q=0
*_i32(a,uint32(l3))=q
r= *_i32(a,uint32(l0))
if r==q{goto a
}
d=r
f:s= *_i32(a,uint32(d)+8)
t= *_i32(a,uint32(d)+12)
if uint32(t)<=uint32(s){goto g
}
u=d
f=s
j=t
h:if uint32(j)<=uint32(f){goto a
}
k=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,l2,u+f+16,j-f,c+12)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if k!=0{goto i
}
w= *_i32(a,uint32(l3))
l= *_i32(a,uint32(c)+12)
if l==0{goto j
}
*_i32(a,uint32(l3))=w+l
g=l
k:b= *_i32(a,uint32(l0))
if b==0{goto a
}
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(b)+8)
if n==o{p=0
goto d
}
y=n-o
if uint32(y)<uint32(g){goto l
}
h=g
m:z=h+o
*_i32(a,uint32(b)+8)=z
if z!=n{p=h
goto d
}
*_i64(a,uint32(b)+8)=0
p=h
d:Fn24284(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
A=g-p
if A!=0{g=A
goto k
}
B= *_i32(a,uint32(l0))
if B!=0{d=B
goto f
}
a:i=0
c:m.G0=c+16
return i
e:base.Wasm_trap_unreachable()
for{}
g:Fn24284(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
e= *_i32(a,uint32(l0))
if e==0{goto a
}
G= *_i32(a,uint32(e)+12)
H= *_i32(a,uint32(e)+8)
u=e
f=H
j=G
goto h
b:return 0
i:if k!=81{i=k
goto c
}
J= *_i32(a,uint32(l3))
if J!=0{goto n
}
v=81
o:i=v
goto c
n:v=0
goto o
j:if w!=0{goto p
}
x=81
q:i=x
goto c
p:x=0
goto q
l:h=y
goto m
}
func Fn24951(m*base.Module,l0 int32)int32{c:=m.M
var b,h,i,j,d,k,e,l,g,n,f,a int32
b=0
h=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+4)))
i=int32(*(*uint8)(unsafe.Add(c,uint32(h)+uint32(_consts[182]))))
if i!=115{a=b
goto a
}
j=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+2)))
d=int32(*(*uint8)(unsafe.Add(c,uint32(j)+uint32(_consts[182]))))
k=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1)))
e=int32(*(*uint8)(unsafe.Add(c,uint32(k)+uint32(_consts[182]))))
l=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
g=int32(*(*uint8)(unsafe.Add(c,uint32(l)+uint32(_consts[182]))))
n=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+3)))
f=int32(*(*uint8)(unsafe.Add(c,uint32(n)+uint32(_consts[182]))))
if f==112{goto b
}
switch g-109{case 0:goto c
default:a=b
case 3:goto d
case 6:goto e
}
a:return a
b:switch g-104{case 0:goto f
case 1:goto g
default:a=b
goto a
case 4:goto h
case 11:}
if e!=109{a=b
goto a
}
if d!=116{a=b
goto a
}
return 24604344
g:if e!=109{a=b
goto a
}
if d!=97{a=b
goto a
}
return 24603928
h:if e!=100{a=b
goto a
}
if d!=97{a=b
goto a
}
return 24603992
f:if e!=116{a=b
goto a
}
if d!=116{a=b
goto a
}
return 24603864
e:if e!=111{a=b
goto a
}
if d!=99{a=b
goto a
}
if f!=107{a=b
goto a
}
a=24604376
goto a
c:if e!=113{a=b
goto a
}
if d!=116{a=b
goto a
}
if f!=116{a=b
goto a
}
return 24604056
d:if e!=111{a=b
goto a
}
if d!=112{a=b
goto a
}
if f!=51{a=b
goto a
}
return 24604120
}
func Fn25779(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,i,j,k,l,n,o,p,q,r,s,t,u int32
var v,w,x,y,z,A,B,C,D,E,F,G,b,c,H,d int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W int32
e= *_i32(a,uint32(l0)+36)
f= *_i32(a,uint32(l0)+600)
g= *_i32(a,uint32(l0)+32)
m.T0[g].(func(*base.Module,int32,int32))(m,e,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+600)=0
i= *_i32(a,uint32(l0)+36)
j= *_i32(a,uint32(l0)+596)
k= *_i32(a,uint32(l0)+32)
m.T0[k].(func(*base.Module,int32,int32))(m,i,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+596)=0
n= *_i32(a,uint32(l0)+36)
o= *_i32(a,uint32(l0)+252)
p= *_i32(a,uint32(l0)+32)
m.T0[p].(func(*base.Module,int32,int32))(m,n,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+252)=0
r= *_i32(a,uint32(l0)+36)
s= *_i32(a,uint32(l0)+124)
t= *_i32(a,uint32(l0)+32)
m.T0[t].(func(*base.Module,int32,int32))(m,r,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+124)=0
v= *_i32(a,uint32(l0)+36)
w= *_i32(a,uint32(l0)+140)
x= *_i32(a,uint32(l0)+32)
m.T0[x].(func(*base.Module,int32,int32))(m,v,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+140)=0
z= *_i32(a,uint32(l0)+36)
A= *_i32(a,uint32(l0)+156)
B= *_i32(a,uint32(l0)+32)
m.T0[B].(func(*base.Module,int32,int32))(m,z,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+156)=0
D= *_i32(a,uint32(l0)+36)
E= *_i32(a,uint32(l0)+608)
F= *_i32(a,uint32(l0)+32)
m.T0[F].(func(*base.Module,int32,int32))(m,D,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0)+608)=0
b= *_i32(a,uint32(l0)+604)
if b!=0{goto c
}
b: *_i32(a,uint32(l0)+604)=0
P= *_i32(a,uint32(l0)+36)
Q= *_i32(a,uint32(l0)+100)
R= *_i32(a,uint32(l0)+32)
m.T0[R].(func(*base.Module,int32,int32))(m,P,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l0)+100)=0
T= *_i32(a,uint32(l0)+36)
U= *_i32(a,uint32(l0)+172)
V= *_i32(a,uint32(l0)+32)
m.T0[V].(func(*base.Module,int32,int32))(m,T,U)
a=m.M
W=m.ExcPending
if W==0{*_i32(a,uint32(l0)+172)=0
return
}
a:return
c:c= *_i32(a,uint32(b)+736)
H= *_i32(a,uint32(b)+712)
d= *_i32(a,uint32(b)+732)
m.T0[d].(func(*base.Module,int32,int32))(m,c,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+720)
m.T0[d].(func(*base.Module,int32,int32))(m,c,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+724)
m.T0[d].(func(*base.Module,int32,int32))(m,c,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
m.T0[d].(func(*base.Module,int32,int32))(m,c,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
goto b
}
func Fn26018(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,l,f,s,d,g,b,y,t,n,c,z,e,o,p,A int32
var h,i,B,q,C,D,u,v,E,r,w,F,G,H,I,J int32
var K,L,N,O,P,x,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,j int32
k=l3
l=l4
f= *_i32(a,uint32(l0)+4)
if l5!=0{goto c
}
d:s=26
if k== -1{goto e
}
d=12
f:if uint32(f^-1)<uint32(d){j=s
goto a
}
g=d+f
b= *_i32(a,uint32(l0))
y= *_i32(a,uint32(b)+4)
if uint32(y)<uint32(g){goto g
}
u=f
v=b
h:if d!=0{goto i
}
j:r=l2+d
w=8
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F))
H= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(G+H))=int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(r,w)
I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I))
K= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(l1))
*_i32(a,uint32(J+K)+4)=L
if k!= -1{goto k
}
l:ab= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ab+d
j=0
a:return j
c: *_i32(a,uint32(l5))=f
goto d
e:d=8
goto f
g:t=g&1048575
if t!=0{goto m
}
n=0
n:if uint32(n^-1)<uint32(g){j=s
goto a
}
c=n+g
z= *_i32(a,uint32(b)+4)
if c!=z{goto o
}
p:q=0
q:if q!=0{j=q
goto a
}
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(l0)+4)
u=D
v=C
goto h
m:n=1048576-t
goto n
o:if c==0{goto r
}
e=Fn25953(m,c)
a=m.M
if e==0{goto s
}
o= *_i32(a,uint32(b)+4)
if o==0{h=c
i=e
goto b
}
if uint32(o)<uint32(c){goto t
}
p=c
u:if p==0{h=c
i=e
goto b
}
A= *_i32(a,uint32(b))
base.MemoryCopy(m,e,A,p)
h=c
i=e
b:B= *_i32(a,uint32(b))
Fn38023(m,B)
a=m.M
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=i
goto p
r:h=0
i=0
goto b
s:q=26
goto q
t:p=o
goto u
i:E= *_i32(a,uint32(v))
base.MemoryFill(m,E+u,int32(0),d)
goto j
k:N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(N))
P= *_i32(a,uint32(l0)+4)
x=8
*_u8(a,uint32(O+P+x))=uint8(k)
Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q))
S= *_i32(a,uint32(l0)+4)
T=int32(uint32(l)>>16)
*_u8(a,uint32(R+S+9))=uint8(T)
U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(U))
W= *_i32(a,uint32(l0)+4)
X=int32(uint32(l)>>(uint(x)%32))
*_u8(a,uint32(V+W+10))=uint8(X)
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y))
aa= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(Z+aa+11))=uint8(l)
goto l
}
func Fn26055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var L,n,f,o,c,p,N,q,r,O,g,h,s,t,u,v int32
var w,i,d,x,y,e,b,z,A,P,B,Q,R,S,j,k int32
var C,D,l,E,F,T,G,H,I,U,V,J,K int32
L=m.G0
n=16
f=L-n
o=1
c=l3>>(uint(n)%32)
if c<=o{goto a
}
p=c
b:N=base.I32_div_s(int32(65536),p*l1)
*_i32(a,uint32(f)+8)=N
q=0
if q<c{goto c
}
r=q
d:O=base.I32_div_s(int32(65536),(r+1)*l1)
*_i32(a,uint32(f)+12)=O
if 0<l0{goto e
}
f:return
a:p=o
goto b
c:r=c
goto d
e:g=l2
h=l5
s=0
g:t=16
u=g>>(uint(t)%32)
v=1
w=g+l3
i=w>>(uint(t)%32)-u
if i<=v{goto h
}
d=i
i:x=d&3
y=u<<1
e=0
if 4<=i{goto j
}
C=e
D=e
k:l=l4+(D<<1+y)
E=C
F=x
l:T=int32(*_u16(a,uint32(l)))
G=E+T
H=F-1
if H!=0{l=l+2
E=G
F=H
goto l
}
I=G
m:U= *_i32(a,uint32(f+8+(d-c)<<2))
V=int32(uint32(U*I)>>16)
*_u8(a,uint32(h))=uint8(V)
J=1
K=s+J
if K!=l0{g=w
h=h+J
s=K
goto g
}
goto f
h:d=v
goto i
j:b=l4+y
z=e
A=e
n:P=int32(*_u16(a,uint32(b+6)))
B=4
Q=int32(*_u16(a,uint32(b+B)))
R=int32(*_u16(a,uint32(b+2)))
S=int32(*_u16(a,uint32(b)))
j=P+(Q+(R+(z+S)))
k=A+B
if d&2147483644!=k{b=b+8
z=j
A=k
goto n
}
if x==0{I=j
goto m
}
C=j
D=k
goto k
}
func Fn26058(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var L,n,f,o,c,p,N,q,r,O,g,h,s,t,u,v int32
var w,i,d,x,y,e,b,z,A,P,Q,B,R,S,j,k int32
var C,D,l,E,F,T,G,H,I,J,U,V,K int32
L=m.G0
n=16
f=L-n
o=1
c=l3>>(uint(n)%32)
if c<=o{goto a
}
p=c
b:N=base.I32_div_s(int32(65536),p*l1)
*_i32(a,uint32(f)+8)=N
q=0
if q<c{goto c
}
r=q
d:O=base.I32_div_s(int32(65536),(r+1)*l1)
*_i32(a,uint32(f)+12)=O
if 0<l0{goto e
}
f:return
a:p=o
goto b
c:r=c
goto d
e:g=l2
h=l5
s=0
g:t=16
u=g>>(uint(t)%32)
v=1
w=g+l3
i=w>>(uint(t)%32)-u
if i<=v{goto h
}
d=i
i:x=d&3
y=u<<2
e=0
if 4<=i{goto j
}
C=e
D=e
k:l=l4+(D<<2+y)
E=C
F=x
l:T= *_i32(a,uint32(l))
G=T+E
H=F-1
if H!=0{l=l+4
E=G
F=H
goto l
}
I=G
m:J=2
U= *_i32(a,uint32(f+8+(d-c)<<(uint(J)%32)))
V=int32(uint32(U*I)>>16)
*_u16(a,uint32(h))=uint16(V)
K=s+1
if K!=l0{g=w
h=h+J
s=K
goto g
}
goto f
h:d=v
goto i
j:b=l4+y
z=e
A=e
n:P= *_i32(a,uint32(b+12))
Q= *_i32(a,uint32(b+8))
B=4
R= *_i32(a,uint32(b+B))
S= *_i32(a,uint32(b))
j=P+(Q+(R+(S+z)))
k=A+B
if d&2147483644!=k{b=b+16
z=j
A=k
goto n
}
if x==0{I=j
goto m
}
C=j
D=k
goto k
}
func Fn26197(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var d,v,w,x,e,y,z,j,f,g,k,l,b,n,o,A int32
var B,h,c,p,q,C,r,D,s,t,u,i,E,F,G int32
d= *_i32(a,uint32(l0)+uint32(_consts[183]))
v=int32(*_u8(a,uint32(d)+28))
if l4!=v{goto a
}
w=int32(*_u8(a,uint32(l4)+uint32(_consts[184])))
x=int32(*_u8(a,uint32(l4)+uint32(_consts[185])))
e=l0+l1*44
if l1<=0{goto b
}
y= *_i32(a,uint32(d)+96)
z= *_i32(a,uint32(d)+100)
if z!=0{goto c
}
j=2
d:f=base.B2i32(y!=0)
g=j
e:k= *_i32(a,uint32(e)+uint32(_consts[186]))
l= *_i32(a,uint32(e)+uint32(_consts[187]))
b= *_i32(a,uint32(e)+uint32(_consts[188]))
n= *_i32(a,uint32(l0)+48)
o= *_i32(a,uint32(l0)+64)
A=base.B2i32(n==o)
if A==0{goto f
}
h=int32(base.Ui32(int32(4))>>(uint(f)%32))
g:if n==o{goto h
}
c=b<<3
i:p=1
q=c-p
C=base.I32_div_s(l3*h+q,c)
*_i32(a,uint32(l5))=C
r=b-p
D=base.I32_div_s(int32(int64(l2<<(uint(g)%32))+int64(r)),b)
*_i32(a,uint32(l7))=D
s=base.I32_div_s(h*(l3+w)+q,c)
if s<l{goto j
}
t=l
k: *_i32(a,uint32(l6))=t
u=base.I32_div_s(int32(int64((l2+x)<<(uint(g)%32))+int64(r)),b)
if u<k{goto l
}
i=k
m: *_i32(a,uint32(l8))=i
E= *_i32(a,uint32(l5))
F= *_i32(a,uint32(l6))
if!(F<=E){G= *_i32(a,uint32(l7))
return base.B2i32(G<i)
}
a:return 0
b:f=0
g=2
goto e
c:j=1
goto d
f:B=int32(*_u8(a,uint32(l0)+72))
h=B<<(uint(2-f)%32)
goto g
h:c=b
goto i
j:t=s
goto k
l:i=u
goto m
}
func Fn27209(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,f,g,z,h,p,q,b,r,s,c,t,i,j,A,u int32
var v,w,B,d,C,e,x,y,D,E,F,k,G,H,I int32
var l,n int64
o=0
if l1==o{goto a
}
f=o
g=l2
b:z= *_i32(a,uint32(l0))
if z<=f{goto c
}
I= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(g))=I
f=f+1
g=g+4
goto b
a:return
c:h=l1-1
p=0
if p<h{goto d
}
q=p
e:b=0
f:if b==q{goto g
}
u=3
v=b+1
w=l0+v<<(uint(u)%32)
B= *_i32(a,uint32(w))
d=l0+b<<(uint(u)%32)
C= *_i32(a,uint32(d))
e=B-C
x=0
if x<e{goto h
}
y=x
i:D= *_i32(a,uint32(w)+4)
E= *_i32(a,uint32(d)+4)
F=base.I32_div_s(e>>1+65536,e)
k=l2
l=base.I64_extend_i32_u(y)
n=32768
j:if l==0{b=v
goto f
}
G= *_i32(a,uint32(d))
H= *_i32(a,uint32(d)+4)
*_i32(a,uint32(k+G<<2))=H+base.I32_wrap_i64(int64(uint64(n)>>16))
k=k+4
l=l-1
n=n+base.I64_extend_i32_s((D-E)*F)
goto j
d:q=h
goto e
g:r=256
s=l0+h<<3
c= *_i32(a,uint32(s))
if c<=r{goto k
}
t=c
l:i=t-c
j=l2+c<<2
m:if i==0{goto a
}
A= *_i32(a,uint32(s)+4)
*_i32(a,uint32(j))=A
i=i-1
j=j+4
goto m
k:t=r
goto l
h:y=e
goto i
}
func Fn27428(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,d,k,l,e,b,w,x,y,z,f,A,B,C,D,E int32
var F,G,n,o,g,H,I,N,J,O,K,L,P,c,h,p int32
var i,q,r,s,t,j,u,Q int32
v=0
d=v
k=v
l=l2
for{if d==16{break
}
K=8
L=1
P=m.G0
c=P-256
m.G0=c
h=0
p=c+128
for{if h==16{break
}
Fn27426(m,l0+d&K*l1<<(uint(L)%32)+k&K<<(uint(L)%32)+h,l1,p)
a=m.M
h=h+2
p=p+16
continue
break
}
i=0
q=c
for{if i==16{break
}
Fn27426(m,c+128+i,8,q)
a=m.M
i=i+2
q=q+16
continue
break
}
r=c
s=0
t=l
for{if s==8{break
}
j=0
u=r
for{if j==32{break
}
Q=int32(*_i16(a,uint32(u)))
*_i32(a,uint32(t+j))=Q
j=j+4
u=u+16
continue
break
}
r=r+2
s=s+1
t=t+32
continue
break
}
m.G0=c+256
d=d+4
k=k+8
l=l+256
continue
break
}
e=0
for{b=l2+e
if base.B2i32(e==256)==0{w=b+768
x= *_i32(a,uint32(w))
y=b+512
z= *_i32(a,uint32(y))
f=1
A=(x+z)>>(uint(f)%32)
B=b+256
C= *_i32(a,uint32(B))
D= *_i32(a,uint32(b))
E=(C+D)>>(uint(f)%32)
*_i32(a,uint32(b))=A+E
F=(D-C)>>(uint(f)%32)
G=(z-x)>>(uint(f)%32)
*_i32(a,uint32(w))=F-G
*_i32(a,uint32(y))=E-A
*_i32(a,uint32(B))=F+G
e=e+4
continue
}
break
break
}
n=b
o=0
for{if o==16{break
}
g= -16
for{if g!=0{H=n+g
I=H-208
N= *_i32(a,uint32(I))
J=H-224
O= *_i32(a,uint32(J))
*_i32(a,uint32(I))=O
*_i32(a,uint32(J))=N
g=g+4
continue
}
break
break
}
n=n- -64
o=o+1
continue
break
}
return
}
func Fn27444(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var B,C,D,E,i,b,k,c,d,F,G,H,I,t,J,e int32
var K,L,l,u,v,w int32
var n,j,o,p,f,g,h,x,y,z,A,q,r,s float64
var N,O,P int64
B=int32(*_u8(a,uint32(l1)+uint32(_consts[189])))
C=int32(*_u8(a,uint32(l1)+uint32(_consts[190])))
D= *_i32(a,uint32(l0)+uint32(_consts[191]))
E=int32(*_u8(a,uint32(l0)+uint32(_consts[192])))
i=int32(*_u8(a,uint32(E)+uint32(_consts[189])))
n=float64(1)
b=l2
j=n
o=n
k=0
p=n
for{if b<l2+C{c=l3
f=j
g=o
d=k
h=p
for{if l3+B<=c{break
}
F= *_i32(a,uint32(l0)+uint32(_consts[193]))
if F<=b{q=f
r=g
l=d
s=h
}else{G= *_i32(a,uint32(l0)+uint32(_consts[194]))
if G<=c{q=f
r=g
l=d
s=h
}else{H= *_i32(a,uint32(l0)+uint32(_consts[195]))
I=base.I32_div_s(b,i)
t=56
J=base.I32_div_s(c,i)
e=H+I*D*t+J*t
K=int32(*_i16(a,uint32(e)+26))
x=base.F64_convert_i32_s(K)
N= *_i64(a,uint32(e)+8)
y=base.F64_sqrt(base.F64_convert_i64_s(N))
O= *_i64(a,uint32(e)+16)
L=int32(*_i16(a,uint32(e)+24))
z=base.F64_convert_i32_s(L)
P= *_i64(a,uint32(e)+32)
A=base.F64_convert_i64_s(P)
q=base.F64_add(base.F64_mul(base.F64_mul(base.F64_sqrt(A),base.F64_sqrt(z)),float64(0.1)),f)
r=base.F64_add(base.F64_mul(base.F64_mul(y,A),x),g)
l=d+1
s=base.F64_add(h,base.F64_abs(base.F64_sub(base.F64_mul(x,y),base.F64_mul(base.F64_sqrt(base.F64_convert_i64_s(O)),z))))
}
}
c=c+i
f=q
g=r
d=l
h=s
continue
break
}
b=b+i
j=f
o=g
k=d
p=h
continue
}
break
break
}
u=1
v=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_div(base.F64_add(o,j),base.F64_add(p,j)),base.F64_convert_i32_s(k)))
if v<=u{w=u
}else{w=v
}
return w
}
func Fn27540(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,J,b,K,h,v,w,c,i,d,x,L,N,j,y,O int32
var k,z,l,n,o,p,A,B,C,e,q,r,D,E,s,F int32
var G,t,H,u,I int32
var f int64
g=0
J=m.G0
b=J-32
m.G0=b
if l1<=g{}else{K= *_i32(a,uint32(l0))
h=l2
for{if 0<h{v=1
w=h-v
Fn27487(m,l4,int32(uint32(K)>>(uint(w)%32))&v)
a=m.M
h=w
continue
}
break
break
}
if l1==1{}else{f=0
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
c=g
i=l1-1
d=g
for{if i!=0{x=l0+c
L= *_i32(a,uint32(x+4))
N= *_i32(a,uint32(x))
j=L-N
*_i32(a,uint32(c+b))=j
if d<j{y=j
}else{y=d
}
c=c+4
i=i-1
d=y
continue
}
break
break
}
O= *_i32(a,uint32(l0))
k=1
z=l3^k+d
if 2<=z{l=base.I32_clz(z-k)^31+k
}else{l=0
}
n=l2-3
if n<l{o=l
}else{o=n
}
p=2
for{if 0<p{A=1
B=p-A
Fn27487(m,l4,int32(uint32(o-n)>>(uint(B)%32))&A)
a=m.M
p=B
continue
}
break
break
}
C=1
e=o
q=l1-C
r=b
D=C<<(uint(l2)%32)-(l3+O)
for{if q==0{break
}
E= *_i32(a,uint32(r))
s=e
for{if 0<s{F=1
G=s-F
Fn27487(m,l4,int32(uint32(E-l3)>>(uint(G)%32))&F)
a=m.M
s=G
continue
}
break
break
}
t=D-E
H=1
if 2<=t{u=base.I32_clz(t-H)^31+H
}else{u=0
}
if e<u{I=e
}else{I=u
}
e=I
q=q-1
r=r+4
D=t
continue
break
}
}
}
m.G0=b+32
return
}
func Fn27558(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,e,l,n,d,b,f,g,h,i,j,t,u,o,c,p int32
var q,r,s int32
k=0
*_i32(a,uint32(l0)+uint32(_consts[196]))=l1
if k<l4{e=l4
}else{e=k
}
if 3<=e{l=3
}else{l=e
}
n=int32(1)<<(uint(l5)%32)
d=0
b=d
f=d
g=l1+40
for{if b!=l*72{h=0
i=2
j=base.B2i32(b!=h)<<(uint(i)%32)
t= *_i32(a,uint32(l1+16+j))
u= *_i32(a,uint32(j+(l1+24)))
o= *_i32(a,uint32(g))
c=l0+b
p= *_i32(a,uint32(j+(l1+32)))
*_i32(a,uint32(c+40))=p
*_i32(a,uint32(c+36))=u
*_i32(a,uint32(c+32))=t
*_i32(a,uint32(c+28))=o
q=l0+f
r= *_i32(a,uint32(q+248))
s= *_i32(a,uint32(q+244))
*_i32(a,uint32(c+24))=o+p*((l2-base.B2i32(r!=h)&l2&base.B2i32(n&131077!=d))<<(uint(i)%32)>>(uint(r)%32))+(l3-base.B2i32(s!=h)&l3&base.B2i32(n&65539!=d))<<(uint(i)%32)>>(uint(s)%32)
b=b+72
f=f+1336
g=g+4
continue
}
break
break
}
return
}
func Fn27613(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var d,w,e,b,c,i,x,j,y,k,z,g,f,A,h,B int32
var C,D,E,l,F,G,H,I,J,K,n,o,p,q,r,L int32
var N,O,P,s,t,u,v,Q,R,S int32
d=l5
w=0
e=m.G0
b=e+ -64
m.G0=b
c= *_i32(a,uint32(l6)+4)
i=c+l0*1336
x= *_i32(a,uint32(i+252))
j=i+268
y= *_i32(a,uint32(j))
k=c+l0*72
z= *_i32(a,uint32(k)+4)
g= *_i32(a,uint32(l6))
f=e+ -24
*_u8(a,uint32(f)+1)=uint8(d)
*_u8(a,uint32(f))=uint8(w)
A= *_i32(a,uint32(c)+uint32(_consts[197]))
h= *_i32(a,uint32(A))
B=int32(*_u16(a,uint32(h)+155))
C= *_i32(a,uint32(c+B&7<<2)+uint32(_consts[198]))
*_i32(a,uint32(f)+4)=C
D=int32(*_u8(a,uint32(h)+155))
if D&128!=0{goto c
}
E=int32(*_i8(a,uint32(h)+16))
l=base.B2i32(0<E)
d:F=int32(*_u8(a,uint32(g)+uint32(_consts[199])))
G=Fn27607(m,d,l,F)
a=m.M
*_u8(a,uint32(f)+16)=uint8(G)
H= *_i32(a,uint32(c)+uint32(_consts[200]))
*_i32(a,uint32(f)+8)=H
I= *_i32(a,uint32(c)+uint32(_consts[196]))
J= *_i32(a,uint32(I)+140)
*_i32(a,uint32(f)+12)=int32(uint32(J)>>3)&1
K= *_i32(a,uint32(g)+uint32(_consts[201]))
n=1
*_i64(a,uint32(b)+32)=4294967296
*_i32(a,uint32(b)+28)=K
*_u8(a,uint32(b)+16)=uint8(d)
*_i32(a,uint32(b)+12)=int32(base.Ui32(int32(400920))>>(uint(d)%32))&n+int32(base.Ui32(int32(6160))>>(uint(d)%32))&n
*_i64(a,uint32(b)+20)=0
o=g+244276
p=c+224
q=0
r=e+ -52
L=Fn27034(m,o,p,l0,d,q)
a=m.M
*_i32(a,uint32(r)+8)=L
N=Fn27032(m,o,p,l0,d,q)
a=m.M
*_i32(a,uint32(r)+12)=N
Fn27603(m,c,l0,l1,l2,l3,l4,e+-24,e+-52)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(k)+16)
s=int32(*_u16(a,uint32(P+l1<<1)))
if s==0{goto b
}
t=z+l1<<6
u=x+(l2*y+l3)<<2
*_i32(a,uint32(b)+60)=s
v= *_i32(a,uint32(j))
Q= *_i32(a,uint32(b)+52)
if Q!=0{goto e
}
Fn27062(m,t,u,v,e+-24)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:m.G0=b- -64
return
c:l=1
goto d
a:return
e:Fn27061(m,t,u,v,e+-24)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
goto b
}
func Fn29049(m*base.Module,l0 int32){a:=m.M
var B,t,C,u,v,D,f,g,c,w,E,h,i,j,F,G int32
var d,H,I,x,k,b,l,y,J,n,o,p,K,e,L,N int32
var z,O,A,P,q,r,s,Q,R int32
B= *_i32(a,uint32(l0)+uint32(_consts[193]))
t= *_i32(a,uint32(l0)+uint32(_consts[202]))
C= *_i32(a,uint32(l0)+uint32(_consts[194]))
u= *_i32(a,uint32(l0)+uint32(_consts[203]))
v= *_i32(a,uint32(l0)+uint32(_consts[204]))
if v!=0{goto h
}
i:if t!=0{goto j
}
f=B
k:if u!=0{goto l
}
g=C
m:c=f*g
w=1
if c!=0{goto n
}
o:h=c*w
i=Fn26112(m,h)
a=m.M
if i==0{goto a
}
if h!=0{goto p
}
q:j=i
r: *_i32(a,uint32(l0)+uint32(_consts[204]))=j
if j==0{goto s
}
t:d= *_i32(a,uint32(l0)+uint32(_consts[205]))
if d!=0{goto u
}
v:I=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(I)<120{goto b
}
x=120
k=Fn26112(m,x)
a=m.M
if k==0{goto b
}
base.MemoryFill(m,k,int32(0),x)
b=k
w:if b==0{e=0
goto c
}
l=f*g
y=1
if l!=0{goto x
}
y:n=l*y
o=Fn26112(m,n)
a=m.M
if o==0{goto d
}
if n!=0{goto z
}
A:p=o
B: *_i32(a,uint32(b)+112)=0
*_i32(a,uint32(b)+40)=p
*_i64(a,uint32(b)+80)=4598175219545276416
*_i32(a,uint32(b)+4)=5
if p!=0{e=b
goto c
}
if b!=0{goto C
}
D:e=0
c: *_i32(a,uint32(l0)+uint32(_consts[205]))=e
if e==0{goto E
}
F:z= *_i32(a,uint32(l0)+uint32(_consts[206]))
if z!=0{goto G
}
H:A=1
if c!=0{goto I
}
J:q=c*A
r=Fn26112(m,q)
a=m.M
if r==0{goto e
}
if q!=0{goto K
}
L:s=r
M: *_i32(a,uint32(l0)+uint32(_consts[206]))=s
if s==0{goto N
}
f:return
h:D= *_i32(a,uint32(v-4))
Fn38023(m,D)
a=m.M
goto i
j:f=(t+7)>>2& -2
goto k
l:g=(u+7)>>2& -2
goto m
a:j=0
goto r
n:E=base.I32_div_u_s(int32(2147418101),c)
if uint32(E)<uint32(w){goto a
}
goto o
p:base.MemoryFill(m,i,int32(0),h)
goto q
s:F= *_i32(a,uint32(l0)+uint32(_consts[207]))
Fn26098(m,F,2,8695292,0)
a=m.M
G=m.ExcPending
if G==0{goto t
}
g:return
u:if d!=0{goto O
}
P:goto v
O:H= *_i32(a,uint32(d)+40)
Fn26114(m,H)
a=m.M
Fn26114(m,d)
a=m.M
goto P
b:b=0
goto w
d:p=0
goto B
x:J=base.I32_div_u_s(int32(2147418101),l)
if uint32(J)<uint32(y){goto d
}
goto y
z:base.MemoryFill(m,o,int32(0),n)
goto A
C:K= *_i32(a,uint32(b)+40)
Fn26114(m,K)
a=m.M
Fn26114(m,b)
a=m.M
goto D
E:L= *_i32(a,uint32(l0)+uint32(_consts[207]))
Fn26098(m,L,2,8829176,0)
a=m.M
N=m.ExcPending
if N!=0{goto g
}
goto F
G:O= *_i32(a,uint32(z-4))
Fn38023(m,O)
a=m.M
goto H
e:s=0
goto M
I:P=base.I32_div_u_s(int32(2147418101),c)
if uint32(P)<uint32(A){goto e
}
goto J
K:base.MemoryFill(m,r,int32(0),q)
goto L
N:Q= *_i32(a,uint32(l0)+uint32(_consts[207]))
Fn26098(m,Q,2,8695253,0)
a=m.M
R=m.ExcPending
if R!=0{goto g
}
goto f
goto f
}
func Fn29646(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,c,g,h,B,C,D,i,d,j,E,k,F,G,H,I int32
var l,n,o,p,q,r,s,t,u,J,v,K,L,N,w,x int32
var e,y,b,z,A int32
f=2
c=int32(*_u8(a,uint32(l2)+uint32(_consts[208])))
if c==f{goto c
}
w=int32(*_u8(a,uint32(l1)+uint32(_consts[215])))
x=int32(*_u8(a,uint32(c)+uint32(_consts[217])))
if uint32(w)<uint32(x){goto d
}
e=x
e:if 2<=uint32(e){goto f
}
y=e
g:b=y
b:if c!=0{goto h
}
z=b
i:if 9<uint32(l1){goto j
}
A=b
k:return A
c:g= *_i32(a,uint32(l0)+uint32(_consts[209]))
if g==0{goto l
}
h=1
B= *_i32(a,uint32(l2)+68)
C=int32(*_i16(a,uint32(B)+2))
D= *_i32(a,uint32(l2)+uint32(_consts[200]))
i=C>>(uint(D-5)%32)
d=i*i
j=d<<(uint(h)%32)
E= *_i32(a,uint32(l2)+uint32(_consts[210]))
k=2
F= *_i32(a,uint32(E>>6<<(uint(k)%32))+uint32(_consts[211]))
if k<=g{goto m
}
l=h
n:n=F
o=l
p=base.B2i32(uint32(l3)<uint32(j))
o:q=0
if base.B2i32(p==q)&base.B2i32(uint32(l4)<=uint32(int32(uint32(l3*n)>>2)))==q{goto p
}
u=1
q:J=int32(*_u8(a,uint32(l0)+uint32(_consts[216])))
if J==3{goto r
}
s:b=u
goto b
l:n=8
o=1
p=0
goto o
m:if uint32(d)<=uint32(l4){goto a
}
G= *_i32(a,uint32(l2)+uint32(_consts[212]))
if uint32(d)<=uint32(G){goto a
}
H=int32(*_u8(a,uint32(l2)+uint32(_consts[213])))
if H!=0{goto a
}
I=int32(*_u8(a,uint32(l2)+uint32(_consts[214])))
if I!=0{goto a
}
*_i32(a,uint32(l5))=1
a:l=base.B2i32(uint32(j)<=uint32(l3))
goto n
p:r=2
s=int32(*_u8(a,uint32(l1)+uint32(_consts[215])))
if uint32(r)<=uint32(s){goto t
}
t=s
u:u=t
goto q
t:t=r
goto u
r:v=1
K= *_i32(a,uint32(l2)+uint32(_consts[197]))
L= *_i32(a,uint32(K))
N=int32(*_u16(a,uint32(L)+155))
if base.B2i32(uint32(N&7-v)<2)&o!=0{b=v
goto b
}
goto s
d:e=w
goto e
f:y=2
goto g
h:z=f
goto i
j:A=z
goto k
}
func Fn29809(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,j,d,e,k,q,l,f,n,g,o,h,p,i int32
*_i32(a,uint32(l2))=l0
b=l2+4
c=l0+80
switch l1-6{case 0:goto c
case 1,2,4,5,7,8:goto b
case 3:goto d
case 6:goto e
case 9:goto f
default:}
if l1!=3{goto b
}
j=c
d=0
g:if d!=16{*_i32(a,uint32(d+b))=j
j=j+144
d=d+4
goto g
}
a:return
b:p=c
i=0
h:if i==16{goto a
}
*_i32(a,uint32(i+b))=p
p=p+16
i=i+4
goto h
c:o=c
h=0
i:if h==16{goto a
}
*_i32(a,uint32(h+b))=o
o=o+656
h=h+4
goto i
d:n=c
g=0
j:if g==16{goto a
}
*_i32(a,uint32(g+b))=n
n=n+2704
g=g+4
goto j
e:l=c
f=0
k:if f==16{goto a
}
*_i32(a,uint32(f+b))=l
l=l+10896
f=f+4
goto k
f:e=0
k=b
l:if e==174656{goto a
}
q= *_i32(a,uint32(c))
*_i32(a,uint32(k))=q+e
e=e+43664
k=k+4
goto l
}
func Fn29919(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,s,t,u,b,c,d,R,v,w,S,x,y,T,z,A int32
var U,g,h,B,i,C,j,k,D,V,E,l,F,G,n,o int32
var p,H,I,J,W,q,K,L,N,r,O,P,e,Q int32
f=0
if l0==f{goto b
}
if l3<=0{goto a
}
G=int32(*_u8(a,uint32(l0)))
n=l0
o=l1
p=l2
H=l3
I=G
J=G
c:W=int32(*_u8(a,uint32(o)))
q=255
K=int32(*_u8(a,uint32(n)))
L=I&q-J&q+K
N=0
if N<L{goto d
}
r=N
e:if 255<=r{goto f
}
O=r
g:P=W+O
*_u8(a,uint32(p))=uint8(P)
e=1
Q=H-e
if Q!=0{n=n+e
o=o+e
p=p+e
H=Q
I=P
J=K
goto c
}
a:return
b:if l3<=0{goto a
}
s=l3&3
t=0
if 4<=uint32(l3){goto h
}
B=t
i=f
i:C=B
j=l1+i
k=l2+i
D=s
j:V=int32(*_u8(a,uint32(j)))
E=V+C
*_u8(a,uint32(k))=uint8(E)
l=1
F=D-l
if F!=0{C=E
j=j+l
k=k+l
D=F
goto j
}
goto a
h:u=t
b=f
k:c=l2+b
d=l1+b
R=int32(*_u8(a,uint32(d)))
v=R+u
*_u8(a,uint32(c))=uint8(v)
w=1
S=int32(*_u8(a,uint32(d+w)))
x=S+v
*_u8(a,uint32(c+w))=uint8(x)
y=2
T=int32(*_u8(a,uint32(d+y)))
z=T+x
*_u8(a,uint32(c+y))=uint8(z)
A=3
U=int32(*_u8(a,uint32(d+A)))
g=U+z
*_u8(a,uint32(c+A))=uint8(g)
h=b+4
if l3&2147483644!=h{u=g
b=h
goto k
}
if s==0{goto a
}
B=g
i=h
goto i
d:r=L
goto e
f:O=q
goto g
}
func Fn30098(m*base.Module,l0 int32){a:=m.M
var h,i,d,b,e,f,c,g int32
if l0!=0{h= *_i32(a,uint32(l0)+uint32(_consts[218]))
Fn38023(m,h)
a=m.M
i= *_i32(a,uint32(l0)+8)
Fn38023(m,i)
a=m.M
d= *_i32(a,uint32(l0))
if d!=0{b=d
for{e= *_i32(a,uint32(b)+24)
if base.B2i32(uint32(b)<=uint32(l0+33072))&base.B2i32(uint32(l0+32784)<=uint32(b))==0{Fn38023(m,b)
a=m.M
}else{}
if e!=0{b=e
continue
}
break
break
}
}else{}
*_i32(a,uint32(l0))=0
f= *_i32(a,uint32(l0)+uint32(_consts[219]))
if f!=0{c=f
for{g= *_i32(a,uint32(c)+24)
if base.B2i32(uint32(c)<=uint32(l0+33072))&base.B2i32(uint32(l0+32784)<=uint32(c))==0{Fn38023(m,c)
a=m.M
}else{}
if g!=0{c=g
continue
}
break
break
}
}else{}
base.MemoryFill(m,l0,int32(0),int32(33112))
*_i32(a,uint32(l0)+uint32(_consts[220]))=l0+33072
*_i32(a,uint32(l0)+uint32(_consts[221]))=l0+33040
*_i32(a,uint32(l0)+uint32(_consts[222]))=l0+33008
*_i32(a,uint32(l0)+uint32(_consts[223]))=l0+32976
*_i32(a,uint32(l0)+uint32(_consts[224]))=l0+32944
*_i32(a,uint32(l0)+uint32(_consts[225]))=l0+32912
*_i32(a,uint32(l0)+uint32(_consts[226]))=l0+32880
*_i32(a,uint32(l0)+uint32(_consts[227]))=l0+32848
*_i32(a,uint32(l0)+uint32(_consts[228]))=l0+32816
*_i32(a,uint32(l0)+uint32(_consts[229]))=l0+32784
}else{}
return
}
func Fn30228(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,h,i,j,k,y,n,z,o,A,p,q,r,c,b,s int32
var B,t,u,C,v,e,D,E,F,G,w,l,f,g,H,I int32
var J,x int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
h=l1
i=l3
j=l4
b:k=i<<2
y= *_i32(a,uint32(l2)+8)
n= *_i32(a,uint32(k+y))
z= *_i32(a,uint32(l2)+4)
o= *_i32(a,uint32(z+k))
A= *_i32(a,uint32(l2))
p= *_i32(a,uint32(A+k))
q= *_i32(a,uint32(h))
r=0
if d!=1{goto c
}
f=r
g=q
d:H=int32(*_u8(a,uint32(g)+3))
*_u8(a,uint32(f+p))=uint8(H)
I=int32(*_u8(a,uint32(g)+2))
*_u8(a,uint32(f+o))=uint8(I)
J=int32(*_u8(a,uint32(g)+1))
*_u8(a,uint32(f+n))=uint8(J)
e:x=1
if 2<=j{h=h+4
i=i+x
j=j-x
goto b
}
a:return
c:c=r
b=q
f:s=c+p
B=int32(*_u8(a,uint32(b+3)))
*_u8(a,uint32(s))=uint8(B)
t=c+o
u=2
C=int32(*_u8(a,uint32(b+u)))
*_u8(a,uint32(t))=uint8(C)
v=c+n
e=1
D=int32(*_u8(a,uint32(b+e)))
*_u8(a,uint32(v))=uint8(D)
E=int32(*_u8(a,uint32(b+7)))
*_u8(a,uint32(s+e))=uint8(E)
F=int32(*_u8(a,uint32(b+6)))
*_u8(a,uint32(t+e))=uint8(F)
G=int32(*_u8(a,uint32(b+5)))
*_u8(a,uint32(v+e))=uint8(G)
w=b+8
l=c+u
if d&-2!=l{c=l
b=w
goto f
}
if d&1==0{goto e
}
f=l
g=w
goto d
}
func Fn30229(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,h,i,j,k,y,n,z,o,A,p,q,r,c,b,s int32
var e,B,t,u,C,v,D,E,F,G,w,l,f,g,H,I int32
var J,x int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
h=l1
i=l3
j=l4
b:k=i<<2
y= *_i32(a,uint32(l2)+8)
n= *_i32(a,uint32(k+y))
z= *_i32(a,uint32(l2)+4)
o= *_i32(a,uint32(z+k))
A= *_i32(a,uint32(l2))
p= *_i32(a,uint32(A+k))
q= *_i32(a,uint32(h))
r=0
if d!=1{goto c
}
f=r
g=q
d:H=int32(*_u8(a,uint32(g)+1))
*_u8(a,uint32(f+p))=uint8(H)
I=int32(*_u8(a,uint32(g)+2))
*_u8(a,uint32(f+o))=uint8(I)
J=int32(*_u8(a,uint32(g)+3))
*_u8(a,uint32(f+n))=uint8(J)
e:x=1
if 2<=j{h=h+4
i=i+x
j=j-x
goto b
}
a:return
c:c=r
b=q
f:s=c+p
e=1
B=int32(*_u8(a,uint32(b+e)))
*_u8(a,uint32(s))=uint8(B)
t=c+o
u=2
C=int32(*_u8(a,uint32(b+u)))
*_u8(a,uint32(t))=uint8(C)
v=c+n
D=int32(*_u8(a,uint32(b+3)))
*_u8(a,uint32(v))=uint8(D)
E=int32(*_u8(a,uint32(b+5)))
*_u8(a,uint32(s+e))=uint8(E)
F=int32(*_u8(a,uint32(b+6)))
*_u8(a,uint32(t+e))=uint8(F)
G=int32(*_u8(a,uint32(b+7)))
*_u8(a,uint32(v+e))=uint8(G)
w=b+8
l=c+u
if d&-2!=l{c=l
b=w
goto f
}
if d&1==0{goto e
}
f=l
g=w
goto d
}
func Fn30411(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,e,d,v,w,x,y,f,g,h,i,z,A,B,C,D int32
var E,F,j,b,k,l,q,G,n,H,o,r,I,J,c,K int32
var s,L,N,O,P,t,u int32
if l4<=0{}else{p= *_i32(a,uint32(l0)+112)
if p==0{}else{e= *_i32(a,uint32(l0)+324)
d= *_i32(a,uint32(l0)+456)
v= *_i32(a,uint32(d)+32)
w= *_i32(a,uint32(d)+28)
x= *_i32(a,uint32(d)+24)
y= *_i32(a,uint32(d)+20)
f=l2
g=l3
h=l4
for{i=f<<2
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(i+z))
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(B+i))
D= *_i32(a,uint32(l1))
E= *_i32(a,uint32(D+i))
F= *_i32(a,uint32(g))
j=A
b=F
k=C
l=E
q=p
for{G=int32(*_u8(a,uint32(k)))
n=int32(*_u8(a,uint32(l)))
H=int32(*_u8(a,uint32(j)))
o=2
r=H<<(uint(o)%32)
I= *_i32(a,uint32(y+r))
J=int32(*_u8(a,uint32(n+(e+I))))
*_u8(a,uint32(b))=uint8(J)
c=1
K= *_i32(a,uint32(w+r))
s=G<<(uint(o)%32)
L= *_i32(a,uint32(v+s))
N=int32(*_u8(a,uint32(n+(e+(K+L)>>16))))
*_u8(a,uint32(b+c))=uint8(N)
O= *_i32(a,uint32(s+x))
P=int32(*_u8(a,uint32(n+(e+O))))
*_u8(a,uint32(b+o))=uint8(P)
t=q-c
if t!=0{j=j+c
b=b+3
k=k+c
l=l+c
q=t
continue
}
break
break
}
u=1
if 2<=h{f=f+u
g=g+4
h=h-u
continue
}
break
break
}
}
}
return
}
func Fn30435(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,e,d,v,w,x,y,f,g,h,i,z,A,B,C,D int32
var E,F,j,b,k,l,q,G,n,o,H,r,I,J,c,K int32
var s,L,N,O,P,t,u int32
if l4<=0{}else{p= *_i32(a,uint32(l0)+112)
if p==0{}else{e= *_i32(a,uint32(l0)+324)
d= *_i32(a,uint32(l0)+456)
v= *_i32(a,uint32(d)+32)
w= *_i32(a,uint32(d)+28)
x= *_i32(a,uint32(d)+24)
y= *_i32(a,uint32(d)+20)
f=l2
g=l3
h=l4
for{i=f<<2
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(i+z))
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(B+i))
D= *_i32(a,uint32(l1))
E= *_i32(a,uint32(D+i))
F= *_i32(a,uint32(g))
j=A
b=F
k=C
l=E
q=p
for{G=int32(*_u8(a,uint32(k)))
n=2
o=int32(*_u8(a,uint32(l)))
H=int32(*_u8(a,uint32(j)))
r=H<<(uint(n)%32)
I= *_i32(a,uint32(y+r))
J=int32(*_u8(a,uint32(o+(e+I))))
*_u8(a,uint32(b+n))=uint8(J)
c=1
K= *_i32(a,uint32(w+r))
s=G<<(uint(n)%32)
L= *_i32(a,uint32(v+s))
N=int32(*_u8(a,uint32(o+(e+(K+L)>>16))))
*_u8(a,uint32(b+c))=uint8(N)
O= *_i32(a,uint32(s+x))
P=int32(*_u8(a,uint32(o+(e+O))))
*_u8(a,uint32(b))=uint8(P)
t=q-c
if t!=0{j=j+c
b=b+3
k=k+c
l=l+c
q=t
continue
}
break
break
}
u=1
if 2<=h{f=f+u
g=g+4
h=h-u
continue
}
break
break
}
}
}
return
}
func Fn30589(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var w,x,y,b,j,e,z,A,f,c,g,k,B,C,D,E int32
var F,l,n,G,H,o,p,q,h,r,s,t,i,u,d,I int32
var J,K,L,N,O,v,P,Q,R int32
w=m.G0
x=m.G4
if w-x<65536{goto b
}
y=m.G0
m.G0=y-32
b= *_i32(a,uint32(l0)+452)
j= *_i32(a,uint32(b)+116)
e= *_i32(a,uint32(l0)+312)
if e<=j{goto c
}
q=e
h=j
d:r= *_i32(a,uint32(l5))
s=q-h
t= *_i32(a,uint32(b)+120)
if uint32(s)<uint32(t){goto e
}
i=t
f:u=l6-r
if uint32(i)<uint32(u){goto g
}
d=u
h:I= *_i32(a,uint32(l0)+456)
J= *_i32(a,uint32(I)+4)
m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,b+36,h,l4+r<<2,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=L+d
N= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+120)=N-d
O= *_i32(a,uint32(b)+116)
v=O+d
*_i32(a,uint32(b)+116)=v
P= *_i32(a,uint32(l0)+312)
if P<=v{goto i
}
j:R=m.G0
m.G0=R+32
return
b:base.Wasm_trap_unreachable()
for{}
c:z= *_i32(a,uint32(l0)+36)
if 0<z{goto k
}
o=e
l:p=0
*_i32(a,uint32(b)+116)=p
q=o
h=p
goto d
k:A= *_i32(a,uint32(l0)+216)
f=l1
c=b+124
g=A
k=0
m:B= *_i32(a,uint32(f))
C= *_i32(a,uint32(c))
D= *_i32(a,uint32(l2))
E= *_i32(a,uint32(c-48))
m.T0[E].(func(*base.Module,int32,int32,int32,int32))(m,l0,g,B+C*D<<2,c-88)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l=4
n=k+1
G= *_i32(a,uint32(l0)+36)
if n<G{f=f+l
c=c+l
g=g+84
k=n
goto m
}
H= *_i32(a,uint32(l0)+312)
o=H
goto l
a:return
e:i=s
goto f
g:d=i
goto h
i:Q= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=Q+1
goto j
}
func Fn30599(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var w,x,y,b,j,e,z,A,f,c,g,k,B,C,D,E int32
var F,l,n,G,H,o,p,q,h,r,s,t,i,u,d,I int32
var J,K,L,N,O,v,P,Q,R int32
w=m.G0
x=m.G4
if w-x<65536{goto b
}
y=m.G0
m.G0=y-32
b= *_i32(a,uint32(l0)+452)
j= *_i32(a,uint32(b)+116)
e= *_i32(a,uint32(l0)+312)
if e<=j{goto c
}
q=e
h=j
d:r= *_i32(a,uint32(l5))
s=q-h
t= *_i32(a,uint32(b)+120)
if uint32(s)<uint32(t){goto e
}
i=t
f:u=l6-r
if uint32(i)<uint32(u){goto g
}
d=u
h:I= *_i32(a,uint32(l0)+456)
J= *_i32(a,uint32(I)+8)
m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,b+36,h,l4+r<<2,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=L+d
N= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+120)=N-d
O= *_i32(a,uint32(b)+116)
v=O+d
*_i32(a,uint32(b)+116)=v
P= *_i32(a,uint32(l0)+312)
if P<=v{goto i
}
j:R=m.G0
m.G0=R+32
return
b:base.Wasm_trap_unreachable()
for{}
c:z= *_i32(a,uint32(l0)+36)
if 0<z{goto k
}
o=e
l:p=0
*_i32(a,uint32(b)+116)=p
q=o
h=p
goto d
k:A= *_i32(a,uint32(l0)+216)
f=l1
c=b+124
g=A
k=0
m:B= *_i32(a,uint32(f))
C= *_i32(a,uint32(c))
D= *_i32(a,uint32(l2))
E= *_i32(a,uint32(c-48))
m.T0[E].(func(*base.Module,int32,int32,int32,int32))(m,l0,g,B+C*D<<2,c-88)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l=4
n=k+1
G= *_i32(a,uint32(l0)+36)
if n<G{f=f+l
c=c+l
g=g+84
k=n
goto m
}
H= *_i32(a,uint32(l0)+312)
o=H
goto l
a:return
e:i=s
goto f
g:d=i
goto h
i:Q= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=Q+1
goto j
}
func Fn30606(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var w,x,y,b,j,e,z,A,f,c,g,k,B,C,D,E int32
var F,l,n,G,H,o,p,q,h,r,s,t,i,u,d,I int32
var J,K,L,N,O,v,P,Q,R int32
w=m.G0
x=m.G4
if w-x<65536{goto b
}
y=m.G0
m.G0=y-32
b= *_i32(a,uint32(l0)+452)
j= *_i32(a,uint32(b)+116)
e= *_i32(a,uint32(l0)+312)
if e<=j{goto c
}
q=e
h=j
d:r= *_i32(a,uint32(l5))
s=q-h
t= *_i32(a,uint32(b)+120)
if uint32(s)<uint32(t){goto e
}
i=t
f:u=l6-r
if uint32(i)<uint32(u){goto g
}
d=u
h:I= *_i32(a,uint32(l0)+456)
J= *_i32(a,uint32(I)+12)
m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,b+36,h,l4+r<<2,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=L+d
N= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+120)=N-d
O= *_i32(a,uint32(b)+116)
v=O+d
*_i32(a,uint32(b)+116)=v
P= *_i32(a,uint32(l0)+312)
if P<=v{goto i
}
j:R=m.G0
m.G0=R+32
return
b:base.Wasm_trap_unreachable()
for{}
c:z= *_i32(a,uint32(l0)+36)
if 0<z{goto k
}
o=e
l:p=0
*_i32(a,uint32(b)+116)=p
q=o
h=p
goto d
k:A= *_i32(a,uint32(l0)+216)
f=l1
c=b+124
g=A
k=0
m:B= *_i32(a,uint32(f))
C= *_i32(a,uint32(c))
D= *_i32(a,uint32(l2))
E= *_i32(a,uint32(c-48))
m.T0[E].(func(*base.Module,int32,int32,int32,int32))(m,l0,g,B+C*D<<2,c-88)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l=4
n=k+1
G= *_i32(a,uint32(l0)+36)
if n<G{f=f+l
c=c+l
g=g+84
k=n
goto m
}
H= *_i32(a,uint32(l0)+312)
o=H
goto l
a:return
e:i=s
goto f
g:d=i
goto h
i:Q= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=Q+1
goto j
}
func Fn30940(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,a,i,e,g,k,l,n,o,p,q,h,j,f,c int32
d=8
a= *(*int32)(unsafe.Add(b,uint32(l0)))
if uint32(l1)<=uint32(a){c=d
goto a
}
i=a+1
*(*int32)(unsafe.Add(b,uint32(l0)))=i
e=int32(*(*int8)(unsafe.Add(b,uint32(a))))
g=e&255
if 0<=e{f=g
goto b
}
if uint32(e)<=4294967231{goto c
}
if uint32(e)<=4294967263{goto d
}
if uint32(e)<=4294967279{goto e
}
if e!= -16{c=d
goto a
}
if uint32(l1)<=uint32(a+4){c=d
goto a
}
h= *(*int32)(unsafe.Add(b,uint32(a)+1))
*(*int32)(unsafe.Add(b,uint32(l0)))=a+5
j=8
f=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(h,j)
b: *(*int32)(unsafe.Add(b,uint32(l2)))=f
c=0
a:return c
c:if uint32(l1)<=uint32(i){c=d
goto a
}
*(*int32)(unsafe.Add(b,uint32(l0)))=a+2
k=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
f=k|g<<8-32768
goto b
d:if uint32(l1)<=uint32(a+2){c=d
goto a
}
l=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
n=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
*(*int32)(unsafe.Add(b,uint32(l0)))=a+3
f=l|(g<<16|n<<8)-12582912
goto b
e:if uint32(l1)<=uint32(a+3){c=d
goto a
}
o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
p=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
q=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
*(*int32)(unsafe.Add(b,uint32(l0)))=a+4
f=o|(g<<24|q<<16|p<<8)+536870912
goto b
}
func Fn31034(m*base.Module,l0 int32){a:=m.M
var y,z,A,B,e,l,C,g,n,h,o,p,i,q,D,E int32
var F,r,f,s,b,G,H,I,J,c,t,j,u,K,L,N int32
var v,k,d,w,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var x,aa,ab int32
y=m.G0
z=m.G4
if y-z<65536{goto d
}
A=m.G0
m.G0=A-32
B= *_i32(a,uint32(l0)+40)
e= *_i32(a,uint32(B))
if e!=0{goto e
}
f:ab=m.G0
m.G0=ab+32
return
d:base.Wasm_trap_unreachable()
for{}
e:l= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l)+100)
g= *_i32(a,uint32(l)+760)
n= *_i32(a,uint32(g)+3076)
h= *_i32(a,uint32(g))
if h==0{goto g
}
o= *_i32(a,uint32(h)+16)
if o==0{goto h
}
p=h+20
i=p
i:q= *_i32(a,uint32(i))
D= *_i32(a,uint32(q))
E= *_i32(a,uint32(D)+8)
F=Fn37990(m,E,8657792)
a=m.M
if F==0{goto j
}
r=i+4
if uint32(r)<uint32(p+o<<2){i=r
goto i
}
f=0
c:if f==0{goto b
}
if n==0{goto b
}
s= *_i32(a,uint32(n))
if s==0{goto b
}
b=m.T0[s].(func(*base.Module,int32)int32)(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b==0{goto b
}
H= *_i32(a,uint32(e))
I= *_i32(a,uint32(b)+8)
m.T0[I].(func(*base.Module,int32))(m,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c= *_i32(a,uint32(g)+2020)
if c==0{goto b
}
t=c&3
if t!=0{goto k
}
k=c
l:if uint32(c)<4{goto b
}
d=k<<2+e-12
w=k
m:O= *_i32(a,uint32(d+12))
P= *_i32(a,uint32(b)+8)
m.T0[P].(func(*base.Module,int32))(m,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(d+8))
S= *_i32(a,uint32(b)+8)
m.T0[S].(func(*base.Module,int32))(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(d+4))
V= *_i32(a,uint32(b)+8)
m.T0[V].(func(*base.Module,int32))(m,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(d))
Y= *_i32(a,uint32(b)+8)
m.T0[Y].(func(*base.Module,int32))(m,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
x=w-4
if x!=0{d=d-16
w=x
goto m
}
b:Fn30730(m,C,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto f
g:f=0
goto c
h:f=0
goto c
j:f=q
goto c
a:return
k:j=e+c<<2
u=t
n:K= *_i32(a,uint32(j))
L= *_i32(a,uint32(b)+8)
m.T0[L].(func(*base.Module,int32))(m,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
v=u-1
if v!=0{j=j-4
u=v
goto n
}
k=c& -4
goto l
}
func Fn31042(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aL,aM,aN,u,d,b,aO,v,e,P,aP,g,aQ,aR,Q,R int32
var i,aS,S,T,w,x,U,y,j,V,aT,aU,W,X,z,Y int32
var Z,A,aa,aV,aW,aX,ab,h,ac,B,aY,aZ,C,f,a0,ad int32
var a1,a2,a3,ae,a4,a5,D,af,E,F,ag,k,a6,c,l,a7 int32
var G,H,ah,I,ai,aj,J,n,a8,K,L,ak,N,al,am,a9 int32
var an,ao,ba,ap,bb,bc,aq,ar,bd int32
var o,as,at,au,be,av,aw,bf,O,bg,ax,p,q,r,bh,ay int64
var bi,az,bj,aA,aB,s,aC,aD,aE,aF,bk,aG,t,aH,aI,aJ int64
var aK,bl int64
_,_,_=aS,a7,a8
aL=m.G0
aM=m.G4
if aL-aM<65536{goto d
}
aN=m.G0
u=32
m.G0=aN-u
*_i32(a,uint32(l0)+44)=l1
d= *_i32(a,uint32(l0))
b= *_i32(a,uint32(d)+88)
aO= *_i32(a,uint32(d)+32)
v=aO+l1<<4
e= *_i32(a,uint32(v)+8)
P=6
aP=int32(uint32(e+u)>>(uint(P)%32))
*_u16(a,uint32(b)+12)=uint16(aP)
g= *_i32(a,uint32(v)+12)
aQ=int32(uint32(g+u)>>(uint(P)%32))
*_u16(a,uint32(b)+14)=uint16(aQ)
aR=int32(*_u8(a,uint32(d)+8))
if aR&1!=0{goto e
}
*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=281474976776192
aT=int32(*_i16(a,uint32(v)))
*_i32(a,uint32(b)+32)=aT<<6
*_i32(a,uint32(b)+36)=e
f:aU= *_i32(a,uint32(l0))
W= *_i32(a,uint32(aU)+760)
X= *_i32(a,uint32(W)+3076)
z= *_i32(a,uint32(W))
if z==0{goto g
}
Y= *_i32(a,uint32(z)+16)
if Y==0{goto h
}
Z=z+20
A=Z
i:aa= *_i32(a,uint32(A))
aV= *_i32(a,uint32(aa))
aW= *_i32(a,uint32(aV)+8)
aX=Fn37990(m,aW,8657792)
a=m.M
if aX==0{goto j
}
ab=A+4
if uint32(ab)<uint32(Z+Y<<2){A=ab
goto i
}
h=0
b:if h==0{goto a
}
if X==0{goto a
}
ac= *_i32(a,uint32(X))
if ac==0{goto a
}
B=m.T0[ac].(func(*base.Module,int32)int32)(m,h)
a=m.M
aY=m.ExcPending
if aY!=0{goto c
}
if B==0{goto a
}
aZ= *_i32(a,uint32(l0))
C= *_i32(a,uint32(aZ)+760)
f= *_i32(a,uint32(C)+1436)
a0= *_i32(a,uint32(l0)+40)
ad= *_i32(a,uint32(a0))
a1= *_i32(a,uint32(ad))
a2= *_i32(a,uint32(l0)+16)
a3= *_i32(a,uint32(l0)+20)
ae=0
a4= *_i32(a,uint32(B)+4)
m.T0[a4].(func(*base.Module,int32,int32,int32,int32,int32))(m,a1,a2,a3,ae,ae)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
D= *_i32(a,uint32(C)+2020)
if D==0{goto a
}
af=D<<2
E=ad+af
F=C+af+2020
ag=D
k:k= *_i32(a,uint32(l0)+16)
a6= *_i32(a,uint32(F))
c= *_i32(a,uint32(a6)+64)
if c!=f{goto l
}
a9= *_i32(a,uint32(l0)+20)
an=k
ao=a9
m:ba= *_i32(a,uint32(E))
ap=0
bb= *_i32(a,uint32(B)+4)
m.T0[bb].(func(*base.Module,int32,int32,int32,int32,int32))(m,ba,an,ao,ap,ap)
a=m.M
bc=m.ExcPending
if bc!=0{goto c
}
aq=4
ar=ag-1
if ar!=0{E=E-aq
F=F-aq
ag=ar
goto k
}
a:bd=m.G0
m.G0=bd+32
return 0
d:base.Wasm_trap_unreachable()
for{}
e:o=int64(*_u16(a,uint32(d)+68))
if o==0{goto n
}
i=0
as=int64(uint64(o)>>1)
at=base.I64_extend_i32_s(e)
aS=base.B2i32(e<i)
if e<i{goto o
}
au=at
p:be=base.I64_div_u_s(as|au<<16,o)
S=base.I32_wrap_i64(be)
if e<i{goto q
}
T=S
r:av=base.I64_extend_i32_s(g)
if g<0{goto s
}
aw=av
t:bf=base.I64_div_u_s(as|aw<<16,o)
w=T
x=base.I32_wrap_i64(bf)
U=int32(uint32(g)>>31)
u: *_i32(a,uint32(b)+16)=w
if U!=0{goto v
}
y=x
w: *_i32(a,uint32(b)+20)=y
O=base.I64_extend_i32_s(y)
bg=int64(*_i16(a,uint32(d)+72))
ax=O*bg
p=63
q=32768
r=16
j= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(ax+ax>>(uint(p)%64)+q)>>(uint(r)%64)))&j
bh=int64(*_i16(a,uint32(d)+70))
ay=bh*O
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(ay+ay>>(uint(p)%64)+q)>>(uint(r)%64)))+63)&j
bi=int64(*_i16(a,uint32(d)+74))
az=bi*O
V=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(az+az>>(uint(p)%64)+q)>>(uint(r)%64)))+V)&j
bj=int64(*_i16(a,uint32(d)+76))
aA=bj*base.I64_extend_i32_s(w)
*_i32(a,uint32(b)+36)=(base.I32_wrap_i64(int64(uint64(aA+aA>>(uint(p)%64)+q)>>(uint(r)%64)))+V)&j
goto f
n:Q=2147483647
if e<0{goto x
}
R=Q
y:w=R
x=Q
U=int32(uint32(g)>>31)
goto u
x:R= -2147483647
goto y
o:au=0-at
goto p
q:T=i-S
goto r
s:aw=0-av
goto t
v:y=0-x
goto w
g:h=0
goto b
h:h=0
goto b
j:h=aa
goto b
c:return 0
l:l=0
aB=base.I64_extend_i32_s(c)
a7=base.B2i32(c<l)
if c<l{goto z
}
s=aB
A:if s==0{goto B
}
aC=base.I64_extend_i32_s(f)
if f<0{goto C
}
aD=aC
D:aE=base.I64_extend_i32_s(k)
if k<0{goto E
}
aF=aE
F:bk=base.I64_div_u_s(aD*aF+int64(uint64(s)>>1),s)
G=base.I32_wrap_i64(bk)
G:H=0
ah=k>>31|1
if f<H{goto H
}
I=ah
I:if c<l{goto J
}
ai=I
K:if ai<0{goto L
}
aj=G
M:J= *_i32(a,uint32(l0)+20)
n=0
aG=base.I64_extend_i32_s(c)
a8=base.B2i32(c<n)
if c<n{goto N
}
t=aG
O:if t==0{goto P
}
aH=base.I64_extend_i32_s(f)
if f<0{goto Q
}
aI=aH
R:aJ=base.I64_extend_i32_s(J)
if J<0{goto S
}
aK=aJ
T:bl=base.I64_div_u_s(aI*aK+int64(uint64(t)>>1),t)
K=base.I32_wrap_i64(bl)
U:L=0
ak=J>>31|1
if f<L{goto V
}
N=ak
W:if c<n{goto X
}
al=N
Y:if al<0{goto Z
}
am=K
aa:an=aj
ao=am
goto m
z:s=0-aB
goto A
B:G=2147483647
goto G
C:aD=0-aC
goto D
E:aF=0-aE
goto F
H:I=H-ah
goto I
J:ai=H-I
goto K
L:aj=l-G
goto M
N:t=0-aG
goto O
P:K=2147483647
goto U
Q:aI=0-aH
goto R
S:aK=0-aJ
goto T
V:N=L-ak
goto W
X:al=L-N
goto Y
Z:am=n-K
goto aa
}
func Fn31377(m*base.Module,l0 int32){a:=m.M
var b,c,k,d,l,e,n,f,o,g,p,h,q,i,r,j int32
var s int32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:return
b: *_i64(a,uint32(l0)+52)=0
c= *_i32(a,uint32(l0)+60)
if c!=l0+80{goto d
}
e: *_i64(a,uint32(l0)+64)=0
d= *_i32(a,uint32(l0)+72)
if d!=l0+872{goto f
}
g: *_i64(a,uint32(l0)+1400)=0
e= *_i32(a,uint32(l0)+1408)
if e!=l0+1428{goto h
}
i: *_i64(a,uint32(l0)+1412)=0
f= *_i32(a,uint32(l0)+1420)
if f!=l0+2220{goto j
}
k:g= *_i32(a,uint32(l0)+40)
if g!=l0+2760{goto l
}
m:h= *_i32(a,uint32(l0)+44)
if h!=l0+2792{goto n
}
o:i= *_i32(a,uint32(l0)+48)
if i!=l0+2824{goto p
}
q: *_i64(a,uint32(l0)+32)=0
j= *_i32(a,uint32(l0)+28)
if j!=l0+2856{goto r
}
s: *_i32(a,uint32(l0))=0
*_i64(a,uint32(l0)+20)=0
goto c
d:Fn30730(m,b,c)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(l0)+60)=0
goto e
}
a:return
f:Fn30730(m,b,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+72)=0
goto g
h:Fn30730(m,b,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+1408)=0
goto i
j:Fn30730(m,b,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+1420)=0
goto k
l:Fn30730(m,b,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+40)=0
goto m
n:Fn30730(m,b,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
goto o
p:Fn30730(m,b,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+48)=0
goto q
r:Fn30730(m,b,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
goto s
}
func Fn31506(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var d,g,t,p,A,h,u,i,b,a,e,q,r,v,j,k int32
var w,l,n,o,x,y,s,z,f int32
d=0
if uint32(l2-37)<4294967261{f=d
goto a
}
g= *(*int32)(unsafe.Add(c,uint32(l0)))
if uint32(l1)<=uint32(g){f=d
goto a
}
t=int32(*(*uint8)(unsafe.Add(c,uint32(g))))
switch t-43{case 0,2:goto d
default:h=g
u=1
}
e:i=base.I32_div_u_s(int32(2147483647),l2)
if uint32(l1)<=uint32(h){goto f
}
b=h
a=d
e=0
g:q=int32(*(*uint8)(unsafe.Add(c,uint32(b))))
switch q{case 0,9,10,12,13,32:l=b
n=a
o=e
goto b
default:}
if base.I32_extend8_s(q)<0{l=b
n=a
o=e
goto b
}
r=int32(*(*int8)(unsafe.Add(c,uint32(q)+uint32(_consts[230]))))
if uint32(l2)<=uint32(r){l=b
n=a
o=e
goto b
}
v=1
if i<a{j=v
k=a
goto c
}
if a==i{goto h
}
i:j=e
k=l2*a+r
c:w=b+1
if w!=l1{b=w
a=k
e=j
goto g
}
l=l1
n=k
o=j
b:if o&255!=0{goto j
}
x=n
k:y=l
s=x
l: *(*int32)(unsafe.Add(c,uint32(l0)))=y
if u!=0{goto m
}
z=0-s
n:f=z
a:return f
d:p=g+1
if p==l1{f=d
goto a
}
A=int32(*(*uint8)(unsafe.Add(c,uint32(p))))
switch A-43{case 0,2:f=d
goto a
default:h=p
u=base.B2i32(t!=45)
goto e
}
f:y=h
s=0
goto l
h:if l2*i^2147483647<r{j=v
k=i
goto c
}
goto i
j:x=2147483647
goto k
m:z=s
goto n
}
func Fn32335(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,b,c,h,u,i,v,d,w,j,k,x,y,z,A,B int32
var C,l,n,D,E,F,o,G,p,e,q,H,f,I,r,J int32
var K,L,N,O,P,s,t,Q,R int32
_,_,_,_=z,E,L,Q
g=m.G0
b=g+ -64
m.G0=b
c=int32(*_u16(a,uint32(l3)+4))
if 32<=uint32(c){goto e
}
D=2
*_u16(a,uint32(b)+4)=uint16(D)
*_i32(a,uint32(b))=26254004
E=Fn32064(m,l1,l2,b,l4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o=0
G= *_i32(a,uint32(l4))
if G<=o{goto f
}
g:Q=Fn35521(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=b- -64
return
e:h=0
u= *_i32(a,uint32(l4))
if h<u{goto b
}
i= *_i32(a,uint32(l0))
if c&17!=0{d=h
goto c
}
if c&2!=0{goto h
}
v= *_i32(a,uint32(l3)+16)
d=v
c:w= *_i32(a,uint32(l3)+8)
j=base.I32_extend16_s(c)
if j<0{goto i
}
k=j>>5
j:x= *_i32(a,uint32(i))
y= *_i32(a,uint32(x)+20)
z=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,i,d,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(l3)+8)
l=int32(*_i16(a,uint32(l3)+4))
if l<0{goto k
}
n=l>>5
l: *_i32(a,uint32(l0)+4)=B+n
goto b
h:d=l3+6
goto c
i:k=w
goto j
a:return
k:n=C
goto l
f:p=int32(*_u16(a,uint32(b)+4))
e=base.I32_extend16_s(p)
q= *_i32(a,uint32(l0))
if p&17!=0{f=o
goto d
}
if e&2!=0{goto m
}
H= *_i32(a,uint32(b)+16)
f=H
d:I= *_i32(a,uint32(b)+8)
if e<0{goto n
}
r=e>>5
o:J= *_i32(a,uint32(q))
K= *_i32(a,uint32(J)+20)
L=m.T0[K].(func(*base.Module,int32,int32,int32)int32)(m,q,f,r)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(b)+8)
s=int32(*_i16(a,uint32(b)+4))
if s<0{goto p
}
t=s>>5
q: *_i32(a,uint32(l0)+4)=O+t
goto g
m:f=g+ -58
goto d
n:r=I
goto o
p:t=P
goto q
}
func Fn32482(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var P,Q,b,c,R,S,T,U,V,W,X,Y,k,v,Z,w int32
var l,x,y,aa,z,ab,ac,A,B,d,ad,ae,af,ag,ah,e int32
var ai,C,f,D,n,aj,ak,h,al,E,o,am,an,g,i,F int32
var p,G,ao,H,ap,aq,I,ar,as,at,au,av,aw,ax,j,q int32
var ay,az,aA,aB,r,s,aC,J,t,K,L,aD,N,aE,aF,O int32
var u int32
var aG int64
P=m.G0
Q=m.G4
if P-Q<65536{goto e
}
b=m.G0
c=b+ -64
m.G0=c
R= *_i32(a,uint32(l2))
S= *_i32(a,uint32(R)+40)
m.T0[S].(func(*base.Module,int32,int32,int32))(m,b+-16,l2,l4)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
U= *_i32(a,uint32(l4))
if 0<U{goto a
}
V= *_i32(a,uint32(l0)+8)
W= *_i32(a,uint32(V))
X= *_i32(a,uint32(c)+56)
Y= *_i32(a,uint32(l0)+16)
if X+Y<=W{goto f
}
*_i32(a,uint32(l4))=8
a:m.G0=c- -64
return
e:base.Wasm_trap_unreachable()
for{}
b:return
f:k=b+ -16
v=0
Z= *_i32(a,uint32(k)+8)
if Z<=v{B=v
goto g
}
w= *_i32(a,uint32(k))
if w!=0{goto h
}
ab= *_i32(a,uint32(k)+4)
ac= *_i32(a,uint32(ab+0))
A=ac
i: *_i32(a,uint32(l2)+12)=A
B=1
g:if B==0{goto a
}
d=1
j:ad= *_i32(a,uint32(l2))
ae= *_i32(a,uint32(ad)+44)
m.T0[ae].(func(*base.Module,int32,int32,int32))(m,b+-40,l2,l4)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
ag= *_i32(a,uint32(l4))
if 0<ag{goto a
}
ah= *_i32(a,uint32(c)+40)
if ah!=1{goto k
}
e=b+ -40
ai= *_i32(a,uint32(e)+16)
if ai<=0{goto l
}
C= *_i32(a,uint32(e))
if C!=0{goto m
}
h= *_i32(a,uint32(l2)+4)
al= *_i32(a,uint32(e)+4)
E=0
o= *_i32(a,uint32(al+E))
if E<=o{goto n
}
an= *_i32(a,uint32(h)+12)
g=h
i=an+o&2147483647
c: *_i32(a,uint32(b+-44))=i
F= *_i32(a,uint32(e)+8)
if F!=0{goto o
}
ap= *_i32(a,uint32(e)+12)
aq= *_i32(a,uint32(ap+0))
I=aq
p: *_i32(a,uint32(l2)+12)=I
l:ar= *_i32(a,uint32(l2))
as= *_i32(a,uint32(ar)+16)
at=m.T0[as].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+-48,l4)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
av= *_i32(a,uint32(l0)+4)
aw= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(av+aw<<2))=at
ax= *_i32(a,uint32(l0)+12)
j=b+ -56
q= *_i32(a,uint32(c)+20)
*_i32(a,uint32(j))=q
if q==0{goto q
}
ay=Fn37997(m,q)
a=m.M
*_i32(a,uint32(j)+4)=ay
r:az= *_i32(a,uint32(l0)+16)
aG= *_i64(a,uint32(j))
*_i64(a,uint32(c))=aG
Fn34237(m,ax,c,az,l4)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
aB= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aB+1
r=b+ -16
s=0
if d<s{u=s
goto d
}
aC= *_i32(a,uint32(r)+8)
if aC<=d{u=s
goto d
}
J= *_i32(a,uint32(r))
if J!=0{goto s
}
aE= *_i32(a,uint32(r)+4)
aF= *_i32(a,uint32(aE+d<<2))
O=aF
t: *_i32(a,uint32(l2)+12)=O
u=1
d:if u!=0{d=d+1
goto j
}
goto a
h:l=int32(*_u16(a,uint32(w+0)))
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(x)+32)
if y<=l{goto u
}
z=l
v:A=z|1610612736
goto i
u:aa= *_i32(a,uint32(x)+28)
z=aa+(l-y)
goto v
k: *_i32(a,uint32(l4))=3
goto a
m:f= *_i32(a,uint32(l2)+4)
D= *_i32(a,uint32(f)+20)
n=int32(*_u16(a,uint32(C+0)))
if!(n<D){ak= *_i32(a,uint32(f)+12)
g=f
i=ak+n-D
goto c
}
aj= *_i32(a,uint32(f)+4)
g=f
i=aj+n
goto c
n:am= *_i32(a,uint32(h)+4)
g=h
i=am+o
goto c
o:p=int32(*_u16(a,uint32(F+0)))
G= *_i32(a,uint32(g)+32)
if G<=p{goto w
}
H=p
x:I=H|1610612736
goto p
w:ao= *_i32(a,uint32(g)+28)
H=ao+(p-G)
goto x
q: *_i32(a,uint32(j)+4)=0
goto r
s:t=int32(*_u16(a,uint32(J+d<<1)))
K= *_i32(a,uint32(l2)+4)
L= *_i32(a,uint32(K)+32)
if L<=t{goto y
}
N=t
z:O=N|1610612736
goto t
y:aD= *_i32(a,uint32(K)+28)
N=aD+(t-L)
goto z
}
func Fn32701(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,i,j,b,f,k,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,g,z,A,B,C,D,E,e,F,c,G int32
var d,H,I,J,K,L int64
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
b=j-48
m.G0=b
f= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(f))
l= *_i32(a,uint32(k)+8)
m.T0[l].(func(*base.Module,int32,int32,int32,int32))(m,f,l1,l2,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l3))
if 0<o{goto b
}
p= *_i32(a,uint32(l1))
q= *_i32(a,uint32(p)+16)
r=m.T0[q].(func(*base.Module,int32)int32)(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto e
}
f: *_i32(a,uint32(l2)+188)=l2+212
b:m.G0=b+48
return
d:base.Wasm_trap_unreachable()
for{}
a:return
g:x= *_i32(a,uint32(l1)+12)
if x==0{goto h
}
D=Fn32695(m,l2+96,l1,l0+4,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=0-D
c: *_i32(a,uint32(l2)+200)=l0
*_i32(a,uint32(l2)+196)=e
*_i32(a,uint32(l2)+188)=l2+192
F= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l1)+44)=F+e
c=b+8
d=0
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c))=d
G=1
*_u8(a,uint32(c)+36)=uint8(G)
H= *_i64(a,uint32(b)+37)
*_i64(a,uint32(l2)+125)=H
I= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l2)+120)=I
J= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l2)+112)=J
K= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l2)+104)=K
L= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2)+96)=L
goto b
e:t= *_i32(a,uint32(l1))
u= *_i32(a,uint32(t)+12)
v=m.T0[u].(func(*base.Module,int32)int32)(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto g
}
goto f
h:y=int32(*_u8(a,uint32(l0)+9))
if y!=1{goto i
}
g=l2+96
z= *_i32(a,uint32(g))
if z==3{A=int32(*_i16(a,uint32(g)+12))
B=int32(*_i8(a,uint32(l0)+8))
*_i32(a,uint32(l1)+40)=0-(A-B)
e=0
goto c
}
i:Fn32696(m,l2+96,l1,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=0
goto c
}
func Fn32827(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,w,x,y,b,i,z,n,j,A,B,C,o,D,E,p int32
var F,G,H,I,c,J,k,K,g,q,r,L,N,O,P,Q int32
var R,S,T,U,V,W,s,X,Y,t,Z,aa,ab,ac,d,ad int32
var l,ae,h,u,v,af,ag,ah,ai,aj,e int32
_,_,_,_=N,P,ag,ai
f=0
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
b=y-80
m.G0=b
i=1
z=int32(*_u8(a,uint32(l2)+4))
if z!=i{j=i
goto c
}
n= *_i32(a,uint32(l2)+68)
if n&64!=0{j=i
goto c
}
j=int32(uint32(n&128)>>7)
c:if j==0{goto e
}
R=int32(*_u8(a,uint32(l2)+140))
if R&1==0{e=f
goto a
}
S= *_i32(a,uint32(l0)+8)
if S==0{e=f
goto a
}
T= *_i32(a,uint32(l0)+4)
U=Fn32828(m,T,l2+72)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if U==0{e=f
goto a
}
W= *_i32(a,uint32(l1)+4)
s= *_i32(a,uint32(l0)+8)
X= *_i32(a,uint32(s))
Y= *_i32(a,uint32(X)+12)
t=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,s,l1,l2,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *_i32(a,uint32(l1)+4)
if W==aa{e=t
goto a
}
ab= *_i32(a,uint32(l0)+8)
ac= *_i32(a,uint32(ab)+32)
*_i32(a,uint32(b)+76)=ac
d=b+12
ad=8
*_u16(a,uint32(d)+4)=uint16(ad)
*_i32(a,uint32(d))=26254004
l= *_i32(a,uint32(b+76))
if l==0{goto f
}
h=Fn35766(m,l)
a=m.M
u=int32(*_u16(a,uint32(d)+4))
if h<=1023{goto g
}
*_i32(a,uint32(d)+8)=h
v=u| -32
h: *_i32(a,uint32(d)+16)=l
*_u16(a,uint32(d)+4)=uint16(v)
*_i32(a,uint32(d)+12)=h+1
i:af= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+4)=af
ag=Fn35529(m,l2+136,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
ai=Fn35521(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
e=t
a:m.G0=b+80
return e
d:base.Wasm_trap_unreachable()
for{}
e:A=int32(*_u8(a,uint32(l2)+76))
if A&1==0{e=f
goto a
}
B= *_i32(a,uint32(l0)+4)
if B==0{e=f
goto a
}
C= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(o))
E= *_i32(a,uint32(D)+12)
p=m.T0[E].(func(*base.Module,int32,int32,int32,int32)int32)(m,o,l1,l2,l3)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G= *_i32(a,uint32(l1)+4)
if C==G{e=p
goto a
}
H= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(H)+32)
*_i32(a,uint32(b)+76)=I
c=b+12
J=8
*_u16(a,uint32(c)+4)=uint16(J)
*_i32(a,uint32(c))=26254004
k= *_i32(a,uint32(b+76))
if k==0{goto j
}
g=Fn35766(m,k)
a=m.M
q=int32(*_u16(a,uint32(c)+4))
if g<=1023{goto k
}
*_i32(a,uint32(c)+8)=g
r=q| -32
l: *_i32(a,uint32(c)+16)=k
*_u16(a,uint32(c)+4)=uint16(r)
*_i32(a,uint32(c)+12)=g+1
m:L= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+8)=L
N=Fn35529(m,l2+72,c)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P=Fn35521(m,c)
a=m.M
Q=m.ExcPending
if Q==0{e=p
goto a
}
b:return 0
j:K=2
*_u16(a,uint32(c)+4)=uint16(K)
goto m
k:r=q&31|g<<5
goto l
f:ae=2
*_u16(a,uint32(d)+4)=uint16(ae)
goto i
g:v=u&31|h<<5
goto h
}
func Fn33509(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,b,v,w,f,g,x,h,i,j,e,y,z,A,B,C int32
var k,D,E,F,l,n,d,o,G,p,q,r,H,s,t,c int32
var I,J int32
_,_=D,I
u=m.G0
b=u+ -64
m.G0=b
v=2
*_u16(a,uint32(b)+4)=uint16(v)
*_i32(a,uint32(b))=26254004
if l2|l3<0{c=l2
goto a
}
w= *_i32(a,uint32(l1)+8)
f=int32(*_i16(a,uint32(l1)+4))
if f<0{goto d
}
g=f>>5
e:if g<l2{c=l2
goto a
}
x= *_i32(a,uint32(l0)+100)
h=int32(*_i16(a,uint32(l0)+96))
if h<0{goto f
}
i=h>>5
g:if i<l3{c=l2
goto a
}
j= *_i32(a,uint32(l0)+80)
if j==0{goto c
}
e=Fn15043(m,j,25862280,25838992,0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if e==0{goto c
}
if l4!=0{goto h
}
B=Fn31947(m,e,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
k=B
i:D=Fn35527(m,b,k)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
c:F= *_i32(a,uint32(b)+8)
l=int32(*_i16(a,uint32(b)+4))
if l<0{goto j
}
n=l>>5
k:if n<=0{c=l2
goto a
}
d=Fn33516(m,b,l0+92,l3)
a=m.M
o=Fn33516(m,b,l1,l2)
a=m.M
G= *_i32(a,uint32(b)+8)
p=int32(*_i16(a,uint32(b)+4))
if p<0{goto l
}
q=p>>5
m:r=Fn33516(m,b,l1,l2-q)
a=m.M
if base.B2i32(o==d)&base.B2i32(0<=o|d)!=0{c=l2
goto a
}
if r!=d{c=l2
goto a
}
if r|d<0{c=l2
goto a
}
H= *_i32(a,uint32(b)+8)
s=int32(*_i16(a,uint32(b)+4))
if s<0{goto n
}
t=s>>5
o:c=l2-t
a:I=Fn35521(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
m.G0=b- -64
return c
d:g=w
goto e
f:i=x
goto g
b:return 0
h:z=Fn31949(m,e,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
k=z
goto i
j:n=F
goto k
l:q=G
goto m
n:t=H
goto o
}
func Fn33876(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{a:=m.M
var o,p,q,r,s,b,t,u,v,w,e,f,x,y,z,A int32
var B int32
var g,i,j,k,l,n,c,d,h int64
o= *_i32(a,uint32(l3))
if 0<o{h=9223372036854775807
goto b
}
*_i32(a,uint32(l0)+260)=0
g:p= *_i32(a,uint32(l0)+272)
q=Fn33060(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+272)
b=Fn33061(m,s,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+272)
v=Fn33060(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b== -1{goto h
}
g=0
e= *_i32(a,uint32(l0)+276)
switch e{case 0:j=g
k=g
goto i
case 1:i=g
goto j
default:}
i=base.I64_extend_i32_u(b<<16&16711680)
j:j=base.I64_extend_i32_u(int32(uint32(b)>>8)&255)<<32
k=i
i:f=int32(uint32(b)>>16)
l=base.I64_extend_i32_u(f)
x=int32(*_u8(a,uint32(l0)+280))
if x==0{goto c
}
if f==0{goto c
}
y= *_i32(a,uint32(l0)+284)
if uint32(b)<uint32(y){goto k
}
c:if f!=0{goto d
}
z=int32(*_u8(a,uint32(l0)+281))
if z==0{goto d
}
c=0
e:if c==0{goto g
}
d=c
f:if l1!=0{goto l
}
m:if l2==0{h=d
goto b
}
*_i32(a,uint32(l2))=v
h=d
b:return h
a:return 0
h:d=9223372036854775807
goto f
d:B=0
*_u8(a,uint32(l0)+281)=uint8(B)
if 2<e{goto n
}
n=0
o:c=j|(l<<48|n)|k
goto e
k:A=1
*_u8(a,uint32(l0)+281)=uint8(A)
if 2<e{d=l
goto f
}
c=0
goto e
n:n=65535
goto o
l: *_i32(a,uint32(l1))=q
goto m
}
func Fn33888(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,f,u,v,b,g,c,h,d,e,i,j,k,l,n,o int32
var w,p,q,x,y,z,A,B,r,s,C int32
*_i32(a,uint32(l0)+1556)=l1
t= *_i32(a,uint32(l1)+1048)
f=t+32
*_i32(a,uint32(l0)+1540)=f
*_i32(a,uint32(l0)+1536)=l0
u= *_i32(a,uint32(l1))
v=int32(*_u16(a,uint32(u)+10))
if v==0{goto b
}
b= *_i32(a,uint32(l1)+8)
if b==0{goto b
}
g= *_i32(a,uint32(l1)+12)
if g<=0{goto b
}
c=b
h=f
d:d=8
e=int32(*_u16(a,uint32(c)))
if uint32((e-12593)&65535)<30{goto e
}
i=3
f:if uint32((e-4352)&65535)<95{goto g
}
j=i
h:if uint32((e-12645)&65535)<34{goto i
}
k=j
j:l=h+k
n=c+2
if uint32(n)<uint32(b+g<<1){c=n
h=l
goto d
}
*_i32(a,uint32(l0)+1540)=l
b: *_i64(a,uint32(l0)+1544)=0
o= *_i32(a,uint32(l1)+3120)
*_i32(a,uint32(l0)+1552)=o
w= *_i32(a,uint32(l2))
if 0<w{goto c
}
p= *_i32(a,uint32(l1)+3124)
if p==0{goto k
}
Fn33871(m,p,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l:r= *_i32(a,uint32(l0)+1540)
if r<97{goto c
}
s=Fn34278(m,r<<4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+1536)=s
if s!=0{goto c
}
m: *_i32(a,uint32(l2))=7
c:return l0
e:i=d
goto f
g:j=d
goto h
i:k=d
goto j
k:q=Fn34278(m,288)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if q!=0{goto n
}
*_i32(a,uint32(l1)+3124)=0
goto m
a:return 0
n:y= *_i32(a,uint32(l1)+3120)
z=Fn33870(m,q,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l1)+3124)=z
goto l
}
func Fn34232(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,l,t,B,C,J,i,u,v,w,am,K,L,N,O int32
var j,P,D,E,x,an,F,G,Q,H,b,k,ao,g,ap,aq int32
var ar,R,S,T,as,U,y,z,d,e,V,W,X,c,at,Y int32
var Z,f,au,av,aw,aa,ab,ac,ax,n,o,I,ad,ae,A,af int32
var h,ag,ay,ah,ai,aj,ak,p,al,q int32
r= *_i32(a,uint32(l0)+8)
if r==0{goto h
}
s=r+1
l=int32(uint32(l1)>>23)&256+l1
t=int32(*_u8(a,uint32(r)))
B= *_i32(a,uint32(l0)+12)
if 0<=B{goto i
}
if 16<=uint32(t){goto j
}
E=t
x=s
k:if E!=0{goto l
}
an=int32(*_u8(a,uint32(x)))
F=an
G=x+1
m:Q=F+1
if 5<=F{goto n
}
V=Q
W=G
o:X=V+1
c=W
p:at=int32(*_u8(a,uint32(c)))
if at==l{goto q
}
ae=c+2
A=int32(*_u8(a,uint32(c)+1))
if uint32(A)<162{h=ae
goto e
}
if uint32(A)<=215{h=c+3
goto e
}
if uint32(A)<=251{h=c+4
goto e
}
af=1
h=ae+int32(uint32(A)>>(uint(af)%32))&af+3
e:ag=X-1
if 2<ag{X=ag
c=h
goto p
}
ay=int32(*_u8(a,uint32(h)))
if ay==l{goto r
}
aj=0
*_i32(a,uint32(l0)+8)=aj
ak=aj
s:p=ak
c:return p
h:return 0
b:return q
f:al=0
*_i32(a,uint32(l0)+8)=al
q=al
goto b
i:if t!=l{goto f
}
*_i32(a,uint32(l0)+8)=s
C=1
*_i32(a,uint32(l0)+12)=B-C
if B!=0{q=C
goto b
}
J=int32(*_u8(a,uint32(s)))
if uint32(J)<32{q=C
goto b
}
return J&1^3
j:i=t
u=r
v=s
t:w=i&255
if uint32(w)<=31{goto u
}
if i&1!=0{goto f
}
if uint32(w)<162{j=v
goto g
}
if uint32(w)<=215{j=u+2
goto g
}
if uint32(w)<=251{j=u+3
goto g
}
O=1
j=v+int32(uint32(i)>>(uint(O)%32))&O+3
g:P=j+1
D=int32(*_u8(a,uint32(j)))
if 16<=uint32(D){i=D
u=j
v=P
goto t
}
E=D
x=P
goto k
u:am=int32(*_u8(a,uint32(v)))
if l!=am{goto f
}
K=u+2
*_i32(a,uint32(l0)+8)=K
*_i32(a,uint32(l0)+12)=i-17
L=1
if i&255!=16{q=L
goto b
}
N=int32(*_u8(a,uint32(K)))
if uint32(N)<32{q=L
goto b
}
return N&1^3
l:F=E
G=x
goto m
n:H=Q
b=G
v:k=int32(uint32(H)>>1)
ao=int32(*_u8(a,uint32(b)))
if l<ao{goto w
}
U=b+2
y=H-k
z=int32(*_u8(a,uint32(b)+1))
if uint32(z)<192{d=y
e=U
goto a
}
if uint32(z)<=239{d=y
e=b+3
goto a
}
if uint32(z)<=253{d=y
e=b+4
goto a
}
d=y
e=U+z&1+3
a:if 5<d{H=d
b=e
goto v
}
V=d
W=e
goto o
w:g=int32(*_u8(a,uint32(b)+1))
if uint32(g)<192{goto x
}
if uint32(g)<=239{goto y
}
if uint32(g)<=253{goto z
}
R=int32(*_u8(a,uint32(b)+4))
S=int32(*_u8(a,uint32(b)+3))
T=int32(*_u8(a,uint32(b)+2))
if g==254{d=k
e=b+5+(S<<8|T<<16|R)
goto a
}
as=int32(*_u8(a,uint32(b)+5))
d=k
e=b+6+(as|(S<<16|T<<24|R<<8))
goto a
x:d=k
e=b+2+g
goto a
y:ap=int32(*_u8(a,uint32(b)+2))
d=k
e=ap|g<<8+b-49149
goto a
z:aq=int32(*_u8(a,uint32(b)+3))
ar=int32(*_u8(a,uint32(b)+2))
d=k
e=aq|(g<<16|ar<<8)+b-15728636
goto a
q:Y=1
Z=c+Y
f=int32(*_u8(a,uint32(Z)))
if f&Y!=0{goto A
}
if uint32(f)<=161{goto B
}
if uint32(f)<=215{goto C
}
if uint32(f)<=251{goto D
}
aa=int32(*_u8(a,uint32(c)+4))
ab=int32(*_u8(a,uint32(c)+3))
ac=int32(*_u8(a,uint32(c)+2))
if f==252{goto E
}
ax=int32(*_u8(a,uint32(c)+5))
n=ax|(ab<<16|ac<<24|aa<<8)
o=c+6
d:I=n+o
ad=int32(*_u8(a,uint32(I)))
if uint32(ad)<32{goto F
}
*_i32(a,uint32(l0)+8)=I
p=ad&1^3
goto c
A: *_i32(a,uint32(l0)+8)=Z
p=2
goto c
B:n=int32(uint32(f)>>1)-16
o=c+2
goto d
C:au=int32(*_u8(a,uint32(c)+2))
n=au+f<<7-20736
o=c+3
goto d
D:av=int32(*_u8(a,uint32(c)+3))
aw=int32(*_u8(a,uint32(c)+2))
n=av|(f<<15+aw<<8)-7077888
o=c+4
goto d
E:n=ab<<8|ac<<16|aa
o=c+5
goto d
F: *_i32(a,uint32(l0)+8)=I
p=1
goto c
r:ah=1
*_i32(a,uint32(l0)+8)=h+ah
ai=int32(*_u8(a,uint32(h)+1))
if uint32(ai)<32{ak=ah
goto s
}
p=ai&1^3
goto c
}
func Fn35215(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var n,c,o,b,f,p,q,g,r,s,d,t,u,v,w,x int32
var y,h,e,z,i,A,B,j,C,D,k,E int32
var F,G,l int64
_,_=w,A
n=l5
c=0
o=m.G0
b=o-16
m.G0=b
*_i32(a,uint32(l0)+76)=c
f=40
*_i32(a,uint32(l0)+28)=f
*_i64(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+132)=c
*_i32(a,uint32(l0)+84)=f
*_u16(a,uint32(l0)+32)=uint16(c)
*_i32(a,uint32(l0)+188)=c
*_i32(a,uint32(l0)+140)=f
*_u16(a,uint32(l0)+88)=uint16(c)
*_u16(a,uint32(l0)+144)=uint16(c)
*_i32(a,uint32(l0)+24)=l0+33
*_i32(a,uint32(l0)+80)=l0+89
*_i32(a,uint32(l0)+136)=l0+145
if l1!=0{goto b
}
p=Fn34599(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=p
c: *_i32(a,uint32(l0))=g
if l2!=0{goto d
}
e:y=Fn37997(m,l3)
a=m.M
h=Fn37984(m,l3,47,y+1)
a=m.M
if h!=0{goto f
}
e=l3
g: *_i32(a,uint32(l0)+8)=e
z=Fn37997(m,e)
a=m.M
*_i32(a,uint32(l0)+20)=z
if e!=l3{goto h
}
j=l0
i:C= *_i32(a,uint32(j))
*_i32(a,uint32(l0)+4)=C
if l4!=0{goto j
}
k=9844351
*_i32(a,uint32(b))=k
E=Fn37997(m,k)
a=m.M
*_i32(a,uint32(b)+4)=E
G= *_i64(a,uint32(b))
l=G
k: *_u8(a,uint32(l0)+192)=uint8(n)
*_i64(a,uint32(l0)+12)=l
m.G0=b+16
return l0
b:g=l1
goto c
a:return 0
d:r=Fn34273(m,l0+136,47,l6)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=b+8
*_i32(a,uint32(d))=l2
if l2==0{goto l
}
t=Fn37997(m,l2)
a=m.M
*_i32(a,uint32(d)+4)=t
m:u= *_i32(a,uint32(d))
v= *_i32(a,uint32(d)+4)
w=Fn34270(m,r,u,v,l6)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto e
l: *_i32(a,uint32(d)+4)=0
goto m
f:e=h+1
goto g
h:i=l0+24
A=Fn34270(m,i,l3,e-l3,l6)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j=i
goto i
j: *_i32(a,uint32(b))=l4
if l4==0{goto n
}
D=Fn37997(m,l4)
a=m.M
*_i32(a,uint32(b)+4)=D
o:F= *_i64(a,uint32(b))
l=F
goto k
n: *_i32(a,uint32(b)+4)=0
goto o
}
func Fn35262(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,b,x,y,z,q,h,r,i,f,c,j,k,l,g,A int32
var s,B,C,D,n,d,e,t,E,o,u,p,v,F int32
w=m.G0
b=w-32
m.G0=b
*_i32(a,uint32(b)+20)=l1
x= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+16)=l1
y=m.T0[x].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
q= *_i32(a,uint32(l0))
h=y&2147483647
r= *_i32(a,uint32(l0)+28)
i=base.I32_rem_s(h^67108864,r)
f=i
c= -1
j=r
k=0
d:l=q+f*12
g= *_i32(a,uint32(l))
if h==g{goto e
}
if 0<=g{d=c
e=j
goto b
}
if c<0{goto f
}
n=c
g:if g== -2147483647{p=n
goto c
}
d=n
e=j
b:if k==0{goto h
}
o=k
i:u=base.I32_rem_s(f+o,e)
if u!=i{f=u
c=d
j=e
k=o
goto d
}
if 0<=d{p=d
goto c
}
if g!= -2147483647{goto j
}
p=i
c:v=q+p*12
k:F= *_i32(a,uint32(v))
m.G0=b+32
return int32(uint32(F^-1)>>31)
a:return 0
j:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(b)+28)=l1
A= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(l)+8)
*_i32(a,uint32(b)+8)=s
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+24)=s
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,b+12,b+8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{v=l
goto k
}
D= *_i32(a,uint32(l0)+28)
d=c
e=D
goto b
f:n=f
goto g
h:t=1
E=base.I32_rem_s(h,e-t)
o=E+t
goto i
}
func Fn35321(m*base.Module,l0 int32)int32{a:=m.M
var k,v,b,w,x,f,y,l,g,c,z,h,A,n,o,d int32
var B,p,i,q,r,j,C,s,t,u,D,e,E,F,G int32
var H int64
k=0
v=m.G0
b=v-96
m.G0=b
*_i32(a,uint32(b)+76)=k
if l0==k{goto e
}
f=l0
f:y=Fn37997(m,f)
a=m.M
l=0
*_i32(a,uint32(b)+72)=l
*_i32(a,uint32(b)+24)=40
*_i32(a,uint32(b)+20)=b+29
*_u16(a,uint32(b)+28)=uint16(l)
g=b+80
*_i32(a,uint32(g)+4)=b+20
*_i32(a,uint32(g))=25895284
*_i32(a,uint32(b)+92)=y
*_i32(a,uint32(b)+88)=f
H= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=H
c=0
Fn35303(m,b+8,g,c,c,c,c,b+76)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
h=9844351
A= *_i32(a,uint32(b)+76)
if 0<A{e=h
goto a
}
n= *_i32(a,uint32(b)+20)
o=9154801
d=26244980
g:B=Fn37990(m,n,o)
a=m.M
if B==0{goto h
}
p= *_i32(a,uint32(d))
i=d+4
if p!=0{o=p
d=i
goto g
}
q= *_i32(a,uint32(i))
if q==0{e=h
goto a
}
r=q
j=i
i:C=Fn37990(m,n,r)
a=m.M
if C==0{u=j
goto c
}
s=j+4
t= *_i32(a,uint32(s))
if t!=0{r=t
j=s
goto i
}
e=h
a:E=int32(*_u8(a,uint32(b)+28))
if E!=0{goto j
}
d:m.G0=b+96
return e
e:w=Fn34392(m)
a=m.M
x=m.ExcPending
if x==0{f=w
goto f
}
b:return 0
c:D= *_i32(a,uint32((u-26244976)<<14>>16<<2)+uint32(_consts[231]))
e=D
goto a
h:u=d-4
goto c
j:F= *_i32(a,uint32(b)+20)
Fn34280(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto d
goto d
}
func Fn35501(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,b,z,j,e,A,k,f,l,B,n,o,p,q,C,D int32
var E,g,c,F,r,s,t,G,H,h,I,i,d,J,u,v int32
var w,K,L,x,N,O,P,Q int32
_,_,_=C,N,P
y=m.G0
b=y-80
m.G0=b
z= *_i32(a,uint32(l1)+8)
j=int32(*_i16(a,uint32(l1)+4))
if j<0{goto b
}
e=j>>5
c:A= *_i32(a,uint32(l2)+8)
k=int32(*_i16(a,uint32(l2)+4))
if k<0{goto d
}
f=k>>5
e:l=e+f
*_i32(a,uint32(b+76))=l
if base.B2i32(f<0)^base.B2i32(l<e)!=0{goto f
}
n=2147483647
o= *_i32(a,uint32(b)+76)
if o!=n{goto g
}
q=n
h:C=Fn35505(m,b+12,q,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l1)+8)
g=int32(*_i16(a,uint32(l1)+4))
if g<0{goto i
}
c=g>>5
j:if c!=0{goto k
}
h=b+12
l:I= *_i32(a,uint32(l2)+8)
i=int32(*_i16(a,uint32(l2)+4))
if i<0{goto m
}
d=i>>5
n:if d!=0{goto o
}
x=h
p:N=Fn35514(m,l0,x)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn35521(m,b+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
q:m.G0=b+80
return
b:e=z
goto c
d:f=A
goto e
f:B=1
*_u16(a,uint32(l0)+4)=uint16(B)
*_i64(a,uint32(l0)+12)=0
*_i32(a,uint32(l0))=26254004
goto q
g:p=o+1
*_i32(a,uint32(b)+76)=p
q=p
goto h
a:return
i:c=E
goto j
k:F= *_i32(a,uint32(l1)+16)
if g&2!=0{goto r
}
r=F
s:s=0
if s<c{goto t
}
t=s
u:G=Fn35502(m,b+12,r,c&(c>>31),t)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
h=G
goto l
r:r=l1+6
goto s
t:t=c
goto u
m:d=I
goto n
o:J= *_i32(a,uint32(l2)+16)
if i&2!=0{goto v
}
u=J
w:v=0
if v<d{goto x
}
w=v
y:K=Fn35502(m,h,u,d&(d>>31),w)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
x=K
goto p
v:u=l2+6
goto w
x:w=d
goto y
}
func Fn35605(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,d,p,q,r,e,f,g,h,s,i,j,t,k,l int32
var u,v,b,w,c int32
if 55296<=uint32(l1){goto c
}
e=1
f=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[232])))
g=31
h=l1&g
s=int32(*_u16(a,uint32(f<<3+h<<(uint(e)%32))+uint32(_consts[232])))
if s&g==12{c=e
goto a
}
b=f<<2+h
b:w=int32(*_u16(a,uint32(b<<1)+uint32(_consts[232])))
c=int32(base.Ui32(int32(-323586))>>(uint(w)%32))
a:return c&1
d:if uint32(l1)<56320{goto e
}
i=0
f:j=int32(uint32(l1)>>4)&268435454+i
t=int32(*_u16(a,uint32(j)+uint32(_consts[232])))
k=31
l=l1&k
u=int32(*_u16(a,uint32(t<<3+l<<1)+uint32(_consts[232])))
if u&k==12{c=1
goto a
}
v=int32(*_u16(a,uint32(j)+uint32(_consts[232])))
b=v<<2+l
goto b
c:if uint32(l1)<65536{goto d
}
if uint32(l1)<=1114111{goto g
}
d=4756
h:p=int32(*_u16(a,uint32(d<<1)+uint32(_consts[232])))
if p&31==12{c=1
goto a
}
if 1114111<uint32(l1){b=4756
goto b
}
q=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[233])))
r=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+q<<1)+uint32(_consts[232])))
b=l1&31+r<<2
goto b
g:n=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[233])))
o=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+n<<1)+uint32(_consts[232])))
d=l1&31+o<<2
goto h
e:i=640
goto f
}
func Fn35704(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,C,l,b,D,E,n,o,p,q,r,F,G,s,t,u int32
var v,H,I,w,x,y,j,k,z,c,d,e,f,g,h int32
var A,B int64
i=0
C= *_i32(a,uint32(l2))
if i<C{goto c
}
l= *_i32(a,uint32(l1)+12)
b=l&268435455
switch int32(uint32(l)>>28)-2{case 0:goto d
default:case 2:goto e
case 3:goto f
}
B=0
*_i64(a,uint32(l0))=B
*_i32(a,uint32(l2))=17
*_i64(a,uint32(l0)+8)=B
*_i32(a,uint32(l0)+16)=0
return
c: *_i32(a,uint32(l0)+16)=0
A=0
*_i64(a,uint32(l0)+8)=A
*_i64(a,uint32(l0))=A
return
a: *_i32(a,uint32(l0)+16)=e
*_i32(a,uint32(l0)+12)=g
*_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(l0))=h
return
b:c=0
d=c
e=c
f=c
g=c
h=i
goto a
g:H= *_i32(a,uint32(l1)+4)
I= *_i32(a,uint32(H)+4)
w=2
x=I+b<<(uint(w)%32)
y=x+w
j=int32(*_u16(a,uint32(x)))
k=1
z=0
d=z
e=j
f=z
g=y+j<<(uint(k)%32)+(j^-1)&k<<(uint(k)%32)
h=y
goto a
e:if b==0{goto b
}
F= *_i32(a,uint32(l1)+4)
G= *_i32(a,uint32(F)+4)
s=2
t=G+b<<(uint(s)%32)
u=t+4
v= *_i32(a,uint32(t))
d=u
e=v
f=0
g=u+v<<(uint(s)%32)
h=i
goto a
f:D= *_i32(a,uint32(l1)+4)
E= *_i32(a,uint32(D)+8)
n=1
o=E+b<<(uint(n)%32)
p=o+2
q=int32(*_u16(a,uint32(o)))
r=0
d=r
e=q
f=p+q<<(uint(n)%32)
g=r
h=p
goto a
d:if b!=0{goto g
}
goto b
goto b
}
func Fn35740(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,j,k,l,v,c,n,o,h,p,d,q,e,r,s,i int32
var t,f,u,b int32
g=l1
if g<0{goto c
}
if g!=0{goto d
}
l= *_i32(a,uint32(l0)+8)
v=int32(*_i8(a,uint32(l0)+24))
if 0<=v{e=l
goto b
}
c=l
e:n= *_i32(a,uint32(l0)+4)
if c<=n{goto f
}
o=1
h=c-o
*_i32(a,uint32(l0)+8)=h
p= *_i32(a,uint32(l0))
d=int32(*_u16(a,uint32(p+h<<(uint(o)%32))))
if h<=n{b=d
goto a
}
if d&64512!=56320{b=d
goto a
}
q=int32(*_u16(a,uint32(p+c<<1-4)))
if q&64512!=55296{b=d
goto a
}
*_i32(a,uint32(l0)+8)=c-2
return d+q<<10-56613888
a:return b
b:r= *_i32(a,uint32(l0)+12)
if r<=e{goto g
}
s=1
i=e+s
*_i32(a,uint32(l0)+8)=i
t= *_i32(a,uint32(l0))
f=int32(*_u16(a,uint32(t+e<<(uint(s)%32))))
if f&64512!=55296{b=f
goto a
}
if r==i{b=f
goto a
}
u=int32(*_u16(a,uint32(t+i<<1)))
if u&64512!=56320{b=f
goto a
}
*_i32(a,uint32(l0)+8)=e+2
b=f<<10+u-56613888
goto a
c: *_u8(a,uint32(l0)+24)=uint8(g)
j= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+8)=j
c=j
goto e
d: *_u8(a,uint32(l0)+24)=uint8(g)
k= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+8)=k
e=k
goto b
f:return-1
g:return-1
}
func Fn35821(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,g,h,i,o,j,p,q,r int64
var b,z,A,B,C,D,s,t,c,E,d,e,f,F,u,G int32
var v,H,w,I,x,k,l,J,y,K,L int32
n=0
b=Fn35807(m,l0,l1,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if l2==0{goto b
}
A= *_i32(a,uint32(l3))
if 0<A{goto b
}
B= *_i32(a,uint32(b)+52)
C= *_i32(a,uint32(B)+20)
g=m.T0[C].(func(*base.Module,int32)int64)(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
s= *_i32(a,uint32(l1)+60)
t=base.I32_wrap_i64(g)
c=Fn34278(m,t<<1+2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if c==0{goto d
}
h=base.I64_extend32_s(g)
if h<=0{goto c
}
i=g&3
if 4<=uint64(h){goto e
}
p=n
f:x=base.I32_wrap_i64(p)<<1
k=x+c
l=s+x
q=i
g:J=int32(*_u16(a,uint32(l)))
*_u16(a,uint32(k))=uint16(J)
y=2
r=q-1
if r!=0{k=k+y
l=l+y
q=r
goto g
}
c: *_i32(a,uint32(b)+60)=c
K=0
*_u16(a,uint32(c+t<<1))=uint16(K)
L= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=L|32
b:return b
a:return 0
d: *_i32(a,uint32(l3))=7
return b
e:d=0
o=n
h:e=c+d
f=d+s
F=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(e))=uint16(F)
u=2
G=int32(*_u16(a,uint32(f+u)))
*_u16(a,uint32(e+u))=uint16(G)
v=4
H=int32(*_u16(a,uint32(f+v)))
*_u16(a,uint32(e+v))=uint16(H)
w=6
I=int32(*_u16(a,uint32(f+w)))
*_u16(a,uint32(e+w))=uint16(I)
j=o+4
if h-i!=j{d=d+8
o=j
goto h
}
if i==0{goto c
}
p=j
goto f
}
func Fn35926(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,o,b,c,p,j,q,e,r,s,k,f,d,g,t,u int32
var v,w,l,n,x,y,z,A,B,C,D,h int32
var E,F int64
i=0
o=m.G0
b=o-48
m.G0=b
c=Fn35964(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{h=i
goto c
}
j= *_i32(a,uint32(l0))
q= *_i32(a,uint32(j)+8)
e=q+1
*_i32(a,uint32(j)+8)=e
*_i32(a,uint32(l4))=e
*_i32(a,uint32(b)+40)=l1
*_i32(a,uint32(b)+36)=102
*_i32(a,uint32(b)+32)=e
r=Fn36067(m,c,8390838,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
if l2==0{goto d
}
k= *_i32(a,uint32(l2))
if k==0{goto d
}
f=l2+4
d=k
f:g= *_i32(a,uint32(d))
if g&128!=0{goto g
}
F= *_i64(a,uint32(d)+4)
*_i64(a,uint32(b)+4)=F
*_i32(a,uint32(b))=g
v=Fn36067(m,c,8390424,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l=v
h:if l== -1{goto b
}
n= *_i32(a,uint32(f))
if n!=0{f=f+4
d=n
goto f
}
d:x=Fn36067(m,c,8390471,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto b
}
z=Fn35917(m,l0,l3,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto e
}
B=Fn36067(m,c,8390571,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto b
}
h=c
c:m.G0=b+48
return h
a:return 0
e:Fn36070(m,c,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=i
goto c
b: *_i32(a,uint32(l0)+4)= -3
goto e
g:E= *_i64(a,uint32(d)+4)
*_i64(a,uint32(b)+20)=E
*_i32(a,uint32(b)+16)=g& -129
t=Fn36067(m,c,8390436,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
l=t
goto h
}
func Fn35942(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var V,b,W,X,Y,Z,aa,h,c,G,d,x,q,r,H,I int32
var J,j,f,k,ab,ac,y,K,L,z,ad,A,B,C,N,l int32
var n,o,s,ae,D,t,e,O,E,P,i,Q,F,u,v,R int32
var g,af,ag,S,w,ah,T,ai,aj,U,p int32
V=m.G0
b=V-48
m.G0=b
W=int32(*(*uint8)(unsafe.Add(a,_consts[234])))
if W&1!=0{goto n
}
o: *_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=164
Y=Fn36067(m,l0,8390840,b+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto e
}
if Y== -1{goto p
}
aa=int32(*_u8(a,uint32(l2)))
if aa!=0{goto q
}
r:T=0
ai=Fn36067(m,l0,8390471,T)
a=m.M
aj=m.ExcPending
if aj!=0{goto e
}
if ai== -1{goto s
}
U=T
t:p=U
d:m.G0=b+48
return p
n: *_i32(a,uint32(b)+36)=l2
*_i32(a,uint32(b)+32)=l1
Fn36001(m,1,9828895,b+32)
a=m.M
X=m.ExcPending
if X==0{goto o
}
e:return 0
p:p= -1
goto d
q:h=0
c=l2
G=l3
u:if h==0{k=G
goto g
}
d=c
v:x=int32(*_u8(a,uint32(d)))
if x!=92{goto w
}
q=0
r=int32(*_u8(a,uint32(d)+1))
if r==q{f=q
goto b
}
H=d+1
if uint32((r-48)&255)<10{goto h
}
switch r-40{case 0,1,2,52:j=H
goto c
default:f=q
case 25,26,27,28,29,30,57,58,59,60,61,62:goto h
}
b:if f!=0{k=f
goto g
}
p= -1
goto d
g:ab=int32(*_u8(a,uint32(k)))
if ab==0{goto x
}
ac=0
*_u8(a,uint32(k))=uint8(ac)
if h!=0{goto y
}
y=128
z:K=1
L=h+K
z=k+K
if h!=0{A=z
B=y
C=L
goto i
}
ad=int32(*_u8(a,uint32(c)))
if ad==0{S=1
w=z
goto j
}
A=z
B=y
C=L
i:N=0
l=N
n=N
A:o= -1
s=int32(*_u8(a,uint32(c+l)))
if s!=92{goto B
}
D=l+1
t=int32(*_u8(a,uint32(c+D)))
if t==0{g=o
goto a
}
e=base.I32_extend8_s(t)
O=e-48
if uint32(O)<10{E=O
goto k
}
if uint32(e-65)<=5{goto C
}
if e<87{goto l
}
if 5<uint32(e-97){goto l
}
E=e-87
k:P=l+2
i=int32(*_i8(a,uint32(c+P)))
Q=i-48
if uint32(Q)<10{F=Q
goto m
}
if uint32(i-65)<=5{goto D
}
if i<87{g=o
goto a
}
if uint32(i-103)<4294967290{g=o
goto a
}
F=i-87
m:u=F+E<<4
v=P
f: *_u8(a,uint32(c+n))=uint8(u)
R=1
l=v+R
n=n+R
goto A
E:f=0
goto b
c:d=j+1
goto v
w:switch x-40{case 0,1:goto E
case 2:f=d
goto b
default:}
if x!=0{j=d
goto c
}
f=d
goto b
h:I=d+2
J=int32(*_u8(a,uint32(d)+2))
if uint32((J-48)&255)<10{j=I
goto c
}
switch J&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:j=I
goto c
default:}
if r!=92{f=q
goto b
}
j=H
goto c
j:ah=int32(*_u8(a,uint32(w)))
if ah!=0{h=S
c=w
G=w
goto u
}
goto r
x:A=k
B=130
C=h
goto i
y:y=129
goto z
F:if g<=0{goto G
}
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=B
af=Fn36067(m,l0,8697706,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto e
}
if af== -1{p= -1
goto d
}
S=C
w=A
goto j
a:goto F
B:if uint32(s-40)<3{g=o
goto a
}
if s!=0{u=s
v=l
goto f
}
ae=0
*_u8(a,uint32(c+n))=uint8(ae)
g=n
goto a
l:if uint32(t-40)<3{goto H
}
if t!=92{g=o
goto a
}
u=e
v=D
goto f
C:E=e-55
goto k
D:F=i-55
goto m
H:u=e
v=D
goto f
G:p= -1
goto d
s:U= -1
goto t
}
func Fn36059(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,c,l,n,E,d,b,f,F,G,o,p,q,r,s,t int32
var g,h,i,u,v,w,x,j,y,z,H,A,B,C,e,k int32
var I int32
D=m.G0
c=D-16
m.G0=c
l= -1
n=Fn36056(m,l0,c+8)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if n== -1{k=l
goto c
}
d= *_i32(a,uint32(c)+12)
b= *_i32(a,uint32(c)+8)
f=d+b
*_i32(a,uint32(l0)+24)=f
F= *_i32(a,uint32(l0)+28)
if uint32(f)<uint32(F){goto d
}
o= -1
e: *_i32(a,uint32(l0)+8)=o
if 4<uint32(b){k=l
goto c
}
if l1==0{goto f
}
if b==0{goto g
}
p=1
q=int32(*_i8(a,uint32(d)))
if b==p{e=q
goto a
}
r=b-1
s=3
t=r&s
if uint32(s)<=uint32(b-2){goto h
}
w=q
x=p
i:j=x+d
y=w
z=t
j:H=int32(*_u8(a,uint32(j)))
A=H|y<<8
B=1
C=z-B
if C!=0{j=j+B
y=A
z=C
goto j
}
e=A
a: *_i32(a,uint32(l1))=e
k=n
c:m.G0=c+16
return k
f:Fn37790(m,9260645,9132116,309,8481539)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
b:return 0
d:G=int32(*_u8(a,uint32(f)))
o=G
goto e
g:e=0
goto a
h:g=0
k:h=g+4
if r&-4!=h{g=h
goto k
}
i= *_i32(a,uint32(h+d-3))
u=8
v=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(i,u)
if t==0{e=v
goto a
}
w=v
x=g+5
goto i
}
func Fn36161(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,b,J,v,g,K,w,h,x,y,L,z,i,A,B,C int32
var N,D,E,j,k,O,P,Q,R,S,l,n,F,d,G,o int32
var e,H,p,T,q,r,I,s,t,u,c,U,V int32
f=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
b=Fn38022(m,f)
a=m.M
if b==0{goto d
}
J=int32(*_u8(a,uint32(b-4)))
if J&3==0{goto d
}
if f==0{goto d
}
base.MemoryFill(m,b,int32(0),f)
d:if b==0{goto f
}
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b))=3
if l2!=0{goto g
}
g=0
h:K=int32(*_u8(a,uint32(l5)))
if K&1!=0{goto i
}
h=g
j:if l3!=0{goto k
}
y=h
l:if l0<=0{goto c
}
L= *_i32(a,uint32(l5)+52)
z=l0
i=l1
m:A= *_i32(a,uint32(i))
if L<A{goto e
}
B= *_i32(a,uint32(l5)+128)
if B!=0{goto n
}
C=l5- -64
o:N= *_i32(a,uint32(A<<3+C))
if N!=0{goto e
}
*_i32(a,uint32(b)+4)=y|64
p:if l0<=6{goto q
}
j=l0<<2
k=Fn38022(m,j)
a=m.M
if k==0{goto r
}
*_i32(a,uint32(b)+40)=k
if j==0{goto c
}
base.MemoryCopy(m,k,l1,j)
c:V= *_i32(a,uint32(l5)+132)
*_i32(a,uint32(l5)+132)=V+1
return b
f:return 0
g:v=32768
*_i32(a,uint32(b)+4)=v
g=v
goto h
i:w=g|2097152
*_i32(a,uint32(b)+4)=w
h=w
goto j
k: *_i32(a,uint32(b)+44)=l4
x=h|8192
*_i32(a,uint32(b)+4)=x
y=x
goto l
e:D=z-1
if D!=0{z=D
i=i+4
goto m
}
goto p
n:C=B
goto o
q:E=l0<<2
if E==0{goto c
}
base.MemoryCopy(m,b+16,l1,E)
goto c
r:O=m.G0
P=m.G4
if O-P<65536{goto s
}
Q=m.G0
m.G0=Q-32
if b==0{goto a
}
R= *_i32(a,uint32(b))
switch R{case 0:goto t
case 1:goto u
default:case 3:goto v
case 4:goto w
case 5:goto x
case 6:goto y
case 7,8:goto z
}
a:U=m.G0
m.G0=U+32
Fn38023(m,b)
a=m.M
return 0
s:base.Wasm_trap_unreachable()
for{}
b:Fn38023(m,c)
a=m.M
goto a
y:t= *_i32(a,uint32(b)+12)
if t!=0{goto A
}
B:u= *_i32(a,uint32(b)+32)
if u==0{goto a
}
Fn36136(m,u)
a=m.M
c=u
goto b
w:s= *_i32(a,uint32(b)+12)
if s==0{goto a
}
Fn36136(m,s)
a=m.M
c=s
goto b
v:I= *_i32(a,uint32(b)+40)
if I==0{goto a
}
c=I
goto b
x:p= *_i32(a,uint32(b)+12)
if p!=0{goto C
}
D:T= *_i32(a,uint32(b)+16)
if T!=3{goto a
}
q= *_i32(a,uint32(b)+20)
if q!=0{goto E
}
F:r= *_i32(a,uint32(b)+24)
if r==0{goto a
}
Fn36136(m,r)
a=m.M
c=r
goto b
u:e= *_i32(a,uint32(b)+48)
if e==0{goto a
}
H= *_i32(a,uint32(e))
if H==0{c=e
goto b
}
Fn38023(m,H)
a=m.M
c=e
goto b
z:n= *_i32(a,uint32(b)+12)
if n!=0{goto G
}
H:F= *_i32(a,uint32(b)+16)
if F==0{goto a
}
d=F
I:G= *_i32(a,uint32(d)+16)
o= *_i32(a,uint32(d)+12)
if o!=0{goto J
}
K:Fn38023(m,d)
a=m.M
if G!=0{d=G
goto I
}
goto a
t:S= *_i32(a,uint32(b)+48)
if S==0{goto a
}
l= *_i32(a,uint32(b)+12)
if l==0{goto a
}
if l!=b+24{c=l
goto b
}
goto a
G:Fn36136(m,n)
a=m.M
Fn38023(m,n)
a=m.M
goto H
J:Fn36136(m,o)
a=m.M
Fn38023(m,o)
a=m.M
goto K
C:Fn36136(m,p)
a=m.M
Fn38023(m,p)
a=m.M
goto D
E:Fn36136(m,q)
a=m.M
Fn38023(m,q)
a=m.M
goto F
A:Fn36136(m,t)
a=m.M
Fn38023(m,t)
a=m.M
goto B
}
func Fn36257(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,D,E,f,k,F,G,d,H,l,n,b,c,I,o,J int32
var p,K,q,L,r,N,s,O,t,P,u,Q,g,v,w,x int32
var y,z,h,i,A,R,j,B,e,S,T int32
C=m.G0
D=m.G4
if C-D<65536{goto b
}
E=m.G0
m.G0=E-32
f= *_i32(a,uint32(l1))
k=int32(*_i8(a,uint32(f)))
if 0<=k{goto c
}
G= *_i32(a,uint32(l0))
d=m.T0[G].(func(*base.Module,int32)int32)(m,f)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
if d<=0{e=d
goto a
}
l=d&7
if 8<=uint32(d){goto e
}
y=l2
z=f
f:h=y
i=z
A=l
g:R=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(h))=uint8(R)
j=1
B=A-j
if B!=0{h=h+j
i=i+j
A=B
goto g
}
e=d
a:S= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=S+e
T=m.G0
m.G0=T+32
return e
b:base.Wasm_trap_unreachable()
for{}
c:F=int32(*_u8(a,uint32(k)+uint32(_consts[235])))
*_u8(a,uint32(l2))=uint8(F)
e=1
goto a
d:return 0
e:n=d&2147483640
b=l2
c=f
h:I=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b))=uint8(I)
o=1
J=int32(*_u8(a,uint32(c+o)))
*_u8(a,uint32(b+o))=uint8(J)
p=2
K=int32(*_u8(a,uint32(c+p)))
*_u8(a,uint32(b+p))=uint8(K)
q=3
L=int32(*_u8(a,uint32(c+q)))
*_u8(a,uint32(b+q))=uint8(L)
r=4
N=int32(*_u8(a,uint32(c+r)))
*_u8(a,uint32(b+r))=uint8(N)
s=5
O=int32(*_u8(a,uint32(c+s)))
*_u8(a,uint32(b+s))=uint8(O)
t=6
P=int32(*_u8(a,uint32(c+t)))
*_u8(a,uint32(b+t))=uint8(P)
u=7
Q=int32(*_u8(a,uint32(c+u)))
*_u8(a,uint32(b+u))=uint8(Q)
g=8
v=c+g
w=b+g
x=n-g
if x!=0{n=x
b=w
c=v
goto h
}
if l==0{e=d
goto a
}
y=w
z=v
goto f
}
func Fn36333(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,D,E,f,k,F,G,d,H,l,b,c,n,I,o,J int32
var p,K,q,L,r,N,s,O,t,P,u,Q,g,v,w,x int32
var y,z,h,i,A,R,j,B,e,S,T int32
C=m.G0
D=m.G4
if C-D<65536{goto b
}
E=m.G0
m.G0=E-32
f= *_i32(a,uint32(l1))
k=int32(*_i8(a,uint32(f)))
if 0<=k{goto c
}
G= *(*int32)(unsafe.Add(a,_consts[236]))
d=m.T0[G].(func(*base.Module,int32)int32)(m,f)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
if d<=0{e=d
goto a
}
l=d&7
if 8<=uint32(d){goto e
}
y=f
z=l3
f:h=y
i=z
A=l
g:R=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(i))=uint8(R)
j=1
B=A-j
if B!=0{h=h+j
i=i+j
A=B
goto g
}
e=d
a:S= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=S+e
T=m.G0
m.G0=T+32
return e
b:base.Wasm_trap_unreachable()
for{}
c:F=int32(*_u8(a,uint32(k)+uint32(_consts[235])))
*_u8(a,uint32(l3))=uint8(F)
e=1
goto a
d:return 0
e:b=f
c=l3
n=d&2147483640
h:I=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(c))=uint8(I)
o=1
J=int32(*_u8(a,uint32(b+o)))
*_u8(a,uint32(c+o))=uint8(J)
p=2
K=int32(*_u8(a,uint32(b+p)))
*_u8(a,uint32(c+p))=uint8(K)
q=3
L=int32(*_u8(a,uint32(b+q)))
*_u8(a,uint32(c+q))=uint8(L)
r=4
N=int32(*_u8(a,uint32(b+r)))
*_u8(a,uint32(c+r))=uint8(N)
s=5
O=int32(*_u8(a,uint32(b+s)))
*_u8(a,uint32(c+s))=uint8(O)
t=6
P=int32(*_u8(a,uint32(b+t)))
*_u8(a,uint32(c+t))=uint8(P)
u=7
Q=int32(*_u8(a,uint32(b+u)))
*_u8(a,uint32(c+u))=uint8(Q)
g=8
v=b+g
w=c+g
x=n-g
if x!=0{b=v
c=w
n=x
goto h
}
if l==0{e=d
goto a
}
y=v
z=w
goto f
}
func Fn36344(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,D,E,f,k,F,G,d,H,l,b,c,n,I,o,J int32
var p,K,q,L,r,N,s,O,t,P,u,Q,g,v,w,x int32
var y,z,h,i,A,R,j,B,e,S,T int32
C=m.G0
D=m.G4
if C-D<65536{goto b
}
E=m.G0
m.G0=E-32
f= *_i32(a,uint32(l1))
k=int32(*_i8(a,uint32(f)))
if 0<=k{goto c
}
G= *(*int32)(unsafe.Add(a,_consts[237]))
d=m.T0[G].(func(*base.Module,int32)int32)(m,f)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
if d<=0{e=d
goto a
}
l=d&7
if 8<=uint32(d){goto e
}
y=f
z=l3
f:h=y
i=z
A=l
g:R=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(i))=uint8(R)
j=1
B=A-j
if B!=0{h=h+j
i=i+j
A=B
goto g
}
e=d
a:S= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=S+e
T=m.G0
m.G0=T+32
return e
b:base.Wasm_trap_unreachable()
for{}
c:F=int32(*_u8(a,uint32(k)+uint32(_consts[235])))
*_u8(a,uint32(l3))=uint8(F)
e=1
goto a
d:return 0
e:b=f
c=l3
n=d&2147483640
h:I=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(c))=uint8(I)
o=1
J=int32(*_u8(a,uint32(b+o)))
*_u8(a,uint32(c+o))=uint8(J)
p=2
K=int32(*_u8(a,uint32(b+p)))
*_u8(a,uint32(c+p))=uint8(K)
q=3
L=int32(*_u8(a,uint32(b+q)))
*_u8(a,uint32(c+q))=uint8(L)
r=4
N=int32(*_u8(a,uint32(b+r)))
*_u8(a,uint32(c+r))=uint8(N)
s=5
O=int32(*_u8(a,uint32(b+s)))
*_u8(a,uint32(c+s))=uint8(O)
t=6
P=int32(*_u8(a,uint32(b+t)))
*_u8(a,uint32(c+t))=uint8(P)
u=7
Q=int32(*_u8(a,uint32(b+u)))
*_u8(a,uint32(c+u))=uint8(Q)
g=8
v=b+g
w=c+g
x=n-g
if x!=0{b=v
c=w
n=x
goto h
}
if l==0{e=d
goto a
}
y=v
z=w
goto f
}
func Fn36636(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,t,d,u,v,w,x,y,g,j,k,z,A,b,B,l int32
var n,C,D,E,o,F,G,e,H,I,J,K,p,L,N,q int32
var O,r,P,h,i,Q,R,S,s,T,c int32
f=0
t=m.G0
d=t-16
m.G0=d
u=Fn36637(m,l0,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{c=f
goto b
}
if l1==0{goto e
}
x= *_i32(a,uint32(l0)+276)
if x!=0{goto f
}
g= *_i32(a,uint32(l0)+328)
if g==0{goto g
}
A= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l0)+328)=A
b=g
h: *_i64(a,uint32(b)+4)=0
B=81
l= *_i32(a,uint32(l0)+820)
n=l+5
C=Fn36699(m,n,l0)
a=m.M
if C!=0{goto i
}
D= *_i32(a,uint32(l0)+812)
E= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(D+E))=uint8(B)
*_i32(a,uint32(l0)+828)=n
*_i32(a,uint32(l0)+824)=l+1
o=0
j:if o<0{goto c
}
F= *_i32(a,uint32(l0)+828)
G=Fn37997(m,l1)
a=m.M
e=G+1
H=Fn36699(m,F+e,l0)
a=m.M
if H!=0{goto k
}
if e!=0{goto l
}
m:K= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=K+e
p=0
n:if p<0{goto c
}
L=Fn36709(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto o
}
c:q= *_i32(a,uint32(b)+4)
if q!=0{goto p
}
q:O= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(b)+8)=O
r: *_i32(a,uint32(l0)+328)=b
c=0
b:m.G0=d+16
return c
a:return 0
e:Fn36713(m,l0,8657358,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=f
goto b
f: *_i32(a,uint32(d))=8404636
Fn36713(m,l0,8971691,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=f
goto b
g:j=Fn38022(m,12)
a=m.M
if j!=0{b=j
goto h
}
k=0
Fn36713(m,l0,8402340,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=k
goto b
o:r=0
*_i32(a,uint32(b))=r
P=Fn37997(m,l1)
a=m.M
h=P+1
i=Fn38022(m,h)
a=m.M
if i==r{goto d
}
if h==0{goto d
}
base.MemoryCopy(m,i,l1,h)
d: *_i32(a,uint32(b)+4)=i
Q=Fn36714(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if 0<=Q{goto s
}
s= *_i32(a,uint32(b)+4)
if s!=0{goto t
}
u:T= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(b)+8)=T
goto r
i:o= -1
goto j
k:p= -1
goto n
l:I= *_i32(a,uint32(l0)+812)
J= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,I+J,l1,e)
goto m
p:Fn38023(m,q)
a=m.M
*_i32(a,uint32(b)+4)=0
goto q
s:Fn36638(m,l0,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=1
goto b
t:Fn38023(m,s)
a=m.M
*_i32(a,uint32(b)+4)=0
goto u
}
func Fn36721(m*base.Module,l0 int32)int32{a:=m.M
var E,h,k,F,G,d,q,r,i,s,f,H,t,I,l,u int32
var J,n,c,v,K,L,N,w,x,j,y,g,O,z,P,o int32
var A,Q,R,b,B,S,T,p,U,C,V,W,X,D,e int32
_,_=U,W
E=m.G0
h=E-16
m.G0=h
k= -1
F=Fn36704(m,h+12,4,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{e=k
goto b
}
d=l0+900
q= -1
r= *_i32(a,uint32(l0)+808)
i= *_i32(a,uint32(l0)+804)
if r<=i{l=q
goto c
}
s= *_i32(a,uint32(l0)+792)
f=0
f:H=int32(*_u8(a,uint32(f+(s+i))))
if H!=0{goto g
}
Fn36742(m,d)
a=m.M
I= *_i32(a,uint32(l0)+804)
Fn36747(m,d,s+I,f)
a=m.M
*_i32(a,uint32(l0)+804)=f+i+1
l=0
c:if l!=0{e=k
goto b
}
u= *_i32(a,uint32(d))
J=Fn37997(m,u)
a=m.M
n=J+1
c=Fn38022(m,n)
a=m.M
if c==0{goto d
}
if n==0{goto d
}
base.MemoryCopy(m,c,u,n)
d:if c==0{goto h
}
w= -1
x= *_i32(a,uint32(l0)+808)
j= *_i32(a,uint32(l0)+804)
if x<=j{o=w
goto e
}
y= *_i32(a,uint32(l0)+792)
g=0
i:O=int32(*_u8(a,uint32(g+(y+j))))
if O!=0{goto j
}
Fn36742(m,d)
a=m.M
P= *_i32(a,uint32(l0)+804)
Fn36747(m,d,y+P,g)
a=m.M
*_i32(a,uint32(l0)+804)=g+j+1
o=0
e:if o!=0{goto k
}
A=Fn37997(m,c)
a=m.M
Q= *_i32(a,uint32(d))
R=Fn37997(m,Q)
a=m.M
b=Fn38022(m,A+R+18)
a=m.M
if b==0{goto l
}
p=b+16
*_i32(a,uint32(b))=p
U=Fn37985(m,p,c)
a=m.M
C=p+A+1
*_i32(a,uint32(b)+8)=C
V= *_i32(a,uint32(l0)+900)
W=Fn37985(m,C,V)
a=m.M
*_i32(a,uint32(b)+12)=0
X= *_i32(a,uint32(h)+12)
*_i32(a,uint32(b)+4)=X
D= *_i32(a,uint32(l0)+300)
if D!=0{goto m
}
*_i32(a,uint32(l0)+296)=b
n: *_i32(a,uint32(l0)+300)=b
Fn38023(m,c)
a=m.M
e=0
b:m.G0=h+16
return e
a:return 0
g:t=f+1
if r-i!=t{f=t
goto f
}
l=q
goto c
h:v=0
Fn36713(m,l0,8402340,v)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn36633(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+260)=2
Fn36594(m,l0,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+256)=1
e=v
goto b
j:z=g+1
if x-j!=z{g=z
goto i
}
o=w
goto e
k:Fn38023(m,c)
a=m.M
e=k
goto b
l:Fn38023(m,c)
a=m.M
B=0
Fn36713(m,l0,8402340,B)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn36725(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=B
goto b
m: *_i32(a,uint32(D)+12)=b
goto n
}
func Fn36771(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,j,c,f,o,d,i,p,q,r,s,e,b,g,k,l int32
var t,u,v,n,w int32
if 0<l1{goto b
}
l=l2
c:return l-l2
a:if l3!=0{goto d
}
e:return-1
f:if l3<b-l2+4{goto a
}
t=int32(*_u8(a,uint32(int32(uint32(e)>>18))+uint32(_consts[238])))
*_u8(a,uint32(b))=uint8(t)
u=int32(*_u8(a,uint32(int32(uint32(e)>>12)&63)+uint32(_consts[238])))
*_u8(a,uint32(b)+1)=uint8(u)
if g==0{goto g
}
n=61
h:w=61
*_u8(a,uint32(b)+3)=uint8(w)
*_u8(a,uint32(b)+2)=uint8(n)
return b+4-l2
b:h=l0
j=0
c=l2
f=2
i:o=int32(*_u8(a,uint32(h)))
d=int32(int64(o<<(uint(f<<3)%32))|int64(j))
if 0<f{goto j
}
if l3<c+(4-l2){goto a
}
i=63
p=int32(*_u8(a,uint32(d&i)+uint32(_consts[238])))
*_u8(a,uint32(c)+3)=uint8(p)
q=int32(*_u8(a,uint32(int32(uint32(d)>>18))+uint32(_consts[238])))
*_u8(a,uint32(c))=uint8(q)
r=int32(*_u8(a,uint32(int32(uint32(d)>>6)&i)+uint32(_consts[238])))
*_u8(a,uint32(c)+2)=uint8(r)
s=int32(*_u8(a,uint32(int32(uint32(d)>>12)&i)+uint32(_consts[238])))
*_u8(a,uint32(c)+1)=uint8(s)
e=0
b=c+4
g=2
k:k=h+1
if uint32(k)<uint32(l0+l1){h=k
j=e
c=b
f=g
goto i
}
if g!=2{goto f
}
l=b
goto c
j:e=d
b=c
g=f-1
goto k
g:v=int32(*_u8(a,uint32(int32(uint32(e)>>6)&63)+uint32(_consts[238])))
n=v
goto h
d:base.MemoryFill(m,l2,int32(0),l3)
goto e
}
func Fn37345(m*base.Module,l0 int32,l1 int32){a:=m.M
var Y,Z,aa,k,x,ab,i,ac,b,ad,ae,y,af,ag,ah,g int32
var ai,f,z,A,B,C,D,E,l,F,G,n,H,I,o,J int32
var K,L,N,p,q,r,s,O,P,t,Q,R,S,d,T,u int32
var U,aj,ak,al,am,an,ao,V,v,w,W,ap,e,aq,j,ar int32
var as,at,au,av,aw,ax,ay,az,aA,X,aB,aC,aD,c,aE,aF int32
var aG int32
var h int64
Y=m.G0
Z=m.G4
if Y-Z<65536{goto j
}
aa=m.G0
m.G0=aa-32
k=0
if l0==k{i=k
goto f
}
x= *_i32(a,uint32(l0)+12)
if x==0{i=k
goto f
}
ab= *_i32(a,uint32(x)+100)
i=ab
f:if l1!=1{goto k
}
b=Fn16150(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+8)
if b!=0{goto l
}
y=1
m:if y!=0{goto n
}
ag= *_i32(a,uint32(l0)+12)
ah= *_i32(a,uint32(ag)+108)
g=Fn37166(m,i,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f=0
if g==f{e=f
goto b
}
if b==0{e=f
goto b
}
z= *_i32(a,uint32(g)+4)
if z==0{e=f
goto b
}
A= *_i32(a,uint32(g)+16)
B=base.I32_rotl(A,int32(15))
C=A^15104
D=int32(*_u8(a,uint32(b)))
if D!=0{goto o
}
o=C
J=B
p:K= *_i32(a,uint32(g))
L=o*81
N=7
p=5
q=base.I32_rotl(L+base.I32_rotl(J+o*9,N)*p,N)*p
r=q^L+base.I32_rotl(q,int32(14))
s=r^q+base.I32_rotl(r,int32(26))
O=s^r+base.I32_rotl(s,p)
P=O^s+base.I32_rotl(O,int32(24))
t=z-1
Q=P&t
R=K+Q*20
S= *_i32(a,uint32(R))
if S==0{e=f
goto b
}
d=R
T=S
u=0
q:if T!=P|-2147483648{goto d
}
U= *_i32(a,uint32(d)+4)
aj= *_i32(a,uint32(g)+12)
if aj==0{goto e
}
if b!=U{goto e
}
ak= *_i32(a,uint32(d)+8)
if ak!=0{goto e
}
al= *_i32(a,uint32(d)+12)
if al==0{goto g
}
e:am=Fn37990(m,U,b)
a=m.M
if am!=0{goto d
}
an= *_i32(a,uint32(d)+8)
if an!=0{goto d
}
ao= *_i32(a,uint32(d)+12)
if ao==0{goto g
}
d:V=u+(Q+1)
if V&t!=0{goto r
}
v=K
s:w= *_i32(a,uint32(v))
if w==0{e=f
goto b
}
W=u+1
if uint32(W)<=uint32((V-w)&t){d=v
T=w
u=W
goto q
}
e=f
b:if e!=0{X=e
goto h
}
aq= *_i32(a,uint32(i)+88)
j=Fn16239(m,aq,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if j==0{goto t
}
av=Fn15172(m,g,b,j)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if 0<=av{X=j
goto h
}
Fn16141(m,j)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[ay].(func(*base.Module,int32))(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn16139(m,l0,15)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
c:aG=m.G0
m.G0=aG+32
return
j:base.Wasm_trap_unreachable()
for{}
i:goto c
k:Fn16139(m,l0,12)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if l0==0{goto i
}
*_i32(a,uint32(l0)+8)=12
goto c
a:return
l:y=ae
goto m
n:Fn16139(m,l0,11)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto c
h:aB= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[aB].(func(*base.Module,int32))(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *(*int32)(unsafe.Add(a,_consts[149]))
c=m.T0[aD].(func(*base.Module,int32)int32)(m,48)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if c!=0{goto u
}
v:Fn16145(m,l0,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto i
o:E=D
l=b+1
F=C
G=B
w:n=(F+E&255)*9
H=base.I32_rotl(n+G,int32(7))*5
I=int32(*_u8(a,uint32(l)))
if I!=0{E=I
l=l+1
F=n
G=H
goto w
}
o=n
J=H
goto p
x:ap= *_i32(a,uint32(d)+16)
e=ap
goto b
g:goto x
r:v=d+20
goto s
t:as= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[as].(func(*base.Module,int32))(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn16139(m,l0,7)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l0)+8)=7
goto c
u:h=0
*_i64(a,uint32(c)+24)=h
*_i64(a,uint32(c))=h
*_i64(a,uint32(c)+40)=h
*_i64(a,uint32(c)+32)=h
*_i64(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=h
*_i32(a,uint32(c)+28)=X
*_i32(a,uint32(c))=8
goto v
}
func Fn37451(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,d,o,C,i,D,E,F,G,p,H,e,I,f,J int32
var q,K,c,r,L,j,N,O,P,Q,s int32
var R,t,u,k,g,S,v,w,T,x,U,V,W,X,Y,Z int64
var y,z,l,h,aa,A,B,ab int64
_=I
n=0
b=Fn37452(m,n,0,l1)
a=m.M
if b==n{goto a
}
d=Fn38022(m,56)
a=m.M
if d==0{goto c
}
p=0
*_i32(a,uint32(d)+52)=p
*_i32(a,uint32(d)+48)=b
H=m.G0
e=H-16
m.G0=e
*_i64(a,uint32(e)+8)=0
x=1000000000
I=Fn37745(m,p,x,e+8)
a=m.M
U= *_i64(a,uint32(e)+8)
V=base.I64_div_u_s(U,x)
m.G0=e+16
*_i64(a,uint32(d)+16)=V
f=d+24
if l0!=0{goto d
}
J=1
*_u8(a,uint32(f)+8)=uint8(J)
*_i64(a,uint32(f))=0
e: *_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
q=Fn37480(m,23625,d,l1)
a=m.M
K=m.ExcPending
if K!=0{goto f
}
if q!=0{s=q
goto g
}
c= *_i32(a,uint32(d)+48)
if c!=0{goto h
}
i:Fn38023(m,d)
a=m.M
a:s=0
g:return s
c:if l1!=0{goto j
}
k:o= *_i32(a,uint32(b)+40)
if o==0{goto l
}
*_i32(a,uint32(o)+40)=0
C= *_i32(a,uint32(b)+40)
*_i64(a,uint32(C)+32)=0
t= *_i64(a,uint32(b)+24)
u= *_i64(a,uint32(b)+32)
if uint64(u)<uint64(t){goto m
}
k=u
n: *_i64(a,uint32(b)+24)=k
g=k
o:S= *_i64(a,uint32(b)+8)
if uint64(g)<uint64(S){goto p
}
q:F= *_i32(a,uint32(b))
Fn38023(m,F)
a=m.M
G= *_i32(a,uint32(b)+4)
Fn38023(m,G)
a=m.M
Fn38023(m,b)
a=m.M
goto a
j: *_i32(a,uint32(l1)+4)=0
*_i32(a,uint32(l1))=14
goto k
l:R= *_i64(a,uint32(b)+24)
g=R
goto o
m:k=t
goto n
p:i=base.I32_wrap_i64(g)<<4
v=g
r:D= *_i32(a,uint32(b))
E= *_i32(a,uint32(D+i))
Fn38023(m,E)
a=m.M
w=v+1
T= *_i64(a,uint32(b)+8)
if uint64(w)<uint64(T){i=i+16
v=w
goto r
}
goto q
d:W= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(f)+16)=W
X= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(f)+8)=X
Y= *_i64(a,uint32(l0))
*_i64(a,uint32(f))=Y
goto e
f:return 0
h:r= *_i32(a,uint32(c)+40)
if r==0{goto s
}
*_i32(a,uint32(r)+40)=0
L= *_i32(a,uint32(c)+40)
*_i64(a,uint32(L)+32)=0
y= *_i64(a,uint32(c)+24)
z= *_i64(a,uint32(c)+32)
if uint64(z)<uint64(y){goto t
}
l=z
u: *_i64(a,uint32(c)+24)=l
h=l
v:aa= *_i64(a,uint32(c)+8)
if uint64(h)<uint64(aa){goto w
}
b:P= *_i32(a,uint32(c))
Fn38023(m,P)
a=m.M
Q= *_i32(a,uint32(c)+4)
Fn38023(m,Q)
a=m.M
Fn38023(m,c)
a=m.M
goto i
s:Z= *_i64(a,uint32(c)+24)
h=Z
goto v
t:l=y
goto u
w:A=h
j=base.I32_wrap_i64(h)<<4
x:N= *_i32(a,uint32(c))
O= *_i32(a,uint32(N+j))
Fn38023(m,O)
a=m.M
B=A+1
ab= *_i64(a,uint32(c)+8)
if uint64(B)<uint64(ab){A=B
j=j+16
goto x
}
goto b
goto b
}
func Fn37797(m*base.Module){a:=m.M
var b,c,d int32
b=28255056
*(*int32)(unsafe.Add(a,_consts[239]))=b
*(*int32)(unsafe.Add(a,_consts[240]))=0
c=8388608
*(*int32)(unsafe.Add(a,_consts[241]))=c
*(*int32)(unsafe.Add(a,_consts[242]))=c
d= *(*int32)(unsafe.Add(a,_consts[243]))
*(*int32)(unsafe.Add(a,_consts[244]))=d
*(*int32)(unsafe.Add(a,_consts[245]))=c
*(*int32)(unsafe.Add(a,_consts[246]))=b
*(*int32)(unsafe.Add(a,_consts[247]))=b
return
}
func Fn37883(m*base.Module,l0 float32)float32{var e,c,i,j,k,a,l,n,f,o,g,h,p float32
var b,d int32
e=float32(0)
b=base.I32_reinterpret_f32(l0)
if b<=1054086095{goto d
}
if uint32(b)<=2139095039{goto a
}
return l0
b:return p
c:f=base.F32_div(a,base.F32_add(a,float32(2)))
o=base.F32_mul(a,base.F32_mul(a,float32(0.5)))
g=base.F32_mul(f,f)
h=base.F32_mul(g,g)
p=base.F32_add(base.F32_mul(l,float32(0.6931381)),base.F32_add(a,base.F32_sub(base.F32_add(base.F32_mul(f,base.F32_add(o,base.F32_add(base.F32_mul(g,base.F32_add(base.F32_mul(h,float32(0.28498787)),float32(0.6666666))),base.F32_mul(h,base.F32_add(base.F32_mul(h,float32(0.24279079)),float32(0.40000972)))))),n),o)))
goto b
a:c=base.F32_add(l0,float32(1))
d=base.I32_reinterpret_f32(c)+4913933
if uint32(d)<=1275068415{goto e
}
j=e
f:k=base.F32_convert_i32_s(int32(uint32(d)>>23)-127)
a=base.F32_add(base.F32_reinterpret_i32(d&8388607+1060439283),float32(-1))
l=k
n=base.F32_add(base.F32_mul(k,float32(9.058001e-06)),j)
goto c
d:if 3212836864<=uint32(b){goto g
}
if uint32(b<<1)<1728053248{goto h
}
if 3197498906<=uint32(b){goto a
}
a=l0
l=e
n=e
goto c
g:if base.F32_eq(l0,float32(-1))!=0{p=math.Float32frombits(uint32(0xff800000))
goto b
}
return base.F32_div(base.F32_sub(l0,l0),float32(0))
h:return l0
e:if 1082130431<uint32(d){goto i
}
i=base.F32_sub(l0,base.F32_add(c,float32(-1)))
j:j=base.F32_div(i,c)
goto f
i:i=base.F32_add(base.F32_sub(l0,c),float32(1))
goto j
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
