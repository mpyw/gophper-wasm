//go:build !arm64 && !amd64

package p225
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p224"
"math"
"unsafe"
)
func Fn147(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,b,i,j,k,l,n,o,p,q,r,s,t,u int32
var v,w,x,y int32
var z,A,B,C,D,E,F,G,H,c,d int64
var e float64
f=int32(*_u8(a,uint32(l0-8)))
if f==0{goto d
}
b=l0-16
i= *_i32(a,uint32(l1)+16)
switch i-1{case 0:goto e
default:case 3:goto f
case 5:goto g
}
b:v=Fn13554(m,l0,l1,l2,l3,l4)
a=m.M
w=m.ExcPending
if w!=0{goto h
}
return v
d:g=Fn13554(m,l0,l1,l2,l3,l4)
a=m.M
h=m.ExcPending
if h==0{return g
}
h:return 0
i: *_i32(a,uint32(l4)+8)=2
return l4
c: *_i32(a,uint32(l4)+8)=4
*_i64(a,uint32(l4))=d
return l4
a:if c== -9999999{goto i
}
d=c
goto c
j:y= *_i32(a,uint32(b))
H= *_i64(a,uint32(y))
c=H
goto a
k:x= *_i32(a,uint32(b))
G= *_i64(a,uint32(x)+48)
e=base.F64_div(base.F64_convert_i64_s(G),float64(1e+06))
if base.F64_eq(e,float64(-1))!=0{goto l
}
*_i32(a,uint32(l4)+8)=5
*_f64(a,uint32(l4))=e
return l4
f:t= *_i32(a,uint32(l1)+20)
if t!=1937334628{goto b
}
u= *_i32(a,uint32(b))
F= *_i64(a,uint32(u)+72)
c=F
goto a
g:q= *_i32(a,uint32(l1)+20)
r=int32(*_u16(a,uint32(l1+24)))
if q^1702260329|(r^29810)!=0{goto b
}
s= *_i32(a,uint32(b))
E=int64(*_i32(a,uint32(s)+68))
c=E
goto a
e:j=int32(*_u8(a,uint32(l1)+20))
switch j-100{case 0:goto m
default:goto b
case 2:goto k
case 4:goto n
case 5:goto o
case 9:goto p
case 15:case 21:goto j
}
p= *_i32(a,uint32(b))
D= *_i64(a,uint32(p)+40)
c=D
goto a
o:o= *_i32(a,uint32(b))
C= *_i64(a,uint32(o)+32)
c=C
goto a
n:n= *_i32(a,uint32(b))
B= *_i64(a,uint32(n)+24)
c=B
goto a
m:l= *_i32(a,uint32(b))
A= *_i64(a,uint32(l)+16)
c=A
goto a
p:k= *_i32(a,uint32(b))
z= *_i64(a,uint32(k)+8)
c=z
goto a
l:d= -1
goto c
}
func Fn343(m*base.Module,l0 int32,l1 int32,l2 int32)int64{a:=m.M
var f,n,d,o,p,q,b,g,t,h,u,i,v,j,w,k int32
var x,r,c,e,s,l,y,z,A int32
var B int64
f= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(f)))
if uint32((n-58)&255)<=245{goto c
}
b=f
d:g=b+1
*_i32(a,uint32(l0))=g
t=int32(*_u8(a,uint32(b)+1))
if 9<uint32((t-48)&255){c=g
goto a
}
if uint32(l1)<2{c=g
goto a
}
h=b+2
*_i32(a,uint32(l0))=h
u=int32(*_u8(a,uint32(b)+2))
if 9<uint32((u-48)&255){c=h
goto a
}
if uint32(l1)<3{c=h
goto a
}
i=b+3
*_i32(a,uint32(l0))=i
v=int32(*_u8(a,uint32(b)+3))
if 9<uint32((v-48)&255){c=i
goto a
}
if uint32(l1)<4{c=i
goto a
}
j=b+4
*_i32(a,uint32(l0))=j
w=int32(*_u8(a,uint32(b)+4))
if 9<uint32((w-48)&255){c=j
goto a
}
if uint32(l1)<5{c=j
goto a
}
k=b+5
*_i32(a,uint32(l0))=k
x=int32(*_u8(a,uint32(b)+5))
if 9<uint32((x-48)&255){c=k
goto a
}
if uint32(l1)<6{c=k
goto a
}
r=b+6
*_i32(a,uint32(l0))=r
c=r
a:e=c-b
if l2!=0{goto e
}
f:s=1
l=Fn11470(m,s,e+s)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if e!=0{goto g
}
h:B=Fn37979(m,l,0,10)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
Fn11415(m,l)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
return B
c:d=f+1
o=n
i:if o&255==0{goto j
}
*_i32(a,uint32(l0))=d
p=int32(*_u8(a,uint32(d)))
q=d+1
if uint32((p-58)&255)<246{d=q
o=p
goto i
}
b=q-1
goto d
j:return-9999999
e: *_i32(a,uint32(l2))=e
goto f
b:return 0
g:base.MemoryCopy(m,l,b,e)
goto h
}
func Fn808(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var c,f,d,l int64
var b,g,h,n,o,i,p,q,j,r,s,e,k,t,u int32
c=l1
b= *_i32(a,uint32(l0)+4)
switch l2{case 0:j= *_i32(a,uint32(b)+8)
if uint64(base.I64_extend_i32_u(j))<uint64(c){*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=j
return-1
}
*_i64(a,uint32(l3))=c
*_u32(a,uint32(b)+4)=uint32(c)
r=int32(*_u16(a,uint32(l0)+80))
s=r&65015
*_u16(a,uint32(l0)+80)=uint16(s)
return 0
case 1:g= *_i32(a,uint32(b)+4)
f=base.I64_extend_i32_u(g)
if c<0{if uint64(f)<uint64(0-c){*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=0
return-1
}
h=g+base.I32_wrap_i64(c)
*_i32(a,uint32(b)+4)=h
*_i64(a,uint32(l3))=base.I64_extend_i32_u(h)
n=int32(*_u16(a,uint32(l0)+80))
o=n&65015
*_u16(a,uint32(l0)+80)=uint16(o)
return 0
}
d=c+f
i= *_i32(a,uint32(b)+8)
if uint64(base.I64_extend_i32_u(i))<uint64(d){*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=i
return-1
}
*_i64(a,uint32(l3))=d
*_u32(a,uint32(b)+4)=uint32(d)
p=int32(*_u16(a,uint32(l0)+80))
q=p&65015
*_u16(a,uint32(l0)+80)=uint16(q)
return 0
case 2:e= *_i32(a,uint32(b)+8)
if 0<c{*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=e
return-1
}
if uint64(base.I64_extend_i32_u(e))<uint64(0-c){*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=0
return-1
}
k=e+base.I32_wrap_i64(c)
*_i32(a,uint32(b)+4)=k
*_i64(a,uint32(l3))=base.I64_extend_i32_u(k)
t=int32(*_u16(a,uint32(l0)+80))
u=t&65015
*_u16(a,uint32(l0)+80)=uint16(u)
return 0
default:l=int64(*_u32(a,uint32(b)+4))
*_i64(a,uint32(l3))=l
return-1
}
}
func Fn1090(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
var r,s,t,u,v,w,x,y,z,A,B,C,D,E,F,G int32
var H,I,J,K,L,M,N,O,P,Q int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=a,c,e,g,i,k,n,p,r,t,v,x,z,B,D,F
_,_,_,_,_=H,J,L,N,P
a=Fn11936(m,9252056,13,0,1,l1)
b=m.ExcPending
if b!=0{goto a
}
c=Fn11936(m,9252183,10,1,1,l1)
d=m.ExcPending
if d!=0{goto a
}
e=Fn11936(m,9274511,10,2,1,l1)
f=m.ExcPending
if f!=0{goto a
}
g=Fn11936(m,9277174,10,3,1,l1)
h=m.ExcPending
if h!=0{goto a
}
i=Fn11936(m,9214219,12,4,1,l1)
j=m.ExcPending
if j!=0{goto a
}
k=Fn11936(m,9241050,13,0,1,l1)
l=m.ExcPending
if l!=0{goto a
}
n=Fn11936(m,9184705,13,2,1,l1)
o=m.ExcPending
if o!=0{goto a
}
p=Fn11936(m,9278499,12,1,1,l1)
q=m.ExcPending
if q!=0{goto a
}
r=Fn11936(m,9184741,25,0,1,l1)
s=m.ExcPending
if s!=0{goto a
}
t=Fn11936(m,9278656,24,1,1,l1)
u=m.ExcPending
if u!=0{goto a
}
v=Fn11936(m,9184767,22,2,1,l1)
w=m.ExcPending
if w!=0{goto a
}
x=Fn11936(m,9278681,21,3,1,l1)
y=m.ExcPending
if y!=0{goto a
}
z=Fn11936(m,9274522,16,4,1,l1)
A=m.ExcPending
if A!=0{goto a
}
B=Fn11936(m,9277185,16,5,1,l1)
C=m.ExcPending
if C!=0{goto a
}
D=Fn11936(m,9191201,18,0,1,l1)
E=m.ExcPending
if E!=0{goto a
}
F=Fn11936(m,9251907,16,1,1,l1)
G=m.ExcPending
if G!=0{goto a
}
H=Fn11936(m,9252028,27,2,1,l1)
I=m.ExcPending
if I!=0{goto a
}
J=Fn11936(m,9252158,24,3,1,l1)
K=m.ExcPending
if K!=0{goto a
}
L=Fn11936(m,9274783,28,2,1,l1)
M=m.ExcPending
if M!=0{goto a
}
N=Fn11936(m,9254114,21,4,1,l1)
O=m.ExcPending
if O!=0{goto a
}
P=Fn11936(m,9254054,25,8,1,l1)
Q=m.ExcPending
if Q==0{return 0
}
a:return 0
}
func Fn1159(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,e,b,f,r,k,s,t,l,u,g,v,n,w,x,y int32
var z,o,p,c,A,d,B,q,C,D,h int32
var i int64
j=0
e=m.G0
b=e+ -64
m.G0=b
f= *_i32(a,uint32(l3)+16)
r= *_i32(a,uint32(f)+28)
switch r-2{case 0:goto d
case 1:goto e
default:h=j
}
c:m.G0=b- -64
return h
d:l=1
u= *_i32(a,uint32(l3)+504)
*_i32(a,uint32(l3)+504)=u+l
*_i32(a,uint32(b)+24)=776
*_i32(a,uint32(b)+16)=l3+504
g= *_i32(a,uint32(f)+24)
if g!=0{goto f
}
n=l
g: *_i32(a,uint32(b)+56)=4
*_i32(a,uint32(b)+40)=n
*_i64(a,uint32(b)+48)=base.I64_extend_i32_u(l2)
Fn1191(m,l3,f,b,3,e+-48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*_u8(a,uint32(b)+8))
if x==0{goto h
}
Fn1136(m,l3,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(b)+8))
switch z-4{case 0:goto i
default:d=0
case 2:goto j
}
b:Fn13803(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
q=d
k:Fn13803(m,e+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn13803(m,e+-32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=q
goto c
e:k= *_i32(a,uint32(f)+20)
if k==0{h=j
goto c
}
s=Fn37944(m,l0,1,l2,k)
a=m.M
t=m.ExcPending
if t==0{h=s
goto c
}
a:return 0
f:v= *_i32(a,uint32(g))
*_i32(a,uint32(g))=v+1
*_i32(a,uint32(b)+32)=g
n=265
goto g
h:q=268435456
goto k
i:i= *_i64(a,uint32(b))
if base.B2i32(2<=uint64(i-268435456))&base.B2i32(i!=0)==0{goto l
}
Fn13880(m,9293187,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=268435456
goto b
j:o= *_i32(a,uint32(b))
p= *_i32(a,uint32(o)+16)
if uint32(l2)<uint32(p){goto m
}
c=p
n:if c==0{d=c
goto b
}
base.MemoryCopy(m,l0,o+20,c)
d=c
goto b
m:c=l2
goto n
l:d=base.I32_wrap_i64(i)
goto b
}
func Fn1183(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,q,B,e,C,j,b,D,E,f,F,r,G,k,l,s int32
var t,u,g,v,h,w,H,n,I,J,K,o,L,N,x,O int32
var P,p,y,i,Q,c,d,R,z,S,T int32
A= *_i32(a,uint32(l0)+28)
if A!=2{goto e
}
j=l0+48
b= *(*int32)(unsafe.Add(a,_consts[0]))
D=int32(*_u8(a,uint32(l0)+56))
if D==8{goto f
}
n=b
g:if n==0{goto h
}
J= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,J+20,0,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
e:q=2
Fn11502(m,q,q)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
C=m.ExcPending
if C==0{return
}
a:return
b:o=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==6{goto i
}
x=Fn11520(m,o,2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if x!=0{p=x
goto d
}
Fn11503(m,9,2,0,4,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return
f:if b==0{goto b
}
E= *_i32(a,uint32(j))
f= *_i32(a,uint32(E)+16)
if f==b{goto b
}
F=int32(*_u8(a,uint32(b)+16))
if F&1!=0{goto j
}
u=f
k:g= *_i32(a,uint32(u)+8)
v=base.B2i32(g==b)
if g==b{h=v
goto c
}
if g!=0{u=g
goto k
}
h=v
c:w=h
l:if w!=0{goto b
}
H= *(*int32)(unsafe.Add(a,_consts[0]))
n=H
goto g
j:r= *_i32(a,uint32(f)+312)
if r==0{goto m
}
G= *_i32(a,uint32(f)+328)
k=G
l=r-1
n:s= *_i32(a,uint32(k))
t=base.B2i32(s==b)
if s==b{h=t
goto c
}
if l!=0{k=k+4
l=l-1
goto n
}
h=t
goto c
m:w=0
goto l
h:Fn11503(m,9,1,0,18,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
d:y= *_i32(a,uint32(p)+16)
if y<0{goto o
}
i=Fn24526(m,p+20,y)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if i!=0{goto p
}
*_i32(a,uint32(l1)+8)=2
return
i:N= *_i32(a,uint32(o))
p=N
goto d
o: *_i32(a,uint32(l1)+8)=2
return
p:c=Fn37997(m,i)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
z=d+20
if c!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
S=0
*_u8(a,uint32(c+z))=uint8(S)
Fn24417(m,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
q:base.MemoryCopy(m,z,i,c)
goto r
}
func Fn1362(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,x,b,y,k,z,A,e,l,n,B,C,D,E,f,o int32
var p,g,F,h,q,r,s,t,G,H,c,u,v,d,i,I int32
var J,K,w,L,N,O int32
j=0
x=m.G0
b=x-48
m.G0=b
*_i32(a,uint32(b)+40)=j
*_i32(a,uint32(b)+32)=j
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+36
*_i32(a,uint32(b)+20)=b+40
*_i32(a,uint32(b)+24)=b+32
*_i32(a,uint32(b)+28)=b+44
if l2!=0{goto e
}
k=8527515
f:z=Fn11538(m,y,k,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
l=e-16
n= *_i32(a,uint32(l))
if n==0{goto g
}
E= *_i32(a,uint32(n))
f= *_i32(a,uint32(b)+36)
if f==0{goto h
}
o=1
p=0
g=Fn15204(m,f,-1,p)
a=m.M
if g==p{h=o
goto d
}
if f==g{h=o
goto d
}
F=int32(*_u8(a,uint32(g)))
h=base.B2i32(F&255!=0)
d:q=h
i:if q!=0{goto j
}
c= *_i32(a,uint32(b)+32)
if l2==0{goto c
}
if c==0{goto c
}
u= *_i32(a,uint32(b)+44)
if uint32(u)<2{goto c
}
v=u+c
d=c
k:if uint32(v-2)<uint32(d){goto c
}
i=Fn37982(m,d,63,v-1-d)
a=m.M
if i==0{goto c
}
I=int32(*_u8(a,uint32(i)+1))
if I!=62{d=i+1
goto k
}
Fn1427(m,5,8719997,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b+48
return
e:k=8549570
goto f
a:return
g:B= *_i32(a,uint32(e)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b))=C
Fn13876(m,0,9202913,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
h:q= -1
goto i
j:r= *_i32(a,uint32(e-12))
if r!=0{goto l
}
m:t=10401464
n:G=int32(*_u8(a,uint32(t)+9))
Fn1428(m,5,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:s= *_i32(a,uint32(r)+4)
if s!=0{t=s
goto n
}
goto m
c:K= *_i32(a,uint32(b)+36)
w=Fn15377(m,E,K,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if w==0{goto o
}
Fn1735(m,w,l1,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
o:Fn1428(m,11,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
goto b
}
func Fn1364(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,J,c,o,K,p,L,f,N,q,r,O,s,d,P,Q int32
var t,u,v,w,x,y,R,g,e,z,A,S,T,U,h,b int32
var B,C,i,V,j,D,E,F,G,W,X,Y,H,Z,aa,k int32
var ab,I,ac,ad,ae,af,ag,l,ah,ai int32
n=0
J=m.G0
c=J-16
m.G0=c
o=1
K= *_i32(a,uint32(l0)+28)
if K!=o{goto h
}
f=l0+48
N=int32(*_u8(a,uint32(l0)+56))
if N!=6{goto i
}
s= *_i32(a,uint32(f))
if s!=0{d=s
goto d
}
g=0
j:e= *_i32(a,uint32(l0)+16)
z=e-16
A= *_i32(a,uint32(z))
if A==0{goto k
}
h= *_i32(a,uint32(A))
b=g+20
if b==0{goto l
}
B=1
C=0
i=Fn15204(m,b,-1,C)
a=m.M
if i==C{j=B
goto e
}
if b==i{j=B
goto e
}
V=int32(*_u8(a,uint32(i)))
j=base.B2i32(V&255!=0)
e:D=j
m:if D!=0{goto n
}
Y= *_i32(a,uint32(h)+4)
if Y!=13{goto c
}
H= *_i32(a,uint32(e-12))
if H==0{goto c
}
Z=int32(*_u8(a,uint32(H)+24))
if Z!=2{goto c
}
aa= *_i32(a,uint32(g)+16)
k=Fn13711(m,b,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if k!=0{goto o
}
I=b
p:ac=Fn15375(m,h,I)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn11415(m,k)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
l=ac
q:if l==0{goto r
}
Fn1735(m,l,l1,z)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b:m.G0=c+16
return
f:Fn11503(m,v,x,0,y,w)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
h:p=1
Fn11502(m,p,p)
a=m.M
L=m.ExcPending
if L==0{v=o
w=n
x=n
y=0
goto f
}
a:return
g:v=u
w=f
x=t
y=16
goto f
d:P= *_i32(a,uint32(d)+16)
Q=Fn37997(m,d+20)
a=m.M
if P==Q{g=d
goto j
}
t=1
u=9
goto g
i:q=1
r=Fn11520(m,f,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if r!=0{d=r
goto d
}
t=q
u=9
goto g
k:S= *_i32(a,uint32(e)+16)
T= *_i32(a,uint32(S)+4)
*_i32(a,uint32(c))=T
Fn13876(m,0,9202913,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
l:D= -1
goto m
n:E= *_i32(a,uint32(e-12))
if E!=0{goto s
}
t:G=10401464
u:W=int32(*_u8(a,uint32(G)+9))
Fn1428(m,5,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
s:F= *_i32(a,uint32(E)+4)
if F!=0{G=F
goto u
}
goto t
c:af=Fn15375(m,h,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
l=af
goto q
o:I=k
goto p
r:Fn1428(m,11,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
goto b
}
func Fn1545(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,Q,at,c,au,av,aw,R,f,g,S,y,z,T,ax,U int32
var o,V,A,B,W,ay,X,p,Y,q,az,Z,i,C,r,j int32
var D,aa,aA,aB,ab,aC,k,ac,E,ad,F,G,ae,aD,af,s int32
var ag,e,aE,H,t,l,I,ah,aF,aG,ai,aH,n,aj,h,ak int32
var J,K,al,aI,am,u,an,L,N,ao,aJ,ap,v,aq,d,aK int32
var aL,O,aM,aN,aO,ar,w,aP,as,P,aQ,aR,aS,aT,aU,aV int32
var x int32
_,_,_=aK,aR,aT
b=0
if l0==b{c=b
goto n
}
Q= *_i32(a,uint32(l0))
if Q==0{c=b
goto n
}
at= *_i32(a,uint32(Q))
c=at
n:if c==0{goto q
}
av=int32(*_u8(a,uint32(l1)+8))
if av==1{goto g
}
aw= *_i32(a,uint32(l1))
R= *_i32(a,uint32(aw-16))
if R==0{goto g
}
f= *_i32(a,uint32(R))
g= *_i32(a,uint32(f)+8)
S=8419902
if g==S{goto r
}
if g==0{goto s
}
y=g
z=S
t:T=int32(*_u8(a,uint32(y)))
ax=int32(*_u8(a,uint32(z)))
if T!=ax{goto u
}
U=1
if T!=0{y=y+U
z=z+U
goto t
}
o=1
h:if o==0{goto v
}
w:if c==0{goto o
}
Y= *_i32(a,uint32(c)+12)
if Y==0{goto o
}
q=Y
x:az= *_i32(a,uint32(q)+4)
if az==1{goto y
}
Z= *_i32(a,uint32(q)+24)
if Z!=0{q=Z
goto x
}
o:i=0
z:if i==0{d=b
goto b
}
C= *(*int32)(unsafe.Add(a,_consts[1]))
r=0
j= *_i32(a,uint32(i)+36)
if j==r{k=r
goto c
}
D= *_i32(a,uint32(j)+16)
if C==D{goto A
}
if D&1!=0{goto B
}
aa=D
C:if aa!=0{k=r
goto c
}
aA= *_i32(a,uint32(j)+8)
aB=Fn15581(m,aA,C)
a=m.M
if aB==0{k=r
goto c
}
ab=1
aC= *_i32(a,uint32(j)+16)
if aC!=0{k=ab
goto c
}
*_i32(a,uint32(j)+16)=C
k=ab
c:ac=k
D:if ac==0{d=b
goto b
}
E= *_i32(a,uint32(i)+8)
ad=8792282
if E==ad{goto E
}
if E==0{goto F
}
F=E
G=ad
G:ae=int32(*_u8(a,uint32(F)))
aD=int32(*_u8(a,uint32(G)))
if ae!=aD{goto H
}
af=1
if ae!=0{F=F+af
G=G+af
goto G
}
s=1
i:if s==0{d=b
goto b
}
ag= *_i32(a,uint32(i)+12)
if ag==0{d=b
goto b
}
e=ag
I:aE= *_i32(a,uint32(e)+4)
if aE!=1{goto j
}
H= *(*int32)(unsafe.Add(a,_consts[1]))
t=0
l= *_i32(a,uint32(e)+36)
if l==t{n=t
goto d
}
I= *_i32(a,uint32(l)+16)
if H==I{goto J
}
if I&1!=0{goto K
}
ah=I
L:if ah!=0{n=t
goto d
}
aF= *_i32(a,uint32(l)+8)
aG=Fn15581(m,aF,H)
a=m.M
if aG==0{n=t
goto d
}
ai=1
aH= *_i32(a,uint32(l)+16)
if aH!=0{n=ai
goto d
}
*_i32(a,uint32(l)+16)=H
n=ai
d:aj=n
M:if aj==0{goto j
}
h= *_i32(a,uint32(e)+8)
ak=8419902
if h==ak{goto N
}
if h==0{goto O
}
J=h
K=ak
P:al=int32(*_u8(a,uint32(J)))
aI=int32(*_u8(a,uint32(K)))
if al!=aI{goto Q
}
am=1
if al!=0{J=J+am
K=K+am
goto P
}
u=1
k:if u!=0{goto R
}
an=8507682
if h==an{goto S
}
if h==0{goto T
}
L=h
N=an
U:ao=int32(*_u8(a,uint32(L)))
aJ=int32(*_u8(a,uint32(N)))
if ao!=aJ{goto V
}
ap=1
if ao!=0{L=L+ap
N=N+ap
goto U
}
v=1
l:if v==0{goto j
}
d=e
b:if d==f{x=b
goto e
}
if d!=0{goto W
}
if c==0{goto p
}
ar= *_i32(a,uint32(c)+12)
if ar==0{goto p
}
w=ar
X:aP= *_i32(a,uint32(w)+4)
if aP==1{goto Y
}
as= *_i32(a,uint32(w)+24)
if as!=0{w=as
goto X
}
p:P=0
Z:if P==0{goto aa
}
aR=Fn1374(m,f,l0,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn15399(m,P,f)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
return 0
e:return x
f:x= -1
goto e
q:Fn1428(m,11,1)
a=m.M
au=m.ExcPending
if au==0{goto f
}
a:return 0
g:Fn1427(m,3,8862026,1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto f
r:o=1
goto h
s:o=0
goto h
u:o=0
goto h
v:V=8507682
if g==V{goto ab
}
if g==0{goto ac
}
A=g
B=V
ad:W=int32(*_u8(a,uint32(A)))
ay=int32(*_u8(a,uint32(B)))
if W!=ay{goto ae
}
X=1
if W!=0{A=A+X
B=B+X
goto ad
}
p=1
m:if p==0{goto g
}
goto w
ab:p=1
goto m
ac:p=0
goto m
ae:p=0
goto m
y:i=q
goto z
A:ac=1
goto D
B:aa=0
goto C
E:s=1
goto i
F:s=0
goto i
H:s=0
goto i
af:d=0
goto b
j:aq= *_i32(a,uint32(e)+24)
if aq!=0{e=aq
goto I
}
goto af
J:aj=1
goto M
K:ah=0
goto L
N:u=1
goto k
O:u=0
goto k
Q:u=0
goto k
R:d=e
goto b
S:v=1
goto l
T:v=0
goto l
V:v=0
goto l
W:aK=Fn1374(m,f,l0,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
O=Fn15402(m,d,f)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if O==0{x=b
goto e
}
aN= *_i32(a,uint32(O))
if aN!=0{x=b
goto e
}
Fn447(m,O)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
return 0
Y:P=w
goto Z
aa:Fn1427(m,3,8492193,1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto f
goto f
}
func Fn1734(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var u,c,v,w,x,k,e,y,z,d,A,f,g,B,l,n int32
var h,C,D,E,o,F,i,G,p,q,b,H,I,J,r,j int32
var s,t,K,L int32
u=m.G0
c=u-16
m.G0=c
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+12
w=Fn11538(m,v,8707474,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto c
}
k= *_i32(a,uint32(c)+12)
e= *_i32(a,uint32(k))
y= *_i32(a,uint32(e)+20)
z= *_i32(a,uint32(y))
d=Fn442(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if e==0{goto d
}
if d==0{goto d
}
f=e-z
g= *_i32(a,uint32(f)+4)
if g==0{goto d
}
B= *_i32(a,uint32(d)+4)
l=1
if uint32(l)<uint32(B-l){goto d
}
n=int32(*_u16(a,uint32(g)+24))
h=n&255
if h==0{goto e
}
if l2==h{goto e
}
if l2==2{goto h
}
Fn11510(m,1,8985147,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:m.G0=c+16
return
a:return
d:Fn11510(m,1,8922119,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
e:E=n&65280|l2
*_u16(a,uint32(g)+24)=uint16(E)
if l2!=2{goto b
}
if h==2{goto b
}
o= *_i32(a,uint32(d)+32)
if o==0{goto b
}
F= *_i32(a,uint32(f)+4)
i=Fn1795(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if i!=0{goto i
}
p=0
j: *_i32(a,uint32(F)+12)=i
q= *_i32(a,uint32(o)+12)
if q!=0{goto k
}
b:Fn1735(m,d,l1,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
h:Fn11510(m,1,8985190,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
i:p=i+8
goto j
k:b=q
f:H= *_i32(a,uint32(b)+4)
if H!=1{goto g
}
Fn1578(m,p,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+4)
if J!=1{goto g
}
r= *_i32(a,uint32(b)+12)
if r!=0{b=r
goto f
}
g:j=b
l:s= *_i32(a,uint32(j)+24)
if s!=0{b=s
goto f
}
t= *_i32(a,uint32(j)+20)
if t!=0{j=t
goto l
}
goto b
goto b
}
func Fn2279(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,d,q,e,r,g,s,t,u,h,v,f,b,w,i,j int32
var k,x,c,y,z,A,l,B,n,C,D,E,F,G,H,o int32
var I,J int32
p=m.G0
d=p-16
m.G0=d
*_i32(a,uint32(d)+12)=0
q=Fn37997(m,l1)
a=m.M
e=Fn2242(m,l1,q,1024)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=Fn691(m,e,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(e)+4))
if t&64!=0{goto c
}
u= *_i32(a,uint32(e))
h=u-1
*_i32(a,uint32(e))=h
if h!=0{goto c
}
Fn11415(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:if g==0{goto e
}
f=Fn37997(m,9716809)
a=m.M
b=Fn11462(m,(f+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
i=b+20
if f!=0{goto f
}
g:j=0
*_u8(a,uint32(f+i))=uint8(j)
k= *_i32(a,uint32(l0)+16)
x=Fn37997(m,k)
a=m.M
c=Fn705(m,g,j,k,x,b,-1,d+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{goto d
}
A= *_i32(a,uint32(b))
l=A-1
*_i32(a,uint32(b))=l
if l!=0{goto d
}
Fn11415(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:if c==0{goto h
}
n= *_i32(a,uint32(c)+16)
if n!=0{goto i
}
j:D= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(c)+16)
F=0
*_u8(a,uint32(D+E))=uint8(F)
G=int32(*_u8(a,uint32(c)+4))
if G&64!=0{goto b
}
H= *_i32(a,uint32(c))
o=H-1
*_i32(a,uint32(c))=o
if o!=0{goto b
}
Fn11415(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:J= *_i32(a,uint32(d)+12)
m.G0=d+16
return J
a:return 0
e: *_i32(a,uint32(d)+12)= -1
goto b
f:base.MemoryCopy(m,i,int32(9716809),f)
goto g
h: *_i32(a,uint32(d)+12)= -1
goto b
i:C= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,C,c+20,n)
goto j
}
func Fn2836(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,g,q,r,s,t,h int64
var K,c,L,u,N,v,d,O,P,w,Q,x,y,R,z,A int32
var S,T,U,B,b,V,i,j,C,W,k,X,f,D,E,e int32
var F,Y,Z,G,aa,ab,l,H,n,I,ac,J int32
o=0
K=m.G0
c=K-16
m.G0=c
L= *_i32(a,uint32(l0)+28)
if L!=1{goto e
}
d=l0+48
O=Fn2785(m,d,c+12,1,0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O!=0{goto f
}
w=1
Q= *(*int32)(unsafe.Add(a,_consts[2]))
if Q!=0{i=d
j=w
goto c
}
x=int32(*_u8(a,uint32(d)+8))
if x==10{goto g
}
z=d
A=x
h:switch A&255-2{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
case 4:goto m
case 5:goto n
case 6:goto o
case 7:goto p
case 8,9,13,15:goto q
case 10:goto r
case 11:goto s
case 12:goto t
case 14:goto u
case 16:goto v
case 17:goto w
default:B=8793884
}
x:b=B
a: *_i32(a,uint32(c))=b
Fn11510(m,1,8752155,c)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
i=d
j=w
c:C=0
Fn11503(m,1,j,C,C,i)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
y:m.G0=c+16
return
f:k= *_i32(a,uint32(c)+12)
X= *_i32(a,uint32(k)+8)
if X==1{h= -1
goto d
}
f= *_i32(a,uint32(k))
if f<=0{h=0
goto d
}
D=f&3
E= *_i32(a,uint32(k)+12)
if uint32(f)<4{goto z
}
e=E
F=0
p=o
A:Y= *_i32(a,uint32(e+12))
Z= *_i32(a,uint32(e+8))
G=4
aa= *_i32(a,uint32(e+G))
ab= *_i32(a,uint32(e))
g=base.I64_extend_i32_u(base.I32_popcnt(Y))+(base.I64_extend_i32_u(base.I32_popcnt(Z))+(base.I64_extend_i32_u(base.I32_popcnt(aa))+(p+base.I64_extend_i32_u(base.I32_popcnt(ab)))))
l=F+G
if f&2147483644!=l{e=e+16
F=l
p=g
goto A
}
if D==0{t=g
goto B
}
H=l
q=g
C:n=E+H<<2
r=q
I=D
D:ac= *_i32(a,uint32(n))
s=r+base.I64_extend_i32_u(base.I32_popcnt(ac))
J=I-1
if J!=0{n=n+4
r=s
I=J
goto D
}
t=s
B:h=t
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=h
goto y
e:u=1
Fn11502(m,u,u)
a=m.M
N=m.ExcPending
if N==0{v=0
i=v
j=v
goto c
}
b:return
v:B=8787396
goto x
j:b=8879606
goto a
i:b=8905609
goto a
q:base.Wasm_trap_unreachable()
for{}
w:b=8524527
goto a
u:b=9023364
goto a
t:b=9017202
goto a
n:b=8423666
goto a
s:b=8952703
goto a
r:b=8952984
goto a
p:b=8987399
goto a
m:b=8850815
goto a
l:b=8524692
goto a
k:b=8482294
goto a
o:S= *_i32(a,uint32(z))
T= *_i32(a,uint32(S)+16)
U= *_i32(a,uint32(T)+4)
b=U+20
goto a
g:y= *_i32(a,uint32(d))
R=int32(*_u8(a,uint32(y)+16))
z=y+8
A=R
goto h
z:H=0
q=o
goto C
}
func Fn3039(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,b,c,z,A,i,d,j,B,C,k,l,n,o,f,g int32
var p,q,D,E,r,h,F,s,e,t,u,v,G,w,H,x int32
_,_=B,D
y=m.G0
b=y-32
m.G0=b
*_i32(a,uint32(l0))= -1
c=Fn14354(m,21322912,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if c== -1{goto e
}
d=0
*_i32(a,uint32(b)+8)=d
*(*int32)(unsafe.Add(a,_consts[3]))=d
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=l2
if l2==d{s=d
goto c
}
*_i32(a,uint32(b)+12)=b+24
j=8
*_i32(a,uint32(b)+8)=j
B=Fn14357(m,c,b+20,b+16,b+12,b+j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k= *_i32(a,uint32(b)+8)
if k==8{h=d
goto d
}
l=0
n=k
o=d
f:f=int32(uint32(8-n)>>2)+o
if l&1!=0{h=f
goto d
}
g= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=8
if g!=0{goto g
}
p=0
h:if g!=0{goto i
}
q=0
j:D=Fn14357(m,c,p,q,b+12,b+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
r= *_i32(a,uint32(b)+8)
if r!=8{l=base.B2i32(g==0)
n=r
o=f
goto f
}
h=f
d:F= *(*int32)(unsafe.Add(a,_consts[3]))
switch F{case 0,1:s=h
goto c
default:case 25:goto k
case 28:e=5
goto b
}
e=6
b:t= *_i32(a,uint32(c))
if t!= -1{goto l
}
m:u= *_i32(a,uint32(c)+4)
if u!= -1{goto n
}
o:v= *_i32(a,uint32(c)+8)
if v!= -1{goto p
}
q:G= *_i32(a,uint32(c)+20)
Fn38023(m,G)
a=m.M
w= *_i32(a,uint32(c)+24)
H= *_i32(a,uint32(c)+20)
if w!=H{goto r
}
s:Fn38023(m,c)
a=m.M
x=e
t:m.G0=b+32
return x
a:return 0
e:A= *(*int32)(unsafe.Add(a,_consts[3]))
if A==28{goto u
}
i=1
v:x=i
goto t
u:i=2
goto v
c: *_i32(a,uint32(l0))=s
e=0
goto b
g:p=b+20
goto h
i:q=b+16
goto j
k:e=4
goto b
l:Fn37849(m,t)
a=m.M
goto m
n:Fn37849(m,u)
a=m.M
goto o
p:Fn37849(m,v)
a=m.M
goto q
r:Fn38023(m,w)
a=m.M
goto s
}
func Fn3239(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,C,b,D,j,k,l,E,g,n,o,p,F,q,h,G int32
var d,e,i,r,H,s,I,J,K,L,N,O,P,Q,R,S int32
var t,T,u,v,U,V,w,W,x,X,Y,y,z,A,B,Z int32
var f int32
_,_=K,X
c=0
C=m.G0
b=C-48
m.G0=b
Fn3096(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
if 2<=uint32(j){goto f
}
if j==0{d=c
e=c
goto b
}
g=l0+48
n=int32(*_u8(a,uint32(l0)+56))
if n!=6{goto g
}
q= *_i32(a,uint32(g))
if q!=0{h=q
goto d
}
d=c
e=c
b:i= *_i32(a,uint32(l1))
r=i-16
Fn3096(m,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
s=i-8
I= *_i32(a,uint32(s))
if I!=0{goto h
}
if 157<=uint32(d){goto i
}
if d!=0{goto j
}
R=Fn3107(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
t=R
k:Fn34412(m,b+12,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
u=12
v=i-u
U=Fn31985(m,b+u,v)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(s))=U
w= *_i32(a,uint32(v))
if w<=0{goto l
}
Fn3101(m,w,8642938)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
x= -1
m:X=Fn34397(m,b+12)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
f=x
c:m.G0=b+48
return f
a:return 0
e:Fn11503(m,y,B,0,z,A)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f= -1
goto c
f:k=1
l=0
Fn11502(m,l,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
y=k
z=c
A=l
B=c
goto e
d:G= *_i32(a,uint32(h)+16)
d=G
e=h+20
goto b
g:o=1
if n==o{d=c
e=c
goto b
}
p=Fn11520(m,g,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if p!=0{h=p
goto d
}
y=9
z=5
A=g
B=o
goto e
h:Fn3102(m,r,1,8992082)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f= -1
goto c
i: *_i32(a,uint32(b))=156
K=Fn13850(m,b+12,0,8553833,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+12)
Fn3101(m,1,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+12)
Fn11415(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f= -1
goto c
j:t=e
goto k
l:x=0
goto m
}
func Fn3495(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,p,b,q,r,s,t,f,u,v,w,g,x,h,y,i int32
var z,A,B,C,D,j,d,E,F,k,c,G,H,l,I,J int32
var n,o,K,L,N,O,P,Q,R,S,T,U int32
_=B
e=0
p=m.G0
b=p-16
m.G0=b
*_i32(a,uint32(b)+12)=e
Fn3096(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+24))
t= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=b+12
if s==8{goto c
}
f=0
d:u=Fn11539(m,r,f,9242667,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
w= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(w))
Fn3096(m,g-16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=g-8
y= *_i32(a,uint32(h))
if y==0{goto e
}
*_i32(a,uint32(b)+12)=l1
A= *(*int32)(unsafe.Add(a,_consts[4]))
B=Fn11547(m,l1,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+12)
j= *_i32(a,uint32(D))
d=j-16
Fn3096(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(h))
k=0
c=j-12
if c==k{o=k
goto f
}
G= *_i32(a,uint32(c))
if G<=0{goto g
}
n=0
h:o=n
f:K= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[5]))=K
L= *_i32(a,uint32(c))
if 0<L{goto i
}
P= *_i32(a,uint32(b)+12)
Fn3489(m,P,o,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[5]))=R
S= *_i32(a,uint32(c))
if S<=0{goto b
}
Fn3104(m,d,9061439)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn13803(m,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
b:m.G0=b+16
return
a:return
c:f=l0+16
goto d
e:i=0
Fn13876(m,i,8640307,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
g:H=m.G0
l=H-80
m.G0=l
I=Fn34179(m,F+4,1,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
m.G0=l+80
n=I
goto h
i:Fn3104(m,d,8640376)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn13803(m,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
}
func Fn3670(m*base.Module,l0 int32){b:=m.M
var e,f,g,a,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x int32
var c,d int64
_,_,_,_=j,l,p,t
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
a=g-176
m.G0=a
Fn9005(m)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+132))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+128))=8467682
Fn9007(m,2,a+128)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
c= *(*int64)(unsafe.Add(b,_consts[6]))
d= *(*int64)(unsafe.Add(b,_consts[7]))
if d== -1{goto d
}
*(*int64)(unsafe.Add(b,uint32(a)+120))=d
*(*int64)(unsafe.Add(b,uint32(a)+112))=c
l=Fn11088(m,a+144,31,9010870,a+112)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
b: *(*int32)(unsafe.Add(b,uint32(a)+80))=8572753
*(*int32)(unsafe.Add(b,uint32(a)+84))=a+144
Fn9007(m,2,a+80)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+64))=3001
p=Fn11088(m,a+144,31,9106399,a- -64)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+48))=8743643
*(*int32)(unsafe.Add(b,uint32(a)+52))=a+144
Fn9007(m,2,a+48)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+36))=9240564
*(*int32)(unsafe.Add(b,uint32(a)+32))=8940892
Fn9007(m,2,a+32)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=20702
t=Fn11088(m,a+144,31,9106399,a+16)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=8743239
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+144
Fn9007(m,2,a)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn9008(m)
b=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn11006(m,l0)
b=m.M
x=m.ExcPending
if x!=0{goto a
}
m.G0=a+176
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d: *(*int64)(unsafe.Add(b,uint32(a)+96))=c
j=Fn11088(m,a+144,31,9035548,a+96)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn3849(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,o,p,e,f,q,r,s,t,u,v,c,w,x int32
var y,z,A,B,C,D,d,E,F,G,H,I,J,K,L,N int32
var O,P,Q,g,h,R,S,T,U,b,V,W,i,j int32
k= *_i32(a,uint32(l1)+56)
switch k-4{case 0:goto e
default:case 8:goto f
case 14:goto g
case 17:goto h
}
g= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(l0)+32)
R= *_i32(a,uint32(h))
*_i32(a,uint32(g)+4)=R
S= *_i32(a,uint32(h)+4)
*_i32(a,uint32(g)+16)=S
return 1
d:return j
c: *_i32(a,uint32(l0)+164)=12
W= *_i32(a,uint32(l0)+20)
i=1
*_u8(a,uint32(W)+51)=uint8(i)
j=i
goto d
b:switch b{case 0:j=1
goto d
default:goto c
case 2:goto i
}
e:T=Fn3857(m,l0,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b=T
goto b
g:Fn3865(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=Fn3864(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{goto j
}
A= *_i32(a,uint32(c)+56)
switch A-1{case 0:goto k
case 1:goto l
default:goto c
case 17:goto m
}
h:Fn3865(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn3851(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=t
goto b
f:l= *_i32(a,uint32(l1)+12)
if l!=46{e= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(l0)+32)
q= *_i32(a,uint32(f))
*_i32(a,uint32(e)+4)=q
r= *_i32(a,uint32(f)+4)
*_i32(a,uint32(e)+16)=r
return 1
}
Fn3865(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn3850(m,l0)
a=m.M
p=m.ExcPending
if p==0{b=o
goto b
}
a:return 0
j:x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+52)
z=0
*_u8(a,uint32(l0)+160)=uint8(z)
*_i32(a,uint32(l0)+164)=y
return 1
l:P=Fn3856(m,l0,c,2716)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b=P
goto b
m:Fn3865(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=Fn3864(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if d==0{goto n
}
I= *_i32(a,uint32(d)+56)
switch I-1{case 0:goto o
case 1:goto p
default:goto c
}
k:B=Fn3852(m,l0,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b=B
goto b
n:F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+52)
H=0
*_u8(a,uint32(l0)+160)=uint8(H)
*_i32(a,uint32(l0)+164)=G
return 1
p:N=Fn3855(m,l0,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=N
goto b
o:J= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(J)+4)=2717
K=Fn3854(m,l0,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b=K
goto b
i:V=0
*_u8(a,uint32(l0)+160)=uint8(V)
*_i32(a,uint32(l0)+164)=2
return 1
}
func Fn4013(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,s,l,g,b,n,o,d,e,p,h,i,q,c,j,r int32
var f int32
k= *_i32(a,uint32(l0)+40)
if k!=0{goto e
}
l= *_i32(a,uint32(l1))
g=l+1
*_i32(a,uint32(l1))=g
b=int32(*_u8(a,uint32(l)))
if uint32(b)<129{goto f
}
if uint32((b+95)&255)<=62{goto g
}
if uint32(b&255)<160{goto b
}
n=b&255
if n==252{goto b
}
if n!=224{f=2097151
goto a
}
b:if uint32(g)<uint32(l2){o=b
d=g
goto c
}
*_i32(a,uint32(l0)+40)=b
return 3145727
a:return f
c: *_i32(a,uint32(l1))=d+1
e=int32(*_u8(a,uint32(d)))
p=o&255
if uint32(p)<160{goto h
}
h=193
i: *_i32(a,uint32(l0)+28)=h
if uint32(e)<127{goto j
}
i=65
k: *_i32(a,uint32(l0)+24)=i
q=base.I32_extend8_s(e)
if-3<=q{goto l
}
m:c=e-i+(p-h)*188
*_i32(a,uint32(l0)+24)=c
if 11103<uint32(c){goto d
}
if uint32(c-8836)<=1879{goto n
}
j= *_i32(a,uint32(c<<2)+uint32(_consts[8]))
*_i32(a,uint32(l0)+24)=j
if j!=2097151{f=j
goto a
}
d:r=2097151
if q<0{f=r
goto a
}
*_i32(a,uint32(l1))=d
f=r
goto a
e: *_i32(a,uint32(l0)+40)=0
s= *_i32(a,uint32(l1))
o=k
d=s
goto c
f:return b
g:return b+65216
h:h=129
goto i
j:i=64
goto k
l:if 62<uint32((e+-64)&255){goto d
}
goto m
n:return c+48508
}
func Fn4165(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,o,p,q,d,g,r,s,t,h,u,v,w,f int32
var x,y,z,i,A,B,b,C,D,E,j,e,F int32
var G,H,c int64
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
o=int32(*_u8(a,uint32(l0)+128))
if o!=0{goto d
}
q= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=q
d= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(d))=l1
G= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(d)+8)=G
*_i32(a,uint32(d)+4)=l1
g=d
e: *_i32(a,uint32(g)+40)=4
r=int32(*_u8(a,uint32(l1)))
switch r-45{case 0:goto f
default:case 17:goto g
}
*_i32(a,uint32(l0))=3093
j=l1
h:e=j
b:F=m.G0
m.G0=F+32
return e
c:base.Wasm_trap_unreachable()
for{}
d:p= *_i32(a,uint32(l0)+32)
g=p
goto e
g: *_i32(a,uint32(l0))=3087
s= *_i32(a,uint32(l0)+44)
Fn3912(m,s,l1,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h= *_i32(a,uint32(l0)+32)
H= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(h)+16)=H
u=int32(*_u8(a,uint32(l0)+120))
if u&16==0{goto i
}
f=h
j:x=int32(*_u8(a,uint32(f)+44))
if x&1!=0{goto k
}
i=f
l:A= *_i32(a,uint32(l0)+12)
B= *_i32(a,uint32(l0)+8)
b=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+32)=b
if b==0{goto m
}
c=0
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
E= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=E
e=l1+1
goto b
f: *_i32(a,uint32(l0))=3092
e=l1+1
goto b
a:return 0
i:Fn4163(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+32)
f=w
goto j
k:Fn4164(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+32)
i=z
goto l
m:D= *_i32(a,uint32(l0)+124)
if D!=0{j=l2
goto h
}
*_i32(a,uint32(l0)+124)=1
e=l2
goto b
}
func Fn4233(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,b,l,n,o,p,q,f,r,s,t,g,u,v int32
var c,w,x,y,h,d,z int32
var e int64
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
if l1==l2{goto e
}
b=l1
f:l=int32(*_u8(a,uint32(b)))
switch l-9{case 0,1,3,4,23:goto g
default:case 25:goto h
case 30:goto i
case 53:goto j
}
*_i32(a,uint32(l0))=3163
d=b
a:z=m.G0
m.G0=z+32
return d
d:base.Wasm_trap_unreachable()
for{}
e:d=l1
goto a
k:d=l2
goto a
c:goto k
g:h=b+1
if h!=l2{b=h
goto f
}
goto c
j: *_i32(a,uint32(l0))=3087
n= *_i32(a,uint32(l0)+44)
Fn3912(m,n,b,21)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p=int32(*_u8(a,uint32(l0)+120))
if p&16==0{goto l
}
m:f= *_i32(a,uint32(l0)+32)
r=int32(*_u8(a,uint32(f)+44))
if r&1!=0{goto n
}
g=f
o:u= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
c=m.T0[v].(func(*base.Module,int32,int32,int32)int32)(m,l0,g,u)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto p
}
e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
y= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=y
d=b+1
goto a
i: *_i32(a,uint32(l0))=3162
d=b+1
goto a
h: *_i32(a,uint32(l0))=3161
d=b+1
goto a
b:return 0
l:Fn4163(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto m
n:Fn4164(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l0)+32)
g=t
goto o
p:x= *_i32(a,uint32(l0)+124)
if x!=0{goto c
}
*_i32(a,uint32(l0)+124)=1
d=l2
goto a
}
func Fn4294(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,j,k,t,u,v,l,w,x,y,z,A,B,C,D int32
var n,E,F,G,H,d,f,e,g,I,o,p,q,h,i,J int32
var K,L,N,O,r,P,c int32
var Q,R,S,T,U,V int64
s=m.G0
b=s-48
m.G0=b
j= *_i32(a,uint32(l1)+40)
switch j-1{case 0:goto e
case 1:goto f
case 2:goto c
case 3:goto g
case 4:goto h
default:}
if j!=101{goto c
}
C=int32(*_u8(a,uint32(l1)+44))
if C&1!=0{goto i
}
F=Fn4303(m,l0,l1)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
c=F
a:m.G0=b+48
return c
c:r=0
Fn4265(m,l0,l1,r)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(l0)+48)=3184
c=r
goto a
f:Q= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+40)=Q
R= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=R
S= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=S
T= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=T
U= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=U
V= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=V
d= *_i32(a,uint32(b)+16)
f= *_i32(a,uint32(b)+20)
if uint32(f)<=uint32(d){goto j
}
e=d
g=d
k:I=int32(*_u8(a,uint32(e)))
o=I-9
if 23<uint32(o){goto l
}
if int32(1)<<(uint(o)%32)&8388627==0{goto m
}
p=1
q=e+p
if q!=f{e=q
g=g+p
goto k
}
h=f
i=f
d: *_i32(a,uint32(b)+16)=i
J= *_i32(a,uint32(b))
*_i32(a,uint32(b))=J+(h-d)
*_i32(a,uint32(l0)+60)=0
K= *_i32(a,uint32(b)+16)
L= *_i32(a,uint32(b)+20)
if K!=L{goto c
}
N=Fn4303(m,l0,l1)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
c=N
goto a
e:H= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(H)+144)=3
*_i32(a,uint32(l0)+60)=0
c=1
goto a
h:Fn4265(m,l0,l1,32)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
c=1
goto a
g:k= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(k)+8)
if t!=0{goto n
}
l=0
o:w=Fn4274(m,l0,l1,l)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w!=0{goto p
}
y= *_i32(a,uint32(l0)+60)
if y==0{goto q
}
r:z= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(z)+8)=0
A= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(A)+144)=3
c=1
goto a
n:u= *_i32(a,uint32(k))
v= *_i32(a,uint32(u))
l=v
goto o
b:return 0
p:c=1
goto a
q: *_i32(a,uint32(l0)+60)=16
goto r
i:D= *_i32(a,uint32(l0)+8)
if D==0{*_i32(a,uint32(l0)+48)=3195
c=1
goto a
}
n=1
Fn4265(m,l0,l1,n)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
c=n
goto a
j:h=d
i=d
goto d
l:h=g
i=e
goto d
m:h=g
i=e
goto d
}
func Fn4437(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,B,b,n,C,e,D,E,o,p,F,f,g,G,q,H int32
var I,h,r,s,t,J,i,j,k,u,v,w,x,K,L,d int32
var l,N,O,P,Q,R,y,S,T,z int32
var U,A int64
c=0
B=m.G0
b=B-16
m.G0=b
*_i64(a,uint32(b)+8)=0
n= *_i32(a,uint32(l0)+28)
if n&-2!=2{goto g
}
e=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==6{goto h
}
o=1
p=Fn11520(m,e,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if p!=0{f=p
goto d
}
i=e
j=o
k=4
e:u=i
v=k
w=j
x=9
i:Fn11503(m,x,w,0,v,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c:m.G0=b+16
return
b:l=Fn4414(m,d,3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if l==0{goto c
}
A= *_i64(a,uint32(b)+8)
if 8<=uint64(A){goto j
}
P= *_i32(a,uint32(f)+16)
Q= *(*int32)(unsafe.Add(a,_consts[9]))
R= *(*int32)(unsafe.Add(a,_consts[10]))
y=Fn4490(m,base.I32_wrap_i64(A),f+20,P,l,l,Q,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1))=y
T= *_i32(a,uint32(y)+4)
if T&64!=0{goto k
}
z=262
l: *_i32(a,uint32(l1)+8)=z
goto c
m:L= *_i32(a,uint32(h))
d=L
goto b
g:Fn11502(m,2,3)
a=m.M
C=m.ExcPending
if C==0{u=c
v=c
w=c
x=1
goto i
}
a:return
d:g=l0- -64
G=int32(*_u8(a,uint32(l0)+72))
if G==4{goto n
}
q=2
H=Fn11526(m,g,b+8,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto f
}
i=g
j=q
k=0
goto e
h:E= *_i32(a,uint32(e))
f=E
goto d
f:if n==2{d=c
goto b
}
h=l0+80
r=int32(*_u8(a,uint32(l0)+88))
if r==6{goto m
}
if r==1{d=c
goto b
}
s=3
t=Fn11520(m,h,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if t!=0{d=t
goto b
}
i=h
j=s
k=5
goto e
n:U= *_i64(a,uint32(g))
*_i64(a,uint32(b)+8)=U
goto f
j:Fn11511(m,2,8539808,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
k:z=6
goto l
}
func Fn4511(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var e,o,d,h,f,i,a,j,p,b,k,l,n,q,g int32
e=0
o=m.G0
d=o-16
m.G0=d
*(*int32)(unsafe.Add(c,uint32(l3)))=27933704
h=1
if l0==e{g=h
goto b
}
if l1!=0{goto c
}
n=e
d:q= *(*int32)(unsafe.Add(c,uint32(l2)))
*(*int32)(unsafe.Add(c,uint32(l2)))=q|n
g=h
b:m.G0=d+16
return g
c:f=l0
i=l1
a=e
e:j=int32(*(*uint8)(unsafe.Add(c,uint32(f))))
switch j-98{case 0:goto f
case 1:goto g
case 2:goto h
default:case 5:goto i
case 7:goto j
case 8:goto k
case 10:goto l
case 11:goto m
case 12:goto n
case 14:goto o
case 16:goto p
case 17:goto q
case 19:goto r
case 22:goto s
case 24:goto t
}
*(*int32)(unsafe.Add(c,uint32(d)))=base.I32_extend8_s(j)
Fn13880(m,9030429,d)
c=m.M
p=m.ExcPending
if p!=0{goto u
}
g=0
goto b
v:n=b
goto d
a:k=1
l=i-k
if l!=0{f=f+k
i=l
a=b
goto e
}
goto v
j:b=a|1
goto a
h: *(*int32)(unsafe.Add(c,uint32(l3)))=27933860
b=a
goto a
f: *(*int32)(unsafe.Add(c,uint32(l3)))=27933820
b=a
goto a
t: *(*int32)(unsafe.Add(c,uint32(l3)))=27934060
b=a
goto a
p: *(*int32)(unsafe.Add(c,uint32(l3)))=27933704
b=a
goto a
g: *(*int32)(unsafe.Add(c,uint32(l3)))=27933900
b=a
goto a
i: *(*int32)(unsafe.Add(c,uint32(l3)))=27933940
b=a
goto a
r: *(*int32)(unsafe.Add(c,uint32(l3)))=27933980
b=a
goto a
k: *(*int32)(unsafe.Add(c,uint32(l3)))=27934020
b=a
goto a
n:b=a|32
goto a
l:b=a|16
goto a
o:b=a|12
goto a
q:b=a|8
goto a
m:b=a|4
goto a
s:b=a|2
goto a
u:return 0
}
func Fn4637(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,n,f,b,c,o,p,q,h,g,r,s,t,u,v,w int32
var k,d,e,i,l int32
j= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l1))
f=j+n
if n==0{goto c
}
if uint32(l3)<3{goto c
}
b=l2
c=j
h:o=c+1
p=int32(*_u8(a,uint32(c)))
if p!=61{goto d
}
if uint32(f)<=uint32(o){goto d
}
q=2
h=c+q
g=int32(*_u8(a,uint32(c)+1))
r= *_i32(a,uint32(g<<(uint(q)%32))+uint32(_consts[11]))
if r<0{goto e
}
if uint32(f)<=uint32(h){goto e
}
s=c+3
t=int32(*_u8(a,uint32(c)+2))
u= *_i32(a,uint32(t<<2)+uint32(_consts[11]))
if 0<=u{goto i
}
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=61
d=s
e=b+12
a:if uint32(f)<=uint32(d){i=d
l=e
goto f
}
if uint32(e)<uint32(l2+l3<<2-8){b=e
c=d
goto h
}
i=d
l=e
f: *_i32(a,uint32(l0))=i
*_i32(a,uint32(l1))=f-i
return(l-l2)>>2
c:i=j
l=l2
goto f
b:d=k
e=b+4
goto a
d: *_i32(a,uint32(b))=p
k=o
goto b
e:if g!=13{goto g
}
if uint32(f)<=uint32(h){goto g
}
v=c+3
w=int32(*_u8(a,uint32(c)+2))
if w==10{d=v
e=b
goto a
}
*_i32(a,uint32(b))=w
k=v
goto b
i: *_i32(a,uint32(b))=u|r<<4
k=s
goto b
g:if g==10{d=h
e=b
goto a
}
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=61
d=h
e=b+8
goto a
}
func Fn4694(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,u,v,w,x,y,z,o,P,Q,A,B,p,q int32
var r,C,b,s,f,g,D,R,h,i,E,F,G,H,I,J int32
var t,S,T,K,L,j,k,N,O,l,n int32
c=l1<<2
d= *_i32(a,uint32(l2)+4)
e= *_i32(a,uint32(l2))
if uint32(d-e)<uint32(c){goto d
}
p=d
q=e
e:if l1==0{l=p
n=q
goto a
}
r=l0
C=l1
b=c-4
s=p
f=q
f:g= *_i32(a,uint32(r))
if g!= -1{goto g
}
*_i32(a,uint32(l2)+4)=s
*_i32(a,uint32(l2))=f
Fn4757(m,-1,3494,l2)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
h= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(l2))
if uint32(b)<=uint32(h-i){j=h
k=i
goto c
}
E= *_i32(a,uint32(l2)+24)
F=1
G=h-E-20
H=int32(uint32(G)>>(uint(F)%32))
if uint32(b)<uint32(H){goto h
}
I=b
i:J=I+G
t=Fn11479(m,E,F,J,21)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if t==0{l=h
n=i
goto a
}
T= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
K=20
L=t+K
j=L+J
k=L+(i-T)-K
c:N=4
O=C-1
if O!=0{r=r+N
C=O
b=b-N
s=j
f=k
goto f
}
l=j
n=k
a: *_i32(a,uint32(l2)+4)=l
*_i32(a,uint32(l2))=n
return
d:u= *_i32(a,uint32(l2)+24)
v=1
w=d-u-20
x=int32(uint32(w)>>(uint(v)%32))
if uint32(c)<uint32(x){goto j
}
y=c
k:z=y+w
o=Fn11479(m,u,v,z,21)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if o==0{l=d
n=e
goto a
}
Q= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=o
A=20
B=o+A
p=B+z
q=B+(e-Q)-A
goto e
j:y=x
goto k
b:return
g:D=8
*_i32(a,uint32(f))=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(D)%32))^base.I32_rotr(g,D)
j=s
k=f+4
goto c
h:I=H
goto i
}
func Fn4937(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,f,p,q,r,c,e,s,t,u,v,w int32
var x,y,z,g,A,B,C,h,D,E,F,i,G,H,j int32
var d int64
k=m.G0
b=k-80
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b)+68)=o
*_i32(a,uint32(b)+64)=b+76
if n==8{goto c
}
f=0
d:p=Fn11539(m,l,f,9242667,b- -64)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+76)
c= *_i32(a,uint32(r))
e= *_i32(a,uint32(c-8))
if e==0{goto e
}
v= *_i32(a,uint32(e)+8)
if uint32(v)<=1{goto f
}
z= *_i32(a,uint32(e))
g= *_i32(a,uint32(z))
if g==0{goto g
}
h= *_i32(a,uint32(g))
D= *_i32(a,uint32(h)+864)
E= *_i32(a,uint32(D)+124)
d=m.T0[E].(func(*base.Module,int32)int64)(m,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if d== -1{goto h
}
if uint64(d)<=9223372036854775806{goto i
}
*_i64(a,uint32(b)+48)=d
i=Fn13852(m,0,8442292,b+48)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1))=i
H= *_i32(a,uint32(i)+4)
if H&64!=0{goto j
}
j=262
k: *_i32(a,uint32(l1)+8)=j
b:m.G0=b+80
return
c:f=l0+16
goto d
a:return
e:s= *_i32(a,uint32(c)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=t
Fn13876(m,0,9048228,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f:w= *_i32(a,uint32(c)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+16)=x
Fn13876(m,0,9022407,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
g:A= *_i32(a,uint32(c)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+32)=B
Fn13876(m,0,9022407,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
h: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))= -1
goto b
i: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
goto b
j:j=6
goto k
}
func Fn4969(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,c,b,q,r,h,s,i,t,u,v,f,g,w,x int32
var y,z,A,B,C,D,j,E,F,G,k,H,I,l,J,d int32
var e,K,n,L int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
h=0
*_i32(a,uint32(b)+60)=h
s= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b)+52)=s
*_i32(a,uint32(b)+48)=c+ -4
if r==8{goto d
}
i=h
e:t=Fn11539(m,q,i,9242667,c+-16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+60)
f= *_i32(a,uint32(v))
g= *_i32(a,uint32(f-8))
if g==0{goto f
}
z= *_i32(a,uint32(g)+8)
if uint32(z)<=1{goto g
}
D= *_i32(a,uint32(g))
j= *_i32(a,uint32(D))
if j==0{goto h
}
k= *_i32(a,uint32(j))
H= *_i32(a,uint32(k)+864)
I= *_i32(a,uint32(H)+92)
l=m.T0[I].(func(*base.Module,int32)int32)(m,k)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=Fn37997(m,l)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
n=e+20
if d!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
L=0
*_u8(a,uint32(d+n))=uint8(L)
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:i=l0+16
goto e
a:return
f:w= *_i32(a,uint32(f)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b))=x
Fn13876(m,0,9048228,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
g:A= *_i32(a,uint32(f)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+16)=B
Fn13876(m,0,9022407,c+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
h:E= *_i32(a,uint32(f)+16)
F= *_i32(a,uint32(E)+4)
*_i32(a,uint32(b)+32)=F
Fn13876(m,0,9022407,c+-32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:base.MemoryCopy(m,n,l,d)
goto j
}
func Fn5009(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,c,b,p,q,r,h,s,t,u,d,e,v,w,x int32
var y,z,A,B,i,C,D,E,F,f,G,H,j,I,J,k int32
var K,L,g,N,O,l,P int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b)+52)=r
*_i32(a,uint32(b)+48)=c+ -4
if q==8{goto d
}
h=0
e:s=Fn11539(m,p,h,9242667,c+-16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(u))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
y= *_i32(a,uint32(e)+8)
if uint32(y)<=1{goto g
}
i= *_i32(a,uint32(e))
C= *_i32(a,uint32(i))
if C==0{goto h
}
f=Fn11470(m,1,8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(i))
j= *_i32(a,uint32(H))
I= *_i32(a,uint32(j)+864)
J= *_i32(a,uint32(I)+40)
k=m.T0[J].(func(*base.Module,int32)int32)(m,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(f))=k
if k==0{goto i
}
g=Fn11470(m,1,12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(g))=f
*_i32(a,uint32(g)+8)=1
O= *(*int32)(unsafe.Add(a,_consts[13]))
l=Fn5112(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=l
*_i32(a,uint32(l-8))=g
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:h=l0+16
goto e
a:return
f:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9048228,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:z= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+16)=A
Fn13876(m,0,9022407,c+-48)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h:D= *_i32(a,uint32(d)+16)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(b)+32)=E
Fn13876(m,0,9022407,c+-32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
i:Fn11415(m,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5012(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,b,q,r,s,f,t,u,v,d,e,w,x,y int32
var z,A,B,C,c,g,D,E,F,G,h,H,I,J,K,L int32
var i,N,O,P,Q,j,R,S,T,U,k,V,W,X,Y,l int32
var Z,aa,ab,ac,ad int32
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
b=p-48
m.G0=b
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(b)+36)=s
*_i32(a,uint32(b)+32)=b+44
if r==8{goto f
}
f=0
g:t=Fn11539(m,q,f,9242667,b+32)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+44)
d= *_i32(a,uint32(v))
e= *_i32(a,uint32(d-8))
if e==0{goto h
}
z= *_i32(a,uint32(e)+8)
if uint32(z)<=1{goto i
}
c= *_i32(a,uint32(e))
g= *_i32(a,uint32(c))
D= *_i32(a,uint32(g)+4)
E= *_i32(a,uint32(D)+100)
F=m.T0[E].(func(*base.Module,int32)int32)(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto c
}
h= *_i32(a,uint32(c))
H= *_i32(a,uint32(h)+4)
I= *_i32(a,uint32(H)+16)
J=m.T0[I].(func(*base.Module,int32)int32)(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto c
}
L=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
if L&1==0{goto d
}
i= *_i32(a,uint32(c))
N= *_i32(a,uint32(i)+4)
O= *_i32(a,uint32(N)+108)
P=m.T0[O].(func(*base.Module,int32)int32)(m,i)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto d
}
j= *_i32(a,uint32(c))
R= *_i32(a,uint32(j)+4)
S= *_i32(a,uint32(R)+116)
T=m.T0[S].(func(*base.Module,int32)int32)(m,j)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
k= *_i32(a,uint32(c))
V= *_i32(a,uint32(k)+4)
W= *_i32(a,uint32(V)+108)
X=m.T0[W].(func(*base.Module,int32)int32)(m,k)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
l= *_i32(a,uint32(c))
Z= *_i32(a,uint32(l)+4)
aa= *_i32(a,uint32(Z)+112)
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,l)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn5089(m,T,X,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
e:base.Wasm_trap_unreachable()
for{}
f:f=l0+16
goto g
a:return
h:w= *_i32(a,uint32(d)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b))=x
Fn13876(m,0,9048228,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
i:A= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+16)=B
Fn13876(m,0,9022407,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
c: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn5048(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,c,b,p,q,r,h,s,t,u,d,f,v,w,x int32
var y,z,A,B,i,j,C,D,E,k,F,G,H,I,J,K int32
var g,L,e,N,O,l,P int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
c=m.G0
b=c+ -64
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b)+52)=r
*_i32(a,uint32(b)+48)=c+ -4
if q==8{goto e
}
h=0
f:s=Fn11539(m,p,h,9242667,c+-16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(u))
f= *_i32(a,uint32(d-8))
if f==0{goto g
}
y= *_i32(a,uint32(f)+8)
if uint32(y)<=1{goto h
}
i= *_i32(a,uint32(f))
j= *_i32(a,uint32(i))
if j==0{goto i
}
k= *_i32(a,uint32(j))
F= *_i32(a,uint32(k)+864)
G= *_i32(a,uint32(F)+128)
H=m.T0[G].(func(*base.Module,int32)int32)(m,k)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto j
}
c: *_i32(a,uint32(l1)+8)=2
b:m.G0=b- -64
return
d:base.Wasm_trap_unreachable()
for{}
e:h=l0+16
goto f
a:return
g:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9048228,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:z= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+16)=A
Fn13876(m,0,9022407,c+-48)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
i:C= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b)+32)=D
Fn13876(m,0,9022407,c+-32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
k:e=Fn11470(m,1,12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(e)+8)=2
*_i32(a,uint32(e))=g
*_i32(a,uint32(e)+4)=g
O= *(*int32)(unsafe.Add(a,_consts[15]))
l=Fn5112(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=l
*_i32(a,uint32(l-8))=e
goto b
j:J= *_i32(a,uint32(i))
K= *_i32(a,uint32(J))
g=Fn5098(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if g!=0{goto k
}
goto c
goto c
}
func Fn5192(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,t,u,j,k,d,l,n,g,v,o,e,w,c,x,p int32
var y,z,h,f,A,i,q,B,r,b,C,D,E,F,G,H int32
var I int32
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
m.G0=u-32
j= *_i32(a,uint32(l0)+4)
if j&4194304!=0{goto e
}
if j&16777216==0{goto b
}
e= *_i32(a,uint32(l0))
if e==0{goto f
}
if e&1!=0{goto g
}
i=l2+e
q= *_i32(a,uint32(i)+4)
B=int32(*_u8(a,uint32(l1)+296))
if B!=0{goto h
}
r=q|320
i: *_i32(a,uint32(i)+4)=r& -33
b=i
c: *_i32(a,uint32(l0))=b
C=int32(*_u8(a,uint32(l1)+296))
if C==0{goto j
}
Fn13886(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:I=m.G0
m.G0=I+32
return
d:base.Wasm_trap_unreachable()
for{}
k:Fn5231(m,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[16]))
Fn14365(m,G,-1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:k= *_i32(a,uint32(l0))
if k!=0{goto l
}
d=0
m: *_i32(a,uint32(l0))=d
l= *_i32(a,uint32(d))
if l==0{goto b
}
n=d+4
g=n
n:Fn5192(m,g,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
o=g+8
if uint32(o)<uint32(n+l<<3){g=o
goto n
}
goto b
l:d=l2+k
goto m
a:return
f:b=0
goto c
g:w= *(*int32)(unsafe.Add(a,_consts[17]))
c=w+e&-2
x=int32(*_u8(a,uint32(l1)+296))
if x!=0{goto o
}
p=Fn5233(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if p!=c{b=p
goto c
}
z= *_i32(a,uint32(c)+16)
h=z+21
f=Fn5217(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if f==0{goto k
}
if h!=0{goto p
}
q: *_i64(a,uint32(f))=2018634629121
b=f
goto c
o:b=c
goto c
p:base.MemoryCopy(m,f,c,h)
goto q
h:r=q&-321|64
goto i
j:Fn5205(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
goto b
}
func Fn5243(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,ab,j,ac,w,ad,x,g,k,y,ae,af,z,ag,ah,A int32
var l,B,C,ai,aj,ak,D,al,am,an,n,E,ao,o,F,G int32
var H,ap,I,J,aq,p,ar,as,at,d,au,K,L,N,c,av int32
var e,aw,O,q,ax,h,ay,P,Q,r,b,s,R,az,aA,aB int32
var aC,S,aD,T,t,U,aE,f,V,i,aF,aG,aH,aI int32
var W,aJ,X,aK,Y,aL,aM,aN,aO,aP,Z,aQ,aa,aR,u,aS int64
var aT,aU int64
var aV,aW float64
v=0
ab=m.G0
j=ab-16
m.G0=j
ac= *(*int32)(unsafe.Add(a,_consts[18]))
w=ac+48
W= *_i64(a,uint32(l0)+8)
if W==0{goto k
}
X=W
l:ad= *_i32(a,uint32(w))
aK= *(*int64)(unsafe.Add(a,_consts[19]))
Y=aK^X
aL=int64(*_u32(a,uint32(w)+12))
aM=base.I64_rem_u_s(Y,aL)
x= *_i32(a,uint32(ad+base.I32_wrap_i64(aM)<<2))
if x==0{l=v
goto d
}
g=x
m:aN= *_i64(a,uint32(g))
if aN!=Y{goto e
}
k= *_i32(a,uint32(g)+8)
if l0!=k{goto n
}
o:z= *_i32(a,uint32(g)+16)
ag=int32(*_u8(a,uint32(g)+20))
if ag!=1{l=z
goto d
}
ah= *_i32(a,uint32(z)+16)
B=ah
p:if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[18]))
ai= *_i32(a,uint32(C)+56)
aj= *_i32(a,uint32(C)+60)
if ai==aj{goto q
}
n= *(*int32)(unsafe.Add(a,_consts[20]))
if n==0{goto f
}
E= *_i32(a,uint32(n)+4)
if E<=0{goto f
}
ao= *_i32(a,uint32(n))
o=ao
F=E
r:G= *_i32(a,uint32(o))
H= *_i32(a,uint32(G)+12)
if uint32(l0)<uint32(H){goto i
}
ap= *_i32(a,uint32(G)+4)
if uint32(H+ap)<=uint32(l0){goto i
}
J=1
s:if J!=0{goto t
}
aq= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aq+1
p=Fn5233(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if l0==p{goto u
}
if p==0{goto j
}
c=p
g:av= *(*int32)(unsafe.Add(a,_consts[18]))
e=av+48
aw=int32(*_u8(a,uint32(l1)+20))
if aw!=1{h=l1
goto v
}
O=l1
w:q= *_i32(a,uint32(O)+16)
ax=int32(*_u8(a,uint32(q)+20))
if ax!=0{O=q
goto w
}
h=q
v:Z= *_i64(a,uint32(c)+8)
if Z==0{goto x
}
aa=Z
y:ay= *_i32(a,uint32(e))
aR= *(*int64)(unsafe.Add(a,_consts[19]))
u=aR^aa
P= *_i32(a,uint32(e)+12)
aS=base.I64_rem_u_s(u,base.I64_extend_i32_u(P))
Q=ay+base.I32_wrap_i64(aS)<<2
r= *_i32(a,uint32(Q))
if r!=0{goto z
}
A:t= *_i32(a,uint32(e)+8)
if P!=t{goto B
}
V=0
C:i=V
c:if i==0{goto a
}
*_i32(a,uint32(j))=c+20
Fn5134(m,3,9563881,j)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
a:m.G0=j+16
return
k:aJ=Fn13772(m,l0)
a=m.M
X=aJ
goto l
d:B=l
goto p
D:l=v
goto d
e:A= *_i32(a,uint32(g)+12)
if A!=0{g=A
goto m
}
goto D
n:y= *_i32(a,uint32(k)+16)
ae= *_i32(a,uint32(l0)+16)
if y!=ae{goto e
}
af=Fn37983(m,k+20,l0+20,y)
a=m.M
if af!=0{goto e
}
goto o
q:Fn5134(m,4,9601286,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
D= *(*int32)(unsafe.Add(a,_consts[20]))
al=1
*_u8(a,uint32(D)+16)=uint8(al)
aV= *(*float64)(unsafe.Add(a,_consts[21]))
am= *_i32(a,uint32(D)+12)
aO= *(*int64)(unsafe.Add(a,_consts[22]))
if base.F64_le(aV,base.F64_div(base.F64_convert_i32_u(am),base.F64_convert_i64_s(aO)))==0{goto a
}
Fn5232(m,1)
a=m.M
an=m.ExcPending
if an==0{goto a
}
b:return
j:aW= *(*float64)(unsafe.Add(a,_consts[21]))
aG= *(*int32)(unsafe.Add(a,_consts[20]))
aH= *_i32(a,uint32(aG)+12)
aU= *(*int64)(unsafe.Add(a,_consts[22]))
if base.F64_le(aW,base.F64_div(base.F64_convert_i32_u(aH),base.F64_convert_i64_s(aU)))==0{goto a
}
Fn5232(m,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
goto a
f:J=0
goto s
i:I=F-1
if I!=0{o=o+4
F=I
goto r
}
goto f
t:c=l0
goto g
u:as= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=as-1
at= *_i32(a,uint32(l0)+16)
d=Fn5217(m,(at+28)&-8)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if d==0{goto j
}
*_i64(a,uint32(d))=369367187458
aP= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(d)+8)=aP
K= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d)+16)=K
L=K+1
if L==0{c=d
goto g
}
N=20
base.MemoryCopy(m,d+N,l0+N,L)
c=d
goto g
x:aQ=Fn13772(m,c)
a=m.M
aa=aQ
goto y
z:b=r
E:aT= *_i64(a,uint32(b))
if aT!=u{goto h
}
s= *_i32(a,uint32(b)+8)
if c!=s{goto F
}
G:aB=int32(*_u8(a,uint32(b)+20))
if aB==1{goto H
}
if h!=0{goto I
}
*_i32(a,uint32(b)+16)=l1
i=b
goto c
h:T= *_i32(a,uint32(b)+12)
if T!=0{b=T
goto E
}
goto A
F:R= *_i32(a,uint32(s)+16)
az= *_i32(a,uint32(c)+16)
if R!=az{goto h
}
aA=Fn37983(m,s+20,c+20,R)
a=m.M
if aA!=0{goto h
}
goto G
H:if h==0{aC= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aC)+16)=l1
i=b
goto c
}
*_i32(a,uint32(b)+16)=h
i=b
goto c
I:S=1
*_u8(a,uint32(b)+20)=uint8(S)
*_i32(a,uint32(b)+16)=h
aD= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=aD-S
i=b
goto c
B:U=1
*_i32(a,uint32(e)+8)=t+U
aE= *_i32(a,uint32(e)+4)
f=aE+t*24
*_i32(a,uint32(f)+12)=r
*_u8(a,uint32(f)+20)=uint8(U)
*_i32(a,uint32(f)+16)=h
*_i32(a,uint32(f)+8)=c
*_i64(a,uint32(f))=u
*_i32(a,uint32(Q))=f
V=f
goto C
}
func Fn5277(m*base.Module,l0 int32)int32{a:=m.M
var v,R,c,w,S,T,j,k,U,l,V,W,x,y,z,A int32
var h,B,X,Y,Z,aa,ab,C,D,b,ac,i,E,ad,ae,n int32
var F,af,o,p,G,ag,ah,e,ai,f,aj,H,I,q,d,r int32
var J,ak,al,am,an,K,s,ao,g,ap,aq,L,t,ar,as,at int32
var N,au,O,av int32
var P,aw,Q,ax,u,ay,az int64
_=W
v=0
R=m.G0
c=R-32
m.G0=c
w= *(*int32)(unsafe.Add(a,_consts[18]))
S= *_i32(a,uint32(w)+56)
T= *_i32(a,uint32(w)+60)
if S!=T{goto f
}
N=0
Fn5136(m,N,9465820,N)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:O=0
Fn5136(m,O,9465959,O)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:j= *(*int32)(unsafe.Add(a,_consts[23]))
k=Fn5201(m,l0,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
l=Fn5217(m,k)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[17]))=l
if l==0{goto g
}
if k!=0{goto h
}
i:W=27990280
x= *(*int32)(unsafe.Add(a,_consts[23]))
*(*int32)(unsafe.Add(a,_consts[23]))=j
if j!=x{goto j
}
k:b=Fn5216(m,l0,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
i= *_i32(a,uint32(b))
if i==0{n=v
goto c
}
E=i+20
ad=Fn38006(m,E,8683154)
a=m.M
if ad==0{n=v
goto c
}
ae=Fn38006(m,E,9439340)
a=m.M
n=base.B2i32(ae==0)
c: *_u8(a,uint32(b)+297)=uint8(n)
F= *_i32(a,uint32(b)+316)
af= *_i32(a,uint32(b)+320)
o=F+af
p= *(*int32)(unsafe.Add(a,_consts[17]))
if o!=p{goto l
}
e=i
m:ai= *(*int32)(unsafe.Add(a,_consts[18]))
f=ai+48
P= *_i64(a,uint32(e)+8)
if P==0{goto n
}
Q=P
o:aj= *_i32(a,uint32(f))
ax= *(*int64)(unsafe.Add(a,_consts[19]))
u=ax^Q
H= *_i32(a,uint32(f)+12)
ay=base.I64_rem_u_s(u,base.I64_extend_i32_u(H))
I=aj+base.I32_wrap_i64(ay)<<2
q= *_i32(a,uint32(I))
if q!=0{goto p
}
q:s= *_i32(a,uint32(f)+8)
if H!=s{goto r
}
L=0
s:t=L
d:if t!=0{goto t
}
e:at= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+344)=(at+7)& -8
m.G0=c+32
return b
a:return 0
h:base.MemoryFill(m,l,int32(0),k)
goto i
j:y=5
z=x<<(uint(y)%32)
A= *(*int32)(unsafe.Add(a,_consts[24]))
h=z+A-24
B=j<<(uint(y)%32)-z
u:X=int32(*_u8(a,uint32(h)))
if X!=0{goto v
}
w:C=32
D=B+C
if D!=0{h=h-C
B=D
goto u
}
goto k
v:Y= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=Y-1
Z= *(*int32)(unsafe.Add(a,_consts[26]))
aa= *_i32(a,uint32(h+8))
ab= *_i32(a,uint32(h+4))
*_i32(a,uint32(A+(Z|aa)<<2))=ab
goto w
l: *_i32(a,uint32(c)+20)=F
*_i32(a,uint32(c)+16)=i+20
*_i32(a,uint32(c)+24)=o
*_i32(a,uint32(c)+28)=p
if uint32(o)<uint32(p){goto x
}
G=2
y:Fn5134(m,G,9723131,c+16)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b))
e=ah
goto m
x:G=1
goto y
n:aw=Fn13772(m,e)
a=m.M
Q=aw
goto o
p:d=q
z:az= *_i64(a,uint32(d))
if az!=u{goto b
}
r= *_i32(a,uint32(d)+8)
if e!=r{goto A
}
B:am=int32(*_u8(a,uint32(d)+20))
if am==1{goto C
}
*_i32(a,uint32(d)+16)=b
t=d
goto d
b:K= *_i32(a,uint32(d)+12)
if K!=0{d=K
goto z
}
goto q
A:J= *_i32(a,uint32(r)+16)
ak= *_i32(a,uint32(e)+16)
if J!=ak{goto b
}
al=Fn37983(m,r+20,e+20,J)
a=m.M
if al!=0{goto b
}
goto B
C:an= *_i32(a,uint32(d)+16)
*_i32(a,uint32(an)+16)=b
t=d
goto d
r: *_i32(a,uint32(f)+8)=s+1
ao= *_i32(a,uint32(f)+4)
g=ao+s*24
ap= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=ap+1
aq=0
*_i32(a,uint32(g)+12)=q
*_u8(a,uint32(g)+20)=uint8(aq)
*_i32(a,uint32(g)+16)=b
*_i32(a,uint32(g)+8)=e
*_i64(a,uint32(g))=u
*_i32(a,uint32(I))=g
L=g
goto s
t:ar= *_i32(a,uint32(b))
*_i32(a,uint32(c))=ar+20
Fn5134(m,3,9564007,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto e
goto e
}
func Fn5465(m*base.Module,l0 int32)int32{a:=m.M
var q,r,s,b,t,c,u,v,i,w,e,j,x,f,y,k int32
var z,l,A,B,n,C,D,E,g,F,G,H,h,I,J,K int32
var L,o,N,O,P,Q,R,S,T,U,V,W,X,p,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,d,ai int32
_,_=G,K
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
b= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(b))
c= *_i32(a,uint32(b)+4)
if c!=0{goto e
}
f:h= *_i32(a,uint32(b)+28)
if h!=0{goto g
}
X= *_i32(a,uint32(t))
p= *_i32(a,uint32(X))
Y= *_i32(a,uint32(p)+864)
Z= *_i32(a,uint32(Y)+32)
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,p)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto h
}
ag=Fn5459(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d=ag
b:ai=m.G0
m.G0=ai+32
return d
d:base.Wasm_trap_unreachable()
for{}
e:u= *_i32(a,uint32(b)+40)
if u!=0{goto i
}
g=c
j:F= *_i32(a,uint32(g)+108)
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,g,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto f
i:v= *_i32(a,uint32(c)+60)
i=m.T0[v].(func(*base.Module,int32)int32)(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if i!=0{goto k
}
l:C= *_i32(a,uint32(b)+40)
Fn11415(m,C)
a=m.M
D=m.ExcPending
if D==0{*_i32(a,uint32(b)+40)=0
E= *_i32(a,uint32(b)+4)
g=E
goto j
}
a:return 0
k:e=0
j=i
m:x= *_i32(a,uint32(b)+40)
f=x+e
y=int32(*_u8(a,uint32(f+9)))
if y==0{goto c
}
k= *_i32(a,uint32(f))
z= *_i32(a,uint32(k))
l=z-1
*_i32(a,uint32(k))=l
if l!=0{goto c
}
A= *_i32(a,uint32(f))
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:n=j-1
if n!=0{e=e+16
j=n
goto m
}
goto l
g:I= *_i32(a,uint32(h)+4)
J= *_i32(a,uint32(I)+32)
K=m.T0[J].(func(*base.Module,int32)int32)(m,h)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
o= *_i32(a,uint32(b)+28)
N= *_i32(a,uint32(o)+4)
O= *_i32(a,uint32(N)+28)
P=m.T0[O].(func(*base.Module,int32)int32)(m,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto n
}
V=Fn5458(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=V
goto b
n:R= *_i32(a,uint32(l0)+64)
Fn5440(m,R,l0,9121488,348)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=int32(*_u8(a,uint32(b)+44))
U=T|2
*_u8(a,uint32(b)+44)=uint8(U)
d=0
goto b
h:ac= *_i32(a,uint32(l0)+64)
Fn5440(m,ac,l0,9121488,355)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*_u8(a,uint32(b)+44))
af=ae|2
*_u8(a,uint32(b)+44)=uint8(af)
d=0
goto b
}
func Fn5478(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,f,q,g,h,c,r,s,t,u,v int32
var w,x,i,d,y,j,z,A,B,C,D,E,F,e,G,H int32
var I int32
k=m.G0
b=k-48
m.G0=b
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+36
*_i32(a,uint32(b)+16)=b+44
n=Fn11538(m,l,8635180,b+16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
p= *_i32(a,uint32(b)+44)
f=Fn37980(m,p,b+40,10)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f!=0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[3]))
if base.B2i32(g!=68)&base.B2i32(g!=28)!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
a:return
c:h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-8))
r= *_i32(a,uint32(c)+60)
if r==0{goto f
}
v=int32(*(*uint16)(unsafe.Add(a,_consts[27])))
*_u16(a,uint32(c)+36)=uint16(v)
w= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(c)+32)=w
x= *_i32(a,uint32(c)+88)
if x!=0{goto g
}
h:C= *_i32(a,uint32(c)+4)
D= *_i32(a,uint32(C))
E=Fn36695(m,D,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==1{goto i
}
e=0
Fn5482(m,c,e,7,e,e,9124182,1240)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn37990(m,c+32,9432357)
a=m.M
if H!=0{goto j
}
d: *_i32(a,uint32(l1)+8)=2
goto b
f:s= *_i32(a,uint32(h)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=t+20
Fn13876(m,0,9022203,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:i=0
*_i32(a,uint32(c)+88)=i
d= *_i32(a,uint32(c)+92)
y= *_i32(a,uint32(d))
j=y-1
*_i32(a,uint32(d))=j
if j==i{goto k
}
A= *_i32(a,uint32(d)+4)
if A&-1008!=0{goto e
}
Fn13207(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e: *_i32(a,uint32(c)+92)=0
goto h
k:Fn13596(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto e
i: *_i32(a,uint32(l1)+8)=3
goto b
j:Fn5343(m,c,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto d
goto d
}
func Fn5528(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var c,f,d,l int64
var b,g,h,n,o,i,p,q,j,r,s,e,k,t,u int32
c=l1
b= *_i32(a,uint32(l0)+4)
switch l2{case 0:j= *_i32(a,uint32(b)+8)
if uint64(base.I64_extend_i32_u(j))<uint64(c){*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=j
return-1
}
*_i64(a,uint32(l3))=c
*_u32(a,uint32(b)+4)=uint32(c)
r=int32(*_u16(a,uint32(l0)+80))
s=r&65527
*_u16(a,uint32(l0)+80)=uint16(s)
return 0
case 1:g= *_i32(a,uint32(b)+4)
f=base.I64_extend_i32_u(g)
if c<0{if uint64(f)<uint64(0-c){*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=0
return-1
}
h=g+base.I32_wrap_i64(c)
*_i32(a,uint32(b)+4)=h
*_i64(a,uint32(l3))=base.I64_extend_i32_u(h)
n=int32(*_u16(a,uint32(l0)+80))
o=n&65527
*_u16(a,uint32(l0)+80)=uint16(o)
return 0
}
d=c+f
i= *_i32(a,uint32(b)+8)
if uint64(base.I64_extend_i32_u(i))<uint64(d){*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=i
return-1
}
*_i64(a,uint32(l3))=d
*_u32(a,uint32(b)+4)=uint32(d)
p=int32(*_u16(a,uint32(l0)+80))
q=p&65527
*_u16(a,uint32(l0)+80)=uint16(q)
return 0
case 2:e= *_i32(a,uint32(b)+8)
if 0<c{*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=e
return-1
}
if uint64(base.I64_extend_i32_u(e))<uint64(0-c){*_i64(a,uint32(l3))= -1
*_i32(a,uint32(b)+4)=0
return-1
}
k=e+base.I32_wrap_i64(c)
*_i32(a,uint32(b)+4)=k
*_i64(a,uint32(l3))=base.I64_extend_i32_u(k)
t=int32(*_u16(a,uint32(l0)+80))
u=t&65527
*_u16(a,uint32(l0)+80)=uint16(u)
return 0
default:l=int64(*_u32(a,uint32(b)+4))
*_i64(a,uint32(l3))=l
return-1
}
}
func Fn5621(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,c,n,A,d,B,e,b,C,D,f,E,o,F,i,j int32
var p,q,r,g,s,h,t,G,k,H,l,I,J,K,u,L int32
var N,O,P,Q,v,w,R,S,T,U,V int32
var x,W,y int64
z=m.G0
c=z-16
m.G0=c
*_i64(a,uint32(c)+8)=1
n= *_i32(a,uint32(l0)+28)
if uint32(n-3)<=4294967293{goto g
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[29]))
C=int32(*_u8(a,uint32(l0)+56))
if C==8{goto h
}
k=b
i:if k!=0{goto j
}
Fn11503(m,9,1,0,18,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=c+16
return
g:Fn11502(m,1,2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
B=m.ExcPending
if B==0{goto b
}
a:return
e:Q= *_i32(a,uint32(e))
v= *_i32(a,uint32(Q-12))
if v==0{goto k
}
S=Fn13254(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=S
U= *_i32(a,uint32(c)+8)
Fn5622(m,v,l1,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
f:if y&3!=0{goto e
}
Fn11511(m,2,9272937,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
l:W= *_i64(a,uint32(c)+8)
y=W
goto f
j:N= *_i32(a,uint32(k)+4)
Fn11503(m,3,1,N+20,0,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
c:if n==1{goto e
}
l=l0- -64
I=int32(*_u8(a,uint32(l0)+72))
if I==4{goto m
}
J=Fn11526(m,l,c+8,2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto l
}
u=0
Fn11503(m,9,2,u,u,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
h:if b==0{goto c
}
D= *_i32(a,uint32(e))
f= *_i32(a,uint32(D)+16)
if f==b{goto c
}
E=int32(*_u8(a,uint32(b)+16))
if E&1!=0{goto n
}
r=f
o:g= *_i32(a,uint32(r)+8)
s=base.B2i32(g==b)
if g==b{h=s
goto d
}
if g!=0{r=g
goto o
}
h=s
d:t=h
p:if t!=0{goto c
}
G= *(*int32)(unsafe.Add(a,_consts[29]))
k=G
goto i
n:o= *_i32(a,uint32(f)+312)
if o==0{goto q
}
F= *_i32(a,uint32(f)+328)
i=F
j=o-1
r:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{h=q
goto d
}
if j!=0{i=i+4
j=j-1
goto r
}
h=q
goto d
q:t=0
goto p
m:x= *_i64(a,uint32(l))
*_i64(a,uint32(c)+8)=x
y=x
goto f
k:w=0
Fn13876(m,w,9048848,w)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
goto b
}
func Fn5640(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,F,o,G,d,H,e,c,I,j,f,J,p,K,k int32
var l,q,r,s,g,t,h,u,L,i,v,w,x,N,y,O int32
var P,n,Q,R,S,z,T,A,U,V,W,X,Y,Z,B,aa int32
var C int32
var D int64
_=V
E=m.G0
b=E-8208
m.G0=b
F= *_i32(a,uint32(l0)+28)
if F!=1{goto f
}
e=l0+48
c= *(*int32)(unsafe.Add(a,_consts[30]))
I=int32(*_u8(a,uint32(l0)+56))
if I==8{goto g
}
n=c
h:if n==0{goto i
}
R= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,R+20,0,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:m.G0=b+8208
return
f:o=1
Fn11502(m,o,o)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
H=m.ExcPending
if H==0{goto b
}
a:return
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=D
goto b
j:A=0
k:U= *_i32(a,uint32(b)+uint32(_consts[31]))
V=Fn10962(m,b,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+uint32(_consts[31]))
Y= *_i32(a,uint32(v))
Z= *_i32(a,uint32(x))
B=Fn36690(m,Y,Z,b,8192)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[31]))=B
C=A+X
if 0<B{A=C
goto k
}
D=base.I64_extend_i32_s(C)
goto d
l:z=0
Fn13876(m,z,9048890,z)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
g:j= *_i32(a,uint32(e))
if c==0{i=j
goto e
}
f= *_i32(a,uint32(j)+16)
if f==c{i=j
goto e
}
J=int32(*_u8(a,uint32(c)+16))
if J&1!=0{goto m
}
s=f
n:g= *_i32(a,uint32(s)+8)
t=base.B2i32(g==c)
if g==c{h=t
goto c
}
if g!=0{s=g
goto n
}
h=t
c:u=h
o:if u==0{goto p
}
L= *_i32(a,uint32(e))
i=L
e:v=i-8
w= *_i32(a,uint32(v))
if w==0{goto l
}
x=i-4
N= *_i32(a,uint32(x))
y=Fn36690(m,w,N,b,8192)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[31]))=y
if 0<y{goto j
}
D=0
goto d
p:P= *(*int32)(unsafe.Add(a,_consts[30]))
n=P
goto h
m:p= *_i32(a,uint32(f)+312)
if p==0{goto q
}
K= *_i32(a,uint32(f)+328)
k=K
l=p-1
r:q= *_i32(a,uint32(k))
r=base.B2i32(q==c)
if q==c{h=r
goto c
}
if l!=0{k=k+4
l=l-1
goto r
}
h=r
goto c
q:u=0
goto o
i:Fn11503(m,9,1,0,18,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
goto b
}
func Fn5700(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,p,G,c,H,d,b,I,J,e,K,q,L,h,i,r int32
var s,t,f,u,g,v,N,j,O,P,Q,k,R,w,x,S int32
var T,l,y,z,U,A,V,W,X,B,C,D,Y,n,Z,aa int32
var E,ab,ac,ad,o,ae int32
_=ac
F= *_i32(a,uint32(l0)+28)
if F!=2{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[32]))
I=int32(*_u8(a,uint32(l0)+56))
if I==8{goto e
}
j=b
f:if j==0{goto g
}
P= *_i32(a,uint32(j)+4)
Fn11503(m,3,1,P+20,0,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
d:p=2
Fn11502(m,p,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
H=m.ExcPending
if H==0{return
}
a:return
b:k=l0- -64
R=int32(*_u8(a,uint32(l0)+72))
if R!=6{goto h
}
T= *_i32(a,uint32(k))
l=T
i:y= *_i32(a,uint32(l)+16)
z=l+20
U=Fn37997(m,z)
a=m.M
if y==U{goto j
}
A=2
k:Fn11503(m,9,A,0,16,k)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return
e:if b==0{goto b
}
J= *_i32(a,uint32(d))
e= *_i32(a,uint32(J)+16)
if e==b{goto b
}
K=int32(*_u8(a,uint32(b)+16))
if K&1!=0{goto l
}
t=e
m:f= *_i32(a,uint32(t)+8)
u=base.B2i32(f==b)
if f==b{g=u
goto c
}
if f!=0{t=f
goto m
}
g=u
c:v=g
n:if v!=0{goto b
}
N= *(*int32)(unsafe.Add(a,_consts[32]))
j=N
goto f
l:q= *_i32(a,uint32(e)+312)
if q==0{goto o
}
L= *_i32(a,uint32(e)+328)
h=L
i=q-1
p:r= *_i32(a,uint32(h))
s=base.B2i32(r==b)
if r==b{g=s
goto c
}
if i!=0{h=h+4
i=i-1
goto p
}
g=s
goto c
o:v=0
goto n
g:Fn11503(m,9,1,0,18,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
j:if y==0{goto q
}
X= *_i32(a,uint32(d))
B=X-16
C= *_i32(a,uint32(B))
if C==0{goto r
}
n=Fn36656(m,C,z)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if n==0{goto s
}
aa= *_i32(a,uint32(n)+28)
E=aa
t:if E!=1{goto u
}
ab= *(*int32)(unsafe.Add(a,_consts[29]))
ac=Fn11547(m,l1,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
o= *_i32(a,uint32(l1))
*_i32(a,uint32(o-8))=0
*_i32(a,uint32(o-12))=n
ae= *_i32(a,uint32(B))
*_i32(a,uint32(o-16))=ae
return
h:w=2
x=Fn11520(m,k,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if x!=0{l=x
goto i
}
A=w
goto k
q:Fn11516(m,2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return
r:D=0
Fn13876(m,D,9048978,D)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
s:E=7
goto t
u: *_i32(a,uint32(l1)+8)=2
return
}
func Fn5790(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,b,U,V,W,x,X,Y,e,k,Z,aa,ab,ac,ad,ae int32
var af,ag,y,c,l,ah,z,n,A,f,g,B,ai,aj,C,o int32
var D,p,h,E,F,ak,al,am,an,ao,ap,aq,ar,as,at,G int32
var d,q,au,H,r,I,i,j,J,av,aw,K,s,L,t,u int32
var N,ax,O,P,ay,az,aA,aB,Q,aC,aD,aE,aF,aG int32
var R,aH,aI,v,aJ,S,aK,aL,w,aM int64
_,_,_,_,_,_,_=aa,af,ar,aA,aD,aH,aK
T=m.G0
b=T-48
m.G0=b
U= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+40
V=Fn11538(m,U,9240643,b+32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V== -1{goto b
}
x= *_i32(a,uint32(l0)+16)
X= *_i32(a,uint32(x)+20)
Y= *_i32(a,uint32(X))
e=x-Y
k= *_i32(a,uint32(e))
if k==0{goto j
}
ac=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if ac!=1{goto e
}
ad=int32(*_u8(a,uint32(k)+268))
if ad&128!=0{goto e
}
ae= *(*int32)(unsafe.Add(a,_consts[34]))
af=Fn11991(m,ae,0,8407218,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:m.G0=b+48
return
a:return
j:Z= *(*int32)(unsafe.Add(a,_consts[34]))
aa=Fn11991(m,Z,0,8520894,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
e:y=k+40
c= *_i32(a,uint32(b)+40)
R= *_i64(a,uint32(c)+8)
if R==0{goto k
}
v=R
l:l= *_i32(a,uint32(y)+16)
ah= *_i32(a,uint32(y)+12)
z= *_i32(a,uint32(l+(ah|base.I32_wrap_i64(v))<<2))
if z== -1{goto m
}
n=z+l
A= *_i32(a,uint32(n)+24)
if A==c{p=n
goto f
}
f=n
g=A
n:aJ= *_i64(a,uint32(f)+16)
if aJ!=v{goto c
}
if g==0{goto c
}
B= *_i32(a,uint32(g)+16)
ai= *_i32(a,uint32(c)+16)
if B!=ai{goto c
}
aj=Fn37983(m,g+20,c+20,B)
a=m.M
if aj==0{p=f
goto f
}
c:C= *_i32(a,uint32(f)+12)
if C== -1{goto o
}
o=C+l
D= *_i32(a,uint32(o)+24)
if D!=c{f=o
g=D
goto n
}
p=o
f:h=p
g:if h==0{goto b
}
E= *_i32(a,uint32(h))
F=int32(*_u16(a,uint32(E)+122))
if F&4!=0{goto b
}
ak= *_i32(a,uint32(e))
al=int32(*_u8(a,uint32(ak)+269))
if al&1!=0{goto p
}
O=E
P=F
q:ay=P&65529|4
*_u16(a,uint32(O)+122)=uint16(ay)
az= *_i32(a,uint32(e))
aA=Fn5833(m,az,b+44)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Q= *_i32(a,uint32(b)+44)
if Q==0{goto b
}
*_i32(a,uint32(b))=Q
aC= *(*int32)(unsafe.Add(a,_consts[35]))
aD=Fn11991(m,aC,0,8635152,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(b)+44)
Fn11415(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
k:aH=Fn13772(m,c)
a=m.M
aI= *_i64(a,uint32(c)+8)
v=aI
goto l
m:h=0
goto g
o:h=0
goto g
p:am=Fn5895(m,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am== -1{goto r
}
at= *_i32(a,uint32(e))
G=at+40
d= *_i32(a,uint32(b)+40)
S= *_i64(a,uint32(d)+8)
if S==0{goto s
}
w=S
t:q= *_i32(a,uint32(G)+16)
au= *_i32(a,uint32(G)+12)
H= *_i32(a,uint32(q+(au|base.I32_wrap_i64(w))<<2))
if H== -1{goto u
}
r=H+q
I= *_i32(a,uint32(r)+24)
if I==d{t=r
goto h
}
i=r
j=I
v:aM= *_i64(a,uint32(i)+16)
if aM!=w{goto d
}
if j==0{goto d
}
J= *_i32(a,uint32(j)+16)
av= *_i32(a,uint32(d)+16)
if J!=av{goto d
}
aw=Fn37983(m,j+20,d+20,J)
a=m.M
if aw==0{t=i
goto h
}
d:K= *_i32(a,uint32(i)+12)
if K== -1{goto w
}
s=K+q
L= *_i32(a,uint32(s)+24)
if L!=d{i=s
j=L
goto v
}
t=s
h:u=t
i:N= *_i32(a,uint32(u))
ax=int32(*_u16(a,uint32(N)+122))
O=N
P=ax
goto q
r:ao= *_i32(a,uint32(e))
ap= *_i32(a,uint32(ao))
*_i32(a,uint32(b)+16)=ap
aq= *(*int32)(unsafe.Add(a,_consts[35]))
ar=Fn11991(m,aq,0,8889906,b+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
s:aK=Fn13772(m,d)
a=m.M
aL= *_i64(a,uint32(d)+8)
w=aL
goto t
u:u=0
goto i
w:u=0
goto i
}
func Fn5928(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,u,v,w,g,c,x,d,y,e,z,i,A,B,j int32
var C,f,D,k,E,F,G,H,I,J,K,L,N int32
var l,n,o,O,P,Q,h,p,q,r,R,S,s,T,U,V int64
var W int64
t=m.G0
b=t-32
m.G0=b
u= *_i32(a,uint32(l0)+28)
if u!=0{goto c
}
w=m.G0
g=16
c=w-g
m.G0=c
x=m.G0
d=x-g
m.G0=d
y=m.G0
e=y-g
m.G0=e
z= *(*int32)(unsafe.Add(a,_consts[36]))
i=Fn37745(m,z,1,e+8)
a=m.M
if i!=0{goto d
}
*_i32(a,uint32(d)+12)=0
l= *_i64(a,uint32(e)+8)
n=1000000000
o=base.I64_div_u_s(l,n)
*_i64(a,uint32(d))=o
O=l-o*n
*_u32(a,uint32(d)+8)=uint32(O)
e:m.G0=e+16
P= *(*int64)(unsafe.Add(a,_consts[37]))
Q= *_i64(a,uint32(d))
A= *(*int32)(unsafe.Add(a,_consts[38]))
B= *_i32(a,uint32(d)+8)
j=16
m.G0=d+j
h=0
*_i64(a,uint32(b)+8)=h
*_i64(a,uint32(b))=base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(Q-P),float64(1e+09)),base.F64_convert_i32_s(A)),base.F64_convert_i32_s(B)))
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+24)=h
C=m.G0
f=C-j
m.G0=f
D= *(*int32)(unsafe.Add(a,_consts[36]))
k=Fn37745(m,D,1,f+8)
a=m.M
if k!=0{goto f
}
*_i32(a,uint32(c)+12)=0
p= *_i64(a,uint32(f)+8)
q=1000000000
r=base.I64_div_u_s(p,q)
*_i64(a,uint32(c))=r
R=p-r*q
*_u32(a,uint32(c)+8)=uint32(R)
g:m.G0=f+16
S= *_i64(a,uint32(c))
E= *_i32(a,uint32(c)+8)
m.G0=c+16
s=base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i64_s(S),float64(1e+09)),base.F64_convert_i32_s(E)))
if s== -1{goto h
}
G=Fn13254(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=G
Fn11550(m,l1,8572952,5,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
T= *_i64(a,uint32(b))
Fn11550(m,l1,8929425,5,T)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
U= *_i64(a,uint32(b)+8)
Fn11550(m,l1,8929479,5,U)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
V= *_i64(a,uint32(b)+16)
Fn11550(m,l1,8929424,6,V)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
W= *_i64(a,uint32(b)+24)
Fn11550(m,l1,8929468,6,W)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+32
return
c:Fn11501(m)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return
d: *(*int32)(unsafe.Add(a,_consts[3]))=i
goto e
f: *(*int32)(unsafe.Add(a,_consts[3]))=k
goto g
h: *_i32(a,uint32(l1)+8)=2
F= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[39]))=F
goto b
}
func Fn5936(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,w,b,k,l,x,d,y,n,o,z,p,e,A,B,q int32
var g,C,r,D,E,h,i,j,s,t,u,v,F,c,G,H int32
var I,J,K,L,N,O,P int32
var Q int64
f=0
w=m.G0
b=w-16
m.G0=b
*_i64(a,uint32(b)+8)=0
k= *_i32(a,uint32(l0)+28)
if uint32(k-3)<=4294967293{goto f
}
d=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y!=6{goto g
}
p= *_i32(a,uint32(d))
if p!=0{e=p
goto d
}
q=0
h:if k==1{goto c
}
g=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==4{goto i
}
r=2
D=Fn11526(m,g,b+8,r)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto c
}
h=g
i=r
j=0
e:s=9
t=h
u=j
v=i
j:Fn11503(m,s,v,0,u,t)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+16
return
c:c=Fn10879(m,q+20,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if c==0{goto k
}
H=Fn10878(m,c,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto l
}
K= *_i32(a,uint32(b)+8)
L=Fn14106(m,c,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn11415(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if L!=0{goto m
}
*_i32(a,uint32(l1)+8)=3
goto b
f:l=1
Fn11502(m,l,2)
a=m.M
x=m.ExcPending
if x==0{s=l
t=f
u=f
v=f
goto j
}
a:return
d:A= *_i32(a,uint32(e)+16)
B=Fn37997(m,e+20)
a=m.M
if A==B{q=e
goto h
}
h=d
i=1
j=16
goto e
g:n=1
o=Fn11520(m,d,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if o!=0{e=o
goto d
}
h=d
i=n
j=16
goto e
i:Q= *_i64(a,uint32(g))
*_i64(a,uint32(b)+8)=Q
goto c
k: *_i32(a,uint32(l1)+8)=2
*(*int32)(unsafe.Add(a,_consts[39]))=29
goto b
l:Fn11415(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
*(*int32)(unsafe.Add(a,_consts[39]))=63
goto b
m: *_i32(a,uint32(l1)+8)=2
P= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[39]))=P
goto b
}
func Fn6033(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,b,e,f,t,n,u,o,p,h,v,w,x,c,y,q int32
var z,A,B,C,i,D,E,F,j,d,G,r,H,k,l,g int32
var I,J int32
s=m.G0
b=s-48
m.G0=b
if l0!=0{goto f
}
o=1
g:p=4
*_i32(a,uint32(b)+40)=p
*_i32(a,uint32(b)+24)=p
*_i32(a,uint32(b)+8)=o
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(l2)
*_i64(a,uint32(b)+16)=base.I64_extend_i32_s(l1)
h=0
v=Fn12020(m,h,27996056,27996096,3,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{g=h
goto b
}
x=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if x!=7{g=h
goto b
}
c= *(*int32)(unsafe.Add(a,_consts[41]))
y= *_i32(a,uint32(c))
if uint32(y)<2{goto h
}
q=Fn13279(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[40]))=775
*(*int32)(unsafe.Add(a,_consts[41]))=q
A=int32(*_u8(a,uint32(c)+4))
if A&64!=0{i=q
goto d
}
B= *_i32(a,uint32(c))
*_i32(a,uint32(c))=B-1
C= *(*int32)(unsafe.Add(a,_consts[41]))
i=C
d:D= *_i32(a,uint32(i)+24)
if D!=0{goto i
}
j=base.I32_wrap_i64(base.I64_extend_i32_u(int32(3))*base.I64_extend_i32_u(int32(4)))
d=Fn38022(m,j)
a=m.M
if d==0{goto c
}
G=int32(*_u8(a,uint32(d-4)))
if G&3==0{goto c
}
if j==0{goto c
}
base.MemoryFill(m,d,int32(0),j)
c:if d==0{goto j
}
r=9844351
H=Fn37997(m,r)
a=m.M
k=H+1
l=Fn38022(m,k)
a=m.M
if l==0{goto e
}
if k==0{goto e
}
base.MemoryCopy(m,l,r,k)
e: *_i32(a,uint32(d))=l
g=d
b:Fn13803(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn13803(m,27996096)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
m.G0=b+48
return g
f:e=Fn37997(m,l0)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
n=f+20
if e!=0{goto k
}
l:u=0
*_u8(a,uint32(e+n))=uint8(u)
*_i32(a,uint32(b))=f
o=262
goto g
a:return 0
k:base.MemoryCopy(m,n,l0,e)
goto l
h:i=c
goto d
i:E=Fn14236(m,l0,4546)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=E
goto b
j:g=0
goto b
}
func Fn6669(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,g,c,q,r,s,h,t,u,i,v,w,e,j,x,b int32
var d,y,f,z,A,B,C,D,k,E,l,F,G,H,n,I int32
var o,J,K int32
_=B
p=m.G0
g=16
c=p-g
m.G0=c
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(c)+4)=s
*_i32(a,uint32(c))=c+12
if r==8{goto f
}
h=0
g:t=Fn11539(m,q,h,9242667,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto h
}
i= *_i32(a,uint32(c)+12)
v=int32(*_u8(a,uint32(i)+8))
if v!=8{goto b
}
w= *_i32(a,uint32(i))
e= *_i32(a,uint32(w-8))
if e==0{goto b
}
j= *_i32(a,uint32(e)+12)
if j!=0{goto i
}
b: *_i32(a,uint32(l1)+8)=2
c:m.G0=c+16
return
f:h=l0+g
goto g
a:return
h: *_i32(a,uint32(l1)+8)=2
goto c
i:x=m.G0
b=x-32
m.G0=b
d=Fn11437(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d)+16)=7
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=0
*_u8(a,uint32(d)+27)=uint8(f)
z= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(d)+20)=z
A= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(d)+23)=A
*_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=d
B=Fn12020(m,j,b+16,b,f,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u8(a,uint32(b)+25))
if D==0{goto d
}
k= *_i32(a,uint32(b)+16)
E= *_i32(a,uint32(k))
l=E-1
*_i32(a,uint32(k))=l
if l!=0{goto d
}
F= *_i32(a,uint32(b)+16)
Fn13802(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d:H=int32(*_u8(a,uint32(b)+9))
if H==0{goto e
}
n= *_i32(a,uint32(b))
I= *_i32(a,uint32(n))
o=I-1
*_i32(a,uint32(n))=o
if o!=0{goto e
}
J= *_i32(a,uint32(b))
Fn13802(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e:m.G0=b+32
*_i32(a,uint32(e)+12)=0
goto c
}
func Fn6700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var g,n,h,o,p,q,r,d,s,i,t,j,u,v,w,f int32
var k,c,x,y,z,A,B,C,D,E,F,G,H,b,I,l int32
var J,K,L,N,e int32
g=l3
n=l6
*_i32(a,uint32(l4)+16)=0
h=l4+12
o= *_i32(a,uint32(l4)+8)
p= *_i32(a,uint32(l4))
q= *_i32(a,uint32(l4)+4)
Fn6483(m,h,o,p,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d= *_i32(a,uint32(l4)+28)
s= *_i32(a,uint32(l4)+24)
i= *_i32(a,uint32(l4)+12)
if i!=0{goto c
}
d:Fn13748(m,h,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l4)+12)
w= *_i32(a,uint32(l4)+16)
f=w
k=v
e:if d!=0{goto f
}
g: *_i32(a,uint32(l4)+16)=d+f
c=Fn11435(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c))=l5
*_u16(a,uint32(c)+8)=uint16(n)
y= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(c)+4)=y
z= *_i32(a,uint32(l4)+12)
A= *_i32(a,uint32(l4)+16)
B=Fn6974(m,l2,g,z,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 0<=B{goto h
}
i:Fn11415(m,c)
a=m.M
E=m.ExcPending
if E==0{return-1
}
a:return 0
c:t= *_i32(a,uint32(l4)+20)
j= *_i32(a,uint32(l4)+16)
if uint32(d)<uint32(t-j){f=j
k=i
goto e
}
goto d
f:base.MemoryCopy(m,f+k,s,d)
goto g
j:F= *_i32(a,uint32(l2))
G=int32(*_u16(a,uint32(F)+148))
if G!=1{goto k
}
b=Fn11436(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
l=0
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+8)=c
*_u16(a,uint32(b)+4)=uint16(g)
*_i32(a,uint32(b))=l7
J= *_i32(a,uint32(l2))
K=int32(*_u8(a,uint32(J)+200))
*_u8(a,uint32(b)+16)=uint8(K)
L= *_i32(a,uint32(l2)+uint32(_consts[45]))
if L==l{goto l
}
N= *_i32(a,uint32(l2)+uint32(_consts[46]))
*_i32(a,uint32(N)+12)=b
*_i32(a,uint32(l2)+uint32(_consts[46]))=b
b:e=0
*_i32(a,uint32(l4)+28)=e
*_i32(a,uint32(l4)+16)=e
*_i32(a,uint32(l4)+8)=e
return e
h:D= *_i32(a,uint32(l2)+uint32(_consts[47]))
if D==0{goto j
}
goto i
k:m.T0[l7].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
l: *_i32(a,uint32(l2)+uint32(_consts[46]))=b
*_i32(a,uint32(l2)+uint32(_consts[45]))=b
goto b
}
func Fn7011(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,b,f,c,l,n,o,p,q,r,s,t,u,v,g,w int32
var d,x,y,h,z,i,A,B,C,D,E,e,F,j,G,H int32
var I,J,K int32
var L,N int64
_=J
k=m.G0
b=k-16
m.G0=b
f= *_i32(a,uint32(l2)+uint32(_consts[48]))
c= *_i32(a,uint32(l2))
l= *_i32(a,uint32(c)+112)
*_i32(a,uint32(f)+112)=l
n= *_i32(a,uint32(c)+120)
*_i32(a,uint32(f)+120)=n
L= *_i64(a,uint32(l2)+uint32(_consts[49]))
if L!= -1{goto c
}
o=int32(*_u8(a,uint32(c)+186))
if o!=1{goto c
}
*_i32(a,uint32(b)+8)=1
g=c
e:w=int32(*_u16(a,uint32(g)+148))
if w==1{goto f
}
d= *_i32(a,uint32(b))
x=int32(*_u8(a,uint32(b)+8))
if x==10{goto g
}
N= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l1)+4)=N
*_i32(a,uint32(l1))=d
b:m.G0=b+16
return
f:I= *_i32(a,uint32(l2)+uint32(_consts[50]))
J=Fn13301(m,I,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
g:e= *_i32(a,uint32(d)+8)
F= *_i32(a,uint32(d)+12)
j= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l1)+8)=j
*_i32(a,uint32(l1)+4)=F
*_i32(a,uint32(l1))=e
if j&65280!=0{goto h
}
i:Fn13803(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
j:y=int32(*_u8(a,uint32(b)+9))
if y==0{goto d
}
h= *_i32(a,uint32(b))
z= *_i32(a,uint32(h))
i=z-1
*_i32(a,uint32(h))=i
if i!=0{goto d
}
A= *_i32(a,uint32(b))
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:C= *_i32(a,uint32(l2))
D=int32(*_u16(a,uint32(C)+148))
if D!=1{goto k
}
Fn11567(m,l2+81960,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
c:p=Fn13254(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=p
r= *_i32(a,uint32(l2)+uint32(_consts[48]))
s= *_i32(a,uint32(l2)+uint32(_consts[49]))
t=Fn6567(m,r,s,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t<0{goto j
}
v= *_i32(a,uint32(l2))
g=v
goto e
a:return
k: *_i32(a,uint32(l1)+8)=2
goto b
h:G= *_i32(a,uint32(e))
*_i32(a,uint32(e))=G+1
goto i
}
func Fn7358(m*base.Module){a:=m.M
var r,I,c,J,g,K,e,s,L,N,t,O,u,v,h,f int32
var P,Q,b,w,x,R,S,T,y,U,z,k,V,A,l,B int32
var i,j,C,W,X,D,n,E,o,d,Y,p,Z,F,aa int32
var ab,G,H,ac,ad,q,ae,af int64
_=ac
r=0
I=m.G0
c=I-32
m.G0=c
J=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if J!=10{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[52]))
K=int32(*_u8(a,uint32(g)+16))
if K!=7{goto c
}
e= *_i32(a,uint32(g)+8)
s= *_i32(a,uint32(g)+16)
*_i32(a,uint32(c)+24)=s
L= *_i32(a,uint32(g)+12)
*_i32(a,uint32(c)+20)=L
*_i32(a,uint32(c)+16)=e
if s&65280!=0{goto f
}
g:t= *_i32(a,uint32(e)+20)
if t!=0{goto h
}
i:Fn13803(m,c+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto j
}
c:m.G0=c+32
return
f:N= *_i32(a,uint32(e))
*_i32(a,uint32(e))=N+1
goto g
h:O= *_i32(a,uint32(e)+16)
u=t
v=r
h=r
f=O
k:P=int32(*_u8(a,uint32(e)+8))
if P&4!=0{goto l
}
Q= *_i32(a,uint32(f)+24)
ab= *_i64(a,uint32(f)+16)
b=Q
w=h
G=ab
x=f+32
m:R=int32(*_u8(a,uint32(f)+8))
if R==0{goto a
}
if b==0{goto n
}
T=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if T!=10{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[52]))
U=int32(*_u8(a,uint32(y)+16))
if U!=7{goto a
}
z= *_i32(a,uint32(y)+8)
H= *_i64(a,uint32(b)+8)
if H==0{goto o
}
q=H
p:k= *_i32(a,uint32(z)+16)
V= *_i32(a,uint32(z)+12)
A= *_i32(a,uint32(k+(V|base.I32_wrap_i64(q))<<2))
if A== -1{goto q
}
l=A+k
B= *_i32(a,uint32(l)+24)
if B==b{o=l
goto d
}
i=l
j=B
r:ae= *_i64(a,uint32(i)+16)
if ae!=q{goto b
}
if j==0{goto b
}
C= *_i32(a,uint32(j)+16)
W= *_i32(a,uint32(b)+16)
if C!=W{goto b
}
X=Fn37983(m,j+20,b+20,C)
a=m.M
if X==0{o=i
goto d
}
b:D= *_i32(a,uint32(i)+12)
if D== -1{goto s
}
n=D+k
E= *_i32(a,uint32(n)+24)
if E!=b{i=n
j=E
goto r
}
o=n
d:d=o
e:if d==0{goto a
}
Y=int32(*_u8(a,uint32(d)+8))
if Y!=13{goto a
}
p= *_i32(a,uint32(d))
Z= *_i32(a,uint32(p))
af= *_i64(a,uint32(p)+4)
*_i64(a,uint32(d)+4)=af
*_i32(a,uint32(d))=Z
*_i32(a,uint32(p)+8)=0
a:F=u-1
if F!=0{u=F
v=b
h=w
f=x
goto k
}
goto i
l:b=v
w=h+1
G=base.I64_extend_i32_u(h)
x=f+16
goto m
n: *_i64(a,uint32(c))=G
Fn10898(m,0,2,9011131,c)
a=m.M
S=m.ExcPending
if S==0{goto a
}
j:return
o:ac=Fn13772(m,b)
a=m.M
ad= *_i64(a,uint32(b)+8)
q=ad
goto p
q:d=0
goto e
s:d=0
goto e
}
func Fn7400(m*base.Module,l0 int32){a:=m.M
var b,Z,aa,ab,C,ac,D,ad,E,o,g,p,q,F,r,G int32
var s,c,d,t,ae,af,H,I,J,h,i,ag,ah,ai,K,L int32
var N,u,aj,O,ak,P,al,Q,v,j,am,R,w,x,y,S int32
var z,e,f,A,an,ao,T,U,V,k,l,ap,aq,ar,W,X int32
var n,B,as,Y,at int32
b=0
*(*uint16)(unsafe.Add(a,_consts[53]))=uint16(b)
*(*int32)(unsafe.Add(a,_consts[54]))=b
*(*uint16)(unsafe.Add(a,_consts[55]))=uint16(b)
*(*int64)(unsafe.Add(a,_consts[56]))=4294967296
*(*int32)(unsafe.Add(a,_consts[57]))=b
Z=1
*(*uint8)(unsafe.Add(a,_consts[58]))=uint8(Z)
*(*uint8)(unsafe.Add(a,_consts[59]))=uint8(b)
*(*int32)(unsafe.Add(a,_consts[51]))=b
*(*int64)(unsafe.Add(a,_consts[60]))=0
*(*int32)(unsafe.Add(a,_consts[61]))=b
aa= *(*int32)(unsafe.Add(a,_consts[62]))
*(*int32)(unsafe.Add(a,_consts[63]))=aa
ab= *(*int32)(unsafe.Add(a,_consts[64]))
C=Fn13251(m,ab,8663889,20)
a=m.M
if C!=0{goto g
}
o=b
h:if o!=0{goto i
}
g=0
j:if g!=0{goto k
}
l:N= *(*int32)(unsafe.Add(a,_consts[65]))
if N!=0{B=N
goto c
}
u=0
aj= *(*int32)(unsafe.Add(a,_consts[64]))
O=Fn13251(m,aj,8663838,25)
a=m.M
if O!=0{goto m
}
v=u
n:if v!=0{goto o
}
j=0
p:if j==0{goto q
}
R= *(*int32)(unsafe.Add(a,_consts[66]))
if R==0{n=u
goto d
}
w=27822576
x=R
r:y=0
S=int32(*_u8(a,uint32(j)))
if S==y{k=x
l=y
goto a
}
z=j+1
e=x
f=S
s:A=int32(*_u8(a,uint32(e)))
if A==0{goto t
}
if f==A{goto e
}
an=Fn37838(m,f)
a=m.M
ao=Fn37838(m,A)
a=m.M
if an==ao{goto e
}
k=e
l=f
a:ap=Fn37838(m,l)
a=m.M
aq=int32(*_u8(a,uint32(k)))
ar=Fn37838(m,aq)
a=m.M
if ap-ar==0{goto u
}
W=w+12
X= *_i32(a,uint32(W))
if X!=0{w=W
x=X
goto r
}
n=u
d: *(*int32)(unsafe.Add(a,_consts[65]))=n
B=n
c:as= *(*int32)(unsafe.Add(a,_consts[61]))
if B!=0{goto v
}
Y=0
w:if Y==0{goto x
}
if l0!=0{goto y
}
z:return
g:ac= *_i32(a,uint32(C))
D= *_i32(a,uint32(ac+20))
ad= *(*int32)(unsafe.Add(a,_consts[67]))
if D!=0{goto A
}
E=ad
B:o=E
goto h
A:E=D
goto B
i:g=o+20
goto j
k:p= -128
C:q= *_i32(a,uint32(p)+uint32(_consts[68]))
if q!=0{goto D
}
E:K=p+4
if K!=0{p=K
goto C
}
L=0
F: *(*int32)(unsafe.Add(a,_consts[61]))=L
goto l
D:F= *_i32(a,uint32(q))
r=0
G=int32(*_u8(a,uint32(g)))
if G==r{h=F
i=r
goto b
}
s=g+1
c=F
d=G
G:t=int32(*_u8(a,uint32(c)))
if t==0{goto H
}
if d==t{goto f
}
ae=Fn37838(m,d)
a=m.M
af=Fn37838(m,t)
a=m.M
if ae==af{goto f
}
h=c
i=d
b:ag=Fn37838(m,i)
a=m.M
ah=int32(*_u8(a,uint32(h)))
ai=Fn37838(m,ah)
a=m.M
if ag-ai==0{L=q
goto F
}
goto E
I:h=I
i=r
goto b
H:h=c
i=d
goto b
f:H=1
I=c+H
J=int32(*_u8(a,uint32(s)))
if J!=0{s=s+H
c=I
d=J
goto G
}
goto I
m:ak= *_i32(a,uint32(O))
P= *_i32(a,uint32(ak+20))
al= *(*int32)(unsafe.Add(a,_consts[67]))
if P!=0{goto J
}
Q=al
K:v=Q
goto n
J:Q=P
goto K
o:j=v+20
goto p
q:am= *(*int32)(unsafe.Add(a,_consts[65]))
B=am
goto c
L:k=U
l=y
goto a
t:k=e
l=f
goto a
e:T=1
U=e+T
V=int32(*_u8(a,uint32(z)))
if V!=0{z=z+T
e=U
f=V
goto s
}
goto L
u:n=w
goto d
v:Y=as
goto w
x: *(*int32)(unsafe.Add(a,_consts[69]))=0
return
y:Fn7366(m)
a=m.M
at=m.ExcPending
if at==0{goto z
}
return
}
func Fn8251(m*base.Module,l0 int32){a:=m.M
var y,c,z,k,e,l,f,n,o,b,h,p,A,q,B,C int32
var D,r,E,F,g,s,i,t,d,u,G,H,v,I,J,w int32
var j,K,x,L,N int32
y=m.G0
c=y-16
m.G0=c
Fn13600(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=l0-24
e= *_i32(a,uint32(k))
if e!=0{goto e
}
f:w=l0-20
j= *_i32(a,uint32(w))
if j==0{goto b
}
K= *_i32(a,uint32(j)+20)
x=K-1
*_i32(a,uint32(j)+20)=x
if x!=0{goto b
}
L= *_i32(a,uint32(w))
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=c+16
return
a:return
e:l= *_i32(a,uint32(e)+8)
if 0<l{goto g
}
i=e
h:t= *_i32(a,uint32(i))
if t!=0{goto i
}
j:Fn11415(m,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto f
g:f=e
n=l
o=e+8
k:b= *_i32(a,uint32(f)+4)
if b==0{goto l
}
h= *_i32(a,uint32(b))
if h!=0{goto m
}
*_i32(a,uint32(f))=0
n: *_i32(a,uint32(f)+4)=h
p=1
*_i32(a,uint32(o))=n-p
A= *_i32(a,uint32(b)+16)
q=0
*_i32(a,uint32(b)+16)=q
B= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=A
C= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+4)=C
*_i32(a,uint32(c))=B
*_i32(a,uint32(b))=q
D= *_i32(a,uint32(b)+20)
r=D-p
*_i32(a,uint32(b)+20)=r
if r!=0{goto c
}
Fn11415(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:Fn13803(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g= *_i32(a,uint32(k))
s= *_i32(a,uint32(g)+8)
if 0<s{f=g
n=s
o=g+8
goto k
}
i=g
goto h
l: *_i32(a,uint32(c)+8)=0
goto c
m: *_i32(a,uint32(h)+4)=0
goto n
i:d=t
o:u= *_i32(a,uint32(d)+4)
Fn13803(m,d+8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(d)+20)
v=H-1
*_i32(a,uint32(d)+20)=v
if v==0{goto p
}
d:if u!=0{d=u
goto o
}
goto j
p:Fn11415(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto d
goto d
}
func Fn8268(m*base.Module,l0 int32)int64{a:=m.M
var G,h,c,u,i,l,j,H,n,o,g,v,p,w,x,y int32
var q,I,z,A,B,J,f,K,L,N,O,P,Q,R,S,T int32
var C,r,D,s,k,U,e,V,W,d int64
var b,E,t,F float64
G=m.G0
h=G-16
m.G0=h
c=l0
g:u=int32(*_u8(a,uint32(c)+8))
if u!=10{goto h
}
O= *_i32(a,uint32(c))
c=O+8
goto g
a:m.G0=h+16
return d
i:d=1
goto a
e:d=0
goto a
b:R= *(*int32)(unsafe.Add(a,_consts[70]))
S= *_i32(a,uint32(R)+4)
Fn13877(m,S,c,0)
a=m.M
T=m.ExcPending
if T!=0{goto d
}
goto e
j:Fn12080(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
Q= *_i32(a,uint32(c))
W= *_i64(a,uint32(Q)+8)
d=W
goto a
h:switch u-2{case 0:goto e
case 1:goto i
case 2:goto k
case 3:goto l
case 4:goto m
default:goto b
case 7:}
goto j
k:V= *_i64(a,uint32(c))
d=V
goto a
l:b= *_f64(a,uint32(c))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto n
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto o
}
e=base.I64_trunc_sat_f64_s(b)
f:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{d=e
goto a
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{d=e
goto a
}
if base.F64_eq(b,base.F64_convert_i64_s(e))!=0{d=e
goto a
}
Fn13652(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
d=e
goto a
m:i= *_i32(a,uint32(c))
l=int32(*_i8(a,uint32(i)+20))
if 57<l{goto b
}
j= *_i32(a,uint32(i)+16)
if l<=47{goto p
}
q:n=i+20
o=h+8
g=0
v=int32(*_u8(a,uint32(n)))
p=base.B2i32(v==45)
w=n+p
C=int64(*_i8(a,uint32(w)))
if base.B2i32(1<uint32(j))&base.B2i32(C==48)!=0{f=g
goto c
}
if 19<j-p{f=g
goto c
}
r=C-48
*_i64(a,uint32(o))=r
if v==45{goto r
}
x=1
s:if j!=x{goto t
}
k=r
u:J=int32(*_u8(a,uint32(n)))
if J==45{goto v
}
if k<0{f=g
goto c
}
w:f=1
c:if f==0{goto b
}
U= *_i64(a,uint32(h)+8)
d=U
goto a
p:if l!=45{goto b
}
H=int32(*_u8(a,uint32(i)+21))
if uint32((H-58)&255)<=245{goto b
}
goto q
r:x=2
goto s
t:y=p^ -1+j
D=r
q=w+1
x:I=int32(*_u8(a,uint32(q)))
z=I-48
if 9<uint32(z&255){f=g
goto c
}
s=D*10+base.I64_extend_i32_u(z)&255
*_i64(a,uint32(o))=s
A=1
B=y-A
if B!=0{y=B
D=s
q=q+A
goto x
}
k=s
goto u
v:if k-1<0{f=g
goto c
}
*_i64(a,uint32(o))=0-k
goto w
n:Fn13653(m,b)
a=m.M
K=m.ExcPending
if K==0{e=0
goto f
}
d:return 0
o:Fn13653(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
E=float64(1.8446744073709552e+19)
t=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),E)),b)
if base.F64_lt(t,float64(0))!=0{goto y
}
F=t
z:e=base.I64_trunc_sat_f64_u(F)
goto f
y:F=base.F64_add(t,E)
goto z
}
func Fn8375(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,v,w,b,x,i,y,j,z,k,c,e,A,l int32
var B,C,f,D,E,F,G,n,H,I,d,J,g,K,o,L int32
var h,p,N,q,O,P,Q,r,R int32
var S int64
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
m.G0=u-32
v= *_i32(a,uint32(l0)+28)
if v!=0{goto f
}
b= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(b-56))
if x== -1{goto g
}
j=b-128
Fn8376(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=b+ -64
*_i64(a,uint32(k))=0
c=b-104
e= *_i32(a,uint32(c))
if e==0{goto c
}
A= *_i32(a,uint32(e)+64)
l= *_i32(a,uint32(A)+20)
if l==0{goto c
}
m.T0[l].(func(*base.Module,int32))(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:Fn8376(m,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f= *_i32(a,uint32(c))
if f==0{goto b
}
D= *_i32(a,uint32(f)+64)
E= *_i32(a,uint32(D)+4)
F=m.T0[E].(func(*base.Module,int32)int32)(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto b
}
n= *_i32(a,uint32(c))
H= *_i32(a,uint32(n)+64)
I= *_i32(a,uint32(H)+8)
d=m.T0[I].(func(*base.Module,int32)int32)(m,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if d==0{goto d
}
g= *_i32(a,uint32(d))
K= *_i32(a,uint32(d)+4)
o= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b-88))=o
*_i32(a,uint32(b-92))=K
*_i32(a,uint32(b-96))=g
if o&65280==0{goto d
}
L= *_i32(a,uint32(g))
*_i32(a,uint32(g))=L+1
d:h=b-80
p= *_i32(a,uint32(c))
N= *_i32(a,uint32(p)+64)
q= *_i32(a,uint32(N)+12)
if q!=0{goto h
}
S= *_i64(a,uint32(k))
*_i64(a,uint32(h))=S
r=4
i: *_i32(a,uint32(b-72))=r
b:R=m.G0
m.G0=R+32
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn11501(m)
a=m.M
w=m.ExcPending
if w==0{goto b
}
a:return
g:i=0
Fn13876(m,i,9057933,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:m.T0[q].(func(*base.Module,int32,int32))(m,p,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[2]))
if P==0{goto b
}
Fn13803(m,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
r=0
goto i
}
func Fn8382(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,g,h,e,s,t,u,v,i,w,x,c,y,f int32
var z,j,A,k,B,l,C,D,E,n,F,G,H,d,I,J int32
var K,L,N,O,P,Q,o,R,S,T,U,p,V int32
var W int64
_=I
q=m.G0
b=q-16
m.G0=b
Fn8376(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g= *_i32(a,uint32(l1)+24)
if g==0{goto c
}
h=l1+48
e=g
e:s= *_i32(a,uint32(e)+64)
t= *_i32(a,uint32(s)+4)
u=m.T0[t].(func(*base.Module,int32)int32)(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto c
}
i= *_i32(a,uint32(l1)+24)
w= *_i32(a,uint32(i)+64)
x= *_i32(a,uint32(w)+8)
c=m.T0[x].(func(*base.Module,int32)int32)(m,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if c==0{goto d
}
f= *_i32(a,uint32(c))
z= *_i32(a,uint32(c)+4)
j= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+40)=j
*_i32(a,uint32(l1)+36)=z
*_i32(a,uint32(l1)+32)=f
if j&65280==0{goto d
}
A= *_i32(a,uint32(f))
*_i32(a,uint32(f))=A+1
d:k= *_i32(a,uint32(l1)+24)
B= *_i32(a,uint32(k)+64)
l= *_i32(a,uint32(B)+12)
if l!=0{goto f
}
W= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(l1)+48)=W
n=4
g: *_i32(a,uint32(l1)+56)=n
F= *(*int32)(unsafe.Add(a,_consts[2]))
if F!=0{goto c
}
h:G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(l1)+144)
d=0
I=Fn13433(m,G,H,d,8475589,6,b,d,d,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=int32(*_u8(a,uint32(b)+8))
if K!=0{goto i
}
Q= *(*int32)(unsafe.Add(a,_consts[2]))
if Q!=0{goto b
}
j:o= *_i32(a,uint32(l1)+24)
R= *_i32(a,uint32(o)+64)
S= *_i32(a,uint32(R)+16)
m.T0[S].(func(*base.Module,int32))(m,o)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn8376(m,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p= *_i32(a,uint32(l1)+24)
if p!=0{e=p
goto e
}
c:Fn8376(m,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+16
return
a:return
f:m.T0[l].(func(*base.Module,int32,int32))(m,k,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[2]))
if D==0{goto h
}
Fn13803(m,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=0
goto g
i:L=Fn13668(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn13803(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if L!=0{goto b
}
P= *(*int32)(unsafe.Add(a,_consts[2]))
if P==0{goto j
}
goto b
goto b
}
func Fn8574(m*base.Module,l0 int32,l1 int32){a:=m.M
var az,aA,aB,o,P,aC,Q,aD,R,r,S,T,U,V,W,aE int32
var aF,s,t,u,X,Y,aG,aH,aI,Z,aJ,v,aa,ab,ac,ad int32
var aK,w,ae,aL,af,aM,aN,aO,aP,b,x,ag,j,k,e,aQ int32
var ah,aR,y,z,aS,ai,aT,A,B,aU,aj,p,ak,f,l,al int32
var am,aV,n,an,c,g,aW,ao,C,aX,D,E,aY,ap,F,aZ int32
var G,H,a0,aq,d,ar,as,a1,a2,I,J,a3,at,K,L,a4 int32
var au,h,i,av,aw,ax,a5,N,ay,a6,q,a7,O int32
var a8 int64
az=m.G0
aA=m.G4
if az-aA<65536{goto k
}
aB=m.G0
o=aB-16
m.G0=o
P=1
aC= *_i32(a,uint32(l0)+28)
if aC!=P{goto l
}
r=l0+48
S=int32(*_u8(a,uint32(l0)+56))
if uint32((S-7)&255)<2{goto m
}
T=1
U=r
V=9
W=6
n:Fn11503(m,V,T,0,W,U)
a=m.M
aE=m.ExcPending
if aE!=0{goto d
}
o:m.G0=o+16
return
k:base.Wasm_trap_unreachable()
for{}
m:if S&255==7{goto p
}
s=0
t= *(*int32)(unsafe.Add(a,_consts[71]))
if t==s{w=s
goto e
}
u= *_i32(a,uint32(t)+12)
X=int32(*_u8(a,uint32(u)))
if X==1{ad=u
goto f
}
Y= *_i32(a,uint32(t))
aG=int32(*_u8(a,uint32(Y)+24))
if aG&252==204{goto q
}
v=u
aa=X
r:switch aa-1{case 0:ad=v
goto f
case 1:goto s
default:w=s
}
e:ae=w
t: *_i32(a,uint32(o))=ae
Fn10898(m,0,8192,9041755,o)
a=m.M
aL=m.ExcPending
if aL!=0{goto d
}
af= *_i32(a,uint32(r))
aM= *_i32(a,uint32(af)+20)
aN= *_i32(a,uint32(aM)+56)
aO=m.T0[aN].(func(*base.Module,int32)int32)(m,af)
a=m.M
aP=m.ExcPending
if aP!=0{goto d
}
b=aO
u:x=b+32
v:ag=2
j=0
k= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(x))
aQ= *_i32(a,uint32(b)+8)
ah=aQ&4
if ah!=0{goto w
}
if uint32(k)<=uint32(e){f=j
goto a
}
aT= *_i32(a,uint32(b)+16)
A=e
B=aT+e<<5+8
x:aU=int32(*_u8(a,uint32(B)))
if aU!=0{p=A
goto g
}
aj=A+1
if k!=aj{A=aj
B=B+32
goto x
}
f=j
a:l=f
y:if l==0{O=ag
goto h
}
al=int32(*_u8(a,uint32(l)+8))
if al==12{goto z
}
n=l
an=al
A:if an==0{goto B
}
av= *_i32(a,uint32(n)+8)
if av&65280==0{q=n
goto i
}
if av&255==10{goto C
}
N=n
D:ay= *_i32(a,uint32(N))
a6= *_i32(a,uint32(ay))
*_i32(a,uint32(ay))=a6+1
q=N
i:a7= *_i32(a,uint32(q)+8)
a8= *_i64(a,uint32(q))
*_i64(a,uint32(l1))=a8
O=a7
h: *_i32(a,uint32(l1)+8)=O
goto o
l:Q=1
Fn11502(m,Q,Q)
a=m.M
aD=m.ExcPending
if aD==0{R=0
T=R
U=0
V=P
W=R
goto n
}
d:return
p:aF= *_i32(a,uint32(r))
b=aF
goto u
f:aK= *_i32(a,uint32(ad)+8)
w=aK+20
goto e
s:ab= *_i32(a,uint32(v)+8)
if ab!=0{goto E
}
ac=8749315
F:ae=ac
goto t
q:aH= *(*int32)(unsafe.Add(a,_consts[72]))
aI= *_i32(a,uint32(Y)+16)
Z= *_i32(a,uint32(aH+aI<<2))
aJ=int32(*_u8(a,uint32(Z)))
v=Z
aa=aJ
goto r
E:ac=ab+20
goto F
g:if uint32(k)<=uint32(p){f=j
goto a
}
ak= *_i32(a,uint32(b)+16)
if ah!=0{goto G
}
f=ak+p<<5
goto a
w:if uint32(k)<=uint32(e){f=j
goto a
}
aR= *_i32(a,uint32(b)+16)
y=e
z=aR+e<<4+8
H:aS=int32(*_u8(a,uint32(z)))
if aS!=0{p=y
goto g
}
ai=y+1
if k!=ai{y=ai
z=z+16
goto H
}
f=j
goto a
G:l=ak+p<<4
goto y
z:am= *_i32(a,uint32(l))
aV=int32(*_u8(a,uint32(am)+8))
n=am
an=aV
goto A
B:c= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(x))
aW= *_i32(a,uint32(b)+8)
ao=aW&4
if ao!=0{goto I
}
F= -1
if uint32(c)<=uint32(g){i=F
goto b
}
aZ= *_i32(a,uint32(b)+16)
G=g
H=aZ+g<<5+8
J:a0=int32(*_u8(a,uint32(H)))
if a0!=0{d=G
ar=F
goto j
}
aq=G+1
if c!=aq{G=aq
H=H+32
goto J
}
i=F
b:if i==0{goto v
}
O=ag
goto h
j:if uint32(c)<=uint32(d){i=ar
goto b
}
as=c-1
if ao!=0{goto K
}
if d==as{h=c
goto c
}
a2= *_i32(a,uint32(b)+16)
K=a2+d<<5+40
L=d+1
L:a4=int32(*_u8(a,uint32(K)))
if a4==0{goto M
}
h=L
c: *_i32(a,uint32(x))=h
i=0
goto b
I:C= -1
if uint32(c)<=uint32(g){i=C
goto b
}
aX= *_i32(a,uint32(b)+16)
D=g
E=aX+g<<4+8
N:aY=int32(*_u8(a,uint32(E)))
if aY!=0{d=D
ar=C
goto j
}
ap=D+1
if c!=ap{D=ap
E=E+16
goto N
}
i=C
goto b
O:I=a1+d<<4+24
J=d+1
P:a3=int32(*_u8(a,uint32(I)))
if a3==0{goto Q
}
h=J
goto c
K:if d==as{h=c
goto c
}
a1= *_i32(a,uint32(b)+16)
goto O
Q:at=J+1
if at!=c{I=I+16
J=at
goto P
}
h=c
goto c
M:au=L+1
if au!=c{K=K+32
L=au
goto L
}
h=c
goto c
C:aw= *_i32(a,uint32(n))
ax=aw+8
a5=int32(*_u8(a,uint32(aw)+17))
if a5==0{q=ax
goto i
}
N=ax
goto D
}
func Fn8617(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,S,T,U,V,W,b,w,X,Y,Z,aa,x,y,ab,ac int32
var ad,ae,z,A,af,ag,i,ah,ai,aj,d,ak,B,al,c,C int32
var am,D,an,e,n,ao,E,o,F,j,k,G,ap,aq,H,p int32
var I,q,r,J,ar,as,K,at,L,au,N,O,l,av,P,s int32
var t,g,aw,ax,h,ay,Q,az,f int32
var R,aA,aB,u,aC,aD,aE int64
_=aA
v=0
S=int32(*_u8(a,uint32(l0)+8))
switch S-7{case 0:goto k
case 1:goto l
default:f=v
}
a:return f
k:e= *_i32(a,uint32(l0))
if l3!=0{goto m
}
J=0
ar=int32(*_u8(a,uint32(e)+8))
if ar&4!=0{goto n
}
L= *_i32(a,uint32(e)+16)
au= *_i32(a,uint32(e)+12)
N= *_i32(a,uint32(L+(au|base.I32_wrap_i64(l2))<<2))
if N== -1{s=J
goto d
}
O=N
o:l=O+L
aE= *_i64(a,uint32(l)+16)
if aE!=l2{goto f
}
av= *_i32(a,uint32(l)+24)
if av!=0{goto f
}
t=l
g:g=t
p:if g==0{f=v
goto a
}
aw=int32(*_u8(a,uint32(g)+8))
if aw!=10{goto q
}
ax= *_i32(a,uint32(g))
h=ax+8
r:ay=int32(*_u8(a,uint32(h)+9))
if ay==0{f=h
goto a
}
Q= *_i32(a,uint32(h))
az= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=az+1
f=h
goto a
l:if l1==0{goto s
}
V=int32(*_u8(a,uint32(l1)+4))
if V&64!=0{b=l1
goto h
}
W= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=W+1
b=l1
h:w= *_i32(a,uint32(l0))
X= *_i32(a,uint32(w)+20)
Y= *_i32(a,uint32(X)+40)
Z=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,w,b,2,l4)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z==0{goto t
}
u:z=0
A= *_i32(a,uint32(l0))
af= *_i32(a,uint32(A)+20)
ag= *_i32(a,uint32(af)+20)
i=m.T0[ag].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,A,b,z,l4,l5)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if i==0{c=z
goto c
}
ai=int32(*_u8(a,uint32(i)+8))
if ai!=10{goto v
}
aj= *_i32(a,uint32(i))
d=aj+8
w:if d==l5{c=d
goto c
}
ak=int32(*_u8(a,uint32(d)+9))
if ak==0{c=d
goto c
}
B= *_i32(a,uint32(d))
al= *_i32(a,uint32(B))
*_i32(a,uint32(B))=al+1
c=d
c:C= *_i32(a,uint32(b)+4)
if C&64!=0{f=c
goto a
}
am= *_i32(a,uint32(b))
D=am-1
*_i32(a,uint32(b))=D
if D!=0{f=c
goto a
}
if C&128!=0{goto x
}
Fn11415(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
return c
s:T=Fn13647(m,l2)
a=m.M
U=m.ExcPending
if U==0{b=T
goto h
}
b:return 0
t:x=0
y= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(y)+20)
ac= *_i32(a,uint32(ab)+40)
ad=m.T0[ac].(func(*base.Module,int32,int32,int32,int32)int32)(m,y,b,x,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad==0{c=x
goto c
}
goto u
v:d=i
goto w
x:Fn38023(m,b)
a=m.M
return c
m:R= *_i64(a,uint32(l1)+8)
if R==0{goto y
}
u=R
z:n= *_i32(a,uint32(e)+16)
ao= *_i32(a,uint32(e)+12)
E= *_i32(a,uint32(n+(ao|base.I32_wrap_i64(u))<<2))
if E== -1{goto A
}
o=E+n
F= *_i32(a,uint32(o)+24)
if F==l1{q=o
goto i
}
j=o
k=F
B:aC= *_i64(a,uint32(j)+16)
if aC!=u{goto e
}
if k==0{goto e
}
G= *_i32(a,uint32(k)+16)
ap= *_i32(a,uint32(l1)+16)
if G!=ap{goto e
}
aq=Fn37983(m,k+20,l1+20,G)
a=m.M
if aq==0{q=j
goto i
}
e:H= *_i32(a,uint32(j)+12)
if H== -1{goto C
}
p=H+n
I= *_i32(a,uint32(p)+24)
if I!=l1{j=p
k=I
goto B
}
q=p
i:r=q
j:g=r
goto p
y:aA=Fn13772(m,l1)
a=m.M
aB= *_i64(a,uint32(l1)+8)
u=aB
goto z
A:r=0
goto j
C:r=0
goto j
d:t=s
goto g
n:aD=int64(*_u32(a,uint32(e)+20))
if uint64(l2)<uint64(aD){goto D
}
E:t=0
goto g
D:as= *_i32(a,uint32(e)+16)
K=as+base.I32_wrap_i64(l2)<<4
at=int32(*_u8(a,uint32(K)+8))
if at!=0{s=K
goto d
}
goto E
F:s=J
goto d
f:P= *_i32(a,uint32(l)+12)
if P!= -1{O=P
goto o
}
goto F
q:h=g
goto r
}
func Fn8828(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,C,D,E,n,o,F,c,G,p,q,H,r,d,I,J int32
var s,t,u,v,e,f,g,h,K,L,N,O,w,x,P,i int32
var Q,b,y,k,R,z,A,S,T,j,B,U,V int32
l=0
C=m.G0
D=m.G4
if C-D<65536{goto g
}
E=m.G0
m.G0=E-32
n= *_i32(a,uint32(l0)+28)
if uint32(n-3)<=4294967293{goto h
}
c=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G!=6{goto i
}
r= *_i32(a,uint32(c))
if r!=0{d=r
goto e
}
s=0
j:if n==1{goto f
}
t=l0- -64
u=9
v=int32(*_u8(a,uint32(l0)+72))
if v==u{goto k
}
if v==1{goto f
}
e=u
f=t
g=2
h=15
b:Fn11503(m,e,g,0,h,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l:V=m.G0
m.G0=V+32
return
g:base.Wasm_trap_unreachable()
for{}
c:Fn11185(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b=0
y=s+20
k=Fn11236(m,y,b,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if k==0{j=b
goto d
}
z= *_i32(a,uint32(k))
if z==0{j=b
goto d
}
A= *_i32(a,uint32(z)+36)
if A==0{j=b
goto d
}
S=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,y,8,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
j=S
d:if j!=0{goto m
}
B=2
n: *_i32(a,uint32(l1)+8)=B
Fn11186(m,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto l
f:w= *(*int32)(unsafe.Add(a,_consts[73]))
if w!=0{i=w
goto c
}
x=Fn11243(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[73]))=x
i=x
goto c
k:L= *(*int32)(unsafe.Add(a,_consts[74]))
N=Fn13505(m,t,8450230,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i=N
goto c
h:o=1
Fn11502(m,o,2)
a=m.M
F=m.ExcPending
if F==0{e=o
f=l
g=l
h=0
goto b
}
a:return
e:I= *_i32(a,uint32(d)+16)
J=Fn37997(m,d+20)
a=m.M
if I==J{s=d
goto j
}
e=9
f=c
g=1
h=16
goto b
i:p=1
q=Fn11520(m,c,p)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if q!=0{d=q
goto e
}
e=9
f=c
g=p
h=16
goto b
m:B=3
goto n
}
func Fn8840(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,b,d,p,q,r,i,s,t,u,v,j,w,e,x,g int32
var y,z,A,B,C,f,D,h,E,F,G,H,I,J,K,L int32
var N,k,c int32
var l,n,O,P int64
_,_=F,J
o=m.G0
b=o-288
m.G0=b
d= -1
p=Fn11238(m,l0,int32(uint32(l2)>>8)&4,b+144,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
switch p+1{case 0:goto c
case 1:goto e
default:c=d
}
b:m.G0=b+288
return c
c:f=Fn11241(m,l0,9137603,l2|8,0,l3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f==0{c=d
goto b
}
h=Fn11241(m,l1,9136329,8,0,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if h==0{goto f
}
H=Fn11230(m,f,h,-1,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn11207(m,f,3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn11207(m,h,3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto g
}
k=H
h:c=k
goto b
e:r= *_i32(a,uint32(b)+168)
if r&61440==16384{goto i
}
t=Fn11238(m,l1,2,b,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
switch t+1{case 0:goto c
case 1:goto j
default:c=d
goto b
}
a:return 0
i:i=0
Fn10898(m,i,2,8401252,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=d
goto b
j:v= *_i32(a,uint32(b)+24)
if v&61440==16384{goto k
}
l= *_i64(a,uint32(b)+152)
if l==0{goto d
}
n= *_i64(a,uint32(b)+8)
if n==0{goto d
}
if l!=n{goto c
}
O= *_i64(a,uint32(b)+144)
P= *_i64(a,uint32(b))
if O!=P{goto c
}
c=d
goto b
k:j=0
Fn10898(m,j,2,8401312,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=d
goto b
d:e=Fn10879(m,l0,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e==0{c=d
goto b
}
g=Fn10879(m,l1,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if g==0{goto l
}
A=Fn37990(m,e,g)
a=m.M
Fn11415(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn11415(m,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if A==0{c=d
goto b
}
goto c
l:Fn11415(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
f:F=Fn11207(m,f,3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=d
goto b
g:k= -1
goto h
}
func Fn8841(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,A,j,B,k,l,C,D,c,E,F,G,H,n,o int32
var p,q,d,r,I,s,J,K,e,f,g,h,L,N,O,i int32
var P,Q,R,t int32
var u,S,v,w,x,y int64
z=m.G0
b=z-16
m.G0=b
A= *_i32(a,uint32(l0)+28)
if A!=2{goto f
}
l=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==9{goto g
}
h:n=1
o= *(*int32)(unsafe.Add(a,_consts[2]))
if o!=0{goto i
}
p=9
j:if o!=0{goto k
}
q=14
l:e=n
f=p
g=l
h=q
c:Fn11503(m,f,e,0,h,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+16
return
d:if v<=0{goto m
}
Fn11185(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
w=4026531840
x= *_i64(a,uint32(b)+8)
if w<=x{goto n
}
y=x
o:i=Fn11212(m,r,base.I32_wrap_i64(y))
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn11188(m,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if i==0{goto p
}
*_i32(a,uint32(l1))=i
R= *_i32(a,uint32(i)+4)
if R&64!=0{goto q
}
t=262
r: *_i32(a,uint32(l1)+8)=t
goto b
s:S= *_i64(a,uint32(b)+8)
v=S
goto d
f:j=2
Fn11502(m,j,j)
a=m.M
B=m.ExcPending
if B==0{k=0
e=k
f=1
g=0
h=k
goto c
}
a:return
e:d=l0- -64
r= *_i32(a,uint32(c)+20)
I=int32(*_u8(a,uint32(l0)+72))
if I==4{goto t
}
s=2
J=Fn11526(m,d,b+8,s)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto s
}
e=s
f=9
g=d
h=0
goto c
g:D= *(*int32)(unsafe.Add(a,_consts[75]))
c= *_i32(a,uint32(l))
E= *_i32(a,uint32(c)+16)
if D==E{goto e
}
F= *(*int32)(unsafe.Add(a,_consts[76]))
G= *_i32(a,uint32(c)+16)
if F==G{goto e
}
Fn11510(m,1,8987137,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto h
i:p=n
goto j
k:q=0
goto l
t:u= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=u
v=u
goto d
m:Fn11511(m,2,9435437,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
n:y=w
goto o
p: *_i32(a,uint32(l1)+8)=2
goto b
q:t=6
goto r
}
func Fn9484(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,r,s,t,g,h,u,v,w,c,x,y int32
var z,d,A,B,C,e,D,E,F,f,G,H,I,J int32
var K,L,i,N,O,j,P,Q,k,R,S,l int64
n=m.G0
b=n-112
m.G0=b
o= *_i32(a,uint32(l0)+28)
p= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+108
*_i32(a,uint32(b)+8)=b+104
q=Fn11538(m,o,8835355,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(b)+108)
t= *_i32(a,uint32(s))
g=2
*_i32(a,uint32(l1)+8)=g
h=t-8
u= *_i32(a,uint32(h))
v=Fn14146(m,u,g,b+24)
a=m.M
if v!=0{goto b
}
w= *_i32(a,uint32(b)+104)
c=Fn13251(m,w,9016762,12)
a=m.M
if c!=0{goto c
}
d:z= *_i32(a,uint32(b)+104)
d=Fn13251(m,z,9019844,12)
a=m.M
if d!=0{goto e
}
f:C= *_i32(a,uint32(b)+104)
e=Fn13251(m,C,8969540,13)
a=m.M
if e!=0{goto g
}
h:F= *_i32(a,uint32(b)+104)
f=Fn13251(m,F,8580910,10)
a=m.M
if f!=0{goto i
}
j:I= *_i32(a,uint32(h))
J=Fn14146(m,I,1,b+24)
a=m.M
if J!=0{goto b
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+112
return
a:return
c:x=int32(*_u8(a,uint32(c)+8))
if x==4{goto k
}
L=Fn13641(m,c,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=L
l: *_u32(a,uint32(b)+28)=uint32(i)
goto d
k:K= *_i64(a,uint32(c))
i=K
goto l
e:A=int32(*_u8(a,uint32(d)+8))
if A==4{goto m
}
O=Fn13641(m,d,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j=O
n: *_u32(a,uint32(b)+32)=uint32(j)
goto f
m:N= *_i64(a,uint32(d))
j=N
goto n
g:D=int32(*_u8(a,uint32(e)+8))
if D==4{goto o
}
Q=Fn13641(m,e,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=Q
p: *_u32(a,uint32(b)+44)=uint32(k)
goto h
o:P= *_i64(a,uint32(e))
k=P
goto p
i:G=int32(*_u8(a,uint32(f)+8))
if G==4{goto q
}
S=Fn13641(m,f,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=S
r: *_i64(a,uint32(b)+88)=l
goto j
q:R= *_i64(a,uint32(f))
l=R
goto r
}
func Fn9516(m*base.Module,l0 int32)int32{a:=m.M
var Y,e,Z,aa,b,ab,o,ac,s,i,p,ad,t,ae,af,u int32
var j,v,ag,f,g,w,ah,q,x,y,ai,z,aj,A,B,C int32
var k,D,l,E,F,G,H,I,J,c,d,K,L,N,O,P int32
var Q,R,S,ak,al,am,an,r,ao,n,ap,aq,T,ar,as,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,U,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,h,aP,aQ,aR,V,aS,aT,aU int32
var W,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,X int64
_,_=aJ,aN
Y=m.G0
e=Y-32
m.G0=e
Z= *_i32(a,uint32(l0)+24)
aa= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(Z-int32(uint32(aa^-1)>>30)&1)<<4- -64)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
W=0
*_i64(a,uint32(b)+8)=W
*_i64(a,uint32(b))=W
o=b+16
Fn13598(m,o,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
s=0
*_i32(a,uint32(o)+24)=s
i= *_i32(a,uint32(l0)+24)
if i==s{goto c
}
p=b+48
ad=int32(*_u8(a,uint32(l0)+19))
if ad&2==0{goto d
}
t= *_i32(a,uint32(l0)+216)
if t==0{goto d
}
ae= *(*int32)(unsafe.Add(a,_consts[78]))
af= *_i32(a,uint32(ae+t))
u=af
e:j= *_i32(a,uint32(u))
v=j+i<<4
ag=int32(*_u8(a,uint32(l0)))
if ag!=1{goto f
}
C=i&3
if C!=0{goto g
}
I=p
J=j
h:if uint32((i-1)&268435455)<3{goto c
}
c=I
d=J
i:aX= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aX
aY= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aY
K=24
aZ= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=aZ
L=16
a0= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=a0
N=40
a1= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=a1
O=32
a2= *_i64(a,uint32(d+O))
*_i64(a,uint32(c+O))=a2
P=48
a3= *_i64(a,uint32(d+P))
*_i64(a,uint32(c+P))=a3
Q=56
a4= *_i64(a,uint32(d+Q))
*_i64(a,uint32(c+Q))=a4
R= -64
S=d-R
if S!=v{c=c-R
d=S
goto i
}
c:ak=Fn11436(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+12)=ak
am=Fn14745(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
r= *_i32(a,uint32(b)+12)
ao=0
*_u8(a,uint32(r)+16)=uint8(ao)
*_i64(a,uint32(r)+8)=1
*_i32(a,uint32(r))=am
n=Fn11436(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+12)
*_i32(a,uint32(aq)+4)=n
X=0
*_i64(a,uint32(n)+12)=X
*_i64(a,uint32(n)+4)=X
*_i32(a,uint32(n))=27832196
T= *_i32(a,uint32(b)+12)
ar= *_i32(a,uint32(T))
as= *_i32(a,uint32(T)+4)
at=Fn14755(m,ar,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto j
}
k:aH= *_i32(a,uint32(b)+12)
aI= *_i32(a,uint32(aH))
aJ=Fn14754(m,aI,30,1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(b)+12)
aM= *_i32(a,uint32(aL))
aN=Fn14754(m,aM,49,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[79]))
if h==0{goto b
}
aP=int32(*_u8(a,uint32(h)))
if aP==0{goto b
}
aQ= *_i32(a,uint32(b)+12)
aR= *_i32(a,uint32(aQ))
V=Fn14747(m,aR,h)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if V<0{goto l
}
if V==0{goto b
}
*_i32(a,uint32(e)+16)=h
Fn10898(m,0,8,9592476,e+16)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b: *_i32(a,uint32(b)+36)=28080868
m.G0=e+32
return o
a:return 0
d:u=l0+32
goto e
f:f=p
g=j
m:w=4
ah= *_i32(a,uint32(g+w))
q= *_i32(a,uint32(g))
x=8
y= *_i32(a,uint32(g+x))
*_i32(a,uint32(f+x))=y
*_i32(a,uint32(f+w))=ah
*_i32(a,uint32(f))=q
if y&65280!=0{goto n
}
o:z=12
aj= *_i32(a,uint32(g+z))
*_i32(a,uint32(f+z))=aj
A=16
B=g+A
if B!=v{f=f+A
g=B
goto m
}
goto c
n:ai= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ai+1
goto o
g:k=p
D=C
l=j
p:aV= *_i64(a,uint32(l)+8)
*_i64(a,uint32(k)+8)=aV
aW= *_i64(a,uint32(l))
*_i64(a,uint32(k))=aW
E=16
F=k+E
G=l+E
H=D-1
if H!=0{k=F
D=H
l=G
goto p
}
I=F
J=G
goto h
j:av= *_i32(a,uint32(b)+12)
aw= *_i32(a,uint32(av)+4)
Fn14434(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b)+12)
az= *_i32(a,uint32(ay)+4)
Fn11415(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(b)+12)
aC= *_i32(a,uint32(aB))
Fn14746(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b)+12)
Fn11415(m,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
U=0
Fn10898(m,U,1,8670345,U)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto k
l: *_i32(a,uint32(e))=h
Fn10898(m,0,2,9592541,e)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
goto b
}
func Fn9523(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,b,e,y,z,l,c,A,h,B,C,D,E,F,G,f int32
var H,n,I,J,K,i,d,L,o,p,N,O,P,Q,R,j int32
var S,q,T,r,s,t,U,V,g,W,X,k int32
var u,v,w int64
_,_=D,F
x=m.G0
b=x-80
m.G0=b
e= -1
y=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if y!=1{k=e
goto d
}
z= *_i32(a,uint32(l1))
l=9
if z&l!=l{k=e
goto d
}
c=Fn14745(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h=b+20
u=0
*_i64(a,uint32(h)+12)=u
*_i64(a,uint32(h)+4)=u
*_i32(a,uint32(h))=27832196
B=Fn14755(m,c,b+20)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{g=e
goto c
}
D=Fn14754(m,c,30,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn14754(m,c,49,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[79]))
if f==0{goto b
}
H=int32(*_u8(a,uint32(f)))
if H==0{goto b
}
n=Fn14747(m,c,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if n<0{goto e
}
if n==0{goto b
}
*_i32(a,uint32(b)+16)=f
Fn10898(m,0,8,9592476,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:i=b+60
v=0
*_i64(a,uint32(i)+12)=v
*_i64(a,uint32(i)+4)=v
*_i32(a,uint32(i))=27832196
d=b+60
L= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(d)+12)=o
*_i32(a,uint32(d)+4)=L
p=0
*_i32(a,uint32(d)+16)=p
*_i32(a,uint32(d)+8)=o
N= *_i32(a,uint32(d))
if N==p{goto f
}
g:O=Fn14756(m,c,b+60)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O<0{g=e
goto c
}
Q=Fn14758(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<0{g=e
goto c
}
j=b+40
w=0
*_i64(a,uint32(j)+12)=w
*_i64(a,uint32(j)+4)=w
*_i32(a,uint32(j))=27832196
Fn14757(m,c,b+40)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
q= *_i32(a,uint32(b)+48)
if q!=0{goto h
}
t=0
i: *_i32(a,uint32(l1)+28)=t
U= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l1)+20)=U
V= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=V|1
g=0
c:Fn14746(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn14434(m,b+20)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
k=g
d:m.G0=b+80
return k
a:return 0
e: *_i32(a,uint32(b))=f
Fn10898(m,0,2,9592541,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
f: *_i32(a,uint32(d))=27832196
goto g
h:T= *_i32(a,uint32(b)+44)
r=0
*_u8(a,uint32(T+q-1))=uint8(r)
s= *_i32(a,uint32(b)+48)
t=s-base.B2i32(s!=r)
goto i
}
func Fn9553(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,n,r,G,o,H,I,s,t,J,u,h,v,K,w,x int32
var L,N,c,d,p,q,y,z,A,O,B,C,e,f,g,D int32
var P,Q,R,S,T,U,E,F,i,j,k,l,V int32
b=0
n= *_i32(a,uint32(l0)+28)
if uint32(n-4)<=4294967292{goto f
}
o=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==6{goto g
}
s=1
t=Fn11520(m,o,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if t!=0{u=t
goto e
}
i=9
j=o
k=4
l=s
c:Fn11503(m,i,l,0,k,j)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return
f:r=1
Fn11502(m,r,3)
a=m.M
G=m.ExcPending
if G==0{i=r
j=b
k=0
l=b
goto c
}
a:return
e:if n==1{goto h
}
h=l0- -64
v=int32(*_u8(a,uint32(l0)+72))
if v!=6{goto i
}
N= *_i32(a,uint32(h))
c=N
d=b
d:p=0
if n!=3{e=p
f=c
g=d
goto b
}
q=l0+80
y=int32(*_u8(a,uint32(l0)+88))
if y!=6{goto j
}
B= *_i32(a,uint32(q))
if B==0{e=p
f=c
g=d
goto b
}
C=B
k:e=C+20
f=c
g=d
b:D= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(D-4))
Q= *_i32(a,uint32(P))
R=Fn9527(m,Q,f,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto l
}
T=Fn9528(m,D-16,u,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto m
}
E=3
n:F=E
o: *_i32(a,uint32(l1)+8)=F
return
g:I= *_i32(a,uint32(o))
u=I
goto e
h:e=0
f=b
g=b
goto b
i:switch v-1{case 0:c=b
d=b
goto d
default:case 6:goto p
}
w=2
x=Fn11520(m,h,w)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if x!=0{c=x
d=b
goto d
}
i=9
j=h
k=27
l=w
goto c
p:K= *_i32(a,uint32(h))
c=b
d=K
goto d
j:if y==1{e=p
f=c
g=d
goto b
}
z=3
A=Fn11520(m,q,z)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if A!=0{C=A
goto k
}
i=9
j=q
k=5
l=z
goto c
l:F=2
goto o
m:E=2
goto n
}
func Fn9576(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var Y,Z,x,y,j,z,A,aa,ab,ac,ad,B,k,ae,l,af int32
var ag,b,C,c,D,ah,ai,E,aj,F,ak,G,H,e,al,I int32
var n,o,d,J,am,an,K,ao,L,ap,N,O,f,aq,P,p int32
var q,Q,R,g,S,ar,r,s,t,T,U,V,u,W,v,w int32
var X,as,at,au,av,aw int32
var h,ax,ay,i,az,aA int64
_=av
Y=int32(*_u8(a,uint32(l5)+8))
if Y!=0{goto a
}
switch l0{case 0:goto l
case 1:goto m
case 2:goto n
default:}
a:return
n:w= *(*int32)(unsafe.Add(a,_consts[81]))
X= *(*int32)(unsafe.Add(a,_consts[82]))
if w==X{goto a
}
as= *_i32(a,uint32(l5))
at= *(*int32)(unsafe.Add(a,_consts[83]))
au= *_i32(a,uint32(l5)+4)
av=Fn9577(m,as,267,w,X-w,at,au,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto e
}
goto a
m:B=32
k= *_i32(a,uint32(l5))
ae= *_i32(a,uint32(k)+8)
l=ae<<2&16
af= *_i32(a,uint32(k)+20)
ag= *_i32(a,uint32(k)+16)
b=(B-l)*af+l+ag-B
o:C=int32(*_u8(a,uint32(b+8)))
if C==0{goto b
}
switch C-7{case 0:goto p
case 1:goto q
default:}
b:b=l| -32+b
goto o
l:if l1==0{goto a
}
Z= *_i32(a,uint32(l5))
x= *(*int32)(unsafe.Add(a,_consts[84]))
if x==3{goto r
}
y=l1
s:if l1==291{goto t
}
j=l1
u:if 1<uint32(x){goto v
}
z=j
w:if l1==59{goto x
}
A=j
y:aa= *_i32(a,uint32(l5)+4)
ab=Fn9577(m,Z,A,l3,l4,l2,aa,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto e
}
if ab!=0{goto a
}
ad=1
*_u8(a,uint32(l5)+8)=uint8(ad)
return
r:y=395
goto s
t:j=y
goto u
v:z=396
goto w
x:A=z
goto y
e:return
f:S= *_i32(a,uint32(R))
ar= *_i32(a,uint32(S)+16)
if ar!=l4{goto b
}
r=0
if l4==r{v=r
goto g
}
s=S+20
t=l3
T=l4
z:U=int32(*_u8(a,uint32(s)))
V=int32(*_u8(a,uint32(t)))
if U==V{goto A
}
v=U-V
g:if v!=0{goto b
}
if g==0{goto b
}
*_i32(a,uint32(g)+8)=4
*_i64(a,uint32(g))=base.I64_extend_i32_s(l1)
return
q:Q= *_i32(a,uint32(b))
R=Q+48
g=Q+32
goto f
p:c= *_i32(a,uint32(b))
h=0
D=0
ah=int32(*_u8(a,uint32(c)+8))
if ah&4!=0{goto B
}
F= *_i32(a,uint32(c)+16)
ak= *_i32(a,uint32(c)+12)
G= *_i32(a,uint32(F+(ak|base.I32_wrap_i64(h))<<2))
if G== -1{n=D
goto c
}
H=G
C:e=H+F
ay= *_i64(a,uint32(e)+16)
if ay!=h{goto h
}
al= *_i32(a,uint32(e)+24)
if al!=0{goto h
}
o=e
i:d= *_i32(a,uint32(b))
i=1
J=0
am=int32(*_u8(a,uint32(d)+8))
if am&4!=0{goto D
}
L= *_i32(a,uint32(d)+16)
ap= *_i32(a,uint32(d)+12)
N= *_i32(a,uint32(L+(ap|base.I32_wrap_i64(i))<<2))
if N== -1{p=J
goto d
}
O=N
E:f=O+L
aA= *_i64(a,uint32(f)+16)
if aA!=i{goto j
}
aq= *_i32(a,uint32(f)+24)
if aq!=0{goto j
}
q=f
k:R=q
g=o
goto f
c:o=n
goto i
B:ax=int64(*_u32(a,uint32(c)+20))
if uint64(h)<uint64(ax){goto F
}
G:o=0
goto i
F:ai= *_i32(a,uint32(c)+16)
E=ai+base.I32_wrap_i64(h)<<4
aj=int32(*_u8(a,uint32(E)+8))
if aj!=0{n=E
goto c
}
goto G
H:n=D
goto c
h:I= *_i32(a,uint32(e)+12)
if I!= -1{H=I
goto C
}
goto H
d:q=p
goto k
D:az=int64(*_u32(a,uint32(d)+20))
if uint64(i)<uint64(az){goto I
}
J:q=0
goto k
I:an= *_i32(a,uint32(d)+16)
K=an+base.I32_wrap_i64(i)<<4
ao=int32(*_u8(a,uint32(K)+8))
if ao!=0{p=K
goto d
}
goto J
K:p=J
goto d
j:P= *_i32(a,uint32(f)+12)
if P!= -1{O=P
goto E
}
goto K
A:u=1
W=T-u
if W!=0{s=s+u
t=t+u
T=W
goto z
}
v=r
goto g
}
func Fn10078(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,g,u,e,H,c,k,I,v,w,J,K,l,h,L int32
var x,N,O,P,y,n,Q,R,S,T,U,V,d,W,X,Y int32
var Z,aa,ab,ac,ad,ae,z,A,i,j,o,af,B,p,q,r int32
var C,D,E,s,F,t,G,ag,ah,ai,aj,ak,al int32
var am,an,ao float64
_,_=S,V
f=m.G0
b=f+ -64
m.G0=b
g= *_i32(a,uint32(l1))
u= *_i32(a,uint32(g)+4)
e= *_i32(a,uint32(g)+8)
H=m.G0
c=H-16
m.G0=c
*_i32(a,uint32(c)+12)=0
if base.I32_popcnt(u)!=1{goto b
}
switch base.I32_ctz(u){case 0,1:goto g
case 2,3:goto h
case 4:goto i
default:}
b:d= *_i32(a,uint32(c)+12)
m.G0=c+16
W= *_i32(a,uint32(d)+4)
am=Fn37884(m,base.F64_convert_i32_s(W))
a=m.M
X= *_i32(a,uint32(g))
Y= *_i32(a,uint32(base.I32_trunc_sat_f64_s(am)<<3)+uint32(_consts[85]))
*_i32(a,uint32(b)+52)=Y
*_i32(a,uint32(b)+48)=X
Fn9927(m,2,10,0,9498129,f+-16)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(d)+8)
if aa==1{goto j
}
z= *_i32(a,uint32(d)+4)
A=1
if uint32(z-A)<=uint32(A){goto k
}
ao=Fn37884(m,base.F64_convert_i32_s(z))
a=m.M
ak= *_i32(a,uint32(base.I32_trunc_sat_f64_s(ao)<<3)+uint32(_consts[85]))
*_i32(a,uint32(b)+32)=ak
Fn9927(m,2,10,0,9476848,f+-32)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c:m.G0=b- -64
return
i:T= *(*int32)(unsafe.Add(a,_consts[86]))
U=Fn37997(m,e)
a=m.M
V=Fn9889(m,T,e,U,c+12)
a=m.M
goto b
h:Q= *(*int32)(unsafe.Add(a,_consts[87]))
R=Fn37997(m,e)
a=m.M
S=Fn9889(m,Q,e,R,c+12)
a=m.M
goto b
g:k=Fn9867(m)
a=m.M
Fn9870(m,9582906,e,k,-1)
a=m.M
I= *(*int32)(unsafe.Add(a,_consts[88]))
v= *_i32(a,uint32(I))
if v==0{goto l
}
w= *_i32(a,uint32(k)+4)
J= *_i32(a,uint32(w)+4)
K=Fn37968(m,J)
a=m.M
l=v
m:h= *_i32(a,uint32(l))
L= *_i32(a,uint32(h)+32)
if L==K{goto n
}
o:y= *_i32(a,uint32(l)+8)
if y!=0{l=y
goto m
}
n=h
d: *_i32(a,uint32(c)+12)=n
Fn9868(m,k)
a=m.M
goto b
l:n=0
goto d
n:x= *_i32(a,uint32(h)+28)
N= *_i32(a,uint32(w))
O= *_i32(a,uint32(x)+16)
P=Fn37983(m,x+20,N,O)
a=m.M
if P==0{n=h
goto d
}
goto o
a:return
j:ab= *_i32(a,uint32(d)+4)
an=Fn37884(m,base.F64_convert_i32_s(ab))
a=m.M
ac= *_i32(a,uint32(g))
ad= *_i32(a,uint32(base.I32_trunc_sat_f64_s(an)<<3)+uint32(_consts[85]))
*_i32(a,uint32(b)+4)=ad
*_i32(a,uint32(b))=ac
Fn9927(m,2,10,0,9476774,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
k:i= *_i32(a,uint32(d)+28)
j= *_i32(a,uint32(l0)+4)
if i==j{goto e
}
o= *_i32(a,uint32(i)+16)
af= *_i32(a,uint32(j)+16)
if o==af{goto p
}
q:G=20
*_i32(a,uint32(b)+20)=i+G
*_i32(a,uint32(b)+16)=j+G
Fn9927(m,2,10,0,9498068,f+-48)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto c
e:ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(l0)+8)
Fn10086(m,ah,ai,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto c
p:B=20
p=0
if o==p{t=p
goto f
}
q=i+B
r=j+B
C=o
r:D=int32(*_u8(a,uint32(q)))
E=int32(*_u8(a,uint32(r)))
if D==E{goto s
}
t=D-E
f:if t==0{goto e
}
goto q
s:s=1
F=C-s
if F!=0{q=q+s
r=r+s
C=F
goto r
}
t=p
goto f
}
func Fn10325(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,g,i,t,u,h,j,k,v,l,w,e,b,x int32
var f,c,y,z,n,o,p,A,d,B int32
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
g= *_i32(a,uint32(l0))
if g==0{goto e
}
i= *_i32(a,uint32(l1)+4)
if i!=0{goto f
}
h=0
j= *_i32(a,uint32(l1))
if j==h{goto g
}
k=m.T0[j].(func(*base.Module,int32)int32)(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
if k!= -1{e=k
b=h
goto b
}
l=0
Fn13876(m,l,8505793,l)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
d= -1
a:B=m.G0
m.G0=B+32
return d
d:base.Wasm_trap_unreachable()
for{}
b:x= *_i32(a,uint32(l1)+8)
switch x-5{case 0,2,3,4,5,6,7,8,9,10,11,12:goto h
case 1:goto i
case 13:goto j
default:}
*_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=base.I64_extend_i32_s(e)
d=0
goto a
e:e=0
b=0
goto b
f:t=m.T0[i].(func(*base.Module,int32)int32)(m,g)
a=m.M
u=m.ExcPending
if u==0{e=0
b=t
goto b
}
c:return 0
g:e=0
b=h
goto b
k: *_i32(a,uint32(l2)+8)=6
A= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(l2))=A
d=0
goto a
h:base.Wasm_trap_unreachable()
for{}
j:if e!=0{goto l
}
p=2
m: *_i32(a,uint32(l2)+8)=p
d=0
goto a
i:if b==0{goto k
}
f=Fn37997(m,b)
a=m.M
c=Fn11476(m,f,1,24)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if c==0{goto n
}
*_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
n=c+20
if f!=0{goto o
}
p: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=c
o=0
*_u8(a,uint32(f+n))=uint8(o)
d=o
goto a
n: *_i32(a,uint32(l2)+8)=6
z= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(l2))=z
d=0
goto a
o:base.MemoryCopy(m,n,b,f)
goto p
l:p=3
goto m
}
func Fn10388(m*base.Module,l0 int32){b:=m.M
var k,l,n,a,o,p,c,d,e,f,q,r,s,g,h,i int32
var j,t,u,v,w,x,y int32
_,_=q,t
k=m.G0
l=m.G4
if k-l<65536{goto b
}
n=m.G0
a=n-240
m.G0=a
Fn9005(m)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+96))=9256242
*(*int32)(unsafe.Add(b,uint32(a)+100))=9066992
Fn9007(m,2,a+96)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[89]))
d=base.I32_div_s(c,int32(10000))
*(*int32)(unsafe.Add(b,uint32(a)+80))=d
e=d*-10000+c
f=base.I32_div_s(e,int32(100))
*(*int32)(unsafe.Add(b,uint32(a)+84))=f
*(*int32)(unsafe.Add(b,uint32(a)+88))=f*-100+e
q=Fn11088(m,a+112,128,9095149,a+80)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+64))=8743209
*(*int32)(unsafe.Add(b,uint32(a)+68))=a+112
Fn9007(m,2,a- -64)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
g= *(*int32)(unsafe.Add(b,_consts[90]))
h=base.I32_div_s(g,int32(10000))
*(*int32)(unsafe.Add(b,uint32(a)+48))=h
i=h*-10000+g
j=base.I32_div_s(i,int32(100))
*(*int32)(unsafe.Add(b,uint32(a)+52))=j
*(*int32)(unsafe.Add(b,uint32(a)+56))=j*-100+i
t=Fn11088(m,a+112,128,9095149,a+48)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+32))=8743331
*(*int32)(unsafe.Add(b,uint32(a)+36))=a+112
Fn9007(m,2,a+32)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=9191658
*(*int32)(unsafe.Add(b,uint32(a)+20))=9066992
Fn9007(m,2,a+16)
b=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9387296
*(*int32)(unsafe.Add(b,uint32(a)))=8743192
Fn9007(m,2,a)
b=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn9008(m)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
m.G0=a+240
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn10725(m*base.Module,l0 int32)int32{a:=m.M
var e,o,p,q,b,c,r,s,t,u,v,w,i,x,j,y int32
var z,A,B,d,k,C,D,E,l,f,F,g,G,h,H,I int32
var J,K,L,n,N int32
var O,P int64
_=I
e=0
o=m.G0
p=m.G4
if o-p<65536{goto g
}
q=m.G0
m.G0=q-32
if l0==0{d=e
goto a
}
b= *_i32(a,uint32(l0))
if b==0{d=e
goto a
}
c= *_i32(a,uint32(b))
if c==0{d=e
goto a
}
r= *_i32(a,uint32(b)+28)
if r==0{d=e
goto a
}
s= *_i32(a,uint32(b)+32)
if s==0{goto c
}
t= *_i32(a,uint32(b)+24)
if t!=3{goto c
}
u=int32(*_u8(a,uint32(b)+653))
v= *_i32(a,uint32(c)+704)
w= *_i32(a,uint32(v))
i=m.T0[w].(func(*base.Module,int32)int32)(m,c+700)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if u==0{goto h
}
if i==1{goto f
}
c:j= *_i32(a,uint32(c)+136)
y= *(*int32)(unsafe.Add(a,_consts[91]))
z= *_i32(a,uint32(j)+556)
A= *_i32(a,uint32(z)+4)
m.T0[A].(func(*base.Module,int32,int32,int32,int32))(m,j,2014,9431854,y)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
d=0
a:n=d
i:N=m.G0
m.G0=N+32
return n
g:base.Wasm_trap_unreachable()
for{}
f:k= *_i32(a,uint32(b)+88)
C= *_i32(a,uint32(k)+556)
D= *_i32(a,uint32(C))
m.T0[D].(func(*base.Module,int32))(m,k)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
l=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if l!=1{goto d
}
f= *(*int32)(unsafe.Add(a,_consts[93]))
if f==0{goto d
}
F= *_i32(a,uint32(f))
if F==29{goto d
}
O= *_i64(a,uint32(f)+240)
*_i64(a,uint32(f)+240)=O+1
d:if l==0{goto e
}
g= *_i32(a,uint32(c)+788)
if g==0{goto e
}
G= *_i32(a,uint32(g))
if G==29{goto e
}
P= *_i64(a,uint32(g)+240)
*_i64(a,uint32(g)+240)=P+1
e:h= *_i32(a,uint32(b)+28)
H= *_i32(a,uint32(h)+40)
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,h,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K=int32(*_u8(a,uint32(b)+653))
if K==1{goto j
}
k: *_i32(a,uint32(b)+24)=4
n=h
goto i
b:return 0
h:if i!=4{goto c
}
goto f
j:L= *_i32(a,uint32(h)+28)
*_i32(a,uint32(L))=8292
goto k
}
func Fn10937(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var y,d,z,A,B,p,e,q,c,C,r,s,h,i,f,t int32
var u,D,v,w,j,x,k,l,E,n int32
var g,b,o int64
y=m.G0
d=y-16
m.G0=d
if l1==0{goto g
}
z= *_i32(a,uint32(l0))
g=Fn13420(m,l1,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if 99<g{b=g
goto b
}
if g== -1{b=g
goto b
}
Fn13870(m,2,9425730,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h:n= -1
c:m.G0=d+16
return n
b:p=0
e= *(*int32)(unsafe.Add(a,_consts[94]))
q= -1
if base.B2i32(b!= -1)&base.B2i32(b<=99)!=0{l=q
goto d
}
c= *_i32(a,uint32(e)+148)
C= *_i32(a,uint32(e)+140)
if uint32(c)<uint32(C){l=q
goto d
}
*_i64(a,uint32(e)+160)=b
if b!= -1{o=b
goto e
}
if uint32(c)<1073741825{o=200
goto e
}
r=1073741824
if r<c{goto i
}
s=c+r
j:k=s
f: *_i32(a,uint32(e)+152)=k
l=0
d:if l5==8{n=p
goto c
}
if l!= -1{n=p
goto c
}
*_i64(a,uint32(d))=b
Fn13870(m,2,9011820,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto h
g:b= -1
goto b
a:return 0
e:h=base.I32_div_u_s(c,int32(100))
if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(h)*(o&4294967295))>>32))!=0{k=2147483647
goto f
}
i=base.I32_wrap_i64(o)
f=100
t=base.I32_div_u_s(i,f)
u=c-h*f
D=base.I32_div_u_s((i-t*f)*u&65535,f)
v=t*u+D
w=v+i*h
if uint32(w)<uint32(v){goto k
}
j=w
l:if 2147483647<=uint32(j){goto m
}
x=j
n:k=x
goto f
i:s=2147483647
goto j
k:j= -1
goto l
m:x=2147483647
goto n
}
func Fn11006(m*base.Module,l0 int32){a:=m.M
var p,c,q,g,h,i,r,d,e,j,s,b,t,u,v,w int32
var x,y,z,A,k,B,C,D,E,F,G,H,I,J,K,L int32
var l,N,O,P,Q,R,S,T,U,V,W,X,f,n,o,Y int32
_,_,_,_,_,_,_,_,_,_=x,z,C,E,H,K,O,Q,T,W
p=m.G0
c=p-16
m.G0=c
if l0!=0{goto e
}
g=0
f:h= *(*int32)(unsafe.Add(a,_consts[64]))
i= *_i32(a,uint32(h)+20)
if i==0{goto b
}
r= *_i32(a,uint32(h)+16)
d=r
e=1
j=i<<5
g:s=int32(*_u8(a,uint32(d+8)))
if s==0{f=e
goto c
}
b= *_i32(a,uint32(d))
t= *_i32(a,uint32(b)+32)
if t!=g{f=e
goto c
}
if e&1!=0{goto h
}
i:w= *(*int32)(unsafe.Add(a,_consts[95]))
if w==0{goto j
}
l= *_i32(a,uint32(b))
N= *_i32(a,uint32(l)+16)
O=Fn10962(m,l+20,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn10962(m,9611024,4)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn9932(m,b,2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn10962(m,9611024,4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn9932(m,b,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn10962(m,9843598,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d:f=0
c:n=32
o=j-n
if o!=0{d=d+n
e=f
j=o
goto g
}
if f&1!=0{goto b
}
Fn9008(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:m.G0=c+16
return
e:q= *_i32(a,uint32(l0)+84)
g=q
goto f
h:Fn9005(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+8)=8885576
*_i32(a,uint32(c)+4)=8885589
*_i32(a,uint32(c))=8875179
Fn9006(m,3,c)
a=m.M
v=m.ExcPending
if v==0{goto i
}
a:return
j:x=Fn10962(m,9337670,4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn10962(m,9358268,14)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k= *_i32(a,uint32(b))
B= *_i32(a,uint32(k)+16)
C=Fn10962(m,k+20,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn10962(m,9358068,19)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn9932(m,b,2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn10962(m,9358068,19)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn9932(m,b,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn10962(m,9782698,11)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
goto d
}
func Fn11485(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,c,b,d,q,D,E,r,F,s,G,t,u,f,H,v int32
var j,g,I,k,h,l,n,e,J,w,K,L,N,x,O,P int32
var Q,R,o,y,S,T,U,V,z,p,W,X int32
var i,Y,Z,A,B int64
_=T
C=m.G0
c=C-32
m.G0=c
b= *(*int32)(unsafe.Add(a,_consts[94]))
if l0!=0{goto h
}
k=0
h=0
i:if uint32(l1)<=uint32(h){goto b
}
l= *_i32(a,uint32(b)+148)
n= *_i32(a,uint32(b)+140)
e=l1-h
if base.B2i32(uint32(n)<=uint32(l))&base.B2i32(uint32(e)<=uint32(l-n))!=0{goto d
}
J= *_i32(a,uint32(b)+152)
w=int32(*_u8(a,uint32(b)+172))
if base.B2i32(uint32(J-n)<uint32(e))&base.B2i32(w&1==0)!=0{goto j
}
K= *(*int32)(unsafe.Add(a,_consts[96]))
if K!=0{goto k
}
*_i32(a,uint32(c)+4)=e
*_i32(a,uint32(c))=l
Fn11419(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=int32(*_u8(a,uint32(b)+172))
x=N
l:if x==0{goto d
}
p=0
e:m.G0=c+32
return p
m:Fn11422(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:Fn11421(m,b,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:if k!=0{goto n
}
o:o=Fn38025(m,l0,l1)
a=m.M
if o!=0{goto p
}
y=l1
q:if y!=0{goto m
}
*_i32(a,uint32(c)+24)=4
*_i64(a,uint32(c)+16)=base.I64_extend_i32_u(l1)
S= *_i32(a,uint32(b)+236)
T=Fn13300(m,S,base.I64_extend_i32_u(int32(uint32(o)>>3)),c+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+8)
z=V+(l1-h)
*_i32(a,uint32(b)+140)=z
*_i32(a,uint32(b)+8)=z
p=o
goto e
h:d= *_i32(a,uint32(b)+236)
i=base.I64_extend_i32_u(int32(uint32(l0)>>3))
q=0
D=int32(*_u8(a,uint32(d)+8))
if D&4!=0{goto r
}
s= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(d)+12)
t= *_i32(a,uint32(s+(G|base.I32_wrap_i64(i))<<2))
if t== -1{j=q
goto c
}
u=t
s:f=u+s
Z= *_i64(a,uint32(f)+16)
if Z!=i{goto f
}
H= *_i32(a,uint32(f)+24)
if H!=0{goto f
}
g=f
g:I= *_i32(a,uint32(g))
k=g
h=I
goto i
c:g=j
goto g
r:Y=int64(*_u32(a,uint32(d)+20))
if uint64(i)<uint64(Y){goto t
}
u:g=0
goto g
t:E= *_i32(a,uint32(d)+16)
r=E+base.I32_wrap_i64(i)<<4
F=int32(*_u8(a,uint32(r)+8))
if F!=0{j=r
goto c
}
goto u
v:j=q
goto c
f:v= *_i32(a,uint32(f)+12)
if v!= -1{u=v
goto s
}
goto v
d:A= *_i64(a,uint32(b)+248)
if A==0{goto b
}
B=A-1
*_i64(a,uint32(b)+248)=B
if B!=0{goto b
}
O=Fn11420(m,b,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!= -1{goto b
}
p=0
goto e
k:x=w
goto l
a:return 0
n:Q= *_i32(a,uint32(b)+236)
Fn13308(m,Q,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto o
p:y=0
goto q
}
func Fn11522(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,b,h,p,F,i,G,q,H,I,J,K,j,k,r,L int32
var e,N,f,l,n,O,s,P,Q,R,S,g,T,U,o,V int32
var c,t,u,d,W,v,w,x,y,z,X,A,Y,B,Z,C int32
var aa,D,ab,ac int32
var ad int64
E=m.G0
b=E-32
m.G0=b
h= *(*int32)(unsafe.Add(a,_consts[71]))
p= *_i32(a,uint32(h)+12)
F=int32(*_u8(a,uint32(p)))
if F!=1{goto g
}
k=p
h:r= *_i32(a,uint32(k)+20)
L= *_i32(a,uint32(k)+28)
e=Fn12010(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f=0
l= *(*int32)(unsafe.Add(a,_consts[71]))
if l==f{c=f
goto b
}
n= *_i32(a,uint32(l)+12)
O=int32(*_u8(a,uint32(n)))
if O==1{g=n
goto e
}
s= *_i32(a,uint32(l))
P=int32(*_u8(a,uint32(s)+24))
if P&252!=204{g=n
goto e
}
Q= *(*int32)(unsafe.Add(a,_consts[72]))
R= *_i32(a,uint32(s)+16)
S= *_i32(a,uint32(Q+R<<2))
g=S
e:if l1==0{c=f
goto b
}
if g==0{c=f
goto b
}
T= *_i32(a,uint32(g)+20)
if uint32(T)<uint32(l1){c=f
goto b
}
U= *_i32(a,uint32(g)+28)
o=20
V= *_i32(a,uint32(U+l1*o-o))
c=V+o
b:t=l1-1
if uint32(t)<uint32(r){goto i
}
u=r
j:ad= *_i64(a,uint32(L+u*20)+4)
*_i64(a,uint32(b)+24)=ad
d=Fn11835(m,b+24)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if c!=0{goto k
}
v=9844351
l: *_i32(a,uint32(b+16))=v
w=20
if d!=0{goto m
}
x=l0
n: *_i32(a,uint32(b+w))=x
if c!=0{goto o
}
y=9844351
p: *_i32(a,uint32(b)+12)=y
if c!=0{goto q
}
z=9844351
r: *_i32(a,uint32(b)+8)=z
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=e
Fn13870(m,8192,9042400,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
A= *_i32(a,uint32(e)+4)
if A&64!=0{goto d
}
Y= *_i32(a,uint32(e))
B=Y-1
*_i32(a,uint32(e))=B
if B!=0{goto d
}
if A&128!=0{goto s
}
Fn11415(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d:if d==0{goto c
}
C= *_i32(a,uint32(d)+4)
if C&64!=0{goto c
}
aa= *_i32(a,uint32(d))
D=aa-1
*_i32(a,uint32(d))=D
if D!=0{goto c
}
if C&128!=0{goto t
}
Fn11415(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c:ac= *(*int32)(unsafe.Add(a,_consts[2]))
m.G0=b+32
return base.B2i32(ac==0)
g:i= *_i32(a,uint32(h)+12)
G=int32(*_u8(a,uint32(i)))
if G==1{j=i
goto f
}
q= *_i32(a,uint32(h))
H=int32(*_u8(a,uint32(q)+24))
if H&252!=204{j=i
goto f
}
I= *(*int32)(unsafe.Add(a,_consts[72]))
J= *_i32(a,uint32(q)+16)
K= *_i32(a,uint32(I+J<<2))
j=K
f:k=j
goto h
a:return 0
i:u=t
goto j
k:v=9560404
goto l
m:x=d+w
goto n
o:y=c
goto p
q:z=9582593
goto r
s:Fn38023(m,e)
a=m.M
goto d
t:Fn38023(m,d)
a=m.M
goto c
}
func Fn11648(m*base.Module,l0 int32)int32{a:=m.M
var j,d,g,e,h,i,f,b,k,c,l int32
var n int64
j= *(*int32)(unsafe.Add(a,_consts[83]))
d= *(*int32)(unsafe.Add(a,_consts[97]))
g= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(d))
if 24<=uint32(g-e){goto a
}
h=40
i=g-d
if uint32(i)<=uint32(h){goto b
}
f=i
c:b=Fn11462(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
*_i32(a,uint32(b)+8)=d
*(*int32)(unsafe.Add(a,_consts[97]))=b
*_i32(a,uint32(b)+4)=b+f
*_i32(a,uint32(b))=b+40
c=b+16
e: *_i32(a,uint32(c))=64
n= *_i64(a,uint32(l0))
l= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c)+20)=j
*_i32(a,uint32(c)+16)=l
*_i64(a,uint32(c)+8)=n
return c
a: *_i32(a,uint32(d))=e+24
c=e
goto e
b:f=h
goto c
d:return 0
}
func Fn11701(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,C,b,g,D,k,h,l,n,o,E,F,c,p,i,q int32
var r,s,G,t,u,v,w,x,y,H,I,d,J,z,e,j int32
var K,L,N,O,P,Q,R,A,B,S,T,U,V,W int32
f=0
C=m.G0
b=C-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
if 3<=uint32(g){goto f
}
k=1
if g==0{goto g
}
h=l0+48
l=int32(*_u8(a,uint32(l0)+56))
if l!=6{goto h
}
F= *_i32(a,uint32(h))
c=F
d:p=0
if g!=2{d=p
goto b
}
i=l0- -64
q=int32(*_u8(a,uint32(l0)+72))
if q==6{goto i
}
if q==1{d=p
goto b
}
r=2
s=Fn11520(m,i,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if s!=0{d=s
goto b
}
t=i
u=r
j:v=5
w=t
x=u
y=9
k:Fn11503(m,y,x,0,v,w)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e:m.G0=b+16
return
c: *_i32(a,uint32(b)+8)=j
K= *(*int32)(unsafe.Add(a,_consts[98]))
L= *_i32(a,uint32(l0)+16)
N= *(*int32)(unsafe.Add(a,_consts[99]))
O= *_i32(a,uint32(N)+112)
Fn11630(m,K,L,O,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[2]))
if Q!=0{goto e
}
if e!=0{goto l
}
B=1
m: *_i32(a,uint32(b)+8)=B
S= *(*int32)(unsafe.Add(a,_consts[98]))
T= *_i32(a,uint32(l0)+16)
U= *(*int32)(unsafe.Add(a,_consts[99]))
V= *_i32(a,uint32(U)+340)
Fn11630(m,S,T,V,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto e
b:if c==0{e=d
j=k
goto c
}
*_i32(a,uint32(b))=c
J=int32(*_u8(a,uint32(c)+4))
if J&64!=0{goto n
}
z=262
o:e=d
j=z
goto c
i:I= *_i32(a,uint32(i))
d=I
goto b
f:Fn11502(m,0,2)
a=m.M
D=m.ExcPending
if D==0{v=0
w=f
x=f
y=1
goto k
}
a:return
g:e=0
j=k
goto c
h:n=1
if l==n{c=f
goto d
}
o=Fn11520(m,h,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if o!=0{c=o
goto d
}
t=h
u=n
goto j
n:z=6
goto o
l: *_i32(a,uint32(b))=e
R=int32(*_u8(a,uint32(e)+4))
if R&64!=0{goto p
}
A=262
q:B=A
goto m
p:A=6
goto q
}
func Fn11770(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,h,q,c,r,s,d,i,t,u,e,j,k,v int32
var w,x,f,y,l,z,A,B,C,n,D,g,E int32
_=A
o=m.G0
b=o-80
m.G0=b
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=0
if p!=1{goto e
}
s=int32(*_u8(a,uint32(l0)+56))
if s==1{goto f
}
i=l0+48
t=Fn11608(m,i,b+32,b+12,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto c
}
e= *_i32(a,uint32(b)+8)
if e!=0{goto g
}
j=9
h:if e!=0{goto i
}
k=13
j:Fn11503(m,j,1,e,k,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+80
return
e:h=1
Fn11502(m,h,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
r=m.ExcPending
if r==0{goto b
}
a:return
c:Fn11603(m,b+12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
if x==0{goto d
}
f= *(*int32)(unsafe.Add(a,_consts[101]))
y= *(*int32)(unsafe.Add(a,_consts[102]))
l= *(*int32)(unsafe.Add(a,_consts[100]))
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l1)+4)=y
*_i32(a,uint32(l1))=f
if l&65280==0{goto d
}
z= *_i32(a,uint32(f))
*_i32(a,uint32(f))=z+1
d:A=Fn13753(m,28089696,28089648)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+32)
if C==0{goto k
}
n= *_i32(a,uint32(b)+48)
*(*int32)(unsafe.Add(a,_consts[100]))=n
D= *_i32(a,uint32(b)+44)
*(*int32)(unsafe.Add(a,_consts[102]))=D
g= *_i32(a,uint32(b)+40)
*(*int32)(unsafe.Add(a,_consts[101]))=g
if n&65280==0{goto b
}
E= *_i32(a,uint32(g))
*_i32(a,uint32(g))=E+1
goto b
f:d=0
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+32)=d
*_i32(a,uint32(b)+8)=d
goto c
g:j=11
goto h
i:k=0
goto j
k: *(*int32)(unsafe.Add(a,_consts[100]))=0
goto b
}
func Fn11796(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,C,d,D,c,b,E,F,G,H,e,I,q,J,j,k int32
var r,s,t,f,u,g,v,K,l,L,N,O,w,x,P,Q int32
var h,R,i,y,z,A,S,T,B,U,V,W,n,o,X int32
p= *_i32(a,uint32(l0)+28)
if p&-2!=2{goto e
}
c=l0+48
b= *(*int32)(unsafe.Add(a,_consts[103]))
E=int32(*_u8(a,uint32(l0)+56))
if E==8{goto f
}
l=b
g:if l==0{goto h
}
N= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,N+20,0,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
e:Fn11502(m,2,3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
D=m.ExcPending
if D==0{return
}
a:return
b:w=l0- -64
x=int32(*_u8(a,uint32(l0)+72))
if x!=8{goto i
}
Q= *_i32(a,uint32(w))
h=Q
j:if p==2{goto k
}
i=l0+80
y=0
z=int32(*_u8(a,uint32(l0)+88))
if z!=8{goto l
}
W= *_i32(a,uint32(i))
n=W
o=y
d:Fn11797(m,l1,c,h,n,o)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return
f:F= *(*int32)(unsafe.Add(a,_consts[99]))
G= *_i32(a,uint32(F)+84)
if b==0{goto b
}
H= *_i32(a,uint32(c))
e= *_i32(a,uint32(H)+16)
if e==b{goto b
}
I=int32(*_u8(a,uint32(b)+16))
if I&1!=0{goto m
}
t=e
n:f= *_i32(a,uint32(t)+8)
u=base.B2i32(f==b)
if f==b{g=u
goto c
}
if f!=0{t=f
goto n
}
g=u
c:v=g
o:if v!=0{goto b
}
K= *(*int32)(unsafe.Add(a,_consts[103]))
l=K
goto g
m:q= *_i32(a,uint32(e)+312)
if q==0{goto p
}
J= *_i32(a,uint32(e)+328)
j=J
k=q-1
q:r= *_i32(a,uint32(j))
s=base.B2i32(r==b)
if r==b{g=s
goto c
}
if k!=0{j=j+4
k=k-1
goto q
}
g=s
goto c
p:v=0
goto o
h:Fn11503(m,9,1,0,18,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
i:if x==1{h=0
goto j
}
Fn11503(m,9,2,0,19,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return
k:Fn11797(m,l1,c,h,0,G)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
l:A=0
switch z-1{case 0:n=A
o=y
goto d
default:case 5:goto r
}
B=Fn11520(m,i,3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if B!=0{n=A
o=B
goto d
}
Fn11503(m,9,3,0,35,i)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return
r:S= *_i32(a,uint32(i))
Fn11797(m,l1,c,h,0,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
}
func Fn12197(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,h,i,t,u,v,w,d,b,e,x,j,y,k,z int32
var A,B,C,l,D,n,E,F,o,p,G,H,I,q,r,J int32
var s,K,L,f int32
_,_=E,H
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
g=l0+c
h=int32(*_u8(a,uint32(g)+8))
i= *_i32(a,uint32(l1)+8)
t=int32(*_u8(a,uint32(i)+8))
if h!=t{goto f
}
if uint32(h)<4{goto g
}
u=Fn13691(m,g,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l1)+4)
d=w
b=u
b:e=l0+d
x=int32(*_u8(a,uint32(e)+9))
if x==0{goto c
}
j= *_i32(a,uint32(e))
y= *_i32(a,uint32(j))
k=y-1
*_i32(a,uint32(j))=k
if k!=0{goto c
}
z= *_i32(a,uint32(e))
Fn13802(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c:B= *(*int32)(unsafe.Add(a,_consts[2]))
if B!=0{goto h
}
l=int32(*_u8(a,uint32(l1)+27))
if l!=18{goto i
}
if b!=0{goto j
}
E=27830836
F= *(*int32)(unsafe.Add(a,_consts[104]))
o=F-1
*(*int32)(unsafe.Add(a,_consts[104]))=o
p= *_i32(a,uint32(l1)+36)
if o==0{goto k
}
l:G=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if G==1{s=p
goto d
}
f=p
e:return f
f:d=c
b=0
goto b
g:d=c
b=1
goto b
a:return 0
h:C= *_i32(a,uint32(l0))
return C
d:K=Fn12112(m,l0,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=K
goto e
m:if b==0{goto n
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[104]))
q=I-1
*(*int32)(unsafe.Add(a,_consts[104]))=q
r= *_i32(a,uint32(l1)+36)
if q==0{goto o
}
p:J=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if J!=1{f=r
goto e
}
s=r
goto d
i:if l==34{goto m
}
D= *_i32(a,uint32(l1)+12)
if b!=0{goto q
}
n=2
r: *_i32(a,uint32(l0+D)+8)=n
return l1+28
q:n=3
goto r
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
n:return l1+56
o: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn12217(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,z,c,o,p,q,A,d,e,B,C,f,D,r,g,h int32
var i,s,t,u,j,v,k,E,F,G,H,I,J,w,x,K int32
var L,N,y int32
var O,P,Q,R int64
var S,T,U,V,l,n float64
_=I
b= *_i32(a,uint32(l1)+8)
z= *_i32(a,uint32(l1)+4)
c=l0+z
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto h
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto i
}
P= *_i64(a,uint32(c))
Q= *_i64(a,uint32(b))
if P!=Q{goto a
}
b:return l1+56
f:return y
a:I=27830836
J= *(*int32)(unsafe.Add(a,_consts[104]))
w=J-1
*(*int32)(unsafe.Add(a,_consts[104]))=w
x= *_i32(a,uint32(l1)+36)
if w==0{goto j
}
k:K=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if K!=1{y=x
goto f
}
L=Fn12112(m,l0,x)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
return L
l:G=Fn13716(m,d,e)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
if G!=0{goto b
}
goto a
c:E=Fn12209(m,l0,l1,c,b)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
y=E
goto f
m:A=int32(*_u8(a,uint32(b)+8))
if A!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto b
}
B=int32(*_i8(a,uint32(d)+20))
if B<=57{goto n
}
o:f= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(e)+16)
if f!=D{goto a
}
r=20
g=0
if f==g{k=g
goto g
}
h=d+r
i=e+r
s=f
p:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto q
}
k=t-u
g:if k==0{goto b
}
goto a
e:if base.F64_eq(n,l)!=0{goto b
}
goto a
r:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto s
}
U= *_f64(a,uint32(c))
V= *_f64(a,uint32(b))
l=U
n=V
goto e
h:switch o-5{case 0:goto r
case 1:goto m
default:goto c
}
i:if p!=5{goto c
}
O= *_i64(a,uint32(c))
S= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(O)
n=S
goto e
s:if q!=4{goto c
}
T= *_f64(a,uint32(c))
R= *_i64(a,uint32(b))
l=T
n=base.F64_convert_i64_s(R)
goto e
n:C=int32(*_i8(a,uint32(e)+20))
if C<58{goto l
}
goto o
q:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto p
}
k=g
goto g
d:return 0
j: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
}
func Fn12218(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,z,c,o,p,q,A,d,e,B,C,f,D,r,g,h int32
var i,s,t,u,j,v,k,E,F,G,H,I,J,w,x,K int32
var L,N,y int32
var O,P,Q,R int64
var S,T,U,V,l,n float64
_=I
b= *_i32(a,uint32(l1)+8)
z= *_i32(a,uint32(l1)+4)
c=l0+z
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto h
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto i
}
P= *_i64(a,uint32(c))
Q= *_i64(a,uint32(b))
if P!=Q{goto a
}
b:I=27830836
J= *(*int32)(unsafe.Add(a,_consts[104]))
w=J-1
*(*int32)(unsafe.Add(a,_consts[104]))=w
x= *_i32(a,uint32(l1)+36)
if w==0{goto j
}
k:K=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if K!=1{y=x
goto f
}
L=Fn12112(m,l0,x)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
return L
f:return y
c:G=Fn12209(m,l0,l1,c,b)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
y=G
goto f
a:return l1+56
l:A=int32(*_u8(a,uint32(b)+8))
if A!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto b
}
B=int32(*_i8(a,uint32(d)+20))
if B<=57{goto m
}
n:f= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(e)+16)
if f!=D{goto a
}
r=20
g=0
if f==g{k=g
goto g
}
h=d+r
i=e+r
s=f
o:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto p
}
k=t-u
g:if k==0{goto b
}
goto a
e:if base.F64_eq(n,l)!=0{goto b
}
goto a
q:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto r
}
U= *_f64(a,uint32(c))
V= *_f64(a,uint32(b))
l=U
n=V
goto e
h:switch o-5{case 0:goto q
case 1:goto l
default:goto c
}
i:if p!=5{goto c
}
O= *_i64(a,uint32(c))
S= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(O)
n=S
goto e
r:if q!=4{goto c
}
T= *_f64(a,uint32(c))
R= *_i64(a,uint32(b))
l=T
n=base.F64_convert_i64_s(R)
goto e
s:E=Fn13716(m,d,e)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if E!=0{goto b
}
goto a
m:C=int32(*_i8(a,uint32(e)+20))
if C<58{goto s
}
goto n
p:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto o
}
k=g
goto g
d:return 0
j: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
}
func Fn12223(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,b,A,c,o,p,q,B,d,e,C,D,f,E,r,g int32
var h,i,s,t,u,j,v,k,F,G,H,I,J,K,w,x int32
var L,N,O,y int32
var P,Q,R,S int64
var T,U,V,W,l,n float64
_=J
z= *_i32(a,uint32(l1)+8)
b=l0+z
A= *_i32(a,uint32(l1)+4)
c=l0+A
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto h
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto i
}
Q= *_i64(a,uint32(c))
R= *_i64(a,uint32(b))
if Q!=R{goto a
}
b:return l1+56
f:return y
a:J=27830836
K= *(*int32)(unsafe.Add(a,_consts[104]))
w=K-1
*(*int32)(unsafe.Add(a,_consts[104]))=w
x= *_i32(a,uint32(l1)+36)
if w==0{goto j
}
k:L=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if L!=1{y=x
goto f
}
N=Fn12112(m,l0,x)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
return N
l:H=Fn13716(m,d,e)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
if H!=0{goto b
}
goto a
c:F=Fn12209(m,l0,l1,c,b)
a=m.M
G=m.ExcPending
if G!=0{goto d
}
y=F
goto f
m:B=int32(*_u8(a,uint32(b)+8))
if B!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto b
}
C=int32(*_i8(a,uint32(d)+20))
if C<=57{goto n
}
o:f= *_i32(a,uint32(d)+16)
E= *_i32(a,uint32(e)+16)
if f!=E{goto a
}
r=20
g=0
if f==g{k=g
goto g
}
h=d+r
i=e+r
s=f
p:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto q
}
k=t-u
g:if k==0{goto b
}
goto a
e:if base.F64_eq(n,l)!=0{goto b
}
goto a
r:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto s
}
V= *_f64(a,uint32(c))
W= *_f64(a,uint32(b))
l=V
n=W
goto e
h:switch o-5{case 0:goto r
case 1:goto m
default:goto c
}
i:if p!=5{goto c
}
P= *_i64(a,uint32(c))
T= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(P)
n=T
goto e
s:if q!=4{goto c
}
U= *_f64(a,uint32(c))
S= *_i64(a,uint32(b))
l=U
n=base.F64_convert_i64_s(S)
goto e
n:D=int32(*_i8(a,uint32(e)+20))
if D<58{goto l
}
goto o
q:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto p
}
k=g
goto g
d:return 0
j: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
}
func Fn12224(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,b,A,c,o,p,q,B,d,e,C,D,f,E,r,g int32
var h,i,s,t,u,j,v,k,F,G,H,I,J,K,w,x int32
var L,N,O,y int32
var P,Q,R,S int64
var T,U,V,W,l,n float64
_=J
z= *_i32(a,uint32(l1)+8)
b=l0+z
A= *_i32(a,uint32(l1)+4)
c=l0+A
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto h
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto i
}
Q= *_i64(a,uint32(c))
R= *_i64(a,uint32(b))
if Q!=R{goto a
}
b:J=27830836
K= *(*int32)(unsafe.Add(a,_consts[104]))
w=K-1
*(*int32)(unsafe.Add(a,_consts[104]))=w
x= *_i32(a,uint32(l1)+36)
if w==0{goto j
}
k:L=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if L!=1{y=x
goto f
}
N=Fn12112(m,l0,x)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
return N
f:return y
c:H=Fn12209(m,l0,l1,c,b)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
y=H
goto f
a:return l1+56
l:B=int32(*_u8(a,uint32(b)+8))
if B!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto b
}
C=int32(*_i8(a,uint32(d)+20))
if C<=57{goto m
}
n:f= *_i32(a,uint32(d)+16)
E= *_i32(a,uint32(e)+16)
if f!=E{goto a
}
r=20
g=0
if f==g{k=g
goto g
}
h=d+r
i=e+r
s=f
o:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto p
}
k=t-u
g:if k==0{goto b
}
goto a
e:if base.F64_eq(n,l)!=0{goto b
}
goto a
q:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto r
}
V= *_f64(a,uint32(c))
W= *_f64(a,uint32(b))
l=V
n=W
goto e
h:switch o-5{case 0:goto q
case 1:goto l
default:goto c
}
i:if p!=5{goto c
}
P= *_i64(a,uint32(c))
T= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(P)
n=T
goto e
r:if q!=4{goto c
}
U= *_f64(a,uint32(c))
S= *_i64(a,uint32(b))
l=U
n=base.F64_convert_i64_s(S)
goto e
s:F=Fn13716(m,d,e)
a=m.M
G=m.ExcPending
if G!=0{goto d
}
if F!=0{goto b
}
goto a
m:D=int32(*_i8(a,uint32(e)+20))
if D<58{goto s
}
goto n
p:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto o
}
k=g
goto g
d:return 0
j: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
}
func Fn12234(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,z,c,o,p,q,A,d,e,B,C,f,D,r,g,h int32
var i,s,t,u,j,v,k,E,F,G,H,I,J,w,x,K int32
var L,N,y int32
var O,P,Q,R int64
var S,T,U,V,l,n float64
_=I
b= *_i32(a,uint32(l1)+8)
z= *_i32(a,uint32(l1)+4)
c=l0+z
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto h
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto i
}
P= *_i64(a,uint32(c))
Q= *_i64(a,uint32(b))
if P==Q{goto a
}
b:return l1+56
f:return y
a:I=27830836
J= *(*int32)(unsafe.Add(a,_consts[104]))
w=J-1
*(*int32)(unsafe.Add(a,_consts[104]))=w
x= *_i32(a,uint32(l1)+36)
if w==0{goto j
}
k:K=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if K!=1{y=x
goto f
}
L=Fn12112(m,l0,x)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
return L
l:G=Fn13716(m,d,e)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
if G==0{goto b
}
goto a
c:E=Fn12226(m,l0,l1,c,b)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
y=E
goto f
m:A=int32(*_u8(a,uint32(b)+8))
if A!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto a
}
B=int32(*_i8(a,uint32(d)+20))
if B<=57{goto n
}
o:f= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(e)+16)
if f!=D{goto b
}
r=20
g=0
if f==g{k=g
goto g
}
h=d+r
i=e+r
s=f
p:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto q
}
k=t-u
g:if k!=0{goto b
}
goto a
e:if base.F64_ne(n,l)!=0{goto b
}
goto a
r:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto s
}
U= *_f64(a,uint32(c))
V= *_f64(a,uint32(b))
l=U
n=V
goto e
h:switch o-5{case 0:goto r
case 1:goto m
default:goto c
}
i:if p!=5{goto c
}
O= *_i64(a,uint32(c))
S= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(O)
n=S
goto e
s:if q!=4{goto c
}
T= *_f64(a,uint32(c))
R= *_i64(a,uint32(b))
l=T
n=base.F64_convert_i64_s(R)
goto e
n:C=int32(*_i8(a,uint32(e)+20))
if C<58{goto l
}
goto o
q:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto p
}
k=g
goto g
d:return 0
j: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
}
func Fn12235(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,z,c,o,p,q,A,d,e,B,C,f,D,r,g,h int32
var i,s,t,u,j,v,k,E,F,G,H,I,J,w,x,K int32
var L,N,y int32
var O,P,Q,R int64
var S,T,U,V,l,n float64
_=I
b= *_i32(a,uint32(l1)+8)
z= *_i32(a,uint32(l1)+4)
c=l0+z
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto h
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto i
}
P= *_i64(a,uint32(c))
Q= *_i64(a,uint32(b))
if P==Q{goto a
}
b:I=27830836
J= *(*int32)(unsafe.Add(a,_consts[104]))
w=J-1
*(*int32)(unsafe.Add(a,_consts[104]))=w
x= *_i32(a,uint32(l1)+36)
if w==0{goto j
}
k:K=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if K!=1{y=x
goto f
}
L=Fn12112(m,l0,x)
a=m.M
N=m.ExcPending
if N!=0{goto d
}
return L
f:return y
c:G=Fn12226(m,l0,l1,c,b)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
y=G
goto f
a:return l1+56
l:A=int32(*_u8(a,uint32(b)+8))
if A!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto a
}
B=int32(*_i8(a,uint32(d)+20))
if B<=57{goto m
}
n:f= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(e)+16)
if f!=D{goto b
}
r=20
g=0
if f==g{k=g
goto g
}
h=d+r
i=e+r
s=f
o:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto p
}
k=t-u
g:if k!=0{goto b
}
goto a
e:if base.F64_ne(n,l)!=0{goto b
}
goto a
q:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto r
}
U= *_f64(a,uint32(c))
V= *_f64(a,uint32(b))
l=U
n=V
goto e
h:switch o-5{case 0:goto q
case 1:goto l
default:goto c
}
i:if p!=5{goto c
}
O= *_i64(a,uint32(c))
S= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(O)
n=S
goto e
r:if q!=4{goto c
}
T= *_f64(a,uint32(c))
R= *_i64(a,uint32(b))
l=T
n=base.F64_convert_i64_s(R)
goto e
s:E=Fn13716(m,d,e)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if E==0{goto b
}
goto a
m:C=int32(*_i8(a,uint32(e)+20))
if C<58{goto s
}
goto n
p:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto o
}
k=g
goto g
d:return 0
j: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
}
func Fn12240(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,b,A,c,o,p,q,B,d,e,C,D,f,E,r,g int32
var h,i,s,t,u,j,v,k,F,G,H,I,J,K,w,x int32
var L,N,O,y int32
var P,Q,R,S int64
var T,U,V,W,l,n float64
_=J
z= *_i32(a,uint32(l1)+8)
b=l0+z
A= *_i32(a,uint32(l1)+4)
c=l0+A
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto h
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto i
}
Q= *_i64(a,uint32(c))
R= *_i64(a,uint32(b))
if Q==R{goto a
}
b:return l1+56
f:return y
a:J=27830836
K= *(*int32)(unsafe.Add(a,_consts[104]))
w=K-1
*(*int32)(unsafe.Add(a,_consts[104]))=w
x= *_i32(a,uint32(l1)+36)
if w==0{goto j
}
k:L=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if L!=1{y=x
goto f
}
N=Fn12112(m,l0,x)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
return N
l:H=Fn13716(m,d,e)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
if H==0{goto b
}
goto a
c:F=Fn12226(m,l0,l1,c,b)
a=m.M
G=m.ExcPending
if G!=0{goto d
}
y=F
goto f
m:B=int32(*_u8(a,uint32(b)+8))
if B!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto a
}
C=int32(*_i8(a,uint32(d)+20))
if C<=57{goto n
}
o:f= *_i32(a,uint32(d)+16)
E= *_i32(a,uint32(e)+16)
if f!=E{goto b
}
r=20
g=0
if f==g{k=g
goto g
}
h=d+r
i=e+r
s=f
p:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto q
}
k=t-u
g:if k!=0{goto b
}
goto a
e:if base.F64_ne(n,l)!=0{goto b
}
goto a
r:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto s
}
V= *_f64(a,uint32(c))
W= *_f64(a,uint32(b))
l=V
n=W
goto e
h:switch o-5{case 0:goto r
case 1:goto m
default:goto c
}
i:if p!=5{goto c
}
P= *_i64(a,uint32(c))
T= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(P)
n=T
goto e
s:if q!=4{goto c
}
U= *_f64(a,uint32(c))
S= *_i64(a,uint32(b))
l=U
n=base.F64_convert_i64_s(S)
goto e
n:D=int32(*_i8(a,uint32(e)+20))
if D<58{goto l
}
goto o
q:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto p
}
k=g
goto g
d:return 0
j: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
}
func Fn12241(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,b,A,c,o,p,q,B,d,e,C,D,f,E,r,g int32
var h,i,s,t,u,j,v,k,F,G,H,I,J,K,w,x int32
var L,N,O,y int32
var P,Q,R,S int64
var T,U,V,W,l,n float64
_=J
z= *_i32(a,uint32(l1)+8)
b=l0+z
A= *_i32(a,uint32(l1)+4)
c=l0+A
o=int32(*_u8(a,uint32(c)+8))
if o!=4{goto h
}
p=int32(*_u8(a,uint32(b)+8))
if p!=4{goto i
}
Q= *_i64(a,uint32(c))
R= *_i64(a,uint32(b))
if Q==R{goto a
}
b:J=27830836
K= *(*int32)(unsafe.Add(a,_consts[104]))
w=K-1
*(*int32)(unsafe.Add(a,_consts[104]))=w
x= *_i32(a,uint32(l1)+36)
if w==0{goto j
}
k:L=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if L!=1{y=x
goto f
}
N=Fn12112(m,l0,x)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
return N
f:return y
c:H=Fn12226(m,l0,l1,c,b)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
y=H
goto f
a:return l1+56
l:B=int32(*_u8(a,uint32(b)+8))
if B!=6{goto c
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto a
}
C=int32(*_i8(a,uint32(d)+20))
if C<=57{goto m
}
n:f= *_i32(a,uint32(d)+16)
E= *_i32(a,uint32(e)+16)
if f!=E{goto b
}
r=20
g=0
if f==g{k=g
goto g
}
h=d+r
i=e+r
s=f
o:t=int32(*_u8(a,uint32(h)))
u=int32(*_u8(a,uint32(i)))
if t==u{goto p
}
k=t-u
g:if k!=0{goto b
}
goto a
e:if base.F64_ne(n,l)!=0{goto b
}
goto a
q:q=int32(*_u8(a,uint32(b)+8))
if q!=5{goto r
}
V= *_f64(a,uint32(c))
W= *_f64(a,uint32(b))
l=V
n=W
goto e
h:switch o-5{case 0:goto q
case 1:goto l
default:goto c
}
i:if p!=5{goto c
}
P= *_i64(a,uint32(c))
T= *_f64(a,uint32(b))
l=base.F64_convert_i64_s(P)
n=T
goto e
r:if q!=4{goto c
}
U= *_f64(a,uint32(c))
S= *_i64(a,uint32(b))
l=U
n=base.F64_convert_i64_s(S)
goto e
s:F=Fn13716(m,d,e)
a=m.M
G=m.ExcPending
if G!=0{goto d
}
if F==0{goto b
}
goto a
m:D=int32(*_i8(a,uint32(e)+20))
if D<58{goto s
}
goto n
p:j=1
v=s-j
if v!=0{h=h+j
i=i+j
s=v
goto o
}
k=g
goto g
d:return 0
j: *(*int32)(unsafe.Add(a,_consts[104]))=65536
m.Gophper.Yield(m)
a=m.M
goto k
}
func Fn12274(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,s,t,b,u,c,v,w,i,x,y,z,A,o,B int32
var d,e,C,D,f,j,E,p,F,G,q,H,I,J,g,K int32
var L,h,k,N,r,O,P int32
*_i32(a,uint32(l0))=l1
l= *_i32(a,uint32(l1)+8)
n=l0+l
s=int32(*_u8(a,uint32(n)+8))
if s==0{goto d
}
b=n
e:u= *_i32(a,uint32(l1)+4)
c=l0+u
v=int32(*_u8(a,uint32(c)+9))
if v==0{g=c
goto c
}
w=int32(*_u8(a,uint32(c)+8))
if w==10{goto f
}
d=c
g:e= *_i32(a,uint32(d))
C=int32(*_u8(a,uint32(b)+8))
if C==10{goto h
}
f=b
i:j= *_i32(a,uint32(f))
E= *_i32(a,uint32(f)+4)
p= *_i32(a,uint32(f)+8)
*_i32(a,uint32(d)+8)=p
*_i32(a,uint32(d)+4)=E
*_i32(a,uint32(d))=j
if p&65280!=0{goto j
}
k:G= *_i32(a,uint32(e))
q=G-1
*_i32(a,uint32(e))=q
if q==0{goto l
}
I= *_i32(a,uint32(e)+4)
if I&-1008!=0{goto a
}
Fn13207(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
a:P= *_i32(a,uint32(l0))
return P+28
d:Fn12090(m,l,l0)
a=m.M
t=m.ExcPending
if t==0{b=28089048
goto e
}
b:return 0
c:K=int32(*_u8(a,uint32(b)+8))
if K==10{goto m
}
h=b
n:k= *_i32(a,uint32(h))
N= *_i32(a,uint32(h)+4)
r= *_i32(a,uint32(h)+8)
*_i32(a,uint32(g)+8)=r
*_i32(a,uint32(g)+4)=N
*_i32(a,uint32(g))=k
if r&65280==0{goto a
}
O= *_i32(a,uint32(k))
*_i32(a,uint32(k))=O+1
goto a
f:i= *_i32(a,uint32(c))
x= *_i32(a,uint32(i)+24)
if x!=0{goto o
}
o=i+8
B=int32(*_u8(a,uint32(i)+17))
if B==0{g=o
goto c
}
d=o
goto g
o:y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(y)+4)
Fn12093(m,c,b,8,int32(uint32(z)>>31))
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
h:D= *_i32(a,uint32(b))
f=D+8
goto i
j:F= *_i32(a,uint32(j))
*_i32(a,uint32(j))=F+1
goto k
l:Fn13802(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto a
m:L= *_i32(a,uint32(b))
h=L+8
goto n
}
func Fn12340(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,y,k,z,d,l,n,A,e,o,f,p,B,C int32
var b,D,E,F,G,c,H,g,I,J,h,q,K,L,i,N int32
var r,O,s,P,Q,R,j,S,t,T,u,U,V,W,X int32
_=F
v=m.G0
w=m.G4
if v-w<65536{goto f
}
x=m.G0
m.G0=x-32
*_i32(a,uint32(l0))=l1
y= *_i32(a,uint32(l1)+8)
k=y+l0
z= *_i32(a,uint32(l1)+4)
d=l0+z
l=int32(*_u8(a,uint32(d)+8))
if l==12{goto g
}
e=d
o=l
h:if o&255!=10{b=e
goto b
}
f= *_i32(a,uint32(e))
p=f+8
B= *_i32(a,uint32(f)+24)
if B==0{b=p
goto b
}
Fn12339(m,f,k,l1,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=p
i:H=int32(*_u8(a,uint32(l1)+27))
if H==0{goto c
}
g= *_i32(a,uint32(c))
I= *_i32(a,uint32(c)+4)
J= *_i32(a,uint32(l1)+12)
h=l0+J
q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(h)+8)=q
*_i32(a,uint32(h)+4)=I
*_i32(a,uint32(h))=g
if q&65280==0{goto c
}
K= *_i32(a,uint32(g))
*_i32(a,uint32(g))=K+1
c:L= *_i32(a,uint32(l1)+8)
i=l0+L
N=int32(*_u8(a,uint32(i)+9))
if N==0{goto d
}
r= *_i32(a,uint32(i))
O= *_i32(a,uint32(r))
s=O-1
*_i32(a,uint32(r))=s
if s!=0{goto d
}
P= *_i32(a,uint32(i))
Fn13802(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d:R= *_i32(a,uint32(l1)+4)
j=l0+R
S=int32(*_u8(a,uint32(j)+9))
if S==0{goto e
}
t= *_i32(a,uint32(j))
T= *_i32(a,uint32(t))
u=T-1
*_i32(a,uint32(t))=u
if u!=0{goto e
}
U= *_i32(a,uint32(j))
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e:W= *_i32(a,uint32(l0))
X=m.G0
m.G0=X+32
return W+28
f:base.Wasm_trap_unreachable()
for{}
b:D= *_i32(a,uint32(l1)+16)
E= *_i32(a,uint32(D<<2)+uint32(_consts[106]))
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,b,b,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=b
goto i
g:n= *_i32(a,uint32(d))
A=int32(*_u8(a,uint32(n)+8))
e=n
o=A
goto h
a:return 0
}
func Fn12414(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,e,k,l,w,b,n,x,o,y,f,z,A,d,B,g int32
var C,c,h,D,E,i,p,F,G,H,I,J,j,K,q,L int32
var r,N,O,P int32
var Q,s,t,u int64
v= *_i32(a,uint32(l1)+4)
e=l0+v
k=int32(*_u8(a,uint32(e)+8))
if k==12{goto c
}
b=e
n=k
d:if n==4{goto e
}
y= *_i32(a,uint32(l1)+4)
f=l0+y
z=int32(*_u8(a,uint32(f)+8))
if z==12{goto f
}
d=f
g: *_i32(a,uint32(l0))=l1
B=int32(*_u8(a,uint32(d)+8))
if B==10{goto h
}
c=d
i:h= *_i32(a,uint32(c))
D= *_i32(a,uint32(c)+4)
E= *_i32(a,uint32(l1)+12)
i=l0+E
p= *_i32(a,uint32(c)+8)
*_i32(a,uint32(i)+8)=p
*_i32(a,uint32(i)+4)=D
*_i32(a,uint32(i))=h
if p&65280!=0{goto j
}
k:Fn13702(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l:J= *_i32(a,uint32(l1)+4)
j=l0+J
K=int32(*_u8(a,uint32(j)+9))
if K==0{goto b
}
q= *_i32(a,uint32(j))
L= *_i32(a,uint32(q))
r=L-1
*_i32(a,uint32(q))=r
if r!=0{goto b
}
N= *_i32(a,uint32(j))
Fn13802(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:P= *_i32(a,uint32(l0))
return P+28
c:l= *_i32(a,uint32(e))
w=int32(*_u8(a,uint32(l)+8))
b=l
n=w
goto d
e:Q= *_i64(a,uint32(b))
x= *_i32(a,uint32(l1)+12)
o=l0+x
*_i32(a,uint32(o)+8)=4
*_i64(a,uint32(o))=Q
s= *_i64(a,uint32(b))
t=s+1
if t<s{goto m
}
u=t
n: *_i64(a,uint32(b))=u
return l1+28
m: *_i32(a,uint32(b)+8)=5
u=4890909195324358656
goto n
f:A= *_i32(a,uint32(f))
d=A
goto g
o:H= *_i32(a,uint32(l1)+12)
Fn13169(m,g,l0+H,l1,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto l
h:g= *_i32(a,uint32(d))
C= *_i32(a,uint32(g)+24)
if C!=0{goto o
}
c=g+8
goto i
j:F= *_i32(a,uint32(h))
*_i32(a,uint32(h))=F+1
goto k
a:return 0
}
func Fn12811(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,c,d,s,t,u,g,v,w,x,y,z,h,A,B,e int32
var C,i,D,j,E,F,k,G,H,I,l,n,J,o,p,K int32
var L,N,q,b,O,P,Q,f int32
var R,S int64
r=m.G0
c=r-32
m.G0=c
d= *_i32(a,uint32(l1)+4)
s=int32(*_u8(a,uint32(d)+8))
if s==6{goto e
}
*_i32(a,uint32(l0))=l1
v= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(v)+4)
if 0<=w{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[2]))
if I==0{goto h
}
i:P= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+P)+8)=0
c:Q= *_i32(a,uint32(l0))
f=Q+28
d:m.G0=c+32
return f
e:t= *_i32(a,uint32(d))
R=int64(*_u32(a,uint32(t)+16))
u= *_i32(a,uint32(l1)+12)
g=l0+u
*_i32(a,uint32(g)+8)=4
*_i64(a,uint32(g))=R
f=l1+28
goto d
f:x=int32(*_u8(a,uint32(d)+8))
if x==1{goto j
}
e= *_i32(a,uint32(d))
C= *_i32(a,uint32(d)+4)
i= *_i32(a,uint32(d)+8)
*_i32(a,uint32(c)+24)=i
*_i32(a,uint32(c)+20)=C
*_i32(a,uint32(c)+16)=e
if i&65280!=0{goto k
}
l:j=Fn11521(m,c+16,1)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if j!=0{goto m
}
Fn13803(m,c+16)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto g
j:Fn13870(m,8192,9043864,0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
z= *_i32(a,uint32(l1)+12)
h=l0+z
*_i32(a,uint32(h)+8)=4
*_i64(a,uint32(h))=0
A= *(*int32)(unsafe.Add(a,_consts[2]))
if A==0{goto c
}
B= *_i32(a,uint32(l0))
f=B
goto d
b:return 0
k:D= *_i32(a,uint32(e))
*_i32(a,uint32(e))=D+1
goto l
m:S=int64(*_u32(a,uint32(j)+16))
F= *_i32(a,uint32(l1)+12)
k=l0+F
*_i32(a,uint32(k)+8)=4
*_i64(a,uint32(k))=S
Fn13803(m,c+16)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto c
h:l=int32(*_u8(a,uint32(d)+8))
if l==10{goto n
}
o=d
p=l
o:switch p&255-2{case 0:goto p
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
default:q=8793884
}
E:b=q
a: *_i32(a,uint32(c))=b
Fn13878(m,8756592,c)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto i
C:q=8787396
goto E
q:b=8879606
goto a
p:b=8905609
goto a
x:base.Wasm_trap_unreachable()
for{}
D:b=8524527
goto a
B:b=9023364
goto a
A:b=9017202
goto a
u:b=8423666
goto a
z:b=8952703
goto a
y:b=8952984
goto a
w:b=8987399
goto a
t:b=8850815
goto a
s:b=8524692
goto a
r:b=8482294
goto a
v:K= *_i32(a,uint32(o))
L= *_i32(a,uint32(K)+16)
N= *_i32(a,uint32(L)+4)
b=N+20
goto a
n:n= *_i32(a,uint32(d))
J=int32(*_u8(a,uint32(n)+16))
o=n+8
p=J
goto o
}
func Fn12850(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,b,j,k,l,n,u,v,o,e,f,w,g,x int32
var y,z,c,h,A,B,d,C,D,E,F,i,G,H,p,I int32
var J,K,L,q,N,O int32
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
b=t-16
m.G0=b
*_i32(a,uint32(l0))=l1
j=0
*_i32(a,uint32(b)+8)=j
*_i64(a,uint32(b))=0
k= *_i32(a,uint32(l1)+8)
l=l0+k
n=int32(*_u8(a,uint32(l)+8))
if n==j{goto f
}
o=n
e=l
g:f= *_i32(a,uint32(l0)+16)
if o&255==6{goto h
}
g=Fn13649(m,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g!=0{c=g
h=g
goto d
}
y=int32(*_u8(a,uint32(l1)+27))
if y&6==0{goto b
}
z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+z)+8)=0
b:O= *_i32(a,uint32(l0))
m.G0=b+16
return O+28
e:base.Wasm_trap_unreachable()
for{}
f:Fn12090(m,k,l0)
a=m.M
u=m.ExcPending
if u==0{v=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
o=v
e=28089048
goto g
}
a:return 0
d:A= *_i32(a,uint32(f)+20)
B= *_i32(a,uint32(A)+36)
d=m.T0[B].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,h,2,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if d!=0{goto i
}
Fn12845(m,f,h,b,l1,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:if c==0{goto b
}
K=int32(*_u8(a,uint32(c)+4))
if K&64!=0{goto b
}
L= *_i32(a,uint32(c))
q=L-1
*_i32(a,uint32(c))=q
if q!=0{goto b
}
Fn11415(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
h:w= *_i32(a,uint32(e))
c=0
h=w
goto d
i:D=int32(*_u8(a,uint32(d)+8))
if D==15{goto j
}
i= *_i32(a,uint32(b)+8)
if i==0{goto k
}
H= *_i32(a,uint32(i)+28)
if H&33554431!=0{goto l
}
p=0
m:Fn12419(m,d,p,l1,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
j:E=int32(*_u8(a,uint32(l1)+27))
if E==0{goto c
}
F= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+F)+8)=1
goto c
k:Fn12419(m,d,0,l1,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
l:p=i
goto m
}
func Fn13742(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,t,u,b,h,d,i,v,w,x,j,e,c,k,y,z int32
var A,B,C,D,E,F,G,H,I,J,l,n,f,o,g,K int32
var p,L,N,q,r,O,P int32
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
m.G0=u-32
b= *_i32(a,uint32(l0))
if b<=0{goto b
}
h=b&3
if h==0{goto e
}
d=b<<2-4
i=h
f:v= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(v+d))
m.T0[l1].(func(*base.Module,int32))(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=i-1
if j!=0{d=d-4
i=j
goto f
}
e=b& -4
g:if uint32(b)<4{goto b
}
c=e<<2-8
k=e+4
h:y= *_i32(a,uint32(l0)+8)
z= *_i32(a,uint32(y+c+4))
m.T0[l1].(func(*base.Module,int32))(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+8)
C= *_i32(a,uint32(B+c))
m.T0[l1].(func(*base.Module,int32))(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+8)
F= *_i32(a,uint32(E+c-4))
m.T0[l1].(func(*base.Module,int32))(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(H+c-8))
m.T0[l1].(func(*base.Module,int32))(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
l=4
n=k-l
if l<n{c=c-16
k=n
goto h
}
b:if l2==0{goto c
}
f= *_i32(a,uint32(l0))
if f<=0{goto c
}
o=f+1
g=f<<2-4
i:K= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(K+g))
L=int32(*_u8(a,uint32(l0)+16))
if L==1{goto j
}
Fn11415(m,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
k:q=1
r=o-q
if uint32(q)<uint32(r){o=r
g=g-4
goto i
}
c: *_i32(a,uint32(l0))=0
O= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+12)=O
P=m.G0
m.G0=P+32
return
d:base.Wasm_trap_unreachable()
for{}
e:e=b
goto g
a:return
j:Fn38023(m,p)
a=m.M
goto k
}
func Fn13909(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,i,j,k,l,c,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,d,A,B,C,D,E,F,G,H,I int32
var J,K,e,L,N,O,P,Q int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+8)=9844351
i= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=27831568
l= *(*int32)(unsafe.Add(a,_consts[109]))
c=Fn37997(m,l)
a=m.M
*_i32(a,uint32(b)+12)=c
n= *(*int32)(unsafe.Add(a,_consts[110]))
o=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,5,9285385,k,c,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto d
}
e:s= *_i32(a,uint32(b)+12)
t= *(*int32)(unsafe.Add(a,_consts[110]))
u=m.T0[t].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,5,9300243,27831568,s,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto f
}
g:y=27831572
z= *(*int32)(unsafe.Add(a,_consts[111]))
d=Fn37997(m,z)
a=m.M
*_i32(a,uint32(b)+12)=d
A= *(*int32)(unsafe.Add(a,_consts[110]))
B=m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,5,9301389,y,d,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto h
}
i:F= *_i32(a,uint32(b)+12)
G= *(*int32)(unsafe.Add(a,_consts[110]))
H=m.T0[G].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,5,9315847,27831572,F,b+12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto j
}
k:e=0
*_i32(a,uint32(b)+12)=e
L= *(*int32)(unsafe.Add(a,_consts[110]))
N=m.T0[L].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,5,9186843,b+8,e,b+12)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto l
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:q= *(*int32)(unsafe.Add(a,_consts[109]))
Fn11034(m,9285385,q,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto e
f:w= *(*int32)(unsafe.Add(a,_consts[109]))
Fn11034(m,9300243,w,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto g
h:D= *(*int32)(unsafe.Add(a,_consts[111]))
Fn11034(m,9301389,D,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto i
j:J= *(*int32)(unsafe.Add(a,_consts[111]))
Fn11034(m,9315847,J,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto k
l:P= *_i32(a,uint32(b)+8)
Fn11034(m,9186843,P,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
goto b
}
func Fn13924(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,r,s,b,e,g,t,c,u,v,h,f,i,d,j,k int32
var l,w,x,y,z,A,n,B,C,D,E,F,G,H,o,I int32
var p,J,K,L,N,O,P,Q,R,S,T int32
_=w
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
b=s-32
m.G0=b
e= *_i32(a,uint32(l3)+8)
if e!=0{goto e
}
f:m.G0=b+32
return 0
d:base.Wasm_trap_unreachable()
for{}
e:g= *_i32(a,uint32(l2))
t= *_i32(a,uint32(e)+16)
c=Fn11472(m,e+20,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l3)+8)
h= *_i32(a,uint32(v)+16)
if h!=0{goto g
}
h: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=9237363
w=Fn13850(m,b+20,0,8607055,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn37990(m,c,9296028)
a=m.M
if y!=0{goto i
}
j:A= *_i32(a,uint32(l0))
n=A+20
*_i32(a,uint32(b)+28)=n
B=Fn37997(m,n)
a=m.M
C= *(*int32)(unsafe.Add(a,_consts[110]))
D=m.T0[C].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,5,c,b+28,B,b+24)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto b
}
F= *_i32(a,uint32(b)+28)
G= *_i32(a,uint32(b)+24)
Fn11036(m,c,F,G,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:o= *_i32(a,uint32(b)+20)
I= *_i32(a,uint32(l0))
p=I+20
*_i32(a,uint32(b)+28)=p
J=Fn37997(m,p)
a=m.M
K= *(*int32)(unsafe.Add(a,_consts[110]))
L=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,5,o,b+28,J,b+24)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto k
}
c:Fn11415(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+20)
Fn11415(m,S)
a=m.M
T=m.ExcPending
if T==0{goto f
}
a:return 0
g:f=0
l:i=f+c
d=int32(*_u8(a,uint32(i)))
if d!=45{goto m
}
k=95
n: *_u8(a,uint32(i))=uint8(k)
l=f+1
if uint32(l)<uint32(h){f=l
goto l
}
goto h
m:if uint32(d-97)<26{goto o
}
j=d
p:k=j
goto n
o:j=d&95
goto p
i:z=Fn37990(m,c,9273616)
a=m.M
if z!=0{goto b
}
goto j
k:O= *_i32(a,uint32(b)+28)
P= *_i32(a,uint32(b)+24)
Fn11036(m,o,O,P,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
goto c
}
func Fn13963(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,b,w,x,n,k,o,d,y,z,p,g,A,q,r,c int32
var f,s,B,t,C,D,h,e,E,l,F,u,i,v int32
j= *_i32(a,uint32(l0)+40)
b= *_i32(a,uint32(l0)+36)
if b!=0{goto b
}
c=j
c:f=l0+44
s=c-f
if l1!=0{goto d
}
h=s
e:e=0
f: *(*int32)(unsafe.Add(a,_consts[3]))=0
E= *_i32(a,uint32(l0)+8)
l=Fn14037(m,E,e+f,h-e)
a=m.M
F=m.ExcPending
if F!=0{goto g
}
if 0<l{goto h
}
u= *(*int32)(unsafe.Add(a,_consts[3]))
if u==27{i=e
goto a
}
if u!=0{goto i
}
i=e
a:if i!=h{e=i
goto f
}
*_i32(a,uint32(l0)+40)=f
return 1
b:w=0
*_u8(a,uint32(b)+7)=uint8(w)
x=1
*_u8(a,uint32(b))=uint8(x)
n= *_i32(a,uint32(l0)+12)
*_u8(a,uint32(b)+3)=uint8(n)
k=8
o=b+k
d=j-o
*_u8(a,uint32(b)+5)=uint8(d)
y=int32(uint32(n)>>(uint(k)%32))
*_u8(a,uint32(b)+2)=uint8(y)
z=int32(uint32(d)>>(uint(k)%32))
*_u8(a,uint32(b)+4)=uint8(z)
p=(d+7)& -8
g=p-d
*_u8(a,uint32(b)+6)=uint8(g)
if p!=d{goto j
}
q=j
k: *_i32(a,uint32(l0)+36)=0
r=q+g
*_i32(a,uint32(l0)+40)=r
c=r
goto c
j:if g!=0{goto l
}
m:A= *_i32(a,uint32(l0)+40)
q=A
goto k
l:base.MemoryFill(m,d+o,int32(0),g)
goto m
d:B=769
*_u16(a,uint32(c))=uint16(B)
t= *_i32(a,uint32(l0)+12)
*_u8(a,uint32(c)+3)=uint8(t)
*_i64(a,uint32(c)+4)=2048
C=0
*_u8(a,uint32(c)+12)=uint8(C)
D=int32(uint32(t)>>8)
*_u8(a,uint32(c)+2)=uint8(D)
h=s+16
goto e
i:if h==l{goto n
}
v=0
*_i32(a,uint32(l0)+16)=v
*_i32(a,uint32(l0)+40)=f
return v
g:return 0
h:i=e+l
goto a
n: *_i32(a,uint32(l0)+40)=f
return 1
}
func Fn14300(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,y,j,b,z,c,A,B,k,C,D,E,d,l,h,F int32
var e,G,H,n,I,J,K,L,o,p,q,r,s,N,O,t int32
var f,u,v,w,i,x int32
var P,Q int64
g=0
y=m.G0
j=16
b=y-j
m.G0=b
z= *_i32(a,uint32(l1)+32)
c=Fn11492(m,z+1,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(c))=B
k= *_i32(a,uint32(l1)+8)
C=int32(*_u8(a,uint32(k)))
if C!=0{goto b
}
c:E= *_i32(a,uint32(l1)+32)
if E!=0{goto d
}
r=g
e:s= *_i32(a,uint32(l1)+12)
N=int32(*_u8(a,uint32(s)))
O= *_i32(a,uint32(l1)+4)
t=0
*_i32(a,uint32(l0)+24)=t
f= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+12)=r
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0))=O
if N!=0{goto f
}
u=t
g: *_i32(a,uint32(l0)+28)=u
v=f&2
if v!=0{goto h
}
w=10101
i: *_i32(a,uint32(l0)+4)=w
i=4
if f&i!=0{goto j
}
x=1
k: *_i64(a,uint32(l0)+16)=base.I64_extend_i32_u(f<<8&2048|(f<<(uint(i)%32)&16|x|v<<5))
m.G0=b+16
return
a:return
b:Fn14291(m,b+8,k,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
P= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+4)=P
goto c
d:d=0
l=g
l:h=d+c
F= *_i32(a,uint32(l1)+36)
e=F+d
G= *_i32(a,uint32(e))
*_i32(a,uint32(h+16))=G
H= *_i32(a,uint32(e+4))
n=e+12
I= *_i32(a,uint32(n))
Fn14291(m,b+8,H,I<<25&167772160)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Q= *_i64(a,uint32(b)+8)
*_i64(a,uint32(h+20))=Q
K=int32(*_u8(a,uint32(n)))
if K&16!=0{goto m
}
o=g
n: *_i32(a,uint32(h+28))=o
p=l+1
q= *_i32(a,uint32(l1)+32)
if uint32(p)<uint32(q){d=d+16
l=p
goto l
}
r=q
goto e
m:L= *_i32(a,uint32(e+8))
o=L
goto n
f:u=s
goto g
h:w=0
goto i
j:x=i
goto k
}
func Fn14379(m*base.Module,l0 int32){a:=m.M
var j,k,l,n,N,b,O,o,f,P,d,p,q,r,Q,R int32
var g,s,t,u,v,w,x,y,e,z,S,A,B,C,D,E int32
var h,F,G,H,I,J,i,K int32
var c,L int64
j= *_i32(a,uint32(l0)+28)
if j!=0{goto d
}
e: *_i32(a,uint32(l0)+36)=0
*_i64(a,uint32(l0)+28)=0
k= *_i32(a,uint32(l0)+44)
if k!=0{goto f
}
g: *_i32(a,uint32(l0)+52)=0
*_i64(a,uint32(l0)+44)=0
l= *_i32(a,uint32(l0)+84)
if l!=0{goto h
}
i: *_i32(a,uint32(l0)+92)=0
*_i64(a,uint32(l0)+84)=0
n= *_i32(a,uint32(l0)+108)
N= *_i32(a,uint32(l0)+112)
if n!=N{goto j
}
k:A=l0+100
B= *_i32(a,uint32(l0)+100)
if B!=0{goto l
}
m:L=0
*_i64(a,uint32(A)+8)=L
*_i64(a,uint32(A))=L
C= *_i32(a,uint32(l0)+116)
if C!=0{goto n
}
o: *_i32(a,uint32(l0)+124)=0
*_i64(a,uint32(l0)+116)=0
D= *_i32(a,uint32(l0)+128)
E= *_i32(a,uint32(l0)+136)
if D!=E{goto p
}
i=D
q:if i!=0{goto r
}
s: *_i32(a,uint32(l0)+136)=0
*_i64(a,uint32(l0)+128)=0
K= *_i32(a,uint32(l0)+252)
if K!=0{goto t
}
u:base.MemoryFill(m,l0,int32(0),int32(264))
return
d:Fn38023(m,j)
a=m.M
goto e
f:Fn38023(m,k)
a=m.M
goto g
h:Fn38023(m,l)
a=m.M
goto i
j:b=n
v: *_i32(a,uint32(l0)+108)=b+56
O= *_i32(a,uint32(b))
switch O-3{case 0:goto w
default:case 2:goto x
case 3:goto y
case 4:goto z
case 6:goto A
}
a:c=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
z= *_i32(a,uint32(l0)+108)
S= *_i32(a,uint32(l0)+112)
if z!=S{b=z
goto v
}
goto k
b:Fn38023(m,e)
a=m.M
goto a
c:y= *_i32(a,uint32(b)+8)
if y==0{goto a
}
e=y
goto b
A:x= *_i32(a,uint32(b)+4)
if x==0{goto c
}
Fn38023(m,x)
a=m.M
goto c
z:w= *_i32(a,uint32(b)+4)
if w==0{goto c
}
Fn38023(m,w)
a=m.M
goto c
y:t= *_i32(a,uint32(b)+4)
if t!=0{goto B
}
C:u= *_i32(a,uint32(b)+8)
if u!=0{goto D
}
E:v= *_i32(a,uint32(b)+12)
if v!=0{e=v
goto b
}
goto a
x:s= *_i32(a,uint32(b)+4)
if s!=0{e=s
goto b
}
goto a
w:o= *_i32(a,uint32(b)+4)
if o!=0{goto F
}
G:f= *_i32(a,uint32(b)+8)
P= *_i32(a,uint32(b)+12)
if f!=P{goto H
}
g=f
I:if g!=0{e=g
goto b
}
goto a
F:Fn38023(m,o)
a=m.M
goto G
H:d=f
J:p= *_i32(a,uint32(d))
if p!=0{goto K
}
L:q= *_i32(a,uint32(d+4))
if q!=0{goto M
}
N:r=d+8
Q= *_i32(a,uint32(b)+12)
if r!=Q{d=r
goto J
}
R= *_i32(a,uint32(b)+8)
g=R
goto I
K:Fn38023(m,p)
a=m.M
goto L
M:Fn38023(m,q)
a=m.M
goto N
B:Fn38023(m,t)
a=m.M
goto C
D:Fn38023(m,u)
a=m.M
goto E
l:Fn38023(m,B)
a=m.M
goto m
n:Fn38023(m,C)
a=m.M
goto o
p:h=E
O:F=h-8
*_i32(a,uint32(l0)+136)=F
G= *_i32(a,uint32(h-4))
H= *_i32(a,uint32(F))
if H!=0{goto P
}
Q:if G!=0{goto R
}
S:I= *_i32(a,uint32(l0)+128)
J= *_i32(a,uint32(l0)+136)
if I!=J{h=J
goto O
}
i=I
goto q
P:Fn38023(m,H)
a=m.M
goto Q
R:Fn38023(m,G)
a=m.M
goto S
r:Fn38023(m,i)
a=m.M
goto s
t:Fn38023(m,K)
a=m.M
goto u
}
func Fn14995(m*base.Module,l0 int32)int32{a:=m.M
var v,w,x,c,y,f,d,z,e,n,A,B,C,D,g,h int32
var o,E,F,G,H,i,j,p,I,J,K,L,k,l,q,N int32
var O,P,Q,r,s,R,S,t,u,b,T int32
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
m.G0=x-32
c= -2
if l0==0{b=c
goto a
}
y= *_i32(a,uint32(l0)+32)
if y==0{b=c
goto a
}
f= *_i32(a,uint32(l0)+36)
if f==0{b=c
goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{b=c
goto a
}
z= *_i32(a,uint32(d))
if z!=l0{b=c
goto a
}
e= *_i32(a,uint32(d)+4)
switch e-57{case 0,12,16,34,46,56:goto c
case 1,2,3,4,5,6,7,8,9,10,11,13,14,15,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,35,36,37,38,39,40,41,42,43,44,45,47,48,49,50,51,52,53,54,55:b=c
goto a
default:}
if e==666{goto c
}
if e!=42{b=c
goto a
}
c:n= *_i32(a,uint32(d)+8)
if n!=0{goto e
}
g=d
h=f
f:o= *_i32(a,uint32(g)+68)
if o!=0{goto g
}
i=g
j=h
h:p= *_i32(a,uint32(i)+64)
if p!=0{goto i
}
k=i
l=j
j:q= *_i32(a,uint32(k)+56)
if q!=0{goto k
}
r=k
s=l
l:R= *_i32(a,uint32(l0)+40)
m.T0[s].(func(*base.Module,int32,int32))(m,R,r)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
t=0
*_i32(a,uint32(l0)+28)=t
if e==113{goto m
}
u=t
n:b=u
a:T=m.G0
m.G0=T+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:A= *_i32(a,uint32(l0)+40)
m.T0[f].(func(*base.Module,int32,int32))(m,A,n)
a=m.M
B=m.ExcPending
if B==0{C= *_i32(a,uint32(l0)+36)
D= *_i32(a,uint32(l0)+28)
g=D
h=C
goto f
}
b:return 0
g:E= *_i32(a,uint32(l0)+40)
m.T0[h].(func(*base.Module,int32,int32))(m,E,o)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G= *_i32(a,uint32(l0)+36)
H= *_i32(a,uint32(l0)+28)
i=H
j=G
goto h
i:I= *_i32(a,uint32(l0)+40)
m.T0[j].(func(*base.Module,int32,int32))(m,I,p)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K= *_i32(a,uint32(l0)+36)
L= *_i32(a,uint32(l0)+28)
k=L
l=K
goto j
k:N= *_i32(a,uint32(l0)+40)
m.T0[l].(func(*base.Module,int32,int32))(m,N,q)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(l0)+36)
Q= *_i32(a,uint32(l0)+28)
r=Q
s=P
goto l
m:u= -3
goto n
}
func Fn15024(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,d,A,g,e,b,h,i,p,q,j,r,s,t,B,u int32
var v,k,l,n,C,o,f,D,E,F,G,w,H,I,J,K int32
var x,y,c,L int32
_=J
z=m.G0
d=z-16
m.G0=d
A= *_i32(a,uint32(l1))
*_i32(a,uint32(d)+12)=A
*_i32(a,uint32(d)+8)=l3
g=d+12
e=m.G0
b=e+ -64
m.G0=b
h= -2
i=d+8
if i==0{c=h
goto a
}
if g==0{c=h
goto a
}
p=0
q= *_i32(a,uint32(i))
if base.B2i32(l2==p)&base.B2i32(q!=p)!=0{c=h
goto a
}
j= *_i32(a,uint32(g))
if j!=0{goto c
}
r=1
d:if r==0{c=h
goto a
}
s=0
*_i32(a,uint32(b)+48)=s
*_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+12)=s
*_i32(a,uint32(b)+8)=l2
t=Fn15007(m,e+-56)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if t!=0{c=t
goto a
}
*_i32(a,uint32(b)+24)=0
if l0|j!=0{goto e
}
u=e+ -4
f: *_i32(a,uint32(b)+20)=u
v=0
k=q
l=j
g:if v==0{goto h
}
n=l
i:C= *_i32(a,uint32(b)+12)
if C==0{goto j
}
o=k
k:f=Fn15008(m,e+-56,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if f==0{goto l
}
F= *_i32(a,uint32(i))
G= *_i32(a,uint32(b)+12)
w=G+o
*_i32(a,uint32(i))=F-w
H= *_i32(a,uint32(g))
I= *_i32(a,uint32(b)+24)
*_i32(a,uint32(g))=H-(I+n)
J=Fn15010(m,e+-56)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
switch f-1{case 0:c=0
goto a
case 1:goto m
default:}
if w!=0{goto n
}
x= -3
o:if f== -5{goto p
}
y=f
q:c=y
a:m.G0=b- -64
L= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l1))=L
m.G0=d+16
return c
c:r=l0
goto d
b:return 0
e:u=l0
goto f
h: *_i32(a,uint32(b)+24)=l
n=0
goto i
j: *_i32(a,uint32(b)+12)=k
o=0
goto k
l:E= *_i32(a,uint32(b)+24)
v=E
k=o
l=n
goto g
m:c= -3
goto a
n:x=f
goto o
p:y=x
goto q
}
func Fn15431(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,Q,R,S,u,B,T,g,h,i,j,U,C,c,d,b int32
var k,v,D,l,V,n,w,x,E,W,F,e,G,H,y,X int32
var I,Y,Z,aa,ab,ac,o,J,K,L,p,q,r,N,f,z int32
var A,O,s,P,ad int32
t=0
Q=m.G0
R=m.G4
if Q-R<65536{goto g
}
S=m.G0
m.G0=S-32
u=1
if l1==0{s=u
goto b
}
B=0
*_i32(a,uint32(l1))=B
if l0==B{s=u
goto b
}
T= *_i32(a,uint32(l0)+4)
if T==18{s=u
goto b
}
g=l0
h=t
i=t
j=t
h:U= *_i32(a,uint32(g)+4)
if U!=1{f=h
z=i
A=j
goto c
}
C= *_i32(a,uint32(g)+48)
if C==0{f=h
z=i
A=j
goto c
}
c=h
d=i
b=j
k=C
i:if 0<d{goto j
}
k:if d<b{goto l
}
if b<=0{goto m
}
if 536870911<uint32(b){goto n
}
H=1
y=int32(uint32(b+H)>>(uint(H)%32))+b
o:X= *(*int32)(unsafe.Add(a,_consts[112]))
I=m.T0[X].(func(*base.Module,int32,int32)int32)(m,c,y<<2+4)
a=m.M
Y=m.ExcPending
if Y!=0{goto d
}
if I!=0{o=I
J=y
goto f
}
Z= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[Z].(func(*base.Module,int32))(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto d
}
p:s= -1
b:P=s
q:ad=m.G0
m.G0=ad+32
return P
g:base.Wasm_trap_unreachable()
for{}
r: *_i32(a,uint32(l1))=f
P=base.B2i32(f==0)
goto q
c:O= *_i32(a,uint32(g)+20)
if O!=0{g=O
h=f
i=z
j=A
goto h
}
goto r
s:f=p
z=q
A=r
goto c
e:N= *_i32(a,uint32(k))
if N!=0{c=p
d=q
b=r
k=N
goto i
}
goto s
j:v=c
D=d
t:l= *_i32(a,uint32(k)+12)
V= *_i32(a,uint32(v))
n= *_i32(a,uint32(V)+12)
if l==n{p=c
q=d
r=b
goto e
}
if l==n{goto u
}
if l==0{goto v
}
if n==0{goto w
}
w=l
x=n
x:E=int32(*_u8(a,uint32(w)))
W=int32(*_u8(a,uint32(x)))
if E!=W{goto y
}
F=1
if E!=0{w=w+F
x=x+F
goto x
}
e=1
a:if e!=0{p=c
q=d
r=b
goto e
}
G=D-1
if G!=0{v=v+4
D=G
goto t
}
goto k
u:e=1
goto a
v:e=0
goto a
w:e=0
goto a
y:e=0
goto a
f:K=2
*_i32(a,uint32(o+d<<(uint(K)%32)))=k
L=d+1
*_i32(a,uint32(o+L<<(uint(K)%32)))=0
p=o
q=L
r=J
goto e
l:o=c
J=b
goto f
n:ab= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[ab].(func(*base.Module,int32))(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto d
}
goto p
m:y=10
goto o
d:return 0
}
func Fn15551(m*base.Module,l0 int32)int32{a:=m.M
var E,F,G,n,H,I,J,y,K,g,L,N,o,O,P,h int32
var Q,R,p,q,S,T,r,b,U,c,V,z,W,X,Y,s int32
var t,Z,aa,i,ab,ac,u,v,ad,ae,w,d,af,e,ag,A int32
var ah,ai,j,B,k,f,C,x,D,l,aj int32
E=m.G0
F=m.G4
if E-F<65536{goto m
}
G=m.G0
m.G0=G-32
n= -1
if l0==0{k=n
goto b
}
H= *_i32(a,uint32(l0)+28)
if H!=0{k=n
goto b
}
I= *_i32(a,uint32(l0)+20)
if I==0{goto a
}
J= *_i32(a,uint32(l0)+12)
if J==0{goto a
}
n:y=Fn15127(m,l0,0)
a=m.M
K=m.ExcPending
if K!=0{goto e
}
if y<0{k=n
goto b
}
if y!=0{goto n
}
g= *_i32(a,uint32(l0)+20)
if g==0{goto a
}
L= *_i32(a,uint32(l0)+12)
if L==0{goto a
}
N= *_i32(a,uint32(l0)+4)
if N==0{goto a
}
o=0
if g==o{h=o
goto h
}
O=int32(*_u8(a,uint32(g)+20))
if O&3!=0{h=o
goto h
}
P= *_i32(a,uint32(g)+8)
h=P
h:if uint32(h)<=2147483646{goto o
}
*_i32(a,uint32(l0)+28)=1
l= -1
f:aj=m.G0
m.G0=aj+32
return l
m:base.Wasm_trap_unreachable()
for{}
g:C= *_i32(a,uint32(l0)+24)
x=f+C
if base.B2i32(C<0)^base.B2i32(x<f)!=0{goto p
}
D=x
q: *_i32(a,uint32(l0)+24)=D
l=f
goto f
b:l=k
goto f
i:if j== -1{goto r
}
B=0-j
s: *_i32(a,uint32(l0)+28)=B
k=j
goto b
a:Y= *_i32(a,uint32(l0)+4)
if Y==0{goto t
}
s= *_i32(a,uint32(l0)+16)
t=0
if s==t{i=t
goto j
}
Z=int32(*_u8(a,uint32(s)+20))
if Z&3!=0{i=t
goto j
}
aa= *_i32(a,uint32(s)+8)
i=aa
j:if uint32(i)<=2147483646{goto u
}
*_i32(a,uint32(l0)+28)=1
l= -1
goto f
e:return 0
o:Q= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l0)+20)
q=0
if p==q{r=q
goto k
}
S=int32(*_u8(a,uint32(p)+20))
if S&3!=0{r=q
goto k
}
T= *_i32(a,uint32(p))
r=T
k:b=m.T0[Q].(func(*base.Module,int32,int32,int32)int32)(m,R,r,h)
a=m.M
U=m.ExcPending
if U!=0{goto e
}
if b<0{j=b
goto i
}
c= *_i32(a,uint32(l0)+20)
if c==0{goto c
}
if b==0{goto c
}
V= *_i32(a,uint32(c)+20)
if V&3!=0{goto c
}
z= *_i32(a,uint32(c)+8)
if uint32(z)<uint32(b){goto c
}
*_i32(a,uint32(c)+8)=z-b
W= *_i32(a,uint32(c))
*_i32(a,uint32(c))=W+b
X= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=X-b
c:f=b
goto g
t:f=0
goto g
u:ab= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l0)+16)
v=0
if u==v{w=v
goto l
}
ad=int32(*_u8(a,uint32(u)+20))
if ad&3!=0{w=v
goto l
}
ae= *_i32(a,uint32(u))
w=ae
l:d=m.T0[ab].(func(*base.Module,int32,int32,int32)int32)(m,ac,w,i)
a=m.M
af=m.ExcPending
if af!=0{goto e
}
if d<0{j=d
goto i
}
e= *_i32(a,uint32(l0)+16)
if e==0{goto d
}
if d==0{goto d
}
ag= *_i32(a,uint32(e)+20)
if ag&3!=0{goto d
}
A= *_i32(a,uint32(e)+8)
if uint32(A)<uint32(d){goto d
}
*_i32(a,uint32(e)+8)=A-d
ah= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ah+d
ai= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+12)=ai-d
d:f=d
goto g
r:B=1546
goto s
p:D=x>>31^ -2147483648
goto q
}
func Fn15638(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,v,b,w,h,i,j,x,y,k,z,c,d,A,B,C int32
var D,E,e,l,F,n,o,p,G,H,I,f,q,r,s,J int32
var t,u int32
g=0
v=m.G0
b=v-16
m.G0=b
if l1==g{goto a
}
w= *_i32(a,uint32(l0)+360)
if w&67108864!=0{goto a
}
h= *_i32(a,uint32(l0)+184)
if h==0{goto a
}
i=h
e: *_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=i
j=8
x=Fn37970(m,b+j,24064368,249,j,10394)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x==0{goto a
}
k= *_i32(a,uint32(l0)+52)
if k==0{goto c
}
z= *_i32(a,uint32(l0)+68)
if z==0{goto c
}
c= *_i32(a,uint32(l0)+448)
*_i32(a,uint32(c))=k
d= *_i32(a,uint32(l0)+36)
A= *_i32(a,uint32(d)+28)
*_i32(a,uint32(c)+16)=A
B= *_i32(a,uint32(d)+36)
C= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(d)+12)
*_i32(a,uint32(c)+12)=B+C-D
Fn15308(m,l0,c)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
e= *_i32(a,uint32(l0)+452)
if e<=0{goto c
}
l=1
*_i32(a,uint32(l0)+452)=e-l
F= *_i32(a,uint32(l0)+460)
if e!=l{goto f
}
n=0
g: *_i32(a,uint32(l0)+448)=n
c:o= *_i32(a,uint32(l0))
if o==0{goto d
}
p= *_i32(a,uint32(o)+60)
if p==0{goto d
}
G= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(l0)+184)
m.T0[p].(func(*base.Module,int32,int32))(m,G,H)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
d:f= *_i32(a,uint32(l0)+188)
if 0<f{goto h
}
i:u= *_i32(a,uint32(l0)+184)
if u!=0{i=u
goto e
}
a:m.G0=b+16
return
b:return
f:n=F+e*20-40
goto g
h:q=1
r=f-q
*_i32(a,uint32(l0)+188)=r
s= *_i32(a,uint32(l0)+196)
if f!=q{goto j
}
t=g
k: *_i32(a,uint32(l0)+184)=t
*_i32(a,uint32(s+r<<2))=0
goto i
j:J= *_i32(a,uint32(s+f<<2-8))
t=J
goto k
}
func Fn15744(m*base.Module,l0 int32){a:=m.M
var j,c,b,k,d,s,t,f,u,l,v,g,w,e,x,y int32
var z,A,h,n,B,i,C,D,E,F,G,o,p,q,H,I int32
var r int32
j= *_i32(a,uint32(l0)+88)
if 10000001<=j{goto b
}
*_i32(a,uint32(l0)+88)=j+1
c= *_i32(a,uint32(l0)+36)
b= *_i32(a,uint32(l0)+32)
if b<=c{goto c
}
g=c
d:w= *_i32(a,uint32(l0)+40)
e=w+g<<4
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(e))=x
y= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(e)+4)=y
z= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(e)+8)=z+1
A= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(A)+20)
if 0<h{goto e
}
r=g
f: *_i32(a,uint32(l0)+36)=r+1
return
b: *_i32(a,uint32(l0))= -6
return
g: *_i32(a,uint32(l0))= -5
return
h: *_i32(a,uint32(l0))= -5
return
c:if 0<b{goto i
}
d=4
j:s= *_i32(a,uint32(l0)+40)
t= *(*int32)(unsafe.Add(a,_consts[112]))
f=m.T0[t].(func(*base.Module,int32,int32)int32)(m,s,d<<4)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if f==0{goto k
}
*_i32(a,uint32(l0)+32)=d
*_i32(a,uint32(l0)+40)=f
l=(d-c)<<4
if l!=0{goto l
}
m:v= *_i32(a,uint32(l0)+36)
g=v
goto d
i:if 134217727<uint32(b){goto h
}
k=1
d=int32(uint32(b+k)>>(uint(k)%32))+b
goto j
a:return
k: *_i32(a,uint32(l0))= -5
return
l:base.MemoryFill(m,f+c<<4,int32(0),l)
goto m
e:n= *_i32(a,uint32(e)+12)
if n!=0{goto n
}
B= *(*int32)(unsafe.Add(a,_consts[114]))
i=m.T0[B].(func(*base.Module,int32)int32)(m,h<<2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+40)
E= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(D+E<<4)+12)=i
if i==0{goto g
}
F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(F)+20)
o=i
p=G
o:q=p<<2
if q!=0{goto p
}
q:I= *_i32(a,uint32(l0)+36)
r=I
goto f
n:o=n
p=h
goto o
p:H= *_i32(a,uint32(l0)+44)
base.MemoryCopy(m,o,H,q)
goto q
}
func Fn15797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,aG,c,aH,U,t,u,V,aI,W,g,X,v,w,Y int32
var aJ,Z,h,aa,x,y,ab,aK,ac,i,ad,z,A,ae,aL,af int32
var j,ag,B,C,ah,aM,ai,k,aj,D,E,ak,aN,al,l,am int32
var F,G,an,aO,ao,n,ap,H,I,aq,aP,ar,o,as,J,K int32
var at,aQ,au,p,av,L,N,aw,aR,ax,q,ay,O,P,az,aS int32
var aA,r,aB,Q,R,aC,aT,aD,s,b,aU,aV,aW,aE,aX,aY int32
var aZ,S,a0,a1,a2,T,a3,aF,d,a4 int32
e= -1
if l1==0{d=e
goto c
}
if l4==0{d=e
goto c
}
f=Fn16059(m,l1,9151943)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if f==0{d=e
goto c
}
c=Fn15876(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if c==0{d=e
goto c
}
U=8877314
if l2==U{goto q
}
if l2==0{goto r
}
t=l2
u=U
s:V=int32(*_u8(a,uint32(t)))
aI=int32(*_u8(a,uint32(u)))
if V!=aI{goto t
}
W=1
if V!=0{t=t+W
u=u+W
goto s
}
g=1
d:if g!=0{b=1000
goto a
}
X=8877219
if l2==X{goto u
}
if l2==0{goto v
}
v=l2
w=X
w:Y=int32(*_u8(a,uint32(v)))
aJ=int32(*_u8(a,uint32(w)))
if Y!=aJ{goto x
}
Z=1
if Y!=0{v=v+Z
w=w+Z
goto w
}
h=1
e:if h!=0{b=1001
goto a
}
aa=8877301
if l2==aa{goto y
}
if l2==0{goto z
}
x=l2
y=aa
A:ab=int32(*_u8(a,uint32(x)))
aK=int32(*_u8(a,uint32(y)))
if ab!=aK{goto B
}
ac=1
if ab!=0{x=x+ac
y=y+ac
goto A
}
i=1
f:if i!=0{b=1002
goto a
}
ad=8877206
if l2==ad{goto C
}
if l2==0{goto D
}
z=l2
A=ad
E:ae=int32(*_u8(a,uint32(z)))
aL=int32(*_u8(a,uint32(A)))
if ae!=aL{goto F
}
af=1
if ae!=0{z=z+af
A=A+af
goto E
}
j=1
g:if j!=0{b=1003
goto a
}
ag=8541126
if l2==ag{goto G
}
if l2==0{goto H
}
B=l2
C=ag
I:ah=int32(*_u8(a,uint32(B)))
aM=int32(*_u8(a,uint32(C)))
if ah!=aM{goto J
}
ai=1
if ah!=0{B=B+ai
C=C+ai
goto I
}
k=1
h:if k!=0{b=1004
goto a
}
aj=8541111
if l2==aj{goto K
}
if l2==0{goto L
}
D=l2
E=aj
M:ak=int32(*_u8(a,uint32(D)))
aN=int32(*_u8(a,uint32(E)))
if ak!=aN{goto N
}
al=1
if ak!=0{D=D+al
E=E+al
goto M
}
l=1
i:if l!=0{b=1005
goto a
}
am=8709646
if l2==am{goto O
}
if l2==0{goto P
}
F=l2
G=am
Q:an=int32(*_u8(a,uint32(F)))
aO=int32(*_u8(a,uint32(G)))
if an!=aO{goto R
}
ao=1
if an!=0{F=F+ao
G=G+ao
goto Q
}
n=1
j:if n!=0{b=1006
goto a
}
ap=8730891
if l2==ap{goto S
}
if l2==0{goto T
}
H=l2
I=ap
U:aq=int32(*_u8(a,uint32(H)))
aP=int32(*_u8(a,uint32(I)))
if aq!=aP{goto V
}
ar=1
if aq!=0{H=H+ar
I=I+ar
goto U
}
o=1
k:if o!=0{b=1007
goto a
}
as=8995227
if l2==as{goto W
}
if l2==0{goto X
}
J=l2
K=as
Y:at=int32(*_u8(a,uint32(J)))
aQ=int32(*_u8(a,uint32(K)))
if at!=aQ{goto Z
}
au=1
if at!=0{J=J+au
K=K+au
goto Y
}
p=1
l:if p!=0{b=1008
goto a
}
av=8826332
if l2==av{goto aa
}
if l2==0{goto ab
}
L=l2
N=av
ac:aw=int32(*_u8(a,uint32(L)))
aR=int32(*_u8(a,uint32(N)))
if aw!=aR{goto ad
}
ax=1
if aw!=0{L=L+ax
N=N+ax
goto ac
}
q=1
m:if q!=0{b=1009
goto a
}
ay=8826349
if l2==ay{goto ae
}
if l2==0{goto af
}
O=l2
P=ay
ag:az=int32(*_u8(a,uint32(O)))
aS=int32(*_u8(a,uint32(P)))
if az!=aS{goto ah
}
aA=1
if az!=0{O=O+aA
P=P+aA
goto ag
}
r=1
n:if r!=0{b=1010
goto a
}
aB=8826440
if l2==aB{goto ai
}
if l2==0{goto aj
}
Q=l2
R=aB
ak:aC=int32(*_u8(a,uint32(Q)))
aT=int32(*_u8(a,uint32(R)))
if aC!=aT{goto al
}
aD=1
if aC!=0{Q=Q+aD
R=R+aD
goto ak
}
s=1
o:if s==0{goto am
}
b=1011
a: *_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(c))=b
aU=Fn15890(m,c,f,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if aU!=0{goto an
}
if l5!=0{goto ao
}
if f==0{T= -1
goto p
}
S=0
a0= *_i32(a,uint32(f)+88)
a1=Fn16079(m,c,S,a0,l4,S,S)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
T=a1
p:Fn15878(m,c)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if T!=0{goto ap
}
aF=0
aq:d=aF
c:return d
am:Fn15878(m,c)
a=m.M
a4=m.ExcPending
if a4==0{return-1
}
b:return 0
q:g=1
goto d
r:g=0
goto d
t:g=0
goto d
u:h=1
goto e
v:h=0
goto e
x:h=0
goto e
y:i=1
goto f
z:i=0
goto f
B:i=0
goto f
C:j=1
goto g
D:j=0
goto g
F:j=0
goto g
G:k=1
goto h
H:k=0
goto h
J:k=0
goto h
K:l=1
goto i
L:l=0
goto i
N:l=0
goto i
O:n=1
goto j
P:n=0
goto j
R:n=0
goto j
S:o=1
goto k
T:o=0
goto k
V:o=0
goto k
W:p=1
goto l
X:p=0
goto l
Z:p=0
goto l
aa:q=1
goto m
ab:q=0
goto m
ad:q=0
goto m
ae:r=1
goto n
af:r=0
goto n
ah:r=0
goto n
ai:s=1
goto o
aj:s=0
goto o
al:s=0
goto o
an:Fn15878(m,c)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
return-1
ao:aE=0
aX= *_i32(a,uint32(l5))
aY=Fn16079(m,c,aE,aX,l4,l5,aE)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
T=aY
goto p
ap:aF= -1
goto aq
}
func Fn16183(m*base.Module,l0 int32,l1 int32,l2 float64,l3 int32)int32{a:=m.M
var b,w,d,x,j,e,n,y,z,k,A,B,C,D,E,F int32
var G,H,f,o,p,q,I,r,s,J,l,K,L,t,u,g int32
var N,O,P,h,v,Q,c int32
var i float64
b=0
w= *_i32(a,uint32(l1))
switch w-1{case 0,8:goto e
default:c=b
}
b:return c
e:d= *_i32(a,uint32(l1)+4)
if d==0{c=b
goto b
}
x= *_i32(a,uint32(d))
if x<=0{c=b
goto b
}
j=0
e=b
n=b
f:y= *_i32(a,uint32(d)+8)
z= *_i32(a,uint32(y+j))
k=Fn15408(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k!=0{goto g
}
*_i32(a,uint32(l0)+8)=15
g= *_i32(a,uint32(l0)+12)
if g!=0{goto h
}
c:h=e
d:v=n+1
Q= *_i32(a,uint32(d))
if v<Q{j=j+4
e=h
n=v
goto f
}
c=h
goto b
a:return 0
g:B=Fn16187(m,l0,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn16145(m,l0,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[E].(func(*base.Module,int32))(m,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn16188(m,l0,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+8)
if H!=0{c=0
goto b
}
f= *_i32(a,uint32(l0)+20)
if f<=0{goto i
}
o=1
p=f-o
*_i32(a,uint32(l0)+20)=p
q= *_i32(a,uint32(l0)+28)
if f!=o{goto j
}
r=b
k: *_i32(a,uint32(l0)+16)=r
s=q+p<<2
J= *_i32(a,uint32(s))
*_i32(a,uint32(s))=0
l=J
l:i= *_f64(a,uint32(l)+16)
K= *_i32(a,uint32(l0)+12)
Fn16146(m,K,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if base.F64_eq(i,i)!=0{goto m
}
if l3!=0{goto n
}
u=e
o:h=u
goto d
i:l=0
goto l
j:I= *_i32(a,uint32(q+f<<2-8))
r=I
goto k
m:if l3!=0{goto p
}
t=base.F64_ne(l2,i)
q:if t!=0{h=e
goto d
}
return 1
p:t=base.F64_eq(l2,i)
goto q
n:u=1
goto o
h:N= *_i32(a,uint32(g)+132)
O= *_i32(a,uint32(g)+128)
Fn15147(m,N,0,O,12,g+136)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
goto c
}
func Fn16214(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,t,b,u,v,w,x,y,z,d,A,h,B,C,i,j int32
var k,D,l,n,o,p,e,f,E,F,q,G,r,s,H,c int32
var I,J,K,L,N int32
g=0
t=m.G0
b=t-48
m.G0=b
if l0==g{goto b
}
switch l1{case 0:goto e
case 1:goto d
default:}
*_i32(a,uint32(b))=8536904
Fn16140(m,l0,12,9742251,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+48
return
d:d= *_i32(a,uint32(l0)+20)
if d<=0{goto f
}
h= *_i32(a,uint32(l0)+16)
if h==0{goto g
}
B= *_i32(a,uint32(h))
switch B-1{case 0,8:goto h
default:}
g: *_i32(a,uint32(b)+32)=8922361
Fn16140(m,l0,11,9742251,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
e:v= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(v)+4)
x=Fn16207(m,l0,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn16145(m,l0,x)
a=m.M
z=m.ExcPending
if z==0{goto d
}
a:return
f: *_i32(a,uint32(b)+16)=8648501
Fn16140(m,l0,23,9742251,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:i=1
j=d-i
*_i32(a,uint32(l0)+20)=j
k= *_i32(a,uint32(l0)+28)
if d!=i{goto i
}
l=g
j: *_i32(a,uint32(l0)+16)=l
n=k+j<<2
o= *_i32(a,uint32(n))
p=0
*_i32(a,uint32(n))=p
e=9844351
f= *_i32(a,uint32(o)+4)
if f==p{c=e
goto c
}
E= *_i32(a,uint32(f))
if E==0{c=e
goto c
}
F= *_i32(a,uint32(f)+8)
q= *_i32(a,uint32(F))
G= *_i32(a,uint32(q)+4)
r=1
if uint32(r)<uint32(G-r){c=e
goto c
}
s= *_i32(a,uint32(q)+36)
if s==0{c=e
goto c
}
H= *_i32(a,uint32(s)+8)
c=H
c:I=Fn16187(m,l0,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn16145(m,l0,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+12)
Fn16146(m,L,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
i:D= *_i32(a,uint32(k+d<<2-8))
l=D
goto j
}
func Fn16344(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,s,c,f,k,t,g,l,u,n,e,i,v,w,o,x int32
var y,z,A,b,B,C,D,j,E,F,G,H,I,p,J,K int32
var L,N,O,P,q,Q,R,S,T,U,r,V,W,X,d,Y int32
var Z int32
h=0
s=m.G0
c=s-16
m.G0=c
f= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(f)+980)
if k==h{e=h
goto c
}
t= *_i32(a,uint32(f)+976)
g=t
l=k
d:u=int32(*_u16(a,uint32(g+16)))
if l1!=u{goto e
}
e=g
c:i=0
*_i32(a,uint32(c)+12)=i
if e==i{goto f
}
y= *_i32(a,uint32(f))
z= *_i32(a,uint32(e)+8)
A= *_i32(a,uint32(f)+672)
b=Fn18620(m,y,z,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b==0{goto g
}
F=Fn18611(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<=0{goto h
}
K= *_i32(a,uint32(e)+4)
L=Fn18089(m,b,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L<=0{goto i
}
R=Fn18615(m,b,c+12)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if 0<R{d=b
goto b
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9134262,5418,8687346)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
r=0
Fn16899(m,l0,80,524294,r,r)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(c)+12)
Fn18570(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(c)+12)=0
d=b
b:Fn18622(m,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(c)+12)
m.G0=c+16
return Z
e:n=l-1
if n!=0{g=g+40
l=n
goto d
}
e=h
goto c
f:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9134262,5398,8687346)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
o=0
Fn16899(m,l0,80,786691,o,o)
a=m.M
x=m.ExcPending
if x==0{d=i
goto b
}
a:return 0
g:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9134262,5406,8687346)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=0
Fn16899(m,l0,80,524294,j,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=j
goto b
h:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9134262,5410,8687346)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
p=0
Fn16899(m,l0,80,524294,p,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=b
goto b
i:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9134262,5414,8687346)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
q=0
Fn16899(m,l0,80,524294,q,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d=b
goto b
}
func Fn16711(m*base.Module,l0 int32){a:=m.M
var l,n,o,p,q,r,s,t,u,v,d,b,f,g,w,x int32
var y,h,z,A,B,C,D,E,c,F,i,G,H,I,J,K int32
var L,N,O,e,j,P,Q,k,R int32
_,_=n,s
l= *_i32(a,uint32(l0)+36)
n=Fn17198(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+40)
Fn17223(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+44)
s=Fn17198(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+992)
Fn18829(m,u,9125522,28)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+992)=0
d= *_i32(a,uint32(l0)+988)
if d!=0{goto c
}
d: *_i32(a,uint32(l0)+988)=0
z= *_i32(a,uint32(l0)+2476)
Fn18030(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+2480)
Fn18459(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+2488)
Fn17985(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c= *_i32(a,uint32(l0)+2492)
if c!=0{goto e
}
f:I= *_i32(a,uint32(l0)+2596)
Fn18829(m,I,9125522,1413)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0)+2600)
Fn18829(m,K,9125522,1414)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+12)
if N==768{goto g
}
b:e=1048
h:j=l0+e
P= *_i32(a,uint32(j))
Fn18829(m,P,9125522,37)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(j))=0
k=e+44
if k!=2456{e=k
goto h
}
Fn18829(m,l0,9125522,1420)
a=m.M
R=m.ExcPending
if R==0{return
}
a:return
c:b=d*28+l0+32
f=d
i:g=b+20
w= *_i32(a,uint32(g))
if w!=0{goto j
}
x= *_i32(a,uint32(b))
Fn18829(m,x,9125522,136)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k: *_i32(a,uint32(b))=0
h=f-1
if h!=0{b=b-28
f=h
goto i
}
goto d
j: *_i32(a,uint32(g))=0
goto k
e:F= *_i32(a,uint32(c))
i= *_i32(a,uint32(F)+12)
if i!=0{goto l
}
m:Fn18829(m,c,9133796,61)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto f
l:m.T0[i].(func(*base.Module,int32))(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto m
g:Fn18832(m,l0+2520,64)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
goto b
}
func Fn16822(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,b,w,x,f,d,y,z,A,B,g,C,h,i,D,E int32
var j,F,k,G,l,n,o,H,c,p,I,q,r,s,J,K int32
var t,u,L,N,O,P,Q,e int32
if l2==16384{e=1
goto b
}
v= *_i32(a,uint32(l0)+2580)
if v!=0{goto f
}
k=0
G= *_i32(a,uint32(l0)+1784)
l=G+68
n=int32(uint32(l2^-1)>>7)&2
o= *_i32(a,uint32(l)+4)
if o!=0{goto g
}
h:s=0
i:if s==0{goto j
}
N= *_i32(a,uint32(l1))
O= *_i32(a,uint32(l1)+8)
P=Fn16841(m,l0,l2,18,N,O,l3,l4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{e=k
goto b
}
c:e=1
b:return e
f:b= *_i32(a,uint32(l1)+8)
w= *_i32(a,uint32(l0)+2100)
Fn18829(m,w,9121362,1831)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_u16(a,uint32(l0)+2104)=uint16(b)
f=0
*_i32(a,uint32(l0)+2100)=f
if b==f{goto c
}
d=Fn18826(m,b,9121362,1836)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+2100)=d
if d==0{goto k
}
h= *_i32(a,uint32(l1)+8)
if uint32(b)<=uint32(h){goto l
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9121362,1843,8517612)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=0
Fn16899(m,l0,80,786691,j,j)
a=m.M
F=m.ExcPending
if F==0{return 0
}
a:return 0
k:z=0
*_u16(a,uint32(l0)+2104)=uint16(z)
Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9121362,1839,8517612)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
g=0
Fn16899(m,l0,80,524303,g,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
l:i= *_i32(a,uint32(l1))
if b!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=h-b
*_i32(a,uint32(l1))=i+b
goto c
m:base.MemoryCopy(m,d,i,b)
goto n
g:H= *_i32(a,uint32(l))
c=H
p=k
o:I=int32(*_u16(a,uint32(c)))
if 18!=I{goto d
}
if n==2{goto e
}
q= *_i32(a,uint32(c+4))
if n==q{goto e
}
if q!=2{goto d
}
e:s=c
goto i
d:r=p+1
if o!=r{c=c+36
p=r
goto o
}
goto h
j:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9121362,1860,8517612)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
t=110
u=0
Fn16899(m,l0,t,t,u,u)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return 0
}
func Fn16831(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,b,o,p,q,r,e,f,s,t,g,u,h,i,j,v int32
var w,x,k,y,z,A,l,B,C,D,E,F,n,G,d int32
c= *_i32(a,uint32(l1)+8)
if l2==8192{goto d
}
if c!=0{goto e
}
C= *_i32(a,uint32(l0)+2236)
if C!=0{goto f
}
c:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9121362,2384,9143103)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n=0
Fn16899(m,l0,47,110,n,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
b:return d
d:if 4<=uint32(c){goto g
}
h:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9121362,2347,9143103)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=0
Fn16899(m,l0,50,174,g,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
i:h= *_i32(a,uint32(l0)+1896)
i=q<<16|r<<24|p<<8|o
*_i32(a,uint32(h)+756)=i
j=1
v=int32(*_u8(a,uint32(l0)+225))
if v&32==0{d=j
goto b
}
if i== -1{d=j
goto b
}
*_i32(a,uint32(h)+756)=1
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9121362,2365,9143103)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=0
Fn16899(m,l0,47,174,k,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
g:b= *_i32(a,uint32(l1))
o=int32(*_u8(a,uint32(b)+3))
p=int32(*_u8(a,uint32(b)+2))
q=int32(*_u8(a,uint32(b)+1))
r=int32(*_u8(a,uint32(b)))
e=4
f=c-e
*_i32(a,uint32(l1)+8)=f
*_i32(a,uint32(l1))=b+e
if f==0{goto i
}
goto h
a:return 0
e:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9121362,2373,9143103)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l=0
Fn16899(m,l0,50,110,l,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
j: *_i32(a,uint32(l0)+2232)=2
d=1
goto b
f:D= *_i32(a,uint32(l0)+952)
if D!=0{goto j
}
goto c
goto c
}
func Fn16858(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,b,j,k,g,l,h,v,w,n,x,d,e,o,p int32
var f,y,z,q,A,B,C,r,D,s,t,E,F,G,H,u int32
var I int32
i= *_i32(a,uint32(l1)+8)
if i==0{goto a
}
c= *_i32(a,uint32(l1))
b=int32(*_u8(a,uint32(c)))
if b!=i-1{goto a
}
j=0
*_i32(a,uint32(l1)+8)=j
k=c+1
*_i32(a,uint32(l1))=k+b
if b==j{goto a
}
if b&1==0{d=b
e=k
goto b
}
g=b-1
l=2
h=c+l
v=int32(*_u8(a,uint32(c)+1))
switch v{case 0:goto j
case 1:n=l
goto d
default:d=g
e=h
}
b:o=1
if b!=o{goto k
}
l:E=int32(*_u8(a,uint32(l0)+2224))
if E&1==0{goto e
}
F=int32(*_u8(a,uint32(l0)+2012))
if F&8==0{goto e
}
*_i32(a,uint32(l0)+2224)=1
e:return o
a:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
Fn17929(m,9123752,585,8597174)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
u=0
Fn16899(m,l0,50,110,u,u)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
return 0
d:x= *_i32(a,uint32(l0)+2224)
*_i32(a,uint32(l0)+2224)=x|n
d=g
e=h
goto b
j:w=int32(*_u8(a,uint32(l0)+2009))
if w&4==0{d=g
e=h
goto b
}
n=1
goto d
k:p=d
f=e
m:y=int32(*_u8(a,uint32(f)))
switch y{case 0:goto n
case 1:q=2
goto f
default:}
g:B=int32(*_u8(a,uint32(f+1)))
switch B{case 0:goto o
case 1:r=2
goto h
default:}
i:s=2
t=p-s
if t!=0{p=t
f=f+s
goto m
}
goto l
f:A= *_i32(a,uint32(l0)+2224)
*_i32(a,uint32(l0)+2224)=A|q
goto g
n:z=int32(*_u8(a,uint32(l0)+2009))
if z&4==0{goto g
}
q=1
goto f
h:D= *_i32(a,uint32(l0)+2224)
*_i32(a,uint32(l0)+2224)=D|r
goto i
o:C=int32(*_u8(a,uint32(l0)+2009))
if C&4==0{goto i
}
r=1
goto h
c:return 0
}
func Fn17723(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,r,b,f,o,g,s,t,c,u,v,w,p,x,y,q int32
var z,A,B,C,D,E,F,h,G,H,I,J,K,d,L,N int32
var O,P,Q,R,i,S,j,k,l,T,U,n int32
e=0
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=e
f=b+12
o=b+8
if f==0{goto b
}
g= *_i32(a,uint32(l0)+4)
if g==0{goto f
}
s= *_i32(a,uint32(g))
*_i32(a,uint32(f))=s
if o==0{goto b
}
t= *_i32(a,uint32(g)+4)
*_i32(a,uint32(o))=t
b:c=Fn17752(m,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c==0{goto g
}
y= *_i32(a,uint32(b)+12)
switch y-6{case 0:goto h
default:case 10:goto i
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9132419,805,8651075)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
i=0
Fn17930(m,16,142,i,i)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
j=i
c:k=j
l=c
d:Fn17726(m,l)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17755(m,k)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
n=0
e:m.G0=b+16
return n
f: *_i32(a,uint32(f))= -1
goto b
a:return 0
g:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9132419,777,8651075)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
p=0
Fn17930(m,16,524304,p,p)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
k=0
l=e
goto d
h:I= *_i32(a,uint32(b)+8)
J=Fn19065(m,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=Fn17634(m,l1,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if d==0{goto j
}
*_i32(a,uint32(d)+20)=1
N=Fn17742(m,c,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{j=d
goto c
}
Fn17755(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
n=c
goto e
i:q= *_i32(a,uint32(b)+8)
z= *_i32(a,uint32(q)+8)
*_i32(a,uint32(b))=z
A= *_i32(a,uint32(q))
B=Fn17702(m,b+4,b,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto k
}
Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9132419,787,8651075)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=0
Fn17930(m,16,142,h,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+4)
k=h
l=H
goto d
k:D= *_i32(a,uint32(b)+4)
n=D
goto e
j:j=0
goto c
}
func Fn17887(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,e,c,d,n,o,p,q,r,s,g,h,t,u,i int32
var v,w,f,x,y,z,A,B,j,C,D,E,F,k,G int32
var H,I,J int64
l=m.G0
b=l-32
m.G0=b
*_i32(a,uint32(b)+24)=0
*_i32(a,uint32(b)+8)=l0
e=m.G0
c=e+ -64
m.G0=c
d=b+8
n= *_i32(a,uint32(d))
o=Fn18739(m,n,11)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(d))
r=Fn18764(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
*_i32(a,uint32(c)+60)=g
if r!=0{goto c
}
h=g
d:if h==0{goto e
}
w= *(*int32)(unsafe.Add(a,_consts[115]))
*_i32(a,uint32(c)+56)=w
H= *(*int64)(unsafe.Add(a,_consts[116]))
*_i64(a,uint32(c)+48)=H
I= *(*int64)(unsafe.Add(a,_consts[117]))
*_i64(a,uint32(c)+40)=I
J= *(*int64)(unsafe.Add(a,_consts[118]))
*_i64(a,uint32(c)+32)=J
*_i32(a,uint32(d)+12)=9844351
f=0
*_i32(a,uint32(d)+8)=f
*_i32(a,uint32(d)+4)=f
x=int32(*_u8(a,uint32(d)+20))
y=x&254
*_u8(a,uint32(d)+20)=uint8(y)
*_i32(a,uint32(c)+28)=f
z= *_i32(a,uint32(d))
A=Fn18745(m,z,21,e+-36,e+-32,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(c)+60)=A
f:m.G0=c- -64
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
j= *_i32(a,uint32(b)+24)
if j!=0{goto g
}
h:D=Fn18739(m,l0,11)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn19226(m,D,11257,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k= *_i32(a,uint32(b)+24)
if k!=0{goto i
}
b:m.G0=b+32
return
a:return
c:h=o
goto d
e:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9128999,356,8831423)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
Fn17930(m,60,524550,i,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto f
g:Fn19226(m,j,11257,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto h
i:Fn19216(m,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
goto b
}
func Fn17964(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,F,e,G,H,o,p,k,q,f,I,r,J,K,L int32
var N,s,t,u,l,g,O,v,h,P,Q,R,w,x,i,y int32
var n,z,j,S,A,T,U,V,B,W,C,D,E,X,Y,Z int32
var d int32
c=0
b= *_i32(a,uint32(l0)+40)
if l0==c{goto c
}
F= *_i32(a,uint32(l0)+44)
e=F
d:if b==0{d=c
goto a
}
if e==0{d=c
goto a
}
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=G& -16
H= *_i32(a,uint32(b))
o= *_i32(a,uint32(b)+4)
p=H-o
if 0<p{goto e
}
f:if l1==0{d=c
goto a
}
if l2<=0{d=c
goto a
}
*_i32(a,uint32(b)+4)=0
u=b+32
l=l1
g=l2
g:O= *_i32(a,uint32(b)+20)
v=8192
if uint32(v)<=uint32(g){goto h
}
h=g
i:P=Fn18035(m,O,u,b,l,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P==0{goto j
}
x=0
*_i32(a,uint32(b)+4)=x
i=g-h
y= *_i32(a,uint32(b))
if x<y{goto k
}
l: *_i64(a,uint32(b))=0
if 0<i{l=l+h
g=i
goto g
}
E= *_i32(a,uint32(l0)+44)
X= *_i32(a,uint32(E)+32)
*_i32(a,uint32(l0)+32)=X
Y= *_i32(a,uint32(l0)+28)
Z= *_i32(a,uint32(E)+28)
*_i32(a,uint32(l0)+28)=Y|Z&15
d=l2
a:return d
c:e=0
goto d
e:k=p
q=o
m:f=Fn17210(m,e,q+(b+32),k)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if f<=0{goto n
}
N= *_i32(a,uint32(b)+4)
s=N+f
*_i32(a,uint32(b)+4)=s
t=k-f
if 0<t{k=t
q=s
goto m
}
goto f
b:return 0
n:r= *_i32(a,uint32(l0)+44)
J= *_i32(a,uint32(r)+32)
*_i32(a,uint32(l0)+32)=J
K= *_i32(a,uint32(l0)+28)
L= *_i32(a,uint32(r)+28)
*_i32(a,uint32(l0)+28)=K|L&15
return f
h:h=v
goto i
j:R= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=R& -16
w=0
*_i32(a,uint32(b)+16)=w
return w
k:n=y
z=0
o:j=Fn17210(m,e,z+u,n)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if j<=0{goto p
}
W= *_i32(a,uint32(b)+4)
C=W+j
*_i32(a,uint32(b)+4)=C
D=n-j
if 0<D{n=D
z=C
goto o
}
goto l
p:A= *_i32(a,uint32(l0)+44)
T= *_i32(a,uint32(A)+32)
*_i32(a,uint32(l0)+32)=T
U= *_i32(a,uint32(l0)+28)
V= *_i32(a,uint32(A)+28)
*_i32(a,uint32(l0)+28)=U|V&15
if l2==i{goto q
}
B=l2-i
r:return B
q:B=j
goto r
}
func Fn18241(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,x,b,l,n,o,y,z,A,j,p,B,k,C,D,E int32
var q,F,G,r,H,s,I,c,J,i,K,t,L,e,f,g int32
var h,N,O,u,P,Q,R,v,S,T,U,V,w int32
_=U
d=0
x=m.G0
b=x-32
m.G0=b
l=b+28
n=b+8
if l!=0{goto e
}
f:if n!=0{goto g
}
h:j=b+16
p=b+12
B= *_i32(a,uint32(b)+8)
if j==0{goto c
}
k= *_i32(a,uint32(B)+4)
if k==0{goto i
}
C= *_i32(a,uint32(k))
*_i32(a,uint32(j))=C
if p==0{goto c
}
D= *_i32(a,uint32(k)+4)
*_i32(a,uint32(p))=D
c:E= *_i32(a,uint32(b)+16)
switch E+1{case 0,6:goto j
default:e=0
f=105
g=61
h=d
case 17:goto k
}
b:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9128802,g,8983621)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
u=0
Fn17930(m,10,f,u,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17052(m,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn18226(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
w=d
l:m.G0=b+32
return w
e:o= *_i32(a,uint32(l1)+4)
y= *_i32(a,uint32(o)+8)
*_i32(a,uint32(l))=y
z= *_i32(a,uint32(o))
*_i32(a,uint32(b+20))=z
goto f
g:A= *_i32(a,uint32(l1))
*_i32(a,uint32(n))=A
goto h
i: *_i32(a,uint32(j))= -1
goto c
m:v=1
S= *_i32(a,uint32(c)+104)
*_i32(a,uint32(c)+104)=S+v
Fn17052(m,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn18579(m,l0,116,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
w=v
goto l
d:J= *_i32(a,uint32(b)+20)
i=Fn17110(m,b+28,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if i==0{goto n
}
t=Fn17003(m,i,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(c)+64)=t
if t!=0{goto m
}
e=c
f=108
g=71
h=i
goto b
j:s=Fn18225(m,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if s!=0{c=s
goto d
}
e=0
f=524298
g=57
h=d
goto b
k:q= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(q)+8)
*_i32(a,uint32(b)+24)=F
G= *_i32(a,uint32(q))
r=Fn18234(m,0,b+24,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if r!=0{c=r
goto d
}
e=0
f=104
g=51
h=d
goto b
a:return 0
n:e=c
f=104
g=66
h=d
goto b
}
func Fn18267(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,t,b,h,i,u,v,j,k,l,w,x,y,z,A,B int32
var n,C,e,o,p,d,D,E,F,q,G,H,I,J,K,L int32
var r,N,O,f,P,Q,s,R,S,T,U,V,W,g int32
_=V
c=0
t=m.G0
b=t-32
m.G0=b
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
h=b+12
i=b+8
if h!=0{goto e
}
f:if i!=0{goto g
}
h:j=b+28
k=b+16
if j!=0{goto i
}
j:if k!=0{goto k
}
l:z= *_i32(a,uint32(b)+16)
A= *_i32(a,uint32(b)+12)
B= *_i32(a,uint32(b)+8)
n=Fn17723(m,z,A,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+20)=n
if n==0{g=c
goto b
}
e=b+28
o= *_i32(a,uint32(b)+24)
p=b+20
if p==0{goto c
}
d= *_i32(a,uint32(p))
if d==0{goto c
}
D= *_i32(a,uint32(d)+8)
if D!=0{goto m
}
c:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9135555,1144,8418978)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
q=0
Fn17930(m,16,786690,q,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=0
d:if f==0{goto n
}
U= *_i32(a,uint32(b)+20)
V=Fn18579(m,l0,408,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g=1
b:m.G0=b+32
return g
e:u= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(h))=u
goto f
g:v= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(i))=v
goto h
i:l= *_i32(a,uint32(l1)+4)
w= *_i32(a,uint32(l)+8)
*_i32(a,uint32(j))=w
x= *_i32(a,uint32(l))
*_i32(a,uint32(b+24))=x
goto j
k:y= *_i32(a,uint32(l1))
*_i32(a,uint32(k))=y
goto l
a:return 0
m:H= *_i32(a,uint32(e))
I=Fn17747(m,d,H,o,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+o
f=d
goto d
}
Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9135555,1150,8418978)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
r=0
Fn17930(m,16,524304,r,r)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f=0
goto d
n:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9128758,119,8983590)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
s=0
Fn17930(m,16,142,s,s)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+20)
Fn17726(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
g=c
goto b
}
func Fn18326(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,Q,f,R,g,c,d,S,h,T,i int32
var U,V,j,W,X,b,k,Y,Z,l,aa,ab,n,ac,ad,o int64
var ae,af,p,ag,ah,q,ai,aj,r,ak,al,s,am,an,t,ao int64
var ap,u,aq,ar,v,as,at,w,au,av,x,aw,ax,y,ay,az int64
var z,aA,aB,A,aC,aD,B,aE,aF,C,aG,aH,D,aI,aJ,E int64
var aK,aL,F,aM,aN,G,aO,aP,H,aQ,aR,I,aS,aT,J,aU int64
var aV,K,L,aW,N,aX,O,P int64
_=R
e= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(l2))
f=e+Q
*_i32(a,uint32(l0))=f
U=int64(*_u32(a,uint32(l2)+4))
V=int64(*_u32(a,uint32(l1)+4))
j=U+(V+base.I64_extend_i32_u(base.B2i32(uint32(f)<uint32(e))))
*_u32(a,uint32(l0)+4)=uint32(j)
W=int64(*_u32(a,uint32(l2)+8))
X=int64(*_u32(a,uint32(l1)+8))
b=32
k=W+(X+int64(uint64(j)>>(uint(b)%64)))
*_u32(a,uint32(l0)+8)=uint32(k)
Y=int64(*_u32(a,uint32(l2)+12))
Z=int64(*_u32(a,uint32(l1)+12))
l=Y+(Z+int64(uint64(k)>>(uint(b)%64)))
*_u32(a,uint32(l0)+12)=uint32(l)
aa=int64(*_u32(a,uint32(l2)+16))
ab=int64(*_u32(a,uint32(l1)+16))
n=aa+(ab+int64(uint64(l)>>(uint(b)%64)))
*_u32(a,uint32(l0)+16)=uint32(n)
ac=int64(*_u32(a,uint32(l2)+20))
ad=int64(*_u32(a,uint32(l1)+20))
o=ac+(ad+int64(uint64(n)>>(uint(b)%64)))
*_u32(a,uint32(l0)+20)=uint32(o)
ae=int64(*_u32(a,uint32(l2)+24))
af=int64(*_u32(a,uint32(l1)+24))
p=ae+(af+int64(uint64(o)>>(uint(b)%64)))
*_u32(a,uint32(l0)+24)=uint32(p)
ag=int64(*_u32(a,uint32(l2)+28))
ah=int64(*_u32(a,uint32(l1)+28))
q=ag+(ah+int64(uint64(p)>>(uint(b)%64)))
*_u32(a,uint32(l0)+28)=uint32(q)
ai=int64(*_u32(a,uint32(l2)+32))
aj=int64(*_u32(a,uint32(l1)+32))
r=ai+(aj+int64(uint64(q)>>(uint(b)%64)))
*_u32(a,uint32(l0)+32)=uint32(r)
ak=int64(*_u32(a,uint32(l2)+36))
al=int64(*_u32(a,uint32(l1)+36))
s=ak+(al+int64(uint64(r)>>(uint(b)%64)))
*_u32(a,uint32(l0)+36)=uint32(s)
am=int64(*_u32(a,uint32(l2)+40))
an=int64(*_u32(a,uint32(l1)+40))
t=am+(an+int64(uint64(s)>>(uint(b)%64)))
*_u32(a,uint32(l0)+40)=uint32(t)
ao=int64(*_u32(a,uint32(l2)+44))
ap=int64(*_u32(a,uint32(l1)+44))
u=ao+(ap+int64(uint64(t)>>(uint(b)%64)))
*_u32(a,uint32(l0)+44)=uint32(u)
aq=int64(*_u32(a,uint32(l2)+48))
ar=int64(*_u32(a,uint32(l1)+48))
v=aq+(ar+int64(uint64(u)>>(uint(b)%64)))
*_u32(a,uint32(l0)+48)=uint32(v)
as=int64(*_u32(a,uint32(l2)+52))
at=int64(*_u32(a,uint32(l1)+52))
w=as+(at+int64(uint64(v)>>(uint(b)%64)))
*_u32(a,uint32(l0)+52)=uint32(w)
R=24213424
au=int64(*_u32(a,uint32(l0)))
av=int64(*(*uint32)(unsafe.Add(a,_consts[119])))
x=au-av
*_u32(a,uint32(l0))=uint32(x)
aw=int64(*_u32(a,uint32(l0)+4))
ax=int64(*(*uint32)(unsafe.Add(a,_consts[120])))
y=aw+x>>(uint(b)%64)-ax
*_u32(a,uint32(l0)+4)=uint32(y)
ay=int64(*_u32(a,uint32(l0)+8))
az=int64(*(*uint32)(unsafe.Add(a,_consts[121])))
z=ay+y>>(uint(b)%64)-az
*_u32(a,uint32(l0)+8)=uint32(z)
aA=int64(*_u32(a,uint32(l0)+12))
aB=int64(*(*uint32)(unsafe.Add(a,_consts[122])))
A=aA+z>>(uint(b)%64)-aB
*_u32(a,uint32(l0)+12)=uint32(A)
aC=int64(*_u32(a,uint32(l0)+16))
aD=int64(*(*uint32)(unsafe.Add(a,_consts[123])))
B=aC+A>>(uint(b)%64)-aD
*_u32(a,uint32(l0)+16)=uint32(B)
aE=int64(*_u32(a,uint32(l0)+20))
aF=int64(*(*uint32)(unsafe.Add(a,_consts[124])))
C=aE+B>>(uint(b)%64)-aF
*_u32(a,uint32(l0)+20)=uint32(C)
aG=int64(*_u32(a,uint32(l0)+24))
aH=int64(*(*uint32)(unsafe.Add(a,_consts[125])))
D=aG+C>>(uint(b)%64)-aH
*_u32(a,uint32(l0)+24)=uint32(D)
aI=int64(*_u32(a,uint32(l0)+28))
aJ=int64(*(*uint32)(unsafe.Add(a,_consts[126])))
E=aI+D>>(uint(b)%64)-aJ
*_u32(a,uint32(l0)+28)=uint32(E)
aK=int64(*_u32(a,uint32(l0)+32))
aL=int64(*(*uint32)(unsafe.Add(a,_consts[127])))
F=aK+E>>(uint(b)%64)-aL
*_u32(a,uint32(l0)+32)=uint32(F)
aM=int64(*_u32(a,uint32(l0)+36))
aN=int64(*(*uint32)(unsafe.Add(a,_consts[128])))
G=aM+F>>(uint(b)%64)-aN
*_u32(a,uint32(l0)+36)=uint32(G)
aO=int64(*_u32(a,uint32(l0)+40))
aP=int64(*(*uint32)(unsafe.Add(a,_consts[129])))
H=aO+G>>(uint(b)%64)-aP
*_u32(a,uint32(l0)+40)=uint32(H)
aQ=int64(*_u32(a,uint32(l0)+44))
aR=int64(*(*uint32)(unsafe.Add(a,_consts[130])))
I=aQ+H>>(uint(b)%64)-aR
*_u32(a,uint32(l0)+44)=uint32(I)
aS=int64(*_u32(a,uint32(l0)+48))
aT=int64(*(*uint32)(unsafe.Add(a,_consts[131])))
J=aS+I>>(uint(b)%64)-aT
*_u32(a,uint32(l0)+48)=uint32(J)
aU=int64(*_u32(a,uint32(l0)+52))
aV=int64(*(*uint32)(unsafe.Add(a,_consts[132])))
K=aU+J>>(uint(b)%64)-aV
*_u32(a,uint32(l0)+52)=uint32(K)
g=base.I32_wrap_i64(int64(uint64(w)>>(uint(b)%64)))+base.I32_wrap_i64(int64(uint64(K)>>(uint(b)%64)))
c=0
L=0
for{d=l0+c
S= *_i32(a,uint32(c)+uint32(_consts[119]))
aW=int64(*_u32(a,uint32(d)))
N=base.I64_extend_i32_u(S&g)+(L+aW)
*_u32(a,uint32(d))=uint32(N)
h=d+4
T= *_i32(a,uint32(c)+uint32(_consts[120]))
aX=int64(*_u32(a,uint32(h)))
O=32
P=base.I64_extend_i32_u(T&g)+(aX+int64(uint64(N)>>(uint(O)%64)))
*_u32(a,uint32(h))=uint32(P)
i=c+8
if i!=56{c=i
L=int64(uint64(P)>>(uint(O)%64))
continue
}
break
break
}
return
}
func Fn18976(m*base.Module,l0 int32)int32{a:=m.M
var l,w,x,y,n,z,A,o,B,d,p,e,h,i,C,q int32
var r,D,f,s,E,F,G,t,j,H,b,I,J,K,L,u int32
var N,O,P,Q,R,S,T,k,v,U,V,c,g int32
l=0
w= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(w))
if base.B2i32(x==1)==0{g=l
goto c
}
y=int32(*_u8(a,uint32(l0)+36))
n=1
if y&n==0{g=n
goto c
}
z= *_i32(a,uint32(l0)+16)
A= *_i32(a,uint32(z))
if base.B2i32(A==1)==0{g=0
goto c
}
o=1
B=int32(*_u8(a,uint32(l0)+36))
if B&o==0{c=o
goto a
}
d=0
p= *(*int32)(unsafe.Add(a,_consts[133]))
if p==d{c=d
goto a
}
e=24269328
h=p
i=l
e:C=int32(*_u8(a,uint32(e)+16))
if C&1!=0{goto f
}
k=i
g:v= *_i32(a,uint32(e)+20)
if v!=0{e=e+20
h=v
i=k
goto e
}
if k<=0{goto h
}
U=int32(*_u8(a,uint32(l0)+36))
V=U&254
*_u8(a,uint32(l0)+36)=uint8(V)
c=1
a:g=c
c:return g
f:q=0
r= *_i32(a,uint32(l0)+28)
if r==q{j=q
goto d
}
D= *_i32(a,uint32(l0)+24)
f=D
s=r
i:E= *_i32(a,uint32(f))
F=Fn37990(m,E,h)
a=m.M
if F==0{goto j
}
t=s-1
if t!=0{f=f+20
s=t
goto i
}
j=0
d:H= *_i32(a,uint32(e)+8)
b=Fn18970(m,h,H,j)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if b==0{c=d
goto a
}
J= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+40)=J
K=Fn17925(m)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(b)+48)=K
u=0
N=Fn18974(m,b,u,u)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N<0{goto k
}
*_i32(a,uint32(b)+44)=l0
Q= *_i32(a,uint32(l0)+4)
R=Fn19448(m,Q,b)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R==0{goto l
}
k=i+1
goto g
j:G= *_i32(a,uint32(f+12))
j=G
goto d
b:return 0
k:Fn18963(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
c=d
goto a
l:Fn18963(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
c=d
goto a
h:c=0
goto a
}
func Fn19196(m*base.Module,l0 int32)int32{a:=m.M
var d,p,b,e,q,r,s,t,u,v,h,w,c,x,y,z int32
var i,A,B,C,D,j,E,k,F,G,H,I,l,J,n,K int32
var L,N,O,o,P,Q,R,f,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,g int32
d=0
p=m.G0
b=p-16
m.G0=b
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=d
e= *_i32(a,uint32(l0)+32)
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(q))
s=Fn19065(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn19057(m,s)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=Fn18477(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if h==0{g=d
goto c
}
c=Fn17984(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{goto d
}
B=Fn18080(m,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if e==0{goto e
}
D= *_i32(a,uint32(e))
j=D
f:if e==0{goto g
}
E= *_i32(a,uint32(e)+4)
k=E
h:F= *_i32(a,uint32(l0)+28)
G=Fn18447(m,c,b+12,B,j,k,F,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G<=0{goto b
}
I= *_i32(a,uint32(l0)+12)
l=Fn17089(m,I,b+8,24340560)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if l<0{goto b
}
n= *_i32(a,uint32(b)+8)
if n==0{goto b
}
K=Fn18452(m,c,n,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<=0{goto b
}
N= *_i32(a,uint32(b)+8)
Fn18829(m,N,9122206,953)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
o=0
*_i32(a,uint32(b)+8)=o
P=Fn18454(m,c,o,b+4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P<=0{goto b
}
R= *_i32(a,uint32(b)+4)
f=Fn18826(m,R,9122206,957)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+8)=f
if f==0{goto b
}
T=Fn18454(m,c,f,b+4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T<=0{goto b
}
Fn17985(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+20)
X= *_i32(a,uint32(b)+8)
Y= *_i32(a,uint32(b)+4)
Fn17053(m,W,X,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
g=1
c:m.G0=b+16
return g
a:return 0
b:aa= *_i32(a,uint32(b)+8)
Fn18829(m,aa,9122206,970)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17985(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g=d
goto c
d:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9122206,936,8750557)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
Fn17930(m,33,524294,i,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
e:j=0
goto f
g:k=0
goto h
}
func Fn19385(m*base.Module,l0 int32)int32{a:=m.M
var e,b,dR,c,dS,d,dT,dU,l,F,G,H,dV,bC,dW,I int32
var r,bD,bE,bF,J,bG,bH,K,L,bI,bJ,N,O,bK,P,Q int32
var bL,R,S,bM,bN,bO,bP,bQ,bR,bS,bT,dX,T,bU,bV,U int32
var bW,V,W,bX,X,Y,bY,Z,aa,bZ,b0,ab,q,n,ac,ad int32
var ae,dY,b1,dZ,af,s,b2,b3,b4,ag,b5,b6,ah,ai,b7,b8 int32
var aj,ak,b9,al,am,ca,an,ao,cb,cc,cd,ce,cf,cg,ch,ci int32
var d0,ap,cj,ck,aq,cl,ar,as,cm,at,au,cn,av,aw,co,cp int32
var ax,cq,d1,cr,f,t,d2,d3,d4,u,v,d5,d6,d7,g,ay int32
var az,aA,d8,cs,d9,aB,w,ct,cu,cv,aC,cw,cx,aD,aE,cy int32
var cz,aF,aG,cA,aH,aI,cB,aJ,aK,cC,cD,cE,cF,cG,cH,cI int32
var cJ,ea,aL,cK,cL,aM,cM,aN,aO,cN,aP,aQ,cO,aR,aS,cP int32
var cQ,aT,cR,cS,eb,cT,ec,cU,h,x,ed,ee,ef,y,z,eg int32
var eh,ei,i,aU,aV,aW,ej,cV,ek,aX,A,cW,cX,cY,aY,cZ int32
var c0,aZ,a0,c1,c2,a1,a2,c3,a3,a4,c4,a5,a6,c5,c6,c7 int32
var c8,c9,da,db,dc,el,a7,dd,de,a8,df,a9,ba,dg,bb,bc int32
var dh,bd,be,di,dj,bf,dk,dl,em,dm,en,dn,j,o,eo,ep int32
var eq,B,C,er,es,et,k,bg,bh,bi,eu,do,ev,bj,D,dp int32
var dq,dr,bk,ds,dt,bl,bm,du,dv,bn,bo,dw,bp,bq,dx,br int32
var bs,dy,dz,dA,dB,dC,dD,dE,dF,ew,bt,dG,dH,bu,dI,bv int32
var bw,dJ,bx,by,dK,bz,bA,dL,dM,bB,dN,dO,dP,ex,dQ,E int32
var p,ey,ez,eA int32
e=0
b=Fn19435(m)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if b!=0{goto o
}
p:c=Fn19435(m)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if c!=0{goto q
}
r:d=Fn19435(m)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if d!=0{goto s
}
t:if b==0{p=e
goto b
}
if c==0{p=e
goto b
}
if d==0{p=e
goto b
}
Fn19384(m,l0,b,c,d)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
l= *_i32(a,uint32(l0)+16)
if l!=0{goto u
}
q=e
v:n= *_i32(a,uint32(l0)+24)
if n!=0{goto w
}
cq=e
x:if q<cq{E=e
goto c
}
if c==0{goto y
}
d1= *_i32(a,uint32(c))
cr=d1
z:if 0<cr{goto A
}
B:if b==0{goto C
}
ec= *_i32(a,uint32(b))
cU=ec
D:if 0<cU{goto E
}
F:if d==0{goto G
}
en= *_i32(a,uint32(d))
dn=en
H:if dn<=0{p=1
goto b
}
j=0
I:o=0
if d==o{B=o
goto d
}
if j<0{B=o
goto d
}
eo= *_i32(a,uint32(d))
if eo<=j{B=o
goto d
}
ep= *_i32(a,uint32(d)+4)
eq= *_i32(a,uint32(ep+j<<2))
B=eq
d:if B!=0{goto J
}
dN=o
K:if q<dN{E=o
goto c
}
dO=1
dP=j+dO
if d==0{goto L
}
ex= *_i32(a,uint32(d))
dQ=ex
M:if dP<dQ{j=dP
goto I
}
p=dO
b:Fn19439(m,b)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
Fn19439(m,c)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
Fn19439(m,d)
a=m.M
eA=m.ExcPending
if eA==0{return p
}
a:return 0
o: *_i32(a,uint32(b)+24)=11907
goto p
q: *_i32(a,uint32(c)+24)=11907
goto r
s: *_i32(a,uint32(d)+24)=11907
goto t
u:F=0
G= *_i32(a,uint32(l)+4)
H=G-1
dV=int32(*_u8(a,uint32(l)+16))
if dV&4!=0{goto N
}
if G==0{goto O
}
dX= *_i32(a,uint32(l))
T= *_i32(a,uint32(dX+H<<2))
bU=0
bV=16
U=int32(uint32(T)>>(uint(bV)%32))
if U!=0{goto P
}
bW=bU
Q:if U!=0{goto R
}
V=T
S:W=int32(uint32(V)>>8)
if W!=0{goto T
}
bX=0
U:if W!=0{goto V
}
X=V
W:Y=int32(uint32(X)>>4)
if Y!=0{goto X
}
bY=0
Y:if Y!=0{goto Z
}
Z=X
aa:aa=int32(uint32(Z)>>2)
if aa!=0{goto ab
}
bZ=0
ac:if aa!=0{goto ad
}
b0=Z
ae:ab=H<<5|base.B2i32(T!=bU)|bW|bX|bY|bZ+base.B2i32(1<uint32(b0))
j:q=ab
goto v
N:bC= *_i32(a,uint32(l)+8)
if 0<bC{goto af
}
bS=F
ag:if G!=0{goto ah
}
bT=0
ai:ab=bT
goto j
af:dW= *_i32(a,uint32(l))
I=dW
r=H
bD=F
bE=bC
bF=F
aj:if r!=0{goto ak
}
J= -1
al:bG=0
bH=16
K= *_i32(a,uint32(I))
L=int32(uint32(K)>>(uint(bH)%32))
if L!=0{goto am
}
bI=bG
an:bJ=0
if L!=0{goto ao
}
N=K
ap:O=int32(uint32(N)>>8)
if O!=0{goto aq
}
bK=bJ
ar:if O!=0{goto as
}
P=N
at:Q=int32(uint32(P)>>4)
if Q!=0{goto au
}
bL=0
av:if Q!=0{goto aw
}
R=P
ax:S=int32(uint32(R)>>2)
if S!=0{goto ay
}
bM=0
az:if S!=0{goto aA
}
bN=R
aB:if r!=0{goto aC
}
bO=bI|base.B2i32(K!=bJ)|bK|bL|bM+base.B2i32(1<uint32(bN))
aD:bP=(J^-1)&32+bD+bO
bQ=1
bR=bE-bQ
if bR!=0{I=I+4
r=r-bQ
bD=bP
bE=bR
bF=J
goto aj
}
bS=bP
goto ag
ak:J=bF
goto al
am:bI=bH
goto an
ao:N=L
goto ap
aq:bK=8
goto ar
as:P=O
goto at
au:bL=4
goto av
aw:R=Q
goto ax
ay:bM=2
goto az
aA:bN=S
goto aB
aC:bO=bG
goto aD
ah:bT=bS
goto ai
O:ab=0
goto j
P:bW=bV
goto Q
R:V=U
goto S
T:bX=8
goto U
V:X=W
goto W
X:bY=4
goto Y
Z:Z=Y
goto aa
ab:bZ=2
goto ac
ad:b0=aa
goto ae
c:p=E
goto b
w:ac=0
ad= *_i32(a,uint32(n)+4)
ae=ad-1
dY=int32(*_u8(a,uint32(n)+16))
if dY&4!=0{goto aE
}
if ad==0{goto aF
}
d0= *_i32(a,uint32(n))
ap= *_i32(a,uint32(d0+ae<<2))
cj=0
ck=16
aq=int32(uint32(ap)>>(uint(ck)%32))
if aq!=0{goto aG
}
cl=cj
aH:if aq!=0{goto aI
}
ar=ap
aJ:as=int32(uint32(ar)>>8)
if as!=0{goto aK
}
cm=0
aL:if as!=0{goto aM
}
at=ar
aN:au=int32(uint32(at)>>4)
if au!=0{goto aO
}
cn=0
aP:if au!=0{goto aQ
}
av=at
aR:aw=int32(uint32(av)>>2)
if aw!=0{goto aS
}
co=0
aT:if aw!=0{goto aU
}
cp=av
aV:ax=ae<<5|base.B2i32(ap!=cj)|cl|cm|cn|co+base.B2i32(1<uint32(cp))
k:cq=ax
goto x
aE:b1= *_i32(a,uint32(n)+8)
if 0<b1{goto aW
}
ch=ac
aX:if ad!=0{goto aY
}
ci=0
aZ:ax=ci
goto k
aW:dZ= *_i32(a,uint32(n))
af=dZ
s=ae
b2=ac
b3=b1
b4=ac
a0:if s!=0{goto a1
}
ag= -1
a2:b5=0
b6=16
ah= *_i32(a,uint32(af))
ai=int32(uint32(ah)>>(uint(b6)%32))
if ai!=0{goto a3
}
b7=b5
a4:b8=0
if ai!=0{goto a5
}
aj=ah
a6:ak=int32(uint32(aj)>>8)
if ak!=0{goto a7
}
b9=b8
a8:if ak!=0{goto a9
}
al=aj
ba:am=int32(uint32(al)>>4)
if am!=0{goto bb
}
ca=0
bc:if am!=0{goto bd
}
an=al
be:ao=int32(uint32(an)>>2)
if ao!=0{goto bf
}
cb=0
bg:if ao!=0{goto bh
}
cc=an
bi:if s!=0{goto bj
}
cd=b7|base.B2i32(ah!=b8)|b9|ca|cb+base.B2i32(1<uint32(cc))
bk:ce=(ag^-1)&32+b2+cd
cf=1
cg=b3-cf
if cg!=0{af=af+4
s=s-cf
b2=ce
b3=cg
b4=ag
goto a0
}
ch=ce
goto aX
a1:ag=b4
goto a2
a3:b7=b6
goto a4
a5:aj=ai
goto a6
a7:b9=8
goto a8
a9:al=ak
goto ba
bb:ca=4
goto bc
bd:an=am
goto be
bf:cb=2
goto bg
bh:cc=ao
goto bi
bj:cd=b5
goto bk
aY:ci=ch
goto aZ
aF:ax=0
goto k
aG:cl=ck
goto aH
aI:ar=aq
goto aJ
aK:cm=8
goto aL
aM:at=as
goto aN
aO:cn=4
goto aP
aQ:av=au
goto aR
aS:co=2
goto aT
aU:cp=aw
goto aV
y:cr= -1
goto z
A:f=0
bl:t=0
if c==t{u=t
goto e
}
if f<0{u=t
goto e
}
d2= *_i32(a,uint32(c))
if d2<=f{u=t
goto e
}
d3= *_i32(a,uint32(c)+4)
d4= *_i32(a,uint32(d3+f<<2))
u=d4
e:if u!=0{goto bm
}
cR=e
bn:if q<cR{E=e
goto c
}
cS=f+1
if c==0{goto bo
}
eb= *_i32(a,uint32(c))
cT=eb
bp:if cS<cT{f=cS
goto bl
}
goto B
bm:v=0
if c==v{g=v
goto f
}
if f<0{g=v
goto f
}
d5= *_i32(a,uint32(c))
if d5<=f{g=v
goto f
}
d6= *_i32(a,uint32(c)+4)
d7= *_i32(a,uint32(d6+f<<2))
g=d7
f:ay=0
az= *_i32(a,uint32(g)+4)
aA=az-1
d8=int32(*_u8(a,uint32(g)+16))
if d8&4!=0{goto bq
}
if az==0{goto br
}
ea= *_i32(a,uint32(g))
aL= *_i32(a,uint32(ea+aA<<2))
cK=0
cL=16
aM=int32(uint32(aL)>>(uint(cL)%32))
if aM!=0{goto bs
}
cM=cK
bt:if aM!=0{goto bu
}
aN=aL
bv:aO=int32(uint32(aN)>>8)
if aO!=0{goto bw
}
cN=0
bx:if aO!=0{goto by
}
aP=aN
bz:aQ=int32(uint32(aP)>>4)
if aQ!=0{goto bA
}
cO=0
bB:if aQ!=0{goto bC
}
aR=aP
bD:aS=int32(uint32(aR)>>2)
if aS!=0{goto bE
}
cP=0
bF:if aS!=0{goto bG
}
cQ=aR
bH:aT=aA<<5|base.B2i32(aL!=cK)|cM|cN|cO|cP+base.B2i32(1<uint32(cQ))
l:cR=aT
goto bn
bq:cs= *_i32(a,uint32(g)+8)
if 0<cs{goto bI
}
cI=ay
bJ:if az!=0{goto bK
}
cJ=0
bL:aT=cJ
goto l
bI:d9= *_i32(a,uint32(g))
aB=d9
w=aA
ct=ay
cu=cs
cv=ay
bM:if w!=0{goto bN
}
aC= -1
bO:cw=0
cx=16
aD= *_i32(a,uint32(aB))
aE=int32(uint32(aD)>>(uint(cx)%32))
if aE!=0{goto bP
}
cy=cw
bQ:cz=0
if aE!=0{goto bR
}
aF=aD
bS:aG=int32(uint32(aF)>>8)
if aG!=0{goto bT
}
cA=cz
bU:if aG!=0{goto bV
}
aH=aF
bW:aI=int32(uint32(aH)>>4)
if aI!=0{goto bX
}
cB=0
bY:if aI!=0{goto bZ
}
aJ=aH
b0:aK=int32(uint32(aJ)>>2)
if aK!=0{goto b1
}
cC=0
b2:if aK!=0{goto b3
}
cD=aJ
b4:if w!=0{goto b5
}
cE=cy|base.B2i32(aD!=cz)|cA|cB|cC+base.B2i32(1<uint32(cD))
b6:cF=(aC^-1)&32+ct+cE
cG=1
cH=cu-cG
if cH!=0{aB=aB+4
w=w-cG
ct=cF
cu=cH
cv=aC
goto bM
}
cI=cF
goto bJ
bN:aC=cv
goto bO
bP:cy=cx
goto bQ
bR:aF=aE
goto bS
bT:cA=8
goto bU
bV:aH=aG
goto bW
bX:cB=4
goto bY
bZ:aJ=aI
goto b0
b1:cC=2
goto b2
b3:cD=aK
goto b4
b5:cE=cw
goto b6
bK:cJ=cI
goto bL
br:aT=0
goto l
bs:cM=cL
goto bt
bu:aN=aM
goto bv
bw:cN=8
goto bx
by:aP=aO
goto bz
bA:cO=4
goto bB
bC:aR=aQ
goto bD
bE:cP=2
goto bF
bG:cQ=aS
goto bH
bo:cT= -1
goto bp
C:cU= -1
goto D
E:h=0
b7:x=0
if b==x{y=x
goto g
}
if h<0{y=x
goto g
}
ed= *_i32(a,uint32(b))
if ed<=h{y=x
goto g
}
ee= *_i32(a,uint32(b)+4)
ef= *_i32(a,uint32(ee+h<<2))
y=ef
g:if y!=0{goto b8
}
dk=e
b9:if q<dk{E=e
goto c
}
dl=h+1
if b==0{goto ca
}
em= *_i32(a,uint32(b))
dm=em
cb:if dl<dm{h=dl
goto b7
}
goto F
b8:z=0
if b==z{i=z
goto h
}
if h<0{i=z
goto h
}
eg= *_i32(a,uint32(b))
if eg<=h{i=z
goto h
}
eh= *_i32(a,uint32(b)+4)
ei= *_i32(a,uint32(eh+h<<2))
i=ei
h:aU=0
aV= *_i32(a,uint32(i)+4)
aW=aV-1
ej=int32(*_u8(a,uint32(i)+16))
if ej&4!=0{goto cc
}
if aV==0{goto cd
}
el= *_i32(a,uint32(i))
a7= *_i32(a,uint32(el+aW<<2))
dd=0
de=16
a8=int32(uint32(a7)>>(uint(de)%32))
if a8!=0{goto ce
}
df=dd
cf:if a8!=0{goto cg
}
a9=a7
ch:ba=int32(uint32(a9)>>8)
if ba!=0{goto ci
}
dg=0
cj:if ba!=0{goto ck
}
bb=a9
cl:bc=int32(uint32(bb)>>4)
if bc!=0{goto cm
}
dh=0
cn:if bc!=0{goto co
}
bd=bb
cp:be=int32(uint32(bd)>>2)
if be!=0{goto cq
}
di=0
cr:if be!=0{goto cs
}
dj=bd
ct:bf=aW<<5|base.B2i32(a7!=dd)|df|dg|dh|di+base.B2i32(1<uint32(dj))
m:dk=bf
goto b9
cc:cV= *_i32(a,uint32(i)+8)
if 0<cV{goto cu
}
db=aU
cv:if aV!=0{goto cw
}
dc=0
cx:bf=dc
goto m
cu:ek= *_i32(a,uint32(i))
aX=ek
A=aW
cW=aU
cX=cV
cY=aU
cy:if A!=0{goto cz
}
aY= -1
cA:cZ=0
c0=16
aZ= *_i32(a,uint32(aX))
a0=int32(uint32(aZ)>>(uint(c0)%32))
if a0!=0{goto cB
}
c1=cZ
cC:c2=0
if a0!=0{goto cD
}
a1=aZ
cE:a2=int32(uint32(a1)>>8)
if a2!=0{goto cF
}
c3=c2
cG:if a2!=0{goto cH
}
a3=a1
cI:a4=int32(uint32(a3)>>4)
if a4!=0{goto cJ
}
c4=0
cK:if a4!=0{goto cL
}
a5=a3
cM:a6=int32(uint32(a5)>>2)
if a6!=0{goto cN
}
c5=0
cO:if a6!=0{goto cP
}
c6=a5
cQ:if A!=0{goto cR
}
c7=c1|base.B2i32(aZ!=c2)|c3|c4|c5+base.B2i32(1<uint32(c6))
cS:c8=(aY^-1)&32+cW+c7
c9=1
da=cX-c9
if da!=0{aX=aX+4
A=A-c9
cW=c8
cX=da
cY=aY
goto cy
}
db=c8
goto cv
cz:aY=cY
goto cA
cB:c1=c0
goto cC
cD:a1=a0
goto cE
cF:c3=8
goto cG
cH:a3=a2
goto cI
cJ:c4=4
goto cK
cL:a5=a4
goto cM
cN:c5=2
goto cO
cP:c6=a6
goto cQ
cR:c7=cZ
goto cS
cw:dc=db
goto cx
cd:bf=0
goto m
ce:df=de
goto cf
cg:a9=a8
goto ch
ci:dg=8
goto cj
ck:bb=ba
goto cl
cm:dh=4
goto cn
co:bd=bc
goto cp
cq:di=2
goto cr
cs:dj=be
goto ct
ca:dm= -1
goto cb
G:dn= -1
goto H
J:C=0
if d==C{k=C
goto i
}
if j<0{k=C
goto i
}
er= *_i32(a,uint32(d))
if er<=j{k=C
goto i
}
es= *_i32(a,uint32(d)+4)
et= *_i32(a,uint32(es+j<<2))
k=et
i:bg=0
bh= *_i32(a,uint32(k)+4)
bi=bh-1
eu=int32(*_u8(a,uint32(k)+16))
if eu&4!=0{goto cT
}
if bh==0{goto cU
}
ew= *_i32(a,uint32(k))
bt= *_i32(a,uint32(ew+bi<<2))
dG=0
dH=16
bu=int32(uint32(bt)>>(uint(dH)%32))
if bu!=0{goto cV
}
dI=dG
cW:if bu!=0{goto cX
}
bv=bt
cY:bw=int32(uint32(bv)>>8)
if bw!=0{goto cZ
}
dJ=0
c0:if bw!=0{goto c1
}
bx=bv
c2:by=int32(uint32(bx)>>4)
if by!=0{goto c3
}
dK=0
c4:if by!=0{goto c5
}
bz=bx
c6:bA=int32(uint32(bz)>>2)
if bA!=0{goto c7
}
dL=0
c8:if bA!=0{goto c9
}
dM=bz
da:bB=bi<<5|base.B2i32(bt!=dG)|dI|dJ|dK|dL+base.B2i32(1<uint32(dM))
n:dN=bB
goto K
cT:do= *_i32(a,uint32(k)+8)
if 0<do{goto db
}
dE=bg
dc:if bh!=0{goto dd
}
dF=0
de:bB=dF
goto n
db:ev= *_i32(a,uint32(k))
bj=ev
D=bi
dp=bg
dq=do
dr=bg
df:if D!=0{goto dg
}
bk= -1
dh:ds=0
dt=16
bl= *_i32(a,uint32(bj))
bm=int32(uint32(bl)>>(uint(dt)%32))
if bm!=0{goto di
}
du=ds
dj:dv=0
if bm!=0{goto dk
}
bn=bl
dl:bo=int32(uint32(bn)>>8)
if bo!=0{goto dm
}
dw=dv
dn:if bo!=0{goto do
}
bp=bn
dp:bq=int32(uint32(bp)>>4)
if bq!=0{goto dq
}
dx=0
dr:if bq!=0{goto ds
}
br=bp
dt:bs=int32(uint32(br)>>2)
if bs!=0{goto du
}
dy=0
dv:if bs!=0{goto dw
}
dz=br
dx:if D!=0{goto dy
}
dA=du|base.B2i32(bl!=dv)|dw|dx|dy+base.B2i32(1<uint32(dz))
dz:dB=(bk^-1)&32+dp+dA
dC=1
dD=dq-dC
if dD!=0{bj=bj+4
D=D-dC
dp=dB
dq=dD
dr=bk
goto df
}
dE=dB
goto dc
dg:bk=dr
goto dh
di:du=dt
goto dj
dk:bn=bm
goto dl
dm:dw=8
goto dn
do:bp=bo
goto dp
dq:dx=4
goto dr
ds:br=bq
goto dt
du:dy=2
goto dv
dw:dz=bs
goto dx
dy:dA=ds
goto dz
dd:dF=dE
goto de
cU:bB=0
goto n
cV:dI=dH
goto cW
cX:bv=bu
goto cY
cZ:dJ=8
goto c0
c1:bx=bw
goto c2
c3:dK=4
goto c4
c5:bz=by
goto c6
c7:dL=2
goto c8
c9:dM=bA
goto da
L:dQ= -1
goto M
}
func Fn20005(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,e,x,c,y,o,z,p,A,B,C,D,l,E int32
var F,g,G,h,H,i,j,q,I,n,J,K,L,N,k,d int32
var r,s,t,O,b,P,Q,R,f int32
_=P
u=m.G0
v=m.G4
if u-v<65536{goto f
}
w=m.G0
e=w-16
m.G0=e
if l0==0{f=0
goto c
}
x= *_i32(a,uint32(l0)+8)
if x!=0{goto g
}
F= *_i32(a,uint32(l0)+48)
if F==0{goto h
}
g=Fn18118(m,l0,134,9234060,8705029)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=Fn17197(m,24127388)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
i=0
*_i32(a,uint32(e)+12)=i
j= -1
if g==i{n=i
goto d
}
q= *_i32(a,uint32(g)+12)
if q==0{n=i
goto d
}
I=Fn19452(m,q)
a=m.M
n=I
d:if n==0{b=j
goto b
}
if h==0{b=j
goto b
}
J=Fn18098(m,g,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{b=j
goto b
}
L=Fn17205(m,h,115,0,e+12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L<=0{b=j
goto b
}
k= *_i32(a,uint32(e)+12)
d= *_i32(a,uint32(k))
if l1==0{b=d
goto b
}
r= *_i32(a,uint32(k)+4)
s= *_i32(a,uint32(l1))
if s==0{goto i
}
if d!=0{goto j
}
k:O= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=O+d
b=d
b:P=Fn17198(m,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn18110(m,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f=b
c:m.G0=e+16
return f
f:base.Wasm_trap_unreachable()
for{}
g:c=Fn17099(m,24363064)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if c==0{goto l
}
o= -1
z= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(z)+24)
if p==0{l=o
goto e
}
A=m.T0[p].(func(*base.Module,int32,int32)int32)(m,c,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{l=o
goto e
}
*_i32(a,uint32(c)+8)=l0
C=Fn17089(m,c,l1,24363064)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c)+8)=0
l=C
e:Fn17094(m,c,24363064)
a=m.M
E=m.ExcPending
if E==0{f=l
goto c
}
a:return 0
l:f= -1
goto c
h:f= -1
goto c
i: *_i32(a,uint32(l1))=r
t=0
*_i32(a,uint32(k))=t
*_i32(a,uint32(k)+4)=t
b=d
goto b
j:base.MemoryCopy(m,s,r,d)
goto k
}
func Fn22541(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,B,b,C,D,E,r,F,G,H,I,f,h,J,i,K int32
var s,t,L,u,v,N,w,O,P,j,Q,R,S,x,T,U int32
var V,W,X,Y,Z,g,aa,ab,ac,k,ad,d,l,y,z,A int32
var n,ae,af,ag,ah,o,p,ai,q,aj,ak,e int32
c=0
B=m.G0
b=B-32
m.G0=b
if l0==c{e=c
goto b
}
if l1==0{goto g
}
G= *_i32(a,uint32(l1)+144)
H= *_i32(a,uint32(G))
I= *_i32(a,uint32(l0)+320)
f=H
h=I
h:J=int32(*_i8(a,uint32(f)))
i=Fn18778(m,J)
a=m.M
K=int32(*_i8(a,uint32(h)))
s=Fn18778(m,K)
a=m.M
if i!=s{u=s
goto i
}
t=1
L=int32(*_u8(a,uint32(f)))
if L!=0{f=f+t
h=h+t
goto h
}
u=i
i:if i-u!=0{e=c
goto b
}
v=Fn20890(m,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+4)=v
if v==0{e=c
goto b
}
*_i32(a,uint32(l0))=l1
j: *_i32(a,uint32(l0)+580)=0
w=l0+324
O=Fn18863(m,b+4,w,256)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto e
}
j=b+4
Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+144)
S= *_i32(a,uint32(R)+4)
x=S-1460
if 11<uint32(x){g=c
goto d
}
T= *_i32(a,uint32(x<<2)+uint32(_consts[134]))
U=Fn21668(m,j)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{g=c
goto d
}
W=Fn21663(m,j,-1,T,11)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{g=c
goto d
}
Y=Fn21669(m,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
g=base.B2i32(Y!=0)
d:if g==0{goto e
}
aa=Fn18868(m,b+4)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto k
}
e:Fn18876(m,b+4)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c:aj=Fn22545(m,l0,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
e=aj
b:m.G0=b+32
return e
g:C= *_i32(a,uint32(l0))
if C!=0{goto j
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9130118,177,8499381)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
r=0
Fn17930(m,57,114,r,r)
a=m.M
F=m.ExcPending
if F==0{e=c
goto b
}
a:return 0
k:k=l0+580
if k==0{goto l
}
ad= *_i32(a,uint32(b+4)+12)
*_i32(a,uint32(k))=ad
l:d=b+4
l=0
y= *_i32(a,uint32(d)+4)
if y==l{goto m
}
n=y
n:ae=int32(*_u8(a,uint32(d)+24))
if ae&1!=0{goto o
}
ah= *_i32(a,uint32(d)+8)
o=n+ah
f:p=o
p:Fn18876(m,b+4)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if p==0{goto c
}
q= *_i32(a,uint32(k))
if q==0{goto c
}
if q==0{goto c
}
base.MemoryCopy(m,w,p,q)
goto c
m:z= *_i32(a,uint32(d))
if z==0{o=l
goto f
}
A= *_i32(a,uint32(z)+4)
if A==0{o=l
goto f
}
n=A
goto n
o:af= *_i32(a,uint32(d)+16)
ag= *_i32(a,uint32(d)+8)
p=n+af-ag
goto p
}
func Fn22826(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,b,g,s,t,c,u,v,w,x,y,z,A,B int32
var C,D,E,F,G,H,h,i,j,I,J,f,d,e,k,K int32
var L,N,O,P,l,n,o,Q int32
var R,S int64
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
b=l0+56
if l2==0{goto a
}
g= *_i32(a,uint32(b)+40)
s=int32(*_u8(a,uint32(b)))
t=s|64
*_u8(a,uint32(b))=uint8(t)
c=l0+72
u= *_i32(a,uint32(b)+44)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,b,c,u)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
R= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=R+1
if uint32(l2)<=65279{goto e
}
y=int32(*_u8(a,uint32(b)+16))
z=y^ -1
*_u8(a,uint32(b)+16)=uint8(z)
A=int32(*_u8(a,uint32(b)+17))
B=A^254
*_u8(a,uint32(b)+17)=uint8(B)
C=int32(*_u8(a,uint32(b)+18))
D=C^int32(uint32(l2)>>24)
*_u8(a,uint32(b)+18)=uint8(D)
E=int32(*_u8(a,uint32(b)+19))
F=E^int32(uint32(l2)>>16)
*_u8(a,uint32(b)+19)=uint8(F)
G=int32(*_u8(a,uint32(b)+20))
H=G^int32(uint32(l2)>>8)
*_u8(a,uint32(b)+20)=uint8(H)
h=21
i=6
f:j=b+h
I=int32(*_u8(a,uint32(j)))
J=I^l2
*_u8(a,uint32(j))=uint8(J)
f=l1
d=l2-1
e=i
g:k=c+e
K=int32(*_u8(a,uint32(k)))
L=int32(*_u8(a,uint32(f)))
N=K^L
*_u8(a,uint32(k))=uint8(N)
if 14<uint32(e){goto c
}
if d==0{goto c
}
n=e+1
h:o=1
f=f+o
d=d-o
e=n
goto g
d:base.Wasm_trap_unreachable()
for{}
i:Q=m.G0
m.G0=Q+32
return 1
a:goto i
b:return 0
e:w=int32(*_u8(a,uint32(c)))
x=w^int32(uint32(l2)>>8)
*_u8(a,uint32(c))=uint8(x)
h=17
i=2
goto f
c:O= *_i32(a,uint32(b)+44)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,c,c,O)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
S= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=S+1
l=0
if d==l{goto a
}
n=l
goto h
}
func Fn22876(m*base.Module,l0 int32)int32{a:=m.M
var d,q,r,s,t,i,u,v,w,e,x,y,z,A,B,f int32
var C,D,E,g,F,G,j,H,b,I,k,h,c int32
var l,n,o,p int64
_=D
d=27912880
q=Fn22857(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{c=d
goto b
}
s= *(*int32)(unsafe.Add(a,_consts[135]))
if s!=0{goto e
}
G= *(*int32)(unsafe.Add(a,_consts[137]))
j=m.T0[G].(func(*base.Module,int32)int32)(m,24)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if j==0{c=d
goto b
}
b=j
d:if l0!=0{goto f
}
k=1000000000
g:h=0
*_u16(a,uint32(b)+20)=uint16(h)
*_i32(a,uint32(b)+16)=h
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+8)=h
*_i64(a,uint32(b))=0
c=b
b:return c
a:return 0
e:t= *(*int32)(unsafe.Add(a,_consts[136]))
i=m.T0[t].(func(*base.Module,int32)int32)(m,24)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[138]))
if uint32(v)<=23{goto h
}
i:l= *(*int64)(unsafe.Add(a,_consts[139]))
if l<=0{goto c
}
n=base.I64_extend_i32_s(i)
o=int64(*(*uint32)(unsafe.Add(a,_consts[140])))
if l-n<=o{goto j
}
*(*int32)(unsafe.Add(a,_consts[141]))=0
c:w= *(*int32)(unsafe.Add(a,_consts[137]))
e=m.T0[w].(func(*base.Module,int32)int32)(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e==0{c=d
goto b
}
y= *(*int32)(unsafe.Add(a,_consts[142]))
z=m.T0[y].(func(*base.Module,int32)int32)(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[140]))
f=z+B
*(*int32)(unsafe.Add(a,_consts[140]))=f
C= *(*int32)(unsafe.Add(a,_consts[143]))
if uint32(C)<uint32(f){goto k
}
l:D=28166884
E= *(*int32)(unsafe.Add(a,_consts[144]))
g=E+1
*(*int32)(unsafe.Add(a,_consts[144]))=g
F= *(*int32)(unsafe.Add(a,_consts[145]))
if uint32(g)<=uint32(F){b=e
goto d
}
*(*int32)(unsafe.Add(a,_consts[145]))=g
b=e
goto d
h: *(*int32)(unsafe.Add(a,_consts[138]))=24
goto i
j: *(*int32)(unsafe.Add(a,_consts[141]))=1
p= *(*int64)(unsafe.Add(a,_consts[146]))
if p==0{goto c
}
if o<p-n{goto c
}
c=d
goto b
k: *(*int32)(unsafe.Add(a,_consts[143]))=f
goto l
f:I= *_i32(a,uint32(l0)+120)
k=I
goto g
}
func Fn23259(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,c,n,o,f,p,g,q,r,s,t,u,v,h,i int32
var w,d,e,j,x,y,z,A,k,B,C,D,E,F,G int32
var H int64
l=m.G0
b=l-16
m.G0=b
c= *_i32(a,uint32(l0)+76)
n= *_i32(a,uint32(c)+296)
if n!=0{goto f
}
g:f= *_i32(a,uint32(c)+372)
if f==0{goto b
}
p= *_i32(a,uint32(l0)+28)
g=p+1
*_i32(a,uint32(l0)+28)=g
q= *_i32(a,uint32(c)+380)
r=base.I32_rem_u_s(g,q)
if r!=0{goto b
}
s= *_i32(a,uint32(c)+376)
t=m.T0[f].(func(*base.Module,int32)int32)(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto b
}
*_i32(a,uint32(l0)+24)=9
*_i32(a,uint32(l0)+16)=0
v= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=v+1
b:h= *_i32(a,uint32(l0)+16)
if h==0{goto c
}
i=1
*_i32(a,uint32(l0)+16)=h-i
w= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=w+i
*_i32(a,uint32(b)+12)=l2
d=l0+48
e= *_i32(a,uint32(l0)+64)
if e==0{goto d
}
j=e+1
x= *_i32(a,uint32(l0)+56)
if uint32(x)<=uint32(j){goto h
}
*_i32(a,uint32(l0)+64)=j
z= *_i32(a,uint32(l0)+52)
A=10
*_u8(a,uint32(z+e))=uint8(A)
d:k= *_i32(a,uint32(l0)+32)
if k!=0{goto i
}
e:D= *_i32(a,uint32(b)+12)
Fn22862(m,d,l1,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=int32(*_u8(a,uint32(l0)+68))
if F!=7{goto c
}
*_i32(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+24)=7
G= *_i32(a,uint32(l0)+20)
if G!=0{goto c
}
*_i32(a,uint32(l0)+20)=1
c:m.G0=b+16
return
f: *_i32(a,uint32(l0)+24)=9
*_i32(a,uint32(l0)+16)=0
o= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=o+1
goto g
a:return
h:Fn22863(m,d,9843598,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto d
i:H= *_i64(a,uint32(l0)+36)
B= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+8)=B
*_i64(a,uint32(b))=H
Fn22868(m,d,k,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto e
goto e
}
func Fn23310(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,c,n,o,p,q,g,r,s,t,u,v,h,w,i int32
var j,e,x,y,z,A,f,B,k,C,d int32
var D int64
l=m.G0
b=l-80
m.G0=b
c= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(c)+87))
if n!=0{d=7
goto b
}
o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(o))
if p!=0{goto d
}
q= *_i32(a,uint32(l0)+16)
g=q&7
if g!=0{goto e
}
v=int32(*_u8(a,uint32(c)+32))
if v&1!=0{goto f
}
i= *_i32(a,uint32(l1)+4)
if i!=0{goto g
}
j=9335841
h: *_i32(a,uint32(b)+32)=j
e=Fn23042(m,c,9521810,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l2==0{f=e
goto c
}
y=int32(*_u8(a,uint32(l2)))
if y==0{f=e
goto c
}
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=e
z=Fn23042(m,c,8633569,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=z
c:B= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(B))=f
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=147959
*_i32(a,uint32(b))=8713303
k=11
Fn22847(m,k,9158234,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=k
b: *_i32(a,uint32(l0)+12)=d
d:m.G0=b+80
return
e:D= *_i64(a,uint32(l1))
*_i32(a,uint32(b)+76)=l2
*_i64(a,uint32(b)+64)=D
r= *_i32(a,uint32(g<<2)+uint32(_consts[147]))
*_i32(a,uint32(b)+72)=r
s=Fn23042(m,c,8623033,b- -64)
a=m.M
t=m.ExcPending
if t==0{u= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(u))=s
d=1
goto b
}
a:return
f: *_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=147952
*_i32(a,uint32(b)+48)=8713303
h=11
Fn22847(m,h,9158234,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=h
goto b
g:j=i
goto h
}
func Fn23638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var i,j,c,k,g,d,l,v,w,n,x,o,y,h,z,p int32
var f,b,A,B,C,D,q,E,r,F,s,t,e,G,u int32
i=l3
j= *_i32(a,uint32(l0)+120)
if j!=0{goto c
}
c=l0
d:k= *_i32(a,uint32(c)+112)
g= *_i32(a,uint32(c)+108)
if 0<g{goto e
}
f:y= *_i32(a,uint32(c))
h=Fn23239(m,y,k,base.I64_extend_i32_s(g<<4+16))
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(c)+112)=h
if h!=0{goto g
}
*_i32(a,uint32(c)+108)=0
b= *_i32(a,uint32(c))
A=int32(*_u8(a,uint32(b)+87))
if A!=0{goto a
}
B=int32(*_u8(a,uint32(b)+88))
if B!=0{goto a
}
C=1
*_u8(a,uint32(b)+87)=uint8(C)
D= *_i32(a,uint32(b)+200)
if 0<D{goto h
}
i:q=0
*_u16(a,uint32(b)+308)=uint16(q)
E= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=E+1
r= *_i32(a,uint32(b)+268)
if r==q{goto a
}
Fn22913(m,r,8402340,0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
s= *_i32(a,uint32(b)+268)
*_i32(a,uint32(s)+12)=7
t= *_i32(a,uint32(s)+168)
if t==0{goto a
}
e=t
j: *_i32(a,uint32(e)+12)=7
G= *_i32(a,uint32(e)+40)
*_i32(a,uint32(e)+40)=G+1
u= *_i32(a,uint32(e)+168)
if u!=0{e=u
goto j
}
a:return
c:c=j
goto d
e:d=k
l=g
k:v= *_i32(a,uint32(d))
if v!=l1{goto l
}
w= *_i32(a,uint32(d+4))
if w==l2{n=d+8
x=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(n))=uint8(base.B2i32(x|i!=0))
return
}
l:o=l-1
if o!=0{d=d+16
l=o
goto k
}
goto f
b:return
g:p= *_i32(a,uint32(c)+108)
*_i32(a,uint32(c)+108)=p+1
f=h+p<<4
*_i32(a,uint32(f)+12)=l4
*_u8(a,uint32(f)+8)=uint8(i)
*_i32(a,uint32(f)+4)=l2
*_i32(a,uint32(f))=l1
return
h: *_i32(a,uint32(b)+296)=1
goto i
}
func Fn23651(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var g,d,k,c,l,n,b,o,p,q,r,s,t,u,v,w int32
var x,y,z,A,B,C,D,E,e,F,h,G,H,i,I,J int32
var j,f,K,L int32
_,_,_=z,B,G
g=l4
d= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0))
c=Fn22872(m,k,base.I64_extend_i32_u(g<<2+28))
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{goto b
}
e=0
*_i32(a,uint32(c)+20)=e
*_i32(a,uint32(c)+12)=e
*_i32(a,uint32(c)+4)=l5
*_i32(a,uint32(c))=e
*_u16(a,uint32(c)+26)=uint16(g)
F= *_i32(a,uint32(d)+108)
*_i32(a,uint32(c)+16)=F
if l6!=0{goto c
}
h=68
d:G=Fn23478(m,d,h,l1,l2,l3,c,-16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
i= *_i32(a,uint32(d)+108)
if 0<i{goto e
}
f:j= *_i32(a,uint32(l0)+120)
if j!=0{goto g
}
f=l0
h:K=int32(*_u16(a,uint32(f)+27))
L=K|2
*_u16(a,uint32(f)+27)=uint16(L)
i:return
a:return
b:n=int32(*_u8(a,uint32(l5)+4))
if n&16==0{goto i
}
b= *_i32(a,uint32(l0))
o= *_i32(a,uint32(b)+356)
if uint32(o)<=uint32(l5){goto j
}
p= *_i32(a,uint32(b)+348)
if uint32(p)<=uint32(l5){goto k
}
r= *_i32(a,uint32(b)+352)
if!(uint32(l5)<uint32(r)){s= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l5))=s
*_i32(a,uint32(b)+336)=l5
return
}
j:t= *_i32(a,uint32(b)+528)
if t!=0{goto l
}
v= *(*int32)(unsafe.Add(a,_consts[135]))
if v!=0{goto m
}
n:D= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[D].(func(*base.Module,int32))(m,l5)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
k:q= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l5))=q
*_i32(a,uint32(b)+344)=l5
return
l:Fn22852(m,b,l5)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
m:w= *(*int32)(unsafe.Add(a,_consts[142]))
x=m.T0[w].(func(*base.Module,int32)int32)(m,l5)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=28166848
A= *(*int32)(unsafe.Add(a,_consts[140]))
*(*int32)(unsafe.Add(a,_consts[140]))=A-x
B=28166884
C= *(*int32)(unsafe.Add(a,_consts[144]))
*(*int32)(unsafe.Add(a,_consts[144]))=C-1
goto n
c:h=67
goto d
e:I= *_i32(a,uint32(d)+104)
J=l6&46
*_u16(a,uint32(I+i*20-18))=uint16(J)
goto f
g:f=j
goto h
}
func Fn24141(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var t,b,i,j,k,d,u,l,v,w,x,e,y,z,A,n int32
var o,p,B,C,D,f,q,g,r,E,s,h,F,G int32
var c int64
t=m.G0
b=t-16
m.G0=b
i= *_i32(a,uint32(l3)+4)
j= *_i32(a,uint32(l1)+96)
k=i+j+8
d= *_i32(a,uint32(l3)+8)
if uint32(k)<=uint32(d){goto e
}
if d!=0{goto f
}
l=64
g:c=base.I64_extend_i32_s(l)
h:if uint64(c)<uint64(base.I64_extend_i32_u(k)){c=c<<1
goto h
}
v= *_i32(a,uint32(l3))
w=Fn22857(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto c
}
e=Fn22861(m,v,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if e==0{goto c
}
*_i32(a,uint32(l3))=e
*_u32(a,uint32(l3)+8)=uint32(c)
z= *_i32(a,uint32(l1)+96)
A= *_i32(a,uint32(l3)+4)
n=e
o=A
p=z
i: *_i64(a,uint32(n+o+p))=0
if l2==0{goto j
}
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+68)
if D==0{goto k
}
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l3
*_i64(a,uint32(b)+8)=0
Fn24136(m,l0,l1,b,15721)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+16
return
c: *_i32(a,uint32(l0)+44)=7
goto b
e:u= *_i32(a,uint32(l3))
n=u
o=i
p=j
goto i
f:l=d
goto g
a:return
j:Fn24136(m,l0,l1,l3,15695)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
k: *_i32(a,uint32(b))=l3
*_i32(a,uint32(b)+4)=l2
f=0
q= *_i32(a,uint32(l2))
if q<=f{h=f
goto d
}
g=l2+4
r=q
l:E= *_i32(a,uint32(g))
if E!=0{goto m
}
h=1
d: *_i32(a,uint32(b)+8)=h
Fn24136(m,l0,l1,b,15720)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
m:s=r-1
if s!=0{g=g+4
r=s
goto l
}
h=f
goto d
}
func Fn24375(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,df,B,a7,dg,f,a8,b5,ag,b6,a9,ah,E,F,Y,b7 int32
var b8,ai,b9,ba,bb,bc,bd,aj,be,ca,dh,ak,di,cb,d,bf int32
var u,g,cc,cd,l,j,dj,bg,al,ce,dk,bh,am,cf,dl,bi int32
var an,cg,dm,ch,bj,bk,ci,ao,Z,dn,bl,ap,do,bm,aq,dp int32
var bn,ar,dq,cj,bo,ck,as,at,G,H,I,dr,cl,cm,p,q int32
var v,aa,ds,bp,cn,bq,co,J,K,au,av,aw,cp,ax,cq,ay int32
var br,bs,az,bt,bu,cr,dt,y,aA,L,ab,du,C,N,bv,cs int32
var bw,aB,aC,aD,ct,cu,dv,aE,cv,dw,cw,dx,cx,dy,bx,by int32
var bz,cy,aF,dz,dA,bA,cz,b,cA,dB,r,dC,cB,cC,dD,cD int32
var dE,dF,bB,O,dG,h,bC,cE,aG,cF,bD,aH,P,Q,ac,cG int32
var cH,aI,cI,bE,bF,bG,bH,aJ,bI,cJ,dH,aK,dI,cK,e,bJ int32
var w,i,cL,cM,n,k,dJ,bK,aL,cN,dK,bL,aM,cO,dL,bM int32
var aN,cP,dM,cQ,bN,bO,cR,aO,ad,dN,bP,aP,dO,bQ,aQ,dP int32
var bR,aR,dQ,cS,bS,cT,aS,aT,R,S,T,dR,cU,cV,s,t int32
var x,ae,dS,bT,cW,bU,cX,U,V,aU,aV,aW,cY,aX,cZ,aY int32
var bV,bW,aZ,bX,bY,c0,dT,z,a0,W,af,dU,D,X,bZ,c1 int32
var b0,a1,a2,a3,c2,c3,dV,a4,c4,dW,c5,dX,c6,dY,b1,b2 int32
var b3,c7,a5,dZ,d0,b4,c8,c,c9,d1,o,d2,da,db,dc,d3 int32
var d4,a6 int32
var dd,d5,d6,de,d7,d8,d9,ea int64
A=0
df=m.G0
B=df-32
m.G0=B
a7=B+28
dg=m.G0
f=dg-16
m.G0=f
switch A{case 0:goto I
case 1:goto J
default:b= -1
}
a:m.G0=f+16
if 0<b{goto K
}
bB=B+12
O=0
dG=m.G0
h=dG-16
m.G0=h
switch int32(1){case 0:goto L
case 1:goto M
default:c= -1
}
b:m.G0=h+16
if c<=0{a6=43
goto u
}
c9=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(l2))=0
d1= *(*int32)(unsafe.Add(a,_consts[149]))
o=m.T0[d1].(func(*base.Module,int32,int32)int32)(m,1,c9+65)
a=m.M
d2=m.ExcPending
if d2!=0{goto v
}
if o==0{a6=27
goto u
}
da=o- -64
*_i32(a,uint32(o)+20)=da
*_i32(a,uint32(o)+24)=o+32
db=c9+1
if db!=0{goto N
}
O: *_i64(a,uint32(o)+4)=25769803778
*_i32(a,uint32(o)+16)=32
d9= *_i64(a,uint32(B)+12)
*_i64(a,uint32(o)+40)=d9
ea= *_i64(a,uint32(B)+20)
*_i64(a,uint32(o)+48)=ea
dc=8
d3=(l1<<(uint(dc)%32)|int32(uint32(l1)>>(uint(dc)%32)))&65535
*_u16(a,uint32(o)+34)=uint16(d3)
d4=2
*_u16(a,uint32(o)+32)=uint16(d4)
*_i32(a,uint32(l2))=o
P:a6=0
u:m.G0=B+32
return a6
J:dd=0
*_i64(a,uint32(f)+8)=dd
*_i64(a,uint32(f))=dd
ak=int32(*_u8(a,uint32(l0)))
if ak==0{b=ak
goto a
}
if ak==58{goto Q
}
cb=l0
R:d=cb
bf=ak
u=A
g=A
S:cc=255
cd=bf&cc
l=u+f
if uint32((bf-48)&cc)<10{goto w
}
j=0
switch cd-46{case 0:p=j
q=d
v=g
goto c
default:b=j
goto a
case 12:goto T
case 19,20,21,22,23,24,51,52,53,54,55,56:goto w
}
I:a8=0
*_u8(a,uint32(f))=uint8(a8)
b5=int32(*_u8(a,uint32(l0)))
if b5==a8{b=a8
goto a
}
ag=b5
b6=A
a9=l0+1
ah=A
E=f
F=A
U:if uint32((ag-48)&255)<=9{goto V
}
ba=0
if ag&255!=46{b=ba
goto a
}
if ah==0{b=ba
goto a
}
if F==4{b=ba
goto a
}
bb=0
*_u8(a,uint32(E)+1)=uint8(bb)
bc=bb
bd=E+1
aj=F
be=bb
x:ca=int32(*_u8(a,uint32(a9)))
if ca!=0{ag=ca
b6=bc
a9=a9+1
ah=be
E=bd
F=aj
goto U
}
if aj<4{b=0
goto a
}
dh= *_i32(a,uint32(f))
*_i32(a,uint32(a7))=dh
b=1
goto a
V:Y=0
b7=b6&255
if base.B2i32(b7==Y)&base.B2i32(ah!=Y)!=0{b=Y
goto a
}
b8=255
ai=b7*10+ag&b8-48
if uint32(b8)<uint32(ai){b=Y
goto a
}
*_u8(a,uint32(E))=uint8(ai)
if ah!=0{bc=ai
bd=E
aj=F
be=1
goto x
}
if 3<F{b=Y
goto a
}
b9=1
bc=ai
bd=E
aj=F+b9
be=b9
goto x
m:d5= *_i64(a,uint32(f)+8)
*_i64(a,uint32(a7)+8)=d5
d6= *_i64(a,uint32(f))
*_i64(a,uint32(a7))=d6
b=1
goto a
g:b=0
goto a
Q:di=int32(*_u8(a,uint32(l0)+1))
if di!=58{goto g
}
cb=l0+1
goto R
n:if N!=0{goto W
}
if C==16{goto m
}
goto g
X:C=u
N=u+f
goto n
h:if 14<uint32(u){goto g
}
du=int32(uint32(L)>>8)
*_u8(a,uint32(l))=uint8(du)
*_u8(a,uint32(l+1))=uint8(L)
C=u+2
N=ab
goto n
o:L=aA
ab=l
goto h
c:if 12<uint32(u){b=p
goto a
}
aa=0
ds=m.G0
bp=ds-16
*_u8(a,uint32(bp)+12)=uint8(aa)
cn=int32(*_u8(a,uint32(q)))
if cn==aa{y=aa
goto e
}
bq=q+1
co=aa
J=aa
K=bp+12
au=A
av=cn
Y:if uint32((av-48)&255)<=9{goto Z
}
ay=0
if au==ay{y=ay
goto e
}
if av!=46{y=ay
goto e
}
if J==4{y=ay
goto e
}
br=0
*_u8(a,uint32(K)+1)=uint8(br)
bs=br
az=J
bt=K+1
bu=br
y:cr=int32(*_u8(a,uint32(bq)))
if cr!=0{bq=bq+1
co=bs
J=az
K=bt
au=bu
av=cr
goto Y
}
if az<4{y=0
goto e
}
dt= *_i32(a,uint32(bp)+12)
*_i32(a,uint32(l))=dt
y=1
e:if y==0{b=p
goto a
}
C=u+4
N=v
goto n
aa:if ck!=46{b=j
goto a
}
p=j
q=Z
v=l
goto c
i:if 14<uint32(u){goto g
}
dr=int32(uint32(G)>>8)
*_u8(a,uint32(l))=uint8(dr)
*_u8(a,uint32(l+1))=uint8(G)
cl=u+2
cm=int32(*_u8(a,uint32(H)))
if cm!=0{d=H
bf=cm
u=cl
g=I
goto S
}
C=cl
N=I
goto n
T:if g!=0{b=j
goto a
}
ao=int32(*_u8(a,uint32(d)+1))
if ao==0{goto X
}
Z=d+1
if uint32((ao-48)&255)<10{goto z
}
switch ao&255-46{case 0:p=j
q=Z
v=l
goto c
default:b=j
goto a
case 19,20,21,22,23,24,51,52,53,54,55,56:goto z
}
w:dj=int32(*_u8(a,uint32(cd)+uint32(_consts[150])))
bg=dj&15
al=int32(*_u8(a,uint32(d)+1))
if al==0{L=bg
ab=g
goto h
}
if uint32((al-48)&255)<10{goto ab
}
ce=0
switch al&255-46{case 0:p=ce
q=d
v=g
goto c
default:b=ce
goto a
case 12:G=bg
H=d+2
I=g
goto i
case 19,20,21,22,23,24,51,52,53,54,55,56:}
ab:dk=int32(*_u8(a,uint32(al)+uint32(_consts[150])))
bh=dk&15|bg<<4
am=int32(*_u8(a,uint32(d)+2))
if am==0{L=bh
ab=g
goto h
}
if uint32((am-48)&255)<10{goto ac
}
cf=0
switch am&255-46{case 0:p=cf
q=d
v=g
goto c
default:b=cf
goto a
case 12:G=bh
H=d+3
I=g
goto i
case 19,20,21,22,23,24,51,52,53,54,55,56:}
ac:dl=int32(*_u8(a,uint32(am)+uint32(_consts[150])))
bi=dl&15|bh<<4
an=int32(*_u8(a,uint32(d)+3))
if an==0{L=bi
ab=g
goto h
}
if uint32((an-48)&255)<10{goto ad
}
cg=0
switch an&255-46{case 0:p=cg
q=d
v=g
goto c
default:b=cg
goto a
case 12:G=bi
H=d+4
I=g
goto i
case 19,20,21,22,23,24,51,52,53,54,55,56:}
ad:dm=int32(*_u8(a,uint32(an)+uint32(_consts[150])))
ch=dm&15|bi<<4
bj=int32(*_u8(a,uint32(d)+4))
if bj==0{L=ch
ab=g
goto h
}
bk=0
if uint32((bj-48)&255)<10{b=bk
goto a
}
ci=bj&255
if ci==58{goto ae
}
if ci==46{p=bk
q=d
v=g
goto c
}
b=bk
goto a
ae:G=ch
H=d+5
I=g
goto i
z:dn=int32(*_u8(a,uint32(ao)+uint32(_consts[150])))
bl=dn&15
ap=int32(*_u8(a,uint32(d)+2))
if ap==0{aA=bl
goto o
}
if uint32((ap-48)&255)<10{goto A
}
switch ap&255-46{case 0:p=j
q=Z
v=l
goto c
default:b=j
goto a
case 12:goto af
case 19,20,21,22,23,24,51,52,53,54,55,56:goto A
}
p:G=as
H=at
I=l
goto i
af:as=bl
at=d+3
goto p
A:do=int32(*_u8(a,uint32(ap)+uint32(_consts[150])))
bm=do&15|bl<<4
aq=int32(*_u8(a,uint32(d)+3))
if aq==0{aA=bm
goto o
}
if uint32((aq-48)&255)<10{goto ag
}
switch aq&255-46{case 0:p=j
q=Z
v=l
goto c
default:b=j
goto a
case 12:goto ah
case 19,20,21,22,23,24,51,52,53,54,55,56:}
ag:dp=int32(*_u8(a,uint32(aq)+uint32(_consts[150])))
bn=dp&15|bm<<4
ar=int32(*_u8(a,uint32(d)+4))
if ar==0{aA=bn
goto o
}
if uint32((ar-48)&255)<10{goto B
}
switch ar&255-46{case 0:p=j
q=Z
v=l
goto c
default:b=j
goto a
case 12:goto ai
case 19,20,21,22,23,24,51,52,53,54,55,56:goto B
}
ah:as=bm
at=d+4
goto p
B:dq=int32(*_u8(a,uint32(ar)+uint32(_consts[150])))
cj=dq&15|bn<<4
bo=int32(*_u8(a,uint32(d)+5))
if bo==0{aA=cj
goto o
}
if uint32((bo-48)&255)<10{b=j
goto a
}
ck=bo&255
if ck!=58{goto aa
}
as=cj
at=d+6
goto p
ai:as=bn
at=d+5
goto p
Z:aw=0
cp=co&255
if au&base.B2i32(cp==aw)!=0{y=aw
goto e
}
ax=av+cp*10-48
if 255<uint32(ax){y=aw
goto e
}
*_u8(a,uint32(K))=uint8(ax)
if au!=0{bs=ax
az=J
bt=K
bu=1
goto y
}
if 3<J{y=aw
goto e
}
cq=1
bs=ax
az=J+cq
bt=K
bu=cq
goto y
W:if C==16{goto g
}
bv=C+f-N
if bv<=0{goto m
}
cs=bv&3
bw=C+f
if uint32(N-bw)<=4294967292{goto aj
}
by=1
ak:bz=f-by+16
cy=cs
aF=bw-by
al:dz=int32(*_u8(a,uint32(aF)))
*_u8(a,uint32(bz))=uint8(dz)
dA=0
*_u8(a,uint32(aF))=uint8(dA)
bA=1
cz=cy-bA
if cz!=0{bz=bz-bA
cy=cz
aF=aF-bA
goto al
}
goto m
aj:aB= -1
am:aC=aB+f
aD=aB+(bw-4)
ct=4
cu=aD+ct
dv=int32(*_u8(a,uint32(cu)))
*_u8(a,uint32(aC+16))=uint8(dv)
aE=0
*_u8(a,uint32(cu))=uint8(aE)
cv=aD+3
dw=int32(*_u8(a,uint32(cv)))
*_u8(a,uint32(aC+15))=uint8(dw)
*_u8(a,uint32(cv))=uint8(aE)
cw=aD+2
dx=int32(*_u8(a,uint32(cw)))
*_u8(a,uint32(aC+14))=uint8(dx)
*_u8(a,uint32(cw))=uint8(aE)
cx=aD+1
dy=int32(*_u8(a,uint32(cx)))
*_u8(a,uint32(aC+13))=uint8(dy)
*_u8(a,uint32(cx))=uint8(aE)
bx=aB-ct
if bv&2147483644+bx!= -1{aB=bx
goto am
}
if cs==0{goto m
}
by=0-bx
goto ak
K:cA=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(l2))=0
dB= *(*int32)(unsafe.Add(a,_consts[149]))
r=m.T0[dB].(func(*base.Module,int32,int32)int32)(m,1,cA+49)
a=m.M
dC=m.ExcPending
if dC!=0{goto v
}
if r==0{a6=27
goto u
}
cB=r+48
*_i32(a,uint32(r)+20)=cB
*_i32(a,uint32(r)+24)=r+32
cC=cA+1
if cC!=0{goto an
}
ao: *_i32(a,uint32(r)+16)=16
*_i64(a,uint32(r)+4)=25769803777
dD= *_i32(a,uint32(B)+28)
*_i32(a,uint32(r)+36)=dD
cD=8
dE=(l1<<(uint(cD)%32)|int32(uint32(l1)>>(uint(cD)%32)))&65535
*_u16(a,uint32(r)+34)=uint16(dE)
dF=1
*_u16(a,uint32(r)+32)=uint16(dF)
*_i32(a,uint32(l2))=r
goto P
v:return 0
an:base.MemoryCopy(m,cB,l0,cC)
goto ao
M:de=0
*_i64(a,uint32(h)+8)=de
*_i64(a,uint32(h))=de
aK=int32(*_u8(a,uint32(l0)))
if aK==0{c=aK
goto b
}
if aK==58{goto ap
}
cK=l0
aq:e=cK
bJ=aK
w=O
i=O
ar:cL=255
cM=bJ&cL
n=w+h
if uint32((bJ-48)&cL)<10{goto C
}
k=0
switch cM-46{case 0:s=k
t=e
x=i
goto d
default:c=k
goto b
case 12:goto as
case 19,20,21,22,23,24,51,52,53,54,55,56:goto C
}
L:bC=0
*_u8(a,uint32(h))=uint8(bC)
cE=int32(*_u8(a,uint32(l0)))
if cE==bC{c=bC
goto b
}
aG=cE
cF=O
bD=l0+1
aH=O
P=h
Q=O
at:if uint32((aG-48)&255)<=9{goto au
}
bE=0
if aG&255!=46{c=bE
goto b
}
if aH==0{c=bE
goto b
}
if Q==4{c=bE
goto b
}
bF=0
*_u8(a,uint32(P)+1)=uint8(bF)
bG=bF
bH=P+1
aJ=Q
bI=bF
D:cJ=int32(*_u8(a,uint32(bD)))
if cJ!=0{aG=cJ
cF=bG
bD=bD+1
aH=bI
P=bH
Q=aJ
goto at
}
if aJ<4{c=0
goto b
}
dH= *_i32(a,uint32(h))
*_i32(a,uint32(bB))=dH
c=1
goto b
au:ac=0
cG=cF&255
if base.B2i32(cG==ac)&base.B2i32(aH!=ac)!=0{c=ac
goto b
}
cH=255
aI=cG*10+aG&cH-48
if uint32(cH)<uint32(aI){c=ac
goto b
}
*_u8(a,uint32(P))=uint8(aI)
if aH!=0{bG=aI
bH=P
aJ=Q
bI=1
goto D
}
if 3<Q{c=ac
goto b
}
cI=1
bG=aI
bH=P
aJ=Q+cI
bI=cI
goto D
q:d7= *_i64(a,uint32(h)+8)
*_i64(a,uint32(bB)+8)=d7
d8= *_i64(a,uint32(h))
*_i64(a,uint32(bB))=d8
c=1
goto b
j:c=0
goto b
ap:dI=int32(*_u8(a,uint32(l0)+1))
if dI!=58{goto j
}
cK=l0+1
goto aq
r:if X!=0{goto av
}
if D==16{goto q
}
goto j
aw:D=w
X=w+h
goto r
k:if 14<uint32(w){goto j
}
dU=int32(uint32(W)>>8)
*_u8(a,uint32(n))=uint8(dU)
*_u8(a,uint32(n+1))=uint8(W)
D=w+2
X=af
goto r
s:W=a0
af=n
goto k
d:if 12<uint32(w){c=s
goto b
}
ae=0
dS=m.G0
bT=dS-16
*_u8(a,uint32(bT)+12)=uint8(ae)
cW=int32(*_u8(a,uint32(t)))
if cW==ae{z=ae
goto f
}
bU=t+1
cX=ae
U=ae
V=bT+12
aU=O
aV=cW
ax:if uint32((aV-48)&255)<=9{goto ay
}
aY=0
if aU==aY{z=aY
goto f
}
if aV!=46{z=aY
goto f
}
if U==4{z=aY
goto f
}
bV=0
*_u8(a,uint32(V)+1)=uint8(bV)
bW=bV
aZ=U
bX=V+1
bY=bV
E:c0=int32(*_u8(a,uint32(bU)))
if c0!=0{bU=bU+1
cX=bW
U=aZ
V=bX
aU=bY
aV=c0
goto ax
}
if aZ<4{z=0
goto f
}
dT= *_i32(a,uint32(bT)+12)
*_i32(a,uint32(n))=dT
z=1
f:if z==0{c=s
goto b
}
D=w+4
X=x
goto r
az:if cT!=46{c=k
goto b
}
s=k
t=ad
x=n
goto d
l:if 14<uint32(w){goto j
}
dR=int32(uint32(R)>>8)
*_u8(a,uint32(n))=uint8(dR)
*_u8(a,uint32(n+1))=uint8(R)
cU=w+2
cV=int32(*_u8(a,uint32(S)))
if cV!=0{e=S
bJ=cV
w=cU
i=T
goto ar
}
D=cU
X=T
goto r
as:if i!=0{c=k
goto b
}
aO=int32(*_u8(a,uint32(e)+1))
if aO==0{goto aw
}
ad=e+1
if uint32((aO-48)&255)<10{goto F
}
switch aO&255-46{case 0:s=k
t=ad
x=n
goto d
default:c=k
goto b
case 19,20,21,22,23,24,51,52,53,54,55,56:goto F
}
C:dJ=int32(*_u8(a,uint32(cM)+uint32(_consts[150])))
bK=dJ&15
aL=int32(*_u8(a,uint32(e)+1))
if aL==0{W=bK
af=i
goto k
}
if uint32((aL-48)&255)<10{goto aA
}
cN=0
switch aL&255-46{case 0:s=cN
t=e
x=i
goto d
default:c=cN
goto b
case 12:R=bK
S=e+2
T=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
aA:dK=int32(*_u8(a,uint32(aL)+uint32(_consts[150])))
bL=dK&15|bK<<4
aM=int32(*_u8(a,uint32(e)+2))
if aM==0{W=bL
af=i
goto k
}
if uint32((aM-48)&255)<10{goto aB
}
cO=0
switch aM&255-46{case 0:s=cO
t=e
x=i
goto d
default:c=cO
goto b
case 12:R=bL
S=e+3
T=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
aB:dL=int32(*_u8(a,uint32(aM)+uint32(_consts[150])))
bM=dL&15|bL<<4
aN=int32(*_u8(a,uint32(e)+3))
if aN==0{W=bM
af=i
goto k
}
if uint32((aN-48)&255)<10{goto aC
}
cP=0
switch aN&255-46{case 0:s=cP
t=e
x=i
goto d
default:c=cP
goto b
case 12:R=bM
S=e+4
T=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
aC:dM=int32(*_u8(a,uint32(aN)+uint32(_consts[150])))
cQ=dM&15|bM<<4
bN=int32(*_u8(a,uint32(e)+4))
if bN==0{W=cQ
af=i
goto k
}
bO=0
if uint32((bN-48)&255)<10{c=bO
goto b
}
cR=bN&255
if cR==58{goto aD
}
if cR==46{s=bO
t=e
x=i
goto d
}
c=bO
goto b
aD:R=cQ
S=e+5
T=i
goto l
F:dN=int32(*_u8(a,uint32(aO)+uint32(_consts[150])))
bP=dN&15
aP=int32(*_u8(a,uint32(e)+2))
if aP==0{a0=bP
goto s
}
if uint32((aP-48)&255)<10{goto G
}
switch aP&255-46{case 0:s=k
t=ad
x=n
goto d
default:c=k
goto b
case 12:goto aE
case 19,20,21,22,23,24,51,52,53,54,55,56:goto G
}
t:R=aS
S=aT
T=n
goto l
aE:aS=bP
aT=e+3
goto t
G:dO=int32(*_u8(a,uint32(aP)+uint32(_consts[150])))
bQ=dO&15|bP<<4
aQ=int32(*_u8(a,uint32(e)+3))
if aQ==0{a0=bQ
goto s
}
if uint32((aQ-48)&255)<10{goto aF
}
switch aQ&255-46{case 0:s=k
t=ad
x=n
goto d
default:c=k
goto b
case 12:goto aG
case 19,20,21,22,23,24,51,52,53,54,55,56:}
aF:dP=int32(*_u8(a,uint32(aQ)+uint32(_consts[150])))
bR=dP&15|bQ<<4
aR=int32(*_u8(a,uint32(e)+4))
if aR==0{a0=bR
goto s
}
if uint32((aR-48)&255)<10{goto H
}
switch aR&255-46{case 0:s=k
t=ad
x=n
goto d
default:c=k
goto b
case 12:goto aH
case 19,20,21,22,23,24,51,52,53,54,55,56:goto H
}
aG:aS=bQ
aT=e+4
goto t
H:dQ=int32(*_u8(a,uint32(aR)+uint32(_consts[150])))
cS=dQ&15|bR<<4
bS=int32(*_u8(a,uint32(e)+5))
if bS==0{a0=cS
goto s
}
if uint32((bS-48)&255)<10{c=k
goto b
}
cT=bS&255
if cT!=58{goto az
}
aS=cS
aT=e+6
goto t
aH:aS=bR
aT=e+5
goto t
ay:aW=0
cY=cX&255
if aU&base.B2i32(cY==aW)!=0{z=aW
goto f
}
aX=aV+cY*10-48
if 255<uint32(aX){z=aW
goto f
}
*_u8(a,uint32(V))=uint8(aX)
if aU!=0{bW=aX
aZ=U
bX=V
bY=1
goto E
}
if 3<U{z=aW
goto f
}
cZ=1
bW=aX
aZ=U+cZ
bX=V
bY=cZ
goto E
av:if D==16{goto j
}
bZ=D+h-X
if bZ<=0{goto q
}
c1=bZ&3
b0=D+h
if uint32(X-b0)<=4294967292{goto aI
}
b2=1
aJ:b3=h-b2+16
c7=c1
a5=b0-b2
aK:dZ=int32(*_u8(a,uint32(a5)))
*_u8(a,uint32(b3))=uint8(dZ)
d0=0
*_u8(a,uint32(a5))=uint8(d0)
b4=1
c8=c7-b4
if c8!=0{b3=b3-b4
c7=c8
a5=a5-b4
goto aK
}
goto q
aI:a1= -1
aL:a2=a1+h
a3=a1+(b0-4)
c2=4
c3=a3+c2
dV=int32(*_u8(a,uint32(c3)))
*_u8(a,uint32(a2+16))=uint8(dV)
a4=0
*_u8(a,uint32(c3))=uint8(a4)
c4=a3+3
dW=int32(*_u8(a,uint32(c4)))
*_u8(a,uint32(a2+15))=uint8(dW)
*_u8(a,uint32(c4))=uint8(a4)
c5=a3+2
dX=int32(*_u8(a,uint32(c5)))
*_u8(a,uint32(a2+14))=uint8(dX)
*_u8(a,uint32(c5))=uint8(a4)
c6=a3+1
dY=int32(*_u8(a,uint32(c6)))
*_u8(a,uint32(a2+13))=uint8(dY)
*_u8(a,uint32(c6))=uint8(a4)
b1=a1-c2
if bZ&2147483644+b1!= -1{a1=b1
goto aL
}
if c1==0{goto q
}
b2=0-b1
goto aJ
N:base.MemoryCopy(m,da,l0,db)
goto O
}
func Fn24546(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,Z,b,aa,ab,ac,ad,w,ae,c,af,ag,ah,ai,x,g int32
var y,aj,ak,al,z,h,A,am,B,i,C,D,j,an,ao,k int32
var l,ap,e,E,aq,F,G,H,ar,I,J,K,L,as,N,n int32
var o,O,P,at,d,f,Q,p,au,R,S,q,r,T,U,av int32
var s,t,V,W,aw,X,ax,ay,az,aA,aB,aC,aD,aE,Y,aF int32
var aG,u int32
_,_=aB,aF
v=0
Z=m.G0
b=Z-192
m.G0=b
aa= *_i32(a,uint32(l0)+16)
ab= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[ab].(func(*base.Module,int32))(m,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[152]))
w=m.T0[ad].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l0)+16)=w
if w==0{goto h
}
c=Fn37934(m,l1,8685424)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if c==0{u=v
goto c
}
ag= *_i32(a,uint32(c)+68)
if ag<0{goto i
}
ai=Fn37920(m,c)
a=m.M
x= *_i32(a,uint32(c)+56)
if ai==0{g=x
goto d
}
Fn37921(m,c)
a=m.M
g=x
d:if g<0{goto j
}
y=g
k:aj=Fn14066(m,y,b+24)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!= -1{goto l
}
m:z=0
*_u8(a,uint32(b)+7)=uint8(z)
h=b+8
*_i32(a,uint32(h)+12)=4095
*_i32(a,uint32(h)+8)=z
*_i64(a,uint32(h))=0
n:A=Fn24430(m,b+8,c,b+7)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if A==0{goto o
}
p:Fn25153(m,b+8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Y=A
q:aF=Fn37923(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
u=Y
c:m.G0=b+192
return u
a:return 0
h:u=27
goto c
i:ah= *_i32(a,uint32(c)+56)
g=ah
goto d
j: *(*int32)(unsafe.Add(a,_consts[3]))=8
y= -1
goto k
l:al= *_i32(a,uint32(b)+48)
if al&61440==16384{Y=v
goto q
}
goto m
o:B= *_i32(a,uint32(b+8))
*_i32(a,uint32(b))=B
i=B
r:C=int32(*_u8(a,uint32(i)))
if base.B2i32(C!=32)&base.B2i32(C!=9)==0{goto s
}
j= *_i32(a,uint32(b))
an=int32(*_u8(a,uint32(j)))
if an==35{goto b
}
ao=Fn37997(m,j)
a=m.M
if uint32(ao)<2{goto b
}
*_i32(a,uint32(b)+188)=j
k=b+188
l=b+180
ap= *_i32(a,uint32(k))
*_i64(a,uint32(l))=0
e=0
t:E=e+ap
aq=int32(*_u8(a,uint32(E)))
F=32
if aq|F!=F{goto u
}
if e==0{goto v
}
ar= *_i32(a,uint32(k))
*_i32(a,uint32(l))=ar
*_i32(a,uint32(l)+4)=e
*_i32(a,uint32(k))=E
I=0
w:J=I
x:if J!=0{goto b
}
K=b+188
L= *_i32(a,uint32(K))
as=int32(*_u8(a,uint32(L)))
if as==32{goto y
}
N=5
z:if N!=0{goto b
}
n=b+188
o=b+172
O=17
P= *_i32(a,uint32(n))
*_i64(a,uint32(o))=0
at=int32(*_u8(a,uint32(P)))
if at!=34{goto A
}
d=P
f=0
B:Q=d+1
p=int32(*_u8(a,uint32(d)+1))
if p!=92{goto C
}
au=int32(*_u8(a,uint32(d)+2))
if au==0{q=f
r=Q
goto e
}
R=1
S=f+R
if uint32(O)<uint32(S){s=R
goto f
}
q=S
r=d+2
e:T=1
U=q+T
if uint32(U)<=uint32(O){d=r
f=U
goto B
}
s=T
f:t=s
g:if t!=0{goto b
}
V=b+188
W= *_i32(a,uint32(V))
aw=int32(*_u8(a,uint32(W)))
switch aw-10{case 0,3:goto D
default:X=6
}
E:if X!=0{goto b
}
ax= *_i32(a,uint32(b)+180)
ay= *_i32(a,uint32(b)+184)
az= *_i32(a,uint32(b)+172)
aA= *_i32(a,uint32(b)+176)
aB=Fn24547(m,l0,ax,ay,az,aA,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
b:aD=int32(*_u8(a,uint32(b)+7))
if aD!=1{goto n
}
goto p
s:D=i+1
*_i32(a,uint32(b))=D
i=D
goto r
u:G=1
H=e+G
if uint32(H)<=2048{e=H
goto t
}
I=G
goto w
v:J=2
goto x
y: *_i32(a,uint32(K))=L+1
N=0
goto z
A:t=3
goto g
F:av= *_i32(a,uint32(n))
*_i32(a,uint32(o))=av+1
*_i32(a,uint32(o)+4)=f
*_i32(a,uint32(n))=d+2
s=0
goto f
C:if p==0{goto G
}
if p==34{goto F
}
q=f
r=Q
goto e
G:t=4
goto g
D: *_i32(a,uint32(V))=W+1
X=0
goto E
}
func Fn24778(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,v,b,e,i,w,x,y,z,o,A,B,C,D,f,j int32
var p,c,k,E,q,r,s,t,F,G,H,I,J,u,l,g int32
var K,L,N,n,O,P,Q,R,S,T,U,d int32
h=0
v=m.G0
b=v-32
m.G0=b
*_i32(a,uint32(b)+20)=l2
if l2== -1{goto g
}
e=l0+256
i=Fn24535(m,e,b+20,4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if i==0{d=h
goto c
}
x=int32(*_u8(a,uint32(i)+68))
if x&1==0{goto f
}
y= *_i32(a,uint32(l0)+148)
if y==0{goto f
}
if l1==0{goto b
}
z=int32(*_u8(a,uint32(l1)+1075))
if z&64==0{goto b
}
o= *_i32(a,uint32(l1)+2064)
if o!=0{goto h
}
C= *(*int32)(unsafe.Add(a,_consts[153]))
if C<=0{goto b
}
i: *_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l3
Fn24494(m,l1,9542545,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:f=0
j=b+20
p=16408
*_u16(a,uint32(j)+4)=uint16(f)
if l0==f{goto d
}
if l0==0{goto d
}
c=int32(*_u16(a,uint32(l0)+84))
if c==0{goto j
}
k=c<<1
k:E=int32(*_u16(a,uint32(k+(l0+84))))
if p==E{goto d
}
q=k-2
if q!=0{k=q
goto k
}
if 14<uint32(c){goto d
}
r=c
l:s=1
*_u16(a,uint32(l0+r<<(uint(s)%32))+86)=uint16(p)
*_i32(a,uint32(j))=l0
t=c+s
*_u16(a,uint32(l0)+84)=uint16(t)
*_u16(a,uint32(j)+4)=uint16(t)
d:F= *_i32(a,uint32(l0)+152)
G= *_i32(a,uint32(i)+52)
H= *_i32(a,uint32(l0)+148)
I=m.T0[H].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,4,F,G)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
u=b+20
l=int32(*_u16(a,uint32(u)+4))
if l==0{goto e
}
g= *_i32(a,uint32(u))
if g==0{goto e
}
K= *_i32(a,uint32(g))
if K!=764702{goto e
}
L=int32(*_u16(a,uint32(g)+84))
if uint32(L)<uint32(l){goto e
}
N=l-1
*_u16(a,uint32(g)+84)=uint16(N)
e: *_i32(a,uint32(b)+28)=l2
n=Fn24535(m,e,b+28,4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if n!=0{goto m
}
n: *_i32(a,uint32(b)+20)=l2
Fn24534(m,e,b+20,4)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if I!= -1{d=f
goto c
}
S=int32(*_u16(a,uint32(l0)+488))
T=S|16
*_u16(a,uint32(l0)+488)=uint16(T)
d=11
c:m.G0=b+32
return d
g:d=h
goto c
a:return 0
f: *_i32(a,uint32(b)+20)=l2
Fn24534(m,e,b+20,4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=h
goto c
h:A= *_i32(a,uint32(o)+4)
if A<=0{goto b
}
B= *(*int32)(unsafe.Add(a,_consts[153]))
if 0<B{goto i
}
goto b
j:r=f
goto l
m:P=int32(*_u8(a,uint32(n)+68))
Q=P&254
*_u8(a,uint32(n)+68)=uint8(Q)
goto n
}
func Fn24851(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,l,c,n,o,p,q,d,e,r,s,t,f,u,v int32
var w,x,y,z,A,g,B,C,D,h,E,i,F,G,H,I int32
var J,K int32
var j,L int64
k=m.G0
b=k-16
m.G0=b
if l0==0{goto b
}
l=int32(*_u8(a,uint32(l0)+1075))
if l&64==0{goto b
}
c= *_i32(a,uint32(l0)+2064)
if c!=0{goto e
}
p= *(*int32)(unsafe.Add(a,_consts[154]))
if p<=0{goto b
}
f:Fn24498(m,l0,9554613,0)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
b:d=1
e=Fn24405(m,l0,d,d,b+15)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if e!=0{goto d
}
s=int32(*_u8(a,uint32(b)+15))
if s&1==0{goto d
}
t= *_i32(a,uint32(l0)+2164)
f=t&65536
if f!=0{goto g
}
L= *_i64(a,uint32(l0)+120)
Fn25142(m,l0,1,L)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
h:A=int32(*_u8(a,uint32(l0)+279))
if f!=0{goto i
}
g=8
j:B=A&231|g
*_u8(a,uint32(l0)+279)=uint8(B)
C=int32(*_u8(a,uint32(l1)+80))
D=C|2
*_u8(a,uint32(l1)+80)=uint8(D)
h=int32(*_u8(a,uint32(l1)+152))
if h==0{goto a
}
E=int32(*_u8(a,uint32(l0)+1075))
if E&64==0{goto a
}
i= *_i32(a,uint32(l0)+2064)
if i!=0{goto k
}
H= *(*int32)(unsafe.Add(a,_consts[154]))
if H<=0{goto a
}
l: *_i32(a,uint32(b)+4)=9237888
I= *_i32(a,uint32(h<<2)+uint32(_consts[155]))
*_i32(a,uint32(b))=I
Fn24498(m,l0,9158798,b)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
a:K=0
*_u8(a,uint32(l1)+152)=uint8(K)
d:m.G0=b+16
return e
e:n= *_i32(a,uint32(c)+4)
if n<=0{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[154]))
if 0<o{goto f
}
goto b
c:return 0
g:j= *_i64(a,uint32(l0)+1928)
if 0<=j{goto m
}
*_i64(a,uint32(l0)+1128)=0
w=int32(*_u8(a,uint32(l0)+1564))
x=w& -3
*_u8(a,uint32(l0)+1564)=uint8(x)
n:Fn25141(m,l0,1)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
goto h
m: *_i64(a,uint32(l0)+1128)=j
u=int32(*_u8(a,uint32(l0)+1564))
v=u|2
*_u8(a,uint32(l0)+1564)=uint8(v)
goto n
i:g=24
goto j
k:F= *_i32(a,uint32(i)+4)
if F<=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[154]))
if 0<G{goto l
}
goto a
goto a
}
func Fn25037(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,e,n,b,o,p,q,g,f,r,s,t,u,v,w,h int32
var x,y,z,A,B,i,C,D,E,j,c,F,k,G,H,I int32
var J,d int32
var K int64
l=m.G0
e=l-16
m.G0=e
n= *(*int32)(unsafe.Add(a,_consts[149]))
b=m.T0[n].(func(*base.Module,int32,int32)int32)(m,1,28)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b!=0{goto e
}
D= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[D].(func(*base.Module,int32))(m,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=27
if l0==0{d=j
goto b
}
c=j
c:F=int32(*_u8(a,uint32(l0)+1075))
if F&64==0{d=c
goto b
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto f
}
I= *(*int32)(unsafe.Add(a,_consts[156]))
if I<=0{d=c
goto b
}
g: *_i32(a,uint32(e)+4)=c
*_i32(a,uint32(e))=l2
Fn24495(m,l0,9102783,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=c
b:m.G0=e+16
return d
a:return 0
e: *_i32(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+12)=4
*_i32(a,uint32(b))=24605088
*_i32(a,uint32(b)+8)=b
p=int32(*_u8(a,uint32(l0)+279))
q=p&223
*_u8(a,uint32(l0)+279)=uint8(q)
g= *_i32(a,uint32(l0)+208)
if g!=0{goto h
}
i: *_i32(a,uint32(l0)+208)=b
x= *_i32(a,uint32(b))
y= *_i32(a,uint32(x)+20)
K=m.T0[y].(func(*base.Module,int32,int32)int64)(m,l0,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if K==0{goto d
}
A=int32(*_u8(a,uint32(l0)+1073))
if A&1==0{goto j
}
k:i=Fn25033(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if i!=0{c=i
goto c
}
d:c=0
goto c
h:f=g
l:r= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l0)+208)=r
s= *_i32(a,uint32(f))
t= *_i32(a,uint32(s)+12)
m.T0[t].(func(*base.Module,int32,int32))(m,l0,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[v].(func(*base.Module,int32))(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h= *_i32(a,uint32(l0)+208)
if h!=0{f=h
goto l
}
goto i
j:B=int32(*_u8(a,uint32(l0)+2165))
if B&32==0{goto d
}
goto k
f:G= *_i32(a,uint32(k)+4)
if G<=0{d=c
goto b
}
H= *(*int32)(unsafe.Add(a,_consts[156]))
if 0<H{goto g
}
d=c
goto b
}
func Fn25615(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,c,b,d,e,f,l,p,g,n,q,w,x,y,z,A int32
var B,h,C,D,E,i,F,r,G,H,o,j,I,J,K,s int32
var L,N,O,k,t,u int32
v=m.G0
c=v-48
m.G0=c
b=base.B2i32(l1==16571)|base.B2i32(l1==16572)
d=b&l5
if d!=0{goto e
}
e=0
f:if b!=0{goto g
}
f=0
h:l=l5&2
if int32(uint32(l)>>1)!=0{goto i
}
p=0
j:g=l4-(e|p)
if b!=0{goto k
}
n=0
l:q=1
if l5&q==0{h=q
goto d
}
if b==0{i=1
goto b
}
w= *_i32(a,uint32(l0))
x=Fn18045(m,w,19,1,c+15)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{h=x
goto d
}
z= *_i32(a,uint32(l0))
A=Fn18075(m,z,0,l3,4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=A
d:if l2|base.B2i32(b==0)!=0{i=h
goto b
}
if l==0{i=h
goto b
}
C= *_i32(a,uint32(l0))
D=Fn18045(m,C,17,f,l3+l4+n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i=D
b:if 0<g{goto m
}
o=i
n:if o!= -1{goto o
}
u=1
p:m.G0=c+48
return u
e:e=4
goto f
g:f=16
goto h
i:p=f
goto j
k:n= -16
goto l
a:return 0
m:F= *_i32(a,uint32(l0))
if d!=0{goto q
}
r=0
r:G=Fn18075(m,F,c+16|r,l3+e,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=G
goto n
q:r=4
goto r
o:if l==0{k=o
goto c
}
j=0
I= *_i32(a,uint32(l0))
J=Fn18075(m,I,j,j,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<0{k=j
goto c
}
s=0
if base.B2i32(b==s)|base.B2i32(l2==s)!=0{k=1
goto c
}
L= *_i32(a,uint32(l0))
N=Fn18045(m,L,16,f,l3+l4+n)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k=N
c:if g!=0{goto s
}
t:u=base.B2i32(k==0)
goto p
s:if d!=0{goto u
}
t=0
v:base.MemoryCopy(m,l3+e,c+16|t,g)
goto t
u:t=4
goto v
}
func Fn25621(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ai,aj,ak,b,h,al,am,e,n,o,p,an,I,ao,q,i int32
var J,K,L,r,N,O,s,t,P,Q,u,v,R,w,x,S int32
var y,z,T,U,V,W,X,Y,Z,aa,ap,A,ab,ac,B,ad int32
var C,D,ae,E,F,af,G,H,ag,ah,j,d,aq,ar,as,k int32
var at,au,av,l,c,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,f,aI,aJ,g int32
_=au
ai=m.G0
aj=m.G4
if ai-aj<65536{goto g
}
ak=m.G0
b=ak-16
m.G0=b
*_i32(a,uint32(b)+8)=0
h= -1
al=Fn18601(m,l1,8768921,b+8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al<=0{g=h
goto b
}
e= *_i32(a,uint32(b)+8)
n=0
o= *_i32(a,uint32(e)+4)
p=o-1
an=int32(*_u8(a,uint32(e)+16))
if an&4!=0{goto h
}
if o==0{goto i
}
ap= *_i32(a,uint32(e))
A= *_i32(a,uint32(ap+p<<2))
ab=0
ac=16
B=int32(uint32(A)>>(uint(ac)%32))
if B!=0{goto j
}
ad=ab
k:if B!=0{goto l
}
C=A
m:D=int32(uint32(C)>>8)
if D!=0{goto n
}
ae=0
o:if D!=0{goto p
}
E=C
q:F=int32(uint32(E)>>4)
if F!=0{goto r
}
af=0
s:if F!=0{goto t
}
G=E
u:H=int32(uint32(G)>>2)
if H!=0{goto v
}
ag=0
w:if H!=0{goto x
}
ah=G
y:j=p<<5|base.B2i32(A!=ab)|ad|ae|af|ag+base.B2i32(1<uint32(ah))
e:d=base.I32_div_s(j+7,int32(8))
*_i32(a,uint32(b)+12)=d
aq= *_i32(a,uint32(b)+8)
Fn17305(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if uint32(j+14)<15{g=h
goto b
}
as= *_i32(a,uint32(l0)+4)
k=m.T0[as].(func(*base.Module,int32,int32)int32)(m,d,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if k==0{g=h
goto b
}
switch l3-20{case 0:goto z
case 1,2,3,4,5,6,7,8,9,10,11:goto A
case 12:goto B
default:}
if l3==64{goto C
}
A:au=Fn25714(m,l0,-14,8824471)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
f=d
c: *_i32(a,uint32(l5))=f
*_i32(a,uint32(l4))=k
g=0
b:m.G0=b+16
return g
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:I= *_i32(a,uint32(e)+8)
if 0<I{goto D
}
Z=n
E:if o!=0{goto F
}
aa=0
G:j=aa
goto e
D:ao= *_i32(a,uint32(e))
q=ao
i=p
J=n
K=I
L=n
H:if i!=0{goto I
}
r= -1
J:N=0
O=16
s= *_i32(a,uint32(q))
t=int32(uint32(s)>>(uint(O)%32))
if t!=0{goto K
}
P=N
L:Q=0
if t!=0{goto M
}
u=s
N:v=int32(uint32(u)>>8)
if v!=0{goto O
}
R=Q
P:if v!=0{goto Q
}
w=u
R:x=int32(uint32(w)>>4)
if x!=0{goto S
}
S=0
T:if x!=0{goto U
}
y=w
V:z=int32(uint32(y)>>2)
if z!=0{goto W
}
T=0
X:if z!=0{goto Y
}
U=y
Z:if i!=0{goto aa
}
V=P|base.B2i32(s!=Q)|R|S|T+base.B2i32(1<uint32(U))
ab:W=(r^-1)&32+J+V
X=1
Y=K-X
if Y!=0{q=q+4
i=i-X
J=W
K=Y
L=r
goto H
}
Z=W
goto E
I:r=L
goto J
K:P=O
goto L
M:u=t
goto N
O:R=8
goto P
Q:w=v
goto R
S:S=4
goto T
U:y=x
goto V
W:T=2
goto X
Y:U=z
goto Z
aa:V=N
goto ab
F:aa=Z
goto G
i:j=0
goto e
j:ad=ac
goto k
l:C=B
goto m
n:ae=8
goto o
p:E=D
goto q
r:af=4
goto s
t:G=F
goto u
v:ag=2
goto w
x:ah=H
goto y
ac:aI= *_i32(a,uint32(l0)+12)
m.T0[aI].(func(*base.Module,int32,int32))(m,k,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
g=h
goto b
d:if l==0{f=d
goto c
}
c=Fn18625(m,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if c==0{f=d
goto c
}
ax=Fn18648(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<=0{goto f
}
az=Fn19386(m,c,1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az<=0{goto f
}
aB=Fn18638(m,c,l)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if 0<aB{goto ad
}
f:Fn18622(m,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
f=d
goto c
C:l=24236892
goto d
z:l=24236220
goto d
B:l=24236444
goto d
ad:aE=Fn18650(m,c,k,b+12,l2,l3)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn18622(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aE==0{goto ac
}
aH= *_i32(a,uint32(b)+12)
f=aH
goto c
}
func Fn25630(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,B,b,C,D,E,j,F,G,H,I,J,K,k,L,N int32
var O,P,Q,l,R,S,T,t,U,V,W,c,f,n,X,u int32
var o,v,p,q,w,x,y,Y,e,g,Z,aa,z,ab,ac,ad int32
var ae,r,af,h,ag,ah,i,A,ai,d int32
_,_,_,_,_,_,_=D,I,L,P,S,V,Z
s=0
B=m.G0
b=B-16
m.G0=b
C= *(*int32)(unsafe.Add(a,_consts[157]))
if C==s{goto g
}
h: *_i32(a,uint32(l0))=0
j=Fn17250(m,l2,8685424)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if j!=0{goto i
}
j:k=0
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+8)=k
if l1==k{goto k
}
O= *(*int32)(unsafe.Add(a,_consts[157]))
if O==0{goto l
}
m:l=Fn37934(m,l2,8685424)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if l==0{goto n
}
t=Fn25739(m,l1,l3,l,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn37923(m,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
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
X= *_i32(a,uint32(c))
u=n+X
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
Y= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=Y+y
e=0
c:if e==0{goto o
}
d:Z=Fn25714(m,l1,-14,9002659)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d= -1
b:m.G0=b+16
return d
g:D=28167996
E= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=E+1
goto h
a:return 0
i:G=Fn19137(m,j,16573,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0))=G
I=Fn17198(m,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0))
if K!=0{d=s
goto b
}
goto j
k:L=Fn25714(m,0,-14,9050870)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d= -1
goto b
l:P=28167996
Q= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=Q+1
goto m
n:S=Fn25714(m,l1,-16,8944682)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d= -1
goto b
p:z= -1
ab=Fn37997(m,g)
a=m.M
if ab!=19{i=z
goto e
}
ac=Fn37990(m,g,9375740)
a=m.M
if ac==0{r=415
goto f
}
ad=Fn37990(m,g,9390208)
a=m.M
if ad==0{r=715
goto f
}
ae=Fn37990(m,g,9422859)
a=m.M
if ae!=0{i=z
goto e
}
r=716
f:af= *_i32(a,uint32(b)+8)
h=0
ag=Fn25620(m,l1,r,af,h,h,h,h,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i=ag
e:A= *_i32(a,uint32(b)+8)
if A==0{d=i
goto b
}
Fn25726(m,l1,A)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=i
goto b
o:g= *_i32(a,uint32(b)+12)
if g!=0{goto p
}
goto d
goto d
}
func Fn25975(m*base.Module,l0 int32){a:=m.M
var T,e,U,b,c,r,f,s,t,V,g,W,X,Y,h,u int32
var v,i,w,Z,x,aa,y,ab,z,d,A,j,B,C,ac,k int32
var ad,ae,af,l,D,E,F,ag,n,G,o,ah,p,H,ai,q int32
var I,J,aj,K int32
var L,N,O,P,Q,R,S int64
T= *_i32(a,uint32(l0)+8)
if T!=0{e=0
for{U= *_i32(a,uint32(l0))
b= *_i32(a,uint32(U+e<<2))
c=b+92
r= *_i32(a,uint32(b)+100)
if r!=0{f=24
s=r
t=0
for{V= *_i32(a,uint32(c))
g=V+f
W= *_i32(a,uint32(g-20))
if W!=0{X= *_i32(a,uint32(g))
Fn38023(m,X)
a=m.M
*_i64(a,uint32(g))=0
Y= *_i32(a,uint32(b)+100)
h=Y
}else{h=s
}
u=t+1
if uint32(u)<uint32(h){f=f+72
s=h
t=u
continue
}
break
break
}
}else{}
v= *_i32(a,uint32(c))
if v!=0{Fn38023(m,v)
a=m.M
}else{}
L=0
*_i64(a,uint32(c)+8)=L
*_i64(a,uint32(c))=L
i=b+108
w= *_i32(a,uint32(i))
if w!=0{Fn38023(m,w)
a=m.M
}else{}
N=0
*_i64(a,uint32(i)+8)=N
*_i64(a,uint32(i))=N
Z= *_i32(a,uint32(b)+132)
if Z!=0{x=b+124
aa= *_i32(a,uint32(x))
Fn38023(m,aa)
a=m.M
*_i64(a,uint32(x))=0
}else{}
Fn38023(m,b)
a=m.M
y=e+1
ab= *_i32(a,uint32(l0)+8)
if uint32(y)<uint32(ab){e=y
continue
}
break
break
}
}else{}
z= *_i32(a,uint32(l0))
if z!=0{Fn38023(m,z)
a=m.M
}else{}
O=0
*_i64(a,uint32(l0)+8)=O
*_i64(a,uint32(l0))=O
d=l0+16
A= *_i32(a,uint32(l0)+24)
if A!=0{j=24
B=A
C=0
for{ac= *_i32(a,uint32(d))
k=ac+j
ad= *_i32(a,uint32(k-20))
if ad!=0{ae= *_i32(a,uint32(k))
Fn38023(m,ae)
a=m.M
*_i64(a,uint32(k))=0
af= *_i32(a,uint32(l0)+24)
l=af
}else{l=B
}
D=C+1
if uint32(D)<uint32(l){j=j+72
B=l
C=D
continue
}
break
break
}
}else{}
E= *_i32(a,uint32(d))
if E!=0{Fn38023(m,E)
a=m.M
}else{}
P=0
*_i64(a,uint32(d)+8)=P
*_i64(a,uint32(d))=P
F=l0+32
ag= *_i32(a,uint32(F))
Fn38023(m,ag)
a=m.M
*_i64(a,uint32(F))=0
n=l0- -64
G= *_i32(a,uint32(n))
if G!=0{Fn38023(m,G)
a=m.M
}else{}
Q=0
*_i64(a,uint32(n)+8)=Q
*_i64(a,uint32(n))=Q
o=l0+48
ah= *_i32(a,uint32(l0)+56)
if ah!=0{p=8
H=0
for{ai= *_i32(a,uint32(l0)+48)
q=ai+p
I= *_i32(a,uint32(q))
if I!=0{Fn38023(m,I)
a=m.M
}else{}
R=0
*_i64(a,uint32(q)+8)=R
*_i64(a,uint32(q))=R
J=H+1
aj= *_i32(a,uint32(l0)+56)
if uint32(J)<uint32(aj){p=p+24
H=J
continue
}
break
break
}
}else{}
K= *_i32(a,uint32(o))
if K!=0{Fn38023(m,K)
a=m.M
}else{}
S=0
*_i64(a,uint32(o)+8)=S
*_i64(a,uint32(o))=S
Fn38023(m,l0)
a=m.M
return
}
func Fn27224(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,L,e,N,d,O,z,A,t,P,B,Q,j,k,R,u int32
var C,v,f,w,i,D,x,E,F,l,n,G,H,S,I,y int32
var T,J,K,U,g,o,h,p,V,W,X,Y,q,r,s,b int32
_,_=V,X
c=0
L=m.G0
e=L-32
m.G0=e
if l3!=0{goto f
}
g:d= *_i32(a,uint32(l2))
if d==0{b=c
goto a
}
O=int32(*_u8(a,uint32(d)))
if O!=45{b=c
goto a
}
z= *_i32(a,uint32(l1))
if z==0{goto d
}
A=1
t=d+A
P=Fn37990(m,t,z)
a=m.M
if P!=0{goto d
}
B= *_i32(a,uint32(l1)+8)
if B==0{goto h
}
Q= *_i32(a,uint32(l2)+4)
g=Q
o=B
h=t
p=2
i:if o== -1{q=g
r=p
s=h
goto b
}
if g!=0{goto e
}
if o==0{goto e
}
if l3==0{b=c
goto a
}
*_i32(a,uint32(e))=h
V=Fn37958(m,l3,200,9795213,e)
a=m.M
W=m.ExcPending
if W!=0{goto j
}
b=c
a:m.G0=e+32
return b
f:N=0
*_u8(a,uint32(l3))=uint8(N)
goto g
b: *_i32(a,uint32(l0)+16)=l1
*_i32(a,uint32(l0)+12)=r
*_i32(a,uint32(l0)+8)=q
*_i32(a,uint32(l0)+4)=s
*_i32(a,uint32(l0))=l2
b=1
goto a
d:j= *_i32(a,uint32(l1)+4)
if j==0{b=c
goto a
}
k=Fn37997(m,j)
a=m.M
R=int32(*_u8(a,uint32(d)+1))
if R!=45{b=c
goto a
}
u=d+2
if k==0{goto k
}
C=int32(*_u8(a,uint32(u)))
if C==0{goto l
}
v=d+3
f=j
w=k-1
i=C
m:D=int32(*_u8(a,uint32(f)))
if i!=D{l=f
n=i
goto c
}
if D==0{l=f
n=i
goto c
}
if w==0{l=f
n=i
goto c
}
x=1
E=f+x
F=int32(*_u8(a,uint32(v)))
if F!=0{v=v+x
f=E
w=w-x
i=F
goto m
}
l=E
n=0
c:G=l
H=n
n:S=int32(*_u8(a,uint32(G)))
I=H-S
o:if I!=0{b=c
goto a
}
y=int32(*_u8(a,uint32(d+k+2)))
T=base.B2i32(y==61)
if y!=0{goto p
}
J=1
q:if J==0{b=c
goto a
}
if y==61{goto r
}
K=0
s:U= *_i32(a,uint32(l1)+8)
g=K
o=U
h=u
p=1
goto i
h:q=0
r=A
s=t
goto b
k:I=0
goto o
l:G=j
H=0
goto n
p:J=T
goto q
r:K=k+u+1
goto s
e:if g==0{q=g
r=p
s=h
goto b
}
if o!=0{q=g
r=p
s=h
goto b
}
if l3==0{b=c
goto a
}
*_i32(a,uint32(e)+16)=h
X=Fn37958(m,l3,200,9795250,e+16)
a=m.M
Y=m.ExcPending
if Y==0{b=c
goto a
}
j:return 0
}
func Fn27408(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,e,i,j,k,t,C,b,D,E,l,F,G,u,H,I int32
var n,v,w,x,y,z,o,p,q,c,f,r,J,K,g,h int32
var L,A,N,O,P,d,B int32
s=0
e= *_i32(a,uint32(l1))
if e==s{return 8
}
i= *_i32(a,uint32(e))
j= *_i32(a,uint32(e)+8)
k= -1
t= *_i32(a,uint32(e)+4)
C= *_i32(a,uint32(l0)+2824)
b= *_i32(a,uint32(C)+228)
D= *_i32(a,uint32(b)+uint32(_consts[158]))
if t!=D{d=k
}else{if i==0{d=k
}else{E= *_i32(a,uint32(b)+uint32(_consts[159]))
if j!=E{d=k
}else{l= *_i32(a,uint32(b)+uint32(_consts[160]))
F= *_i32(a,uint32(b)+uint32(_consts[161]))
G= *_i32(a,uint32(b)+uint32(_consts[162]))
u=t*j
if u!=0{H= *_i32(a,uint32(b)+uint32(_consts[163]))
base.MemoryFill(m,i,base.B2i32(H==0),u)
}else{}
I= *_i32(a,uint32(b)+uint32(_consts[163]))
if I==0{d=0
}else{n=0
v=F>>2
if n<v{w=v
}else{w=n
}
x=l>>2
y=0
if y<x{z=x
}else{z=y
}
o=i
p=s
q=G
for{if p==w{d=n
break
}
c=q
f=o
r=z
for{if r!=0{J=int32(*_u8(a,uint32(f)))
K=int32(*_u8(a,uint32(c)))
g=7
h=1
L=int32(*_u8(a,uint32(c+h)))
A=c+l
N=int32(*_u8(a,uint32(A)))
O=int32(*_u8(a,uint32(A+h)))
P=J|(base.B2i32(K!=g)|base.B2i32(L!=g)|base.B2i32(N!=g)|base.B2i32(O!=g))
*_u8(a,uint32(f))=uint8(P)
c=c+2
f=f+h
r=r-h
continue
}
break
break
}
o=o+j
p=p+1
q=q+l<<1
continue
break
}
}
}
}
}
if d!=0{B=8
}else{B=0
}
return B
}
func Fn27470(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var H,c,k,f,l,n,d,o,g,h,p,q,i,r,e,I int32
var s,j,t,J int32
var u,v,w,x,b,y,z,A,B,C,D,E,F,G int64
H= *_i32(a,uint32(l0)+28)
if H==0{goto b
}
c:return
b:c=15-(base.I32_clz(l2)^31)
k=int32(*_i16(a,uint32(l0)+26))
f=c+k
if 40<=f{goto d
}
G=l1
t=f
e: *_u16(a,uint32(l0)+26)=uint16(t)
J=l2<<(uint(c)%32)
*_u16(a,uint32(l0)+24)=uint16(J)
*_i64(a,uint32(l0)+16)=G<<(uint(base.I64_extend_i32_u(c))%64)
goto c
d:l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+8)
if uint32(n)<uint32(d+8){goto f
}
h=l
g:p=3
q=(int32(uint32(f)>>(uint(p)%32))+1)&255
i=q<<(uint(p)%32)
r=k-i
u=base.I64_extend_i32_u(r+24)
v=int64(uint64(l1)>>(uint(u)%64))
w=1
x=w<<(uint(base.I64_extend_i32_u(i))%64)
b=v&(x-w)
y=56
z=65280
A=40
B=16711680
C=24
D=4278190080
E=8
*_i64(a,uint32(h+d))=int64(uint64(b<<(uint(y)%64)|b&z<<(uint(A)%64)|(b&B<<(uint(C)%64)|b&D<<(uint(E)%64))|(int64(uint64(b)>>(uint(E)%64))&D|int64(uint64(b)>>(uint(C)%64))&B|(int64(uint64(b)>>(uint(A)%64))&z|int64(uint64(b)>>(uint(y)%64)))))>>(uint(base.I64_extend_i32_u(64-i))%64))
F= -1
if v&x!=0{goto h
}
a: *_i32(a,uint32(l0)+8)=q+d
G=l1&(F<<(uint(u)%64)^F)
t=c+r
goto e
f:o=n<<1+8
g=Fn38025(m,l,o)
a=m.M
if g!=0{*_i32(a,uint32(l0)+4)=o
*_i32(a,uint32(l0))=g
h=g
goto g
}
*_i32(a,uint32(l0)+28)= -1
return
h:e=h+(d-1)
i:I=int32(*_u8(a,uint32(e)))
s=1
j=I+s
*_u8(a,uint32(e))=uint8(j)
if j&255!=j{e=e-s
goto i
}
goto a
goto a
}
func Fn28562(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,d,C,e,n,D,E,o,F,p,q,r,s,t,u,v float64
var w float64
var x,G,b,f,y,g,h,i,H,I,z,A,c,j,k,J int32
var B,K,L int32
l=float64(0)
x=Fn28548(m,l0)
a=m.M
G=m.ExcPending
if G!=0{return 0
}
*_i64(a,uint32(l0)+72)=4607182418800017408
if x!=0{b= *_i32(a,uint32(l0)+12)
f=b-l1
y=0
if y<f{g=f
}else{g=y
}
h=g
i=0
d=l
for{if h!=0{H= *_i32(a,uint32(l0))
C= *_f64(a,uint32(H+i))
I= *_i32(a,uint32(l0)+64)
h=h-1
i=i+(b<<3+8)
d=base.F64_add(d,base.F64_div(C,base.F64_convert_i32_s(I)))
continue
}
break
break
}
z=3
A=b<<(uint(z)%32)
c=0
j=A-8
k=g
e=l
for{if k!=0{J= *_i32(a,uint32(l0)+4)
n= *_f64(a,uint32(J+c))
B= *_i32(a,uint32(l0)+8)
if l1!=0{K= *_i32(a,uint32(l0))
D= *_f64(a,uint32(K+j))
E= *_f64(a,uint32((b-1)<<(uint(z)%32)+B))
o=base.F64_sub(n,base.F64_mul(D,E))
}else{o=n
}
F= *_f64(a,uint32(c+B))
L= *_i32(a,uint32(l0)+64)
c=c+8
j=j+A
k=k-1
e=base.F64_add(e,base.F64_div(base.F64_mul(o,F),base.F64_convert_i32_s(L)))
continue
}
break
break
}
p=base.F64_div(d,base.F64_convert_i32_s(f))
q=base.F64_sub(p,e)
r=float64(1e-06)
if base.F64_gt(q,r)!=0{s=q
}else{s=r
}
t=base.F64_div(p,s)
u=base.F64_sqrt(t)
if base.F64_lt(u,float64(1))!=0{v=float64(1)
}else{v=u
}
if base.F64_gt(t,float64(1e-06))!=0{w=v
}else{w=float64(1)
}
*_f64(a,uint32(l0)+72)=w
}else{}
return x
}
func Fn29304(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var t,b,k,u,v,d,w,f,x,y,z,A,B,C,D,E int32
var F,G,H,I,e,g,h,c,J,l,K,L,n,N,O,P int32
var Q,i,o,p,q,R,r,S,j,s int32
t=m.G0
b=t-48
m.G0=b
k= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(l0)+44)
d=v+l7*136
w= *_i32(a,uint32(l9))
f=3
x= *_i32(a,uint32(d+w<<(uint(f)%32))+4)
*_i32(a,uint32(b)+44)=l4
*_i32(a,uint32(b)+32)=l4+x
y= *_i32(a,uint32(l9)+4)
z= *_i32(a,uint32(d+y<<(uint(f)%32))+4)
*_i32(a,uint32(b)+36)=l4+z
A= *_i32(a,uint32(l9)+8)
B= *_i32(a,uint32(d+A<<(uint(f)%32))+4)
*_i32(a,uint32(b)+40)=l4+B
C= *_i32(a,uint32(k))
D= *_i32(a,uint32(k)+16)
E= *_i32(a,uint32(u)+16)
F= *_i32(a,uint32(l0)+140)
m.T0[F].(func(*base.Module,int32,int32,int32,int32,int32))(m,C,D,b+32,E,b+16)
a=m.M
G=m.ExcPending
if G!=0{return
}
H=int32(*_u16(a,uint32(l3)+2))
I=int32(*_u16(a,uint32(l3)))
e=0
g=l9
h=b+16
for{if e==3{break
}
L= *_i32(a,uint32(g))
n=d+L<<3
N=int32(*_u16(a,uint32(n)))
O=N+I
*_u16(a,uint32(b)+12)=uint16(O)
P=int32(*_u16(a,uint32(n)+2))
Q=P+H
*_u16(a,uint32(b)+14)=uint16(Q)
i= *_i32(a,uint32(h))
o=b+12
p=0
q= *_i32(a,uint32(l5))
if uint32(q)<=uint32(i){j=p
}else{R=Fn29270(m,o,l1)
a=m.M
r=R+i
if uint32(q)<=uint32(r){j=p
}else{if l6!=0{*_i32(a,uint32(l6))=i
}else{}
*_i32(a,uint32(l5))=r
S= *_i32(a,uint32(o))
*_i32(a,uint32(l2))=S
j=1
}
}
if j!=0{*_i32(a,uint32(l8))=e
}else{}
s=4
e=e+1
g=g+s
h=h+s
continue
break
}
if l10==0{}else{c=0
for{if c==12{break
}
J= *_i32(a,uint32(c+l9))
l=4
K= *_i32(a,uint32(b+16+c))
*_i32(a,uint32(l10+J<<2+l))=K
c=c+l
continue
break
}
}
m.G0=b+48
return
}
func Fn29462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int64{a:=m.M
var e,D,s,t,E,u,f,v,w,g,b,c,F,d,G,h int32
var x,y,z,A,i,j,k,l,n,o,H,I,B,C int32
var p,q,r int64
e=0
D=int32(*_u8(a,uint32(l5)+uint32(_consts[164])))
s=2
t=D+s
E=int32(*_u8(a,uint32(l5)+uint32(_consts[165])))
u=E+s
f=1
if e<l4{v=l4
}else{v=e
}
w=int32(*_u8(a,uint32(l5)+uint32(_consts[166])))
g=int32(*_u8(a,uint32(l5)+uint32(_consts[167])))
b=e
c=l3
p=0
for{if b!=v{F=int32(*_u8(a,uint32(c)))
d=1
G=int32(*_u8(a,uint32(c+d)))
h=0
if h<w{x=w
}else{x=h
}
y=0
if y<g{z=g
}else{z=y
}
A=1
i=l0<<(uint(f)%32)+l1*l7<<(uint(f)%32)+l8<<(uint(f)%32)+F<<(uint(t)%32)*l1<<(uint(d)%32)+G<<(uint(u)%32)<<(uint(d)%32)
j=l2+b<<(uint(t+u)%32)<<(uint(d)%32)
k=h
q=0
for{if k!=x{l=z
r=q
n=j
o=i
for{if l!=0{H=int32(*_u16(a,uint32(o)))
I=int32(*_u16(a,uint32(n)))
B=H-I
C=2
l=l-1
r=r+base.I64_extend_i32_u(B*B)
n=n+C
o=o+C
continue
}
break
break
}
i=i+l1<<(uint(A)%32)
j=j+g<<(uint(A)%32)
k=k+1
q=r
continue
}
break
break
}
b=b+1
c=c+2
p=q+p
continue
}
break
break
}
return int64(uint64(p)>>(uint(base.I64_extend_i32_u(l6<<1))%64))
}
func Fn29509(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,R,i,S,p,T,q,U,V,W,X,Y,Z,c,aa,ab int32
var ac,ad,r,j int32
var s,t,u,v,w,x,k,y,b,e,z,f,l,A,B,C int64
var n,o,g,D,E,d,F,G,H,I,J int64
var ae,K,L,N,O,P,Q float64
h= *_i32(a,uint32(l0)+uint32(_consts[168]))
R= *_i32(a,uint32(l0)+uint32(_consts[169]))
switch R{case 0,2:s=base.I64_extend_i32_s(h)
i= *_i32(a,uint32(l0))
S= *_i32(a,uint32(i)+uint32(_consts[170]))
p= *_i32(a,uint32(S)+12)
if p!=0{ae= *_f64(a,uint32(p)+184)
K=ae
}else{K=float64(0)
}
T= *_i32(a,uint32(l0)+uint32(_consts[171]))
L=base.F64_sub(K,base.F64_convert_i32_u(T))
if base.F64_ge(L,float64(16))!=0{N=float64(16)
}else{N=L
}
q=base.I32_trunc_sat_f64_s(N)
if 0<q{t= *_i64(a,uint32(i)+uint32(_consts[172]))
u=base.I64_div_s(t,base.I64_extend_i32_u(q))
v=u>>63
w=u^v-v
U=base.I32_div_s(h,int32(2))
x=base.I64_extend_i32_s(U)
if w<x{k=w
}else{k=x
}
if t<0{y=0-k
}else{y=k
}
b=y+s
}else{b=s
}
V=int32(*_u8(a,uint32(l0)+uint32(_consts[173])))
W= *_i32(a,uint32(l0))
X=int32(*_u8(a,uint32(l0)+uint32(_consts[174])))
Y=int32(*_u8(a,uint32(W+X)+256))
if base.B2i32(V&253==0)|base.B2i32(Y&254==2)!=0{d=b
}else{e= *_i64(a,uint32(i)+uint32(_consts[175]))
if e==0{d=b
}else{Z= *_i32(a,uint32(l0)+uint32(_consts[176]))
if Z!=0{d=b
}else{*_i32(a,uint32(l0)+uint32(_consts[177]))=1
z=int64(*_i32(a,uint32(l0)+uint32(_consts[178])))
if z<b{f=b
}else{f=z
}
if e<f{l=e
}else{l=f
}
A=8
B=base.I64_div_s(f,A)
C=base.I64_div_s(e,A)
if C<B{n=B
}else{n=C
}
if l<n{o=l
}else{o=n
}
if 2147483647<=o{g=2147483647
}else{g=o
}
*_u32(a,uint32(l0)+uint32(_consts[179]))=uint32(g)
D=0
if D<g{E=g
}else{E=D
}
d=E+b
}
}
}
F=2147483647
if F<=d{G=F
}else{G=d
}
c=base.I32_wrap_i64(G)
default:c=h
}
*_i32(a,uint32(l0)+uint32(_consts[180]))=c
aa=Fn29500(m,l0+243744)
a=m.M
if aa==0{j=c
}else{ab= *_i32(a,uint32(l0)+uint32(_consts[169]))
if ab==1{j=c
}else{O=float64(2.147483647e+09)
ac= *_i32(a,uint32(l0)+uint32(_consts[181]))
ad= *_i32(a,uint32(l0)+uint32(_consts[182]))
P=base.F64_mul(base.F64_div(base.F64_convert_i32_s(ac*ad),base.F64_convert_i32_s(l1*l2)),base.F64_convert_i32_s(c))
if base.F64_ge(P,O)!=0{Q=O
}else{Q=P
}
r=base.I32_trunc_sat_f64_s(Q)
*_i32(a,uint32(l0)+uint32(_consts[180]))=r
j=r
}
}
H=2147483647
I=base.I64_div_s(base.I64_extend_i32_s(j)<<12,base.I64_extend_i32_s(l1*l2))
if H<=I{J=H
}else{J=I
}
*_u32(a,uint32(l0)+uint32(_consts[183]))=uint32(J)
return
}
func Fn29619(m*base.Module,l0 int32,l1 int32,l2 int32)int64{a:=m.M
var P,c,Q,R,s,S,T,b,h,i,j,k,l,n,U,V int32
var W,X,d,e,f,t,u,v,w,x,Y,y,z,o,A,B int32
var p,C,D,E,Z,F,G,q,H,I,J,K,L,aa,ab,ac int32
var ad,ae,af,ag,ah,g,N int32
var r,O int64
P=m.G0
c=P-16
m.G0=c
Q= *_i32(a,uint32(l0)+uint32(_consts[184]))
R=int32(*_u8(a,uint32(Q)+77))
if R!=0{goto e
}
s=3
f:S= *_i32(a,uint32(l1)+uint32(_consts[185]))
T= *_i32(a,uint32(S))
b=0
r=0
h=40
i=24
j=268
k=252
l=248
n=244
g:if b==s{goto a
}
if b!=0{goto h
}
i:V= *_i32(a,uint32(l1+l))
W=int32(*_u8(a,uint32(T)))
X= *_i32(a,uint32(l1+n))
d=int32(*_u8(a,uint32(V+(W<<2+24791040+X<<1))))
e=int32(*_u8(a,uint32(d)+uint32(_consts[186])))
f=int32(*_u8(a,uint32(d)+uint32(_consts[187])))
t=int32(*_u8(a,uint32(l0)+uint32(_consts[188])))
u=c+12
v=c+8
w= *_i32(a,uint32(l1)+uint32(_consts[189]))
if 0<=w{goto j
}
if t!=0{goto k
}
b: *_i32(a,uint32(v))=f
*_i32(a,uint32(u))=e
l:aa= *_i32(a,uint32(l1+i))
ab= *_i32(a,uint32(l1+h))
ac= *_i32(a,uint32(l1+k))
ad= *_i32(a,uint32(l1+j))
ae= *_i32(a,uint32(c)+8)
af= *_i32(a,uint32(c)+12)
ag=Fn29554(m,l0,l1,aa,ab,ac,ad,d,f,e,ae,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto m
}
O=base.I64_extend_i32_u(ag)
if b==0{goto n
}
o:g=1336
N=72
b=b+1
r=r+O
h=h+N
i=i+N
j=j+g
k=k+g
l=l+g
n=n+g
goto g
e:s=1
goto f
p:m.G0=c+16
return r<<4
a:goto p
h:U=int32(*_u8(a,uint32(l1)+236))
if U!=1{goto a
}
goto i
c: *_i32(a,uint32(u))=K
*_i32(a,uint32(v))=L
goto l
d:Z=int32(*_u8(a,uint32(d)+uint32(_consts[186])))
F=1
G= *_i32(a,uint32(l1+b*1336+244))
q=Z-(F<<(uint(G)%32)>>(uint(F)%32)-E)>>(uint(G)%32)
if q<e{goto q
}
H=e
r:I=0
if I<=q{goto s
}
J=I
t:K=J
L=D
goto c
k:Y=int32(*_u8(a,uint32(d)+uint32(_consts[187])))
y=1
z= *_i32(a,uint32(l1+b*1336+248))
o=Y-(y<<(uint(z)%32)>>(uint(y)%32)-w)>>(uint(z)%32)
if o<f{goto u
}
A=f
v:B=0
if B<=o{goto w
}
p=B
x:C= *_i32(a,uint32(l1)+uint32(_consts[190]))
if 0<=C{K=e
L=p
goto c
}
D=p
E=C
goto d
j:if t==0{goto b
}
x= *_i32(a,uint32(l1)+uint32(_consts[190]))
if 0<=x{goto b
}
D=f
E=x
goto d
u:A=o
goto v
w:p=A
goto x
q:H=q
goto r
s:J=H
goto t
m:return 0
n: *_i64(a,uint32(l2))=O
goto o
}
func Fn29778(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var q,r,s,j,t,u,v,c,b,w,k,x,l,n,d,f int32
var o,p,g,e,h,y int32
var i,z,A int64
_,_=z,A
q= *_i32(a,uint32(l1)+uint32(_consts[185]))
r= *_i32(a,uint32(q))
s=int32(*_u8(a,uint32(r)))
j=l1+l2*1336
t= *_i32(a,uint32(j)+244)
u= *_i32(a,uint32(j)+248)
v=int32(*_u8(a,uint32(s<<2+24791040+t<<1+u)))
c= -1320
d:if c!=0{goto e
}
k=v&255
z=Fn29797(m,l0,l1,l2,l3,k,l6,0,l5+l6*40)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l4==1{goto b
}
l=1
if l4<=l{goto f
}
n=l4
g:d=0
h:if d==2{goto b
}
f= *_i32(a,uint32(d<<2)+uint32(_consts[191]))
o=40
p=l6+f
g=l5+p*o
e=p
h=n-1
i:if h==0{goto c
}
if 32<uint32(e){goto c
}
A=Fn29797(m,l0,l1,l2,l3,k,e,0,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=g+f*o
e=e+f
h=h-1
goto i
j:return
e:b=l5+c
w=0
*_u8(a,uint32(b+1352))=uint8(w)
i=9223372036854775807
*_i64(a,uint32(b+1344))=i
*_i64(a,uint32(b+1336))=i
*_i64(a,uint32(b+1328))=i
*_i64(a,uint32(b+1320))=2147483647
c=c+40
goto d
a:return
b:goto j
f:n=l
goto g
k:d=d+1
goto h
c:goto k
}
func Fn30200(m*base.Module){a:=m.M
var l,b,h,n,c,i,o int32
var d,e,p,j,f,g,q,k float64
l= *(*int32)(unsafe.Add(a,_consts[192]))
if l==0{d=float64(0)
b= -4100
for{e=base.F64_mul(d,float64(0.0009765625))
if base.F64_gt(e,float64(0.08124285829863151))==0{j=base.F64_div(e,float64(4.5))
}else{p=Fn37887(m,base.F64_mul(base.F64_add(e,float64(0.09929682680944)),float64(0.909672415686275)),float64(2.2222222222222223))
a=m.M
j=p
}
*_i32(a,uint32(b)+uint32(_consts[193]))=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(j,float64(65536)),float64(0.5)))
h=b+4
if h!=0{d=base.F64_add(d,float64(1))
b=h
continue
}
break
break
}
n= *(*int32)(unsafe.Add(a,_consts[194]))
*(*int32)(unsafe.Add(a,_consts[193]))=n
f=float64(0)
c= -2052
for{g=base.F64_mul(f,float64(0.001953125))
if base.F64_gt(g,float64(0.018053968510807))==0{k=base.F64_mul(g,float64(4.5))
}else{q=Fn37887(m,g,float64(0.44999999999999996))
a=m.M
k=base.F64_add(base.F64_mul(q,float64(1.09929682680944)),float64(-0.09929682680944))
}
*_i32(a,uint32(c)+uint32(_consts[195]))=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(k,float64(65536)),float64(0.5)))
i=c+4
if i!=0{f=base.F64_add(f,float64(1))
c=i
continue
}
break
break
}
*(*int32)(unsafe.Add(a,_consts[192]))=1
o= *(*int32)(unsafe.Add(a,_consts[196]))
*(*int32)(unsafe.Add(a,_consts[195]))=o
}else{}
return
}
func Fn30236(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var t,x,f,g,h,i,d,y,z,A,B,C,D,E,F,G int32
var j,b,k,l,n,u,e,H,c,I,J,K,o,p,L,q int32
var N,r,O,s,P,Q,R,S,T,U,V,W,X,v,w int32
if l4<=0{}else{t= *_i32(a,uint32(l0)+28)
if t==0{}else{x= *_i32(a,uint32(l0)+352)
f= *_i32(a,uint32(x)+20)
g=l1
h=l3
i=l4
for{d=h<<2
y= *_i32(a,uint32(l2)+12)
z= *_i32(a,uint32(d+y))
A= *_i32(a,uint32(l2)+8)
B= *_i32(a,uint32(A+d))
C= *_i32(a,uint32(l2)+4)
D= *_i32(a,uint32(C+d))
E= *_i32(a,uint32(l2))
F= *_i32(a,uint32(E+d))
G= *_i32(a,uint32(g))
j=z
b=G
k=B
l=D
n=F
u=t
for{e=2
H=int32(*_u8(a,uint32(b+e)))
c=1
I=int32(*_u8(a,uint32(b+c)))
J=int32(*_u8(a,uint32(b)))
K=int32(*_u8(a,uint32(b+3)))
*_u8(a,uint32(j))=uint8(K)
o=255
p=f+(H^o)<<(uint(e)%32)
L= *_i32(a,uint32(p)+2048)
q=f+(I^o)<<(uint(e)%32)
N= *_i32(a,uint32(q)+1024)
r=f+(J^o)<<(uint(e)%32)
O= *_i32(a,uint32(r))
s=16
P=int32(uint32(L+(N+O))>>(uint(s)%32))
*_u8(a,uint32(n))=uint8(P)
Q= *_i32(a,uint32(p)+uint32(_consts[197]))
R= *_i32(a,uint32(q)+uint32(_consts[198]))
S= *_i32(a,uint32(r)+3072)
T=int32(uint32(Q+(R+S))>>(uint(s)%32))
*_u8(a,uint32(l))=uint8(T)
U= *_i32(a,uint32(p)+uint32(_consts[199]))
V= *_i32(a,uint32(q)+uint32(_consts[200]))
W= *_i32(a,uint32(r)+uint32(_consts[197]))
X=int32(uint32(U+(V+W))>>(uint(s)%32))
*_u8(a,uint32(k))=uint8(X)
v=u-c
if v!=0{j=j+c
b=b+4
k=k+c
l=l+c
n=n+c
u=v
continue
}
break
break
}
w=1
if 2<=i{g=g+4
h=h+w
i=i-w
continue
}
break
break
}
}
}
return
}
func Fn30246(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,z,A,B,j,k,l,n,q,r,s,t,u,e,f,b int32
var v,g,C,c,D,h,E,F,G,H,w,o,i,x,p,I int32
var J,K,y int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
z= *_i32(a,uint32(l2)+8)
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l2))
j=l1
k=l3
l=l4
b:n=k<<2
q= *_i32(a,uint32(z+n))
r= *_i32(a,uint32(n+A))
s= *_i32(a,uint32(n+B))
t= *_i32(a,uint32(j))
u=0
if d!=1{goto c
}
i=t
x=u
d:p=x<<1
I=int32(*_u16(a,uint32(i)))
*_u16(a,uint32(s+p))=uint16(I)
J=int32(*_u16(a,uint32(i)+2))
*_u16(a,uint32(p+r))=uint16(J)
K=int32(*_u16(a,uint32(i)+4))
*_u16(a,uint32(p+q))=uint16(K)
e:y=1
if 2<=l{j=j+4
k=k+y
l=l-y
goto b
}
a:return
c:e=r
f=q
b=t
v=u
g=s
f:C=int32(*_u16(a,uint32(b)))
*_u16(a,uint32(g))=uint16(C)
c=2
D=int32(*_u16(a,uint32(b+c)))
*_u16(a,uint32(e))=uint16(D)
h=4
E=int32(*_u16(a,uint32(b+h)))
*_u16(a,uint32(f))=uint16(E)
F=int32(*_u16(a,uint32(b+6)))
*_u16(a,uint32(g+c))=uint16(F)
G=int32(*_u16(a,uint32(b+8)))
*_u16(a,uint32(e+c))=uint16(G)
H=int32(*_u16(a,uint32(b+10)))
*_u16(a,uint32(f+c))=uint16(H)
w=b+12
o=v+c
if d&-2!=o{e=e+h
f=f+h
b=w
v=o
g=g+h
goto f
}
if d&1==0{goto e
}
i=w
x=o
goto d
}
func Fn30247(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,z,A,B,j,k,l,n,q,r,s,t,u,e,f,b int32
var v,g,C,c,D,h,E,F,G,H,w,o,i,x,p,I int32
var J,K,y int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
z= *_i32(a,uint32(l2)+8)
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l2))
j=l1
k=l3
l=l4
b:n=k<<2
q= *_i32(a,uint32(z+n))
r= *_i32(a,uint32(n+A))
s= *_i32(a,uint32(n+B))
t= *_i32(a,uint32(j))
u=0
if d!=1{goto c
}
i=t
x=u
d:p=x<<1
I=int32(*_u16(a,uint32(i)))
*_u16(a,uint32(s+p))=uint16(I)
J=int32(*_u16(a,uint32(i)+2))
*_u16(a,uint32(p+r))=uint16(J)
K=int32(*_u16(a,uint32(i)+4))
*_u16(a,uint32(p+q))=uint16(K)
e:y=1
if 2<=l{j=j+4
k=k+y
l=l-y
goto b
}
a:return
c:e=r
f=q
b=t
v=u
g=s
f:C=int32(*_u16(a,uint32(b)))
*_u16(a,uint32(g))=uint16(C)
c=2
D=int32(*_u16(a,uint32(b+c)))
*_u16(a,uint32(e))=uint16(D)
h=4
E=int32(*_u16(a,uint32(b+h)))
*_u16(a,uint32(f))=uint16(E)
F=int32(*_u16(a,uint32(b+8)))
*_u16(a,uint32(g+c))=uint16(F)
G=int32(*_u16(a,uint32(b+10)))
*_u16(a,uint32(e+c))=uint16(G)
H=int32(*_u16(a,uint32(b+12)))
*_u16(a,uint32(f+c))=uint16(H)
w=b+16
o=v+c
if d&-2!=o{e=e+h
f=f+h
b=w
v=o
g=g+h
goto f
}
if d&1==0{goto e
}
i=w
x=o
goto d
}
func Fn30248(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,z,A,B,j,k,l,n,q,r,s,t,u,e,f,b int32
var v,g,h,C,c,D,E,F,G,H,w,o,i,x,p,I int32
var J,K,y int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
z= *_i32(a,uint32(l2)+8)
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l2))
j=l1
k=l3
l=l4
b:n=k<<2
q= *_i32(a,uint32(z+n))
r= *_i32(a,uint32(n+A))
s= *_i32(a,uint32(n+B))
t= *_i32(a,uint32(j))
u=0
if d!=1{goto c
}
i=t
x=u
d:p=x<<1
I=int32(*_u16(a,uint32(i)+4))
*_u16(a,uint32(s+p))=uint16(I)
J=int32(*_u16(a,uint32(i)+2))
*_u16(a,uint32(p+r))=uint16(J)
K=int32(*_u16(a,uint32(i)))
*_u16(a,uint32(p+q))=uint16(K)
e:y=1
if 2<=l{j=j+4
k=k+y
l=l-y
goto b
}
a:return
c:e=r
f=q
b=t
v=u
g=s
f:h=4
C=int32(*_u16(a,uint32(b+h)))
*_u16(a,uint32(g))=uint16(C)
c=2
D=int32(*_u16(a,uint32(b+c)))
*_u16(a,uint32(e))=uint16(D)
E=int32(*_u16(a,uint32(b)))
*_u16(a,uint32(f))=uint16(E)
F=int32(*_u16(a,uint32(b+10)))
*_u16(a,uint32(g+c))=uint16(F)
G=int32(*_u16(a,uint32(b+8)))
*_u16(a,uint32(e+c))=uint16(G)
H=int32(*_u16(a,uint32(b+6)))
*_u16(a,uint32(f+c))=uint16(H)
w=b+12
o=v+c
if d&-2!=o{e=e+h
f=f+h
b=w
v=o
g=g+h
goto f
}
if d&1==0{goto e
}
i=w
x=o
goto d
}
func Fn30249(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,z,A,B,j,k,l,n,q,r,s,t,u,e,f,b int32
var v,g,h,C,c,D,E,F,G,H,w,o,i,x,p,I int32
var J,K,y int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
z= *_i32(a,uint32(l2)+8)
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l2))
j=l1
k=l3
l=l4
b:n=k<<2
q= *_i32(a,uint32(z+n))
r= *_i32(a,uint32(n+A))
s= *_i32(a,uint32(n+B))
t= *_i32(a,uint32(j))
u=0
if d!=1{goto c
}
i=t
x=u
d:p=x<<1
I=int32(*_u16(a,uint32(i)+4))
*_u16(a,uint32(s+p))=uint16(I)
J=int32(*_u16(a,uint32(i)+2))
*_u16(a,uint32(p+r))=uint16(J)
K=int32(*_u16(a,uint32(i)))
*_u16(a,uint32(p+q))=uint16(K)
e:y=1
if 2<=l{j=j+4
k=k+y
l=l-y
goto b
}
a:return
c:e=r
f=q
b=t
v=u
g=s
f:h=4
C=int32(*_u16(a,uint32(b+h)))
*_u16(a,uint32(g))=uint16(C)
c=2
D=int32(*_u16(a,uint32(b+c)))
*_u16(a,uint32(e))=uint16(D)
E=int32(*_u16(a,uint32(b)))
*_u16(a,uint32(f))=uint16(E)
F=int32(*_u16(a,uint32(b+12)))
*_u16(a,uint32(g+c))=uint16(F)
G=int32(*_u16(a,uint32(b+10)))
*_u16(a,uint32(e+c))=uint16(G)
H=int32(*_u16(a,uint32(b+8)))
*_u16(a,uint32(f+c))=uint16(H)
w=b+16
o=v+c
if d&-2!=o{e=e+h
f=f+h
b=w
v=o
g=g+h
goto f
}
if d&1==0{goto e
}
i=w
x=o
goto d
}
func Fn30250(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,z,A,B,j,k,l,n,q,r,s,t,u,e,f,b int32
var v,g,C,h,D,c,E,F,G,H,w,o,i,x,p,I int32
var J,K,y int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
z= *_i32(a,uint32(l2)+8)
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l2))
j=l1
k=l3
l=l4
b:n=k<<2
q= *_i32(a,uint32(z+n))
r= *_i32(a,uint32(n+A))
s= *_i32(a,uint32(n+B))
t= *_i32(a,uint32(j))
u=0
if d!=1{goto c
}
i=t
x=u
d:p=x<<1
I=int32(*_u16(a,uint32(i)+6))
*_u16(a,uint32(s+p))=uint16(I)
J=int32(*_u16(a,uint32(i)+4))
*_u16(a,uint32(p+r))=uint16(J)
K=int32(*_u16(a,uint32(i)+2))
*_u16(a,uint32(p+q))=uint16(K)
e:y=1
if 2<=l{j=j+4
k=k+y
l=l-y
goto b
}
a:return
c:e=r
f=q
b=t
v=u
g=s
f:C=int32(*_u16(a,uint32(b+6)))
*_u16(a,uint32(g))=uint16(C)
h=4
D=int32(*_u16(a,uint32(b+h)))
*_u16(a,uint32(e))=uint16(D)
c=2
E=int32(*_u16(a,uint32(b+c)))
*_u16(a,uint32(f))=uint16(E)
F=int32(*_u16(a,uint32(b+14)))
*_u16(a,uint32(g+c))=uint16(F)
G=int32(*_u16(a,uint32(b+12)))
*_u16(a,uint32(e+c))=uint16(G)
H=int32(*_u16(a,uint32(b+10)))
*_u16(a,uint32(f+c))=uint16(H)
w=b+16
o=v+c
if d&-2!=o{e=e+h
f=f+h
b=w
v=o
g=g+h
goto f
}
if d&1==0{goto e
}
i=w
x=o
goto d
}
func Fn30251(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,z,A,B,j,k,l,n,q,r,s,t,u,e,f,b int32
var v,g,c,C,h,D,E,F,G,H,w,o,i,x,p,I int32
var J,K,y int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+28)
if d==0{goto a
}
z= *_i32(a,uint32(l2)+8)
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l2))
j=l1
k=l3
l=l4
b:n=k<<2
q= *_i32(a,uint32(z+n))
r= *_i32(a,uint32(n+A))
s= *_i32(a,uint32(n+B))
t= *_i32(a,uint32(j))
u=0
if d!=1{goto c
}
i=t
x=u
d:p=x<<1
I=int32(*_u16(a,uint32(i)+2))
*_u16(a,uint32(s+p))=uint16(I)
J=int32(*_u16(a,uint32(i)+4))
*_u16(a,uint32(p+r))=uint16(J)
K=int32(*_u16(a,uint32(i)+6))
*_u16(a,uint32(p+q))=uint16(K)
e:y=1
if 2<=l{j=j+4
k=k+y
l=l-y
goto b
}
a:return
c:e=r
f=q
b=t
v=u
g=s
f:c=2
C=int32(*_u16(a,uint32(b+c)))
*_u16(a,uint32(g))=uint16(C)
h=4
D=int32(*_u16(a,uint32(b+h)))
*_u16(a,uint32(e))=uint16(D)
E=int32(*_u16(a,uint32(b+6)))
*_u16(a,uint32(f))=uint16(E)
F=int32(*_u16(a,uint32(b+10)))
*_u16(a,uint32(g+c))=uint16(F)
G=int32(*_u16(a,uint32(b+12)))
*_u16(a,uint32(e+c))=uint16(G)
H=int32(*_u16(a,uint32(b+14)))
*_u16(a,uint32(f+c))=uint16(H)
w=b+16
o=v+c
if d&-2!=o{e=e+h
f=f+h
b=w
v=o
g=g+h
goto f
}
if d&1==0{goto e
}
i=w
x=o
goto d
}
func Fn30303(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var z,A,B,d,n,o,e,j,k,C,D,c,p,q,r,s int32
var f,b,g,t,E,h,F,u,G,H,i,v,I,J,K,L int32
var w,N,x,l,O,y,P,Q,R int32
z=int32(*_u8(a,uint32(l2)))
A=int32(*_u8(a,uint32(l3)))
*_i32(a,uint32(l4))=z-A
B= *_i32(a,uint32(l0)+360)
d=l5-1
if d==0{}else{n=d&3
if n!=0{o=l4
e=0
for{j=o+4
k=1
C=int32(*_u8(a,uint32(l2+e+k)))
D=int32(*_u8(a,uint32(l3+e+k)))
*_i32(a,uint32(j))=C-D
c=e+k
if n!=c{o=j
e=c
continue
}
break
break
}
p=l2+c
q=l3+c
r=j
s=d-c
}else{p=l2
q=l3
r=l4
s=d
}
if uint32(l5-2)<3{}else{f=0
b=r+16
for{g=p+f
t=1
E=int32(*_u8(a,uint32(g+t)))
h=q+f
F=int32(*_u8(a,uint32(h+t)))
*_i32(a,uint32(b-12))=E-F
u=2
G=int32(*_u8(a,uint32(g+u)))
H=int32(*_u8(a,uint32(h+u)))
*_i32(a,uint32(b-8))=G-H
i=4
v=3
I=int32(*_u8(a,uint32(g+v)))
J=int32(*_u8(a,uint32(h+v)))
*_i32(a,uint32(b-i))=I-J
K=int32(*_u8(a,uint32(g+i)))
L=int32(*_u8(a,uint32(h+i)))
*_i32(a,uint32(b))=K-L
w=f+i
if s!=w{f=w
b=b+16
continue
}
break
break
}
}
}
N= *_i32(a,uint32(l0)+200)
if N==0{}else{x=B+l1<<2
l=x+52
O= *_i32(a,uint32(l))
y=O-1
*_i32(a,uint32(l))=y
if y!=0{}else{P= *_i32(a,uint32(l0)+200)
Q= *_i32(a,uint32(l0)+264)
R=base.I32_div_u_s(P,Q)
*_i32(a,uint32(l))=R
*_i32(a,uint32(x+12))=19163
}
}
return
}
func Fn30456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,z,A,B,j,k,l,n,q,r,s,t,u,e,f,b int32
var v,g,C,c,D,h,E,F,G,H,w,o,i,x,p,I int32
var J,K,y int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+4)
B= *_i32(a,uint32(l1))
j=l2
k=l3
l=l4
b:n=j<<2
q= *_i32(a,uint32(z+n))
r= *_i32(a,uint32(n+A))
s= *_i32(a,uint32(n+B))
t= *_i32(a,uint32(k))
u=0
if d!=1{goto c
}
i=t
x=u
d:p=x<<1
I=int32(*_u16(a,uint32(s+p)))
*_u16(a,uint32(i))=uint16(I)
J=int32(*_u16(a,uint32(p+r)))
*_u16(a,uint32(i)+2)=uint16(J)
K=int32(*_u16(a,uint32(p+q)))
*_u16(a,uint32(i)+4)=uint16(K)
e:y=1
if 2<=l{j=j+y
k=k+4
l=l-y
goto b
}
a:return
c:e=r
f=q
b=t
v=u
g=s
f:C=int32(*_u16(a,uint32(g)))
*_u16(a,uint32(b))=uint16(C)
c=2
D=int32(*_u16(a,uint32(e)))
*_u16(a,uint32(b+c))=uint16(D)
h=4
E=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(b+h))=uint16(E)
F=int32(*_u16(a,uint32(g+c)))
*_u16(a,uint32(b+6))=uint16(F)
G=int32(*_u16(a,uint32(e+c)))
*_u16(a,uint32(b+8))=uint16(G)
H=int32(*_u16(a,uint32(f+c)))
*_u16(a,uint32(b+10))=uint16(H)
w=b+12
o=v+c
if d&-2!=o{e=e+h
f=f+h
b=w
v=o
g=g+h
goto f
}
if d&1==0{goto e
}
i=w
x=o
goto d
}
func Fn30458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,z,A,B,j,k,l,n,q,r,s,t,u,e,f,b int32
var v,g,h,C,c,D,E,F,G,H,w,o,i,x,p,I int32
var J,K,y int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+4)
B= *_i32(a,uint32(l1))
j=l2
k=l3
l=l4
b:n=j<<2
q= *_i32(a,uint32(z+n))
r= *_i32(a,uint32(n+A))
s= *_i32(a,uint32(n+B))
t= *_i32(a,uint32(k))
u=0
if d!=1{goto c
}
i=t
x=u
d:p=x<<1
I=int32(*_u16(a,uint32(s+p)))
*_u16(a,uint32(i)+4)=uint16(I)
J=int32(*_u16(a,uint32(p+r)))
*_u16(a,uint32(i)+2)=uint16(J)
K=int32(*_u16(a,uint32(p+q)))
*_u16(a,uint32(i))=uint16(K)
e:y=1
if 2<=l{j=j+y
k=k+4
l=l-y
goto b
}
a:return
c:e=r
f=q
b=t
v=u
g=s
f:h=4
C=int32(*_u16(a,uint32(g)))
*_u16(a,uint32(b+h))=uint16(C)
c=2
D=int32(*_u16(a,uint32(e)))
*_u16(a,uint32(b+c))=uint16(D)
E=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(b))=uint16(E)
F=int32(*_u16(a,uint32(g+c)))
*_u16(a,uint32(b+10))=uint16(F)
G=int32(*_u16(a,uint32(e+c)))
*_u16(a,uint32(b+8))=uint16(G)
H=int32(*_u16(a,uint32(f+c)))
*_u16(a,uint32(b+6))=uint16(H)
w=b+12
o=v+c
if d&-2!=o{e=e+h
f=f+h
b=w
v=o
g=g+h
goto f
}
if d&1==0{goto e
}
i=w
x=o
goto d
}
func Fn30798(m*base.Module,l0 int32)int32{a:=m.M
var f,J,n,h,K,b,i,c,o,p,q,r,s,t,u,v int32
var w,j,d,x,y,z,A,B,C,D,E,k int32
var g,l,F,G,H,I,e int64
f=0
if l0==f{k=f
goto a
}
J=int32(*_u16(a,uint32(l0)+2))
if J==0{k=f
goto a
}
n=int32(*_u16(a,uint32(l0)))
if n==0{goto b
}
h= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(l0)+12)
g=0
b= -1
i=f
d:c=int32(*_u16(a,uint32(K+i<<1)))
if c<=b{e=g
goto c
}
o=h+c<<3
p= *_i32(a,uint32(o))
q= *_i32(a,uint32(o)+4)
if(c-b)&1==0{goto e
}
r=b+1
s=h+r<<3
t= *_i32(a,uint32(s)+4)
u= *_i32(a,uint32(s))
v=t
l=(base.I64_extend_i32_s(t)-base.I64_extend_i32_s(q))*(base.I64_extend_i32_s(u)+base.I64_extend_i32_s(p))+g
w=u
j=r
f:if b==c-1{e=l
goto c
}
d=h+12+j<<3
x=v
F=l
y=w
z=c-j
g:A=4
G=int64(*_i32(a,uint32(d-A)))
B= *_i32(a,uint32(d+A))
C= *_i32(a,uint32(d+8))
H=int64(*_i32(a,uint32(d)))
I=(G+base.I64_extend_i32_s(B))*(base.I64_extend_i32_s(C)-H)+((base.I64_extend_i32_s(y)+G)*(H-base.I64_extend_i32_s(x))+F)
D=z-2
if D!=0{d=d+16
x=C
F=I
y=B
z=D
goto g
}
e=I
c:E=i+1
if E!=n{g=e
b=c
i=E
goto d
}
if 0<e{goto h
}
if e==0{goto b
}
return 0
a:return k
b:k=2
goto a
e:v=q
l=g
w=p
j=b
goto f
h:return 1
}
func Fn30887(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,b,d,w,f,j,x,k,y,g,z,l,A,B,n,h int32
var C,D,E,o,p,F,q,e,G,r,i,H,I,s,J,t int32
var K,L,u,c int32
v=m.G0
b=v-16
m.G0=b
d= *_i32(a,uint32(l0)+104)
w= *_i32(a,uint32(d)+28)
f= *_i32(a,uint32(l0)+784)
if l1!=0{goto c
}
j=32
d:x=1
*_u8(a,uint32(f+j))=uint8(x)
if l1!=0{goto e
}
k=1213612370
f:y= *_i32(a,uint32(l0)+556)
g=m.T0[y].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,k,d,b+8)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(b)+12)=g
if g!=0{c=g
goto a
}
l= *_i32(a,uint32(d)+8)
A=Fn30802(m,d,b+12)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
n= *_i32(a,uint32(b)+12)
if n!=0{c=n
goto a
}
h=Fn30804(m,d,2)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*_i32(a,uint32(b)+12)=h
if h!=0{c=h
goto a
}
if A!=1{c=8
goto a
}
D=Fn30806(m,d,b+12)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
o= *_i32(a,uint32(b)+12)
if o!=0{c=o
goto a
}
p=Fn30806(m,d,b+12)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
q= *_i32(a,uint32(b)+12)
if q!=0{c=q
goto a
}
e=Fn30728(m,w,40,b+12)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if l1!=0{goto g
}
*_i32(a,uint32(f)+40)=e
h:r= *_i32(a,uint32(b)+12)
if r!=0{c=r
goto a
}
i=Fn30920(m,l0,D+l,e)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(b)+12)=i
if i!=0{c=i
goto a
}
if p!=0{goto i
}
j:if l1!=0{goto k
}
t=33
l:K=1
*_u8(a,uint32(f+t))=uint8(K)
L= *_i32(a,uint32(l0)+788)
if l1!=0{goto m
}
u=2
n: *_i32(a,uint32(l0)+788)=L|u
c=0
a:m.G0=b+16
return c
c:j=44
goto d
e:k=1448493394
goto f
b:return 0
g: *_i32(a,uint32(f)+52)=e
goto h
i:I= *_i32(a,uint32(b)+8)
s=Fn30919(m,l0,p+l,e+28,e,I)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if s!=0{c=s
goto a
}
goto j
k:t=45
goto l
m:u=16
goto n
}
func Fn30907(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,h,r,s,i,t,j,b,u,v,w,x,f,y,c,z int32
var k,d,l,g,A,B,n,C,D,E,F,G,o,p,H,I int32
var q int32
e= *_i32(a,uint32(l1))
if 0<=e{goto f
}
g:s=int32(*_u8(a,uint32(l0)+462))
if s!=0{goto h
}
i:i= *_i32(a,uint32(l0)+36)
t=base.I32_div_s(i,int32(2))
j=i
b=t
j: *_i32(a,uint32(l0)+36)=j-b<<1
u= *_i32(a,uint32(l0)+496)
v=m.T0[u].(func(*base.Module,int32)int32)(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x=int32(*_u16(a,uint32(l0)+296))
f=v-x
y=int32(*_u8(a,uint32(l0)+328))
switch y-113{case 0:goto k
case 1:goto l
default:c=f
}
c:if 15<uint32(c){goto d
}
if b==0{goto d
}
z=int32(*_u16(a,uint32(l0)+298))
k=l0+40
d=l1-8
l=b
m:g=int32(*_u16(a,uint32(d+4)))
A=int32(*_u16(a,uint32(k)))
if uint32(A)<=uint32(g){goto n
}
n= *_i32(a,uint32(d))
if n&240!=c<<4{goto a
}
C= *_i32(a,uint32(l0)+516)
switch C{case 0:goto e
default:case 7:goto a
}
D=int32(*_u8(a,uint32(l0)+461))
if D!=0{goto o
}
p:F= *_i32(a,uint32(l0)+56)
G=int32(*_u8(a,uint32(F+g)))
if G&16==0{goto a
}
e:o=n&15
if 7<uint32(o){goto q
}
p= -8
r:H= *_i32(a,uint32(l0)+488)
m.T0[H].(func(*base.Module,int32,int32,int32,int32))(m,l0,k,g,(p+o)<<(uint(6-z)%32))
a=m.M
I=m.ExcPending
if I!=0{goto b
}
a:q=l-1
if q!=0{d=d-8
l=q
goto m
}
d:return
f:h= *_i32(a,uint32(l0)+36)
r=base.I32_div_s(h,int32(2))
if e<=r{j=h
b=e
goto j
}
goto g
h: *_i32(a,uint32(l0)+16)=129
goto i
b:return
l:c=f-32
goto c
k:c=f-16
goto c
n:B=int32(*_u8(a,uint32(l0)+462))
if B==0{goto a
}
*_i32(a,uint32(l0)+16)=134
return
o:E=int32(*_u16(a,uint32(l0)+254))
if E!=0{goto e
}
goto p
q:p= -7
goto r
}
func Fn30997(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z int32
switch l2-1{case 0:b= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1))=b
return
case 1:c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1))=c+d
e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+4)=e+f
return
case 2:g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+20)
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1))=g+(h+(i+j))
k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+4)=k+(l+(n+o))
p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+8)=p+(q+(r+s))
return
default:t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+20)
w= *_i32(a,uint32(l0)+28)
x= *_i32(a,uint32(l0)+36)
y= *_i32(a,uint32(l0)+44)
z= *_i32(a,uint32(l0)+52)
A= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1))=t+(u+(v+(w+(x+(y+(z+A))))))
B= *_i32(a,uint32(l0)+8)
C= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(l0)+24)
E= *_i32(a,uint32(l0)+28)
F= *_i32(a,uint32(l0)+40)
G= *_i32(a,uint32(l0)+44)
H= *_i32(a,uint32(l0)+56)
I= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1)+4)=B+(C+(D+(E+(F+(G+(H+I))))))
J= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(l0)+20)
L= *_i32(a,uint32(l0)+24)
N= *_i32(a,uint32(l0)+28)
O= *_i32(a,uint32(l0)+48)
P= *_i32(a,uint32(l0)+52)
Q= *_i32(a,uint32(l0)+56)
R= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1)+8)=J+(K+(L+(N+(O+(P+(Q+R))))))
S= *_i32(a,uint32(l0)+32)
T= *_i32(a,uint32(l0)+36)
U= *_i32(a,uint32(l0)+40)
V= *_i32(a,uint32(l0)+44)
W= *_i32(a,uint32(l0)+48)
X= *_i32(a,uint32(l0)+52)
Y= *_i32(a,uint32(l0)+56)
Z= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1)+12)=S+(T+(U+(V+(W+(X+(Y+Z))))))
return
}
}
func Fn31167(m*base.Module,l0 int32){a:=m.M
var e,b,o,p,q,r,f,s,d,g,h,c,i,t,u,j int32
var v,w,x,k,y,z,l,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,n,O,P,Q int32
e=0
if l0==e{goto b
}
b= *_i32(a,uint32(l0)+100)
o= *_i32(a,uint32(l0)+292)
Fn30730(m,b,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+292)=0
q= *_i32(a,uint32(l0)+308)
Fn30730(m,b,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+308)=0
f= *_i32(a,uint32(l0)+284)
if f!=0{goto d
}
e:B= *_i32(a,uint32(l0)+192)
Fn30730(m,b,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+192)=0
D= *_i32(a,uint32(l0)+20)
Fn30730(m,b,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
F= *_i32(a,uint32(l0)+24)
Fn30730(m,b,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
H= *_i32(a,uint32(l0)+32)
Fn30730(m,b,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
J= *_i32(a,uint32(l0)+176)
Fn30730(m,b,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+176)=0
L= *_i32(a,uint32(l0)+180)
Fn30730(m,b,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+180)=0
n=l0+132
O= *_i32(a,uint32(l0)+104)
if n!=O{goto b
}
Fn30749(m,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+172)
*_i32(a,uint32(l0)+104)=Q
b:return
a:return
d:s= *_i32(a,uint32(l0)+280)
if 0<s{goto f
}
l=f
g:Fn30730(m,b,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+284)=0
goto e
f:d=8
g=e
h:h= *_i32(a,uint32(l0)+284)
if h==0{goto c
}
c=d+h
i=c-8
t= *_i32(a,uint32(i))
Fn30730(m,b,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
j=0
*_i32(a,uint32(i))=j
v=int32(*_u8(a,uint32(c-4)))
if v==j{goto c
}
w= *_i32(a,uint32(c))
Fn30730(m,b,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c))=0
c:k=g+1
y= *_i32(a,uint32(l0)+280)
if k<y{d=d+12
g=k
goto h
}
z= *_i32(a,uint32(l0)+284)
l=z
goto g
}
func Fn31240(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,B,h,C,i,S,e,j,k,c,l,n,D,E,f,F int32
var o,p,q,r,G,b,T,H,I,U,V,s,J,W,X,Y int32
var d,t,u,K,v,L,N,g,w,O,x,P,y,Z,Q,aa int32
var ab,ac,z,ad,R int32
A=0
B= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(B)+12)
C=8
i=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(C)%32))^base.I32_rotr(h,C)
if i==A{goto d
}
S= *_i32(a,uint32(l1))
e=S+l2
j=A
k=i
e:c=int32(uint32(j+k)>>1)
l=B+c*12
n= *_i32(a,uint32(l)+20)
D=16
E= -16711936
f=8
F=int32(uint32((n^base.I32_rotr(n,D))&E)>>(uint(f)%32))^base.I32_rotr(n,f)
o= *_i32(a,uint32(l)+16)
if uint32(int32(uint32((o^base.I32_rotr(o,D))&E)>>(uint(f)%32))^base.I32_rotr(o,f))<=uint32(e){goto f
}
p=c
q=j
g:if uint32(q)<uint32(p){j=q
k=p
goto e
}
b=0
h:if l2!=0{goto i
}
R=b
j:return R
d:return 0
k:r= *_i32(a,uint32(l)+24)
G=8
b=int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(G)%32))^base.I32_rotr(r,G)
goto h
f:if uint32(e)<=uint32(F){goto k
}
p=k
q=c+1
goto g
i:T= *_i32(a,uint32(l0))
if uint32(e)<=uint32(F){I=c
goto a
}
H=c+1
if H!=i{I=H
goto a
}
return 0
a: *_i32(a,uint32(l0)+44)=I
*_i32(a,uint32(l0)+36)=e
U=1
*_u8(a,uint32(l0)+32)=uint8(U)
if b!=0{goto l
}
m:s= *_i32(a,uint32(l0)+44)
J= *_i32(a,uint32(l0)+48)
if uint32(s)<uint32(J){goto n
}
o:aa=0
*_u8(a,uint32(l0)+32)=uint8(aa)
p:ab=int32(*_u8(a,uint32(l0)+32))
if ab==0{goto q
}
ac= *_i32(a,uint32(l0)+40)
z=ac
b:ad= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1))=ad
R=z
goto j
r: *_i32(a,uint32(l0)+40)=b
z=b
goto b
l:V= *_i32(a,uint32(T)+16)
if uint32(b)<uint32(V){goto r
}
goto m
n:W= *_i32(a,uint32(l0)+16)
X= *_i32(a,uint32(l0)+36)
Y= *_i32(a,uint32(l0))
d=W+s*12
t=s
u=X+1
s:K=16
v= *_i32(a,uint32(d+K))
L=8
N=int32(uint32((v^base.I32_rotr(v,K))&-16711936)>>(uint(L)%32))^base.I32_rotr(v,L)
if uint32(N)<uint32(u){goto t
}
g=N
u:w= *_i32(a,uint32(d+20))
O=8
if uint32(int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(O)%32))^base.I32_rotr(w,O))<uint32(g){goto c
}
x= *_i32(a,uint32(d+24))
P=8
y=int32(uint32((x^base.I32_rotr(x,int32(16)))&-16711936)>>(uint(P)%32))^base.I32_rotr(x,P)
if y==0{goto c
}
Z= *_i32(a,uint32(Y)+16)
if!(uint32(Z)<=uint32(y)){*_i32(a,uint32(l0)+44)=t
*_i32(a,uint32(l0)+40)=y
*_i32(a,uint32(l0)+36)=g
goto p
}
c:Q=t+1
if J!=Q{d=d+12
t=Q
u=g
goto s
}
goto o
t:g=u
goto u
q:z=0
goto b
}
func Fn32179(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,r,F,G,h,H,s,I,J,K,t,i,j,k,L,N int32
var u,e,O,P,v,l,n,o,c,f,w,x,y,z,A,p int32
var g,d,B int32
var q,C,D,E,Q int64
b= *_i32(a,uint32(l0)+152)
q=base.I64_extend_i32_s(b)-1
C=q*365
if 0<b{r=base.I32_wrap_i64(q)
F=base.I32_div_u_s(r,int32(400))
G=base.I32_div_u_s(r,int32(100))
D=base.I64_extend_i32_u(F)+(C+int64(uint64(q)>>2)&1073741823)+1721423
E=base.I64_extend_i32_u(G)
}else{h=0-b
H=base.I32_div_u_s(h,int32(400))
s= -1
I=base.I32_div_u_s(h,int32(100))
D=base.I64_extend_i32_s(1721422-int32(uint32(h)>>2))+base.I64_extend_i32_s(H^s)+C
E=base.I64_extend_i32_s(I^s)
}
if b&3!=0{i=0
}else{J=base.I32_rem_s(b,int32(100))
if J!=0{i=12
}else{K=base.I32_rem_s(b,int32(400))
if K!=0{t=0
}else{t=12
}
i=t
}
}
Q=int64(*_i16(a,uint32(i<<1)+uint32(_consts[201])))
j=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_convert_i32_s(l1),base.F64_add(base.F64_convert_i64_s(Q+(base.I64_extend_i32_s(int32(1))+D-E)-2440586+2440588),float64(-0.5))))
if j<=79{k=b-1
if k&3!=0{e=30
}else{L=base.I32_rem_s(k,int32(100))
if L!=0{e=31
}else{N=base.I32_rem_s(k,int32(400))
if N!=0{u=30
}else{u=31
}
e=u
}
}
n=e
o=b-79
c=e+j+255
}else{if b&3!=0{l=30
}else{O=base.I32_rem_s(b,int32(100))
if O!=0{l=31
}else{P=base.I32_rem_s(b,int32(400))
if P!=0{v=30
}else{v=31
}
l=v
}
}
n=l
o=b-78
c=j-80
}
if c<n{p=c
g=0
}else{f=c-n
if f<=154{w=31
x=base.I32_div_s(base.I32_extend16_s(f),w)
p=base.I32_extend16_s(f-x*w)
g=base.I32_trunc_sat_f64_s(base.F64_convert_i32_u(x&65535))+1
}else{y=f-155
z=30
A=base.I32_div_u_s(y,z)
p=y-A*z
g=base.I32_trunc_sat_f64_s(base.F64_convert_i32_u(A))+6
}
}
d=1
*_u8(a,uint32(l0)+100)=uint8(d)
*_i32(a,uint32(l0)+4)=0
*_u8(a,uint32(l0)+119)=uint8(d)
*_i32(a,uint32(l0)+80)=o
*_i32(a,uint32(l0)+8)=o
B=257
*_u16(a,uint32(l0)+101)=uint16(B)
*_i32(a,uint32(l0)+12)=g
*_u8(a,uint32(l0)+123)=uint8(d)
*_i32(a,uint32(l0)+96)=g
*_u16(a,uint32(l0)+105)=uint16(B)
*_i32(a,uint32(l0)+24)=p+d
*_i32(a,uint32(l0)+28)=c+d
return
}
func Fn32295(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Y,c,d,x,i,y,j,k,e,z,A,f,l,Z,B,g int32
var C,n,aa,ab,o,p,q,D,E,F,G,H,I,J,r,h int32
var K,L,N,O,s,t,u,ac,b,ad,ae,P,Q,v,R,S int32
var af,T,ag,ah,w,U,ai,aj,ak,al,V,W int32
var X int64
Y=m.G0
c=Y-32
m.G0=c
X= *_i64(a,uint32(l0))
d=0
d:if d==5{goto a
}
x=d<<2
i= *_i32(a,uint32(x)+uint32(_consts[202]))
y= *_i32(a,uint32(x)+uint32(_consts[203]))
if y<=i{goto a
}
j=y
k=i
e:e=c+24
z=j+k
A=2
f=base.I32_div_s(z,A)
l= *_i32(a,uint32(f<<(uint(A)%32))+uint32(_consts[204]))
*_i32(a,uint32(e))=l
if l==0{goto f
}
Z=Fn37997(m,l)
a=m.M
*_i32(a,uint32(e)+4)=Z
g: *_i64(a,uint32(c)+8)=X
*_i64(a,uint32(c)+16)=X
B=c+8
g=0
C= *_i32(a,uint32(B)+4)
n= *_i32(a,uint32(e)+4)
if g<n{goto h
}
L=g
i:if L<C{goto j
}
N=g
k:O=N
l:s=O
m:if s<0{goto n
}
if s==0{goto o
}
t=f
u=k
p:if u<t{j=t
k=u
goto e
}
a:V=d+1
if V!=24{d=V
goto d
}
W=0
q:m.G0=c+32
return W
o:if z< -1{goto a
}
*_u8(a,uint32(l1)+10)=uint8(d)
ac=f-i
*_u16(a,uint32(l1)+8)=uint16(ac)
b= *_i32(a,uint32(l1)+4)
if b!=0{goto r
}
s:W=1
goto q
f: *_i32(a,uint32(e)+4)=0
goto g
h:aa= *_i32(a,uint32(B))
ab= *_i32(a,uint32(e))
o=C
p=aa
q=ab
D=g
E=n
t:if o==0{goto u
}
F=int32(*_u8(a,uint32(q)))
G=base.I32_extend8_s(F)
H=int32(*_u8(a,uint32(p)))
I=base.I32_extend8_s(H)
if I<G{goto v
}
J=D
w:if G<I{goto x
}
r=J
y:if F!=H{O=r
goto l
}
h=1
K=E-h
if K!=0{o=o-h
p=p+h
q=q+h
D=r
E=K
goto t
}
L=n
goto i
u:s=1
goto m
v:J=1
goto w
x:r= -1
goto y
j:N= -1
goto k
n:t=j
u=f+1
goto p
r:ad= *_i32(a,uint32(b)+52)
Fn33742(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
P= *_i32(a,uint32(b)+4)
if 0<P{goto z
}
A:ai=int32(*_u8(a,uint32(b)+16))
if ai!=0{goto B
}
c:Fn33742(m,b)
a=m.M
al=m.ExcPending
if al==0{*_i32(a,uint32(l1)+4)=0
goto s
}
b:return 0
z:Q=0
v=Q
R=P
S=Q
C:af= *_i32(a,uint32(b)+8)
T= *_i32(a,uint32(af+v))
if T!=0{goto D
}
w=R
E:U=S+1
if U<w{v=v+4
R=w
S=U
goto C
}
goto A
D:Fn33742(m,T)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
ah= *_i32(a,uint32(b)+4)
w=ah
goto E
B:aj= *_i32(a,uint32(b)+8)
Fn34280(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto c
goto c
}
func Fn32328(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,v,w,x,b,j,c,f,k,l,g,h,n,y,o,d int32
var z,A,e,B,p,q,C,D,E,F,G,H,r,I,s,t int32
var J,u,K int32
i=0
v=m.G0
w=m.G4
if v-w<65536{goto c
}
x=m.G0
b=x-16
m.G0=b
if l1<0{goto b
}
j= *_i32(a,uint32(l0)+188)
c=i
f=i
d:if c!=0{goto e
}
g=0
f:h=j+16+g<<4
n=g
g:y= *_i32(a,uint32(h))
o=1
d=n+o
switch y-o{case 0:goto b
default:h=h+16
n=d
goto g
case 4:goto h
}
c:base.Wasm_trap_unreachable()
for{}
b:m.G0=b+16
return
i:z= *_i32(a,uint32(l2))
A= *_i32(a,uint32(z)+16)
e=m.T0[A].(func(*base.Module,int32)int32)(m,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if e==0{goto b
}
*_i32(a,uint32(b)+12)=0
p= *_i32(a,uint32(l0)+244)
if p!=0{goto j
}
q=Fn35240(m,20423,20424,20874,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+244)=q
D= *_i32(a,uint32(b)+12)
if 0<D{goto k
}
*_i32(a,uint32(q)+20)=20621
H= *_i32(a,uint32(l0)+244)
r=H
l:Fn35255(m,r,d,e,b+12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
m:s= *_i32(a,uint32(l0)+248)
if s==0{goto n
}
u=s
o:Fn35257(m,u,d,1,b+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
e:k= *_i32(a,uint32(j+c<<4)+12)
if c<k{goto p
}
l=c
q:g=l
goto f
p:l=k
goto q
h:if d-1< -1{goto b
}
if l1!=f{c=d
f=f+1
goto d
}
goto i
a:return
j:r=p
goto l
k:E= *_i32(a,uint32(e))
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32))(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto m
n:t=Fn35240(m,20423,20424,0,b+12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+248)=t
u=t
goto o
}
func Fn32361(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,x,b,y,j,k,c,f,l,n,z,g,h,o,A,p int32
var B,C,q,r,D,s,t,i,E,F,u,v,w,G,H,d int32
var I,J int64
e=0
x=m.G0
b=x-48
m.G0=b
y= *_i32(a,uint32(l0)+8)
j=int32(*_i16(a,uint32(l0)+4))
if j<e{goto d
}
k=j>>5
e:if k==0{goto c
}
c=0
f=e
l=e
n=e
f:if c!=0{goto g
}
D= *_i32(a,uint32(l0)+8)
s=int32(*_i16(a,uint32(l0)+4))
if s<0{goto h
}
t=s>>5
i:if t<=0{d=1
goto b
}
a: *_i32(a,uint32(b)+20)=l
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+28)=n
*_i32(a,uint32(b)+24)=f
I= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=I
J= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=J
Fn32357(m,b+32,b,l0,l2)
a=m.M
i=0
E= *_i32(a,uint32(l2))
if i<E{d=i
goto b
}
F= *_i32(a,uint32(b)+40)
u= *_i32(a,uint32(b)+36)
v= *_i32(a,uint32(b)+32)
w= *_i32(a,uint32(b)+44)
if w==0{goto j
}
k:if 0<=v{c=v
f=F
l=u
n=w
goto f
}
c:d=1
b:m.G0=b+48
return d
d:k=y
goto e
g:switch f{case 0:default:goto a
case 2:goto l
}
C= *_i32(a,uint32(l0)+8)
q=int32(*_i16(a,uint32(l0)+4))
if q<0{goto m
}
r=q>>5
n:if c<r{goto a
}
goto c
l:z= *_i32(a,uint32(l0)+8)
g=int32(*_i16(a,uint32(l0)+4))
if g<0{goto o
}
h=g>>5
p:if uint32(h)<=uint32(c){goto a
}
if c!=h-1{goto a
}
o=1
A= *_i32(a,uint32(l0)+16)
if g&2!=0{goto q
}
p=A
r:B=int32(*_u16(a,uint32(c<<(uint(o)%32)+p)))
if B!=39{goto a
}
d=o
goto b
o:h=z
goto p
q:p=l0+6
goto r
m:r=C
goto n
h:t=D
goto i
j:G=Fn35425(m,l1,u)
a=m.M
H=m.ExcPending
if H!=0{goto s
}
if G==0{d=i
goto b
}
goto k
s:return 0
}
func Fn32383(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var bD,b,an,ao,ap,bE,f,aq,ar,l,c,F,G,as,H,at int32
var I,au,av,J,aw,ax,K,p,n,bF,o,ay,az,aA,L,aB int32
var aC,q,aD,aE,bG,N,bH,bI,aF,r,bJ,aG,bK,O,aH,aI int32
var P,aJ,aK,g,aL,aM,s,aN,aO,t,aP,aQ,aR,aS,i,Q int32
var R,aT,u,S,aU,bL,aV,aW int32
var v,aX,aY,bM,T,aZ,bN,U,a0,bO,V,a1,bP,w,x,y int64
var a2,W,a3,z,a4,X,A,Y,bQ,a5,a6,Z,a7,a8,aa,ab int64
var a9,ba,B,bb,j,bc,bd,be,bf,bg,ac,ad,bh,C,bi,ae int64
var af,bj,bk,ag,ah,bl,bm,bn,bo,ai,aj,bp,D,bq,ak,al int64
var br,am,bs,bt,bu,d,bv,bw,bx,bR int64
var by,bS,bz,bT,bA,bU,bV,E,h,k,bB,bC,e float64
_=bL
bD=m.G0
b=bD-80
m.G0=b
v= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+64)=v
*_i64(a,uint32(b)+32)=v
an=32
ao=b+an
ap=b+72
bE=m.G0
f=bE-an
m.G0=f
aq= *_i32(a,uint32(ao)+4)
if aq==0{h=float64(0)
goto b
}
ar=l1+aq
if 309<ar{h=math.Float64frombits(uint64(0x7ff0000000000000))
goto b
}
if ar< -323{goto i
}
aX= *_i64(a,uint32(ao))
l=base.I32_wrap_i64(aX)
c=base.I32_wrap_i64(int64(uint64(aX)>>32))
if 15<c{goto d
}
if 4294967274<=uint32(l1){goto j
}
if uint32(l1)<=22{goto k
}
I=0
if l1<I{goto e
}
au=15-c
av=l1-au
if 22<av{goto e
}
if c<=0{goto l
}
J=I
a0=0
m:bO=int64(*_i8(a,uint32(J+l)))
V=bO+a0*10-48
aw=J+1
if c<=aw{goto n
}
if uint64(V)<1844674407370955161{J=aw
a0=V
goto m
}
n:bA=base.F64_convert_i64_u(V)
o:ax=3
bU= *_f64(a,uint32(au<<(uint(ax)%32))+uint32(_consts[205]))
bV= *_f64(a,uint32(av<<(uint(ax)%32))+uint32(_consts[205]))
h=base.F64_mul(base.F64_mul(bA,bU),bV)
b: *_f64(a,uint32(ap))=h
aU=1
p:m.G0=f+32
k= *_f64(a,uint32(b)+72)
if aU!=0{e=k
goto a
}
d=base.I64_reinterpret_f64(k)
bL=base.B2i32(d&9218868437227405312==0)
if d&9218868437227405312==0{goto q
}
aV=base.I32_wrap_i64(int64(uint64(d)>>52))&2047-1076
r: *_i32(a,uint32(b)+48)=aV
*_i64(a,uint32(b)+56)=v
*_i64(a,uint32(b)+24)=v
bv=1
if d&9218868437227405312==0{goto s
}
bw=9007199254740993
t:bx=d<<(uint(bv)%64)&9007199254740990|bw
*_i64(a,uint32(b)+40)=bx
*_i64(a,uint32(b)+8)=bx
bR= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b)+16)=bR
aW=Fn32385(m,b+24,l1,b+8)
a=m.M
if aW<0{e=k
goto a
}
if aW!=0{goto u
}
if d&1==0{e=k
goto a
}
if d<0{goto v
}
e=base.F64_reinterpret_i64(d+1)
a:m.G0=b+80
return e
i:h=float64(0)
goto b
c:if n!=c{goto w
}
o=l1
y=x
a2=0
x:ay=0
if uint64(y)<=18014398509481983{goto y
}
L=ay
z=y
z:if 0<=z{goto A
}
q=L
A=z
B:if o< -348{h=float64(0)
goto b
}
aD=0
Y=a2<<(uint(base.I64_extend_i32_u(aD-q))%64)
*_i32(a,uint32(f)+24)=aD
*_i64(a,uint32(f)+16)=0
aE=f+16
bG=base.I32_div_s(o+348,int32(8))
N=bG<<4
bH=int32(*_i16(a,uint32(N)+uint32(_consts[206])))
*_i32(a,uint32(aE)+8)=bH
bQ= *_i64(a,uint32(N)+uint32(_consts[207]))
*_i64(a,uint32(aE))=bQ
bI=int32(*_i16(a,uint32(N)+uint32(_consts[208])))
*_i32(a,uint32(f+12))=bI
aF= *_i32(a,uint32(f)+12)
if aF!=o{goto C
}
aG=q
aa=A
ab=Y
D:if ab==0{goto E
}
a9=9
F:bK= *_i32(a,uint32(f)+24)
O=aG+bK- -64
ba= *_i64(a,uint32(f)+16)
B=4294967295
bb=ba&B
j=32
bc=int64(uint64(aa)>>(uint(j)%64))
bd=bb*bc
be=int64(uint64(ba)>>(uint(j)%64))
bf=aa&B
bg=be*bf
ac=int64(uint64(bd)>>(uint(j)%64))+be*bc+int64(uint64(bg)>>(uint(j)%64))+int64(uint64(bd&B+int64(uint64(bf*bb)>>(uint(j)%64))+bg&B+2147483648)>>(uint(j)%64))
if 18014398509481983<uint64(ac){goto G
}
aH=O
ad=ac
H:aI=aH-10
bh=ad<<10
if uint64(ad)<17592186044416{aH=aI
ad=bh
goto H
}
P=aI
C=bh
I:if 0<=C{goto J
}
g=P
af=C
K:bj=(ab+a9)<<(uint(base.I64_extend_i32_u(O-g))%64)
aL=g+1138
if uint32(aL)<=uint32(g- -64){goto L
}
aM=0
M:if-1086<g{goto N
}
s=aM
O:if 3<uint32(s){goto P
}
aN=4-s
bk=base.I64_extend_i32_u(aN)
aO=aN+g
ag=int64(uint64(af)>>(uint(bk)%64))
ah=int64(uint64(bj)>>(uint(bk)%64))+9
t=60
Q:aP=aO+t
bl=base.I64_extend_i32_u(t)
bm= -1
bn=ag&(bm<<(uint(bl)%64)^bm)<<3
bo=int64(8)<<(uint(base.I64_extend_i32_u(t-1))%64)
aQ=base.B2i32(uint64(bo+ah)<=uint64(bn))
ai=int64(uint64(ag)>>(uint(bl)%64))+base.I64_extend_i32_u(aQ)
if 9007199254740992<=uint64(ai){goto R
}
i=aP
D=ai
S:if 971<i{E=math.Float64frombits(uint64(0x7ff0000000000000))
goto f
}
if i< -1074{E=float64(0)
goto f
}
bq=D&4503599627370496
if i== -1074{goto g
}
if bq!=0{goto g
}
Q=i
ak=D
T:R=Q-1
al=ak<<1
br=ak&2251799813685248
aT=base.B2i32(br==0)
if Q< -1072{u=R
am=al
S=aT
goto h
}
if br==0{Q=R
ak=al
goto T
}
u=R
am=al
S=aT
h:bs=base.I64_extend_i32_u(u+1075)<<52
if S&1!=0{goto U
}
bt=bs
V:if u== -1074{goto W
}
bu=bs
X:E=base.F64_reinterpret_i64(am&4503599627370495|bu)
f: *_f64(a,uint32(ap))=E
aU=base.B2i32(uint64(bn)<=uint64(bo-ah))|aQ|base.F64_eq(E,math.Float64frombits(uint64(0x7ff0000000000000)))
goto p
d:K=0
a1=0
Y:bP=int64(*_i8(a,uint32(K+l)))
w=bP+a1*10-48
p=K+1
if c<=p{n=p
x=w
goto c
}
if uint64(w)<1844674407370955161{K=p
a1=w
goto Y
}
n=p
x=w
goto c
j:F=0
if c<=F{goto Z
}
G=F
aY=0
aa:bM=int64(*_i8(a,uint32(G+l)))
T=bM+aY*10-48
as=G+1
if c<=as{goto ab
}
if uint64(T)<1844674407370955161{G=as
aY=T
goto aa
}
ab:by=base.F64_convert_i64_u(T)
ac:bS= *_f64(a,uint32((F-l1)<<3)+uint32(_consts[205]))
h=base.F64_div(by,bS)
goto b
Z:by=float64(0)
goto ac
k:if c<=0{goto ad
}
H=0
aZ=0
ae:bN=int64(*_i8(a,uint32(H+l)))
U=bN+aZ*10-48
at=H+1
if c<=at{goto af
}
if uint64(U)<1844674407370955161{H=at
aZ=U
goto ae
}
af:bz=base.F64_convert_i64_u(U)
ag:bT= *_f64(a,uint32(l1<<3)+uint32(_consts[205]))
h=base.F64_mul(bz,bT)
goto b
ad:bz=float64(0)
goto ag
e:if 0<c{goto d
}
n=I
x=0
goto c
l:bA=float64(0)
goto o
w:bF=int32(*_i8(a,uint32(n+l)))
o=l1+c-n
y=x+base.I64_extend_i32_u(base.B2i32(52<bF))
a2=4
goto x
y:az=ay
W=y
ah:aA=az-10
a3=W<<10
if uint64(W)<17592186044416{az=aA
W=a3
goto ah
}
L=aA
z=a3
goto z
A:aB=L
a4=z
ai:aC=aB-1
X=a4<<1
if 0<=X{aB=aC
a4=X
goto ai
}
q=aC
A=X
goto B
aj:base.Wasm_trap_unreachable()
for{}
C:r=o-aF
if 8<=uint32(r){goto aj
}
a5=int64(*_u32(a,uint32(r<<2)+uint32(_consts[209])))
a6=a5*(A&4294967295)
Z=32
a7=2147483648
if 19-c<r{goto ak
}
a8=Y
al:bJ=int32(*_u8(a,uint32(r)+uint32(_consts[210])))
aG=q+bJ
aa=int64(uint64(a6)>>(uint(Z)%64))+int64(uint64(A)>>(uint(Z)%64))*a5+int64(uint64(a6&a7+a7)>>(uint(Z)%64))
ab=a8
goto D
ak:a8=Y+4
goto al
E:a9=8
goto F
G:P=O
C=ac
goto I
J:aJ=P
bi=C
am:aK=aJ-1
ae=bi<<1
if 0<=ae{aJ=aK
bi=ae
goto am
}
g=aK
af=ae
goto K
L:aM=aL
goto M
N:s=53
goto O
P:aO=g
ag=af
ah=bj
t=64-s
goto Q
R:aR=aP
aj=ai
an:aS=aR+1
bp=int64(uint64(aj)>>1)
if 18014398509481983<uint64(aj){aR=aS
aj=bp
goto an
}
i=aS
D=bp
goto S
g:u=i
am=D
S=base.B2i32(bq==0)
goto h
U:bt=0
goto V
W:bu=bt
goto X
q:aV= -1075
goto r
s:bw=bv
goto t
u:if d==9218868437227405312{e=math.Float64frombits(uint64(0x7ff0000000000000))
goto a
}
if!(d<0){e=base.F64_reinterpret_i64(d+1)
goto a
}
bB=float64(0)
if base.F64_eq(k,bB)!=0{e=bB
goto a
}
e=base.F64_reinterpret_i64(d-1)
goto a
v:bC=float64(0)
if base.F64_eq(k,bC)!=0{e=bC
goto a
}
e=base.F64_reinterpret_i64(d-1)
goto a
}
func Fn32513(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,b,c,d,l,n,o,p,q,r,g,h,s,t,u,v int32
var w,x,y,z,A,B,i,C,D,E,F,G,H,I,J,e int32
var f,j,K,L,N,O,P,Q,R,S int32
_,_,_,_,_,_,_=n,p,s,v,x,z,P
k=m.G0
b=k-304
m.G0=b
c=b+184
base.MemoryFill(m,c,int32(0),int32(112))
d=b+72
base.MemoryFill(m,d,int32(0),int32(112))
Fn35680(m,c,8587781,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn35666(m,c,9148312,c,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35666(m,c,8563389,c,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(l1)+4))
switch r{case 0:g=9844351
goto c
case 1:goto e
case 2:goto f
default:}
base.Wasm_trap_unreachable()
for{}
a:return
d:s=Fn35666(m,c,h,d,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l3))
if u==2{goto g
}
h:x=Fn35666(m,d,9001832,d,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35666(m,d,8676736,d,l3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=2
*_u16(a,uint32(b)+12)=uint16(B)
*_i32(a,uint32(b)+8)=26254004
*_i32(a,uint32(b)+300)=0
i=Fn35668(m,d,l2,b+300,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+4)=i
D= *_i32(a,uint32(l3))
if D<=0{goto i
}
Fn35503(m,b+8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j:I= *_i32(a,uint32(l3))
if 0<I{goto k
}
e=b+8
*_i32(a,uint32(l0))=26254004
f=int32(*_i16(a,uint32(e)+4))
*_u16(a,uint32(l0)+4)=uint16(f)
if f&2!=0{goto l
}
K= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l0)+16)=K
L= *_i32(a,uint32(e)+12)
*_i32(a,uint32(l0)+12)=L
if f<0{goto m
}
n:O=1
*_u16(a,uint32(e)+4)=uint16(O)
*_i64(a,uint32(e)+12)=0
b:P=Fn35521(m,b+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn35641(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn35641(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
m.G0=b+304
return
c:h=g
goto d
e:g=l1+5
goto c
f:h=l1+5
goto d
g: *_i32(a,uint32(l3))=0
v=Fn35666(m,c,8476035,d,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
i: *_i32(a,uint32(b)+296)=i
E= *_i32(a,uint32(b)+300)
Fn35513(m,b+8,1,b+296,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+296)
*_i32(a,uint32(b))=G
goto j
k:J=2
*_u16(a,uint32(l0)+4)=uint16(J)
*_i32(a,uint32(l0))=26254004
goto b
l:if l0==e{goto b
}
j=f>>5<<1
if j==0{goto b
}
base.MemoryCopy(m,l0+6,b+14,j)
goto b
m:N= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l0)+8)=N
goto n
}
func Fn32577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,h,t,u,i,v,b,w,e,j,x,c,y,z,k,A int32
var f,l,B,n,o,g,p,d,q,C,r,D int32
var E int64
_=t
s=l2
*_i32(a,uint32(l0))=25857368
h=4
t=Fn35514(m,l0+h,l1+h)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
i=0
*_u8(a,uint32(l0)+69)=uint8(i)
*_u8(a,uint32(l0)+68)=uint8(s)
E= *_i64(a,uint32(l3))
*_i64(a,uint32(l0)+84)=E
v= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l0)+92)=v
b=int32(*_i16(a,uint32(l0)+8))
if b&17!=0{e=i
goto a
}
if b&2!=0{e=l0+10
goto a
}
w= *_i32(a,uint32(l0)+20)
e=w
a:j=65279
x= *_i32(a,uint32(l0)+12)
if b<0{goto d
}
c=b>>5
e:if c==0{f=j
goto b
}
y=int32(*_u16(a,uint32(e)))
if y!=0{goto f
}
if c==1{f=j
goto b
}
z= *_i32(a,uint32(l0)+20)
if b&2!=0{goto g
}
k=z
h:A=int32(*_u16(a,uint32(k)+2))
f=A-256
b: *_i32(a,uint32(l0)+76)= -1
*_i32(a,uint32(l0)+72)=f
*_i32(a,uint32(l0)+80)=0
return l0
c:return 0
f:if c!=1{goto i
}
g=65535
j: *_i32(a,uint32(l0)+72)=g-256
p=g-253
d=p
q=p
k: *_i32(a,uint32(l0)+76)=d
if c<=q{goto l
}
if uint32(c)<=uint32(d){goto m
}
C= *_i32(a,uint32(l0)+20)
if b&2!=0{goto n
}
r=C
o:D=int32(*_u16(a,uint32(d<<1+r)))
*_i32(a,uint32(l0)+80)=D-256
return l0
d:c=x
goto e
g:k=l0+10
goto h
p: *_i32(a,uint32(l0)+72)=0
d=l
q=3
goto k
i:l=2
B= *_i32(a,uint32(l0)+20)
if b&l!=0{goto q
}
n=B
r:o=int32(*_u16(a,uint32(n)+2))
if o==0{goto p
}
g=o
goto j
q:n=l0+10
goto r
l: *_i32(a,uint32(l0)+80)=0
return l0
m: *_i32(a,uint32(l0)+80)=65279
return l0
n:r=l0+10
goto o
}
func Fn33711(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,q,r,g,s,c,t,u,j,v,w,d,x,y,e int32
var z,h,A,B,C,i,k,D,E,F,G,b,H,I,l,J int32
var K,L,N,O,P,Q,f,R int32
var n int64
o=m.G0
p=m.G4
if o-p<65536{goto f
}
q=m.G0
m.G0=q-32
r= *_i32(a,uint32(l2))
if 0<r{goto c
}
g=Fn34199(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g==0{goto g
}
j=Fn34278(m,24)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if j==0{goto h
}
d=Fn35873(m,j,0,21778,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l2))
if 0<y{goto d
}
e=0
i:z= *_i32(a,uint32(g)+4)
if e<z{goto j
}
b=Fn34278(m,124)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b!=0{goto k
}
L= *_i32(a,uint32(l2))
if 0<L{goto d
}
*_i32(a,uint32(l2))=7
d:N= *_i32(a,uint32(d))
O= *_i32(a,uint32(N)+4)
m.T0[O].(func(*base.Module,int32))(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c:f=0
b:R=m.G0
m.G0=R+32
return f
f:base.Wasm_trap_unreachable()
for{}
l:Fn33697(m,b)
a=m.M
Q=m.ExcPending
if Q==0{f=0
goto b
}
a:return 0
g:c=Fn34278(m,124)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c==0{goto c
}
*_i32(a,uint32(c)+104)=32
u=2
*_u16(a,uint32(c)+8)=uint16(u)
*_i32(a,uint32(c)+100)=c+68
*_i32(a,uint32(c)+4)=26254004
*_i32(a,uint32(c))=26274720
n=0
*_i64(a,uint32(c)+108)=n
*_i32(a,uint32(c))=25886576
*_i64(a,uint32(c)+116)=n
f=c
goto b
h:w= *_i32(a,uint32(l2))
if 0<w{goto c
}
*_i32(a,uint32(l2))=7
f=0
goto b
j:h=0
if e<h{i=h
goto e
}
A= *_i32(a,uint32(g)+4)
if A<=e{i=h
goto e
}
B= *_i32(a,uint32(g)+12)
C= *_i32(a,uint32(B+e<<2))
i=C
e:k= *_i32(a,uint32(i))
D=Fn35887(m,d,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D<0{goto m
}
n:G= *_i32(a,uint32(l2))
if G<=0{e=e+1
goto i
}
goto d
m:Fn35878(m,d,k,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto n
k: *_i32(a,uint32(b)+104)=32
I=2
*_u16(a,uint32(b)+8)=uint16(I)
*_i32(a,uint32(b)+100)=b+68
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=26274720
*_i32(a,uint32(b)+120)=d
l=0
*_i32(a,uint32(b)+112)=l
*_i32(a,uint32(b))=25886576
*_i32(a,uint32(b)+116)=d
J= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+108)=J
K= *_i32(a,uint32(l2))
if l<K{goto l
}
f=b
goto b
}
func Fn34358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aD,aE,b,e,aF,aG,aH,aI,aJ,f,T,aK,U,g,V,A int32
var aL,aM,s,aN,W,B,aO,aP,h,t,X,C,Y,aQ,Z,aR int32
var aS,aa,ab,ac,ad,aT,aU,ae,aV,aW,aX,aY,af,D,ag,ah int32
var aZ,i,ai,a0,aj,j,ak,E,a1,a2,u,a3,al,F,a4,a5 int32
var k,v,am,G,an,a6,ao,a7,a8,ap,aq,H,c,a9,ba,l int32
var I,bb,ar,n,as,J,bc,bd,w,be,K,bf,bg,o,x,at int32
var L,au,bh,av,bi,bj,aw,N,p,d,O,bk,ax,q,ay,P int32
var bl,bm,y,bn,Q,bo,bp,r,z,az,R,aA,bq,aB,br,bs int32
var aC,S int32
aD=m.G0
aE=m.G4
if aD-aE<65536{goto j
}
b=m.G0
e=b+ -64
m.G0=e
*_i32(a,uint32(e)+60)=l1
aF= *_i32(a,uint32(l4))
if 0<aF{goto a
}
aG= *_i32(a,uint32(l2))
aH= *_i32(a,uint32(aG)+44)
m.T0[aH].(func(*base.Module,int32,int32,int32))(m,b+-28,l2,l4)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
aJ= *_i32(a,uint32(l4))
if 0<aJ{goto a
}
f=b+ -28
T=0
aK= *_i32(a,uint32(f)+16)
if aK<=T{ab=T
goto k
}
U= *_i32(a,uint32(f))
if U!=0{goto l
}
s= *_i32(a,uint32(l2)+4)
aN= *_i32(a,uint32(f)+4)
W=0
B= *_i32(a,uint32(aN+W))
if W<=B{goto m
}
aP= *_i32(a,uint32(s)+12)
h=s
t=aP+B&2147483647
c: *_i32(a,uint32(b+-4))=t
X= *_i32(a,uint32(f)+8)
if X!=0{goto n
}
aR= *_i32(a,uint32(f)+12)
aS= *_i32(a,uint32(aR+0))
aa=aS
o: *_i32(a,uint32(l2)+12)=aa
ab=1
k:if ab==0{goto a
}
ac=0
p:ad= *_i32(a,uint32(e)+60)
aT=Fn37990(m,ad,8593504)
a=m.M
if aT!=0{goto q
}
ae=0
r:aV= *_i32(a,uint32(l2))
aW= *_i32(a,uint32(aV)+44)
m.T0[aW].(func(*base.Module,int32,int32,int32))(m,b+-52,l2,l4)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
aY= *_i32(a,uint32(l4))
if 0<aY{goto a
}
af=2
D=ae<<(uint(af)%32)
ag= *_i32(a,uint32(e)+28)
*_i32(a,uint32(D)+uint32(_consts[211]))=ag
ah=Fn34278(m,ag<<(uint(af)%32))
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
*_i32(a,uint32(D)+uint32(_consts[212]))=ah
if ah==0{goto s
}
i=b+ -52
ai=0
a0= *_i32(a,uint32(i)+16)
if a0<=ai{aq=ai
goto t
}
aj= *_i32(a,uint32(i))
if aj!=0{goto u
}
u= *_i32(a,uint32(l2)+4)
a3= *_i32(a,uint32(i)+4)
al=0
F= *_i32(a,uint32(a3+al))
if al<=F{goto v
}
a5= *_i32(a,uint32(u)+12)
k=u
v=a5+F&2147483647
d: *_i32(a,uint32(b+-4))=v
am= *_i32(a,uint32(i)+8)
if am!=0{goto w
}
a7= *_i32(a,uint32(i)+12)
a8= *_i32(a,uint32(a7+0))
ap=a8
x: *_i32(a,uint32(l2)+12)=ap
aq=1
t:if aq==0{goto g
}
H=0
c=1
y:a9= *_i32(a,uint32(D)+uint32(_consts[212]))
ba= *_i32(a,uint32(e)+60)
*_i32(a,uint32(a9+H))=ba
l=b+ -52
I=0
if c<I{N=I
goto h
}
bb= *_i32(a,uint32(l)+16)
if bb<=c{N=I
goto h
}
ar= *_i32(a,uint32(l))
if ar!=0{goto z
}
w= *_i32(a,uint32(l2)+4)
be= *_i32(a,uint32(l)+4)
K= *_i32(a,uint32(be+c<<2))
if 0<=K{goto A
}
bg= *_i32(a,uint32(w)+12)
o=w
x=bg+K&2147483647
e: *_i32(a,uint32(b+-4))=x
at= *_i32(a,uint32(l)+8)
if at!=0{goto B
}
bi= *_i32(a,uint32(l)+12)
bj= *_i32(a,uint32(bi+c<<2))
aw=bj
C: *_i32(a,uint32(l2)+12)=aw
N=1
h:if N!=0{H=H+4
c=c+1
goto y
}
g:p=b+ -28
d=ac+1
O=0
if d<O{S=O
goto i
}
bk= *_i32(a,uint32(p)+16)
if bk<=d{S=O
goto i
}
ax= *_i32(a,uint32(p))
if ax!=0{goto D
}
y= *_i32(a,uint32(l2)+4)
bn= *_i32(a,uint32(p)+4)
Q= *_i32(a,uint32(bn+d<<2))
if 0<=Q{goto E
}
bp= *_i32(a,uint32(y)+12)
r=y
z=bp+Q&2147483647
f: *_i32(a,uint32(b+-4))=z
az= *_i32(a,uint32(p)+8)
if az!=0{goto F
}
br= *_i32(a,uint32(p)+12)
bs= *_i32(a,uint32(br+d<<2))
aC=bs
G: *_i32(a,uint32(l2)+12)=aC
S=1
i:if S!=0{ac=d
goto p
}
a:m.G0=e- -64
return
j:base.Wasm_trap_unreachable()
for{}
b:return
l:g= *_i32(a,uint32(l2)+4)
V= *_i32(a,uint32(g)+20)
A=int32(*_u16(a,uint32(U+0)))
if!(A<V){aM= *_i32(a,uint32(g)+12)
h=g
t=aM+A-V
goto c
}
aL= *_i32(a,uint32(g)+4)
h=g
t=aL+A
goto c
m:aO= *_i32(a,uint32(s)+4)
h=s
t=aO+B
goto c
n:C=int32(*_u16(a,uint32(X+0)))
Y= *_i32(a,uint32(h)+32)
if Y<=C{goto H
}
Z=C
I:aa=Z|1610612736
goto o
H:aQ= *_i32(a,uint32(h)+28)
Z=aQ+(C-Y)
goto I
s: *_i32(a,uint32(l4))=7
goto a
q:aU=Fn37990(m,ad,8593453)
a=m.M
if aU!=0{goto g
}
ae=1
goto r
u:j= *_i32(a,uint32(l2)+4)
ak= *_i32(a,uint32(j)+20)
E=int32(*_u16(a,uint32(aj+0)))
if!(E<ak){a2= *_i32(a,uint32(j)+12)
k=j
v=a2+E-ak
goto d
}
a1= *_i32(a,uint32(j)+4)
k=j
v=a1+E
goto d
v:a4= *_i32(a,uint32(u)+4)
k=u
v=a4+F
goto d
w:G=int32(*_u16(a,uint32(am+0)))
an= *_i32(a,uint32(k)+32)
if an<=G{goto J
}
ao=G
K:ap=ao|1610612736
goto x
J:a6= *_i32(a,uint32(k)+28)
ao=a6+(G-an)
goto K
z:n= *_i32(a,uint32(l2)+4)
as= *_i32(a,uint32(n)+20)
J=int32(*_u16(a,uint32(ar+c<<1)))
if!(J<as){bd= *_i32(a,uint32(n)+12)
o=n
x=bd+J-as
goto e
}
bc= *_i32(a,uint32(n)+4)
o=n
x=bc+J
goto e
A:bf= *_i32(a,uint32(w)+4)
o=w
x=bf+K
goto e
B:L=int32(*_u16(a,uint32(at+c<<1)))
au= *_i32(a,uint32(o)+32)
if au<=L{goto L
}
av=L
M:aw=av|1610612736
goto C
L:bh= *_i32(a,uint32(o)+28)
av=bh+(L-au)
goto M
D:q= *_i32(a,uint32(l2)+4)
ay= *_i32(a,uint32(q)+20)
P=int32(*_u16(a,uint32(ax+d<<1)))
if!(P<ay){bm= *_i32(a,uint32(q)+12)
r=q
z=bm+P-ay
goto f
}
bl= *_i32(a,uint32(q)+4)
r=q
z=bl+P
goto f
E:bo= *_i32(a,uint32(y)+4)
r=y
z=bo+Q
goto f
F:R=int32(*_u16(a,uint32(az+d<<1)))
aA= *_i32(a,uint32(r)+32)
if aA<=R{goto N
}
aB=R
O:aC=aB|1610612736
goto G
N:bq= *_i32(a,uint32(r)+28)
aB=bq+(R-aA)
goto O
}
func Fn34361(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var o,al,b,am,A,p,an,ao,ap,aq,q,ar,B,C,r,e int32
var s,g,D,t,E,F,i,j,G,H,as,I,at,au,J,av int32
var u,aw,K,ax,ay,L,N,O,P,az,aA,aB,aC,v,aD,w int32
var k,Q,l,R,x,f,S,y,z,T,aE,U,V,W,X,Y int32
var Z,aa,c,d,ab,aF,ac,aG,ad,aH,ae,aI,n,aJ,aK,aL int32
var aM,af,h,ag,ah,ai,aj,ak int32
_=aB
o=0
al=m.G0
b=al-48
m.G0=b
am= *_i32(a,uint32(l8))
if am<=o{goto l
}
ak=o
m:m.G0=b+48
return ak
l:A=0
*_i32(a,uint32(b)+44)=A
if l4==A{goto n
}
B=25896531
C=int32(*_u8(a,uint32(l2)))
if C==0{goto o
}
r=l2+1
e=B
s=8
g=C
p:D=int32(*_u8(a,uint32(e)))
if g!=D{i=e
j=g
goto c
}
if D==0{i=e
j=g
goto c
}
if s==0{i=e
j=g
goto c
}
t=1
E=e+t
F=int32(*_u8(a,uint32(r)))
if F!=0{r=r+t
e=E
s=s-t
g=F
goto p
}
i=E
j=0
c:G=i
H=j
q:as=int32(*_u8(a,uint32(G)))
I=H-as
if I!=0{goto g
}
at=Fn37981(m,l4,0,10)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto g
}
*_i32(a,uint32(l8))=2
r:x=Fn37997(m,l5)
a=m.M
*_i32(a,uint32(b)+44)=x
if x<l7{goto s
}
f=l7
t:if f<=0{goto h
}
S=f&7
if S==0{goto u
}
y=l5
z=l6
T=S
v:aE=int32(*_u8(a,uint32(y)))
*_u16(a,uint32(z))=uint16(aE)
U=z+2
V=1
W=y+V
X=T-V
if X!=0{y=W
z=U
T=X
goto v
}
Y=W
Z=U
aa=f& -8
w:if uint32(f)<8{goto h
}
c=Y
d=Z
ab=aa+8
x:aF=int32(*_u8(a,uint32(c)))
*_u16(a,uint32(d))=uint16(aF)
ac=2
aG=int32(*_u8(a,uint32(c+1)))
*_u16(a,uint32(d+ac))=uint16(aG)
ad=4
aH=int32(*_u8(a,uint32(c+ac)))
*_u16(a,uint32(d+ad))=uint16(aH)
ae=6
aI=int32(*_u8(a,uint32(c+3)))
*_u16(a,uint32(d+ae))=uint16(aI)
n=8
aJ=int32(*_u8(a,uint32(c+ad)))
*_u16(a,uint32(d+n))=uint16(aJ)
aK=int32(*_u8(a,uint32(c+5)))
*_u16(a,uint32(d+10))=uint16(aK)
aL=int32(*_u8(a,uint32(c+ae)))
*_u16(a,uint32(d+12))=uint16(aL)
aM=int32(*_u8(a,uint32(c+7)))
*_u16(a,uint32(d+14))=uint16(aM)
af=ab-n
if n<af{c=c+n
d=d+16
ab=af
goto x
}
h: *_i32(a,uint32(l8))= -127
d:h= *_i32(a,uint32(b)+44)
if l8==0{goto b
}
if h<0{goto b
}
ag= *_i32(a,uint32(l8))
if 0<ag{goto b
}
if h<l7{goto y
}
if l7==h{goto z
}
ai=15
A:aj=ai
B: *_i32(a,uint32(l8))=aj
b:ak=h
goto m
e:if 0<w{goto r
}
Q= *_i32(a,uint32(b)+44)
if Q<l7{goto C
}
l=l7
D:if l<=0{goto d
}
if k==0{goto d
}
if l<=0{goto i
}
R=l<<1
if R==0{goto i
}
base.MemoryCopy(m,l6,k,R)
i:goto d
f:aD= *_i32(a,uint32(l8))
w=aD
k=v
goto e
n:p=Fn35658(m,l0,l1,l8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l8))
if ao<=0{goto E
}
q=o
F:if p==0{v=q
goto f
}
Fn35641(m,p)
a=m.M
ar=m.ExcPending
if ar==0{v=q
goto f
}
a:return 0
E:ap=Fn35668(m,p,l2,b+44,l8)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
q=ap
goto F
g:J=Fn34460(m,l0,l1,l2,l3,l4,b+44,l8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
u= *_i32(a,uint32(l8))
if I!=0{w=u
k=J
goto e
}
if u<=0{w=u
k=J
goto e
}
*_i32(a,uint32(l8))=0
Fn34413(m,b+8,l4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
K=b+8
ax=int32(*_u8(a,uint32(K)+4))
switch ax{case 0:O=9844351
goto j
case 1:goto G
case 2:goto H
default:}
base.Wasm_trap_unreachable()
for{}
o:G=B
H=0
goto q
k:az=Fn34460(m,l0,l1,l2,l3,P,b+44,l8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn34397(m,b+8)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
v=az
goto f
j:P=O
goto k
G:O=b+27
goto j
H:ay= *_i32(a,uint32(K)+28)
L= *_i32(a,uint32(ay)+4)
if L!=0{goto I
}
N=9844351
J:P=N
goto k
I:N=L
goto J
C:l=Q
goto D
s:f=x
goto t
u:Y=l5
Z=l6
aa=f
goto w
y:ah=0
*_u16(a,uint32(l6+h<<1))=uint16(ah)
if ag== -124{aj=ah
goto B
}
goto b
z:ai= -124
goto A
}
func Fn34385(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var R,S,T,b,U,V,W,X,f,y,Y,z,g,A,q,Z int32
var aa,l,ab,B,r,ac,ad,h,n,C,s,D,ae,E,af,ag int32
var F,G,c,d,ah,ai,aj,ak,al,am,e,an,ao,ap,aq,ar int32
var as,H,at,I,au,J,i,t,av,K,j,L,u,aw,ax,o int32
var ay,v,az,aA,k,p,N,w,O,aB,P,aC,aD,Q,x int32
R=m.G0
S=m.G4
if R-S<65536{goto h
}
T=m.G0
b=T-32
m.G0=b
*_i32(a,uint32(b)+28)=l1
U= *_i32(a,uint32(l2))
V= *_i32(a,uint32(U)+44)
m.T0[V].(func(*base.Module,int32,int32,int32))(m,b+4,l2,l4)
a=m.M
W=m.ExcPending
if W!=0{goto f
}
X= *_i32(a,uint32(l4))
if 0<X{goto b
}
f=b+4
y=0
Y= *_i32(a,uint32(f)+16)
if Y<=y{G=y
goto i
}
z= *_i32(a,uint32(f))
if z!=0{goto j
}
l= *_i32(a,uint32(l2)+4)
ab= *_i32(a,uint32(f)+4)
B=0
r= *_i32(a,uint32(ab+B))
if B<=r{goto k
}
ad= *_i32(a,uint32(l)+12)
h=l
n=ad+r&2147483647
c: *_i32(a,uint32(b+28))=n
C= *_i32(a,uint32(f)+8)
if C!=0{goto l
}
af= *_i32(a,uint32(f)+12)
ag= *_i32(a,uint32(af+0))
F=ag
m: *_i32(a,uint32(l2)+12)=F
G=1
i:if G==0{goto b
}
c=1
n:d= *_i32(a,uint32(b)+28)
ah=Fn37990(m,d,8418371)
a=m.M
if ah==0{e=4
goto a
}
ai=Fn37990(m,d,8885066)
a=m.M
if ai==0{goto o
}
aj=Fn37990(m,d,8596724)
a=m.M
if aj==0{goto p
}
ak=Fn37990(m,d,8475327)
a=m.M
if ak==0{goto q
}
al=Fn37990(m,d,8400142)
a=m.M
if al==0{goto r
}
am=Fn37990(m,d,8495110)
a=m.M
if am!=0{goto d
}
e=3
a: *_i32(a,uint32(b))=0
an= *_i32(a,uint32(l2))
ao= *_i32(a,uint32(an)+32)
ap=m.T0[ao].(func(*base.Module,int32,int32,int32)int32)(m,l2,b,l4)
a=m.M
aq=m.ExcPending
if aq!=0{goto f
}
ar= *_i32(a,uint32(l4))
if 0<ar{goto b
}
as= *_i32(a,uint32(b))
if as<2{goto d
}
H= *_i32(a,uint32(l0)+8)
at= *_i32(a,uint32(H)+328)
if at!=259{goto s
}
I=0
t:au= *_i32(a,uint32(ap+I))
if au==0{goto d
}
J=1
*_u8(a,uint32(e+H)+600)=uint8(J)
*_u8(a,uint32(l0)+4)=uint8(J)
d:i=b+4
t=0
if c<t{x=t
goto g
}
av= *_i32(a,uint32(i)+16)
if av<=c{x=t
goto g
}
K= *_i32(a,uint32(i))
if K!=0{goto u
}
o= *_i32(a,uint32(l2)+4)
ay= *_i32(a,uint32(i)+4)
v= *_i32(a,uint32(ay+c<<2))
if 0<=v{goto v
}
aA= *_i32(a,uint32(o)+12)
k=o
p=aA+v&2147483647
e: *_i32(a,uint32(b+28))=p
N= *_i32(a,uint32(i)+8)
if N!=0{goto w
}
aC= *_i32(a,uint32(i)+12)
aD= *_i32(a,uint32(aC+c<<2))
Q=aD
x: *_i32(a,uint32(l2)+12)=Q
x=1
g:if x!=0{c=c+1
goto n
}
b:m.G0=b+32
return
h:base.Wasm_trap_unreachable()
for{}
f:return
j:g= *_i32(a,uint32(l2)+4)
A= *_i32(a,uint32(g)+20)
q=int32(*_u16(a,uint32(z+0)))
if!(q<A){aa= *_i32(a,uint32(g)+12)
h=g
n=aa+q-A
goto c
}
Z= *_i32(a,uint32(g)+4)
h=g
n=Z+q
goto c
k:ac= *_i32(a,uint32(l)+4)
h=l
n=ac+r
goto c
l:s=int32(*_u16(a,uint32(C+0)))
D= *_i32(a,uint32(h)+32)
if D<=s{goto y
}
E=s
z:F=E|1610612736
goto m
y:ae= *_i32(a,uint32(h)+28)
E=ae+(s-D)
goto z
o:e=5
goto a
p:e=0
goto a
q:e=1
goto a
r:e=2
goto a
s:I=4
goto t
u:j= *_i32(a,uint32(l2)+4)
L= *_i32(a,uint32(j)+20)
u=int32(*_u16(a,uint32(K+c<<1)))
if!(u<L){ax= *_i32(a,uint32(j)+12)
k=j
p=ax+u-L
goto e
}
aw= *_i32(a,uint32(j)+4)
k=j
p=aw+u
goto e
v:az= *_i32(a,uint32(o)+4)
k=o
p=az+v
goto e
w:w=int32(*_u16(a,uint32(N+c<<1)))
O= *_i32(a,uint32(k)+32)
if O<=w{goto A
}
P=w
B:Q=P|1610612736
goto x
A:aB= *_i32(a,uint32(k)+28)
P=aB+(w-O)
goto B
}
func Fn34710(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,p,q,f,g,r,h,c,i,j,s,k,l,n,o,t int32
var u,v,w,x,y,z,E,d,A,F,G,H,I,B,C,J int32
var e,D int32
var K,L int64
b= *_i32(a,uint32(l0)+712)
p=l0+b<<2
q=p+308
f= *_i32(a,uint32(q))
g= *_i32(a,uint32(f)+20)
if g!=0{goto d
}
e:B= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(B)+8)
J= *_i32(a,uint32(C))
if 0<J{goto a
}
*_i32(a,uint32(C))=66048
e= *_i32(a,uint32(B)+12)
if e==0{goto a
}
D=0
*_u16(a,uint32(e)+40)=uint16(D)
*_u16(a,uint32(e)+8)=uint16(D)
L= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(e))=L
a:return
d:r=3
if l1<=r{goto f
}
h=l1
g:if g<h{goto h
}
c=b<<2+l0+304
i=b
j=f
i:s= *_i32(a,uint32(c+8))
*_i32(a,uint32(s)+4)=j
*_i32(a,uint32(j)+12)=s
k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+20)
if l==0{goto j
}
n=i-1
o=c-4
if h<=l{c=o
i=n
j=k
goto i
}
*_i32(a,uint32(l0)+712)=n
t=l
u=n
v=k
w=o+4
x=o+8
k:if 2<l1{goto a
}
if l1==t{goto b
}
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(y)+8)
E= *_i32(a,uint32(z))
if 0<E{goto b
}
*_i32(a,uint32(z))=66055
d= *_i32(a,uint32(y)+12)
if d==0{goto b
}
A=0
*_u16(a,uint32(d)+40)=uint16(A)
*_u16(a,uint32(d)+8)=uint16(A)
K= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(d))=K
b:F= *_i32(a,uint32(x))
*_i32(a,uint32(w))=F
*_i32(a,uint32(l0)+712)=u-1
G=Fn34700(m,v)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
Fn33742(m,G)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
goto a
j: *_i32(a,uint32(l0)+712)=i-1
goto e
f:h=r
goto g
h:t=g
u=b
v=f
w=q
x=p+312
goto k
c:return
}
func Fn35193(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,t,u,v,w,c,i,x,j,k,d,l,n,y,e int32
var o,p,z,q,A,r,B,b,f,C,D,E,F,s int32
if uint32(l1)<128{b=l1
goto a
}
g=int32(*_u8(a,uint32(l0)+22))
if g!=0{goto b
}
h=65535
c:if uint32(l1)<=uint32(h){goto d
}
if uint32(l1)<=1114111{goto e
}
B= *_i32(a,uint32(l0)+12)
b=B-1
a:f= *_i32(a,uint32(l0)+4)
C=int32(*_u8(a,uint32(l0)+23))
switch C{case 0:goto f
case 1:goto g
case 2:goto h
default:s= -1
}
i:return s
b:h=4095
goto c
d:t= *_i32(a,uint32(l0))
u=int32(*_u16(a,uint32(t+int32(uint32(l1)>>5)&134217726)))
b=u+l1&63
goto a
e:v= *_i32(a,uint32(l0)+16)
if v<=l1{goto j
}
c= *_i32(a,uint32(l0))
if g!=0{goto k
}
i=2040
l:x=int32(*_u16(a,uint32(c+int32(uint32(l1)>>13)&524286+i)))
j=int32(*_i16(a,uint32(c+int32(uint32(l1)>>8)&62+x<<1)))
k=j&65535
d=int32(uint32(l1)>>4)
l=d&31
if 0<=j{goto m
}
e=1
o=2
p=c+k&32767<<(uint(e)%32)+d&24<<(uint(e)%32)+int32(uint32(l)>>(uint(o)%32))&6
z=int32(*_u16(a,uint32(p)))
q=d&7<<(uint(e)%32)
A=int32(*_u16(a,uint32(p+q)+2))
r=z<<(uint(q+o)%32)&196608|A
n:b=r+l1&15
goto a
j:w= *_i32(a,uint32(l0)+12)
b=w-2
goto a
k:i=128
goto l
m:n=1
y=int32(*_u16(a,uint32(c+l<<(uint(n)%32)+k<<(uint(n)%32))))
r=y
goto n
h:F=int32(*_u8(a,uint32(b+f)))
s=F
goto i
g:E= *_i32(a,uint32(f+b<<2))
return E
f:D=int32(*_u16(a,uint32(f+b<<1)))
return D
}
func Fn35933(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,p,h,e,i,f,j,q,k,g,l,b,n,o,r int32
var s,t,u,v int32
var w,x int64
if l0!=0{goto c
}
Fn37790(m,9260482,9125825,441,8890593)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9021527,9125825,448,8890593)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn37790(m,8690312,9125825,444,8890593)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Fn37790(m,9435990,9125825,443,8890593)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn37790(m,9260521,9125825,442,8890593)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:if l1==0{goto g
}
if l3<0{goto f
}
c= *_i32(a,uint32(l1))
if uint32(c)<=uint32(l3){goto e
}
d= *_i32(a,uint32(l0))
p= *_i32(a,uint32(d+l3<<2))
if p!=l2{goto d
}
h=c-1
*_i32(a,uint32(l1))=h
if uint32(h)<=uint32(l3){goto b
}
e=(c+(l3^ -1))&3
if e!=0{goto h
}
g=l3
i:if uint32(c-l3-2)<3{goto b
}
l=g^ -1+c
b=d+g<<2
j:n=4
w= *_i64(a,uint32(b+n))
*_i64(a,uint32(b))=w
x= *_i64(a,uint32(b+12))
*_i64(a,uint32(b+8))=x
o=l-n
if o!=0{l=o
b=b+16
goto j
}
b:return
h:i=e
f=d+l3<<2
k:j=f+4
q= *_i32(a,uint32(j))
*_i32(a,uint32(f))=q
k=i-1
if k!=0{i=k
f=j
goto k
}
g=e+l3
goto i
a:return
}
func Fn35955(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,y,e,k,b,c,g,l,z,A,h,f,n,o,p,B int32
var C,D,E,q,r,s,F,G,H,i,j,I,J,K,L,t int32
var u,v,w,x,N int32
_=F
d=0
y=m.G0
e=y-16
m.G0=e
k= *_i32(a,uint32(l0))
if k==d{goto b
}
b=d
c=k
g=d
c:l= *_i32(a,uint32(c)+16)
if l&2!=0{goto d
}
F=Fn35951(m,c+8,l1+b,l2|l,e+12)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(e)+12)
i=H+b
e:j=i+l1
I= *_i32(a,uint32(l0+g<<2)+4)
if I!=0{goto f
}
L=8236
*_u16(a,uint32(j))=uint16(L)
t=2
g:u=t+i
v=g+1
w= *_i32(a,uint32(l0+v<<2))
if w!=0{b=u
c=w
g=v
goto c
}
x=u
h: *_i32(a,uint32(l3))=x
m.G0=e+16
return
i:Fn37790(m,9260736,9126149,2001,8652327)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:x=d
goto h
d:z=35
*_u8(a,uint32(l1+b))=uint8(z)
A= *_i32(a,uint32(c)+8)
if A!=0{goto j
}
s=0
k:i=b+1+s
goto e
j:h=0
f=b+(l1+2)
l:n= *_i32(a,uint32(c)+12)
if n==0{goto i
}
o=1
p=h+n
B=int32(*_u8(a,uint32(p)))
C=int32(*_u8(a,uint32(int32(uint32(B)>>4))+uint32(_consts[213])))
*_u8(a,uint32(f-o))=uint8(C)
D=int32(*_u8(a,uint32(p)))
E=int32(*_u8(a,uint32(D&15)+uint32(_consts[213])))
*_u8(a,uint32(f))=uint8(E)
q=h+o
r= *_i32(a,uint32(c)+8)
if uint32(q)<uint32(r){h=q
f=f+2
goto l
}
s=r<<1
goto k
a:return
f:J=int32(*(*uint8)(unsafe.Add(a,_consts[214])))
*_u8(a,uint32(j)+2)=uint8(J)
K=int32(*(*uint16)(unsafe.Add(a,_consts[215])))
*_u16(a,uint32(j))=uint16(K)
t=3
goto g
}
func Fn36044(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,B,b,C,q,j,D,r,c,E,F,G,h,H,e,I int32
var s,J,t,K,L,N,f,O,P,Q,R,S,T,U,V,W int32
var X,i,u,Y,Z,k,l,n,v,w,x,o,y,p,aa,ab int32
var z,ac,ad,ae,d,af,ag,A int32
g=0
B=m.G0
b=B-96
m.G0=b
if l1==g{c=g
goto c
}
C= *_i32(a,uint32(l1))
if C!=0{c=g
goto c
}
q= *_i32(a,uint32(l1)+1896)
if q==0{c=g
goto c
}
j= *_i32(a,uint32(q)+672)
if j==0{c=g
goto c
}
D=Fn16428(m,j)
a=m.M
if D!=0{goto g
}
r=0
h:c=r
c:if c==0{goto i
}
E= *_i32(a,uint32(c)+44)
F=Fn19997(m,E,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=Fn36085(m,F,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+92)=h
e= -1
if h==0{d=e
goto b
}
I= *_i32(a,uint32(c)+44)
s=Fn19997(m,I,b+92)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if l2!=0{goto j
}
i=s
u=h
k:Y= *_i32(a,uint32(l3))
if Y!=i{goto d
}
Z= *_i32(a,uint32(l3)+4)
k=0
if i==k{p=k
goto e
}
l=Z
n=u
v=i
l:w=int32(*_u8(a,uint32(l)))
x=int32(*_u8(a,uint32(n)))
if w==x{goto m
}
p=w-x
e:if p!=0{goto d
}
d=0
b:Fn36083(m,h,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn20024(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
A=d
n:m.G0=b+96
return A
g:r=j
goto h
i:A= -1
goto n
a:return 0
j: *_i32(a,uint32(b)+12)=64
t=Fn18477(m,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if t==0{goto o
}
f=Fn17984(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if f==0{d=e
goto b
}
P=Fn17991(m,f,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto p
}
q:Fn17985(m,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d=e
goto b
o:L=int32(*(*uint8)(unsafe.Add(a,_consts[216])))
if L&1==0{d=e
goto b
}
*_i32(a,uint32(b))=l2
Fn36001(m,1,9775037,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d=e
goto b
r:U=Fn17994(m,f,b+16,b+12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+12)
Fn17985(m,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if U==0{d=e
goto b
}
i=W
u=b+16
goto k
p:R=Fn17992(m,f,h,s)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto r
}
goto q
d:aa= *(*int32)(unsafe.Add(a,_consts[216]))
if aa!=0{goto s
}
t:z= *_i32(a,uint32(l0)+8)
if z!=0{goto u
}
f:ad=Fn36095(m,8746962)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l0)+8)=ad
d= -11
goto b
m:o=1
y=v-o
if y!=0{l=l+o
n=n+o
v=y
goto l
}
p=k
goto e
s:Fn36001(m,-1,9805584,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto t
u:Fn36083(m,z,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto f
goto f
}
func Fn36220(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,t,k,u,v,w,x,l,n,b,y,o,z,A,B,C int32
var e,D,f,g,p,E,F,h,q,i,G,c,H,I,J,K int32
var r,L,N,O,P,s,Q int32
var j int64
d=0
t= *_i32(a,uint32(l1)+20)
if t==d{goto a
}
k= *_i32(a,uint32(l0)+20)
if k==0{goto a
}
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l1))
if u!=v{goto a
}
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(l1)+4)
if w!=x{goto a
}
if k<=0{goto d
}
l=25
n=24
b=d
e:y= *_i32(a,uint32(l1)+20)
if y<=b{c=b
goto b
}
o=b+(l0+n)
z=int32(*_u8(a,uint32(o)))
A=int32(*_u8(a,uint32(b+(l1+n))))
if z!=A{c=b
goto b
}
B= *_i32(a,uint32(l2)+8)
C= *_i32(a,uint32(B))
e=m.T0[C].(func(*base.Module,int32)int32)(m,o)
a=m.M
D=m.ExcPending
if D!=0{goto f
}
if 2<=e{goto g
}
h:i=b+e
G= *_i32(a,uint32(l0)+20)
if i<G{b=i
goto e
}
c=i
b:H= *_i32(a,uint32(l1)+16)
if H==0{goto c
}
I= *_i32(a,uint32(l1)+20)
if c<I{goto c
}
J= *_i32(a,uint32(l0)+20)
if c<J{goto c
}
K= *_i32(a,uint32(l0)+16)
r=base.B2i32(K==0)
i: *_i32(a,uint32(l0)+20)=c
L= *_i32(a,uint32(l0)+8)
N= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=L&N
O= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(l1)+12)
if r!=0{goto j
}
s=O&P
k: *_i32(a,uint32(l0)+12)=s
return
a:Q=0
*_u8(a,uint32(l0)+24)=uint8(Q)
j=0
*_i64(a,uint32(l0)+16)=j
*_i64(a,uint32(l0)+8)=j
*_i64(a,uint32(l0))=j
return
d:c=d
goto b
f:return
g:f=b+(l0+l)
g=b+(l1+l)
p=e-1
l:E=int32(*_u8(a,uint32(f)))
F=int32(*_u8(a,uint32(g)))
if E!=F{c=b
goto b
}
h=1
q=p-h
if q!=0{f=f+h
g=g+h
p=q
goto l
}
goto h
c: *_i32(a,uint32(l0)+16)=0
r=1
goto i
j:s=0
goto k
}
func Fn36465(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,b,h,p,q,r,s,t,u,e,i,j,v,c int32
var f,w,k,x,y,z,A,d,B,C,D,E,g int32
var F,G int64
l=m.G0
n=m.G4
if l-n<65536{goto f
}
o=m.G0
b=o-2080
m.G0=b
h=0
if l1==h{g=h
goto b
}
p= *_i32(a,uint32(l0)+96)
switch p{case 0,1:goto g
case 2:goto h
default:e=0
}
c: *_i32(a,uint32(b)+28)=e
*_i32(a,uint32(b)+24)=b+32
i=26
*_i32(a,uint32(b)+20)=i
j= *_i32(a,uint32(l0)+128)
if j==0{g=i
goto b
}
Fn36457(m,j,b+24,b+20,l2,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= *_i32(a,uint32(l0)+128)
f= *_i32(a,uint32(l0)+144)
if f==0{goto d
}
F= *_i64(a,uint32(f)+8)
G= *_i64(a,uint32(c)+112)
if F==G{goto d
}
Fn36459(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
d:k= *_i32(a,uint32(c)+540)
if k==0{goto e
}
x= *_i32(a,uint32(k)+20)
if x==31{goto i
}
j:z= *_i32(a,uint32(c)+508)
A= *_i32(a,uint32(c)+500)
d=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,c,2080,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if d==0{goto e
}
C= *_i32(a,uint32(c)+540)
base.MemoryCopy(m,d,C,int32(2080))
D= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(d)+16)=D
*_i32(a,uint32(l0)+144)=d
e:E= *_i32(a,uint32(b)+20)
g=E
b:m.G0=b+2080
return g
f:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(b)+16)=l0+16540
t=Fn37958(m,b+32,2048,8621941,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=t
goto c
g:q=int32(*_u16(a,uint32(l0)+16))
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=l0+16540
r=Fn37958(m,b+32,2048,9094954,b)
a=m.M
s=m.ExcPending
if s==0{e=r
goto c
}
a:return 0
i:y= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=y+1
goto j
}
func Fn37094(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,X,Y,y,d,i,j,k,z,Z,A,e,B,C,l,D int32
var n,o,E,aa,F,f,G,H,p,I,q,r,J,ab,K,g int32
var ac,ad,s,ae,L,af,ag,ah,ai,aj,ak,N,t,O,al,P int32
var am,Q,an,R,ao,u,S,T,ap,v,U,w,x,V,aq,W int32
var h,ar,as,at,au,c int32
b=0
if l0==b{c=b
goto a
}
if l1==0{c=b
goto a
}
X= *_i32(a,uint32(l0)+184)
if X==0{c=b
goto a
}
Y= *_i32(a,uint32(l1)+4)
switch Y-1{case 0:goto i
default:case 17:c=b
goto a
}
h:t= *_i32(a,uint32(l1)+32)
if t==0{c=b
goto a
}
O= *_i32(a,uint32(t)+44)
if O==0{c=b
goto a
}
al= *_i32(a,uint32(l1)+8)
P=Fn15517(m,O,al,l2)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if P==0{goto j
}
u=P
k:S= *_i32(a,uint32(u)+56)
if S==0{c=b
goto a
}
T=Fn15433(m,l1,S)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if T==0{c=b
goto a
}
v= *_i32(a,uint32(T)+8)
U=8772801
if v==U{goto l
}
if v==0{goto m
}
w=v
x=U
n:V=int32(*_u8(a,uint32(w)))
aq=int32(*_u8(a,uint32(x)))
if V!=aq{goto o
}
W=1
if V!=0{w=w+W
x=x+W
goto n
}
h=1
e:if h==0{c=b
goto a
}
ar= *_i32(a,uint32(l0)+184)
as= *_i32(a,uint32(u)+48)
at=Fn15102(m,ar,as,-1)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
c=at
a:return c
i:y= *_i32(a,uint32(l1)+44)
if y==0{goto h
}
d=y
p:i= *_i32(a,uint32(d)+8)
if i==l2{goto q
}
if i==0{goto r
}
if l2==0{goto s
}
j=i
k=l2
t:z=int32(*_u8(a,uint32(j)))
Z=int32(*_u8(a,uint32(k)))
if z!=Z{goto u
}
A=1
if z!=0{j=j+A
k=k+A
goto t
}
e=1
c:if e==0{goto d
}
B= *_i32(a,uint32(d)+36)
if B==0{goto v
}
H=B
w:p= *_i32(a,uint32(H)+8)
I=8772801
if p==I{goto x
}
if p==0{goto y
}
q=p
r=I
z:J=int32(*_u8(a,uint32(q)))
ab=int32(*_u8(a,uint32(r)))
if J!=ab{goto A
}
K=1
if J!=0{q=q+K
r=r+K
goto z
}
g=1
f:if g==0{goto d
}
B:ac= *_i32(a,uint32(l1)+32)
ad= *_i32(a,uint32(d)+12)
s=Fn15371(m,ac,ad,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
L= *_i32(a,uint32(l0)+184)
if s==0{goto C
}
ah=Fn15102(m,L,s,-1)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
aj= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[aj].(func(*base.Module,int32))(m,s)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
return ah
d:N= *_i32(a,uint32(d)+24)
if N!=0{d=N
goto p
}
goto h
q:e=1
goto c
r:e=0
goto c
s:e=0
goto c
u:e=0
goto c
v:C= *_i32(a,uint32(l1)+36)
if C==0{goto d
}
l= *_i32(a,uint32(C)+8)
D=8772801
if l==D{goto D
}
if l==0{goto E
}
n=l
o=D
F:E=int32(*_u8(a,uint32(n)))
aa=int32(*_u8(a,uint32(o)))
if E!=aa{goto G
}
F=1
if E!=0{n=n+F
o=o+F
goto F
}
f=1
g:if f!=0{goto B
}
G= *_i32(a,uint32(d)+36)
if G==0{goto d
}
H=G
goto w
D:f=1
goto g
E:f=0
goto g
G:f=0
goto g
x:g=1
goto f
y:g=0
goto f
A:g=0
goto f
b:return 0
C:af=Fn15102(m,L,9844351,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
return af
j:Q= *_i32(a,uint32(t)+48)
if Q==0{c=b
goto a
}
an= *_i32(a,uint32(l1)+8)
R=Fn15517(m,Q,an,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if R==0{c=b
goto a
}
u=R
goto k
l:h=1
goto e
m:h=0
goto e
o:h=0
goto e
}
func Fn37734(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var G,b,h,k,H,d,I,l,n int32
var o,e,p,q,i,r,s,t,f,u,v,w,x,y,z,J int64
var K,A,g,c,B,j,C,D,E,F,L,N int64
G=m.G0
b=G-48
m.G0=b
*_i32(a,uint32(l2))=0
if l1|int64(-9223372036854775807-1)==0{goto a
}
if uint64(l1)<2{goto b
}
h=16
k=b+h
H=m.G0
d=H-h
m.G0=d
I=m.G0
l=I-h
m.G0=l
o=3087900671
e=3671234140
c:if 4294967295<uint64(e){goto d
}
i=e
e:r= -4-i*-1266874889709551616
s=4000000000
t=base.I64_div_u_s(r,s)
f=t
u=r-t*s
f:if 4294967295<uint64(f){goto g
}
x=f
h:y=x+i<<32
*_i64(a,uint32(d))=y
z=9223372036
*_i64(a,uint32(d)+8)=z
n=16
m.G0=l+n
*_i64(a,uint32(k))=y
*_i64(a,uint32(k)+8)=z
m.G0=d+n
J= *_i64(a,uint32(b)+24)
K= *_i64(a,uint32(b)+16)
if base.B2i32(J==0)&base.B2i32(uint64(K)<uint64(l1))!=0{goto a
}
b:A=1000000000
g=0
c=32
B=int64(uint64(l1)>>(uint(c)%64))
j=4294967295
C=l1&j
D=C*A
E=int64(uint64(D)>>(uint(c)%64))+C*g
F=A*B+E&j
*_i64(a,uint32(b)+8)=g+g*l1+B*g+int64(uint64(E)>>(uint(c)%64))+int64(uint64(F)>>(uint(c)%64))
*_i64(a,uint32(b))=D&j|F<<(uint(c)%64)
L= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=L
N= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=N
m.G0=b+48
return
a: *_i32(a,uint32(l2))=1
goto b
d:p=e-1
q=o+4000000000
if uint64(q)<4294967296{o=q
e=p
goto c
}
i=p
goto e
g:v=f-1
w=u+4000000000
if uint64(w)<4294967296{f=v
u=w
goto f
}
x=v
goto h
}
func Fn37989(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var n,o,A,d,p,e,q,r,f,s,c,h,t,i,u,v int32
var w,j,k,x,l,y,g,z,a int32
n=l1&255
if n!=0{goto d
}
A=Fn37997(m,l0)
b=m.M
return A+l0
a:return a
b:h= *(*int32)(unsafe.Add(b,uint32(c)))
t= -2139062144
if(16843008-h|h)&t!=t{l=c
goto c
}
i=c
u=h
e:v=u^n*16843009
w= -2139062144
if(16843008-v|v)&w!=w{l=i
goto c
}
j=i+4
k= *(*int32)(unsafe.Add(b,uint32(j)))
x= -2139062144
if(16843008-k|k)&x==x{i=j
u=k
goto e
}
l=j
c:y=l-1
f:g=y+1
z=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if z==0{a=g
goto a
}
if z!=l1&255{y=g
goto f
}
a=g
goto a
g:d=l0+1
if d&3==0{goto h
}
p=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
if p==0{a=d
goto a
}
if p==l1&255{a=d
goto a
}
e=l0+2
if e&3==0{goto i
}
q=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
if q==0{a=e
goto a
}
if q==l1&255{a=e
goto a
}
r=3
f=l0+r
if f&r==0{goto j
}
s=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
if s==0{a=f
goto a
}
if s==l1&255{a=f
goto a
}
c=l0+4
goto b
d:if l0&3==0{c=l0
goto b
}
o=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if o==0{goto k
}
if o!=l1&255{goto g
}
return l0
k:return l0
h:c=d
goto b
i:c=e
goto b
j:c=f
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
