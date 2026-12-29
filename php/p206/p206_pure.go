//go:build !arm64 && !amd64

package p206
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p205"
"unsafe"
)
func Fn336(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var d,c int64
var b,u,e,v,i,j,k,w,x,y,l,z,A,B,C,D int32
var n,f,E,F,G,o,p,H,q,I,J,K,L,r,g,N int32
var O,h,s,P,Q,R,t,S,T,U,V,W,X int32
d=0
*_i32(a,uint32(l1))=1
b= *_i32(a,uint32(l0))
u=int32(*_u8(a,uint32(b)))
if uint32((u-48)&255)<=10{goto c
}
j=b
d:switch j+(b^ -1){case 0,1:goto e
case 2,3:goto f
case 4:goto g
case 5:goto h
default:c=d
case 7:goto i
}
b:return c
i:Q=int32(*_u8(a,uint32(b)+2))
if Q!=58{c=d
goto b
}
R=int32(*_u8(a,uint32(b)+5))
if R!=58{c=d
goto b
}
t=0
*_i32(a,uint32(l1))=t
S=Fn37981(m,b,t,10)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn37981(m,b+3,0,10)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn37981(m,b+6,0,10)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=base.I64_extend_i32_s(U*60+S*3600+W)
goto b
h:r=0
*_i32(a,uint32(l1))=r
g=Fn37981(m,b,r,10)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=base.I32_div_s(g,int32(10000))
h=100
s=base.I32_div_s(g,h)
P=base.I32_rem_s(s,h)
return base.I64_extend_i32_s(O*3600)+base.I64_extend_i32_s(g-s*h)+base.I64_extend_i32_s(P*60)
g:H=int32(*_u8(a,uint32(b)+2))
if H!=58{c=d
goto b
}
q=0
*_i32(a,uint32(l1))=q
I=Fn37981(m,b,q,10)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn37981(m,b+3,0,10)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return base.I64_extend_i32_s(K*60+I*3600)
f:y=int32(*_u8(a,uint32(b)+1))
if y==58{goto j
}
D=int32(*_u8(a,uint32(b)+2))
n=0
*_i32(a,uint32(l1))=n
f=Fn37981(m,b,n,10)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==58{goto k
}
o=100
p=base.I32_div_s(f,o)
return base.I64_extend32_s(base.I64_extend_i32_u(p)*3600+base.I64_extend_i32_u((f-p*o)*60))
e:k=0
*_i32(a,uint32(l1))=k
w=Fn37981(m,b,k,10)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return base.I64_extend_i32_s(w*3600)
c:e=b+1
l: *_i32(a,uint32(l0))=e
v=int32(*_u8(a,uint32(e)))
i=e+1
if uint32((v-48)&255)<11{e=i
goto l
}
j=i-1
goto d
a:return 0
j:l=0
*_i32(a,uint32(l1))=l
z=Fn37981(m,b,l,10)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn37981(m,b+2,0,10)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return base.I64_extend_i32_s(B*60+z*3600)
k:F=Fn37981(m,b+3,0,10)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return base.I64_extend_i32_s(F*60+f*3600)
}
func Fn439(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,v,i,w,e,x,y,j,k,z,A,f,l,n,B int32
var C,c,D,o,E,F,G,H,d,I,p,J,K,L,N,O int32
var q,P,Q,r,g,R,h,S int32
var s,T,t int64
_=Q
u=m.G0
b=u-80
m.G0=b
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=0
if v!=1{goto g
}
y=int32(*_u8(a,uint32(l0)+56))
if y==1{goto h
}
k=l0+48
z=Fn11608(m,k,b+32,b+12,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto d
}
f= *_i32(a,uint32(b)+8)
if f!=0{goto i
}
l=9
j:if f!=0{goto k
}
n=13
l:Fn11503(m,l,1,f,n,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e:m.G0=b+80
return
g:i=1
Fn11502(m,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
x=m.ExcPending
if x==0{goto e
}
a:return
d:C= *(*int32)(unsafe.Add(a,_consts[0]))
if C!=0{goto m
}
n:N= *_i32(a,uint32(b)+32)
if N==0{goto f
}
O= *_i32(a,uint32(b)+28)
*(*int32)(unsafe.Add(a,_consts[1]))=O
T= *_i64(a,uint32(b)+20)
*(*int64)(unsafe.Add(a,_consts[2]))=T
t= *_i64(a,uint32(b)+12)
*(*int64)(unsafe.Add(a,_consts[0]))=t
if base.I32_wrap_i64(t)==28090144{goto o
}
p:g= *(*int32)(unsafe.Add(a,_consts[3]))
if g!=0{goto q
}
r:h= *(*int32)(unsafe.Add(a,_consts[1]))
if h==0{goto f
}
S= *_i32(a,uint32(h))
*_i32(a,uint32(h))=S+1
f: *_i32(a,uint32(l1)+8)=3
goto e
h:j=0
*_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b)+32)=j
goto d
i:l=11
goto j
k:n=0
goto l
m:c= *(*int32)(unsafe.Add(a,_consts[3]))
if c==0{goto b
}
D= *_i32(a,uint32(c))
o=D-1
*_i32(a,uint32(c))=o
if o==0{goto s
}
F= *_i32(a,uint32(c)+4)
if F&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:Fn11603(m,27964156)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[1]))
if d==0{goto c
}
I= *_i32(a,uint32(d))
p=I-1
*_i32(a,uint32(d))=p
if p==0{goto t
}
K= *_i32(a,uint32(d)+4)
if K&-1008!=0{goto c
}
Fn13207(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c:s=0
*(*int64)(unsafe.Add(a,_consts[2]))=s
*(*int64)(unsafe.Add(a,_consts[0]))=s
*(*int32)(unsafe.Add(a,_consts[1]))=0
goto n
s:Fn13596(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
t:Fn13596(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
o:q=Fn11446(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=27964156
r= *(*int32)(unsafe.Add(a,_consts[0]))
base.MemoryCopy(m,q,r,int32(156))
*_i32(a,uint32(r)+8)=0
*(*int32)(unsafe.Add(a,_consts[0]))=q
goto p
q:R= *_i32(a,uint32(g))
*_i32(a,uint32(g))=R+1
goto r
}
func Fn478(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,f,t,g,u,h,i,v,j,k,l,n,w,x,o int32
var y,p,z,A,d,B,C,D,E,q,F,e,G,H,I,J int32
var c,K,L,N,O,P,Q,r,R,S,T,U,V int32
_,_,_,_=D,I,L,P
s=m.G0
b=s-16
m.G0=b
f=1
t= *_i32(a,uint32(l0)+28)
if t!=f{goto c
}
i=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==7{goto d
}
j=i
k=9
l=6
n=1
e:Fn11503(m,k,n,0,l,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:m.G0=b+16
return
d:x= *_i32(a,uint32(l0)+16)
o=x-8
y= *_i32(a,uint32(o))
if y!=0{goto f
}
A= *_i32(a,uint32(i))
d=Fn13251(m,A,8779516,3)
a=m.M
if d!=0{goto g
}
h:C= *(*int32)(unsafe.Add(a,_consts[4]))
D=Fn11970(m,C,9145549,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
c:g=1
Fn11502(m,g,g)
a=m.M
u=m.ExcPending
if u==0{h=0
j=h
k=f
l=0
n=h
goto e
}
a:return
f:p=0
Fn13876(m,p,8737479,p)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
i:q= *_i32(a,uint32(d))
F= *_i32(a,uint32(q)+16)
e=Fn17258(m,q+20,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if e==0{goto j
}
c=Fn16576(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn17198(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if c==0{goto k
}
*_i32(a,uint32(o))=c
*_i32(a,uint32(b)+12)=0
r=b+12
if r!=0{goto l
}
m:S= *(*int32)(unsafe.Add(a,_consts[5]))
T= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(b)+12)
Fn11638(m,S,T,9021539,2,c+588,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
g:B=int32(*_u8(a,uint32(d)+8))
if B==6{goto i
}
goto h
j:H= *(*int32)(unsafe.Add(a,_consts[4]))
I=Fn11970(m,H,8737078,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
k:O= *(*int32)(unsafe.Add(a,_consts[4]))
P=Fn11970(m,O,8737078,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
l:R= *_i32(a,uint32(c)+584)
*_i32(a,uint32(r))=R
goto m
}
func Fn765(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,i,p int64
var q,b,e,r,s,t,u,v,j,w,x,y,z,c,A,B int32
var C,D,E,f,F,G,H,k,I,l,n,g,J,h,K,o int32
var L,N,O int32
d=0
q=m.G0
b=q-96
m.G0=b
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
e= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+16
*_i32(a,uint32(b)+4)=b+40
*_i32(a,uint32(b))=b+92
s=Fn11538(m,r,9284538,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u=int32(*_u8(a,uint32(e-72)))
if u==0{goto c
}
x= *_i32(a,uint32(b)+92)
y= *_i32(a,uint32(x)+16)
if y==0{goto d
}
c=Fn11470(m,1,32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+28)=e-36
B= *_i32(a,uint32(e-68))
C= *_i32(a,uint32(b)+92)
D=Fn23107(m,B,C+20,c,367)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto e
}
Fn11415(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn11603(m,b+16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+96
return
a:return
c:Fn11603(m,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=0
Fn13876(m,j,9048417,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
d:Fn11603(m,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e:f= *_i32(a,uint32(b)+92)
F=int32(*_u8(a,uint32(f)+4))
if F&64==0{goto f
}
g: *_i32(a,uint32(c)+4)=f
i= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+8)=i
p= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+16)=p
H= *_i32(a,uint32(b)+32)
*_i32(a,uint32(c)+24)=H
if base.I32_wrap_i64(i)==28090144{goto h
}
i:g= *_i32(a,uint32(c)+20)
if g!=0{goto j
}
k:h= *_i32(a,uint32(c)+24)
if h!=0{goto l
}
m:o=e-60
L= *_i32(a,uint32(o))
*_i32(a,uint32(o))=c
*_i32(a,uint32(c))=L
*_i32(a,uint32(l1)+8)=3
goto b
f:G= *_i32(a,uint32(f))
*_i32(a,uint32(f))=G+1
goto g
h:k=Fn11446(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
l=c+8
n= *_i32(a,uint32(l))
base.MemoryCopy(m,k,n,int32(156))
*_i32(a,uint32(n)+8)=0
*_i32(a,uint32(l))=k
goto i
j:J= *_i32(a,uint32(g))
*_i32(a,uint32(g))=J+1
goto k
l:K= *_i32(a,uint32(h))
*_i32(a,uint32(h))=K+1
goto m
}
func Fn780(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,F,p,i,q,r,s,t,u,v,G,w,x,y,z int32
var H,h,I,J,A,K,j,L,B,N,O,P,Q,b,k,C int32
var R,S,c,d,e,T,D,U,V,W,l,f,g,X,E,Y int32
n= *_i32(a,uint32(l0)+28)
if 2<=uint32(n){goto d
}
i= *_i32(a,uint32(l0)+16)
q=0
if n==q{h=q
goto b
}
r=int32(*_u8(a,uint32(l0)+56))
if r==3{h=1
goto b
}
s=2
if r==s{goto e
}
t=1
u=l0+48
v=Fn11523(m,u,t)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if v!=2{goto f
}
w=u
x=9
y=t
z=s
g:Fn11503(m,x,y,0,z,w)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
b:I= *_i32(a,uint32(i-12))
if I!=0{goto h
}
i:A=0
Fn13876(m,A,9048417,A)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
f:h=base.B2i32(v!=0)
goto b
e:h=0
goto b
d:o=1
Fn11502(m,0,o)
a=m.M
F=m.ExcPending
if F==0{p=0
w=p
x=o
y=p
z=0
goto g
}
a:return
j:j=i-16
L= *_i32(a,uint32(j))
if L==0{goto k
}
O=Fn781(m,j)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!= -1{goto l
}
m: *_i32(a,uint32(l1)+8)=2
return
h:J=int32(*_u8(a,uint32(i-8)))
if J!=0{goto j
}
goto i
k:B=0
Fn13876(m,B,9048257,B)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return
n:b= *_i32(a,uint32(j))
if h!=0{goto o
}
if b!=0{goto p
}
l=0
q:f=Fn37997(m,l)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
E=g+20
if f!=0{goto r
}
s: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
Y=0
*_u8(a,uint32(f+E))=uint8(Y)
return
l:Q= *(*int32)(unsafe.Add(a,_consts[6]))
if Q==0{goto n
}
goto m
o:k=0
if b==k{c=k
goto c
}
C= *_i32(a,uint32(b)+200)
if C==0{c=k
goto c
}
R=Fn23032(m,b,C)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=R
c:d=Fn37997(m,c)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
D=e+20
if d!=0{goto t
}
u: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
U=0
*_u8(a,uint32(d+D))=uint8(U)
Fn22860(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return
t:base.MemoryCopy(m,D,c,d)
goto u
p:W= *_i32(a,uint32(b)+200)
l=W
goto q
r:base.MemoryCopy(m,E,l,f)
goto s
}
func Fn1765(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,n,D,E,F,b,G,H,o,f,I,J,K,L,p,g int32
var q,c,i,d,N,O,P,Q,R,e,S,r,T,s,t,u int32
var v,j,w,x,U,V,y,z,k,W,A,X,B,C,Y,Z int32
var h int32
_,_=E,K
l= *_i32(a,uint32(l1)+4)
if l==14{goto h
}
if l0!=0{goto i
}
if l==1{goto j
}
B=l3
k:if l3!=0{goto l
}
C=B
m:Y=Fn15415(m,l1,l2,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
h=Y
b:return h
h:n=Fn15410(m,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn15390(m,n,l2)
a=m.M
F=m.ExcPending
if F==0{return n
}
a:return 0
i:b=Fn1787(m,l0,l1,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if l3==0{goto c
}
H= *_i32(a,uint32(l1)+4)
switch H-1{case 0,10:g=l2
goto d
default:case 8,12:goto n
}
c:if b==0{goto o
}
U= *_i32(a,uint32(b)+32)
V= *_i32(a,uint32(l1)+32)
if U==V{h=b
goto b
}
y= *_i32(a,uint32(b)+4)
if 13<uint32(y){goto e
}
if int32(1)<<(uint(y)%32)&10752==0{goto e
}
z= *_i32(a,uint32(b)+12)
if z==0{h=b
goto b
}
k=z
p:Fn1583(m,l0,k)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
A= *_i32(a,uint32(k)+24)
if A!=0{k=A
goto p
}
h=b
goto b
d:q= *_i32(a,uint32(l1)+12)
if q==0{goto c
}
c=b
i=q
f:d=i
q:N= *_i32(a,uint32(d)+4)
switch N-1{case 0:goto r
default:case 13:goto g
}
Q=Fn15415(m,d,g,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=Q
s:if e!=0{goto t
}
u:T= *_i32(a,uint32(d)+4)
if T!=1{goto g
}
s= *_i32(a,uint32(d)+12)
if s!=0{c=e
i=s
goto f
}
g:t= *_i32(a,uint32(d)+24)
if t!=0{d=t
goto q
}
u=d
v=c
v:j= *_i32(a,uint32(u)+20)
if j==l1{goto c
}
w= *_i32(a,uint32(v)+20)
x= *_i32(a,uint32(j)+24)
if x==0{u=j
v=w
goto v
}
c=w
i=x
goto f
n:o= *_i32(a,uint32(l1)+44)
if o==0{g=b
goto d
}
f=Fn15410(m,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+44)=f
if f==0{goto w
}
*_i32(a,uint32(f)+20)=b
K=Fn15390(m,f,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
p= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+16)=p
*_i32(a,uint32(b)+12)=p
g=b
goto d
w:Fn15359(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return 0
r:O=Fn1787(m,l0,d,g)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=O
goto s
t:S= *_i32(a,uint32(c)+12)
if S==0{goto x
}
r= *_i32(a,uint32(c)+16)
*_i32(a,uint32(e)+28)=r
*_i32(a,uint32(r)+24)=e
y: *_i32(a,uint32(c)+16)=e
*_i32(a,uint32(e)+20)=c
goto u
x: *_i32(a,uint32(c)+12)=e
goto y
o:return 0
e:Fn1583(m,l0,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return b
j:B=2
goto k
l:C=l3
goto m
}
func Fn2230(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,z,A,p,B,C,f,q,D,r,E,F,g,s,t,h int32
var u,G,i,v,w,d,j,H,I,e,k,J,x,K,L,l int32
var y,N,b int32
var n float32
var o float64
c=0
switch l1-1{case 0:goto c
default:b=c
case 2:goto d
case 3:goto e
case 4:goto f
case 5:goto g
case 7:goto h
case 8:goto i
case 9:goto j
case 10:goto k
case 11:goto l
}
a:return b
l:o= *_f64(a,uint32(l0))
if base.F64_ge(o,float64(0))==0{b=c
goto a
}
if base.F64_gt(o,float64(4.294967295e+09))!=0{goto m
}
b=base.I32_trunc_sat_f64_u(o)
goto a
k:n= *_f32(a,uint32(l0))
if base.F32_ge(n,float32(0))==0{b=c
goto a
}
if base.F32_gt(n,float32(4.2949673e+09))!=0{goto n
}
return base.I32_trunc_sat_f32_u(n)
i:if l2!=0{goto o
}
N= *_i32(a,uint32(l0))
return N
h:x=0
K=int32(*_u8(a,uint32(l0+base.B2i32(l2!=x))))
L=int32(*_u8(a,uint32(l0+base.B2i32(l2==x))))
return K|L<<8
j:if l2!=0{goto p
}
H= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l0))
e=H
k=I
q:if e==0{b=c
goto a
}
if k!= -2147483648{goto b
}
if e!= -1{goto b
}
return 2147483647
f:if l2==0{goto r
}
g= *_i32(a,uint32(l0)+4)
s=8
t=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(s)%32))^base.I32_rotr(g,s)
if t==0{b=c
goto a
}
h= *_i32(a,uint32(l0))
u=8
G=base.I32_div_u_s(int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(h,u),t)
return G
e:if l2!=0{goto s
}
D= *_i32(a,uint32(l0))
return D
d:p=0
B=int32(*_u8(a,uint32(l0+base.B2i32(l2!=p))))
C=int32(*_u8(a,uint32(l0+base.B2i32(l2==p))))
return B|C<<8
c:A=int32(*_u8(a,uint32(l0)))
return A
g:z=int32(*_i8(a,uint32(l0)))
return z
s:f= *_i32(a,uint32(l0))
q=8
return int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(f,q)
r:r= *_i32(a,uint32(l0)+4)
if r==0{b=c
goto a
}
E= *_i32(a,uint32(l0))
F=base.I32_div_u_s(E,r)
return F
p:i= *_i32(a,uint32(l0)+4)
v=16
w= -16711936
d=8
j= *_i32(a,uint32(l0))
e=int32(uint32((i^base.I32_rotr(i,v))&w)>>(uint(d)%32))^base.I32_rotr(i,d)
k=int32(uint32((j^base.I32_rotr(j,v))&w)>>(uint(d)%32))^base.I32_rotr(j,d)
goto q
b:J=base.I32_div_s(k,e)
return J
o:l= *_i32(a,uint32(l0))
y=8
return int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(y)%32))^base.I32_rotr(l,y)
n:return-1
m:return-1
}
func Fn2507(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,e,E,p,F,f,G,g,d,H,I,h,J,q,K,k int32
var l,r,s,t,i,u,j,v,L,n,N,o,O,P,Q,w int32
var R,S,T,b,U,c,V,W,X,Y,Z,aa,x,ab,ac,ad int32
var y,ae,af,ag,z,ah,ai,aj,A,ak,al int32
var B,am,C int64
D=m.G0
e=D-16
m.G0=e
E= *_i32(a,uint32(l0)+28)
if E!=2{goto g
}
g=l0+48
d= *(*int32)(unsafe.Add(a,_consts[7]))
H=int32(*_u8(a,uint32(l0)+56))
if H==8{goto h
}
n=d
i:if n!=0{goto j
}
Fn11503(m,9,1,0,18,g)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=e+16
return
g:p=2
Fn11502(m,p,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
G=m.ExcPending
if G==0{goto b
}
a:return
e:b=base.I32_wrap_i64(C)
if b<0{goto f
}
U= *_i32(a,uint32(g))
c= *_i32(a,uint32(U-8))
V= *_i32(a,uint32(c)+uint32(_consts[8]))
if V==0{goto k
}
l:X=Fn13254(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=X
Z= *_i32(a,uint32(c)+uint32(_consts[8]))
if Z!=0{goto m
}
aa= *_i32(a,uint32(c+b<<2)+16)
x=aa
n:Fn11550(m,l1,9053246,3,base.I64_extend_i32_s(x))
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(c)+uint32(_consts[8]))
if ac!=0{goto o
}
ad= *_i32(a,uint32(c+b<<2)+1040)
y=ad
p:Fn11550(m,l1,8765236,5,base.I64_extend_i32_s(y))
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(c)+uint32(_consts[8]))
if af!=0{goto q
}
ag= *_i32(a,uint32(c+b<<2)+2064)
z=ag
r:Fn11550(m,l1,8880276,4,base.I64_extend_i32_s(z))
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(c)+uint32(_consts[8]))
if ai!=0{goto s
}
aj= *_i32(a,uint32(c+b<<2)+uint32(_consts[9]))
A=aj
t:Fn11550(m,l1,9153394,5,base.I64_extend_i32_s(A))
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
u:am= *_i64(a,uint32(e)+8)
C=am
goto e
j:S= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,S+20,0,g)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
c:o=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==4{goto v
}
P=Fn11526(m,o,e+8,2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto u
}
w=0
Fn11503(m,9,2,w,w,o)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
h:if d==0{goto c
}
I= *_i32(a,uint32(g))
h= *_i32(a,uint32(I)+16)
if h==d{goto c
}
J=int32(*_u8(a,uint32(d)+16))
if J&1!=0{goto w
}
t=h
x:i= *_i32(a,uint32(t)+8)
u=base.B2i32(i==d)
if i==d{j=u
goto d
}
if i!=0{t=i
goto x
}
j=u
d:v=j
y:if v!=0{goto c
}
L= *(*int32)(unsafe.Add(a,_consts[7]))
n=L
goto i
w:q= *_i32(a,uint32(h)+312)
if q==0{goto z
}
K= *_i32(a,uint32(h)+328)
k=K
l=q-1
A:r= *_i32(a,uint32(k))
s=base.B2i32(r==d)
if r==d{j=s
goto d
}
if l!=0{k=k+4
l=l-1
goto A
}
j=s
goto d
z:v=0
goto y
v:B= *_i64(a,uint32(o))
*_i64(a,uint32(e)+8)=B
C=B
goto e
f:Fn11511(m,2,8961243,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
k:W= *_i32(a,uint32(c)+12)
if W<=b{goto f
}
goto l
m:x=int32(uint32(b)>>16)&255
goto n
o:y=int32(uint32(b)>>8)&255
goto p
q:z=b&255
goto r
s:A=int32(uint32(b)>>24)
goto t
}
func Fn3043(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var B,b,C,e,f,l,n,D,h,o,E,F,p,G,q,r int32
var H,I,s,i,J,K,L,N,d,g,t,u,O,j,v,P int32
var Q,w,R,x,y,z,S,T,A,U,V,W,k,X,Y,c int32
B=m.G0
b=B-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l2
if l1!=0{goto d
}
N= *_i32(a,uint32(l0))
d=128
g=N
e: *_i32(a,uint32(b))=d
if g!=0{goto f
}
j=d
g:v=8
P=Fn13743(m,l0,j,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if j== -1{c=v
goto a
}
if P==0{c=v
goto a
}
w= *_i32(a,uint32(l0))
R= *_i32(a,uint32(w)+16)
x=w
y=R
h: *_i32(a,uint32(b)+4)=x+y+20
z=0
S=Fn14357(m,l3,z,z,b+4,b)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if S==0{goto i
}
W= *(*int32)(unsafe.Add(a,_consts[10]))
if W!=1{goto j
}
k= *_i32(a,uint32(l0))
X= *_i32(a,uint32(k)+16)
Y= *_i32(a,uint32(b))
*_i32(a,uint32(k)+16)=X+(d-Y)
d=d<<1
g=k
goto e
a:m.G0=b+16
return c
k:c=4
goto a
l:c=5
goto a
d:if l2==0{goto m
}
C= *_i32(a,uint32(l0))
e=128
f=C
n: *_i32(a,uint32(b))=e
if f!=0{goto o
}
h=e
p:o=8
E=Fn13743(m,l0,h,1)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if h== -1{c=o
goto a
}
if E==0{c=o
goto a
}
p= *_i32(a,uint32(l0))
G= *_i32(a,uint32(p)+16)
q=p
r=G
q: *_i32(a,uint32(b)+4)=q+r+20
H=Fn14357(m,l3,b+12,b+8,b+4,b)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H!= -1{goto c
}
s= *(*int32)(unsafe.Add(a,_consts[10]))
if s==1{goto c
}
switch s-25{case 0:goto k
default:c=6
goto a
case 3:goto l
}
m:c=0
goto a
r:c=0
goto a
o:l= *_i32(a,uint32(f)+16)
n=l+e
D= *_i32(a,uint32(l0)+4)
if uint32(n)<uint32(D){q=f
r=l
goto q
}
h=n
goto p
b:return 0
c:i= *_i32(a,uint32(l0))
J= *_i32(a,uint32(i)+16)
K= *_i32(a,uint32(b))
*_i32(a,uint32(i)+16)=J+(e-K)
L= *_i32(a,uint32(b)+8)
if L!=0{e=e<<1
f=i
goto n
}
goto r
f:t= *_i32(a,uint32(g)+16)
u=t+d
O= *_i32(a,uint32(l0)+4)
if uint32(u)<uint32(O){x=g
y=t
goto h
}
j=u
goto g
i:A= *_i32(a,uint32(l0))
U= *_i32(a,uint32(A)+16)
V= *_i32(a,uint32(b))
*_i32(a,uint32(A)+16)=U+(d-V)
c=0
goto a
j:c=6
goto a
}
func Fn3110(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,D,e,f,l,h,E,i,n,j,k,F,o,G int32
var p,d,g,H,I,J,K,q,L,N,r,O,P,s,Q,R int32
var t,S,T,u,U,V,v,W,X,w,Y,Z,x,aa,ab,c int32
var y,ac,ad,z,ae,af,b,ag int32
_,_,_,_,_,_,_,_,_,_=L,O,Q,S,U,W,Y,aa,ac,ae
A=m.G0
B=m.G4
if A-B<65536{goto d
}
C=m.G0
m.G0=C-32
Fn13408(m,l1,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=9237199
f=0
Fn37763(m)
a=m.M
l=Fn37989(m,e,61)
a=m.M
if e==l{goto e
}
h=l-e
E=int32(*_u8(a,uint32(h)+uint32(_consts[11])))
if E!=0{d=f
goto b
}
i= *(*int32)(unsafe.Add(a,_consts[12]))
if i==0{d=f
goto b
}
n= *_i32(a,uint32(i))
if n==0{d=f
goto b
}
j=n
k=i+4
f:F=Fn38000(m,e,j,h)
a=m.M
if F==0{goto g
}
h:p= *_i32(a,uint32(k))
if p!=0{j=p
k=k+4
goto f
}
d=f
b:g=d
i:if g==0{goto c
}
H=int32(*_u8(a,uint32(g)))
if H==48{goto j
}
k:Fn35368(m,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[13]))
Fn37808(m,K)
a=m.M
q= *(*int32)(unsafe.Add(a,_consts[14]))
if q!=0{goto l
}
m:r= *(*int32)(unsafe.Add(a,_consts[15]))
if r!=0{goto n
}
o:s= *(*int32)(unsafe.Add(a,_consts[16]))
if s!=0{goto p
}
q:t= *(*int32)(unsafe.Add(a,_consts[17]))
if t!=0{goto r
}
s:u= *(*int32)(unsafe.Add(a,_consts[18]))
if u!=0{goto t
}
u:v= *(*int32)(unsafe.Add(a,_consts[19]))
if v!=0{goto v
}
w:w= *(*int32)(unsafe.Add(a,_consts[20]))
if w!=0{goto x
}
y:x= *(*int32)(unsafe.Add(a,_consts[21]))
if x!=0{goto z
}
A:c= -112
B:y= *_i32(a,uint32(c)+uint32(_consts[22]))
if y!=0{goto C
}
D:if c!=0{goto E
}
b=0
*(*int32)(unsafe.Add(a,_consts[23]))=b
*(*int32)(unsafe.Add(a,_consts[24]))=b
*(*int32)(unsafe.Add(a,_consts[25]))=b
*(*int32)(unsafe.Add(a,_consts[26]))=b
*(*int32)(unsafe.Add(a,_consts[27]))= -1
*(*int32)(unsafe.Add(a,_consts[28]))=b
*(*int32)(unsafe.Add(a,_consts[29]))=b
*(*int32)(unsafe.Add(a,_consts[30]))=b
*(*int32)(unsafe.Add(a,_consts[31]))=b
c:ag=m.G0
m.G0=ag+32
return 0
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:g=0
goto i
F:d=o+1
goto b
g:o=j+h
G=int32(*_u8(a,uint32(o)))
if G==61{goto F
}
goto h
j:I=int32(*_u8(a,uint32(g)+1))
if I==0{goto c
}
goto k
l:L=m.T0[q].(func(*base.Module)int32)(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[14]))=0
goto m
n:O=m.T0[r].(func(*base.Module)int32)(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[15]))=0
goto o
p:Q=m.T0[s].(func(*base.Module)int32)(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[16]))=0
goto q
r:S=m.T0[t].(func(*base.Module)int32)(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[17]))=0
goto s
t:U=m.T0[u].(func(*base.Module)int32)(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[18]))=0
goto u
v:W=m.T0[v].(func(*base.Module)int32)(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[19]))=0
goto w
x:Y=m.T0[w].(func(*base.Module)int32)(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[20]))=0
goto y
z:aa=m.T0[x].(func(*base.Module)int32)(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[21]))=0
goto A
C:ac=m.T0[y].(func(*base.Module)int32)(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(c)+uint32(_consts[22]))=0
goto D
E:z= *_i32(a,uint32(c)+uint32(_consts[32]))
if z!=0{goto G
}
H:c=c+8
goto B
G:ae=m.T0[z].(func(*base.Module)int32)(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(c)+uint32(_consts[32]))=0
goto H
}
func Fn3241(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,n,b,o,p,q,r,s,h,t,u,v,f,d,w,i int32
var x,j,y,z,A,c,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,k,Q,R,S,T,U,l,g,V,W,X,Y int32
var Z,aa int32
_,_,_,_=B,V,X,Z
e=0
n=m.G0
b=n-224
m.G0=b
*_i32(a,uint32(b)+220)=e
o=2
*_u16(a,uint32(b)+156)=uint16(o)
*_i32(a,uint32(b)+152)=26254004
*_i32(a,uint32(b)+148)=e
Fn3096(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=b+148
*_i32(a,uint32(b)+8)=b+220
*_i32(a,uint32(b)+12)=b+216
if r==8{goto d
}
h=0
e:t=Fn11539(m,q,h,8603560,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+148)
f= *_i32(a,uint32(v))
d=f-16
Fn3096(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=f-8
x= *_i32(a,uint32(i))
if x==0{goto f
}
z= *_i32(a,uint32(b)+220)
A= *_i32(a,uint32(b)+216)
c=f-12
B=Fn3115(m,b+152,z,A,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[34]))=D
E= *_i32(a,uint32(c))
if 0<E{goto g
}
Fn31997(m,b+84,b+152)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[34]))=H
I= *_i32(a,uint32(c))
if 0<I{goto h
}
K= *_i32(a,uint32(i))
Fn32002(m,b+20,K,b+84,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[34]))=N
O= *_i32(a,uint32(c))
if 0<O{goto i
}
k=Fn3116(m,b+20,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[34]))=R
S= *_i32(a,uint32(c))
if 0<S{goto j
}
*_i32(a,uint32(l1))=k
U=int32(*_u8(a,uint32(k)+4))
if U&64!=0{goto k
}
l=262
l:g=l
c: *_i32(a,uint32(l1)+8)=g
V=Fn35521(m,b+20)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
m:X=Fn35521(m,b+84)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:Z=Fn35521(m,b+152)
a=m.M
aa=m.ExcPending
if aa==0{m.G0=b+224
return
}
a:return
d:h=l0+16
goto e
f:j=0
Fn13876(m,j,8642893,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
g:Fn3104(m,d,8850532)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
h:Fn3104(m,d,8710499)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto m
i:Fn3104(m,d,8709629)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
g=2
goto c
j:Fn3104(m,d,9370461)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
g=2
goto c
k:l=6
goto l
}
func Fn3479(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,B,b,C,D,E,F,G,H,k,I,J,K,L,N int32
var O,l,n,P,o,Q,p,R,S,T,U,V,h,q,i,r int32
var d,W,X,Y,Z,aa,ab,j,s,t,e,f,g,u,ac,ad int32
var ae,af,v,ag int32
var c,w,ah,x,ai,aj,ak,al,am,y int64
z=m.G0
A=m.G4
if z-A<65536{goto e
}
B=m.G0
m.G0=B-32
c=base.I64_extend_i32_s(l1)
b= *_i32(a,uint32(l0)+112)
w= *_i64(a,uint32(b)+32)
if w<c{goto f
}
g:C= *_i32(a,uint32(b)+52)
D= *_i32(a,uint32(C)+24)
E=m.T0[D].(func(*base.Module,int32,int64,int32)int32)(m,b,c,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto b
}
f= -1
d: *_i32(a,uint32(l0)+116)=f
if f!= -1{goto h
}
v= -1
i:ag=m.G0
m.G0=ag+32
return v
e:base.Wasm_trap_unreachable()
for{}
b:O= *_i32(a,uint32(b)+40)
l=1
n=O-l
*_i32(a,uint32(b)+40)=n
P= *_i32(a,uint32(b)+48)
o=int32(*_u16(a,uint32(P+n<<(uint(l)%32))))
if o&63488!=55296{e=o
goto c
}
Fn35793(m,b,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
p= *_i32(a,uint32(b)+40)
if p<=0{goto j
}
h=p
k:q=1
i=h-q
*_i32(a,uint32(b)+40)=i
r= *_i32(a,uint32(b)+48)
d=int32(*_u16(a,uint32(r+i<<(uint(q)%32))))
if d&64512!=56320{e=d
goto c
}
if h<=1{goto l
}
j=i
s=r
m:t=int32(*_u16(a,uint32(s+j<<1-2)))
if t&64512!=55296{e=d
goto c
}
*_i32(a,uint32(b)+40)=j-1
e=d+t<<10-56613888
c:f=e
goto d
n:x=c-w
ai=int64(*_i32(a,uint32(b)+28))
if x<=ai{goto o
}
G= *_i32(a,uint32(b)+52)
H= *_i32(a,uint32(G)+44)
k=m.T0[H].(func(*base.Module,int32,int64)int32)(m,b,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+40)=k
if k!=0{goto b
}
J= *_i32(a,uint32(b)+52)
K= *_i32(a,uint32(J)+24)
L=m.T0[K].(func(*base.Module,int32,int64,int32)int32)(m,b,c,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto b
}
f= -1
goto d
f:ah= *_i64(a,uint32(b)+16)
if c<=ah{goto n
}
goto g
a:return 0
o: *_u32(a,uint32(b)+40)=uint32(x)
goto b
j:aj= *_i64(a,uint32(b)+32)
R= *_i32(a,uint32(b)+52)
S= *_i32(a,uint32(R)+24)
T=m.T0[S].(func(*base.Module,int32,int64,int32)int32)(m,b,aj,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{f= -1
goto d
}
V= *_i32(a,uint32(b)+40)
h=V
goto k
l:ak= *_i64(a,uint32(b)+32)
W= *_i32(a,uint32(b)+52)
X= *_i32(a,uint32(W)+24)
Y=m.T0[X].(func(*base.Module,int32,int64,int32)int32)(m,b,ak,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{e=d
goto c
}
aa= *_i32(a,uint32(b)+48)
ab= *_i32(a,uint32(b)+40)
j=ab
s=aa
goto m
h:g= *_i32(a,uint32(l0)+112)
u= *_i32(a,uint32(g)+40)
ac= *_i32(a,uint32(g)+28)
if u<=ac{goto p
}
ad= *_i32(a,uint32(g)+52)
ae= *_i32(a,uint32(ad)+40)
am=m.T0[ae].(func(*base.Module,int32)int64)(m,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
y=am
q:v=base.I32_wrap_i64(y)
goto i
p:al= *_i64(a,uint32(g)+32)
y=al+base.I64_extend_i32_u(u)
goto q
}
func Fn3673(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,t,b,u,v,w,x,y,z,e,f,i,A,j,k,B int32
var C,l,c,n,D,o,E,g,F,G,H,I,J,K,L,N int32
var p,O,P,Q,R,S,T,q,r,h,U,s,V int32
_=Q
d=0
t=m.G0
b=t-96
m.G0=b
*_i32(a,uint32(b)+88)=d
*_i32(a,uint32(b)+84)=d
*_i32(a,uint32(b)+72)=d
u= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+40))=b+72
*_i32(a,uint32(b+36))=b+76
*_i32(a,uint32(b+32))=b+84
v= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(b)+20)=v
*_i32(a,uint32(b)+28)=b+80
*_i32(a,uint32(b)+24)=b+88
*_i32(a,uint32(b)+16)=b+92
w=Fn11538(m,u,9600803,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto b
}
y= *_i32(a,uint32(b)+92)
z= *_i32(a,uint32(y))
e=z-24
f= *_i32(a,uint32(e))
if f==0{goto e
}
j= *_i32(a,uint32(b)+72)
if j==0{goto f
}
k=Fn3674(m,f,j,4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if k==0{goto g
}
C= *_i32(a,uint32(e))
l=C
c=k
h:n= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+68)=n
D= *_i32(a,uint32(b)+76)
if n!=0{goto i
}
o=0
j: *_i32(a,uint32(b)+64)=o
E= *_i32(a,uint32(b)+88)
g=Fn35934(m,l,E,b- -64,c,b+60)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if g!=0{goto k
}
J= *_i32(a,uint32(e))
K= *_i32(a,uint32(b)+60)
L=Fn35910(m,J,K,0,b+56)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L== -1{goto l
}
P= *(*int32)(unsafe.Add(a,_consts[36]))
Q=Fn11547(m,l1,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l1))
T= *_i32(a,uint32(b)+56)
*_i32(a,uint32(S-8))=T
c:if c==0{goto b
}
q= *_i32(a,uint32(c))
if q!=0{goto m
}
d:Fn11415(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+96
return
a:return
e:i=0
Fn13876(m,i,9048938,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=2
goto b
f:l=f
c=0
goto h
i:o=D
goto j
k:G=Fn35913(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=G
Fn10898(m,0,2,9536000,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
l:p=0
Fn10898(m,p,2,9060601,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
m:r=q
h=c+4
n:Fn35919(m,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
s= *_i32(a,uint32(h))
if s!=0{r=s
h=h+4
goto n
}
goto d
goto d
}
func Fn4277(m*base.Module,l0 int32){a:=m.M
var h,c,n,b,d,e,i,f,o,p,j,k,g,l,q,r int32
var s,t,u int32
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h)+8)
if c==0{goto c
}
n= *_i32(a,uint32(h))
b=c-1
d=n+c<<2-4
d:e= *_i32(a,uint32(d))
if b==0{goto e
}
p= *_i32(a,uint32(e)+12)
if p!=2{goto a
}
j=e
f:k= *_i32(a,uint32(j)+4)
switch k-89{case 0:goto g
case 1,2,3,4,5,6,7,9,10,11,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,93,94,98,99:goto h
case 8:goto i
case 12:goto j
case 89:goto k
case 90,95,97:goto l
case 91,96:goto m
case 92:goto n
case 100:goto o
default:}
switch k-31{case 0:goto p
default:case 4:goto q
case 10:goto r
}
h:if b!=0{goto a
}
b: *_i32(a,uint32(l0)+48)=3184
c:return
a:b=b-1
d=d-4
goto d
e:i= *_i32(a,uint32(l0)+8)
if i!=0{goto s
}
f=e
t:o= *_i32(a,uint32(f)+12)
if o==2{j=f
goto f
}
*_i32(a,uint32(l0)+48)=3184
return
s:f=i
goto t
j:t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t)+128)
if u==0{goto u
}
*_i32(a,uint32(l0)+48)=3194
return
g: *_i32(a,uint32(l0)+48)=3192
return
p: *_i32(a,uint32(l0)+48)=3184
return
i:if b==0{goto b
}
*_i32(a,uint32(l0)+48)=3191
return
n:g= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(g)+8)
if l==0{goto v
}
q= *_i32(a,uint32(g))
r= *_i32(a,uint32(g)+12)
s= *_i32(a,uint32(q+r*(l-1)))
*_i32(a,uint32(l0)+48)=s
return
k: *_i32(a,uint32(l0)+48)=3190
return
r: *_i32(a,uint32(l0)+48)=3189
return
q: *_i32(a,uint32(l0)+48)=3188
return
l: *_i32(a,uint32(l0)+48)=3187
return
o: *_i32(a,uint32(l0)+48)=3186
return
m:if b==0{goto b
}
*_i32(a,uint32(l0)+48)=3185
return
v: *_i32(a,uint32(l0)+48)=0
return
u: *_i32(a,uint32(l0)+48)=3193
return
}
func Fn4290(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,s,t,ae,H,f,u,v,g,b,af,ag,ah,ai,h,aj int32
var ak,al,am,an,ao,w,x,I,i,J,K,L,y,z,N,A int32
var O,l,n,d,B,P,Q,e,ap,aq,ar,as,at,au,o,R int32
var C,S,av,aw,ax,ay,T,U,V,W,c,p,X,q,r,Y int32
var j,Z,k,D,E,aa,ab,ac,az,ad,aA,F,aB,aC int32
_=aB
G=0
s= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(s)+8)
if t==G{F=s
goto d
}
ae= *_i32(a,uint32(s))
H=t-1
f=H
u=ae+t<<2-4
v=H
g=G
g:b= *_i32(a,uint32(u))
if b!=27983344{goto h
}
j=f
Z=g
i:k= *_i32(a,uint32(l0)+20)
if uint32(Z)<3{F=k
goto d
}
D= *_i32(a,uint32(k)+8)
if uint32(j)<uint32(D){goto j
}
k:aA= *_i32(a,uint32(l0)+20)
F=aA
d:aB=Fn3749(m,F,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto l
}
return
h:af= *_i32(a,uint32(b)+4)
ag= *_i32(a,uint32(l1)+4)
if af!=ag{q=f
r=g
goto e
}
ah= *_i32(a,uint32(b)+12)
ai= *_i32(a,uint32(l1)+12)
if ah!=ai{q=f
r=g
goto e
}
h=0
aj= *_i32(a,uint32(b)+4)
ak= *_i32(a,uint32(l1)+4)
if aj!=ak{c=h
goto a
}
al= *_i32(a,uint32(b)+12)
am= *_i32(a,uint32(l1)+12)
if al!=am{c=h
goto a
}
an= *_i32(a,uint32(b)+56)
ao= *_i32(a,uint32(l1)+56)
if an!=ao{c=h
goto a
}
w= *_i32(a,uint32(l1)+64)
x=0
I=base.B2i32(w!=x)
i= *_i32(a,uint32(b)+64)
J=base.B2i32(i!=x)
if i==x{l=J
n=I
goto c
}
if w==0{l=J
n=I
goto c
}
K=i
L=w
m:y= *_i32(a,uint32(L)+68)
z=0
N=base.B2i32(y!=z)
A= *_i32(a,uint32(K)+68)
O=base.B2i32(A!=z)
if A==z{l=O
n=N
goto c
}
if y!=0{K=A
L=y
goto m
}
l=O
n=N
c:if l!=0{c=h
goto a
}
if n!=0{c=h
goto a
}
if i==0{p=1
goto f
}
d=i
n:B= *_i32(a,uint32(l1)+64)
P=0
Q=base.B2i32(B!=P)
if B==P{c=Q
goto a
}
e=B
o:ap= *_i32(a,uint32(d)+4)
aq= *_i32(a,uint32(e)+4)
if ap!=aq{goto b
}
ar= *_i32(a,uint32(d)+12)
as= *_i32(a,uint32(e)+12)
if ar!=as{goto b
}
at= *_i32(a,uint32(d)+56)
au= *_i32(a,uint32(e)+56)
if at!=au{goto b
}
o= *_i32(a,uint32(e)+60)
R=0
C= *_i32(a,uint32(d)+60)
if C==R{U=base.B2i32(o==R)
goto p
}
if o==0{goto b
}
S= *_i32(a,uint32(C)+4)
av= *_i32(a,uint32(o)+4)
if S!=av{goto b
}
aw= *_i32(a,uint32(C))
ax= *_i32(a,uint32(o))
ay=Fn37983(m,aw,ax,S)
a=m.M
if ay==0{T=1
goto q
}
b:T=0
q:U=T
p:if U!=0{goto r
}
V= *_i32(a,uint32(e)+68)
if V!=0{e=V
goto o
}
p=0
f:if p!=0{goto s
}
X=f
t:q=X
r=p+g
e:Y=v-1
if Y!= -1{f=q
u=u-4
v=Y
g=r
goto g
}
j=q
Z=r
goto i
a:p=c
goto f
u:c=Q
goto a
r:W= *_i32(a,uint32(d)+68)
if W!=0{d=W
goto n
}
goto u
s:X=v
goto t
j:E=j+1
if uint32(E)<uint32(D){goto v
}
ad=j
w: *_i32(a,uint32(k)+8)=ad
goto k
v:aa=(D-E)<<2
if aa!=0{goto x
}
y:az= *_i32(a,uint32(k)+8)
ad=az-1
goto w
x:ab= *_i32(a,uint32(k))
ac=2
base.MemoryCopy(m,ab+j<<(uint(ac)%32),ab+E<<(uint(ac)%32),aa)
goto y
l:return
}
func Fn4382(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,x,y,e,h,i,z,j,A,B,k,C,D,E,F,c int32
var f,l,n,G,o,H,I,p,J,K,L,N,d,g,q,r int32
var O,s,P,Q,t,R,S,T,U,u,V,W,X,Y,Z,aa int32
var v,ab,ac,w,ad,ae,af,ag,ah,ai int32
var aj,ak,al int64
_,_,_,_=D,K,S,ah
b=Fn3780(m,l0,88)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b!=0{goto f
}
g:return 0
a:return 0
f: *_i32(a,uint32(b)+84)=l0
y= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=y
e= *_i32(a,uint32(l1))
if e==0{goto h
}
h= *_i32(a,uint32(b))
if h!=0{goto i
}
k=e
j:C= *_i32(a,uint32(l1)+4)
D=Fn3789(m,b,l0,k,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b))
if F==0{goto b
}
c:c=b+32
f= *_i32(a,uint32(l1)+32)
if f==0{goto k
}
l= *_i32(a,uint32(c))
if l!=0{goto l
}
p=f
m:J= *_i32(a,uint32(l1)+36)
K=Fn3789(m,c,l0,p,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(c))
if N==0{goto b
}
d:d=b+40
g= *_i32(a,uint32(l1)+40)
if g==0{goto n
}
q= *_i32(a,uint32(d))
if q!=0{goto o
}
t=g
p:R= *_i32(a,uint32(l1)+44)
S=Fn3789(m,d,l0,t,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(d))
if U==0{goto b
}
e:u=12
V=Fn4363(m,l1+u,b+u,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto b
}
X=int32(*_u16(a,uint32(l1)+48))
*_u16(a,uint32(b)+48)=uint16(X)
Y=int32(*_u8(a,uint32(l1)+50))
*_u8(a,uint32(b)+50)=uint8(Y)
Z=Fn4365(m,l1,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto b
}
v=68
ab=Fn4366(m,l1+v,b+v,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto b
}
w=76
ad=Fn4366(m,l1+w,b+w,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{return b
}
b:Fn4356(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+84)
ah=Fn3782(m,ag,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto g
h:aj= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=aj
goto c
i:i= *_i32(a,uint32(l1)+4)
z= *_i32(a,uint32(b)+4)
if uint32(i)<=uint32(z){goto q
}
Fn3790(m,b,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l1))
k=B
goto j
q:j=i+1
if j==0{goto c
}
base.MemoryCopy(m,h,e,j)
goto c
k:ak= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(c))=ak
goto d
l:n= *_i32(a,uint32(l1)+36)
G= *_i32(a,uint32(b)+36)
if uint32(n)<=uint32(G){goto r
}
Fn3790(m,c,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l1)+32)
p=I
goto m
r:o=n+1
if o==0{goto d
}
base.MemoryCopy(m,l,f,o)
goto d
n:al= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(d))=al
goto e
o:r= *_i32(a,uint32(l1)+44)
O= *_i32(a,uint32(b)+44)
if uint32(r)<=uint32(O){goto s
}
Fn3790(m,d,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l1)+40)
t=Q
goto p
s:s=r+1
if s==0{goto e
}
base.MemoryCopy(m,q,g,s)
goto e
}
func Fn4687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,g,u,v,w,x,y,z,q,P,Q,A,B,C,D,r int32
var E,c,s,h,b,R,d,e,S,T,U,V,F,W,i,j int32
var G,H,I,J,K,L,t,X,Y,N,O,k,Z,l,n,o int32
var p int32
f= *_i32(a,uint32(l2)+4)
g= *_i32(a,uint32(l2))
if uint32(f-g)<uint32(l1){goto f
}
if l1==0{o=g
p=f
goto b
}
C=g
D=f
g:r=l0
E=l1
c=C
s=D
h:h=E-1
b= *_i32(a,uint32(r))
if b&-8==40{goto i
}
if 160<=uint32(b){goto j
}
*_u8(a,uint32(c))=uint8(b)
d:l=c+1
n=s
e:if h!=0{r=r+4
E=h
c=l
s=n
goto h
}
o=l
p=n
b: *_i32(a,uint32(l2)+4)=p
*_i32(a,uint32(l2))=o
return
f:u= *_i32(a,uint32(l2)+24)
v=1
w=f-u-20
x=int32(uint32(w)>>(uint(v)%32))
if uint32(l1)<uint32(x){goto k
}
y=l1
l:z=y+w
q=Fn11479(m,u,v,z,21)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
if q==0{o=g
p=f
goto b
}
Q= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=q
A=20
B=q+A
C=B+(g-Q)-A
D=B+z
goto g
k:y=x
goto l
c:return
i:R=int32(*_u8(a,uint32(b)+uint32(_consts[37])))
*_u8(a,uint32(c))=uint8(R)
goto d
j:d=23246864
e=3
m:S=int32(*_u16(a,uint32(d)))
if b==S{goto n
}
T=int32(*_u16(a,uint32(d+2)))
if b==T{goto o
}
U=int32(*_u16(a,uint32(d+4)))
if b==U{goto p
}
V=int32(*_u16(a,uint32(d+6)))
if b==V{k=e
goto a
}
F=e+4
if F!=99{d=d+8
e=F
goto m
}
*_i32(a,uint32(l2)+4)=s
*_i32(a,uint32(l2))=c
Fn4757(m,b,3465,l2)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
i= *_i32(a,uint32(l2)+4)
j= *_i32(a,uint32(l2))
if uint32(h)<=uint32(i-j){l=j
n=i
goto e
}
G= *_i32(a,uint32(l2)+24)
H=1
I=i-G-20
J=int32(uint32(I)>>(uint(H)%32))
if uint32(h)<uint32(J){goto q
}
K=h
r:L=K+I
t=Fn11479(m,G,H,L,21)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
if t==0{o=j
p=i
goto b
}
Y= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
N=20
O=t+N
l=O+(j-Y)-N
n=O+L
goto e
a:Z=k-96
*_u8(a,uint32(c))=uint8(Z)
goto d
p:k=e-1
goto a
o:k=e-2
goto a
n:k=e-3
goto a
q:K=J
goto r
}
func Fn4721(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,d,j,c,k,l,n,o,p,q,r,s,t,u int32
var v,w,x,y,z,A,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,e,f,aw,ax,ay,b,az int32
_=ax
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
d= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(l0)+28)
*_i64(a,uint32(l0)+28)=0
c= -1
switch j-1{case 0:goto e
case 1:goto f
case 2:goto g
default:}
c:e=0
f= *_i32(a,uint32(l0)+20)
if f==e{b=e
goto a
}
aw= *_i32(a,uint32(l0)+24)
ax=m.T0[f].(func(*base.Module,int32)int32)(m,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
b=e
a:az=m.G0
m.G0=az+32
return b
d:base.Wasm_trap_unreachable()
for{}
g:ad=int32(*_u8(a,uint32(int32(uint32(d)>>12)&63)+uint32(_consts[38])))
ae= *_i32(a,uint32(l0)+24)
af= *_i32(a,uint32(l0)+16)
ag=m.T0[af].(func(*base.Module,int32,int32)int32)(m,ad,ae)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ag<0{b=c
goto a
}
ai=int32(*_u8(a,uint32(int32(uint32(d)>>6)&63)+uint32(_consts[38])))
aj= *_i32(a,uint32(l0)+24)
ak= *_i32(a,uint32(l0)+16)
al=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,ai,aj)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if al<0{b=c
goto a
}
an=int32(*_u8(a,uint32(d&63)+uint32(_consts[38])))
ao= *_i32(a,uint32(l0)+24)
ap= *_i32(a,uint32(l0)+16)
aq=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,an,ao)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if aq<0{b=c
goto a
}
as= *_i32(a,uint32(l0)+24)
at= *_i32(a,uint32(l0)+16)
au=m.T0[at].(func(*base.Module,int32,int32)int32)(m,45,as)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if au<0{b=c
goto a
}
goto c
f:E=int32(*_u8(a,uint32(int32(uint32(d)>>14)&63)+uint32(_consts[38])))
F= *_i32(a,uint32(l0)+24)
G= *_i32(a,uint32(l0)+16)
H=m.T0[G].(func(*base.Module,int32,int32)int32)(m,E,F)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H<0{b=c
goto a
}
J=int32(*_u8(a,uint32(int32(uint32(d)>>8)&63)+uint32(_consts[38])))
K= *_i32(a,uint32(l0)+24)
L= *_i32(a,uint32(l0)+16)
N=m.T0[L].(func(*base.Module,int32,int32)int32)(m,J,K)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N<0{b=c
goto a
}
P=int32(*_u8(a,uint32(int32(uint32(d)>>2)&63)+uint32(_consts[38])))
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,P,Q)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if S<0{b=c
goto a
}
U=int32(*_u8(a,uint32(d<<4&48)+uint32(_consts[38])))
V= *_i32(a,uint32(l0)+24)
W= *_i32(a,uint32(l0)+16)
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,U,V)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X<0{b=c
goto a
}
Z= *_i32(a,uint32(l0)+24)
aa= *_i32(a,uint32(l0)+16)
ab=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,45,Z)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if 0<=ab{goto c
}
b=c
goto a
e:k=int32(*_u8(a,uint32(int32(uint32(d)>>10)&63)+uint32(_consts[38])))
l= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l0)+16)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,k,l)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o<0{b=c
goto a
}
q=int32(*_u8(a,uint32(int32(uint32(d)>>4)&63)+uint32(_consts[38])))
r= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(l0)+16)
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,q,r)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t<0{b=c
goto a
}
v=int32(*_u8(a,uint32(d<<2&60)+uint32(_consts[38])))
w= *_i32(a,uint32(l0)+24)
x= *_i32(a,uint32(l0)+16)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,v,w)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y<0{b=c
goto a
}
A= *_i32(a,uint32(l0)+24)
B= *_i32(a,uint32(l0)+16)
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,45,A)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if 0<=C{goto c
}
b=c
goto a
b:return 0
}
func Fn5233(m*base.Module,l0 int32)int32{a:=m.M
var H,g,I,J,K,L,c,r,N,s,h,t,d,i,O,j int32
var k,l,u,v,w,n,x,o,y,P,Q,b,R,S,z,T int32
var U,p,A,B,e,V,C,W,D,X,E,Y,q int32
var F,G,f,Z int64
H=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if H!=0{q=l0
goto b
}
g= *(*int32)(unsafe.Add(a,_consts[40]))
I= *_i32(a,uint32(g)+152)
if uint32(I)<=uint32(l0){goto f
}
g:F= *_i64(a,uint32(l0)+8)
if F==0{goto h
}
c=g
f=F
i:r=c+144
N= *_i32(a,uint32(c)+144)
s=c+N&base.I32_wrap_i64(f)
h= *_i32(a,uint32(s)+168)
if h!=0{goto j
}
k:P= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(c)+160)
b= *_i32(a,uint32(c)+156)
if uint32(Q-b)<uint32(P&-8+32){goto l
}
S= *_i32(a,uint32(c)+148)
z=1
*_i32(a,uint32(c)+148)=S+z
*_i32(a,uint32(b-4))=h
T=base.I32_div_s(b-r,int32(8))
*_i32(a,uint32(s+168))=T
*_i32(a,uint32(b))=2
U= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=U&512|342
*_i64(a,uint32(b)+8)=f
p= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=p
A=p+z
if A!=0{goto m
}
n: *_i32(a,uint32(c)+156)=b+p&-8+32
e=b
o:V=int32(*_u8(a,uint32(l0)+4))
if V&32==0{goto c
}
C= *_i32(a,uint32(e)+4)
if C&32!=0{goto c
}
W= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+4)=C|32
*_i32(a,uint32(e))=W
c:D= *_i32(a,uint32(l0)+4)
if D&64!=0{goto a
}
X= *_i32(a,uint32(l0))
E=X-1
*_i32(a,uint32(l0))=E
if E!=0{goto a
}
if D&128!=0{goto p
}
Fn11415(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto q
}
a:q=e
b:return q
f:J= *_i32(a,uint32(g)+156)
if uint32(l0)<uint32(J){q=l0
goto b
}
goto g
h:K= *_i32(a,uint32(l0)+16)
G=Fn13773(m,l0+20,K)
a=m.M
*_i64(a,uint32(l0)+8)=G
L= *(*int32)(unsafe.Add(a,_consts[40]))
c=L
f=G
goto i
j:t=h
r:d=r+t<<3
Z= *_i64(a,uint32(d)+8)
if Z!=f{goto d
}
i= *_i32(a,uint32(d)+16)
O= *_i32(a,uint32(l0)+16)
if i!=O{goto d
}
j=0
if i==j{o=j
goto e
}
k=d+20
l=l0+20
u=i
s:v=int32(*_u8(a,uint32(k)))
w=int32(*_u8(a,uint32(l)))
if v==w{goto t
}
o=v-w
e:if o==0{e=d
goto o
}
d:y= *_i32(a,uint32(d-4))
if y!=0{t=y
goto r
}
goto k
t:n=1
x=u-n
if x!=0{k=k+n
l=l+n
u=x
goto s
}
o=j
goto e
l:Fn5134(m,2,8435116,0)
a=m.M
R=m.ExcPending
if R==0{return l0
}
q:return 0
m:B=20
base.MemoryCopy(m,b+B,l0+B,A)
goto n
p:Fn38023(m,l0)
a=m.M
goto a
}
func Fn5363(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,A,B,C,c,D,b,i,j,E,e,F,G,k,l,H int32
var n,f,I,o,J,K,p,q,r,s,t,u,v,L,N,O int32
var P,Q,R,S,T,U,w,d,V,x,W,X,Y,Z,y,aa int32
var ab,g,ac,ad,ae,af,z int32
var ag int64
h=0
A=m.G0
B=m.G4
if A-B<65536{goto f
}
C=m.G0
c=C-16
m.G0=c
D= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(D-8))
*_i64(a,uint32(c)+8)=2
i= *_i32(a,uint32(l0)+28)
if uint32(i-3)<=4294967293{goto g
}
e=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F==6{goto h
}
k=1
l=Fn11520(m,e,k)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if l!=0{n=l
goto d
}
p=e
q=k
r=4
i:s=r
t=9
u=p
v=q
j:Fn11503(m,t,v,0,s,u)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=c+16
return
f:base.Wasm_trap_unreachable()
for{}
c:N= *_i32(a,uint32(b)+60)
if N==0{goto k
}
S=int32(*(*uint16)(unsafe.Add(a,_consts[41])))
*_u16(a,uint32(b)+36)=uint16(S)
T= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(b)+32)=T
U= *_i32(a,uint32(b)+88)
if U!=0{goto l
}
m:Z= *_i32(a,uint32(b))
y= *_i32(a,uint32(Z)+12)
if y==0{goto n
}
ab= *_i32(a,uint32(c)+8)
g=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,b,n,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if g==0{goto o
}
*_i32(a,uint32(l1))=g
af= *_i32(a,uint32(g)+4)
if af&64!=0{goto p
}
z=262
q: *_i32(a,uint32(l1)+8)=z
goto b
g:j=1
Fn11502(m,j,2)
a=m.M
E=m.ExcPending
if E==0{s=0
t=j
u=h
v=h
goto j
}
a:return
d:if i==1{goto c
}
f=l0- -64
I=int32(*_u8(a,uint32(l0)+72))
if I==4{goto r
}
o=2
J=Fn11526(m,f,c+8,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto c
}
p=f
q=o
r=0
goto i
h:G= *_i32(a,uint32(e))
n=G
goto d
r:ag= *_i64(a,uint32(f))
*_i64(a,uint32(c)+8)=ag
goto c
k:O= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(O)+16)
Q= *_i32(a,uint32(P)+4)
*_i32(a,uint32(c))=Q+20
Fn13876(m,0,9022203,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
l:w=0
*_i32(a,uint32(b)+88)=w
d= *_i32(a,uint32(b)+92)
V= *_i32(a,uint32(d))
x=V-1
*_i32(a,uint32(d))=x
if x==w{goto s
}
X= *_i32(a,uint32(d)+4)
if X&-1008!=0{goto e
}
Fn13207(m,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e: *_i32(a,uint32(b)+92)=0
goto m
s:Fn13596(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto e
n:Fn5342(m,b,0,9424061,8843647)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
o:ad=Fn37990(m,b+32,9432357)
a=m.M
if ad!=0{goto t
}
u: *_i32(a,uint32(l1)+8)=2
goto b
t:Fn5343(m,b,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto u
p:z=6
goto q
}
func Fn5421(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,e,v,h,l,w,c,n,x,o,p,i,y,z,A,B int32
var C,D,E,F,G,d,H,q,I,r,J,K,L,N,O,P int32
var f,Q,j,R,S,T,s,U,b int32
var g,V,W,X,Y int64
var k,Z,t float64
u=m.G0
e=u-16
m.G0=e
v=int32(*_u8(a,uint32(l1)+8))
switch v-4{case 0:goto e
default:case 2:goto f
}
f=Fn13649(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if f==0{goto g
}
j=Fn5416(m,l0,f,l2,l1)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
S=int32(*_u8(a,uint32(f)+4))
if S&64!=0{b=j
goto a
}
T= *_i32(a,uint32(f))
s=T-1
*_i32(a,uint32(f))=s
if s!=0{b=j
goto a
}
Fn11415(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
b=j
a:m.G0=e+16
return b
f:N= *_i32(a,uint32(l1))
O=Fn5416(m,l0,N,l2,l1)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
b=O
goto a
e:h= *_i32(a,uint32(l0-8))
g= *_i64(a,uint32(l1))
if l2==0{goto h
}
l=0
if g<0{b=l
goto a
}
W=int64(*_i32(a,uint32(h)+32))
if W<=g{b=l
goto a
}
Fn5384(m,h,e,base.I32_wrap_i64(g),0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c=e
i:n=int32(*_u8(a,uint32(c)+8))
if n!=10{goto j
}
L= *_i32(a,uint32(c))
c=L+8
goto i
h:if!(g<0){V=int64(*_i32(a,uint32(h)+32))
b=base.B2i32(g<V)
goto a
}
b=0
goto a
b:return 0
j:switch n-3{case 0:goto d
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
default:}
q:d=0
c:H=int32(*_u8(a,uint32(e)+9))
if H==0{b=d
goto a
}
q= *_i32(a,uint32(e))
I= *_i32(a,uint32(q))
r=I-1
*_i32(a,uint32(q))=r
if r!=0{b=d
goto a
}
J= *_i32(a,uint32(e))
Fn13802(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
b=d
goto a
p:G= *_i32(a,uint32(c))
Y= *_i64(a,uint32(G)+8)
d=base.B2i32(Y!=0)
goto c
o:B= *_i32(a,uint32(c))
C= *_i32(a,uint32(B)+20)
D= *_i32(a,uint32(C)+72)
if D==3658{goto r
}
E=Fn13669(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
d=E
goto c
n:z= *_i32(a,uint32(c))
A= *_i32(a,uint32(z)+24)
d=base.B2i32(A!=0)
goto c
d:d=1
goto c
m:o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+16)
if 1<uint32(p){goto d
}
i=0
if p==i{d=i
goto c
}
y=int32(*_u8(a,uint32(o)+20))
if y==48{d=i
goto c
}
goto d
l:k= *_f64(a,uint32(c))
if base.F64_ne(k,k)!=0{goto s
}
t=k
t:if base.F64_ne(t,float64(0))!=0{goto d
}
goto q
k:X= *_i64(a,uint32(c))
d=base.B2i32(X!=0)
goto c
s:Fn13644(m,18)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
Z= *_f64(a,uint32(c))
t=Z
goto t
r:d=1
goto c
g:b=0
goto a
}
func Fn5639(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,r,G,e,H,f,b,I,J,g,K,s,L,k,l int32
var t,u,v,h,w,i,x,N,n,O,o,P,Q,y,R,S int32
var T,U,d,V,p,z,W,X,Y,Z,aa,ab,q,A,B,C int32
var ac,ad,D,ae int32
var af,E,j,ag int64
F=m.G0
c=F-16
m.G0=c
r= *_i32(a,uint32(l0)+28)
if r&-2!=2{goto g
}
f=l0+48
b= *(*int32)(unsafe.Add(a,_consts[43]))
I=int32(*_u8(a,uint32(l0)+56))
if I==8{goto h
}
n=b
i:if n!=0{goto j
}
Fn11503(m,9,1,0,18,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=c+16
return
g:Fn11502(m,2,3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
H=m.ExcPending
if H==0{goto b
}
a:return
e:if r==2{goto k
}
p=l0+80
z=int32(*_u8(a,uint32(l0)+88))
if z!=4{goto l
}
E= *_i64(a,uint32(p))
*_i64(a,uint32(c)+8)=E
j=E
m:if j<0{goto n
}
ag=int64(*_u32(a,uint32(d)+16))
if uint64(ag)<uint64(j){goto o
}
q=base.I32_wrap_i64(j)
f:A= *_i32(a,uint32(f))
B= *_i32(a,uint32(A-8))
if B==0{goto p
}
ad= *_i32(a,uint32(A-4))
D=Fn36691(m,B,ad,d+20,q)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if D== -1{goto q
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(D)
goto b
j:T= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,T+20,0,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
c:o=l0- -64
P=int32(*_u8(a,uint32(l0)+72))
if P==6{goto r
}
y=Fn11520(m,o,2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if y!=0{d=y
goto e
}
Fn11503(m,9,2,0,4,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
h:if b==0{goto c
}
J= *_i32(a,uint32(f))
g= *_i32(a,uint32(J)+16)
if g==b{goto c
}
K=int32(*_u8(a,uint32(b)+16))
if K&1!=0{goto s
}
v=g
t:h= *_i32(a,uint32(v)+8)
w=base.B2i32(h==b)
if h==b{i=w
goto d
}
if h!=0{v=h
goto t
}
i=w
d:x=i
u:if x!=0{goto c
}
N= *(*int32)(unsafe.Add(a,_consts[43]))
n=N
goto i
s:s= *_i32(a,uint32(g)+312)
if s==0{goto v
}
L= *_i32(a,uint32(g)+328)
k=L
l=s-1
w:t= *_i32(a,uint32(k))
u=base.B2i32(t==b)
if t==b{i=u
goto d
}
if l!=0{k=k+4
l=l-1
goto w
}
i=u
goto d
v:x=0
goto u
r:Q= *_i32(a,uint32(o))
d=Q
goto e
k:V= *_i32(a,uint32(d)+16)
q=V
goto f
l:if z==1{goto x
}
X=Fn11526(m,p,c+8,3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto y
}
af= *_i64(a,uint32(c)+8)
j=af
goto m
x: *_i64(a,uint32(c)+8)=0
W= *_i32(a,uint32(d)+16)
q=W
goto f
y:Fn11503(m,9,3,0,1,p)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
n:Fn11511(m,3,9434711,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
o:Fn11511(m,3,9527720,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
p:C=0
Fn13876(m,C,9048890,C)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
q: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5741(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,z,A,j,B,C,h,k,D,E,F,e int32
var l,i,n,o,G,p,q,f,c,H,r,g,s,t,u,d int32
var I,J,K int32
var L,N,O,P,Q,R,S int64
_=J
v=m.G0
b=v-16
m.G0=b
w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
x=Fn11538(m,w,9154951,b)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if x== -1{goto d
}
z= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(z))
j= *_i32(a,uint32(A)+24)
if j==0{goto f
}
if 4<uint32(j){goto g
}
Fn5844(m)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
C= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(C))
k= *_i32(a,uint32(h)+20)
if k==0{goto d
}
D= *_i32(a,uint32(h)+8)
E= *_i32(a,uint32(h)+16)
F= *(*int32)(unsafe.Add(a,_consts[44]))
e=E
l=k
i=F
h:n=int32(*_u8(a,uint32(e+8)))
switch n{case 0:t=i
goto e
default:p=e
q=n
case 10:goto i
}
j:if q&255!=6{goto k
}
f=9300115
c= *_i32(a,uint32(p))
H= *_i32(a,uint32(c)+16)
switch H-8{case 0:goto l
default:d=f
case 3:goto m
case 7:goto n
}
a:I= *(*int32)(unsafe.Add(a,_consts[45]))
J=Fn11991(m,I,0,d,0)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
d:m.G0=b+16
return
c:return
f:d=9299836
goto a
g:d=9299694
goto a
e:u=l-1
if u!=0{e=e+(32-D<<2&16)
l=u
i=t
goto h
}
goto d
i:o= *_i32(a,uint32(e))
G=int32(*_u8(a,uint32(o)+16))
p=o+8
q=G
goto j
k:d=9299972
goto a
b:s=g|i
*(*int32)(unsafe.Add(a,_consts[44]))=s
t=s
goto e
n:R= *_i64(a,uint32(c)+20)
S= *_i64(a,uint32(c+27))
if R^5070864409246712659|(S^4993719366249630022)!=0{d=f
goto a
}
g=8
goto b
m:N= *_i64(a,uint32(c)+20)
r=c+23
O= *_i64(a,uint32(r))
if N^6869206888896087378|(O^5283379180784010581)==0{g=2
goto b
}
P= *_i64(a,uint32(c)+20)
Q= *_i64(a,uint32(r))
if P^5647325161550136147|(Q^4993719366686363721)!=0{d=f
goto a
}
g=4
goto b
l:L= *_i64(a,uint32(c)+20)
if L!=5065499905268664400{d=f
goto a
}
g=1
goto b
}
func Fn5995(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,b,e,x,y,z,A,B,h,i,C,f,D,j int32
var E,F,g,G,k,H,I,l,n,o,p,q,r,J,K,L int32
var N,O,P,Q,R,S,T int32
var U,V,s,W,c,d,X,Y,t int64
u=m.G0
v=m.G4
if u-v<65536{goto d
}
w=m.G0
b=w-32
m.G0=b
e= *_i32(a,uint32(l0)+28)
if e==0{goto e
}
h=1
if base.B2i32(e!=h)&base.B2i32(uint32(e)<3)==0{goto f
}
f=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==4{goto g
}
j=1
E=Fn11526(m,f,b+8,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{l=f
n=j
goto h
}
i:g=l0- -64
G=int32(*_u8(a,uint32(l0)+72))
if G==4{goto j
}
k=2
H=Fn11526(m,g,b,k)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto k
}
l=g
n=k
h:o=l
p=n
q=9
l:r=0
Fn11503(m,q,p,r,r,o)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b+32
return
d:base.Wasm_trap_unreachable()
for{}
e:x= *(*int32)(unsafe.Add(a,_consts[46]))
y=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if y==0{goto m
}
n:m.T0[x].(func(*base.Module,int32,int32))(m,b+16,27992992)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
U= *_i64(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=int64(uint64(U)>>1)&2147483647
goto b
m: *(*int32)(unsafe.Add(a,_consts[48]))=0
Fn5958(m)
a=m.M
z=m.ExcPending
if z==0{A=1
*(*uint8)(unsafe.Add(a,_consts[47]))=uint8(A)
goto n
}
a:return
c:d= *_i64(a,uint32(b)+8)
if c<d{goto o
}
L=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if L==0{goto p
}
q:P= *(*int32)(unsafe.Add(a,_consts[48]))
if P==0{goto r
}
S= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[S].(func(*base.Module,int32,int32))(m,b+16,27992992)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Y= *_i64(a,uint32(b)+16)
t=d+base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_add(base.F64_sub(base.F64_convert_i64_s(c),base.F64_convert_i64_s(d)),float64(1)),base.F64_mul(base.F64_convert_i64_u(int64(uint64(Y)>>1)),float64(4.656612873077393e-10))))
s: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=t
goto b
k:W= *_i64(a,uint32(b))
c=W
goto c
f:i=2
Fn11502(m,i,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
o=0
p=0
q=h
goto l
g:V= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=V
goto i
j:s= *_i64(a,uint32(g))
*_i64(a,uint32(b))=s
c=s
goto c
o:Fn11511(m,2,9525646,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
p: *(*int32)(unsafe.Add(a,_consts[48]))=0
Fn5958(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=1
*(*uint8)(unsafe.Add(a,_consts[47]))=uint8(O)
goto q
r:Q= *(*int32)(unsafe.Add(a,_consts[49]))
X=m.T0[Q].(func(*base.Module,int32,int64,int64)int64)(m,27992992,d,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
t=X
goto s
}
func Fn6571(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,u,v,w,b,j,k,c,x,y,z,h,f,A,g,B int32
var C,D,E,F,G,H,l,I,J,K,L,N,O,P,Q,R int32
var S,T,n,U,o,V,W,p,q,X,r,Y,Z,aa,ab,ac int32
var ad,d,s,e int32
var t int64
_=ac
i=0
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
b=w-48
m.G0=b
j=0
*_i32(a,uint32(b)+28)=j
if l2<=j{e=i
goto c
}
k=l2
c=i
f:x=Fn6494(m,l0,b+24,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<0{goto d
}
z= *_i32(a,uint32(b)+24)
switch z-36{case 0:goto g
default:case 6:goto h
case 22:goto i
}
d:p= -1
q= *_i32(a,uint32(b)+28)
if q==0{e=p
goto c
}
Fn11415(m,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=p
c:m.G0=b+48
return e
e:base.Wasm_trap_unreachable()
for{}
j:e=0
goto c
b:s=k-1
if s!=0{k=s
c=d
goto f
}
goto j
k:r= *_i32(a,uint32(b)+28)
if r!=0{goto l
}
ab= *_i32(a,uint32(l1))
ac=Fn13301(m,ab,b+32)
a=m.M
ad=m.ExcPending
if ad==0{d=c
goto b
}
a:return 0
h:O=Fn13254(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=O
Q= *_i32(a,uint32(b)+16)
R=Fn6571(m,l0,b+32,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto k
}
T=int32(*_u8(a,uint32(b)+41))
if T==0{goto d
}
n= *_i32(a,uint32(b)+32)
U= *_i32(a,uint32(n))
o=U-1
*_i32(a,uint32(n))=o
if o!=0{goto d
}
V= *_i32(a,uint32(b)+32)
Fn13802(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto d
i:t= *_i64(a,uint32(b)+16)
l= *_i32(a,uint32(b)+28)
if l!=0{goto m
}
*_i64(a,uint32(b))=t
L=Fn13850(m,b+28,0,9012999,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d=L
goto b
g:h= *_i32(a,uint32(b)+16)
f=Fn6495(m,l0,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g= *_i32(a,uint32(b)+28)
if f==0{goto n
}
if g!=0{goto o
}
*_i32(a,uint32(b)+28)=f
d=h
goto b
n:if g==0{goto p
}
Fn11551(m,l1,g,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+28)
Fn11415(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+28)=0
d=c
goto b
p:e= -1
goto c
o:Fn11556(m,l1,g,c,f,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn11415(m,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+28)
Fn11415(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+28)=0
d=c
goto b
m:Fn11550(m,l1,l,c,t)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+28)
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+28)=0
d=c
goto b
l:Fn11557(m,l1,r,c,b+32)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+28)
Fn11415(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+28)=0
d=c
goto b
}
func Fn7351(m*base.Module){a:=m.M
var k,z,b,l,f,n,A,B,C,D,E,F,o,p,g,q int32
var G,H,I,J,h,d,K,L,r,N,e,O,P,s,Q,c int32
var t,R,u,S,T,v,w,i,x,y,U,j,V,W int32
var X int64
_,_=E,I
k=0
z=m.G0
b=z-192
m.G0=b
l= -1
f=k
n=k
f:if l!=1{goto g
}
g=f
q=n
h:if q==0{goto i
}
j: *(*int32)(unsafe.Add(a,_consts[50]))=g
h=g
k:d= *(*int32)(unsafe.Add(a,_consts[51]))
if d!=0{goto l
}
m:e= *(*int32)(unsafe.Add(a,_consts[52]))
if e!=0{goto n
}
o:c= *(*int32)(unsafe.Add(a,_consts[53]))
if c==0{goto p
}
t= *_i32(a,uint32(c)+4)
if t&64!=0{goto b
}
R= *_i32(a,uint32(c))
u=R-1
*_i32(a,uint32(c))=u
if u!=0{goto b
}
if t&128!=0{goto q
}
*_i32(a,uint32(b)+188)=h
Fn11415(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b: *(*int64)(unsafe.Add(a,_consts[53]))=0
p: *(*int32)(unsafe.Add(a,_consts[54]))=1
m.G0=b+192
return
a:T=int32(m.ExcTag)
X=int64(m.ExcVals[0])
m.ExcPending=0
if T==0{goto r
}
m.ExcPending=1
s:return
g:A=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if A!=0{goto t
}
u:C= *(*int32)(unsafe.Add(a,_consts[56]))
if C==0{goto v
}
w:E=28089328
F= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=b+16
o=b+16
p=b+12
if p==0{goto x
}
*_i32(a,uint32(o)+4)=1
*_i32(a,uint32(o))=p
g=F
q=0
goto h
t: *_i32(a,uint32(b)+188)=f
Fn13803(m,27997200)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[55]))=0
goto u
v:D=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if D&1==0{h=f
goto k
}
goto w
x:base.Wasm_trap_unreachable()
for{}
i: *_i32(a,uint32(b)+188)=g
G= *(*int32)(unsafe.Add(a,_consts[58]))
H= *_i32(a,uint32(G)+8)
I=m.T0[H].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto j
l:K=int32(*_u8(a,uint32(d)+4))
if K&64!=0{goto c
}
L= *_i32(a,uint32(d))
r=L-1
*_i32(a,uint32(d))=r
if r!=0{goto c
}
*_i32(a,uint32(b)+188)=h
Fn11415(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c: *(*int32)(unsafe.Add(a,_consts[51]))=0
goto m
n:O=int32(*_u8(a,uint32(e)+4))
if O&64!=0{goto d
}
P= *_i32(a,uint32(e))
s=P-1
*_i32(a,uint32(e))=s
if s!=0{goto d
}
*_i32(a,uint32(b)+188)=h
Fn11415(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[52]))=0
goto o
q:Fn38023(m,c)
a=m.M
goto b
r:v=int32(X)
m.G0=b
w= *_i32(a,uint32(v+4))
i= *_i32(a,uint32(v))
x=b+12
y= *_i32(a,uint32(i)+4)
if y==0{goto e
}
if x==0{goto e
}
U= *_i32(a,uint32(i))
if U==x{goto y
}
j=0
z:if j!=0{goto A
}
Fn14365(m,i,w)
a=m.M
W=m.ExcPending
if W!=0{goto s
}
base.Wasm_trap_unreachable()
for{}
e:base.Wasm_trap_unreachable()
for{}
y:j=y
goto z
A:V= *_i32(a,uint32(b)+188)
l=j
f=V
n=w
goto f
}
func Fn7472(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var H,I,J,g,K,t,h,u,L,v,j,N,k,O,P,c int32
var d,Q,w,R,x,y,b,z,l,A,n,o,B,S,C,i int32
var T,U,V,p,q,W,X,Y,r,Z,aa,e,f,ab,D,ac int32
var ad,ae,af,E,F,s,ag,G int32
H=m.G0
I=m.G4
if H-I<65536{goto f
}
J=m.G0
g=J-16
m.G0=g
K= *_i32(a,uint32(l0)+4)
if K!=1{goto b
}
t= *_i32(a,uint32(l0)+48)
if t!=0{goto g
}
h:if l2==0{goto e
}
y= *_i32(a,uint32(l0)+44)
if y==0{goto e
}
b=y
i:z= *_i32(a,uint32(b)+36)
if z==0{goto c
}
l= *_i32(a,uint32(z)+8)
A=9437078
if l==A{goto j
}
if l==0{goto k
}
n=l
o=A
l:B=int32(*_u8(a,uint32(n)))
S=int32(*_u8(a,uint32(o)))
if B!=S{goto m
}
C=1
if B!=0{n=n+C
o=o+C
goto l
}
i=1
d:if i==0{goto c
}
T= *_i32(a,uint32(b)+36)
U= *_i32(a,uint32(T)+12)
if U!=0{goto n
}
p=9844351
o:q=Fn449(m,b,g+15)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l3))
Y=Fn37997(m,p)
a=m.M
r=Fn13295(m,X,p,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=int32(*_u8(a,uint32(r)+8))
if aa==1{goto p
}
q:ad=int32(*_u8(a,uint32(g)+15))
if ad!=1{goto c
}
ae= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[ae].(func(*base.Module,int32))(m,q)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c:E= *_i32(a,uint32(b)+24)
if E!=0{b=E
goto i
}
e:if l1==0{goto b
}
F= *_i32(a,uint32(l0)+12)
if F==0{goto b
}
s=F
r:Fn7472(m,s,1,l2,l3)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
G= *_i32(a,uint32(s)+24)
if G!=0{s=G
goto r
}
b:m.G0=g+16
return
f:base.Wasm_trap_unreachable()
for{}
g:h=t
s:u= *_i32(a,uint32(h)+8)
L= *_i32(a,uint32(l3))
v= *_i32(a,uint32(h)+12)
if v!=0{goto t
}
j=9844351
u:N=Fn37997(m,j)
a=m.M
k=Fn13295(m,L,j,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=int32(*_u8(a,uint32(k)+8))
if P==1{goto v
}
w:x= *_i32(a,uint32(h))
if x!=0{h=x
goto s
}
goto h
t:j=v
goto u
a:return
v:c=Fn37997(m,u)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
w=d+20
if c!=0{goto x
}
y:R=0
*_u8(a,uint32(c+w))=uint8(R)
*_i32(a,uint32(k)+8)=262
*_i32(a,uint32(k))=d
goto w
x:base.MemoryCopy(m,w,u,c)
goto y
j:i=1
goto d
k:i=0
goto d
m:i=0
goto d
n:V= *_i32(a,uint32(b)+8)
p=V
goto o
p:e=Fn37997(m,q)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
D=f+20
if e!=0{goto z
}
A:ac=0
*_u8(a,uint32(e+D))=uint8(ac)
*_i32(a,uint32(r)+8)=262
*_i32(a,uint32(r))=f
goto q
z:base.MemoryCopy(m,D,q,e)
goto A
}
func Fn7664(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,b,O,p,h,P,q,Q,R,i,j,S,r,T,s,c int32
var t,U,V,u,v,W,X,Y,Z,aa,w,x,ab,d,ac,y int32
var e,z,ad,ae,A,k,B,C,af,ag,ah,ai,aj,D,f,E int32
var ak,al,F,l,am,an,ao,ap,aq,G,g,H,ar,as,I,n int32
var at,au,av,o,aw,ax,J,ay,az,K int32
var L int64
_=ay
N=m.G0
b=N-80
m.G0=b
O=Fn37997(m,l1)
a=m.M
p=Fn37984(m,l1,58,O+1)
a=m.M
if p!=0{goto h
}
h=l1
i:P=Fn37997(m,h)
a=m.M
q=Fn13251(m,l0- -64,h,P)
a=m.M
if q!=0{goto j
}
*_i32(a,uint32(b)+48)=l1
Fn13870(m,1,9568958,b+48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
i=0
k:j=Fn11440(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
r=0
Fn13253(m,j,r,5795,r)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
s= *_i32(a,uint32(i)+12)
if s!=0{goto l
}
m:m.G0=b+80
return j
h:h=p+1
goto i
j:Q= *_i32(a,uint32(q))
i=Q
goto k
a:return 0
l:c=s
n:t= *_i32(a,uint32(c)+36)
if t==0{goto b
}
U= *_i32(a,uint32(t)+8)
V=Fn37990(m,U,9437354)
a=m.M
if V==0{goto b
}
u= *_i32(a,uint32(c)+8)
if u!=0{goto o
}
v=9844351
p: *_i32(a,uint32(b)+32)=v
Fn13870(m,1,9336662,b+32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:X=Fn7686(m,c,8727533,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto q
}
r:K= *_i32(a,uint32(c)+24)
if K!=0{c=K
goto n
}
goto m
o:v=u
goto p
q:Z=Fn7686(m,c,8472201,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto s
}
t:d=Fn11435(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
L=0
*_i64(a,uint32(d)+8)=L
*_i64(a,uint32(d))=L
y= *_i32(a,uint32(c)+44)
if y!=0{goto u
}
v:k=0
w:if k==0{goto x
}
y:ag= *_i32(a,uint32(k)+12)
ah= *_i32(a,uint32(ag)+40)
ai=Fn11471(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(d)+12)=ai
D= *_i32(a,uint32(c)+44)
if D!=0{goto z
}
A:l=0
B:if l!=0{goto C
}
G= *_i32(a,uint32(c)+44)
if G!=0{goto D
}
c:n=0
E:if n==0{goto d
}
at= *_i32(a,uint32(l0))
au= *_i32(a,uint32(n)+12)
av= *_i32(a,uint32(au)+40)
o=Fn7673(m,at,c,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(d)+4)=o
if o==0{goto d
}
ax= *_i32(a,uint32(o)+28)
J=ax
F: *_i32(a,uint32(d)+8)=J
d: *_i32(a,uint32(b)+72)=13
*_i32(a,uint32(b)+64)=d
ay=Fn13301(m,j,b- -64)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto r
s:w= *_i32(a,uint32(c)+8)
if w!=0{goto G
}
x=9844351
H: *_i32(a,uint32(b)+16)=x
Fn13870(m,1,9336726,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto t
G:x=w
goto H
u:e=y
I:z= *_i32(a,uint32(e)+8)
if z==0{goto e
}
ad=Fn37990(m,z,8939413)
a=m.M
if ad!=0{goto e
}
ae= *_i32(a,uint32(e)+36)
if 0|ae==0{k=e
goto w
}
e:A= *_i32(a,uint32(e)+24)
if A!=0{e=A
goto I
}
goto v
x:B= *_i32(a,uint32(i)+8)
if B!=0{goto J
}
C=9844351
K: *_i32(a,uint32(b))=C
Fn13870(m,1,9570618,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto y
J:C=B
goto K
z:f=D
L:E= *_i32(a,uint32(f)+8)
if E==0{goto f
}
ak=Fn37990(m,E,8922776)
a=m.M
if ak!=0{goto f
}
al= *_i32(a,uint32(f)+36)
if 0|al==0{l=f
goto B
}
f:F= *_i32(a,uint32(f)+24)
if F!=0{f=F
goto L
}
goto A
C:am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(l)+12)
ao= *_i32(a,uint32(an)+40)
ap=Fn7635(m,am,c,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
J=ap
goto F
D:g=G
M:H= *_i32(a,uint32(g)+8)
if H==0{goto g
}
ar=Fn37990(m,H,8492641)
a=m.M
if ar!=0{goto g
}
as= *_i32(a,uint32(g)+36)
if 0|as==0{n=g
goto E
}
g:I= *_i32(a,uint32(g)+24)
if I!=0{g=I
goto M
}
goto c
goto c
}
func Fn7890(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,U,V,W,X,Y,t,y,z,A,Z,d,B,aa,ab int32
var o,ac,ad,h,i,ae,C,af,ag,D,ah,ai,aj,u,ak,al int32
var am,an,c,E,ao,v,j,ap,F,G,p,w,H,k,x,I int32
var aq,ar,J,as,K,L,at,l,f,au,q,av,aw,ax,N,ay int32
var az,aA,O,aB,n,g,aC,r,aD,aE,aF,P int32
var Q,s,R,S,aG,T int64
_,_=am,az
e=m.G0
b=(e-448)& -64
m.G0=b
U= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+40)=b+52
*_i32(a,uint32(b)+36)=b+56
*_i32(a,uint32(b)+32)=b+60
V=Fn11538(m,U,8527592,b+32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V== -1{goto b
}
t= *_i32(a,uint32(b)+60)
y=int32(*_u8(a,uint32(t)+8))
if y==10{goto c
}
d=t
B=y
d:if B&255!=6{goto e
}
o= *_i32(a,uint32(d))
ac=int32(*_u8(a,uint32(d)+9))
if ac!=0{goto f
}
g:h= *_i32(a,uint32(o)+16)
i=Fn11462(m,(h+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
C=i+20
if h!=0{goto h
}
i:af=0
*_u8(a,uint32(h+C))=uint8(af)
ag=int32(*_u8(a,uint32(d)+9))
if ag!=0{goto j
}
k: *_i32(a,uint32(d))=i
*_i32(a,uint32(d)+8)=262
ai= *_i32(a,uint32(b)+60)
aj= *_i32(a,uint32(ai))
u=aj
l:ak= *_i32(a,uint32(u)+16)
if ak!=384{goto m
}
c=b- -64
E=u+20
base.MemoryCopy(m,c,E,int32(384))
ao= *_i32(a,uint32(b)+56)
Q=int64(*_u32(a,uint32(b)+52))
if Q!=0{goto n
}
o:L=0
p:if L!=0{goto q
}
O=b- -64
base.MemoryCopy(m,E,O,int32(384))
aB=m.G0
n=aB-16
*_i32(a,uint32(n)+12)=O
g=0
r:aC= *_i32(a,uint32(n)+12)
r=0
*_u8(a,uint32(aC+g))=uint8(r)
aD= *_i32(a,uint32(n)+12)
*_u8(a,uint32(aD+g+1))=uint8(r)
aE= *_i32(a,uint32(n)+12)
*_u8(a,uint32(aE+g+2))=uint8(r)
aF= *_i32(a,uint32(n)+12)
*_u8(a,uint32(aF+g+3))=uint8(r)
P=g+4
if 384!=P{g=P
goto r
}
*_i32(a,uint32(l1)+8)=3
m.G0=e
return
a:return
b:X= *(*int32)(unsafe.Add(a,_consts[6]))
Fn7880(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
m.G0=e
return
c:z= *_i32(a,uint32(t))
A=z+8
*_i32(a,uint32(b)+60)=A
Z=int32(*_u8(a,uint32(z)+16))
d=A
B=Z
goto d
e:aa= *(*int32)(unsafe.Add(a,_consts[60]))
Fn11514(m,aa,1,8892568,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
m.G0=e
return
f:ad= *_i32(a,uint32(o))
if uint32(ad)<2{u=o
goto l
}
goto g
h:base.MemoryCopy(m,C,o+20,h)
goto i
j:D= *_i32(a,uint32(d))
ah= *_i32(a,uint32(D))
*_i32(a,uint32(D))=ah-1
goto k
m:al= *(*int32)(unsafe.Add(a,_consts[60]))
am=Fn11970(m,al,8825828,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
m.G0=e
return
n:v=c+96
j=c+352
ap= *_i32(a,uint32(j))
F=c- -64
G=c+72
p=ao
s=Q
w=ap
s:H=v+w
k=256-w
R=base.I64_extend_i32_u(k)
if uint64(s)<=uint64(R){goto t
}
if k!=0{goto u
}
v:ar= *_i32(a,uint32(j))
*_i32(a,uint32(j))=ar+k
S= *_i64(a,uint32(F))
*_i64(a,uint32(F))=S+128
aG= *_i64(a,uint32(G))
*_i64(a,uint32(G))=aG+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(S)))
Fn36902(m,c,v)
a=m.M
J=128
base.MemoryCopy(m,v,c+224,J)
as= *_i32(a,uint32(j))
K=as-J
*_i32(a,uint32(j))=K
T=s-R
if T!=0{p=p+k
s=T
w=K
goto s
}
goto o
t:x=base.I32_wrap_i64(s)
if x!=0{goto w
}
x:I=c+352
aq= *_i32(a,uint32(I))
*_i32(a,uint32(I))=aq+x
L=0
goto p
w:base.MemoryCopy(m,H,p,x)
goto x
u:base.MemoryCopy(m,H,p,k)
goto v
q:at=m.G0
l=at-16
*_i32(a,uint32(l)+12)=b- -64
f=0
y:au= *_i32(a,uint32(l)+12)
q=0
*_u8(a,uint32(au+f))=uint8(q)
av= *_i32(a,uint32(l)+12)
*_u8(a,uint32(av+f+1))=uint8(q)
aw= *_i32(a,uint32(l)+12)
*_u8(a,uint32(aw+f+2))=uint8(q)
ax= *_i32(a,uint32(l)+12)
*_u8(a,uint32(ax+f+3))=uint8(q)
N=f+4
if 384!=N{f=N
goto y
}
ay= *(*int32)(unsafe.Add(a,_consts[60]))
az=Fn11970(m,ay,8647430,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
m.G0=e
return
}
func Fn7909(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,v,w,x,y,z,A,i,B,C,D,c,E int32
var d,f,k,F,l,G,n,g,o,h,p,H,I,J,K,L int32
var q,N int32
var r,e,j,O int64
_,_=C,K
s=m.G0
b=s-48
m.G0=b
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+44
u=Fn11538(m,t,8549570,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto f
}
y= *_i32(a,uint32(b)+24)
if y!=32{goto g
}
i= *_i32(a,uint32(b)+28)
if 4294967271<=uint32(i){goto h
}
c=Fn11462(m,(i+28)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c)+16)=i
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d=c+20
f=b+32
k= *_i32(a,uint32(b)+44)
F= *_i32(a,uint32(b)+40)
r=int64(*_u32(a,uint32(b)+28))
if uint64(r)<64{goto c
}
e=r+ -64
if 4294967231<uint64(e){goto c
}
l=k- -64
G=Fn37000(m,k,l,e,F)
a=m.M
if G==0{goto i
}
if d==0{goto c
}
n=base.I32_wrap_i64(e)
if n==0{goto c
}
base.MemoryFill(m,d,int32(0),n)
c:if f==0{h= -1
goto d
}
*_i64(a,uint32(f))=0
p= -1
j:if p!=0{goto k
}
j= *_i64(a,uint32(b)+32)
if uint64(j)<=4294967270{goto l
}
e:Fn11415(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[60]))
K=Fn11970(m,J,8435638,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+48
return
a:return
f:w= *(*int32)(unsafe.Add(a,_consts[6]))
Fn7880(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:z= *(*int32)(unsafe.Add(a,_consts[60]))
Fn11514(m,z,2,8838962,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:B= *(*int32)(unsafe.Add(a,_consts[60]))
C=Fn11970(m,B,8435638,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
d:p=h
goto j
i:if f!=0{goto m
}
n:g=0
if d==g{h=g
goto d
}
o=base.I32_wrap_i64(e)
if o==0{h=g
goto d
}
base.MemoryCopy(m,d,l,o)
h=g
goto d
m: *_i64(a,uint32(f))=e
goto n
k:Fn11415(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
o: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
q=base.I32_wrap_i64(j)
*_i32(a,uint32(c)+16)=q
N=0
*_u8(a,uint32(q+d))=uint8(N)
goto b
l:O=int64(*_u32(a,uint32(b)+28))
if uint64(j)<=uint64(O){goto o
}
goto e
goto e
}
func Fn7916(m*base.Module,l0 int32,l1 int32){a:=m.M
var aV,b,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,j,y,d int32
var a7,z,A,B,a8,a9,k,e,ba,c,C,bb,D,bc,E,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,F,l,G,H,I,J,K int32
var n,o,p,L,N,O,P,Q,R,S,T,f,U,V,g,W int32
var X,h,Y,Z,i,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var al,am,an,ao,ap,aq,ar,as,at,au,av,aw,q,r,ax,ay int32
var az,aA,aB,aC,aD,aE,s,t,aF,aG,aH,aI,aJ,aK,aL,u int32
var v,aM,aN,aO,aP,aQ,aR,w,x,aS,aT,bn,bo,aU,bp,bq int32
var br,bs,bt,bu int32
var bv,bw int64
_=br
aV=m.G0
b=aV-80
m.G0=b
aW= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+40))=b+52
*_i32(a,uint32(b+36))=b+76
*_i32(a,uint32(b+32))=b+56
*_i32(a,uint32(b)+28)=b+44
*_i32(a,uint32(b)+24)=b+68
*_i32(a,uint32(b)+20)=b+48
*_i32(a,uint32(b)+16)=b+72
aX=Fn11538(m,aW,8570543,b+16)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX== -1{goto d
}
a1= *_i32(a,uint32(b)+44)
if a1!=24{goto e
}
a4= *_i32(a,uint32(b)+52)
if a4!=32{goto f
}
j= *_i32(a,uint32(b)+48)
y=(j+28)& -8
if uint32(y)<uint32(j){goto g
}
d=Fn11462(m,y)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(d)+16)=j
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
z=20
A=d+z
B=A+j
a8=0
*_u8(a,uint32(B))=uint8(a8)
a9= *_i32(a,uint32(b)+72)
bv=int64(*_u32(a,uint32(b)+48))
k= *_i32(a,uint32(b)+68)
bw= *_i64(a,uint32(b)+56)
e= *_i32(a,uint32(b)+76)
ba=m.G0
c=ba-32
m.G0=c
C=12
bb= *_i32(a,uint32(k+C))
D=8
bc= *_i32(a,uint32(k+D))
E=4
bd= *_i32(a,uint32(k+E))
be= *_i32(a,uint32(e+28))
bf= *_i32(a,uint32(e+24))
bg= *_i32(a,uint32(e+z))
bh= *_i32(a,uint32(e+16))
bi= *_i32(a,uint32(e+C))
bj= *_i32(a,uint32(e+D))
bk= *_i32(a,uint32(e+E))
bl= *_i32(a,uint32(k))
bm= *_i32(a,uint32(e))
F=bl
l=bm
G=857760878
H=1634760805
I=2036477234
J=bb
K=bd
n=bi
o=bj
p=bk
L=be
N=bf
O=bh
P=1797285236
Q=bc
R=bg
S=10
h:T=l+H
f=16
U=base.I32_rotl(F^T,f)
V=U+O
g=12
W=base.I32_rotl(V^l,g)
X=W+T
h=8
Y=base.I32_rotl(X^U,h)
Z=Y+V
i=7
aa=base.I32_rotl(Z^W,i)
ab=n+P
ac=base.I32_rotl(J^ab,f)
ad=ac+L
ae=base.I32_rotl(ad^n,g)
af=ae+ab
ag=aa+af
ah=I+o
ai=base.I32_rotl(Q^ah,f)
aj=ai+N
ak=base.I32_rotl(aj^o,g)
al=ak+ah
am=base.I32_rotl(al^ai,h)
an=base.I32_rotl(ag^am,f)
ao=G+p
ap=base.I32_rotl(K^ao,f)
aq=ap+R
ar=base.I32_rotl(aq^p,g)
as=ar+ao
at=base.I32_rotl(as^ap,h)
au=at+aq
av=an+au
aw=base.I32_rotl(av^aa,g)
q=aw+ag
r=base.I32_rotl(q^an,h)
ax=r+av
ay=base.I32_rotl(ac^af,h)
az=ay+ad
aA=base.I32_rotl(az^ae,i)
aB=aA+al
aC=base.I32_rotl(aB^at,f)
aD=aC+Z
aE=base.I32_rotl(aD^aA,g)
s=aE+aB
t=base.I32_rotl(s^aC,h)
aF=t+aD
aG=aj+am
aH=base.I32_rotl(aG^ak,i)
aI=aH+as
aJ=base.I32_rotl(aI^Y,f)
aK=aJ+az
aL=base.I32_rotl(aK^aH,g)
u=aL+aI
v=base.I32_rotl(u^aJ,h)
aM=v+aK
aN=base.I32_rotl(ar^au,i)
aO=aN+X
aP=base.I32_rotl(aO^ay,f)
aQ=aP+aG
aR=base.I32_rotl(aQ^aN,g)
w=aR+aO
x=base.I32_rotl(w^aP,h)
aS=x+aQ
aT=S-1
if aT!=0{F=v
l=base.I32_rotl(ax^aw,i)
G=u
H=w
I=s
J=x
K=t
n=base.I32_rotl(aF^aE,i)
o=base.I32_rotl(aM^aL,i)
p=base.I32_rotl(aS^aR,i)
L=aM
N=aS
O=aF
P=q
Q=r
R=ax
S=aT
goto h
}
*_i32(a,uint32(c))=w
*_i32(a,uint32(c+28))=x
*_i32(a,uint32(c+24))=r
*_i32(a,uint32(c+20))=t
*_i32(a,uint32(c+16))=v
*_i32(a,uint32(c+12))=q
*_i32(a,uint32(c+8))=s
*_i32(a,uint32(c+4))=u
bn=Fn37003(m,A,a9,bv,k+16,bw,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
m.G0=c+32
if bn!=0{goto i
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
bt=0
*_u8(a,uint32(B))=uint8(bt)
b:m.G0=b+80
return
g: *_i32(a,uint32(b))=j
Fn13872(m,1,9517805,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
d:aZ= *(*int32)(unsafe.Add(a,_consts[6]))
Fn7880(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
e:a2= *(*int32)(unsafe.Add(a,_consts[60]))
Fn11514(m,a2,2,8840224,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
f:a5= *(*int32)(unsafe.Add(a,_consts[60]))
Fn11514(m,a5,3,8838582,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
i:aU= *_i32(a,uint32(d)+4)
if aU&64!=0{goto c
}
if aU&128!=0{goto j
}
Fn11415(m,d)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
c:bq= *(*int32)(unsafe.Add(a,_consts[60]))
br=Fn11970(m,bq,8647430,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto b
j:Fn38023(m,d)
a=m.M
goto c
}
func Fn7961(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,d,v,w,x,y,z,j,k,l,n,A,e,o,B,C int32
var i,D,E,f,g,F,p,G,H,q,I,J,K,h,L,N int32
var O,P,Q,r,b,c,s,t int32
var R,S,T,U,V,W,X,Y,Z,aa int64
_=O
u=m.G0
d=u-16
m.G0=d
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d))=d+12
w=Fn11538(m,v,8391991,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto c
}
j= *_i32(a,uint32(d)+12)
k=int32(*_u8(a,uint32(j)+8))
if k==10{goto d
}
e=j
o=k
e:if o&255!=6{goto f
}
i= *_i32(a,uint32(e))
D=int32(*_u8(a,uint32(e)+9))
if D!=0{goto g
}
h:f= *_i32(a,uint32(i)+16)
g=Fn11462(m,(f+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
p=g+20
if f!=0{goto i
}
j:G=0
*_u8(a,uint32(f+p))=uint8(G)
H=int32(*_u8(a,uint32(e)+9))
if H!=0{goto k
}
l: *_i32(a,uint32(e))=g
*_i32(a,uint32(e)+8)=262
J= *_i32(a,uint32(d)+12)
K= *_i32(a,uint32(J))
h=K
m:L= *_i32(a,uint32(h)+16)
if L!=52{goto n
}
Q=m.G0
r=48
b=Q-r
m.G0=b
c=h+20
R= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=R
S= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=S
T= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=T
U= *_i64(a,uint32(c))
*_i64(a,uint32(b))=U
s=h+56
V= *_i64(a,uint32(s))
*_i64(a,uint32(b)+32)=V
t=h+52
Fn37007(m,b,b,t,c)
a=m.M
*_i32(a,uint32(t))=1
W= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+24)=W
X= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+16)=X
Y= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=Y
Z= *_i64(a,uint32(b))
*_i64(a,uint32(c))=Z
aa= *_i64(a,uint32(b)+32)
*_i64(a,uint32(s))=aa
m.G0=b+r
b:m.G0=d+16
return
a:return
c:y= *(*int32)(unsafe.Add(a,_consts[6]))
Fn7880(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
d:l= *_i32(a,uint32(j))
n=l+8
*_i32(a,uint32(d)+12)=n
A=int32(*_u8(a,uint32(l)+16))
e=n
o=A
goto e
f:B= *(*int32)(unsafe.Add(a,_consts[60]))
Fn11514(m,B,1,8892568,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
g:E= *_i32(a,uint32(i))
if uint32(E)<2{h=i
goto m
}
goto h
i:base.MemoryCopy(m,p,i+20,f)
goto j
k:q= *_i32(a,uint32(e))
I= *_i32(a,uint32(q))
*_i32(a,uint32(q))=I-1
goto l
n:N= *(*int32)(unsafe.Add(a,_consts[60]))
O=Fn11970(m,N,8825828,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
goto b
}
func Fn8323(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,r,s,e,f,t,j,u,v,w,x,y,z,A,B int32
var C,D,E,F,G,H,I,J,g,K,L,N,h,O,i,k int32
var P,Q,c,R,S,T,U,l,V,n,W,X,o,Y,Z,aa int32
var ab,ac,ad,p,ae,q,af,ag,ah,ai int32
var aj int64
_,_,_,_,_,_=v,y,H,Z,ab,ah
d=m.G0
b=d+ -64
m.G0=b
r= *_i32(a,uint32(l0)+28)
if r!=0{goto d
}
e= *_i32(a,uint32(l0)+16)
f=e-16
t= *_i32(a,uint32(f))
j= *_i32(a,uint32(t)+20)
if j&1!=0{goto e
}
if j&2!=0{goto f
}
A=Fn13254(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=A
C=Fn13540(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn13279(m,C)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=E
G= *_i32(a,uint32(l1))
H=Fn13301(m,G,d+-48)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(f))
g= *_i32(a,uint32(J)+16)
K=Fn13254(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=K
aj=int64(*_i32(a,uint32(e-12)))
Fn11550(m,b,8577833,5,aj)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h=Fn13257(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=h
if 0<g{goto g
}
h:Fn11557(m,b,8537979,13,d+-16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l1))
ah=Fn13301(m,ag,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b:m.G0=b- -64
return
d:Fn11501(m)
a=m.M
s=m.ExcPending
if s==0{goto b
}
a:return
e:u= *(*int32)(unsafe.Add(a,_consts[61]))
v=Fn11970(m,u,9477748,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f:x= *(*int32)(unsafe.Add(a,_consts[61]))
y=Fn11970(m,x,9479006,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
g:i=0
i:k= *_i32(a,uint32(f))
P= *_i32(a,uint32(k))
Q= *_i32(a,uint32(k)+28)
c=P+Q*i
if l2!=0{goto j
}
ab=Fn13301(m,h,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=int32(*_u8(a,uint32(c)+9))
if ad==0{goto c
}
p= *_i32(a,uint32(c))
ae= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ae+1
c:q=i+1
if g!=q{i=q
goto i
}
goto h
j:R=Fn13254(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=R
Fn11557(m,d+-32,9147760,4,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=int32(*_u8(a,uint32(c)+9))
if U!=0{goto k
}
l:n=c+16
Fn11557(m,d+-32,8396805,8,n)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=int32(*_u8(a,uint32(c)+25))
if X!=0{goto m
}
n:Z=Fn13301(m,h,d+-32)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
k:l= *_i32(a,uint32(c))
V= *_i32(a,uint32(l))
*_i32(a,uint32(l))=V+1
goto l
m:o= *_i32(a,uint32(n))
Y= *_i32(a,uint32(o))
*_i32(a,uint32(o))=Y+1
goto n
}
func Fn8569(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,b,c,z,k,l,d,A,n,o,B,C,e,D,p,E int32
var F,G,f,g,H,q,r,h,I,s,t,J,K,L,N,O int32
var u,P,Q,v int32
var R,S,T,U,V,W,i,w,X,Y,j,x int64
_,_=B,J
y=m.G0
b=y-48
m.G0=b
c= *_i32(a,uint32(l0)+24)
if c==0{goto c
}
*_i32(a,uint32(b)+16)=c
z=int32(*_u8(a,uint32(c)+4))
if z&64!=0{goto d
}
k=262
e:l=k
f: *_i32(a,uint32(b)+24)=l
d= *_i32(a,uint32(l1)+24)
if d==0{goto g
}
*_i32(a,uint32(b)+32)=d
A=int32(*_u8(a,uint32(d)+4))
if A&64!=0{goto h
}
n=262
i:o=n
j: *(*int32)(unsafe.Add(a,_consts[62]))=2
*_i32(a,uint32(b)+40)=o
*(*int32)(unsafe.Add(a,_consts[63]))=b+16
*(*int32)(unsafe.Add(a,_consts[64]))=b
B=Fn12021(m,28000792,28000840)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=int32(*_u8(a,uint32(b)+8))
if e&254!=2{u=e
goto b
}
D=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if D==0{goto k
}
f=e
l:if f&255!=2{u=f
goto b
}
g= *_i32(a,uint32(l1)+24)
if g==0{goto m
}
*_i32(a,uint32(b)+16)=g
H=int32(*_u8(a,uint32(g)+4))
if H&64!=0{goto n
}
q=262
o:r=q
p: *_i32(a,uint32(b)+24)=r
h= *_i32(a,uint32(l0)+24)
if h==0{goto q
}
*_i32(a,uint32(b)+32)=h
I=int32(*_u8(a,uint32(h)+4))
if I&64!=0{goto r
}
s=262
s:t=s
t: *_i32(a,uint32(b)+40)=t
J=Fn12021(m,28000792,28000840)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(b)+8))
if L==4{goto u
}
W=Fn13641(m,b,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn13803(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i=W
v:w=0
v=base.B2i32(i<w)-base.B2i32(w<i)
w:m.G0=b+48
return v
c:R= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=R
l=4
goto f
d:k=6
goto e
g:S= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+32)=S
o=4
goto j
h:n=6
goto i
a:return 0
b:if u&255==4{goto x
}
Y=Fn13641(m,b,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn13803(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j=Y
y:x=0
v=base.B2i32(x<j)-base.B2i32(j<x)
goto w
k:p=0
Fn10898(m,p,8192,8698587,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=1
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(F)
G=int32(*_u8(a,uint32(b)+8))
f=G
goto l
m:T= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=T
r=4
goto p
n:q=6
goto o
q:U= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+32)=U
t=4
goto t
r:s=6
goto s
u:V= *_i64(a,uint32(b))
i=V
goto v
x:X= *_i64(a,uint32(b))
j=X
goto y
}
func Fn9200(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,F,d,G,n,H,o,I,J,f,K,L,N,O,p,q int32
var r,s,t,u,v,w,P,g,h,i,j,Q,k,R,S,c int32
var x,y,l,z,A,B,T,U,V,C,W,b,X,Y,Z,aa int32
var D,ab,ac,E int32
e=0
F=m.G0
d=F-16
m.G0=d
*_i32(a,uint32(d)+12)=e
G= *_i32(a,uint32(l0)+28)
if G!=2{goto g
}
o=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I==9{goto h
}
i:p= *(*int32)(unsafe.Add(a,_consts[6]))
if p!=0{goto j
}
q=9
k:if p!=0{goto l
}
r=14
m:g=q
h=o
i=r
j=1
d:Fn11503(m,g,j,0,i,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=d+16
return
c:Fn11185(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=m.G0
c=S-80
m.G0=c
x=12
y=0
base.MemoryFill(m,c+x,y,int32(68))
l=d+x
if l!=0{goto n
}
z=y
o: *_u8(a,uint32(c)+12)=uint8(z)
if k!=0{goto p
}
A=5
q: *_i32(a,uint32(c)+8)=A
B=Fn11214(m,s,7,0,c+8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if B==0{goto r
}
C=B
s:m.G0=c+80
Fn11188(m,s)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if C==0{goto t
}
u: *_i32(a,uint32(l1)+8)=2
goto b
v:k=base.B2i32(w!=0)
goto c
w:k=0
goto c
g:n=2
Fn11502(m,n,n)
a=m.M
H=m.ExcPending
if H==0{g=1
h=e
i=e
j=0
goto d
}
a:return
e:s= *_i32(a,uint32(f)+20)
t=int32(*_u8(a,uint32(l0)+72))
if t==3{k=1
goto c
}
u=2
if t==u{goto w
}
v=l0- -64
w=Fn11523(m,v,2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if w!=2{goto v
}
g=9
h=v
i=u
j=2
goto d
h:J= *(*int32)(unsafe.Add(a,_consts[66]))
f= *_i32(a,uint32(o))
K= *_i32(a,uint32(f)+16)
if J==K{goto e
}
L= *(*int32)(unsafe.Add(a,_consts[67]))
N= *_i32(a,uint32(f)+16)
if L==N{goto e
}
Fn11510(m,1,8987137,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto i
j:q=1
goto k
l:r=0
goto m
n:z=2
goto o
p:A=6
goto q
r:if l!=0{goto x
}
y:V= *_i32(a,uint32(c)+72)
C=V
goto s
x:U= *_i32(a,uint32(c)+64)
*_i32(a,uint32(l))=U
goto y
z:X= *_i32(a,uint32(b)+16)
if X!=0{goto A
}
B:Z=int32(*_u8(a,uint32(b)+4))
if Z&64!=0{goto f
}
aa= *_i32(a,uint32(b))
D=aa-1
*_i32(a,uint32(b))=D
if D!=0{goto f
}
Fn11415(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
goto b
t:b= *_i32(a,uint32(d)+12)
if b!=0{goto z
}
goto u
C: *_i32(a,uint32(l1))=b
ac= *_i32(a,uint32(b)+4)
if ac&64!=0{goto D
}
E=262
E: *_i32(a,uint32(l1)+8)=E
goto b
A:Y=int32(*_u8(a,uint32(b)+20))
if Y!=0{goto C
}
goto B
D:E=6
goto E
}
func Fn9358(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,E,c,l,F,n,G,j,H,I,o,p,J,q,r,s int32
var t,K,k,f,b,L,u,v,w,x,y,z,N,A,O,d int32
var B,P,Q,R,g,S,T,e,U,C,V,W,h,X,D int32
i=0
E=m.G0
c=E-16
m.G0=c
l=1
F= *_i32(a,uint32(l0)+28)
if F!=l{goto e
}
j=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==6{goto f
}
o=1
p=Fn11520(m,j,o)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if p!=0{k=p
goto c
}
q=j
r=9
s=o
t=4
g:Fn11503(m,r,s,0,t,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h:m.G0=c+16
return
c:f= *_i32(a,uint32(k)+16)
*_i32(a,uint32(c)+12)=0
b=Fn11462(m,(f+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
if f!=0{goto i
}
d=i
j:B=b+20
P=0
*_u8(a,uint32(B+d))=uint8(P)
if uint32(f)<=uint32(d){goto k
}
Q=int32(*_u8(a,uint32(b)+4))
if Q&64!=0{goto d
}
R= *_i32(a,uint32(b))
if R!=1{goto d
}
g=Fn11467(m,b,1,d,24)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=d
T= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=T& -513
h=g
b: *_i32(a,uint32(l1))=h
X= *_i32(a,uint32(h)+4)
if X&64!=0{goto l
}
D=262
m: *_i32(a,uint32(l1)+8)=D
goto h
e:n=1
Fn11502(m,n,n)
a=m.M
G=m.ExcPending
if G==0{q=i
r=l
s=i
t=0
goto g
}
a:return
f:I= *_i32(a,uint32(j))
k=I
goto c
i:u=20
n: *_i32(a,uint32(c)+8)= -1
v=Fn8951(m,0,k+u,f,c+12,c+8)
a=m.M
w= *_i32(a,uint32(b)+16)
x=w+1
*_i32(a,uint32(b)+16)=x
y=63
if 255<uint32(v){goto o
}
z=v
p:N= *_i32(a,uint32(c)+8)
if N== -1{goto q
}
A=z
r: *_u8(a,uint32(w+(b+u)))=uint8(A)
O= *_i32(a,uint32(c)+12)
if uint32(O)<uint32(f){goto n
}
d=x
goto j
o:z=y
goto p
q:A=y
goto r
k:h=b
goto b
d:e=Fn11462(m,(d+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
C=d+1
if C!=0{goto s
}
t:V=int32(*_u8(a,uint32(b)+4))
if V&64!=0{h=e
goto b
}
W= *_i32(a,uint32(b))
*_i32(a,uint32(b))=W-1
h=e
goto b
s:base.MemoryCopy(m,e+20,B,C)
goto t
l:D=6
goto m
}
func Fn9395(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,W,c,X,k,Y,e,A,Z,aa,q,ab,B,ac,C,l int32
var D,r,ad,f,ae,E,af,s,ag,ah,g,d,F,G,ai,n int32
var aj,H,t,I,u,J,v,K,L,N,h,b,ak,O,P,Q int32
var al,R,am,o,an,ao,ap,aq,ar,w,as,at,S,T,p,x int32
var au,i,av,U,aw,y,ax,ay,j,az,V int32
z=0
W=m.G0
c=W-32
m.G0=c
*_i32(a,uint32(c)+12)=z
X= *_i32(a,uint32(l0)+16)
k=Fn11472(m,l0+20,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if l1!=0{goto h
}
e=1040
i:A= *_i32(a,uint32(e)+uint32(_consts[68]))
if A!=0{goto j
}
q=Fn38022(m,56)
a=m.M
*_i32(a,uint32(e)+uint32(_consts[68]))=q
if q!=0{B=q
goto e
}
Fn11415(m,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
V= -1
k:m.G0=c+32
return V
a:return 0
e:Fn13253(m,B,0,7331,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
C=9510910
l=c+12
if k!=0{r=k
goto f
}
D= *_i32(a,uint32(l))
if D!=0{r=D
goto f
}
g=0
b:if g!=0{goto l
}
m:Fn11415(m,k)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
V=z
goto k
h:e=888
goto i
j:Fn13313(m,A)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(e)+uint32(_consts[68]))
B=aa
goto e
f:ad=Fn38005(m,r,C)
a=m.M
f=ad+r
ae=int32(*_u8(a,uint32(f)))
if ae==0{goto n
}
af=Fn37992(m,f,C)
a=m.M
s=af+f
ag=int32(*_u8(a,uint32(s)))
if ag!=0{goto o
}
*_i32(a,uint32(l))=0
g=f
goto b
n:E=0
*_i32(a,uint32(l))=E
g=E
goto b
o:ah=0
*_u8(a,uint32(s))=uint8(ah)
*_i32(a,uint32(l))=s+1
g=f
goto b
l:d=g
p:F=61
G=Fn37989(m,d,F)
a=m.M
ai=int32(*_u8(a,uint32(G)))
if ai==F{goto q
}
n=0
r:if n==0{goto c
}
aj=0
*_u8(a,uint32(n))=uint8(aj)
H=int32(*_u8(a,uint32(d)))
if H!=0{goto s
}
L=d
t:N=n+1
h=L-d
b=Fn11413(m,(h+28)&-8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
O=b+20
if h!=0{goto u
}
v:P=0
*_u8(a,uint32(h+O))=uint8(P)
Q= *_i32(a,uint32(e)+uint32(_consts[68]))
al=Fn37997(m,N)
a=m.M
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=P
R=Fn13284(m,Q,b,c+16)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if R==0{goto g
}
o=al+1
an=int32(*_u8(a,uint32(Q)+4))
if an&128!=0{goto w
}
aq=Fn11462(m,o)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
w=aq
x: *_i32(a,uint32(R))=w
if o==0{goto g
}
base.MemoryCopy(m,w,N,o)
g:as=int32(*_u8(a,uint32(b)+4))
if as&64!=0{goto c
}
at= *_i32(a,uint32(b))
S=at-1
*_i32(a,uint32(b))=S
if S!=0{goto c
}
Fn38023(m,b)
a=m.M
c:T=9510910
p=c+12
x= *_i32(a,uint32(p))
if x!=0{goto y
}
j=0
d:if j!=0{d=j
goto p
}
goto m
q:n=G
goto r
s:t=d
I=H
z:u=I&255
if uint32(u-65)<26{goto A
}
J=u
B: *_u8(a,uint32(t))=uint8(J)
v=t+1
K=int32(*_u8(a,uint32(v)))
if K!=0{t=v
I=K
goto z
}
L=v
goto t
A:J=u|32
goto B
u:base.MemoryCopy(m,O,d,h)
goto v
w:ao=Fn11413(m,o)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
w=ao
goto x
y:au=Fn38005(m,x,T)
a=m.M
i=au+x
av=int32(*_u8(a,uint32(i)))
if av==0{goto C
}
aw=Fn37992(m,i,T)
a=m.M
y=aw+i
ax=int32(*_u8(a,uint32(y)))
if ax!=0{goto D
}
*_i32(a,uint32(p))=0
j=i
goto d
C:U=0
*_i32(a,uint32(p))=U
j=U
goto d
D:ay=0
*_u8(a,uint32(y))=uint8(ay)
*_i32(a,uint32(p))=y+1
j=i
goto d
}
func Fn9627(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aa,d,g,h,e,ab,z,ac,o,p,A,B,C,i,D,j int32
var E,k,f,ad,F,ae,q,r,G,H,I,l,J,n,K,af int32
var L,N,ag,ah,b,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int32
var c,at,O,au,P,av,aw,ax,ay,az,aA,aB,aC,Q,s,aD int32
var R,t,u,v,S,T,U,w,V,x,y,W,aE,X,aF,Y int32
var aG,Z,aH int32
_,_=ao,aB
aa=m.G0
d=aa-32
m.G0=d
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(g)+16)
e= *_i32(a,uint32(l2)+24)
if h==e{goto c
}
ab=int32(*_u8(a,uint32(e)+16))
if ab&1!=0{goto j
}
C=h
k:i= *_i32(a,uint32(C)+8)
D=base.B2i32(i==e)
if i==e{j=D
goto d
}
if i!=0{C=i
goto k
}
j=D
d:E=j
l:if E!=0{goto c
}
k= *_i32(a,uint32(l2)+24)
f= *_i32(a,uint32(g)+16)
if k==f{goto c
}
ad=int32(*_u8(a,uint32(f)+16))
if ad&1!=0{goto m
}
I=k
n:l= *_i32(a,uint32(I)+8)
J=base.B2i32(l==f)
if l==f{n=J
goto e
}
if l!=0{I=l
goto n
}
n=J
e:K=n
o:if K!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=d+32
return
c:af= *_i32(a,uint32(g-4))
L=2
N=base.B2i32(l3==L)
ag= *_i32(a,uint32(g-8))
ah= *_i32(a,uint32(ag)+12)
b=m.T0[ah].(func(*base.Module,int32,int32,int32)int32)(m,af,L,N)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if b==0{goto p
}
aq= *_i32(a,uint32(l2)+4)
ar= *_i32(a,uint32(l2))
as= *_i32(a,uint32(ar)+12)
c=m.T0[as].(func(*base.Module,int32,int32,int32)int32)(m,aq,2,N)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if c==0{goto q
}
if c!=b{goto r
}
s:y=3
h: *_i32(a,uint32(l1)+8)=y
W= *_i32(a,uint32(b)+4)
if W&64!=0{goto f
}
aE= *_i32(a,uint32(b))
X=aE-1
*_i32(a,uint32(b))=X
if X!=0{goto f
}
if W&128!=0{goto t
}
Fn11415(m,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
f:Y= *_i32(a,uint32(c)+4)
if Y&64!=0{goto b
}
aG= *_i32(a,uint32(c))
Z=aG-1
*_i32(a,uint32(c))=Z
if Z!=0{goto b
}
if Y&128!=0{goto u
}
Fn11415(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
j:z= *_i32(a,uint32(h)+312)
if z==0{goto v
}
ac= *_i32(a,uint32(h)+328)
o=ac
p=z-1
w:A= *_i32(a,uint32(o))
B=base.B2i32(A==e)
if A==e{j=B
goto d
}
if p!=0{o=o+4
p=p-1
goto w
}
j=B
goto d
v:E=0
goto l
m:F= *_i32(a,uint32(k)+312)
if F==0{goto x
}
ae= *_i32(a,uint32(k)+328)
q=ae
r=F-1
y:G= *_i32(a,uint32(q))
H=base.B2i32(G==f)
if G==f{n=H
goto e
}
if r!=0{q=q+4
r=r-1
goto y
}
n=H
goto e
x:K=0
goto o
a:return
p:aj= *(*int32)(unsafe.Add(a,_consts[69]))
if aj!=0{goto z
}
al= *_i32(a,uint32(g)+16)
am= *_i32(a,uint32(al)+4)
*_i32(a,uint32(d))=am
an= *(*int32)(unsafe.Add(a,_consts[70]))
ao=Fn11991(m,an,0,8850072,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
z:Fn11491(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
q:O= *_i32(a,uint32(b)+4)
if O&64!=0{goto g
}
au= *_i32(a,uint32(b))
P=au-1
*_i32(a,uint32(b))=P
if P!=0{goto g
}
if O&128!=0{goto A
}
Fn11415(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
g:aw= *(*int32)(unsafe.Add(a,_consts[69]))
if aw!=0{goto B
}
ay= *_i32(a,uint32(l2)+24)
az= *_i32(a,uint32(ay)+4)
*_i32(a,uint32(d)+16)=az
aA= *(*int32)(unsafe.Add(a,_consts[70]))
aB=Fn11991(m,aA,0,8850072,d+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
A:Fn38023(m,b)
a=m.M
goto g
B:Fn11491(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
r:Q=2
s= *_i32(a,uint32(b)+16)
aD= *_i32(a,uint32(c)+16)
if s!=aD{y=Q
goto h
}
R=20
t=0
if s==t{x=t
goto i
}
u=b+R
v=c+R
S=s
C:T=int32(*_u8(a,uint32(u)))
U=int32(*_u8(a,uint32(v)))
if T==U{goto D
}
x=T-U
i:if x!=0{y=Q
goto h
}
goto s
D:w=1
V=S-w
if V!=0{u=u+w
v=v+w
S=V
goto C
}
x=t
goto i
t:Fn38023(m,b)
a=m.M
goto f
u:Fn38023(m,c)
a=m.M
goto b
}
func Fn9687(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,z,g,A,r,B,C,j,D,E,F,G,H,I,J,K int32
var s,p,t,L,k,b,N,h,u,O,v,q,l,P,w,n int32
var e,Q,R,i,S,T,f,U,x,V,W,o,X,y,Y,c int32
d=0
z=m.G0
g=z-16
m.G0=g
if 2<=uint32(l1){goto g
}
p=l0
h:t=0
*_i32(a,uint32(g)+12)=t
L=Fn9790(m,t,p,2147483647,g+12)
a=m.M
if L!=0{c=d
goto a
}
k= *_i32(a,uint32(g)+12)
if k==2147483647{c=d
goto a
}
b=Fn11462(m,(k+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
h=b+20
u=0
O=Fn9790(m,h,p,k+1,u)
a=m.M
if O==u{goto i
}
y= *_i32(a,uint32(b)+4)
if y&64!=0{c=d
goto a
}
if y&128!=0{goto j
}
Fn11415(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
c=d
a:m.G0=g+16
return c
g:A=int32(*_u8(a,uint32(l0)+172))
if A==0{goto k
}
l:K= *_i32(a,uint32(l0)+168)
if K!=0{goto m
}
s=0
n:p=l0+s
goto h
k:r=l0+168
Fn9766(m,l0,r)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *_i32(a,uint32(l0)+168)
if C==0{goto c
}
j=l0+84
D=Fn9752(m,j,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D!=0{c=d
goto a
}
F= *_i32(a,uint32(r))
G=Fn9770(m,j,F)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G==0{goto c
}
Fn9780(m,j,23633176)
a=m.M
I=m.ExcPending
if I==0{base.MemoryFill(m,j,int32(0),int32(84))
c=d
goto a
}
b:return 0
c:J=1
*_u8(a,uint32(l0)+172)=uint8(J)
goto l
m:s=84
goto n
i:if l2==0{goto o
}
v= *_i32(a,uint32(b)+16)
q=0
if v==q{n=q
goto d
}
l=v
p:P=int32(*_u8(a,uint32(l+(h-1))))
if 35!=P{goto q
}
n=h+l-1
d:if n==0{goto r
}
e=n-h
Q=int32(*_u8(a,uint32(b)+4))
if Q&64!=0{goto e
}
R= *_i32(a,uint32(b))
if R!=1{goto e
}
i=Fn11467(m,b,1,e,24)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+16)=e
T= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=T& -513
o=i
f:X=0
*_u8(a,uint32(e+o)+20)=uint8(X)
c=o
goto a
o:c=b
goto a
q:w=l-1
if w!=0{l=w
goto p
}
n=q
goto d
r:c=b
goto a
e:f=Fn11462(m,(e+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
x=e+1
if x!=0{goto s
}
t:V=int32(*_u8(a,uint32(b)+4))
if V&64!=0{o=f
goto f
}
W= *_i32(a,uint32(b))
*_i32(a,uint32(b))=W-1
o=f
goto f
s:base.MemoryCopy(m,f+20,h,x)
goto t
j:Fn38023(m,b)
a=m.M
c=d
goto a
}
func Fn9708(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,A,b,B,C,g,D,h,E,F,o,i,G,j,H,I int32
var J,K,L,N,p,q,O,k,P,Q,R,S,r,s,l,T int32
var U,V,W,X,Y,Z,aa,ab,t,ac,ad,c,u,ae,v int32
var n,e,w,x,f,y,z int64
_,_=U,Y
d=0
A=m.G0
b=A-48
m.G0=b
*_i64(a,uint32(b)+8)=0
B=int32(*_u8(a,uint32(l1)+8))
if B==4{goto d
}
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=9844351
e:Fn4352(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
p= *_i32(a,uint32(b)+8)
q= *_i32(a,uint32(b)+12)
O=m.G0
k=O-32
m.G0=k
P= *_i32(a,uint32(l0)+12)
switch P{case 0,5:c=d
goto b
case 1:goto f
case 2:goto g
default:}
c:S= *_i32(a,uint32(l0)+8)
if S==7{c=d
goto b
}
if q!=0{goto h
}
r=0
i:if r==0{goto j
}
l=Fn4355(m,28081424,l0,0,p,q,13,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if k!=28081412{c=l
goto b
}
U=28081432
V= *(*int32)(unsafe.Add(a,_consts[72]))
W=Fn3784(m,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[72]))=W
Y=28081436
Z= *(*int32)(unsafe.Add(a,_consts[73]))
aa=Fn4337(m,Z,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[73]))=aa
t= *(*int32)(unsafe.Add(a,_consts[74]))
if t==0{c=l
goto b
}
ac=Fn4330(m,t)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[74]))=ac
c=l
b:m.G0=k+32
u=0
if c==u{v=u
goto k
}
Fn9705(m,l2,8468567)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
l:v= -1
k:m.G0=b+48
return v
d:n= *_i64(a,uint32(l1))
if n<0{goto m
}
F=0
*_u8(a,uint32(b)+36)=uint8(F)
o=b+36
f=n
n:i=o-1
y=10
z=base.I64_div_u_s(f,y)
G=base.I32_wrap_i64(f-z*y)|48
*_u8(a,uint32(i))=uint8(G)
if 9<uint64(f){o=i
f=z
goto n
}
j=i
o:H= *(*int32)(unsafe.Add(a,_consts[71]))
I=Fn37997(m,j)
a=m.M
J=Fn3789(m,b+8,H,j,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto e
}
Fn11491(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto l
m:C=0
*_u8(a,uint32(b)+36)=uint8(C)
g=b+35
e=0-n
p:w=10
x=base.I64_div_u_s(e,w)
D=base.I32_wrap_i64(e-x*w)|48
*_u8(a,uint32(g))=uint8(D)
h=g-1
if 9<uint64(e){g=h
e=x
goto p
}
E=45
*_u8(a,uint32(h))=uint8(E)
j=h
goto o
a:return 0
f:R= *_i32(a,uint32(l0)+20)
if R==0{c=d
goto b
}
goto c
g:Q= *_i32(a,uint32(l0)+20)
if Q!=0{goto c
}
c=d
goto b
h:r=p
goto i
j:s=0
*_u8(a,uint32(l0)+50)=uint8(s)
*_u16(a,uint32(l0)+48)=uint16(s)
c=d
goto b
}
func Fn10139(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,b,f,h,ak,al,r,am,k,s,t,l,n,u,v,an int32
var w,x,y,z,A,B,C,c,d,D,E,ao,F,G,ap,H int32
var I,aq,J,K,ar,L,N,o,as,at,au,av,aw,ax,ay,i int32
var O,az,aA,aB,aC,aD,p,P,Q,R,j,aE,e,S,T,q int32
var aF,aG,aH,U,V,aI,W,aJ,aK,aL,aM,aN,aO,aP,aQ,X int32
var Y,Z,aa,aR,aS,aT,aU,g,aV,aW,aX,aY,aZ,ab,ac,a0 int32
var a1,a2,a3,a4,ad,a5,a6,ae,a7,af,a8,a9,ag,ba int32
var bb,bc,bd,be,bf,bg,ah,ai,bh int64
_,_,_,_,_=ax,aL,aX,a0,a2
aj=m.G0
b=aj-32
m.G0=b
f= *_i32(a,uint32(l0)+28)
h=Fn11465(m,f,16,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l0)+28)
if al!=0{goto g
}
h:Fn11415(m,h)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn11495(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
i:m.G0=b+32
return
a:return
j:au= *(*int32)(unsafe.Add(a,_consts[75]))
av= *_i32(a,uint32(au)+32)
aw=int32(*_u8(a,uint32(av)+26))
if aw&16==0{goto k
}
l:if 0<f{goto m
}
n:Fn11415(m,h)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto i
g:r= *(*int32)(unsafe.Add(a,_consts[75]))
am= *_i32(a,uint32(r)+28)
if uint32(am)<uint32(f){o= -1
goto c
}
k=0
if f==k{o=k
goto c
}
s=r+48
t=f&3
if t==0{goto o
}
l=h
n=s
u=t
p:bb= *_i64(a,uint32(n))
v=8
an= *_i32(a,uint32(n+v))
*_i32(a,uint32(l+v))=an
*_i64(a,uint32(l))=bb
w=16
x=n+w
y=l+w
z=u-1
if z!=0{l=y
n=x
u=z
goto p
}
A=y
B=x
C=f& -4
q:if uint32(f)<4{o=k
goto c
}
c=A
d=B
D=C
r:bc= *_i64(a,uint32(d))
E=8
ao= *_i32(a,uint32(d+E))
*_i32(a,uint32(c+E))=ao
*_i64(a,uint32(c))=bc
F=16
bd= *_i64(a,uint32(d+F))
G=24
ap= *_i32(a,uint32(d+G))
*_i32(a,uint32(c+G))=ap
*_i64(a,uint32(c+F))=bd
H=32
be= *_i64(a,uint32(d+H))
I=40
aq= *_i32(a,uint32(d+I))
*_i32(a,uint32(c+I))=aq
*_i64(a,uint32(c+H))=be
J=48
bf= *_i64(a,uint32(d+J))
K=56
ar= *_i32(a,uint32(d+K))
*_i32(a,uint32(c+K))=ar
*_i64(a,uint32(c+J))=bf
L= -64
N=D-4
if N!=0{c=c-L
d=d-L
D=N
goto r
}
o=k
c:if o!= -1{goto j
}
goto h
o:A=h
B=s
C=f
goto q
k:ax=Fn12041(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto l
m:i=h
O=f
s:az=int32(*_u8(a,uint32(i+8)))
if az!=6{goto b
}
aA= *(*int32)(unsafe.Add(a,_consts[75]))
aB= *_i32(a,uint32(aA)+32)
aC= *_i32(a,uint32(aB)+36)
*(*int32)(unsafe.Add(a,_consts[76]))=aC
aD= *(*int32)(unsafe.Add(a,_consts[75]))
p= *_i32(a,uint32(aD)+32)
*(*int32)(unsafe.Add(a,_consts[77]))=p
if p!=0{goto t
}
P=0
u: *(*int32)(unsafe.Add(a,_consts[78]))=P
Q= *_i32(a,uint32(i))
R=20
j= *_i32(a,uint32(Q)+16)
aE=0
e=Fn38022(m,R)
a=m.M
*_u8(a,uint32(e)+16)=uint8(aE)
S=1
*_i32(a,uint32(e)+12)=S
T=j+S
*_i32(a,uint32(e)+4)=T
*_i32(a,uint32(e))=j
q=Fn38022(m,T)
a=m.M
*_i32(a,uint32(e)+8)=q
if j!=0{goto v
}
w:aF=0
*_u8(a,uint32(j+q))=uint8(aF)
Fn9966(m,b+16,e)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(e)+12)
U=aH-1
*_i32(a,uint32(e)+12)=U
if U==0{goto x
}
y:aI=int32(*_u8(a,uint32(b)+25))
if aI!=0{goto z
}
A:aK= *_i32(a,uint32(i))
*_i32(a,uint32(b))=aK+20
aL=Fn10895(m,9612762,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=int32(*_u8(a,uint32(b)+24))
if aN!=0{goto B
}
a2=Fn10962(m,9748156,15)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
C:a4=int32(*_u8(a,uint32(b)+25))
if a4==0{goto b
}
ad= *_i32(a,uint32(b)+16)
a5= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=a5+1
a6=int32(*_u8(a,uint32(b)+25))
if a6==0{goto b
}
ae= *_i32(a,uint32(b)+16)
a7= *_i32(a,uint32(ae))
af=a7-1
*_i32(a,uint32(ae))=af
if af!=0{goto b
}
a8= *_i32(a,uint32(b)+16)
Fn13802(m,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
b:ag=O-1
if ag!=0{i=i+16
O=ag
goto s
}
goto n
t:P=p+16
goto u
v:base.MemoryCopy(m,q,Q+R,j)
goto w
x:V= *_i32(a,uint32(e)+8)
if V!=0{goto D
}
E:Fn38023(m,e)
a=m.M
goto y
D:Fn38023(m,V)
a=m.M
goto E
z:W= *_i32(a,uint32(b)+16)
aJ= *_i32(a,uint32(W))
*_i32(a,uint32(W))=aJ-1
goto A
B:aO=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if aO==1{goto F
}
bg= *(*int64)(unsafe.Add(a,_consts[80]))
ah=1
ai=bg-ah
if uint64(ah)<uint64(ai){goto d
}
if base.I32_wrap_i64(ai)==1{goto e
}
X= *(*int32)(unsafe.Add(a,_consts[81]))
if X== -1{goto G
}
Z=X
H:if Z!=0{goto e
}
bh= *(*int64)(unsafe.Add(a,_consts[80]))
if bh!=2{goto d
}
e:aa=1
aR=Fn9979(m,b+16,aa,aa)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
g=aR
f:aV= *_i32(a,uint32(g)+8)
aW= *_i32(a,uint32(g))
aX=Fn10962(m,aV,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(g)+12)
ab=aZ-1
*_i32(a,uint32(g)+12)=ab
if ab==0{goto I
}
J:a0=Fn10962(m,9843598,1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto C
F:aP=Fn9976(m,b+16,1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
g=aP
goto f
d:aT=Fn9978(m,b+16,1,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
g=aT
goto f
G:Y=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[81]))=Y
Z=Y
goto H
I:ac= *_i32(a,uint32(g)+8)
if ac!=0{goto K
}
L:Fn38023(m,g)
a=m.M
goto J
K:Fn38023(m,ac)
a=m.M
goto L
}
func Fn10294(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,H,d,I,J,K,L,c,n,e,g,N,O,i,q int32
var r,j,P,s,t,u,Q,v,R,k,S,l,o,w,x,p int32
var y,z,A,T,B,U,V,b,h,f,W,X,C,Y,D,E int32
var Z,aa int32
F=m.G0
G=m.G4
if F-G<65536{goto d
}
H=m.G0
d=H-16
m.G0=d
I= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d))=d+8
J=Fn11538(m,I,8805266,d)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J== -1{goto c
}
L= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(L-16))
if c==0{goto c
}
n= *_i32(a,uint32(d)+8)
e=0
if c==e{b=e
goto a
}
g= *_i32(a,uint32(c)+64)
if g==0{b=e
goto a
}
N= *_i32(a,uint32(c)+68)
if N!=0{b=e
goto a
}
O= *_i32(a,uint32(g)+4)
if O!=1{b=e
goto a
}
i=e
q=g+48
e:r=i+1
j= *_i32(a,uint32(q))
P=base.B2i32(n<=i)
if n<=i{goto f
}
if j!=0{i=r
q=j
goto e
}
f:if j!=0{goto g
}
l=0
o= *_i32(a,uint32(g)+44)
if o==l{b=l
goto a
}
if P==0{goto h
}
z=o
i:A= *_i32(a,uint32(z)+12)
if A==0{b=l
goto a
}
T= *_i32(a,uint32(g)+32)
B=Fn15371(m,T,A,1)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if B!=0{b=B
goto a
}
Fn15697(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
j:b=0
a:if b==0{goto c
}
h=Fn37997(m,b)
a=m.M
f=Fn11476(m,h,1,24)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if f==0{goto k
}
*_i32(a,uint32(f)+16)=h
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
C=f+20
if h!=0{goto l
}
m:Y=0
*_u8(a,uint32(h+C))=uint8(Y)
D=f
E=262
n: *_i32(a,uint32(l1))=D
*_i32(a,uint32(l1)+8)=E
Z= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[Z].(func(*base.Module,int32))(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
c:m.G0=d+16
return
d:base.Wasm_trap_unreachable()
for{}
b:return
g:s=0
t= *_i32(a,uint32(j)+8)
if t==s{b=s
goto a
}
u=Fn15578(m,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if u!=0{b=u
goto a
}
v= *_i32(a,uint32(c)+20)
if v!=0{goto o
}
k=0
Fn15147(m,k,k,k,1,k)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
p: *_i32(a,uint32(c)+16)=6
*_i32(a,uint32(c))=2
goto j
o:Fn15273(m,v)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
goto p
h:w=o
x=n-r+1
q:p= *_i32(a,uint32(w)+24)
if p==0{b=l
goto a
}
y=x-1
if y!=0{w=p
x=y
goto q
}
z=p
goto i
k:X= *(*int32)(unsafe.Add(a,_consts[82]))
D=X
E=6
goto n
l:base.MemoryCopy(m,C,b,h)
goto m
}
func Fn10528(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,e,c,h,A,B,S,i,C,p,f,q,g,r,T,U int32
var s,D,E,F,j,k,V,W,X,G,H,l,t,n,u,b int32
var Y,Z,aa,ab,ac,I,J,v,ad,K,ae,af,ag,ah,ai,aj int32
var L,w,ak,al,N,x,am,an,O,ao,ap,P,o,aq,d int32
var y,z,ar,Q int64
_,_=ag,ak
R=m.G0
e=R-4176
m.G0=e
c= -1
h= *_i32(a,uint32(l0)+112)
A=35
B=Fn37989(m,h,A)
a=m.M
S=int32(*_u8(a,uint32(B)))
if S==A{goto e
}
i=0
f:if i==0{d=c
goto a
}
C=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
if C!=0{goto g
}
F=h
h:j=F
k=0
c:V=Fn37838(m,k)
a=m.M
W=int32(*_u8(a,uint32(j)))
X=Fn37838(m,W)
a=m.M
G=Fn37997(m,i)
a=m.M
if G==0{d=c
goto a
}
if V-X!=0{goto i
}
H=6
j:l=h+H
t=Fn37997(m,l)
a=m.M
if 4095<uint32(t){d=c
goto a
}
n=t-G
if n!=0{goto k
}
l:u=0
*_u8(a,uint32(e+16+n))=uint8(u)
b=Fn9274(m,l,n,u,u)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
Z=Fn10881(m,e+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z!=0{goto m
}
J=16
v=Fn37442(m,e+J,J,e+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if v!=0{goto n
}
ao=int32(*_u8(a,uint32(b)+4))
if ao&64!=0{d=c
goto a
}
ap= *_i32(a,uint32(b))
P=ap-1
*_i32(a,uint32(b))=P
if P!=0{d=c
goto a
}
o=c
d:Fn11415(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
d=o
a:m.G0=e+4176
return d
e:i=B
goto f
g:p=9439226
f=h
q=5
g=C
o:r=int32(*_u8(a,uint32(f)))
if r==0{j=f
k=g
goto c
}
if q==0{j=f
k=g
goto c
}
if g!=r{goto p
}
q:s=1
D=f+s
E=int32(*_u8(a,uint32(p)))
if E!=0{p=p+s
f=D
q=q-s
g=E
goto o
}
F=D
goto h
p:T=Fn37838(m,g)
a=m.M
U=Fn37838(m,r)
a=m.M
if T!=U{j=f
k=g
goto c
}
goto q
i:H=0
goto j
k:base.MemoryCopy(m,e+16,l,n)
goto l
b:return 0
m:ab=int32(*_u8(a,uint32(b)+4))
if ab&64!=0{d=c
goto a
}
ac= *_i32(a,uint32(b))
I=ac-1
*_i32(a,uint32(b))=I
if I==0{o=c
goto d
}
d=c
goto a
n:base.MemoryFill(m,l1,int32(0),int32(144))
K=1
ae=Fn37509(m,v,i+K,K,e+4112)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
ag=Fn37372(m,v)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ae!=0{goto r
}
w=int32(*_u8(a,uint32(l+t-1)))
y= *_i64(a,uint32(e)+uint32(_consts[84]))
*_i64(a,uint32(l1)+88)=y
*_i64(a,uint32(l1)+104)=y
*_i64(a,uint32(l1)+72)=y
z= -1
*_i64(a,uint32(l1)+64)=z
*_i32(a,uint32(l1)+56)= -1
*_i64(a,uint32(l1)+40)=z
*_i64(a,uint32(l1)+16)=1
*_i64(a,uint32(l1)+8)=z
ar= *_i64(a,uint32(e)+uint32(_consts[85]))
ak=base.B2i32(w==47)
if w==47{goto s
}
Q=ar
t: *_i64(a,uint32(l1)+48)=Q
al= *_i32(a,uint32(l1)+24)
if w==47{goto u
}
N=32768
v: *_i32(a,uint32(l1)+24)=al|N
x=0
am=int32(*_u8(a,uint32(b)+4))
if am&64!=0{d=x
goto a
}
an= *_i32(a,uint32(b))
O=an-1
*_i32(a,uint32(b))=O
if O==0{o=x
goto d
}
d=x
goto a
r:ai=int32(*_u8(a,uint32(b)+4))
if ai&64!=0{d=c
goto a
}
aj= *_i32(a,uint32(b))
L=aj-1
*_i32(a,uint32(b))=L
if L==0{o=c
goto d
}
d=c
goto a
s:Q=0
goto t
u:N=16384
goto v
}
func Fn10713(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,e,b,J,c,x,j,y,K,z,L,A,N,f,B,C int32
var D,k,l,n,O,P,Q,o,p,q,r,s,t,u,E,R int32
var S,F,G,T,U,H int32
var v,w,I,V float64
var i,W,X,Y,Z,aa,h,d,ab int64
g=0
v=float64(0)
e=m.G0
b=e+ -64
m.G0=b
J= *_i32(a,uint32(l3))
i= -2
if l2==g{h=i
goto a
}
c= *_i32(a,uint32(l3))
x=int32(*_u8(a,uint32(c)))
if uint32(x)<=250{goto h
}
switch x-251{case 0:goto i
case 1:goto j
case 2:goto k
default:}
if uint32(l2)<9{h=i
goto a
}
*_i32(a,uint32(l3))=c+9
aa=int64(*_u32(a,uint32(c)+1))
h=aa
a:d=h
b:if d==0{goto l
}
y=base.I32_wrap_i64(d)
if l2==0{goto e
}
K= *_i32(a,uint32(l3))
if uint32(y)<=uint32(l2+(J-K)){goto e
}
z=0
Fn10898(m,z,2,8513877,z)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
*_i32(a,uint32(l3))=0
d:m.G0=b- -64
return
f:u= *_i32(a,uint32(l1)+88)
if uint32(u-1)<=5{goto m
}
*_i32(a,uint32(e+-12))=o
*_i32(a,uint32(e+-16))=t
*_i32(a,uint32(b)+44)=p
*_i32(a,uint32(b)+40)=q
*_i32(a,uint32(b)+36)=r
*_i32(a,uint32(b)+32)=s
G=Fn13852(m,0,8443260,e+-32)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
*_i32(a,uint32(l0))=G
U= *_i32(a,uint32(G)+4)
if U&64!=0{goto n
}
H=262
o: *_i32(a,uint32(l0)+8)=H
goto d
h: *_i32(a,uint32(l3))=c+1
W=int64(*_u8(a,uint32(c)))
d=W
goto b
k:if uint32(l2)<4{h=i
goto a
}
*_i32(a,uint32(l3))=c+4
Y=int64(*_u16(a,uint32(c)+1))
Z=int64(*_u8(a,uint32(c)+3))
d=Y|Z<<16
goto b
j:if uint32(l2)<3{h=i
goto a
}
*_i32(a,uint32(l3))=c+3
X=int64(*_u16(a,uint32(c)+1))
d=X
goto b
i: *_i32(a,uint32(l3))=c+1
d= -1
goto b
l:j=0
o=j
p=g
q=j
I=v
r=g
s=g
t=j
goto f
e:if uint64(d)<=3{goto p
}
f= *_i32(a,uint32(l3))
if uint64(d)<7{goto q
}
B=int32(*_u8(a,uint32(f)+6))
C=int32(*_u8(a,uint32(f)+5))
D=int32(*_u8(a,uint32(f)+4))
if uint64(d)<11{w=v
k=D
l=C
n=B
goto g
}
ab=int64(*_i32(a,uint32(f)+7))
w=base.F64_convert_i64_u(ab)
k=D
l=C
n=B
g:O=int32(*_u8(a,uint32(f)+3))
P=int32(*_u8(a,uint32(f)+2))
Q=int32(*_i16(a,uint32(f)))
*_i32(a,uint32(l3))=f+y
o=n
p=k
q=O
I=w
r=P
s=Q
t=l
goto f
c:return
p:A=0
Fn10898(m,A,2,8922278,A)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
*_i32(a,uint32(l3))=0
goto d
q:w=v
k=g
l=g
n=g
goto g
m: *_i32(a,uint32(e+-40))=u
*_i32(a,uint32(e+-44))=o
*_i32(a,uint32(e+-48))=t
V=Fn37887(m,float64(10),base.F64_convert_i32_u(6-u))
a=m.M
*_i32(a,uint32(e+-36))=base.I32_trunc_sat_f64_u(base.F64_div(I,V))
*_i32(a,uint32(b)+12)=p
*_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=s
E=Fn13852(m,0,8443396,b)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
*_i32(a,uint32(l0))=E
S= *_i32(a,uint32(E)+4)
if S&64!=0{goto r
}
F=262
s: *_i32(a,uint32(l0)+8)=F
goto d
r:F=6
goto s
n:H=6
goto o
}
func Fn10735(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,E,F,d,f,b,n,G,o,p,H,I,J,K,L,N int32
var O,q,P,Q,R,r,S,T,U,V,s,W,e,X,Y,Z int32
var t,u,g,h,v,aa,i,w,k,ab,ac,l,ad,j,ae,af int32
var x,ag,ah,y,ai,z,aj,ak,al,A,B,C,am,an,ao,c int32
var ap int64
_=N
D=m.G0
E=m.G4
if D-E<65536{goto d
}
F=m.G0
d=F-16
m.G0=d
f=1
if l0==0{c=f
goto b
}
b= *_i32(a,uint32(l0))
if b==0{c=f
goto b
}
n= *_i32(a,uint32(b))
if n==0{c=f
goto b
}
G= *_i32(a,uint32(b)+28)
if G!=0{goto e
}
f:p= *_i32(a,uint32(b)+88)
H= *(*int32)(unsafe.Add(a,_consts[86]))
I= *_i32(a,uint32(p)+556)
J= *_i32(a,uint32(I)+4)
m.T0[J].(func(*base.Module,int32,int32,int32,int32))(m,p,2014,9431854,H)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=f
b:m.G0=d+16
return c
d:base.Wasm_trap_unreachable()
for{}
g:if o==3{goto h
}
i: *_i32(a,uint32(b)+24)=5
q= *_i32(a,uint32(b)+88)
P= *_i32(a,uint32(q)+556)
Q= *_i32(a,uint32(P))
m.T0[Q].(func(*base.Module,int32))(m,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
r= *_i32(a,uint32(n)+136)
S= *_i32(a,uint32(r)+556)
T= *_i32(a,uint32(S))
m.T0[T].(func(*base.Module,int32))(m,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+48)
if V!=0{goto j
}
B= *_i32(a,uint32(b)+28)
C=0
am= *_i32(a,uint32(B)+36)
an=m.T0[am].(func(*base.Module,int32,int32,int32,int32)int32)(m,B,C,C,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=an
goto b
e:o= *_i32(a,uint32(b)+24)
if 2<uint32(o){goto g
}
goto f
a:return 0
h:L= *_i32(a,uint32(b)+656)
N=m.T0[L].(func(*base.Module,int32)int32)(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto i
j:s= *_i32(a,uint32(b)+28)
W= *_i32(a,uint32(s)+36)
e=m.T0[W].(func(*base.Module,int32,int32,int32,int32)int32)(m,s,d+12,0,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if e!=0{c=e
goto b
}
Y=int32(*_u8(a,uint32(l1)))
if Y!=1{c=e
goto b
}
Z= *_i32(a,uint32(b)+28)
t= *_i32(a,uint32(Z)+8)
if t==0{c=e
goto b
}
u=0
g=u
h=u
v=t
k:aa= *_i32(a,uint32(d)+12)
i=aa+h
w= *_i32(a,uint32(b)+48)
k=w+g
ab=int32(*_u8(a,uint32(k+16)))
if ab==1{goto l
}
ah=int32(*_u8(a,uint32(i+9)))
if ah==0{goto c
}
y= *_i32(a,uint32(i))
ai= *_i32(a,uint32(y))
z=ai-1
*_i32(a,uint32(y))=z
if z!=0{goto c
}
aj= *_i32(a,uint32(i))
Fn13802(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c:A=v-1
if A!=0{g=g+24
h=h+16
v=A
goto k
}
c=e
goto b
m:Fn11623(m,l,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
l:ac=int32(*_u8(a,uint32(g+w+8)))
if ac==10{goto n
}
j=k
o:Fn13804(m,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(d)+12)
x=af+h
ag= *_i32(a,uint32(x))
ap= *_i64(a,uint32(x+4))
*_i64(a,uint32(j)+4)=ap
*_i32(a,uint32(j))=ag
goto c
n:l= *_i32(a,uint32(k))
ad= *_i32(a,uint32(l)+24)
if ad!=0{goto m
}
j=l+8
goto o
}
func Fn10776(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,t,u,v,w,x,y,z,i,d,A,f,B,b int32
var C,D,E,g,F,j,h,G,k,H,I,J,K,L,c,l int32
var n,N,O,P,o,Q,R,S,p,T,U,V,W,X,e,Y int32
var Z,aa,ab,ac int64
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
t= *_i32(a,uint32(l1)+864)
u= *_i32(a,uint32(t)+164)
v=m.T0[u].(func(*base.Module,int32)int32)(m,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0))=v
x= *_i32(a,uint32(l1)+704)
y= *_i32(a,uint32(x)+4)
m.T0[y].(func(*base.Module,int32,int32))(m,l1+700,4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+32)
A= *(*int32)(unsafe.Add(a,_consts[87]))
f=A<<2+648
B= *_i32(a,uint32(d)+8)
b=m.T0[B].(func(*base.Module,int32,int32)int32)(m,d,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if f!=0{goto e
}
f:Fn10579(m,b+52,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+616)=l2
*_i32(a,uint32(b)+612)=i
*_i32(a,uint32(b)+44)=d
E= *(*int32)(unsafe.Add(a,_consts[88]))
g=m.T0[E].(func(*base.Module)int32)(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Z= *_i64(a,uint32(g)+16)
*_i64(a,uint32(b)+16)=Z
aa= *_i64(a,uint32(g)+8)
*_i64(a,uint32(b)+8)=aa
ab= *_i64(a,uint32(g))
*_i64(a,uint32(b))=ab
if l2!=0{goto g
}
*_i32(a,uint32(b)+4)=8348
h=i<<2
G= *_i32(a,uint32(d)+8)
k=m.T0[G].(func(*base.Module,int32,int32)int32)(m,d,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+40)=k
if h==0{goto c
}
base.MemoryFill(m,k,int32(0),h)
c: *_i32(a,uint32(l0)+24)=b
I= *_i32(a,uint32(l0)+20)
J= *_i32(a,uint32(l0)+100)
K=m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l0,I,b+24,base.B2i32(l2!=0))
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c= *_i32(a,uint32(l0)+24)
if K==1{goto h
}
*_i64(a,uint32(c)+624)=0
X= *_i32(a,uint32(l1)+88)
ac= *_i64(a,uint32(c)+32)
*_i64(a,uint32(X)+8)=ac
e=l0
b:Y=m.G0
m.G0=Y+32
return e
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:base.MemoryFill(m,b,int32(0),f)
goto f
g:j=0
*_i32(a,uint32(b)+40)=j
*_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b)+4)=8347
goto c
h:if c!=0{goto i
}
p= *_i32(a,uint32(l1)+136)
T= *(*int32)(unsafe.Add(a,_consts[89]))
U= *_i32(a,uint32(p)+556)
V= *_i32(a,uint32(U)+4)
m.T0[V].(func(*base.Module,int32,int32,int32,int32))(m,p,2008,9431854,T)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=0
goto b
i:l= *_i32(a,uint32(c)+572)
if l!=0{goto j
}
o= *_i32(a,uint32(l1)+136)
Q= *_i32(a,uint32(o)+556)
R= *_i32(a,uint32(Q))
m.T0[R].(func(*base.Module,int32))(m,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=0
goto b
j:n= *_i32(a,uint32(l1)+136)
N= *_i32(a,uint32(n)+556)
O= *_i32(a,uint32(N)+4)
m.T0[O].(func(*base.Module,int32,int32,int32,int32))(m,n,l,c+565,c+52)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=0
goto b
}
func Fn10862(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,d,h,i,y,z,A,b,B,C,D,c,p,q,j,E int32
var F,r,k,G,H,s,I,J,l,t,n,u,f,g,v,K int32
var L,N,o,O,w,P,Q,e int32
var R int64
x=m.G0
d=x-32
m.G0=d
h=1
i= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(l0)+788)
A= *_i32(a,uint32(l0)+136)
b= *_i32(a,uint32(i))
B= *_i32(a,uint32(i)+4)
C=Fn10846(m,l1,i,y,z,A,l0+700,b,B,11)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C!=0{e=h
goto a
}
c= *_i32(a,uint32(l1))
if c==0{o=1925
goto d
}
p=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l1)+12)=uint8(p)
if c==1{o=1930
goto d
}
q=255
if p&q==q{goto f
}
if c==9{goto e
}
if 11<uint32(c){goto e
}
*_i32(a,uint32(d)+16)=c
Fn13870(m,2,8446940,d+16)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
e=h
a:m.G0=d+32
return e
b:return 0
g:Q=int32(*_u16(a,uint32(b)+10))
*_i32(a,uint32(l1)+32)=Q
e=0
goto a
d: *_i32(a,uint32(d))=o
Fn10898(m,0,2,9514357,d)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
w=0
Fn10898(m,w,2,9038289,w)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
e=h
goto a
f: *_i32(a,uint32(l1)+556)=2000
j=0
E= *(*int32)(unsafe.Add(a,_consts[90]))
*_i32(a,uint32(l1)+549)=E
F=int32(*(*uint8)(unsafe.Add(a,_consts[91])))
*_u8(a,uint32(l1)+553)=uint8(F)
r=l1+36
k=c-1
if uint32(k)<3{g=j
goto c
}
G=int32(*_u16(a,uint32(b)+1))
*_i32(a,uint32(l1)+556)=G
H=int32(*_u8(a,uint32(b)+3))
if H!=35{goto h
}
if uint32(k)<8{g=j
goto c
}
s=l1+549
I=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(s)+4)=uint8(I)
J= *_i32(a,uint32(b)+4)
*_i32(a,uint32(s))=J
l=b+9
i:t=0
n=b+1-l+k
if n==t{g=t
goto c
}
u=512
if u<=n{goto j
}
f=n
k:if f==0{g=f
goto c
}
base.MemoryCopy(m,r,l,f)
g=f
c:v=0
*_u8(a,uint32(l1)+554)=uint8(v)
*_u8(a,uint32(g+r))=uint8(v)
e=j
goto a
h:l=b+3
goto i
j:f=u
goto k
e:R=int64(*_u32(a,uint32(b)+1))
*_i64(a,uint32(l1)+16)=R
L=int32(*_u16(a,uint32(b)+5))
*_i32(a,uint32(l1)+24)=L
N=int32(*_u16(a,uint32(b)+7))
*_i32(a,uint32(l1)+28)=N
if uint32(c)<10{goto l
}
if 12<=uint32(c){goto g
}
o=1963
goto d
l:e=0
goto a
}
func Fn11005(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,h,i,x,c,d,y,z,g,e,f,j,A,B,C,k int32
var l,D,E,n,F,G,H,I,J,o,p,K,L,q,N,O int32
var P,Q,r,R,S,T,s,U,V,W,X,t,Y,Z,aa,u int32
var v,ab,ac,ad,ae,af,w,ag,ah int32
b=Fn37997(m,l1)
a=m.M
h=61
i=Fn37989(m,l1,h)
a=m.M
x=int32(*_u8(a,uint32(i)))
if x==h{goto c
}
c=0
d:if c!=0{goto e
}
W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(l0)+4)
t=Fn11469(m,W,b+X+4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l0))=t
if b!=0{goto f
}
g:aa= *_i32(a,uint32(l0)+4)
u=aa+b
v=1
*_i32(a,uint32(l0)+4)=u+v
ab= *_i32(a,uint32(l0))
ac=61
*_u8(a,uint32(ab+u))=uint8(ac)
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(l0)+4)
af=49
*_u8(a,uint32(ad+ae))=uint8(af)
w= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=w+2
ag= *_i32(a,uint32(l0))
ah=10
*_u8(a,uint32(w+ag+v))=uint8(ah)
return
c:c=i
goto d
e:d=int32(*_u8(a,uint32(c)+1))
if base.B2i32(uint32(d-48)<10)|base.B2i32(uint32(d|32-97)<26)!=0{goto b
}
switch d-34{case 0,5:goto b
case 1,2,3,4:goto h
default:}
if d==0{goto b
}
h:y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(l0)+4)
g=c+1
e=g+(l1^ -1)
f=l1+b-g
j=Fn11469(m,y,z+(e+f)+5)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0))=j
if e!=0{goto i
}
j:C= *_i32(a,uint32(l0)+4)
k=C+e
l=1
*_i32(a,uint32(l0)+4)=k+l
D= *_i32(a,uint32(l0))
E=61
*_u8(a,uint32(D+k))=uint8(E)
n= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=n+l
F= *_i32(a,uint32(l0))
G=34
*_u8(a,uint32(n+F))=uint8(G)
if f!=0{goto k
}
l:J= *_i32(a,uint32(l0)+4)
o=J+f
p=1
*_i32(a,uint32(l0)+4)=o+p
K= *_i32(a,uint32(l0))
L=34
*_u8(a,uint32(K+o))=uint8(L)
q= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=q+p
N= *_i32(a,uint32(l0))
O=10
*_u8(a,uint32(q+N))=uint8(O)
return
b:P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(l0)+4)
r=Fn11469(m,P,b+Q+2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0))=r
if b!=0{goto m
}
n:T= *_i32(a,uint32(l0)+4)
s=T+b
*_i32(a,uint32(l0)+4)=s+1
U= *_i32(a,uint32(l0))
V=10
*_u8(a,uint32(U+s))=uint8(V)
return
a:return
i:B= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,j+B,l1,e)
goto j
k:H= *_i32(a,uint32(l0))
I= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,H+I,g,f)
goto l
m:S= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,r+S,l1,b)
goto n
f:Z= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,t+Z,l1,b)
goto g
}
func Fn11084(m*base.Module,l0 float64,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var a4,c,af,T,ag,ah,n,a5,ai,b,a6,aj,a7,z,A,ak int32
var a8,a9,U,ba,V,W,al,am,h,d,B,C,an,bb,bc,o int32
var ao,ap,aq,D,p,ar,as,q,at,au,E,av,r,aw,ax,s int32
var ay,X,F,t,az,aA,u,aB,aC,aD,f,e,g,i,bd,G int32
var H,Y,Z,aE,aa,aF,aG,ab,v,w,x,j,k,l,I,J int32
var aH,aI,ac,aJ,aK,aL,K,L,be,aM,bf,bg,N,O,aN,bh int32
var bi,bj,P,ad,aO,aP,Q,aQ,aR,aS,aT,ae,bk,aU,aV,aW int32
var aX,aY,R,S,aZ,a0,a1,a2,bl,a3,bm,y int32
_=bf
a4=m.G0
c=a4-16
m.G0=c
af=l1>>31
T=l1^af-af+1
if base.F64_eq(l0,float64(0))!=0{goto i
}
b=Fn13798(m,l0,l4|2,l1,l2,l3,c+12)
a=m.M
a6=m.ExcPending
if a6!=0{goto j
}
aj= *_i32(a,uint32(l2))
if aj==9999{goto k
}
al=0
if l4!=0{goto l
}
am=al
m:h=am+T
d=Fn38022(m,h+1)
a=m.M
if d==0{goto n
}
if h==0{goto o
}
o=h-1
if(d^b)&3!=0{goto p
}
ao=0
if b&3==ao{goto f
}
if o==0{goto f
}
ap=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(d))=uint8(ap)
if ap==0{goto q
}
aq=1
D=d+aq
p=h-2
ar=0
as=base.B2i32(p!=ar)
q=b+aq
if q&3==ar{f=D
e=q
g=p
i=as
goto a
}
if p==0{f=D
e=q
g=p
i=as
goto a
}
at=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(D))=uint8(at)
if at==0{j=D
k=q
l=p
goto b
}
au=2
E=d+au
av=3
r=h-av
aw=0
ax=base.B2i32(r!=aw)
s=b+au
if s&av==aw{f=E
e=s
g=r
i=ax
goto a
}
if r==0{f=E
e=s
g=r
i=ax
goto a
}
ay=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(E))=uint8(ay)
if ay==0{j=E
k=s
l=r
goto b
}
X=3
F=d+X
t=h-4
az=0
aA=base.B2i32(t!=az)
u=b+X
if u&X==az{f=F
e=u
g=t
i=aA
goto a
}
if t==0{f=F
e=u
g=t
i=aA
goto a
}
aB=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(F))=uint8(aB)
if aB==0{j=F
k=u
l=t
goto b
}
aC=4
aD=h-5
f=d+aC
e=b+aC
g=aD
i=base.B2i32(aD!=0)
a:if i==0{K=f
L=e
goto d
}
bd=int32(*_u8(a,uint32(e)))
if bd==0{v=f
w=e
x=g
goto e
}
if uint32(g)<4{v=f
w=e
x=g
goto e
}
G=f
H=e
Y=g
r:Z= *_i32(a,uint32(H))
aE= -2139062144
if(16843008-Z|Z)&aE!=aE{j=G
k=H
l=Y
goto b
}
*_i32(a,uint32(G))=Z
aa=4
aF=G+aa
aG=H+aa
ab=Y-aa
if 3<uint32(ab){G=aF
H=aG
Y=ab
goto r
}
v=aF
w=aG
x=ab
e:if x==0{K=v
L=w
goto d
}
j=v
k=w
l=x
b:I=j
J=k
aH=l
s:aI=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(I))=uint8(aI)
if aI==0{K=I
L=J
goto d
}
ac=1
aJ=I+ac
aK=J+ac
aL=aH-ac
if aL!=0{I=aJ
J=aK
aH=aL
goto s
}
K=aJ
L=aK
d:be=0
*_u8(a,uint32(K))=uint8(be)
aM=L
t:bf=Fn37997(m,aM)
a=m.M
bg= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=d+(bg-b)
N=b-4
O= *_i32(a,uint32(N))
*_i32(a,uint32(b))=O
*_i32(a,uint32(b)+4)=int32(1)<<(uint(O)%32)
if 8<=O{goto u
}
aN=O<<2
bh= *_i32(a,uint32(aN)+uint32(_consts[92]))
*_i32(a,uint32(N))=bh
*_i32(a,uint32(aN)+uint32(_consts[92]))=N
v:bi= *(*int32)(unsafe.Add(a,_consts[93]))
if bi==b{goto w
}
x:bj= *_i32(a,uint32(c)+12)
P=bj
ad=d
aO=h
y:aP=ad+aO
Q=aP+(P^ -1)
if Q!=0{goto z
}
a3=P
A:bm=0
*_u8(a,uint32(a3))=uint8(bm)
y=ad
c:m.G0=c+16
return y
i:ag=0
*_u8(a,uint32(l3))=uint8(ag)
*_i32(a,uint32(l2))=l4^1
if l1!=0{goto B
}
ah=2
C:n=Fn38022(m,ah)
a=m.M
if n==0{y=ag
goto c
}
a5=48
*_u16(a,uint32(n))=uint16(a5)
ai=n+1
*_i32(a,uint32(c)+12)=ai
if l1!=0{P=ai
ad=n
aO=T
goto y
}
y=n
goto c
B:ah=T
goto C
j:return 0
k: *_i32(a,uint32(l2))=0
a7=int32(*_u8(a,uint32(b)))
z=b-4
A= *_i32(a,uint32(z))
*_i32(a,uint32(b))=A
*_i32(a,uint32(b)+4)=int32(1)<<(uint(A)%32)
if 8<=A{goto D
}
ak=A<<2
a8= *_i32(a,uint32(ak)+uint32(_consts[92]))
*_i32(a,uint32(z))=a8
*_i32(a,uint32(ak)+uint32(_consts[92]))=z
E:a9= *(*int32)(unsafe.Add(a,_consts[93]))
if a9==b{goto F
}
G:if a7==73{goto H
}
U=9251903
I:ba=Fn37997(m,U)
a=m.M
V=ba+1
W=Fn38022(m,V)
a=m.M
if W==0{goto g
}
if V==0{goto g
}
base.MemoryCopy(m,W,U,V)
g:y=W
goto c
D:Fn38023(m,z)
a=m.M
goto E
F: *(*int32)(unsafe.Add(a,_consts[93]))=0
goto G
H:U=9285248
goto I
l:am=aj
goto m
n:B=b-4
C= *_i32(a,uint32(B))
*_i32(a,uint32(b))=C
*_i32(a,uint32(b)+4)=int32(1)<<(uint(C)%32)
if 8<=C{goto J
}
an=C<<2
bb= *_i32(a,uint32(an)+uint32(_consts[92]))
*_i32(a,uint32(B))=bb
*_i32(a,uint32(an)+uint32(_consts[92]))=B
K:bc= *(*int32)(unsafe.Add(a,_consts[93]))
if bc==b{goto L
}
M:y=al
goto c
J:Fn38023(m,B)
a=m.M
goto K
L: *(*int32)(unsafe.Add(a,_consts[93]))=0
goto M
o:aM=b
goto t
p:v=d
w=b
x=o
goto e
f:f=d
e=b
g=o
i=base.B2i32(o!=ao)
goto a
q:j=d
k=b
l=o
goto b
u:Fn38023(m,N)
a=m.M
goto v
w: *(*int32)(unsafe.Add(a,_consts[93]))=0
goto x
z:aQ=Q&3
if aQ!=0{goto N
}
aW=Q
O:if 3<=uint32(aP-P-2){goto P
}
h:bl= *_i32(a,uint32(c)+12)
a3=bl
goto A
N:aR=Q
aS=aQ
Q:aT= *_i32(a,uint32(c)+12)
ae=1
*_i32(a,uint32(c)+12)=aT+ae
bk=48
*_u8(a,uint32(aT))=uint8(bk)
aU=aR-ae
aV=aS-ae
if aV!=0{aR=aU
aS=aV
goto Q
}
aW=aU
goto O
P:aX=aW
R:aY= *_i32(a,uint32(c)+12)
R=1
*_i32(a,uint32(c)+12)=aY+R
S=48
*_u8(a,uint32(aY))=uint8(S)
aZ= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=aZ+R
*_u8(a,uint32(aZ))=uint8(S)
a0= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=a0+R
*_u8(a,uint32(a0))=uint8(S)
a1= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=a1+R
*_u8(a,uint32(a1))=uint8(S)
a2=aX-4
if a2!=0{aX=a2
goto R
}
goto h
goto h
}
func Fn11542(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,b,n,o,A,B,p,C,l,D,q,E,F,G,H,f int32
var g,h,r,I,J,K,L,N,O,i,P,Q,R,S,d,e int32
var T,s,t,U,u,v,V,W,X,w,c,Y,Z,aa,x,ab int32
var y,ac,j,ad,ae,af,k int32
var ag,ah,ai int64
z=m.G0
b=z-16
m.G0=b
n= *_i32(a,uint32(l0)+32)
if n&262143!=1022{goto h
}
o=0
i:if o==0{goto j
}
p= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=p
C= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=C
l= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=l
if p&65280!=0{goto k
}
l:q= -1
E=Fn12019(m,b,l2)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E== -1{goto m
}
H=m.G0
f=H-16
m.G0=f
g=1
h= *_i32(a,uint32(l0)+32)
r=int32(*_u8(a,uint32(b)+8))
if int32(uint32(h)>>(uint(r)%32))&g!=0{j=g
goto c
}
if h&29392896==0{i=h
goto f
}
if r!=8{i=h
goto f
}
I= *_i32(a,uint32(l0)+24)
J= *_i32(a,uint32(b))
K= *_i32(a,uint32(J)+16)
ag= *_i64(a,uint32(l0+28))
*_i64(a,uint32(f)+8)=ag
L=Fn12058(m,I,f+8,K)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L!=0{j=g
goto c
}
O= *_i32(a,uint32(l0)+32)
i=O
f:if i&32==0{goto g
}
P=int32(*_u8(a,uint32(b)+8))
if P!=4{goto g
}
Q=Fn12050(m,i,b)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if Q!=0{j=g
goto c
}
g:S=m.G0
d=S-32
m.G0=d
ah= *_i64(a,uint32(l0)+28)
*_i64(a,uint32(d)+24)=ah
e=Fn11835(m,d+24)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
s=int32(*_u8(a,uint32(b)+8))
if s==10{goto n
}
u=b
v=s
o:switch v&255-2{case 0,1,16:goto p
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
case 17:goto B
default:w=8793884
}
C:c=w
a:Y= *_i32(a,uint32(l0)+24)
Z= *_i32(a,uint32(Y)+4)
*_i32(a,uint32(d)+12)=e
*_i32(a,uint32(d)+8)=l1
*_i32(a,uint32(d)+4)=Z
*_i32(a,uint32(d))=c
Fn13878(m,9203830,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
x= *_i32(a,uint32(e)+4)
if x&64!=0{goto d
}
ab= *_i32(a,uint32(e))
y=ab-1
*_i32(a,uint32(e))=y
if y!=0{goto d
}
if x&128!=0{goto D
}
Fn11415(m,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
d:m.G0=d+32
j=0
c:m.G0=f+16
if j==0{goto E
}
Fn13803(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
af= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+8)=af
ai= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=ai
k=0
e:m.G0=b+16
return k
h:o=n&33554431
goto i
j:A=Fn12019(m,l0,l2)
a=m.M
B=m.ExcPending
if B==0{k=A
goto e
}
b:return 0
k:D= *_i32(a,uint32(l))
*_i32(a,uint32(l))=D+1
goto l
m:Fn13803(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
k=q
goto e
p:w=8787396
goto C
w:base.Wasm_trap_unreachable()
for{}
B:c=8524527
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
u:V= *_i32(a,uint32(u))
W= *_i32(a,uint32(V)+16)
X= *_i32(a,uint32(W)+4)
c=X+20
goto a
n:t= *_i32(a,uint32(b))
U=int32(*_u8(a,uint32(t)+16))
u=t+8
v=U
goto o
D:Fn38023(m,e)
a=m.M
goto d
E:Fn13803(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
k=q
goto e
}
func Fn11736(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,c,r,s,O,P,j,t,u,Q,R,S,v,k,w,T int32
var l,x,y,U,d,n,V,z,o,A,f,g,B,W,X,C int32
var p,D,q,h,E,b,Y,F,G,Z,H,aa,ab,I,ac,ad int32
var ae,af,ag,ah,ai,e,aj,ak,al,J,am,an,ao,i int32
var ap,K,aq,L,ar,as,at int64
N=m.G0
c=N-32
m.G0=c
r= *_i32(a,uint32(l0)+28)
if 2<=uint32(r){goto i
}
if r==0{goto j
}
j=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==4{goto k
}
u=1
if t==u{goto l
}
R=Fn11526(m,j,c+8,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto e
}
v=9
k=u
w=j
m:Fn11503(m,v,k,0,k,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f:m.G0=c+32
return
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(i)
goto f
e:l= *(*int32)(unsafe.Add(a,_consts[94]))
K=base.I64_extend_i32_s(l)
aq= *_i64(a,uint32(c)+8)
if K==aq{i=l
goto c
}
x= *(*int32)(unsafe.Add(a,_consts[95]))
if x==0{goto n
}
b=x
o:Y=int32(*_u8(a,uint32(b)+38))
if Y==0{goto p
}
e= *_i32(a,uint32(b)+20)
aj= *_i32(a,uint32(b)+24)
if e==aj{goto b
}
ak=int32(*_u8(a,uint32(e)+4))
if ak&64!=0{goto b
}
al= *_i32(a,uint32(e))
J=al-1
*_i32(a,uint32(e))=J
if J!=0{goto b
}
Fn11415(m,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:as= *_i64(a,uint32(c)+8)
an=Fn13647(m,as)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+20)=an
at= *_i64(a,uint32(c)+8)
*(*uint32)(unsafe.Add(a,_consts[94]))=uint32(at)
i=l
goto c
k:ap= *_i64(a,uint32(j))
*_i64(a,uint32(c)+8)=ap
goto e
i:s=1
Fn11502(m,0,s)
a=m.M
O=m.ExcPending
if O==0{v=s
k=0
w=0
goto m
}
a:return
j:P= *(*int32)(unsafe.Add(a,_consts[94]))
i=P
goto c
l:Q= *(*int32)(unsafe.Add(a,_consts[94]))
i=Q
goto c
n:y= *(*int32)(unsafe.Add(a,_consts[96]))
U= *(*int32)(unsafe.Add(a,_consts[97]))
d= *_i32(a,uint32(U)+80)
n= *_i32(a,uint32(y)+16)
V= *_i32(a,uint32(y)+12)
L= *_i64(a,uint32(d)+8)
z= *_i32(a,uint32(n+(V|base.I32_wrap_i64(L))<<2))
if z== -1{goto q
}
o=z+n
A= *_i32(a,uint32(o)+24)
if A==d{q=o
goto g
}
f=o
g=A
r:ar= *_i64(a,uint32(f)+16)
if ar!=L{goto d
}
if g==0{goto d
}
B= *_i32(a,uint32(g)+16)
W= *_i32(a,uint32(d)+16)
if B!=W{goto d
}
X=Fn37983(m,g+20,d+20,B)
a=m.M
if X==0{q=f
goto g
}
d:C= *_i32(a,uint32(f)+12)
if C== -1{goto s
}
p=C+n
D= *_i32(a,uint32(p)+24)
if D!=d{f=p
g=D
goto r
}
q=p
g:h=q
h:if h==0{goto t
}
E= *_i32(a,uint32(h))
*(*int32)(unsafe.Add(a,_consts[95]))=E
b=E
goto o
q:h=0
goto h
s:h=0
goto h
t: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=K
goto f
p:F= *(*int32)(unsafe.Add(a,_consts[98]))
if F==0{goto u
}
I=F
v:ac= *(*int32)(unsafe.Add(a,_consts[97]))
ad= *_i32(a,uint32(ac)+80)
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=b
ae=Fn13284(m,I,ad,c+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto b
}
ag=1
*_u8(a,uint32(b)+38)=uint8(ag)
ah= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+24)=ah
ai=int32(*_u8(a,uint32(b)+36))
*_u8(a,uint32(b)+37)=uint8(ai)
goto b
u:G=Fn11440(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[98]))=G
H=0
Fn13253(m,G,8,H,H)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[98]))
I=ab
goto v
}
func Fn11861(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,J,k,K,L,f,s,t,u,o,v,N,O,P,g,p int32
var w,Q,x,R,S,T,l,y,z,U,A,V,B,d,e,W int32
var h,X,C,D,Y,Z,aa,ab,q,ac,ad,n,ae,af,r,E int32
var F,i,G,ag,ah,ai,aj,ak,al,am,H,an,ao,I,j,b int32
var ap,aq int32
c=0
J=m.G0
k=J-16
m.G0=k
K=int32(*_u16(a,uint32(l1)))
if K!=64{b=c
goto a
}
L=int32(*_u8(a,uint32(l1)+16))
if L!=6{goto g
}
f= *_i32(a,uint32(l1)+8)
s= *_i32(a,uint32(f)+16)
t= *(*int32)(unsafe.Add(a,_consts[97]))
u= *_i32(a,uint32(t)+260)
o= *_i32(a,uint32(u)+16)
if s==o{goto h
}
g=s
p=t
i:w= *_i32(a,uint32(p)+264)
Q= *_i32(a,uint32(w)+16)
if Q==g{goto j
}
l=g
y=p
k:z= *_i32(a,uint32(y)+84)
U= *_i32(a,uint32(z)+16)
if U!=l{goto l
}
A=20
V=Fn13678(m,f+A,l,z+A,l)
a=m.M
if V!=0{goto m
}
B=3
n:d=B
e:if d!=0{goto o
}
ak=int32(*_u8(a,uint32(l1)+16))
if ak!=6{goto p
}
al= *_i32(a,uint32(l1)+8)
am=int32(*_u16(a,uint32(l1)+2))
H=Fn11865(m,al,am)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
*_i32(a,uint32(l0))=H
ao=int32(*_u8(a,uint32(H)+4))
if ao&64!=0{goto q
}
I=262
r:j=I
d: *_i32(a,uint32(l0)+8)=j
b=1
a:m.G0=k+16
return b
p:Fn13872(m,64,8937478,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
g:Fn13872(m,64,8937478,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
h:v=20
N=Fn13678(m,f+v,o,u+v,o)
a=m.M
if N!=0{O= *(*int32)(unsafe.Add(a,_consts[97]))
P= *_i32(a,uint32(f)+16)
g=P
p=O
goto i
}
d=1
goto e
j:x=20
R=Fn13678(m,f+x,g,w+x,g)
a=m.M
if R!=0{S= *(*int32)(unsafe.Add(a,_consts[97]))
T= *_i32(a,uint32(f)+16)
l=T
y=S
goto k
}
d=2
goto e
l:d=0
goto e
m:B=0
goto n
o:e= *(*int32)(unsafe.Add(a,_consts[99]))
if e==0{goto c
}
W=int32(*_u8(a,uint32(e)+6))
if W&64!=0{goto c
}
h= *(*int32)(unsafe.Add(a,_consts[100]))
if h==0{goto s
}
if d!=2{goto c
}
Z= *_i32(a,uint32(h)+16)
if Z&2!=0{goto c
}
aa= *_i32(a,uint32(h)+8)
if aa!=0{goto t
}
Fn13872(m,64,8485986,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
f:ag=int32(*_u8(a,uint32(e)+6))
if ag&64!=0{b=c
goto a
}
ah=int32(*_u8(a,uint32(G)+16))
if ah&2!=0{b=c
goto a
}
*_i32(a,uint32(l0))=i
ai=int32(*_u8(a,uint32(i)+4))
if ai&64!=0{j=6
goto d
}
aj= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aj+1
j=262
goto d
t:F= *_i32(a,uint32(h)+8)
if F==0{b=c
goto a
}
i=F
G=h
goto f
c:switch d-2{case 0:goto u
case 1:b=c
goto a
default:}
q= *(*int32)(unsafe.Add(a,_consts[100]))
if q==0{b=c
goto a
}
if e==0{b=c
goto a
}
ac=int32(*_u8(a,uint32(e)+6))
if ac&64!=0{b=c
goto a
}
ad=int32(*_u8(a,uint32(q)+16))
if ad&2!=0{b=c
goto a
}
n= *_i32(a,uint32(q)+4)
*_i32(a,uint32(l0))=n
ae=int32(*_u8(a,uint32(n)+4))
if ae&64!=0{j=6
goto d
}
af= *_i32(a,uint32(n))
*_i32(a,uint32(n))=af+1
j=262
goto d
s:X= *_i32(a,uint32(e)+8)
if X==0{goto c
}
if d==2{goto v
}
C=9113645
w:if d==1{goto x
}
D=C
y: *_i32(a,uint32(k))=D
Fn13872(m,64,8876080,k)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
v:C=8486166
goto w
x:D=8866410
goto y
b:return 0
u:r= *(*int32)(unsafe.Add(a,_consts[100]))
if r==0{b=c
goto a
}
E= *_i32(a,uint32(r)+8)
if E==0{b=c
goto a
}
if e!=0{i=E
G=r
goto f
}
b=c
goto a
q:I=6
goto r
}
func Fn11895(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var E,b,F,G,t,H,I,J,K,L,N,O,P,Q,c,f int32
var R,u,e,o,S,v,p,w,i,j,x,T,U,y,q,z int32
var r,k,A,l,V,W,X,Y,Z,aa,n,ab,ac,d,g,h int32
var B,ad,ae,C,af,ag,ah,ai int32
var D,aj,ak,s,al,am,an,ao int64
_=aj
E=m.G0
b=E-32
m.G0=b
F= *(*int32)(unsafe.Add(a,_consts[101]))
if uint32(F)<uint32(b){goto h
}
Fn11863(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:G= *(*int32)(unsafe.Add(a,_consts[102]))
t= *_i32(a,uint32(l1)+8)
Fn11891(m,b+8,t)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn11892(m,G,b+8,t)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(b)+8))
if J!=1{goto e
}
K=int32(*_u8(a,uint32(b)+24))
if K==6{goto e
}
Fn13646(m,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e:if l3!=0{goto i
}
P=Fn11847(m,l0,80,b+8,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c=P
j:f=4
R=int32(*_u8(a,uint32(b)+8))
if R!=1{d=f
goto b
}
u= *(*int32)(unsafe.Add(a,_consts[103]))
e= *_i32(a,uint32(b)+16)
D= *_i64(a,uint32(e)+8)
if D==0{goto k
}
s=D
l:o= *_i32(a,uint32(u)+16)
S= *_i32(a,uint32(u)+12)
v= *_i32(a,uint32(o+(S|base.I32_wrap_i64(s))<<2))
if v== -1{goto m
}
p=v+o
w= *_i32(a,uint32(p)+24)
if w==e{r=p
goto f
}
i=p
j=w
n:al= *_i64(a,uint32(i)+16)
if al!=s{goto d
}
if j==0{goto d
}
x= *_i32(a,uint32(j)+16)
T= *_i32(a,uint32(e)+16)
if x!=T{goto d
}
U=Fn37983(m,j+20,e+20,x)
a=m.M
if U==0{r=i
goto f
}
d:y= *_i32(a,uint32(i)+12)
if y== -1{goto o
}
q=y+o
z= *_i32(a,uint32(q)+24)
if z!=e{i=q
j=z
goto n
}
r=q
f:k=r
g:if k!=0{goto p
}
if l2!=0{d=f
goto b
}
aa=int32(*_u8(a,uint32(b)+8))
if aa!=1{d=f
goto b
}
n= *_i32(a,uint32(b)+16)
ab= *_i32(a,uint32(n)+16)
if ab!=20{d=f
goto b
}
am= *_i64(a,uint32(n)+20)
an= *_i64(a,uint32(n+28))
ao=int64(*_u32(a,uint32(n+36)))
if am^8315178041243628648|(an^7307195284741582704)|(ao^1919247457)!=0{d=f
goto b
}
Fn13870(m,8192,9086237,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=f
b: *_i32(a,uint32(c)+16)=d
g=int32(*_u8(a,uint32(c)+24))
if g==173{goto q
}
h=3
r:switch l2-1{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
default:}
B=2
*_u8(a,uint32(l0))=uint8(B)
*_u8(a,uint32(c)+27)=uint8(B)
c:m.G0=b+32
return c
a:return 0
i:N=Fn11908(m,l0,80,b+8,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto j
k:aj=Fn13772(m,e)
a=m.M
ak= *_i64(a,uint32(e)+8)
s=ak
goto l
m:k=0
goto g
o:k=0
goto g
p:A=2
l= *_i32(a,uint32(k))
V=int32(*_u8(a,uint32(l)+9))
if V!=1{d=A
goto b
}
W= *_i32(a,uint32(l))
X= *_i32(a,uint32(l)+4)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,W)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_u8(a,uint32(l)+9)=uint8(Y)
d=A
goto b
q:h=1
goto r
w:ah=h*5+g
*_u8(a,uint32(c)+24)=uint8(ah)
goto c
v:ag=h<<2+g
*_u8(a,uint32(c)+24)=uint8(ag)
goto c
u:C=2
*_u8(a,uint32(l0))=uint8(C)
*_u8(a,uint32(c)+27)=uint8(C)
af=h*3+g
*_u8(a,uint32(c)+24)=uint8(af)
goto c
t:ae=h<<1+g
*_u8(a,uint32(c)+24)=uint8(ae)
goto c
s:ad=g+h
*_u8(a,uint32(c)+24)=uint8(ad)
goto c
}
func Fn12490(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,e,n,x,y,z,A,c,B,C,D,f,j,E,o,p int32
var F,q,G,H,I,b,J,r,K,L,d,N,O,s,P,g int32
var k,Q,R,t,u,S,l,v,T,h,U,i int32
var V,W int64
w=m.G0
e=w-16
m.G0=e
*_i32(a,uint32(l0))=l1
n=l0+4
x= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(x))
z= *_i32(a,uint32(l0)+40)
A= *_i32(a,uint32(l1)+12)
c=Fn12109(m,n,y,e+12,z+A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c==0{goto e
}
D= *_i32(a,uint32(n))
f= *_i32(a,uint32(D)+12)
j= *_i32(a,uint32(e)+12)
if uint32(j)<=12{goto f
}
o=j-1
p= *_i32(a,uint32(f)+20)
if uint32(p)<=uint32(o){goto g
}
q=o
h:G= *_i32(a,uint32(f)+28)
H=int32(*_u8(a,uint32(G+q*20)+11))
if H&6==0{goto b
}
i:I= *_i32(a,uint32(l1)+4)
b=l0+I
J=int32(*_u8(a,uint32(b)+8))
switch J{case 0:goto j
default:case 10:goto k
}
l:d=Fn11437(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i64(a,uint32(d))=111669149698
*_i32(a,uint32(d)+24)=0
O= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
V= *_i64(a,uint32(b))
*_i32(a,uint32(b))=d
*_i32(a,uint32(d)+16)=O
*_i64(a,uint32(d)+8)=V
s=d
m: *_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=s
i=l1+28
c:m.G0=e+16
return i
a:return 0
e:C= *_i32(a,uint32(l0))
i=C
goto c
b:P= *_i32(a,uint32(l1)+4)
g=l0+P
k= *_i32(a,uint32(g)+8)
if k==0{goto n
}
if k&65280==0{h=g
goto d
}
if k&255==10{goto o
}
l=g
p:v= *_i32(a,uint32(l))
T= *_i32(a,uint32(v))
*_i32(a,uint32(v))=T+1
h=l
d:W= *_i64(a,uint32(h))
U= *_i32(a,uint32(h)+8)
*_i32(a,uint32(c)+8)=U
*_i64(a,uint32(c))=W
i=l1+28
goto c
f:E= *_i32(a,uint32(f))
if int32(uint32(E)>>(uint(j<<1)%32))&192!=0{goto i
}
goto b
g:F=int32(*_u8(a,uint32(f)+5))
if F&64==0{goto b
}
q=p
goto h
j: *_i32(a,uint32(b)+8)=1
goto l
k:r= *_i32(a,uint32(b))
K= *_i32(a,uint32(r))
*_i32(a,uint32(r))=K+1
L= *_i32(a,uint32(b))
s=L
goto m
n: *_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(c)+8)=1
R= *_i32(a,uint32(l0))
i=R+28
goto c
o:t= *_i32(a,uint32(g))
u=t+8
S=int32(*_u8(a,uint32(t)+17))
if S==0{h=u
goto d
}
l=u
goto p
}
func Fn12590(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,k,l,n,o,D,E,f,p,F,g,G,H,c int32
var q,r,I,J,K,b,L,N,O,s,P,Q,t,u,v,R int32
var h,w,S,e,T,x,U,V,d,y,W,X,i,j,Y,z int32
var Z,aa,ab int32
var ac,ad int64
A=m.G0
B=m.G4
if A-B<65536{goto f
}
C=m.G0
m.G0=C-32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l1)+8)
n=l0+l
o=int32(*_u8(a,uint32(n)+8))
if o==0{goto g
}
f=n
p=o
h:if p&255==6{goto i
}
g=Fn13649(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if g!=0{c=g
q=g
goto d
}
H= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+H)+8)=0
a:aa= *_i32(a,uint32(l0))
ab=m.G0
m.G0=ab+32
return aa+28
f:base.Wasm_trap_unreachable()
for{}
g:Fn12090(m,l,l0)
a=m.M
D=m.ExcPending
if D==0{E=int32(*(*uint8)(unsafe.Add(a,_consts[104])))
f=28089048
p=E
goto h
}
b:return 0
d:r=0
I= *_i32(a,uint32(l1)+12)
J= *_i32(a,uint32(k)+20)
K= *_i32(a,uint32(J)+20)
b=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,k,q,r,r,l0+I)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if c==0{goto c
}
N=int32(*_u8(a,uint32(c)+4))
if N&64!=0{goto c
}
O= *_i32(a,uint32(c))
s=O-1
*_i32(a,uint32(c))=s
if s!=0{goto c
}
Fn11415(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
c:Q= *_i32(a,uint32(l1)+12)
if l0+Q!=b{goto j
}
V=int32(*_u8(a,uint32(b)+8))
if V!=10{goto a
}
d= *_i32(a,uint32(b))
y= *_i32(a,uint32(d))
if y==1{goto k
}
*_i32(a,uint32(d))=y-1
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+8)
Y= *_i32(a,uint32(i)+12)
z= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b)+8)=z
*_i32(a,uint32(b)+4)=Y
*_i32(a,uint32(b))=j
if z&65280==0{goto a
}
Z= *_i32(a,uint32(j))
*_i32(a,uint32(j))=Z+1
goto a
i:F= *_i32(a,uint32(f))
c=0
q=F
goto d
j:t= *_i32(a,uint32(b)+8)
if t&65280==0{e=b
goto e
}
if t&255==10{goto l
}
h=b
m:w= *_i32(a,uint32(h))
S= *_i32(a,uint32(w))
*_i32(a,uint32(w))=S+1
e=h
e:ac= *_i64(a,uint32(e))
T= *_i32(a,uint32(l1)+12)
x=l0+T
U= *_i32(a,uint32(e)+8)
*_i32(a,uint32(x)+8)=U
*_i64(a,uint32(x))=ac
goto a
l:u= *_i32(a,uint32(b))
v=u+8
R=int32(*_u8(a,uint32(u)+17))
if R==0{e=v
goto e
}
h=v
goto m
k:ad= *_i64(a,uint32(d)+8)
W= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=W
*_i64(a,uint32(b))=ad
Fn11458(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto a
goto a
}
func Fn12657(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,B,k,l,n,o,C,D,f,p,E,g,F,G,c int32
var q,H,I,J,b,K,L,N,r,O,P,s,t,u,Q,h int32
var v,R,e,S,w,T,U,d,x,V,W,i,j,X,y,Y int32
var Z,aa int32
var ab,ac int64
z=m.G0
A=m.G4
if z-A<65536{goto f
}
B=m.G0
m.G0=B-32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l1)+8)
n=l0+l
o=int32(*_u8(a,uint32(n)+8))
if o==0{goto g
}
f=n
p=o
h:if p&255==6{goto i
}
g=Fn13649(m,f)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if g!=0{c=g
q=g
goto d
}
G= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+G)+8)=0
a:Z= *_i32(a,uint32(l0))
aa=m.G0
m.G0=aa+32
return Z+28
f:base.Wasm_trap_unreachable()
for{}
g:Fn12090(m,l,l0)
a=m.M
C=m.ExcPending
if C==0{D=int32(*(*uint8)(unsafe.Add(a,_consts[104])))
f=28089048
p=D
goto h
}
b:return 0
d:H= *_i32(a,uint32(l1)+12)
I= *_i32(a,uint32(k)+20)
J= *_i32(a,uint32(I)+20)
b=m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,k,q,3,0,l0+H)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if c==0{goto c
}
L=int32(*_u8(a,uint32(c)+4))
if L&64!=0{goto c
}
N= *_i32(a,uint32(c))
r=N-1
*_i32(a,uint32(c))=r
if r!=0{goto c
}
Fn11415(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
c:P= *_i32(a,uint32(l1)+12)
if l0+P!=b{goto j
}
U=int32(*_u8(a,uint32(b)+8))
if U!=10{goto a
}
d= *_i32(a,uint32(b))
x= *_i32(a,uint32(d))
if x==1{goto k
}
*_i32(a,uint32(d))=x-1
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+8)
X= *_i32(a,uint32(i)+12)
y= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b)+8)=y
*_i32(a,uint32(b)+4)=X
*_i32(a,uint32(b))=j
if y&65280==0{goto a
}
Y= *_i32(a,uint32(j))
*_i32(a,uint32(j))=Y+1
goto a
i:E= *_i32(a,uint32(f))
c=0
q=E
goto d
j:s= *_i32(a,uint32(b)+8)
if s&65280==0{e=b
goto e
}
if s&255==10{goto l
}
h=b
m:v= *_i32(a,uint32(h))
R= *_i32(a,uint32(v))
*_i32(a,uint32(v))=R+1
e=h
e:ab= *_i64(a,uint32(e))
S= *_i32(a,uint32(l1)+12)
w=l0+S
T= *_i32(a,uint32(e)+8)
*_i32(a,uint32(w)+8)=T
*_i64(a,uint32(w))=ab
goto a
l:t= *_i32(a,uint32(b))
u=t+8
Q=int32(*_u8(a,uint32(t)+17))
if Q==0{e=u
goto e
}
h=u
goto m
k:ac= *_i64(a,uint32(d)+8)
V= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=V
*_i64(a,uint32(b))=ac
Fn11458(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto a
goto a
}
func Fn12722(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,aa,c,f,ab,ac,g,B,C,D,ad,ae,af,E,F,ag int32
var ah,h,G,d,s,ai,H,t,I,i,j,J,aj,ak,K,u int32
var L,v,k,N,e,w,al,O,x,P,l,n,Q,am,an,R int32
var y,S,z,o,T,b,ao,ap,aq,ar,p,as,at,q,U,V int32
var W,au,av,A,aw,ax,ay,az,aA,aB,r int32
var X,aC,Y,aD int64
Z= *_i32(a,uint32(l0)+40)
aa= *_i32(a,uint32(l1)+16)
c= *_i32(a,uint32(Z+aa))
if c==0{goto f
}
if c&1!=0{goto f
}
f= *_i32(a,uint32(c))
ab= *_i32(a,uint32(c)+4)
ac= *_i32(a,uint32(l1)+12)
g=l0+ac
B= *_i32(a,uint32(c)+8)
*_i32(a,uint32(g)+8)=B
*_i32(a,uint32(g)+4)=ab
*_i32(a,uint32(g))=f
if B&65280==0{r=l1
goto b
}
C= *_i32(a,uint32(f)+4)
if C&15!=8{goto m
}
D=0
n:if D==0{goto o
}
Fn13807(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
r=l1
b:return r+28
f: *_i32(a,uint32(l0))=l1
af= *_i32(a,uint32(l1)+8)
E=16
F=af+E
ag= *_i32(a,uint32(l1)+4)
ah=m.G0
h=ah-E
m.G0=h
G= *(*int32)(unsafe.Add(a,_consts[105]))
d= *_i32(a,uint32(F))
s= *_i32(a,uint32(G)+16)
ai= *_i32(a,uint32(G)+12)
X= *_i64(a,uint32(d)+8)
H= *_i32(a,uint32(s+(ai|base.I32_wrap_i64(X))<<2))
if H== -1{goto p
}
t=H+s
I= *_i32(a,uint32(t)+24)
if I==d{v=t
goto g
}
i=t
j=I
q:aC= *_i64(a,uint32(i)+16)
if aC!=X{goto c
}
if j==0{goto c
}
J= *_i32(a,uint32(j)+16)
aj= *_i32(a,uint32(d)+16)
if J!=aj{goto c
}
ak=Fn37983(m,j+20,d+20,J)
a=m.M
if ak==0{v=i
goto g
}
c:K= *_i32(a,uint32(i)+12)
if K== -1{goto r
}
u=K+s
L= *_i32(a,uint32(u)+24)
if L!=d{i=u
j=L
goto q
}
v=u
g:k=v
h:if k==0{goto s
}
T=k
t:b= *_i32(a,uint32(T))
if b!=0{goto u
}
i:ao= *_i32(a,uint32(l1)+8)
ap= *_i32(a,uint32(ao))
*_i32(a,uint32(h))=ap
Fn13876(m,0,9595810,h)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ar)+8)=0
d:m.G0=h+16
aB= *_i32(a,uint32(l0))
r=aB
goto b
m:D=C&128
goto n
o:ad= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ad+1
r=l1
goto b
a:return 0
u:p= *_i32(a,uint32(b))
as= *_i32(a,uint32(b)+4)
at= *_i32(a,uint32(l1)+12)
q=l0+at
U= *_i32(a,uint32(b)+8)
*_i32(a,uint32(q)+8)=U
*_i32(a,uint32(q)+4)=as
*_i32(a,uint32(q))=p
if U&65280==0{goto j
}
V= *_i32(a,uint32(p)+4)
if V&15!=8{goto v
}
W=0
w:if W==0{goto x
}
Fn13807(m,q)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
j:A= *_i32(a,uint32(b)+12)
if A&4!=0{goto y
}
az= *_i32(a,uint32(l0)+40)
aA= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(az+aA))=b
goto d
p:k=0
goto h
r:k=0
goto h
s:if ag&2048==0{goto i
}
N= *(*int32)(unsafe.Add(a,_consts[105]))
e= *_i32(a,uint32(F)+16)
w= *_i32(a,uint32(N)+16)
al= *_i32(a,uint32(N)+12)
Y= *_i64(a,uint32(e)+8)
O= *_i32(a,uint32(w+(al|base.I32_wrap_i64(Y))<<2))
if O== -1{goto z
}
x=O+w
P= *_i32(a,uint32(x)+24)
if P==e{z=x
goto k
}
l=x
n=P
A:aD= *_i64(a,uint32(l)+16)
if aD!=Y{goto e
}
if n==0{goto e
}
Q= *_i32(a,uint32(n)+16)
am= *_i32(a,uint32(e)+16)
if Q!=am{goto e
}
an=Fn37983(m,n+20,e+20,Q)
a=m.M
if an==0{z=l
goto k
}
e:R= *_i32(a,uint32(l)+12)
if R== -1{goto B
}
y=R+w
S= *_i32(a,uint32(y)+24)
if S!=e{l=y
n=S
goto A
}
z=y
k:o=z
l:if o==0{goto i
}
T=o
goto t
z:o=0
goto l
B:o=0
goto l
v:W=V&128
goto w
x:au= *_i32(a,uint32(p))
*_i32(a,uint32(p))=au+1
goto j
y:if A&16!=0{goto d
}
*_i32(a,uint32(b)+12)=A|16
aw= *_i32(a,uint32(b)+16)
Fn12071(m,b,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ay& -17
goto d
}
func Fn12983(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,g,x,y,z,A,b,B,C,h,D,l,E,n,F,G int32
var H,I,f,i,J,K,o,L,c,p,q,N,O,d,P,Q int32
var r,R,j,S,s,T,t,U,V,e,W,X,u,Y,Z,v int32
var aa,k int32
var ab,ac,ad int64
w=m.G0
g=w-16
m.G0=g
*_i32(a,uint32(l0))=l1
x= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(x))
z= *_i32(a,uint32(l0)+40)
A= *_i32(a,uint32(l1)+12)
b=Fn12109(m,l0+4,y,g+12,z+A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b==0{goto f
}
I= *_i32(a,uint32(l1)+4)
f=l0+I
i=int32(*_u8(a,uint32(f)+8))
J= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(J)+24)
if K<0{goto g
}
e= *_i32(a,uint32(f))
if i&255==10{goto h
}
ad= *_i64(a,uint32(f)+4)
*_i64(a,uint32(b)+4)=ad
*_i32(a,uint32(b))=e
b:k=l1+28
c:m.G0=g+16
return k
a:return 0
f:C= *_i32(a,uint32(l1)+4)
h=l0+C
D=int32(*_u8(a,uint32(h)+9))
if D==0{goto d
}
l= *_i32(a,uint32(h))
E= *_i32(a,uint32(l))
n=E-1
*_i32(a,uint32(l))=n
if n!=0{goto d
}
F= *_i32(a,uint32(h))
Fn13802(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d:H= *_i32(a,uint32(l0))
k=H
goto c
g:if i&255==12{goto i
}
c=f
p=i
j:if p&255==10{goto k
}
d=Fn11437(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i64(a,uint32(d))=111669149698
ab= *_i64(a,uint32(c))
Q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=Q
*_i64(a,uint32(d)+8)=ab
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
r=d
l: *_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=r
R= *_i32(a,uint32(l1)+4)
j=l0+R
S=int32(*_u8(a,uint32(j)+9))
if S==0{goto e
}
s= *_i32(a,uint32(j))
T= *_i32(a,uint32(s))
t=T-1
*_i32(a,uint32(s))=t
if t!=0{goto e
}
U= *_i32(a,uint32(j))
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e:k=l1+28
goto c
i:o= *_i32(a,uint32(f))
L=int32(*_u8(a,uint32(o)+8))
c=o
p=L
goto j
k:q= *_i32(a,uint32(c))
N= *_i32(a,uint32(q))
*_i32(a,uint32(q))=N+1
O= *_i32(a,uint32(c))
r=O
goto l
h:ac= *_i64(a,uint32(e)+8)
W= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+8)=W
*_i64(a,uint32(b))=ac
X= *_i32(a,uint32(e))
u=X-1
*_i32(a,uint32(e))=u
if u==0{goto m
}
Z=int32(*_u8(a,uint32(b)+9))
if Z==0{goto b
}
v= *_i32(a,uint32(b))
aa= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aa+1
goto b
m:Fn11458(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
goto b
}
func Fn13028(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,q,e,r,s,i,h,t,u,v,w,f,x,j,y int32
var z,A,B,d,C,k,D,E,F,G,H,I,b,l,J,n int32
var o,K,L,N,p,O,P,Q,R int32
var S,T int64
_,_,_=I,K,P
c= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l1)+16)
if g!= -1{goto f
}
z= *_i32(a,uint32(l1)+12)
Fn11814(m,l0+z,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d:B=int32(*_u8(a,uint32(c)+26))
if B&32==0{goto c
}
d= *_i32(a,uint32(c)+16)
C= *_i32(a,uint32(d))
k=C-1
*_i32(a,uint32(d))=k
if k==0{goto g
}
E= *_i32(a,uint32(d)+4)
if E&-1008!=0{goto c
}
Fn13207(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G= *_i32(a,uint32(c)+32)
*_i32(a,uint32(l0)+4)=G
H=int32(*_u8(a,uint32(c)+26))
if H&4!=0{goto h
}
*(*int32)(unsafe.Add(a,_consts[107]))=c
b:return l1+28
f:q= *_i32(a,uint32(l0)+40)
e= *_i32(a,uint32(q+g))
if e!=0{goto i
}
S=int64(*_u32(a,uint32(c)+12))
h=Fn13305(m,28090512,base.I64_rotl(S,int64(58)))
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(h)+8))
if u==1{goto j
}
k:w= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(h))
x= *_i32(a,uint32(f))
*_i32(a,uint32(f))=x+1
j=l0+w
*_i32(a,uint32(j)+8)=776
*_i32(a,uint32(j))=f
y= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(y+g))=f
goto d
i:r= *_i32(a,uint32(l1)+12)
s= *_i32(a,uint32(e))
*_i32(a,uint32(e))=s+1
i=l0+r
*_i32(a,uint32(i)+8)=776
*_i32(a,uint32(i))=e
goto d
a:return 0
j:Fn11814(m,h,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto k
g:Fn13596(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
h:I=28089384
b= *(*int32)(unsafe.Add(a,_consts[106]))
l= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[106]))=l
T= *_i64(a,uint32(l))
*(*int64)(unsafe.Add(a,_consts[107]))=T
J= *_i32(a,uint32(b)+4)
n=J-b
if n==16384{goto l
}
p= *(*int32)(unsafe.Add(a,_consts[110]))
if 31<uint32(p){goto e
}
O= *(*int32)(unsafe.Add(a,_consts[111]))
if n!=O{goto e
}
P=28090640
Q= *(*int32)(unsafe.Add(a,_consts[112]))
*_i32(a,uint32(b)+8)=Q
*(*int32)(unsafe.Add(a,_consts[110]))=p+1
*(*int32)(unsafe.Add(a,_consts[112]))=b
goto b
l:o= *(*int32)(unsafe.Add(a,_consts[108]))
if uint32(o)<=31{goto m
}
Fn11415(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
m:K=28090648
L= *(*int32)(unsafe.Add(a,_consts[109]))
*_i32(a,uint32(b)+8)=L
*(*int32)(unsafe.Add(a,_consts[108]))=o+1
*(*int32)(unsafe.Add(a,_consts[109]))=b
goto b
e:Fn11415(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
goto b
}
func Fn13278(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,g,h,b,H,I,n,ah,J,ai,K,aj,ak,al,am,L int32
var N,O,d,o,P,Q,an,p,q,R,ao,ap,aq,r,ar,s int32
var t,as,S,u,at,au,T,av,aw,ax,U,V,W,e,v,X int32
var Y,ay,w,x,Z,az,aA,aB,y,aC,z,A,aD,aa,B,aE int32
var aF,k,aG,aH,aI,aJ,ab,aK,aL,aM,aN,ac,aO,c,l,ad int32
var aP,i,f,aQ,aR,C,D,aS,ae,aT,E,F,aU,af,j,ag int32
var aV int32
var aW int64
G= *(*int32)(unsafe.Add(a,_consts[113]))
g=G+l0*12
h= *_i32(a,uint32(g))
b= *_i32(a,uint32(l1))
if h!=b{goto i
}
ag=g
j:aV= *_i32(a,uint32(ag)+4)
return aV
i:H= *_i32(a,uint32(g)+8)
if l0!=H{goto k
}
k=h
l:if 4294967293<uint32(k-1){goto b
}
aG=int32(*_u8(a,uint32(b)+10))
if aG==255{goto b
}
aH=int32(*_u8(a,uint32(k)+10))
aI=aH-1
*_u8(a,uint32(k)+10)=uint8(aI)
b:aJ= *_i32(a,uint32(b))
if uint32(aJ)<2{goto m
}
ab=Fn13279(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto n
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ab
aL=int32(*_u8(a,uint32(b)+4))
if aL&64==0{goto o
}
ac=ab
p:aO= *(*int32)(unsafe.Add(a,_consts[113]))
c=ac
l=aO+l0*12
q:ad=int32(*_u8(a,uint32(c)+10))
if ad!=255{goto r
}
s: *_i32(a,uint32(l))=c
i= *_i32(a,uint32(c)+20)
f= *_i32(a,uint32(c)+32)
aQ=int32(*_u8(a,uint32(c)+8))
if aQ&4!=0{goto t
}
if uint32(i)<=uint32(f){j=f
goto a
}
aT= *_i32(a,uint32(c)+16)
E=f
F=aT+f<<5+8
u:aU=int32(*_u8(a,uint32(F)))
if aU!=0{j=E
goto a
}
af=E+1
if i!=af{E=af
F=F+32
goto u
}
c:j=i
a: *_i32(a,uint32(l)+4)=j
ag=l
goto j
k:I=H
v:n=G+I*12
ah= *_i32(a,uint32(n))
if b==ah{goto w
}
T= *_i32(a,uint32(n)+8)
if T!=l0{I=T
goto v
}
av=m.G0
aw=m.G4
if av-aw<65536{goto x
}
ax=m.G0
m.G0=ax-32
U= *(*int32)(unsafe.Add(a,_consts[113]))
V=U+l0*12
W= *_i32(a,uint32(V)+8)
if l0!=W{goto y
}
z: *_i32(a,uint32(V)+8)=l0
aE=m.G0
m.G0=aE+32
aF= *_i32(a,uint32(g))
k=aF
goto l
w:if 4294967293<uint32(h-1){goto d
}
J=int32(*_u8(a,uint32(h)+10))
if J==255{goto d
}
ai=J-1
*_u8(a,uint32(h)+10)=uint8(ai)
d:K=int32(*_u8(a,uint32(b)+10))
if K!=255{goto A
}
B:aW= *_i64(a,uint32(n))
*_i64(a,uint32(g))=aW
ak=m.G0
al=m.G4
if ak-al<65536{goto C
}
am=m.G0
m.G0=am-32
L= *(*int32)(unsafe.Add(a,_consts[113]))
N=L+l0*12
O= *_i32(a,uint32(N)+8)
if l0!=O{goto D
}
E: *_i32(a,uint32(N)+8)=l0
at=m.G0
m.G0=at+32
au= *_i32(a,uint32(g)+4)
return au
A:aj=K+1
*_u8(a,uint32(b)+10)=uint8(aj)
goto B
C:base.Wasm_trap_unreachable()
for{}
D:d=O
F:o=d*12
P=L+o
Q= *_i32(a,uint32(P)+8)
*_i32(a,uint32(P)+8)=d
an= *(*int32)(unsafe.Add(a,_consts[113]))
p=an+o
q= *_i32(a,uint32(p))
if 4294967293<uint32(q-1){goto e
}
R=int32(*_u8(a,uint32(q)+10))
if R==255{goto e
}
ao=R-1
*_u8(a,uint32(q)+10)=uint8(ao)
e: *_i32(a,uint32(p))=0
ap= *_i32(a,uint32(p)+8)
if d!=ap{goto G
}
H:aq= *(*int32)(unsafe.Add(a,_consts[114]))
if aq-1==d{goto I
}
J:if Q!=l0{d=Q
goto F
}
goto E
G:Fn13277(m,d)
a=m.M
goto H
I:r=0
if d==r{u=r
goto f
}
ar= *(*int32)(unsafe.Add(a,_consts[113]))
s=d
t=ar+o-12
K:as= *_i32(a,uint32(t))
if as!=0{goto L
}
S=s-1
if S!=0{s=S
t=t-12
goto K
}
u=r
f: *(*int32)(unsafe.Add(a,_consts[114]))=u
goto J
L:u=s
goto f
x:base.Wasm_trap_unreachable()
for{}
y:e=W
M:v=e*12
X=U+v
Y= *_i32(a,uint32(X)+8)
*_i32(a,uint32(X)+8)=e
ay= *(*int32)(unsafe.Add(a,_consts[113]))
w=ay+v
x= *_i32(a,uint32(w))
if 4294967293<uint32(x-1){goto g
}
Z=int32(*_u8(a,uint32(x)+10))
if Z==255{goto g
}
az=Z-1
*_u8(a,uint32(x)+10)=uint8(az)
g: *_i32(a,uint32(w))=0
aA= *_i32(a,uint32(w)+8)
if e!=aA{goto N
}
O:aB= *(*int32)(unsafe.Add(a,_consts[114]))
if aB-1==e{goto P
}
Q:if Y!=l0{e=Y
goto M
}
goto z
N:Fn13277(m,e)
a=m.M
goto O
P:y=0
if e==y{B=y
goto h
}
aC= *(*int32)(unsafe.Add(a,_consts[113]))
z=e
A=aC+v-12
R:aD= *_i32(a,uint32(A))
if aD!=0{goto S
}
aa=z-1
if aa!=0{z=aa
A=A-12
goto R
}
B=y
h: *(*int32)(unsafe.Add(a,_consts[114]))=B
goto Q
S:B=z
goto h
m:c=b
l=g
goto q
n:return 0
o:aM= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aM-1
aN= *_i32(a,uint32(l1))
ac=aN
goto p
r:aP=ad+1
*_u8(a,uint32(c)+10)=uint8(aP)
goto s
t:if uint32(i)<=uint32(f){j=f
goto a
}
aR= *_i32(a,uint32(c)+16)
C=f
D=aR+f<<4+8
T:aS=int32(*_u8(a,uint32(D)))
if aS!=0{j=C
goto a
}
ae=C+1
if i!=ae{C=ae
D=D+16
goto T
}
goto c
goto c
}
func Fn13286(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,K,L,N,q,O,P,g,Q,r,h,s,d,e,i,R int32
var j,k,l,t,u,v,n,w,o,x,p,y,b,z,S,T int32
var U,V,W,X,Y,Z,aa,ab,ac,ad,ae,A,B,af,C,D int32
var c,ag,E,ah,ai,aj,ak,F,G,f,al int32
var am,an,H,ao,I int64
_,_,_=O,W,aa
J=m.G0
K=m.G4
if J-K<65536{goto g
}
L=m.G0
m.G0=L-32
am= *_i64(a,uint32(l1)+8)
if am==0{goto h
}
i:q= *_i32(a,uint32(l0)+8)
if q&12!=0{goto j
}
g= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(l0)+12)
H= *_i64(a,uint32(l1)+8)
r= *_i32(a,uint32(g+(Q|base.I32_wrap_i64(H))<<2))
if r== -1{goto a
}
h=r+g
s= *_i32(a,uint32(h)+24)
if s==l1{b=h
goto e
}
d=h
e=s
k:ao= *_i64(a,uint32(d)+16)
if ao!=H{goto b
}
if e==0{goto b
}
i= *_i32(a,uint32(e)+16)
R= *_i32(a,uint32(l1)+16)
if i!=R{goto b
}
j=0
if i==j{o=j
goto f
}
k=e+20
l=l1+20
t=i
l:u=int32(*_u8(a,uint32(k)))
v=int32(*_u8(a,uint32(l)))
if u==v{goto m
}
o=u-v
f:if o==0{b=d
goto e
}
b:x= *_i32(a,uint32(d)+12)
if x== -1{goto a
}
p=x+g
y= *_i32(a,uint32(p)+24)
if y!=l1{d=p
e=y
goto k
}
b=p
e:z= *_i32(a,uint32(l0)+48)
if z!=0{goto n
}
o:T= *_i32(a,uint32(l2)+4)
U= *_i32(a,uint32(l2)+8)
V= *_i32(a,uint32(l2))
*_i32(a,uint32(b))=V
F=T
G=U
f=b
p: *_i32(a,uint32(f)+8)=G
*_i32(a,uint32(f)+4)=F
al=m.G0
m.G0=al+32
return f
g:base.Wasm_trap_unreachable()
for{}
h:N= *_i32(a,uint32(l1)+16)
an=Fn13773(m,l1+20,N)
a=m.M
*_i64(a,uint32(l1)+8)=an
goto i
c:ac=int32(*_u8(a,uint32(l1)+4))
if ac&64==0{goto q
}
r:A= *_i32(a,uint32(l0)+20)
B=1
*_i32(a,uint32(l0)+20)=A+B
af= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=af+B
C= *_i32(a,uint32(l0)+16)
D=A<<5
c=C+D
ag= *_i32(a,uint32(l0)+12)
I= *_i64(a,uint32(l1)+8)
E=C+(ag|base.I32_wrap_i64(I))<<2
ah= *_i32(a,uint32(E))
*_i32(a,uint32(c)+12)=ah
*_i32(a,uint32(c)+24)=l1
*_i64(a,uint32(c)+16)=I
*_i32(a,uint32(E))=D
ai= *_i32(a,uint32(l2)+4)
aj= *_i32(a,uint32(l2)+8)
ak= *_i32(a,uint32(l2))
*_i32(a,uint32(c))=ak
F=ai
G=aj
f=c
goto p
a:Y= *_i32(a,uint32(l0)+20)
Z= *_i32(a,uint32(l0)+28)
if uint32(Y)<uint32(Z){goto c
}
aa=Fn13288(m,l0,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto d
}
goto c
s:W=Fn13267(m,l0,0)
a=m.M
X=m.ExcPending
if X!=0{goto d
}
goto a
j:if q&8==0{goto s
}
O=Fn13266(m,l0,0)
a=m.M
P=m.ExcPending
if P==0{goto c
}
d:return 0
m:n=1
w=t-n
if w!=0{k=k+n
l=l+n
t=w
goto l
}
o=j
goto f
n:m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto d
}
goto o
q:ad= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ad+1
ae= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ae& -17
goto r
}
func Fn13306(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,R,S,k,T,v int64
var U,e,w,x,l,y,f,g,n,V,o,p,q,z,A,B int32
var r,C,s,D,t,E,h,F,W,X,Y,Z,b,aa,G,H int32
var c,ab,I,J,K,ac,d,L,ad,N,ae,af,O,i,P,Q int32
var j int32
u= *_i64(a,uint32(l2)+8)
if u==0{goto g
}
k=u
h:e= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(e+(w|base.I32_wrap_i64(k))<<2))
if x== -1{goto c
}
l=x+e
y= *_i32(a,uint32(l)+24)
if y==l2{h=l
goto d
}
f=l
g=y
i:T= *_i64(a,uint32(f)+16)
if T!=k{goto a
}
if g==0{goto a
}
n= *_i32(a,uint32(g)+16)
V= *_i32(a,uint32(l2)+16)
if n!=V{goto a
}
o=0
if n==o{s=o
goto e
}
p=g+20
q=l2+20
z=n
j:A=int32(*_u8(a,uint32(p)))
B=int32(*_u8(a,uint32(q)))
if A==B{goto k
}
s=A-B
e:if s==0{h=f
goto d
}
a:D= *_i32(a,uint32(f)+12)
if D== -1{goto c
}
t=D+e
E= *_i32(a,uint32(t)+24)
if E!=l2{f=t
g=E
goto i
}
h=t
d:if l1==h{goto l
}
F=0
m:return F
g:U= *_i32(a,uint32(l2)+16)
R=Fn13773(m,l2+20,U)
a=m.M
*_i64(a,uint32(l2)+8)=R
S= *_i64(a,uint32(l2)+8)
k=S
goto h
c:W=int32(*_u8(a,uint32(l2)+4))
if W&64==0{goto n
}
b=e
o:aa= *_i32(a,uint32(l1)+16)
G=b+(w|aa)<<2
H= *_i32(a,uint32(G))
c=l1-b
if H==c{goto p
}
I=H
q:J=I+b
K= *_i32(a,uint32(J)+12)
if K!=c{I=K
goto q
}
ac= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(J)+12)=ac
r:d= *_i32(a,uint32(l1)+24)
L= *_i32(a,uint32(d)+4)
if L&64!=0{goto b
}
ad= *_i32(a,uint32(d))
N=ad-1
*_i32(a,uint32(d))=N
if N!=0{goto b
}
if L&128!=0{goto s
}
Fn11415(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto t
}
b: *_i32(a,uint32(l1)+24)=l2
v= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(l1)+16)=v
af= *_i32(a,uint32(l0)+12)
O=b+(af|base.I32_wrap_i64(v))<<2
i= *_i32(a,uint32(O))
if i== -1{goto f
}
if uint32(i)<uint32(c){goto f
}
P=i
u:Q=P+b
j= *_i32(a,uint32(Q)+12)
if base.B2i32(j!= -1)&base.B2i32(uint32(c)<uint32(j))!=0{P=j
goto u
}
*_i32(a,uint32(l1)+12)=j
*_i32(a,uint32(Q)+12)=c
return l1
k:r=1
C=z-r
if C!=0{p=p+r
q=q+r
z=C
goto j
}
s=o
goto e
l:F=h
goto m
n:X= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=X+1
Y= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=Y& -17
Z= *_i32(a,uint32(l0)+16)
b=Z
goto o
p:ab= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(G))=ab
goto r
s:Fn38023(m,d)
a=m.M
goto b
t:return 0
f: *_i32(a,uint32(l1)+12)=i
*_i32(a,uint32(O))=c
return l1
}
func Fn13551(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var S,c,T,U,f,b,y,k,l,V,z,n,A,g,h,B int32
var W,X,C,o,D,p,i,Y,e,q,Z,E,r,s,t,F int32
var G,H,u,I,v,w,aa,ab,ac,J,ad,ae,af,ag,j,ah int32
var ai,aj,ak,al,K,am,L,an,ao,N,O,ap,P,aq,ar,as int32
var at,Q,au,d int32
var R,av,aw,x,ax int64
_,_=aj,av
S=m.G0
c=S-16
m.G0=c
T= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(T)+24)
f=l0+U<<4
b=f+32
y=int32(*_u8(a,uint32(f+40)))
if y!=6{goto k
}
e= *_i32(a,uint32(b))
if l1!=e{goto l
}
m:d=f+44
b:m.G0=c+16
return d
n: *_i32(a,uint32(b))=l1
as=int32(*_u8(a,uint32(l1)+4))
if as&64!=0{goto o
}
at= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=at+1
Q=262
p: *_i32(a,uint32(b)+8)=Q
au= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=au& -32
d=f+44
goto b
d:O=Fn11434(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(O))=0
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=O
P=Fn13285(m,N,l1,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if P==0{d=0
goto b
}
ar= *_i32(a,uint32(P))
d=ar
goto b
k:if y!=7{goto n
}
k= *_i32(a,uint32(b))
R= *_i64(a,uint32(l1)+8)
if R==0{goto q
}
x=R
r:l= *_i32(a,uint32(k)+16)
V= *_i32(a,uint32(k)+12)
z= *_i32(a,uint32(l+(V|base.I32_wrap_i64(x))<<2))
if z== -1{goto s
}
n=z+l
A= *_i32(a,uint32(n)+24)
if A==l1{p=n
goto e
}
g=n
h=A
t:ax= *_i64(a,uint32(g)+16)
if ax!=x{goto c
}
if h==0{goto c
}
B= *_i32(a,uint32(h)+16)
W= *_i32(a,uint32(l1)+16)
if B!=W{goto c
}
X=Fn37983(m,h+20,l1+20,B)
a=m.M
if X==0{p=g
goto e
}
c:C= *_i32(a,uint32(g)+12)
if C== -1{goto u
}
o=C+l
D= *_i32(a,uint32(o)+24)
if D!=l1{g=o
h=D
goto t
}
p=o
e:i=p
f:if i==0{N=k
goto d
}
Y= *_i32(a,uint32(i))
d=Y& -2
goto b
q:av=Fn13772(m,l1)
a=m.M
aw= *_i64(a,uint32(l1)+8)
x=aw
goto r
s:i=0
goto f
u:i=0
goto f
g:w=f+44
aa= *_i32(a,uint32(b)+12)
if aa==0{goto v
}
j=Fn11440(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn13253(m,j,8,9896,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=w|1
aj=Fn13285(m,j,e,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=int32(*_u8(a,uint32(b)+9))
if al==0{goto h
}
K= *_i32(a,uint32(b))
am= *_i32(a,uint32(K))
L=am-1
*_i32(a,uint32(K))=L
if L!=0{goto h
}
an= *_i32(a,uint32(b))
Fn11415(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h: *_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=j
N=j
goto d
l:q= *_i32(a,uint32(e)+16)
Z= *_i32(a,uint32(l1)+16)
if q!=Z{goto g
}
E=20
r=0
if q==r{v=r
goto i
}
s=e+E
t=l1+E
F=q
w:G=int32(*_u8(a,uint32(s)))
H=int32(*_u8(a,uint32(t)))
if G==H{goto x
}
v=G-H
i:if v!=0{goto g
}
goto m
x:u=1
I=F-u
if I!=0{s=s+u
t=t+u
F=I
goto w
}
v=r
goto i
v:ab=int32(*_u8(a,uint32(b)+9))
if ab==0{goto j
}
ac= *_i32(a,uint32(e))
J=ac-1
*_i32(a,uint32(e))=J
if J!=0{goto j
}
ad= *_i32(a,uint32(b))
Fn11415(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
j: *_i32(a,uint32(b))=l1
af=int32(*_u8(a,uint32(l1)+4))
if af&64!=0{goto y
}
ag= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ag+1
*_i32(a,uint32(b)+8)=262
d=w
goto b
a:return 0
y: *_i32(a,uint32(b)+8)=6
d=w
goto b
o:Q=6
goto p
}
func Fn13582(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aa,b,D,o,ab,E,p,F,f,g,G,ac,ad,H,q,I int32
var r,h,c,s,J,K,t,u,v,ae,L,w,af,i,e,ag int32
var ah,x,N,O,j,P,k,y,Q,R,ai,z,aj,S,ak,al int32
var am,an,l,T,ao,ap,U,aq,V,A,W,ar,as,X,at,B int32
var au,av,n,aw,ax,ay,az,Y,aA,aB,aC,aD,aE,d int32
var Z,aF,aG,C,aH int64
_=aF
aa=m.G0
b=aa-48
m.G0=b
D=l0+104
Z= *_i64(a,uint32(l1)+8)
if Z==0{goto l
}
C=Z
m:o= *_i32(a,uint32(D)+16)
ab= *_i32(a,uint32(D)+12)
E= *_i32(a,uint32(o+(ab|base.I32_wrap_i64(C))<<2))
if E== -1{goto n
}
p=E+o
F= *_i32(a,uint32(p)+24)
if F==l1{r=p
goto f
}
f=p
g=F
o:aH= *_i64(a,uint32(f)+16)
if aH!=C{goto c
}
if g==0{goto c
}
G= *_i32(a,uint32(g)+16)
ac= *_i32(a,uint32(l1)+16)
if G!=ac{goto c
}
ad=Fn37983(m,g+20,l1+20,G)
a=m.M
if ad==0{r=f
goto f
}
c:H= *_i32(a,uint32(f)+12)
if H== -1{goto p
}
q=H+o
I= *_i32(a,uint32(q)+24)
if I!=l1{f=q
g=I
goto o
}
r=q
f:h=r
g:if h==0{goto q
}
c= *_i32(a,uint32(h))
*_i32(a,uint32(l3))=c
s= *_i32(a,uint32(c)+4)
if s&1!=0{z=s
goto d
}
J= *(*int32)(unsafe.Add(a,_consts[115]))
if J==0{goto r
}
i=s
e=J
s:ag= *_i32(a,uint32(c)+20)
if ag==e{z=i
goto d
}
if i&4==0{goto t
}
u:R=0
if l2==3{d=R
goto a
}
Fn13548(m,c,l0,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
d=R
a:m.G0=b+48
return d
v:al=int32(*_u8(a,uint32(l0)+17))
if al&16!=0{goto h
}
am=Fn11543(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if am==0{goto h
}
d=0
goto a
i:if l2==3{goto w
}
aj= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=aj
S=0
Fn13876(m,S,9200247,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
d=S
goto a
l:aF=Fn13772(m,l1)
a=m.M
aG= *_i64(a,uint32(l1)+8)
C=aG
goto m
n:h=0
goto g
p:h=0
goto g
q: *_i32(a,uint32(l3))=0
goto i
d:if z&16!=0{goto v
}
goto i
r:K= *(*int32)(unsafe.Add(a,_consts[75]))
if K!=0{goto x
}
y:w=0
j:af= *_i32(a,uint32(c)+4)
i=af
e=w
goto s
x:t=K
z:u= *_i32(a,uint32(t)+12)
if u!=0{goto A
}
B:L= *_i32(a,uint32(t)+32)
if L!=0{t=L
goto z
}
goto y
A:v= *_i32(a,uint32(u)+12)
ae=int32(*_u8(a,uint32(u)))
if ae!=1{w=v
goto j
}
if v!=0{w=v
goto j
}
goto B
t:ah= *_i32(a,uint32(c)+32)
x= *_i32(a,uint32(ah)+20)
if e==0{goto C
}
N=1
if x==e{y=N
goto k
}
O=x
D:j= *_i32(a,uint32(O)+8)
if j!=0{goto E
}
F:if j!=0{y=N
goto k
}
P=e
G:k= *_i32(a,uint32(P)+8)
if x!=k{goto H
}
I:y=base.B2i32(k!=0)
k:Q=y
J:if Q!=0{z=i
goto d
}
goto u
C:Q=0
goto J
E:if e!=j{O=j
goto D
}
goto F
H:if k!=0{P=k
goto G
}
goto I
b:return 0
w:d=0
goto a
h:l= *_i32(a,uint32(l0)+40)
T=l&1
if T!=0{goto K
}
U=l
L:if U!=0{goto M
}
Fn13581(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
V= *_i32(a,uint32(l0)+40)
A=V
W=V&1
N:if W!=0{goto O
}
X=A
P:at= *_i32(a,uint32(c))
B=X+at<<4
au=int32(*_u8(a,uint32(B)+8))
if au==12{goto Q
}
n=B
R:if l2&-3!=0{goto e
}
aw=int32(*_u8(a,uint32(n)+8))
if aw!=0{goto e
}
ax= *_i32(a,uint32(c)+28)
if ax&33554431==0{goto e
}
ay= *_i32(a,uint32(c)+20)
az= *_i32(a,uint32(ay)+4)
*_i32(a,uint32(b)+36)=l1
*_i32(a,uint32(b)+32)=az
Y=0
Fn13876(m,Y,8726635,b+32)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
d=Y
goto a
K:ao= *(*int32)(unsafe.Add(a,_consts[116]))
ap= *_i32(a,uint32(ao+l))
U=ap
goto L
M:A=l
W=T
goto N
O:ar= *(*int32)(unsafe.Add(a,_consts[116]))
as= *_i32(a,uint32(ar+A))
X=as
goto P
Q:av= *_i32(a,uint32(B))
n=av
goto R
e:aB=int32(*_u8(a,uint32(l0)+16))
if aB&2==0{d=n
goto a
}
aC= *_i32(a,uint32(c)+20)
aD= *_i32(a,uint32(aC)+4)
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=aD
Fn13870(m,8192,8502165,b+16)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
d=n
goto a
}
func Fn13719(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,G,b,u,c,l,d,v,w,x,f,n,j,H,g,y int32
var I,J,z,K,A,o,p,q,r,B,L,s,C,t,e,i int32
var N,O,D,E,P,Q,F,h int32
k=0
G=m.G0
b=G-1024
m.G0=b
u=l2-1
if uint32(l3-l0)<=uint32(u){goto b
}
c=l2+1
l= -1024
c:d=b+l
*_i32(a,uint32(d+1052))=c
*_i32(a,uint32(d+1048))=c
*_i32(a,uint32(d+1044))=c
*_i32(a,uint32(d+1040))=c
*_i32(a,uint32(d+1036))=c
*_i32(a,uint32(d+1032))=c
*_i32(a,uint32(d+1028))=c
*_i32(a,uint32(d+1024))=c
v=l+32
if v!=0{l=v
goto c
}
w=3
x=l2&w
if uint32(w)<=uint32(u){goto d
}
p=k
e:q=l2-p
r=l1+p
B=x
f:L=int32(*_u8(a,uint32(r)))
*_i32(a,uint32(b+L<<2))=q
s=1
C=B-s
if C!=0{q=q-s
r=r+s
B=C
goto f
}
g:t=l3-l2
if uint32(t)<uint32(l0){goto h
}
e=l0
i:i=0
j:N=int32(*_u8(a,uint32(l1+i)))
O=int32(*_u8(a,uint32(e+i)))
if N!=O{goto k
}
D=i+1
if l2!=D{i=D
goto j
}
h=e
a:m.G0=b+1024
return h
b:h=k
goto a
d:f=l2
n=k
l:j=l1+n
H=int32(*_u8(a,uint32(j)))
g=2
*_i32(a,uint32(b+H<<(uint(g)%32)))=f
y=1
I=int32(*_u8(a,uint32(j+y)))
*_i32(a,uint32(b+I<<(uint(g)%32)))=f-y
J=int32(*_u8(a,uint32(j+g)))
*_i32(a,uint32(b+J<<(uint(g)%32)))=f-g
z=3
K=int32(*_u8(a,uint32(j+z)))
*_i32(a,uint32(b+K<<(uint(g)%32)))=f-z
A=4
o=n+A
if l2&-4!=o{f=f-A
n=o
goto l
}
if x==0{goto g
}
p=o
goto e
h:h=0
goto a
m:h=E
goto a
k:if l2==i{goto n
}
E=0
if e==t{h=E
goto a
}
P=int32(*_u8(a,uint32(e+l2)))
Q= *_i32(a,uint32(b+P<<2))
F=e+Q
if uint32(F)<=uint32(t){e=F
goto i
}
goto m
n:h=e
goto a
}
func Fn13945(m*base.Module,l0 int32){a:=m.M
var L,c,j,N,b,O,k,P,t,l,u,f,g,v,Q,R int32
var w,n,x,o,h,S,y,T,z,p,A,U,B,e,V,C int32
var q,D,W,d,X,E,Y,Z,F,aa,ab,r,ac,ad,ae,af int32
var ag,ah,ai,G,i,aj,ak,H int32
var I,al,am,s,an,ao,ap,J,K int64
_,_,_=aa,af,al
L=m.G0
c=L-16
m.G0=c
j=l0+112
N= *_i32(a,uint32(l0)+48)
b=Fn13712(m,N,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
I= *_i64(a,uint32(b)+8)
if I==0{goto h
}
s=I
i:k= *_i32(a,uint32(j)+16)
P= *_i32(a,uint32(j)+12)
t= *_i32(a,uint32(k+(P|base.I32_wrap_i64(s))<<2))
if t== -1{goto j
}
l=t+k
u= *_i32(a,uint32(l)+24)
if u==b{o=l
goto d
}
f=l
g=u
k:an= *_i64(a,uint32(f)+16)
if an!=s{goto b
}
if g==0{goto b
}
v= *_i32(a,uint32(g)+16)
Q= *_i32(a,uint32(b)+16)
if v!=Q{goto b
}
R=Fn37983(m,g+20,b+20,v)
a=m.M
if R==0{o=f
goto d
}
b:w= *_i32(a,uint32(f)+12)
if w== -1{goto l
}
n=w+k
x= *_i32(a,uint32(n)+24)
if x!=b{f=n
g=x
goto k
}
o=n
d:h=o
e:S= *_i32(a,uint32(b)+16)
if S==10{goto m
}
J=1
n:if h!=0{goto o
}
K=0
p:if K==0{goto q
}
p= *_i32(a,uint32(h))
A= *_i32(a,uint32(p)+16)
U= *_i32(a,uint32(l0)+52)
B= *_i32(a,uint32(U)+16)
e=Fn11466(m,1,A,(B+30)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(e)+16)=A+B+2
*_i64(a,uint32(e))=644245094401
*_i64(a,uint32(e)+8)=0
C=e+20
q= *_i32(a,uint32(p)+16)
if q!=0{goto r
}
s:D=C+q
W=8236
*_u16(a,uint32(D))=uint16(W)
d= *_i32(a,uint32(l0)+52)
X= *_i32(a,uint32(d)+16)
E=X+1
if E!=0{goto t
}
u: *_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=e
Y=int32(*_u8(a,uint32(d)+4))
if Y&64!=0{goto c
}
Z= *_i32(a,uint32(d))
F=Z-1
*_i32(a,uint32(d))=F
if F!=0{goto c
}
Fn38023(m,d)
a=m.M
c:aa=Fn13286(m,j,b,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
r= *_i32(a,uint32(c))
ac=int32(*_u8(a,uint32(r)+4))
if ac&64==0{goto v
}
w:ae= *_i32(a,uint32(l0)+48)
af=Fn13286(m,l0+168,ae,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*_u8(a,uint32(b)+4))
if ah&64!=0{goto f
}
ai= *_i32(a,uint32(b))
G=ai-1
*_i32(a,uint32(b))=G
if G!=0{goto f
}
Fn38023(m,b)
a=m.M
f:i= *_i32(a,uint32(l0)+48)
aj=int32(*_u8(a,uint32(i)+4))
if aj&64!=0{goto g
}
ak= *_i32(a,uint32(i))
H=ak-1
*_i32(a,uint32(i))=H
if H!=0{goto g
}
Fn38023(m,i)
a=m.M
g: *_i64(a,uint32(l0)+48)=0
m.G0=c+16
return
a:return
h:al=Fn13772(m,b)
a=m.M
am= *_i64(a,uint32(b)+8)
s=am
goto i
j:h=0
goto e
l:h=0
goto e
m:ao= *_i64(a,uint32(b)+20)
ap=int64(*_u16(a,uint32(b+28)))
J=ao^7741528756228220275|(ap^25961)
goto n
o:K=J
goto p
q:y= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(c))=y
T= *_i32(a,uint32(y)+4)
if T&64!=0{goto x
}
z=262
y: *_i32(a,uint32(c)+8)=z
goto c
x:z=6
goto y
r:base.MemoryCopy(m,C,p+20,q)
goto s
t:base.MemoryCopy(m,D+2,d+20,E)
goto u
v:ad= *_i32(a,uint32(r))
*_i32(a,uint32(r))=ad+1
goto w
}
func Fn13993(m*base.Module,l0 int32){a:=m.M
var L,N,O,b,P,Q,c,R,S,T,U,v,w,d,V,W int32
var X,Y,Z,x,y,h,i,z,o,aa,p,A,q,r,ab,B int32
var ac,C,e,D,f,j,s,g,E,t,ad,ae,F,k,G,H int32
var I,J,l,n,af,ag,ah,ai,aj,ak,al,am,u,K,an,ao int32
var ap,aq,ar,as int32
L=m.G0
N=m.G4
if L-N<65536{goto f
}
O=m.G0
b=O-16
m.G0=b
P= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[P].(func(*base.Module,int32))(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[118]))
R=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if R==1{goto g
}
if c!=0{goto h
}
u=9844351
i: *_i32(a,uint32(b)+8)=u
K=Fn37997(m,u)
a=m.M
*_i32(a,uint32(b)+12)=K
an= *(*int32)(unsafe.Add(a,_consts[120]))
ao=m.T0[an].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,5,9285385,b+8,K,b+12)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto c
}
aq= *_i32(a,uint32(b)+8)
ar= *_i32(a,uint32(b)+12)
Fn11036(m,9285385,aq,ar,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c:m.G0=b+16
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:S=Fn13957(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto j
}
h=9241924
i=0
Fn37763(m)
a=m.M
z=Fn37989(m,h,61)
a=m.M
if h==z{goto k
}
o=z-h
aa=int32(*_u8(a,uint32(o)+uint32(_consts[121])))
if aa!=0{e=i
goto b
}
p= *(*int32)(unsafe.Add(a,_consts[12]))
if p==0{e=i
goto b
}
A= *_i32(a,uint32(p))
if A==0{e=i
goto b
}
q=A
r=p+4
l:ab=Fn38000(m,h,q,o)
a=m.M
if ab==0{goto m
}
n:C= *_i32(a,uint32(r))
if C!=0{q=C
r=r+4
goto l
}
e=i
b:D=e
o:f=D
p:if f!=0{goto q
}
if c!=0{goto r
}
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=9844351
J=0
s:l=J
n=1
d:af= *(*int32)(unsafe.Add(a,_consts[120]))
ag=m.T0[af].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,5,9285385,b+8,l,b+12)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto t
}
u:if n!=0{goto c
}
al= *_i32(a,uint32(b)+8)
Fn11415(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
j:U= *(*int32)(unsafe.Add(a,_consts[122]))
v=9
w= *_i32(a,uint32(U)+uint32(_consts[123]))
if w!=0{goto v
}
w:y=0
x:f=y
goto p
v:d=w
y:V= *_i32(a,uint32(d))
if V!=1733{goto e
}
W= *_i32(a,uint32(d)+4)
if W!=v{goto e
}
X= *_i32(a,uint32(d)+8)
Y=Fn37983(m,X,9241924,v)
a=m.M
if Y==0{Z= *_i32(a,uint32(d)+16)
y=Z
goto x
}
e:x= *_i32(a,uint32(d)+20)
if x!=0{d=x
goto y
}
goto w
k:D=0
goto o
z:e=B+1
goto b
m:B=q+o
ac=int32(*_u8(a,uint32(B)))
if ac==61{goto z
}
goto n
q:j=Fn37997(m,f)
a=m.M
if c==0{*_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b)+8)=f
l=j
n=1
goto d
}
s=Fn37997(m,c)
a=m.M
g=s+j
*_i32(a,uint32(b)+12)=g
E=g+1
t=base.B2i32(uint32(E)<32769)
if t==0{goto A
}
F=b-(g+16)&-16
m.G0=F
k=F
B: *_i32(a,uint32(b)+8)=k
G=s+1
if G!=0{goto C
}
D:H=j+1
if H==0{l=g
n=t
goto d
}
base.MemoryCopy(m,k+s,f,H)
l=g
n=t
goto d
A:ad=Fn11462(m,E)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
k=ad
goto B
C:base.MemoryCopy(m,k,c,G)
goto D
r: *_i32(a,uint32(b)+8)=c
I=Fn37997(m,c)
a=m.M
*_i32(a,uint32(b)+12)=I
J=I
goto s
t:ai= *_i32(a,uint32(b)+8)
aj= *_i32(a,uint32(b)+12)
Fn11036(m,9285385,ai,aj,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto u
h:u=c
goto i
}
func Fn14183(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var Q,b,R,S,h,T,i,d,q,j,k,U,r,e,s,t int32
var l,u,v,V,w,x,y,z,W,A,c,B,X,C,Y,Z int32
var D,aa,ab,f,ac,n,o,ad,E,F,G,ae,af,H,I,ag int32
var ah,J,g,p,K,L,ai,N,O,aj,ak,al,am,an,ao,ap int32
var aq,P,ar,as,at int64
Q=m.G0
b=Q-48
m.G0=b
aq=int64(*_i32(a,uint32(l0)))
if uint64(l1)<uint64(aq*28){goto j
}
h=0
k:T= *_i32(a,uint32(l0)+8)
if T==1{goto l
}
z=h
m:if l2==z&1{goto c
}
W= *_i32(a,uint32(l0)+8)
if W!=1{goto n
}
G=Fn31610(m,b+4,8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if G!=0{goto o
}
H=0
*_i32(a,uint32(b)+44)=H
*_i64(a,uint32(b)+36)=1
*_i32(a,uint32(b)+28)=H
*_i64(a,uint32(b)+20)=12884901889
*_i32(a,uint32(b)+32)=b+36
I=Fn31601(m,b+20,b+4)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if I!=0{goto p
}
J= *_i32(a,uint32(b)+4)
if J==0{goto q
}
at=base.I64_div_u_s(l1,int64(28))
if uint64(base.I64_extend_i32_s(J)+at-76695842)<=18446744073632855772{goto b
}
N=b+4
O=Fn31619(m,N,base.I32_wrap_i64(l1),N)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if O==0{goto d
}
if O!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:R= *_i32(a,uint32(l0)+12)
P=28
ar=base.I64_div_u_s(l1,P)
S= *_i32(a,uint32(R+base.I32_wrap_i64(ar)<<2))
as=base.I64_rem_u_s(l1,P)
h=int32(uint32(S)>>(uint(base.I32_wrap_i64(as))%32))
goto k
b:Fn14151(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:m.G0=b+48
return
l:i=0
d= *_i32(a,uint32(l0))
if d==i{goto r
}
q= *_i32(a,uint32(l0)+12)
if d<=0{e=i
goto e
}
j=q
k=i
s:U= *_i32(a,uint32(j))
if U!=0{e=k
goto e
}
r=k+1
if d!=r{j=j+4
k=r
goto s
}
e=d
e:s=e*28
t= *_i32(a,uint32(q+e<<2))
if t&1==0{goto t
}
x=s
u:y=x
v:z=h^base.B2i32(uint64(base.I64_extend_i32_s(y))<uint64(l1))
goto m
r:y=0
goto v
t:l=t
u=s
w:v=l&15
V= *_i32(a,uint32(v<<2)+uint32(_consts[124]))
w=V+u
if v==0{l=int32(uint32(l)>>4)
u=w
goto w
}
x=w
goto u
d:if l2!=0{goto x
}
Fn14157(m,l0,l0,b+4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f:Fn31597(m,b+4)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto c
y:Fn14149(m,9722699)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:if 2147483576<=uint64(l1){goto b
}
A=base.I32_wrap_i64(l1)
c=base.I32_div_u_s(A,int32(28))
B=c+1
X= *_i32(a,uint32(l0)+4)
if c<X{goto g
}
C=Fn31607(m,l0,B)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if C==0{goto g
}
if C== -2{goto y
}
goto b
g:Z= *_i32(a,uint32(l0)+12)
D=Z+c<<2
aa= *_i32(a,uint32(D))
*_i32(a,uint32(D))=int32(int64(aa)^int64(int32(1)<<(uint(A-c*28)%32)))
ab= *_i32(a,uint32(l0))
if ab<=c{goto z
}
A:f= *_i32(a,uint32(l0))
if 0<f{goto B
}
if f!=0{goto h
}
C: *_i32(a,uint32(l0)+8)=0
h:goto c
a:return
z: *_i32(a,uint32(l0))=B
goto A
B:ac= *_i32(a,uint32(l0)+12)
n=ac+f<<2-4
o=f+1
D:ad= *_i32(a,uint32(n))
if ad!=0{goto h
}
*_i32(a,uint32(l0))=o-2
E=1
F=o-E
if E<F{n=n-4
o=F
goto D
}
goto C
o:if G!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p:if I!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
q:g=b+4
p=0
*_i32(a,uint32(g))=p
*_i32(a,uint32(g)+8)=p
K= *_i32(a,uint32(g)+4)
if K<=p{goto i
}
L=K<<2
if L==0{goto i
}
ai= *_i32(a,uint32(g)+12)
base.MemoryFill(m,ai,int32(0),L)
i:goto d
x:Fn14156(m,l0,l0,b+4)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto f
goto f
}
func Fn14267(m*base.Module,l0 int32)int32{a:=m.M
var bI,b,X,l,H,Y,Z,aa,au,ab,I,av,r,aw,ax,z int32
var J,ay,az,aA,aB,aC,i,ac,bJ,aD,aE,bK,p,K,ad,ae int32
var aF,af,L,aG,s,aH,aI,A,N,aJ,aK,aL,aM,aN,e,aO int32
var n,ag,ah,aP,ai,O,aQ,t,aR,aS,B,P,aT,aU,aV,aW int32
var aX,f,c,aY,aZ,a0,a1,bL,a2,bM,bN,bO,a3,a4,u,aj int32
var C,Q,k,a5,bP,ak,al,a6,am,R,a7,v,a8,a9,D,S int32
var ba,bb,bc,bd,be,j,an,bQ,bf,E,bg,ao,ap,bh,aq,T int32
var bi,w,bj,bk,F,U,bl,bm,bn,bo,bp,g,bq,o,ar,as int32
var br,at,V,bs,x,bt,bu,G,W,bv,bw,bx,by,bz,h,d int32
var bA,bB,bC,bD,bR,bE,bS,bT,bU,bF,bG,y,bH,q int32
bI=m.G0
b=bI-16
m.G0=b
X= *(*int32)(unsafe.Add(a,_consts[125]))
if X<=l0{C=l0
Q=X
goto r
}
l=l0
H=X
z:Y= *(*int32)(unsafe.Add(a,_consts[126]))
Z=Y+l
aa=H-l
au=b+12
if aa==0{goto A
}
ab=int32(*_u8(a,uint32(Z)))
I=base.I32_extend8_s(ab)
if 0<=I{goto B
}
av=I+62
if uint32(av&255)<30{r=2
goto s
}
if I&-16== -32{r=3
goto s
}
if uint32((I+11)&255)<251{goto C
}
r=4
s:if aa==1{goto D
}
aw=int32(*_u8(a,uint32(Z)+1))
if aw&192!=128{goto E
}
ax=int32(base.Ui32(int32(127))>>(uint(r)%32))&ab
z=aw&63|ax<<6
switch r-3{case 0:goto F
case 1:goto G
default:}
j:if 30<=uint32(av&255){goto H
}
aC=z
I: *_i32(a,uint32(au))=aC
i=r
a:if i<=0{p=H
K=Y
goto t
}
ac= *_i32(a,uint32(b)+12)
if ac== -1{p=H
K=Y
goto t
}
if 10<=uint32(ac-48){goto J
}
aD=1
K:aE= *(*int32)(unsafe.Add(a,_consts[125]))
if aD!=0{C=l
Q=aE
goto r
}
bK= *(*int32)(unsafe.Add(a,_consts[126]))
p=aE
K=bK
t:if p<=l{q=p
goto g
}
ad=l+K
ae=p-l
aF=b+12
if ae==0{goto L
}
af=int32(*_u8(a,uint32(ad)))
L=base.I32_extend8_s(af)
if 0<=L{goto M
}
aG=L+62
if uint32(aG&255)<30{s=2
goto u
}
if L&-16== -32{s=3
goto u
}
if uint32((L+11)&255)<251{goto N
}
s=4
u:if ae==1{goto O
}
aH=int32(*_u8(a,uint32(ad)+1))
if aH&192!=128{goto P
}
aI=int32(base.Ui32(int32(127))>>(uint(s)%32))&af
A=aH&63|aI<<6
switch s-3{case 0:goto Q
case 1:goto R
default:}
k:if 30<=uint32(aG&255){goto S
}
aN=A
T: *_i32(a,uint32(aF))=aN
e=s
b:if e<=0{goto U
}
aO=e
V:n=aO+l
W:if p<=n{goto l
}
ag=n+K
ah=p-n
aP=b+12
if ah==0{goto X
}
ai=int32(*_u8(a,uint32(ag)))
O=base.I32_extend8_s(ai)
if 0<=O{goto Y
}
aQ=O+62
if uint32(aQ&255)<30{t=2
goto v
}
if O&-16== -32{t=3
goto v
}
if uint32((O+11)&255)<251{goto Z
}
t=4
v:if ah==1{goto aa
}
aR=int32(*_u8(a,uint32(ag)+1))
if aR&192!=128{goto ab
}
aS=int32(base.Ui32(int32(127))>>(uint(t)%32))&ai
B=aR&63|aS<<6
switch t-3{case 0:goto ac
case 1:goto ad
default:}
m:if 30<=uint32(aQ&255){goto ae
}
aX=B
af: *_i32(a,uint32(aP))=aX
f=t
c:if f<=0{goto l
}
c= *_i32(a,uint32(b)+12)
if c<128{goto l
}
if uint32(c)<=254{goto ag
}
if uint32(c&-65538)<=65533{goto ah
}
a4=65534
if c&a4==a4{goto ai
}
if c&-131072==131072{goto aj
}
u=base.B2i32(uint32(c-917631)<4294967201)&base.B2i32(uint32(c-917999)<4294967057)&base.B2i32(c!=917505)
h:if u==0{n=n+f
goto W
}
l:aj= *(*int32)(unsafe.Add(a,_consts[125]))
if n<aj{l=n
H=aj
goto z
}
C=n
Q=aj
r:if Q<=C{goto ak
}
k=C
a5=Q
al:bP= *(*int32)(unsafe.Add(a,_consts[126]))
ak=bP+k
al=a5-k
a6=b+12
if al==0{goto am
}
am=int32(*_u8(a,uint32(ak)))
R=base.I32_extend8_s(am)
if 0<=R{goto an
}
a7=R+62
if uint32(a7&255)<30{v=2
goto w
}
if R&-16== -32{v=3
goto w
}
if uint32((R+11)&255)<251{goto ao
}
v=4
w:if al==1{goto ap
}
a8=int32(*_u8(a,uint32(ak)+1))
if a8&192!=128{goto aq
}
a9=int32(base.Ui32(int32(127))>>(uint(v)%32))&am
D=a8&63|a9<<6
switch v-3{case 0:goto ar
case 1:goto as
default:}
n:if 30<=uint32(a7&255){goto at
}
be=D
au: *_i32(a,uint32(a6))=be
j=v
d:if j<=0{q=k
goto g
}
an= *_i32(a,uint32(b)+12)
if an== -1{q=k
goto g
}
if 10<=uint32(an-48){goto av
}
bf=1
aw:if bf==0{q=k
goto g
}
E= *(*int32)(unsafe.Add(a,_consts[125]))
if E<=k{goto ax
}
bg= *(*int32)(unsafe.Add(a,_consts[126]))
ao=bg+k
ap=E-k
bh=b+12
if ap==0{goto ay
}
aq=int32(*_u8(a,uint32(ao)))
T=base.I32_extend8_s(aq)
if 0<=T{goto az
}
bi=T+62
if uint32(bi&255)<30{w=2
goto x
}
if T&-16== -32{w=3
goto x
}
if uint32((T+11)&255)<251{goto aA
}
w=4
x:if ap==1{goto aB
}
bj=int32(*_u8(a,uint32(ao)+1))
if bj&192!=128{goto aC
}
bk=int32(base.Ui32(int32(127))>>(uint(w)%32))&aq
F=bj&63|bk<<6
switch w-3{case 0:goto aD
case 1:goto aE
default:}
o:if 30<=uint32(bi&255){goto aF
}
bp=F
aG: *_i32(a,uint32(bh))=bp
g=w
e:if g<=0{goto aH
}
bq=g
aI:o=bq+k
aJ:if E<=o{goto p
}
ar=o+bg
as=E-o
br=b+12
if as==0{goto aK
}
at=int32(*_u8(a,uint32(ar)))
V=base.I32_extend8_s(at)
if 0<=V{goto aL
}
bs=V+62
if uint32(bs&255)<30{x=2
goto y
}
if V&-16== -32{x=3
goto y
}
if uint32((V+11)&255)<251{goto aM
}
x=4
y:if as==1{goto aN
}
bt=int32(*_u8(a,uint32(ar)+1))
if bt&192!=128{goto aO
}
bu=int32(base.Ui32(int32(127))>>(uint(x)%32))&at
G=bt&63|bu<<6
switch x-3{case 0:goto aP
case 1:goto aQ
default:}
q:if 30<=uint32(bs&255){goto aR
}
bz=G
aS: *_i32(a,uint32(br))=bz
h=x
f:if h<=0{goto p
}
d= *_i32(a,uint32(b)+12)
if d<128{goto p
}
if uint32(d)<=254{goto aT
}
if uint32(d&-65538)<=65533{goto aU
}
bG=65534
if d&bG==bG{goto aV
}
if d&-131072==131072{goto aW
}
y=base.B2i32(uint32(d-917631)<4294967201)&base.B2i32(uint32(d-917999)<4294967057)&base.B2i32(d!=917505)
i:if y==0{o=o+h
goto aJ
}
p:bH= *(*int32)(unsafe.Add(a,_consts[125]))
if o<bH{k=o
a5=bH
goto al
}
q=o
g:m.G0=b+16
return q
A:i=0
goto a
B: *_i32(a,uint32(au))=ab
i=1
goto a
C:i=0
goto a
D:i= -1
goto a
E:i=0
goto a
F:if uint32(z)<32{goto aX
}
if 13<uint32(ax){goto j
}
if uint32(z)<=863{goto j
}
i=0
goto a
G:if 4294967040<=uint32(z-272){goto j
}
i=0
goto a
aX:i=0
goto a
H:J=2
ay=z
aY:if aa==J{goto aZ
}
az=int32(*_u8(a,uint32(Z+J)))
if az&192!=128{goto a0
}
aA=az&63|ay<<6
aB=J+1
if r!=aB{J=aB
ay=aA
goto aY
}
aC=aA
goto I
aZ:i= -1
goto a
a0:i=0
goto a
J:bJ=Fn37836(m,ac)
a=m.M
aD=base.B2i32(bJ!=0)
goto K
L:e=0
goto b
M: *_i32(a,uint32(aF))=af
e=1
goto b
N:e=0
goto b
O:e= -1
goto b
P:e=0
goto b
Q:if uint32(A)<32{goto a1
}
if 13<uint32(aI){goto k
}
if uint32(A)<=863{goto k
}
e=0
goto b
R:if 4294967040<=uint32(A-272){goto k
}
e=0
goto b
a1:e=0
goto b
S:N=2
aJ=A
a2:if ae==N{goto a3
}
aK=int32(*_u8(a,uint32(ad+N)))
if aK&192!=128{goto a4
}
aL=aK&63|aJ<<6
aM=N+1
if s!=aM{N=aM
aJ=aL
goto a2
}
aN=aL
goto T
a3:e= -1
goto b
a4:e=0
goto b
U: *_i32(a,uint32(b)+12)= -1
aO=1
goto V
X:f=0
goto c
Y: *_i32(a,uint32(aP))=ai
f=1
goto c
Z:f=0
goto c
aa:f= -1
goto c
ab:f=0
goto c
ac:if uint32(B)<32{goto a5
}
if 13<uint32(aS){goto m
}
if uint32(B)<=863{goto m
}
f=0
goto c
ad:if 4294967040<=uint32(B-272){goto m
}
f=0
goto c
a5:f=0
goto c
ae:P=2
aT=B
a6:if ah==P{goto a7
}
aU=int32(*_u8(a,uint32(ag+P)))
if aU&192!=128{goto a8
}
aV=aU&63|aT<<6
aW=P+1
if t!=aW{P=aW
aT=aV
goto a6
}
aX=aV
goto af
a7:f= -1
goto c
a8:f=0
goto c
ag:if c!=0{goto a9
}
aY=0
ba:if 32<uint32((c+1)&127){goto bb
}
aZ=aY
bc:u=aZ
goto h
a9:aY= -1
goto ba
bb:aZ=1
goto bc
ah:a0=int32(1)<<(uint(c&7)%32)
a1=c>>8
bL=int32(*_u8(a,uint32(a1)+uint32(_consts[127])))
a2=int32(uint32(c)>>3)&31
bM=int32(*_u8(a,uint32(bL<<5|a2)+uint32(_consts[127])))
if a0&bM!=0{goto bd
}
bN=int32(*_u8(a,uint32(a1)+uint32(_consts[128])))
bO=int32(*_u8(a,uint32(bN<<5|a2)+uint32(_consts[128])))
if a0&bO!=0{goto be
}
a3=1
bf:u=a3
goto h
bd:u=0
goto h
be:a3=2
goto bf
ai:u= -1
goto h
aj:u=2
goto h
ak:q=C
goto g
am:j=0
goto d
an: *_i32(a,uint32(a6))=am
j=1
goto d
ao:j=0
goto d
ap:j= -1
goto d
aq:j=0
goto d
ar:if uint32(D)<32{goto bg
}
if 13<uint32(a9){goto n
}
if uint32(D)<=863{goto n
}
j=0
goto d
as:if 4294967040<=uint32(D-272){goto n
}
j=0
goto d
bg:j=0
goto d
at:S=2
ba=D
bh:if al==S{goto bi
}
bb=int32(*_u8(a,uint32(ak+S)))
if bb&192!=128{goto bj
}
bc=bb&63|ba<<6
bd=S+1
if v!=bd{S=bd
ba=bc
goto bh
}
be=bc
goto au
bi:j= -1
goto d
bj:j=0
goto d
av:bQ=Fn37836(m,an)
a=m.M
bf=base.B2i32(bQ!=0)
goto aw
ax:q=E
goto g
ay:g=0
goto e
az: *_i32(a,uint32(bh))=aq
g=1
goto e
aA:g=0
goto e
aB:g= -1
goto e
aC:g=0
goto e
aD:if uint32(F)<32{goto bk
}
if 13<uint32(bk){goto o
}
if uint32(F)<=863{goto o
}
g=0
goto e
aE:if 4294967040<=uint32(F-272){goto o
}
g=0
goto e
bk:g=0
goto e
aF:U=2
bl=F
bl:if ap==U{goto bm
}
bm=int32(*_u8(a,uint32(ao+U)))
if bm&192!=128{goto bn
}
bn=bm&63|bl<<6
bo=U+1
if w!=bo{U=bo
bl=bn
goto bl
}
bp=bn
goto aG
bm:g= -1
goto e
bn:g=0
goto e
aH: *_i32(a,uint32(b)+12)= -1
bq=1
goto aI
aK:h=0
goto f
aL: *_i32(a,uint32(br))=at
h=1
goto f
aM:h=0
goto f
aN:h= -1
goto f
aO:h=0
goto f
aP:if uint32(G)<32{goto bo
}
if 13<uint32(bu){goto q
}
if uint32(G)<=863{goto q
}
h=0
goto f
aQ:if 4294967040<=uint32(G-272){goto q
}
h=0
goto f
bo:h=0
goto f
aR:W=2
bv=G
bp:if as==W{goto bq
}
bw=int32(*_u8(a,uint32(ar+W)))
if bw&192!=128{goto br
}
bx=bw&63|bv<<6
by=W+1
if x!=by{W=by
bv=bx
goto bp
}
bz=bx
goto aS
bq:h= -1
goto f
br:h=0
goto f
aT:if d!=0{goto bs
}
bA=0
bt:if 32<uint32((d+1)&127){goto bu
}
bB=bA
bv:y=bB
goto i
bs:bA= -1
goto bt
bu:bB=1
goto bv
aU:bC=int32(1)<<(uint(d&7)%32)
bD=d>>8
bR=int32(*_u8(a,uint32(bD)+uint32(_consts[127])))
bE=int32(uint32(d)>>3)&31
bS=int32(*_u8(a,uint32(bR<<5|bE)+uint32(_consts[127])))
if bC&bS!=0{goto bw
}
bT=int32(*_u8(a,uint32(bD)+uint32(_consts[128])))
bU=int32(*_u8(a,uint32(bT<<5|bE)+uint32(_consts[128])))
if bC&bU!=0{goto bx
}
bF=1
by:y=bF
goto i
bw:y=0
goto i
bx:bF=2
goto by
aV:y= -1
goto i
aW:y=2
goto i
}
func Fn14394(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,B,V,W,C,X,f,i,j,D,Y,k,E,l,F,n int32
var Z,aa,c,ab,ac,G,ad,ae,o,af,p,q,H,ag,I,J int32
var K,ah,ai,aj,ak,L,N,O,al,am,d,an,ao,ap,aq,g int32
var ar,as,at,P,au,r,av,aw,ax,ay,az,aA,aB,Q,aC,h int32
var s,t,R,aD,u,S,v,T,w,aE,aF,e,aG,aH,U,aI int32
var aJ,x,aK,y,z,aL,aM,b int32
A=0
if l2!=0{goto h
}
ai= *_i32(a,uint32(l1))
if ai!=8{goto i
}
aj= *_i32(a,uint32(l0)+144)
ak= *_i32(a,uint32(l0)+124)
L=ak
N=aj-1
j: *_i32(a,uint32(l0)+144)=N
O=L-4
*_i32(a,uint32(l0)+124)=O
al= *_i32(a,uint32(O))
*_i32(a,uint32(l0)+140)=al
if l2!=0{goto c
}
am= *_i32(a,uint32(l0)+64)
if am==0{goto c
}
d=0
an=Fn14393(m,l0,9510910,d,d,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{b=d
goto b
}
ap=Fn14392(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{b=d
goto b
}
c:g=0
ar=Fn14393(m,l0,9165802,g,g,g)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{b=g
goto b
}
at= *_i32(a,uint32(l0)+92)
P=at-4
*_i32(a,uint32(l0)+92)=P
au= *_i32(a,uint32(P))
*_i32(a,uint32(l0)+96)=au
return 1
b:return b
d:ax= *_i32(a,uint32(l0)+64)
if ax==0{goto k
}
l:aA=Fn14392(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto e
}
m:Q= *_i32(a,uint32(l0)+92)
aC= *_i32(a,uint32(l0)+88)
if Q==aC{goto n
}
y=Q
o: *_i32(a,uint32(y))=6
*_i32(a,uint32(l0)+92)=y+4
z=0
aL=Fn14391(m,l0,l1,z,1,z,z)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
return aL
i:r=0
av=Fn14393(m,l0,9510910,r,r,r)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{b=A
goto b
}
goto d
h:B=1
V=Fn14393(m,l0,9165946,B,B,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{b=A
goto b
}
C= *_i32(a,uint32(l0)+124)
X= *_i32(a,uint32(l0)+120)
if C==X{goto p
}
p=C
q:q= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(p))=q
H=p+4
*_i32(a,uint32(l0)+124)=H
ag= *_i32(a,uint32(l0)+68)
I=0
if I<q{goto r
}
J=I
s: *_i32(a,uint32(l0)+140)=ag+J
K= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=K+1
ah= *_i32(a,uint32(l1))
if ah==8{L=H
N=K
goto j
}
goto d
a:return 0
t: *_i32(a,uint32(l0))=1
return 0
p:f=l0+116
i=l0+124
j=l0+120
D=0
Y= *_i32(a,uint32(j))
k= *_i32(a,uint32(f))
E=Y-k
if 1073741822<E{o=D
goto f
}
l=1
F=E<<(uint(l)%32)
if uint32(F)<=uint32(l){goto u
}
n=F
v:if k!=0{goto w
}
aa=Fn38022(m,n)
a=m.M
c=aa
x:if c==0{o=D
goto f
}
ab= *_i32(a,uint32(i))
ac= *_i32(a,uint32(f))
*_i32(a,uint32(i))=c+(ab-ac)
G=1
ad= *_i32(a,uint32(j))
ae= *_i32(a,uint32(f))
*_i32(a,uint32(j))=c+(ad-ae)<<(uint(G)%32)
*_i32(a,uint32(f))=c
o=G
f:if o==0{goto t
}
af= *_i32(a,uint32(i))
p=af
goto q
u:n=l
goto v
w:Z=Fn38025(m,k,n)
a=m.M
c=Z
goto x
r:J=q
goto s
e:b=0
goto b
k:ay= *_i32(a,uint32(l0)+168)
az= *_i32(a,uint32(l0)+72)
if ay<=az{goto m
}
goto l
y: *_i32(a,uint32(l0))=1
goto e
n:h=l0+84
s=l0+92
t=l0+88
R=0
aD= *_i32(a,uint32(t))
u= *_i32(a,uint32(h))
S=aD-u
if 1073741822<S{x=R
goto g
}
v=1
T=S<<(uint(v)%32)
if uint32(T)<=uint32(v){goto z
}
w=T
A:if u!=0{goto B
}
aF=Fn38022(m,w)
a=m.M
e=aF
C:if e==0{x=R
goto g
}
aG= *_i32(a,uint32(s))
aH= *_i32(a,uint32(h))
*_i32(a,uint32(s))=e+(aG-aH)
U=1
aI= *_i32(a,uint32(t))
aJ= *_i32(a,uint32(h))
*_i32(a,uint32(t))=e+(aI-aJ)<<(uint(U)%32)
*_i32(a,uint32(h))=e
x=U
g:if x==0{goto y
}
aK= *_i32(a,uint32(s))
y=aK
goto o
z:w=v
goto A
B:aE=Fn38025(m,u,w)
a=m.M
e=aE
goto C
}
func Fn14534(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,o,K,k,e,L,b,N,O,p,f,q,P,r,s int32
var t,Q,g,u,h,v,R,w,x,y,i,z,S,A,B,C int32
var j,D,T,E,F,U,l,G,V,W,X,H,Y,c,n,d int32
var Z,aa,ab,ac,ad int32
I= *_i32(a,uint32(l0)+132)
if I==0{goto a
}
if l1==0{goto f
}
J= *_i32(a,uint32(l1)+44)
o=base.B2i32(J==4)
g:if o!=0{goto c
}
K= *_i32(a,uint32(l1)+12)
if K!=0{goto a
}
k= *_i32(a,uint32(l1)+28)
if k==0{goto a
}
e= *_i32(a,uint32(k)+16)
if e&8!=0{goto h
}
i:b= *_i32(a,uint32(k))
if b!=80{goto j
}
if e&513!=0{goto a
}
O= *_i32(a,uint32(l0)+136)
if O!=0{goto b
}
a:ad= *_i32(a,uint32(l1)+8)
return ad
c:W= *_i32(a,uint32(l1)+44)
if W!=4{goto k
}
l:c= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(l1)+4)
if n!=0{goto m
}
n:if c!=0{goto o
}
p:d= *_i32(a,uint32(l1))
if d==0{goto d
}
Z= *_i32(a,uint32(d)+12)
if l1==Z{goto q
}
r:aa= *_i32(a,uint32(d)+16)
if aa!=l1{goto d
}
ab= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(d)+16)=ab
d: *_i32(a,uint32(l1)+8)=0
*_i64(a,uint32(l1))=0
Fn14716(m,l0,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto s
}
return c
f:o=0
goto g
h:L= *_i32(a,uint32(l1)+20)
if L!=0{goto a
}
goto i
b:u= *_i32(a,uint32(l1)+20)
if u!=0{goto t
}
u:x=0
v:if x!=0{goto a
}
y= *_i32(a,uint32(l1)+20)
if y!=0{goto w
}
x:B=0
y:if B!=0{goto a
}
C= *_i32(a,uint32(l1)+20)
if C!=0{goto z
}
A:F=0
B:if F!=0{goto a
}
U= *_i32(a,uint32(l1)+28)
l= *_i32(a,uint32(U))
if int32(1)<<(uint(l)%32)&83951617!=0{goto C
}
G=0
D:if G!=0{goto a
}
if l!=79{goto c
}
V= *_i32(a,uint32(l1)+20)
if V!=0{goto a
}
goto c
E:if e&513!=0{goto a
}
switch b-76{case 0:goto a
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:g=b
goto e
case 18:goto F
default:}
if b==6{goto a
}
g=b
e:switch g-110{case 0,4,17,34:goto a
case 1,2,3,5,6,7,8,9,10,11,12,13,14,15,16,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33:goto b
default:}
if g==50{goto a
}
goto b
j:if b!=1{goto E
}
if e&513!=0{goto a
}
N= *_i32(a,uint32(l1)+20)
if N==0{goto b
}
goto a
F:p= *_i32(a,uint32(l1)+20)
if p!=0{goto G
}
H:s=0
I:if s!=0{goto a
}
t= *_i32(a,uint32(l1)+28)
if t==0{goto b
}
Q= *_i32(a,uint32(t))
g=Q
goto e
G:f=p
J:q= *_i32(a,uint32(f)+4)
if q==0{goto K
}
P= *_i32(a,uint32(q))
if P==141{s=f
goto I
}
K:r= *_i32(a,uint32(f))
if r!=0{f=r
goto J
}
goto H
t:h=u
L:v= *_i32(a,uint32(h)+4)
if v==0{goto M
}
R= *_i32(a,uint32(v))
if R==64{x=h
goto v
}
M:w= *_i32(a,uint32(h))
if w!=0{h=w
goto L
}
goto u
w:i=y
N:z= *_i32(a,uint32(i)+4)
if z==0{goto O
}
S= *_i32(a,uint32(z))
if S==87{B=i
goto y
}
O:A= *_i32(a,uint32(i))
if A!=0{i=A
goto N
}
goto x
z:j=C
P:D= *_i32(a,uint32(j)+4)
if D==0{goto Q
}
T= *_i32(a,uint32(D))
if T==39{F=j
goto B
}
Q:E= *_i32(a,uint32(j))
if E!=0{j=E
goto P
}
goto A
C:G=base.B2i32(uint32(l)<=26)
goto D
k:X= *_i32(a,uint32(l0)+uint32(_consts[129]))
*_i32(a,uint32(l0)+uint32(_consts[129]))=X|1
H=0
Fn14607(m,l0,l1,H,641,H)
a=m.M
Y=m.ExcPending
if Y==0{goto l
}
s:return 0
m: *_i32(a,uint32(n)+8)=c
goto n
o: *_i32(a,uint32(c)+4)=n
goto p
q: *_i32(a,uint32(d)+12)=c
goto r
}
func Fn14703(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ae,b,e,c,t,u,af,ag,v,ah,f,w,g,h,x,y int32
var i,z,A,B,C,D,j,E,k,l,F,G,n,H,I,J int32
var K,L,o,N,p,q,O,P,r,Q,R,S,T,U,s,V int32
var ai,aj,ak,al,am,an,ao,ap,d,aq,W,X,Y,Z,aa,ab int32
var ac,ar,as,at,au,ad int32
_=aq
ae=m.G0
b=ae-304
m.G0=b
if l2!=0{goto e
}
f:m.G0=b+304
return
e:e=l2
g:c= *_i32(a,uint32(e)+24)
if c==0{goto a
}
t= *_i32(a,uint32(e)+4)
if t==0{goto a
}
u= *_i32(a,uint32(t))
switch u-32{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto a
case 19:goto i
default:}
if u!=139{goto a
}
if l1==0{goto c
}
v= *_i32(a,uint32(l1)+28)
if v==0{goto c
}
ah= *_i32(a,uint32(v))
if ah!=80{goto c
}
f=int32(*_u8(a,uint32(c)))
w=int32(*(*uint8)(unsafe.Add(a,_consts[130])))
if f==w{goto j
}
A=f
B=w
k:if base.I32_extend8_s(B)<base.I32_extend8_s(A){goto l
}
C= -1
m:D=C
n:if D==0{s=9418164
goto d
}
j=int32(*_u8(a,uint32(c)))
E=int32(*(*uint8)(unsafe.Add(a,_consts[131])))
if j==E{goto o
}
I=j
J=E
p:if base.I32_extend8_s(J)<base.I32_extend8_s(I){goto q
}
K= -1
r:L=K
s:if L==0{s=9404147
goto d
}
o=int32(*_u8(a,uint32(c)))
N=int32(*(*uint8)(unsafe.Add(a,_consts[132])))
if o==N{goto t
}
R=o
S=N
u:if base.I32_extend8_s(S)<base.I32_extend8_s(R){goto v
}
T= -1
w:U=T
x:if U!=0{goto c
}
s=9399037
d:V= *_i32(a,uint32(l0)+uint32(_consts[133]))
ai= *_i32(a,uint32(l1)+32)
aj= *_i32(a,uint32(V))
ak= *_i32(a,uint32(aj)+8)
m.T0[ak].(func(*base.Module,int32,int32))(m,V,ai)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
am= *_i32(a,uint32(l0)+uint32(_consts[133]))
an=Fn14437(m,am,s)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
*_i32(a,uint32(l1)+32)=an
Fn14574(m,l0,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
a:ad= *_i32(a,uint32(e))
if ad!=0{e=ad
goto g
}
goto f
h: *_i32(a,uint32(b)+32)=c
Fn14450(m,b+48,128,8623799,b+32)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
Fn14676(m,l0,l1,b+48)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
goto a
i: *_i32(a,uint32(b))=c
Fn14450(m,b+48,256,8620818,b)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
Fn14676(m,l0,l1,b+48)
a=m.M
ag=m.ExcPending
if ag==0{goto a
}
b:return
c:d=int32(*_u8(a,uint32(c)))
if d==0{goto a
}
if 7<=uint32((d-48)&255){goto y
}
Z=d
aa=24027040
z:ab= *_i32(a,uint32(aa+Z&255<<2-192))
if ab==0{goto a
}
ac=ab
A: *_i32(a,uint32(b)+16)=ac
Fn14450(m,b+48,64,8626325,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
Fn14676(m,l0,l1,b+48)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto a
j:g=c+1
h=9384565
x=f
B:if x==0{goto C
}
y=int32(*_u8(a,uint32(h)))
i=int32(*_u8(a,uint32(g)))
z=1
if i==y{g=g+z
h=h+z
x=i
goto B
}
A=i
B=y
goto k
C:D=0
goto n
l:C=1
goto m
o:k=c+1
l=9389058
F=j
D:if F==0{goto E
}
G=int32(*_u8(a,uint32(l)))
n=int32(*_u8(a,uint32(k)))
H=1
if n==G{k=k+H
l=l+H
F=n
goto D
}
I=n
J=G
goto p
E:L=0
goto s
q:K=1
goto r
t:p=c+1
q=9396731
O=o
F:if O==0{goto G
}
P=int32(*_u8(a,uint32(q)))
r=int32(*_u8(a,uint32(p)))
Q=1
if r==P{p=p+Q
q=q+Q
O=r
goto F
}
R=r
S=P
goto u
G:U=0
goto x
v:T=1
goto w
y:aq=base.B2i32(d==45)
W=int32(*_u8(a,uint32(c)+1))
if 6<uint32((W-48)&255){goto H
}
if d==45{goto I
}
Y=24027104
J:Z=W
aa=Y
goto z
H:if d==45{goto K
}
X=8667853
L:ac=X
goto A
K:X=8663057
goto L
I:Y=24027072
goto J
}
func Fn14831(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,ad,c,b,e,f,g,h,i,j,k,l,n,o,p,q int32
var r,s,t,u,v,w,x,y,z,A,B,C,D,E,F,G int32
var H,I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X int32
var Y,Z,aa,ab,ac int32
d=16
ad=base.I32_div_s(l1,d)
if d<=l1{c=l2+2
b=l0
e=ad
for{f= *_i32(a,uint32(b))
if uint32(c)<=uint32(f){g=f-l2
}else{g=0
}
*_i32(a,uint32(b))=g
h=b+4
i= *_i32(a,uint32(h))
if uint32(c)<=uint32(i){j=i-l2
}else{j=0
}
*_i32(a,uint32(h))=j
k=b+8
l= *_i32(a,uint32(k))
if uint32(c)<=uint32(l){n=l-l2
}else{n=0
}
*_i32(a,uint32(k))=n
o=b+12
p= *_i32(a,uint32(o))
if uint32(c)<=uint32(p){q=p-l2
}else{q=0
}
*_i32(a,uint32(o))=q
r=b+16
s= *_i32(a,uint32(r))
if uint32(c)<=uint32(s){t=s-l2
}else{t=0
}
*_i32(a,uint32(r))=t
u=b+20
v= *_i32(a,uint32(u))
if uint32(c)<=uint32(v){w=v-l2
}else{w=0
}
*_i32(a,uint32(u))=w
x=b+24
y= *_i32(a,uint32(x))
if uint32(c)<=uint32(y){z=y-l2
}else{z=0
}
*_i32(a,uint32(x))=z
A=b+28
B= *_i32(a,uint32(A))
if uint32(c)<=uint32(B){C=B-l2
}else{C=0
}
*_i32(a,uint32(A))=C
D=b+32
E= *_i32(a,uint32(D))
if uint32(c)<=uint32(E){F=E-l2
}else{F=0
}
*_i32(a,uint32(D))=F
G=b+36
H= *_i32(a,uint32(G))
if uint32(c)<=uint32(H){I=H-l2
}else{I=0
}
*_i32(a,uint32(G))=I
J=b+40
K= *_i32(a,uint32(J))
if uint32(c)<=uint32(K){L=K-l2
}else{L=0
}
*_i32(a,uint32(J))=L
N=b+44
O= *_i32(a,uint32(N))
if uint32(c)<=uint32(O){P=O-l2
}else{P=0
}
*_i32(a,uint32(N))=P
Q=b+48
R= *_i32(a,uint32(Q))
if uint32(c)<=uint32(R){S=R-l2
}else{S=0
}
*_i32(a,uint32(Q))=S
T=b+52
U= *_i32(a,uint32(T))
if uint32(c)<=uint32(U){V=U-l2
}else{V=0
}
*_i32(a,uint32(T))=V
W=b+56
X= *_i32(a,uint32(W))
if uint32(c)<=uint32(X){Y=X-l2
}else{Y=0
}
*_i32(a,uint32(W))=Y
Z=b+60
aa= *_i32(a,uint32(Z))
if uint32(c)<=uint32(aa){ab=aa-l2
}else{ab=0
}
*_i32(a,uint32(Z))=ab
ac=e-1
if ac!=0{b=b- -64
e=ac
continue
}
break
break
}
}else{}
return
}
func Fn15658(m*base.Module,l0 int32,l1 int32){a:=m.M
var ax,b,J,g,ay,u,K,v,w,az,aA,L,aB,N,O,P int32
var Q,R,S,c,aC,x,T,y,z,aD,aE,U,aF,V,W,X int32
var Y,Z,aa,ab,d,h,p,aG,q,aH,aI,aJ,A,r,aK,aL int32
var ac,e,aM,i,j,B,ad,k,l,C,ae,af,D,E,aN,n int32
var ag,F,G,aO,aP,ah,aQ,ai,aj,ak,al,s,H,I,t,am int32
var an,aR,f,aS,ao,ap,aq,ar,as,aT,aU,aV,aW,aX,at,au int32
var aY,av,o,aZ,a0,a1,a2,aw,a3,a4,a5,a6 int32
_,_=a3,a5
ax=m.G0
b=ax-32
m.G0=b
if l0==0{goto a
}
if l1==0{goto a
}
J= *_i32(a,uint32(l0)+12)
if J==0{goto a
}
g=J
j:ay= *_i32(a,uint32(g)+4)
if ay==1{goto k
}
l:R= *_i32(a,uint32(g)+24)
if R!=0{g=R
goto j
}
a:m.G0=b+32
return
m:S= *_i32(a,uint32(g)+12)
if S==0{goto a
}
c=S
n:aC= *_i32(a,uint32(c)+4)
if aC==1{goto o
}
p:Z= *_i32(a,uint32(c)+24)
if Z!=0{c=Z
goto n
}
goto a
k:u= *_i32(a,uint32(g)+8)
K=8792282
if u!=K{goto q
}
r:P=0
s:Q=P
t:if Q==0{goto m
}
goto l
q:if u==0{goto u
}
v=u
w=K
v:az=int32(*_u8(a,uint32(v)))
aA=int32(*_u8(a,uint32(az)+uint32(_consts[134])))
L=int32(*_u8(a,uint32(w)))
aB=int32(*_u8(a,uint32(L)+uint32(_consts[134])))
N=aA-aB
if N!=0{P=N
goto s
}
O=1
if L!=0{v=v+O
w=w+O
goto v
}
goto r
u:Q= -1
goto t
w:aa= *_i32(a,uint32(c)+12)
if aa==0{goto f
}
ab=1
d=aa
g:h=b+12
p=0
aG=m.G0
q=aG-16
m.G0=q
aH= *_i32(a,uint32(d)+4)
if aH!=1{n=p
goto c
}
aI= *_i32(a,uint32(d)+8)
aJ=Fn15584(m,aI,9141379)
a=m.M
if aJ!=0{n=p
goto c
}
A=Fn15657(m,d,q+12)
a=m.M
if A==0{n=p
goto c
}
r= *_i32(a,uint32(A)+12)
if r==0{goto d
}
aK= *_i32(a,uint32(r)+4)
if aK!=3{goto d
}
aL= *_i32(a,uint32(r)+24)
if aL!=0{goto d
}
ac= *_i32(a,uint32(r)+40)
if ac!=0{e=ac
goto x
}
d:e=9844351
x:aM= *_i32(a,uint32(q)+12)
if aM==0{goto y
}
aN=Fn15655(m,e,b+20)
a=m.M
if aN==0{n=p
goto c
}
z: *_i32(a,uint32(h)+4)=e
*_i32(a,uint32(h))=A
n=1
c:m.G0=q+16
if n!=0{goto A
}
au= *_i32(a,uint32(d)+24)
if au!=0{d=au
goto g
}
if ab&1!=0{goto f
}
goto a
o:x= *_i32(a,uint32(c)+8)
T=9090332
if x!=T{goto B
}
C:X=0
D:Y=X
E:if Y==0{goto w
}
goto p
B:if x==0{goto F
}
y=x
z=T
G:aD=int32(*_u8(a,uint32(y)))
aE=int32(*_u8(a,uint32(aD)+uint32(_consts[134])))
U=int32(*_u8(a,uint32(z)))
aF=int32(*_u8(a,uint32(U)+uint32(_consts[134])))
V=aE-aF
if V!=0{X=V
goto D
}
W=1
if U!=0{y=y+W
z=z+W
goto G
}
goto C
F:Y= -1
goto E
e:goto a
f:aY= *_i32(a,uint32(c)+32)
av=0
o=Fn15378(m,aY,av,9141379,av)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
if o==0{goto a
}
a0=Fn15372(m,o,8506380,l1)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if a0==0{goto H
}
aw= *_i32(a,uint32(c)+12)
if aw==0{goto I
}
a5=Fn15397(m,aw,o)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
goto e
y:i=Fn37997(m,e)
a=m.M
if i==0{goto J
}
j=0
K:B=int32(*_u8(a,uint32(j+e)))
if B!=32{goto L
}
M:ad=j+1
if i!=ad{j=ad
goto K
}
k=i
h:l=i
N:C=int32(*_u8(a,uint32(l+(e-1))))
if C!=32{goto O
}
P:ae=l-1
if ae!=0{l=ae
goto N
}
af=k
Q:D=af
E=0
i: *_i32(a,uint32(h)+16)=i
*_i32(a,uint32(h)+12)=E
*_i32(a,uint32(h)+8)=D
goto z
J:af=0
goto Q
L:if B==11{k=j
goto h
}
if uint32((B-14)&255)<251{k=j
goto h
}
goto M
O:if C==11{D=k
E=l
goto i
}
if uint32((C-14)&255)<251{D=k
E=l
goto i
}
goto P
A:ag=9259183
if l1!=ag{goto R
}
S:ak=0
T:al=ak
U:s= *_i32(a,uint32(b)+20)
H= *_i32(a,uint32(b)+24)
if al!=0{goto V
}
I=9272088
W:t=Fn37997(m,I)
a=m.M
am= *_i32(a,uint32(b)+28)
an=s-H+t+am
aR= *(*int32)(unsafe.Add(a,_consts[135]))
f=m.T0[aR].(func(*base.Module,int32)int32)(m,an+1)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
if f==0{goto e
}
ao= *_i32(a,uint32(b)+16)
if s!=0{goto X
}
Y:ap=f+s
if t!=0{goto Z
}
aa:aq=am-H
if aq!=0{goto ab
}
ac:ar=0
*_u8(a,uint32(f+an))=uint8(ar)
as= *_i32(a,uint32(b)+12)
Fn15427(m,as,ar)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
aU=Fn15430(m,as,f)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
aW= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[aW].(func(*base.Module,int32))(m,f)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
if aU<0{goto e
}
at= *_i32(a,uint32(d)+24)
if at!=0{ab=0
d=at
goto g
}
goto a
R:if l1==0{goto ad
}
F=l1
G=ag
ae:aO=int32(*_u8(a,uint32(F)))
aP=int32(*_u8(a,uint32(aO)+uint32(_consts[134])))
ah=int32(*_u8(a,uint32(G)))
aQ=int32(*_u8(a,uint32(ah)+uint32(_consts[134])))
ai=aP-aQ
if ai!=0{ak=ai
goto T
}
aj=1
if ah!=0{F=F+aj
G=G+aj
goto ae
}
goto S
ad:al= -1
goto U
V:I=l1
goto W
b:return
X:base.MemoryCopy(m,f,ao,s)
goto Y
Z:base.MemoryCopy(m,ap,I,t)
goto aa
ab:base.MemoryCopy(m,ap+t,H+ao,aq)
goto ac
H:Fn15359(m,o)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
goto a
I:a3=Fn15399(m,c,o)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
goto a
goto a
}
func Fn16061(m*base.Module,l0 int32)int32{a:=m.M
var o,d,c,p,q,r,b,j,s,E,t,u,v,w,k,x int32
var f,F,y,l,n,G,z,g,e,A,B,h,H,C,D,I int32
var i,J,K int32
o=0
if l0==o{goto i
}
d=o
j:c=l0+d
p=int32(*_u8(a,uint32(c)))
q=p-9
if int32(1)<<(uint(q)%32)&8388627!=0{goto k
}
r=0
l:if r!=0{goto m
}
b=0
j=p
b:switch j&255{case 0:goto c
default:case 9,10,13:goto d
case 32:goto n
}
s=1
E=int32(*_u8(a,uint32(b+c+s)))
b=b+s
j=E
goto b
i:return 0
a:if d!=0{goto e
}
if i!=k{goto e
}
return 0
o:i=f+1
goto a
k:r=base.B2i32(uint32(q)<=23)
goto l
m:d=d+1
goto j
f:goto o
p:n=Fn15578(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto g
}
if n==0{goto q
}
z=b+n
g=z
e=z
h:A=int32(*_u8(a,uint32(e)))
switch A{case 0:goto r
default:case 9,10,13,32:goto s
}
C=A
D=e+1
t: *_u8(a,uint32(g))=uint8(C)
g=g+1
e=D
goto h
c:k=b+c
x=k-1
if uint32(x)<=uint32(c){i=k
goto a
}
f=x
u:F=int32(*_u8(a,uint32(f)))
y=F-9
if 23<uint32(y){goto f
}
if int32(1)<<(uint(y)%32)&8388627==0{goto f
}
l=f-1
if uint32(c)<uint32(l){f=l
goto u
}
i=l+1
goto a
v:if b!=0{goto p
}
goto c
d:goto v
n:t=1
u=int32(*_u8(a,uint32(b+c+t)))
v=u-9
if t<<(uint(v)%32)&8388627!=0{goto w
}
w=0
x:if w!=0{goto d
}
b=b+1
j=u
goto b
w:w=base.B2i32(uint32(v)<=23)
goto x
g:return 0
q:return 0
r:I=0
*_u8(a,uint32(g))=uint8(I)
return n
y:C=32
D=h
goto t
s:B=e
z:h=B+1
H=int32(*_u8(a,uint32(h)))
switch H{case 0:e=h
goto h
default:goto y
case 9,10,13,32:B=h
goto z
}
e:J=Fn15577(m,c,i-l0-d)
a=m.M
K=m.ExcPending
if K!=0{goto g
}
return J
}
func Fn16177(m*base.Module,l0 int32)int32{a:=m.M
var r,b,s,n,t,u,v,w,x,i,k,l,y,z,A,B int32
var o,C,D,E,F,p,G,H,I,J,e,K,L,c,N,q int32
var O,P,Q,R,d,S,T,U,j int32
var f,g,h int64
var V float64
if l0==0{goto e
}
w= *_i32(a,uint32(l0))
switch w-1{case 0,8:goto f
case 1:goto g
case 2:goto h
case 3:j=l0
goto b
default:}
Fn16142(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i:L= *(*int32)(unsafe.Add(a,_consts[135]))
c=m.T0[L].(func(*base.Module,int32)int32)(m,48)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if c==0{j=0
goto b
}
g=0
*_i64(a,uint32(c))=g
*_i64(a,uint32(c)+40)=g
*_i64(a,uint32(c)+32)=g
*_i64(a,uint32(c)+24)=g
*_i64(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=g
*_i32(a,uint32(c))=4
q=Fn15578(m,9844351)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(c)+24)=q
if q!=0{goto j
}
P= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[P].(func(*base.Module,int32))(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return 0
b:return j
e:r= *(*int32)(unsafe.Add(a,_consts[135]))
b=m.T0[r].(func(*base.Module,int32)int32)(m,48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{j=0
goto b
}
f=0
*_i64(a,uint32(b))=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i32(a,uint32(b))=4
n=Fn15578(m,9844351)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+24)=n
if n!=0{goto k
}
u= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[u].(func(*base.Module,int32))(m,b)
a=m.M
v=m.ExcPending
if v==0{return 0
}
a:return 0
k:return b
l:R= *(*int32)(unsafe.Add(a,_consts[135]))
d=m.T0[R].(func(*base.Module,int32)int32)(m,48)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if d==0{goto m
}
h=0
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d))=h
*_i64(a,uint32(d)+40)=h
*_i64(a,uint32(d)+32)=h
*_i64(a,uint32(d)+16)=h
*_i64(a,uint32(d)+8)=h
*_i32(a,uint32(d)+24)=e
*_i32(a,uint32(d))=4
j=d
goto b
c:Fn16142(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if e!=0{goto l
}
goto i
h:V= *_f64(a,uint32(l0)+16)
I=Fn16152(m,V)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=I
goto c
g:F= *_i32(a,uint32(l0)+8)
if F!=0{goto n
}
p=8905609
o:G=Fn15578(m,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=G
goto c
f:i= *_i32(a,uint32(l0)+4)
if i==0{goto d
}
k= *_i32(a,uint32(i))
if k==0{goto d
}
l= *_i32(a,uint32(i)+8)
if l!=0{goto p
}
d:y=Fn15578(m,9844351)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=y
goto c
p:if 2<=k{goto q
}
o=l
r:C= *_i32(a,uint32(o))
D=Fn15408(m,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=D
goto c
q:Fn16135(m,l,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(i)+8)
o=B
goto r
n:p=8879606
goto o
j:return c
m:T= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[T].(func(*base.Module,int32))(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return 0
}
func Fn16396(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aC,b,e,O,P,g,s,aD,t,aE,Q,R,aF,S,T,h int32
var u,aG,v,aH,U,V,aI,W,X,i,w,aJ,x,aK,Y,Z int32
var aL,aa,ab,j,y,aM,z,aN,ac,ad,aO,ae,af,k,A,aP int32
var B,aQ,ag,ah,aR,ai,aj,l,C,aS,D,aT,ak,al,aU,am int32
var an,n,E,aV,F,aW,ao,ap,aX,aq,ar,o,G,aY,H,aZ int32
var as,at,a0,au,I,av,p,J,a1,K,a2,aw,ax,a3,ay,L int32
var c,a4,az,f,q,a5,a6,a7,r,a8,a9,aA,ba,aB,bb,bc int32
var bd,be,N,bf,d int32
aC=m.G0
b=aC-80
m.G0=b
e=1
if 79<l1{d=e
goto b
}
if l0==0{d=e
goto b
}
if l1==0{d=e
goto b
}
if l1!=0{goto h
}
i:O=0
*_u8(a,uint32(l1+b))=uint8(O)
P= *(*int32)(unsafe.Add(a,_consts[136]))
if P==O{goto e
}
g=b
s=P
j:aD=int32(*_i8(a,uint32(g)))
t=Fn18778(m,aD)
a=m.M
aE=int32(*_i8(a,uint32(s)))
Q=Fn18778(m,aE)
a=m.M
if t!=Q{S=Q
goto k
}
R=1
aF=int32(*_u8(a,uint32(g)))
if aF!=0{g=g+R
s=s+R
goto j
}
S=t
k:if t-S!=0{goto e
}
c=27899088
a:if c==0{d=e
goto b
}
if l2==0{goto l
}
a4= *_i32(a,uint32(l2))
az=a4
m:if az<=0{goto f
}
f=0
n:q=0
if l2==q{r=q
goto d
}
if f<0{r=q
goto d
}
a5= *_i32(a,uint32(l2))
if a5<=f{r=q
goto d
}
a6= *_i32(a,uint32(l2)+4)
a7= *_i32(a,uint32(a6+f<<2))
r=a7
d:a8= *_i32(a,uint32(r)+12)
a9= *_i32(a,uint32(c)+12)
if a8!=a9{goto o
}
d=e
b:m.G0=b+80
return d
h:base.MemoryCopy(m,b,l0,l1)
goto i
e:T= *(*int32)(unsafe.Add(a,_consts[137]))
if T==0{goto p
}
h=b
u=T
q:aG=int32(*_i8(a,uint32(h)))
v=Fn18778(m,aG)
a=m.M
aH=int32(*_i8(a,uint32(u)))
U=Fn18778(m,aH)
a=m.M
if v!=U{W=U
goto r
}
V=1
aI=int32(*_u8(a,uint32(h)))
if aI!=0{h=h+V
u=u+V
goto q
}
W=v
r:if v-W==0{c=27899152
goto a
}
p:X= *(*int32)(unsafe.Add(a,_consts[138]))
if X==0{goto s
}
i=b
w=X
t:aJ=int32(*_i8(a,uint32(i)))
x=Fn18778(m,aJ)
a=m.M
aK=int32(*_i8(a,uint32(w)))
Y=Fn18778(m,aK)
a=m.M
if x!=Y{aa=Y
goto u
}
Z=1
aL=int32(*_u8(a,uint32(i)))
if aL!=0{i=i+Z
w=w+Z
goto t
}
aa=x
u:if x-aa==0{c=27899216
goto a
}
s:ab= *(*int32)(unsafe.Add(a,_consts[139]))
if ab==0{goto v
}
j=b
y=ab
w:aM=int32(*_i8(a,uint32(j)))
z=Fn18778(m,aM)
a=m.M
aN=int32(*_i8(a,uint32(y)))
ac=Fn18778(m,aN)
a=m.M
if z!=ac{ae=ac
goto x
}
ad=1
aO=int32(*_u8(a,uint32(j)))
if aO!=0{j=j+ad
y=y+ad
goto w
}
ae=z
x:if z-ae==0{c=27899280
goto a
}
v:af= *(*int32)(unsafe.Add(a,_consts[140]))
if af==0{goto y
}
k=b
A=af
z:aP=int32(*_i8(a,uint32(k)))
B=Fn18778(m,aP)
a=m.M
aQ=int32(*_i8(a,uint32(A)))
ag=Fn18778(m,aQ)
a=m.M
if B!=ag{ai=ag
goto A
}
ah=1
aR=int32(*_u8(a,uint32(k)))
if aR!=0{k=k+ah
A=A+ah
goto z
}
ai=B
A:if B-ai==0{c=27899344
goto a
}
y:aj= *(*int32)(unsafe.Add(a,_consts[141]))
if aj==0{goto B
}
l=b
C=aj
C:aS=int32(*_i8(a,uint32(l)))
D=Fn18778(m,aS)
a=m.M
aT=int32(*_i8(a,uint32(C)))
ak=Fn18778(m,aT)
a=m.M
if D!=ak{am=ak
goto D
}
al=1
aU=int32(*_u8(a,uint32(l)))
if aU!=0{l=l+al
C=C+al
goto C
}
am=D
D:if D-am==0{c=27899408
goto a
}
B:an= *(*int32)(unsafe.Add(a,_consts[142]))
if an==0{goto E
}
n=b
E=an
F:aV=int32(*_i8(a,uint32(n)))
F=Fn18778(m,aV)
a=m.M
aW=int32(*_i8(a,uint32(E)))
ao=Fn18778(m,aW)
a=m.M
if F!=ao{aq=ao
goto G
}
ap=1
aX=int32(*_u8(a,uint32(n)))
if aX!=0{n=n+ap
E=E+ap
goto F
}
aq=F
G:if F-aq==0{c=27899472
goto a
}
E:ar= *(*int32)(unsafe.Add(a,_consts[143]))
if ar==0{goto H
}
o=b
G=ar
I:aY=int32(*_i8(a,uint32(o)))
H=Fn18778(m,aY)
a=m.M
aZ=int32(*_i8(a,uint32(G)))
as=Fn18778(m,aZ)
a=m.M
if H!=as{au=as
goto J
}
at=1
a0=int32(*_u8(a,uint32(o)))
if a0!=0{o=o+at
G=G+at
goto I
}
au=H
J:if H-au==0{c=27899536
goto a
}
H:I=0
av= *(*int32)(unsafe.Add(a,_consts[144]))
if av==I{L=I
goto g
}
p=b
J=av
K:a1=int32(*_i8(a,uint32(p)))
K=Fn18778(m,a1)
a=m.M
a2=int32(*_i8(a,uint32(J)))
aw=Fn18778(m,a2)
a=m.M
if K!=aw{ay=aw
goto L
}
ax=1
a3=int32(*_u8(a,uint32(p)))
if a3!=0{p=p+ax
J=J+ax
goto K
}
ay=K
L:if K-ay!=0{L=I
goto g
}
L=27899600
g:c=L
goto a
f:bb=Fn19448(m,l2,c)
a=m.M
bc=m.ExcPending
if bc!=0{goto c
}
if bb!=0{d=e
goto b
}
Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto c
}
Fn17929(m,9129340,1259,9140076)
a=m.M
be=m.ExcPending
if be!=0{goto c
}
N=0
Fn17930(m,20,786691,N,N)
a=m.M
bf=m.ExcPending
if bf!=0{goto c
}
d=N
goto b
l:az= -1
goto m
o:aA=f+1
if l2==0{goto M
}
ba= *_i32(a,uint32(l2))
aB=ba
N:if aA<aB{f=aA
goto n
}
goto f
M:aB= -1
goto N
c:return 0
}
func Fn16424(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,w,b,r,x,y,s,z,k,d,A,B,C,D,E,F int32
var G,H,I,e,J,K,L,N,O,P,Q,R,S,T,t,l int32
var u,U,V,n,W,X,o,Y,v,Z,aa,ab,ac,ad,p,ae int32
var af,ag,i,j,f,g,h,ah,ai,aj int32
var q,ak int64
c=0
w=m.G0
b=w-112
m.G0=b
*_i32(a,uint32(b)+108)=c
*_i32(a,uint32(b)+24)=c
q=0
*_i64(a,uint32(b)+16)=q
*_i64(a,uint32(b)+8)=q
*_i64(a,uint32(b))=q
if l0==c{i=c
j=c
goto c
}
if l1==0{i=c
j=c
goto c
}
if l2==0{f=c
g=c
h=c
goto b
}
r= *_i32(a,uint32(l0)+2312)
if l3==1{goto g
}
ad= *_i32(a,uint32(l0)+2316)
p=Fn18828(m,r,ad+l2,9127954,2200)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if p==0{goto d
}
*_i32(a,uint32(l0)+2312)=p
if l2!=0{goto h
}
i:ag= *_i32(a,uint32(l0)+2316)
*_i32(a,uint32(l0)+2316)=ag+l2
i=0
j=1
c:f=i
g=j
h=0
b:Fn17401(m,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn18876(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17985(m,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
m.G0=b+112
return g
d:i=0
j=c
goto c
e:i=d
j=c
goto c
g:if r==0{goto d
}
x= *_i32(a,uint32(l0)+4)
y=Fn16340(m,l0)
a=m.M
s=y&255
if uint32(s)<=14{goto j
}
k=0
k:if k==0{goto d
}
d=Fn17984(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if d==0{goto d
}
B=Fn17991(m,d,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<=0{i=d
j=c
goto c
}
D= *_i32(a,uint32(l0)+2312)
E= *_i32(a,uint32(l0)+2316)
F=Fn17992(m,d,D,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<=0{goto e
}
H=Fn17994(m,d,b+32,b+108)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H<=0{goto e
}
e=Fn17400(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if e==0{goto e
}
K=Fn18864(m,b,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{f=d
g=c
h=e
goto b
}
N=Fn18870(m,b,254,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{f=d
g=c
h=e
goto b
}
ak=int64(*_u32(a,uint32(b)+108))
P=Fn18870(m,b,ak,3)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{f=d
g=c
h=e
goto b
}
R= *_i32(a,uint32(b)+108)
S=Fn18872(m,b,b+32,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{f=d
g=c
h=e
goto b
}
t=b+28
l=0
if t==l{n=l
goto f
}
u= *_i32(a,uint32(b)+20)
if u==0{n=l
goto f
}
U= *_i32(a,uint32(b)+12)
V= *_i32(a,uint32(u)+12)
*_i32(a,uint32(t))=U-V
n=1
f:if n==0{f=d
g=c
h=e
goto b
}
W= *_i32(a,uint32(l0)+2312)
X= *_i32(a,uint32(b)+28)
o=Fn18828(m,W,X+l2,9127954,2191)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if o==0{f=d
g=c
h=e
goto b
}
*_i32(a,uint32(l0)+2312)=o
v= *_i32(a,uint32(b)+28)
if v!=0{goto l
}
m:if l2!=0{goto n
}
o:ac= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+2316)=ac+l2
f=d
g=1
h=e
goto b
j:z= *_i32(a,uint32(x+s<<2)+840)
k=z
goto k
a:return 0
l:Z= *_i32(a,uint32(e)+4)
base.MemoryCopy(m,o,Z,v)
goto m
n:aa= *_i32(a,uint32(l0)+2312)
ab= *_i32(a,uint32(b)+28)
base.MemoryCopy(m,aa+ab,l1,l2)
goto o
h:af= *_i32(a,uint32(l0)+2316)
base.MemoryCopy(m,p+af,l1,l2)
goto i
}
func Fn17863(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,b,z,A,h,B,i,C,l,D,E,n,F,G,H,o int32
var I,J,j,K,L,N,p,d,k,O,P,Q,R,S,e,f int32
var T,U,V,W,X,Y,q,r,s,t,u,v,w,x,Z,g int32
var aa,ab,ac,ad,ae,c int32
_,_=ab,ad
y=m.G0
b=y-48
m.G0=b
if l1==0{goto e
}
if l0==0{goto c
}
i= *_i32(a,uint32(l0)+12)
if i==0{goto c
}
if i==0{goto f
}
C= *_i32(a,uint32(i))
l=C
g:if l!=0{goto h
}
c:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9133673,60,8700832)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=0
Fn17930(m,60,102,9334109,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=n
b:m.G0=b+48
return c
e:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9133673,55,8700832)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h=0
Fn17930(m,60,786690,h,h)
a=m.M
B=m.ExcPending
if B==0{c=h
goto b
}
a:return 0
h:G=Fn17921(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=0
I=Fn17205(m,l1,133,o,o)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if 0<=I{goto i
}
j=Fn17197(m,24168720)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if j==0{goto j
}
L=Fn17220(m,j,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
p=L
d=j
k: *_i32(a,uint32(b)+44)=0
*_i64(a,uint32(b)+36)=0
*_i32(a,uint32(b)+32)=p
*_i32(a,uint32(b)+28)=l0
k=l0+28
O=int32(*_u8(a,uint32(k)+12))
P=O|1
*_u8(a,uint32(k)+12)=uint8(P)
Q=Fn17864(m,0,b+28)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=int32(*_u8(a,uint32(b)+44))
if S&2!=0{g=Q
goto d
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+4)
T=Fn17921(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=G{goto l
}
m:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9133673,104,8700832)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if f!=0{goto n
}
q=9844351
o: *_i32(a,uint32(b+20))=q
if f!=0{goto p
}
r=9844351
q: *_i32(a,uint32(b+16))=r
s=0
t=base.B2i32(e==s)|base.B2i32(f==s)
if t!=0{goto r
}
u=9716809
s: *_i32(a,uint32(b)+12)=u
if e!=0{goto t
}
v=9844351
u: *_i32(a,uint32(b)+8)=v
if e!=0{goto v
}
w=9844351
w: *_i32(a,uint32(b)+4)=w
if t!=0{goto x
}
x=9718121
y: *_i32(a,uint32(b))=x
Fn17930(m,60,524556,8605675,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
g=0
d:Fn18938(m,k)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if d==0{c=g
goto b
}
ab=Fn17221(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn17198(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=g
goto b
f:l= -1
goto g
i:p=l1
d=0
goto k
j:c=0
goto b
l:V=Fn17920(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{g=0
goto d
}
goto m
n:q=f
goto o
p:r=9613835
goto q
r:u=9844351
goto s
t:v=e
goto u
v:w=9613893
goto w
x:x=9844351
goto y
}
func Fn17906(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var O,P,Q,c,R,l,S,u,v,T,w,n,x,U,y,z int32
var o,p,V,W,X,Y,Z,g,A,q,B,aa,C,D,d,ab int32
var E,F,G,ac,r,e,s,h,ad,ae,af,b,ag,ah,H,ai int32
var aj,ak,I,al,am,an,f,ao,ap,J,K,aq,ar,as,at,au int32
var t,av,aw,i,j,ax,L,ay,az,N,aA,aB,aC,aD,k int32
_=ar
O=m.G0
P=m.G4
if O-P<65536{goto i
}
Q=m.G0
c=Q-16
m.G0=c
if l0==0{goto j
}
R= *_i32(a,uint32(l0))
l=R
k:if l0==0{goto l
}
S= *_i32(a,uint32(l0)+4)
u=S
m:v=Fn17883(m,l)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if l1==0{goto d
}
w= *_i32(a,uint32(l1))
if w==0{goto d
}
n=l1
x=w
n:U=Fn37990(m,8916780,x)
a=m.M
if U==0{goto o
}
y=n+20
z= *_i32(a,uint32(y))
if z!=0{n=y
x=z
goto n
}
d:o=0
p:if o!=0{goto q
}
r:g=0
if l1==g{goto e
}
A= *_i32(a,uint32(l1))
if A==0{goto e
}
q=l1
B=A
s:aa=Fn37990(m,8990795,B)
a=m.M
if aa==0{goto t
}
C=q+20
D= *_i32(a,uint32(C))
if D!=0{q=C
B=D
goto s
}
e:d=0
u:if d==0{k=g
goto b
}
ab= *_i32(a,uint32(d)+4)
if ab!=5{k=g
goto b
}
E= *_i32(a,uint32(d)+12)
F= *_i32(a,uint32(d)+8)
G= *_i32(a,uint32(l2)+12)
if G==0{goto v
}
ac= *_i32(a,uint32(G))
r=ac
w:if 0<r{goto x
}
y:al= *_i32(a,uint32(l2))
am= *_i32(a,uint32(l2)+16)
an= *_i32(a,uint32(l2)+4)
f=Fn18435(m,al,am,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if f==0{goto f
}
ap= *_i32(a,uint32(f)+20)
if v==ap{t=f
goto g
}
*_i32(a,uint32(c)+8)=0
*_i32(a,uint32(c)+4)=f
J= *_i32(a,uint32(l2)+8)
if J!=0{goto z
}
K=135
A: *_i32(a,uint32(c)+12)=K
aq= *_i32(a,uint32(l)+56)
ar=m.T0[aq].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,u,F,E,11284,c+4)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(c)+8)
i=f
j=at
B:if j==0{goto C
}
L=Fn18419(m,i,j)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if L!=0{N=L
goto D
}
Fn18439(m,i,j)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
E:N=0
D:aA= *_i32(a,uint32(l2)+20)
*_i32(a,uint32(aA))=N
Fn18433(m,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
f:aC= *_i32(a,uint32(l2)+20)
aD= *_i32(a,uint32(aC))
k=base.B2i32(aD!=0)
b:m.G0=c+16
return k
i:base.Wasm_trap_unreachable()
for{}
j:l=0
goto k
l:u=0
goto m
a:return 0
o:o=n
goto p
q:p=0
*_i32(a,uint32(c)+4)=p
V=Fn18912(m,o,c+4,p)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{k=p
goto b
}
X= *_i32(a,uint32(l2)+16)
Fn18829(m,X,9118660,100)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l2)+16)=Z
goto r
t:d=q
goto u
g:av=Fn18441(m,t,F,E)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
i=t
j=av
goto B
F:au= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=au+1
if b==0{goto f
}
t=b
goto g
v:r= -1
goto w
x:e=g
G:s= *_i32(a,uint32(l2)+12)
h=0
if s==h{b=h
goto c
}
if e<0{b=h
goto c
}
ad= *_i32(a,uint32(s))
if ad<=e{b=h
goto c
}
ae= *_i32(a,uint32(s)+4)
af= *_i32(a,uint32(ae+e<<2))
b=af
c:ag= *_i32(a,uint32(b)+20)
if v!=ag{goto h
}
if b!=0{goto H
}
H=0
I:if H==0{goto h
}
ai= *_i32(a,uint32(l2)+16)
aj=Fn18436(m,b,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto F
}
h:I=e+1
if r!=I{e=I
goto G
}
goto y
H:ah= *_i32(a,uint32(b)+88)
H=base.B2i32(ah!=0)
goto I
z:K=J
goto A
C:ax= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(ax)+52)=1
goto E
}
func Fn18599(m*base.Module,l0 int32)int32{a:=m.M
var i,z,A,B,C,D,o,E,b,F,p,q,G,H,r,s int32
var I,t,J,K,L,N,u,O,P,Q,v,R,S,c,T,d int32
var U,j,k,e,f,V,W,X,g,Y,Z,w,aa,ab,ac,h int32
var x,y,ad,ae,af,ag,ah,ai,aj,l,n,ak int32
i=0
z=m.G0
A=m.G4
if z-A<65536{goto i
}
B=m.G0
m.G0=B-32
if l0==0{goto j
}
b=Fn18566(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if b==0{l=i
goto e
}
p= *_i32(a,uint32(l0)+48)
q= *_i32(a,uint32(l0))
if q==0{goto k
}
if p==0{goto l
}
m:G=Fn18427(m,b,l0,135)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto b
}
c:v=40
R=Fn18787(m,17,b+v,l0+v)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto b
}
c= *_i32(a,uint32(l0)+28)
if c!=0{goto n
}
o:l=b
e:n=l
f:ak=m.G0
m.G0=ak+32
return n
i:base.Wasm_trap_unreachable()
for{}
j:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9133819,1646,8688375)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
o=0
Fn17930(m,6,786690,o,o)
a=m.M
E=m.ExcPending
if E==0{n=0
goto f
}
a:return 0
b:x= *_i32(a,uint32(b)+20)
y=1
*_i32(a,uint32(b)+20)=x-y
if y<x{l=i
goto e
}
Fn18565(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn18789(m,17,b,b+40)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+24)
Fn19031(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+28)
Fn19451(m,ah,11585)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn18829(m,b,9133819,1769)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
n=0
goto f
l:r= *_i32(a,uint32(l0)+8)
if r!=0{goto p
}
q:I= *_i32(a,uint32(l0)+12)
if I==0{goto r
}
s:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9133819,1674,8688375)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
u=0
Fn17930(m,6,224,u,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
k:if p!=0{goto m
}
goto c
t:P=m.T0[s].(func(*base.Module,int32,int32)int32)(m,b,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto b
}
goto c
p:s= *_i32(a,uint32(r)+156)
if s!=0{goto t
}
goto q
r:t=0
J=Fn18561(m,b,q,t,-1,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto c
}
goto s
n:T=m.G0
d=T-16
m.G0=d
if c==0{goto u
}
U= *_i32(a,uint32(c))
j=U
v:k=0
*_i32(a,uint32(d)+12)=k
if j<=k{h=k
goto g
}
e=i
w:f=0
if c==f{g=f
goto d
}
if e<0{g=f
goto d
}
V= *_i32(a,uint32(c))
if V<=e{g=f
goto d
}
W= *_i32(a,uint32(c)+4)
X= *_i32(a,uint32(W+e<<2))
g=X
d:Y=Fn19810(m,d+12,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto x
}
aa= *_i32(a,uint32(d)+12)
Fn19451(m,aa,11585)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
h=0
g:m.G0=d+16
*_i32(a,uint32(b)+28)=h
if h==0{goto b
}
goto o
u:j= -1
goto v
h:ac= *_i32(a,uint32(d)+12)
h=ac
goto g
x:w=e+1
if w!=j{e=w
goto w
}
goto h
goto h
}
func Fn19254(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,y,g,e,z,o,h,A,B,C,D,p,E,j,F,G int32
var H,I,J,q,K,r,L,s,b,N,t,i,k,u,O,l int32
var P,v,f,Q,R,S,T,U,V,n,W,X,Y,w,x,Z int32
var c int32
_=T
d=0
y=m.G0
g=y-16
m.G0=g
e=Fn18739(m,l0,3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e==0{c=d
goto b
}
*_i32(a,uint32(g)+4)=l3
if l1!=0{goto g
}
o=8
h:h= *_i32(a,uint32(e+o))
A= *_i32(a,uint32(e))
B= *_i32(a,uint32(A))
if base.B2i32(B==1)==0{goto i
}
j=Fn18716(m,h,g+4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if l2==0{goto c
}
if j!=0{goto c
}
G= *_i32(a,uint32(e))
H= *_i32(a,uint32(G))
if base.B2i32(H==1)==0{goto j
}
r=Fn18716(m,h,g+4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if r!=0{w=r
goto d
}
s=Fn37997(m,l3)
a=m.M
b=Fn18826(m,s+12,9129808,129)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if b!=0{goto k
}
l:c=d
b:m.G0=g+16
return c
a:return 0
g:o=4
goto h
i:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9129808,158,8846793)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
p=0
Fn17930(m,15,786703,p,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=d
goto b
e:Z= *_i32(a,uint32(x)+4)
c=Z
goto b
c:if j==0{c=d
goto b
}
x=j
goto e
j:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9129808,165,8846793)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
q=0
Fn17930(m,15,786704,q,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=d
goto b
d:x=w
goto e
m:if l1!=0{goto n
}
v=24
o:f= *_i32(a,uint32(e+v))
Q=Fn19448(m,f,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<=0{goto p
}
T=Fn18714(m,h,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(h)+56)
if V==0{w=b
goto d
}
if f==0{goto f
}
n= *_i32(a,uint32(f))
if n==0{goto f
}
*_i32(a,uint32(f))=n-1
W= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+8)=base.B2i32(W!=0)|base.B2i32(n<3)
f:Fn18829(m,b,9129808,62)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(i))
*_i32(a,uint32(i))=Y-1
c=d
goto b
k:if l1!=0{goto q
}
t=16
r:i=e+t
k=b+8
u=s+1
if u!=0{goto s
}
t:O= *_i32(a,uint32(i))
l=O+1
*_i32(a,uint32(i))=l
*_i32(a,uint32(b))=k
*_i32(a,uint32(b)+4)=l
if l!=0{goto m
}
Fn18829(m,b,9129808,136)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto l
q:t=12
goto r
s:base.MemoryCopy(m,k,l3,u)
goto t
n:v=20
goto o
p:Fn18829(m,b,9129808,62)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=d
goto b
}
func Fn20263(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var n,X,Y,Z,b,aa,s,ab,d,t,u,i,c,v,ac,ad int32
var ae,af,ag,ah,ai,aj,w,ak,x,y,z,A,B,C,e,D int32
var E,al,am,an,ao,F,G,H,j,I,J,ap,K,aq,L,ar int32
var as,N,O,o,P,Q,f,R,k,g,h,S,T,at,au,av int32
var aw,p,q,r,U,ax,ay,V,W,az,l int32
var aA,aB,aC,aD,aE,aF int64
n=0
X=m.G0
Y=m.G4
if X-Y<65536{goto d
}
Z=m.G0
b=Z-32
m.G0=b
if uint32(l4)<16{l=n
goto b
}
if l4&-2147483641!=0{l=n
goto b
}
if l4==16{goto e
}
if uint32(l4)<24{goto a
}
aC= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+16)=aC
d=l4-8
if d!=0{goto f
}
g:t=int32(uint32(d)>>3)*6
u=n
h:i=l2+l4-16
c=t
v=0
i:ac=int32(*_u8(a,uint32(b)+23))
ad=ac^c
*_u8(a,uint32(b)+23)=uint8(ad)
if 256<=uint32(c){goto j
}
k:aD= *_i64(a,uint32(i))
*_i64(a,uint32(b)+24)=aD
w=b+16
m.T0[l5].(func(*base.Module,int32,int32,int32))(m,w,w,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
aE= *_i64(a,uint32(b)+24)
*_i64(a,uint32(i))=aE
x=8
y=c-1
z=v+x
if uint32(z)<uint32(d){i=i-x
c=y
v=z
goto i
}
A=u+1
if A!=6{t=y
u=A
goto h
}
aF= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+8)=aF
B=d
l:if l1==0{goto m
}
H=0
j=H
I=H
n:J=b+8+j
ap=int32(*_u8(a,uint32(J)))
K=l1+j
aq=int32(*_u8(a,uint32(K)))
L=1
ar=int32(*_u8(a,uint32(J+L)))
as=int32(*_u8(a,uint32(K+L)))
N=I|(ap^aq)|(ar^as)
O=j+2
if 4!=O{j=O
I=N
goto n
}
if N!=0{goto a
}
o:o= *_i32(a,uint32(b)+12)
P=16
Q=8
f=int32(uint32((o^base.I32_rotr(o,P))&-16711936)>>(uint(Q)%32))^base.I32_rotr(o,Q)
if uint32(f)<=uint32(l4-P){goto a
}
if uint32(l4&-8-8)<uint32(f){goto a
}
R=l2+f
k=B-f
g=0
if k==g{goto p
}
if k!=1{goto q
}
r=g
U=g
r:ax=int32(*_u8(a,uint32(R+r)))
ay=int32(*_u8(a,uint32(r)+uint32(_consts[145])))
V=U|(ax^ay)
s:W=V
t:if W==0{l=f
goto b
}
a:Fn18832(m,l2,l4)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
l=0
b:m.G0=b+32
return l
d:base.Wasm_trap_unreachable()
for{}
e:m.T0[l5].(func(*base.Module,int32,int32,int32))(m,l3,b+16,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
aA= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l2))=aA
aB= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+8)=aB
s=16
Fn18832(m,b+s,s)
a=m.M
ab=m.ExcPending
if ab==0{B=8
goto l
}
c:return 0
f:base.MemoryCopy(m,l2,l3+8,d)
goto g
j:ae=int32(*_u8(a,uint32(b)+22))
af=ae^int32(uint32(c)>>8)
*_u8(a,uint32(b)+22)=uint8(af)
ag=int32(*_u8(a,uint32(b)+21))
ah=ag^int32(uint32(c)>>16)
*_u8(a,uint32(b)+21)=uint8(ah)
ai=int32(*_u8(a,uint32(b)+20))
aj=ai^int32(uint32(c)>>24)
*_u8(a,uint32(b)+20)=uint8(aj)
goto k
m:C=0
e=C
D=C
u:E=b+8+e
al=int32(*_u8(a,uint32(E)))
am=int32(*_u8(a,uint32(e)+uint32(_consts[146])))
an=int32(*_u8(a,uint32(E+1)))
ao=int32(*_u8(a,uint32(e)+uint32(_consts[147])))
F=D|(al^am)|(an^ao)
G=e+2
if 4!=G{e=G
D=F
goto u
}
if F==0{goto o
}
goto a
p:W=0
goto t
q:h=g
S=g
v:T=R+h
at=int32(*_u8(a,uint32(T)))
au=int32(*_u8(a,uint32(h)+uint32(_consts[145])))
av=int32(*_u8(a,uint32(T+1)))
aw=int32(*_u8(a,uint32(h)+uint32(_consts[148])))
p=S|(at^au)|(av^aw)
q=h+2
if k&-2!=q{h=q
S=p
goto v
}
if k&1==0{V=p
goto s
}
r=q
U=p
goto r
}
func Fn20430(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,E,s,v,w,c,h,i,j,k,l,n,o,F,G,H int32
var I,t,J,K,L,p,q,r,e,f,g,x,y,z,N,O int32
var P,Q,A,R,B,S,T,U,V,C,W,D,X,Y,Z,aa int32
var ab,ac,u,ad,b int32
d=0
E=m.G0
s=E-16
m.G0=s
if l0==d{b=d
goto b
}
v=1
if l1==0{b=v
goto b
}
w= *_i32(a,uint32(l1))
if w==0{b=v
goto b
}
c=l1
h=0
i=w
j=d
k=d
l=d
n=d
o=d
h:F=int32(*_u8(a,uint32(i)))
switch F-105{case 0:goto i
default:p=h
q=j
r=k
e=l
f=n
g=o
case 2:goto j
case 11:goto k
}
c:x=c+20
y= *_i32(a,uint32(x))
if y!=0{c=x
h=p
i=y
j=q
k=r
l=e
n=f
o=g
goto h
}
if e==0{goto f
}
z=0
N=Fn18902(m,e,z)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto f
}
Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9127680,126,8568875)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
A=0
Fn17930(m,57,104,A,A)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b=z
b:m.G0=s+16
return b
d:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9110899,t,8674589)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(s))=i
Fn17930(m,57,252,9040380,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b=0
goto b
l:if j==0{p=h
q=c
r=k
e=l
f=n
g=c
goto c
}
t=68
goto d
e:p=h
q=j
r=k
e=l
f=n
g=o
goto c
k:I=Fn37990(m,9117988,i+1)
a=m.M
if I==0{goto l
}
goto e
j:H=Fn37990(m,8762351,i+1)
a=m.M
if H!=0{goto e
}
if k==0{p=h
q=j
r=c
e=l
f=c
g=o
goto c
}
t=57
goto d
i:G=Fn37990(m,8762365,i+1)
a=m.M
if G!=0{goto e
}
if h==0{p=c
q=j
r=k
e=c
f=n
g=o
goto c
}
t=46
goto d
a:return 0
f:if f==0{goto g
}
B=0
S=Fn18902(m,f,B)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto g
}
Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9127680,131,8568875)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
C=0
Fn17930(m,57,104,C,C)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b=B
goto b
g:D=1
if g==0{b=D
goto b
}
X= *_i32(a,uint32(l0)+8)
Y= *_i32(a,uint32(l0)+4)
Z=Fn18924(m,g,X,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{b=D
goto b
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9127680,137,8568875)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
u=0
Fn17930(m,57,104,u,u)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b=u
goto b
}
func Fn22299(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,B,d,C,k,D,l,n,e,o,p,E,h,F,G,H int32
var b,i,I,J,q,K,L,N,r,O,s,P,Q,t,u,j int32
var R,S,T,U,v,V,W,f,X,Y,Z,w,aa,ab,ac,ad int32
var x,ae,y,z,af,A,g int32
c=0
B=m.G0
d=B-16
m.G0=d
C= *_i32(a,uint32(l0)+8)
k=Fn17710(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if l1!=0{goto d
}
A=k
e: *_i32(a,uint32(l2))=A
g=1
b:m.G0=d+16
return g
a:return 0
d:if uint32(l3)<uint32(k){g=c
goto b
}
l= *_i32(a,uint32(l0)+340)
if l5!=l{goto f
}
n=0
g:if n!=0{g=c
goto b
}
e= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+360)
if o!=0{goto h
}
X= *_i32(a,uint32(l0)+352)
Y= *_i32(a,uint32(l0)+356)
Z= *_i32(a,uint32(e))
w= *_i32(a,uint32(Z)+40)
if w!=0{goto i
}
Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9125897,46,8429940)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
x=0
Fn17930(m,16,152,x,x)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
y=0
j:z=y
k:if z<=0{g=c
goto b
}
af= *_i32(a,uint32(d)+12)
A=af
goto e
f:n=l
goto g
h:p=d+12
E=int32(*_u8(a,uint32(l0)+280))
if E!=0{goto l
}
h=0
m:F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+4)
H=m.G0
b=H-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
i=0
*_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=i
if l1==i{goto n
}
if h==0{goto o
}
s=0
*_i32(a,uint32(p))=s
P=Fn17802(m,e,s,b+8,b+4,l4,l5,o,h,F,G)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{f=c
goto c
}
t= *_i32(a,uint32(b)+8)
u= *_i32(a,uint32(b)+4)
j=Fn17807(m,l4,l5,t,u,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if j!=0{goto p
}
v=0
q:Fn17305(m,t)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17305(m,u)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f=v
c:m.G0=b+16
z=f
goto k
l:h=l0+280
goto m
n:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9127215,106,8750481)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
q=0
Fn17930(m,16,786690,q,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f=c
goto c
o:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9127215,110,8750481)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
r=0
Fn17930(m,16,151,r,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
f=c
goto c
p:S=Fn17707(m,j,b+12)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(p))=S
Fn17705(m,j)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
v=1
goto q
i:aa=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,0,l4,l5,l1,d+12,X,Y,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
y=aa
goto j
}
func Fn22737(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,C,s,x,y,c,h,i,j,k,l,n,o,D,E,F int32
var G,t,H,I,J,p,q,r,e,f,g,z,A,K,L,N int32
var O,P,u,Q,R,S,T,U,V,v,W,B,X,Y,Z,aa int32
var ab,w,ac,b int32
d=0
C=m.G0
s=C-16
m.G0=s
if l0==d{b=d
goto b
}
x=1
if l1==0{b=x
goto b
}
y= *_i32(a,uint32(l1))
if y==0{b=x
goto b
}
c=l1
h=0
i=y
j=d
k=d
l=d
n=d
o=d
h:D=int32(*_u8(a,uint32(i)))
switch D-105{case 0:goto i
default:p=h
q=j
r=k
e=l
f=n
g=o
case 2:goto j
case 11:goto k
}
c:z=c+20
A= *_i32(a,uint32(z))
if A!=0{c=z
h=p
i=A
j=q
k=r
l=e
n=f
o=g
goto h
}
if f==0{goto f
}
K= *_i32(a,uint32(l0)+60)
L=Fn18902(m,f,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto f
}
Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9134790,118,8568987)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
u=0
Fn17930(m,57,104,u,u)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b=u
b:m.G0=s+16
return b
d:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9112567,t,8675411)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(s))=i
Fn17930(m,57,252,9040380,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b=0
goto b
l:if j==0{p=h
q=c
r=k
e=l
f=n
g=c
goto c
}
t=68
goto d
e:p=h
q=j
r=k
e=l
f=n
g=o
goto c
k:G=Fn37990(m,9077078,i+1)
a=m.M
if G==0{goto l
}
goto e
j:F=Fn37990(m,8762351,i+1)
a=m.M
if F!=0{goto e
}
if k==0{p=h
q=j
r=c
e=l
f=c
g=o
goto c
}
t=57
goto d
i:E=Fn37990(m,8762365,i+1)
a=m.M
if E!=0{goto e
}
if h==0{p=c
q=j
r=k
e=c
f=n
g=o
goto c
}
t=46
goto d
a:return 0
f:if e==0{goto g
}
R= *_i32(a,uint32(l0)+64)
S=Fn18902(m,e,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto g
}
Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9134790,123,8568987)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
v=0
Fn17930(m,57,104,v,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b=v
goto b
g:B=1
if g==0{b=B
goto b
}
X= *_i32(a,uint32(l0)+672)
Y=Fn18902(m,g,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{b=B
goto b
}
Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9134790,128,8568987)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
w=0
Fn17930(m,57,104,w,w)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b=w
goto b
}
func Fn22988(m*base.Module,l0 int32)int32{a:=m.M
var d,s,t,u,v,w,x,y,j,z,A,B,g,C,D,E int32
var F,G,h,H,I,J,i,K,L,k,N,b,e,l,O,P int32
var Q,R,S,c,n,T int32
var o,p,q,r,f,U,V int64
_=I
d=0
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
m.G0=u-32
if l0==0{c=d
goto b
}
v=Fn22857(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{c=d
goto b
}
x= *(*int32)(unsafe.Add(a,_consts[149]))
if x!=0{goto g
}
L= *(*int32)(unsafe.Add(a,_consts[150]))
k=m.T0[L].(func(*base.Module,int32)int32)(m,40)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if k==0{c=d
goto b
}
b=k
d:f=0
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=e
U= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=U
V= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=V
*_i32(a,uint32(b)+20)=0
l=e&61439
*_u16(a,uint32(b)+16)=uint16(l)
if e&18!=0{goto h
}
if l&1==0{goto e
}
S=e&58861
*_u16(a,uint32(b)+16)=uint16(S)
e:c=b
b:n=c
i:T=m.G0
m.G0=T+32
return n
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:y= *(*int32)(unsafe.Add(a,_consts[151]))
j=m.T0[y].(func(*base.Module,int32)int32)(m,40)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[152]))
if uint32(A)<=39{goto j
}
k:o= *(*int64)(unsafe.Add(a,_consts[153]))
if o<=0{goto c
}
p=base.I64_extend_i32_s(j)
q=int64(*(*uint32)(unsafe.Add(a,_consts[154])))
if o-p<=q{goto l
}
*(*int32)(unsafe.Add(a,_consts[155]))=0
c:B= *(*int32)(unsafe.Add(a,_consts[150]))
g=m.T0[B].(func(*base.Module,int32)int32)(m,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if g==0{c=d
goto b
}
D= *(*int32)(unsafe.Add(a,_consts[156]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[154]))
h=E+G
*(*int32)(unsafe.Add(a,_consts[154]))=h
H= *(*int32)(unsafe.Add(a,_consts[157]))
if uint32(H)<uint32(h){goto m
}
n:I=28166884
J= *(*int32)(unsafe.Add(a,_consts[158]))
i=J+1
*(*int32)(unsafe.Add(a,_consts[158]))=i
K= *(*int32)(unsafe.Add(a,_consts[159]))
if uint32(i)<=uint32(K){b=g
goto d
}
*(*int32)(unsafe.Add(a,_consts[159]))=i
b=g
goto d
j: *(*int32)(unsafe.Add(a,_consts[152]))=40
goto k
l: *(*int32)(unsafe.Add(a,_consts[155]))=1
r= *(*int64)(unsafe.Add(a,_consts[160]))
if r==0{goto c
}
if q<r-p{goto c
}
c=d
goto b
m: *(*int32)(unsafe.Add(a,_consts[157]))=h
goto n
h:O=e&36863|16384
*_u16(a,uint32(b)+16)=uint16(O)
P=Fn22989(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto e
}
Fn22976(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
n=0
goto i
}
func Fn23189(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,N,b,h,O,P,p,q,r,Q,s,t,c,R,S,u int32
var i,T,v,j,f,w,x,k,y,z,A,B,g,C,D,l int32
var U,V,E,d,F,G,W,H,I,J,n,K,L,e int32
o=0
N=m.G0
b=N-32
m.G0=b
h= *_i32(a,uint32(l0)+68)
if h!=0{goto f
}
g: *_i32(a,uint32(l2))=0
e=o
a:m.G0=b+32
return e
b:p=33
q=12
r=int32(uint32(h+p)>>(uint(q)%32))
Q= *_i32(a,uint32(l0)+100)
s=int32(uint32(Q+p)>>(uint(q)%32))
if uint32(r)<uint32(s){n=o
goto c
}
t=l1*383&8191
c=r
h:R= *_i32(a,uint32(l0)+24)
if c<R{goto i
}
j:i=Fn23190(m,l0,c,b+24)
a=m.M
T=m.ExcPending
if T!=0{goto d
}
v= *_i32(a,uint32(b)+24)
if v==0{goto k
}
j=i
f=v
l:if c==0{goto m
}
x=f
k=c<<12-34
n: *_i32(a,uint32(b)+28)=k
if j!=0{e=j
goto a
}
y=f+16384
z=int32(*_u16(a,uint32(y+t<<1)))
if z!=0{goto o
}
p:if s<c{c=c-1
goto h
}
n=0
c: *_i32(a,uint32(l2))=n
e=0
goto a
f:O=int32(*_u16(a,uint32(l0)+40))
if O!=0{goto b
}
P=int32(*_u8(a,uint32(l0)+50))
if P!=0{goto b
}
goto g
k:K=1
if uint32(i)<=uint32(K){goto q
}
L=i
r:e=L
goto a
i:S= *_i32(a,uint32(l0)+32)
u= *_i32(a,uint32(S+c<<2))
if u!=0{j=0
f=u
goto l
}
goto j
d:return 0
m:w=f+136
*_i32(a,uint32(b)+24)=w
x=w
k=0
goto n
o:A=z
B= -8193
g=0
C=t
s:D=A&65535
l=k+D
if uint32(h)<uint32(l){d=g
goto e
}
U= *_i32(a,uint32(l0)+100)
if uint32(l)<uint32(U){d=g
goto e
}
V= *_i32(a,uint32(x+(D-1)&4095<<2))
if V==l1{goto t
}
E=g
u:d=E
e:F=B+1
if F==0{goto v
}
H=1
I=(C+H)&8191
J=int32(*_u16(a,uint32(y+I<<(uint(H)%32))))
if J!=0{A=J
B=F
g=d
C=I
goto s
}
if d!=0{n=d
goto c
}
goto p
t:E=l
goto u
v: *_i32(a,uint32(l2))=0
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=71118
*_i32(a,uint32(b))=8713303
G=11
Fn22847(m,G,9158234,b)
a=m.M
W=m.ExcPending
if W!=0{goto d
}
e=G
goto a
q:L=K
goto r
}
func Fn23233(m*base.Module,l0 int32){a:=m.M
var h,k,l,n,o,e,i,p,b,f,q,r,s,t,u,v int32
var w,x,y,z,g,A,B,C,D,E,F,G,H,I,J,d int32
var K,L,N,O,P,Q,R,S,T,U,V,W,j,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai int32
var c int64
_,_,_,_,_,_,_,_=u,w,E,G,R,T,ac,ae
h=0
k=m.G0
l=m.G4
if k-l<65536{goto b
}
n=m.G0
m.G0=n-32
if l0!=0{goto c
}
d:ai=m.G0
m.G0=ai+32
return
b:base.Wasm_trap_unreachable()
for{}
c:o= *_i32(a,uint32(l0))
if 0<o{goto e
}
f:Y= *(*int32)(unsafe.Add(a,_consts[149]))
if Y!=0{goto g
}
h:ag= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[ag].(func(*base.Module,int32))(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto d
e:e=h
i=h
i:p= *_i32(a,uint32(l0)+12)
b=p+e
f= *_i32(a,uint32(b+28))
if f!=0{goto j
}
k:g= *_i32(a,uint32(b+36))
if g!=0{goto l
}
m:d= *_i32(a,uint32(b+48))
if d!=0{goto n
}
o:c=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
j=i+1
X= *_i32(a,uint32(l0))
if j<X{e=e+56
i=j
goto i
}
goto f
j:q= *(*int32)(unsafe.Add(a,_consts[149]))
if q!=0{goto p
}
q:y= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[y].(func(*base.Module,int32))(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto k
p:r= *(*int32)(unsafe.Add(a,_consts[156]))
s=m.T0[r].(func(*base.Module,int32)int32)(m,f)
a=m.M
t=m.ExcPending
if t==0{u=28166848
v= *(*int32)(unsafe.Add(a,_consts[154]))
*(*int32)(unsafe.Add(a,_consts[154]))=v-s
w=28166884
x= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=x-1
goto q
}
a:return
l:A= *(*int32)(unsafe.Add(a,_consts[149]))
if A!=0{goto r
}
s:I= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[I].(func(*base.Module,int32))(m,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto m
r:B= *(*int32)(unsafe.Add(a,_consts[156]))
C=m.T0[B].(func(*base.Module,int32)int32)(m,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=28166848
F= *(*int32)(unsafe.Add(a,_consts[154]))
*(*int32)(unsafe.Add(a,_consts[154]))=F-C
G=28166884
H= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=H-1
goto s
n:K= *_i32(a,uint32(d)+4)
Fn23233(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[149]))
if N!=0{goto t
}
u:V= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[V].(func(*base.Module,int32))(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto o
t:O= *(*int32)(unsafe.Add(a,_consts[156]))
P=m.T0[O].(func(*base.Module,int32)int32)(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=28166848
S= *(*int32)(unsafe.Add(a,_consts[154]))
*(*int32)(unsafe.Add(a,_consts[154]))=S-P
T=28166884
U= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=U-1
goto u
g:Z= *(*int32)(unsafe.Add(a,_consts[156]))
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=28166848
ad= *(*int32)(unsafe.Add(a,_consts[154]))
*(*int32)(unsafe.Add(a,_consts[154]))=ad-aa
ae=28166884
af= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=af-1
goto h
}
func Fn23523(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,D,j,E,t,F,b,k,i,u,v,w,x,d,G,H int32
var I,J,l,e,y,K,L,z,A,B,f,c,N,O,P,Q int32
var g,R,S,T,n,U,V,W,X,o,p,q,Y,r,C,Z int32
var h int32
s=0
D=m.G0
j=D-16
m.G0=j
if l2==s{h=l1
goto a
}
if l1!=0{goto f
}
t=0
g:F= *_i32(a,uint32(l2))
if F<=0{h=l1
goto a
}
b=l1
k=s
h:i= *_i32(a,uint32(l0))
u=k<<4
v=l2+8+u
w= *_i32(a,uint32(v))
if w!=0{goto i
}
J=int32(*_u8(a,uint32(i)+87))
if J!=0{h=b
goto a
}
if l3!=0{goto j
}
g=0
d:if b==0{goto k
}
n= *_i32(a,uint32(b))
U= *_i32(a,uint32(b)+4)
if n<U{goto l
}
V= *_i32(a,uint32(l0))
W=Fn23509(m,V,b,g)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
o=W
m:if o!=0{q=o
goto e
}
r=0
n:C=k+1
Z= *_i32(a,uint32(l2))
if C<Z{b=r
k=C
goto h
}
h=r
a:m.G0=j+16
return h
f:E= *_i32(a,uint32(l1))
t=E
goto g
b:N=Fn23570(m,c,j+12,0)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
if N==0{g=f
goto d
}
P=122
*_u8(a,uint32(c))=uint8(P)
*_i32(a,uint32(c)+8)=0
Q= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=Q& -805308417
g=f
goto d
j:B=0
f=B
c=B
goto b
o:if l3==0{g=d
goto d
}
l=0
if d==l{goto p
}
e=d
q:y= *_i32(a,uint32(e)+4)
if y&532480==0{goto r
}
if y&524288!=0{goto s
}
L=int32(*_u8(a,uint32(e)))
if L!=114{goto t
}
z=e+12
u:A= *_i32(a,uint32(z))
if A!=0{e=A
goto q
}
f=d
c=l
goto b
i:x=0
d=Fn23499(m,i,w,x,x)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
H=int32(*_u8(a,uint32(i)+87))
if H==0{goto o
}
if d==0{h=b
goto a
}
Fn22853(m,i,d)
a=m.M
I=m.ExcPending
if I==0{h=b
goto a
}
c:return 0
p:f=0
c=l
goto b
r:f=d
c=e
goto b
s:K= *_i32(a,uint32(e)+20)
z=K+8
goto u
t:f=d
c=e
goto b
e:Y=int32(*_u8(a,uint32(v)+8))
*_u8(a,uint32(q+t<<4+u+16))=uint8(Y)
r=q
goto n
l: *_i32(a,uint32(b))=n+1
p=b+n<<4
*_i32(a,uint32(p+20))=0
*_i64(a,uint32(p+12))=0
*_i32(a,uint32(p+8))=g
q=b
goto e
k:R= *_i32(a,uint32(l0))
S=Fn23443(m,R,g)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
o=S
goto m
}
func Fn23577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,d,c,s,F,i,t,u,G,v,w,H,I,J,x,y int32
var b,K,z,A,f,j,L,k,N,O,P,Q,h,B,l,R int32
var n,S,o,p,T,q,g,r,U,V,W,X,Y int32
var e,C,D int64
_=W
E=m.G0
d=E-32
m.G0=d
c= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l1)+60)
if s==0{goto e
}
F= *_i32(a,uint32(c)+16)
i=F+12
t= -1
f:u=t+1
G= *_i32(a,uint32(i))
if s!=G{i=i+16
t=u
goto f
}
v=u
g:if l2==0{goto h
}
w=0
H=Fn23499(m,c,l2,w,w)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0))
x=H
y=J
i:b=Fn22872(m,y,56)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if b!=0{goto j
}
k:g=0
r=Fn23434(m,l0,g,b,x,g,g,g,131072,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
D=0
*_i64(a,uint32(d)+12)=D
*_i32(a,uint32(d)+8)=l3
V=10
*_u8(a,uint32(d)+4)=uint8(V)
*_i64(a,uint32(d)+20)=D
W=Fn23430(m,l0,r,d+4)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if r!=0{goto l
}
b:m.G0=d+32
return
e:v= -32768
goto g
h:x=0
y=c
goto i
a:return
j:e=0
*_i64(a,uint32(b+48))=e
z=b+24
*_i64(a,uint32(z))=e
*_i64(a,uint32(b))=4294967297
*_i64(a,uint32(b+40))=e
*_i64(a,uint32(b+32))=e
*_i64(a,uint32(b+16))=e
A=b+8
*_i64(a,uint32(A))=e
f=0
*_i32(a,uint32(b+52))=f
*_i32(a,uint32(z))= -1
j= *_i32(a,uint32(l1))
if j==f{l=f
goto c
}
L=Fn37997(m,j)
a=m.M
k=L+1
C=base.I64_extend_i32_u(k)
if c!=0{goto m
}
P=Fn22859(m,C)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
h=P
n:B=0
if h==B{l=B
goto c
}
if k!=0{goto o
}
p:l=h
c: *_i32(a,uint32(A))=l
R= *_i32(a,uint32(c)+16)
n= *_i32(a,uint32(R+v<<4))
if n==0{q=f
goto d
}
S=Fn37997(m,n)
a=m.M
o=S+1
p=Fn22872(m,c,base.I64_extend_i32_u(o))
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if p==0{q=f
goto d
}
if o!=0{goto q
}
r:q=p
d: *_i32(a,uint32(b+52))=q
goto k
m:N=Fn22872(m,c,C)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
h=N
goto n
o:base.MemoryCopy(m,h,j,k)
goto p
q:base.MemoryCopy(m,p,n,o)
goto r
l:Fn23322(m,c,r,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
goto b
}
func Fn23932(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,d,n,v,w,p,g,x,y,z,A,q,B,C,D int32
var r,E,F,G,h,s,H,I,J,K,t,L,N,O,f,P int32
var Q,R,S,T,U,V,W,j,X,Y,Z int32
var aa,ab,k,e,i,o,c int64
var u float64
_,_,_=A,C,F
l=m.G0
b=l+ -64
m.G0=b
if l1==2{goto g
}
h=1
h:s= *_i32(a,uint32(l2))
H=int32(*_u16(a,uint32(s)+16))
I=int32(*_u8(a,uint32(H&63)+uint32(_consts[162])))
switch I-4{case 0:goto i
case 1:goto c
default:}
j:i=0
if h&3==0{c=i
goto b
}
O= *_i32(a,uint32(l2))
f=Fn23915(m,l0,O,2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if f!=0{goto k
}
Fn22993(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=i
b:j= *_i32(a,uint32(l0))
X=int32(*_u8(a,uint32(j)+17))
if X&144!=0{goto l
}
Z=4
*_u16(a,uint32(j)+16)=uint16(Z)
*_i64(a,uint32(j))=c
c:m.G0=b- -64
return
g:d= *_i32(a,uint32(l2)+4)
n=int32(*_u16(a,uint32(d)+16))
if n&36!=0{goto m
}
if n&8!=0{goto n
}
if n&18==0{goto d
}
v= *_i32(a,uint32(d)+8)
if v==0{goto d
}
w=m.G0
p=16
g=w-p
m.G0=g
*_i64(a,uint32(g)+8)=0
x= *_i32(a,uint32(d)+8)
y= *_i32(a,uint32(d)+12)
z=int32(*_u8(a,uint32(d)+18))
A=Fn23037(m,x,g+8,y,z)
a=m.M
ab= *_i64(a,uint32(g)+8)
m.G0=g+p
k=ab
e:if uint64(k-1)<15{goto o
}
q=1
*_i32(a,uint32(l0)+20)=q
B= *_i32(a,uint32(l0))
C=Fn22917(m,B,9387991,-1,q,-1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
o:h=base.I32_wrap_i64(k)
goto h
d:r=1
*_i32(a,uint32(l0)+20)=r
E= *_i32(a,uint32(l0))
F=Fn22917(m,E,9387991,-1,r,-1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
m:aa= *_i64(a,uint32(d))
k=aa
goto e
n:u= *_f64(a,uint32(d))
if base.F64_gt(base.F64_abs(u),float64(9.223372036854775e+18))!=0{goto d
}
k=base.I64_trunc_sat_f64_s(u)
goto e
a:return
i:e=0
*_i64(a,uint32(b)+56)=e
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
J=Fn23374(m,s,l+-56)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto j
}
if h&4!=0{goto p
}
if h&8==0{goto q
}
t=0
L= *_i32(a,uint32(b)+12)
N=Fn23386(m,l+-56,t,L,1)
a=m.M
c=base.I64_extend_i32_u(base.B2i32(N==t))
goto b
p:c=1
goto b
q:c=0
goto b
k:Q=int32(*_u8(a,uint32(f)+35))
if Q!=0{goto r
}
T=int32(*_u8(a,uint32(f)+34))
if T!=0{o=i
goto f
}
if h&2==0{goto s
}
t:o=1
f:Fn23411(m,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=o
goto b
r:Fn22993(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn23411(m,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=i
goto b
s:U=int32(*_u8(a,uint32(f)+37))
if U!=0{o=i
goto f
}
goto t
l:Fn22916(m,j,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
goto c
}
func Fn24067(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var u,G,H,I,J,K,L,l,v,N,O,w,P,n,b,x int32
var y,z,A,B,c,d,f,o,Q,C,p,D,q,R,r,i int32
var j,k,s,E,S,T,F,U,e,V,W,g,X,t,Y,h int32
var Z int32
u=0
G=m.G0
H=m.G4
if G-H<65536{goto e
}
I=m.G0
m.G0=I-32
J= *_i32(a,uint32(l0)+8)
if J!=0{goto a
}
K= *_i32(a,uint32(l1))
switch K-4{case 0,5:goto f
default:}
L= *_i32(a,uint32(l1)+36)
if L<=0{goto a
}
l=l1+40
v=u
g:N= *_i32(a,uint32(l))
Fn24067(m,l0,N,l2,l3)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
w=v+1
P= *_i32(a,uint32(l1)+36)
if w<P{l=l+4
v=w
goto g
}
a:Z=m.G0
m.G0=Z+32
return
e:base.Wasm_trap_unreachable()
for{}
f:n= *_i32(a,uint32(l1)+32)
b= *_i32(a,uint32(n)+4)
if b!=0{goto h
}
S= *_i32(a,uint32(l3))
if S!=0{goto i
}
if l2==0{goto j
}
T= *_i32(a,uint32(l2))
F=2
U=base.I32_div_s(T+F,F)
e=U<<3
V=Fn22857(m)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
if V==0{goto k
}
l:if e==0{goto m
}
*_i32(a,uint32(l0)+8)=7
h=0
b: *_i32(a,uint32(n)+4)=h
goto a
c:return
h:x=0
y= *_i32(a,uint32(b))
if y<=x{goto n
}
z=4
A=b+z
B=0
c=B
d=B
f=x
o=y
o:Q= *_i32(a,uint32(l2))
if c<Q{goto p
}
s=d
q: *_i32(a,uint32(b))=s
if s!=0{goto a
}
r:E=0
*_i32(a,uint32(l1)+16)=E
*_i32(a,uint32(l1))=E
goto a
n: *_i32(a,uint32(b))=0
goto r
p:C=2
p= *_i32(a,uint32(A+f<<(uint(C)%32)))
D= *_i32(a,uint32(l2+z+c<<(uint(C)%32)))
if p==D{goto s
}
if D<p{goto t
}
r=c
i=d
j=f+1
k=o
d:if j<k{c=r
d=i
f=j
o=k
goto o
}
s=i
goto q
s: *_i32(a,uint32(A+d<<2))=p
q=1
R= *_i32(a,uint32(b))
r=c+q
i=d+q
j=f+q
k=R
goto d
t:r=c+1
i=d
j=f
k=o
goto d
i: *_i32(a,uint32(n)+4)=l2
*_i32(a,uint32(l3))=0
goto a
j:h=u
goto b
u:t=0
Y=base.B2i32(e==t)
if Y==t{goto v
}
w:if e==t{h=g
goto b
}
base.MemoryCopy(m,g,l2,e)
h=g
goto b
k:g=Fn22859(m,base.I64_extend_i32_u(e))
a=m.M
X=m.ExcPending
if X!=0{goto c
}
if g!=0{goto u
}
goto l
m:h=0
goto b
v:base.MemoryFill(m,g,int32(0),e)
goto w
}
func Fn24088(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var av,aw,ax,q,g,b,G,ay,H,w,az,r,h,I,x,J int32
var K,L,N,aA,aB,i,aC,aD,O,aE,j,P,aF,s,Q,R int32
var aG,S,c,T,U,d,y,V,W,X,z,Y,k,Z,t,aa int32
var A,ab,ac,B,u,ad,ae,af,ag,ah,ai,aH,aj,e,C,aI int32
var aJ,ak,aK,aL,aM,D,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var al,aX,aY,f,E,l,am,aZ,n,an,a0,ao,o,ap,F,aq int32
var ar,as,at,a1,a2,p,a3,a4,au,a5,a6,a7 int32
var a8,a9,v,ba,bb,bc,bd int64
_,_=aR,aT
av=m.G0
aw=m.G4
if av-aw<65536{goto g
}
ax=m.G0
q=ax-16
m.G0=q
g=l1+l2<<5
b=g+8
G= *_i32(a,uint32(g+12))
ay= *_i32(a,uint32(g+20))
if G<=ay{goto h
}
*_i32(a,uint32(b)+4)=0
H= *_i32(a,uint32(b))
w= *_i32(a,uint32(H))
az=m.G0
r=az-16
m.G0=r
*_i32(a,uint32(b)+4)=1
h= *_i32(a,uint32(H))
I=int32(*_i8(a,uint32(h)+1))
x=I&255
if 0<=I{goto i
}
J=int32(*_i8(a,uint32(h)+2))
K=J&255
if 0<=J{goto j
}
L=int32(*_i8(a,uint32(h)+3))
if 0<=L{goto k
}
N=1
aA=Fn24086(m,h+N,r+8)
a=m.M
aB= *_i32(a,uint32(r)+8)
*_i32(a,uint32(b)+16)=aB&2147483647
i=aA+N
d: *_i32(a,uint32(b)+4)=i
aC=Fn24086(m,i+h,g+32)
a=m.M
aD= *_i32(a,uint32(b)+4)
O=aC+aD
*_i32(a,uint32(b)+12)=O
*_i32(a,uint32(b)+4)=O
m.G0=r+16
aE= *_i32(a,uint32(b)+4)
j=aE
l:P=j+w
aF=int32(*_u8(a,uint32(P)))
if aF!=0{goto m
}
s=0
n:Q=1
R=s+Q
aG=int32(*_u8(a,uint32(s+(j+w)+Q)))
if aG==0{s=R
goto n
}
S=R+j
c=S+w
T=S
U=s+2
o:d=q+8
y=int32(*_i8(a,uint32(c)))
if 0<=y{goto p
}
V=255
W=y&V
X=int32(*_i8(a,uint32(c)+1))
z=X&V
if 0<=X{goto q
}
Y=int32(*_i8(a,uint32(c)+2))
k=(Y&127|W<<14)&2080895
if 0<=Y{goto r
}
Z=int32(*_i8(a,uint32(c)+3))
t=(z<<14|Z&127)&2080895
if 0<=Z{goto s
}
aa=int32(*_u8(a,uint32(c)+4))
A=aa|k<<14
ab=base.I32_extend8_s(aa)
if 0<=ab{goto t
}
ac=int32(*_i8(a,uint32(c)+5))
B=ac&255|t<<14
u=t|k<<7
if 0<=ac{goto u
}
ad=int32(*_i8(a,uint32(c)+6))
ae=ad&255|A<<14
if 0<=ad{goto v
}
ag=int32(*_i8(a,uint32(c)+7))
ah=ag&255|B<<14
ai=ae&2080895
if 0<=ag{goto w
}
aH=int32(*_u8(a,uint32(c)+8))
aj=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(ah<<8&532709120|(aH|ai<<(uint(aj)%32)))|base.I64_extend_i32_u(int32(uint32(ab)>>3)&aj|u<<4)<<32
e=9
a:C=e+T
if C<G{goto x
}
aJ= *_i32(a,uint32(b)+8)
if aJ==0{goto b
}
y:ak=l2+1
aK= *_i32(a,uint32(l1))
if aK<=ak{goto b
}
Fn24088(m,l0,l1,ak)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
aM= *_i32(a,uint32(b)+40)
if aM!=0{goto b
}
D= *_i32(a,uint32(b))
if D!=0{goto z
}
A:v=0
*_i64(a,uint32(b)+24)=v
*_i64(a,uint32(b)+16)=v
*_i64(a,uint32(b)+8)=v
*_i64(a,uint32(b))=v
ba=int64(*_i32(a,uint32(b)+48))
bb=int64(*_u32(a,uint32(l1)+4))
al=Fn24094(m,l0,ba+(base.I64_extend_i32_s(l2)<<31+bb<<37)+68719476736)
a=m.M
aX=m.ExcPending
if aX!=0{goto c
}
*_i32(a,uint32(b))=al
if al==0{goto b
}
B:aY=m.G0
f=aY-16
m.G0=f
E= *_i32(a,uint32(b))
l= *_i32(a,uint32(b)+4)
if l!=0{goto C
}
*_i32(a,uint32(b)+4)=1
o= *_i32(a,uint32(E))
ap=int32(*_i8(a,uint32(o)+1))
F=ap&255
if 0<=ap{goto D
}
aq=int32(*_i8(a,uint32(o)+2))
ar=aq&255
if 0<=aq{goto E
}
as=int32(*_i8(a,uint32(o)+3))
if 0<=as{goto F
}
at=1
a1=Fn24086(m,o+at,f+8)
a=m.M
a2= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+16)=a2&2147483647
p=a1+at
e: *_i32(a,uint32(b)+4)=p
a3=Fn24086(m,p+o,g+32)
a=m.M
a4= *_i32(a,uint32(b)+4)
au=a3+a4
*_i32(a,uint32(b)+12)=au
*_i32(a,uint32(b)+4)=au
f:a7= *_i32(a,uint32(b)+8)
m.G0=f+16
if a7==0{goto B
}
*_i32(a,uint32(b)+8)=0
b:m.G0=q+16
return
g:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(b)+8)=1
goto y
i: *_i32(a,uint32(b)+16)=x
i=2
goto d
j: *_i32(a,uint32(b)+16)=x<<7&16256|K
i=3
goto d
k: *_i32(a,uint32(b)+16)=K<<7&16256|x<<14&2080768|L
i=4
goto d
m:c=P
T=j
U=1
goto o
p: *_i64(a,uint32(d))=base.I64_extend_i32_u(y)&255
e=1
goto a
q: *_i64(a,uint32(d))=base.I64_extend_i32_u(W<<7&16256|z)
e=2
goto a
r: *_i64(a,uint32(d))=base.I64_extend_i32_u(k|z<<7&16256)
e=3
goto a
s: *_i64(a,uint32(d))=base.I64_extend_i32_u(t|k<<7)
e=4
goto a
t: *_i64(a,uint32(d))=base.I64_extend_i32_u(A|t<<7)|base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
e=5
goto a
u: *_i64(a,uint32(d))=base.I64_extend_i32_u(B|A<<7&266354560)|base.I64_extend_i32_u(int32(uint32(u)>>18))<<32
e=6
goto a
v:af=7
*_i64(a,uint32(d))=base.I64_extend_i32_u(ae&-266354561|B<<(uint(af)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(u)>>11))<<32
e=af
goto a
w: *_i64(a,uint32(d))=base.I64_extend_i32_u(ah&-266354561|ai<<7)|base.I64_extend_i32_u(int32(uint32(u)>>4))<<32
e=8
goto a
x: *_i32(a,uint32(b)+4)=C
aI= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aI+U
a8= *_i64(a,uint32(b)+24)
a9= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+24)=a8+a9
j=C
goto l
c:return
z:aN= *(*int32)(unsafe.Add(a,_consts[149]))
if aN!=0{goto G
}
H:aV= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[aV].(func(*base.Module,int32))(m,D)
a=m.M
aW=m.ExcPending
if aW!=0{goto c
}
goto A
G:aO= *(*int32)(unsafe.Add(a,_consts[156]))
aP=m.T0[aO].(func(*base.Module,int32)int32)(m,D)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
aR=28166848
aS= *(*int32)(unsafe.Add(a,_consts[154]))
*(*int32)(unsafe.Add(a,_consts[154]))=aS-aP
aT=28166884
aU= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=aU-1
goto H
I:a5= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=a5+n+1
a6=Fn24086(m,an,f+8)
a=m.M
bc= *_i64(a,uint32(b)+24)
bd= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+24)=bc+bd
*_i32(a,uint32(b)+4)=a6+l+n
goto f
C:am= *_i32(a,uint32(E)+4)
if l<am{goto J
}
K: *_i32(a,uint32(b)+8)=1
goto f
J:aZ= *_i32(a,uint32(E))
n=0
L:an=n+(aZ+l)
a0=int32(*_u8(a,uint32(an)))
if a0!=0{goto I
}
ao=n+1
if l-am+ao!=0{n=ao
goto L
}
goto K
D: *_i32(a,uint32(b)+16)=F
p=2
goto e
E: *_i32(a,uint32(b)+16)=F<<7&16256|ar
p=3
goto e
F: *_i32(a,uint32(b)+16)=ar<<7&16256|F<<14&2080768|as
p=4
goto e
}
func Fn24112(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var t,D,E,F,u,G,H,I,d,b,v,f,g,i,j,k int32
var J,e,l,K,w,L,c,n,N,O,P,x,o,Q,R,S int32
var T,p,y,z,U,V,W,A,X int32
var h,q,Y,Z,aa,B,C,r,s,ab int64
_=K
t=0
D=m.G0
E=m.G4
if D-E<65536{goto f
}
F=m.G0
u=F-16
m.G0=u
G= *_i32(a,uint32(l2)+12)
if 0<G{goto g
}
h:A= *_i32(a,uint32(l1)+40)
if A!=0{goto i
}
b:m.G0=u+16
return
f:base.Wasm_trap_unreachable()
for{}
g:h= *_i64(a,uint32(l2))
q= *_i64(a,uint32(l1)+8)
if q<h{r=q
s=h
goto c
}
H= *_i32(a,uint32(l1)+32)
if H<=0{r=q
s=h
goto c
}
I= *_i32(a,uint32(l0)+44)
if I==0{goto j
}
B=h
k:C=0
*_i64(a,uint32(l1)+8)=C
r=C
s=B
c:V= *_i32(a,uint32(l1)+4)
m.T0[V].(func(*base.Module,int32,int64,int32,int32))(m,l0,s-r,l2,l1+28)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
ab= *_i64(a,uint32(l2))
*_i64(a,uint32(l1)+8)=ab
goto h
j:d=l1+28
b= *_i32(a,uint32(l1)+16)
v=b*12
f=1
g=b
i=4
j=t
k=t
l:J= *_i32(a,uint32(l1)+32)
if J!=0{goto m
}
n:aa= *_i64(a,uint32(l2))
B=aa
goto k
m:e=b*k
l=e+b
K=base.B2i32(b<=0)
if b<=0{o=e
goto d
}
if f<g{goto o
}
w=f
p:L= *_i32(a,uint32(l1)+20)
c=L+j
n=e
q:N= *_i32(a,uint32(c+4))
if N==0{goto r
}
x=n+1
if x<l{c=c+12
n=x
goto q
}
o=w
d:if o!=l{goto e
}
Q= *_i32(a,uint32(l1)+20)
R= *_i32(a,uint32(l1))
m.T0[R].(func(*base.Module,int32,int32,int32,int32))(m,l0,d,b,Q+e*12)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if b<=0{goto e
}
T= *_i32(a,uint32(l1)+20)
p=T+i
y=e
s: *_i32(a,uint32(p))=0
z=y+1
if z<l{p=p+12
y=z
goto s
}
e:U= *_i32(a,uint32(l0)+44)
if U==0{f=b+f
g=b+g
i=i+v
j=j+v
k=k+1
goto l
}
goto n
o:w=g
goto p
r:O= *_i32(a,uint32(d)+8)
P= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+8)=P
Y= *_i64(a,uint32(d))
Z= *_i64(a,uint32(c))
*_i64(a,uint32(d))=Z
*_i64(a,uint32(c))=Y
*_i32(a,uint32(c)+8)=O
*_i32(a,uint32(l1)+32)=0
o=n
goto d
a:return
i:Fn24139(m,l0,A,l2,l3,l4)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
goto b
}
func Fn24473(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,b,d,e,l,L,N,p,O,q,P,Q,R,r,s,g int32
var t,S,T,u,v,w,U,x,V,h,W,X,n,Y,Z,y int32
var i,o,aa,z,A,ab,ac,f,ad,j,ae,af,B,ag,ah,ai int32
var C,D,k,E,aj,ak,F,G,H,al,am,an,ao,ap,I,aq int32
var ar,as,at,au,av,J,aw,c int32
K=m.G0
b=K-32
m.G0=b
d= *_i32(a,uint32(l0)+8)
e=d+8
l= *_i32(a,uint32(e))
if l==0{goto h
}
L= *_i32(a,uint32(l)+8)
N= *_i32(a,uint32(l)+12)
p=base.B2i32(uint32(N)<=uint32(L))
i:if p==0{goto j
}
k:h=d+80
l:W=int32(*_u8(a,uint32(d)+172))
if W&1!=0{goto m
}
X=int32(*_u8(a,uint32(d)+160))
if X&2!=0{goto n
}
n= *_i32(a,uint32(e))
if n==0{goto o
}
Y= *_i32(a,uint32(n)+8)
Z= *_i32(a,uint32(n)+12)
y=base.B2i32(uint32(Z)<=uint32(Y))
p:if y==0{goto q
}
i=0
o= *_i32(a,uint32(h)+4)
if o==i{f=i
goto c
}
aa= *_i32(a,uint32(h)+8)
if aa!=0{f=i
goto c
}
z= *_i32(a,uint32(h)+16)
A= *_i32(a,uint32(h)+20)
if uint32(z)<uint32(A){f=i
goto c
}
if uint32(A)<uint32(z){f=1
goto c
}
ab= *_i32(a,uint32(o)+12)
ac= *_i32(a,uint32(o)+4)
f=base.B2i32(uint32(ac)<=uint32(ab))
c:if f!=0{goto r
}
ad= *_i32(a,uint32(l0)+4)
j=Fn24304(m,ad,l1,e,0,b+28)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if l1==0{goto d
}
af=int32(*_u8(a,uint32(l1)+1075))
if af&64==0{goto d
}
B= *_i32(a,uint32(l1)+2064)
if B!=0{goto s
}
t:ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+8)
if ai<=0{goto d
}
C=0
D= *_i32(a,uint32(e))
if D==C{goto u
}
k=D
E=C
v:aj= *_i32(a,uint32(k)+12)
ak= *_i32(a,uint32(k)+8)
F=aj+E-ak
G= *_i32(a,uint32(k))
if G!=0{k=G
E=F
goto v
}
H=F
w: *_i32(a,uint32(b))=H
*_i32(a,uint32(b)+4)=j
al= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+8)=al
Fn24491(m,l1,l0,8441064,b)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
d:if j!=0{goto x
}
ao= *_i32(a,uint32(b)+28)
if ao==0{goto y
}
J=Fn24482(m,l0,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if J==0{goto l
}
c=J
a:m.G0=b+32
return c
h:p=1
goto i
j:if l1==0{goto e
}
O=int32(*_u8(a,uint32(l1)+1075))
if O&64==0{goto e
}
q= *_i32(a,uint32(l1)+2064)
if q!=0{goto z
}
A:Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+8)
if R<=0{goto e
}
r=0
s= *_i32(a,uint32(e))
if s==r{goto B
}
g=s
t=r
C:S= *_i32(a,uint32(g)+12)
T= *_i32(a,uint32(g)+8)
u=S+t-T
v= *_i32(a,uint32(g))
if v!=0{g=v
t=u
goto C
}
w=u
D: *_i32(a,uint32(b)+16)=w
Fn24491(m,l1,l0,8670440,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
e:x=Fn24482(m,l0,l1)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if x!=0{c=x
goto a
}
goto k
z:P= *_i32(a,uint32(q)+4)
if P<=0{goto e
}
goto A
B:w=0
goto D
b:return 0
m:c=0
goto a
n:c=0
goto a
o:y=1
goto p
q:c=0
goto a
r:c=0
goto a
s:ag= *_i32(a,uint32(B)+4)
if ag<=0{goto d
}
goto t
u:H=0
goto w
x:if j==81{c=0
goto a
}
Fn24486(m,l1,9144735,0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
c=j
goto a
y:if l1==0{goto f
}
ap=int32(*_u8(a,uint32(l1)+1075))
if ap&64==0{goto f
}
I= *_i32(a,uint32(l1)+2064)
if I!=0{goto E
}
g:ar= *_i32(a,uint32(l0))
as= *_i32(a,uint32(ar)+8)
if as<=0{goto f
}
Fn24491(m,l1,l0,8723906,0)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
f:au=int32(*_u8(a,uint32(d)+172))
av=au|1
*_u8(a,uint32(d)+172)=uint8(av)
c=0
goto a
E:aq= *_i32(a,uint32(I)+4)
if aq<=0{goto f
}
goto g
goto g
}
func Fn24795(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,c,n,o,g,S,p,q,r,s,T,U,d,t,h,V int32
var b,W,u,X,Y,Z,aa,v,ab,w,ac,x,ad,y,i,ae int32
var af,z,A,ag,ah,j,B,ai,C,D,E,F,G,H,e,I int32
var J,k,K,aj,ak,L,al,N,f int32
var O,l,P,am,Q int64
R=m.G0
c=R-16
m.G0=c
n=2
o= *_i32(a,uint32(l0))
if o==0{f=n
goto a
}
g= *_i32(a,uint32(l0)+16)
if g==0{goto g
}
h:p=1
q=g+p
r= *_i32(a,uint32(l0)+8)
if g!=r{goto i
}
s=0
j:T= *_i32(a,uint32(l0)+12)
U= *_i32(a,uint32(l0)+4)
if T==U{goto k
}
d=q
l:t= *_i32(a,uint32(l0)+24)
if t!=0{goto m
}
h=0
n:V= *(*int32)(unsafe.Add(a,_consts[163]))
b=m.T0[V].(func(*base.Module,int32,int32)int32)(m,p,d+r+h+24)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
if b==0{goto o
}
u= *_i32(a,uint32(l0)+40)
X=int32(*_u16(a,uint32(l0)+44))
Y= *_i32(a,uint32(l0))
Z=int32(*_u8(a,uint32(b)+22))
aa=int32(*_u8(a,uint32(l0)+46))
v=Z&-5|aa<<2
*_u8(a,uint32(b)+22)=uint8(v)
ab=int32(*_u8(a,uint32(l0)+47))
w=ab|v&-2
*_u8(a,uint32(b)+22)=uint8(w)
ac=int32(*_u8(a,uint32(l0)+48))
x=1
ad=w&253|ac<<(uint(x)%32)
*_u8(a,uint32(b)+22)=uint8(ad)
*_i32(a,uint32(b)+12)=x
y=b+23
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b))=Y
*_u16(a,uint32(b)+20)=uint16(X)
*_i32(a,uint32(b)+16)=u
i= *_i32(a,uint32(l0)+8)
if i==0{goto d
}
if i==0{goto d
}
ae= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,y,ae,i)
d:if d==0{goto e
}
af= *_i32(a,uint32(l0)+8)
z=b+af+24
*_i32(a,uint32(b)+4)=z
A= *_i32(a,uint32(l0)+16)
if A==0{goto e
}
ag= *_i32(a,uint32(l0)+12)
base.MemoryCopy(m,z,ag,A)
e:if h==0{goto b
}
ah= *_i32(a,uint32(l0)+8)
j=b+ah+d+24
*_i32(a,uint32(b)+8)=j
B= *_i32(a,uint32(l0)+24)
if B!=0{goto p
}
q:if u!=0{goto b
}
*_i32(a,uint32(c)+12)=j
C=c+12
O=0
*_i64(a,uint32(c))=O
D=8
E= *_i32(a,uint32(C))
F=int32(*_u8(a,uint32(E)))
if uint32((F-58)&255)<246{k=D
goto f
}
G=int32(*_u8(a,uint32(F)+uint32(_consts[164])))
if G==0{k=D
goto f
}
H=G
e=E+1
l=O
r:P=base.I64_extend_i32_u(H)&15
am=base.I64_div_s(4294967295-P,int64(10))
if am<l{goto s
}
Q=l*10+P
I=int32(*_u8(a,uint32(e)))
if uint32((I-58)&255)<246{goto t
}
J=int32(*_u8(a,uint32(I)+uint32(_consts[164])))
if J!=0{H=J
e=e+1
l=Q
goto r
}
t: *_i32(a,uint32(C))=e
*_i64(a,uint32(c))=Q
k=0
f:K=k
u:if K==0{goto v
}
ak= *_i32(a,uint32(b)+8)
L=Fn14050(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
if L==0{goto b
}
N=L
w: *_i32(a,uint32(b)+16)=N
b: *_i32(a,uint32(l1))=b
f=0
a:m.G0=c+16
return f
g:S=int32(*_u8(a,uint32(o)+24))
if S&16==0{f=n
goto a
}
goto h
i:s=q
goto j
k:d=s
goto l
m:h=t+1
goto n
c:return 0
o:f=27
goto a
p:ai= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,j,ai,B)
goto q
s:K=7
goto u
v:aj= *_i32(a,uint32(c))
N=aj
goto w
}
func Fn24935(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,b,aM,Z,aa,aN,d,aO,ab,aP,n,aQ,ac,aR,ad,ae int32
var af,ag,ah,ai,D,aS,aT,aj,aU,aV,e,aW,E,F,ak,g int32
var al,f,G,p,o,am,an,ao,aX,ap,h,aq,ar,aY,H,as int32
var I,J,K,L,at,aZ,a0,a1,au,N,O,q,av,P,Q,R int32
var a2,a3,a4,r,aw,i,c,s,ax,a5,a6,a7,j,ay,t,a8 int32
var S,az,a9,aA,ba,bb,bc,bd,k,u,v,T,U,V,aB,be int32
var bf,bg,aC,W,X,w,aD,x,y,z,bh,bi,bj,aE,A,bk int32
var bl,bm,aF,aG,l,bn,aH,aI,aJ,bo,aK,bp,bq,Y,br,aL int32
var bs,bt,bu,B int32
var bv,bw int64
C= *_i32(a,uint32(l0)+16)
b=Fn25192(m,C,8746280)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Z=0
*_u8(a,uint32(l1))=uint8(Z)
aa=2
if b==Z{B=aa
goto d
}
aN=7
*_u8(a,uint32(b)+125)=uint8(aN)
*_i32(a,uint32(b)+76)=16353
*_i32(a,uint32(b)+72)=16354
d=b+100
aO=24603600
ab=0
*_u16(a,uint32(d)+12)=uint16(ab)
*_i64(a,uint32(d)+4)=0
*_i32(a,uint32(d))=aO
*_u16(a,uint32(d)+16)=uint16(ab)
aP=int32(*(*uint16)(unsafe.Add(a,_consts[165])))
*_u16(a,uint32(d)+14)=uint16(aP)
n= *_i32(a,uint32(l0)+304)
aQ=int32(*_u8(a,uint32(d)+18))
ac=1
aR=aQ&248|ac
*_u8(a,uint32(d)+18)=uint8(aR)
if n==ac{goto i
}
ad=3
ae=64
af=n<<2
ag=n<<(uint(ad)%32)&ae|((0-n&1)&ad|af&8)
if n&ae!=0{goto l
}
ah=ag
m:ai=ah|af&16
if ai==0{goto i
}
*_u16(a,uint32(d)+14)=uint16(ai)
i:D=l0+1096
Fn25425(m,D)
a=m.M
*_i32(a,uint32(b))=0
bv= *_i64(a,uint32(D))
*_i64(a,uint32(b)+16)=bv
bw= *_i64(a,uint32(D)+8)
*_i64(a,uint32(b)+24)=bw
aS=int32(*_u8(a,uint32(b)+80))
aT=aS|2
*_u8(a,uint32(b)+80)=uint8(aT)
aj=65536
Fn25391(m,b+32,aj)
a=m.M
Fn25391(m,b+48,aj)
a=m.M
aU=int32(*_u8(a,uint32(b)+80))
aV=aU|1
*_u8(a,uint32(b)+80)=uint8(aV)
e=Fn25192(m,C,8746280)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if e==0{B=aa
goto d
}
E=0
F= *_i32(a,uint32(C)+432)
if F==E{l=E
goto b
}
ak=int32(*_u8(a,uint32(F)))
if ak==0{l=E
goto b
}
g=e+100
al=ak
f=F
n:G=al
p=0
o:o=f+p
am=G&255
if am!=0{goto p
}
an=0
q:if an!=0{goto r
}
ap=G
h=0
s:aq=ap&255
if aq==0{goto j
}
if aq==59{goto j
}
ar=1
aY=int32(*_u8(a,uint32(h+o+ar)))
ap=aY
h=h+ar
goto s
a:return 0
d:return B
l:ah=ag|384
goto m
b:bn=int32(*_u8(a,uint32(e)+125))
if bn!=2{goto t
}
u:if l!=0{B=l
goto d
}
bo= *_i32(a,uint32(l0)+16)
aK=Fn25192(m,bo,8746280)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if aK!=0{goto v
}
w:bq= *_i32(a,uint32(l0)+16)
Y=Fn25192(m,bq,8746280)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if Y==0{goto x
}
aL=0
bs=Fn24830(m,l0,Y,aL,aL)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(Y)+88)
*_u8(a,uint32(l1))=uint8(base.B2i32(bu==0))
B=bs
goto d
y:l=0
goto b
p:an=base.B2i32(am!=61)
goto q
r:ao=1
aX=int32(*_u8(a,uint32(o+ao)))
G=aX
p=p+ao
goto o
z:H=9358912
as=5
if f==0{goto A
}
I=int32(*_u8(a,uint32(f)))
if I==0{goto B
}
J=f+1
K=H
L=as
at=I
C:aZ=int32(*_u8(a,uint32(at)+uint32(_consts[166])))
a0=int32(*_u8(a,uint32(K)))
a1=int32(*_u8(a,uint32(a0)+uint32(_consts[166])))
if aZ!=a1{goto D
}
au=1
N=K+au
O=L-au
q=int32(*_u8(a,uint32(J)))
if q==0{P=N
Q=q
R=O
goto k
}
av=1
if L!=av{J=J+av
K=N
L=O
at=q
goto C
}
P=N
Q=q
R=O
k:if R==0{goto E
}
a2=int32(*_u8(a,uint32(Q)+uint32(_consts[166])))
a3=int32(*_u8(a,uint32(P)))
a4=int32(*_u8(a,uint32(a3)+uint32(_consts[166])))
r=base.B2i32(a2==a4)
f:if r==0{goto F
}
aw=1
i=o+aw
c=h-aw
s=3
if c==0{k=s
goto e
}
ax=int32(*_u8(a,uint32(g)+18))
if ax&1!=0{goto G
}
H:a7=Fn38000(m,i,9511338,c)
a=m.M
if a7!=0{goto I
}
bd=65503
*_u16(a,uint32(g)+14)=uint16(bd)
J:k=0
e:if k!=0{goto K
}
L:bm=int32(*_u8(a,uint32(h+o)))
aF=f+base.B2i32(bm==59)+p+h
aG=int32(*_u8(a,uint32(aF)))
if aG!=0{al=aG
f=aF
goto n
}
goto y
j:goto z
A:r=base.B2i32(f|H==0)&1
goto f
B:P=H
Q=I
R=as
goto k
D:r=0
goto f
E:r=1
goto f
F:l=3
goto b
G:a5=0
*_u16(a,uint32(g)+14)=uint16(a5)
a6=ax&254
*_u8(a,uint32(g)+18)=uint8(a6)
goto H
I:j= -132
ay=9249465
M:t= *_i32(a,uint32(j)+uint32(_consts[167]))
if uint32(c)<uint32(t){goto c
}
a8=Fn25110(m,i,ay,t)
a=m.M
if a8==0{goto c
}
if c==t{goto N
}
S=int32(*_u8(a,uint32(i+t)))
if 229<uint32((S-91)&255){goto c
}
if 245<uint32((S-58)&255){goto c
}
az=S&255
if az==95{goto c
}
if az!=45{k=s
goto e
}
c:a9= *_i32(a,uint32(j)+uint32(_consts[168]))
aA=j+12
if aA!=0{j=aA
ay=a9
goto M
}
k=s
goto e
N:if j==0{k=s
goto e
}
ba=int32(*_u16(a,uint32(g)+14))
bb=int32(*_u16(a,uint32(j)+uint32(_consts[169])))
bc=ba|bb
*_u16(a,uint32(g)+14)=uint16(bc)
goto J
K:u=9238226
if i==0{goto O
}
v=int32(*_u8(a,uint32(i)))
if c==0{goto P
}
if v==0{goto Q
}
T=o+2
U=u
V=c
aB=v
R:be=int32(*_u8(a,uint32(aB)+uint32(_consts[166])))
bf=int32(*_u8(a,uint32(U)))
bg=int32(*_u8(a,uint32(bf)+uint32(_consts[166])))
if be!=bg{goto S
}
aC=1
W=U+aC
X=V-aC
w=int32(*_u8(a,uint32(T)))
if w==0{x=W
y=w
z=X
goto g
}
aD=1
if V!=aD{T=T+aD
U=W
V=X
aB=w
goto R
}
x=W
y=w
z=X
g:if z==0{goto T
}
bh=int32(*_u8(a,uint32(y)+uint32(_consts[166])))
bi=int32(*_u8(a,uint32(x)))
bj=int32(*_u8(a,uint32(bi)+uint32(_consts[166])))
A=base.B2i32(bh==bj)
h:if A==0{l=k
goto b
}
bk=0
*_u16(a,uint32(e)+114)=uint16(bk)
bl=2
*_u8(a,uint32(e)+125)=uint8(bl)
goto L
O:aE=0
A=base.B2i32(i|u==aE)&base.B2i32(c!=aE)
goto h
P:x=u
y=v
z=c
goto g
Q:x=u
y=v
z=c
goto g
S:A=0
goto h
T:A=1
goto h
t:aH=int32(*_u16(a,uint32(e)+114))
if aH==65503{goto U
}
aI=4
V:if aH!=0{goto W
}
aJ=0
X: *_u8(a,uint32(e)+125)=uint8(aJ)
goto u
U:aI=7
goto V
W:aJ=aI
goto X
v: *_i32(a,uint32(aK)+88)=1
goto w
x:return 2
}
func Fn24950(m*base.Module,l0 int32)int32{c:=m.M
var f,a,g,b,h,e,i,d int32
f=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+2)))
a=int32(*(*uint8)(unsafe.Add(c,uint32(f)+uint32(_consts[170]))))
g=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1)))
b=int32(*(*uint8)(unsafe.Add(c,uint32(g)+uint32(_consts[170]))))
h=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
e=int32(*(*uint8)(unsafe.Add(c,uint32(h)+uint32(_consts[170]))))
i=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+3)))
d=int32(*(*uint8)(unsafe.Add(c,uint32(i)+uint32(_consts[170]))))
if d==112{goto d
}
switch e-100{case 0:goto e
default:case 2:goto f
case 9:goto g
case 12:goto h
case 15:goto i
}
a:return 0
d:switch e-104{case 0:goto j
case 1:goto k
default:goto a
case 4:goto l
case 10:goto m
case 11:case 12:goto n
}
if b!=102{goto b
}
if a!=116{goto b
}
return 24604184
n:if b!=102{goto a
}
if a!=116{goto a
}
return 24604568
m:if b!=116{goto a
}
if a!=115{goto a
}
return 24604152
l:if b!=100{goto a
}
if a!=97{goto a
}
return 24603960
k:if b!=109{goto a
}
if a!=97{goto a
}
return 24603896
j:if b!=116{goto a
}
if a!=116{goto a
}
return 24603832
b:if b!=109{goto a
}
if a!=116{goto a
}
return 24604312
i:if b!=109{goto a
}
if a!=98{goto a
}
if d!=115{goto a
}
return 24604280
e:if b!=105{goto a
}
if a!=99{goto a
}
if d!=116{goto a
}
return 24603640
h:if b!=111{goto a
}
if a!=112{goto a
}
if d!=51{goto a
}
return 24604088
g:if b!=113{goto a
}
if a!=116{goto a
}
if d!=116{goto a
}
return 24604024
f:if b!=116{goto c
}
if a!=112{goto c
}
if d==115{return 24603736
}
c:if b!=105{goto a
}
if a!=108{goto a
}
if d!=101{goto a
}
return 24603672
}
func Fn25247(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,b,h,D,p,e,q,E,r,s,F,G,H,t,I,u int32
var v,f,i,g,j,J,K,L,k,N,O,l,w,P,Q,n int32
var R,S,o,x,T,U,y,V,d,W,z,X,Y,Z,aa,A int32
var ab,B,ac,c int32
C=m.G0
b=C-304
m.G0=b
h= *_i32(a,uint32(l0)+40)
if h==0{goto c
}
D=int32(*_u8(a,uint32(h)+4))
if D&8==0{goto c
}
e=h+128
g:q=43
if l1==0{c=q
goto a
}
E=int32(*_u8(a,uint32(l1)+34))
if E==0{c=q
goto a
}
r=b+296
s=l1+37
F= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(r)+4)=F
*_i32(a,uint32(r))=s
G=int32(*_u8(a,uint32(l1)+34))
*_u8(a,uint32(b)+28)=uint8(G)
H=int32(*_u16(a,uint32(l1)+32))
t=b+28|1
I= *_i32(a,uint32(b)+296)
u=254
v= *_i32(a,uint32(b)+300)
if uint32(u)<=uint32(v){goto h
}
f=v
i:if f==0{goto d
}
i=t
g=I
j=f-1
j:J=int32(*_u8(a,uint32(g)))
K=int32(*_u8(a,uint32(J)+uint32(_consts[170])))
*_u8(a,uint32(i))=uint8(K)
L=int32(*_u8(a,uint32(g)))
if L==0{goto d
}
k=1
if j!=0{i=i+k
g=g+k
j=j-k
goto j
}
d: *_i32(a,uint32(b)+16)=H
N=Fn24725(m,f+t,7,8444654,b+16)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
l=N+f+2
*_i32(a,uint32(b)+292)=l
w= *_i32(a,uint32(l0)+40)
if w==0{n=l
goto e
}
if e!=w+128{n=l
goto e
}
Fn24447(m,l0,3)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Q= *_i32(a,uint32(b)+292)
n=Q
e:R=Fn24533(m,e,b+28,n,l1)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R==0{goto k
}
U= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=U+1
y= *_i32(a,uint32(l0)+40)
if y==0{goto f
}
if e!=y+128{goto f
}
Fn24449(m,l0,3)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
f:d=0
W=int32(*_u8(a,uint32(l0)+1075))
if W&64==d{c=d
goto a
}
z= *_i32(a,uint32(l0)+2064)
if z!=0{goto l
}
Z= *(*int32)(unsafe.Add(a,_consts[171]))
if Z<=0{c=d
goto a
}
m:aa=int32(*_u16(a,uint32(l1)+32))
A=int32(*_u8(a,uint32(l1)+35))
if uint32(A)<=7{goto n
}
B=9335120
o: *_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+4)=aa
*_i32(a,uint32(b))=s
Fn24497(m,l0,8607377,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
c=d
a:m.G0=b+304
return c
p:c=2
goto a
c:p= *_i32(a,uint32(l0)+20)
if p==0{goto p
}
e=p+164
goto g
h:f=u
goto i
b:return 0
k:o=27
x= *_i32(a,uint32(l0)+40)
if x==0{c=o
goto a
}
if e!=x+128{c=o
goto a
}
Fn24449(m,l0,3)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
c=o
goto a
l:X= *_i32(a,uint32(z)+4)
if X<=0{c=d
goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[171]))
if 0<Y{goto m
}
c=d
goto a
n:ab= *_i32(a,uint32(A<<2)+uint32(_consts[172]))
B=ab
goto o
}
func Fn25483(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,D,E,F,q,i,b,G,H,I,J,r,s,t,e,u int32
var v,K,w,x,j,k,L,N,c,f,y,O,d,z,l,A int32
var P,Q,R,B,g,n,S,T,U,V int32
var W,h,X,o,p,Y int64
C=m.G0
D=m.G4
if C-D<65536{goto c
}
E=m.G0
m.G0=E-32
F=int32(*_u8(a,uint32(l1)+94))
if F==0{goto d
}
Fn37790(m,9436433,9125777,873,8828406)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
e:V=m.G0
m.G0=V+32
return n
f:Fn37790(m,9214071,9125777,878,8828406)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:q=int32(*_u8(a,uint32(l1)+96))
i=q&127
if 8<=uint32(i){goto f
}
b=l0+i<<5+72
G= *_i32(a,uint32(b)+8)
if G==0{goto g
}
h:H= *_i32(a,uint32(b)+8)
if base.B2i32(H==0)==0{goto i
}
h=0
j: *_i64(a,uint32(l1)+24)=h
if base.I32_extend8_s(q)<0{goto k
}
p=h
l:s=l0+i<<5
Y= *_i64(a,uint32(s)+96)
if uint64(p-Y)<=16777215{goto m
}
n:t= *_i32(a,uint32(b))
e=l1+4
u= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(b)+8)
if uint32(u)<=uint32(v){goto o
}
c=v
f=t
p: *_i32(a,uint32(e))=c
*_i32(a,uint32(b)+8)=c+1
y=0
if c==y{g=y
goto b
}
O= *_i32(a,uint32(b)+16)
d=c
q:z=1
l=int32(uint32(d-z)>>(uint(z)%32))
A=f+l<<2
P= *_i32(a,uint32(A))
Q=m.T0[O].(func(*base.Module,int32,int32)int32)(m,e,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{g=d
goto b
}
B= *_i32(a,uint32(A))
*_i32(a,uint32(B))=d
*_i32(a,uint32(f+d<<2))=B
if l!=0{d=l
goto q
}
g=0
b: *_i32(a,uint32(e))=g
*_i32(a,uint32(f+g<<2))=e
n=0
r:if n==0{goto s
}
t:goto e
g: *_i64(a,uint32(b)+24)=0
goto h
i:I=Fn25466(m,b)
a=m.M
J=m.ExcPending
if J==0{W= *_i64(a,uint32(I)+20)
h=W
goto j
}
a:return 0
k:r= *_i32(a,uint32(l1)+52)
if r!=0{goto u
}
X= *_i64(a,uint32(b)+24)
o=X
v: *_i64(a,uint32(l1)+24)=o
p=o
goto l
u:o=h+base.I64_extend_i32_u(r)
goto v
m: *_i64(a,uint32(s)+96)=p
goto n
o:K= *_i32(a,uint32(b)+4)
w=4
x=u<<1
if uint32(x)<=uint32(w){goto w
}
j=x
x:k=Fn25568(m,K,t,j<<2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if k==0{n= -901
goto r
}
*_i32(a,uint32(b))=k
*_i32(a,uint32(b)+12)=j
N= *_i32(a,uint32(b)+8)
c=N
f=k
goto p
w:j=w
goto x
s:S=1
*_u8(a,uint32(l1)+94)=uint8(S)
goto t
}
func Fn26194(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var f,az,g,R,h,aA,aB,aC,aD,aE,t,aF,aG,aH,aI,aJ int32
var S,T,i,n,u,v,d,aK,U,aL,V,W,aM,X,aN,w int32
var x,y,aO,Y,k,e,b,Z,aa,c,ab,j,ac,ad,ae,af int32
var ag,ah,z,o,A,ai,B,C,aP,D,E,aQ,aj,ak,l,F int32
var G,aR,al,am,aS,p,an,q,H,I,ao,ap,J,K,aq,r int32
var L,ar,N,O,as,at,s,P,Q,au,aT,av,aU,aw,ax,aV int32
var ay,aW,aX,aY int32
f=0
az=m.G0
g=az-16
m.G0=g
R=l2+13996
*_i32(a,uint32(l0)+140)=R
h= *_i32(a,uint32(l2)+uint32(_consts[173]))
aA= *_i32(a,uint32(h)+72)
aB= *_i32(a,uint32(l1)+16)
aC= *_i32(a,uint32(l1)+24)
aD= *_i32(a,uint32(h)+96)
aE= *_i32(a,uint32(h)+100)
t=int32(*_u8(a,uint32(h)+76))
aF= *_i32(a,uint32(l2)+460)
aG=Fn26183(m,R,aB,aC,aD,aE,t,32,aF,f,f,f,f,f)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{goto c
}
d: *_i32(a,uint32(l0)+136)=l1
*_i32(a,uint32(l0))=16714
S=0
if S<l4{goto e
}
T=S
f:i=40
n=f
u=T
g:if u!=0{goto h
}
m.G0=g+16
return
a:return
c:aI= *_i32(a,uint32(l2)+44)
Fn26098(m,aI,2,8669976,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto d
e:T=l4
goto f
h:v=l2+n
*_i32(a,uint32(v)+uint32(_consts[174]))=l3
d=l0+n
*_i32(a,uint32(d+4))=v+13856
aK= *_i32(a,uint32(v)+uint32(_consts[175]))
if aK!=0{goto i
}
j:i=i+4
n=n+44
u=u-1
goto g
i:U=base.B2i32(i!=40)
aL= *_i32(a,uint32(l2)+64)
if U==0{goto k
}
W= *_i32(a,uint32(l2)+uint32(_consts[173]))
aM= *_i32(a,uint32(W)+100)
X=0
aN= *_i32(a,uint32(W)+96)
w=base.B2i32(aM!=X)
x=base.B2i32(aN!=X)
l:y=1
*_i32(a,uint32(g+12))=(aL+int32(uint32(int32(1)<<(uint(x)%32))>>(uint(y)%32)))>>(uint(x)%32)
aO= *_i32(a,uint32(l2)+52)
*_i32(a,uint32(g+8))=(aO+int32(uint32(y<<(uint(w)%32))>>(uint(y)%32)))>>(uint(w)%32)
Y=l1+i
k= *_i32(a,uint32(Y))
e= *_i32(a,uint32(g)+12)
b= *_i32(a,uint32(g)+8)
Z=U<<2
aa=l1+32+Z
c= *_i32(a,uint32(aa))
if t!=0{goto m
}
aj=0
if aj<b{goto n
}
ak=aj
o:l=k
F=ak
p:if F!=0{goto q
}
p=3
an=k-p
q=e+6
H=p
I=k-(c*p+p)
r:if H==0{goto s
}
if q!=0{goto t
}
u:H=H-1
I=c+I
goto r
k:V=0
w=V
x=V
goto l
v:au=0
if i!=40{goto w
}
aw=au
ax=au
x: *_i32(a,uint32(d+28))=aA
*_i32(a,uint32(d+24))=t
*_i32(a,uint32(d+20))=b
*_i32(a,uint32(d+16))=e
*_i32(a,uint32(d+12))=ax
*_i32(a,uint32(d+8))=aw
aV= *_i32(a,uint32(Y))
*_i32(a,uint32(d+32))=aV
ay= *_i32(a,uint32(l0)+140)
aW= *_i32(a,uint32(ay+i))
*_i32(a,uint32(d+36))=aW
aX= *_i32(a,uint32(aa))
*_i32(a,uint32(d+40))=aX
aY= *_i32(a,uint32(ay+Z)+32)
*_i32(a,uint32(d+44))=aY
goto j
b:goto v
y:aq=1
r=e<<(uint(aq)%32)+12
L=6
ar=j-L
N=3
O=j-(c*L+L)
z:if N==0{goto A
}
if r!=0{goto B
}
C:N=N-1
O=O+c<<(uint(aq)%32)
goto z
m:ab=1
j=k<<(uint(ab)%32)
ac=e<<(uint(ab)%32)
ad=e+3
if ad<e{goto D
}
ae=ad
E:af=0
if af<b{goto F
}
ag=af
G:ah=c<<1
z=j+ac
o=0
A=j-6
H:if o==ag{goto y
}
ai=j+c*o<<1
B=3
C=A
I:if B!=0{goto J
}
D=ae-e
E=z
K:if D!=0{goto L
}
z=z+ah
o=o+1
A=A+ah
goto H
D:ae=e
goto E
F:ag=b
goto G
J:aP=int32(*_u16(a,uint32(ai)))
*_u16(a,uint32(C))=uint16(aP)
B=B-1
C=C+2
goto I
L:aQ=int32(*_u16(a,uint32(ai+ac-2)))
*_u16(a,uint32(E))=uint16(aQ)
D=D-1
E=E+2
goto K
n:ak=b
goto o
q:G=3
aR=int32(*_u8(a,uint32(l)))
base.MemoryFill(m,l-G,aR,G)
al=e+l
am=1
aS=int32(*_u8(a,uint32(al-am)))
base.MemoryFill(m,al,aS,G)
l=c+l
F=F-am
goto p
s:ao=b+3
if ao<b{goto M
}
ap=ao
N:J=ap-b
K=k+(b*c-3)
O:if J==0{goto b
}
if q!=0{goto P
}
Q:J=J-1
K=c+K
goto O
M:ap=b
goto N
P:base.MemoryCopy(m,K,an+(b-1)*c,q)
goto Q
t:base.MemoryCopy(m,I,an,q)
goto u
A:as=b+3
if as<b{goto R
}
at=as
S:s=1
P=at-b
Q=j+(b*c<<(uint(s)%32)-6)
T:if P==0{goto b
}
if r!=0{goto U
}
V:P=P-1
Q=Q+c<<(uint(s)%32)
goto T
R:at=b
goto S
U:base.MemoryCopy(m,Q,ar+(b-s)*c<<(uint(s)%32),r)
goto V
B:base.MemoryCopy(m,O,ar,r)
goto C
w:aT= *_i32(a,uint32(h)+100)
av=0
aU= *_i32(a,uint32(h)+96)
aw=base.B2i32(aU!=av)
ax=base.B2i32(aT!=av)
goto x
}
func Fn26783(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var a9,l,n,o,p,ba,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,c,bb,af,ag,ah,ai,q,r,z,A,B int32
var C,b,bc,aj,ak,al,am,an,bd,s,d,D,ao,ap,be,aq int32
var bf,ar,t,e,as,at,au,u,g,av,aw,ax,ay,v,h,az int32
var aA,aB,aC,aD,f,aE,E,i,aF,aG,aH,F,j,G,H,w int32
var x,bg,bh,bi,aI,aJ,aK,I,bj,aL,bk,bl,bm,aM,aN,bn int32
var aO,aP,aQ,J,aR,aS,aT,aU,aV,aW,bo,bp,K,aX,aY,aZ int32
var y,L,N,k,O,a0,bq,P,a1,a2,a3,br int32
var a4,bs,bt,a5,bu,a6,a7,bv,bw,bx,a8 int64
a9= *_i32(a,uint32(l4))
switch a9{case 0:goto b
case 1:goto c
default:}
d:return
c:c=l4+8
bb= *_i32(a,uint32(l4)+140)
af= *_i32(a,uint32(l4)+112)
ag= *_i32(a,uint32(l4)+116)
ah= *_i32(a,uint32(l4)+120)
ai= *_i32(a,uint32(l4)+124)
q= *_i32(a,uint32(l4)+104)
r= *_i32(a,uint32(l4)+100)
z= *_i32(a,uint32(l4)+92)
A= *_i32(a,uint32(l4)+96)
B= *_i32(a,uint32(l4)+128)
C= *_i32(a,uint32(l4)+132)
b=l4+44
bc= *_i32(a,uint32(l4)+144)
if bc!=0{goto e
}
ak=int32(*_i16(a,uint32(c)+24))
al=int32(*_i16(a,uint32(c)+26))
am=int32(*_i16(a,uint32(c)+28))
an=int32(*_i16(a,uint32(c)+30))
bd=m.G0
s=bd-480
m.G0=s
d= *_i32(a,uint32(b)+12)
D=1
ao=ag-D
ap=ah-D
be= *_i32(a,uint32(b)+24)
if be!=0{goto f
}
bf= *_i32(a,uint32(b)+16)
ar=bf
t=14-d
g:e=1
as=D<<(uint(t)%32)>>(uint(e)%32)
at=2
au=14-(ar+d)
u=A
g=r
h:if g<A+r{goto i
}
m.G0=s+480
j:goto d
b:l=l4+84
n=l4+44
o= *_i32(a,uint32(l4)+96)
p= *_i32(a,uint32(l4)+92)
ba= *_i32(a,uint32(l4)+144)
if ba!=0{goto k
}
Y= *_i32(a,uint32(l5)+12)
Z= *_i32(a,uint32(l5)+8)
aa= *_i32(a,uint32(l5)+4)
ab= *_i32(a,uint32(l5))
ac=1024
if base.B2i32(ab==ac)&base.B2i32(aa==ac)==0{goto l
}
ad=6
ae=16
Fn26153(m,l0,l1,l2,l3,p,o,l,Z>>(uint(ad)%32),ae,Y>>(uint(ad)%32),ae,0,n)
a=m.M
return
k:Q= *_i32(a,uint32(l5)+12)
R= *_i32(a,uint32(l5)+8)
S= *_i32(a,uint32(l5)+4)
T= *_i32(a,uint32(l4)+140)
U= *_i32(a,uint32(l5))
V=1024
if base.B2i32(U==V)&base.B2i32(S==V)!=0{W=6
X=16
Fn26154(m,l0,l1,l2,l3,p,o,l,R>>(uint(W)%32),X,Q>>(uint(W)%32),X,0,n,T)
a=m.M
return
}
Fn26154(m,l0,l1,l2,l3,p,o,l,R,U,Q,S,1,n,T)
a=m.M
return
l:Fn26153(m,l0,l1,l2,l3,p,o,l,Z,ab,Y,aa,1,n)
a=m.M
return
e:aj=1
Fn26223(m,c,af<<(uint(aj)%32),ag,ah,ai,l2<<(uint(aj)%32),q,r,z,A,l3,B,C,bb,b)
a=m.M
goto j
f:aq= *_i32(a,uint32(b)+16)
ar=aq
t=aq
goto g
i:av=8
if av<=u{goto m
}
aw=u
n:ax=aw-4
if ax<= -4{goto o
}
ay=ax
p:a4=base.I64_extend_i32_s((g+4)<<(uint(C)%32))
v=z
h=q
q:if q+z<=h{goto r
}
aA=8
if aA<=v{goto s
}
aB=v
t:aC=aB-4
if aC<= -4{goto u
}
aD=aC
v:bs=int64(*_i32(a,uint32(c)))
bt=int64(*_i32(a,uint32(c)+12))
a5=base.I64_extend_i32_s((h+4)<<(uint(B)%32))
bu=int64(*_i32(a,uint32(c)+8))
a6=(bs+(bt*a4+a5*bu))>>(uint(base.I64_extend_i32_u(B))%64)
a7=16
bv=int64(*_i32(a,uint32(c)+4))
bw=int64(*_i32(a,uint32(c)+20))
bx=int64(*_i32(a,uint32(c)+16))
a8=(bv+(bw*a4+bx*a5))>>(uint(base.I64_extend_i32_u(C))%64)
f= -7
w:if f==8{goto x
}
K=base.I32_wrap_i64(int64(uint64(a8)>>(uint(a7)%64)))+f
if K<ap{goto y
}
aX=ap
z:aY=0
if aY<=K{goto A
}
aZ=aY
B:y= -4
L=base.I32_wrap_i64(int64(uint64(a6)>>(uint(a7)%64)))-7
N=(f+4)*al+(base.I32_wrap_i64(a6)&65532-(ak+al)<<(uint(at)%32))&-64
C:if y==4{goto D
}
k=0
O=16384
E:if k==8{goto F
}
bq=int32(*_i8(a,uint32(k+((N+512)>>10<<3+24789408))))
P=k+L
if P<ao{goto G
}
a1=ao
H:a2=0
if a2<=P{goto I
}
a3=a2
J:br=int32(*_u8(a,uint32(af+aZ*ai+a3)))
k=k+1
O=bq*br+O
goto E
m:aw=av
goto n
o:ay= -4
goto p
r:az=8
u=u-az
g=g+az
goto h
s:aB=aA
goto t
u:aD= -4
goto v
x:aE=h-q
E=s
i= -4
K:if i==ay{goto L
}
aG=i+(g+(4-r))
aH=aG*l3
F=E
j= -4
G=(i+4)*an+(base.I32_wrap_i64(a8)&65532-(am+an)<<(uint(at)%32))&-64
M:if j==aD{goto N
}
H=F
w=0
x=e<<(uint(22-d)%32)
O:if w==8{goto P
}
bo= *_i32(a,uint32(H))
bp=int32(*_i8(a,uint32(w+((G+512)>>10<<3+24789408))))
H=H+32
w=w+1
x=bo*bp+x
goto O
L:aF=8
v=v-aF
h=h+aF
goto q
N:E=E+32
i=i+1
goto K
P:bg= *_i32(a,uint32(b)+24)
if bg!=0{goto Q
}
aS=384
aT=(x+as)>>(uint(t)%32)
if aT<=aS{goto R
}
aU=aT
S:aV=aU-384
if 255<=uint32(aV){goto T
}
aW=aV
U: *_u8(a,uint32(l2+aE+aH+j+4))=uint8(aW)
a:F=F+4
j=j+1
G=G+am
goto M
Q:bh= *_i32(a,uint32(b)+4)
bi= *_i32(a,uint32(b)+8)
aI=1
aJ=j+(aE+4)
aK=bh+bi*aG<<(uint(aI)%32)+aJ<<(uint(aI)%32)
I=(x+as)>>(uint(t)%32)
bj= *_i32(a,uint32(b))
if bj==0{*_u16(a,uint32(aK))=uint16(I)
goto a
}
aL=int32(*_u16(a,uint32(aK)))
bk= *_i32(a,uint32(b)+28)
if bk!=0{goto V
}
aM=(I+aL)>>1
W:aN= -1
bn= *_i32(a,uint32(b)+16)
aO=bn+d
aP=int32(int64(int32(int64(aM+e<<(uint(au)%32)>>(uint(e)%32))+int64(aN<<(uint(22-aO)%32))))+int64(aN<<(uint(21-aO)%32)))>>(uint(au)%32)
aQ=0
if aQ<aP{goto X
}
J=aQ
Y:if 255<=J{goto Z
}
aR=J
aa: *_u8(a,uint32(l2+aH+aJ))=uint8(aR)
goto a
V:bl= *_i32(a,uint32(b)+36)
bm= *_i32(a,uint32(b)+32)
aM=(bl*I+bm*aL)>>4
goto W
X:J=aP
goto Y
Z:aR=255
goto aa
R:aU=aS
goto S
T:aW=255
goto U
y:aX=K
goto z
A:aZ=aX
goto B
D:f=f+1
goto w
F: *_i32(a,uint32(s+f<<5+y<<2+240))=(O+e<<(uint(d)%32)>>(uint(e)%32))>>(uint(d)%32)
a0=1
y=y+a0
L=L+a0
N=N+ak
goto C
G:a1=P
goto H
I:a3=a1
goto J
}
func Fn27162(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var an,A,ao,B,ap,aq,C,d,ar,b,as,at,au,D,j,av int32
var E,F,e,k,f,G,H,aw,ax,l,n,ay,I,J,o,p int32
var az,K,L,g,aA,N,O,P,aB,aC,Q,q,R,aD,S,T int32
var U,aE,aF,aG,V,c,r,W,aH,X,aI,Y,aJ,aK,Z,aL int32
var aa,aM,s,ab,aN,h,aO,ac,t,ad,aP,ae,u,v,aQ,af int32
var aR,ag,aS,aT,ah,aU,ai,aV,w,aj,aW,i,aX,ak,x,al int32
var aY,am,y,z int32
an= *_i32(a,uint32(l0)+uint32(_consts[176]))
if an==0{goto a
}
A= *_i32(a,uint32(l0)+uint32(_consts[173]))
ao= *_i32(a,uint32(A)+32)
B=ao-1
ap= *_i32(a,uint32(l1)+4)
aq= *_i32(a,uint32(l1))
C=base.B2i32(B&ap|aq&B==0)
d= *_i32(a,uint32(l1)+uint32(_consts[177]))
ar= *_i32(a,uint32(l1)+4048)
b= *_i32(a,uint32(ar))
as=int32(*_u8(a,uint32(b)))
at=int32(*_u8(a,uint32(A)+28))
if as==at{goto g
}
if C==0{goto b
}
h:D=d+15110
j=Fn27039(m,l2+8,D,4)
a=m.M
av=int32(*_u8(a,uint32(l2)+32))
if av!=0{goto i
}
j:if 3<=j{goto k
}
g=j
l:if g==0{goto b
}
aA=Fn27037(m,l2+8)
a=m.M
if aA!=0{goto m
}
N=g
n:O=N
o:P=1
aB= *_i32(a,uint32(l1)+uint32(_consts[179]))
aC= *_i32(a,uint32(l0)+uint32(_consts[180]))
Q=aB+aC*O
if Q<=P{goto p
}
q=Q
q:if 255<=q{goto r
}
R=q
s: *_i32(a,uint32(l1)+uint32(_consts[179]))=R
aD= *_i32(a,uint32(l0)+uint32(_consts[181]))
if aD==0{goto a
}
S= *_i32(a,uint32(l1)+uint32(_consts[177]))
T= *_i32(a,uint32(l1)+4)
U= *_i32(a,uint32(l1))
aE= *_i32(a,uint32(l0)+uint32(_consts[182]))
if aE!=0{goto t
}
aQ=int32(*_i8(a,uint32(l1)+uint32(_consts[183])))
af= *_i32(a,uint32(l0)+uint32(_consts[173]))
aR= *_i32(a,uint32(af)+32)
ag=(aR-1)&(T|U)
aS=int32(*_u8(a,uint32(b)))
aT=int32(*_u8(a,uint32(af)+28))
if aS==aT{goto u
}
if ag!=0{goto e
}
v:ai=Fn27158(m,l2,S+15160,4)
a=m.M
if 3<=ai{goto w
}
i=ai
x:if i==0{goto e
}
aX=Fn27066(m,l2)
a=m.M
if aX!=0{goto y
}
ak=i
z:al=ak
A:aY= *_i32(a,uint32(l0)+uint32(_consts[184]))
am=aQ+al*aY
if am<= -63{goto B
}
y=am
C:if 63<=y{goto D
}
z=y
E: *_u8(a,uint32(l1)+uint32(_consts[183]))=uint8(z)
*_u8(a,uint32(b)+150)=uint8(z)
a:return
b:O=0
goto o
g:au=int32(*_u8(a,uint32(b)+132))
if base.B2i32(au==0)&C!=0{goto h
}
goto b
i:E=int32(*_u16(a,uint32(d)+uint32(_consts[178])))
F=int32(uint32(E)>>4)+5
e=D
k=0
F:f=int32(*_u16(a,uint32(e)))
if k<base.I32_extend8_s(j){goto G
}
G=f-int32(uint32(f)>>(uint(F)%32))
H: *_u16(a,uint32(e))=uint16(G)
H=k+1
if 3!=H{e=e+2
k=H
goto F
}
aw=int32(*_u16(a,uint32(d)+uint32(_consts[178])))
ax=aw+base.B2i32(uint32(E)<32)
*_u16(a,uint32(d)+uint32(_consts[178]))=uint16(ax)
goto j
G:G=f+(32768-f)>>(uint(F)%32)
goto H
k:l=3
n=0
I:if 0<l{goto J
}
J=n+1
o=J
p=0
K:if 0<o{goto L
}
L=1
g=int32(int64(p)+int64(L<<(uint(J)%32)))+L
goto l
J:ay=Fn27066(m,l2)
a=m.M
I=l-1
l=I
n=int32(int64(ay<<(uint(I)%32))|int64(n))
goto I
L:az=Fn27066(m,l2)
a=m.M
K=o-1
o=K
p=int32(int64(az<<(uint(K)%32))|int64(p))
goto K
m:N=0-g
goto n
p:q=P
goto q
r:R=255
goto s
t:aF= *_i32(a,uint32(l0)+uint32(_consts[173]))
aG=int32(*_u8(a,uint32(aF)+77))
if aG!=0{goto M
}
V=4
N:c=0
r=S+15120
O:if c==V{goto a
}
W=c+(l1+6861)
aH=int32(*_i8(a,uint32(W)))
X= *_i32(a,uint32(l0)+uint32(_consts[173]))
aI= *_i32(a,uint32(X)+32)
Y=(aI-1)&(T|U)
aJ=int32(*_u8(a,uint32(b)))
aK=int32(*_u8(a,uint32(X)+28))
if aJ==aK{goto P
}
if Y!=0{goto f
}
Q:aa=Fn27158(m,l2,r,4)
a=m.M
if 3<=aa{goto R
}
h=aa
S:if h==0{goto f
}
aO=Fn27066(m,l2)
a=m.M
if aO!=0{goto T
}
ac=h
U:ad=ac
V:aP= *_i32(a,uint32(l0)+uint32(_consts[184]))
ae=aH+ad*aP
if ae<= -63{goto W
}
u=ae
X:if 63<=u{goto Y
}
v=u
Z: *_u8(a,uint32(W))=uint8(v)
*_u8(a,uint32(c+b+151))=uint8(v)
c=c+1
r=r+10
goto O
M:V=2
goto N
c:ad=t
goto V
f:t=0
goto c
P:Z=0
aL=int32(*_u8(a,uint32(b)+132))
if aL!=0{t=Z
goto c
}
if Y!=0{t=Z
goto c
}
goto Q
R:aM=Fn27065(m,l2,3)
a=m.M
s=1
ab=aM+s
aN=Fn27065(m,l2,ab)
a=m.M
h=int32(int64(aN)+int64(s<<(uint(ab)%32)))+s
goto S
T:ac=0-h
goto U
W:u= -63
goto X
Y:v=63
goto Z
d:al=x
goto A
e:x=0
goto d
u:ah=0
aU=int32(*_u8(a,uint32(b)+132))
if aU!=0{x=ah
goto d
}
if ag!=0{x=ah
goto d
}
goto v
w:aV=Fn27065(m,l2,3)
a=m.M
w=1
aj=aV+w
aW=Fn27065(m,l2,aj)
a=m.M
i=int32(int64(aW)+int64(w<<(uint(aj)%32)))+w
goto x
y:ak=0-i
goto z
B:y= -63
goto C
D:z=63
goto E
}
func Fn27520(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var ba,bb,bc,bd,n,u,c,e,be,o,bf,p,W,X,bg,Y int32
var v,Z,w,aa,ab,ac,ad,x,bh,ae,y,af,z,ag,ah,ai int32
var aj,ak,q,al,am,an,bi,ao,A,ap,B,aq,ar,as,at,g int32
var d,i,au,av,C,aw,ax,ay,r,az,j,aA,aB,aC,aD,b int32
var aE,bj,aF,aG,D,aH,aI,E,aJ,aK,F,G,H,bk,aL,bl int32
var aM,aN,I,aO,aP,J,aQ,aR,K,L,N,bm,bn,bo,k,bp int32
var l,f,aS,aT,aU,aV,O,h,aW,aX,aY,bq,P,aZ,a0,s int32
var Q,t,a1,a2,br,bs,bt,bu,a3,bv,bw,a4,a5,R,a6,a7 int32
var S,a8,a9,T,U,V int32
ba=int32(*_u8(a,uint32(l4)))
if ba==0{goto b
}
bb=int32(*_u8(a,uint32(l4)+1))
if bb==0{goto b
}
bc= *_i32(a,uint32(l0)+uint32(_consts[185]))
bd= *_i32(a,uint32(bc)+108)
if bd!=0{goto f
}
n=1
g:u=int32(*_u8(a,uint32(l1)+4053))
c= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l1))
be= *_i32(a,uint32(l0)+uint32(_consts[186]))
o= *_i32(a,uint32(be)+80)
bf=int32(*_u8(a,uint32(l1)+4052))
if bf==1{goto h
}
q=255
if u&1==0{au=q
av=q
goto i
}
al=q
am=q
j:an=c-n
bi= *_i32(a,uint32(l0)+uint32(_consts[187]))
ao= *_i32(a,uint32(l0)+uint32(_consts[188]))
A=8
ap=base.B2i32(e<bi)
k:if ap&1!=0{goto l
}
g=al
d=am
i=A&255
m:if d!=255{goto n
}
au=g
av=i
i:C=au
aw=255
ax=av
ay=0
o:r=C
az=aw
j=ax
aA=ay
aB=C
p:if r==255{goto q
}
if j==255{b=r
goto c
}
if az==aB{goto r
}
aD=j
s:b=aD
c:if l6!=0{goto t
}
bo=int32(*_u16(a,uint32(l2)+155))
k=bo&7
bp= *_i32(a,uint32(l4)+164)
l=bp+1
if b==0{O=k
goto d
}
if l-1<=b{goto u
}
f=k-b
aS=f>>31
aT=f^aS-aS
if b<<1<l{goto v
}
if aT<l-b{goto w
}
O=l+(k^ -1)
d:h=O
a:aW=18
aX=l5+aA*aW
aY=aX+aW
Fn27472(m,l3+16,h,aY,8)
a=m.M
bq=int32(*_u8(a,uint32(l3)+48))
if bq!=0{goto x
}
y:bt= *_i32(a,uint32(l0)+uint32(_consts[186]))
bu= *_i32(a,uint32(bt)+80)
a3=int32(*_u8(a,uint32(l2)))
bv=int32(*_u16(a,uint32(l2)+155))
bw= *_i32(a,uint32(l0)+uint32(_consts[187]))
a4=bw-e
a5=int32(*_u8(a,uint32(a3)+uint32(_consts[189])))
if a4<a5{goto z
}
R=a5
A:a6=0
if a6<R{goto B
}
a7=a6
C:S= *_i32(a,uint32(l0)+uint32(_consts[188]))
a8=S-c
a9=int32(*_u8(a,uint32(a3)+uint32(_consts[190])))
if a8<a9{goto D
}
T=a9
E:U=bu+e*S+c
V=a7
F:if V!=0{goto G
}
b:return
f:n=2
goto g
n:if g!=d{goto e
}
if d!=i{goto e
}
r=g
az=d
j=d
aA=2
aB=d
goto p
h:p=e-n
W=255
if u&1!=0{goto H
}
x=W
I:bh= *_i32(a,uint32(l0)+uint32(_consts[187]))
ae= *_i32(a,uint32(l0)+uint32(_consts[188]))
y=8
af=base.B2i32(p<bh)
J:if af&1!=0{goto K
}
ak=y&255
if u&1!=0{al=ak
am=x
goto j
}
g=ak
d=x
i=W
goto m
H:X=c-n
bg= *_i32(a,uint32(l0)+uint32(_consts[187]))
Y= *_i32(a,uint32(l0)+uint32(_consts[188]))
v=8
Z=base.B2i32(p<bg)
L:if Z&1==0{x=v&255
goto I
}
w=v
aa=base.B2i32(X<Y)
M:if aa&1==0{v=w
Z=0
goto L
}
ab=w&255
ac=int32(*_u8(a,uint32(o+Y*p+X)))
if uint32(ab)<uint32(ac){goto N
}
ad=ac
O:w=ad
aa=0
goto M
N:ad=ab
goto O
K:z=y
ag=base.B2i32(c<ae)
P:if ag&1==0{y=z
af=0
goto J
}
ah=z&255
ai=int32(*_u8(a,uint32(o+ae*p+c)))
if uint32(ah)<uint32(ai){goto Q
}
aj=ai
R:z=aj
ag=0
goto P
Q:aj=ah
goto R
l:B=A
aq=base.B2i32(an<ao)
S:if aq&1==0{A=B
ap=0
goto k
}
ar=B&255
as=int32(*_u8(a,uint32(o+ao*e+an)))
if uint32(ar)<uint32(as){goto T
}
at=as
U:B=at
aq=0
goto S
T:at=ar
goto U
e:C=g
aw=d
ax=i
ay=base.B2i32(d==i)|base.B2i32(g==i)|base.B2i32(g==d)
goto o
q:if j!=255{goto V
}
aC=0
W:b=aC
goto c
V:aC=j
goto W
r:aD=r
goto s
t:aE=int32(*_u8(a,uint32(l2)))
bj= *_i32(a,uint32(l0)+uint32(_consts[187]))
aF=bj-e
aG=int32(*_u8(a,uint32(aE)+uint32(_consts[189])))
if aF<aG{goto X
}
D=aG
Y:aH=0
if aH<D{goto Z
}
aI=aH
aa:E= *_i32(a,uint32(l0)+uint32(_consts[188]))
aJ=E-c
aK=int32(*_u8(a,uint32(aE)+uint32(_consts[190])))
if aJ<aK{goto ab
}
F=aK
ac:G=o+e*E+c
H=aI
ad:if H!=0{goto ae
}
bk= *_i32(a,uint32(l0)+uint32(_consts[191]))
aL=int32(*_u8(a,uint32(l2)))
bl= *_i32(a,uint32(l0)+uint32(_consts[187]))
aM=bl-e
aN=int32(*_u8(a,uint32(aL)+uint32(_consts[189])))
if aM<aN{goto af
}
I=aN
ag:aO=0
if aO<I{goto ah
}
aP=aO
ai:J= *_i32(a,uint32(l0)+uint32(_consts[188]))
aQ=J-c
aR=int32(*_u8(a,uint32(aL)+uint32(_consts[190])))
if aQ<aR{goto aj
}
K=aR
ak:L=bk+e*J+c
N=aP
al:if N!=0{goto am
}
bm=int32(*_u16(a,uint32(l2)+155))
bn=bm&65528|b&7
*_u16(a,uint32(l2)+155)=uint16(bn)
return
X:D=aF
goto Y
Z:aI=D
goto aa
ab:F=aJ
goto ac
ae:if F!=0{goto an
}
ao:G=G+E
H=H-1
goto ad
an:base.MemoryFill(m,G,b,F)
goto ao
af:I=aM
goto ag
ah:aP=I
goto ai
aj:K=aQ
goto ak
am:if K!=0{goto ap
}
aq:L=L+J
N=N-1
goto al
ap:base.MemoryFill(m,L,b,K)
goto aq
u:h=l+(k^ -1)
goto a
v:if b<aT{O=k
goto d
}
if!(0<f){h=0-f<<1
goto a
}
aU=1
h=f<<(uint(aU)%32)-aU
goto a
w:if!(0<f){h=0-f<<1
goto a
}
aV=1
h=f<<(uint(aV)%32)-aV
goto a
x:P=aX+34
aZ=int32(*_u16(a,uint32(P)))
a0=int32(uint32(aZ)>>4)+5
s=aY
Q=0
ar:t=int32(*_u16(a,uint32(s)))
if Q<base.I32_extend8_s(h){goto as
}
a1=t-int32(uint32(t)>>(uint(a0)%32))
at: *_u16(a,uint32(s))=uint16(a1)
a2=Q+1
if 7!=a2{s=s+2
Q=a2
goto ar
}
br=int32(*_u16(a,uint32(P)))
bs=br+base.B2i32(uint32(aZ)<32)
*_u16(a,uint32(P))=uint16(bs)
goto y
as:a1=t+(32768-t)>>(uint(a0)%32)
goto at
z:R=a4
goto A
B:a7=R
goto C
D:T=a8
goto E
G:if T!=0{goto au
}
av:U=U+S
V=V-1
goto F
au:base.MemoryFill(m,U,bv&7,T)
goto av
}
func Fn27581(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var c,l,Q,n,R,d,S,x,T,y,U,z,o,p,V,A int32
var W,e,B,i,q,r,j,X,Y,C,Z,D,E,F,f,G int32
var H,I,s,g,h,aa,J,ab,K,ac,L,N,O,b,P,t int32
var u,k,v,w int32
c=l5
l=0
Q= *_i32(a,uint32(l0)+uint32(_consts[192]))
n= *_i32(a,uint32(l0)+uint32(_consts[193]))
R=int32(*_u8(a,uint32(l0)+uint32(_consts[194])))
d=int32(*_u8(a,uint32(R)+uint32(_consts[195])))
S=base.I32_div_s(l3,d)
x=160
T=base.I32_div_s(l4,d)
y=Q+n*S*x+T*x
U= *_i32(a,uint32(l1)+4)
z=U-l3
o=int32(*_u8(a,uint32(c)+uint32(_consts[195])))
p=int32(*_u8(a,uint32(c)+uint32(_consts[196])))
V= *_i32(a,uint32(l1)+12)
A=V-l4
W= *_i32(a,uint32(l0)+uint32(_consts[197]))
e= *_i32(a,uint32(W)+32)
if A<e{goto b
}
if z<e{goto b
}
B=2
i=l
q=l
e:if e<=i{goto c
}
r=l2
j=0
f:if e<=j{goto g
}
X= *_i32(a,uint32(l0)+uint32(_consts[198]))
Y=base.I32_div_u_s(i,d)
C=160
Z=base.I32_div_u_s(j,d)
D=y+Y*n*C+Z*C
*_i32(a,uint32(r+q*X))=D
*_u8(a,uint32(D))=uint8(c)
r=r+o<<(uint(B)%32)
j=j+o
goto f
c:return
b:E=3
if uint32(E)<=uint32(c){goto h
}
F=c
i:f=l
G=p
j:if e<=f{goto c
}
H=0
I=z-f
s=o
g=H
h=G
k:if g<e{goto l
}
f=f+h
G=h
goto j
g:i=i+p
q=q+p<<(uint(B)%32)
goto e
h:F=E
goto i
a: *_u8(a,uint32(L))=uint8(v)
s=k
g=k+g
h=w
goto k
d:k=s
v=F
w=h
goto a
l:aa= *_i32(a,uint32(l0)+uint32(_consts[198]))
J=2
ab=base.I32_div_s(f,d)
K=160
ac=base.I32_div_s(g,d)
L=y+n*ab*K+ac*K
*_i32(a,uint32(l2+aa*f<<(uint(J)%32)+g<<(uint(J)%32)))=L
if I<=H{goto d
}
N=A-g
if N<=0{goto d
}
O=s
b=c
P=h
m:if b<=0{k=O
v=b
w=P
goto a
}
t=int32(*_u8(a,uint32(b)+uint32(_consts[196])))
u=int32(*_u8(a,uint32(b)+uint32(_consts[195])))
if base.B2i32(t<=I)&base.B2i32(u<=N)!=0{k=u
v=b
w=t
goto a
}
O=u
b=b-3
P=t
goto m
}
func Fn28198(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{d:=m.M
var N,b,i,e,w,x,y,z,c,j,k,A,B,C,D,E int32
var F,G,a,H,I,O,f,l,n,g,J,o,p,q,r,h int32
var s,t,P,Q,R,K int32
var u,v,L int64
N=m.G0
b=N-16912
m.G0=b
i=1
e=l2+2
w= -2
if l2<=w{x=w
}else{x=l2
}
y= -2
if l3<=y{z=y
}else{z=l3
}
c= -1
j=b
for{if c==z+1{break
}
D=0
E=c+1
if E!=0{F=c
}else{F=D
}
if l3==c{G=l3-i
}else{G=F
}
a=D
for{if a==x+2{break
}
if a!=0{H=a-1
}else{H=0
}
if a==l2+i{I=l2-i
}else{I=H
}
O=int32(*(*uint8)(unsafe.Add(d,uint32(l0+G*l1+I))))
*(*uint8)(unsafe.Add(d,uint32(a+j)))=uint8(O)
a=a+1
continue
break
}
c=E
j=j+e
continue
break
}
k=0
if k<l3{A=l3
}else{A=k
}
B=0
if B<l2{C=l2
}else{C=B
}
f=k
l=b
u=0
for{if f!=A{n=l
g=0
v=u
for{if g==C{break
}
J=0
o=n
p=J
q=25358080
r=J
for{if p!=3{h=0
s=q
t=r
for{if h==3{break
}
P= *(*int32)(unsafe.Add(d,uint32(s)))
Q=int32(*(*uint8)(unsafe.Add(d,uint32(h+o))))
h=h+1
s=s+4
t=P*Q+t
continue
break
}
o=o+e
p=p+1
q=q+12
r=t
continue
}
break
break
}
R=int32(*(*uint8)(unsafe.Add(d,uint32(l2+b+3+f*e+g))))
L=base.I64_extend_i32_s(R-r>>4)
K=1
n=n+K
g=g+K
v=v+L*L
continue
break
}
f=f+1
l=l+e
u=v
continue
}
break
break
}
m.G0=b+16912
return u<<4
}
func Fn29836(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var T,U,V,d,e,f,W,X,u,v,n,w,Y,Z,x,y int32
var g,z,h,aa,b,A,ab,B,C,i,D,j,k,E,F,G int32
var c,o,H,ac,p,I,ad,J,ae,K,L,af,N,ag,ah,q int32
var r,O,s,P,ai,aj,Q,ak,R,al,t,l,am,S,an,ao int32
var ap int32
T=m.G0
U=m.G4
if T-U<65536{goto b
}
V=m.G0
m.G0=V-32
d= *_i32(a,uint32(l0)+104)
if d==0{goto a
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+8)
W= *_i32(a,uint32(l0)+56)
if W==0{goto c
}
if f==0{goto d
}
X= *_i32(a,uint32(l0))
u=d-X
v=e
n=f-1
e:w=f+e
Y= *_i32(a,uint32(l0)+88)
Z= *_i32(a,uint32(l0)+84)
if Y==w+Z{goto f
}
x=v
g:y=n
g=x
z=u
h:if g<=0{goto a
}
h= *_i32(a,uint32(l1))
aa= *_i32(a,uint32(h))
b= *_i32(a,uint32(l0)+12)
A=1
ab= *_i32(a,uint32(h)+16)
B= *_i32(a,uint32(h)+20)
C=ab+B*y
i=15
D=B
j=z
k=C+A
E=0
i:if 0<b{goto j
}
t=i
l=D
k:am= *_i32(a,uint32(l0))
S=E+1
if S!=g{i=t
D=l
j=j+am
k=l+k
E=S
goto i
}
if t==15{goto a
}
if uint32(aa-11)<4294967292{goto a
}
an= *(*int32)(unsafe.Add(a,_consts[199]))
m.T0[an].(func(*base.Module,int32,int32,int32,int32))(m,C,b,g,l)
a=m.M
ao=m.ExcPending
if ao!=0{goto l
}
a:ap=m.G0
m.G0=ap+32
return 0
b:base.Wasm_trap_unreachable()
for{}
c:y=f
g=e
z=d
goto h
d:u=d
v=e-1
n=0
goto e
f:x=w-n
goto g
j:F=0
if b!=1{goto m
}
O=i
s=F
n:P=k+s<<1
ai=int32(*_u8(a,uint32(P)))
aj=int32(*_u8(a,uint32(s+j)))
Q=int32(uint32(aj)>>4)
ak=ai&240|Q
*_u8(a,uint32(P))=uint8(ak)
R=O&Q
o:al= *_i32(a,uint32(h)+20)
t=R
l=al
goto k
m:G=i
c=k
o=F
p:H=o+j
ac=int32(*_u8(a,uint32(H)))
p=4
I=int32(uint32(ac)>>(uint(p)%32))
ad=int32(*_u8(a,uint32(c)))
J=240
ae=I|ad&J
*_u8(a,uint32(c))=uint8(ae)
K=2
L=c+K
af=int32(*_u8(a,uint32(H+1)))
N=int32(uint32(af)>>(uint(p)%32))
ag=int32(*_u8(a,uint32(L)))
ah=N|ag&J
*_u8(a,uint32(L))=uint8(ah)
q=G&I&N
r=o+K
if b&2147483646!=r{G=q
c=c+p
o=r
goto p
}
if b&A==0{R=q
goto o
}
O=q
s=r
goto n
l:return 0
}
func Fn30052(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,t,g,c,d,u,v,f,w,h,x,i,y,z int32
var A,B,C,j,b,D,k,E,F,l,G,n,H,o,p int32
var I,e int64
*_i64(a,uint32(l1))=0
*_i32(a,uint32(l1)+24)=l0
q= *_i32(a,uint32(l0)+uint32(_consts[200]))
*_i32(a,uint32(l1)+280)=q
r= *_i32(a,uint32(l0)+368)
*_i32(a,uint32(l1)+296)=r
s= *_i32(a,uint32(l0)+uint32(_consts[201]))
*_i32(a,uint32(l1)+304)=s
*_i32(a,uint32(l1)+32)=l0+88
t= *_i32(a,uint32(l0)+uint32(_consts[202]))
*_i32(a,uint32(l1)+36)=t
g= -32
c=(l1+447)&g
*_i32(a,uint32(l1)+8)=c
d=(l1+360)&g
*_i32(a,uint32(l1)+308)=d
*_i32(a,uint32(l1)+20)=c+1536
*_i32(a,uint32(l1)+16)=c+1024
*_i32(a,uint32(l1)+12)=c+512
*_i32(a,uint32(l1)+316)=d+48
*_i32(a,uint32(l1)+312)=d+32
u= *_i32(a,uint32(l0)+uint32(_consts[203]))
*_i32(a,uint32(l1)+40)=u
v= *_i32(a,uint32(l0)+uint32(_consts[204]))
*_i32(a,uint32(l1)+28)=v
I= *_i64(a,uint32(l0)+uint32(_consts[205]))
*_i64(a,uint32(l1)+320)=I
f=127
*_u8(a,uint32(d)+47)=uint8(f)
w= *_i32(a,uint32(l1)+312)
h=1
*_u8(a,uint32(w-h))=uint8(f)
x= *_i32(a,uint32(l1)+308)
*_u8(a,uint32(x-h))=uint8(f)
i= *_i32(a,uint32(l1)+308)
e= -9114861777597660799
*_i64(a,uint32(i)+8)=e
*_i64(a,uint32(i))=e
y= *_i32(a,uint32(l1)+312)
*_i64(a,uint32(y))=e
z= *_i32(a,uint32(l1)+316)
*_i64(a,uint32(z))=e
*_i32(a,uint32(l1)+160)=0
A= *_i32(a,uint32(l1)+304)
if A!=0{*_i32(a,uint32(l1)+300)=0
}else{}
B= *_i32(a,uint32(l0)+44)
C= *_i32(a,uint32(l0)+40)
j=B*C
*_i32(a,uint32(l1)+292)=j
*_i32(a,uint32(l1)+288)=j
b= *_i32(a,uint32(l1)+24)
D= *_i32(a,uint32(b)+40)
k=D<<5
if k!=0{E= *_i32(a,uint32(b)+uint32(_consts[205]))
base.MemoryFill(m,E,int32(127),k)
}else{}
F= *_i32(a,uint32(b)+40)
l=F<<2
if l!=0{G= *_i32(a,uint32(b)+uint32(_consts[203]))
base.MemoryFill(m,G,int32(0),l)
}else{}
n= *_i32(a,uint32(b)+uint32(_consts[201]))
if n==0{}else{H= *_i32(a,uint32(b)+40)
o=H<<2
if o==0{}else{base.MemoryFill(m,n,int32(0),o)
}
}
p=0
base.MemoryFill(m,l1+168,p,int32(96))
*_i32(a,uint32(l1)+284)=p
return
}
func Fn30361(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,b,z,A,B,C,D,E,F,G,d,f,H,g int32
var h,I,J,K,i,L,j,e,k,c,l,N,O,n,P,o int32
var Q,p,R,q,r,S,T,U,V,s,W,X,t,u,Y,v int32
var Z int32
var aa,ab int64
w=m.G0
x=m.G4
if w-x<65536{goto c
}
y=m.G0
m.G0=y-32
b= *_i32(a,uint32(l0)+364)
z= *_i32(a,uint32(l0)+24)
aa= *_i64(a,uint32(z))
*_i64(a,uint32(b)+32)=aa
A= *_i32(a,uint32(l0)+56)
B= *_i32(a,uint32(l0)+328)
C= *_i32(a,uint32(l0)+200)
if C==0{goto b
}
D= *_i32(a,uint32(b)+84)
if D!=0{goto b
}
E= *_i32(a,uint32(b)+88)
Fn30367(m,b,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:G= *_i32(a,uint32(l0)+272)
if 0<G{goto d
}
e:X= *_i32(a,uint32(l0)+24)
ab= *_i64(a,uint32(b)+32)
*_i64(a,uint32(X))=ab
t= *_i32(a,uint32(l0)+200)
if t!=0{goto f
}
g:Z=m.G0
m.G0=Z+32
return 1
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:d=0
f=0
h:H= *_i32(a,uint32(l0+d+276))
g=H<<2
h=b+52+g
I= *_i32(a,uint32(h))
J= *_i32(a,uint32(l1+d))
K=int32(*_i16(a,uint32(J)))
i=K>>(uint(B)%32)
*_i32(a,uint32(h))=i
L= *_i32(a,uint32(g+(l0+248)))
j=i-I
e=j>>31
k=j^e-e
c=int32(*_u8(a,uint32(k)+uint32(_consts[206])))
if A+3<c{goto i
}
j:n= *_i32(a,uint32(L)+20)
P= *_i32(a,uint32(b)+28)
if P!=0{goto k
}
q=2
r= *_i32(a,uint32(b+92+n<<(uint(q)%32)))
S= *_i32(a,uint32(r+c<<(uint(q)%32)))
T=int32(*_i8(a,uint32(c+r)+1024))
Fn30368(m,b,S,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
l:if c!=0{goto m
}
n:s=f+1
W= *_i32(a,uint32(l0)+272)
if s<W{d=d+4
f=s
goto h
}
goto e
i:l= *_i32(a,uint32(l0))
*_i32(a,uint32(l)+20)=6
N= *_i32(a,uint32(l))
m.T0[N].(func(*base.Module,int32))(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto j
k:o=2
Q= *_i32(a,uint32(b+108+n<<(uint(o)%32)))
p=Q+c<<(uint(o)%32)
R= *_i32(a,uint32(p))
*_i32(a,uint32(p))=R+1
goto l
m:Fn30368(m,b,e^k,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto n
f:u= *_i32(a,uint32(b)+84)
if u!=0{goto o
}
Y= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=(Y+1)&7
v=t
p: *_i32(a,uint32(b)+84)=v-1
goto g
o:v=u
goto p
}
func Fn30756(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,l,y,g,h,z,b,A,i,B,C,n,d,D int32
var c,E,t,F,G,H,j,I,u,J,K,o,L,N,O,P int32
var Q,p,R,S,q,k,T,U,V,r,s,e,W int32
var f int64
v=m.G0
w=m.G4
if v-w<65536{goto h
}
x=m.G0
m.G0=x-32
if l0==0{goto i
}
l= *_i32(a,uint32(l0)+96)
if l==0{goto j
}
y= *_i32(a,uint32(l)+12)
g= *_i32(a,uint32(y)+44)
if g<=0{goto k
}
h= *_i32(a,uint32(l)+8)
z= *_i32(a,uint32(h)+4)
b=m.T0[z].(func(*base.Module,int32,int32)int32)(m,h,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b==0{goto l
}
if g!=0{goto m
}
n: *_i32(a,uint32(b)+4)=l0
i= *_i32(a,uint32(l0)+96)
B= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b))=B
C= *_i32(a,uint32(i)+12)
n=64
d= *_i32(a,uint32(i)+8)
D= *_i32(a,uint32(d)+4)
c=m.T0[D].(func(*base.Module,int32,int32)int32)(m,d,44)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if c==0{k=n
goto c
}
t=0
*_i32(a,uint32(c)+40)=t
f=0
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c))=f
*_i32(a,uint32(b)+156)=c
F= *_i32(a,uint32(i))
G=int32(*_u8(a,uint32(F)+1))
if G&2==t{goto o
}
p:u= *_i32(a,uint32(C)+64)
if u!=0{goto q
}
o=0
r:L= *_i32(a,uint32(b)+4)
N=int32(*_u8(a,uint32(L)+10))
if N&1!=0{goto e
}
if o==0{goto f
}
k=o
c:Fn30757(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(h)+8)
m.T0[U].(func(*base.Module,int32,int32))(m,h,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e=k
b:W=m.G0
m.G0=W+32
return e
h:base.Wasm_trap_unreachable()
for{}
i:e=35
goto b
j:e=6
goto b
d:e=s
goto b
g:if l1==0{s=r
goto d
}
*_i32(a,uint32(l1))=0
e=r
goto b
k:r=6
goto g
a:return 0
l:r=64
goto g
m:base.MemoryFill(m,b,int32(0),g)
goto n
f:S= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(b)+8)=S
*_i32(a,uint32(l0)+84)=b
q=0
if l1==q{s=q
goto d
}
*_i32(a,uint32(l1))=b
s=q
goto d
e:Q= *_i32(a,uint32(d)+4)
p=m.T0[Q].(func(*base.Module,int32,int32)int32)(m,d,68)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if p==0{k=n
goto c
}
base.MemoryFill(m,p,int32(0),int32(68))
*_i32(a,uint32(b)+152)=p
goto f
s:O= *_i32(a,uint32(b)+4)
P=int32(*_u8(a,uint32(O)+10))
if P&1==0{k=n
goto c
}
goto e
o:H= *_i32(a,uint32(d)+4)
j=m.T0[H].(func(*base.Module,int32,int32)int32)(m,d,96)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if j==0{goto s
}
base.MemoryFill(m,j+4,int32(0),int32(92))
*_i32(a,uint32(c))=j
*_i32(a,uint32(j))=d
goto p
q:J=m.T0[u].(func(*base.Module,int32)int32)(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
o=J
goto r
}
func Fn30892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,x,l,b,y,n,z,A,f,o,g,B,C,D,E,F int32
var G,H,I,p,q,J,K,r,s,h,t,u,L,N,v,e int32
var i,w,O,P,Q,R,S,T,U,V,j,k,W,X,Y,Z int32
var c int32
d=0
x=m.G0
l=16
b=x-l
m.G0=b
y= *_i32(a,uint32(l0)+4)
n=y&2147418112
if l3&l!=0{goto f
}
if n==0{goto g
}
h:N=int32(*_u8(a,uint32(l0)+788))
if N&2!=0{goto c
}
c=7
a:m.G0=b+16
return c
f:if n==0{goto i
}
j:A=int32(*_u8(a,uint32(l0)+788))
if A&16==0{c=7
goto a
}
k:if l2==0{c=d
goto a
}
f=l1
o=l2
g=l4
l:B=int32(*_u8(a,uint32(l0)+305))
if B!=0{goto m
}
G=int32(*_u16(a,uint32(l0)+388))
if G!=65535{goto n
}
J=int32(*_i16(a,uint32(l0)+220))
K=int32(*_i16(a,uint32(l0)+222))
r=J-K
s=r>>31
h=r^s-s
d: *_i32(a,uint32(g))=h
t=1
u=o-t
if u!=0{f=f+t
o=u
g=g+4
goto l
}
c=d
goto a
i:z=int32(*_u8(a,uint32(l0)+9))
if z&128==0{goto k
}
goto j
m:C= *_i32(a,uint32(l0)+580)
D= *_i32(a,uint32(C)+168)
m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,1,f,b+14,b+12)
a=m.M
E=m.ExcPending
if E==0{F=int32(*_u16(a,uint32(b)+12))
h=F
goto d
}
b:return 0
n:H=int32(*_i16(a,uint32(l0)+458))
I=int32(*_i16(a,uint32(l0)+460))
p=H-I
q=p>>31
h=p^q-q
goto d
c:if l2==0{goto o
}
v=0
if l2==1{k=v
goto e
}
e=l4
i=v
p:w=l1+i
O= *_i32(a,uint32(l0)+580)
P= *_i32(a,uint32(O)+168)
m.T0[P].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,0,w,b+10,b+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
R=int32(*_u16(a,uint32(b)+8))
*_i32(a,uint32(e))=R
S= *_i32(a,uint32(l0)+580)
T= *_i32(a,uint32(S)+168)
m.T0[T].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,0,w+1,b+10,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
V=int32(*_u16(a,uint32(b)+8))
*_i32(a,uint32(e+4))=V
j=i+2
if l2&-2!=j{e=e+8
i=j
goto p
}
if l2&1!=0{k=j
goto e
}
c=d
goto a
g:L=int32(*_u8(a,uint32(l0)+9))
if L&128==0{goto c
}
goto h
o:c=d
goto a
e:W= *_i32(a,uint32(l0)+580)
X= *_i32(a,uint32(W)+168)
m.T0[X].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,0,l1+k,b+10,b+8)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
Z=int32(*_u16(a,uint32(b)+8))
*_i32(a,uint32(l4+k<<2))=Z
c=d
goto a
}
func Fn31394(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var j,bH,bI,bJ,c,bK,I,bL,J,e,aB,aC,a,k,K,L int32
var f,h,l,N,O,bM,P,aD,aE,Q,g,R,i,n,S,bN int32
var T,aF,U,V,o,p,bO,W,X,aG,Y,aH,aI,Z,aa,bP int32
var ab,aJ,aK,ac,bQ,ad,aL,ae,af,q,r,bR,ag,ah,aM,ai int32
var aN,aO,aj,ak,bS,al,aP,s,am,bT,an,aQ,ao,ap,t,u int32
var bU,aq,ar,aR,as,aS,aT,at,au,bV,av,aU,aw,ax,bW,ay int32
var aV,d,az,bX,aA,aW,aX int32
var aY,v,bY,aZ,a0,a1,w,a2,a3,bZ,a4,x,a5,a6,b0,a7 int64
var y,a8,a9,ba,bb,b1,bc,z,bd,be,b2,bf,A,bg,bh,b3 int64
var bi,B,bj,bk,bl,bm,b4,bn,C,bo,bp,b5,bq,D,br,bs int64
var b6,bt,E,bu,bv,bw,bx,b7,by,F,bz,bA,b8,bB,G,bC int64
var bD,b9,bE,H,bF,bG,ca int64
_,_,_=bO,bR,bU
j=0
bH= *(*int32)(unsafe.Add(b,uint32(l1)+88))
bI=int32(*(*uint16)(unsafe.Add(b,uint32(bH)+12)))
bJ= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c= *(*int32)(unsafe.Add(b,uint32(bJ)+388))
bK=int32(*(*uint16)(unsafe.Add(b,uint32(l1)+68)))
I=bK<<16
aY=base.I64_extend_i32_s(I)
bL=base.B2i32(I<j)
if I<j{goto d
}
v=aY
e:if v==0{goto f
}
bY=base.I64_div_u_s(base.I64_extend_i32_s(int32(65536000))<<16+int64(uint64(v)>>1),v)
J=base.I32_wrap_i64(bY)
g:if 0^bL!=0{goto h
}
e=J
i:if 655<=e{goto j
}
aX=j
k:return aX
d:v=0-aY
goto e
f:J=2147483647
goto g
h:e=j-J
goto i
j:aB=262144
aC=bI<<16
if aC<=aB{goto l
}
a=aC
m:k= *(*int32)(unsafe.Add(b,uint32(c)+48))
K= *(*int32)(unsafe.Add(b,uint32(c)+24))
L= *(*int32)(unsafe.Add(b,uint32(c)+28))
if l2<=0{goto n
}
aZ=base.I64_extend_i32_s(l2<<16)*base.I64_extend_i32_u(e)
f=base.I32_wrap_i64(int64(uint64(aZ>>63+aZ+32768)>>16))
o:if 15<=base.I32_clz(a)^31-base.I32_clz(f){goto p
}
a0=base.I64_extend_i32_s(f)*base.I64_extend_i32_u(a)
h=base.I32_wrap_i64(int64(uint64(a0>>63+a0+32768)>>16))
q:l=K<<16
if h<l{goto r
}
aE= *(*int32)(unsafe.Add(b,uint32(c)+52))
Q= *(*int32)(unsafe.Add(b,uint32(c)+44))
g= *(*int32)(unsafe.Add(b,uint32(c)+40))
R= *(*int32)(unsafe.Add(b,uint32(c)+36))
i= *(*int32)(unsafe.Add(b,uint32(c)+32))
n=i<<16
if h<n{goto s
}
aK=g<<16
if aK<=h{goto t
}
u:ac=0
bf=base.I64_extend_i32_s(a)
bQ=base.B2i32(a<ac)
if a<ac{goto v
}
A=bf
w:if A==0{goto x
}
bg=base.I64_extend_i32_s(n)
if n<0{goto y
}
bh=bg
z:b3=base.I64_div_u_s(bh<<16+int64(uint64(A)>>1),A)
ad=base.I32_wrap_i64(b3)
A:if base.B2i32(n<0)^bQ!=0{goto B
}
aL=ad
C:if i==g{goto D
}
ae=f-aL
af=Q-R
q=g-i
r=0
bi=base.I64_extend_i32_s(q)
bR=base.B2i32(q<r)
if q<r{goto E
}
B=bi
F:if B==0{goto G
}
bj=base.I64_extend_i32_s(af)
if af<0{goto H
}
bk=bj
I:bl=base.I64_extend_i32_s(ae)
if ae<0{goto J
}
bm=bl
K:b4=base.I64_div_u_s(bk*bm+int64(uint64(B)>>1),B)
ag=base.I32_wrap_i64(b4)
L:ah=0
aM=ae>>31|1
if af<ah{goto M
}
ai=aM
N:if q<r{goto O
}
aN=ai
P:if aN<0{goto Q
}
aO=ag
R:aj=R<<16
ak=0
bn=base.I64_extend_i32_s(a)
bS=base.B2i32(a<ak)
if a<ak{goto S
}
C=bn
T:if C==0{goto U
}
bo=base.I64_extend_i32_s(aj)
if aj<0{goto V
}
bp=bo
W:b5=base.I64_div_u_s(bp<<16+int64(uint64(C)>>1),C)
al=base.I32_wrap_i64(b5)
X:if base.B2i32(aj<0)^bS!=0{goto Y
}
aP=al
Z:d=aO+aP
a:az=0
bE=base.I64_extend_i32_s(e)
bX=base.B2i32(e<az)
if e<az{goto aa
}
H=bE
ab:if H==0{goto ac
}
bF=base.I64_extend_i32_s(d)
if d<0{goto ad
}
bG=bF
ae:ca=base.I64_div_u_s(bG<<16+int64(uint64(H)>>1),H)
aA=base.I32_wrap_i64(ca)
af:if base.B2i32(d<0)^bX!=0{goto ag
}
aW=aA
ah:aX=aW
goto k
l:a=aB
goto m
n:f=4915200
goto o
p:h=k<<16
goto q
r:N=L<<16
O=0
a1=base.I64_extend_i32_s(a)
bM=base.B2i32(a<O)
if a<O{goto ai
}
w=a1
aj:if w==0{goto ak
}
a2=base.I64_extend_i32_s(N)
if N<0{goto al
}
a3=a2
am:bZ=base.I64_div_u_s(a3<<16+int64(uint64(w)>>1),w)
P=base.I32_wrap_i64(bZ)
an:if base.B2i32(N<0)^bM!=0{goto ao
}
aD=P
ap:d=aD
goto a
ai:w=0-a1
goto aj
ak:P=2147483647
goto an
al:a3=0-a2
goto am
ao:aD=O-P
goto ap
b:aw=aE<<16
ax=0
bB=base.I64_extend_i32_s(a)
bW=base.B2i32(a<ax)
if a<ax{goto aq
}
G=bB
ar:if G==0{goto as
}
bC=base.I64_extend_i32_s(aw)
if aw<0{goto at
}
bD=bC
au:b9=base.I64_div_u_s(bD<<16+int64(uint64(G)>>1),G)
ay=base.I32_wrap_i64(b9)
av:if base.B2i32(aw<0)^bW!=0{goto aw
}
aV=ay
ax:d=aV
goto a
c:am=0
bq=base.I64_extend_i32_s(a)
bT=base.B2i32(a<am)
if a<am{goto ay
}
D=bq
az:if D==0{goto aA
}
br=base.I64_extend_i32_s(s)
if s<0{goto aB
}
bs=br
aC:b6=base.I64_div_u_s(bs<<16+int64(uint64(D)>>1),D)
an=base.I32_wrap_i64(b6)
aD:if base.B2i32(s<0)^bT!=0{goto aE
}
aQ=an
aF:if g==k{goto b
}
ao=f-aQ
ap=aE-Q
t=k-g
u=0
bt=base.I64_extend_i32_s(t)
bU=base.B2i32(t<u)
if t<u{goto aG
}
E=bt
aH:if E==0{goto aI
}
bu=base.I64_extend_i32_s(ap)
if ap<0{goto aJ
}
bv=bu
aK:bw=base.I64_extend_i32_s(ao)
if ao<0{goto aL
}
bx=bw
aM:b7=base.I64_div_u_s(bv*bx+int64(uint64(E)>>1),E)
aq=base.I32_wrap_i64(b7)
aN:ar=0
aR=ao>>31|1
if ap<ar{goto aO
}
as=aR
aP:if t<u{goto aQ
}
aS=as
aR:if aS<0{goto aS
}
aT=aq
aT:at=Q<<16
au=0
by=base.I64_extend_i32_s(a)
bV=base.B2i32(a<au)
if a<au{goto aU
}
F=by
aV:if F==0{goto aW
}
bz=base.I64_extend_i32_s(at)
if at<0{goto aX
}
bA=bz
aY:b8=base.I64_div_u_s(bA<<16+int64(uint64(F)>>1),F)
av=base.I32_wrap_i64(b8)
aZ:if base.B2i32(at<0)^bV!=0{goto a0
}
aU=av
a1:d=aT+aU
goto a
t:if k<<16<=h{goto b
}
s=aK
goto c
s:S=0
a4=base.I64_extend_i32_s(a)
bN=base.B2i32(a<S)
if a<S{goto a2
}
x=a4
a3:if x==0{goto a4
}
a5=base.I64_extend_i32_s(l)
if l<0{goto a5
}
a6=a5
a6:b0=base.I64_div_u_s(a6<<16+int64(uint64(x)>>1),x)
T=base.I32_wrap_i64(b0)
a7:if base.B2i32(l<0)^bN!=0{goto a8
}
aF=T
a9:if i==K{goto u
}
U=f-aF
V=R-L
o=i-K
p=0
a7=base.I64_extend_i32_s(o)
bO=base.B2i32(o<p)
if o<p{goto ba
}
y=a7
bb:if y==0{goto bc
}
a8=base.I64_extend_i32_s(V)
if V<0{goto bd
}
a9=a8
be:ba=base.I64_extend_i32_s(U)
if U<0{goto bf
}
bb=ba
bg:b1=base.I64_div_u_s(a9*bb+int64(uint64(y)>>1),y)
W=base.I32_wrap_i64(b1)
bh:X=0
aG=U>>31|1
if V<X{goto bi
}
Y=aG
bj:if o<p{goto bk
}
aH=Y
bl:if aH<0{goto bm
}
aI=W
bn:Z=L<<16
aa=0
bc=base.I64_extend_i32_s(a)
bP=base.B2i32(a<aa)
if a<aa{goto bo
}
z=bc
bp:if z==0{goto bq
}
bd=base.I64_extend_i32_s(Z)
if Z<0{goto br
}
be=bd
bs:b2=base.I64_div_u_s(be<<16+int64(uint64(z)>>1),z)
ab=base.I32_wrap_i64(b2)
bt:if base.B2i32(Z<0)^bP!=0{goto bu
}
aJ=ab
bv:d=aI+aJ
goto a
a2:x=0-a4
goto a3
a4:T=2147483647
goto a7
a5:a6=0-a5
goto a6
a8:aF=S-T
goto a9
ba:y=0-a7
goto bb
bc:W=2147483647
goto bh
bd:a9=0-a8
goto be
bf:bb=0-ba
goto bg
bi:Y=X-aG
goto bj
bk:aH=X-Y
goto bl
bm:aI=p-W
goto bn
bo:z=0-bc
goto bp
bq:ab=2147483647
goto bt
br:be=0-bd
goto bs
bu:aJ=aa-ab
goto bv
v:A=0-bf
goto w
x:ad=2147483647
goto A
y:bh=0-bg
goto z
B:aL=ac-ad
goto C
D:s=g<<16
goto c
E:B=0-bi
goto F
G:ag=2147483647
goto L
H:bk=0-bj
goto I
J:bm=0-bl
goto K
M:ai=ah-aM
goto N
O:aN=ah-ai
goto P
Q:aO=r-ag
goto R
S:C=0-bn
goto T
U:al=2147483647
goto X
V:bp=0-bo
goto W
Y:aP=ak-al
goto Z
ay:D=0-bq
goto az
aA:an=2147483647
goto aD
aB:bs=0-br
goto aC
aE:aQ=am-an
goto aF
aG:E=0-bt
goto aH
aI:aq=2147483647
goto aN
aJ:bv=0-bu
goto aK
aL:bx=0-bw
goto aM
aO:as=ar-aR
goto aP
aQ:aS=ar-as
goto aR
aS:aT=u-aq
goto aT
aU:F=0-by
goto aV
aW:av=2147483647
goto aZ
aX:bA=0-bz
goto aY
a0:aU=au-av
goto a1
aq:G=0-bB
goto ar
as:ay=2147483647
goto av
at:bD=0-bC
goto au
aw:aV=ax-ay
goto ax
aa:H=0-bE
goto ab
ac:aA=2147483647
goto af
ad:bG=0-bF
goto ae
ag:aW=az-aA
goto ah
}
func Fn31470(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,v,w,b,d,h,x,y,i,c,z,A,B,C,e,D int32
var E,n,o,F,p,G,j,q,H,I,J,K,L,N,O,r int32
var P,f,Q,R,S,T,U,V,W,s,X,g,t,Y,Z int32
var k,l,aa,ab,ac int64
u=m.G0
v=m.G4
if u-v<65536{goto g
}
w=m.G0
b=w-96
m.G0=b
*_i32(a,uint32(b)+92)=0
d=b+68
if d!=0{goto h
}
i:h= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(l1)+72)
y= *_i32(a,uint32(l0)+16)
if x!=y{goto j
}
if l2!=5{goto k
}
if l3!=0{goto l
}
i=0
c=l1+76
z= *_i32(a,uint32(c))
if z==i{f=i
goto e
}
A= *_i32(a,uint32(l1)+84)
if A==0{f=i
goto e
}
B= *_i32(a,uint32(l1)+156)
C=int32(*_u8(a,uint32(B)+4))
if C&1==0{goto m
}
e=b+68
if e!=0{goto n
}
o:D=2
*_u8(a,uint32(b)+86)=uint8(D)
E=255
*_u16(a,uint32(b)+84)=uint16(E)
n= *_i32(a,uint32(l0)+64)
o=n<<1
F= *_i32(a,uint32(l1)+76)
p=o+F
*_i32(a,uint32(b)+68)=p
G= *_i32(a,uint32(l1)+80)
j=G+o
*_i32(a,uint32(b)+72)=j
*_i32(a,uint32(b)+76)=j
q=0
H=Fn30732(m,h,j,q,p,q,b+92)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+80)=H
J= *_i32(a,uint32(b)+92)
if J!=0{goto c
}
*_i32(a,uint32(b)+20)=8
*_i32(a,uint32(b)+16)=c
K= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+60)=K
L=int32(*_u16(a,uint32(l0)+68))
*_u16(a,uint32(b)+64)=uint16(L)
*_i32(a,uint32(b)+12)=b+68
N= *_i32(a,uint32(l0)+52)
O= *_i32(a,uint32(l0)+56)
r=m.T0[O].(func(*base.Module,int32,int32)int32)(m,N,b+12)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+92)=r
if r!=0{goto c
}
f=n
e:Q= *_i32(a,uint32(l1)+156)
R=int32(*_u8(a,uint32(Q)+4))
if R&1!=0{goto p
}
f:aa= *_i64(a,uint32(b)+84)
*_i64(a,uint32(c)+16)=aa
ab= *_i64(a,uint32(b)+76)
*_i64(a,uint32(c)+8)=ab
ac= *_i64(a,uint32(b)+68)
*_i64(a,uint32(c))=ac
U= *_i32(a,uint32(l1)+104)
*_i32(a,uint32(l1)+104)=U+f
V= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l1)+100)=V-f
W= *_i32(a,uint32(b)+80)
if W==0{goto d
}
s= *_i32(a,uint32(l1)+156)
X= *_i32(a,uint32(s)+4)
*_i32(a,uint32(s)+4)=X|1
d:Z= *_i32(a,uint32(b)+92)
m.G0=b+96
return Z
g:base.Wasm_trap_unreachable()
for{}
h:k=0
*_i64(a,uint32(d)+16)=k
*_i64(a,uint32(d)+8)=k
*_i64(a,uint32(d))=k
goto i
c:t= *_i32(a,uint32(b)+80)
if t==0{goto d
}
Fn30730(m,h,t)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto d
b: *_i32(a,uint32(b)+92)=g
goto c
j:g=18
goto b
k:g=19
goto b
l:g=7
goto b
m:g=6
goto b
n:l=0
*_i64(a,uint32(e)+16)=l
*_i64(a,uint32(e)+8)=l
*_i64(a,uint32(e))=l
goto o
a:return 0
p:S= *_i32(a,uint32(l1)+88)
Fn30730(m,h,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto f
goto f
}
func Fn31896(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aJ,aK,aL,b,aM,aN,aO,h,aa,aP,ab,i,ac,G,aQ,aR int32
var v,aS,ad,H,aT,aU,j,w,ae,I,af,aV,ag,aW,aX,ah int32
var ai,aj,ak,J,aY,aZ,a0,a1,a2,a3,k,al,a4,am,l,an int32
var K,a5,a6,x,a7,ao,L,a8,a9,n,y,ap,N,aq,ba,ar int32
var bb,bc,as,at,au,d,av,O,bd,be,bf,o,z,bg,P,bh int32
var bi,bj,bk,bl,c,e,bm,A,bn,bo,bp,bq,br,g,B,aw int32
var bs,bt,bu,bv,bw,p,Q,bx,ax,q,ay,R,by,bz,C,bA int32
var S,bB,bC,r,D,az,T,aA,bD,aB,bE,bF,aC,U,s,f int32
var V,bG,aD,t,aE,W,bH,bI,E,bJ,X,bK,bL,u,F,aF int32
var Y,aG,bM,aH,bN,bO,aI,Z int32
_,_=bt,bv
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto o
}
aL=m.G0
b=aL-128
m.G0=b
*_i32(a,uint32(b)+116)=l1
aM= *_i32(a,uint32(l2))
aN= *_i32(a,uint32(aM)+44)
m.T0[aN].(func(*base.Module,int32,int32,int32))(m,b+92,l2,l4)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
h=b+92
aa=0
aP= *_i32(a,uint32(h)+16)
if aP<=aa{ai=aa
goto p
}
ab= *_i32(a,uint32(h))
if ab!=0{goto q
}
v= *_i32(a,uint32(l2)+4)
aS= *_i32(a,uint32(h)+4)
ad=0
H= *_i32(a,uint32(aS+ad))
if ad<=H{goto r
}
aU= *_i32(a,uint32(v)+12)
j=v
w=aU+H&2147483647
b: *_i32(a,uint32(b+116))=w
ae= *_i32(a,uint32(h)+8)
if ae!=0{goto s
}
aW= *_i32(a,uint32(h)+12)
aX= *_i32(a,uint32(aW+0))
ah=aX
t: *_i32(a,uint32(l2)+12)=ah
ai=1
p:if ai!=0{goto u
}
v:m.G0=b+128
return
o:base.Wasm_trap_unreachable()
for{}
a:return
q:i= *_i32(a,uint32(l2)+4)
ac= *_i32(a,uint32(i)+20)
G=int32(*_u16(a,uint32(ab+0)))
if!(G<ac){aR= *_i32(a,uint32(i)+12)
j=i
w=aR+G-ac
goto b
}
aQ= *_i32(a,uint32(i)+4)
j=i
w=aQ+G
goto b
r:aT= *_i32(a,uint32(v)+4)
j=v
w=aT+H
goto b
s:I=int32(*_u16(a,uint32(ae+0)))
af= *_i32(a,uint32(j)+32)
if af<=I{goto w
}
ag=I
x:ah=ag|1610612736
goto t
w:aV= *_i32(a,uint32(j)+28)
ag=aV+(I-af)
goto x
u:aj=0
y:ak= *_i32(a,uint32(b)+116)
J=Fn37990(m,ak,25838421)
a=m.M
if J==0{goto z
}
aZ=Fn37990(m,ak,25838436)
a=m.M
if aZ!=0{goto g
}
a0=1
*_u8(a,uint32(l0)+9)=uint8(a0)
A:a1= *_i32(a,uint32(l2))
a2= *_i32(a,uint32(a1)+44)
m.T0[a2].(func(*base.Module,int32,int32,int32))(m,b+68,l2,l4)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
k=b+68
al=0
a4= *_i32(a,uint32(k)+16)
if a4<=al{at=al
goto B
}
am= *_i32(a,uint32(k))
if am!=0{goto C
}
x= *_i32(a,uint32(l2)+4)
a7= *_i32(a,uint32(k)+4)
ao=0
L= *_i32(a,uint32(a7+ao))
if ao<=L{goto D
}
a9= *_i32(a,uint32(x)+12)
n=x
y=a9+L&2147483647
c: *_i32(a,uint32(b+116))=y
ap= *_i32(a,uint32(k)+8)
if ap!=0{goto E
}
bb= *_i32(a,uint32(k)+12)
bc= *_i32(a,uint32(bb+0))
as=bc
F: *_i32(a,uint32(l2)+12)=as
at=1
B:if at==0{goto g
}
if J!=0{goto G
}
au=2040
H:d=1
I:av=0
O= *_i32(a,uint32(b)+116)
bd=Fn37990(m,O,25838450)
a=m.M
if bd==av{o=av
goto h
}
be=Fn37990(m,O,25838464)
a=m.M
if be==0{o=1
goto h
}
bf=Fn37990(m,O,25838481)
a=m.M
if bf!=0{goto i
}
o=2
h:z= *_i32(a,uint32(l0)+4)
bg= *_i32(a,uint32(l4))
if 0<bg{P=z+1860
goto j
}
if J==0{P=z+o<<6+2040
goto j
}
P=z+o<<6+2232
j:bh=int32(*_u16(a,uint32(P)+4))
if 31<uint32(bh){goto i
}
*_i32(a,uint32(b)+124)=0
bi= *_i32(a,uint32(l2))
bj= *_i32(a,uint32(bi)+16)
bk=m.T0[bj].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+124,l4)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(b)+120)=bk
c=b+4
e= *_i32(a,uint32(b)+124)
bm=8
*_u16(a,uint32(c)+4)=uint16(bm)
*_i32(a,uint32(c))=26254004
A= *_i32(a,uint32(b+120))
if A==0{goto J
}
if e< -1{goto d
}
if 0&base.B2i32(e== -1)!=0{goto d
}
if e== -1{goto K
}
bo=int32(*_u16(a,uint32(A+e<<1)))
if bo!=0{goto d
}
g=e
B=8
k:if g<=1023{goto L
}
*_i32(a,uint32(c)+8)=g
aw=B| -32
M: *_i32(a,uint32(c)+16)=A
*_u16(a,uint32(c)+4)=uint16(aw)
*_i32(a,uint32(c)+12)=g+1
l:bs= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b))=bs
bt=Fn35527(m,z+au+o<<6,c)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=Fn35521(m,c)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
i:p=b+68
Q=0
if d<Q{U=Q
goto m
}
bx= *_i32(a,uint32(p)+16)
if bx<=d{U=Q
goto m
}
ax= *_i32(a,uint32(p))
if ax!=0{goto N
}
C= *_i32(a,uint32(l2)+4)
bA= *_i32(a,uint32(p)+4)
S= *_i32(a,uint32(bA+d<<2))
if 0<=S{goto O
}
bC= *_i32(a,uint32(C)+12)
r=C
D=bC+S&2147483647
e: *_i32(a,uint32(b+116))=D
az= *_i32(a,uint32(p)+8)
if az!=0{goto P
}
bE= *_i32(a,uint32(p)+12)
bF= *_i32(a,uint32(bE+d<<2))
aC=bF
Q: *_i32(a,uint32(l2)+12)=aC
U=1
m:if U!=0{d=d+1
goto I
}
g:s=b+92
f=aj+1
V=0
if f<V{Z=V
goto n
}
bG= *_i32(a,uint32(s)+16)
if bG<=f{Z=V
goto n
}
aD= *_i32(a,uint32(s))
if aD!=0{goto R
}
E= *_i32(a,uint32(l2)+4)
bJ= *_i32(a,uint32(s)+4)
X= *_i32(a,uint32(bJ+f<<2))
if 0<=X{goto S
}
bL= *_i32(a,uint32(E)+12)
u=E
F=bL+X&2147483647
f: *_i32(a,uint32(b+116))=F
aF= *_i32(a,uint32(s)+8)
if aF!=0{goto T
}
bN= *_i32(a,uint32(s)+12)
bO= *_i32(a,uint32(bN+f<<2))
aI=bO
U: *_i32(a,uint32(l2)+12)=aI
Z=1
n:if Z!=0{aj=f
goto y
}
goto v
z:aY=1
*_u8(a,uint32(l0)+8)=uint8(aY)
goto A
C:l= *_i32(a,uint32(l2)+4)
an= *_i32(a,uint32(l)+20)
K=int32(*_u16(a,uint32(am+0)))
if!(K<an){a6= *_i32(a,uint32(l)+12)
n=l
y=a6+K-an
goto c
}
a5= *_i32(a,uint32(l)+4)
n=l
y=a5+K
goto c
D:a8= *_i32(a,uint32(x)+4)
n=x
y=a8+L
goto c
E:N=int32(*_u16(a,uint32(ap+0)))
aq= *_i32(a,uint32(n)+32)
if aq<=N{goto V
}
ar=N
W:as=ar|1610612736
goto F
V:ba= *_i32(a,uint32(n)+28)
ar=ba+(N-aq)
goto W
G:au=2232
goto H
J:bn=2
*_u16(a,uint32(c)+4)=uint16(bn)
goto l
K:if e!= -1{g=e
B=8
goto k
}
bq=Fn35766(m,A)
a=m.M
br=int32(*_u16(a,uint32(c)+4))
g=bq
B=br
goto k
d:bp=1
*_u16(a,uint32(c)+4)=uint16(bp)
*_i64(a,uint32(c)+12)=0
goto l
L:aw=B&31|g<<5
goto M
N:q= *_i32(a,uint32(l2)+4)
ay= *_i32(a,uint32(q)+20)
R=int32(*_u16(a,uint32(ax+d<<1)))
if!(R<ay){bz= *_i32(a,uint32(q)+12)
r=q
D=bz+R-ay
goto e
}
by= *_i32(a,uint32(q)+4)
r=q
D=by+R
goto e
O:bB= *_i32(a,uint32(C)+4)
r=C
D=bB+S
goto e
P:T=int32(*_u16(a,uint32(az+d<<1)))
aA= *_i32(a,uint32(r)+32)
if aA<=T{goto X
}
aB=T
Y:aC=aB|1610612736
goto Q
X:bD= *_i32(a,uint32(r)+28)
aB=bD+(T-aA)
goto Y
R:t= *_i32(a,uint32(l2)+4)
aE= *_i32(a,uint32(t)+20)
W=int32(*_u16(a,uint32(aD+f<<1)))
if!(W<aE){bI= *_i32(a,uint32(t)+12)
u=t
F=bI+W-aE
goto f
}
bH= *_i32(a,uint32(t)+4)
u=t
F=bH+W
goto f
S:bK= *_i32(a,uint32(E)+4)
u=E
F=bK+X
goto f
T:Y=int32(*_u16(a,uint32(aF+f<<1)))
aG= *_i32(a,uint32(u)+32)
if aG<=Y{goto Z
}
aH=Y
aa:aI=aH|1610612736
goto U
Z:bM= *_i32(a,uint32(u)+28)
aH=bM+(Y-aG)
goto aa
}
func Fn31997(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,b,l,c,d,e,v,O,P,f,Q,g,w,R,x,S int32
var T,y,z,U,V,W,A,n,X,B,h,Y,C,o,Z,D int32
var i,p,E,aa,q,F,G,H,r,I,j,ab,J,K,k,s int32
var t,ac,ad,u,ae,af,L int32
_,_,_,_=S,U,ac,ae
N=m.G0
b=N-3488
m.G0=b
*_i32(a,uint32(b)+276)=25840696
l= -3200
d:c=b+276+l
d=2
*_u16(a,uint32(c+3464))=uint16(d)
e=26254004
*_i32(a,uint32(c+3460))=e
*_u16(a,uint32(c+3400))=uint16(d)
*_i32(a,uint32(c+3396))=e
*_u16(a,uint32(c+3336))=uint16(d)
*_i32(a,uint32(c+3332))=e
*_u16(a,uint32(c+3272))=uint16(d)
*_i32(a,uint32(c+3268))=e
*_u16(a,uint32(c+3208))=uint16(d)
*_i32(a,uint32(c+3204))=e
v=l+320
if v!=0{l=v
goto d
}
*_i64(a,uint32(b)+3480)=0
*_i32(a,uint32(b))=25840716
base.MemoryFill(m,b+68,int32(0),int32(65))
Fn31995(m,b+136,l1,b+276,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=m.G0
f=P-16
m.G0=f
Q=2
*_u16(a,uint32(l0)+4)=uint16(Q)
*_i32(a,uint32(l0))=26254004
g=0
e:w=int32(*_i8(a,uint32(g+(b+84))))
if 0<w{goto f
}
g:z=g+1
if z!=16{g=z
goto e
}
U=Fn35527(m,l0,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=int32(*_u8(a,uint32(b)+132))
if W==0{goto b
}
A=97
n=0
X= *_i32(a,uint32(l0)+8)
B=int32(*_i16(a,uint32(l0)+4))
if B<n{goto h
}
h=B>>5
i:Y= *_i32(a,uint32(l0)+16)
C=int32(*_u16(a,uint32(l0)+4))
if C&2!=0{goto j
}
o=Y
k:Z= *_i32(a,uint32(l0)+8)
D=base.I32_extend16_s(C)
if D<0{goto l
}
i=D>>5
m:if n<i{goto n
}
p=i
o:E=0
aa=m.G0
q=aa-16
m.G0=q
*_u16(a,uint32(q)+14)=uint16(A)
F=i-p
if h<F{goto p
}
G=F
q:H=0
if H<=h{goto r
}
r=H
s:if r<=0{k=E
goto c
}
I=r<<1
j=o+p<<1
t:ab=int32(*_u16(a,uint32(j)))
if A==ab{goto u
}
J=2
K=I-J
if K!=0{I=K
j=j+J
goto t
}
k=E
c:m.G0=q+16
if k!=0{goto v
}
s= -1
w:if s<0{goto b
}
t=0
ac=Fn35518(m,l0,s,1,t,t,t)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b:m.G0=f+16
*_i32(a,uint32(b)+276)=25840696
u=3140
x:ae=Fn35521(m,b+276+u)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
L=u+ -64
if L!= -60{u=L
goto x
}
m.G0=b+3488
return
a:return
f:R=int32(*_i8(a,uint32(g+(b+68))))
x=w
y: *_u16(a,uint32(f)+14)=uint16(R)
S=Fn35502(m,l0,f+14,0,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
y=x-1
if y!=0{x=y
goto y
}
goto g
h:h=X
goto i
j:o=l0+6
goto k
l:i=Z
goto m
n:p=n
goto o
p:G=h
goto q
r:r=G
goto s
u:k=j
goto c
v:s=(k-o)>>1
goto w
}
func Fn33429(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var v,b,w,x,y,z,A,B,g,C,D,E,F,G,k,c int32
var H,I,l,h,J,K,L,N,O,P,n,Q,o,R,S,T int32
var U,V,i,W,p,X,Y,Z,aa,q,d,ab,ac,r,j,ad int32
var ae,af,ag,ah,ai int32
var s,e,t,u,f float64
v=m.G0
b=v-16
m.G0=b
w= *_i32(a,uint32(l6))
if 0<w{goto a
}
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+32)
z=m.T0[y].(func(*base.Module,int32)int32)(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l4))=z
B=m.G0
g=B-16
m.G0=g
C= *_i32(a,uint32(l6))
if 0<C{goto d
}
s=float64(8.64e+07)
e=base.F64_floor(base.F64_div(l1,s))
*_i32(a,uint32(b+8))=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(l1),base.F64_mul(e,s)))
if base.F64_lt(e,float64(-2.147483648e+09))|base.F64_gt(e,float64(2.147483647e+09))!=0{goto h
}
Fn32144(m,base.I32_trunc_sat_f64_s(e),b+12,b+7,b+6,b+5,g+14,l6)
a=m.M
d:m.G0=g+16
D= *_i32(a,uint32(l6))
if 0<D{goto a
}
E= *_i32(a,uint32(b)+8)
F=int32(*_u8(a,uint32(b)+5))
G=int32(*_i8(a,uint32(b)+6))
k=int32(*_i8(a,uint32(b)+7))
c= *_i32(a,uint32(b)+12)
if c&3!=0{h=0
goto e
}
H=base.I32_rem_s(c,int32(100))
if H!=0{h=12
goto e
}
I=base.I32_rem_s(c,int32(400))
if I!=0{goto i
}
l=12
j:h=l
e:J=int32(*_i8(a,uint32(k+25843488+h)))
K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(K)+20)
N=m.T0[L].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,1,c,k,G,F,E,J,l6)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(l4))
n=N-P
*_i32(a,uint32(l5))=n
Q= *_i32(a,uint32(l6))
if 0<Q{goto a
}
if 0<n{goto k
}
switch l3&3-1{case 0:goto a
default:case 2:goto c
}
if l3&12!=4{goto a
}
c:R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+52)
T=m.T0[S].(func(*base.Module,int32)int32)(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
t=base.F64_sub(l1,base.F64_convert_i32_s(T))
V=m.G0
i=V-16
m.G0=i
W= *_i32(a,uint32(l6))
if 0<W{goto f
}
u=float64(8.64e+07)
f=base.F64_floor(base.F64_div(t,u))
*_i32(a,uint32(b+8))=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(t),base.F64_mul(f,u)))
if base.F64_lt(f,float64(-2.147483648e+09))|base.F64_gt(f,float64(2.147483647e+09))!=0{goto l
}
Fn32144(m,base.I32_trunc_sat_f64_s(f),b+12,b+7,b+6,b+5,i+14,l6)
a=m.M
f:m.G0=i+16
p=0
X= *_i32(a,uint32(l6))
if p<X{goto a
}
Y= *_i32(a,uint32(b)+8)
Z=int32(*_u8(a,uint32(b)+5))
aa=int32(*_i8(a,uint32(b)+6))
q=int32(*_i8(a,uint32(b)+7))
d= *_i32(a,uint32(b)+12)
if d&3!=0{j=p
goto g
}
ab=base.I32_rem_s(d,int32(100))
if ab!=0{j=12
goto g
}
ac=base.I32_rem_s(d,int32(400))
if ac!=0{goto m
}
r=12
n:j=r
g:ad=int32(*_i8(a,uint32(q+25843488+j)))
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae)+20)
ag=m.T0[af].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,1,d,q,aa,Z&255,Y,ad,l6)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
ai= *_i32(a,uint32(l4))
*_i32(a,uint32(l5))=ag-ai
a:m.G0=b+16
return
b:return
h: *_i32(a,uint32(l6))=1
goto d
i:l=0
goto j
k:switch l2&3-1{case 0:goto c
default:case 2:goto a
}
o=12
if l2&o!=o{goto c
}
goto a
l: *_i32(a,uint32(l6))=1
goto f
m:r=0
goto n
}
func Fn33639(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,z,g,h,i,A,B,c,C,D,E,j,F,G int32
var d,k,l,n,H,I,J,K,o,L,p,N,q,e,O,f int32
var r,P,s,Q,R,t,S,u,T,U,V,W,X,Y,Z,v int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,w,aj,ak,al,am,an,ao int32
var ap,aq,ar int32
_,_,_,_,_,_,_,_=y,J,V,Y,ac,af,ao,aq
x=m.G0
b=x-144
m.G0=b
y=Fn33642(m,l0,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+140)=0
g=2
*_u16(a,uint32(b)+80)=uint16(g)
h=26254004
*_i32(a,uint32(b)+76)=h
*_i32(a,uint32(b)+12)=h
*_u16(a,uint32(b)+16)=uint16(g)
i= *_i32(a,uint32(l0)+40)
A= *_i32(a,uint32(i))
B= *_i32(a,uint32(A)+24)
c=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,i,l1,b+140)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(c))
E= *_i32(a,uint32(D)+28)
j=m.T0[E].(func(*base.Module,int32,int32)int32)(m,c,b+140)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if j==0{goto b
}
G= *_i32(a,uint32(b)+140)
if 0<G{goto b
}
d=j
f:k= *_i32(a,uint32(l0)+40)
l= *_i32(a,uint32(l0)+236)
if l!=0{goto g
}
n=9844351
h:H= *_i32(a,uint32(k))
I= *_i32(a,uint32(H)+32)
J=m.T0[I].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,d,n,b+76)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
o=int32(*_u16(a,uint32(l1)+4))
if o&1!=0{goto i
}
p=int32(*_u16(a,uint32(b)+80))
if p&1!=0{goto c
}
N= *_i32(a,uint32(l1)+8)
q=base.I32_extend16_s(o)
if q<0{goto j
}
e=q>>5
k:O= *_i32(a,uint32(b)+84)
f=base.I32_extend16_s(p)
if f<0{goto l
}
r=f>>5
m:if e!=r{goto c
}
P= *_i32(a,uint32(b)+92)
if f&2!=0{goto n
}
s=P
o:Q= *_i32(a,uint32(l1)+16)
R=int32(*_u16(a,uint32(l1)+4))
if R&2!=0{goto p
}
t=Q
q:S=Fn37983(m,t,s,e<<1)
a=m.M
if S==0{goto d
}
c:u= *_i32(a,uint32(l0)+40)
T= *_i32(a,uint32(u))
U= *_i32(a,uint32(T)+36)
V=m.T0[U].(func(*base.Module,int32,int32,int32,int32)int32)(m,u,d,1,b+12)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=int32(*_u16(a,uint32(b)+16))
if 32<=uint32(X){goto r
}
e:v= *_i32(a,uint32(l0)+40)
aa= *_i32(a,uint32(v))
ab= *_i32(a,uint32(aa)+36)
ac=m.T0[ab].(func(*base.Module,int32,int32,int32,int32)int32)(m,v,d,8,b+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*_u16(a,uint32(b)+16))
if uint32(ae)<32{goto d
}
af=Fn33643(m,l0,l1,d,0,b+12)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d:ah= *_i32(a,uint32(c))
ai= *_i32(a,uint32(ah)+28)
w=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,c,b+140)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if w==0{goto b
}
ak= *_i32(a,uint32(b)+140)
if ak<=0{d=w
goto f
}
b:al= *_i32(a,uint32(c))
am= *_i32(a,uint32(al)+4)
m.T0[am].(func(*base.Module,int32))(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn35521(m,b+12)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn35521(m,b+76)
a=m.M
ar=m.ExcPending
if ar==0{m.G0=b+144
return
}
a:return
g:n=l
goto h
i:L=int32(*_u16(a,uint32(b)+80))
if L&1==0{goto c
}
goto d
j:e=N
goto k
l:r=O
goto m
n:s=b+82
goto o
p:t=l1+6
goto q
r:Y=Fn33643(m,l0,l1,d,1,b+12)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto e
goto e
}
func Fn33731(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,T,d,U,y,V,z,A,B,f,e,i,p,W,q,X int32
var Y,Z,r,b,aa,ab,ac,ad,C,D,E,s,F,ae,t,af int32
var G,u,ag,H,v,ah,I,ai,aj,w,J,K,ak,L,g,k int32
var N,l,n,al,am,O,P,x,Q,j,an,R,o,ao,ap,S int32
var aq,ar,as,at,au,av,c int32
_=as
h=0
T=m.G0
d=T+ -64
m.G0=d
U= *_i32(a,uint32(l3))
if h<U{c=h
goto a
}
y= *_i32(a,uint32(l2))
if y==0{goto i
}
V=int32(*_u8(a,uint32(l2)+10))
if V!=0{goto j
}
A=1
k:B=l0+16
f=h
e=h
i=h
l:p= *_i32(a,uint32(l2))
W=int32(*_u8(a,uint32(l2)+10))
if W!=0{goto m
}
b=p
n:if b==0{g=f
k=e
goto c
}
aa= *_i32(a,uint32(l0)+4)
ab= *_i32(a,uint32(b)+4)
if aa&ab==0{g=f
k=e
goto c
}
ac= *_i32(a,uint32(b)+12)
if ac!=0{goto o
}
if e!=0{goto p
}
D=b
q:if e!=0{goto r
}
E=b
s:g=D
k=E
c:N=i+1
if N!=A{f=g
e=k
i=N
goto l
}
if g!=0{l=g
goto d
}
c=1
a:m.G0=d- -64
return c
i:c=1
goto a
j:z= *_i32(a,uint32(y)+4)
if z<=0{c=1
goto a
}
A=z
goto k
d:n= *_i32(a,uint32(l)+4)
al=int32(*_u8(a,uint32(l)+8))
if al==0{x=n
goto e
}
switch n-16{case 0,16:goto t
default:x=n
}
e:Q= *_i32(a,uint32(l0)+12)
if Q==0{goto u
}
R=Q
v:o=1
ao= *_i32(a,uint32(l3))
if 0<ao{c=o
goto a
}
ap= *_i32(a,uint32(l))
S=Fn35508(m,d,ap,-1)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
Fn33678(m,R,x,l1,S,l3)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
as=Fn35521(m,S)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
au= *_i32(a,uint32(l3))
if 0<au{c=o
goto a
}
av= *_i32(a,uint32(l0)+8)
if l1<=av{c=o
goto a
}
*_i32(a,uint32(l0)+8)=l1
c=o
goto a
m:q=0
if i<q{r=q
goto f
}
X= *_i32(a,uint32(p)+4)
if X<=i{r=q
goto f
}
Y= *_i32(a,uint32(p)+12)
Z= *_i32(a,uint32(Y+i<<2))
r=Z
f:b=r
goto n
g:if f!=0{goto w
}
L=b
x:g=L
k=e
goto c
y:s=C
F=C
z:ae= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(ae+s))
*_i32(a,uint32(d))=t
if t==0{goto A
}
af=Fn37997(m,t)
a=m.M
*_i32(a,uint32(d)+4)=af
B:G=0
u= *_i32(a,uint32(B)+4)
ag= *_i32(a,uint32(d)+4)
if u!=ag{w=G
goto h
}
if u==0{goto C
}
H= *_i32(a,uint32(B))
v=u-1
ah=int32(*_u8(a,uint32(H+v)))
I= *_i32(a,uint32(d))
ai=int32(*_u8(a,uint32(I+v)))
if ah!=ai{w=G
goto h
}
aj=Fn37983(m,H,I,v)
a=m.M
w=base.B2i32(aj==0)
h:J=w
D:if J==0{goto E
}
l=b
goto d
o:ad= *_i32(a,uint32(b)+16)
if ad<=0{goto g
}
C=0
goto y
p:D=f
goto q
r:E=e
goto s
A: *_i32(a,uint32(d)+4)=0
goto B
C:J=1
goto D
E:K=F+1
ak= *_i32(a,uint32(b)+16)
if K<ak{s=s+4
F=K
goto z
}
goto g
w:L=f
goto x
t:am= *_i32(a,uint32(l0)+4)
O=48
if am&O==O{goto F
}
P=n
G:x=P
goto e
F:P=8
goto G
H: *_i32(a,uint32(l3))=7
*_i32(a,uint32(l0)+12)=0
c=1
goto a
u:j=Fn34278(m,8)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if j==0{goto H
}
*_i32(a,uint32(j)+4)=0
*_i32(a,uint32(j))=25886480
*_i32(a,uint32(l0)+12)=j
R=j
goto v
b:return 0
}
func Fn34870(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){var y,z,A,a,b,B,C,j,k,e,f,l,r,n,s,D int32
var E,o,p,t,q,u,g,v,F,G,w,x,d,c,H,I int32
var h,i,J int32
y=m.G0
z=m.G4
if y-z<65536{goto e
}
A=m.G0
m.G0=A-32
a=l1
b=l2
f:if b<=a+9{goto g
}
C=base.I32_div_s(a+b,int32(2))
j=0
k=base.B2i32(l3==j)
if k==j{goto h
}
i:e=a
f=b
j:l=l0
r=e
k:n=r+1
s=l3+l
D=m.T0[l4].(func(*base.Module,int32,int32,int32)int32)(m,l5,l+l3*e,l6)
E=m.ExcPending
if E!=0{goto a
}
if D<0{l=s
r=n
goto k
}
o=1
p=n-o
t=s+l3*(e-o)
q=l0
u=f
l:g=u-1
v=q+(0-l3)
F=m.T0[l4].(func(*base.Module,int32,int32,int32)int32)(m,l5,l6,q+l3*(f-o))
G=m.ExcPending
if G!=0{goto a
}
if F<0{q=v
u=g
goto l
}
w=g+1
if w<=p{goto m
}
if g<=p{goto b
}
if k==0{goto n
}
o:x=v+l3*f
if k==0{goto p
}
q:if l3==j{goto b
}
base.MemoryCopy(m,x,l7,l3)
b:d=g
c=n
r:if c<d{e=c
f=d
goto j
}
if d-a<b-c{goto s
}
if c<b-1{goto t
}
c:h=a
i=d
d:if h<i-1{a=h
b=i
goto f
}
u:J=m.G0
m.G0=J+32
return
e:base.Wasm_trap_unreachable()
for{}
g:Fn34869(m,l0+a*l3,b-a,l3,l4,l5,l6)
B=m.ExcPending
if B==0{goto u
}
a:return
h:base.MemoryCopy(m,l6,l0+l3*C,l3)
goto i
m:d=w
c=p
goto r
n:base.MemoryCopy(m,l7,t,l3)
goto o
p:base.MemoryCopy(m,t,x,l3)
goto q
s:if d-1<=a{goto v
}
Fn34870(m,l0,a,d,l3,l4,l5,l6,l7)
H=m.ExcPending
if H!=0{goto a
}
h=c
i=b
goto d
v:h=c
i=b
goto d
t:Fn34870(m,l0,c,b,l3,l4,l5,l6,l7)
I=m.ExcPending
if I!=0{goto a
}
goto c
goto c
}
func Fn34937(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,A,h,bG,S,T,aD,U,b,aE,bH,B,bI,bJ,bK,V int32
var W,X,aF,k,u,aG,aH,aI,c,bL,aJ,C,aK,bM,bN,bO int32
var Y,Z,aL,aM,aN,aO,bP,aP,l,aQ,bQ,aR,aS,aT,D,E int32
var n,bR,aa,ab,aU,ac,d,aV,bS,F,bT,bU,bV,ad,ae,af int32
var aW,o,v,aX,aY,aZ,e,bW,a0,G,a1,bX,bY,bZ,ag,ah int32
var a2,a3,a4,a5,b0,a6,p,a7,b1,a8,a9,ba,H,I,ai,bb int32
var j,aj,J,K,ak,al,b2,am,an,bc,ao,f,bd,b3,L,b4 int32
var b5,b6,ap,aq,ar,be,q,w,bf,bg,bh,g,b7,bi,N,bj int32
var b8,b9,ca,as,at,bk,bl,bm,bn,cb,bo,r,bp,cc,bq,br int32
var bs,O,au,av,cd,bt,bu,bv,bw,P,x,y,i,aw,ax,bx int32
var ce,ay,Q,cf,az,aA,cg,by,bz,bA,bB,z,s,aB,aC,ch int32
var bC,bD,bE,R,bF int32
if l1<=65535{goto B
}
*_i32(a,uint32(l0)+12)= -1
I= *_i32(a,uint32(l0)+4)
ai=I+2
bb=int32(uint32(l1)>>10)+55232
j=int32(*_u16(a,uint32(I)))
if uint32(j)<48{goto C
}
if uint32(j)<64{goto D
}
if base.I32_extend16_s(j)<0{goto c
}
aj=j&63
if uint32(j)<16448{J=ai
goto l
}
if 32704<=uint32(j){goto E
}
J=I+4
l:if 47<uint32(aj){au=J
av=aj
goto m
}
K=J
ak=aj
F:al=bb&65535
if ak!=0{goto G
}
b2=int32(*_u16(a,uint32(K)))
am=b2
an=K+2
H:bc=am+1
if 5<=am{goto I
}
bf=bc
bg=an
J:bh=bf+1
g=bg
K:b7=int32(*_u16(a,uint32(g)))
if b7==al{goto L
}
cb=int32(*_u16(a,uint32(g)+2))
bo=cb&32767
if uint32(bo)<16384{r=g+4
goto n
}
if bo!=32767{r=g+6
goto n
}
r=g+8
n:bp=bh-1
if 2<bp{bh=bp
g=r
goto K
}
cc=int32(*_u16(a,uint32(r)))
if cc==al{goto M
}
br=0
*_i32(a,uint32(l0)+8)=br
bs=br
N:O=bs
d:bv=O
O:bw=0
if bv&1==bw{R=bw
goto e
}
o:P=l1&1023|56320
x= *_i32(a,uint32(l0)+8)
if x==0{goto P
}
y=x+2
i=int32(*_u16(a,uint32(x)))
aw= *_i32(a,uint32(l0)+12)
if 0<=aw{goto Q
}
if uint32(i)<48{goto R
}
if uint32(i)<64{goto S
}
if base.I32_extend16_s(i)<0{goto f
}
ay=i&63
if uint32(i)<16448{Q=y
goto p
}
if 32704<=uint32(i){goto T
}
Q=x+4
p:if 47<uint32(ay){az=Q
aA=ay
goto q
}
cf=Fn34938(m,l0,Q,ay,P)
a=m.M
s=cf
a:R=s
e:return R
c:bF=0
*_i32(a,uint32(l0)+8)=bF
return bF
r:ch=int32(*_u16(a,uint32(aB)))
if l1!=ch{goto c
}
bC=aB+2
*_i32(a,uint32(l0)+8)=bC
*_i32(a,uint32(l0)+12)=aC-49
bD=1
if aC!=48{R=bD
goto e
}
bE=int32(*_u16(a,uint32(bC)))
if uint32(bE)<64{R=bD
goto e
}
return int32(uint32(bE)>>15)^3
B: *_i32(a,uint32(l0)+12)= -1
t= *_i32(a,uint32(l0)+4)
A=t+2
h=int32(*_u16(a,uint32(t)))
if uint32(h)<48{goto U
}
if uint32(h)<64{goto V
}
if base.I32_extend16_s(h)<0{goto c
}
E=h&63
if uint32(h)<16448{n=A
goto s
}
if 32704<=uint32(h){goto W
}
n=t+4
s:if 47<uint32(E){aB=n
aC=E
goto r
}
if E!=0{goto X
}
bR=int32(*_u16(a,uint32(n)))
aa=bR
ab=n+2
Y:aU=aa+1
if 5<=aa{goto Z
}
aX=aU
aY=ab
aa:aZ=aX+1
e=aY
ab:bW=int32(*_u16(a,uint32(e)))
if bW==l1{goto ac
}
b0=int32(*_u16(a,uint32(e)+2))
a6=b0&32767
if uint32(a6)<16384{p=e+4
goto t
}
if a6!=32767{p=e+6
goto t
}
p=e+8
t:a7=aZ-1
if 2<a7{aZ=a7
e=p
goto ab
}
b1=int32(*_u16(a,uint32(p)))
if b1==l1{goto ad
}
a9=0
*_i32(a,uint32(l0)+8)=a9
ba=a9
ae:H=ba
g:return H
U:if h!=0{goto af
}
bG=int32(*_u16(a,uint32(A)))
S=bG
T=t+4
ag:aD=S+1
if 5<=S{goto ah
}
aG=aD
aH=T
ai:aI=aG+1
c=aH
aj:bL=int32(*_u16(a,uint32(c)))
if bL==l1{goto ak
}
bP=int32(*_u16(a,uint32(c)+2))
aP=bP&32767
if uint32(aP)<16384{l=c+4
goto u
}
if aP!=32767{l=c+6
goto u
}
l=c+8
u:aQ=aI-1
if 2<aQ{aI=aQ
c=l
goto aj
}
bQ=int32(*_u16(a,uint32(l)))
if bQ==l1{goto al
}
aS=0
*_i32(a,uint32(l0)+8)=aS
aT=aS
am:D=aT
h:return D
af:S=h
T=A
goto ag
ah:U=aD
b=T
an:aE=int32(uint32(U)>>1)
bH=int32(*_u16(a,uint32(b)))
if l1<bH{goto ao
}
X=U-aE
aF=int32(*_u16(a,uint32(b)+2))
if uint32(aF)<64512{goto ap
}
if aF==65535{goto aq
}
k=X
u=b+6
i:if 5<k{U=k
b=u
goto an
}
aG=k
aH=u
goto ai
ao:B=int32(*_u16(a,uint32(b)+2))
if uint32(B)<64512{V=B
W=b+4
goto v
}
if B==65535{goto ar
}
bK=int32(*_u16(a,uint32(b)+4))
V=bK|B<<16+67108864
W=b+6
v:k=aE
u=W+V<<1
goto i
ar:bI=int32(*_u16(a,uint32(b)+6))
bJ=int32(*_u16(a,uint32(b)+4))
V=bI|bJ<<16
W=b+8
goto v
ap:k=X
u=b+4
goto i
aq:k=X
u=b+8
goto i
ak:aJ=c+2
C=int32(*_i16(a,uint32(aJ)))
if C<0{goto as
}
aK=C&65535
if uint32(C)<16384{Y=aK
Z=c+4
goto w
}
if C!=32767{goto at
}
bN=int32(*_u16(a,uint32(c)+6))
bO=int32(*_u16(a,uint32(c)+4))
Y=bN|bO<<16
Z=c+8
w:aL=1
aM=Z+Y<<(uint(aL)%32)
aN=int32(*_u16(a,uint32(aM)))
if 64<=uint32(aN){goto au
}
aO=aL
av: *_i32(a,uint32(l0)+8)=aM
D=aO
goto h
as: *_i32(a,uint32(l0)+8)=aJ
D=2
goto h
at:bM=int32(*_u16(a,uint32(c)+4))
Y=bM|aK<<16-1073741824
Z=c+6
goto w
au:aO=int32(uint32(aN)>>15)^3
goto av
al: *_i32(a,uint32(l0)+8)=l+2
aR=int32(*_u16(a,uint32(l)+2))
if uint32(aR)<64{aT=1
goto am
}
D=int32(uint32(aR)>>15)^3
goto h
V:aB=A
aC=h
goto r
W:n=t+6
goto s
X:aa=E
ab=n
goto Y
Z:ac=aU
d=ab
aw:aV=int32(uint32(ac)>>1)
bS=int32(*_u16(a,uint32(d)))
if l1<bS{goto ax
}
af=ac-aV
aW=int32(*_u16(a,uint32(d)+2))
if uint32(aW)<64512{goto ay
}
if aW==65535{goto az
}
o=af
v=d+6
j:if 5<o{ac=o
d=v
goto aw
}
aX=o
aY=v
goto aa
ax:F=int32(*_u16(a,uint32(d)+2))
if uint32(F)<64512{ad=F
ae=d+4
goto x
}
if F==65535{goto aA
}
bV=int32(*_u16(a,uint32(d)+4))
ad=bV|F<<16+67108864
ae=d+6
x:o=aV
v=ae+ad<<1
goto j
aA:bT=int32(*_u16(a,uint32(d)+6))
bU=int32(*_u16(a,uint32(d)+4))
ad=bT|bU<<16
ae=d+8
goto x
ay:o=af
v=d+4
goto j
az:o=af
v=d+8
goto j
ac:a0=e+2
G=int32(*_i16(a,uint32(a0)))
if G<0{goto aB
}
a1=G&65535
if uint32(G)<16384{ag=a1
ah=e+4
goto y
}
if G!=32767{goto aC
}
bY=int32(*_u16(a,uint32(e)+6))
bZ=int32(*_u16(a,uint32(e)+4))
ag=bY|bZ<<16
ah=e+8
y:a2=1
a3=ah+ag<<(uint(a2)%32)
a4=int32(*_u16(a,uint32(a3)))
if 64<=uint32(a4){goto aD
}
a5=a2
aE: *_i32(a,uint32(l0)+8)=a3
H=a5
goto g
aB: *_i32(a,uint32(l0)+8)=a0
H=2
goto g
aC:bX=int32(*_u16(a,uint32(e)+4))
ag=bX|a1<<16-1073741824
ah=e+6
goto y
aD:a5=int32(uint32(a4)>>15)^3
goto aE
ad: *_i32(a,uint32(l0)+8)=p+2
a8=int32(*_u16(a,uint32(p)+2))
if uint32(a8)<64{ba=1
goto ae
}
H=int32(uint32(a8)>>15)^3
goto g
m:cd=int32(*_u16(a,uint32(au)))
if cd!=bb&65535{goto c
}
bt=au+2
*_i32(a,uint32(l0)+8)=bt
*_i32(a,uint32(l0)+12)=av-49
if av!=48{goto o
}
bu=int32(*_u16(a,uint32(bt)))
if uint32(bu)<64{goto o
}
bv=int32(uint32(bu)>>15)^3
goto O
C:K=ai
ak=j
goto F
D:au=ai
av=j
goto m
E:J=I+6
goto l
G:am=ak
an=K
goto H
I:ao=bc
f=an
aF:bd=int32(uint32(ao)>>1)
b3=int32(*_u16(a,uint32(f)))
if al<b3{goto aG
}
ar=ao-bd
be=int32(*_u16(a,uint32(f)+2))
if uint32(be)<64512{goto aH
}
if be==65535{goto aI
}
q=ar
w=f+6
k:if 5<q{ao=q
f=w
goto aF
}
bf=q
bg=w
goto J
aG:L=int32(*_u16(a,uint32(f)+2))
if uint32(L)<64512{ap=L
aq=f+4
goto z
}
if L==65535{goto aJ
}
b6=int32(*_u16(a,uint32(f)+4))
ap=b6|L<<16+67108864
aq=f+6
z:q=bd
w=aq+ap<<1
goto k
aJ:b4=int32(*_u16(a,uint32(f)+6))
b5=int32(*_u16(a,uint32(f)+4))
ap=b4|b5<<16
aq=f+8
goto z
aH:q=ar
w=f+4
goto k
aI:q=ar
w=f+8
goto k
L:bi=g+2
N=int32(*_i16(a,uint32(bi)))
if N<0{goto aK
}
bj=N&65535
if uint32(N)<16384{as=bj
at=g+4
goto A
}
if N!=32767{goto aL
}
b9=int32(*_u16(a,uint32(g)+6))
ca=int32(*_u16(a,uint32(g)+4))
as=b9|ca<<16
at=g+8
A:bk=1
bl=at+as<<(uint(bk)%32)
bm=int32(*_u16(a,uint32(bl)))
if 64<=uint32(bm){goto aM
}
bn=bk
aN: *_i32(a,uint32(l0)+8)=bl
O=bn
goto d
aK: *_i32(a,uint32(l0)+8)=bi
O=2
goto d
aL:b8=int32(*_u16(a,uint32(g)+4))
as=b8|bj<<16-1073741824
at=g+6
goto A
aM:bn=int32(uint32(bm)>>15)^3
goto aN
M: *_i32(a,uint32(l0)+8)=r+2
bq=int32(*_u16(a,uint32(r)+2))
if uint32(bq)<64{bs=1
goto N
}
O=int32(uint32(bq)>>15)^3
goto d
P:s=0
goto a
b:s=z
goto a
f:bB=0
*_i32(a,uint32(l0)+8)=bB
z=bB
goto b
Q:if P!=i{goto f
}
*_i32(a,uint32(l0)+8)=y
ax=1
*_i32(a,uint32(l0)+12)=aw-ax
if aw!=0{z=ax
goto b
}
bx=int32(*_u16(a,uint32(y)))
if uint32(bx)<64{z=ax
goto b
}
s=int32(uint32(bx)>>15)^3
goto a
R:ce=Fn34938(m,l0,y,i,P)
a=m.M
s=ce
goto a
q:cg=int32(*_u16(a,uint32(az)))
if P!=cg{goto f
}
by=az+2
*_i32(a,uint32(l0)+8)=by
*_i32(a,uint32(l0)+12)=aA-49
bz=1
if aA!=48{z=bz
goto b
}
bA=int32(*_u16(a,uint32(by)))
if uint32(bA)<64{z=bz
goto b
}
s=int32(uint32(bA)>>15)^3
goto a
S:az=y
aA=i
goto q
T:Q=x+6
goto p
}
func Fn35042(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var e,h,q,r,s,aa,t,u,i,v,w,x,y,z,ab,A int32
var B,C,j,D,k,l,n,o,f,g,b,H,I,E,J,F int32
var ac,G,K,L,N,O,P,Q,c,R,d,ad,S,ae,T,af int32
var U,ag,V,ah,W,ai,X,aj,Y,ak,p,Z int32
e= *_i32(a,uint32(l3))
if l5==0{goto c
}
h= *_i32(a,uint32(l5))
if h==0{goto c
}
if l2<=0{goto e
}
if uint32(e)<uint32(l4){goto f
}
k=l1
l=e
n=l2
o=h
b: *_i32(a,uint32(l5))=o
f=k
g=l
b=n
a: *_i32(a,uint32(l3))=g
if 0<b{goto g
}
h:return
f:w=l1
x=l2
y=e
z=h
i:ab=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(y))=uint8(ab)
*_i32(a,uint32(z))=l6
A=1
B=x-A
C=z+4
j=y+A
D=w+A
if uint32(x)<2{k=D
l=j
n=B
o=C
goto b
}
if uint32(j)<uint32(l4){w=D
x=B
y=j
z=C
goto i
}
k=D
l=j
n=B
o=C
goto b
c:if l2<=0{goto j
}
if uint32(l4)<=uint32(e){goto k
}
q=l1
r=l2
s=e
l:aa=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(s))=uint8(aa)
t=1
u=r-t
i=s+t
v=q+t
if uint32(r)<2{f=v
g=i
b=u
goto a
}
if uint32(i)<uint32(l4){q=v
r=u
s=i
goto l
}
f=v
g=i
b=u
goto a
e:k=l1
l=e
n=l2
o=h
goto b
j:f=l1
g=e
b=l2
goto a
k:f=l1
g=e
b=l2
goto a
g:if l0==0{goto d
}
*_u8(a,uint32(l0)+63)=uint8(b)
H=l0+76
I=b&7
if I==0{goto m
}
E=f
J=I
F=H
n:ac=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(F))=uint8(ac)
G=1
K=F+G
L=E+G
N=J-G
if N!=0{E=L
J=N
F=K
goto n
}
O=L
P=K
Q=b& -8
o:if uint32(b)<8{goto d
}
c=O
R=Q+8
d=P
p:ad=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(d))=uint8(ad)
S=1
ae=int32(*_u8(a,uint32(c+S)))
*_u8(a,uint32(d+S))=uint8(ae)
T=2
af=int32(*_u8(a,uint32(c+T)))
*_u8(a,uint32(d+T))=uint8(af)
U=3
ag=int32(*_u8(a,uint32(c+U)))
*_u8(a,uint32(d+U))=uint8(ag)
V=4
ah=int32(*_u8(a,uint32(c+V)))
*_u8(a,uint32(d+V))=uint8(ah)
W=5
ai=int32(*_u8(a,uint32(c+W)))
*_u8(a,uint32(d+W))=uint8(ai)
X=6
aj=int32(*_u8(a,uint32(c+X)))
*_u8(a,uint32(d+X))=uint8(aj)
Y=7
ak=int32(*_u8(a,uint32(c+Y)))
*_u8(a,uint32(d+Y))=uint8(ak)
p=8
Z=R-p
if p<Z{c=c+p
R=Z
d=d+p
goto p
}
d: *_i32(a,uint32(l7))=15
goto h
m:O=f
P=H
Q=b
goto o
}
func Fn35043(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var e,h,q,r,s,aa,t,u,i,v,w,x,y,z,ab,A int32
var B,C,j,D,k,l,n,o,f,g,b,G,H,E,I,F int32
var ac,J,K,L,N,O,P,Q,c,R,d,ad,S,ae,T,af int32
var U,ag,p,ah,V,ai,W,aj,X,ak,Y,Z int32
e= *_i32(a,uint32(l3))
if l5==0{goto c
}
h= *_i32(a,uint32(l5))
if h==0{goto c
}
if l2<=0{goto e
}
if uint32(e)<uint32(l4){goto f
}
k=l1
l=e
n=l2
o=h
b: *_i32(a,uint32(l5))=o
f=k
g=l
b=n
a: *_i32(a,uint32(l3))=g
if 0<b{goto g
}
h:return
f:w=l1
x=l2
y=e
z=h
i: *_i32(a,uint32(z))=l6
ab=int32(*_u16(a,uint32(w)))
*_u16(a,uint32(y))=uint16(ab)
A=x-1
B=z+4
C=2
j=y+C
D=w+C
if uint32(x)<uint32(C){k=D
l=j
n=A
o=B
goto b
}
if uint32(j)<uint32(l4){w=D
x=A
y=j
z=B
goto i
}
k=D
l=j
n=A
o=B
goto b
c:if l2<=0{goto j
}
if uint32(l4)<=uint32(e){goto k
}
q=l1
r=l2
s=e
l:aa=int32(*_u16(a,uint32(q)))
*_u16(a,uint32(s))=uint16(aa)
t=r-1
u=2
i=s+u
v=q+u
if uint32(r)<uint32(u){f=v
g=i
b=t
goto a
}
if uint32(i)<uint32(l4){q=v
r=t
s=i
goto l
}
f=v
g=i
b=t
goto a
e:k=l1
l=e
n=l2
o=h
goto b
j:f=l1
g=e
b=l2
goto a
k:f=l1
g=e
b=l2
goto a
g:if l0==0{goto d
}
*_u8(a,uint32(l0)+65)=uint8(b)
G=l0+116
H=b&7
if H==0{goto m
}
E=f
I=H
F=G
n:ac=int32(*_u16(a,uint32(E)))
*_u16(a,uint32(F))=uint16(ac)
J=2
K=F+J
L=E+J
N=I-1
if N!=0{E=L
I=N
F=K
goto n
}
O=L
P=K
Q=b& -8
o:if uint32(b)<8{goto d
}
c=O
R=Q+8
d=P
p:ad=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(d))=uint16(ad)
S=2
ae=int32(*_u16(a,uint32(c+S)))
*_u16(a,uint32(d+S))=uint16(ae)
T=4
af=int32(*_u16(a,uint32(c+T)))
*_u16(a,uint32(d+T))=uint16(af)
U=6
ag=int32(*_u16(a,uint32(c+U)))
*_u16(a,uint32(d+U))=uint16(ag)
p=8
ah=int32(*_u16(a,uint32(c+p)))
*_u16(a,uint32(d+p))=uint16(ah)
V=10
ai=int32(*_u16(a,uint32(c+V)))
*_u16(a,uint32(d+V))=uint16(ai)
W=12
aj=int32(*_u16(a,uint32(c+W)))
*_u16(a,uint32(d+W))=uint16(aj)
X=14
ak=int32(*_u16(a,uint32(c+X)))
*_u16(a,uint32(d+X))=uint16(ak)
Y=16
Z=R-p
if p<Z{c=c+Y
R=Z
d=d+Y
goto p
}
d: *_i32(a,uint32(l7))=15
goto h
m:O=f
P=G
Q=b
goto o
}
func Fn35254(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,F,G,b,g,H,I,J,v,j,w,k,h,l,n,d int32
var o,i,K,x,L,N,O,p,e,f,y,P,q,z,r,c int32
var A,Q,R,s,B,C,S,D,t,T,u,U,V,W int32
E=m.G0
F=m.G4
if E-F<65536{goto g
}
G=m.G0
b=G-32
m.G0=b
g= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+20)=g
H= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+16)=g
I=m.T0[H].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
v= *_i32(a,uint32(l1))
j=I&2147483647
w= *_i32(a,uint32(l1)+28)
k=base.I32_rem_s(j^67108864,w)
h=k
l=w
n=0
d= -1
h:o=v+h*12
i= *_i32(a,uint32(o))
if j==i{goto i
}
if 0<=i{e=l
f=d
goto b
}
if d<0{goto j
}
p=d
k:if i== -2147483647{r=p
goto c
}
e=l
f=p
b:if n==0{goto l
}
q=n
m:z=base.I32_rem_s(h+q,e)
if z!=k{h=z
l=e
n=q
d=f
goto h
}
if 0<=f{r=f
goto c
}
if i!= -2147483647{goto n
}
r=k
c:c=v+r*12
o:A=0
*_i32(a,uint32(l0))=A
Q= *_i32(a,uint32(c))
if Q<A{goto d
}
R= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=R-1
s= *_i32(a,uint32(c)+4)
B= *_i32(a,uint32(l1)+16)
if B==0{goto e
}
C= *_i32(a,uint32(c)+8)
if C==0{goto e
}
m.T0[B].(func(*base.Module,int32))(m,C)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e:D= *_i32(a,uint32(l1)+20)
if D==0{goto p
}
t=0
if s==t{u=t
goto f
}
m.T0[D].(func(*base.Module,int32))(m,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
u=t
f: *_i64(a,uint32(c))=2147483648
*_i32(a,uint32(c)+8)=0
*_i32(a,uint32(l0))=u
U= *_i32(a,uint32(l1)+24)
V= *_i32(a,uint32(l1)+36)
if V<=U{goto d
}
*_i32(a,uint32(b)+28)=0
Fn35249(m,l1,b+28)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d:m.G0=b+32
return
g:base.Wasm_trap_unreachable()
for{}
a:return
n:base.Wasm_trap_unreachable()
for{}
i: *_i32(a,uint32(b)+28)=g
K= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(o)+8)
*_i32(a,uint32(b)+8)=x
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+24)=x
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,b+12,b+8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{c=o
goto o
}
O= *_i32(a,uint32(l1)+28)
e=O
f=d
goto b
j:p=h
goto k
l:y=1
P=base.I32_rem_s(j,e-y)
q=P+y
goto m
p:u=s
goto f
}
func Fn35444(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,H,I,J,K,L,N,O,b,P,d,Q,R,c,S int32
var g,T,o,f,U,p,V,h,i,W,q,j,k,X,r,Y int32
var Z,aa,ab,s,ac,ad,l,e,t,ae,u,v,w,n,af,x int32
var y,ag,z,A,ah,B,C,D,ai,E,aj,ak int32
F=m.G0
G=m.G4
if F-G<65536{goto e
}
H=m.G0
m.G0=H-32
I= *_i32(a,uint32(l0)+24)
J= *_i32(a,uint32(l0)+48)
if I|J!=0{goto b
}
K=int32(*_u8(a,uint32(l0)+20))
if K&1!=0{goto b
}
L= *_i32(a,uint32(l1)+8)
N= *_i32(a,uint32(l1)+16)
Fn35442(m,l0,L,N,2)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
b= *_i32(a,uint32(l0)+44)
if b==0{goto b
}
P= *_i32(a,uint32(b)+4)
if P==0{goto b
}
d= *_i32(a,uint32(l1)+44)
if d==0{goto b
}
Q= *_i32(a,uint32(d)+4)
if Q==0{goto b
}
R=m.G0
c=R-16
m.G0=c
S= *_i32(a,uint32(d)+4)
if 0<S{goto f
}
g:m.G0=c+16
b:ak=m.G0
m.G0=ak+32
return
e:base.Wasm_trap_unreachable()
for{}
c:return
f:g=0
h:T= *_i32(a,uint32(d)+12)
o= *_i32(a,uint32(T+g<<2))
f= *_i32(a,uint32(b)+4)
U= *_i32(a,uint32(b)+20)
if U!=0{goto i
}
if f<=0{goto a
}
V= *_i32(a,uint32(b)+12)
h=0
i=V
j:W= *_i32(a,uint32(i))
if W==o{l=f
e=h
goto d
}
q=h+1
if f!=q{h=q
i=i+4
goto j
}
a:E=g+1
aj= *_i32(a,uint32(d)+4)
if E<aj{g=E
goto h
}
goto g
d:if l<=e{goto a
}
t=e<<2
ae= *_i32(a,uint32(b)+12)
u= *_i32(a,uint32(t+ae))
v=l-1
if uint32(e)<uint32(v){goto k
}
C=v
l: *_i32(a,uint32(b)+4)=C
if u==0{goto a
}
D= *_i32(a,uint32(b)+16)
if D==0{goto a
}
m.T0[D].(func(*base.Module,int32))(m,u)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
goto a
m:j=p
k=p
n:X= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(X+k))
*_i32(a,uint32(c)+8)=r
Y= *_i32(a,uint32(b)+20)
Z= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+4)=Z
*_i32(a,uint32(c))=r
aa=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,c+4,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
if aa!=0{goto o
}
s=j+1
ac= *_i32(a,uint32(b)+4)
if s<ac{j=s
k=k+4
goto n
}
goto a
i:if f<=0{goto a
}
*_i32(a,uint32(c)+12)=o
p=0
goto m
o:ad= *_i32(a,uint32(b)+4)
l=ad
e=j
goto d
k:w=e
n=t
p:af= *_i32(a,uint32(b)+12)
x=af+n
y=4
ag= *_i32(a,uint32(x+y))
*_i32(a,uint32(x))=ag
z=1
A=w+z
ah= *_i32(a,uint32(b)+4)
B=ah-z
if A<B{w=A
n=n+y
goto p
}
C=B
goto l
}
func Fn35763(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,t,i,j,u,v,w,P,b,x,y,z,A,k,Q,l int32
var n,f,B,C,D,c,R,o,g,p,E,F,d,h,q,S int32
var T,G,U,H,I,V,J,r,s,K,L,W,N,X int32
var O int64
e=l2
t=0
i=l0
c:j=10
u=base.I32_div_u_s(e,j)
v=e-u*j
if v<j{goto d
}
w=55
e:P=w+v
*_u16(a,uint32(i))=uint16(P)
b=t+1
x=i+2
if uint32(e)<10{goto f
}
if b<l1{e=u
t=b
i=x
goto c
}
f:if 0<=b{c=b
goto a
}
y=0-b
if y&7!=0{goto g
}
n=b
h:if uint32(y-1)<7{c=0
goto a
}
f=l0+n<<1
B=n
i:O=13511005043687472
*_i64(a,uint32(f))=O
C=8
*_i64(a,uint32(f+C))=O
D=B+C
if D!=0{f=f+16
B=D
goto i
}
c=0
a:if c<l1{goto j
}
k:if uint32(c)<2{goto b
}
o=l0+c<<1
g=0
if g<=b{goto l
}
p=g
m:E=1
F=int32(uint32(p)>>(uint(E)%32))
if F!=E{goto n
}
s=g
o:K=1
L=o+(s^-1)<<(uint(K)%32)
W=int32(*_u16(a,uint32(L)))
N=l0+s<<(uint(K)%32)
X=int32(*_u16(a,uint32(N)))
*_u16(a,uint32(L))=uint16(X)
*_u16(a,uint32(N))=uint16(W)
b:return
d:w=48
goto e
g:z=0
A=z
k=x
p:Q=48
*_u16(a,uint32(k))=uint16(Q)
l=A-1
if z-(b-1^-1)&7!=l{A=l
k=k+2
goto p
}
n=b-l
goto h
j:R=0
*_u16(a,uint32(l0+c<<1))=uint16(R)
goto k
l:p=b
goto m
n:d=l0
h=o-2
q=g
q:S=int32(*_u16(a,uint32(h)))
T=int32(*_u16(a,uint32(d)))
*_u16(a,uint32(h))=uint16(T)
*_u16(a,uint32(d))=uint16(S)
G=o+(q^2147483646)<<1
U=int32(*_u16(a,uint32(G)))
H=2
I=d+H
V=int32(*_u16(a,uint32(I)))
*_u16(a,uint32(G))=uint16(V)
*_u16(a,uint32(I))=uint16(U)
J=4
r=q+H
if F&2147483646!=r{d=d+J
h=h-J
q=r
goto q
}
if p&2==0{goto b
}
s=r
goto o
}
func Fn36007(m*base.Module,l0 int32){a:=m.M
var s,t,u,b,v,w,c,x,d,y,e,z,f,A,g,B int32
var h,C,i,D,j,E,k,F,l,G,n,H,o,I,p,J int32
var q,K,r,L,N,O,P int32
s=m.G0
t=m.G4
if s-t<65536{goto b
}
u=m.G0
m.G0=u-32
b= *_i32(a,uint32(l0)+164)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+176)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+180)
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+184)
if e!=0{goto i
}
j:f= *_i32(a,uint32(l0)+208)
if f!=0{goto k
}
l:g= *_i32(a,uint32(l0)+188)
if g!=0{goto m
}
n:h= *_i32(a,uint32(l0)+192)
if h!=0{goto o
}
p:i= *_i32(a,uint32(l0)+196)
if i!=0{goto q
}
r:j= *_i32(a,uint32(l0)+200)
if j!=0{goto s
}
t:k= *_i32(a,uint32(l0)+204)
if k!=0{goto u
}
v:l= *_i32(a,uint32(l0)+224)
if l!=0{goto w
}
x:n= *_i32(a,uint32(l0)+232)
if n!=0{goto y
}
z:o= *_i32(a,uint32(l0)+240)
if o!=0{goto A
}
B:p= *_i32(a,uint32(l0)+248)
if p!=0{goto C
}
D:q= *_i32(a,uint32(l0)+244)
if q!=0{goto E
}
F:r= *_i32(a,uint32(l0)+272)
if r!=0{goto G
}
N= *_i32(a,uint32(l0)+280)
Fn36083(m,N,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
H: *_i64(a,uint32(l0)+276)=0
P=m.G0
m.G0=P+32
return
b:base.Wasm_trap_unreachable()
for{}
c:v= *(*int32)(unsafe.Add(a,_consts[207]))
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(l0)+164)=0
goto d
}
a:return
e:Fn36083(m,c,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+176)=0
goto f
g:Fn36083(m,d,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+180)=0
goto h
i:Fn36083(m,e,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+184)=0
goto j
k:Fn36083(m,f,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+208)=0
goto l
m:Fn36083(m,g,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+188)=0
goto n
o:Fn36083(m,h,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+192)=0
goto p
q:Fn36083(m,i,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+196)=0
goto r
s:Fn36083(m,j,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+200)=0
goto t
u:Fn36083(m,k,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+204)=0
goto v
w:Fn36083(m,l,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i64(a,uint32(l0)+220)=0
goto x
y:Fn36083(m,n,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i64(a,uint32(l0)+228)=0
goto z
A:Fn36083(m,o,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i64(a,uint32(l0)+236)=0
goto B
C:Fn36084(m,p,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+248)=0
goto D
E:Fn36084(m,q,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+244)=0
goto F
G:Fn36083(m,r,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+272)=0
goto H
}
func Fn36595(m*base.Module,l0 int32)int32{a:=m.M
var l,G,n,H,t,I,J,K,q,u,o,e,f,L,N,O int32
var v,b,P,g,Q,R,S,T,h,i,w,U,x,V,y,W int32
var X,Y,Z,aa,r,ab,ac,ad,c,z,A,B,s,ae,C,j int32
var af,ag,p int32
var k,D,E,F,ah,ai,d int64
_=Q
l=0
G=m.G0
n=G-16
m.G0=n
if l0==l{p=l
goto c
}
H= *_i32(a,uint32(l0)+256)
if H==1{p=l
goto c
}
t= *_i32(a,uint32(l0)+12)
if t!=0{goto j
}
q=l
k:u= -2
o=2
e=u
k= -1
f=u
f:if o==3{h=e
d=k
i=f
goto d
}
if q<=0{h=e
d=k
i=f
goto d
}
L= *_i32(a,uint32(l0)+308)
if e==L{goto l
}
m:O=m.G0
v=16
b=O-v
m.G0=b
P=m.G0
g=P-v
m.G0=g
if b!=0{goto n
}
o:m.G0=g+16
ah= *_i64(a,uint32(b))
ai= *_i64(a,uint32(b)+8)
m.G0=b+16
S= *_i32(a,uint32(l0)+692)
T= *_i32(a,uint32(l0)+308)
h=T
d=base.I64_extend_i32_u(q)*1000000+(ai+ah*1000000)
i=S
d:switch o-1{case 0:goto p
case 1:goto q
case 2:goto r
default:}
e: *_i32(a,uint32(l0)+256)=1
p=0
c:m.G0=n+16
return p
j:I=Fn36598(m,t,n+12,l0,8453054)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto e
}
K= *_i32(a,uint32(n)+12)
q=K
goto k
a:return 0
l:N= *_i32(a,uint32(l0)+692)
if N==f{h=e
d=k
i=f
goto d
}
goto m
n: *_i64(a,uint32(g)+8)=0
Q=Fn37745(m,0,1000,g+8)
a=m.M
D= *_i64(a,uint32(g)+8)
E=1000000000
F=base.I64_div_u_s(D,E)
*_i64(a,uint32(b))=F
R=base.I32_div_u_s(base.I32_wrap_i64(D-F*E),int32(1000))
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(R)
goto o
g:if y==1{goto s
}
t:X=int32(*_u8(a,uint32(l0)+184))
if X==1{goto u
}
af=Fn36597(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
o=af
e=h
k=d
f=i
goto f
r:p=1
goto c
p:x=Fn36716(m,1,0,l0,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if x!= -1{y=x
goto g
}
goto e
q:w=Fn36716(m,0,1,l0,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if w== -1{goto e
}
y=w
goto g
s: *_i32(a,uint32(l0)+256)=8
W=1
*_u8(a,uint32(l0)+684)=uint8(W)
goto t
u:Y= *_i32(a,uint32(l0)+256)
if Y!=4{goto v
}
r=Fn36711(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if r==0{j=1
goto b
}
if 0<=r{goto h
}
ac= *(*int32)(unsafe.Add(a,_consts[10]))
if ac==0{goto h
}
*_i32(a,uint32(l0)+256)=1
j=0
b:o=j
e=h
k=d
f=i
goto f
v:Z=Fn36597(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
j=Z
goto b
h:if 0<r{goto w
}
*_i32(a,uint32(l0)+256)=0
c=l0+884
if c!=0{goto x
}
i:j=3
goto b
w:Fn36713(m,l0,8654184,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+256)=1
j=0
goto b
x:z= *_i32(a,uint32(c))
if z!=26626304{goto y
}
B=256
s=Fn38022(m,B)
a=m.M
*_i32(a,uint32(c))=s
if s==0{goto z
}
ae=0
*_u8(a,uint32(s))=uint8(ae)
C=B
A: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c)+8)=C
goto i
y:A=0
*_i32(a,uint32(c)+4)=A
*_u8(a,uint32(z))=uint8(A)
goto i
z: *_i32(a,uint32(c))=26626304
C=0
goto A
}
func Fn36940(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,j,f,g,i,n,N,h,o,O,p,d,b,c,q,r int32
var s,P,Q,t,R,u,S,T,v,w,U,V,x,W,k,y int32
var l,z,X,A,Y,B,C,D,E,Z,F,aa,G,ab,H,ac int32
var ad,I,J,ae,af,K,ag,L int32
e=0
j=26718864
for{f=l0+e
g=l2+e
i=2
n=g+i
N=int32(*_i16(a,uint32(n)))
h=l1+e
o=h+i
O=int32(*_i16(a,uint32(o)))
p=N*O
d= -218038272
b=16
c= -3329
q=int32(*_i16(a,uint32(j)))
r=(p*d>>(uint(b)%32)*c+p)>>(uint(b)%32)*q
s=int32(uint32(r*d>>(uint(b)%32)*c+r)>>(uint(b)%32))
*_u16(a,uint32(f))=uint16(s)
P=int32(*_i16(a,uint32(g)))
Q=int32(*_i16(a,uint32(h)))
t=P*Q
R=s+int32(uint32(t*d>>(uint(b)%32)*c+t)>>(uint(b)%32))
*_u16(a,uint32(f))=uint16(R)
u=f+i
S=int32(*_i16(a,uint32(n)))
T=int32(*_i16(a,uint32(h)))
v=S*T
w=int32(uint32(v*d>>(uint(b)%32)*c+v)>>(uint(b)%32))
*_u16(a,uint32(u))=uint16(w)
U=int32(*_i16(a,uint32(g)))
V=int32(*_i16(a,uint32(o)))
x=U*V
W=int32(uint32(x*d>>(uint(b)%32)*c+x)>>(uint(b)%32))+w
*_u16(a,uint32(u))=uint16(W)
k=4
y=f+k
l=6
z=g+l
X=int32(*_i16(a,uint32(z)))
A=h+l
Y=int32(*_i16(a,uint32(A)))
B=X*Y
C=q*((B*d>>(uint(b)%32)*c+B)>>(uint(b)%32))
D=int32(uint32(C*218038272>>(uint(b)%32)*c-C)>>(uint(b)%32))
*_u16(a,uint32(y))=uint16(D)
E=g+k
Z=int32(*_i16(a,uint32(E)))
F=h+k
aa=int32(*_i16(a,uint32(F)))
G=Z*aa
ab=D+int32(uint32(G*d>>(uint(b)%32)*c+G)>>(uint(b)%32))
*_u16(a,uint32(y))=uint16(ab)
H=f+l
ac=int32(*_i16(a,uint32(z)))
ad=int32(*_i16(a,uint32(F)))
I=ac*ad
J=int32(uint32(I*d>>(uint(b)%32)*c+I)>>(uint(b)%32))
*_u16(a,uint32(H))=uint16(J)
ae=int32(*_i16(a,uint32(E)))
af=int32(*_i16(a,uint32(A)))
K=ae*af
ag=int32(uint32(K*d>>(uint(b)%32)*c+K)>>(uint(b)%32))+J
*_u16(a,uint32(H))=uint16(ag)
L=e+8
if L!=512{e=L
j=j+i
continue
}
break
break
}
return
}
func Fn37278(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,H,I,b,J,K,d,L,N,O,P,e,Q,s,k int32
var R,S,T,h,U,V,c,W,t,X,u,v,l,w,i,Y int32
var j,Z,x,aa,n,o,p,q,y,ab,z,f,ac,g,A,r int32
var B,ad,C,ae,af,ag,D,E,ah,ai,aj,ak,al,am int32
F=m.G0
G=m.G4
if F-G<65536{goto i
}
H=m.G0
m.G0=H-32
if l1!=2{goto j
}
b=Fn16153(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0)+8)
if K!=0{goto d
}
d=Fn16153(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+8)
if N!=0{goto k
}
P= *(*int32)(unsafe.Add(a,_consts[135]))
e=m.T0[P].(func(*base.Module,int32)int32)(m,12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if e==0{goto h
}
s=0
*_i32(a,uint32(e)+8)=s
*_i64(a,uint32(e))=0
if d==s{goto b
}
k= *_i32(a,uint32(d))
if k==0{goto b
}
if b==0{goto b
}
R= *_i32(a,uint32(d)+8)
if R==0{goto b
}
S= *_i32(a,uint32(b))
if S==0{goto b
}
T= *_i32(a,uint32(b)+8)
if T==0{goto b
}
if k<=0{goto b
}
h=0
l:U= *_i32(a,uint32(d))
if U<=h{goto c
}
V= *_i32(a,uint32(d)+8)
c= *_i32(a,uint32(V+h<<2))
if c==0{goto c
}
W= *_i32(a,uint32(c)+4)
if W!=18{goto m
}
u= *_i32(a,uint32(b))
if u<=0{goto c
}
v=0
l=v
w=v
i=u
n:Y= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(Y+l))
Z= *_i32(a,uint32(j)+4)
if Z!=18{g=i
goto f
}
if c==j{goto g
}
x= *_i32(a,uint32(c))
if x==0{g=i
goto f
}
aa= *_i32(a,uint32(j))
if aa!=x{g=i
goto f
}
n= *_i32(a,uint32(c)+12)
o= *_i32(a,uint32(j)+12)
if n==o{goto o
}
if n==0{goto p
}
if o==0{goto q
}
p=n
q=o
r:y=int32(*_u8(a,uint32(p)))
ab=int32(*_u8(a,uint32(q)))
if y!=ab{goto s
}
z=1
if y!=0{p=p+z
q=q+z
goto r
}
f=1
e:if f!=0{goto g
}
ac= *_i32(a,uint32(b))
g=ac
f:A=w+1
if A<g{l=l+4
w=A
i=g
goto n
}
c:D=h+1
if D!=k{h=D
goto l
}
b:E=e
t:Fn16157(m,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn16157(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn16165(m,E)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn16145(m,l0,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d:am=m.G0
m.G0=am+32
return
i:base.Wasm_trap_unreachable()
for{}
j:Fn16139(m,l0,12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if l0==0{goto d
}
*_i32(a,uint32(l0)+8)=12
goto d
a:return
k:Fn16157(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
h:E=0
goto t
g:ae=Fn16161(m,e,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if 0<=ae{goto c
}
Fn16157(m,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto h
u:r=X
B=t
v:ad= *_i32(a,uint32(r))
if ad==c{goto g
}
C=B-1
if C!=0{r=r+4
B=C
goto v
}
goto c
m:t= *_i32(a,uint32(b))
if t<=0{goto c
}
X= *_i32(a,uint32(b)+8)
goto u
o:f=1
goto e
p:f=0
goto e
q:f=0
goto e
s:f=0
goto e
}
func Fn37433(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,g,s,t,u,h,L,N,O,v,w,b,i,j int32
var k,P,Q,R,x,l,c,n,y,z,A,B,e,d,S,C int32
var o,D,f,E,T,U,F,V,G,H,I int32
var W,X,Y,J,K,Z int64
if l1!=0{goto h
}
p=0
i:if p==0{goto j
}
W= *_i64(a,uint32(l0)+8)
if W==0{goto a
}
q=int32(*_u8(a,uint32(l1)))
if q==0{goto k
}
r=q
g=l1+1
s=5381
l:t=s*33+r&255
u=int32(*_u8(a,uint32(g)))
if u!=0{r=u
g=g+1
s=t
goto l
}
h=t
m:L= *_i32(a,uint32(l0)+16)
N= *_i32(a,uint32(l0))
O=base.I32_rem_u_s(h,N)
v=L+O<<2
w= *_i32(a,uint32(v))
if w==0{goto a
}
i=w
k=0
b=i
j=k
n:P= *_i32(a,uint32(b)+28)
if P!=h{goto d
}
Q= *_i32(a,uint32(b))
R=Fn37990(m,l1,Q)
a=m.M
if R!=0{goto d
}
X= *_i64(a,uint32(b)+8)
if X== -1{goto o
}
*_i64(a,uint32(b)+16)= -1
b:return 1
h:p=l0
goto i
j:if l2!=0{goto p
}
q:return 0
p: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=18
goto q
e:return 0
a:if l2!=0{goto r
}
s:goto e
k:h=5381
goto m
d:I= *_i32(a,uint32(b)+24)
if I!=0{i=I
k=b
b=i
j=k
goto n
}
goto a
o:x= *_i32(a,uint32(b)+24)
if j!=0{goto t
}
*_i32(a,uint32(v))=x
u:Fn38023(m,b)
a=m.M
Y= *_i64(a,uint32(l0)+8)
J=Y-1
*_i64(a,uint32(l0)+8)=J
l= *_i32(a,uint32(l0))
if uint32(l)<257{goto b
}
if base.F64_ge(base.F64_convert_i64_u(J),base.F64_mul(base.F64_convert_i32_u(l),float64(0.01)))!=0{goto b
}
c=int32(uint32(l)>>1)
n= *_i32(a,uint32(l0))
if c!=n{goto v
}
w:H=1
x:if H!=0{goto b
}
goto e
t: *_i32(a,uint32(j)+24)=x
goto u
v:y=4
z=0
if c==z{e=z
goto f
}
K=base.I64_extend_i32_u(c)*base.I64_extend_i32_u(y)
A=base.I32_wrap_i64(K)
if uint32(c|y)<65536{e=A
goto f
}
if base.I32_wrap_i64(int64(uint64(K)>>32))!=0{goto y
}
B=A
z:e=B
f:d=Fn38022(m,e)
a=m.M
if d==0{goto c
}
S=int32(*_u8(a,uint32(d-4)))
if S&3==0{goto c
}
if e==0{goto c
}
base.MemoryFill(m,d,int32(0),e)
c:if d==0{goto A
}
C= *_i32(a,uint32(l0)+16)
Z= *_i64(a,uint32(l0)+8)
if Z==0{goto g
}
if n==0{goto g
}
o=0
B:D= *_i32(a,uint32(C+o<<2))
if D!=0{goto C
}
D:G=o+1
if G!=n{o=G
goto B
}
g:Fn38023(m,C)
a=m.M
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+16)=d
goto w
y:B= -1
goto z
A:if l2!=0{goto E
}
F:H=0
goto x
E: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=14
goto F
C:f=D
G:E= *_i32(a,uint32(f)+24)
T= *_i32(a,uint32(f)+28)
U=base.I32_rem_u_s(T,c)
F=d+U<<2
V= *_i32(a,uint32(F))
*_i32(a,uint32(f)+24)=V
*_i32(a,uint32(F))=f
if E!=0{f=E
goto G
}
goto D
r: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=9
goto s
}
func Fn37860(m*base.Module,l0 float64)float64{o:=m.M
var h int64
var d,e,i int32
var c,a,f,b,j,k,p,q,l,n,g float64
h=base.I64_reinterpret_f64(l0)
d=base.I32_wrap_i64(int64(uint64(h)>>32))&2147483647
if 1141899264<=uint32(d){goto c
}
if uint32(d)<=1071382527{goto d
}
c=base.F64_abs(l0)
if uint32(d)<=1072889855{goto e
}
if uint32(d)<=1073971199{goto f
}
a=base.F64_div(float64(-1),c)
e=3
a:f=base.F64_mul(a,a)
b=base.F64_mul(f,f)
j=base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(-0.036531572744216916)),float64(-0.058335701337905735))),float64(-0.0769187620504483))),float64(-0.11111110405462356))),float64(-0.19999999999876483)))
k=base.F64_mul(f,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(0.016285820115365782)),float64(0.049768779946159324))),float64(0.06661073137387531))),float64(0.09090887133436507))),float64(0.14285714272503466))),float64(0.3333333333333293)))
if uint32(d)<=1071382527{goto g
}
i=e<<3
p= *(*float64)(unsafe.Add(o,uint32(i)+uint32(_consts[208])))
q= *(*float64)(unsafe.Add(o,uint32(i)+uint32(_consts[209])))
l=base.F64_sub(p,base.F64_sub(base.F64_sub(base.F64_mul(a,base.F64_add(j,k)),q),a))
if h<0{goto h
}
n=l
i:g=n
b:return g
c:if base.F64_ne(l0,l0)!=0{g=l0
goto b
}
return base.F64_copysign(float64(1.5707963267948966),l0)
d:if 1044381696<=uint32(d){a=l0
e= -1
goto a
}
g=l0
goto b
e:if!(uint32(d)<=1072037887){a=base.F64_div(base.F64_add(c,float64(-1)),base.F64_add(c,float64(1)))
e=1
goto a
}
a=base.F64_div(base.F64_add(base.F64_add(c,c),float64(-1)),base.F64_add(c,float64(2)))
e=0
goto a
f:a=base.F64_div(base.F64_add(c,float64(-1.5)),base.F64_add(base.F64_mul(c,float64(1.5)),float64(1)))
e=2
goto a
g:return base.F64_sub(a,base.F64_mul(a,base.F64_add(j,k)))
h:n=base.F64_neg(l)
goto i
}
func Fn37877(m*base.Module,l0 float64,l1 float64)float64{var b,g,a,u,v,w,x,h,y,z,A,i,j,k,B,C int64
var l,n,c,o,D,p,E int64
var F,q,G,H,I,J,r,d,K,L,M,s,e,N,O,t int32
var P,Q,f int32
var R,S float64
b=base.I64_reinterpret_f64(l1)
g=b<<1
if g==0{goto a
}
if base.F64_ne(l1,l1)!=0{goto a
}
a=base.I64_reinterpret_f64(l0)
F=2047
q=base.I32_wrap_i64(int64(uint64(a)>>52))&F
if q!=F{goto d
}
a:R=base.F64_mul(l0,l1)
return base.F64_div(R,R)
d:u=a<<1
if uint64(u)<=uint64(g){goto e
}
G=base.I32_wrap_i64(int64(uint64(b)>>52))&2047
if q==0{goto f
}
d=q
h=a&4503599627370495|4503599627370496
g:if G==0{goto h
}
e=G
i=b&4503599627370495|4503599627370496
i:if e<d{goto j
}
l=h
t=d
k:n=l-i
if n<0{c=l
goto b
}
if n!=0{c=n
goto b
}
return base.F64_mul(l0,float64(0))
e:if g==u{goto l
}
S=l0
m:return S
l:S=base.F64_mul(l0,float64(0))
goto m
f:H=0
v=a<<12
if 0<=v{goto n
}
r=H
o:d=r
h=a<<(uint(base.I64_extend_i32_u(1-r))%64)
goto g
n:w=v
I=H
p:J=I-1
x=w<<1
if 0<=x{w=x
I=J
goto p
}
r=J
goto o
h:K=0
y=b<<12
if 0<=y{goto q
}
s=K
r:e=s
i=b<<(uint(base.I64_extend_i32_u(1-s))%64)
goto i
q:z=y
L=K
s:M=L-1
A=z<<1
if 0<=A{z=A
L=M
goto s
}
s=M
goto r
j:j=h
N=d
t:k=j-i
if k<0{B=j
goto c
}
if k!=0{B=k
goto c
}
return base.F64_mul(l0,float64(0))
u:l=C
t=e
goto k
c:C=B<<1
O=N-1
if e<O{j=C
N=O
goto t
}
goto u
b:if uint64(c)<=4503599627370495{goto v
}
p=c
f=t
w:if 0<f{goto x
}
E=int64(uint64(p)>>(uint(base.I64_extend_i32_u(1-f))%64))
y:return base.F64_reinterpret_i64(E|a&int64(-9223372036854775807-1))
v:o=c
P=t
z:Q=P-1
D=o<<1
if uint64(o)<2251799813685248{o=D
P=Q
goto z
}
p=D
f=Q
goto w
x:E=p-4503599627370496|base.I64_extend_i32_u(f)<<52
goto y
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
