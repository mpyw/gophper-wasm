//go:build !arm64 && !amd64

package p229
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p228"
"math"
"unsafe"
)
func Fn280(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,c,q,r,s,t,u,e,v,w,x int32
var f,y,d,z,A,g,B,C,D,h,E,F,i,G,H,j int32
var I int32
var J float32
_=G
k=m.G0
b=k-32
m.G0=b
l= *_i32(a,uint32(l0)+28)
if l!=0{goto b
}
o=Fn13254(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=o
c=9854496
c:q=Fn13254(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=q
s= *_i32(a,uint32(c+4))
Fn11552(m,b+16,8465355,3,base.B2i32(s!=0))
a=m.M
t=m.ExcPending
if t!=0{goto a
}
J= *_f32(a,uint32(c+8))
Fn11550(m,b+16,8507242,6,base.I64_trunc_sat_f32_s(J))
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e= *_i32(a,uint32(c+12))
if e!=0{goto d
}
Fn11551(m,b+16,9020799,11)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e:x= *_i32(a,uint32(l1))
f= *_i32(a,uint32(c))
y=Fn37997(m,f)
a=m.M
d=Fn13251(m,x,f,y)
a=m.M
if d==0{goto f
}
h= *_i32(a,uint32(d))
E= *_i32(a,uint32(d)+4)
F= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(b)+4)=E
*_i32(a,uint32(b))=h
i=h
g:G=Fn13301(m,i,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j=c+16
I= *_i32(a,uint32(j))
if I!=0{c=j
goto c
}
h:m.G0=b+32
return
b:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto h
}
a:return
d:Fn11555(m,b+16,9020799,11,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto e
f:z=Fn13254(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=z
g= *_i32(a,uint32(c))
B=Fn37997(m,g)
a=m.M
Fn11557(m,l1,g,B,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b))
i=D
goto g
}
func Fn309(m*base.Module,l0 int32,l1 int64,l2 int64){a:=m.M
var c,o,p,q,r,b,e,g,j,s,f,t,u,v,w,h int32
var x,i,y,z,A,k,d,B,l,C,D,E,F int32
var G,H,n,I int64
_,_=q,v
c= *(*int32)(unsafe.Add(a,_consts[0]))
if c==0{goto c
}
G= *_i64(a,uint32(c-16))
if G!=l1{goto c
}
H=int64(*_u32(a,uint32(c-8)))
if l2==H{o= *_i32(a,uint32(c))
*_i32(a,uint32(c))=o+1
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=c
return
}
c:p= *(*int32)(unsafe.Add(a,_consts[1]))
q=Fn11547(m,l0,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b= *_i32(a,uint32(l0))
e=b-16
g=base.I32_wrap_i64(l2)
if 9223372035<uint64(l1){goto e
}
if 999999999<uint32(g){goto f
}
*_i32(a,uint32(e)+8)=g
*_i64(a,uint32(e))=l1
j=0
s=(base.B2i32(g!=j)|base.B2i32(l1!=0))&0
*_u8(a,uint32(e)+12)=uint8(s)
f=j
d:if f!=0{goto g
}
n= *_i64(a,uint32(e))
if 9223372036<=uint64(n){goto h
}
h=4
*_i32(a,uint32(b)+40)=h
*_i64(a,uint32(b)+32)=n
*_i32(a,uint32(b)+56)=h
x= *_i32(a,uint32(b)+44)
i= -4
*_i32(a,uint32(b)+44)=x&i
I=int64(*_u32(a,uint32(b-8)))
*_i64(a,uint32(b)+48)=I
y= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=y&i
z= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=z&i
A=int32(*_u8(a,uint32(b-h)))
if A!=0{goto i
}
k=2
j: *_i32(a,uint32(b)+72)=k
d= *(*int32)(unsafe.Add(a,_consts[0]))
if d==0{goto b
}
B= *_i32(a,uint32(d))
l=B-1
*_i32(a,uint32(d))=l
if l==0{goto k
}
D= *_i32(a,uint32(d)+4)
if D&-1008!=0{goto b
}
Fn13207(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[0]))=b
F= *_i32(a,uint32(b))
*_i32(a,uint32(b))=F+1
return
a:return
e:f=10
goto d
f:f=11
goto d
g:Fn307(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
h:u= *(*int32)(unsafe.Add(a,_consts[2]))
v=Fn11970(m,u,9517320,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
i:k=3
goto j
k:Fn13596(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
goto b
}
func Fn507(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,o,F,d,G,c,p,j,b,e,H,q,I,k,l,r int32
var s,t,f,u,g,v,J,h,n,K,w,L,x,N,O,y int32
var z,P,A,Q,R,S,B,T,U,C,V,i,W,X,Y,Z int32
var D,aa int32
_=X
E= *_i32(a,uint32(l0)+28)
if E!=1{goto f
}
c=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p==8{goto g
}
y=p
h:if y&255!=6{goto i
}
U= *_i32(a,uint32(c))
C=Fn567(m,0,U,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if C==0{goto b
}
i=C
c:W= *(*int32)(unsafe.Add(a,_consts[3]))
X=Fn11547(m,l1,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l1))
*_i32(a,uint32(Z-8))=i
return
f:o=1
Fn11502(m,o,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
G=m.ExcPending
if G==0{return
}
a:return
b:D=0
Fn10898(m,D,2,9027122,D)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
g:j= *_i32(a,uint32(c))
b= *(*int32)(unsafe.Add(a,_consts[3]))
if b==0{h=j
goto e
}
e= *_i32(a,uint32(j)+16)
if e==b{h=j
goto e
}
H=int32(*_u8(a,uint32(b)+16))
if H&1!=0{goto j
}
t=e
k:f= *_i32(a,uint32(t)+8)
u=base.B2i32(f==b)
if f==b{g=u
goto d
}
if f!=0{t=f
goto k
}
g=u
d:v=g
l:if v==0{goto m
}
J= *_i32(a,uint32(c))
h=J
e:n=Fn567(m,h,0,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if n==0{goto b
}
if h==0{i=n
goto c
}
w=Fn20025(m,n)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if w!=0{i=w
goto c
}
x=0
Fn10898(m,x,2,9041220,x)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
m:O=int32(*_u8(a,uint32(l0)+56))
y=O
goto h
j:q= *_i32(a,uint32(e)+312)
if q==0{goto n
}
I= *_i32(a,uint32(e)+328)
k=I
l=q-1
o:r= *_i32(a,uint32(k))
s=base.B2i32(r==b)
if r==b{g=s
goto d
}
if l!=0{k=k+4
l=l-1
goto o
}
g=s
goto d
n:v=0
goto l
i:z=Fn11520(m,c,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if z==0{goto p
}
B=Fn567(m,0,z,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if B!=0{i=B
goto c
}
goto b
p:A= *(*int32)(unsafe.Add(a,_consts[3]))
if A==0{goto q
}
R= *_i32(a,uint32(A)+4)
Fn11503(m,5,1,R+20,0,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
q:Fn11503(m,9,1,0,34,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
}
func Fn543(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,c,s,t,h,u,i,j,v,b,k,w,g,x,y,l int32
var z,d,n,A,o,p,B,e,f,C,q,D int32
r=m.G0
c=r-256
m.G0=c
s= *_i32(a,uint32(l0)+28)
if s!=0{goto c
}
h=Fn17917(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if h!=0{goto d
}
e:d= *(*int32)(unsafe.Add(a,_consts[4]))
if d!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+256
return
c:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto b
}
a:return
d:i= *(*int32)(unsafe.Add(a,_consts[4]))
if i==0{goto h
}
b=i
i:k=h
j:w= *_i32(a,uint32(b)+64)
g=base.I32_rem_s(w+1,int32(16))
*_i32(a,uint32(b)+64)=g
x= *_i32(a,uint32(b)+68)
if x==g{goto k
}
l: *_i32(a,uint32(b+g<<2))=k
l=Fn17917(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if l!=0{k=l
goto j
}
goto e
h:j=Fn11492(m,1,72)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[4]))=j
b=j
goto i
k:y=base.I32_rem_s(base.I32_extend8_s(g+1),int32(16))
*_i32(a,uint32(b)+68)=y
goto l
m:o=base.I32_rem_s(n+1,int32(16))
*_i32(a,uint32(d)+68)=o
p= *_i32(a,uint32(d+o<<2))
if p!=0{goto n
}
*_i32(a,uint32(l1)+8)=2
goto b
f:n= *_i32(a,uint32(d)+68)
A= *_i32(a,uint32(d)+64)
if n!=A{goto m
}
goto g
n:Fn17924(m,p,c,256)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=Fn37997(m,c)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
q=f+20
if e!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
D=0
*_u8(a,uint32(e+q))=uint8(D)
goto b
o:base.MemoryCopy(m,q,c,e)
goto p
}
func Fn550(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,c,o,p,q,r,s,t,u,e,v,b,f,w int32
var g,h,x,y,z,A,B,C,D,i,d,E,F,G,j,H int32
var I,J int32
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
c=n-16
m.G0=c
o=0
*_u8(a,uint32(c)+15)=uint8(o)
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+15
q=Fn11538(m,p,9136266,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!= -1{goto d
}
e:m.G0=c+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:s=int32(*_u8(a,uint32(c)+15))
t=Fn13254(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=t
if s!=0{goto f
}
e=306
g:v=m.G0
b=v-32
m.G0=b
*_i32(a,uint32(b)+8)=1
f= *(*int32)(unsafe.Add(a,_consts[5]))
if f==0{goto h
}
w= *_i32(a,uint32(f)+52)
g=w
i:h=Fn18720(m,g,4,9123421,338)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+16)=h
if h!=0{goto j
}
k:m.G0=b+32
goto e
f:e=305
goto g
h:g=0
goto i
j: *_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+24)=11731
*_i32(a,uint32(b)+20)=1
*_i32(a,uint32(b)+28)=b+8
y= *(*int32)(unsafe.Add(a,_consts[5]))
Fn18718(m,y,11729,11730,b+20)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+16)
B= *_i32(a,uint32(b)+12)
Fn37972(m,A,B,4,11732)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+12)
if 0<D{goto l
}
b:I= *_i32(a,uint32(b)+16)
Fn18829(m,I,9123421,349)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto k
l:i=0
d=0
m:E= *_i32(a,uint32(b)+16)
F= *_i32(a,uint32(E+d))
m.T0[e].(func(*base.Module,int32,int32))(m,F,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=i+1
H= *_i32(a,uint32(b)+12)
if j<H{i=j
d=d+4
goto m
}
goto b
goto b
}
func Fn631(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,n,e,o,v,p,h,i,w,q,x,y,c,d,z int32
var r,s,f,t,A,g,B,C,j,D,E,k,F,G,l,H int32
var I int32
u=m.G0
b=u-48
m.G0=b
n= *(*int32)(unsafe.Add(a,_consts[6]))
if n<0{goto d
}
p=n
e:h=Fn18785(m,l0+152,p)
a=m.M
if h==0{goto b
}
i= *_i32(a,uint32(h)+4)
if i==0{goto b
}
w= *_i32(a,uint32(i)+96)
if w==0{goto b
}
*_i32(a,uint32(b)+44)=0
q=b+44
if q!=0{goto f
}
g: *_i32(a,uint32(b)+8)=265
y= *_i32(a,uint32(h)+104)
*_i32(a,uint32(b))=y
c= *_i32(a,uint32(b)+44)
d=Fn11462(m,(c+28)&-8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
r=d+20
if c!=0{goto h
}
i:s=0
*_u8(a,uint32(c+r))=uint8(s)
*_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=d
f= *_i32(a,uint32(i)+96)
t= *_i32(a,uint32(f)+44)
A=int32(*_u8(a,uint32(t)+6))
if A&4==s{k=t
goto c
}
g=Fn11446(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(f)+44)
base.MemoryCopy(m,g,C,int32(156))
j= *_i32(a,uint32(g)+8)
D=int32(*_u8(a,uint32(j)+4))
if D&64!=0{k=g
goto c
}
E= *_i32(a,uint32(j))
*_i32(a,uint32(j))=E+1
k=g
c:F= *_i32(a,uint32(f)+56)
G= *_i32(a,uint32(f)+52)
l=0
Fn12023(m,k,F,G,l,2,b,l,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn13803(m,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:m.G0=b+48
return
d:e=0
o=Fn18783(m,1,e,e,e,e)
a=m.M
v=m.ExcPending
if v==0{*(*int32)(unsafe.Add(a,_consts[6]))=o
p=o
goto e
}
a:return
f:x= *_i32(a,uint32(l1)+584)
*_i32(a,uint32(q))=x
goto g
h:base.MemoryCopy(m,r,l1+588,c)
goto i
}
func Fn1106(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,r,s,g,i,c,d,t,j,u,k,e,f,v int32
var l,w,h int32
var x,y,z,n,o int64
p=m.G0
b=p-32
m.G0=b
*_i64(a,uint32(b)+16)=0
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+16
r=Fn11538(m,q,8784366,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!= -1{goto c
}
d:m.G0=b+32
return
a:return
c:x= *_i64(a,uint32(b)+24)
y=base.I64_rem_s(x,int64(7))
g=base.I32_rem_u_s((base.I32_wrap_i64(y)+8)&255,int32(7))
z= *_i64(a,uint32(b)+16)
n=1
o=z-n
if uint64(o)<=uint64(n){goto e
}
*_i64(a,uint32(l1))=base.I64_extend_i32_s(g)
h=4
b: *_i32(a,uint32(l1)+8)=h
goto d
e:if base.I32_wrap_i64(o)!=1{goto f
}
k= *_i32(a,uint32(g<<2)+uint32(_consts[8]))
e=Fn37997(m,k)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
l=f+20
if e!=0{goto g
}
h: *_i32(a,uint32(l1))=f
w=0
*_u8(a,uint32(e+l))=uint8(w)
h=262
goto b
f:i= *_i32(a,uint32(g<<2)+uint32(_consts[7]))
c=Fn37997(m,i)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto i
}
j: *_i32(a,uint32(l1))=d
u=0
*_u8(a,uint32(c+j))=uint8(u)
h=262
goto b
i:base.MemoryCopy(m,j,i,c)
goto j
g:base.MemoryCopy(m,l,k,e)
goto h
}
func Fn1168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,b,c,k,l,f,n,d,o,g,p,q,r,e,s,h int32
var i,t,u,v int32
j=m.G0
b=j-48
m.G0=b
if l1==2{goto c
}
d:q= *_i32(a,uint32(l4)+120)
if q!=0{goto e
}
f:m.G0=b+48
return 0
c:c= *_i32(a,uint32(l4)+188)
if c==0{goto b
}
k=int32(*_u8(a,uint32(c)+4))
if k&64!=0{goto b
}
l= *_i32(a,uint32(c))
f=l-1
*_i32(a,uint32(c))=f
if f!=0{goto b
}
Fn11415(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:d=Fn11462(m,(l3+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(d)+16)=l3
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
g=d+20
if l3!=0{goto g
}
h: *_i32(a,uint32(l4)+188)=d
p=0
*_u8(a,uint32(l3+g))=uint8(p)
goto d
a:return 0
g:base.MemoryCopy(m,g,l2,l3)
goto h
e:r= *_i32(a,uint32(l4)+504)
*_i32(a,uint32(l4)+504)=r+1
*_i32(a,uint32(b)+24)=4
*_i32(a,uint32(b)+8)=776
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(l1)
*_i32(a,uint32(b))=l4+504
e=Fn11462(m,(l3+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(e)+16)=l3
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
h=e+20
if l3!=0{goto i
}
j:i=0
*_u8(a,uint32(h+l3))=uint8(i)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=e
Fn1191(m,l4,l4+120,i,3,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn13803(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn13803(m,b+32)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto f
i:base.MemoryCopy(m,h,l2,l3)
goto j
}
func Fn1355(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,I,b,j,k,J,d,K,L,l,n,N,o,e,O,P int32
var p,q,Q,r,s,f,t,u,R,S,T,U,c,v,w,g int32
var V,h,x,y,z,A,W,X,B,Y,Z,aa,C,D,E,F int32
var G,H,ab int32
i=0
I=m.G0
b=I-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
if uint32(j-3)<=4294967293{goto f
}
d=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto g
}
l=1
n=Fn11520(m,d,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if n==0{C=d
D=l
goto c
}
o=n
h:if j==1{goto i
}
e=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==6{goto j
}
p=2
q=Fn11520(m,e,p)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if q==0{C=e
D=p
goto c
}
r=q
k:s=r+20
l:f= *_i32(a,uint32(l0)+16)
t=f-16
u= *_i32(a,uint32(t))
if u==0{goto m
}
U= *_i32(a,uint32(u))
c=o+20
if c==0{goto n
}
v=1
w=0
g=Fn15204(m,c,-1,w)
a=m.M
if g==w{h=v
goto d
}
if c==g{h=v
goto d
}
V=int32(*_u8(a,uint32(g)))
h=base.B2i32(V&255!=0)
d:x=h
o:if x!=0{goto p
}
B=Fn15378(m,U,0,c,s)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if B==0{goto q
}
Fn1735(m,B,l1,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:m.G0=b+16
return
e:Fn11503(m,E,G,0,H,F)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
f:k=1
Fn11502(m,k,2)
a=m.M
J=m.ExcPending
if J==0{E=k
F=i
G=i
H=0
goto e
}
a:return
c:E=9
F=C
G=D
H=4
goto e
g:L= *_i32(a,uint32(d))
o=L
goto h
i:s=0
goto l
j:P= *_i32(a,uint32(e))
r=P
goto k
m:R= *_i32(a,uint32(f)+16)
S= *_i32(a,uint32(R)+4)
*_i32(a,uint32(b))=S
Fn13876(m,0,9202913,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
n:x= -1
goto o
p:y= *_i32(a,uint32(f-12))
if y!=0{goto r
}
s:A=10401464
t:W=int32(*_u8(a,uint32(A)+9))
Fn1428(m,5,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:z= *_i32(a,uint32(y)+4)
if z!=0{A=z
goto t
}
goto s
q:Fn1428(m,11,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
goto b
}
func Fn1360(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,r,s,d,g,h,t,u,v,i,j,w,x,y int32
var e,k,l,f,c,z,A,n,B,C,o,D,E,F,G int32
p=m.G0
b=p-32
m.G0=b
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+28
*_i32(a,uint32(b)+16)=b+24
r=Fn11538(m,q,8635180,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
d= *_i32(a,uint32(l0)+16)
g=d-16
h= *_i32(a,uint32(g))
if h==0{goto d
}
i= *_i32(a,uint32(h))
j= *_i32(a,uint32(d-12))
if j==0{goto c
}
w=int32(*_u8(a,uint32(j)+24))
if w!=2{goto c
}
x= *_i32(a,uint32(i)+4)
if x==13{goto e
}
e= *_i32(a,uint32(b)+28)
if uint32(e)<3{goto c
}
if e<3{goto c
}
k= *_i32(a,uint32(b)+24)
l=k+e-3
f=k
f:c=Fn37982(m,f,93,l+1-f)
a=m.M
if c==0{goto c
}
z=int32(*_u8(a,uint32(c)+2))
if z==62{goto g
}
h:n=c+1
if uint32(n)<=uint32(l){f=n
goto f
}
c:B= *_i32(a,uint32(b)+24)
C= *_i32(a,uint32(b)+28)
o=Fn15388(m,i,B,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if o==0{goto i
}
Fn1735(m,o,l1,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+32
return
a:return
d:t= *_i32(a,uint32(d)+16)
u= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b))=u
Fn13876(m,0,9202913,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
j:Fn1427(m,5,8722939,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
e:Fn1427(m,9,8537314,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
g:A=int32(*_u8(a,uint32(c)+1))
if A==93{goto j
}
goto h
i:Fn1428(m,11,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
goto b
}
func Fn1850(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,S,c,l,T,U,n,o,B,V,C,D,E,p,q,W int32
var r,F,h,s,G,X,H,t,I,d,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,ao,e,ap,f,u,aq int32
var ar,v,w,J,as,K,L,N,x,y,at,z,O,i,A,P int32
var au,Q,R,av,aw,b int32
var j,k int64
if l1==0{goto g
}
if l2!=0{goto h
}
g=9357792
i:S=m.G0
c=S-32
m.G0=c
l=int32(*_u8(a,uint32(g)))
if l!=0{goto j
}
k:U=Fn37989(m,l1,base.I32_extend8_s(l))
a=m.M
h=U
d:m.G0=c+32
s=h-l1
G=l1+s
X=int32(*_u8(a,uint32(G)))
if X!=0{goto l
}
Q=l1
R=s
m:av=Fn15539(m,l0,R,Q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b=av
b:return b
g:return 0
h:g=9718160
goto i
n:j=0
*_i64(a,uint32(c)+24)=j
*_i64(a,uint32(c)+16)=j
*_i64(a,uint32(c)+8)=j
*_i64(a,uint32(c))=j
n=g+1
o=l
o:B=c+int32(uint32(o)>>3)&28
V= *_i32(a,uint32(B))
C=1
*_i32(a,uint32(B))=int32(int64(V)|int64(C<<(uint(o)%32)))
D=int32(*_u8(a,uint32(n)))
if D!=0{n=n+C
o=D
goto o
}
E=int32(*_u8(a,uint32(l1)))
if E==0{h=l1
goto d
}
p=l1
q=E
p:W= *_i32(a,uint32(c+int32(uint32(q)>>3)&28))
if int32(uint32(W)>>(uint(q)%32))&1!=0{h=p
goto d
}
r=p+1
F=int32(*_u8(a,uint32(r)))
if F!=0{p=r
q=F
goto p
}
h=r
goto d
j:T=int32(*_u8(a,uint32(g)+1))
if T!=0{goto n
}
goto k
l:H=l1
t=G
I=s
q:d= -1
Y=Fn15539(m,l0,I,H)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<0{b=d
goto b
}
aa=int32(*_u8(a,uint32(t)))
switch aa-9{case 0:goto r
case 1:goto s
default:case 4:goto t
case 25:goto u
case 29:goto v
case 51:goto w
case 53:goto x
}
c:e=t+1
ap=m.G0
f=ap-32
m.G0=f
u=int32(*_u8(a,uint32(g)))
if u!=0{goto y
}
f:ar=Fn37989(m,e,base.I32_extend8_s(u))
a=m.M
i=ar
e:m.G0=f+32
A=i-e
P=A+e
au=int32(*_u8(a,uint32(P)))
if au!=0{H=e
t=P
I=A
goto q
}
Q=e
R=A
goto m
a:return 0
t:an=Fn15539(m,l0,5,9359374)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an<0{b=d
goto b
}
goto c
s:al=Fn15539(m,l0,5,9359397)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 0<=al{goto c
}
b=d
goto b
r:aj=Fn15539(m,l0,4,9359356)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if 0<=aj{goto c
}
b=d
goto b
u:ah=Fn15539(m,l0,6,9359053)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if 0<=ah{goto c
}
b=d
goto b
x:af=Fn15539(m,l0,4,9359065)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if 0<=af{goto c
}
b=d
goto b
w:ad=Fn15539(m,l0,4,9359060)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if 0<=ad{goto c
}
b=d
goto b
v:ab=Fn15539(m,l0,5,9359271)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if 0<=ab{goto c
}
b=d
goto b
z:k=0
*_i64(a,uint32(f)+24)=k
*_i64(a,uint32(f)+16)=k
*_i64(a,uint32(f)+8)=k
*_i64(a,uint32(f))=k
v=g+1
w=u
A:J=f+int32(uint32(w)>>3)&28
as= *_i32(a,uint32(J))
K=1
*_i32(a,uint32(J))=int32(int64(as)|int64(K<<(uint(w)%32)))
L=int32(*_u8(a,uint32(v)))
if L!=0{v=v+K
w=L
goto A
}
N=int32(*_u8(a,uint32(e)))
if N==0{i=e
goto e
}
x=e
y=N
B:at= *_i32(a,uint32(f+int32(uint32(y)>>3)&28))
if int32(uint32(at)>>(uint(y)%32))&1!=0{i=x
goto e
}
z=x+1
O=int32(*_u8(a,uint32(z)))
if O!=0{x=z
y=O
goto B
}
i=z
goto e
y:aq=int32(*_u8(a,uint32(g)+1))
if aq!=0{goto z
}
goto f
goto f
}
func Fn1991(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,q,c,r,s,t,b,u,g,v,w,d,e,l,x,h int32
var f,i,y,j,n,z,o,A,B,C,D,E,F,G,H,I int32
var J,K,p,L,N int32
var O int64
_=F
k=0
q=m.G0
c=q-16
m.G0=c
r= *_i32(a,uint32(l0)+8)
if r==k{goto b
}
b=Fn11470(m,1,16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
O=int64(*_u32(a,uint32(l0)+4))
g=Fn1910(m,O)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b))=g
w= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=w
d= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=d
if d!=0{goto c
}
J=Fn13257(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=J
p=g
d:Fn11415(m,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn11415(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e:m.G0=c+16
return
b:s=Fn13254(m)
a=m.M
t=m.ExcPending
if t==0{*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=s
goto e
}
a:return
c:e=4
l=k
f:x= *_i32(a,uint32(l0))
h=x+e
f=4
i= *_i32(a,uint32(h-f))
y= *_i32(a,uint32(h))
j=e+g
n= *_i32(a,uint32(h+f))
*_i32(a,uint32(j+f))=n
*_i32(a,uint32(j))=y
*_i32(a,uint32(j-f))=i
if n&65280!=0{goto g
}
h:o=l+1
A= *_i32(a,uint32(l0)+8)
if uint32(o)<uint32(A){e=e+16
l=o
goto f
}
B=Fn13257(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=B
i:Fn1988(m,b,c,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l1))
F=Fn13301(m,E,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+8)
if H!=0{goto i
}
I= *_i32(a,uint32(b))
p=I
goto d
g:z= *_i32(a,uint32(i))
*_i32(a,uint32(i))=z+1
goto h
}
func Fn2277(m*base.Module,l0 int32)int32{a:=m.M
var l,u,c,v,g,w,h,x,y,z,n,f,A,B,C,o int32
var p,b,e,i,D,E,j,F,G,q,H,I,J,k,r,s int32
var t,K,L,d int32
l=0
u=m.G0
c=u-32
m.G0=c
v=int32(*_u8(a,uint32(l0)+44))
if v&1!=0{d=l
goto a
}
g= *_i32(a,uint32(l0)+16)
w=int32(*_u8(a,uint32(l0)+41))
if w&1!=0{goto c
}
if g==0{d=l
goto a
}
h=Fn37997(m,g)
a=m.M
if 1073741824<=uint32(h){goto d
}
z= *_i32(a,uint32(l0)+24)
n=h<<2|1
f=Fn11463(m,z,n)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if f==0{goto e
}
*_i32(a,uint32(l0)+24)=f
o= *_i32(a,uint32(l0)+16)
p=int32(*_u8(a,uint32(o)))
if p!=0{goto f
}
t=f
g:K=0
*_u8(a,uint32(t))=uint8(K)
L= *_i32(a,uint32(l0)+24)
d=L
a:m.G0=c+32
return d
c:d=g
goto a
d: *_i32(a,uint32(c))=h
x= *(*int32)(unsafe.Add(a,_consts[9]))
Fn2270(m,l0,x,8581527,c)
a=m.M
y=m.ExcPending
if y==0{d=0
goto a
}
b:return 0
e: *_i32(a,uint32(c)+16)=n
B= *(*int32)(unsafe.Add(a,_consts[9]))
Fn2270(m,l0,B,8581527,c+16)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
d=0
goto a
f:b=f
e=o
i=p
h:if uint32((i-32)&255)<=94{goto i
}
D=92
*_u8(a,uint32(b))=uint8(D)
E=int32(*_u8(a,uint32(e)))
j=48
F=int32(uint32(E)>>6)|j
*_u8(a,uint32(b)+1)=uint8(F)
G=int32(*_u8(a,uint32(e)))
q=7
H=int32(uint32(G)>>3)&q|j
*_u8(a,uint32(b)+2)=uint8(H)
I=int32(*_u8(a,uint32(e)))
J=I&q|j
*_u8(a,uint32(b)+3)=uint8(J)
k=b+4
j:r=e+1
s=int32(*_u8(a,uint32(r)))
if s!=0{b=k
e=r
i=s
goto h
}
t=k
goto g
i: *_u8(a,uint32(b))=uint8(i)
k=b+1
goto j
}
func Fn2333(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int32){a:=m.M
var p,q,r,s,g,h,e,i,t,u,c,j,k,l,v,n int32
var b,d,w,x,y,z,A,B,C,o,D,f,E,F,G int32
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
s=int32(*_u8(a,uint32(l0)+8))
if s==7{goto f
}
Fn2329(m,l0,l1,l2,l3)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:G=m.G0
m.G0=G+32
return
e:base.Wasm_trap_unreachable()
for{}
f:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+4)
if h&32!=0{goto b
}
*_i32(a,uint32(g)+4)=h|32
e= *_i32(a,uint32(l0))
i= *_i32(a,uint32(e)+20)
if i!=0{goto g
}
f=e
h:E= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=E& -33
goto b
g:t= *_i32(a,uint32(e)+8)
u= *_i32(a,uint32(e)+16)
c=u
j=i
i:k=int32(*_u8(a,uint32(c+8)))
switch k{case 0:goto c
default:n=k
b=c
case 10:goto j
}
k:if n&255==7{goto l
}
Fn2329(m,b,l1,l2,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:o=j-1
if o!=0{c=c+(32-t<<2&16)
j=o
goto i
}
D= *_i32(a,uint32(l0))
f=D
goto h
j:l= *_i32(a,uint32(c))
v=int32(*_u8(a,uint32(l)+16))
n=v
b=l+8
goto k
l:d= *_i32(a,uint32(b))
w= *_i32(a,uint32(d))
if uint32(w)<2{goto d
}
x=Fn13279(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=x
z=int32(*_u8(a,uint32(d)+4))
if z&64!=0{goto d
}
A= *_i32(a,uint32(d))
*_i32(a,uint32(d))=A-1
d:Fn2333(m,b,l1,l2,l3)
a=m.M
B=m.ExcPending
if B==0{goto c
}
a:return
}
func Fn2763(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,u,k,v,g,w,x,l,n,y,o,p,q,r,z int32
var b,A,B,C,e,s,D,E,h,f,c,d,F,t,G,H int32
var I int32
i=0
j=1
u= *_i32(a,uint32(l0)+28)
if u!=j{goto c
}
g=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==6{goto d
}
l=1
n=Fn11520(m,g,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if n!=0{b=n
goto b
}
o=g
p=9
q=l
r=4
e:Fn11503(m,p,q,0,r,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
b:A= *_i32(a,uint32(b)+16)
if 4097<=uint32(A){goto f
}
C= *(*int32)(unsafe.Add(a,_consts[9]))
e=b+20
if e!=0{goto g
}
h=0
h: *(*int32)(unsafe.Add(a,_consts[9]))=C
if h!=0{goto i
}
f=e
j:if e!=f{goto k
}
*_i32(a,uint32(l1))=b
H=int32(*_u8(a,uint32(b)+4))
if H&64!=0{goto l
}
I= *_i32(a,uint32(b))
*_i32(a,uint32(b))=I+1
*_i32(a,uint32(l1)+8)=262
return
c:k=1
Fn11502(m,k,k)
a=m.M
v=m.ExcPending
if v==0{o=i
p=j
q=i
r=0
goto e
}
a:return
d:x= *_i32(a,uint32(g))
b=x
goto b
f:Fn11511(m,1,8841766,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
g:s=0
D=Fn14224(m,s,e,s,0,5)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
h=D
goto h
i:f=h
goto j
k:c=Fn37997(m,f)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
t=d+20
if c!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
G=0
*_u8(a,uint32(c+t))=uint8(G)
return
m:base.MemoryCopy(m,t,f,c)
goto n
l: *_i32(a,uint32(l1)+8)=6
return
}
func Fn2798(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,as,d,at,B,au,v,i,av,aw,ax,C,D,ay,E,F int32
var az,aA,aB,G,b,aC,w,j,aD,aE,aF,H,I,aG,J,K int32
var aH,aI,aJ,L,c,aK,o,p,N,aL,O,aM,e,q,P,aN int32
var aO,aP,h,aQ,aR,k,aS,x,aT,Q,r,y,aU,R,aV,aW int32
var S,s,T,aX,l,n,U,aY,z,V,W,aZ,X,a0,Y,Z int32
var aa,t,ab,u,ac,ad,ae,af,ag,ah,f,g,ai,aj,ak,al int32
var am,an,ao,ap,a1,a2,a3 int32
var aq,ar,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int64
A=0
as=m.G0
d=as-32
m.G0=d
at= *_i32(a,uint32(l0)+28)
if at!=2{goto h
}
v=1
i=l0+48
av=Fn2785(m,i,d+28,v,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
if av==0{goto i
}
w=2
j=l0- -64
aD=Fn2785(m,j,d+24,w,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto c
}
if aD!=0{goto j
}
aF= *(*int32)(unsafe.Add(a,_consts[10]))
if aF!=0{o=j
p=w
goto d
}
H=int32(*_u8(a,uint32(j)+8))
if H==10{goto k
}
J=j
K=H
l:switch K&255-2{case 0:goto m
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
default:L=8793884
}
B:c=L
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
o=j
p=w
d:N=0
Fn11503(m,1,p,N,N,o)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
f:m.G0=d+32
return
j:O= *_i32(a,uint32(d)+24)
aq=0
aM=m.G0
e=aM-32
m.G0=e
*_i64(a,uint32(e)+8)=3
q=base.I32_wrap_i64(aq)&268435455
*_i32(a,uint32(e)+20)=q
*_i32(a,uint32(e)+24)=q
*_u32(a,uint32(e)+28)=uint32(aq)
if q!=0{goto C
}
P=base.B2i32(q!=0)
D: *_i32(a,uint32(e)+4)=P
*_i32(a,uint32(e)+16)=e+20
aN=Fn31598(m,O,e+4)
a=m.M
m.G0=e+32
if aN==0{goto E
}
h= *(*int32)(unsafe.Add(a,_consts[11]))
aQ= *_i32(a,uint32(h)+24)
aR= *_i32(a,uint32(h)+16)
k=Fn11462(m,(aQ-int32(uint32(aR^-1)>>30)&1)<<4- -64)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
ar=0
*_i64(a,uint32(k)+8)=ar
*_i64(a,uint32(k))=ar
x=k+16
Fn13598(m,x,h)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
Q=0
*_i32(a,uint32(x)+24)=Q
r= *_i32(a,uint32(h)+24)
if r==Q{goto e
}
y=k+48
aU=int32(*_u8(a,uint32(h)+19))
if aU&2==0{goto g
}
R= *_i32(a,uint32(h)+216)
if R==0{goto g
}
aV= *(*int32)(unsafe.Add(a,_consts[12]))
aW= *_i32(a,uint32(aV+R))
S=aW
F:s= *_i32(a,uint32(S))
T=s+r<<4
aX=int32(*_u8(a,uint32(h)))
if aX!=1{goto G
}
aa=r&3
if aa!=0{goto H
}
ag=y
ah=s
I:if uint32((r-1)&268435455)<3{goto e
}
f=ag
g=ah
J:a6= *_i64(a,uint32(g)+8)
*_i64(a,uint32(f)+8)=a6
a7= *_i64(a,uint32(g))
*_i64(a,uint32(f))=a7
ai=24
a8= *_i64(a,uint32(g+ai))
*_i64(a,uint32(f+ai))=a8
aj=16
a9= *_i64(a,uint32(g+aj))
*_i64(a,uint32(f+aj))=a9
ak=40
ba= *_i64(a,uint32(g+ak))
*_i64(a,uint32(f+ak))=ba
al=32
bb= *_i64(a,uint32(g+al))
*_i64(a,uint32(f+al))=bb
am=48
bc= *_i64(a,uint32(g+am))
*_i64(a,uint32(f+am))=bc
an=56
bd= *_i64(a,uint32(g+an))
*_i64(a,uint32(f+an))=bd
ao= -64
ap=g-ao
if ap!=T{f=f-ao
g=ap
goto J
}
e:Fn14160(m,k)
a=m.M
a1=m.ExcPending
if a1!=0{goto c
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=x
a2= *_i32(a,uint32(d)+28)
Fn14159(m,k,a2,O)
a=m.M
a3=m.ExcPending
if a3!=0{goto c
}
goto f
h:B=2
Fn11502(m,B,B)
a=m.M
au=m.ExcPending
if au==0{o=A
p=A
goto d
}
c:return
i:ax= *(*int32)(unsafe.Add(a,_consts[10]))
if ax!=0{o=i
p=v
goto d
}
C=int32(*_u8(a,uint32(i)+8))
if C==10{goto K
}
E=i
F=C
L:switch F&255-2{case 0:goto M
case 1:goto N
case 2:goto O
case 3:goto P
case 4:goto Q
case 5:goto R
case 6:goto S
case 7:goto T
case 8,9,13,15:goto U
case 10:goto V
case 11:goto W
case 12:goto X
case 14:goto Y
case 16:goto Z
case 17:goto aa
default:G=8793884
}
ab:b=G
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto c
}
o=i
p=v
goto d
Z:G=8787396
goto ab
N:b=8879606
goto b
M:b=8905609
goto b
U:base.Wasm_trap_unreachable()
for{}
aa:b=8524527
goto b
Y:b=9023364
goto b
X:b=9017202
goto b
R:b=8423666
goto b
W:b=8952703
goto b
V:b=8952984
goto b
T:b=8987399
goto b
Q:b=8850815
goto b
P:b=8524692
goto b
O:b=8482294
goto b
S:az= *_i32(a,uint32(E))
aA= *_i32(a,uint32(az)+16)
aB= *_i32(a,uint32(aA)+4)
b=aB+20
goto b
K:D= *_i32(a,uint32(i))
ay=int32(*_u8(a,uint32(D)+16))
E=D+8
F=ay
goto L
z:L=8787396
goto B
n:c=8879606
goto a
m:c=8905609
goto a
u:base.Wasm_trap_unreachable()
for{}
A:c=8524527
goto a
y:c=9023364
goto a
x:c=9017202
goto a
r:c=8423666
goto a
w:c=8952703
goto a
v:c=8952984
goto a
t:c=8987399
goto a
q:c=8850815
goto a
p:c=8524692
goto a
o:c=8482294
goto a
s:aH= *_i32(a,uint32(J))
aI= *_i32(a,uint32(aH)+16)
aJ= *_i32(a,uint32(aI)+4)
c=aJ+20
goto a
k:I= *_i32(a,uint32(j))
aG=int32(*_u8(a,uint32(I)+16))
J=I+8
K=aG
goto l
C:P=2
goto D
E:aO= *(*int32)(unsafe.Add(a,_consts[13]))
Fn11514(m,aO,2,8698476,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
goto f
g:S=h+32
goto F
G:l=y
n=s
ac:U=4
aY= *_i32(a,uint32(n+U))
z= *_i32(a,uint32(n))
V=8
W= *_i32(a,uint32(n+V))
*_i32(a,uint32(l+V))=W
*_i32(a,uint32(l+U))=aY
*_i32(a,uint32(l))=z
if W&65280!=0{goto ad
}
ae:X=12
a0= *_i32(a,uint32(n+X))
*_i32(a,uint32(l+X))=a0
Y=16
Z=n+Y
if Z!=T{l=l+Y
n=Z
goto ac
}
goto e
ad:aZ= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aZ+1
goto ae
H:t=y
ab=aa
u=s
af:a4= *_i64(a,uint32(u)+8)
*_i64(a,uint32(t)+8)=a4
a5= *_i64(a,uint32(u))
*_i64(a,uint32(t))=a5
ac=16
ad=t+ac
ae=u+ac
af=ab-1
if af!=0{t=ad
ab=af
u=ae
goto af
}
ag=ad
ah=ae
goto I
}
func Fn2799(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,as,d,at,B,au,v,i,av,aw,ax,C,D,ay,E,F int32
var az,aA,aB,G,b,aC,w,j,aD,aE,aF,H,I,aG,J,K int32
var aH,aI,aJ,L,c,aK,o,p,N,aL,O,aM,e,q,P,aN int32
var aO,aP,h,aQ,aR,k,aS,x,aT,Q,r,y,aU,R,aV,aW int32
var S,s,T,aX,l,n,U,aY,z,V,W,aZ,X,a0,Y,Z int32
var aa,t,ab,u,ac,ad,ae,af,ag,ah,f,g,ai,aj,ak,al int32
var am,an,ao,ap,a1,a2,a3 int32
var aq,ar,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int64
A=0
as=m.G0
d=as-32
m.G0=d
at= *_i32(a,uint32(l0)+28)
if at!=2{goto h
}
v=1
i=l0+48
av=Fn2785(m,i,d+28,v,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
if av==0{goto i
}
w=2
j=l0- -64
aD=Fn2785(m,j,d+24,w,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto c
}
if aD!=0{goto j
}
aF= *(*int32)(unsafe.Add(a,_consts[10]))
if aF!=0{o=j
p=w
goto d
}
H=int32(*_u8(a,uint32(j)+8))
if H==10{goto k
}
J=j
K=H
l:switch K&255-2{case 0:goto m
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
default:L=8793884
}
B:c=L
a: *_i32(a,uint32(d))=c
Fn11510(m,2,8752155,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
o=j
p=w
d:N=0
Fn11503(m,1,p,N,N,o)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
f:m.G0=d+32
return
j:O= *_i32(a,uint32(d)+24)
aq=0
aM=m.G0
e=aM-32
m.G0=e
*_i64(a,uint32(e)+8)=3
q=base.I32_wrap_i64(aq)&268435455
*_i32(a,uint32(e)+20)=q
*_i32(a,uint32(e)+24)=q
*_u32(a,uint32(e)+28)=uint32(aq)
if q!=0{goto C
}
P=base.B2i32(q!=0)
D: *_i32(a,uint32(e)+4)=P
*_i32(a,uint32(e)+16)=e+20
aN=Fn31598(m,O,e+4)
a=m.M
m.G0=e+32
if aN==0{goto E
}
h= *(*int32)(unsafe.Add(a,_consts[11]))
aQ= *_i32(a,uint32(h)+24)
aR= *_i32(a,uint32(h)+16)
k=Fn11462(m,(aQ-int32(uint32(aR^-1)>>30)&1)<<4- -64)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
ar=0
*_i64(a,uint32(k)+8)=ar
*_i64(a,uint32(k))=ar
x=k+16
Fn13598(m,x,h)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
Q=0
*_i32(a,uint32(x)+24)=Q
r= *_i32(a,uint32(h)+24)
if r==Q{goto e
}
y=k+48
aU=int32(*_u8(a,uint32(h)+19))
if aU&2==0{goto g
}
R= *_i32(a,uint32(h)+216)
if R==0{goto g
}
aV= *(*int32)(unsafe.Add(a,_consts[12]))
aW= *_i32(a,uint32(aV+R))
S=aW
F:s= *_i32(a,uint32(S))
T=s+r<<4
aX=int32(*_u8(a,uint32(h)))
if aX!=1{goto G
}
aa=r&3
if aa!=0{goto H
}
ag=y
ah=s
I:if uint32((r-1)&268435455)<3{goto e
}
f=ag
g=ah
J:a6= *_i64(a,uint32(g)+8)
*_i64(a,uint32(f)+8)=a6
a7= *_i64(a,uint32(g))
*_i64(a,uint32(f))=a7
ai=24
a8= *_i64(a,uint32(g+ai))
*_i64(a,uint32(f+ai))=a8
aj=16
a9= *_i64(a,uint32(g+aj))
*_i64(a,uint32(f+aj))=a9
ak=40
ba= *_i64(a,uint32(g+ak))
*_i64(a,uint32(f+ak))=ba
al=32
bb= *_i64(a,uint32(g+al))
*_i64(a,uint32(f+al))=bb
am=48
bc= *_i64(a,uint32(g+am))
*_i64(a,uint32(f+am))=bc
an=56
bd= *_i64(a,uint32(g+an))
*_i64(a,uint32(f+an))=bd
ao= -64
ap=g-ao
if ap!=T{f=f-ao
g=ap
goto J
}
e:Fn14160(m,k)
a=m.M
a1=m.ExcPending
if a1!=0{goto c
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=x
a2= *_i32(a,uint32(d)+28)
Fn14152(m,k,a2,O)
a=m.M
a3=m.ExcPending
if a3!=0{goto c
}
goto f
h:B=2
Fn11502(m,B,B)
a=m.M
au=m.ExcPending
if au==0{o=A
p=A
goto d
}
c:return
i:ax= *(*int32)(unsafe.Add(a,_consts[10]))
if ax!=0{o=i
p=v
goto d
}
C=int32(*_u8(a,uint32(i)+8))
if C==10{goto K
}
E=i
F=C
L:switch F&255-2{case 0:goto M
case 1:goto N
case 2:goto O
case 3:goto P
case 4:goto Q
case 5:goto R
case 6:goto S
case 7:goto T
case 8,9,13,15:goto U
case 10:goto V
case 11:goto W
case 12:goto X
case 14:goto Y
case 16:goto Z
case 17:goto aa
default:G=8793884
}
ab:b=G
b: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto c
}
o=i
p=v
goto d
Z:G=8787396
goto ab
N:b=8879606
goto b
M:b=8905609
goto b
U:base.Wasm_trap_unreachable()
for{}
aa:b=8524527
goto b
Y:b=9023364
goto b
X:b=9017202
goto b
R:b=8423666
goto b
W:b=8952703
goto b
V:b=8952984
goto b
T:b=8987399
goto b
Q:b=8850815
goto b
P:b=8524692
goto b
O:b=8482294
goto b
S:az= *_i32(a,uint32(E))
aA= *_i32(a,uint32(az)+16)
aB= *_i32(a,uint32(aA)+4)
b=aB+20
goto b
K:D= *_i32(a,uint32(i))
ay=int32(*_u8(a,uint32(D)+16))
E=D+8
F=ay
goto L
z:L=8787396
goto B
n:c=8879606
goto a
m:c=8905609
goto a
u:base.Wasm_trap_unreachable()
for{}
A:c=8524527
goto a
y:c=9023364
goto a
x:c=9017202
goto a
r:c=8423666
goto a
w:c=8952703
goto a
v:c=8952984
goto a
t:c=8987399
goto a
q:c=8850815
goto a
p:c=8524692
goto a
o:c=8482294
goto a
s:aH= *_i32(a,uint32(J))
aI= *_i32(a,uint32(aH)+16)
aJ= *_i32(a,uint32(aI)+4)
c=aJ+20
goto a
k:I= *_i32(a,uint32(j))
aG=int32(*_u8(a,uint32(I)+16))
J=I+8
K=aG
goto l
C:P=2
goto D
E:aO= *(*int32)(unsafe.Add(a,_consts[13]))
Fn11514(m,aO,2,8698491,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
goto f
g:S=h+32
goto F
G:l=y
n=s
ac:U=4
aY= *_i32(a,uint32(n+U))
z= *_i32(a,uint32(n))
V=8
W= *_i32(a,uint32(n+V))
*_i32(a,uint32(l+V))=W
*_i32(a,uint32(l+U))=aY
*_i32(a,uint32(l))=z
if W&65280!=0{goto ad
}
ae:X=12
a0= *_i32(a,uint32(n+X))
*_i32(a,uint32(l+X))=a0
Y=16
Z=n+Y
if Z!=T{l=l+Y
n=Z
goto ac
}
goto e
ad:aZ= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aZ+1
goto ae
H:t=y
ab=aa
u=s
af:a4= *_i64(a,uint32(u)+8)
*_i64(a,uint32(t)+8)=a4
a5= *_i64(a,uint32(u))
*_i64(a,uint32(t))=a5
ac=16
ad=t+ac
ae=u+ac
af=ab-1
if af!=0{t=ad
ab=af
u=ae
goto af
}
ag=ad
ah=ae
goto I
}
func Fn3192(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,z,b,d,A,B,q,r,C,e,c,D,s,t int32
var u,f,E,g,h,i,j,F,G,v,w,x,H,I,k,l int32
var J,K,y,L int32
n=0
o= *_i32(a,uint32(l0)+28)
if uint32(o-3)<=4294967293{goto f
}
b= *_i32(a,uint32(l0)+16)
d=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto g
}
q=1
r=Fn11520(m,d,q)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if r!=0{e=r
goto c
}
g=9
h=d
i=q
j=4
d:Fn11503(m,g,i,0,j,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
b:J= *_i32(a,uint32(k))
K= *_i32(a,uint32(l))
y=Fn3193(m,J,K,e+20,D,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if y!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
return
e:Fn3105(m,b-8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=b-52
l=c
goto b
i:Fn3105(m,b-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k=c
l=b-52
goto b
j:Fn3105(m,b-8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
v=b-52
if f!=0{goto k
}
w=c
l:if f!=0{goto m
}
x=v
n:k=x
l=w
goto b
f:p=1
Fn11502(m,p,2)
a=m.M
z=m.ExcPending
if z==0{g=p
h=n
i=n
j=0
goto d
}
a:return
c:c=b-56
D= *_i32(a,uint32(e)+16)
if o==1{goto e
}
s=int32(*_u8(a,uint32(l0)+72))
if s==3{goto i
}
t=2
if s==t{goto e
}
u=l0- -64
f=Fn11523(m,u,2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if f!=2{goto j
}
g=9
h=u
i=2
j=t
goto d
g:B= *_i32(a,uint32(d))
e=B
goto c
k:w=v
goto l
m:x=c
goto n
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=y
return
}
func Fn3333(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,t,b,f,g,u,v,w,h,i,x,y,z,c,j,A int32
var k,l,B,C,D,n,E,o,F,p,q,d,G,H,r,I int32
var J,K,L,N,s int32
e=0
t=m.G0
b=t-32
m.G0=b
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+24)=e
Fn3096(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1)+28)
w=int32(*_u8(a,uint32(l1)+24))
h= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+8)=b+28
if w==8{goto c
}
i=0
d:x=Fn11539(m,v,i,9241041,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto b
}
z= *_i32(a,uint32(b)+24)
c= *_i32(a,uint32(z))
j=c-16
Fn3096(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k= *_i32(a,uint32(c-8))
if k==0{goto e
}
C= *_i32(a,uint32(b)+28)
D= *_i32(a,uint32(C))
n= *_i32(a,uint32(D-8))
if n==0{goto f
}
p=1
q=k+f>>(uint(p)%32)
d=c-12
if f&p!=0{goto g
}
r=g
h:I=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,q,n,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[15]))=K
L= *_i32(a,uint32(d))
if 0<L{goto i
}
if I!=0{goto j
}
s=2
k: *_i32(a,uint32(l2)+8)=s
b:m.G0=b+32
return
a:return
c:i=l1+16
goto d
e:l=0
Fn13876(m,l,8684739,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
f:E=int32(*_u8(a,uint32(l1)+24))
if E==8{goto l
}
o=2
m:Fn11514(m,0,o,9022213,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
l:o=1
goto m
g:G= *_i32(a,uint32(q))
H= *_i32(a,uint32(G+g))
r=H
goto h
i:Fn3104(m,j,9001414)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto b
j:s=3
goto k
}
func Fn3571(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,c,q,r,g,h,i,s,f,t,d,u int32
var e,v,j,w,k int32
l=m.G0
b=l-16
m.G0=b
Fn3096(m,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn3572(m,l0,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!= -1{goto b
}
k=1
c: *_i32(a,uint32(l1)+8)=k
m.G0=b+16
return
a:return
b:c= *_i32(a,uint32(b)+12)
if uint32(c)<=127{goto d
}
if uint32(c)<=2047{goto e
}
if uint32(c)<=65535{goto f
}
r=int32(uint32(c)>>12)&63|128
*_u8(a,uint32(b)+8)=uint8(r)
g=b+9
h=int32(uint32(c)>>18)| -16
i=3
g:s=int32(uint32(c)>>6)&63|128
*_u8(a,uint32(g))=uint8(s)
*_u8(a,uint32(b)+7)=uint8(h)
f=i
h:t=c&63|128
*_u8(a,uint32(b+7+f))=uint8(t)
d=f+1
i:u=0
*_u8(a,uint32(d+(b+7)))=uint8(u)
e=Fn11462(m,(d+28)&56)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
j=e+20
if d!=0{goto j
}
k: *_i32(a,uint32(l1))=e
w=0
*_u8(a,uint32(d+j))=uint8(w)
k=262
goto c
d: *_u8(a,uint32(b)+7)=uint8(c)
d=1
goto i
e:q=int32(uint32(c)>>6)|192
*_u8(a,uint32(b)+7)=uint8(q)
f=1
goto h
f:g=b+8
h=int32(uint32(c)>>12)| -32
i=2
goto g
j:base.MemoryCopy(m,j,b+7,d)
goto k
}
func Fn4076(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,k,l,d,n,o,t,e,f,g,h,p,q,r,s,u int32
var i,j,v,w,c int32
b=l3
if uint32(b)<=127{goto c
}
d=255
if b==58853{c=d
goto a
}
if b==8364{goto d
}
if 65510<uint32(b){c=d
goto a
}
if uint32(b)<=40891{goto e
}
if uint32(b)<57344{c=d
goto a
}
if b==65510{c=d
goto a
}
e=27737152
f= -114688
b:g=int32(*_u16(a,uint32(f+(e+b<<1))))
if g==65535{c=d
goto a
}
h= *_i32(a,uint32(l1))
if uint32(l2)<uint32(h+2){c=254
goto a
}
p=1
*_i32(a,uint32(l1))=h+p
q=65535
r=190
s=base.I32_div_u_s(g&q,r)
u=s-127
*_u8(a,uint32(h))=uint8(u)
i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+p
j=g-s*r
if uint32(j&q)<=62{goto f
}
w=j+65
*_u8(a,uint32(i))=uint8(w)
g:c=2
a:return base.I32_extend8_s(c)
c:k= *_i32(a,uint32(l1))
l=1
*_i32(a,uint32(l1))=k+l
*_u8(a,uint32(k))=uint8(b)
return l
d:n= *_i32(a,uint32(l1))
o=1
*_i32(a,uint32(l1))=n+o
t=128
*_u8(a,uint32(n))=uint8(t)
return o
e:if uint32(b-164)<942{goto h
}
if uint32(b)<=7742{c=d
goto a
}
e=27670848
f= -15486
goto b
h:e=27668960
f= -328
goto b
f:v=j|64
*_u8(a,uint32(i))=uint8(v)
goto g
}
func Fn4116(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,s,b,t,e,f,u,v,w,x,y,z,A,c int32
var h,B,i,C,g,j,D,E,k,l,n,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,o,d,U int32
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
if l0==0{goto g
}
b=l0
h:t= *_i32(a,uint32(l1)+44)
switch t-1{case 0:goto i
default:case 2:goto j
case 6:goto k
case 7:goto l
case 8:goto m
case 9:goto n
}
S=Fn3939(m,b,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
o=S
o:d=o
b:U=m.G0
m.G0=U+32
return d
f:base.Wasm_trap_unreachable()
for{}
g:s= *_i32(a,uint32(l1)+16)
b=s
goto h
n:Q=Fn3929(m,b,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=Q
goto b
m:O=Fn3932(m,b,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=O
goto b
l:L=Fn3926(m,b,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d=L
goto b
k:J=Fn3945(m,b,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=J
goto b
j:H=Fn3947(m,b,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=H
goto b
i:e= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l1)+4)
if 198<=uint32(f){goto p
}
if 7<uint32(e){goto c
}
w= *_i32(a,uint32(f<<5+e<<2)+uint32(_consts[16]))
x=m.T0[w].(func(*base.Module,int32)int32)(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
d:if c==0{goto q
}
*_i32(a,uint32(c)+12)=e
*_i32(a,uint32(c)+4)=f
h=Fn3940(m,c,l1,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h!=0{goto r
}
i= *_i32(a,uint32(l1)+64)
if i!=0{goto s
}
e:l=0
t:n=l
u:if n==0{o=c
goto o
}
F=Fn3936(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=F
goto b
c:z=Fn3934(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=z
goto d
p:if e-2!=0{goto c
}
u=Fn4134(m,b)
a=m.M
v=m.ExcPending
if v==0{c=u
goto d
}
a:return 0
q:d=0
goto b
r:n=h
goto u
s:C= *_i32(a,uint32(c)+16)
g=i
v:j=Fn3917(m,C,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if j==0{l=2
goto t
}
Fn3935(m,c,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k= *_i32(a,uint32(g)+68)
if k!=0{g=k
goto v
}
goto e
goto e
}
func Fn4273(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,t,i,u,J,e,v,w,x,K,L,f,N,O,P,y int32
var z,j,Q,R,S,A,T,U,V,W,X,B,C,Y,Z,aa int32
var g,d,ab,ac,ad,b,ae,af,D,l,ag,E,n,ah,F,k int32
var o,ai,c,aj,G,ak,al,p,am,q,r,s,H,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,h int32
var aC int64
I=m.G0
t=16
i=I-t
m.G0=i
u=i+12
J=m.G0
e=J-t
m.G0=e
*_i32(a,uint32(u))=0
v=0
w= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(w)+8)
if x==v{f=v
goto k
}
K= *_i32(a,uint32(w))
L= *_i32(a,uint32(K+x<<2-4))
f=L
k:N=int32(*_u8(a,uint32(l0)+40))
if N!=1{g=f
goto b
}
O= *_i32(a,uint32(f)+12)
if O!=2{d=f
goto c
}
P= *_i32(a,uint32(f)+4)
y=P-178
if 11<uint32(y){d=f
goto c
}
if int32(1)<<(uint(y)%32)&2371==0{d=f
goto c
}
z=Fn4325(m,l0,181,e+12)
a=m.M
j=Fn4325(m,l0,178,e+8)
a=m.M
if z!=0{goto l
}
if j!=0{goto f
}
A= *_i32(a,uint32(l0)+16)
T= *_i32(a,uint32(A)+8)
if T==0{goto m
}
U= *_i32(a,uint32(A))
V= *_i32(a,uint32(U))
g=V
b:if g!=0{d=g
goto c
}
b=0
d:m.G0=e+16
if b==0{goto n
}
ae= *_i32(a,uint32(b)+4)
if ae==3{goto o
}
p:D= *_i32(a,uint32(i)+12)
if D==1{goto q
}
n= *_i32(a,uint32(b)+36)
if n==0{goto g
}
ah= *_i32(a,uint32(n)+4)
if ah==2{goto r
}
F=0
s:k=F
t:if k!=0{goto u
}
g:o=2
ai= *_i32(a,uint32(l0)+4)
c=Fn4115(m,ai,o,o)
a=m.M
aj=m.ExcPending
if aj!=0{goto e
}
if c==0{h=o
goto a
}
aC= *_i64(a,uint32(l1))
*_i64(a,uint32(c)+52)=aC
G= *_i32(a,uint32(l0))
if G!=0{goto v
}
w:if D==1{goto x
}
s= *_i32(a,uint32(b)+36)
if s!=0{goto y
}
*_i32(a,uint32(b)+32)=c
z: *_i32(a,uint32(c)+24)=s
*_i32(a,uint32(c)+20)=0
*_i32(a,uint32(c)+28)=b
*_i32(a,uint32(b)+36)=c
h=0
a:m.G0=i+16
return h
c:ab= *_i32(a,uint32(d)+4)
if ab!=181{b=d
goto d
}
ac= *_i32(a,uint32(d)+12)
if ac!=2{b=d
goto d
}
ad= *_i32(a,uint32(d)+92)
b=ad
goto d
f:W= *_i32(a,uint32(j)+28)
if W!=0{goto A
}
X= *_i32(a,uint32(e)+8)
B=X-1
C= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(C)+8)
if uint32(Y)<=uint32(B){goto B
}
Z= *_i32(a,uint32(C))
aa= *_i32(a,uint32(Z+B<<2))
g=aa
goto b
l:if j!=0{goto C
}
D:S= *_i32(a,uint32(z)+92)
b=S
goto d
C:Q= *_i32(a,uint32(e)+12)
R= *_i32(a,uint32(e)+8)
if uint32(Q)<=uint32(R){goto f
}
goto D
m:g=0
goto b
A: *_i32(a,uint32(u))=1
g=j
goto b
B:g=0
goto b
n:h=1
goto a
h:az= *_i32(a,uint32(l0)+4)
aA= *_i32(a,uint32(az)+88)
Fn3790(m,l1,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto e
}
h=0
goto a
o:af= *_i32(a,uint32(b)+12)
if af==2{goto h
}
goto p
u:H=k+52
an= *_i32(a,uint32(k)+52)
if an!=0{goto i
}
ao= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(ao)+88)
aq= *_i32(a,uint32(l1)+4)
ar=Fn3788(m,H,ap,aq)
a=m.M
as=m.ExcPending
if as!=0{goto e
}
if ar!=0{goto i
}
h=2
goto a
q:l= *_i32(a,uint32(b)+24)
if l==0{goto g
}
ag= *_i32(a,uint32(l)+4)
if ag==2{goto E
}
E=0
F:k=E
goto t
E:E=l
goto F
r:F=n
goto s
e:return 0
v:ak= *_i32(a,uint32(G)+32)
al= *_i32(a,uint32(ak)+8)
*_i32(a,uint32(c)+48)=al
goto w
x:p= *_i32(a,uint32(b)+24)
if p!=0{goto G
}
q= *_i32(a,uint32(b)+28)
if q==0{goto H
}
*_i32(a,uint32(q)+32)=c
r=q
j: *_i32(a,uint32(c)+24)=p
*_i32(a,uint32(c)+20)=b
*_i32(a,uint32(c)+28)=r
*_i32(a,uint32(b)+24)=c
h=0
goto a
G: *_i32(a,uint32(p)+20)=c
am= *_i32(a,uint32(b)+28)
r=am
goto j
H:r=0
goto j
y: *_i32(a,uint32(s)+20)=c
goto z
i:at= *_i32(a,uint32(l0)+4)
au= *_i32(a,uint32(at)+88)
av= *_i32(a,uint32(l1))
aw= *_i32(a,uint32(l1)+4)
ax=Fn3793(m,H,au,av,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto e
}
if ax!=0{goto h
}
h=2
goto a
}
func Fn4318(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,h,i,D,E,F,G,H,j,k,I,d,l,n int32
var J,K,o,L,e,N,p,q,r,O,P,Q,R,f,s,t int32
var S,T,u,U,g,V,v,w,x,W,X,Y,Z,y,z,aa int32
var b,c,ab int32
A=m.G0
B=m.G4
if A-B<65536{goto e
}
C=m.G0
m.G0=C-32
h= *_i32(a,uint32(l1)+40)
switch h-1{case 0:goto f
case 1:goto g
default:}
switch h-161{case 0:goto h
default:case 12:goto i
}
y= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(y)+8)
if z==0{goto d
}
*_i32(a,uint32(y)+8)=z-1
d:aa= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+48)=aa
j:b=1
a:c=b
b:ab=m.G0
m.G0=ab+32
return c
e:base.Wasm_trap_unreachable()
for{}
i:f= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(f)+8)
if s==0{goto k
}
t=s-1
*_i32(a,uint32(f)+8)=t
S= *_i32(a,uint32(f))
T= *_i32(a,uint32(S+t<<2))
u=T
l:U= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+48)=U
g=1
V= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(V)+136)
if v==0{b=g
goto a
}
w= *_i32(a,uint32(v)+4)
if w==0{b=g
goto a
}
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,l0,u)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
*_i32(a,uint32(l0)+60)=x
if x==0{b=g
goto a
}
X= *_i32(a,uint32(l0)+60)
if X==0{goto m
}
n:Y= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(Y)+8)=0
Z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(Z)+144)=3
c=1
goto b
h:d= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(d)+8)
if l==0{goto o
}
n=l-1
*_i32(a,uint32(d)+8)=n
J= *_i32(a,uint32(d))
K= *_i32(a,uint32(J+n<<2))
o=K
p:L= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+48)=L
e=1
N= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(N)+136)
if p==0{b=e
goto a
}
q= *_i32(a,uint32(p))
if q==0{b=e
goto a
}
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,l0,o)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
*_i32(a,uint32(l0)+60)=r
if r==0{b=e
goto a
}
P= *_i32(a,uint32(l0)+60)
if P==0{goto q
}
r:Q= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(Q)+8)=0
R= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(R)+144)=3
c=1
goto b
f:Fn4265(m,l0,l1,28)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j)+8)
if k==0{goto s
}
*_i32(a,uint32(j)+8)=k-1
s:I= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+48)=I
c=0
goto b
g:i=Fn4272(m,l0,l1)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
*_i32(a,uint32(l0)+60)=i
if i==0{goto j
}
E= *_i32(a,uint32(l0)+60)
if E==0{goto t
}
u:F= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(F)+8)=0
G= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(G)+144)=3
c=1
goto b
c:return 0
t: *_i32(a,uint32(l0)+60)=16
goto u
o:o=0
goto p
q: *_i32(a,uint32(l0)+60)=16
goto r
k:u=0
goto l
m: *_i32(a,uint32(l0)+60)=16
goto n
goto d
}
func Fn4411(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,v,b,w,i,x,f,y,z,j,k,A,g,l,B,n int32
var C,D,d,E,c,F,G,H,o,h,I,J,K,L,p,N int32
var q,O,r,s,t,u,P int32
var Q int64
e=0
v=m.G0
b=v-32
m.G0=b
w= *_i32(a,uint32(l0)+28)
if w!=2{goto d
}
f=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==6{goto e
}
j=1
k=Fn11520(m,f,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k!=0{g=k
goto c
}
r=9
s=f
t=4
u=j
f:Fn11503(m,r,u,0,t,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:m.G0=b+32
return
d:i=2
Fn11502(m,i,i)
a=m.M
x=m.ExcPending
if x==0{r=1
s=e
t=e
u=e
goto f
}
a:return
c:l=l0- -64
B= *_i32(a,uint32(g)+16)
n=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u8(a,uint32(l0)+72))
if D==10{goto g
}
c=l
h:Fn13804(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=n
o=c
i:h=Fn11472(m,g+20,B)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=1
*_u8(a,uint32(b)+28)=uint8(J)
K= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+12)=K
Q= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(b)+16)=Q
L= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+8)=L+20
*_i32(a,uint32(b)+24)=3
p=Fn4493(m,b+8,o,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[20]))=p
if p!=0{goto j
}
q=2
k: *_i32(a,uint32(l1)+8)=q
if h==0{goto b
}
Fn11415(m,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
e:z= *_i32(a,uint32(f))
g=z
goto c
l:G=Fn11622(m,d,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto b
}
o=d+8
goto i
g:d= *_i32(a,uint32(l))
E= *_i32(a,uint32(d)+24)
if E!=0{goto l
}
c=d+8
goto h
j:q=3
goto k
}
func Fn4466(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,w,x,y,l,e,n,z,o,p,q,A,d,r,s,b int32
var B,C,f,t,D,E,g,F,G,H,I,J,K,L,N,O int32
var c,u,v,P,h,i,j,Q int32
k=0
w=m.G0
x=m.G4
if w-x<65536{goto e
}
y=m.G0
l=32
m.G0=y-l
e= *_i32(a,uint32(l0)+4)
if e&l!=0{goto f
}
if e&64==0{goto g
}
p=e
h:q= *_i32(a,uint32(l0)+20)
if q==0{goto i
}
A= *_i32(a,uint32(l0)+16)
d=1
r=k
s=q
b=A
j:B=int32(*_u8(a,uint32(l0)+8))
if B&4!=0{goto k
}
C= *_i32(a,uint32(b)+24)
f=C
t=b+32
l:D=int32(*_u8(a,uint32(b)+8))
switch D{case 0:c=d
goto a
default:g=b
case 10:goto m
}
n:if f==0{goto c
}
F=Fn4467(m,f,l1)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F!=0{goto c
}
v=0
o:P= *_i32(a,uint32(l0)+4)
h=P
i=v
p:if h&64!=0{j=i
goto d
}
*_i32(a,uint32(l0)+4)=h& -97
j=i
d:Q=m.G0
m.G0=Q+32
return j&1
e:base.Wasm_trap_unreachable()
for{}
f:n=0
Fn10898(m,n,2,8598018,n)
a=m.M
z=m.ExcPending
if z==0{j=k
goto d
}
b:return 0
g:o=e|32
*_i32(a,uint32(l0)+4)=o
p=o
goto h
i:h=p
i=1
goto p
k:f=r
t=b+16
goto l
a:u=s-1
if u!=0{d=c
r=f
s=u
b=t
goto j
}
v=c
goto o
m:E= *_i32(a,uint32(b))
g=E+8
goto n
c:H=int32(*_u8(a,uint32(g)+8))
switch H-1{case 0,1,2,3,4:c=d
goto a
case 5:goto q
case 6:goto r
default:}
c=0
goto a
r:L= *_i32(a,uint32(g))
N=Fn4466(m,L,l1)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
c=N&d
goto a
q:I= *_i32(a,uint32(g))
J=Fn4467(m,I,l1)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
c=J&d
goto a
}
func Fn4524(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,r,s,t,u,v,w,l,K,L,x,y,z,A,n int32
var d,o,e,p,N,f,g,B,C,D,E,F,G,q,O,P int32
var H,I,h,i,J,j,k int32
b= *_i32(a,uint32(l2)+4)
c= *_i32(a,uint32(l2))
if uint32(b-c)<uint32(l1){goto d
}
if l1==0{j=b
k=c
goto a
}
z=b
A=c
e:n=l0
d=l1-1
o=z
e=A
f:p= *_i32(a,uint32(n))
if uint32(p)<=127{goto g
}
*_i32(a,uint32(l2)+4)=o
*_i32(a,uint32(l2))=e
Fn4757(m,p,3323,l2)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
f= *_i32(a,uint32(l2)+4)
g= *_i32(a,uint32(l2))
if uint32(d)<=uint32(f-g){h=f
i=g
goto c
}
B= *_i32(a,uint32(l2)+24)
C=1
D=f-B-20
E=int32(uint32(D)>>(uint(C)%32))
if uint32(d)<uint32(E){goto h
}
F=d
i:G=F+D
q=Fn11479(m,B,C,G,21)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if q==0{j=f
k=g
goto a
}
P= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=q
H=20
I=q+H
h=I+G
i=I+(g-P)-H
c:J=d-1
if J!= -1{n=n+4
d=J
o=h
e=i
goto f
}
j=h
k=i
a: *_i32(a,uint32(l2)+4)=j
*_i32(a,uint32(l2))=k
return
d:r= *_i32(a,uint32(l2)+24)
s=1
t=b-r-20
u=int32(uint32(t)>>(uint(s)%32))
if uint32(l1)<uint32(u){goto j
}
v=l1
k:w=v+t
l=Fn11479(m,r,s,w,21)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if l==0{j=b
k=c
goto a
}
L= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=l
x=20
y=l+x
z=y+w
A=y+(c-L)-x
goto e
j:v=u
goto k
b:return
g: *_u8(a,uint32(e))=uint8(p)
h=o
i=e+1
goto c
h:F=E
goto i
}
func Fn4643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,r,s,t,u,v,w,l,K,L,x,y,z,A,n int32
var d,o,e,p,N,f,g,B,C,D,E,F,G,q,O,P int32
var H,I,h,i,J,j,k int32
b= *_i32(a,uint32(l2)+4)
c= *_i32(a,uint32(l2))
if uint32(b-c)<uint32(l1){goto d
}
if l1==0{j=b
k=c
goto a
}
z=b
A=c
e:n=l0
d=l1-1
o=z
e=A
f:p= *_i32(a,uint32(n))
if uint32(p)<=127{goto g
}
*_i32(a,uint32(l2)+4)=o
*_i32(a,uint32(l2))=e
Fn4757(m,p,3443,l2)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
f= *_i32(a,uint32(l2)+4)
g= *_i32(a,uint32(l2))
if uint32(d)<=uint32(f-g){h=f
i=g
goto c
}
B= *_i32(a,uint32(l2)+24)
C=1
D=f-B-20
E=int32(uint32(D)>>(uint(C)%32))
if uint32(d)<uint32(E){goto h
}
F=d
i:G=F+D
q=Fn11479(m,B,C,G,21)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if q==0{j=f
k=g
goto a
}
P= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=q
H=20
I=q+H
h=I+G
i=I+(g-P)-H
c:J=d-1
if J!= -1{n=n+4
d=J
o=h
e=i
goto f
}
j=h
k=i
a: *_i32(a,uint32(l2)+4)=j
*_i32(a,uint32(l2))=k
return
d:r= *_i32(a,uint32(l2)+24)
s=1
t=b-r-20
u=int32(uint32(t)>>(uint(s)%32))
if uint32(l1)<uint32(u){goto j
}
v=l1
k:w=v+t
l=Fn11479(m,r,s,w,21)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if l==0{j=b
k=c
goto a
}
L= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=l
x=20
y=l+x
z=y+w
A=y+(c-L)-x
goto e
j:v=u
goto k
b:return
g: *_u8(a,uint32(e))=uint8(p)
h=o
i=e+1
goto c
h:F=E
goto i
}
func Fn4645(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,r,s,t,u,v,w,l,K,L,x,y,z,A,n int32
var d,o,e,p,N,f,g,B,C,D,E,F,G,q,O,P int32
var H,I,h,i,J,j,k int32
b= *_i32(a,uint32(l2)+4)
c= *_i32(a,uint32(l2))
if uint32(b-c)<uint32(l1){goto d
}
if l1==0{j=b
k=c
goto a
}
z=b
A=c
e:n=l0
d=l1-1
o=z
e=A
f:p= *_i32(a,uint32(n))
if uint32(p)<=255{goto g
}
*_i32(a,uint32(l2)+4)=o
*_i32(a,uint32(l2))=e
Fn4757(m,p,3444,l2)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
f= *_i32(a,uint32(l2)+4)
g= *_i32(a,uint32(l2))
if uint32(d)<=uint32(f-g){h=f
i=g
goto c
}
B= *_i32(a,uint32(l2)+24)
C=1
D=f-B-20
E=int32(uint32(D)>>(uint(C)%32))
if uint32(d)<uint32(E){goto h
}
F=d
i:G=F+D
q=Fn11479(m,B,C,G,21)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if q==0{j=f
k=g
goto a
}
P= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=q
H=20
I=q+H
h=I+G
i=I+(g-P)-H
c:J=d-1
if J!= -1{n=n+4
d=J
o=h
e=i
goto f
}
j=h
k=i
a: *_i32(a,uint32(l2)+4)=j
*_i32(a,uint32(l2))=k
return
d:r= *_i32(a,uint32(l2)+24)
s=1
t=b-r-20
u=int32(uint32(t)>>(uint(s)%32))
if uint32(l1)<uint32(u){goto j
}
v=l1
k:w=v+t
l=Fn11479(m,r,s,w,21)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if l==0{j=b
k=c
goto a
}
L= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=l
x=20
y=l+x
z=y+w
A=y+(c-L)-x
goto e
j:v=u
goto k
b:return
g: *_u8(a,uint32(e))=uint8(p)
h=o
i=e+1
goto c
h:F=E
goto i
}
func Fn4746(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,r,s,t,u,v,w,l,K,L,x,y,z,A,n int32
var d,o,e,p,N,f,g,B,C,D,E,F,G,q,O,P int32
var H,I,h,i,J,j,k int32
b= *_i32(a,uint32(l2)+4)
c= *_i32(a,uint32(l2))
if uint32(b-c)<uint32(l1){goto d
}
if l1==0{j=b
k=c
goto a
}
z=b
A=c
e:n=l0
d=l1-1
o=z
e=A
f:p= *_i32(a,uint32(n))
if uint32(p)<=255{goto g
}
*_i32(a,uint32(l2)+4)=o
*_i32(a,uint32(l2))=e
Fn4757(m,p,3545,l2)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
f= *_i32(a,uint32(l2)+4)
g= *_i32(a,uint32(l2))
if uint32(d)<=uint32(f-g){h=f
i=g
goto c
}
B= *_i32(a,uint32(l2)+24)
C=1
D=f-B-20
E=int32(uint32(D)>>(uint(C)%32))
if uint32(d)<uint32(E){goto h
}
F=d
i:G=F+D
q=Fn11479(m,B,C,G,21)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if q==0{j=f
k=g
goto a
}
P= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=q
H=20
I=q+H
h=I+G
i=I+(g-P)-H
c:J=d-1
if J!= -1{n=n+4
d=J
o=h
e=i
goto f
}
j=h
k=i
a: *_i32(a,uint32(l2)+4)=j
*_i32(a,uint32(l2))=k
return
d:r= *_i32(a,uint32(l2)+24)
s=1
t=b-r-20
u=int32(uint32(t)>>(uint(s)%32))
if uint32(l1)<uint32(u){goto j
}
v=l1
k:w=v+t
l=Fn11479(m,r,s,w,21)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if l==0{j=b
k=c
goto a
}
L= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=l
x=20
y=l+x
z=y+w
A=y+(c-L)-x
goto e
j:v=u
goto k
b:return
g: *_u8(a,uint32(e))=uint8(p)
h=o
i=e+1
goto c
h:F=E
goto i
}
func Fn4896(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,l,c,G,d,H,I,n,J,o,p,q,r,K,e int32
var s,f,L,g,N,O,t,P,u,v,w,x,Q,y,h,z int32
var i,R,j,S,T,A,U,B,C,D,E,V,k,W int32
_,_,_=H,N,S
if uint32(l1)<=15{goto c
}
if uint32(l1)<=65535{goto d
}
y=8
h= *_i32(a,uint32(l0))
if h==0{goto e
}
z= *_i32(a,uint32(h)+16)
i=z+5
R= *_i32(a,uint32(l0)+4)
if uint32(i)<uint32(R){B=i
C=h
D=z
goto f
}
j=i
g:S=Fn13743(m,l0,j,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
A= *_i32(a,uint32(l0))
U= *_i32(a,uint32(A)+16)
B=j
C=A
D=U
f:E=C+D
*_i32(a,uint32(E)+21)=int32(uint32((l1^base.I32_rotr(l1,int32(16)))&-16711936)>>(uint(y)%32))^base.I32_rotr(l1,y)
V=223
*_u8(a,uint32(E)+20)=uint8(V)
k=B
b:W= *_i32(a,uint32(l0))
*_i32(a,uint32(W)+16)=k
return
c:F=l1| -128
b= *_i32(a,uint32(l0))
if b==0{goto h
}
l= *_i32(a,uint32(b)+16)
c=l+1
G= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(G){o=c
p=b
q=l
goto i
}
d=c
j:H=Fn13743(m,l0,d,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
n= *_i32(a,uint32(l0))
J= *_i32(a,uint32(n)+16)
o=d
p=n
q=J
i: *_u8(a,uint32(p+q)+20)=uint8(F)
k=o
goto b
h:d=1
goto j
a:return
d:r=8
K=l1<<(uint(r)%32)|int32(uint32(l1)>>(uint(r)%32))
e= *_i32(a,uint32(l0))
if e==0{goto k
}
s= *_i32(a,uint32(e)+16)
f=s+3
L= *_i32(a,uint32(l0)+4)
if uint32(f)<uint32(L){u=f
v=e
w=s
goto l
}
g=f
m:N=Fn13743(m,l0,g,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
t= *_i32(a,uint32(l0))
P= *_i32(a,uint32(t)+16)
u=g
v=t
w=P
l:x=v+w
*_u16(a,uint32(x)+21)=uint16(K)
Q=222
*_u8(a,uint32(x)+20)=uint8(Q)
k=u
goto b
k:g=3
goto m
e:j=5
goto g
}
func Fn4981(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,n,o,p,g,q,r,s,e,f,t,u,v,w,x int32
var y,z,d,h,A,i,B,C,D,E,F,j,G,H,k int32
var I,l int64
c=m.G0
b=c+ -64
m.G0=b
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+52)=p
*_i32(a,uint32(b)+48)=c+ -4
if o==8{goto d
}
g=0
e:q=Fn11539(m,n,g,9242667,c+-16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(s))
f= *_i32(a,uint32(e-8))
if f==0{goto f
}
w= *_i32(a,uint32(f)+8)
if uint32(w)<=1{goto g
}
d= *_i32(a,uint32(f))
h= *_i32(a,uint32(d)+28)
if h==0{goto c
}
A=int32(*_u8(a,uint32(h)+56))
if A!=0{goto c
}
i=0
Fn13876(m,i,8972094,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b- -64
return
d:g=l0+16
goto e
a:return
f:t= *_i32(a,uint32(e)+16)
u= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b))=u
Fn13876(m,0,9048228,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:x= *_i32(a,uint32(e)+16)
y= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b)+16)=y
Fn13876(m,0,9022407,c+-48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
c:C= *_i32(a,uint32(d)+56)
I=m.T0[C].(func(*base.Module,int32)int64)(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(d)+56)
l=m.T0[E].(func(*base.Module,int32)int64)(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if uint64(I)<=9223372036854775806{goto h
}
*_i64(a,uint32(b)+32)=l
j=Fn13852(m,0,8442292,c+-32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1))=j
H= *_i32(a,uint32(j)+4)
if H&64!=0{goto i
}
k=262
j: *_i32(a,uint32(l1)+8)=k
goto b
h: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=l
goto b
i:k=6
goto j
}
func Fn4993(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,o,p,q,g,r,s,t,h,u,v,d,e,w,x int32
var y,z,A,B,C,D,f,i,j,E,F,k,G,l,H,I int32
var J,K,L int32
var n int64
_=K
c=m.G0
b=c+ -64
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+36)=q
*_i32(a,uint32(b)+32)=c+ -4
*_i32(a,uint32(b)+40)=c+ -16
if p==8{goto d
}
g=0
e:r=Fn11539(m,o,g,8805101,c+-32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
n= *_i64(a,uint32(b)+48)
if n<0{goto f
}
v= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(v))
e= *_i32(a,uint32(d-8))
if e==0{goto g
}
z= *_i32(a,uint32(e)+8)
if uint32(z)<=1{goto h
}
D= *_i32(a,uint32(e))
f= *_i32(a,uint32(D))
i= *_i32(a,uint32(f))
if i==0{goto c
}
j= *_i32(a,uint32(i)+28)
if j==0{goto c
}
E= *_i32(a,uint32(j)+24)
if E!=0{goto i
}
c:F=int32(*_u8(a,uint32(l0)+24))
if F==8{goto j
}
l=0
Fn13876(m,l,8490931,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=b- -64
return
d:g=l0+16
goto e
a:return
f:t=int32(*_u8(a,uint32(l0)+24))
if t==8{goto k
}
h=2
l:Fn11511(m,h,9434711,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
k:h=1
goto l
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
Fn13876(m,0,9022407,c+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:I= *_i32(a,uint32(f)+4)
J= *_i32(a,uint32(I)+36)
K=m.T0[J].(func(*base.Module,int32,int64)int32)(m,f,n)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
j:k=0
Fn13876(m,k,8491000,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
goto b
}
func Fn5680(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,r,D,d,E,e,b,F,i,f,G,s,H,j,k,t int32
var u,v,g,w,h,x,I,l,c,y,J,K,n,L,N,O int32
var o,P,Q,p,R,S,z,T,U,V,A,W,X,Y,B,Z int32
var q int32
C= *_i32(a,uint32(l0)+28)
if C!=1{goto f
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[23]))
F=int32(*_u8(a,uint32(l0)+56))
if F==8{goto g
}
n=b
h:if n==0{goto i
}
N= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,N+20,0,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
f:r=1
Fn11502(m,r,r)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
E=m.ExcPending
if E==0{return
}
a:return
j:o=0
if c==o{p=o
goto c
}
P= *_i32(a,uint32(c)+256)
if P==1{p=o
goto c
}
Q=int32(*_u8(a,uint32(c)+275))
p=Q
c:if p==0{goto k
}
U=Fn36678(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
q=U
d:switch q{case 0:goto l
case 1:goto m
default:}
*_i32(a,uint32(l1)+8)=2
return
g:i= *_i32(a,uint32(e))
if b==0{l=i
goto e
}
f= *_i32(a,uint32(i)+16)
if f==b{l=i
goto e
}
G=int32(*_u8(a,uint32(b)+16))
if G&1!=0{goto n
}
v=f
o:g= *_i32(a,uint32(v)+8)
w=base.B2i32(g==b)
if g==b{h=w
goto b
}
if g!=0{v=g
goto o
}
h=w
b:x=h
p:if x==0{goto q
}
I= *_i32(a,uint32(e))
l=I
e:c= *_i32(a,uint32(l-16))
if c!=0{goto j
}
y=0
Fn13876(m,y,9048978,y)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
q:K= *(*int32)(unsafe.Add(a,_consts[23]))
n=K
goto h
n:s= *_i32(a,uint32(f)+312)
if s==0{goto r
}
H= *_i32(a,uint32(f)+328)
j=H
k=s-1
s:t= *_i32(a,uint32(j))
u=base.B2i32(t==b)
if t==b{h=u
goto b
}
if k!=0{j=j+4
k=k-1
goto s
}
h=u
goto b
r:x=0
goto p
i:Fn11503(m,9,1,0,18,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
t:A=Fn36678(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn36676(m,c,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!= -1{q=A
goto d
}
B=0
Fn10898(m,B,8,8971504,B)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
q=A
goto d
k:R=Fn36676(m,c,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!= -1{goto t
}
z=0
Fn10898(m,z,8,8971395,z)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
m: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
return
l: *_i32(a,uint32(l1)+8)=3
return
}
func Fn5797(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,e,p,q,c,d,r,s,t,f,u,v int32
var w,x,y,z,g,A,B,C,D,h,E,F,G,i,H,I int32
var J,K,L,j,N,O,P,Q,R int32
_,_,_,_,_=s,w,C,K,O
k=m.G0
b=k-48
m.G0=b
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+40
n=Fn11538(m,l,8391991,b+32)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n== -1{goto b
}
e= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(e)+20)
q= *_i32(a,uint32(p))
c=e-q
d= *_i32(a,uint32(c))
if d==0{goto e
}
f=int32(*_u16(a,uint32(d)+268))
u=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if u!=1{goto c
}
if f&128!=0{goto c
}
v= *(*int32)(unsafe.Add(a,_consts[24]))
w=Fn11991(m,v,0,8407218,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b+48
return
a:return
e:r= *(*int32)(unsafe.Add(a,_consts[24]))
s=Fn11991(m,r,0,8520894,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
c:if f&256==0{h=d
goto d
}
y=Fn5895(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g= *_i32(a,uint32(c))
if y!= -1{h=g
goto d
}
A= *_i32(a,uint32(g))
*_i32(a,uint32(b)+16)=A
B= *(*int32)(unsafe.Add(a,_consts[26]))
C=Fn11991(m,B,0,8889906,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
d:E= *_i32(a,uint32(b)+40)
F=Fn5798(m,h+240,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto b
}
i= *_i32(a,uint32(c))
H=int32(*_u16(a,uint32(i)+268))
I=H|2
*_u16(a,uint32(i)+268)=uint16(I)
J= *_i32(a,uint32(c))
K=Fn5833(m,J,b+44)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
j= *_i32(a,uint32(b)+44)
if j==0{goto b
}
*_i32(a,uint32(b))=j
N= *(*int32)(unsafe.Add(a,_consts[26]))
O=Fn11991(m,N,0,8635152,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+44)
Fn11415(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
goto b
}
func Fn5972(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,v,g,w,i,x,y,z,A,B,j,c,b,k,d,C int32
var D,e,E,l int32
var n,F,o,G,p,H,q,I,r,J,s,K,t,L,f,u int64
h=0
v=m.G0
g=v-16
m.G0=g
w= *_i32(a,uint32(l1)+4)
i= *_i32(a,uint32(l1))
x= *_i32(a,uint32(i)+16)
Fn12023(m,w,i,x,g,h,h,h,h)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
z= *(*int32)(unsafe.Add(a,_consts[10]))
if z!=0{goto c
}
A=int32(*_u8(a,uint32(g)+8))
if A==10{goto d
}
j=g
e:c= *_i32(a,uint32(j))
b= *_i32(a,uint32(c)+16)
if b!=0{goto f
}
C= *(*int32)(unsafe.Add(a,_consts[27]))
Fn13876(m,C,8847690,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
e=8
f=0
a:Fn13803(m,g)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
l=e
u=f
g: *_i32(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=l
*_i64(a,uint32(l0))=u
m.G0=g+16
return
b:return
c:l=8
u=0
goto g
d:B= *_i32(a,uint32(g))
j=B+8
goto e
f:k=8
if uint32(k)<=uint32(b){goto h
}
d=b
i:n=int64(*_u8(a,uint32(c)+20))
if b==1{e=d
f=n
goto a
}
F=int64(*_u8(a,uint32(c)+21))
o=F<<8|n
if b==2{e=d
f=o
goto a
}
G=int64(*_u8(a,uint32(c)+22))
p=G<<16|o
if b==3{e=d
f=p
goto a
}
H=int64(*_u8(a,uint32(c)+23))
q=H<<24|p
if b==4{e=d
f=q
goto a
}
I=int64(*_u8(a,uint32(c)+24))
r=I<<32|q
if b==5{e=d
f=r
goto a
}
J=int64(*_u8(a,uint32(c)+25))
s=J<<40|r
if b==6{e=d
f=s
goto a
}
K=int64(*_u8(a,uint32(c)+26))
t=K<<48|s
if b==7{e=d
f=t
goto a
}
L=int64(*_u8(a,uint32(c)+27))
e=d
f=L<<56|t
goto a
h:d=k
goto i
}
func Fn6020(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,C,l,D,n,o,E,p,q,r,s,F,b,G,H int32
var I,c,t,J,K,u,L,v,N,w,x,e,O,y,h,d int32
var P,Q,R,S,T,U,V,W,z,X,Y,Z,f,aa,ab,i int32
var ac,ad,A,ae,B,af int32
var g,ag,ah,ai int64
_,_,_=H,Q,V
j=0
k=1
C= *_i32(a,uint32(l0)+28)
if C!=k{goto e
}
o=l0+48
E=int32(*_u8(a,uint32(l0)+56))
if E==7{goto f
}
p=o
q=9
r=6
s=1
g:Fn11503(m,q,s,0,r,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
f:b= *_i32(a,uint32(o))
G= *_i32(a,uint32(b)+24)
if G!=1{goto h
}
c= *_i32(a,uint32(l0)+16)
g=0
t=0
J=int32(*_u8(a,uint32(b)+8))
if J&4!=0{goto i
}
v= *_i32(a,uint32(b)+16)
N= *_i32(a,uint32(b)+12)
w= *_i32(a,uint32(v+(N|base.I32_wrap_i64(g))<<2))
if w== -1{h=t
goto b
}
x=w
j:e=x+v
ah= *_i64(a,uint32(e)+16)
if ah!=g{goto c
}
O= *_i32(a,uint32(e)+24)
if O!=0{goto c
}
d=e
d:if d!=0{goto k
}
l:Q=Fn11970(m,0,8520765,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
e:l=1
Fn11502(m,l,l)
a=m.M
D=m.ExcPending
if D==0{n=0
p=n
q=k
r=j
s=n
goto g
}
a:return
h:H=Fn11970(m,0,8520765,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
m:S= *_i32(a,uint32(d))
Fn11546(m,c,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[10]))
if U!=0{goto n
}
z=c-16
X= *_i32(a,uint32(c)+16)
Y=Fn11640(m,X,c,8928659,6,1,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f= *_i32(a,uint32(Y))
aa= *_i32(a,uint32(f)+16)
ab=int32(*_u8(a,uint32(aa)))
if ab==1{goto o
}
i=Fn5983(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(c-12))=i
*_i32(a,uint32(z))=23313180
*_i32(a,uint32(i))=f
ad= *_i32(a,uint32(f)+16)
A=Fn13251(m,ad+48,8892939,8)
a=m.M
if A!=0{goto p
}
B=j
q: *_i32(a,uint32(i)+4)=B
af=1
*_u8(a,uint32(c-8))=uint8(af)
return
b:d=h
goto d
i:ag=int64(*_u32(a,uint32(b)+20))
if uint64(g)<uint64(ag){goto r
}
s:d=0
goto d
r:K= *_i32(a,uint32(b)+16)
u=K+base.I32_wrap_i64(g)<<4
L=int32(*_u8(a,uint32(u)+8))
if L!=0{h=u
goto b
}
goto s
t:h=t
goto b
c:y= *_i32(a,uint32(e)+12)
if y!= -1{x=y
goto j
}
goto t
k:P=int32(*_u8(a,uint32(d)+8))
if P==7{goto m
}
goto l
n:V=Fn11970(m,0,8520765,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return
o:ai= *_i64(a,uint32(f-8))
*_i64(a,uint32(z))=ai
return
p:ae= *_i32(a,uint32(A))
B=ae
goto q
}
func Fn6374(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,b,U,V,W,X,c,Y,Z,e,aa,ab,ac,ad,ae,d int32
var v,w,x,f,g,y,af,z,ag,A,h,B,i,j,C,D int32
var E,k,l,F,ah,G,ai,H,n,I,o,J,aj,p,q,K int32
var L,r,s,N,ak,O,al,P,t,Q,u,am,an,ao,R,ap int32
var S int32
var aq,ar int64
var as,at float64
T=m.G0
b=T-16
m.G0=b
U= *_i32(a,uint32(l0)+4)
V=int32(*_u8(a,uint32(l1)+8))
switch V-4{case 0:goto h
case 1:goto i
case 2:goto j
default:}
a:ao= *_i32(a,uint32(l0)+4)
if uint32(ao)<=uint32(U){goto k
}
S=0
l:m.G0=b+16
return S
j:c= *_i32(a,uint32(l1))
Y=int32(*_i8(a,uint32(c)+20))
if Y<=57{goto m
}
d=c
n:v= *_i32(a,uint32(d)+16)
if v!=4{p=d
q=v
goto c
}
w=d+20
x=8865293
if w==x{goto o
}
f=w
g=x
y=4
p:af=int32(*_u8(a,uint32(f)))
z=int32(*_u8(a,uint32(af)+uint32(_consts[28])))
ag=int32(*_u8(a,uint32(g)))
A=int32(*_u8(a,uint32(ag)+uint32(_consts[28])))
if z==A{goto q
}
i=z-A
d:if i==0{goto e
}
j= *_i32(a,uint32(l1))
C= *_i32(a,uint32(j)+16)
if C!=4{p=j
q=C
goto c
}
D=j+20
E=8865298
if D==E{goto r
}
k=D
l=E
F=4
s:ah=int32(*_u8(a,uint32(k)))
G=int32(*_u8(a,uint32(ah)+uint32(_consts[28])))
ai=int32(*_u8(a,uint32(l)))
H=int32(*_u8(a,uint32(ai)+uint32(_consts[28])))
if G==H{goto t
}
o=G-H
f:if o==0{goto e
}
J= *_i32(a,uint32(l1))
aj= *_i32(a,uint32(J)+16)
p=J
q=aj
c:if q!=3{goto a
}
K=p+20
L=8865299
if K==L{goto u
}
r=K
s=L
N=3
v:ak=int32(*_u8(a,uint32(r)))
O=int32(*_u8(a,uint32(ak)+uint32(_consts[28])))
al=int32(*_u8(a,uint32(s)))
P=int32(*_u8(a,uint32(al)+uint32(_consts[28])))
if O==P{goto w
}
u=O-P
g:if u!=0{goto a
}
e:am= *_i32(a,uint32(l1))
Fn6524(m,l0,am)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
goto a
i:as= *_f64(a,uint32(l1))
Fn6519(m,l0,as)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto a
h:aq= *_i64(a,uint32(l1))
Fn6521(m,l0,aq)
a=m.M
W=m.ExcPending
if W==0{goto a
}
b:return 0
m:Z= *_i32(a,uint32(c)+16)
e=0
aa=Fn13637(m,c+20,Z,b+8,b,e,e,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
switch aa-4{case 0:goto x
case 1:goto y
default:}
ae= *_i32(a,uint32(l1))
d=ae
goto n
y:at= *_f64(a,uint32(b))
Fn6519(m,l0,at)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
goto a
x:ar= *_i64(a,uint32(b)+8)
Fn6521(m,l0,ar)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
goto a
o:i=0
goto d
z:i=0
goto d
q:h=1
B=y-h
if B!=0{f=f+h
g=g+h
y=B
goto p
}
goto z
r:o=0
goto f
A:o=0
goto f
t:n=1
I=F-n
if I!=0{k=k+n
l=l+n
F=I
goto s
}
goto A
u:u=0
goto g
B:u=0
goto g
w:t=1
Q=N-t
if Q!=0{r=r+t
s=s+t
N=Q
goto v
}
goto B
k:R=0
Fn10898(m,R,2,9573070,R)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
S= -1
goto l
}
func Fn6416(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,x,b,y,g,z,d,A,B,h,i,C,j,e,D,E int32
var k,l,F,n,G,H,o,p,I,J,K,L,q,N,O,P int32
var Q,R,r,s,t,u,v,w,S,f int32
c=0
x=m.G0
b=x-32
m.G0=b
*_i32(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=0
y= *_i32(a,uint32(l0)+28)
if y!=3{goto f
}
d=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto g
}
h=1
i=Fn11520(m,d,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if i==0{r=d
s=h
goto b
}
j=i
h:e=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D==6{goto i
}
k=2
l=Fn11520(m,e,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if l==0{r=e
s=k
goto b
}
n=l
j:Fn6483(m,b+16,3,9288246,5)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn6526(m,b+16,j,l1,l4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=0
if l4!=0{goto k
}
p=o
l:Fn6526(m,b+16,n,l1,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn6523(m,b+16,l0+80,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if l4==0{goto c
}
K=int32(*_u16(a,uint32(l4)))
L=int32(*_u16(a,uint32(b)+14))
if K==L{goto c
}
q=0
Fn10898(m,q,2,9599602,q)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+16)
Fn11415(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f= -1
d:m.G0=b+32
return f
e:Fn11503(m,w,v,0,t,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f= -1
goto d
f:g=3
Fn11502(m,g,g)
a=m.M
z=m.ExcPending
if z==0{t=0
u=c
v=c
w=1
goto e
}
a:return 0
b:t=4
u=r
v=s
w=9
goto e
g:B= *_i32(a,uint32(d))
j=B
goto h
i:E= *_i32(a,uint32(e))
n=E
goto j
k:p=b+14
goto l
c:Q= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l2))=Q
R= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3))=R
f=o
goto d
}
func Fn6512(m*base.Module,l0 int32){a:=m.M
var b,c,e,f,d,g,h,i,j,k int32
var l,n,o,p,q,r,s,t,u int64
_=j
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+176)
if b==0{goto a
}
c= *_i32(a,uint32(b)+16)
if uint32(c)<3{goto b
}
e=int32(*_u16(a,uint32(b)+20))
f=int32(*_u8(a,uint32(b+22)))
if e^21061|(f^82)==0{goto d
}
if uint32(c)<8{goto e
}
f:n= *_i64(a,uint32(b)+20)
if n==6075436514988478286{goto a
}
o= *_i64(a,uint32(b)+20)
if o==5572450614628142926{goto a
}
if 11<=uint32(c){goto g
}
if uint32(c)<9{goto c
}
h:r= *_i64(a,uint32(b)+20)
d=b+28
s=int64(*_u8(a,uint32(d)))
if r^5789751461194715735|(s^69)==0{goto a
}
t= *_i64(a,uint32(b)+20)
u=int64(*_u8(a,uint32(d)))
if t^6147222482778805570|(u^80)!=0{goto c
}
a:return
b:i= *(*int32)(unsafe.Add(a,_consts[29]))
j=Fn11970(m,i,b+20,0)
a=m.M
k=m.ExcPending
if k!=0{goto i
}
goto a
c:g= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(b+23))
if g^1380405070|(h^1347768146)==0{goto a
}
goto b
e:if c!=7{goto b
}
goto c
d:if uint32(c)<8{goto a
}
l= *_i64(a,uint32(b)+20)
if l==5211884406978007621{goto f
}
goto a
g:p= *_i64(a,uint32(b)+20)
q= *_i64(a,uint32(b+23))
if p^5499814677372686158|(q^4996252632684449615)!=0{goto h
}
goto a
i:return
}
func Fn6564(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,b,B,C,D,E,F,G,g,H,I,J,K,L,N,O int32
var d,P,Q,R,S,l,f,e,h,n,o,p,T,q,r,s int32
var t,i,u,U,v,V,W,w,X,Y,Z,c int32
var aa,ab,x,y,z,j,k int64
_,_=H,N
A=m.G0
b=A-32
m.G0=b
if l4!= -559038242{goto f
}
d=Fn6501(m,l2,b+8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if d!=0{goto g
}
h:R=int32(*_u16(a,uint32(l2)+148))
if R==0{goto i
}
Fn11567(m,l3,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
j:l= -1
if d!=0{w=l
goto c
}
c=l
b:m.G0=b+32
return c
k:Y=Fn6496(m,b,l1,l2,l3,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=Y
goto b
f:if l4!=0{goto k
}
B=Fn6499(m,l2,b+28)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<0{goto l
}
F=Fn13254(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=F
g=0
aa=int64(*_i32(a,uint32(b)+28))
H=Fn6554(m,l2,aa,g,b+8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u16(a,uint32(l2)+148))
if J==0{goto m
}
L= *_i32(a,uint32(l3))
N=Fn13302(m,L,b+8)
a=m.M
O=m.ExcPending
if O==0{c=g
goto b
}
a:return 0
l:D=int32(*_u16(a,uint32(l2)+148))
if D==0{goto n
}
Fn11567(m,l3,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c= -1
goto b
n: *_i32(a,uint32(l1)+8)=2
c= -1
goto b
m:K= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=K
ab= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=ab
c=g
goto b
c:Fn11415(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=w
goto b
o:x=0
f=d+1
d:e=f+1
h=int32(*_i8(a,uint32(f)))
n=h&255
if n==32{f=e
goto d
}
if 4294967290<uint32(h-14){f=e
goto d
}
o=1
switch n-43{case 0:p=o
goto e
default:case 2:goto p
}
q=e-1
r=h
s=o
q:t=r-48
if uint32(t)<=9{goto r
}
j=x
s:if s!=0{goto t
}
k=j
u:V=int32(*_u16(a,uint32(l2)+148))
if V==0{goto v
}
Fn11565(m,l3,k)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
w:w=0
goto c
g:Q=int32(*_u8(a,uint32(d)))
if Q==58{goto o
}
goto h
i: *_i32(a,uint32(l1)+8)=2
goto j
e:T=int32(*_i8(a,uint32(e)))
q=e
r=T
s=p
goto q
p:p=0
goto e
r:i=q+1
u=t
y=x
x:z=y*10-base.I64_extend_i32_u(u)
U=int32(*_i8(a,uint32(i)))
v=U-48
if uint32(v)<10{i=i+1
u=v
y=z
goto x
}
j=z
goto s
t:k=0-j
goto u
v: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
goto w
}
func Fn7084(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,c,A,b,B,C,D,E,F,G,H,I,J,g,K,i int32
var L,d,j,k,l,h,N,O,P,e,f,n,o,p,q,r int32
var s,t,Q,u,v,w,x,y,R,S,T,U int32
_=H
z=m.G0
c=z-16
m.G0=c
*_i64(a,uint32(c)+8)=1
A= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(A-32))
B= *_i32(a,uint32(b)+48)
C= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+8
D= *(*int32)(unsafe.Add(a,_consts[30]))
E=Fn11538(m,C,8784403,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E== -1{goto b
}
if B==0{goto c
}
J= *_i32(a,uint32(b)+136)
if J==0{goto d
}
i= *_i32(a,uint32(b)+148)
if i==0{goto e
}
h=i
f:N= *_i32(a,uint32(h)+48)
if N==0{goto g
}
e=h
h:f= *_i32(a,uint32(e)+48)
n= *_i32(a,uint32(b)+48)
o= *_i32(a,uint32(n)+32)
if b!=e{goto i
}
p=f
q=e
r=n+32
s=o
j:t=0
*_i32(a,uint32(r))=t
u=p
v=q
w=t
x=s
k: *(*int32)(unsafe.Add(a,_consts[30]))=u
y=0
R= *_i32(a,uint32(c)+8)
Fn11786(m,l1,y,R,y)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(v)+48)
*_i32(a,uint32(T)+32)=w
*(*int32)(unsafe.Add(a,_consts[30]))=D
U= *_i32(a,uint32(b)+48)
*_i32(a,uint32(U)+32)=x
b:m.G0=c+16
return
a:return
c:G= *(*int32)(unsafe.Add(a,_consts[31]))
H=Fn11970(m,G,8643020,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
i:Q= *_i32(a,uint32(f)+32)
*_i32(a,uint32(b)+184)=0
*_i32(a,uint32(f)+32)=b+152
u=f
v=e
w=Q
x=o
goto k
d:g= *_i32(a,uint32(b)+48)
K= *_i32(a,uint32(g)+32)
p=g
q=b
r=g+32
s=K
goto j
e:L= *_i32(a,uint32(b)+136)
d=L
l:j= *_i32(a,uint32(d)+136)
if j!=0{d=j
goto l
}
k= *_i32(a,uint32(d)+148)
if k!=0{goto m
}
n: *_i32(a,uint32(d)+148)=b
*_i32(a,uint32(b)+148)=d
h=d
goto f
m:l=0
*_i32(a,uint32(k)+148)=l
*_i32(a,uint32(d)+148)=l
goto n
g:O=Fn13227(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=O
goto h
}
func Fn7111(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,h,o,p,i,q,e,r,s,t,u,v,w int32
var x,c,f,y,d,g,z,j,A,B,C,D,E,F,G,H int32
var I int32
_,_=E,H
k= *_i32(a,uint32(l0)+28)
if k!=0{goto f
}
n= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(n-16))
if b==0{goto g
}
e= *_i32(a,uint32(b)+12)
r=int32(*_u8(a,uint32(e)))
if r==1{goto h
}
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(e)+68)
c=x
i:f=int32(*_u8(a,uint32(c+24)))
if base.B2i32(2<=uint32(f-63))&base.B2i32(f!=164)==0{goto j
}
e:c=c+28
goto i
f:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
b:G= *(*int32)(unsafe.Add(a,_consts[31]))
H=Fn11991(m,G,0,8881320,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
c:return
g:h= *(*int32)(unsafe.Add(a,_consts[10]))
if h!=0{goto k
}
l:i=0
Fn13876(m,i,8521472,i)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
k:o= *_i32(a,uint32(h)+16)
p= *(*int32)(unsafe.Add(a,_consts[31]))
if o==p{goto c
}
goto l
d:B=int32(*_u8(a,uint32(l1)+8))
if B!=11{goto c
}
C= *_i32(a,uint32(b)+12)
D= *_i32(a,uint32(C)+12)
E=Fn12019(m,l1,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
h:s=int32(*_u8(a,uint32(e)+7))
if s&4!=0{goto b
}
t= *_i32(a,uint32(b)+8)
u=Fn11646(m,l1,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!= -1{goto d
}
goto b
m:if f!=64{goto b
}
d= *_i32(a,uint32(c+8))
if d==0{goto b
}
g= *_i32(a,uint32(d))
z= *_i32(a,uint32(d)+4)
j= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=j
*_i32(a,uint32(l1)+4)=z
*_i32(a,uint32(l1))=g
if j&65280==0{goto d
}
A= *_i32(a,uint32(g))
*_i32(a,uint32(g))=A+1
goto d
j:y= *_i32(a,uint32(c+4))
if y==w+1{goto m
}
goto e
goto e
}
func Fn7126(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,c,l,D,E,n,F,G,o,H,p int32
var I,q,e,d,J,r,K,i,j,s,t,u,g,v,h,w int32
var L,x,N,k,f,O,P,Q,R,S,T,U,V int32
_=U
y=m.G0
b=y-16
m.G0=b
*_i32(a,uint32(b)+12)=0
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
A=Fn11538(m,z,9600563,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A== -1{goto a
}
C= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(C-16))
if c==0{goto e
}
G=int32(*_u8(a,uint32(c)+4))
if G&16!=0{goto f
}
p= *_i32(a,uint32(b)+12)
if p==0{goto g
}
q= *_i32(a,uint32(p))
e= *_i32(a,uint32(q)+16)
d= *_i32(a,uint32(c)+12)
if e!=d{goto h
}
k=e
f=q
i:O= *(*int32)(unsafe.Add(a,_consts[32]))
if k!=O{goto d
}
P=int32(*_u8(a,uint32(c)+6))
if P&4==0{goto d
}
Q= *_i32(a,uint32(f))
*_i32(a,uint32(f))=Q+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=f
a:m.G0=b+16
return
b:return
e:l= *(*int32)(unsafe.Add(a,_consts[10]))
if l!=0{goto j
}
k:n=0
Fn13876(m,n,8521472,n)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto a
j:D= *_i32(a,uint32(l)+16)
E= *(*int32)(unsafe.Add(a,_consts[31]))
if D==E{goto a
}
goto k
f:o= *_i32(a,uint32(c)+12)
Fn11813(m,l1,c,o,o,0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto a
g:Fn11511(m,1,8599356,0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto a
l:T= *(*int32)(unsafe.Add(a,_consts[31]))
U=Fn11970(m,T,8749929,0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
goto a
h:J=int32(*_u8(a,uint32(d)+16))
if J&1!=0{goto m
}
u=e
n:g= *_i32(a,uint32(u)+8)
v=base.B2i32(g==d)
if g==d{h=v
goto c
}
if g!=0{u=g
goto n
}
h=v
c:w=h
o:if w==0{goto l
}
L= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(L))
N= *_i32(a,uint32(x)+16)
k=N
f=x
goto i
m:r= *_i32(a,uint32(e)+312)
if r==0{goto p
}
K= *_i32(a,uint32(e)+328)
i=K
j=r-1
q:s= *_i32(a,uint32(i))
t=base.B2i32(s==d)
if s==d{h=t
goto c
}
if j!=0{i=i+4
j=j-1
goto q
}
h=t
goto c
p:w=0
goto o
d:R= *_i32(a,uint32(c)+12)
Fn11813(m,l1,c,R,k,f)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto a
goto a
}
func Fn7281(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,f,g,v,w,h,x,y,z,i,j,A int32
var d,k,B,c,C,D,E,F,G,l,n,e,H,I,o,J int32
var K,L,N,p,q int32
_,_=F,L
r=m.G0
b=r-16
m.G0=b
s= *_i32(a,uint32(l0)+28)
if s!=0{goto d
}
u= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(u-16))
if f==0{goto e
}
y=Fn13254(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=y
i= *(*int32)(unsafe.Add(a,_consts[33]))
j= *_i32(a,uint32(i)+20)
if j==0{goto b
}
A= *_i32(a,uint32(i)+16)
d=A
k=j<<5
f:B=int32(*_u8(a,uint32(d+8)))
if B==0{goto c
}
c= *_i32(a,uint32(d))
C=int32(*_u8(a,uint32(c)))
if C!=1{goto c
}
D= *_i32(a,uint32(c)+60)
if D!=f{goto c
}
E= *(*int32)(unsafe.Add(a,_consts[34]))
F=Fn11547(m,b,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l= *_i32(a,uint32(b))
*_i32(a,uint32(l-16))=c
*_i64(a,uint32(l-12))=4294967296
n= *_i32(a,uint32(b))
e= *_i32(a,uint32(c)+8)
*_i32(a,uint32(n)+32)=e
H=int32(*_u8(a,uint32(e)+4))
if H&64!=0{goto g
}
I= *_i32(a,uint32(e))
*_i32(a,uint32(e))=I+1
o=262
h: *_i32(a,uint32(n)+40)=o
J= *_i32(a,uint32(l1))
K= *_i32(a,uint32(c)+8)
L=Fn13286(m,J,K,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c:p=32
q=k-p
if q!=0{d=d+p
k=q
goto f
}
b:m.G0=b+16
return
d:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto b
}
a:return
e:g= *(*int32)(unsafe.Add(a,_consts[10]))
if g!=0{goto i
}
j:h=0
Fn13876(m,h,8521472,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
i:v= *_i32(a,uint32(g)+16)
w= *(*int32)(unsafe.Add(a,_consts[31]))
if v==w{goto b
}
goto j
g:o=6
goto h
}
func Fn7412(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var z,o,f,A,p,B,C,D,E,F,i,c,q,j,r,k int32
var d,e,l,G,H,s,t,u,g,h,I,J,K,v,L,w int32
var x,N,O,y,P,n,Q,R,b int32
_=Q
z=m.G0
o=16
f=z-o
m.G0=f
if l5!=o{goto e
}
A=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
if A&1==0{goto e
}
p=0
Fn13876(m,p,8767830,p)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b= -1
a:m.G0=f+16
return b
e:C= *(*int32)(unsafe.Add(a,_consts[36]))
if C==2{goto h
}
if l5==8{goto f
}
E=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if E&1==0{goto f
}
Fn7365(m,8485191)
a=m.M
F=m.ExcPending
if F==0{b= -1
goto a
}
b:return 0
h:Fn7367(m,2,8875545)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
b= -1
goto a
f:i= -128
i:c= *_i32(a,uint32(i)+uint32(_consts[38]))
if c!=0{goto j
}
k:v=i+4
if v!=0{i=v
goto i
}
L=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if L!=1{n=0
goto c
}
w= -1
if l5==8{b=w
goto a
}
*_i32(a,uint32(f))=l1
if l5==16{goto l
}
x=1
m:Fn10898(m,0,x,9004119,f)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
b=w
goto a
c:Q=27996948
R= *(*int32)(unsafe.Add(a,_consts[40]))
*(*int32)(unsafe.Add(a,_consts[41]))=R
*(*int32)(unsafe.Add(a,_consts[40]))=n
b=0
goto a
n:if c!=23377752{n=c
goto c
}
O=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if O&1!=0{n=c
goto c
}
if l5==16{goto o
}
y=1
p:Fn10898(m,0,y,9552107,0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
b= -1
goto a
j:q= *_i32(a,uint32(c))
j=0
r=int32(*_u8(a,uint32(l1+20)))
if r==j{g=q
h=j
goto d
}
k=l1+21
d=q
e=r
q:l=int32(*_u8(a,uint32(d)))
if l==0{goto r
}
if e==l{goto g
}
G=Fn37838(m,e)
a=m.M
H=Fn37838(m,l)
a=m.M
if G==H{goto g
}
g=d
h=e
d:I=Fn37838(m,h)
a=m.M
J=int32(*_u8(a,uint32(g)))
K=Fn37838(m,J)
a=m.M
if I-K==0{goto n
}
goto k
s:g=t
h=j
goto d
r:g=d
h=e
goto d
g:s=1
t=d+s
u=int32(*_u8(a,uint32(k)))
if u!=0{k=k+s
d=t
e=u
goto q
}
goto s
l:x=2
goto m
o:y=2
goto p
}
func Fn7894(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,l,n,o,p,q,r,c,s,d int32
var e,t int32
var u,v,w,x,y,z,A,B int64
f=m.G0
b=f-32
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+20
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+4)=b+16
*_i32(a,uint32(b))=b+24
h=Fn11538(m,g,8549570,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto c
}
l= *_i32(a,uint32(b)+16)
if l!=32{goto d
}
p= *_i32(a,uint32(b)+20)
if p!=32{goto e
}
c=Fn11443(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+16)=64
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d= *_i32(a,uint32(b)+24)
u= *_i64(a,uint32(d))
*_i64(a,uint32(c)+20)=u
v= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+28)=v
w= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+36)=w
x= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c)+44)=x
e= *_i32(a,uint32(b)+28)
y= *_i64(a,uint32(e))
z= *_i64(a,uint32(e)+8)
A= *_i64(a,uint32(e)+16)
B= *_i64(a,uint32(e)+24)
*_i32(a,uint32(l1))=c
t=0
*_u8(a,uint32(c)+84)=uint8(t)
*_i64(a,uint32(c)+76)=B
*_i32(a,uint32(l1)+8)=262
*_i64(a,uint32(c)+68)=A
*_i64(a,uint32(c)+60)=z
*_i64(a,uint32(c)+52)=y
b:m.G0=b+32
return
a:return
c:j= *(*int32)(unsafe.Add(a,_consts[10]))
Fn7880(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
d:n= *(*int32)(unsafe.Add(a,_consts[43]))
Fn11514(m,n,1,8838641,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:q= *(*int32)(unsafe.Add(a,_consts[43]))
Fn11514(m,q,2,8838859,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn7910(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,n,o,p,q,c,r,e,s,t,u int32
var v,w,x,f,y int32
var d,z,g int64
_=w
h=m.G0
b=h-48
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+44
j=Fn11538(m,i,8549570,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto c
}
o= *_i32(a,uint32(b)+24)
if o!=64{goto d
}
c=Fn11443(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=0
*_i64(a,uint32(c)+20)=d
*_i32(a,uint32(c)+16)=64
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c))=94489280513
*_i64(a,uint32(c)+28)=d
*_i64(a,uint32(c)+36)=d
*_i64(a,uint32(c)+44)=d
*_i64(a,uint32(c)+52)=d
*_i64(a,uint32(c)+60)=d
*_i64(a,uint32(c)+68)=d
*_i64(a,uint32(c)+76)=d
e=c+20
s= *_i32(a,uint32(b)+44)
z=int64(*_u32(a,uint32(b)+28))
t= *_i32(a,uint32(b)+40)
Fn37001(m,e,b+32,s,z,t)
a=m.M
g= *_i64(a,uint32(b)+32)
if uint64(g-65)<=18446744073709551551{goto e
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
f=base.I32_wrap_i64(g)
*_i32(a,uint32(c)+16)=f
y=0
*_u8(a,uint32(f+e))=uint8(y)
b:m.G0=b+48
return
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[10]))
Fn7880(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
d:p= *(*int32)(unsafe.Add(a,_consts[43]))
Fn11514(m,p,2,8838693,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e:Fn11415(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[43]))
w=Fn11970(m,v,8871404,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
goto b
}
func Fn8231(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,u,v,w,k,l,x,y,z,n,d,o,e,c,A int32
var B,h,p,q,r,C,i,s,D,f,E int32
var g,F,j,G int64
t=m.G0
b=t-16
m.G0=b
u= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
v=Fn11538(m,u,8805266,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
g= *_i64(a,uint32(b)+8)
if 0<=g{goto e
}
f:x= *(*int32)(unsafe.Add(a,_consts[44]))
Fn11514(m,x,1,8961243,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+16
return
a:return
g:z= *_i32(a,uint32(k-12))
n=z<<1&4
d= *_i32(a,uint32(l+n))
if g==0{c=d
goto c
}
if d==0{c=d
goto c
}
o=d
j=1
h:e= *_i32(a,uint32(o+(n^4)))
if e==0{c=e
goto c
}
if j<g{o=e
j=j+1
goto h
}
c=e
c:if c==0{goto i
}
h=c+8
p= *_i32(a,uint32(c)+16)
if p&65280==0{f=h
goto d
}
if p&255==10{goto j
}
i=h
k:s= *_i32(a,uint32(i))
D= *_i32(a,uint32(s))
*_i32(a,uint32(s))=D+1
f=i
d:G= *_i64(a,uint32(f))
E= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l1)+8)=E
*_i64(a,uint32(l1))=G
goto b
e:k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k-24))
F=int64(*_i32(a,uint32(l)+8))
if g<F{goto g
}
goto f
i:A= *(*int32)(unsafe.Add(a,_consts[44]))
Fn11514(m,A,1,8507177,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
j:q= *_i32(a,uint32(h))
r=q+8
C=int32(*_u8(a,uint32(q)+17))
if C==0{f=r
goto d
}
i=r
goto k
}
func Fn8349(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,e,f,u,g,h,i,v,w,x,j,y,z,A int32
var k,B,C,D,E,c,F,G,l,H,n,d,I,o,J,p int32
var K,L,q,N,O,P,b,Q,R,S,T int32
_=F
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
m.G0=t-32
e= *_i32(a,uint32(l0))
if e==0{goto f
}
g= *_i32(a,uint32(l0)+4)
if g!=0{goto g
}
n=e
h:d=Fn11463(m,n,40)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(d)+28)=4
*_i32(a,uint32(l0))=d
o= *_i32(a,uint32(d))
J= *_i32(a,uint32(o)+64)
p= *_i32(a,uint32(J)+20)
if p!=0{goto i
}
c:L= *(*int32)(unsafe.Add(a,_consts[10]))
if L!=0{goto b
}
q= *_i32(a,uint32(l0)+24)
if q==0{goto b
}
N=int32(*_u8(a,uint32(l0)+20))
if N!=0{goto b
}
O= *_i32(a,uint32(l1))
P= *_i32(a,uint32(l0)+52)
b=0
Fn12023(m,q,O,P,b,b,b,b,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:R=1
*_u8(a,uint32(l0)+20)=uint8(R)
Fn8350(m,l0,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
j:T=m.G0
m.G0=T+32
return
e:base.Wasm_trap_unreachable()
for{}
f:f=0
Fn13876(m,f,9057933,f)
a=m.M
u=m.ExcPending
if u==0{goto j
}
a:return
g:h=l0+44
i=g
k:v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v+i*40))
Fn13460(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=j-1
y= *_i32(a,uint32(l0))
Fn13803(m,y+j*40+8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[10]))
if A!=0{goto d
}
k= *_i32(a,uint32(h))
if k!=0{goto l
}
m:D= *_i32(a,uint32(l1))
E= *_i32(a,uint32(l0)+52)
c=0
F=Fn13433(m,D,E,h,8761172,11,c,c,c,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d:l= *_i32(a,uint32(l0)+4)
if l!=0{i=l
goto k
}
H= *_i32(a,uint32(l0))
n=H
goto h
l:B= *_i32(a,uint32(k)+12)
C= *(*int32)(unsafe.Add(a,_consts[45]))
if B==C{goto d
}
goto m
i:m.T0[p].(func(*base.Module,int32))(m,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
goto c
}
func Fn8438(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,b,r,s,t,u,c,v,h,w,i,d,j,x int32
var y,z,A,e,B,C,D,E,F,G,k,H,I,J,K,L int32
var f,N,O,P,Q,l,R,S,T,U,n,V,W,X,g,Y int32
var Z,aa,ab,ac,ad int32
_=Y
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
b=q-16
m.G0=b
r= *_i32(a,uint32(l0)+28)
s= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=b+12
t=Fn11538(m,r,9242667,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(c-56))
if v== -1{goto f
}
i=c-48
d=c-32
j= *_i32(a,uint32(d))
x= *_i32(a,uint32(j)+64)
y= *_i32(a,uint32(x)+4)
z=m.T0[y].(func(*base.Module,int32)int32)(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto c
}
e= *_i32(a,uint32(c-104))
if e!=0{goto g
}
h:F= *_i32(a,uint32(b)+12)
Fn8045(m,i,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
k= *_i32(a,uint32(d))
H= *_i32(a,uint32(k)+64)
I= *_i32(a,uint32(H)+16)
m.T0[I].(func(*base.Module,int32))(m,k)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
i:f= *_i32(a,uint32(c-104))
if f!=0{goto j
}
k:l= *_i32(a,uint32(d))
R= *_i32(a,uint32(l)+64)
S= *_i32(a,uint32(R)+4)
T=m.T0[S].(func(*base.Module,int32)int32)(m,l)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto l
}
d:g=c-128
m:Y=Fn8439(m,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(g))
ab= *_i32(a,uint32(b)+12)
ac= *_i32(a,uint32(ab))
if aa!=ac{goto m
}
Fn8440(m,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:h=0
Fn13876(m,h,9057933,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
c:K= *_i32(a,uint32(b)+12)
Fn8045(m,i,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto i
g:B= *_i32(a,uint32(e)+64)
C= *_i32(a,uint32(B)+4)
D=m.T0[C].(func(*base.Module,int32)int32)(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto c
}
goto h
j:N= *_i32(a,uint32(f)+64)
O= *_i32(a,uint32(N)+4)
P=m.T0[O].(func(*base.Module,int32)int32)(m,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto b
}
goto k
l:n= *_i32(a,uint32(d))
V= *_i32(a,uint32(n)+64)
W= *_i32(a,uint32(V)+20)
m.T0[W].(func(*base.Module,int32))(m,n)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto d
goto d
}
func Fn8697(m*base.Module,l0 int32,l1 int32){a:=m.M
var av,cx,c,aw,cy,ax,cz,V,cA,ay,az,cB,cC,z,cD,i int32
var cE,aA,aB,aC,aD,aE,cF,aF,aG,aH,cG,W,aI,aJ,cH,aK int32
var aL,e,cI,h,aM,X,aN,cJ,aO,A,p,aP,cK,Y,aQ,aR int32
var aS,B,cL,aT,aU,Z,aV,cM,aW,C,q,aX,cN,aa,aY,aZ int32
var a0,D,cO,a1,a2,ab,a3,cP,a4,E,r,a5,cQ,ac,a6,a7 int32
var a8,F,cR,a9,ba,ad,bb,cS,bc,G,s,bd,cT,ae,be,bf int32
var bg,cU,bh,cV,bi,g,j,af,k,bj,bk,bl,bm,ag,bn,bo int32
var bp,ah,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD int32
var bE,H,I,ai,J,aj,bF,bG,cW,ak,bH,bI,t,K,L,al int32
var bJ,am,bK,bL,bM,bN,bO,l,N,bP,d,cX,bQ,cY,bR,cZ int32
var bS,c0,bT,c1,bU,c2,bV,c3,bW,c4,c5,bX,bY,bZ,f,b0 int32
var an,b1,c6,b2,O,u,b3,c7,ao,b4,b5,b6,P,c8,b7,b8 int32
var ap,b9,c9,ca,Q,v,cb,da,aq,cc,cd,ce,R,db,cf,cg int32
var ar,ch,dc,ci,S,w,cj,dd,as,ck,cl,cm,T,de,cn,co int32
var at,cp,df,cq,U,x,cr,dg,au,cs,ct,cu,dh,b,n,o int32
var y,di,cv,dj int32
var cw int64
_,_,_,_,_,_,_,_=cK,cN,cQ,cT,c7,da,dd,dg
av=0
cx=m.G0
c=cx-32
m.G0=c
aw=1
cy= *_i32(a,uint32(l0)+28)
if cy!=aw{goto k
}
V=l0+48
cA=int32(*_u8(a,uint32(l0)+56))
if cA!=6{goto l
}
cC= *_i32(a,uint32(V))
z=cC
m:cD= *_i32(a,uint32(z)+16)
i=z+20
cE=Fn37997(m,i)
a=m.M
if cD==cE{goto n
}
aA=1
o:aB=V
aC=9
aD=aA
aE=16
p:Fn11503(m,aC,aD,0,aE,aB)
a=m.M
cF=m.ExcPending
if cF!=0{goto e
}
f:m.G0=c+32
return
n:aF=0
*_u8(a,uint32(c)+16)=uint8(aF)
cw=0
*_i64(a,uint32(c)+8)=cw
*_i64(a,uint32(c))=cw
aG=58
aH=Fn37989(m,i,aG)
a=m.M
cG=int32(*_u8(a,uint32(aH)))
if cG==aG{goto q
}
W=aF
r:if W!=0{goto s
}
aI=46
aJ=Fn37989(m,i,aI)
a=m.M
cH=int32(*_u8(a,uint32(aJ)))
if cH==aI{goto t
}
aK=0
u:if aK==0{goto v
}
aL=1
w:e=0
cI=m.G0
h=cI-16
switch aL-1{case 0:goto x
case 1:goto y
default:}
*(*int32)(unsafe.Add(a,_consts[9]))=5
n= -1
b:if n<=0{goto z
}
if W!=0{goto A
}
o=4
B:y=Fn11462(m,(o+28)&56)
a=m.M
di=m.ExcPending
if di!=0{goto e
}
*_i32(a,uint32(y)+16)=o
*_i64(a,uint32(y)+8)=0
*_i64(a,uint32(y))=94489280513
cv=y+20
if o!=0{goto C
}
D: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=y
dj=0
*_u8(a,uint32(o+cv))=uint8(dj)
goto f
k:ax=1
Fn11502(m,ax,ax)
a=m.M
cz=m.ExcPending
if cz==0{aB=av
aC=aw
aD=av
aE=0
goto p
}
e:return
l:ay=1
az=Fn11520(m,V,ay)
a=m.M
cB=m.ExcPending
if cB!=0{goto e
}
if az!=0{z=az
goto m
}
aA=ay
goto o
v: *_i32(a,uint32(l1)+8)=2
goto f
q:W=aH
goto r
s:aL=2
goto w
t:aK=aJ
goto u
a:n=b
goto b
y:bh=int32(*_u8(a,uint32(i)))
if bh==58{goto E
}
bi=i
F:g=0
j=bi
af=bh
k= -1
G:bj=0
if base.B2i32(af&255==58)&base.B2i32(k<bj)==bj{goto H
}
ah=1
bq=0
*_u16(a,uint32(h|g&7<<(uint(ah)%32)))=uint16(bq)
br=j+ah
bs=int32(*_u8(a,uint32(j)+1))
if bs==bq{goto I
}
if g!=7{bX=bs
bY=br
bZ=g
goto g
}
J:n=0
goto b
x:aM=int32(*_i8(a,uint32(i)))
X=aM-48
if 9<uint32(X){b=e
goto a
}
aN=int32(*_i8(a,uint32(i)+1))
if 9<uint32(aN-48){goto K
}
if aM==48{b=e
goto a
}
cJ=int32(*_i8(a,uint32(i)+2))
aO=48
A=cJ-aO
p=10
aP=X*p+aN-aO
cK=base.B2i32(uint32(A)<uint32(p))
if uint32(A)<uint32(p){goto L
}
Y=aP
M:if 255<uint32(Y){b=e
goto a
}
if uint32(A)<uint32(p){goto N
}
aQ=2
O:aR=Y
aS=aQ
P: *_u8(a,uint32(c))=uint8(aR)
B=i+aS
cL=int32(*_u8(a,uint32(B)))
if cL!=46{b=e
goto a
}
aT=B+1
aU=int32(*_i8(a,uint32(aT)))
Z=aU-48
if 9<uint32(Z){b=e
goto a
}
aV=int32(*_i8(a,uint32(B)+2))
if 9<uint32(aV-48){goto Q
}
if aU==48{b=e
goto a
}
cM=int32(*_i8(a,uint32(B)+3))
aW=48
C=cM-aW
q=10
aX=Z*q+aV-aW
cN=base.B2i32(uint32(C)<uint32(q))
if uint32(C)<uint32(q){goto R
}
aa=aX
S:if 255<uint32(aa){b=e
goto a
}
if uint32(C)<uint32(q){goto T
}
aY=2
U:aZ=aa
a0=aY
V: *_u8(a,uint32(c)+1)=uint8(aZ)
D=a0+aT
cO=int32(*_u8(a,uint32(D)))
if cO!=46{b=e
goto a
}
a1=D+1
a2=int32(*_i8(a,uint32(a1)))
ab=a2-48
if 9<uint32(ab){b=e
goto a
}
a3=int32(*_i8(a,uint32(D)+2))
if 9<uint32(a3-48){goto W
}
if a2==48{b=e
goto a
}
cP=int32(*_i8(a,uint32(D)+3))
a4=48
E=cP-a4
r=10
a5=ab*r+a3-a4
cQ=base.B2i32(uint32(E)<uint32(r))
if uint32(E)<uint32(r){goto X
}
ac=a5
Y:if 255<uint32(ac){b=e
goto a
}
if uint32(E)<uint32(r){goto Z
}
a6=2
aa:a7=ac
a8=a6
ab: *_u8(a,uint32(c)+2)=uint8(a7)
F=a8+a1
cR=int32(*_u8(a,uint32(F)))
if cR!=46{b=e
goto a
}
a9=F+1
ba=int32(*_i8(a,uint32(a9)))
ad=ba-48
if 9<uint32(ad){b=e
goto a
}
bb=int32(*_i8(a,uint32(F)+2))
if uint32(bb-48)<=9{goto ac
}
bf=ad
bg=1
ad: *_u8(a,uint32(c)+3)=uint8(bf)
cU=int32(*_u8(a,uint32(a9+bg)))
n=base.B2i32(cU==0)
goto b
K:aR=X
aS=1
goto P
L:Y=A+aP*p
goto M
N:aQ=3
goto O
Q:aZ=Z
a0=1
goto V
R:aa=C+aX*q
goto S
T:aY=3
goto U
W:a7=ab
a8=1
goto ab
X:ac=E+a5*r
goto Y
Z:a6=3
goto aa
ac:if ba==48{b=e
goto a
}
cS=int32(*_i8(a,uint32(F)+3))
bc=48
G=cS-bc
s=10
bd=ad*s+bb-bc
cT=base.B2i32(uint32(G)<uint32(s))
if uint32(G)<uint32(s){goto ae
}
ae=bd
af:if 255<uint32(ae){b=e
goto a
}
if uint32(G)<uint32(s){goto ag
}
be=2
ah:bf=ae
bg=be
goto ad
ae:ae=G+bd*s
goto af
ag:be=3
goto ah
E:cV=int32(*_u8(a,uint32(i)+1))
if cV==58{bi=z+21
goto F
}
n=0
goto b
ai:f=0
b0=int32(*_i8(a,uint32(l)))
an=b0-48
if 9<uint32(an){b=f
goto a
}
b1=int32(*_i8(a,uint32(l)+1))
if 9<uint32(b1-48){goto aj
}
if b0==48{b=f
goto a
}
c6=int32(*_i8(a,uint32(l)+2))
b2=48
O=c6-b2
u=10
b3=an*u+b1-b2
c7=base.B2i32(uint32(O)<uint32(u))
if uint32(O)<uint32(u){goto ak
}
ao=b3
al:if 255<uint32(ao){b=f
goto a
}
if uint32(O)<uint32(u){goto am
}
b4=2
an:b5=ao
b6=b4
ao: *_u8(a,uint32(c)+12)=uint8(b5)
P=l+b6
c8=int32(*_u8(a,uint32(P)))
if c8!=46{b=f
goto a
}
b7=P+1
b8=int32(*_i8(a,uint32(b7)))
ap=b8-48
if 9<uint32(ap){b=f
goto a
}
b9=int32(*_i8(a,uint32(P)+2))
if 9<uint32(b9-48){goto ap
}
if b8==48{b=f
goto a
}
c9=int32(*_i8(a,uint32(P)+3))
ca=48
Q=c9-ca
v=10
cb=ap*v+b9-ca
da=base.B2i32(uint32(Q)<uint32(v))
if uint32(Q)<uint32(v){goto aq
}
aq=cb
ar:if 255<uint32(aq){b=f
goto a
}
if uint32(Q)<uint32(v){goto as
}
cc=2
at:cd=aq
ce=cc
au: *_u8(a,uint32(c)+13)=uint8(cd)
R=ce+b7
db=int32(*_u8(a,uint32(R)))
if db!=46{b=f
goto a
}
cf=R+1
cg=int32(*_i8(a,uint32(cf)))
ar=cg-48
if 9<uint32(ar){b=f
goto a
}
ch=int32(*_i8(a,uint32(R)+2))
if 9<uint32(ch-48){goto av
}
if cg==48{b=f
goto a
}
dc=int32(*_i8(a,uint32(R)+3))
ci=48
S=dc-ci
w=10
cj=ar*w+ch-ci
dd=base.B2i32(uint32(S)<uint32(w))
if uint32(S)<uint32(w){goto aw
}
as=cj
ax:if 255<uint32(as){b=f
goto a
}
if uint32(S)<uint32(w){goto ay
}
ck=2
az:cl=as
cm=ck
aA: *_u8(a,uint32(c)+14)=uint8(cl)
T=cm+cf
de=int32(*_u8(a,uint32(T)))
if de!=46{b=f
goto a
}
cn=T+1
co=int32(*_i8(a,uint32(cn)))
at=co-48
if 9<uint32(at){b=f
goto a
}
cp=int32(*_i8(a,uint32(T)+2))
if uint32(cp-48)<=9{goto aB
}
ct=at
cu=1
aC: *_u8(a,uint32(c)+15)=uint8(ct)
dh=int32(*_u8(a,uint32(cn+cu)))
b=base.B2i32(dh==0)
goto a
g:g=g+1
j=bY
af=bX
k=bZ
goto G
aD:c5=int32(*_u8(a,uint32(ai)+1))
bX=c5
bY=ai+1
bZ=k
goto g
c:bP=int32(*_u16(a,uint32(h)))
d=8
cX=bP<<(uint(d)%32)|int32(uint32(bP)>>(uint(d)%32))
*_u16(a,uint32(c))=uint16(cX)
bQ=int32(*_u16(a,uint32(h)+2))
cY=bQ<<(uint(d)%32)|int32(uint32(bQ)>>(uint(d)%32))
*_u16(a,uint32(c)+2)=uint16(cY)
bR=int32(*_u16(a,uint32(h)+4))
cZ=bR<<(uint(d)%32)|int32(uint32(bR)>>(uint(d)%32))
*_u16(a,uint32(c)+4)=uint16(cZ)
bS=int32(*_u16(a,uint32(h)+6))
c0=bS<<(uint(d)%32)|int32(uint32(bS)>>(uint(d)%32))
*_u16(a,uint32(c)+6)=uint16(c0)
bT=int32(*_u16(a,uint32(h)+8))
c1=bT<<(uint(d)%32)|int32(uint32(bT)>>(uint(d)%32))
*_u16(a,uint32(c)+8)=uint16(c1)
bU=int32(*_u16(a,uint32(h)+10))
c2=bU<<(uint(d)%32)|int32(uint32(bU)>>(uint(d)%32))
*_u16(a,uint32(c)+10)=uint16(c2)
bV=int32(*_u16(a,uint32(h)+12))
c3=bV<<(uint(d)%32)|int32(uint32(bV)>>(uint(d)%32))
*_u16(a,uint32(c)+12)=uint16(c3)
bW=int32(*_u16(a,uint32(h)+14))
c4=bW<<(uint(d)%32)|int32(uint32(bW)>>(uint(d)%32))
*_u16(a,uint32(c)+14)=uint16(c4)
if N==0{goto ai
}
n=1
goto b
h:bJ=1
am=h+al<<(uint(bJ)%32)
bK=(t-al)<<(uint(bJ)%32)+2
if bK!=0{goto aE
}
aF:if 6<t{l=K
N=L
goto c
}
bL=1
bM=7-t
if bM<=bL{goto aG
}
bN=bM
aH:bO=bN<<1
if bO==0{l=K
N=L
goto c
}
base.MemoryFill(m,am,int32(0),bO)
l=K
N=L
goto c
d: *_u16(a,uint32(h|g&7<<1))=uint16(H)
ai=j+I
J=int32(*_u8(a,uint32(ai)))
if J==0{goto aI
}
aj=0
if g==7{b=aj
goto a
}
if J==58{goto aD
}
if J!=46{b=aj
goto a
}
if base.B2i32(k<0)&base.B2i32(uint32(g)<=5)!=0{b=aj
goto a
}
bF=1
bG=g+bF
cW=0
*_u16(a,uint32(h|bG&7<<(uint(bF)%32)))=uint16(cW)
ak=bG
i:bH=0
bI=base.B2i32(J==bH)
if k<bH{l=j
N=bI
goto c
}
t=ak
K=j
L=bI
al=k
goto h
j:bu=4
bv=bt+ag<<(uint(bu)%32)
bw=int32(*_i8(a,uint32(j)+2))
bx=bw-48
if 10<=uint32(bx){goto aJ
}
bz=bx
aK:bA=bv<<(uint(bu)%32)+bz
bB=int32(*_i8(a,uint32(j)+3))
bC=bB-48
if 10<=uint32(bC){goto aL
}
bE=bC
aM:H=bA<<4+bE
I=4
goto d
aN:bt=bp-87
goto j
H:bk=base.I32_extend8_s(af)
bl=bk-48
if 10<=uint32(bl){goto aO
}
ag=bl
aP:bn=int32(*_i8(a,uint32(j)+1))
bo=bn-48
if uint32(bo)<10{bt=bo
goto j
}
bp=bn|32
if uint32(bp-97)<=5{goto aN
}
H=ag
I=1
goto d
aO:bm=bk|32
if 5<uint32(bm-97){goto J
}
ag=bm-87
goto aP
I:t=g
K=br
L=ah
al=g
goto h
aQ:H=bA
I=3
goto d
aR:H=bv
I=2
goto d
aJ:by=bw|32
if 5<uint32(by-97){goto aR
}
bz=by-87
goto aK
aL:bD=bB|32
if 5<uint32(bD-97){goto aQ
}
bE=bD-87
goto aM
aI:if 0<=k{ak=g
goto i
}
if g==7{ak=g
goto i
}
n=0
goto b
aE:base.MemoryCopy(m,am-t<<1+14,am,bK)
goto aF
aG:bN=bL
goto aH
aj:b5=an
b6=1
goto ao
ak:ao=O+b3*u
goto al
am:b4=3
goto an
ap:cd=ap
ce=1
goto au
aq:aq=Q+cb*v
goto ar
as:cc=3
goto at
av:cl=ar
cm=1
goto aA
aw:as=S+cj*w
goto ax
ay:ck=3
goto az
aB:if co==48{b=f
goto a
}
df=int32(*_i8(a,uint32(T)+3))
cq=48
U=df-cq
x=10
cr=at*x+cp-cq
dg=base.B2i32(uint32(U)<uint32(x))
if uint32(U)<uint32(x){goto aS
}
au=cr
aT:if 255<uint32(au){b=f
goto a
}
if uint32(U)<uint32(x){goto aU
}
cs=2
aV:ct=au
cu=cs
goto aC
aS:au=U+cr*x
goto aT
aU:cs=3
goto aV
z: *_i32(a,uint32(l1)+8)=2
goto f
A:o=16
goto B
C:base.MemoryCopy(m,cv,c,o)
goto D
}
func Fn8739(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,t,h,u,i,j,k,l,v,n,o,p,q,w,x int32
var r,d,e,b,y,z,A,B,C,D,s,E,c int32
var F,G int64
f= *_i32(a,uint32(l0)+28)
if 2<=uint32(f){goto d
}
if f==0{goto e
}
i=int32(*_u8(a,uint32(l0)+56))
if i==3{d=9426750
goto c
}
switch i-1{case 0:goto f
case 1:goto g
default:}
j=1
k=l0+48
l=Fn11523(m,k,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l!=2{goto h
}
n=k
o=9
p=j
q=3
i:Fn11503(m,o,p,0,q,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(c)&255
return
c:e=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
b=Fn11438(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+16)=17
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
z=0
*_u8(a,uint32(b)+37)=uint8(z)
F= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(b)+20)=F
G= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(b)+28)=G
A=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
*_u8(a,uint32(b)+36)=uint8(A)
Fn13410(m,b,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(b)+4))
if C&64!=0{c=e
goto b
}
D= *_i32(a,uint32(b))
s=D-1
*_i32(a,uint32(b))=s
if s!=0{c=e
goto b
}
Fn11415(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=e
goto b
h:if l!=0{goto j
}
r=9436744
k:d=r
goto c
g:d=9436744
goto c
f:x=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
c=x
goto b
d:g=1
Fn11502(m,0,g)
a=m.M
t=m.ExcPending
if t==0{h=0
n=h
o=g
p=h
q=0
goto i
}
a:return
e:u=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
c=u
goto b
j:r=9426750
goto k
}
func Fn8920(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,h,x,o,y,z,i,A,B,C,D,p,q,r,s int32
var c,E,F,G,t,u,H,j,k,I,v,d,e,f,g,J int32
var K,w,b,L,N,O,P,Q int32
var R int64
_=O
l=0
n=1
h= *_i32(a,uint32(l0)+28)
if uint32(h)<=uint32(n){goto f
}
o=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==9{goto g
}
h:p=1
q= *(*int32)(unsafe.Add(a,_consts[10]))
if q!=0{goto i
}
r=9
j:if q!=0{goto k
}
s=14
l:d=r
e=o
f=p
g=s
b:Fn11503(m,d,f,0,g,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
m:K= *_i32(a,uint32(j)+16)
if k!=0{goto n
}
w=0
o:b=Fn8915(m,j+20,K,w,k,2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if b!=0{goto p
}
c:return
f:Fn11502(m,2,-1)
a=m.M
x=m.ExcPending
if x==0{d=n
e=l
f=l
g=0
goto b
}
a:return
d:c=l0- -64
E= *_i32(a,uint32(i)+20)
F=int32(*_u8(a,uint32(l0)+72))
if F==6{goto q
}
t=2
u=Fn11520(m,c,t)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if u!=0{j=u
goto e
}
d=9
e=c
f=t
g=4
goto b
g:z= *(*int32)(unsafe.Add(a,_consts[51]))
i= *_i32(a,uint32(o))
A= *_i32(a,uint32(i)+16)
if z==A{goto d
}
B= *(*int32)(unsafe.Add(a,_consts[52]))
C= *_i32(a,uint32(i)+16)
if B==C{goto d
}
Fn11510(m,1,8987137,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto h
i:r=p
goto j
k:s=0
goto l
e:k=h-2
I=int32(*_u8(a,uint32(l0)+27))
if I&8==0{goto m
}
if k!=0{goto r
}
v=2
s:d=10
e=c
f=v
g=0
goto b
q:G= *_i32(a,uint32(c))
j=G
goto e
r:v=h
goto s
n:w=l0+80
goto o
p:N= *_i32(a,uint32(b)+16)
O=Fn11217(m,E,b+20,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
R=int64(*_u32(a,uint32(b)+16))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=R
Fn11415(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
goto c
}
func Fn9073(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,y,b,i,z,j,A,e,B,k,l,C,D,f,E,g int32
var F,n,o,p,q,r,G,H,I,c,s,t,u,v,w,J int32
var K,L,N,O,d,P,x,Q int32
h=0
y=m.G0
b=y-4112
m.G0=b
i=1
z= *_i32(a,uint32(l0)+28)
if z!=i{goto c
}
e=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B!=6{goto d
}
D= *_i32(a,uint32(e))
f=D
e:E= *_i32(a,uint32(f)+16)
g=f+20
F=Fn37997(m,g)
a=m.M
if E==F{goto f
}
n=1
g:o=e
p=9
q=n
r=16
h:Fn11503(m,p,q,0,r,o)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+4112
return
f:H=Fn10881(m,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto i
}
c=Fn37772(m,g,b+16,4095)
a=m.M
if c== -1{goto j
}
O=0
*_u8(a,uint32(b+16+c))=uint8(O)
d=Fn11462(m,(c+28)&-8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
x=d+20
if c!=0{goto k
}
l: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
Q=0
*_u8(a,uint32(c+x))=uint8(Q)
goto b
c:j=1
Fn11502(m,j,j)
a=m.M
A=m.ExcPending
if A==0{o=h
p=i
q=h
r=0
goto h
}
a:return
d:k=1
l=Fn11520(m,e,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l!=0{f=l
goto e
}
n=k
goto g
i: *_i32(a,uint32(l1)+8)=2
goto b
j:s= *(*int32)(unsafe.Add(a,_consts[9]))
t= *(*int32)(unsafe.Add(a,_consts[53]))
if t==0{goto m
}
v=t
n:if uint32(s)<=76{goto o
}
w=0
p:J=int32(*_u16(a,uint32(w<<1)+uint32(_consts[54])))
K= *_i32(a,uint32(v)+20)
L=Fn37851(m,J+26781896,K)
a=m.M
*_i32(a,uint32(b))=L
Fn10898(m,0,2,8635152,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:u=28255024
*(*int32)(unsafe.Add(a,_consts[53]))=u
v=u
goto n
o:w=s
goto p
k:base.MemoryCopy(m,x,b+16,c)
goto l
}
func Fn9074(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,K,c,l,L,n,N,i,O,o,p,P,q,Q,e,r int32
var R,s,d,t,S,u,b,T,v,f,j,w,x,U,k,y int32
var V,z,W,g,X,A,Y,Z,aa,ab,ac,ad,ae,af,B,C int32
var D,E,F,ag,ah,ai,aj,ak,al,G,H,I,J,am int32
var an int64
h=0
K=m.G0
c=K-160
m.G0=c
base.MemoryFill(m,c+16,h,int32(144))
l=1
L= *_i32(a,uint32(l0)+28)
if L!=l{goto g
}
i=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O!=6{goto h
}
q= *_i32(a,uint32(i))
if q!=0{e=q
goto d
}
Q= *_i32(a,16)
d=Q
t=0
i:if d==0{goto j
}
u=t+20
b=Fn11472(m,u,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
v=0
if d==v{goto b
}
f=b+d
j=v
k:w=j+(f-1)
if uint32(w)<uint32(b){goto l
}
x=j-1
U=int32(*_u8(a,uint32(w)))
if U==47{j=x
goto k
}
k=x
m:y=k+(f-1)
if uint32(y)<uint32(b){goto n
}
z=k-1
W=int32(*_u8(a,uint32(y)))
if W!=47{k=z
goto m
}
g=z
o:X=int32(*_u8(a,uint32(g+f)))
if X!=47{goto p
}
A=g-1
if uint32(b)<=uint32(f+A){g=A
goto o
}
Y=47
*_u16(a,uint32(b))=uint16(Y)
b:ab=Fn10881(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto q
}
ae=Fn14105(m,u,c+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae== -1{goto r
}
Fn11415(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
an= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l1))=an
c:m.G0=c+160
return
e:Fn11503(m,J,G,0,H,I)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
g:n=1
Fn11502(m,n,n)
a=m.M
N=m.ExcPending
if N==0{G=0
H=h
I=h
J=l
goto e
}
a:return
f:G=s
H=16
I=i
J=9
goto e
d:r= *_i32(a,uint32(e)+16)
R=Fn37997(m,e+20)
a=m.M
if r==R{d=r
t=e
goto i
}
s=1
goto f
h:o=1
p=Fn11520(m,i,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if p==0{s=o
goto f
}
e=p
goto d
j:Fn11516(m,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
l:aa=47
*_u16(a,uint32(b))=uint16(aa)
goto b
n:V=46
*_u16(a,uint32(b))=uint16(V)
goto b
p:Z=0
*_u8(a,uint32(d+g+b+1))=uint8(Z)
goto b
q:Fn11415(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
r:B= *(*int32)(unsafe.Add(a,_consts[9]))
C= *(*int32)(unsafe.Add(a,_consts[53]))
if C==0{goto s
}
E=C
t:if uint32(B)<=76{goto u
}
F=0
v:ag=int32(*_u16(a,uint32(F<<1)+uint32(_consts[54])))
ah= *_i32(a,uint32(E)+20)
ai=Fn37851(m,ag+26781896,ah)
a=m.M
*_i32(a,uint32(c))=ai
Fn10898(m,0,2,8635152,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn11415(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))= -1
goto c
s:D=28255024
*(*int32)(unsafe.Add(a,_consts[53]))=D
E=D
goto t
u:F=B
goto v
}
func Fn9693(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,b,w,n,x,y,o,e,z,A,B,C,D,E,F,G int32
var p,i,c,q,f,g,h,H,j,r,d,k,s,I,l int32
var t,u int64
v=m.G0
b=v-32
m.G0=b
if l1!=0{goto f
}
i=l0
g:c= *_i32(a,uint32(i)+40)
if c==0{goto b
}
q= *_i32(a,uint32(i)+44)
if q==0{goto b
}
f=q-c
switch f{case 0:goto b
case 1:d=f
k=c
goto c
default:}
g=f
h=c
h:H=int32(*_u8(a,uint32(h)))
if H!=48{goto i
}
j=1
r=g-j
if uint32(j)<uint32(r){g=r
h=h+j
goto h
}
d=1
k=f+c-1
c:if d!=0{goto j
}
k:s=0
*_u8(a,uint32(d+b))=uint8(s)
t=Fn37978(m,b,s,10)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
u=t|t>>63
l: *_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=u
m:l=0
d:m.G0=b+32
return l
f:w=int32(*_u8(a,uint32(l0)+172))
if w==0{goto n
}
o:G= *_i32(a,uint32(l0)+168)
if G!=0{goto p
}
p=0
q:i=l0+p
goto g
n:n=l0+168
Fn9766(m,l0,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+168)
if y==0{goto e
}
o= -1
e=l0+84
z=Fn9752(m,e,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{l=o
goto d
}
B= *_i32(a,uint32(n))
C=Fn9770(m,e,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto e
}
Fn9780(m,e,23633176)
a=m.M
E=m.ExcPending
if E==0{base.MemoryFill(m,e,int32(0),int32(84))
l=o
goto d
}
a:return 0
e:F=1
*_u8(a,uint32(l0)+172)=uint8(F)
goto o
p:p=84
goto q
b: *_i32(a,uint32(l2)+8)=1
goto m
i:if 20<uint32(g){u= -1
goto l
}
d=g
k=h
goto c
j:base.MemoryCopy(m,b,k,d)
goto k
}
func Fn9792(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,h,i,j,e,f,g,b int32
if l0==0{goto c
}
if l1==0{goto d
}
if uint32(l1)<=uint32(l0){b=1
goto a
}
a=l0
e:c=0
h=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
switch h-33{case 0,3,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:e=a
goto b
default:b=c
case 4:goto f
}
a:return b
c:return 0
d:return 0
g:b=f
goto a
b:f=1
g=e+f
if uint32(g)<uint32(l1){a=g
goto e
}
goto g
f:if l1-a<3{goto h
}
i=int32(*(*uint8)(unsafe.Add(d,uint32(a)+1)))
switch i-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto i
default:b=c
goto a
}
h:return 0
i:j=int32(*(*uint8)(unsafe.Add(d,uint32(a)+2)))
switch j-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:e=a+2
goto b
default:b=c
goto a
}
}
func Fn9800(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,h,i,j,e,f,g,b int32
if l0==0{goto c
}
if l1==0{goto d
}
if uint32(l1)<=uint32(l0){b=1
goto a
}
a=l0
e:c=0
h=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
switch h-33{case 0,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:e=a
goto b
default:b=c
case 4:goto f
}
a:return b
c:return 0
d:return 0
g:b=f
goto a
b:f=1
g=e+f
if uint32(g)<uint32(l1){a=g
goto e
}
goto g
f:if l1-a<3{goto h
}
i=int32(*(*uint8)(unsafe.Add(d,uint32(a)+1)))
switch i-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto i
default:b=c
goto a
}
h:return 0
i:j=int32(*(*uint8)(unsafe.Add(d,uint32(a)+2)))
switch j-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:e=a+2
goto b
default:b=c
goto a
}
}
func Fn9807(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,h,i,j,e,f,g,b int32
if l0==0{goto c
}
if l1==0{goto d
}
if uint32(l1)<=uint32(l0){b=1
goto a
}
a=l0
e:c=0
h=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
switch h-33{case 0,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,25,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:e=a
goto b
default:b=c
case 4:goto f
}
a:return b
c:return 0
d:return 0
g:b=f
goto a
b:f=1
g=e+f
if uint32(g)<uint32(l1){a=g
goto e
}
goto g
f:if l1-a<3{goto h
}
i=int32(*(*uint8)(unsafe.Add(d,uint32(a)+1)))
switch i-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto i
default:b=c
goto a
}
h:return 0
i:j=int32(*(*uint8)(unsafe.Add(d,uint32(a)+2)))
switch j-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:e=a+2
goto b
default:b=c
goto a
}
}
func Fn9894(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Y,Z,aa,b,D,E,ab,q,r,ac,j,c,F,s,G,H int32
var I,J,ad,h,ae,af,t,k,K,L,i,l,ag,ah,N,O int32
var u,f,v,g,w,ai,aj,x,P,Q,R,n,o,ak,al,am int32
var S,an,ao,ap,y,aq,ar,d,z,T,as,A,B,at,p,e int32
var U,C,V,au,W,av,aw,X,ax int32
Y=m.G0
Z=m.G4
if Y-Z<65536{goto g
}
aa=m.G0
m.G0=aa-32
b= *(*int32)(unsafe.Add(a,_consts[55]))
if b==0{goto a
}
switch l1{case 0:goto h
case 1:goto i
default:case 4:goto j
}
a:W= *(*int32)(unsafe.Add(a,_consts[56]))
if W==0{goto k
}
av=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
X=av
l:ax=m.G0
m.G0=ax+32
return X
g:base.Wasm_trap_unreachable()
for{}
j:Fn9925(m,b,0)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
goto a
h:H= *_i32(a,uint32(l0))
I=58
J=Fn37989(m,H,I)
a=m.M
ad=int32(*_u8(a,uint32(J)))
if ad==I{goto m
}
h=0
n:if h!=0{goto o
}
d=b
z=H
p:T= *_i32(a,uint32(d)+4)
as=Fn37997(m,z)
a=m.M
A=as+1
B=Fn38022(m,A)
a=m.M
if B==0{goto e
}
if A==0{goto e
}
base.MemoryCopy(m,B,z,A)
e:if T==0{goto q
}
p=T
r:e=Fn38022(m,12)
a=m.M
*_i32(a,uint32(e))=B
U= *_i32(a,uint32(d)+12)
if U==0{goto s
}
*_i32(a,uint32(e)+4)=p
C= *_i32(a,uint32(p)+8)
*_i32(a,uint32(e)+8)=C
if C!=0{goto t
}
V=d
u: *_i32(a,uint32(V)+4)=e
*_i32(a,uint32(p)+8)=e
v: *_i32(a,uint32(d)+12)=U+1
goto a
i:D= *_i32(a,uint32(b)+4)
E= *_i32(a,uint32(l0))
ab=Fn37997(m,E)
a=m.M
q=ab+1
r=Fn38022(m,q)
a=m.M
if r==0{goto f
}
if q==0{goto f
}
base.MemoryCopy(m,r,E,q)
f:if D==0{goto w
}
j=D
x:c=Fn38022(m,12)
a=m.M
*_i32(a,uint32(c))=r
F= *_i32(a,uint32(b)+12)
if F==0{goto y
}
*_i32(a,uint32(c)+4)=j
s= *_i32(a,uint32(j)+8)
*_i32(a,uint32(c)+8)=s
if s!=0{goto z
}
G=b
A: *_i32(a,uint32(G)+4)=c
*_i32(a,uint32(j)+8)=c
B: *_i32(a,uint32(b)+12)=F+1
goto a
w:ac= *_i32(a,uint32(b)+4)
j=ac
goto x
y: *_i64(a,uint32(c)+4)=0
*_i32(a,uint32(b))=c
*_i32(a,uint32(b)+4)=c
goto B
z:G=s
goto A
m:h=J
goto n
o:ae=int32(*_u8(a,uint32(h)))
af=0
*_u8(a,uint32(h))=uint8(af)
t= *_i32(a,uint32(l0))
k=Fn37997(m,t)
a=m.M
K= *(*int32)(unsafe.Add(a,_consts[55]))
L= *_i32(a,uint32(K))
if L!=0{goto C
}
D: *_u8(a,uint32(h))=uint8(ae)
aq= *(*int32)(unsafe.Add(a,_consts[55]))
ar= *_i32(a,uint32(l0))
d=aq
z=ar
goto p
C:i=L
E:l= *_i32(a,uint32(i))
ag=Fn37997(m,l)
a=m.M
if uint32(ag)<=uint32(k+1){goto c
}
ah=int32(*_u8(a,uint32(l+k)))
if ah!=58{goto c
}
if k==0{goto F
}
N=int32(*_u8(a,uint32(l)))
if N!=0{goto G
}
R=t
H:n=R
o=0
d:ak=Fn37838(m,o)
a=m.M
al=int32(*_u8(a,uint32(n)))
am=Fn37838(m,al)
a=m.M
S=ak-am
I:if S!=0{goto c
}
an= *_i32(a,uint32(i)+8)
Fn9924(m,K,i,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
y=an
J:if y!=0{i=y
goto E
}
goto D
c:ap= *_i32(a,uint32(i)+8)
y=ap
goto J
F:S=0
goto I
G:O=1
u=l+O
f=t
v=k-O
g=N
K:w=int32(*_u8(a,uint32(f)))
if w==0{n=f
o=g
goto d
}
if v==0{n=f
o=g
goto d
}
if g!=w{goto L
}
M:x=1
P=f+x
Q=int32(*_u8(a,uint32(u)))
if Q!=0{u=u+x
f=P
v=v-x
g=Q
goto K
}
R=P
goto H
L:ai=Fn37838(m,g)
a=m.M
aj=Fn37838(m,w)
a=m.M
if ai!=aj{n=f
o=g
goto d
}
goto M
b:return 0
q:at= *_i32(a,uint32(d)+4)
p=at
goto r
s: *_i64(a,uint32(e)+4)=0
*_i32(a,uint32(d))=e
*_i32(a,uint32(d)+4)=e
goto v
t:V=C
goto u
k:X=1
goto l
}
func Fn10233(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,b,u,g,v,w,h,x,y,i,j,z,A,k,B,C int32
var l,n,o,D,c,E,F,d,G,H,e,I,J,f,K,L int32
var p,N,q,O,P,Q,r,R,s,S,T int32
t=m.G0
b=t-48
m.G0=b
if l0==0{goto b
}
u= *_i32(a,uint32(l0)+72)
if u==0{goto b
}
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=l0+288
g=2
if l1!=0{goto e
}
j=g
f: *_i32(a,uint32(b)+24)=j
if l2!=0{goto g
}
n=g
h: *_i32(a,uint32(b)+40)=n
o= *_i32(a,uint32(l0)+72)
D=int32(*_u8(a,uint32(o)+6))
if D&4==0{e=o
goto c
}
c=Fn11446(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+72)
base.MemoryCopy(m,c,F,int32(156))
d= *_i32(a,uint32(c)+8)
G=int32(*_u8(a,uint32(d)+4))
if G&64!=0{e=c
goto c
}
H= *_i32(a,uint32(d))
*_i32(a,uint32(d))=H+1
e=c
c:I= *_i32(a,uint32(l0)+84)
J= *_i32(a,uint32(l0)+80)
f=0
Fn12023(m,e,I,J,f,3,b,f,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(b)+25))
if L==0{goto d
}
p= *_i32(a,uint32(b)+16)
N= *_i32(a,uint32(p))
q=N-1
*_i32(a,uint32(p))=q
if q!=0{goto d
}
O= *_i32(a,uint32(b)+16)
Fn11415(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d:Q=int32(*_u8(a,uint32(b)+41))
if Q==0{goto b
}
r= *_i32(a,uint32(b)+32)
R= *_i32(a,uint32(r))
s=R-1
*_i32(a,uint32(r))=s
if s!=0{goto b
}
S= *_i32(a,uint32(b)+32)
Fn11415(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=b+48
return
e:v=Fn37997(m,l1)
a=m.M
w= *_i32(a,uint32(l0)+4)
h=Fn10228(m,l1,v,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+16)=h
y=int32(*_u8(a,uint32(h)+4))
if y&64!=0{goto i
}
i=262
j:j=i
goto f
a:return
i:i=6
goto j
g:z=Fn37997(m,l2)
a=m.M
A= *_i32(a,uint32(l0)+4)
k=Fn10228(m,l2,z,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+32)=k
C=int32(*_u8(a,uint32(k)+4))
if C&64!=0{goto k
}
l=262
l:n=l
goto h
k:l=6
goto l
}
func Fn10440(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,u,G,H,j,I,J,k int64
var K,L,N,b,l,n,O,v,o,w,e,f,x,P,Q,y int32
var p,z,q,g,A,r,s,B,R,S,C,T,h,U,c,d int32
var V,D,W,X,i,E,Y,Z,F int32
_=G
t=0
K=m.G0
L=m.G4
if K-L<65536{goto h
}
N=m.G0
b=N-16
m.G0=b
l= *_i32(a,uint32(l0-28))
if l==0{goto d
}
u= *_i64(a,uint32(l1)+8)
if u==0{goto i
}
j=u
j:n= *_i32(a,uint32(l)+16)
O= *_i32(a,uint32(l)+12)
v= *_i32(a,uint32(n+(O|base.I32_wrap_i64(j))<<2))
if v== -1{goto k
}
o=v+n
w= *_i32(a,uint32(o)+24)
if w==l1{q=o
goto e
}
e=o
f=w
l:I= *_i64(a,uint32(e)+16)
if I!=j{goto a
}
if f==0{goto a
}
x= *_i32(a,uint32(f)+16)
P= *_i32(a,uint32(l1)+16)
if x!=P{goto a
}
Q=Fn37983(m,f+20,l1+20,x)
a=m.M
if Q==0{q=e
goto e
}
a:y= *_i32(a,uint32(e)+12)
if y== -1{goto m
}
p=y+n
z= *_i32(a,uint32(p)+24)
if z!=l1{e=p
f=z
goto l
}
q=p
e:g=q
f:if g==0{goto d
}
A=l0-32
r= *_i32(a,uint32(g))
s=0
*_i32(a,uint32(b)+12)=s
B= *_i32(a,uint32(r)+4)
if B!=0{goto n
}
C= *_i32(a,uint32(r))
if C==0{goto o
}
J=m.T0[C].(func(*base.Module,int32)int64)(m,A)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
h=s
k=J
g:U= *_i32(a,uint32(r)+8)
switch U-4{case 0:goto p
default:i=1
case 2:goto q
}
c: *_i32(a,uint32(l4)+8)=i
if l4!=0{goto r
}
E=28089048
s:F=E
t:m.G0=b+16
return F
h:base.Wasm_trap_unreachable()
for{}
d:Y=Fn13554(m,l0,l1,l2,l3,l4)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
F=Y
goto t
i:G=Fn13772(m,l1)
a=m.M
H= *_i64(a,uint32(l1)+8)
j=H
goto j
k:g=0
goto f
m:g=0
goto f
n:R=m.T0[B].(func(*base.Module,int32,int32)int32)(m,A,b+12)
a=m.M
S=m.ExcPending
if S==0{h=R
k=t
goto g
}
b:return 0
o:h=s
k=t
goto g
p: *_i64(a,uint32(l4))=k
i=4
goto c
q:if h==0{X= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(l4))=X
i=6
goto c
}
c= *_i32(a,uint32(b)+12)
d=Fn11462(m,(c+28)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
D=d+20
if c!=0{goto u
}
v: *_i32(a,uint32(l4))=d
W=0
*_u8(a,uint32(c+D))=uint8(W)
i=262
goto c
u:base.MemoryCopy(m,D,h,c)
goto v
r:E=l4
goto s
}
func Fn10493(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,c,ak,al,am,an,y,b,ao,ap,N,aq,ar,as,at,au int32
var f,z,O,P,o,av,p,Q,aw,R,ax,q,ay,A,B,C int32
var S,T,U,D,V,E,r,W,az,X,Y,Z,j,aA,g,aB int32
var d,aa,aC,s,aD,ab,ac,ad,aE,aF,F,aG,G,t,aH,u int32
var H,aI,k,i,h,aJ,ae,aK,e,af,aL,I,aM,ag,ah,aN int32
var ai,aO,J,v,aP,w,K,aQ,x,l,L int32
var aR,n int64
aj=m.G0
c=aj-112
m.G0=c
ak= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+8)=c+92
*_i32(a,uint32(c)+4)=c+88
*_i32(a,uint32(c))=c+96
al=Fn11538(m,ak,8572097,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al== -1{goto b
}
an= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(an-32))
if y!=0{goto t
}
u:Fn13880(m,8521288,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b:m.G0=c+112
return
a:return
v:ap=int32(*_u8(a,uint32(y)+14))
if ap==1{goto w
}
ar= *_i32(a,uint32(c)+92)
if 65536<=uint32(ar){goto x
}
aR= *_i64(a,uint32(c)+96)
at=Fn37510(m,b,aR,0,c+24)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto y
}
f= *_i32(a,uint32(c)+92)
z= *_i32(a,uint32(c)+88)
n= *_i64(a,uint32(c)+96)
O=c+108
P=64
o=0
av=m.G0
p=av-16
m.G0=p
Q=Fn37387(m,b,n,P,o)
a=m.M
if Q==o{q=o
goto h
}
aw= *_i32(a,uint32(Q)+56)
R=Fn37517(m,aw,p+12,P,b+8)
a=m.M
if R==0{q=o
goto h
}
if O!=0{goto z
}
A:q=R
h:m.G0=p+16
if q==0{goto i
}
ay= *_i32(a,uint32(c)+108)
if ay!=f{goto i
}
A=0
if f==A{E=A
goto j
}
B=q
C=z
S=f
B:T=int32(*_u8(a,uint32(B)))
U=int32(*_u8(a,uint32(C)))
if T==U{goto C
}
E=T-U
j:if E==0{goto g
}
i:if f!=0{goto D
}
h=0
aJ=Fn37387(m,b,n,h,h)
a=m.M
if aJ==h{x= -1
goto e
}
ae= *_i32(a,uint32(b)+24)
if ae&2!=0{goto E
}
if ae&8!=0{goto F
}
aK= *_i32(a,uint32(b)+64)
e=aK+base.I32_wrap_i64(n)<<4
af= *_i32(a,uint32(e)+4)
if af!=0{goto G
}
H:ag= *_i32(a,uint32(e))
if ag==0{goto k
}
ah= *_i32(a,uint32(ag)+56)
if ah==0{goto k
}
aN=Fn37515(m,ah,h)
a=m.M
if aN!=0{goto l
}
ai= *_i32(a,uint32(e)+4)
if ai!=0{v=ai
goto m
}
aO= *_i32(a,uint32(e))
J=Fn37381(m,aO)
a=m.M
*_i32(a,uint32(e)+4)=J
if J!=0{v=J
goto m
}
Fn37398(m,b+8,14,0)
a=m.M
Fn37516(m,h)
a=m.M
l= -1
f:if l==0{goto g
}
L=2
n: *_i32(a,uint32(l1)+8)=L
goto b
t:b= *_i32(a,uint32(y))
if b!=0{goto v
}
goto u
w:N=0
Fn13876(m,N,9049254,N)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
x:Fn11511(m,2,8583778,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
y: *_i32(a,uint32(l1)+8)=2
goto b
g:L=3
goto n
z:ax= *_i32(a,uint32(p)+12)
*_i32(a,uint32(O))=ax
goto A
C:D=1
V=S-D
if V!=0{B=B+D
C=C+D
S=V
goto B
}
E=A
goto j
D:r=0
W= -1
az=Fn37387(m,b,n,r,r)
a=m.M
if az==r{k=W
goto c
}
X= *_i32(a,uint32(b)+24)
if X&2!=0{goto I
}
if X&8!=0{goto J
}
if z!=0{goto o
}
if f==0{goto o
}
Fn37398(m,b+8,18,0)
a=m.M
i= -1
d:if i==0{goto g
}
L=2
goto n
c:i=k
goto d
I:Fn37398(m,b+8,25,0)
a=m.M
i= -1
goto d
J:Fn37398(m,b+8,34,0)
a=m.M
i= -1
goto d
o:Y=0
if f==Y{g=r
goto p
}
Z=0
j=Fn37519(m,z,f,Z,b+8)
a=m.M
if j==Z{k=W
goto c
}
aA=Fn37525(m,j,0)
a=m.M
if aA!=3{g=j
goto p
}
*_i32(a,uint32(j)+8)=2
g=j
p:aB= *_i32(a,uint32(b)+64)
d=aB+base.I32_wrap_i64(n)<<4
aa= *_i32(a,uint32(d)+4)
if aa!=0{goto K
}
ab=Y
L:ac= *_i32(a,uint32(d))
if ac==0{goto q
}
ad= *_i32(a,uint32(ac)+56)
if ad==0{goto q
}
aE=Fn37515(m,ad,g)
a=m.M
if aE!=0{goto r
}
aF= *_i32(a,uint32(d)+4)
F=aF
M:if F!=0{t=F
goto s
}
aG= *_i32(a,uint32(d))
G=Fn37381(m,aG)
a=m.M
*_i32(a,uint32(d)+4)=G
if G!=0{t=G
goto s
}
Fn37398(m,b+8,14,0)
a=m.M
Fn37516(m,g)
a=m.M
i= -1
goto d
K:aC= *_i32(a,uint32(aa)+56)
Fn37516(m,aC)
a=m.M
s= *_i32(a,uint32(d)+4)
*_i32(a,uint32(s)+56)=0
aD= *_i32(a,uint32(s))
*_i32(a,uint32(s))=aD& -5
ab=s
goto L
r:Fn37516(m,g)
a=m.M
u=0
H= *_i32(a,uint32(d)+4)
if H==u{k=u
goto c
}
aI= *_i32(a,uint32(H))
if aI!=0{k=u
goto c
}
Fn37383(m,H)
a=m.M
*_i32(a,uint32(d)+4)=0
k=u
goto c
q:if g==0{goto r
}
F=ab
goto M
s: *_i32(a,uint32(t)+56)=g
aH= *_i32(a,uint32(t))
*_i32(a,uint32(t))=aH|4
i=0
goto d
e:l=x
goto f
E:Fn37398(m,b+8,25,0)
a=m.M
l= -1
goto f
F:Fn37398(m,b+8,34,0)
a=m.M
l= -1
goto f
G:aL= *_i32(a,uint32(af)+56)
Fn37516(m,aL)
a=m.M
I= *_i32(a,uint32(e)+4)
*_i32(a,uint32(I)+56)=0
aM= *_i32(a,uint32(I))
*_i32(a,uint32(I))=aM& -5
goto H
l:Fn37516(m,h)
a=m.M
w=0
K= *_i32(a,uint32(e)+4)
if K==w{x=w
goto e
}
aQ= *_i32(a,uint32(K))
if aQ!=0{x=w
goto e
}
Fn37383(m,K)
a=m.M
*_i32(a,uint32(e)+4)=0
x=w
goto e
k:goto l
m: *_i32(a,uint32(v)+56)=h
aP= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aP|4
l=0
goto f
}
func Fn10497(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,q,g,e,r,s,t,u,h,i,j,f int32
var v,w,k,x,c,y,z,A,B,d,C,D,E int32
var F,G,H,I,J,K int64
l=m.G0
b=l-112
m.G0=b
*_i64(a,uint32(b)+88)=0
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+88
*_i32(a,uint32(b)+8)=b+104
*_i32(a,uint32(b)+4)=b+108
*_i32(a,uint32(b))=b+96
o=Fn11538(m,n,8784288,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(q-32))
if g!=0{goto d
}
e:Fn13880(m,8521288,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:m.G0=b+112
return
a:return
f:F= *_i64(a,uint32(b)+96)
s=Fn37510(m,e,F,0,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto g
}
G= *_i64(a,uint32(b)+96)
u= *_i32(a,uint32(b)+88)
h=b+87
i=b+80
j=0
f=Fn37387(m,e,G,u,j)
a=m.M
if f==j{goto h
}
if h!=0{goto i
}
j:if i!=0{goto k
}
l:k=0
m:if k<0{goto n
}
x= *_i32(a,uint32(b)+108)
c= *_i32(a,uint32(x))
y= *_i32(a,uint32(c)+24)
if y!=0{goto o
}
Fn13804(m,c+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+16)=4
I=int64(*_u8(a,uint32(b)+87))
*_i64(a,uint32(c)+8)=I
p:B= *_i32(a,uint32(b)+104)
d= *_i32(a,uint32(B))
C= *_i32(a,uint32(d)+24)
if C!=0{goto q
}
Fn13804(m,d+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(d)+16)=4
K=int64(*_u32(a,uint32(b)+80))
*_i64(a,uint32(d)+8)=K
c: *_i32(a,uint32(l1)+8)=3
goto b
d:e= *_i32(a,uint32(g))
if e!=0{goto f
}
goto e
g: *_i32(a,uint32(l1)+8)=2
goto b
h:k= -1
goto m
i:v=int32(*_u8(a,uint32(f)+9))
*_u8(a,uint32(h))=uint8(v)
goto j
k:w= *_i32(a,uint32(f)+68)
*_i32(a,uint32(i))=w
goto l
n: *_i32(a,uint32(l1)+8)=2
goto b
o:H=int64(*_u8(a,uint32(b)+87))
Fn11616(m,c,H)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto p
q:J=int64(*_u32(a,uint32(b)+80))
Fn11616(m,d,J)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
goto c
}
func Fn10945(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,b,f,s,t,g,u,h,i,v,w,j,x,k,l,y int32
var z,n,A,o,c,p,d,B,q,C,e int32
r=m.G0
b=r-288
m.G0=b
if l3!=0{goto d
}
e:if l2==0{goto b
}
t=int32(*_u16(a,uint32(l0)))
switch t-1{case 0:goto f
case 1:goto g
case 2:goto h
default:}
b:m.G0=b+288
return
d:f=Fn11462(m,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l3))=f
if l1!=0{goto i
}
j: *_i32(a,uint32(l4))=l1
goto e
a:return
i:base.MemoryCopy(m,f,l0,l1)
goto j
c: *_i32(a,uint32(l2))=e
goto b
h:n=l0+2
A=int32(*_u8(a,uint32(l0)+2))
if A==0{goto k
}
o=Fn37997(m,n)
a=m.M
c=o
p=o+28
l:d=Fn11462(m,p&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
q=d+20
if c!=0{goto m
}
n:C=0
*_u8(a,uint32(c+q))=uint8(C)
e=d
goto c
g:j=Fn14060(m,2,l0+8,b+32,256)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if j==0{goto b
}
k=int32(*_u16(a,uint32(l0)+2))
l=8
*_i32(a,uint32(b)+20)=(k<<(uint(l)%32)|int32(uint32(k)>>(uint(l)%32)))&65535
*_i32(a,uint32(b)+16)=j
y=Fn13852(m,0,9094989,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=y
goto c
f:g=Fn14060(m,1,l0+4,b+32,256)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if g==0{goto b
}
h=int32(*_u16(a,uint32(l0)+2))
i=8
*_i32(a,uint32(b)+4)=(h<<(uint(i)%32)|int32(uint32(h)>>(uint(i)%32)))&65535
*_i32(a,uint32(b))=g
v=Fn13852(m,0,9094969,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=v
goto c
k:c=l1-2
p=l1+26
goto l
m:base.MemoryCopy(m,q,n,c)
goto n
}
func Fn11161(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,z,A,B,e,b,C,c,h,k,d,D,E,F,l,f int32
var n,o,p,G,H,q,i,r,I,g,J,s,t,u,v,w int32
var j,K,L,N,O,P int32
var x int64
_=J
if l2!=0{goto e
}
A=Fn11447(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=A
f:base.MemoryFill(m,e,int32(0),int32(168))
*_i64(a,uint32(e)+8)=34359738400
*_i32(a,uint32(e)+4)=l0
b=Fn11205(m,27830688,e,l2,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if b==0{goto b
}
c= *_i32(a,uint32(b)+4)
h= *_i32(a,uint32(c)+8)
k= *_i32(a,uint32(c)+4)
if k<0{j=h
goto c
}
if h&4==0{goto g
}
r=h
h:I= *_i32(a,uint32(c)+48)
g=I&61440
J=base.B2i32(g==4096)
if g==4096{goto i
}
s=0
j:t=0
if g!=8192{goto k
}
u=t
l:if g==4096{goto m
}
v=u
n:w=r&-35|s|v
*_i32(a,uint32(c)+8)=w
j=w
c:if j&32==0{goto o
}
if l3!=0{goto p
}
L= *_i32(a,uint32(c)+4)
x=Fn14067(m,L,0,1)
a=m.M
*_i64(a,uint32(b)+120)=x
if x!= -1{goto b
}
N= *(*int32)(unsafe.Add(a,_consts[9]))
if N!=70{goto b
}
O= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+100)=O|1
P= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=P& -33
b:return b
e:y=Fn11413(m,168)
a=m.M
z=m.ExcPending
if z==0{e=y
goto f
}
a:return 0
g:d= *_i32(a,uint32(c))
if d!=0{goto q
}
o=k
r:p=Fn14066(m,o,c+24)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(c)+8)
if p!=0{goto s
}
q=4
t:i=H&-5|q
*_i32(a,uint32(c)+8)=i
if p!=0{j=i
goto c
}
r=i
goto h
q:D= *_i32(a,uint32(d)+68)
if D<0{goto u
}
F=Fn37920(m,d)
a=m.M
l= *_i32(a,uint32(d)+56)
if F==0{f=l
goto d
}
Fn37921(m,d)
a=m.M
f=l
d:if f<0{goto v
}
n=f
w:o=n
goto r
u:E= *_i32(a,uint32(d)+56)
f=E
goto d
v: *(*int32)(unsafe.Add(a,_consts[9]))=8
n= -1
goto w
s:q=0
goto t
i:s=2
goto j
k:u=32
goto l
m:v=t
goto n
o: *_i64(a,uint32(b)+120)= -1
K= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+100)=K|1
return b
p: *_i64(a,uint32(b)+120)=0
return b
}
func Fn11291(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,w,c,j,k,l,n,x,y,o,z,A,B,d,C,D int32
var p,E,F,G,H,g,q,I,r,s,t,J,K,u,L,N int32
var O,e,P,Q,v,R,S,T,U,b int32
var V,W,h,X,Y,i int64
f=0
w=m.G0
c=w-32
m.G0=c
j= *_i32(a,uint32(l0)+116)
if j==f{b=f
goto a
}
k= *_i32(a,uint32(j)+20)
if k==0{b=f
goto a
}
l=8512599
n=8863402
x= *_i32(a,uint32(k)+8)
y=Fn37997(m,l)
a=m.M
o=Fn13251(m,x,l,y)
a=m.M
if o==0{goto c
}
z= *_i32(a,uint32(o))
A=Fn37997(m,n)
a=m.M
B=Fn13251(m,z,n,A)
a=m.M
d=B
d:if d!=0{goto e
}
f:g=0
q= *_i32(a,uint32(l0)+116)
if q!=0{goto g
}
r=g
h:s=8512599
t=8863572
J= *_i32(a,uint32(r)+8)
K=Fn37997(m,s)
a=m.M
u=Fn13251(m,J,s,K)
a=m.M
if u==0{goto i
}
L= *_i32(a,uint32(u))
N=Fn37997(m,t)
a=m.M
O=Fn13251(m,L,t,N)
a=m.M
e=O
j:if e==0{b=g
goto a
}
P=int32(*_u8(a,uint32(e)+8))
if P==4{goto k
}
Y=Fn13641(m,e,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
i=Y
l:if 2147483647<=uint64(i-1){goto m
}
*_u32(a,uint32(l2)+16)=uint32(i)
U= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=U|64
b=g
a:m.G0=c+32
return b
c:d=0
goto d
e:C=int32(*_u8(a,uint32(d)+8))
if C==4{goto n
}
W=Fn13641(m,d,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
h=W
o:if 2147483647<=uint64(h-1){goto p
}
*_u32(a,uint32(l2)+12)=uint32(h)
H= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=H|32
goto f
n:V= *_i64(a,uint32(d))
h=V
goto o
b:return 0
p:p= -1
E=int32(*_u8(a,uint32(l1)+4))
if E&4==0{b=p
goto a
}
*_i32(a,uint32(c)+16)=2147483647
F=Fn13852(m,0,9101619,c+16)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
*_i32(a,uint32(l1)+60)=F
b=p
goto a
g:I= *_i32(a,uint32(q)+20)
r=I
goto h
i:e=0
goto j
k:X= *_i64(a,uint32(e))
i=X
goto l
m:v= -1
R=int32(*_u8(a,uint32(l1)+4))
if R&4==0{b=v
goto a
}
*_i32(a,uint32(c))=2147483647
S=Fn13852(m,0,9101669,c)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
*_i32(a,uint32(l1)+60)=S
b=v
goto a
}
func Fn11320(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,c,n,z,i,t,A,B,C,D,E,F,G,H,I,u int32
var f,o,J,K,L,N,O,e,p,g,P,q,Q,v,R,h int32
var S,r,T,U,j,V,W,w,X,Y,b int32
var Z,aa,k,ab,x,ac,l,ad int64
var d,ae,s float64
y=m.G0
c=y-16
m.G0=c
n=int32(*_u8(a,uint32(l1)+8))
if base.B2i32(n!=253)&base.B2i32(n!=7)==0{goto h
}
h= -1
if l3==0{b=h
goto a
}
if n!=6{b=h
goto a
}
S=int32(*_u8(a,uint32(l2)+8))
switch S-4{case 0:goto i
default:b=h
case 2:goto j
}
a:m.G0=c+16
return b
c:b= -1
goto a
h:z=m.G0
i=z-16
m.G0=i
t= -1
A=int32(*_u8(a,uint32(l2)+8))
switch A-2{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
default:p=t
}
e:m.G0=i+16
if p!=0{goto c
}
g= *_i32(a,uint32(c)+12)
if g==0{goto c
}
P=int32(*_u8(a,uint32(g)+8))
if P==254{goto c
}
q= *_i32(a,uint32(g))
Q= *_i32(a,uint32(g)+4)
v= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l0)+8)=v
*_i32(a,uint32(l0)+4)=Q
*_i32(a,uint32(l0))=q
if v&65280!=0{goto p
}
q:b=0
goto a
b: *_i32(a,uint32(c+12))=e
p=0
goto e
o:u= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l2))
o=int32(*_i8(a,uint32(f)+20))
if 57<o{goto d
}
J= *_i32(a,uint32(f)+16)
if o<=47{goto r
}
s:L=Fn13343(m,f+20,J,i+8)
a=m.M
if L==0{goto d
}
ab= *_i64(a,uint32(i)+8)
N=Fn13327(m,u,ab)
a=m.M
e=N
goto b
n:d= *_f64(a,uint32(l2))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(d)<<1){goto t
}
if base.F64_lt(d,float64(-9.223372036854776e+18))|base.F64_ge(d,float64(9.223372036854776e+18))!=0{goto u
}
s=d
k=base.I64_trunc_sat_f64_s(d)
f:if base.F64_ne(s,base.F64_convert_i64_s(k))!=0{p=t
goto e
}
H= *_i32(a,uint32(l1))
I=Fn13327(m,H,k)
a=m.M
e=I
goto b
m:F= *_i32(a,uint32(l1))
Z= *_i64(a,uint32(l2))
G=Fn13327(m,F,Z)
a=m.M
e=G
goto b
l:D= *_i32(a,uint32(l1))
E=Fn13327(m,D,1)
a=m.M
e=E
goto b
k:B= *_i32(a,uint32(l1))
C=Fn13327(m,B,0)
a=m.M
e=C
goto b
t:s=d
k=0
goto f
u:aa=Fn13721(m,d)
a=m.M
ae= *_f64(a,uint32(l2))
s=ae
k=aa
goto f
d:O=Fn13325(m,u,f)
a=m.M
e=O
goto b
r:if o!=45{goto d
}
K=int32(*_u8(a,uint32(f)+21))
if uint32((K-58)&255)<246{goto d
}
goto s
p:R= *_i32(a,uint32(q))
*_i32(a,uint32(q))=R+1
goto q
g:if l<0{goto c
}
w= *_i32(a,uint32(l1))
ad=int64(*_u32(a,uint32(w)+16))
if uint64(ad)<=uint64(l){goto c
}
X=int32(*_u8(a,uint32(w+base.I32_wrap_i64(l)+20)))
Y= *_i32(a,uint32(X<<2)+uint32(_consts[58]))
*_i32(a,uint32(l0)+8)=6
*_i32(a,uint32(l0))=Y
b=0
goto a
j:r= *_i32(a,uint32(l2))
T=int32(*_i8(a,uint32(r)+20))
if 57<T{b=h
goto a
}
U= *_i32(a,uint32(r)+16)
j=0
V=Fn13637(m,r+20,U,c,j,j,j,j)
a=m.M
W=m.ExcPending
if W!=0{goto v
}
if V!=4{b=h
goto a
}
ac= *_i64(a,uint32(c))
l=ac
goto g
i:x= *_i64(a,uint32(l2))
*_i64(a,uint32(c))=x
l=x
goto g
v:return 0
}
func Fn11825(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var f,d,e,g,b,h,i,j,k,a int32
_=j
f=m.G0
d=f-16
m.G0=d
switch l1-321{case 0:goto f
case 1:goto g
case 2:a=32
goto a
case 3:goto h
case 4:goto i
case 5:goto j
case 6:goto k
case 7:goto l
case 8:goto m
case 9:goto n
default:}
e:if 4<=uint32(l0){goto b
}
g= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[59])))
b=g
c: *(*int32)(unsafe.Add(c,uint32(d)+4))=b
h= *(*int32)(unsafe.Add(c,uint32(l1<<2)+uint32(_consts[60])))
*(*int32)(unsafe.Add(c,uint32(d)))=h
i= *(*int32)(unsafe.Add(c,_consts[61]))
j=Fn11991(m,i,0,8620002,d)
c=m.M
k=m.ExcPending
if k!=0{goto o
}
a=0
a:m.G0=d+16
return a
b:b=8806881
goto c
h:e=4
if l0!=e{a=e
goto a
}
goto b
d:b=8494452
goto c
k:switch l0{case 0,3:a=4096
goto a
case 1:b=9001613
goto c
case 2:goto d
default:goto b
}
l:switch l0{case 0,3:a=2048
goto a
case 1:b=9001613
goto c
case 2:goto d
default:goto b
}
m:switch l0{case 0,3:a=1024
goto a
case 1:b=9001613
goto c
case 2:goto d
default:goto b
}
f:if 2<=uint32(l0){goto e
}
a=16
goto a
g:if 2<=uint32(l0){goto e
}
a=64
goto a
n:switch l0{case 0,3:a=128
goto a
case 1:b=9001613
goto c
case 2:goto d
default:goto b
}
i:if l0==4{goto b
}
a=2
goto a
j:if l0==4{goto b
}
a=1
goto a
o:return 0
}
func Fn12092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,b,q,h,c,d,g,r,i,s,t,u,v,f,j,w int32
var x,y,z,k,A,l,B,C,D,n,E,F,G,e,H,o int32
var I,J,K int32
var L int64
p=m.G0
b=p-16
m.G0=b
q=int32(*_u8(a,uint32(l1)+8))
if q==10{goto d
}
c=l1
d=0
e:g= *_i32(a,uint32(c))
r= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=g
if i&65280!=0{goto f
}
g:t= *_i32(a,uint32(l0))
u=Fn12091(m,t,b,l3)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
f= *_i32(a,uint32(l0))
j=f+8
if u!=0{goto h
}
z=int32(*_u8(a,uint32(b)+9))
if z==0{goto c
}
k= *_i32(a,uint32(b))
A= *_i32(a,uint32(k))
l=A-1
*_i32(a,uint32(k))=l
if l!=0{goto c
}
B= *_i32(a,uint32(b))
Fn13802(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
c:if l2&6==0{goto a
}
if d!=0{goto i
}
G=int32(*_u8(a,uint32(c)+9))
if G==0{goto a
}
e= *_i32(a,uint32(c))
H= *_i32(a,uint32(e))
o=H-1
*_i32(a,uint32(e))=o
if o==0{goto j
}
J= *_i32(a,uint32(e)+4)
if J&-1008!=0{goto a
}
Fn13207(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
a:m.G0=b+16
return j
d:h= *_i32(a,uint32(l1))
c=h+8
d=h
goto e
f:s= *_i32(a,uint32(g))
*_i32(a,uint32(g))=s+1
goto g
b:return 0
h:w=int32(*_u8(a,uint32(f)+17))
if w!=0{goto k
}
l:L= *_i64(a,uint32(b)+4)
*_i64(a,uint32(f)+12)=L
y= *_i32(a,uint32(b))
*_i32(a,uint32(f)+8)=y
goto c
k:x= *_i32(a,uint32(j))
*_i32(a,uint32(l4))=x
goto l
i:D= *_i32(a,uint32(d))
n=D-1
*_i32(a,uint32(d))=n
if n!=0{goto a
}
Fn13803(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
Fn11458(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto a
j:Fn13802(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto a
goto a
}
func Fn12156(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,t,d,u,b,e,i,v,f,w,x,y,z,A,j,c int32
var B,k,g,C,l,D,n,o,p,q,E,F,r,G,H,I int32
var J,s int32
_=H
h= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(l1)+8)
d=l0+t
u=int32(*_u8(a,uint32(d)+8))
if u==6{goto b
}
*_i32(a,uint32(l0))=l1
E=int32(*_u8(a,uint32(d)+8))
if E==0{goto c
}
r=d
d:G= *_i32(a,uint32(l1)+12)
H=Fn13677(m,l0+G,h,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0))
s=J
e:return s+28
b:b= *_i32(a,uint32(h))
e= *_i32(a,uint32(d))
i= *_i32(a,uint32(e)+16)
if i==0{goto f
}
y= *_i32(a,uint32(e)+4)
z= *_i32(a,uint32(b)+4)
A= *_i32(a,uint32(b)+16)
j=A+i
c=Fn11462(m,(j+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(c)+16)=j
*_i64(a,uint32(c)+8)=0
*_i32(a,uint32(c))=1
k=c+20
g= *_i32(a,uint32(b)+16)
if g!=0{goto g
}
h:C= *_i32(a,uint32(e)+16)
l=C+1
if l!=0{goto i
}
j: *_i32(a,uint32(c)+4)=y&z&512|22
D= *_i32(a,uint32(l1)+12)
n=l0+D
*_i32(a,uint32(n))=c
o=n
k:p=o
q=262
l: *_i32(a,uint32(p)+8)=q
s=l1
goto e
f:v= *_i32(a,uint32(l1)+12)
f=l0+v
*_i32(a,uint32(f))=b
w=int32(*_u8(a,uint32(b)+4))
if w&64!=0{p=f
q=6
goto l
}
x= *_i32(a,uint32(b))
*_i32(a,uint32(b))=x+1
o=f
goto k
a:return 0
g:base.MemoryCopy(m,k,b+20,g)
goto h
i:base.MemoryCopy(m,k+g,e+20,l)
goto j
c:Fn12086(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
r=28089048
goto d
}
func Fn12160(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,t,d,u,b,e,i,v,f,w,x,y,z,A,j,c int32
var B,k,g,C,l,D,n,o,p,q,E,F,r,G,H,I int32
var J,s int32
_=H
h= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(l1)+4)
d=l0+t
u=int32(*_u8(a,uint32(d)+8))
if u==6{goto b
}
*_i32(a,uint32(l0))=l1
E=int32(*_u8(a,uint32(d)+8))
if E==0{goto c
}
r=d
d:G= *_i32(a,uint32(l1)+12)
H=Fn13677(m,l0+G,r,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0))
s=J
e:return s+28
b:b= *_i32(a,uint32(h))
e= *_i32(a,uint32(d))
i= *_i32(a,uint32(e)+16)
if i==0{goto f
}
y= *_i32(a,uint32(b)+4)
z= *_i32(a,uint32(e)+4)
A= *_i32(a,uint32(b)+16)
j=A+i
c=Fn11462(m,(j+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(c)+16)=j
*_i64(a,uint32(c)+8)=0
*_i32(a,uint32(c))=1
k=c+20
g= *_i32(a,uint32(e)+16)
if g!=0{goto g
}
h:C= *_i32(a,uint32(b)+16)
l=C+1
if l!=0{goto i
}
j: *_i32(a,uint32(c)+4)=y&z&512|22
D= *_i32(a,uint32(l1)+12)
n=l0+D
*_i32(a,uint32(n))=c
o=n
k:p=o
q=262
l: *_i32(a,uint32(p)+8)=q
s=l1
goto e
f:v= *_i32(a,uint32(l1)+12)
f=l0+v
*_i32(a,uint32(f))=b
w=int32(*_u8(a,uint32(b)+4))
if w&64!=0{p=f
q=6
goto l
}
x= *_i32(a,uint32(b))
*_i32(a,uint32(b))=x+1
o=f
goto k
a:return 0
g:base.MemoryCopy(m,k,e+20,g)
goto h
i:base.MemoryCopy(m,k+g,b+20,l)
goto j
c:Fn12084(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
r=28089048
goto d
}
func Fn12341(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,k,l,x,y,d,z,e,n,o,A,f,p,g int32
var q,B,C,b,D,E,F,G,c,H,h,I,J,i,r,K int32
var L,j,N,s,O,t,P,Q,R,S int32
_=F
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
m.G0=w-32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+8)
l=l0+k
x=int32(*_u8(a,uint32(l)+8))
if x==0{goto f
}
d=l
g:z= *_i32(a,uint32(l1)+4)
e=l0+z
n=int32(*_u8(a,uint32(e)+8))
if n==12{goto h
}
f=e
p=n
i:if p&255!=10{b=f
goto b
}
g= *_i32(a,uint32(f))
q=g+8
B= *_i32(a,uint32(g)+24)
if B==0{b=q
goto b
}
Fn12339(m,g,d,l1,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=q
j:H=int32(*_u8(a,uint32(l1)+27))
if H==0{goto c
}
h= *_i32(a,uint32(c))
I= *_i32(a,uint32(c)+4)
J= *_i32(a,uint32(l1)+12)
i=l0+J
r= *_i32(a,uint32(c)+8)
*_i32(a,uint32(i)+8)=r
*_i32(a,uint32(i)+4)=I
*_i32(a,uint32(i))=h
if r&65280==0{goto c
}
K= *_i32(a,uint32(h))
*_i32(a,uint32(h))=K+1
c:L= *_i32(a,uint32(l1)+4)
j=l0+L
N=int32(*_u8(a,uint32(j)+9))
if N==0{goto d
}
s= *_i32(a,uint32(j))
O= *_i32(a,uint32(s))
t=O-1
*_i32(a,uint32(s))=t
if t!=0{goto d
}
P= *_i32(a,uint32(j))
Fn13802(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d:R= *_i32(a,uint32(l0))
S=m.G0
m.G0=S+32
return R+28
e:base.Wasm_trap_unreachable()
for{}
f:Fn12090(m,k,l0)
a=m.M
y=m.ExcPending
if y==0{d=28089048
goto g
}
a:return 0
b:D= *_i32(a,uint32(l1)+16)
E= *_i32(a,uint32(D<<2)+uint32(_consts[62]))
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,b,b,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=b
goto j
h:o= *_i32(a,uint32(e))
A=int32(*_u8(a,uint32(o)+8))
f=o
p=A
goto i
}
func Fn12350(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aa,c,e,E,d,q,j,ab,r,s,i,F,t,G,H,I int32
var u,ac,J,K,L,ad,f,ae,af,ag,ah,b,v,ai,N,w int32
var O,k,l,P,aj,ak,Q,x,R,y,n,al,am,an,ao,S int32
var ap,T,aq,U,V,o,ar,W,z,as,at,g int32
var au,X,A,Y,B,p,av,Z,aw,ax,C,ay,h,az,aA,aB int64
var D int64
_=aw
aa=m.G0
c=aa-16
m.G0=c
e=l1
k:E=int32(*_u8(a,uint32(e)+8))
if E!=4{goto l
}
au= *_i64(a,uint32(e))
*_i64(a,uint32(c)+8)=au
f:h= *_i64(a,uint32(c)+8)
an=int32(*_u8(a,uint32(l0)+8))
if an&4!=0{goto m
}
T= *_i32(a,uint32(l0)+16)
aq= *_i32(a,uint32(l0)+12)
U= *_i32(a,uint32(T+(aq|base.I32_wrap_i64(h))<<2))
if U!= -1{goto n
}
g:z=0
o:if z!=0{g=z
goto a
}
aB= *_i64(a,uint32(c)+8)
D=aB
h:as=Fn12072(m,l0,D)
a=m.M
at=m.ExcPending
if at!=0{goto d
}
g=as
a:m.G0=c+16
return g
b:Z= *_i64(a,uint32(b)+8)
if Z==0{goto p
}
C=Z
q:v= *_i32(a,uint32(l0)+16)
ai= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(v+(ai|base.I32_wrap_i64(C))<<2))
if N== -1{goto r
}
w=N+v
O= *_i32(a,uint32(w)+24)
if O==b{y=w
goto i
}
k=w
l=O
s:ay= *_i64(a,uint32(k)+16)
if ay!=C{goto e
}
if l==0{goto e
}
P= *_i32(a,uint32(l)+16)
aj= *_i32(a,uint32(b)+16)
if P!=aj{goto e
}
ak=Fn37983(m,l+20,b+20,P)
a=m.M
if ak==0{y=k
goto i
}
e:Q= *_i32(a,uint32(k)+12)
if Q== -1{goto t
}
x=Q+v
R= *_i32(a,uint32(x)+24)
if R!=b{k=x
l=R
goto s
}
y=x
i:n=y
j:if n!=0{g=n
goto a
}
al=Fn12074(m,l0,b)
a=m.M
am=m.ExcPending
if am!=0{goto d
}
g=al
goto a
u:af=Fn12083(m,l0,e,c,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
switch af-4{case 0:goto v
default:case 2:goto w
}
g=0
goto a
x:ae= *_i32(a,uint32(e))
e=ae+8
goto k
y:d= *_i32(a,uint32(e))
q=int32(*_i8(a,uint32(d)+20))
if 57<q{b=d
goto b
}
j= *_i32(a,uint32(d)+16)
if q<=47{goto z
}
A:r=d+20
s=c+8
i=0
F=int32(*_u8(a,uint32(r)))
t=base.B2i32(F==45)
G=r+t
X=int64(*_i8(a,uint32(G)))
if base.B2i32(1<uint32(j))&base.B2i32(X==48)!=0{f=i
goto c
}
if 19<j-t{f=i
goto c
}
A=X-48
*_i64(a,uint32(s))=A
if F==45{goto B
}
H=1
C:if j!=H{goto D
}
p=A
E:ad=int32(*_u8(a,uint32(r)))
if ad==45{goto F
}
if p<0{f=i
goto c
}
G:f=1
c:if f!=0{goto f
}
b=d
goto b
l:switch E-6{case 0:goto y
default:goto u
case 4:goto x
}
z:if q!=45{b=d
goto b
}
ab=int32(*_u8(a,uint32(d)+21))
if uint32((ab-58)&255)<246{b=d
goto b
}
goto A
B:H=2
goto C
D:I=t^ -1+j
Y=A
u=G+1
H:ac=int32(*_u8(a,uint32(u)))
J=ac-48
if 9<uint32(J&255){f=i
goto c
}
B=Y*10+base.I64_extend_i32_u(J)&255
*_i64(a,uint32(s))=B
K=1
L=I-K
if L!=0{I=L
Y=B
u=u+K
goto H
}
p=B
goto E
F:if p-1<0{f=i
goto c
}
*_i64(a,uint32(s))=0-p
goto G
v:av= *_i64(a,uint32(c))
*_i64(a,uint32(c)+8)=av
goto f
w:ah= *_i32(a,uint32(c))
b=ah
goto b
d:return 0
p:aw=Fn13772(m,b)
a=m.M
ax= *_i64(a,uint32(b)+8)
C=ax
goto q
r:n=0
goto j
t:n=0
goto j
m:az=int64(*_u32(a,uint32(l0)+20))
if uint64(az)<=uint64(h){D=h
goto h
}
ao= *_i32(a,uint32(l0)+16)
S=ao+base.I32_wrap_i64(h)<<4
ap=int32(*_u8(a,uint32(S)+8))
if ap==0{D=h
goto h
}
g=S
goto a
n:V=U
I:o=V+T
aA= *_i64(a,uint32(o)+16)
if aA!=h{goto J
}
ar= *_i32(a,uint32(o)+24)
if ar==0{z=o
goto o
}
J:W= *_i32(a,uint32(o)+12)
if W!= -1{V=W
goto I
}
goto g
goto g
}
func Fn12359(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var i,b,j,k,l,c,n,o,p,f,q,r,s,t,u,v int32
var w,x,y,z,A,B,C,D,E,d,g,F,e,G,H,I int32
var J,h,K,L,N int32
_=B
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=j+1
k= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(k)+20)
c=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,0,l2,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[10]))
if o!=0{goto e
}
v= *_i32(a,uint32(l4)+16)
w= *_i32(a,uint32(v<<2)+uint32(_consts[62]))
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,b,c,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto f
}
g:D=int32(*_u8(a,uint32(l4)+27))
if D==0{goto c
}
E= *_i32(a,uint32(l4)+12)
d=l5+E
g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+8)=g
F= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d)+4)=F
e= *_i32(a,uint32(b))
*_i32(a,uint32(d))=e
if g&65280==0{goto c
}
G= *_i32(a,uint32(e))
*_i32(a,uint32(e))=G+1
c:if b+16==c{goto h
}
i:Fn13803(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0))
h=J-1
*_i32(a,uint32(l0))=h
if h==0{goto j
}
L= *_i32(a,uint32(l0)+4)
if L&-1008!=0{goto b
}
Fn13207(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+32
return
a:return
e:p= *_i32(a,uint32(l0))
f=p-1
*_i32(a,uint32(l0))=f
if f==0{goto k
}
r= *_i32(a,uint32(l0)+4)
if r&-1008!=0{goto d
}
Fn13207(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d:t=int32(*_u8(a,uint32(l4)+27))
if t==0{goto b
}
u= *_i32(a,uint32(l4)+12)
*_i32(a,uint32(l5+u)+8)=0
goto b
k:Fn13596(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto d
f:z= *_i32(a,uint32(l0)+20)
A= *_i32(a,uint32(z)+24)
B=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,b,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto g
h:Fn13803(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto i
j:Fn13596(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
goto b
}
func Fn12442(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,d,g,n,b,o,p,q,h,r,s,t,u,v,f,w int32
var x,i,y,z,e,A,B,C,j,D,E,k,F,c int32
var G,H,I,J int64
l= *_i32(a,uint32(l1)+4)
d=l0+l
g= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l1)+12)
b=g+n
o= *_i32(a,uint32(g)+12)
p= *_i32(a,uint32(o))
q= *_i32(a,uint32(l1)+8)
h=q<<1+6
if int32(uint32(p)>>(uint(h)%32))&3!=0{goto c
}
e= *_i32(a,uint32(d))
A=int32(*_u8(a,uint32(d)+8))
if A==10{goto d
}
J= *_i64(a,uint32(d)+4)
*_i64(a,uint32(b)+4)=J
*_i32(a,uint32(b))=e
c=l1
a:return c+28
c:G= *_i64(a,uint32(d))
r= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=r
*_i64(a,uint32(b))=G
s=int32(*_u8(a,uint32(d)+8))
if s==10{c=l1
goto a
}
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t)+12)
v= *_i32(a,uint32(u))
if int32(uint32(v)>>(uint(h)%32))&2!=0{c=l1
goto a
}
*_i32(a,uint32(l0))=l1
f=Fn11437(m)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i64(a,uint32(f))=111669149697
H= *_i64(a,uint32(b))
x= *_i32(a,uint32(b)+8)
i=0
*_i32(a,uint32(f)+24)=i
*_i32(a,uint32(f)+16)=x
*_i64(a,uint32(f)+8)=H
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=f
Fn13870(m,8,8990083,i)
a=m.M
y=m.ExcPending
if y==0{z= *_i32(a,uint32(l0))
c=z
goto a
}
b:return 0
d:I= *_i64(a,uint32(e)+8)
B= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+8)=B
*_i64(a,uint32(b))=I
C= *_i32(a,uint32(e))
j=C-1
*_i32(a,uint32(e))=j
if j==0{goto e
}
E=int32(*_u8(a,uint32(b)+9))
if E==0{c=l1
goto a
}
k= *_i32(a,uint32(b))
F= *_i32(a,uint32(k))
*_i32(a,uint32(k))=F+1
c=l1
goto a
e:Fn11458(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
c=l1
goto a
}
func Fn12500(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,Y,Z,A,B,C,d,o,aa,D,p,E,g,h,F,ab int32
var ac,G,q,H,r,i,I,e,s,ad,J,t,K,j,k,L int32
var ae,af,N,u,O,v,l,ag,ah,P,f,ai,w,aj,ak,Q int32
var al,am,an,c,n,ao,R,ap,aq,S,T,U,x,ar,y,as int32
var at,b,V,au int32
var W,av,X,aw int64
z=0
Y= *_i32(a,uint32(l0)+40)
Z= *_i32(a,uint32(l1)+12)
A= *_i32(a,uint32(Y+Z))
if A==z{goto j
}
c=A
k:n= *_i32(a,uint32(l1)+16)
ao= *_i32(a,uint32(c)+44)
R=n+ao+3
ap=int32(*_u8(a,uint32(c)))
if ap!=1{goto l
}
U=R
m:x=U<<4
ar= *(*int32)(unsafe.Add(a,_consts[63]))
y= *(*int32)(unsafe.Add(a,_consts[64]))
if uint32(ar-y)<uint32(x){goto n
}
*(*int32)(unsafe.Add(a,_consts[64]))=y+x
b=y
V=z
o: *_i32(a,uint32(b)+28)=n
*_i32(a,uint32(b)+24)=V
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=c
au= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(b)+32)=au
return l1+28
j:B= *(*int32)(unsafe.Add(a,_consts[65]))
C= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(C)+16)
o= *_i32(a,uint32(B)+16)
aa= *_i32(a,uint32(B)+12)
W= *_i64(a,uint32(d)+8)
D= *_i32(a,uint32(o+(aa|base.I32_wrap_i64(W))<<2))
if D== -1{goto p
}
p=D+o
E= *_i32(a,uint32(p)+24)
if E==d{r=p
goto d
}
g=p
h=E
q:av= *_i64(a,uint32(g)+16)
if av!=W{goto a
}
if h==0{goto a
}
F= *_i32(a,uint32(h)+16)
ab= *_i32(a,uint32(d)+16)
if F!=ab{goto a
}
ac=Fn37983(m,h+20,d+20,F)
a=m.M
if ac==0{r=g
goto d
}
a:G= *_i32(a,uint32(g)+12)
if G== -1{goto r
}
q=G+o
H= *_i32(a,uint32(q)+24)
if H!=d{g=q
h=H
goto q
}
r=q
d:i=r
e:if i!=0{P=i
goto f
}
I= *(*int32)(unsafe.Add(a,_consts[65]))
e= *_i32(a,uint32(C)+32)
s= *_i32(a,uint32(I)+16)
ad= *_i32(a,uint32(I)+12)
X= *_i64(a,uint32(e)+8)
J= *_i32(a,uint32(s+(ad|base.I32_wrap_i64(X))<<2))
if J== -1{goto s
}
t=J+s
K= *_i32(a,uint32(t)+24)
if K==e{v=t
goto g
}
j=t
k=K
t:aw= *_i64(a,uint32(j)+16)
if aw!=X{goto b
}
if k==0{goto b
}
L= *_i32(a,uint32(k)+16)
ae= *_i32(a,uint32(e)+16)
if L!=ae{goto b
}
af=Fn37983(m,k+20,e+20,L)
a=m.M
if af==0{v=j
goto g
}
b:N= *_i32(a,uint32(j)+12)
if N== -1{goto u
}
u=N+s
O= *_i32(a,uint32(u)+24)
if O!=e{j=u
k=O
goto t
}
v=u
g:l=v
h:if l!=0{P=l
goto f
}
ag=Fn12470(m,l0,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
return ag
f:f= *_i32(a,uint32(P))
ai=int32(*_u8(a,uint32(f)))
if ai!=2{goto i
}
w= *_i32(a,uint32(f)+36)
if w&1!=0{goto v
}
Q=w
w:if Q!=0{goto i
}
Fn12102(m,f)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
i:am= *_i32(a,uint32(l0)+40)
an= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(am+an))=f
c=f
goto k
p:i=0
goto e
r:i=0
goto e
s:l=0
goto h
u:l=0
goto h
c:return 0
v:aj= *(*int32)(unsafe.Add(a,_consts[12]))
ak= *_i32(a,uint32(aj+w))
Q=ak
goto w
l:aq= *_i32(a,uint32(c)+60)
S= *_i32(a,uint32(c)+20)
if uint32(S)<uint32(n){goto x
}
T=n
y:U=aq+R-T
goto m
x:T=S
goto y
n: *_i32(a,uint32(l0))=l1
as=Fn12045(m,x)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
b=as
V=262144
goto o
}
func Fn12889(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,f,s,t,g,c,u,v,w,d,x,y,z,h int32
var A,i,B,C,j,k,D,E,F,l,n,G,o,H,I,e int32
var b,J int32
_,_=B,E
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(s))
g= *_i32(a,uint32(l1)+16)
c=g&1
u= *_i32(a,uint32(l0)+40)
v= *_i32(a,uint32(f)+20)
w= *_i32(a,uint32(v)+40)
d=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,t,c,u+g&-2)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[10]))
if y!=0{goto f
}
h=int32(*_u8(a,uint32(l1)+27))
if h!=18{goto g
}
if d!=c{goto h
}
B=27830836
C= *(*int32)(unsafe.Add(a,_consts[66]))
j=C-1
*(*int32)(unsafe.Add(a,_consts[66]))=j
k= *_i32(a,uint32(l1)+36)
if j==0{goto i
}
j:D=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if D==1{o=k
goto c
}
e=k
d:b=e
a:J=m.G0
m.G0=J+32
return b
e:base.Wasm_trap_unreachable()
for{}
b:return 0
f:z= *_i32(a,uint32(l0))
b=z
goto a
c:H=Fn12112(m,l0,o)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
e=H
goto d
k:if d==c{goto l
}
E=27830836
F= *(*int32)(unsafe.Add(a,_consts[66]))
l=F-1
*(*int32)(unsafe.Add(a,_consts[66]))=l
n= *_i32(a,uint32(l1)+36)
if l==0{goto m
}
n:G=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if G!=1{e=n
goto d
}
o=n
goto c
g:if h==34{goto k
}
A= *_i32(a,uint32(l1)+12)
if d==c{goto o
}
i=3
p: *_i32(a,uint32(l0+A)+8)=i
b=l1+28
goto a
o:i=2
goto p
h:b=l1+56
goto a
i: *(*int32)(unsafe.Add(a,_consts[66]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
l:b=l1+56
goto a
m: *(*int32)(unsafe.Add(a,_consts[66]))=65536
m.Gophper.Yield(m)
a=m.M
goto n
}
func Fn13008(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,s,b,f,g,h,t,i,u,j,v,w,x,c,y,z int32
var k,A,l,B,C,n,o,D,E,F,p,q,G,r,H,I int32
var d int32
_,_=B,E
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
s= *_i32(a,uint32(l1)+8)
b=l0+s
f=int32(*_u8(a,uint32(b)+8))
if f==7{j=b
goto b
}
if f==10{goto e
}
i=b
f:Fn13006(m,i,e,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=0
g:y= *(*int32)(unsafe.Add(a,_consts[10]))
if y!=0{goto h
}
k=int32(*_u8(a,uint32(l1)+27))
if k!=18{goto i
}
if c!=0{goto j
}
B=27830836
C= *(*int32)(unsafe.Add(a,_consts[66]))
n=C-1
*(*int32)(unsafe.Add(a,_consts[66]))=n
o= *_i32(a,uint32(l1)+36)
if n==0{goto k
}
l:D=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if D==1{r=o
goto c
}
d=o
d:return d
b:v= *_i32(a,uint32(j))
w=Fn13005(m,v,e,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=w
goto g
e:g= *_i32(a,uint32(b))
h=g+8
t=int32(*_u8(a,uint32(g)+16))
if t==7{j=h
goto b
}
i=h
goto f
a:return 0
h:z= *_i32(a,uint32(l0))
return z
c:H=Fn12112(m,l0,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=H
goto d
m:if c==0{goto n
}
E=27830836
F= *(*int32)(unsafe.Add(a,_consts[66]))
p=F-1
*(*int32)(unsafe.Add(a,_consts[66]))=p
q= *_i32(a,uint32(l1)+36)
if p==0{goto o
}
p:G=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if G!=1{d=q
goto d
}
r=q
goto c
i:if k==34{goto m
}
A= *_i32(a,uint32(l1)+12)
if c!=0{goto q
}
l=2
r: *_i32(a,uint32(l0+A)+8)=l
return l1+28
q:l=3
goto r
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[66]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
n:return l1+56
o: *(*int32)(unsafe.Add(a,_consts[66]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn13014(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,e,t,b,f,g,h,u,i,v,j,w,x,y,c,z int32
var A,k,B,l,C,D,n,o,E,F,G,p,q,H,r,I int32
var J,d int32
_,_=C,F
*_i32(a,uint32(l0))=l1
s= *_i32(a,uint32(l1)+4)
e=l0+s
t= *_i32(a,uint32(l1)+8)
b=l0+t
f=int32(*_u8(a,uint32(b)+8))
if f==7{j=b
goto b
}
if f==10{goto e
}
i=b
f:Fn13006(m,i,e,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
g:z= *(*int32)(unsafe.Add(a,_consts[10]))
if z!=0{goto h
}
k=int32(*_u8(a,uint32(l1)+27))
if k!=18{goto i
}
if c!=0{goto j
}
C=27830836
D= *(*int32)(unsafe.Add(a,_consts[66]))
n=D-1
*(*int32)(unsafe.Add(a,_consts[66]))=n
o= *_i32(a,uint32(l1)+36)
if n==0{goto k
}
l:E=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if E==1{r=o
goto c
}
d=o
d:return d
b:w= *_i32(a,uint32(j))
x=Fn13005(m,w,e,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
goto g
e:g= *_i32(a,uint32(b))
h=g+8
u=int32(*_u8(a,uint32(g)+16))
if u==7{j=h
goto b
}
i=h
goto f
a:return 0
h:A= *_i32(a,uint32(l0))
return A
c:I=Fn12112(m,l0,r)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=I
goto d
m:if c==0{goto n
}
F=27830836
G= *(*int32)(unsafe.Add(a,_consts[66]))
p=G-1
*(*int32)(unsafe.Add(a,_consts[66]))=p
q= *_i32(a,uint32(l1)+36)
if p==0{goto o
}
p:H=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if H!=1{d=q
goto d
}
r=q
goto c
i:if k==34{goto m
}
B= *_i32(a,uint32(l1)+12)
if c!=0{goto q
}
l=2
r: *_i32(a,uint32(l0+B)+8)=l
return l1+28
q:l=3
goto r
j:return l1+56
k: *(*int32)(unsafe.Add(a,_consts[66]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
n:return l1+56
o: *(*int32)(unsafe.Add(a,_consts[66]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn13190(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,g,o,d,p,h,q,r,e,i,j,s,t,c int32
var u,v,w,x,y,z,k,A,f,B int32
var C,D,E,F,G,H,I,J int64
l=m.G0
b=l-80
m.G0=b
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=0
if n!=1{goto c
}
h=l0+48
q=Fn11608(m,h,b+32,b+12,b+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto d
}
Fn11603(m,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(c)+72)
if u==0{goto e
}
f:w= *(*int32)(unsafe.Add(a,_consts[68]))
Fn13876(m,w,8992082,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=b+80
return
c:g=1
Fn11502(m,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
p=m.ExcPending
if p==0{goto b
}
a:return
d:e= *_i32(a,uint32(b)+8)
if e!=0{goto g
}
i=9
h:if e!=0{goto i
}
j=12
j:Fn11503(m,i,1,e,j,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
g:i=2
goto h
i:j=0
goto j
k:C= *_i64(a,uint32(b)+72)
*_i64(a,uint32(c)+160)=C
D= *_i64(a,uint32(b)+64)
*_i64(a,uint32(c)+152)=D
E= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c)+144)=E
F= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+136)=F
G= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+128)=G
H= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+120)=H
I= *_i64(a,uint32(b)+12)
*_i64(a,uint32(c)+168)=I
J= *_i64(a,uint32(b)+20)
*_i64(a,uint32(c)+176)=J
y= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+184)=y
z=int32(*_u8(a,uint32(c)+137))
if z!=0{goto l
}
m:f= *_i32(a,uint32(c)+152)
if f==0{goto b
}
B= *_i32(a,uint32(f))
*_i32(a,uint32(f))=B+1
goto b
e:v=int32(*_u8(a,uint32(c)+136))
if v==0{goto k
}
goto f
l:k= *_i32(a,uint32(c)+128)
A= *_i32(a,uint32(k))
*_i32(a,uint32(k))=A+1
goto m
}
func Fn13377(m*base.Module,l0 int32){a:=m.M
var v,w,x,k,l,y,e,n,f,c,o,g,p,q,h,b int32
var z,r,d,A,s,t,i,B,u,j,C,D,E int32
v=m.G0
w=m.G4
if v-w<65536{goto c
}
x=m.G0
m.G0=x-32
k= *_i32(a,uint32(l0)+4)
if k&4194304!=0{goto d
}
if k&16777216==0{goto a
}
j= *_i32(a,uint32(l0))
C=int32(*_u8(a,uint32(j)+4))
if C&64!=0{goto a
}
D= *_i32(a,uint32(j))
*_i32(a,uint32(j))=D+1
a:E=m.G0
m.G0=E+32
return
c:base.Wasm_trap_unreachable()
for{}
d:l= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l))
e=y<<3
n=e|4
f=e+8
c= *(*int32)(unsafe.Add(a,_consts[69]))
o= *_i32(a,uint32(c)+4)
g= *_i32(a,uint32(c))
if uint32(f)<=uint32(o-g){goto e
}
p=e+24
q=o-c
if uint32(q)<uint32(p){goto f
}
h=q
g:b=Fn11462(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(b)+8)=c
*(*int32)(unsafe.Add(a,_consts[69]))=b
*_i32(a,uint32(b)+4)=h+b
r=b+16
*_i32(a,uint32(b))=r+f
d=r
h:if n!=0{goto i
}
j: *_i32(a,uint32(l0))=d
A= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=A&-30408705|5242880
s= *_i32(a,uint32(d))
if s==0{goto a
}
t=d+4
i=t
k:Fn13377(m,i)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
u=i+8
if uint32(u)<uint32(t+s<<3){i=u
goto k
}
goto a
e: *_i32(a,uint32(c))=g+f
d=g
goto h
f:h=p
goto g
b:return
i:base.MemoryCopy(m,d,l,n)
goto j
}
func Fn13452(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,e,n,o,x,g,h,p,y,q,z,A,B,d,r,i int32
var s,t,j,b,C,c,u,D,k,f,v,E,F,G,H int32
var l int64
w=m.G0
e=w-16
m.G0=e
n= *(*int32)(unsafe.Add(a,_consts[46]))
o= *_i32(a,uint32(l1)+312)
if o==0{goto e
}
x= *_i32(a,uint32(l1)+328)
g=x
h=o-1
f:p= *_i32(a,uint32(g))
y=base.B2i32(p==n)
if p==n{goto g
}
if h!=0{g=g+4
h=h-1
goto f
}
g:q=y
h:if q==0{goto i
}
G= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(e))=G
Fn13872(m,1,8930747,e)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
e:q=0
goto h
i:z=int32(*_u8(a,uint32(l1)))
if z==1{goto j
}
d= *(*int32)(unsafe.Add(a,_consts[69]))
r= *_i32(a,uint32(d)+4)
i= *_i32(a,uint32(d))
if 24<=uint32(r-i){goto k
}
s=40
t=r-d
if uint32(t)<=uint32(s){goto l
}
j=t
m:b=Fn11462(m,j)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
*_i32(a,uint32(b)+8)=d
*(*int32)(unsafe.Add(a,_consts[69]))=b
*_i32(a,uint32(b)+4)=b+j
*_i32(a,uint32(b))=b+40
c=b+16
d: *_i32(a,uint32(l1)+284)=c
l=0
*_i64(a,uint32(c)+16)=l
*_i64(a,uint32(c)+8)=l
*_i64(a,uint32(c))=l
u=Fn13251(m,l1+48,8640295,11)
a=m.M
if u!=0{goto n
}
k=0
o: *_i32(a,uint32(c))=k
f= *_i32(a,uint32(l1)+296)
if f==3895{goto a
}
if f==0{goto a
}
if f==9846{goto a
}
v= *_i32(a,uint32(l1)+8)
if v==0{goto b
}
E= *_i32(a,uint32(v)+296)
if E!=f{goto b
}
F= *_i32(a,uint32(k)+12)
if F!=l1{goto b
}
a: *_i32(a,uint32(l1)+296)=9846
b:m.G0=e+16
return 0
j:A=Fn11413(m,24)
a=m.M
B=m.ExcPending
if B==0{c=A
goto d
}
c:return 0
k: *_i32(a,uint32(d))=i+24
c=i
goto d
l:j=s
goto m
n:D= *_i32(a,uint32(u))
k=D
goto o
}
func Fn13689(m*base.Module,l0 float64,l1 int32)int32{a:=m.M
var F,b,q,G,H,h,I,J,r,s,t,u,v,w,x,K int32
var L,c,d,N,i,O,e,P,j,k,l,n,y,z,A,o int32
var B,f,g,Q,C,p int32
var R int64
var D,E float64
_=K
F=m.G0
b=F-1104
m.G0=b
q=l1+20
G=int32(*_i8(a,uint32(l1)+20))
if 57<G{goto e
}
H= *_i32(a,uint32(l1)+16)
h=0
I=Fn13637(m,q,H,b+8,b,h,h,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
switch I-4{case 0:goto f
case 1:goto g
default:}
e:v=1
w= *(*int32)(unsafe.Add(a,_consts[70]))
if uint32(w)<=uint32(v){goto h
}
x=w
i:K=Fn13800(m,l0,x,46,69,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=Fn37997(m,b+16)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
i=d+20
if c!=0{goto j
}
k: *_i32(a,uint32(d)+4)=534
O=0
*_u8(a,uint32(c+i))=uint8(O)
if l1==d{g=0
goto b
}
e= *_i32(a,uint32(l1)+16)
P=base.B2i32(uint32(c)<uint32(e))
if uint32(c)<uint32(e){goto l
}
j=e
m:k=0
if j==k{f=k
goto c
}
l=i
n=q
y=j
n:z=int32(*_u8(a,uint32(l)))
A=int32(*_u8(a,uint32(n)))
if z==A{goto o
}
f=z-A
c:if f!=0{g=f
goto b
}
g=base.B2i32(uint32(e)<uint32(c))-P
b: *_i32(a,uint32(d))=0
Fn11415(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
C=0
p=base.B2i32(C<g)-base.B2i32(g<C)
d:m.G0=b+1104
return p
g:E= *_f64(a,uint32(b))
if base.F64_lt(l0,E)!=0{goto p
}
t=1
q:if base.F64_ne(l0,E)!=0{goto r
}
u=0
s:p=u
goto d
f:R= *_i64(a,uint32(b)+8)
D=base.F64_convert_i64_s(R)
if base.F64_lt(l0,D)!=0{goto t
}
r=1
u:if base.F64_ne(l0,D)!=0{goto v
}
s=0
w:p=s
goto d
a:return 0
t:r= -1
goto u
v:s=r
goto w
p:t= -1
goto q
r:u=t
goto s
h:x=v
goto i
j:base.MemoryCopy(m,i,b+16,c)
goto k
l:j=c
goto m
o:o=1
B=y-o
if B!=0{l=l+o
n=n+o
y=B
goto n
}
f=k
goto c
}
func Fn13851(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,c,t,u,h,v,i,j,k,b,d,w,x,y int32
var g,z,A,e,B,l,n,o,p,C,D,f int32
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
c=s-16
m.G0=c
*_i64(a,uint32(c)+8)=0
t= *(*int32)(unsafe.Add(a,_consts[71]))
m.T0[t].(func(*base.Module,int32,int32,int32))(m,c+8,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
h= *_i32(a,uint32(c)+8)
if h==0{goto f
}
i= *_i32(a,uint32(h)+16)
if l0==0{j=i
goto c
}
if uint32(i)<=uint32(l0){j=i
goto c
}
*_i32(a,uint32(h)+16)=l0
j=l0
c:k=0
*_u8(a,uint32(j+h)+20)=uint8(k)
b= *_i32(a,uint32(c)+8)
if b==k{f=k
goto a
}
d= *_i32(a,uint32(b)+16)
w= *_i32(a,uint32(c)+12)
if uint32(w)<=uint32(d){goto g
}
x=int32(*_u8(a,uint32(b)+4))
if x&64!=0{goto d
}
y= *_i32(a,uint32(b))
if y!=1{goto d
}
g=Fn11467(m,b,1,d,24)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=d
A= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=A& -513
f=g
a:m.G0=c+16
return f
e:base.Wasm_trap_unreachable()
for{}
b:return 0
f:v= *(*int32)(unsafe.Add(a,_consts[57]))
f=v
goto a
g:f=b
goto a
d:e=Fn11462(m,(d+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
l= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(l){goto h
}
n=l
i:o=n+1
if o!=0{goto j
}
k:C=int32(*_u8(a,uint32(b)+4))
if C&64!=0{f=e
goto a
}
D= *_i32(a,uint32(b))
*_i32(a,uint32(b))=D-1
f=e
goto a
h:n=d
goto i
j:p=20
base.MemoryCopy(m,e+p,b+p,o)
goto k
}
func Fn14011(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,d,l,n,o,p,b,i,f,g,e,s,j,q,c int32
var h,r int64
k=33
if l2&k==k{goto d
}
d=l2
e:if d&1327360!=0{goto b
}
l=3
n=d&l
if n==l{goto b
}
if n==0{goto b
}
if d&16==0{goto f
}
b: *(*int32)(unsafe.Add(a,_consts[9]))=28
c= -1
a:return c
f:if l1&4!=0{goto g
}
o=l1
h:if o==0{goto i
}
if l0==0{goto j
}
p=l0+24
if uint32(p)<uint32(l0){goto k
}
b=Fn38022(m,p)
a=m.M
if b==0{goto l
}
*_i32(a,uint32(b)+16)=l0
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=l1
i=b+24
if d&32==0{goto m
}
if l0==0{goto c
}
base.MemoryFill(m,i,int32(0),l0)
c:c=i
goto a
d:d=l2&-4|2
goto e
g:o=0
goto h
i: *(*int32)(unsafe.Add(a,_consts[9]))=28
c= -1
goto a
j: *(*int32)(unsafe.Add(a,_consts[9]))=28
c= -1
goto a
k: *(*int32)(unsafe.Add(a,_consts[9]))=48
c= -1
goto a
l: *(*int32)(unsafe.Add(a,_consts[9]))=48
c= -1
goto a
m:f=l0
g=i
h=0
n:e=Fn37739(m,l3,g,f,h)
a=m.M
if e<0{goto o
}
if e==0{goto c
}
j=f-e
q=g+e
r=h+base.I64_extend_i32_u(e)
p:if j!=0{f=j
g=q
h=r
goto n
}
goto c
o:s= *(*int32)(unsafe.Add(a,_consts[9]))
if s==27{j=f
q=g
r=h
goto p
}
Fn38023(m,b)
a=m.M
c= -1
goto a
}
func Fn14121(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,e,f,c,d,h,i,q int64
var k,l,n,r,g,s,t,o,p int32
j=0
if 62<uint32(l0-1){goto a
}
if l1==0{goto d
}
switch l0-9{case 0,10:goto a
default:}
d:if l2!=0{goto e
}
f:if l1==0{goto g
}
l=136
n=l0*l
base.MemoryCopy(m,n+28142480,l1,l)
r= *_i32(a,uint32(l1))
if r==10088{goto h
}
i:g=28142752
b=1
e=j
f=j
j:s= *_i32(a,uint32(g-136))
switch s{case 0:c=e
d=f
goto b
case 1:goto k
default:}
c=e
d=int64(1)<<(uint(b)%64)|f
b:if b!=63{goto l
}
q= *(*int64)(unsafe.Add(a,_consts[73]))
m.Gophper.Sig_watch(m,q&(c^-1)|d,c)
a=m.M
o= *(*int32)(unsafe.Add(a,_consts[74]))
if o!=9984{goto m
}
p=0
n:return p
a: *(*int32)(unsafe.Add(a,_consts[9]))=28
return-1
e:k=136
base.MemoryCopy(m,l2,l0*k+28142480,k)
goto f
g:return 0
h: *_i32(a,uint32(n)+uint32(_consts[72]))=1
goto i
k:c=e|int64(1)<<(uint(b)%64)
d=f
goto b
l:t= *_i32(a,uint32(g))
switch t{case 0:h=c
i=d
goto c
case 1:goto o
default:}
h=c
i=int64(2)<<(uint(b)%64)|d
c:g=g+272
b=b+2
e=h
f=i
goto j
o:h=c|int64(2)<<(uint(b)%64)
i=d
goto c
m: *(*int32)(unsafe.Add(a,_consts[74]))=9984
*(*int32)(unsafe.Add(a,_consts[75]))=o
p=0
goto n
}
func Fn14504(m*base.Module,l0 int32){a:=m.M
var g,b,h,t,i,j,k,e,l,A,n,o,d,f,p,q int32
var B,u,v,C,D,r,w,c,x,E,F,s,y,G,z int32
var H int64
g= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(l0)+16)
if uint32(b)<uint32(g){goto c
}
c=b
x=0
d: *_i32(a,uint32(l0)+12)=x
E= *_i32(a,uint32(l0)+24)
if E!=0{goto e
}
f:s= *_i32(a,uint32(l0)+36)
if c!=0{goto g
}
if 0<s{goto h
}
i:G= *_i32(a,uint32(l0)+32)
if G<=0{goto a
}
*_i32(a,uint32(l0)+32)=0
a:z=0
*_i32(a,uint32(l0)+16)=z
*_i32(a,uint32(l0)+24)=z
return
c:h= *_i32(a,uint32(l0)+4)
t=2
i=h+g<<(uint(t)%32)
j=h+b<<(uint(t)%32)
k= *_i32(a,uint32(l0)+32)
if k==0{d=j
f=b
goto b
}
if base.B2i32(0<k)&base.B2i32(k<b)!=0{d=j
f=b
goto b
}
e=j
l=b
j:A= *_i32(a,uint32(e))
if A!=32{d=e
f=l
goto b
}
n=l+1
*_i32(a,uint32(l0)+16)=n
o=e+4
if uint32(o)<uint32(i){e=o
l=n
goto j
}
d=o
f=n
b:if uint32(d)<uint32(i){goto k
}
r=f
w=g
l:c=r
x=w-r
goto d
k:p=d
q=h
m:B= *_i32(a,uint32(p))
*_i32(a,uint32(q))=B
u=4
v=p+u
if uint32(v)<uint32(i){p=v
q=q+u
goto m
}
C= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(l0)+16)
r=D
w=C
goto l
e:F= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+36)=F
H= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+28)=H
*_i32(a,uint32(l0)+48)= -1
*_i64(a,uint32(l0)+40)= -1
goto f
g:if c<s{goto n
}
o:y= *_i32(a,uint32(l0)+32)
if y<=c{goto a
}
*_i32(a,uint32(l0)+32)=y-c
goto a
n: *_i32(a,uint32(l0)+36)=s-c
goto o
h: *_i32(a,uint32(l0)+36)=0
goto i
}
func Fn15009(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,y,b,n,f,z,A,B,g,C,h,o,D,p,c int32
var q,E,r,i,d,e,F,G,j,H,s,t,u,v,k,l int32
var I int32
w=m.G0
x=m.G4
if w-x<65536{goto c
}
y=m.G0
m.G0=y-32
b= *_i32(a,uint32(l0)+28)
n= *_i32(a,uint32(b)+56)
if n==0{goto d
}
h=n
e:o= *_i32(a,uint32(b)+44)
if o==0{goto f
}
c=o
g:if uint32(c)<=uint32(l2){goto h
}
r= *_i32(a,uint32(b)+52)
i=c-r
if uint32(i)<uint32(l2){goto i
}
d=l2
j:if d!=0{goto k
}
l:if uint32(i)<uint32(l2){goto m
}
j=0
H= *_i32(a,uint32(b)+52)
s=H+d
t= *_i32(a,uint32(b)+44)
if s!=t{goto n
}
u=j
o: *_i32(a,uint32(b)+52)=u
v= *_i32(a,uint32(b)+48)
if uint32(t)<=uint32(v){k=j
goto a
}
*_i32(a,uint32(b)+48)=v+d
k=j
a:l=k
b:I=m.G0
m.G0=I+32
return l
c:base.Wasm_trap_unreachable()
for{}
d:f=1
z= *_i32(a,uint32(l0)+40)
A= *_i32(a,uint32(b)+40)
B= *_i32(a,uint32(l0)+32)
g=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,z,f<<(uint(A)%32),f)
a=m.M
C=m.ExcPending
if C!=0{goto p
}
*_i32(a,uint32(b)+56)=g
if g==0{k=f
goto a
}
h=g
goto e
p:return 0
f: *_i64(a,uint32(b)+48)=0
D= *_i32(a,uint32(b)+40)
p=int32(1)<<(uint(D)%32)
*_i32(a,uint32(b)+44)=p
c=p
goto g
h:if c!=0{goto q
}
r:q=0
*_i32(a,uint32(b)+52)=q
E= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+48)=E
l=q
goto b
q:base.MemoryCopy(m,h,l1-c,c)
goto r
i:d=i
goto j
k:base.MemoryCopy(m,h+r,l1-l2,d)
goto l
m:e=l2-d
if e!=0{goto s
}
t: *_i32(a,uint32(b)+52)=e
G= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+48)=G
l=0
goto b
s:F= *_i32(a,uint32(b)+56)
base.MemoryCopy(m,F,l1-e,e)
goto t
n:u=s
goto o
}
func Fn15029(m*base.Module,l0 int32)int32{a:=m.M
var d,s,t,u,v,e,w,j,x,f,y,k,l,n,g,z int32
var A,h,i,B,o,p,q,r,C,D,E,F,G,H,I,J int32
var K,L,b,N,O,P,c int32
d=0
c:s= *_i32(a,uint32(l0)+52)
switch s{case 0:goto f
case 1:goto g
case 2:goto h
default:}
Fn15027(m,l0,-2,8474377)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return-1
i:return c
b:goto i
d:b=0
N= *_i32(a,uint32(l0))
if N!=0{c=b
goto b
}
O= *_i32(a,uint32(l0)+72)
if O==0{d=b
goto c
}
P= *_i32(a,uint32(l0)+116)
if P!=0{d=b
goto c
}
c=b
goto b
h:I= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+124)=I
J= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+128)=J<<1
K=Fn15030(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K== -1{c= -1
goto b
}
goto d
g:e=0
*(*int32)(unsafe.Add(a,_consts[9]))=e
*_i32(a,uint32(l0)+56)=e
*_i32(a,uint32(l0))=e
w= *_i32(a,uint32(l0)+28)
j=w<<1
x= *_i32(a,uint32(l0)+40)
f=d
j:y= *_i32(a,uint32(l0)+20)
k=1073741824
l=j-f
if uint32(k)<=uint32(l){goto k
}
n=l
l:g=Fn14034(m,y,f+x,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if 0<g{goto m
}
if g<0{goto n
}
*_i32(a,uint32(l0)+72)=1
e:G= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+4)=G
return 0
f:t=Fn15031(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{c= -1
goto b
}
v= *_i32(a,uint32(l0)+52)
if v!=0{goto d
}
return 0
a:return 0
k:n=k
goto l
m:A= *_i32(a,uint32(l0))
h=A+g
*_i32(a,uint32(l0))=h
if uint32(h)<uint32(j){f=h
goto j
}
goto e
n:i= *(*int32)(unsafe.Add(a,_consts[9]))
if i==6{goto o
}
p:o= *(*int32)(unsafe.Add(a,_consts[53]))
if o==0{goto q
}
q=o
r:if uint32(i)<=76{goto s
}
r=0
t:C=int32(*_u16(a,uint32(r<<1)+uint32(_consts[54])))
D= *_i32(a,uint32(q)+20)
E=Fn37851(m,C+26781896,D)
a=m.M
Fn15027(m,l0,-1,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return-1
o: *_i32(a,uint32(l0)+56)=1
B= *_i32(a,uint32(l0))
if B!=0{goto e
}
goto p
q:p=28255024
*(*int32)(unsafe.Add(a,_consts[53]))=p
q=p
goto r
s:r=i
goto t
}
func Fn15058(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,i,j,k,h,l,n,o,p,q,f,r,s,t int32
var u,v,w,x,y,z,A,g,B,C,D,E,F,c int32
_=p
d= -2
if l0==0{c=d
goto a
}
b= *_i32(a,uint32(l0)+32)
if b==0{c=d
goto a
}
e= *_i32(a,uint32(b))
if e!=l0{c=d
goto a
}
i= *_i32(a,uint32(b)+4)
switch i-1{case 0:c= -1
goto a
case 1:goto f
case 2:goto g
case 3:goto h
default:}
c=0
a:return c
c:x= *_i32(a,uint32(b)+12)
y= *_i32(a,uint32(e)+4)
if x!=y{goto i
}
z=Fn15059(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{c= -1
goto a
}
g=3
B= *_i32(a,uint32(b)+12)
if B!=0{c=g
goto a
}
C= *_i32(a,uint32(b)+52)
if uint32(C)<=255{goto j
}
d:E= *_i32(a,uint32(b)+80)
F= *_i32(a,uint32(b)+76)
if E<F{c=g
goto a
}
*_i32(a,uint32(b)+4)=1
return 4
k: *_i32(a,uint32(b)+4)=4
w= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+12)=w
goto c
h:if l1==2{goto c
}
return-1
e:n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(e)+4)
if n!=o{c= -1
goto a
}
p=Fn15059(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
f=2
r= *_i32(a,uint32(b)+12)
if r!=0{c=f
goto a
}
s= *_i32(a,uint32(b)+52)
if uint32(s)<=255{goto l
}
m:u= *_i32(a,uint32(b)+80)
v= *_i32(a,uint32(b)+76)
if u<v{c=f
goto a
}
*_i32(a,uint32(b)+4)=2
return 1
n: *_i32(a,uint32(b)+4)=3
l= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+12)=l
goto e
g:if l1==1{goto e
}
return-1
f:switch l1{case 0:case 1:goto n
case 2:goto k
default:c= -2
goto a
}
j=Fn15059(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j!=0{goto o
}
h= -2
p:return h
b:return 0
o:h=1
goto p
l:t= *_i32(a,uint32(b)+56)
if 0<t{c=f
goto a
}
goto m
i:return-1
j:D= *_i32(a,uint32(b)+56)
if 0<D{c=g
goto a
}
goto d
goto d
}
func Fn15089(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,r,s,t,u,b,v,h,i,j,w,c,x,y,z,e int32
var k,A,l,B,C,D,n,E,F,o,G,H,p,I,q,J int32
var K,L,N,O,f,d,P int32
g=0
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
m.G0=t-32
if 2147483646<uint32(l1){f=g
goto b
}
u= *(*int32)(unsafe.Add(a,_consts[76]))
b=m.T0[u].(func(*base.Module,int32)int32)(m,20)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{f=g
goto b
}
*_i32(a,uint32(b)+12)=3
h=0
*_i32(a,uint32(b)+4)=h
i=l1+1
if l1!=0{goto f
}
j=h
g: *_i32(a,uint32(b)+8)=j
if l1!=0{goto h
}
e=0
*_i32(a,uint32(b))=e
*_i32(a,uint32(b)+16)=e
if l0==e{goto c
}
d=b
d:P=m.G0
m.G0=P+32
return d
e:base.Wasm_trap_unreachable()
for{}
b:d=f
goto d
a:return 0
f:j=i
goto g
c:p=0
I= *_i32(a,uint32(b)+12)
if I==3{goto i
}
q=p
j:J= *_i32(a,uint32(b+q))
K= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[K].(func(*base.Module,int32))(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[N].(func(*base.Module,int32))(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
f=p
goto b
k: *_i32(a,uint32(b))=c
k=0
*_u8(a,uint32(c))=uint8(k)
if l0==k{goto c
}
A= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(b)+4)
if uint32(A-l)<=uint32(l1){goto l
}
n=l
m:if l1!=0{goto n
}
o:F= *_i32(a,uint32(b)+4)
o=F+l1
*_i32(a,uint32(b)+4)=o
G= *_i32(a,uint32(b))
H=0
*_u8(a,uint32(G+o))=uint8(H)
d=b
goto d
h:w= *(*int32)(unsafe.Add(a,_consts[76]))
c=m.T0[w].(func(*base.Module,int32)int32)(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+16)=c
if c!=0{goto k
}
y= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[y].(func(*base.Module,int32))(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=0
goto d
l:B=Fn15090(m,b,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<0{goto c
}
D= *_i32(a,uint32(b)+4)
n=D
goto m
n:E= *_i32(a,uint32(b))
base.MemoryCopy(m,E+n,l0,l1)
goto o
i:q=16
goto j
}
func Fn15090(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,c,e,i,j,k,l,b,n,u,v,w,f,x int32
var o,y,p,z,A,B,C,q,D,g,E,F,d,h,G int32
r=m.G0
s=m.G4
if r-s<65536{goto f
}
t=m.G0
m.G0=t-32
if l0==0{goto g
}
c= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+4)
if uint32(l1)<uint32(c-e){d=0
goto a
}
if uint32(e^2147483647)<=uint32(l1){goto h
}
if uint32(l1)<uint32(c){goto i
}
j=l1+e
k=j+1
if uint32(k)<2147483548{goto j
}
l=k
k:b=l
l:n= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l0)+12)
if u!=3{goto c
}
v= *_i32(a,uint32(l0)+16)
if n==v{goto c
}
w= *(*int32)(unsafe.Add(a,_consts[76]))
f=m.T0[w].(func(*base.Module,int32)int32)(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if f==0{d= -1
goto a
}
o= *_i32(a,uint32(l0))
if o==0{goto d
}
y= *_i32(a,uint32(l0)+4)
p=y+1
if p==0{goto d
}
base.MemoryCopy(m,f,o,p)
d:z= *_i32(a,uint32(l0)+16)
A= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[A].(func(*base.Module,int32))(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
g=f
m:E= *_i32(a,uint32(l0)+12)
if E==3{goto n
}
o: *_i32(a,uint32(l0)+8)=b
*_i32(a,uint32(l0))=g
F= *_i32(a,uint32(l0)+4)
d=b+(F^ -1)
a:h=d
e:G=m.G0
m.G0=G+32
return h
f:base.Wasm_trap_unreachable()
for{}
g:h= -1
goto e
h:h= -1
goto e
i:if 1073741824<=uint32(c){goto p
}
i=c<<1
q:b=i
goto l
p:i=2147483647
goto q
j:l=j+101
goto k
c:C= *(*int32)(unsafe.Add(a,_consts[78]))
q=m.T0[C].(func(*base.Module,int32,int32)int32)(m,n,b)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if q==0{d= -1
goto a
}
g=q
goto m
b:return 0
n: *_i32(a,uint32(l0)+16)=g
goto o
}
func Fn15180(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,A,h,c,i,B,j,k,d,C,l,b,n,D,o int32
var E,F,p,G,H,q,r,s,t,u,e,I,f,g,J,K int32
var v,L,w,x,N,O int32
y=m.G0
z=m.G4
if y-z<65536{goto e
}
A=m.G0
m.G0=A-32
if l0==0{goto b
}
h= *_i32(a,uint32(l0)+4)
if h==0{goto b
}
c= *_i32(a,uint32(l0))
i=c+h*20
B= *_i32(a,uint32(c))
if B==0{goto f
}
j=c
g:k=j+20
if uint32(k)<uint32(i){goto h
}
d=c
i:C= *_i32(a,uint32(d))
if C!=0{j=d
goto g
}
l=d
j:b=l
n=0
k:D= *_i32(a,uint32(b))
if D==0{goto a
}
o= *_i32(a,uint32(b)+16)
if o==0{goto a
}
E= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(b)+8)
p= *_i32(a,uint32(b)+4)
m.T0[l1].(func(*base.Module,int32,int32,int32))(m,o,l2,p)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
H= *_i32(a,uint32(b))
if H==0{goto a
}
q=p
r=E
s=F
l:t= *_i32(a,uint32(b)+16)
if t==0{goto a
}
u= *_i32(a,uint32(b)+8)
e= *_i32(a,uint32(b)+4)
if q!=e{goto m
}
f= *_i32(a,uint32(b)+12)
if u!=s{goto n
}
if f==r{goto a
}
g=f
d:m.T0[l1].(func(*base.Module,int32,int32,int32))(m,t,l2,e)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
K= *_i32(a,uint32(b))
if K!=0{q=e
r=g
s=u
goto l
}
a:v=b+20
if uint32(i)<=uint32(v){goto o
}
w=v
p:x=n+1
N= *_i32(a,uint32(l0)+4)
if uint32(x)<uint32(N){b=w
n=x
goto k
}
b:O=m.G0
m.G0=O+32
return
e:base.Wasm_trap_unreachable()
for{}
f:l=c
goto j
h:d=k
goto i
c:return
m:I= *_i32(a,uint32(b)+12)
g=I
goto d
n:g=f
goto d
o:L= *_i32(a,uint32(l0))
w=L
goto p
}
func Fn15406(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,i,a,j,k,l,n,o,f,g,p,q,r,s,e,t int32
var h,u,v,w,x,y,z,A,B,C,c int32
_,_,_=p,u,w
d=0
i=m.G0
a=i-112
m.G0=a
if l1==d{c=d
goto a
}
j= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if j!=1{c=d
goto a
}
k= *(*int32)(unsafe.Add(b,uint32(l1)+4))
if k!=18{c=d
goto a
}
l= *(*int32)(unsafe.Add(b,uint32(l1)+8))
n=Fn15414(m,l0,l,a+108)
b=m.M
o=m.ExcPending
if o!=0{goto b
}
if n<0{c=d
goto a
}
f= *(*int32)(unsafe.Add(b,uint32(a)+108))
if f!=0{c=f
goto a
}
g= *(*int32)(unsafe.Add(b,uint32(l1)+12))
if g==0{goto d
}
*(*int32)(unsafe.Add(b,uint32(a)+32))=g
p=Fn37958(m,a+48,50,8604504,a+32)
b=m.M
q=m.ExcPending
if q!=0{goto b
}
e:r=Fn15405(m,l0,a+48,a+108)
b=m.M
s=m.ExcPending
if s!=0{goto b
}
if r<0{goto f
}
e=1
g:t= *(*int32)(unsafe.Add(b,uint32(a)+108))
if t!=0{goto h
}
A= *(*int32)(unsafe.Add(b,uint32(l1)+8))
B=Fn15353(m,l0,A,a+48)
b=m.M
C=m.ExcPending
if C!=0{goto b
}
c=B
a:m.G0=a+112
return c
b:return 0
d: *(*int64)(unsafe.Add(b,uint32(a)+48))=32770348699510116
goto e
f:c=0
goto a
h:if e==1001{goto i
}
h= *(*int32)(unsafe.Add(b,uint32(l1)+12))
if h==0{goto j
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=e
*(*int32)(unsafe.Add(b,uint32(a)+16))=h
w=Fn37958(m,a+48,50,9091713,a+16)
b=m.M
x=m.ExcPending
if x!=0{goto b
}
c:y=Fn15405(m,l0,a+48,a+108)
b=m.M
z=m.ExcPending
if z!=0{goto b
}
if 0<=y{e=e+1
goto g
}
c=0
goto a
i:c=0
goto a
j: *(*int32)(unsafe.Add(b,uint32(a)))=e
u=Fn37958(m,a+48,50,9091689,a)
b=m.M
v=m.ExcPending
if v!=0{goto b
}
goto c
goto c
}
func Fn15482(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,r,b,s,j,t,k,u,v,l,f,w,x,y,n,o int32
var z,A,B,C,D,p,E,h,F,G,H,I,d,i,J,q int32
var K,L,g,N,O,c int32
_=K
e=0
r=m.G0
b=r-5024
m.G0=b
if l0==e{c=e
goto b
}
if l1==0{c=e
goto b
}
s= *_i32(a,uint32(l1)+4)
if s!=15{c=e
goto b
}
j=1
t= *_i32(a,uint32(l1)+36)
if t!=4{c=j
goto b
}
k= *_i32(a,uint32(l1)+52)
if k!=0{goto e
}
f=Fn15761(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+56)=f
if f==0{goto f
}
if f==0{goto g
}
y= *_i32(a,uint32(f)+20)
n=y
h: *_i32(a,uint32(l0)+60)=n
o=0
z= *_i32(a,uint32(l1)+40)
A= *_i32(a,uint32(l1)+8)
B=Fn15484(m,z,l0,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{g=o
goto c
}
D= *_i32(a,uint32(l0)+56)
p= *_i32(a,uint32(l0)+60)
if D==0{goto d
}
if p==0{goto d
}
*_i32(a,uint32(p))=2
d:E= *_i32(a,uint32(l0)+56)
h=Fn15779(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+52)=h
if h==0{goto i
}
H=Fn15756(m,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==1{g=1
goto c
}
d=0
*_u8(a,uint32(b)+16)=uint8(d)
i=b+16
J= *_i32(a,uint32(l1)+40)
Fn15485(m,i,5000,J,1)
a=m.M
q= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b))=q
*_i32(a,uint32(b)+4)=i
K=Fn15486(m,l0,l1,505,2,q,i,d,d,9741059,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
g=d
c: *_i32(a,uint32(l0)+60)=0
N= *_i32(a,uint32(l0)+56)
Fn15765(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l0)+56)=0
c=g
b:m.G0=b+5024
return c
e:u=Fn15756(m,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{c=j
goto b
}
l=0
*_i32(a,uint32(l0)+36)=l
c=l
goto b
a:return 0
f:Fn15483(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
goto b
g:n=0
goto h
i:Fn15483(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=o
goto c
}
func Fn15600(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,j,d,k,e,l,I,v,w,c,x,n,y,z,f,g int32
var h,o,p,q,A,J,r,B,C,D,E,F,i,s,G,K int32
var t,H,b int32
u=0
j= -1
if l0==u{b=j
goto a
}
if l1==0{b=j
goto a
}
d=int32(*_u8(a,uint32(l1)))
if d==0{c=l1
goto b
}
k=l1+1
if 0<=base.I32_extend8_s(d){c=k
goto b
}
if d&64==0{c=k
goto b
}
e=k
l=d
f:I=int32(*_u8(a,uint32(e)))
if I==0{c=e
goto b
}
v=1
w=e+v
if l&32!=0{e=w
l=l<<(uint(v)%32)
goto f
}
c=w
b:x=int32(*_u8(a,uint32(l0)))
if x==0{b=j
goto a
}
n=c-l1
y=0
if y<n{goto g
}
z=y
h:f=l0
g=x
h=u
i:if n<=0{goto c
}
if f==l1{goto c
}
o=f
p=l1
q=z-1
j:A=int32(*_u8(a,uint32(o)))
J=int32(*_u8(a,uint32(p)))
if A!=J{goto k
}
if q==0{goto c
}
r=1
if A!=0{o=o+r
p=p+r
q=q-r
goto j
}
c:B=0
if B<h{goto l
}
C=B
m:return C
a:return b
g:z=n
goto h
d:b= -1
goto a
k:D=f+1
if 0<=base.I32_extend8_s(g){t=D
goto e
}
E= -1
F=192
if g&F!=F{b=E
goto a
}
i=D
s=g
n:if s&64==0{t=i
goto e
}
G=1
K=int32(*_i8(a,uint32(i)))
if K< -64{i=i+G
s=s<<(uint(G)%32)
goto n
}
b=E
goto a
l:C=h
goto m
e:H=int32(*_u8(a,uint32(t)))
if H!=0{f=t
g=H
h=h+1
goto i
}
goto d
goto d
}
func Fn15640(m*base.Module,l0 int32){a:=m.M
var b,x,y,r,F,G,d,l,h,e,s,f,H,I,J,K int32
var L,g,N,t,z,i,j,A,n,B,u,v,C,w,D,E int32
var O,c,k,o,p,q,P,Q,R,S int32
_,_=J,R
b= *_i32(a,uint32(l0)+36)
x= *_i32(a,uint32(b)+32)
y= *_i32(a,uint32(b)+28)
r= *_i32(a,uint32(b)+16)
F= *_i32(a,uint32(l0)+212)
if 2<=F{goto e
}
G= *_i32(a,uint32(b)+20)
d=b
l=r
h=x
e=y
s=G-r
f=0
f:if s==0{goto g
}
i=d
j=l
A=s
h:n=int32(*_u8(a,uint32(j)))
if n!=32{goto i
}
j:u=e
v=h+1
k:C=f+1
if C<f{goto l
}
w=C
m:D=1
E=j+D
O= *_i32(a,uint32(l0)+212)
if O<2{d=i
l=E
h=v
e=u
s=A-D
f=w
goto f
}
c=i
k=E
o=v
p=u
q=w
a: *_i32(a,uint32(c)+32)=o
*_i32(a,uint32(c)+28)=p
*_i32(a,uint32(c)+16)=k
if q<9{goto b
}
P=int32(*_u8(a,uint32(c)+52))
if P&64!=0{goto b
}
Q= *_i32(a,uint32(c)+20)
if 249<Q-k{goto b
}
R=Fn15280(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
b:return
e: *_i32(a,uint32(b)+32)=x
*_i32(a,uint32(b)+28)=y
*_i32(a,uint32(b)+16)=r
return
g: *_i32(a,uint32(d)+16)=l
H=int32(*_u8(a,uint32(d)+52))
if H&64!=0{g=d
goto d
}
I= *_i32(a,uint32(d)+20)
if 249<I-l{g=d
goto d
}
J=Fn15280(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
L= *_i32(a,uint32(l0)+36)
g=L
d:N= *_i32(a,uint32(g)+20)
t= *_i32(a,uint32(g)+16)
z=N-t
if z==0{c=g
k=t
o=h
p=e
q=f
goto a
}
i=g
j=t
A=z
goto h
c:return
i:if n==10{goto n
}
if n==11{c=i
k=j
o=h
p=e
q=f
goto a
}
if uint32((n-14)&255)<251{c=i
k=j
o=h
p=e
q=f
goto a
}
goto j
n:B=1
u=e+B
v=B
goto k
l:w=2147483647
goto m
}
func Fn15676(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,e,A,B,C,n,D,i,o,j,E,F,p,q,G,H int32
var r,s,I,t,J,K,u,v,L,N,O,P,Q,R,S,T int32
var U,V,W,w,x,X,b,f,Y,y,Z,aa,z,ab,ac,h int32
var ad,k,c,d,ae,g,af,ag,ah,ai,aj,ak int32
_,_,_,_,_,_,_,_,_=B,G,J,L,O,R,T,ag,aj
l=0
if l1==l{goto f
}
e= *_i32(a,uint32(l0)+8)
if e==0{goto f
}
A= *_i32(a,uint32(l0)+20)
if A==2{goto j
}
J=Fn15539(m,e,1,9718121)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
g:u= *_i32(a,uint32(l1)+36)
if u==0{goto h
}
v= *_i32(a,uint32(u)+12)
if v==0{goto h
}
L=Fn15573(m,e,v)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
O=Fn15539(m,e,1,9362624)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
h:Q= *_i32(a,uint32(l1)+8)
R=Fn15573(m,e,Q)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
T=Fn15539(m,e,2,9597001)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
V=int32(*_u8(a,uint32(l0)+12))
if V&16==0{goto d
}
W= *_i32(a,uint32(l1)+36)
if W!=0{goto d
}
w= *_i32(a,uint32(l1)+12)
if w==0{goto i
}
x= *_i32(a,uint32(w)+40)
if x==0{goto i
}
X=int32(*_u8(a,uint32(x)))
if X!=0{goto d
}
i:b= *_i32(a,uint32(l1)+8)
f=0
if b==f{g=f
goto c
}
Y=int32(*_u8(a,uint32(b)))
switch Y|32-99{case 0:goto k
case 1:goto l
default:g=f
case 6:c=8694900
d=b
goto a
case 10:goto m
case 11:goto n
case 15:goto o
case 16:goto p
}
c:if g==0{goto d
}
af= *_i32(a,uint32(l1)+8)
ag=Fn15573(m,e,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
q:aj=Fn15539(m,e,1,9599225)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
f:return
j:B=Fn15539(m,e,1,9843598)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
n= *_i32(a,uint32(l0)+16)
if n< -1{goto g
}
D= *_i32(a,uint32(l0)+88)
i=D
o=n+2
j=l
r:E= *_i32(a,uint32(l0)+8)
F= *_i32(a,uint32(l0)+92)
p=o-j
if p<i{goto s
}
q=i
t:G=Fn15539(m,E,F*q,l0+24)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
r= *_i32(a,uint32(l0)+88)
s=r+j
I= *_i32(a,uint32(l0)+16)
t=I+2
if s<t{i=r
o=t
j=s
goto r
}
goto g
b:return
s:q=p
goto t
d:Fn15677(m,l0,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
goto q
a:ae=Fn15584(m,d+1,c)
a=m.M
g=base.B2i32(ae==0)
goto c
e:c=k
d=b
goto a
p:k=9039433
goto e
o:k=8407496
goto e
n:ac=int32(*_u8(a,uint32(b)+1))
if ac&223!=79{g=f
goto c
}
h=b+2
ad=int32(*_u8(a,uint32(b)+2))
switch ad|32-104{case 0:c=8867817
d=h
goto a
default:g=f
goto c
case 10:goto u
case 11:goto v
case 15:goto w
}
m:k=8941984
goto e
l:aa=int32(*_u8(a,uint32(b)+1))
switch aa|32-101{case 0:goto x
default:g=f
goto c
case 4:c=9065924
d=b+1
goto a
}
k:y=b+1
Z=int32(*_u8(a,uint32(b)+1))
switch Z|32-104{case 0:c=9067655
d=y
goto a
default:g=f
goto c
case 7:}
c=8524069
d=y
goto a
x:z=b+2
ab=int32(*_u8(a,uint32(b)+2))
switch ab|32-99{case 0:c=8914195
d=z
goto a
default:g=f
goto c
case 3:}
c=8681444
d=z
goto a
w:c=8694675
d=h
goto a
v:c=8986696
d=h
goto a
u:c=8869634
d=h
goto a
}
func Fn15933(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,A,B,g,o,C,h,p,b,D,E,F,G,H,I,J int32
var q,r,K,i,d,L,N,O,P,j,s,Q,k,t,c,R int32
var S,T,U,V,W,X,u,v,Y,l,n,Z,w,x,aa,e int32
var ab,y,ac,f,ad int32
z=m.G0
A=m.G4
if z-A<65536{goto k
}
B=m.G0
m.G0=B-32
if l0==0{goto e
}
if l2==0{goto e
}
g= *_i32(a,uint32(l0)+44)
if g==0{goto g
}
o= *_i32(a,uint32(g)+4)
if o<=0{goto g
}
C= *_i32(a,uint32(g))
h=C
p=o
l:b= *_i32(a,uint32(h))
D= *_i32(a,uint32(b))
if D!=l1{goto a
}
switch l1-4{case 0,1:goto m
default:f=0
case 12:goto n
case 13:goto o
}
c:ad=m.G0
m.G0=ad+32
return f
k:base.Wasm_trap_unreachable()
for{}
e:f=0
goto c
g:r= *_i32(a,uint32(l0)+24)
if r==0{goto e
}
K= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=K|1
i=r
p:d= *_i32(a,uint32(i)+12)
if d==0{goto i
}
L=int32(*_u8(a,uint32(d)+4))
if L&1!=0{goto i
}
N=m.G0
O=m.G4
if N-O<65536{goto q
}
P=m.G0
m.G0=P-32
if d==0{goto f
}
if l2==0{goto f
}
j= *_i32(a,uint32(d)+44)
if j==0{goto h
}
s= *_i32(a,uint32(j)+4)
if s<=0{goto h
}
Q= *_i32(a,uint32(j))
k=Q
t=s
r:c= *_i32(a,uint32(k))
R= *_i32(a,uint32(c))
if R!=l1{goto b
}
switch l1-4{case 0,1:goto s
default:e=0
case 12:goto t
case 13:goto u
}
d:ab=m.G0
m.G0=ab+32
if e!=0{f=e
goto c
}
i:y= *_i32(a,uint32(i))
if y!=0{i=y
goto p
}
ac= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ac^1
goto e
a:q=p-1
if q!=0{h=h+4
p=q
goto l
}
goto g
n:I= *_i32(a,uint32(b)+8)
if I!=l2{goto a
}
J= *_i32(a,uint32(b)+52)
if J==l3{f=b
goto c
}
goto a
o:G= *_i32(a,uint32(b)+16)
if G!=l2{goto a
}
H= *_i32(a,uint32(b)+20)
if H!=l3{goto a
}
f=b
goto c
m:E= *_i32(a,uint32(b)+8)
if E!=l2{goto a
}
F= *_i32(a,uint32(b)+112)
if F!=l3{goto a
}
f=b
goto c
q:base.Wasm_trap_unreachable()
for{}
f:e=0
goto d
h:v= *_i32(a,uint32(d)+24)
if v==0{goto f
}
Y= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=Y|1
l=v
v:n= *_i32(a,uint32(l)+12)
if n==0{goto j
}
Z=int32(*_u8(a,uint32(n)+4))
if Z&1!=0{goto j
}
w=Fn15933(m,n,l1,l2,l3)
a=m.M
if w!=0{e=w
goto d
}
j:x= *_i32(a,uint32(l))
if x!=0{l=x
goto v
}
aa= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aa^1
goto f
b:u=t-1
if u!=0{k=k+4
t=u
goto r
}
goto h
t:W= *_i32(a,uint32(c)+8)
if W!=l2{goto b
}
X= *_i32(a,uint32(c)+52)
if X==l3{e=c
goto d
}
goto b
u:U= *_i32(a,uint32(c)+16)
if U!=l2{goto b
}
V= *_i32(a,uint32(c)+20)
if V!=l3{goto b
}
e=c
goto d
s:S= *_i32(a,uint32(c)+8)
if S!=l2{goto b
}
T= *_i32(a,uint32(c)+112)
if T!=l3{goto b
}
e=c
goto d
}
func Fn15947(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,c,l,n,o,p,b,q,r,s,t,u,v int32
var d,g,w,x,y,z,e,f,A int32
h=m.G0
i=m.G4
if h-i<65536{goto f
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l1))
if k!=4{goto a
}
c= *_i32(a,uint32(l1)+48)
if c&536870912!=0{goto a
}
*_i32(a,uint32(l1)+48)=c|536870912
if c&64!=0{goto g
}
if c&128!=0{goto h
}
b= *_i32(a,uint32(l1)+64)
if b==0{goto i
}
r= *_i32(a,uint32(b))
if r==1{d=b
goto e
}
s=int32(*_u8(a,uint32(b)+51))
if s&32!=0{d=b
goto e
}
t=Fn15947(m,l0,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t== -1{e= -1
goto c
}
v= *_i32(a,uint32(l1)+64)
d=v
e:g= *_i32(a,uint32(d)+48)
if g&256!=0{goto j
}
if g&64!=0{goto k
}
if g&128==0{goto a
}
z= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l1)+48)=z|128
a:e=0
c:f=e
d:A=m.G0
m.G0=A+32
return f
f:base.Wasm_trap_unreachable()
for{}
g:l= *_i32(a,uint32(l1)+28)
if l!=0{e=0
goto c
}
Fn15891(m,l0,8929199,9056679)
a=m.M
n=m.ExcPending
if n==0{f= -1
goto d
}
b:return 0
h:o= *_i32(a,uint32(l1)+92)
if o!=0{e=0
goto c
}
Fn15891(m,l0,8929199,9056615)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
f= -1
goto d
i:Fn15891(m,l0,8929199,9056715)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
f= -1
goto d
j:w= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l1)+48)=w|256
goto a
k:x= *_i32(a,uint32(d)+28)
*_i32(a,uint32(l1)+28)=x
y= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l1)+48)=y|64
goto a
}
func Fn16180(m*base.Module,l0 int32){a:=m.M
var q,r,s,d,g,b,h,e,i,t,u,v,j,w,x,y int32
var z,k,c,l,f,n,A,B,C,o,D,E,F,G,H,I int32
var J,K,p,L,N,O,P,Q,R,S,T int32
q=m.G0
r=m.G4
if q-r<65536{goto b
}
s=m.G0
m.G0=s-32
if l0!=0{goto c
}
d:T=m.G0
m.G0=T+32
return
b:base.Wasm_trap_unreachable()
for{}
c:d= *_i32(a,uint32(l0)+200)
if d!=0{goto e
}
f:J= *_i32(a,uint32(l0)+88)
Fn15165(m,J,10348)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
p=0
*_i32(a,uint32(l0)+88)=p
L= *_i32(a,uint32(l0)+40)
Fn15165(m,L,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+40)=0
O= *_i32(a,uint32(l0)+16)
Fn15165(m,O,10463)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
Fn15149(m,l0+136)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[R].(func(*base.Module,int32))(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto d
e:g= *_i32(a,uint32(d))
if g!=0{goto g
}
h:k= *_i32(a,uint32(d)+4)
if k!=0{goto i
}
j:H= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[H].(func(*base.Module,int32))(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto f
g:b=g
k:h= *_i32(a,uint32(b)+24)
e= *_i32(a,uint32(b)+4)
if e!=0{goto l
}
m:y= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[y].(func(*base.Module,int32))(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if h!=0{b=h
goto k
}
goto h
l:i= *_i32(a,uint32(e)+8)
if i!=0{goto n
}
j=e
o:w= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[w].(func(*base.Module,int32))(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto m
n:t= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[t].(func(*base.Module,int32))(m,i)
a=m.M
u=m.ExcPending
if u==0{v= *_i32(a,uint32(b)+4)
j=v
goto o
}
a:return
i:c=k
p:l= *_i32(a,uint32(c)+24)
f= *_i32(a,uint32(c)+4)
if f!=0{goto q
}
r:F= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[F].(func(*base.Module,int32))(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if l!=0{c=l
goto p
}
goto j
q:n= *_i32(a,uint32(f)+8)
if n!=0{goto s
}
o=f
t:D= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[D].(func(*base.Module,int32))(m,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto r
s:A= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[A].(func(*base.Module,int32))(m,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(c)+4)
o=C
goto t
}
func Fn16229(m*base.Module,l0 int32,l1 int32){a:=m.M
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
j=1
*_i32(a,uint32(d)+8)=j
*_i32(a,uint32(d))=2
s= *_i32(a,uint32(d)+24)
*_i32(a,uint32(f)+4)=s
*_i32(a,uint32(d)+24)=0
t= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=t-j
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
u= *(*int32)(unsafe.Add(a,_consts[76]))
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
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i32(a,uint32(b)+8)=1
*_i32(a,uint32(b))=2
h=b
goto d
}
func Fn16799(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,f,h,i,s,t,k,u,v,g,w,l,x,y,z,n int32
var A,c,e,B,C,o,D,p,E,q,F,G,d,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,V,W,j,X,b int32
r=m.G0
f=r-16
m.G0=f
h= *_i32(a,uint32(l0)+2036)
i= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(i)+116)
t=int32(*_u8(a,uint32(s)+40))
if t&8==0{goto h
}
g=2
if h==256{b=g
goto b
}
if 65277<h{b=g
goto b
}
w= *_i32(a,uint32(i))
if w==131071{goto f
}
l= *_i32(a,uint32(l0)+36)
if l==256{b=g
goto b
}
if 65277<l{b=g
goto b
}
f:if l2!=128{goto e
}
x= *_i32(a,uint32(l0)+60)
if x!=0{goto e
}
y= *_i32(a,uint32(l0)+2284)
if y==0{goto e
}
z= *_i32(a,uint32(l0)+2436)
if z!=0{goto e
}
n=Fn16749(m,l0,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if uint32(n)<2{b=n
goto b
}
e:c=f+12
e= *_i32(a,uint32(l0)+1784)
B=int32(*_u16(a,uint32(e)+18))
switch B&3-1{case 0:goto i
case 1:goto j
case 2:goto k
default:}
C= *_i32(a,uint32(l0)+60)
if C!=1{goto g
}
o= *_i32(a,uint32(e)+44)
if o==0{goto g
}
*_i32(a,uint32(c))=o
D= *_i32(a,uint32(e)+48)
d=D
c:H=Fn18870(m,l1,13,2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto d
}
J=Fn18859(m,l1,2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto d
}
L=Fn18859(m,l1,2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto d
}
O= *_i32(a,uint32(f)+12)
P=Fn16626(m,l0,l1,O,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto d
}
R=Fn18860(m,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto d
}
T=Fn18860(m,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{b=1
goto b
}
d:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9121362,458,8576875)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
j=0
Fn16899(m,l0,80,786691,j,j)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b=j
b:m.G0=f+16
return b
h:k=2
if h<771{b=k
goto b
}
u= *_i32(a,uint32(i))
if u==65536{goto f
}
v= *_i32(a,uint32(l0)+36)
if 771<=v{goto f
}
b=k
goto b
a:return 0
j: *_i32(a,uint32(c))=24119702
d=1
goto c
i: *_i32(a,uint32(c))=24119700
d=1
goto c
k: *_i32(a,uint32(c))=24119700
d=2
goto c
g:p= *_i32(a,uint32(e)+36)
if p==0{q= *_i32(a,uint32(l0)+4)
F= *_i32(a,uint32(q)+972)
*_i32(a,uint32(c))=F
G= *_i32(a,uint32(q)+964)
d=G
goto c
}
*_i32(a,uint32(c))=p
E= *_i32(a,uint32(e)+40)
d=E
goto c
}
func Fn16871(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var y,L,b,N,d,e,O,P,z,A,Q,R,S,T,n,U int32
var V,g,W,o,h,B,X,i,p,C,D,Y,j,E,Z,F int32
var k,q,aa,ab,ac,G,r,s,ad,t,H,ae,I,u,af,ag int32
var ah,f,ai,aj,ak,v,al,am,an,ao,ap,aq,ar,as,w,J int32
var at,K,au,av,aw,ax,c,ay,az,x,aA,l int32
y=0
L=m.G0
b=L-16
m.G0=b
N=int32(*_u16(a,uint32(l0)+930))
if N==y{goto i
}
d=b+12
e=b+8
O= *_i32(a,uint32(l0)+1784)
P=int32(*_u16(a,uint32(O)+18))
switch P&3-1{case 0:goto j
case 1:goto k
case 2:goto l
default:}
z= *_i32(a,uint32(l0)+2160)
if z==0{goto m
}
*_i32(a,uint32(d))=z
S= *_i32(a,uint32(l0)+2156)
*_i32(a,uint32(e))=S
c:T= *_i32(a,uint32(b)+8)
if T==0{goto n
}
n=0
if l0==n{g=n
goto g
}
U= *_i32(a,uint32(l0))
if U!=0{g=n
goto g
}
V= *_i32(a,uint32(l0)+36)
g=V
g:W= *_i32(a,uint32(b)+8)
if W!=0{goto o
}
p:K=1730
au=Fn18860(m,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{c=K
goto b
}
aw=Fn18860(m,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{c=K
goto b
}
l=1
e:m.G0=b+16
return l
i:l=2
goto e
k: *_i32(a,uint32(d))=24119626
*_i32(a,uint32(e))=1
goto c
j: *_i32(a,uint32(d))=24119624
*_i32(a,uint32(e))=1
goto c
l: *_i32(a,uint32(d))=24119624
*_i32(a,uint32(e))=2
goto c
m:A= *_i32(a,uint32(l0)+4)
Q= *_i32(a,uint32(A)+400)
*_i32(a,uint32(d))=Q
R= *_i32(a,uint32(A)+396)
*_i32(a,uint32(e))=R
goto c
b:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9123752,c,8558578)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
x=0
Fn16899(m,l0,80,786691,x,x)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
l=x
goto e
n:c=1692
goto b
o:o=0
h=1
B=y
q:X= *_i32(a,uint32(b)+12)
i=int32(*_u16(a,uint32(X+o)))
p=0
C= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(C)+980)
if D==p{k=p
goto h
}
Y= *_i32(a,uint32(C)+976)
j=Y
E=D
r:Z=int32(*_u16(a,uint32(j+16)))
if i!=Z{goto s
}
k=j
h:if k==0{goto t
}
q=0
aa= *_i32(a,uint32(l0)+12)
ab= *_i32(a,uint32(aa)+116)
ac= *_i32(a,uint32(ab)+40)
G=k+ac&8
r= *_i32(a,uint32(G)+20)
if r<q{f=q
goto d
}
s= *_i32(a,uint32(G)+24)
if s<0{f=q
goto d
}
if s!=0{goto u
}
t=1
v:if r!=0{goto w
}
u=t
x:af= *_i32(a,uint32(l0)+12)
ag= *_i32(a,uint32(af)+116)
ah=int32(*_u8(a,uint32(ag)+40))
if ah&8!=0{f=u
goto d
}
f=u
d:if f==0{w=h
goto f
}
ai=Fn16596(m,l0,i,131076)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{w=h
goto f
}
if h!=0{goto y
}
z:ar=Fn18870(m,l1,base.I64_extend_i32_u(i),2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{w=0
goto f
}
c=1723
goto b
f:J=B+1
at= *_i32(a,uint32(b)+8)
if uint32(J)<uint32(at){o=o+2
h=w
B=J
goto q
}
goto p
s:F=E-1
if F!=0{j=j+40
E=F
goto r
}
k=p
goto h
t:f=0
goto d
u:ad=Fn16941(m,l0,g,s)
a=m.M
t=base.B2i32(ad<=0)
goto v
w:H=0
ae=Fn16941(m,l0,g,r)
a=m.M
if H<=ae{goto A
}
I=H
B:u=I
goto x
A:I=t
goto B
a:return 0
y:ak=int32(*_u16(a,uint32(l0)+930))
if i==ak{goto C
}
v=1716
al=Fn18870(m,l1,10,2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{c=v
goto b
}
an=Fn18859(m,l1,2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{c=v
goto b
}
ap=Fn18859(m,l1,2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{c=v
goto b
}
goto z
C:l=2
goto e
}
func Fn17075(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,v,n,g,o,w,h,e,x,p,i,q,r,y,s,z int32
var t,A,c,j,f,k,l,u,B,b int32
d=0
if l1<d{b=d
goto a
}
if l0==0{b=d
goto a
}
v= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=v& -16
n= *_i32(a,uint32(l0))
g=int32(uint32(l1)>>3)
if g<n{goto c
}
d:w= *_i32(a,uint32(l0)+8)
h=g+1
e=Fn18830(m,w,n,h,9123840,165)
a=m.M
x=m.ExcPending
if x!=0{goto e
}
if e==0{b=d
goto a
}
p= *_i32(a,uint32(l0))
i=h-p
if i<=0{goto b
}
if i==0{goto b
}
base.MemoryFill(m,e+p,int32(0),i)
b: *_i32(a,uint32(l0))=h
*_i32(a,uint32(l0)+8)=e
q=e
f:r=q+g
y=int32(*_u8(a,uint32(r)))
s=l1&7
z=y&(int32(-129)>>(uint(s)%32))|int32(base.Ui32(int32(128))>>(uint(s)%32))
*_u8(a,uint32(r))=uint8(z)
t= *_i32(a,uint32(l0))
if t<=0{b=1
goto a
}
A= *_i32(a,uint32(l0)+8)
c=t-1
g:j=int32(*_u8(a,uint32(c+A)))
if j==0{goto h
}
k=j&(0-j)
if k&15!=0{goto i
}
l=7
j:if k&51!=0{goto k
}
u=l
l:B= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=u-base.B2i32(k&85!=0)|B&-16|8
b=1
a:return b
c:o= *_i32(a,uint32(l0)+8)
if o!=0{q=o
goto f
}
goto d
e:return 0
h: *_i32(a,uint32(l0))=c
f=1
if f<c+f{c=c-f
goto g
}
b=f
goto a
i:l=3
goto j
k:u=l-2
goto l
}
func Fn17215(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,d,q,r,i,s,j,t,u,k,v,w,b,e,l,x int32
var y,f,z,g,A,B,C,D,n,E,F,o,G,H,h,c int32
p=m.G0
d=p-16
m.G0=d
if l1==0{goto e
}
j=0
*_u8(a,uint32(l1))=uint8(j)
if l0==j{goto f
}
w= *_i32(a,uint32(l0)+20)
if w!=0{goto g
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9133859,633,8928140)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
n=0
Fn17930(m,32,120,n,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c= -1
b:m.G0=d+16
return c
e:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9133859,619,8928140)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=0
Fn17930(m,32,786690,i,i)
a=m.M
s=m.ExcPending
if s==0{c= -1
goto b
}
a:return 0
f:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9133859,629,8928140)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
k=0
Fn17930(m,32,786690,k,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= -1
goto b
c:c=h-l1
goto b
h:F=int32(*_u8(a,uint32(l0)+28))
if F&128!=0{h=b
goto c
}
o=0
G=Fn17205(m,l0,2,o,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{c=f
goto b
}
h=b
goto c
g:b=l1
e=1024
i:l=Fn17208(m,l0,b,1,d+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(d)+12)
if 0<l{goto j
}
f=l
k:if f<=0{goto l
}
g=b+1
A=int32(*_u8(a,uint32(b)))
if A!=10{goto m
}
d:B=0
*_u8(a,uint32(g))=uint8(B)
h=g
goto c
j:f=y
goto k
l:z=0
*_u8(a,uint32(b))=uint8(z)
goto h
m:if 2<e{b=g
e=e-1
goto i
}
goto d
goto d
}
func Fn17636(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,d,j,k,b,c,p,q,r,s,t,u,v,w,l int32
var g,e,f,n,x,y,o int32
h=0
if l0==h{goto a
}
if l1==0{goto a
}
i=82
if uint32(i)<=uint32(l1){goto b
}
d=l1
c:j=3
k=d&j
if uint32(j)<=uint32(d-1){goto d
}
g=h
e:e=g<<4+24148544
f=l0+g<<3
n=k
f:x= *_i32(a,uint32(e))
*_i32(a,uint32(f))=x
y= *_i32(a,uint32(e+12))
*_i32(a,uint32(f+4))=y
o=n-1
if o!=0{e=e+16
f=f+8
n=o
goto f
}
a:return 82
b:d=i
goto c
d:b=0
c=l0
g:p= *_i32(a,uint32(b)+uint32(_consts[79]))
*_i32(a,uint32(c+28))=p
q= *_i32(a,uint32(b)+uint32(_consts[80]))
*_i32(a,uint32(c+24))=q
r= *_i32(a,uint32(b)+uint32(_consts[81]))
*_i32(a,uint32(c+20))=r
s= *_i32(a,uint32(b)+uint32(_consts[82]))
*_i32(a,uint32(c+16))=s
t= *_i32(a,uint32(b)+uint32(_consts[83]))
*_i32(a,uint32(c+12))=t
u= *_i32(a,uint32(b)+uint32(_consts[84]))
*_i32(a,uint32(c+8))=u
v= *_i32(a,uint32(b)+uint32(_consts[85]))
*_i32(a,uint32(c+4))=v
w= *_i32(a,uint32(b)+uint32(_consts[86]))
*_i32(a,uint32(c))=w
l=b- -64
if d<<4&-64!=l{b=l
c=c+32
goto g
}
if k==0{goto a
}
g=d& -4
goto e
}
func Fn17735(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,aM,aN,ce,cf,cg,c,ch,b,ci,cj,ck,cl,cm,cn int32
var co,cp,cq,cr,f,aO,aP,y,j,cs,g,aQ,aR,aS,ct,cu int32
var z,A,aT,aU,aV,aW,aX,k,l,cv,cw,h,aY,aZ,B,n int32
var cx,i,a0,a1,a2,cy,cz,C,D,a3,a4,a5,a6,a7,o,p int32
var cA,a8,cB,E,F,G,cC,a9,cD,H,q,ba,bb,bc,I,bd int32
var be,J,K,bf,bg,L,N,bh,O,P,bi,Q,R,bj,bk,bl int32
var bm,bn,bo,bp,bq,cE,S,br,bs,T,bt,U,V,bu,W,X int32
var bv,Y,Z,bw,bx,aa,ab,ac,ad,cF,by,cG,ae,r,bz,bA int32
var bB,af,bC,bD,ag,ah,bE,bF,ai,aj,bG,ak,al,bH,am,an int32
var bI,bJ,bK,bL,bM,bN,bO,bP,cH,ao,bQ,bR,ap,bS,aq,ar int32
var bT,as,at,bU,au,av,bV,bW,aw,bX,cI,bY,ax,cJ,s,bZ int32
var t,ay,az,b0,b1,cK,cL,aA,aB,aC,b2,cM,cN,aD,cO,cP int32
var b3,b4,b5,cQ,b6,aE,cR,u,b7,v,aF,aG,b8,b9,cS,cT int32
var aH,aI,aJ,ca,cU,cV,aK,cW,cX,cb,cc,cY,cZ,c0,c1,d int32
var e,c2,c3,aL,c4,cd int32
w=786690
x=458
if l0==0{d=x
e=w
goto c
}
aM= *_i32(a,uint32(l0)+8)
if aM==0{d=x
e=w
goto c
}
aN= *_i32(a,uint32(l0)+12)
if aN==0{d=x
e=w
goto c
}
ce=Fn17777(m,aM,aN)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce!=0{goto s
}
Fn17286(m,l1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
c=Fn17288(m,l1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
b=Fn17288(m,l1)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if b==0{goto b
}
cj= *_i32(a,uint32(l0)+8)
ck= *_i32(a,uint32(l0)+12)
cl=Fn17776(m,cj,ck,c,b,l1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl==0{goto b
}
cn= *_i32(a,uint32(l0)+8)
co= *_i32(a,uint32(cn))
cp= *_i32(a,uint32(co)+4)
if cp==406{goto t
}
cA= *_i32(a,uint32(l0)+8)
a8=Fn17770(m,cA)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
E=0
F= *_i32(a,uint32(c)+4)
G=F-1
cC=int32(*_u8(a,uint32(c)+16))
if cC&4!=0{goto u
}
if F==0{goto v
}
cE= *_i32(a,uint32(c))
S= *_i32(a,uint32(cE+G<<2))
br=0
bs=16
T=int32(uint32(S)>>(uint(bs)%32))
if T!=0{goto w
}
bt=br
x:if T!=0{goto y
}
U=S
z:V=int32(uint32(U)>>8)
if V!=0{goto A
}
bu=0
B:if V!=0{goto C
}
W=U
D:X=int32(uint32(W)>>4)
if X!=0{goto E
}
bv=0
F:if X!=0{goto G
}
Y=W
H:Z=int32(uint32(Y)>>2)
if Z!=0{goto I
}
bw=0
J:if Z!=0{goto K
}
bx=Y
L:aa=G<<5|base.B2i32(S!=br)|bt|bu|bv|bw+base.B2i32(1<uint32(bx))
h:if a8<aa{goto b
}
ab=0
ac= *_i32(a,uint32(b)+4)
ad=ac-1
cF=int32(*_u8(a,uint32(b)+16))
if cF&4!=0{goto M
}
if ac==0{goto N
}
cH= *_i32(a,uint32(b))
ao= *_i32(a,uint32(cH+ad<<2))
bQ=0
bR=16
ap=int32(uint32(ao)>>(uint(bR)%32))
if ap!=0{goto O
}
bS=bQ
P:if ap!=0{goto Q
}
aq=ao
R:ar=int32(uint32(aq)>>8)
if ar!=0{goto S
}
bT=0
T:if ar!=0{goto U
}
as=aq
V:at=int32(uint32(as)>>4)
if at!=0{goto W
}
bU=0
X:if at!=0{goto Y
}
au=as
Z:av=int32(uint32(au)>>2)
if av!=0{goto aa
}
bV=0
ab:if av!=0{goto ac
}
bW=au
ad:aw=ad<<5|base.B2i32(ao!=bQ)|bS|bT|bU|bV+base.B2i32(1<uint32(bW))
i:if aw<=a8{goto j
}
b:if l1!=0{goto ae
}
k:d=470
e=146
c:Fn17928(m)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Fn17929(m,9118823,d,8809965)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
aL=0
Fn17930(m,16,e,aL,aL)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
cd=aL
af:return cd
a:return 0
s:d=464
e=106
goto c
j:if l1!=0{goto ag
}
l:cY= *_i32(a,uint32(l0)+8)
cZ= *_i32(a,uint32(l0)+12)
c0=Fn17775(m,cY,cZ,l1)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if 0<c0{cd=1
goto af
}
d=476
e=107
goto c
t:cq= *_i32(a,uint32(c)+12)
if cq!=0{goto b
}
cr= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(cr)+40)
if f!=0{goto ah
}
aO=0
ai:if aO==0{goto aj
}
y= *_i32(a,uint32(c)+12)
if y!=0{goto ak
}
j=1
al:cs= *_i32(a,uint32(f)+12)
if y!=cs{k=j
goto d
}
g= *_i32(a,uint32(c)+4)
aQ= *_i32(a,uint32(f)+4)
if aQ<g{k=j
goto d
}
if y!=0{goto am
}
aR= -1
an:if g<aQ{goto m
}
if g<=0{goto ao
}
aS=g<<2-4
ct= *_i32(a,uint32(c))
cu= *_i32(a,uint32(f))
z=aS+ct
A=cu+aS
aT=g+1
ap:aU= *_i32(a,uint32(z))
aV= *_i32(a,uint32(A))
if uint32(aV)<uint32(aU){k=j
goto d
}
if uint32(aU)<uint32(aV){goto m
}
aW=4
aX=aT-1
if 2<=aX{z=z-aW
A=A-aW
aT=aX
goto ap
}
l=0
f:if 0<=l{goto b
}
cv= *_i32(a,uint32(b)+12)
if cv!=0{goto b
}
cw= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(cw)+40)
if h!=0{goto aq
}
aY=0
ar:if aY==0{goto as
}
B= *_i32(a,uint32(b)+12)
if B!=0{goto at
}
n=1
au:cx= *_i32(a,uint32(h)+12)
if B!=cx{o=n
goto e
}
i= *_i32(a,uint32(b)+4)
a0= *_i32(a,uint32(h)+4)
if a0<i{o=n
goto e
}
if B!=0{goto av
}
a1= -1
aw:if i<a0{goto n
}
if i<=0{goto ax
}
a2=i<<2-4
cy= *_i32(a,uint32(b))
cz= *_i32(a,uint32(h))
C=a2+cy
D=cz+a2
a3=i+1
ay:a4= *_i32(a,uint32(C))
a5= *_i32(a,uint32(D))
if uint32(a5)<uint32(a4){o=n
goto e
}
if uint32(a4)<uint32(a5){goto n
}
a6=4
a7=a3-1
if 2<=a7{C=C-a6
D=D-a6
a3=a7
goto ay
}
p=0
g:if 0<=p{goto b
}
goto j
ah:aO=c
goto ai
aj:if c!=0{goto az
}
aP=base.B2i32(f!=0)
aA:l=aP
goto f
az:aP= -1
goto aA
ak:j= -1
goto al
d:l=k
goto f
am:aR=1
goto an
m:k=aR
goto d
ao:l=0
goto f
aq:aY=b
goto ar
as:if b!=0{goto aB
}
aZ=base.B2i32(h!=0)
aC:p=aZ
goto g
aB:aZ= -1
goto aC
at:n= -1
goto au
e:p=o
goto g
av:a1=1
goto aw
n:o=a1
goto e
ax:p=0
goto g
u:a9= *_i32(a,uint32(c)+8)
if 0<a9{goto aD
}
bp=E
aE:if F!=0{goto aF
}
bq=0
aG:aa=bq
goto h
aD:cD= *_i32(a,uint32(c))
H=cD
q=G
ba=E
bb=a9
bc=E
aH:if q!=0{goto aI
}
I= -1
aJ:bd=0
be=16
J= *_i32(a,uint32(H))
K=int32(uint32(J)>>(uint(be)%32))
if K!=0{goto aK
}
bf=bd
aL:bg=0
if K!=0{goto aM
}
L=J
aN:N=int32(uint32(L)>>8)
if N!=0{goto aO
}
bh=bg
aP:if N!=0{goto aQ
}
O=L
aR:P=int32(uint32(O)>>4)
if P!=0{goto aS
}
bi=0
aT:if P!=0{goto aU
}
Q=O
aV:R=int32(uint32(Q)>>2)
if R!=0{goto aW
}
bj=0
aX:if R!=0{goto aY
}
bk=Q
aZ:if q!=0{goto a0
}
bl=bf|base.B2i32(J!=bg)|bh|bi|bj+base.B2i32(1<uint32(bk))
a1:bm=(I^-1)&32+ba+bl
bn=1
bo=bb-bn
if bo!=0{H=H+4
q=q-bn
ba=bm
bb=bo
bc=I
goto aH
}
bp=bm
goto aE
aI:I=bc
goto aJ
aK:bf=be
goto aL
aM:L=K
goto aN
aO:bh=8
goto aP
aQ:O=N
goto aR
aS:bi=4
goto aT
aU:Q=P
goto aV
aW:bj=2
goto aX
aY:bk=R
goto aZ
a0:bl=bd
goto a1
aF:bq=bp
goto aG
v:aa=0
goto h
w:bt=bs
goto x
y:U=T
goto z
A:bu=8
goto B
C:W=V
goto D
E:bv=4
goto F
G:Y=X
goto H
I:bw=2
goto J
K:bx=Z
goto L
M:by= *_i32(a,uint32(b)+8)
if 0<by{goto a2
}
bO=ab
a3:if ac!=0{goto a4
}
bP=0
a5:aw=bP
goto i
a2:cG= *_i32(a,uint32(b))
ae=cG
r=ad
bz=ab
bA=by
bB=ab
a6:if r!=0{goto a7
}
af= -1
a8:bC=0
bD=16
ag= *_i32(a,uint32(ae))
ah=int32(uint32(ag)>>(uint(bD)%32))
if ah!=0{goto a9
}
bE=bC
ba:bF=0
if ah!=0{goto bb
}
ai=ag
bc:aj=int32(uint32(ai)>>8)
if aj!=0{goto bd
}
bG=bF
be:if aj!=0{goto bf
}
ak=ai
bg:al=int32(uint32(ak)>>4)
if al!=0{goto bh
}
bH=0
bi:if al!=0{goto bj
}
am=ak
bk:an=int32(uint32(am)>>2)
if an!=0{goto bl
}
bI=0
bm:if an!=0{goto bn
}
bJ=am
bo:if r!=0{goto bp
}
bK=bE|base.B2i32(ag!=bF)|bG|bH|bI+base.B2i32(1<uint32(bJ))
bq:bL=(af^-1)&32+bz+bK
bM=1
bN=bA-bM
if bN!=0{ae=ae+4
r=r-bM
bz=bL
bA=bN
bB=af
goto a6
}
bO=bL
goto a3
a7:af=bB
goto a8
a9:bE=bD
goto ba
bb:ai=ah
goto bc
bd:bG=8
goto be
bf:ak=aj
goto bg
bh:bH=4
goto bi
bj:am=al
goto bk
bl:bI=2
goto bm
bn:bJ=an
goto bo
bp:bK=bC
goto bq
a4:bP=bO
goto a5
N:aw=0
goto i
O:bS=bR
goto P
Q:aq=ap
goto R
S:bT=8
goto T
U:as=ar
goto V
W:bU=4
goto X
Y:au=at
goto Z
aa:bV=2
goto ab
ac:bW=av
goto ad
ae:bX= *_i32(a,uint32(l1)+36)
if bX!=0{goto br
}
cI= *_i32(a,uint32(l1)+24)
bY=cI-1
*_i32(a,uint32(l1)+24)=bY
ax= *_i32(a,uint32(l1)+32)
cJ= *_i32(a,uint32(l1)+20)
s= *_i32(a,uint32(cJ+bY<<2))
if uint32(ax)<=uint32(s){goto o
}
bZ= *_i32(a,uint32(l1)+12)
t=ax-s
*_i32(a,uint32(l1)+12)=bZ-t
ay=1
az=(bZ-ay)&15
if t&ay==0{aA=t
aB=az
goto p
}
b0=1
b1=t-b0
if az!=0{aA=b1
aB=az-b0
goto p
}
cK= *_i32(a,uint32(l1)+4)
cL= *_i32(a,uint32(cK)+320)
*_i32(a,uint32(l1)+4)=cL
aA=b1
aB=15
p:if ax==s+ay{goto o
}
aC=aB
b2=aA
bs:if aC==0{goto bt
}
aD=aC-1
bu:if aD!=0{goto bv
}
cO= *_i32(a,uint32(l1)+4)
cP= *_i32(a,uint32(cO)+320)
*_i32(a,uint32(l1)+4)=cP
b3=15
bw:b4=b2-2
if b4!=0{aC=b3
b2=b4
goto bs
}
o: *_i32(a,uint32(l1)+40)=0
*_i32(a,uint32(l1)+32)=s
goto k
br: *_i32(a,uint32(l1)+36)=bX-1
goto k
bt:cM= *_i32(a,uint32(l1)+4)
cN= *_i32(a,uint32(cM)+320)
*_i32(a,uint32(l1)+4)=cN
aD=15
goto bu
bv:b3=aD-1
goto bw
ag:b5= *_i32(a,uint32(l1)+36)
if b5!=0{goto bx
}
cQ= *_i32(a,uint32(l1)+24)
b6=cQ-1
*_i32(a,uint32(l1)+24)=b6
aE= *_i32(a,uint32(l1)+32)
cR= *_i32(a,uint32(l1)+20)
u= *_i32(a,uint32(cR+b6<<2))
if uint32(aE)<=uint32(u){goto q
}
b7= *_i32(a,uint32(l1)+12)
v=aE-u
*_i32(a,uint32(l1)+12)=b7-v
aF=1
aG=(b7-aF)&15
if v&aF==0{aH=v
aI=aG
goto r
}
b8=1
b9=v-b8
if aG!=0{aH=b9
aI=aG-b8
goto r
}
cS= *_i32(a,uint32(l1)+4)
cT= *_i32(a,uint32(cS)+320)
*_i32(a,uint32(l1)+4)=cT
aH=b9
aI=15
r:if aE==u+aF{goto q
}
aJ=aI
ca=aH
by:if aJ==0{goto bz
}
aK=aJ-1
bA:if aK!=0{goto bB
}
cW= *_i32(a,uint32(l1)+4)
cX= *_i32(a,uint32(cW)+320)
*_i32(a,uint32(l1)+4)=cX
cb=15
bC:cc=ca-2
if cc!=0{aJ=cb
ca=cc
goto by
}
q: *_i32(a,uint32(l1)+40)=0
*_i32(a,uint32(l1)+32)=u
goto l
bx: *_i32(a,uint32(l1)+36)=b5-1
goto l
bz:cU= *_i32(a,uint32(l1)+4)
cV= *_i32(a,uint32(cU)+320)
*_i32(a,uint32(l1)+4)=cV
aK=15
goto bA
bB:cb=aK-1
goto bC
}
func Fn18104(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,b,l,n,e,o,p,q,h,r,s,i,d,f,g,t int32
var u,v,w,x,j,y,z,A,B,c int32
k=m.G0
b=k-48
m.G0=b
*_i32(a,uint32(b)+32)=l1
l=Fn17237(m,l0,9742251,b+32)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<=0{goto d
}
if l3==0{goto c
}
e=0
o=Fn17237(m,l0,9718051,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<=0{c=e
goto b
}
q=int32(*_u8(a,uint32(l2)))
if l3-1!=0{goto e
}
h=9844351
f: *_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+16)=q
r=Fn17237(m,l0,8605389,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r<=0{c=e
goto b
}
if l3==1{goto c
}
i=1
d=0
g:f=d+1
if f&15==0{goto h
}
i:x=int32(*_u8(a,uint32(d+(l2+i))))
if d==l3-2{goto j
}
j=9362624
k: *_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=x
y=Fn17237(m,l0,8605389,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if 0<y{goto l
}
c=0
b:m.G0=b+48
return c
a:return 0
d:c=0
goto b
c:A=Fn17237(m,l0,9843598,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=base.B2i32(0<A)
goto b
e:h=9362624
goto f
h:g=0
t=Fn17237(m,l0,9843598,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t<=0{c=g
goto b
}
v=Fn17237(m,l0,9718051,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<=0{c=g
goto b
}
goto i
j:j=9844351
goto k
l:if l3-i==f{goto c
}
d=f
goto g
}
func Fn18105(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,f,h,b,q,g,r,s,t,u,v,i,w,x,y int32
var z,A,j,B,C,k,D,E,F,l,G,H,n,I,J,o int32
var p,K,L,e int32
d=m.G0
c=d+ -64
m.G0=c
f= *_i32(a,uint32(l1)+28)
if f!=0{goto g
}
t= *_i32(a,uint32(l1))
u=Fn18103(m,l0,9717948,t)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u==0{goto c
}
i= *_i32(a,uint32(l1)+4)
if i!=0{goto h
}
i:y= *_i32(a,uint32(l1)+8)
z=Fn18103(m,l0,9717960,y)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{goto c
}
j= *_i32(a,uint32(l1)+12)
if j!=0{goto j
}
k:k= *_i32(a,uint32(l1)+16)
if k!=0{goto l
}
m:l= *_i32(a,uint32(l1)+32)
if l!= -1{goto n
}
o:n= *_i32(a,uint32(l1)+24)
if n!= -1{goto p
}
e:o=1
p= *_i32(a,uint32(l1)+36)
if p==0{e=o
goto d
}
*_i32(a,uint32(c))=p
K=Fn17237(m,l0,9773308,c)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if 0<K{e=o
goto d
}
c:e=0
d:m.G0=c- -64
return e
g:switch f-1126{case 0:h=24243360
goto f
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85:goto u
case 86:goto v
case 87:goto w
case 88:goto x
case 89:goto y
case 90:goto z
case 91:goto A
default:}
switch f-1{case 0:goto B
case 1:goto C
case 2:goto D
default:}
u:b=0
a:if b==0{goto E
}
q= *_i32(a,uint32(b))
g=q
F:if g==0{goto c
}
*_i32(a,uint32(c)+48)=g
r=Fn17237(m,l0,9741141,d+-16)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r<=0{goto c
}
e=1
goto d
f:b=h
goto a
D:h=24243724
goto f
C:b=24243696
goto a
B:b=24243668
goto a
A:b=24243640
goto a
z:b=24243612
goto a
y:b=24243584
goto a
x:b=24243556
goto a
w:b=24243528
goto a
v:b=24243500
goto a
t:b=24243472
goto a
s:b=24243444
goto a
r:b=24243416
goto a
q:b=24243388
goto a
E:g=0
goto F
b:return 0
h:w=Fn18103(m,l0,9717942,i)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{goto c
}
goto i
j:B=Fn18103(m,l0,9717954,j)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B==0{goto c
}
goto k
l:D= *_i32(a,uint32(l1)+20)
E=Fn18104(m,l0,9362287,k,D)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E==0{goto c
}
goto m
n: *_i32(a,uint32(c)+32)=l
G=Fn17237(m,l0,9773077,d+-32)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G<=0{goto c
}
goto o
p: *_i32(a,uint32(c)+16)=n
I=Fn17237(m,l0,9773180,d+-48)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if I<=0{goto c
}
goto e
goto e
}
func Fn18187(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,y,b,l,n,o,z,A,B,f,p,C,g,D,E,F int32
var q,G,r,H,I,J,K,L,c,s,t,u,N,d,O,v int32
var P,h,i,j,k,Q,R,w,S,T,U,V,W,X,Y,Z int32
var x int32
_=Y
e=0
y=m.G0
b=y-32
m.G0=b
l=b+28
n=b+8
if l!=0{goto d
}
e:if n!=0{goto f
}
g:f=b+16
p=b+12
C= *_i32(a,uint32(b)+8)
if f==0{goto b
}
g= *_i32(a,uint32(C)+4)
if g==0{goto h
}
D= *_i32(a,uint32(g))
*_i32(a,uint32(f))=D
if p==0{goto b
}
E= *_i32(a,uint32(g)+4)
*_i32(a,uint32(p))=E
b:F= *_i32(a,uint32(b)+16)
if F!=16{goto i
}
q= *_i32(a,uint32(b)+12)
G= *_i32(a,uint32(q)+8)
*_i32(a,uint32(b)+24)=G
r= *_i32(a,uint32(q))
H= *_i32(a,uint32(l0)+8)
if H==24179644{goto j
}
K=Fn18174(m,0,b+24,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=K
k:s=104
if c!=0{goto l
}
t=s
u=86
m:h=u
i=0
j=t
k=e
c:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9128737,h,8983607)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
w=0
Fn17930(m,5,j,w,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17052(m,k)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn18147(m,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
x=e
n:m.G0=b+32
return x
d:o= *_i32(a,uint32(l1)+4)
z= *_i32(a,uint32(o)+8)
*_i32(a,uint32(l))=z
A= *_i32(a,uint32(o))
*_i32(a,uint32(b+20))=A
goto e
f:B= *_i32(a,uint32(l1))
*_i32(a,uint32(n))=B
goto g
h: *_i32(a,uint32(f))= -1
goto b
o:Fn17052(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+8)
X= *_i32(a,uint32(W))
Y=Fn18579(m,l0,X,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
x=1
goto n
l:N= *_i32(a,uint32(b)+20)
d=Fn17110(m,b+28,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if d==0{goto p
}
v=Fn17003(m,d,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(c)+68)=v
if v!=0{goto o
}
h=97
i=c
j=109
k=d
goto c
i:t=105
u=77
goto m
j:I=Fn18176(m,0,b+24,r)
a=m.M
J=m.ExcPending
if J==0{c=I
goto k
}
a:return 0
p:h=91
i=c
j=s
k=e
goto c
}
func Fn18188(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,d,c,o,p,q,g,r,h,s,t,u,v,w,e int32
var x,y,i,z,A,f,B,j,C,D,E,F,k,G,H,I int32
var J,K,L,N,O,P,Q,R,l int32
n=m.G0
b=n-16
m.G0=b
*_i32(a,uint32(b)+12)=0
d= *_i32(a,uint32(l1)+12)
c=Fn17051(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto c
}
h=c+8
s= *_i32(a,uint32(l1)+8)
if s==24179644{goto d
}
v=Fn18175(m,d,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=v
e: *_i32(a,uint32(c))=e
if e<=0{goto f
}
A= *_i32(a,uint32(d)+68)
f=Fn17002(m,A,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if f==0{goto b
}
j=Fn17111(m,f,b+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17052(m,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if j<=0{goto g
}
H= *_i32(a,uint32(l1)+8)
I= *_i32(a,uint32(H))
J=Fn19055(m,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+12)
N=Fn20006(m,l0,J,16,c,L,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{l=1
goto h
}
b:P= *_i32(a,uint32(b)+12)
Fn18829(m,P,9128737,152)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17052(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
l=0
h:m.G0=b+16
return l
a:return 0
c:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9128737,124,8982923)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=0
Fn17930(m,5,524301,g,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
d:t=Fn18177(m,d,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=t
goto e
f:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9128737,129,8982923)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=0
Fn17930(m,5,524301,i,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
g:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9128737,143,8982923)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k=0
Fn17930(m,5,524301,k,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
goto b
}
func Fn18601(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,A,b,n,o,e,h,B,C,D,p,E,q,f,g,F int32
var G,H,i,r,s,I,t,J,K,j,k,u,l,v,L,w int32
var N,O,x,P,y,Q,R,d int32
var z,S,T int64
c=0
A=m.G0
b=A-2128
m.G0=b
if l1==c{d=c
goto a
}
if l2==0{d=c
goto a
}
n=b+32
o=2048
base.MemoryFill(m,n,int32(0),o)
e=b+2080
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=o
*_i32(a,uint32(e)+8)=n
*_i32(a,uint32(e)+4)=2
*_i32(a,uint32(e))=l1
h=b+12
*_i32(a,uint32(h)+16)=0
z=0
*_i64(a,uint32(h)+8)=z
*_i64(a,uint32(h))=z
B= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+2116)=B
S= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+2108)=S
T= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+2100)=T
C=Fn18593(m,l0,b+2080)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C!=0{i=0
r=c
goto c
}
p=b+2080
if p==0{goto e
}
E= *_i32(a,uint32(p)+16)
q=base.B2i32(E!= -1)
f:if q==0{d=c
goto a
}
f= *_i32(a,uint32(b)+2096)
if f==0{d=c
goto a
}
g=Fn18827(m,f,9133819,2166)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if g==0{d=c
goto a
}
*_i32(a,uint32(b)+2092)=f
*_i32(a,uint32(b)+2088)=g
G=Fn18593(m,l0,b+2080)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G!=0{i=g
r=f
goto c
}
k=g
u=f
l=0
g:v=b+2080
if v==0{goto h
}
L= *_i32(a,uint32(v)+16)
w=base.B2i32(L!= -1)
i:if w!=0{goto j
}
Fn18829(m,k,9133819,2184)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
d=l
a:m.G0=b+2128
return d
k:x=b+2080
if x==0{goto l
}
P= *_i32(a,uint32(x)+16)
y=base.B2i32(P!= -1)
m:if y!=0{goto n
}
d:d=j
goto a
c:s=b+2080
if s==0{goto o
}
I= *_i32(a,uint32(s)+16)
t=base.B2i32(I!= -1)
p:if t!=0{goto q
}
j=c
r:if i==0{goto k
}
k=i
u=r
l=j
goto g
b:return 0
e:q=0
goto f
o:t=0
goto p
q:J=Fn18909(m,b+2080,l2)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
j=J
goto r
h:w=0
goto i
j:Fn18831(m,k,u,9133819,2182)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
d=l
goto a
l:y=0
goto m
n:Q= *_i32(a,uint32(b)+2092)
Fn18832(m,b+32,Q)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
goto d
goto d
}
func Fn18705(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var q,b,h,i,e,r,c,f,s,d,g,t,j,k,u,v int32
var w,l,n,x,y,o,z int32
var A,B,C,D,E,F,p,G,H int64
q=m.G0
b=q-144
m.G0=b
*_i32(a,uint32(b)+140)=l3
h=b+32
*_i64(a,uint32(h)+12)= -4294967292
*_i32(a,uint32(h)+8)=b+140
*_i32(a,uint32(h)+4)=1
*_i32(a,uint32(h))=8972887
i=b+52
if l4!=0{goto c
}
c=i
d:if l6!=0{goto e
}
d=c
f:if l8!=0{goto g
}
j=d
h:k=b+12
*_i32(a,uint32(k)+16)=0
p=0
*_i64(a,uint32(k)+8)=p
*_i64(a,uint32(k))=p
u= *_i32(a,uint32(b)+28)
*_i32(a,uint32(j)+16)=u
G= *_i64(a,uint32(b)+20)
*_i64(a,uint32(j)+8)=G
H= *_i64(a,uint32(b)+12)
*_i64(a,uint32(j))=H
v=Fn18403(m,l0,l1,l2,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l=0
n=base.B2i32(l<v)
if n==l{goto i
}
b:m.G0=b+144
return n
c:e=b+12
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=l5
*_i32(a,uint32(e)+8)=l4
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=8498039
r= *_i32(a,uint32(b)+28)
*_i32(a,uint32(i)+16)=r
A= *_i64(a,uint32(b)+20)
*_i64(a,uint32(i)+8)=A
B= *_i64(a,uint32(b)+12)
*_i64(a,uint32(i))=B
c=b+72
goto d
e:f=b+12
*_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=l7
*_i32(a,uint32(f)+8)=l6
*_i32(a,uint32(f)+4)=5
*_i32(a,uint32(f))=8418371
s= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+16)=s
C= *_i64(a,uint32(b)+20)
*_i64(a,uint32(c)+8)=C
D= *_i64(a,uint32(b)+12)
*_i64(a,uint32(c))=D
d=c+20
goto f
g:g=b+12
*_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=l9
*_i32(a,uint32(g)+8)=l8
*_i32(a,uint32(g)+4)=5
*_i32(a,uint32(g))=8702808
t= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d)+16)=t
E= *_i64(a,uint32(b)+20)
*_i64(a,uint32(d)+8)=E
F= *_i64(a,uint32(b)+12)
*_i64(a,uint32(d))=F
j=d+20
goto h
a:return 0
i:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9127827,269,8877738)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
o=0
Fn17930(m,57,164,o,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn18739(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,k,l,n,o,p,q,g,r,h,c,s,i,j,e,b int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,f int32
d=0
if l0!=0{b=l0
goto b
}
k=Fn19032(m,28161076,11602)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
if k==0{c=d
goto a
}
n= *(*int32)(unsafe.Add(a,_consts[87]))
if n==0{c=d
goto a
}
o=Fn19032(m,28161084,11603)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
if o==0{c=d
goto a
}
q= *(*int32)(unsafe.Add(a,_consts[88]))
if q==0{c=d
goto a
}
g= *(*int32)(unsafe.Add(a,_consts[89]))
if uint32(g)<=255{goto e
}
h=0
f:c=h
a:s=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
i=s&1
if i!=0{goto g
}
j=c
h:if c!=0{goto i
}
e=j
j:if c!=0{b=e
goto b
}
if i==0{f=d
goto d
}
b=e
b:switch l1{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:goto p
case 6:goto q
default:f=d
case 10:goto r
case 11:goto s
case 12:goto t
case 14:goto u
case 15:goto v
case 16:goto w
case 17:goto x
case 18:goto y
case 20:goto z
case 21:goto A
case 22:goto B
case 23:goto C
}
d:return f
c:return 0
e:r= *_i32(a,uint32(g<<3)+uint32(_consts[91]))
h=r
goto f
g:j=28160908
goto h
i:e=c
goto j
C:K= *_i32(a,uint32(b)+80)
f=K
goto d
A:return b+152
B:J= *_i32(a,uint32(b)+148)
return J
t:I= *_i32(a,uint32(b)+144)
return I
v:H= *_i32(a,uint32(b)+140)
return H
r:G= *_i32(a,uint32(b)+136)
return G
z:F= *_i32(a,uint32(b)+132)
return F
s:E= *_i32(a,uint32(b)+128)
return E
y:D= *_i32(a,uint32(b)+124)
return D
x:C= *_i32(a,uint32(b)+120)
return C
w:B= *_i32(a,uint32(b)+116)
return B
q:A= *_i32(a,uint32(b)+112)
return A
p:z= *_i32(a,uint32(b)+108)
return z
u:y= *_i32(a,uint32(b)+104)
return y
m:x= *_i32(a,uint32(b)+100)
return x
o:w= *_i32(a,uint32(b)+96)
return w
l:v= *_i32(a,uint32(b)+92)
return v
k:u= *_i32(a,uint32(b)+88)
return u
n:t= *_i32(a,uint32(b)+84)
return t
}
func Fn19051(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var o,v,w,x,g,a,p,b,d,y,z,A,B,h,i,j int32
var q,r,s,t,e,c,C,D,E,F,u,k,l,f,n,G int32
o=0
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
m.G0=x-32
if l2==0{goto h
}
if 0<l2{goto i
}
if l6&2!=0{l=0
goto a
}
f=o
b:n=f
d:G=m.G0
m.G0=G+32
return n
g:base.Wasm_trap_unreachable()
for{}
h:n=0
goto d
a:f=l+l1
goto b
e:if l6&2==0{f=d
goto b
}
if r!=0{f=d
goto b
}
s=0
if b<=s{l=s
goto a
}
t=1
e=l1+l3*(a+int32(uint32(p)>>(uint(t)%32))-t)
c=b
j:if l5!=0{goto k
}
E=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l0,e)
F=m.ExcPending
if F!=0{goto c
}
if E!=0{k=c
goto f
}
l:u=1
if u<c{e=0-l3+e
c=c-u
goto j
}
k=0
f:l=l3*k
goto a
i:g=l2
a=o
m:p=g-a
b=a+int32(uint32(p)>>1)
d=l1+b*l3
if l5!=0{goto n
}
A=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l0,d)
B=m.ExcPending
if B!=0{goto c
}
h=A
o:if 0<=h{goto p
}
i=a
j=b
q:if i<j{g=j
a=i
goto m
}
q=1
if l6&q!=0{r=q
goto e
}
n=0
goto d
n:y=m.T0[l5].(func(*base.Module,int32,int32,int32)int32)(m,l4,l0,d)
z=m.ExcPending
if z==0{h=y
goto o
}
c:return 0
p:if h!=0{i=b+1
j=g
goto q
}
r=0
goto e
k:C=m.T0[l5].(func(*base.Module,int32,int32,int32)int32)(m,l4,l0,e)
D=m.ExcPending
if D!=0{goto c
}
if C==0{goto l
}
k=c
goto f
}
func Fn19166(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,l,f,n,o,p,q,r,s,t,u,v,w,x,g,y int32
var z,A,B,C,D,E,b,F,G,h,H,e,I,J,K,i int32
var L,c,N,O,d,P,j int32
_,_,_=q,u,B
if l0== -1{goto d
}
q=Fn17932(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn18096(m,l0,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto e
}
B=Fn17933(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn18481(m,l0,l4,l6)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=D
b:if b==0{goto f
}
e=Fn19159(m,b,24125804,l2,l3,l5,l6)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if e==0{goto g
}
c=Fn18827(m,8,9132256,83)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if c==0{goto h
}
*_i32(a,uint32(c)+4)=e
*_i32(a,uint32(c))=b
d=c
c:if d!=0{goto i
}
Fn17140(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j=0
j:return j
d:if l1==0{goto k
}
o=Fn17542(m,l1,l4,-1,l6)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=o
goto b
k:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9132256,27,8429464)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=0
Fn17930(m,35,786690,f,f)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
e:u=Fn17935(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l1==0{goto l
}
z=Fn17542(m,l1,l4,l0,l6)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=z
goto b
l:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9132256,37,8429464)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
Fn17930(m,35,786690,g,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
f:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9132256,48,8429464)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=0
Fn17930(m,35,524301,h,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return 0
g:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9132256,79,8430514)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
i=0
Fn17930(m,35,103,i,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=0
goto c
h:Fn17052(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=0
goto c
i:j=d
goto j
}
func Fn19584(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,c,f,g,h,i,j,k,l,n,o,p,d,q,r int32
var s,t,u,v,w,x,y,z,A,B int32
_,_,_,_,_=h,k,o,s,A
e=m.G0
b=e-80
m.G0=b
c= *_i32(a,uint32(l1))
if c!=0{goto d
}
e:g= *_i32(a,uint32(l1)+4)
if 0<g{goto f
}
g:j= *_i32(a,uint32(l1)+8)
if 0<j{goto h
}
i:n= *_i32(a,uint32(l1)+16)
if 0<n{goto j
}
k:d= *_i32(a,uint32(l1)+12)
if d!=0{goto l
}
m:r= *_i32(a,uint32(l1)+20)
if 0<r{goto n
}
c:u= *_i32(a,uint32(l1))
if u!=0{goto a
}
v= *_i32(a,uint32(l1)+4)
if 0<v{goto a
}
w= *_i32(a,uint32(l1)+8)
if 0<w{goto a
}
x= *_i32(a,uint32(l1)+16)
if 0<x{goto a
}
y= *_i32(a,uint32(l1)+12)
if y!=0{goto a
}
z= *_i32(a,uint32(l1)+20)
if 0<z{goto a
}
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l3
A=Fn17237(m,l2,9789999,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
a:m.G0=b+80
return 1
d:Fn19576(m,l2,c,l3)
a=m.M
f=m.ExcPending
if f==0{goto e
}
b:return 0
f: *_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=l3
h=Fn17237(m,l2,9731463,b- -64)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto g
h: *_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=l3
k=Fn17237(m,l2,9731522,b+48)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto i
j: *_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=l3
o=Fn17237(m,l2,9775211,b+32)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto k
l:Fn19577(m,l2,8561025,d,l3)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto m
n: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l3
s=Fn17237(m,l2,9731490,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto c
goto c
}
func Fn19781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,f,s,x,n,b,o,y,t,z,q,e,c,A,r,B int32
var p,C,D,E,u,F,v,G,H,g,h,i,I,J,j,k int32
var l,K,L,N,w int32
d=0
f= *_i32(a,uint32(l3))
if l0==d{b=d
goto d
}
s=Fn18840(m,l0,9127126,47)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if s!=0{b=s
goto d
}
n=0
if f==n{g=n
h=d
i=n
goto b
}
j=n
k=d
l=n
c:Fn18829(m,j,9127126,74)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn18829(m,l,9127126,75)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn18829(m,k,9127126,76)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
w=0
g:return w
b:I= *_i32(a,uint32(l3))
Fn19439(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l3))=0
j=g
k=h
l=i
goto c
d:if l1==0{e=d
goto e
}
o=0
y=Fn37982(m,l1,o,l2)
a=m.M
if y!=0{goto h
}
t=Fn18841(m,l1,l2,9127126,53)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if t!=0{e=t
goto e
}
q=0
if f==q{g=o
h=q
i=b
goto b
}
j=o
k=q
l=b
goto c
a:return 0
e:c=Fn18826(m,12,9127126,57)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c==0{goto i
}
if f!=0{goto j
}
p=Fn19435(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if p!=0{goto k
}
l: *_i32(a,uint32(l3))=p
if p!=0{v=p
goto f
}
Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9127126,60,8880515)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
u=0
Fn17930(m,34,524303,u,u)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=c
h=e
i=b
goto b
h:if f==0{g=o
h=d
i=b
goto b
}
j=o
k=d
l=b
goto c
i:r=0
if f==r{g=r
h=e
i=b
goto b
}
j=r
k=e
l=b
goto c
f: *_i32(a,uint32(c)+8)=e
*_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c))=0
G=Fn19448(m,v,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{w=1
goto g
}
if f!=0{j=c
k=e
l=b
goto c
}
g=c
h=e
i=b
goto b
j:B= *_i32(a,uint32(l3))
v=B
goto f
k: *_i32(a,uint32(p)+24)=12208
goto l
}
func Fn19798(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,R,d,v,w,S,x,y,T,U,h,e,z,b,V,j int32
var A,B,W,X,l,C,r,Y,Z,D,i,E,aa,ab,n,s int32
var ac,ad,F,k,G,ae,af,o,H,t,ag,I,ah,J,K,p int32
var ai,aj,q,L,u,ak,c,N,O,P,Q,f int32
var al,am int64
g=0
R=m.G0
d=R-32
m.G0=d
v=58
w=Fn37989(m,l1,v)
a=m.M
S=int32(*_u8(a,uint32(w)))
if S==v{goto j
}
x=g
k:if x!=0{goto l
}
b=0
V=int32(*_u8(a,uint32(l1)))
j=l1
A=b
B=V
m:W=Fn18776(m,base.I32_extend8_s(B))
a=m.M
if W==0{c=b
goto a
}
X=int32(*_i8(a,uint32(j)))
l=X+A*10-48
if 255<uint32(l){c=b
goto a
}
C=j+1
r=int32(*_u8(a,uint32(C)))
if r==0{goto d
}
if r==46{goto d
}
if l!=0{j=C
A=l
B=r
goto m
}
c=b
a:if c!=0{goto n
}
N=b
o:f=N
b:m.G0=d+32
return f
e:al= *_i64(a,uint32(d)+12)
*_i64(a,uint32(l0)+8)=al
am= *_i64(a,uint32(d)+4)
*_i64(a,uint32(l0))=am
f=16
goto b
c:if e<0{goto e
}
if e!=0{goto p
}
q:O=l0+e
P=16-h
if P!=0{goto r
}
s:if h==e{goto f
}
Q=h-e
if Q==0{goto f
}
base.MemoryCopy(m,O-h+16,d+4+e,Q)
f:f=16
goto b
j:x=w
goto k
l:y=0
*_i32(a,uint32(d)+28)=y
*_i64(a,uint32(d)+20)= -4294967296
T=Fn17613(m,l1,58,y,12213,d+4)
a=m.M
U=m.ExcPending
if U!=0{goto t
}
if T==0{f=g
goto b
}
h= *_i32(a,uint32(d)+20)
e= *_i32(a,uint32(d)+24)
if e== -1{goto u
}
if h==16{f=g
goto b
}
z= *_i32(a,uint32(d)+28)
if 3<z{f=g
goto b
}
switch z-2{case 0:goto v
case 1:goto w
default:}
if e==0{f=g
goto b
}
if h==e{f=g
goto b
}
goto c
t:return 0
u:if h!=16{f=g
goto b
}
goto e
w:if h<=0{goto c
}
f=g
goto b
v:if e==0{goto c
}
if h==e{goto c
}
f=g
goto b
x: *_u8(a,uint32(l0))=uint8(l)
Y=int32(*_u8(a,uint32(j+1)))
if Y!=46{c=b
goto a
}
Z=int32(*_u8(a,uint32(j+2)))
D=0
i=j+4
E=Z
y:aa=Fn18776(m,base.I32_extend8_s(E))
a=m.M
if aa==0{c=b
goto a
}
ab=int32(*_i8(a,uint32(i-2)))
n=ab+D*10-48
if 255<uint32(n){c=b
goto a
}
s=int32(*_u8(a,uint32(i-1)))
if s==0{goto g
}
if s==46{goto g
}
if n!=0{D=n
i=i+1
E=s
goto y
}
c=b
goto a
d:goto x
z: *_u8(a,uint32(l0)+1)=uint8(n)
ac=int32(*_u8(a,uint32(i-1)))
if ac!=46{c=b
goto a
}
ad=int32(*_u8(a,uint32(i)))
F=0
k=i
G=ad
A:ae=Fn18776(m,base.I32_extend8_s(G))
a=m.M
if ae==0{c=b
goto a
}
af=int32(*_i8(a,uint32(k)))
o=af+F*10-48
if 255<uint32(o){c=b
goto a
}
H=k+1
t=int32(*_u8(a,uint32(H)))
if t==0{goto h
}
if t==46{goto h
}
if o!=0{F=o
k=H
G=t
goto A
}
c=b
goto a
g:goto z
B: *_u8(a,uint32(l0)+2)=uint8(o)
ag=int32(*_u8(a,uint32(k+1)))
if ag!=46{c=b
goto a
}
I=k+2
ah=int32(*_u8(a,uint32(I)))
J=0
K=ah
p=I
C:ai=Fn18776(m,base.I32_extend8_s(K))
a=m.M
if ai==0{c=b
goto a
}
aj=int32(*_i8(a,uint32(p)))
q=aj+J*10-48
if 255<uint32(q){c=b
goto a
}
L=p+1
u=int32(*_u8(a,uint32(L)))
if u==0{goto i
}
if u==46{goto i
}
if q!=0{J=q
K=u
p=L
goto C
}
c=b
goto a
h:goto B
D: *_u8(a,uint32(l0)+3)=uint8(q)
ak=int32(*_u8(a,uint32(p+1)))
c=base.B2i32(ak==0)
goto a
i:goto D
n:N=4
goto o
p:base.MemoryCopy(m,l0,d+4,e)
goto q
r:base.MemoryFill(m,O,int32(0),P)
goto s
}
func Fn20415(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,D,E,F,q,r,G,s,H,t,I,aw,ax,ay,az,aA int32
var J,c,K,L,N,O,P,Q,R,S,f,u,v,T,g,h int32
var U,w,x,V,y,W,z,X,Y,Z,aB,aC,aa,ab,ac,ad int32
var ae,i,j,af,aD,ag,aE int32
var ah,A,ai,B,k,aF,aG,aH,aj,b,ak,al,C,l,n,o int64
var p,am,an,ao,ap,aI,aJ,aq,d,ar,as,at,au,av int64
e= *_i32(a,uint32(l0)+224)
if e!=0{D=l0+208
E=1
*_u8(a,uint32(D+e))=uint8(E)
if 15<uint32(e+E){}else{F=15-e
if F==0{}else{base.MemoryFill(m,l0+e+209,int32(0),F)
}
}
q= *_i32(a,uint32(l0)+24)
r=2
G=int32(uint32(q)>>(uint(r)%32))+q
s= *_i32(a,uint32(l0)+28)
H=int32(uint32(s)>>(uint(r)%32))+s
ah=base.I64_extend_i32_u(H)
t= *_i32(a,uint32(l0)+32)
I=int32(uint32(t)>>(uint(r)%32))+t
A=base.I64_extend_i32_u(I)
aw= *_i32(a,uint32(l0)+16)
ax= *_i32(a,uint32(l0)+12)
ay= *_i32(a,uint32(l0)+8)
az= *_i32(a,uint32(l0)+4)
aA= *_i32(a,uint32(l0))
ai=base.I64_extend_i32_u(s)
B=base.I64_extend_i32_u(q)
J= *_i32(a,uint32(l0)+20)
k=base.I64_extend_i32_u(J)
c=D
K=16
L=ax
N=aw
O=aA
P=ay
Q=az
for{aF=int64(*_u32(a,uint32(c+12)))
aG=int64(*_u32(a,uint32(c+8)))
R= *_i32(a,uint32(c))
S=R+O
aH=int64(*_u32(a,uint32(c+4)))
aj=base.I64_extend_i32_u(base.B2i32(uint32(S)<uint32(R)))+(aH+base.I64_extend_i32_u(Q))
b=32
ak=aG+base.I64_extend_i32_u(P)+int64(uint64(aj)>>(uint(b)%64))
al=aF+base.I64_extend_i32_u(L)+int64(uint64(ak)>>(uint(b)%64))
f=0+N+base.I32_wrap_i64(int64(uint64(al)>>(uint(b)%64)))
C=4294967295
l=aj&C
n=base.I64_extend_i32_u(S)
o=ak&C
p=al&C
am=l*A+n*k+o*ah+p*base.I64_extend_i32_u(G)
an=base.I64_extend_i32_u(f*G)+(l*k+n*B+o*A+p*ah+int64(uint64(am)>>(uint(b)%64)))
ao=base.I64_extend_i32_u(f*H)+(l*B+n*ai+o*k+p*A)+int64(uint64(an)>>(uint(b)%64))
ap=base.I64_extend_i32_u(f*I)+(l*ai+n*base.I64_extend_i32_u(t)+o*B+p*k)+int64(uint64(ao)>>(uint(b)%64))
u=f*J+base.I32_wrap_i64(int64(uint64(ap)>>(uint(b)%64)))
v=int32(uint32(u)>>2)+u&-4
T=base.I32_wrap_i64(am)
g=v+T
h=31
U=base.I32_wrap_i64(an)
w=int32(uint32(g^v|(v^T)^g)>>(uint(h)%32))+U
x= -1
V=base.I32_wrap_i64(ao)
y=int32(uint32((w^x)&U)>>(uint(h)%32))+V
W=base.I32_wrap_i64(ap)
z=int32(uint32((y^x)&V)>>(uint(h)%32))+W
X=int32(uint32((z^x)&W)>>(uint(h)%32))+u&3
Y=16
Z=K-Y
if 15<uint32(Z){c=c+Y
K=Z
L=z
N=X
O=g
P=y
Q=w
continue
}
break
break
}
*_i32(a,uint32(l0)+16)=X
*_i32(a,uint32(l0)+12)=z
*_i32(a,uint32(l0)+8)=y
*_i32(a,uint32(l0)+4)=w
*_i32(a,uint32(l0))=g
}else{}
aB= *_i32(a,uint32(l0)+204)
aI=int64(*_u32(a,uint32(l0)+200))
aJ=int64(*_u32(a,uint32(l0)+196))
aC= *_i32(a,uint32(l0)+16)
aa= *_i32(a,uint32(l0)+12)
ab= *_i32(a,uint32(l0)+8)
ac= *_i32(a,uint32(l0)+4)
ad= *_i32(a,uint32(l0))
aq=base.I64_extend_i32_u(ad)+5
d=32
ar=base.I64_extend_i32_u(ac)+int64(uint64(aq)>>(uint(d)%64))
as=base.I64_extend_i32_u(ab)+int64(uint64(ar)>>(uint(d)%64))
at=base.I64_extend_i32_u(aa)+int64(uint64(as)>>(uint(d)%64))
ae=int32(uint32(aC+base.I32_wrap_i64(int64(uint64(at)>>(uint(d)%64))))>>2)
i=ae-1
j=0-ae
af=i&ad|j&base.I32_wrap_i64(aq)
aD= *_i32(a,uint32(l0)+192)
ag=af+aD
*_i32(a,uint32(l1))=ag
au=base.I64_extend_i32_u(base.B2i32(uint32(ag)<uint32(af)))+(aJ+base.I64_extend_i32_u(i&ac|j&base.I32_wrap_i64(ar)))
*_u32(a,uint32(l1)+4)=uint32(au)
av=aI+base.I64_extend_i32_u(i&ab|j&base.I32_wrap_i64(as))+int64(uint64(au)>>(uint(d)%64))
*_u32(a,uint32(l1)+8)=uint32(av)
*_i32(a,uint32(l1)+12)=base.I32_wrap_i64(int64(uint64(av)>>(uint(d)%64)))+(aB+(i&aa|j&base.I32_wrap_i64(at)))
Fn18832(m,l0,240)
a=m.M
aE=m.ExcPending
if aE!=0{return
}
return
}
func Fn20667(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,N,b,O,p,P,q,r,Q,s,t,f,g,u,h,i int32
var R,S,v,c,j,w,x,k,y,z,T,d,A,U,V,l int32
var B,C,n,D,E,F,G,H,W,I,o,J,K,X int32
var Y,Z,L int64
e=0
N=m.G0
b=N-1040
m.G0=b
O= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l2))
if p==e{}else{P= *_i32(a,uint32(l2)+4)
q=P<<10
if q==0{}else{base.MemoryFill(m,p,int32(0),q)
}
}
r= *_i32(a,uint32(l0)+4)
if r!=0{Q= *_i32(a,uint32(l0)+8)
s=Q
t=r
f=O
g=e
u=e
for{if s==0{I=0
o=t
J=f
}else{h=f
i=0
for{R= *_i32(a,uint32(l1))
S=m.G0
v=S-16
c=0
for{Y=int64(*_u32(a,uint32(R+i<<10+c)))
Z=int64(*_u32(a,uint32(h+c)))
L=Y*Z
j=base.I32_wrap_i64(int64(uint64(L*4236238847&4294967295*8380417+L)>>32))
w=j-8380417
x= -1
k=w&(j^x)>>31
*_i32(a,uint32(v)+8)=k
y=k^x
*_i32(a,uint32(v)+12)=y
*_i32(a,uint32(b+12+c))=w&y|j&k
z=c+4
if z!=1024{c=z
continue
}
break
break
}
T= *_i32(a,uint32(l2))
d=0
for{A=d+(T+g)
U= *_i32(a,uint32(A))
V= *_i32(a,uint32(b+12+d))
l=U+V
B=l-8380417
C= -1
n=B&(l^C)>>31
*_i32(a,uint32(b)+1036)=n
D=n^C
*_i32(a,uint32(b)+1036)=D
*_i32(a,uint32(A))=D&B|l&n
E=d+4
if E!=1024{d=E
continue
}
break
break
}
F=h+1024
G=i+1
H= *_i32(a,uint32(l0)+8)
if uint32(G)<uint32(H){h=F
i=G
continue
}
break
break
}
W= *_i32(a,uint32(l0)+4)
I=H
o=W
J=F
}
K=u+1
if uint32(K)<uint32(o){s=I
t=o
f=J
g=g+1024
u=K
continue
}
break
break
}
}else{}
Fn18832(m,b+12,1024)
a=m.M
X=m.ExcPending
if X!=0{return
}
m.G0=b+1040
return
}
func Fn20928(m*base.Module,l0 int32){a:=m.M
var k,l,b,e,f,n,G,c,o,p,q,r,s,t,u,g int32
var v,w,H,x,h,y,z,I,i,A,d,B,J,C,D,j int32
var E,F,K int32
k=24446096
l=2
for{b=l<<1
e=k
f=0
for{n=e+2
G=int32(*_u16(a,uint32(e)+2))
c=f
for{o=c+(l0+b)
p=l0+c
q=int32(*_u16(a,uint32(p)))
r=int32(*_u16(a,uint32(o)))
s=3329
t=(q-r+s)*G
u=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(t)*5039)>>24))*62207+t
g=base.I32_extend16_s(u-s)
v=0
if v<g{w=g
}else{w=v
}
H=int32(uint32(g)>>15)&u|w
*_u16(a,uint32(o))=uint16(H)
x=q+r
h=base.I32_extend16_s(x-3329)
y=0
if y<h{z=h
}else{z=y
}
I=int32(uint32(h)>>15)&x|z
*_u16(a,uint32(p))=uint16(I)
i=c+2
if uint32(l0+i)<uint32(l0+(f+b)){c=i
continue
}
break
break
}
A=i+b
if A-2<510{e=n
f=A
continue
}
break
break
}
if b<256{k=n
l=b
continue
}
break
break
}
d=0
for{B=l0+d
J=int32(*_u16(a,uint32(B)))
C=J*3303
D=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(C)*5039)>>24))*62207+C
j=base.I32_extend16_s(D-3329)
E=0
if E<j{F=j
}else{F=E
}
K=int32(uint32(j)>>15)&D|F
*_u16(a,uint32(B))=uint16(K)
if uint32(d)<510{d=d+2
continue
}
break
break
}
return
}
func Fn21029(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,s,b,j,t,k,e,u,l,n,v,w,x,y,z,g int32
var A,o,B,C,D,E,F,G,H,I,J,K,L,p,N,O int32
var c,P,Q,h,R,S,i,T,U,q,f,V,W,X,r int32
d=0
s=m.G0
b=s-32
m.G0=b
j= *_i32(a,uint32(l2))
if j==d{goto d
}
t= *_i32(a,uint32(j)+4)
k=t
e: *_i32(a,uint32(b)+24)=0
e=Fn17069(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if e==0{f=d
goto b
}
l=b+28
n=b+24
if l!=0{goto f
}
g:if n!=0{goto h
}
i:g=b+16
A= *_i32(a,uint32(b)+24)
if g==0{goto c
}
o= *_i32(a,uint32(A)+4)
if o==0{goto j
}
B= *_i32(a,uint32(o))
*_i32(a,uint32(g))=B
c:C= *_i32(a,uint32(b)+16)
if C!= -1{goto k
}
I= *_i32(a,uint32(b)+24)
J= *_i32(a,uint32(I))
K=Fn19065(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
p= *_i32(a,uint32(l2)+260)
N= *_i32(a,uint32(p)+12)
if K!=N{f=d
goto b
}
O= *_i32(a,uint32(p))
c=Fn20895(m,k,l2+4,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if c==0{f=d
goto b
}
Q= *_i32(a,uint32(b)+28)
h= *_i32(a,uint32(b)+20)
R= *_i32(a,uint32(c)+144)
S= *_i32(a,uint32(R)+12)
if h==S<<2{goto l
}
q=0
m:if q!=0{goto n
}
f=c
b:Fn17071(m,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn20896(m,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
r=d
o:m.G0=b+32
return r
d:k=0
goto e
n:Fn17071(m,e)
a=m.M
X=m.ExcPending
if X==0{r=c
goto o
}
a:return 0
f:v= *_i32(a,uint32(e)+8)
w= *_i32(a,uint32(v)+8)
*_i32(a,uint32(l))=w
x= *_i32(a,uint32(e)+8)
y= *_i32(a,uint32(x))
*_i32(a,uint32(b+20))=y
goto g
h:z= *_i32(a,uint32(e)+4)
*_i32(a,uint32(n))=z
goto i
j: *_i32(a,uint32(g))= -1
goto c
k:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9118978,659,9366930)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l2)+260)
G= *_i32(a,uint32(F))
*_i32(a,uint32(b))=G
Fn17930(m,57,249,8415189,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=d
goto b
l:if h!=0{goto p
}
q:i=1
*_i32(a,uint32(c)+140)=i
T= *_i32(a,uint32(c)+144)
U= *_i32(a,uint32(T)+12)
*_i32(a,uint32(c)+128)=c+U<<(uint(i)%32)
q=i
goto m
p:base.MemoryCopy(m,c,Q,h)
goto q
}
func Fn21638(m*base.Module,l0 int32)int32{a:=m.M
var l,b,n,e,f,o,p,q,r,s,t,u,v,w,x,y int32
var z,A,g,h,d,i,B,C,j,D,k,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S int32
var T,c int64
l= *_i32(a,uint32(l0))
b=Fn18827(m,48,9130650,334)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c: *_i32(a,uint32(b))=l
e= *_i32(a,uint32(l0)+4)
if e!=0{goto e
}
f:p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l0)+28)
r=Fn20074(m,p,q,b+24,b+28)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
t= *_i32(a,uint32(l0)+32)
u= *_i32(a,uint32(l0)+36)
v=Fn20074(m,t,u,b+32,b+36)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto b
}
x= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(l0)+20)
z=Fn20074(m,x,y,b+16,b+20)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto b
}
g=8
h=b+g
d=l0+g
i= *_i32(a,uint32(d)+4)
if i!=0{goto g
}
j=0
h: *_i32(a,uint32(h)+4)=j
D= *_i32(a,uint32(d))
*_i32(a,uint32(h))=D
k=1
i:if k!=0{T= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=T
return b
}
b:E= *_i32(a,uint32(b))
F= *_i32(a,uint32(b)+4)
Fn18459(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn20067(m,b+8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+16)
J= *_i32(a,uint32(b)+20)
Fn18831(m,I,J,9130650,374)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+24)
N= *_i32(a,uint32(b)+28)
Fn18831(m,L,N,9130650,375)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+32)
Q= *_i32(a,uint32(b)+36)
Fn18831(m,P,Q,9130650,376)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+44)=0
c=0
*_i64(a,uint32(b)+36)=c
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+12)=c
*_i64(a,uint32(b)+4)=c
*_i32(a,uint32(b))=E
Fn18829(m,b,9130650,387)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto d
e:f=Fn18460(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+4)=f
if f==0{goto b
}
goto f
g:B=Fn17989(m,i)
a=m.M
if B!=0{C= *_i32(a,uint32(d)+4)
j=C
goto h
}
k=0
goto i
}
func Fn21875(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,w,b,p,q,f,e,c,g,j,k,x,y,z,r,A int32
var s,B,t,C,D,E,l,n,h,i,u,v,F,G,o int32
d=0
w=m.G0
b=w-32
m.G0=b
if l0==d{o=d
goto c
}
if l1&1==0{o=d
goto c
}
p=0
*_i32(a,uint32(b)+24)=p
*_i64(a,uint32(b)+16)=0
if l2==p{goto e
}
q= *_i32(a,uint32(l2))
if q==0{goto e
}
f=0
e=l2
c=q
g=d
j=d
k=d
g:x=int32(*_u8(a,uint32(c)))
if x!=112{goto a
}
y=int32(*_u8(a,uint32(c)+1))
if y!=114{goto a
}
z=int32(*_u8(a,uint32(c)+2))
switch z-105{case 0:goto h
default:l=f
n=g
h=j
i=k
case 6:goto i
}
d:u=e+20
v= *_i32(a,uint32(u))
if v!=0{f=l
e=u
c=v
g=n
j=h
k=i
goto g
}
*_i32(a,uint32(b)+16)=h
*_i32(a,uint32(b)+24)=i
e:F=Fn21871(m,l0,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
o=F
c:m.G0=b+32
return o
a:l=f
n=g
h=j
i=k
goto d
f:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
Fn17929(m,9109628,t,8672151)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(b))=c
Fn17930(m,57,252,9040380,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
o=0
goto c
i:B=Fn37990(m,8594316,c+3)
a=m.M
if B!=0{goto a
}
if g==0{l=f
n=e
h=j
i=e
goto d
}
t=63
goto f
h:r=int32(*_u8(a,uint32(c)+3))
if r!=118{goto j
}
A=int32(*_u8(a,uint32(c)+4))
s=A
k:if s!=0{goto a
}
if f==0{l=e
n=g
h=e
i=k
goto d
}
t=52
goto f
j:s=118-r
goto k
b:return 0
}
func Fn21944(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,d,q,r,s,t,u,g,h,v,w,x,i,j,y int32
var z,A,b,k,B,C,l,n,D,E,F,e,G,H,I,o int32
var p,J,K,L int32
var N int64
*_i64(a,uint32(l0)+12)=0
c= *_i32(a,uint32(l2)+12)
f= *_i32(a,uint32(c)+20)
if f==0{goto b
}
t= *_i32(a,uint32(c))
*_i32(a,uint32(l0))=t
u= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+28)=u
g=1-f
h= *_i32(a,uint32(l2)+8)
v= *_i32(a,uint32(h)+12)
*_i32(a,uint32(l0)+20)=g*v
w= *_i32(a,uint32(h)+4)
*_i32(a,uint32(l0)+24)=w*g
x= *_i32(a,uint32(l2)+20)
i=x
j=c+12
c:y= *_i32(a,uint32(j))
*_i32(a,uint32(l0)+32)=y
z=Fn18619(m,i,l1,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto d
}
b= *_i32(a,uint32(l2)+12)
k= *_i32(a,uint32(b)+20)
if k!=1{goto e
}
N= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+20)=N
e= *_i32(a,uint32(l2)+8)
G= *_i32(a,uint32(e))
*_i32(a,uint32(l0))=G
H= *_i32(a,uint32(e)+12)
*_i32(a,uint32(l0)+28)=H
I= *_i32(a,uint32(l2)+16)
o=e+4
p=I
f:J= *_i32(a,uint32(o))
*_i32(a,uint32(l0)+32)=J
K=Fn18619(m,p,l1,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return base.B2i32(K!=0)
b: *_i64(a,uint32(l0)+20)=0
d= *_i32(a,uint32(l2)+8)
q= *_i32(a,uint32(d))
*_i32(a,uint32(l0))=q
r= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0)+28)=r
s= *_i32(a,uint32(l2)+16)
i=s
j=d+4
goto c
a:return 0
d:return 0
e:B= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=B
C= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+28)=C
l=1-k
n= *_i32(a,uint32(l2)+8)
D= *_i32(a,uint32(n)+12)
*_i32(a,uint32(l0)+20)=l*D
E= *_i32(a,uint32(n)+4)
*_i32(a,uint32(l0)+24)=E*l
F= *_i32(a,uint32(l2)+20)
o=b+12
p=F
goto f
}
func Fn21954(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,p,f,q,d,h,l,b,r,s,g,t,n,u,i,o int32
var v,w,j,x,y,z,k,A,B,C,D,E,c int32
e=0
p=m.G0
f=p-16
m.G0=f
if l0==e{c=e
goto b
}
q= *_i32(a,uint32(l0)+8)
if q&3==2{c=e
goto b
}
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=0
h= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+12)
if uint32(l)<=4{goto d
}
e:Fn18829(m,d,9121716,108)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=e
b:m.G0=f+16
return c
f: *_i32(a,uint32(b))=h
g=l*28
t= *_i32(a,uint32(g)+uint32(_consts[92]))
n=t-1454
if uint32(n)<=2{goto g
}
i=0
h:o=0
*_i32(a,uint32(b)+24)=o
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=g+24496240
*_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=d
v=int32(*_u8(a,uint32(l0)+8))
if v&3==o{goto i
}
w= *_i32(a,uint32(i))
j=Fn18090(m,h,d,w,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+16)=j
y= *_i32(a,uint32(g)+uint32(_consts[93]))
*_i32(a,uint32(f))=y
z= *_i32(a,uint32(g)+uint32(_consts[94]))
k=Fn18090(m,h,d,z,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+20)=k
if j==0{goto c
}
if k==0{goto c
}
*_i32(a,uint32(b)+24)=2
c=b
goto b
d:b=Fn18826(m,28,9121716,95)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b!=0{goto f
}
goto e
a:return 0
g:u= *_i32(a,uint32(n<<2)+uint32(_consts[95]))
i=u
goto h
i:c=b
goto b
c:Fn18829(m,d,9121716,80)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18570(m,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn18570(m,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18829(m,b,9121716,83)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=0
goto b
}
func Fn22069(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,F,k,t,f,g,d,e,h,G,H,I,u,J,K,L int32
var i,b,c,v,w,x,N,l,O,y,p,z,P,q,A,Q int32
var R,B,S,n,T,C,r,D,U,s,E,V,W,o int32
j=0
F=m.G0
k=F-16
m.G0=k
if l0==j{goto e
}
if l1==0{goto c
}
t= *_i32(a,uint32(l1))
if t==0{goto c
}
f=l1
g=t
d=j
e=j
h=j
i:G=int32(*_u8(a,uint32(g)))
switch G-98{case 0:goto j
default:i=d
b=e
c=h
case 17:goto k
}
b:v=f+20
w= *_i32(a,uint32(v))
if w!=0{f=v
g=w
d=i
e=b
h=c
goto i
}
if b!=0{goto l
}
m:if c==0{goto c
}
B=0
S= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(S))
if n==B{goto n
}
T= *_i32(a,uint32(n))
C=T
o:if C!=0{goto p
}
E=0
q:V=Fn18902(m,c,E)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{o=B
goto d
}
c:o=1
d:m.G0=k+16
return o
e:o=0
goto d
f:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9109188,u,8675206)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(k))=g
Fn17930(m,57,252,9040380,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto e
k:I=Fn37990(m,8873217,g+1)
a=m.M
if I!=0{i=d
b=e
c=h
goto b
}
if e==0{i=d
b=f
c=h
goto b
}
u=74
goto f
j:H=Fn37990(m,8870662,g+1)
a=m.M
if H!=0{i=d
b=e
c=h
goto b
}
if d==0{i=f
b=e
c=f
goto b
}
u=50
goto f
a:return 0
l:x=0
N= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(N))
if l==x{goto r
}
O= *_i32(a,uint32(l))
y=O
s:if y!=0{goto t
}
A=0
u:Q=Fn18902(m,b,A)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{o=x
goto d
}
goto m
r:y=0
goto s
t:p=0
if l==p{q=p
goto g
}
z= *_i32(a,uint32(l))
if z==0{q=p
goto g
}
P= *_i32(a,uint32(z)+4)
q=P
g:A=q
goto u
n:C=0
goto o
p:r=0
if n==r{s=r
goto h
}
D= *_i32(a,uint32(n))
if D==0{s=r
goto h
}
U= *_i32(a,uint32(D)+4)
s=U
h:E=s
goto q
}
func Fn22940(m*base.Module,l0 int32){a:=m.M
var f,b,o,c,p,g,v,w,h,x,y,i,q,j,z,A int32
var k,r,l,B,d,C,D,E,F,G,e,s,H,t,n,u int32
var I,J,K int32
f=0
b= *_i32(a,uint32(l0)+20)
if f<b{goto e
}
f:H= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=H& -18
t= *_i32(a,uint32(l0)+412)
if t!=0{goto g
}
h:J= *_i32(a,uint32(l0)+56)
if J==0{goto i
}
a:return
e:o= *_i32(a,uint32(l0)+16)
if b!=1{goto j
}
q=f
k:j= *_i32(a,uint32(o+q<<4)+4)
if j==0{goto b
}
z= *_i32(a,uint32(j)+4)
A= *_i32(a,uint32(j))
*_i32(a,uint32(z)+4)=A
b:k=12
r=0
l=b
l:B= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(B+k))
if d==0{e=l
goto c
}
C= *_i32(a,uint32(l0)+56)
if C==0{goto m
}
F=int32(*_u16(a,uint32(d)+78))
G=F|8
*_u16(a,uint32(d)+78)=uint16(G)
e=l
c:s=r+1
if s<e{k=k+16
r=s
l=e
goto l
}
goto f
j:c=o+20
p=f
n:g= *_i32(a,uint32(c-16))
if g!=0{goto o
}
p:h= *_i32(a,uint32(c))
if h!=0{goto q
}
r:i=p+2
if b&2147483646!=i{c=c+32
p=i
goto n
}
if b&1==0{goto b
}
q=i
goto k
o:v= *_i32(a,uint32(g)+4)
w= *_i32(a,uint32(g))
*_i32(a,uint32(v)+4)=w
goto p
q:x= *_i32(a,uint32(h)+4)
y= *_i32(a,uint32(h))
*_i32(a,uint32(x)+4)=y
goto r
m:Fn22949(m,d)
a=m.M
D=m.ExcPending
if D==0{E= *_i32(a,uint32(l0)+20)
e=E
goto c
}
d:return
g: *_i32(a,uint32(l0)+412)=0
n=t
s:u= *_i32(a,uint32(n)+24)
Fn22950(m,n)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
if u!=0{n=u
goto s
}
goto h
i:Fn22951(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
goto a
goto a
}
func Fn23000(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32){a:=m.M
var n,o,p,d,e,q,r,s,t,u,b,f,v,g,h,w int32
var x,y,i,z,A,B,j,k,C,D,E,F,G,H int32
var c,l int64
_=s
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
switch l4-1{case 0,15:c=l2
e=l4
goto e
default:}
if l4==4{goto f
}
d=l4
g:c=l2& -2
e=d
e:if 2147483648<=uint64(c){goto h
}
Fn22991(m,l0,l1,base.I32_wrap_i64(c),e,l3)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b= *_i32(a,uint32(l0))
f=int32(*_u16(a,uint32(b)+16))
if f&25090!=2{goto a
}
v=int32(*_u8(a,uint32(b)+18))
if v!=1{goto a
}
if f&4096!=0{goto i
}
k= *_i32(a,uint32(b)+12)
C= *_i32(a,uint32(b)+24)
if C<=k{goto a
}
D= *_i32(a,uint32(b)+8)
E=0
*_u8(a,uint32(D+k))=uint8(E)
c:F=int32(*_u16(a,uint32(b)+16))
G=F|512
*_u16(a,uint32(b)+16)=uint16(G)
a:H=m.G0
m.G0=H+32
return
d:base.Wasm_trap_unreachable()
for{}
f:d=2
goto g
h:if uint32(l3-1)<=4294967293{goto j
}
k: *_i32(a,uint32(l0)+20)=18
r= *_i32(a,uint32(l0))
s=Fn22917(m,r,8861223,-1,1,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
j:m.T0[l3].(func(*base.Module,int32))(m,l1)
a=m.M
q=m.ExcPending
if q==0{goto k
}
b:return
i:g= *_i32(a,uint32(b)+36)
if g==15565{goto l
}
j=g
m:if j==15566{goto c
}
goto a
l:h= *_i32(a,uint32(b)+8)
if h!=0{goto n
}
l=0
o:i= *_i32(a,uint32(b)+12)
if uint64(base.I64_extend_i32_s(i+1))<=uint64(l){goto p
}
B= *_i32(a,uint32(b)+36)
j=B
goto m
n:w= *(*int32)(unsafe.Add(a,_consts[96]))
x=m.T0[w].(func(*base.Module,int32)int32)(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
l=base.I64_extend_i32_s(x)
goto o
p:z= *_i32(a,uint32(b)+8)
A=0
*_u8(a,uint32(z+i))=uint8(A)
goto c
}
func Fn23038(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,n,T,av,o,U,v,V,w,x,W,p,X,Y,y,z int32
var A,Z,aa,b,B,q,e,g,ab,aw,C,D,h,f,r,ax int32
var E,d,s,ay,ac,F,G,H,ad,ae,af,k,I,ag,az,aA int32
var ah,i,ai,t,J,K,L,aB,aC,N,aj,ak,O,al,aD,P int32
var u,j,aE int32
var c float64
var l,am,Q,an,R,ao,S,ap,aq,ar,as,at int64
au=m.G0
n=au-16
m.G0=n
T=Fn23036(m,l0,n+8)
a=m.M
av=m.ExcPending
if av!=0{goto m
}
if 0<T{goto n
}
o:m.G0=n+16
return
m:return
n:c= *_f64(a,uint32(n)+8)
if T&2!=0{goto c
}
if base.F64_lt(c,float64(-9.223372036854775e+18))!=0{l=int64(-9223372036854775807-1)
goto d
}
if base.F64_gt(c,float64(9.223372036854775e+18))!=0{l=9223372036854775807
goto d
}
l=base.I64_trunc_sat_f64_s(c)
d:if base.F64_ne(c,float64(0))!=0{goto p
}
q: *_i64(a,uint32(l0))=l
r:aD=int32(*_u16(a,uint32(l0)+16))
j=aD|4
a:aE=j&65533
*_u16(a,uint32(l0)+16)=uint16(aE)
goto o
c: *_f64(a,uint32(l0))=c
P=int32(*_u16(a,uint32(l0)+16))
u=P|8
if l1==0{j=u
goto a
}
if P&32==0{goto s
}
t:j=P&-3520|4
goto a
e:o= *_i32(a,uint32(l0)+8)
U= *_i32(a,uint32(l0)+12)
v=int32(*_u8(a,uint32(l0)+18))
V=0
am=0
w=1
if v==w{goto u
}
x=3-v
W=U& -2
if W<=x{z=x
A=V
goto f
}
p=x
v:X=int32(*_u8(a,uint32(o+p)))
Y=base.B2i32(X!=0)
if X!=0{z=p
A=Y
goto f
}
y=p+2
if y<W{p=y
goto v
}
z=y
A=Y
f:Z=1
aa=z^Z
b=2
B=A
q=o+v&Z
w:e=o+aa
if uint32(e)<=uint32(q){h=q
f=w
goto g
}
g=q
x:ab=int32(*_u8(a,uint32(g)))
aw=int32(*_u8(a,uint32(ab)+uint32(_consts[97])))
if aw&1!=0{goto y
}
switch ab-43{case 0:goto z
default:D=g
case 2:goto A
}
h:h=D
f=w
g:if uint32(e)<=uint32(h){d=h
goto i
}
r=h
B:ax=int32(*_u8(a,uint32(r)))
if ax!=48{d=r
goto i
}
E=r+b
if uint32(E)<uint32(e){r=E
goto B
}
d=E
i:if uint32(e)<=uint32(d){goto C
}
s=0
Q=am
D:ay=int32(*_i8(a,uint32(s+d)))
ac=ay-48
if 9<uint32(ac){G=s
R=Q
H=B
goto E
}
an=base.I64_extend_i32_u(ac)+Q*10
F=s+b
if uint32(d+F)<uint32(e){s=F
Q=an
goto D
}
G=F
R=an
H=1
E:if 0<=R{ad=H
ae=G
S=R
goto j
}
if f!=0{goto F
}
ao=int64(-9223372036854775807-1)
G:af=H
k=G
aq=ao
H: *_i64(a,uint32(l0))=aq
if k!=0{goto k
}
if h!=d{goto k
}
i= -1
b:ai=b*19
if uint32(k)<uint32(ai){O=i
goto l
}
if uint32(ai)<uint32(k){goto I
}
t=0
J=d
J:K=int32(*_u8(a,uint32(J)))
L=int32(*_u8(a,uint32(t)+uint32(_consts[98])))
aB=base.B2i32(K!=L)
if aB==0{goto K
}
L:if K!=L{goto M
}
aC=int32(*_i8(a,uint32(d+b*18)))
N=aC-56
N:if N<0{O=i
goto l
}
if f!=0{goto O
}
ar=int64(-9223372036854775807-1)
P: *_i64(a,uint32(l0))=ar
if f!=0{goto Q
}
aj=i
R:if N!=0{goto S
}
ak=aj
T:O=ak
l:al=O
U:if al!=0{goto c
}
goto r
p:if uint64(l-2251799813685248)<18442240474082181120{goto e
}
if base.I64_reinterpret_f64(c)!=base.I64_reinterpret_f64(base.F64_convert_i64_s(l)){goto e
}
goto q
u:aa=U
b=1
B=V
q=o
goto w
y:C=g+b
if uint32(C)<uint32(e){g=C
goto x
}
D=C
goto h
z:D=g+b
goto h
A:h=g+b
f=0
goto g
j:if f!=0{goto V
}
ap=0-S
W:af=ad
k=ae
aq=ap
goto H
C:ad=1
ae=0
S=am
goto j
F:ao=9223372036854775807
goto G
V:ap=S
goto W
k:if af!=0{i=B
goto b
}
I=k+d
X:ag=1
az=int32(*_u8(a,uint32(I)))
aA=int32(*_u8(a,uint32(az)+uint32(_consts[97])))
if aA&ag==0{i=ag
goto b
}
ah=I+b
if uint32(ah)<uint32(e){I=ah
goto X
}
i=0
goto b
I:if f!=0{goto Y
}
as=int64(-9223372036854775807-1)
Z: *_i64(a,uint32(l0))=as
al=2
goto U
K:if uint32(t)<17{t=t+1
J=J+b
goto J
}
goto L
M:N=(base.I32_extend8_s(K)-base.I32_extend8_s(L))*10
goto N
O:ar=9223372036854775807
goto P
Q:aj=3
goto R
S:ak=2
goto T
Y:as=9223372036854775807
goto Z
s:if base.F64_gt(base.F64_abs(c),float64(9.223372036854775e+18))!=0{j=u
goto a
}
if base.F64_ne(c,base.F64_trunc(c))!=0{j=u
goto a
}
at=base.I64_trunc_sat_f64_s(c)
if 18446744073709551613<uint64(at+9223372036854775807){j=u
goto a
}
*_i64(a,uint32(l0))=at
goto t
}
func Fn23201(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,j,k,l,n,o,p,q,r,s,t,u int32
var v,A,b,c,w,d,B,C,D,x,y,z int32
e=int32(*_i8(a,uint32(l1)+4))
f=e&255
if 0<=e{b=f
c=4
}else{g=int32(*_i8(a,uint32(l1)+5))
h=f<<7&16256|g&127
if 0<=g{b=h
c=5
}else{i=int32(*_i8(a,uint32(l1)+6))
j=i&127|h<<7
if 0<=i{b=j
c=6
}else{k=int32(*_i8(a,uint32(l1)+7))
l=7
n=k&127|j<<(uint(l)%32)
if 0<=k{b=n
c=l
}else{o=int32(*_i8(a,uint32(l1)+8))
p=o&127|n<<7
if 0<=o{b=p
c=8
}else{q=int32(*_i8(a,uint32(l1)+9))
r=q&127|p<<7
if 0<=q{b=r
c=9
}else{s=int32(*_i8(a,uint32(l1)+10))
t=s&127|r<<7
if 0<=s{b=t
c=10
}else{u=int32(*_i8(a,uint32(l1)+11))
v=u&127|t<<7
if 0<=u{b=v
c=11
}else{A=int32(*_u8(a,uint32(l1)+12))
b=A&127|v<<7
c=12
}
}
}
}
}
}
}
}
w=int32(*_u16(a,uint32(l0)+14))
if uint32(b)<=uint32(w){z=b+c+1
}else{d=int32(*_u16(a,uint32(l0)+16))
B= *_i32(a,uint32(l0)+52)
C= *_i32(a,uint32(B)+40)
D=base.I32_rem_u_s(b-d,C-4)
x=d+D
if uint32(w)<uint32(x){y=d
}else{y=x
}
z=c+y+5
}
return z&65535
}
func Fn23635(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ax,bv,f,e,bw,w,h,c,b,p,bx,ay,I,by,az,bz int32
var bA,J,bB,bC,bD,aA,x,aB,bE,aC,bF,bG,bH,bI,bJ,aD int32
var bK,aE,bL,aF,aG,bM,bN,bO,K,L,bP,N,aH,O,bQ,aI int32
var aJ,P,bR,Q,y,aK,bS,bT,aL,bU,bV,R,aM,bW,bX,bY int32
var aN,aO,aP,z,S,bZ,b0,b1,T,U,b2,b3,aQ,aR,b4,b5 int32
var aS,V,aT,b6,W,X,b7,b8,Y,b9,ca,A,B,q,aU,aV int32
var aW,cb,aX,Z,r,aa,ab,aY,ac,ad,aZ,ae,a0,s,a1,a2 int32
var a3,cc,af,ag,t,cd,ah,ce,cf,a4,cg,ch,ai,ci,cj,ck int32
var cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,u int32
var C,v,a5,a6,aj,a7,D,a8,a9,ak,E,ba,al,bb,am,an int64
var bc,bd,be,i,l,ao,bf,bg,bh,ap,aq,F,ar,bi,bj,g int64
var cz,cA,cB,cC,bk,bl,bm,G,bn,as,bo,bp,j,bq,br,H int64
var at,au,bs,av,n,aw,k,bt,bu,o,d int64
_,_=ct,cv
ax=0
bv=m.G0
f=bv-16
m.G0=f
*_i32(a,uint32(f)+4)=l1
*_i32(a,uint32(f))=l2
e=Fn23042(m,l0,8605243,f)
a=m.M
bw=m.ExcPending
if bw!=0{goto g
}
if e==0{goto B
}
w=0
h=ax
C: *_i32(a,uint32(f)+12)=0
c=w+e
b=f+12
C=0
v=1
p=int32(*_u8(a,uint32(c)))
bx=int32(*_u8(a,uint32(p)+uint32(_consts[99])))
switch bx{case 0:goto D
case 1:goto E
case 2,27:j=v
goto c
case 3:goto k
case 4,5:goto F
case 6:goto G
case 7:goto H
case 8:goto I
case 9:goto J
case 10:goto K
case 11:goto L
case 12:goto M
case 13:goto N
case 14:goto O
case 15:goto P
case 16:goto Q
case 17:goto R
case 18:goto S
case 19:goto T
case 20:goto U
case 21:goto V
case 22:goto W
case 23:goto X
case 24:goto Y
case 25:goto Z
case 26:goto aa
default:case 29:goto ab
case 30:goto ac
}
*_i32(a,uint32(b))=186
b:o=1
d:d=o
a:a4=base.I32_wrap_i64(d)
cg= *_i32(a,uint32(f)+12)
switch cg-184{case 0:ai=h
goto l
case 1:goto ad
case 2:goto ae
default:}
af:ai=w+a4
l:w=w+a4
h=ai
goto C
e:m.G0=f+16
return u
g:return 0
B:u=ax
goto e
ae:if l0==0{goto m
}
ci= *_i32(a,uint32(l0)+356)
if uint32(ci)<=uint32(e){goto n
}
cj= *_i32(a,uint32(l0)+348)
if uint32(cj)<=uint32(e){goto ag
}
cl= *_i32(a,uint32(l0)+352)
if uint32(e)<uint32(cl){goto n
}
cm= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(e))=cm
*_i32(a,uint32(l0)+336)=e
u=h
goto e
f:cd=int32(*_u8(a,uint32(t&255)+uint32(_consts[97])))
if cd&70==0{o=k
goto d
}
*_i32(a,uint32(b))=186
ah=base.I32_wrap_i64(k)+c+1
bt=k
ah:bu=bt+1
ce=int32(*_u8(a,uint32(ah)))
cf=int32(*_u8(a,uint32(ce)+uint32(_consts[97])))
if cf&70!=0{ah=ah+1
bt=bu
goto ah
}
o=bu
goto d
i:A=0
H=C
B=aG
q=aF
ai:if uint32((B-58)&255)<=245{goto aj
}
aW=q
ak:cb=int32(*_u8(a,uint32(A+(c+1))))
A=A+1
H=H+1
B=cb
q=aW
goto ai
c:Y=c+base.I32_wrap_i64(j)
bq=j-1
al:br=bq+1
b9=int32(*_u8(a,uint32(Y)))
ca=int32(*_u8(a,uint32(b9)+uint32(_consts[97])))
if ca&70!=0{Y=Y+1
bq=br
goto al
}
*_i32(a,uint32(b))=60
d=br
goto a
o: *_i32(a,uint32(b))=110
goto b
ab: *_i32(a,uint32(b))=186
d=0
goto a
ac:b7=int32(*_u8(a,uint32(c)+1))
if b7!=187{j=v
goto c
}
b8=int32(*_u8(a,uint32(c)+2))
if b8!=191{j=v
goto c
}
*_i32(a,uint32(b))=184
d=3
goto a
D:b5=int32(*_u8(a,uint32(c)+1))
if b5!=39{j=v
goto c
}
*_i32(a,uint32(b))=155
aS=c+1
bm=1
am:G=bm+1
V=aS+1
aT=int32(*_u8(a,uint32(V)))
b6=int32(*_u8(a,uint32(aT)+uint32(_consts[97])))
if b6&8!=0{aS=V
bm=G
goto am
}
if aT==39{goto an
}
ao: *_i32(a,uint32(b))=186
W=V
as=G
ap:X=int32(*_u8(a,uint32(W)))
if X==0{goto p
}
if X==39{goto p
}
W=W+1
as=as+1
goto ap
E:bU=int32(*_u8(a,uint32(c)+1))
bV=int32(*_u8(a,uint32(bU)+uint32(_consts[99])))
if 2<uint32(bV){j=v
goto c
}
R=c+2
bj=1
aq:g=bj+1
aM=int32(*_u8(a,uint32(R)))
bW=int32(*_u8(a,uint32(aM)+uint32(_consts[99])))
if uint32(bW)<3{R=R+1
bj=g
goto aq
}
bX=int32(*_u8(a,uint32(aM)+uint32(_consts[97])))
if bX&70!=0{goto ar
}
*_i32(a,uint32(b))=60
bY=int32(*_u8(a,uint32(c+base.I32_wrap_i64(g)-1)))
cz=int64(*_u8(a,uint32(bY)+uint32(_consts[100])))
aN=int32(*_u8(a,uint32(c)))
cA=int64(*_u8(a,uint32(aN)+uint32(_consts[100])))
cB=base.I64_rem_s(g^(cz*3^cA<<2),int64(127))
aO=int32(*_u8(a,uint32(base.I32_wrap_i64(cB))+uint32(_consts[101])))
if aO!=0{goto as
}
q:d=g
goto a
F: *_i32(a,uint32(b))=157
aI=int32(*_u8(a,uint32(c)+1))
if aI==0{goto at
}
aJ=aI
i=1
l=C
au:P=aJ&255
bR=int32(*_u8(a,uint32(P)+uint32(_consts[97])))
if bR&70!=0{goto av
}
if P!=40{goto r
}
if l<=0{goto r
}
Q=c+base.I32_wrap_i64(i)+1
ao=i+1
aw:y=int32(*_u8(a,uint32(Q)))
if y==0{goto ax
}
bf=ao+1
if y!=41{goto ay
}
az:if y==41{o=bf
goto d
}
ax: *_i32(a,uint32(b))=186
d=ao
goto a
G: *_i32(a,uint32(b))=157
O=c+1
bd=C
aA:be=bd+1
bQ=int32(*_u8(a,uint32(O)))
if 246<=uint32((bQ-58)&255){O=O+1
bd=be
goto aA
}
o=be
goto d
aB:N=c+1
an=1
aC:aH=int32(*_u8(a,uint32(N)))
if aH==0{goto aD
}
bc=an+1
if aH!=93{N=N+1
an=bc
goto aC
}
*_i32(a,uint32(b))=60
d=bc
goto a
k:aF=156
*_i32(a,uint32(b))=aF
aG=int32(*_u8(a,uint32(c)))
if aG!=48{goto i
}
bM=int32(*_u8(a,uint32(c)+1))
if bM|32!=120{goto i
}
bN=int32(*_u8(a,uint32(c)+2))
bO=int32(*_u8(a,uint32(bN)+uint32(_consts[97])))
if bO&8==0{goto i
}
K=c+3
am=3
aE:L=int32(*_u8(a,uint32(K)))
bP=int32(*_u8(a,uint32(L)+uint32(_consts[97])))
if bP&8==0{goto aF
}
aG:K=K+1
am=am+1
goto aE
aa:bL=int32(*_u8(a,uint32(c)+1))
if 245<uint32((bL-58)&255){goto k
}
*_i32(a,uint32(b))=142
goto b
aH:if p==39{goto aI
}
*_i32(a,uint32(b))=60
d=E
goto a
s: *_i32(a,uint32(b))=186
d=bb
goto a
aJ:ak=1
aD=ay
aK:if p==aD&255{goto aL
}
ba=ak
aM:al=ba+1
aE=int32(*_u8(a,uint32(c+base.I32_wrap_i64(al))))
if aE!=0{ak=al
aD=aE
goto aK
}
bb=al
goto s
Z: *_i32(a,uint32(b))=115
goto b
Y: *_i32(a,uint32(b))=103
goto b
X: *_i32(a,uint32(b))=25
goto b
K:bJ=int32(*_u8(a,uint32(c)+1))
if bJ!=124{goto aN
}
*_i32(a,uint32(b))=112
d=2
goto a
P:bI=int32(*_u8(a,uint32(c)+1))
if bI!=61{goto aO
}
*_i32(a,uint32(b))=53
d=2
goto a
N:bH=int32(*_u8(a,uint32(c)+1))
switch bH-61{case 0:goto aP
case 1:goto aQ
default:}
*_i32(a,uint32(b))=55
goto b
M:bG=int32(*_u8(a,uint32(c)+1))
switch bG-60{case 0:goto aR
case 1:goto aS
case 2:goto aT
default:}
*_i32(a,uint32(b))=57
goto b
O: *_i32(a,uint32(b))=54
bF=int32(*_u8(a,uint32(c)+1))
if bF==61{goto aU
}
a9=1
aV:d=a9
goto a
W: *_i32(a,uint32(b))=111
goto b
Q:bD=int32(*_u8(a,uint32(c)+1))
if bD!=42{goto o
}
aA=int32(*_u8(a,uint32(c)+2))
if aA==0{goto o
}
x=c+3
D=3
aB=aA
aW:if aB&255==42{goto aX
}
aY:aC=int32(*_u8(a,uint32(x)))
if aC==0{a8=D
goto t
}
x=x+1
D=D+1
aB=aC
goto aW
V: *_i32(a,uint32(b))=109
goto b
U: *_i32(a,uint32(b))=107
goto b
T: *_i32(a,uint32(b))=1
goto b
S: *_i32(a,uint32(b))=23
goto b
R: *_i32(a,uint32(b))=22
goto b
L:bA=int32(*_u8(a,uint32(c)+1))
switch bA-45{case 0:goto aZ
default:case 17:goto a0
}
*_i32(a,uint32(b))=108
goto b
H:I=c+1
a5=C
a1:a6=a5+1
by=int32(*_u8(a,uint32(I)))
az=1
bz=int32(*_u8(a,uint32(by)+uint32(_consts[97])))
if bz&az!=0{I=I+az
a5=a6
goto a1
}
*_i32(a,uint32(b))=184
d=a6
goto a
I:ay=int32(*_u8(a,uint32(c)+1))
if ay!=0{goto aJ
}
bb=1
goto s
J:if p!=93{goto aB
}
*_i32(a,uint32(b))=60
d=1
goto a
a0: *_i32(a,uint32(b))=113
bC=int32(*_u8(a,uint32(c)+2))
if bC==62{goto a2
}
a7=2
a3:d=a7
goto a
aZ:J=c+2
aj=2
a4:bB=int32(*_u8(a,uint32(J)))
switch bB{case 0,10:goto a5
default:}
J=J+1
aj=aj+1
goto a4
a5: *_i32(a,uint32(b))=185
d=aj
goto a
a2:a7=3
goto a3
t: *_i32(a,uint32(b))=185
d=a8
goto a
a6:a8=D+1
goto t
aX:bE=int32(*_u8(a,uint32(x)))
if bE==47{goto a6
}
goto aY
aU:a9=2
goto aV
aR: *_i32(a,uint32(b))=105
d=2
goto a
aT: *_i32(a,uint32(b))=53
d=2
goto a
aS: *_i32(a,uint32(b))=56
d=2
goto a
aQ: *_i32(a,uint32(b))=106
d=2
goto a
aP: *_i32(a,uint32(b))=58
d=2
goto a
aO: *_i32(a,uint32(b))=186
goto b
aN: *_i32(a,uint32(b))=104
goto b
aL:E=ak+1
bK=int32(*_u8(a,uint32(c+base.I32_wrap_i64(E))))
if bK!=p{goto aH
}
ba=E
goto aM
aI: *_i32(a,uint32(b))=118
d=E
goto a
aF:if L!=95{k=am
t=L
goto f
}
*_i32(a,uint32(b))=183
goto aG
aD: *_i32(a,uint32(b))=186
d=an
goto a
u: *_i32(a,uint32(b))=186
d=bi
goto a
at:bi=1
goto u
a7:if ar!=0{o=F
goto d
}
bi=F
goto u
j:goto a7
v:aq=bh+1
aL=int32(*_u8(a,uint32(c+base.I32_wrap_i64(aq))))
if aL!=0{aJ=aL
i=aq
l=ap
goto au
}
F=aq
ar=ap
goto j
av:bh=i
ap=l+1
goto v
r:if P!=58{F=i
ar=l
goto j
}
bg=i+1
bT=int32(*_u8(a,uint32(c+base.I32_wrap_i64(bg))))
if bT!=58{F=i
ar=l
goto j
}
bh=bg
ap=l
goto v
ay:aK=1
bS=int32(*_u8(a,uint32(y)+uint32(_consts[97])))
if bS&aK==0{Q=Q+aK
ao=bf
goto aw
}
goto az
ar:j=g+1
goto c
w:b4=int32(*_u8(a,uint32(z)+uint32(_consts[102])))
*_i32(a,uint32(b))=b4
goto q
as:aP=aO
a8:z=aP&255
cC=int64(*_u8(a,uint32(z)+uint32(_consts[103])))
if g!=cC{goto h
}
S=int32(*_u16(a,uint32(z<<1)+uint32(_consts[104])))
bZ=int32(*_u8(a,uint32(S)+uint32(_consts[105])))
if aN&223!=bZ{goto h
}
b0=int32(*_u8(a,uint32(S)+uint32(_consts[106])))
b1=int32(*_u8(a,uint32(c)+1))
if b0!=b1&223{goto h
}
if g<3{goto w
}
bk=g-2
T=c+2
U=S+24560834
a9:b2=int32(*_u8(a,uint32(U)))
b3=int32(*_u8(a,uint32(T)))
if b2!=b3&223{goto h
}
aQ=1
bl=bk-1
if bl!=0{bk=bl
T=T+aQ
U=U+aQ
goto a9
}
goto w
h:aR=int32(*_u8(a,uint32(z)+uint32(_consts[107])))
if aR!=0{aP=aR
goto a8
}
goto q
x:d=bp+bo
goto a
an:bn=1
if G&bn==0{bo=G
bp=bn
goto x
}
goto ao
ba:bo=as
bp=base.I64_extend_i32_u(base.B2i32(X!=0))
goto x
p:goto ba
y:if(s|32)&255!=101{k=n
t=s
goto f
}
a2=c+a0
a3=int32(*_u8(a,uint32(a2+1)))
if uint32((a3-58)&255)<=245{goto bb
}
bc:if a1==156{goto bd
}
be:af=base.I32_wrap_i64(n)+c+2
aw=n+2
bf:ag=int32(*_u8(a,uint32(af)))
if uint32((ag-58)&255)<=245{goto bg
}
bh:af=af+1
aw=aw+1
goto bf
z:r=aX
au=H
ab=154
ac=q
Z=r
at=au
aa=ab
aY=ac
A:if Z==0{goto bi
}
ad=base.I32_wrap_i64(at)
bs=at
bj:aZ=ad+1
av=bs+1
ae=int32(*_u8(a,uint32(ad+(c+1))))
if 245<uint32((ae-58)&255){ad=aZ
bs=av
goto bj
}
if ae&255!=95{a0=aZ
n=av
s=ae
a1=aY
goto y
}
r=0
au=av
ab=183
Z=r
at=au
aa=ab
goto A
bk:aX=1
goto z
aj:aU=B&255
if aU==95{aV=183
*_i32(a,uint32(b))=aV
aW=aV
goto ak
}
if aU!=46{a0=A
n=H
s=B
a1=q
goto y
}
if q!=156{goto bk
}
aX=0
goto z
bi: *_i32(a,uint32(b))=aa
r=1
ac=aa
Z=r
aY=ac
goto A
bb:switch a3-43{case 0,2:default:k=n
t=s
goto f
}
cc=int32(*_u8(a,uint32(a2+2)))
if uint32((cc-58)&255)<246{k=n
t=s
goto f
}
goto bc
bd: *_i32(a,uint32(b))=154
goto be
bg:if ag&255==95{*_i32(a,uint32(b))=183
goto bh
}
k=aw
t=ag
goto f
ad:ch=int32(*_u8(a,uint32(c)))
if ch==45{ai=h
goto l
}
goto af
m:cp= *(*int32)(unsafe.Add(a,_consts[108]))
if cp!=0{goto bl
}
bm:cx= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[cx].(func(*base.Module,int32))(m,e)
a=m.M
cy=m.ExcPending
if cy!=0{goto g
}
u=h
goto e
n:cn= *_i32(a,uint32(l0)+528)
if cn==0{goto m
}
Fn22852(m,l0,e)
a=m.M
co=m.ExcPending
if co!=0{goto g
}
u=h
goto e
ag:ck= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(e))=ck
*_i32(a,uint32(l0)+344)=e
u=h
goto e
bl:cq= *(*int32)(unsafe.Add(a,_consts[96]))
cr=m.T0[cq].(func(*base.Module,int32)int32)(m,e)
a=m.M
cs=m.ExcPending
if cs!=0{goto g
}
ct=28166848
cu= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=cu-cr
cv=28166884
cw= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=cw-1
goto bm
}
func Fn24021(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var am,an,ao,ap,B,i,aq,q,C,h,ar,D,as,d,e,r int32
var E,F,G,s,H,j,I,l,J,t,K,L,u,n,N,O int32
var P,Q,R,S,at,T,c,au,v,b,w,av,f,x,U,V int32
var W,y,X,k,Y,o,Z,z,aa,ab,A,p,ac,ad,ae,af int32
var ag,ah,aw,ai,g,aj,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,ak,al,aJ int32
_,_=aC,aE
am=m.G0
an=m.G4
if am-an<65536{goto e
}
ao=m.G0
m.G0=ao-32
ap= *_i32(a,uint32(l0)+8)
if ap==0{goto f
}
al=0
g:aJ=m.G0
m.G0=aJ+32
return al
e:base.Wasm_trap_unreachable()
for{}
f: *_i64(a,uint32(l0)+16)=0
B= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l0)+4)
aq= *_i32(a,uint32(i))
q= *_i32(a,uint32(aq)+16)
C=q<<3
if C!=0{goto h
}
i:h=Fn24094(m,i,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto d
}
D= *_i32(a,uint32(i)+44)
if D==0{goto j
}
if h==0{ak=D
goto k
}
c:ay= *(*int32)(unsafe.Add(a,_consts[108]))
if ay!=0{goto l
}
m:aG= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[aG].(func(*base.Module,int32))(m,h)
a=m.M
aH=m.ExcPending
if aH!=0{goto d
}
aI= *_i32(a,uint32(i)+44)
ak=aI
k: *_i32(a,uint32(l0)+8)=l1
*_i32(a,uint32(i)+44)=0
al=ak
goto g
h:base.MemoryFill(m,B,int32(0),C)
goto i
d:return 0
j:as= *_i32(a,uint32(h)+4)
if as==0{goto c
}
d= *_i32(a,uint32(h))
e=l0+16
r=int32(*_i8(a,uint32(d)))
if 0<=r{goto n
}
E=255
F=r&E
G=int32(*_i8(a,uint32(d)+1))
s=G&E
if 0<=G{goto o
}
H=int32(*_i8(a,uint32(d)+2))
j=(H&127|F<<14)&2080895
if 0<=H{goto p
}
I=int32(*_i8(a,uint32(d)+3))
l=(s<<14|I&127)&2080895
if 0<=I{goto q
}
J=int32(*_u8(a,uint32(d)+4))
t=J|j<<14
K=base.I32_extend8_s(J)
if 0<=K{goto r
}
L=int32(*_i8(a,uint32(d)+5))
u=L&255|l<<14
n=l|j<<7
if 0<=L{goto s
}
N=int32(*_i8(a,uint32(d)+6))
O=N&255|t<<14
if 0<=N{goto t
}
Q=int32(*_i8(a,uint32(d)+7))
R=Q&255|u<<14
S=O&2080895
if 0<=Q{goto u
}
at=int32(*_u8(a,uint32(d)+8))
T=15
*_i64(a,uint32(e))=base.I64_extend_i32_u(R<<8&532709120|(at|S<<(uint(T)%32)))|base.I64_extend_i32_u(int32(uint32(K)>>3)&T|n<<4)<<32
c=9
a:au= *_i32(a,uint32(h)+4)
if au<=c{goto c
}
if q<=0{goto c
}
v=c
b=B
w=1
v:av= *_i32(a,uint32(h))
f=av+v
x=int32(*_i8(a,uint32(f)))
if 0<=x{goto w
}
U=255
V=x&U
W=int32(*_i8(a,uint32(f)+1))
y=W&U
if 0<=W{goto x
}
X=int32(*_i8(a,uint32(f)+2))
k=(X&127|V<<14)&2080895
if 0<=X{goto y
}
Y=int32(*_i8(a,uint32(f)+3))
o=(y<<14|Y&127)&2080895
if 0<=Y{goto z
}
Z=int32(*_u8(a,uint32(f)+4))
z=Z|k<<14
aa=base.I32_extend8_s(Z)
if 0<=aa{goto A
}
ab=int32(*_i8(a,uint32(f)+5))
A=ab&255|o<<14
p=o|k<<7
if 0<=ab{goto B
}
ac=int32(*_i8(a,uint32(f)+6))
ad=ac&255|z<<14
if 0<=ac{goto C
}
af=int32(*_i8(a,uint32(f)+7))
ag=af&255|A<<14
ah=ad&2080895
if 0<=af{goto D
}
aw=int32(*_u8(a,uint32(f)+8))
ai=15
*_i64(a,uint32(b))=base.I64_extend_i32_u(ag<<8&532709120|(aw|ah<<(uint(ai)%32)))|base.I64_extend_i32_u(int32(uint32(aa)>>3)&ai|p<<4)<<32
g=9
b:aj=g+v
ax= *_i32(a,uint32(h)+4)
if ax<=aj{goto c
}
if w<q{v=aj
b=b+8
w=w+1
goto v
}
goto c
n: *_i64(a,uint32(e))=base.I64_extend_i32_u(r)&255
c=1
goto a
o: *_i64(a,uint32(e))=base.I64_extend_i32_u(F<<7&16256|s)
c=2
goto a
p: *_i64(a,uint32(e))=base.I64_extend_i32_u(j|s<<7&16256)
c=3
goto a
q: *_i64(a,uint32(e))=base.I64_extend_i32_u(l|j<<7)
c=4
goto a
r: *_i64(a,uint32(e))=base.I64_extend_i32_u(t|l<<7)|base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
c=5
goto a
s: *_i64(a,uint32(e))=base.I64_extend_i32_u(u|t<<7&266354560)|base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
c=6
goto a
t:P=7
*_i64(a,uint32(e))=base.I64_extend_i32_u(O&-266354561|u<<(uint(P)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(n)>>11))<<32
c=P
goto a
u: *_i64(a,uint32(e))=base.I64_extend_i32_u(R&-266354561|S<<7)|base.I64_extend_i32_u(int32(uint32(n)>>4))<<32
c=8
goto a
w: *_i64(a,uint32(b))=base.I64_extend_i32_u(x)&255
g=1
goto b
x: *_i64(a,uint32(b))=base.I64_extend_i32_u(V<<7&16256|y)
g=2
goto b
y: *_i64(a,uint32(b))=base.I64_extend_i32_u(k|y<<7&16256)
g=3
goto b
z: *_i64(a,uint32(b))=base.I64_extend_i32_u(o|k<<7)
g=4
goto b
A: *_i64(a,uint32(b))=base.I64_extend_i32_u(z|o<<7)|base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
g=5
goto b
B: *_i64(a,uint32(b))=base.I64_extend_i32_u(A|z<<7&266354560)|base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
g=6
goto b
C:ae=7
*_i64(a,uint32(b))=base.I64_extend_i32_u(ad&-266354561|A<<(uint(ae)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(p)>>11))<<32
g=ae
goto b
D: *_i64(a,uint32(b))=base.I64_extend_i32_u(ag&-266354561|ah<<7)|base.I64_extend_i32_u(int32(uint32(p)>>4))<<32
g=8
goto b
l:az= *(*int32)(unsafe.Add(a,_consts[96]))
aA=m.T0[az].(func(*base.Module,int32)int32)(m,h)
a=m.M
aB=m.ExcPending
if aB!=0{goto d
}
aC=28166848
aD= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=aD-aA
aE=28166884
aF= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=aF-1
goto m
}
func Fn24188(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,u,v,w,c,h,i,x,y,j,d,G,e,k,l,n int32
var z,A,B,C,D,b,H,E,I,o,p,F,q,f,J,r int32
var s,t int32
_,_=G,J
g=0
if 1048575<uint32(l1){b=g
goto a
}
u=int32(uint32(l1)>>15)&131070
v=int32(*_u16(a,uint32(u)+uint32(_consts[112])))
w=int32(*_u16(a,uint32(u)+uint32(_consts[113])))
if uint32(v)<=uint32(w){b=g
goto a
}
c=l1&65535
h=v
i=w
x= -1
c:y=h+i
j=int32(uint32(y)>>1)
d=int32(*_u16(a,uint32(y&-2)+uint32(_consts[114])))
G=base.B2i32(uint32(c)<uint32(d))
if uint32(c)<uint32(d){goto d
}
e=j
e:if uint32(c)<uint32(d){goto f
}
k=h
g:if uint32(c)<uint32(d){goto h
}
l=j+1
i:if l<k{h=k
i=l
x=e
goto c
}
n=0
if e<n{b=n
goto a
}
z=e<<1
A=int32(*_u16(a,uint32(z)+uint32(_consts[115])))
B=int32(*_u16(a,uint32(z)+uint32(_consts[114])))
if uint32(int32(uint32(A)>>5)+B)<=uint32(c){b=n
goto a
}
C=A&31
if C!=30{b=C
goto a
}
if(l1-B)&1!=0{goto j
}
D=9
k:b=D
a:H=int32(*_u8(a,uint32(b+(l0+148))))
E= *_i32(a,uint32(l0)+140)
if E<=0{t=g
goto b
}
I= *_i32(a,uint32(l0)+144)
o=E-1
p=0
l:F=1
q=int32(uint32(o+p)>>(uint(F)%32))
f= *_i32(a,uint32(I+q<<2))
if l1==f{t=F
goto b
}
J=base.B2i32(f<l1)
if f<l1{goto m
}
r=q-1
n:if f<l1{goto o
}
s=p
p:if s<=r{o=r
p=s
goto l
}
t=0
b:return H^t
d:e=x
goto e
f:k=j
goto g
h:l=i
goto i
j:D=5
goto k
m:r=o
goto n
o:s=q+1
goto p
}
func Fn24354(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,q,f,h,g,l,c,r,s,n,t,u,v,w,d,x int32
var y,o,z,A,B,e,C,D,p,E,F,G,i,j,H,I int32
var b int32
k=0
q=m.G0
f=q-16
m.G0=f
h= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(h)+160)
if g== -1{b=k
goto a
}
l=int32(*_u8(a,uint32(h)+317))
if l&2!=0{goto e
}
w=int32(*_u8(a,uint32(l0)+17))
if w&1==0{goto f
}
if l&16!=0{b=k
goto a
}
e=Fn24996(m,l1,l2,g,1,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if l1==0{b=e
goto a
}
D=int32(*_u8(a,uint32(l1)+1075))
if D&64==0{b=e
goto a
}
p= *_i32(a,uint32(l1)+2064)
if p!=0{goto g
}
c:F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+8)
if G<=0{b=e
goto a
}
i=e
j=9094069
d:H= *_i32(a,uint32(h)+160)
*_i32(a,uint32(f))=H
Fn24491(m,l1,l0,j,f)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
b=i
a:m.G0=f+16
return b
e:c=Fn24996(m,l1,l2,g,1,2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if l1==0{b=c
goto a
}
s=int32(*_u8(a,uint32(l1)+1075))
if s&64==0{b=c
goto a
}
n= *_i32(a,uint32(l1)+2064)
if n!=0{goto h
}
i:u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u)+8)
if v<=0{b=c
goto a
}
i=c
j=9094029
goto d
b:return 0
h:t= *_i32(a,uint32(n)+4)
if t<=0{b=c
goto a
}
goto i
f:d=Fn24996(m,l1,l2,g,2,1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if l1==0{b=d
goto a
}
y=int32(*_u8(a,uint32(l1)+1075))
if y&64==0{b=d
goto a
}
o= *_i32(a,uint32(l1)+2064)
if o!=0{goto j
}
k:A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A)+8)
if B<=0{b=d
goto a
}
i=d
j=9093958
goto d
j:z= *_i32(a,uint32(o)+4)
if z<=0{b=d
goto a
}
goto k
g:E= *_i32(a,uint32(p)+4)
if E<=0{b=e
goto a
}
goto c
goto c
}
func Fn24519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var j,N,ac,ad,i,ae,O,k,b,P,af,ag,ah,ai,aj,ak int32
var al,c,y,d,e,am,Q,l,z,A,B,R,an,ao,ap,S int32
var C,D,n,T,o,p,q,aq,ar,as,U,r,V,at,au,f int32
var E,g,h,av,W,s,F,G,H,X,aw,ax,ay,Y,I,J int32
var t,Z,u,v,w,az,aA,aB,aa,x,K,L int32
var ab,aC,aD,aE int64
_=ae
j=0
*_u8(a,uint32(l5))=uint8(j)
N=l0+4
ac= *_i32(a,uint32(N)+12)
if ac==j{L=j
goto f
}
ad=m.G0
i=ad-16
m.G0=i
*_i64(a,uint32(i)+8)=0
ab=1000000000
ae=Fn37745(m,0,ab,i+8)
a=m.M
aC= *_i64(a,uint32(i)+8)
aD=base.I64_div_u_s(aC,ab)
m.G0=i+16
O= *_i32(a,uint32(N))
if O==0{L=j
goto f
}
k=O
j:b= *_i32(a,uint32(k)+4)
P= *_i32(a,uint32(k)+12)
aE= *_i64(a,uint32(b)+24)
if aE<aD{goto k
}
ai= *_i32(a,uint32(b)+8)
if l2!=ai{goto a
}
aj= *_i32(a,uint32(b)+20)
if aj&l4==0{goto a
}
ak=int32(*_u16(a,uint32(l1)+20))
al=int32(*_u16(a,uint32(b)+4))
if ak!=al{goto a
}
c= *_i32(a,uint32(l1)+4)
y=Fn37997(m,c)
a=m.M
d= *_i32(a,uint32(b))
e=Fn37997(m,d)
a=m.M
if y!=0{goto l
}
Q=0
m:if Q!=e{goto a
}
if c==0{goto g
}
if d==0{goto g
}
l=int32(*_u8(a,uint32(c)))
if e==0{goto n
}
if l==0{goto o
}
z=c+1
A=d
B=e
R=l
p:an=int32(*_u8(a,uint32(R)+uint32(_consts[116])))
ao=int32(*_u8(a,uint32(A)))
ap=int32(*_u8(a,uint32(ao)+uint32(_consts[116])))
if an!=ap{goto q
}
S=1
C=A+S
D=B-S
n=int32(*_u8(a,uint32(z)))
if n==0{o=C
p=n
q=D
goto b
}
T=1
if B!=T{z=z+T
A=C
B=D
R=n
goto p
}
o=C
p=n
q=D
b:if q==0{goto r
}
aq=int32(*_u8(a,uint32(p)+uint32(_consts[116])))
ar=int32(*_u8(a,uint32(o)))
as=int32(*_u8(a,uint32(ar)+uint32(_consts[116])))
r=base.B2i32(aq==as)
c:if r==0{goto a
}
*_i32(a,uint32(l3))=b
V=0
at=int32(*_u16(a,uint32(l1)+20))
au=int32(*_u16(a,uint32(b)+16))
if at!=au{K=V
goto h
}
f= *_i32(a,uint32(l1)+4)
E=Fn37997(m,f)
a=m.M
g= *_i32(a,uint32(b)+12)
h=Fn37997(m,g)
a=m.M
if E!=0{goto s
}
W=0
t:if W!=h{K=V
goto h
}
if f==0{goto i
}
if g==0{goto i
}
s=int32(*_u8(a,uint32(f)))
if h==0{goto u
}
if s==0{goto v
}
F=f+1
G=g
H=h
X=s
w:aw=int32(*_u8(a,uint32(X)+uint32(_consts[116])))
ax=int32(*_u8(a,uint32(G)))
ay=int32(*_u8(a,uint32(ax)+uint32(_consts[116])))
if aw!=ay{goto x
}
Y=1
I=G+Y
J=H-Y
t=int32(*_u8(a,uint32(F)))
if t==0{u=I
v=t
w=J
goto d
}
Z=1
if H!=Z{F=F+Z
G=I
H=J
X=t
goto w
}
u=I
v=t
w=J
d:if w==0{goto y
}
az=int32(*_u8(a,uint32(v)+uint32(_consts[116])))
aA=int32(*_u8(a,uint32(u)))
aB=int32(*_u8(a,uint32(aA)+uint32(_consts[116])))
x=base.B2i32(az==aB)
e:K=base.B2i32(x!=0)
h: *_u8(a,uint32(l5))=uint8(K)
L=1
f:return L
z:return 0
a:if P!=0{k=P
goto j
}
goto z
k:Fn24677(m,k)
a=m.M
af=m.ExcPending
if af!=0{goto A
}
ag= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[ag].(func(*base.Module,int32))(m,b)
a=m.M
ah=m.ExcPending
if ah==0{goto a
}
A:return 0
l:am=int32(*_u8(a,uint32(y+c-1)))
Q=y-base.B2i32(am==46)
goto m
g:U=0
r=base.B2i32(c|d==U)&base.B2i32(e!=U)
goto c
n:o=d
p=l
q=e
goto b
o:o=d
p=l
q=e
goto b
q:r=0
goto c
r:r=1
goto c
s:av=int32(*_u8(a,uint32(f+E-1)))
W=E-base.B2i32(av==46)
goto t
i:aa=0
x=base.B2i32(f|g==aa)&base.B2i32(h!=aa)
goto e
u:u=g
v=s
w=h
goto d
v:u=g
v=s
w=h
goto d
x:x=0
goto e
y:x=1
goto e
}
func Fn24532(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,o,p,h,q,r,d,s,i,t,u,v,w,e,j,b int32
var k,x,y,z,A,f,l,B,C,D,E,F,c,G,H,I int32
var g,J int32
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
h= *_i32(a,uint32(l0))
if h==0{goto d
}
i=h
e:t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(l0)+4)
v=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,t)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=i+v<<2
j=e
f:b= *_i32(a,uint32(j))
if b==0{goto g
}
k=b+16
x= *_i32(a,uint32(b)+12)
y= *_i32(a,uint32(l0)+8)
z=m.T0[y].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,x,l1,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{j=b
goto f
}
f= *_i32(a,uint32(b)+4)
if f!=0{goto h
}
i: *_i32(a,uint32(b)+8)=l4
*_i32(a,uint32(b)+4)=l3
j:g=l3
b:J=m.G0
m.G0=J+32
return g
c:base.Wasm_trap_unreachable()
for{}
d:q= *_i32(a,uint32(l0)+16)
r= *(*int32)(unsafe.Add(a,_consts[118]))
d=m.T0[r].(func(*base.Module,int32,int32)int32)(m,q,4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0))=d
if d==0{g=0
goto b
}
i=d
goto e
a:return 0
g:F= *(*int32)(unsafe.Add(a,_consts[119]))
c=m.T0[F].(func(*base.Module,int32)int32)(m,l2+20)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if c==0{g=0
goto b
}
*_i32(a,uint32(c))=0
if l2!=0{goto k
}
l:H= *_i32(a,uint32(e))
*_i32(a,uint32(c))=H
*_i32(a,uint32(c)+8)=l4
*_i32(a,uint32(c)+4)=l3
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(e))=c
I= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=I+1
goto j
h:l= *_i32(a,uint32(b)+8)
if l!=0{goto m
}
D= *_i32(a,uint32(l0)+12)
m.T0[D].(func(*base.Module,int32))(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n: *_i32(a,uint32(b)+4)=0
goto i
m:B= *_i32(a,uint32(b)+12)
m.T0[l].(func(*base.Module,int32,int32,int32))(m,k,B,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto n
k:base.MemoryCopy(m,c+16,l1,l2)
goto l
}
func Fn25046(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var N,O,P,b,k,f,Q,l,u,v,c,g,n,R,w,x int32
var y,z,S,T,U,V,A,o,i,W,X,Y,Z,p,B,C int32
var d,h,q,aa,D,E,F,G,ab,ac,H,ad,r,j,ae,af int32
var ag,ah,I,ai,e int32
var aj,s,J,t,K,L int64
N=m.G0
O=m.G4
if N-O<65536{goto i
}
P=m.G0
b=P-4128
m.G0=b
k=26
f= *_i32(a,uint32(l1)+8)
aj= *_i64(a,uint32(f)+32)
if aj!=0{e=k
goto a
}
Q= *_i32(a,uint32(l0)+320)
if Q==0{goto g
}
l=b+16
u=0
v=16402
*_u16(a,uint32(l)+4)=uint16(u)
if l0==0{goto c
}
c= *_i32(a,uint32(l0)+20)
if c==0{goto c
}
g=int32(*_u16(a,uint32(c)+84))
if g==0{goto j
}
n=g<<1
k:R=int32(*_u16(a,uint32(n+(c+84))))
if v==R{goto c
}
w=n-2
if w!=0{n=w
goto k
}
if 14<uint32(g){goto c
}
x=g
l:y=1
*_u16(a,uint32(c+x<<(uint(y)%32))+86)=uint16(v)
*_i32(a,uint32(l))=c
z=g+y
*_u16(a,uint32(c)+84)=uint16(z)
*_u16(a,uint32(l)+4)=uint16(z)
c:S= *_i32(a,uint32(l0)+400)
T= *_i32(a,uint32(l0)+320)
U=m.T0[T].(func(*base.Module,int32,int64,int32)int32)(m,S,l2,0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
A=b+16
o=int32(*_u16(a,uint32(A)+4))
if o==0{goto d
}
i= *_i32(a,uint32(A))
if i==0{goto d
}
W= *_i32(a,uint32(i))
if W!=764702{goto d
}
X=int32(*_u16(a,uint32(i)+84))
if uint32(X)<uint32(o){goto d
}
Y=o-1
*_u16(a,uint32(i)+84)=uint16(Y)
d:switch U{case 0:goto h
default:case 2:goto g
}
Fn24486(m,l0,8782503,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
e=k
a:m.G0=b+4128
return e
i:base.Wasm_trap_unreachable()
for{}
h:I=0
K= *_i64(a,uint32(f)+24)
if K<=0{e=I
goto a
}
L=K-l2
*_i64(a,uint32(f)+24)=L
if 0<L{e=I
goto a
}
Fn24486(m,l0,9075504,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
e=18
goto a
g:s=0
m:J=l2-s
if J<=4096{goto n
}
p=4096
o:B=0
C=16388
*_u16(a,uint32(b)+uint32(_consts[120]))=uint16(B)
if l0==0{goto e
}
d= *_i32(a,uint32(l0)+20)
if d==0{goto e
}
h=int32(*_u16(a,uint32(d)+84))
if h==0{goto p
}
q=h<<1
q:aa=int32(*_u16(a,uint32(q+(d+84))))
if C==aa{goto e
}
D=q-2
if D!=0{q=D
goto q
}
if 14<uint32(h){goto e
}
E=h
r:F=1
*_u16(a,uint32(d+E<<(uint(F)%32))+86)=uint16(C)
*_i32(a,uint32(b)+uint32(_consts[121]))=d
G=h+F
*_u16(a,uint32(d)+84)=uint16(G)
*_u16(a,uint32(b)+uint32(_consts[120]))=uint16(G)
e:ab= *_i32(a,uint32(f)+20)
ac= *_i32(a,uint32(f)+16)
H=m.T0[ac].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+16,1,p,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
t=s+base.I64_extend_i32_u(H)
r=int32(*_u16(a,uint32(b)+uint32(_consts[120])))
if r==0{goto f
}
j= *_i32(a,uint32(b)+uint32(_consts[121]))
if j==0{goto f
}
ae= *_i32(a,uint32(j))
if ae!=764702{goto f
}
af=int32(*_u16(a,uint32(j)+84))
if uint32(af)<uint32(r){goto f
}
ag=r-1
*_u16(a,uint32(j)+84)=uint16(ag)
f:if uint32(p)<=uint32(H-1){goto s
}
if t<l2{s=t
goto m
}
goto h
j:x=u
goto l
b:return 0
n:p=base.I32_wrap_i64(J)
goto o
p:E=B
goto r
s: *_i64(a,uint32(b))=t
Fn24486(m,l0,8452547,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
e=k
goto a
}
func Fn25555(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,d,f,g,r,s,t,e,u,v,h,i,j,c,w int32
var k,x,l,n,y,o,z,A,B,p,C,D int32
var E,F int64
q=m.G0
b=q-16
m.G0=b
d= *_i32(a,uint32(l0)+100)
f= *_i32(a,uint32(l0)+12)
if uint32(d)<uint32(f+61){goto c
}
Fn37790(m,9512575,9132737,1337,8515566)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,8763358,9132737,645,8515435)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:if 61<=uint32(d){goto e
}
h=d*76
i=h+24612068
j=0
c=h+24612000
f: *_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b))=c
w= *_i32(a,uint32(i))
*_i32(a,uint32(b)+8)=w
k=0
x=int32(*_u8(a,uint32(l0)+126))
*_u8(a,uint32(b)+12)=uint8(base.B2i32(x!=k))
l= *_i32(a,uint32(c)+16)
if l!= -1{goto g
}
h:n= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(b)+4)=n
y=int32(*_u8(a,uint32(l0)+125))
if y==0{goto b
}
o=0
z=Fn25551(m,l0,b,o,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto b
}
Fn25577(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
p= -901
i:m.G0=b+16
return p
e:g=d-61
if uint32(f)<=uint32(g){goto d
}
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(r+s&(t+g)<<2))
u= *_i32(a,uint32(e)+12)
v= *_i32(a,uint32(e))
i=e+8
j=u
c=v
goto f
g: *_i32(a,uint32(c)+16)=l+1
goto h
b:E= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1)+8)=E
F= *_i64(a,uint32(b))
*_i64(a,uint32(l1))=F
*_i32(a,uint32(l0)+92)=n
*_i32(a,uint32(l0)+88)=c
*_i32(a,uint32(l0)+84)=0
p=k
goto i
a:return 0
}
func Fn25846(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,b,d,g,c,h,v,i,j,w,k,x,y,l,n,o int32
var z,p,q,A,r,B,s,C,e,t,D,E,F,G,f,H int32
u=m.G0
b=u-1024
m.G0=b
if l1!=0{goto h
}
i:if l2==0{goto c
}
l= *_i32(a,uint32(l0)+220)
if l&2048!=0{goto c
}
p=l
q=0
j: *_i32(a,uint32(l0)+832)=129
Fn25836(m,l0,b,4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
r=768
if p&r==r{goto d
}
s=q
k:C= *_i32(a,uint32(l0)+416)
e= *_i32(a,uint32(b))
t=8
if C==int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(e,t){f=0
goto b
}
if s!=0{goto l
}
e:E=int32(*_u8(a,uint32(l0)+221))
if E&2==0{goto f
}
m:Fn25812(m,l0,8649325)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:d=l1
n:g=1024
if uint32(g)<=uint32(d){goto o
}
c=d
p:h=d-c
if l0!=0{goto q
}
r:if h!=0{d=h
goto n
}
goto i
o:c=g
goto p
q:Fn25836(m,l0,b,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{goto g
}
i= *_i32(a,uint32(l0)+220)
j=768
w=int32(*_u8(a,uint32(l0)+391))
if w&32!=0{goto s
}
k=base.B2i32(i&2048==0)
t:if k==0{goto g
}
x= *_i32(a,uint32(l0)+416)
y=Fn14991(m,x,b,c)
a=m.M
*_i32(a,uint32(l0)+416)=y
g:goto r
a:return 0
s:k=base.B2i32(i&j!=j)
goto t
b:m.G0=b+1024
return f
d:f=0
goto b
u: *_i32(a,uint32(l0)+832)=129
Fn25836(m,l0,b,4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if n&2048==0{s=o
goto k
}
goto d
c:n= *_i32(a,uint32(l0)+220)
o=1
z=int32(*_u8(a,uint32(l0)+391))
if z&32==0{goto u
}
p=n
q=o
goto j
f:Fn25813(m,l0,8649325)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=1
goto b
v:F=int32(*_u8(a,uint32(l0)+221))
if F&4==0{goto m
}
goto f
l:D=int32(*_u8(a,uint32(l0)+391))
if D&32==0{goto v
}
goto e
goto e
}
func Fn25871(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var y,z,h,i,c,A,d,b,B,j,k,C,l,D,E,e int32
var n,o,p,q,F,G,r,H,I,J,s,t,K,L,N,O int32
var u,f,g,v,P,Q,w,R,x int32
y= *_i32(a,uint32(l0)+228)
z= *_i32(a,uint32(l0)+388)
if y!=z{*_i32(a,uint32(l0)+256)=9057725
return
}
*_i32(a,uint32(l0)+248)=0
*_i32(a,uint32(l0)+244)=l3
if l5!=0{goto e
}
h=2
f:i=l0+232
c=1024
a:A= *_i32(a,uint32(l0)+236)
if A!=0{goto g
}
d= *_i32(a,uint32(l2))
if uint32(c)<uint32(d){goto h
}
b=d
i: *_i32(a,uint32(l2))=d-b
if b!=0{goto j
}
k: *_i32(a,uint32(l0)+236)=b
*_i32(a,uint32(l0)+232)=l1
e=b
n=base.B2i32(b==0)
l:o= *_i32(a,uint32(l0)+248)
if o==0{goto m
}
q=o
n:F= *_i32(a,uint32(l2))
G=int32(*_u8(a,uint32(l0)+448))
r=0
if base.B2i32(G==r)|n==r{goto o
}
p:if F!=0{goto q
}
s=h
r:t=Fn15008(m,i,s)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if t!=0{goto s
}
N= *_i32(a,uint32(l4))
if N!=0{c=e
goto a
}
O= *_i32(a,uint32(l0)+248)
if O!=0{c=e
goto a
}
u=0
f=u
g=u
c:v=0
*_i32(a,uint32(l0)+248)=v
P= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=P+g
Q= *_i32(a,uint32(l0)+256)
if Q==v{goto t
}
u:return
e:h=4
goto f
g:e=c
n=0
goto l
h:b=c
goto i
j:Fn25836(m,l0,l1,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if b==0{goto d
}
j= *_i32(a,uint32(l0)+220)
k=768
C=int32(*_u8(a,uint32(l0)+391))
if C&32!=0{goto v
}
l=base.B2i32(j&2048==0)
w:if l==0{goto d
}
D= *_i32(a,uint32(l0)+416)
E=Fn14991(m,D,l1,b)
a=m.M
*_i32(a,uint32(l0)+416)=E
d:goto k
b:return
v:l=base.B2i32(j&k!=k)
goto w
m:p= *_i32(a,uint32(l4))
*_i32(a,uint32(l0)+248)=p
*_i32(a,uint32(l4))=0
q=p
goto n
o:H= *_i32(a,uint32(i))
I=int32(*_i8(a,uint32(H)))
if!(I<0){J=0
*_u8(a,uint32(l0)+448)=uint8(J)
goto p
}
*_i32(a,uint32(l0)+256)=9527423
f= -3
g=q
goto c
q:s=0
goto r
s:L= *_i32(a,uint32(l0)+248)
f=t
g=L
goto c
t:w=f+7
if uint32(w)<=9{goto x
}
x=8984415
y: *_i32(a,uint32(l0)+256)=x
goto u
x:R= *_i32(a,uint32(w<<2)+uint32(_consts[122]))
x=R
goto y
}
func Fn25875(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,b,p,c,d,q,e,r,s,f,t,u,g,h,v,w int32
var x,y,z,A,i,j,k,B,C,D,E,F,G,l,H,I int32
var n int32
o=m.G0
b=o-16
m.G0=b
if l0!=0{goto c
}
d:f=0
t=Fn25846(m,l0,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto e
}
n=0
f:m.G0=b+16
return n
c:Fn25836(m,l0,b+7,9)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c= *_i32(a,uint32(l0)+220)
d=768
q=int32(*_u8(a,uint32(l0)+391))
if q&32!=0{goto g
}
e=base.B2i32(c&2048==0)
h:if e==0{goto i
}
r= *_i32(a,uint32(l0)+416)
s=Fn14991(m,r,b+7,9)
a=m.M
*_i32(a,uint32(l0)+416)=s
i:goto d
a:return 0
g:e=base.B2i32(c&d!=d)
goto h
e:g=int32(*_i8(a,uint32(b)+7))
h=g&255
if g<0{goto j
}
y=int32(*_u8(a,uint32(b)+10))
z=int32(*_u8(a,uint32(b)+8))
A=int32(*_u8(a,uint32(b)+9))
i=y|(z<<16|h<<24|A<<8)
k:j=int32(*_i8(a,uint32(b)+11))
k=j&255
if j<0{goto l
}
E=int32(*_u8(a,uint32(b)+14))
F=int32(*_u8(a,uint32(b)+12))
G=int32(*_u8(a,uint32(b)+13))
l=E|(F<<16|k<<24|G<<8)
m:H=int32(*_u8(a,uint32(b)+15))
if l0==0{goto b
}
if l1==0{goto b
}
*_u8(a,uint32(l1)+148)=uint8(H)
*_i32(a,uint32(l1)+144)=l
*_i32(a,uint32(l1)+140)=i
I= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=I|256
b:n=3
goto f
j:v=int32(*_u8(a,uint32(b)+8))
w=int32(*_u8(a,uint32(b)+10))
x=int32(*_u8(a,uint32(b)+9))
i=0-(v*2147418112-(w|(x<<8|h<<24)))&2147483647
goto k
l:B=int32(*_u8(a,uint32(b)+12))
C=int32(*_u8(a,uint32(b)+14))
D=int32(*_u8(a,uint32(b)+13))
l=0-(B*2147418112-(C|(D<<8|k<<24)))&2147483647
goto m
}
func Fn26485(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var r,b,k,f,l,s,t,g,c,n,o,u,d,v,p,w int32
var q,h,x,e,i,j,y,z,A int32
r=m.G0
b=r-16
k=24792236
f=1
l=2
s=int32(*_u16(a,uint32(l4+l2<<(uint(f)%32)-l)))
t=int32(*_u16(a,uint32(l5+l3<<(uint(f)%32)-l)))
g=l0
c=0
for{if base.B2i32(l3==c)==0{n=0
o=int32(*_u8(a,uint32(c+(l3+k))))
u=n-o
d=n
for{if base.B2i32(l2==d)==0{*_u16(a,uint32(b)+10)=uint16(t)
*_u16(a,uint32(b)+14)=uint16(s)
v=int32(*_u16(a,uint32(l5+c<<1)))
*_u16(a,uint32(b)+12)=uint16(v)
p=d<<1
w=int32(*_u16(a,uint32(l4+p)))
*_u16(a,uint32(b)+8)=uint16(w)
*_u8(a,uint32(b)+5)=uint8(u)
*_u8(a,uint32(b)+4)=uint8(o)
q=int32(*_u8(a,uint32(d+(l2+k))))
*_u8(a,uint32(b)+6)=uint8(q)
h=0
x=h-q
*_u8(a,uint32(b)+7)=uint8(x)
e=h
i=b+8
j=h
for{if base.B2i32(e==4)==0{y=int32(*_u16(a,uint32(i)))
z=int32(*_u8(a,uint32(b+4+e)))
e=e+1
i=i+2
j=y*z+j
continue
}
break
break
}
A=int32(uint32(j+256)>>9)
*_u16(a,uint32(g+p))=uint16(A)
d=d+1
continue
}
break
break
}
g=g+l1<<(uint(f)%32)
c=c+1
continue
}
break
break
}
return
}
func Fn26930(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,Z,d,s,k,t,u,v,h,w,l,n,c,b,x,y int32
var z,A,B,C,D,E,F,G,H,o,I,aa,ab,ac,f,J int32
var K,L,ad,ae,N,O,P,af,Q,R,S,i,e,p,T,ag int32
var ah,ai,aj,ak,al,U,V,q,W,X,am,r,an,ao,ap,aq int32
var Y,j int32
var ar,as,at,au,av int64
g=0
Z=m.G0
d=Z-176
m.G0=d
s=g
k=g
t=g
u= -1
v=g
c:if u!=1{goto d
}
i=s
e=k
p=t
T=v
e:if T!=0{goto f
}
*_i32(a,uint32(e)+208)=1
ah= *_i32(a,uint32(i))
ai= *_i32(a,uint32(p))
*_i32(a,uint32(d)+164)=e
*_i32(a,uint32(d)+168)=p
*_i32(a,uint32(d)+172)=i
aj= *_i32(a,uint32(i)+4)
Fn27198(m,ai+11232,ah,aj,d+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto g
}
Y=0
*_i32(a,uint32(e)+208)=Y
j=Y
a:m.G0=d+176
return j
g:al=int32(m.ExcTag)
av=int64(m.ExcVals[0])
m.ExcPending=0
if al==0{goto h
}
m.ExcPending=1
i:return 0
d:h= *_i32(a,uint32(l1))
if h==0{j=8
goto a
}
w= *_i32(a,uint32(l0)+uint32(_consts[123]))
if w==0{j=1
goto a
}
*_i32(a,uint32(d)+164)=k
l= *_i32(a,uint32(w)+16)
*_i32(a,uint32(d)+168)=l
*_i32(a,uint32(d)+172)=h
n=8
c=h+n
b=d+16
x= *_i32(a,uint32(c)+64)
*_i32(a,uint32(b)+40)=x
y= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b)+44)=y
z= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+48)=z
A= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+16)=A
B= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+24)=B
ar= *_i64(a,uint32(c)+48)
C= *_i32(a,uint32(c)+28)
*_i32(a,uint32(b))=C
D= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+8)=D
E= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+4)=int32(uint32(C+E)>>(uint(E)%32))
F= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+12)=int32(uint32(D+F)>>(uint(F)%32))
G= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+20)=int32(uint32(A+G)>>(uint(G)%32))
*_i64(a,uint32(b)+128)=ar
H= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+28)=int32(uint32(B+H)>>(uint(H)%32))
o= *_i32(a,uint32(c)+76)
*_i32(a,uint32(b)+32)=o
I= *_i32(a,uint32(c)+80)
*_i32(a,uint32(b)+36)=I
aa= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+104)=aa
as= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+108)=as
at= *_i64(a,uint32(c)+20)
*_i64(a,uint32(b)+120)=at
ab= *_i32(a,uint32(c)+16)
*_u8(a,uint32(b)+116)=uint8(ab)
ac=int32(*_u8(a,uint32(c)+1))
if ac&n==0{goto j
}
f=1
*_i32(a,uint32(b)+48)=int32(uint32(z)>>(uint(f)%32))
*_i32(a,uint32(b)+44)=int32(uint32(y)>>(uint(f)%32))
*_i32(a,uint32(b)+40)=int32(uint32(x)>>(uint(f)%32))
*_i32(a,uint32(b)+36)=I>>(uint(f)%32)
J=o>>(uint(f)%32)
*_i32(a,uint32(b)+32)=J
K=J
L=n
k: *_i32(a,uint32(b)+140)=L
au= *_i64(a,uint32(c)+56)
*_i64(a,uint32(b)+92)=au
ad= *_i32(a,uint32(c)+120)
*_i32(a,uint32(b)+144)=ad
ae= *_i32(a,uint32(c)+28)
N=base.I32_div_s(K-(ae+31)&-32,int32(2))
O=0
if O<N{goto l
}
P=O
m: *_i32(a,uint32(b)+84)=P
af= *_i32(a,uint32(l))
Q= *_i32(a,uint32(af)+uint32(_consts[124]))
R=Q+212
S=d+12
if S==0{goto n
}
*_i32(a,uint32(R)+4)=1
*_i32(a,uint32(R))=S
i=h
e=Q
p=l
T=0
goto e
j:K=o
L=0
goto k
l:P=N
goto m
n:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(e)+208)=0
ag= *_i32(a,uint32(e))
j=ag
goto a
h:U=int32(av)
m.G0=d
V= *_i32(a,uint32(U+4))
q= *_i32(a,uint32(U))
W=d+12
X= *_i32(a,uint32(q)+4)
if X==0{goto b
}
if W==0{goto b
}
am= *_i32(a,uint32(q))
if am==W{goto o
}
r=0
p:if r!=0{goto q
}
Fn14365(m,q,V)
a=m.M
aq=m.ExcPending
if aq!=0{goto i
}
base.Wasm_trap_unreachable()
for{}
b:base.Wasm_trap_unreachable()
for{}
o:r=X
goto p
q:an= *_i32(a,uint32(d)+172)
ao= *_i32(a,uint32(d)+168)
ap= *_i32(a,uint32(d)+164)
s=an
k=ap
t=ao
u=r
v=V
goto c
}
func Fn26982(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){a:=m.M
var D,n,c,g,o,E,p,h,q,r,d,e,F,G,s,t int32
var u,i,b,v,w,x,y,z,j,k,A,f,B,C,l int32
_=E
D= *_i32(a,uint32(l0)+480)
n=D-l2
c=int32(*_u8(a,uint32(l1)+uint32(_consts[125])))
if n<c{g=n
}else{g=c
}
o=0
E=base.B2i32(l4== -1)
if l4== -1{h=o
}else{p=1
if l2&p==0{h=p
}else{h=base.B2i32(1<uint32(c))
}
}
if g<16{q=g
}else{q=16
}
r=l4-l11+1
d=o
for{if d<q{e=int32(*_u8(a,uint32(l1)+uint32(_consts[125])))
F= *_i32(a,uint32(l1)+4048)
G= *_i32(a,uint32(l1)+8)
s=2
t= *_i32(a,uint32(F+G*(d+h)<<(uint(s)%32)+l4<<(uint(s)%32)))
u=int32(*_u8(a,uint32(t)))
i=int32(*_u8(a,uint32(u)+uint32(_consts[126])))
if uint32(e)<uint32(i){b=e
}else{b=i
}
if uint32(c)<16{v=2
if uint32(b)<=uint32(v){w=v
}else{w=b
}
if l4== -1{x=b
}else{x=w
}
j=x
}else{y=4
if uint32(b)<=uint32(y){z=y
}else{z=b
}
j=z
}
k=2
if uint32(e)<uint32(k){l=k
}else{if uint32(i)<uint32(e){l=k
}else{A=int32(*_u8(a,uint32(u)+uint32(_consts[127])))
if r<A{f=r
}else{f=A
}
*_i32(a,uint32(l12))=f+(l4^ -1)
B=2
if f<=B{C=B
}else{C=f
}
l=C
}
}
Fn27004(m,t,l3,l7,l8,l9,l5,l6,l10,l0+15016,j*l)
a=m.M
d=j+d
continue
}
break
break
}
return
}
func Fn27255(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,n,o,J,y,K,p,e,g,h,L,b,i,z,N,O int32
var P,Q,A,R,S,B,T,C,U,V,W,q,X,Y,j,c int32
var Z,d,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,D,r,s,ak int32
var k,t,al,E,F,f,l,G,u,H,I,v,am,an,ao,w int32
x=8
n= *_i32(a,uint32(l1))
if n==0{w=x
goto c
}
o= *_i32(a,uint32(l0)+2824)
J= *_i32(a,uint32(o)+240)
if J!=0{goto e
}
K= *_i32(a,uint32(o)+228)
p=K
e=l0+1696
f:g= *_i32(a,uint32(n))
h= *_i32(a,uint32(n)+4)
L=m.G0
b=L-16
m.G0=b
i=0
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=i
z= -1
if 8<uint32(g){j=z
goto b
}
if 8<uint32(h){j=z
goto b
}
N=int32(*_u8(a,uint32(g)+uint32(_consts[128])))
*_i32(a,uint32(b+12))=N
O=int32(*_u8(a,uint32(g)+uint32(_consts[129])))
*_i32(a,uint32(b+8))=O
P=int32(*_u8(a,uint32(h)+uint32(_consts[128])))
*_i32(a,uint32(b+4))=P
Q=int32(*_u8(a,uint32(h)+uint32(_consts[129])))
*_i32(a,uint32(b))=Q
A= *_i32(a,uint32(b)+8)
R= *_i32(a,uint32(b)+12)
S= *_i32(a,uint32(e)+24)
B=1
T=base.I32_div_s(A+R*S-B,A)
*_i32(a,uint32(p)+uint32(_consts[130]))=T
C= *_i32(a,uint32(b))
U= *_i32(a,uint32(b)+4)
V= *_i32(a,uint32(e)+28)
W=base.I32_div_s(C+U*V-B,C)
*_i32(a,uint32(p)+uint32(_consts[131]))=W
q=0
if g|h==q{j=q
goto b
}
X=0
*_u8(a,uint32(e)+69)=uint8(X)
Y=1
*_u8(a,uint32(e)+252)=uint8(Y)
j=q
b:m.G0=b+16
if j!=0{w=x
goto c
}
c= *_i32(a,uint32(l0)+2824)
Z= *_i32(a,uint32(c)+240)
if Z!=0{goto g
}
an=Fn27256(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto h
}
w=an
c:return w
e:y= *_i32(a,uint32(o)+228)
p=y
e=y+259776
goto f
g:d= *_i32(a,uint32(c)+228)
aa= *_i32(a,uint32(d)+uint32(_consts[132]))
if uint32(aa-1)<2{goto a
}
ab= *_i32(a,uint32(c)+uint32(_consts[133]))
if ab!=0{goto a
}
ac=int32(*_u8(a,uint32(d)+uint32(_consts[134])))
if ac!=0{goto a
}
ad=int32(*_u8(a,uint32(d)+uint32(_consts[135])))
if ad!=0{goto a
}
ae=int32(*_u8(a,uint32(d)+uint32(_consts[136])))
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(d)+uint32(_consts[137])))
if af!=0{goto a
}
ag=int32(*_u8(a,uint32(d)+uint32(_consts[138])))
if ag!=0{goto a
}
ah= *_i32(a,uint32(d)+uint32(_consts[139]))
if ah!=2{goto a
}
ai= *_i32(a,uint32(d)+uint32(_consts[140]))
if ai<2{goto a
}
aj=int32(*_u8(a,uint32(d)+uint32(_consts[141])))
if aj==0{goto a
}
d:return 0
a:D= *_i32(a,uint32(c)+208)
if D<2{goto d
}
r=D-1
s=c+4
i:if r==0{goto j
}
I= *_i32(a,uint32(s))
v= *_i32(a,uint32(I)+uint32(_consts[142]))
if v!=0{goto k
}
l:r=r-1
s=s+4
goto i
j:ak= *_i32(a,uint32(c)+228)
k=int32(*_u8(a,uint32(ak)+uint32(_consts[143])))
t=c+k<<2
al= *_i32(a,uint32(c)+uint32(_consts[144]))
E=al-k
F=0
if F<E{goto m
}
f=F
n:l=f<<2
G=0
u=base.B2i32(l==G)
if u==G{goto o
}
p:if f!=0{goto q
}
r:if u==0{goto s
}
t:H=f<<5
if H!=0{goto u
}
v:if u==0{goto w
}
x: *_i32(a,uint32(c)+208)=1
goto d
m:f=E
goto n
o:base.MemoryFill(m,t+12524,int32(0),l)
goto p
q:base.MemoryFill(m,c+k+13524,int32(0),f)
goto r
s:base.MemoryFill(m,t+6524,int32(0),l)
goto t
u:base.MemoryFill(m,c+k<<5+14024,int32(255),H)
goto v
w:base.MemoryFill(m,t+22024,int32(255),l)
goto x
k: *_i32(a,uint32(I)+uint32(_consts[142]))=0
am= *_i32(a,uint32(v))
*_i32(a,uint32(v))=am-1
goto l
h:return 0
}
func Fn27580(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var j,k,l,b,c,e,d,f,g,h,i,n,o,v,p,q int32
var r,s,w,t,u,x,y int32
var z int64
j=0
if j<l5{k=l5
}else{k=j
}
l=l2&31
b=int32(*_u8(a,uint32(l4)+uint32(_consts[145])))
c=int32(*_u8(a,uint32(l4)+uint32(_consts[146])))
e=l1
d=l0+248
f=k
g=l0+4344
h=l1+96
i=l0+4332
for{if f!=0{n= *_i32(a,uint32(d-4))
o=int32(uint32(c)>>(uint(n)%32))
if o!=0{v= *_i32(a,uint32(i))
base.MemoryCopy(m,e,v+l3>>(uint(n)%32),o)
}else{}
p= *_i32(a,uint32(d))
q=int32(uint32(b)>>(uint(p)%32))
if q!=0{base.MemoryCopy(m,h,g+int32(uint32(l)>>(uint(p)%32)),q)
}else{}
e=e+c
d=d+1336
f=f-1
g=g+32
h=b+h
i=i+4
continue
}
break
break
}
r=0
s=base.B2i32(c==r)
if s==r{w= *_i32(a,uint32(l0)+uint32(_consts[147]))
base.MemoryCopy(m,l1+192,w+l3,c)
}else{}
t=0
u=base.B2i32(b==t)
if u==t{base.MemoryCopy(m,l1+224,l0+l+4444,b)
}else{}
if s==0{x= *_i32(a,uint32(l0)+uint32(_consts[148]))
base.MemoryCopy(m,l1+264,x,c)
}else{}
if u==0{y= *_i32(a,uint32(l0)+uint32(_consts[149]))
base.MemoryCopy(m,l1+296,y,b)
}else{}
z= *_i64(a,uint32(l0)+uint32(_consts[148]))
*_i64(a,uint32(l1)+256)=z
return
}
func Fn29897(m*base.Module,l0 int32){a:=m.M
var d,e,b,i,j,t,f,k,g,l,c,n,o,p,u,q int32
var v,r,h,s,w,x int32
d=int32(*_u8(a,uint32(l0-31)))
e=int32(*_u8(a,uint32(l0-30)))
b=1
i=int32(uint32(d+e+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+64)=uint8(i)
j=int32(*_u8(a,uint32(l0-32)))
t=int32(uint32(d+j+b)>>(uint(b)%32))
*_u8(a,uint32(l0))=uint8(t)
f=int32(*_u8(a,uint32(l0-29)))
k=int32(uint32(e+f+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+65)=uint8(k)
*_u8(a,uint32(l0)+1)=uint8(i)
g=int32(*_u8(a,uint32(l0-28)))
l=int32(uint32(f+g+b)>>(uint(b)%32))
*_u8(a,uint32(l0)+66)=uint8(l)
*_u8(a,uint32(l0)+2)=uint8(k)
*_u8(a,uint32(l0)+3)=uint8(l)
c=2
n=f+c
o=int32(uint32(d+n+e<<(uint(b)%32))>>(uint(c)%32))
*_u8(a,uint32(l0)+96)=uint8(o)
p=e+c
u=int32(uint32(j+p+d<<(uint(b)%32))>>(uint(c)%32))
*_u8(a,uint32(l0)+32)=uint8(u)
q=int32(uint32(g+(p+f<<(uint(b)%32)))>>(uint(c)%32))
*_u8(a,uint32(l0)+97)=uint8(q)
*_u8(a,uint32(l0)+33)=uint8(o)
v=int32(*_u8(a,uint32(l0-25)))
r=int32(*_u8(a,uint32(l0-26)))
h=int32(*_u8(a,uint32(l0-27)))
s=int32(uint32(h+(n+g<<(uint(b)%32)))>>(uint(c)%32))
*_u8(a,uint32(l0)+98)=uint8(s)
*_u8(a,uint32(l0)+34)=uint8(q)
w=int32(uint32(v+(h+r<<(uint(b)%32))+c)>>(uint(c)%32))
*_u8(a,uint32(l0)+99)=uint8(w)
x=int32(uint32(r+(g+h<<(uint(b)%32))+c)>>(uint(c)%32))
*_u8(a,uint32(l0)+67)=uint8(x)
*_u8(a,uint32(l0)+35)=uint8(s)
return
}
func Fn29951(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,N,d,e,q,f,g,r,s,b,h,t,c,O,i,u int32
var v,w,x,P,j,y,z,A,B,Q,k,C,D,E,F,R int32
var l,G,H,n,I,o,J,K,L int32
if 0<l2{p=4
N= *_i32(a,uint32(l3-p))
d=l0
e=N
q=l2
f=l3
g=l1-p
for{r=g+4
s= *_i32(a,uint32(r))
b=int32(uint32(s^e)>>1)&2139062143+e&s
h=24
t=int32(uint32(b)>>(uint(h)%32))
c= *_i32(a,uint32(g))
O=base.I32_div_s(t-int32(uint32(c)>>(uint(h)%32)),int32(2))
i=t+base.I32_extend16_s(O)
if uint32(i)<256{u=i
}else{u=int32(uint32(i^-1)>>(uint(h)%32))
}
v=24
w=255
x=b&w
P=base.I32_div_s(x-c&w,int32(2))
j=x+base.I32_extend16_s(P)
if uint32(j)<256{y=j
}else{y=int32(uint32(j^-1)>>(uint(v)%32))
}
z=16
A=255
B=int32(uint32(b)>>(uint(z)%32))&A
Q=base.I32_div_s(B-int32(uint32(c)>>(uint(z)%32))&A,int32(2))
k=B+base.I32_extend16_s(Q)
if uint32(k)<256{C=k
}else{C=int32(uint32(k^-1)>>24)
}
D=8
E=255
F=int32(uint32(b)>>(uint(D)%32))&E
R=base.I32_div_s(F-int32(uint32(c)>>(uint(D)%32))&E,int32(2))
l=F+base.I32_extend16_s(R)
if uint32(l)<256{G=l
}else{G=int32(uint32(l^-1)>>24)
}
H=u<<(uint(v)%32)+y+C<<16+G<<8
n= -16711936
I= *_i32(a,uint32(d))
o=16711935
J=(H&n+I&n)&n|(H&o+I&o)&o
*_i32(a,uint32(f))=J
K=4
L=q-1
if L!=0{d=d+K
e=J
q=L
f=f+K
g=r
continue
}
break
break
}
}else{}
return
}
func Fn30261(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,l,n,o,p,c,q,d,r,s,t,u,v int32
var e,w,x,y,f,z,A,B,g,C,D,h,E,F,G int32
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
b= *_i32(a,uint32(l0)+344)
if l1==2{goto f
}
c=b
g: *_i32(a,uint32(b)+16)=0
q= *_i32(a,uint32(l0)+244)
if 2<=q{goto h
}
d= *_i32(a,uint32(l0)+248)
r= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(l0)+240)
if uint32(r)<uint32(s-1){goto i
}
u= *_i32(a,uint32(d)+72)
*_i32(a,uint32(c)+28)=u
c: *_i64(a,uint32(c)+20)=0
switch l1{case 0:goto j
default:case 2:goto k
case 3:goto l
}
h= *_i32(a,uint32(l0))
*_i32(a,uint32(h)+20)=4
E= *_i32(a,uint32(h))
m.T0[E].(func(*base.Module,int32))(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:G=m.G0
m.G0=G+32
return
e:base.Wasm_trap_unreachable()
for{}
f:l= *_i32(a,uint32(l0)+360)
n= *_i32(a,uint32(l))
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o==0{p= *_i32(a,uint32(l0)+344)
c=p
goto g
}
a:return
h: *_i32(a,uint32(c)+28)=1
goto c
i:t= *_i32(a,uint32(d)+12)
*_i32(a,uint32(c)+28)=t
goto c
k:B= *_i32(a,uint32(b)+152)
if B==0{goto m
}
d: *_i32(a,uint32(b)+4)=19114
goto b
l:y= *_i32(a,uint32(b)+152)
if y==0{goto n
}
o: *_i32(a,uint32(b)+4)=19113
goto b
j:v= *_i32(a,uint32(b)+152)
if v!=0{goto p
}
q: *_i32(a,uint32(b)+4)=19112
goto b
p:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+20)=4
w= *_i32(a,uint32(e))
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto q
n:f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+20)=4
z= *_i32(a,uint32(f))
m.T0[z].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto o
m:g= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+20)=4
C= *_i32(a,uint32(g))
m.T0[C].(func(*base.Module,int32))(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
goto d
}
func Fn30265(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,l,n,o,p,c,q,d,r,s,t,u,v int32
var e,w,x,y,f,z,A,B,g,C,D,h,E,F,G int32
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
b= *_i32(a,uint32(l0)+344)
if l1==2{goto f
}
c=b
g: *_i32(a,uint32(b)+16)=0
q= *_i32(a,uint32(l0)+244)
if 2<=q{goto h
}
d= *_i32(a,uint32(l0)+248)
r= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(l0)+240)
if uint32(r)<uint32(s-1){goto i
}
u= *_i32(a,uint32(d)+72)
*_i32(a,uint32(c)+28)=u
c: *_i64(a,uint32(c)+20)=0
switch l1{case 0:goto j
default:case 2:goto k
case 3:goto l
}
h= *_i32(a,uint32(l0))
*_i32(a,uint32(h)+20)=4
E= *_i32(a,uint32(h))
m.T0[E].(func(*base.Module,int32))(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:G=m.G0
m.G0=G+32
return
e:base.Wasm_trap_unreachable()
for{}
f:l= *_i32(a,uint32(l0)+360)
n= *_i32(a,uint32(l))
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o==0{p= *_i32(a,uint32(l0)+344)
c=p
goto g
}
a:return
h: *_i32(a,uint32(c)+28)=1
goto c
i:t= *_i32(a,uint32(d)+12)
*_i32(a,uint32(c)+28)=t
goto c
k:B= *_i32(a,uint32(b)+152)
if B==0{goto m
}
d: *_i32(a,uint32(b)+8)=19118
goto b
l:y= *_i32(a,uint32(b)+152)
if y==0{goto n
}
o: *_i32(a,uint32(b)+8)=19117
goto b
j:v= *_i32(a,uint32(b)+152)
if v!=0{goto p
}
q: *_i32(a,uint32(b)+8)=19116
goto b
p:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+20)=4
w= *_i32(a,uint32(e))
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto q
n:f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+20)=4
z= *_i32(a,uint32(f))
m.T0[z].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto o
m:g= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+20)=4
C= *_i32(a,uint32(g))
m.T0[C].(func(*base.Module,int32))(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
goto d
}
func Fn30267(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,l,n,o,p,c,q,d,r,s,t,u,v int32
var e,w,x,y,f,z,A,B,g,C,D,h,E,F,G int32
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
b= *_i32(a,uint32(l0)+344)
if l1==2{goto f
}
c=b
g: *_i32(a,uint32(b)+16)=0
q= *_i32(a,uint32(l0)+244)
if 2<=q{goto h
}
d= *_i32(a,uint32(l0)+248)
r= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(l0)+240)
if uint32(r)<uint32(s-1){goto i
}
u= *_i32(a,uint32(d)+72)
*_i32(a,uint32(c)+28)=u
c: *_i64(a,uint32(c)+20)=0
switch l1{case 0:goto j
default:case 2:goto k
case 3:goto l
}
h= *_i32(a,uint32(l0))
*_i32(a,uint32(h)+20)=4
E= *_i32(a,uint32(h))
m.T0[E].(func(*base.Module,int32))(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:G=m.G0
m.G0=G+32
return
e:base.Wasm_trap_unreachable()
for{}
f:l= *_i32(a,uint32(l0)+360)
n= *_i32(a,uint32(l))
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o==0{p= *_i32(a,uint32(l0)+344)
c=p
goto g
}
a:return
h: *_i32(a,uint32(c)+28)=1
goto c
i:t= *_i32(a,uint32(d)+12)
*_i32(a,uint32(c)+28)=t
goto c
k:B= *_i32(a,uint32(b)+152)
if B==0{goto m
}
d: *_i32(a,uint32(b)+12)=19122
goto b
l:y= *_i32(a,uint32(b)+152)
if y==0{goto n
}
o: *_i32(a,uint32(b)+12)=19121
goto b
j:v= *_i32(a,uint32(b)+152)
if v!=0{goto p
}
q: *_i32(a,uint32(b)+12)=19120
goto b
p:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+20)=4
w= *_i32(a,uint32(e))
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto q
n:f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+20)=4
z= *_i32(a,uint32(f))
m.T0[z].(func(*base.Module,int32))(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto o
m:g= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+20)=4
C= *_i32(a,uint32(g))
m.T0[C].(func(*base.Module,int32))(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
goto d
}
func Fn30306(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var f,g,F,h,l,i,n,o,p,q,r,s,t,u,b,c int32
var d,v,w,x,e,y,z,A,B,j,C,G,D,k,H,E int32
var I,J,K int32
f=int32(*_u8(a,uint32(l2)))
g=int32(*_u8(a,uint32(l3)))
*_i32(a,uint32(l4))=f-g
F= *_i32(a,uint32(l0)+360)
h=l5-1
if h==0{}else{if h&1==0{o=l2
p=l3
q=l4
r=h
s=f
t=g
}else{l=int32(*_u8(a,uint32(l3)+1))
i=1
n=int32(*_u8(a,uint32(l2)+1))
*_i32(a,uint32(l4)+4)=n-((l-g)>>(uint(i)%32)+f)
o=l2+i
p=l3+i
q=l4+4
r=l5-2
s=n
t=l
}
if l5==2{}else{u=2
b=o+u
c=p+u
d=q+8
v=r
w=s
x=t
for{e=1
y=int32(*_u8(a,uint32(b-e)))
z=int32(*_u8(a,uint32(c-e)))
*_i32(a,uint32(d-4))=y-(w+(z-x)>>(uint(e)%32))
A=int32(*_u8(a,uint32(b)))
B=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(d))=A-(y+(B-z)>>(uint(e)%32))
j=2
C=v-j
if C!=0{b=b+j
c=c+j
d=d+8
v=C
w=A
x=B
continue
}
break
break
}
}
}
G= *_i32(a,uint32(l0)+200)
if G==0{}else{D=F+l1<<2
k=D+52
H= *_i32(a,uint32(k))
E=H-1
*_i32(a,uint32(k))=E
if E!=0{}else{I= *_i32(a,uint32(l0)+200)
J= *_i32(a,uint32(l0)+264)
K=base.I32_div_u_s(I,J)
*_i32(a,uint32(k))=K
*_i32(a,uint32(D+12))=19163
}
}
return
}
func Fn30317(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,f,G,g,l,n,h,o,p,q,r,s,t,u,b,c int32
var d,v,w,x,i,j,y,z,A,B,C,D,H,E,k,I int32
var F,J,K,L int32
e=int32(*_i16(a,uint32(l2)))
f=int32(*_i16(a,uint32(l3)))
*_i32(a,uint32(l4))=e-f
G= *_i32(a,uint32(l0)+360)
g=l5-1
if g==0{}else{if g&1==0{o=l2
p=l3
q=l4
r=g
s=e
t=f
}else{l=int32(*_i16(a,uint32(l3)+2))
n=int32(*_i16(a,uint32(l2)+2))
*_i32(a,uint32(l4)+4)=n-((l-f)>>1+e)
h=2
o=l2+h
p=l3+h
q=l4+4
r=l5-h
s=n
t=l
}
if l5==2{}else{u=4
b=o+u
c=p+u
d=q+8
v=r
w=s
x=t
for{i=4
j=2
y=int32(*_i16(a,uint32(b-j)))
z=int32(*_i16(a,uint32(c-j)))
A=1
*_i32(a,uint32(d-i))=y-(w+(z-x)>>(uint(A)%32))
B=int32(*_i16(a,uint32(b)))
C=int32(*_i16(a,uint32(c)))
*_i32(a,uint32(d))=B-(y+(C-z)>>(uint(A)%32))
D=v-j
if D!=0{b=b+i
c=c+i
d=d+8
v=D
w=B
x=C
continue
}
break
break
}
}
}
H= *_i32(a,uint32(l0)+200)
if H==0{}else{E=G+l1<<2
k=E+52
I= *_i32(a,uint32(k))
F=I-1
*_i32(a,uint32(k))=F
if F!=0{}else{J= *_i32(a,uint32(l0)+200)
K= *_i32(a,uint32(l0)+264)
L=base.I32_div_u_s(J,K)
*_i32(a,uint32(k))=L
*_i32(a,uint32(E+12))=19174
}
}
return
}
func Fn30327(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,f,G,g,l,n,h,o,p,q,r,s,t,u,b,c int32
var d,v,w,x,i,j,y,z,A,B,C,D,H,E,k,I int32
var F,J,K,L int32
e=int32(*_u16(a,uint32(l2)))
f=int32(*_u16(a,uint32(l3)))
*_i32(a,uint32(l4))=e-f
G= *_i32(a,uint32(l0)+360)
g=l5-1
if g==0{}else{if g&1==0{o=l2
p=l3
q=l4
r=g
s=e
t=f
}else{l=int32(*_u16(a,uint32(l3)+2))
n=int32(*_u16(a,uint32(l2)+2))
*_i32(a,uint32(l4)+4)=n-((l-f)>>1+e)
h=2
o=l2+h
p=l3+h
q=l4+4
r=l5-h
s=n
t=l
}
if l5==2{}else{u=4
b=o+u
c=p+u
d=q+8
v=r
w=s
x=t
for{i=4
j=2
y=int32(*_u16(a,uint32(b-j)))
z=int32(*_u16(a,uint32(c-j)))
A=1
*_i32(a,uint32(d-i))=y-(w+(z-x)>>(uint(A)%32))
B=int32(*_u16(a,uint32(b)))
C=int32(*_u16(a,uint32(c)))
*_i32(a,uint32(d))=B-(y+(C-z)>>(uint(A)%32))
D=v-j
if D!=0{b=b+i
c=c+i
d=d+8
v=D
w=B
x=C
continue
}
break
break
}
}
}
H= *_i32(a,uint32(l0)+200)
if H==0{}else{E=G+l1<<2
k=E+52
I= *_i32(a,uint32(k))
F=I-1
*_i32(a,uint32(k))=F
if F!=0{}else{J= *_i32(a,uint32(l0)+200)
K= *_i32(a,uint32(l0)+264)
L=base.I32_div_u_s(J,K)
*_i32(a,uint32(k))=L
*_i32(a,uint32(E+12))=19185
}
}
return
}
func Fn30379(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,Y,Z,h,c,n,s,t,u,o,v,p,aa,ab,w,x int32
var y,z,A,B,C,d,e,D,E,i,ac,ad,F,ae,af,G int32
var ag,ah,H,ai,aj,I,J,K,j,ak,L,f,b,N,g,O int32
var P,k,al,Q,am,an,R,ao,ap,S,aq,ar,T,as,q,U int32
var r,V,at,W,au,X int32
l=0
Y= *_i32(a,uint32(l0)+332)
Z= *_i32(a,uint32(Y)+20)
h= *_i32(a,uint32(l0)+236)
c= *_i32(a,uint32(l0)+28)
if h<=l{goto b
}
n=0
s=l2+n
t=l3+n
u=h&3
if u==n{goto c
}
o=s
v=u
p=t
d:if c!=0{goto e
}
f:w=4
x=p+w
y=o+w
z=v-1
if z!=0{o=y
v=z
p=x
goto d
}
A=h& -4
B=y
C=x
g:if uint32(h)<4{goto b
}
d=B
e=C
D=A+4
h:E=0
i=base.B2i32(c==E)
if i==E{goto i
}
j:if i==0{goto k
}
l:if i==0{goto m
}
n:if i==0{goto o
}
p:I=16
J=4
K=D-J
if J<K{d=d+I
e=e+I
D=K
goto h
}
b:j= *_i32(a,uint32(l0)+236)
if j<=0{goto a
}
ak= *_i32(a,uint32(l1)+28)
if Z!=0{goto q
}
L=3
r:f= *_i32(a,uint32(l0)+28)
b=ak<<(uint(L)%32)-f
if b<=0{goto a
}
N=j&3
if 4<=uint32(j){goto s
}
U=l
t:r=l3+U<<2
V=N
u:if b!=0{goto v
}
w:X=V-1
if X!=0{r=r+4
V=X
goto u
}
a:return
c:A=h
B=s
C=t
goto g
e:aa= *_i32(a,uint32(p))
ab= *_i32(a,uint32(o))
base.MemoryCopy(m,aa,ab,c)
goto f
i:ac= *_i32(a,uint32(e))
ad= *_i32(a,uint32(d))
base.MemoryCopy(m,ac,ad,c)
goto j
k:F=4
ae= *_i32(a,uint32(e+F))
af= *_i32(a,uint32(d+F))
base.MemoryCopy(m,ae,af,c)
goto l
m:G=8
ag= *_i32(a,uint32(e+G))
ah= *_i32(a,uint32(d+G))
base.MemoryCopy(m,ag,ah,c)
goto n
o:H=12
ai= *_i32(a,uint32(e+H))
aj= *_i32(a,uint32(d+H))
base.MemoryCopy(m,ai,aj,c)
goto p
q:L=0
goto r
s:g=l3
O=l
x:P=0
k=base.B2i32(b==P)
if k==P{goto y
}
z:if k==0{goto A
}
B:if k==0{goto C
}
D:if k==0{goto E
}
F:q=O+4
if j&2147483644!=q{g=g+16
O=q
goto x
}
if N==0{goto a
}
U=q
goto t
y:al= *_i32(a,uint32(g))
Q=al+f
am=int32(*_u8(a,uint32(Q-1)))
base.MemoryFill(m,Q,am,b)
goto z
A:an= *_i32(a,uint32(g+4))
R=an+f
ao=int32(*_u8(a,uint32(R-1)))
base.MemoryFill(m,R,ao,b)
goto B
C:ap= *_i32(a,uint32(g+8))
S=ap+f
aq=int32(*_u8(a,uint32(S-1)))
base.MemoryFill(m,S,aq,b)
goto D
E:ar= *_i32(a,uint32(g+12))
T=ar+f
as=int32(*_u8(a,uint32(T-1)))
base.MemoryFill(m,T,as,b)
goto F
v:at= *_i32(a,uint32(r))
W=at+f
au=int32(*_u8(a,uint32(W-1)))
base.MemoryFill(m,W,au,b)
goto w
}
func Fn30819(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,f,j,b,x,k,y,l,z,n,c,A,o,d int32
var g,p,B,q,C,h,D,E,r,e,s,t,F,i,G int32
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
m.G0=w-32
f= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l0)+20)
if j!=0{goto f
}
n=85
c= *_i32(a,uint32(l0)+8)
if uint32(f)<=uint32(c){d=n
goto a
}
if uint32(f-c)<uint32(l1){d=n
goto a
}
*_i32(a,uint32(l0)+8)=l1+c
A= *_i32(a,uint32(l0))
o=A+c
*_i32(a,uint32(l0)+32)=o
*_i32(a,uint32(l0)+36)=l1+o
d=0
a:i=d
c:G=m.G0
m.G0=G+32
return i
e:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l0))=g
B= *_i32(a,uint32(l0)+8)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,B,g,l1)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
h= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(q){goto g
}
if h!=0{goto h
}
i:r=0
*_i32(a,uint32(l0))=r
e=r
s=85
j: *_i32(a,uint32(l0)+32)=e
if e!=0{goto k
}
t=0
l: *_i32(a,uint32(l0)+36)=t
F= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=F+q
i=s
goto c
m:g=0
p=j
goto d
f:if uint32(f)<uint32(l1){d=85
goto a
}
b= *_i32(a,uint32(l0)+28)
if 0<l1{goto n
}
if l1==0{goto m
}
l=6
o: *_i32(a,uint32(l0))=0
i=l
goto c
p:z= *_i32(a,uint32(l0)+20)
g=k
p=z
goto d
n:x= *_i32(a,uint32(b)+4)
k=m.T0[x].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if k!=0{goto p
}
l=64
goto o
b:return 0
g:e=h
s=0
goto j
h:D= *_i32(a,uint32(b)+8)
m.T0[D].(func(*base.Module,int32,int32))(m,b,h)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto i
k:t=l1+e
goto l
}
func Fn30901(m*base.Module,l0 int32){a:=m.M
var g,l,h,n,u,d,v,w,e,i,x,j,y,o,f,z int32
var A,k,p,q,r,s,t,b,c int32
g=128
l=16
h= *_i32(a,uint32(l0)+380)
if h==0{b=g
c=l
goto a
}
n= *_i32(a,uint32(l0)+372)
if n==0{b=g
c=l
goto a
}
u=int32(*_u8(a,uint32(l0)+328))
d=h
c:v=int32(*_u8(a,uint32(d+12)))
if u!=v{goto b
}
w=int32(*_u8(a,uint32(d+16)))
if w==0{goto b
}
e=16
i= *_i32(a,uint32(l0)+392)
x= *_i32(a,uint32(l0)+396)
if x<=i{goto d
}
j=1
*_i32(a,uint32(l0)+392)=i+j
y= *_i32(a,uint32(l0)+400)
o=4
f=y+i<<(uint(o)%32)
z= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(f))=z
*_i32(a,uint32(f)+12)=d
*_i32(a,uint32(f)+8)=j
A= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(f)+4)=A+j
k= *_i32(a,uint32(d))
if uint32(k-o)<4294967293{goto e
}
p=l0+400+k<<3
q= *_i32(a,uint32(p))
if q==0{goto f
}
r= *_i32(a,uint32(d+4))
s= *_i32(a,uint32(p)+4)
if s<r{goto g
}
*_i32(a,uint32(l0)+324)=s
*_i32(a,uint32(l0)+316)=q
*_i32(a,uint32(l0)+332)=0
*_i32(a,uint32(l0)+320)=r
b=k
c=312
a: *_i32(a,uint32(l0+c))=b
return
h:b=g
c=16
goto a
b:t=d+20
if uint32(t)<uint32(h+n*20){d=t
goto c
}
goto h
d:b=130
c=e
goto a
e:b=132
c=e
goto a
f:b=138
c=e
goto a
g:b=131
c=e
goto a
}
func Fn30947(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,c,D,i,E,F,G,H,j,I,k,l,n,J,K,L int32
var o,N,O,p,P,Q,R,q,b,S,d,e,g,T,h,r int32
var U int32
var s,t,V,u,v,w,x,W,y,z,f,A,B,X int64
C=m.G0
c=C-16
m.G0=c
D= *_i32(a,uint32(l0)+308)
if D!=3{goto a
}
i= *_i32(a,uint32(l0)+348)
E= *_i32(a,uint32(l0)+340)
if i==E{goto a
}
F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(l0)+344)
H= *_i32(a,uint32(l0)+336)
j=Fn30786(m,F,4,G,H,i,c+12)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
*_i32(a,uint32(l0)+348)=j
k= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+16)=k
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l0)+344)=l
n=l<<2
if n!=0{goto d
}
e:K= *_i32(a,uint32(l0)+348)
*_i32(a,uint32(l0)+340)=K
a:L= *_i32(a,uint32(l0)+16)
if L==0{goto f
}
g:m.G0=c+16
return
c:return
d:J= *_i32(a,uint32(l0)+340)
base.MemoryCopy(m,j,J,n)
goto e
f:o=l1<<2
N= *_i32(a,uint32(l0)+340)
O= *_i32(a,uint32(o+N))
p= *_i32(a,uint32(l0)+220)
if p==0{goto h
}
e=p
i:g=0
z=base.I64_extend_i32_s(e)
T=base.B2i32(e<g)
if e<g{goto j
}
f=z
k:if f==0{goto l
}
A=base.I64_extend_i32_s(l2)
if l2<0{goto m
}
B=A
n:X=base.I64_div_u_s(B<<16+int64(uint64(f)>>1),f)
h=base.I32_wrap_i64(X)
o:if base.B2i32(l2<0)^T!=0{goto p
}
r=h
q:U= *_i32(a,uint32(l0)+340)
*_i32(a,uint32(U+o))=r+O
goto g
h:s=int64(*_i16(a,uint32(l0)+250))
if s==0{goto r
}
t=int64(*_i16(a,uint32(l0)+248))
if t==0{goto s
}
V=int64(*_i32(a,uint32(l0)+212))
u=V*t
v=63
w= -8192
x=14
W=int64(*_i32(a,uint32(l0)+216))
y=W*s
R=m.G0
q=16
b=R-q
m.G0=b
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(y+y>>(uint(v)%64)-w)>>(uint(x)%64)))
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(int64(uint64(u+u>>(uint(v)%64)-w)>>(uint(x)%64)))
S=Fn30833(m,b+8)
a=m.M
m.G0=b+q
d=S
b: *_i32(a,uint32(l0)+220)=d
e=d
goto i
r:P= *_i32(a,uint32(l0)+212)
d=P
goto b
s:Q= *_i32(a,uint32(l0)+216)
d=Q
goto b
j:f=0-z
goto k
l:h=2147483647
goto o
m:B=0-A
goto n
p:r=g-h
goto q
}
func Fn31356(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var N,O,g,e,a,P,o,Q,h,p,q,i,r,R,s,t int32
var f,u,v,w,j,c,k,S,x,T,y,z,l,n,A,B int32
var U,C,D,E,d,F,G,H,I,V,W,J,K,L int32
_,_,_,_=P,Q,S,T
N= *(*int32)(unsafe.Add(b,uint32(l1)+36))
O= *(*int32)(unsafe.Add(b,uint32(N)))
g=l0
a:e=g+1
a=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if a==32{g=e
goto a
}
if base.I32_extend8_s(a)<0{goto b
}
f=e
u=a
c:v=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
if v&223!=0{goto d
}
I=f
e:V=Fn30765(m,O,u)
b=m.M
W=m.ExcPending
if W!=0{goto f
}
J=I
K=1
L=V
g: *(*int32)(unsafe.Add(b,uint32(l3)))=K
*(*int32)(unsafe.Add(b,uint32(l2)))=L
return J
b:P=base.B2i32(uint32(a)<240)
if uint32(a)<240{goto h
}
o=3
i:Q=base.B2i32(uint32(a)<224)
if uint32(a)<224{goto j
}
h=o
k:if uint32(a)<240{goto l
}
p=7
m:if uint32(a)<224{goto n
}
q=p
o:i=0
r=q&a
p:R=int32(*(*uint8)(unsafe.Add(b,uint32(e+i))))
s=R&63|r<<6
t=i+1
if h!=t{i=t
r=s
goto p
}
f=e+h
u=s
goto c
h:o=2
goto i
j:h=1
goto k
l:p=15
goto m
n:q=31
goto o
d:w=f
j=v
q:c=j&255
k=w+1
if base.I32_extend8_s(j)<0{goto r
}
d=k
F=c
s:G=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
if G&223!=0{w=d
j=G
goto q
}
H=0
if F!=0{J=d
K=H
L=H
goto g
}
I=d
goto e
r:S=base.B2i32(uint32(c)<240)
if uint32(c)<240{goto t
}
x=7
u:T=base.B2i32(uint32(c)<224)
if uint32(c)<224{goto v
}
y=x
w:if uint32(c)<240{goto x
}
z=3
y:if uint32(c)<224{goto z
}
l=z
A:n=k
A=y&c
B=l
B:U=int32(*(*uint8)(unsafe.Add(b,uint32(n))))
C=U&63|A<<6
D=1
E=B-D
if E!=0{n=n+D
A=C
B=E
goto B
}
d=k+l
F=C
goto s
t:x=15
goto u
v:y=31
goto w
x:z=2
goto y
z:l=1
goto A
f:return 0
}
func Fn31488(m*base.Module,l0 int32)int32{a:=m.M
var r,s,t,h,f,u,b,i,v,j,w,x,k,g,y,l int32
var n,c,z,e,A,o,B,p,C,q,D,E,d,F int32
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
m.G0=t-32
*_i32(a,uint32(l0)+28)=4096
h=l0+4168
*_i32(a,uint32(l0)+24)=h
*_i32(a,uint32(l0)+uint32(_consts[150]))=h
f=l0+72
e:u= *_i32(a,uint32(l0)+16)
if u==0{goto f
}
g:o=Fn15008(m,l0+12,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if o!=0{goto h
}
E= *_i32(a,uint32(l0)+28)
if E!=0{goto e
}
d=0
a:F=m.G0
m.G0=F+32
return d
d:base.Wasm_trap_unreachable()
for{}
f:b= *_i32(a,uint32(l0))
i= *_i32(a,uint32(b)+20)
if i!=0{goto i
}
k= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(b)+8)
if k==g{goto j
}
l=4096
n=k-g
if uint32(l)<=uint32(n){goto k
}
c=n
l:if c==0{e=c
goto c
}
z= *_i32(a,uint32(b))
base.MemoryCopy(m,f,z+g,c)
e=c
c: *_i32(a,uint32(l0)+16)=e
*_i32(a,uint32(l0)+12)=f
A= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=A+e
goto g
i:v= *_i32(a,uint32(b)+8)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,v,f,4096)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if j!=0{e=j
goto c
}
x= *_i32(a,uint32(l0)+uint32(_consts[150]))
*_i32(a,uint32(l0)+uint32(_consts[151]))=x
d=85
goto a
b:return 0
j:y= *_i32(a,uint32(l0)+uint32(_consts[150]))
*_i32(a,uint32(l0)+uint32(_consts[151]))=y
d=85
goto a
k:c=l
goto l
h:if o!=1{D= *_i32(a,uint32(l0)+uint32(_consts[150]))
*_i32(a,uint32(l0)+uint32(_consts[151]))=D
d=85
goto a
}
p= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+uint32(_consts[151]))=p
C= *_i32(a,uint32(l0)+uint32(_consts[150]))
if p==C{goto m
}
q=0
n:d=q
goto a
m:q=85
goto n
}
func Fn31503(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var h,f,b,c,j,o,p,g,q,i,r,k,l,d,a,n int32
h= *(*int32)(unsafe.Add(e,uint32(l0)))
if uint32(h)<uint32(l1){goto b
}
n=h
c: *(*int32)(unsafe.Add(e,uint32(l0)))=n
return 3
b:f=h
b=0
d:c=f+1
j=int32(*(*uint8)(unsafe.Add(e,uint32(f))))
switch j-40{case 0:goto e
case 1:goto f
default:}
if j!=92{d=b
a=c
goto a
}
if l1==c{goto g
}
o=int32(*(*uint8)(unsafe.Add(e,uint32(c))))
switch o-40{case 0,1,52,58,62,70,74,76:goto h
default:}
if uint32(l1)<=uint32(c){d=b
a=c
goto a
}
p=int32(*(*uint8)(unsafe.Add(e,uint32(c))))
if p&248!=48{d=b
a=c
goto a
}
g=f+2
if uint32(l1)<=uint32(g){goto i
}
q=int32(*(*uint8)(unsafe.Add(e,uint32(g))))
if q&248!=48{d=b
a=g
goto a
}
i=f+3
if uint32(l1)<=uint32(i){goto j
}
r=int32(*(*uint8)(unsafe.Add(e,uint32(f)+3)))
if r&248==48{goto k
}
k=i
l:d=b
a=k
a:if uint32(a)<uint32(l1){f=a
b=d
goto d
}
n=a
goto c
h:d=b
a=f+2
goto a
f:l=b-1
if l!=0{d=l
a=c
goto a
}
*(*int32)(unsafe.Add(e,uint32(l0)))=c
return 0
e:d=b+1
a=c
goto a
g: *(*int32)(unsafe.Add(e,uint32(l0)))=c
return 3
i:d=b
a=g
goto a
j:d=b
a=i
goto a
k:k=f+4
goto l
}
func Fn31894(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var X,Y,Z,b,aa,ab,ac,ad,g,D,ae,E,h,F,u,af int32
var ag,o,ah,G,v,ai,aj,i,p,H,w,I,ak,J,al,am int32
var K,L,N,an,j,x,ao,ap,O,aq,ar,as,at,au,av,aw int32
var c,d,ax,q,ay,az,aA,aB,aC,f,r,P,aD,aE,aF,aG int32
var aH,Q,k,e,y,aI,R,l,S,z,aJ,aK,s,aL,A,aM int32
var aN,n,t,T,B,U,aO,V,aP,aQ,W,C int32
_=aF
X=m.G0
Y=m.G4
if X-Y<65536{goto k
}
Z=m.G0
b=Z-112
m.G0=b
*_i32(a,uint32(b)+100)=l1
aa= *_i32(a,uint32(l2))
ab= *_i32(a,uint32(aa)+44)
m.T0[ab].(func(*base.Module,int32,int32,int32))(m,b+76,l2,l4)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l4))
if 0<ad{goto b
}
g=b+76
D=0
ae= *_i32(a,uint32(g)+16)
if ae<=D{L=D
goto l
}
E= *_i32(a,uint32(g))
if E!=0{goto m
}
o= *_i32(a,uint32(l2)+4)
ah= *_i32(a,uint32(g)+4)
G=0
v= *_i32(a,uint32(ah+G))
if G<=v{goto n
}
aj= *_i32(a,uint32(o)+12)
i=o
p=aj+v&2147483647
c: *_i32(a,uint32(b+100))=p
H= *_i32(a,uint32(g)+8)
if H!=0{goto o
}
al= *_i32(a,uint32(g)+12)
am= *_i32(a,uint32(al+0))
K=am
p: *_i32(a,uint32(l2)+12)=K
L=1
l:if L==0{goto b
}
N=0
q:an= *_i32(a,uint32(b)+100)
j=0
x=25838224
r:if int32(1)<<(uint(j)%32)&134030132!=0{goto g
}
ao= *_i32(a,uint32(x))
ap=Fn37990(m,an,ao)
a=m.M
if ap!=0{goto g
}
O=j+(l0+8)
aq=int32(*_u8(a,uint32(O)))
if aq!=0{goto d
}
ar=1
*_u8(a,uint32(O))=uint8(ar)
as= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+108)=0
at= *_i32(a,uint32(l2))
au= *_i32(a,uint32(at)+16)
av=m.T0[au].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+108,l4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+104)=av
c=b+12
d= *_i32(a,uint32(b)+108)
ax=8
*_u16(a,uint32(c)+4)=uint16(ax)
*_i32(a,uint32(c))=26254004
q= *_i32(a,uint32(b+104))
if q==0{goto s
}
if d< -1{goto e
}
if 0&base.B2i32(d== -1)!=0{goto e
}
if d== -1{goto t
}
az=int32(*_u16(a,uint32(q+d<<1)))
if az!=0{goto e
}
f=d
r=8
h:if f<=1023{goto u
}
*_i32(a,uint32(c)+8)=f
P=r| -32
v: *_i32(a,uint32(c)+16)=q
*_u16(a,uint32(c)+4)=uint16(P)
*_i32(a,uint32(c)+12)=f+1
i:aD= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+8)=aD
Fn31895(m,as,j,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=Fn35521(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l4))
if aH<=0{goto d
}
b:m.G0=b+112
return
k:base.Wasm_trap_unreachable()
for{}
a:return
m:h= *_i32(a,uint32(l2)+4)
F= *_i32(a,uint32(h)+20)
u=int32(*_u16(a,uint32(E+0)))
if!(u<F){ag= *_i32(a,uint32(h)+12)
i=h
p=ag+u-F
goto c
}
af= *_i32(a,uint32(h)+4)
i=h
p=af+u
goto c
n:ai= *_i32(a,uint32(o)+4)
i=o
p=ai+v
goto c
o:w=int32(*_u16(a,uint32(H+0)))
I= *_i32(a,uint32(i)+32)
if I<=w{goto w
}
J=w
x:K=J|1610612736
goto p
w:ak= *_i32(a,uint32(i)+28)
J=ak+(w-I)
goto x
y:k=b+76
e=N+1
y=0
if e<y{C=y
goto j
}
aI= *_i32(a,uint32(k)+16)
if aI<=e{C=y
goto j
}
R= *_i32(a,uint32(k))
if R!=0{goto z
}
s= *_i32(a,uint32(l2)+4)
aL= *_i32(a,uint32(k)+4)
A= *_i32(a,uint32(aL+e<<2))
if 0<=A{goto A
}
aN= *_i32(a,uint32(s)+12)
n=s
t=aN+A&2147483647
f: *_i32(a,uint32(b+100))=t
T= *_i32(a,uint32(k)+8)
if T!=0{goto B
}
aP= *_i32(a,uint32(k)+12)
aQ= *_i32(a,uint32(aP+e<<2))
W=aQ
C: *_i32(a,uint32(l2)+12)=W
C=1
j:if C!=0{N=e
goto q
}
goto b
d:goto y
g:Q=j+1
if Q!=29{j=Q
x=x+4
goto r
}
goto d
s:ay=2
*_u16(a,uint32(c)+4)=uint16(ay)
goto i
t:if d!= -1{f=d
r=8
goto h
}
aB=Fn35766(m,q)
a=m.M
aC=int32(*_u16(a,uint32(c)+4))
f=aB
r=aC
goto h
e:aA=1
*_u16(a,uint32(c)+4)=uint16(aA)
*_i64(a,uint32(c)+12)=0
goto i
u:P=r&31|f<<5
goto v
z:l= *_i32(a,uint32(l2)+4)
S= *_i32(a,uint32(l)+20)
z=int32(*_u16(a,uint32(R+e<<1)))
if!(z<S){aK= *_i32(a,uint32(l)+12)
n=l
t=aK+z-S
goto f
}
aJ= *_i32(a,uint32(l)+4)
n=l
t=aJ+z
goto f
A:aM= *_i32(a,uint32(s)+4)
n=s
t=aM+A
goto f
B:B=int32(*_u16(a,uint32(T+e<<1)))
U= *_i32(a,uint32(n)+32)
if U<=B{goto D
}
V=B
E:W=V|1610612736
goto C
D:aO= *_i32(a,uint32(n)+28)
V=aO+(B-U)
goto E
}
func Fn31932(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,b,r,k,s,t,u,v,w,i,c,j,h,x,l,y int32
var z,A,B,n,C,D,E,d,e,o,f,F,p,G,H,I int32
var J,K int32
var g int64
_,_,_=w,H,J
q=m.G0
b=q-384
m.G0=b
r= *_i32(a,uint32(l4))
if 0<r{goto c
}
k= *_i32(a,uint32(l0)+112)
if k==0{goto e
}
t= *_i32(a,uint32(l3)+4)
if t!= -1{goto d
}
if 4294967294<uint64(l1+2147483647){goto d
}
u=int32(*_u8(a,uint32(k)+uint32(_consts[152])))
if u&1==0{goto d
}
Fn31925(m,l0,base.I32_wrap_i64(l1),base.I32_wrap_i64(int64(uint64(l1)>>63)),l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:m.G0=b+384
return l2
e: *_i32(a,uint32(l4))=7
Fn35503(m,l2)
a=m.M
s=m.ExcPending
if s==0{goto c
}
a:return 0
d: *_i32(a,uint32(b))=25842336
w=Fn32068(m,b+4)
a=m.M
i=0
*_i32(a,uint32(b)+280)=i
*_u8(a,uint32(b)+148)=uint8(i)
*_i32(a,uint32(b)+144)=8
*_i32(a,uint32(b)+140)=b+152
*_u8(a,uint32(b)+136)=uint8(i)
*_i32(a,uint32(b))=25858020
c=b+288
g=0
*_i64(a,uint32(c)+8)=g
j=0
*_u8(a,uint32(c)+4)=uint8(j)
*_u16(a,uint32(c)+16)=uint16(j)
*_i64(a,uint32(c)+24)=g
*_i64(a,uint32(c)+32)=g
*_i64(a,uint32(c)+40)=g
*_i64(a,uint32(c)+48)=g
*_u16(a,uint32(c)+56)=uint16(j)
*_i32(a,uint32(c))=25855028
h=b+352
x=17
*_u8(a,uint32(h)+10)=uint8(x)
l=0
*_u16(a,uint32(h)+8)=uint16(l)
*_i32(a,uint32(h)+4)=l
*_i32(a,uint32(h))=25849780
*_i32(a,uint32(b)+364)=9844351
Fn32409(m,c,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+112)
Fn32450(m,z+752,b,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l4))
if 0<B{goto b
}
n=int32(*_i16(a,uint32(l2)+4))
C= *_i32(a,uint32(l2)+8)
*_i64(a,uint32(l3)+8)=0
D=Fn32094(m,b,l3,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if n<0{goto f
}
d=n>>5
g:if d==0{goto b
}
if D==0{goto b
}
e=b+368
o=0
*_u16(a,uint32(e)+12)=uint16(o)
*_i32(a,uint32(e)+8)=l3
*_i32(a,uint32(e))=25842484
*_i32(a,uint32(e)+4)=o
if d==0{goto b
}
f= *_i32(a,uint32(e)+8)
F= *_i32(a,uint32(f)+4)
if F== -1{goto b
}
p= *_i32(a,uint32(f)+8)
if p== -1{goto b
}
*_i32(a,uint32(f)+8)=d+p
G= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=G+d
b: *_i32(a,uint32(b)+372)=l2
*_i32(a,uint32(b)+368)=26254056
H=Fn32091(m,b,b+368,l4)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn32623(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
f:d=C
goto g
}
func Fn32105(m*base.Module,l0 int32)int32{a:=m.M
var p,q,r,d,e,j,b,c,s,f,h,t,k,u,l,v int32
var w,x,y,z,A,n,B,g,i,C,D,E,o,F int32
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
*_i32(a,uint32(l0))=25842512
d= *_i32(a,uint32(l0)+8)
if d!=0{goto g
}
h:F=m.G0
m.G0=F+32
return l0
f:base.Wasm_trap_unreachable()
for{}
g:e=l0+16
j= *_i32(a,uint32(e))
b= *_i32(a,uint32(l0)+12)
if b==0{goto a
}
if 0<j{goto a
}
c= *_i32(a,uint32(b)+4)
if c==0{goto i
}
if c&3==0{goto j
}
*_i32(a,uint32(e))=1
k:v= *_i32(a,uint32(b))
w= *_i32(a,uint32(v)+4)
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
l:goto h
c:goto l
d:i= *_i32(a,uint32(d)+4)
if i!=0{goto m
}
n: *_i32(a,uint32(d)+4)=g
if g!=0{goto o
}
o= -1
p: *_i32(a,uint32(d)+8)=o
goto c
i:y= *_i32(a,uint32(b))
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
n=0
B= *_i32(a,uint32(e))
if n<B{goto c
}
g=n
goto d
e:if b==0{goto c
}
goto k
a:if j<=0{g=b
goto d
}
goto e
q:f=s+12
h=2
r:if h+1<c{goto s
}
k=0
t:u= *_i32(a,uint32(f-4))
if u<k{goto u
}
*_i32(a,uint32(e))=1
goto e
j:if c<3{g=b
goto d
}
s= *_i32(a,uint32(b)+16)
goto q
s:t= *_i32(a,uint32(f))
k=t
goto t
u:l=h+4
if c<=l{goto a
}
f=f+16
h=l
goto r
b:return 0
m:C= *_i32(a,uint32(i))
D= *_i32(a,uint32(C)+4)
m.T0[D].(func(*base.Module,int32))(m,i)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto n
o:o=0
goto p
}
func Fn32537(m*base.Module,l0 int32)int32{a:=m.M
var x,y,z,b,j,k,l,c,A,B,C,D,E,F,n,o int32
var d,p,q,G,e,H,I,J,K,f,r,L,N,O,s,t int32
var g,u,v,P,h,Q,R,S,T,i,w,U,V,W,X int32
x=m.G0
y=m.G4
if x-y<65536{goto c
}
z=m.G0
m.G0=z-32
*_i32(a,uint32(l0))=25856720
b= *_i32(a,uint32(l0)+144)
if b!=0{goto d
}
e:D=int32(*_u8(a,uint32(l0)+108))
if D!=0{goto f
}
g:n= *_i32(a,uint32(l0)+52)
if 0<n{goto h
}
i:L=int32(*_u8(a,uint32(l0)+64))
if L!=0{goto j
}
k:s= *_i32(a,uint32(l0)+4)
if 0<s{goto l
}
m:U=int32(*_u8(a,uint32(l0)+16))
if U!=0{goto n
}
b:X=m.G0
m.G0=X+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:j=b-4
k= *_i32(a,uint32(j))
if k!=0{goto o
}
p:Fn33742(m,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto e
o:l=12
c=k*l+b-l
q:A=Fn32298(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b!=A{c=c-12
goto q
}
goto p
a:return 0
f:E= *_i32(a,uint32(l0)+100)
Fn34280(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto g
h:o=0
d=o
p=o
q=n
r:G= *_i32(a,uint32(l0)+56)
e= *_i32(a,uint32(G+d))
if e!=0{goto s
}
f=q
t:r=p+1
if r<f{d=d+4
p=r
q=f
goto r
}
goto i
s:H= *_i32(a,uint32(e))
I= *_i32(a,uint32(H)+4)
m.T0[I].(func(*base.Module,int32))(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0)+52)
f=K
goto t
j:N= *_i32(a,uint32(l0)+56)
Fn34280(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto k
l:t=0
g=t
u=t
v=s
u:P= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(P+g))
if h!=0{goto v
}
i=v
w:w=u+1
if w<i{g=g+4
u=w
v=i
goto u
}
goto m
v:Q= *_i32(a,uint32(h))
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32))(m,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0)+4)
i=T
goto w
n:V= *_i32(a,uint32(l0)+8)
Fn34280(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
goto b
}
func Fn32540(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var o,p,q,b,r,s,t,u,v,w,x,f,y,z,A,B int32
var C,D,i,j,E,F,G,H,I,J,K,L,N,O,P,Q int32
var R,k,c,d,g,S,T,U,V,W,e,h,l,X,Y,Z int32
var aa,ab,ac int32
var n int64
_,_=Z,ab
o=m.G0
p=m.G4
if o-p<65536{goto j
}
q=m.G0
b=q-128
m.G0=b
r=int32(*_u8(a,uint32(l1)))
switch r-100{case 0:goto k
default:case 3:goto l
case 12:goto m
}
b:x=Fn33535(m,l1,l4)
a=m.M
f=x
c:y= *_i32(a,uint32(l4))
if 0<y{goto d
}
z= *_i32(a,uint32(l0)+12)
A=int32(*_u8(a,uint32(z+f<<6)+4))
if A&1==0{goto d
}
B= *_i32(a,uint32(l2))
C= *_i32(a,uint32(B)+44)
m.T0[C].(func(*base.Module,int32,int32,int32))(m,b+96,l2,l4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=0
*_i32(a,uint32(b)+88)=i
n=0
*_i64(a,uint32(b)+80)=n
*_i64(a,uint32(b)+72)=n
j= *_i32(a,uint32(l0)+4)
E=int32(*_u8(a,uint32(j)))
if E==i{goto f
}
F=Fn32541(m,l0,b+96,j,b+72,l2,l4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto g
}
H= *_i32(a,uint32(l0)+4)
I=Fn37990(m,H,8655939)
a=m.M
if I==0{goto f
}
J=Fn32541(m,l0,b+96,8655939,b+72,l2,l4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto g
}
f:L=Fn32541(m,l0,b+96,9155648,b+72,l2,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto d
}
g: *_i32(a,uint32(b)+124)=0
O= *_i32(a,uint32(l2))
P= *_i32(a,uint32(O)+16)
Q=m.T0[P].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+124,l4)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+120)=Q
k=8
c=b+k
d= *_i32(a,uint32(b)+124)
*_u16(a,uint32(c)+4)=uint16(k)
*_i32(a,uint32(c))=26254004
g= *_i32(a,uint32(b+120))
if g==0{goto n
}
if d< -1{goto e
}
if 0&base.B2i32(d== -1)!=0{goto e
}
if d== -1{goto o
}
T=int32(*_u16(a,uint32(g+d<<1)))
if T!=0{goto e
}
e=d
h=8
h:if e<=1023{goto p
}
*_i32(a,uint32(c)+8)=e
l=h| -32
q: *_i32(a,uint32(c)+16)=g
*_u16(a,uint32(c)+4)=uint16(l)
*_i32(a,uint32(c)+12)=e+1
i:X= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+4)=X
Y= *_i32(a,uint32(l0)+12)
Z=Fn35529(m,Y+f<<6,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn35521(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d:m.G0=b+128
return
j:base.Wasm_trap_unreachable()
for{}
m:u=int32(*_u8(a,uint32(l1)+1))
if u!=101{goto b
}
v=int32(*_u8(a,uint32(l1)+2))
if v!=114{goto b
}
w=int32(*_u8(a,uint32(l1)+3))
if w!=0{goto b
}
f=9
goto c
l:t=Fn37990(m,l1+1,8676787)
a=m.M
if t!=0{goto b
}
f=10
goto c
k:s=Fn37990(m,l1+1,8781194)
a=m.M
if s!=0{goto b
}
f=8
goto c
a:return
n:S=2
*_u16(a,uint32(c)+4)=uint16(S)
goto i
o:if d!= -1{e=d
h=8
goto h
}
V=Fn35766(m,g)
a=m.M
W=int32(*_u16(a,uint32(c)+4))
e=V
h=W
goto h
e:U=1
*_u16(a,uint32(c)+4)=uint16(U)
*_i64(a,uint32(c)+12)=0
goto i
p:l=h&31|e<<5
goto q
}
func Fn32649(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A int32
var B,C int64
_,_,_,_,_=e,h,k,o,z
c=m.G0
b=c-32
m.G0=b
*_i32(a,uint32(b)+20)=0
switch l2+10{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
case 9:goto l
default:}
base.Wasm_trap_unreachable()
for{}
a:m.G0=b+32
return
l:y= *_i32(a,uint32(l1)+32)
z=Fn35514(m,l0,y+388)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
c:w=2
*_u16(a,uint32(l0)+4)=uint16(w)
*_i32(a,uint32(l0))=26254004
*_i32(a,uint32(b)+28)=1
*_i32(a,uint32(b)+24)=25858540
C= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=C
Fn35561(m,l0,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto a
d:u=2
*_u16(a,uint32(l0)+4)=uint16(u)
*_i32(a,uint32(l0))=26254004
*_i32(a,uint32(b)+28)=1
*_i32(a,uint32(b)+24)=25858540
B= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b))=B
Fn35561(m,l0,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
e:s= *_i32(a,uint32(l1)+256)
Fn32545(m,l0,l1+40,s,b+20)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
f:Fn32544(m,l0,l1+40)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
g:Fn32650(m,l0,l1,b+20)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
goto a
h:n= *_i32(a,uint32(l1)+32)
o=Fn35514(m,l0,n+772)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
i:j= *_i32(a,uint32(l1)+32)
k=Fn35514(m,l0,j+196)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
j:g= *_i32(a,uint32(l1)+32)
h=Fn35514(m,l0,g+1796)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
goto a
k:d= *_i32(a,uint32(l1)+32)
e=Fn35514(m,l0,d+452)
a=m.M
f=m.ExcPending
if f==0{goto a
}
b:return
}
func Fn32959(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,i,b,c,j,k,e,l,n,o,f,g,p,q,r,s int32
var t,u,v,h,w,x,y,z,A,B,C,D,E,F,G,H int32
_,_,_=l,p,x
d=0
i=m.G0
b=i-80
m.G0=b
*_i32(a,uint32(l0)+48)=d
*_u8(a,uint32(l0)+8)=uint8(d)
*_i32(a,uint32(l0)+4)=3
*_i32(a,uint32(l0))=l0+12
c=Fn35679(m,d,8596689,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l2))
if 0<k{goto b
}
e=0
*_i32(a,uint32(b)+76)=e
*_i32(a,uint32(b)+28)=40
*_u16(a,uint32(b)+32)=uint16(e)
*_i32(a,uint32(b)+24)=b+33
l=Fn34270(m,b+24,9437115,-1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u8(a,uint32(l1)+4))
switch o{case 0:f=9844351
goto d
case 1:goto g
case 2:goto h
default:}
base.Wasm_trap_unreachable()
for{}
a:return
b:if c!=0{goto i
}
e:m.G0=b+80
return
f:p=Fn34270(m,b+24,g,-1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l2))
if 0<r{goto c
}
*_i32(a,uint32(b)+16)=0
s= *_i32(a,uint32(b)+24)
t=Fn35659(m,c,s,b+20,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(b)+16)
if 0<v{goto c
}
h=0
*_i32(a,uint32(b)+76)=h
w= *_i32(a,uint32(b)+24)
*_u8(a,uint32(w))=uint8(h)
x=Fn34270(m,b+24,9437108,-1,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+20)
Fn34277(m,b+24,t,z,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l2))
if 0<B{goto c
}
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=25867492
C= *_i32(a,uint32(b)+24)
Fn35664(m,c,C,b+8,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:E=int32(*_u8(a,uint32(b)+32))
if E==0{goto b
}
F= *_i32(a,uint32(b)+24)
Fn34280(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
d:g=f
goto f
g:f=l1+5
goto d
h:g=l1+5
goto f
i:Fn35641(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto e
goto e
}
func Fn33119(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var N,u,b,O,k,P,Q,v,c,g,w,R,S,T,U,l int32
var V,x,h,i,y,W,n,j,o,z,A,B,d,X,C,Y int32
var p,q,D,E,r,F,s,G,H,I,J,K,e,t,L,f int32
var Z,aa,ab,ac,ad int32
var ae int64
N=m.G0
u=32
b=N-u
m.G0=b
*_i32(a,uint32(l0)+104)=u
O=2
*_u16(a,uint32(l0)+8)=uint16(O)
*_i32(a,uint32(l0)+100)=l0+68
*_i32(a,uint32(l0)+4)=26254004
*_i32(a,uint32(l0))=26274720
*_i32(a,uint32(l0)+108)=0
*_i32(a,uint32(l0))=25874520
k=Fn35870(m,l0+112,l2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l2))
if 0<Q{goto c
}
*_i32(a,uint32(k)+16)=20621
if l1!=0{goto f
}
g:f=Fn34278(m,64)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if f!=0{goto h
}
ac= *_i32(a,uint32(l2))
if 0<ac{goto d
}
*_i32(a,uint32(l2))=7
d:Fn35879(m,k,f,l2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c:m.G0=b+32
return l0
a:return 0
f:v=1
c=l1
i:g=c+4
w=Fn35520(m,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if w!=0{goto e
}
S= *_i32(a,uint32(l2))
if 0<S{goto e
}
*_i32(a,uint32(l2))=7
e:Fn35879(m,k,w,l2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l2))
if 0<U{goto c
}
l=0
V= *_i32(a,uint32(c)+12)
x=int32(*_i16(a,uint32(c)+8))
if x<l{goto j
}
h=x>>5
k:i=5
y=int32(*_u16(a,uint32(g)+4))
if y&1!=0{e=255
goto b
}
W= *_i32(a,uint32(g)+8)
n=base.I32_extend16_s(y)
if n<0{goto l
}
j=n>>5
m:if l<j{goto n
}
o=j
o:z=j-o
if h<z{goto p
}
A=z
q:B=0
if B<=h{goto r
}
d=B
s:X= *_i32(a,uint32(g)+16)
C=25874306
Y=base.B2i32(d<i)
p=base.B2i32(i<d)-Y
if d<i{goto t
}
q=i
u:if q<=0{e=p
goto b
}
if n&2!=0{goto v
}
D=X
w:E=o<<1+D
if E==C{e=p
goto b
}
r=E
F=q+1
s=C
x:G=int32(*_u16(a,uint32(r)))
H=int32(*_u16(a,uint32(s)))
if G==H{goto y
}
e=int32(uint32(G-H)>>15)|1
b: *_i32(a,uint32(b)+20)=25874306
if base.I32_extend8_s(e)!=0{goto z
}
t=0
A:L= *_i32(a,uint32(c)+68)
if L!=0{v=t
c=L
goto i
}
if t&255==0{goto c
}
goto g
j:h=V
goto k
l:j=W
goto m
n:o=l
goto o
p:A=h
goto q
r:d=A
goto s
t:q=d
goto u
v:D=c+10
goto w
y:I=2
J=1
K=F-J
if J<K{r=r+I
F=K
s=s+I
goto x
}
e=p
goto b
z:t=v
goto A
h:aa=2
*_u16(a,uint32(f)+4)=uint16(aa)
*_i32(a,uint32(f))=26254004
*_i32(a,uint32(b)+28)=5
*_i32(a,uint32(b)+24)=25874306
ae= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=ae
Fn35561(m,f,b+8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto d
goto d
}
func Fn33249(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var G,s,t,c,j,u,b,d,v,f,k,w,x,l,n,y int32
var z,A,o,p,B,C,g,e,H,h,q,i,D,I,r,E int32
var F int32
_=H
if l1==0{goto d
}
G= *_i32(a,uint32(l0)+4)
s=1
t=G-s
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(c)+8)
if t<=j+s{i=j
goto a
}
u=4
b=j
d=t
e:v=2
f=base.I32_div_s(b+d,v)
k=f<<(uint(v)%32)
w= *_i32(a,uint32(c+k))
if w&128==0{g=f
e=w
goto b
}
x=f+1
if x==d{goto c
}
l=k+(c+u)
n=x
f:y= *_i32(a,uint32(l))
if y&128!=0{goto g
}
g=n
e=y
b:H=base.B2i32(uint32(l1)<uint32(e&-256))
if uint32(l1)<uint32(e&-256){goto h
}
h=g
i:if uint32(l1)<uint32(e&-256){goto j
}
q=d
k:if h+1<q{b=h
d=q
goto e
}
i=h
a:D=c+i<<2
I= *_i32(a,uint32(D))
if I&-256!=l1{goto l
}
F=l1
m:return base.I64_extend_i32_u(F)<<32|83887360
d:return 0
c:A=f-1
if A==b{i=b
goto a
}
o=k+(c-u)
p=A
n:B= *_i32(a,uint32(o))
if B&128==0{g=p
e=B
goto b
}
C=p-1
if C!=b{o=o-4
p=C
goto n
}
i=b
goto a
g:z=n+1
if z!=d{l=l+4
n=z
goto f
}
goto c
h:h=b
goto i
j:q=g
goto k
l:r=D+4
o:E= *_i32(a,uint32(r))
if E&128!=0{r=r+4
goto o
}
F=E
goto m
}
func Fn33251(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{f:=m.M
var D,g,b,c,h,a,i,j,k,l,n,o,p,q,r,s int32
var t,u,d,v,w,x,y,z,A,B,C,e int32
D= *(*int32)(unsafe.Add(f,uint32(l0)))
g=D+l2<<2
b= *(*int32)(unsafe.Add(f,uint32(g+4)))
if b&128!=0{goto b
}
a=b&127
if a==0{e=b
goto a
}
if l1&65535==0{goto c
}
s=255
t=int32(uint32(l1)>>16)&s
u=int32(uint32(l1)>>8)&s+a-2
d=base.I32_div_s(u,int32(254))
if l3!=0{goto d
}
y=t+d-2
z=254
A=base.I32_div_s(y,z)
B=A
C=(y-A*z)<<16+131072
e:e=l1&-16777216+B<<24|(C|((u-d*254)<<8+512))
a:return e
b:c=g+8
f:h= *(*int32)(unsafe.Add(f,uint32(c)))
if h&128!=0{c=c+4
goto f
}
e=h
goto a
c:i=int32(uint32(l1)>>16)&255
if l3!=0{goto g
}
n=i+a-2
o=254
p=base.I32_div_s(n,o)
q=p
r=(n-p*o)<<16+131072
h:return r|(l1&-16777216+q<<24)
g:j=i+a-4
k=251
l=base.I32_div_s(j,k)
q=l
r=(j-l*k)<<16+262144
goto h
d:v=t+d-4
w=251
x=base.I32_div_s(v,w)
B=x
C=(v-x*w)<<16+262144
goto e
}
func Fn33533(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u int32
b=l0+1
c=int32(*_u8(a,uint32(l0)))
switch c-48{case 0:goto b
case 1:goto c
default:case 13:goto d
case 54:goto e
case 61:goto f
case 63:goto g
case 68:goto h
case 74:goto i
}
a:return-1
c:u=int32(*_u8(a,uint32(b)))
if u!=0{goto a
}
return 7
b:t=int32(*_u8(a,uint32(b)))
if t!=0{goto a
}
return 6
d:q=int32(*_u8(a,uint32(b)))
switch q-48{case 0:goto j
case 1:goto k
default:goto a
}
i:p=Fn37990(m,b,8698945)
a=m.M
if p!=0{goto a
}
return 0
h:l=int32(*_u8(a,uint32(b)))
if l!=119{goto a
}
n=int32(*_u8(a,uint32(l0)+2))
if n!=111{goto a
}
o=int32(*_u8(a,uint32(l0)+3))
if o!=0{goto a
}
return 2
g:h=Fn37990(m,b,8666875)
a=m.M
if h==0{goto l
}
i=int32(*_u8(a,uint32(b)))
if i!=110{goto a
}
j=int32(*_u8(a,uint32(l0)+2))
if j!=101{goto a
}
k=int32(*_u8(a,uint32(l0)+3))
if k!=0{goto a
}
return 1
f:g=Fn37990(m,b,8406301)
a=m.M
if g!=0{goto a
}
return 4
e:d=int32(*_u8(a,uint32(b)))
if d!=101{goto a
}
e=int32(*_u8(a,uint32(l0)+2))
if e!=119{goto a
}
f=int32(*_u8(a,uint32(l0)+3))
if f!=0{goto a
}
return 3
l:return 5
k:s=int32(*_u8(a,uint32(l0)+2))
if s!=0{goto a
}
return 7
j:r=int32(*_u8(a,uint32(l0)+2))
if r!=0{goto a
}
return 6
}
func Fn34647(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,v,b,w,x,j,y,e,z,A,B,C,D,E,F int32
var G,H,k,f,l,g,h,I,J,K,c,L,N,O,P,n int32
var o,Q,R,d,S,i,T,U,V,p,W,q,r,X,s int32
t=m.G0
u=m.G4
if t-u<65536{goto e
}
v=m.G0
b=v-16
m.G0=b
*_i32(a,uint32(b)+12)=0
Fn35368(m,28250248)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+4)
if x!=0{goto b
}
j=Fn34278(m,24)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if j==0{goto f
}
e=Fn35729(m,j,20621,b+12)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+12)
if A<=0{goto g
}
B= *_i32(a,uint32(e))
C= *_i32(a,uint32(B)+4)
m.T0[C].(func(*base.Module,int32))(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:E= *(*int32)(unsafe.Add(a,_consts[153]))
Fn37808(m,E)
a=m.M
F= *_i32(a,uint32(b)+12)
if F<=0{goto h
}
s=0
i:m.G0=b+16
return s
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f: *_i32(a,uint32(b)+12)=7
goto b
g: *_i32(a,uint32(l0)+4)=e
goto b
h:Fn35368(m,28250280)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(H)+4)
if 0<k{goto j
}
k:Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+16)
d=m.T0[R].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if d==0{goto c
}
i= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(i)+16)
if T!=0{goto l
}
Fn35878(m,i,d,b+12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:p=0
W= *_i32(a,uint32(b)+12)
if W<=p{goto m
}
q=p
n:r=q
o:X= *(*int32)(unsafe.Add(a,_consts[154]))
Fn37808(m,X)
a=m.M
s=r
goto i
j:f=k+1
p:l= *_i32(a,uint32(l0)+4)
g=f-2
h=0
if g<h{c=h
goto d
}
I= *_i32(a,uint32(l)+4)
if I<=g{c=h
goto d
}
J= *_i32(a,uint32(l)+12)
K= *_i32(a,uint32(J+g<<2))
c=K
d:if c!=0{goto q
}
r:n=1
o=f-n
if uint32(n)<uint32(o){f=o
goto p
}
goto k
q:L= *_i32(a,uint32(c))
N= *_i32(a,uint32(L)+12)
O=m.T0[N].(func(*base.Module,int32,int32,int32)int32)(m,c,l1,l2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{r=c
goto o
}
goto r
l:Fn35879(m,i,d,b+12)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
m:q=d
goto n
}
func Fn34654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var u,v,w,l,x,y,z,A,B,n,C,f,o,D,E,F int32
var G,H,I,J,K,L,g,p,N,O,P,Q,b,c,h,i int32
var R,S,T,q,U,V,r,W,X,Y,s,Z,t,aa,ab,ac int32
var d,ad int32
var ae,j,k,e int64
_,_=H,S
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
m.G0=w-32
l=0
x= *_i32(a,uint32(l6))
if l<x{d=l
goto b
}
Fn35793(m,l1,base.I64_extend_i32_s(l2))
a=m.M
y=m.ExcPending
if y!=0{goto a
}
ae=Fn35792(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn35795(m,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
n=base.I32_wrap_i64(ae)
j=Fn35792(m,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f=base.I32_wrap_i64(j)
if l3<=f{e=j
b=f
goto c
}
o= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(o))
E= *_i32(a,uint32(D)+16)
F=m.T0[E].(func(*base.Module,int32,int32)int32)(m,o,A)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{e=j
b=f
goto c
}
f:H=Fn35789(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn35795(m,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
k=Fn35792(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g=base.I32_wrap_i64(k)
if l3<=g{e=k
b=g
goto c
}
p= *_i32(a,uint32(l0)+4)
N= *_i32(a,uint32(p))
O= *_i32(a,uint32(N)+16)
P=m.T0[O].(func(*base.Module,int32,int32)int32)(m,p,J)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto f
}
e=k
b=g
c:c= *_i32(a,uint32(l4)+4)
h=b-n+1
i=c+h
if 0<=i{goto g
}
d:S=Fn35902(m,l4,i,l6)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
h:q=0
U= *_i32(a,uint32(l6))
if q<U{d=q
goto b
}
Fn35898(m,l4,c<<1+h)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
r= *_i32(a,uint32(l0)+4)
W= *_i32(a,uint32(l4)+16)
X= *_i32(a,uint32(r))
Y= *_i32(a,uint32(X)+20)
s=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,r,l1,n,b,W+c<<2,h,l6)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
t=0
aa= *_i32(a,uint32(l6))
if t<aa{d=t
goto b
}
Fn35898(m,l4,c+s)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn35793(m,l1,base.I64_extend32_s(e))
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=s
b:ad=m.G0
m.G0=ad+32
return d
e:base.Wasm_trap_unreachable()
for{}
a:return 0
g:R= *_i32(a,uint32(l4)+8)
if i<=R{goto h
}
goto d
goto d
}
func Fn35061(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aS,v,af,ag,aT,ah,ai,F,k,aj,w,l,ak,al,aU,G int32
var H,aV,am,I,t,B,J,an,K,aW,ao,aX,L,N,h,n int32
var o,ap,aq,C,aY,O,ar,aZ,a0,a1,u,as,at,au,av,D int32
var E,P,Q,i,p,aw,ax,a2,R,S,a3,ay,T,az,x,y int32
var q,aA,U,a4,aB,a5,V,aC,b,d,e,j,aD,r,aE,aF int32
var a6,W,X,a7,aG,Y,aH,z,A,s,aI,Z,a8,aJ,a9,aa int32
var aK,c,f,g,aL,aM,aN,ba,ab,bb,aO,ac,bc,bd,be,aP int32
var ad,ae,aQ,aR int32
aS=m.G0
v=aS+ -64
m.G0=v
af= *(*int32)(unsafe.Add(a,_consts[155]))
ag=int32(*_u16(a,uint32(af)))
if ag!=0{goto v
}
O=l0
w:ar= *(*int32)(unsafe.Add(a,_consts[156]))
aZ= *(*int32)(unsafe.Add(a,_consts[157]))
a0= *(*int32)(unsafe.Add(a,_consts[158]))
a1= *(*int32)(unsafe.Add(a,_consts[159]))
u=int32(uint32(ar)>>1)
as=ar
at=0
x:au=int32(*_u16(a,uint32(a0+u<<1)))
if ag==0{goto y
}
ba=Fn37990(m,O,a1+au<<1)
a=m.M
ab=ba
z:if ab<0{ad=u
ae=at
goto f
}
if ab!=0{ad=as
ae=u
goto f
}
bb= *(*int32)(unsafe.Add(a,_consts[160]))
aO=bb+u<<1
ac=int32(*_i16(a,uint32(aO)))
if ac<0{goto A
}
B:if l1!=0{goto C
}
aP=ac
D:aR=aP&4095
E:m.G0=v- -64
return aR
g:aR= -1
goto E
v:aT=Fn37997(m,l0)
a=m.M
if 60<=uint32(aT){goto F
}
ah=0
ai=int32(*_u8(a,uint32(l0)))
if ai==ah{C=v
goto d
}
F=l0
k=ai
aj=ah
w=v
G:l=F+1
if base.I32_extend8_s(k)<0{goto h
}
ak=1
al=int32(*_u8(a,uint32(k&255)+uint32(_consts[161])))
switch al{case 0:goto h
case 1:goto H
case 2:h=l
n=k
o=ak
goto c
default:}
h=l
n=al
o=0
c: *_u8(a,uint32(w))=uint8(n)
ap=w+1
aq=int32(*_u8(a,uint32(h)))
if aq!=0{F=h
k=aq
aj=o
w=ap
goto G
}
C=ap
d:aY=0
*_u8(a,uint32(C))=uint8(aY)
O=v
goto w
F: *_i32(a,uint32(l2))=15
goto g
e:h=t
n=B
o=N
goto c
I:N=1
goto e
i:if I&255==0{C=w
goto d
}
t=F+2
B=I
J:if base.I32_extend8_s(B)<0{goto j
}
J=0
an=int32(*_u8(a,uint32(B&255)+uint32(_consts[161])))
switch an{case 0:goto j
case 1:goto K
case 2:goto I
default:h=t
n=an
o=J
goto c
}
H:if aj&255!=0{h=l
n=k
o=ak
goto c
}
G=0
H=int32(*_i8(a,uint32(l)))
if H<G{h=l
n=k
o=G
goto c
}
aV=int32(*_u8(a,uint32(H)+uint32(_consts[161])))
am=1
if uint32(am)<uint32((aV-am)&255){h=l
n=k
o=G
goto c
}
I=H
goto i
h:aU=int32(*_u8(a,uint32(l)))
I=aU
goto i
L:C=w
goto d
k:if L&255!=0{t=t+1
B=L
goto J
}
goto L
j:aX=int32(*_u8(a,uint32(t)))
L=aX
goto k
K:K=int32(*_i8(a,uint32(t)))
if K<0{N=J
goto e
}
aW=int32(*_u8(a,uint32(K)+uint32(_consts[161])))
ao=1
if uint32((aW-ao)&255)<=uint32(ao){L=K
goto k
}
N=J
goto e
y:av=0
D=O
E=aZ+au<<1
P=av
Q=av
M:i=D+1
p=int32(*_i8(a,uint32(D)))
if p==0{goto N
}
if p<0{goto l
}
aw=1
ax=int32(*_u8(a,uint32(p)+uint32(_consts[161])))
switch ax{case 0:goto l
case 1:goto O
case 2:b=p
d=i
e=aw
goto a
default:}
b=ax
d=i
e=0
a:j=E+1
aD=0
r=int32(*_i8(a,uint32(E)))
if r==aD{goto P
}
if r<0{goto m
}
aE=1
aF=int32(*_u8(a,uint32(r)+uint32(_consts[161])))
switch aF{case 0:goto m
case 1:goto Q
case 2:c=r
f=j
g=aE
goto b
default:}
c=aF
f=j
g=0
b:if(c|b)&255!=0{goto R
}
aN=aD
S:ab=aN
goto z
N:b=0
d=i
e=P
goto a
n:b=y
d=q
e=x
goto a
T:b=y
d=q
e=1
goto a
o:az=D+2
x=0
if T&255==x{goto U
}
y=T
q=az
V:if base.I32_extend8_s(y)<0{goto p
}
aA=int32(*_u8(a,uint32(y&255)+uint32(_consts[161])))
switch aA{case 0:goto p
case 1:goto W
case 2:goto T
default:b=aA
d=q
e=x
goto a
}
O:if P&255!=0{b=p
d=i
e=aw
goto a
}
R=0
S=int32(*_i8(a,uint32(i)))
if S<R{b=p
d=i
e=R
goto a
}
a3=int32(*_u8(a,uint32(S)+uint32(_consts[161])))
ay=1
if uint32(ay)<uint32((a3-ay)&255){b=p
d=i
e=R
goto a
}
T=S
goto o
l:a2=int32(*_u8(a,uint32(i)))
T=a2
goto o
U:b=0
d=az
e=x
goto a
X:b=0
d=aC
e=x
goto a
q:aC=q+1
if V&255!=0{y=V
q=aC
goto V
}
goto X
p:a5=int32(*_u8(a,uint32(q)))
V=a5
goto q
W:U=int32(*_i8(a,uint32(q)))
if U<0{goto n
}
a4=int32(*_u8(a,uint32(U)+uint32(_consts[161])))
aB=1
if uint32(aB)<uint32((a4-aB)&255){goto n
}
V=U
goto q
P:c=0
f=j
g=Q
goto b
r:c=A
f=s
g=z
goto b
Y:c=A
f=s
g=1
goto b
s:aH=E+2
z=0
if Y&255==z{goto Z
}
A=Y
s=aH
aa:if base.I32_extend8_s(A)<0{goto t
}
aI=int32(*_u8(a,uint32(A&255)+uint32(_consts[161])))
switch aI{case 0:goto t
case 1:goto ab
case 2:goto Y
default:c=aI
f=s
g=z
goto b
}
Q:if Q&255!=0{c=r
f=j
g=aE
goto b
}
W=0
X=int32(*_i8(a,uint32(j)))
if X<W{c=r
f=j
g=W
goto b
}
a7=int32(*_u8(a,uint32(X)+uint32(_consts[161])))
aG=1
if uint32(aG)<uint32((a7-aG)&255){c=r
f=j
g=W
goto b
}
Y=X
goto s
m:a6=int32(*_u8(a,uint32(j)))
Y=a6
goto s
Z:c=0
f=aH
g=z
goto b
ac:c=0
f=aK
g=z
goto b
u:aK=s+1
if aa&255!=0{A=aa
s=aK
goto aa
}
goto ac
t:a9=int32(*_u8(a,uint32(s)))
aa=a9
goto u
ab:Z=int32(*_i8(a,uint32(s)))
if Z<0{goto r
}
a8=int32(*_u8(a,uint32(Z)+uint32(_consts[161])))
aJ=1
if uint32(aJ)<uint32((a8-aJ)&255){goto r
}
aa=Z
goto u
R:aL=255
aM=b&aL-c&aL
if aM==0{D=d
E=f
P=e
Q=g
goto M
}
aN=aM
goto S
f:aQ=int32(uint32(ad+ae)>>1)
if u!=aQ{u=aQ
as=ad
at=ae
goto x
}
goto g
A: *_i32(a,uint32(l2))= -122
goto B
C:bc=int32(*_u8(a,uint32(af)+2))
bd=base.B2i32(bc==0)|int32(uint32(ac&16384)>>14)
*_u8(a,uint32(l1))=uint8(bd)
be=int32(*_u16(a,uint32(aO)))
aP=be
goto D
}
func Fn35207(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,b,O,w,P,x,Q,f,R,S,g,T,y,h,i,z int32
var j,U,A,k,V,B,o,C,D,p,W,X,E,Y,Z,aa int32
var c,F,G,ab,ac,H,I,ad,q,ae,J,r,K,s,t,af int32
var L,u,ag,v,d,e,ah,l,ai,n int32
_,_=af,ag
N=m.G0
b=N-16
m.G0=b
if l0!=0{goto f
}
g:w=26244352
P= *_i32(a,uint32(l1))
if 0<P{n=w
goto b
}
*_i32(a,uint32(l1))=1
n=w
b:m.G0=b+16
return n
h:x=Fn35679(m,8636814,26244272,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f=Fn35666(m,x,26244368,x,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l1))
if 0<S{l=26244352
goto d
}
*_i32(a,uint32(b)+8)=0
g=int32(*_u16(a,uint32(l0)))
if uint32(g)<=127{goto i
}
j:y=0
k: *_u8(a,uint32(b+12))=uint8(y)
h=l0+2
i=b+13
z=4
l:j=int32(*_u16(a,uint32(h)))
if uint32(j)<=127{goto m
}
n:A=0
o: *_u8(a,uint32(i))=uint8(A)
k=int32(*_u16(a,uint32(h+2)))
if uint32(k)<=127{goto p
}
q:B=0
r: *_u8(a,uint32(i+1))=uint8(B)
o=2
C=z-o
if o<C{h=h+4
i=i+o
z=C
goto l
}
D=0
*_u8(a,uint32(b)+15)=uint8(D)
p=Fn35666(m,f,b+12,D,b+8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+8)
if X<=0{goto s
}
E=Fn35666(m,f,26244381,0,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if p!=0{goto t
}
u:aa= *_i32(a,uint32(l1))
if 0<aa{d=E
e=26244352
goto c
}
c=E
v:F=b+4
G=0
if l1!=0{goto w
}
x:s=0
e:t= *_i32(a,uint32(b)+4)
af=base.B2i32(t==4)
if t==4{goto y
}
L=26244352
z:u= *_i32(a,uint32(l1))
ag=base.B2i32(0<u)
if 0<u{goto A
}
v=L
B:if 0<u{d=c
e=v
goto c
}
if t==4{d=c
e=v
goto c
}
*_i32(a,uint32(l1))=3
d=c
e=26244352
c:if d==0{l=e
goto d
}
Fn35641(m,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
l=e
d:if f==0{n=l
goto b
}
Fn35641(m,f)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
n=l
goto b
f:O=int32(*_u16(a,uint32(l0)))
if O!=0{goto h
}
goto g
a:return 0
i:T= *_i32(a,uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[162]))
if int32(uint32(T)>>(uint(g)%32))&1!=0{y=g
goto k
}
goto j
m:U= *_i32(a,uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[162]))
if int32(uint32(U)>>(uint(j)%32))&1!=0{A=j
goto o
}
goto n
p:V= *_i32(a,uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[162]))
if int32(uint32(V)>>(uint(k)%32))&1!=0{B=k
goto r
}
goto q
s:c=p
goto v
t:Fn35641(m,p)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto u
w:ab= *_i32(a,uint32(l1))
if 0<ab{s=G
goto e
}
if c!=0{goto C
}
K=1
D: *_i32(a,uint32(l1))=K
goto x
C:ac= *_i32(a,uint32(c)+4)
H= *_i32(a,uint32(c)+88)
if H&-268435456== -536870912{goto E
}
J=0
r=G
F:if F!=0{goto G
}
H:if r!=0{s=r
goto e
}
K=17
goto D
E:I=H&268435455
if I!=0{goto I
}
q=26272376
J:ae= *_i32(a,uint32(q))
J=ae
r=q+4
goto F
I:ad= *_i32(a,uint32(ac+20)+4)
q=ad+I<<2
goto J
G: *_i32(a,uint32(F))=J
goto H
y:L=s
goto z
A:v=26244352
goto B
}
func Fn35250(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,b,y,z,A,p,i,q,j,c,d,k,l,r int32
var g,B,s,C,D,E,n,e,f,t,F,o,u,h,G int32
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
b=x-32
m.G0=b
*_i32(a,uint32(b)+20)=l1
y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+16)=l1
z=m.T0[y].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
p= *_i32(a,uint32(l0))
i=z&2147483647
q= *_i32(a,uint32(l0)+28)
j=base.I32_rem_s(i^67108864,q)
c=j
d= -1
k=q
l=0
e:r=p+c*12
g= *_i32(a,uint32(r))
if i==g{goto f
}
if 0<=g{e=d
f=k
goto c
}
if d<0{goto g
}
n=d
h:if g== -2147483647{h=n
goto a
}
e=n
f=k
c:if l==0{goto i
}
o=l
j:u=base.I32_rem_s(c+o,f)
if u!=j{c=u
d=e
k=f
l=o
goto e
}
if 0<=e{h=e
goto a
}
if g== -2147483647{h=j
goto a
}
base.Wasm_trap_unreachable()
for{}
d:base.Wasm_trap_unreachable()
for{}
b:return 0
a:G= *_i32(a,uint32(p+h*12)+4)
m.G0=b+32
return G
f: *_i32(a,uint32(b)+28)=l1
B= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(r)+8)
*_i32(a,uint32(b)+8)=s
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+24)=s
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,b+12,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C==0{E= *_i32(a,uint32(l0)+28)
e=d
f=E
goto c
}
h=c
goto a
g:n=c
goto h
i:t=1
F=base.I32_rem_s(i,f-t)
o=F+t
goto j
}
func Fn35261(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,b,c,d,l,e,f,n,o int32
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l1))
if 0<=j{goto e
}
f:o=m.G0
m.G0=o+32
return
d:base.Wasm_trap_unreachable()
for{}
e:k= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=k-1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l0)+16)
if c==0{goto a
}
d= *_i32(a,uint32(l1)+8)
if d==0{goto a
}
m.T0[c].(func(*base.Module,int32))(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:e= *_i32(a,uint32(l0)+20)
if b!=0{goto g
}
f=0
h:if f!=0{goto i
}
c: *_i32(a,uint32(l1)+8)=0
*_i64(a,uint32(l1))=2147483648
goto f
b:return
g:f=e
goto h
i:m.T0[e].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto c
goto c
}
func Fn35263(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,b,z,A,B,r,h,s,i,f,c,j,k,l,g,C int32
var t,D,E,F,n,d,e,u,G,o,v,p,q,H,w,x int32
y=m.G0
b=y-32
m.G0=b
*_i32(a,uint32(b)+20)=l1
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+16)=l1
A=m.T0[z].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
r= *_i32(a,uint32(l0))
h=A&2147483647
s= *_i32(a,uint32(l0)+28)
i=base.I32_rem_s(h^67108864,s)
f=i
c= -1
j=s
k=0
d:l=r+f*12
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
i:v=base.I32_rem_s(f+o,e)
if v!=i{f=v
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
c:q=r+p*12
k:H= *_i32(a,uint32(q))
m.G0=b+32
w=0
if w<=H{goto l
}
x=w
m:return x
a:return 0
j:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(b)+28)=l1
C= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l)+8)
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+24)=t
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,b+12,b+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{q=l
goto k
}
F= *_i32(a,uint32(l0)+28)
d=c
e=F
goto b
f:n=f
goto g
h:u=1
G=base.I32_rem_s(h,e-u)
o=G+u
goto i
l:x=q
goto m
}
func Fn35832(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var g,e,b,i,j,p,h,d,k,l,q,n,o,r,f,a int32
if l1<=0{a=l1
goto a
}
g=int32(*(*int8)(unsafe.Add(c,uint32(l0+l1))))
if-65<g{a=l1
goto a
}
e=l1-1
b=int32(*(*uint8)(unsafe.Add(c,uint32(l0+e))))
if uint32((b+62)&255)<=50{goto d
}
if e<=0{a=l1
goto a
}
if-65<base.I32_extend8_s(b){a=l1
goto a
}
h=l1-2
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0+h))))
if uint32((d+32)&255)<=20{goto e
}
if h<=0{a=l1
goto a
}
if-65<base.I32_extend8_s(d){a=l1
goto a
}
k=l1-3
l=int32(*(*uint8)(unsafe.Add(c,uint32(l0+k))))
if 4<uint32((l+16)&255){a=l1
goto a
}
q=int32(*(*uint8)(unsafe.Add(c,uint32(int32(uint32(d)>>4))+uint32(_consts[163]))))
if int32(uint32(q)>>(uint(l&7)%32))&1!=0{f=k
goto b
}
a=l1
a:return a
b:a=f
goto a
d:if uint32(b)<224{f=e
goto b
}
if uint32(b)<=239{goto f
}
i=int32(uint32(g&240)>>4)+26275337
j=b&7
g:p=int32(*(*uint8)(unsafe.Add(c,uint32(i))))
if int32(uint32(p)>>(uint(j)%32))&1!=0{f=e
goto b
}
a=l1
goto a
f:i=b&15+9432376
j=int32(uint32(g&224)>>5)
goto g
c:r=int32(*(*uint8)(unsafe.Add(c,uint32(n))))
if int32(uint32(r)>>(uint(o)%32))&1==0{a=l1
goto a
}
f=h
goto b
h:n=int32(uint32(b)>>4)+26275337
o=d&7
goto c
e:if 239<uint32(d){goto h
}
n=d&15+9432376
o=int32(uint32(b)>>5)
goto c
}
func Fn36736(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,b,t,u,v,e,f,w,x,g,h,i,j,k,l,y int32
var z,n,A,B,C,D,d,o,p,E,F,q,r,s int32
_,_,_,_=t,w,y,E
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+48)=l1
t=Fn36870(m,l0,9843688,c+-16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l3))
e=int32(*_u8(a,uint32(l2+v)))
*_i32(a,uint32(b)+32)=e
if uint32((e-32)&255)<95{goto c
}
f=8432142
d:w=Fn36870(m,l0,0+f,c+-32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g= *_i32(a,uint32(l3))
h=g+1
*_i32(a,uint32(l3))=h
i=int32(*_u8(a,uint32(g+l2)))
if i!=0{goto e
}
f:m.G0=b- -64
return
a:return
c:f=9136223
goto d
e:j=i
k=h
g:if l4==0{goto b
}
l=j&255-70
if 12<uint32(l){goto b
}
if int32(1)<<(uint(l)%32)&4161==0{goto b
}
y=Fn36870(m,l0,9596449,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
n= *_i32(a,uint32(l3))
A=Fn37997(m,l2+n)
a=m.M
d=A+n+1
h: *_i32(a,uint32(l3))=d
o=int32(*_u8(a,uint32(d+l2)))
*_i32(a,uint32(b))=o
if uint32((o-32)&255)<95{goto i
}
p=8432142
j:E=Fn36870(m,l0,p,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
q= *_i32(a,uint32(l3))
r=q+1
*_i32(a,uint32(l3))=r
s=int32(*_u8(a,uint32(q+l2)))
if s!=0{j=s
k=r
goto g
}
goto f
b: *_i32(a,uint32(b)+16)=l2+k
B=Fn36870(m,l0,9594494,c+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l3))
d=B+D-2
goto h
i:p=9136223
goto j
}
func Fn37087(m*base.Module,l0 int32)int32{a:=m.M
var g,h,t,i,u,v,b,j,w,k,l,x,n,y,z,o int32
var A,c,B,d,C,e,p,D,q,r,E,s,f,F int32
g= *_i32(a,uint32(l0)+136)
h= *_i32(a,uint32(l0)+140)
if g<h{goto a
}
if g==0{goto c
}
n=h+100
*_i32(a,uint32(l0)+140)=n
y= *_i32(a,uint32(l0)+144)
z= *(*int32)(unsafe.Add(a,_consts[78]))
o=m.T0[z].(func(*base.Module,int32,int32)int32)(m,y,n*12)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if o==0{goto d
}
*_i32(a,uint32(l0)+144)=o
d= *_i32(a,uint32(l0)+136)
C= *_i32(a,uint32(l0)+140)
if C<=d{goto a
}
e=d*12
p=d
e:D= *_i32(a,uint32(l0)+144)
q=D+e
*_i64(a,uint32(q))=0
*_i32(a,uint32(q+8))=0
r=p+1
E= *_i32(a,uint32(l0)+140)
if r<E{e=e+12
p=r
goto e
}
a:s= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(l0)+136)=s+1
return s
f:f=0
Fn37099(m,l0,f,f,9722348,f)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
return 0
c: *_i32(a,uint32(l0)+140)=20
t= *(*int32)(unsafe.Add(a,_consts[76]))
i=m.T0[t].(func(*base.Module,int32)int32)(m,240)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(l0)+144)=i
if i==0{goto f
}
v= *_i32(a,uint32(l0)+140)
if v<=0{goto a
}
b=8
j=0
g:w= *_i32(a,uint32(l0)+144)
k=w+b
*_i32(a,uint32(k))=0
*_i64(a,uint32(k-8))=0
l=j+1
x= *_i32(a,uint32(l0)+140)
if l<x{b=b+12
j=l
goto g
}
goto a
b:return 0
d:c=0
Fn37099(m,l0,c,c,9722348,c)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
return 0
}
func Fn37142(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,c,r,d,i,s,e,j,f,t,g,u,k,v,w,l int32
var b,n,x,y,o,z,h,A,B,C,D,p int32
q=m.G0
c=q-16
m.G0=c
if l0==0{goto a
}
if l1==0{goto a
}
r= *_i32(a,uint32(l1))
switch r-1{case 0,8:goto f
default:}
a:m.G0=c+16
return
f:d= *_i32(a,uint32(l1)+4)
if d==0{goto a
}
i= *_i32(a,uint32(d))
if i<=0{goto a
}
s= *_i32(a,uint32(d)+8)
e=s
j=i
g:f= *_i32(a,uint32(e))
t= *_i32(a,uint32(f)+4)
if t!=18{l=f
goto e
}
g= *_i32(a,uint32(f))
if g!=0{goto h
}
i:k=0
v= *_i32(a,uint32(l0)+100)
Fn37099(m,l0,k,v,9812794,k)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
goto a
e:b= *_i32(a,uint32(l)+32)
if b==0{goto j
}
o= *_i32(a,uint32(b)+8)
if o==0{goto b
}
z=int32(*_u8(a,uint32(o)))
if z!=32{goto b
}
h= *_i32(a,uint32(b)+36)
if h==3{goto b
}
switch l2-1{case 0:goto k
case 1:goto d
case 2:goto l
default:}
b:p=j-1
if p!=0{e=e+4
j=p
goto g
}
goto a
h:u= *_i32(a,uint32(g)+4)
if u==1{l=g
goto e
}
goto i
c:return
j:n=0
x= *_i32(a,uint32(l0)+100)
Fn37099(m,l0,n,x,9812874,n)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
goto a
d: *_i32(a,uint32(b)+36)=l2
goto b
k:if h!=2{goto b
}
goto d
l:if h==1{goto d
}
A= *(*int32)(unsafe.Add(a,_consts[164]))
B= *(*int32)(unsafe.Add(a,_consts[165]))
C= *_i32(a,uint32(b)+36)
*_i32(a,uint32(c))=C
m.T0[A].(func(*base.Module,int32,int32,int32))(m,B,9776268,c)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
*_i32(a,uint32(b)+36)=3
goto a
}
func Fn37188(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,s,t,b,d,c,u,i,e,j,v,w,k,f,l,x int32
var y,z,A,B,C,D,E,F,n,g,o,G,H,p,h,q int32
var I,J,K,L int32
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
b=t-16
m.G0=b
d= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1))
u= *_i32(a,uint32(l1)+8)
if u!=0{goto f
}
Fn37189(m,l0,c,d,l2,l3,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if c==d{goto b
}
A= *_i32(a,uint32(c)+80)
B=Fn15173(m,A,l2,l3,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 0<=B{goto b
}
*_i32(a,uint32(b))=l2
D= *(*int32)(unsafe.Add(a,_consts[166]))
E= *(*int32)(unsafe.Add(a,_consts[167]))
m.T0[E].(func(*base.Module,int32,int32,int32))(m,D,9735409,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
if l0==0{goto b
}
n= *_i32(a,uint32(l0)+4)
if n!=0{goto g
}
d:p= *_i32(a,uint32(l0)+8)
if p==0{goto c
}
h=p
h:q= *_i32(a,uint32(h))
I= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[I].(func(*base.Module,int32))(m,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if q!=0{h=q
goto h
}
c:K= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[K].(func(*base.Module,int32))(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
f:if l0==0{goto b
}
if c==d{goto b
}
i= *_i32(a,uint32(l0)+4)
if i!=0{goto i
}
j:k= *_i32(a,uint32(l0)+8)
if k==0{goto c
}
f=k
k:l= *_i32(a,uint32(f))
x= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[x].(func(*base.Module,int32))(m,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if l!=0{f=l
goto k
}
goto c
i:e=i
l:j= *_i32(a,uint32(e))
v= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[v].(func(*base.Module,int32))(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if j!=0{e=j
goto l
}
goto j
a:return
g:g=n
m:o= *_i32(a,uint32(g))
G= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[G].(func(*base.Module,int32))(m,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if o!=0{g=o
goto m
}
goto d
goto d
}
func Fn37196(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aa,ab,ac,ad,b,ae,j,af,ag,ah,k,F,l,n,G,ai int32
var H,d,I,o,J,p,q,K,aj,L,e,r,N,s,t,O int32
var ak,P,f,g,Q,u,R,v,w,S,al,T,h,am,x,U int32
var y,z,V,an,W,i,ao,A,X,B,C,Y,ap,Z,c,aq int32
var ar,D,as,E,at int32
aa=m.G0
ab=m.G4
if aa-ab<65536{goto k
}
ac=m.G0
m.G0=ac-32
if l0==0{goto l
}
ad= *(*int32)(unsafe.Add(a,_consts[76]))
b=m.T0[ad].(func(*base.Module,int32)int32)(m,180)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if b==0{goto m
}
base.MemoryFill(m,b,int32(0),int32(180))
*_i32(a,uint32(b)+8)=23502
*_i32(a,uint32(b)+4)=17
*_i32(a,uint32(b)+12)=l1
ah= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(l0)+140)=b
*_i32(a,uint32(b))=ah
k= *_i32(a,uint32(l1)+8)
F=8452211
if k==F{goto n
}
if k==0{goto o
}
l=k
n=F
p:G=int32(*_u8(a,uint32(l)))
ai=int32(*_u8(a,uint32(n)))
if G!=ai{goto q
}
H=1
if G!=0{l=l+H
n=n+H
goto p
}
d=1
c:if d!=0{c=8947381
goto a
}
I=0
o= *_i32(a,uint32(l1)+8)
J=8889968
if o==J{goto r
}
if o==0{goto s
}
p=o
q=J
t:K=int32(*_u8(a,uint32(p)))
aj=int32(*_u8(a,uint32(q)))
if K!=aj{goto u
}
L=1
if K!=0{p=p+L
q=q+L
goto t
}
e=1
d:if e!=0{D=I
goto i
}
r= *_i32(a,uint32(l1)+8)
N=8488463
if r==N{goto v
}
if r==0{goto w
}
s=r
t=N
x:O=int32(*_u8(a,uint32(s)))
ak=int32(*_u8(a,uint32(t)))
if O!=ak{goto y
}
P=1
if O!=0{s=s+P
t=t+P
goto x
}
f=1
e:if f==0{D=I
goto i
}
g=8867711
Q= *_i32(a,uint32(l1)+36)
if Q==0{c=g
goto a
}
u= *_i32(a,uint32(Q)+8)
R=8772801
if u==R{goto z
}
if u==0{goto A
}
v=u
w=R
B:S=int32(*_u8(a,uint32(v)))
al=int32(*_u8(a,uint32(w)))
if S!=al{goto C
}
T=1
if S!=0{v=v+T
w=w+T
goto B
}
h=1
f:if h!=0{goto D
}
am= *_i32(a,uint32(l1)+36)
x= *_i32(a,uint32(am)+8)
U=8711854
if x==U{goto E
}
if x==0{goto F
}
y=x
z=U
G:V=int32(*_u8(a,uint32(y)))
an=int32(*_u8(a,uint32(z)))
if V!=an{goto H
}
W=1
if V!=0{y=y+W
z=z+W
goto G
}
i=1
g:if i!=0{c=g
goto a
}
ao= *_i32(a,uint32(l1)+36)
A= *_i32(a,uint32(ao)+8)
X=8451787
if A==X{goto h
}
if A==0{goto h
}
B=A
C=X
I:Y=int32(*_u8(a,uint32(B)))
ap=int32(*_u8(a,uint32(C)))
if Y!=ap{goto h
}
Z=1
if Y!=0{B=B+Z
C=C+Z
goto I
}
h:c=g
a:aq=Fn37139(m,l0,l1,c,0,b+112)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
D=aq
i:as= *_i32(a,uint32(b)+112)
if as!=0{goto J
}
K:E=b
j:at=m.G0
m.G0=at+32
return E
k:base.Wasm_trap_unreachable()
for{}
l:E=0
goto j
b:return 0
m:j=0
Fn37099(m,j,l0,j,9768433,j)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
ag= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=ag+1
E=0
goto j
n:d=1
goto c
o:d=0
goto c
q:d=0
goto c
r:e=1
goto d
s:e=0
goto d
u:e=0
goto d
v:f=1
goto e
w:f=0
goto e
y:f=0
goto e
z:h=1
goto f
A:h=0
goto f
C:h=0
goto f
D: *_i32(a,uint32(b)+104)=1
c=g
goto a
E:i=1
goto g
F:i=0
goto g
H:i=0
goto g
J: *_i32(a,uint32(b)+108)=D
goto K
}
func Fn37259(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,p,q,r,s,t,u,d,v,l,w,e,b,x,y,z int32
var A,B,C,D,h,n,E,F,G,o,H,I,J,K,L,N int32
var O int32
var f,i,g,j,c float64
k=0
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
if l1!=1{goto g
}
d= *_i32(a,uint32(l0)+16)
if d==0{e=k
goto c
}
v= *_i32(a,uint32(d)+8)
if v==0{e=k
goto c
}
l=0
*_i32(a,uint32(d)+8)=l
w= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=l
e=w
c:b=Fn16153(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+8)
if y==0{goto h
}
d:O=m.G0
m.G0=O+32
return
f:base.Wasm_trap_unreachable()
for{}
g:s= *(*int32)(unsafe.Add(a,_consts[166]))
t= *(*int32)(unsafe.Add(a,_consts[167]))
m.T0[t].(func(*base.Module,int32,int32,int32))(m,s,9729579,0)
a=m.M
u=m.ExcPending
if u==0{*_i32(a,uint32(l0)+8)=12
goto d
}
a:return
h:if b==0{goto i
}
z= *_i32(a,uint32(b))
if z==0{goto j
}
A= *_i32(a,uint32(b)+8)
B= *_i32(a,uint32(A))
f=Fn16178(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if base.F64_ne(f,f)!=0{goto k
}
D= *_i32(a,uint32(b))
if D<2{c=f
goto b
}
i=f
h=4
n=1
l:E= *_i32(a,uint32(b)+8)
F= *_i32(a,uint32(E+h))
g=Fn16178(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if base.F64_ne(g,g)!=0{goto m
}
if base.F64_gt(i,g)!=0{goto n
}
j=i
o:o=n+1
H= *_i32(a,uint32(b))
if o<H{i=j
h=h+4
n=o
goto l
}
c=j
b:Fn16157(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if e!=0{goto p
}
e:K=Fn16173(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn16145(m,l0,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto d
i:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
j:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
k:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
m:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
n:j=g
goto o
p:Fn15364(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto e
goto e
}
func Fn37313(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,k,l,n,o,f,p,q,g,r,s,t,u,c,v,e int32
var w,x,y,z,A,h,B,C,D,E,F,G,H,i,j,I int32
var J,d,K,L,N,O,P,Q,R,S,T,U,V int32
b=0
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
if l1!=2{goto f
}
f=Fn16150(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+8)
if q!=0{goto b
}
g=Fn16150(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+8)
if s!=0{goto g
}
if f==0{d=b
goto c
}
if g==0{d=b
goto c
}
c=Fn37328(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{d=b
goto c
}
e=Fn37328(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if e==0{goto h
}
x= *_i32(a,uint32(c))
if x&-8==8{goto i
}
j:z= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[z].(func(*base.Module,int32))(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=b
j=e
d:I= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[I].(func(*base.Module,int32))(m,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=i
c:K= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[K].(func(*base.Module,int32))(m,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[N].(func(*base.Module,int32))(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if d==0{goto k
}
S=Fn16176(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn16145(m,l0,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:V=m.G0
m.G0=V+32
return
e:base.Wasm_trap_unreachable()
for{}
f:Fn16139(m,l0,12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
g:t= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[t].(func(*base.Module,int32))(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
h:i=b
j=c
goto d
l:h=Fn37337(m,c,e,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[C].(func(*base.Module,int32))(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[E].(func(*base.Module,int32))(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if h==0{d=b
goto c
}
G=Fn37334(m,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
i=G
j=h
goto d
i:y= *_i32(a,uint32(e))
if y&-8==8{goto l
}
goto j
k:P=Fn16175(m,9844351)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn16145(m,l0,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
goto b
}
func Fn37318(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,y,z,A,e,c,B,C,D,o,p,E,d,F,f,q int32
var r,g,s,G,h,i,j,H,I,k,l,t,u,v,J,K int32
var L,N,O,P,Q,R int32
var w,n,b float64
x=m.G0
y=m.G4
if x-y<65536{goto g
}
z=m.G0
m.G0=z-32
if 2<=uint32(l1){goto h
}
e=1
if l1==e{goto i
}
j:o=0
p=Fn37335(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if p!=0{r=o
g=p
s=e
goto d
}
k=o
b=math.Float64frombits(uint64(0x7ff8000000000000))
l=e
e:if base.F64_ne(b,b)!=0{goto k
}
t=base.I32_trunc_sat_f64_s(b)
l:if base.F64_ge(b,float64(1))!=0{goto m
}
u=0
n:if base.F64_le(b,float64(12))!=0{goto o
}
v=0
p:if l==0{goto q
}
f:L=Fn15578(m,v<<2+26754336)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn16176(m,L)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn16145(m,l0,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:R=m.G0
m.G0=R+32
return
g:base.Wasm_trap_unreachable()
for{}
h:Fn16139(m,l0,12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
c:H= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[H].(func(*base.Module,int32))(m,i)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=h
b=n
l=j
goto e
d:G= *_i32(a,uint32(g)+8)
h=r
n=base.F64_convert_i32_u(G&15)
i=g
j=s
goto c
r:d=Fn37328(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if d==0{goto s
}
w=math.Float64frombits(uint64(0x7ff8000000000000))
f=0
q= *_i32(a,uint32(d))
if 15<uint32(q){h=c
n=w
i=d
j=f
goto c
}
if int32(1)<<(uint(q)%32)&53328==0{h=c
n=w
i=d
j=f
goto c
}
r=c
g=d
s=f
goto d
i:c=Fn16150(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+8)
if C!=0{goto t
}
if c!=0{goto r
}
goto j
t:Fn16139(m,l0,11)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
s:k=c
b=math.Float64frombits(uint64(0x7ff8000000000000))
l=0
goto e
k:t=0
goto l
m:u=t
goto n
o:v=u
goto p
q:J= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[J].(func(*base.Module,int32))(m,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto f
goto f
}
func Fn37320(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,y,z,A,e,c,B,C,D,o,p,E,d,F,f,q int32
var r,g,s,G,h,i,j,H,I,k,l,t,u,v,J,K int32
var L,N,O,P,Q,R int32
var w,n,b float64
x=m.G0
y=m.G4
if x-y<65536{goto g
}
z=m.G0
m.G0=z-32
if 2<=uint32(l1){goto h
}
e=1
if l1==e{goto i
}
j:o=0
p=Fn37335(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if p!=0{r=o
g=p
s=e
goto d
}
k=o
b=math.Float64frombits(uint64(0x7ff8000000000000))
l=e
e:if base.F64_ne(b,b)!=0{goto k
}
t=base.I32_trunc_sat_f64_s(b)
l:if base.F64_ge(b,float64(1))!=0{goto m
}
u=0
n:if base.F64_le(b,float64(12))!=0{goto o
}
v=0
p:if l==0{goto q
}
f:L=Fn15578(m,v*10+26754400)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn16176(m,L)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn16145(m,l0,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:R=m.G0
m.G0=R+32
return
g:base.Wasm_trap_unreachable()
for{}
h:Fn16139(m,l0,12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
c:H= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[H].(func(*base.Module,int32))(m,i)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=h
b=n
l=j
goto e
d:G= *_i32(a,uint32(g)+8)
h=r
n=base.F64_convert_i32_u(G&15)
i=g
j=s
goto c
r:d=Fn37328(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if d==0{goto s
}
w=math.Float64frombits(uint64(0x7ff8000000000000))
f=0
q= *_i32(a,uint32(d))
if 15<uint32(q){h=c
n=w
i=d
j=f
goto c
}
if int32(1)<<(uint(q)%32)&53328==0{h=c
n=w
i=d
j=f
goto c
}
r=c
g=d
s=f
goto d
i:c=Fn16150(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+8)
if C!=0{goto t
}
if c!=0{goto r
}
goto j
t:Fn16139(m,l0,11)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
s:k=c
b=math.Float64frombits(uint64(0x7ff8000000000000))
l=0
goto e
k:t=0
goto l
m:u=t
goto n
o:v=u
goto p
q:J= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[J].(func(*base.Module,int32))(m,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto f
goto f
}
func Fn37338(m*base.Module,l0 int32)float64{a:=m.M
var i,o,j,p,c,q,r,b,s,t,u,v,k,g,w,x int32
var y,z,A,B,d,C,D,E,e,F,G int32
var l,H,n,I,f float64
var h int64
if l0==0{goto c
}
j=Fn37328(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if j==0{goto d
}
c=j
e:l=math.Float64frombits(uint64(0x7ff8000000000000))
q= *_i32(a,uint32(c))
if uint32(q)<8{e=c
f=l
goto b
}
r= *(*int32)(unsafe.Add(a,_consts[76]))
b=m.T0[r].(func(*base.Module,int32)int32)(m,32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{goto f
}
h=0
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+8)=h
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b))=8461085573135
k=1
*_u16(a,uint32(b)+24)=uint16(k)
*_i32(a,uint32(b)+8)=17
g=Fn37337(m,b,c,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if g!=0{goto g
}
n=math.Float64frombits(uint64(0x7ff8000000000000))
h:A= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=c
f=n
b:F= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[F].(func(*base.Module,int32))(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return f
d:d=Fn37329(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if d==0{goto i
}
D= *_i32(a,uint32(d))
if D!=0{e=d
f=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
}
E= *_i32(a,uint32(d)+4)
I= *_f64(a,uint32(d)+8)
e=d
f=base.F64_add(base.F64_mul(base.F64_convert_i32_s(E),float64(86400)),I)
goto b
c:i=Fn37335(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if i!=0{c=i
goto e
}
return math.Float64frombits(uint64(0x7ff8000000000000))
a:return float64(0)
f:t= *(*int32)(unsafe.Add(a,_consts[166]))
u= *(*int32)(unsafe.Add(a,_consts[167]))
m.T0[u].(func(*base.Module,int32,int32,int32))(m,t,9722535,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=c
f=l
goto b
g:H= *_f64(a,uint32(g)+8)
x= *_i32(a,uint32(g)+4)
y= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[y].(func(*base.Module,int32))(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
n=base.F64_add(H,base.F64_mul(base.F64_convert_i32_s(x),float64(86400)))
goto h
i:return math.Float64frombits(uint64(0x7ff8000000000000))
}
func Fn37449(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var o,g,p,h,i,q,r,c,v,j,s,k,w,l,t,u int32
var b,d,x,y,n,f,z int32
var A,e int64
o=0
A= *_i64(a,uint32(l0)+48)
if uint64(A)<=uint64(l1){goto d
}
p= *_i32(a,uint32(l0)+24)
if p&2!=0{goto e
}
if p&8!=0{goto f
}
if l2==0{s=1
goto g
}
q=26754544
if 4294967293<uint32(l2){c=q
goto a
}
if l2&65535==8{c=q
goto a
}
r=l2&65535
switch r-12{case 0:c=26754556
goto a
case 1:j=o
goto b
case 2:goto h
default:}
switch r-93{case 0:goto i
default:j=o
case 2:goto j
}
b:s=j
g:if s==0{goto k
}
w= *_i32(a,uint32(l0)+64)
l=w+base.I32_wrap_i64(l1)<<4
t= *_i32(a,uint32(l)+4)
if t!=0{f=t
goto c
}
u= *_i32(a,uint32(l))
b=Fn38022(m,104)
a=m.M
if b!=0{goto l
}
m: *_i32(a,uint32(l)+4)=b
if b!=0{f=b
goto c
}
n=l0+8
if n!=0{goto n
}
o:return-1
d:g=l0+8
if g!=0{goto p
}
q:return-1
p: *_i32(a,uint32(g)+4)=0
*_i32(a,uint32(g))=18
goto q
e:h=l0+8
if h!=0{goto r
}
s:return-1
r: *_i32(a,uint32(h)+4)=0
*_i32(a,uint32(h))=25
goto s
f:i=l0+8
if i!=0{goto t
}
u:return-1
t: *_i32(a,uint32(i)+4)=0
*_i32(a,uint32(i))=34
goto u
a:v= *_i32(a,uint32(c+4))
j=base.B2i32(v!=0)
goto b
i:c=26754592
goto a
j:c=26754580
goto a
h:c=26754568
goto a
k:k=l0+8
if k!=0{goto v
}
w:return-1
v: *_i32(a,uint32(k)+4)=0
*_i32(a,uint32(k))=16
goto w
c: *_i32(a,uint32(f)+16)=l2
*_i32(a,uint32(f)+80)=l3&65535
z= *_i32(a,uint32(f))
*_i32(a,uint32(f))=z|1
return 0
l:if u!=0{goto x
}
e=0
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)= -1
d=0
*_u16(a,uint32(b)+12)=uint16(d)
*_i32(a,uint32(b)+8)=656191
x=1
*_u16(a,uint32(b)+6)=uint16(x)
*_u8(a,uint32(b)+4)=uint8(d)
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+56)=e
*_u16(a,uint32(b)+64)=uint16(d)
*_i32(a,uint32(b)+88)=d
*_u16(a,uint32(b)+84)=uint16(d)
*_i32(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=e
*_i32(a,uint32(b)+68)= -2118778880
y:y=1
*_u8(a,uint32(b)+5)=uint8(y)
*_i32(a,uint32(b))=0
goto m
x:base.MemoryCopy(m,b,u,int32(104))
goto y
n: *_i32(a,uint32(n)+4)=0
*_i32(a,uint32(n))=14
goto o
}
func Fn37902(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,f,g,h,l,n,o,i,j,p,q,r,d,e,s,t int32
var u,v,c,k int32
a=l1
if l0==0{goto b
}
if l0!=0{goto c
}
k=1
d:return k
b:return 0
c:if uint32(a)<=127{goto e
}
f= *(*int32)(unsafe.Add(b,_consts[53]))
if f!=0{goto f
}
g=28255024
*(*int32)(unsafe.Add(b,_consts[53]))=g
h=g
g:l= *(*int32)(unsafe.Add(b,uint32(h)))
if l==0{goto h
}
if uint32(a)<=2047{goto i
}
if base.B2i32(a&-8192!=57344)&base.B2i32(55296<=uint32(a))==0{goto j
}
if uint32(a-65536)<=1048575{goto k
}
*(*int32)(unsafe.Add(b,_consts[9]))=25
l:c= -1
a:k=c
goto d
e: *(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(a)
c=1
goto a
f:h=f
goto g
h:if a&-128==57216{*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(a)
c=1
goto a
}
*(*int32)(unsafe.Add(b,_consts[9]))=25
goto l
i:n=a&63|128
*(*uint8)(unsafe.Add(b,uint32(l0)+1))=uint8(n)
o=int32(uint32(a)>>6)|192
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(o)
c=2
goto a
j:i=63
j=128
p=a&i|j
*(*uint8)(unsafe.Add(b,uint32(l0)+2))=uint8(p)
q=int32(uint32(a)>>12)|224
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(q)
r=int32(uint32(a)>>6)&i|j
*(*uint8)(unsafe.Add(b,uint32(l0)+1))=uint8(r)
c=3
goto a
k:d=63
e=128
s=a&d|e
*(*uint8)(unsafe.Add(b,uint32(l0)+3))=uint8(s)
t=int32(uint32(a)>>18)|240
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(t)
u=int32(uint32(a)>>6)&d|e
*(*uint8)(unsafe.Add(b,uint32(l0)+2))=uint8(u)
v=int32(uint32(a)>>12)&d|e
*(*uint8)(unsafe.Add(b,uint32(l0)+1))=uint8(v)
c=4
goto a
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
