//go:build !arm64 && !amd64

package p240
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p239"
"math"
"unsafe"
)
func Fn749(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,e,c,f,l,n,o,b,g,h,i,p,q,r,s int32
var d int32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto d
}
e= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(e-68))
if c==0{goto e
}
n=int32(*_u8(a,uint32(e-72)))
if n==1{goto f
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
return
d:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
e:f=0
Fn13876(m,f,9048417,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
f:o=m.G0
b=o-32
m.G0=b
g=7
if c==0{d=g
goto b
}
h=int32(*_u8(a,uint32(c)+97))
switch h-109{case 0,9:goto c
case 1,2,3,4,5,6,7,8:goto g
default:}
if h==186{goto c
}
g: *_i32(a,uint32(b)+16)=9018971
i=21
Fn22847(m,i,8657264,b+16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=190223
*_i32(a,uint32(b))=8900726
Fn22847(m,21,9158234,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=i
b:m.G0=b+32
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
return
c:r=int32(*_u8(a,uint32(c)+87))
if r!=0{d=g
goto b
}
s= *_i32(a,uint32(c)+64)
d=s
goto b
}
func Fn820(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,e,o,c,p,q,f,r int32
var g,d,h int64
i=m.G0
b=i-48
m.G0=b
*_i64(a,uint32(b)+32)= -1
*_i64(a,uint32(b)+24)=0
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b)+8)=b+32
k=Fn11538(m,j,8784359,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto b
}
g= *_i64(a,uint32(b)+32)
if uint64(g-10)<=18446744073709551604{goto d
}
d= *_i64(a,uint32(b)+24)
h=d-15
if 16<uint64(h){goto e
}
switch base.I32_wrap_i64(h)-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto c
default:}
f:e= *_i32(a,uint32(b)+44)
o= *_i32(a,uint32(e)+16)
c=Fn821(m,e+20,o,base.I32_wrap_i64(d),base.I32_wrap_i64(g))
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{goto g
}
*_i32(a,uint32(l1))=c
q= *_i32(a,uint32(c)+4)
if q&64!=0{goto h
}
f=262
i: *_i32(a,uint32(l1)+8)=f
b:m.G0=b+48
return
a:return
d:Fn11511(m,3,9365136,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
c:Fn11511(m,2,9292424,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:if d== -15{goto f
}
goto c
g: *_i32(a,uint32(l1)+8)=2
goto b
h:f=6
goto i
}
func Fn824(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,e,o,c,p,q,f,r int32
var g,d,h int64
i=m.G0
b=i-48
m.G0=b
*_i64(a,uint32(b)+32)= -1
*_i64(a,uint32(b)+24)= -15
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b)+8)=b+24
k=Fn11538(m,j,8792716,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto b
}
g= *_i64(a,uint32(b)+32)
if uint64(g-10)<=18446744073709551604{goto d
}
d= *_i64(a,uint32(b)+24)
h=d-15
if 16<uint64(h){goto e
}
switch base.I32_wrap_i64(h)-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto c
default:}
f:e= *_i32(a,uint32(b)+44)
o= *_i32(a,uint32(e)+16)
c=Fn821(m,e+20,o,base.I32_wrap_i64(d),base.I32_wrap_i64(g))
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{goto g
}
*_i32(a,uint32(l1))=c
q= *_i32(a,uint32(c)+4)
if q&64!=0{goto h
}
f=262
i: *_i32(a,uint32(l1)+8)=f
b:m.G0=b+48
return
a:return
d:Fn11511(m,2,9365136,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
c:Fn11511(m,3,9292424,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:if d== -15{goto f
}
goto c
g: *_i32(a,uint32(l1)+8)=2
goto b
h:f=6
goto i
}
func Fn825(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,e,o,c,p,q,f,r int32
var g,d,h int64
i=m.G0
b=i-48
m.G0=b
*_i64(a,uint32(b)+32)= -1
*_i64(a,uint32(b)+24)=31
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b)+8)=b+24
k=Fn11538(m,j,8792716,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto b
}
g= *_i64(a,uint32(b)+32)
if uint64(g-10)<=18446744073709551604{goto d
}
d= *_i64(a,uint32(b)+24)
h=d-15
if 16<uint64(h){goto e
}
switch base.I32_wrap_i64(h)-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto c
default:}
f:e= *_i32(a,uint32(b)+44)
o= *_i32(a,uint32(e)+16)
c=Fn821(m,e+20,o,base.I32_wrap_i64(d),base.I32_wrap_i64(g))
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{goto g
}
*_i32(a,uint32(l1))=c
q= *_i32(a,uint32(c)+4)
if q&64!=0{goto h
}
f=262
i: *_i32(a,uint32(l1)+8)=f
b:m.G0=b+48
return
a:return
d:Fn11511(m,2,9365136,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
c:Fn11511(m,3,9292424,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:if d== -15{goto f
}
goto c
g: *_i32(a,uint32(l1)+8)=2
goto b
h:f=6
goto i
}
func Fn826(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,e,o,c,p,q,f,r int32
var g,d,h int64
i=m.G0
b=i-48
m.G0=b
*_i64(a,uint32(b)+32)= -1
*_i64(a,uint32(b)+24)=15
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b)+8)=b+24
k=Fn11538(m,j,8792716,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto b
}
g= *_i64(a,uint32(b)+32)
if uint64(g-10)<=18446744073709551604{goto d
}
d= *_i64(a,uint32(b)+24)
h=d-15
if 16<uint64(h){goto e
}
switch base.I32_wrap_i64(h)-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto c
default:}
f:e= *_i32(a,uint32(b)+44)
o= *_i32(a,uint32(e)+16)
c=Fn821(m,e+20,o,base.I32_wrap_i64(d),base.I32_wrap_i64(g))
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c==0{goto g
}
*_i32(a,uint32(l1))=c
q= *_i32(a,uint32(c)+4)
if q&64!=0{goto h
}
f=262
i: *_i32(a,uint32(l1)+8)=f
b:m.G0=b+48
return
a:return
d:Fn11511(m,2,9365136,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
c:Fn11511(m,3,9292424,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:if d== -15{goto f
}
goto c
g: *_i32(a,uint32(l1)+8)=2
goto b
h:f=6
goto i
}
func Fn932(m*base.Module,l0 int32){a:=m.M
var i,b,j,d,k,l,n,o,p,q,c,r,s,t,e,f int32
var g,h,u,v int32
_,_=l,t
i=m.G0
b=i-144
m.G0=b
j=Fn14121(m,l0,0,b+8)
a=m.M
if j!=0{goto a
}
d= *_i32(a,uint32(b)+8)
if d==532{goto a
}
if uint32(d-2)<=4294967292{goto c
}
base.MemoryFill(m,b+12,int32(0),int32(128))
*_i32(a,uint32(b)+140)= -2147483648
d: *_i32(a,uint32(b)+8)=532
h=0
u=Fn14121(m,l0,b+8,h)
a=m.M
if h<=u{goto a
}
*_i32(a,uint32(b))=l0
Fn10898(m,0,2,9097915,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
a:m.G0=b+144
return
c:k= *_i32(a,uint32(b)+140)
l=27970184
n= *(*int32)(unsafe.Add(a,_consts[0]))
o= *(*int32)(unsafe.Add(a,_consts[1]))
p=Fn11469(m,n,o<<2+4)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[0]))=p
c=Fn11413(m,12)
a=m.M
r=m.ExcPending
if r==0{s= *(*int32)(unsafe.Add(a,_consts[0]))
t=27970180
e= *(*int32)(unsafe.Add(a,_consts[1]))
f=2
*_i32(a,uint32(s+e<<(uint(f)%32)))=c
g=1
*_i32(a,uint32(c)+4)=int32(uint32(k)>>(uint(f)%32))&g
*_i32(a,uint32(c))=l0
*(*int32)(unsafe.Add(a,_consts[1]))=e+g
*_i32(a,uint32(c)+8)=d
goto d
}
b:return
}
func Fn1144(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,j,k,l,n,o,p,b,c,q,r,d,s,t int32
var e,f,u,v int32
_,_=j,o
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j=28167376
k= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=1
if k!=0{goto b
}
e:b= *(*int32)(unsafe.Add(a,_consts[3]))
if b==0{goto a
}
c=b-1
*(*int32)(unsafe.Add(a,_consts[3]))=c
if c!=0{goto a
}
q=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if q!=0{goto f
}
g:e= *(*int32)(unsafe.Add(a,_consts[5]))
if e==0{goto a
}
f=e-1
*(*int32)(unsafe.Add(a,_consts[5]))=f
if f==0{}
a: *(*int32)(unsafe.Add(a,_consts[2]))=0
Fn13408(m,l1,l0)
a=m.M
u=m.ExcPending
if u!=0{goto h
}
v=m.G0
m.G0=v+32
return 0
d:base.Wasm_trap_unreachable()
for{}
b:l= *(*int32)(unsafe.Add(a,_consts[2]))
if l!=0{goto c
}
i:o=28167376
p= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[2]))=1
if p!=0{goto b
}
goto e
c:Fn37729(m)
a=m.M
n= *(*int32)(unsafe.Add(a,_consts[2]))
if n!=0{goto c
}
goto i
f:r= *(*int32)(unsafe.Add(a,_consts[6]))
d= *_i32(a,uint32(r)+20)
if d!=0{goto j
}
k:t=0
*(*uint8)(unsafe.Add(a,_consts[4]))=uint8(t)
goto g
j:m.T0[d].(func(*base.Module))(m)
a=m.M
s=m.ExcPending
if s==0{goto k
}
h:return 0
}
func Fn1257(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,j,k,l,n,o,p,d,c,q,e,f int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
b=i-384
m.G0=b
Fn13406(m,10398864,l1,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn13512(m,0,765,8482592,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[7]))=k
base.MemoryFill(m,b+8,int32(0),int32(376))
n= *(*int32)(unsafe.Add(a,_consts[8]))
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,8724267,14,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=o
c=Fn11597(m,b+8,d,536879136)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[9]))=c
*_i32(a,uint32(c)+292)=766
e=27971240
*_i32(a,uint32(c)+280)=e
base.MemoryCopy(m,e,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[10]))=767
*(*int32)(unsafe.Add(a,_consts[11]))=768
*(*int32)(unsafe.Add(a,_consts[12]))=8
*(*int32)(unsafe.Add(a,_consts[13]))=207
*(*int32)(unsafe.Add(a,_consts[14]))=769
f=0
*(*int32)(unsafe.Add(a,_consts[15]))=f
m.G0=b+384
return f
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn1533(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,j,k,l,n,o,p,q,r,d,s,e,f,g,t int32
var u,v,h,w,x,y,z,A,B,i int32
var C int64
_,_=y,A
c=m.G0
b=c+ -64
m.G0=b
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=c+ -4
*_i32(a,uint32(b)+16)=c+ -8
k=Fn11538(m,j,8696614,c+-48)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
n= *_i32(a,uint32(b)+60)
if n==0{goto c
}
p= *_i32(a,uint32(b)+56)
q=Fn419(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=Fn11241(m,p,9136329,8,0,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if d==0{goto d
}
e= *_i32(a,uint32(l0)+16)
f=e-16
g= *_i32(a,uint32(f))
if g==0{goto e
}
h= *_i32(a,uint32(g))
*_i32(a,uint32(b)+52)=835
*_i32(a,uint32(b)+48)=d
w=Fn1535(m,c+-40,f,h,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto f
}
C= *_i64(a,uint32(d)+120)
A=Fn11207(m,d,3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i64(a,uint32(l1))=C
i=4
g: *_i32(a,uint32(l1)+8)=i
b:m.G0=b- -64
return
a:return
c:Fn11516(m,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:t= *_i32(a,uint32(e)+16)
u= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b))=u
Fn13876(m,0,9202913,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f:y=Fn11207(m,d,3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=2
goto g
}
func Fn1743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,z,A,b,o,d,B,p,i,C,q,j,r,e,f,s int32
var D,E,t,k,u,l,g,F,h,G,v,H,I,J,K,L int32
var N,O,w,P,Q,R,c int32
var x,S,T,n,U int64
_=S
y=m.G0
z=m.G4
if y-z<65536{goto h
}
A=m.G0
b=A-16
m.G0=b
o=l0-8
d= *_i32(a,uint32(o))
if d==0{goto d
}
if l3==0{goto e
}
B= *_i32(a,uint32(l3))
if B!=d{goto e
}
p= *_i32(a,uint32(l3)+4)
if p!=0{v=p
goto i
}
e:x= *_i64(a,uint32(l1)+8)
if x==0{goto j
}
n=x
k:i= *_i32(a,uint32(d)+16)
C= *_i32(a,uint32(d)+12)
q= *_i32(a,uint32(i+(C|base.I32_wrap_i64(n))<<2))
if q== -1{goto l
}
j=q+i
r= *_i32(a,uint32(j)+24)
if r==l1{l=j
goto f
}
e=j
f=r
m:U= *_i64(a,uint32(e)+16)
if U!=n{goto c
}
if f==0{goto c
}
s= *_i32(a,uint32(f)+16)
D= *_i32(a,uint32(l1)+16)
if s!=D{goto c
}
E=Fn37983(m,f+20,l1+20,s)
a=m.M
if E==0{l=e
goto f
}
c:t= *_i32(a,uint32(e)+12)
if t== -1{goto n
}
k=t+i
u= *_i32(a,uint32(k)+24)
if u!=l1{e=k
f=u
goto m
}
l=k
f:g=l
g:if g!=0{goto o
}
h=0
p:if l3!=0{goto q
}
r:if h==0{goto d
}
v=h
i:if l2==2{goto s
}
H= *_i32(a,uint32(v))
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,l0-16,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto t
}
switch l2{case 0:goto u
case 1:goto v
default:w=0
}
w:Fn13803(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=w
b:m.G0=b+16
return c
h:base.Wasm_trap_unreachable()
for{}
d:Q=Fn13588(m,l0,l1,l2,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=base.B2i32(Q!=0)
goto b
j:S=Fn13772(m,l1)
a=m.M
T= *_i64(a,uint32(l1)+8)
n=T
goto k
l:g=0
goto g
n:g=0
goto g
o:F= *_i32(a,uint32(g))
h=F
goto p
q:G= *_i32(a,uint32(o))
*_i32(a,uint32(l3)+8)=0
*_i32(a,uint32(l3)+4)=h
*_i32(a,uint32(l3))=G
goto r
s:c=1
goto b
a:return 0
t:c=0
goto b
u:O=int32(*_u8(a,uint32(b)+8))
w=base.B2i32(O!=1)
goto w
v:K=Fn13668(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn13803(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=K
goto b
}
func Fn1766(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,d,n,f,o,g,h,p,q,e int32
var b float64
var i,r,s,j int64
k=m.G0
c=k-16
m.G0=c
l=int32(*_u8(a,uint32(l0)+8))
switch l-4{case 0:goto d
default:case 2:goto e
}
s=Fn13641(m,l0,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
j=s
f: *_i64(a,uint32(l1))=j
a:e=0
c:m.G0=c+16
return e
d:r= *_i64(a,uint32(l0))
j=r
goto f
e:d= *_i32(a,uint32(l0))
n=int32(*_i8(a,uint32(d)+20))
if 58<=n{goto g
}
f=1
o= *_i32(a,uint32(d)+16)
g=0
h=Fn13637(m,d+20,o,l1,c+8,f,g,g)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if h==5{goto h
}
if h!=0{goto a
}
e=f
goto c
g:e=1
goto c
b:return 0
h:b= *_f64(a,uint32(c)+8)
if 18437736874454810623<uint64(base.I64_reinterpret_f64(b)<<1){goto i
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto j
}
*_i64(a,uint32(l1))=base.I64_trunc_sat_f64_s(b)
goto a
i: *_i64(a,uint32(l1))=0
goto a
j:if base.F64_gt(b,float64(0))!=0{goto k
}
i=int64(-9223372036854775807-1)
l: *_i64(a,uint32(l1))=i
goto a
k:i=9223372036854775807
goto l
}
func Fn1892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,n,b,o,p,d,e,q,c,r,s,h,f,i,t,j int32
var u,k,v,w,x,y,z,l int32
g=0
n=m.G0
b=n-48
m.G0=b
o=int32(*_u8(a,uint32(l1)+4))
if o==1{goto c
}
l=g
d:m.G0=b+48
return l
c:p= *_i32(a,uint32(l2)+4)
d=p
e=g
e:q= *_i32(a,uint32(l0)+4)
c=Fn3761(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(c)+8)=1
*_i32(a,uint32(c)+12)=d
if e!=0{goto f
}
g:s= *_i32(a,uint32(d)+4)
if s==1{goto h
}
b:f=0
*_i32(a,uint32(l0)+20)=f
*_i32(a,uint32(c)+16)=l1
*_i32(a,uint32(l0))=1239
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=c
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+28)=f
*_u8(a,uint32(b)+44)=uint8(f)
*_i32(a,uint32(b)+20)=l3
*_i32(a,uint32(b)+16)=876
*_i32(a,uint32(l0)+12)=b+8
*_i32(a,uint32(b)+24)=l1
i=c
i:t= *_i32(a,uint32(l0))
j=m.T0[t].(func(*base.Module,int32,int32)int32)(m,l0,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if j!=0{i=j
goto i
}
k= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+32)=k
*_i32(a,uint32(b)+8)=k
v= *_i32(a,uint32(l0)+20)
w= *_i32(a,uint32(l0)+4)
Fn3759(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+8)
Fn3759(m,y)
a=m.M
z=m.ExcPending
if z==0{l=v
goto d
}
a:return 0
f: *_i32(a,uint32(c)+24)=e
*_i32(a,uint32(e)+20)=c
goto g
h:h= *_i32(a,uint32(d)+44)
if h!=0{d=h
e=c
goto e
}
goto b
goto b
}
func Fn2011(m*base.Module,l0 int32)int32{a:=m.M
var c,j,d,e,k,l,b,n,f,g,o,p,h,q,r,s int32
var i,t int32
var u,v,w,x,y,z,A,B int64
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(c)+12)
d=1
*_i32(a,uint32(c)+12)=j+d
e= *(*int32)(unsafe.Add(a,_consts[16]))
k= *_i32(a,uint32(e)+24)
l= *_i32(a,uint32(e)+16)
b=Fn11462(m,(k-int32(uint32(l^-1)>>30)&d)<<4+128)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
f=80
base.MemoryFill(m,b,int32(0),f)
g=b+f
o= *(*int32)(unsafe.Add(a,_consts[16]))
Fn13598(m,g,o)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(b))=c
*_i32(a,uint32(b)+100)=27975048
h=int32(*_u8(a,uint32(l0)+76))
*_u8(a,uint32(b)+76)=uint8(h)
if h!=1{goto a
}
u= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+48)=u
v= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=v
w= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=w
x= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=x
y= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=y
z= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=z
A= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(b)+56)=A
B= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(b)+64)=B
q= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+72)=q
r= *_i32(a,uint32(b)+8)
if r==0{goto a
}
s=int32(*_u8(a,uint32(b)+25))
if s==0{goto a
}
i= *_i32(a,uint32(b)+16)
t= *_i32(a,uint32(i))
*_i32(a,uint32(i))=t+1
a:return g
b:return 0
}
func Fn2018(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,b,d,n,e,o,f,p,q,c,r,g,s,t,h,i int32
var u,v,w,x,y,z,j,A,B,C,D,E,F,k int32
l=m.G0
b=l-16
m.G0=b
d=Fn1958(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+8)=l2
e=Fn9432(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+12)=e
f= *(*int32)(unsafe.Add(a,_consts[17]))
p= *_i32(a,uint32(f)+24)
q= *_i32(a,uint32(f)+16)
c=Fn11462(m,(p-int32(uint32(q^-1)>>30)&1)<<4+56)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i64(a,uint32(c))=0
g=c+8
s= *(*int32)(unsafe.Add(a,_consts[17]))
Fn13598(m,g,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(c))=d
*_i32(a,uint32(c)+28)=27974736
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=g
if l3!=0{goto b
}
j=e
c:Fn9433(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k=0
d:m.G0=b+16
return k
a:return 0
e:Fn1972(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+12)
Fn9433(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[18]))
Fn1920(m,E,9146344,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k= -1
goto d
b:h=l2+l3
f:i=Fn9439(m,b+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn9440(m,i,b+8,h,b+12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto e
}
Fn1961(m,d,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+8)
if y!=h{goto f
}
z= *_i32(a,uint32(b)+12)
j=z
goto c
}
func Fn2560(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,l,z,c,A,d,b,B,C,e,D,n,E,h,i,o int32
var p,q,f,r,g,s,F,j,G,t,u,v,H,w,I,J int32
var K,k,L,x,N int32
y= *_i32(a,uint32(l0)+28)
if y!=2{goto e
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[19]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto f
}
j=b
g:if j!=0{goto h
}
Fn11503(m,9,1,0,18,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
e:l=2
Fn11502(m,l,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
A=m.ExcPending
if A==0{return
}
a:return
b:L= *_i32(a,uint32(d))
x= *_i32(a,uint32(L-8))
N= *_i32(a,uint32(x)+uint32(_consts[20]))
if N!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=3
return
k:k=0
goto b
h:J= *_i32(a,uint32(j)+4)
Fn11503(m,3,1,J+20,0,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return
c:t=int32(*_u8(a,uint32(l0)+72))
if t==3{k=1
goto b
}
if t==2{goto k
}
u=l0- -64
v=Fn11523(m,u,2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if v==2{goto l
}
k=base.B2i32(v!=0)
goto b
f:if b==0{goto c
}
C= *_i32(a,uint32(d))
e= *_i32(a,uint32(C)+16)
if e==b{goto c
}
D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto m
}
q=e
n:f= *_i32(a,uint32(q)+8)
r=base.B2i32(f==b)
if f==b{g=r
goto d
}
if f!=0{q=f
goto n
}
g=r
d:s=g
o:if s!=0{goto c
}
F= *(*int32)(unsafe.Add(a,_consts[19]))
j=F
goto g
m:n= *_i32(a,uint32(e)+312)
if n==0{goto p
}
E= *_i32(a,uint32(e)+328)
h=E
i=n-1
q:o= *_i32(a,uint32(h))
p=base.B2i32(o==b)
if o==b{g=p
goto d
}
if i!=0{h=h+4
i=i-1
goto q
}
g=p
goto d
p:s=0
goto o
l:w=2
Fn11503(m,9,w,0,w,u)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
i: *_i32(a,uint32(x)+uint32(_consts[21]))=k
goto j
}
func Fn3118(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,j,b,k,l,n,o,g,p,q,r,c,d,s,h,t int32
var u,i,v,w,x,e,y,z,A,B int32
f=0
j=m.G0
b=j-48
m.G0=b
*_i32(a,uint32(b)+28)=f
Fn3096(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+12)=b+32
if n==8{goto c
}
g=0
d:p=Fn11539(m,l,g,8796769,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+28)
c= *_i32(a,uint32(r))
d=c-16
Fn3096(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h= *_i32(a,uint32(c-8))
if h==0{goto e
}
w= *_i32(a,uint32(b)+40)
x= *_i32(a,uint32(b)+32)
e=c-12
Fn33797(m,h,w,x,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[23]))=z
A= *_i32(a,uint32(e))
if 0<A{goto f
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+48
return
a:return
c:g=l0+16
goto d
e:t= *_i32(a,uint32(c-12))
*(*int32)(unsafe.Add(a,_consts[23]))=t
Fn3104(m,d,9022530)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
Fn13876(m,i,9022530,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f:Fn3104(m,d,8884060)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3120(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,b,f,n,o,p,q,g,r,s,t,e,h,u int32
var c,v,w,i,x,y,z,d,A,B,C int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
b=l-32
m.G0=b
f=0
*_i32(a,uint32(b)+20)=f
Fn3096(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if p==8{goto e
}
g=0
f:r=Fn11539(m,o,g,8805101,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
t= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(t))
h=e-16
Fn3096(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c= *_i32(a,uint32(e-8))
if c==0{goto g
}
y= *_i32(a,uint32(b)+24)
z=m.G0
d=z-16
m.G0=d
*_i32(a,uint32(d)+12)=0
if c!=0{goto h
}
c:m.G0=d+16
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:g=l0+16
goto f
g:v= *_i32(a,uint32(e-12))
*(*int32)(unsafe.Add(a,_consts[23]))=v
Fn3104(m,h,9022530)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=0
Fn13876(m,i,9022530,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:A= *_i32(a,uint32(c))
B= *_i32(a,uint32(A)+92)
m.T0[B].(func(*base.Module,int32,int32,int32,int32))(m,c,5,y,d+12)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
goto c
}
func Fn3197(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,d,p,q,r,g,e,s,t,h,u,i,v,w,b,x int32
var c,j,k,y,z,A,B,C,f,D,l,E,n int32
o=m.G0
d=o-16
m.G0=d
*_i32(a,uint32(d)+12)=0
p=Fn35037(m,d+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*(*uint16)(unsafe.Add(a,_consts[24])))
if p!=0{goto c
}
g=0
d:e=g&65535
m.G0=d+16
s= *_i32(a,uint32(l0)+28)
if s!=0{goto e
}
h=0
Fn3096(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=Fn13257(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=i
Fn13263(m,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<e{goto f
}
g:return
a:return
c:g=r
goto d
e:Fn11501(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
f:b=h
h:x=m.G0
c=x-16
m.G0=c
if uint32(b)<=65535{goto i
}
j:l=0
k:m.G0=c+16
Fn11571(m,l1,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=b+1
if e!=n{b=n
goto h
}
goto g
i:j=0
*_i32(a,uint32(c)+12)=j
k=c+12
y=Fn35037(m,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{f=j
goto b
}
A=int32(*(*uint16)(unsafe.Add(a,_consts[24])))
if uint32(b)<uint32(A){goto l
}
*_i32(a,uint32(k))=8
f=0
b:D= *_i32(a,uint32(c)+12)
if D<=0{l=f
goto k
}
goto j
l:B= *(*int32)(unsafe.Add(a,_consts[25]))
C= *_i32(a,uint32(B+b<<2))
f=C
goto b
}
func Fn3356(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,b,d,p,q,r,e,f,s,t,u,v,g,w int32
var x,h,y,z,i,A,c,j,B,C,D,E,F,G,k int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
b=o-32
m.G0=b
d=0
*_i32(a,uint32(b)+24)=d
Fn3096(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
e= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+8)=b+28
if r==8{goto d
}
f=0
e:s=Fn11539(m,q,f,9241041,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(b)+28)
v= *_i32(a,uint32(u))
g=v-8
w= *_i32(a,uint32(g))
if w==0{goto f
}
z= *_i32(a,uint32(b)+24)
i= *_i32(a,uint32(z))
Fn3096(m,i-16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c= *_i32(a,uint32(i-8))
if c==0{goto g
}
C= *_i32(a,uint32(g))
D= *_i32(a,uint32(c))
E= *_i32(a,uint32(D)+20)
F=m.T0[E].(func(*base.Module,int32,int32)int32)(m,c,C)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto h
}
k=2
i: *_i32(a,uint32(l1)+8)=k
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:f=l0+16
goto e
f:x=int32(*_u8(a,uint32(l0)+24))
if x==8{goto j
}
h=2
k:Fn11514(m,0,h,9022213,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:h=1
goto k
g:j=0
Fn13876(m,j,8684739,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
h:k=3
goto i
}
func Fn3438(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,s,b,t,e,f,u,g,d,h,i,j,v,k,l,n int32
var o,w,p,x,y,q,r,z,A,B,C,D,E,F,G,H int32
_=C
c=0
s=m.G0
b=s-48
m.G0=b
*_i32(a,uint32(b)+44)=c
Fn3096(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e= *_i32(a,uint32(l0)+28)
if 2<=uint32(e){goto f
}
if e==0{goto b
}
d=l0+48
h=int32(*_u8(a,uint32(l0)+56))
if h==6{goto g
}
i=1
if h==i{goto b
}
j=Fn11520(m,d,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if j!=0{q=j
goto c
}
k=9
l=i
n=d
o=5
h:Fn11503(m,k,l,0,o,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:m.G0=b+48
return
a:return
e:Fn34412(m,b+8,r)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn34208(m,b+8,2,b+44)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn34397(m,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+44)
*(*int32)(unsafe.Add(a,_consts[23]))=E
F= *_i32(a,uint32(b)+44)
if 0<F{goto i
}
Fn3422(m,l1,A,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
c:r=q+20
goto e
b:x=Fn3107(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
r=x
goto e
g:p= *_i32(a,uint32(d))
if p!=0{q=p
goto c
}
goto b
f:f=1
Fn11502(m,0,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
k=f
l=g
n=c
o=g
goto h
i:Fn3097(m,0,8641501)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto d
}
func Fn3441(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,s,b,t,e,f,u,g,d,h,i,j,v,k,l,n int32
var o,w,p,x,y,q,r,z,A,B,C,D,E,F,G,H int32
_=C
c=0
s=m.G0
b=s-48
m.G0=b
*_i32(a,uint32(b)+44)=c
Fn3096(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e= *_i32(a,uint32(l0)+28)
if 2<=uint32(e){goto f
}
if e==0{goto b
}
d=l0+48
h=int32(*_u8(a,uint32(l0)+56))
if h==6{goto g
}
i=1
if h==i{goto b
}
j=Fn11520(m,d,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if j!=0{q=j
goto c
}
k=9
l=i
n=d
o=5
h:Fn11503(m,k,l,0,o,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:m.G0=b+48
return
a:return
e:Fn34412(m,b+8,r)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn34208(m,b+8,4,b+44)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn34397(m,b+8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+44)
*(*int32)(unsafe.Add(a,_consts[23]))=E
F= *_i32(a,uint32(b)+44)
if 0<F{goto i
}
Fn3422(m,l1,A,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto d
c:r=q+20
goto e
b:x=Fn3107(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
r=x
goto e
g:p= *_i32(a,uint32(d))
if p!=0{q=p
goto c
}
goto b
f:f=1
Fn11502(m,0,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
k=f
l=g
n=c
o=g
goto h
i:Fn3097(m,0,8641501)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto d
}
func Fn3492(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,w,b,x,h,i,y,d,z,A,j,k,B,e,C,f int32
var D,l,E,F,n,o,p,q,r,s,t,G,H,I int32
var u,v,J,g int64
c=0
u=0
w=m.G0
b=w-16
m.G0=b
*_i64(a,uint32(b)+8)=u
Fn3096(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h= *_i32(a,uint32(l0)+28)
if uint32(h-3)<=4294967293{goto e
}
d=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto f
}
j=1
k=Fn11520(m,d,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if k!=0{e=k
goto c
}
n=d
o=j
p=4
g:q=9
r=n
s=p
t=o
h:Fn11503(m,q,t,0,s,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d:m.G0=b+16
return
a:return
b:H=Fn3493(m,e+20,C,g,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!= -1{goto d
}
*_i32(a,uint32(l1)+8)=1
goto d
i:J= *_i64(a,uint32(b)+8)
g=J
goto b
e:i=1
Fn11502(m,i,2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
q=i
r=c
s=c
t=c
goto h
c:C= *_i32(a,uint32(e)+16)
if h==1{goto j
}
f=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D==4{goto k
}
l=2
E=Fn11526(m,f,b+8,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto i
}
n=f
o=l
p=0
goto g
f:A= *_i32(a,uint32(d))
e=A
goto c
j:g=u
goto b
k:v= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=v
g=v
goto b
}
func Fn3554(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,e,n,o,p,f,q,r,s,t,g,u,v,w int32
var x,h,c,d,y,i,z,j int32
var A int64
k=m.G0
b=k-16
m.G0=b
l=int32(*_u8(a,uint32(l0)+104))
if l!=0{goto b
}
*_i32(a,uint32(b)+12)=0
e= *_i32(a,uint32(l0)+80)
n= *_i32(a,uint32(e)+8)
o= *_i32(a,uint32(l0)+120)
p= *_i32(a,uint32(e)+12)
f=Fn35653(m,n,o,p,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(e)+12)=f
r= *_i32(a,uint32(b)+12)
if r<=0{goto c
}
*_i32(a,uint32(l0)+104)=0
b:x=int32(*_u8(a,uint32(l0)+84))
if x==1{goto d
}
A= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l1))=A
j=4
e: *_i32(a,uint32(l1)+8)=j
m.G0=b+16
return
a:return
c:s=int32(*_u8(a,uint32(l0)+84))
if s==1{goto f
}
g:Fn3558(m,l0+96,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f:if f==0{goto h
}
t= *_i32(a,uint32(f))
g=t
i:u=Fn11471(m,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+112)=u
goto g
h:g=0
goto i
d:h= *_i32(a,uint32(l0)+112)
c=Fn37997(m,h)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if c!=0{goto j
}
k: *_i32(a,uint32(l1))=d
z=0
*_u8(a,uint32(c+i))=uint8(z)
j=262
goto e
j:base.MemoryCopy(m,i,h,c)
goto k
}
func Fn3690(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,n,o,p,q,f,g,r,s,t,u,e int32
var v,c,d,w,h,x,y int32
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0)+28)
k= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+4)=k
l= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
n=Fn11538(m,j,9241041,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto b
}
p= *_i32(a,uint32(b)+28)
q= *_i32(a,uint32(p))
f= *_i32(a,uint32(q-24))
if f==0{goto c
}
s= *_i32(a,uint32(b)+24)
t= *_i32(a,uint32(s))
u= *_i32(a,uint32(t-24))
e=Fn35947(m,f,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if e!=0{goto d
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
a:return
c:g=0
Fn13876(m,g,9048938,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
d:c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
x=0
*_u8(a,uint32(c+h))=uint8(x)
Fn35945(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
e:base.MemoryCopy(m,h,e,c)
goto f
}
func Fn3766(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,g,w,b,i,j,k,c,d,e,x,y,l,z,A,n int32
var B,C,o,D,E,h,p,f,q,F,G,r,s,t,u int32
if 17<=uint32(l3){goto a
}
if l3==0{t=l1
goto b
}
b=l1
c:i=3
j=l3&i
k=0
if uint32(i)<=uint32(l3-1){goto d
}
p=k
e:f=p
q=j
f:F=int32(*_u8(a,uint32(f+l2)))
G=int32(*_u8(a,uint32(F)+uint32(_consts[29])))
*_u8(a,uint32(f+b))=uint8(G)
r=1
s=q-r
if s!=0{f=f+r
q=s
goto f
}
g:t=b
b:u=0
*_u8(a,uint32(t+l3))=uint8(u)
return u
a:v= *_i32(a,uint32(l0)+4)
g=Fn3779(m,v,l3+1)
a=m.M
w=m.ExcPending
if w!=0{goto h
}
*_i32(a,uint32(l1))=g
if g!=0{b=g
goto c
}
return 2
h:return 0
d:c=k
i:d=c+b
e=c+l2
x=int32(*_u8(a,uint32(e)))
y=int32(*_u8(a,uint32(x)+uint32(_consts[29])))
*_u8(a,uint32(d))=uint8(y)
l=1
z=int32(*_u8(a,uint32(e+l)))
A=int32(*_u8(a,uint32(z)+uint32(_consts[29])))
*_u8(a,uint32(d+l))=uint8(A)
n=2
B=int32(*_u8(a,uint32(e+n)))
C=int32(*_u8(a,uint32(B)+uint32(_consts[29])))
*_u8(a,uint32(d+n))=uint8(C)
o=3
D=int32(*_u8(a,uint32(e+o)))
E=int32(*_u8(a,uint32(D)+uint32(_consts[29])))
*_u8(a,uint32(d+o))=uint8(E)
h=c+4
if l3&-4!=h{c=h
goto i
}
if j==0{goto g
}
p=h
goto e
}
func Fn3847(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,h,b,i,j,r,s,k,g,l,t,d,n,e,o int32
var u,p,v,q int32
f= *_i32(a,uint32(l0)+4)
if f==0{}else{if l1==f{}else{c= *_i32(a,uint32(f)+24)
h=511
b= *_i32(a,uint32(l1)+24)
i=261632
j=133955584
r= *_i32(a,uint32(l1)+8)
if r==0{g=c&h+b&h|(c&i+b&i|(c&j+b&j|b&-134217728))
}else{s= *_i32(a,uint32(l0)+12)
if s==1{g=b|c
}else{if uint32(b)<uint32(c){k=c
}else{k=b
}
g=k
}
}
*_i32(a,uint32(l1)+24)=g
}
}
l= *_i32(a,uint32(l0))
if l!=0{t= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(t)+28)=l
}else{}
*_i32(a,uint32(l0)+4)=l1
d=l1
for{n= *_i32(a,uint32(d)+16)
if n!=0{d=n
continue
}
break
break
}
*_i32(a,uint32(l0))=d
e= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l0)+8)=e
if e!=0{o= *_i32(a,uint32(e)+24)
u= *_i32(a,uint32(e))
if u==7{p=o*36+21373696
}else{p=o*36+21374400
}
v= *_i32(a,uint32(p)+16)
q=v
}else{q=0
}
*_i32(a,uint32(l0)+16)=q
*_i32(a,uint32(l0)+12)=1
return
}
func Fn3854(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,C,b,D,E,g,e,h,F,l,n,G,o,H,I,p int32
var J,K,i,d,L,N,O,q,P,Q,r,s,f,t,u,R int32
var S,v,w,j,T,k,x,U,V,y,W,X,Y,Z,aa,ab int32
var z,ac,ad,A,ae,B int32
c= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(c)+4)
b=Fn3826(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b==0{goto c
}
g= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(g)+4)
if e!=0{goto d
}
*_i32(a,uint32(g))=b
l=g
e: *_i32(a,uint32(l)+4)=b
n=8
*_i32(a,uint32(b))=n
G= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=1
*_i32(a,uint32(b)+4)=G
o=b+n
H= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(H)+4)
p=Fn3909(m,l1,o,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if p==0{goto f
}
B=p
g:return B
a:return 0
c:E=0
*_u8(a,uint32(l0)+160)=uint8(E)
*_i32(a,uint32(l0)+164)=2
return 1
d:h= *_i32(a,uint32(e)+40)
if h!=0{goto h
}
i: *_i32(a,uint32(b)+40)=h
*_i32(a,uint32(b)+44)=e
*_i32(a,uint32(e)+40)=b
F= *_i32(a,uint32(c)+4)
l=F
goto e
h: *_i32(a,uint32(h)+44)=b
goto i
f:K=21372704
i= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(b)+12)
L=int32(*_u8(a,uint32(i+d-1)))
N=int32(*_u8(a,uint32(L)+uint32(_consts[29])))
O=int32(*_u8(a,uint32(i)))
q=int32(*_u8(a,uint32(O)+uint32(_consts[29])))
P= *(*int32)(unsafe.Add(a,_consts[30]))
Q=base.I32_rem_u_s(N*(q*q)+d,P)
r=Q<<4
s= *_i32(a,uint32(r)+uint32(_consts[31]))
if s==0{goto b
}
f=r+21372720
t=s
j:u= *_i32(a,uint32(f)+8)
if d==u{goto k
}
if uint32(d)<uint32(u){goto b
}
l:S= *_i32(a,uint32(f)+12)
v=S<<4
w= *_i32(a,uint32(v)+uint32(_consts[32]))
if w!=0{f=K+v
t=w
goto j
}
b:j=0
m:if j!=0{goto n
}
k=0
o:if k==0{goto p
}
y= *_i32(a,uint32(k)+8)
if uint32(y-1)<=11{goto q
}
A=0
*_i32(a,uint32(b)+28)=A
*_i32(a,uint32(b)+24)=y
Fn3865(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
B=A
goto g
k:R=Fn3799(m,t,i,d)
a=m.M
if R==0{goto l
}
j=f
goto m
n:T= *_i32(a,uint32(j)+4)
k=T
goto o
p:x=12
*_i32(a,uint32(l0)+164)=x
U= *_i32(a,uint32(l0)+20)
V=1
*_u8(a,uint32(U)+51)=uint8(V)
return x
q:W= *_i32(a,uint32(l0)+132)
X= *_i32(a,uint32(o))
Y=Fn3806(m,W,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{z=12
*_i32(a,uint32(l0)+164)=z
ac= *_i32(a,uint32(l0)+20)
ad=1
*_u8(a,uint32(ac)+51)=uint8(ad)
return z
}
aa=0
*_u8(a,uint32(l0)+160)=uint8(aa)
*_i32(a,uint32(l0)+164)=2
ab= *_i32(a,uint32(l0)+164)
return ab
}
func Fn4155(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,q,r,s,c int64
var d,e,f,g,t,i,j,k,b,h,u,l,v int32
n= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l1)+40)=n
o= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l1)+32)=o
p= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l1)+24)=p
q= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l1)+16)=q
r= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l1)+8)=r
s= *_i64(a,uint32(l0))
*_i64(a,uint32(l1))=s
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(l0)+20)
if uint32(e)<=uint32(d){b=d
h=d
goto a
}
f=d
g=d
b:t=int32(*_u8(a,uint32(f)))
i=t-9
if 23<uint32(i){b=f
h=g
goto a
}
if int32(1)<<(uint(i)%32)&8388627==0{b=f
h=g
goto a
}
j=1
k=f+j
if k!=e{f=k
g=g+j
goto b
}
b=e
h=e
a: *_i32(a,uint32(l0)+16)=b
u= *_i32(a,uint32(l0))
l=u+(h-d)
*_i32(a,uint32(l0))=l
if b!=e{goto c
}
d:return 0
c:v= *_i32(a,uint32(l1)+16)
if v!=b{*_i32(a,uint32(l1)+20)=b
*_i32(a,uint32(l1)+4)=l
goto d
}
c=0
*_i64(a,uint32(l1)+40)=c
*_i64(a,uint32(l1)+32)=c
*_i64(a,uint32(l1)+24)=c
*_i64(a,uint32(l1)+16)=c
*_i64(a,uint32(l1)+8)=c
*_i64(a,uint32(l1))=c
return 0
}
func Fn4482(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var I,b,J,o,c,K,L,f,p,N,q,O,g,r,i,h int32
var s,t,j,u,P,k,v,w,x,y,z,d,A,B,C,l int32
var Q,R,S,T,U,D,E,F,V,n,W,X,G,H,Y,e int32
I=m.G0
b=I-160
m.G0=b
if l1!=0{goto h
}
J= *_i32(a,uint32(l0)+24)
o=J
i:c=Fn9250(m,o,3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(c)+16)
if L==0{E=0
goto d
}
f= -1
p=c+20
N= *(*int32)(unsafe.Add(a,_consts[33]))
q=Fn645(m,p,f,8,b+152,b+156,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if q!=0{E=q
goto d
}
g= *_i32(a,uint32(b)+152)
r=b+16
if 100<=g{goto j
}
if 0<=g{goto k
}
i=0-g
h=10253616
l:if i<=0{goto m
}
s=h
t=i
n:j=s
u=t+1
o:P=Fn37997(m,j)
a=m.M
k=P+j+1
v=int32(*_u8(a,uint32(k)))
if v!=0{goto p
}
q: *_i32(a,uint32(b))=p
R= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+4)=R
*_i32(a,uint32(b)+8)=b+16
Fn10898(m,0,2,8632110,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=int32(*_u8(a,uint32(c)+4))
if T&64!=0{e=f
goto b
}
U= *_i32(a,uint32(c))
D=U-1
*_i32(a,uint32(c))=D
if D==0{H=f
goto e
}
e=f
b:m.G0=b+160
return e
e:Fn11415(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e=H
goto b
d:F= *(*int32)(unsafe.Add(a,_consts[34]))
if F!=0{goto r
}
f:n=0
*(*int32)(unsafe.Add(a,_consts[34]))=E
W=int32(*_u8(a,uint32(c)+4))
if W&64!=0{e=n
goto b
}
X= *_i32(a,uint32(c))
G=X-1
*_i32(a,uint32(c))=G
if G!=0{e=n
goto b
}
H=n
goto e
h:o=l1
goto i
a:return 0
c:Q=0
*_u8(a,uint32(r+l))=uint8(Q)
goto q
g:d=1
A=z
s: *_u8(a,uint32(r+d-1))=uint8(A)
B=int32(*_u8(a,uint32(y+d)))
if B==0{goto t
}
C=d+1
if C!=128{d=C
A=B
goto s
}
l=127
goto c
m:x=int32(*_u8(a,uint32(h)))
if x!=0{y=h
z=x
goto g
}
l=0
goto c
j:i=g-100
h=10249072
goto l
k:s=10256133
t=1
goto n
p:w=u-1
if 2<=w{j=k
u=w
goto o
}
y=k
z=v
goto g
t:l=d
goto c
r:Fn641(m,F)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto f
goto f
}
func Fn4709(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,p,c,g,q,k,r,d,l,s,A,B,t,C,u,v int32
var w,x,e,y,h,f,b,i,z,j,n int32
o=0
p=base.B2i32(l3!=o)
c= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l1))
q=g& -4
k=c+q
if q==o{goto c
}
if l3==0{f=c
b=l2
i=p
goto a
}
r=l2+l3<<2
d=c
l=l2
d:s= -1
A=int32(*_u8(a,uint32(d+3)))
B=int32(*_u8(a,uint32(d+2)))
t=A<<24|B<<16
C=int32(*_u16(a,uint32(d)))
u=t|C
if 4294965248<=uint32(u-57344){goto e
}
v=u
f:if 1114112<=uint32(t){goto g
}
w=v
h: *_i32(a,uint32(l))=w
x=4
e=l+x
y=base.B2i32(uint32(e)<uint32(r))
h=d+x
if uint32(k)<=uint32(h){f=h
b=e
i=y
goto a
}
if uint32(e)<uint32(r){d=h
l=e
goto d
}
f=h
b=e
i=y
a:if f!=k{j=f
n=b
goto b
}
z=0
if i&base.B2i32(g&3!=z)==z{goto i
}
*_i32(a,uint32(b))= -1
j=c+g
n=b+4
b: *_i32(a,uint32(l0))=j
*_i32(a,uint32(l1))=c+g-j
return(n-l2)>>2
c:f=c
b=l2
i=p
goto a
e:v=s
goto f
g:w=s
goto h
i:j=k
n=b
goto b
}
func Fn4874(m*base.Module,l0 int32)int32{a:=m.M
var r,d,j,k,b,s,t,u,v,w,c,x,h,y,z,l int32
var A,n,B,o,C,D,i int32
var e,f,p,q,E,F,g int64
_=x
r=m.G0
d=r-16
m.G0=d
j= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+12)=j
if j!=0{goto e
}
C=Fn7353(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=C
d:m.G0=d+16
return i
e:k= -3
f:b=Fn7353(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(d)+12)
e= *(*int64)(unsafe.Add(a,_consts[35]))
if 0<e{goto g
}
f=Fn13411(m,8930201,18)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if f<=0{goto h
}
if uint64(f)<2592001{g=f
goto b
}
p=f
i:w=m.G0
c=w-16
m.G0=c
*_i64(a,uint32(c)+8)=0
q=1000000000
x=Fn37745(m,0,q,c+8)
a=m.M
E= *_i64(a,uint32(c)+8)
F=base.I64_div_u_s(E,q)
m.G0=c+16
g=F+p
b:h=0
y=Fn36553(m,u,b+20,t,h,h,g,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{i=b
goto d
}
l= *_i32(a,uint32(b)+4)
if l&64!=0{goto c
}
A= *_i32(a,uint32(b))
n=A-1
*_i32(a,uint32(b))=n
if n!=0{goto c
}
if l&128!=0{goto j
}
Fn11415(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:o=k+1
if o!=0{k=o
goto f
}
i=0
goto d
a:return 0
g:if 2592001<=uint64(e){p=e
goto i
}
g=e
goto b
h:g=0
goto b
j:Fn38023(m,b)
a=m.M
goto c
}
func Fn5229(m*base.Module){a:=m.M
var g,b,c,l,n,o,d,p,e,f,x,y,h,z,A,q int32
var B,C,r,D,E,i,s,t,j,k,u,F,G,v,w,H int32
g=0
b= *(*int32)(unsafe.Add(a,_consts[36]))
c= *_i32(a,uint32(b)+4)
if c<=g{goto a
}
l=c&3
n= *_i32(a,uint32(b)+20)
o= *_i32(a,uint32(b))
if 4<=uint32(c){goto b
}
s=g
c:t=s<<2
j=o+t
k=t+n
u=l
d:F= *_i32(a,uint32(j))
G= *_i32(a,uint32(F)+8)
*_i32(a,uint32(k))=G
v=4
w=u-1
if w!=0{j=j+v
k=k+v
u=w
goto d
}
a:H= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+24)=H
return
b:d=0
p=g
e:e=d+n
f=d+o
x= *_i32(a,uint32(f))
y= *_i32(a,uint32(x)+8)
*_i32(a,uint32(e))=y
h=4
z= *_i32(a,uint32(f+h))
A= *_i32(a,uint32(z)+8)
*_i32(a,uint32(e+h))=A
q=8
B= *_i32(a,uint32(f+q))
C= *_i32(a,uint32(B)+8)
*_i32(a,uint32(e+q))=C
r=12
D= *_i32(a,uint32(f+r))
E= *_i32(a,uint32(D)+8)
*_i32(a,uint32(e+r))=E
i=p+h
if c&2147483644!=i{d=d+16
p=i
goto e
}
if l==0{goto a
}
s=i
goto c
}
func Fn5340(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,g,h,i,j,k,l,n,o,c,p,q,r,s,t int32
var u,v,w,x,y,z,A,d,B,C,D int32
var e int64
_=h
f=m.G0
b=f-48
m.G0=b
g= *(*int32)(unsafe.Add(a,_consts[37]))
h=Fn11547(m,b+16,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=j
Fn11571(m,b+32,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=base.I64_extend_i32_u(l0)
Fn11565(m,b+32,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn11571(m,b+32,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=l2
c=Fn13852(m,0,8620037,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[37]))
r= *_i32(a,uint32(b)+16)
Fn11631(m,q,r,8705545,9,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[37]))
u= *_i32(a,uint32(b)+16)
Fn11635(m,t,u,8984818,4,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[37]))
x= *_i32(a,uint32(b)+16)
Fn11636(m,w,x,8965495,7,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(c)+4))
if z&64!=0{goto b
}
A= *_i32(a,uint32(c))
d=A-1
*_i32(a,uint32(c))=d
if d!=0{goto b
}
Fn11415(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:Fn13803(m,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn11994(m,b+16)
a=m.M
D=m.ExcPending
if D==0{m.G0=b+48
return
}
a:return
}
func Fn5419(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,c,s,t,b,k,u,v,w,l,x,y,e,f,z,n int32
var o,d,g,p,A,h,B,C,D,E,F,G,H,i,q,j int32
var I,J int64
_=F
r=m.G0
c=r-16
m.G0=c
if l1!=0{goto e
}
b= *_i32(a,uint32(l0-8))
k=b+96
u= *_i32(a,uint32(b)+108)
if 1073741824<=uint32(u){goto f
}
l= *_i32(a,uint32(b)+120)
if l!=0{e=l
goto b
}
x=Fn13538(m,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=x
b:f=Fn13279(m,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
n= *_i32(a,uint32(b)+32)
if n<=0{j=f
goto c
}
o=0
d=o
g=o
p=n
g:A= *_i32(a,uint32(b)+28)
h= *_i32(a,uint32(A+d))
B= *_i32(a,uint32(h)+16)
if B==11{goto h
}
d:Fn5384(m,b,c,g,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+28)
E= *_i32(a,uint32(D+d))
F=Fn13286(m,f,E,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+32)
i=H
i:q=g+1
if q<i{d=d+24
g=q
p=i
goto g
}
j=f
c:m.G0=c+16
return j
e:s=Fn13591(m,l0,l1)
a=m.M
t=m.ExcPending
if t==0{j=s
goto c
}
a:return 0
f:v=Fn13497(m,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=v
goto b
h:I= *_i64(a,uint32(h)+20)
J= *_i64(a,uint32(h+23))
if I^8247308598697620849|(J^7453010373643565426)==0{i=p
goto i
}
goto d
goto d
}
func Fn5458(m*base.Module,l0 int32)int32{a:=m.M
var b,n,e,o,p,q,r,s,t,d,f,u,v,w,x,g int32
var y,h,z,A,c,B,C,D,E,F,i,G,H,I,J,j int32
var K,L,N,O,P,Q,R,k,S,T,U int32
var l int64
_=w
b= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(b))
e= *_i32(a,uint32(b)+28)
o= *_i32(a,uint32(e)+4)
p= *_i32(a,uint32(o)+100)
q=m.T0[p].(func(*base.Module,int32)int32)(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn5374(m,l0,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+32)
if 0<t{goto c
}
d:h= *_i32(a,uint32(b)+28)
z= *_i32(a,uint32(h)+4)
A= *_i32(a,uint32(z)+80)
c=m.T0[A].(func(*base.Module,int32)int32)(m,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c==0{goto b
}
C= *_i32(a,uint32(c)+88)
D=m.T0[C].(func(*base.Module,int32)int32)(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+8)=D
F=int32(*_u8(a,uint32(n)+4))
if F&4==0{goto b
}
i= *_i32(a,uint32(b)+28)
G= *_i32(a,uint32(i)+4)
H= *_i32(a,uint32(G)+100)
I=m.T0[H].(func(*base.Module,int32)int32)(m,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto b
}
j= *_i32(a,uint32(b)+28)
K= *_i32(a,uint32(j)+4)
L= *_i32(a,uint32(K)+16)
N=m.T0[L].(func(*base.Module,int32)int32)(m,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto b
}
P= *_i32(a,uint32(l0)+64)
Fn5440(m,P,l0,9121488,175)
a=m.M
Q=m.ExcPending
if Q==0{return 0
}
a:return 0
c:d=0
e:f= *_i32(a,uint32(b)+28)
u= *_i32(a,uint32(f)+4)
v= *_i32(a,uint32(u)+72)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,f,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=d+1
y= *_i32(a,uint32(l0)+32)
if g<y{d=g
goto e
}
goto d
b:R= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(R)+28)
S= *_i32(a,uint32(k)+4)
T= *_i32(a,uint32(S)+88)
l=m.T0[T].(func(*base.Module,int32)int64)(m,k)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l!= -1{goto f
}
g:return 1
f: *_i64(a,uint32(l0)+72)=l
goto g
}
func Fn5491(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,q,c,d,e,r,j,k,l,s,f,t,u,g,v int32
var w,h,x,y,i,z,A,n,B,o,C,D int32
p=m.G0
b=p-16
m.G0=b
q= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(q)+44)
if c==0{goto b
}
d=Fn37997(m,l1)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
j=e+20
if d!=0{goto d
}
e:k=0
*_u8(a,uint32(d+j))=uint8(k)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=e
l= *_i32(a,uint32(c))
s=int32(*_u8(a,uint32(l)+6))
if s&4==k{h=l
goto c
}
f=Fn11446(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c))
base.MemoryCopy(m,f,u,int32(156))
g= *_i32(a,uint32(f)+8)
v=int32(*_u8(a,uint32(g)+4))
if v&64!=0{h=f
goto c
}
w= *_i32(a,uint32(g))
*_i32(a,uint32(g))=w+1
h=f
c:x= *_i32(a,uint32(c)+12)
y= *_i32(a,uint32(c)+8)
i=0
Fn12023(m,h,x,y,i,1,b,i,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*_u8(a,uint32(b)+9))
if A==0{goto b
}
n= *_i32(a,uint32(b))
B= *_i32(a,uint32(n))
o=B-1
*_i32(a,uint32(n))=o
if o!=0{goto b
}
C= *_i32(a,uint32(b))
Fn11415(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:m.G0=b+16
return
a:return
d:base.MemoryCopy(m,j,l1,d)
goto e
}
func Fn5501(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,f,k,t,u,v,w,h,x,y,b,z,i,l,A,B int32
var n,d,C,e,D,o,E,c,p,g,F,j,G,q,H,r int32
s=m.G0
f=s-16
m.G0=f
k= *_i32(a,uint32(l0)+4)
if l1==0{goto d
}
*_i32(a,uint32(f)+12)=l1+20
w= *_i32(a,uint32(k))
h=0
x=Fn36652(m,w,9545702,1,h,f+12,h,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=x
e:if b==0{goto f
}
z= *_i32(a,uint32(b)+28)
i=z
g:if b==0{goto b
}
if i!=2{goto b
}
l=0
A=Fn36673(m,b,l,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
n=0
d=Fn36674(m,b,n,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=Fn11462(m,(d+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
o=e+20
if d!=0{goto h
}
i:E=0
*_u8(a,uint32(d+o))=uint8(E)
q=e
j:Fn36628(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
r=q
k:m.G0=f+16
return r
d:t= *_i32(a,uint32(k))
u=Fn36649(m,t,9557607)
a=m.M
v=m.ExcPending
if v==0{b=u
goto e
}
a:return 0
f:i=7
goto g
b:c=0
if b==c{j=c
goto c
}
p=b+132
l:g= *_i32(a,uint32(p))
if g==0{j=c
goto c
}
F=int32(*_i8(a,uint32(g)+4))
if 67!=F{p=g
goto l
}
j=g+5
c:Fn5482(m,l0,c,i,j,0,9124182,491)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b==0{r=c
goto k
}
q=c
goto j
h:base.MemoryCopy(m,o,A,d)
goto i
}
func Fn5614(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,G,ag,j,ah,k,b,ai,aj,l,ak,H,al,t,u,I int32
var J,K,n,L,o,N,am,v,an,ao,ap,w,aq,ar,O,as int32
var at,P,au,c,Q,av,g,h,aw,ax,x,p,R,ay,y,z int32
var az,aA,S,aB,d,T,e,q,i,A,U,aC,V,aD,W,X int32
var Y,r,s,B,Z,aa,C,ab,ac,aE,D,E,aF,aG,ad,F int32
var f,ae int32
af= *_i32(a,uint32(l0)+28)
if af!=2{goto i
}
k=l0+48
b= *(*int32)(unsafe.Add(a,_consts[38]))
ai=int32(*_u8(a,uint32(l0)+56))
if ai==8{goto j
}
v=b
k:if v==0{goto l
}
ao= *_i32(a,uint32(v)+4)
Fn11503(m,3,1,ao+20,0,k)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
return
i:G=2
Fn11502(m,G,G)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
ah=m.ExcPending
if ah==0{return
}
a:return
c:w=l0- -64
aq=int32(*_u8(a,uint32(l0)+72))
if aq==6{goto m
}
O=Fn11520(m,w,2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if O!=0{P=O
goto f
}
Fn11503(m,9,2,0,4,w)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
return
j:if b==0{goto c
}
aj= *_i32(a,uint32(k))
l= *_i32(a,uint32(aj)+16)
if l==b{goto c
}
ak=int32(*_u8(a,uint32(b)+16))
if ak&1!=0{goto n
}
K=l
o:n= *_i32(a,uint32(K)+8)
L=base.B2i32(n==b)
if n==b{o=L
goto d
}
if n!=0{K=n
goto o
}
o=L
d:N=o
p:if N!=0{goto c
}
am= *(*int32)(unsafe.Add(a,_consts[38]))
v=am
goto k
n:H= *_i32(a,uint32(l)+312)
if H==0{goto q
}
al= *_i32(a,uint32(l)+328)
t=al
u=H-1
r:I= *_i32(a,uint32(t))
J=base.B2i32(I==b)
if I==b{o=J
goto d
}
if u!=0{t=t+4
u=u-1
goto r
}
o=J
goto d
q:N=0
goto p
l:Fn11503(m,9,1,0,18,k)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
return
f:au= *_i32(a,uint32(k))
c= *_i32(a,uint32(au-12))
if c==0{goto s
}
g=P+20
h= -1
if c==0{f=h
goto b
}
if g==0{f=h
goto b
}
aw=int32(*_u8(a,uint32(g)))
if aw==0{f=h
goto b
}
ax= *_i32(a,uint32(c)+8)
if ax==0{f=h
goto b
}
x=g
t:p=int32(*_u8(a,uint32(x)))
if p==34{goto e
}
if p==0{goto u
}
aB=Fn34283(m,p)
a=m.M
if aB==base.I32_extend8_s(p){x=x+1
goto t
}
e:d=Fn37993(m,g)
a=m.M
if d==0{f=h
goto b
}
T=int32(*_u8(a,uint32(d)))
if T!=0{goto v
}
aa=d
w:C=0
*_u8(a,uint32(aa))=uint8(C)
ab= -1
ac= *_i32(a,uint32(c)+4)
if ac<=C{F=ab
goto g
}
aE= *_i32(a,uint32(c)+8)
D=aE
E=C
x:aF= *_i32(a,uint32(D))
aG=Fn37990(m,d,aF)
a=m.M
if aG==0{goto y
}
ad=E+1
if ac!=ad{D=D+28
E=ad
goto x
}
F=ab
g:Fn38023(m,d)
a=m.M
f=F
b:ae=f
z: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(ae)
return
m:ar= *_i32(a,uint32(w))
P=ar
goto f
s:Q=0
Fn13876(m,Q,9048848,Q)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
return
u:R= *_i32(a,uint32(c)+4)
if R<=0{goto e
}
ay= *_i32(a,uint32(c)+8)
y=ay
z=0
A:az= *_i32(a,uint32(y))
aA=Fn37990(m,g,az)
a=m.M
if aA==0{goto B
}
S=z+1
if R!=S{y=y+28
z=S
goto A
}
goto e
B:ae=z
goto z
v:e=d
q=T
i=d
A=0
C:if A&1!=0{goto D
}
V=q&255
if V==34{goto E
}
aD=Fn34283(m,V)
a=m.M
W=aD
F:X=W
Y=e
G: *_u8(a,uint32(i))=uint8(X)
r=Y
s=i+1
B=A
h:Z=int32(*_u8(a,uint32(r)+1))
if Z!=0{e=r+1
q=Z
i=s
A=B
goto C
}
aa=s
goto w
D:if q&255!=34{W=q
goto F
}
U=34
aC=int32(*_u8(a,uint32(e)+1))
if aC==U{X=U
Y=e+1
goto G
}
r=e
s=i
B=0
goto h
E:r=e
s=i
B=1
goto h
y:F=E
goto g
}
func Fn5674(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,p,z,c,A,d,b,B,h,e,C,q,D,i,j,r int32
var s,t,f,u,g,v,E,k,l,w,F,G,n,H,I,J int32
var x,K,L,N,O,o int32
_=N
y= *_i32(a,uint32(l0)+28)
if y!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[39]))
B=int32(*_u8(a,uint32(l0)+56))
if B==8{goto e
}
n=b
f:if n==0{goto g
}
I= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,I+20,0,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
d:p=1
Fn11502(m,p,p)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
A=m.ExcPending
if A==0{return
}
a:return
h:x=Fn36648(m,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if x==0{goto i
}
L= *(*int32)(unsafe.Add(a,_consts[38]))
N=Fn11547(m,l1,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
o= *_i32(a,uint32(l1))
*_i32(a,uint32(o-8))=0
*_i32(a,uint32(o-12))=x
*_i32(a,uint32(o-16))=l
return
e:h= *_i32(a,uint32(d))
if b==0{k=h
goto c
}
e= *_i32(a,uint32(h)+16)
if e==b{k=h
goto c
}
C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto j
}
t=e
k:f= *_i32(a,uint32(t)+8)
u=base.B2i32(f==b)
if f==b{g=u
goto b
}
if f!=0{t=f
goto k
}
g=u
b:v=g
l:if v==0{goto m
}
E= *_i32(a,uint32(d))
k=E
c:l= *_i32(a,uint32(k-16))
if l!=0{goto h
}
w=0
Fn13876(m,w,9048978,w)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
m:G= *(*int32)(unsafe.Add(a,_consts[39]))
n=G
goto f
j:q= *_i32(a,uint32(e)+312)
if q==0{goto n
}
D= *_i32(a,uint32(e)+328)
i=D
j=q-1
o:r= *_i32(a,uint32(i))
s=base.B2i32(r==b)
if r==b{g=s
goto b
}
if j!=0{i=i+4
j=j-1
goto o
}
g=s
goto b
n:v=0
goto l
g:Fn11503(m,9,1,0,18,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
i: *_i32(a,uint32(l1)+8)=2
return
}
func Fn5837(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,c,b,f,j,g,k,l,n,o,p,e,q,h,r,d int32
var s,t int32
var u int64
i=m.G0
c=i-16
m.G0=c
b= *_i32(a,uint32(l0)+16)
if b!=0{goto d
}
e:l=int32(*_u8(a,uint32(l0)+8))
if l!=0{goto f
}
g:p=int32(*_u8(a,uint32(l1)+8))
if p==0{goto b
}
e= *_i32(a,uint32(l1))
q= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=h
*_i32(a,uint32(l0)+4)=q
*_i32(a,uint32(l0))=e
if h&65280==0{goto b
}
r= *_i32(a,uint32(e))
*_i32(a,uint32(e))=r+1
b:d= *_i32(a,uint32(l1)+16)
if d!=0{goto h
}
i:m.G0=c+16
return
d:f= *_i32(a,uint32(b)+4)
if f&64!=0{goto a
}
j= *_i32(a,uint32(b))
g=j-1
*_i32(a,uint32(b))=g
if g!=0{goto a
}
if f&128!=0{goto j
}
Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
a: *_i32(a,uint32(l0)+16)=0
goto e
j:Fn38023(m,b)
a=m.M
goto a
c:return
f:n= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=0
*_i32(a,uint32(c)+8)=n
u= *_i64(a,uint32(l0))
*_i64(a,uint32(c))=u
Fn13803(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
goto g
h:s=int32(*_u8(a,uint32(d)+4))
if s&64==0{goto k
}
l: *_i32(a,uint32(l0)+16)=d
goto i
k:t= *_i32(a,uint32(d))
*_i32(a,uint32(d))=t+1
goto l
}
func Fn6298(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,h,b,n,o,p,i,q,r,j,s,t,e,u,v,w int32
var f,c,d,x,k,y,g int32
l=m.G0
h=16
b=l-h
m.G0=b
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+12
if o==8{goto d
}
i=0
e:q=Fn11539(m,n,i,9242667,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if q== -1{goto a
}
j= *_i32(a,uint32(b)+12)
s=int32(*_u8(a,uint32(j)+8))
if s!=8{goto a
}
t= *_i32(a,uint32(j))
e= *_i32(a,uint32(t-8))
if e==0{goto a
}
u=Fn6590(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u<0{goto a
}
w= *_i32(a,uint32(e)+88)
if 0<w{goto f
}
a:g=2
c: *_i32(a,uint32(l1)+8)=g
m.G0=b+16
return
f:f= *_i32(a,uint32(e)+96)
if f==0{g=1
goto c
}
c= *_i32(a,uint32(f)+16)
d=Fn11462(m,(c+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1))=d
y=0
*_u8(a,uint32(c+k))=uint8(y)
g=262
goto c
d:i=l0+h
goto e
b:return
g:base.MemoryCopy(m,k,f+20,c)
goto h
}
func Fn6350(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,b,o,f,p,g,h,q,r,c,i,d,s,t,u,j int32
var v,w,x,k,y,z,l,A,B,e int32
var C int64
var D float64
n=m.G0
b=n-16
m.G0=b
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
o=int32(*_u8(a,uint32(l0)+8))
if o!=6{goto d
}
g=l1-1
h= *_i32(a,uint32(l0))
q= *_i32(a,uint32(h)+16)
Fn6483(m,b,g,h+20,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if 2<=l1{goto e
}
f:A= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=A
B= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=B
e=0
c:m.G0=b+16
return e
d:f=0
Fn10898(m,f,2,9600885,f)
a=m.M
p=m.ExcPending
if p==0{e= -1
goto c
}
a:return 0
e:c=l0+24
i=g
g:d=c-8
s=int32(*_u8(a,uint32(c)))
switch s-4{case 0:goto h
case 1:goto i
case 2:goto j
default:}
j=0
Fn10898(m,j,2,9600121,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b))
Fn11415(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e= -1
goto c
b:l=i-1
if l!=0{c=c+16
i=l
goto g
}
goto f
j:k= *_i32(a,uint32(d))
y= *_i32(a,uint32(k)+16)
Fn6484(m,b,k+20,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
i:D= *_f64(a,uint32(d))
Fn6519(m,b,D)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
h:C= *_i64(a,uint32(d))
Fn6521(m,b,C)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn6358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,v,b,w,g,x,d,y,z,h,i,A,e,f,B,j int32
var C,D,k,l,n,o,p,q,r,E,F,G,H,s int32
var t,I,u int64
c=0
v=m.G0
b=v-32
m.G0=b
*_i64(a,uint32(b)+24)=0
w= *_i32(a,uint32(l0)+28)
if w!=2{goto d
}
d=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==6{goto e
}
h=1
i=Fn11520(m,d,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if i!=0{e=i
goto b
}
k=d
l=h
n=4
f:o=n
p=k
q=l
r=9
g:Fn11503(m,r,q,0,o,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
s= -1
h:m.G0=b+32
return s
c:F= *_i32(a,uint32(e)+16)
*_i64(a,uint32(b)+8)=u
*_i32(a,uint32(b)+4)=F
*_i32(a,uint32(b))=e+20
G=Fn6514(m,l1,l5,l3,l2,8796892,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l4))=G
s=0
goto h
i:I= *_i64(a,uint32(b)+24)
u=I
goto c
d:g=2
Fn11502(m,g,g)
a=m.M
x=m.ExcPending
if x==0{o=c
p=c
q=c
r=1
goto g
}
a:return 0
b:f=l0- -64
B=int32(*_u8(a,uint32(l0)+72))
if B==4{goto j
}
j=2
C=Fn11526(m,f,b+24,j)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto i
}
k=f
l=j
n=0
goto f
e:z= *_i32(a,uint32(d))
e=z
goto b
j:t= *_i64(a,uint32(f))
*_i64(a,uint32(b)+24)=t
u=t
goto c
}
func Fn6573(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,b,h,i,d,j,k,l,n,o,p,q,e,r,f,s int32
var t,u,v,w,x,y,z,A,c int32
var B int64
_=z
g=m.G0
b=g-32
m.G0=b
h=Fn6499(m,l2,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if 0<=h{goto d
}
e:j=int32(*_u16(a,uint32(l2)+148))
if j==0{goto f
}
Fn11567(m,l3,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c= -1
b:m.G0=b+32
return c
g:l=Fn13257(m,int32(uint32(d)>>1))
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=l
o=Fn6572(m,l2,b+16,base.I64_extend_i32_u(d))
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto h
}
w=int32(*_u16(a,uint32(l2)+148))
if w==0{goto i
}
y= *_i32(a,uint32(l3))
z=Fn13302(m,y,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j:c=0
goto b
a:return 0
d:d= *_i32(a,uint32(b)+12)
if d&-2147483647==0{goto g
}
goto e
f: *_i32(a,uint32(l1)+8)=2
c= -1
goto b
h:q=int32(*_u8(a,uint32(b)+25))
if q==0{goto c
}
e= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(e))
f=r-1
*_i32(a,uint32(e))=f
if f!=0{goto c
}
s= *_i32(a,uint32(b)+16)
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:u=int32(*_u16(a,uint32(l2)+148))
if u==0{goto k
}
Fn11567(m,l3,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c= -1
goto b
k: *_i32(a,uint32(l1)+8)=2
c= -1
goto b
i:x= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+8)=x
B= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=B
goto j
}
func Fn7081(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,d,f,p,q,g,r,s,e,t,u,v,h,i int32
var j,b,c,w,k,x int32
_=u
l= *_i32(a,uint32(l0)+28)
if l!=0{goto b
}
o= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(o-16))
if d==0{goto c
}
s=int32(*_u8(a,uint32(d)))
if s!=1{goto d
}
e= *_i32(a,uint32(d)+60)
if e!=0{goto e
}
*_i32(a,uint32(l1)+8)=1
f:return
b:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{return
}
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[41]))
if f!=0{goto g
}
h:g=0
Fn13876(m,g,8521472,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
g:p= *_i32(a,uint32(f)+16)
q= *(*int32)(unsafe.Add(a,_consts[42]))
if p==q{goto f
}
goto h
d: *_i32(a,uint32(l1)+8)=1
return
e:t= *(*int32)(unsafe.Add(a,_consts[43]))
u=Fn11547(m,l1,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h= *_i32(a,uint32(l1))
*_i32(a,uint32(h-16))=e
*_i64(a,uint32(h-12))=0
i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(e)+20)
b=Fn37997(m,j)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
k=c+20
if b!=0{goto i
}
j:x=0
*_u8(a,uint32(b+k))=uint8(x)
*_i32(a,uint32(i)+40)=262
*_i32(a,uint32(i)+32)=c
return
i:base.MemoryCopy(m,k,j,b)
goto j
}
func Fn7117(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,c,l,n,o,e,f,p,q,g,r,h,b,s,t,u int32
var v,w,x,y,d,z,i int32
var j,A,B int64
k=m.G0
c=k-16
m.G0=c
l= *_i32(a,uint32(l0)+28)
if l!=0{goto d
}
o= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(o-16))
if e==0{goto e
}
j= *_i64(a,uint32(e))
*_i64(a,uint32(c)+8)=j
h=base.I32_wrap_i64(int64(uint64(j)>>32))
if h&2097152!=0{goto f
}
B= *_i64(a,uint32(c)+8)
*_i64(a,uint32(c))=B
x=Fn11835(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=x
c: *_i32(a,uint32(l1))=d
z= *_i32(a,uint32(d)+4)
if z&64!=0{goto g
}
i=262
h: *_i32(a,uint32(l1)+8)=i
b:m.G0=c+16
return
d:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{goto b
}
a:return
e:f= *(*int32)(unsafe.Add(a,_consts[41]))
if f!=0{goto i
}
j:g=0
Fn13876(m,g,8521472,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
i:p= *_i32(a,uint32(f)+16)
q= *(*int32)(unsafe.Add(a,_consts[42]))
if p==q{goto b
}
goto j
f:if h&2==0{v= *(*int32)(unsafe.Add(a,_consts[44]))
w= *_i32(a,uint32(v)+228)
d=w
goto c
}
b=Fn11437(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+16)=9
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
t=0
*_u8(a,uint32(b)+29)=uint8(t)
A= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(b)+20)=A
u=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
*_u8(a,uint32(b)+28)=uint8(u)
d=b
goto c
g:i=6
goto h
}
func Fn7139(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,g,i,s,t,j,u,v,w,k,d,l,h,e int32
var x,n,f,b,c,y,o,z,A int32
p= *_i32(a,uint32(l0)+28)
if p!=0{goto c
}
r= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(r-16))
if g==0{goto d
}
v= *_i32(a,uint32(g)+4)
if v&12582912==4194304{goto e
}
k= *_i32(a,uint32(g)+8)
d=k+20
l= *_i32(a,uint32(k)+16)
h=0
if l==h{f=h
goto a
}
e=l
f:x=int32(*_u8(a,uint32(e+(d-1))))
if 92!=x{goto g
}
f=d+e-1
a:if f!=0{goto h
}
*_i32(a,uint32(l1)+8)=6
A= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(l1))=A
i:return
c:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{return
}
b:return
d:i= *(*int32)(unsafe.Add(a,_consts[41]))
if i!=0{goto j
}
k:j=0
Fn13876(m,j,8521472,j)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
j:s= *_i32(a,uint32(i)+16)
t= *(*int32)(unsafe.Add(a,_consts[42]))
if s==t{goto i
}
goto k
e: *_i32(a,uint32(l1)+8)=6
w= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(l1))=w
return
g:n=e-1
if n!=0{e=n
goto f
}
f=h
goto a
h:b=f-d
c=Fn11462(m,(b+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
o=c+20
if b!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
z=0
*_u8(a,uint32(b+o))=uint8(z)
return
l:base.MemoryCopy(m,o,d,b)
goto m
}
func Fn7186(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,e,g,r,s,h,t,b,u,v,w,f,i,c int32
var j,x,y,k,l,z,d,A,B,n int32
_=v
o= *_i32(a,uint32(l0)+28)
if o!=0{goto b
}
q= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(q-16))
if e==0{goto c
}
b= *_i32(a,uint32(e)+228)
if b!=0{goto d
}
*_i32(a,uint32(l1)+8)=1
e:return
b:Fn11501(m)
a=m.M
p=m.ExcPending
if p==0{return
}
a:return
c:g= *(*int32)(unsafe.Add(a,_consts[41]))
if g!=0{goto f
}
g:h=0
Fn13876(m,h,8521472,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
f:r= *_i32(a,uint32(g)+16)
s= *(*int32)(unsafe.Add(a,_consts[42]))
if r==s{goto e
}
goto g
d:u= *(*int32)(unsafe.Add(a,_consts[48]))
v=Fn11547(m,l1,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f= *_i32(a,uint32(l1))
*_i32(a,uint32(f-8))=1
*_i32(a,uint32(f-16))=b
*_i32(a,uint32(f-12))=e
i= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+8)
*_i32(a,uint32(i)+32)=c
j=6
x=int32(*_u8(a,uint32(c)+4))
if x&64!=0{goto h
}
y= *_i32(a,uint32(c))
*_i32(a,uint32(c))=y+1
k=262
i: *_i32(a,uint32(i)+40)=k
l= *_i32(a,uint32(l1))
z= *_i32(a,uint32(b)+12)
d= *_i32(a,uint32(z)+4)
*_i32(a,uint32(l)+48)=d
A=int32(*_u8(a,uint32(d)+4))
if A&64!=0{goto j
}
B= *_i32(a,uint32(d))
*_i32(a,uint32(d))=B+1
n=262
k: *_i32(a,uint32(l)+56)=n
return
h:k=j
goto i
j:n=j
goto k
}
func Fn7234(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,j,k,s,t,l,u,b,g,h,i,f,v,n int32
var c,d,e,w,o,x,y,z int32
p= *_i32(a,uint32(l0)+28)
if p!=0{goto c
}
r= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(r-16))
if j==0{goto d
}
b= *_i32(a,uint32(j)+4)
g=b+20
h= *_i32(a,uint32(b)+16)
i=0
if h==i{c=i
goto a
}
f=h
e:v=int32(*_u8(a,uint32(f+(g-1))))
if 92!=v{goto f
}
c=g+f-1
a:if c!=0{goto g
}
*_i32(a,uint32(l1))=b
y=int32(*_u8(a,uint32(b)+4))
if y&64!=0{goto h
}
z= *_i32(a,uint32(b))
*_i32(a,uint32(b))=z+1
*_i32(a,uint32(l1)+8)=262
i:return
c:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{return
}
b:return
d:k= *(*int32)(unsafe.Add(a,_consts[41]))
if k!=0{goto j
}
k:l=0
Fn13876(m,l,8521472,l)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
j:s= *_i32(a,uint32(k)+16)
t= *(*int32)(unsafe.Add(a,_consts[42]))
if s==t{goto i
}
goto k
f:n=f-1
if n!=0{f=n
goto e
}
c=i
goto a
g:d=g+h+(c^ -1)
e=Fn11462(m,(d+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
o=e+20
if d!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
x=0
*_u8(a,uint32(d+o))=uint8(x)
return
l:base.MemoryCopy(m,o,c+1,d)
goto m
h: *_i32(a,uint32(l1)+8)=6
return
}
func Fn7305(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,j,k,s,t,l,u,v,b,g,h,i,f,w int32
var n,c,d,e,x,o,y,z,A int32
p= *_i32(a,uint32(l0)+28)
if p!=0{goto c
}
r= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(r-16))
if j==0{goto d
}
v= *_i32(a,uint32(j)+4)
b= *_i32(a,uint32(v))
g=b+20
h= *_i32(a,uint32(b)+16)
i=0
if h==i{c=i
goto a
}
f=h
e:w=int32(*_u8(a,uint32(f+(g-1))))
if 92!=w{goto f
}
c=g+f-1
a:if c!=0{goto g
}
*_i32(a,uint32(l1))=b
z=int32(*_u8(a,uint32(b)+4))
if z&64!=0{goto h
}
A= *_i32(a,uint32(b))
*_i32(a,uint32(b))=A+1
*_i32(a,uint32(l1)+8)=262
i:return
c:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{return
}
b:return
d:k= *(*int32)(unsafe.Add(a,_consts[41]))
if k!=0{goto j
}
k:l=0
Fn13876(m,l,8521472,l)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
j:s= *_i32(a,uint32(k)+16)
t= *(*int32)(unsafe.Add(a,_consts[42]))
if s==t{goto i
}
goto k
f:n=f-1
if n!=0{f=n
goto e
}
c=i
goto a
g:d=g+h+(c^ -1)
e=Fn11462(m,(d+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
o=e+20
if d!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
y=0
*_u8(a,uint32(d+o))=uint8(y)
return
l:base.MemoryCopy(m,o,c+1,d)
goto m
h: *_i32(a,uint32(l1)+8)=6
return
}
func Fn7329(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,j,k,s,t,l,u,b,g,h,i,f,v,n int32
var c,d,e,w,o,x,y,z int32
p= *_i32(a,uint32(l0)+28)
if p!=0{goto c
}
r= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(r-16))
if j==0{goto d
}
b= *_i32(a,uint32(j)+16)
g=b+20
h= *_i32(a,uint32(b)+16)
i=0
if h==i{c=i
goto a
}
f=h
e:v=int32(*_u8(a,uint32(f+(g-1))))
if 92!=v{goto f
}
c=g+f-1
a:if c!=0{goto g
}
*_i32(a,uint32(l1))=b
y=int32(*_u8(a,uint32(b)+4))
if y&64!=0{goto h
}
z= *_i32(a,uint32(b))
*_i32(a,uint32(b))=z+1
*_i32(a,uint32(l1)+8)=262
i:return
c:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{return
}
b:return
d:k= *(*int32)(unsafe.Add(a,_consts[41]))
if k!=0{goto j
}
k:l=0
Fn13876(m,l,8521472,l)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
return
j:s= *_i32(a,uint32(k)+16)
t= *(*int32)(unsafe.Add(a,_consts[42]))
if s==t{goto i
}
goto k
f:n=f-1
if n!=0{f=n
goto e
}
c=i
goto a
g:d=c-g^ -1+h
e=Fn11462(m,(d+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
o=e+20
if d!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
x=0
*_u8(a,uint32(d+o))=uint8(x)
return
l:base.MemoryCopy(m,o,c+1,d)
goto m
h: *_i32(a,uint32(l1)+8)=6
return
}
func Fn7475(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,r,b,s,t,u,i,c,j,k,d,v,l,n,e,o int32
var f,p,w,x,y,q,z,A,g,B,C,D,E int32
h=0
r=m.G0
b=r-16
m.G0=b
*_i32(a,uint32(b)+12)=h
*_u8(a,uint32(b)+11)=uint8(h)
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+11
t=Fn11538(m,s,9140536,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
i= *_i32(a,uint32(l0)+16)
c=i-72
j= *_i32(a,uint32(c))
if j!=0{goto c
}
d:d=0
Fn13876(m,d,9022258,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l=d
e:n=i-44
e= *_i32(a,uint32(n))
if e!=0{goto f
}
g=l
g:if g==0{goto b
}
B= *_i32(a,uint32(n))
if B==3{goto b
}
C= *_i32(a,uint32(b)+12)
D=int32(*_u8(a,uint32(b)+11))
Fn7466(m,c,g,l1,3,0,C,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+16
return
a:return
c:k= *_i32(a,uint32(j))
if k!=0{l=k
goto e
}
goto d
f:o= *_i32(a,uint32(c))
if o!=0{goto h
}
i:p=0
Fn13876(m,p,9022258,p)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
j:if uint32(e)<=3{goto k
}
q=f
l:z=Fn7461(m,c,q,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=z
goto g
h:f= *_i32(a,uint32(o))
if f!=0{goto j
}
goto i
k:x=int32(*_u8(a,uint32(e)+uint32(_consts[49])))
y= *_i32(a,uint32(f+x))
q=y
goto l
}
func Fn7905(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,n,o,p,q,c,r,f,d,e,s int32
var t,g int32
var u,v,w,x int64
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
o= *_i32(a,uint32(b)+8)
if o!=64{goto d
}
c=Fn11440(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=32
*_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d= *_i32(a,uint32(b)+12)
u= *_i64(a,uint32(d+f))
v= *_i64(a,uint32(d+40))
w= *_i64(a,uint32(d+48))
e=c+20
x= *_i64(a,uint32(d+56))
*_i64(a,uint32(e)+24)=x
*_i64(a,uint32(e)+16)=w
*_i64(a,uint32(e)+8)=v
*_i64(a,uint32(e))=u
*_i32(a,uint32(l1))=c
s=0
*_u8(a,uint32(c)+52)=uint8(s)
t= *_i32(a,uint32(c)+4)
if t&64!=0{goto e
}
g=262
f: *_i32(a,uint32(l1)+8)=g
b:m.G0=b+16
return
a:return
c:l= *(*int32)(unsafe.Add(a,_consts[41]))
Fn7880(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
d:p= *(*int32)(unsafe.Add(a,_consts[50]))
Fn11514(m,p,1,8838693,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e:g=6
goto f
}
func Fn8303(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,j,k,l,e,n,o,f,p,g,q,r,b,s,h,t int32
var c,u,i,v int32
d=3
if l2&d==d{goto c
}
if l2&1!=0{goto d
}
c= *_i32(a,uint32(l1)+16)
u= *_i32(a,uint32(l1)+20)
i= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+8)=i
*_i32(a,uint32(l0)+4)=u
*_i32(a,uint32(l0))=c
if i&65280==0{goto a
}
v= *_i32(a,uint32(c))
*_i32(a,uint32(c))=v+1
a:return
c:j=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=j
l=int32(*_u8(a,uint32(l1)+9))
if l!=0{goto e
}
f:Fn11557(m,l0,9147760,4,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
f=l1+16
p=int32(*_u8(a,uint32(l1)+25))
if p!=0{goto g
}
h:Fn11557(m,l0,8396805,8,f)
a=m.M
r=m.ExcPending
if r==0{return
}
b:return
e:e= *_i32(a,uint32(l1))
n= *_i32(a,uint32(e))
*_i32(a,uint32(e))=n+1
goto f
g:g= *_i32(a,uint32(f))
q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=q+1
goto h
d:b= *_i32(a,uint32(l1))
s= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=h
*_i32(a,uint32(l0)+4)=s
*_i32(a,uint32(l0))=b
if h&65280==0{goto a
}
t= *_i32(a,uint32(b))
*_i32(a,uint32(b))=t+1
return
}
func Fn8419(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,h,C,q,D,E,F,G,H,I,J,K,L,N,O int32
var r,d,i,f,P,j,k,e,s,l,t,u,v,n,Q,w int32
var x,y,R,c,S,T,U,V int32
var z,o,A,p,g,W int64
_,_,_=N,S,U
B=m.G0
b=B-32
m.G0=b
h= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(h-56))
if C== -1{goto e
}
E= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+20
F=Fn11538(m,E,9223099,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F== -1{goto c
}
H=int32(*_u8(a,uint32(h-47)))
if H&1==0{goto f
}
r= *_i32(a,uint32(h-16))
d= *_i32(a,uint32(b)+20)
i=int32(*_i8(a,uint32(d)+20))
if 57<i{goto d
}
f= *_i32(a,uint32(d)+16)
if i<=47{goto g
}
h:j=d+20
k=b+24
e=0
s=int32(*_u8(a,uint32(j)))
l=base.B2i32(s==45)
t=j+l
z=int64(*_i8(a,uint32(t)))
if base.B2i32(1<uint32(f))&base.B2i32(z==48)!=0{c=e
goto a
}
if 19<f-l{c=e
goto a
}
o=z-48
*_i64(a,uint32(k))=o
if s==45{goto i
}
u=1
j:if f!=u{goto k
}
g=o
l:R=int32(*_u8(a,uint32(j)))
if R==45{goto m
}
if g<0{c=e
goto a
}
n:c=1
a:if c==0{goto d
}
W= *_i64(a,uint32(b)+24)
S=Fn13312(m,r,W)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
c:m.G0=b+32
return
e:q=0
Fn13876(m,q,9057933,q)
a=m.M
D=m.ExcPending
if D==0{goto c
}
b:return
f:I= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(I)+16)
K= *_i32(a,uint32(J)+4)
*_i32(a,uint32(b))=K
L= *(*int32)(unsafe.Add(a,_consts[51]))
N=Fn11991(m,L,0,9516328,b)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto c
d:U=Fn13309(m,r,d)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
goto c
g:if i!=45{goto d
}
P=int32(*_u8(a,uint32(d)+21))
if uint32((P-58)&255)<246{goto d
}
goto h
i:u=2
goto j
k:v=l^ -1+f
A=o
n=t+1
o:Q=int32(*_u8(a,uint32(n)))
w=Q-48
if 9<uint32(w&255){c=e
goto a
}
p=A*10+base.I64_extend_i32_u(w)&255
*_i64(a,uint32(k))=p
x=1
y=v-x
if y!=0{v=y
A=p
n=n+x
goto o
}
g=p
goto l
m:if g-1<0{c=e
goto a
}
*_i64(a,uint32(k))=0-g
goto n
}
func Fn8575(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,aE,aF,aG,p,V,aH,W,aI,u,X,Y,Z,aa,ab,aJ int32
var aK,v,w,x,ac,ad,aL,aM,aN,ae,aO,y,af,ag,ah,ai int32
var aP,z,aj,aQ,ak,aR,aS,aT,aU,b,q,k,l,e,aV,al int32
var aW,A,B,aX,am,aY,C,D,aZ,an,r,ao,f,s,ap,a0 int32
var a1,aq,c,g,a2,ar,E,a3,F,G,a4,as,H,a5,I,J int32
var a6,at,d,au,av,a7,a8,K,L,a9,aw,N,O,ba,ax,h int32
var i,n,j,bb,ay,bc,P,Q,bd,az,aA,be,R,S,bf,aB int32
var aC,t,bg,aD,o,bh,bi,T int32
var bj int64
U=0
aE=m.G0
aF=m.G4
if aE-aF<65536{goto m
}
aG=m.G0
p=aG-16
m.G0=p
V=1
aH= *_i32(a,uint32(l0)+28)
if aH!=V{goto n
}
u=l0+48
X=int32(*_u8(a,uint32(l0)+56))
if uint32((X-7)&255)<2{goto o
}
Y=u
Z=9
aa=1
ab=6
p:Fn11503(m,Z,aa,0,ab,Y)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto e
}
f:m.G0=p+16
return
m:base.Wasm_trap_unreachable()
for{}
o:if X&255==7{goto q
}
v=0
w= *(*int32)(unsafe.Add(a,_consts[52]))
if w==v{z=v
goto h
}
x= *_i32(a,uint32(w)+12)
ac=int32(*_u8(a,uint32(x)))
if ac==1{ai=x
goto i
}
ad= *_i32(a,uint32(w))
aL=int32(*_u8(a,uint32(ad)+24))
if aL&252==204{goto r
}
y=x
af=ac
s:switch af-1{case 0:ai=y
goto i
case 1:goto t
default:z=v
}
h:aj=z
u: *_i32(a,uint32(p))=aj
Fn10898(m,0,8192,9041755,p)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto e
}
ak= *_i32(a,uint32(u))
aR= *_i32(a,uint32(ak)+20)
aS= *_i32(a,uint32(aR)+56)
aT=m.T0[aS].(func(*base.Module,int32)int32)(m,ak)
a=m.M
aU=m.ExcPending
if aU!=0{goto e
}
b=aT
v:q=b+32
w:k=0
l= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(q))
aV= *_i32(a,uint32(b)+8)
al=aV&4
if al!=0{goto x
}
if uint32(l)<=uint32(e){f=k
goto a
}
aY= *_i32(a,uint32(b)+16)
C=e
D=aY+e<<5+8
y:aZ=int32(*_u8(a,uint32(D)))
if aZ!=0{r=C
goto j
}
an=C+1
if l!=an{C=an
D=D+32
goto y
}
f=k
a:s=f
z:if s==0{goto f
}
ap=int32(*_u8(a,uint32(s)+8))
if ap==12{goto A
}
aq=ap
B:if aq==0{goto C
}
n= *_i32(a,uint32(b)+20)
j= *_i32(a,uint32(q))
bb= *_i32(a,uint32(b)+8)
ay=bb&4
if ay!=0{goto D
}
if uint32(j)<uint32(n){goto E
}
*_i32(a,uint32(l1)+8)=1
b:goto f
n:W=1
Fn11502(m,W,W)
a=m.M
aI=m.ExcPending
if aI==0{Y=U
Z=V
aa=U
ab=0
goto p
}
e:return
q:aK= *_i32(a,uint32(u))
b=aK
goto v
i:aP= *_i32(a,uint32(ai)+8)
z=aP+20
goto h
t:ag= *_i32(a,uint32(y)+8)
if ag!=0{goto F
}
ah=8749315
G:aj=ah
goto u
r:aM= *(*int32)(unsafe.Add(a,_consts[53]))
aN= *_i32(a,uint32(ad)+16)
ae= *_i32(a,uint32(aM+aN<<2))
aO=int32(*_u8(a,uint32(ae)))
y=ae
af=aO
goto s
F:ah=ag+20
goto G
j:if uint32(l)<=uint32(r){f=k
goto a
}
ao= *_i32(a,uint32(b)+16)
if al!=0{goto H
}
f=ao+r<<5
goto a
x:if uint32(l)<=uint32(e){f=k
goto a
}
aW= *_i32(a,uint32(b)+16)
A=e
B=aW+e<<4+8
I:aX=int32(*_u8(a,uint32(B)))
if aX!=0{r=A
goto j
}
am=A+1
if l!=am{A=am
B=B+16
goto I
}
f=k
goto a
H:s=ao+r<<4
goto z
A:a0= *_i32(a,uint32(s))
a1=int32(*_u8(a,uint32(a0)+8))
aq=a1
goto B
C:c= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(q))
a2= *_i32(a,uint32(b)+8)
ar=a2&4
if ar!=0{goto J
}
H= -1
if uint32(c)<=uint32(g){i=H
goto c
}
a5= *_i32(a,uint32(b)+16)
I=g
J=a5+g<<5+8
K:a6=int32(*_u8(a,uint32(J)))
if a6!=0{d=I
au=H
goto k
}
at=I+1
if c!=at{I=at
J=J+32
goto K
}
i=H
c:if i==0{goto w
}
goto f
k:if uint32(c)<=uint32(d){i=au
goto c
}
av=c-1
if ar!=0{goto L
}
if d==av{h=c
goto d
}
a8= *_i32(a,uint32(b)+16)
N=a8+d<<5+40
O=d+1
M:ba=int32(*_u8(a,uint32(N)))
if ba==0{goto N
}
h=O
d: *_i32(a,uint32(q))=h
i=0
goto c
J:E= -1
if uint32(c)<=uint32(g){i=E
goto c
}
a3= *_i32(a,uint32(b)+16)
F=g
G=a3+g<<4+8
O:a4=int32(*_u8(a,uint32(G)))
if a4!=0{d=F
au=E
goto k
}
as=F+1
if c!=as{F=as
G=G+16
goto O
}
i=E
goto c
P:K=a7+d<<4+24
L=d+1
Q:a9=int32(*_u8(a,uint32(K)))
if a9==0{goto R
}
h=L
goto d
L:if d==av{h=c
goto d
}
a7= *_i32(a,uint32(b)+16)
goto P
R:aw=L+1
if aw!=c{K=K+16
L=aw
goto Q
}
h=c
goto d
N:ax=O+1
if ax!=c{N=N+32
O=ax
goto M
}
h=c
goto d
g: *_i32(a,uint32(l1)+8)=T
goto b
l:if uint32(n)<=uint32(t){goto S
}
if ay!=0{goto T
}
bg= *_i32(a,uint32(b)+16)
aD=bg+t<<5
o= *_i32(a,uint32(aD)+24)
if o!=0{goto U
}
bj= *_i64(a,uint32(aD)+16)
*_i64(a,uint32(l1))=bj
V:T=4
goto g
E:be= *_i32(a,uint32(b)+16)
R=j
S=be+j<<5+8
W:bf=int32(*_u8(a,uint32(S)))
if bf!=0{t=R
goto l
}
aB=1
aC=R+aB
if n!=aC{R=aC
S=S+32
goto W
}
T=aB
goto g
X:bc= *_i32(a,uint32(b)+16)
P=j
Q=bc+j<<4+8
Y:bd=int32(*_u8(a,uint32(Q)))
if bd!=0{t=P
goto l
}
az=1
aA=P+az
if n!=aA{P=aA
Q=Q+16
goto Y
}
T=az
goto g
D:if uint32(j)<uint32(n){goto X
}
*_i32(a,uint32(l1)+8)=1
goto b
S: *_i32(a,uint32(l1)+8)=1
goto b
T: *_i64(a,uint32(l1))=base.I64_extend_i32_u(t)
goto V
U: *_i32(a,uint32(l1))=o
bh=int32(*_u8(a,uint32(o)+4))
if bh&64==0{bi= *_i32(a,uint32(o))
*_i32(a,uint32(o))=bi+1
*_i32(a,uint32(l1)+8)=262
goto b
}
*_i32(a,uint32(l1)+8)=6
goto b
}
func Fn8764(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,b,f,j,k,l,c,z,g,A,B,h,n,o,i,d int32
var p,C,q,e,D,r,s,E,F,t,u,v,w,x int32
y=m.G0
b=y-1024
m.G0=b
if l2!=0{goto a
}
b:x=0
c:m.G0=b+1024
return x
a:f=0
d:j=1024
k=l2-f
if uint32(j)<=uint32(k){goto e
}
l=k
f:c=Fn11211(m,l1,b,l)
a=m.M
z=m.ExcPending
if z!=0{goto g
}
if c==0{x= -1
goto c
}
g= *_i32(a,uint32(l0))
if c&1!=0{goto h
}
h=g
n=b
o=c
i:if c!=1{goto j
}
v=h
k: *_i32(a,uint32(l0))=v
w=c+f
if uint32(w)<uint32(l2){f=w
goto d
}
goto b
e:l=j
goto f
g:return 0
h:A=int32(*_u8(a,uint32(b)))
B= *_i32(a,uint32((A^g)&255<<2)+uint32(_consts[54]))
h=B^int32(uint32(g)>>8)
n=b|1
o=c-1
goto i
j:i=h
d=n
p=o
l:C=int32(*_u8(a,uint32(d)))
q=255
e=2
D= *_i32(a,uint32((C^i)&q<<(uint(e)%32))+uint32(_consts[54]))
r=8
s=D^int32(uint32(i)>>(uint(r)%32))
E=int32(*_u8(a,uint32(d+1)))
F= *_i32(a,uint32((s^E)&q<<(uint(e)%32))+uint32(_consts[54]))
t=F^int32(uint32(s)>>(uint(r)%32))
u=p-e
if u!=0{i=t
d=d+e
p=u
goto l
}
v=t
goto k
}
func Fn9216(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,s,i,j,b,t,u,d,k,v,w,e,x,f,y int32
var l,z,c,n,A,o,B,p,q,r,C int32
g=0
h= *_i32(a,uint32(l1)+20)
if h==g{goto e
}
s= *_i32(a,uint32(l1)+16)
i=g
j=h
b=s
f:t=int32(*_u8(a,uint32(l1)+8))
if t&4!=0{goto g
}
u= *_i32(a,uint32(b)+24)
d=u
k=b+32
h:v=int32(*_u8(a,uint32(b)+8))
switch v{case 0:goto a
default:e=b
case 10:goto i
}
j:if d==0{goto b
}
x=int32(*_u8(a,uint32(e)+8))
if x!=7{goto b
}
f= *_i32(a,uint32(e))
y=int32(*_u8(a,uint32(f)+8))
if y&4!=0{goto a
}
l= *_i32(a,uint32(f)+20)
if l==0{goto a
}
z= *_i32(a,uint32(f)+16)
c=z
n=l<<5
k:A=int32(*_u8(a,uint32(c+8)))
if A==0{goto c
}
o= *_i32(a,uint32(c+24))
if o==0{goto c
}
Fn11245(m,l0,d+20,o+20,c)
a=m.M
B=m.ExcPending
if B!=0{goto d
}
c:p=32
q=n-p
if q!=0{c=c+p
n=q
goto k
}
a:r=j-1
if r!=0{i=d
j=r
b=k
goto f
}
return 0
e:return 0
b:Fn13880(m,8880882,0)
a=m.M
C=m.ExcPending
if C!=0{goto d
}
return-1
g:d=i
k=b+16
goto h
i:w= *_i32(a,uint32(b))
e=w+8
goto j
d:return 0
}
func Fn9231(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,u,i,v,j,w,x,b,y,z,A,B,k,l,n,o int32
var p,q,r,s,C,c,d,e,f,D,g,E,F,G,t,H int32
h=0
u= *_i32(a,uint32(l0)+28)
if u!=2{goto e
}
j=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==9{goto f
}
g:k= *(*int32)(unsafe.Add(a,_consts[41]))
if k!=0{goto h
}
l=9
i:if k!=0{goto j
}
n=14
k:c=l
d=j
e=n
f=1
c:Fn11503(m,c,f,0,e,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
b:Fn11185(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn11214(m,o,1,g,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F== -1{goto l
}
t=3
m: *_i32(a,uint32(l1)+8)=t
Fn11188(m,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
n:g=base.B2i32(s!=0)
goto b
o:g=0
goto b
e:i=2
Fn11502(m,i,i)
a=m.M
v=m.ExcPending
if v==0{c=1
d=h
e=h
f=0
goto c
}
a:return
d:o= *_i32(a,uint32(b)+20)
p=int32(*_u8(a,uint32(l0)+72))
if p==3{g=1
goto b
}
q=2
if p==q{goto o
}
r=l0- -64
s=Fn11523(m,r,2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if s!=2{goto n
}
c=9
d=r
e=q
f=2
goto c
f:x= *(*int32)(unsafe.Add(a,_consts[55]))
b= *_i32(a,uint32(j))
y= *_i32(a,uint32(b)+16)
if x==y{goto d
}
z= *(*int32)(unsafe.Add(a,_consts[56]))
A= *_i32(a,uint32(b)+16)
if z==A{goto d
}
Fn11510(m,1,8987137,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto g
h:l=1
goto i
j:n=0
goto k
l:t=2
goto m
}
func Fn9266(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var z,b,c,A,e,B,C,D,l,E,n,o,F,G,d,f int32
var p,H,g,h,i,q,r,I,J,K,s,L,j,t,u,v int32
var w,N,k,x,O,P,Q,y,R int32
z=m.G0
b=z-32
m.G0=b
c= *_i32(a,uint32(l1))
A=int32(*_u8(a,uint32(l1)+8))
if A==6{d=l1
f=c
goto b
}
*_i32(a,uint32(b)+16)=c
e= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=e
B= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=B
if e&65280!=0{goto f
}
l=e
g:if l&255==6{goto h
}
n=b+16
o=Fn11532(m,n,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if o!=0{d=n
f=o
goto b
}
Fn11508(m,1,4,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
y=b+16
i:Fn13803(m,y)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
j:m.G0=b+32
return
b:p=int32(*_u8(a,uint32(l2)+8))
if p!=7{goto k
}
P= *_i32(a,uint32(l2))
Fn9263(m,f,P,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c:if d!=b+16{goto j
}
y=d
goto i
f:C= *_i32(a,uint32(c))
*_i32(a,uint32(c))=C+1
D=int32(*_u8(a,uint32(b)+24))
l=D
goto g
h:E= *_i32(a,uint32(b)+16)
d=b+16
f=E
goto b
a:return
k:if p!=1{goto l
}
g=0
h= *(*int32)(unsafe.Add(a,_consts[52]))
if h==g{k=g
goto d
}
i= *_i32(a,uint32(h)+12)
q=int32(*_u8(a,uint32(i)))
if q==1{w=i
goto e
}
r= *_i32(a,uint32(h))
I=int32(*_u8(a,uint32(r)+24))
if I&252==204{goto m
}
j=i
t=q
n:switch t-1{case 0:w=j
goto e
case 1:goto o
default:k=g
}
d:x=k
p: *_i32(a,uint32(b))=x
Fn13878(m,8757823,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
l:Fn11508(m,2,7,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto c
e:N= *_i32(a,uint32(w)+8)
k=N+20
goto d
o:u= *_i32(a,uint32(j)+8)
if u!=0{goto q
}
v=8749315
r:x=v
goto p
m:J= *(*int32)(unsafe.Add(a,_consts[53]))
K= *_i32(a,uint32(r)+16)
s= *_i32(a,uint32(J+K<<2))
L=int32(*_u8(a,uint32(s)))
j=s
t=L
goto n
q:v=u+20
goto r
}
func Fn9706(m*base.Module,l0 int32){a:=m.M
var z,h,A,i,d,b,B,n,C,j,k,o,p,q,e,r int32
var f,s,D,E,t,u,g,F,l,v,G,H,c,w,I,J int32
var x,K,L,N,y,O,P int32
_=L
z=m.G0
h=z-16
m.G0=h
A= *_i32(a,uint32(l0)+24)
if A==0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[41]))
if i==0{goto a
}
d= *_i32(a,uint32(i)+16)
b= *(*int32)(unsafe.Add(a,_consts[57]))
if d!=b{goto d
}
t=i
u=b
e:g=Fn11640(m,u,t,8551057,6,1,h)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
l= *_i32(a,uint32(g))
v= *_i32(a,uint32(l)+20)
if v!=0{goto f
}
g:Fn13803(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=P+1
*_i32(a,uint32(g)+8)=775
*_i32(a,uint32(g))=l0
a:m.G0=h+16
return
d:B=int32(*_u8(a,uint32(b)+16))
if B&1!=0{goto h
}
q=d
i:e= *_i32(a,uint32(q)+8)
r=base.B2i32(e==b)
if e==b{f=r
goto c
}
if e!=0{q=e
goto i
}
f=r
c:s=f
j:if s==0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[57]))
E= *(*int32)(unsafe.Add(a,_consts[41]))
t=E
u=D
goto e
h:n= *_i32(a,uint32(d)+312)
if n==0{goto k
}
C= *_i32(a,uint32(d)+328)
j=C
k=n-1
l:o= *_i32(a,uint32(j))
p=base.B2i32(o==b)
if o==b{f=p
goto c
}
if k!=0{j=j+4
k=k-1
goto l
}
f=p
goto c
k:s=0
goto j
b:return
f:G= *_i32(a,uint32(l)+8)
H= *_i32(a,uint32(l)+16)
c=H
w=v
m:I=int32(*_u8(a,uint32(c+8)))
if I!=0{goto n
}
o:y=w-1
if y!=0{c=c+(32-G<<2&16)
w=y
goto m
}
goto g
n:J=int32(*_u8(a,uint32(c+9)))
if J!=0{goto p
}
q:L=Fn13301(m,l0,c)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto o
p:x= *_i32(a,uint32(c))
K= *_i32(a,uint32(x))
*_i32(a,uint32(x))=K+1
goto q
}
func Fn9787(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,g,d,h,c,i,j,e,f,k,l,n,o int32
if uint32(l1)<uint32(l2){goto d
}
e:i= *_i32(a,uint32(l0))
Fn9780(m,i,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l2
return 0
b:return 0
f:n= *_i32(a,uint32(l0))
Fn9780(m,n,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b
goto b
g:e= *_i32(a,uint32(l0))
f=b+1
*_i32(a,uint32(e)+16)=f
*_i32(a,uint32(e)+12)=b
k=Fn9784(m,l0,f,l2,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return k
d:b=l1
h:g=int32(*_u8(a,uint32(b)))
switch g-33{case 0,3,4,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto i
default:goto f
case 25:goto j
case 31:goto g
}
k:goto e
c:if uint32(c)<uint32(l2){b=c
goto h
}
goto k
j:c=b+1
goto c
i:d=Fn9783(m,l0,b,l2,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d!=0{c=d
goto c
}
goto b
a:return 0
}
func Fn9900(m*base.Module){a:=m.M
var b,i,j,k,c,l,n,d,o,p,e,q,f,r,g,s int32
var h,t int32
var u,v,w int64
_=o
b=Fn11413(m,48)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+16)=26
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
j=0
*_u8(a,uint32(b)+46)=uint8(j)
u= *(*int64)(unsafe.Add(a,_consts[58]))
*_i64(a,uint32(b)+20)=u
v= *(*int64)(unsafe.Add(a,_consts[59]))
*_i64(a,uint32(b)+28)=v
w= *(*int64)(unsafe.Add(a,_consts[60]))
*_i64(a,uint32(b)+36)=w
k=int32(*(*uint16)(unsafe.Add(a,_consts[61])))
*_u16(a,uint32(b)+44)=uint16(k)
c=Fn11413(m,24)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=48
*_u16(a,uint32(c)+20)=uint16(n)
d=1
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=644245094401
o=Fn13409(m,b,c,4,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e= *_i32(a,uint32(b)+4)
if e&64!=0{goto b
}
q= *_i32(a,uint32(b))
f=q-1
*_i32(a,uint32(b))=f
if f!=0{goto b
}
if e&128!=0{goto d
}
Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:g= *_i32(a,uint32(c)+4)
if g&64!=0{goto c
}
s= *_i32(a,uint32(c))
h=s-1
*_i32(a,uint32(c))=h
if h!=0{goto c
}
if g&128!=0{goto e
}
Fn11415(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:return
a:return
d:Fn38023(m,b)
a=m.M
goto b
e:Fn38023(m,c)
a=m.M
return
}
func Fn10002(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
d=m.G0
b=d+ -64
m.G0=b
c= *_i32(a,uint32(l1))
e= *_i32(a,uint32(c))
f=e&15
if e&240==16{goto c
}
switch f-1{case 0:goto d
case 1:goto e
default:}
a:m.G0=b- -64
return
c:switch f-1{case 0:goto f
case 1:default:goto a
}
j= *_i32(a,uint32(c)+8)
k= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+16)=k
Fn9927(m,8,10,9301778,9569377,d+-48)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
f:g= *_i32(a,uint32(c)+8)
h= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b))=h
Fn9927(m,8,10,9301778,9563325,b)
a=m.M
i=m.ExcPending
if i==0{goto a
}
b:return
e:s= *_i32(a,uint32(c)+8)
t= *_i32(a,uint32(s)+8)
u= *_i32(a,uint32(c)+12)
v= *_i32(a,uint32(u)+8)
*_i32(a,uint32(b)+52)=v
*_i32(a,uint32(b)+48)=t
Fn9927(m,8,10,9301778,9565615,d+-16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
d:n= *_i32(a,uint32(c)+8)
o= *_i32(a,uint32(n)+8)
p= *_i32(a,uint32(c)+12)
q= *_i32(a,uint32(p)+8)
*_i32(a,uint32(b)+36)=q
*_i32(a,uint32(b)+32)=o
Fn9927(m,8,10,9301778,9565588,d+-32)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
goto a
}
func Fn10018(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,Q,g,v,w,k,l,n,x,y,z,o,A,p,R,c int32
var B,h,d,C,q,S,D,E,F,T,U,V,W,X,Y,r int32
var i,G,s,Z,H,t,e,I,aa,ab,ac,J,ad,ae,af,K int32
var u,b,L,ag,N,ah,O,j,ai,aj,P int32
f= *(*int32)(unsafe.Add(a,_consts[62]))
if f==0{goto f
}
if l0!=f{goto g
}
h:R= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(l1))=R
i:P=1
j:return P
c:B=0
h= *(*int32)(unsafe.Add(a,_consts[64]))
d=l0+20
if d!=0{goto k
}
W= *_i32(a,uint32(h))
X= *_i32(a,uint32(h)+12)
Y=base.I32_rem_u_s(int32(-1237862857),X)
r=0
i=B
G=W+Y<<2
l:s=0
Z= *_i32(a,uint32(G))
H= *_i32(a,uint32(Z))
if H==s{u=s
goto d
}
t=H
m:e= *_i32(a,uint32(t))
I= *_i32(a,uint32(e)+12)
if d==0{goto n
}
if I==1{goto a
}
ab= *_i32(a,uint32(e)+8)
if r!=ab{goto a
}
ac=int32(*_u8(a,uint32(i)))
J= *_i32(a,uint32(e)+4)
ad=int32(*_u8(a,uint32(J)))
if ac!=ad{goto a
}
ae=Fn37983(m,i,J,r)
a=m.M
if ae!=0{goto a
}
o:af= *_i32(a,uint32(e))
*_i32(a,uint32(l1))=af
u=1
d:if u==0{P=B
goto j
}
b= *(*int32)(unsafe.Add(a,_consts[62]))
if b==0{goto b
}
L= *_i32(a,uint32(b)+4)
if L&64!=0{goto b
}
ag= *_i32(a,uint32(b))
N=ag-1
*_i32(a,uint32(b))=N
if N!=0{goto b
}
if L&128!=0{goto p
}
Fn11415(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto q
}
b:O= *_i32(a,uint32(l1))
j= *_i32(a,uint32(O))
ai=int32(*_u8(a,uint32(j)+4))
if ai&64==0{goto r
}
s: *(*int32)(unsafe.Add(a,_consts[63]))=O
*(*int32)(unsafe.Add(a,_consts[62]))=j
goto i
f:Q= *_i32(a,uint32(l0)+16)
c=Q
goto c
g:g= *_i32(a,uint32(f)+16)
v= *_i32(a,uint32(l0)+16)
if g!=v{c=v
goto c
}
w=20
k=0
if g==k{p=k
goto e
}
l=f+w
n=l0+w
x=g
t:y=int32(*_u8(a,uint32(l)))
z=int32(*_u8(a,uint32(n)))
if y==z{goto u
}
p=y-z
e:if p!=0{c=g
goto c
}
goto h
u:o=1
A=x-o
if A!=0{l=l+o
n=n+o
x=A
goto t
}
p=k
goto e
k:if c==0{goto v
}
C=5381
q=d
w:S=int32(*_i8(a,uint32(q)))
D=S^C*33
E=q+1
if uint32(E)<uint32(d+c){C=D
q=E
goto w
}
F=D
x:T= *_i32(a,uint32(h))
U= *_i32(a,uint32(h)+12)
V=base.I32_rem_u_s(F,U)
r=c
i=d
G=T+V<<2
goto l
v:F=5381
goto x
y:u=s
goto d
a:K= *_i32(a,uint32(t)+8)
if K!=0{t=K
goto m
}
goto y
n:if I==0{goto a
}
aa= *_i32(a,uint32(e)+4)
if aa==i{goto o
}
goto a
p:Fn38023(m,b)
a=m.M
goto b
q:return 0
r:aj= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aj+1
goto s
}
func Fn10190(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,r,s,c,d,f,g,t,u,j,e,v int32
var k,l,h,i,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K int32
var L,N,O,P int64
n=m.G0
b=n-96
m.G0=b
o= *(*int32)(unsafe.Add(a,_consts[65]))
*_i32(a,uint32(b)+88)=o
L= *(*int64)(unsafe.Add(a,_consts[66]))
*_i64(a,uint32(b)+80)=L
N= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(b)+72)=N
p=int32(*_u16(a,uint32(l1)+28))
*_i32(a,uint32(b)+64)=int32(uint32(p)>>1)
Fn9948(m,b+72,9844101,b- -64)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+48)=r
Fn9948(m,b+72,9844101,b+48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c=b+72
d=2
f= *_i32(a,uint32(c)+4)
if f==0{goto b
}
g= *_i32(a,uint32(c))
if g==0{goto b
}
if uint32(f-1)<uint32(d+g){goto b
}
t= *_i32(a,uint32(c)+8)
h=t
i=g
c:base.MemoryCopy(m,h+i,int32(9844168),d)
w= *_i32(a,uint32(c)+8)
x= *_i32(a,uint32(c))
y=0
*_u8(a,uint32(w+x+d))=uint8(y)
z= *_i32(a,uint32(c))
*_i32(a,uint32(c))=z+d
O=Fn9959(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
P= *(*int64)(unsafe.Add(a,_consts[68]))
*_f64(a,uint32(b)+32)=base.F64_div(base.F64_convert_i64_u(O-P),float64(1e+09))
Fn9948(m,b+72,9844161,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[69]))
D= *_i32(a,uint32(C+8))
*_i32(a,uint32(b)+16)=D
Fn9948(m,b+72,9724119,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b))=G
Fn9881(m,F,8635152,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0))
Fn9882(m,I)
a=m.M
J=m.ExcPending
if J==0{K= *_i32(a,uint32(b)+80)
Fn38023(m,K)
a=m.M
m.G0=b+96
return
}
a:return
b:u= *_i32(a,uint32(c)+8)
j=1026
e=Fn38025(m,u,f+j)
a=m.M
*_i32(a,uint32(c)+8)=e
v= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=v+j
k= *_i32(a,uint32(c))
if k!=0{h=e
i=k
goto c
}
l=0
*_u8(a,uint32(e))=uint8(l)
h=e
i=l
goto c
}
func Fn10368(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,c,i,aa,E,ab,ac,ad,ae,af,F,G,s,d,t,e int32
var u,ag,ah,v,H,I,J,l,n,ai,aj,ak,al,K,L,w int32
var f,x,g,y,am,an,z,N,O,P,o,p,ao,ap,aq,ar int32
var h,as,at,au,av,j,b,Q,q,A,R,S,aw,B,T,ax int32
var U,ay,r,az,V,aA,W,X,aB,aC,k,Y,aD,aE,C,aF int32
var aG,D int32
Z=m.G0
c=Z-4240
m.G0=c
i=Fn15451(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if i==0{goto i
}
E=Fn15466(m,l0,9362624)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn15462(m,i,E)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[ad].(func(*base.Module,int32))(m,E)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(i))
if af==0{h=l0
goto f
}
F=9440385
G=int32(*_u8(a,uint32(l0)))
if G!=0{goto j
}
J=F
k:l=J
n=0
d:ai=Fn37838(m,n)
a=m.M
aj=int32(*_u8(a,uint32(l)))
ak=Fn37838(m,aj)
a=m.M
if ai-ak==0{goto l
}
K=9436976
L=int32(*_u8(a,uint32(l0)))
if L!=0{goto m
}
P=K
n:o=P
p=0
e:ao=Fn37838(m,p)
a=m.M
ap=int32(*_u8(a,uint32(o)))
aq=Fn37838(m,ap)
a=m.M
if ao-aq!=0{goto o
}
ar=int32(*_u8(a,uint32(l0)+17))
if ar==0{goto b
}
h=l0+16
f:as=Fn13814(m,h,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto p
}
q:j=Fn37997(m,h)
a=m.M
if j!=0{goto r
}
s:b=c+144
Q=0
if j==Q{goto t
}
q=b+j
A=Q
u:R=A+(q-1)
if uint32(R)<uint32(b){goto v
}
S=A-1
aw=int32(*_u8(a,uint32(R)))
if aw==47{A=S
goto u
}
B=S
w:T=B+(q-1)
if uint32(T)<uint32(b){goto x
}
U=B-1
ay=int32(*_u8(a,uint32(T)))
if ay!=47{B=U
goto w
}
r=U
y:az=int32(*_u8(a,uint32(r+q)))
if az!=47{goto z
}
V=r-1
if uint32(b)<=uint32(q+V){r=V
goto y
}
aA=47
*_u16(a,uint32(b))=uint16(aA)
k=1
c:if k==0{C=l1
goto g
}
Y=144
base.MemoryFill(m,c,int32(0),Y)
aD=Fn14104(m,c+Y,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto b
}
C=l1
g:Fn15450(m,i)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
D=C
h:m.G0=c+4240
return D
a:return 0
i:D=0
goto h
b:Fn15450(m,i)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
D=0
goto h
j:s=l0+1
d=F
t=7
e=G
A:u=int32(*_u8(a,uint32(d)))
if u==0{l=d
n=e
goto d
}
if t==0{l=d
n=e
goto d
}
if e!=u{goto B
}
C:v=1
H=d+v
I=int32(*_u8(a,uint32(s)))
if I!=0{s=s+v
d=H
t=t-v
e=I
goto A
}
J=H
goto k
B:ag=Fn37838(m,e)
a=m.M
ah=Fn37838(m,u)
a=m.M
if ag!=ah{l=d
n=e
goto d
}
goto C
l:al=int32(*_u8(a,uint32(l0)+8))
if al==0{goto b
}
h=l0+7
goto f
m:w=l0+1
f=K
x=16
g=L
D:y=int32(*_u8(a,uint32(f)))
if y==0{o=f
p=g
goto e
}
if x==0{o=f
p=g
goto e
}
if g!=y{goto E
}
F:z=1
N=f+z
O=int32(*_u8(a,uint32(w)))
if O!=0{w=w+z
f=N
x=x-z
g=O
goto D
}
P=N
goto n
E:am=Fn37838(m,g)
a=m.M
an=Fn37838(m,y)
a=m.M
if am!=an{o=f
p=g
goto e
}
goto F
o:C=l0
goto g
p:au=Fn10879(m,h,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto b
}
goto q
r:base.MemoryCopy(m,c+144,h,j)
goto s
t:k=0
goto c
v:aC=47
*_u16(a,uint32(b))=uint16(aC)
k=1
goto c
x:ax=46
*_u16(a,uint32(b))=uint16(ax)
k=1
goto c
z:W=j+r
X=1
aB=0
*_u8(a,uint32(W+b+X))=uint8(aB)
k=W+X
goto c
}
func Fn10386(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,i,j,k,h,c,e,l,f,n,o,g,p,q int32
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(b)+60)=l2
i=int32(*_u8(a,uint32(l1)))
if i!=37{goto b
}
j=int32(*_u8(a,uint32(l1)+1))
if j!=115{goto b
}
k=int32(*_u8(a,uint32(l1)+2))
if k!=0{goto b
}
h= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=h+4
c= *_i32(a,uint32(h))
e=Fn38006(m,c,9526846)
a=m.M
if e!=0{goto d
}
f=Fn38006(m,c,9517292)
a=m.M
if f!=0{goto e
}
*_i32(a,uint32(b))=c
Fn423(m,l0,8635152,b)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
a:m.G0=b- -64
return
b:g=0
p= *_i32(a,uint32(b)+60)
Fn421(m,g,l0,l1,p,g,g)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
goto a
d: *_i32(a,uint32(b)+40)=8822787
*_i32(a,uint32(b)+44)=e+25
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=e-c
Fn423(m,l0,8605576,d+-32)
a=m.M
l=m.ExcPending
if l==0{goto a
}
c:return
e: *_i32(a,uint32(b)+24)=8558351
*_i32(a,uint32(b)+28)=f+27
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=f-c
Fn423(m,l0,8605576,d+-48)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
goto a
goto a
}
func Fn10482(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,k,l int64
var c,b,n,o,p,f,q,r,s,t,g,h,u,i,v,w int32
var x,y,j int32
d=0
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+24)=d
n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -40
*_i32(a,uint32(b))=c+ -28
*_i32(a,uint32(b)+4)=c+ -8
*_i32(a,uint32(b)+8)=c+ -16
*_i32(a,uint32(b)+12)=c+ -24
o=Fn11538(m,n,8794498,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
f= *_i32(a,uint32(b)+36)
q= *_i32(a,uint32(f)+16)
if q==0{goto d
}
e= *_i64(a,uint32(b)+56)
if e<0{goto e
}
t= *_i32(a,uint32(l0)+16)
g=t-32
h= *_i32(a,uint32(g))
if h==0{goto c
}
u=int32(*_u8(a,uint32(h)+14))
if u!=1{goto c
}
i=0
Fn13876(m,i,9049254,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b- -64
return
a:return
d:Fn11516(m,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
e:Fn11511(m,2,9434711,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
c:k= *_i64(a,uint32(b)+48)
l= *_i64(a,uint32(b)+40)
w= *_i32(a,uint32(b)+24)
x=Fn10479(m,g,f+20,0,k,l,e,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto f
}
j=3
g: *_i32(a,uint32(l1)+8)=j
goto b
f:j=2
goto g
}
func Fn10483(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,f,d,c,o,p,g,q,r,h,e,s int32
var t,u,v,w int32
var i int64
j=m.G0
b=j-48
m.G0=b
*_i64(a,uint32(b)+24)=8192
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+40
*_i32(a,uint32(b)+4)=b+36
*_i32(a,uint32(b)+8)=b+44
*_i32(a,uint32(b)+12)=b+24
l=Fn11538(m,k,8784375,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
f= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(f-32))
if d!=0{goto c
}
d:Fn13880(m,8521288,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+48
return
a:return
e:p=int32(*_u8(a,uint32(d)+14))
if p==1{goto f
}
r= *_i32(a,uint32(b)+44)
h=0
e=Fn10522(m,r,h,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if e==0{goto g
}
t= *_i32(a,uint32(b)+40)
u= *_i32(a,uint32(b)+24)
i=Fn37413(m,c,t,e,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i64(a,uint32(f-16))=i
if i== -1{goto h
}
if c!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=3
goto b
c:c= *_i32(a,uint32(d))
if c!=0{goto e
}
goto d
f:g=0
Fn13876(m,g,9049254,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=2
goto b
h:Fn37479(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:Fn37396(m,c+8)
a=m.M
goto j
}
func Fn10559(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,b,h,e,p,q,r,s,t,u,i,v,w,x int32
var y,z,A,f,B,C,c,d,D,j,E,F,k,G,g int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
b=o-32
m.G0=b
h= *_i32(a,uint32(l0)+8)
e=0
p= *_i32(a,uint32(l0)+136)
q= *_i32(a,uint32(l0)+88)
r= *_i32(a,uint32(l0)+788)
s= *_i32(a,uint32(l0)+864)
t= *_i32(a,uint32(s)+180)
u= *_i32(a,uint32(h)+72)
i=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,h,9,e,e,e,l0+700,p,q,r,t,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{g=i
goto b
}
w= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(w)+48)
m.T0[x].(func(*base.Module,int32))(m,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+20)
A= *_i32(a,uint32(z))
f=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l0,b+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if f==0{goto d
}
e:F= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(F)+8)
if k==0{g=f
goto b
}
m.T0[k].(func(*base.Module,int32))(m,b+12)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=f
b:m.G0=b+32
return g
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:C= *_i32(a,uint32(b)+24)
c= *_i32(a,uint32(b)+28)
d=Fn11462(m,(c+28)&-8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto f
}
g: *_i32(a,uint32(l1))=d
E=0
*_u8(a,uint32(c+j))=uint8(E)
goto e
f:base.MemoryCopy(m,j,C,c)
goto g
}
func Fn10813(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,d,b,l,n,e,o,p,q,r,f,s,t,c int32
var u,g,v,w,x,h,y int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
m.G0=k-32
d= *_i32(a,uint32(l1)+4)
if 8<=uint32(d){goto d
}
if d!=7{goto a
}
f= *_i32(a,uint32(l1))
s= *_i32(a,uint32(f))
t=int32(*_u16(a,uint32(f+4)))
if s^980444020|(t^12079)!=0{goto a
}
c=76
b:u= *_i32(a,uint32(l0))
g= *_i32(a,uint32(u+c))
if g!=0{h=g
goto e
}
a:v= *_i32(a,uint32(l2)+556)
w= *_i32(a,uint32(v)+4)
m.T0[w].(func(*base.Module,int32,int32,int32,int32))(m,l2,2002,9431854,8932215)
a=m.M
x=m.ExcPending
if x!=0{goto f
}
h=0
e:y=m.G0
m.G0=y+32
return h
c:base.Wasm_trap_unreachable()
for{}
d:b= *_i32(a,uint32(l1))
l= *_i32(a,uint32(b))
n= *_i32(a,uint32(b+3))
if l^1701865840|(n^791624293)==0{goto g
}
e=76
o= *_i32(a,uint32(b))
p=int32(*_u16(a,uint32(b+4)))
if o^980444020|(p^12079)==0{c=e
goto b
}
q= *_i32(a,uint32(b))
r= *_i32(a,uint32(b+3))
if q^2020175477|(r^791624312)==0{c=e
goto b
}
goto a
g:c=72
goto b
f:return 0
}
func Fn10878(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,l,b,g,n,o,p,h,q,c,r,i,j,s,d,t int32
var k,u,v,w,x,y,z,e int32
f=0
l=m.G0
b=l-32
m.G0=b
g= *(*int32)(unsafe.Add(a,_consts[71]))
if g==f{e=f
goto b
}
n=int32(*_u8(a,uint32(g)))
if n==0{e=f
goto b
}
o=Fn37997(m,l0)
a=m.M
if 4096<=uint32(o){goto f
}
h=Fn11471(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=h
g:if c==0{goto c
}
r=int32(*_u8(a,uint32(c)))
if r==0{goto c
}
i=58
j=Fn37989(m,c,i)
a=m.M
s=int32(*_u8(a,uint32(j)))
if s==i{goto h
}
d=0
i:if d!=0{goto j
}
k=0
k:u=Fn10880(m,c,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{c=k
goto g
}
Fn11415(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=0
b:m.G0=b+32
return e
d:e= -1
goto b
f: *_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=4096
Fn10898(m,0,2,8632182,b)
a=m.M
p=m.ExcPending
if p==0{*(*int32)(unsafe.Add(a,_consts[72]))=28
goto d
}
a:return 0
c:if l1!=0{goto l
}
e:Fn11415(m,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[72]))=63
goto d
h:d=j
goto i
j:t=0
*_u8(a,uint32(d))=uint8(t)
k=d+1
goto k
l: *_i32(a,uint32(b)+16)=l0
x= *(*int32)(unsafe.Add(a,_consts[71]))
*_i32(a,uint32(b)+20)=x
Fn10898(m,0,2,9521882,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto e
goto e
}
func Fn10988(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,c,j,k,l,n,o,e,p,q,f,r,s int32
var t,u int32
var d int64
_=l
g=m.G0
b=g-48
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto e
}
c= *(*int32)(unsafe.Add(a,_consts[73]))
if c==0{goto f
}
k=int32(*_u8(a,uint32(c)+4))
if k&16!=0{goto g
}
s= *_i32(a,uint32(c))
t= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=s+20
Fn10898(m,8786758,8,9535716,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
e:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto b
}
a:return
f:Fn10898(m,8786758,8,8890730,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:d=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=2
l=Fn10965(m,c,b+12)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=int32(*_u8(a,uint32(b)+28))
if o&1==0{goto c
}
e= *_i32(a,uint32(b)+16)
if e==0{goto c
}
Fn11415(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+16)=0
c:q=int32(*_u8(a,uint32(b)+44))
if q&1==0{goto d
}
f= *_i32(a,uint32(b)+32)
if f==0{goto d
}
Fn11415(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn11239(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,k,c,l,b,n,o,p,g,h,q,r,d,s,t,u int32
var v,w,i,x,j,y,z,A,e int32
_=z
f=0
k=m.G0
c=k-16
m.G0=c
if l0==f{e=f
goto b
}
l=int32(*_u8(a,uint32(l0)))
if l==0{e=f
goto b
}
*_i32(a,uint32(c)+12)=l0
b=Fn11236(m,l0,c+12,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto e
}
p= *_i32(a,uint32(b))
g= *_i32(a,uint32(p)+16)
if g==0{goto f
}
r= *_i32(a,uint32(c)+12)
d=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,b,r,8685424,l1&-9,0,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if d!=0{goto g
}
if l1&8==0{goto c
}
if b!=0{goto h
}
c:if b==0{goto d
}
i= *(*int32)(unsafe.Add(a,_consts[74]))
if i==0{goto d
}
x= *_i32(a,uint32(b))
j= *_i32(a,uint32(x)+20)
y=Fn37997(m,j)
a=m.M
z=Fn13311(m,i,j,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d:e=d
b:m.G0=c+16
return e
a:return 0
e:Fn11189(m,9151078,l2,l1,21,8400583,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=f
goto b
f:h=0
Fn11192(m,b,l2,l1,2,1,40,9035402,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=h
goto b
g: *_i32(a,uint32(d)+56)=b
t= *_i32(a,uint32(d)+100)
*_i32(a,uint32(d)+100)=t|66
goto c
h:u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+20)
Fn11197(m,v,l2,8400583)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
goto c
}
func Fn11423(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,d,j,e,k,l,s,f,n,o,p,c,g,t,q int32
var u,h,r,v,w,x,y,z,A,B int32
i=8
if uint32(l1)<=uint32(i){goto b
}
b=l1
c:if uint32(l1)<=3072{goto d
}
if uint32(l1)<=2093056{goto e
}
z=Fn11426(m,l0,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return z
b:b=i
goto c
f:Fn11412(m,9034478)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:d=b-1
if uint32(l1)<=64{goto g
}
j=base.I32_clz(d)
e=int32(uint32(d)>>(uint(29-j)%32))-j<<2+104
h:k=e<<2
l= *_i32(a,uint32(k)+uint32(_consts[75]))
s= *_i32(a,uint32(l0)+8)
f=l+s
*_i32(a,uint32(l0)+8)=f
n= *_i32(a,uint32(l0)+12)
if uint32(f)<uint32(n){goto i
}
o=f
j: *_i32(a,uint32(l0)+12)=o
p=l0+k+20
c= *_i32(a,uint32(p))
if c!=0{goto k
}
v=Fn11424(m,l0,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return v
g:e=int32(uint32(d)>>3)
goto h
i:o=n
goto j
k:g= *_i32(a,uint32(c))
if g!=0{goto l
}
m: *_i32(a,uint32(p))=g
return c
l:t= *_i32(a,uint32(l0)+16)
q=c+l-4
u= *_i32(a,uint32(q))
h=t^(u^q)
r=8
if g!=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(r)%32))^base.I32_rotr(h,r){goto f
}
goto m
a:return 0
e:x=Fn11425(m,l0,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return x
}
func Fn11512(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,b,q,d,r,f,s,t,g,u,c,e,v,h,i,j int32
var w,k,x,l,y,n,z,o,A int32
p=m.G0
b=p-32
m.G0=b
q= *(*int32)(unsafe.Add(a,_consts[41]))
if q!=0{goto b
}
d=Fn12011(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
if l1==f{c=f
goto c
}
if l2==0{c=f
goto c
}
s= *_i32(a,uint32(l1)+20)
if uint32(s)<uint32(l2){c=f
goto c
}
t= *_i32(a,uint32(l1)+28)
g=20
u= *_i32(a,uint32(t+l2*g-g))
c=u+g
c:e=Fn13851(m,0,l3,l4)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b+20))=e
if c!=0{goto e
}
h=9844351
f: *_i32(a,uint32(b+16))=h
if c!=0{goto g
}
i=9844351
h: *_i32(a,uint32(b)+12)=i
if c!=0{goto i
}
j=9844351
j: *_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=d
Fn13876(m,l0,9201627,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
k= *_i32(a,uint32(e)+4)
if k&64!=0{goto d
}
x= *_i32(a,uint32(e))
l=x-1
*_i32(a,uint32(e))=l
if l!=0{goto d
}
if k&128!=0{goto k
}
Fn11415(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d:n= *_i32(a,uint32(d)+4)
if n&64!=0{goto b
}
z= *_i32(a,uint32(d))
o=z-1
*_i32(a,uint32(d))=o
if o!=0{goto b
}
if n&128!=0{goto l
}
Fn11415(m,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b+32
return
a:return
e:h=9560404
goto f
g:i=c
goto h
i:j=9582593
goto j
k:Fn38023(m,e)
a=m.M
goto d
l:Fn38023(m,d)
a=m.M
goto b
}
func Fn11519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,e,h,b,k,z,A,l,n,B,o,c,C,D,p,E int32
var i,j,q,r,s,f,t,g,u,F,v,w,G,H,I,x int32
var d int32
y=m.G0
e=y-16
m.G0=e
h=int32(*_u8(a,uint32(l0)+8))
b= *_i32(a,uint32(l1))
if l3==0{goto d
}
k=1
if h!=k{goto d
}
*_i32(a,uint32(l1))=0
d=k
a:m.G0=e+16
return d
d:if h==6{goto e
}
if h==8{goto g
}
h:l=0
*_i32(a,uint32(l1))=l
if l3!=0{goto i
}
n=30
j:Fn11508(m,l2,n,l0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
d=l
goto a
e:o= *_i32(a,uint32(l0))
c=Fn12028(m,o)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*_i32(a,uint32(l1))=c
if b!=0{goto k
}
v=c
l:if v!=0{goto m
}
if l3!=0{goto n
}
w=30
o:Fn11508(m,l2,w,l0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
d=0
goto a
g:z=Fn11520(m,l0,l2)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z!=0{goto e
}
goto h
b:return 0
i:n=31
goto j
f:H= *_i32(a,uint32(b)+4)
*_i32(a,uint32(e)+4)=o
*_i32(a,uint32(e))=H
Fn11510(m,l2,8760560,e)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
x=0
*_i32(a,uint32(l1))=x
d=x
goto a
k:if c==0{goto f
}
if c==b{goto p
}
D=int32(*_u8(a,uint32(b)+16))
if D&1!=0{goto q
}
s=c
r:f= *_i32(a,uint32(s)+8)
t=base.B2i32(f==b)
if f==b{g=t
goto c
}
if f!=0{s=f
goto r
}
g=t
c:u=g
s:if u==0{goto f
}
F= *_i32(a,uint32(l1))
v=F
goto l
p:d=1
goto a
q:p= *_i32(a,uint32(c)+312)
if p==0{goto t
}
E= *_i32(a,uint32(c)+328)
i=E
j=p-1
u:q= *_i32(a,uint32(i))
r=base.B2i32(q==b)
if q==b{g=r
goto c
}
if j!=0{i=i+4
j=j-1
goto u
}
g=r
goto c
t:u=0
goto s
m:d=1
goto a
n:w=31
goto o
}
func Fn11668(m*base.Module,l0 int32)int32{a:=m.M
var ar,as,at,b,h,i,au,o,N,p,q,O,P,av,aw,ax int32
var c,j,k,ay,r,Q,s,t,R,S,az,u,T,U,v,V int32
var w,x,W,X,aA,y,Y,e,Z,aB,z,aa,ab,A,ac,B int32
var C,ad,ae,aC,aD,aE,d,l,n,aF,D,af,E,F,ag,ah int32
var aG,G,ai,aj,H,ak,I,J,al,am,aH,K,an,f,ao,aI int32
var L,ap,g,aq,aJ int32
ar=m.G0
as=m.G4
if ar-as<65536{goto g
}
at=m.G0
m.G0=at-32
b=l0
h=0
h:i=int32(*_u16(a,uint32(b)))
if i!=3{goto i
}
au= *_i32(a,uint32(b)+16)
b=au
h=h+24
goto h
g:base.Wasm_trap_unreachable()
for{}
d:aJ=m.G0
m.G0=aJ+32
return aq
a:aq=g+h
goto d
j:g=12
goto a
k:aq=h+24
goto d
l:if i&128!=0{goto m
}
ab=8
A=int32(uint32(i)>>(uint(ab)%32))
ac=A<<2+ab
if A==0{g=ac
goto a
}
B=b+8
C=ac
ad=A
n:ae= *_i32(a,uint32(B))
if ae!=0{goto o
}
L=C
p:ap=ad-1
if ap!=0{B=B+4
C=L
ad=ap
goto n
}
g=L
goto a
i:switch i+ -64{case 0,1:goto k
case 2:goto j
default:}
goto l
m:o= *_i32(a,uint32(b)+8)
N=o<<2+12
if o==0{g=N
goto a
}
p=b+12
q=N
O=o
q:P= *_i32(a,uint32(p))
if P!=0{goto r
}
z=q
s:aa=O-1
if aa!=0{p=p+4
q=z
O=aa
goto q
}
g=z
goto a
r:av=m.G0
aw=m.G4
if av-aw<65536{goto t
}
ax=m.G0
m.G0=ax-32
c=P
j=0
u:k=int32(*_u16(a,uint32(c)))
if k!=3{goto v
}
ay= *_i32(a,uint32(c)+16)
c=ay
j=j+24
goto u
w:z=Z+q
goto s
t:base.Wasm_trap_unreachable()
for{}
e:aB=m.G0
m.G0=aB+32
goto w
b:Z=e+j
goto e
x:e=12
goto b
y:Z=j+24
goto e
z:if k&128!=0{goto A
}
U=8
v=int32(uint32(k)>>(uint(U)%32))
V=v<<2+U
if v==0{e=V
goto b
}
w=c+8
x=V
W=v
B:X= *_i32(a,uint32(w))
if X!=0{goto C
}
y=x
D:Y=W-1
if Y!=0{w=w+4
x=y
W=Y
goto B
}
e=y
goto b
v:switch k+ -64{case 0,1:goto y
case 2:goto x
default:}
goto z
A:r= *_i32(a,uint32(c)+8)
Q=r<<2+12
if r==0{e=Q
goto b
}
s=c+12
t=Q
R=r
E:S= *_i32(a,uint32(s))
if S!=0{goto F
}
u=t
G:T=R-1
if T!=0{s=s+4
t=u
R=T
goto E
}
e=u
goto b
F:az=Fn11668(m,S)
a=m.M
u=az+t
goto G
C:aA=Fn11668(m,X)
a=m.M
y=aA+x
goto D
o:aC=m.G0
aD=m.G4
if aC-aD<65536{goto H
}
aE=m.G0
m.G0=aE-32
d=ae
l=0
I:n=int32(*_u16(a,uint32(d)))
if n!=3{goto J
}
aF= *_i32(a,uint32(d)+16)
d=aF
l=l+24
goto I
K:L=ao+C
goto p
H:base.Wasm_trap_unreachable()
for{}
f:aI=m.G0
m.G0=aI+32
goto K
c:ao=f+l
goto f
L:f=12
goto c
M:ao=l+24
goto f
N:if n&128!=0{goto O
}
aj=8
H=int32(uint32(n)>>(uint(aj)%32))
ak=H<<2+aj
if H==0{f=ak
goto c
}
I=d+8
J=ak
al=H
P:am= *_i32(a,uint32(I))
if am!=0{goto Q
}
K=J
R:an=al-1
if an!=0{I=I+4
J=K
al=an
goto P
}
f=K
goto c
J:switch n+ -64{case 0,1:goto M
case 2:goto L
default:}
goto N
O:D= *_i32(a,uint32(d)+8)
af=D<<2+12
if D==0{f=af
goto c
}
E=d+12
F=af
ag=D
S:ah= *_i32(a,uint32(E))
if ah!=0{goto T
}
G=F
U:ai=ag-1
if ai!=0{E=E+4
F=G
ag=ai
goto S
}
f=G
goto c
T:aG=Fn11668(m,ah)
a=m.M
G=aG+F
goto U
Q:aH=Fn11668(m,am)
a=m.M
K=aH+J
goto R
}
func Fn11682(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,b,l,c,r,s,t,d,u,e,v,f,w,x,y,g int32
var n,z,A,B,h,C,i,D,j,E,F,G,o,k,H,I int32
var p,J int32
_,_=w,E
q= *_i32(a,uint32(l2)+8)
if q!=0{goto b
}
c:return
b:b=l2+12
l=0
d:c= *_i32(a,uint32(b))
r=int32(*_u16(a,uint32(c)))
if r==64{goto e
}
d= *_i32(a,uint32(l0))
if d==0{goto f
}
u= *_i32(a,uint32(d)+16)
e=u+1
v= *_i32(a,uint32(l0)+4)
if uint32(e)<uint32(v){g=e
n=d
goto g
}
f=e
h:w=Fn13743(m,l0,f,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0))
g=f
n=y
g:z=123
*_u8(a,uint32(g+n+19))=uint8(z)
A= *_i32(a,uint32(l0))
*_i32(a,uint32(A)+16)=g
Fn11674(m,l0,c,0,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h= *_i32(a,uint32(l0))
if h==0{goto i
}
C= *_i32(a,uint32(h)+16)
i=C+1
D= *_i32(a,uint32(l0)+4)
if uint32(i)<uint32(D){o=h
k=i
goto j
}
j=i
k:E=Fn13743(m,l0,j,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0))
o=G
k=j
j:H=125
*_u8(a,uint32(o+k+19))=uint8(H)
I= *_i32(a,uint32(l0))
*_i32(a,uint32(I)+16)=k
l:p=l+1
J= *_i32(a,uint32(l2)+8)
if uint32(p)<uint32(J){b=b+4
l=p
goto d
}
goto c
e:s= *_i32(a,uint32(c)+8)
Fn11686(m,l0,l1,s)
a=m.M
t=m.ExcPending
if t==0{goto l
}
a:return
f:f=1
goto h
i:j=1
goto k
}
func Fn11834(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,d,s,t,u,g,h,v,N,w,O,x,i,y int32
var j,P,Q,c,z,A,R,B,C,D,k,l,E,S,F,T int32
var G,n,H,o,I,J,U,b,K,e,V,f,W,L,X,Y int32
var Z int32
if l1==0{b=l0
goto a
}
p= *_i32(a,uint32(l0)+16)
q= *(*int32)(unsafe.Add(a,_consts[44]))
r= *_i32(a,uint32(q)+260)
d= *_i32(a,uint32(r)+16)
if p==d{goto f
}
c=p
z=q
g:A= *_i32(a,uint32(z)+264)
R= *_i32(a,uint32(A)+16)
if R!=c{b=l0
goto a
}
B=20
C=l0+B
D=A+B
if C==D{goto h
}
if c==0{goto b
}
k=C
l=D
E=c
i:S=int32(*_u8(a,uint32(k)))
F=int32(*_u8(a,uint32(S)+uint32(_consts[76])))
T=int32(*_u8(a,uint32(l)))
G=int32(*_u8(a,uint32(T)+uint32(_consts[76])))
if F==G{goto j
}
o=F-G
c:if o!=0{b=l0
goto a
}
I= *_i32(a,uint32(l1)+8)
if I==0{b=l0
goto a
}
J=I
k:U= *_i32(a,uint32(J)+4)
b=U
a:K=b+20
e=Fn37997(m,K)
a=m.M
V= *_i32(a,uint32(b)+16)
if e!=V{goto l
}
Y=int32(*_u8(a,uint32(b)+4))
if Y&64==0{goto m
}
n:return b
f:s=20
t=l0+s
u=r+s
if t==u{goto o
}
if d==0{goto d
}
g=t
h=u
v=d
p:N=int32(*_u8(a,uint32(g)))
w=int32(*_u8(a,uint32(N)+uint32(_consts[76])))
O=int32(*_u8(a,uint32(h)))
x=int32(*_u8(a,uint32(O)+uint32(_consts[76])))
if w==x{goto q
}
j=w-x
e:if j==0{J=l1
goto k
}
P= *_i32(a,uint32(l0)+16)
Q= *(*int32)(unsafe.Add(a,_consts[44]))
c=P
z=Q
goto g
o:j=0
goto e
d:j=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto e
q:i=1
y=v-i
if y!=0{g=g+i
h=h+i
v=y
goto p
}
goto d
h:o=0
goto c
b:o=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto c
j:n=1
H=E-n
if H!=0{k=k+n
l=l+n
E=H
goto i
}
goto b
l:f=Fn11462(m,(e+28)&-8)
a=m.M
W=m.ExcPending
if W!=0{goto r
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
L=f+20
if e!=0{goto s
}
t:X=0
*_u8(a,uint32(e+L))=uint8(X)
return f
r:return 0
s:base.MemoryCopy(m,L,K,e)
goto t
m:Z= *_i32(a,uint32(b))
*_i32(a,uint32(b))=Z+1
goto n
}
func Fn12045(m*base.Module,l0 int32)int32{a:=m.M
var h,j,e,c,f,k,l,n,d,o,p,q,r,s,t,b int32
var i,g int32
_,_=l,q
h= *(*int32)(unsafe.Add(a,_consts[77]))
j= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(h))=j
e= *(*int32)(unsafe.Add(a,_consts[79]))
if uint32(e-16)<=uint32(l0){goto c
}
c=e
d:if c==16384{goto e
}
d= *(*int32)(unsafe.Add(a,_consts[83]))
if d==0{goto a
}
o= *_i32(a,uint32(d)+4)
if o-d!=c{goto a
}
p= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[83]))=p
q=28090644
r= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=r-1
b=d
b: *_i32(a,uint32(b)+8)=h
*(*int32)(unsafe.Add(a,_consts[77]))=b
i=b+c
*_i32(a,uint32(b)+4)=i
g=b+16
*_i32(a,uint32(b))=g
*(*int32)(unsafe.Add(a,_consts[81]))=i
*(*int32)(unsafe.Add(a,_consts[78]))=l0+g
return g
c:c=(l0+e+15)&(0-e)
goto d
a:s=Fn11462(m,c)
a=m.M
t=m.ExcPending
if t!=0{goto f
}
b=s
goto b
e:f= *(*int32)(unsafe.Add(a,_consts[80]))
if f==0{goto a
}
k= *_i32(a,uint32(f)+8)
*(*int32)(unsafe.Add(a,_consts[80]))=k
l=28090652
n= *(*int32)(unsafe.Add(a,_consts[82]))
*(*int32)(unsafe.Add(a,_consts[82]))=n-1
b=f
goto b
f:return 0
}
func Fn12047(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,k,e,l,f,n,o,p,q,g,r,s,h,t,u int32
var d,i,v,j,w int32
c=m.G0
b=c+ -64
m.G0=b
k= *(*int32)(unsafe.Add(a,_consts[52]))
e= *_i32(a,uint32(k)+32)
Fn12048(m,l0,l1,l3,c+-4,c+-8,c+-12,c+-16,c+-20)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e==0{goto b
}
f= *_i32(a,uint32(e)+12)
if f==0{goto b
}
n=int32(*_u8(a,uint32(f)))
if n==1{goto b
}
o= *_i32(a,uint32(e))
p= *_i32(a,uint32(o)+20)
q= *_i32(a,uint32(f)+104)
g= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+16)=g
r= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+20)=r
*_i32(a,uint32(b)+24)=q
*_i32(a,uint32(b)+28)=p
Fn11510(m,l2,9100774,c+-48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=g
d:i= *_i32(a,uint32(d)+4)
if i&64!=0{goto c
}
v= *_i32(a,uint32(d))
j=v-1
*_i32(a,uint32(d))=j
if j!=0{goto c
}
if i&128!=0{goto e
}
Fn11415(m,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:m.G0=b- -64
return
a:return
b:h= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b))=h
t= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+4)=t
Fn11510(m,l2,8757278,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=h
goto d
e:Fn38023(m,d)
a=m.M
goto c
}
func Fn12123(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,c,h,i,r,j,k,l,s,n,t,u int32
var v,d,e,o,p,w int64
var x,y,z,A,f,g float64
q= *_i32(a,uint32(l1)+8)
b=l0+q
c= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(c)+8)
if h!=4{goto c
}
i= *_i32(a,uint32(b)+8)
if i!=4{goto d
}
r= *_i32(a,uint32(l1)+12)
j=l0+r
d= *_i64(a,uint32(c))
e= *_i64(a,uint32(b))
o=d-e
if base.B2i32(d<e)!=base.B2i32(o<0){goto e
}
p=o
k=4
f: *_i32(a,uint32(j)+8)=k
*_i64(a,uint32(j))=p
return l1+28
a:t=Fn12122(m,l0,l1,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
return t
b:s= *_i32(a,uint32(l1)+12)
n=l0+s
*_i32(a,uint32(n)+8)=5
*_f64(a,uint32(n))=base.F64_sub(f,g)
return l1+28
h:l= *_i32(a,uint32(b)+8)
if l!=5{goto i
}
z= *_f64(a,uint32(c))
A= *_f64(a,uint32(b))
f=z
g=A
goto b
c:if h==5{goto h
}
goto a
d:if i!=5{goto a
}
v= *_i64(a,uint32(c))
x= *_f64(a,uint32(b))
f=base.F64_convert_i64_s(v)
g=x
goto b
e:p=base.I64_reinterpret_f64(base.F64_sub(base.F64_convert_i64_s(d),base.F64_convert_i64_s(e)))
k=5
goto f
i:if l!=4{goto a
}
y= *_f64(a,uint32(c))
w= *_i64(a,uint32(b))
f=y
g=base.F64_convert_i64_s(w)
goto b
g:return 0
}
func Fn12124(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,q,c,h,i,r,j,k,l,s,n,t,u int32
var v,d,e,o,p,w int64
var x,y,z,A,f,g float64
b= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(l1)+4)
c=l0+q
h= *_i32(a,uint32(c)+8)
if h!=4{goto c
}
i= *_i32(a,uint32(b)+8)
if i!=4{goto d
}
r= *_i32(a,uint32(l1)+12)
j=l0+r
d= *_i64(a,uint32(c))
e= *_i64(a,uint32(b))
o=d-e
if base.B2i32(d<e)!=base.B2i32(o<0){goto e
}
p=o
k=4
f: *_i32(a,uint32(j)+8)=k
*_i64(a,uint32(j))=p
return l1+28
a:t=Fn12122(m,l0,l1,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
return t
b:s= *_i32(a,uint32(l1)+12)
n=l0+s
*_i32(a,uint32(n)+8)=5
*_f64(a,uint32(n))=base.F64_sub(f,g)
return l1+28
h:l= *_i32(a,uint32(b)+8)
if l!=5{goto i
}
z= *_f64(a,uint32(c))
A= *_f64(a,uint32(b))
f=z
g=A
goto b
c:if h==5{goto h
}
goto a
d:if i!=5{goto a
}
v= *_i64(a,uint32(c))
x= *_f64(a,uint32(b))
f=base.F64_convert_i64_s(v)
g=x
goto b
e:p=base.I64_reinterpret_f64(base.F64_sub(base.F64_convert_i64_s(d),base.F64_convert_i64_s(e)))
k=5
goto f
i:if l!=4{goto a
}
y= *_f64(a,uint32(c))
w= *_i64(a,uint32(b))
f=y
g=base.F64_convert_i64_s(w)
goto b
g:return 0
}
func Fn12246(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,f,g,h,n,o,i,j,p,q,r,k,s,t int32
var u,v,w,x int64
var y,z,A,B,d,e float64
_=n
l= *_i32(a,uint32(l1)+8)
b=l0+l
c= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(c)+8)
if f!=4{goto f
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto g
}
v= *_i64(a,uint32(c))
w= *_i64(a,uint32(b))
if w<=v{goto c
}
h:n=27830836
o= *(*int32)(unsafe.Add(a,_consts[85]))
i=o-1
*(*int32)(unsafe.Add(a,_consts[85]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto i
}
j:p=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if p!=1{k=j
goto d
}
q=Fn12112(m,l0,j)
a=m.M
r=m.ExcPending
if r!=0{goto e
}
return q
a:s=Fn12243(m,l0,l1,c,b)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
return s
d:return k
c:k=l1+56
goto d
b:if base.F64_gt(e,d)!=0{goto h
}
goto c
k:h= *_i32(a,uint32(b)+8)
if h!=5{goto l
}
A= *_f64(a,uint32(c))
B= *_f64(a,uint32(b))
d=A
e=B
goto b
f:if f==5{goto k
}
goto a
g:if g!=5{goto a
}
u= *_i64(a,uint32(c))
y= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(u)
e=y
goto b
l:if h!=4{goto a
}
z= *_f64(a,uint32(c))
x= *_i64(a,uint32(b))
d=z
e=base.F64_convert_i64_s(x)
goto b
i: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
e:return 0
}
func Fn12249(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,l,c,f,g,h,n,o,i,j,p,q,r,k,s,t int32
var u,v,w,x int64
var y,z,A,B,d,e float64
_=n
b= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(l1)+4)
c=l0+l
f= *_i32(a,uint32(c)+8)
if f!=4{goto f
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto g
}
v= *_i64(a,uint32(c))
w= *_i64(a,uint32(b))
if w<=v{goto c
}
h:n=27830836
o= *(*int32)(unsafe.Add(a,_consts[85]))
i=o-1
*(*int32)(unsafe.Add(a,_consts[85]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto i
}
j:p=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if p!=1{k=j
goto d
}
q=Fn12112(m,l0,j)
a=m.M
r=m.ExcPending
if r!=0{goto e
}
return q
a:s=Fn12243(m,l0,l1,c,b)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
return s
d:return k
c:k=l1+56
goto d
b:if base.F64_gt(e,d)!=0{goto h
}
goto c
k:h= *_i32(a,uint32(b)+8)
if h!=5{goto l
}
A= *_f64(a,uint32(c))
B= *_f64(a,uint32(b))
d=A
e=B
goto b
f:if f==5{goto k
}
goto a
g:if g!=5{goto a
}
u= *_i64(a,uint32(c))
y= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(u)
e=y
goto b
l:if h!=4{goto a
}
z= *_f64(a,uint32(c))
x= *_i64(a,uint32(b))
d=z
e=base.F64_convert_i64_s(x)
goto b
i: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
e:return 0
}
func Fn12252(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,n,c,f,g,h,o,p,i,j,q,r,s,k,t int32
var u int32
var v,w,x,y int64
var z,A,B,C,d,e float64
_=o
l= *_i32(a,uint32(l1)+8)
b=l0+l
n= *_i32(a,uint32(l1)+4)
c=l0+n
f= *_i32(a,uint32(c)+8)
if f!=4{goto f
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto g
}
w= *_i64(a,uint32(c))
x= *_i64(a,uint32(b))
if x<=w{goto c
}
h:o=27830836
p= *(*int32)(unsafe.Add(a,_consts[85]))
i=p-1
*(*int32)(unsafe.Add(a,_consts[85]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto i
}
j:q=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if q!=1{k=j
goto d
}
r=Fn12112(m,l0,j)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
return r
a:t=Fn12243(m,l0,l1,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
return t
d:return k
c:k=l1+56
goto d
b:if base.F64_gt(e,d)!=0{goto h
}
goto c
k:h= *_i32(a,uint32(b)+8)
if h!=5{goto l
}
B= *_f64(a,uint32(c))
C= *_f64(a,uint32(b))
d=B
e=C
goto b
f:if f==5{goto k
}
goto a
g:if g!=5{goto a
}
v= *_i64(a,uint32(c))
z= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(v)
e=z
goto b
l:if h!=4{goto a
}
A= *_f64(a,uint32(c))
y= *_i64(a,uint32(b))
d=A
e=base.F64_convert_i64_s(y)
goto b
i: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
e:return 0
}
func Fn12257(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,f,g,h,n,o,i,j,p,q,r,k,s,t int32
var u,v,w,x int64
var y,z,A,B,d,e float64
_=n
l= *_i32(a,uint32(l1)+8)
b=l0+l
c= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(c)+8)
if f!=4{goto f
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto g
}
v= *_i64(a,uint32(c))
w= *_i64(a,uint32(b))
if w<v{goto c
}
h:n=27830836
o= *(*int32)(unsafe.Add(a,_consts[85]))
i=o-1
*(*int32)(unsafe.Add(a,_consts[85]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto i
}
j:p=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if p!=1{k=j
goto d
}
q=Fn12112(m,l0,j)
a=m.M
r=m.ExcPending
if r!=0{goto e
}
return q
a:s=Fn12254(m,l0,l1,c,b)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
return s
d:return k
c:k=l1+56
goto d
b:if base.F64_ge(e,d)!=0{goto h
}
goto c
k:h= *_i32(a,uint32(b)+8)
if h!=5{goto l
}
A= *_f64(a,uint32(c))
B= *_f64(a,uint32(b))
d=A
e=B
goto b
f:if f==5{goto k
}
goto a
g:if g!=5{goto a
}
u= *_i64(a,uint32(c))
y= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(u)
e=y
goto b
l:if h!=4{goto a
}
z= *_f64(a,uint32(c))
x= *_i64(a,uint32(b))
d=z
e=base.F64_convert_i64_s(x)
goto b
i: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
e:return 0
}
func Fn12260(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,l,c,f,g,h,n,o,i,j,p,q,r,k,s,t int32
var u,v,w,x int64
var y,z,A,B,d,e float64
_=n
b= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(l1)+4)
c=l0+l
f= *_i32(a,uint32(c)+8)
if f!=4{goto f
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto g
}
v= *_i64(a,uint32(c))
w= *_i64(a,uint32(b))
if w<v{goto c
}
h:n=27830836
o= *(*int32)(unsafe.Add(a,_consts[85]))
i=o-1
*(*int32)(unsafe.Add(a,_consts[85]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto i
}
j:p=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if p!=1{k=j
goto d
}
q=Fn12112(m,l0,j)
a=m.M
r=m.ExcPending
if r!=0{goto e
}
return q
a:s=Fn12254(m,l0,l1,c,b)
a=m.M
t=m.ExcPending
if t!=0{goto e
}
return s
d:return k
c:k=l1+56
goto d
b:if base.F64_ge(e,d)!=0{goto h
}
goto c
k:h= *_i32(a,uint32(b)+8)
if h!=5{goto l
}
A= *_f64(a,uint32(c))
B= *_f64(a,uint32(b))
d=A
e=B
goto b
f:if f==5{goto k
}
goto a
g:if g!=5{goto a
}
u= *_i64(a,uint32(c))
y= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(u)
e=y
goto b
l:if h!=4{goto a
}
z= *_f64(a,uint32(c))
x= *_i64(a,uint32(b))
d=z
e=base.F64_convert_i64_s(x)
goto b
i: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
e:return 0
}
func Fn12262(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,n,c,f,g,h,o,p,i,j,q,r,s,k,t int32
var u int32
var v,w,x,y int64
var z,A,B,C,d,e float64
_=o
l= *_i32(a,uint32(l1)+8)
b=l0+l
n= *_i32(a,uint32(l1)+4)
c=l0+n
f= *_i32(a,uint32(c)+8)
if f!=4{goto e
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto f
}
w= *_i64(a,uint32(c))
x= *_i64(a,uint32(b))
if x<w{goto c
}
g:k=l1+56
h:return k
a:t=Fn12254(m,l0,l1,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
return t
c:o=27830836
p= *(*int32)(unsafe.Add(a,_consts[85]))
i=p-1
*(*int32)(unsafe.Add(a,_consts[85]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto i
}
j:q=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if q!=1{k=j
goto h
}
r=Fn12112(m,l0,j)
a=m.M
s=m.ExcPending
if s!=0{goto d
}
return r
b:if base.F64_ge(e,d)!=0{goto g
}
goto c
k:h= *_i32(a,uint32(b)+8)
if h!=5{goto l
}
B= *_f64(a,uint32(c))
C= *_f64(a,uint32(b))
d=B
e=C
goto b
e:if f==5{goto k
}
goto a
f:if g!=5{goto a
}
v= *_i64(a,uint32(c))
z= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(v)
e=z
goto b
l:if h!=4{goto a
}
A= *_f64(a,uint32(c))
y= *_i64(a,uint32(b))
d=A
e=base.F64_convert_i64_s(y)
goto b
i: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
d:return 0
}
func Fn12263(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,n,c,f,g,h,o,p,i,j,q,r,s,k,t int32
var u int32
var v,w,x,y int64
var z,A,B,C,d,e float64
_=o
l= *_i32(a,uint32(l1)+8)
b=l0+l
n= *_i32(a,uint32(l1)+4)
c=l0+n
f= *_i32(a,uint32(c)+8)
if f!=4{goto f
}
g= *_i32(a,uint32(b)+8)
if g!=4{goto g
}
w= *_i64(a,uint32(c))
x= *_i64(a,uint32(b))
if x<w{goto c
}
h:o=27830836
p= *(*int32)(unsafe.Add(a,_consts[85]))
i=p-1
*(*int32)(unsafe.Add(a,_consts[85]))=i
j= *_i32(a,uint32(l1)+36)
if i==0{goto i
}
j:q=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if q!=1{k=j
goto d
}
r=Fn12112(m,l0,j)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
return r
a:t=Fn12254(m,l0,l1,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
return t
d:return k
c:k=l1+56
goto d
b:if base.F64_ge(e,d)!=0{goto h
}
goto c
k:h= *_i32(a,uint32(b)+8)
if h!=5{goto l
}
B= *_f64(a,uint32(c))
C= *_f64(a,uint32(b))
d=B
e=C
goto b
f:if f==5{goto k
}
goto a
g:if g!=5{goto a
}
v= *_i64(a,uint32(c))
z= *_f64(a,uint32(b))
d=base.F64_convert_i64_s(v)
e=z
goto b
l:if h!=4{goto a
}
A= *_f64(a,uint32(c))
y= *_i64(a,uint32(b))
d=A
e=base.F64_convert_i64_s(y)
goto b
i: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
e:return 0
}
func Fn12479(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,k,c,d,l,n,o,p,f,q,r,s,t,u,h,i int32
var v,g,j,w,e,x,y,z int32
var A int64
b= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l1)+4)
c=l0+k
d= *_i32(a,uint32(c)+8)
if d==0{goto e
}
if b==0{goto b
}
if d&65280==0{e=c
goto c
}
if d&255!=10{goto f
}
h= *_i32(a,uint32(c))
i=h+8
v=int32(*_u8(a,uint32(h)+17))
if v==0{e=i
goto c
}
g=i
g:j= *_i32(a,uint32(g))
w= *_i32(a,uint32(j))
*_i32(a,uint32(j))=w+1
e=g
c:A= *_i64(a,uint32(e))
x= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=x
*_i64(a,uint32(b))=A
b:y=Fn12476(m,l0,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return y
e: *_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+8)=1
n=Fn12476(m,l0,l1)
a=m.M
o=m.ExcPending
if o==0{return n
}
a:return 0
f:p=int32(*_u16(a,uint32(l0)+26))
if p&4097!=0{g=c
goto g
}
f= *_i32(a,uint32(c))
q= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=f
r= *_i32(a,uint32(f)+4)
if r&-1008==0{goto h
}
d: *_i32(a,uint32(c)+8)=1
t=Fn12476(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return t
h: *_i32(a,uint32(l0))=l1
Fn13207(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
goto d
}
func Fn12542(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,c,p,q,d,r,s,e,t,g,u,h,v,w,x,b int32
var i,y,z,A,B,C,j,D,E,F,k,G,H,f,I,l int32
var J,n,K,L,N int32
_=A
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l1)+4)
c=l0+o
p=int32(*_u8(a,uint32(c)+8))
if p==6{goto g
}
d=Fn13649(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d!=0{b=d
i=d
goto c
}
s= *_i32(a,uint32(l1)+4)
e=l0+s
t=int32(*_u8(a,uint32(e)+9))
if t==0{goto d
}
g= *_i32(a,uint32(e))
u= *_i32(a,uint32(g))
h=u-1
*_i32(a,uint32(g))=h
if h!=0{goto d
}
v= *_i32(a,uint32(e))
Fn13802(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:x= *_i32(a,uint32(l0))
return x
c:y=int32(*_u8(a,uint32(l1)+16))
if y&10!=0{goto h
}
z=int32(*_u8(a,uint32(l0)+26))
if z&16==0{goto i
}
e:C= *_i32(a,uint32(l0)+36)
j=C
j:Fn13310(m,j,i)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b==0{goto b
}
E=int32(*_u8(a,uint32(b)+4))
if E&64!=0{goto b
}
F= *_i32(a,uint32(b))
k=F-1
*_i32(a,uint32(b))=k
if k!=0{goto b
}
Fn11415(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:H= *_i32(a,uint32(l1)+4)
f=l0+H
I=int32(*_u8(a,uint32(f)+9))
if I==0{goto f
}
l= *_i32(a,uint32(f))
J= *_i32(a,uint32(l))
n=J-1
*_i32(a,uint32(l))=n
if n!=0{goto f
}
K= *_i32(a,uint32(f))
Fn13802(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f:N= *_i32(a,uint32(l0))
return N+28
g:q= *_i32(a,uint32(c))
b=0
i=q
goto c
a:return 0
h:j=28089216
goto j
i:A=Fn12041(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto e
goto e
}
func Fn12559(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,q,r,d,f,g,s,t,c,h,i,u,v,j,w int32
var x,e,y,b,k,l,z,A,B,C,D,n,E,F,G int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
*_i32(a,uint32(l0))=l1
r= *_i32(a,uint32(l1)+4)
d=l0+r
f= *_i32(a,uint32(l1)+8)
g=l0+f
s=int32(*_u8(a,uint32(g)+8))
if s==0{goto e
}
c=g
f:h=int32(*_u8(a,uint32(d)+8))
if h==8{j=d
goto c
}
if h!=10{goto a
}
i= *_i32(a,uint32(d))
u=int32(*_u8(a,uint32(i)+16))
switch u{case 0:goto g
default:case 8:j=i+8
goto c
}
a:F= *_i32(a,uint32(l0))
G=m.G0
m.G0=G+32
return F+28
d:base.Wasm_trap_unreachable()
for{}
e:Fn12090(m,f,l0)
a=m.M
t=m.ExcPending
if t==0{c=28089048
goto f
}
b:return 0
c:w=int32(*_u8(a,uint32(c)+8))
if w==6{goto h
}
e=Fn13649(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if e==0{goto a
}
b=e
k=e
i:l= *_i32(a,uint32(j))
z= *_i32(a,uint32(l)+20)
A= *_i32(a,uint32(z)+44)
m.T0[A].(func(*base.Module,int32,int32,int32))(m,l,k,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if b==0{goto a
}
C=int32(*_u8(a,uint32(b)+4))
if C&64!=0{goto a
}
D= *_i32(a,uint32(b))
n=D-1
*_i32(a,uint32(b))=n
if n!=0{goto a
}
Fn11415(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto a
g:Fn12084(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
h:x= *_i32(a,uint32(c))
b=0
k=x
goto i
}
func Fn13266(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,l,g,n,o,p,q,r,b,s,h,t,u,v,w,e int32
var i,j,f,k int32
var c int64
d= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+4))
if l&128!=0{goto c
}
if d==8{goto d
}
h=d*40
if l1!=0{goto e
}
v=Fn11462(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=v
f:if e!=0{i=e
goto b
}
return-1
b:j=0-d<<1
*_i32(a,uint32(l0)+12)=j
*_i32(a,uint32(l0)+8)=16
f=d<<3
k=i+f
*_i32(a,uint32(l0)+16)=k
if f!=0{goto g
}
h:return 0
c:g=Fn11413(m,d*40)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if g!=0{i=g
goto b
}
return-1
a:return 0
d:if l1!=0{goto i
}
q=Fn11450(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
j:if b==0{goto k
}
*_i32(a,uint32(l0)+12)= -16
s=16
*_u8(a,uint32(l0)+8)=uint8(s)
c= -1
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+56)=c
*_i32(a,uint32(l0)+16)=b- -64
return 0
i:o=Fn11474(m,320)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=o
goto j
k:return-1
e:t=Fn11474(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=t
goto f
g:base.MemoryFill(m,k+j<<2,int32(255),f)
goto h
}
func Fn13433(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var e,b,l,n,o,c,g,h,p,q,r,i,s,d,f,t int32
var j,k,u,v int32
var w,x int64
e=m.G0
b=e+ -64
m.G0=b
if l6==0{goto b
}
l= *_i32(a,uint32(l7)+8)
*_i32(a,uint32(b)+40)=l
w= *_i64(a,uint32(l7))
*_i64(a,uint32(b)+32)=w
if l6==1{goto b
}
n= *_i32(a,uint32(l8)+8)
*_i32(a,uint32(b)+56)=n
x= *_i64(a,uint32(l8))
*_i64(a,uint32(b)+48)=x
b:if l1!=0{c=l1
goto c
}
if l0==0{goto e
}
o= *_i32(a,uint32(l0)+16)
c=o
c:if l2!=0{goto f
}
g:if c!=0{goto h
}
i=Fn12101(m,l3,l4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if i==0{goto i
}
d=i
j:if l2==0{f=d
goto d
}
*_i32(a,uint32(l2))=d
f=d
d:if l0!=0{goto k
}
j=c
l:k=0
Fn12023(m,f,l0,j,l5,l6,e+-32,k,k)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
m.G0=b- -64
return l5
e:c=0
goto c
i: *_i32(a,uint32(b))=l3
Fn13872(m,16,8615252,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:g= *_i32(a,uint32(l2))
if g!=0{f=g
goto d
}
goto g
h:h=Fn13250(m,c+48,l3,l4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if h!=0{d=h
goto j
}
q= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+20)=l3
*_i32(a,uint32(b)+16)=q
Fn13872(m,16,8609527,e+-48)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
k:t= *_i32(a,uint32(l0)+16)
j=t
goto l
}
func Fn13532(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d int32
b= *(*int32)(unsafe.Add(a,_consts[87]))
c=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn13633(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,i,b,f,c,j,g,k,l,d,h,n,o,p,q,r int32
var s,t,u int32
e= *_i32(a,uint32(l0)+92)
if e!=0{goto d
}
e:return
b: *(*int32)(unsafe.Add(a,_consts[88]))=l0
r=1
*(*uint8)(unsafe.Add(a,_consts[89]))=uint8(r)
s= *_i32(a,uint32(l0)+68)
t= *_i32(a,uint32(s+l1*28)+20)
*(*int32)(unsafe.Add(a,_consts[90]))=t
Fn13872(m,64,9023804,0)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
f: *(*int32)(unsafe.Add(a,_consts[88]))=l0
n=1
*(*uint8)(unsafe.Add(a,_consts[89]))=uint8(n)
o= *_i32(a,uint32(l0)+68)
p= *_i32(a,uint32(o+l1*28)+20)
*(*int32)(unsafe.Add(a,_consts[90]))=p
Fn13872(m,64,9023764,0)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
d:i= *_i32(a,uint32(l0)+100)
b=i+12
f=e
g:c= *_i32(a,uint32(b-4))
if c==0{goto a
}
j=base.B2i32(uint32(l1)<uint32(c))
if j==0{goto h
}
i:if uint32(c)<=uint32(l2){goto j
}
k:if uint32(l1)<uint32(c){goto a
}
l= *_i32(a,uint32(b))
d=l
l:if uint32(d)<uint32(l1){goto a
}
if uint32(l2)<uint32(c){goto b
}
if uint32(d)<uint32(l2){goto b
}
a:h=f-1
if h!=0{b=b+16
f=h
goto g
}
goto e
h:g= *_i32(a,uint32(b))
if uint32(l1)<uint32(g){d=g
goto l
}
goto i
j:k= *_i32(a,uint32(b))
if uint32(l2)<=uint32(k){goto f
}
goto k
c:return
}
func Fn13658(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,c,i,j,d,k,l,e,n,f,o,p,q,g,r,s int32
var t,u,v,b int32
h=m.G0
c=h-16
m.G0=c
i=int32(*_u8(a,uint32(l0)+8))
switch i-3{case 0:goto d
case 1,2:goto e
case 3:goto f
case 4,6:b= -1
goto a
case 5:goto g
default:}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
b:b=0
a:m.G0=c+16
return b
e:base.Wasm_trap_unreachable()
for{}
g:g= *_i32(a,uint32(l0))
r= *_i32(a,uint32(g)+20)
s= *_i32(a,uint32(r)+72)
t=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,g,l1,19)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
v= *(*int32)(unsafe.Add(a,_consts[41]))
b=0-(base.B2i32(t== -1)|base.B2i32(v!=0))
goto a
f:j=0
*_u8(a,uint32(c)+15)=uint8(j)
d= *_i32(a,uint32(l0))
k=int32(*_i8(a,uint32(d)+20))
if 58<=k{goto h
}
l= *_i32(a,uint32(d)+16)
e=Fn13637(m,d+20,l,l1,l1,1,0,c+15)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
*_i32(a,uint32(l1)+8)=e
f= -1
if e==0{b=f
goto a
}
o=int32(*_u8(a,uint32(c)+15))
if o!=1{goto b
}
Fn13870(m,2,9052556,0)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
q= *(*int32)(unsafe.Add(a,_consts[41]))
if q==0{goto b
}
b=f
goto a
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=1
goto b
h: *_i32(a,uint32(l1)+8)=0
b= -1
goto a
c:return 0
}
func Fn13814(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,b,k,l,y,d,e,n,z,A,o,f,p,g,q,B int32
var C,r,h,D,E,F,s,G,t,i,H,I,J,K,u,v int32
var w,c,L,N,O,j int32
x=m.G0
b=x-4112
m.G0=b
k=int32(*_u8(a,uint32(l0)))
if k==47{goto b
}
if k==0{goto g
}
g= *(*int32)(unsafe.Add(a,_consts[93]))
if b==0{goto h
}
B=Fn37997(m,g)
a=m.M
if 4096<uint32(B+1){goto i
}
C=Fn37991(m,b,g)
a=m.M
r=C
j:h=r
c:if h==0{goto b
}
D=Fn11471(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[91]))=D
F=Fn37997(m,b)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[92]))=F
i=l0
d:H=Fn13812(m,b+4104,i,2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto k
}
if l1!=0{goto l
}
O= *_i32(a,uint32(b)+uint32(_consts[91]))
j=O
e:m.G0=b+4112
return j
b:s=Fn11434(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
t=0
*_u8(a,uint32(s))=uint8(t)
*_i32(a,uint32(b)+uint32(_consts[91]))=s
*_i32(a,uint32(b)+uint32(_consts[92]))=t
i=l0
goto d
g:l=Fn11434(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=0
*_u8(a,uint32(l))=uint8(d)
*_i32(a,uint32(b)+uint32(_consts[91]))=l
*_i32(a,uint32(b)+uint32(_consts[92]))=d
e= *(*int32)(unsafe.Add(a,_consts[93]))
if b==d{goto m
}
z=Fn37997(m,e)
a=m.M
if 4096<uint32(z+1){goto n
}
A=Fn37991(m,b,e)
a=m.M
o=A
o:f=o
f:if f!=0{goto p
}
p=l0
q:i=p
goto d
a:return 0
m:n=Fn37993(m,e)
a=m.M
if n!=0{o=n
goto o
}
*(*int32)(unsafe.Add(a,_consts[72]))=48
f=0
goto f
n: *(*int32)(unsafe.Add(a,_consts[72]))=68
f=0
goto f
p:p=b
goto q
h:q=Fn37993(m,g)
a=m.M
if q!=0{r=q
goto j
}
*(*int32)(unsafe.Add(a,_consts[72]))=48
h=0
goto c
i: *(*int32)(unsafe.Add(a,_consts[72]))=68
h=0
goto c
k:J= *_i32(a,uint32(b)+uint32(_consts[91]))
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j=0
goto e
l:u= *_i32(a,uint32(b)+uint32(_consts[91]))
v=4095
w= *_i32(a,uint32(b)+uint32(_consts[92]))
if uint32(v)<=uint32(w){goto r
}
c=w
s:if c!=0{goto t
}
u:L=0
*_u8(a,uint32(l1+c))=uint8(L)
Fn11415(m,u)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
j=l1
goto e
r:c=v
goto s
t:base.MemoryCopy(m,l1,u,c)
goto u
}
func Fn14067(m*base.Module,l0 int32,l1 int64,l2 int32)int64{a:=m.M
var o,c,p,q,h,i,j,r,b,f,s,t,k,u,v,l int32
var g,w,n int32
var d,x,e int64
_=p
o=m.G0
c=o-16
m.G0=c
p=base.B2i32(l0<0)
if l0<0{goto e
}
q= *(*int32)(unsafe.Add(a,_consts[96]))
if q<=l0{goto e
}
h= *(*int32)(unsafe.Add(a,_consts[97]))
if h==0{goto f
}
i=h+l0*20
j= *_i32(a,uint32(i))
if 0<=j{b=j
goto a
}
r=int32(*_u8(a,uint32(i)+8))
if r!=1{b=l0
goto a
}
*(*int32)(unsafe.Add(a,_consts[72]))=8
b:e= -1
c:m.G0=c+16
return e
a:f=0
if b<f{g=f
goto d
}
s= *(*int32)(unsafe.Add(a,_consts[94]))
if s<=b{g=f
goto d
}
t= *(*int32)(unsafe.Add(a,_consts[95]))
k=t+b*12
u=int32(*_u8(a,uint32(k)))
if u!=1{g=f
goto d
}
v=int32(*_u8(a,uint32(k)+2))
if v!=0{goto g
}
l=1
h:g=l
d:if g!=0{goto i
}
if 3<=uint32(l2){goto j
}
d=Fn37738(m,b,l1,l2)
a=m.M
*_i64(a,uint32(c)+8)=d
if 2<uint32(b){e=d
goto c
}
if 0<=d{e=d
goto c
}
w= *(*int32)(unsafe.Add(a,_consts[72]))
if w!=8{e=d
goto c
}
n=m.Gophper.Stdio_seek(m,b,l1,l2,c+8)
a=m.M
if n==0{goto k
}
*(*int32)(unsafe.Add(a,_consts[72]))=n
goto b
e:if l0<0{goto b
}
b=l0
goto a
f:b=l0
goto a
g:l=2
goto h
i: *(*int32)(unsafe.Add(a,_consts[72]))=70
goto b
j: *(*int32)(unsafe.Add(a,_consts[72]))=28
goto b
k:x= *_i64(a,uint32(c)+8)
e=x
goto c
}
func Fn14502(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,J,d,h,t,K,i,j,u,L,k,e,b,N,v,l int32
var O,w,x,y,f,z,P,A,B,Q,R,S,C,n,D,E int32
var F,T,G,o,H,U,p,q,r,I,V,s,c int32
g=0
J=m.G0
d=J-16
m.G0=d
h=1
if l1==g{i=g
goto b
}
t= *_i32(a,uint32(l1)+28)
if t==0{i=g
goto b
}
K= *_i32(a,uint32(t)+16)
i=K&1
b:j=0
if l1==j{k=j
goto c
}
u= *_i32(a,uint32(l1)+28)
if u==0{k=j
goto c
}
L= *_i32(a,uint32(u)+16)
k=int32(uint32(L)>>4)&1
c:if k==0{c=h
goto a
}
e=l1
h:b= *_i32(a,uint32(e)+4)
if b!=0{goto i
}
if i==0{goto d
}
G= *_i32(a,uint32(e))
o=0
if G==o{p=o
goto e
}
H= *_i32(a,uint32(G)+28)
if H==0{p=o
goto e
}
U= *_i32(a,uint32(H)+16)
p=int32(uint32(U)>>4)&1
e:if p!=0{goto d
}
c=0
a:m.G0=d+16
return c
f:c=h
goto a
i:if b==0{goto j
}
N= *_i32(a,uint32(b)+44)
v=base.B2i32(N==4)
k:if v!=0{goto l
}
F= *_i32(a,uint32(b)+28)
if F!=0{goto m
}
n:c=0
goto a
j:v=0
goto k
l:l=0
if b==l{goto o
}
O= *_i32(a,uint32(b)+44)
w=base.B2i32(O==4)
p:if w==0{c=l
goto a
}
x= *_i32(a,uint32(b)+40)
y= *_i32(a,uint32(b)+36)
if uint32(x)<=uint32(y){c=l
goto a
}
*_i32(a,uint32(d)+12)=0
f=y
z=x
q:P= *_i32(a,uint32(l0)+84)
A=P+f
B=int32(*_i8(a,uint32(A)))
*_i32(a,uint32(d)+12)=B&255
if B<0{goto r
}
C=f
n=z
s:D=C+1
if uint32(D)<uint32(n){f=D
z=n
goto q
}
E= *_i32(a,uint32(d)+12)
c=base.B2i32(E==32)|base.B2i32(E==10)
goto a
o:w=0
goto p
r:Q=Fn14453(m,A,d+12)
a=m.M
R=m.ExcPending
if R==0{S= *_i32(a,uint32(b)+40)
C=Q+f
n=S
goto s
}
return 0
m:T= *_i32(a,uint32(F))
if T==17{c=h
goto a
}
goto n
d:q= *_i32(a,uint32(e))
r=0
if q==r{s=r
goto g
}
I= *_i32(a,uint32(q)+28)
if I==0{s=r
goto g
}
V= *_i32(a,uint32(I)+16)
s=int32(uint32(V)>>4)&1
g:if s!=0{e=q
goto h
}
goto f
goto f
}
func Fn14666(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,w,x,y,z,A,g,c,h,i,B,j,k,C,D int32
var E,l,d,n,o,F,p,q,G,r,e,s,t,H,u,v int32
var I int32
if l1==0{goto a
}
f= *_i32(a,uint32(l1)+28)
if f==0{goto a
}
b= *_i32(a,uint32(f))
switch b-53{case 0:goto d
case 1,2,3,4,5,6,7,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23:goto a
case 8:goto e
case 24:goto f
default:}
if b==18{goto g
}
if b!=118{goto a
}
Fn14654(m,l0,l1,l2,24026720)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
return
a:return
e:if l2!=0{goto h
}
i:Fn14611(m,l0,l1,l2,598)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
return
f:if l2!=0{goto j
}
k:Fn14611(m,l0,l1,l2,598)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
return
g:Fn14654(m,l0,l1,l2,24026704)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
return
d:Fn14654(m,l0,l1,l2,24026608)
a=m.M
x=m.ExcPending
if x==0{return
}
b:return
l:g= *(*int32)(unsafe.Add(a,_consts[98]))
if g!=0{goto m
}
n:k=0
o:if k!=0{goto a
}
Fn14611(m,l0,l1,l2,555)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
return
j:z= *_i32(a,uint32(l2)+24)
if z!=0{goto l
}
goto k
m:c=24026740
h=g
p:i= *_i32(a,uint32(l2)+24)
if i==0{goto q
}
B=Fn14444(m,i,h)
a=m.M
if B==0{k=1
goto o
}
q:j= *_i32(a,uint32(c))
if j!=0{c=c+4
h=j
goto p
}
goto n
r:l= *(*int32)(unsafe.Add(a,_consts[99]))
if l!=0{goto s
}
t:q=0
u:if q!=0{goto v
}
r= *(*int32)(unsafe.Add(a,_consts[98]))
if r!=0{goto w
}
c:v=0
x:if v!=0{goto a
}
Fn14611(m,l0,l1,l2,555)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto a
h:D= *_i32(a,uint32(l2)+24)
if D!=0{goto r
}
goto i
s:d=24026724
n=l
y:o= *_i32(a,uint32(l2)+24)
if o==0{goto z
}
F=Fn14444(m,o,n)
a=m.M
if F==0{q=1
goto u
}
z:p= *_i32(a,uint32(d))
if p!=0{d=d+4
n=p
goto y
}
goto t
v:Fn14668(m,l0,l1,l2)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
return
w:e=24026740
s=r
A:t= *_i32(a,uint32(l2)+24)
if t==0{goto B
}
H=Fn14444(m,t,s)
a=m.M
if H==0{v=1
goto x
}
B:u= *_i32(a,uint32(e))
if u!=0{e=e+4
s=u
goto A
}
goto c
goto c
}
func Fn14694(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,b,c,j,r,e,f,g,k,s,h,i,l,t int32
var u,v,n,w,d,x int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
if l1!=0{goto e
}
f:x=m.G0
m.G0=x+32
return
d:base.Wasm_trap_unreachable()
for{}
e:b=l1
g:c= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(b)+28)
if j==0{goto c
}
r= *_i32(a,uint32(j))
if r!=36{goto c
}
e= *_i32(a,uint32(b)+12)
if e!=0{goto h
}
u=Fn14530(m,l0,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=u
b:if d!=0{b=d
goto g
}
goto f
c:n= *_i32(a,uint32(b)+12)
if n==0{d=c
goto b
}
Fn14694(m,l0,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=c
goto b
h:f= *_i32(a,uint32(b)+16)
*_i32(a,uint32(f)+8)=c
g= *_i32(a,uint32(b))
if c!=0{goto i
}
*_i32(a,uint32(g)+16)=f
j:k= *_i32(a,uint32(b)+4)
if k!=0{goto k
}
*_i32(a,uint32(g)+12)=e
l:h= *_i32(a,uint32(b)+12)
if h!=0{goto m
}
n: *_i64(a,uint32(b)+8)=0
Fn14716(m,l0,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
d=h
goto b
i: *_i32(a,uint32(c)+4)=f
goto j
k: *_i32(a,uint32(e)+4)=k
s= *_i32(a,uint32(b)+4)
*_i32(a,uint32(s)+8)=e
goto l
m:i=h
o: *_i32(a,uint32(i))=g
l= *_i32(a,uint32(i)+8)
if l!=0{i=l
goto o
}
goto n
a:return
}
func Fn14698(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var I,J,K,b,q,r,n,s,i,t,L,u,c,v,j,w int32
var N,x,d,y,e,z,o,A,k,B,C,O,f,P,Q,R int32
var S,g,D,p,E,l,F,G,T,h,U,V,W,X,Y,Z int32
var H,aa,ab int32
I=m.G0
J=m.G4
if I-J<65536{goto j
}
K=m.G0
m.G0=K-32
if l1!=0{goto k
}
l:ab=m.G0
m.G0=ab+32
return
j:base.Wasm_trap_unreachable()
for{}
k:b=l1
m:q= *_i32(a,uint32(b)+8)
if b==0{goto n
}
r= *_i32(a,uint32(b)+44)
if r==5{goto o
}
n=base.B2i32(r==7)
g:if n==0{goto f
}
s= *_i32(a,uint32(b)+20)
if s!=0{goto p
}
q:c=0
r:v= *_i32(a,uint32(b)+20)
if v!=0{goto s
}
t:d=0
u:if d!=0{goto v
}
y=0
w:if y!=0{goto d
}
if l2==0{goto h
}
if c==0{goto h
}
e=0
if b==e{f=e
goto a
}
z= *_i32(a,uint32(b)+28)
if z==0{f=e
goto a
}
o= *_i32(a,uint32(z)+12)
if o==0{f=e
goto a
}
A= *_i32(a,uint32(o))
if A==0{f=e
goto a
}
k=o+4
B=A
x:if 163!=B{goto y
}
O= *_i32(a,uint32(k))
f=O
a:P= *_i32(a,uint32(l0)+68)
Q= *_i32(a,uint32(P)+40)
if f&Q==0{goto d
}
R= *_i32(a,uint32(c)+24)
Fn14631(m,l0,b,8859698,R)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
d:if l3!=0{goto e
}
if c==0{goto e
}
Fn14722(m,l0,b,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
e:if l2!=0{goto f
}
if d==0{goto f
}
Fn14722(m,l0,b,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
f:H= *_i32(a,uint32(b)+12)
if H!=0{goto z
}
i:if q!=0{b=q
goto m
}
goto l
n:n=0
goto g
o:n=1
goto g
p:i=s
A:t= *_i32(a,uint32(i)+4)
if t==0{goto B
}
L= *_i32(a,uint32(t))
if L==73{c=i
goto r
}
B:u= *_i32(a,uint32(i))
if u!=0{i=u
goto A
}
goto q
s:j=v
C:w= *_i32(a,uint32(j)+4)
if w==0{goto D
}
N= *_i32(a,uint32(w))
if N==163{d=j
goto u
}
D:x= *_i32(a,uint32(j))
if x!=0{j=x
goto C
}
goto t
v:y=c
goto w
h:if l3==0{goto d
}
if d==0{goto d
}
g=0
if b==g{h=g
goto c
}
D= *_i32(a,uint32(b)+28)
if D==0{h=g
goto c
}
p= *_i32(a,uint32(D)+12)
if p==0{h=g
goto c
}
E= *_i32(a,uint32(p))
if E==0{h=g
goto c
}
l=p+4
F=E
E:if 73!=F{goto F
}
T= *_i32(a,uint32(l))
h=T
c:U= *_i32(a,uint32(l0)+68)
V= *_i32(a,uint32(U)+40)
if h&V==0{goto e
}
W= *_i32(a,uint32(d)+24)
Fn14631(m,l0,b,8859716,W)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto e
y:C= *_i32(a,uint32(k+4))
if C!=0{k=k+8
B=C
goto x
}
f=e
goto a
b:return
F:G= *_i32(a,uint32(l+4))
if G!=0{l=l+8
F=G
goto E
}
h=g
goto c
z:Fn14698(m,l0,H,l2,l3)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
goto i
goto i
}
func Fn15202(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,j,b,k,f,c,l,n,o,p,g,q,d,r,s,t int32
var h,u,v,w,x,y,z,i int32
_=n
e=0
j=m.G0
b=j-32
m.G0=b
k= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(b)+28)=e
*_i32(a,uint32(b)+20)=e
*_i64(a,uint32(b)+12)=0
if k&524288!=0{goto c
}
f=10000000
d: *_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+8)=1
c=0
l= *_i32(a,uint32(l0)+40)
n=Fn15203(m,l0,b+12,l1,c,c,b+8,l,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+16)
g= *_i32(a,uint32(b)+12)
if g==0{goto e
}
t=0
*_u8(a,uint32(p+g))=uint8(t)
f:h= *_i32(a,uint32(b)+28)
switch h{case 0:goto g
default:case 2:goto b
}
Fn15278(m,l0,h,8841945)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h:x= *_i32(a,uint32(b)+12)
y= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[y].(func(*base.Module,int32))(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
i:m.G0=b+32
return i
c:f=1000000000
goto d
a:return 0
b:Fn15273(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
e:q= *(*int32)(unsafe.Add(a,_consts[100]))
d=m.T0[q].(func(*base.Module,int32)int32)(m,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+12)=d
if d!=0{s=0
*_u8(a,uint32(d))=uint8(s)
goto f
}
*_i32(a,uint32(b)+28)=2
goto b
g:u= *_i32(a,uint32(b)+12)
i=u
goto i
}
func Fn15212(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,I,g,i,J,c,w,j,k,x,K,d,y,z,A,B int32
var l,C,n,L,N,o,e,p,D,E,F,G,O,q,b,P int32
var r,Q,R,s,f,S,T,H,U,V,W,t,u,v int32
h=0
I=m.G0
g=I-16
m.G0=g
i= *_i32(a,uint32(l1))
if i==h{v=h
goto c
}
J=int32(*_u8(a,uint32(i)))
if J!=38{v=h
goto c
}
c=i+1
w= *_i32(a,uint32(l0)+360)
if w&524288!=0{goto g
}
j=50000
h:k=int32(uint32(w)>>15)&4
x=0
K=m.G0
d=K-16
m.G0=d
y=(x-k&1)&58
z=int32(*_i8(a,uint32(c)))
if z<x{goto i
}
B=z&255
if y==B{b=c
goto a
}
*_i32(a,uint32(d)+12)=1
l=B
j:C=2
n=int32(uint32(k)>>(uint(C)%32))&1
if k&C!=0{goto k
}
N=Fn15206(m,l,n)
a=m.M
if N==0{b=c
goto a
}
l:o= *_i32(a,uint32(d)+12)
if uint32(j)<uint32(o){goto f
}
e=c+o
p=j-o
m:D=int32(*_i8(a,uint32(e)))
if 0<=D{goto n
}
*_i32(a,uint32(d)+12)=4
F=Fn15595(m,e,d+12)
a=m.M
if F<0{b=e
goto a
}
G=F
o:O=Fn15205(m,G,n)
a=m.M
if O==0{b=e
goto a
}
q= *_i32(a,uint32(d)+12)
if uint32(p)<uint32(q){goto f
}
e=e+q
p=p-q
goto m
c:m.G0=g+16
return v
d: *_i32(a,uint32(l1))=t
v=u
goto c
p:T=int32(*_u8(a,uint32(b)))
if T!=59{goto q
}
t=b+1
u=r
goto d
e: *_i32(a,uint32(g))=9761078
f=0
Fn15275(m,l0,1,68,3,f,f,f,f,8635152,g)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
t=s
u=f
goto d
g:j=10000000
goto h
r:if b==0{goto s
}
if c==b{s=c
goto e
}
r=Fn15577(m,c,b-c)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if r!=0{goto p
}
Fn15273(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
s=b
goto e
a:m.G0=d+16
goto r
i: *_i32(a,uint32(d)+12)=4
A=Fn15595(m,c,d+12)
a=m.M
if 0<=A{l=A
goto j
}
b=c
goto a
k:L=Fn15205(m,l,n)
a=m.M
if L!=0{goto l
}
b=c
goto a
f:b=0
goto a
n:E=D&255
if y==E{b=e
goto a
}
*_i32(a,uint32(d)+12)=1
G=E
goto o
s:Fn15278(m,l0,110,8940823)
a=m.M
P=m.ExcPending
if P==0{s=c
goto e
}
b:return 0
q:H=0
Fn15278(m,l0,23,H)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
V= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[V].(func(*base.Module,int32))(m,r)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
t=b
u=H
goto d
}
func Fn15377(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,l,b,n,f,g,o,p,q,r,e,h,s,t int32
var u,v,w,x,d,y int32
var c int64
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
if l1!=0{goto f
}
g:d=0
b:y=m.G0
m.G0=y+32
return d
e:base.Wasm_trap_unreachable()
for{}
f:l= *(*int32)(unsafe.Add(a,_consts[100]))
b=m.T0[l].(func(*base.Module,int32)int32)(m,60)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b!=0{goto h
}
i:goto g
a:return 0
h:c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b))=c
f=0
*_i32(a,uint32(b)+56)=f
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+4)=7
if l0==f{goto c
}
g= *_i32(a,uint32(l0)+80)
if g==0{goto c
}
o=Fn15102(m,g,l1,-1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=o
j: *_i32(a,uint32(b)+8)=e
if e==0{goto d
}
if l2!=0{goto k
}
l:t= *(*int32)(unsafe.Add(a,_consts[101]))
if t==0{goto m
}
u= *(*int32)(unsafe.Add(a,_consts[102]))
if u==0{goto n
}
v= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=b
goto b
c:q=Fn15578(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=q
goto j
d:Fn15359(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto i
k:h=Fn15578(m,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+40)=h
if h==0{goto d
}
goto l
m:d=b
goto b
n:d=b
goto b
}
func Fn15402(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,j,n,k,o,l,c,p,q,r,s,t,u,v,f,g int32
var w,x,y,b,h,i,z,A,B,C,d int32
e=0
if l0==e{d=e
goto a
}
if l0==l1{d=e
goto a
}
j= *_i32(a,uint32(l0)+4)
if j==18{d=e
goto a
}
n= *_i32(a,uint32(l0)+20)
if n==0{d=e
goto a
}
if l1!=0{goto f
}
g:Fn15401(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
e:d=l0
a:return d
h:l=2
if base.B2i32(k==l)^base.B2i32(j==l)!=0{goto e
}
c= *_i32(a,uint32(l1)+20)
if c!=0{goto i
}
j:f= *_i32(a,uint32(l1)+28)
g= *_i32(a,uint32(l1)+24)
if g!=0{goto k
}
l:if f!=0{goto m
}
n: *_i64(a,uint32(l1)+24)=0
w= *_i32(a,uint32(l0)+32)
x=Fn15390(m,l1,w)
a=m.M
y=m.ExcPending
if y!=0{goto d
}
if x<0{d=0
goto a
}
b= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+20)=b
h= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+24)=h
if h!=0{goto o
}
p:i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+28)=i
if i!=0{goto q
}
r:if b==0{goto b
}
z= *_i32(a,uint32(l1)+4)
if z==2{goto s
}
B= *_i32(a,uint32(b)+12)
if l0==B{goto t
}
u:C= *_i32(a,uint32(b)+16)
if C!=l0{goto b
}
*_i32(a,uint32(b)+16)=l1
b: *_i32(a,uint32(l0)+28)=0
*_i64(a,uint32(l0)+20)=0
goto e
f:k= *_i32(a,uint32(l1)+4)
if k!=18{goto h
}
goto g
d:return 0
i:p= *_i32(a,uint32(l1)+4)
if p==2{goto v
}
s= *_i32(a,uint32(c)+12)
if l1==s{goto w
}
x:u= *_i32(a,uint32(c)+16)
if u!=l1{goto c
}
v= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(c)+16)=v
c: *_i32(a,uint32(l1)+20)=0
goto j
v:q= *_i32(a,uint32(c)+44)
if q!=l1{goto c
}
r= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(c)+44)=r
goto c
w:t= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(c)+12)=t
goto x
k: *_i32(a,uint32(g)+28)=f
goto l
m: *_i32(a,uint32(f)+24)=g
goto n
o: *_i32(a,uint32(h)+28)=l1
goto p
q: *_i32(a,uint32(i)+24)=l1
goto r
s:A= *_i32(a,uint32(b)+44)
if A!=l0{goto b
}
*_i32(a,uint32(b)+44)=l1
goto b
t: *_i32(a,uint32(b)+12)=l1
goto u
}
func Fn15423(m*base.Module,l0 int32)int32{a:=m.M
var J,d,K,t,c,L,j,u,k,l,v,N,w,e,O,f int32
var x,n,o,y,P,z,g,A,Q,R,S,T,U,V,b,B int32
var p,q,C,W,D,h,E,r,s,F,X,G,i,Y,Z,H int32
var I,aa,ab int32
if l0==0{goto a
}
J= *_i32(a,uint32(l0)+4)
if J!=1{goto a
}
d=l0
l:K= *_i32(a,uint32(d)+4)
if K!=1{goto b
}
t= *_i32(a,uint32(d)+44)
if t==0{goto b
}
c=t
m:L= *_i32(a,uint32(c)+36)
if L==0{goto h
}
j= *_i32(a,uint32(c)+8)
u=8995086
if j==u{goto n
}
if j==0{goto o
}
k=j
l=u
p:v=int32(*_u8(a,uint32(k)))
N=int32(*_u8(a,uint32(l)))
if v!=N{goto q
}
w=1
if v!=0{k=k+w
l=l+w
goto p
}
e=1
c:if e==0{goto h
}
O= *_i32(a,uint32(c)+36)
f= *_i32(a,uint32(O)+8)
if f==8994066{goto i
}
x=8994066
if f==x{goto r
}
if f==0{goto s
}
n=f
o=x
t:y=int32(*_u8(a,uint32(n)))
P=int32(*_u8(a,uint32(o)))
if y!=P{goto u
}
z=1
if y!=0{n=n+z
o=o+z
goto t
}
g=1
d:if g!=0{goto i
}
h:A= *_i32(a,uint32(c)+24)
if A!=0{c=A
goto m
}
b:H= *_i32(a,uint32(d)+20)
if H!=0{d=H
goto l
}
a:return-1
j:aa= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[aa].(func(*base.Module,int32))(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto e
}
return I
v:Q= *_i32(a,uint32(c)+4)
switch Q-2{case 0:goto w
default:goto a
case 14:goto x
}
i:goto v
n:e=1
goto c
o:e=0
goto c
q:e=0
goto c
r:g=1
goto d
s:g=0
goto d
u:g=0
goto d
k:if b==0{goto a
}
B=8873963
if b==B{goto y
}
if b==0{goto z
}
p=b
q=B
A:C=int32(*_u8(a,uint32(p)))
W=int32(*_u8(a,uint32(q)))
if C!=W{goto B
}
D=1
if C!=0{p=p+D
q=q+D
goto A
}
h=1
f:if h!=0{goto C
}
E=8497425
if b==E{goto D
}
if b==0{goto E
}
r=b
s=E
F:F=int32(*_u8(a,uint32(r)))
X=int32(*_u8(a,uint32(s)))
if F!=X{goto G
}
G=1
if F!=0{r=r+G
s=s+G
goto F
}
i=1
g:if i!=0{goto H
}
Y= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[Y].(func(*base.Module,int32))(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto e
}
goto b
x:T= *_i32(a,uint32(c)+48)
U=Fn15578(m,T)
a=m.M
V=m.ExcPending
if V!=0{goto e
}
b=U
goto k
w:R=Fn15408(m,c)
a=m.M
S=m.ExcPending
if S==0{b=R
goto k
}
e:return 0
y:h=1
goto f
z:h=0
goto f
B:h=0
goto f
C:I=1
goto j
D:i=1
goto g
E:i=0
goto g
G:i=0
goto g
H:I=0
goto j
}
func Fn15701(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,n,i,f,o,p,g,q,j,r,k,s,c,t,d int32
var u,v,e,l int32
h= *_i32(a,uint32(l0)+96)
b= *_i32(a,uint32(l0)+100)
if h<b{goto d
}
if b<=0{goto e
}
if 536870911<uint32(b){goto f
}
i=1
f=int32(uint32(b+i)>>(uint(i)%32))+b
g:o= *_i32(a,uint32(l0)+104)
p= *(*int32)(unsafe.Add(a,_consts[103]))
g=m.T0[p].(func(*base.Module,int32,int32)int32)(m,o,f<<2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if g!=0{goto h
}
j= *_i32(a,uint32(l0)+20)
if j==0{goto i
}
Fn15273(m,j)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return-1
b: *_i32(a,uint32(l+e<<2))=l1
*_i32(a,uint32(l0)+96)=e+1
*_i32(a,uint32(l0)+92)=l1
return e
d:n= *_i32(a,uint32(l0)+104)
e=h
l=n
goto b
h: *_i32(a,uint32(l0)+100)=f
*_i32(a,uint32(l0)+104)=g
v= *_i32(a,uint32(l0)+96)
e=v
l=g
goto b
i:d=0
Fn15147(m,d,d,d,1,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto j
f:k= *_i32(a,uint32(l0)+20)
if k!=0{goto k
}
c=0
Fn15147(m,c,c,c,1,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return-1
e:f=10
goto g
a:return 0
k:Fn15273(m,k)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
goto c
}
func Fn15830(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,q,f,r,b,s,g,t,h,u,v,w,c,i,x int32
var d,y,j,k,z,l,A,B,C,D,n,e,E int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
m.G0=q-32
f= *_i32(a,uint32(l0)+96)
if f!=0{c=f
goto b
}
*_i32(a,uint32(l0)+92)=10
r= *(*int32)(unsafe.Add(a,_consts[100]))
b=m.T0[r].(func(*base.Module,int32)int32)(m,40)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+96)=b
if b!=0{c=b
goto b
}
g= *_i32(a,uint32(l0)+12)
if g==0{goto e
}
h=0
f:u= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=u+1
v= *_i32(a,uint32(l0))
Fn15147(m,g,h,v,19,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:E=m.G0
m.G0=E+32
return
d:base.Wasm_trap_unreachable()
for{}
b:i= *_i32(a,uint32(l0)+88)
x= *_i32(a,uint32(l0)+92)
if x<=i{goto g
}
n=c
e=i
h: *_i32(a,uint32(n+e<<2))=l1
*_i32(a,uint32(l0)+88)=e+1
*_i32(a,uint32(l0)+84)=l1
goto c
a:return
e:t= *_i32(a,uint32(l0)+4)
h=t
goto f
g:d=Fn15576(m,c,4,l0+92,10)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d!=0{*_i32(a,uint32(l0)+96)=d
D= *_i32(a,uint32(l0)+88)
n=d
e=D
goto h
}
j=0
k= *_i32(a,uint32(l0)+12)
if k==j{goto i
}
l=j
j:A= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=A+1
B= *_i32(a,uint32(l0))
Fn15147(m,k,l,B,19,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
i:z= *_i32(a,uint32(l0)+4)
l=z
goto j
}
func Fn15905(m*base.Module,l0 int32)int32{a:=m.M
var l,b,n,e,o,p,f,q,g,r,c,s,t,u,v,h int32
var w,i,x,d,y,z,k,A int32
var j int64
l= *(*int32)(unsafe.Add(a,_consts[100]))
b=m.T0[l].(func(*base.Module,int32)int32)(m,36)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+32)=0
j=0
*_i64(a,uint32(b)+24)=j
*_i64(a,uint32(b)+16)=j
*_i64(a,uint32(b)+8)=j
*_i64(a,uint32(b))=j
p= *(*int32)(unsafe.Add(a,_consts[100]))
f=m.T0[p].(func(*base.Module,int32)int32)(m,12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f==0{goto d
}
*_i32(a,uint32(f)+8)=0
*_i64(a,uint32(f))=0
*_i32(a,uint32(b)+12)=f
v= *(*int32)(unsafe.Add(a,_consts[100]))
h=m.T0[v].(func(*base.Module,int32)int32)(m,12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if h==0{goto e
}
k=0
*_i32(a,uint32(h)+8)=k
*_i64(a,uint32(h))=0
*_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(b)+20)=h
if l0==k{goto b
}
A= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=A+1
b:return b
a:return 0
c:e=0
Fn15147(m,e,e,e,16,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
d:g=0
Fn15147(m,g,g,g,16,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=0
*_i32(a,uint32(b)+12)=c
Fn15147(m,c,c,c,16,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
e:i=0
Fn15147(m,i,i,i,16,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=0
*_i32(a,uint32(b)+20)=d
Fn15147(m,d,d,d,16,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn15887(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
goto b
}
func Fn16150(m*base.Module,l0 int32)int32{a:=m.M
var e,o,b,p,c,h,i,j,q,k,l,f,r,n,s,d int32
var t,u,v,w,x,g int32
e=0
o=m.G0
b=o-32
m.G0=b
if l0==e{goto d
}
c= *_i32(a,uint32(l0)+20)
if 0<c{goto e
}
f: *_i32(a,uint32(b)+16)=9007568
Fn16140(m,l0,10,9742251,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+8)=10
g=0
b:m.G0=b+32
return g
d: *_i32(a,uint32(b))=9007568
Fn16140(m,0,10,9742251,b)
a=m.M
p=m.ExcPending
if p==0{g=e
goto b
}
a:return 0
g:n=Fn16151(m,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if n!=0{goto c
}
*_i32(a,uint32(l0)+8)=15
d= *_i32(a,uint32(l0)+12)
if d==0{goto c
}
t= *_i32(a,uint32(d)+132)
u= *_i32(a,uint32(d)+128)
Fn15147(m,t,0,u,12,d+136)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c:w= *_i32(a,uint32(l0)+12)
Fn16146(m,w,f)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=n
goto b
e:h=1
i=c-h
*_i32(a,uint32(l0)+20)=i
j= *_i32(a,uint32(l0)+28)
if c!=h{goto h
}
k=e
i: *_i32(a,uint32(l0)+16)=k
l=j+i<<2
f= *_i32(a,uint32(l))
*_i32(a,uint32(l))=0
if f!=0{goto g
}
goto f
h:q= *_i32(a,uint32(j+c<<2-8))
k=q
goto i
}
func Fn16184(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,T,j,U,D,V,E,q,F,W,k,c,X,G,H,d int32
var u,I,v,J,Y,w,K,Z,L,g,h,i,N,x,r,O int32
var e,l,y,aa,z,P,A,b,s,ab,ac,n,ad,t,ae,af int32
var ag,B,C,Q,ah,R,o,ai,aj,S,ak,p int32
f=0
if l2==f{p=f
goto b
}
T= *_i32(a,uint32(l1))
switch T-1{case 0,8:goto l
default:p=f
}
b:return p
l:j= *_i32(a,uint32(l1)+4)
if j==0{p=f
goto b
}
U= *_i32(a,uint32(j))
if U<=0{p=f
goto b
}
D=int32(*_u8(a,uint32(l2)))
if D!=0{goto m
}
E=f
n:q=0
F=f
o:W= *_i32(a,uint32(j)+8)
k= *_i32(a,uint32(W+q))
c=0
if k==c{b=c
goto a
}
X= *_i32(a,uint32(k)+4)
if X!=9{goto p
}
G=Fn15418(m,k)
a=m.M
if G!=0{d=G
goto h
}
H= *_i32(a,uint32(k)+12)
if H==0{b=c
goto a
}
d=H
h:u= *_i32(a,uint32(d)+4)
if 18<uint32(u){b=c
goto a
}
I=int32(1)<<(uint(u)%32)
if I&408==0{goto q
}
w= *_i32(a,uint32(d)+40)
if w==0{b=c
goto a
}
K=int32(*_u8(a,uint32(w)))
if K==0{b=c
goto a
}
Z=int32(*_u8(a,uint32(w)+1))
s=Z<<8|K
d:if s==E{goto r
}
if l3==0{goto e
}
return 1
m:V=int32(*_u8(a,uint32(l2)+1))
E=V<<8|D
goto n
s:p=0
goto b
i:goto s
e:S=F+1
ak= *_i32(a,uint32(j))
if S<ak{q=q+4
F=S
goto o
}
goto i
a:s=b
goto d
p:d=k
goto h
t:L= *_i32(a,uint32(d)+12)
if L==0{b=c
goto a
}
g=L
h=c
i=2
j:N= *_i32(a,uint32(g)+4)
if 1<uint32(N-3){e=h
l=i
goto f
}
x= *_i32(a,uint32(g)+40)
if x==0{e=h
l=i
goto f
}
r=int32(*_u8(a,uint32(x)))
if r==0{e=h
l=i
goto f
}
if i==1{goto u
}
O=int32(*_u8(a,uint32(x)+1))
if O!=0{goto v
}
e=r
l=1
f:y= *_i32(a,uint32(g)+12)
if y==0{goto k
}
switch N-5{case 0,9:goto k
default:}
aa= *_i32(a,uint32(y)+4)
if aa!=17{g=y
h=e
i=l
goto j
}
k:if g==d{b=e
goto a
}
z=g
w:P= *_i32(a,uint32(z)+24)
if P!=0{g=P
h=e
i=l
goto j
}
A= *_i32(a,uint32(z)+20)
if A==0{b=e
goto a
}
if A!=d{z=A
goto w
}
b=e
goto a
q:if I&6!=0{goto t
}
if u!=18{b=c
goto a
}
v= *_i32(a,uint32(d)+8)
if v==0{b=c
goto a
}
J=int32(*_u8(a,uint32(v)))
if J==0{b=c
goto a
}
Y=int32(*_u8(a,uint32(v)+1))
s=Y<<8|J
goto d
v:b=O<<8|r
goto a
u:s=r<<8+h
goto d
r:ab= *_i32(a,uint32(j)+8)
ac= *_i32(a,uint32(ab+q))
n=Fn15408(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto g
}
if n==0{goto x
}
if l2==n{goto y
}
if l2==0{goto z
}
if n==0{goto A
}
B=l2
C=n
B:Q=int32(*_u8(a,uint32(B)))
ah=int32(*_u8(a,uint32(C)))
if Q!=ah{goto C
}
R=1
if Q!=0{B=B+R
C=C+R
goto B
}
o=1
c:ai= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[ai].(func(*base.Module,int32))(m,n)
a=m.M
aj=m.ExcPending
if aj!=0{goto g
}
if o!=0{goto D
}
if l3==0{goto e
}
return 1
g:return 0
x: *_i32(a,uint32(l0)+8)=15
t= *_i32(a,uint32(l0)+12)
if t==0{goto i
}
ae= *_i32(a,uint32(t)+132)
af= *_i32(a,uint32(t)+128)
Fn15147(m,ae,0,af,12,t+136)
a=m.M
ag=m.ExcPending
if ag!=0{goto g
}
return 0
y:o=1
goto c
z:o=0
goto c
A:o=0
goto c
C:o=0
goto c
D:if l3!=0{goto e
}
return 1
}
func Fn16284(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,l,n,o,p,q,r,s,t,u,v,w,b int32
var x,y,f,g,d,h,i,e,j,k int64
c=0
if l0==c{b=c
goto a
}
l= *_i32(a,uint32(l0))
if l!=0{b=c
goto a
}
switch l1-73{case 0:goto c
case 1:goto d
default:}
switch l1-120{case 0:goto e
case 1:b=256
goto a
default:}
if l1!=17{goto f
}
if l2<208{b=0
goto a
}
w= *_i32(a,uint32(l0)+940)
*_i32(a,uint32(w)+284)=l2
return l2
a:return b
e:if l2<256{b=0
goto a
}
t= *_i32(a,uint32(l0)+940)
*_i32(a,uint32(t)+280)=l2
return 1
d:r=Fn16285(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
return r
c:n= *_i32(a,uint32(l0)+940)
x= *_i64(a,uint32(n)+360)
if x==0{b=c
goto a
}
y=Fn19039(m)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l0)+940)
f= *_i64(a,uint32(p)+360)
g=f-y
if uint64(g)<=uint64(f){goto g
}
d=0
h:h=d+999
if uint64(h)<uint64(d){goto i
}
i=h
j:if uint64(d)<15000001{goto k
}
e=i
l:j=1000000000
k=base.I64_div_u_s(e,j)
*_i64(a,uint32(l3))=k
q=base.I32_div_u_s(base.I32_wrap_i64(e-k*j),int32(1000))
*_i64(a,uint32(l3)+8)=base.I64_extend_i32_u(q)
return 1
b:return 0
g:d=g
goto h
i:i= -1
goto j
k:e=999
goto l
f:u=Fn16325(m,l0,l1,l2,l3)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
b=u
goto a
}
func Fn16595(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,k,l,E,g,n,F,o,f,i,G,H,I,p,d,c int32
var J,K,L,q,r,s,t,u,v,j,w,N,O,P,x,y int32
var z,A,B,C,D,e,Q,R,S,b int32
h=0
k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(k)+980)
if l==h{f=h
goto b
}
E= *_i32(a,uint32(k)+976)
g=E
n=l
c:F=int32(*_u16(a,uint32(g+16)))
if l1!=F{goto d
}
f=g
b:if l4!=0{goto e
}
f:if f==0{goto g
}
i=0
G= *_i32(a,uint32(l0)+12)
H= *_i32(a,uint32(G)+116)
I= *_i32(a,uint32(H)+40)
p=f+I&8
d= *_i32(a,uint32(p)+20)
if d<i{b=i
goto a
}
c= *_i32(a,uint32(p)+24)
if c<0{b=i
goto a
}
if c!=0{goto h
}
j=1
i:if d!=0{goto j
}
e=j
k:Q= *_i32(a,uint32(l0)+12)
R= *_i32(a,uint32(Q)+116)
S=int32(*_u8(a,uint32(R)+40))
if S&8!=0{b=e
goto a
}
if l4==0{b=e
goto a
}
if l3!=772{b=e
goto a
}
if e==0{b=e
goto a
}
*_i32(a,uint32(l4))=base.B2i32(uint32(c-772)<4294966525)
b=1
a:if l5!=0{goto l
}
m:return b
d:o=n-1
if o!=0{g=g+40
n=o
goto c
}
f=h
goto b
e: *_i32(a,uint32(l4))=0
goto f
g:b=0
goto a
h:if l2!=c{goto n
}
u=0
o:v=u
p:j=base.B2i32(v<=0)
goto i
n:J= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(J)+116)
L=int32(*_u8(a,uint32(K)+40))
if L&8==0{goto q
}
if l2==256{goto r
}
r=l2
s:if c==256{goto t
}
s=c
u:if s<r{goto v
}
t=1
w:u=t
goto o
q:if l2<c{goto x
}
q=1
y:v=q
goto p
x:q= -1
goto y
r:r=65280
goto s
t:s=65280
goto u
v:t= -1
goto w
j:w=0
if l3!=d{goto z
}
B=w
A:C=B
B:if 0<=C{goto C
}
D=w
D:e=D
goto k
z:N= *_i32(a,uint32(l0)+12)
O= *_i32(a,uint32(N)+116)
P=int32(*_u8(a,uint32(O)+40))
if P&8==0{goto E
}
if l3==256{goto F
}
y=l3
G:if d==256{goto H
}
z=d
I:if z<y{goto J
}
A=1
K:B=A
goto A
E:if l3<d{goto L
}
x=1
M:C=x
goto B
L:x= -1
goto M
F:y=65280
goto G
H:z=65280
goto I
J:A= -1
goto K
C:D=j
goto D
l: *_i32(a,uint32(l5))=f
goto m
}
func Fn16612(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,B,k,l,C,D,E,F,G,H,I,J,n,o,h,i int32
var b,j,c,e,f,K,L,N,p,q,r,s,t,u,O,P int32
var Q,v,w,x,y,z,A,R,S,g int32
d=0
B= *_i32(a,uint32(l1)+36)
if B==d{g=d
goto a
}
k= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(k))
C= *_i32(a,uint32(k)+116)
D=int32(*_u8(a,uint32(C)+40))
if D&8!=0{goto e
}
if l==65536{goto f
}
J= *_i32(a,uint32(l0)+36)
n=44
o=48
h=J
g:i=n
b=h
j=o
c=h
b:e= *_i32(a,uint32(l1+i))
if e== -1{g=d
goto a
}
f= *_i32(a,uint32(l1+j))
if f== -1{g=d
goto a
}
if e==0{goto c
}
if c==0{goto c
}
if e!=c{goto h
}
t=0
i:u=t
j:if 0<u{g=d
goto a
}
c:if f==0{goto d
}
if b==0{goto d
}
if f!=b{goto k
}
z=0
l:A=z
m:if A<0{g=d
goto a
}
d:R=Fn16609(m,l0,327691,l1)
a=m.M
S=m.ExcPending
if S!=0{goto n
}
g=base.B2i32(R!=0)
a:return g
e:if l!=131071{G= *_i32(a,uint32(l0)+36)
n=52
o=56
h=G
goto g
}
E= *_i32(a,uint32(l0)+2020)
F= *_i32(a,uint32(l0)+2024)
i=52
b=E
j=56
c=F
goto b
f:H= *_i32(a,uint32(l0)+2020)
I= *_i32(a,uint32(l0)+2024)
i=44
b=H
j=48
c=I
goto b
h:K= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(K)+116)
N=int32(*_u8(a,uint32(L)+40))
if N&8==0{goto o
}
if e==256{goto p
}
q=e
q:if c==256{goto r
}
r=c
s:if r<q{goto t
}
s=1
u:t=s
goto i
o:if e<c{goto v
}
p=1
w:u=p
goto j
v:p= -1
goto w
p:q=65280
goto q
r:r=65280
goto s
t:s= -1
goto u
k:O= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(O)+116)
Q=int32(*_u8(a,uint32(P)+40))
if Q&8==0{goto x
}
if f==256{goto y
}
w=f
z:if b==256{goto A
}
x=b
B:if x<w{goto C
}
y=1
D:z=y
goto l
x:if f<b{goto E
}
v=1
F:A=v
goto m
E:v= -1
goto F
y:w=65280
goto z
A:x=65280
goto B
C:y= -1
goto D
n:return 0
}
func Fn16662(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,p,b,q,r,s,f,t,g,h,u,i,v,w int32
var d,x,y,z,A,B,j,k,C,D,E,F,G,e,H,c int32
l=l1
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
b=p-16
m.G0=b
q= *_i32(a,uint32(l0)+312)
if 0<q{goto f
}
g:if l3==0{goto h
}
g= *_i32(a,uint32(l0)+1896)
if g==0{goto c
}
h=int32(*_u8(a,uint32(g)+768))
if 3<uint32((h-1)&255){goto c
}
i=int32(256)<<(uint(h)%32)
i:if uint32(i)<uint32(l3){goto j
}
*_u8(a,uint32(b))=uint8(l)
y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(y))
if z==131071{goto k
}
d:B= *_i32(a,uint32(l0)+36)
j=B
l: *_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=j
k=1
C= *_i32(a,uint32(l0)+2732)
D= *_i32(a,uint32(l0)+2724)
E= *_i32(a,uint32(D)+24)
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,C,b,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=Fn16666(m,l0,k,F,9135660,664)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if e<=0{c=e
goto b
}
*_i32(a,uint32(l4))=l3
c=e
b:m.G0=b+16
return c
e:base.Wasm_trap_unreachable()
for{}
f:r= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(r)+80)
f=m.T0[s].(func(*base.Module,int32)int32)(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if f<=0{c=f
goto b
}
goto g
a:return 0
h:c=0
goto b
c:u= *_i32(a,uint32(l0)+2044)
i=u
goto i
j:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9135660,645,8889880)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=0
Fn16899(m,l0,80,194,d,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=d
goto b
k:A= *_i32(a,uint32(l0)+2024)
if A!=256{j=65279
goto l
}
goto d
goto d
}
func Fn16665(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,e,l,c,n,o,p,q,r,s,t,f,u,g int32
var v,w,x,y,b,d,z,h,A int32
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
e= *_i32(a,uint32(l1))
if e!=0{goto f
}
if l2!=0{goto g
}
b:v= *_i32(a,uint32(l1)+16)
Fn18829(m,v,9135179,584)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+16)=0
x= *_i32(a,uint32(l0)+2800)
*_i32(a,uint32(l0)+2800)=x+1
y= *_i32(a,uint32(l1)+20)
b=l2
d=y
c: *_i32(a,uint32(l1)+20)=d-b
if b==d{goto d
}
z= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=z+b
h:h=1
i:A=m.G0
m.G0=A+32
return h
e:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l1)+24)=0
goto h
f:if l2==0{goto j
}
c=l2
k:n= *_i32(a,uint32(l0)+2728)
o= *_i32(a,uint32(l0)+2720)
p= *_i32(a,uint32(o)+36)
q=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,n,e,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn16666(m,l0,0,q,9135179,574)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<=0{h=0
goto i
}
f= *_i32(a,uint32(l1)+20)
if c!=f{b=c
d=f
goto c
}
*_i32(a,uint32(l1)+20)=0
u= *_i32(a,uint32(l0)+2800)
*_i32(a,uint32(l0)+2800)=u+1
goto d
j:l= *_i32(a,uint32(l1)+20)
c=l
goto k
a:return 0
g:g= *_i32(a,uint32(l1)+20)
if l2!=g{b=l2
d=g
goto c
}
goto b
goto b
}
func Fn16886(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,q,d,e,b,r,s,t,f,u,g,h,v,w,x,i int32
var y,z,A,c,j,k,B,l,n,o int32
p= *_i32(a,uint32(l0)+uint32(_consts[104]))
if p==0{goto b
}
d= *_i32(a,uint32(l1)+8)
if d!=0{goto c
}
d:r=2
*_u8(a,uint32(l0)+2281)=uint8(r)
Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9123752,2362,8915599)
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
return 0
b:q=0
*_u16(a,uint32(l0)+2280)=uint16(q)
return 1
e:g=0
*_i32(a,uint32(l1)+8)=g
h=e+1
*_i32(a,uint32(l1))=h+b
if b==g{goto f
}
z= *_i32(a,uint32(l0)+uint32(_consts[105]))
A= *_i32(a,uint32(l0)+uint32(_consts[104]))
c=h
j=b
g:k=int32(*_u8(a,uint32(c)))
B=Fn37982(m,A,k,z)
a=m.M
if B!=0{goto h
}
l=1
n=j-l
if n!=0{c=c+l
j=n
goto g
}
o=2
i: *_u8(a,uint32(l0)+2281)=uint8(o)
return 1
c:e= *_i32(a,uint32(l1))
b=int32(*_u8(a,uint32(e)))
if d-1==b{goto e
}
goto d
a:return 0
f:v=2
*_u8(a,uint32(l0)+2281)=uint8(v)
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123752,2367,8915599)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
i=0
Fn16899(m,l0,50,110,i,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
h: *_u8(a,uint32(l0)+2280)=uint8(k)
o=1
goto i
}
func Fn16981(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,j,c,k,d,l,n,e,o,p,q,r,f,s,t int32
var u,v,w,x,g,y,z,A,h int32
b= *_i32(a,uint32(l0)+720)
if b==0{goto e
}
d= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(d)+116)
n=int32(*_u8(a,uint32(l)+40))
if n&8!=0{goto b
}
e= *_i32(a,uint32(d))
if e<772{goto b
}
if e==65536{goto b
}
o=Fn18870(m,l1,0,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto b
}
Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9123781,4176,8897472)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn16899(m,l0,80,786691,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
e:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9123781,4167,8897472)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
Fn16899(m,l0,80,786691,c,c)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
b:t=int32(*_u8(a,uint32(l0)+2282))
switch t{case 0:goto f
default:case 2:goto g
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123781,4193,8897472)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
Fn16899(m,l0,80,786691,g,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
c:return h
d:h=1
goto c
f:z=Fn16955(m,l0,l1,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{h=0
goto c
}
goto d
g:u=Fn16954(m,l0,l1,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto d
}
return 0
}
func Fn17286(m*base.Module,l0 int32){a:=m.M
var f,l,n,b,o,p,d,c,q,g,h,i,r,s,e,j int32
var t,u,k,v,w int32
f= *_i32(a,uint32(l0)+36)
if f==0{goto c
}
d: *_i32(a,uint32(l0)+36)=f+1
return
e:n= *_i32(a,uint32(l0)+32)
b= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(l0)+28)
if b!=o{goto f
}
if b!=0{goto g
}
d=32
h:c=Fn18720(m,d,4,9119283,273)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c==0{goto i
}
g= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(l0)+24)
if h==0{goto b
}
i=h<<2
if i==0{goto b
}
base.MemoryCopy(m,c,g,i)
b:Fn18829(m,g,9119283,277)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+28)=d
*_i32(a,uint32(l0)+20)=c
s= *_i32(a,uint32(l0)+24)
e=s
j=c
j: *_i32(a,uint32(l0)+24)=e+1
*_i32(a,uint32(j+e<<2))=n
return
c:l= *_i32(a,uint32(l0)+40)
if l==0{goto e
}
goto d
i:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9119283,193,8471538)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
k=0
Fn17930(m,3,109,k,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=w+1
return
f:p= *_i32(a,uint32(l0)+20)
e=b
j=p
goto j
g:d=int32(uint32(b*3)>>1)
goto h
a:return
}
func Fn17829(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,i,j,k,l,n,c,o,p,q,f,r,d,g,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,e,N,b,O int32
h=m.G0
i=m.G4
if h-i<65536{goto h
}
j=m.G0
m.G0=j-32
if l1==0{goto d
}
k= *_i32(a,uint32(l0)+40)
l=Fn17312(m,l1,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto d
}
b=0
b:O=m.G0
m.G0=O+32
return b
h:base.Wasm_trap_unreachable()
for{}
d:c=0
if l2|l3==c{e=c
goto c
}
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+148)
if p!=0{goto i
}
if l2==0{goto e
}
E= *_i32(a,uint32(l0)+68)
F=Fn17312(m,l2,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto e
}
Fn17285(m,0)
a=m.M
H=m.ExcPending
if H==0{b=0
goto b
}
a:return 0
c:Fn17285(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b=1
goto b
i:if l4!=0{d=c
g=l4
goto f
}
q= *_i32(a,uint32(l0)+104)
f=Fn17281(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if f!=0{d=f
g=f
goto f
}
b=0
goto b
f:if l2==0{goto g
}
s= *_i32(a,uint32(l0)+68)
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+148)
v=m.T0[u].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l2,s,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto g
}
Fn17285(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=0
goto b
g:if l3==0{e=d
goto c
}
y= *_i32(a,uint32(l0)+72)
z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z)+148)
B=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l3,y,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{e=d
goto c
}
Fn17285(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=0
goto b
e:if l3==0{e=c
goto c
}
I= *_i32(a,uint32(l0)+72)
J=Fn17312(m,l3,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{e=c
goto c
}
Fn17285(m,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b=0
goto b
}
func Fn18268(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,o,b,e,p,q,r,s,h,t,i,u,c,v,j,w int32
var f,x,y,z,k,A,B,C,l,n,D,E,F,g int32
d=0
o=m.G0
b=o-16
m.G0=b
e= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=d
p=Fn18269(m,b+8,b+12,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto e
}
i=Fn17703(m,e,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if i<=0{f=d
goto b
}
c=Fn18826(m,i,9128758,83)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{f=d
goto b
}
*_i32(a,uint32(b)+4)=c
j=Fn17703(m,e,b+4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<j{goto f
}
f=c
b:x= *_i32(a,uint32(b)+8)
l=x
n=f
g:if l==16{goto h
}
c:Fn18829(m,n,9128758,96)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=0
d:m.G0=b+16
return g
a:return 0
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9128758,77,8982891)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=0
Fn17930(m,16,524304,h,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=d
goto d
f:y=Fn19055(m,408)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k= *_i32(a,uint32(b)+8)
A= *_i32(a,uint32(b)+12)
B=Fn20006(m,l0,y,k,A,c,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{g=1
goto d
}
l=k
n=c
goto g
h:D= *_i32(a,uint32(b)+12)
Fn17052(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
goto c
}
func Fn18498(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,N,b,p,q,e,i,r,f,j,c,k,l,n,O int32
var s,t,P,Q,R,u,v,S,w,T,x,U,V,y,W,X int32
var Y,z,A,B,C,Z,D,aa,E,o,d,F,G,ab,ac,H int32
var ad,I,J,g int32
var h int64
K=m.G0
L=m.G4
if K-L<65536{goto j
}
N=m.G0
b=N-144
m.G0=b
p=1
if l1==0{g=p
goto b
}
q= *_i32(a,uint32(l1))
if q==0{g=p
goto b
}
e=b+4
i=l1
r=q
k:f=0
base.MemoryFill(m,b+40,f,int32(104))
*_i32(a,uint32(e)+32)=f
h=0
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
*_i32(a,uint32(b))=1
*_i32(a,uint32(b)+28)=r
j=24241568
c=f
k=f
l:l= *_i32(a,uint32(c)+uint32(_consts[106]))
n= -1
O=base.B2i32(l==n)
s= *_i32(a,uint32(c)+uint32(_consts[107]))
if O==base.B2i32(s!=n){goto a
}
t= *_i32(a,uint32(c)+uint32(_consts[108]))
if t!= -1{goto m
}
n:if l==n{goto f
}
Q= *_i32(a,uint32(b)+4)
if Q==l{goto f
}
R= *_i32(a,uint32(b)+8)
if R!=s{goto a
}
f:u=j+k*40
v= *_i32(a,uint32(b)+16)
if v!=0{goto o
}
w= *_i32(a,uint32(b)+20)
if w!=0{goto p
}
B= *_i32(a,uint32(b)+28)
if B==0{goto q
}
C= *_i32(a,uint32(c)+uint32(_consts[109]))
if C!=0{goto r
}
s:D= *_i32(a,uint32(c)+uint32(_consts[110]))
if D==0{goto t
}
aa=Fn18852(m,B,D)
a=m.M
if aa==0{o=u
goto c
}
a:E=c+40
if 1680!=E{c=E
k=k+1
goto l
}
d=0
d:if d==0{goto e
}
*_i32(a,uint32(b)+72)=i
*_i32(a,uint32(b)+64)=l0
F= *_i32(a,uint32(d))
*_i32(a,uint32(b)+44)=F
if F!=1{goto e
}
G= *_i32(a,uint32(d)+36)
if G==0{goto e
}
ab=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,0,d,b+40)
a=m.M
ac=m.ExcPending
if ac!=0{goto g
}
H= *_i32(a,uint32(b)+132)
if H!=0{goto u
}
h:I=i+20
J= *_i32(a,uint32(I))
if J!=0{i=I
r=J
goto k
}
g=ab
b:m.G0=b+144
return g
j:base.Wasm_trap_unreachable()
for{}
v:g= -2
goto b
e:goto v
c:d=o
goto d
t:o=j+c
goto c
m:P= *_i32(a,uint32(b)+12)
if P&t==0{goto a
}
goto n
o:S= *_i32(a,uint32(c)+uint32(_consts[111]))
if v!=S{goto a
}
o=u
goto c
p:T= *_i32(a,uint32(c)+uint32(_consts[109]))
switch T{case 0,2:default:goto a
}
x= *_i32(a,uint32(c)+uint32(_consts[112]))
if x==0{goto i
}
U=Fn18852(m,w,x)
a=m.M
if U!=0{goto i
}
V= *_i32(a,uint32(b)+20)
z=0
A=V
w: *_i32(a,uint32(b)+24)=z
*_i32(a,uint32(b)+20)=A
d=j+c
goto d
i:y= *_i32(a,uint32(c)+uint32(_consts[113]))
if y==0{goto a
}
W= *_i32(a,uint32(b)+24)
X=Fn18852(m,W,y)
a=m.M
if X!=0{goto a
}
Y= *_i32(a,uint32(b)+24)
z=Y
A=0
goto w
q:d=0
goto d
r:Z= *_i32(a,uint32(b))
if Z!=C{goto a
}
goto s
g:return 0
u:Fn18829(m,H,9131175,719)
a=m.M
ad=m.ExcPending
if ad!=0{goto g
}
goto h
goto h
}
func Fn18513(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,n,f,g,h,o,i,p,j,k,l,c,q,r,s,d int32
var t,b int32
e=Fn18496(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if e<=0{b=e
goto a
}
f= *_i32(a,uint32(l2)+4)
if base.B2i32(l0==1)&base.B2i32(f==2)==0{goto e
}
f:g= *_i32(a,uint32(l2)+20)
if 2<uint32(g){goto g
}
h= *_i32(a,uint32(g<<3)+uint32(_consts[114]))
*_i32(a,uint32(l2)+24)=h
o=Fn37997(m,h)
a=m.M
*_i32(a,uint32(l2)+20)=o
c:i=Fn18495(m,l0,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if i<=0{b=i
goto a
}
j= *_i32(a,uint32(l2)+4)
if base.B2i32(l0==7)&base.B2i32(j==2)==0{goto h
}
i:l=0
c= *_i32(a,uint32(l2)+24)
q=Fn37990(m,c,9312214)
a=m.M
if q==l{d=l
goto d
}
r=Fn37990(m,c,9169303)
a=m.M
if r==0{d=1
goto d
}
s=Fn37990(m,c,9169405)
a=m.M
if s!=0{goto j
}
d=2
d:if l0!=2{goto k
}
l: *_i32(a,uint32(l2)+24)=0
b=1
a:return b
b:return 0
e:if l0!=8{goto c
}
if f!=1{goto c
}
goto f
g:return 0
h:k=1
if l0!=2{b=k
goto a
}
if j!=1{b=k
goto a
}
goto i
j:return 0
k:t= *_i32(a,uint32(d<<3)+uint32(_consts[115]))
*_i32(a,uint32(l2)+20)=t
goto l
}
func Fn18848(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,c,d,f,j,k,t,u,l,v,n,w,g,o,x int32
var h,y,z,p,A,q,i,r,B,C,s,D,E int32
b=l0
e=l3
c=0
b:d=e
c:f=int32(*_u8(a,uint32(d)))
if f==0{goto d
}
j=d+1
if f==58{d=j
goto c
}
k=int32(*_u8(a,uint32(j)))
if k==0{goto e
}
n=(k-48)&255
if uint32(n)<=54{goto f
}
g= -1
g:o=(f-48)&255
if uint32(o)<=54{goto h
}
h= -1
i:if g|h<0{goto j
}
q=d+2
i=c+1
r=0
if b==r{b=r
e=q
c=i
goto b
}
if uint32(l1)<uint32(i){goto k
}
E=h<<4|g
*_u8(a,uint32(b))=uint8(E)
b=b+1
e=q
c=i
goto b
d:if l2!=0{goto l
}
m:return 1
e:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9123885,229,8693639)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
l=0
Fn17930(m,15,103,l,l)
a=m.M
v=m.ExcPending
if v==0{return 0
}
a:return 0
f:w= *_i32(a,uint32(n<<2)+uint32(_consts[116]))
g=w
goto g
h:x= *_i32(a,uint32(o<<2)+uint32(_consts[116]))
h=x
goto i
j:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9123885,235,8693639)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
p=0
Fn17930(m,15,102,p,p)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
k:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9123885,241,8693639)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
s=0
Fn17930(m,15,116,s,s)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return 0
l: *_i32(a,uint32(l2))=c
goto m
}
func Fn18857(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,c,i,j,b,k,l,f,n,o,p,q,r,s,t,u int32
var d,v,g,w,x,e int32
h=m.G0
c=h-16
m.G0=c
i= *_i32(a,uint32(l0)+20)
if i==0{goto a
}
if l3!=0{goto d
}
e:b=Fn18827(m,20,9122434,380)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if b==0{goto a
}
*_i32(a,uint32(b)+8)=l3
l= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=l
*_i32(a,uint32(l0)+20)=b
f= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=f+l3
if l3==0{goto f
}
*_i32(a,uint32(b)+4)=f
n=Fn18856(m,l0,l3,c+12)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n==0{goto a
}
p= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=p+l3
q= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=q+l3
g:r=Fn18856(m,l0,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r==0{e=0
goto c
}
t= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=t+l1
u= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=u+l1
d= *_i32(a,uint32(l0)+20)
if d==0{goto a
}
v= *_i32(a,uint32(d))
if v==0{goto a
}
g=1
w=Fn18858(m,l0,d,g)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w!=0{e=g
goto c
}
a:e=0
c:m.G0=c+16
return e
d:j=int32(*_u8(a,uint32(l0)+24))
if j&1!=0{goto a
}
goto e
b:return 0
f: *_i32(a,uint32(b)+4)=0
goto g
}
func Fn19070(m*base.Module,l0 int32)int32{a:=m.M
var g,c,T,d,h,D,i,j,k,E,F,U,G,V,W,X int32
var l,H,n,o,I,Y,Z,p,q,J,r,e,s,t,K,L int32
var u,N,v,w,x,O,y,f,z,A,P,Q,B,R,C,aa int32
var b,ab,S int32
g=0
c= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(l0))
switch T{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
default:S=g
}
h:return S
a:ab= *_i32(a,uint32(l0))
S=b&1073741823|ab<<30
goto h
g:aa= *_i32(a,uint32(c)+8)
b=aa
goto a
f:w= *_i32(a,uint32(c)+4)
x=0
if w==x{C=x
goto b
}
O=int32(*_u8(a,uint32(w)))
if O==0{C=x
goto b
}
y=0
f=O
z=w+1
A=256
i:P=(int32(uint32(f)>>2)^f)&15
Q=A|base.I32_extend8_s(f)
B=int32(int64(y<<(uint(P)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(y))>>(uint(base.I64_extend_i32_u(32-P))%64)))))^Q*Q
R=int32(*_u8(a,uint32(z)))
if R!=0{y=B
f=R
z=z+1
A=A+256
goto i
}
C=int32(uint32(B)>>16)^B
b:b=C
goto a
e:p= *_i32(a,uint32(c))
q=0
if p==q{v=q
goto c
}
J=int32(*_u8(a,uint32(p)))
if J==0{v=q
goto c
}
r=0
e=J
s=p+1
t=256
j:K=(int32(uint32(e)>>2)^e)&15
L=t|base.I32_extend8_s(e)
u=int32(int64(r<<(uint(K)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(r))>>(uint(base.I64_extend_i32_u(32-K))%64)))))^L*L
N=int32(*_u8(a,uint32(s)))
if N!=0{r=u
e=N
s=s+1
t=t+256
goto j
}
v=int32(uint32(u)>>16)^u
c:b=v
goto a
d:d= *_i32(a,uint32(c)+12)
h=d<<20
if d<=0{b=h
goto a
}
D= *_i32(a,uint32(c)+16)
if d!=1{goto k
}
o=g
I=h
l:Y=int32(*_u8(a,uint32(o+D)))
Z=base.I32_rem_u_s(o*3,int32(24))
b=int32(int64(Y<<(uint(Z)%32))^int64(I))
goto a
k:i=3
j=g
k=0
E=h
m:F=j+D
U=int32(*_u8(a,uint32(F+1)))
G=24
V=base.I32_rem_u_s(i,G)
W=int32(*_u8(a,uint32(F)))
X=base.I32_rem_u_s(k,G)
l=int32(int64(U<<(uint(V)%32))^int64(int32(int64(W<<(uint(X)%32))^int64(E))))
H=6
n=j+2
if d&2147483646!=n{i=i+H
j=n
k=k+H
E=l
goto m
}
if d&1==0{b=l
goto a
}
o=n
I=l
goto l
}
func Fn19104(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,aI,o,aJ,aK,aL,F,f,aM,v,G,aN,aO,H,j int32
var d,I,J,w,K,L,N,O,aP,aQ,P,Q,aR,aS,R,aT int32
var aU,b,S,aV,aW,T,g,aX,x,U,aY,aZ,V,k,e,W int32
var X,y,Y,Z,aa,ab,a0,a1,ac,ad,a2,a3,ae,a4,a5,c int32
var p,q,a6,a7,z,a8,A int32
var af,a9,ag,ba,l,B,r,ah,ai,aj,ak,al,C,am,an,ao int64
var ap,aq,s,ar,as,at,bb,bc,n,D,t,au,av,aw,ax,ay int64
var E,az,aA,aB,aC,aD,u,aE,aF,aG,aH,bd int64
_,_,_=aJ,ba,bc
h=m.G0
i=h+ -64
m.G0=i
aI=m.G0
o=aI-16
m.G0=o
*_i64(a,uint32(o)+8)=0
af=1000000000
aJ=Fn37745(m,0,af,o+8)
a=m.M
a9= *_i64(a,uint32(o)+8)
ag=base.I64_div_u_s(a9,af)
m.G0=o+16
aK= *_i32(a,uint32(l0)+4)
if aK==24{goto j
}
F=0
k:if F==0{goto d
}
f=h+ -48
aM=m.G0
v=aM-16
m.G0=v
if l0==0{goto l
}
aO=Fn17490(m,f,l0)
a=m.M
H=aO
m:m.G0=v+16
if H==0{goto d
}
j=h+ -48
d=0
I= *_i32(a,uint32(j)+20)
B=base.I64_extend_i32_s(I)+1900
if 9999<uint64(B){b=d
goto a
}
J= *_i32(a,uint32(j)+12)
if J<=0{b=d
goto a
}
w= *_i32(a,uint32(j)+16)
r=base.I64_extend_i32_s(w)+1
if 12<uint64(r){b=d
goto a
}
K= *_i32(a,uint32(j))
L= *_i32(a,uint32(j)+4)
N= *_i32(a,uint32(j)+8)
ah=int64(1)<<(uint(r)%64)
if ah&5546!=0{C=31
goto g
}
if ah&2640==0{goto n
}
C=30
g:am=base.I64_extend_i32_s(J)
if uint64(C)<uint64(am){b=d
goto a
}
if 59<K{b=d
goto a
}
if 59<L{b=d
goto a
}
if 23<N{b=d
goto a
}
an=base.I64_extend_i32_s(K)
ao=base.I64_extend_i32_s(L)
ap=base.I64_extend_i32_s(N)
if an|(ao|ap)<0{b=d
goto a
}
P=1
if P<w{goto o
}
aq=9
p:Q=2
aR=base.I32_div_u_s((base.I32_wrap_i64(aq+r)*153+Q)&65535,int32(5))
s=B-base.I64_extend_i32_u(base.B2i32(w<Q))
if s<0{goto q
}
ar=s
r:aS=base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(ar)),int32(400))
as=base.I64_extend16_s(base.I64_extend_i32_u(aS))
at=as*-400+s
R=base.I32_extend16_s(base.I32_wrap_i64(at))
aT=base.I32_div_s(R,int32(4))
aU=base.I32_div_s(R,int32(-100))
*_i64(a,uint32(h+-56))=ap*3600+ao*60+an+(am+base.I64_extend_i32_u(aR)+as*146097+at*365+base.I64_extend16_s(base.I64_extend_i32_u(aT))+base.I64_extend16_s(base.I64_extend_i32_u(aU)))*86400-62162121600
b=P
a:if b==0{goto d
}
bb= *_i64(a,uint32(i)+8)
if ag+300<bb{goto s
}
S=1
if l1==0{A=S
goto h
}
aV= *_i32(a,uint32(l1)+4)
if aV==24{goto t
}
T=0
u:if T==0{goto e
}
g=h+ -48
aX=m.G0
x=aX-16
m.G0=x
if l1==0{goto v
}
aZ=Fn17490(m,g,l1)
a=m.M
V=aZ
w:m.G0=x+16
if V==0{goto e
}
k=h+ -48
e=0
W= *_i32(a,uint32(k)+20)
D=base.I64_extend_i32_s(W)+1900
if 9999<uint64(D){c=e
goto b
}
X= *_i32(a,uint32(k)+12)
if X<=0{c=e
goto b
}
y= *_i32(a,uint32(k)+16)
t=base.I64_extend_i32_s(y)+1
if 12<uint64(t){c=e
goto b
}
Y= *_i32(a,uint32(k))
Z= *_i32(a,uint32(k)+4)
aa= *_i32(a,uint32(k)+8)
au=int64(1)<<(uint(t)%64)
if au&5546!=0{E=31
goto i
}
if au&2640==0{goto x
}
E=30
i:az=base.I64_extend_i32_s(X)
if uint64(E)<uint64(az){c=e
goto b
}
if 59<Y{c=e
goto b
}
if 59<Z{c=e
goto b
}
if 23<aa{c=e
goto b
}
aA=base.I64_extend_i32_s(Y)
aB=base.I64_extend_i32_s(Z)
aC=base.I64_extend_i32_s(aa)
if aA|(aB|aC)<0{c=e
goto b
}
ac=1
if ac<y{goto y
}
aD=9
z:ad=2
a2=base.I32_div_u_s((base.I32_wrap_i64(aD+t)*153+ad)&65535,int32(5))
u=D-base.I64_extend_i32_u(base.B2i32(y<ad))
if u<0{goto A
}
aE=u
B:a3=base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(aE)),int32(400))
aF=base.I64_extend16_s(base.I64_extend_i32_u(a3))
aG=aF*-400+u
ae=base.I32_extend16_s(base.I32_wrap_i64(aG))
a4=base.I32_div_s(ae,int32(4))
a5=base.I32_div_s(ae,int32(-100))
*_i64(a,uint32(i))=aC*3600+aB*60+aA+(az+base.I64_extend_i32_u(a2)+aF*146097+aG*365+base.I64_extend16_s(base.I64_extend_i32_u(a4))+base.I64_extend16_s(base.I64_extend_i32_u(a5)))*86400-62162121600
c=ac
b:if c==0{goto e
}
aH= *_i64(a,uint32(i))
if aH<ag-300{goto C
}
bd= *_i64(a,uint32(i)+8)
if bd<=aH{A=S
goto h
}
p=124
q=355
c:Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto f
}
Fn17929(m,9127908,q,8398238)
a=m.M
a7=m.ExcPending
if a7!=0{goto f
}
z=0
Fn17930(m,39,p,z,z)
a=m.M
a8=m.ExcPending
if a8!=0{goto f
}
A=z
h:m.G0=i- -64
return A
d:p=123
q=326
goto c
j:aL=Fn17490(m,0,l0)
a=m.M
F=aL
goto k
l:G=v+8
ba=Fn37737(m,G)
a=m.M
l=0
*_i64(a,uint32(f)+40)=l
*_i64(a,uint32(f)+32)=l
*_i64(a,uint32(f)+24)=l
*_i64(a,uint32(f)+16)=l
*_i64(a,uint32(f)+8)=l
*_i64(a,uint32(f))=l
aN=Fn17483(m,G,f)
a=m.M
H=base.B2i32(aN!=0)
goto m
n:if r!=2{b=d
goto a
}
ai=28
O=base.I32_wrap_i64(B)&65535
aP=base.I32_rem_u_s(O,int32(100))
if aP!=0{goto D
}
aj=ai
E:if I&3!=0{goto F
}
ak=aj
G:aQ=base.I32_rem_u_s(O,int32(400))
if aQ!=0{goto H
}
al=29
I:C=al
goto g
D:aj=29
goto E
F:ak=ai
goto G
H:al=ak
goto I
o:aq=65533
goto p
q:ar=s+65137
goto r
s:p=126
q=331
goto c
e:p=122
q=345
goto c
t:aW=Fn17490(m,0,l1)
a=m.M
T=aW
goto u
v:U=x+8
bc=Fn37737(m,U)
a=m.M
n=0
*_i64(a,uint32(g)+40)=n
*_i64(a,uint32(g)+32)=n
*_i64(a,uint32(g)+24)=n
*_i64(a,uint32(g)+16)=n
*_i64(a,uint32(g)+8)=n
*_i64(a,uint32(g))=n
aY=Fn17483(m,U,g)
a=m.M
V=base.B2i32(aY!=0)
goto w
x:if t!=2{c=e
goto b
}
av=28
ab=base.I32_wrap_i64(D)&65535
a0=base.I32_rem_u_s(ab,int32(100))
if a0!=0{goto J
}
aw=av
K:if W&3!=0{goto L
}
ax=aw
M:a1=base.I32_rem_u_s(ab,int32(400))
if a1!=0{goto N
}
ay=29
O:E=ay
goto i
J:aw=29
goto K
L:ax=av
goto M
N:ay=ax
goto O
y:aD=65533
goto z
A:aE=u+65137
goto B
C:p=125
q=350
goto c
f:return 0
}
func Fn19189(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,n,o,p,j,q,r,s,t,u,k,v,h,c,w int32
var x,y,z,A,B,C,d,e,f,D,E,i,F,G,H,l int32
g=0
b=Fn17099(m,24126696)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto c
}
r= *_i32(a,uint32(b))
Fn17014(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn19055(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b))=t
if 0<l2{goto d
}
e:B=Fn19448(m,l0,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{l=1
goto f
}
d=524303
e=g
f=89
b:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9123816,f,8695877)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i=0
Fn17930(m,33,d,i,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17052(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17140(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=i
f:return l
a:return 0
c:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9123816,66,8695877)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
j=0
Fn17930(m,33,524301,j,j)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
d:k=Fn17099(m,24126376)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+4)=k
h=524301
if k==0{d=h
e=g
f=73
goto b
}
c=Fn17054(m,2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if c==0{d=h
e=g
f=77
goto b
}
x=Fn17000(m,c,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{z= *_i32(a,uint32(b)+4)
*_i32(a,uint32(z)+4)=c
A= *_i32(a,uint32(b)+4)
*_i32(a,uint32(A))=2
goto e
}
d=h
e=c
f=81
goto b
}
func Fn19301(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,s,t,b,u,v,w,h,x,i,y,z,A,j,B int32
var C,k,D,E,F,f,l,g,n,G,H,I,o,J,K,L int32
var c,p,q,N,O,r,P int32
d=0
e=1
if l1==d{c=e
goto a
}
if l2==0{c=e
goto a
}
s= *_i32(a,uint32(l0))
if s==0{goto d
}
t= *_i32(a,uint32(l0)+4)
if t==0{goto e
}
if l2!=1{goto f
}
g=d
n=e
g:G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(l0)+4)
I=base.I32_rem_u_s(g,H)
o=G+I
J=int32(*_u8(a,uint32(o)))
K=int32(*_u8(a,uint32(l1+g)))
L=J^K
*_u8(a,uint32(o))=uint8(L)
c=n
a:return c
c:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
Fn17929(m,9127656,p,8749776)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
r=0
Fn17930(m,36,q,r,r)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
return 0
d:p=425
q=786691
goto c
e:p=430
q=142
goto c
f:b=d
h:u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l0)+4)
w=base.I32_rem_u_s(b,v)
h=u+w
x=int32(*_u8(a,uint32(h)))
i=l1+b
y=int32(*_u8(a,uint32(i)))
z=x^y
*_u8(a,uint32(h))=uint8(z)
A= *_i32(a,uint32(l0))
j=1
B= *_i32(a,uint32(l0)+4)
C=base.I32_rem_u_s(b+j,B)
k=A+C
D=int32(*_u8(a,uint32(k)))
E=int32(*_u8(a,uint32(i+j)))
F=D^E
*_u8(a,uint32(k))=uint8(F)
f=b+2
if l2&-2!=f{b=f
goto h
}
l=1
if l2&1==0{c=l
goto a
}
g=f
n=l
goto g
b:return 0
}
func Fn19794(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{l:=m.M
var a,d,n,o,p,g,b,A,q,r,s,t,u,h,i,v int32
var j,c,e,w,x,y,f,z,k int32
_=A
if l4&32768!=0{goto d
}
s=l0
t=l1
e:if t==l3{u=s
goto b
}
return 0
b:if l3==0{goto f
}
h=u
i=l2
v=l3
g:j=0
c=int32(*(*uint8)(unsafe.Add(l,uint32(h))))
if c==j{k=j
goto c
}
e=int32(*(*uint8)(unsafe.Add(l,uint32(i))))
if e!=c{goto h
}
i:f=1
z=v-f
if z!=0{h=h+f
i=i+f
v=z
goto g
}
k=f
c:return k
d:if uint32(l1)<=uint32(l3){g=l0
b=l1
goto a
}
a=l0
d=l1
j:n=int32(*(*uint8)(unsafe.Add(l,uint32(a))))
if n==0{g=a
b=d
goto a
}
if base.B2i32(l4&16!=0)&base.B2i32(n==46)!=0{g=a
b=d
goto a
}
o=1
p=d-o
if uint32(l3)<uint32(p){a=a+o
d=p
goto j
}
u=l0+(l1-l3)
goto b
a:A=base.B2i32(l3==b)
if l3==b{goto k
}
q=l1
l:if l3==b{goto m
}
r=l0
n:s=r
t=q
goto e
k:q=l3
goto l
m:r=g
goto n
f:return 1
h:if uint32((e-65)&255)<26{goto o
}
w=e
p:x=255
if uint32((c-65)&x)<26{goto q
}
y=c
r:if w&x!=y{k=j
goto c
}
goto i
o:w=e|32
goto p
q:y=c|32
goto r
}
func Fn19830(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,n,o,d,p,q,r,e,s,f,t,u,v,g int32
var w,x,y,h,z,A,B,i,C,j,b int32
if l0!=0{goto c
}
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9124805,400,8413793)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
Fn17930(m,11,108,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
e:if c==0{goto f
}
f=Fn18571(m,c,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
switch f+2{case 0:goto g
case 1:goto h
case 2:goto i
case 3:j=f
goto j
default:}
k:j=0
j:b=j
b:return b
c:k= *_i32(a,uint32(l0)+44)
c=Fn20001(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c!=0{goto e
}
goto d
a:return 0
f:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9124805,409,8413734)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
e=0
Fn17930(m,11,786690,e,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=0
goto b
g:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9124805,422,8413734)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=0
Fn17930(m,11,117,i,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto k
h:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9124805,419,8413734)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=0
Fn17930(m,11,115,h,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=0
goto b
i:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9124805,416,8413734)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=0
Fn17930(m,11,116,g,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=0
goto b
}
func Fn19852(m*base.Module,l0 int32){a:=m.M
var q,r,s,g,h,b,t,i,d,e,u,v,w,c,f,j int32
var x,y,k,l,n,z,A,o,B,p,C,D,E,F,G,H int32
var I,J,K,L,N,O int32
_=x
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
m.G0=s-32
if l0==0{goto d
}
g= *_i32(a,uint32(l0)+76)
h=1
*_i32(a,uint32(l0)+76)=g-h
if h<g{goto d
}
b= *_i32(a,uint32(l0)+12)
if b==0{goto f
}
t= *_i32(a,uint32(b))
i=t
g:if 0<i{goto h
}
i:Fn19439(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+8)
Fn19451(m,D,12220)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn18789(m,4,l0,l0+68)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+16)
Fn19936(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+80)
Fn19031(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0)+4)
Fn18755(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn18829(m,l0,9120737,283)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d:O=m.G0
m.G0=O+32
return
e:base.Wasm_trap_unreachable()
for{}
f:i= -1
goto g
h:d=0
j:e=0
if b==e{c=e
goto b
}
if d<0{c=e
goto b
}
u= *_i32(a,uint32(b))
if u<=d{c=e
goto b
}
v= *_i32(a,uint32(b)+4)
w= *_i32(a,uint32(v+d<<2))
c=w
b:f= *_i32(a,uint32(c)+8)
if f==0{goto c
}
j= *_i32(a,uint32(f)+16)
if j!=0{goto k
}
l=f
l:n= *_i32(a,uint32(l)+8)
if n==0{goto c
}
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:Fn18829(m,c,9120737,43)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
o=d+1
if b==0{goto m
}
B= *_i32(a,uint32(b))
p=B
n:if o<p{d=o
goto j
}
goto i
k:x=m.T0[j].(func(*base.Module,int32)int32)(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k= *_i32(a,uint32(c)+8)
if k==0{goto c
}
l=k
goto l
a:return
m:p= -1
goto n
}
func Fn19950(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,x,y,z,A,B,d,C,D,E,k,l,F,e,n,f int32
var o,p,q,r,g,s,G,t,h,i,u,v,w,j,H,I int32
var b int32
c=0
if l0==c{b=c
goto a
}
if l2==0{b=c
goto a
}
if l1<=0{goto c
}
if l1&4096==0{goto c
}
x= *_i32(a,uint32(l0))
y=Fn19065(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A=Fn17031(m,l0+4,l2,-1,l1,y)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
return base.B2i32(A!=0)
a:return b
c:d=Fn37997(m,l2)
a=m.M
C= *_i32(a,uint32(l0)+4)
D=Fn17049(m,C,l2,d)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D==0{b=c
goto a
}
k=1
switch l1+2{case 0:goto e
case 1:b=k
goto a
default:}
I= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(I)+4)=l1
b=k
goto a
b:return 0
e:l=19
if l2==0{j=l
goto d
}
if d<0{goto f
}
e=d
g:if e<=0{j=l
goto d
}
n=0
f=l2
o=n
p=n
q=e+1
h:r=int32(*_i8(a,uint32(f)))
if r<0{goto i
}
g=o
j:s=r&255
if uint32(s)<=127{goto k
}
t=0
l:if t!=0{goto m
}
h=1
n:i=1
u=q-i
if uint32(i)<uint32(u){f=f+i
o=g
p=h
q=u
goto h
}
if h!=0{goto o
}
v=19
p:if g!=0{goto q
}
w=v
r:j=w
d:H= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(H)+4)=j
return 1
f:F=Fn37997(m,l2)
a=m.M
e=F
goto g
i:g=1
goto j
k:G=int32(*_u16(a,uint32(s<<1)+uint32(_consts[117])))
t=base.B2i32(2048&G!=0)
goto l
m:h=p
goto n
o:v=22
goto p
q:w=20
goto r
}
func Fn20580(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,d,b,h,i,j,k,l,n,o,p,q,e int32
var c,r,s,t,u int64
f=Fn20573(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
if f!=0{d=int32(*_u8(a,uint32(l0)+120))
b=l0+120
c=0
*_i64(a,uint32(b)+4)=c
*_i32(a,uint32(b))=16842784
*_i64(a,uint32(b)+12)=c
*_i64(a,uint32(b)+20)=c
*_i32(a,uint32(b)+28)=0
if d!=0{*_u8(a,uint32(b))=uint8(d)
}else{}
base.MemoryFill(m,l0+32,int32(0),int32(88))
r= *(*int64)(unsafe.Add(a,_consts[118]))
*_i64(a,uint32(l0)+24)=r
s= *(*int64)(unsafe.Add(a,_consts[119]))
*_i64(a,uint32(l0)+16)=s
t= *(*int64)(unsafe.Add(a,_consts[120]))
*_i64(a,uint32(l0)+8)=t
u= *(*int64)(unsafe.Add(a,_consts[121]))
*_i64(a,uint32(l0))=u
h=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(l0)+116)=h
i= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=i^1779033703
j= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0)+4)=j^ -1150833019
k= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+8)=k^1013904242
l= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+12)=l^ -1521486534
n= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+16)=n^1359893119
o= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l0)+20)=o^ -1694144372
p= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+24)=p^528734635
q= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+28)=q^1541459225
e=1
}else{e=0
}
return e
}
func Fn20777(m*base.Module,l0 int32){a:=m.M
var EN,b,aa,cS,cu,qt,cT,qu,cU,cV,qv,qw,qx,cW,qy,qz int32
var qA,ab,cX,cv,qB,cY,qC,EO,cZ,c0,qD,qE,qF,c1,qG,qH int32
var qI,ac,c2,cw,qJ,c3,qK,c4,c5,qL,qM,qN,c6,qO,qP,qQ int32
var qR,ad,c7,cx,qS,c8,c9,da,qT,qU,qV,db,qW,qX,qY,qZ int32
var ae,dc,cy,q0,dd,q1,de,df,q2,q3,dg,q4,q5,q6,q7,af int32
var dh,cz,q8,di,q9,dj,dk,ra,rb,rc,dl,rd,re,ag,dm,cA int32
var rf,dn,rg,do,dp,rh,ri,rj,dq,rk,rl,rm,dr,ah,cB,rn int32
var ds,ro,dt,du,rp,rq,rr,dv,rs,rt,ru,ai,dw,cC,rv,dx int32
var rw,dy,dz,rx,ry,rz,dA,rA,rB,rC,rD,aj,dB,cD,rE,dC int32
var rF,dD,dE,rG,rH,dF,rI,rJ,rK,dG,ak,dH,cE,rL,rM,dI int32
var dJ,rN,rO,rP,dK,rQ,rR,rS,al,dL,cF,rT,dM,rU,dN,dO int32
var rV,rW,rX,dP,rY,rZ,r0,am,dQ,cG,r1,dR,r2,dS,dT,r3 int32
var r4,r5,dU,r6,r7,r8,r9,an,dV,cH,sa,dW,sb,dX,dY,sc int32
var sd,dZ,se,sf,sg,d0,ao,d1,cI,sh,d2,si,d3,sj,sk,sl int32
var d4,sm,sn,so,ap,d5,cJ,sp,d6,sq,d7,d8,sr,ss,st,d9 int32
var su,sv,sw,aq,ea,cK,sx,eb,sy,ec,ed,sz,sA,sB,ee,sC int32
var sD,sE,ar,ef,cL,sF,eg,sG,eh,ei,sH,sI,sJ,ej,sK,sL int32
var sM,sN,as,ek,cM,sO,el,sP,em,en,sQ,sR,sS,eo,sT,sU int32
var at,ep,cN,sV,eq,sW,er,es,sX,sY,sZ,et,s0,s1,s2,s3 int32
var au,eu,cO,s4,ev,s5,ew,ex,s6,s7,s8,ey,s9,ta,tb,av int32
var ez,cP,eA,tc,eB,eC,td,te,tf,eD,tg,th,ti,cQ,aw,eE int32
var tj,eF,tk,eG,eH,tl,tm,tn,eI,to,tp,tq,ax,eJ,cR,tr int32
var eK,ts,eL,eM,tt,tu,tv,eN,tw,tx,ty int32
var tz,tA,EP,EQ,ER,ES,eO,tB,ET,EU,EV,EW,eP,c,ay,tC int64
var eQ,tD,EX,EY,EZ,E0,eR,az,tE,tF,eS,E1,E2,E3,E4,eT int64
var E5,E6,E7,E8,eU,aA,eV,B,aB,tG,eW,aC,tH,eX,E9,Fa int64
var Fb,Fc,tI,eY,Fd,tJ,eZ,Fe,tK,e0,tL,e1,tM,e2,Ff,Fg int64
var Fh,tN,e3,Fi,tO,e4,Fj,tP,e5,tQ,e6,tR,e7,Fk,Fl,Fm int64
var tS,e8,Fn,tT,e9,Fo,tU,fa,tV,fb,tW,fc,Fp,Fq,Fr,tX int64
var fd,Fs,tY,fe,Ft,tZ,ff,t0,fg,t1,fh,t2,t3,Fu,Fv,Fw int64
var Fx,fi,t4,Fy,Fz,FA,FB,fj,d,aD,t5,fk,t6,FC,FD,FE int64
var FF,fl,aE,t7,t8,fm,FG,FH,FI,FJ,fn,FK,FL,FM,FN,fo int64
var aF,fp,C,aG,t9,fq,aH,ua,fr,FO,FP,FQ,FR,ub,fs,FS int64
var uc,ft,FT,ud,fu,ue,fv,uf,fw,FU,FV,FW,ug,fx,FX,uh int64
var fy,FY,ui,fz,uj,fA,uk,fB,FZ,F0,F1,ul,fC,F2,um,fD int64
var F3,un,fE,uo,fF,up,fG,F4,F5,F6,uq,fH,F7,ur,fI,F8 int64
var us,fJ,ut,fK,uu,fL,uv,uw,F9,Ga,Gb,Gc,fM,ux,Gd,Ge int64
var Gf,Gg,fN,e,aI,uy,fO,uz,Gh,Gi,Gj,Gk,fP,aJ,uA,uB int64
var fQ,Gl,Gm,Gn,Go,fR,Gp,Gq,Gr,Gs,fS,aK,fT,D,aL,uC int64
var fU,aM,uD,fV,Gt,Gu,Gv,Gw,uE,fW,Gx,uF,fX,Gy,uG,fY int64
var uH,fZ,uI,f0,Gz,GA,GB,uJ,f1,GC,uK,f2,GD,uL,f3,uM int64
var f4,uN,f5,GE,GF,GG,uO,f6,GH,uP,f7,GI,uQ,f8,uR,f9 int64
var uS,ga,GJ,GK,GL,uT,gb,GM,uU,gc,GN,uV,gd,uW,ge,uX int64
var gf,uY,uZ,GO,GP,GQ,GR,gg,u0,GS,GT,GU,GV,gh,f,aN int64
var u1,gi,u2,GW,GX,GY,GZ,gj,aO,u3,u4,gk,G1,G2,G3,G4 int64
var gl,G5,G6,G7,G8,gm,aP,gn,E,aQ,u5,gp,aR,u6,gq,G9 int64
var Ha,Hb,Hc,u7,gr,Hd,u8,gs,He,u9,gt,va,gu,vb,gv,Hf int64
var Hg,Hh,vc,gw,Hi,vd,gx,Hj,ve,gy,vf,gz,vg,gA,Hk,Hl int64
var Hm,vh,gB,Hn,vi,gC,Ho,vj,gD,vk,gE,vl,gF,Hp,Hq,Hr int64
var vm,gG,Hs,vn,gH,Ht,vo,gI,vp,gJ,vq,gK,vr,vs,Hu,Hv int64
var Hw,Hx,gL,vt,Hy,Hz,HA,HB,gM,g,aS,vu,gN,vv,HC,HD int64
var HE,HF,gO,aT,vw,vx,gP,HG,HH,HI,HJ,gQ,HK,HL,HM,HN int64
var gR,aU,gS,F,aV,vy,gT,aW,vz,gU,HO,HP,HQ,HR,vA,gV int64
var HS,vB,gW,HT,vC,gX,vD,gY,vE,gZ,HU,HV,HW,vF,g0,HX int64
var vG,g1,HY,vH,g2,vI,g3,vJ,g4,HZ,H0,H1,vK,g5,H2,vL int64
var g6,H3,vM,g7,vN,g8,vO,g9,H4,H5,H6,vP,ha,H7,vQ,hb int64
var H8,vR,hc,vS,hd,vT,he,vU,vV,H9,Ia,Ib,Ic,hf,vW,Id int64
var Ie,If,Ig,hg,h,aX,vX,hh,vY,Ih,Ii,Ij,Ik,hi,aY,vZ int64
var v0,hj,Il,Im,In,Io,hk,Ip,Iq,Ir,Is,hl,aZ,hm,G,a0 int64
var v1,hn,a1,v2,ho,It,Iu,Iv,Iw,v3,hp,Ix,v4,hq,Iy,v5 int64
var hr,v6,hs,v7,ht,Iz,IA,IB,v8,hu,IC,v9,hv,ID,wa,hw int64
var wb,hx,wc,hy,IE,IF,IG,wd,hz,IH,we,hA,II,wf,hB,wg int64
var hC,wh,hD,IJ,IK,IL,wi,hE,IM,wj,hF,IN,wk,hG,wl,hH int64
var wm,hI,wn,wo,IO,IP,IQ,IR,hJ,wp,IS,IT,IU,IV,hK,i int64
var a2,wq,hL,wr,IW,IX,IY,IZ,hM,a3,ws,wt,hN,I0,I1,I2 int64
var I3,hO,I4,I5,I6,I7,hP,a4,hQ,H,a5,wu,hR,a6,wv,hS int64
var I8,I9,Ja,Jb,ww,hT,Jc,wx,hU,Jd,wy,hV,wz,hW,wA,hX int64
var Je,Jf,Jg,wB,hY,Jh,wC,hZ,Ji,wD,h0,wE,h1,wF,h2,Jj int64
var Jk,Jl,wG,h3,Jm,wH,h4,Jn,wI,h5,wJ,h6,wK,h7,Jo,Jp int64
var Jq,wL,h8,Jr,wM,h9,Js,wN,ia,wO,ib,wP,ic,wQ,wR,Jt int64
var Ju,Jv,Jw,id,wS,Jx,Jy,Jz,JA,ie,j,a7,wT,ig,wU,JB int64
var JC,JD,JE,ih,a8,wV,wW,ii,JF,JG,JH,JI,ij,JJ,JK,JL int64
var JM,ik,a9,il,I,ba,wX,im,bb,wY,in,JN,JO,JP,JQ,wZ int64
var io,JR,w0,ip,JS,w1,iq,w2,ir,w3,is,JT,JU,JV,w4,it int64
var JW,w5,iu,JX,w6,iv,w7,iw,w8,ix,JY,JZ,J0,w9,iy,J1 int64
var xa,iz,J2,xb,iA,xc,iB,xd,iC,J3,J4,J5,xe,iD,J6,xf int64
var iE,J7,xg,iF,xh,iG,xi,iH,xj,xk,J8,J9,Ka,Kb,iI,xl int64
var Kc,Kd,Ke,Kf,iJ,k,bc,xm,iK,xn,Kg,Kh,Ki,Kj,iL,bd int64
var xo,xp,iM,Kk,Kl,Km,Kn,iN,Ko,Kp,Kq,Kr,iO,be,iP,J int64
var bf,xq,iQ,bg,xr,iR,Ks,Kt,Ku,Kv,xs,iS,Kw,xt,iT,Kx int64
var xu,iU,xv,iV,xw,iW,Ky,Kz,KA,xx,iX,KB,xy,iY,KC,xz int64
var iZ,xA,i0,xB,i1,KD,KE,KF,xC,i2,KG,xD,i3,KH,xE,i4 int64
var xF,i5,xG,i6,KI,KJ,KK,xH,i7,KL,xI,i8,KM,xJ,i9,xK int64
var ja,xL,jb,xM,xN,KN,KO,KP,KQ,jc,xO,KR,KS,KT,KU,jd int64
var l,bh,xP,je,xQ,KV,KW,KX,KY,jf,bi,xR,xS,jg,KZ,K0 int64
var K1,K2,jh,K3,K4,K5,K6,ji,bj,jj,K,bk,xT,jk,bl,xU int64
var jl,K7,K8,K9,La,xV,jm,Lb,xW,jn,Lc,xX,jo,xY,jp,xZ int64
var jq,Ld,Le,Lf,x0,jr,Lg,x1,js,Lh,x2,jt,x3,ju,x4,jv int64
var Li,Lj,Lk,x5,jw,Ll,x6,jx,Lm,x7,jy,x8,jz,x9,jA,Ln int64
var Lo,Lp,ya,jB,Lq,yb,jC,Lr,yc,jD,yd,jE,ye,jF,yf,yg int64
var Ls,Lt,Lu,Lv,jG,yh,Lw,Lx,Ly,Lz,jH,n,bm,yi,jI,yj int64
var LA,LB,LC,LD,jJ,bn,yk,yl,jK,LE,LF,LG,LH,jL,LI,LJ int64
var LK,LL,jM,bo,jN,L,bp,ym,jO,bq,yn,jP,LM,LN,LO,LP int64
var yo,jQ,LQ,yp,jR,LR,yq,jS,yr,jT,ys,jU,LS,LT,LU,yt int64
var jV,LV,yu,jW,LW,yv,jX,yw,jY,yx,jZ,LX,LY,LZ,yy,j0 int64
var L0,yz,j1,L1,yA,j2,yB,j3,yC,j4,L2,L3,L4,yD,j5,L5 int64
var yE,j6,L6,yF,j7,yG,j8,yH,j9,yI,yJ,L7,L8,L9,Ma,ka int64
var yK,Mb,Mc,Md,Me,kb,o,br,yL,kc,yM,Mf,Mg,Mh,Mi,kd int64
var bs,yN,yO,ke,Mj,Mk,Ml,Mm,kf,Mn,Mo,Mp,Mq,kg,bt,kh int64
var N,bu,yP,ki,bv,yQ,kj,Mr,Ms,Mt,Mu,yR,kk,Mv,yS,kl int64
var Mw,yT,km,yU,kn,yV,ko,Mx,My,Mz,yW,kp,MA,yX,kq,MB int64
var yY,kr,yZ,ks,y0,kt,MC,MD,ME,y1,ku,MF,y2,kv,MG,y3 int64
var kw,y4,kx,y5,ky,MH,MI,MJ,y6,kz,MK,y7,kA,ML,y8,kB int64
var y9,kC,za,kD,zb,zc,MM,MN,MO,MP,kE,zd,MQ,MR,MS,MT int64
var kF,p,bw,ze,kG,zf,MU,MV,MW,MX,kH,bx,zg,zh,kI,MY int64
var MZ,M0,M1,kJ,M2,M3,M4,M5,kK,by,kL,O,bz,zi,kM,bA int64
var zj,kN,M6,M7,M8,M9,zk,kO,Na,zl,kP,Nb,zm,kQ,zn,kR int64
var zo,kS,Nc,Nd,Ne,zp,kT,Nf,zq,kU,Ng,zr,kV,zs,kW,zt int64
var kX,Nh,Ni,Nj,zu,kY,Nk,zv,kZ,Nl,zw,k0,zx,k1,zy,k2 int64
var Nm,Nn,No,zz,k3,Np,zA,k4,Nq,zB,k5,zC,k6,zD,k7,zE int64
var zF,Nr,Ns,Nt,Nu,k8,zG,Nv,Nw,Nx,Ny,k9,q,bB,zH,la int64
var zI,Nz,NA,NB,NC,lb,bC,zJ,zK,lc,ND,NE,NF,NG,ld,NH int64
var NI,NJ,NK,le,bD,lf,P,bE,zL,lg,bF,zM,lh,NL,NM,NN int64
var NO,zN,li,NP,zO,lj,NQ,zP,lk,zQ,ll,zR,lm,NR,NS,NT int64
var zS,ln,NU,zT,lo,NV,zU,lp,zV,lq,zW,lr,NW,NX,NY,zX int64
var ls,NZ,zY,lt,N0,zZ,lu,z0,lv,z1,lw,N1,N2,N3,z2,lx int64
var N4,z3,ly,N5,z4,lz,z5,lA,z6,lB,z7,z8,N6,N7,N8,N9 int64
var lC,z9,Oa,Ob,Oc,Od,lD,r,bG,Aa,lE,Ab,Oe,Of,Og,Oh int64
var lF,bH,Ac,Ad,lG,Oi,Oj,Ok,Ol,lH,Om,On,Oo,Op,lI,bI int64
var lJ,Q,bJ,Ae,lK,bK,Af,lL,Oq,Or,Os,Ot,Ag,lM,Ou,Ah int64
var lN,Ov,Ai,lO,Aj,lP,Ak,lQ,Ow,Ox,Oy,Al,lR,Oz,Am,lS int64
var OA,An,lT,Ao,lU,Ap,lV,OB,OC,OD,Aq,lW,OE,Ar,lX,OF int64
var As,lY,At,lZ,Au,l1,OG,OH,OI,Av,l2,OJ,Aw,l3,OK,Ax int64
var l4,Ay,l5,Az,l6,AA,AB,OL,OM,ON,OO,l7,AC,OP,OQ,OR int64
var OS,l8,s,bL,AD,l9,AE,OT,OU,OV,OW,ma,bM,AF,AG,mb int64
var OX,OY,OZ,O0,mc,O1,O2,O3,O4,md,bN,me,R,bO,AH,mf int64
var bP,AI,mg,O5,O6,O7,O8,AJ,mh,O9,AK,mi,Pa,AL,mj,AM int64
var mk,AN,ml,Pb,Pc,Pd,AO,mm,Pe,AP,mn,Pf,AQ,mo,AR,mp int64
var AS,mq,Pg,Ph,Pi,AT,mr,Pj,AU,ms,Pk,AV,mt,AW,mu,AX int64
var mv,Pl,Pm,Pn,AY,mw,Po,AZ,mx,Pp,A0,my,A1,mz,A2,mA int64
var A3,A4,Pq,Pr,Ps,Pt,mB,A5,Pu,Pv,Pw,Px,mC,t,bQ,A6 int64
var mD,A7,Py,Pz,PA,PB,mE,bR,A8,A9,mF,PC,PD,PE,PF,mG int64
var PG,PH,PI,PJ,mH,bS,mI,S,bT,Ba,mJ,bU,Bb,mK,PK,PL int64
var PM,PN,Bc,mL,PO,Bd,mM,PP,Be,mN,Bf,mO,Bg,mP,PQ,PR int64
var PS,Bh,mQ,PT,Bi,mR,PU,Bj,mS,Bk,mT,Bl,mU,PV,PW,PX int64
var Bm,mV,PY,Bn,mW,PZ,Bo,mX,Bp,mY,Bq,mZ,P0,P1,P2,Br int64
var m0,P3,Bs,m1,P4,Bt,m2,Bu,m3,Bv,m4,Bw,Bx,P5,P6,P7 int64
var P8,m5,By,P9,Qa,Qb,Qc,m6,u,bV,Bz,m7,BA,Qd,Qe,Qf int64
var Qg,m8,bW,BB,BC,m9,Qh,Qi,Qj,Qk,na,Ql,Qm,Qn,Qo,nb int64
var bX,nc,T,bY,BD,nd,bZ,BE,ne,Qp,Qq,Qr,Qs,BF,nf,Qt int64
var BG,ng,Qu,BH,nh,BI,ni,BJ,nj,Qv,Qw,Qx,BK,nk,Qy,BL int64
var nl,Qz,BM,nm,BN,nn,BO,no,QA,QB,QC,BP,np,QD,BQ,nq int64
var QE,BR,nr,BS,ns,BT,nt,QF,QG,QH,BU,nu,QI,BV,nv,QJ int64
var BW,nw,BX,nx,BY,ny,BZ,B0,QK,QL,QM,QN,nz,B1,QO,QP int64
var QQ,QR,nA,v,b0,B2,nB,B3,QS,QT,QU,QV,nC,b1,B4,B5 int64
var nD,QW,QX,QY,QZ,nE,Q0,Q1,Q2,Q3,nF,b2,nG,U,b3,B6 int64
var nH,b4,B7,nI,Q4,Q5,Q6,Q7,B8,nJ,Q8,B9,nK,Q9,Ca,nL int64
var Cb,nM,Cc,nN,Ra,Rb,Rc,Cd,nO,Rd,Ce,nP,Re,Cf,nQ,Cg int64
var nR,Ch,nS,Rf,Rg,Rh,Ci,nT,Ri,Cj,nU,Rj,Ck,nV,Cl,nW int64
var Cm,nX,Rk,Rl,Rm,Cn,nY,Rn,Co,nZ,Ro,Cp,n0,Cq,n1,Cr int64
var n2,Cs,Ct,Rp,Rq,Rr,Rs,n3,Cu,Rt,Ru,Rv,Rw,n4,w,b5 int64
var Cv,n5,Cw,Rx,Ry,Rz,RA,n6,b6,Cx,Cy,n7,RB,RC,RD,RE int64
var n8,RF,RG,RH,RI,n9,b7,oa,V,b8,Cz,ob,b9,CA,oc,RJ int64
var RK,RL,RM,CB,od,RN,CC,oe,RO,CD,of,CE,og,CF,oh,RP int64
var RQ,RR,CG,oi,RS,CH,oj,RT,CI,ok,CJ,ol,CK,om,RU,RV int64
var RW,CL,on,RX,CM,oo,RY,CN,op,CO,oq,CP,or,RZ,R0,R1 int64
var CQ,os,R2,CR,ot,R3,CS,ou,CT,ov,CU,ow,CV,CW,R4,R5 int64
var R6,R7,ox,CX,R8,R9,Sa,Sb,oy,x,ca,CY,oz,CZ,Sc,Sd int64
var Se,Sf,oA,cb,C0,C1,oB,Sg,Sh,Si,Sj,oC,Sk,Sl,Sm,Sn int64
var oD,cc,oE,W,cd,C2,oF,ce,C3,oG,So,Sp,Sq,Sr,C4,oH int64
var Ss,C5,oI,St,C6,oJ,C7,oK,C8,oL,Su,Sv,Sw,C9,oM,Sx int64
var Da,oN,Sy,Db,oO,Dc,oP,Dd,oQ,Sz,SA,SB,De,oR,SC,Df int64
var oS,SD,Dg,oT,Dh,oU,Di,oV,SE,SF,SG,Dj,oW,SH,Dk,oX int64
var SI,Dl,oY,Dm,oZ,Dn,o0,Do,Dp,SJ,SK,SL,SM,o1,Dq,SN int64
var SO,SP,SQ,o2,y,cf,Dr,o3,Ds,SR,SS,ST,SU,o4,cg,Dt int64
var Du,o5,SV,SW,SX,SY,o6,SZ,S0,S1,S2,o7,ch,o8,X,ci int64
var Dv,o9,cj,Dw,pa,S3,S4,S5,S6,Dx,pb,S7,Dy,pc,S8,Dz int64
var pd,DA,pe,DB,pf,S9,Ta,Tb,DC,pg,Tc,DD,ph,Td,DE,pi int64
var DF,pj,DG,pk,Te,Tf,Tg,DH,pl,Th,DI,pm,Ti,DJ,pn,DK int64
var po,DL,pp,Tj,Tk,Tl,DM,pq,Tm,DN,pr,Tn,DO,ps,DP,pt int64
var DQ,pu,DR,DS,To,Tp,Tq,Tr,pv,DT,Ts,Tt,Tu,Tv,pw,z int64
var ck,DU,px,DV,Tw,Tx,Ty,Tz,py,cl,DW,DX,pz,TA,TB,TC int64
var TD,pA,TE,TF,TG,TH,pB,cm,pC,Y,cn,DY,pD,co,DZ,pE int64
var TI,TJ,TK,TL,D0,pF,TM,D1,pG,TN,D2,pH,D3,pI,D4,pJ int64
var TO,TP,TQ,D5,pK,TR,D6,pL,TS,D7,pM,D8,pN,D9,pO,TT int64
var TU,TV,Ea,pP,TW,Eb,pQ,TX,Ec,pR,Ed,pS,Ee,pT,TY,TZ int64
var T0,Ef,pU,T1,Eg,pV,T2,Eh,pW,Ei,pX,Ej,pY,Ek,El,T3 int64
var T4,T5,T6,pZ,Em,T7,T8,T9,Ua,p0,A,cp,En,p1,Eo,Ub int64
var Uc,Ud,Ue,p2,cq,Ep,Eq,p3,Uf,Ug,Uh,Ui,p4,Uj,Uk,Ul int64
var Um,p5,cr,p6,Z,cs,Er,p7,ct,Es,p8,Un,Uo,Up,Uq,Et int64
var p9,Ur,Eu,qa,Us,Ev,qb,Ew,qc,Ex,qd,Ut,Uu,Uv,Ey,qe int64
var Uw,Ez,qf,Ux,EA,qg,EB,qh,EC,qi,Uy,Uz,UA,ED,qj,UB int64
var EE,qk,UC,EF,ql,EG,qm,EH,qn,UD,UE,UF,EI,qo,UG,EJ int64
var qp,UH,EK,qq,EL,qr,EM,qs int64
EN=m.G0
b=EN-208
m.G0=b
tz= *_i64(a,uint32(l0)+192)
tA= *_i64(a,uint32(l0)+144)
EP= *_i64(a,uint32(l0)+184)
EQ= *_i64(a,uint32(l0)+104)
ER= *_i64(a,uint32(l0)+64)
ES= *_i64(a,uint32(l0)+24)
eO=tA^(EP^(EQ^(ER^ES)))
tB= *_i64(a,uint32(l0))
ET= *_i64(a,uint32(l0)+160)
EU= *_i64(a,uint32(l0)+120)
EV= *_i64(a,uint32(l0)+40)
EW= *_i64(a,uint32(l0)+80)
eP=tB^(ET^(EU^(EV^EW)))
c=32
aa=1
ay=eO^(eP<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(eP)>>(uint(c)%64))),aa)))
tC=tz^ay
cS=7
eQ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tC)>>(uint(c)%64))),cS))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tC),cS))
tD= *_i64(a,uint32(l0)+96)
EX= *_i64(a,uint32(l0)+176)
EY= *_i64(a,uint32(l0)+136)
EZ= *_i64(a,uint32(l0)+56)
E0= *_i64(a,uint32(l0)+16)
eR=tD^(EX^(EY^(EZ^E0)))
az=eR<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(eR)>>(uint(c)%64))),aa))^eP
tE= *_i64(a,uint32(l0)+48)
tF=az^tE
cu=22
eS=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tF)>>(uint(c)%64))),cu))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tF),cu))
E1= *_i64(a,uint32(l0)+152)
E2= *_i64(a,uint32(l0)+112)
E3= *_i64(a,uint32(l0)+72)
E4= *_i64(a,uint32(l0)+32)
eT=E1^(E2^(E3^E4))^tz
E5= *_i64(a,uint32(l0)+168)
E6= *_i64(a,uint32(l0)+128)
E7= *_i64(a,uint32(l0)+8)
E8= *_i64(a,uint32(l0)+88)
eU=E5^(E6^(E7^E8))^tE
aA=eT^(eU<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(eU)>>(uint(c)%64))),aa)))
eV=aA^tB
B= -1
*_i64(a,uint32(b)+32)=eQ^eS&(eV^B)
aB=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(eO)>>(uint(c)%64))),aa))|eO<<(uint(c)%64)^eU
tG=tD^aB
qt=21
eW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tG),qt))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tG)>>(uint(c)%64))),cu))
aC=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(eT)>>(uint(c)%64))),aa))|eT<<(uint(c)%64)^eR
tH=tA^aC
cT=10
eX=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tH),cT))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tH)>>(uint(c)%64))),int32(11)))
*_i64(a,uint32(b)+16)=eW^eQ&(eX^B)
*_i64(a,uint32(b)+8)=eX&(eW^B)^eS
*_i64(a,uint32(b)+24)=eX^eV&(eQ^B)
qu=3
E9= *(*int64)(unsafe.Add(a,_consts[122]))
*_i64(a,uint32(b))=E9^eW&(eS^B)^eV
Fa= *_i64(a,uint32(l0)+72)
Fb= *_i64(a,uint32(l0)+80)
Fc= *_i64(a,uint32(l0)+128)
tI=Fc^az
eY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tI),cu))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tI)>>(uint(c)%64))),int32(23)))
Fd= *_i64(a,uint32(l0)+24)
tJ=Fd^aC
cU=14
eZ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tJ)>>(uint(c)%64))),cU))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tJ),cU))
Fe= *_i64(a,uint32(l0)+176)
tK=Fe^aB
cV=31
e0=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tK),int32(30)))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tK)>>(uint(c)%64))),cV))
*_i64(a,uint32(b)+64)=eY^eZ&(e0^B)
tL=Fb^aA
e1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tL),aa))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tL)>>(uint(c)%64))),int32(2)))
*_i64(a,uint32(b)+56)=e1^e0&(eY^B)
tM=Fa^ay
e2=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tM)>>(uint(c)%64))),cT))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tM),cT))
*_i64(a,uint32(b)+48)=eY&(e1^B)^e2
*_i64(a,uint32(b)+72)=e0^e2&(eZ^B)
*_i64(a,uint32(b)+40)=e1&(e2^B)^eZ
Ff= *_i64(a,uint32(l0)+152)
Fg= *_i64(a,uint32(l0)+104)
Fh= *_i64(a,uint32(l0)+160)
tN=Fh^aA
qv=9
e3=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tN)>>(uint(c)%64))),qv))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tN),qv))
Fi= *_i64(a,uint32(l0)+56)
tO=Fi^aB
e4=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tO)>>(uint(c)%64))),qu))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tO),qu))
Fj= *_i64(a,uint32(l0)+8)
tP=Fj^az
e5=tP<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tP)>>(uint(c)%64))),aa))
*_i64(a,uint32(b)+112)=e3^e4&(e5^B)
tQ=Ff^ay
qw=4
e6=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tQ)>>(uint(c)%64))),qw))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tQ),qw))
tR=Fg^aC
qx=13
e7=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tR),int32(12)))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tR)>>(uint(c)%64))),qx))
*_i64(a,uint32(b)+88)=e6&(e7^B)^e4
*_i64(a,uint32(b)+104)=e5&(e3^B)^e6
*_i64(a,uint32(b)+96)=e3&(e6^B)^e7
*_i64(a,uint32(b)+80)=e7&(e4^B)^e5
Fk= *_i64(a,uint32(l0)+88)
Fl= *_i64(a,uint32(l0)+136)
Fm= *_i64(a,uint32(l0)+184)
tS=Fm^aC
cW=28
e8=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tS)>>(uint(c)%64))),cW))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tS),cW))
Fn= *_i64(a,uint32(l0)+40)
tT=Fn^aA
qy=18
e9=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tT)>>(uint(c)%64))),qy))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tT),qy))
Fo= *_i64(a,uint32(l0)+32)
tU=Fo^ay
fa=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tU),qx))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tU)>>(uint(c)%64))),cU))
*_i64(a,uint32(b)+152)=e8^e9&(fa^B)
tV=Fk^az
qz=5
fb=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tV)>>(uint(c)%64))),qz))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tV),qz))
tW=Fl^aB
fc=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tW),cS))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tW)>>(uint(c)%64))),int32(8)))
*_i64(a,uint32(b)+136)=fb^e8&(fc^B)
*_i64(a,uint32(b)+144)=fa&(e8^B)^fc
*_i64(a,uint32(b)+128)=fc&(fb^B)^e9
*_i64(a,uint32(b)+120)=fb&(e9^B)^fa
Fp= *_i64(a,uint32(l0)+16)
Fq= *_i64(a,uint32(l0)+64)
Fr= *_i64(a,uint32(l0)+112)
tX=Fr^ay
qA=20
fd=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tX),int32(19)))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tX)>>(uint(c)%64))),qA))
Fs= *_i64(a,uint32(l0)+168)
tY=Fs^az
fe=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tY)>>(uint(c)%64))),aa))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tY),aa))
Ft= *_i64(a,uint32(l0)+120)
tZ=Ft^aA
ff=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tZ),qA))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tZ)>>(uint(c)%64))),qt))
*_i64(a,uint32(b)+176)=fd^fe&(ff^B)
t0=Fq^aC
fg=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(t0),int32(27)))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(t0)>>(uint(c)%64))),cW))
*_i64(a,uint32(b)+168)=fg^ff&(fd^B)
t1=Fp^aB
fh=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(t1)>>(uint(c)%64))),cV))<<(uint(c)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(t1),cV))
*_i64(a,uint32(b)+160)=fd&(fg^B)^fh
*_i64(a,uint32(b)+192)=fe^fg&(fh^B)
*_i64(a,uint32(b)+184)=fh&(fe^B)^ff
ab=1
t2= *_i64(a,uint32(b)+192)
t3= *_i64(a,uint32(b)+144)
Fu= *_i64(a,uint32(b)+184)
Fv= *_i64(a,uint32(b)+104)
Fw= *_i64(a,uint32(b)+64)
Fx= *_i64(a,uint32(b)+24)
fi=t3^(Fu^(Fv^(Fw^Fx)))
t4= *_i64(a,uint32(b))
Fy= *_i64(a,uint32(b)+160)
Fz= *_i64(a,uint32(b)+120)
FA= *_i64(a,uint32(b)+40)
FB= *_i64(a,uint32(b)+80)
fj=t4^(Fy^(Fz^(FA^FB)))
d=32
aD=fi^(fj<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fj)>>(uint(d)%64))),ab)))
t5=t2^aD
cX=7
fk=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(t5)>>(uint(d)%64))),cX))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(t5),cX))
t6= *_i64(a,uint32(b)+96)
FC= *_i64(a,uint32(b)+176)
FD= *_i64(a,uint32(b)+136)
FE= *_i64(a,uint32(b)+56)
FF= *_i64(a,uint32(b)+16)
fl=t6^(FC^(FD^(FE^FF)))
aE=fl<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fl)>>(uint(d)%64))),ab))^fj
t7= *_i64(a,uint32(b)+48)
t8=aE^t7
cv=22
fm=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(t8)>>(uint(d)%64))),cv))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(t8),cv))
FG= *_i64(a,uint32(b)+152)
FH= *_i64(a,uint32(b)+112)
FI= *_i64(a,uint32(b)+72)
FJ= *_i64(a,uint32(b)+32)
fn=FG^(FH^(FI^FJ))^t2
FK= *_i64(a,uint32(b)+168)
FL= *_i64(a,uint32(b)+128)
FM= *_i64(a,uint32(b)+8)
FN= *_i64(a,uint32(b)+88)
fo=FK^(FL^(FM^FN))^t7
aF=fn^(fo<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fo)>>(uint(d)%64))),ab)))
fp=aF^t4
C= -1
*_i64(a,uint32(l0)+32)=fk^fm&(fp^C)
aG=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fi)>>(uint(d)%64))),ab))|fi<<(uint(d)%64)^fo
t9=t6^aG
qB=21
fq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(t9),qB))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(t9)>>(uint(d)%64))),cv))
aH=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fn)>>(uint(d)%64))),ab))|fn<<(uint(d)%64)^fl
ua=t3^aH
cY=10
fr=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ua),cY))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ua)>>(uint(d)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=fq^fk&(fr^C)
*_i64(a,uint32(l0)+8)=fr&(fq^C)^fm
*_i64(a,uint32(l0)+24)=fr^fp&(fk^C)
qC=3
EO=8
FO= *(*int64)(unsafe.Add(a,_consts[123]))
*_i64(a,uint32(l0))=FO^fq&(fm^C)^fp
FP= *_i64(a,uint32(b)+72)
FQ= *_i64(a,uint32(b)+80)
FR= *_i64(a,uint32(b)+128)
ub=FR^aE
fs=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ub),cv))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ub)>>(uint(d)%64))),int32(23)))
FS= *_i64(a,uint32(b)+24)
uc=FS^aH
cZ=14
ft=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uc)>>(uint(d)%64))),cZ))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uc),cZ))
FT= *_i64(a,uint32(b)+176)
ud=FT^aG
c0=31
fu=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ud),int32(30)))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ud)>>(uint(d)%64))),c0))
*_i64(a,uint32(l0)+64)=fs^ft&(fu^C)
ue=FQ^aF
fv=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ue),ab))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ue)>>(uint(d)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=fv^fu&(fs^C)
uf=FP^aD
fw=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uf)>>(uint(d)%64))),cY))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uf),cY))
*_i64(a,uint32(l0)+48)=fs&(fv^C)^fw
*_i64(a,uint32(l0)+72)=fu^fw&(ft^C)
*_i64(a,uint32(l0)+40)=fv&(fw^C)^ft
FU= *_i64(a,uint32(b)+152)
FV= *_i64(a,uint32(b)+104)
FW= *_i64(a,uint32(b)+160)
ug=FW^aF
qD=9
fx=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ug)>>(uint(d)%64))),qD))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ug),qD))
FX= *_i64(a,uint32(b)+56)
uh=FX^aG
fy=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uh)>>(uint(d)%64))),qC))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uh),qC))
FY= *_i64(a,uint32(b)+8)
ui=FY^aE
fz=ui<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ui)>>(uint(d)%64))),ab))
*_i64(a,uint32(l0)+112)=fx^fy&(fz^C)
uj=FU^aD
qE=4
fA=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uj)>>(uint(d)%64))),qE))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uj),qE))
uk=FV^aH
qF=13
fB=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uk),int32(12)))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uk)>>(uint(d)%64))),qF))
*_i64(a,uint32(l0)+88)=fA&(fB^C)^fy
*_i64(a,uint32(l0)+104)=fz&(fx^C)^fA
*_i64(a,uint32(l0)+96)=fx&(fA^C)^fB
*_i64(a,uint32(l0)+80)=fB&(fy^C)^fz
FZ= *_i64(a,uint32(b)+88)
F0= *_i64(a,uint32(b)+136)
F1= *_i64(a,uint32(b)+184)
ul=F1^aH
c1=28
fC=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ul)>>(uint(d)%64))),c1))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ul),c1))
F2= *_i64(a,uint32(b)+40)
um=F2^aF
qG=18
fD=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(um)>>(uint(d)%64))),qG))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(um),qG))
F3= *_i64(a,uint32(b)+32)
un=F3^aD
fE=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(un),qF))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(un)>>(uint(d)%64))),cZ))
*_i64(a,uint32(l0)+152)=fC^fD&(fE^C)
uo=FZ^aE
qH=5
fF=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uo)>>(uint(d)%64))),qH))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uo),qH))
up=F0^aG
fG=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(up),cX))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(up)>>(uint(d)%64))),EO))
*_i64(a,uint32(l0)+136)=fF^fC&(fG^C)
*_i64(a,uint32(l0)+144)=fE&(fC^C)^fG
*_i64(a,uint32(l0)+128)=fG&(fF^C)^fD
*_i64(a,uint32(l0)+120)=fF&(fD^C)^fE
F4= *_i64(a,uint32(b)+16)
F5= *_i64(a,uint32(b)+64)
F6= *_i64(a,uint32(b)+112)
uq=F6^aD
qI=20
fH=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uq),int32(19)))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uq)>>(uint(d)%64))),qI))
F7= *_i64(a,uint32(b)+168)
ur=F7^aE
fI=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ur)>>(uint(d)%64))),ab))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ur),ab))
F8= *_i64(a,uint32(b)+120)
us=F8^aF
fJ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(us),qI))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(us)>>(uint(d)%64))),qB))
*_i64(a,uint32(l0)+176)=fH^fI&(fJ^C)
ut=F5^aH
fK=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ut),int32(27)))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ut)>>(uint(d)%64))),c1))
*_i64(a,uint32(l0)+168)=fK^fJ&(fH^C)
uu=F4^aG
fL=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uu)>>(uint(d)%64))),c0))<<(uint(d)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uu),c0))
*_i64(a,uint32(l0)+160)=fH&(fK^C)^fL
*_i64(a,uint32(l0)+192)=fI^fK&(fL^C)
*_i64(a,uint32(l0)+184)=fL&(fI^C)^fJ
uv= *_i64(a,uint32(l0)+192)
uw= *_i64(a,uint32(l0)+144)
F9= *_i64(a,uint32(l0)+184)
Ga= *_i64(a,uint32(l0)+104)
Gb= *_i64(a,uint32(l0)+64)
Gc= *_i64(a,uint32(l0)+24)
fM=uw^(F9^(Ga^(Gb^Gc)))
ux= *_i64(a,uint32(l0))
Gd= *_i64(a,uint32(l0)+160)
Ge= *_i64(a,uint32(l0)+120)
Gf= *_i64(a,uint32(l0)+40)
Gg= *_i64(a,uint32(l0)+80)
fN=ux^(Gd^(Ge^(Gf^Gg)))
e=32
ac=1
aI=fM^(fN<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fN)>>(uint(e)%64))),ac)))
uy=uv^aI
c2=7
fO=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uy)>>(uint(e)%64))),c2))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uy),c2))
uz= *_i64(a,uint32(l0)+96)
Gh= *_i64(a,uint32(l0)+176)
Gi= *_i64(a,uint32(l0)+136)
Gj= *_i64(a,uint32(l0)+56)
Gk= *_i64(a,uint32(l0)+16)
fP=uz^(Gh^(Gi^(Gj^Gk)))
aJ=fP<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fP)>>(uint(e)%64))),ac))^fN
uA= *_i64(a,uint32(l0)+48)
uB=aJ^uA
cw=22
fQ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uB)>>(uint(e)%64))),cw))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uB),cw))
Gl= *_i64(a,uint32(l0)+152)
Gm= *_i64(a,uint32(l0)+112)
Gn= *_i64(a,uint32(l0)+72)
Go= *_i64(a,uint32(l0)+32)
fR=Gl^(Gm^(Gn^Go))^uv
Gp= *_i64(a,uint32(l0)+168)
Gq= *_i64(a,uint32(l0)+128)
Gr= *_i64(a,uint32(l0)+8)
Gs= *_i64(a,uint32(l0)+88)
fS=Gp^(Gq^(Gr^Gs))^uA
aK=fR^(fS<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fS)>>(uint(e)%64))),ac)))
fT=aK^ux
D= -1
*_i64(a,uint32(b)+32)=fO^fQ&(fT^D)
aL=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fM)>>(uint(e)%64))),ac))|fM<<(uint(e)%64)^fS
uC=uz^aL
qJ=21
fU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uC),qJ))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uC)>>(uint(e)%64))),cw))
aM=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fR)>>(uint(e)%64))),ac))|fR<<(uint(e)%64)^fP
uD=uw^aM
c3=10
fV=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uD),c3))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uD)>>(uint(e)%64))),int32(11)))
*_i64(a,uint32(b)+16)=fU^fO&(fV^D)
*_i64(a,uint32(b)+8)=fV&(fU^D)^fQ
*_i64(a,uint32(b)+24)=fV^fT&(fO^D)
qK=3
Gt= *(*int64)(unsafe.Add(a,_consts[124]))
*_i64(a,uint32(b))=Gt^fU&(fQ^D)^fT
Gu= *_i64(a,uint32(l0)+72)
Gv= *_i64(a,uint32(l0)+80)
Gw= *_i64(a,uint32(l0)+128)
uE=Gw^aJ
fW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uE),cw))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uE)>>(uint(e)%64))),int32(23)))
Gx= *_i64(a,uint32(l0)+24)
uF=Gx^aM
c4=14
fX=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uF)>>(uint(e)%64))),c4))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uF),c4))
Gy= *_i64(a,uint32(l0)+176)
uG=Gy^aL
c5=31
fY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uG),int32(30)))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uG)>>(uint(e)%64))),c5))
*_i64(a,uint32(b)+64)=fW^fX&(fY^D)
uH=Gv^aK
fZ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uH),ac))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uH)>>(uint(e)%64))),int32(2)))
*_i64(a,uint32(b)+56)=fZ^fY&(fW^D)
uI=Gu^aI
f0=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uI)>>(uint(e)%64))),c3))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uI),c3))
*_i64(a,uint32(b)+48)=fW&(fZ^D)^f0
*_i64(a,uint32(b)+72)=fY^f0&(fX^D)
*_i64(a,uint32(b)+40)=fZ&(f0^D)^fX
Gz= *_i64(a,uint32(l0)+152)
GA= *_i64(a,uint32(l0)+104)
GB= *_i64(a,uint32(l0)+160)
uJ=GB^aK
qL=9
f1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uJ)>>(uint(e)%64))),qL))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uJ),qL))
GC= *_i64(a,uint32(l0)+56)
uK=GC^aL
f2=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uK)>>(uint(e)%64))),qK))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uK),qK))
GD= *_i64(a,uint32(l0)+8)
uL=GD^aJ
f3=uL<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uL)>>(uint(e)%64))),ac))
*_i64(a,uint32(b)+112)=f1^f2&(f3^D)
uM=Gz^aI
qM=4
f4=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uM)>>(uint(e)%64))),qM))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uM),qM))
uN=GA^aM
qN=13
f5=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uN),int32(12)))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uN)>>(uint(e)%64))),qN))
*_i64(a,uint32(b)+88)=f4&(f5^D)^f2
*_i64(a,uint32(b)+104)=f3&(f1^D)^f4
*_i64(a,uint32(b)+96)=f1&(f4^D)^f5
*_i64(a,uint32(b)+80)=f5&(f2^D)^f3
GE= *_i64(a,uint32(l0)+88)
GF= *_i64(a,uint32(l0)+136)
GG= *_i64(a,uint32(l0)+184)
uO=GG^aM
c6=28
f6=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uO)>>(uint(e)%64))),c6))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uO),c6))
GH= *_i64(a,uint32(l0)+40)
uP=GH^aK
qO=18
f7=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uP)>>(uint(e)%64))),qO))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uP),qO))
GI= *_i64(a,uint32(l0)+32)
uQ=GI^aI
f8=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uQ),qN))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uQ)>>(uint(e)%64))),c4))
*_i64(a,uint32(b)+152)=f6^f7&(f8^D)
uR=GE^aJ
qP=5
f9=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uR)>>(uint(e)%64))),qP))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uR),qP))
uS=GF^aL
ga=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uS),c2))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uS)>>(uint(e)%64))),int32(8)))
*_i64(a,uint32(b)+136)=f9^f6&(ga^D)
*_i64(a,uint32(b)+144)=f8&(f6^D)^ga
*_i64(a,uint32(b)+128)=ga&(f9^D)^f7
*_i64(a,uint32(b)+120)=f9&(f7^D)^f8
GJ= *_i64(a,uint32(l0)+16)
GK= *_i64(a,uint32(l0)+64)
GL= *_i64(a,uint32(l0)+112)
uT=GL^aI
qQ=20
gb=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uT),int32(19)))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uT)>>(uint(e)%64))),qQ))
GM= *_i64(a,uint32(l0)+168)
uU=GM^aJ
gc=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uU)>>(uint(e)%64))),ac))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uU),ac))
GN= *_i64(a,uint32(l0)+120)
uV=GN^aK
gd=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uV),qQ))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uV)>>(uint(e)%64))),qJ))
*_i64(a,uint32(b)+176)=gb^gc&(gd^D)
uW=GK^aM
ge=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uW),int32(27)))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uW)>>(uint(e)%64))),c6))
*_i64(a,uint32(b)+168)=ge^gd&(gb^D)
uX=GJ^aL
gf=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uX)>>(uint(e)%64))),c5))<<(uint(e)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uX),c5))
*_i64(a,uint32(b)+160)=gb&(ge^D)^gf
*_i64(a,uint32(b)+192)=gc^ge&(gf^D)
*_i64(a,uint32(b)+184)=gf&(gc^D)^gd
qR=3
uY= *_i64(a,uint32(b)+192)
uZ= *_i64(a,uint32(b)+144)
GO= *_i64(a,uint32(b)+184)
GP= *_i64(a,uint32(b)+104)
GQ= *_i64(a,uint32(b)+64)
GR= *_i64(a,uint32(b)+24)
gg=uZ^(GO^(GP^(GQ^GR)))
u0= *_i64(a,uint32(b))
GS= *_i64(a,uint32(b)+160)
GT= *_i64(a,uint32(b)+120)
GU= *_i64(a,uint32(b)+40)
GV= *_i64(a,uint32(b)+80)
gh=u0^(GS^(GT^(GU^GV)))
f=32
ad=1
aN=gg^(gh<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gh)>>(uint(f)%64))),ad)))
u1=uY^aN
c7=7
gi=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u1)>>(uint(f)%64))),c7))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u1),c7))
u2= *_i64(a,uint32(b)+96)
GW= *_i64(a,uint32(b)+176)
GX= *_i64(a,uint32(b)+136)
GY= *_i64(a,uint32(b)+56)
GZ= *_i64(a,uint32(b)+16)
gj=u2^(GW^(GX^(GY^GZ)))
aO=gj<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gj)>>(uint(f)%64))),ad))^gh
u3= *_i64(a,uint32(b)+48)
u4=aO^u3
cx=22
gk=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u4)>>(uint(f)%64))),cx))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u4),cx))
G1= *_i64(a,uint32(b)+152)
G2= *_i64(a,uint32(b)+112)
G3= *_i64(a,uint32(b)+72)
G4= *_i64(a,uint32(b)+32)
gl=G1^(G2^(G3^G4))^uY
G5= *_i64(a,uint32(b)+168)
G6= *_i64(a,uint32(b)+128)
G7= *_i64(a,uint32(b)+8)
G8= *_i64(a,uint32(b)+88)
gm=G5^(G6^(G7^G8))^u3
aP=gl^(gm<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gm)>>(uint(f)%64))),ad)))
gn=aP^u0
E= -1
*_i64(a,uint32(l0)+32)=gi^gk&(gn^E)
aQ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gg)>>(uint(f)%64))),ad))|gg<<(uint(f)%64)^gm
u5=u2^aQ
qS=21
gp=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u5),qS))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u5)>>(uint(f)%64))),cx))
aR=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gl)>>(uint(f)%64))),ad))|gl<<(uint(f)%64)^gj
u6=uZ^aR
c8=10
gq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u6),c8))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u6)>>(uint(f)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=gp^gi&(gq^E)
*_i64(a,uint32(l0)+8)=gq&(gp^E)^gk
*_i64(a,uint32(l0)+24)=gq^gn&(gi^E)
G9= *(*int64)(unsafe.Add(a,_consts[125]))
*_i64(a,uint32(l0))=G9^gp&(gk^E)^gn
Ha= *_i64(a,uint32(b)+72)
Hb= *_i64(a,uint32(b)+80)
Hc= *_i64(a,uint32(b)+128)
u7=Hc^aO
gr=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u7),cx))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u7)>>(uint(f)%64))),int32(23)))
Hd= *_i64(a,uint32(b)+24)
u8=Hd^aR
c9=14
gs=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u8)>>(uint(f)%64))),c9))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u8),c9))
He= *_i64(a,uint32(b)+176)
u9=He^aQ
da=31
gt=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u9),int32(30)))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u9)>>(uint(f)%64))),da))
*_i64(a,uint32(l0)+64)=gr^gs&(gt^E)
va=Hb^aP
gu=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(va),ad))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(va)>>(uint(f)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=gu^gt&(gr^E)
vb=Ha^aN
gv=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vb)>>(uint(f)%64))),c8))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vb),c8))
*_i64(a,uint32(l0)+48)=gr&(gu^E)^gv
*_i64(a,uint32(l0)+72)=gt^gv&(gs^E)
*_i64(a,uint32(l0)+40)=gu&(gv^E)^gs
Hf= *_i64(a,uint32(b)+152)
Hg= *_i64(a,uint32(b)+104)
Hh= *_i64(a,uint32(b)+160)
vc=Hh^aP
qT=9
gw=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vc)>>(uint(f)%64))),qT))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vc),qT))
Hi= *_i64(a,uint32(b)+56)
vd=Hi^aQ
gx=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vd)>>(uint(f)%64))),qR))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vd),qR))
Hj= *_i64(a,uint32(b)+8)
ve=Hj^aO
gy=ve<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ve)>>(uint(f)%64))),ad))
*_i64(a,uint32(l0)+112)=gw^gx&(gy^E)
vf=Hf^aN
qU=4
gz=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vf)>>(uint(f)%64))),qU))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vf),qU))
vg=Hg^aR
qV=13
gA=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vg),int32(12)))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vg)>>(uint(f)%64))),qV))
*_i64(a,uint32(l0)+88)=gz&(gA^E)^gx
*_i64(a,uint32(l0)+104)=gy&(gw^E)^gz
*_i64(a,uint32(l0)+96)=gw&(gz^E)^gA
*_i64(a,uint32(l0)+80)=gA&(gx^E)^gy
Hk= *_i64(a,uint32(b)+88)
Hl= *_i64(a,uint32(b)+136)
Hm= *_i64(a,uint32(b)+184)
vh=Hm^aR
db=28
gB=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vh)>>(uint(f)%64))),db))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vh),db))
Hn= *_i64(a,uint32(b)+40)
vi=Hn^aP
qW=18
gC=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vi)>>(uint(f)%64))),qW))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vi),qW))
Ho= *_i64(a,uint32(b)+32)
vj=Ho^aN
gD=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vj),qV))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vj)>>(uint(f)%64))),c9))
*_i64(a,uint32(l0)+152)=gB^gC&(gD^E)
vk=Hk^aO
qX=5
gE=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vk)>>(uint(f)%64))),qX))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vk),qX))
vl=Hl^aQ
gF=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vl),c7))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vl)>>(uint(f)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=gE^gB&(gF^E)
*_i64(a,uint32(l0)+144)=gD&(gB^E)^gF
*_i64(a,uint32(l0)+128)=gF&(gE^E)^gC
*_i64(a,uint32(l0)+120)=gE&(gC^E)^gD
Hp= *_i64(a,uint32(b)+16)
Hq= *_i64(a,uint32(b)+64)
Hr= *_i64(a,uint32(b)+112)
vm=Hr^aN
qY=20
gG=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vm),int32(19)))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vm)>>(uint(f)%64))),qY))
Hs= *_i64(a,uint32(b)+168)
vn=Hs^aO
gH=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vn)>>(uint(f)%64))),ad))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vn),ad))
Ht= *_i64(a,uint32(b)+120)
vo=Ht^aP
gI=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vo),qY))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vo)>>(uint(f)%64))),qS))
*_i64(a,uint32(l0)+176)=gG^gH&(gI^E)
vp=Hq^aR
gJ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vp),int32(27)))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vp)>>(uint(f)%64))),db))
*_i64(a,uint32(l0)+168)=gJ^gI&(gG^E)
vq=Hp^aQ
gK=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vq)>>(uint(f)%64))),da))<<(uint(f)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vq),da))
*_i64(a,uint32(l0)+160)=gG&(gJ^E)^gK
*_i64(a,uint32(l0)+192)=gH^gJ&(gK^E)
*_i64(a,uint32(l0)+184)=gK&(gH^E)^gI
qZ=4
vr= *_i64(a,uint32(l0)+192)
vs= *_i64(a,uint32(l0)+144)
Hu= *_i64(a,uint32(l0)+184)
Hv= *_i64(a,uint32(l0)+104)
Hw= *_i64(a,uint32(l0)+64)
Hx= *_i64(a,uint32(l0)+24)
gL=vs^(Hu^(Hv^(Hw^Hx)))
vt= *_i64(a,uint32(l0))
Hy= *_i64(a,uint32(l0)+160)
Hz= *_i64(a,uint32(l0)+120)
HA= *_i64(a,uint32(l0)+40)
HB= *_i64(a,uint32(l0)+80)
gM=vt^(Hy^(Hz^(HA^HB)))
g=32
ae=1
aS=gL^(gM<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gM)>>(uint(g)%64))),ae)))
vu=vr^aS
dc=7
gN=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vu)>>(uint(g)%64))),dc))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vu),dc))
vv= *_i64(a,uint32(l0)+96)
HC= *_i64(a,uint32(l0)+176)
HD= *_i64(a,uint32(l0)+136)
HE= *_i64(a,uint32(l0)+56)
HF= *_i64(a,uint32(l0)+16)
gO=vv^(HC^(HD^(HE^HF)))
aT=gO<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gO)>>(uint(g)%64))),ae))^gM
vw= *_i64(a,uint32(l0)+48)
vx=aT^vw
cy=22
gP=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vx)>>(uint(g)%64))),cy))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vx),cy))
HG= *_i64(a,uint32(l0)+152)
HH= *_i64(a,uint32(l0)+112)
HI= *_i64(a,uint32(l0)+72)
HJ= *_i64(a,uint32(l0)+32)
gQ=HG^(HH^(HI^HJ))^vr
HK= *_i64(a,uint32(l0)+168)
HL= *_i64(a,uint32(l0)+128)
HM= *_i64(a,uint32(l0)+8)
HN= *_i64(a,uint32(l0)+88)
gR=HK^(HL^(HM^HN))^vw
aU=gQ^(gR<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gR)>>(uint(g)%64))),ae)))
gS=aU^vt
F= -1
*_i64(a,uint32(b)+32)=gN^gP&(gS^F)
aV=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gL)>>(uint(g)%64))),ae))|gL<<(uint(g)%64)^gR
vy=vv^aV
q0=21
gT=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vy),q0))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vy)>>(uint(g)%64))),cy))
aW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gQ)>>(uint(g)%64))),ae))|gQ<<(uint(g)%64)^gO
vz=vs^aW
dd=10
gU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vz),dd))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vz)>>(uint(g)%64))),int32(11)))
*_i64(a,uint32(b)+16)=gT^gN&(gU^F)
*_i64(a,uint32(b)+8)=gU&(gT^F)^gP
*_i64(a,uint32(b)+24)=gU^gS&(gN^F)
q1=3
HO= *(*int64)(unsafe.Add(a,_consts[126]))
*_i64(a,uint32(b))=HO^gT&(gP^F)^gS
HP= *_i64(a,uint32(l0)+72)
HQ= *_i64(a,uint32(l0)+80)
HR= *_i64(a,uint32(l0)+128)
vA=HR^aT
gV=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vA),cy))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vA)>>(uint(g)%64))),int32(23)))
HS= *_i64(a,uint32(l0)+24)
vB=HS^aW
de=14
gW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vB)>>(uint(g)%64))),de))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vB),de))
HT= *_i64(a,uint32(l0)+176)
vC=HT^aV
df=31
gX=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vC),int32(30)))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vC)>>(uint(g)%64))),df))
*_i64(a,uint32(b)+64)=gV^gW&(gX^F)
vD=HQ^aU
gY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vD),ae))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vD)>>(uint(g)%64))),int32(2)))
*_i64(a,uint32(b)+56)=gY^gX&(gV^F)
vE=HP^aS
gZ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vE)>>(uint(g)%64))),dd))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vE),dd))
*_i64(a,uint32(b)+48)=gV&(gY^F)^gZ
*_i64(a,uint32(b)+72)=gX^gZ&(gW^F)
*_i64(a,uint32(b)+40)=gY&(gZ^F)^gW
HU= *_i64(a,uint32(l0)+152)
HV= *_i64(a,uint32(l0)+104)
HW= *_i64(a,uint32(l0)+160)
vF=HW^aU
q2=9
g0=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vF)>>(uint(g)%64))),q2))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vF),q2))
HX= *_i64(a,uint32(l0)+56)
vG=HX^aV
g1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vG)>>(uint(g)%64))),q1))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vG),q1))
HY= *_i64(a,uint32(l0)+8)
vH=HY^aT
g2=vH<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vH)>>(uint(g)%64))),ae))
*_i64(a,uint32(b)+112)=g0^g1&(g2^F)
vI=HU^aS
g3=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vI)>>(uint(g)%64))),qZ))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vI),qZ))
vJ=HV^aW
q3=13
g4=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vJ),int32(12)))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vJ)>>(uint(g)%64))),q3))
*_i64(a,uint32(b)+88)=g3&(g4^F)^g1
*_i64(a,uint32(b)+104)=g2&(g0^F)^g3
*_i64(a,uint32(b)+96)=g0&(g3^F)^g4
*_i64(a,uint32(b)+80)=g4&(g1^F)^g2
HZ= *_i64(a,uint32(l0)+88)
H0= *_i64(a,uint32(l0)+136)
H1= *_i64(a,uint32(l0)+184)
vK=H1^aW
dg=28
g5=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vK)>>(uint(g)%64))),dg))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vK),dg))
H2= *_i64(a,uint32(l0)+40)
vL=H2^aU
q4=18
g6=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vL)>>(uint(g)%64))),q4))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vL),q4))
H3= *_i64(a,uint32(l0)+32)
vM=H3^aS
g7=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vM),q3))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vM)>>(uint(g)%64))),de))
*_i64(a,uint32(b)+152)=g5^g6&(g7^F)
vN=HZ^aT
q5=5
g8=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vN)>>(uint(g)%64))),q5))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vN),q5))
vO=H0^aV
g9=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vO),dc))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vO)>>(uint(g)%64))),int32(8)))
*_i64(a,uint32(b)+136)=g8^g5&(g9^F)
*_i64(a,uint32(b)+144)=g7&(g5^F)^g9
*_i64(a,uint32(b)+128)=g9&(g8^F)^g6
*_i64(a,uint32(b)+120)=g8&(g6^F)^g7
H4= *_i64(a,uint32(l0)+16)
H5= *_i64(a,uint32(l0)+64)
H6= *_i64(a,uint32(l0)+112)
vP=H6^aS
q6=20
ha=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vP),int32(19)))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vP)>>(uint(g)%64))),q6))
H7= *_i64(a,uint32(l0)+168)
vQ=H7^aT
hb=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vQ)>>(uint(g)%64))),ae))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vQ),ae))
H8= *_i64(a,uint32(l0)+120)
vR=H8^aU
hc=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vR),q6))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vR)>>(uint(g)%64))),q0))
*_i64(a,uint32(b)+176)=ha^hb&(hc^F)
vS=H5^aW
hd=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vS),int32(27)))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vS)>>(uint(g)%64))),dg))
*_i64(a,uint32(b)+168)=hd^hc&(ha^F)
vT=H4^aV
he=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vT)>>(uint(g)%64))),df))<<(uint(g)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vT),df))
*_i64(a,uint32(b)+160)=ha&(hd^F)^he
*_i64(a,uint32(b)+192)=hb^hd&(he^F)
*_i64(a,uint32(b)+184)=he&(hb^F)^hc
q7=5
vU= *_i64(a,uint32(b)+192)
vV= *_i64(a,uint32(b)+144)
H9= *_i64(a,uint32(b)+184)
Ia= *_i64(a,uint32(b)+104)
Ib= *_i64(a,uint32(b)+64)
Ic= *_i64(a,uint32(b)+24)
hf=vV^(H9^(Ia^(Ib^Ic)))
vW= *_i64(a,uint32(b))
Id= *_i64(a,uint32(b)+160)
Ie= *_i64(a,uint32(b)+120)
If= *_i64(a,uint32(b)+40)
Ig= *_i64(a,uint32(b)+80)
hg=vW^(Id^(Ie^(If^Ig)))
h=32
af=1
aX=hf^(hg<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hg)>>(uint(h)%64))),af)))
vX=vU^aX
dh=7
hh=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vX)>>(uint(h)%64))),dh))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vX),dh))
vY= *_i64(a,uint32(b)+96)
Ih= *_i64(a,uint32(b)+176)
Ii= *_i64(a,uint32(b)+136)
Ij= *_i64(a,uint32(b)+56)
Ik= *_i64(a,uint32(b)+16)
hi=vY^(Ih^(Ii^(Ij^Ik)))
aY=hi<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hi)>>(uint(h)%64))),af))^hg
vZ= *_i64(a,uint32(b)+48)
v0=aY^vZ
cz=22
hj=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v0)>>(uint(h)%64))),cz))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v0),cz))
Il= *_i64(a,uint32(b)+152)
Im= *_i64(a,uint32(b)+112)
In= *_i64(a,uint32(b)+72)
Io= *_i64(a,uint32(b)+32)
hk=Il^(Im^(In^Io))^vU
Ip= *_i64(a,uint32(b)+168)
Iq= *_i64(a,uint32(b)+128)
Ir= *_i64(a,uint32(b)+8)
Is= *_i64(a,uint32(b)+88)
hl=Ip^(Iq^(Ir^Is))^vZ
aZ=hk^(hl<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hl)>>(uint(h)%64))),af)))
hm=aZ^vW
G= -1
*_i64(a,uint32(l0)+32)=hh^hj&(hm^G)
a0=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hf)>>(uint(h)%64))),af))|hf<<(uint(h)%64)^hl
v1=vY^a0
q8=21
hn=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v1),q8))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v1)>>(uint(h)%64))),cz))
a1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hk)>>(uint(h)%64))),af))|hk<<(uint(h)%64)^hi
v2=vV^a1
di=10
ho=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v2),di))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v2)>>(uint(h)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=hn^hh&(ho^G)
*_i64(a,uint32(l0)+8)=ho&(hn^G)^hj
*_i64(a,uint32(l0)+24)=ho^hm&(hh^G)
q9=3
It= *(*int64)(unsafe.Add(a,_consts[127]))
*_i64(a,uint32(l0))=It^hn&(hj^G)^hm
Iu= *_i64(a,uint32(b)+72)
Iv= *_i64(a,uint32(b)+80)
Iw= *_i64(a,uint32(b)+128)
v3=Iw^aY
hp=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v3),cz))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v3)>>(uint(h)%64))),int32(23)))
Ix= *_i64(a,uint32(b)+24)
v4=Ix^a1
dj=14
hq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v4)>>(uint(h)%64))),dj))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v4),dj))
Iy= *_i64(a,uint32(b)+176)
v5=Iy^a0
dk=31
hr=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v5),int32(30)))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v5)>>(uint(h)%64))),dk))
*_i64(a,uint32(l0)+64)=hp^hq&(hr^G)
v6=Iv^aZ
hs=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v6),af))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v6)>>(uint(h)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=hs^hr&(hp^G)
v7=Iu^aX
ht=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v7)>>(uint(h)%64))),di))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v7),di))
*_i64(a,uint32(l0)+48)=hp&(hs^G)^ht
*_i64(a,uint32(l0)+72)=hr^ht&(hq^G)
*_i64(a,uint32(l0)+40)=hs&(ht^G)^hq
Iz= *_i64(a,uint32(b)+152)
IA= *_i64(a,uint32(b)+104)
IB= *_i64(a,uint32(b)+160)
v8=IB^aZ
ra=9
hu=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v8)>>(uint(h)%64))),ra))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v8),ra))
IC= *_i64(a,uint32(b)+56)
v9=IC^a0
hv=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v9)>>(uint(h)%64))),q9))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v9),q9))
ID= *_i64(a,uint32(b)+8)
wa=ID^aY
hw=wa<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wa)>>(uint(h)%64))),af))
*_i64(a,uint32(l0)+112)=hu^hv&(hw^G)
wb=Iz^aX
rb=4
hx=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wb)>>(uint(h)%64))),rb))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wb),rb))
wc=IA^a1
rc=13
hy=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wc),int32(12)))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wc)>>(uint(h)%64))),rc))
*_i64(a,uint32(l0)+88)=hx&(hy^G)^hv
*_i64(a,uint32(l0)+104)=hw&(hu^G)^hx
*_i64(a,uint32(l0)+96)=hu&(hx^G)^hy
*_i64(a,uint32(l0)+80)=hy&(hv^G)^hw
IE= *_i64(a,uint32(b)+88)
IF= *_i64(a,uint32(b)+136)
IG= *_i64(a,uint32(b)+184)
wd=IG^a1
dl=28
hz=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wd)>>(uint(h)%64))),dl))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wd),dl))
IH= *_i64(a,uint32(b)+40)
we=IH^aZ
rd=18
hA=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(we)>>(uint(h)%64))),rd))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(we),rd))
II= *_i64(a,uint32(b)+32)
wf=II^aX
hB=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wf),rc))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wf)>>(uint(h)%64))),dj))
*_i64(a,uint32(l0)+152)=hz^hA&(hB^G)
wg=IE^aY
hC=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wg)>>(uint(h)%64))),q7))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wg),q7))
wh=IF^a0
hD=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wh),dh))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wh)>>(uint(h)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=hC^hz&(hD^G)
*_i64(a,uint32(l0)+144)=hB&(hz^G)^hD
*_i64(a,uint32(l0)+128)=hD&(hC^G)^hA
*_i64(a,uint32(l0)+120)=hC&(hA^G)^hB
IJ= *_i64(a,uint32(b)+16)
IK= *_i64(a,uint32(b)+64)
IL= *_i64(a,uint32(b)+112)
wi=IL^aX
re=20
hE=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wi),int32(19)))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wi)>>(uint(h)%64))),re))
IM= *_i64(a,uint32(b)+168)
wj=IM^aY
hF=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wj)>>(uint(h)%64))),af))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wj),af))
IN= *_i64(a,uint32(b)+120)
wk=IN^aZ
hG=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wk),re))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wk)>>(uint(h)%64))),q8))
*_i64(a,uint32(l0)+176)=hE^hF&(hG^G)
wl=IK^a1
hH=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wl),int32(27)))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wl)>>(uint(h)%64))),dl))
*_i64(a,uint32(l0)+168)=hH^hG&(hE^G)
wm=IJ^a0
hI=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wm)>>(uint(h)%64))),dk))<<(uint(h)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wm),dk))
*_i64(a,uint32(l0)+160)=hE&(hH^G)^hI
*_i64(a,uint32(l0)+192)=hF^hH&(hI^G)
*_i64(a,uint32(l0)+184)=hI&(hF^G)^hG
wn= *_i64(a,uint32(l0)+192)
wo= *_i64(a,uint32(l0)+144)
IO= *_i64(a,uint32(l0)+184)
IP= *_i64(a,uint32(l0)+104)
IQ= *_i64(a,uint32(l0)+64)
IR= *_i64(a,uint32(l0)+24)
hJ=wo^(IO^(IP^(IQ^IR)))
wp= *_i64(a,uint32(l0))
IS= *_i64(a,uint32(l0)+160)
IT= *_i64(a,uint32(l0)+120)
IU= *_i64(a,uint32(l0)+40)
IV= *_i64(a,uint32(l0)+80)
hK=wp^(IS^(IT^(IU^IV)))
i=32
ag=1
a2=hJ^(hK<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hK)>>(uint(i)%64))),ag)))
wq=wn^a2
dm=7
hL=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wq)>>(uint(i)%64))),dm))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wq),dm))
wr= *_i64(a,uint32(l0)+96)
IW= *_i64(a,uint32(l0)+176)
IX= *_i64(a,uint32(l0)+136)
IY= *_i64(a,uint32(l0)+56)
IZ= *_i64(a,uint32(l0)+16)
hM=wr^(IW^(IX^(IY^IZ)))
a3=hM<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hM)>>(uint(i)%64))),ag))^hK
ws= *_i64(a,uint32(l0)+48)
wt=a3^ws
cA=22
hN=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wt)>>(uint(i)%64))),cA))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wt),cA))
I0= *_i64(a,uint32(l0)+152)
I1= *_i64(a,uint32(l0)+112)
I2= *_i64(a,uint32(l0)+72)
I3= *_i64(a,uint32(l0)+32)
hO=I0^(I1^(I2^I3))^wn
I4= *_i64(a,uint32(l0)+168)
I5= *_i64(a,uint32(l0)+128)
I6= *_i64(a,uint32(l0)+8)
I7= *_i64(a,uint32(l0)+88)
hP=I4^(I5^(I6^I7))^ws
a4=hO^(hP<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hP)>>(uint(i)%64))),ag)))
hQ=a4^wp
H= -1
*_i64(a,uint32(b)+32)=hL^hN&(hQ^H)
a5=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hJ)>>(uint(i)%64))),ag))|hJ<<(uint(i)%64)^hP
wu=wr^a5
rf=21
hR=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wu),rf))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wu)>>(uint(i)%64))),cA))
a6=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hO)>>(uint(i)%64))),ag))|hO<<(uint(i)%64)^hM
wv=wo^a6
dn=10
hS=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wv),dn))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wv)>>(uint(i)%64))),int32(11)))
*_i64(a,uint32(b)+16)=hR^hL&(hS^H)
*_i64(a,uint32(b)+8)=hS&(hR^H)^hN
*_i64(a,uint32(b)+24)=hS^hQ&(hL^H)
rg=3
I8= *(*int64)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(b))=I8^hR&(hN^H)^hQ
I9= *_i64(a,uint32(l0)+72)
Ja= *_i64(a,uint32(l0)+80)
Jb= *_i64(a,uint32(l0)+128)
ww=Jb^a3
hT=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ww),cA))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ww)>>(uint(i)%64))),int32(23)))
Jc= *_i64(a,uint32(l0)+24)
wx=Jc^a6
do=14
hU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wx)>>(uint(i)%64))),do))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wx),do))
Jd= *_i64(a,uint32(l0)+176)
wy=Jd^a5
dp=31
hV=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wy),int32(30)))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wy)>>(uint(i)%64))),dp))
*_i64(a,uint32(b)+64)=hT^hU&(hV^H)
wz=Ja^a4
hW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wz),ag))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wz)>>(uint(i)%64))),int32(2)))
*_i64(a,uint32(b)+56)=hW^hV&(hT^H)
wA=I9^a2
hX=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wA)>>(uint(i)%64))),dn))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wA),dn))
*_i64(a,uint32(b)+48)=hT&(hW^H)^hX
*_i64(a,uint32(b)+72)=hV^hX&(hU^H)
*_i64(a,uint32(b)+40)=hW&(hX^H)^hU
Je= *_i64(a,uint32(l0)+152)
Jf= *_i64(a,uint32(l0)+104)
Jg= *_i64(a,uint32(l0)+160)
wB=Jg^a4
rh=9
hY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wB)>>(uint(i)%64))),rh))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wB),rh))
Jh= *_i64(a,uint32(l0)+56)
wC=Jh^a5
hZ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wC)>>(uint(i)%64))),rg))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wC),rg))
Ji= *_i64(a,uint32(l0)+8)
wD=Ji^a3
h0=wD<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wD)>>(uint(i)%64))),ag))
*_i64(a,uint32(b)+112)=hY^hZ&(h0^H)
wE=Je^a2
ri=4
h1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wE)>>(uint(i)%64))),ri))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wE),ri))
wF=Jf^a6
rj=13
h2=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wF),int32(12)))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wF)>>(uint(i)%64))),rj))
*_i64(a,uint32(b)+88)=h1&(h2^H)^hZ
*_i64(a,uint32(b)+104)=h0&(hY^H)^h1
*_i64(a,uint32(b)+96)=hY&(h1^H)^h2
*_i64(a,uint32(b)+80)=h2&(hZ^H)^h0
Jj= *_i64(a,uint32(l0)+88)
Jk= *_i64(a,uint32(l0)+136)
Jl= *_i64(a,uint32(l0)+184)
wG=Jl^a6
dq=28
h3=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wG)>>(uint(i)%64))),dq))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wG),dq))
Jm= *_i64(a,uint32(l0)+40)
wH=Jm^a4
rk=18
h4=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wH)>>(uint(i)%64))),rk))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wH),rk))
Jn= *_i64(a,uint32(l0)+32)
wI=Jn^a2
h5=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wI),rj))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wI)>>(uint(i)%64))),do))
*_i64(a,uint32(b)+152)=h3^h4&(h5^H)
wJ=Jj^a3
rl=5
h6=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wJ)>>(uint(i)%64))),rl))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wJ),rl))
wK=Jk^a5
h7=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wK),dm))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wK)>>(uint(i)%64))),int32(8)))
*_i64(a,uint32(b)+136)=h6^h3&(h7^H)
*_i64(a,uint32(b)+144)=h5&(h3^H)^h7
*_i64(a,uint32(b)+128)=h7&(h6^H)^h4
*_i64(a,uint32(b)+120)=h6&(h4^H)^h5
Jo= *_i64(a,uint32(l0)+16)
Jp= *_i64(a,uint32(l0)+64)
Jq= *_i64(a,uint32(l0)+112)
wL=Jq^a2
rm=20
h8=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wL),int32(19)))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wL)>>(uint(i)%64))),rm))
Jr= *_i64(a,uint32(l0)+168)
wM=Jr^a3
h9=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wM)>>(uint(i)%64))),ag))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wM),ag))
Js= *_i64(a,uint32(l0)+120)
wN=Js^a4
ia=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wN),rm))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wN)>>(uint(i)%64))),rf))
*_i64(a,uint32(b)+176)=h8^h9&(ia^H)
wO=Jp^a6
ib=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wO),int32(27)))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wO)>>(uint(i)%64))),dq))
*_i64(a,uint32(b)+168)=ib^ia&(h8^H)
wP=Jo^a5
ic=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wP)>>(uint(i)%64))),dp))<<(uint(i)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wP),dp))
*_i64(a,uint32(b)+160)=h8&(ib^H)^ic
*_i64(a,uint32(b)+192)=h9^ib&(ic^H)
*_i64(a,uint32(b)+184)=ic&(h9^H)^ia
dr=7
wQ= *_i64(a,uint32(b)+192)
wR= *_i64(a,uint32(b)+144)
Jt= *_i64(a,uint32(b)+184)
Ju= *_i64(a,uint32(b)+104)
Jv= *_i64(a,uint32(b)+64)
Jw= *_i64(a,uint32(b)+24)
id=wR^(Jt^(Ju^(Jv^Jw)))
wS= *_i64(a,uint32(b))
Jx= *_i64(a,uint32(b)+160)
Jy= *_i64(a,uint32(b)+120)
Jz= *_i64(a,uint32(b)+40)
JA= *_i64(a,uint32(b)+80)
ie=wS^(Jx^(Jy^(Jz^JA)))
j=32
ah=1
a7=id^(ie<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ie)>>(uint(j)%64))),ah)))
wT=wQ^a7
ig=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wT)>>(uint(j)%64))),dr))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wT),dr))
wU= *_i64(a,uint32(b)+96)
JB= *_i64(a,uint32(b)+176)
JC= *_i64(a,uint32(b)+136)
JD= *_i64(a,uint32(b)+56)
JE= *_i64(a,uint32(b)+16)
ih=wU^(JB^(JC^(JD^JE)))
a8=ih<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ih)>>(uint(j)%64))),ah))^ie
wV= *_i64(a,uint32(b)+48)
wW=a8^wV
cB=22
ii=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wW)>>(uint(j)%64))),cB))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wW),cB))
JF= *_i64(a,uint32(b)+152)
JG= *_i64(a,uint32(b)+112)
JH= *_i64(a,uint32(b)+72)
JI= *_i64(a,uint32(b)+32)
ij=JF^(JG^(JH^JI))^wQ
JJ= *_i64(a,uint32(b)+168)
JK= *_i64(a,uint32(b)+128)
JL= *_i64(a,uint32(b)+8)
JM= *_i64(a,uint32(b)+88)
ik=JJ^(JK^(JL^JM))^wV
a9=ij^(ik<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ik)>>(uint(j)%64))),ah)))
il=a9^wS
I= -1
*_i64(a,uint32(l0)+32)=ig^ii&(il^I)
ba=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(id)>>(uint(j)%64))),ah))|id<<(uint(j)%64)^ik
wX=wU^ba
rn=21
im=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wX),rn))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wX)>>(uint(j)%64))),cB))
bb=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ij)>>(uint(j)%64))),ah))|ij<<(uint(j)%64)^ih
wY=wR^bb
ds=10
in=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wY),ds))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wY)>>(uint(j)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=im^ig&(in^I)
*_i64(a,uint32(l0)+8)=in&(im^I)^ii
*_i64(a,uint32(l0)+24)=in^il&(ig^I)
ro=3
JN= *(*int64)(unsafe.Add(a,_consts[129]))
*_i64(a,uint32(l0))=JN^im&(ii^I)^il
JO= *_i64(a,uint32(b)+72)
JP= *_i64(a,uint32(b)+80)
JQ= *_i64(a,uint32(b)+128)
wZ=JQ^a8
io=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wZ),cB))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wZ)>>(uint(j)%64))),int32(23)))
JR= *_i64(a,uint32(b)+24)
w0=JR^bb
dt=14
ip=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w0)>>(uint(j)%64))),dt))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w0),dt))
JS= *_i64(a,uint32(b)+176)
w1=JS^ba
du=31
iq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w1),int32(30)))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w1)>>(uint(j)%64))),du))
*_i64(a,uint32(l0)+64)=io^ip&(iq^I)
w2=JP^a9
ir=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w2),ah))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w2)>>(uint(j)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=ir^iq&(io^I)
w3=JO^a7
is=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w3)>>(uint(j)%64))),ds))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w3),ds))
*_i64(a,uint32(l0)+48)=io&(ir^I)^is
*_i64(a,uint32(l0)+72)=iq^is&(ip^I)
*_i64(a,uint32(l0)+40)=ir&(is^I)^ip
JT= *_i64(a,uint32(b)+152)
JU= *_i64(a,uint32(b)+104)
JV= *_i64(a,uint32(b)+160)
w4=JV^a9
rp=9
it=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w4)>>(uint(j)%64))),rp))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w4),rp))
JW= *_i64(a,uint32(b)+56)
w5=JW^ba
iu=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w5)>>(uint(j)%64))),ro))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w5),ro))
JX= *_i64(a,uint32(b)+8)
w6=JX^a8
iv=w6<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w6)>>(uint(j)%64))),ah))
*_i64(a,uint32(l0)+112)=it^iu&(iv^I)
w7=JT^a7
rq=4
iw=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w7)>>(uint(j)%64))),rq))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w7),rq))
w8=JU^bb
rr=13
ix=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w8),int32(12)))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w8)>>(uint(j)%64))),rr))
*_i64(a,uint32(l0)+88)=iw&(ix^I)^iu
*_i64(a,uint32(l0)+104)=iv&(it^I)^iw
*_i64(a,uint32(l0)+96)=it&(iw^I)^ix
*_i64(a,uint32(l0)+80)=ix&(iu^I)^iv
JY= *_i64(a,uint32(b)+88)
JZ= *_i64(a,uint32(b)+136)
J0= *_i64(a,uint32(b)+184)
w9=J0^bb
dv=28
iy=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w9)>>(uint(j)%64))),dv))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w9),dv))
J1= *_i64(a,uint32(b)+40)
xa=J1^a9
rs=18
iz=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xa)>>(uint(j)%64))),rs))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xa),rs))
J2= *_i64(a,uint32(b)+32)
xb=J2^a7
iA=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xb),rr))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xb)>>(uint(j)%64))),dt))
*_i64(a,uint32(l0)+152)=iy^iz&(iA^I)
xc=JY^a8
rt=5
iB=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xc)>>(uint(j)%64))),rt))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xc),rt))
xd=JZ^ba
iC=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xd),dr))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xd)>>(uint(j)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=iB^iy&(iC^I)
*_i64(a,uint32(l0)+144)=iA&(iy^I)^iC
*_i64(a,uint32(l0)+128)=iC&(iB^I)^iz
*_i64(a,uint32(l0)+120)=iB&(iz^I)^iA
J3= *_i64(a,uint32(b)+16)
J4= *_i64(a,uint32(b)+64)
J5= *_i64(a,uint32(b)+112)
xe=J5^a7
ru=20
iD=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xe),int32(19)))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xe)>>(uint(j)%64))),ru))
J6= *_i64(a,uint32(b)+168)
xf=J6^a8
iE=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xf)>>(uint(j)%64))),ah))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xf),ah))
J7= *_i64(a,uint32(b)+120)
xg=J7^a9
iF=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xg),ru))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xg)>>(uint(j)%64))),rn))
*_i64(a,uint32(l0)+176)=iD^iE&(iF^I)
xh=J4^bb
iG=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xh),int32(27)))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xh)>>(uint(j)%64))),dv))
*_i64(a,uint32(l0)+168)=iG^iF&(iD^I)
xi=J3^ba
iH=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xi)>>(uint(j)%64))),du))<<(uint(j)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xi),du))
*_i64(a,uint32(l0)+160)=iD&(iG^I)^iH
*_i64(a,uint32(l0)+192)=iE^iG&(iH^I)
*_i64(a,uint32(l0)+184)=iH&(iE^I)^iF
xj= *_i64(a,uint32(l0)+192)
xk= *_i64(a,uint32(l0)+144)
J8= *_i64(a,uint32(l0)+184)
J9= *_i64(a,uint32(l0)+104)
Ka= *_i64(a,uint32(l0)+64)
Kb= *_i64(a,uint32(l0)+24)
iI=xk^(J8^(J9^(Ka^Kb)))
xl= *_i64(a,uint32(l0))
Kc= *_i64(a,uint32(l0)+160)
Kd= *_i64(a,uint32(l0)+120)
Ke= *_i64(a,uint32(l0)+40)
Kf= *_i64(a,uint32(l0)+80)
iJ=xl^(Kc^(Kd^(Ke^Kf)))
k=32
ai=1
bc=iI^(iJ<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(iJ)>>(uint(k)%64))),ai)))
xm=xj^bc
dw=7
iK=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xm)>>(uint(k)%64))),dw))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xm),dw))
xn= *_i64(a,uint32(l0)+96)
Kg= *_i64(a,uint32(l0)+176)
Kh= *_i64(a,uint32(l0)+136)
Ki= *_i64(a,uint32(l0)+56)
Kj= *_i64(a,uint32(l0)+16)
iL=xn^(Kg^(Kh^(Ki^Kj)))
bd=iL<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(iL)>>(uint(k)%64))),ai))^iJ
xo= *_i64(a,uint32(l0)+48)
xp=bd^xo
cC=22
iM=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xp)>>(uint(k)%64))),cC))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xp),cC))
Kk= *_i64(a,uint32(l0)+152)
Kl= *_i64(a,uint32(l0)+112)
Km= *_i64(a,uint32(l0)+72)
Kn= *_i64(a,uint32(l0)+32)
iN=Kk^(Kl^(Km^Kn))^xj
Ko= *_i64(a,uint32(l0)+168)
Kp= *_i64(a,uint32(l0)+128)
Kq= *_i64(a,uint32(l0)+8)
Kr= *_i64(a,uint32(l0)+88)
iO=Ko^(Kp^(Kq^Kr))^xo
be=iN^(iO<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(iO)>>(uint(k)%64))),ai)))
iP=be^xl
J= -1
*_i64(a,uint32(b)+32)=iK^iM&(iP^J)
bf=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(iI)>>(uint(k)%64))),ai))|iI<<(uint(k)%64)^iO
xq=xn^bf
rv=21
iQ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xq),rv))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xq)>>(uint(k)%64))),cC))
bg=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(iN)>>(uint(k)%64))),ai))|iN<<(uint(k)%64)^iL
xr=xk^bg
dx=10
iR=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xr),dx))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xr)>>(uint(k)%64))),int32(11)))
*_i64(a,uint32(b)+16)=iQ^iK&(iR^J)
*_i64(a,uint32(b)+8)=iR&(iQ^J)^iM
*_i64(a,uint32(b)+24)=iR^iP&(iK^J)
rw=3
Ks= *(*int64)(unsafe.Add(a,_consts[130]))
*_i64(a,uint32(b))=Ks^iQ&(iM^J)^iP
Kt= *_i64(a,uint32(l0)+72)
Ku= *_i64(a,uint32(l0)+80)
Kv= *_i64(a,uint32(l0)+128)
xs=Kv^bd
iS=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xs),cC))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xs)>>(uint(k)%64))),int32(23)))
Kw= *_i64(a,uint32(l0)+24)
xt=Kw^bg
dy=14
iT=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xt)>>(uint(k)%64))),dy))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xt),dy))
Kx= *_i64(a,uint32(l0)+176)
xu=Kx^bf
dz=31
iU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xu),int32(30)))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xu)>>(uint(k)%64))),dz))
*_i64(a,uint32(b)+64)=iS^iT&(iU^J)
xv=Ku^be
iV=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xv),ai))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xv)>>(uint(k)%64))),int32(2)))
*_i64(a,uint32(b)+56)=iV^iU&(iS^J)
xw=Kt^bc
iW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xw)>>(uint(k)%64))),dx))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xw),dx))
*_i64(a,uint32(b)+48)=iS&(iV^J)^iW
*_i64(a,uint32(b)+72)=iU^iW&(iT^J)
*_i64(a,uint32(b)+40)=iV&(iW^J)^iT
Ky= *_i64(a,uint32(l0)+152)
Kz= *_i64(a,uint32(l0)+104)
KA= *_i64(a,uint32(l0)+160)
xx=KA^be
rx=9
iX=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xx)>>(uint(k)%64))),rx))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xx),rx))
KB= *_i64(a,uint32(l0)+56)
xy=KB^bf
iY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xy)>>(uint(k)%64))),rw))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xy),rw))
KC= *_i64(a,uint32(l0)+8)
xz=KC^bd
iZ=xz<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xz)>>(uint(k)%64))),ai))
*_i64(a,uint32(b)+112)=iX^iY&(iZ^J)
xA=Ky^bc
ry=4
i0=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xA)>>(uint(k)%64))),ry))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xA),ry))
xB=Kz^bg
rz=13
i1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xB),int32(12)))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xB)>>(uint(k)%64))),rz))
*_i64(a,uint32(b)+88)=i0&(i1^J)^iY
*_i64(a,uint32(b)+104)=iZ&(iX^J)^i0
*_i64(a,uint32(b)+96)=iX&(i0^J)^i1
*_i64(a,uint32(b)+80)=i1&(iY^J)^iZ
KD= *_i64(a,uint32(l0)+88)
KE= *_i64(a,uint32(l0)+136)
KF= *_i64(a,uint32(l0)+184)
xC=KF^bg
dA=28
i2=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xC)>>(uint(k)%64))),dA))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xC),dA))
KG= *_i64(a,uint32(l0)+40)
xD=KG^be
rA=18
i3=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xD)>>(uint(k)%64))),rA))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xD),rA))
KH= *_i64(a,uint32(l0)+32)
xE=KH^bc
i4=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xE),rz))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xE)>>(uint(k)%64))),dy))
*_i64(a,uint32(b)+152)=i2^i3&(i4^J)
xF=KD^bd
rB=5
i5=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xF)>>(uint(k)%64))),rB))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xF),rB))
xG=KE^bf
i6=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xG),dw))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xG)>>(uint(k)%64))),int32(8)))
*_i64(a,uint32(b)+136)=i5^i2&(i6^J)
*_i64(a,uint32(b)+144)=i4&(i2^J)^i6
*_i64(a,uint32(b)+128)=i6&(i5^J)^i3
*_i64(a,uint32(b)+120)=i5&(i3^J)^i4
KI= *_i64(a,uint32(l0)+16)
KJ= *_i64(a,uint32(l0)+64)
KK= *_i64(a,uint32(l0)+112)
xH=KK^bc
rC=20
i7=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xH),int32(19)))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xH)>>(uint(k)%64))),rC))
KL= *_i64(a,uint32(l0)+168)
xI=KL^bd
i8=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xI)>>(uint(k)%64))),ai))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xI),ai))
KM= *_i64(a,uint32(l0)+120)
xJ=KM^be
i9=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xJ),rC))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xJ)>>(uint(k)%64))),rv))
*_i64(a,uint32(b)+176)=i7^i8&(i9^J)
xK=KJ^bg
ja=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xK),int32(27)))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xK)>>(uint(k)%64))),dA))
*_i64(a,uint32(b)+168)=ja^i9&(i7^J)
xL=KI^bf
jb=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xL)>>(uint(k)%64))),dz))<<(uint(k)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xL),dz))
*_i64(a,uint32(b)+160)=i7&(ja^J)^jb
*_i64(a,uint32(b)+192)=i8^ja&(jb^J)
*_i64(a,uint32(b)+184)=jb&(i8^J)^i9
rD=9
xM= *_i64(a,uint32(b)+192)
xN= *_i64(a,uint32(b)+144)
KN= *_i64(a,uint32(b)+184)
KO= *_i64(a,uint32(b)+104)
KP= *_i64(a,uint32(b)+64)
KQ= *_i64(a,uint32(b)+24)
jc=xN^(KN^(KO^(KP^KQ)))
xO= *_i64(a,uint32(b))
KR= *_i64(a,uint32(b)+160)
KS= *_i64(a,uint32(b)+120)
KT= *_i64(a,uint32(b)+40)
KU= *_i64(a,uint32(b)+80)
jd=xO^(KR^(KS^(KT^KU)))
l=32
aj=1
bh=jc^(jd<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jd)>>(uint(l)%64))),aj)))
xP=xM^bh
dB=7
je=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xP)>>(uint(l)%64))),dB))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xP),dB))
xQ= *_i64(a,uint32(b)+96)
KV= *_i64(a,uint32(b)+176)
KW= *_i64(a,uint32(b)+136)
KX= *_i64(a,uint32(b)+56)
KY= *_i64(a,uint32(b)+16)
jf=xQ^(KV^(KW^(KX^KY)))
bi=jf<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jf)>>(uint(l)%64))),aj))^jd
xR= *_i64(a,uint32(b)+48)
xS=bi^xR
cD=22
jg=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xS)>>(uint(l)%64))),cD))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xS),cD))
KZ= *_i64(a,uint32(b)+152)
K0= *_i64(a,uint32(b)+112)
K1= *_i64(a,uint32(b)+72)
K2= *_i64(a,uint32(b)+32)
jh=KZ^(K0^(K1^K2))^xM
K3= *_i64(a,uint32(b)+168)
K4= *_i64(a,uint32(b)+128)
K5= *_i64(a,uint32(b)+8)
K6= *_i64(a,uint32(b)+88)
ji=K3^(K4^(K5^K6))^xR
bj=jh^(ji<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ji)>>(uint(l)%64))),aj)))
jj=bj^xO
K= -1
*_i64(a,uint32(l0)+32)=je^jg&(jj^K)
bk=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jc)>>(uint(l)%64))),aj))|jc<<(uint(l)%64)^ji
xT=xQ^bk
rE=21
jk=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xT),rE))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xT)>>(uint(l)%64))),cD))
bl=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jh)>>(uint(l)%64))),aj))|jh<<(uint(l)%64)^jf
xU=xN^bl
dC=10
jl=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xU),dC))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xU)>>(uint(l)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=jk^je&(jl^K)
*_i64(a,uint32(l0)+8)=jl&(jk^K)^jg
*_i64(a,uint32(l0)+24)=jl^jj&(je^K)
rF=3
K7= *(*int64)(unsafe.Add(a,_consts[131]))
*_i64(a,uint32(l0))=K7^jk&(jg^K)^jj
K8= *_i64(a,uint32(b)+72)
K9= *_i64(a,uint32(b)+80)
La= *_i64(a,uint32(b)+128)
xV=La^bi
jm=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xV),cD))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xV)>>(uint(l)%64))),int32(23)))
Lb= *_i64(a,uint32(b)+24)
xW=Lb^bl
dD=14
jn=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xW)>>(uint(l)%64))),dD))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xW),dD))
Lc= *_i64(a,uint32(b)+176)
xX=Lc^bk
dE=31
jo=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xX),int32(30)))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xX)>>(uint(l)%64))),dE))
*_i64(a,uint32(l0)+64)=jm^jn&(jo^K)
xY=K9^bj
jp=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xY),aj))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xY)>>(uint(l)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=jp^jo&(jm^K)
xZ=K8^bh
jq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xZ)>>(uint(l)%64))),dC))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xZ),dC))
*_i64(a,uint32(l0)+48)=jm&(jp^K)^jq
*_i64(a,uint32(l0)+72)=jo^jq&(jn^K)
*_i64(a,uint32(l0)+40)=jp&(jq^K)^jn
Ld= *_i64(a,uint32(b)+152)
Le= *_i64(a,uint32(b)+104)
Lf= *_i64(a,uint32(b)+160)
x0=Lf^bj
jr=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x0)>>(uint(l)%64))),rD))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x0),rD))
Lg= *_i64(a,uint32(b)+56)
x1=Lg^bk
js=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x1)>>(uint(l)%64))),rF))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x1),rF))
Lh= *_i64(a,uint32(b)+8)
x2=Lh^bi
jt=x2<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x2)>>(uint(l)%64))),aj))
*_i64(a,uint32(l0)+112)=jr^js&(jt^K)
x3=Ld^bh
rG=4
ju=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x3)>>(uint(l)%64))),rG))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x3),rG))
x4=Le^bl
rH=13
jv=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x4),int32(12)))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x4)>>(uint(l)%64))),rH))
*_i64(a,uint32(l0)+88)=ju&(jv^K)^js
*_i64(a,uint32(l0)+104)=jt&(jr^K)^ju
*_i64(a,uint32(l0)+96)=jr&(ju^K)^jv
*_i64(a,uint32(l0)+80)=jv&(js^K)^jt
Li= *_i64(a,uint32(b)+88)
Lj= *_i64(a,uint32(b)+136)
Lk= *_i64(a,uint32(b)+184)
x5=Lk^bl
dF=28
jw=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x5)>>(uint(l)%64))),dF))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x5),dF))
Ll= *_i64(a,uint32(b)+40)
x6=Ll^bj
rI=18
jx=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x6)>>(uint(l)%64))),rI))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x6),rI))
Lm= *_i64(a,uint32(b)+32)
x7=Lm^bh
jy=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x7),rH))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x7)>>(uint(l)%64))),dD))
*_i64(a,uint32(l0)+152)=jw^jx&(jy^K)
x8=Li^bi
rJ=5
jz=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x8)>>(uint(l)%64))),rJ))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x8),rJ))
x9=Lj^bk
jA=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x9),dB))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x9)>>(uint(l)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=jz^jw&(jA^K)
*_i64(a,uint32(l0)+144)=jy&(jw^K)^jA
*_i64(a,uint32(l0)+128)=jA&(jz^K)^jx
*_i64(a,uint32(l0)+120)=jz&(jx^K)^jy
Ln= *_i64(a,uint32(b)+16)
Lo= *_i64(a,uint32(b)+64)
Lp= *_i64(a,uint32(b)+112)
ya=Lp^bh
rK=20
jB=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ya),int32(19)))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ya)>>(uint(l)%64))),rK))
Lq= *_i64(a,uint32(b)+168)
yb=Lq^bi
jC=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yb)>>(uint(l)%64))),aj))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yb),aj))
Lr= *_i64(a,uint32(b)+120)
yc=Lr^bj
jD=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yc),rK))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yc)>>(uint(l)%64))),rE))
*_i64(a,uint32(l0)+176)=jB^jC&(jD^K)
yd=Lo^bl
jE=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yd),int32(27)))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yd)>>(uint(l)%64))),dF))
*_i64(a,uint32(l0)+168)=jE^jD&(jB^K)
ye=Ln^bk
jF=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ye)>>(uint(l)%64))),dE))<<(uint(l)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ye),dE))
*_i64(a,uint32(l0)+160)=jB&(jE^K)^jF
*_i64(a,uint32(l0)+192)=jC^jE&(jF^K)
*_i64(a,uint32(l0)+184)=jF&(jC^K)^jD
dG=10
yf= *_i64(a,uint32(l0)+192)
yg= *_i64(a,uint32(l0)+144)
Ls= *_i64(a,uint32(l0)+184)
Lt= *_i64(a,uint32(l0)+104)
Lu= *_i64(a,uint32(l0)+64)
Lv= *_i64(a,uint32(l0)+24)
jG=yg^(Ls^(Lt^(Lu^Lv)))
yh= *_i64(a,uint32(l0))
Lw= *_i64(a,uint32(l0)+160)
Lx= *_i64(a,uint32(l0)+120)
Ly= *_i64(a,uint32(l0)+40)
Lz= *_i64(a,uint32(l0)+80)
jH=yh^(Lw^(Lx^(Ly^Lz)))
n=32
ak=1
bm=jG^(jH<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jH)>>(uint(n)%64))),ak)))
yi=yf^bm
dH=7
jI=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yi)>>(uint(n)%64))),dH))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yi),dH))
yj= *_i64(a,uint32(l0)+96)
LA= *_i64(a,uint32(l0)+176)
LB= *_i64(a,uint32(l0)+136)
LC= *_i64(a,uint32(l0)+56)
LD= *_i64(a,uint32(l0)+16)
jJ=yj^(LA^(LB^(LC^LD)))
bn=jJ<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jJ)>>(uint(n)%64))),ak))^jH
yk= *_i64(a,uint32(l0)+48)
yl=bn^yk
cE=22
jK=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yl)>>(uint(n)%64))),cE))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yl),cE))
LE= *_i64(a,uint32(l0)+152)
LF= *_i64(a,uint32(l0)+112)
LG= *_i64(a,uint32(l0)+72)
LH= *_i64(a,uint32(l0)+32)
jL=LE^(LF^(LG^LH))^yf
LI= *_i64(a,uint32(l0)+168)
LJ= *_i64(a,uint32(l0)+128)
LK= *_i64(a,uint32(l0)+8)
LL= *_i64(a,uint32(l0)+88)
jM=LI^(LJ^(LK^LL))^yk
bo=jL^(jM<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jM)>>(uint(n)%64))),ak)))
jN=bo^yh
L= -1
*_i64(a,uint32(b)+32)=jI^jK&(jN^L)
bp=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jG)>>(uint(n)%64))),ak))|jG<<(uint(n)%64)^jM
ym=yj^bp
rL=21
jO=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ym),rL))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ym)>>(uint(n)%64))),cE))
bq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jL)>>(uint(n)%64))),ak))|jL<<(uint(n)%64)^jJ
yn=yg^bq
jP=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yn),dG))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yn)>>(uint(n)%64))),int32(11)))
*_i64(a,uint32(b)+16)=jO^jI&(jP^L)
*_i64(a,uint32(b)+8)=jP&(jO^L)^jK
*_i64(a,uint32(b)+24)=jP^jN&(jI^L)
rM=3
LM= *(*int64)(unsafe.Add(a,_consts[132]))
*_i64(a,uint32(b))=LM^jO&(jK^L)^jN
LN= *_i64(a,uint32(l0)+72)
LO= *_i64(a,uint32(l0)+80)
LP= *_i64(a,uint32(l0)+128)
yo=LP^bn
jQ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yo),cE))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yo)>>(uint(n)%64))),int32(23)))
LQ= *_i64(a,uint32(l0)+24)
yp=LQ^bq
dI=14
jR=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yp)>>(uint(n)%64))),dI))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yp),dI))
LR= *_i64(a,uint32(l0)+176)
yq=LR^bp
dJ=31
jS=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yq),int32(30)))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yq)>>(uint(n)%64))),dJ))
*_i64(a,uint32(b)+64)=jQ^jR&(jS^L)
yr=LO^bo
jT=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yr),ak))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yr)>>(uint(n)%64))),int32(2)))
*_i64(a,uint32(b)+56)=jT^jS&(jQ^L)
ys=LN^bm
jU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ys)>>(uint(n)%64))),dG))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ys),dG))
*_i64(a,uint32(b)+48)=jQ&(jT^L)^jU
*_i64(a,uint32(b)+72)=jS^jU&(jR^L)
*_i64(a,uint32(b)+40)=jT&(jU^L)^jR
LS= *_i64(a,uint32(l0)+152)
LT= *_i64(a,uint32(l0)+104)
LU= *_i64(a,uint32(l0)+160)
yt=LU^bo
rN=9
jV=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yt)>>(uint(n)%64))),rN))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yt),rN))
LV= *_i64(a,uint32(l0)+56)
yu=LV^bp
jW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yu)>>(uint(n)%64))),rM))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yu),rM))
LW= *_i64(a,uint32(l0)+8)
yv=LW^bn
jX=yv<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yv)>>(uint(n)%64))),ak))
*_i64(a,uint32(b)+112)=jV^jW&(jX^L)
yw=LS^bm
rO=4
jY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yw)>>(uint(n)%64))),rO))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yw),rO))
yx=LT^bq
rP=13
jZ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yx),int32(12)))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yx)>>(uint(n)%64))),rP))
*_i64(a,uint32(b)+88)=jY&(jZ^L)^jW
*_i64(a,uint32(b)+104)=jX&(jV^L)^jY
*_i64(a,uint32(b)+96)=jV&(jY^L)^jZ
*_i64(a,uint32(b)+80)=jZ&(jW^L)^jX
LX= *_i64(a,uint32(l0)+88)
LY= *_i64(a,uint32(l0)+136)
LZ= *_i64(a,uint32(l0)+184)
yy=LZ^bq
dK=28
j0=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yy)>>(uint(n)%64))),dK))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yy),dK))
L0= *_i64(a,uint32(l0)+40)
yz=L0^bo
rQ=18
j1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yz)>>(uint(n)%64))),rQ))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yz),rQ))
L1= *_i64(a,uint32(l0)+32)
yA=L1^bm
j2=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yA),rP))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yA)>>(uint(n)%64))),dI))
*_i64(a,uint32(b)+152)=j0^j1&(j2^L)
yB=LX^bn
rR=5
j3=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yB)>>(uint(n)%64))),rR))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yB),rR))
yC=LY^bp
j4=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yC),dH))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yC)>>(uint(n)%64))),int32(8)))
*_i64(a,uint32(b)+136)=j3^j0&(j4^L)
*_i64(a,uint32(b)+144)=j2&(j0^L)^j4
*_i64(a,uint32(b)+128)=j4&(j3^L)^j1
*_i64(a,uint32(b)+120)=j3&(j1^L)^j2
L2= *_i64(a,uint32(l0)+16)
L3= *_i64(a,uint32(l0)+64)
L4= *_i64(a,uint32(l0)+112)
yD=L4^bm
rS=20
j5=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yD),int32(19)))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yD)>>(uint(n)%64))),rS))
L5= *_i64(a,uint32(l0)+168)
yE=L5^bn
j6=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yE)>>(uint(n)%64))),ak))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yE),ak))
L6= *_i64(a,uint32(l0)+120)
yF=L6^bo
j7=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yF),rS))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yF)>>(uint(n)%64))),rL))
*_i64(a,uint32(b)+176)=j5^j6&(j7^L)
yG=L3^bq
j8=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yG),int32(27)))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yG)>>(uint(n)%64))),dK))
*_i64(a,uint32(b)+168)=j8^j7&(j5^L)
yH=L2^bp
j9=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yH)>>(uint(n)%64))),dJ))<<(uint(n)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yH),dJ))
*_i64(a,uint32(b)+160)=j5&(j8^L)^j9
*_i64(a,uint32(b)+192)=j6^j8&(j9^L)
*_i64(a,uint32(b)+184)=j9&(j6^L)^j7
yI= *_i64(a,uint32(b)+192)
yJ= *_i64(a,uint32(b)+144)
L7= *_i64(a,uint32(b)+184)
L8= *_i64(a,uint32(b)+104)
L9= *_i64(a,uint32(b)+64)
Ma= *_i64(a,uint32(b)+24)
ka=yJ^(L7^(L8^(L9^Ma)))
yK= *_i64(a,uint32(b))
Mb= *_i64(a,uint32(b)+160)
Mc= *_i64(a,uint32(b)+120)
Md= *_i64(a,uint32(b)+40)
Me= *_i64(a,uint32(b)+80)
kb=yK^(Mb^(Mc^(Md^Me)))
o=32
al=1
br=ka^(kb<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kb)>>(uint(o)%64))),al)))
yL=yI^br
dL=7
kc=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yL)>>(uint(o)%64))),dL))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yL),dL))
yM= *_i64(a,uint32(b)+96)
Mf= *_i64(a,uint32(b)+176)
Mg= *_i64(a,uint32(b)+136)
Mh= *_i64(a,uint32(b)+56)
Mi= *_i64(a,uint32(b)+16)
kd=yM^(Mf^(Mg^(Mh^Mi)))
bs=kd<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kd)>>(uint(o)%64))),al))^kb
yN= *_i64(a,uint32(b)+48)
yO=bs^yN
cF=22
ke=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yO)>>(uint(o)%64))),cF))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yO),cF))
Mj= *_i64(a,uint32(b)+152)
Mk= *_i64(a,uint32(b)+112)
Ml= *_i64(a,uint32(b)+72)
Mm= *_i64(a,uint32(b)+32)
kf=Mj^(Mk^(Ml^Mm))^yI
Mn= *_i64(a,uint32(b)+168)
Mo= *_i64(a,uint32(b)+128)
Mp= *_i64(a,uint32(b)+8)
Mq= *_i64(a,uint32(b)+88)
kg=Mn^(Mo^(Mp^Mq))^yN
bt=kf^(kg<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kg)>>(uint(o)%64))),al)))
kh=bt^yK
N= -1
*_i64(a,uint32(l0)+32)=kc^ke&(kh^N)
bu=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ka)>>(uint(o)%64))),al))|ka<<(uint(o)%64)^kg
yP=yM^bu
rT=21
ki=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yP),rT))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yP)>>(uint(o)%64))),cF))
bv=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kf)>>(uint(o)%64))),al))|kf<<(uint(o)%64)^kd
yQ=yJ^bv
dM=10
kj=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yQ),dM))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yQ)>>(uint(o)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=ki^kc&(kj^N)
*_i64(a,uint32(l0)+8)=kj&(ki^N)^ke
*_i64(a,uint32(l0)+24)=kj^kh&(kc^N)
rU=3
Mr= *(*int64)(unsafe.Add(a,_consts[133]))
*_i64(a,uint32(l0))=Mr^ki&(ke^N)^kh
Ms= *_i64(a,uint32(b)+72)
Mt= *_i64(a,uint32(b)+80)
Mu= *_i64(a,uint32(b)+128)
yR=Mu^bs
kk=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yR),cF))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yR)>>(uint(o)%64))),int32(23)))
Mv= *_i64(a,uint32(b)+24)
yS=Mv^bv
dN=14
kl=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yS)>>(uint(o)%64))),dN))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yS),dN))
Mw= *_i64(a,uint32(b)+176)
yT=Mw^bu
dO=31
km=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yT),int32(30)))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yT)>>(uint(o)%64))),dO))
*_i64(a,uint32(l0)+64)=kk^kl&(km^N)
yU=Mt^bt
kn=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yU),al))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yU)>>(uint(o)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=kn^km&(kk^N)
yV=Ms^br
ko=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yV)>>(uint(o)%64))),dM))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yV),dM))
*_i64(a,uint32(l0)+48)=kk&(kn^N)^ko
*_i64(a,uint32(l0)+72)=km^ko&(kl^N)
*_i64(a,uint32(l0)+40)=kn&(ko^N)^kl
Mx= *_i64(a,uint32(b)+152)
My= *_i64(a,uint32(b)+104)
Mz= *_i64(a,uint32(b)+160)
yW=Mz^bt
rV=9
kp=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yW)>>(uint(o)%64))),rV))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yW),rV))
MA= *_i64(a,uint32(b)+56)
yX=MA^bu
kq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yX)>>(uint(o)%64))),rU))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yX),rU))
MB= *_i64(a,uint32(b)+8)
yY=MB^bs
kr=yY<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yY)>>(uint(o)%64))),al))
*_i64(a,uint32(l0)+112)=kp^kq&(kr^N)
yZ=Mx^br
rW=4
ks=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yZ)>>(uint(o)%64))),rW))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yZ),rW))
y0=My^bv
rX=13
kt=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y0),int32(12)))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y0)>>(uint(o)%64))),rX))
*_i64(a,uint32(l0)+88)=ks&(kt^N)^kq
*_i64(a,uint32(l0)+104)=kr&(kp^N)^ks
*_i64(a,uint32(l0)+96)=kp&(ks^N)^kt
*_i64(a,uint32(l0)+80)=kt&(kq^N)^kr
MC= *_i64(a,uint32(b)+88)
MD= *_i64(a,uint32(b)+136)
ME= *_i64(a,uint32(b)+184)
y1=ME^bv
dP=28
ku=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y1)>>(uint(o)%64))),dP))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y1),dP))
MF= *_i64(a,uint32(b)+40)
y2=MF^bt
rY=18
kv=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y2)>>(uint(o)%64))),rY))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y2),rY))
MG= *_i64(a,uint32(b)+32)
y3=MG^br
kw=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y3),rX))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y3)>>(uint(o)%64))),dN))
*_i64(a,uint32(l0)+152)=ku^kv&(kw^N)
y4=MC^bs
rZ=5
kx=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y4)>>(uint(o)%64))),rZ))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y4),rZ))
y5=MD^bu
ky=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y5),dL))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y5)>>(uint(o)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=kx^ku&(ky^N)
*_i64(a,uint32(l0)+144)=kw&(ku^N)^ky
*_i64(a,uint32(l0)+128)=ky&(kx^N)^kv
*_i64(a,uint32(l0)+120)=kx&(kv^N)^kw
MH= *_i64(a,uint32(b)+16)
MI= *_i64(a,uint32(b)+64)
MJ= *_i64(a,uint32(b)+112)
y6=MJ^br
r0=20
kz=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y6),int32(19)))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y6)>>(uint(o)%64))),r0))
MK= *_i64(a,uint32(b)+168)
y7=MK^bs
kA=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y7)>>(uint(o)%64))),al))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y7),al))
ML= *_i64(a,uint32(b)+120)
y8=ML^bt
kB=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y8),r0))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y8)>>(uint(o)%64))),rT))
*_i64(a,uint32(l0)+176)=kz^kA&(kB^N)
y9=MI^bv
kC=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y9),int32(27)))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y9)>>(uint(o)%64))),dP))
*_i64(a,uint32(l0)+168)=kC^kB&(kz^N)
za=MH^bu
kD=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(za)>>(uint(o)%64))),dO))<<(uint(o)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(za),dO))
*_i64(a,uint32(l0)+160)=kz&(kC^N)^kD
*_i64(a,uint32(l0)+192)=kA^kC&(kD^N)
*_i64(a,uint32(l0)+184)=kD&(kA^N)^kB
zb= *_i64(a,uint32(l0)+192)
zc= *_i64(a,uint32(l0)+144)
MM= *_i64(a,uint32(l0)+184)
MN= *_i64(a,uint32(l0)+104)
MO= *_i64(a,uint32(l0)+64)
MP= *_i64(a,uint32(l0)+24)
kE=zc^(MM^(MN^(MO^MP)))
zd= *_i64(a,uint32(l0))
MQ= *_i64(a,uint32(l0)+160)
MR= *_i64(a,uint32(l0)+120)
MS= *_i64(a,uint32(l0)+40)
MT= *_i64(a,uint32(l0)+80)
kF=zd^(MQ^(MR^(MS^MT)))
p=32
am=1
bw=kE^(kF<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kF)>>(uint(p)%64))),am)))
ze=zb^bw
dQ=7
kG=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ze)>>(uint(p)%64))),dQ))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ze),dQ))
zf= *_i64(a,uint32(l0)+96)
MU= *_i64(a,uint32(l0)+176)
MV= *_i64(a,uint32(l0)+136)
MW= *_i64(a,uint32(l0)+56)
MX= *_i64(a,uint32(l0)+16)
kH=zf^(MU^(MV^(MW^MX)))
bx=kH<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kH)>>(uint(p)%64))),am))^kF
zg= *_i64(a,uint32(l0)+48)
zh=bx^zg
cG=22
kI=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zh)>>(uint(p)%64))),cG))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zh),cG))
MY= *_i64(a,uint32(l0)+152)
MZ= *_i64(a,uint32(l0)+112)
M0= *_i64(a,uint32(l0)+72)
M1= *_i64(a,uint32(l0)+32)
kJ=MY^(MZ^(M0^M1))^zb
M2= *_i64(a,uint32(l0)+168)
M3= *_i64(a,uint32(l0)+128)
M4= *_i64(a,uint32(l0)+8)
M5= *_i64(a,uint32(l0)+88)
kK=M2^(M3^(M4^M5))^zg
by=kJ^(kK<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kK)>>(uint(p)%64))),am)))
kL=by^zd
O= -1
*_i64(a,uint32(b)+32)=kG^kI&(kL^O)
bz=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kE)>>(uint(p)%64))),am))|kE<<(uint(p)%64)^kK
zi=zf^bz
r1=21
kM=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zi),r1))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zi)>>(uint(p)%64))),cG))
bA=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kJ)>>(uint(p)%64))),am))|kJ<<(uint(p)%64)^kH
zj=zc^bA
dR=10
kN=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zj),dR))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zj)>>(uint(p)%64))),int32(11)))
*_i64(a,uint32(b)+16)=kM^kG&(kN^O)
*_i64(a,uint32(b)+8)=kN&(kM^O)^kI
*_i64(a,uint32(b)+24)=kN^kL&(kG^O)
r2=3
M6= *(*int64)(unsafe.Add(a,_consts[134]))
*_i64(a,uint32(b))=M6^kM&(kI^O)^kL
M7= *_i64(a,uint32(l0)+72)
M8= *_i64(a,uint32(l0)+80)
M9= *_i64(a,uint32(l0)+128)
zk=M9^bx
kO=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zk),cG))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zk)>>(uint(p)%64))),int32(23)))
Na= *_i64(a,uint32(l0)+24)
zl=Na^bA
dS=14
kP=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zl)>>(uint(p)%64))),dS))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zl),dS))
Nb= *_i64(a,uint32(l0)+176)
zm=Nb^bz
dT=31
kQ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zm),int32(30)))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zm)>>(uint(p)%64))),dT))
*_i64(a,uint32(b)+64)=kO^kP&(kQ^O)
zn=M8^by
kR=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zn),am))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zn)>>(uint(p)%64))),int32(2)))
*_i64(a,uint32(b)+56)=kR^kQ&(kO^O)
zo=M7^bw
kS=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zo)>>(uint(p)%64))),dR))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zo),dR))
*_i64(a,uint32(b)+48)=kO&(kR^O)^kS
*_i64(a,uint32(b)+72)=kQ^kS&(kP^O)
*_i64(a,uint32(b)+40)=kR&(kS^O)^kP
Nc= *_i64(a,uint32(l0)+152)
Nd= *_i64(a,uint32(l0)+104)
Ne= *_i64(a,uint32(l0)+160)
zp=Ne^by
r3=9
kT=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zp)>>(uint(p)%64))),r3))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zp),r3))
Nf= *_i64(a,uint32(l0)+56)
zq=Nf^bz
kU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zq)>>(uint(p)%64))),r2))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zq),r2))
Ng= *_i64(a,uint32(l0)+8)
zr=Ng^bx
kV=zr<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zr)>>(uint(p)%64))),am))
*_i64(a,uint32(b)+112)=kT^kU&(kV^O)
zs=Nc^bw
r4=4
kW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zs)>>(uint(p)%64))),r4))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zs),r4))
zt=Nd^bA
r5=13
kX=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zt),int32(12)))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zt)>>(uint(p)%64))),r5))
*_i64(a,uint32(b)+88)=kW&(kX^O)^kU
*_i64(a,uint32(b)+104)=kV&(kT^O)^kW
*_i64(a,uint32(b)+96)=kT&(kW^O)^kX
*_i64(a,uint32(b)+80)=kX&(kU^O)^kV
Nh= *_i64(a,uint32(l0)+88)
Ni= *_i64(a,uint32(l0)+136)
Nj= *_i64(a,uint32(l0)+184)
zu=Nj^bA
dU=28
kY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zu)>>(uint(p)%64))),dU))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zu),dU))
Nk= *_i64(a,uint32(l0)+40)
zv=Nk^by
r6=18
kZ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zv)>>(uint(p)%64))),r6))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zv),r6))
Nl= *_i64(a,uint32(l0)+32)
zw=Nl^bw
k0=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zw),r5))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zw)>>(uint(p)%64))),dS))
*_i64(a,uint32(b)+152)=kY^kZ&(k0^O)
zx=Nh^bx
r7=5
k1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zx)>>(uint(p)%64))),r7))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zx),r7))
zy=Ni^bz
k2=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zy),dQ))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zy)>>(uint(p)%64))),int32(8)))
*_i64(a,uint32(b)+136)=k1^kY&(k2^O)
*_i64(a,uint32(b)+144)=k0&(kY^O)^k2
*_i64(a,uint32(b)+128)=k2&(k1^O)^kZ
*_i64(a,uint32(b)+120)=k1&(kZ^O)^k0
Nm= *_i64(a,uint32(l0)+16)
Nn= *_i64(a,uint32(l0)+64)
No= *_i64(a,uint32(l0)+112)
zz=No^bw
r8=20
k3=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zz),int32(19)))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zz)>>(uint(p)%64))),r8))
Np= *_i64(a,uint32(l0)+168)
zA=Np^bx
k4=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zA)>>(uint(p)%64))),am))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zA),am))
Nq= *_i64(a,uint32(l0)+120)
zB=Nq^by
k5=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zB),r8))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zB)>>(uint(p)%64))),r1))
*_i64(a,uint32(b)+176)=k3^k4&(k5^O)
zC=Nn^bA
k6=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zC),int32(27)))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zC)>>(uint(p)%64))),dU))
*_i64(a,uint32(b)+168)=k6^k5&(k3^O)
zD=Nm^bz
k7=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zD)>>(uint(p)%64))),dT))<<(uint(p)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zD),dT))
*_i64(a,uint32(b)+160)=k3&(k6^O)^k7
*_i64(a,uint32(b)+192)=k4^k6&(k7^O)
*_i64(a,uint32(b)+184)=k7&(k4^O)^k5
r9=13
zE= *_i64(a,uint32(b)+192)
zF= *_i64(a,uint32(b)+144)
Nr= *_i64(a,uint32(b)+184)
Ns= *_i64(a,uint32(b)+104)
Nt= *_i64(a,uint32(b)+64)
Nu= *_i64(a,uint32(b)+24)
k8=zF^(Nr^(Ns^(Nt^Nu)))
zG= *_i64(a,uint32(b))
Nv= *_i64(a,uint32(b)+160)
Nw= *_i64(a,uint32(b)+120)
Nx= *_i64(a,uint32(b)+40)
Ny= *_i64(a,uint32(b)+80)
k9=zG^(Nv^(Nw^(Nx^Ny)))
q=32
an=1
bB=k8^(k9<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(k9)>>(uint(q)%64))),an)))
zH=zE^bB
dV=7
la=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zH)>>(uint(q)%64))),dV))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zH),dV))
zI= *_i64(a,uint32(b)+96)
Nz= *_i64(a,uint32(b)+176)
NA= *_i64(a,uint32(b)+136)
NB= *_i64(a,uint32(b)+56)
NC= *_i64(a,uint32(b)+16)
lb=zI^(Nz^(NA^(NB^NC)))
bC=lb<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lb)>>(uint(q)%64))),an))^k9
zJ= *_i64(a,uint32(b)+48)
zK=bC^zJ
cH=22
lc=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zK)>>(uint(q)%64))),cH))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zK),cH))
ND= *_i64(a,uint32(b)+152)
NE= *_i64(a,uint32(b)+112)
NF= *_i64(a,uint32(b)+72)
NG= *_i64(a,uint32(b)+32)
ld=ND^(NE^(NF^NG))^zE
NH= *_i64(a,uint32(b)+168)
NI= *_i64(a,uint32(b)+128)
NJ= *_i64(a,uint32(b)+8)
NK= *_i64(a,uint32(b)+88)
le=NH^(NI^(NJ^NK))^zJ
bD=ld^(le<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(le)>>(uint(q)%64))),an)))
lf=bD^zG
P= -1
*_i64(a,uint32(l0)+32)=la^lc&(lf^P)
bE=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(k8)>>(uint(q)%64))),an))|k8<<(uint(q)%64)^le
zL=zI^bE
sa=21
lg=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zL),sa))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zL)>>(uint(q)%64))),cH))
bF=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ld)>>(uint(q)%64))),an))|ld<<(uint(q)%64)^lb
zM=zF^bF
dW=10
lh=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zM),dW))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zM)>>(uint(q)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=lg^la&(lh^P)
*_i64(a,uint32(l0)+8)=lh&(lg^P)^lc
*_i64(a,uint32(l0)+24)=lh^lf&(la^P)
sb=3
NL= *(*int64)(unsafe.Add(a,_consts[135]))
*_i64(a,uint32(l0))=NL^lg&(lc^P)^lf
NM= *_i64(a,uint32(b)+72)
NN= *_i64(a,uint32(b)+80)
NO= *_i64(a,uint32(b)+128)
zN=NO^bC
li=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zN),cH))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zN)>>(uint(q)%64))),int32(23)))
NP= *_i64(a,uint32(b)+24)
zO=NP^bF
dX=14
lj=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zO)>>(uint(q)%64))),dX))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zO),dX))
NQ= *_i64(a,uint32(b)+176)
zP=NQ^bE
dY=31
lk=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zP),int32(30)))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zP)>>(uint(q)%64))),dY))
*_i64(a,uint32(l0)+64)=li^lj&(lk^P)
zQ=NN^bD
ll=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zQ),an))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zQ)>>(uint(q)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=ll^lk&(li^P)
zR=NM^bB
lm=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zR)>>(uint(q)%64))),dW))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zR),dW))
*_i64(a,uint32(l0)+48)=li&(ll^P)^lm
*_i64(a,uint32(l0)+72)=lk^lm&(lj^P)
*_i64(a,uint32(l0)+40)=ll&(lm^P)^lj
NR= *_i64(a,uint32(b)+152)
NS= *_i64(a,uint32(b)+104)
NT= *_i64(a,uint32(b)+160)
zS=NT^bD
sc=9
ln=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zS)>>(uint(q)%64))),sc))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zS),sc))
NU= *_i64(a,uint32(b)+56)
zT=NU^bE
lo=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zT)>>(uint(q)%64))),sb))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zT),sb))
NV= *_i64(a,uint32(b)+8)
zU=NV^bC
lp=zU<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zU)>>(uint(q)%64))),an))
*_i64(a,uint32(l0)+112)=ln^lo&(lp^P)
zV=NR^bB
sd=4
lq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zV)>>(uint(q)%64))),sd))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zV),sd))
zW=NS^bF
lr=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zW),int32(12)))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zW)>>(uint(q)%64))),r9))
*_i64(a,uint32(l0)+88)=lq&(lr^P)^lo
*_i64(a,uint32(l0)+104)=lp&(ln^P)^lq
*_i64(a,uint32(l0)+96)=ln&(lq^P)^lr
*_i64(a,uint32(l0)+80)=lr&(lo^P)^lp
NW= *_i64(a,uint32(b)+88)
NX= *_i64(a,uint32(b)+136)
NY= *_i64(a,uint32(b)+184)
zX=NY^bF
dZ=28
ls=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zX)>>(uint(q)%64))),dZ))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zX),dZ))
NZ= *_i64(a,uint32(b)+40)
zY=NZ^bD
se=18
lt=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zY)>>(uint(q)%64))),se))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zY),se))
N0= *_i64(a,uint32(b)+32)
zZ=N0^bB
lu=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zZ),r9))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zZ)>>(uint(q)%64))),dX))
*_i64(a,uint32(l0)+152)=ls^lt&(lu^P)
z0=NW^bC
sf=5
lv=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z0)>>(uint(q)%64))),sf))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z0),sf))
z1=NX^bE
lw=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z1),dV))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z1)>>(uint(q)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=lv^ls&(lw^P)
*_i64(a,uint32(l0)+144)=lu&(ls^P)^lw
*_i64(a,uint32(l0)+128)=lw&(lv^P)^lt
*_i64(a,uint32(l0)+120)=lv&(lt^P)^lu
N1= *_i64(a,uint32(b)+16)
N2= *_i64(a,uint32(b)+64)
N3= *_i64(a,uint32(b)+112)
z2=N3^bB
sg=20
lx=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z2),int32(19)))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z2)>>(uint(q)%64))),sg))
N4= *_i64(a,uint32(b)+168)
z3=N4^bC
ly=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z3)>>(uint(q)%64))),an))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z3),an))
N5= *_i64(a,uint32(b)+120)
z4=N5^bD
lz=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z4),sg))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z4)>>(uint(q)%64))),sa))
*_i64(a,uint32(l0)+176)=lx^ly&(lz^P)
z5=N2^bF
lA=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z5),int32(27)))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z5)>>(uint(q)%64))),dZ))
*_i64(a,uint32(l0)+168)=lA^lz&(lx^P)
z6=N1^bE
lB=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z6)>>(uint(q)%64))),dY))<<(uint(q)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z6),dY))
*_i64(a,uint32(l0)+160)=lx&(lA^P)^lB
*_i64(a,uint32(l0)+192)=ly^lA&(lB^P)
*_i64(a,uint32(l0)+184)=lB&(ly^P)^lz
d0=14
z7= *_i64(a,uint32(l0)+192)
z8= *_i64(a,uint32(l0)+144)
N6= *_i64(a,uint32(l0)+184)
N7= *_i64(a,uint32(l0)+104)
N8= *_i64(a,uint32(l0)+64)
N9= *_i64(a,uint32(l0)+24)
lC=z8^(N6^(N7^(N8^N9)))
z9= *_i64(a,uint32(l0))
Oa= *_i64(a,uint32(l0)+160)
Ob= *_i64(a,uint32(l0)+120)
Oc= *_i64(a,uint32(l0)+40)
Od= *_i64(a,uint32(l0)+80)
lD=z9^(Oa^(Ob^(Oc^Od)))
r=32
ao=1
bG=lC^(lD<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lD)>>(uint(r)%64))),ao)))
Aa=z7^bG
d1=7
lE=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Aa)>>(uint(r)%64))),d1))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Aa),d1))
Ab= *_i64(a,uint32(l0)+96)
Oe= *_i64(a,uint32(l0)+176)
Of= *_i64(a,uint32(l0)+136)
Og= *_i64(a,uint32(l0)+56)
Oh= *_i64(a,uint32(l0)+16)
lF=Ab^(Oe^(Of^(Og^Oh)))
bH=lF<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lF)>>(uint(r)%64))),ao))^lD
Ac= *_i64(a,uint32(l0)+48)
Ad=bH^Ac
cI=22
lG=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ad)>>(uint(r)%64))),cI))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ad),cI))
Oi= *_i64(a,uint32(l0)+152)
Oj= *_i64(a,uint32(l0)+112)
Ok= *_i64(a,uint32(l0)+72)
Ol= *_i64(a,uint32(l0)+32)
lH=Oi^(Oj^(Ok^Ol))^z7
Om= *_i64(a,uint32(l0)+168)
On= *_i64(a,uint32(l0)+128)
Oo= *_i64(a,uint32(l0)+8)
Op= *_i64(a,uint32(l0)+88)
lI=Om^(On^(Oo^Op))^Ac
bI=lH^(lI<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lI)>>(uint(r)%64))),ao)))
lJ=bI^z9
Q= -1
*_i64(a,uint32(b)+32)=lE^lG&(lJ^Q)
bJ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lC)>>(uint(r)%64))),ao))|lC<<(uint(r)%64)^lI
Ae=Ab^bJ
sh=21
lK=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ae),sh))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ae)>>(uint(r)%64))),cI))
bK=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lH)>>(uint(r)%64))),ao))|lH<<(uint(r)%64)^lF
Af=z8^bK
d2=10
lL=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Af),d2))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Af)>>(uint(r)%64))),int32(11)))
*_i64(a,uint32(b)+16)=lK^lE&(lL^Q)
*_i64(a,uint32(b)+8)=lL&(lK^Q)^lG
*_i64(a,uint32(b)+24)=lL^lJ&(lE^Q)
si=3
Oq= *(*int64)(unsafe.Add(a,_consts[136]))
*_i64(a,uint32(b))=Oq^lK&(lG^Q)^lJ
Or= *_i64(a,uint32(l0)+72)
Os= *_i64(a,uint32(l0)+80)
Ot= *_i64(a,uint32(l0)+128)
Ag=Ot^bH
lM=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ag),cI))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ag)>>(uint(r)%64))),int32(23)))
Ou= *_i64(a,uint32(l0)+24)
Ah=Ou^bK
lN=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ah)>>(uint(r)%64))),d0))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ah),d0))
Ov= *_i64(a,uint32(l0)+176)
Ai=Ov^bJ
d3=31
lO=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ai),int32(30)))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ai)>>(uint(r)%64))),d3))
*_i64(a,uint32(b)+64)=lM^lN&(lO^Q)
Aj=Os^bI
lP=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Aj),ao))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Aj)>>(uint(r)%64))),int32(2)))
*_i64(a,uint32(b)+56)=lP^lO&(lM^Q)
Ak=Or^bG
lQ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ak)>>(uint(r)%64))),d2))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ak),d2))
*_i64(a,uint32(b)+48)=lM&(lP^Q)^lQ
*_i64(a,uint32(b)+72)=lO^lQ&(lN^Q)
*_i64(a,uint32(b)+40)=lP&(lQ^Q)^lN
Ow= *_i64(a,uint32(l0)+152)
Ox= *_i64(a,uint32(l0)+104)
Oy= *_i64(a,uint32(l0)+160)
Al=Oy^bI
sj=9
lR=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Al)>>(uint(r)%64))),sj))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Al),sj))
Oz= *_i64(a,uint32(l0)+56)
Am=Oz^bJ
lS=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Am)>>(uint(r)%64))),si))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Am),si))
OA= *_i64(a,uint32(l0)+8)
An=OA^bH
lT=An<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(An)>>(uint(r)%64))),ao))
*_i64(a,uint32(b)+112)=lR^lS&(lT^Q)
Ao=Ow^bG
sk=4
lU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ao)>>(uint(r)%64))),sk))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ao),sk))
Ap=Ox^bK
sl=13
lV=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ap),int32(12)))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ap)>>(uint(r)%64))),sl))
*_i64(a,uint32(b)+88)=lU&(lV^Q)^lS
*_i64(a,uint32(b)+104)=lT&(lR^Q)^lU
*_i64(a,uint32(b)+96)=lR&(lU^Q)^lV
*_i64(a,uint32(b)+80)=lV&(lS^Q)^lT
OB= *_i64(a,uint32(l0)+88)
OC= *_i64(a,uint32(l0)+136)
OD= *_i64(a,uint32(l0)+184)
Aq=OD^bK
d4=28
lW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Aq)>>(uint(r)%64))),d4))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Aq),d4))
OE= *_i64(a,uint32(l0)+40)
Ar=OE^bI
sm=18
lX=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ar)>>(uint(r)%64))),sm))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ar),sm))
OF= *_i64(a,uint32(l0)+32)
As=OF^bG
lY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(As),sl))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(As)>>(uint(r)%64))),d0))
*_i64(a,uint32(b)+152)=lW^lX&(lY^Q)
At=OB^bH
sn=5
lZ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(At)>>(uint(r)%64))),sn))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(At),sn))
Au=OC^bJ
l1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Au),d1))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Au)>>(uint(r)%64))),int32(8)))
*_i64(a,uint32(b)+136)=lZ^lW&(l1^Q)
*_i64(a,uint32(b)+144)=lY&(lW^Q)^l1
*_i64(a,uint32(b)+128)=l1&(lZ^Q)^lX
*_i64(a,uint32(b)+120)=lZ&(lX^Q)^lY
OG= *_i64(a,uint32(l0)+16)
OH= *_i64(a,uint32(l0)+64)
OI= *_i64(a,uint32(l0)+112)
Av=OI^bG
so=20
l2=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Av),int32(19)))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Av)>>(uint(r)%64))),so))
OJ= *_i64(a,uint32(l0)+168)
Aw=OJ^bH
l3=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Aw)>>(uint(r)%64))),ao))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Aw),ao))
OK= *_i64(a,uint32(l0)+120)
Ax=OK^bI
l4=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ax),so))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ax)>>(uint(r)%64))),sh))
*_i64(a,uint32(b)+176)=l2^l3&(l4^Q)
Ay=OH^bK
l5=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ay),int32(27)))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ay)>>(uint(r)%64))),d4))
*_i64(a,uint32(b)+168)=l5^l4&(l2^Q)
Az=OG^bJ
l6=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Az)>>(uint(r)%64))),d3))<<(uint(r)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Az),d3))
*_i64(a,uint32(b)+160)=l2&(l5^Q)^l6
*_i64(a,uint32(b)+192)=l3^l5&(l6^Q)
*_i64(a,uint32(b)+184)=l6&(l3^Q)^l4
AA= *_i64(a,uint32(b)+192)
AB= *_i64(a,uint32(b)+144)
OL= *_i64(a,uint32(b)+184)
OM= *_i64(a,uint32(b)+104)
ON= *_i64(a,uint32(b)+64)
OO= *_i64(a,uint32(b)+24)
l7=AB^(OL^(OM^(ON^OO)))
AC= *_i64(a,uint32(b))
OP= *_i64(a,uint32(b)+160)
OQ= *_i64(a,uint32(b)+120)
OR= *_i64(a,uint32(b)+40)
OS= *_i64(a,uint32(b)+80)
l8=AC^(OP^(OQ^(OR^OS)))
s=32
ap=1
bL=l7^(l8<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(l8)>>(uint(s)%64))),ap)))
AD=AA^bL
d5=7
l9=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AD)>>(uint(s)%64))),d5))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AD),d5))
AE= *_i64(a,uint32(b)+96)
OT= *_i64(a,uint32(b)+176)
OU= *_i64(a,uint32(b)+136)
OV= *_i64(a,uint32(b)+56)
OW= *_i64(a,uint32(b)+16)
ma=AE^(OT^(OU^(OV^OW)))
bM=ma<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ma)>>(uint(s)%64))),ap))^l8
AF= *_i64(a,uint32(b)+48)
AG=bM^AF
cJ=22
mb=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AG)>>(uint(s)%64))),cJ))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AG),cJ))
OX= *_i64(a,uint32(b)+152)
OY= *_i64(a,uint32(b)+112)
OZ= *_i64(a,uint32(b)+72)
O0= *_i64(a,uint32(b)+32)
mc=OX^(OY^(OZ^O0))^AA
O1= *_i64(a,uint32(b)+168)
O2= *_i64(a,uint32(b)+128)
O3= *_i64(a,uint32(b)+8)
O4= *_i64(a,uint32(b)+88)
md=O1^(O2^(O3^O4))^AF
bN=mc^(md<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(md)>>(uint(s)%64))),ap)))
me=bN^AC
R= -1
*_i64(a,uint32(l0)+32)=l9^mb&(me^R)
bO=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(l7)>>(uint(s)%64))),ap))|l7<<(uint(s)%64)^md
AH=AE^bO
sp=21
mf=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AH),sp))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AH)>>(uint(s)%64))),cJ))
bP=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mc)>>(uint(s)%64))),ap))|mc<<(uint(s)%64)^ma
AI=AB^bP
d6=10
mg=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AI),d6))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AI)>>(uint(s)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=mf^l9&(mg^R)
*_i64(a,uint32(l0)+8)=mg&(mf^R)^mb
*_i64(a,uint32(l0)+24)=mg^me&(l9^R)
sq=3
O5= *(*int64)(unsafe.Add(a,_consts[137]))
*_i64(a,uint32(l0))=O5^mf&(mb^R)^me
O6= *_i64(a,uint32(b)+72)
O7= *_i64(a,uint32(b)+80)
O8= *_i64(a,uint32(b)+128)
AJ=O8^bM
mh=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AJ),cJ))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AJ)>>(uint(s)%64))),int32(23)))
O9= *_i64(a,uint32(b)+24)
AK=O9^bP
d7=14
mi=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AK)>>(uint(s)%64))),d7))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AK),d7))
Pa= *_i64(a,uint32(b)+176)
AL=Pa^bO
d8=31
mj=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AL),int32(30)))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AL)>>(uint(s)%64))),d8))
*_i64(a,uint32(l0)+64)=mh^mi&(mj^R)
AM=O7^bN
mk=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AM),ap))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AM)>>(uint(s)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=mk^mj&(mh^R)
AN=O6^bL
ml=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AN)>>(uint(s)%64))),d6))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AN),d6))
*_i64(a,uint32(l0)+48)=mh&(mk^R)^ml
*_i64(a,uint32(l0)+72)=mj^ml&(mi^R)
*_i64(a,uint32(l0)+40)=mk&(ml^R)^mi
Pb= *_i64(a,uint32(b)+152)
Pc= *_i64(a,uint32(b)+104)
Pd= *_i64(a,uint32(b)+160)
AO=Pd^bN
sr=9
mm=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AO)>>(uint(s)%64))),sr))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AO),sr))
Pe= *_i64(a,uint32(b)+56)
AP=Pe^bO
mn=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AP)>>(uint(s)%64))),sq))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AP),sq))
Pf= *_i64(a,uint32(b)+8)
AQ=Pf^bM
mo=AQ<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AQ)>>(uint(s)%64))),ap))
*_i64(a,uint32(l0)+112)=mm^mn&(mo^R)
AR=Pb^bL
ss=4
mp=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AR)>>(uint(s)%64))),ss))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AR),ss))
AS=Pc^bP
st=13
mq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AS),int32(12)))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AS)>>(uint(s)%64))),st))
*_i64(a,uint32(l0)+88)=mp&(mq^R)^mn
*_i64(a,uint32(l0)+104)=mo&(mm^R)^mp
*_i64(a,uint32(l0)+96)=mm&(mp^R)^mq
*_i64(a,uint32(l0)+80)=mq&(mn^R)^mo
Pg= *_i64(a,uint32(b)+88)
Ph= *_i64(a,uint32(b)+136)
Pi= *_i64(a,uint32(b)+184)
AT=Pi^bP
d9=28
mr=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AT)>>(uint(s)%64))),d9))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AT),d9))
Pj= *_i64(a,uint32(b)+40)
AU=Pj^bN
su=18
ms=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AU)>>(uint(s)%64))),su))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AU),su))
Pk= *_i64(a,uint32(b)+32)
AV=Pk^bL
mt=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AV),st))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AV)>>(uint(s)%64))),d7))
*_i64(a,uint32(l0)+152)=mr^ms&(mt^R)
AW=Pg^bM
sv=5
mu=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AW)>>(uint(s)%64))),sv))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AW),sv))
AX=Ph^bO
mv=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AX),d5))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AX)>>(uint(s)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=mu^mr&(mv^R)
*_i64(a,uint32(l0)+144)=mt&(mr^R)^mv
*_i64(a,uint32(l0)+128)=mv&(mu^R)^ms
*_i64(a,uint32(l0)+120)=mu&(ms^R)^mt
Pl= *_i64(a,uint32(b)+16)
Pm= *_i64(a,uint32(b)+64)
Pn= *_i64(a,uint32(b)+112)
AY=Pn^bL
sw=20
mw=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AY),int32(19)))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AY)>>(uint(s)%64))),sw))
Po= *_i64(a,uint32(b)+168)
AZ=Po^bM
mx=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AZ)>>(uint(s)%64))),ap))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AZ),ap))
Pp= *_i64(a,uint32(b)+120)
A0=Pp^bN
my=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(A0),sw))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(A0)>>(uint(s)%64))),sp))
*_i64(a,uint32(l0)+176)=mw^mx&(my^R)
A1=Pm^bP
mz=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(A1),int32(27)))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(A1)>>(uint(s)%64))),d9))
*_i64(a,uint32(l0)+168)=mz^my&(mw^R)
A2=Pl^bO
mA=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(A2)>>(uint(s)%64))),d8))<<(uint(s)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(A2),d8))
*_i64(a,uint32(l0)+160)=mw&(mz^R)^mA
*_i64(a,uint32(l0)+192)=mx^mz&(mA^R)
*_i64(a,uint32(l0)+184)=mA&(mx^R)^my
A3= *_i64(a,uint32(l0)+192)
A4= *_i64(a,uint32(l0)+144)
Pq= *_i64(a,uint32(l0)+184)
Pr= *_i64(a,uint32(l0)+104)
Ps= *_i64(a,uint32(l0)+64)
Pt= *_i64(a,uint32(l0)+24)
mB=A4^(Pq^(Pr^(Ps^Pt)))
A5= *_i64(a,uint32(l0))
Pu= *_i64(a,uint32(l0)+160)
Pv= *_i64(a,uint32(l0)+120)
Pw= *_i64(a,uint32(l0)+40)
Px= *_i64(a,uint32(l0)+80)
mC=A5^(Pu^(Pv^(Pw^Px)))
t=32
aq=1
bQ=mB^(mC<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mC)>>(uint(t)%64))),aq)))
A6=A3^bQ
ea=7
mD=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(A6)>>(uint(t)%64))),ea))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(A6),ea))
A7= *_i64(a,uint32(l0)+96)
Py= *_i64(a,uint32(l0)+176)
Pz= *_i64(a,uint32(l0)+136)
PA= *_i64(a,uint32(l0)+56)
PB= *_i64(a,uint32(l0)+16)
mE=A7^(Py^(Pz^(PA^PB)))
bR=mE<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mE)>>(uint(t)%64))),aq))^mC
A8= *_i64(a,uint32(l0)+48)
A9=bR^A8
cK=22
mF=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(A9)>>(uint(t)%64))),cK))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(A9),cK))
PC= *_i64(a,uint32(l0)+152)
PD= *_i64(a,uint32(l0)+112)
PE= *_i64(a,uint32(l0)+72)
PF= *_i64(a,uint32(l0)+32)
mG=PC^(PD^(PE^PF))^A3
PG= *_i64(a,uint32(l0)+168)
PH= *_i64(a,uint32(l0)+128)
PI= *_i64(a,uint32(l0)+8)
PJ= *_i64(a,uint32(l0)+88)
mH=PG^(PH^(PI^PJ))^A8
bS=mG^(mH<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mH)>>(uint(t)%64))),aq)))
mI=bS^A5
S= -1
*_i64(a,uint32(b)+32)=mD^mF&(mI^S)
bT=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mB)>>(uint(t)%64))),aq))|mB<<(uint(t)%64)^mH
Ba=A7^bT
sx=21
mJ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ba),sx))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ba)>>(uint(t)%64))),cK))
bU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mG)>>(uint(t)%64))),aq))|mG<<(uint(t)%64)^mE
Bb=A4^bU
eb=10
mK=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bb),eb))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bb)>>(uint(t)%64))),int32(11)))
*_i64(a,uint32(b)+16)=mJ^mD&(mK^S)
*_i64(a,uint32(b)+8)=mK&(mJ^S)^mF
*_i64(a,uint32(b)+24)=mK^mI&(mD^S)
sy=3
PK= *(*int64)(unsafe.Add(a,_consts[138]))
*_i64(a,uint32(b))=PK^mJ&(mF^S)^mI
PL= *_i64(a,uint32(l0)+72)
PM= *_i64(a,uint32(l0)+80)
PN= *_i64(a,uint32(l0)+128)
Bc=PN^bR
mL=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bc),cK))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bc)>>(uint(t)%64))),int32(23)))
PO= *_i64(a,uint32(l0)+24)
Bd=PO^bU
ec=14
mM=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bd)>>(uint(t)%64))),ec))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bd),ec))
PP= *_i64(a,uint32(l0)+176)
Be=PP^bT
ed=31
mN=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Be),int32(30)))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Be)>>(uint(t)%64))),ed))
*_i64(a,uint32(b)+64)=mL^mM&(mN^S)
Bf=PM^bS
mO=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bf),aq))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bf)>>(uint(t)%64))),int32(2)))
*_i64(a,uint32(b)+56)=mO^mN&(mL^S)
Bg=PL^bQ
mP=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bg)>>(uint(t)%64))),eb))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bg),eb))
*_i64(a,uint32(b)+48)=mL&(mO^S)^mP
*_i64(a,uint32(b)+72)=mN^mP&(mM^S)
*_i64(a,uint32(b)+40)=mO&(mP^S)^mM
PQ= *_i64(a,uint32(l0)+152)
PR= *_i64(a,uint32(l0)+104)
PS= *_i64(a,uint32(l0)+160)
Bh=PS^bS
sz=9
mQ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bh)>>(uint(t)%64))),sz))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bh),sz))
PT= *_i64(a,uint32(l0)+56)
Bi=PT^bT
mR=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bi)>>(uint(t)%64))),sy))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bi),sy))
PU= *_i64(a,uint32(l0)+8)
Bj=PU^bR
mS=Bj<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bj)>>(uint(t)%64))),aq))
*_i64(a,uint32(b)+112)=mQ^mR&(mS^S)
Bk=PQ^bQ
sA=4
mT=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bk)>>(uint(t)%64))),sA))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bk),sA))
Bl=PR^bU
sB=13
mU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bl),int32(12)))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bl)>>(uint(t)%64))),sB))
*_i64(a,uint32(b)+88)=mT&(mU^S)^mR
*_i64(a,uint32(b)+104)=mS&(mQ^S)^mT
*_i64(a,uint32(b)+96)=mQ&(mT^S)^mU
*_i64(a,uint32(b)+80)=mU&(mR^S)^mS
PV= *_i64(a,uint32(l0)+88)
PW= *_i64(a,uint32(l0)+136)
PX= *_i64(a,uint32(l0)+184)
Bm=PX^bU
ee=28
mV=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bm)>>(uint(t)%64))),ee))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bm),ee))
PY= *_i64(a,uint32(l0)+40)
Bn=PY^bS
sC=18
mW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bn)>>(uint(t)%64))),sC))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bn),sC))
PZ= *_i64(a,uint32(l0)+32)
Bo=PZ^bQ
mX=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bo),sB))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bo)>>(uint(t)%64))),ec))
*_i64(a,uint32(b)+152)=mV^mW&(mX^S)
Bp=PV^bR
sD=5
mY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bp)>>(uint(t)%64))),sD))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bp),sD))
Bq=PW^bT
mZ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bq),ea))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bq)>>(uint(t)%64))),int32(8)))
*_i64(a,uint32(b)+136)=mY^mV&(mZ^S)
*_i64(a,uint32(b)+144)=mX&(mV^S)^mZ
*_i64(a,uint32(b)+128)=mZ&(mY^S)^mW
*_i64(a,uint32(b)+120)=mY&(mW^S)^mX
P0= *_i64(a,uint32(l0)+16)
P1= *_i64(a,uint32(l0)+64)
P2= *_i64(a,uint32(l0)+112)
Br=P2^bQ
sE=20
m0=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Br),int32(19)))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Br)>>(uint(t)%64))),sE))
P3= *_i64(a,uint32(l0)+168)
Bs=P3^bR
m1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bs)>>(uint(t)%64))),aq))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bs),aq))
P4= *_i64(a,uint32(l0)+120)
Bt=P4^bS
m2=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bt),sE))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bt)>>(uint(t)%64))),sx))
*_i64(a,uint32(b)+176)=m0^m1&(m2^S)
Bu=P1^bU
m3=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bu),int32(27)))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bu)>>(uint(t)%64))),ee))
*_i64(a,uint32(b)+168)=m3^m2&(m0^S)
Bv=P0^bT
m4=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bv)>>(uint(t)%64))),ed))<<(uint(t)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bv),ed))
*_i64(a,uint32(b)+160)=m0&(m3^S)^m4
*_i64(a,uint32(b)+192)=m1^m3&(m4^S)
*_i64(a,uint32(b)+184)=m4&(m1^S)^m2
Bw= *_i64(a,uint32(b)+192)
Bx= *_i64(a,uint32(b)+144)
P5= *_i64(a,uint32(b)+184)
P6= *_i64(a,uint32(b)+104)
P7= *_i64(a,uint32(b)+64)
P8= *_i64(a,uint32(b)+24)
m5=Bx^(P5^(P6^(P7^P8)))
By= *_i64(a,uint32(b))
P9= *_i64(a,uint32(b)+160)
Qa= *_i64(a,uint32(b)+120)
Qb= *_i64(a,uint32(b)+40)
Qc= *_i64(a,uint32(b)+80)
m6=By^(P9^(Qa^(Qb^Qc)))
u=32
ar=1
bV=m5^(m6<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(m6)>>(uint(u)%64))),ar)))
Bz=Bw^bV
ef=7
m7=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bz)>>(uint(u)%64))),ef))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bz),ef))
BA= *_i64(a,uint32(b)+96)
Qd= *_i64(a,uint32(b)+176)
Qe= *_i64(a,uint32(b)+136)
Qf= *_i64(a,uint32(b)+56)
Qg= *_i64(a,uint32(b)+16)
m8=BA^(Qd^(Qe^(Qf^Qg)))
bW=m8<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(m8)>>(uint(u)%64))),ar))^m6
BB= *_i64(a,uint32(b)+48)
BC=bW^BB
cL=22
m9=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BC)>>(uint(u)%64))),cL))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BC),cL))
Qh= *_i64(a,uint32(b)+152)
Qi= *_i64(a,uint32(b)+112)
Qj= *_i64(a,uint32(b)+72)
Qk= *_i64(a,uint32(b)+32)
na=Qh^(Qi^(Qj^Qk))^Bw
Ql= *_i64(a,uint32(b)+168)
Qm= *_i64(a,uint32(b)+128)
Qn= *_i64(a,uint32(b)+8)
Qo= *_i64(a,uint32(b)+88)
nb=Ql^(Qm^(Qn^Qo))^BB
bX=na^(nb<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nb)>>(uint(u)%64))),ar)))
nc=bX^By
T= -1
*_i64(a,uint32(l0)+32)=m7^m9&(nc^T)
bY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(m5)>>(uint(u)%64))),ar))|m5<<(uint(u)%64)^nb
BD=BA^bY
sF=21
nd=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BD),sF))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BD)>>(uint(u)%64))),cL))
bZ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(na)>>(uint(u)%64))),ar))|na<<(uint(u)%64)^m8
BE=Bx^bZ
eg=10
ne=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BE),eg))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BE)>>(uint(u)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=nd^m7&(ne^T)
*_i64(a,uint32(l0)+8)=ne&(nd^T)^m9
*_i64(a,uint32(l0)+24)=ne^nc&(m7^T)
sG=3
Qp= *(*int64)(unsafe.Add(a,_consts[139]))
*_i64(a,uint32(l0))=Qp^nd&(m9^T)^nc
Qq= *_i64(a,uint32(b)+72)
Qr= *_i64(a,uint32(b)+80)
Qs= *_i64(a,uint32(b)+128)
BF=Qs^bW
nf=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BF),cL))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BF)>>(uint(u)%64))),int32(23)))
Qt= *_i64(a,uint32(b)+24)
BG=Qt^bZ
eh=14
ng=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BG)>>(uint(u)%64))),eh))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BG),eh))
Qu= *_i64(a,uint32(b)+176)
BH=Qu^bY
ei=31
nh=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BH),int32(30)))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BH)>>(uint(u)%64))),ei))
*_i64(a,uint32(l0)+64)=nf^ng&(nh^T)
BI=Qr^bX
ni=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BI),ar))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BI)>>(uint(u)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=ni^nh&(nf^T)
BJ=Qq^bV
nj=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BJ)>>(uint(u)%64))),eg))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BJ),eg))
*_i64(a,uint32(l0)+48)=nf&(ni^T)^nj
*_i64(a,uint32(l0)+72)=nh^nj&(ng^T)
*_i64(a,uint32(l0)+40)=ni&(nj^T)^ng
Qv= *_i64(a,uint32(b)+152)
Qw= *_i64(a,uint32(b)+104)
Qx= *_i64(a,uint32(b)+160)
BK=Qx^bX
sH=9
nk=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BK)>>(uint(u)%64))),sH))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BK),sH))
Qy= *_i64(a,uint32(b)+56)
BL=Qy^bY
nl=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BL)>>(uint(u)%64))),sG))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BL),sG))
Qz= *_i64(a,uint32(b)+8)
BM=Qz^bW
nm=BM<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BM)>>(uint(u)%64))),ar))
*_i64(a,uint32(l0)+112)=nk^nl&(nm^T)
BN=Qv^bV
sI=4
nn=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BN)>>(uint(u)%64))),sI))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BN),sI))
BO=Qw^bZ
sJ=13
no=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BO),int32(12)))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BO)>>(uint(u)%64))),sJ))
*_i64(a,uint32(l0)+88)=nn&(no^T)^nl
*_i64(a,uint32(l0)+104)=nm&(nk^T)^nn
*_i64(a,uint32(l0)+96)=nk&(nn^T)^no
*_i64(a,uint32(l0)+80)=no&(nl^T)^nm
QA= *_i64(a,uint32(b)+88)
QB= *_i64(a,uint32(b)+136)
QC= *_i64(a,uint32(b)+184)
BP=QC^bZ
ej=28
np=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BP)>>(uint(u)%64))),ej))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BP),ej))
QD= *_i64(a,uint32(b)+40)
BQ=QD^bX
sK=18
nq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BQ)>>(uint(u)%64))),sK))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BQ),sK))
QE= *_i64(a,uint32(b)+32)
BR=QE^bV
nr=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BR),sJ))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BR)>>(uint(u)%64))),eh))
*_i64(a,uint32(l0)+152)=np^nq&(nr^T)
BS=QA^bW
sL=5
ns=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BS)>>(uint(u)%64))),sL))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BS),sL))
BT=QB^bY
nt=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BT),ef))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BT)>>(uint(u)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=ns^np&(nt^T)
*_i64(a,uint32(l0)+144)=nr&(np^T)^nt
*_i64(a,uint32(l0)+128)=nt&(ns^T)^nq
*_i64(a,uint32(l0)+120)=ns&(nq^T)^nr
QF= *_i64(a,uint32(b)+16)
QG= *_i64(a,uint32(b)+64)
QH= *_i64(a,uint32(b)+112)
BU=QH^bV
sM=20
nu=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BU),int32(19)))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BU)>>(uint(u)%64))),sM))
QI= *_i64(a,uint32(b)+168)
BV=QI^bW
nv=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BV)>>(uint(u)%64))),ar))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BV),ar))
QJ= *_i64(a,uint32(b)+120)
BW=QJ^bX
nw=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BW),sM))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BW)>>(uint(u)%64))),sF))
*_i64(a,uint32(l0)+176)=nu^nv&(nw^T)
BX=QG^bZ
nx=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BX),int32(27)))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BX)>>(uint(u)%64))),ej))
*_i64(a,uint32(l0)+168)=nx^nw&(nu^T)
BY=QF^bY
ny=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BY)>>(uint(u)%64))),ei))<<(uint(u)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BY),ei))
*_i64(a,uint32(l0)+160)=nu&(nx^T)^ny
*_i64(a,uint32(l0)+192)=nv^nx&(ny^T)
*_i64(a,uint32(l0)+184)=ny&(nv^T)^nw
sN=18
BZ= *_i64(a,uint32(l0)+192)
B0= *_i64(a,uint32(l0)+144)
QK= *_i64(a,uint32(l0)+184)
QL= *_i64(a,uint32(l0)+104)
QM= *_i64(a,uint32(l0)+64)
QN= *_i64(a,uint32(l0)+24)
nz=B0^(QK^(QL^(QM^QN)))
B1= *_i64(a,uint32(l0))
QO= *_i64(a,uint32(l0)+160)
QP= *_i64(a,uint32(l0)+120)
QQ= *_i64(a,uint32(l0)+40)
QR= *_i64(a,uint32(l0)+80)
nA=B1^(QO^(QP^(QQ^QR)))
v=32
as=1
b0=nz^(nA<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nA)>>(uint(v)%64))),as)))
B2=BZ^b0
ek=7
nB=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B2)>>(uint(v)%64))),ek))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B2),ek))
B3= *_i64(a,uint32(l0)+96)
QS= *_i64(a,uint32(l0)+176)
QT= *_i64(a,uint32(l0)+136)
QU= *_i64(a,uint32(l0)+56)
QV= *_i64(a,uint32(l0)+16)
nC=B3^(QS^(QT^(QU^QV)))
b1=nC<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nC)>>(uint(v)%64))),as))^nA
B4= *_i64(a,uint32(l0)+48)
B5=b1^B4
cM=22
nD=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B5)>>(uint(v)%64))),cM))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B5),cM))
QW= *_i64(a,uint32(l0)+152)
QX= *_i64(a,uint32(l0)+112)
QY= *_i64(a,uint32(l0)+72)
QZ= *_i64(a,uint32(l0)+32)
nE=QW^(QX^(QY^QZ))^BZ
Q0= *_i64(a,uint32(l0)+168)
Q1= *_i64(a,uint32(l0)+128)
Q2= *_i64(a,uint32(l0)+8)
Q3= *_i64(a,uint32(l0)+88)
nF=Q0^(Q1^(Q2^Q3))^B4
b2=nE^(nF<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nF)>>(uint(v)%64))),as)))
nG=b2^B1
U= -1
*_i64(a,uint32(b)+32)=nB^nD&(nG^U)
b3=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nz)>>(uint(v)%64))),as))|nz<<(uint(v)%64)^nF
B6=B3^b3
sO=21
nH=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B6),sO))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B6)>>(uint(v)%64))),cM))
b4=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nE)>>(uint(v)%64))),as))|nE<<(uint(v)%64)^nC
B7=B0^b4
el=10
nI=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B7),el))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B7)>>(uint(v)%64))),int32(11)))
*_i64(a,uint32(b)+16)=nH^nB&(nI^U)
*_i64(a,uint32(b)+8)=nI&(nH^U)^nD
*_i64(a,uint32(b)+24)=nI^nG&(nB^U)
sP=3
Q4= *(*int64)(unsafe.Add(a,_consts[140]))
*_i64(a,uint32(b))=Q4^nH&(nD^U)^nG
Q5= *_i64(a,uint32(l0)+72)
Q6= *_i64(a,uint32(l0)+80)
Q7= *_i64(a,uint32(l0)+128)
B8=Q7^b1
nJ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B8),cM))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B8)>>(uint(v)%64))),int32(23)))
Q8= *_i64(a,uint32(l0)+24)
B9=Q8^b4
em=14
nK=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B9)>>(uint(v)%64))),em))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B9),em))
Q9= *_i64(a,uint32(l0)+176)
Ca=Q9^b3
en=31
nL=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ca),int32(30)))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ca)>>(uint(v)%64))),en))
*_i64(a,uint32(b)+64)=nJ^nK&(nL^U)
Cb=Q6^b2
nM=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cb),as))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cb)>>(uint(v)%64))),int32(2)))
*_i64(a,uint32(b)+56)=nM^nL&(nJ^U)
Cc=Q5^b0
nN=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cc)>>(uint(v)%64))),el))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cc),el))
*_i64(a,uint32(b)+48)=nJ&(nM^U)^nN
*_i64(a,uint32(b)+72)=nL^nN&(nK^U)
*_i64(a,uint32(b)+40)=nM&(nN^U)^nK
Ra= *_i64(a,uint32(l0)+152)
Rb= *_i64(a,uint32(l0)+104)
Rc= *_i64(a,uint32(l0)+160)
Cd=Rc^b2
sQ=9
nO=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cd)>>(uint(v)%64))),sQ))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cd),sQ))
Rd= *_i64(a,uint32(l0)+56)
Ce=Rd^b3
nP=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ce)>>(uint(v)%64))),sP))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ce),sP))
Re= *_i64(a,uint32(l0)+8)
Cf=Re^b1
nQ=Cf<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cf)>>(uint(v)%64))),as))
*_i64(a,uint32(b)+112)=nO^nP&(nQ^U)
Cg=Ra^b0
sR=4
nR=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cg)>>(uint(v)%64))),sR))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cg),sR))
Ch=Rb^b4
sS=13
nS=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ch),int32(12)))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ch)>>(uint(v)%64))),sS))
*_i64(a,uint32(b)+88)=nR&(nS^U)^nP
*_i64(a,uint32(b)+104)=nQ&(nO^U)^nR
*_i64(a,uint32(b)+96)=nO&(nR^U)^nS
*_i64(a,uint32(b)+80)=nS&(nP^U)^nQ
Rf= *_i64(a,uint32(l0)+88)
Rg= *_i64(a,uint32(l0)+136)
Rh= *_i64(a,uint32(l0)+184)
Ci=Rh^b4
eo=28
nT=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ci)>>(uint(v)%64))),eo))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ci),eo))
Ri= *_i64(a,uint32(l0)+40)
Cj=Ri^b2
nU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cj)>>(uint(v)%64))),sN))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cj),sN))
Rj= *_i64(a,uint32(l0)+32)
Ck=Rj^b0
nV=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ck),sS))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ck)>>(uint(v)%64))),em))
*_i64(a,uint32(b)+152)=nT^nU&(nV^U)
Cl=Rf^b1
sT=5
nW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cl)>>(uint(v)%64))),sT))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cl),sT))
Cm=Rg^b3
nX=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cm),ek))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cm)>>(uint(v)%64))),int32(8)))
*_i64(a,uint32(b)+136)=nW^nT&(nX^U)
*_i64(a,uint32(b)+144)=nV&(nT^U)^nX
*_i64(a,uint32(b)+128)=nX&(nW^U)^nU
*_i64(a,uint32(b)+120)=nW&(nU^U)^nV
Rk= *_i64(a,uint32(l0)+16)
Rl= *_i64(a,uint32(l0)+64)
Rm= *_i64(a,uint32(l0)+112)
Cn=Rm^b0
sU=20
nY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cn),int32(19)))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cn)>>(uint(v)%64))),sU))
Rn= *_i64(a,uint32(l0)+168)
Co=Rn^b1
nZ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Co)>>(uint(v)%64))),as))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Co),as))
Ro= *_i64(a,uint32(l0)+120)
Cp=Ro^b2
n0=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cp),sU))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cp)>>(uint(v)%64))),sO))
*_i64(a,uint32(b)+176)=nY^nZ&(n0^U)
Cq=Rl^b4
n1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cq),int32(27)))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cq)>>(uint(v)%64))),eo))
*_i64(a,uint32(b)+168)=n1^n0&(nY^U)
Cr=Rk^b3
n2=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cr)>>(uint(v)%64))),en))<<(uint(v)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cr),en))
*_i64(a,uint32(b)+160)=nY&(n1^U)^n2
*_i64(a,uint32(b)+192)=nZ^n1&(n2^U)
*_i64(a,uint32(b)+184)=n2&(nZ^U)^n0
Cs= *_i64(a,uint32(b)+192)
Ct= *_i64(a,uint32(b)+144)
Rp= *_i64(a,uint32(b)+184)
Rq= *_i64(a,uint32(b)+104)
Rr= *_i64(a,uint32(b)+64)
Rs= *_i64(a,uint32(b)+24)
n3=Ct^(Rp^(Rq^(Rr^Rs)))
Cu= *_i64(a,uint32(b))
Rt= *_i64(a,uint32(b)+160)
Ru= *_i64(a,uint32(b)+120)
Rv= *_i64(a,uint32(b)+40)
Rw= *_i64(a,uint32(b)+80)
n4=Cu^(Rt^(Ru^(Rv^Rw)))
w=32
at=1
b5=n3^(n4<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(n4)>>(uint(w)%64))),at)))
Cv=Cs^b5
ep=7
n5=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cv)>>(uint(w)%64))),ep))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cv),ep))
Cw= *_i64(a,uint32(b)+96)
Rx= *_i64(a,uint32(b)+176)
Ry= *_i64(a,uint32(b)+136)
Rz= *_i64(a,uint32(b)+56)
RA= *_i64(a,uint32(b)+16)
n6=Cw^(Rx^(Ry^(Rz^RA)))
b6=n6<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(n6)>>(uint(w)%64))),at))^n4
Cx= *_i64(a,uint32(b)+48)
Cy=b6^Cx
cN=22
n7=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cy)>>(uint(w)%64))),cN))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cy),cN))
RB= *_i64(a,uint32(b)+152)
RC= *_i64(a,uint32(b)+112)
RD= *_i64(a,uint32(b)+72)
RE= *_i64(a,uint32(b)+32)
n8=RB^(RC^(RD^RE))^Cs
RF= *_i64(a,uint32(b)+168)
RG= *_i64(a,uint32(b)+128)
RH= *_i64(a,uint32(b)+8)
RI= *_i64(a,uint32(b)+88)
n9=RF^(RG^(RH^RI))^Cx
b7=n8^(n9<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(n9)>>(uint(w)%64))),at)))
oa=b7^Cu
V= -1
*_i64(a,uint32(l0)+32)=n5^n7&(oa^V)
b8=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(n3)>>(uint(w)%64))),at))|n3<<(uint(w)%64)^n9
Cz=Cw^b8
sV=21
ob=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cz),sV))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cz)>>(uint(w)%64))),cN))
b9=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(n8)>>(uint(w)%64))),at))|n8<<(uint(w)%64)^n6
CA=Ct^b9
eq=10
oc=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CA),eq))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CA)>>(uint(w)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=ob^n5&(oc^V)
*_i64(a,uint32(l0)+8)=oc&(ob^V)^n7
*_i64(a,uint32(l0)+24)=oc^oa&(n5^V)
sW=3
RJ= *(*int64)(unsafe.Add(a,_consts[141]))
*_i64(a,uint32(l0))=RJ^ob&(n7^V)^oa
RK= *_i64(a,uint32(b)+72)
RL= *_i64(a,uint32(b)+80)
RM= *_i64(a,uint32(b)+128)
CB=RM^b6
od=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CB),cN))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CB)>>(uint(w)%64))),int32(23)))
RN= *_i64(a,uint32(b)+24)
CC=RN^b9
er=14
oe=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CC)>>(uint(w)%64))),er))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CC),er))
RO= *_i64(a,uint32(b)+176)
CD=RO^b8
es=31
of=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CD),int32(30)))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CD)>>(uint(w)%64))),es))
*_i64(a,uint32(l0)+64)=od^oe&(of^V)
CE=RL^b7
og=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CE),at))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CE)>>(uint(w)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=og^of&(od^V)
CF=RK^b5
oh=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CF)>>(uint(w)%64))),eq))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CF),eq))
*_i64(a,uint32(l0)+48)=od&(og^V)^oh
*_i64(a,uint32(l0)+72)=of^oh&(oe^V)
*_i64(a,uint32(l0)+40)=og&(oh^V)^oe
RP= *_i64(a,uint32(b)+152)
RQ= *_i64(a,uint32(b)+104)
RR= *_i64(a,uint32(b)+160)
CG=RR^b7
sX=9
oi=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CG)>>(uint(w)%64))),sX))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CG),sX))
RS= *_i64(a,uint32(b)+56)
CH=RS^b8
oj=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CH)>>(uint(w)%64))),sW))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CH),sW))
RT= *_i64(a,uint32(b)+8)
CI=RT^b6
ok=CI<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CI)>>(uint(w)%64))),at))
*_i64(a,uint32(l0)+112)=oi^oj&(ok^V)
CJ=RP^b5
sY=4
ol=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CJ)>>(uint(w)%64))),sY))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CJ),sY))
CK=RQ^b9
sZ=13
om=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CK),int32(12)))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CK)>>(uint(w)%64))),sZ))
*_i64(a,uint32(l0)+88)=ol&(om^V)^oj
*_i64(a,uint32(l0)+104)=ok&(oi^V)^ol
*_i64(a,uint32(l0)+96)=oi&(ol^V)^om
*_i64(a,uint32(l0)+80)=om&(oj^V)^ok
RU= *_i64(a,uint32(b)+88)
RV= *_i64(a,uint32(b)+136)
RW= *_i64(a,uint32(b)+184)
CL=RW^b9
et=28
on=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CL)>>(uint(w)%64))),et))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CL),et))
RX= *_i64(a,uint32(b)+40)
CM=RX^b7
s0=18
oo=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CM)>>(uint(w)%64))),s0))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CM),s0))
RY= *_i64(a,uint32(b)+32)
CN=RY^b5
op=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CN),sZ))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CN)>>(uint(w)%64))),er))
*_i64(a,uint32(l0)+152)=on^oo&(op^V)
CO=RU^b6
s1=5
oq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CO)>>(uint(w)%64))),s1))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CO),s1))
CP=RV^b8
or=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CP),ep))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CP)>>(uint(w)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=oq^on&(or^V)
*_i64(a,uint32(l0)+144)=op&(on^V)^or
*_i64(a,uint32(l0)+128)=or&(oq^V)^oo
*_i64(a,uint32(l0)+120)=oq&(oo^V)^op
RZ= *_i64(a,uint32(b)+16)
R0= *_i64(a,uint32(b)+64)
R1= *_i64(a,uint32(b)+112)
CQ=R1^b5
s2=20
os=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CQ),int32(19)))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CQ)>>(uint(w)%64))),s2))
R2= *_i64(a,uint32(b)+168)
CR=R2^b6
ot=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CR)>>(uint(w)%64))),at))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CR),at))
R3= *_i64(a,uint32(b)+120)
CS=R3^b7
ou=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CS),s2))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CS)>>(uint(w)%64))),sV))
*_i64(a,uint32(l0)+176)=os^ot&(ou^V)
CT=R0^b9
ov=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CT),int32(27)))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CT)>>(uint(w)%64))),et))
*_i64(a,uint32(l0)+168)=ov^ou&(os^V)
CU=RZ^b8
ow=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CU)>>(uint(w)%64))),es))<<(uint(w)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CU),es))
*_i64(a,uint32(l0)+160)=os&(ov^V)^ow
*_i64(a,uint32(l0)+192)=ot^ov&(ow^V)
*_i64(a,uint32(l0)+184)=ow&(ot^V)^ou
s3=20
CV= *_i64(a,uint32(l0)+192)
CW= *_i64(a,uint32(l0)+144)
R4= *_i64(a,uint32(l0)+184)
R5= *_i64(a,uint32(l0)+104)
R6= *_i64(a,uint32(l0)+64)
R7= *_i64(a,uint32(l0)+24)
ox=CW^(R4^(R5^(R6^R7)))
CX= *_i64(a,uint32(l0))
R8= *_i64(a,uint32(l0)+160)
R9= *_i64(a,uint32(l0)+120)
Sa= *_i64(a,uint32(l0)+40)
Sb= *_i64(a,uint32(l0)+80)
oy=CX^(R8^(R9^(Sa^Sb)))
x=32
au=1
ca=ox^(oy<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(oy)>>(uint(x)%64))),au)))
CY=CV^ca
eu=7
oz=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CY)>>(uint(x)%64))),eu))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CY),eu))
CZ= *_i64(a,uint32(l0)+96)
Sc= *_i64(a,uint32(l0)+176)
Sd= *_i64(a,uint32(l0)+136)
Se= *_i64(a,uint32(l0)+56)
Sf= *_i64(a,uint32(l0)+16)
oA=CZ^(Sc^(Sd^(Se^Sf)))
cb=oA<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(oA)>>(uint(x)%64))),au))^oy
C0= *_i64(a,uint32(l0)+48)
C1=cb^C0
cO=22
oB=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C1)>>(uint(x)%64))),cO))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C1),cO))
Sg= *_i64(a,uint32(l0)+152)
Sh= *_i64(a,uint32(l0)+112)
Si= *_i64(a,uint32(l0)+72)
Sj= *_i64(a,uint32(l0)+32)
oC=Sg^(Sh^(Si^Sj))^CV
Sk= *_i64(a,uint32(l0)+168)
Sl= *_i64(a,uint32(l0)+128)
Sm= *_i64(a,uint32(l0)+8)
Sn= *_i64(a,uint32(l0)+88)
oD=Sk^(Sl^(Sm^Sn))^C0
cc=oC^(oD<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(oD)>>(uint(x)%64))),au)))
oE=cc^CX
W= -1
*_i64(a,uint32(b)+32)=oz^oB&(oE^W)
cd=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ox)>>(uint(x)%64))),au))|ox<<(uint(x)%64)^oD
C2=CZ^cd
s4=21
oF=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C2),s4))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C2)>>(uint(x)%64))),cO))
ce=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(oC)>>(uint(x)%64))),au))|oC<<(uint(x)%64)^oA
C3=CW^ce
ev=10
oG=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C3),ev))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C3)>>(uint(x)%64))),int32(11)))
*_i64(a,uint32(b)+16)=oF^oz&(oG^W)
*_i64(a,uint32(b)+8)=oG&(oF^W)^oB
*_i64(a,uint32(b)+24)=oG^oE&(oz^W)
s5=3
So= *(*int64)(unsafe.Add(a,_consts[142]))
*_i64(a,uint32(b))=So^oF&(oB^W)^oE
Sp= *_i64(a,uint32(l0)+72)
Sq= *_i64(a,uint32(l0)+80)
Sr= *_i64(a,uint32(l0)+128)
C4=Sr^cb
oH=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C4),cO))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C4)>>(uint(x)%64))),int32(23)))
Ss= *_i64(a,uint32(l0)+24)
C5=Ss^ce
ew=14
oI=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C5)>>(uint(x)%64))),ew))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C5),ew))
St= *_i64(a,uint32(l0)+176)
C6=St^cd
ex=31
oJ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C6),int32(30)))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C6)>>(uint(x)%64))),ex))
*_i64(a,uint32(b)+64)=oH^oI&(oJ^W)
C7=Sq^cc
oK=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C7),au))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C7)>>(uint(x)%64))),int32(2)))
*_i64(a,uint32(b)+56)=oK^oJ&(oH^W)
C8=Sp^ca
oL=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C8)>>(uint(x)%64))),ev))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C8),ev))
*_i64(a,uint32(b)+48)=oH&(oK^W)^oL
*_i64(a,uint32(b)+72)=oJ^oL&(oI^W)
*_i64(a,uint32(b)+40)=oK&(oL^W)^oI
Su= *_i64(a,uint32(l0)+152)
Sv= *_i64(a,uint32(l0)+104)
Sw= *_i64(a,uint32(l0)+160)
C9=Sw^cc
s6=9
oM=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C9)>>(uint(x)%64))),s6))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C9),s6))
Sx= *_i64(a,uint32(l0)+56)
Da=Sx^cd
oN=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Da)>>(uint(x)%64))),s5))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Da),s5))
Sy= *_i64(a,uint32(l0)+8)
Db=Sy^cb
oO=Db<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Db)>>(uint(x)%64))),au))
*_i64(a,uint32(b)+112)=oM^oN&(oO^W)
Dc=Su^ca
s7=4
oP=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dc)>>(uint(x)%64))),s7))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dc),s7))
Dd=Sv^ce
s8=13
oQ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dd),int32(12)))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dd)>>(uint(x)%64))),s8))
*_i64(a,uint32(b)+88)=oP&(oQ^W)^oN
*_i64(a,uint32(b)+104)=oO&(oM^W)^oP
*_i64(a,uint32(b)+96)=oM&(oP^W)^oQ
*_i64(a,uint32(b)+80)=oQ&(oN^W)^oO
Sz= *_i64(a,uint32(l0)+88)
SA= *_i64(a,uint32(l0)+136)
SB= *_i64(a,uint32(l0)+184)
De=SB^ce
ey=28
oR=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(De)>>(uint(x)%64))),ey))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(De),ey))
SC= *_i64(a,uint32(l0)+40)
Df=SC^cc
s9=18
oS=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Df)>>(uint(x)%64))),s9))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Df),s9))
SD= *_i64(a,uint32(l0)+32)
Dg=SD^ca
oT=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dg),s8))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dg)>>(uint(x)%64))),ew))
*_i64(a,uint32(b)+152)=oR^oS&(oT^W)
Dh=Sz^cb
ta=5
oU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dh)>>(uint(x)%64))),ta))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dh),ta))
Di=SA^cd
oV=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Di),eu))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Di)>>(uint(x)%64))),int32(8)))
*_i64(a,uint32(b)+136)=oU^oR&(oV^W)
*_i64(a,uint32(b)+144)=oT&(oR^W)^oV
*_i64(a,uint32(b)+128)=oV&(oU^W)^oS
*_i64(a,uint32(b)+120)=oU&(oS^W)^oT
SE= *_i64(a,uint32(l0)+16)
SF= *_i64(a,uint32(l0)+64)
SG= *_i64(a,uint32(l0)+112)
Dj=SG^ca
oW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dj),int32(19)))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dj)>>(uint(x)%64))),s3))
SH= *_i64(a,uint32(l0)+168)
Dk=SH^cb
oX=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dk)>>(uint(x)%64))),au))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dk),au))
SI= *_i64(a,uint32(l0)+120)
Dl=SI^cc
oY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dl),s3))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dl)>>(uint(x)%64))),s4))
*_i64(a,uint32(b)+176)=oW^oX&(oY^W)
Dm=SF^ce
oZ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dm),int32(27)))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dm)>>(uint(x)%64))),ey))
*_i64(a,uint32(b)+168)=oZ^oY&(oW^W)
Dn=SE^cd
o0=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dn)>>(uint(x)%64))),ex))<<(uint(x)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dn),ex))
*_i64(a,uint32(b)+160)=oW&(oZ^W)^o0
*_i64(a,uint32(b)+192)=oX^oZ&(o0^W)
*_i64(a,uint32(b)+184)=o0&(oX^W)^oY
tb=21
Do= *_i64(a,uint32(b)+192)
Dp= *_i64(a,uint32(b)+144)
SJ= *_i64(a,uint32(b)+184)
SK= *_i64(a,uint32(b)+104)
SL= *_i64(a,uint32(b)+64)
SM= *_i64(a,uint32(b)+24)
o1=Dp^(SJ^(SK^(SL^SM)))
Dq= *_i64(a,uint32(b))
SN= *_i64(a,uint32(b)+160)
SO= *_i64(a,uint32(b)+120)
SP= *_i64(a,uint32(b)+40)
SQ= *_i64(a,uint32(b)+80)
o2=Dq^(SN^(SO^(SP^SQ)))
y=32
av=1
cf=o1^(o2<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o2)>>(uint(y)%64))),av)))
Dr=Do^cf
ez=7
o3=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dr)>>(uint(y)%64))),ez))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dr),ez))
Ds= *_i64(a,uint32(b)+96)
SR= *_i64(a,uint32(b)+176)
SS= *_i64(a,uint32(b)+136)
ST= *_i64(a,uint32(b)+56)
SU= *_i64(a,uint32(b)+16)
o4=Ds^(SR^(SS^(ST^SU)))
cg=o4<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o4)>>(uint(y)%64))),av))^o2
Dt= *_i64(a,uint32(b)+48)
Du=cg^Dt
cP=22
o5=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Du)>>(uint(y)%64))),cP))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Du),cP))
SV= *_i64(a,uint32(b)+152)
SW= *_i64(a,uint32(b)+112)
SX= *_i64(a,uint32(b)+72)
SY= *_i64(a,uint32(b)+32)
o6=SV^(SW^(SX^SY))^Do
SZ= *_i64(a,uint32(b)+168)
S0= *_i64(a,uint32(b)+128)
S1= *_i64(a,uint32(b)+8)
S2= *_i64(a,uint32(b)+88)
o7=SZ^(S0^(S1^S2))^Dt
ch=o6^(o7<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o7)>>(uint(y)%64))),av)))
o8=ch^Dq
X= -1
*_i64(a,uint32(l0)+32)=o3^o5&(o8^X)
ci=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o1)>>(uint(y)%64))),av))|o1<<(uint(y)%64)^o7
Dv=Ds^ci
o9=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dv),tb))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dv)>>(uint(y)%64))),cP))
cj=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o6)>>(uint(y)%64))),av))|o6<<(uint(y)%64)^o4
Dw=Dp^cj
eA=10
pa=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dw),eA))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dw)>>(uint(y)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=o9^o3&(pa^X)
*_i64(a,uint32(l0)+8)=pa&(o9^X)^o5
*_i64(a,uint32(l0)+24)=pa^o8&(o3^X)
tc=3
S3= *(*int64)(unsafe.Add(a,_consts[143]))
*_i64(a,uint32(l0))=S3^o9&(o5^X)^o8
S4= *_i64(a,uint32(b)+72)
S5= *_i64(a,uint32(b)+80)
S6= *_i64(a,uint32(b)+128)
Dx=S6^cg
pb=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dx),cP))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dx)>>(uint(y)%64))),int32(23)))
S7= *_i64(a,uint32(b)+24)
Dy=S7^cj
eB=14
pc=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dy)>>(uint(y)%64))),eB))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dy),eB))
S8= *_i64(a,uint32(b)+176)
Dz=S8^ci
eC=31
pd=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dz),int32(30)))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dz)>>(uint(y)%64))),eC))
*_i64(a,uint32(l0)+64)=pb^pc&(pd^X)
DA=S5^ch
pe=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DA),av))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DA)>>(uint(y)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=pe^pd&(pb^X)
DB=S4^cf
pf=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DB)>>(uint(y)%64))),eA))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DB),eA))
*_i64(a,uint32(l0)+48)=pb&(pe^X)^pf
*_i64(a,uint32(l0)+72)=pd^pf&(pc^X)
*_i64(a,uint32(l0)+40)=pe&(pf^X)^pc
S9= *_i64(a,uint32(b)+152)
Ta= *_i64(a,uint32(b)+104)
Tb= *_i64(a,uint32(b)+160)
DC=Tb^ch
td=9
pg=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DC)>>(uint(y)%64))),td))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DC),td))
Tc= *_i64(a,uint32(b)+56)
DD=Tc^ci
ph=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DD)>>(uint(y)%64))),tc))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DD),tc))
Td= *_i64(a,uint32(b)+8)
DE=Td^cg
pi=DE<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DE)>>(uint(y)%64))),av))
*_i64(a,uint32(l0)+112)=pg^ph&(pi^X)
DF=S9^cf
te=4
pj=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DF)>>(uint(y)%64))),te))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DF),te))
DG=Ta^cj
tf=13
pk=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DG),int32(12)))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DG)>>(uint(y)%64))),tf))
*_i64(a,uint32(l0)+88)=pj&(pk^X)^ph
*_i64(a,uint32(l0)+104)=pi&(pg^X)^pj
*_i64(a,uint32(l0)+96)=pg&(pj^X)^pk
*_i64(a,uint32(l0)+80)=pk&(ph^X)^pi
Te= *_i64(a,uint32(b)+88)
Tf= *_i64(a,uint32(b)+136)
Tg= *_i64(a,uint32(b)+184)
DH=Tg^cj
eD=28
pl=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DH)>>(uint(y)%64))),eD))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DH),eD))
Th= *_i64(a,uint32(b)+40)
DI=Th^ch
tg=18
pm=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DI)>>(uint(y)%64))),tg))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DI),tg))
Ti= *_i64(a,uint32(b)+32)
DJ=Ti^cf
pn=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DJ),tf))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DJ)>>(uint(y)%64))),eB))
*_i64(a,uint32(l0)+152)=pl^pm&(pn^X)
DK=Te^cg
th=5
po=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DK)>>(uint(y)%64))),th))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DK),th))
DL=Tf^ci
pp=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DL),ez))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DL)>>(uint(y)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=po^pl&(pp^X)
*_i64(a,uint32(l0)+144)=pn&(pl^X)^pp
*_i64(a,uint32(l0)+128)=pp&(po^X)^pm
*_i64(a,uint32(l0)+120)=po&(pm^X)^pn
Tj= *_i64(a,uint32(b)+16)
Tk= *_i64(a,uint32(b)+64)
Tl= *_i64(a,uint32(b)+112)
DM=Tl^cf
ti=20
pq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DM),int32(19)))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DM)>>(uint(y)%64))),ti))
Tm= *_i64(a,uint32(b)+168)
DN=Tm^cg
pr=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DN)>>(uint(y)%64))),av))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DN),av))
Tn= *_i64(a,uint32(b)+120)
DO=Tn^ch
ps=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DO),ti))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DO)>>(uint(y)%64))),tb))
*_i64(a,uint32(l0)+176)=pq^pr&(ps^X)
DP=Tk^cj
pt=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DP),int32(27)))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DP)>>(uint(y)%64))),eD))
*_i64(a,uint32(l0)+168)=pt^ps&(pq^X)
DQ=Tj^ci
pu=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DQ)>>(uint(y)%64))),eC))<<(uint(y)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DQ),eC))
*_i64(a,uint32(l0)+160)=pq&(pt^X)^pu
*_i64(a,uint32(l0)+192)=pr^pt&(pu^X)
*_i64(a,uint32(l0)+184)=pu&(pr^X)^ps
cQ=22
DR= *_i64(a,uint32(l0)+192)
DS= *_i64(a,uint32(l0)+144)
To= *_i64(a,uint32(l0)+184)
Tp= *_i64(a,uint32(l0)+104)
Tq= *_i64(a,uint32(l0)+64)
Tr= *_i64(a,uint32(l0)+24)
pv=DS^(To^(Tp^(Tq^Tr)))
DT= *_i64(a,uint32(l0))
Ts= *_i64(a,uint32(l0)+160)
Tt= *_i64(a,uint32(l0)+120)
Tu= *_i64(a,uint32(l0)+40)
Tv= *_i64(a,uint32(l0)+80)
pw=DT^(Ts^(Tt^(Tu^Tv)))
z=32
aw=1
ck=pv^(pw<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(pw)>>(uint(z)%64))),aw)))
DU=DR^ck
eE=7
px=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DU)>>(uint(z)%64))),eE))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DU),eE))
DV= *_i64(a,uint32(l0)+96)
Tw= *_i64(a,uint32(l0)+176)
Tx= *_i64(a,uint32(l0)+136)
Ty= *_i64(a,uint32(l0)+56)
Tz= *_i64(a,uint32(l0)+16)
py=DV^(Tw^(Tx^(Ty^Tz)))
cl=py<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(py)>>(uint(z)%64))),aw))^pw
DW= *_i64(a,uint32(l0)+48)
DX=cl^DW
pz=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DX)>>(uint(z)%64))),cQ))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DX),cQ))
TA= *_i64(a,uint32(l0)+152)
TB= *_i64(a,uint32(l0)+112)
TC= *_i64(a,uint32(l0)+72)
TD= *_i64(a,uint32(l0)+32)
pA=TA^(TB^(TC^TD))^DR
TE= *_i64(a,uint32(l0)+168)
TF= *_i64(a,uint32(l0)+128)
TG= *_i64(a,uint32(l0)+8)
TH= *_i64(a,uint32(l0)+88)
pB=TE^(TF^(TG^TH))^DW
cm=pA^(pB<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(pB)>>(uint(z)%64))),aw)))
pC=cm^DT
Y= -1
*_i64(a,uint32(b)+32)=px^pz&(pC^Y)
cn=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(pv)>>(uint(z)%64))),aw))|pv<<(uint(z)%64)^pB
DY=DV^cn
tj=21
pD=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DY),tj))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DY)>>(uint(z)%64))),cQ))
co=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(pA)>>(uint(z)%64))),aw))|pA<<(uint(z)%64)^py
DZ=DS^co
eF=10
pE=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DZ),eF))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DZ)>>(uint(z)%64))),int32(11)))
*_i64(a,uint32(b)+16)=pD^px&(pE^Y)
*_i64(a,uint32(b)+8)=pE&(pD^Y)^pz
*_i64(a,uint32(b)+24)=pE^pC&(px^Y)
tk=3
TI= *(*int64)(unsafe.Add(a,_consts[144]))
*_i64(a,uint32(b))=TI^pD&(pz^Y)^pC
TJ= *_i64(a,uint32(l0)+72)
TK= *_i64(a,uint32(l0)+80)
TL= *_i64(a,uint32(l0)+128)
D0=TL^cl
pF=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D0),cQ))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D0)>>(uint(z)%64))),int32(23)))
TM= *_i64(a,uint32(l0)+24)
D1=TM^co
eG=14
pG=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D1)>>(uint(z)%64))),eG))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D1),eG))
TN= *_i64(a,uint32(l0)+176)
D2=TN^cn
eH=31
pH=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D2),int32(30)))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D2)>>(uint(z)%64))),eH))
*_i64(a,uint32(b)+64)=pF^pG&(pH^Y)
D3=TK^cm
pI=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D3),aw))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D3)>>(uint(z)%64))),int32(2)))
*_i64(a,uint32(b)+56)=pI^pH&(pF^Y)
D4=TJ^ck
pJ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D4)>>(uint(z)%64))),eF))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D4),eF))
*_i64(a,uint32(b)+48)=pF&(pI^Y)^pJ
*_i64(a,uint32(b)+72)=pH^pJ&(pG^Y)
*_i64(a,uint32(b)+40)=pI&(pJ^Y)^pG
TO= *_i64(a,uint32(l0)+152)
TP= *_i64(a,uint32(l0)+104)
TQ= *_i64(a,uint32(l0)+160)
D5=TQ^cm
tl=9
pK=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D5)>>(uint(z)%64))),tl))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D5),tl))
TR= *_i64(a,uint32(l0)+56)
D6=TR^cn
pL=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D6)>>(uint(z)%64))),tk))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D6),tk))
TS= *_i64(a,uint32(l0)+8)
D7=TS^cl
pM=D7<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D7)>>(uint(z)%64))),aw))
*_i64(a,uint32(b)+112)=pK^pL&(pM^Y)
D8=TO^ck
tm=4
pN=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D8)>>(uint(z)%64))),tm))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D8),tm))
D9=TP^co
tn=13
pO=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D9),int32(12)))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D9)>>(uint(z)%64))),tn))
*_i64(a,uint32(b)+88)=pN&(pO^Y)^pL
*_i64(a,uint32(b)+104)=pM&(pK^Y)^pN
*_i64(a,uint32(b)+96)=pK&(pN^Y)^pO
*_i64(a,uint32(b)+80)=pO&(pL^Y)^pM
TT= *_i64(a,uint32(l0)+88)
TU= *_i64(a,uint32(l0)+136)
TV= *_i64(a,uint32(l0)+184)
Ea=TV^co
eI=28
pP=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ea)>>(uint(z)%64))),eI))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ea),eI))
TW= *_i64(a,uint32(l0)+40)
Eb=TW^cm
to=18
pQ=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Eb)>>(uint(z)%64))),to))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Eb),to))
TX= *_i64(a,uint32(l0)+32)
Ec=TX^ck
pR=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ec),tn))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ec)>>(uint(z)%64))),eG))
*_i64(a,uint32(b)+152)=pP^pQ&(pR^Y)
Ed=TT^cl
tp=5
pS=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ed)>>(uint(z)%64))),tp))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ed),tp))
Ee=TU^cn
pT=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ee),eE))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ee)>>(uint(z)%64))),int32(8)))
*_i64(a,uint32(b)+136)=pS^pP&(pT^Y)
*_i64(a,uint32(b)+144)=pR&(pP^Y)^pT
*_i64(a,uint32(b)+128)=pT&(pS^Y)^pQ
*_i64(a,uint32(b)+120)=pS&(pQ^Y)^pR
TY= *_i64(a,uint32(l0)+16)
TZ= *_i64(a,uint32(l0)+64)
T0= *_i64(a,uint32(l0)+112)
Ef=T0^ck
tq=20
pU=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ef),int32(19)))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ef)>>(uint(z)%64))),tq))
T1= *_i64(a,uint32(l0)+168)
Eg=T1^cl
pV=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Eg)>>(uint(z)%64))),aw))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Eg),aw))
T2= *_i64(a,uint32(l0)+120)
Eh=T2^cm
pW=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Eh),tq))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Eh)>>(uint(z)%64))),tj))
*_i64(a,uint32(b)+176)=pU^pV&(pW^Y)
Ei=TZ^co
pX=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ei),int32(27)))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ei)>>(uint(z)%64))),eI))
*_i64(a,uint32(b)+168)=pX^pW&(pU^Y)
Ej=TY^cn
pY=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ej)>>(uint(z)%64))),eH))<<(uint(z)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ej),eH))
*_i64(a,uint32(b)+160)=pU&(pX^Y)^pY
*_i64(a,uint32(b)+192)=pV^pX&(pY^Y)
*_i64(a,uint32(b)+184)=pY&(pV^Y)^pW
Ek= *_i64(a,uint32(b)+192)
El= *_i64(a,uint32(b)+144)
T3= *_i64(a,uint32(b)+184)
T4= *_i64(a,uint32(b)+104)
T5= *_i64(a,uint32(b)+64)
T6= *_i64(a,uint32(b)+24)
pZ=El^(T3^(T4^(T5^T6)))
Em= *_i64(a,uint32(b))
T7= *_i64(a,uint32(b)+160)
T8= *_i64(a,uint32(b)+120)
T9= *_i64(a,uint32(b)+40)
Ua= *_i64(a,uint32(b)+80)
p0=Em^(T7^(T8^(T9^Ua)))
A=32
ax=1
cp=pZ^(p0<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(p0)>>(uint(A)%64))),ax)))
En=Ek^cp
eJ=7
p1=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(En)>>(uint(A)%64))),eJ))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(En),eJ))
Eo= *_i64(a,uint32(b)+96)
Ub= *_i64(a,uint32(b)+176)
Uc= *_i64(a,uint32(b)+136)
Ud= *_i64(a,uint32(b)+56)
Ue= *_i64(a,uint32(b)+16)
p2=Eo^(Ub^(Uc^(Ud^Ue)))
cq=p2<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(p2)>>(uint(A)%64))),ax))^p0
Ep= *_i64(a,uint32(b)+48)
Eq=cq^Ep
cR=22
p3=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Eq)>>(uint(A)%64))),cR))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Eq),cR))
Uf= *_i64(a,uint32(b)+152)
Ug= *_i64(a,uint32(b)+112)
Uh= *_i64(a,uint32(b)+72)
Ui= *_i64(a,uint32(b)+32)
p4=Uf^(Ug^(Uh^Ui))^Ek
Uj= *_i64(a,uint32(b)+168)
Uk= *_i64(a,uint32(b)+128)
Ul= *_i64(a,uint32(b)+8)
Um= *_i64(a,uint32(b)+88)
p5=Uj^(Uk^(Ul^Um))^Ep
cr=p4^(p5<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(p5)>>(uint(A)%64))),ax)))
p6=cr^Em
Z= -1
*_i64(a,uint32(l0)+32)=p1^p3&(p6^Z)
cs=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(pZ)>>(uint(A)%64))),ax))|pZ<<(uint(A)%64)^p5
Er=Eo^cs
tr=21
p7=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Er),tr))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Er)>>(uint(A)%64))),cR))
ct=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(p4)>>(uint(A)%64))),ax))|p4<<(uint(A)%64)^p2
Es=El^ct
eK=10
p8=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Es),eK))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Es)>>(uint(A)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=p7^p1&(p8^Z)
*_i64(a,uint32(l0)+8)=p8&(p7^Z)^p3
*_i64(a,uint32(l0)+24)=p8^p6&(p1^Z)
ts=3
Un= *(*int64)(unsafe.Add(a,_consts[145]))
*_i64(a,uint32(l0))=Un^p7&(p3^Z)^p6
Uo= *_i64(a,uint32(b)+72)
Up= *_i64(a,uint32(b)+80)
Uq= *_i64(a,uint32(b)+128)
Et=Uq^cq
p9=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Et),cR))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Et)>>(uint(A)%64))),int32(23)))
Ur= *_i64(a,uint32(b)+24)
Eu=Ur^ct
eL=14
qa=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Eu)>>(uint(A)%64))),eL))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Eu),eL))
Us= *_i64(a,uint32(b)+176)
Ev=Us^cs
eM=31
qb=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ev),int32(30)))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ev)>>(uint(A)%64))),eM))
*_i64(a,uint32(l0)+64)=p9^qa&(qb^Z)
Ew=Up^cr
qc=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ew),ax))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ew)>>(uint(A)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=qc^qb&(p9^Z)
Ex=Uo^cp
qd=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ex)>>(uint(A)%64))),eK))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ex),eK))
*_i64(a,uint32(l0)+48)=p9&(qc^Z)^qd
*_i64(a,uint32(l0)+72)=qb^qd&(qa^Z)
*_i64(a,uint32(l0)+40)=qc&(qd^Z)^qa
Ut= *_i64(a,uint32(b)+152)
Uu= *_i64(a,uint32(b)+104)
Uv= *_i64(a,uint32(b)+160)
Ey=Uv^cr
tt=9
qe=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ey)>>(uint(A)%64))),tt))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ey),tt))
Uw= *_i64(a,uint32(b)+56)
Ez=Uw^cs
qf=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ez)>>(uint(A)%64))),ts))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ez),ts))
Ux= *_i64(a,uint32(b)+8)
EA=Ux^cq
qg=EA<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EA)>>(uint(A)%64))),ax))
*_i64(a,uint32(l0)+112)=qe^qf&(qg^Z)
EB=Ut^cp
tu=4
qh=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EB)>>(uint(A)%64))),tu))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EB),tu))
EC=Uu^ct
tv=13
qi=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EC),int32(12)))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EC)>>(uint(A)%64))),tv))
*_i64(a,uint32(l0)+88)=qh&(qi^Z)^qf
*_i64(a,uint32(l0)+104)=qg&(qe^Z)^qh
*_i64(a,uint32(l0)+96)=qe&(qh^Z)^qi
*_i64(a,uint32(l0)+80)=qi&(qf^Z)^qg
Uy= *_i64(a,uint32(b)+88)
Uz= *_i64(a,uint32(b)+136)
UA= *_i64(a,uint32(b)+184)
ED=UA^ct
eN=28
qj=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ED)>>(uint(A)%64))),eN))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ED),eN))
UB= *_i64(a,uint32(b)+40)
EE=UB^cr
tw=18
qk=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EE)>>(uint(A)%64))),tw))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EE),tw))
UC= *_i64(a,uint32(b)+32)
EF=UC^cp
ql=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EF),tv))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EF)>>(uint(A)%64))),eL))
*_i64(a,uint32(l0)+152)=qj^qk&(ql^Z)
EG=Uy^cq
tx=5
qm=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EG)>>(uint(A)%64))),tx))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EG),tx))
EH=Uz^cs
qn=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EH),eJ))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EH)>>(uint(A)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=qm^qj&(qn^Z)
*_i64(a,uint32(l0)+144)=ql&(qj^Z)^qn
*_i64(a,uint32(l0)+128)=qn&(qm^Z)^qk
*_i64(a,uint32(l0)+120)=qm&(qk^Z)^ql
UD= *_i64(a,uint32(b)+16)
UE= *_i64(a,uint32(b)+64)
UF= *_i64(a,uint32(b)+112)
EI=UF^cp
ty=20
qo=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EI),int32(19)))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EI)>>(uint(A)%64))),ty))
UG= *_i64(a,uint32(b)+168)
EJ=UG^cq
qp=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EJ)>>(uint(A)%64))),ax))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EJ),ax))
UH= *_i64(a,uint32(b)+120)
EK=UH^cr
qq=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EK),ty))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EK)>>(uint(A)%64))),tr))
*_i64(a,uint32(l0)+176)=qo^qp&(qq^Z)
EL=UE^ct
qr=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EL),int32(27)))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EL)>>(uint(A)%64))),eN))
*_i64(a,uint32(l0)+168)=qr^qq&(qo^Z)
EM=UD^cs
qs=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EM)>>(uint(A)%64))),eM))<<(uint(A)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EM),eM))
*_i64(a,uint32(l0)+160)=qo&(qr^Z)^qs
*_i64(a,uint32(l0)+192)=qp^qr&(qs^Z)
*_i64(a,uint32(l0)+184)=qs&(qp^Z)^qq
m.G0=b+208
return
}
func Fn20912(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,j,g,k,e,l,n,f,o,p,q,r,s,t,u int32
var v,h,w,d int32
var b int64
c=0
if l2==c{d=c
goto b
}
i= *_i32(a,uint32(l2)+32)
if i!=0{d=c
goto b
}
j= *_i32(a,uint32(l2)+124)
if j!=0{d=c
goto b
}
g= *_i32(a,uint32(l2))
k= *_i32(a,uint32(g)+12)
if l1!=k{d=c
goto b
}
e=Fn17984(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e==0{d=c
goto b
}
n= *_i32(a,uint32(g)+16)
f=Fn18826(m,n,9126479,1864)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if f==0{goto d
}
b=0
*_i64(a,uint32(l2)+44)=b
*_i32(a,uint32(l2)+32)=f
*_i32(a,uint32(l2)+28)=l2+88
*_i32(a,uint32(l2)+24)=l2+56
r= *_i32(a,uint32(l2))
s= *_i32(a,uint32(r)+40)
*_i64(a,uint32(l2)+56)=b
*_i64(a,uint32(l2)+64)=b
*_i64(a,uint32(l2)+72)=b
*_i64(a,uint32(l2)+80)=b
*_i64(a,uint32(l2)+88)=b
*_i64(a,uint32(l2)+96)=b
*_i64(a,uint32(l2)+104)=b
*_i64(a,uint32(l2)+112)=b
*_i32(a,uint32(l2)+36)=f+s<<9
t=Fn20913(m,l0,e,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{h=1
goto e
}
c:Fn20904(m,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h=0
e:Fn17985(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=h
b:return d
a:return 0
d:Fn18829(m,0,9126479,1587)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn18829(m,0,9126479,1588)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto c
goto c
}
func Fn21534(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,h,d,e,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x int32
var y,f,b int64
g= *_i32(a,uint32(l0))
if l1!=0{goto b
}
c= *_i32(a,uint32(l0)+64)
if c==0{goto b
}
y= *_i64(a,uint32(l0)+8)
d=c
f=y
e=0
c:i= *_i32(a,uint32(l0)+16)
Fn18829(m,i,9130851,147)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+32)
Fn18829(m,k,9130851,149)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+40)
Fn18829(m,n,9130851,150)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+48)
q= *_i32(a,uint32(l0)+52)
Fn18831(m,p,q,9130851,151)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+24)
t= *_i32(a,uint32(l0)+28)
Fn18831(m,s,t,9130851,152)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+56)
w= *_i32(a,uint32(l0)+60)
Fn18831(m,v,w,9130851,153)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b=0
*_i64(a,uint32(l0)+60)=b
*_i64(a,uint32(l0)+52)=b
*_i64(a,uint32(l0)+44)=b
*_i64(a,uint32(l0)+36)=b
*_i64(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+20)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=g
if e==0{goto d
}
e:return
b:Fn20067(m,l0+8)
a=m.M
h=m.ExcPending
if h==0{d=0
f=0
e=1
goto c
}
a:return
d: *_i64(a,uint32(l0)+8)=f
*_i32(a,uint32(l0)+64)=d
goto e
}
func Fn21618(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,q,d,j,g,e,f,r,s,c,k,l,n,t,u,h int32
var v,o,p,w,x,y,z,A,B,b int32
i=0
q=m.G0
d=q-16
m.G0=d
if l0==i{goto e
}
if l1==0{goto c
}
j= *_i32(a,uint32(l1))
if j==0{goto c
}
g=l1
e=j
f=i
f:r=int32(*_u8(a,uint32(e)))
if r!=115{c=f
goto d
}
s=Fn37990(m,8873217,e+1)
a=m.M
if s!=0{c=f
goto d
}
if f!=0{goto g
}
c=g
d:k=g+20
l= *_i32(a,uint32(k))
if l!=0{g=k
e=l
f=c
goto f
}
if c==0{goto c
}
n= *_i32(a,uint32(l0+4))
if n==0{goto h
}
o=0
p=Fn18082(m,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if p<=0{b=o
goto b
}
x=Fn18902(m,c,p)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{b=o
goto b
}
c:b=1
b:m.G0=d+16
return b
e:b=0
goto b
g:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9111795,140,8674483)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(d))=e
Fn17930(m,57,252,9040380,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=0
goto b
h:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9130730,208,8870342)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,57,129,h,h)
a=m.M
v=m.ExcPending
if v==0{b=h
goto b
}
a:return 0
}
func Fn21947(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,h,i,j,k,l,n,o,p,q,r,s,t,u,v,w int32
var c,x,y,z,A,B,C,D,E,b,F,G,H,I,J,K int32
var L,N,O,P,Q,R,d,e,f int32
if l4!=0{goto c
}
if l2==0{goto d
}
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(z)+12)
B= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(B)+8)
D=Fn21970(m,x,y,9137268,l0,0,l1,A,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto b
}
b=1
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(H)+12)
J= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(J)+8)
L=Fn21970(m,F,G,9137268,l0,b,l1,I,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{e=b
f=b
goto e
}
b:O= *_i32(a,uint32(l0)+16)
Fn18570(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+20)
Fn18570(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i64(a,uint32(l0)+16)=0
d=0
e=d
f=d
e: *_i32(a,uint32(l0)+24)=e
return f
c:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(i)+4)
k= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(k)+12)
n=Fn21970(m,g,h,8438167,l0,0,l3,j,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(r)+4)
t= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(t)+12)
v=Fn21970(m,p,q,8438167,l0,1,l3,s,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto b
}
*_i32(a,uint32(l0)+24)=2
return 1
a:return 0
d:c=1
*_i32(a,uint32(l0)+24)=c
return c
}
func Fn22897(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,c,p,q,h,i,j,k,l,n,o int32
if l1!=0{goto c
}
b= -336
d:d= *_i32(a,uint32(b)+uint32(_consts[146]))
if d!=0{goto e
}
f:if b==0{goto a
}
e= *_i32(a,uint32(b)+uint32(_consts[147]))
if e!=0{goto g
}
h:f= *_i32(a,uint32(b)+uint32(_consts[148]))
if f!=0{goto i
}
j:g= *_i32(a,uint32(b)+uint32(_consts[149]))
if g!=0{goto k
}
l:b=b+48
goto d
b:return o
a:o=0
goto b
c:c= -348
m:p= *_i32(a,uint32(c)+uint32(_consts[150]))
q=Fn37990(m,l1,p)
a=m.M
if q!=0{goto n
}
j= *_i32(a,uint32(c)+uint32(_consts[147]))
if j==0{goto o
}
l=j
p:if l2!=0{goto q
}
n=l
r: *_i32(a,uint32(c)+uint32(_consts[151]))=n
goto a
e: *_i32(a,uint32(b)+uint32(_consts[152]))=d
goto f
g: *_i32(a,uint32(b)+uint32(_consts[151]))=e
goto h
i: *_i32(a,uint32(b)+uint32(_consts[153]))=f
goto j
k: *_i32(a,uint32(b)+uint32(_consts[154]))=g
goto l
n:h=12
i=c+h
if i!=0{c=i
goto m
}
o=h
goto b
o:k= *_i32(a,uint32(c)+uint32(_consts[151]))
*_i32(a,uint32(c)+uint32(_consts[147]))=k
l=k
goto p
q:n=l2
goto r
}
func Fn22902(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var g,r,s,c int64
var h,i,t,j,k,u,b,e,v,w,l,d,x,y,z,A int32
var n,o,p,B,C,D,q int32
var f float64
_=A
g=0
h=24564760
if l0==0{b=h
goto b
}
i= *_i32(a,uint32(l0)+120)
if i==0{goto c
}
t=int32(*_u16(a,uint32(l0)+144))
if uint32(t)<=uint32(l1){goto c
}
b=i+l1*40
b:e=int32(*_u16(a,uint32(b)+16))
if e&36!=0{goto e
}
if e&8!=0{goto f
}
if e&18==0{c=g
goto a
}
v= *_i32(a,uint32(b)+8)
if v==0{c=g
goto a
}
w=m.G0
l=16
d=w-l
m.G0=d
*_i64(a,uint32(d)+8)=0
x= *_i32(a,uint32(b)+8)
y= *_i32(a,uint32(b)+12)
z=int32(*_u8(a,uint32(b)+18))
A=Fn23037(m,x,d+8,y,z)
a=m.M
s= *_i64(a,uint32(d)+8)
m.G0=d+l
c=s
a:if l0!=0{goto g
}
h:return c
c:j= *_i32(a,uint32(l0))
k=25
*_i32(a,uint32(j)+64)=k
Fn22921(m,j,k)
a=m.M
u=m.ExcPending
if u==0{b=h
goto b
}
i:return 0
e:r= *_i64(a,uint32(b))
c=r
goto a
f:f= *_f64(a,uint32(b))
if base.F64_lt(f,float64(-9.223372036854775e+18))!=0{goto j
}
if base.F64_gt(f,float64(9.223372036854775e+18))!=0{goto k
}
c=base.I64_trunc_sat_f64_s(f)
goto a
j:c=int64(-9223372036854775807-1)
goto a
k:c=9223372036854775807
goto a
g:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+36)
if o==0{goto l
}
d:C=Fn22912(m,n,o)
a=m.M
D=m.ExcPending
if D!=0{goto i
}
q=C
m: *_i32(a,uint32(l0)+36)=q
goto h
l:p=0
B=int32(*_u8(a,uint32(n)+87))
if B==p{q=p
goto m
}
goto d
goto d
}
func Fn22905(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,r,s,c int64
var h,i,t,j,k,u,b,e,v,w,l,d,x,y,z,A int32
var n,o,p,B,C,D,q int32
var f float64
_=A
g=0
h=24564760
if l0==0{b=h
goto b
}
i= *_i32(a,uint32(l0)+120)
if i==0{goto c
}
t=int32(*_u16(a,uint32(l0)+144))
if uint32(t)<=uint32(l1){goto c
}
b=i+l1*40
b:e=int32(*_u16(a,uint32(b)+16))
if e&36!=0{goto e
}
if e&8!=0{goto f
}
if e&18==0{c=g
goto a
}
v= *_i32(a,uint32(b)+8)
if v==0{c=g
goto a
}
w=m.G0
l=16
d=w-l
m.G0=d
*_i64(a,uint32(d)+8)=0
x= *_i32(a,uint32(b)+8)
y= *_i32(a,uint32(b)+12)
z=int32(*_u8(a,uint32(b)+18))
A=Fn23037(m,x,d+8,y,z)
a=m.M
s= *_i64(a,uint32(d)+8)
m.G0=d+l
c=s
a:if l0!=0{goto g
}
h:return base.I32_wrap_i64(c)
c:j= *_i32(a,uint32(l0))
k=25
*_i32(a,uint32(j)+64)=k
Fn22921(m,j,k)
a=m.M
u=m.ExcPending
if u==0{b=h
goto b
}
i:return 0
e:r= *_i64(a,uint32(b))
c=r
goto a
f:f= *_f64(a,uint32(b))
if base.F64_lt(f,float64(-9.223372036854775e+18))!=0{goto j
}
if base.F64_gt(f,float64(9.223372036854775e+18))!=0{goto k
}
c=base.I64_trunc_sat_f64_s(f)
goto a
j:c=int64(-9223372036854775807-1)
goto a
k:c=9223372036854775807
goto a
g:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+36)
if o==0{goto l
}
d:C=Fn22912(m,n,o)
a=m.M
D=m.ExcPending
if D!=0{goto i
}
q=C
m: *_i32(a,uint32(l0)+36)=q
goto h
l:p=0
B=int32(*_u8(a,uint32(n)+87))
if B==p{q=p
goto m
}
goto d
goto d
}
func Fn22974(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,c,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C int32
_,_=w,y
d=m.G0
e=m.G4
if d-e<65536{goto f
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
g= *_i32(a,uint32(b))
c=g-1
*_i32(a,uint32(b))=c
if c!=0{goto b
}
h= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(b)+4)
m.T0[i].(func(*base.Module,int32))(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if l0==0{goto d
}
k= *_i32(a,uint32(l0)+356)
if uint32(k)<=uint32(b){goto e
}
l= *_i32(a,uint32(l0)+348)
if uint32(l)<=uint32(b){goto g
}
o= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(o){goto e
}
p= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=p
*_i32(a,uint32(l0)+336)=b
c:C=m.G0
m.G0=C+32
return
f:base.Wasm_trap_unreachable()
for{}
b:goto c
a:return
d:s= *(*int32)(unsafe.Add(a,_consts[155]))
if s!=0{goto h
}
i:A= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
e:q= *_i32(a,uint32(l0)+528)
if q==0{goto d
}
Fn22852(m,l0,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
g:n= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=n
*_i32(a,uint32(l0)+344)=b
goto c
h:t= *(*int32)(unsafe.Add(a,_consts[157]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=28166848
x= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=x-u
y=28166884
z= *(*int32)(unsafe.Add(a,_consts[159]))
*(*int32)(unsafe.Add(a,_consts[159]))=z-1
goto i
}
func Fn22976(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,b,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A int32
_,_=u,w
c=m.G0
d=m.G4
if c-d<65536{goto e
}
e=m.G0
m.G0=e-32
if l0!=0{goto f
}
a:A=m.G0
m.G0=A+32
return
e:base.Wasm_trap_unreachable()
for{}
f:f=int32(*_u8(a,uint32(l0)+17))
if f&144==0{goto g
}
h:Fn22978(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i:b= *_i32(a,uint32(l0)+20)
if b==0{goto c
}
i= *_i32(a,uint32(b)+356)
if uint32(i)<=uint32(l0){goto d
}
j= *_i32(a,uint32(b)+348)
if uint32(j)<=uint32(l0){goto j
}
l= *_i32(a,uint32(b)+352)
if uint32(l0)<uint32(l){goto d
}
n= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l0))=n
*_i32(a,uint32(b)+336)=l0
goto a
g:g= *_i32(a,uint32(l0)+24)
if g==0{goto i
}
goto h
b:return
c:q= *(*int32)(unsafe.Add(a,_consts[155]))
if q!=0{goto k
}
l:y= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[y].(func(*base.Module,int32))(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto a
d:o= *_i32(a,uint32(b)+528)
if o==0{goto c
}
Fn22852(m,b,l0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
j:k= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l0))=k
*_i32(a,uint32(b)+344)=l0
goto a
k:r= *(*int32)(unsafe.Add(a,_consts[157]))
s=m.T0[r].(func(*base.Module,int32)int32)(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u=28166848
v= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=v-s
w=28166884
x= *(*int32)(unsafe.Add(a,_consts[159]))
*(*int32)(unsafe.Add(a,_consts[159]))=x-1
goto l
}
func Fn23002(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,k,l,f,d,n,o,p,q,r,c,g,h,s,t,u int32
var v,e,i,w,j,x,y,z,A,B int32
var C,D int64
_,_,_=p,t,A
b= *_i32(a,uint32(l0))
k=int32(*_u8(a,uint32(b)+17))
if k&144!=0{goto e
}
f:f= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+16)=f
C= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=C
D= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=D
d=f& -4097
*_u16(a,uint32(b)+16)=uint16(d)
if f&18==0{c=d
goto b
}
n=int32(*_u8(a,uint32(l1)+17))
if n&32!=0{c=d
goto b
}
o=d|16384
*_u16(a,uint32(b)+16)=uint16(o)
p=Fn22989(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u16(a,uint32(b)+16))
c=r
b:g=int32(*_u8(a,uint32(l0)+24))
if c&2==0{goto g
}
h=g&255
s=int32(*_u8(a,uint32(b)+18))
if h==s{e=c
goto c
}
t=Fn22994(m,b,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=int32(*_u16(a,uint32(b)+16))
e=v
c:if e&18==0{goto d
}
i= *_i32(a,uint32(b)+12)
if e&1024!=0{goto h
}
j=i
i:x= *_i32(a,uint32(b)+20)
y= *_i32(a,uint32(x)+120)
if j<=y{goto d
}
*_i32(a,uint32(l0)+20)=18
z= *_i32(a,uint32(l0))
A=Fn22917(m,z,8861223,-1,1,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:return
e:Fn22918(m,b)
a=m.M
l=m.ExcPending
if l==0{goto f
}
a:return
g: *_u8(a,uint32(b)+18)=uint8(g)
e=c
goto c
h:w= *_i32(a,uint32(b))
j=w+i
goto i
}
func Fn23009(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,b,l,e,f,n,o,p,g,h,q,r,i,d,s,t int32
var j,u,v,w,x,c int32
var y,z int64
k=m.G0
b=k-16
m.G0=b
l=1
*_u16(a,uint32(l3)+16)=uint16(l)
if 2147483390<uint32(l2){c=7
goto a
}
e= *_i32(a,uint32(l0)+20)
y=int64(*_u32(a,uint32(e)+48))
z=int64(*_u32(a,uint32(e)+36))
if uint64(y*z)<uint64(base.I64_extend_i32_u(l2)+base.I64_extend_i32_u(l1)){goto d
}
o= *_i32(a,uint32(l3)+24)
if l2<o{goto e
}
h=Fn22914(m,l3,l2+1,0)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if h!=0{c=h
goto a
}
r= *_i32(a,uint32(l3)+8)
i=r
f:d=Fn23065(m,l0,l1,l2,i,0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if d==0{goto g
}
v=int32(*_u8(a,uint32(l3)+17))
if v&144==0{goto h
}
c:Fn22978(m,l3)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c=d
a:m.G0=b+16
return c
d: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=87090
*_i32(a,uint32(b))=8713303
f=11
Fn22847(m,f,9158234,b)
a=m.M
n=m.ExcPending
if n==0{c=f
goto a
}
b:return 0
e:p=1
*_u16(a,uint32(l3)+16)=uint16(p)
g= *_i32(a,uint32(l3)+32)
*_i32(a,uint32(l3)+8)=g
i=g
goto f
g:t= *_i32(a,uint32(l3)+8)
j=0
*_u8(a,uint32(t+l2))=uint8(j)
*_i32(a,uint32(l3)+12)=l2
u=16
*_u16(a,uint32(l3)+16)=uint16(u)
c=j
goto a
h:w= *_i32(a,uint32(l3)+24)
if w==0{c=d
goto a
}
goto c
goto c
}
func Fn23237(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,o,g,j,k,p,c,q,b,l,r,d,s,t,u,v int32
var w,e,x,y,z,h,A,f int32
var n,B int64
i=0
o= *_i32(a,uint32(l0)+408)
if o==i{goto e
}
g=i
j= -1
f:k=j+1
p= *_i32(a,uint32(l0)+384)
if p<=k{goto g
}
c=0
q= *_i32(a,uint32(l0)+408)
b= *_i32(a,uint32(q+g))
l= *_i32(a,uint32(b)+8)
if l==c{f=c
goto a
}
r= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(r))
s= *_i32(a,uint32(d))
if s<2{f=c
goto a
}
t= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=t+1
switch l1{case 0:goto h
default:case 2:goto i
}
w= *_i32(a,uint32(d)+84)
e=w
b:if e==0{h=c
goto c
}
x= *_i32(a,uint32(b)+20)
if x<=l2{h=c
goto c
}
n= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=n& -268435457
y=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l,l2)
a=m.M
z=m.ExcPending
if z!=0{goto d
}
B= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=B|n&268435456
h=y
c:Fn22950(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto d
}
f=h
a:if f==0{g=g+4
j=k
goto f
}
return f
e:return 0
g:return 0
i:v= *_i32(a,uint32(d)+88)
e=v
goto b
h: *_i32(a,uint32(b)+20)=l2+1
u= *_i32(a,uint32(d)+80)
e=u
goto b
d:return 0
}
func Fn23399(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,e,o,j,k,f,d,c,b,p,q,r,s,t,u,v int32
var w,g,x,h,y,l,z,A int32
var n int64
i=l1
e= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l0)+8)
if!(uint32(o)<=uint32(e)){*_i32(a,uint32(l0)+4)=e+1
A= *_i32(a,uint32(l0))
*_u8(a,uint32(A+e))=uint8(i)
return
}
j= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l0)+8)
if k!=0{goto d
}
f=100
e:if uint32(f)<uint32(j+1){goto f
}
d=f
g:n=base.I64_extend_i32_u(d)
c= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l0))
if b==0{goto h
}
r= *_i32(a,uint32(c)+356)
if uint32(r)<=uint32(b){goto a
}
s= *_i32(a,uint32(c)+348)
if uint32(s)<=uint32(b){goto i
}
t= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(t){goto a
}
u=int32(*_u16(a,uint32(c)+310))
if uint32(d)<=uint32(u){h=b
goto b
}
a:v=Fn22873(m,c,b,n)
a=m.M
w=m.ExcPending
if w!=0{goto j
}
g=v
k:if g!=0{h=g
goto b
}
x=1
*_u8(a,uint32(l0)+35)=uint8(x)
c:return
d:f=k<<1
goto e
f:d=j+101
goto g
b: *_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0))=h
y=int32(*_u8(a,uint32(l0)+35))
if y!=0{goto c
}
l= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=l+1
z= *_i32(a,uint32(l0))
*_u8(a,uint32(l+z))=uint8(i)
goto c
h:p=Fn22872(m,c,n)
a=m.M
q=m.ExcPending
if q==0{g=p
goto k
}
j:return
i:if 129<=uint32(d){goto a
}
h=b
goto b
}
func Fn23411(m*base.Module,l0 int32){a:=m.M
var d,e,f,c,g,b,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_,_=t,v
d=m.G0
e=m.G4
if d-e<65536{goto e
}
f=m.G0
m.G0=f-32
if l0!=0{goto f
}
a:z=m.G0
m.G0=z+32
return
e:base.Wasm_trap_unreachable()
for{}
f:c= *_i32(a,uint32(l0)+24)
if 2<=uint32(c){goto g
}
Fn23377(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
if b==0{goto c
}
h= *_i32(a,uint32(b)+356)
if uint32(h)<=uint32(l0){goto d
}
i= *_i32(a,uint32(b)+348)
if uint32(i)<=uint32(l0){goto h
}
k= *_i32(a,uint32(b)+352)
if uint32(l0)<uint32(k){goto d
}
l= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l0))=l
*_i32(a,uint32(b)+336)=l0
goto a
g: *_i32(a,uint32(l0)+24)=c-1
goto a
b:return
c:p= *(*int32)(unsafe.Add(a,_consts[155]))
if p!=0{goto i
}
j:x= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[x].(func(*base.Module,int32))(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto a
d:n= *_i32(a,uint32(b)+528)
if n==0{goto c
}
Fn22852(m,b,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto a
h:j= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l0))=j
*_i32(a,uint32(b)+344)=l0
goto a
i:q= *(*int32)(unsafe.Add(a,_consts[157]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t=28166848
u= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=u-r
v=28166884
w= *(*int32)(unsafe.Add(a,_consts[159]))
*(*int32)(unsafe.Add(a,_consts[159]))=w-1
goto j
}
func Fn23436(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,r,j,s,c,d,t,u,b,k,i,v,e,f,g,l int32
var n,w,o,p,q,x,y,z,A int32
h=0
if l1==h{goto a
}
r= *_i32(a,uint32(l1))
j= *_i32(a,uint32(l2))
if j==0{b=h
goto c
}
s= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l2)+4)
d=Fn22872(m,s,base.I64_extend_i32_u(c)+1)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
if d==0{b=h
goto c
}
if c!=0{goto e
}
f:u=0
*_u8(a,uint32(d+c))=uint8(u)
b=d
c:k=l1+r<<4-4
*_i32(a,uint32(k))=b
if b==0{goto b
}
i=int32(*_u8(a,uint32(b)))
v=int32(*_i8(a,uint32(i)+uint32(_consts[160])))
if 0<=v{goto b
}
if i==91{goto g
}
e=i
h:f=1
g=b
i:l=int32(*_u8(a,uint32(f+b)))
if e==l{goto j
}
o=f
p=l
k: *_u8(a,uint32(g))=uint8(p)
q=1
f=o+q
g=g+q
goto i
a:return
d:return
e:base.MemoryCopy(m,d,j,c)
goto f
b:y=int32(*_u8(a,uint32(l0)+220))
if uint32(y)<2{goto a
}
z= *_i32(a,uint32(k))
Fn23440(m,l0,z,l2)
a=m.M
A=m.ExcPending
if A!=0{goto d
}
goto a
g:e=93
goto h
l:x=0
*_u8(a,uint32(g))=uint8(x)
goto b
j:n=f+1
w=int32(*_u8(a,uint32(b+n)))
if w!=e{goto l
}
o=n
p=e
goto k
}
func Fn23696(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,o,b,j,p,q,g,r,s,k,e,f,l,h,n,t int32
var u,v,w,i,c int32
d=0
o=m.G0
b=o-32
m.G0=b
if l2==d{c=d
goto a
}
j= *_i32(a,uint32(l0))
p=int32(*_u8(a,uint32(j)+87))
if p!=0{c=d
goto a
}
q=int32(*_u8(a,uint32(l0)+220))
if 1<uint32(q){c=d
goto a
}
g= *_i32(a,uint32(l2))
r= *_i32(a,uint32(j)+128)
if r<g{goto c
}
if g<=0{c=d
goto a
}
k= *_i32(a,uint32(l1)+20)
e=l2+20
f=1
l=g
d:h=int32(*_u16(a,uint32(e)))
if h!=0{goto e
}
i=l
f:if f<i{e=e+16
f=f+1
l=i
goto d
}
c=0
a:m.G0=b+32
return c
c: *_i32(a,uint32(b))=l3
Fn22913(m,l0,8900882,b)
a=m.M
s=m.ExcPending
if s==0{c=1
goto a
}
b:return 0
e:n= *_i32(a,uint32(k))
if n<h{goto g
}
u= *_i32(a,uint32(e-12))
Fn23685(m,l0,k,h-1,u,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *_i32(a,uint32(l2))
i=w
goto f
g: *_i32(a,uint32(b)+24)=n
*_i32(a,uint32(b)+20)=l3
*_i32(a,uint32(b)+16)=f
Fn22913(m,l0,9101719,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c=1
goto a
}
func Fn23767(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,b,i,p,q,r,s,t,u,v,c,j,w,k,x int32
var y,e,l,n,h,z,A,B,C,d,o,D int32
_=A
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+12)
if g==0{goto a
}
b= *_i32(a,uint32(l0))
i= *_i32(a,uint32(b)+8)
if i==0{goto d
}
c=i
e:j= *_i32(a,uint32(f)+8)
if j!=0{goto f
}
k=0
g:x= *_i32(a,uint32(g))
if x<=0{goto a
}
y= *_i32(a,uint32(f)+76)
e=0
h:l=e+l2
n=e+(k+y)
h= *_i32(a,uint32(c)+108)
z= *_i32(a,uint32(c)+112)
if z<=h{goto i
}
*_i32(a,uint32(c)+108)=h+1
C= *_i32(a,uint32(c)+104)
d=C+h*20
*_i32(a,uint32(d)+16)=0
*_i32(a,uint32(d)+12)=l
*_i32(a,uint32(d)+8)=n
*_i32(a,uint32(d)+4)=l1
*_i32(a,uint32(d))=96
b:o=e+1
D= *_i32(a,uint32(g))
if o<D{e=o
goto h
}
a:return
d:p= *_i32(a,uint32(b)+120)
if p!=0{goto c
}
q= *_i32(a,uint32(b))
r=int32(*_u8(a,uint32(q)+80))
if r&8!=0{goto c
}
s=int32(*_u16(a,uint32(b)+27))
t=s|128
*_u16(a,uint32(b)+27)=uint16(t)
c:u=Fn23043(m,b)
a=m.M
v=m.ExcPending
if v==0{c=u
goto e
}
j:return
f:w= *_i32(a,uint32(j))
k=w
goto g
i:A=Fn23055(m,c,96,l1,n,l)
a=m.M
B=m.ExcPending
if B!=0{goto j
}
goto b
goto b
}
func Fn23806(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,i,j,w,x,y,z,c,e,k,l,g,n,o,p,q int32
var d,h,r,s,t,u,f,A,B,C int32
var v int64
b= *_i32(a,uint32(l2))
if b==0{goto a
}
i=int32(*_u16(a,uint32(b)+16))
j=514
if i&j!=j{goto b
}
w=int32(*_u8(a,uint32(b)+18))
if w!=1{goto b
}
x= *_i32(a,uint32(b)+8)
c=x
c:if c==0{goto a
}
e=int32(*_u8(a,uint32(c)))
if e==0{goto a
}
if 192<=uint32(e){goto d
}
u=e
e:v=base.I64_extend_i32_s(u)
f= *_i32(a,uint32(l0))
A=int32(*_u8(a,uint32(f)+17))
if A&144!=0{goto f
}
C=4
*_u16(a,uint32(f)+16)=uint16(C)
*_i64(a,uint32(f))=v
a:return
b:if i&1!=0{goto a
}
y=Fn22866(m,b,1)
a=m.M
z=m.ExcPending
if z==0{c=y
goto c
}
g:return
d:k=int32(*_u8(a,uint32(e)+uint32(_consts[161])))
l=int32(*_i8(a,uint32(c)+1))
if l<= -65{goto h
}
d=k
i:h=65533
if d&-2048==55296{goto j
}
r=d
k:if uint32(d)<128{goto l
}
s=r
m:if d&-2==65534{goto n
}
t=s
o:u=t
goto e
h:g=c+2
n=l
o=k
p:p=n&63|o<<6
q=int32(*_i8(a,uint32(g)))
if q< -64{g=g+1
n=q
o=p
goto p
}
d=p
goto i
j:r=h
goto k
l:s=h
goto m
n:t=h
goto o
f:Fn22916(m,f,v)
a=m.M
B=m.ExcPending
if B!=0{goto g
}
return
}
func Fn23886(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,n,o,p,f,e,q int64
var j,r,s,t,u,b,c,g,v,w,k,d,x,y,z,A int32
var l,B,C,D int32
var h float64
_,_=A,C
i=0
j= *_i32(a,uint32(l0)+8)
r=int32(*_i16(a,uint32(j)+16))
if 0<=r{goto d
}
u= *_i32(a,uint32(j)+8)
b=u
e:if b!=0{goto f
}
g:return
d:s=Fn23012(m,l0,24)
a=m.M
t=m.ExcPending
if t==0{b=s
goto e
}
h:return
f:n= *_i64(a,uint32(b))
if n!=0{goto a
}
c= *_i32(a,uint32(l2))
g=int32(*_u16(a,uint32(c)+16))
if g&36!=0{goto i
}
if g&8!=0{goto j
}
if g&18==0{f=i
goto b
}
v= *_i32(a,uint32(c)+8)
if v==0{f=i
goto b
}
w=m.G0
k=16
d=w-k
m.G0=d
*_i64(a,uint32(d)+8)=0
x= *_i32(a,uint32(c)+8)
y= *_i32(a,uint32(c)+12)
z=int32(*_u8(a,uint32(c)+18))
A=Fn23037(m,x,d+8,y,z)
a=m.M
p= *_i64(a,uint32(d)+8)
m.G0=d+k
e=p
c: *_i64(a,uint32(b)+8)=e
if 0<e{goto a
}
k:l=1
*_i32(a,uint32(l0)+20)=l
B= *_i32(a,uint32(l0))
C=Fn22917(m,B,8668726,-1,l,-1)
a=m.M
D=m.ExcPending
if D!=0{goto h
}
a:q= *_i64(a,uint32(b))
*_i64(a,uint32(b))=q+1
goto g
i:o= *_i64(a,uint32(c))
e=o
goto c
l:e=base.I64_trunc_sat_f64_s(h)
goto c
b: *_i64(a,uint32(b)+8)=f
goto k
j:h= *_f64(a,uint32(c))
if base.F64_lt(h,float64(-9.223372036854775e+18))!=0{f=int64(-9223372036854775807-1)
goto b
}
if base.F64_gt(h,float64(9.223372036854775e+18))==0{goto l
}
*_i64(a,uint32(b)+8)=9223372036854775807
goto a
}
func Fn23927(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,l,b,n,f,o,g,c,h,i,p,q,r,s,d,t int32
var j,u,v,k,w,x,y int32
_=u
e=0
l=m.G0
b=l-160
m.G0=b
*_i32(a,uint32(b)+28)=e
*_i64(a,uint32(b)+20)=0
n= *_i32(a,uint32(l2))
f=Fn23915(m,l0,n,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+12)=f
if f!=0{goto d
}
e:m.G0=b+160
return
a:return
d: *_i32(a,uint32(b)+32)=l0
*_i64(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=100
*_i32(a,uint32(b)+36)=b+58
g=1
*_u16(a,uint32(b)+56)=uint16(g)
*_i32(a,uint32(b)+16)=b+32
if l1==g{goto b
}
c= *_i32(a,uint32(l2)+4)
if c==0{goto b
}
h=int32(*_u16(a,uint32(c)+16))
i=514
if h&i!=i{goto c
}
p=int32(*_u8(a,uint32(c)+18))
if p!=1{goto c
}
q= *_i32(a,uint32(c)+8)
d=q
f: *_i32(a,uint32(b)+20)=d
if d!=0{goto g
}
b: *_i32(a,uint32(b)+20)=9718051
j=4
h: *_i32(a,uint32(b)+24)=j
u=Fn23928(m,b+12,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=0
Fn23403(m,b+32,k,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+12)
Fn23411(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto e
g:t=Fn37997(m,d)
a=m.M
j=t
goto h
c:if h&1!=0{goto b
}
r=Fn22866(m,c,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=r
goto f
}
func Fn24072(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var k,l,b,n,o,f,p,q,r,g,s,t,h,u,v,w int32
var c,x,y,d,e,i,z,A,B int32
var j,C int64
k= *_i32(a,uint32(l1)+32)
l= *_i32(a,uint32(k)+12)
b= *_i32(a,uint32(l)+36)
if l2!=0{goto e
}
v=Fn24079(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c=v
f:if c!=0{goto c
}
x=int32(*_u8(a,uint32(b)+16))
if x!=0{goto c
}
y= *_i32(a,uint32(l1)+32)
d= *_i32(a,uint32(y)+12)
e= *_i32(a,uint32(d)+36)
i= *_i32(a,uint32(e)+12)
*_i32(a,uint32(d)+8)=i
z= *_i32(a,uint32(l0)+4)
A= *_i32(a,uint32(z)+68)
if A==0{goto g
}
h:C= *_i64(a,uint32(e))
*_i64(a,uint32(l1)+24)=C
*_i32(a,uint32(l1)+8)=base.B2i32(i==0)
return c
e:n= *_i32(a,uint32(b)+52)
if n==0{goto i
}
f= *_i32(a,uint32(b)+28)
d:Fn24078(m,f,b,1,l3)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q= *_i32(a,uint32(f)+44)
if q!=0{goto a
}
r=int32(*_u8(a,uint32(b)+16))
if r!=0{goto a
}
g= *_i32(a,uint32(b)+56)
s= *_i32(a,uint32(b)+72)
t=int32(*_u16(a,uint32(s)+4))
j= *_i64(a,uint32(b+t*104)+168)
if base.B2i32(g==0)&base.B2i32(l3<=j)!=0{goto a
}
if g==0{goto d
}
if l3<j{goto d
}
a:h= *_i32(a,uint32(b)+28)
u= *_i32(a,uint32(h)+44)
*_i32(a,uint32(h)+44)=0
c=u
goto f
i:Fn24077(m,b,l3)
a=m.M
o=m.ExcPending
if o==0{goto a
}
b:return 0
c: *_i32(a,uint32(l1)+4)=1
*_i32(a,uint32(l1)+8)=0
return c
g:B= *_i32(a,uint32(e)+8)
*_i32(a,uint32(d)+4)=B
goto h
}
func Fn24084(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var P,Q,R,o,b,S,c,p,e,u,T,f,v,U,w,g int32
var x,q,y,z,A,B,V,W,h,X,Y,C,Z,aa,ab,D int32
var ac,ad,ae,r,af,ag,ah,ai,aj,ak,al,am,an,ao,E,ap int32
var aq,d,s,i,F,ar,j,G,as,H,k,I,t,J,K,L int32
var N,at,au,l,av,aw,O,ax,ay,az int32
var aA,aB,n,aC,aD,aE,aF int64
_,_=aj,al
P=m.G0
Q=m.G4
if P-Q<65536{goto g
}
R=m.G0
m.G0=R-32
o=l1+l2<<5
b=o+8
S=m.G0
c=S-16
m.G0=c
p= *_i32(a,uint32(b))
e= *_i32(a,uint32(b)+4)
if e!=0{goto h
}
*_i32(a,uint32(b)+4)=1
g= *_i32(a,uint32(p))
x=int32(*_i8(a,uint32(g)+1))
q=x&255
if 0<=x{goto i
}
y=int32(*_i8(a,uint32(g)+2))
z=y&255
if 0<=y{goto j
}
A=int32(*_i8(a,uint32(g)+3))
if 0<=A{goto k
}
B=1
V=Fn24086(m,g+B,c+8)
a=m.M
W= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+16)=W&2147483647
h=V+B
c: *_i32(a,uint32(b)+4)=h
X=Fn24086(m,h+g,o+32)
a=m.M
Y= *_i32(a,uint32(b)+4)
C=X+Y
*_i32(a,uint32(b)+12)=C
*_i32(a,uint32(b)+4)=C
e:ab= *_i32(a,uint32(b)+8)
m.G0=c+16
if ab==0{goto a
}
D=l2+1
ac= *_i32(a,uint32(l1))
if ac<=D{goto a
}
Fn24084(m,l0,l1,D)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
ae= *_i32(a,uint32(b)+40)
if ae!=0{goto a
}
r= *_i32(a,uint32(b))
if r!=0{goto l
}
m:n=0
*_i64(a,uint32(b)+24)=n
*_i64(a,uint32(b)+16)=n
*_i64(a,uint32(b)+8)=n
*_i64(a,uint32(b))=n
aC=int64(*_i32(a,uint32(b)+48))
aD=int64(*_u32(a,uint32(l1)+4))
E=Fn24094(m,l0,aC+(base.I64_extend_i32_s(l2)<<31+aD<<37)+68719476736)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
*_i32(a,uint32(b))=E
if E==0{goto a
}
aq=m.G0
d=aq-16
m.G0=d
s= *_i32(a,uint32(b))
i= *_i32(a,uint32(b)+4)
if i!=0{goto n
}
*_i32(a,uint32(b)+4)=1
k= *_i32(a,uint32(s))
I=int32(*_i8(a,uint32(k)+1))
t=I&255
if 0<=I{goto o
}
J=int32(*_i8(a,uint32(k)+2))
K=J&255
if 0<=J{goto p
}
L=int32(*_i8(a,uint32(k)+3))
if 0<=L{goto q
}
N=1
at=Fn24086(m,k+N,d+8)
a=m.M
au= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+16)=au&2147483647
l=at+N
d: *_i32(a,uint32(b)+4)=l
av=Fn24086(m,l+k,o+32)
a=m.M
aw= *_i32(a,uint32(b)+4)
O=av+aw
*_i32(a,uint32(b)+12)=O
*_i32(a,uint32(b)+4)=O
f:m.G0=d+16
a:az=m.G0
m.G0=az+32
return
g:base.Wasm_trap_unreachable()
for{}
r:Z= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=Z+f+1
aa=Fn24086(m,v,c+8)
a=m.M
aA= *_i64(a,uint32(b)+24)
aB= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+24)=aA+aB
*_i32(a,uint32(b)+4)=aa+e+f
goto e
h:u= *_i32(a,uint32(p)+4)
if e<u{goto s
}
t: *_i32(a,uint32(b)+8)=1
goto e
s:T= *_i32(a,uint32(p))
f=0
u:v=f+(T+e)
U=int32(*_u8(a,uint32(v)))
if U!=0{goto r
}
w=f+1
if e-u+w!=0{f=w
goto u
}
goto t
i: *_i32(a,uint32(b)+16)=q
h=2
goto c
j: *_i32(a,uint32(b)+16)=q<<7&16256|z
h=3
goto c
k: *_i32(a,uint32(b)+16)=z<<7&16256|q<<14&2080768|A
h=4
goto c
b:return
l:af= *(*int32)(unsafe.Add(a,_consts[155]))
if af!=0{goto v
}
w:an= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[an].(func(*base.Module,int32))(m,r)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
goto m
v:ag= *(*int32)(unsafe.Add(a,_consts[157]))
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,r)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
aj=28166848
ak= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=ak-ah
al=28166884
am= *(*int32)(unsafe.Add(a,_consts[159]))
*(*int32)(unsafe.Add(a,_consts[159]))=am-1
goto w
x:ax= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=ax+j+1
ay=Fn24086(m,G,d+8)
a=m.M
aE= *_i64(a,uint32(b)+24)
aF= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+24)=aE+aF
*_i32(a,uint32(b)+4)=ay+i+j
goto f
n:F= *_i32(a,uint32(s)+4)
if i<F{goto y
}
z: *_i32(a,uint32(b)+8)=1
goto f
y:ar= *_i32(a,uint32(s))
j=0
A:G=j+(ar+i)
as=int32(*_u8(a,uint32(G)))
if as!=0{goto x
}
H=j+1
if i-F+H!=0{j=H
goto A
}
goto z
o: *_i32(a,uint32(b)+16)=t
l=2
goto d
p: *_i32(a,uint32(b)+16)=t<<7&16256|K
l=3
goto d
q: *_i32(a,uint32(b)+16)=K<<7&16256|t<<14&2080768|L
l=4
goto d
}
func Fn24223(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,b,d,e,c,l,n,o,p,q,f,h,r,s int32
var t,u,v,w,x,y,z,A,B,C,g int32
_,_,_=o,w,y
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
b=k-32
m.G0=b
d= *_i32(a,uint32(l0)+32)
e= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b+20))=e
*_i32(a,uint32(b+16))=d
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=d
c=Fn22877(m,9360026,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c==0{goto d
}
n= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=0
o=Fn23062(m,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+12)
f=0
h=Fn22904(m,q,c,f,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[155]))
if s!=0{goto e
}
f:A= *(*int32)(unsafe.Add(a,_consts[156]))
m.T0[A].(func(*base.Module,int32))(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h!=0{g=h
goto b
}
Fn24222(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=0
b:m.G0=b+32
return g
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:g=7
goto b
e:t= *(*int32)(unsafe.Add(a,_consts[157]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=28166848
x= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=x-u
y=28166884
z= *(*int32)(unsafe.Add(a,_consts[159]))
*(*int32)(unsafe.Add(a,_consts[159]))=z-1
goto f
}
func Fn24267(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,b,i,e,p,q,r,j,h,s,t,k,l,u,n,v int32
var w,x,y,f,c,z,g,A,B,C,d int32
o=m.G0
b=o-16
m.G0=b
i= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(i)+36)
*_i32(a,uint32(b)+12)=0
p= *_i32(a,uint32(l2)+4)
if p!=0{goto c
}
q=Fn22857(m)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
j=0
if base.B2i32(q==j)&base.B2i32(-255<=e)==j{goto d
}
h=Fn22859(m,base.I64_extend_i32_u(e+256))
a=m.M
s=m.ExcPending
if s!=0{goto b
}
*_i32(a,uint32(l2)+4)=h
if h==0{goto e
}
base.MemoryFill(m,e+h,int32(0),int32(256))
t= *_i32(a,uint32(l0)+4)
k=t
f:l= *_i32(a,uint32(k))
u= *_i32(a,uint32(l)+220)
n=m.T0[u].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,l1,b+12,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if n!=0{d=n
goto a
}
if e!=0{goto g
}
h:f=0
c= *_i32(a,uint32(b)+12)
if c==f{d=f
goto a
}
z=int32(*_u8(a,uint32(c)+28))
if z&32!=0{goto i
}
Fn22906(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
d=f
a:m.G0=b+16
return d
c:k=i
goto f
b:return 0
d: *_i32(a,uint32(l2)+4)=0
d=7
goto a
e:d=7
goto a
g:w= *_i32(a,uint32(l2)+4)
x= *_i32(a,uint32(b)+12)
y= *_i32(a,uint32(x)+4)
base.MemoryCopy(m,w,y,e)
goto h
i:g= *_i32(a,uint32(c)+20)
A= *_i32(a,uint32(g)+144)
*_i32(a,uint32(g)+144)=c
*_i32(a,uint32(c)+16)=A
B= *_i32(a,uint32(g)+128)
*_i32(a,uint32(g)+128)=B-1
d=f
goto a
}
func Fn24393(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,q,r,s,g,l,h,c,n,d,t,e,u,b,v,w int32
var x,y,z,i,A,f,o,j,B,C,D,E,k,F int32
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
m.G0=r-32
if l2!=7{goto a
}
s=int32(*_u8(a,uint32(l0)+17))
if s&1!=0{goto a
}
g= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(g)+88)
if l==0{goto a
}
h=l
c=g+40
n=0
g:d= *_i32(a,uint32(c-4))
if d==0{f=h
goto b
}
t= *_i32(a,uint32(c))
if t!=0{f=h
goto b
}
e=0
u=m.G0
b=u-16
m.G0=b
*_i32(a,uint32(b)+12)=e
if d==e{i=e
goto c
}
v= *_i32(a,uint32(d))
w= *_i32(a,uint32(v)+52)
x=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,l1,7,b+12,0)
a=m.M
y=m.ExcPending
if y!=0{goto d
}
if x!=0{i=e
goto c
}
z= *_i32(a,uint32(b)+12)
i=base.B2i32(z!=0)
c:m.G0=b+16
if i!=0{goto h
}
A= *_i32(a,uint32(g)+88)
f=A
b:o=n+1
if uint32(o)<uint32(f){h=f
c=c+28
n=o
goto g
}
a:j= *_i32(a,uint32(l0)+4)
if j==0{goto i
}
B= *_i32(a,uint32(j))
C= *_i32(a,uint32(B)+52)
D=m.T0[C].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,j,l1,l2,l3,l4)
a=m.M
E=m.ExcPending
if E!=0{goto d
}
k=D
e:F=m.G0
m.G0=F+32
return k
f:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(l3))=1
k=0
goto e
d:return 0
i:k=48
goto e
}
func Fn24433(m*base.Module,l0 int32){a:=m.M
var g,o,c,p,f,h,d,b,i,q,r,s,t,u,v,w int32
var x,y,z,A,B,C,D,E,F,j int32
var k,G,l,n,e,H int64
_=p
g=0
o=m.G0
c=o-16
m.G0=c
*_i64(a,uint32(c)+8)=0
k=1000000000
p=Fn37745(m,g,k,c+8)
a=m.M
G= *_i64(a,uint32(c)+8)
l=base.I64_div_u_s(G,k)
m.G0=c+16
n= *_i64(a,uint32(l0)+1008)
if base.B2i32(l<n)&base.B2i32(n!=9223372036854775807)==0{goto c
}
d:return
c: *_i64(a,uint32(l0)+1008)=9223372036854775807
f=g
e:h= *_i32(a,uint32(l0+f<<4))
if h!=0{goto f
}
g:j=f+1
if j!=63{f=j
goto e
}
goto d
f:d=h
h:b= *_i32(a,uint32(d)+4)
i= *_i32(a,uint32(d)+12)
e= *_i64(a,uint32(b)+48)
if e==0{goto b
}
if e<l{goto i
}
H= *_i64(a,uint32(l0)+1008)
if H<=e{goto b
}
*_i64(a,uint32(l0)+1008)=e
b:if i!=0{d=i
goto h
}
goto g
i:Fn24677(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(b)+44)
s= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[s].(func(*base.Module,int32))(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+40)
v= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[v].(func(*base.Module,int32))(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+32)
y= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[y].(func(*base.Module,int32))(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+36)
B= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[B].(func(*base.Module,int32))(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[D].(func(*base.Module,int32))(m,b)
a=m.M
E=m.ExcPending
if E==0{F= *_i32(a,uint32(l0)+1016)
*_i32(a,uint32(l0)+1016)=F-1
goto b
}
a:return
}
func Fn24552(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,b,g,h,c,d,n,o,i,p,q,r,s,e int32
var t,u,v,w,f int32
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
b=l-16
m.G0=b
g=4
if l2&12==g{goto f
}
g:e= *_i32(a,uint32(l1)+4)
if e==0{goto h
}
t= *_i32(a,uint32(e))
u= *_i32(a,uint32(t)+16)
v=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,l2,l3,l4)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
f=v
c:m.G0=b+16
return f
e:base.Wasm_trap_unreachable()
for{}
f:if l2&16!=0{c=g
goto d
}
if l2&32!=0{c=8
goto d
}
if l2&64!=0{goto i
}
h=1
j:c=h
d:d=Fn24549(m,l0,l3,l4,c)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l0==0{goto a
}
o=int32(*_u8(a,uint32(l0)+1075))
if o&64==0{goto a
}
i= *_i32(a,uint32(l0)+2064)
if i!=0{goto k
}
r= *(*int32)(unsafe.Add(a,_consts[163]))
if r<=0{goto a
}
l: *_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+4)=l4
*_i32(a,uint32(b))=c
Fn24496(m,l0,9104023,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
a:if d!=0{f=d
goto c
}
goto g
i:h=2
goto j
b:return 0
k:p= *_i32(a,uint32(i)+4)
if p<=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[163]))
if 0<q{goto l
}
goto a
h:f=23
goto c
}
func Fn24578(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,aB,b,h,z,A,B,P,aC,aD,aE,Q,C,D,i,R int32
var j,k,l,aF,aG,aH,S,n,T,o,E,p,U,e,V,aI int32
var q,F,W,X,Y,Z,aJ,r,aa,ab,ac,ad,f,s,t,G int32
var H,I,ae,aK,aL,aM,af,J,K,u,ag,v,w,x,aN,aO int32
var aP,ah,y,aQ,L,N,aR,g,ai,aj,ak,al,aS,am,an,ao int32
var ap,aT,aq,ar,aU,O,as,at,au,av,aV,aw,ax,ay,az,d int32
var aA int64
c=0
aB=m.G0
b=aB-32
m.G0=b
if l0==c{goto h
}
if l1==0{goto h
}
h=int32(*_u8(a,uint32(l0)))
if l2==0{goto k
}
if h==0{goto l
}
z=l0+1
A=l1
B=l2
P=h
m:aC=int32(*_u8(a,uint32(P)+uint32(_consts[164])))
aD=int32(*_u8(a,uint32(A)))
aE=int32(*_u8(a,uint32(aD)+uint32(_consts[164])))
if aC!=aE{goto n
}
Q=1
C=A+Q
D=B-Q
i=int32(*_u8(a,uint32(z)))
if i==0{j=C
k=i
l=D
goto b
}
R=1
if B!=R{z=z+R
A=C
B=D
P=i
goto m
}
j=C
k=i
l=D
b:if l==0{goto o
}
aF=int32(*_u8(a,uint32(k)+uint32(_consts[164])))
aG=int32(*_u8(a,uint32(j)))
aH=int32(*_u8(a,uint32(aG)+uint32(_consts[164])))
n=base.B2i32(aF==aH)
c:if n==0{d=c
goto a
}
*_i32(a,uint32(b)+28)=l0+l2
T=b+28
o=b+20
E= *_i32(a,uint32(T))
p=Fn37992(m,E,9836296)
a=m.M
if p!=0{goto p
}
*_i32(a,uint32(o))=0
*_i32(a,uint32(o)+4)=p
U=2
q:if U!=0{d=c
goto a
}
e=b+20
V= *_i32(a,uint32(e)+4)
if V==0{goto d
}
aI= *_i32(a,uint32(e))
q=V-1
F=aI
r:W=int32(*_u8(a,uint32(F)))
if base.B2i32(W!=32)&base.B2i32(W!=9)==0{goto s
}
aJ= *_i32(a,uint32(e))
r=q
t:aa=int32(*_u8(a,uint32(r+aJ)))
if base.B2i32(aa!=32)&base.B2i32(aa!=9)!=0{goto d
}
*_i32(a,uint32(e)+4)=r
ab=r-1
if ab!= -1{r=ab
goto t
}
d:ac= *_i32(a,uint32(b)+24)
if uint32(ac)<uint32(l4){d=c
goto a
}
ad= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+28)=ad
f=ad
s=ac
u:if f==0{goto i
}
if l3==0{goto i
}
t=int32(*_u8(a,uint32(f)))
if l4==0{goto v
}
if t==0{goto w
}
G=f+1
H=l3
I=l4
ae=t
x:aK=int32(*_u8(a,uint32(ae)+uint32(_consts[164])))
aL=int32(*_u8(a,uint32(H)))
aM=int32(*_u8(a,uint32(aL)+uint32(_consts[164])))
if aK!=aM{goto y
}
af=1
J=H+af
K=I-af
u=int32(*_u8(a,uint32(G)))
if u==0{v=J
w=u
x=K
goto e
}
ag=1
if I!=ag{G=G+ag
H=J
I=K
ae=u
goto x
}
v=J
w=u
x=K
e:if x==0{goto z
}
aN=int32(*_u8(a,uint32(w)+uint32(_consts[164])))
aO=int32(*_u8(a,uint32(v)))
aP=int32(*_u8(a,uint32(aO)+uint32(_consts[164])))
y=base.B2i32(aN==aP)
f:if y==0{goto g
}
aQ= *_i32(a,uint32(b)+28)
aA=int64(*_u8(a,uint32(aQ+l4)))
if 44<uint64(aA){goto g
}
if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(aA)%64)))&1==0{goto g
}
d=1
a:m.G0=b+32
return d
h:S=0
n=base.B2i32(l0|l1==S)&base.B2i32(l2!=S)
goto c
k:j=l1
k=h
l=l2
goto b
l:j=l1
k=h
l=l2
goto b
n:n=0
goto c
o:n=1
goto c
p: *_i32(a,uint32(o))=E
*_i32(a,uint32(T))=p+E
*_i32(a,uint32(o)+4)=p
U=0
goto q
s: *_i32(a,uint32(e)+4)=q
X=1
Y=F+X
*_i32(a,uint32(e))=Y
Z=q-X
if Z!= -1{q=Z
F=Y
goto r
}
goto d
A:d=c
goto a
g:L=b+28
N=b+12
aR= *_i32(a,uint32(L))
*_i64(a,uint32(N))=0
g=0
B:ai=g+aR
aj=int32(*_u8(a,uint32(ai)))
if aj==0{goto j
}
if aj==44{goto j
}
ak=1
al=g+ak
if uint32(al)<=uint32(s){g=al
goto B
}
am=ak
C:an=am
D:if an!=0{d=c
goto a
}
ao=b+28
ap= *_i32(a,uint32(ao))
aT=int32(*_u8(a,uint32(ap)))
if aT==44{goto E
}
aq=5
F:if aq!=0{d=c
goto a
}
G:ar=b+28
aU= *_i32(a,uint32(ar))
O=aU
H:as=int32(*_u8(a,uint32(O)))
if base.B2i32(as!=32)&base.B2i32(as!=9)==0{goto I
}
au=b+28
av= *_i32(a,uint32(au))
aV=int32(*_u8(a,uint32(av)))
if aV==44{goto J
}
aw=5
K:if aw==0{goto G
}
ax= *_i32(a,uint32(b)+28)
ay=ax-f
if uint32(s)<uint32(ay){d=c
goto a
}
az=s-ay
if uint32(l4)<=uint32(az){f=ax
s=az
goto u
}
goto A
i:ah=0
y=base.B2i32(f|l3==ah)&base.B2i32(l4!=ah)
goto f
v:v=l3
w=t
x=l4
goto e
w:v=l3
w=t
x=l4
goto e
y:y=0
goto f
z:y=1
goto f
L:if g==0{goto M
}
aS= *_i32(a,uint32(L))
*_i32(a,uint32(N))=aS
*_i32(a,uint32(N)+4)=g
*_i32(a,uint32(L))=ai
am=0
goto C
j:goto L
M:an=2
goto D
E: *_i32(a,uint32(ao))=ap+1
aq=0
goto F
I:at=O+1
*_i32(a,uint32(ar))=at
O=at
goto H
J: *_i32(a,uint32(au))=av+1
aw=0
goto K
}
func Fn24611(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,e,c,k,f,l,n,o,p,q,g,r,h,s,t int32
var u,v,w,x,y,d,z,i,A int32
j=m.G0
b=j-288
m.G0=b
e= *_i32(a,uint32(l2)+8)
c= *_i32(a,uint32(e)+4)
if c==0{goto a
}
k=int32(*_u8(a,uint32(c)+1075))
if k&64==0{goto a
}
f= *_i32(a,uint32(c)+2064)
if f!=0{goto d
}
e:n= *_i32(a,uint32(l2))
o= *_i32(a,uint32(n)+8)
if o<=0{goto a
}
p=Fn24604(m,l1,b+32)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
g=0
*_u8(a,uint32(p+(b+32)))=uint8(g)
r=int32(*_u8(a,uint32(c)+1075))
if r&64==g{goto a
}
h= *_i32(a,uint32(c)+2064)
if h!=0{goto f
}
g:t= *_i32(a,uint32(l2))
u= *_i32(a,uint32(t)+8)
if u<=0{goto a
}
v= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+16)=v
*_i32(a,uint32(b)+20)=b+32
Fn24491(m,c,l2,8620646,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
a:x=int32(*_u8(a,uint32(l1)+8))
if x!=7{goto c
}
y=int32(*_u8(a,uint32(e)+144))
if y&16!=0{goto c
}
d= *_i32(a,uint32(l1)+16)
if uint32(d)<=13{goto h
}
i=8707918
i: *_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=d
Fn24486(m,c,8621233,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c:m.G0=b+288
return 0
d:l= *_i32(a,uint32(f)+4)
if l<=0{goto a
}
goto e
b:return 0
f:s= *_i32(a,uint32(h)+4)
if s<=0{goto a
}
goto g
h:z= *_i32(a,uint32(d<<2)+uint32(_consts[165]))
i=z
goto i
}
func Fn24824(m*base.Module,l0 int32)int32{a:=m.M
var T,b,U,k,l,n,o,p,q,r,s,c,t,u,e,v int32
var w,x,V,y,z,A,B,C,D,E,F,d,G,H,f,I int32
var J int32
var K,g,L,W,N,O,h,P,X,Q,Y,i,R,j,S int64
T=m.G0
b=T-32
m.G0=b
U=int32(*_u8(a,uint32(l0)+2165))
if U&2==0{goto c
}
k= *_i32(a,uint32(l0)+1916)
if k==0{goto c
}
*_i32(a,uint32(b)+12)=k
l=b+12
n=b+24
K=0
*_i64(a,uint32(n))=K
o=8
p= *_i32(a,uint32(l))
q=int32(*_u8(a,uint32(p)))
if uint32((q-58)&255)<246{e=o
goto d
}
r=int32(*_u8(a,uint32(q)+uint32(_consts[166])))
if r==0{e=o
goto d
}
s=r
c=p+1
g=K
f:L=base.I64_extend_i32_u(s)&15
W=base.I64_div_s(9223372036854775807-L,int64(10))
if W<g{goto g
}
N=g*10+L
t=int32(*_u8(a,uint32(c)))
if uint32((t-58)&255)<246{goto h
}
u=int32(*_u8(a,uint32(t)+uint32(_consts[166])))
if u!=0{s=u
c=c+1
g=N
goto f
}
h: *_i32(a,uint32(l))=c
*_i64(a,uint32(n))=N
e=0
d:v=e
i:w=b+12
x= *_i32(a,uint32(w))
V=int32(*_u8(a,uint32(x)))
if V==45{goto j
}
y=5
k:if y!=0{goto a
}
z=b+12
A=b+16
O=0
*_i64(a,uint32(A))=O
B=8
C= *_i32(a,uint32(z))
D=int32(*_u8(a,uint32(C)))
if uint32((D-58)&255)<246{f=B
goto e
}
E=int32(*_u8(a,uint32(D)+uint32(_consts[166])))
if E==0{f=B
goto e
}
F=E
d=C+1
h=O
l:P=base.I64_extend_i32_u(F)&15
X=base.I64_div_s(9223372036854775807-P,int64(10))
if X<h{goto m
}
Q=h*10+P
G=int32(*_u8(a,uint32(d)))
if uint32((G-58)&255)<246{goto n
}
H=int32(*_u8(a,uint32(G)+uint32(_consts[166])))
if H!=0{F=H
d=d+1
h=Q
goto l
}
n: *_i32(a,uint32(z))=d
*_i64(a,uint32(A))=Q
f=0
e:I=f
o:if I!=0{goto p
}
if v!=0{goto q
}
R= *_i64(a,uint32(b)+16)
j= *_i64(a,uint32(b)+24)
if R<j{goto a
}
S=R-j
if S==9223372036854775807{goto a
}
*_i64(a,uint32(l0)+128)=S+1
*_i64(a,uint32(l0)+1920)=j
b:J=0
r:m.G0=b+32
return J
a:J=33
goto r
c: *_i64(a,uint32(l0)+128)= -1
goto b
g:v=7
goto i
j: *_i32(a,uint32(w))=x+1
y=0
goto k
m:I=7
goto o
p:Y= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+1920)=Y
goto b
q:i= *_i64(a,uint32(b)+16)
if i==0{goto a
}
*_i64(a,uint32(l0)+128)=i
*_i64(a,uint32(l0)+1920)=0-i
goto b
}
func Fn24882(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,A,R,S,B,C,D,r,c,s,f,E,t,F,G,i int32
var j,H,I,T,J,d,e,b,k,u,v,w,K,U,V,W int32
var L,x,y,l,N,n,o,p,X,Y,Z,O,q,z,P,aa int32
var Q,ab,ac,ad,ae,g int32
h=3
if l2==0{g=h
goto b
}
A=int32(*_u8(a,uint32(l0)+18))
if A&1!=0{goto g
}
h:B=9511338
if l2==0{goto i
}
C=int32(*_u8(a,uint32(l1)))
if C==0{goto j
}
D=1
r=l1+D
c=B
s=l2-D
f=C
k:E=int32(*_u8(a,uint32(c)))
if f!=E{i=c
j=f
goto c
}
if E==0{i=c
j=f
goto c
}
if s==0{i=c
j=f
goto c
}
t=1
F=c+t
G=int32(*_u8(a,uint32(r)))
if G!=0{r=r+t
c=F
s=s-t
f=G
goto k
}
i=F
j=0
c:H=i
I=j
l:T=int32(*_u8(a,uint32(H)))
J=I-T
m:if J!=0{goto n
}
ae=65503
*_u16(a,uint32(l0)+14)=uint16(ae)
o:g=0
b:return g
g:R=0
*_u16(a,uint32(l0)+14)=uint16(R)
S=A&254
*_u8(a,uint32(l0)+18)=uint8(S)
goto h
i:J=0
goto m
j:H=B
I=0
goto l
n:d= -132
e=9249465
p:b= *_i32(a,uint32(d)+uint32(_consts[167]))
if uint32(l2)<uint32(b){goto a
}
if l1==0{goto f
}
if e==0{goto f
}
k=int32(*_u8(a,uint32(l1)))
if b==0{goto q
}
if k==0{goto r
}
u=l1+1
v=e
w=b
K=k
s:U=int32(*_u8(a,uint32(K)+uint32(_consts[164])))
V=int32(*_u8(a,uint32(v)))
W=int32(*_u8(a,uint32(V)+uint32(_consts[164])))
if U!=W{goto t
}
L=1
x=v+L
y=w-L
l=int32(*_u8(a,uint32(u)))
if l==0{n=x
o=l
p=y
goto d
}
N=1
if w!=N{u=u+N
v=x
w=y
K=l
goto s
}
n=x
o=l
p=y
d:if p==0{goto u
}
X=int32(*_u8(a,uint32(o)+uint32(_consts[164])))
Y=int32(*_u8(a,uint32(n)))
Z=int32(*_u8(a,uint32(Y)+uint32(_consts[164])))
q=base.B2i32(X==Z)
e:if q==0{goto a
}
if l2==b{goto v
}
z=int32(*_u8(a,uint32(l1+b)))
if 229<uint32((z-91)&255){goto a
}
if 245<uint32((z-58)&255){goto a
}
P=z&255
if P==95{goto a
}
if P!=45{g=h
goto b
}
a:aa= *_i32(a,uint32(d)+uint32(_consts[168]))
Q=d+12
if Q!=0{d=Q
e=aa
goto p
}
g=h
goto b
v:if d==0{g=h
goto b
}
ab=int32(*_u16(a,uint32(l0)+14))
ac=int32(*_u16(a,uint32(d)+uint32(_consts[169])))
ad=ab|ac
*_u16(a,uint32(l0)+14)=uint16(ad)
goto o
f:O=0
q=base.B2i32(l1|e==O)&base.B2i32(b!=O)
goto e
q:n=e
o=k
p=b
goto d
r:n=e
o=k
p=b
goto d
t:q=0
goto e
u:q=1
goto e
}
func Fn24911(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,f,p,h,g,b,c,i,d,q,j,e,k,r,l,n int32
var s int32
o= *_i32(a,uint32(l0)+16)
f=Fn25192(m,o,8746239)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if f==0{goto e
}
h= *_i32(a,uint32(f+48))
g= *_i32(a,uint32(f)+68)
if 3<=uint32(g){goto f
}
n=0
Fn24513(m,l1,9844351,n,n)
a=m.M
s=m.ExcPending
if s==0{return 0
}
a:return 0
e:return 2
f:b=h+2
c=0-g
g:i=int32(*_u8(a,uint32(b)))
if i==9{goto b
}
if i==32{goto b
}
if c== -2{e=0
goto c
}
d=0
h:q=int32(*_u8(a,uint32(d+(h+g-1))))
j=q-9
if 23<uint32(j){goto d
}
if int32(1)<<(uint(j)%32)&8388627==0{goto d
}
if base.B2i32(d==c+3)==0{d=d-1
goto h
}
e=0
c:k=0
*_u8(a,uint32(e+b))=uint8(k)
Fn24513(m,l1,b,e,k)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
b:l=1
b=b+l
c=c+l
goto g
d:e=d-c-2
goto c
}
func Fn24947(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,f,p,h,g,b,c,i,d,q,j,e,k,r,l,n int32
var s int32
o= *_i32(a,uint32(l0)+16)
f=Fn25192(m,o,8746280)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if f==0{goto e
}
h= *_i32(a,uint32(f+48))
g= *_i32(a,uint32(f)+68)
if 3<=uint32(g){goto f
}
n=0
Fn24513(m,l1,9844351,n,n)
a=m.M
s=m.ExcPending
if s==0{return 0
}
a:return 0
e:return 2
f:b=h+2
c=0-g
g:i=int32(*_u8(a,uint32(b)))
if i==9{goto b
}
if i==32{goto b
}
if c== -2{e=0
goto c
}
d=0
h:q=int32(*_u8(a,uint32(d+(h+g-1))))
j=q-9
if 23<uint32(j){goto d
}
if int32(1)<<(uint(j)%32)&8388627==0{goto d
}
if base.B2i32(d==c+3)==0{d=d-1
goto h
}
e=0
c:k=0
*_u8(a,uint32(e+b))=uint8(k)
Fn24513(m,l1,b,e,k)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
b:l=1
b=b+l
c=c+l
goto g
d:e=d-c-2
goto c
}
func Fn25053(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var l,b,c,g,e,h,i,d,n,j,o,f,p,k,q,r int32
var s,t,u int32
l=m.G0
b=l-16
m.G0=b
c= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(c)+20)
e= *_i32(a,uint32(c)+24)
if g!=e{goto b
}
c: *_i32(a,uint32(l4))=0
f=1
d: *_u8(a,uint32(l5))=uint8(f)
if l0==0{goto a
}
p=int32(*_u8(a,uint32(l0)+1075))
if p&64==0{goto a
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto e
}
s= *(*int32)(unsafe.Add(a,_consts[170]))
if s<=0{goto a
}
f:t= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b))=l3
Fn24495(m,l0,9092655,b)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
a:m.G0=b+16
return 0
h:i=g-e
if uint32(i)<uint32(l3){goto i
}
d=l3
j:if d!=0{goto k
}
l: *_i32(a,uint32(l4))=d
n= *_i32(a,uint32(c)+24)
j=n+d
*_i32(a,uint32(c)+24)=j
o= *_i32(a,uint32(c)+20)
f=base.B2i32(j==o)
goto d
b:h= *_i32(a,uint32(c)+16)
if h!=0{goto h
}
goto c
i:d=i
goto j
k:base.MemoryCopy(m,l2,e+h,d)
goto l
e:q= *_i32(a,uint32(k)+4)
if q<=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[170]))
if 0<r{goto f
}
goto a
g:return 0
}
func Fn25092(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,f,p,h,g,b,c,i,d,q,j,e,k,r,l,n int32
var s int32
o= *_i32(a,uint32(l0)+16)
f=Fn25192(m,o,8746156)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if f==0{goto e
}
h= *_i32(a,uint32(f+48))
g= *_i32(a,uint32(f)+68)
if 5<=uint32(g){goto f
}
n=0
Fn24513(m,l1,9844351,n,n)
a=m.M
s=m.ExcPending
if s==0{return 0
}
a:return 0
e:return 2
f:b=h+4
c=0-g
g:i=int32(*_u8(a,uint32(b)))
if i==9{goto b
}
if i==32{goto b
}
if c== -4{e=0
goto c
}
d=0
h:q=int32(*_u8(a,uint32(d+(h+g-1))))
j=q-9
if 23<uint32(j){goto d
}
if int32(1)<<(uint(j)%32)&8388627==0{goto d
}
if base.B2i32(d==c+5)==0{d=d-1
goto h
}
e=0
c:k=0
*_u8(a,uint32(e+b))=uint8(k)
Fn24513(m,l1,b,e,k)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
b:l=1
b=b+l
c=c+l
goto g
d:e=d-c-4
goto c
}
func Fn25149(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,r,s,t,b,c,j,u,k,v,w,x,d,l,e,y int32
var z,g,A,B,n,C,D,E,F,G,H,o,h,i,I int32
var J,K,p,L,N,O,q int64
f=0
r=m.G0
s=m.G4
if r-s<65536{goto f
}
t=m.G0
m.G0=t-32
b=l0+1152
c=l0+1096
Fn25425(m,c)
a=m.M
j=int32(*_u8(a,uint32(b)+72))
if j&1!=l1{goto g
}
c:if l1!=0{i=f
goto d
}
v=Fn25039(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{i=f
goto d
}
x=m.G0
d=x-16
m.G0=d
l= *_i32(a,uint32(l0)+208)
if l==0{h=f
goto e
}
e=l
h:y= *_i32(a,uint32(e))
z= *_i32(a,uint32(y)+28)
g=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,l0,e,1)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B=int32(*_u8(a,uint32(l0)+1075))
if B&64==0{goto a
}
n= *_i32(a,uint32(l0)+2064)
if n!=0{goto i
}
E= *(*int32)(unsafe.Add(a,_consts[170]))
if E<=0{goto a
}
j:F= *_i32(a,uint32(e))
G= *_i32(a,uint32(F))
*_i32(a,uint32(d)+4)=g
*_i32(a,uint32(d))=G
Fn24495(m,l0,9103036,d)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
a:if g!=0{h=g
goto e
}
o= *_i32(a,uint32(e)+4)
if o!=0{e=o
goto h
}
h=0
e:m.G0=d+16
i=h
d:if l1==0{goto k
}
l:I=m.G0
m.G0=I+32
return i
f:base.Wasm_trap_unreachable()
for{}
g:J= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+64)=J
K= *_i64(a,uint32(c))
*_i64(a,uint32(b)+56)=K
u=j&254|l1
*_u8(a,uint32(b)+72)=uint8(u)
if l1!=0{*_i64(a,uint32(b)+40)=0
goto c
}
*_i64(a,uint32(b)+48)=0
*_i64(a,uint32(b)+32)=1000000
p= *_i64(a,uint32(b))
*_i64(a,uint32(b)+16)=p
L= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+24)=L
*_i64(a,uint32(b)+40)=p
k=l0+1208
N= *_i64(a,uint32(c))
*_i64(a,uint32(k))=N
O= *_i64(a,uint32(c)+8)
*_i64(a,uint32(k)+8)=O
goto c
b:return 0
i:C= *_i32(a,uint32(n)+4)
if C<=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[170]))
if 0<D{goto j
}
goto a
k:q=0
*_i64(a,uint32(l0)+1584)=q
*_i32(a,uint32(l0)+1560)=0
*_i64(a,uint32(l0)+1592)=q
goto l
}
func Fn25150(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,v,w,x,b,c,i,y,j,z,A,B,f,C,D,E int32
var F,k,g,l,n,d,G,o,H,I,p,q,e,J,r,K int32
var L,s,N int32
var O,P,t,Q,R,S,u int64
h=0
v=m.G0
w=m.G4
if v-w<65536{goto e
}
x=m.G0
m.G0=x-32
b=l0+1256
c=l0+1096
Fn25425(m,c)
a=m.M
i=int32(*_u8(a,uint32(b)+72))
if i&1!=l1{goto f
}
c:if l1!=0{g=h
goto d
}
z=int32(*_u8(a,uint32(l0)+204))
if z&1==0{g=h
goto d
}
A=int32(*_u8(a,uint32(l0)+204))
B=A&254
*_u8(a,uint32(l0)+204)=uint8(B)
f= *_i32(a,uint32(l0)+200)
if f==0{k=23
goto g
}
C= *_i32(a,uint32(f))
D= *_i32(a,uint32(C)+20)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,l0,f)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k=E
g:g=k
d:l= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l)+192)
if n!=0{goto h
}
i:q= *_i32(a,uint32(l)+196)
if q!=0{goto j
}
b:if l1==0{goto k
}
l:N=m.G0
m.G0=N+32
return g
e:base.Wasm_trap_unreachable()
for{}
f:O= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+64)=O
P= *_i64(a,uint32(c))
*_i64(a,uint32(b)+56)=P
y=i&254|l1
*_u8(a,uint32(b)+72)=uint8(y)
if l1!=0{*_i64(a,uint32(b)+40)=0
goto c
}
*_i64(a,uint32(b)+48)=0
*_i64(a,uint32(b)+32)=1000000
t= *_i64(a,uint32(b))
*_i64(a,uint32(b)+16)=t
Q= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+24)=Q
*_i64(a,uint32(b)+40)=t
j=l0+1312
R= *_i64(a,uint32(c))
*_i64(a,uint32(j))=R
S= *_i64(a,uint32(c)+8)
*_i64(a,uint32(j)+8)=S
goto c
a:return 0
h:d=n
m:G= *_i32(a,uint32(d))
o= *_i32(a,uint32(G)+40)
if o!=16107{goto n
}
o:p= *_i32(a,uint32(d)+4)
if p!=0{d=p
goto m
}
goto i
n:H=m.T0[o].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,l0,6,l1,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto b
}
goto o
j:e=q
p:J= *_i32(a,uint32(e))
r= *_i32(a,uint32(J)+40)
if r!=16107{goto q
}
r:s= *_i32(a,uint32(e)+4)
if s!=0{e=s
goto p
}
goto b
q:K=m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e,l0,6,l1,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto b
}
goto r
k:u=0
*_i64(a,uint32(l0)+1584)=u
*_i32(a,uint32(l0)+1560)=0
*_i64(a,uint32(l0)+1592)=u
goto l
}
func Fn25221(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,q,b,r,s,t,u,v,e,f,j,g,k,h,w,x int32
var y,l,n,o,i,p,z,A,c int32
d=0
q=m.G0
b=q-32
m.G0=b
if l0==d{goto c
}
r= *_i32(a,uint32(l0)+12)
s=Fn37997(m,r)
a=m.M
t= *_i32(a,uint32(l0))
u=Fn37997(m,t)
a=m.M
v= *_i32(a,uint32(l0)+4)
e=u
f=s
j=v
d:g=100
k=Fn37997(m,j)
a=m.M
if 8000000<uint32(f){c=g
goto a
}
if 8000000<uint32(e){c=g
goto a
}
if 8000000<uint32(k){c=g
goto a
}
if l0==0{goto e
}
w= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+12)
l=w
n=x
o=y
f: *_i32(a,uint32(b+16))=l
i=0
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=o
p=Fn24729(m,8607006,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if p==0{goto g
}
Fn24513(m,l1,p,e+f+k+2,16188)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c=i
a:m.G0=b+32
return c
c:e=d
f=d
j=9844351
goto d
e:h=9844351
l=h
n=h
o=h
goto f
b:return 0
g:c=27
goto a
}
func Fn25225(m*base.Module,l0 int32)int32{a:=m.M
var k,b,e,h,i,l,n,o,d,c,p,q,r,s,t,u int32
var v,w,x,y,z,A,B,f,j,C,g int32
k=m.G0
b=k-32
m.G0=b
e=b+16
*_i32(a,uint32(e)+12)=2048
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
h=int32(*_u8(a,uint32(l0)))
if h!=0{goto f
}
l= *(*int32)(unsafe.Add(a,_consts[171]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,9844351)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=n
c:m.G0=b+32
return g
g:d=l0
c=h
h:if c==34{goto d
}
if c==92{goto d
}
if c!=0{goto i
}
p= *_i32(a,uint32(b+16))
g=p
goto c
f:i=b+13
goto g
a:return 0
j:g=0
goto c
e:goto j
b:if f!=0{goto e
}
j=d+1
C=int32(*_u8(a,uint32(j)))
d=j
c=C
goto h
i:if uint32((c-127)&255)<=160{goto k
}
A=Fn25394(m,b+16,d,1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=A
goto b
d:q=Fn25394(m,b+16,9165863,1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto e
}
s=Fn25394(m,b+16,d,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=s
goto b
k:u=int32(*(*uint8)(unsafe.Add(a,_consts[172])))
*_u8(a,uint32(b)+14)=uint8(u)
v=int32(*(*uint16)(unsafe.Add(a,_consts[173])))
*_u16(a,uint32(b)+12)=uint16(v)
w=int32(*_u8(a,uint32(c&15)+uint32(_consts[174])))
*_u8(a,uint32(i)+1)=uint8(w)
x=int32(*_u8(a,uint32(int32(uint32(c)>>4))+uint32(_consts[174])))
*_u8(a,uint32(i))=uint8(x)
y=Fn25394(m,b+16,b+12,3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=y
goto b
}
func Fn25366(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,b,d,w,i,x,j,y,z,e,k,A,B,C,D,E int32
var l,F,n,o,p,G,H,I,q,r,J,c int32
var K,L,s,N,O,f,g,h,t,u int64
_=G
v=m.G0
b=v-32
m.G0=b
d=l0+1096
Fn25425(m,d)
a=m.M
K= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+24)=K
L= *_i64(a,uint32(d))
*_i64(a,uint32(b)+16)=L
w= *_i32(a,uint32(l1)+16)
if w!=0{goto c
}
g:c=0
b:m.G0=b+32
return c
d:Fn24486(m,l0,q,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=r
goto b
c:i=Fn25364(m,l0,l1,l2,b+15)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if i!=0{c=i
goto b
}
if l3==0{goto h
}
e=l0+1096
Fn25425(m,e)
a=m.M
k=b+16
N= *_i64(a,uint32(e))
O= *_i64(a,uint32(k))
f=N-O
if 9223372036854774<f{goto i
}
if f< -9223372036854774{goto j
}
A= *_i32(a,uint32(e)+8)
B= *_i32(a,uint32(k)+8)
C=base.I32_div_s(A-B,int32(1000))
g=base.I64_extend_i32_s(C)+f*1000
e:if g<=1000{h=1000
goto f
}
q=8453833
r=0
goto d
a:return 0
f:D=int32(*_u8(a,uint32(b)+15))
if D==1{goto k
}
l:I= *_i32(a,uint32(l1)+16)
if I!=0{goto c
}
goto g
h:j=Fn24819(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if j!=0{c=j
goto b
}
z=Fn24802(m,l0)
a=m.M
s=Fn24396(m,l0,z)
a=m.M
if 0<=s{h=s
goto f
}
q=8453898
r=28
goto d
i:g=9223372036854775807
goto e
j:g=int64(-9223372036854775807-1)
goto e
k:E= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(E)+216)
F= *_i32(a,uint32(l1)+52)
n= *_i32(a,uint32(F)+360)
if n&1!=0{goto m
}
o= -1
n:if n&2!=0{goto o
}
p= -1
p:t=1000
if uint64(t)<=uint64(h){goto q
}
u=h
r:G=Fn24986(m,o,p,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto l
m:o=l
goto n
o:p=l
goto p
q:u=t
goto r
}
func Fn25498(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,d,p,q,i,j,r,s,k,b,t,u,v,l,n int32
var w,x,y,h,z,o,A,B,c int32
var e int64
f= *_i32(a,uint32(l1)+76)
if l2!=0{goto e
}
f:d=0
if l3==d{c=d
goto a
}
p=int32(*_u8(a,uint32(l0)+1604))
if p&1!=0{c=d
goto a
}
q=int32(*_u8(a,uint32(l1)+95))
if q!=0{c=d
goto a
}
i= *_i32(a,uint32(l1)+64)
j=0
if base.B2i32(j<f)&base.B2i32(j<i)&base.B2i32(uint32(int32(uint32(f)>>1))<=uint32(i))==0{c=d
goto a
}
r= *_i32(a,uint32(l1)+64)
s= *_i32(a,uint32(l1)+56)
k=l0+1332
b=Fn25565(m,k,96)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if b!=0{goto g
}
return-901
a:return c
c:c=0
goto a
g:e=0
*_i64(a,uint32(b)+85)=e
*_i64(a,uint32(b)+80)=e
*_i64(a,uint32(b)+72)=e
*_i64(a,uint32(b)+64)=e
*_i64(a,uint32(b)+56)=e
h=0
*_u8(a,uint32(b)+16)=uint8(h)
*_i32(a,uint32(b)+12)=r
*_u16(a,uint32(b)+10)=uint16(h)
*_u8(a,uint32(b)+9)=uint8(h)
z=8
*_u8(a,uint32(b)+8)=uint8(z)
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=4
o=Fn25482(m,l0,b)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if o!=0{goto h
}
*_i32(a,uint32(l1)+64)=0
goto c
d:u=int32(*_u8(a,uint32(l0)+1624))
if u&1!=0{goto c
}
*_i32(a,uint32(l0)+492)=15
v= *_i32(a,uint32(l0)+1500)
l=0
n=Fn25474(m,l0,v,3,l,l,1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if n!=0{c=n
goto a
}
x=int32(*_u8(a,uint32(l0)+1624))
y=x|1
*_u8(a,uint32(l0)+1624)=uint8(y)
goto c
e:g= *_i32(a,uint32(l1)+64)
if base.I64_extend_i32_s(f)<base.I64_extend_i32_s(g)+base.I64_extend_i32_u(l2){goto d
}
if l2^2147483647<g{goto d
}
*_i32(a,uint32(l1)+64)=l2+g
goto f
b:return 0
h:Fn25566(m,k,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
return o
}
func Fn25897(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,d,e,b,f,g,z,A,h,B,i,C,j,k int32
var D,l,E,n,F,o,G,p,q,r,s,c,t,u,H,I int32
var v int32
w=int32(*_u8(a,uint32(l0)+9))
if w!=16{goto a
}
x= *_i32(a,uint32(l0))
y=int32(*_u8(a,uint32(l0)+10))
d=x*y
if d==0{goto a
}
e=d&3
if 4<=uint32(d){goto b
}
r=l1
c:s=e
c=r
d:t=1
u=c+t
H=int32(*_u8(a,uint32(u)))
I=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(u))=uint8(I)
*_u8(a,uint32(c))=uint8(H)
v=s-t
if v!=0{s=v
c=c+2
goto d
}
a:return
b:b=l1
f=d& -4
e:g=b+1
z=int32(*_u8(a,uint32(g)))
A=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(g))=uint8(A)
*_u8(a,uint32(b))=uint8(z)
h=b+2
B=int32(*_u8(a,uint32(h)))
i=b+3
C=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(h))=uint8(C)
*_u8(a,uint32(i))=uint8(B)
j=4
k=b+j
D=int32(*_u8(a,uint32(k)))
l=b+5
E=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(k))=uint8(E)
*_u8(a,uint32(l))=uint8(D)
n=b+6
F=int32(*_u8(a,uint32(n)))
o=b+7
G=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(n))=uint8(G)
*_u8(a,uint32(o))=uint8(F)
p=b+8
q=f-j
if q!=0{b=p
f=q
goto e
}
if e==0{goto a
}
r=p
goto c
}
func Fn25915(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,s,b,g,t,u,v,w,d,x,h,i,y,j,z,A int32
var e,k,B,C,l,n,D,o,E,F,p,q,f,r,G int32
c=l2
s=m.G0
b=s-16
m.G0=b
if l0!=0{goto c
}
d:if 0<c{goto e
}
f:if l0!=0{goto g
}
b:m.G0=b+16
return
c: *_i32(a,uint32(l0)+832)=34
*_i32(a,uint32(b)+8)=1716082789
*_u8(a,uint32(b)+7)=uint8(c)
g=8
t=int32(uint32(c)>>(uint(g)%32))
*_u8(a,uint32(b)+6)=uint8(t)
u=int32(uint32(c)>>16)
*_u8(a,uint32(b)+5)=uint8(u)
v=int32(uint32(c)>>24)
*_u8(a,uint32(b)+4)=uint8(v)
Fn25902(m,l0,b+4,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+388)=1700284774
d=0
x=Fn14991(m,d,d,d)
a=m.M
*_i32(a,uint32(l0)+416)=x
h= *_i32(a,uint32(l0)+220)
i=768
y=int32(*_u8(a,uint32(l0)+391))
if y&32!=0{goto h
}
j=base.B2i32(h&2048==0)
i:if j==0{goto j
}
z= *_i32(a,uint32(l0)+416)
A=Fn14991(m,z,b+8,4)
a=m.M
*_i32(a,uint32(l0)+416)=A
j: *_i32(a,uint32(l0)+832)=66
goto d
a:return
h:j=base.B2i32(h&i!=i)
goto i
e:e=l1
k=c
k:B=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(b)+3)=uint8(B)
if l0!=0{goto l
}
m:p=1
q=k-p
if q!=0{e=e+p
k=q
goto k
}
goto f
l:Fn25902(m,l0,b+3,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l= *_i32(a,uint32(l0)+220)
n=768
D=int32(*_u8(a,uint32(l0)+391))
if D&32!=0{goto n
}
o=base.B2i32(l&2048==0)
o:if o==0{goto p
}
E= *_i32(a,uint32(l0)+416)
F=Fn14991(m,E,b+3,1)
a=m.M
*_i32(a,uint32(l0)+416)=F
p:goto m
n:o=base.B2i32(l&n!=n)
goto o
g: *_i32(a,uint32(l0)+832)=130
f= *_i32(a,uint32(l0)+416)
r=8
*_i32(a,uint32(b)+12)=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(r)%32))^base.I32_rotr(f,r)
Fn25902(m,l0,b+12,4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
goto b
}
func Fn25970(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var T,x,c,i,U,V,h,y,k,z,A,W,X,Y,l,Z int32
var aa,d,f,ab,e,B,C,n,D,o,E,p,g,F,G,q int32
var H,I,ac,r,ad,ae,af,s,J,K,b,ag,ah,ai,j,L int32
var aj,ak,al,am,an,ao,ap,N,aq,t,O,ar,P,as,at,au int32
var av,Q,u,aw int32
var R,v,S,w int64
T=l4
x=0
c=l0+20
i= *_i32(a,uint32(c)+8)
U= *_i32(a,uint32(c)+12)
if i==U{goto d
}
l=i
e: *_i32(a,uint32(c)+8)=l+1
Z= *_i32(a,uint32(c))
aa= *_i32(a,uint32(c)+4)
d=Z+aa*l
a:if d!=0{goto f
}
g:return 0
d:V= *_i32(a,uint32(c)+4)
h=V*i
if h|i<0{d=x
goto a
}
y= *_i32(a,uint32(c))
k=Fn25953(m,h<<1)
a=m.M
if k==0{d=x
goto a
}
*_i32(a,uint32(c))=k
z=0
A=base.B2i32(h==z)
if A==z{goto h
}
i:if A==0{goto j
}
k:X= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=X<<1
Fn38023(m,y)
a=m.M
Y= *_i32(a,uint32(c)+8)
l=Y
goto e
h:base.MemoryFill(m,h+k,int32(0),h)
goto i
j:W= *_i32(a,uint32(c))
base.MemoryCopy(m,W,y,h)
goto k
f: *_i32(a,uint32(d)+4)=l1
f=Fn25953(m,164)
a=m.M
if f!=0{goto l
}
m: *_i32(a,uint32(d)+12)=f
if f!=0{goto n
}
g= *_i32(a,uint32(d))
if g==0{goto b
}
F= *_i32(a,uint32(g)+8)
if F!=0{goto o
}
p:K= *_i32(a,uint32(g))
if K!=0{goto q
}
r:S=0
*_i64(a,uint32(g)+8)=S
*_i64(a,uint32(g))=S
Fn38023(m,g)
a=m.M
s:b= *_i32(a,uint32(d)+12)
if b==0{goto b
}
ag=m.G0
ah=m.G4
if ag-ah<65536{goto t
}
ai=m.G0
m.G0=ai-32
j= *_i32(a,uint32(b)+160)
if j!=0{goto u
}
v:aj= *_i32(a,uint32(b)+12)
if aj!=0{goto w
}
x:ao= *_i32(a,uint32(b)+60)
if ao!=0{goto y
}
z:N=0
*_i32(a,uint32(b)+60)=N
*_i64(a,uint32(b)+52)=0
Fn25955(m,b+68)
a=m.M
Fn25955(m,b+136)
a=m.M
Fn25955(m,b+144)
a=m.M
aq= *_i32(a,uint32(b)+156)
if aq!=0{goto A
}
B:at= *_i32(a,uint32(b)+152)
Fn38023(m,at)
a=m.M
*_i64(a,uint32(b)+152)=0
Fn38023(m,b)
a=m.M
au=m.G0
m.G0=au+32
b:av= *_i32(a,uint32(c)+8)
Q=av-1
*_i32(a,uint32(c)+8)=Q
u= *_i32(a,uint32(c)+4)
if u!=0{goto C
}
D:goto g
l:base.MemoryFill(m,f+20,int32(0),int32(144))
ab=2
*_u16(a,uint32(f)+80)=uint16(ab)
*_i32(a,uint32(f)+76)=131074
*_i32(a,uint32(f)+16)=1
R=0
*_i64(a,uint32(f))=R
*_i64(a,uint32(f)+8)=R
goto m
n:e=Fn38022(m,24)
a=m.M
if e!=0{goto E
}
F: *_i32(a,uint32(d))=0
goto s
G: *_u8(a,uint32(d)+24)=uint8(T)
*_i32(a,uint32(d)+20)=l3
*_i32(a,uint32(d)+16)=l2
*_i32(a,uint32(d))=e
return d
E:v=0
*_i64(a,uint32(e)+16)=v
*_i64(a,uint32(e)+8)=v
*_i64(a,uint32(e))=v
B=48
C=1
*_i32(a,uint32(e)+12)=C
*_i32(a,uint32(e)+8)=0
*_i32(a,uint32(e)+4)=B
if int64(uint64(base.I64_extend_i32_u(B)*base.I64_extend_i32_u(C))>>32)!=0{goto H
}
D=48
o=Fn25953(m,D)
a=m.M
*_i32(a,uint32(e))=o
if o==0{goto I
}
base.MemoryFill(m,o,int32(0),D)
p=1
c:if p!=0{goto G
}
Fn38023(m,e)
a=m.M
goto F
H:n=0
*_i32(a,uint32(e)+12)=n
*_i32(a,uint32(e))=n
p=n
goto c
I:E=0
*_i32(a,uint32(e)+12)=E
p=E
goto c
o:G=0
q=G
H=G
I=F
J:ac= *_i32(a,uint32(g))
r=ac+q
ad= *_i32(a,uint32(r+8))
if ad!=0{goto K
}
s=I
L:J=H+1
if uint32(J)<uint32(s){q=q+48
H=J
I=s
goto J
}
goto p
K:ae= *_i32(a,uint32(r))
Fn38023(m,ae)
a=m.M
*_i64(a,uint32(r))=0
af= *_i32(a,uint32(g)+8)
s=af
goto L
q:Fn38023(m,K)
a=m.M
goto r
t:base.Wasm_trap_unreachable()
for{}
u:L= *_i32(a,uint32(j))
if L!=0{goto M
}
N:Fn25955(m,j+144)
a=m.M
Fn38023(m,j)
a=m.M
goto v
M:Fn25935(m,L)
a=m.M
goto N
w:ak= *_i32(a,uint32(b)+48)
if ak!=0{goto O
}
P: *_i32(a,uint32(b)+48)=0
w=0
*_i64(a,uint32(b)+40)=w
*_i64(a,uint32(b)+32)=w
*_i64(a,uint32(b)+24)=w
goto x
O:al= *_i32(a,uint32(b)+24)
Fn38023(m,al)
a=m.M
am= *_i32(a,uint32(b)+28)
Fn38023(m,am)
a=m.M
an= *_i32(a,uint32(b)+32)
Fn38023(m,an)
a=m.M
goto P
y:ap= *_i32(a,uint32(b)+52)
Fn38023(m,ap)
a=m.M
goto z
A:t=20
O=N
Q:ar= *_i32(a,uint32(b)+152)
Fn25955(m,ar+t)
a=m.M
P=O+1
as= *_i32(a,uint32(b)+156)
if uint32(P)<uint32(as){t=t+28
O=P
goto Q
}
goto B
C:aw= *_i32(a,uint32(c))
base.MemoryFill(m,aw+u*Q,int32(0),u)
goto D
}
func Fn26006(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,w,b,x,l,y,c,d,n,e,z,o,i,p,f,g int32
var q,A,B,r,j,s,t,u,v,C,D,E,k int32
h=0
w=m.G0
b=w-16
m.G0=b
if 8<uint32(l2){k=h
goto a
}
if l2==0{goto b
}
x= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+8)
c=l2
d=y
n=h
e=x
c:if d==0{goto d
}
i=e
e:p=8-d
if uint32(c)<uint32(p){goto f
}
f=p
g:g=f+d
*_i32(a,uint32(l0)+8)=g
q= -1
A= *_i32(a,uint32(l))
B=int32(*_u8(a,uint32(A+i-1)))
r=8
j=c-f
if g==r{goto h
}
t=g
i:u=int32(int64(int32(int64(q<<(uint(f)%32))^int64(q))&int32(uint32(B)>>(uint(r-g)%32))<<(uint(j)%32))|int64(n))
if j!=0{c=j
d=t
n=u
e=i
goto c
}
v=u
j: *_u8(a,uint32(l1))=uint8(v)
k=1
a:m.G0=b+16
return k
k:C= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=1
*_i32(a,uint32(b))=D
Fn25952(m,C,9334695,b)
a=m.M
E=m.ExcPending
if E!=0{goto l
}
k=0
goto a
b:v=h
goto j
d:z= *_i32(a,uint32(l)+4)
if z==e{goto k
}
o=e+1
*_i32(a,uint32(l0)+4)=o
i=o
goto e
f:f=c
goto g
h:s=0
*_i32(a,uint32(l0)+8)=s
t=s
goto i
l:return 0
}
func Fn26052(m*base.Module,l0 int32)int32{a:=m.M
var c,d,o,p,e,q,r,f,s,t,g,u,v,h,w,x int32
var i,y,z,j,A,B,k,C,D,l,E,F,n,G,H,b int32
c=0
d= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l0)+12)
if d!=o{b=c
}else{p= *_i32(a,uint32(l0)+20)
if d!=p{b=c
}else{e= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0)+16)
if e!=q{b=c
}else{r= *_i32(a,uint32(l0)+24)
if e!=r{b=c
}else{f= *_i32(a,uint32(l0)+28)
s= *_i32(a,uint32(l0)+36)
if f!=s{b=c
}else{t= *_i32(a,uint32(l0)+44)
if f!=t{b=c
}else{g= *_i32(a,uint32(l0)+32)
u= *_i32(a,uint32(l0)+40)
if g!=u{b=c
}else{v= *_i32(a,uint32(l0)+48)
if g!=v{b=c
}else{h= *_i32(a,uint32(l0)+52)
w= *_i32(a,uint32(l0)+60)
if h!=w{b=c
}else{x= *_i32(a,uint32(l0)+68)
if h!=x{b=c
}else{i= *_i32(a,uint32(l0)+56)
y= *_i32(a,uint32(l0)+64)
if i!=y{b=c
}else{z= *_i32(a,uint32(l0)+72)
if i!=z{b=c
}else{j= *_i32(a,uint32(l0)+76)
A= *_i32(a,uint32(l0)+84)
if j!=A{b=c
}else{B= *_i32(a,uint32(l0)+92)
if j!=B{b=c
}else{k= *_i32(a,uint32(l0)+80)
C= *_i32(a,uint32(l0)+88)
if k!=C{b=c
}else{D= *_i32(a,uint32(l0)+96)
if k!=D{b=c
}else{l= *_i32(a,uint32(l0)+100)
E= *_i32(a,uint32(l0)+108)
if l!=E{b=c
}else{F= *_i32(a,uint32(l0)+116)
if l!=F{b=c
}else{n= *_i32(a,uint32(l0)+104)
G= *_i32(a,uint32(l0)+112)
if n!=G{b=c
}else{H= *_i32(a,uint32(l0)+120)
b=base.B2i32(n==H)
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
func Fn26065(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var k,l,n,b,c,o,d,u,p,v,q,w,x,f,g,r int32
var e,h,s,y,t,z,i,j,A int32
if l2<2{i=l0
j=l3
goto a
}
k=l2-2
l=int32(uint32(k)>>1)
if l!=0{goto b
}
e=l0
h=l3
c:s=16
y=int32(*_u8(a,uint32(l1+h>>(uint(s)%32))))
*_u8(a,uint32(e))=uint8(y)
t=h+l4
z=int32(*_u8(a,uint32(l1+t>>(uint(s)%32))))
*_u8(a,uint32(e)+1)=uint8(z)
i=e+2
j=t+l4
a:if l2&1!=0{goto d
}
e:return
b:n=1
b=l0
c=l3
o=(l+n)& -2
f:d=16
u=int32(*_u8(a,uint32(l1+c>>(uint(d)%32))))
*_u8(a,uint32(b))=uint8(u)
p=c+l4
v=int32(*_u8(a,uint32(l1+p>>(uint(d)%32))))
*_u8(a,uint32(b+1))=uint8(v)
q=2
w=int32(*_u8(a,uint32(l1+(c+l4<<(uint(n)%32))>>(uint(d)%32))))
*_u8(a,uint32(b+q))=uint8(w)
x=int32(*_u8(a,uint32(l1+(c+l4*3)>>(uint(d)%32))))
*_u8(a,uint32(b+3))=uint8(x)
f=b+4
g=l4+p+l4+l4
r=o-q
if r!=0{b=f
c=g
o=r
goto f
}
if k&2!=0{i=f
j=g
goto a
}
e=f
h=g
goto c
d:A=int32(*_u8(a,uint32(l1+j>>16)))
*_u8(a,uint32(i))=uint8(A)
goto e
}
func Fn26072(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var h,i,b,j,A,c,f,B,k,g,C,l int64
var d,n,o,p,q,e,r,s,D,t,u,E,v,w,x,y int32
var z,F int32
h=base.I64_extend_i32_s(l3)
if 2<=l2{i=base.I64_extend_i32_s(l4)
d=l0
n=0
b=h
for{j=16
o=1
p=l1+base.I32_wrap_i64(int64(uint64(b)>>(uint(j)%64)))<<(uint(o)%32)
q=int32(*_u16(a,uint32(p)))
e=2
A=int64(*_u16(a,uint32(p+e)))
c=65535
r=32768
s=16
D=q+int32(uint32(base.I32_wrap_i64((A-base.I64_extend_i32_u(q)&c)*(b&c))+r)>>(uint(s)%32))
*_u16(a,uint32(d))=uint16(D)
f=b+i
t=l1+base.I32_wrap_i64(int64(uint64(f)>>(uint(j)%64)))<<(uint(o)%32)
u=int32(*_u16(a,uint32(t)))
B=int64(*_u16(a,uint32(t+e)))
E=u+int32(uint32(base.I32_wrap_i64((B-base.I64_extend_i32_u(u)&c)*(f&c))+r)>>(uint(s)%32))
*_u16(a,uint32(d+e))=uint16(E)
v=d+4
k=f+i
w=n+e
if w<l2-1{d=v
n=w
b=k
continue
}
break
break
}
x=v
g=k
}else{x=l0
g=h
}
if l2&1!=0{y=l1+base.I32_wrap_i64(int64(uint64(g)>>16))<<1
z=int32(*_u16(a,uint32(y)))
C=int64(*_u16(a,uint32(y+2)))
l=65535
F=z+int32(uint32(base.I32_wrap_i64((C-base.I64_extend_i32_u(z)&l)*(g&l))+32768)>>16)
*_u16(a,uint32(x))=uint16(F)
}else{}
return
}
func Fn26131(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){q:=m.M
var i,j,c,a,r,k,s,d,l,n,b,e,f,o,p,g int32
var h int32
i=0-l5
if l8<l9{j=l9
}else{j=l8
}
c=j-l8
a=l0+l1*l8
for{if c!=0{if l5!=0{r=int32(*(*uint8)(unsafe.Add(q,uint32(a))))
base.MemoryFill(m,a+i,r,l5)
}else{}
if l7!=0{k=l2+a
s=int32(*(*uint8)(unsafe.Add(q,uint32(k-1))))
base.MemoryFill(m,k,s,l7)
}else{}
c=c-1
a=l1+a
continue
}
break
break
}
d=l0+i
l=0
if l<l4{n=l4
}else{n=l
}
b=l2+l5+l7
e=d-l1*l4
f=n
for{if f!=0{if b!=0{base.MemoryCopy(m,e,d,b)
}else{}
e=l1+e
f=f-1
continue
}
break
break
}
o=0
if o<l6{p=l6
}else{p=o
}
g=l0+(l1*l3-l5)
h=p
for{if h!=0{if b!=0{base.MemoryCopy(m,g,d+(l3-1)*l1,b)
}else{}
g=l1+g
h=h-1
continue
}
break
break
}
return
}
func Fn26985(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var i,b,j,k,l,n,c,d,t,e,o,f,g,h,p,q int32
var u,r,s,v,w,x int32
_=t
i=l1+15984
b=0
b:if base.B2i32(b==2)!=0{return
}
j=int32(*_i8(a,uint32(b+(l0+16))))
if j<=0{goto a
}
k=2
l=l0+8+b<<(uint(k)%32)
n=int32(*_u16(a,uint32(l)+2))
c= *_i32(a,uint32(i+j<<(uint(k)%32)))
d= *_i32(a,uint32(i+l2<<2))
t=base.B2i32(c==d)
if c==d{goto c
}
e=0-n
d:o=int32(*_u16(a,uint32(l)))
if c==d{goto e
}
f=0-o
f:g=int32(*_u8(a,uint32(l3)))
h=l4
p=g+1
g:q=p-1
if q!=0{goto h
}
r=l4+g<<3
*_u16(a,uint32(r)+2)=uint16(e)
*_u16(a,uint32(r))=uint16(f)
s=1
v=2
*_u16(a,uint32(l5+g<<(uint(s)%32)))=uint16(v)
w=int32(*_u8(a,uint32(l3)))
x=w+s
*_u8(a,uint32(l3))=uint8(x)
a:b=b+1
goto b
c:e=n
goto d
e:f=o
goto f
h:u= *_i32(a,uint32(h))
if u!=e<<16|f&65535{h=h+8
p=q
goto g
}
goto a
goto a
}
func Fn26997(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,i,f,g,j,k,l,b,c,e,d,n,A,B,C,o int32
var p,q,D,E,F,r,s,t,u,v,w,x,y,z int32
var G,H int64
h=int32(*_u8(a,uint32(l4)+uint32(_consts[175])))
i=int32(*_u8(a,uint32(l4)+uint32(_consts[176])))
if uint32(i)<uint32(h){f=h
}else{f=i
}
if uint32(f)<=16{g=16
}else{g=f
}
if 112<=uint32(g){j=112
}else{j=g
}
k=0
if k<l3{l=l3
}else{l=k
}
b=l2
c=l1
e=0
d=0
for{if base.B2i32(e==l)==0{n=4
A= *_i32(a,uint32(b+n))
B= *_i32(a,uint32(c+n))
C=int32(*_i16(a,uint32(l0)))
o=A-(B+C)
p=31
q=o>>(uint(p)%32)
D= *_i32(a,uint32(b))
E= *_i32(a,uint32(c))
F=int32(*_i16(a,uint32(l0)+2))
r=D-(E+F)
s=r>>(uint(p)%32)
if uint32(o^q-q+(r^s-s))<=uint32(j){t=d&255
if t!=e{u=t<<3
G= *_i64(a,uint32(c))
*_i64(a,uint32(l1+u))=G
H= *_i64(a,uint32(b))
*_i64(a,uint32(l2+u))=H
}else{}
v=d+1
}else{v=d
}
w=8
b=b+w
c=c+w
e=e+1
d=v
continue
}
break
break
}
x=1
y=d&255
if uint32(y)<=uint32(x){z=x
}else{z=y
}
return z
}
func Fn27148(m*base.Module,l0 int32)int32{a:=m.M
var g,b,c,h,e,i,r,j,k,l,n,s,o,t,p,q int32
var u,f,v,w,d int32
g=1
b= *_i32(a,uint32(l0)+4056)
c= *_i32(a,uint32(l0)+4060)
h=int32(*_u8(a,uint32(l0)+4053))
e=int32(*_u8(a,uint32(l0)+4052))
if h&e&g!=0{goto b
}
if(e|h)&255==0{d=g
goto a
}
if e&1!=0{goto c
}
f=b
d:v=int32(*_i8(a,uint32(f)+17))
if 0<v{goto e
}
w=int32(*_u8(a,uint32(f)+16))
d=base.B2i32(uint32((w-5)&255)<3)
a:return d
b:i=int32(*_i8(a,uint32(b)+17))
r=int32(*_i8(a,uint32(c)+17))
if r<=0{goto f
}
if 0<i{goto g
}
p=3
q=int32(*_i8(a,uint32(b)+16))
if uint32((q-5)&255)<uint32(p){d=p
goto a
}
u=int32(*_u8(a,uint32(b)+155))
return int32(uint32(u)>>7)|base.B2i32(0<q)^3
f:j=int32(*_i8(a,uint32(c)+16))
k=j-5
if i<=0{goto h
}
o=3
if uint32(k&255)<uint32(o){d=o
goto a
}
t=int32(*_u8(a,uint32(c)+155))
return int32(uint32(t)>>7)|base.B2i32(0<j)^3
h:l=255
n=3
s=int32(*_u8(a,uint32(b)+16))
return base.B2i32(uint32(k&l)<uint32(n))^base.B2i32(uint32((s-5)&l)<uint32(n))
g:return 4
c:f=c
goto d
e:return 3
}
func Fn27456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var h,d,c,t,i,j,u,v,w,e,k,x,l,n,b,o int32
var y,p,q,f,r,g int32
var z,A,s int64
h=0
d= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l7))
t= *_i32(a,uint32(l2)+56)
i= *_i32(a,uint32(l7)+12)
j= *_i32(a,uint32(l7)+8)
u= *_i32(a,uint32(l2)+68)
v=int32(*_i16(a,uint32(u)))
w= *_i32(a,uint32(l2)+44)
z=int64(*_i16(a,uint32(w)))
e=l1<<2
k=base.B2i32(e==h)
if k==h{base.MemoryFill(m,l3,int32(0),e)
}else{}
if k==0{base.MemoryFill(m,l4,int32(0),e)
}else{}
if j!=0{A=int64(*_u8(a,uint32(j)))
s=A
}else{s=32
}
if i!=0{x=int32(*_u8(a,uint32(i)))
l=x
}else{l=32
}
n=31
b=d>>(uint(n)%32)
o= -32768
y=int32(*_i16(a,uint32(t)))
p=1
q=b^d+int32(uint32(d)>>(uint(n)%32))+(y+p<<(uint(c)%32)>>(uint(p)%32))>>(uint(c)%32)
if q<=o{f=o
}else{f=q
}
if 32767<=f{r=32767
}else{r=f
}
g=base.I32_wrap_i64(base.I64_extend_i32_s(r)*(z*s)>>(uint(base.I64_extend_i32_u(21-c))%64))
*_i32(a,uint32(l3))=b^g-b
*_u16(a,uint32(l5))=uint16(base.B2i32(g!=0))
*_i32(a,uint32(l4))=(l*v+16)>>5*g>>(uint(c)%32)^b-b
return
}
func Fn28566(m*base.Module,l0 int32)int32{a:=m.M
var l,v,w,n,o,y,d,p,z,q,r,A,e,s,B int32
var x,t,f,C,h,i,D,E,F,G,b,u,g,H,j,k float64
var I,J,K,L,c float64
l=Fn26111(m,8,l0*l0<<2)
a=m.M
if l==0{}else{v=0
if v<l0{w=l0
}else{w=v
}
x=base.F64_convert_i32_s(l0)
n=0
t=float64(0)
o=l
for{if n==w{break
}
f=base.F64_add(base.F64_div(base.F64_mul(base.F64_add(t,float64(0.5)),float64(3.141592653589793)),x),float64(-1.5707963267948966))
y=m.G0
d=y-16
m.G0=d
p=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32))&2147483647
if uint32(p)<=1072243195{if uint32(p)<1044816030{b=float64(1)
}else{C=Fn37863(m,f,float64(0))
a=m.M
b=C
}
}else{if 2146435072<=uint32(p){b=base.F64_sub(f,f)
}else{z=Fn37864(m,f,d)
a=m.M
h= *_f64(a,uint32(d)+8)
i= *_f64(a,uint32(d))
switch z&3-1{case 0:E=Fn37865(m,i,h,1)
a=m.M
b=base.F64_neg(E)
case 1:F=Fn37863(m,i,h)
a=m.M
b=base.F64_neg(F)
case 2:G=Fn37865(m,i,h,1)
a=m.M
b=G
default:D=Fn37863(m,i,h)
a=m.M
b=D
}
}
}
m.G0=d+16
u=float64(0)
q=l0
r=o
for{if q==0{break
}
g=base.F64_add(base.F64_div(base.F64_mul(base.F64_add(u,float64(0.5)),float64(3.141592653589793)),x),float64(-1.5707963267948966))
A=m.G0
e=A-16
m.G0=e
s=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(g))>>32))&2147483647
if uint32(s)<=1072243195{if uint32(s)<1044816030{c=float64(1)
}else{H=Fn37863(m,g,float64(0))
a=m.M
c=H
}
}else{if 2146435072<=uint32(s){c=base.F64_sub(g,g)
}else{B=Fn37864(m,g,e)
a=m.M
j= *_f64(a,uint32(e)+8)
k= *_f64(a,uint32(e))
switch B&3-1{case 0:J=Fn37865(m,k,j,1)
a=m.M
c=base.F64_neg(J)
case 1:K=Fn37863(m,k,j)
a=m.M
c=base.F64_neg(K)
case 2:L=Fn37865(m,k,j,1)
a=m.M
c=L
default:I=Fn37863(m,k,j)
a=m.M
c=I
}
}
}
m.G0=e+16
*_f32(a,uint32(r))=base.F32_demote_f64(base.F64_mul(b,c))
u=base.F64_add(u,float64(1))
q=q-1
r=r+4
continue
break
}
n=n+1
t=base.F64_add(t,float64(1))
o=o+l0<<2
continue
break
}
}
return l
}
func Fn28580(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{a:=m.M
var I,h,J,g,i,b,K,j,L,N,O,k,l,n,c,ad int32
var ae,P,Q,R,o,S,T,U,p,q,r,d,af,ag,V,s int32
var W,X,Y,Z,t,u,v,e,aa,w,x,y,f,ah,ai,ab int32
var z,A,B,C,D,ac,E,F,G,H int64
I=16
h=base.I32_div_s(l5,I)
J=4
g=l5-h<<(uint(J)%32)
i=base.I32_div_s(l4,I)
b=l4-i<<(uint(J)%32)
if b<=0{B=0
}else{K=l4-b
j=0
if j<l5{L=l5
}else{L=j
}
N=0
if N<b{O=b
}else{O=N
}
k=l0+K
l=l2+K
n=j
z=0
for{if base.B2i32(n==L)==0{c=0
A=z
for{if base.B2i32(c==O)==0{ad=int32(*_u8(a,uint32(k+c)))
ae=int32(*_u8(a,uint32(l+c)))
P=ad-ae
c=c+1
A=A+base.I64_extend_i32_u(P*P)
continue
}
break
break
}
k=k+l1
l=l+l3
n=n+1
z=A
continue
}
break
break
}
B=z
}
if 0<g{Q=l5-g
R=l4-b
o=0
if o<g{S=g
}else{S=o
}
T=0
if T<R{U=R
}else{U=T
}
p=l0+Q*l1
q=l2+l3*Q
r=o
C=0
for{if base.B2i32(r==S)==0{d=0
D=C
for{if base.B2i32(d==U)==0{af=int32(*_u8(a,uint32(p+d)))
ag=int32(*_u8(a,uint32(q+d)))
V=af-ag
d=d+1
D=D+base.I64_extend_i32_u(V*V)
continue
}
break
break
}
p=p+l1
q=q+l3
r=r+1
C=D
continue
}
break
break
}
ac=C+B
}else{ac=B
}
s=0
if s<h{W=h
}else{W=s
}
X=4
Y=0
if Y<i{Z=i
}else{Z=Y
}
t=l0
u=l2
v=s
E=ac
for{if v!=W{e=0
F=E
for{if Z<<4!=e{aa=16
w=t+e
x=u+e
y=0
G=0
for{if base.B2i32(y==aa)==0{f=0
H=G
for{if base.B2i32(f==aa)==0{ah=int32(*_u8(a,uint32(w+f)))
ai=int32(*_u8(a,uint32(x+f)))
ab=ah-ai
f=f+1
H=H+base.I64_extend_i32_u(ab*ab)
continue
}
break
break
}
w=w+l1
x=x+l3
y=y+1
G=H
continue
}
break
break
}
e=e+16
F=G+F
continue
}
break
break
}
t=t+l1<<(uint(X)%32)
u=u+l3<<(uint(X)%32)
v=v+1
E=F
continue
}
break
break
}
return E
}
func Fn28588(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{a:=m.M
var P,k,Q,d,l,b,R,n,S,T,U,e,o,p,q,r int32
var f,aj,ak,V,W,X,s,Y,Z,aa,g,t,u,v,w,h int32
var al,am,ab,x,ac,ad,ae,af,y,z,A,c,ag,i,B,C int32
var D,E,j,an,ao,ah int32
var F,G,H,I,J,ai,K,L,N,O int64
P=16
k=base.I32_div_s(l5,P)
Q=4
d=l5-k<<(uint(Q)%32)
l=base.I32_div_s(l4,P)
b=l4-l<<(uint(Q)%32)
if b<=0{H=0
}else{R=l4-b
n=0
if n<l5{S=l5
}else{S=n
}
T=0
if T<b{U=b
}else{U=T
}
e=1
o=(l2+R)<<(uint(e)%32)
p=(l0+R)<<(uint(e)%32)
q=n
F=0
for{if q!=S{r=U
f=0
G=F
for{if r!=0{aj=int32(*_u16(a,uint32(p+f)))
ak=int32(*_u16(a,uint32(o+f)))
V=aj-ak
r=r-1
f=f+2
G=G+base.I64_extend_i32_u(V*V)
continue
}
break
break
}
o=o+l3<<(uint(e)%32)
p=p+l1<<(uint(e)%32)
q=q+1
F=G
continue
}
break
break
}
H=F
}
if 0<d{W=l5-d
X=l4-b
s=0
if s<d{Y=d
}else{Y=s
}
Z=0
if Z<X{aa=X
}else{aa=Z
}
g=1
t=(l2+l3*W)<<(uint(g)%32)
u=(l0+W*l1)<<(uint(g)%32)
v=s
I=0
for{if v!=Y{w=aa
h=0
J=I
for{if w!=0{al=int32(*_u16(a,uint32(u+h)))
am=int32(*_u16(a,uint32(t+h)))
ab=al-am
w=w-1
h=h+2
J=J+base.I64_extend_i32_u(ab*ab)
continue
}
break
break
}
t=t+l3<<(uint(g)%32)
u=u+l1<<(uint(g)%32)
v=v+1
I=J
continue
}
break
break
}
ai=I+H
}else{ai=H
}
x=0
if x<k{ac=k
}else{ac=x
}
ad=4
ae=0
if ae<l{af=l
}else{af=ae
}
y=l0
z=l2
A=x
K=ai
for{if A!=ac{c=0
L=K
for{if af<<4!=c{ag=16
i=1
B=(z+c)<<(uint(i)%32)
C=(y+c)<<(uint(i)%32)
D=0
N=0
for{if base.B2i32(D==ag)==0{E=ag
j=0
O=N
for{if E!=0{an=int32(*_u16(a,uint32(C+j)))
ao=int32(*_u16(a,uint32(B+j)))
ah=an-ao
E=E-1
j=j+2
O=O+base.I64_extend_i32_u(ah*ah)
continue
}
break
break
}
B=B+l3<<(uint(i)%32)
C=C+l1<<(uint(i)%32)
D=D+1
N=O
continue
}
break
break
}
c=c+16
L=N+L
continue
}
break
break
}
y=y+l1<<(uint(ad)%32)
z=z+l3<<(uint(ad)%32)
A=A+1
K=L
continue
}
break
break
}
return K
}
func Fn29226(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,i,c,d,e,j,k,l,n,o,h,p int32
var q,f,g,r,s,t,u int64
b= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0))
if b|(i|(c|d))==0{q=0
*_i64(a,uint32(l1)+8)=q
*_i64(a,uint32(l1))=q
return
}
f=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
e=l2*20+25278240
j= *_i32(a,uint32(e-188))
g=base.I64_extend_i32_u(l2)
r=(f+base.I64_extend_i32_s(j*(c+d-b)))>>(uint(g)%64)
*_u32(a,uint32(l1)+4)=uint32(r)
k= *_i32(a,uint32(e-184))
l= *_i32(a,uint32(e-196))
n= *_i32(a,uint32(e-192))
o=k*d-l*c+n*b
h=i*j
s=(f+base.I64_extend_i32_s(o-h))>>(uint(g)%64)
*_u32(a,uint32(l1)+8)=uint32(s)
p=b*k+d*l+n*c
t=(f+base.I64_extend_i32_s(p+h))>>(uint(g)%64)
*_u32(a,uint32(l1))=uint32(t)
u=(f+base.I64_extend_i32_s(h+o-p))>>(uint(g)%64)
*_u32(a,uint32(l1)+12)=uint32(u)
return
}
func Fn29554(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var x,L,N,O,f,P,Q,R,S,T,y,U,V,i,z,A int32
var B,g,j,k,l,n,h,W,X,C,Y,D,c,o,Z,E int32
var p,F,G,H,q,r,s,d,aa,ab,I,ac,J,e,ad,b int32
var t,u,ae,K,v,w int64
_=R
x=0
L=m.G0
N=m.G4
if L-N<65536{goto c
}
O=m.G0
f=O-16
m.G0=f
if l9==0{b=x
goto a
}
if l10==0{b=x
goto a
}
if l7!=l9{goto b
}
if l8!=l10{goto b
}
P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(P+l6*56)+uint32(_consts[177]))
R=m.T0[Q].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l2,l3,l4,l5,f+12)
a=m.M
S=m.ExcPending
if S!=0{goto d
}
T= *_i32(a,uint32(f)+12)
b=T
a:m.G0=f+16
return b
c:base.Wasm_trap_unreachable()
for{}
b:y=(l9|l10)&3
U= *_i32(a,uint32(l1)+uint32(_consts[178]))
V=int32(*_u8(a,uint32(U)+140))
if V&8!=0{goto e
}
if y==0{goto f
}
ac=m.G0
J=16
e=ac-J
m.G0=e
Fn27634(m,l2,l3,l4,l5,l10,l9,e+12,e+8)
a=m.M
ad= *_i32(a,uint32(e)+12)
m.G0=e+J
b=ad
goto a
d:return 0
e:if y==0{goto g
}
Y=m.G0
D=16
c=Y-D
m.G0=c
Fn27709(m,l2,l3,l4,l5,l10,l9,c+8,c)
a=m.M
ae= *_i64(a,uint32(c)+8)
m.G0=c+D
K=ae
h:o=1
Z= *_i32(a,uint32(l1)+uint32(_consts[179]))
E=Z<<(uint(o)%32)-16
b=base.I32_wrap_i64(int64(uint64(K+base.I64_extend_i32_u(int32(uint32(o<<(uint(E)%32))>>(uint(o)%32))))>>(uint(base.I64_extend_i32_u(E))%64)))
goto a
g:i=0
if i<l9{goto i
}
z=i
j:A=0
if A<l10{goto k
}
B=A
l:g=1
j=l4<<(uint(g)%32)
k=l2<<(uint(g)%32)
l=i
t=0
m:if base.B2i32(l==z)==0{goto n
}
K=t
goto h
i:z=l9
goto j
k:B=l10
goto l
n:n=B
h=0
u=t
o:if n==0{j=j+l5<<(uint(g)%32)
k=k+l3<<(uint(g)%32)
l=l+1
t=u
goto m
}
W=int32(*_u16(a,uint32(k+h)))
X=int32(*_u16(a,uint32(j+h)))
C=W-X
n=n-1
h=h+2
u=u+base.I64_extend_i32_u(C*C)
goto o
f:p=0
if p<l9{goto p
}
F=p
q:G=0
if G<l10{goto r
}
H=G
s:q=l2
r=l4
s=p
v=0
t:if base.B2i32(s==F)==0{goto u
}
b=base.I32_wrap_i64(v)
goto a
p:F=l9
goto q
r:H=l10
goto s
u:d=0
w=v
v:if base.B2i32(d==H)!=0{q=q+l3
r=r+l5
s=s+1
v=w
goto t
}
aa=int32(*_u8(a,uint32(q+d)))
ab=int32(*_u8(a,uint32(r+d)))
I=aa-ab
d=d+1
w=w+base.I64_extend_i32_u(I*I)
goto v
}
func Fn29613(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var J,b,K,f,L,N,O,n,o,p,c,q,P,r,s,t int32
var d,u,Q,v,w,g,h,x,R,y,z,i,j,A,e,B int32
var k,C,D,E,F,l,G,H,I int32
J=m.G0
b=J-32
m.G0=b
K= *_i32(a,uint32(l0)+uint32(_consts[180]))
f= *_i32(a,uint32(K))
L=int32(*_u16(a,uint32(f)+155))
N=int32(*_u8(a,uint32(f)+2))
Fn27629(m,b+28,l2,f+16,int32(uint32(L)>>4)&3+base.B2i32(uint32((N-21)&255)<2),l0+11376)
a=m.M
O= *_i32(a,uint32(l0)+uint32(_consts[181]))
n=O<<3
o=int32(*_i16(a,uint32(b)+28))
p=o-8184
if p<n{c=n
}else{c=p
}
if c<= -16383{q= -16383
}else{q=c
}
*_i32(a,uint32(b)+20)=q
P= *_i32(a,uint32(l0)+uint32(_consts[182]))
r=P<<3
s=int32(*_i16(a,uint32(b)+30))
t=s-8184
if t<r{d=r
}else{d=t
}
if d<= -16383{u= -16383
}else{u=d
}
*_i32(a,uint32(b)+12)=u
Q= *_i32(a,uint32(l0)+uint32(_consts[183]))
v=Q<<3
w=o+8184
if v<w{g=v
}else{g=w
}
if g<c{h=c
}else{h=g
}
if 16383<=h{x=16383
}else{x=h
}
*_i32(a,uint32(b)+24)=x
R= *_i32(a,uint32(l0)+uint32(_consts[184]))
y=R<<3
z=s+8184
if y<z{i=y
}else{i=z
}
if i<d{j=d
}else{j=i
}
if 16383<=j{A=16383
}else{A=j
}
*_i32(a,uint32(b)+16)=A
e=b+12
B= *_i32(a,uint32(e))
k=int32(*_i16(a,uint32(l1)+2))
C= *_i32(a,uint32(e)+4)
if k<C{D=k
}else{D=C
}
if k<B{E=B
}else{E=D
}
*_u16(a,uint32(l1)+2)=uint16(E)
F= *_i32(a,uint32(e)+8)
l=int32(*_i16(a,uint32(l1)))
G= *_i32(a,uint32(e)+12)
if l<G{H=l
}else{H=G
}
if l<F{I=F
}else{I=H
}
*_u16(a,uint32(l1))=uint16(I)
m.G0=b+32
return
}
func Fn29695(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var R,u,c,S,h,T,U,V,l,W,n,i,v,X,Y,b int32
var Z,aa,ab,o,j,p,w,x,y,z,A,B,C,D,k,ac int32
var q,d,ad,E,f,ae,F,r,G,H,I,J,af,ag,s,e int32
var ah,K,g,ai,L,t,N,O,P,Q,aj,ak int32
R= *_i32(a,uint32(l0))
if R==0{goto a
}
u=l0+488
c=0
d:S= *_i32(a,uint32(l2)+uint32(_consts[185]))
if S<=c{goto a
}
h=c+l2
T=int32(*_u8(a,uint32(h)))
switch T{case 0,3:goto e
default:}
b:c=c+1
goto d
a:return
e:U=int32(*_u8(a,uint32(h+500)))
V=int32(*_u8(a,uint32(h+250)))
l=U+V
W=int32(*_u8(a,uint32(h)+uint32(_consts[186])))
n=base.B2i32(W==1)
i=n<<2
v=l0+496+i
X= *_i32(a,uint32(v))
if X!=0{goto f
}
g:b=l0+4+n*148
Fn29693(m,l1,l,c,l0+448+n<<4,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto h
}
aa= *_i32(a,uint32(l1)+uint32(_consts[187]))
ab=int32(*_u8(a,uint32(aa)+77))
if ab!=0{goto i
}
o=3
j:j=0
if j<o{goto k
}
p=j
l:w=b+32
x=b+40
y=b+16
z=b+24
A=8
B=b+A
C= *_i32(a,uint32(b)+96)
D= *_i32(a,uint32(b)+92)
k= *_i32(a,uint32(b)+84)
ac=int32(*_u8(a,uint32(b)+140))
if ac&A!=0{goto m
}
s=x
e=j
n:if e==p{goto c
}
ah= *_i32(a,uint32(s))
K=0
g=base.B2i32(e!=K)<<2
ai= *_i32(a,uint32(w+g))
L= *_i32(a,uint32(g+y))
t= *_i32(a,uint32(g+z))
if e!=0{goto o
}
N=K
p:O=k>>(uint(N)%32)
if e!=0{goto q
}
P=0
r:Q=k>>(uint(P)%32)
aj= *_i32(a,uint32(g+B))
ak= *_i32(a,uint32(b+g))
Fn26131(m,ah,ai,L,t,O,Q,O+aj-t,Q+ak-L,0,t)
a=m.M
s=s+4
e=e+1
goto n
f:Y= *_i32(a,uint32(i+u))
if Y==l{goto b
}
goto g
h:return
i:o=1
goto j
s: *_i32(a,uint32(i+u))=l
*_i32(a,uint32(i+(l0+480)))=c
*_i32(a,uint32(v))=1
goto b
k:p=o
goto l
c:goto s
m:q=x
d=j
t:if d==p{goto c
}
ad= *_i32(a,uint32(q))
E=0
f=base.B2i32(d!=E)<<2
ae= *_i32(a,uint32(w+f))
F= *_i32(a,uint32(f+y))
r= *_i32(a,uint32(f+z))
if d!=0{goto u
}
G=E
v:H=k>>(uint(G)%32)
if d!=0{goto w
}
I=0
x:J=k>>(uint(I)%32)
af= *_i32(a,uint32(f+B))
ag= *_i32(a,uint32(b+f))
Fn26130(m,ad,ae,F,r,H,J,H+af-r,J+ag-F,0,r)
a=m.M
q=q+4
d=d+1
goto t
u:G=C
goto v
w:I=D
goto x
o:N=C
goto p
q:P=D
goto r
}
func Fn29883(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,g,h,p,i,b,q,r,j,s,k,e,l,f,t,u int32
var c,n,v,w,x,y,o int32
d=1
g= *(*int32)(unsafe.Add(a,_consts[188]))
h= *(*int32)(unsafe.Add(a,_consts[189]))
p= *(*int32)(unsafe.Add(a,_consts[190]))
i= *(*int32)(unsafe.Add(a,_consts[191]))
b=0
for{q=int32(*_u8(a,uint32(b+(l0-l1<<(uint(d)%32)))))
r=int32(*_u8(a,uint32(b+(l0+l1))))
j=q-r
s=int32(*_u8(a,uint32(i+j)))
k=b+(l0-l1)
e=int32(*_u8(a,uint32(k)))
l=l0+b
f=int32(*_u8(a,uint32(l)))
t=int32(*_u8(a,uint32(i+(e-f))))
if s+t<<2<=l2<<(uint(d)%32)|d{u=int32(*_i8(a,uint32(j+p)))
c=3
n=u+(f-e)*c
v=int32(*_i8(a,uint32(h+(n+4)>>(uint(c)%32))))
w=int32(*_i8(a,uint32(h+(n+c)>>(uint(c)%32))))
x=int32(*_u8(a,uint32(w+(g+e))))
*_u8(a,uint32(k))=uint8(x)
y=int32(*_u8(a,uint32(g+(f-v))))
*_u8(a,uint32(l))=uint8(y)
}else{}
o=b+1
if o!=16{b=o
continue
}
break
break
}
return
}
func Fn29934(m*base.Module,l0 int32,l1 int32)int32{i:=m.M
var c,d,a,e,j,k,b,l,f,n,o,p,g,q,r,s int32
var t,u,v,w,x,y,h,z,A,B,C,D,E int32
c= *(*int32)(unsafe.Add(i,uint32(l1)))
d= *(*int32)(unsafe.Add(i,uint32(l0)))
a=255
e= *(*int32)(unsafe.Add(i,uint32(l1-4)))
j=e&a
k=d&a-j
b=31
l=k>>(uint(b)%32)
f=24
n=int32(uint32(e)>>(uint(f)%32))
o=int32(uint32(d)>>(uint(f)%32))-n
p=o>>(uint(b)%32)
g=8
q=int32(uint32(e)>>(uint(g)%32))&a
r=int32(uint32(d)>>(uint(g)%32))&a-q
s=r>>(uint(b)%32)
t=int32(uint32(c)>>(uint(f)%32))-n
u=t>>(uint(b)%32)
v=c&a-j
w=v>>(uint(b)%32)
x=int32(uint32(c)>>(uint(g)%32))&a-q
y=x>>(uint(b)%32)
h=16
z=int32(uint32(e)>>(uint(h)%32))&a
A=int32(uint32(c)>>(uint(h)%32))&a-z
B=A>>(uint(b)%32)
C=int32(uint32(d)>>(uint(h)%32))&a-z
D=C>>(uint(b)%32)
if k^l-l+(o^p-p)+(r^s-s)-(t^u-u+(v^w-w)+(x^y-y)+(A^B-B))+(C^D-D)<=0{E=c
}else{E=d
}
return E
}
func Fn29937(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,c,k,g,d,l,n,e,o,p,q,h,r,i,s int32
var t,j,u,v int32
f=0
if l1<=f{goto a
}
if l1!=1{goto b
}
s=f
c:t=s<<2
j= *_i32(a,uint32(l0+t))
u=int32(uint32(j)>>8)
v=16711935
*_i32(a,uint32(l2+t))=(u&255+j&v+u<<16)&v|j&-16711936
a:return
b:b=l2
c=l0
k=f
d:g= *_i32(a,uint32(c))
d=8
l=int32(uint32(g)>>(uint(d)%32))
n=255
e=16711935
o=16
p= -16711936
*_i32(a,uint32(b))=(l&n+g&e+l<<(uint(o)%32))&e|g&p
q=4
h= *_i32(a,uint32(c+q))
r=int32(uint32(h)>>(uint(d)%32))
*_i32(a,uint32(b+q))=(r&n+h&e+r<<(uint(o)%32))&e|h&p
i=k+2
if l1&2147483646!=i{b=b+d
c=c+d
k=i
goto d
}
if l1&1==0{goto a
}
s=i
goto c
}
func Fn29979(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,e,f,b,h,i,D,j,g,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,c,C int32
if 0<l4{d=l0
e=l1
f=l2
b=l3
h=l4
for{i=255
*_u8(a,uint32(b+3))=uint8(i)
D=int32(*_u8(a,uint32(d)))
j=8
g=int32(uint32(D*19077)>>(uint(j)%32))
k=int32(*_u8(a,uint32(e)))
l=g+int32(uint32(k*33050)>>(uint(j)%32))
n=17685
o=l-n
if uint32(n)<=uint32(l){p=i
}else{p=0
}
if uint32(o)<16384{q=int32(uint32(o)>>6)
}else{q=p
}
*_u8(a,uint32(b+2))=uint8(q)
r=int32(*_u8(a,uint32(f)))
s=int32(uint32(r*26149)>>8)+g
t=14234
u=s-t
if uint32(t)<=uint32(s){v=255
}else{v=0
}
if uint32(u)<16384{w=int32(uint32(u)>>6)
}else{w=v
}
*_u8(a,uint32(b))=uint8(w)
x=8
y=g-(int32(uint32(k*6419)>>(uint(x)%32))+int32(uint32(r*13320)>>(uint(x)%32)))
z=y+8708
if-8708<=y{A=255
}else{A=0
}
if uint32(z)<16384{B=int32(uint32(z)>>6)
}else{B=A
}
*_u8(a,uint32(b+1))=uint8(B)
c=1
C=h-c
if C!=0{d=d+c
e=e+c
f=f+c
b=b+4
h=C
continue
}
break
break
}
}else{}
return
}
func Fn29980(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,e,f,b,h,i,D,j,g,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,c,C int32
if 0<l4{d=l0
e=l1
f=l2
b=l3
h=l4
for{i=255
*_u8(a,uint32(b+3))=uint8(i)
D=int32(*_u8(a,uint32(d)))
j=8
g=int32(uint32(D*19077)>>(uint(j)%32))
k=int32(*_u8(a,uint32(f)))
l=g+int32(uint32(k*26149)>>(uint(j)%32))
n=14234
o=l-n
if uint32(n)<=uint32(l){p=i
}else{p=0
}
if uint32(o)<16384{q=int32(uint32(o)>>6)
}else{q=p
}
*_u8(a,uint32(b+2))=uint8(q)
r=int32(*_u8(a,uint32(e)))
s=int32(uint32(r*33050)>>8)+g
t=17685
u=s-t
if uint32(t)<=uint32(s){v=255
}else{v=0
}
if uint32(u)<16384{w=int32(uint32(u)>>6)
}else{w=v
}
*_u8(a,uint32(b))=uint8(w)
x=8
y=g-(int32(uint32(r*6419)>>(uint(x)%32))+int32(uint32(k*13320)>>(uint(x)%32)))
z=y+8708
if-8708<=y{A=255
}else{A=0
}
if uint32(z)<16384{B=int32(uint32(z)>>6)
}else{B=A
}
*_u8(a,uint32(b+1))=uint8(B)
c=1
C=h-c
if C!=0{d=d+c
e=e+c
f=f+c
b=b+4
h=C
continue
}
break
break
}
}else{}
return
}
func Fn29983(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,e,f,b,h,i,D,j,g,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,c,C int32
if 0<l4{d=l0
e=l1
f=l2
b=l3
h=l4
for{i=255
*_u8(a,uint32(b))=uint8(i)
D=int32(*_u8(a,uint32(d)))
j=8
g=int32(uint32(D*19077)>>(uint(j)%32))
k=int32(*_u8(a,uint32(e)))
l=g+int32(uint32(k*33050)>>(uint(j)%32))
n=17685
o=l-n
if uint32(n)<=uint32(l){p=i
}else{p=0
}
if uint32(o)<16384{q=int32(uint32(o)>>6)
}else{q=p
}
*_u8(a,uint32(b+3))=uint8(q)
r=int32(*_u8(a,uint32(f)))
s=int32(uint32(r*26149)>>8)+g
t=14234
u=s-t
if uint32(t)<=uint32(s){v=255
}else{v=0
}
if uint32(u)<16384{w=int32(uint32(u)>>6)
}else{w=v
}
*_u8(a,uint32(b+1))=uint8(w)
x=8
y=g-(int32(uint32(k*6419)>>(uint(x)%32))+int32(uint32(r*13320)>>(uint(x)%32)))
z=y+8708
if-8708<=y{A=255
}else{A=0
}
if uint32(z)<16384{B=int32(uint32(z)>>6)
}else{B=A
}
*_u8(a,uint32(b+2))=uint8(B)
c=1
C=h-c
if C!=0{d=d+c
e=e+c
f=f+c
b=b+4
h=C
continue
}
break
break
}
}else{}
return
}
func Fn30110(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,b,z,A,d,l,h,B,C,i,n,e,o,D,p,q int32
var r,s,t,E,F,j,G,f,u,H,g,v,I,w,x,J int32
var k int32
var c int64
y=m.G0
b=y-16
m.G0=b
z= *_i32(a,uint32(l0))
if l2<0{goto a
}
d=l2
b:l=4432
if d<=0{goto c
}
h=int32(int64(int32(4)<<(uint(d)%32))+int64(l))
d:if h!=0{goto e
}
f: *_i64(a,uint32(l0)+3240)= -1
*_i32(a,uint32(l0))=z
*_i32(a,uint32(l0)+3236)=d
B=65535
*_u16(a,uint32(l0)+3248)=uint16(B)
*_i32(a,uint32(l0)+3304)=16843009
C=1
*_u8(a,uint32(l0)+3308)=uint8(C)
c=0
*_i64(a,uint32(l0)+3256)=c
*_i64(a,uint32(l0)+3264)=c
*_i64(a,uint32(l0)+3272)=c
*_i64(a,uint32(l0)+3280)=c
*_i64(a,uint32(l0)+3288)=c
*_i64(a,uint32(l0)+3296)=c
i=b+4
n=0
e= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(i)+4)=e
if e==n{goto g
}
o= *_i32(a,uint32(e)+4)
D= *_i32(a,uint32(e)+8)
p=o
q=o+D<<3
h: *_i32(a,uint32(i)+8)=q
*_i32(a,uint32(i))=p
r= *_i32(a,uint32(b)+4)
if r!=0{goto i
}
j:m.G0=b+16
return
a:A= *_i32(a,uint32(l0)+3236)
d=A
goto b
c:h=l
goto d
e:base.MemoryFill(m,l0,int32(0),h)
goto f
g:p=n
q=0
goto h
i:s=r
k:t=0
Fn30111(m,l0,s,t,t)
a=m.M
E=m.ExcPending
if E!=0{goto l
}
F= *_i32(a,uint32(b)+4)
j=F+8
*_i32(a,uint32(b)+4)=j
G= *_i32(a,uint32(b)+12)
if G==j{goto m
}
k=j
n:if k!=0{s=k
goto k
}
goto j
l:return
m:f=b+4
u=0
H= *_i32(a,uint32(f)+4)
g= *_i32(a,uint32(H))
if g==u{goto o
}
v= *_i32(a,uint32(g)+4)
I= *_i32(a,uint32(g)+8)
w=v
x=v+I<<3
p: *_i32(a,uint32(f)+8)=x
*_i32(a,uint32(f))=w
*_i32(a,uint32(f)+4)=g
J= *_i32(a,uint32(b)+4)
k=J
goto n
o:w=u
x=0
goto p
}
func Fn30488(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,F,k,l,f,G,n,o,g,p,q,r,s,t,u,h int32
var v,b,c,d,w,x,i,H,y,z,A,B,I,C,D,j int32
var E int32
e= *_i32(a,uint32(l3))
F= *_i32(a,uint32(l2))
k=e+F
l=k&65535
*_i32(a,uint32(l4))=l
f=l5-1
if f==0{}else{if f&1==0{p=e
q=l2
r=l3
s=l4
t=l
u=f
}else{G= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l3)+4)
o=(G+k+int32(uint32(n-e)>>1))&65535
*_i32(a,uint32(l4)+4)=o
g=4
p=n
q=l2+g
r=l3+g
s=l4+g
t=o
u=l5-2
}
if l5==2{}else{h=8
v=p
b=q+h
c=r+h
d=s+h
w=t
x=u
for{i=4
H= *_i32(a,uint32(b-i))
y= *_i32(a,uint32(c-i))
z=1
A=H+w+int32(uint32(y-v)>>(uint(z)%32))
B=65535
*_i32(a,uint32(d-i))=A&B
I= *_i32(a,uint32(b))
C= *_i32(a,uint32(c))
D=(I+A+int32(uint32(C-y)>>(uint(z)%32)))&B
*_i32(a,uint32(d))=D
j=8
E=x-2
if E!=0{v=C
b=b+j
c=c+j
d=d+j
w=D
x=E
continue
}
break
break
}
}
}
return
}
func Fn30777(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,c,k,w,f,g,d,l,x,h,i,n,o,p,q int32
var r,y,j,e,z,A,s,t,b int32
u=int32(*_u8(a,uint32(l0)+8))
if u&2==0{goto d
}
v= *_i32(a,uint32(l1))
if v!=0{goto e
}
c= *_i32(a,uint32(l1)+4)
k= *_i32(a,uint32(l1)+12)
if k!=0{goto f
}
f=c
g:g= *_i32(a,uint32(l1)+8)
d=23
l= *_i32(a,uint32(l1)+16)
if l!=0{goto h
}
h=g
i:if g!=0{goto j
}
i=f
k:if c!=0{goto l
}
n=i
m:o=(n+32)& -64
if o==0{b=d
goto a
}
if c!=0{goto n
}
p=h
o:q=(p+32)& -64
if q==0{b=d
goto a
}
r= *_i32(a,uint32(l0)+28)
if r<=0{b=d
goto a
}
y= *_i32(a,uint32(l0)+32)
j=0
e=y+8
p:z= *_i32(a,uint32(e+4))
if q!=(z+32)&-64{goto b
}
A= *_i32(a,uint32(e))
if o!=(A+32)&-64{goto b
}
s=0
if l2==s{b=s
goto a
}
*_i32(a,uint32(l2))=j
return 0
d:return 35
e:return 7
f:w=base.I32_div_s(k*c+36,int32(72))
f=w
goto g
h:x=base.I32_div_s(l*g+36,int32(72))
h=x
goto i
a:return b
j:i=h
goto k
l:n=f
goto m
n:p=i
goto o
c:b=d
goto a
b:t=j+1
if r!=t{j=t
e=e+16
goto p
}
goto c
goto c
}
func Fn30863(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,i,d,j,k,l,n,o,p,q,e,r,f,g,s int32
var t,c int32
var u,v,w,x,y,z int64
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b)+12)=0
i= *_i32(a,uint32(l0)+8)
if i!=1398163232{goto b
}
d= *_i32(a,uint32(l0)+24)
if d==0{goto c
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j))
*_i32(a,uint32(l1)+24)=d
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+28)=l
u= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l1)+32)=u
v= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l1)+40)=v
w= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l1)+48)=w
n= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+56)=n
o=int32(*_u16(a,uint32(l0)+60))
*_u16(a,uint32(l1)+60)=uint16(o)
p=int32(*_u16(a,uint32(l0)+62))
*_u16(a,uint32(l1)+62)=uint16(p)
q=int32(*_u16(a,uint32(l0)+64))
*_u16(a,uint32(l1)+64)=uint16(q)
x= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(l1)+68)=x
y= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(l1)+76)=y
z= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(l1)+84)=z
e=Fn30775(m,k,d,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
*_i32(a,uint32(l1)+20)=e
f= *_i32(a,uint32(b)+12)
if f!=0{c=f
goto a
}
g= *_i32(a,uint32(l1)+24)
if g!=0{goto e
}
f:t= *_i32(a,uint32(b)+12)
c=t
a:m.G0=b+16
return c
b:c=18
goto a
c:c=37
goto a
d:return 0
e:s= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,e,s,g)
goto f
}
func Fn31180(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,D,u,b,h,v,i,j,w,x,c,E,y,z,F,k int32
var e,f,g,A,l,G,n,o,B,C,p,q,r,s,t int32
d=0
D= *_i32(a,uint32(l1))
u=D+1
b= *_i32(a,uint32(l0)+16)
h=int32(*_u16(a,uint32(b)))
v=u&255-h
if d<v{goto b
}
i=d
c:j=int32(*_u16(a,uint32(b)+4))
w=int32(uint32(u)>>8)-j
x=0
if x<w{goto d
}
c=x
e:E=int32(*_u16(a,uint32(b)+6))
y=E-j
z=y+1
if uint32(z)<=uint32(c){r=i
s=c
t=d
goto a
}
F=int32(*_u16(a,uint32(b)+2))
k=1
e=F-h+k
f=i
g=c
A=d
l=c*e<<(uint(k)%32)
f:if uint32(f)<uint32(e){goto g
}
p=A
h:q=0
if base.B2i32(g==y)==q{f=q
g=g+1
A=p
l=l+e<<(uint(k)%32)
goto f
}
r=q
s=z
t=p
a: *_i32(a,uint32(l1))=r+h|(s+j)<<8
return t
b:i=v
goto c
d:c=w
goto e
g:G= *_i32(a,uint32(b)+12)
n=G+(l+f<<1)
o=f
i:B=int32(*_u16(a,uint32(n)))
if B!=65535{r=o
s=g
t=B
goto a
}
C=o+1
if e!=C{n=n+2
o=C
goto i
}
p=65535
goto h
}
func Fn31331(m*base.Module,l0 int32)int32{a:=m.M
var e,h,i,f,b,j,q,k,r,s,t,u,v,w,x,l int32
var g,c,n,y,o,z,A,p,d int32
e= *_i32(a,uint32(l0)+540)
if e==0{goto c
}
h= *_i32(a,uint32(l0)+544)
if h==0{goto c
}
i=e+h<<2-4
f=i
e:b= *_i32(a,uint32(f))
if b==0{goto a
}
j= *_i32(a,uint32(b)+24)
if j!=0{goto f
}
q= *_i32(a,uint32(b)+12)
k=q
g:r= *_i32(a,uint32(k)+40)
if r&-2==14{goto a
}
s= *_i32(a,uint32(b)+4)
if s!=1970170211{goto a
}
t=int32(*_u16(a,uint32(b)+8))
switch t{case 0:goto h
default:case 3:goto i
}
a:l=f-4
if uint32(e)<=uint32(l){f=l
goto e
}
g=i
j:c= *_i32(a,uint32(g))
if c==0{goto d
}
n= *_i32(a,uint32(c)+24)
if n!=0{goto k
}
y= *_i32(a,uint32(c)+12)
o=y
l:z= *_i32(a,uint32(o)+40)
if z&-2==14{goto d
}
A= *_i32(a,uint32(c)+4)
if A==1970170211{d=c
goto b
}
d:p=g-4
if uint32(e)<=uint32(p){g=p
goto j
}
c:d=0
b:return d
f:k=j
goto g
h:v=int32(*_u16(a,uint32(b)+10))
switch v-4{case 0:d=b
goto b
default:goto a
case 2:goto m
}
i:u=int32(*_u16(a,uint32(b)+10))
if u!=10{goto a
}
d=b
goto b
m:w= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(w)+40)
if x==13{d=b
goto b
}
goto a
k:o=n
goto l
}
func Fn31439(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,w,g,d,e,x,h,c,i,f,j,k,l,n,o,p int32
var q,r,b,s,t,u int32
if l1!=0{v= *_i32(a,uint32(l3))
w= *_i32(a,uint32(l3)+4)
g=l1
d=l2
for{e=int32(*_u16(a,uint32(d)+2))
if e==0{}else{x=int32(*_u16(a,uint32(d)))
h=v-l0*w+x*3
c=int32(*_u8(a,uint32(d)+4))
i=e&7
if i==0{q=h
r=e
}else{f=h
j=e
k=0
for{*_u8(a,uint32(f))=uint8(c)
l=f+3
n=1
o=j-n
p=k+n
if p&65535!=i{f=l
j=o
k=p
continue
}
break
break
}
q=l
r=o
}
if uint32(e)<8{}else{b=q
s=r
for{*_u8(a,uint32(b))=uint8(c)
*_u8(a,uint32(b+21))=uint8(c)
*_u8(a,uint32(b+18))=uint8(c)
*_u8(a,uint32(b+15))=uint8(c)
*_u8(a,uint32(b+12))=uint8(c)
*_u8(a,uint32(b+9))=uint8(c)
*_u8(a,uint32(b+6))=uint8(c)
*_u8(a,uint32(b+3))=uint8(c)
t=s-8
if t&65535!=0{b=b+24
s=t
continue
}
break
break
}
}
}
u=g-1
if u!=0{g=u
d=d+6
continue
}
break
break
}
}else{}
return
}
func Fn31548(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,o,c,p,q,r,d,s,t,e,u,v,w,x int32
var b,f,y,h,z,A,i,g,j,B int32
var C int64
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(o)+760)
p= *_i32(a,uint32(c)+2020)
if p==0{goto d
}
q= *_i32(a,uint32(c)+3084)
r= *_i32(a,uint32(q)+8)
d=m.T0[r].(func(*base.Module,int32,int32)int32)(m,c+3048,l2)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
t= *_i32(a,uint32(c)+2020)
if uint32(t)<=uint32(d){j=3
goto f
}
e= *_i32(a,uint32(c+d<<2)+2024)
if l1==0{b=e
goto a
}
u= *_i32(a,uint32(l0)+68)
if u==0{b=e
goto a
}
v= *_i32(a,uint32(l1)+40)
w= *_i32(a,uint32(v))
x= *_i32(a,uint32(w+d<<2)+4)
*_i32(a,uint32(l0)+72)=x
b=e
a:f= *_i32(a,uint32(b)+616)
*_i32(a,uint32(l0)+728)=f
y= *_i32(a,uint32(b)+640)
*_i32(a,uint32(l0)+744)=y
h=0
z= *_i32(a,uint32(l0)+108)
A= *_i32(a,uint32(z)+1412)
if A==1{g=h
goto b
}
if uint32(f)<1240{g=107
goto b
}
if uint32(f)<33900{goto g
}
i=32768
h:g=i
b: *_i32(a,uint32(l0)+736)=g
*_i32(a,uint32(l0)+768)=b
C= *_i64(a,uint32(b)+536)
*_i64(a,uint32(l0)+584)=C
j=h
f:B=m.G0
m.G0=B+32
return j
c:base.Wasm_trap_unreachable()
for{}
d:b=c+1372
goto a
e:return 0
g:i=1131
goto h
}
func Fn31566(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,b,r,d,s,t,u,g,v,h,w,i,x,y,z int32
var j,e,A,B,C,k,D,c,E,F,l,n,o,G,H,I int32
var J,f int32
p=int32(*_u8(a,uint32(l0)+44))
if p!=0{f=0
goto a
}
q=1
*_u8(a,uint32(l0)+44)=uint8(q)
b= *_i32(a,uint32(l0)+20)
if b==0{goto c
}
r=int32(*_u8(a,uint32(l0)+45))
if r!=0{goto d
}
e:z=int32(*_u16(a,uint32(b)))
j=z+1
f: *_u16(a,uint32(b))=uint16(j)
e= *_i32(a,uint32(l0)+12)
A=int32(*_u16(a,uint32(e)+22))
B=int32(*_u16(a,uint32(e)+58))
C= *_i32(a,uint32(e)+4)
if uint32(C)<uint32(A+B+1){goto g
}
h:c= *_i32(a,uint32(l0)+20)
E=int32(*_u8(a,uint32(l0)+45))
if E!=0{goto i
}
j:I=int32(*_u16(a,uint32(c)+2))
J=I+1
*_u16(a,uint32(c)+2)=uint16(J)
f=0
a:return f
c:return 3
d:d= *_i32(a,uint32(l0)+12)
s=int32(*_u16(a,uint32(d)+56))
t=int32(*_u16(a,uint32(d)+20))
u= *_i32(a,uint32(d)+8)
if uint32(u)<=uint32(s+t){goto k
}
l:h=int32(*_u16(a,uint32(b)))
if h==0{j=1
goto f
}
w= *_i32(a,uint32(b)+12)
i=1
x=int32(*_u16(a,uint32(b)+2))
y=x-i
*_u16(a,uint32(w+h<<(uint(i)%32)-2))=uint16(y)
goto e
k:g=Fn30733(m,d,0,1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if g!=0{f=g
goto a
}
goto l
b:return 0
g:k=Fn30733(m,e,1,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if k!=0{f=k
goto a
}
goto h
i:F= *_i32(a,uint32(c)+4)
l=int32(*_u16(a,uint32(c)+2))
n=F+l<<3
o=10
*_i32(a,uint32(n)+4)=l2>>(uint(o)%32)
*_i32(a,uint32(n))=l1>>(uint(o)%32)
G= *_i32(a,uint32(c)+8)
H=1
*_u8(a,uint32(l+G))=uint8(H)
goto j
}
func Fn31631(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,x,g,y,z,h,A,i,B,C,c,d,j,k,l int32
var n,o,p,q,r,D,E,s,F,t,e,u,v,G,w int32
f=0
b= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l1)+4)
if x<=b{goto c
}
h=b
d:A= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=h
i= *_i32(a,uint32(l1)+12)
B= *_i32(a,uint32(l0))
if 0<B{goto e
}
a:E= *_i32(a,uint32(l1))
e=E
f:u=A-e
if u<=0{goto b
}
v=u<<2
if v==0{goto b
}
base.MemoryFill(m,i+e<<2,int32(0),v)
b:G= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=G
w=0
g:return w
c:g=Fn31607(m,l1,b+1)
a=m.M
y=m.ExcPending
if y!=0{goto h
}
if g!=0{w=g
goto g
}
z= *_i32(a,uint32(l0))
h=z
goto d
h:return 0
i:s=1
*_i32(a,uint32(p))=s
F= *_i32(a,uint32(l1))
t=F+s
*_i32(a,uint32(l1))=t
e=t
goto f
e:C= *_i32(a,uint32(l0)+12)
c=i
d=C
j=f
k=f
j:l= *_i32(a,uint32(d))
n=1
*_i32(a,uint32(c))=j|l<<(uint(n)%32)&268435454
o=4
p=c+o
q=int32(uint32(l)>>27)
r=k+n
D= *_i32(a,uint32(l0))
if r<D{c=p
d=d+o
j=q
k=r
goto j
}
if q!=0{goto i
}
goto a
goto a
}
func Fn31666(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,h,i,j,k,l,n,o,p,q,r,s,b int32
var c,t,u,v,w,x,y,z,A int32
_,_=n,r
d=m.G0
e=m.G4
if d-e<65536{goto e
}
f=m.G0
m.G0=f-32
g=16
*_u8(a,uint32(l0)+140)=uint8(g)
*_i32(a,uint32(l0)+136)=0
*_i64(a,uint32(l0)+128)=0
h=2
*_u8(a,uint32(l0)+124)=uint8(h)
*_i32(a,uint32(l0))=25829408
i=int32(*_u16(a,uint32(l0)+141))
j=i&65528
*_u16(a,uint32(l0)+141)=uint16(j)
k=Fn34415(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn34402(m,l0+160,k)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn34415(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn34402(m,l0+196,p)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b= *_i32(a,uint32(l3))
if l1!=0{goto c
}
if 0<b{goto c
}
*_i32(a,uint32(l3))=7
b:A=m.G0
m.G0=A+32
return l0
e:base.Wasm_trap_unreachable()
for{}
a:return 0
c:if b<=0{goto f
}
if l1!=0{goto g
}
d:goto b
f:if l1==0{goto h
}
c=0
base.MemoryFill(m,l0+4,c,int32(120))
t=2
*_u8(a,uint32(l0)+124)=uint8(t)
*_i32(a,uint32(l0)+136)=l1
u=int32(*_u8(a,uint32(l0)+140))
v=u&240
*_u8(a,uint32(l0)+140)=uint8(v)
Fn31657(m,l0,l2,c,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
h: *_i32(a,uint32(l3))=1
goto b
g:x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(x)+4)
m.T0[y].(func(*base.Module,int32))(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto d
goto d
}
func Fn31680(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,q,r,s,b,t,u,v,w,x,y,z,A,c,g,h int32
var B,i,C,D,E,F,d,j,k,G,l,n,o,e int32
var H,I,p float64
f=0
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+12)=0
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+20)
v=m.T0[u].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{e=f
goto b
}
x=int32(*_u8(a,uint32(l0)+140))
if x&1==0{goto e
}
i=f
f:H= *_f64(a,uint32(l0)+128)
C=int32(*_u8(a,uint32(l1)+140))
if C&1==0{goto g
}
l=i
h:I= *_f64(a,uint32(l1)+128)
n=l
p=I
i:if base.F64_eq(H,p)!=0{o=n
goto c
}
e=0
b:m.G0=b+16
return e
d:base.Wasm_trap_unreachable()
for{}
a:return 0
c:e=base.B2i32(o<=0)
goto b
e:y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+124)
m.T0[z].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c= *_i32(a,uint32(b)+12)
if 0<c{o=c
goto c
}
g=int32(*_u8(a,uint32(l0)+140))
if g&20==4{goto j
}
h= -12
k:B=h&g|1
*_u8(a,uint32(l0)+140)=uint8(B)
i=c
goto f
j:h= -10
goto k
g:D= *_i32(a,uint32(l1))
E= *_i32(a,uint32(D)+124)
m.T0[E].(func(*base.Module,int32,int32))(m,l1,b+12)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d= *_i32(a,uint32(b)+12)
if 0<d{n=d
p=float64(0)
goto i
}
j=int32(*_u8(a,uint32(l1)+140))
if j&20==4{goto l
}
k= -12
m:G=k&j|1
*_u8(a,uint32(l1)+140)=uint8(G)
l=d
goto h
l:k= -10
goto m
}
func Fn31935(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,c,p,q,r,j,b,s,g,d,h,f,t,k,u,v int32
var w,x,y,l,z,i,A,n,B,C,D,E,F,G,H int32
var e int64
_,_,_,_,_=s,u,C,E,G
o=m.G0
c=o-400
m.G0=c
p= *_i32(a,uint32(l4))
if 0<p{goto b
}
q= *_i32(a,uint32(l0)+112)
if q==0{goto d
}
j=8
b=c+j
*_i32(a,uint32(b))=25842336
s=Fn32068(m,c+12)
a=m.M
g=0
*_i32(a,uint32(b)+280)=g
*_u8(a,uint32(b)+148)=uint8(g)
*_i32(a,uint32(b)+144)=j
*_i32(a,uint32(b)+140)=c+160
*_u8(a,uint32(b)+136)=uint8(g)
*_i32(a,uint32(b))=25858020
d=c+296
e=0
*_i64(a,uint32(d)+8)=e
h=0
*_u8(a,uint32(d)+4)=uint8(h)
*_u16(a,uint32(d)+16)=uint16(h)
*_i64(a,uint32(d)+24)=e
*_i64(a,uint32(d)+32)=e
*_i64(a,uint32(d)+40)=e
*_i64(a,uint32(d)+48)=e
*_u16(a,uint32(d)+56)=uint16(h)
*_i32(a,uint32(d))=25855028
f=c+360
t=17
*_u8(a,uint32(f)+10)=uint8(t)
k=0
*_u16(a,uint32(f)+8)=uint16(k)
*_i32(a,uint32(f)+4)=k
*_i32(a,uint32(f))=25849780
*_i32(a,uint32(b)+364)=9844351
u=Fn32396(m,d,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+112)
Fn32450(m,w+752,b,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l3==0{goto c
}
y= *_i32(a,uint32(l4))
if 0<y{goto c
}
l=int32(*_i16(a,uint32(l2)+4))
z= *_i32(a,uint32(l2)+8)
i=Fn32104(m,c+376,l3,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if l<0{goto e
}
n=l>>5
f: *_i32(a,uint32(i)+4)=n
Fn32095(m,b,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn32105(m,i)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c: *_i32(a,uint32(c)+380)=l2
*_i32(a,uint32(c)+376)=26254056
E=Fn32091(m,b,c+376,l4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn32623(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:m.G0=c+400
return l2
d: *_i32(a,uint32(l4))=7
Fn35503(m,l2)
a=m.M
r=m.ExcPending
if r==0{goto b
}
a:return 0
e:n=z
goto f
}
func Fn31959(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,b,d,o,f,B,p,C,i,D,j,q,E,r,F,G int32
var s,H,I,h,J,t,u,v,K,k,l,L,n,c,w,g int32
var e,N,O,x,y,z,P,Q,R,S,T,U,V,W int32
_,_=Q,S
A=m.G0
b=A+ -64
m.G0=b
d= *_i32(a,uint32(l0)+112)
if d==0{goto c
}
o=int32(*_u16(a,uint32(l1)+4))
f=base.I32_extend16_s(o)
if o&1!=0{goto e
}
p=int32(*_u16(a,uint32(d)+384))
if p&1!=0{h=f
goto d
}
C= *_i32(a,uint32(l1)+8)
if f<0{goto f
}
i=f>>5
g:D= *_i32(a,uint32(d)+388)
j=base.I32_extend16_s(p)
if j<0{goto h
}
q=j>>5
i:if i!=q{h=f
goto d
}
E= *_i32(a,uint32(d)+396)
if j&2!=0{goto j
}
r=E
k:F= *_i32(a,uint32(l1)+16)
G=int32(*_u16(a,uint32(l1)+4))
if G&2!=0{goto l
}
s=F
m:H=Fn37983(m,s,r,i<<1)
a=m.M
if H==0{goto c
}
I=int32(*_u16(a,uint32(l1)+4))
h=I
d:J= *_i32(a,uint32(l1)+8)
t=base.I32_extend16_s(h)
if t<0{goto n
}
u=t>>5
o:if 0<u{goto p
}
U= *_i32(a,uint32(l0)+112)
Fn35503(m,U+380)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
q: *_i32(a,uint32(b))=0
Fn31908(m,l0,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c:m.G0=b- -64
return
e:B=int32(*_u16(a,uint32(d)+384))
if B&1==0{h=f
goto d
}
goto c
f:i=C
goto g
h:q=D
goto i
j:r=d+386
goto k
l:s=l1+6
goto m
n:u=J
goto o
p:v=0
K= *_i32(a,uint32(l1)+8)
k=int32(*_i16(a,uint32(l1)+4))
if k<v{goto r
}
l=k>>5
s:if uint32(l)<=uint32(v){g=65535
goto b
}
L= *_i32(a,uint32(l1)+16)
if k&2!=0{goto t
}
n=L
u:c=int32(*_u16(a,uint32(n+0)))
if c&63488!=55296{g=c
goto b
}
if c&1024==0{goto v
}
g=c
b:e=g
w:N=2
*_u16(a,uint32(b)+4)=uint16(N)
*_i32(a,uint32(b))=26254004
if uint32(e)<=65535{goto x
}
if 1114111<uint32(e){goto y
}
O=int32(uint32(e)>>10)-10304
*_u16(a,uint32(b)+6)=uint16(O)
x=e&1023| -9216
y=8
z=66
z: *_u16(a,uint32(b+y))=uint16(x)
*_u16(a,uint32(b)+4)=uint16(z)
y:P= *_i32(a,uint32(l0)+112)
Q=Fn35529(m,P+380,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn35521(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto q
r:l=K
goto s
t:n=l1+6
goto u
v:if 1==l{g=c
goto b
}
w=int32(*_u16(a,uint32(n+2)))
if w&64512!=56320{g=c
goto b
}
e=c<<10+w-56613888
goto w
x:x=e
y=6
z=34
goto z
a:return
}
func Fn32111(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,p,q,r,s,t,u,v,w,x,y,z,A,B,C int32
var D,E,F,G,f,H,I,J,K,g,b,L,N,h,i,O int32
var P,d,Q,R int32
var S,T,j,U int64
var c,k,l,e float64
_,_,_=v,z,L
n=Fn34393(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=16
*_u8(a,uint32(l0)+140)=uint8(p)
*_i32(a,uint32(l0)+136)=0
*_i64(a,uint32(l0)+128)=0
q=2
*_u8(a,uint32(l0)+124)=uint8(q)
*_i32(a,uint32(l0))=25829408
r=int32(*_u16(a,uint32(l0)+141))
s=r&65528
*_u16(a,uint32(l0)+141)=uint16(s)
t=Fn34415(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn34402(m,l0+160,t)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn34415(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn34402(m,l0+196,x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l2))
if B<=0{goto e
}
c:J=1
*_u16(a,uint32(l0)+248)=uint16(J)
*_i64(a,uint32(l0)+240)=6794640561433
*_i64(a,uint32(l0)+232)= -4420782155791597568
*_i32(a,uint32(l0))=25842684
K=m.G0
g=16
b=K-g
m.G0=b
L=Fn37732(m,b)
a=m.M
S= *_i64(a,uint32(b))
T= *_i64(a,uint32(b)+8)
m.G0=b+g
j=1000
U=base.I64_div_s(T,j)
c=base.F64_convert_i64_s(S*j+U)
N= *_i32(a,uint32(l2))
if N<=0{goto f
}
b:return l0
a:return 0
e:base.MemoryFill(m,l0+4,int32(0),int32(120))
C=int32(*_u8(a,uint32(l0)+140))
D=C&240
*_u8(a,uint32(l0)+140)=uint8(D)
E=2
*_u8(a,uint32(l0)+124)=uint8(E)
F= *_i32(a,uint32(l1))
G= *_i32(a,uint32(F)+48)
f=m.T0[G].(func(*base.Module,int32)int32)(m,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+136)=f
if f==0{goto g
}
Fn31657(m,l0,n,0,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
g: *_i32(a,uint32(l2))=7
goto c
h: *_i32(a,uint32(l2))=1
goto b
f:k=float64(1.838821689216e+17)
if base.F64_gt(c,k)!=0{goto i
}
l=float64(-1.84303902528e+17)
if base.F64_lt(c,l)!=0{goto j
}
O=Fn34592(m,c)
a=m.M
if O!=0{goto h
}
P=int32(*_u8(a,uint32(l0)+140))
e=c
d=P
d: *_f64(a,uint32(l0)+128)=e
Q=d&240|9
*_u8(a,uint32(l0)+140)=uint8(Q)
base.MemoryFill(m,l0+4,int32(0),int32(120))
R=2
*_u8(a,uint32(l0)+124)=uint8(R)
goto b
i:h=int32(*_u8(a,uint32(l0)+140))
if h&16!=0{e=k
d=h
goto d
}
*_i32(a,uint32(l2))=1
goto b
j:i=int32(*_u8(a,uint32(l0)+140))
if i&16!=0{e=l
d=i
goto d
}
*_i32(a,uint32(l2))=1
goto b
}
func Fn32121(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,e,r,s,t,u,v,w,x,y,g,z,A,B,C,h int32
var D,E,b,i,j,F,d int32
var c,k,G,l,H,n,o,I,p,J,q int64
f=0
*_u8(a,uint32(l0)+249)=uint8(f)
e=Fn31728(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
s= *_i32(a,uint32(l2))
if 0<s{d=f
goto a
}
if l1!=3{goto b
}
t= *_i32(a,uint32(l0)+80)
u= *_i32(a,uint32(l0)+244)
if t!=u{goto b
}
v= *_i32(a,uint32(l0)+240)
if e<v{goto b
}
w=1
*_u8(a,uint32(l0)+249)=uint8(w)
x=Fn31728(m,l0,3,l2)
a=m.M
y=m.ExcPending
if y==0{return x
}
c:return 0
a:return d
b:g=int32(*_i8(a,uint32(l0)+248))
z= *_i32(a,uint32(l0)+240)
if g!=base.B2i32(z<=e){goto d
}
b=e
i=g
e:if i&255==0{goto f
}
j= *_i32(a,uint32(l0)+80)
F= *_i32(a,uint32(l0)+244)
if j!=F{goto g
}
c=base.I64_extend_i32_s(j)-1
k=400
if 0<=c{goto h
}
l=1
H=base.I64_div_s(c+l,k)
n=H-l
i:o=100
if 0<=c{goto j
}
p=1
J=base.I64_div_s(c+p,o)
q=J-p
k:switch l1-4{case 0:goto l
default:d=b
goto a
case 2:goto m
}
d:A=1
*_u8(a,uint32(l0)+249)=uint8(A)
B=Fn31728(m,l0,l1,l2)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
h=0
D= *_i32(a,uint32(l2))
if h<D{d=h
goto a
}
E=int32(*_u8(a,uint32(l0)+248))
b=B
i=E
goto e
f:return b
g:return b
h:G=base.I64_div_s(c,k)
n=G
goto i
j:I=base.I64_div_s(c,o)
q=I
goto k
l:d=b+14
goto a
m:return b+base.I32_wrap_i64(q-n)-2
}
func Fn33043(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,b,i,j,k,l,d,n,o,p,e,q,r,c int32
var s int32
f= *_i32(a,uint32(l0)+48)
g=Fn35425(m,f,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
if g!=0{return 1
}
if l2==0{return 0
}
if l1<=1631{return base.B2i32(uint32(l1-48)<10)
}
b= *_i32(a,uint32(l0))
i= *_i32(a,uint32(b)+8)
if uint32(l1)<=55295{j= *_i32(a,uint32(b))
k=int32(*_u16(a,uint32(j+int32(uint32(l1)>>4)&268435454)))
c=l1&31+k<<2
}else{if uint32(l1)<=65535{l= *_i32(a,uint32(b))
if uint32(l1)<56320{d=640
}else{d=0
}
n=int32(*_u16(a,uint32(l+d+int32(uint32(l1)>>4)&268435454)))
c=l1&31+n<<2
}else{if 1114111<uint32(l1){c=128
}else{o= *_i32(a,uint32(b)+32)
if o<=l1{p= *_i32(a,uint32(b)+36)
c=p
}else{e= *_i32(a,uint32(b))
q=int32(*_u16(a,uint32(e+int32(uint32(l1)>>10)&4194302)+uint32(_consts[104])))
r=int32(*_u16(a,uint32(e+int32(uint32(l1)>>4)&126+q<<1)))
c=l1&31+r<<2
}
}
}
}
s= *_i32(a,uint32(i+c<<2))
return base.B2i32(s&207==202)
}
func Fn33085(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,w,b,x,g,y,k,h,c,i,l,n,z,A,o,B int32
var p,q,C,D,r,E,F,s,t,u,G,v,j,d,e,H int32
var I int32
_,_=C,H
f=0
w=m.G0
b=w-80
m.G0=b
x=2
*_u16(a,uint32(b)+20)=uint16(x)
*_i32(a,uint32(b)+16)=26254004
*_i32(a,uint32(b)+12)=f
g= -1
y= *_i32(a,uint32(l1)+8)
k=int32(*_i16(a,uint32(l1)+4))
if k<f{goto c
}
h=k>>5
d:if h<=l3{d=f
e=g
goto a
}
c=l3
i=0-l3
l=h
e:n=b+16
z=int32(*_u8(a,uint32(n)+4))
if z&1!=0{goto f
}
g:o=0
B= *_i32(a,uint32(b)+24)
p=int32(*_i16(a,uint32(b)+20))
if p<o{goto h
}
q=p>>5
i:C=Fn35558(m,b+16,o,q,l1,c,i+l)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
r=Fn33082(m,l0,b+16,l2,b+12)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F= *_i32(a,uint32(b)+12)
if 0<F{goto j
}
if r!=0{goto k
}
s=0
t=1
u=c+t
G= *_i32(a,uint32(l1)+8)
v=int32(*_i16(a,uint32(l1)+4))
if v<s{goto l
}
j=v>>5
m:if u<j{c=u
i=i-t
l=j
goto e
}
d=s
e=g
a: *_i32(a,uint32(l4))=d
H=Fn35521(m,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
m.G0=b+80
return e
c:h=y
goto d
f:A=2
*_u16(a,uint32(n)+4)=uint16(A)
goto g
h:q=B
goto i
b:return 0
j:d=0
e=g
goto a
k:d=r
e=c
goto a
l:j=G
goto m
}
func Fn33094(m*base.Module,l0 int32)int32{a:=m.M
var n,o,p,e,q,r,c,b,s,g,h,t,i,u,v,d int32
var f,w,x,y,z,A,B,j,k,C,D,E,F,l,G int32
var H float64
_=u
n=m.G0
o=m.G4
if n-o<65536{goto b
}
p=m.G0
m.G0=p-32
e=Fn34278(m,232)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if e!=0{goto c
}
d:G=m.G0
m.G0=G+32
return e
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:r=m.G0
c=r-16
m.G0=c
b=Fn32062(m,e,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b))=25874028
g=76
h=Fn34402(m,b+g,l0+g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=112
u=Fn34474(m,b+i,l0+i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=0
*_i32(a,uint32(b)+212)=d
*_i32(a,uint32(b)+228)=d
*_i32(a,uint32(b)+224)=25874084
H= *_f64(a,uint32(l0)+216)
*_f64(a,uint32(b)+216)=H
*_i32(a,uint32(c)+12)=d
f= *_i32(a,uint32(l0)+212)
if f==d{goto e
}
y= *_i32(a,uint32(f))
z= *_i32(a,uint32(y)+16)
A=m.T0[z].(func(*base.Module,int32)int32)(m,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j=A
f: *_i32(a,uint32(b)+212)=j
k= *_i32(a,uint32(l0)+228)
if k==0{goto g
}
E=Fn33109(m,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l=E
h: *_i32(a,uint32(b)+228)=l
m.G0=c+16
goto d
e:w=Fn32781(m,h,c+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=w
goto f
g:C=Fn33114(m,h,c+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
l=C
goto h
}
func Fn33250(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var C,r,s,e,j,t,a,c,u,f,k,v,w,l,n,x int32
var y,z,o,p,A,B,g,d,D,h,q,i int32
_=D
C= *(*int32)(unsafe.Add(b,uint32(l0)+4))
r=1
s=C-r
e= *(*int32)(unsafe.Add(b,uint32(l0)))
j= *(*int32)(unsafe.Add(b,uint32(e)+8))
if s<=j+r{i=j
goto a
}
t=4
a=j
c=s
d:u=2
f=base.I32_div_s(a+c,u)
k=f<<(uint(u)%32)
v= *(*int32)(unsafe.Add(b,uint32(e+k)))
if v&128==0{g=f
d=v
goto b
}
w=f+1
if w==c{goto c
}
l=k+(e+t)
n=w
e:x= *(*int32)(unsafe.Add(b,uint32(l)))
if x&128!=0{goto f
}
g=n
d=x
b:D=base.B2i32(uint32(l1)<uint32(d&-256))
if uint32(l1)<uint32(d&-256){goto g
}
h=g
h:if uint32(l1)<uint32(d&-256){goto i
}
q=c
j:if h+1<q{a=h
c=q
goto d
}
i=h
a:return i
c:z=f-1
if z==a{i=a
goto a
}
o=k+(e-t)
p=z
k:A= *(*int32)(unsafe.Add(b,uint32(o)))
if A&128==0{g=p
d=A
goto b
}
B=p-1
if B!=a{o=o-4
p=B
goto k
}
i=a
goto a
f:y=n+1
if y!=c{l=l+4
n=y
goto e
}
goto c
g:h=a
goto h
i:q=g
goto j
}
func Fn33320(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)float64{d:=m.M
var l,n float64
var o,t,p,u,j,e,k,f,g,b,c,h,q,r,i,s int32
var a int32
l= *(*float64)(unsafe.Add(d,uint32(l0)))
if l1!=0{o= *(*int32)(unsafe.Add(d,uint32(l0)+8))
t= *(*int32)(unsafe.Add(d,uint32(o)+68))
p= *(*int32)(unsafe.Add(d,uint32(l0)+12))
u= *(*int32)(unsafe.Add(d,uint32(p)+68))
j= *(*int32)(unsafe.Add(d,uint32(o)+72))
e=0
k= *(*int32)(unsafe.Add(d,uint32(p)+72))
f=base.B2i32(j==e)&base.B2i32(k!=e)
g=base.B2i32(k==e)&base.B2i32(j!=e)
b=k+u
c=j+t
if c<=b{h=l2&3
if base.B2i32(h==1)&g!=0{a=c
}else{if base.B2i32(h==3)&f!=0{a=c
}else{if f&base.B2i32(h==1)!=0{a=b
}else{if g&base.B2i32(h==3)!=0{a=b
}else{q=12
if l2&q==q{r=c
}else{r=b
}
a=r
}
}
}
}
}else{i=l3&3
if g&base.B2i32(i==1)!=0{a=b
}else{if f&base.B2i32(i==3)!=0{a=b
}else{if base.B2i32(i==1)&f!=0{a=c
}else{if base.B2i32(i==3)&g!=0{a=c
}else{if l3&12==4{s=c
}else{s=b
}
a=s
}
}
}
}
}
n=base.F64_add(l,base.F64_convert_i32_s(a))
}else{n=l
}
return n
}
func Fn33400(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,b,g,h,i,j,k,c,d,l,e,n,o,p,q,r int32
var s int32
f=m.G0
b=f-32
m.G0=b
g= *_i32(a,uint32(l4))
if 0<g{goto d
}
if l1!=0{goto a
}
if l2==0{goto a
}
*_i32(a,uint32(l4))=1
*_i32(a,uint32(l3)+8)=2
i= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=i& -2147483648
b:m.G0=b+32
return l3
d: *_i32(a,uint32(l3)+8)=2
h= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=h& -2147483648
goto b
a: *_i32(a,uint32(l3)+8)=1
j= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=j& -2147483648
*_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+28)=l3
*_i32(a,uint32(b)+8)=25881100
k= *_i32(a,uint32(l3)+16)
c= *_i32(a,uint32(l3)+4)
if 0<=c{goto e
}
d=k
f: *_i32(a,uint32(b)+16)=d
l= *_i32(a,uint32(l3)+12)
if c<0{goto g
}
e=l3+12
h: *_i32(a,uint32(b)+12)=e
Fn33401(m,l0,l1,l2,b+8,l4)
a=m.M
n=m.ExcPending
if n!=0{goto i
}
o= *_i32(a,uint32(l4))
if 0<o{goto j
}
q= *_i32(a,uint32(l3)+8)
if q==2{goto k
}
r= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3)+8)=0
s= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=s&-2147483648|r
c:goto b
e:d=32
goto f
g:e=l
goto h
i:return 0
j: *_i32(a,uint32(l3)+8)=2
p= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=p& -2147483648
goto c
k: *_i32(a,uint32(l4))=7
goto c
}
func Fn33443(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,k,g,d,h,l,e,n,b,o,c,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,f int32
_,_,_=q,t,v
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
g=256
d=k-g
m.G0=d
h=l0+12
Fn31679(m,h,d,g,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=0
n= *_i32(a,uint32(l2))
if e<n{f=e
goto b
}
b=Fn34278(m,580)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=25882112
c=b+16
p=2
*_u16(a,uint32(c)+168)=uint16(p)
*_i32(a,uint32(c)+164)=26254004
*_i32(a,uint32(c))=25882132
q=Fn34399(m,b+332)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=2
*_u16(a,uint32(c)+356)=uint16(s)
*_i32(a,uint32(c)+352)=26254004
t=Fn34399(m,b+508)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn34399(m,b+544)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn33446(m,c,h,d,l2,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l2))
if 0<y{goto e
}
C= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=C+1
f=b
b:m.G0=d+256
return f
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d: *_i32(a,uint32(l2))=7
f=e
goto b
e:z= *_i32(a,uint32(b))
A= *_i32(a,uint32(z)+4)
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=e
goto b
}
func Fn33685(m*base.Module,l0 int32)int32{a:=m.M
var w,x,y,o,p,f,g,z,q,h,A,r,B,C,s,D int32
var E,b,t,F,G,c,H,d,i,u,j,k,I,J,K,l int32
var L,N,e,v,O,n,P,Q,R,S int32
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
m.G0=y-32
*_i32(a,uint32(l0))=25886556
o= *_i32(a,uint32(l0)+16)
if 0<o{goto e
}
f:F= *_i32(a,uint32(l0)+8)
Fn34280(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c= *_i32(a,uint32(l0)+20)
if c!=0{goto g
}
h:S=m.G0
m.G0=S+32
return l0
d:base.Wasm_trap_unreachable()
for{}
e:p=0
f=10
g=o
i:z= *_i32(a,uint32(l0)+8)
q=z+f
h= *_i32(a,uint32(q-10))
if h==0{b=g
goto b
}
A=int32(*_u8(a,uint32(q)))
if A==0{goto j
}
B= *_i32(a,uint32(h))
C= *_i32(a,uint32(B)+4)
s=C
k:m.T0[s].(func(*base.Module,int32))(m,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+16)
b=E
b:t=p+1
if t<b{p=t
f=f+12
g=b
goto i
}
goto f
j:r= *_i32(a,uint32(l0)+28)
if r!=0{s=r
goto k
}
b=g
goto b
a:return 0
g:H= *_i32(a,uint32(c)+4)
if 0<H{goto l
}
n=c
m:P= *_i32(a,uint32(n))
Q= *_i32(a,uint32(P)+4)
m.T0[Q].(func(*base.Module,int32))(m,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto h
l:d=c
i=0
n:u= *_i32(a,uint32(l0)+28)
if u!=0{goto o
}
e=d
p:v=i+2
O= *_i32(a,uint32(e)+4)
if v<O{d=e
i=v
goto n
}
n=e
goto m
o:j=i+1
k=0
if j<k{l=k
goto c
}
I= *_i32(a,uint32(d)+4)
if I<=j{l=k
goto c
}
J= *_i32(a,uint32(d)+12)
K= *_i32(a,uint32(J+j<<2))
l=K
c:m.T0[u].(func(*base.Module,int32))(m,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+20)
e=N
goto p
}
func Fn33868(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,q,r,b,s,t,u,g,v,w,x,y,z,h,A,B int32
var C,D,E,F,G,H,i,k,I,e,c,J,d,K,j,L int32
var f,N,l,n,O,P,Q,o int32
_,_,_,_=y,E,G,P
p=m.G0
q=m.G4
if p-q<65536{goto f
}
r=m.G0
b=r-144
m.G0=b
s= *_i32(a,uint32(l3))
if s<=0{goto g
}
o= -1
h:m.G0=b+144
return o
f:base.Wasm_trap_unreachable()
for{}
g:t=2
*_u16(a,uint32(b)+84)=uint16(t)
*_i32(a,uint32(b)+80)=26254004
if l1|l2!=0{goto i
}
j:if l0==0{goto b
}
g=Fn15043(m,l0,25862280,25838992,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g!=0{goto k
}
h=Fn15043(m,l0,25862280,25880016,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if h==0{goto b
}
B= *_i32(a,uint32(h))
C= *_i32(a,uint32(B)+148)
m.T0[C].(func(*base.Module,int32,int32))(m,b+16,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn35529(m,b+80,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn35521(m,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b: *_i32(a,uint32(b)+12)=l1
i=b+80
k=b+12
I= *_i32(a,uint32(i)+8)
e=int32(*_i16(a,uint32(i)+4))
if e<0{goto l
}
c=e>>5
m:J= *_i32(a,uint32(l3))
if J<=0{goto n
}
l=c
o:n=l
p:O= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=O
P=Fn35521(m,b+80)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
o=n
goto h
i:Fn35555(m,b+80,l1,l2)
a=m.M
u=m.ExcPending
if u==0{goto j
}
a:return 0
k:w= *_i32(a,uint32(g))
x= *_i32(a,uint32(w)+272)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,g,b+80)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
l:c=I
goto m
n:if l2<0{goto d
}
if e&1!=0{goto d
}
d= *_i32(a,uint32(k))
if l2==0{goto e
}
if d!=0{goto e
}
d: *_i32(a,uint32(l3))=1
n=c
goto p
e:if c<=0{f=d
goto c
}
if l2<c{f=d
goto c
}
K= *_i32(a,uint32(i)+16)
if e&2!=0{goto q
}
j=K
r:if j==d{f=d
goto c
}
Fn35776(m,d,j,c)
a=m.M
L= *_i32(a,uint32(k))
f=L
c:N=Fn35780(m,f,l2,c,l3)
a=m.M
l=N
goto o
q:j=b+86
goto r
}
func Fn34523(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,z,b,A,p,q,k,B,C,D,E,F,G,H,r,s int32
var I,J,K,t,u,c,L,g,h,N,v,d,O,e,i,P int32
var l,n,w,j,x,Q,R,S,o int32
var y int64
_=R
f=0
z=m.G0
b=z-112
m.G0=b
A= *_i32(a,uint32(l2))
if f<A{o=f
goto b
}
p=int32(*_u16(a,uint32(l1)+4))
if p&17==0{goto f
}
g: *_i32(a,uint32(l2))=1
o=f
b:m.G0=b+112
return o
c:B=2
*_u16(a,uint32(b)+52)=uint16(B)
*_i32(a,uint32(b)+48)=26254004
y=0
*_i64(a,uint32(b)+20)=y
*_i64(a,uint32(b)+28)=y
C=0
*_u8(a,uint32(b)+36)=uint8(C)
D= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+12)=D
*_i32(a,uint32(b)+16)=b+48
E=Fn34544(m,b+12,5,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto h
}
t=f
i:u= *_i32(a,uint32(b)+20)
if u!=0{goto j
}
k:R=Fn35521(m,b+48)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
o=t
goto b
f:if p&2!=0{goto l
}
q= *_i32(a,uint32(l1)+16)
if q!=0{k=q
goto c
}
goto g
l:k=l1+6
goto c
a:return 0
h:G= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(l1)+8)
r=int32(*_i16(a,uint32(l1)+4))
if r<0{goto m
}
s=r>>5
n:I=int32(*_i8(a,uint32(l0)+8))
J=Fn34569(m,G,k,k+s<<1,I,0,b+12,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
t=J
goto i
m:s=H
goto n
j:c= *_i32(a,uint32(b)+16)
L= *_i32(a,uint32(b)+28)
g=(L-u)>>1
if g< -1{goto d
}
h=int32(*_u16(a,uint32(c)+4))
if h&16==0{goto d
}
N= *_i32(a,uint32(c)+12)
v=h&2
if v!=0{goto o
}
d=N
p:if g== -1{goto q
}
if g<d{goto r
}
w=d
s:j=w
t:if j<=1023{goto u
}
*_i32(a,uint32(c)+8)=j
x=h| -32
v:Q=x&65519
*_u16(a,uint32(c)+4)=uint16(Q)
d:goto k
o:d=29
goto p
q:O= *_i32(a,uint32(c)+16)
if v!=0{goto w
}
e=O
x:if d<=0{n=e
goto e
}
i=e
y:P=int32(*_u16(a,uint32(i)))
if P==0{n=i
goto e
}
l=i+2
if uint32(l)<uint32(e+d<<1){i=l
goto y
}
n=l
e:j=(n-e)>>1
goto t
w:e=c+6
goto x
r:w=g
goto s
u:x=h&31|j<<5
goto v
}
func Fn34559(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,b,z,A,p,B,k,f,C,D,q,r,s,l,E,F int32
var G,H,t,c,I,g,h,J,u,d,K,e,i,L,n,o int32
var v,j,w,N int32
var x int64
_=G
y=m.G0
b=y-48
m.G0=b
z= *_i32(a,uint32(l3))
if 0<z{goto f
}
p=int32(*_u16(a,uint32(l1)+4))
if p&17!=0{goto c
}
if l1==l2{goto c
}
B= *_i32(a,uint32(l1)+16)
k=base.I32_extend16_s(p)
if k&2!=0{goto g
}
f=B
h:if f!=0{goto i
}
c: *_i32(a,uint32(l3))=1
Fn35503(m,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+48
return
f:Fn35503(m,l2)
a=m.M
A=m.ExcPending
if A==0{goto b
}
a:return
i:D= *_i32(a,uint32(l1)+8)
q=int32(*_u16(a,uint32(l2)+4))
if q&1!=0{goto j
}
r=q&30
k: *_u16(a,uint32(l2)+4)=uint16(r)
x=0
*_i64(a,uint32(b)+20)=x
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+12)=l0
*_i64(a,uint32(b)+28)=x
s=0
*_u8(a,uint32(b)+36)=uint8(s)
if k<s{goto l
}
l=k>>5
m:E=Fn34544(m,b+12,l,l3)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto n
}
o:t= *_i32(a,uint32(b)+20)
if t==0{goto b
}
c= *_i32(a,uint32(b)+16)
I= *_i32(a,uint32(b)+28)
g=(I-t)>>1
if g< -1{goto d
}
h=int32(*_u16(a,uint32(c)+4))
if h&16==0{goto d
}
J= *_i32(a,uint32(c)+12)
u=h&2
if u!=0{goto p
}
d=J
q:if g== -1{goto r
}
if g<d{goto s
}
v=d
t:j=v
u:if j<=1023{goto v
}
*_i32(a,uint32(c)+8)=j
w=h| -32
w:N=w&65519
*_u16(a,uint32(c)+4)=uint16(N)
d:goto b
g:f=l1+6
goto h
j:r=2
goto k
l:l=D
goto m
n:G=Fn34560(m,l0,f,f+l<<1,b+12,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto o
p:d=29
goto q
r:K= *_i32(a,uint32(c)+16)
if u!=0{goto x
}
e=K
y:if d<=0{o=e
goto e
}
i=e
z:L=int32(*_u16(a,uint32(i)))
if L==0{o=i
goto e
}
n=i+2
if uint32(n)<uint32(e+d<<1){i=n
goto z
}
o=n
e:j=(o-e)>>1
goto u
x:e=c+6
goto y
s:v=g
goto t
v:w=h&31|j<<5
goto w
}
func Fn34570(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,b,C,l,D,E,n,o,c,d,F,G,e,H,p,I int32
var q,r,i,s,t,J,j,u,v,K,w,L,x,N,y,O int32
var f,g,z,P,A,Q,B,R,S,h int32
k=1
if l1==l2{h=k
goto a
}
b=int32(*_u16(a,uint32(l1)))
C=int32(*_u16(a,uint32(l0)+6))
if uint32(b)<uint32(C){h=k
goto a
}
if b&63488!=55296{goto d
}
if b&1024!=0{goto b
}
n=l1+2
if n==l2{goto b
}
o=int32(*_u16(a,uint32(n)))
if o&64512!=56320{goto b
}
c=b<<10+o-56613888
d= *_i32(a,uint32(l0)+32)
F= *_i32(a,uint32(d)+16)
if F<=c{goto e
}
e= *_i32(a,uint32(d))
H=int32(*_u8(a,uint32(d)+22))
if H!=0{goto f
}
p=2040
g:I=int32(*_u16(a,uint32(e+c>>14<<1+p)))
q=int32(*_i16(a,uint32(e+int32(uint32(c)>>8)&62+I<<1)))
r=q&65535
i=int32(uint32(c)>>4)
s=i&31
if 0<=q{goto h
}
j=1
u=2
v=e+r&32767<<(uint(j)%32)+i&24<<(uint(j)%32)+int32(uint32(s)>>(uint(u)%32))&6
K=int32(*_u16(a,uint32(v)))
w=i&7<<(uint(j)%32)
L=int32(*_u16(a,uint32(v+w)+2))
x=K<<(uint(w+u)%32)&196608|L
i:N= *_i32(a,uint32(l0)+32)
f=N
g=x+c&15
c:z=1
P= *_i32(a,uint32(f)+4)
A=int32(*_u16(a,uint32(P+g<<(uint(z)%32))))
Q=int32(*_u16(a,uint32(l0)+18))
if uint32(A)<uint32(Q){h=z
goto a
}
B=A&65535
R=int32(*_u16(a,uint32(l0)+22))
S=int32(*_u16(a,uint32(l0)+26))
h=base.B2i32(uint32(R)<=uint32(B))&base.B2i32(uint32(B)<uint32(S))
a:return h
d:l= *_i32(a,uint32(l0)+32)
D= *_i32(a,uint32(l))
E=int32(*_u16(a,uint32(D+int32(uint32(b)>>5)&2046)))
f=l
g=E+b&63
goto c
b:y= *_i32(a,uint32(l0)+32)
O= *_i32(a,uint32(y)+12)
f=y
g=O-1
goto c
e:G= *_i32(a,uint32(d)+12)
f=d
g=G-2
goto c
f:p=128
goto g
h:t=1
J=int32(*_u16(a,uint32(e+s<<(uint(t)%32)+r<<(uint(t)%32))))
x=J
goto i
}
func Fn34586(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,Z,b,h,C,D,E,F,u,G,i,v,w,n,H,o int32
var p,x,q,y,z,I,e,r,s,t,aa,J,K,L,N,f int32
var O,A,P,Q,ab,R,j,g,S,T,U,V,c,ac,d,ad int32
var ae,af,W,X,Y,ag,k,l,ah,ai int32
_=ah
B=0
Z=m.G0
b=Z-16
m.G0=b
h= -1
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b))=B
C=l0+25942144
*_i32(a,uint32(b)+8)=C
*_i32(a,uint32(b)+4)=C
if l1==B{l=h
goto b
}
D=int32(*_u8(a,uint32(l1)))
if D==0{l=h
goto b
}
E=D
F=l1
u=1
h:G=E
i=F+1
i:v=base.I32_extend8_s(G)
if uint32((v-65)&255)<26{goto j
}
w=v
k:n=w&255
switch n-32{case 0,13:goto g
case 1,2,3,4,5,6,7,8,9,10,11,12:goto l
default:}
if n==95{goto g
}
l:if 4<uint32((w-9)&255){goto m
}
g:H=int32(*_u8(a,uint32(i)))
if H!=0{G=H
i=i+1
goto i
}
T=u
n:if T<2{l=h
goto b
}
U= *_i32(a,uint32(b)+8)
V=1
c=U+V
ac=int32(*_u8(a,uint32(U)))
d=int32(uint32(ac)>>(uint(V)%32))
if d<=80{goto o
}
if uint32(d)<=107{goto p
}
if uint32(d)<=125{goto q
}
W=int32(*_u8(a,uint32(c)+2))
X=int32(*_u8(a,uint32(c)+1))
Y=int32(*_u8(a,uint32(c)))
if d==126{goto r
}
ag=int32(*_u8(a,uint32(c)+3))
k=ag|(X<<16|Y<<24|W<<8)
c:l=k
b:ah=Fn32234(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto s
}
m.G0=b+16
return l
m:if u&1==0{l=h
goto b
}
o= *_i32(a,uint32(b)+8)
if o==0{goto t
}
p=o+1
x=int32(uint32(n)>>23)&256+n
q=int32(*_u8(a,uint32(o)))
y= *_i32(a,uint32(b)+12)
if 0<=y{goto u
}
if 16<=uint32(q){goto v
}
P=q
Q=p
w:ab=Fn34231(m,b,Q,P,x)
a=m.M
g=ab
d:S=int32(*_u8(a,uint32(i)))
if S!=0{E=S
F=i
u=g
goto h
}
T=g
goto n
j:w=v|32
goto k
t:g=0
goto d
a:g=j
goto d
e:R=0
*_i32(a,uint32(b)+8)=R
j=R
goto a
u:if q!=x{goto e
}
*_i32(a,uint32(b)+8)=p
z=1
*_i32(a,uint32(b)+12)=y-z
if y!=0{j=z
goto a
}
I=int32(*_u8(a,uint32(p)))
if uint32(I)<32{j=z
goto a
}
g=I&1^3
goto d
v:e=q
r=o
s=p
x:t=e&255
if uint32(t)<=31{goto y
}
if e&1!=0{goto e
}
if uint32(t)<162{f=s
goto f
}
if uint32(t)<=215{f=r+2
goto f
}
if uint32(t)<=251{f=r+3
goto f
}
N=1
f=s+int32(uint32(e)>>(uint(N)%32))&N+3
f:O=f+1
A=int32(*_u8(a,uint32(f)))
if 16<=uint32(A){e=A
r=f
s=O
goto x
}
P=A
Q=O
goto w
y:aa=int32(*_u8(a,uint32(s)))
if x!=aa{goto e
}
J=r+2
*_i32(a,uint32(b)+8)=J
*_i32(a,uint32(b)+12)=e-17
K=1
if e&255!=16{j=K
goto a
}
L=int32(*_u8(a,uint32(J)))
if uint32(L)<32{j=K
goto a
}
g=L&1^3
goto d
o:k=d-16
goto c
p:ad=int32(*_u8(a,uint32(c)))
k=ad|d<<8-20736
goto c
q:ae=int32(*_u8(a,uint32(c)+1))
af=int32(*_u8(a,uint32(c)))
k=ae|(d<<16|af<<8)-7077888
goto c
r:k=X<<8|Y<<16|W
goto c
s:return 0
}
func Fn34703(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,k,c,l,f,n,o,p,q,r,s,d,t,u int32
var g,e,v,w,b,x int32
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l1))
if 0<k{goto a
}
if 3501<=l2{goto e
}
c= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0))
if l==2{goto f
}
if c!=0{goto g
}
h:g= *_i32(a,uint32(l0)+12)
if g==0{goto a
}
e=Fn34703(m,g,l1,l2+1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(l0)+12)=e
if e==0{goto i
}
w= *_i32(a,uint32(l1))
if 0<w{goto a
}
*_i32(a,uint32(e)+4)=l0
a:b=l0
c:x=m.G0
m.G0=x+32
return b
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l1))=31
b=l0
goto c
f:f=Fn34702(m,c,l1,l2+1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(l1))
if 0<o{goto a
}
p=int32(*_u16(a,uint32(l0)+105))
*_u16(a,uint32(f)+105)=uint16(p)
q=Fn34700(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
Fn33742(m,q)
a=m.M
s=m.ExcPending
if s==0{b=f
goto c
}
b:return 0
g:d=Fn34703(m,c,l1,l2+1)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l0)+8)=d
if d==0{goto j
}
u= *_i32(a,uint32(l1))
if 0<u{goto a
}
*_i32(a,uint32(d)+4)=l0
goto h
j: *_i32(a,uint32(l1))=7
b=l0
goto c
i: *_i32(a,uint32(l1))=7
b=l0
goto c
}
func Fn34821(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,r,s,h,b,t,i,u,v,w,x,y,z,A,B,C int32
var j,D,k,E,l,e,F,f,n,o,G,p,H,I,q,J int32
var K,L,N,O,P,d,Q,R,g int32
_,_=B,Q
c=0
r=m.G0
s=m.G4
if r-s<65536{goto d
}
h=m.G0
b=h+ -64
m.G0=b
t= *_i32(a,uint32(l3))
if 0<t{g=c
goto c
}
i= *_i32(a,uint32(l0)+140)
if i!= -1{goto e
}
f:y=2
*_u16(a,uint32(b)+4)=uint16(y)
*_i32(a,uint32(b))=26254004
z= *_i32(a,uint32(l1))
A= *_i32(a,uint32(z)+20)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l1,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=int32(*_u16(a,uint32(l0)+80))
if j&1!=0{goto g
}
k=int32(*_u16(a,uint32(b)+4))
if k&1!=0{d=c
goto b
}
E= *_i32(a,uint32(l0)+84)
l=base.I32_extend16_s(j)
if l<0{goto h
}
e=l>>5
i:F= *_i32(a,uint32(b)+8)
f=base.I32_extend16_s(k)
if f<0{goto j
}
n=f>>5
k:if e!=n{d=c
goto b
}
o=l0+76
G= *_i32(a,uint32(b)+16)
if f&2!=0{goto l
}
p=G
m:H= *_i32(a,uint32(o)+16)
I=int32(*_u16(a,uint32(o)+4))
if I&2!=0{goto n
}
q=H
o:J=Fn37983(m,q,p,e<<1)
a=m.M
if base.B2i32(J==0)==0{d=c
goto b
}
p:K= *_i32(a,uint32(l0)+72)
L= *_i32(a,uint32(l2))
N= *_i32(a,uint32(L)+56)
O=m.T0[N].(func(*base.Module,int32,int32)int32)(m,l2,K)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=O
b:Q=Fn35521(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
g=d
c:m.G0=b- -64
return g
d:base.Wasm_trap_unreachable()
for{}
e:u= *_i32(a,uint32(l1))
v= *_i32(a,uint32(u)+40)
w=m.T0[v].(func(*base.Module,int32)int32)(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=i{g=c
goto c
}
goto f
a:return 0
g:D=int32(*_u16(a,uint32(b)+4))
if D&1!=0{goto p
}
d=c
goto b
h:e=E
goto i
j:n=F
goto k
l:p=h+ -58
goto m
n:q=l0+82
goto o
}
func Fn35352(m*base.Module,l0 int32)int32{a:=m.M
var e,i,b,j,c,k,l,n,f,o,p,g,q,r,d,s int32
var t,u,v,w,x,y int32
var h int64
e=0
i= *_i32(a,uint32(l0))
if e<i{d=e
goto b
}
b=Fn34278(m,69684)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto e
}
g=0
q= *_i32(a,uint32(l0))
if g<q{d=g
goto b
}
*_i32(a,uint32(l0))=7
return 0
c:s= *_i32(a,uint32(b))
Fn34280(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+12)
Fn34280(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+48)
Fn34280(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn33742(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
b:return d
f: *_i32(a,uint32(b)+16)=16384
*_i32(a,uint32(b)+4)=4096
r= *_i32(a,uint32(l0))
if 0<r{goto c
}
d=b
goto b
a:return 0
e:c=0
*_i32(a,uint32(b)+48)=c
*_i32(a,uint32(b)+44)=c
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=c
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+24)= -1
h=0
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=4294967295
*_i64(a,uint32(b))=h
k= *_i32(a,uint32(l0))
if c<k{goto c
}
l=Fn34278(m,16384)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b))=l
f=Fn34278(m,65536)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+12)=f
if f!=0{goto g
}
d: *_i32(a,uint32(l0))=7
goto c
g:p= *_i32(a,uint32(b))
if p!=0{goto f
}
goto d
goto d
}
func Fn35573(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var y,b,o,z,h,c,p,q,i,r,s,t,d,e,A,u int32
var v,j,k,f,w,l,x,B,n,g int32
y=m.G0
b=y-16
m.G0=b
o=int32(*_u16(a,uint32(l0)+4))
if o&1!=0{g=255
goto a
}
z= *_i32(a,uint32(l0)+8)
h=base.I32_extend16_s(o)
if h<0{goto c
}
c=h>>5
d:if l1<c{goto e
}
p=c
f:q=0
if q<=l1{goto g
}
i=q
h:r=c-i
if l2<r{goto i
}
s=r
j:t=0
if t<=l2{goto k
}
d=t
l:if l3!=0{goto m
}
e=0
n:A= *_i32(a,uint32(l0)+16)
if h&2!=0{goto o
}
u=A
p:v=i<<1+u
if l3!=0{goto q
}
j=0
r:k=l3+j<<1
if v!=k{goto s
}
if e<0{goto t
}
n=e
u:if d==n{goto b
}
g=int32(uint32(d-n)>>24)|1
a:m.G0=b+16
return base.I32_extend8_s(g)
c:c=z
goto d
e:p=l1
goto f
g:i=p
goto h
i:s=l2
goto j
k:d=s
goto l
m:e=l5
goto n
b:g=0
goto a
o:u=l0+6
goto p
q:j=l4
goto r
s:f=0
*_i32(a,uint32(b)+12)=f
w=Fn35747(m,v,d,k,e,65536,f,f,b+12)
a=m.M
if w==f{goto b
}
g=int32(uint32(w)>>24)|1
goto a
t:l=0
v:x=l+2
B=int32(*_u16(a,uint32(k+j<<1+l)))
if B!=0{l=x
goto v
}
n=(x-2)>>1
goto u
}
func Fn35694(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,f,j,l,n,b,e,g,k,o,p,q,r,s,h,t int32
var c,d int32
i=0
if l1&-268435456==1610612736{f=l1&268435455
j= *_i32(a,uint32(l0)+28)
if f<j{l= *_i32(a,uint32(l0)+24)
b=l+f<<1
}else{n= *_i32(a,uint32(l0)+8)
b=n+(f-j)<<1
}
e=int32(*_u16(a,uint32(b)))
if e&64512!=56320{g=0
for{k=g+2
o=int32(*_u16(a,uint32(b+g)))
if o!=0{g=k
continue
}
break
break
}
c=b
d=(k-2)>>1
}else{if uint32(e)<=57326{c=b+2
d=e&1023
}else{if uint32(e)<=57342{p=int32(*_u16(a,uint32(b)+2))
c=b+4
d=p|e<<16+537985024
}else{q=int32(*_u16(a,uint32(b)+4))
r=int32(*_u16(a,uint32(b)+2))
c=b+6
d=q|r<<16
}
}
}
}else{if 268435455<uint32(l1){c=i
d=i
}else{if l1!=0{s= *_i32(a,uint32(l0)+4)
h=s+l1<<2
}else{h=26272368
}
t= *_i32(a,uint32(h))
c=h+4
d=t
}
}
if l2!=0{*_i32(a,uint32(l2))=d
}else{}
return c
}
func Fn35705(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,k,h,l,n,o,p,i,q,r,d,j,s int32
var t,u,v,w,x,c int32
b=0
e= *_i32(a,uint32(l0)+12)
f=e&268435455
if f==b{c=b
goto a
}
g= *_i32(a,uint32(l0)+4)
if uint32(e)<=268435455{goto b
}
if e&-268435456!=1610612736{c=b
goto a
}
i= *_i32(a,uint32(g)+28)
if f<i{goto c
}
r= *_i32(a,uint32(g)+8)
d=r+(f-i)<<1
d:j=int32(*_u16(a,uint32(d)))
if j!=56323{goto e
}
v=int32(*_u16(a,uint32(d)+2))
if v!=8709{c=b
goto a
}
w=int32(*_u16(a,uint32(d)+4))
if w!=8709{c=b
goto a
}
x=int32(*_u16(a,uint32(d)+6))
c=base.B2i32(x==8709)
a:return c
b:k= *_i32(a,uint32(g)+4)
h=k+e<<2
l= *_i32(a,uint32(h))
if l!=3{c=b
goto a
}
n=int32(*_u16(a,uint32(h)+4))
if n!=8709{c=b
goto a
}
o=int32(*_u16(a,uint32(h)+6))
if o!=8709{c=b
goto a
}
p=int32(*_u16(a,uint32(h)+8))
return base.B2i32(p==8709)
c:q= *_i32(a,uint32(g)+24)
d=q+f<<1
goto d
e:if j!=8709{c=b
goto a
}
s=int32(*_u16(a,uint32(d)+2))
if s!=8709{c=b
goto a
}
t=int32(*_u16(a,uint32(d)+4))
if t!=8709{c=b
goto a
}
u=int32(*_u16(a,uint32(d)+6))
return base.B2i32(u==0)
}
func Fn36069(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,e,f,q,d,j,k,g,l,n,r,s,b,t,h,i int32
var u,o,c,v,w int32
if l0!=0{goto c
}
Fn37790(m,9260470,9125207,136,9107771)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:Fn37790(m,9560245,9125207,137,9107771)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
c:p=int32(*_u16(a,uint32(l0)))
if p!=2{goto d
}
e= -1
f=l1+1
if f==0{c=e
goto a
}
q= *_i32(a,uint32(l0)+28)
d= *_i32(a,uint32(l0)+20)
j=4060
if uint32(f)<=uint32(j){goto e
}
k=f
f:g=q-d+k
if uint32(g)<uint32(f){c=e
goto a
}
if g<0{c=e
goto a
}
l= *_i32(a,uint32(l0)+36)
n= *_i32(a,uint32(l0)+32)
r= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(l0)+40)
b=Fn36089(m,d,g,s)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if b==0{c=e
goto a
}
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+28)=b+g
*_i32(a,uint32(l0)+24)=b+(r-d)
if n!=0{goto g
}
h=0
h:if h!=0{goto i
}
j:i=0
u= *_i32(a,uint32(l0)+36)
if u==i{c=i
goto a
}
if l!=0{goto k
}
o=0
l: *_i32(a,uint32(l0)+36)=b+o
c=i
a:return c
e:k=j
goto f
b:return 0
g:h=n-d
goto h
i: *_i32(a,uint32(l0)+32)=b+h
goto j
k:o=l-d
goto l
}
func Fn36271(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,q,r,s,t,u,g,v,w,x,y,b,z,j,A,B int32
var C,D,k,d,l,E,n,F,G,H,I,h,i,o,f,p int32
var J,c,K int32
e=0
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
m.G0=s-32
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+4)
g=m.T0[u].(func(*base.Module,int32)int32)(m,l1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+4)
y=base.I32_rem_u_s(g,x)
b= *_i32(a,uint32(w+y<<2))
if b==0{c=e
goto a
}
z= *_i32(a,uint32(b))
if z!=g{goto d
}
j= *_i32(a,uint32(b)+4)
if j==l1{goto f
}
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A))
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,l1,j)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C!=0{goto d
}
f=b
c:p=1
if l2==0{c=p
goto a
}
J= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l2))=J
c=p
a:K=m.G0
m.G0=K+32
return c
e:base.Wasm_trap_unreachable()
for{}
b:return 0
d:k= *_i32(a,uint32(b)+12)
if k==0{c=e
goto a
}
d=k
l=b+12
g:E= *_i32(a,uint32(d))
if g==E{goto h
}
i=d
i:o= *_i32(a,uint32(i)+12)
if o!=0{d=o
l=i+12
goto g
}
c=e
goto a
f:f=b
goto c
j:if h==0{c=e
goto a
}
f=h
goto c
h:n= *_i32(a,uint32(d)+4)
if l1==n{f=d
goto c
}
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F))
H=m.T0[G].(func(*base.Module,int32,int32)int32)(m,l1,n)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
h= *_i32(a,uint32(l))
if H==0{goto j
}
i=h
goto i
}
func Fn36555(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,h,i,j,k,l,n,o,c,p,q,b,r,s int32
var d,t,u,v,w,x int32
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
m.G0=g-32
if l1!=0{goto e
}
if l0!=0{goto f
}
o=Fn38022(m,20)
a=m.M
c=o
g:if c==0{goto a
}
p=int32(*_u8(a,uint32(c)+16))
q=p|1
*_u8(a,uint32(c)+16)=uint8(q)
b=c
h: *_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+12)=l0
*_i64(a,uint32(b))=0
r=Fn36556(m,b,l2)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
d=int32(*_u8(a,uint32(b)+16))
switch r{case 0,15,21,22,23,24,25,32,42:goto i
default:}
if d&1==0{goto c
}
if l0!=0{goto j
}
Fn38023(m,b)
a=m.M
a:x=m.G0
m.G0=x+32
return
d:base.Wasm_trap_unreachable()
for{}
e:h=int32(*_u8(a,uint32(l1)+16))
i=h&254
*_u8(a,uint32(l1)+16)=uint8(i)
b=l1
goto h
f:j= *_i32(a,uint32(l0)+508)
k= *_i32(a,uint32(l0)+500)
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l0,20,j)
a=m.M
n=m.ExcPending
if n==0{c=l
goto g
}
b:return
c:goto a
i:w=d|2
*_u8(a,uint32(b)+16)=uint8(w)
goto c
j:t= *_i32(a,uint32(l0)+508)
u= *_i32(a,uint32(l0)+496)
m.T0[u].(func(*base.Module,int32,int32,int32))(m,l0,b,t)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
goto a
}
func Fn36783(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,i,b,j,v,k,l,w,x,y,z,n,A,h int32
var d,B,C,e,f,D,E,g,o,F,G,p,H,I,q,r int32
var c,J int32
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
m.G0=u-32
i= *_i32(a,uint32(l1)+36)
b= *_i32(a,uint32(l0)+28)
if b==11{goto b
}
if 4294967293<uint32(b&-9-3){goto b
}
j=11
v= *_i32(a,uint32(l0)+12)
if v!=0{goto g
}
k=j
h:if b==12{goto i
}
l=k
j:c=l
a:J=m.G0
m.G0=J+32
return c
f:base.Wasm_trap_unreachable()
for{}
b:if i==0{goto k
}
if b==1{goto l
}
B= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(l0)+12)
e=B-C
f=Fn38022(m,e+1)
a=m.M
if f==0{goto m
}
if e!=0{goto n
}
o:E=0
*_u8(a,uint32(e+f))=uint8(E)
g=f
c:o=Fn36780(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if o==0{goto p
}
q=o
q:Fn38023(m,g)
a=m.M
r=q
r:c=r
goto a
g:k=10
goto h
i:l=j
goto j
k:w=Fn36780(m,l0)
a=m.M
x=m.ExcPending
if x==0{c=w
goto a
}
d:return 0
l:y=int32(*_u8(a,uint32(l0)+56))
if y!=1{g=0
goto c
}
z= *_i32(a,uint32(l0)+60)
n= *_i32(a,uint32(z))
A=Fn37997(m,n)
a=m.M
h=A+1
d=Fn38022(m,h)
a=m.M
if d==0{goto e
}
if h==0{goto e
}
base.MemoryCopy(m,d,n,h)
e:if d!=0{g=d
goto c
}
c=16
goto a
m:c=16
goto a
n:D= *_i32(a,uint32(l0)+12)
base.MemoryCopy(m,f,D,e)
goto o
p:G= *_i32(a,uint32(l1))
p=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,G,g,b)
a=m.M
H=m.ExcPending
if H!=0{goto d
}
I=int32(*_u8(a,uint32(l0)+36))
if I&4==0{r=p
goto r
}
q=p
goto q
}
func Fn36906(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var f,b,t,i,j,d,g,k,c,h,l,u,v,n,w,o int32
var p int32
var e,q,r,x,s int64
if l2!=0{goto a
}
b:p=0
c:return p
a:f=l0+96
b=l0+352
t= *_i32(a,uint32(b))
i=l0- -64
j=l0+72
d=l1
e=l2
g=t
d:k=f+g
c=256-g
q=base.I64_extend_i32_u(c)
if uint64(e)<=uint64(q){goto e
}
if c!=0{goto f
}
g:v= *_i32(a,uint32(b))
*_i32(a,uint32(b))=v+c
r= *_i64(a,uint32(i))
*_i64(a,uint32(i))=r+128
x= *_i64(a,uint32(j))
*_i64(a,uint32(j))=x+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(r)))
Fn36902(m,l0,f)
a=m.M
n=128
base.MemoryCopy(m,f,l0+224,n)
w= *_i32(a,uint32(b))
o=w-n
*_i32(a,uint32(b))=o
s=e-q
if s!=0{d=d+c
e=s
g=o
goto d
}
goto b
e:h=base.I32_wrap_i64(e)
if h!=0{goto h
}
i:l=l0+352
u= *_i32(a,uint32(l))
*_i32(a,uint32(l))=u+h
p=0
goto c
h:base.MemoryCopy(m,k,d,h)
goto i
f:base.MemoryCopy(m,k,d,c)
goto g
}
func Fn37097(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,h,e,i,f,j,k,c,l,n,o,p,g,q,r int32
var s,t int32
if l0==0{goto b
}
if l1==0{goto b
}
d=int32(*_i8(a,uint32(l0)))
b=d&255
if d<0{goto d
}
*_i32(a,uint32(l1))=1
return b
c:return-1
a: *_i32(a,uint32(l1))=0
goto c
b:if l1==0{goto c
}
goto a
d:h=int32(*_i8(a,uint32(l0)+1))
if-65<h{goto a
}
e=224
if b&e!=e{*_i32(a,uint32(l1))=2
s=int32(*_u8(a,uint32(l0)+1))
t=int32(*_u8(a,uint32(l0)))
return s&63|t&31<<6
}
i=int32(*_i8(a,uint32(l0)+2))
if-65<i{goto a
}
f=240
if b&f!=f{*_i32(a,uint32(l1))=3
p=int32(*_u8(a,uint32(l0)+2))
g=63
q=int32(*_u8(a,uint32(l0)+1))
r=int32(*_u8(a,uint32(l0)))
return p&g|(q&g<<6|r&15<<12)
}
if b&248!=240{goto a
}
j=int32(*_i8(a,uint32(l0)+3))
if-65<j{goto a
}
*_i32(a,uint32(l1))=4
k=int32(*_u8(a,uint32(l0)+3))
c=63
l=int32(*_u8(a,uint32(l0)+1))
n=int32(*_u8(a,uint32(l0)))
o=int32(*_u8(a,uint32(l0)+2))
return k&c|(l&c<<12|n&7<<18|o&c<<6)
}
func Fn37321(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,l,b,n,o,p,d,q,c,r,s,t,u,e int32
var v,w,x,y,z,A int32
var B,C,g,f,h float64
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
if 2<=uint32(l1){goto e
}
if l1==1{goto f
}
g:d=Fn37335(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d==0{goto h
}
B= *_f64(a,uint32(d)+16)
e=d
f=B
c:v= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[v].(func(*base.Module,int32))(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=f
i:x=Fn16173(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn16145(m,l0,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:A=m.G0
m.G0=A+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn16139(m,l0,12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
j:c=Fn37328(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==0{goto k
}
s= *_i32(a,uint32(c))
switch s-1{case 0,14:goto l
default:g=math.Float64frombits(uint64(0x7ff8000000000000))
}
m:t= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[t].(func(*base.Module,int32))(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=b
f=g
goto c
f:b=Fn16150(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+8)
if o!=0{goto n
}
if b!=0{goto j
}
goto g
n:Fn16139(m,l0,11)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
h:h=math.Float64frombits(uint64(0x7ff8000000000000))
goto i
k:e=b
f=math.Float64frombits(uint64(0x7ff8000000000000))
goto c
l:C= *_f64(a,uint32(c)+16)
g=C
goto m
}
func Fn37479(m*base.Module,l0 int32){a:=m.M
var k,l,n,e,f,o,p,q,r,s,b,t,g,c,u,v int32
var w,h,x,y int32
var d,i,j,z int64
_,_=p,z
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
m.G0=n-32
if l0==0{goto c
}
e= *_i32(a,uint32(l0)+48)
if e!=0{goto f
}
g:o= *_i32(a,uint32(l0)+32)
if o!=0{goto h
}
i:r= *_i32(a,uint32(l0)+36)
if r==1{goto j
}
k:b= *_i32(a,uint32(l0)+44)
if b==0{goto a
}
t=int32(*_u8(a,uint32(l0)+40))
if t!=0{goto a
}
d= *_i64(a,uint32(b)+72)
if d==0{goto a
}
g= *_i32(a,uint32(b)+88)
c=g
i=d
l:u= *_i32(a,uint32(c))
if l0!=u{goto m
}
*_i64(a,uint32(b)+72)=d-1
v= *_i32(a,uint32(g+base.I32_wrap_i64(d)<<2-4))
*_i32(a,uint32(c))=v
a:z=Fn37455(m,l0,0,0,5)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
h= *_i32(a,uint32(l0))
if h!=0{goto n
}
d:Fn38023(m,l0)
a=m.M
c:y=m.G0
m.G0=y+32
return
e:base.Wasm_trap_unreachable()
for{}
f:f=e-1
*_i32(a,uint32(l0)+48)=f
if f!=0{goto c
}
goto g
h: *_i32(a,uint32(l0)+32)=1
p=Fn37456(m,l0)
a=m.M
q=m.ExcPending
if q==0{goto i
}
b:return
j:Fn37498(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto k
m:j=i-1
if j!=0{c=c+4
i=j
goto l
}
goto a
n:Fn37479(m,h)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto d
goto d
}
func Fn37771(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,c,d,g,p,q,b,h,e,i,r,f,j int32
var k,l,n,s int64
o=m.G0
c=o-16
m.G0=c
d=Fn14097(m,l0,c+12,28254700,28254704,1)
a=m.M
g= -1
if d==g{goto c
}
p= *(*int32)(unsafe.Add(a,_consts[192]))
q=m.G0
b=q-96
m.G0=b
if 7<uint32(l1){goto d
}
h=Fn37751(m,d,1,p,b+32)
a=m.M
if h!=0{goto e
}
e=0
if l1==e{f=e
goto b
}
i=Fn37746(m,d,b+8)
a=m.M
if i!=0{goto f
}
r=int32(*_u8(a,uint32(b)+48))
if r==3{goto g
}
k=2
h:if 4<=uint32(l1){goto i
}
l=0
j:n=base.I64_extend_i32_u(l1<<5&64)|l
s= *_i64(a,uint32(b)+24)
if n&s==n{f=e
goto b
}
*(*int32)(unsafe.Add(a,_consts[72]))=2
a:f= -1
b:m.G0=b+96
j=f
k:m.G0=c+16
return j
c: *(*int32)(unsafe.Add(a,_consts[72]))=44
j=g
goto k
d: *(*int32)(unsafe.Add(a,_consts[72]))=28
goto a
e: *(*int32)(unsafe.Add(a,_consts[72]))=h
goto a
f: *(*int32)(unsafe.Add(a,_consts[72]))=i
goto a
g:k=16384
goto h
i:l=k
goto j
}
func Fn37819(m*base.Module,l0 int32)int64{a:=m.M
var y,e,b,a2,j,Y,f,k,z,Z,l,aa,A,B,C,ab int32
var ac,ad,D,ae,c,a3,af,h,i,E,F,ag,ah,ai,G,aj int32
var ak,H,I,J,K,a4,al,am,a5,n,o,p,an,a6,ao,ap int32
var a7,aq,d,ar,as,at,a8,q,au,a9,r,L,av,ba,s,N int32
var aw,bb,t,g,O,P,ax,Q,ay,az,aA,R,aB,u,aC,bc int32
var aD,aE,aF,aG,aH,v,bd,aI,aJ,be,aK,S int32
var aL,w,T,aM,aN,U,aO,bf,bg,bh,aP,aQ,aR,bi,aS,aT int64
var aU,aV,V,W,aW,X,x,aX,aY,aZ,a0,bj,bk,bl,bm,bn int64
var bo,a1 int64
_=a8
y=0
e=m.G0
b=e+ -64
m.G0=b
a2=m.G0
j=a2-16
m.G0=j
aL=int64(*_i32(a,uint32(l0)+20))
Y=12
f=j+Y
k= *_i32(a,uint32(l0)+16)
if uint32(Y)<=uint32(k){goto g
}
w=aL
A=k
h:if uint64(w-2)<=136{goto i
}
T=w-100
aM=400
aN=base.I64_div_s(T,aM)
U=T-aN*aM
ae=base.I32_wrap_i64(U)
if U<0{goto j
}
c=ae
k:if c!=0{goto l
}
E=y
F=1
m:if f!=0{G=F
aj=E
ak=y
goto a
}
H=F
I=E
J=y
b:aO=T*31536000+base.I64_extend_i32_s(J+(I*24+(base.I32_wrap_i64(U>>63)+base.I32_wrap_i64(aN))*97)-H)*86400+946771200
n:K= *_i32(a,uint32(A<<2)+uint32(_consts[193]))
a4= *_i32(a,uint32(j)+12)
if a4!=0{goto o
}
al=K
p:if 1<A{goto q
}
am=K
r:a5= *_i32(a,uint32(l0)+12)
bf=int64(*_i32(a,uint32(l0)+8))
bg=int64(*_i32(a,uint32(l0)+4))
bh=int64(*_i32(a,uint32(l0)))
m.G0=j+16
n=e+ -16
o=e+ -12
p=e+ -8
an=e+ -52
if n!=0{goto s
}
t:if o!=0{goto u
}
v:if an!=0{goto w
}
x:if p!=0{goto y
}
z:a6= *_i32(a,uint32(b)+12)
ao= *_i32(a,uint32(b)+52)
ap= *_i32(a,uint32(l0)+32)
a7= *_i32(a,uint32(b)+48)
if ap!=a7{goto A
}
aP=0
B:if 0<=ap{goto C
}
aQ=0
D:aR=bh+(aO+base.I64_extend_i32_s(am)+base.I64_extend_i32_s(a5-1)*86400+bf*3600+bg*60)-(aQ+base.I64_extend_i32_s(ao))
aq=e+ -52
if n!=0{goto E
}
F:if o!=0{goto G
}
H:if aq!=0{goto I
}
J:if p!=0{goto K
}
L:bi=int64(*_i32(a,uint32(b)+52))
aS=aR+bi
d=e+ -48
ar= -1
if uint64(aS-67908586878892801)<18310926899920143615{S=ar
goto c
}
as=3
aT=aS-951868800
aU=86400
aV=base.I64_div_s(aT,aU)
V=aT-aV*aU
W=V>>63+aV
aW=146097
X=base.I64_div_s(W,aW)
x=W-X*aW
at=base.I32_wrap_i64(x)
a8=base.B2i32(x<0)
if x<0{goto M
}
q=at
N:au=36524
a9=base.I32_div_u_s(q,au)
if uint32(q-146096)<uint32(au){goto O
}
r=a9
P:L=r*-36524+q
av=1461
ba=base.I32_div_s(L,av)
if uint32(L-36525)<uint32(av){goto Q
}
s=ba
R:N=s*-1461+L
aw=365
bb=base.I32_div_s(N,aw)
if uint32(N-1460)<uint32(aw){goto S
}
t=bb
T:g=t*-365+N
aX=base.I64_rem_s(W+3,int64(7))
aY=32
if x<0{goto U
}
aZ=X
V:O=0
if t!=0{P=O
goto d
}
if s!=0{P=1
goto d
}
P=base.B2i32(r==0)
d:ax=31
if ax<=g{goto W
}
u=O
aC=g
X:bc=base.B2i32(9<uint32(u))
a0=base.I64_extend_i32_s(r*100+s<<2+t)+aZ*400+base.I64_extend_i32_u(bc)
if uint64(a0-2147483548)<18446744069414584320{S=ar
goto c
}
aD=306
if g<aD{goto Y
}
aE=g-aD
Z: *_i32(a,uint32(d)+28)=aE
aF=base.I32_wrap_i64(aX)
if aX<0{goto aa
}
aG=aF
ab: *_i32(a,uint32(d)+24)=aG
*_i32(a,uint32(d)+12)=aC+1
aH=base.I32_wrap_i64(V)
if V<0{goto ac
}
v=aH
ad:bd=base.I32_div_u_s(v,int32(3600))
*_i32(a,uint32(d)+8)=bd
*_i32(a,uint32(d)+20)=base.I32_wrap_i64(a0)+100
aI=60
aJ=base.I32_div_u_s(v,aI)
be=base.I32_rem_u_s(aJ,aI)
*_i32(a,uint32(d)+4)=be
if 9<uint32(u){goto ae
}
aK=2
af: *_i32(a,uint32(d)+16)=aK+u
*_i32(a,uint32(d))=v-aJ*60
S=0
c:if 0<=S{goto ag
}
*(*int32)(unsafe.Add(a,_consts[72]))=61
a1= -1
ah:m.G0=b- -64
return a1
g:z=12
Z=base.I32_div_s(k,z)
l=k-Z*z
if l<0{goto ai
}
aa=l
aj:w=base.I64_extend_i32_s(Z+l>>31)+aL
A=aa
goto h
ai:aa=l+z
goto aj
i:B=base.I32_wrap_i64(w)
C=(B-68)>>2
if B&3==0{goto ak
}
if f==0{D=C
goto e
}
ac=C
ad=0
al: *_i32(a,uint32(f))=ad
D=ac
e:aO=base.I64_extend_i32_s(B*31536000+D*86400+2087447296)
goto n
ak:ab=C-1
if f==0{D=ab
goto e
}
ac=ab
ad=1
goto al
a: *_i32(a,uint32(f))=G
H=G
I=aj
J=ak
goto b
am:ag=int32(uint32(i)>>2)
ah=0
ai=base.B2i32(i&3==ah)
if f==ah{H=ai
I=h
J=ag
goto b
}
G=ai
aj=h
ak=ag
goto a
j:c=ae+400
goto k
l:if 200<=c{goto an
}
a3=base.B2i32(99<c)
if 99<c{goto ao
}
af=c
ap:h=a3
i=af
f:if i!=0{goto am
}
E=h
F=0
goto m
an:if!(300<=uint32(c)){h=2
i=c-200
goto f
}
h=3
i=c-300
goto f
ao:af=c-100
goto ap
o:al=K+86400
goto p
q:am=al
goto r
s: *_i32(a,uint32(n))=0
goto t
u: *_i32(a,uint32(o))=0
goto v
w: *_i32(a,uint32(an))=0
goto x
y: *_i32(a,uint32(p))=26783640
goto z
A:aP=base.I64_extend_i32_s(a6-ao)
goto B
C:aQ=aP
goto D
E: *_i32(a,uint32(n))=0
goto F
G: *_i32(a,uint32(o))=0
goto H
I: *_i32(a,uint32(aq))=0
goto J
K: *_i32(a,uint32(p))=26783640
goto L
M:q=at+146097
goto N
O:r=as
goto P
Q:s=24
goto R
S:t=as
goto T
U:aZ=(X<<(uint(aY)%64)-4294967296)>>(uint(aY)%64)
goto V
W:Q=O
ay=g
az=ax
aq:aA=Q+1
R=ay-az
aB=int32(*_i8(a,uint32(Q)+uint32(_consts[194])))
if aB<=R{Q=aA
ay=R
az=aB
goto aq
}
u=aA
aC=R
goto X
Y:aE=g+P+59
goto Z
aa:aG=aF+7
goto ab
ac:v=aH+86400
goto ad
ae:aK= -10
goto af
ag:bj= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l0)+40)=bj
bk= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0)+32)=bk
bl= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0)+24)=bl
bm= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+16)=bm
bn= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+8)=bn
bo= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0))=bo
a1=aR
goto ah
}
func Fn37944(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var R,S,T,U,V,W,X,p,b,q,w,x,j,y,z,d int32
var A,r,B,c,Y,e,C,Z,aa,ab,ac,D,ad,ae,af,k int32
var E,l,s,g,F,n,G,H,f,I,t,u,o,ag,ah,ai int32
var v,aj,J,h,K,ak,L,N,O,i,P,Q,al int32
_=ae
R=m.G0
S=m.G4
if R-S<65536{goto d
}
T=m.G0
m.G0=T-32
U= *_i32(a,uint32(l3)+68)
if U<0{goto e
}
V= *_i32(a,uint32(l3)+68)
W=28255056
X= *(*int32)(unsafe.Add(a,_consts[195]))
if X!=W{goto f
}
g:p= *(*int32)(unsafe.Add(a,_consts[196]))
if V&-1073741825==p{l=0
goto b
}
b=l3+68
q= *_i32(a,uint32(b))
if q!=0{goto h
}
w=p
i: *_i32(a,uint32(b))=w
x=1
if q==0{l=x
goto b
}
j= *_i32(a,uint32(b))
y=p|1073741824
if j!=0{goto j
}
z=y
k: *_i32(a,uint32(b))=z
if j==0{l=x
goto b
}
d=j
l:if d&1073741824==0{goto m
}
c=d
n:Y=m.G0
e=Y-16
m.G0=e
C= -100
o:Z= *_i32(a,uint32(b))
if Z!=c{goto a
}
*_i32(a,uint32(e)+12)=0
aa= *_i32(a,uint32(b))
if aa!=c{goto a
}
*_i32(a,uint32(e)+12)=0
ab= *_i32(a,uint32(b))
if ab!=c{goto a
}
*_i32(a,uint32(e)+12)=0
ac= *_i32(a,uint32(b))
if ac!=c{goto a
}
*_i32(a,uint32(e)+12)=0
D=C+4
if D!=0{C=D
goto o
}
ad= *_i32(a,uint32(b))
if ad!=c{goto a
}
p:ae=Fn38010(m,b,c,0)
a=m.M
af= *_i32(a,uint32(b))
if af==c{goto p
}
a:m.G0=e+16
q:k= *_i32(a,uint32(b))
if k!=0{goto r
}
E=y
s: *_i32(a,uint32(b))=E
if k!=0{d=k
goto l
}
l=1
b:s=base.B2i32(l==0)
t:g=l1*l2
F= *_i32(a,uint32(l3)+64)
*_i32(a,uint32(l3)+64)=F-1|F
n= *_i32(a,uint32(l3)+4)
G= *_i32(a,uint32(l3)+8)
if n==G{goto u
}
H=G-n
if uint32(H)<uint32(g){goto v
}
f=g
w:if f!=0{goto x
}
y: *_i32(a,uint32(l3)+4)=f+n
I=l0+f
t=g-f
z:if t!=0{goto A
}
B:if l1!=0{goto C
}
N=0
D:if s==0{goto E
}
F:Q=N
G:al=m.G0
m.G0=al+32
return Q
d:base.Wasm_trap_unreachable()
for{}
e:s=1
goto t
f:Fn37797(m)
a=m.M
goto g
h:w=q
goto i
j:z=j
goto k
m:A=d|1073741824
r= *_i32(a,uint32(b))
if d==r{goto H
}
B=r
I: *_i32(a,uint32(b))=B
if d!=r{goto q
}
c=A
goto n
H:B=A
goto I
r:E=k
goto s
u:I=l0
t=g
goto z
v:f=H
goto w
x:base.MemoryCopy(m,l0,n,f)
goto y
A:u=I
o=t
J:ag=Fn37928(m,l3)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
if ag==0{goto K
}
L:if s==0{goto M
}
N:ak=base.I32_div_u_s(g-o,l1)
Q=ak
goto G
O:L=o-v
if L!=0{u=u+v
o=L
goto J
}
goto B
c:return 0
K:ai= *_i32(a,uint32(l3)+28)
v=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,l3,u,o)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
if v!=0{goto O
}
goto L
M:J=l3+68
P:h= *_i32(a,uint32(J))
if h!=h{goto Q
}
K=0
R: *_i32(a,uint32(J))=K
if h!=h{goto P
}
goto N
Q:K=h
goto R
C:N=l2
goto D
E:O=l3+68
S:i= *_i32(a,uint32(O))
if i!=i{goto T
}
P=0
U: *_i32(a,uint32(O))=P
if i!=i{goto S
}
goto F
T:P=i
goto U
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
