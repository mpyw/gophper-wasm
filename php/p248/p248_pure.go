//go:build !arm64 && !amd64

package p248
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p247"
"math"
"unsafe"
)
func Fn239(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,e,f,n,o,p,g,c,h,q,r,s int32
var t,u,v,w,d,x int32
var y int64
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+24))
l= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=b+28
e=16
*_i32(a,uint32(b)+8)=b+e
if k==8{goto c
}
f=0
d:n=Fn11539(m,j,f,8805101,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!= -1{goto e
}
f:m.G0=b+32
return
c:f=l0+e
goto d
a:return
e:p= *_i32(a,uint32(b)+28)
g= *_i32(a,uint32(p))
c=g-8
h= *_i32(a,uint32(c))
if h==0{goto g
}
y= *_i64(a,uint32(b)+16)
Fn391(m,h,y)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(c))
Fn387(m,t,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(c))
*_i64(a,uint32(v)+48)=0
b:w= *_i32(a,uint32(b)+28)
d= *_i32(a,uint32(w))
x= *_i32(a,uint32(d))
*_i32(a,uint32(d))=x+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=d
goto f
g:q= *_i32(a,uint32(g)+16)
Fn195(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn240(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,p,b,g,q,h,r,c,s,i,t,u,j,k,l,n int32
var v,w,d,x,e,o,y,z,A,B,C,D int32
var E,F int64
f=0
p=m.G0
b=p-16
m.G0=b
g=1
q= *_i32(a,uint32(l0)+28)
if q!=g{goto d
}
c=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==4{goto e
}
i=1
t=Fn11526(m,c,b+8,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto b
}
j=c
k=9
l=i
f:n=0
Fn11503(m,k,l,n,n,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g:m.G0=b+16
return
b:w= *_i32(a,uint32(l0)+16)
d=Fn132(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=d-8
o= *_i32(a,uint32(e))
if o==0{goto h
}
F= *_i64(a,uint32(b)+8)
Fn391(m,o,F)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(e))
Fn387(m,B,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(e))
*_i64(a,uint32(D)+48)=0
c: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=d
goto g
d:h=1
Fn11502(m,h,h)
a=m.M
r=m.ExcPending
if r==0{j=f
k=g
l=f
goto f
}
a:return
e:E= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=E
goto b
h:y= *_i32(a,uint32(d)+16)
Fn195(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
goto c
}
func Fn243(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,b,k,l,n,e,o,p,q,f,g,c,r,s,t int32
var u,v,h,i,w,x,y int32
var z int64
j=m.G0
d=16
b=j-d
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=b+12
if l==8{goto c
}
e=0
d:o=Fn11539(m,k,e,9242667,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(q))
g=f-8
c= *_i32(a,uint32(g))
if c==0{goto e
}
t= *_i32(a,uint32(c)+204)
if t!=0{goto f
}
Fn387(m,c,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(g))
h=v
g:i=b+8
if i!=0{goto h
}
i:z= *_i64(a,uint32(h)+176)
w= *_i32(a,uint32(b)+8)
if w!=0{goto j
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=z
b:m.G0=b+16
return
c:e=l0+d
goto d
a:return
e:r= *_i32(a,uint32(f)+16)
Fn195(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:h=c
goto g
h: *_i32(a,uint32(i))=0
goto i
j:x= *(*int32)(unsafe.Add(a,_consts[2]))
Fn13876(m,x,8668918,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn357(m*base.Module,l0 int32){a:=m.M
var b,k,c,l,d,n,e,o,f,p,g,q,h,r,i,s int32
var j,t,u int32
b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+80)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+84)
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+88)
if e!=0{goto i
}
j:f= *_i32(a,uint32(l0)+92)
if f!=0{goto k
}
l:g= *_i32(a,uint32(l0)+96)
if g!=0{goto m
}
n:h= *_i32(a,uint32(l0)+128)
if h!=0{goto o
}
p:i= *_i32(a,uint32(l0)+136)
if i!=0{goto q
}
r:j= *_i32(a,uint32(l0)+140)
if j!=0{goto s
}
b:Fn11415(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
c:Fn11415(m,b)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(l0))=0
goto d
}
a:return
e:Fn11415(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+80)=0
goto f
g:Fn11415(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
goto h
i:Fn11415(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+88)=0
goto j
k:Fn11415(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+92)=0
goto l
m:Fn11415(m,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+96)=0
goto n
o:Fn11415(m,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+128)=0
goto p
q:Fn11415(m,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+136)=0
goto r
s:Fn361(m,j)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
goto b
}
func Fn401(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,g,h,d,i int32
var c,j,k,l,n,o,p,q int64
b=Fn371(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l1)+96)
if f==0{goto b
}
c:base.MemoryCopy(m,b+72,l1,int32(104))
d:d=0
*_i32(a,uint32(b)+204)=d
*_i32(a,uint32(b)+196)=1
Fn387(m,b,d)
a=m.M
i=m.ExcPending
if i==0{Fn390(m,b)
a=m.M
*_i32(a,uint32(b)+196)=0
return b
}
a:return 0
e:h= *_i32(a,uint32(l1)+68)
base.MemoryFill(m,b+72,int32(0),int32(104))
if h!=0{goto f
}
c=1
g:j= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+72)=c*j
k= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+80)=k*c
l= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+88)=l*c
n= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+96)=n*c
o= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+104)=o*c
p= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+112)=p*c
q= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(b)+120)=q*c
goto d
b:g= *_i32(a,uint32(l1)+100)
if g==0{goto e
}
goto c
f:c= -1
goto g
}
func Fn406(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,r,f,s,b,t,i,j,k,u,l,n,g,o,h,v int32
var w,p,x,c,q,y,z,A,d int32
_=z
e=0
if l0==e{d=e
goto b
}
r=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if r&1!=0{d=e
goto b
}
f=Fn450(m,l0,9137603,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if f==0{d=e
goto b
}
if l1!=0{c=l1
goto c
}
b=Fn458(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b==0{goto e
}
i=0
j=b+20
if j==i{g=i
goto d
}
k=Fn37970(m,j,24051472,157,8,10298)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if k==0{g= -1
goto d
}
l= *_i32(a,uint32(k)+4)
if l==23{goto f
}
n=l
g:g=n
d:o=0
if o<g{goto h
}
h=o
i:v=int32(*_u8(a,uint32(b)+4))
if v&64!=0{c=h
goto c
}
w= *_i32(a,uint32(b))
p=w-1
*_i32(a,uint32(b))=p
if p!=0{c=h
goto c
}
Fn11415(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=h
c:q=Fn15567(m,175,176,f,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if q!=0{d=q
goto b
}
z=Fn11207(m,f,3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=0
b:return d
a:return 0
e:c=0
goto c
f:n=2
goto g
h:h=g
goto i
}
func Fn523(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,c,d,k,l,e,n,o,p,q,f,r int32
_=p
g=m.G0
b=g-32
m.G0=b
*_i32(a,uint32(b)+24)=9844351
*_i32(a,uint32(b)+20)=0
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b)+8)=b+20
i=Fn11538(m,h,9599847,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
c= *_i32(a,uint32(b)+20)
d= *_i32(a,uint32(b)+24)
if d==0{goto c
}
if 0<=c{goto c
}
Fn11511(m,2,8841503,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:m.G0=b+32
return
a:return
c:l= *_i32(a,uint32(b)+28)
e=Fn577(m,l,0,d,c,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e==0{goto d
}
o= *(*int32)(unsafe.Add(a,_consts[4]))
p=Fn11547(m,l1,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f= *_i32(a,uint32(l1))
r=1
*_u8(a,uint32(f-4))=uint8(r)
*_i32(a,uint32(f-8))=e
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn629(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,i,j,B,e,k,C,D,E,f,F,l,n,o,p int32
var q,G,H,r,I,J,K,g,L,N,s,b,t,u,v,w int32
var O,P,x,Q,R,S,c,T,U,y int32
var h,V,W,d int64
z= *_i32(a,uint32(l1)+100)
A= *_i32(a,uint32(l1)+96)
i=l1+128
j=Fn16354(m)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
e=0
k= *_i32(a,uint32(i)+4)
if k==e{f=e
goto d
}
C=Fn19452(m,k)
a=m.M
if C<=j{f=e
goto d
}
D= *_i32(a,uint32(i)+4)
E=Fn19453(m,D,j)
a=m.M
f=E
d:F= *(*int32)(unsafe.Add(a,_consts[5]))
l=Fn18785(m,f+24,F)
a=m.M
if z!=18{b=l0
goto a
}
n= *_i32(a,uint32(l)+116)
if n==0{b=l0
goto a
}
o= *_i32(a,uint32(n)+20)
if o==0{b=l0
goto a
}
p=8785150
q=9056788
G= *_i32(a,uint32(o)+8)
H=Fn37997(m,p)
a=m.M
r=Fn13251(m,G,p,H)
a=m.M
if r==0{goto e
}
I= *_i32(a,uint32(r))
J=Fn37997(m,q)
a=m.M
K=Fn13251(m,I,q,J)
a=m.M
g=K
f:if g==0{b=l0
goto a
}
L=Fn13668(m,g)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
if L!=0{goto g
}
s=l0
h:b=s
a:h=9
t= *_i32(a,uint32(l)+116)
if t==0{d=h
goto b
}
u= *_i32(a,uint32(t)+20)
if u==0{d=h
goto b
}
v=8785150
w=8822202
O= *_i32(a,uint32(u)+8)
P=Fn37997(m,v)
a=m.M
x=Fn13251(m,O,v,P)
a=m.M
if x==0{goto i
}
Q= *_i32(a,uint32(x))
R=Fn37997(m,w)
a=m.M
S=Fn13251(m,Q,w,R)
a=m.M
c=S
j:if c==0{d=h
goto b
}
T=int32(*_u8(a,uint32(c)+8))
if T==4{goto k
}
W=Fn13641(m,c,0)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
d=W
b:if uint64(d)<uint64(base.I64_extend_i32_s(A)){goto l
}
y=b
m:return y
c:return 0
e:g=0
goto f
g:s=1
goto h
i:c=0
goto j
k:V= *_i64(a,uint32(c))
d=V
goto b
l: *_i32(a,uint32(l1)+100)=22
y=0
goto m
}
func Fn653(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,i,j,d,e,f,g,h,c int32
b=l0-6
if 5<uint32(b){goto b
}
i= *_i32(a,uint32(b<<2)+uint32(_consts[6]))
j=int32(*_u16(a,uint32(b<<1)+uint32(_consts[7])))
d=i
e=base.B2i32(l3&j==0)
c:if e!=0{goto d
}
f=0
e:if f==0{goto f
}
*_i32(a,uint32(l1))=d
g=l1+4
if 11<uint32(l0){c=g
goto a
}
h=int32(1)<<(uint(l0)%32)
if h&192==0{goto g
}
*_i32(a,uint32(l1)+4)=196621
return l1+8
b:d= -2145910768
e=1
goto c
d:f=l2&131072
goto e
f: *_i32(a,uint32(l1))=l0-2145910784
return l1+4
a:return c
h: *_i32(a,uint32(l1)+4)=458752
c=l1+8
goto a
g:if h&768!=0{goto h
}
if int32(1)<<(uint(l0)%32)&3072==0{c=g
goto a
}
*_i32(a,uint32(l1)+4)=589824
return l1+8
}
func Fn933(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,j,e,k,l,n,b,c,o,d,f,g,p,q,r int32
var s,t,u,v,w int32
_=u
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
e= *(*int32)(unsafe.Add(a,_consts[8]))
if e!=0{goto e
}
f:if l0==0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[9]))
if n<=0{goto a
}
b=0
c=1
g:o= *(*int32)(unsafe.Add(a,_consts[10]))
d= *_i32(a,uint32(o+b))
f= *_i32(a,uint32(d))
if f!=l0{goto b
}
g= *_i32(a,uint32(d)+8)
p= *_i32(a,uint32(d)+4)
if p!=0{goto h
}
m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
b:if l0==f{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[9]))
if c<s{b=b+4
c=c+1
goto g
}
a:t=Fn14000(m)
a=m.M
u=Fn14081(m,t,l0)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
w=m.G0
m.G0=w+32
return
d:base.Wasm_trap_unreachable()
for{}
e:k= *_i32(a,uint32(e)+8)
Fn922(m,k)
a=m.M
l=m.ExcPending
if l==0{goto f
}
c:return
h:m.T0[g].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
goto b
goto b
}
func Fn1044(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,f,d,g,e,l,n,b,h,i,o int32
var j int64
k=m.G0
c=k-16
m.G0=c
f=l0+27
j=base.I64_extend_i32_u(f)+base.I64_extend_i32_u(l1)
if uint64(j)<4294967296{goto b
}
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=f
i=1
*_i32(a,uint32(c))=i
Fn13872(m,i,9513995,c)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
b:d=base.I32_wrap_i64(j)& -8
g= *(*int32)(unsafe.Add(a,_consts[11]))
if g==0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[12]))
if uint32(256-e)<uint32(d){goto a
}
*(*int32)(unsafe.Add(a,_consts[12]))=d+e
b=g+e
h=2
d: *_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+8)=b+20
m.G0=c+16
return b
a:l=Fn11462(m,d)
a=m.M
n=m.ExcPending
if n==0{b=l
h=1
goto d
}
c:return 0
}
func Fn1391(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,c,n,d,e,f,o,p,q,r,g,s int32
var h int64
i=m.G0
b=i-32
m.G0=b
*_i64(a,uint32(b)+24)=0
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
k=Fn11538(m,j,8784403,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
h= *_i64(a,uint32(b)+24)
if uint64(h-2147483648)<=18446744069414584319{goto c
}
d= *_i32(a,uint32(l0)+16)
e=d-16
f= *_i32(a,uint32(e))
if f==0{goto d
}
r= *_i32(a,uint32(f))
g=Fn1392(m,r,e,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if g!=0{goto e
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
a:return
c:c=0
Fn10898(m,c,2,8577613,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
d:o= *_i32(a,uint32(d)+16)
p= *_i32(a,uint32(o)+4)
*_i32(a,uint32(b))=p
Fn13876(m,0,9202913,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(g)
goto b
}
func Fn1567(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,p,b,f,q,g,r,c,s,h,t,u,i,j,k,l int32
var v,w,x,n,y,z,A int32
var o,B,d int64
e=0
p=m.G0
b=p-16
m.G0=b
f=1
q= *_i32(a,uint32(l0)+28)
if q!=f{goto d
}
c=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==4{goto e
}
h=1
t=Fn11526(m,c,b+8,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto f
}
i=c
j=9
k=h
g:l=0
Fn11503(m,j,k,l,l,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+16
return
c:if 2147483648<=uint64(d){goto h
}
x= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(x-16))
y= *_i32(a,uint32(n)+52)
z= *_i32(a,uint32(y)+4)
m.T0[z].(func(*base.Module,int32,int64,int32))(m,n,d,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
f:B= *_i64(a,uint32(b)+8)
d=B
goto c
d:g=1
Fn11502(m,g,g)
a=m.M
r=m.ExcPending
if r==0{i=e
j=f
k=e
goto g
}
a:return
e:o= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=o
d=o
goto c
h: *_i32(a,uint32(b))=2147483647
Fn11511(m,1,9102204,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn1656(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,d,e,f,t,g,h,i,j,k,l,n,u,o,p int32
var q,v,w,x,y,c,r,z int32
s=m.G0
b=s-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
if 2<=uint32(d){goto d
}
if d==0{goto a
}
h=7
i=int32(*_u8(a,uint32(l0)+56))
if i==h{goto a
}
if i==1{goto a
}
j=9
k=l0+48
l=h
n=1
e:Fn11503(m,j,n,0,l,k)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
c:m.G0=b+16
return
a:o= *_i32(a,uint32(l0)+16)
p=o-16
q= *_i32(a,uint32(p))
if q==0{goto f
}
y= *_i32(a,uint32(q))
c=y
g:r= *_i32(a,uint32(c)+20)
if r!=0{c=r
goto g
}
Fn1735(m,c,l1,p)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
goto c
d:e=1
f=0
Fn11502(m,f,e)
a=m.M
t=m.ExcPending
if t==0{g=0
j=e
k=f
l=g
n=g
goto e
}
b:return
f:v= *_i32(a,uint32(o)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b))=w
Fn13876(m,0,9202913,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto c
goto c
}
func Fn1681(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var d,g,i,j,k,q,l,h,n,r,f,e,s,o,p,t int32
var u,v,b int32
var w,x,c int64
d=0
w= *_i64(a,uint32(l1)+40)
if l3<w{c=l3
b=d
goto a
}
g= *_i32(a,uint32(l1)+32)
if g==0{c=l3
b=d
goto a
}
i= *_i32(a,uint32(l2))
if i==0{c=l3
b=d
goto a
}
j= *_i32(a,uint32(i)+8)
if j==0{c=l3
b=d
goto a
}
k= *_i32(a,uint32(j)+4)
if k==0{c=l3
b=d
goto a
}
q= *_i32(a,uint32(k)+8)
l= *_i32(a,uint32(l1)+28)
if q!=l{c=l3
b=d
goto a
}
if l== -1{c=l3
b=d
goto a
}
h=0
if g==h{f=h
goto b
}
n= *_i32(a,uint32(g))
if n==0{f=h
goto b
}
r= *_i32(a,uint32(n))
f=r
b:if f==0{goto d
}
x= *_i64(a,uint32(l1)+40)
c=l3-x
b=f
a: *_i64(a,uint32(l0)+8)=c
*_i32(a,uint32(l0))=b
return
d:e= *_i32(a,uint32(l1)+32)
if e!=0{goto e
}
f: *_i64(a,uint32(l1)+8)= -1
c=l3
b=d
goto a
e:s= *_i32(a,uint32(e)+16)
o=s-1
*_i32(a,uint32(e)+16)=o
p=e+16
if o==0{goto g
}
u= *_i32(a,uint32(e)+20)
if u&-1008!=0{goto c
}
Fn13207(m,p)
a=m.M
v=m.ExcPending
if v!=0{goto h
}
c: *_i64(a,uint32(l1)+40)=0
*_i32(a,uint32(l1)+32)=0
goto f
g:Fn13596(m,p)
a=m.M
t=m.ExcPending
if t==0{goto c
}
h:return
}
func Fn1741(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,b,d,c,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E int32
_,_,_=l,A,C
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
m.G0=g-32
Fn13600(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=l0-16
d= *_i32(a,uint32(b))
if d==0{goto c
}
c= *_i32(a,uint32(d))
if c==0{goto c
}
i= *_i32(a,uint32(c)+4)
switch i-9{case 0,4:goto e
default:case 3:goto f
}
Fn448(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b: *_i32(a,uint32(b))=0
c:E=m.G0
m.G0=E+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:A=Fn444(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn446(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
f:j=Fn444(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn446(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if j!=0{goto b
}
o= *_i32(a,uint32(c)+8)
p= *(*int32)(unsafe.Add(a,_consts[13]))
m.T0[p].(func(*base.Module,int32))(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c)+52)
s= *(*int32)(unsafe.Add(a,_consts[13]))
m.T0[s].(func(*base.Module,int32))(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(c)+56)
v= *(*int32)(unsafe.Add(a,_consts[13]))
m.T0[v].(func(*base.Module,int32))(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[13]))
m.T0[x].(func(*base.Module,int32))(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn2112(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,f,b,g,h,i,j,k,d,e,l,n,o,p,q,r int32
var s,t,u,v,w int32
var x int64
c=0
f=m.G0
b=f-32
m.G0=b
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+24)=c
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+28
*_i32(a,uint32(b)+20)=b+24
h=Fn11538(m,g,8391203,b+16)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
j= *_i32(a,uint32(l0)+16)
Fn1922(m,j-8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d= *_i32(a,uint32(b)+28)
e=int32(*_u8(a,uint32(d)+8))
switch e-1{case 0:goto c
default:case 3:goto d
}
q= *(*int32)(unsafe.Add(a,_consts[14]))
r= *_i32(a,uint32(e<<2)+uint32(_consts[15]))
*_i32(a,uint32(b))=r
Fn1920(m,q,8754563,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b:m.G0=b+32
return
a:return
d:t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(t-8))
x= *_i64(a,uint32(d))
v= *_i32(a,uint32(b)+24)
Fn1927(m,u,x,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
c:l= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l-8))
o= *_i32(a,uint32(b)+24)
Fn1929(m,n,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn2203(m*base.Module,l0 int32){a:=m.M
var d,b,e,f,g,h,i,c,j,k,l,n int32
d=m.G0
b=d-80
m.G0=b
Fn9005(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+64)=8467835
*_i32(a,uint32(b)+68)=9066992
Fn9007(m,2,b- -64)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+52)=9430440
*_i32(a,uint32(b)+48)=8743701
Fn9007(m,2,b+48)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+36)=9236599
*_i32(a,uint32(b)+32)=8588006
Fn9007(m,2,b+32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn13251(m,28088176,8846784,8)
a=m.M
*_i32(a,uint32(b)+16)=8846751
if i!=0{goto b
}
c=9065878
c: *_i32(a,uint32(b)+20)=c
Fn9007(m,2,b+16)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+4)=8710702
*_i32(a,uint32(b))=8543520
Fn9007(m,2,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn9008(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn11006(m,l0)
a=m.M
n=m.ExcPending
if n==0{m.G0=b+80
return
}
a:return
b:c=9066992
goto c
}
func Fn2209(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,v,w,x,k,c,y,l,z,A,n,B,o,C,p int32
var q,f,D,r,i,g,s,d,e,E,t,F,j int32
var h,G,H,I int64
u=m.G0
b=u-16
m.G0=b
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
w=Fn11538(m,v,8805266,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!= -1{goto f
}
g:m.G0=b+16
return
a:return
f:k=2
h=int64(*_i32(a,uint32(b)+8))
c=Fn2210(m,10430288)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=0
z=int32(*_u8(a,uint32(c)+8))
if z&4!=0{goto h
}
o= *_i32(a,uint32(c)+16)
C= *_i32(a,uint32(c)+12)
p= *_i32(a,uint32(o+(C|base.I32_wrap_i64(h))<<2))
if p== -1{i=l
goto b
}
q=p
i:f=q+o
H= *_i64(a,uint32(f)+16)
if H!=h{goto c
}
D= *_i32(a,uint32(f)+24)
if D!=0{goto c
}
g=f
d:if g==0{j=k
goto e
}
I= *_i64(a,uint32(b)+8)
if I<0{j=k
goto e
}
s= *_i32(a,uint32(g))
d=Fn37997(m,s)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
t=e+20
if d!=0{goto j
}
k: *_i32(a,uint32(l1))=e
F=0
*_u8(a,uint32(d+t))=uint8(F)
j=262
e: *_i32(a,uint32(l1)+8)=j
goto g
b:g=i
goto d
h:G=int64(*_u32(a,uint32(c)+20))
if uint64(h)<uint64(G){goto l
}
m:g=0
goto d
l:A= *_i32(a,uint32(c)+16)
n=A+base.I32_wrap_i64(h)<<4
B=int32(*_u8(a,uint32(n)+8))
if B!=0{i=n
goto b
}
goto m
n:i=l
goto b
c:r= *_i32(a,uint32(f)+12)
if r!= -1{q=r
goto i
}
goto n
j:base.MemoryCopy(m,t,s,d)
goto k
}
func Fn2244(m*base.Module,l0 int32)int32{b:=m.M
var a,g,d,e,h,c,i,f,j int32
a=Fn11470(m,1,240)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a!=0{goto c
}
f=0
d:return f
b:Fn11415(m,a)
b=m.M
j=m.ExcPending
if j==0{return 0
}
a:return 0
c:if a==0{goto e
}
*(*int32)(unsafe.Add(b,uint32(a)+40))=l0
d=0
f:if d== -1{goto g
}
*(*int64)(unsafe.Add(b,uint32(a)+16))=0
*(*int32)(unsafe.Add(b,uint32(a)+24))=0
*(*int32)(unsafe.Add(b,uint32(a)+8))=10
e=Fn11446(m)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=e
if e==0{goto b
}
*(*int32)(unsafe.Add(b,uint32(a)+36))= -1
c=0
*(*int32)(unsafe.Add(b,uint32(a)+44))=c
*(*int32)(unsafe.Add(b,uint32(a)+232))=134217728
i=32768
*(*uint16)(unsafe.Add(b,uint32(a)+212))=uint16(i)
*(*int32)(unsafe.Add(b,uint32(a)+208))=9830450
*(*uint16)(unsafe.Add(b,uint32(a)+60))=uint16(c)
*(*int32)(unsafe.Add(b,uint32(a)+52))=c
*(*int32)(unsafe.Add(b,uint32(a)+48))=8707918
*(*int64)(unsafe.Add(b,uint32(a)))=0
*(*int64)(unsafe.Add(b,uint32(a)+224))=281474984050688
*(*int64)(unsafe.Add(b,uint32(a)+214))=18049582898350080
f=a
goto d
e:d= -1
goto f
g: *(*int32)(unsafe.Add(b,_consts[16]))=28
goto b
}
func Fn2320(m*base.Module,l0 int32)int32{a:=m.M
var e,f,o,g,b,p,h,i,j,q,k,c,r,s,l,t int32
var u,v,w,d,x,y,n,z int32
var A,B int64
e=37
f=Fn37989(m,l0,e)
a=m.M
o=int32(*_u8(a,uint32(f)))
if o==e{goto d
}
g=0
e:if g==0{goto f
}
b=Fn11438(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+16)=13
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
h=0
*_u8(a,uint32(b)+33)=uint8(h)
A= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(b)+20)=A
B= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(b)+25)=B
i= -1
j=Fn691(m,b,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if j==0{d=i
goto b
}
k= *_i32(a,uint32(j))
c=Fn695(m,0,k)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==0{d=i
goto b
}
s=Fn37997(m,l0)
a=m.M
l=0
t= *(*int32)(unsafe.Add(a,_consts[19]))
u=Fn675(m,k,l0,s,l,l,c,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn696(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=base.B2i32(0<u)
b:x=int32(*_u8(a,uint32(b)+4))
if x&64!=0{goto c
}
y= *_i32(a,uint32(b))
n=y-1
*_i32(a,uint32(b))=n
if n!=0{goto c
}
Fn11415(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:return d
d:g=f
goto e
f:return 0
a:return 0
}
func Fn2348(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k int32
var c int64
_=i
d=m.G0
b=d-256
m.G0=b
if l1==0{goto a
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+16)
if f!=0{goto c
}
if l1&256==0{goto a
}
Fn13803(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
a:m.G0=b+256
return 0
c:base.MemoryFill(m,b,int32(0),int32(256))
Fn2343(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if l1&64!=0{goto d
}
e:if l1&16!=0{goto f
}
g:if l1&32!=0{goto h
}
i:i=Fn2344(m,l0,b)
a=m.M
j=m.ExcPending
if j==0{goto a
}
b:return 0
d:h=1
*_u8(a,uint32(b)+38)=uint8(h)
goto e
f:c=72340172838076673
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
goto g
h:base.MemoryFill(m,b+127,int32(1),int32(129))
goto i
}
func Fn2409(m*base.Module,l0 int32)int32{a:=m.M
var c,j,k,d,e,f,g,l,n,o,h,i,b int32
c=0
if l0==c{goto e
}
*_i32(a,uint32(l0)+144)=0
j=Fn2408(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if j==0{b=c
goto a
}
d=l0+148
f:e=int32(*_u8(a,uint32(d)))
if 9<uint32((e-48)&255){goto b
}
f=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((f-48)&255){goto b
}
g=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((g-48)&255){goto b
}
l=int32(*_u8(a,uint32(l0)+151))
if l==32{goto d
}
b:n=Fn2408(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
if n!=0{goto f
}
b=c
a:return b
e:return 0
c:return 0
d: *_i32(a,uint32(l0)+144)=e*100+f*10+g-5328
base.MemoryCopy(m,d,l0+152,int32(4092))
h=1
i= *_i32(a,uint32(l0)+uint32(_consts[20]))
if i==0{b=h
goto a
}
*_i32(a,uint32(l0)+uint32(_consts[20]))=i-4
b=h
goto a
goto d
}
func Fn2550(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,h,i,j,k,l,n,o,b,d,p,q,f int32
var e int64
g=m.G0
c=g-16
m.G0=c
h= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(c)+4)=h
*_i32(a,uint32(c))=c+12
i=Fn11538(m,1,9242667,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!= -1{goto b
}
c:m.G0=c+16
return
a:return
b:k= *_i32(a,uint32(c)+12)
l= *_i32(a,uint32(k))
n= *_i32(a,uint32(l-8))
o=m.G0
b=o-48
m.G0=b
e=0
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
d= -1082130432
*_i32(a,uint32(b)+32)=d
*_i32(a,uint32(b)+24)=d
*_i32(a,uint32(b)+16)=1082130432
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b))=d
p=Fn2582(m,n,b,float32(1),float32(127))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
m.G0=b+48
if p==1{goto d
}
f=2
e: *_i32(a,uint32(l1)+8)=f
goto c
d:f=3
goto e
}
func Fn2634(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,n,g,o,p,q,r,h,s,e,i,t,f,u,j int32
var k,v,w,d,l int32
c=0
if l1<c{d=c
goto a
}
b= *_i32(a,uint32(l0)+32)
n= *_i32(a,uint32(b)+12)
if n==0{d=c
goto a
}
g= *_i32(a,uint32(b)+8)
if l1<=g{goto c
}
o= *_i32(a,uint32(b)+20)
if o==0{d=c
goto a
}
p=Fn2686(m,g,2)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p!=0{d=c
goto a
}
r= *_i32(a,uint32(b))
h=1
s= *_i32(a,uint32(b)+8)
e=s<<(uint(h)%32)
i=Fn11479(m,r,h,e,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if i!=0{goto d
}
f=Fn11474(m,e)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if f==0{goto e
}
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(b)+4)
if k!=0{goto f
}
g:Fn11415(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b))=f
c:w= *_i32(a,uint32(b)+4)
if w<l1{goto h
}
i: *_i32(a,uint32(b)+16)=l1
d=1
a:return d
e:l=0
*_i32(a,uint32(b)+12)=l
return l
b:return 0
d: *_i32(a,uint32(b))=i
*_i32(a,uint32(b)+8)=e
goto c
f:base.MemoryCopy(m,f,j,k)
goto g
h: *_i32(a,uint32(b)+4)=l1
goto i
}
func Fn2671(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,f,g,h,i,b,c,d,j,e,k float64
l= *_f64(a,uint32(l2)+32)
n= *_f64(a,uint32(l2)+40)
f= *_f64(a,uint32(l1)+32)
g= *_f64(a,uint32(l1)+40)
h= *_f64(a,uint32(l1))
i= *_f64(a,uint32(l1)+8)
b= *_f64(a,uint32(l2))
c= *_f64(a,uint32(l2)+16)
d= *_f64(a,uint32(l2)+8)
j= *_f64(a,uint32(l1)+16)
e= *_f64(a,uint32(l2)+24)
k= *_f64(a,uint32(l1)+24)
*_f64(a,uint32(l0)+24)=base.F64_add(base.F64_mul(d,j),base.F64_mul(e,k))
*_f64(a,uint32(l0)+16)=base.F64_add(base.F64_mul(b,j),base.F64_mul(c,k))
*_f64(a,uint32(l0)+8)=base.F64_add(base.F64_mul(h,d),base.F64_mul(i,e))
*_f64(a,uint32(l0))=base.F64_add(base.F64_mul(h,b),base.F64_mul(i,c))
*_f64(a,uint32(l0)+40)=base.F64_add(n,base.F64_add(base.F64_mul(d,f),base.F64_mul(e,g)))
*_f64(a,uint32(l0)+32)=base.F64_add(l,base.F64_add(base.F64_mul(b,f),base.F64_mul(c,g)))
return 1
}
func Fn2725(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,j,k,l,n,o,e,p,q,r,s,t,b,u,v int32
var w,f,d,g,x,y,z,h int32
c=0
i= *_i32(a,uint32(l0)+uint32(_consts[22]))
if l2<i{b=c
}else{j= *_i32(a,uint32(l0)+uint32(_consts[23]))
if j<l2{b=c
}else{k= *_i32(a,uint32(l0)+uint32(_consts[24]))
if l1<k{b=c
}else{l= *_i32(a,uint32(l0)+uint32(_consts[25]))
if l<l1{b=c
}else{n= *_i32(a,uint32(l0)+uint32(_consts[26]))
if n!=0{o= *_i32(a,uint32(l0)+uint32(_consts[27]))
e=2
p= *_i32(a,uint32(o+l2<<(uint(e)%32)))
q= *_i32(a,uint32(p+l1<<(uint(e)%32)))
b=q
}else{r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r+l2<<2))
t=int32(*_u8(a,uint32(s+l1)))
b=t
}
}
}
}
}
u= *_i32(a,uint32(l0)+uint32(_consts[26]))
if u!=0{h=b
}else{v= *_i32(a,uint32(l0)+uint32(_consts[28]))
if b!=v{w= *_i32(a,uint32(l0+b<<2)+uint32(_consts[29]))
f=w<<24
}else{f=2130706432
}
d=l0+b<<2
g=16
x= *_i32(a,uint32(d+g))
y= *_i32(a,uint32(d+1040))
z= *_i32(a,uint32(d+2064))
h=f+x<<(uint(g)%32)+y<<8+z
}
return h
}
func Fn2738(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var c,l,d,e,r,n,f,g,o,h,i,s,p,j,a,k int32
var q int32
if l1!=l3{goto b
}
if l2==l4{Fn2721(m,l0,l1,l2,l5)
b=m.M
return
}
b:if l2<l4{goto c
}
c=l4
d:l=0
if l<c{goto e
}
d=l
f:if l4<l2{goto g
}
e=l4
h:r= *(*int32)(unsafe.Add(b,uint32(l0)+8))
n=r-1
if e<n{goto i
}
f=n
j:if f<d{goto a
}
if l1<l3{goto k
}
g=l3
l:o=0
if o<g{goto m
}
h=o
n:if l3<l1{goto o
}
i=l3
p:s= *(*int32)(unsafe.Add(b,uint32(l0)+4))
p=s-1
if i<p{goto q
}
j=p
r:if j<h{goto a
}
a=d
s:k=h
t:Fn2721(m,l0,k,a,l5)
b=m.M
q=k+1
if j+1!=q{k=q
goto t
}
if a<f{a=a+1
goto s
}
a:return
c:c=l2
goto d
e:d=c
goto f
g:e=l2
goto h
i:f=e
goto j
k:g=l1
goto l
m:h=g
goto n
o:i=l1
goto p
q:j=i
goto r
}
func Fn3063(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,n,e,c,d,o,f,p,q int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
i=Fn11538(m,h,8391991,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto c
}
k= *_i32(a,uint32(b)+12)
l=Fn3064(m,b+8,b+4,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto d
}
e= *_i32(a,uint32(b)+8)
c= *_i32(a,uint32(b)+4)
d=Fn11462(m,(c+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
p=0
*_u8(a,uint32(c+f))=uint8(p)
Fn11415(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(l1)+8)=1
goto b
d: *_i32(a,uint32(l1)+8)=1
goto b
e:base.MemoryCopy(m,f,e,c)
goto f
}
func Fn3079(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var n,f,g,h,i,d,j,e,o,p,q,r,k,l,b,s int32
var c,t,u,v,w,x,y,z int64
n=l1
c=l2
f= *_i32(a,uint32(l0)+4)
g=f+9
h= *_i32(a,uint32(l0)+8)
if uint32(h)<=uint32(g){goto a
}
r= *_i32(a,uint32(l0))
k=r
l=f
b:b=k+l
*_u8(a,uint32(b)+8)=uint8(c)
t=int64(uint64(c)>>8)
*_u8(a,uint32(b)+7)=uint8(t)
u=int64(uint64(c)>>16)
*_u8(a,uint32(b)+6)=uint8(u)
v=int64(uint64(c)>>24)
*_u8(a,uint32(b)+5)=uint8(v)
w=int64(uint64(c)>>32)
*_u8(a,uint32(b)+4)=uint8(w)
x=int64(uint64(c)>>40)
*_u8(a,uint32(b)+3)=uint8(x)
y=int64(uint64(c)>>48)
*_u8(a,uint32(b)+2)=uint8(y)
z=int64(uint64(c)>>56)
*_u8(a,uint32(b)+1)=uint8(z)
*_u8(a,uint32(b))=uint8(n)
s= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=s+9
return 0
a:i=h
c:d=i<<1
if uint32(d)<=uint32(g){i=d
goto c
}
*_i32(a,uint32(l0)+8)=d
j= *_i32(a,uint32(l0))
e=Fn11463(m,j,d)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
*_i32(a,uint32(l0))=e
if e!=0{goto e
}
Fn11415(m,j)
a=m.M
q=m.ExcPending
if q==0{return 1
}
d:return 0
e:p= *_i32(a,uint32(l0)+4)
k=e
l=p
goto b
}
func Fn3312(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,j,b,k,l,n,o,e,p,q,r,f,g,s,h,i int32
var t,c,u,v int32
var w int64
d=0
j=m.G0
b=j-32
m.G0=b
*_i32(a,uint32(b)+12)=d
Fn3096(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+12
if n==8{goto c
}
e=0
d:p=Fn11539(m,l,e,9242667,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(r))
g=f-16
Fn3096(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h= *_i32(a,uint32(f-8))
if h==0{goto e
}
c=Fn3283(m,h,g,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c!=0{goto f
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+32
return
a:return
c:e=l0+16
goto d
e:i=0
Fn13876(m,i,8927173,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:w= *_i64(a,uint32(c))
v= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1)+8)=v
*_i64(a,uint32(l1))=w
goto b
}
func Fn3404(m*base.Module,l0 int32)int32{a:=m.M
var j,k,l,c,n,o,p,b,q,r,d,e,s,t,u,f int32
var v,g,w,x,y,h,z,i,A int32
var B int64
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
c=l-16
m.G0=c
n= *_i32(a,uint32(l0)+16)
o= *(*int32)(unsafe.Add(a,_consts[31]))
p= *_i32(a,uint32(o)+292)
b=m.T0[p].(func(*base.Module,int32)int32)(m,n)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn13604(m,b,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d= *_i32(a,uint32(l0-20))
if d!=0{goto d
}
e:f=4
v= *_i32(a,uint32(l0-f))
*_i32(a,uint32(b-f))=v
g= *_i32(a,uint32(l0-24))
if g!=0{goto f
}
i=0
Fn13876(m,i,8656394,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=c+16
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:e=l0-16
s= *_i32(a,uint32(e))
t=Fn11472(m,d,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b-20))=t
B= *_i64(a,uint32(e))
*_i64(a,uint32(b-16))=B
goto e
f: *_i32(a,uint32(c)+12)=0
w=Fn33843(m,g,c+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b-24))=w
y= *_i32(a,uint32(c)+12)
if y<=0{goto b
}
h=0
Fn13876(m,h,8656361,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn3489(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,e,n,f,o,p,c,q,r,g,h,i,s,j,k int32
var t,d,u,v,w,x,y int32
l=m.G0
b=l-32
m.G0=b
e= *_i32(a,uint32(l0))
Fn3096(m,e-16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(e-8))=l1
f=b+28
o= *_i32(a,uint32(l1))
p= *_i32(a,uint32(o)+52)
c=m.T0[p].(func(*base.Module,int32)int32)(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f!=0{goto b
}
c:i=int32(*_u16(a,uint32(c)+4))
if i&17!=0{goto d
}
if i&2!=0{k=c+6
goto e
}
s= *_i32(a,uint32(c)+16)
j=s
f:k=j
e:t= *_i32(a,uint32(b)+28)
d=Fn3090(m,k,t,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d!=0{goto g
}
h:m.G0=b+32
return
a:return
b:r= *_i32(a,uint32(c)+8)
g=int32(*_i16(a,uint32(c)+4))
if g<0{goto i
}
h=g>>5
j: *_i32(a,uint32(f))=h
goto c
i:h=r
goto j
d:j=0
goto f
g: *_i32(a,uint32(b)+16)=262
*_i32(a,uint32(b)+8)=d
v= *(*int32)(unsafe.Add(a,_consts[32]))
w= *_i32(a,uint32(l0))
Fn11631(m,v,w,9021539,2,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(d))
*_i32(a,uint32(d))=y-1
goto h
}
func Fn3643(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,c,e,j,k,b,l,z,d,A,B,C,n,o,p,q int32
var r,f,D,s,t int32
var E,g,u,h,v,w,x,i int64
y= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l1))=y
E= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l1)+8)=E
g=1
c= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(l0)+4)
if uint32(e)<=uint32(c){i=g
goto a
}
j=e-c
k=j&3
if uint32(c-e)<=4294967292{goto b
}
q=c
v=g
c:r=k
f=q
w=v
d:D=int32(*_i8(a,uint32(f)))
x=w+base.I64_extend_i32_u(base.B2i32(-65<D))
s=1
t=r-s
if t!=0{r=t
f=f+s
w=x
goto d
}
i=x
a: *_i64(a,uint32(l1)+16)=i
return
b:b=c
u=g
l=j& -4
e:z=int32(*_i8(a,uint32(b+3)))
d= -65
A=int32(*_i8(a,uint32(b+2)))
B=int32(*_i8(a,uint32(b+1)))
C=int32(*_i8(a,uint32(b)))
h=base.I64_extend_i32_u(base.B2i32(d<z))+(base.I64_extend_i32_u(base.B2i32(d<A))+(base.I64_extend_i32_u(base.B2i32(d<B))+(u+base.I64_extend_i32_u(base.B2i32(d<C)))))
n=4
o=b+n
p=l-n
if p!=0{b=o
u=h
l=p
goto e
}
if k==0{i=h
goto a
}
q=o
v=h
goto c
}
func Fn3656(m*base.Module,l0 int32)int32{a:=m.M
var k,b,f,l,e,n,o,c,d,p,g,q,h int32
var i,j int64
k=m.G0
b=k-32
m.G0=b
f= *_i32(a,uint32(l0))
if uint32(f)<=11{goto c
}
e=8646096
d:i= *_i64(a,uint32(l0)+8)
if i==0{goto a
}
j= *_i64(a,uint32(l0)+16)
if j==0{goto a
}
*_i64(a,uint32(b+16))=j
*_i64(a,uint32(b)+8)=i
*_i32(a,uint32(b))=e
n=Fn13852(m,0,8442095,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
h=n
e:m.G0=b+32
return h
c:l= *_i32(a,uint32(f<<2)+uint32(_consts[33]))
e=l
goto d
a:c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
g=d+20
if c!=0{goto f
}
g:q=0
*_u8(a,uint32(c+g))=uint8(q)
h=d
goto e
b:return 0
f:base.MemoryCopy(m,g,e,c)
goto g
}
func Fn4304(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,i,j,k,l,n,o,p,q,d,e,r,b,f,g,h int32
var s,t int32
c=Fn4289(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(l0)+60)=c
if c!=0{goto d
}
n=Fn4268(m,l0,l1,2)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n==0{goto e
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d)+8)
if e==0{goto f
}
*_i32(a,uint32(d)+8)=e-1
f:r=int32(*_u8(a,uint32(l1)+44))
if r&2==0{goto a
}
b= *_i32(a,uint32(l1)+40)
switch b-18{case 0,5,14,22,37:goto a
case 1,2,3,4,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,23,24,25,26,27,28,29,30,31,32,33,34,35,36:goto c
default:}
f=b-100
if int32(1)<<(uint(f)%32)&16810081!=0{goto g
}
g=0
h:if g!=0{goto a
}
h=b-168
if 28<uint32(h){goto c
}
if int32(1)<<(uint(h)%32)&272629761!=0{goto a
}
c:Fn4265(m,l0,l1,11)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
a:t=0
*_u8(a,uint32(l0)+41)=uint8(t)
return 1
b:return 0
d:j= *_i32(a,uint32(l0)+60)
if j==0{goto i
}
j:k= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(k)+8)=0
l= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l)+144)=3
return 1
i: *_i32(a,uint32(l0)+60)=16
goto j
e: *_i32(a,uint32(l0)+60)=2
p= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(p)+8)=0
q= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(q)+144)=3
return 1
g:g=base.B2i32(uint32(f)<=24)
goto h
}
func Fn4459(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,g,o,c,p,h,q,r,d,i,e,s,t,u,v int32
var j,w,k,l,f int32
var x int64
n=m.G0
b=n-16
m.G0=b
g= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1))=g
if g&3!=0{goto c
}
c=Fn11465(m,g,4,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h= *_i32(a,uint32(l0)+20)
if h==0{f=c
goto b
}
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+16)
d=r
i=h
e=c
d:s=int32(*_u8(a,uint32(d+8)))
if s!=0{goto e
}
k=e
f:l=i-1
if l!=0{d=d+(32-q<<2&16)
i=l
e=k
goto d
}
f=c
b:m.G0=b+16
return f
c:Fn11511(m,2,8538581,0)
a=m.M
o=m.ExcPending
if o==0{f=0
goto b
}
a:return 0
e:x=Fn13638(m,d,b+15)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(b)+15))
if u!=1{*_u32(a,uint32(e))=uint32(x)
k=e+4
goto f
}
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=0
Fn11511(m,2,8482141,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=j
goto b
}
func Fn4478(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aJ,b,p,aK,q,aL,c,aM,d,U,V,r,f,s,h,W int32
var t,X,Y,k,l,Z,aa,aN,aO,e,ab,ac,u,g,v,i int32
var ad,w,ae,af,n,o,ag,ah,aP,ai,aQ,aR,aj,aS,aT,ak int32
var aU,aV,al,aW,aX,am,aY,aZ,a0,a1,an,ao,ap,aq,a2,a3 int32
var x,y,z,A,a4,a5,ar,B,C,D,as,E,F,a6,a7,at int32
var au,G,H,av,a8,a9,aw,ba,bb,ax,bc,bd,ay,be,bf,az int32
var bg,bh,bi,bj,aA,aB,aC,aD,bk,bl,I,J,K,L,bm,bn int32
var aE,N,O,P,aF,Q,R,bo,bp,aG,aH,S,T,j,aI int32
if l1!=0{goto q
}
r:p= *(*int32)(unsafe.Add(a,_consts[34]))
if p!=0{goto s
}
t:q= *(*int32)(unsafe.Add(a,_consts[35]))
if q!=0{goto u
}
v:c=9370927
h:aM=0
*(*uint8)(unsafe.Add(a,_consts[36]))=uint8(aM)
d=Fn37997(m,c)
a=m.M
if d!=4{goto i
}
U=8547355
V=int32(*_u8(a,uint32(c)))
if V==0{goto w
}
r=c+1
f=U
s=3
h=V
x:W=int32(*_u8(a,uint32(f)))
if h!=W{k=f
l=h
goto d
}
if W==0{k=f
l=h
goto d
}
if s==0{k=f
l=h
goto d
}
t=1
X=f+t
Y=int32(*_u8(a,uint32(r)))
if Y!=0{r=r+t
f=X
s=s-t
h=Y
goto x
}
k=X
l=0
d:Z=k
aa=l
y:aN=int32(*_u8(a,uint32(Z)))
if aa-aN!=0{goto i
}
j=23254548
e: *(*int32)(unsafe.Add(a,_consts[37]))=j
*(*int32)(unsafe.Add(a,_consts[38]))=j
aI=0
z:return aI
i:av=d-2
if 21<uint32(av){goto a
}
switch av{case 0:az=d
goto A
case 1,2:ay=d
goto B
case 3:ax=d
goto C
case 4:aw=d
goto D
default:}
a8=int32(*_u8(a,uint32(c)+6))
a9=int32(*_u8(a,uint32(a8)+uint32(_consts[39])))
aw=d+a9
D:ba=int32(*_u8(a,uint32(c)+5))
bb=int32(*_u8(a,uint32(ba)+uint32(_consts[39])))
ax=aw+bb
C:bc=int32(*_u8(a,uint32(c)+4))
bd=int32(*_u8(a,uint32(bc)+uint32(_consts[39])))
ay=ax+bd
B:be=int32(*_u8(a,uint32(c)+2))
bf=int32(*_u8(a,uint32(be)+uint32(_consts[39])))
az=ay+bf
A:bg=int32(*_u8(a,uint32(c+d-1)))
bh=int32(*_u8(a,uint32(bg)+uint32(_consts[39])))
bi=int32(*_u8(a,uint32(c)))
bj=int32(*_u8(a,uint32(bi)+uint32(_consts[39])))
aA=bh+(az+bj)
if 108<uint32(aA){goto a
}
aB=int32(*_i8(a,uint32(aA)+uint32(_consts[40])))
if aB<0{goto a
}
aC= *_i32(a,uint32(aB<<2)+uint32(_consts[41]))
aD= *_i32(a,uint32(aC)+4)
bk=Fn37997(m,aD)
a=m.M
if bk!=d{goto a
}
bl=Fn37998(m,aD,c,d)
a=m.M
if bl==0{S=aC
goto j
}
a:I= *(*int32)(unsafe.Add(a,_consts[41]))
if I!=0{goto E
}
F:S=0
j:T=S
G:if T==0{aI=0
goto z
}
j=T
goto e
H:aO=1
*(*uint8)(unsafe.Add(a,_consts[36]))=uint8(aO)
e=l1+20
if b!=4{goto k
}
ab=8547355
ac=int32(*_u8(a,uint32(e)))
if ac==0{goto I
}
u=l1+21
g=ab
v=3
i=ac
J:ad=int32(*_u8(a,uint32(g)))
if i!=ad{n=g
o=i
goto f
}
if ad==0{n=g
o=i
goto f
}
if v==0{n=g
o=i
goto f
}
w=1
ae=g+w
af=int32(*_u8(a,uint32(u)))
if af!=0{u=u+w
g=ae
v=v-w
i=af
goto J
}
n=ae
o=0
f:ag=n
ah=o
K:aP=int32(*_u8(a,uint32(ag)))
if ah-aP!=0{goto k
}
j=23254548
goto e
q:Fn10898(m,8846738,8192,9041376,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto L
}
b= *_i32(a,uint32(l1)+16)
if b!=0{goto H
}
goto r
L:return 0
s:aK=int32(*_u8(a,uint32(p)))
if aK!=0{c=p
goto h
}
goto t
u:aL=int32(*_u8(a,uint32(q)))
if aL!=0{c=q
goto h
}
goto v
w:Z=U
aa=0
goto y
k:ai=b-2
if 21<uint32(ai){goto b
}
switch ai{case 0:am=b
goto M
case 1,2:al=b
goto N
case 3:ak=b
goto O
case 4:aj=b
goto P
default:}
aQ=int32(*_u8(a,uint32(e)+6))
aR=int32(*_u8(a,uint32(aQ)+uint32(_consts[39])))
aj=b+aR
P:aS=int32(*_u8(a,uint32(e)+5))
aT=int32(*_u8(a,uint32(aS)+uint32(_consts[39])))
ak=aj+aT
O:aU=int32(*_u8(a,uint32(e)+4))
aV=int32(*_u8(a,uint32(aU)+uint32(_consts[39])))
al=ak+aV
N:aW=int32(*_u8(a,uint32(e)+2))
aX=int32(*_u8(a,uint32(aW)+uint32(_consts[39])))
am=al+aX
M:aY=int32(*_u8(a,uint32(e+b-1)))
aZ=int32(*_u8(a,uint32(aY)+uint32(_consts[39])))
a0=int32(*_u8(a,uint32(e)))
a1=int32(*_u8(a,uint32(a0)+uint32(_consts[39])))
an=aZ+(am+a1)
if 108<uint32(an){goto b
}
ao=int32(*_i8(a,uint32(an)+uint32(_consts[40])))
if ao<0{goto b
}
ap= *_i32(a,uint32(ao<<2)+uint32(_consts[41]))
aq= *_i32(a,uint32(ap)+4)
a2=Fn37997(m,aq)
a=m.M
if a2!=b{goto b
}
a3=Fn37998(m,aq,e,b)
a=m.M
if a3==0{G=ap
goto l
}
b:x= *(*int32)(unsafe.Add(a,_consts[41]))
if x!=0{goto Q
}
R:G=0
l:H=G
S:if H!=0{j=H
goto e
}
return-1
I:ag=ab
ah=0
goto K
Q:y=x
z=27819700
T:A= *_i32(a,uint32(y)+8)
if A==0{goto m
}
a4=Fn37997(m,A)
a=m.M
if a4!=b{goto m
}
a5=Fn37998(m,A,e,b)
a=m.M
if a5==0{G=y
goto l
}
m:ar= *_i32(a,uint32(z))
if ar!=0{y=ar
z=z+4
goto T
}
B=27819696
C=x
U:D= *_i32(a,uint32(C)+12)
if D==0{goto g
}
as= *_i32(a,uint32(D))
if as==0{goto g
}
E=as
F=D+4
V:a6=Fn37997(m,E)
a=m.M
if a6!=b{goto n
}
a7=Fn37998(m,e,E,b)
a=m.M
if a7!=0{goto n
}
H=C
goto S
g:au= *_i32(a,uint32(B)+4)
if au!=0{B=B+4
C=au
goto U
}
goto R
n:at= *_i32(a,uint32(F))
if at!=0{E=at
F=F+4
goto V
}
goto g
E:J=I
K=27819700
W:L= *_i32(a,uint32(J)+8)
if L==0{goto o
}
bm=Fn37997(m,L)
a=m.M
if bm!=d{goto o
}
bn=Fn37998(m,L,c,d)
a=m.M
if bn==0{S=J
goto j
}
o:aE= *_i32(a,uint32(K))
if aE!=0{J=aE
K=K+4
goto W
}
N=27819696
O=I
X:P= *_i32(a,uint32(O)+12)
if P==0{goto c
}
aF= *_i32(a,uint32(P))
if aF==0{goto c
}
Q=aF
R=P+4
Y:bo=Fn37997(m,Q)
a=m.M
if bo!=d{goto p
}
bp=Fn37998(m,c,Q,d)
a=m.M
if bp!=0{goto p
}
T=O
goto G
c:aH= *_i32(a,uint32(N)+4)
if aH!=0{N=N+4
O=aH
goto X
}
goto F
p:aG= *_i32(a,uint32(R))
if aG!=0{Q=aG
R=R+4
goto Y
}
goto c
goto c
}
func Fn4696(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var o,p,c,f,q,j,r,k,l,v,s,d,t,g,e,a int32
var h,u,i,n int32
o=0
p=base.B2i32(l3!=o)
c= *(*int32)(unsafe.Add(b,uint32(l0)))
f= *(*int32)(unsafe.Add(b,uint32(l1)))
q=f& -4
j=c+q
if q==o{goto c
}
if l3==0{e=c
a=l2
h=p
goto a
}
r=l2+l3<<2
k=c
l=l2
d:v= *(*int32)(unsafe.Add(b,uint32(k)))
*(*int32)(unsafe.Add(b,uint32(l)))=v
s=4
d=l+s
t=base.B2i32(uint32(d)<uint32(r))
g=k+s
if uint32(j)<=uint32(g){e=g
a=d
h=t
goto a
}
if uint32(d)<uint32(r){k=g
l=d
goto d
}
e=g
a=d
h=t
a:if e!=j{i=e
n=a
goto b
}
u=0
if h&base.B2i32(f&3!=u)==u{goto e
}
*(*int32)(unsafe.Add(b,uint32(a)))= -1
i=c+f
n=a+4
b: *(*int32)(unsafe.Add(b,uint32(l0)))=i
*(*int32)(unsafe.Add(b,uint32(l1)))=c+f-i
return(n-l2)>>2
c:e=c
a=l2
h=p
goto a
e:i=j
n=a
goto b
}
func Fn4781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,b,c,d,j,e,k,l,n,f,o,p,q,g,h,r int32
var s,t,u int32
i=m.G0
b=i-48
m.G0=b
c= *_i32(a,uint32(l5))
d= *_i32(a,uint32(c))
j= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+24)=e
*_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+16)=d
if e&65280!=0{goto c
}
d:l=Fn13254(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=l
f=b+32
Fn4786(m,l1,l2,l3,l4,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l5)+44)=2
*_i32(a,uint32(l5)+36)=b+16
*_i32(a,uint32(l5)+32)=b
p=Fn12021(m,l5+8,l5+56)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=base.B2i32(p!= -1)
if g==0{goto e
}
b:Fn13803(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn13803(m,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn13803(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
m.G0=b+48
return g
c:k= *_i32(a,uint32(d))
*_i32(a,uint32(d))=k+1
goto d
a:return 0
e:h=0
Fn10898(m,h,2,8811808,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn4839(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,d,e,q,f,h,r,s,b,c,i,j,t,k,l,n int32
var u,v,o int32
var w,x,g int64
p= *_i32(a,uint32(l0))
d= *_i32(a,uint32(p)+24)
*_i32(a,uint32(l1))=d
if d==0{goto b
}
e=Fn11470(m,d,4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f= *_i32(a,uint32(l0))
h= *_i32(a,uint32(f)+20)
if h!=0{goto c
}
d:return e
b:return 0
a:return 0
e:n=0
Fn10898(m,n,2,8556297,n)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn11415(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
o=0
*_i32(a,uint32(l1))=o
return o
c:r= *_i32(a,uint32(f)+8)
s= *_i32(a,uint32(f)+16)
b=s
c=0
i=h
f:j=int32(*_u8(a,uint32(b+8)))
if j!=4{goto g
}
x= *_i64(a,uint32(b))
g=x
h:if g<0{goto e
}
*_u32(a,uint32(e+c<<2))=uint32(g)
k=c+1
i:l=i-1
if l!=0{b=b+(32-r<<2&16)
c=k
i=l
goto f
}
goto d
g:if j==0{k=c
goto i
}
w=Fn13641(m,b,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=w
goto h
}
func Fn4846(m*base.Module,l0 int32){a:=m.M
var d,c int32
var e,b int64
d=257
*_u16(a,uint32(l0)+40)=uint16(d)
*_i64(a,uint32(l0)+32)=30
*_i64(a,uint32(l0)+24)=200
e=150
*_i64(a,uint32(l0)+16)=e
*_i64(a,uint32(l0)+8)=e
c=0
*_u8(a,uint32(l0))=uint8(c)
b=0
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+44)=12884901888
*_i64(a,uint32(l0)+152)=8589934594
*_i64(a,uint32(l0)+96)=b
*_u8(a,uint32(l0)+92)=uint8(c)
*_i32(a,uint32(l0)+88)=c
*_i64(a,uint32(l0)+80)=1000
*_u16(a,uint32(l0)+72)=uint16(d)
*_i64(a,uint32(l0)+56)=1
*_i64(a,uint32(l0)+104)=b
*_i64(a,uint32(l0)+112)=2000
*_i64(a,uint32(l0)+136)=6
*_i64(a,uint32(l0)+120)=4608533498688228557
*_i64(a,uint32(l0)+128)=2
*_i64(a,uint32(l0)+144)=b
*_u16(a,uint32(l0)+168)=uint16(c)
*_u8(a,uint32(l0)+160)=uint8(c)
*_i64(a,uint32(l0)+176)=b
*_i64(a,uint32(l0)+184)=b
return
}
func Fn4910(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,p,q,j,c,k,l,b,r,n,s,d,e,f int32
var t,o,g int64
h= -1
if l2!=0{goto b
}
i=1
c:if i==0{f=h
goto a
}
p= *_i32(a,uint32(l0)+4)
if uint32(p)<uint32(l1+l2){f=h
goto a
}
t= *_i64(a,uint32(l0)+16)
if t==0{goto d
}
j= *_i32(a,uint32(l0)+uint32(_consts[42]))
if j!=0{goto e
}
l=0
f:b=Fn11454(m,16400)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
n=0
*_i32(a,uint32(b)+8)=n
*_i64(a,uint32(b))=0
s= *_i32(a,uint32(l0)+uint32(_consts[43]))
if s==n{goto h
}
*_i32(a,uint32(l)+8)=b
i: *_i32(a,uint32(l0)+uint32(_consts[42]))=b
d=b
g=0
j: *_i64(a,uint32(d))=g+1
e=d+base.I32_wrap_i64(g)<<4+16
k: *_i32(a,uint32(l3))=e
*_i32(a,uint32(e)+8)=1
f=0
a:return f
b:i=l1
goto c
d:q= *_i32(a,uint32(l0))
e=q
goto k
e:c=j
l:o= *_i64(a,uint32(c))
if o!=1024{d=c
g=o
goto j
}
k= *_i32(a,uint32(c)+8)
if k!=0{c=k
goto l
}
l=c
goto f
g:return 0
h: *_i32(a,uint32(l0)+uint32(_consts[43]))=b
goto i
}
func Fn5068(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,c,d,e,f,n,o,p,q,g,h,r,i,j,s,t int32
var u,k,v,w,x,b int32
var y int64
l=m.G0
c=l-32
m.G0=c
d= *_i32(a,uint32(l0))
if d!=0{goto c
}
d:f= -1
if l2!=0{b=f
goto a
}
n= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(n)+4)
*_i32(a,uint32(c))=o
Fn13876(m,0,9048228,c)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
b=f
a:m.G0=c+32
return b
e:q= *_i32(a,uint32(d)+8)
if uint32(q)<=1{goto f
}
i= *_i32(a,uint32(e))
if i==0{goto g
}
k= *_i32(a,uint32(i))
v= *_i32(a,uint32(k)+864)
w= *_i32(a,uint32(v)+88)
y=m.T0[w].(func(*base.Module,int32)int64)(m,k)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=y
b=0
goto a
c:e= *_i32(a,uint32(d))
if e!=0{goto e
}
goto d
b:return 0
f:g= -1
if l2!=0{b=g
goto a
}
h=0
Fn13876(m,h,8505515,h)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=g
goto a
g:j= -1
if l2!=0{b=j
goto a
}
s= *_i32(a,uint32(l0)+24)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(c)+16)=t
Fn13876(m,0,9022407,c+16)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=j
goto a
}
func Fn5071(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,c,d,e,f,n,o,p,q,g,h,r,i,j,s,t int32
var u,k,v,w,x,b int32
var y int64
l=m.G0
c=l-32
m.G0=c
d= *_i32(a,uint32(l0))
if d!=0{goto c
}
d:f= -1
if l2!=0{b=f
goto a
}
n= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(n)+4)
*_i32(a,uint32(c))=o
Fn13876(m,0,9048228,c)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
b=f
a:m.G0=c+32
return b
e:q= *_i32(a,uint32(d)+8)
if uint32(q)<=1{goto f
}
i= *_i32(a,uint32(e))
if i==0{goto g
}
k= *_i32(a,uint32(i))
v= *_i32(a,uint32(k)+864)
w= *_i32(a,uint32(v)+80)
y=m.T0[w].(func(*base.Module,int32)int64)(m,k)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=y
b=0
goto a
c:e= *_i32(a,uint32(d))
if e!=0{goto e
}
goto d
b:return 0
f:g= -1
if l2!=0{b=g
goto a
}
h=0
Fn13876(m,h,8505515,h)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b=g
goto a
g:j= -1
if l2!=0{b=j
goto a
}
s= *_i32(a,uint32(l0)+24)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(c)+16)=t
Fn13876(m,0,9022407,c+16)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
b=j
goto a
}
func Fn5079(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,b,d,f,l,n,o,p,g,h,q,r,i,s,t,u int32
var j,v,w,c int32
var e int64
k=m.G0
b=k-32
m.G0=b
d= *_i32(a,uint32(l0))
if d==0{goto c
}
p= *_i32(a,uint32(d)+8)
if uint32(p)<=1{goto d
}
r= *_i32(a,uint32(d))
i= *_i32(a,uint32(r))
s= *_i32(a,uint32(i)+4)
t= *_i32(a,uint32(s)+84)
e=m.T0[t].(func(*base.Module,int32)int64)(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if uint64(e)<=9223372036854775806{goto e
}
*_i64(a,uint32(b)+16)=e
j=0
v=Fn13852(m,j,8442292,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=v
c=j
a:m.G0=b+32
return c
c:f= -1
if l2!=0{c=f
goto a
}
l= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=n
Fn13876(m,0,9048228,b)
a=m.M
o=m.ExcPending
if o==0{c=f
goto a
}
b:return 0
d:g= -1
if l2!=0{c=g
goto a
}
h=0
Fn13876(m,h,8505515,h)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=g
goto a
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
c=0
goto a
}
func Fn5080(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,b,d,f,l,n,o,p,g,h,q,r,i,s,t,u int32
var j,v,w,c int32
var e int64
k=m.G0
b=k-32
m.G0=b
d= *_i32(a,uint32(l0))
if d==0{goto c
}
p= *_i32(a,uint32(d)+8)
if uint32(p)<=1{goto d
}
r= *_i32(a,uint32(d))
i= *_i32(a,uint32(r))
s= *_i32(a,uint32(i)+4)
t= *_i32(a,uint32(s)+92)
e=m.T0[t].(func(*base.Module,int32)int64)(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if uint64(e)<=9223372036854775806{goto e
}
*_i64(a,uint32(b)+16)=e
j=0
v=Fn13852(m,j,8442292,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=v
c=j
a:m.G0=b+32
return c
c:f= -1
if l2!=0{c=f
goto a
}
l= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=n
Fn13876(m,0,9048228,b)
a=m.M
o=m.ExcPending
if o==0{c=f
goto a
}
b:return 0
d:g= -1
if l2!=0{c=g
goto a
}
h=0
Fn13876(m,h,8505515,h)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=g
goto a
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
c=0
goto a
}
func Fn5166(m*base.Module,l0 int32){a:=m.M
var n,o,p,q,r,d,b,A,B,e,c,f,g,C,h,i int32
var j,s,t,u,k,v,l,w,D,x,y,z int32
n= *_i32(a,uint32(l0)+304)
if n==0{goto a
}
o= *_i32(a,uint32(l0)+68)
if o==0{goto a
}
p= *_i32(a,uint32(l0)+312)
q=p+n<<4
r= *_i32(a,uint32(l0)+72)
d=p
b=r
d:A=int32(*_u8(a,uint32(b)+24))
if A==145{goto e
}
y=d
f:z=b+28
if uint32(z)<uint32(r+o*28){d=y
b=z
goto d
}
a:return
e:B= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(B)+16)
c=d
g:f= *_i32(a,uint32(c+4))
if f==e{goto b
}
g= *_i32(a,uint32(f)+16)
C= *_i32(a,uint32(e)+16)
if g==C{goto h
}
i:w=c+16
if uint32(w)<uint32(q){c=w
goto g
}
goto a
j:D= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c+12))=D
x=c+16
if uint32(q)<=uint32(x){goto a
}
y=x
goto f
b:goto j
h:h=0
if g==h{l=h
goto c
}
i=f+20
j=e+20
s=g
k:t=int32(*_u8(a,uint32(i)))
u=int32(*_u8(a,uint32(j)))
if t==u{goto l
}
l=t-u
c:if l==0{goto b
}
goto i
l:k=1
v=s-k
if v!=0{i=i+k
j=j+k
s=v
goto k
}
l=h
goto c
}
func Fn5195(m*base.Module,l0 int32){a:=m.M
var t,u,f,v,g,h,w,x,y,z,A,c,i,B,d,j int32
var k,l,C,n,o,D,p,E,e,q,F,G,H,r,I,b int32
var J,K,s,L int32
t=int32(*_u8(a,uint32(l0)))
if t!=2{goto f
}
y=int32(*_u8(a,uint32(l0)+4))
if y&128==0{goto c
}
z= *(*int32)(unsafe.Add(a,_consts[44]))
A=int32(*_u8(a,uint32(z)+296))
if A!=0{goto c
}
c= *(*int32)(unsafe.Add(a,_consts[45]))
if c==0{goto d
}
i= *_i32(a,uint32(c)+4)
if i<=0{goto d
}
B= *_i32(a,uint32(c))
d=B
j=i
g:k= *_i32(a,uint32(d))
l= *_i32(a,uint32(k)+12)
if uint32(l0)<uint32(l){goto e
}
C= *_i32(a,uint32(k)+4)
if uint32(l+C)<=uint32(l0){goto e
}
o=1
h:if o==0{goto c
}
Fn5226(m,l0,l0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
return
a:return
f:u=int32(*_u8(a,uint32(l0)+7))
if u&2==0{goto a
}
f=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(l0),int64(61)))
a=m.M
if f==0{goto i
}
v= *_i32(a,uint32(f))
g=v
j:if g!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[44]))
w= *_i32(a,uint32(h)+320)
*_i32(a,uint32(h)+320)=w+96
Fn5226(m,l0,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
return
i:g=0
goto j
b:return
c:p=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(l0),int64(61)))
a=m.M
if p==0{goto k
}
E= *_i32(a,uint32(p))
e=E
l:if e==0{goto m
}
r=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(e+8),int64(61)))
a=m.M
if r==0{goto n
}
I= *_i32(a,uint32(r))
b=I
o:if b==0{goto a
}
J=int32(*_u8(a,uint32(b)+4))
if J&64!=0{goto a
}
K= *_i32(a,uint32(b))
s=K-1
*_i32(a,uint32(b))=s
if s!=0{goto a
}
Fn11415(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
goto a
d:o=0
goto h
e:n=j-1
if n!=0{d=d+4
j=n
goto g
}
goto d
k:e=0
goto l
m:q= *(*int32)(unsafe.Add(a,_consts[44]))
F= *_i32(a,uint32(q)+320)
*_i32(a,uint32(q)+320)=F+160
Fn5199(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
Fn5226(m,l0,l0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
return
n:b=0
goto o
}
func Fn5232(m*base.Module,l0 int32){a:=m.M
var i,j,k,d,l,n,e,o,p,q,b,r,s,t,c,u int32
var v,f int32
var w,g,x,y,z,h int64
_=u
i=m.G0
j=m.G4
if i-j<65536{goto a
}
k=m.G0
d=k-16
m.G0=d
l= *(*int32)(unsafe.Add(a,_consts[46]))
n=int32(*_u8(a,uint32(l)+105))
if n!=0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[47]))
if e!=0{goto c
}
d:p= *_i32(a,uint32(l0<<2)+uint32(_consts[48]))
*_i32(a,uint32(d))=p
Fn5134(m,4,8624504,d)
a=m.M
q=m.ExcPending
if q!=0{goto e
}
b= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(b)+108)=l0
r=int32(*_u8(a,uint32(b)+104))
s=256
*_u16(a,uint32(b)+104)=uint16(s)
*_u8(a,uint32(b)+112)=uint8(r)
w= *(*int64)(unsafe.Add(a,_consts[49]))
if w!=0{goto f
}
h=0
f=b
g: *_i64(a,uint32(f)+96)=h
b:m.G0=d+16
return
a:base.Wasm_trap_unreachable()
for{}
c:m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o==0{goto d
}
e:return
f:t=m.G0
c=t-16
m.G0=c
*_i64(a,uint32(c)+8)=0
g=1000000000
u=Fn37745(m,0,g,c+8)
a=m.M
x= *_i64(a,uint32(c)+8)
y=base.I64_div_u_s(x,g)
m.G0=c+16
z= *(*int64)(unsafe.Add(a,_consts[49]))
v= *(*int32)(unsafe.Add(a,_consts[46]))
h=y+z
f=v
goto g
}
func Fn5330(m*base.Module,l0 int32,l1 int32){a:=m.M
var at,au,av,l,n,N,v,aw,w,O,x,y,ax,P,ay,Q int32
var j,b,az,R,S,T,z,d,A,e,B,aA,aB,C,U,V int32
var W,o,p,aC,aD,aE,X,Y,D,f,E,g,F,aF,aG,G int32
var Z,aa,ab,q,r,aH,aI,aJ,aK,ac,aL,ad,aM,ae,c,af int32
var ag,aN,aO,H,ah,aP,aQ,ai,aj,aR,aS,k,ak,al,am,I int32
var h,J,i,K,aT,aU,L,an,ao,ap,s,t,aV,aW,aX,u int32
var aY,aZ,aq int32
var ar,as int64
at= *_i32(a,uint32(l0)+28)
if at!=0{goto j
}
av= *(*int32)(unsafe.Add(a,_consts[50]))
l=9317794
n=0
Fn37763(m)
a=m.M
N=Fn37989(m,l,61)
a=m.M
if l==N{goto k
}
v=N-l
aw=int32(*_u8(a,uint32(v)+uint32(_consts[51])))
if aw!=0{j=n
goto c
}
w= *(*int32)(unsafe.Add(a,_consts[52]))
if w==0{j=n
goto c
}
O= *_i32(a,uint32(w))
if O==0{j=n
goto c
}
x=O
y=w+4
l:ax=Fn38000(m,l,x,v)
a=m.M
if ax==0{goto m
}
n:Q= *_i32(a,uint32(y))
if Q!=0{x=Q
y=y+4
goto l
}
j=n
c:b=j
o:if b!=0{goto p
}
aK= *(*int32)(unsafe.Add(a,_consts[53]))
ac=Fn13251(m,aK,9066081,12)
a=m.M
if ac==0{goto q
}
aL= *_i32(a,uint32(ac))
ad= *_i32(a,uint32(20+aL))
aM= *(*int32)(unsafe.Add(a,_consts[54]))
if ad!=0{goto r
}
ae=aM
s:c=ae
t:if c==0{goto u
}
af= *_i32(a,uint32(c)+16)
if af==4{goto v
}
H=af
w:if H==3{goto x
}
ai=H
y:if ai!=2{goto h
}
aj=2
aR=Fn13678(m,c+20,aj,8746113,aj)
a=m.M
if aR!=0{goto h
}
k=1
d:if k!=0{goto b
}
a:return
j:Fn11501(m)
a=m.M
au=m.ExcPending
if au==0{return
}
return
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
u=av
ar=0
z:aY= *_i32(a,uint32(u)+4)
aZ= *_i32(a,uint32(u))
as=ar+base.I64_extend_i32_s(aY-aZ)
*_i64(a,uint32(l1))=as
aq= *_i32(a,uint32(u)+8)
if aq!=0{u=aq
ar=as
goto z
}
goto a
A:ak=8746113
al=int32(*_u8(a,uint32(b)))
if al!=0{goto B
}
ap=ak
C:s=ap
t=0
e:aV=Fn37838(m,t)
a=m.M
aW=int32(*_u8(a,uint32(s)))
aX=Fn37838(m,aW)
a=m.M
if aV-aX!=0{goto a
}
goto b
k:b=0
goto o
D:j=P+1
goto c
m:P=x+v
ay=int32(*_u8(a,uint32(P)))
if ay==61{goto D
}
goto n
p:az=Fn37997(m,b)
a=m.M
switch az-1{case 0:goto E
case 1:goto A
case 2:default:goto a
}
S=8866974
T=int32(*_u8(a,uint32(b)))
if T!=0{goto F
}
W=S
G:o=W
p=0
f:aC=Fn37838(m,p)
a=m.M
aD=int32(*_u8(a,uint32(o)))
aE=Fn37838(m,aD)
a=m.M
if aC-aE==0{goto a
}
X=8578816
Y=int32(*_u8(a,uint32(b)))
if Y!=0{goto H
}
ab=X
I:q=ab
r=0
g:aH=Fn37838(m,r)
a=m.M
aI=int32(*_u8(a,uint32(q)))
aJ=Fn37838(m,aI)
a=m.M
if aH-aJ==0{goto b
}
goto a
E:R=int32(*_u8(a,uint32(b)))
if R==49{goto b
}
if R==121{goto b
}
goto a
F:z=b+1
d=S
A=2
e=T
J:B=int32(*_u8(a,uint32(d)))
if B==0{o=d
p=e
goto f
}
if A==0{o=d
p=e
goto f
}
if e!=B{goto K
}
L:C=1
U=d+C
V=int32(*_u8(a,uint32(z)))
if V!=0{z=z+C
d=U
A=A-C
e=V
goto J
}
W=U
goto G
K:aA=Fn37838(m,e)
a=m.M
aB=Fn37838(m,B)
a=m.M
if aA!=aB{o=d
p=e
goto f
}
goto L
H:D=b+1
f=X
E=2
g=Y
M:F=int32(*_u8(a,uint32(f)))
if F==0{q=f
r=g
goto g
}
if E==0{q=f
r=g
goto g
}
if g!=F{goto N
}
O:G=1
Z=f+G
aa=int32(*_u8(a,uint32(D)))
if aa!=0{D=D+G
f=Z
E=E-G
g=aa
goto M
}
ab=Z
goto I
N:aF=Fn37838(m,g)
a=m.M
aG=Fn37838(m,F)
a=m.M
if aF!=aG{q=f
r=g
goto g
}
goto O
q:c=0
goto t
r:ae=ad
goto s
u:k=0
goto d
v:ag=4
aN=Fn13678(m,c+20,ag,8879606,ag)
a=m.M
if aN!=0{aO= *_i32(a,uint32(c)+16)
H=aO
goto w
}
k=1
goto d
h:aS=Fn37968(m,c+20)
a=m.M
k=base.B2i32(aS!=0)
goto d
x:ah=3
aP=Fn13678(m,c+20,ah,8578816,ah)
a=m.M
if aP!=0{aQ= *_i32(a,uint32(c)+16)
ai=aQ
goto y
}
k=1
goto d
B:am=1
I=b+am
h=ak
J=am
i=al
P:K=int32(*_u8(a,uint32(h)))
if K==0{s=h
t=i
goto e
}
if J==0{s=h
t=i
goto e
}
if i!=K{goto Q
}
i:L=1
an=h+L
ao=int32(*_u8(a,uint32(I)))
if ao!=0{I=I+L
h=an
J=J-L
i=ao
goto P
}
ap=an
goto C
Q:aT=Fn37838(m,i)
a=m.M
aU=Fn37838(m,K)
a=m.M
if aT!=aU{s=h
t=i
goto e
}
goto i
goto i
}
func Fn5349(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,c,e,l,f,b,n,g,o,p,q,r,s,t,h,u int32
var i,j,v,d,w int32
var x int64
_=q
k=m.G0
c=k-16
m.G0=c
e= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(c))=e
l= *_i32(a,uint32(e)+4)
if l&64!=0{goto d
}
f=262
e: *_i32(a,uint32(c)+8)=f
b=Fn11437(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+16)=11
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
g=0
*_u8(a,uint32(b)+31)=uint8(g)
x= *(*int64)(unsafe.Add(a,_consts[55]))
*_i64(a,uint32(b)+20)=x
o= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(b)+27)=o
p= *_i32(a,uint32(l1))
q=Fn13558(m,p,b,c,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(b)+4))
if s&64!=0{goto b
}
t= *_i32(a,uint32(b))
h=t-1
*_i32(a,uint32(b))=h
if h!=0{goto b
}
Fn11415(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:i= *_i32(a,uint32(l2)+228)
if i!=0{goto f
}
c:m.G0=c+16
return
d:f=6
goto e
a:return
f:j= *_i32(a,uint32(l1))
v= *_i32(a,uint32(j)+16)
d=0
Fn12023(m,i,j,v,d,d,d,l3,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
goto c
}
func Fn5401(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,f,b,g,h,i,c,j,k,l,n,o,e,p,q,r int32
var s,t int32
var u int64
d=0
f=m.G0
b=f-48
m.G0=b
*_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=d
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+40
*_i32(a,uint32(b)+20)=b+36
*_i32(a,uint32(b)+24)=b+32
h=Fn11538(m,g,9511000,b+16)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h== -1{goto a
}
c= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(c-32))
if j==0{goto c
}
o=int32(*_u8(a,uint32(c-82)))
if o&2!=0{goto d
}
u= *_i64(a,uint32(b)+40)
q= *_i32(a,uint32(b)+36)
r= *_i32(a,uint32(b)+32)
s=Fn5400(m,c-96,u,1,q,r)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{goto a
}
*_i32(a,uint32(l1)+8)=3
a:m.G0=b+48
return
b:return
c:k= *_i32(a,uint32(c)+16)
l= *_i32(a,uint32(k)+4)
*_i32(a,uint32(b))=l+20
Fn13876(m,0,9022203,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
goto a
d:e=0
Fn13876(m,e,8855208,e)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
goto a
}
func Fn5515(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var i,b,d,e,j,f,k,g,l,n,o,p,q,r,s,t int32
var c int32
var h,u int64
_=n
i=m.G0
b=i-16
m.G0=b
h=l1-1001
if 1<uint64(h){goto c
}
d= *_i32(a,uint32(l0)+4)
if base.I32_wrap_i64(h)!=1{goto d
}
u= *_i64(a,uint32(d)+48)
*_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=u
c=1
a:m.G0=b+16
return c
c:c=0
goto a
d:e=1
j=int32(*_u8(a,uint32(l0)+14))
if j&e!=0{goto e
}
l= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b))=l
n=Fn13850(m,b+12,0,8505550,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l0)+64)
q= *_i32(a,uint32(b)+12)
Fn5482(m,p,l0,0,9431854,q,9121528,964)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s= *_i32(a,uint32(b)+12)
Fn11415(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l2)+8)=1
c=e
goto a
e:f= *_i32(a,uint32(d)+4)
if f==0{goto f
}
k= *_i32(a,uint32(f)+156)
g=k
g: *_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=base.I64_extend_i32_u(g)
c=e
goto a
f:g=0
goto g
b:return 0
}
func Fn5679(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,n,y,c,z,d,b,A,h,e,B,o,C,i,j,p int32
var q,r,f,s,g,t,D,k,u,v,E,F,l,G,H,I int32
var J,K,w int32
x= *_i32(a,uint32(l0)+28)
if x!=1{goto d
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[57]))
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
h:J=Fn36646(m,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto i
}
w=2
j: *_i32(a,uint32(l1)+8)=w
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
if B&1!=0{goto k
}
r=e
l:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto l
}
g=s
b:t=g
m:if t==0{goto n
}
D= *_i32(a,uint32(d))
k=D
c:u= *_i32(a,uint32(k-16))
if u!=0{goto h
}
v=0
Fn13876(m,v,9048978,v)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return
n:F= *(*int32)(unsafe.Add(a,_consts[57]))
l=F
goto f
k:o= *_i32(a,uint32(e)+312)
if o==0{goto o
}
C= *_i32(a,uint32(e)+328)
i=C
j=o-1
p:p= *_i32(a,uint32(i))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if j!=0{i=i+4
j=j-1
goto p
}
g=q
goto b
o:t=0
goto m
g:Fn11503(m,9,1,0,18,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
i:w=3
goto j
}
func Fn5828(m*base.Module,l0 int32){a:=m.M
var h,b,c,i,j,k,l,d,e,f,n,o,p,q,g,r int32
var s,t,u,v int32
_=p
h=int32(*_u8(a,uint32(l0)+269))
if h&1!=0{goto g
}
b= *_i32(a,uint32(l0)+216)
c=b-1
*_i32(a,uint32(l0)+216)=c
if b<=0{goto h
}
if c!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[59]))=0
d=0
*(*int32)(unsafe.Add(a,_consts[60]))=d
e= *_i32(a,uint32(l0)+64)
f= *_i32(a,uint32(l0)+220)
if f==d{goto d
}
n=int32(*_u8(a,uint32(l0)+210))
if n&240!=0{goto i
}
e:p=Fn11207(m,f,3)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
g=0
*_i32(a,uint32(l0)+220)=g
r= *_i32(a,uint32(l0)+208)
if base.B2i32(e==g)|r&15728640!=0{goto f
}
a:return
g:return
c:Fn5826(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
h:i=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if i!=0{goto c
}
j= *_i32(a,uint32(l0))
k=Fn13309(m,27992512,j)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k!=0{goto c
}
goto a
b:return
f:s= *_i32(a,uint32(l0))
t=Fn13309(m,27992512,s)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t==0{goto a
}
goto c
d:if e!=0{goto a
}
goto f
i:o= *_i32(a,uint32(l0)+12)
if o!=0{goto d
}
goto e
goto e
}
func Fn5942(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,p,e,q,c,r,f,s,t,g,h,i,j,u int32
var k,v,w,x,y,z int32
var l,A,n int64
o=m.G0
b=o-16
m.G0=b
d=1
p= *_i32(a,uint32(l0)+28)
if p!=d{goto d
}
c=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==4{goto e
}
f=1
s=Fn11526(m,c,b+8,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto f
}
g=f
h=c
i=9
g:j=0
Fn11503(m,i,g,j,j,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+16
return
c:k=Fn14091(m,base.I32_wrap_i64(n))
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if k==0{goto h
}
x=Fn13254(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=x
Fn5941(m,k,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
f:A= *_i64(a,uint32(b)+8)
n=A
goto c
d:e=1
Fn11502(m,e,e)
a=m.M
q=m.ExcPending
if q==0{g=0
h=0
i=d
goto g
}
a:return
e:l= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=l
n=l
goto c
h: *_i32(a,uint32(l1)+8)=2
w= *(*int32)(unsafe.Add(a,_consts[16]))
*(*int32)(unsafe.Add(a,_consts[61]))=w
goto b
}
func Fn5989(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var i,u,j,a,d,k,e,f,l,n,o,p,g,q,r,s int32
var v,h,t,b int32
i=1
u= *(*int32)(unsafe.Add(c,uint32(l0)+16))
j=int32(uint32(u)>>(uint(i)%32))
if j==0{b=i
goto a
}
a=l0+21
d=l1
k=j
b:e=0
f=int32(*(*uint8)(unsafe.Add(c,uint32(a-1))))
l=f&223
n=l-65^(l-71)
o=31
if int32(uint32(n)>>(uint(o)%32))|(f^48-10)>>(uint(o)%32)==e{b=e
goto a
}
p=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
g=p&223
q=g-65^(g-71)
r=31
if int32(uint32(q)>>(uint(r)%32))|(p^48-10)>>(uint(r)%32)==0{b=e
goto a
}
s=31
v=g+q>>(uint(s)%32)&217-16|(n>>(uint(s)%32)&9+f)<<4
*(*uint8)(unsafe.Add(c,uint32(d)))=uint8(v)
h=1
t=k-h
if t!=0{a=a+2
d=d+h
k=t
goto b
}
b=h
a:return b
}
func Fn6411(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var g,a,h,d,i,j,e,k,l,n,o,p,q,c int32
var f int64
g=m.G0
a=g-80
m.G0=a
h= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+44))=a+63
*(*int32)(unsafe.Add(b,uint32(a)+40))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+36))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+32))=a+76
d= -1
i=Fn11538(m,h,9138375,a+32)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{c=d
goto b
}
f= *(*int64)(unsafe.Add(b,uint32(a)+64))
if 4294967296<=uint64(f){goto c
}
l=int32(*(*uint8)(unsafe.Add(b,uint32(a)+63)))
*(*int32)(unsafe.Add(b,uint32(a+16)))=l
n= *(*int32)(unsafe.Add(b,uint32(a)+76))
*(*int32)(unsafe.Add(b,uint32(a)))=n
o= *(*int32)(unsafe.Add(b,uint32(a)+72))
*(*int32)(unsafe.Add(b,uint32(a)+4))=o
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
p=Fn6514(m,l1,l4,l2,9193529,9013004,a)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l3)))=p
c=0
b:m.G0=a+80
return c
a:return 0
c:e=0
Fn10898(m,e,2,9545619,e)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=d
goto b
}
func Fn6566(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,b,g,h,i,j,k,l,n,o,d,p,e,q,r,s int32
var t,u,v,w,x,y,c int32
var z int64
_=x
f=m.G0
b=f-32
m.G0=b
g=Fn13254(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=g
i=Fn6499(m,l2,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if 0<=i{goto d
}
e:d= *_i32(a,uint32(b)+16)
p= *_i32(a,uint32(d))
e=p-1
*_i32(a,uint32(d))=e
if e!=0{goto b
}
q= *_i32(a,uint32(b)+16)
Fn13802(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:s=int32(*_u16(a,uint32(l2)+148))
if s==0{goto f
}
Fn11567(m,l3,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c= -1
c:m.G0=b+32
return c
a:return 0
g:u=int32(*_u16(a,uint32(l2)+148))
if u==0{goto h
}
w= *_i32(a,uint32(l3))
x=Fn13302(m,w,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i:c=0
goto c
d:k= *_i32(a,uint32(b)+12)
l=Fn6565(m,l2,k,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if 0<=l{goto g
}
o=int32(*_u8(a,uint32(b)+25))
if o==0{goto b
}
goto e
f: *_i32(a,uint32(l1)+8)=2
c= -1
goto c
h:v= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+8)=v
z= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=z
goto i
}
func Fn6585(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,b,d,h,e,i,j,f,c,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
_,_,_=l,r,v
g=m.G0
b=g-48
m.G0=b
d=Fn6501(m,l2,b+32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
e= *_i32(a,uint32(b)+32)
if d==0{goto b
}
Fn6502(m,l2,d,e,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn11415(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f=0
c:c=Fn13254(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=c
l=Fn13301(m,c,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn13254(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=o
Fn11550(m,b+32,8826332,6,base.I64_extend_i32_s(e))
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn13301(m,c,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u16(a,uint32(l2)+148))
if t==0{goto d
}
u= *_i32(a,uint32(l3))
v=Fn13301(m,u,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e:m.G0=b+48
return f
a:return 0
b: *_i32(a,uint32(b)+8)=2
f= -1
goto c
d: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=c
goto e
}
func Fn6586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,d,e,j,g,k,b,c,l,h,n,o,p,f int32
i=m.G0
d=i-16
m.G0=d
e=Fn6501(m,l2,d+12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
g=int32(*_u16(a,uint32(l2)+148))
if e==0{goto c
}
b= *_i32(a,uint32(d)+12)
if g&65535==0{goto d
}
Fn11572(m,l3,e,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e:Fn11415(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
b:m.G0=d+16
return f
a:return 0
c:if g&65535==0{goto f
}
Fn11567(m,l3,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f= -1
goto b
f: *_i32(a,uint32(l1)+8)=2
f= -1
goto b
d:c=Fn11462(m,(b+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if b!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
n=0
*_u8(a,uint32(b+h))=uint8(n)
goto e
g:base.MemoryCopy(m,h,e,b)
goto h
}
func Fn6636(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,c,d,k,l,e,n,o,f,p,q,r int32
var s int32
g=m.G0
b=g-48
m.G0=b
h= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+24))
j= *(*int32)(unsafe.Add(a,_consts[62]))
*_i32(a,uint32(b)+4)=j
c=16
*_i32(a,uint32(b+c))=b+40
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+8)=b+36
*_i32(a,uint32(b)+12)=b+32
if i==8{goto d
}
d=0
e:k=Fn11539(m,h,d,9150141,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto f
}
e= *_i32(a,uint32(b)+44)
n=int32(*_u8(a,uint32(e)+8))
if n==8{goto g
}
b: *_i32(a,uint32(l1)+8)=2
c:m.G0=b+48
return
d:d=l0+c
goto e
a:return
f: *_i32(a,uint32(l1)+8)=2
goto c
h:p= *_i32(a,uint32(b)+36)
q= *_i32(a,uint32(b)+32)
r= *_i32(a,uint32(b)+40)
Fn6637(m,l0,l1,f,p,q,r,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
g:o= *_i32(a,uint32(e))
f= *_i32(a,uint32(o-8))
if f!=0{goto h
}
goto b
goto b
}
func Fn6876(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,d,f,o,p,c,g,q,e,r,s,t int32
var h,u,v,w,x,y,z,A,i int32
var B int64
_=z
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+16)
l=Fn13254(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=l
d= *_i32(a,uint32(k-17760))
f= *_i32(a,uint32(d)+20)
if f==0{goto b
}
o= *_i32(a,uint32(d)+8)
p= *_i32(a,uint32(d)+16)
c=p
g=f
d:q=int32(*_u8(a,uint32(c+8)))
if q!=0{goto e
}
c:i=g-1
if i!=0{c=c+(32-o<<2&16)
g=i
goto d
}
b:m.G0=b+16
return
a:return
e:e= *_i32(a,uint32(c))
if e==0{goto b
}
r=Fn13254(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=r
t= *_i32(a,uint32(e))
h= *_i32(a,uint32(t)+8)
u= *_i32(a,uint32(h)+16)
Fn11572(m,b,h+20,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(e))
B=int64(*_i32(a,uint32(w)+12))
Fn11565(m,b,B)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l1))
z=Fn13301(m,y,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
goto c
}
func Fn7148(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,e,f,o,p,g,q,b,r,h,s,t,u,d int32
var i,c,v,w,j int32
_=t
k= *_i32(a,uint32(l0)+28)
if k!=0{goto b
}
n= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(n-16))
if e==0{goto c
}
b= *_i32(a,uint32(e)+12)
r= *_i32(a,uint32(b)+16)
if r&268435456!=0{goto d
}
h=27996664
e:s= *_i32(a,uint32(h))
t=Fn11547(m,l1,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d= *_i32(a,uint32(l1))
*_i32(a,uint32(d-8))=0
*_i32(a,uint32(d-16))=b
*_i32(a,uint32(d-12))=b
i= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+4)
*_i32(a,uint32(i)+32)=c
v=int32(*_u8(a,uint32(c)+4))
if v&64!=0{goto f
}
w= *_i32(a,uint32(c))
*_i32(a,uint32(c))=w+1
j=262
g: *_i32(a,uint32(i)+40)=j
h:return
b:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[63]))
if f!=0{goto i
}
j:g=0
Fn13876(m,g,8521472,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
i:o= *_i32(a,uint32(f)+16)
p= *(*int32)(unsafe.Add(a,_consts[64]))
if o==p{goto h
}
goto j
d:h=27996660
goto e
f:j=6
goto g
}
func Fn7164(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,e,f,o,p,g,q,b,r,h,s,t,u,d int32
var i,c,v,w,j int32
_=t
k= *_i32(a,uint32(l0)+28)
if k!=0{goto b
}
n= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(n-16))
if e==0{goto c
}
b= *_i32(a,uint32(e)+24)
r= *_i32(a,uint32(b)+16)
if r&268435456!=0{goto d
}
h=27996664
e:s= *_i32(a,uint32(h))
t=Fn11547(m,l1,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d= *_i32(a,uint32(l1))
*_i32(a,uint32(d-8))=0
*_i32(a,uint32(d-16))=b
*_i32(a,uint32(d-12))=b
i= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+4)
*_i32(a,uint32(i)+32)=c
v=int32(*_u8(a,uint32(c)+4))
if v&64!=0{goto f
}
w= *_i32(a,uint32(c))
*_i32(a,uint32(c))=w+1
j=262
g: *_i32(a,uint32(i)+40)=j
h:return
b:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[63]))
if f!=0{goto i
}
j:g=0
Fn13876(m,g,8521472,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
i:o= *_i32(a,uint32(f)+16)
p= *(*int32)(unsafe.Add(a,_consts[64]))
if o==p{goto h
}
goto j
d:h=27996660
goto e
f:j=6
goto g
}
func Fn7217(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,C,b,j,D,E,k,F,l,G,n,H,o,f,I,p int32
var c,J,q,K,g,h,r,s,t,d,u,e,v,L,w,N int32
var x,O,y,z,A,B,P int32
i=0
C= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(C-16))
if b==i{goto f
}
l=1
G= *_i32(a,uint32(l0)+28)
if G!=l{goto g
}
f=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I!=8{goto c
}
p= *_i32(a,uint32(f))
c= *_i32(a,uint32(p)+16)
if b!=c{goto h
}
w=p
i:N= *_i32(a,uint32(w)+12)
if N<0{goto j
}
x=2
k: *_i32(a,uint32(l1)+8)=x
return
d:return
f:j= *(*int32)(unsafe.Add(a,_consts[63]))
if j!=0{goto l
}
m:k=0
Fn13876(m,k,8521472,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
l:D= *_i32(a,uint32(j)+16)
E= *(*int32)(unsafe.Add(a,_consts[64]))
if D==E{goto d
}
goto m
a:return
e:Fn11503(m,z,B,y,0,A)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto d
g:n=1
Fn11502(m,n,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=0
y=o
z=l
A=i
B=o
goto e
c:O= *_i32(a,uint32(b)+4)
y=O+20
z=3
A=f
B=1
goto e
h:J=int32(*_u8(a,uint32(b)+16))
if J&1!=0{goto n
}
t=c
o:d= *_i32(a,uint32(t)+8)
u=base.B2i32(d==b)
if d==b{e=u
goto b
}
if d!=0{t=d
goto o
}
e=u
b:v=e
p:if v==0{goto c
}
L= *_i32(a,uint32(f))
w=L
goto i
n:q= *_i32(a,uint32(c)+312)
if q==0{goto q
}
K= *_i32(a,uint32(c)+328)
g=K
h=q-1
r:r= *_i32(a,uint32(g))
s=base.B2i32(r==b)
if r==b{e=s
goto b
}
if h!=0{g=g+4
h=h-1
goto r
}
e=s
goto b
q:v=0
goto p
j:x=3
goto k
}
func Fn7231(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,l,d,e,n,o,f,p,q,g,h,b,c,r,i int32
var s int32
j= *_i32(a,uint32(l0)+28)
if j!=0{goto d
}
l= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l-16))
if d==0{goto e
}
q=int32(*_u8(a,uint32(d)))
if q!=1{goto a
}
g= *_i32(a,uint32(d)+364)
if g==0{goto a
}
h= *_i32(a,uint32(g)+20)
b=Fn37997(m,h)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
i=c+20
if b!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
s=0
*_u8(a,uint32(b+i))=uint8(s)
return
d:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{return
}
b:return
c:return
e:e= *(*int32)(unsafe.Add(a,_consts[63]))
if e!=0{goto h
}
i:f=0
Fn13876(m,f,8521472,f)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
return
h:n= *_i32(a,uint32(e)+16)
o= *(*int32)(unsafe.Add(a,_consts[64]))
if n==o{goto c
}
goto i
a: *_i32(a,uint32(l1)+8)=2
goto c
f:base.MemoryCopy(m,i,h,b)
goto g
}
func Fn7315(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,e,f,l,n,g,o,d,c,p int32
var q int64
h=m.G0
b=h-16
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=0{goto d
}
k= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(k-16))
if e==0{goto e
}
d= *_i32(a,uint32(e)+348)
if d==0{goto f
}
*_i32(a,uint32(b)+8)=0
switch d-13{case 0:goto g
default:case 3:goto h
case 5:c=12
goto b
}
c=int32(1)<<(uint(d)%32)
b: *_i32(a,uint32(b)+12)=c
q= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b))=q
Fn7101(m,b,l1,0)
a=m.M
p=m.ExcPending
if p!=0{goto c
}
a:m.G0=b+16
return
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto a
}
c:return
e:f= *(*int32)(unsafe.Add(a,_consts[63]))
if f!=0{goto i
}
j:g=0
Fn13876(m,g,8521472,g)
a=m.M
o=m.ExcPending
if o!=0{goto c
}
goto a
i:l= *_i32(a,uint32(f)+16)
n= *(*int32)(unsafe.Add(a,_consts[64]))
if l==n{goto a
}
goto j
f: *_i32(a,uint32(l1)+8)=1
goto a
h:c=1022
goto b
g:c=2097152
goto b
}
func Fn7347(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,c,l,d,e,n,o,f,p,q,r int32
var s,t,u int64
g=m.G0
b=g-32
m.G0=b
*_i64(a,uint32(b)+16)= -1
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
i=Fn11538(m,h,8805266,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[65]))
if k!=2{goto c
}
d= *(*int32)(unsafe.Add(a,_consts[66]))
if d==0{goto d
}
o=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if o==0{goto e
}
s= *_i64(a,uint32(b)+24)
q= *_i32(a,uint32(d)+24)
t=m.T0[q].(func(*base.Module,int32,int64,int32)int64)(m,27996956,s,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if t== -1{goto f
}
*_i32(a,uint32(l1)+8)=4
u= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1))=u
b:m.G0=b+32
return
a:return
c:c=0
Fn13876(m,c,8875370,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
d:e=0
Fn13876(m,e,8664051,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
e:f=0
Fn10898(m,f,2,8761821,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn7484(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,e,p,f,q,r,g,h,s,t,d,i,j,k,b int32
var c,u,v,l,w int32
n= *_i32(a,uint32(l0)+28)
if n!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
p=int32(*_u8(a,uint32(e-32)))
if p==0{goto c
}
r= *_i32(a,uint32(e-40))
g= *_i32(a,uint32(r-72))
if g==0{goto d
}
t= *_i32(a,uint32(g))
d= *_i32(a,uint32(t)+8)
if d==0{goto e
}
i=Fn37997(m,d)
a=m.M
j=0
if j<i{goto f
}
k=j
g:b=k
h:c=Fn11476(m,b,1,24)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{goto i
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
l=c+20
if b!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
w=0
*_u8(a,uint32(b+l))=uint8(w)
return
b:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
a:return
c:f=0
Fn13876(m,f,9057008,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
d:h=0
Fn13876(m,h,9057008,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
e:b=0
goto h
f:k=i
goto g
i: *_i32(a,uint32(l1)+8)=6
v= *(*int32)(unsafe.Add(a,_consts[54]))
*_i32(a,uint32(l1))=v
return
j:base.MemoryCopy(m,l,d,b)
goto k
}
func Fn7653(m*base.Module,l0 int32){a:=m.M
var k,b,l,c,d,e,n,o,f,p,q,g,r,s,h,t int32
var u,i,v,w,j,x,y,z int32
k= *_i32(a,uint32(l0))
b= *_i32(a,uint32(k))
Fn13313(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c= *_i32(a,uint32(b)+84)
if c!=0{goto b
}
c:d= *_i32(a,uint32(b)+80)
if d!=0{goto d
}
e:e= *_i32(a,uint32(b)+60)
if e!=0{goto f
}
g:f= *_i32(a,uint32(b)+64)
if f!=0{goto h
}
i:g= *_i32(a,uint32(b)+56)
if g!=0{goto j
}
k:h= *_i32(a,uint32(b)+76)
if h!=0{goto l
}
m:i= *_i32(a,uint32(b)+68)
if i!=0{goto n
}
o:j= *_i32(a,uint32(b)+72)
if j!=0{goto p
}
q:Fn38023(m,b)
a=m.M
z= *_i32(a,uint32(l0))
Fn38023(m,z)
a=m.M
return
a:return
b:Fn38023(m,c)
a=m.M
goto c
d:Fn38023(m,d)
a=m.M
goto e
f:Fn13313(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+60)
Fn38023(m,o)
a=m.M
goto g
h:Fn13313(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+64)
Fn38023(m,q)
a=m.M
goto i
j:Fn13313(m,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+56)
Fn38023(m,s)
a=m.M
goto k
l:Fn13313(m,h)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+76)
Fn38023(m,u)
a=m.M
goto m
n:Fn13313(m,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+68)
Fn38023(m,w)
a=m.M
goto o
p:Fn13313(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+72)
Fn38023(m,y)
a=m.M
goto q
}
func Fn7690(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,q,g,h,r,i,s,t,j,d,k,c,l,u int32
var v,n,w,x,y,o,p int32
if l0==0{goto b
}
e=l0
g:if l1==0{d=e
goto c
}
b=e
h:f= *_i32(a,uint32(b)+8)
if f==0{goto a
}
q=Fn37990(m,f,l1)
a=m.M
if q!=0{goto a
}
g= *_i32(a,uint32(b)+36)
if g==0{goto i
}
i=g
j:s= *_i32(a,uint32(i)+8)
t=Fn37990(m,s,9437354)
a=m.M
if t==0{d=b
goto c
}
a:j= *_i32(a,uint32(b)+24)
if j!=0{b=j
goto h
}
b:p=0
k:return p
c:k= *_i32(a,uint32(d)+44)
if k==0{goto d
}
c=k
l:l= *_i32(a,uint32(c)+8)
if l==0{goto e
}
u=Fn37990(m,l,8939413)
a=m.M
if u!=0{goto e
}
v= *_i32(a,uint32(c)+36)
if v==0{goto f
}
e:n= *_i32(a,uint32(c)+24)
if n!=0{c=n
goto l
}
d:o= *_i32(a,uint32(d)+24)
if o!=0{e=o
goto g
}
goto b
i:h=Fn15433(m,b,0)
a=m.M
r=m.ExcPending
if r!=0{goto m
}
if h==0{goto a
}
i=h
goto j
m:return 0
f:w= *_i32(a,uint32(c)+12)
x= *_i32(a,uint32(w)+40)
y=Fn37990(m,x,l2)
a=m.M
if y==0{p=d
goto k
}
goto d
goto f
}
func Fn7715(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,c,d,p,q,r,s,e,t,f,u int32
var g,v int32
var h,i int64
j=m.G0
b=j-16
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
l=Fn11538(m,k,8805266,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(o-8))
if c==0{goto c
}
q= *_i32(a,uint32(c)+56)
if q==1{goto d
}
f=0
Fn13876(m,f,8970982,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:m.G0=b+16
return
a:return
c:d=0
Fn13876(m,d,8520821,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
e:g=0
Fn13876(m,g,9066510,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
d:h= *_i64(a,uint32(b)+8)
i=1
if uint64(h-i)<=uint64(i){goto f
}
Fn11511(m,1,8970674,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
f:if h==1{goto g
}
e=2
h: *_i32(a,uint32(c)+24)=e
goto b
g:r=Fn13251(m,28088176,8737654,7)
a=m.M
if r==0{goto e
}
s= *_i32(a,uint32(b)+8)
e=s
goto h
}
func Fn7810(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,d,o,e,p,q,f,b,r,s,t,u,h,v,i,g int32
var w,j,k,x,y,z,A,l,c int32
n=m.G0
d=n-16
m.G0=d
o=Fn37997(m,l1)
a=m.M
e=Fn13251(m,l0,l1,o)
a=m.M
if e==0{goto c
}
q=int32(*_u8(a,uint32(e)+8))
if q!=6{goto d
}
y= *_i32(a,uint32(e))
z=Fn7865(m,l3,l4,y,l2)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z!=0{goto e
}
l= -1
f:c=l
a:m.G0=d+16
return c
c: *_i32(a,uint32(d))=l1
Fn13880(m,8800478,d)
a=m.M
p=m.ExcPending
if p==0{c= -1
goto a
}
b:return 0
d:f= -1
b=Fn13649(m,e)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if b==0{c=f
goto a
}
s=Fn7865(m,l3,l4,b,l2)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
u= *_i32(a,uint32(b)+4)
h=u&64
if s==0{goto g
}
g=0
if h!=0{c=g
goto a
}
w= *_i32(a,uint32(b))
j=w-1
*_i32(a,uint32(b))=j
if j!=0{c=g
goto a
}
k=g
h:Fn11415(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c=k
goto a
g:if h!=0{c=f
goto a
}
v= *_i32(a,uint32(b))
i=v-1
*_i32(a,uint32(b))=i
if i==0{k=f
goto h
}
c=f
goto a
e:l=0
goto f
}
func Fn7881(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,z,A,B,C,i,n,o,p,D,c,q,E,F int32
var G,H,j,I,f,J,d,r,s,e,K,g,L,N,O,k int32
var t,l,u,P,Q,v,w,R,h,S int32
_=F
x=m.G0
b=x-16
m.G0=b
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
z=Fn11538(m,y,8391991,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto e
}
i= *_i32(a,uint32(b)+12)
n=int32(*_u8(a,uint32(i)+8))
if n==10{goto f
}
c=i
q=n
g:if q&255!=6{goto h
}
H=int32(*_u8(a,uint32(c)+9))
if H==0{h=c
goto b
}
j= *_i32(a,uint32(c))
I= *_i32(a,uint32(j))
if I!=1{h=c
goto b
}
f= *_i32(a,uint32(j)+16)
if f==0{h=c
goto b
}
J=m.G0
d=J-16
*_i32(a,uint32(d)+12)=j+20
if f==0{goto c
}
r=f&3
s=0
if 4<=uint32(f){goto i
}
t=s
j:l=t
u=r
k:P= *_i32(a,uint32(d)+12)
Q=0
*_u8(a,uint32(P+l))=uint8(Q)
v=1
w=u-v
if w!=0{l=l+v
u=w
goto k
}
c:R= *_i32(a,uint32(b)+12)
h=R
b:Fn13643(m,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d:m.G0=b+16
return
a:return
e:B= *(*int32)(unsafe.Add(a,_consts[63]))
Fn7880(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
f:o= *_i32(a,uint32(i))
p=o+8
*_i32(a,uint32(b)+12)=p
D=int32(*_u8(a,uint32(o)+16))
c=p
q=D
goto g
h:E= *(*int32)(unsafe.Add(a,_consts[68]))
F=Fn11970(m,E,9050945,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto d
i:e=s
l:K= *_i32(a,uint32(d)+12)
g=0
*_u8(a,uint32(K+e))=uint8(g)
L= *_i32(a,uint32(d)+12)
*_u8(a,uint32(L+e+1))=uint8(g)
N= *_i32(a,uint32(d)+12)
*_u8(a,uint32(N+e+2))=uint8(g)
O= *_i32(a,uint32(d)+12)
*_u8(a,uint32(O+e+3))=uint8(g)
k=e+4
if f&-4!=k{e=k
goto l
}
if r==0{goto c
}
t=k
goto j
}
func Fn8164(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,f,e,g,l,n,c,d,o,h,p int32
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l0)+28)
if j!=0{goto c
}
f= *_i32(a,uint32(l0)+16)
e=f-4100
g= *_i32(a,uint32(f-4124))
if g!=0{goto d
}
c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
p=0
*_u8(a,uint32(c+h))=uint8(p)
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
k=m.ExcPending
if k==0{goto b
}
a:return
d: *_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+4)=47
*_i32(a,uint32(b))=g
l=Fn13852(m,0,8607035,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=l
goto b
e:base.MemoryCopy(m,h,e,c)
goto f
}
func Fn8213(m*base.Module,l0 int32){a:=m.M
var b,c,e,j,f,k,g,l,n,o,d,h,p,i,q int32
var r int64
b= *_i32(a,uint32(l0)+96)
r= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b)+48)=r+1
c= *_i32(a,uint32(b)+16)
if c!=0{goto d
}
e:g= *_i32(a,uint32(b)+40)
if g!=0{goto f
}
g:o=0
*_u8(a,uint32(b)+68)=uint8(o)
h:d= *_i32(a,uint32(b)+16)
if d!=0{goto i
}
j:return
d:e= *_i32(a,uint32(c)+4)
if e&64!=0{goto a
}
j= *_i32(a,uint32(c))
f=j-1
*_i32(a,uint32(c))=f
if f!=0{goto a
}
if e&128!=0{goto k
}
Fn11415(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
a: *_i32(a,uint32(b)+16)=0
goto e
k:Fn38023(m,c)
a=m.M
goto a
b:return
f:l=Fn11240(m,g,b+68)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l!=0{goto h
}
goto g
i:h= *_i32(a,uint32(d)+4)
if h&64!=0{goto c
}
p= *_i32(a,uint32(d))
i=p-1
*_i32(a,uint32(d))=i
if i!=0{goto c
}
if h&128!=0{goto l
}
Fn11415(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c: *_i32(a,uint32(b)+16)=0
goto j
l:Fn38023(m,d)
a=m.M
goto c
}
func Fn8535(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,s,f,g,t,h,i,d,u,v,j,k,w,l,n,o int32
var e,x,y,p,q,r,b int32
c=Fn13685(m,l0,l1)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
f=int32(*_u8(a,uint32(l1)+8))
if f==10{goto d
}
h=l1
i=f
e:if i&255==8{goto f
}
if c!=0{b=c
goto a
}
b:q= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l1)+12)
b=base.B2i32(uint32(r)<uint32(q))-base.B2i32(uint32(q)<uint32(r))
a:return b
c:return 0
d:g= *_i32(a,uint32(l1))
t=int32(*_u8(a,uint32(g)+16))
h=g+8
i=t
goto e
f:switch c{case 0:goto b
case 1:default:b=c
goto a
}
d= *_i32(a,uint32(h))
u= *_i32(a,uint32(d)+16)
v=int32(*_u8(a,uint32(u)+19))
if v&16==0{b=1
goto a
}
j=int32(*_u8(a,uint32(l0)+8))
if j==10{goto g
}
l=j
n=l0
h:o= -1
if l&255!=8{b=o
goto a
}
e= *_i32(a,uint32(n))
x= *_i32(a,uint32(e)+16)
y=int32(*_u8(a,uint32(x)+19))
if y&16==0{b=o
goto a
}
if e==d{goto b
}
if uint32(e)<uint32(d){goto i
}
p=1
j:return p
g:k= *_i32(a,uint32(l0))
w=int32(*_u8(a,uint32(k)+16))
l=w
n=k+8
goto h
i:p= -1
goto j
}
func Fn8713(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,b,d,k,e,l,f,c,g,n,h,o,p int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto e
}
b= *(*int32)(unsafe.Add(a,_consts[69]))
if b==0{goto d
}
*(*int64)(unsafe.Add(a,_consts[70]))=0
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto a
}
k= *_i32(a,uint32(b))
e=k-1
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if d&128!=0{goto f
}
Fn11415(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:f=0
*(*int32)(unsafe.Add(a,_consts[69]))=f
c= *(*int32)(unsafe.Add(a,_consts[71]))
if c==f{goto d
}
g= *_i32(a,uint32(c)+4)
if g&64!=0{goto c
}
n= *_i32(a,uint32(c))
h=n-1
*_i32(a,uint32(c))=h
if h!=0{goto c
}
if g&128!=0{goto g
}
Fn11415(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
c: *(*int32)(unsafe.Add(a,_consts[71]))=0
d:Fn13803(m,28089344)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[72]))=0
return
e:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
b:return
f:Fn38023(m,b)
a=m.M
goto a
g:Fn38023(m,c)
a=m.M
goto c
}
func Fn8754(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var A,e,B,C,p,c,h,f,D,i,j,d,q,k,r,s int32
var t,l,E,u,v,w,F,b,G,H,I,J,K,x,L int32
var y,n,z,o,g,N int64
_,_=G,I
A=m.G0
e=A-16
m.G0=e
if l3==2{goto e
}
if l1==0{goto c
}
K=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if K!=0{goto f
}
x=l4
g:Fn8753(m,l0,l1,l2,l3,x)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
c:m.G0=e+16
return
e:B=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto d
}
*(*int32)(unsafe.Add(a,_consts[73]))=775
*(*int32)(unsafe.Add(a,_consts[74]))=B
p= *_i32(a,uint32(l4))
c= *_i32(a,uint32(l0))
h=int32(*_i8(a,uint32(c)+20))
if 57<h{goto b
}
f= *_i32(a,uint32(c)+16)
if h<=47{goto h
}
i:i=c+20
j=e+8
d=0
q=int32(*_u8(a,uint32(i)))
k=base.B2i32(q==45)
r=i+k
y=int64(*_i8(a,uint32(r)))
if base.B2i32(1<uint32(f))&base.B2i32(y==48)!=0{b=d
goto a
}
if 19<f-k{b=d
goto a
}
n=y-48
*_i64(a,uint32(j))=n
if q==45{goto j
}
s=1
k:if f!=s{goto l
}
g=n
m:F=int32(*_u8(a,uint32(i)))
if F==45{goto n
}
if g<0{b=d
goto a
}
o:b=1
a:if b==0{goto b
}
N= *_i64(a,uint32(e)+8)
G=Fn13303(m,p,N,28000864)
a=m.M
H=m.ExcPending
if H==0{goto c
}
d:return
b:I=Fn13286(m,p,c,28000864)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
goto c
h:if h!=45{goto b
}
D=int32(*_u8(a,uint32(c)+21))
if uint32((D-58)&255)<246{goto b
}
goto i
j:s=2
goto k
l:t=k^ -1+f
z=n
l=r+1
p:E=int32(*_u8(a,uint32(l)))
u=E-48
if 9<uint32(u&255){b=d
goto a
}
o=z*10+base.I64_extend_i32_u(u)&255
*_i64(a,uint32(j))=o
v=1
w=t-v
if w!=0{t=w
z=o
l=l+v
goto p
}
g=o
goto m
n:if g-1<0{b=d
goto a
}
*_i64(a,uint32(j))=0-g
goto o
f:x=28000864
goto g
}
func Fn8825(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,q,d,r,e,f,s,t,b,u,v,w,x,g,h,i int32
var j,k,l,n,y,o,z,A int32
var p int64
c=1
q= *_i32(a,uint32(l0)+28)
if q!=c{goto c
}
f=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==9{goto d
}
e:g= *(*int32)(unsafe.Add(a,_consts[63]))
if g!=0{goto f
}
h=9
g:if g!=0{goto h
}
i=14
i:j=i
k=h
l=f
n=1
j:Fn11503(m,k,n,0,j,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
b:o= *_i32(a,uint32(b)+20)
Fn11185(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
p= *_i64(a,uint32(o)+120)
Fn11188(m,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if p== -1{goto k
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=p
return
c:d=1
Fn11502(m,d,d)
a=m.M
r=m.ExcPending
if r==0{e=0
j=e
k=c
l=0
n=e
goto j
}
a:return
d:t= *(*int32)(unsafe.Add(a,_consts[75]))
b= *_i32(a,uint32(f))
u= *_i32(a,uint32(b)+16)
if t==u{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[76]))
w= *_i32(a,uint32(b)+16)
if v==w{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto e
f:h=1
goto g
h:i=0
goto i
k: *_i32(a,uint32(l1)+8)=2
return
}
func Fn8918(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,l,r,b,s,t,n,o,u,f,g,v,p,h,i int32
var j,k,w,x,q,c,y,z,A,B,C int32
d=0
e= *_i32(a,uint32(l0)+28)
if e==d{goto d
}
b=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==6{goto e
}
n=1
o=Fn11520(m,b,n)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if o!=0{f=o
goto b
}
h=9
i=n
j=b
k=4
c:Fn11503(m,h,i,0,k,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
f:x= *_i32(a,uint32(f)+16)
if g!=0{goto g
}
q=0
h:c=Fn8915(m,f+20,x,q,g,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if c!=0{goto i
}
j:return
d:l=1
Fn11502(m,l,-1)
a=m.M
r=m.ExcPending
if r==0{h=l
i=d
j=d
k=0
goto c
}
a:return
b:g=e-1
v=int32(*_u8(a,uint32(l0)+27))
if v&8==0{goto f
}
if g!=0{goto k
}
p=1
l:h=10
i=p
j=b
k=0
goto c
e:t= *_i32(a,uint32(b))
f=t
goto b
k:p=e
goto l
g:q=l0- -64
goto h
i:z= *_i32(a,uint32(c)+16)
A=Fn10962(m,c+20,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn11415(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(A)
goto j
}
func Fn9058(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,c,e,n,o,b,f,g,p,q,h,r,s,t,d int32
var u,v,i,j,w int32
var x int64
k=28090392
l= *(*int32)(unsafe.Add(a,_consts[77]))
*(*int32)(unsafe.Add(a,_consts[78]))=l
c= *_i32(a,uint32(l0-12))
if c==0{goto a
}
e= *_i32(a,uint32(c)+20)
if e==0{goto a
}
n= *_i32(a,uint32(c)+8)
o= *_i32(a,uint32(c)+16)
b=o
f=e
c:g=b+8
p=int32(*_u8(a,uint32(g)))
if p==0{goto b
}
q=int32(*_u8(a,uint32(b+9)))
if q==0{goto b
}
h= *(*int32)(unsafe.Add(a,_consts[78]))
r= *(*int32)(unsafe.Add(a,_consts[79]))
if h==r{goto d
}
d=h
e:x= *_i64(a,uint32(b))
u= *_i32(a,uint32(g))
*_i32(a,uint32(d)+8)=u
*_i64(a,uint32(d))=x
v= *(*int32)(unsafe.Add(a,_consts[78]))
*(*int32)(unsafe.Add(a,_consts[78]))=v+16
b:i=f-1
if i!=0{b=b+(32-n<<2&16)
f=i
goto c
}
a:j= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(l1))=j
w= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(l2))=(w-j)>>4
return 0
d:Fn13218(m,k)
a=m.M
s=m.ExcPending
if s==0{t= *(*int32)(unsafe.Add(a,_consts[78]))
d=t
goto e
}
return 0
}
func Fn9138(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cB,cJ,c4,cC,cK,cL,ap,c5,c6,c7,c8,b,cM,f,h,aq int32
var cD,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,b9,i,j,ca,k,cb,l,n,o,p,q int32
var r,s,t,u,v,aL,w,x,cc,y,cd,z,ce,A,B,C int32
var D,E,F,G,H,I,J,K,aM,cf,cN,aN,aO,cg,aP,aQ int32
var ch,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,d,ci int32
var a4,cj,a5,ck,a6,cl,a7,a8,a9,ba,bb,bc,bd,be,bf,bg int32
var cm,cE,cO,cP,cQ,cR,cS,cT,cF,bh,c9,da,db,dc,c,cU int32
var g,L,bi,cG,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,bw,bx,by,bz,bA,bB,bC,cn,N,O,co,P,cp,Q,R int32
var S,T,U,V,W,X,Y,Z,bD,aa,ab,cq,ac,cr,ad,cs int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,ao,bE,ct,cV,bF,bG int32
var cu,bH,bI,cv,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU int32
var bV,e,cw,bW,cx,bX,cy,bY,cz,bZ,b0,b1,b2,b3,b4,b5 int32
var b6,b7,b8,cA,cH,cW,cX,cY,cZ,c0,c1,c2,c3,cI int32
cB= *_i32(a,uint32(l0))
cJ=(cB+l2)&536870911
*_i32(a,uint32(l0))=cJ
c4= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=c4+base.B2i32(uint32(cJ)<uint32(cB))+int32(uint32(l2)>>29)
cC=cB&63
if cC!=0{goto b
}
cF=l1
bh=l2
c:if uint32(bh)<64{goto d
}
c9= *_i32(a,uint32(l0)+20)
da= *_i32(a,uint32(l0)+16)
db= *_i32(a,uint32(l0)+12)
dc= *_i32(a,uint32(l0)+8)
c=cF
cU=bh& -64
g=db
L=da
bi=c9
cG=dc
e:bj= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+88)=bj
bk=4
bl= *_i32(a,uint32(c+bk))
*_i32(a,uint32(l0)+92)=bl
bm= *_i32(a,uint32(c+8))
*_i32(a,uint32(l0)+96)=bm
bn=12
bo= *_i32(a,uint32(c+bn))
*_i32(a,uint32(l0)+100)=bo
bp=16
bq= *_i32(a,uint32(c+bp))
*_i32(a,uint32(l0)+104)=bq
br=20
bs= *_i32(a,uint32(c+br))
*_i32(a,uint32(l0)+108)=bs
bt= *_i32(a,uint32(c+24))
*_i32(a,uint32(l0)+112)=bt
bu= *_i32(a,uint32(c+28))
*_i32(a,uint32(l0)+116)=bu
bv= *_i32(a,uint32(c+32))
*_i32(a,uint32(l0)+120)=bv
bw= *_i32(a,uint32(c+36))
*_i32(a,uint32(l0)+124)=bw
bx= *_i32(a,uint32(c+40))
*_i32(a,uint32(l0)+128)=bx
by= *_i32(a,uint32(c+44))
*_i32(a,uint32(l0)+132)=by
bz= *_i32(a,uint32(c+48))
*_i32(a,uint32(l0)+136)=bz
bA= *_i32(a,uint32(c+52))
*_i32(a,uint32(l0)+140)=bA
bB= *_i32(a,uint32(c+56))
*_i32(a,uint32(l0)+144)=bB
bC= *_i32(a,uint32(c+60))
*_i32(a,uint32(l0)+148)=bC
cn=7
N=base.I32_rotl(bj+(cG+(g&(L^bi)^bi))-680876936,cn)+g
O=base.I32_rotl(bi+bl+(N&(g^L)^L)-389564586,bn)+N
co=17
P=base.I32_rotl(L+bm+(O&(N^g)^g)+606105819,co)+O
cp=22
Q=base.I32_rotl(g+bo+(P&(N^O)^N)-1044525330,cp)+P
R=base.I32_rotl(N+bq+(Q&(O^P)^O)-176418897,cn)+Q
S=base.I32_rotl(O+bs+(R&(Q^P)^P)+1200080426,bn)+R
T=base.I32_rotl(bt+P+(S&(Q^R)^Q)-1473231341,co)+S
U=base.I32_rotl(Q+bu+(T&(R^S)^R)-45705983,cp)+T
V=base.I32_rotl(R+bv+(U&(S^T)^S)+1770035416,cn)+U
W=base.I32_rotl(S+bw+(V&(U^T)^T)-1958414417,bn)+V
X=base.I32_rotl(bx+T+(W&(U^V)^U)-42063,co)+W
Y=base.I32_rotl(U+by+(X&(V^W)^V)-1990404162,cp)+X
Z=base.I32_rotl(V+bz+(Y&(W^X)^W)+1804603682,cn)+Y
bD=base.I32_rotl(W+bA+(Z&(Y^X)^X)-40341101,bn)+Z
aa=base.I32_rotl(bB+X+(bD&(Y^Z)^Y)-1502002290,co)+bD
ab=base.I32_rotl(Y+bC+(aa&(Z^bD)^Z)+1236535329,cp)+aa
cq=5
ac=base.I32_rotl(Z+bl+((ab^aa)&bD^aa)-165796510,cq)+ab
cr=9
ad=base.I32_rotl(bD+bt+((ac^ab)&aa^ab)-1069501632,cr)+ac
cs=14
ae=base.I32_rotl(by+aa+((ad^ac)&ab^ac)+643717713,cs)+ad
af=base.I32_rotl(ab+bj+((ad^ae)&ac^ad)-373897302,br)+ae
ag=base.I32_rotl(ac+bs+((af^ae)&ad^ae)-701558691,cq)+af
ah=base.I32_rotl(ad+bx+((ag^af)&ae^af)+38016083,cr)+ag
ai=base.I32_rotl(bC+ae+((ah^ag)&af^ag)-660478335,cs)+ah
aj=base.I32_rotl(af+bq+((ah^ai)&ag^ah)-405537848,br)+ai
ak=base.I32_rotl(ag+bw+((aj^ai)&ah^ai)+568446438,cq)+aj
al=base.I32_rotl(ah+bB+((ak^aj)&ai^aj)-1019803690,cr)+ak
am=base.I32_rotl(bo+ai+((al^ak)&aj^ak)-187363961,cs)+al
an=base.I32_rotl(aj+bv+((al^am)&ak^al)+1163531501,br)+am
ao=base.I32_rotl(ak+bA+((an^am)&al^am)-1444681467,cq)+an
bE=base.I32_rotl(al+bm+((ao^an)&am^an)-51403784,cr)+ao
ct=base.I32_rotl(bu+am+((bE^ao)&an^ao)+1735328473,cs)+bE
cV=bE^ct
bF=base.I32_rotl(an+bz+(ao&cV^bE)-1926607734,br)+ct
bG=base.I32_rotl(ao+bs+(cV^bF)-378558,bk)+bF
cu=11
bH=base.I32_rotl(bE+bv+(bF^ct^bG)-2022574463,cu)+bG
bI=base.I32_rotl(by+ct+(bG^bF^bH)+1839030562,bp)+bH
cv=23
bJ=base.I32_rotl(bF+bB+(bG^bH^bI)-35309556,cv)+bI
bK=base.I32_rotl(bG+bl+(bJ^(bH^bI))-1530992060,bk)+bJ
bL=base.I32_rotl(bH+bq+(bJ^bI^bK)+1272893353,cu)+bK
bM=base.I32_rotl(bu+bI+(bK^bJ^bL)-155497632,bp)+bL
bN=base.I32_rotl(bJ+bx+(bK^bL^bM)-1094730640,cv)+bM
bO=base.I32_rotl(bK+bA+(bN^(bL^bM))+681279174,bk)+bN
bP=base.I32_rotl(bL+bj+(bN^bM^bO)-358537222,cu)+bO
bQ=base.I32_rotl(bo+bM+(bO^bN^bP)-722521979,bp)+bP
bR=base.I32_rotl(bN+bt+(bO^bP^bQ)+76029189,cv)+bQ
bS=base.I32_rotl(bO+bw+(bR^(bP^bQ))-640364487,bk)+bR
bT=base.I32_rotl(bP+bz+(bR^bQ^bS)-421815835,cu)+bS
bU=base.I32_rotl(bC+bQ+(bS^bR^bT)+530742520,bp)+bT
bV=base.I32_rotl(bR+bm+(bS^bT^bU)-995338651,cv)+bU
e= -1
cw=6
bW=base.I32_rotl(bS+bj+(bV|(bT^e)^bU)-198630844,cw)+bV
cx=10
bX=base.I32_rotl(bT+bu+(bW|(bU^e)^bV)+1126891415,cx)+bW
cy=15
bY=base.I32_rotl(bB+bU+(bX|(bV^e)^bW)-1416354905,cy)+bX
cz=21
bZ=base.I32_rotl(bV+bs+(bY|(bW^e)^bX)-57434055,cz)+bY
b0=base.I32_rotl(bW+bz+(bZ|(bX^e)^bY)+1700485571,cw)+bZ
b1=base.I32_rotl(bX+bo+(b0|(bY^e)^bZ)-1894986606,cx)+b0
b2=base.I32_rotl(bx+bY+(b1|(bZ^e)^b0)-1051523,cy)+b1
b3=base.I32_rotl(bZ+bl+(b2|(b0^e)^b1)-2054922799,cz)+b2
b4=base.I32_rotl(b0+bv+(b3|(b1^e)^b2)+1873313359,cw)+b3
b5=base.I32_rotl(b1+bC+(b4|(b2^e)^b3)-30611744,cx)+b4
b6=base.I32_rotl(bt+b2+(b5|(b3^e)^b4)-1560198380,cy)+b5
b7=base.I32_rotl(b3+bA+(b6|(b4^e)^b5)+1309151649,cz)+b6
b8=base.I32_rotl(b4+bq+(b7|(b5^e)^b6)-145523070,cw)+b7
cA=base.I32_rotl(b5+by+(b8|(b6^e)^b7)-1120210379,cx)+b8
cH=base.I32_rotl(bm+b6+(cA|(b7^e)^b8)+718787259,cy)+cA
cW=g+cH+base.I32_rotl(b7+bw+(cH|(b8^e)^cA)-343485551,cz)
cX=cH+L
cY=cA+bi
cZ=b8+cG
c0= -64
c1=c-c0
c2=cU+c0
if c2!=0{c=c1
cU=c2
g=cW
L=cX
bi=cY
cG=cZ
goto e
}
*_i32(a,uint32(l0)+20)=cY
*_i32(a,uint32(l0)+16)=cX
*_i32(a,uint32(l0)+12)=cW
*_i32(a,uint32(l0)+8)=cZ
c3=c1
cI=bh&63
f:if cI==0{goto a
}
base.MemoryCopy(m,l0+24,c3,cI)
a:return
b:cK=l0+24
cL=cK+cC
ap=64-cC
if uint32(l2)<uint32(ap){goto g
}
if ap!=0{goto h
}
i:c5= *_i32(a,uint32(l0)+20)
c6= *_i32(a,uint32(l0)+16)
c7= *_i32(a,uint32(l0)+12)
c8= *_i32(a,uint32(l0)+8)
b=cK
cM=64
f=c7
h=c6
aq=c5
cD=c8
j:ar= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+88)=ar
as=4
at= *_i32(a,uint32(b+as))
*_i32(a,uint32(l0)+92)=at
au= *_i32(a,uint32(b+8))
*_i32(a,uint32(l0)+96)=au
av=12
aw= *_i32(a,uint32(b+av))
*_i32(a,uint32(l0)+100)=aw
ax=16
ay= *_i32(a,uint32(b+ax))
*_i32(a,uint32(l0)+104)=ay
az=20
aA= *_i32(a,uint32(b+az))
*_i32(a,uint32(l0)+108)=aA
aB= *_i32(a,uint32(b+24))
*_i32(a,uint32(l0)+112)=aB
aC= *_i32(a,uint32(b+28))
*_i32(a,uint32(l0)+116)=aC
aD= *_i32(a,uint32(b+32))
*_i32(a,uint32(l0)+120)=aD
aE= *_i32(a,uint32(b+36))
*_i32(a,uint32(l0)+124)=aE
aF= *_i32(a,uint32(b+40))
*_i32(a,uint32(l0)+128)=aF
aG= *_i32(a,uint32(b+44))
*_i32(a,uint32(l0)+132)=aG
aH= *_i32(a,uint32(b+48))
*_i32(a,uint32(l0)+136)=aH
aI= *_i32(a,uint32(b+52))
*_i32(a,uint32(l0)+140)=aI
aJ= *_i32(a,uint32(b+56))
*_i32(a,uint32(l0)+144)=aJ
aK= *_i32(a,uint32(b+60))
*_i32(a,uint32(l0)+148)=aK
b9=7
i=base.I32_rotl(ar+(cD+(f&(h^aq)^aq))-680876936,b9)+f
j=base.I32_rotl(aq+at+(i&(f^h)^h)-389564586,av)+i
ca=17
k=base.I32_rotl(h+au+(j&(i^f)^f)+606105819,ca)+j
cb=22
l=base.I32_rotl(f+aw+(k&(i^j)^i)-1044525330,cb)+k
n=base.I32_rotl(i+ay+(l&(j^k)^j)-176418897,b9)+l
o=base.I32_rotl(j+aA+(n&(l^k)^k)+1200080426,av)+n
p=base.I32_rotl(aB+k+(o&(l^n)^l)-1473231341,ca)+o
q=base.I32_rotl(l+aC+(p&(n^o)^n)-45705983,cb)+p
r=base.I32_rotl(n+aD+(q&(o^p)^o)+1770035416,b9)+q
s=base.I32_rotl(o+aE+(r&(q^p)^p)-1958414417,av)+r
t=base.I32_rotl(aF+p+(s&(q^r)^q)-42063,ca)+s
u=base.I32_rotl(q+aG+(t&(r^s)^r)-1990404162,cb)+t
v=base.I32_rotl(r+aH+(u&(s^t)^s)+1804603682,b9)+u
aL=base.I32_rotl(s+aI+(v&(u^t)^t)-40341101,av)+v
w=base.I32_rotl(aJ+t+(aL&(u^v)^u)-1502002290,ca)+aL
x=base.I32_rotl(u+aK+(w&(v^aL)^v)+1236535329,cb)+w
cc=5
y=base.I32_rotl(v+at+((x^w)&aL^w)-165796510,cc)+x
cd=9
z=base.I32_rotl(aL+aB+((y^x)&w^x)-1069501632,cd)+y
ce=14
A=base.I32_rotl(aG+w+((z^y)&x^y)+643717713,ce)+z
B=base.I32_rotl(x+ar+((z^A)&y^z)-373897302,az)+A
C=base.I32_rotl(y+aA+((B^A)&z^A)-701558691,cc)+B
D=base.I32_rotl(z+aF+((C^B)&A^B)+38016083,cd)+C
E=base.I32_rotl(aK+A+((D^C)&B^C)-660478335,ce)+D
F=base.I32_rotl(B+ay+((D^E)&C^D)-405537848,az)+E
G=base.I32_rotl(C+aE+((F^E)&D^E)+568446438,cc)+F
H=base.I32_rotl(D+aJ+((G^F)&E^F)-1019803690,cd)+G
I=base.I32_rotl(aw+E+((H^G)&F^G)-187363961,ce)+H
J=base.I32_rotl(F+aD+((H^I)&G^H)+1163531501,az)+I
K=base.I32_rotl(G+aI+((J^I)&H^I)-1444681467,cc)+J
aM=base.I32_rotl(H+au+((K^J)&I^J)-51403784,cd)+K
cf=base.I32_rotl(aC+I+((aM^K)&J^K)+1735328473,ce)+aM
cN=aM^cf
aN=base.I32_rotl(J+aH+(K&cN^aM)-1926607734,az)+cf
aO=base.I32_rotl(K+aA+(cN^aN)-378558,as)+aN
cg=11
aP=base.I32_rotl(aM+aD+(aN^cf^aO)-2022574463,cg)+aO
aQ=base.I32_rotl(aG+cf+(aO^aN^aP)+1839030562,ax)+aP
ch=23
aR=base.I32_rotl(aN+aJ+(aO^aP^aQ)-35309556,ch)+aQ
aS=base.I32_rotl(aO+at+(aR^(aP^aQ))-1530992060,as)+aR
aT=base.I32_rotl(aP+ay+(aR^aQ^aS)+1272893353,cg)+aS
aU=base.I32_rotl(aC+aQ+(aS^aR^aT)-155497632,ax)+aT
aV=base.I32_rotl(aR+aF+(aS^aT^aU)-1094730640,ch)+aU
aW=base.I32_rotl(aS+aI+(aV^(aT^aU))+681279174,as)+aV
aX=base.I32_rotl(aT+ar+(aV^aU^aW)-358537222,cg)+aW
aY=base.I32_rotl(aw+aU+(aW^aV^aX)-722521979,ax)+aX
aZ=base.I32_rotl(aV+aB+(aW^aX^aY)+76029189,ch)+aY
a0=base.I32_rotl(aW+aE+(aZ^(aX^aY))-640364487,as)+aZ
a1=base.I32_rotl(aX+aH+(aZ^aY^a0)-421815835,cg)+a0
a2=base.I32_rotl(aK+aY+(a0^aZ^a1)+530742520,ax)+a1
a3=base.I32_rotl(aZ+au+(a0^a1^a2)-995338651,ch)+a2
d= -1
ci=6
a4=base.I32_rotl(a0+ar+(a3|(a1^d)^a2)-198630844,ci)+a3
cj=10
a5=base.I32_rotl(a1+aC+(a4|(a2^d)^a3)+1126891415,cj)+a4
ck=15
a6=base.I32_rotl(aJ+a2+(a5|(a3^d)^a4)-1416354905,ck)+a5
cl=21
a7=base.I32_rotl(a3+aA+(a6|(a4^d)^a5)-57434055,cl)+a6
a8=base.I32_rotl(a4+aH+(a7|(a5^d)^a6)+1700485571,ci)+a7
a9=base.I32_rotl(a5+aw+(a8|(a6^d)^a7)-1894986606,cj)+a8
ba=base.I32_rotl(aF+a6+(a9|(a7^d)^a8)-1051523,ck)+a9
bb=base.I32_rotl(a7+at+(ba|(a8^d)^a9)-2054922799,cl)+ba
bc=base.I32_rotl(a8+aD+(bb|(a9^d)^ba)+1873313359,ci)+bb
bd=base.I32_rotl(a9+aK+(bc|(ba^d)^bb)-30611744,cj)+bc
be=base.I32_rotl(aB+ba+(bd|(bb^d)^bc)-1560198380,ck)+bd
bf=base.I32_rotl(bb+aI+(be|(bc^d)^bd)+1309151649,cl)+be
bg=base.I32_rotl(bc+ay+(bf|(bd^d)^be)-145523070,ci)+bf
cm=base.I32_rotl(bd+aG+(bg|(be^d)^bf)-1120210379,cj)+bg
cE=base.I32_rotl(au+be+(cm|(bf^d)^bg)+718787259,ck)+cm
cO=f+cE+base.I32_rotl(bf+aE+(cE|(bg^d)^cm)-343485551,cl)
cP=cE+h
cQ=cm+aq
cR=bg+cD
cS= -64
cT=cM+cS
if cT!=0{b=b-cS
cM=cT
f=cO
h=cP
aq=cQ
cD=cR
goto j
}
*_i32(a,uint32(l0)+20)=cQ
*_i32(a,uint32(l0)+16)=cP
*_i32(a,uint32(l0)+12)=cO
*_i32(a,uint32(l0)+8)=cR
cF=l1+ap
bh=l2-ap
goto c
g:if l2==0{goto a
}
base.MemoryCopy(m,cL,l1,l2)
return
h:base.MemoryCopy(m,cL,l1,ap)
goto i
d:c3=cF
cI=bh
goto f
}
func Fn9271(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,c,n,e,o,p,q,g,r,h,s,t,d,f,i int32
var u,v,j,k,w int32
l=m.G0
b=l-16
m.G0=b
c= *_i32(a,uint32(l1))
n=int32(*_u8(a,uint32(l1)+8))
if n==6{d=l1
f=c
goto b
}
*_i32(a,uint32(b))=c
e= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=e
o= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=o
if e&65280!=0{goto c
}
g=e
d:if g&255==6{goto e
}
h=Fn11532(m,b,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if h!=0{d=b
f=h
goto b
}
Fn11508(m,1,4,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
k=b
f:Fn13803(m,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g:m.G0=b+16
return
b:i=Fn13712(m,f,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0))=i
v= *_i32(a,uint32(i)+4)
if v&64!=0{goto h
}
j=262
i: *_i32(a,uint32(l0)+8)=j
if d!=b{goto g
}
k=d
goto f
c:p= *_i32(a,uint32(c))
*_i32(a,uint32(c))=p+1
q=int32(*_u8(a,uint32(b)+8))
g=q
goto d
e:r= *_i32(a,uint32(b))
d=b
f=r
goto b
a:return
h:j=6
goto i
}
func Fn9305(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,e,q,f,r,c,s,g,t,u,h,i,j,k,v int32
var l,w,x int32
var n,y,d,z,o int64
p=m.G0
b=p-16
m.G0=b
e=1
q= *_i32(a,uint32(l0)+28)
if q!=e{goto c
}
c=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==4{goto d
}
g=1
t=Fn11526(m,c,b+8,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto e
}
h=g
i=c
j=9
f:k=0
Fn11503(m,j,h,k,k,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g:m.G0=b+16
return
b:if 256<=uint64(d){goto h
}
o=d
i:x= *_i32(a,uint32(base.I32_wrap_i64(o)&255<<2)+uint32(_consts[80]))
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=x
goto g
e:y= *_i64(a,uint32(b)+8)
d=y
goto b
c:f=1
Fn11502(m,f,f)
a=m.M
r=m.ExcPending
if r==0{h=0
i=0
j=e
goto f
}
a:return
d:n= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=n
d=n
goto b
h:l=0
Fn10898(m,l,8192,9381017,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
z= *_i64(a,uint32(b)+8)
o=z
goto i
}
func Fn9506(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,q,c,r,e,s,t,d,u,v,w int32
var f,g,h,i,j,x,y,z,A int32
var B int64
k=m.G0
b=k-48
m.G0=b
l= *_i32(a,uint32(l0)+28)
n= *(*int32)(unsafe.Add(a,_consts[81]))
*_i32(a,uint32(b)+36)=n
*_i32(a,uint32(b)+32)=b+44
o=Fn11538(m,l,9242667,b+32)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto b
}
q= *_i32(a,uint32(b)+44)
c= *_i32(a,uint32(q))
r= *_i32(a,uint32(c-8))
if r==0{goto c
}
t= *_i32(a,uint32(c-16))
d=0
u=Fn14137(m,t,d,d)
a=m.M
if u<d{goto d
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+48
return
a:return
c:e=0
Fn13876(m,e,9023170,e)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
d:v= *_i32(a,uint32(c-24))
w= *_i32(a,uint32(b)+44)
B= *_i64(a,uint32(w))
f= *(*int32)(unsafe.Add(a,_consts[16]))
g= *(*int32)(unsafe.Add(a,_consts[82]))
if g==0{goto e
}
i=g
f:if uint32(f)<=76{goto g
}
j=0
h:x=int32(*_u16(a,uint32(j<<1)+uint32(_consts[83])))
y= *_i32(a,uint32(i)+20)
z=Fn37851(m,x+26781896,y)
a=m.M
*_i32(a,uint32(b+16))=z
*_i64(a,uint32(b)+8)=B
*_i32(a,uint32(b))=v
Fn10898(m,0,2,8628469,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e:h=28255024
*(*int32)(unsafe.Add(a,_consts[82]))=h
i=h
goto f
g:j=f
goto h
}
func Fn9681(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,e,j,k,b,l,f,n,d,o,p,q,g,r,c,s int32
var t,u,v,w,x,y,z,A,B,C,h int32
var D int64
_,_,_=t,w,B
i=int32(*_u8(a,uint32(l1)+8))
if i==1{goto d
}
D= *_i64(a,uint32(l1))
b=Fn13647(m,D)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f=b+20
n= *_i32(a,uint32(b)+16)
d=Fn9803(m,l0,f,f+n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+4))
if p&64!=0{c=d
goto c
}
q= *_i32(a,uint32(b))
g=q-1
*_i32(a,uint32(b))=g
if g!=0{c=d
goto c
}
Fn11415(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=d
c:switch c{case 0:h=c
goto e
case 1:goto f
default:case 13:goto g
}
y= *(*int32)(unsafe.Add(a,_consts[85]))
if y!=0{goto h
}
A= *(*int32)(unsafe.Add(a,_consts[86]))
B=Fn11970(m,A,8468436,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:h= -1
e:return h
d:e=0
j=Fn9803(m,l0,e,e)
a=m.M
k=m.ExcPending
if k==0{c=j
goto c
}
a:return 0
f:v= *(*int32)(unsafe.Add(a,_consts[84]))
w=Fn11970(m,v,9057142,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:s= *(*int32)(unsafe.Add(a,_consts[84]))
t=Fn11970(m,s,8455491,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
h:Fn11491(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn9982(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aa,n,ab,A,d,q,B,ac,C,D,ad,c,E,e,ae,r int32
var F,G,o,H,I,af,i,j,J,f,K,k,ag,L,s,N int32
var ah,t,O,ai,aj,P,Q,u,v,w,b,R,S,ak,T,al int32
var U,am,an,ao,ap,x,aq,ar,g,p,as,V,at,y,W,l int32
var au,av,X,h,aw,z,Y int32
var Z int64
aa=m.G0
n=aa-16
m.G0=n
ab= *_i32(a,uint32(l0)+20)
if ab==0{goto d
}
e: *_i32(a,uint32(l0)+20)=1
c=Fn38022(m,24)
a=m.M
Z=0
*_i64(a,uint32(c)+4)=Z
*_i32(a,uint32(c))=l2
*_i64(a,uint32(c)+12)=Z
*_i32(a,uint32(c)+20)=0
E=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=8
*_i32(a,uint32(e))=8857443
ae=Fn9952(m,9393127,6)
a=m.M
*_i32(a,uint32(e)+16)=E
*_i32(a,uint32(e)+12)=E
*_i32(a,uint32(e)+8)=ae
r=c+8
f:F= *_i32(a,uint32(r))
if F!=0{r=F+12
goto f
}
*_i32(a,uint32(r))=e
G= *_i32(a,uint32(l4)+8)
o= *_i32(a,uint32(l4))
H=2
I=3
af=base.I32_div_u_s(o+H,I)
i=Fn38022(m,af<<(uint(H)%32)+4)
a=m.M
if uint32(o)<uint32(I){goto g
}
j=G
J=o
f=i
h:K=int32(*_u8(a,uint32(j)))
k=2
ag=int32(*_u8(a,uint32(int32(uint32(K)>>(uint(k)%32)))+uint32(_consts[87])))
*_u8(a,uint32(f))=uint8(ag)
L=1
s=4
N=int32(*_u8(a,uint32(j+L)))
ah=int32(*_u8(a,uint32(K<<(uint(s)%32)&48|int32(uint32(N)>>(uint(s)%32)))+uint32(_consts[87])))
*_u8(a,uint32(f+L))=uint8(ah)
t=3
O=int32(*_u8(a,uint32(j+k)))
ai=int32(*_u8(a,uint32(O&63)+uint32(_consts[87])))
*_u8(a,uint32(f+t))=uint8(ai)
aj=int32(*_u8(a,uint32(N<<(uint(k)%32)&60|int32(uint32(O)>>6))+uint32(_consts[87])))
*_u8(a,uint32(f+k))=uint8(aj)
P=j+t
Q=f+s
u=J-t
if uint32(k)<uint32(u){j=P
J=u
f=Q
goto h
}
v=P
w=u
b=Q
i:if w!=0{goto j
}
x=b
k:aq=0
*_u8(a,uint32(x))=uint8(aq)
*_i32(a,uint32(n+12))=x-i
ar= *_i32(a,uint32(n)+12)
g=Fn38022(m,16)
a=m.M
*_i32(a,uint32(g)+8)=0
*_i32(a,uint32(g)+4)=1
p= *_i32(a,uint32(c)+4)
if p!=0{goto l
}
m: *_i32(a,uint32(g)+12)=ar
*_i32(a,uint32(g))=i
*_i32(a,uint32(c)+4)=g
at=Fn38006(m,i,9357596)
a=m.M
if at==0{goto n
}
*_i32(a,uint32(g)+8)=1
n:y=l1+12
o:W= *_i32(a,uint32(y))
if W!=0{y=W+16
goto o
}
*_i32(a,uint32(y))=c
p:m.G0=n+16
return
a:l=Fn38022(m,d+1)
a=m.M
if l!=0{goto q
}
r:av= *_i32(a,uint32(l4))
X=0
h=Fn38022(m,20)
a=m.M
*_i32(a,uint32(h)+4)=l3
*_i32(a,uint32(h))=l2
aw=Fn9952(m,l,av)
a=m.M
*_i32(a,uint32(h)+16)=X
*_i32(a,uint32(h)+12)=X
*_i32(a,uint32(h)+8)=aw
Fn38023(m,l)
a=m.M
z=l1+8
s:Y= *_i32(a,uint32(z))
if Y!=0{z=Y+12
goto s
}
*_i32(a,uint32(z))=h
goto p
d:A= *_i32(a,uint32(l4)+8)
d= *_i32(a,uint32(l4))
if d==0{goto a
}
q=A
B=d
t:ac=int32(*_i8(a,uint32(q)))
if 31<ac{goto u
}
ad= *_i32(a,uint32(l0)+16)
if ad==0{goto a
}
goto e
u:C=1
D=B-C
if D!=0{q=q+C
B=D
goto t
}
goto a
g:v=G
w=o
b=i
goto i
j:R=int32(*_u8(a,uint32(v)))
S=2
ak=int32(*_u8(a,uint32(int32(uint32(R)>>(uint(S)%32)))+uint32(_consts[87])))
*_u8(a,uint32(b))=uint8(ak)
T=R<<4&48
if w==S{goto v
}
ao=15677
*_u16(a,uint32(b)+2)=uint16(ao)
ap=int32(*_u8(a,uint32(T)+uint32(_consts[87])))
*_u8(a,uint32(b)+1)=uint8(ap)
w:x=b+4
goto k
v:al=61
*_u8(a,uint32(b)+3)=uint8(al)
U=int32(*_u8(a,uint32(v)+1))
am=int32(*_u8(a,uint32(int32(uint32(U)>>4)|T)+uint32(_consts[87])))
*_u8(a,uint32(b)+1)=uint8(am)
an=int32(*_u8(a,uint32(U<<2&60)+uint32(_consts[87])))
*_u8(a,uint32(b)+2)=uint8(an)
goto w
l:as= *_i32(a,uint32(p)+4)
if as==0{goto b
}
V= *_i32(a,uint32(p))
if V==0{goto b
}
Fn38023(m,V)
a=m.M
b:Fn38023(m,p)
a=m.M
goto m
q:if d==0{goto c
}
if d==0{goto c
}
base.MemoryCopy(m,l,A,d)
c:au=0
*_u8(a,uint32(d+l))=uint8(au)
goto r
}
func Fn10134(m*base.Module,l0 int32){a:=m.M
var H,c,I,b,J,g,l,v,n,K,w,x,y,L,N,O int32
var P,Q,R,o,h,z,p,S,A,q,f,B,T,U,V,C int32
var W,X,Y,D,r,Z,i,j,aa,s,t,ab,ac,e,E,ad int32
var k,d,F,u,G int32
var ae,af,ag int64
H=m.G0
c=H-32
m.G0=c
*_i32(a,uint32(c)+28)=0
I=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
if I==1{goto d
}
e:m.G0=c+32
return
d:ae= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(c)+16)=ae
af= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(c)+8)=af
ag= *_i64(a,uint32(l0))
*_i64(a,uint32(c))=ag
b=Fn9973(m,c,0)
a=m.M
J=m.ExcPending
if J!=0{goto f
}
g= *(*int32)(unsafe.Add(a,_consts[89]))
l=Fn37997(m,b)
a=m.M
if b!=0{goto g
}
P= *_i32(a,uint32(g))
Q= *_i32(a,uint32(g)+12)
R=base.I32_rem_u_s(int32(-1237862857),Q)
o=0
h=0
z=P+R<<2
h:p=0
S= *_i32(a,uint32(z))
A= *_i32(a,uint32(S))
if A==p{r=p
goto b
}
q=A
i:f= *_i32(a,uint32(q))
B= *_i32(a,uint32(f)+12)
if b==0{goto j
}
if B==1{goto a
}
U= *_i32(a,uint32(f)+8)
if o!=U{goto a
}
V=int32(*_u8(a,uint32(h)))
C= *_i32(a,uint32(f)+4)
W=int32(*_u8(a,uint32(C)))
if V!=W{goto a
}
X=Fn37983(m,h,C,o)
a=m.M
if X!=0{goto a
}
k:Y= *_i32(a,uint32(f))
*_i32(a,uint32(c+28))=Y
r=1
b:if r!=0{goto l
}
m:Fn38023(m,b)
a=m.M
goto e
f:return
g:if l==0{goto n
}
v=5381
n=b
o:K=int32(*_i8(a,uint32(n)))
w=K^v*33
x=n+1
if uint32(x)<uint32(b+l){v=w
n=x
goto o
}
y=w
p:L= *_i32(a,uint32(g))
N= *_i32(a,uint32(g)+12)
O=base.I32_rem_u_s(y,N)
o=l
h=b
z=L+O<<2
goto h
n:y=5381
goto p
q:r=p
goto b
a:D= *_i32(a,uint32(q)+8)
if D!=0{q=D
goto i
}
goto q
j:if B==0{goto a
}
T= *_i32(a,uint32(f)+4)
if T==h{goto k
}
goto a
l:Z= *_i32(a,uint32(l0)+68)
i= *_i32(a,uint32(l0)+72)
j=Fn38022(m,12)
a=m.M
aa=Fn37997(m,b)
a=m.M
s=aa+1
t=Fn38022(m,s)
a=m.M
if t==0{goto c
}
if s==0{goto c
}
base.MemoryCopy(m,t,b,s)
c: *_i32(a,uint32(j))=t
ab=int32(*_u8(a,uint32(i)+4))
if ab&64==0{goto r
}
s: *_i32(a,uint32(j)+8)=Z
*_i32(a,uint32(j)+4)=i
e= *(*int32)(unsafe.Add(a,_consts[90]))
E= *_i32(a,uint32(e)+4)
if E==0{goto t
}
k=E
u:d=Fn38022(m,12)
a=m.M
*_i32(a,uint32(d))=j
F= *_i32(a,uint32(e)+12)
if F==0{goto v
}
*_i32(a,uint32(d)+4)=k
u= *_i32(a,uint32(k)+8)
*_i32(a,uint32(d)+8)=u
if u!=0{goto w
}
G=e
x: *_i32(a,uint32(G)+4)=d
*_i32(a,uint32(k)+8)=d
y: *_i32(a,uint32(e)+12)=F+1
goto m
r:ac= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ac+1
goto s
t:ad= *_i32(a,uint32(e)+4)
k=ad
goto u
v: *_i64(a,uint32(d)+4)=0
*_i32(a,uint32(e))=d
*_i32(a,uint32(e)+4)=d
goto y
w:G=u
goto x
}
func Fn10138(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,f,T,U,l,V,h,n,o,i,j,p,q,W,r,s int32
var t,u,v,w,x,b,c,y,z,X,A,B,Y,C,D,Z int32
var E,F,aa,G,H,k,g,I,ab,ac,ad,J,K,L,ae,af int32
var N,ag,ah,e,ai,aj,ak,al,am,O,P,Q,an,ao,ap int32
var aq,ar,as,at,au,av,R,S,aw int64
_=ak
d= *_i32(a,uint32(l0)+28)
f=Fn11465(m,d,16,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+28)
if U==0{goto c
}
l= *(*int32)(unsafe.Add(a,_consts[91]))
V= *_i32(a,uint32(l)+28)
if uint32(V)<uint32(d){k= -1
goto b
}
h=0
if d==h{k=h
goto b
}
n=l+48
o=d&3
if o==0{goto g
}
i=f
j=n
p=o
h:aq= *_i64(a,uint32(j))
q=8
W= *_i32(a,uint32(j+q))
*_i32(a,uint32(i+q))=W
*_i64(a,uint32(i))=aq
r=16
s=j+r
t=i+r
u=p-1
if u!=0{i=t
j=s
p=u
goto h
}
v=t
w=s
x=d& -4
i:if uint32(d)<4{k=h
goto b
}
b=v
c=w
y=x
j:ar= *_i64(a,uint32(c))
z=8
X= *_i32(a,uint32(c+z))
*_i32(a,uint32(b+z))=X
*_i64(a,uint32(b))=ar
A=16
as= *_i64(a,uint32(c+A))
B=24
Y= *_i32(a,uint32(c+B))
*_i32(a,uint32(b+B))=Y
*_i64(a,uint32(b+A))=as
C=32
at= *_i64(a,uint32(c+C))
D=40
Z= *_i32(a,uint32(c+D))
*_i32(a,uint32(b+D))=Z
*_i64(a,uint32(b+C))=at
E=48
au= *_i64(a,uint32(c+E))
F=56
aa= *_i32(a,uint32(c+F))
*_i32(a,uint32(b+F))=aa
*_i64(a,uint32(b+E))=au
G= -64
H=y-4
if H!=0{b=b-G
c=c-G
y=H
goto j
}
k=h
b:if k== -1{goto c
}
if 0<d{goto k
}
l:Fn11415(m,f)
a=m.M
an=m.ExcPending
if an==0{return
}
a:return
c:Fn11415(m,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn11495(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
return
g:v=f
w=n
x=d
goto i
k:g=f
I=d
m:ab=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if ab==1{goto n
}
av= *(*int64)(unsafe.Add(a,_consts[93]))
R=1
S=av-R
if uint64(R)<uint64(S){goto d
}
if base.I32_wrap_i64(S)==1{goto e
}
J= *(*int32)(unsafe.Add(a,_consts[94]))
if J== -1{goto o
}
L=J
p:if L!=0{goto e
}
aw= *(*int64)(unsafe.Add(a,_consts[93]))
if aw!=2{goto d
}
e:ae=Fn9979(m,g,1,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e=ae
f:ai= *_i32(a,uint32(e)+8)
aj= *_i32(a,uint32(e))
ak=Fn10962(m,ai,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(e)+12)
O=am-1
*_i32(a,uint32(e)+12)=O
if O==0{goto q
}
r:Q=I-1
if Q!=0{g=g+16
I=Q
goto m
}
goto l
n:ac=Fn9976(m,g,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e=ac
goto f
d:N=0
ag=Fn9979(m,g,N,N)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e=ag
goto f
o:K=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[94]))=K
L=K
goto p
q:P= *_i32(a,uint32(e)+8)
if P!=0{goto s
}
t:Fn38023(m,e)
a=m.M
goto r
s:Fn38023(m,P)
a=m.M
goto t
}
func Fn10433(m*base.Module,l0 int32)int32{a:=m.M
var d,j,c,k,e,f,l,n,o,p,q,r,s,t,u,v int32
var b,g,w,h,x,y,z,i int32
d=0
j=m.G0
c=j-16
m.G0=c
k= *_i32(a,uint32(l0)+4)
e=k-1
*_i32(a,uint32(l0)+4)=e
if e==d{goto c
}
i=d
d:m.G0=c+16
return i&1
c:f= *_i32(a,uint32(l0))
if f!=0{goto e
}
f:b= *_i32(a,uint32(l0)+8)
if b==0{goto b
}
g= *_i32(a,uint32(b)+4)
if g&64!=0{goto b
}
w= *_i32(a,uint32(b))
h=w-1
*_i32(a,uint32(b))=h
if h!=0{goto b
}
if g&128!=0{goto g
}
Fn11415(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y=int32(*_u8(a,uint32(l0)+13))
Fn11415(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=y
goto d
e:l=1
*_u8(a,uint32(l0)+14)=uint8(l)
n=Fn37372(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto h
}
i: *_i32(a,uint32(l0))=0
goto f
a:return 0
h:p=int32(*_u8(a,uint32(l0)+13))
if p==0{goto j
}
k:u= *_i32(a,uint32(l0))
Fn37391(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto i
j:q= *_i32(a,uint32(l0))
r=Fn37513(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c))=r
Fn10898(m,0,2,8621281,c)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto k
g:Fn38023(m,b)
a=m.M
goto b
}
func Fn10505(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,c,d,n,o,e,p,q,r,s int32
var t,u,f int32
var v int64
g=m.G0
b=g-80
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+76
*_i32(a,uint32(b))=b+72
i=Fn11538(m,h,8635180,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
k= *_i32(a,uint32(b)+76)
if k==0{goto c
}
l= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l-32))
if c!=0{goto d
}
e:Fn13880(m,8521288,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:m.G0=b+80
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:o=int32(*_u8(a,uint32(c)+14))
if o==1{goto g
}
q= *_i32(a,uint32(b)+72)
r=Fn37509(m,d,q,0,b+8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto h
}
v= *_i64(a,uint32(b)+24)
t=Fn37376(m,d,v)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto i
}
f=3
j: *_i32(a,uint32(l1)+8)=f
goto b
d:d= *_i32(a,uint32(c))
if d!=0{goto f
}
goto e
g:e=0
Fn13876(m,e,9049254,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
h: *_i32(a,uint32(l1)+8)=2
goto b
i:f=2
goto j
}
func Fn10506(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,j,k,l,n,o,c,d,p,q,e,r,s,t int32
var u,f int32
var g int64
h=m.G0
b=h-32
m.G0=b
i= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+16
j=Fn11538(m,i,8572097,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{goto b
}
g= *_i64(a,uint32(b)+16)
if g<0{goto c
}
l= *_i32(a,uint32(b)+24)
if l==0{goto d
}
o= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(o-32))
if c!=0{goto e
}
f:Fn13880(m,8521288,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+32
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11516(m,2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
g:q=int32(*_u8(a,uint32(c)+14))
if q==1{goto h
}
s= *_i32(a,uint32(b)+28)
t=Fn37417(m,d,g,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto i
}
f=3
j: *_i32(a,uint32(l1)+8)=f
goto b
e:d= *_i32(a,uint32(c))
if d!=0{goto g
}
goto f
h:e=0
Fn13876(m,e,9049254,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
i:f=2
goto j
}
func Fn10509(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,k,l,c,d,n,o,e,p,q,r,s int32
var t,u,f int32
var v int64
g=m.G0
b=g-80
m.G0=b
h= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
i=Fn11538(m,h,8635180,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
k= *_i32(a,uint32(b)+8)
if k==0{goto c
}
l= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l-32))
if c!=0{goto d
}
e:Fn13880(m,8521288,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:m.G0=b+80
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
f:o=int32(*_u8(a,uint32(c)+14))
if o==1{goto g
}
q= *_i32(a,uint32(b)+12)
r=Fn37509(m,d,q,0,b+16)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto h
}
v= *_i64(a,uint32(b)+32)
t=Fn37521(m,d,v)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto i
}
f=3
j: *_i32(a,uint32(l1)+8)=f
goto b
d:d= *_i32(a,uint32(c))
if d!=0{goto f
}
goto e
g:e=0
Fn13876(m,e,9049254,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
h: *_i32(a,uint32(l1)+8)=2
goto b
i:f=2
goto j
}
func Fn10644(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var e,f,g,b,c,h,i,j,k,l,d,n,o,p,q,r int32
var s,t,u,v int32
var w,x,y,z,A int64
_,_=j,q
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
b=g-48
m.G0=b
c= *_i32(a,uint32(l0))
h= *_i32(a,uint32(c)+864)
i= *_i32(a,uint32(h)+240)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,33,8935374,9006008)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l1)+4)
if l!=0{goto d
}
b:s= *_i32(a,uint32(c)+864)
t= *_i32(a,uint32(s))
w= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+40)=w
x= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+32)=x
y= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+24)=y
z= *_i64(a,uint32(l4))
*_i64(a,uint32(b)+16)=z
A= *_i64(a,uint32(l6))
*_i64(a,uint32(b)+8)=A
u=m.T0[t].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,c,b+40,b+32,b+24,b+16,l5,b+8,l7)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
m.G0=b+48
return u
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:d= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(d)+864)
p= *_i32(a,uint32(o)+240)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,33,8455098,n)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
goto b
}
func Fn11148(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,k,f,l,g,n,c,o,h,p,i,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,e,E,F int32
var j,G int64
_,_,_=s,v,B
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b))
if d==0{goto c
}
k= *_i32(a,uint32(d))
if k!=23672860{e=d
goto b
}
j= *_i64(a,uint32(d)+120)
f= *_i32(a,uint32(b))
G=int64(*_u32(a,uint32(b)+4))
if j+base.I64_extend_i32_u(l2)<G{e=f
goto b
}
l= *_i32(a,uint32(f)+4)
g= *_i32(a,uint32(l))
n= *_i32(a,uint32(b)+32)
c=Fn11160(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if c==0{goto d
}
r= *_i32(a,uint32(g)+16)
s=Fn11217(m,c,g+20,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b))
v=Fn11206(m,u,3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b))=c
*_i32(a,uint32(c)+156)=l0
x=int32(*_u16(a,uint32(c)+80))
y=x|16
*_u16(a,uint32(c)+80)=uint16(y)
z= *_i32(a,uint32(c)+100)
*_i32(a,uint32(c)+100)=z|128
A= *_i32(a,uint32(b))
B=Fn11225(m,A,j,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b))
e=D
b:E=Fn11217(m,e,l1,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return E
c:return-1
a:return 0
d:h= *_i32(a,uint32(l0)+116)
if h!=0{goto e
}
i=0
f:Fn11192(m,0,i,8,2,1,17,9440947,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
e:p= *_i32(a,uint32(h)+20)
i=p
goto f
}
func Fn11191(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var i,c,d,j,e,k,b,l,n,o,f,p,q,g,h,r int32
i=l5
c= *(*int32)(unsafe.Add(a,_consts[95]))
if c==0{goto c
}
b=Fn11437(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=l2
if l1!=0{goto d
}
f=0
e: *_i32(a,uint32(b)+8)=f
if l3!=0{goto f
}
g=0
g: *_i32(a,uint32(b)+24)=0
*_u8(a,uint32(b)+20)=uint8(i)
*_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+12)=g
h= *_i32(a,uint32(c)+4)
if h!=0{goto h
}
*_i32(a,uint32(c))=b
i: *_i32(a,uint32(c)+4)=b
r= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=r+1
b:return
c:d= *_i32(a,uint32(l2)+4)
if d&64!=0{goto b
}
j= *_i32(a,uint32(l2))
e=j-1
*_i32(a,uint32(l2))=e
if e!=0{goto b
}
if d&128!=0{goto j
}
Fn11415(m,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
j:Fn38023(m,l2)
a=m.M
return
a:return
d:n=Fn11471(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=n
goto e
f:p=Fn11471(m,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=p
goto g
h: *_i32(a,uint32(h)+24)=b
goto i
}
func Fn11234(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,e,c,f,d,g,h,i,j,k,r,s,l,t,u int32
var v,w,n,x,y,o,p int32
q=m.G0
b=q-16
m.G0=b
e= *_i32(a,uint32(l0)+16)
if e!=0{goto c
}
d:j= *(*int32)(unsafe.Add(a,_consts[96]))
if j==0{goto e
}
n=j
f: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l1
x=Fn13284(m,n,l0,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto g
}
o= -1
h:p=o
i:m.G0=b+16
return p
b:p= -1
goto i
c:c=l0+20
f=e
j:d=int32(*_u8(a,uint32(c)))
if base.B2i32(uint32(d-48)<10)|base.B2i32(uint32(d|32-97)<26)==0{goto k
}
l:h=1
i=f-h
if i!=0{c=c+h
f=i
goto j
}
goto d
k:g=d-43
if 3<uint32(g){goto b
}
if g==1{goto b
}
goto l
e:k=Fn11440(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[96]))=k
s= *(*int32)(unsafe.Add(a,_consts[97]))
l=0
Fn13253(m,k,s,l,l)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[96]))
Fn13322(m,u,28087856,0)
a=m.M
v=m.ExcPending
if v==0{w= *(*int32)(unsafe.Add(a,_consts[96]))
n=w
goto f
}
a:return 0
g:o=0
goto h
}
func Fn11292(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var I,J,K,u,c,v,g,L,w,N,O,k,l,P,Q,av int32
var R,S,T,U,x,d,y,h,V,z,W,X,n,o,Y,Z int32
var aw,aa,ab,ac,ad,A,e,B,i,ae,C,af,ag,p,q,ah int32
var ai,ax,aj,ak,al,am,an,D,f,E,j,ao,F,ap,aq,r int32
var s,ar,as,ay,at,t,az,aA,aB,aC,b,aD,au,aE,aF,G int32
var H,aG int64
I=8694144
if l1==0{goto h
}
J=int32(*_u8(a,uint32(l0)))
if J==0{goto i
}
K=1
u=l0+K
c=I
v=l1-K
g=J
j:L=int32(*_u8(a,uint32(c)))
if g!=L{k=c
l=g
goto a
}
if L==0{k=c
l=g
goto a
}
if v==0{k=c
l=g
goto a
}
w=1
N=c+w
O=int32(*_u8(a,uint32(u)))
if O!=0{u=u+w
c=N
v=v-w
g=O
goto j
}
k=N
l=0
a:P=k
Q=l
k:av=int32(*_u8(a,uint32(P)))
R=Q-av
l:if R==0{t=23673656
goto b
}
S=8694027
if l1==0{goto m
}
T=int32(*_u8(a,uint32(l0)))
if T==0{goto n
}
U=1
x=l0+U
d=S
y=l1-U
h=T
o:V=int32(*_u8(a,uint32(d)))
if h!=V{n=d
o=h
goto c
}
if V==0{n=d
o=h
goto c
}
if y==0{n=d
o=h
goto c
}
z=1
W=d+z
X=int32(*_u8(a,uint32(x)))
if X!=0{x=x+z
d=W
y=y-z
h=X
goto o
}
n=W
o=0
c:Y=n
Z=o
p:aw=int32(*_u8(a,uint32(Y)))
aa=Z-aw
q:if aa==0{t=23673692
goto b
}
ab=8426859
if l1==0{goto r
}
ac=int32(*_u8(a,uint32(l0)))
if ac==0{goto s
}
ad=1
A=l0+ad
e=ab
B=l1-ad
i=ac
t:ae=int32(*_u8(a,uint32(e)))
if i!=ae{p=e
q=i
goto d
}
if ae==0{p=e
q=i
goto d
}
if B==0{p=e
q=i
goto d
}
C=1
af=e+C
ag=int32(*_u8(a,uint32(A)))
if ag!=0{A=A+C
e=af
B=B-C
i=ag
goto t
}
p=af
q=0
d:ah=p
ai=q
u:ax=int32(*_u8(a,uint32(ah)))
aj=ai-ax
v:if aj==0{t=23673728
goto b
}
ak=0
al=8861636
if l1==ak{goto w
}
am=int32(*_u8(a,uint32(l0)))
if am==0{goto x
}
an=1
D=l0+an
f=al
E=l1-an
j=am
y:ao=int32(*_u8(a,uint32(f)))
if j!=ao{r=f
s=j
goto e
}
if ao==0{r=f
s=j
goto e
}
if E==0{r=f
s=j
goto e
}
F=1
ap=f+F
aq=int32(*_u8(a,uint32(D)))
if aq!=0{D=D+F
f=ap
E=E-F
j=aq
goto y
}
r=ap
s=0
e:ar=r
as=s
z:ay=int32(*_u8(a,uint32(ar)))
at=as-ay
A:if at!=0{G=ak
goto g
}
t=23673764
b:if l4!=0{goto B
}
aB=Fn11437(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto f
}
b=aB
C:H=0
*_i64(a,uint32(b))=H
*_i64(a,uint32(b)+24)=H
*_i64(a,uint32(b)+16)=H
aD=1
*_u8(a,uint32(b)+4)=uint8(aD)
aG= *(*int64)(unsafe.Add(a,_consts[98]))
*_i64(a,uint32(b)+8)=aG
*_i32(a,uint32(b))= -1
au=Fn11205(m,t,b,l4,9510924)
a=m.M
aE=m.ExcPending
if aE!=0{goto f
}
if au!=0{G=au
goto g
}
if l4!=0{goto D
}
Fn11415(m,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto f
}
E:G=0
g:return G
h:R=0
goto l
i:P=I
Q=0
goto k
m:aa=0
goto q
n:Y=S
Z=0
goto p
r:aj=0
goto v
s:ah=ab
ai=0
goto u
w:at=0
goto A
x:ar=al
as=0
goto z
B:az=Fn11413(m,32)
a=m.M
aA=m.ExcPending
if aA==0{b=az
goto C
}
f:return 0
D:Fn38023(m,b)
a=m.M
goto E
}
func Fn11293(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,u,n,G,v,o,w,i,j,x,H,I,y,p,z,q int32
var k,l,A,J,r,K,B,C,L,D,E,b,s,e,N,O int32
var P,Q,R,S,T,U,f,V,W,X,Y,Z,c,g,aa,d int32
var F,ab,ac,t,ad,ae int64
_=ab
h=0
u= *(*int32)(unsafe.Add(a,_consts[99]))
F= *_i64(a,uint32(l0)+8)
if F==0{goto i
}
t=F
j:n= *_i32(a,uint32(u)+16)
G= *_i32(a,uint32(u)+12)
v= *_i32(a,uint32(n+(G|base.I32_wrap_i64(t))<<2))
if v== -1{goto k
}
o=v+n
w= *_i32(a,uint32(o)+24)
if w==l0{q=o
goto d
}
i=o
j=w
l:ad= *_i64(a,uint32(i)+16)
if ad!=t{goto c
}
if j==0{goto c
}
x= *_i32(a,uint32(j)+16)
H= *_i32(a,uint32(l0)+16)
if x!=H{goto c
}
I=Fn37983(m,j+20,l0+20,x)
a=m.M
if I==0{q=i
goto d
}
c:y= *_i32(a,uint32(i)+12)
if y== -1{goto m
}
p=y+n
z= *_i32(a,uint32(p)+24)
if z!=l0{i=p
j=z
goto l
}
q=p
d:k=q
e:if k!=0{goto n
}
E= *_i32(a,uint32(l0)+16)
if E&-2!=4{d=h
goto b
}
b=l0+20
s=int32(*_u8(a,uint32(b)))
if E==4{goto o
}
f=0
if s|32!=102{c=f
goto a
}
V=int32(*_u8(a,uint32(b)+1))
if V|32!=97{c=f
goto a
}
W=int32(*_u8(a,uint32(b)+2))
if W|32!=108{c=f
goto a
}
X=int32(*_u8(a,uint32(b)+3))
if X|32!=115{c=f
goto a
}
Y=int32(*_u8(a,uint32(b)+4))
if Y|32!=101{c=f
goto a
}
Z= *(*int32)(unsafe.Add(a,_consts[100]))
c=Z
a:g=c
f:if g==0{d=h
goto b
}
ae= *_i64(a,uint32(g))
aa= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l1)+8)=aa
*_i64(a,uint32(l1))=ae
d=1
b:return d
i:ab=Fn13772(m,l0)
a=m.M
ac= *_i64(a,uint32(l0)+8)
t=ac
goto j
k:k=0
goto e
m:k=0
goto e
n:l= *_i32(a,uint32(k))
A= *_i32(a,uint32(l)+12)
if A&5!=1{d=h
goto b
}
if A&2!=0{goto p
}
q:r= *_i32(a,uint32(l))
K= *_i32(a,uint32(l)+4)
B= *_i32(a,uint32(l)+8)
*_i32(a,uint32(l1)+8)=B
*_i32(a,uint32(l1)+4)=K
*_i32(a,uint32(l1))=r
C=1
if l2==0{d=C
goto b
}
if B&65280==0{d=C
goto b
}
L= *_i32(a,uint32(r))
D=1
*_i32(a,uint32(r))=L+D
return D
p:J=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if J&16!=0{d=h
goto b
}
goto q
o:e=0
switch s-78{case 0,32:goto r
default:c=e
goto a
case 6,38:}
g:R=int32(*_u8(a,uint32(b)+1))
if R|32!=114{c=e
goto a
}
S=int32(*_u8(a,uint32(b)+2))
if S|32!=117{c=e
goto a
}
T=int32(*_u8(a,uint32(b)+3))
if T|32!=101{c=e
goto a
}
U= *(*int32)(unsafe.Add(a,_consts[102]))
g=U
goto f
r:N=int32(*_u8(a,uint32(b)+1))
if N|32!=117{goto h
}
O=int32(*_u8(a,uint32(b)+2))
if O|32!=108{goto h
}
P=int32(*_u8(a,uint32(b)+3))
if P|32==108{Q= *(*int32)(unsafe.Add(a,_consts[103]))
g=Q
goto f
}
h:if s!=84{c=e
goto a
}
goto g
goto g
}
func Fn11442(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[104]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+80
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+52)
if c!=0{goto h
}
v=Fn11424(m,b,8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,80)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+52)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+76)
f=t^(u^(c+76))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11443(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[104]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+96
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+56)
if c!=0{goto h
}
v=Fn11424(m,b,9)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,96)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+56)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+92)
f=t^(u^(c+92))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11444(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[104]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+112
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+60)
if c!=0{goto h
}
v=Fn11424(m,b,10)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,112)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+60)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+108)
f=t^(u^(c+108))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11445(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[104]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+128
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+64)
if c!=0{goto h
}
v=Fn11424(m,b,11)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,128)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+64)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+124)
f=t^(u^(c+124))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11446(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[104]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+160
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+68)
if c!=0{goto h
}
v=Fn11424(m,b,12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,160)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+68)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+156)
f=t^(u^(c+156))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11447(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[104]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+192
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+72)
if c!=0{goto h
}
v=Fn11424(m,b,13)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,192)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+72)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+188)
f=t^(u^(c+188))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11448(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[104]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+224
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+76)
if c!=0{goto h
}
v=Fn11424(m,b,14)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,224)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+76)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+220)
f=t^(u^(c+220))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11449(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[104]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+256
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+80)
if c!=0{goto h
}
v=Fn11424(m,b,15)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,256)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+80)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+252)
f=t^(u^(c+252))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11450(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[104]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+320
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+84)
if c!=0{goto h
}
v=Fn11424(m,b,16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,320)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+84)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+316)
f=t^(u^(c+316))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11451(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[104]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+384
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+88)
if c!=0{goto h
}
v=Fn11424(m,b,17)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,384)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+88)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+380)
f=t^(u^(c+380))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11452(m*base.Module)int32{a:=m.M
var k,l,n,b,o,p,q,r,s,d,h,i,c,e,t,u int32
var f,j,v,w,x,g,y int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
b= *(*int32)(unsafe.Add(a,_consts[104]))
o= *_i32(a,uint32(b))
if o!=0{goto e
}
s= *_i32(a,uint32(b)+8)
d=s+1024
*_i32(a,uint32(b)+8)=d
h= *_i32(a,uint32(b)+12)
if uint32(d)<uint32(h){goto f
}
i=d
g: *_i32(a,uint32(b)+12)=i
c= *_i32(a,uint32(b)+112)
if c!=0{goto h
}
v=Fn11424(m,b,23)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=v
b:y=m.G0
m.G0=y+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:p= *_i32(a,uint32(b)+216)
q=m.T0[p].(func(*base.Module,int32)int32)(m,1024)
a=m.M
r=m.ExcPending
if r==0{g=q
goto b
}
a:return 0
f:i=h
goto g
i:Fn11412(m,9034478)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(c))
if e!=0{goto j
}
c: *_i32(a,uint32(b)+112)=e
g=c
goto b
j:t= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(c)+1020)
f=t^(u^(c+1020))
j=8
if e!=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f,j){goto i
}
goto c
goto c
}
func Fn11634(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64){a:=m.M
var h,i,j,c,k,l,d,b,n,e,f,o,p,q,r,s int32
var t,g,u int32
_,_=k,q
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
c=j-16
m.G0=c
k=28089396
l= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=l0
if l4==0{goto d
}
d=3
e: *_i32(a,uint32(c)+8)=d
b=Fn11462(m,(l3+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+16)=l3
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
e=b+20
if l3!=0{goto f
}
g:f=0
*_u8(a,uint32(l3+e))=uint8(f)
o= *_i32(a,uint32(l1)+20)
p= *_i32(a,uint32(o)+24)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,b,c,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=int32(*_u8(a,uint32(b)+4))
if s&64!=0{goto b
}
t= *_i32(a,uint32(b))
g=t-1
*_i32(a,uint32(b))=g
if g!=0{goto b
}
Fn11415(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[105]))=l
m.G0=c+16
return
c:base.Wasm_trap_unreachable()
for{}
d:d=2
goto e
a:return
f:base.MemoryCopy(m,e,l2,l3)
goto g
}
func Fn11635(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64){a:=m.M
var g,h,i,c,j,k,b,l,d,e,n,o,p,q,r,s int32
var f,t int32
_,_=j,p
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
c=i-16
m.G0=c
j=28089396
k= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=l0
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=l4
b=Fn11462(m,(l3+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+16)=l3
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
d=b+20
if l3!=0{goto d
}
e:e=0
*_u8(a,uint32(l3+d))=uint8(e)
n= *_i32(a,uint32(l1)+20)
o= *_i32(a,uint32(n)+24)
p=m.T0[o].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,b,c,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(b)+4))
if r&64!=0{goto b
}
s= *_i32(a,uint32(b))
f=s-1
*_i32(a,uint32(b))=f
if f!=0{goto b
}
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[105]))=k
m.G0=c+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:base.MemoryCopy(m,d,l2,l3)
goto e
}
func Fn11640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,h,i,b,j,c,d,k,l,e,n,o,p,q,r,s int32
var f,t,u int32
_=k
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
b=Fn11462(m,(l3+28)&-8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+16)=l3
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
c=b+20
if l3!=0{goto d
}
e:d=0
*_u8(a,uint32(l3+c))=uint8(d)
k=28089396
l= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=l0
if l4!=0{goto f
}
e=d
g:n= *_i32(a,uint32(l1)+20)
o= *_i32(a,uint32(n)+20)
p=m.T0[o].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,b,e,0,l5)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[105]))=l
r=int32(*_u8(a,uint32(b)+4))
if r&64!=0{goto b
}
s= *_i32(a,uint32(b))
f=s-1
*_i32(a,uint32(b))=f
if f!=0{goto b
}
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:u=m.G0
m.G0=u+32
return p
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:base.MemoryCopy(m,c,l2,l3)
goto e
f:e=3
goto g
}
func Fn11654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var j,d,g,e,h,i,f,c,k,b,l,n int32
j=l0
d= *(*int32)(unsafe.Add(a,_consts[106]))
g= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(d))
if 48<=uint32(g-e){goto a
}
h=64
i=g-d
if uint32(i)<=uint32(h){goto b
}
f=i
c:c=Fn11462(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
*_i32(a,uint32(c)+8)=d
*(*int32)(unsafe.Add(a,_consts[106]))=c
*_i32(a,uint32(c)+4)=c+f
*_i32(a,uint32(c))=c- -64
b=c+16
e: *_i32(a,uint32(b)+4)=l2
l=0
*_u16(a,uint32(b)+2)=uint16(l)
*_u16(a,uint32(b))=uint16(j)
*_i32(a,uint32(b)+40)=l9
*_i32(a,uint32(b)+36)=l8
*_i32(a,uint32(b)+32)=l7
*_i32(a,uint32(b)+28)=l6
*_i32(a,uint32(b)+24)=l5
*_i32(a,uint32(b)+20)=l4
*_i32(a,uint32(b)+16)=l3
*_i32(a,uint32(b)+12)=l1
n= *(*int32)(unsafe.Add(a,_consts[107]))
*_i32(a,uint32(b)+8)=n
return b
a: *_i32(a,uint32(d))=e+48
b=e
goto e
b:f=h
goto c
d:return 0
}
func Fn11728(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,i,j,d,k,e,l,n,o,b,p,q,r,f,s int32
var g,t int32
var u int64
h=m.G0
c=h-16
m.G0=c
i= *_i32(a,uint32(l0)+28)
if i!=0{goto d
}
d= *_i32(a,uint32(l0)+32)
if d==0{goto c
}
k=int32(*_u8(a,uint32(d)+26))
if k&1==0{goto c
}
e=0
Fn13876(m,e,8449048,e)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:m.G0=c+16
return
d:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{goto a
}
b:return
c:n= *(*int32)(unsafe.Add(a,_consts[91]))
o=int32(*_u8(a,uint32(n)+27))
if o&2==0{u=int64(*_u32(a,uint32(d)+28))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=u
goto a
}
b=Fn12010(m)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+4)=b+20
*_i32(a,uint32(c))=q
Fn13876(m,0,8409371,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
f= *_i32(a,uint32(b)+4)
if f&64!=0{goto a
}
s= *_i32(a,uint32(b))
g=s-1
*_i32(a,uint32(b))=g
if g!=0{goto a
}
if f&128!=0{goto e
}
Fn11415(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
e:Fn38023(m,b)
a=m.M
goto a
}
func Fn11754(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,A,B,C,k,D,E,F,G,e,l,f,H,n,g int32
var o,b,c,p,I,J,q,h,r,i,d,s,K,L,N,t int32
var u,O,P,Q,R,v,w,S int32
var x,T,U,j,V int64
_=T
y=m.G0
z=m.G4
if y-z<65536{goto h
}
A=m.G0
m.G0=A-32
B=int32(*_u8(a,uint32(l1)+8))
switch B-6{case 0:goto i
default:case 2:goto j
}
Fn11508(m,1,34,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:S=m.G0
m.G0=S+32
return
h:base.Wasm_trap_unreachable()
for{}
d:l=e+104
x= *_i64(a,uint32(l2)+8)
if x==0{goto k
}
j=x
l:f= *_i32(a,uint32(l)+16)
H= *_i32(a,uint32(l)+12)
n= *_i32(a,uint32(f+(H|base.I32_wrap_i64(j))<<2))
if n== -1{goto m
}
g=n+f
o= *_i32(a,uint32(g)+24)
if o==l2{i=g
goto e
}
b=g
c=o
n:V= *_i64(a,uint32(b)+16)
if V!=j{goto c
}
if c==0{goto c
}
p= *_i32(a,uint32(c)+16)
I= *_i32(a,uint32(l2)+16)
if p!=I{goto c
}
J=Fn37983(m,c+20,l2+20,p)
a=m.M
if J==0{i=b
goto e
}
c:q= *_i32(a,uint32(b)+12)
if q== -1{goto o
}
h=q+f
r= *_i32(a,uint32(h)+24)
if r!=l2{b=h
c=r
goto n
}
i=h
e:d=i
f:if d==0{goto g
}
s= *_i32(a,uint32(d))
K=int32(*_u8(a,uint32(s)+4))
if K&4!=0{goto p
}
q: *_i32(a,uint32(l0)+8)=3
goto b
j:F= *_i32(a,uint32(l1))
G= *_i32(a,uint32(F)+16)
e=G
goto d
i:C= *_i32(a,uint32(l1))
k=Fn12028(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if k!=0{e=k
goto d
}
*_i32(a,uint32(l0)+8)=2
goto b
a:return
g:N=int32(*_u8(a,uint32(l1)+8))
if N==8{goto r
}
w=2
s: *_i32(a,uint32(l0)+8)=w
goto b
k:T=Fn13772(m,l2)
a=m.M
U= *_i64(a,uint32(l2)+8)
j=U
goto l
m:d=0
goto f
o:d=0
goto f
p:L= *_i32(a,uint32(s)+20)
if L!=e{goto g
}
goto q
r:t=2
u= *_i32(a,uint32(l1))
O= *_i32(a,uint32(u)+20)
P= *_i32(a,uint32(O)+40)
Q=m.T0[P].(func(*base.Module,int32,int32,int32,int32)int32)(m,u,l2,t,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto t
}
v=t
u:w=v
goto s
t:v=3
goto u
}
func Fn12042(m*base.Module,l0 int32){a:=m.M
var p,q,i,A,b,e,r,d,j,B,s,k,t,f,g,u int32
var C,D,v,l,w,n,c,o,E,F,G,H,I,h,x,y int32
var z,J,K,L int64
p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(p)+60)
if q!=0{goto e
}
f:return
e:i= *_i32(a,uint32(l0)+36)
A= *_i32(a,uint32(p)+80)
b=l0+48
e=A
r=q<<2
g:d= *_i32(a,uint32(e))
j= *_i32(a,uint32(i)+16)
B= *_i32(a,uint32(i)+12)
z= *_i64(a,uint32(d)+8)
s= *_i32(a,uint32(j+(B|base.I32_wrap_i64(z))<<2))
if s== -1{goto h
}
k=s+j
t= *_i32(a,uint32(k)+24)
if t==d{n=k
goto b
}
f=k
g=t
i:J= *_i64(a,uint32(f)+16)
if J!=z{goto a
}
if g==0{goto a
}
u= *_i32(a,uint32(g)+16)
C= *_i32(a,uint32(d)+16)
if u!=C{goto a
}
D=Fn37983(m,g+20,d+20,u)
a=m.M
if D==0{n=f
goto b
}
a:v= *_i32(a,uint32(f)+12)
if v== -1{goto j
}
l=v+j
w= *_i32(a,uint32(l)+24)
if w!=d{f=l
g=w
goto i
}
n=l
b:c=n
c:if c!=0{goto k
}
*_i32(a,uint32(b+8))=0
G= *_i32(a,uint32(e))
H=Fn13285(m,i,G,b)
a=m.M
I=m.ExcPending
if I!=0{goto l
}
h=H
d: *_i32(a,uint32(h)+8)=12
*_i32(a,uint32(h))=b
x=4
y=r-x
if y!=0{b=b+16
e=e+x
r=y
goto g
}
goto f
h:c=0
goto c
j:c=0
goto c
k:o= *_i32(a,uint32(c))
E=int32(*_u8(a,uint32(c)+8))
if E!=12{L= *_i64(a,uint32(c)+4)
*_i64(a,uint32(b+4))=L
*_i32(a,uint32(b))=o
h=c
goto d
}
K= *_i64(a,uint32(o))
F= *_i32(a,uint32(o)+8)
*_i32(a,uint32(b+8))=F
*_i64(a,uint32(b))=K
h=c
goto d
l:return
}
func Fn12056(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,g,h,c,d,s,t,e,u,v,i,j,k,f,l int32
var n,o,w,x,y,z,p,q,A int32
r=m.G0
b=r-32
m.G0=b
g= *(*int32)(unsafe.Add(a,_consts[105]))
if g==0{goto b
}
f=g
c:l= *_i32(a,uint32(l0)+4)
if l&4096==0{goto d
}
o=9516104
e:w= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(l0)+20)
y= *_i32(a,uint32(x)+4)
if f==0{goto f
}
z= *_i32(a,uint32(f)+4)
p=9606436
q=z+20
g: *_i32(a,uint32(b+20))=q
*_i32(a,uint32(b+16))=p
*_i32(a,uint32(b)+12)=w
*_i32(a,uint32(b)+8)=y
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=l1
Fn13876(m,0,8606570,b)
a=m.M
A=m.ExcPending
if A!=0{goto h
}
m.G0=b+32
return
b:h= *(*int32)(unsafe.Add(a,_consts[91]))
if h==0{goto a
}
c=h
i:d= *_i32(a,uint32(c)+16)
s=int32(*_u8(a,uint32(c)+24))
if s==8{goto j
}
if d!=0{j=d
goto k
}
e= *_i32(a,uint32(c)+12)
if e!=0{goto l
}
m:i= *_i32(a,uint32(c)+32)
if i!=0{c=i
goto i
}
a:j=0
k:k=j
n:f=k
goto c
j:t= *_i32(a,uint32(d)+16)
k=t
goto n
l:u=int32(*_u8(a,uint32(e)))
if u!=1{goto a
}
v= *_i32(a,uint32(e)+12)
if v!=0{goto a
}
goto m
d:if l&128!=0{goto o
}
n=9516117
p:o=n
goto e
o:n=8407471
goto p
f:p=8925341
q=9844351
goto g
h:return
}
func Fn12543(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,c,d,n,o,e,g,h,p,f,q,r,b,i,s,t int32
var u,v,w,j,x,y,z,k,A,B int32
_=u
*_i32(a,uint32(l0))=l1
l= *_i32(a,uint32(l1)+4)
c=l0+l
d=int32(*_u8(a,uint32(c)+8))
if d!=6{goto d
}
h=c
e:p= *_i32(a,uint32(h))
b=0
i=p
f:s=int32(*_u8(a,uint32(l1)+16))
if s&10!=0{goto g
}
t=int32(*_u8(a,uint32(l0)+26))
if t&16==0{goto h
}
c:w= *_i32(a,uint32(l0)+36)
j=w
i:Fn13310(m,j,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b==0{goto b
}
y=int32(*_u8(a,uint32(b)+4))
if y&64!=0{goto b
}
z= *_i32(a,uint32(b))
k=z-1
*_i32(a,uint32(b))=k
if k!=0{goto b
}
Fn11415(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:B= *_i32(a,uint32(l0))
return B+28
j:f=Fn13649(m,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if f!=0{b=f
i=f
goto f
}
r= *_i32(a,uint32(l0))
return r
d:if d==0{goto k
}
e=c
g=d
l:if g&255!=6{goto j
}
h=e
goto e
k:Fn12084(m,l0)
a=m.M
n=m.ExcPending
if n==0{o=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
e=28089048
g=o
goto l
}
a:return 0
g:j=28089216
goto i
h:u=Fn12041(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
goto c
}
func Fn12601(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,n,g,o,p,q,h,r,d,s,i,t,b,u int32
var e,f,v,j,w,x,y int32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+4)
c=l0+k
l=int32(*_u8(a,uint32(c)+8))
if l==12{goto d
}
g=c
e:o= *_i32(a,uint32(l1)+8)
Fn12598(m,g,l0+o,8,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+4)
h=l0+q
r=int32(*_u8(a,uint32(h)+9))
if r==0{goto b
}
d= *_i32(a,uint32(h))
s= *_i32(a,uint32(d))
i=s-1
*_i32(a,uint32(d))=i
if i!=0{goto b
}
t= *_i32(a,uint32(l1)+12)
b=l0+t
u=int32(*_u8(a,uint32(b)+8))
if u!=12{goto c
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e))
v= *_i32(a,uint32(e)+4)
j= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=f
if j&65280==0{goto c
}
w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
c:Fn13802(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l0))
return y+28
d:n= *_i32(a,uint32(c))
g=n
goto e
a:return 0
}
func Fn12622(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,n,g,o,p,q,h,r,d,s,i,t,b,u int32
var e,f,v,j,w,x,y int32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+4)
c=l0+k
l=int32(*_u8(a,uint32(c)+8))
if l==12{goto d
}
g=c
e:o= *_i32(a,uint32(l1)+8)
Fn12619(m,g,l0+o,8,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+4)
h=l0+q
r=int32(*_u8(a,uint32(h)+9))
if r==0{goto b
}
d= *_i32(a,uint32(h))
s= *_i32(a,uint32(d))
i=s-1
*_i32(a,uint32(d))=i
if i!=0{goto b
}
t= *_i32(a,uint32(l1)+12)
b=l0+t
u=int32(*_u8(a,uint32(b)+8))
if u!=12{goto c
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e))
v= *_i32(a,uint32(e)+4)
j= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=f
if j&65280==0{goto c
}
w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
c:Fn13802(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l0))
return y+28
d:n= *_i32(a,uint32(c))
g=n
goto e
a:return 0
}
func Fn12702(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,c,l,n,g,o,p,q,h,r,d,s,i,t,b,u int32
var e,f,v,j,w,x,y int32
*_i32(a,uint32(l0))=l1
k= *_i32(a,uint32(l1)+4)
c=l0+k
l=int32(*_u8(a,uint32(c)+8))
if l==12{goto d
}
g=c
e:o= *_i32(a,uint32(l1)+8)
Fn12700(m,g,l0+o,8,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1)+4)
h=l0+q
r=int32(*_u8(a,uint32(h)+9))
if r==0{goto b
}
d= *_i32(a,uint32(h))
s= *_i32(a,uint32(d))
i=s-1
*_i32(a,uint32(d))=i
if i!=0{goto b
}
t= *_i32(a,uint32(l1)+12)
b=l0+t
u=int32(*_u8(a,uint32(b)+8))
if u!=12{goto c
}
e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e))
v= *_i32(a,uint32(e)+4)
j= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=f
if j&65280==0{goto c
}
w= *_i32(a,uint32(f))
*_i32(a,uint32(f))=w+1
c:Fn13802(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l0))
return y+28
d:n= *_i32(a,uint32(c))
g=n
goto e
a:return 0
}
func Fn12848(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,c,k,f,l,n,d,o,p,b,q,r,s,t int32
var e,u,v,g,w,x,y,z int32
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(k))
l= *_i32(a,uint32(l0)+40)
n= *_i32(a,uint32(l1)+16)
d=l+n
o= *_i32(a,uint32(c)+20)
p= *_i32(a,uint32(o)+36)
b=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,f,2,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b!=0{goto d
}
Fn12845(m,c,f,d,l1,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:y= *_i32(a,uint32(l0))
z=m.G0
m.G0=z+32
return y+28
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:r=int32(*_u8(a,uint32(b)+8))
if r==15{goto e
}
e= *_i32(a,uint32(d)+8)
if e==0{goto f
}
v= *_i32(a,uint32(e)+28)
if v&33554431!=0{goto g
}
g=0
h:Fn12419(m,b,g,l1,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
e:s=int32(*_u8(a,uint32(l1)+27))
if s==0{goto b
}
t= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+t)+8)=1
goto b
f:Fn12419(m,b,0,l1,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
g:g=e
goto h
}
func Fn12874(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,d,l,b,n,c,o,p,e,q,r,f,g,s,h,i int32
var j int32
var t,u int64
k= *_i32(a,uint32(l1)+4)
d=l0+k
l=int32(*_u8(a,uint32(d)+8))
if l==12{goto a
}
s= *_i32(a,uint32(d)+8)
h= *_i32(a,uint32(l1)+12)
u= *_i64(a,uint32(d))
*_i64(a,uint32(l0+h))=u
i=h
j=s
b: *_i32(a,uint32(l0+i)+8)=j
return l1+28
a:b= *_i32(a,uint32(d))
n=int32(*_u8(a,uint32(b)+8))
if n!=10{goto c
}
e= *_i32(a,uint32(b))
q= *_i32(a,uint32(e))
*_i32(a,uint32(e))=q+1
r= *_i32(a,uint32(b))
f=r
d:g= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+g))=f
i=g
j=778
goto b
c:c=Fn11437(m)
a=m.M
o=m.ExcPending
if o==0{*_i64(a,uint32(c))=111669149698
t= *_i64(a,uint32(b))
p= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+24)=0
*_i32(a,uint32(c)+16)=p
*_i64(a,uint32(c)+8)=t
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=c
f=c
goto d
}
return 0
}
func Fn13258(m*base.Module,l0 int32)int32{a:=m.M
var f,c,b,g,d,h,i,e int32
f=m.G0
c=f-16
m.G0=c
b=Fn11474(m,56)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto b
}
c:e=0
d:m.G0=c+16
return e
a:return 0
b: *_i32(a,uint32(b)+48)=501
*_i64(a,uint32(b)+40)=int64(-9223372036854775807-1)
*_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+16)=23707240
*_i64(a,uint32(b)+8)= -8589934584
*_i64(a,uint32(b))=30064771073
if 9<=uint32(l0){goto e
}
d=8
f: *_i32(a,uint32(b)+28)=d
e=b
goto d
g: *_i64(a,uint32(c)+4)=137438953504
*_i32(a,uint32(c))=l0
Fn11410(m,1,9514060,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+28)=0
Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto c
e:if 33554432<uint32(l0){goto g
}
d=int32(2)<<(uint(base.I32_clz(l0-1)^31)%32)
goto f
}
func Fn13265(m*base.Module,l0 int32){a:=m.M
var d,i,j,k,b,l,n,o,p,f,g,e,h int32
var c int64
d= *_i32(a,uint32(l0)+28)
i=int32(*_u8(a,uint32(l0)+4))
if i&128!=0{goto b
}
if d==8{goto c
}
o=Fn11462(m,d*40)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=o
d:g=0-d<<1
*_i32(a,uint32(l0)+12)=g
*_i32(a,uint32(l0)+8)=16
e=d<<3
h=f+e
*_i32(a,uint32(l0)+16)=h
if e!=0{goto e
}
f:return
b:j=Fn11413(m,d*40)
a=m.M
k=m.ExcPending
if k==0{f=j
goto d
}
a:return
c:b=Fn11450(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+12)= -16
n=16
*_u8(a,uint32(l0)+8)=uint8(n)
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
return
e:base.MemoryFill(m,h+g<<2,int32(255),e)
goto f
}
func Fn13343(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,e,j,k,l,f,s,n,o,p,t,b int32
var q,g,r,h,d int64
c=0
i=int32(*_u8(a,uint32(l0)))
e=base.B2i32(i==45)
j=l0+e
q=int64(*_i8(a,uint32(j)))
if base.B2i32(1<uint32(l1))&base.B2i32(q==48)!=0{b=c
goto a
}
if 19<l1-e{b=c
goto a
}
g=q-48
*_i64(a,uint32(l2))=g
if i==45{goto b
}
k=1
c:if l1!=k{goto d
}
d=g
e:t=int32(*_u8(a,uint32(l0)))
if t==45{goto f
}
if d<0{b=c
goto a
}
g:b=1
a:return b
b:k=2
goto c
d:l=e^ -1+l1
r=g
f=j+1
h:s=int32(*_u8(a,uint32(f)))
n=s-48
if 9<uint32(n&255){b=c
goto a
}
h=r*10+base.I64_extend_i32_u(n)&255
*_i64(a,uint32(l2))=h
o=1
p=l-o
if p!=0{l=p
r=h
f=f+o
goto h
}
d=h
goto e
f:if d-1<0{b=c
goto a
}
*_i64(a,uint32(l2))=0-d
goto g
}
func Fn13398(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,i,b,j,k,c,l,d,e,n,o,f,p,g int32
_=l
h=l1
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=l3
*(*int32)(unsafe.Add(a,_consts[109]))=b+8
if 3<=uint32(l2){goto b
}
k=Fn37997(m,l0)
a=m.M
*(*int32)(unsafe.Add(a,_consts[111]))=l2
*(*int64)(unsafe.Add(a,_consts[112]))=4294967296
c=0
*(*int32)(unsafe.Add(a,_consts[113]))=c
l=28093456
*(*int32)(unsafe.Add(a,_consts[114]))=c
*(*int64)(unsafe.Add(a,_consts[115]))=0
*(*int32)(unsafe.Add(a,_consts[116]))=4
*(*int32)(unsafe.Add(a,_consts[117]))=l0
d=0
*(*int32)(unsafe.Add(a,_consts[118]))=d
*(*int32)(unsafe.Add(a,_consts[119]))=l0+k
*(*int32)(unsafe.Add(a,_consts[120]))=l0
e=d
c:if e!= -1{goto d
}
g= -1
e:m.G0=b+16
return g
b:Fn13870(m,2,8970961,0)
a=m.M
j=m.ExcPending
if j==0{e= -1
goto c
}
a:return 0
d: *(*uint8)(unsafe.Add(a,_consts[110]))=uint8(h)
n=Fn13391(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto f
}
f=0
g:Fn13399(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
g=f
goto e
f:f= -1
goto g
}
func Fn13441(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,j,k,l,b,n,o,h,p,c,q,r,i,d,e,s int32
var t,u,v,w,x,y,f,z int32
_=v
g=0
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
b=l-32
m.G0=b
n= *_i32(a,uint32(l0)+284)
o= *_i32(a,uint32(n))
h= *_i32(a,uint32(l1))
p= *_i32(a,uint32(h)+16)
c=0
Fn12023(m,o,h,p,b+16,c,c,c,c)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(b)+24))
if r!=8{goto b
}
i= *_i32(a,uint32(b)+16)
d= *_i32(a,uint32(i)+16)
if d==0{goto b
}
e= *_i32(a,uint32(d)+296)
if e==0{goto b
}
if e!=9846{goto c
}
s= *_i32(a,uint32(l1))
if i!=s{goto c
}
b:t= *(*int32)(unsafe.Add(a,_consts[63]))
if t!=0{f=g
goto d
}
u= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b))=u
v=Fn11991(m,0,0,8642071,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=g
d:Fn13803(m,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
m.G0=b+32
return f
e:base.Wasm_trap_unreachable()
for{}
a:return 0
c:x=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,d,b+16,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=x
goto d
}
func Fn13454(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,c,n,o,h,i,p,e,f,j,q,k,r,s,g int32
var t,u,v,w,x,y,z,A,d int32
l=m.G0
b=l-32
m.G0=b
c= *_i32(a,uint32(l1)+8)
if c==0{goto b
}
n= *_i32(a,uint32(c)+304)
if n==0{goto d
}
e:h= *(*int32)(unsafe.Add(a,_consts[121]))
i= *_i32(a,uint32(c)+312)
if i==0{goto f
}
p= *_i32(a,uint32(c)+328)
e=p
f=i-1
g:j= *_i32(a,uint32(e))
q=base.B2i32(j==h)
if j==h{goto h
}
if f!=0{e=e+4
f=f-1
goto g
}
h:k=q
i:if k==0{d= -1
goto a
}
b:r= *_i32(a,uint32(l1)+304)
if r==0{goto j
}
k:s= *_i32(a,uint32(l1)+308)
if s==0{goto l
}
m:g=0
t=int32(*_u8(a,uint32(l1)+16))
if t&64!=0{d=g
goto a
}
u= *_i32(a,uint32(l1)+272)
if u!=0{goto n
}
o:w= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+16)=w
Fn13870(m,8192,9511893,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
y= *(*int32)(unsafe.Add(a,_consts[63]))
if y==0{d=g
goto a
}
z= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b))=z
Fn11993(m,8950539,b)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
a:m.G0=b+32
return d
d:o= *_i32(a,uint32(c)+308)
if o==0{goto b
}
goto e
f:k=0
goto i
j: *_i32(a,uint32(l1)+304)=9855
goto k
l: *_i32(a,uint32(l1)+308)=9856
goto m
n:v= *_i32(a,uint32(l1)+276)
if v!=0{d=g
goto a
}
goto o
c:return 0
}
func Fn13514(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,c,b,h,e,i,d,j,k,l,n,o,f int32
g=m.G0
c=g-16
m.G0=c
b=Fn11413(m,(l1+28)&-8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+16)=l1
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
e=b+20
if l1!=0{goto c
}
d:i=0
*_u8(a,uint32(l1+e))=uint8(i)
d=Fn38022(m,24)
a=m.M
*_i32(a,uint32(d)+20)=l2
*_i32(a,uint32(d)+16)=l3
*_i64(a,uint32(d)+8)= -1
*_i64(a,uint32(d))=657129996289
*_i32(a,uint32(c)+8)=265
*_i32(a,uint32(c))=d
j=Fn13286(m,28089568,b,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(j))
n=int32(*_u8(a,uint32(b)+4))
if n&64!=0{goto b
}
o= *_i32(a,uint32(b))
f=o-1
*_i32(a,uint32(b))=f
if f!=0{goto b
}
Fn38023(m,b)
a=m.M
b:m.G0=c+16
return l
a:return 0
c:base.MemoryCopy(m,e,l0,l1)
goto d
}
func Fn13691(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,u,c,v,w,d,e,f,x,n,g,h,i,o,p,q int32
var j,r,k,s,t,y,z,A,B,b int32
var C,D int64
var E,F float64
l=int32(*_u8(a,uint32(l0)+8))
u=int32(*_u8(a,uint32(l1)+8))
if l!=u{b=0
goto a
}
c=1
switch l-c{case 0,1,2:b=c
goto a
case 3:goto c
case 4:goto d
case 5:goto e
case 6:goto f
case 7:goto g
case 8:goto h
default:}
b=0
a:return b
g:A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(l1))
return base.B2i32(A==B)
f:s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l1))
if s==t{b=c
goto a
}
y=Fn13342(m,s,t,9927,1)
a=m.M
z=m.ExcPending
if z!=0{goto i
}
return base.B2i32(y==0)
e:d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1))
if d==e{b=c
goto a
}
f= *_i32(a,uint32(d)+16)
x= *_i32(a,uint32(e)+16)
if f!=x{b=0
goto a
}
n=20
g=0
if f==g{k=g
goto b
}
h=d+n
i=e+n
o=f
j:p=int32(*_u8(a,uint32(h)))
q=int32(*_u8(a,uint32(i)))
if p==q{goto k
}
k=p-q
b:return base.B2i32(k==0)
d:E= *_f64(a,uint32(l0))
F= *_f64(a,uint32(l1))
return base.F64_eq(E,F)
h:v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l1))
return base.B2i32(v==w)
c:C= *_i64(a,uint32(l0))
D= *_i64(a,uint32(l1))
return base.B2i32(C==D)
k:j=1
r=o-j
if r!=0{h=h+j
i=i+j
o=r
goto j
}
k=g
goto b
i:return 0
}
func Fn13816(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,c,i,j,d,k,l,e,n,f,o,p,q,r int32
var s int32
_,_,_=k,p,r
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=h|128
c=Fn13305(m,28090328,base.I64_extend_i32_u(int32(uint32(l0)>>3)))
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*_u8(a,uint32(c)+8))
if j==1{goto c
}
d= *_i32(a,uint32(c))
if d&3==2{goto d
}
e=Fn11440(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f=0
Fn13253(m,e,f,f,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=d
p=Fn13300(m,e,base.I64_extend_i32_u(d),b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l1
r=Fn13300(m,e,base.I64_extend_i32_u(l1),b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=e|2
b:m.G0=b+16
return
a:return
c: *_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=l1
goto b
d: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l1
k=Fn13300(m,d&-4,base.I64_extend_i32_u(l1),b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn13877(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var I,e,n,o,J,p,q,K,L,N,r,b,O,P,f,g int32
var Q,s,h,i,j,t,u,v,k,w,l,x,R,y,z,S int32
var A,B,T,U,V,C,c,W,D,E,X,F,G,Y,Z,aa int32
var H,d,ab int32
I=m.G0
e=I-48
m.G0=e
switch l2-3{case 0:goto h
default:case 2:goto i
}
D=int32(*_u8(a,uint32(l1)+8))
if D==10{goto j
}
F=l1
G=D
k:switch G&255-2{case 0,1,16:goto l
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
case 17:goto x
default:H=8793884
}
y:d=H
a: *_i32(a,uint32(e)+4)=l0
*_i32(a,uint32(e))=d
Fn13878(m,9202203,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto d
}
e:m.G0=e+48
return
i:P= *(*int32)(unsafe.Add(a,_consts[122]))
f= *_i32(a,uint32(P)+120)
if f!=l0{goto z
}
A:x=0
Fn13876(m,x,8541829,x)
a=m.M
R=m.ExcPending
if R!=0{goto d
}
goto e
h:n=int32(*_u8(a,uint32(l1)+8))
if n==10{goto B
}
p=l1
q=n
C:switch q&255-2{case 0,1,16:goto D
case 2:goto E
case 3:goto F
case 4:goto G
case 5:goto H
case 6:goto I
case 7:goto J
case 8,9,13,15:goto K
case 10:goto L
case 11:goto M
case 12:goto N
case 14:goto O
case 17:goto P
default:r=8793884
}
Q:b=r
b: *_i32(a,uint32(e)+16)=b
Fn13878(m,8394744,e+16)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
goto e
D:r=8787396
goto Q
K:base.Wasm_trap_unreachable()
for{}
P:b=8524527
goto b
O:b=9023364
goto b
N:b=9017202
goto b
H:b=8423666
goto b
M:b=8952703
goto b
L:b=8952984
goto b
J:b=8987399
goto b
G:b=8850815
goto b
F:b=8524692
goto b
E:b=8482294
goto b
I:K= *_i32(a,uint32(p))
L= *_i32(a,uint32(K)+16)
N= *_i32(a,uint32(L)+4)
b=N+20
goto b
B:o= *_i32(a,uint32(l1))
J=int32(*_u8(a,uint32(o)+16))
p=o+8
q=J
goto C
d:return
f:y=int32(*_u8(a,uint32(l1)+8))
if y==10{goto R
}
A=l1
B=y
S:switch B&255-2{case 0,1,16:goto T
case 2:goto U
case 3:goto V
case 4:goto W
case 5:goto X
case 6:goto Y
case 7:goto Z
case 8,9,13,15:goto aa
case 10:goto ab
case 11:goto ac
case 12:goto ad
case 14:goto ae
case 17:goto af
default:C=8793884
}
ag:c=C
c: *_i32(a,uint32(e)+36)=l0
*_i32(a,uint32(e)+32)=c
Fn13878(m,9202165,e+32)
a=m.M
W=m.ExcPending
if W!=0{goto d
}
goto e
z:g= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(f)+16)
if g!=Q{goto f
}
s=20
h=0
if g==h{l=h
goto g
}
i=l0+s
j=f+s
t=g
ah:u=int32(*_u8(a,uint32(i)))
v=int32(*_u8(a,uint32(j)))
if u==v{goto ai
}
l=u-v
g:if l!=0{goto f
}
goto A
ai:k=1
w=t-k
if w!=0{i=i+k
j=j+k
t=w
goto ah
}
l=h
goto g
T:C=8787396
goto ag
aa:base.Wasm_trap_unreachable()
for{}
af:c=8524527
goto c
ae:c=9023364
goto c
ad:c=9017202
goto c
X:c=8423666
goto c
ac:c=8952703
goto c
ab:c=8952984
goto c
Z:c=8987399
goto c
W:c=8850815
goto c
V:c=8524692
goto c
U:c=8482294
goto c
Y:T= *_i32(a,uint32(A))
U= *_i32(a,uint32(T)+16)
V= *_i32(a,uint32(U)+4)
c=V+20
goto c
R:z= *_i32(a,uint32(l1))
S=int32(*_u8(a,uint32(z)+16))
A=z+8
B=S
goto S
l:H=8787396
goto y
s:base.Wasm_trap_unreachable()
for{}
x:d=8524527
goto a
w:d=9023364
goto a
v:d=9017202
goto a
p:d=8423666
goto a
u:d=8952703
goto a
t:d=8952984
goto a
r:d=8987399
goto a
o:d=8850815
goto a
n:d=8524692
goto a
m:d=8482294
goto a
q:Y= *_i32(a,uint32(F))
Z= *_i32(a,uint32(Y)+16)
aa= *_i32(a,uint32(Z)+4)
d=aa+20
goto a
j:E= *_i32(a,uint32(l1))
X=int32(*_u8(a,uint32(E)+16))
F=E+8
G=X
goto k
}
func Fn14024(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,b,n,h,i,j,o,e,c,p,q,f,r,s,k,g int32
var t,u,v,w,x,d int32
_=t
l=m.G0
b=l-528
m.G0=b
if l0<0{goto e
}
n= *(*int32)(unsafe.Add(a,_consts[123]))
if n<=l0{goto f
}
h= *(*int32)(unsafe.Add(a,_consts[124]))
if h==0{goto g
}
i=h+l0*20
j= *_i32(a,uint32(i))
if 0<=j{e=j
goto c
}
o=int32(*_u8(a,uint32(i)+8))
if o!=1{e=l0
goto c
}
*(*int32)(unsafe.Add(a,_consts[16]))=8
e= -1
c:c=e
a:if c<0{goto h
}
p= *(*int32)(unsafe.Add(a,_consts[125]))
if p<=c{goto d
}
q= *(*int32)(unsafe.Add(a,_consts[126]))
f=q+c*12
r=int32(*_u8(a,uint32(f)))
if r!=1{goto d
}
s=int32(*_u8(a,uint32(f)+2))
if s!=1{goto i
}
d: *(*int32)(unsafe.Add(a,_consts[16]))=57
d= -1
b:m.G0=b+528
return d
e:c=l0
goto a
f:c=l0
goto a
g:c=l0
goto a
h:d= -1
goto b
i:k=0
*_i32(a,uint32(b)+12)=k
g=m.Gophper.Sock_name(m,c,l1,b+16,int32(511),b+12)
a=m.M
if g!=0{goto j
}
v= *_i32(a,uint32(b)+12)
w= *_i32(a,uint32(f)+4)
Fn14027(m,b+16,v,w,l2,l3)
a=m.M
x=m.ExcPending
if x!=0{goto k
}
d=k
goto b
j:if g==27{goto l
}
m: *(*int32)(unsafe.Add(a,_consts[16]))=g
d= -1
goto b
l:t=Fn14117(m)
a=m.M
u=m.ExcPending
if u==0{goto m
}
k:return 0
}
func Fn14111(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,y,b,j,z,k,l,n,A,d,o,p,q,B,e,f int32
var r,s,g,t,C,D,u,h,E,F,i,v,G,w,x int32
_=z
c=0
y=m.G0
b=y-8208
m.G0=b
j= *(*int32)(unsafe.Add(a,_consts[123]))
z=base.B2i32(l0<c)
if l0<c{goto d
}
if j<=l0{goto d
}
k= *(*int32)(unsafe.Add(a,_consts[124]))
if k==0{goto f
}
l=k+l0*20
n= *_i32(a,uint32(l))
if 0<=n{d=n
goto b
}
A=int32(*_u8(a,uint32(l)+8))
if A!=1{d=l0
goto b
}
*(*int32)(unsafe.Add(a,_consts[16]))=8
f=0
g:if f==0{goto h
}
r=int32(*_u8(a,uint32(f)))
if r!=47{goto i
}
i=f
j:v=0
G=Fn37997(m,i)
a=m.M
w=m.Gophper.Path_chown(m,i,G,l1,l2,int32(1))
a=m.M
if w==v{x=v
goto k
}
*(*int32)(unsafe.Add(a,_consts[16]))=w
c:x= -1
k:m.G0=b+8208
return x
a:f=e
goto g
b:if j<=d{e=c
goto a
}
o= *(*int32)(unsafe.Add(a,_consts[124]))
if o==0{e=c
goto a
}
p=o+d*20
q= *_i32(a,uint32(p)+12)
if q==0{e=c
goto a
}
B= *_i32(a,uint32(p)+16)
*_i32(a,uint32(b+12))=B
e=q
goto a
d:if l0<c{e=c
goto a
}
d=l0
goto b
f:d=l0
goto b
h: *(*int32)(unsafe.Add(a,_consts[16]))=8
goto c
i:if r==0{goto l
}
s=b+4112
g= *(*int32)(unsafe.Add(a,_consts[127]))
if s==0{goto m
}
C=Fn37997(m,g)
a=m.M
if 4096<uint32(C+1){goto n
}
D=Fn37991(m,s,g)
a=m.M
u=D
o:h=u
e:if h==0{goto c
}
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=b+4112
E=Fn37958(m,b+16,4096,8609615,b)
a=m.M
F=m.ExcPending
if F!=0{goto p
}
if 4096<=uint32(E){goto q
}
i=b+16
goto j
l: *(*int32)(unsafe.Add(a,_consts[16]))=44
goto c
m:t=Fn37993(m,g)
a=m.M
if t!=0{u=t
goto o
}
*(*int32)(unsafe.Add(a,_consts[16]))=48
h=0
goto e
n: *(*int32)(unsafe.Add(a,_consts[16]))=68
h=0
goto e
p:return 0
q: *(*int32)(unsafe.Add(a,_consts[16]))=37
goto c
}
func Fn14200(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,A,B,C,i,D,j,k,l,n,E,o,p,q,F int32
var r,s,d,t,u,G,H,g,h,v,w,x,y,z,e,f int32
var I,J,K int32
var L,N,O,P int64
b=m.G0
c=b+ -64
m.G0=c
A= *_i32(a,uint32(l2))
if A!=0{goto d
}
Fn14189(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn14153(m,b+-44,b+-60)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l2)+8)
i=0
*_i32(a,uint32(c)+60)=i
*_i64(a,uint32(c)+52)=1
*_i32(a,uint32(c)+44)=i
*_i64(a,uint32(c)+36)=12884901889
*_i32(a,uint32(c)+48)=b+ -12
if C!=1{goto e
}
f:Fn14156(m,b+-44,l2,b+-28)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=b+ -44
k= *_i32(a,uint32(j))
if k==0{goto g
}
l=k-1
n=l*28
E= *_i32(a,uint32(j)+12)
o= *_i32(a,uint32(E+l<<2))
if o!=0{goto h
}
p=n
i:q=p
c:Fn14204(m,b+-60,l1,base.I64_extend_i32_s(q))
a=m.M
F=m.ExcPending
if F!=0{goto a
}
r=b+ -60
s=b+ -44
d= *_i32(a,uint32(r))
t= *_i32(a,uint32(s))
if t<d{goto j
}
if d<t{goto k
}
if 0<d{goto l
}
m:e=0
b:if e==1{goto c
}
f=b+ -60
L= *_i64(a,uint32(l0)+8)
N= *_i64(a,uint32(f)+8)
*_i64(a,uint32(l0)+8)=N
O= *_i64(a,uint32(l0))
P= *_i64(a,uint32(f))
*_i64(a,uint32(l0))=P
*_i64(a,uint32(f))=O
*_i64(a,uint32(f)+8)=L
Fn31597(m,b+-44)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn31597(m,b+-60)
a=m.M
J=m.ExcPending
if J==0{m.G0=c- -64
return
}
a:return
e: *_i32(a,uint32(c)+44)=1
goto f
g:q=0
goto c
h:p=n-base.I32_clz(o)+32
goto i
j:e=1
goto b
k:e= -1
goto b
l:u=d<<2-4
G= *_i32(a,uint32(r)+12)
H= *_i32(a,uint32(s)+12)
g=u+G
h=H+u
v=d
n:w= *_i32(a,uint32(g))
x= *_i32(a,uint32(h))
if uint32(x)<uint32(w){goto o
}
if uint32(w)<uint32(x){goto p
}
y=4
z=v-1
if z!=0{g=g-y
h=h-y
v=z
goto n
}
goto m
o:e=1
goto b
p:e= -1
goto b
}
func Fn14251(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,d,j,h,c,k,e,l,n,i,o,p,q int32
_=p
f=536870911
g=Fn37997(m,l0)
a=m.M
if uint32(f)<=uint32(g){goto c
}
b=g
d:d= *(*int32)(unsafe.Add(a,_consts[128]))
if d==0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[129]))
if j<=b{goto a
}
e=d
b:if b!=0{goto e
}
f:l= *(*int32)(unsafe.Add(a,_consts[128]))
n=0
*_u8(a,uint32(l+b))=uint8(n)
if uint32(l1)<uint32(b){goto g
}
i=b
h: *(*int32)(unsafe.Add(a,_consts[131]))=i
*(*int32)(unsafe.Add(a,_consts[132]))=b
return
c:b=f
goto d
i:o= *(*int32)(unsafe.Add(a,_consts[130]))
p=Fn37951(m,9722571,24,1,o)
a=m.M
q=m.ExcPending
if q!=0{goto j
}
base.Wasm_trap_unreachable()
for{}
a:h=b<<1- -64
*(*int32)(unsafe.Add(a,_consts[129]))=h
c=Fn38025(m,d,h)
a=m.M
if c==0{goto i
}
*(*int32)(unsafe.Add(a,_consts[128]))=c
if d!=0{e=c
goto b
}
k=0
*_u8(a,uint32(c))=uint8(k)
e=c
goto b
e:base.MemoryCopy(m,e,l0,b)
goto f
g:i=l1
goto h
j:return
}
func Fn14572(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,i,j,g,k,h,l,n,b,o,p,q,r,s,c int32
var t,u int32
var d int64
if base.I32_popcnt(l1)!=1{goto a
}
e=base.I32_ctz(l1)
if 3<uint32(e){goto a
}
if l2==0{goto a
}
f=e<<2
i= *_i32(a,uint32(f)+uint32(_consts[133]))
j= *_i32(a,uint32(f)+uint32(_consts[134]))
g=Fn14573(m,l0,l0+924,l2)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if g==0{goto c
}
c=g
d:t= *_i32(a,uint32(c))
if t!=0{goto a
}
*_i64(a,uint32(c)+8)=57344
*_i32(a,uint32(c)+24)=0
*_i32(a,uint32(c)+20)=i
u= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=u|j
a:return
b:return
c:h= *_i32(a,uint32(l0)+uint32(_consts[135]))
l= *_i32(a,uint32(h))
n= *_i32(a,uint32(l))
b=m.T0[n].(func(*base.Module,int32,int32)int32)(m,h,32)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
*_i32(a,uint32(b))=0
p= *_i32(a,uint32(l0)+uint32(_consts[135]))
q=Fn14437(m,p,l2)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
d=0
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+8)=d
*_i32(a,uint32(b)+4)=q
s= *_i32(a,uint32(l0)+928)
*_i32(a,uint32(l0)+928)=b
*_i32(a,uint32(b)+28)=s
c=b
goto d
}
func Fn14591(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,i,v,P,w,p,x,q,j,Q,R,S,d,r,y,z int32
var A,B,C,D,s,e,b,k,f,E,T,l,U,F,G,g int32
var h,H,V,I,c,J,t,K,W,X,Y,Z,aa,ab,L,n int32
var N,ac,O,o,ad,ae,af,ag int32
_=U
u= *_i32(a,uint32(l1)+20)
if u!=0{goto h
}
i:p=0
j:x= *_i32(a,uint32(l0)+128)
q= *_i32(a,uint32(l0)+68)
j= *_i32(a,uint32(q)+36)
Q= *_i32(a,uint32(l0)+472)
if Q!=0{goto f
}
R= *_i32(a,uint32(q)+28)
if R!=0{goto f
}
d=0
k:r=0
y=base.B2i32(j&8188!=r)|base.B2i32(uint32(x-3)<2)
if y!=0{goto l
}
z=base.B2i32(x&-3==r)
m:if j==0{goto n
}
if base.B2i32(j!=393216)|d!=0{goto o
}
I=131072
p:c=I
c:J= *_i32(a,uint32(l1)+20)
if J!=0{goto q
}
r:X= *_i32(a,uint32(l0)+76)
if X!=0{goto a
}
if(base.B2i32(c==131072)|base.B2i32(c==262144))&base.B2i32(p!=0)!=0{goto s
}
if p!=0{goto a
}
if c==131072{goto a
}
if c==262144{goto a
}
Z= *_i32(a,uint32(l0)+uint32(_consts[136]))
*_i32(a,uint32(l0)+uint32(_consts[136]))=Z|4
Fn14615(m,l0,l1,8405541)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
a:ab= *_i32(a,uint32(l0)+472)
if ab==0{goto d
}
L= *_i32(a,uint32(l1)+20)
if L!=0{goto t
}
g:o=0
u:if o==0{goto d
}
ad= *_i32(a,uint32(o)+24)
if ad!=0{goto d
}
ae= *_i32(a,uint32(l0)+uint32(_consts[135]))
af=Fn14437(m,ae,9426750)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(o)+24)=af
d:return
h:i=u
v:v= *_i32(a,uint32(i)+4)
if v==0{goto w
}
P= *_i32(a,uint32(v))
if P==146{p=i
goto j
}
w:w= *_i32(a,uint32(i))
if w!=0{i=w
goto v
}
goto i
f:S= *_i32(a,uint32(l0)+204)
d=base.B2i32(S==0)
goto k
l:z=r
goto m
n:A=131072
if d!=0{goto x
}
B=A
y:if j!=0{goto z
}
C=B
A:c=C
goto c
x:B=262144
goto y
z:C=A
goto A
o:D= *_i32(a,uint32(q)+32)
if z&d==0{goto B
}
if D&393216==262144{c=262144
goto c
}
B:s=0
e=s
b=s
k=24027152
f=s
C:if int32(1)<<(uint(e)%32)&659455!=0{goto D
}
E=0
E:if E!=0{g=b
h=f
goto e
}
if y&base.B2i32(uint32(e-17)<4294967285)!=0{g=b
h=f
goto e
}
T= *_i32(a,uint32(k+4))
if T&D==0{g=b
h=f
goto e
}
l= *_i32(a,uint32(k))
U=base.B2i32(uint32(b-1)<uint32(l))
if uint32(b-1)<uint32(l){goto F
}
F=e
G:if uint32(b-1)<uint32(l){goto H
}
G=l
I:g=G
h=F
e:H=e+1
if H!=19{e=H
b=g
k=k+28
f=h
goto C
}
if g==0{goto J
}
V= *_i32(a,uint32(h*28)+uint32(_consts[137]))
I=V
goto p
D:E=d
goto E
F:F=f
goto G
H:G=b
goto I
J:c=0
goto c
q:t=J
K:K= *_i32(a,uint32(t))
Fn14639(m,l0,l1,t)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if K!=0{t=K
goto K
}
goto r
b:return
s:Fn14607(m,l0,l1,l1,557,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto a
t:n=L
L:N= *_i32(a,uint32(n)+4)
if N==0{goto M
}
ac= *_i32(a,uint32(N))
if ac==16{o=n
goto u
}
M:O= *_i32(a,uint32(n))
if O!=0{n=O
goto L
}
goto g
goto g
}
func Fn14948(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,b,f,g,h,d,i,j,k,l,n,o,p,q,r,c int32
var s,t int32
var u int64
_=l
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+140)
if f!=0{goto a
}
g= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(l1))
if g!=h{goto a
}
d= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+16)
if d!=i{goto a
}
if uint32(l4)<9{goto a
}
j= *_i32(a,uint32(l0)+4)
if l3-j!=d{goto a
}
k= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=k
u= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=u
l=Fn14947(m,l0,l1,b,l3,l4,0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
*_i32(a,uint32(l1)+36)=0
o= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+12)=o
p= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+4)=p
q= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=q-l4
r= *_i32(a,uint32(l0)+12)
c=r+l4
*_i32(a,uint32(l0)+12)=c
*_i32(a,uint32(l0)+28)=c
*_i32(a,uint32(l0)+16)=c
a:s=Fn14947(m,l0,l1,l2,l3,l4,0)
a=m.M
t=m.ExcPending
if t==0{m.G0=b+16
return s
}
b:return 0
}
func Fn15052(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,g,h,i,j,k,l,n,o,c,d,p,e,f,q,r int32
var s int32
b= *_i32(a,uint32(l1)+8)
if l5==0{goto d
}
if l0==b{goto b
}
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(b)+4)
k=Fn37990(m,i,j)
a=m.M
if k!=0{goto a
}
b:l=1
*_u8(a,uint32(l1)+53)=uint8(l)
n= *_i32(a,uint32(l1)+4)
if l3!=n{goto a
}
o=1
*_u8(a,uint32(l1)+52)=uint8(o)
c= *_i32(a,uint32(l1)+16)
if c==0{goto e
}
if c==l2{goto f
}
r= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=r+1
c:s=1
*_u8(a,uint32(l1)+54)=uint8(s)
a:return
d:g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(b)+4)
if g==h{goto b
}
goto a
e:d=1
*_i32(a,uint32(l1)+36)=d
*_i32(a,uint32(l1)+24)=l4
*_i32(a,uint32(l1)+16)=l2
if l4!=d{goto a
}
p= *_i32(a,uint32(l1)+48)
if p==1{goto c
}
goto a
f:e= *_i32(a,uint32(l1)+24)
if e==2{goto g
}
f=e
h:if f!=1{goto a
}
q= *_i32(a,uint32(l1)+48)
if q==1{goto c
}
goto a
g: *_i32(a,uint32(l1)+24)=l4
f=l4
goto h
}
func Fn15120(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,b,d,g,h,i,j,k,l,n,o,p,q,e,r,c int32
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l1
if l2==0{goto b
}
if l3==0{goto b
}
if l1==0{goto b
}
if l4!=0{goto c
}
b:d= -1
if l2==0{c=d
goto a
}
*_i32(a,uint32(l2))=0
c=d
a:m.G0=b+16
return c
c:g= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+12)=g
h= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+8)=h
i= *_i32(a,uint32(l0))
j=Fn14357(m,i,b+4,b+12,b,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
l= *_i32(a,uint32(l4))
n= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l4))=l-n
o= *_i32(a,uint32(l2))
p= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l2))=o-p
if j!= -1{c=0
goto a
}
q= *(*int32)(unsafe.Add(a,_consts[16]))
e=q-1
if 27<uint32(e){c= -1
goto a
}
r= *_i32(a,uint32(e<<2)+uint32(_consts[138]))
c=r
goto a
d:return 0
}
func Fn15269(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,k,l,e,n,o,f,b,g,p,h,i,j,q,r,s int32
var d int32
c=0
if l0==c{d=c
goto b
}
if l2<0{d=c
goto b
}
Fn15260(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+32)
if l!=0{goto d
}
b=1
*_i32(a,uint32(l0)+288)=l3&b
g=int32(uint32(l3)>>(uint(b)%32))
*_i32(a,uint32(l0)+16)=g&b
*_i32(a,uint32(l0)+268)=int32(uint32(l3)>>7)&b
*_i32(a,uint32(l0)+104)=int32(uint32(l3)>>4)&b
p= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=p&8087648|l3&133921791
h=8
*_i32(a,uint32(l0)+276)=g&6|int32(uint32(l3)>>24)&h
i=l3^ -1
*_i32(a,uint32(l0)+364)=int32(uint32(i)>>12)&b
*_i32(a,uint32(l0)+208)=int32(uint32(i)>>(uint(h)%32))&b
e:j=Fn15297(m,l0,l1,l2,2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if j==0{goto f
}
r=Fn15264(m,l0,j)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d=r
b:return d
a:return 0
d:if l0==0{goto g
}
*_i32(a,uint32(l0)+288)=1
e=l3&256
*_i32(a,uint32(l0)+208)=base.B2i32(int32(uint32(e)>>8)==0)
n= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=n&6889572|l3&74000869
if e!=0{goto h
}
i:if l3&524288==0{goto c
}
f= *_i32(a,uint32(l0)+296)
if f==0{goto c
}
Fn15099(m,f,0)
a=m.M
c: *_i32(a,uint32(l0)+364)=0
g:goto e
h:o= *_i32(a,uint32(l0))
*_i32(a,uint32(o)+72)=10349
goto i
f:return 0
}
func Fn15368(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,j,b,k,d,l,n,o,p,q,e,r,f,s int32
var c int64
g=m.G0
h=m.G4
if g-h<65536{goto d
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(a,_consts[139]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,60)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto e
}
e=0
f:f=e
g:s=m.G0
m.G0=s+32
return f
d:base.Wasm_trap_unreachable()
for{}
h:Fn15359(m,b)
a=m.M
r=m.ExcPending
if r==0{f=0
goto g
}
a:return 0
e:c=0
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i32(a,uint32(b)+8)=24056016
*_i32(a,uint32(b)+4)=3
if l1!=0{goto i
}
b:n= *(*int32)(unsafe.Add(a,_consts[140]))
if n==0{goto c
}
o= *(*int32)(unsafe.Add(a,_consts[141]))
if o==0{goto c
}
p= *(*int32)(unsafe.Add(a,_consts[141]))
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c: *_i32(a,uint32(b)+32)=l0
e=b
goto f
i:d=Fn15578(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+40)=d
if d==0{goto h
}
goto b
goto b
}
func Fn15385(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,k,b,l,d,e,n,o,p,q,r,s,f,g int32
var t int32
var c int64
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
k= *(*int32)(unsafe.Add(a,_consts[139]))
b=m.T0[k].(func(*base.Module,int32)int32)(m,60)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b!=0{goto e
}
f=0
f:g=f
g:t=m.G0
m.G0=t+32
return g
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:c=0
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
d=0
*_i32(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i32(a,uint32(b)+8)=24056016
*_i32(a,uint32(b)+4)=3
if l0==d{goto b
}
e=Fn15577(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b)+40)=e
if e!=0{goto b
}
Fn15359(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
goto g
b:p= *(*int32)(unsafe.Add(a,_consts[140]))
if p==0{goto c
}
q= *(*int32)(unsafe.Add(a,_consts[141]))
if q==0{goto c
}
r= *(*int32)(unsafe.Add(a,_consts[141]))
m.T0[r].(func(*base.Module,int32))(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:f=b
goto f
}
func Fn15387(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,j,b,k,e,l,n,o,p,q,r,f,d,s int32
var c int64
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *(*int32)(unsafe.Add(a,_consts[139]))
b=m.T0[j].(func(*base.Module,int32)int32)(m,60)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto d
}
f=0
e:d=f
b:s=m.G0
m.G0=s+32
return d
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:c=0
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i32(a,uint32(b)+8)=24056031
*_i32(a,uint32(b)+4)=8
if l0!=0{goto f
}
g:n= *(*int32)(unsafe.Add(a,_consts[140]))
if n==0{goto h
}
o= *(*int32)(unsafe.Add(a,_consts[141]))
if o==0{goto i
}
p= *(*int32)(unsafe.Add(a,_consts[141]))
m.T0[p].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
d=b
goto b
j:Fn15359(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
goto e
f:e=Fn15578(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+40)=e
if e==0{goto j
}
goto g
h:d=b
goto b
i:d=b
goto b
}
func Fn15663(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,f,k,l,c,g,d,e,h,n,i,b,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F int32
_,_,_,_,_,_=q,t,w,y,A,E
if l0==0{goto b
}
if l1==0{goto b
}
if l2!=0{goto f
}
g:f=3
h:k= *_i32(a,uint32(l1)+4)
if k!=18{goto b
}
l= *_i32(a,uint32(l1)+8)
if l==0{goto b
}
c= *_i32(a,uint32(l1)+12)
g=8792038
if c==g{goto i
}
if c==0{goto j
}
d=c
e=g
k:h=int32(*_u8(a,uint32(d)))
n=int32(*_u8(a,uint32(e)))
if h!=n{goto l
}
i=1
if h!=0{d=d+i
e=e+i
goto k
}
b=1
c:if b!=0{goto b
}
if l2==0{goto d
}
o= *_i32(a,uint32(l2)+20)
if o!=2{goto d
}
Fn15664(m,l2,2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
m:s= *_i32(a,uint32(l1)+12)
if s!=0{goto n
}
y=Fn15539(m,l0,5,8565601)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e:A=Fn15539(m,l0,2,9597001)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l1)+8)
Fn15538(m,l0,C,-1,f)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn15539(m,l0,1,9599225)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:return
f:j= *_i32(a,uint32(l2))
if j!=0{f=1
goto h
}
goto g
i:b=1
goto c
j:b=0
goto c
l:b=0
goto c
d:q=Fn15539(m,l0,1,9718121)
a=m.M
r=m.ExcPending
if r==0{goto m
}
a:return
n:t=Fn15539(m,l0,6,9361076)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1)+12)
w=Fn15573(m,l0,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto e
goto e
}
func Fn15690(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,g,b,p,h,c,q,r,d,s,t,i,e,f int32
var j,k,u int32
l=m.G0
n=m.G4
if l-n<65536{goto b
}
o=m.G0
m.G0=o-32
g= *_i32(a,uint32(l1)+20)
b= *_i32(a,uint32(l1)+24)
if g<b{goto c
}
if b<=0{goto d
}
if 178956970<uint32(b){goto a
}
h=1
c=int32(uint32(b+h)>>(uint(h)%32))+b
e:q= *_i32(a,uint32(l1)+28)
r= *(*int32)(unsafe.Add(a,_consts[142]))
d=m.T0[r].(func(*base.Module,int32,int32)int32)(m,q,c*12)
a=m.M
s=m.ExcPending
if s!=0{goto f
}
if d==0{goto a
}
*_i32(a,uint32(l1)+24)=c
*_i32(a,uint32(l1)+28)=d
t= *_i32(a,uint32(l1)+20)
i=d
e=t
g: *_i32(a,uint32(l1)+20)=e+1
f=i+e*12
*_i32(a,uint32(f)+8)=l4
*_i32(a,uint32(f)+4)=l3
*_i32(a,uint32(f))=l2
k=0
h:u=m.G0
m.G0=u+32
return k
b:base.Wasm_trap_unreachable()
for{}
a:j= -1
*_i32(a,uint32(l0)+8)=j
k=j
goto h
c:p= *_i32(a,uint32(l1)+28)
i=p
e=g
goto g
d:c=10
goto e
f:return 0
}
func Fn15796(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,k,b,d,f,l,n,o,p,q,r,g,s,t,h,u int32
var i,v,w,x,j,c int32
e=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=e
d= -1
if l1==e{c=d
goto a
}
if l2==0{c=d
goto a
}
if l5==0{c=d
goto a
}
f=Fn16059(m,l1,9151943)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if f==0{c=d
goto a
}
if l4==0{goto c
}
*_i32(a,uint32(b)+12)=l4
d:q=Fn16062(m,f,l5,b+8,l6)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
g= *_i32(a,uint32(b)+12)
if q!=0{goto e
}
t= *_i32(a,uint32(b)+8)
h=Fn16072(m,g,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
i= *_i32(a,uint32(b)+12)
if l4!=i{goto f
}
g:w= *_i32(a,uint32(b)+8)
Fn16058(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if h== -2{goto h
}
j=base.B2i32(h==0)
i:c=j
a:m.G0=b+16
return c
b:return 0
c:n=Fn16062(m,f,l2,b+12,l3)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{c=d
goto a
}
p= *_i32(a,uint32(b)+12)
if p!=0{goto d
}
c=d
goto a
e:if g==l4{c=d
goto a
}
Fn16058(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=d
goto a
f:Fn16058(m,i)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto g
h:j= -1
goto i
}
func Fn15918(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,c,k,s,l,f,t,n,d,u,g,h,i,o,v,p int32
var e,q,j,w,x,b int32
r=m.G0
c=r-16
m.G0=c
if l3==0{goto e
}
s= *_i32(a,uint32(l3))
if s!=1{goto f
}
if l2==0{goto c
}
n= *_i32(a,uint32(l1)+44)
if n==0{goto c
}
d=n
g:u= *_i32(a,uint32(d)+36)
if u==0{goto h
}
i:q= *_i32(a,uint32(d)+24)
if q!=0{d=q
goto g
}
c:j=0
if l4==j{b=j
goto a
}
*_i32(a,uint32(l4))=0
b=j
a:m.G0=c+16
return b
e:k= -1
if l4==0{b=k
goto a
}
*_i32(a,uint32(l4))=0
b=k
goto a
f:if l4!=0{goto j
}
k:l= *_i32(a,uint32(l3)+8)
f=0
*_i32(a,uint32(c)+4)=f
*_i32(a,uint32(c))=l
Fn15910(m,l0,l1,3069,2,l,f,f,9811276,c)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
b= -1
goto a
j: *_i32(a,uint32(l4))=0
goto k
d:return 0
l:w=Fn15913(m,l0,d,l3,l4)
a=m.M
x=m.ExcPending
if x!=0{goto d
}
b=w
goto a
h:g= *_i32(a,uint32(d)+8)
if g==l2{goto m
}
if g==0{goto n
}
if l2==0{goto o
}
h=g
i=l2
p:o=int32(*_u8(a,uint32(h)))
v=int32(*_u8(a,uint32(i)))
if o!=v{goto q
}
p=1
if o!=0{h=h+p
i=i+p
goto p
}
e=1
b:if e!=0{goto l
}
goto i
m:e=1
goto b
n:e=0
goto b
o:e=0
goto b
q:e=0
goto b
}
func Fn16375(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,j,k,l,g,n,o,p,q,h,r,s,t,f,c,d int32
var u,v,w,e,x,y,i,z,A,B int32
_=x
b=Fn18710(m,10574,10575)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto d
}
e:if l1==0{goto f
}
if b==0{goto g
}
if l0==0{goto h
}
t= *_i32(a,uint32(l0))
f=t
i:if 0<f{goto j
}
c:z=Fn16376(m,l0,l1,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn18712(m,b)
a=m.M
B=m.ExcPending
if B==0{return z
}
a:return 0
d: *_i32(a,uint32(b)+24)=10579
*_i32(a,uint32(b)+20)=10578
*_i32(a,uint32(b)+12)=10576
*_i32(a,uint32(b)+16)=10577
goto e
f:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9121103,915,8810778)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
g=0
Fn17930(m,20,786690,g,g)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn18712(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
g:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9121103,920,8810778)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h=0
Fn17930(m,20,524303,h,h)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn18712(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
h:f= -1
goto i
j:c=0
k:d=0
if l0==d{e=d
goto b
}
if c<0{e=d
goto b
}
u= *_i32(a,uint32(l0))
if u<=c{e=d
goto b
}
v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(v+c<<2))
e=w
b:x=Fn18714(m,b,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=c+1
if f!=i{c=i
goto k
}
goto c
goto c
}
func Fn16617(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,x,y,z,A,B,C,D,E,i,e,h,F,G,H,j int32
var d,f,I,J,K,k,l,n,o,p,q,g,L,N,O,r int32
var s,t,u,v,w,P,Q,R,b int32
c=1
x= *_i32(a,uint32(l0)+748)
y= *_i32(a,uint32(l1)+16)
if x&y!=0{b=c
goto a
}
z= *_i32(a,uint32(l0)+752)
A= *_i32(a,uint32(l1)+20)
if z&A!=0{b=c
goto a
}
B= *_i32(a,uint32(l0)+760)
if B==0{b=c
goto a
}
C= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(C)+116)
E= *_i32(a,uint32(D)+40)
i=l1+E&8
e= *_i32(a,uint32(i)+36)
h= *_i32(a,uint32(i)+32)
F=int32(*_u8(a,uint32(l0)+225))
if F&64!=0{goto c
}
d:if l3==0{d=h
goto b
}
if h!=769{d=h
goto b
}
H=int32(*_u8(a,uint32(l1)+16))
if H&132!=0{goto e
}
j=769
f:d=j
b:f= *_i32(a,uint32(l0)+760)
if d!=f{goto g
}
p=0
h:q=p
i:if 0<q{b=c
goto a
}
g= *_i32(a,uint32(l0)+756)
if e!=g{goto j
}
v=0
k:w=v
l:if w<0{b=c
goto a
}
P= *_i32(a,uint32(l1)+56)
Q=Fn16383(m,l0,l2,P,0,l1)
a=m.M
R=m.ExcPending
if R!=0{goto m
}
b=base.B2i32(Q==0)
a:return b
c:G= *_i32(a,uint32(l1)+12)
if 2<uint32(G-50336513){b=c
goto a
}
goto d
e:j=768
goto f
g:I= *_i32(a,uint32(l0)+12)
J= *_i32(a,uint32(I)+116)
K=int32(*_u8(a,uint32(J)+40))
if K&8==0{goto n
}
if d==256{goto o
}
l=d
p:if f==256{goto q
}
n=f
r:if n<l{goto s
}
o=1
t:p=o
goto h
n:if d<f{goto u
}
k=1
v:q=k
goto i
u:k= -1
goto v
o:l=65280
goto p
q:n=65280
goto r
s:o= -1
goto t
j:L= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(L)+116)
O=int32(*_u8(a,uint32(N)+40))
if O&8==0{goto w
}
if e==256{goto x
}
s=e
y:if g==256{goto z
}
t=g
A:if t<s{goto B
}
u=1
C:v=u
goto k
w:if e<g{goto D
}
r=1
E:w=r
goto l
D:r= -1
goto E
x:s=65280
goto y
z:t=65280
goto A
B:u= -1
goto C
m:return 0
}
func Fn16794(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,i,j,k,c,l,n,o,p,q,r,s,d,e,f,t int32
var u,v,w,x,y,z,A,B,b,C,g int32
h= *_i32(a,uint32(l0)+2656)
if h==0{goto e
}
if l2!=128{goto c
}
i= *_i32(a,uint32(l0)+60)
if i!=0{goto c
}
j= *_i32(a,uint32(l0)+2284)
if j==0{goto c
}
k= *_i32(a,uint32(l0)+2436)
if k!=0{goto c
}
c=Fn16749(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if uint32(c)<2{g=c
goto d
}
c:n=Fn18870(m,l1,12,2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
p=Fn18859(m,l1,2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p==0{goto b
}
r=Fn18859(m,l1,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
d= *_i32(a,uint32(l1)+20)
if d==0{goto f
}
*_i32(a,uint32(d)+16)=1
e=1
g:if e==0{goto b
}
f= *_i32(a,uint32(l0)+2656)
t=Fn37997(m,f)
a=m.M
u=Fn18872(m,l1,f,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto b
}
w=Fn18860(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto b
}
y=Fn18860(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
return 1
e:return 2
d:return g
a:return 0
b:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9121362,177,8689054)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=b
goto d
f:e=0
goto g
}
func Fn16848(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,b,c,h,d,l,n,o,i,p,q,r,j,s,t int32
var u,e,v,k int32
f= *_i32(a,uint32(l1)+8)
if f==0{goto b
}
g= *_i32(a,uint32(l1))
b=int32(*_u8(a,uint32(g)))
if f-1!=b{goto b
}
c=0
*_i32(a,uint32(l1)+8)=c
h=1
d=g+h
*_i32(a,uint32(l1))=d+b
l=Fn37982(m,d,c,b)
a=m.M
if l==c{goto c
}
b:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9123752,234,8689077)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
i=0
Fn16899(m,l0,50,110,i,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
c:q= *_i32(a,uint32(l0)+2656)
Fn18829(m,q,8835380,516)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j=Fn18841(m,d,b,8835380,519)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+2656)=j
if j==0{goto d
}
k=h
e:return k
a:return 0
d:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9123752,239,8689077)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
Fn16899(m,l0,80,786691,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=e
goto e
}
func Fn16889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,q,r,i,j,k,l,s,n,o,c,t,u,e,f int32
var g,v,w,h,x,b int32
d=1
p= *_i32(a,uint32(l0)+2436)
if p==d{b=d
goto a
}
q= *_i32(a,uint32(l0)+2284)
if q==0{b=d
goto a
}
r=int32(*_u16(a,uint32(l0)+2408))
if r!=65037{e=2477
goto c
}
i=50
j=2486
k= *_i32(a,uint32(l1)+8)
if k==0{f=j
g=i
goto d
}
l= *_i32(a,uint32(l1))
s=int32(*_u8(a,uint32(l)))
n=1
o=k-n
*_i32(a,uint32(l1)+8)=o
*_i32(a,uint32(l1))=l+n
if o!=0{f=j
g=i
goto d
}
if s!=1{e=2490
goto c
}
c=1
*_i32(a,uint32(l0)+2432)=c
t= *_i32(a,uint32(l0)+2424)
if t==c{b=c
goto a
}
u= *_i32(a,uint32(l0)+2416)
if u==1{b=c
goto a
}
e=2495
c:f=e
g=47
d:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
Fn17929(m,9123752,f,8835027)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
h=0
Fn16899(m,l0,g,110,h,h)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
b=h
a:return b
b:return 0
}
func Fn16979(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,d,e,f,s,i,t,u,v,w,g,j,k,l int32
var x,y,n,z,A,b,c,B,C,h,D,o int32
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
d=r-16
m.G0=d
e=400
f=1533
s= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(s)+136)
if i==0{b=e
c=f
goto b
}
t= *_i32(a,uint32(l0)+32)
u= *_i32(a,uint32(l0)+940)
v=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,t,u,d+12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{b=e
c=f
goto b
}
g= *_i32(a,uint32(d)+12)
if 255<uint32(g){b=e
c=f
goto b
}
j= *_i32(a,uint32(l0)+940)
*_i32(a,uint32(j)+256)=g
k=786691
l=1540
x=Fn18870(m,l1,65279,2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{b=k
c=l
goto b
}
n=1
z=Fn18873(m,l1,j,g,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{o=n
goto d
}
b=k
c=l
b:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9123781,c,8461425)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h=0
Fn16899(m,l0,-1,b,h,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
o=h
d:m.G0=d+16
return o
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn16989(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,g,b,h,i,j,k,f,l,n,o,p,q,r,s,t int32
var c,u,v,w,x,y,d int32
var z int64
e=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=e
z=int64(*_i32(a,uint32(l0)+2096))
h=Fn18870(m,l2,z,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto c
}
n=Fn19087(m,l1,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
q=Fn18873(m,l2,p,n,3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto d
}
x= *_i32(a,uint32(b)+12)
Fn18829(m,x,9123781,4677)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=1
b:m.G0=b+16
return d
a:return 0
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9123781,4663,8419275)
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
d=e
goto b
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9123781,4672,8419275)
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
v= *_i32(a,uint32(b)+12)
Fn18829(m,v,9123781,4673)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=c
goto b
}
func Fn17326(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,e,c,s,b,j,k,l,t,u,f,g,n,o,p int32
var q,r,d int32
if l1!=0{goto c
}
h=0
d:if h==0{goto e
}
e= *_i32(a,uint32(l0)+12)
if e!=0{goto f
}
c=1
g:s= *_i32(a,uint32(l1)+12)
if e!=s{d=c
goto a
}
b= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l1)+4)
if j<b{d=c
goto a
}
if e!=0{goto h
}
k= -1
i:if b<j{goto b
}
if b<=0{goto j
}
l=b<<2-4
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l1))
f=l+t
g=u+l
n=b+1
k:o= *_i32(a,uint32(f))
p= *_i32(a,uint32(g))
if uint32(p)<uint32(o){d=c
goto a
}
if uint32(o)<uint32(p){goto b
}
q=4
r=n-1
if 2<=r{f=f-q
g=g-q
n=r
goto k
}
return 0
c:h=l0
goto d
e:if l0!=0{goto l
}
i=base.B2i32(l1!=0)
m:return i
l:i= -1
goto m
f:c= -1
goto g
a:return d
h:k=1
goto i
b:d=k
goto a
j:return 0
}
func Fn17362(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bh,bi,b,k,l,n,bj,ai,bk,o,d,aj,ak,al,p,am int32
var an,q,r,ao,ap,s,t,aq,u,v,ar,w,x,as,at,au int32
var av,aw,ax,ay,az,bl,y,aA,aB,z,aC,A,B,aD,C,D int32
var aE,E,F,aF,aG,e,G,H,I,bm,aH,bn,J,f,aI,aJ int32
var aK,K,aL,aM,L,N,aN,aO,O,P,aP,Q,R,aQ,S,T int32
var aR,aS,aT,aU,aV,aW,aX,aY,bo,U,aZ,a0,V,a1,W,X int32
var a2,Y,Z,a3,aa,ab,a4,a5,g,ac,bp,bq,a6,br,ad,bs int32
var bt,bu,bv,ae,a7,a8,af,h,bw,c,a9,ba,bb,bx,by,ag int32
var ah,bc,bd,be,bf,bg,i,j,bz,bA int32
if l0==l1{goto h
}
bh=Fn17312(m,l0,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{return 0
}
h:if 0<l2{goto i
}
j:return 1
a:return 0
i:b=l2
k:k=0
l= *_i32(a,uint32(l3)+4)
n=l-1
bj=int32(*_u8(a,uint32(l3)+16))
if bj&4!=0{goto l
}
if l==0{goto m
}
bl= *_i32(a,uint32(l3))
y= *_i32(a,uint32(bl+n<<2))
aA=0
aB=16
z=int32(uint32(y)>>(uint(aB)%32))
if z!=0{goto n
}
aC=aA
o:if z!=0{goto p
}
A=y
q:B=int32(uint32(A)>>8)
if B!=0{goto r
}
aD=0
s:if B!=0{goto t
}
C=A
u:D=int32(uint32(C)>>4)
if D!=0{goto v
}
aE=0
w:if D!=0{goto x
}
E=C
y:F=int32(uint32(E)>>2)
if F!=0{goto z
}
aF=0
A:if F!=0{goto B
}
aG=E
C:e=n<<5|base.B2i32(y!=aA)|aC|aD|aE|aF+base.B2i32(1<uint32(aG))
d:G=0
H= *_i32(a,uint32(l0)+4)
I=H-1
bm=int32(*_u8(a,uint32(l0)+16))
if bm&4!=0{goto D
}
if H==0{goto E
}
bo= *_i32(a,uint32(l0))
U= *_i32(a,uint32(bo+I<<2))
aZ=0
a0=16
V=int32(uint32(U)>>(uint(a0)%32))
if V!=0{goto F
}
a1=aZ
G:if V!=0{goto H
}
W=U
I:X=int32(uint32(W)>>8)
if X!=0{goto J
}
a2=0
K:if X!=0{goto L
}
Y=W
M:Z=int32(uint32(Y)>>4)
if Z!=0{goto N
}
a3=0
O:if Z!=0{goto P
}
aa=Y
Q:ab=int32(uint32(aa)>>2)
if ab!=0{goto R
}
a4=0
S:if ab!=0{goto T
}
a5=aa
U:g=I<<5|base.B2i32(U!=aZ)|a1|a2|a3|a4+base.B2i32(1<uint32(a5))
e:ac=e-g
if ac<0{goto V
}
if e!=g{goto W
}
bu=Fn17385(m,l0,l0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{goto X
}
ae=b-1
Y:if l3!=0{goto Z
}
a7=0
aa:if a7==0{goto ab
}
af= *_i32(a,uint32(l0)+12)
if af!=0{goto ac
}
h=1
ad:bw= *_i32(a,uint32(l3)+12)
if af!=bw{i=h
goto b
}
c= *_i32(a,uint32(l0)+4)
a9= *_i32(a,uint32(l3)+4)
if a9<c{i=h
goto b
}
if af!=0{goto ae
}
ba= -1
af:if c<a9{goto f
}
if c<=0{goto ag
}
bb=c<<2-4
bx= *_i32(a,uint32(l0))
by= *_i32(a,uint32(l3))
ag=bb+bx
ah=by+bb
bc=c+1
ah:bd= *_i32(a,uint32(ag))
be= *_i32(a,uint32(ah))
if uint32(be)<uint32(bd){i=h
goto b
}
if uint32(bd)<uint32(be){goto f
}
bf=4
bg=bc-1
if 2<=bg{ag=ag-bf
ah=ah-bf
bc=bg
goto ah
}
j=0
c:if j<0{goto g
}
bz=Fn17351(m,l0,l0,l3)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz!=0{goto g
}
return 0
l:ai= *_i32(a,uint32(l3)+8)
if 0<ai{goto ai
}
ay=k
aj:if l!=0{goto ak
}
az=0
al:e=az
goto d
ai:bk= *_i32(a,uint32(l3))
o=bk
d=n
aj=k
ak=ai
al=k
am:if d!=0{goto an
}
p= -1
ao:am=0
an=16
q= *_i32(a,uint32(o))
r=int32(uint32(q)>>(uint(an)%32))
if r!=0{goto ap
}
ao=am
aq:ap=0
if r!=0{goto ar
}
s=q
as:t=int32(uint32(s)>>8)
if t!=0{goto at
}
aq=ap
au:if t!=0{goto av
}
u=s
aw:v=int32(uint32(u)>>4)
if v!=0{goto ax
}
ar=0
ay:if v!=0{goto az
}
w=u
aA:x=int32(uint32(w)>>2)
if x!=0{goto aB
}
as=0
aC:if x!=0{goto aD
}
at=w
aE:if d!=0{goto aF
}
au=ao|base.B2i32(q!=ap)|aq|ar|as+base.B2i32(1<uint32(at))
aG:av=(p^-1)&32+aj+au
aw=1
ax=ak-aw
if ax!=0{o=o+4
d=d-aw
aj=av
ak=ax
al=p
goto am
}
ay=av
goto aj
an:p=al
goto ao
ap:ao=an
goto aq
ar:s=r
goto as
at:aq=8
goto au
av:u=t
goto aw
ax:ar=4
goto ay
az:w=v
goto aA
aB:as=2
goto aC
aD:at=x
goto aE
aF:au=am
goto aG
ak:az=ay
goto al
m:e=0
goto d
n:aC=aB
goto o
p:A=z
goto q
r:aD=8
goto s
t:C=B
goto u
v:aE=4
goto w
x:E=D
goto y
z:aF=2
goto A
B:aG=F
goto C
D:aH= *_i32(a,uint32(l0)+8)
if 0<aH{goto aH
}
aX=G
aI:if H!=0{goto aJ
}
aY=0
aK:g=aY
goto e
aH:bn= *_i32(a,uint32(l0))
J=bn
f=I
aI=G
aJ=aH
aK=G
aL:if f!=0{goto aM
}
K= -1
aN:aL=0
aM=16
L= *_i32(a,uint32(J))
N=int32(uint32(L)>>(uint(aM)%32))
if N!=0{goto aO
}
aN=aL
aP:aO=0
if N!=0{goto aQ
}
O=L
aR:P=int32(uint32(O)>>8)
if P!=0{goto aS
}
aP=aO
aT:if P!=0{goto aU
}
Q=O
aV:R=int32(uint32(Q)>>4)
if R!=0{goto aW
}
aQ=0
aX:if R!=0{goto aY
}
S=Q
aZ:T=int32(uint32(S)>>2)
if T!=0{goto a0
}
aR=0
a1:if T!=0{goto a2
}
aS=S
a3:if f!=0{goto a4
}
aT=aN|base.B2i32(L!=aO)|aP|aQ|aR+base.B2i32(1<uint32(aS))
a5:aU=(K^-1)&32+aI+aT
aV=1
aW=aJ-aV
if aW!=0{J=J+4
f=f-aV
aI=aU
aJ=aW
aK=K
goto aL
}
aX=aU
goto aI
aM:K=aK
goto aN
aO:aN=aM
goto aP
aQ:O=N
goto aR
aS:aP=8
goto aT
aU:Q=P
goto aV
aW:aQ=4
goto aX
aY:S=R
goto aZ
a0:aR=2
goto a1
a2:aS=T
goto a3
a4:aT=aL
goto a5
aJ:aY=aX
goto aK
E:g=0
goto e
F:a1=a0
goto G
H:W=V
goto I
J:a2=8
goto K
L:Y=X
goto M
N:a3=4
goto O
P:aa=Z
goto Q
R:a4=2
goto S
T:a5=ab
goto U
V:Fn17928(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn17929(m,9132309,307,8809945)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
a6=0
Fn17930(m,3,110,a6,a6)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
return 0
W:if uint32(ac)<uint32(b){goto a6
}
ad=b
a7:bs=Fn17387(m,l0,l0,ad)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{goto a8
}
ae=b-ad
goto Y
a6:ad=ac
goto a7
a8:return 0
X:return 0
g:if 0<ae{b=ae
goto k
}
goto j
Z:a7=l0
goto aa
ab:if l0!=0{goto a9
}
a8=base.B2i32(l3!=0)
ba:j=a8
goto c
a9:a8= -1
goto ba
ac:h= -1
goto ad
b:j=i
goto c
ae:ba=1
goto af
f:i=ba
goto b
ag:j=0
goto c
}
func Fn17603(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,t,u,v,w,b,e,x,y,l,f,n,z,A,B int32
var C,o,i,D,p,j,q,r,g,E,k,s,F,d int32
c=0
if l0==c{d=c
goto a
}
switch l1+1{case 0:goto e
default:b=l1
case 4:goto f
}
b:e= -588
g:x= *_i32(a,uint32(e)+uint32(_consts[143]))
if x==b{goto h
}
i:r=e+12
if r!=0{e=r
goto g
}
d=c
a:return d
c:F= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=F|s
d=1
goto a
e:w=Fn37997(m,l0)
a=m.M
b=w
goto b
f:h=3
t=int32(*_u8(a,uint32(l0)))
if t!=68{b=h
goto b
}
u=int32(*_u8(a,uint32(l0)+1))
if u!=73{b=h
goto b
}
v=int32(*_u8(a,uint32(l0)+2))
if v!=82{b=h
goto b
}
s=10502
goto c
j:g= *_i32(a,uint32(e)+uint32(_consts[144]))
if g==0{d=c
goto a
}
if g&65536!=0{d=c
goto a
}
if uint32(g)<=30{goto k
}
k=0
l:if k==0{d=c
goto a
}
s=k
goto c
h:y= *_i32(a,uint32(e)+uint32(_consts[145]))
l=0
if b==l{goto m
}
f=l
n:n=y+f
z=int32(*_i8(a,uint32(n)))
A=Fn18778(m,z)
a=m.M
B=int32(*_i8(a,uint32(l0+f)))
C=Fn18778(m,B)
a=m.M
o=A-C
if o!=0{j=o
goto d
}
i=0
D=int32(*_u8(a,uint32(n)))
if D==i{j=i
goto d
}
p=f+1
if uint32(p)<uint32(b){f=p
goto n
}
j=i
d:q=j
o:if q==0{goto j
}
goto i
m:q=0
goto o
k:E= *_i32(a,uint32(g<<2)+uint32(_consts[146]))
k=E
goto l
}
func Fn17736(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,o,p,i,j,q,r,s,t,e,u,c,v,w,k int32
var x,y,z,A,B,C,D,E,f,g,F,G,h,H,l,I int32
var d int32
n= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(n)+12)
o=Fn17735(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{d=0
goto b
}
if b!=0{goto e
}
f:u= *_i32(a,uint32(l0)+8)
c=Fn17759(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{d=0
goto b
}
w= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(w)+8)
x= *_i32(a,uint32(k)+4)
if x==0{goto g
}
y= *_i32(a,uint32(l0)+8)
z= *_i32(a,uint32(l0)+12)
A=Fn17781(m,y,c,0,z,k,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto h
}
C= *_i32(a,uint32(l0)+8)
D=Fn17777(m,C,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{l=1
goto i
}
f=516
g=130
c:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9118823,f,8810437)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h=0
Fn17930(m,16,g,h,h)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=h
i:Fn17756(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=l
b:return d
a:return 0
e:i=1
j=0
q= *_i32(a,uint32(b)+4)
if q!=i{e=j
goto d
}
r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r))
if s!=1{e=j
goto d
}
t= *_i32(a,uint32(b)+12)
e=base.B2i32(t==0)
d:if e!=0{d=i
goto b
}
goto f
g:f=507
g=122
goto c
h:f=512
g=524304
goto c
}
func Fn17755(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,c,i,j,k,l,n,o,b,p,d,q,r int32
var s,t,u,v,w,x,y,z,A,B int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l0!=0{goto d
}
e:B=m.G0
m.G0=B+32
return
c:base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(l0))
c= *_i32(a,uint32(h)+12)
if c!=0{goto f
}
g:j= *_i32(a,uint32(l0)+96)
if j==6{goto h
}
i: *_i32(a,uint32(l0)+100)=0
n= *_i32(a,uint32(l0)+92)
Fn17373(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto j
}
k:s= *_i32(a,uint32(l0)+8)
Fn17307(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+12)
Fn17307(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+32)
Fn18829(m,w,9134136,136)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+108)
Fn18829(m,y,9134136,137)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn18829(m,l0,9134136,138)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto e
f:m.T0[c].(func(*base.Module,int32))(m,l0)
a=m.M
i=m.ExcPending
if i==0{goto g
}
a:return
h:k= *_i32(a,uint32(l0)+100)
Fn17789(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto i
j:p= *_i32(a,uint32(b))
d= *_i32(a,uint32(p)+48)
if d!=0{goto l
}
b:Fn18829(m,b,9134136,780)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto k
l:m.T0[d].(func(*base.Module,int32))(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn17759(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,j,k,d,l,n,o,p,q,e,r,b,s,f int32
var t,u,v,w,x,c,y int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
if l0==0{goto d
}
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+44)
if o==0{goto e
}
b=Fn18827(m,24,9134136,755)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b!=0{goto f
}
g:c=0
b:y=m.G0
m.G0=y+32
return c
c:base.Wasm_trap_unreachable()
for{}
d:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9134136,747,8436603)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=0
Fn17930(m,16,786690,d,d)
a=m.M
l=m.ExcPending
if l==0{c=0
goto b
}
a:return 0
e:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9134136,751,8436603)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
Fn17930(m,16,786689,e,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=0
goto b
f:f= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=f
t= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=t
u= *_i32(a,uint32(f)+44)
v=m.T0[u].(func(*base.Module,int32)int32)(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto h
}
Fn18829(m,b,9134136,763)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto g
h:c=b
goto b
}
func Fn17849(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,k,g,l,n,d,o,p,h,q,i,j,r,s int32
var c int32
b= *_i32(a,uint32(l0)+40)
e=1
switch l1-e{case 0:goto b
case 1:goto e
case 2:goto c
case 3,4,5,6,7,8:goto d
case 9:goto f
case 10,11:c=e
goto a
default:}
switch l1-128{case 0:goto b
default:case 5:goto c
}
d:c=0
a:return c
f:i= *_i32(a,uint32(b)+12)
if i!=0{c=i
goto a
}
j= *_i32(a,uint32(l0)+44)
if j==0{goto d
}
r=Fn17205(m,j,10,l2,l3)
a=m.M
s=m.ExcPending
if s!=0{goto g
}
return r
c:q= *_i32(a,uint32(b)+16)
return q
b:d=0
if l2<d{c=d
goto a
}
o= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(b)+16)
h=o+p
if h<l2{c=d
goto a
}
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+12)=h-l2
return 1
e:f=0
k= *_i32(a,uint32(b)+12)
if f<k{c=f
goto a
}
g= *_i32(a,uint32(l0)+44)
if g==0{c=1
goto a
}
l=Fn17205(m,g,2,l2,l3)
a=m.M
n=m.ExcPending
if n==0{return l
}
g:return 0
}
func Fn18215(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,g,h,o,b,i,j,p,k,l,n,q,r,e,f,s int32
var t,u,v,w,x,y,z,A,d int32
c=0
if l2<c{d=c
goto b
}
if l0!=0{goto f
}
g:h=Fn18827(m,8,9125948,36)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if h==0{d=c
goto b
}
b=h
h:i= *_i32(a,uint32(b))
if i==0{goto i
}
k=i
j:l= *_i32(a,uint32(b)+4)
if l==0{goto k
}
e=k
f=l
l:if e==0{goto c
}
if f==0{goto c
}
s=Fn18727(m,e,f,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto m
}
c:if l0!=0{goto n
}
d:v= *_i32(a,uint32(b))
Fn17305(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+4)
Fn17305(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn18829(m,b,9125948,47)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
b:return d
f:g= *_i32(a,uint32(l0))
if g!=0{b=g
goto h
}
goto g
a:return 0
i:j=Fn17308(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b))=j
k=j
goto j
k:n=Fn17308(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+4)=n
r= *_i32(a,uint32(b))
e=r
f=n
goto l
m:if l0==0{goto e
}
A= *_i32(a,uint32(l0))
if A!=0{goto e
}
*_i32(a,uint32(l0))=b
e:d=b
goto b
n:u= *_i32(a,uint32(l0))
if u!=0{d=c
goto b
}
goto d
goto d
}
func Fn18369(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,f,c,w,b,x,g,d,h,y,i,j,k,l,e int32
var n,z,o,p,q,A,B,r,C,s,D,E,F,G,H,t int32
u= *_i32(a,uint32(l1)+64)
v= *_i32(a,uint32(l1)+4)
switch l2-1034{case 0:goto f
case 1:c=1
goto b
default:}
if l2!=1087{goto g
}
f:if l2!=1034{goto h
}
f=0
i:c=f
b:w= *_i32(a,uint32(l1)+8)
b=Fn18342(m,v,c,0,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l0==0{goto c
}
g= *_i32(a,uint32(l0))
if g==0{goto c
}
d=l0
h=g
j:y=Fn37990(m,9137268,h)
a=m.M
if y==0{goto k
}
i=d+20
j= *_i32(a,uint32(i))
if j!=0{d=i
h=j
goto j
}
c:k=0
l:if l0==0{goto d
}
l= *_i32(a,uint32(l0))
if l==0{goto d
}
e=l0
n=l
m:z=Fn37990(m,8438167,n)
a=m.M
if z==0{goto n
}
o=e+20
p= *_i32(a,uint32(o))
if p!=0{e=o
n=p
goto m
}
d:q=0
o:if b==0{goto p
}
s=1
D=Fn18347(m,b,k,q,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto q
}
e:Fn18343(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
t=0
r:return t
g:c=3
goto b
h:f=2
goto i
a:return 0
k:k=d
goto l
n:q=e
goto o
p:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9128858,395,8773403)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
r=0
Fn17930(m,5,524304,r,r)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
q:F=Fn18579(m,u,l2,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{t=s
goto r
}
goto e
goto e
}
func Fn18460(m*base.Module,l0 int32)int32{a:=m.M
var g,h,i,j,b,k,c,l,n,o,p,d,q,r,s,t int32
var u,v,w,e,x int32
var f int64
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0)+4)
if j==0{goto b
}
b=Fn18826(m,8,9134155,57)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto b
}
f= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=f
c=base.I32_wrap_i64(f)
l= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=l+1
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+24)
d=m.T0[p].(func(*base.Module,int32)int32)(m,n)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d!=0{goto d
}
r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+28)
m.T0[s].(func(*base.Module,int32))(m,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+4)=0
u= *_i32(a,uint32(b))
Fn18470(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn18829(m,b,9134155,47)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:e=0
e:x=m.G0
m.G0=x+32
return e
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:e=b
goto e
}
func Fn18592(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,b,c,s,f,g,t,i,u,j,v,d,h,k,l,n int32
var o,w,e,p int32
var q,x,y int64
r=m.G0
b=r-80
m.G0=b
c=b+32
if l1==0{f=l2
goto b
}
if l2!=0{f=l2
goto b
}
s=Fn37997(m,l1)
a=m.M
f=s
b: *_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=f
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(c))=8687675
g=b+12
*_i32(a,uint32(g)+16)=0
q=0
*_i64(a,uint32(g)+8)=q
*_i64(a,uint32(g))=q
t= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=t
x= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=x
y= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=y
i=Fn18593(m,l0,b+32)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
if i==0{goto e
}
j=b+32
if j==0{goto f
}
v= *_i32(a,uint32(j)+16)
d=base.B2i32(v!= -1)
g:h= *_i32(a,uint32(b)+48)
if l3==0{goto c
}
if d==0{goto c
}
*_i32(a,uint32(l3))=h
c:k=0
if l2==h{goto h
}
l=k
i:if l!=0{p=k
goto j
}
n=0
o=base.B2i32(d!=n)
if l1==n{e=o
goto a
}
if d==0{e=o
goto a
}
w=0
*_u8(a,uint32(l1+h))=uint8(w)
e=1
a:p=e&i
j:m.G0=b+80
return p
d:return 0
e:e=0
goto a
f:d=0
goto g
h:l=d
goto i
}
func Fn18594(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,b,c,s,f,g,t,i,u,j,v,d,h,k,l,n int32
var o,w,e,p int32
var q,x,y int64
r=m.G0
b=r-80
m.G0=b
c=b+32
if l1==0{f=l2
goto b
}
if l2!=0{f=l2
goto b
}
s=Fn37997(m,l1)
a=m.M
f=s
b: *_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=f
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=4
*_i32(a,uint32(c))=8687675
g=b+12
*_i32(a,uint32(g)+16)=0
q=0
*_i64(a,uint32(g)+8)=q
*_i64(a,uint32(g))=q
t= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=t
x= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=x
y= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=y
i=Fn18593(m,l0,b+32)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
if i==0{goto e
}
j=b+32
if j==0{goto f
}
v= *_i32(a,uint32(j)+16)
d=base.B2i32(v!= -1)
g:h= *_i32(a,uint32(b)+48)
if l3==0{goto c
}
if d==0{goto c
}
*_i32(a,uint32(l3))=h
c:k=0
if l2==h{goto h
}
l=k
i:if l!=0{p=k
goto j
}
n=0
o=base.B2i32(d!=n)
if l1==n{e=o
goto a
}
if d==0{e=o
goto a
}
w=0
*_u8(a,uint32(l1+h))=uint8(w)
e=1
a:p=e&i
j:m.G0=b+80
return p
d:return 0
e:e=0
goto a
f:d=0
goto g
h:l=d
goto i
}
func Fn18892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,y,b,g,c,z,h,A,B,C,d,D,E,F,o,p int32
var i,e,G,j,H,I,J,f,q,r,l,s,K,t,u,n int32
var L,N,v,w,x int32
k=0
if l3==k{goto h
}
y= *_i32(a,uint32(l3))
b=y
i:if l0!=0{goto j
}
if 0<b{goto k
}
return 1
h:b= -1
goto i
e:return x
k:i=l2
e=k
l:G= *_i32(a,uint32(i))
if G==0{goto m
}
j=0
if l3==j{f=j
goto a
}
if e<0{f=j
goto a
}
H= *_i32(a,uint32(l3))
if H<=e{f=j
goto a
}
I= *_i32(a,uint32(l3)+4)
J= *_i32(a,uint32(I+e<<2))
f=J
a:q= *_i32(a,uint32(i))
if l1==0{goto b
}
if q==0{goto b
}
r= *_i32(a,uint32(l1))
if r==0{goto b
}
l=l1
s=r
n:K=Fn37990(m,q,s)
a=m.M
if K==0{goto o
}
t=l+20
u= *_i32(a,uint32(t))
if u!=0{l=t
s=u
goto n
}
b:n=0
p:if n==0{goto c
}
if f==0{goto c
}
L=Fn18910(m,n,f)
a=m.M
N=m.ExcPending
if N!=0{goto f
}
if L!=0{goto c
}
return 0
q:g=l2
c=k
r:z= *_i32(a,uint32(g))
if z==0{goto s
}
h=0
if l3==h{d=h
goto d
}
if c<0{d=h
goto d
}
A= *_i32(a,uint32(l3))
if A<=c{d=h
goto d
}
B= *_i32(a,uint32(l3)+4)
C= *_i32(a,uint32(B+c<<2))
d=C
d:if d==0{goto g
}
D= *_i32(a,uint32(g))
E=Fn18882(m,l0,D,d)
a=m.M
F=m.ExcPending
if F!=0{goto f
}
if E!=0{goto g
}
return 0
j:if 0<b{goto q
}
return 1
t:x=o
goto e
s:return 1
g:o=1
p=c+o
if b!=p{g=g+4
c=p
goto r
}
goto t
f:return 0
u:x=v
goto e
m:return 1
c:v=1
w=e+v
if b!=w{i=i+4
e=w
goto l
}
goto u
o:n=l
goto p
}
func Fn18932(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,c,i,j,k,l,d,n,o,p,e,q,r,b,s int32
var f int32
if l0==0{goto b
}
j= *_i32(a,uint32(l0)+4)
switch j-5{case 0:goto c
default:case 2:goto d
}
Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9123201,1721,8636314)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=0
Fn17930(m,15,129,b,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=b
e:return f
b:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9123201,1712,8636314)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,15,786690,c,c)
a=m.M
i=m.ExcPending
if i==0{return 0
}
a:return 0
d: *_i32(a,uint32(l0)+16)=l2
e= *_i32(a,uint32(l0)+8)
if e==0{f=1
goto e
}
*_i32(a,uint32(e))=l1
return 1
c:if l1==0{goto f
}
*_i32(a,uint32(l0)+16)=0
o=Fn18916(m,l0,l1,l2,5)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return o
f:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9123201,1454,8846928)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,15,786690,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
}
func Fn19033(m*base.Module,l0 int32)int32{b:=m.M
var a,c,f,g,k,l,n,o,h,i,e,d,j int32
a= -2048
c=3
f=0
b:g=f<<3
k=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[147]))))
if k==0{goto c
}
l=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[148]))))
if l==0{goto d
}
n=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[149]))))
if n==0{goto e
}
o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+uint32(_consts[150]))))
if o==0{goto f
}
h=4
i=a+32
if i!=0{a=i
c=c+h
f=f+h
goto b
}
return 0
a:j=1
*(*uint8)(unsafe.Add(b,uint32(d)+4))=uint8(j)
*(*int32)(unsafe.Add(b,uint32(l0)))=e
*(*int32)(unsafe.Add(b,uint32(d)))=0
return j
f:e=c
d=a+28164088
goto a
e:e=c-1
d=g+28162032
goto a
d:e=c-2
d=g+28162024
goto a
c:e=c-3
d=g+28162016
goto a
}
func Fn19230(m*base.Module,l0 int32)int32{a:=m.M
var b,d,h,i,j,k,e,l,n,o,p,f,q,r,s,t int32
var g,u,v,w,x,c int32
b=0
d= *_i32(a,uint32(l0)+4)
if d==b{c=b
goto a
}
h= *_i32(a,uint32(d)+4)
i= *_i32(a,uint32(h))
if base.B2i32(i==1)==0{c=b
goto a
}
j= *_i32(a,uint32(d))
Fn19015(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(d)+8)=0
e= *_i32(a,uint32(l0)+4)
if e==0{c=b
goto a
}
l= *_i32(a,uint32(e)+20)
n= *_i32(a,uint32(l))
if base.B2i32(n==1)==0{c=b
goto a
}
o= *_i32(a,uint32(e)+16)
Fn19015(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
*_i32(a,uint32(e)+24)=0
f= *_i32(a,uint32(l0)+4)
if f==0{c=b
goto a
}
q= *_i32(a,uint32(f)+36)
r= *_i32(a,uint32(q))
if base.B2i32(r==1)==0{c=b
goto a
}
s= *_i32(a,uint32(f)+32)
Fn19015(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(f)+40)=0
g= *_i32(a,uint32(l0)+4)
if g==0{c=b
goto a
}
u= *_i32(a,uint32(g)+52)
v= *_i32(a,uint32(u))
if base.B2i32(v==1)==0{c=b
goto a
}
w= *_i32(a,uint32(g)+48)
Fn19015(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(g)+56)=0
c=1
a:return c
b:return 0
}
func Fn19271(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,c,u,v,w,i,x,y,b,z,j,g,A,f,B,k int32
var l,n,C,d,D,E,F,G,H,I,o,J,h,K int32
var p,q,r,L,N,O,s,P,Q,t int64
_=D
e=0
c=Fn19292(m,e,e,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{goto d
}
y=m.G0
b=y-32
m.G0=b
z=Fn14000(m)
a=m.M
*_i32(a,uint32(b))=z
*_i32(a,uint32(b)+4)=0
j=16
g=b+j
A=m.G0
f=A-j
m.G0=f
B= *(*int32)(unsafe.Add(a,_consts[151]))
k=Fn37745(m,B,1,f+8)
a=m.M
if k!=0{goto e
}
l=0
*_i32(a,uint32(g)+12)=l
p= *_i64(a,uint32(f)+8)
q=1000000000
r=base.I64_div_u_s(p,q)
*_i64(a,uint32(g))=r
L=p-r*q
*_u32(a,uint32(g)+8)=uint32(L)
n=l
f:m.G0=f+16
if n==0{goto g
}
C=m.G0
d=C-16
m.G0=d
*_i64(a,uint32(d)+8)=0
s=1000000000
D=Fn37745(m,0,s,d+8)
a=m.M
P= *_i64(a,uint32(d)+8)
Q=base.I64_div_u_s(P,s)
m.G0=d+16
t=Q
h: *_i64(a,uint32(b)+8)=t
E=Fn19298(m,c,b,16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
m.G0=b+32
if E==0{h=e
goto b
}
if l3!=0{goto i
}
c:I= *_i32(a,uint32(c)+4)
o=0
*_i32(a,uint32(c)+28)=o
J= *_i32(a,uint32(c))
*_i32(a,uint32(c))=o
*_i32(a,uint32(l0))=J
h=I
b:Fn19293(m,c)
a=m.M
K=m.ExcPending
if K==0{return h
}
a:return 0
d:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9132750,84,8987914)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=0
Fn17930(m,36,524324,i,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
e: *(*int32)(unsafe.Add(a,_consts[16]))=k
n= -1
goto f
g:N=int64(*_i32(a,uint32(b)+24))
O= *_i64(a,uint32(b)+16)
t=N+O<<32
goto h
i:G=Fn19298(m,c,l3,l4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{h=e
goto b
}
goto c
goto c
}
func Fn19595(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,p,c,f,q,b,g,r,h,s,t,d,u,i,v,j int32
var k,w,x,l,y,n,z,o int32
e=Fn17006(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
c= *_i32(a,uint32(l0)+52)
f= *_i32(a,uint32(c)+4)
if f==0{goto b
}
q= *_i32(a,uint32(c))
if q!=e{goto c
}
h=f
d:s=Fn18840(m,h,9126201,50)
a=m.M
t=m.ExcPending
if t==0{return s
}
a:return 0
b:if l1!=0{goto e
}
o=0
f:return o
c:b=c+12
g:g= *_i32(a,uint32(b+4))
if g==0{goto b
}
r= *_i32(a,uint32(b))
if e!=r{b=b+12
goto g
}
h=g
goto d
e:d=Fn17004(m,l1,0,10)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d==0{goto h
}
i=Fn19784(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i!=0{n=i
goto i
}
j=176
k=524322
j:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9127126,j,9315785)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
l=0
Fn17930(m,34,k,l,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
n=0
i:Fn17307(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
o=n
goto f
h:j=174
k=524301
goto j
}
func Fn19832(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var h,c,d,i,j,e,k,l,f,n,g,o,a int32
h=m.G0
c=h-96
m.G0=c
d=57
if l0==0{a=d
goto a
}
i=Fn18588(m,l0,9323131)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
if i==0{a=d
goto a
}
e=58
k=Fn18592(m,l0,c+16,80,c+12)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k==0{a=e
goto a
}
f=Fn19066(m,c+16)
b=m.M
n=m.ExcPending
if n!=0{goto b
}
if f!=415{goto e
}
if l1==794{goto c
}
if l1== -1{goto c
}
a=59
a:m.G0=c+96
return a
b:return 0
d:a=0
goto a
f: *(*int32)(unsafe.Add(b,uint32(l2)))=g& -65537
goto d
e:if f!=715{a=e
goto a
}
if l1==795{goto g
}
if l1!= -1{a=59
goto a
}
g:g= *(*int32)(unsafe.Add(b,uint32(l2)))
if g&131072!=0{goto f
}
a=60
goto a
c:o=int32(*(*uint8)(unsafe.Add(b,uint32(l2)+2)))
if o&1!=0{goto d
}
a=60
goto a
}
func Fn19903(m*base.Module,l0 int32)int32{a:=m.M
var j,r,k,b,c,s,t,u,d,g,v,w,x,l,y,z int32
var A,n,B,o,C,D,p,E,h,i,e,F,G,H,f,I int32
var J,K,L,q int32
j=0
if l0==j{goto e
}
r= *_i32(a,uint32(l0))
k=r
f:if 0<k{goto g
}
h:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9118514,2600,8552013)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
p=0
Fn17930(m,11,107,p,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
b:return 1
i:h=b+1
j:i=h-2
e=0
if l0==e{f=e
goto c
}
if i<0{f=e
goto c
}
F= *_i32(a,uint32(l0))
if F<=i{f=e
goto c
}
G= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(G+i<<2))
f=H
c:I=Fn19828(m,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn18559(m,I,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto k
}
return 0
e:k= -1
goto f
g:b=j
l:c=0
if l0==c{d=c
goto d
}
if b<0{d=c
goto d
}
s= *_i32(a,uint32(l0))
if s<=b{d=c
goto d
}
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t+b<<2))
d=u
d:g=Fn19828(m,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g==0{goto m
}
z=Fn18569(m,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto n
}
n=b+1
if l0==0{goto o
}
B= *_i32(a,uint32(l0))
o=B
p:if n<o{b=n
goto l
}
goto h
a:return 0
m:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9118514,2592,8552013)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
l=0
Fn17930(m,11,108,l,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
n:if b==0{goto b
}
goto i
o:o= -1
goto p
k:q=h-1
if 2<=q{h=q
goto j
}
goto b
goto b
}
func Fn19939(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,g,n,o,p,c,q,r,h,b,d,s,t,u,e int32
var f,v,w,x,y,i,z,j,A,B int32
if l0==0{goto d
}
o= *_i32(a,uint32(l0)+40)
Fn19451(m,o,12028)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if l1==0{goto e
}
c=Fn19435(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=0{goto f
}
g: *_i32(a,uint32(l0)+40)=c
if c==0{goto h
}
if l1==0{goto i
}
r= *_i32(a,uint32(l1))
h=r
j:if h<=0{goto c
}
b=0
k:d=0
if l1==d{e=d
goto b
}
if b<0{e=d
goto b
}
s= *_i32(a,uint32(l1))
if s<=b{e=d
goto b
}
t= *_i32(a,uint32(l1)+4)
u= *_i32(a,uint32(t+b<<2))
e=u
b:f=Fn19072(m,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if f==0{goto l
}
w= *_i32(a,uint32(l0)+40)
x=Fn19448(m,w,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto m
}
Fn17014(m,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
d:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9126223,613,8595974)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
g=0
Fn17930(m,11,786690,g,g)
a=m.M
n=m.ExcPending
if n==0{return 0
}
a:return 0
e: *_i32(a,uint32(l0)+40)=0
return 1
f: *_i32(a,uint32(c)+24)=12258
goto g
h:return 0
c:B= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=B|128
return 1
i:h= -1
goto j
l:return 0
m:i=b+1
if l1==0{goto n
}
z= *_i32(a,uint32(l1))
j=z
o:if j<=i{goto c
}
b=i
goto k
n:j= -1
goto o
}
func Fn20096(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,q,c,i,d,g,h,j,r,k,e,l,n,o,s,t int32
var p,u,v,w,x,y,f int32
b=0
q=m.G0
c=q-16
m.G0=c
if l0==b{f=b
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=l1
g=i
h=b
j=b
d:r=Fn37990(m,8464842,g)
a=m.M
if r!=0{goto e
}
if h!=0{goto f
}
k=d
e=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
g=n
h=k
j=e
goto d
}
if e==0{goto a
}
o= *_i32(a,uint32(l0+8))
if o!=0{goto h
}
p=9844351
i:u=Fn18915(m,e,p)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
Fn17929(m,9112371,38,8675518)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(c))=g
Fn17930(m,57,252,9040380,c)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:k=h
e=j
goto g
h:s=Fn18080(m,o)
a=m.M
t=m.ExcPending
if t==0{p=s
goto i
}
b:return 0
}
func Fn20658(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,p,q,c,d,g,e,r,h,s,f,i,t,j,k int32
var u,l,v,n int32
o=m.G0
b=o-16
m.G0=b
p=Fn18855(m,l1,192,b+12)
a=m.M
q=m.ExcPending
if q!=0{return 0
}
if p==0{n=0
}else{c=0
for{d=1
g= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=g+d
e=l0+c
r= *_i32(a,uint32(e+12))
h= *_i32(a,uint32(e+8))
s= *_i32(a,uint32(e))
f=4
i= *_i32(a,uint32(e+f))
t=s|i<<6
*_u8(a,uint32(g))=uint8(t)
j= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=j+d
k=2
u=h<<(uint(f)%32)|int32(uint32(i)>>(uint(k)%32))
*_u8(a,uint32(j))=uint8(u)
l= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=l+d
v=r<<(uint(k)%32)|int32(uint32(h)>>(uint(f)%32))
*_u8(a,uint32(l))=uint8(v)
if uint32(c)<1008{c=c+16
continue
}
break
break
}
n=d
}
m.G0=b+16
return n
}
func Fn21581(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,q,c,i,d,g,h,j,r,k,e,l,n,o,s,p int32
var t,u,v,w,x,f int32
b=0
q=m.G0
c=q-16
m.G0=c
if l0==b{f=b
goto c
}
if l1==0{goto a
}
i= *_i32(a,uint32(l1))
if i==0{goto a
}
d=l1
g=i
h=b
j=b
d:r=Fn37990(m,8872313,g)
a=m.M
if r!=0{goto e
}
if h!=0{goto f
}
k=d
e=d
g:l=d+20
n= *_i32(a,uint32(l))
if n!=0{d=l
g=n
h=k
j=e
goto d
}
if e==0{goto a
}
o= *_i32(a,uint32(l0+4))
if o!=0{goto h
}
p=64
i:t=Fn18902(m,e,p)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t!=0{goto a
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
Fn17929(m,9112051,124,8674954)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(c))=g
Fn17930(m,57,252,9040380,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
f=0
goto c
a:f=1
goto c
e:k=h
e=j
goto g
h:s= *_i32(a,uint32(o)+8)
p=s
goto i
b:return 0
}
func Fn21932(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ak,i,al,c,d,am,an,s,T,g,ao,U,t,u,v,V int32
var e,j,k,W,X,w,x,Y,ap,y,Z,z,aa,aq,A,B int32
var C,ab,f,l,n,ac,ad,D,E,ae,ar,as,h,o,F,at int32
var p,au,b,q,r,G,H,I,J,af,ag,ah,K,ai,L,av int32
var aw,ax,ay,az,aA,aB,aC,aj int32
var N,O,P,Q,R,S,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int64
var aN,aO int64
ak=m.G0
i=ak-16
m.G0=i
al= *_i32(a,uint32(l1))
c= *_i32(a,uint32(al)+4)
d=Fn18826(m,c,9121808,371)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if d==0{goto g
}
s=0
T= *_i32(a,uint32(l1)+40)
if T==s{G=s
goto b
}
g= *_i32(a,uint32(l1))
ao= *_i32(a,uint32(g)+4)
if c!=ao{G=s
goto b
}
U= *_i32(a,uint32(g)+40)
if 0<U{goto h
}
ar= *_i32(a,uint32(g)+24)
as= *_i32(a,uint32(l1)+24)
h=as
o=d+ar
F=g
c:at= *_i32(a,uint32(F)+24)
p=o+at
aD= *_i64(a,uint32(h)+24)
*_i64(a,uint32(p)+24)=aD
aE= *_i64(a,uint32(h)+16)
*_i64(a,uint32(p)+16)=aE
aF= *_i64(a,uint32(h)+8)
*_i64(a,uint32(p)+8)=aF
aG= *_i64(a,uint32(h))
*_i64(a,uint32(p))=aG
au= *_i32(a,uint32(g)+12)
b=o+au
q= *_i32(a,uint32(l1)+28)
aH= *_i64(a,uint32(q)+24)
*_i64(a,uint32(b)+24)=aH
aI= *_i64(a,uint32(q)+16)
*_i64(a,uint32(b)+16)=aI
aJ= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+8)=aJ
aK= *_i64(a,uint32(q))
*_i64(a,uint32(b))=aK
r= *_i32(a,uint32(l1)+44)
aL= *_i64(a,uint32(r)+8)
*_i64(a,uint32(b)+40)=aL
aM= *_i64(a,uint32(r)+16)
*_i64(a,uint32(b)+48)=aM
aN= *_i64(a,uint32(r)+24)
*_i64(a,uint32(b)+56)=aN
aO= *_i64(a,uint32(r))
*_i64(a,uint32(b)+32)=aO
G=1
b:if G!=0{goto i
}
Fn18831(m,d,c,9121808,377)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
j:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9121808,382,9112901)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l1))
aA= *_i32(a,uint32(az))
*_i32(a,uint32(i))=aA
Fn17930(m,57,158,9072435,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
k:Fn20904(m,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aj=0
l:m.G0=i+16
return aj
a:return 0
g:Fn18831(m,0,c,9121808,377)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto k
h:t=T
u=U
v=d
m:V=0
e=V
N=0
j=v
k=V
n:W=e+12
O=int64(*_u16(a,uint32(t+k)))
if e<=51{goto o
}
*_i64(a,uint32(j))=O<<(uint(base.I64_extend_i32_u(e))%64)|N
X=j+8
if W==64{goto p
}
P=int64(uint64(O)>>(uint(base.I64_extend_i32_u(64-e))%64))
w=X
x=e-52
d:if uint32(k)<510{e=x
N=P
j=w
k=k+2
goto n
}
Y=1
if Y<u{t=t+512
u=u-Y
v=v+384
goto m
}
ap= *_i32(a,uint32(g)+24)
y=d+ap
Z= *_i32(a,uint32(l1)+24)
z= *_i32(a,uint32(l1))
aa= *_i32(a,uint32(z)+40)
if aa<=0{h=Z
o=y
F=z
goto c
}
aq= *_i32(a,uint32(l1)+32)
A=aq
B=aa
C=y
q:ab=0
f=ab
Q=0
l=C
n=ab
r:ac=f+12
R=int64(*_u16(a,uint32(A+n)))
if f<=51{goto s
}
*_i64(a,uint32(l))=R<<(uint(base.I64_extend_i32_u(f))%64)|Q
ad=l+8
if ac==64{goto t
}
S=int64(uint64(R)>>(uint(base.I64_extend_i32_u(64-f))%64))
D=ad
E=f-52
e:if uint32(n)<510{f=E
Q=S
l=D
n=n+2
goto r
}
ae=1
if ae<B{A=A+512
B=B-ae
C=C+384
goto q
}
h=Z
o=y
F=z
goto c
o:P=O<<(uint(base.I64_extend_i32_u(e))%64)|N
w=j
x=W
goto d
p:P=0
w=X
x=0
goto d
s:S=R<<(uint(base.I64_extend_i32_u(f))%64)|Q
D=l
E=ac
goto e
t:S=0
D=ad
E=0
goto e
i:H=0
if c==H{L=H
goto f
}
I=d
J=l0
af=c
u:ag=int32(*_u8(a,uint32(I)))
ah=int32(*_u8(a,uint32(J)))
if ag==ah{goto v
}
L=ag-ah
f:Fn18831(m,d,c,9121808,377)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if L!=0{goto j
}
aj=1
goto l
v:K=1
ai=af-K
if ai!=0{I=I+K
J=J+K
af=ai
goto u
}
L=H
goto f
}
func Fn22060(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,c,l,d,n,e,o,p,q,v,r,f,w,h,s int32
var i,t,x,j,k,u,y int32
g=0
b=int32(*_i8(a,uint32(l1)))
if uint32(l2)<2{j=b
k=g
goto a
}
c=l2-1
if l2!=2{goto b
}
s=b
i=g
c:t=int32(*_u8(a,uint32(l1+i)+1))
x=s<<1|int32(uint32(t)>>7)
*_u8(a,uint32(l0+i))=uint8(x)
j=t
k=c
a:if l2==16{goto d
}
u=27
e:y=int32(uint32(b)>>7)&u^j<<1
*_u8(a,uint32(l0+k))=uint8(y)
return
b:l=b
d=g
f:n=l0+d
e=1
o=l1+d
p=int32(*_u8(a,uint32(o+e)))
q=7
v=l<<(uint(e)%32)|int32(uint32(p)>>(uint(q)%32))
*_u8(a,uint32(n))=uint8(v)
r=2
f=int32(*_u8(a,uint32(o+r)))
w=p<<(uint(e)%32)|int32(uint32(f)>>(uint(q)%32))
*_u8(a,uint32(n+e))=uint8(w)
h=d+r
if c&-2!=h{l=f
d=h
goto f
}
if c&1==0{j=f
k=c
goto a
}
s=f
i=h
goto c
d:u= -121
goto e
}
func Fn22234(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,o,b,p,c,f,q,r,s,t,u,v,w,x,h,i int32
var y,j,k,g,l,z,A,B,d int32
var n,C,D int64
e=0
o=m.G0
b=o-80
m.G0=b
p= *_i32(a,uint32(l0)+12)
if p==32768{goto c
}
h= *_i32(a,uint32(l0)+336)
if h!=0{goto d
}
g=e
e:if l4!=g{goto f
}
l=0
g:if l!=0{d=e
goto a
}
z= *_i32(a,uint32(l0)+8)
A=Fn18217(m,l3,l4,l1,l2,z)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
d=A
a:m.G0=b+80
return d
c:c=b+32
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8909969
f=b+12
*_i32(a,uint32(f)+16)=0
n=0
*_i64(a,uint32(f)+8)=n
*_i64(a,uint32(f))=n
q= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=q
C= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=C
D= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=D
r=Fn22235(m,l0,b+32)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r==0{d=e
goto a
}
t= *_i32(a,uint32(l0)+340)
u=Fn17992(m,t,l3,l4)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if u<=0{d=e
goto a
}
w=Fn22236(m,l0)
a=m.M
x=m.ExcPending
if x==0{d=w
goto a
}
b:return 0
d:i=Fn18082(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
j=0
if j<i{goto h
}
k=j
i:g=k
goto e
h:k=i
goto i
f:l=g
goto g
}
func Fn22770(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,be,ce,bf,bV,cf,cg,ch,ci,b,bW,o,bg,r,Y,bh int32
var bi,bj,bk,bl,h,Z,aE,aa,j,ab,aF,ac,ad,bm,bn,bo int32
var bp,ae,af,ag,ah,bq,br,bs,bt,ai,aj,ak,al,bu,bv,bw int32
var am,s,t,d,u,aG,v,k,w,aH,x,y,z,A,B,C int32
var D,E,F,G,an,bx,by,bX,e,aI,aJ,aK,aL,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,aV,bY,bz,bZ,b0,b1,b2,b3,bA,b4 int32
var cj,ck,cl,cm,c,b5,p,bB,H,ao,bC,bD,bE,bF,bG,i int32
var ap,aW,aq,l,ar,aX,as,at,bH,bI,bJ,bK,au,av,aw,ax int32
var bL,bM,bN,bO,ay,az,aA,aB,bP,bQ,bR,aC,I,J,f,K int32
var aY,L,n,N,aZ,O,P,Q,R,S,T,U,V,W,X,aD int32
var bS,bT,b6,g,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,b7,bU,b8,b9,ca,cb,cc,cn,co,cp,cq,cr,cd int32
var cs int64
if 16<=uint32(l3){goto a
}
cd=0
b:return cd
a:q=l0+24
be= *_i32(a,uint32(l0)+88)
ce=128
*_u8(a,uint32(q+be))=uint8(ce)
bf=be+1
if uint32(bf)<57{goto c
}
bV=63-be
if bV!=0{goto d
}
e:cf= *_i32(a,uint32(l0))
cg= *_i32(a,uint32(l0)+4)
ch= *_i32(a,uint32(l0)+8)
ci= *_i32(a,uint32(l0)+12)
b=q
bW=1
o=cg
bg=cf
r=ch
Y=ci
f:bh= *_i32(a,uint32(b+12))
bi= *_i32(a,uint32(b+4))
bj= *_i32(a,uint32(b+8))
bk= *_i32(a,uint32(b))
bl= *_i32(a,uint32(b+16))
h=3
Z=base.I32_rotl(bk+((r^Y)&o^Y+bg),h)
aE=7
aa=base.I32_rotl(Y+bi+(Z&(o^r)^r),aE)
j=11
ab=base.I32_rotl(r+bj+(aa&(Z^o)^o),j)
aF=19
ac=base.I32_rotl(o+bh+(ab&(Z^aa)^Z),aF)
ad=base.I32_rotl(bl+Z+(ac&(ab^aa)^aa),h)
bm= *_i32(a,uint32(b+32))
bn= *_i32(a,uint32(b+28))
bo= *_i32(a,uint32(b+24))
bp= *_i32(a,uint32(b+20))
ae=base.I32_rotl(aa+bp+(ad&(ac^ab)^ab),aE)
af=base.I32_rotl(ab+bo+(ae&(ac^ad)^ac),j)
ag=base.I32_rotl(ac+bn+(af&(ae^ad)^ad),aF)
ah=base.I32_rotl(ad+bm+(ag&(af^ae)^ae),h)
bq= *_i32(a,uint32(b+48))
br= *_i32(a,uint32(b+44))
bs= *_i32(a,uint32(b+40))
bt= *_i32(a,uint32(b+36))
ai=base.I32_rotl(ae+bt+(ah&(af^ag)^af),aE)
aj=base.I32_rotl(af+bs+(ai&(ag^ah)^ag),j)
ak=base.I32_rotl(ag+br+(aj&(ai^ah)^ah),aF)
al=base.I32_rotl(ah+bq+(ak&(ai^aj)^ai),h)
bu= *_i32(a,uint32(b+60))
bv= *_i32(a,uint32(b+56))
bw= *_i32(a,uint32(b+52))
am=base.I32_rotl(ai+bw+(al&(ak^aj)^aj),aE)
s=base.I32_rotl(aj+bv+(am&(ak^al)^ak),j)
t=base.I32_rotl(ak+bu+(s&(al^am)^al),aF)
d=1518500249
u=base.I32_rotl(bk+al+(t&(s|am)|s&am)+d,h)
aG=5
v=base.I32_rotl(am+bl+(u&(s|t)|s&t)+d,aG)
k=9
w=base.I32_rotl(s+bm+(v&(u|t)|u&t)+d,k)
aH=13
x=base.I32_rotl(t+bq+(w&(v|u)|v&u)+d,aH)
y=base.I32_rotl(bi+u+(x&(v|w)|v&w)+d,h)
z=base.I32_rotl(v+bp+(y&(x|w)|x&w)+d,aG)
A=base.I32_rotl(w+bt+(z&(x|y)|x&y)+d,k)
B=base.I32_rotl(x+bw+(A&(z|y)|z&y)+d,aH)
C=base.I32_rotl(bj+y+(B&(z|A)|z&A)+d,h)
D=base.I32_rotl(z+bo+(C&(B|A)|B&A)+d,aG)
E=base.I32_rotl(A+bs+(D&(B|C)|B&C)+d,k)
F=base.I32_rotl(B+bv+(E&(D|C)|D&C)+d,aH)
G=base.I32_rotl(bh+C+(F&(D|E)|D&E)+d,h)
an=base.I32_rotl(D+bn+(G&(F|E)|F&E)+d,aG)
bx=base.I32_rotl(E+br+(an&(F|G)|F&G)+d,k)
by=base.I32_rotl(F+bu+(bx&(an|G)|an&G)+d,aH)
bX=by^bx
e=1859775393
aI=base.I32_rotl(bk+G+(bX^an)+e,h)
aJ=base.I32_rotl(an+bm+(aI^bX)+e,k)
aK=base.I32_rotl(bx+bl+(aJ^(aI^by))+e,j)
aL=15
aM=base.I32_rotl(by+bq+(aJ^aI^aK)+e,aL)
aN=base.I32_rotl(bj+aI+(aK^aJ^aM)+e,h)
aO=base.I32_rotl(aJ+bs+(aK^aM^aN)+e,k)
aP=base.I32_rotl(aK+bo+(aO^(aM^aN))+e,j)
aQ=base.I32_rotl(aM+bv+(aO^aN^aP)+e,aL)
aR=base.I32_rotl(bi+aN+(aP^aO^aQ)+e,h)
aS=base.I32_rotl(aO+bt+(aP^aQ^aR)+e,k)
aT=base.I32_rotl(aP+bp+(aS^(aQ^aR))+e,j)
aU=base.I32_rotl(aQ+bw+(aS^aR^aT)+e,aL)
aV=base.I32_rotl(bh+aR+(aT^aS^aU)+e,h)
bY=bg+aV
*_i32(a,uint32(l0))=bY
bz=base.I32_rotl(aS+br+(aT^aU^aV)+e,k)
bZ=bz+Y
*_i32(a,uint32(l0)+12)=bZ
b0=base.I32_rotl(aT+bn+(aU^aV^bz)+e,j)
b1=b0+r
*_i32(a,uint32(l0)+8)=b1
b2=base.I32_rotl(aU+bu+(bz^aV^b0)+e,aL)+o
*_i32(a,uint32(l0)+4)=b2
b3=bW-1
if b3!=0{b=b- -64
bW=b3
o=b2
bg=bY
r=b1
Y=bZ
goto f
}
bA=0
g:b4=56-bA
if b4!=0{goto h
}
i:cs= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+80)=cs
cj= *_i32(a,uint32(l0))
ck= *_i32(a,uint32(l0)+4)
cl= *_i32(a,uint32(l0)+8)
cm= *_i32(a,uint32(l0)+12)
c=q
b5=1
p=ck
bB=cj
H=cl
ao=cm
j:bC= *_i32(a,uint32(c+12))
bD= *_i32(a,uint32(c+4))
bE= *_i32(a,uint32(c+8))
bF= *_i32(a,uint32(c))
bG= *_i32(a,uint32(c+16))
i=3
ap=base.I32_rotl(bF+((H^ao)&p^ao+bB),i)
aW=7
aq=base.I32_rotl(ao+bD+(ap&(p^H)^H),aW)
l=11
ar=base.I32_rotl(H+bE+(aq&(ap^p)^p),l)
aX=19
as=base.I32_rotl(p+bC+(ar&(ap^aq)^ap),aX)
at=base.I32_rotl(bG+ap+(as&(ar^aq)^aq),i)
bH= *_i32(a,uint32(c+32))
bI= *_i32(a,uint32(c+28))
bJ= *_i32(a,uint32(c+24))
bK= *_i32(a,uint32(c+20))
au=base.I32_rotl(aq+bK+(at&(as^ar)^ar),aW)
av=base.I32_rotl(ar+bJ+(au&(as^at)^as),l)
aw=base.I32_rotl(as+bI+(av&(au^at)^at),aX)
ax=base.I32_rotl(at+bH+(aw&(av^au)^au),i)
bL= *_i32(a,uint32(c+48))
bM= *_i32(a,uint32(c+44))
bN= *_i32(a,uint32(c+40))
bO= *_i32(a,uint32(c+36))
ay=base.I32_rotl(au+bO+(ax&(av^aw)^av),aW)
az=base.I32_rotl(av+bN+(ay&(aw^ax)^aw),l)
aA=base.I32_rotl(aw+bM+(az&(ay^ax)^ax),aX)
aB=base.I32_rotl(ax+bL+(aA&(ay^az)^ay),i)
bP= *_i32(a,uint32(c+60))
bQ= *_i32(a,uint32(c+56))
bR= *_i32(a,uint32(c+52))
aC=base.I32_rotl(ay+bR+(aB&(aA^az)^az),aW)
I=base.I32_rotl(az+bQ+(aC&(aA^aB)^aA),l)
J=base.I32_rotl(aA+bP+(I&(aB^aC)^aB),aX)
f=1518500249
K=base.I32_rotl(bF+aB+(J&(I|aC)|I&aC)+f,i)
aY=5
L=base.I32_rotl(aC+bG+(K&(I|J)|I&J)+f,aY)
n=9
N=base.I32_rotl(I+bH+(L&(K|J)|K&J)+f,n)
aZ=13
O=base.I32_rotl(J+bL+(N&(L|K)|L&K)+f,aZ)
P=base.I32_rotl(bD+K+(O&(L|N)|L&N)+f,i)
Q=base.I32_rotl(L+bK+(P&(O|N)|O&N)+f,aY)
R=base.I32_rotl(N+bO+(Q&(O|P)|O&P)+f,n)
S=base.I32_rotl(O+bR+(R&(Q|P)|Q&P)+f,aZ)
T=base.I32_rotl(bE+P+(S&(Q|R)|Q&R)+f,i)
U=base.I32_rotl(Q+bJ+(T&(S|R)|S&R)+f,aY)
V=base.I32_rotl(R+bN+(U&(S|T)|S&T)+f,n)
W=base.I32_rotl(S+bQ+(V&(U|T)|U&T)+f,aZ)
X=base.I32_rotl(bC+T+(W&(U|V)|U&V)+f,i)
aD=base.I32_rotl(U+bI+(X&(W|V)|W&V)+f,aY)
bS=base.I32_rotl(V+bM+(aD&(W|X)|W&X)+f,n)
bT=base.I32_rotl(W+bP+(bS&(aD|X)|aD&X)+f,aZ)
b6=bT^bS
g=1859775393
a0=base.I32_rotl(bF+X+(b6^aD)+g,i)
a1=base.I32_rotl(aD+bH+(a0^b6)+g,n)
a2=base.I32_rotl(bS+bG+(a1^(a0^bT))+g,l)
a3=15
a4=base.I32_rotl(bT+bL+(a1^a0^a2)+g,a3)
a5=base.I32_rotl(bE+a0+(a2^a1^a4)+g,i)
a6=base.I32_rotl(a1+bN+(a2^a4^a5)+g,n)
a7=base.I32_rotl(a2+bJ+(a6^(a4^a5))+g,l)
a8=base.I32_rotl(a4+bQ+(a6^a5^a7)+g,a3)
a9=base.I32_rotl(bD+a5+(a7^a6^a8)+g,i)
ba=base.I32_rotl(a6+bO+(a7^a8^a9)+g,n)
bb=base.I32_rotl(a7+bK+(ba^(a8^a9))+g,l)
bc=base.I32_rotl(a8+bR+(ba^a9^bb)+g,a3)
bd=base.I32_rotl(bC+a9+(bb^ba^bc)+g,i)
b7=bB+bd
*_i32(a,uint32(l0))=b7
bU=base.I32_rotl(ba+bM+(bb^bc^bd)+g,n)
b8=bU+ao
*_i32(a,uint32(l0)+12)=b8
b9=base.I32_rotl(bb+bI+(bc^bd^bU)+g,l)
ca=b9+H
*_i32(a,uint32(l0)+8)=ca
cb=base.I32_rotl(bc+bP+(bU^bd^b9)+g,a3)+p
*_i32(a,uint32(l0)+4)=cb
cc=b5-1
if cc!=0{c=c- -64
b5=cc
p=cb
bB=b7
H=ca
ao=b8
goto j
}
*_i32(a,uint32(l0)+88)=0
Fn18832(m,q,64)
a=m.M
cn=m.ExcPending
if cn!=0{goto k
}
co= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=co
cp= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=cp
cq= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=cq
cr= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+12)=cr
*_i32(a,uint32(l2))=16
cd=1
goto b
c:bA=bf
goto g
d:base.MemoryFill(m,q+bf,int32(0),bV)
goto e
h:base.MemoryFill(m,bA+q,int32(0),b4)
goto i
k:return 0
}
func Fn22845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,b,q,d,e,f,h,r,s,t,i,c,j,k,l,n int32
var o,g,u,v,w,x,y int32
p=m.G0
b=p-16
m.G0=b
if 1073741824<=uint32(l3){goto b
}
n=l1
o=l2
g=l3
c:if g!=0{goto d
}
e:m.G0=b+16
return 1
b:q= *_i32(a,uint32(l0)+108)
d=l1
e=l2
f=l3
h=q
f: *_i32(a,uint32(b)+8)=h
r= *_i32(a,uint32(l0)+116)
s= *_i32(a,uint32(l0)+48)
Fn22757(m,e,d,1073741824,r,l0+32,b+8,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+108)=i
c=1073741824
j=d+c
k=e+c
l=f-c
if f<c{d=j
e=k
f=l
h=i
goto f
}
n=j
o=k
g=l
goto c
a:return 0
d:u= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b)+12)=u
v= *_i32(a,uint32(l0)+116)
w= *_i32(a,uint32(l0)+48)
Fn22757(m,o,n,g,v,l0+32,b+12,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+108)=y
goto e
}
func Fn22993(m*base.Module,l0 int32){a:=m.M
var d,k,l,n,o,e,b,p,q,r,s,f,t,g,u,h int32
var i,c,v,j int32
d= *_i32(a,uint32(l0))
k=int32(*_u8(a,uint32(d)+17))
if k&144!=0{goto b
}
o=1
*_u16(a,uint32(d)+16)=uint16(o)
e=d
c: *_i32(a,uint32(l0)+20)=7
b= *_i32(a,uint32(e)+20)
p=int32(*_u8(a,uint32(b)+87))
if p!=0{goto a
}
q=int32(*_u8(a,uint32(b)+88))
if q!=0{goto a
}
r=1
*_u8(a,uint32(b)+87)=uint8(r)
s= *_i32(a,uint32(b)+200)
if 0<s{goto d
}
e:f=0
*_u16(a,uint32(b)+308)=uint16(f)
t= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=t+1
g= *_i32(a,uint32(b)+268)
if g==f{goto a
}
Fn22913(m,g,8402340,0)
a=m.M
u=m.ExcPending
if u!=0{goto f
}
h= *_i32(a,uint32(b)+268)
*_i32(a,uint32(h)+12)=7
i= *_i32(a,uint32(h)+168)
if i==0{goto a
}
c=i
g: *_i32(a,uint32(c)+12)=7
v= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=v+1
j= *_i32(a,uint32(c)+168)
if j!=0{c=j
goto g
}
a:return
b:Fn22918(m,d)
a=m.M
l=m.ExcPending
if l==0{n= *_i32(a,uint32(l0))
e=n
goto c
}
f:return
d: *_i32(a,uint32(b)+296)=1
goto e
}
func Fn23342(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,b,g,c,h,i,j,d,e,k int32
f=m.G0
b=f-48
m.G0=b
g= *_i32(a,uint32(l0))
c=Fn23210(m,g,l1,b+47,b+40)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
switch c{case 0:goto d
case 1,2,3,4,5,6:goto a
case 7:goto e
default:}
if c!=3082{goto a
}
e: *_i32(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+24)=7
i= *_i32(a,uint32(l0)+20)
if i!=0{goto a
}
*_i32(a,uint32(l0)+20)=1
a: *_i32(a,uint32(b))=l1
Fn23259(m,l0,8443682,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c:m.G0=b+48
return
d:d=int32(*_u8(a,uint32(b)+47))
e= *_i32(a,uint32(b)+40)
if base.B2i32(l2==d)&base.B2i32(e==l3)!=0{goto c
}
*_i32(a,uint32(b+32))=e
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=l3
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=l1
Fn23259(m,l0,9514431,b+16)
a=m.M
k=m.ExcPending
if k==0{goto c
}
b:return
}
func Fn23507(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,b,g,h,i,j,k,d,e,l,n int32
var c int64
_=l
f=m.G0
b=f-96
m.G0=b
c=0
*_i64(a,uint32(b)+68)=c
*_i64(a,uint32(b)+76)=c
*_i64(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=0
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+48)=c
if l1!=0{*_i32(a,uint32(b))=1
*_i32(a,uint32(b)+24)= -1
*_i32(a,uint32(b)+16)=l1
g= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+8)=g
h= *_i32(a,uint32(l1)+60)
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+16)
k= *_i32(a,uint32(j)+28)
if h==k{d=l2
}else{d=l2|262144
}
e=d
}else{e=l2
}
*_i32(a,uint32(b)+60)=l0
*_i32(a,uint32(b)+84)=e|65536
*_i32(a,uint32(b)+64)=b
l=Fn23490(m,b+60,l3)
a=m.M
n=m.ExcPending
if n!=0{return
}
m.G0=b+96
return
}
func Fn23841(m*base.Module,l0 int32){a:=m.M
var d,i,j,k,l,b,n,o,p,q,r,c,s,e,t,f int32
var u,v,w,x,g,h,y int32
_=p
d= *_i32(a,uint32(l0)+8)
i=int32(*_i16(a,uint32(d)+16))
if 0<=i{goto c
}
l= *_i32(a,uint32(d)+8)
b=l
d:if b!=0{goto e
}
f:return
c:j=Fn23012(m,l0,0)
a=m.M
k=m.ExcPending
if k==0{b=j
goto d
}
a:return
e:n=int32(*_u8(a,uint32(b)+20))
switch n-7{case 0:goto g
default:case 11:goto h
}
c= *_i32(a,uint32(b)+16)
s= *_i32(a,uint32(b)+24)
if 0<s{goto i
}
if c!=0{goto b
}
f=0
g=f
h=f
j:Fn22991(m,l0,h,g,1,-1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto f
g:Fn22993(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
h: *_i32(a,uint32(l0)+20)=18
o= *_i32(a,uint32(l0))
p=Fn22917(m,o,8861223,-1,1,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return
b:u= *_i32(a,uint32(b)+4)
v=0
*_u8(a,uint32(u+c))=uint8(v)
w= *_i32(a,uint32(b)+16)
x= *_i32(a,uint32(b)+4)
g=w
h=x
goto j
i:if c!=0{goto b
}
e=1
Fn22991(m,l0,9844351,e,e,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
}
func Fn23962(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,c,h,d,e,f,i,p,q,j,k,l,b,r,s,n int32
var t,o int32
var u int64
if l1!=0{goto c
}
l= *_i32(a,uint32(l0)+48)
if l==0{goto a
}
b=l
d:r= *_i32(a,uint32(b)+8)
if r!=0{goto e
}
s= *_i32(a,uint32(b)+4)
n=s
f: *_i32(a,uint32(l2))=n
t= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3)+8)=t
u= *_i64(a,uint32(b)+12)
*_i64(a,uint32(l3))=u
return 0
a:o=0
*_i32(a,uint32(l3)+8)=o
*_i64(a,uint32(l3))=0
*_i32(a,uint32(l2))=o
return 1
c:g= *_i32(a,uint32(l0)+44)
if g==0{goto a
}
c=g
g:h= *_i32(a,uint32(c))
if h==0{goto b
}
d=h
e=l1
h:f=int32(*_u8(a,uint32(e)))
i=int32(*_u8(a,uint32(d)))
if f==i{goto i
}
p=int32(*_u8(a,uint32(f)+uint32(_consts[152])))
q=int32(*_u8(a,uint32(i)+uint32(_consts[152])))
if p!=q{goto b
}
j:j=1
d=d+j
e=e+j
goto h
b:k= *_i32(a,uint32(c)+44)
if k!=0{c=k
goto g
}
goto a
i:if f!=0{goto j
}
b=c
goto d
e:n=b
goto f
}
func Fn23982(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=c,f,i,l,p,s,v,y,B,E,H,K,R,T
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+32)
c=Fn22907(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+36)
f=Fn22907(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+40)
i=Fn22907(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+44)
l=Fn22907(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l0)+48)
p=Fn22907(m,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+52)
s=Fn22907(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+56)
v=Fn22907(m,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+60)
y=Fn22907(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+64)
B=Fn22907(m,A)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+68)
E=Fn22907(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+72)
H=Fn22907(m,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+76)
K=Fn22907(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[153]))
if N!=0{goto d
}
e:V= *(*int32)(unsafe.Add(a,_consts[154]))
m.T0[V].(func(*base.Module,int32))(m,l0)
a=m.M
W=m.ExcPending
if W==0{goto c
}
a:return
d:O= *(*int32)(unsafe.Add(a,_consts[155]))
P=m.T0[O].(func(*base.Module,int32)int32)(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=28166848
S= *(*int32)(unsafe.Add(a,_consts[156]))
*(*int32)(unsafe.Add(a,_consts[156]))=S-P
T=28166884
U= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=U-1
goto e
}
func Fn24367(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,f,g,h,i,j,k,l,n,e,c,o,p,q,r int32
var s,t,u,v,w,x int32
if l0!=0{goto c
}
d:return
c:d= *_i32(a,uint32(l0)+8)
if d!=0{goto e
}
f:c= *_i32(a,uint32(l0)+12)
if c!=0{goto g
}
h: *_i32(a,uint32(l0)+12)=0
Fn24796(m,l0+48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn24796(m,l0+52)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn24796(m,l0+56)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto d
e:b=d
i:f= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+8)=f
g= *_i32(a,uint32(b)+160)
if g!=0{goto j
}
k:Fn24796(m,b+4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn24796(m,b+8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn24796(m,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[l].(func(*base.Module,int32))(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e= *_i32(a,uint32(l0)+8)
if e!=0{b=e
goto i
}
goto f
j:Fn24299(m,b+160,l1)
a=m.M
h=m.ExcPending
if h==0{goto k
}
a:return
g:o= *_i32(a,uint32(c)+160)
if o!=0{goto l
}
b:Fn24796(m,c+4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn24796(m,c+8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn24796(m,c+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[t].(func(*base.Module,int32))(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto h
l:Fn24299(m,c+160,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn24370(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,l,d,n,o,h,e,i,p,q,r,s,f,j,b,t int32
var k,u,v,w,x,y,c int32
g=0
l=m.G0
d=l-16
m.G0=d
n=int32(*_u8(a,uint32(l0)+17))
if n&1!=0{c=g
goto a
}
o= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(o)+8)
if h==0{goto c
}
e=h
d:i=0
p= *_i32(a,uint32(e)+168)
if p==i{goto e
}
f=i
f:j= *_i32(a,uint32(e))
if j==0{b=f
goto b
}
if f==0{e=j
goto d
}
b=f
b:if l1==0{c=b
goto a
}
t=int32(*_u8(a,uint32(l1)+1075))
if t&64==0{c=b
goto a
}
k= *_i32(a,uint32(l1)+2064)
if k!=0{goto g
}
if l0==0{c=b
goto a
}
h:v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+8)
if w<=0{c=b
goto a
}
x= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(d)+4)=x
*_i32(a,uint32(d))=b
Fn24491(m,l1,l0,8572850,d)
a=m.M
y=m.ExcPending
if y!=0{goto i
}
c=b
a:m.G0=d+16
return c
c:b=g
goto b
e:q= *_i32(a,uint32(e)+160)
r=Fn24331(m,q,l1,l2)
a=m.M
s=m.ExcPending
if s==0{f=r
goto f
}
i:return 0
g:if l0==0{c=b
goto a
}
u= *_i32(a,uint32(k)+4)
if 0<u{goto h
}
c=b
goto a
}
func Fn24428(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,r,s,t,b,c,u,v,w,x,g,y,z,A,B,h int32
var l,i,C,D,E,F,n,o,d,p,q,G,H,e,I int32
var J,K,j,k,L,N,O int64
f=0
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
m.G0=t-32
b=l1+1096
Fn25425(m,b)
a=m.M
c=l2+152
J= *_i64(a,uint32(b))
K= *_i64(a,uint32(c))
j=J-K
if 9223372036854774<j{goto f
}
if j< -9223372036854774{goto g
}
u= *_i32(a,uint32(b)+8)
v= *_i32(a,uint32(c)+8)
w=base.I32_div_s(u-v,int32(1000))
k=base.I64_extend_i32_s(w)+j*1000
d:L= *_i64(a,uint32(l1)+1000)
if k<L{e=f
goto b
}
N= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=N
O= *_i64(a,uint32(b))
*_i64(a,uint32(c))=O
Fn24753(m,l1,l2,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g= *_i32(a,uint32(l2)+192)
if g!=0{goto h
}
h=0
i:if h==0{goto j
}
o=h
k:d= *_i32(a,uint32(l1)+16)
if d==0{goto c
}
p= *_i32(a,uint32(d)+444)
if p==0{goto c
}
q=p-1
*_i32(a,uint32(d)+444)=q
if q!=0{goto c
}
*_i32(a,uint32(d)+8)=0
c: *_i32(a,uint32(l1)+16)=0
if o==0{e=f
goto b
}
G= *_i32(a,uint32(l2)+444)
if G!=0{e=f
goto b
}
Fn24422(m,l0,l1,l2,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=1
b:I=m.G0
m.G0=I+32
return e
e:base.Wasm_trap_unreachable()
for{}
f:k=9223372036854775807
goto d
g:k=int64(-9223372036854775807-1)
goto d
a:return 0
h:y= *_i32(a,uint32(g))
z= *_i32(a,uint32(y)+48)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,g,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=A
goto i
j:l=0
i= *_i32(a,uint32(l2)+196)
if i==l{n=l
goto l
}
C= *_i32(a,uint32(i))
D= *_i32(a,uint32(C)+48)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,i,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n=E
l:o=n
goto k
}
func Fn24451(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,y,k,z,l,A,B,e,b,C,n,D,f,d,o,p int32
var E,F,G,q,r,s,t,g,u,h,i,v,c,w,H,I int32
var J,K,L,N,O,x,P,Q int32
_=C
j=0
y= *_i32(a,uint32(l0)+40)
if y!=0{goto h
}
if l1==0{goto i
}
k= *_i32(a,uint32(l1)+40)
if k==0{e=j
goto c
}
z= *_i32(a,uint32(l1)+44)
if z==0{e=j
goto c
}
l=1
A= *_i32(a,uint32(l1)+48)
m.T0[k].(func(*base.Module,int32,int32,int32,int32))(m,l0,l,2,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=l
c:b=l1+12
C=Fn37806(m,b)
a=m.M
n=1
*_i32(a,uint32(l1)+36)=n
D= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=D+n
f=0
d= *_i32(a,uint32(b))
o=d&128
p=d&15
if p==f{h=f
i=f
goto b
}
E=28255056
F= *(*int32)(unsafe.Add(a,_consts[159]))
if F!=E{goto j
}
k:G= *(*int32)(unsafe.Add(a,_consts[160]))
q= *_i32(a,uint32(b)+4)
if G!=q&1073741823{goto d
}
if d&3!=1{goto e
}
r= *_i32(a,uint32(b)+20)
if r==0{goto e
}
*_i32(a,uint32(b)+20)=r-1
l: *_i32(a,uint32(l0)+40)=l1
H= *_i32(a,uint32(l1)+152)
if H!=0{goto m
}
n:L= *_i32(a,uint32(l1)+156)
if L!=0{goto o
}
p:if e==0{goto f
}
x= *_i32(a,uint32(l1)+44)
if x==0{goto f
}
P= *_i32(a,uint32(l1)+48)
m.T0[x].(func(*base.Module,int32,int32,int32))(m,l0,1,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f:return 0
h:return 2
i:return 0
a:return 0
d:goto l
b:v=l1+16
q:c= *_i32(a,uint32(v))
if c==c{goto r
}
w=c
s: *_i32(a,uint32(v))=w
if c!=c{goto q
}
if p==0{goto g
}
if o==0{goto g
}
*_i32(a,uint32(i)+80)=0
g:goto d
j:Fn37797(m)
a=m.M
goto k
e:if o!=0{goto t
}
u:s=q<<1&(d<<29)>>31&2147483647
t= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(b)+16)
*_i32(a,uint32(t))=g
u=28255056
if g==28255128{h=s
i=u
goto b
}
*_i32(a,uint32(g-4))=t
h=s
i=u
goto b
t: *(*int32)(unsafe.Add(a,_consts[161]))=l1+28
goto u
r:w=h
goto s
m:I= *_i32(a,uint32(l0)+1080)
Fn24439(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l1)+152)
*_i32(a,uint32(l0)+1080)=K
goto n
o:Fn24543(m,l0+1084)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l1)+156)
*_i32(a,uint32(l0)+1084)=O
goto p
}
func Fn24610(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,s,c,k,l,h,t,u,e,v,w,x,n,a,y,o int32
var p,i,q,z,A,r,f,B,C,d,D,E,F,G,H,I int32
var j int32
_=F
g=0
s=m.G0
c=s-272
m.G0=c
k= *(*int32)(unsafe.Add(b,uint32(l3)+8))
l= *(*int32)(unsafe.Add(b,uint32(l1)+4))
h=Fn25435(m,l0,base.I64_extend_i32_s(l))
b=m.M
if h==g{e=g
goto c
}
t=int32(*(*uint8)(unsafe.Add(b,uint32(h)+92)))
if t&2!=0{e=g
goto c
}
u= *(*int32)(unsafe.Add(b,uint32(h)+44))
e=u
c:if e==0{goto f
}
v=Fn24604(m,l1,c+16)
b=m.M
w=m.ExcPending
if w!=0{goto b
}
x=0
*(*uint8)(unsafe.Add(b,uint32(v+(c+16))))=uint8(x)
switch l2+905{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto l
case 368:goto m
case 369:goto n
case 370:goto o
case 371:goto p
case 372:goto q
case 373:goto r
case 374:goto s
case 375:goto t
case 376:goto u
case 377:goto v
case 378:goto w
case 379:goto x
case 380:goto y
case 381:goto z
case 382:goto A
case 383:goto B
case 384:goto C
case 386:goto D
case 387:goto E
case 388:goto F
case 389:goto G
case 390:goto H
case 391:goto I
case 392:goto J
case 393:goto K
case 394:goto L
case 395:goto M
case 396:goto N
case 397:goto O
case 398:goto P
case 399:goto Q
case 400:goto R
case 401:goto S
case 402:goto T
case 403:goto U
case 404:goto V
default:}
if l2==0{n=8546698
goto W
}
l:n=8984268
W:a=n
a: *(*int32)(unsafe.Add(b,uint32(c)+12))=a
*(*int32)(unsafe.Add(b,uint32(c)+8))=l2
*(*int32)(unsafe.Add(b,uint32(c)))=l
*(*int32)(unsafe.Add(b,uint32(c)+4))=c+16
Fn24486(m,e,8630952,c)
b=m.M
y=m.ExcPending
if y!=0{goto b
}
o=k+104
p= *(*int32)(unsafe.Add(b,uint32(e)+4))
i=0
q= *(*int32)(unsafe.Add(b,uint32(o)))
if q==i{d=i
goto d
}
z= *(*int32)(unsafe.Add(b,uint32(o)+8))
A=base.I32_rem_u_s(p,z)
r=q+A<<2
X:f= *(*int32)(unsafe.Add(b,uint32(r)))
if f==0{d=i
goto d
}
B= *(*int32)(unsafe.Add(b,uint32(f)+8))
if p!=B{r=f
goto X
}
C= *(*int32)(unsafe.Add(b,uint32(f)+4))
d=C
d:if d==0{goto Y
}
D= *(*int32)(unsafe.Add(b,uint32(k)))
E= *(*int32)(unsafe.Add(b,uint32(d)+140))
F=Fn25526(m,D,E,5)
b=m.M
G=m.ExcPending
if G!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(d)+128))=l2
H=int32(*(*uint8)(unsafe.Add(b,uint32(d)+144)))
I=H|6
*(*uint8)(unsafe.Add(b,uint32(d)+144))=uint8(I)
j=0
e:m.G0=c+272
return j
f:j= -902
goto e
b:return 0
g:a=8933204
goto a
m:a=8595096
goto a
h:a=9049275
goto a
i:a=8849130
goto a
j:a=9060292
goto a
k:a=8402354
goto a
n:a=8932834
goto a
o:a=8799831
goto a
p:a=8647445
goto a
q:a=9045665
goto a
r:a=8941492
goto a
s:a=9026714
goto a
t:a=8846342
goto a
u:a=8782736
goto a
v:a=8671278
goto a
w:a=9215392
goto a
x:a=8735527
goto a
y:a=8720935
goto a
z:a=8646998
goto a
A:a=8646745
goto a
B:a=9018200
goto a
C:a=8647198
goto a
D:a=8892496
goto a
E:a=8809508
goto a
F:a=8484807
goto a
G:a=9024240
goto a
H:a=9049827
goto a
I:a=8892233
goto a
J:a=9018330
goto a
K:a=8782116
goto a
L:a=8846373
goto a
M:a=9018546
goto a
N:a=8954436
goto a
O:a=9049804
goto a
P:a=9285035
goto a
Q:a=8541680
goto a
R:a=8647063
goto a
S:a=8809529
goto a
T:a=8742246
goto a
U:a=8994827
goto a
V:a=8487519
goto a
Y:j= -902
goto e
}
func Fn24677(m*base.Module,l0 int32){a:=m.M
var h,i,j,b,k,d,e,c,l,n,f,o,p int32
var g int64
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
m.G0=j-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0))
if b==0{goto a
}
k= *_i32(a,uint32(b))
if k==l0{goto d
}
e= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(l0)+8)
if c!=0{goto e
}
f:if e==0{goto g
}
*_i32(a,uint32(e)+8)=c
b:l= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=l-1
g=0
*_i64(a,uint32(l0)+8)=g
n= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0))=g
f= *_i32(a,uint32(b)+8)
if f==0{goto a
}
m.T0[f].(func(*base.Module,int32,int32))(m,0,n)
a=m.M
o=m.ExcPending
if o!=0{goto h
}
a:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:d= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b))=d
if d!=0{*_i32(a,uint32(d)+8)=0
goto b
}
*_i32(a,uint32(b)+4)=0
goto b
e: *_i32(a,uint32(c)+12)=e
goto f
g: *_i32(a,uint32(b)+4)=c
goto b
h:return
}
func Fn24765(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,v,U,V,W,E,X,ak,al,Y,F,Z,aa,am,ab,i int32
var an,j,ao,G,e,H,k,ap,aq,w,ar,l,as,at,x,au int32
var b,av,aw,ax,ay,I,J,az,K,L,aA,aB,t,f,N,O int32
var n,aC,aD,y,aE,o,aF,aG,z,aH,p,aI,aJ,aK,aL,P int32
var aM,A,aN,aO,aP,aQ,ac,ad,aR,ae,aS,u,d,aT,aU,aV int32
var Q,g,R,q,aW,aX,B,aY,r,aZ,a0,C,a1,c,a2,a3 int32
var a4,a5,S,af,a6,a7,D int32
var h,ag,a8,a9,ba,bb,ah,bc,bd,s,ai,be,bf,aj int64
if 11<uint32(l1){goto a
}
T=l0+1908
v=int32(*_u8(a,uint32(l0)+1908))
if 11<uint32(v){goto k
}
U=l0+1896
if l1!=v{goto o
}
X=T
p:ak=int32(*_u8(a,uint32(l1+U)))
*_u8(a,uint32(X))=uint8(ak)
k:if l0!=0{goto q
}
Y=0
r:if Y&1==0{goto a
}
F= *_i32(a,uint32(l0)+20)
if F==0{goto a
}
Z=int32(*_u8(a,uint32(T)))
if base.B2i32(uint32(Z)<=11)&base.B2i32(Z==v)==0{goto s
}
t:if l0!=0{goto u
}
ac=0
v:if ac&1!=0{goto a
}
ad=F+208
aR=int32(*_u8(a,uint32(l0)+1908))
s= *_i64(a,uint32(l0+aR<<3)+1800)
ae= *_i32(a,uint32(ad))
aS=m.G0
u=aS-32
d=l0+1768
aT= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(d)+24)=aT
*_i64(a,uint32(d)+16)=s
*_i32(a,uint32(d)+8)=0
aU=int32(*_u8(a,uint32(d)+28))
aV=aU|1
*_u8(a,uint32(d)+28)=uint8(aV)
if ae!=0{goto w
}
*_i64(a,uint32(d))=0
D=d
c: *_i32(a,uint32(ad))=D
a:return
o:V=v
x:W=V+U
E=int32(*_u8(a,uint32(W)))
if 12<=uint32(E){goto k
}
if l1!=E{V=E
goto x
}
X=W
goto p
q:al=int32(*_u8(a,uint32(l0)+1796))
Y=al
goto r
s:aa=F+208
am=int32(*_u8(a,uint32(l0)+1796))
if am&1!=0{goto y
}
z:aP=int32(*_u8(a,uint32(l0)+1908))
if 11<uint32(aP){goto a
}
goto t
y:ab= *_i32(a,uint32(aa))
i=l0+1768
an=m.G0
j=an-32
m.G0=j
if ab==0{goto b
}
ao=int32(*_u8(a,uint32(i)+28))
if ao&1==0{goto b
}
h= *_i64(a,uint32(i)+16)
*_i64(a,uint32(j))=0
G=j
e=ab
H=j
l:ag= *_i64(a,uint32(e)+16)
if h<ag{goto A
}
if h<=ag{goto d
}
l= *_i32(a,uint32(e)+4)
if l==0{goto d
}
a9= *_i64(a,uint32(l)+16)
if h<=a9{goto B
}
as= *_i32(a,uint32(l))
*_i32(a,uint32(e)+4)=as
*_i32(a,uint32(l))=e
at= *_i32(a,uint32(l)+4)
if at==0{b=l
goto e
}
x=l
C: *_i32(a,uint32(G)+4)=x
au= *_i32(a,uint32(x+4))
G=x
e=au
goto l
b:m.G0=j+32
goto z
e:av= *_i32(a,uint32(b))
*_i32(a,uint32(G)+4)=av
aw= *_i32(a,uint32(b)+4)
*_i32(a,uint32(H))=aw
ax= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b))=ax
ay= *_i32(a,uint32(j))
*_i32(a,uint32(b)+4)=ay
ba= *_i64(a,uint32(b)+16)
if ba!=h{goto b
}
if b!=i{goto D
}
K= *_i32(a,uint32(b)+8)
if K!=0{goto E
}
L= *_i32(a,uint32(b))
if L==0{goto F
}
if L!=0{goto G
}
P=0
H:aM= *_i32(a,uint32(b)+4)
*_i32(a,uint32(P)+4)=aM
A=P
f:aN=int32(*_u8(a,uint32(i)+28))
aO=aN&254
*_u8(a,uint32(i)+28)=uint8(aO)
*_i32(a,uint32(aa))=A
goto b
I:b=e
goto e
d:goto I
A:k= *_i32(a,uint32(e))
if k==0{goto d
}
a8= *_i64(a,uint32(k)+16)
if a8<=h{goto J
}
ap= *_i32(a,uint32(k)+4)
*_i32(a,uint32(e))=ap
*_i32(a,uint32(k)+4)=e
aq= *_i32(a,uint32(k))
if aq==0{b=k
goto e
}
w=k
K: *_i32(a,uint32(H))=w
ar= *_i32(a,uint32(w))
e=ar
H=w
goto l
J:w=e
goto K
B:x=e
goto C
D:I=b
L:J= *_i32(a,uint32(I)+8)
if J==0{goto b
}
if J!=i{I=J
goto L
}
az= *_i32(a,uint32(i)+8)
*_i32(a,uint32(I)+8)=az
*_i32(a,uint32(i)+8)=0
A=b
goto f
E: *_i32(a,uint32(b)+8)=0
bb= *_i64(a,uint32(b))
*_i64(a,uint32(K))=bb
A=K
goto f
F:aA= *_i32(a,uint32(b)+4)
A=aA
goto f
G:aB=m.G0
t=aB-32
*_i64(a,uint32(t))=0
f=L
N=t
O=t
m:ah= *_i64(a,uint32(f)+16)
if h<ah{goto M
}
if h<=ah{goto g
}
o= *_i32(a,uint32(f)+4)
if o==0{goto g
}
bd= *_i64(a,uint32(o)+16)
if h<=bd{goto N
}
aF= *_i32(a,uint32(o))
*_i32(a,uint32(f)+4)=aF
*_i32(a,uint32(o))=f
aG= *_i32(a,uint32(o)+4)
if aG==0{p=o
goto h
}
z=o
O: *_i32(a,uint32(N)+4)=z
aH= *_i32(a,uint32(z+4))
f=aH
N=z
goto m
h:aI= *_i32(a,uint32(p))
*_i32(a,uint32(N)+4)=aI
aJ= *_i32(a,uint32(p)+4)
*_i32(a,uint32(O))=aJ
aK= *_i32(a,uint32(t)+4)
*_i32(a,uint32(p))=aK
aL= *_i32(a,uint32(t))
*_i32(a,uint32(p)+4)=aL
P=p
goto H
P:p=f
goto h
g:goto P
M:n= *_i32(a,uint32(f))
if n==0{goto g
}
bc= *_i64(a,uint32(n)+16)
if bc<=h{goto Q
}
aC= *_i32(a,uint32(n)+4)
*_i32(a,uint32(f))=aC
*_i32(a,uint32(n)+4)=f
aD= *_i32(a,uint32(n))
if aD==0{p=n
goto h
}
y=n
R: *_i32(a,uint32(O))=y
aE= *_i32(a,uint32(y))
f=aE
O=y
goto m
Q:y=f
goto R
N:z=f
goto O
u:aQ=int32(*_u8(a,uint32(l0)+1796))
ac=aQ
goto v
i:a2= *_i32(a,uint32(c))
*_i32(a,uint32(Q)+4)=a2
a3= *_i32(a,uint32(c)+4)
*_i32(a,uint32(R))=a3
a4= *_i32(a,uint32(u)+4)
*_i32(a,uint32(c))=a4
a5= *_i32(a,uint32(u))
*_i32(a,uint32(c)+4)=a5
aj= *_i64(a,uint32(c)+16)
if aj==s{goto S
}
if s<aj{goto T
}
a7= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+4)=a7
*_i32(a,uint32(d))=c
*_i32(a,uint32(c)+4)=0
D=d
goto c
j:c=g
goto i
w: *_i64(a,uint32(u))=0
Q=u
g=ae
R=u
n:ai= *_i64(a,uint32(g)+16)
if s<ai{goto U
}
if s<=ai{goto j
}
r= *_i32(a,uint32(g)+4)
if r==0{goto j
}
bf= *_i64(a,uint32(r)+16)
if s<=bf{goto V
}
aZ= *_i32(a,uint32(r))
*_i32(a,uint32(g)+4)=aZ
*_i32(a,uint32(r))=g
a0= *_i32(a,uint32(r)+4)
if a0==0{c=r
goto i
}
C=r
W: *_i32(a,uint32(Q)+4)=C
a1= *_i32(a,uint32(C+4))
Q=C
g=a1
goto n
U:q= *_i32(a,uint32(g))
if q==0{goto j
}
be= *_i64(a,uint32(q)+16)
if be<=s{goto X
}
aW= *_i32(a,uint32(q)+4)
*_i32(a,uint32(g))=aW
*_i32(a,uint32(q)+4)=g
aX= *_i32(a,uint32(q))
if aX==0{c=q
goto i
}
B=q
Y: *_i32(a,uint32(R))=B
aY= *_i32(a,uint32(B))
g=aY
R=B
goto n
X:B=g
goto Y
V:C=g
goto W
S:S=c
Z:af= *_i32(a,uint32(S)+8)
if af!=0{S=af
goto Z
}
*_i32(a,uint32(S)+8)=d
D=c
goto c
T:a6= *_i32(a,uint32(c))
*_i32(a,uint32(d))=a6
*_i32(a,uint32(d)+4)=c
*_i32(a,uint32(c))=0
D=d
goto c
}
func Fn25075(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,e,n,f,o,p,q,b,r,s,g,h,t,u,v,d int32
var w,i,j,x,c,y,z,k int32
l=Fn37992(m,l1,9836296)
a=m.M
e=l+l1
n=int32(*_u8(a,uint32(e)))
if n!=0{goto b
}
f=0
c:if f!=0{goto d
}
p=int32(*_u8(a,uint32(l1)))
q= *(*int32)(unsafe.Add(a,_consts[162]))
b=m.T0[q].(func(*base.Module,int32)int32)(m,l1+base.B2i32(p==60))
a=m.M
r=m.ExcPending
if r!=0{goto e
}
if b==0{goto f
}
s=int32(*_u8(a,uint32(l1)))
if s!=60{goto g
}
v=Fn37997(m,b)
a=m.M
d=Fn37984(m,b,62,v+1)
a=m.M
if d==0{goto a
}
w=0
*_u8(a,uint32(d))=uint8(w)
*_i32(a,uint32(l4))=d+1
a:i=64
j=Fn37989(m,b,i)
a=m.M
x=int32(*_u8(a,uint32(j)))
if x==i{goto h
}
c=0
i: *_i32(a,uint32(l3)+8)=c
if c!=0{goto j
}
k: *_i32(a,uint32(l2))=b
return 0
b:f=e
goto c
d:Fn24486(m,l0,9285398,0)
a=m.M
o=m.ExcPending
if o==0{return 43
}
e:return 0
f:return 27
g:g=Fn37997(m,b)
a=m.M
if g==0{goto a
}
h=b+g-1
t=int32(*_u8(a,uint32(h)))
if t!=62{goto a
}
u=0
*_u8(a,uint32(h))=uint8(u)
goto a
h:c=j
goto i
j:y=0
*_u8(a,uint32(c))=uint8(y)
z= *_i32(a,uint32(l3)+8)
k=z+1
*_i32(a,uint32(l3)+8)=k
*_i32(a,uint32(l3)+12)=k
goto k
}
func Fn25267(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,p,b,q,r,j,s,t,k,l,u,f,d,n,v,g int32
var e,w,o,h,x,y,c,z int32
i=0
p=m.G0
b=p-16
m.G0=b
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(l5))=i
q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(q)+36)
j=Fn24793(m,l0,r,l2,l3,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if j!=0{c=j
goto a
}
t= *_i32(a,uint32(b)+12)
k=0
l=Fn25268(m,l0,l1,t,l4,k,0,k,b+8,l5)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if l!=81{c=l
goto a
}
f=6
d= *_i32(a,uint32(l0)+1744)
if d==0{c=f
goto a
}
n= *_i32(a,uint32(b)+8)
v= *_i32(a,uint32(d)+64)
if n==v{goto c
}
g=d
d:e= *_i32(a,uint32(g))
if e==0{c=f
goto a
}
w= *_i32(a,uint32(e)+64)
if w!=n{g=e
goto d
}
o=g
h=e
e:x= *_i32(a,uint32(h))
*_i32(a,uint32(o))=x
Fn25260(m,l0,h)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c=f
a:Fn24796(m,b+12)
a=m.M
z=m.ExcPending
if z==0{m.G0=b+16
return c
}
b:return 0
c:o=l0+1744
h=d
goto e
}
func Fn25336(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,v,w,x,y,z,b,A,c,l,f,d,n,g,h,o int32
var B,C,D,p,q,r,s,E,i,t,u,F,G,e,H,I int32
var J,K,L,N,j,O int32
k=0
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
m.G0=x-32
y= *(*int32)(unsafe.Add(a,_consts[163]))
if y!=24609188{j=k
goto c
}
z= *(*int32)(unsafe.Add(a,_consts[164]))
if z==0{j=k
goto c
}
b=Fn24786(m,9311892)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[164]))
if b==0{e=c
goto b
}
if c==0{e=c
goto b
}
l=c
f=27921684
h:d= *_i32(a,uint32(l)+4)
if b==0{goto d
}
if d==0{goto d
}
n=int32(*_u8(a,uint32(b)))
if n!=0{goto i
}
s=d
j:E=int32(*_u8(a,uint32(s)))
i=base.B2i32(E==0)
e:if i==0{goto k
}
F= *_i32(a,uint32(f))
e=F
b: *(*int32)(unsafe.Add(a,_consts[163]))=e
H= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[163]))
K= *_i32(a,uint32(J)+52)
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
j=L
c:O=m.G0
m.G0=O+32
return j
g:base.Wasm_trap_unreachable()
for{}
a:return 0
f:G= *(*int32)(unsafe.Add(a,_consts[164]))
e=G
goto b
d:i=base.B2i32(b|d==0)
goto e
i:g=b+1
h=d
o=n
l:B=int32(*_u8(a,uint32(o)+uint32(_consts[165])))
C=int32(*_u8(a,uint32(h)))
D=int32(*_u8(a,uint32(C)+uint32(_consts[165])))
if B!=D{goto m
}
p=1
q=h+p
r=int32(*_u8(a,uint32(g)))
if r!=0{g=g+p
h=q
o=r
goto l
}
s=q
goto j
m:i=0
goto e
k:t=f+4
u= *_i32(a,uint32(t))
if u!=0{l=u
f=t
goto h
}
goto f
goto f
}
func Fn25337(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,w,x,b,y,c,j,f,d,k,g,h,l,z int32
var A,B,n,o,p,q,C,i,r,s,D,E,e,F,G,H int32
var I,J,K int32
t=m.G0
u=m.G4
if t-u<65536{goto g
}
v=m.G0
m.G0=v-32
w= *(*int32)(unsafe.Add(a,_consts[163]))
if w!=24609188{goto c
}
x= *(*int32)(unsafe.Add(a,_consts[164]))
if x==0{goto c
}
b=Fn24786(m,9311892)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[164]))
if b==0{e=c
goto b
}
if c==0{e=c
goto b
}
j=c
f=27921684
h:d= *_i32(a,uint32(j)+4)
if b==0{goto d
}
if d==0{goto d
}
k=int32(*_u8(a,uint32(b)))
if k!=0{goto i
}
q=d
j:C=int32(*_u8(a,uint32(q)))
i=base.B2i32(C==0)
e:if i==0{goto k
}
D= *_i32(a,uint32(f))
e=D
b: *(*int32)(unsafe.Add(a,_consts[163]))=e
F= *(*int32)(unsafe.Add(a,_consts[158]))
m.T0[F].(func(*base.Module,int32))(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[163]))
I= *_i32(a,uint32(H)+56)
m.T0[I].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:K=m.G0
m.G0=K+32
return
g:base.Wasm_trap_unreachable()
for{}
a:return
f:E= *(*int32)(unsafe.Add(a,_consts[164]))
e=E
goto b
d:i=base.B2i32(b|d==0)
goto e
i:g=b+1
h=d
l=k
l:z=int32(*_u8(a,uint32(l)+uint32(_consts[165])))
A=int32(*_u8(a,uint32(h)))
B=int32(*_u8(a,uint32(A)+uint32(_consts[165])))
if z!=B{goto m
}
n=1
o=h+n
p=int32(*_u8(a,uint32(g)))
if p!=0{g=g+n
h=o
l=p
goto l
}
q=o
goto j
m:i=0
goto e
k:r=f+4
s= *_i32(a,uint32(r))
if s!=0{j=s
f=r
goto h
}
goto f
goto f
}
func Fn25548(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,c,k,d,e,f,l,n,o,b,p,q,g,r,s int32
var t,u,v,h,w int32
i= *_i32(a,uint32(l0)+120)
if 1<uint32(i){goto c
}
*_i32(a,uint32(l0)+104)=l1
j= *_i32(a,uint32(l0)+24)
if uint32(j)<=uint32(l1){goto d
}
*_i32(a,uint32(l0)+108)=l1
*_i32(a,uint32(l0)+120)=0
*_i32(a,uint32(l0)+24)=l1
c= *_i32(a,uint32(l0)+20)
if uint32(c)<=uint32(l1){goto b
}
k= *_i32(a,uint32(l0)+16)
d=c
e:e= *_i32(a,uint32(l0)+12)
if e==0{goto b
}
f=e-1
*_i32(a,uint32(l0)+12)=f
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l+n&(o+f)<<2))
p= *_i32(a,uint32(b))
q= *_i32(a,uint32(p)+12)
g= *_i32(a,uint32(b)+4)
r= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l0)+20)=d-(q+r)-32
Fn25577(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b))
Fn25577(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn25566(m,k,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h= *_i32(a,uint32(l0)+20)
w= *_i32(a,uint32(l0)+24)
if uint32(w)<uint32(h){d=h
goto e
}
b:return 0
c:return-519
d:return 0
a:return 0
}
func Fn25730(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,f,p,k,g,l,h,e,n,o,c,q,i,r,j,b int32
d= -1
if l1==0{b=d
goto a
}
f= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(l1))
k=f+p
g= *_i32(a,uint32(l1)+4)
l=k-g
if uint32(l)<4{b=d
goto a
}
if uint32(f)<uint32(l){b=d
goto a
}
h= *_i32(a,uint32(g))
e=g+4
*_i32(a,uint32(l1)+4)=e
n=k-e
if uint32(f)<uint32(n){b=d
goto a
}
o=8
c=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(h,o)
if uint32(n)<uint32(c){b=d
goto a
}
*_i32(a,uint32(l1)+4)=c+e
if c!=0{goto c
}
*_i32(a,uint32(l2))=0
b:j=0
if l3==j{b=j
goto a
}
*_i32(a,uint32(l3))=c
b=j
a:return b
c:q= *_i32(a,uint32(l0)+4)
i=m.T0[q].(func(*base.Module,int32,int32)int32)(m,c,l0)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
*_i32(a,uint32(l2))=i
if i==0{b=d
goto a
}
if c==0{goto b
}
base.MemoryCopy(m,i,e,c)
goto b
d:return 0
}
func Fn26817(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var u,d,e,aa,r,v,w,f,x,g,y,h,z,i,A,B int32
var C,b,D,E,F,G,H,I,J,K,L,N,O,P,Q,ab int32
var j,k,l,n,o,p,R,S,T,U,q,V,W,X,s,Y int32
var c,ac,t,ad,Z,ae,af int32
u=0
d=u
b:if d==4{return
}
e=int32(*_u8(a,uint32(l3)))
aa=int32(*_u8(a,uint32(l2)))
r=d+(l0+l1*-3)
v=int32(*_u8(a,uint32(r)))
w=r+l1
f=int32(*_u8(a,uint32(w)))
x=l1+w
g=int32(*_u8(a,uint32(x)))
y=l1+x
h=int32(*_u8(a,uint32(y)))
z=l1+y
i=int32(*_u8(a,uint32(z)))
A=l1+z
B=int32(*_u8(a,uint32(A)))
C=v-f
b=31
D=C>>(uint(b)%32)
E=f-g
F=E>>(uint(b)%32)
G=i-h
H=G>>(uint(b)%32)
I=B-i
J=I>>(uint(b)%32)
K=f-i
L=K>>(uint(b)%32)
N=1
O=g-h
P=O>>(uint(b)%32)
Q=0-base.B2i32(uint32(C^D-D)<=uint32(e))&base.B2i32(uint32(E^F-F)<=uint32(e))&base.B2i32(uint32(G^H-H)<=uint32(e))&base.B2i32(uint32(I^J-J)<=uint32(e))&base.B2i32(uint32(int32(uint32(K^L-L)>>(uint(N)%32))+(O^P-P)<<(uint(N)%32))<=uint32(aa))
ab=int32(*_u8(a,uint32(l4)))
j=1
k=3
l=A+(u-l1<<2)
n=l1+l
o=l1+n
p=l1+o
if Q==0{goto a
}
if 0-base.B2i32(uint32(f-g+j)<uint32(k))&base.B2i32(uint32(i-h+j)<uint32(k))&base.B2i32(uint32(v-g+j)<uint32(k))&base.B2i32(uint32(B-h+j)<uint32(k))==0{goto a
}
R=int32(*_u8(a,uint32(l1+p)))
S=int32(*_u8(a,uint32(p)))
T=int32(*_u8(a,uint32(o)))
U=int32(*_u8(a,uint32(l)))
q=1
V=U<<(uint(q)%32)
W=int32(*_u8(a,uint32(n)))
X=4
s=W<<(uint(q)%32)+X
Y=int32(*_u8(a,uint32(r)))
c=3
ac=int32(uint32(T+(V+(s+Y*c)))>>(uint(c)%32))
*_u8(a,uint32(l))=uint8(ac)
t=T<<(uint(q)%32)
ad=int32(uint32(S+(t+(Y+s+V)))>>(uint(c)%32))
*_u8(a,uint32(n))=uint8(ad)
Z=S<<(uint(q)%32)
ae=int32(uint32(R+(Z+(s+U+t)))>>(uint(c)%32))
*_u8(a,uint32(o))=uint8(ae)
af=int32(uint32(W+t+Z+R*c+X)>>(uint(c)%32))
*_u8(a,uint32(p))=uint8(af)
c:d=d+1
goto b
a:Fn26811(m,Q,ab,l,n,o,p)
a=m.M
goto c
}
func Fn26976(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,g,x,h,i,j,k,l,n,y,b,o,p,q,c,z int32
var d,r,s,t,e,u,v,w int32
f=31
if f<=l3{g=f
}else{g=l3
}
x= *_i32(a,uint32(g<<2)+uint32(_consts[166]))
h=31
if uint32(h)<=uint32(l2){i=h
}else{i=l2
}
j= -31
if l2<=j{k=j
}else{k=l2
}
if 0<l2{l=i
}else{l=k
}
n=x*l
y=int32(*_i16(a,uint32(l1)))
b=n*y
if b<0{o= -16383
p=0-int32(uint32(8192-b)>>14)
if p<=o{q=o
}else{q=p
}
c=q
}else{c=int32(uint32(b- -8192)>>14)
}
z=int32(*_i16(a,uint32(l1)+2))
d=n*z
if d<0{r= -16383
s=0-int32(uint32(8192-d)>>14)
if s<=r{t=r
}else{t=s
}
e=t
}else{e=int32(uint32(d- -8192)>>14)
}
if 16383<=e{u=16383
}else{u=e
}
*_u16(a,uint32(l0)+2)=uint16(u)
v=16383
if v<=c{w=v
}else{w=c
}
*_u16(a,uint32(l0))=uint16(w)
return
}
func Fn27441(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{a:=m.M
var p,q,r,s,f,b,g,c,d,t,u,v,w,l,x,i int32
var h,e,y,j,z,k,n,o int64
p=int32(*_u8(a,uint32(l1)+uint32(_consts[167])))
q=int32(*_u8(a,uint32(l1)+uint32(_consts[168])))
r= *_i32(a,uint32(l0)+uint32(_consts[169]))
s=int32(*_u8(a,uint32(l0)+uint32(_consts[170])))
f=int32(*_u8(a,uint32(s)+uint32(_consts[167])))
b=l2
h=0
g=0
for{if b<l2+q{c=l3
e=h
d=g
for{if l3+p<=c{break
}
t= *_i32(a,uint32(l0)+uint32(_consts[171]))
if t<=b{j=e
i=d
}else{u= *_i32(a,uint32(l0)+uint32(_consts[172]))
if u<=c{j=e
i=d
}else{v= *_i32(a,uint32(l0)+uint32(_consts[173]))
w=base.I32_div_s(b,f)
l=56
x=base.I32_div_s(c,f)
y= *_i64(a,uint32(v+w*r*l+x*l)+40)
j=y+e
i=d+1
}
}
c=c+f
e=j
d=i
continue
break
}
b=b+f
h=e
g=d
continue
}
break
break
}
if g!=0{z=base.I64_div_s(h,base.I64_extend_i32_s(g))
k=base.I64_extend32_s(z)
}else{k=h
}
n=1
if k<=n{o=n
}else{o=k
}
return base.I64_extend32_s(o)
}
func Fn27442(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{a:=m.M
var p,q,r,s,f,b,g,c,d,t,u,v,w,l,x,i int32
var h,e,y,j,z,k,n,o int64
p=int32(*_u8(a,uint32(l1)+uint32(_consts[167])))
q=int32(*_u8(a,uint32(l1)+uint32(_consts[168])))
r= *_i32(a,uint32(l0)+uint32(_consts[169]))
s=int32(*_u8(a,uint32(l0)+uint32(_consts[170])))
f=int32(*_u8(a,uint32(s)+uint32(_consts[167])))
b=l2
h=0
g=0
for{if b<l2+q{c=l3
e=h
d=g
for{if l3+p<=c{break
}
t= *_i32(a,uint32(l0)+uint32(_consts[171]))
if t<=b{j=e
i=d
}else{u= *_i32(a,uint32(l0)+uint32(_consts[172]))
if u<=c{j=e
i=d
}else{v= *_i32(a,uint32(l0)+uint32(_consts[173]))
w=base.I32_div_s(b,f)
l=56
x=base.I32_div_s(c,f)
y= *_i64(a,uint32(v+w*r*l+x*l)+32)
j=y+e
i=d+1
}
}
c=c+f
e=j
d=i
continue
break
}
b=b+f
h=e
g=d
continue
}
break
break
}
if g!=0{z=base.I64_div_s(h,base.I64_extend_i32_s(g))
k=base.I64_extend32_s(z)
}else{k=h
}
n=1
if k<=n{o=n
}else{o=k
}
return base.I64_extend32_s(o)
}
func Fn27443(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)float64{a:=m.M
var k,l,n,o,e,c,d,p,q,r,s,i,t int32
var g,b,h,j,f float64
k=int32(*_u8(a,uint32(l1)+uint32(_consts[167])))
l=int32(*_u8(a,uint32(l1)+uint32(_consts[168])))
n= *_i32(a,uint32(l0)+uint32(_consts[169]))
o=int32(*_u8(a,uint32(l0)+uint32(_consts[170])))
e=int32(*_u8(a,uint32(o)+uint32(_consts[167])))
c=l2
g=float64(10)
for{if c<l2+l{d=l3
b=g
for{if l3+k<=d{break
}
p= *_i32(a,uint32(l0)+uint32(_consts[171]))
if p<=c{f=b
}else{q= *_i32(a,uint32(l0)+uint32(_consts[172]))
if q<=d{f=b
}else{r= *_i32(a,uint32(l0)+uint32(_consts[173]))
s=base.I32_div_s(c,e)
i=56
t=base.I32_div_s(d,e)
h= *_f64(a,uint32(r+s*n*i+t*i)+48)
if base.F64_lt(h,float64(1))!=0{f=b
}else{if base.F64_gt(b,h)!=0{j=h
}else{j=b
}
f=j
}
}
}
d=d+e
b=f
continue
break
}
c=c+e
g=b
continue
}
break
break
}
return g
}
func Fn27484(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var q,O,r,s,P,b,e,c,f,g,h,i,j,k,t,u int32
var v,l,w,x,y,z,n,A,B,C,D,E,F,d,Q,o int32
var G,H,I,J,K,p,L,N int32
var R,S int64
_=Q
q=1
if uint32(l3<<(uint(q)%32))<=uint32(l1){goto a
}
r=l1-1
s=65535
P=Fn27480(m,(r-l3)&s,(r-l4)&s)
a=m.M
b=P
b:e=0
c=0
c:if e!=0{goto d
}
f=l2
e:if l1<=int32(int64(c)+int64(int32(3)<<(uint(f)%32))){goto f
}
F=1
d=int32(int64(F<<(uint(f)%32))+int64(c))
Q=base.B2i32(d<=b)
o=l0+16
S= *_i64(a,uint32(o)+16)
G=int32(*_u16(a,uint32(o)+24))
H=int32(uint32(G&-256)>>(uint(F)%32))+4
I=G-H
if d<=b{goto g
}
J=0
h:if d<=b{goto i
}
K=I
j:Fn27470(m,o,S+base.I64_extend_i32_u(J),K)
a=m.M
if d<=b{e=e+1
c=d
goto c
}
p=f
k:if 0<p{goto l
}
m:return
a:O=Fn27480(m,l3,l4)
a=m.M
b=O
goto b
d:f=e+(l2-q)
goto e
f:g=(l1-c)&65535
if uint32(g)<2{goto m
}
h=(b-c)&65535
i=base.I32_clz(g)^31
j=int32(2)<<(uint(i)%32)-g
if h<j{goto n
}
v=h-j
l=i
o:if 0<l{goto p
}
y=1
z=v&y
n=l0+16
R= *_i64(a,uint32(n)+16)
A=int32(*_u16(a,uint32(n)+24))
B=int32(uint32(A&-256)>>(uint(y)%32))+4
C=A-B
if z!=0{goto q
}
D=0
r:if z!=0{goto s
}
E=C
t:Fn27470(m,n,R+base.I64_extend_i32_u(D),E)
a=m.M
return
n:k=i
u:if!(0<k){return
}
t=1
u=k-t
Fn27487(m,l0,int32(uint32(h)>>(uint(u)%32))&t)
a=m.M
k=u
goto u
p:w=1
x=l-w
Fn27487(m,l0,int32(uint32(int32(uint32(v)>>1)+j)>>(uint(x)%32))&w)
a=m.M
l=x
goto o
q:D=C
goto r
s:E=B
goto t
g:J=I
goto h
i:K=H
goto j
l:L=1
N=p-L
Fn27487(m,l0,int32(uint32(b-c)>>(uint(N)%32))&L)
a=m.M
p=N
goto k
}
func Fn27543(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,k,x,y,z,A,c,g,l,b,n,o,h,p,d,B int32
var q,r,i,s,e,C,t,u,j,v,f,D int32
w=int32(*_u8(a,uint32(l0)+77))
if w!=0{goto f
}
k=12
g:x= *_i32(a,uint32(l0)+100)
y= *_i32(a,uint32(l0)+96)
z=int32(*_u8(a,uint32(l0)+28))
A=int32(*_u8(a,uint32(z)+uint32(_consts[174])))
c=0
h:if c!=k{goto i
}
return
f:k=4
goto g
i:g=c+l1
if c!=0{goto j
}
l=0
k:b=int32(1)<<(uint(A)%32)>>(uint(l)%32)<<2
n=0
o=35
if uint64(2147418112-base.I64_extend_i32_u(o))<uint64(base.I64_extend_i32_u(b)){d=n
goto a
}
h=Fn38022(m,b+o)
a=m.M
if h==0{d=n
goto a
}
p=(h+35)& -32
*_i32(a,uint32(p-4))=h
d=p
a: *_i32(a,uint32(g))=d
if d==0{goto l
}
m:q=0
r=35
if uint64(2147418112-base.I64_extend_i32_u(r))<uint64(base.I64_extend_i32_u(b)){e=q
goto b
}
i=Fn38022(m,b+r)
a=m.M
if i==0{e=q
goto b
}
s=(i+35)& -32
*_i32(a,uint32(s-4))=i
e=s
b: *_i32(a,uint32(g+12))=e
if e==0{goto n
}
o:t=0
u=35
if uint64(2147418112-base.I64_extend_i32_u(u))<uint64(base.I64_extend_i32_u(b)){f=t
goto c
}
j=Fn38022(m,b+u)
a=m.M
if j==0{f=t
goto c
}
v=(j+35)& -32
*_i32(a,uint32(v-4))=j
f=v
c: *_i32(a,uint32(g+24))=f
if f==0{goto p
}
d:c=c+4
goto h
j:l=x+y
goto k
l:Fn26098(m,l2,2,9159901,0)
a=m.M
B=m.ExcPending
if B==0{goto m
}
e:return
n:Fn26098(m,l2,2,9159855,0)
a=m.M
C=m.ExcPending
if C!=0{goto e
}
goto o
p:Fn26098(m,l2,2,9159808,0)
a=m.M
D=m.ExcPending
if D!=0{goto e
}
goto d
goto d
}
func Fn27629(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,d,j,e,f,c,k,l,g,h,i,n int32
b=int32(*_i8(a,uint32(l2)))
d=int32(*_i8(a,uint32(l2)+1))
if d<=0{goto d
}
f=5
if base.B2i32(b<f)&base.B2i32(uint32(f)<=uint32(d))!=0{goto a
}
c=0
e:if c==9{goto a
}
k=int32(*_u8(a,uint32(c)+uint32(_consts[175])))
if k==b&255{goto f
}
g:c=c+1
goto e
b:n= *_i32(a,uint32(i))
*_i32(a,uint32(l0))=n
return
d:j=int32(*_u8(a,uint32(l4+b+1160)))
if l3<j{goto h
}
e=l4+b<<2+1192
i:i=e
goto b
h:e=l4+b<<5+l3<<3
goto i
c:if l1!=0{goto j
}
h=0
k:i=l4+base.I32_extend8_s(g)<<5+l3<<3+h
goto b
a:g=d<<2+b-13
goto c
l:g=c+20
goto c
f:l=int32(*_u8(a,uint32(c)+uint32(_consts[176])))
if l==d&255{goto l
}
goto g
j:h=4
goto k
}
func Fn28063(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){b:=m.M
var p,d,e,f,g int64
var q,h,i,j,k,l,n,a,r,s,t,o,c int32
p=0
q=1
h=l4<<2
i=l2
j=l3
k=l0<<(uint(q)%32)
d=p
l=0
e=p
for{if base.B2i32(l5==l)==0{n=k
a=0
f=d
g=e
for{if base.B2i32(a==h)==0{r= *(*int32)(unsafe.Add(b,uint32(a+i)))
s= *(*int32)(unsafe.Add(b,uint32(a+j)))
t=int32(*(*uint16)(unsafe.Add(b,uint32(n))))
o=r-s*t
if o<0{c=0-int32(uint32(2048-o)>>12)
}else{c=int32(uint32(o+2048)>>12)
}
n=n+2
a=a+4
f=f+base.I64_extend_i32_u(c*c)
g=g+base.I64_extend_i32_s(c)
continue
}
break
break
}
i=i+h
j=j+h
k=k+l1<<(uint(q)%32)
d=f
l=l+1
e=g
continue
}
break
break
}
*(*int64)(unsafe.Add(b,uint32(l6)))=d
*(*int64)(unsafe.Add(b,uint32(l7)))=e
return
}
func Fn28558(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){k:=m.M
var b,l,n,o,p,c,q,d,a,e,f,g,h,i,r int32
var j,s,t float64
b=0
if b<l3{l=l3
}else{l=b
}
n=0
if n<l4{o=l4
}else{o=n
}
p=3
c=l0
q=l2
d=b
for{if base.B2i32(d==l)==0{a=q
e=0
f=l1
for{if base.B2i32(l5==e)==0{g=f
h=o
j=float64(0)
i=c
for{if h!=0{s= *(*float64)(unsafe.Add(k,uint32(i)))
t= *(*float64)(unsafe.Add(k,uint32(g)))
g=g+l5<<(uint(p)%32)
h=h-1
j=base.F64_add(base.F64_mul(s,t),j)
i=i+8
continue
}
break
break
}
*(*float64)(unsafe.Add(k,uint32(a)))=j
r=8
a=a+r
e=e+1
f=f+r
continue
}
break
break
}
c=c+l4<<(uint(p)%32)
q=a
d=d+1
continue
}
break
break
}
return
}
func Fn28593(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{a:=m.M
var aC,bd,be,A,bf,aD,B,C,bg,bh,D,bi,aE,E,F,bj int64
var bk,bl,G,bm,aF,H,I,bn,bo,J,bp,aG,K,L,bq,N int64
var br,bs,bt,bu,bv,bw,O,b,P,c,o,p,aH,Q,aI,R int32
var S,q,aJ,aK,T,aL,aM,aN,aO,U,V,W,d,X,Y,e int32
var Z,f,r,s,aP,aa,aQ,ab,ac,t,aR,aS,ad,aT,aU,aV int32
var aW,ae,af,ag,g,ah,bx,by,bz,bA,bB,bC,ai,h,aj,i int32
var u,v,aX,ak,aY,al,am,w,aZ,a0,an,a1,a2,a3,a4,ao int32
var ap,aq,j,ar,as,k,at,l,x,y,a5,au,a6,av,aw,z int32
var a7,a8,ax,a9,ba,bb,bc,ay,az,aA,n,aB int32
aC=0
if l3!=0{goto b
}
switch l2{case 0:goto c
case 1:goto d
case 2:goto e
default:N=aC
}
a:return N
b:switch l2{case 0:goto f
case 1:goto g
case 2:default:N=aC
goto a
}
Y= *_i32(a,uint32(l0)+48)
e= *_i32(a,uint32(l0)+36)
Z= *_i32(a,uint32(l1)+48)
f= *_i32(a,uint32(l1)+36)
r= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(l0)+28)
aP=16
aa=base.I32_div_s(s,aP)
aQ=4
ab=s-aa<<(uint(aQ)%32)
ac=base.I32_div_s(r,aP)
t=r-ac<<(uint(aQ)%32)
if t<=0{goto h
}
aR=r-t
bh=Fn28589(m,Y+aR,e,Z+aR,f,t,s)
a=m.M
D=bh
i:if 0<ab{goto j
}
aE=D
k:ad=0
if ad<aa{goto l
}
aT=ad
m:aU=4
aV=0
if aV<ac{goto n
}
aW=aV
o:ae=Y
af=Z
ag=ad
E=aE
p:if ag!=aT{goto q
}
return E
g:O= *_i32(a,uint32(l0)+44)
b= *_i32(a,uint32(l0)+36)
P= *_i32(a,uint32(l1)+44)
c= *_i32(a,uint32(l1)+36)
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+28)
aH=16
Q=base.I32_div_s(p,aH)
aI=4
R=p-Q<<(uint(aI)%32)
S=base.I32_div_s(o,aH)
q=o-S<<(uint(aI)%32)
if q<=0{goto r
}
aJ=o-q
be=Fn28589(m,O+aJ,b,P+aJ,c,q,p)
a=m.M
A=be
s:if 0<R{goto t
}
aD=A
u:T=0
if T<Q{goto v
}
aL=T
w:aM=4
aN=0
if aN<S{goto x
}
aO=aN
y:U=O
V=P
W=T
B=aD
z:if W!=aL{goto A
}
return B
f:br= *_i32(a,uint32(l0)+40)
bs= *_i32(a,uint32(l0)+32)
bt= *_i32(a,uint32(l1)+40)
bu= *_i32(a,uint32(l1)+32)
bv= *_i32(a,uint32(l0)+16)
bw= *_i32(a,uint32(l0)+24)
bd=Fn28588(m,br,bs,bt,bu,bv,bw)
a=m.M
return bd
r:A=0
goto s
t:aK=p-R
bf=Fn28589(m,O+aK*b,b,P+c*aK,c,o-q,R)
a=m.M
aD=bf+A
goto u
v:aL=Q
goto w
x:aO=S
goto y
A:d=0
C=B
B:if aO<<4==d{U=U+b<<(uint(aM)%32)
V=V+c<<(uint(aM)%32)
W=W+1
B=C
goto z
}
X=16
bg=Fn28575(m,U+d,b,V+d,c,X,X)
a=m.M
d=d+X
C=bg+C
goto B
h:D=0
goto i
j:aS=s-ab
bi=Fn28589(m,Y+aS*e,e,Z+f*aS,f,r-t,ab)
a=m.M
aE=bi+D
goto k
l:aT=aa
goto m
n:aW=ac
goto o
q:g=0
F=E
C:if aW<<4==g{ae=ae+e<<(uint(aU)%32)
af=af+f<<(uint(aU)%32)
ag=ag+1
E=F
goto p
}
ah=16
bj=Fn28575(m,ae+g,e,af+g,f,ah,ah)
a=m.M
g=g+ah
F=bj+F
goto C
e:as= *_i32(a,uint32(l0)+48)
k= *_i32(a,uint32(l0)+36)
at= *_i32(a,uint32(l1)+48)
l= *_i32(a,uint32(l1)+36)
x= *_i32(a,uint32(l0)+20)
y= *_i32(a,uint32(l0)+28)
a5=16
au=base.I32_div_s(y,a5)
a6=4
av=y-au<<(uint(a6)%32)
aw=base.I32_div_s(x,a5)
z=x-aw<<(uint(a6)%32)
if z<=0{goto D
}
a7=x-z
bo=Fn28574(m,as+a7,k,at+a7,l,z,y)
a=m.M
J=bo
E:if 0<av{goto F
}
aG=J
G:ax=0
if ax<au{goto H
}
a9=ax
I:ba=4
bb=0
if bb<aw{goto J
}
bc=bb
K:ay=as
az=at
aA=ax
K=aG
L:if aA!=a9{goto M
}
N=K
goto a
d:ai= *_i32(a,uint32(l0)+44)
h= *_i32(a,uint32(l0)+36)
aj= *_i32(a,uint32(l1)+44)
i= *_i32(a,uint32(l1)+36)
u= *_i32(a,uint32(l0)+20)
v= *_i32(a,uint32(l0)+28)
aX=16
ak=base.I32_div_s(v,aX)
aY=4
al=v-ak<<(uint(aY)%32)
am=base.I32_div_s(u,aX)
w=u-am<<(uint(aY)%32)
if w<=0{goto N
}
aZ=u-w
bl=Fn28574(m,ai+aZ,h,aj+aZ,i,w,v)
a=m.M
G=bl
O:if 0<al{goto P
}
aF=G
Q:an=0
if an<ak{goto R
}
a1=an
S:a2=4
a3=0
if a3<am{goto T
}
a4=a3
U:ao=ai
ap=aj
aq=an
H=aF
V:if aq!=a1{goto W
}
return H
c:bx= *_i32(a,uint32(l0)+40)
by= *_i32(a,uint32(l0)+32)
bz= *_i32(a,uint32(l1)+40)
bA= *_i32(a,uint32(l1)+32)
bB= *_i32(a,uint32(l0)+16)
bC= *_i32(a,uint32(l0)+24)
bk=Fn28580(m,bx,by,bz,bA,bB,bC)
a=m.M
return bk
N:G=0
goto O
P:a0=v-al
bm=Fn28574(m,ai+a0*h,h,aj+i*a0,i,u-w,al)
a=m.M
aF=bm+G
goto Q
R:a1=ak
goto S
T:a4=am
goto U
W:j=0
I=H
X:if a4<<4==j{ao=ao+h<<(uint(a2)%32)
ap=ap+i<<(uint(a2)%32)
aq=aq+1
H=I
goto V
}
ar=16
bn=Fn28574(m,ao+j,h,ap+j,i,ar,ar)
a=m.M
j=j+ar
I=bn+I
goto X
D:J=0
goto E
F:a8=y-av
bp=Fn28574(m,as+a8*k,k,at+l*a8,l,x-z,av)
a=m.M
aG=bp+J
goto G
H:a9=au
goto I
J:bc=aw
goto K
M:n=0
L=K
Y:if bc<<4==n{ay=ay+k<<(uint(ba)%32)
az=az+l<<(uint(ba)%32)
aA=aA+1
K=L
goto L
}
aB=16
bq=Fn28574(m,ay+n,k,az+n,l,aB,aB)
a=m.M
n=n+aB
L=bq+L
goto Y
}
func Fn29078(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,e,b,n,o,h,i,j,k,p,d,l,q,c,r,s int32
var t,u,v,w,f int32
g=l0+261932
e=l0+243744
b=1
d:if b==8{return
}
n= *_i32(a,uint32(l0)+uint32(_consts[177]))
o=int32(*_u8(a,uint32(b)+uint32(_consts[178])))
if n&o!=0{goto e
}
t= *_i32(a,uint32(l0)+uint32(_consts[180]))
if t!=0{goto f
}
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u)+uint32(_consts[181]))
if v==0{goto g
}
w=int32(*_u8(a,uint32(l0)+uint32(_consts[182])))
f=base.B2i32(w==1)
a:if f!=0{goto b
}
h: *_i32(a,uint32(g+b<<2))=0
b:b=b+1
goto d
e:h=Fn26790(m,e,b)
a=m.M
if h!=0{goto i
}
i=0
j:if i==0{goto h
}
j=0
if 7<uint32((b-1)&255){d=j
goto c
}
k= *_i32(a,uint32(e+b<<2+216))
if k== -1{d=j
goto c
}
p= *_i32(a,uint32(e+k<<2+396))
d=p
c: *_i32(a,uint32(g+b<<2))=d
l= *_i32(a,uint32(l0)+uint32(_consts[179]))
q=int32(*_u8(a,uint32(l)+16))
c=0
k:if c==q{goto b
}
r= *_i32(a,uint32(l)+12)
if d==r+c*22668{goto l
}
m:c=c+1
goto k
i:i=h+1228
goto j
l:s= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=int32(int64(s)|int64(int32(1)<<(uint(c)%32)))
goto m
f:f=0
goto a
g:f=1
goto a
}
func Fn29136(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,b,c,g,n,d,h,e,f,o,p,q,r,s,i,j int32
var k,t,u,v,w int32
l=m.G0
b=l-384
m.G0=b
c= *_i32(a,uint32(l0)+52)
g= *_i32(a,uint32(c)+24)
if g!=0{goto a
}
b:d=l2
h=base.B2i32(g==0)
c:e=d
f=d*28+16
d:if e<=1{goto e
}
i=e-1
j= *_i32(a,uint32(l0)+52)
k=f-28
t= *(*int32)(unsafe.Add(a,_consts[183]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,j+f-44)
a=m.M
v=m.ExcPending
if v!=0{goto f
}
if u!=0{e=i
f=k
goto d
}
w= *_i32(a,uint32(k+j))
base.MemoryCopy(m,b+8,w+12,int32(376))
d=i
h=0
goto c
a:n= *_i32(a,uint32(c)+16)
base.MemoryCopy(m,b+8,n+12,int32(376))
goto b
e:if h==0{goto g
}
h:q= *_i32(a,uint32(c)+16)
r= *_i32(a,uint32(q)+4)
s= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(r)+uint32(_consts[184]))=s
m.G0=b+384
return
g:o= *_i32(a,uint32(l1)+44)
Fn26099(m,o,b+8)
a=m.M
p=m.ExcPending
if p==0{goto h
}
f:return
}
func Fn29242(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 float64)float64{e:=m.M
var c,b,n,o int32
var a,f,d,g,h,i,j,k,l float64
if l0!=1{goto a
}
l=float64(-1)
b:return l
c:return base.F64_div(base.F64_convert_i32_s(l2),float64(90000))
a:if l1==0{goto c
}
c=0
b=l3
a=float64(1e+16)
d:if c==10{goto e
}
n= *(*int32)(unsafe.Add(e,uint32(b)))
if n==0{goto f
}
i=a
g:c=c+1
b=b+24
a=i
goto d
h:if base.F64_lt(a,float64(1e+16))!=0{goto i
}
j=float64(-1)
j:if 9<uint32(c){goto k
}
k=l4
l:l=k
goto b
e:if base.F64_lt(a,float64(1e+16))!=0{goto m
}
f=float64(-1)
n:return f
m:f=a
goto n
f:o= *(*int32)(unsafe.Add(e,uint32(b+4)))
if o==0{goto h
}
d= *(*float64)(unsafe.Add(e,uint32(b+16)))
if base.F64_gt(a,d)!=0{goto o
}
g=a
p:if base.F64_ge(d,float64(0))!=0{goto q
}
h=a
r:i=h
goto g
o:g=d
goto p
q:h=g
goto r
i:j=a
goto j
k:k=j
goto l
}
func Fn29268(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,g,h,l,c,d,j,i,k int32
*_i32(a,uint32(l0)+3172)=l1
e=l0
b=0
f=25386800
g=1
for{if b!=11{h=b<<2
*_i32(a,uint32(l0+3084+h))=g
l= *_i32(a,uint32(h)+uint32(_consts[185]))
*_i32(a,uint32(h+(l0+2996)))=l
c=0
d=e
for{if c==32{break
}
i= *_i32(a,uint32(c+f))
*_i32(a,uint32(d))=i
k=4
*_i32(a,uint32(d+k))=l1*base.I32_extend16_s(i)+i>>16
c=c+k
d=d+8
continue
break
}
j=1
e=e+136
b=b+j
f=f+32
g=g<<(uint(j)%32)
continue
}
break
break
}
*_i32(a,uint32(l0)+2992)=11
return
}
func Fn29396(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,j,d,e,k,f,l,g,n,o,p,h,q,r,s,t int32
var u,i,v,w,b int32
c=int32(*_u8(a,uint32(l2)+36))
j= *_i32(a,uint32(l2)+40)
if j==0{goto c
}
switch c{case 0,1:goto d
case 2:goto e
default:}
b:return
a: *_i32(a,uint32(l4))=b
goto b
c:switch c{case 0,1:goto f
case 2:default:goto b
}
g= *_i32(a,uint32(l2)+16)
n= *_i32(a,uint32(l2)+4)
o=base.I32_div_s(g+(l0-n),g)
*_i32(a,uint32(l3))=o
p= *_i32(a,uint32(l2)+8)
h= *_i32(a,uint32(l2)+20)
q=base.I32_div_s(l1-p+h,h)
b=q
goto a
f:d= *_i32(a,uint32(l2)+16)
e=1
k=base.I32_div_s(l0+d-e,d)
*_i32(a,uint32(l3))=k
f= *_i32(a,uint32(l2)+20)
l=base.I32_div_s(l1+f-e,f)
b=l
goto a
e:t= *_i32(a,uint32(l2)+4)
u= *_i32(a,uint32(l2)+16)
i=1
*_i32(a,uint32(l3))=t+u*(l0-i)
v= *_i32(a,uint32(l2)+8)
w= *_i32(a,uint32(l2)+20)
b=v+w*(l1-i)
goto a
d:r= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l3))=r*l0
s= *_i32(a,uint32(l2)+20)
b=s*l1
goto a
}
func Fn29503(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,k,l,n,b,c,e,f,g,t,o,p,d,h,u,v int32
var q,w,r,s,x,i int32
_=t
j=0
switch l2-8{case 0:k=l4<<11|base.B2i32(1<uint32(l3))<<10
b=k+28178832
c=k+28182928
default:b=j
c=j
case 2:l=l4<<11|base.B2i32(1<uint32(l3))<<10
b=l+28200336
c=l+28204432
case 4:n=l4<<11|base.B2i32(1<uint32(l3))<<10
b=n+28221840
c=n+28225936
}
e= *_i32(a,uint32(l0)+12)
if l4!=0{d=2400
h=300
}else{f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l3<<2)+uint32(_consts[186]))
t=base.B2i32(f<g)
if f<g{o=2875
}else{o=4994
}
if f<g{p=562
}else{p=100
}
d=o
h=p
}
if d<e{u= *_i32(a,uint32(b+l1<<2))
i=u
}else{if e<h{v= *_i32(a,uint32(c+l1<<2))
i=v
}else{q=l1<<2
w= *_i32(a,uint32(c+q))
r= *_i32(a,uint32(q+b))
s=d-h
x=base.I32_div_s((w-r)*(d-e)+int32(uint32(s)>>1),s)
i=x+r
}
}
return i
}
func Fn29510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,x,y,z,c,d,i,A,j,k,l,n,o int32
var e,p,q,f,r,s,g,t,b,u,v,w int64
h=0
x= *_i32(a,uint32(l0)+uint32(_consts[180]))
if x!=0{c=h
goto a
}
y= *_i32(a,uint32(l0)+uint32(_consts[187]))
if y<=0{c=h
goto a
}
z=int32(*_u8(a,uint32(l0)+uint32(_consts[182])))
c=base.B2i32(z==1)
a:if c!=0{goto c
}
d=10
d:i= *_i32(a,uint32(l0)+uint32(_consts[188]))
e=base.I64_extend_i32_s(i)
A= *_i32(a,uint32(l0))
j= *_i32(a,uint32(A)+uint32(_consts[189]))
p=base.I64_extend_i32_s(j)
if 3<uint32(l1){goto b
}
if l1==1{goto b
}
q=e*base.I64_extend_i32_u(d)*p
e:k= *_i32(a,uint32(l0)+uint32(_consts[190]))
l=i>>5
if l<k{goto f
}
n=l
g:f=base.I64_extend_i32_s(n)
r=base.I64_div_s(q,base.I64_extend_i32_s(d+j-1))
if f<r{goto h
}
s=f
i:if l1&254==4{goto j
}
g=s
k:t=int64(*_i32(a,uint32(l0)+uint32(_consts[191])))
if g<t{goto l
}
b=t
m:o= *_i32(a,uint32(l0)+uint32(_consts[192]))
if o!=0{goto n
}
w=b
o:return base.I32_wrap_i64(w)
c:d=6
goto d
b:q=p*e
goto e
f:n=k
goto g
h:s=r
goto i
j:g=f
goto k
l:b=g
goto m
n:u=base.I64_div_s(base.I64_extend_i32_u(o)*e,int64(100))
if b<u{goto p
}
v=u
q:w=v
goto o
p:v=b
goto q
}
func Fn29582(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,e,f,b,i,n,j,k,c,g,l,o,p,q int32
var d int64
_=n
h=0
if l1==h{base.MemoryFill(m,l0,int32(0),int32(104))
}else{d=0
*_i64(a,uint32(l0)+24)=d
*_i64(a,uint32(l0)+16)=d
*_i64(a,uint32(l0)+8)=d
*_i64(a,uint32(l0))=d
e=l0+32
f=h
for{if f!=8{b=0
for{if b==9{break
}
i=1
*_u8(a,uint32(b+e))=uint8(i)
b=b+i
continue
break
}
e=e+9
f=f+1
continue
}
break
break
}
n=base.B2i32(l1==1)
if l1==1{j=16
}else{j=4
}
if l1==1{k=25567728
}else{k=25567718
}
c=k
g=j
for{if g==0{break
}
l=1
o=int32(*_i8(a,uint32(c+l)))
p=int32(*_i8(a,uint32(c)))
q=0
*_u8(a,uint32(o+(l0+p*9)+33))=uint8(q)
c=c+2
g=g-l
continue
break
}
}
return
}
func Fn29598(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var u,b,g,v,w,x,y,z,h,f,A,B,i,d,e,C int32
var D,E,F,c,G,H,I,j,J,K,L,N int32
var k,l,n,O,P,o,Q,p,R,S,T,q,r,s,U,t int64
var V,W int64
u=m.G0
b=u-16
m.G0=b
g= *_i32(a,uint32(l0)+uint32(_consts[193]))
if g!=10{goto c
}
if l3==0{goto b
}
d:k= *_i64(a,uint32(l2)+8)
l=3
*_i64(a,uint32(l2)+8)=k>>(uint(l)%64)+k
n= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(l2)+16)=n>>(uint(l)%64)+n
a:m.G0=b+16
return
b:v= *_i32(a,uint32(l0)+uint32(_consts[194]))
if v!=3{goto a
}
w=int32(*_u8(a,uint32(l0)+uint32(_consts[195])))
x= *_i32(a,uint32(l0))
y=int32(*_u8(a,uint32(l0)+uint32(_consts[196])))
z=int32(*_u8(a,uint32(x+y)+256))
if base.B2i32(w&253==0)|base.B2i32(z&254==2)!=0{goto a
}
h=8
f=b+h
A= *_i32(a,uint32(l1)+uint32(_consts[197]))
B= *_i32(a,uint32(A))
i=int32(*_u8(a,uint32(B)))
d=int32(*_u8(a,uint32(i)+uint32(_consts[198])))
e=int32(*_u8(a,uint32(i)+uint32(_consts[199])))
C= *_i32(a,uint32(l1)+uint32(_consts[200]))
D=int32(*_u8(a,uint32(C)+140))
if D&h!=0{goto e
}
J= *_i32(a,uint32(l1)+252)
K= *_i32(a,uint32(l1)+268)
S=Fn28198(m,J,K,e,d)
a=m.M
*_i64(a,uint32(b))=S
L= *_i32(a,uint32(l1)+24)
N= *_i32(a,uint32(l1)+40)
T=Fn28198(m,L,N,e,d)
a=m.M
q=T
f: *_i64(a,uint32(f))=q
r= *_i64(a,uint32(b)+8)
s= *_i64(a,uint32(b))
if r<=s{goto a
}
U= *_i64(a,uint32(l2)+8)
t=U+(r-s)
*_i64(a,uint32(l2)+8)=t
V=int64(*_i32(a,uint32(l1)+uint32(_consts[202])))
W=int64(*_i32(a,uint32(l2)))
*_i64(a,uint32(l2)+16)=t<<7+(V*W+256)>>9
goto a
c:if l3==0{goto b
}
if g==11{goto d
}
goto b
e:E= *_i32(a,uint32(l1)+uint32(_consts[201]))
F= *_i32(a,uint32(l1)+252)
c=1
G= *_i32(a,uint32(l1)+268)
O=Fn28199(m,F<<(uint(c)%32),G,e,d)
a=m.M
*_i64(a,uint32(b))=O
H= *_i32(a,uint32(l1)+24)
I= *_i32(a,uint32(l1)+40)
P=Fn28199(m,H<<(uint(c)%32),I,e,d)
a=m.M
*_i64(a,uint32(f))=P
j=E<<(uint(c)%32)-16
o=base.I64_extend_i32_u(int32(uint32(c<<(uint(j)%32))>>(uint(c)%32)))
Q= *_i64(a,uint32(b))
p=base.I64_extend_i32_u(j)
*_i64(a,uint32(b))=(o+Q)>>(uint(p)%64)
R= *_i64(a,uint32(f))
q=(R+o)>>(uint(p)%64)
goto f
}
func Fn29867(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,k,b,f,d,q,c,r,l,s,t,u,v,w,x,g int32
var h,i,j,n,y,z,o,p int32
e=0
if l2<=e{goto a
}
k=l2&3
if 4<=uint32(l2){goto b
}
h=e
c:i=l1+h
j=l0+h<<2
n=k
d:y= *_i32(a,uint32(j))
z=int32(uint32(y)>>8)
*_u8(a,uint32(i))=uint8(z)
o=1
p=n-o
if p!=0{i=i+o
j=j+4
n=p
goto d
}
a:return
b:b=l0
f=e
e:d=l1+f
q= *_i32(a,uint32(b))
c=8
r=int32(uint32(q)>>(uint(c)%32))
*_u8(a,uint32(d))=uint8(r)
l=4
s= *_i32(a,uint32(b+l))
t=int32(uint32(s)>>(uint(c)%32))
*_u8(a,uint32(d+1))=uint8(t)
u= *_i32(a,uint32(b+c))
v=int32(uint32(u)>>(uint(c)%32))
*_u8(a,uint32(d+2))=uint8(v)
w= *_i32(a,uint32(b+12))
x=int32(uint32(w)>>(uint(c)%32))
*_u8(a,uint32(d+3))=uint8(x)
g=f+l
if l2&2147483644!=g{b=b+16
f=g
goto e
}
if k==0{goto a
}
h=g
goto c
}
func Fn29954(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,x,d,b,l,e,f,n,g,o,p,c,h,q,r,s int32
var t,i,u,j,v,w int32
if 0<l2{k=4
x= *_i32(a,uint32(l3-k))
d=l0
b=l1-k
l=l2
e=l3
f=x
for{n= *_i32(a,uint32(b+8))
g=4
o=b+g
p= *_i32(a,uint32(o))
c=1
h=2139062143
q=int32(uint32(n^p)>>(uint(c)%32))&h+n&p
r= *_i32(a,uint32(b))
s=int32(uint32(r^f)>>(uint(c)%32))&h+r&f
t=int32(uint32(q^s)>>(uint(c)%32))&h+s&q
i= -16711936
u= *_i32(a,uint32(d))
j=16711935
v=(t&i+u&i)&i|(t&j+u&j)&j
*_i32(a,uint32(e))=v
w=l-c
if w!=0{d=d+g
b=o
l=w
e=e+g
f=v
continue
}
break
break
}
}else{}
return
}
func Fn30237(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,p,e,f,g,q,r,h,k,b,s,i,c,t int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
p= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{q= *_i32(a,uint32(p+f<<2))
r= *_i32(a,uint32(e))
h=q
k=j
b=r
for{s=int32(*_u16(a,uint32(b+4)))
i=4095
c=2
t= *_i32(a,uint32(d+s&i<<(uint(c)%32))+uint32(_consts[203]))
u=int32(*_u16(a,uint32(b+c)))
v= *_i32(a,uint32(d+u&i<<(uint(c)%32))+uint32(_consts[204]))
w=int32(*_u16(a,uint32(b)))
x= *_i32(a,uint32(d+w&i<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u16(a,uint32(h))=uint16(y)
l=k-1
if l!=0{h=h+c
k=l
b=b+6
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30240(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,p,e,f,g,q,r,h,k,b,s,i,c,t int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
p= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{q= *_i32(a,uint32(p+f<<2))
r= *_i32(a,uint32(e))
h=q
k=j
b=r
for{s=int32(*_u16(a,uint32(b+4)))
i=4095
c=2
t= *_i32(a,uint32(d+s&i<<(uint(c)%32))+uint32(_consts[203]))
u=int32(*_u16(a,uint32(b+c)))
v= *_i32(a,uint32(d+u&i<<(uint(c)%32))+uint32(_consts[204]))
w=int32(*_u16(a,uint32(b)))
x= *_i32(a,uint32(d+w&i<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u16(a,uint32(h))=uint16(y)
l=k-1
if l!=0{h=h+c
k=l
b=b+8
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30241(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,p,e,f,g,q,r,h,k,b,s,i,c,t int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
p= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{q= *_i32(a,uint32(p+f<<2))
r= *_i32(a,uint32(e))
h=q
k=j
b=r
for{s=int32(*_u16(a,uint32(b)))
i=4095
c=2
t= *_i32(a,uint32(d+s&i<<(uint(c)%32))+uint32(_consts[203]))
u=int32(*_u16(a,uint32(b+c)))
v= *_i32(a,uint32(d+u&i<<(uint(c)%32))+uint32(_consts[204]))
w=int32(*_u16(a,uint32(b+4)))
x= *_i32(a,uint32(d+w&i<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u16(a,uint32(h))=uint16(y)
l=k-1
if l!=0{h=h+c
k=l
b=b+6
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30242(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,p,e,f,g,q,r,h,k,b,s,i,c,t int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
p= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{q= *_i32(a,uint32(p+f<<2))
r= *_i32(a,uint32(e))
h=q
k=j
b=r
for{s=int32(*_u16(a,uint32(b)))
i=4095
c=2
t= *_i32(a,uint32(d+s&i<<(uint(c)%32))+uint32(_consts[203]))
u=int32(*_u16(a,uint32(b+c)))
v= *_i32(a,uint32(d+u&i<<(uint(c)%32))+uint32(_consts[204]))
w=int32(*_u16(a,uint32(b+4)))
x= *_i32(a,uint32(d+w&i<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u16(a,uint32(h))=uint16(y)
l=k-1
if l!=0{h=h+c
k=l
b=b+8
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30243(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,p,e,f,g,q,r,h,k,b,s,i,c,t int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
p= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{q= *_i32(a,uint32(e))
r= *_i32(a,uint32(p+f<<2))
h=r
k=j
b=q+6
for{s=int32(*_u16(a,uint32(b-4)))
i=4095
c=2
t= *_i32(a,uint32(d+s&i<<(uint(c)%32))+uint32(_consts[203]))
u=int32(*_u16(a,uint32(b-c)))
v= *_i32(a,uint32(d+u&i<<(uint(c)%32))+uint32(_consts[204]))
w=int32(*_u16(a,uint32(b)))
x= *_i32(a,uint32(d+w&i<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u16(a,uint32(h))=uint16(y)
l=k-1
if l!=0{h=h+c
k=l
b=b+8
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30244(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,o,d,p,e,f,g,q,r,h,k,b,s,i,c,t int32
var u,v,w,x,y,l,n int32
if l4<=0{}else{j= *_i32(a,uint32(l0)+28)
if j==0{}else{o= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(o)+20)
p= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{q= *_i32(a,uint32(e))
r= *_i32(a,uint32(p+f<<2))
h=r
k=j
b=q+6
for{s=int32(*_u16(a,uint32(b)))
i=4095
c=2
t= *_i32(a,uint32(d+s&i<<(uint(c)%32))+uint32(_consts[203]))
u=int32(*_u16(a,uint32(b-c)))
v= *_i32(a,uint32(d+u&i<<(uint(c)%32))+uint32(_consts[204]))
w=int32(*_u16(a,uint32(b-4)))
x= *_i32(a,uint32(d+w&i<<(uint(c)%32)))
y=int32(uint32(t+(v+x))>>16)
*_u16(a,uint32(h))=uint16(y)
l=k-1
if l!=0{h=h+c
k=l
b=b+8
continue
}
break
break
}
n=1
if 2<=g{e=e+4
f=f+n
g=g-n
continue
}
break
break
}
}
}
return
}
func Fn30298(m*base.Module,l0 int32){a:=m.M
var i,j,k,l,n,c,d,o,p,e,q,r,s,t,u,v int32
var b,f,w,g,x,y,z,h,A,B int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+360)
n= *_i32(a,uint32(l0)+328)
if n!=0{goto c
}
c=19162
d: *_i32(a,uint32(l)+92)=c
d= *_i32(a,uint32(l0)+200)
o= *_i32(a,uint32(l0)+264)
p=base.I32_rem_u_s(d,o)
if p!=0{goto e
}
f:v= *_i32(a,uint32(l0)+60)
if 0<v{goto g
}
a:B=m.G0
m.G0=B+32
return
b:base.Wasm_trap_unreachable()
for{}
c:c=19161
goto d
e:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+24)=d
*_i32(a,uint32(e)+20)=129
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l0)+264)
*_i32(a,uint32(q)+28)=r
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(s))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u==0{goto f
}
return
g:b=52
f=0
h:w= *_i32(a,uint32(l0)+360)
g=w+b
x= *_i32(a,uint32(l0)+200)
y= *_i32(a,uint32(l0)+264)
z=base.I32_div_u_s(x,y)
*_i32(a,uint32(g))=z
*_i32(a,uint32(g-40))=19163
h=f+1
A= *_i32(a,uint32(l0)+60)
if h<A{b=b+4
f=h
goto h
}
goto a
goto a
}
func Fn30309(m*base.Module,l0 int32){a:=m.M
var i,j,k,l,n,c,d,o,p,e,q,r,s,t,u,v int32
var b,f,w,g,x,y,z,h,A,B int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+360)
n= *_i32(a,uint32(l0)+328)
if n!=0{goto c
}
c=19173
d: *_i32(a,uint32(l)+92)=c
d= *_i32(a,uint32(l0)+200)
o= *_i32(a,uint32(l0)+264)
p=base.I32_rem_u_s(d,o)
if p!=0{goto e
}
f:v= *_i32(a,uint32(l0)+60)
if 0<v{goto g
}
a:B=m.G0
m.G0=B+32
return
b:base.Wasm_trap_unreachable()
for{}
c:c=19172
goto d
e:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+24)=d
*_i32(a,uint32(e)+20)=127
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l0)+264)
*_i32(a,uint32(q)+28)=r
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(s))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u==0{goto f
}
return
g:b=52
f=0
h:w= *_i32(a,uint32(l0)+360)
g=w+b
x= *_i32(a,uint32(l0)+200)
y= *_i32(a,uint32(l0)+264)
z=base.I32_div_u_s(x,y)
*_i32(a,uint32(g))=z
*_i32(a,uint32(g-40))=19174
h=f+1
A= *_i32(a,uint32(l0)+60)
if h<A{b=b+4
f=h
goto h
}
goto a
goto a
}
func Fn30320(m*base.Module,l0 int32){a:=m.M
var i,j,k,l,n,c,d,o,p,e,q,r,s,t,u,v int32
var b,f,w,g,x,y,z,h,A,B int32
i=m.G0
j=m.G4
if i-j<65536{goto b
}
k=m.G0
m.G0=k-32
l= *_i32(a,uint32(l0)+360)
n= *_i32(a,uint32(l0)+328)
if n!=0{goto c
}
c=19184
d: *_i32(a,uint32(l)+92)=c
d= *_i32(a,uint32(l0)+200)
o= *_i32(a,uint32(l0)+264)
p=base.I32_rem_u_s(d,o)
if p!=0{goto e
}
f:v= *_i32(a,uint32(l0)+60)
if 0<v{goto g
}
a:B=m.G0
m.G0=B+32
return
b:base.Wasm_trap_unreachable()
for{}
c:c=19183
goto d
e:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+24)=d
*_i32(a,uint32(e)+20)=127
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l0)+264)
*_i32(a,uint32(q)+28)=r
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(s))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u==0{goto f
}
return
g:b=52
f=0
h:w= *_i32(a,uint32(l0)+360)
g=w+b
x= *_i32(a,uint32(l0)+200)
y= *_i32(a,uint32(l0)+264)
z=base.I32_div_u_s(x,y)
*_i32(a,uint32(g))=z
*_i32(a,uint32(g-40))=19185
h=f+1
A= *_i32(a,uint32(l0)+60)
if h<A{b=b+4
f=h
goto h
}
goto a
goto a
}
func Fn30339(m*base.Module,l0 int32){a:=m.M
var l,n,o,b,d,e,p,q,f,r,s,t,g,u,v,c int32
var h,i,w,x,j,y,z,A,k,B,C,D int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
b= *_i32(a,uint32(l0)+24)
d= *_i32(a,uint32(b))
e=1
*_i32(a,uint32(b))=d+e
p=255
*_u8(a,uint32(d))=uint8(p)
q= *_i32(a,uint32(b)+4)
f=q-e
*_i32(a,uint32(b)+4)=f
if f!=0{goto b
}
r= *_i32(a,uint32(b)+12)
s=m.T0[r].(func(*base.Module,int32)int32)(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto b
}
g= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+20)=24
u= *_i32(a,uint32(g))
m.T0[u].(func(*base.Module,int32))(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:c= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(c))
i=1
*_i32(a,uint32(c))=h+i
w=217
*_u8(a,uint32(h))=uint8(w)
x= *_i32(a,uint32(c)+4)
j=x-i
*_i32(a,uint32(c)+4)=j
if j!=0{goto c
}
y= *_i32(a,uint32(c)+12)
z=m.T0[y].(func(*base.Module,int32)int32)(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto c
}
k= *_i32(a,uint32(l0))
*_i32(a,uint32(k)+20)=24
B= *_i32(a,uint32(k))
m.T0[B].(func(*base.Module,int32))(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:D=m.G0
m.G0=D+32
return
d:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn30753(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,i,c,d,e,f,j,k,l,n,g,o,p,h,q,r int32
var w,s,t,u,v int32
b=0
if l0==b{}else{if l1==0{}else{i=int32(*_u16(a,uint32(l0)+2))
if i==0{s=b
t=b
u=b
v=b
}else{c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c))
if i==1{s=d
t=e
u=d
v=e
}else{f=c+8
j=d
k=e
l=d
n=e
for{g= *_i32(a,uint32(f+4))
if l<g{o=g
}else{o=l
}
if g<j{p=g
}else{p=j
}
h= *_i32(a,uint32(f))
if n<h{q=h
}else{q=n
}
if h<k{r=h
}else{r=k
}
w=f+8
if uint32(w)<uint32(c+i<<3){f=w
j=p
k=r
l=o
n=q
continue
}
break
break
}
s=p
t=r
u=o
v=q
}
}
*_i32(a,uint32(l1)+8)=v
*_i32(a,uint32(l1))=t
*_i32(a,uint32(l1)+12)=u
*_i32(a,uint32(l1)+4)=s
}
}
return
}
func Fn30759(m*base.Module,l0 int32)int32{k:=m.M
var l,a,b,p,c,q,d,r,e,s,n,f,g,h,i,j int32
var t,u,v,w,x,o int32
l=0
if l0==l{o=l
}else{a= *(*int32)(unsafe.Add(k,uint32(l0)+4))
b=31
p=a>>(uint(b)%32)
c= *(*int32)(unsafe.Add(k,uint32(l0)))
q=c>>(uint(b)%32)
d= *(*int32)(unsafe.Add(k,uint32(l0)+8))
r=d>>(uint(b)%32)
e= *(*int32)(unsafe.Add(k,uint32(l0)+12))
s=e>>(uint(b)%32)
n=a^p-p|(c^q-q)|(d^r-r)|(e^s-s)
if n<=0{o=l
}else{if 32768<=uint32(n){f=17-base.I32_clz(n)
g=e>>(uint(f)%32)
h=c>>(uint(f)%32)
i=d>>(uint(f)%32)
j=a>>(uint(f)%32)
}else{g=e
h=c
i=d
j=a
}
t=0
u=i*j
v=g*h
w=v-u
if w<t{x=t-(u+v)
}else{x=w
}
o=base.B2i32(uint32(int32(uint32(i*i+g*g+j*j+h*h)>>5))<uint32(x))
}
}
return o
}
func Fn30783(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var a3,a4,a5,o,I,p,a6,a7,a8,a9,ba,bb,X,bc,bd,be int32
var Y,bf,bg,q,Z,bh,J,K,r,aa,bi,L,N,ab,ac,ad int32
var ae,af,bj,O,s,bk,bl,ag,ah,h,i,bm,bn,bo,ai,b int32
var bp,aj,ak,bq,br,bs,bt,bu,bv,bw,t,u,bx,by,al,v int32
var w,am,an,ao,d,j,x,ap,bz,f,y,aq,bA,e,ar,k int32
var bB,as,at,z,bC,au,P,av,aw,ax,l,g,Q,ay,az,bD int32
var aA,A,B,aB,C,D,n,aC,aD,aE,aF,aG,aH,E,aI,aJ int32
var aK,R,S,c int32
var aL,T,U,aM,bE,aN,aO,aP,bF,bG,aQ,aR,aS,bH,V,aT int64
var aU,aV,aW,aX,aY,W,bI,aZ,F,G,H,bJ,a0,bK,a1,bL int64
var a2 int64
_,_=bB,bC
a3=m.G0
a4=m.G4
if a3-a4<65536{goto m
}
a5=m.G0
o=a5-16
m.G0=o
if l0==0{goto n
}
I= *_i32(a,uint32(l0)+88)
if I==0{goto o
}
p=6
if l1==0{c=p
goto a
}
a6= *_i32(a,uint32(l1)+4)
if a6<0{c=p
goto a
}
a7= *_i32(a,uint32(l1)+8)
if a7<0{c=p
goto a
}
a8= *_i32(a,uint32(l1))
if 4<uint32(a8){c=p
goto a
}
a9= *_i32(a,uint32(I)+40)
*_i32(a,uint32(a9)+12)=0
ba= *_i32(a,uint32(l0)+96)
bb= *_i32(a,uint32(ba)+12)
X= *_i32(a,uint32(bb)+88)
if X!=0{goto p
}
be= *_i32(a,uint32(l0)+8)
if be&3==2{goto q
}
ai=0
b= *_i32(a,uint32(l0)+88)
bp=int32(*_u8(a,uint32(l0)+8))
if bp&1!=0{goto r
}
B=b+12
*_i32(a,uint32(B)+24)=0
V=0
*_i64(a,uint32(B)+16)=V
*_i64(a,uint32(B)+8)=V
*_i64(a,uint32(B))=V
aB=65536
*_i32(a,uint32(b)+16)=aB
aJ=20
aK=aB
s: *_i32(a,uint32(aJ+b))=aK
R=0
f:S=R
g:c=S
a:m.G0=o+16
return c
m:base.Wasm_trap_unreachable()
for{}
n:c=35
goto a
o:c=36
goto a
p:bc=m.T0[X].(func(*base.Module,int32,int32)int32)(m,I,l1)
a=m.M
bd=m.ExcPending
if bd==0{c=bc
goto a
}
t:return 0
q:Y=o+12
bf=int32(*_u8(a,uint32(l0)+8))
if bf&2==0{goto u
}
bg= *_i32(a,uint32(l1))
if bg!=0{goto v
}
q= *_i32(a,uint32(l1)+4)
Z= *_i32(a,uint32(l1)+12)
if Z!=0{goto w
}
J=q
x:K= *_i32(a,uint32(l1)+8)
r=23
aa= *_i32(a,uint32(l1)+16)
if aa!=0{goto y
}
L=K
z:if K!=0{goto A
}
N=J
B:if q!=0{goto C
}
ab=N
D:ac=(ab+32)& -64
if ac==0{h=r
goto b
}
if q!=0{goto E
}
ad=L
F:ae=(ad+32)& -64
if ae==0{h=r
goto b
}
af= *_i32(a,uint32(l0)+28)
if af<=0{h=r
goto b
}
bj= *_i32(a,uint32(l0)+32)
O=0
s=bj+8
G:bk= *_i32(a,uint32(s+4))
if ae!=(bk+32)&-64{goto h
}
bl= *_i32(a,uint32(s))
if ac!=(bl+32)&-64{goto h
}
ag=0
if Y==ag{h=ag
goto b
}
*_i32(a,uint32(Y))=O
i=0
d:if i!=0{c=i
goto a
}
bm= *_i32(a,uint32(o)+12)
bn=Fn30782(m,l0,bm)
a=m.M
bo=m.ExcPending
if bo!=0{goto t
}
c=bn
goto a
u:i=35
goto d
v:i=7
goto d
w:bh=base.I32_div_s(Z*q+36,int32(72))
J=bh
goto x
y:bi=base.I32_div_s(aa*K+36,int32(72))
L=bi
goto z
b:i=h
goto d
A:N=L
goto B
C:ab=J
goto D
E:ad=N
goto F
H:h=r
goto b
h:ah=O+1
if af!=ah{O=ah
s=s+16
goto G
}
goto H
i:aF=23
aG=(aC+32)>>6
if 65535<aG{R=aF
goto f
}
aH=(aE+32)>>6
if 65535<aH{R=aF
goto f
}
*_u16(a,uint32(b)+14)=uint16(aH)
*_u16(a,uint32(b)+12)=uint16(aG)
W=int64(*_i32(a,uint32(b)+20))
bI=int64(*_i16(a,uint32(l0)+72))
aZ=W*bI
F=63
G=32768
H=16
E= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(aZ+aZ>>(uint(F)%64)+G)>>(uint(H)%64)))&E
bJ=int64(*_i16(a,uint32(l0)+70))
a0=W*bJ
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(a0+a0>>(uint(F)%64)+G)>>(uint(H)%64)))+63)&E
bK=int64(*_i16(a,uint32(l0)+74))
a1=W*bK
aI=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(a1+a1>>(uint(F)%64)+G)>>(uint(H)%64)))+aI)&E
bL=int64(*_i16(a,uint32(l0)+76))
a2=bL*base.I64_extend_i32_s(aD)
aJ=36
aK=(base.I32_wrap_i64(int64(uint64(a2+a2>>(uint(F)%64)+G)>>(uint(H)%64)))+aI)&E
goto s
c:aT=int64(*_u16(a,uint32(l0)+68))
aU=aT*base.I64_extend_i32_s(D)
aV=63
aW=32768
aX=16
aY=base.I64_extend_i32_s(n)*aT
aC=base.I32_wrap_i64(int64(uint64(aY+aY>>(uint(aV)%64)+aW)>>(uint(aX)%64)))
aD=n
aE=base.I32_wrap_i64(int64(uint64(aU+aU>>(uint(aV)%64)+aW)>>(uint(aX)%64)))
goto i
j: *_i32(a,uint32(b)+20)=C
D=C
n=C
goto c
r:aj= *_i32(a,uint32(l1))
switch aj{case 0:goto I
case 1:goto J
case 2:goto K
case 3:goto L
case 4:goto M
default:d=ai
j=ai
}
k:x= *_i32(a,uint32(l1)+4)
ap= *_i32(a,uint32(l1)+12)
if ap!=0{goto N
}
f=x
O:y= *_i32(a,uint32(l1)+8)
aq= *_i32(a,uint32(l1)+16)
if aq!=0{goto P
}
e=y
Q:if x!=0{goto R
}
ar=1
S:if ar!=0{goto T
}
U:if d==0{goto V
}
z=0
aN=base.I64_extend_i32_s(f)
bC=base.B2i32(f<z)
if f<z{goto W
}
aO=aN
X:aP=base.I64_extend_i32_u(d)
bF=base.I64_div_u_s(aO<<16+int64(uint64(aP)>>1),aP)
au=base.I32_wrap_i64(bF)
if f<z{goto Y
}
P=au
Z: *_i32(a,uint32(b)+16)=P
l=f
g=P
aa:if y==0{goto ab
}
az=e
ac:switch aj{case 0:aC=l
aD=g
aE=az
goto i
default:case 3:goto ad
}
bD= *_i32(a,uint32(b)+20)
D=bD
n=g
goto c
l: *_i32(a,uint32(b)+16)=A
D=A
n=A
goto c
e:am=31
an=w>>(uint(am)%32)
ao=v>>(uint(am)%32)
d=v^ao-ao
j=an^w-an
goto k
J:bx=int32(*_i16(a,uint32(l0)+70))
by=int32(*_i16(a,uint32(l0)+72))
al=bx-by
v=al
w=al
goto e
M:t= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+16)=t
u= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+20)=u
if t==0{A=u
goto l
}
if u!=0{D=u
n=t
goto c
}
C=t
goto j
L:bu=int32(*_i16(a,uint32(l0)+76))
bv=int32(*_i16(a,uint32(l0)+70))
bw=int32(*_i16(a,uint32(l0)+72))
v=bu
w=bv-bw
goto e
K:bq= *_i32(a,uint32(l0)+60)
br= *_i32(a,uint32(l0)+52)
bs= *_i32(a,uint32(l0)+64)
bt= *_i32(a,uint32(l0)+56)
v=bq-br
w=bs-bt
goto e
I:ak=int32(*_u16(a,uint32(l0)+68))
d=ak
j=ak
goto k
N:bz=base.I32_div_s(x*ap+36,int32(72))
f=bz
goto O
P:bA=base.I32_div_s(aq*y+36,int32(72))
e=bA
goto Q
ae:av= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=av
bG=base.I64_div_u_s(T*base.I64_extend_i32_u(d)+aM,U)
aw=base.I32_wrap_i64(bG)
if e<k{goto af
}
ax=aw
ag:l=ax
g=av
goto aa
R:ar=y
goto S
T:if j==0{goto ah
}
k=0
aL=base.I64_extend_i32_s(e)
bB=base.B2i32(e<k)
if e<k{goto ai
}
T=aL
aj:U=base.I64_extend_i32_u(j)
aM=int64(uint64(U)>>1)
bE=base.I64_div_u_s(T<<16+aM,U)
as=base.I32_wrap_i64(bE)
if e<k{goto ak
}
at=as
al: *_i32(a,uint32(b)+20)=at
if x==0{goto ae
}
goto U
ah:S=133
goto g
ai:T=0-aL
goto aj
ak:at=k-as
goto al
V:S=133
goto g
W:aO=0-aN
goto X
Y:P=z-au
goto Z
af:ax=0-aw
goto ag
ab: *_i32(a,uint32(b)+20)=g
if d!=0{goto am
}
Q=2147483647
an:if l<0{goto ao
}
ay=Q
ap:az=ay
goto ac
am:aQ=base.I64_extend_i32_s(l)
if l<0{goto aq
}
aR=aQ
ar:aS=base.I64_extend_i32_u(d)
bH=base.I64_div_u_s(base.I64_extend_i32_u(j)*aR+int64(uint64(aS)>>1),aS)
Q=base.I32_wrap_i64(bH)
goto an
aq:aR=0-aQ
goto ar
ao:ay=0-Q
goto ap
ad:aA= *_i32(a,uint32(b)+20)
if g<aA{C=g
goto j
}
A=aA
goto l
}
func Fn30786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var j,k,l,d,n,o,p,q,e,r,f,s,c,t,g,h int32
var i,b,u int32
j=m.G0
k=m.G4
if j-k<65536{goto d
}
l=m.G0
m.G0=l-32
if l1|l2|l3<0{goto e
}
if l3!=0{goto f
}
d=0
g:if d==0{goto h
}
p=base.I32_div_u_s(int32(2147483647),l1)
if p<l3{goto i
}
if l2==0{goto j
}
s= *_i32(a,uint32(l0)+12)
c=m.T0[s].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1*l2,l1*l3,l4)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if c!=0{goto k
}
g=64
l: *_i32(a,uint32(l5))=g
if c!=0{goto m
}
h=l4
n:b=h
a:u=m.G0
m.G0=u+32
return b
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l5))=6
b=l4
goto a
c:i=0
*_i32(a,uint32(l5))=i
b=i
goto a
f:d=l1
goto g
h:if l4==0{goto c
}
n= *_i32(a,uint32(l0)+8)
m.T0[n].(func(*base.Module,int32,int32))(m,l0,l4)
a=m.M
o=m.ExcPending
if o==0{goto c
}
b:return 0
i: *_i32(a,uint32(l5))=10
b=l4
goto a
j:q= *_i32(a,uint32(l0)+4)
e=m.T0[q].(func(*base.Module,int32,int32)int32)(m,l0,l1*l3)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if e!=0{goto o
}
f=64
p: *_i32(a,uint32(l5))=f
b=e
goto a
o:f=0
goto p
k:g=0
goto l
m:h=c
goto n
}
func Fn30809(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,b,e,d,p,h,q,c,i,r,j,k,s,t int32
var u,f,v,w,g int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
b=o-48
m.G0=b
e= *_i32(a,uint32(l0))
d=Fn30847(m,e,l2,9155644)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{goto f
}
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+16)=4
h=Fn30747(m,l0,b+16,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h!=0{f=h
goto b
}
c= *_i32(a,uint32(b)+12)
if c==0{goto g
}
i=Fn30846(m,c,333319,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j= *_i32(a,uint32(c)+28)
k= *_i32(a,uint32(c)+24)
if k!=0{goto h
}
c:t= *_i32(a,uint32(j)+8)
m.T0[t].(func(*base.Module,int32,int32))(m,j,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if i!=0{f=i
goto b
}
*_i32(a,uint32(l3))=d
g=0
d:m.G0=b+48
return g
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:g=64
goto d
b:v= *_i32(a,uint32(e)+8)
m.T0[v].(func(*base.Module,int32,int32))(m,e,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=f
goto d
g:f=81
goto b
h:m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
goto c
}
func Fn30814(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,b,e,d,p,h,q,c,i,r,j,k,s,t int32
var u,f,v,w,g int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
b=o-48
m.G0=b
e= *_i32(a,uint32(l0))
d=Fn30847(m,e,l2,9582496)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{goto f
}
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+16)=4
h=Fn30747(m,l0,b+16,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h!=0{f=h
goto b
}
c= *_i32(a,uint32(b)+12)
if c==0{goto g
}
i=Fn30846(m,c,333319,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j= *_i32(a,uint32(c)+28)
k= *_i32(a,uint32(c)+24)
if k!=0{goto h
}
c:t= *_i32(a,uint32(j)+8)
m.T0[t].(func(*base.Module,int32,int32))(m,j,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if i!=0{f=i
goto b
}
*_i32(a,uint32(l3))=d
g=0
d:m.G0=b+48
return g
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:g=64
goto d
b:v= *_i32(a,uint32(e)+8)
m.T0[v].(func(*base.Module,int32,int32))(m,e,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=f
goto d
g:f=81
goto b
h:m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
goto c
}
func Fn30815(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,b,e,d,p,h,q,c,i,r,j,k,s,t int32
var u,f,v,w,g int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
b=o-48
m.G0=b
e= *_i32(a,uint32(l0))
d=Fn30847(m,e,l2,9437520)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{goto f
}
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+16)=4
h=Fn30747(m,l0,b+16,b+12)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h!=0{f=h
goto b
}
c= *_i32(a,uint32(b)+12)
if c==0{goto g
}
i=Fn30846(m,c,333319,l4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
j= *_i32(a,uint32(c)+28)
k= *_i32(a,uint32(c)+24)
if k!=0{goto h
}
c:t= *_i32(a,uint32(j)+8)
m.T0[t].(func(*base.Module,int32,int32))(m,j,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if i!=0{f=i
goto b
}
*_i32(a,uint32(l3))=d
g=0
d:m.G0=b+48
return g
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:g=64
goto d
b:v= *_i32(a,uint32(e)+8)
m.T0[v].(func(*base.Module,int32,int32))(m,e,d)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=f
goto d
g:f=81
goto b
h:m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
goto c
}
func Fn30960(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,j,k,l,c,n,o,d,p,q,e,r,s,t,f,u int32
var v,g,w,x int32
var h,i int64
b= *_i32(a,uint32(l0)+468)
if b!=0{goto b
}
c:e= *_i32(a,uint32(l0)+472)
if e!=0{goto d
}
e:return
b:j= *_i32(a,uint32(l0)+516)
if j!=0{goto f
}
g:l= *_i32(a,uint32(l1)+8)
c=l+l2<<3
n= *_i32(a,uint32(c))
h=base.I64_extend_i32_s(b)*base.I64_extend_i32_s(l3)
*_i32(a,uint32(c))=n+base.I32_wrap_i64(int64(uint64(h+h>>63+32768)>>16))
h:o= *_i32(a,uint32(l1)+16)
d=o+l2
p=int32(*_u8(a,uint32(d)))
q=p|8
*_u8(a,uint32(d))=uint8(q)
goto c
f:k=int32(*_u16(a,uint32(l0)+250))
if k!=0{goto h
}
goto g
d:r= *_i32(a,uint32(l0)+516)
if r==7{goto i
}
a:t= *_i32(a,uint32(l1)+8)
f=t+l2<<3
u= *_i32(a,uint32(f)+4)
i=base.I64_extend_i32_s(e)*base.I64_extend_i32_s(l3)
*_i32(a,uint32(f)+4)=u+base.I32_wrap_i64(int64(uint64(i+i>>63+32768)>>16))
j:v= *_i32(a,uint32(l1)+16)
g=v+l2
w=int32(*_u8(a,uint32(g)))
x=w|16
*_u8(a,uint32(g))=uint8(x)
goto e
i:s=int32(*_u16(a,uint32(l0)+250))
if s!=0{goto j
}
goto a
goto a
}
func Fn31123(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,n,b,i,o,p,j,c,h,q,k,g,r,l,s,t int32
var d,e int32
f=0
n=m.G0
b=n-16
m.G0=b
*_i32(a,uint32(b)+12)=f
i= *_i32(a,uint32(l3))
if i!=0{goto b
}
c:if l1==0{goto d
}
p=int32(*_u8(a,uint32(l0+l1-1)))
j=0
c=l1-base.B2i32(p==j)
if c==j{goto e
}
h=0
f:q=int32(*_i8(a,uint32(l0+h)))
if 32<=q{goto g
}
d=0
e=f
a: *_i32(a,uint32(l3))=d
m.G0=b+16
return e
b:Fn30730(m,l2,i)
a=m.M
o=m.ExcPending
if o==0{*_i32(a,uint32(l3))=0
goto c
}
h:return 0
d:d=0
e=f
goto a
e:d=0
e=f
goto a
i:g=Fn30775(m,l2,c+1,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto h
}
l= *_i32(a,uint32(b)+12)
if l!=0{d=g
e=l
goto a
}
if c!=0{goto j
}
k:s=0
*_u8(a,uint32(g+c))=uint8(s)
t= *_i32(a,uint32(b)+12)
d=g
e=t
goto a
g:k=h+1
if k!=c{h=k
goto f
}
goto i
j:base.MemoryCopy(m,g,l0,c)
goto k
}
func Fn31201(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,g,w,l,b,c,n,o,e,x,d,f,p,k,q int32
var r,h,y,s,t,z,u,v int32
_=x
i=0
j= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(l0)+16)
if g!=0{goto a
}
h=i
b:if uint32(g)<=uint32(h){u=0
v=i
goto c
}
y= *_i32(a,uint32(j+h<<3))
s=h
t=y
d:z=int32(*_u16(a,uint32(j+s<<3)+4))
u=t
v=(z+1)&65535
c: *_i32(a,uint32(l1))=u
return v
a:w= *_i32(a,uint32(l1))
l=1
b=w+l
c=int32(uint32(g)>>(uint(l)%32))
n=i
o=g
e:e= *_i32(a,uint32(j+c<<3))
if e==b{goto f
}
x=base.B2i32(uint32(b)<uint32(e))
if uint32(b)<uint32(e){goto g
}
d=c+1
h:if uint32(b)<uint32(e){goto i
}
f=o
j:p=int32(uint32(d+f)>>1)
k=b-e+c
if uint32(k)<uint32(d){goto k
}
q=k
l:if uint32(f)<=uint32(k){goto m
}
r=q
n:if uint32(d)<uint32(f){c=r
n=d
o=f
goto e
}
h=d
goto b
f:s=c
t=b
goto d
g:d=n
goto h
i:f=c
goto j
k:q=p
goto l
m:r=p
goto n
}
func Fn31308(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,e,t,i,u,v,j,w,x,k,f,g,l,n,y,b int32
var c,z,o,A,p,B,q,C,r,s,d int32
h=6
e= *_i32(a,uint32(l0)+924)
if e==0{d=h
}else{t=int32(*_u16(a,uint32(l0)+700))
if uint32(t)<=uint32(l1){d=h
}else{i=8
u=int32(*_u16(a,uint32(e)+2))
v= *_i32(a,uint32(e)+8)
j=v+l1<<1
w=int32(*_u8(a,uint32(j)))
x=int32(*_u8(a,uint32(j)+1))
k=w<<(uint(i)%32)|x
f=int32(*_u16(a,uint32(l0)+712))
if uint32(u)<uint32(k+f){d=i
}else{g=0
if f==g{d=g
}else{l= *_i32(a,uint32(l0)+724)
n=2
y= *_i32(a,uint32(e)+4)
b=l
c=y+k<<(uint(n)%32)
for{z=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b))=uint8(z)
o=1
A=int32(*_u8(a,uint32(c+o)))
*_u8(a,uint32(b+o))=uint8(A)
p=2
B=int32(*_u8(a,uint32(c+p)))
*_u8(a,uint32(b+p))=uint8(B)
q=3
C=int32(*_u8(a,uint32(c+q)))
*_u8(a,uint32(b+q))=uint8(C)
r=4
s=b+r
if uint32(s)<uint32(l+f<<(uint(n)%32)){b=s
c=c+r
continue
}
break
break
}
d=g
}
}
}
}
return d
}
func Fn31479(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,d,g,c,k,l,n,o,h,b,p,i,q,f int32
var e,r,s,t int64
j=m.G0
d=j-16
m.G0=d
g= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l1)+4)
k= *_i32(a,uint32(c))
l= *_i32(a,uint32(l0))
if k==l{goto b
}
c:h=0
*_i32(a,uint32(d)+12)=h
if g==h{goto d
}
b=Fn30775(m,g,40,d+12)
a=m.M
p=m.ExcPending
if p!=0{goto e
}
i= *_i32(a,uint32(d)+12)
if i!=0{f=i
goto a
}
e=0
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
*_i32(a,uint32(b)+32)=1
r= *_i64(a,uint32(c))
*_i64(a,uint32(b))=r
s= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+8)=s
q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+36)=q
*_i32(a,uint32(c)+8)=b
t= *_i64(a,uint32(l0))
*_i64(a,uint32(c))=t
f=0
a:m.G0=d+16
return f
b:n= *_i32(a,uint32(c)+4)
o= *_i32(a,uint32(l0)+4)
if n==o{f=0
goto a
}
goto c
d:f=6
goto a
e:return 0
}
func Fn31504(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,c,t,g,n,h,d,u,e,o,v,i,j,k,f,p int32
var l,b,w,q,r int32
s=m.G0
c=s-16
m.G0=c
t= *_i32(a,uint32(l0))
g=t+1
*_i32(a,uint32(c)+12)=g
if uint32(l1)<=uint32(g){b=g
goto a
}
f:n=c+12
h= *_i32(a,uint32(n))
if uint32(l1)<=uint32(h){k=h
goto c
}
d=h
g:u=int32(*_u8(a,uint32(d)))
switch u{case 0,9,10,12,13,32:i=d
goto b
default:k=d
case 37:goto h
}
c: *_i32(a,uint32(n))=k
f= *_i32(a,uint32(c)+12)
if uint32(l1)<=uint32(f){b=f
goto a
}
p=int32(*_u8(a,uint32(f)))
if uint32((p-48)&255)<=9{goto d
}
switch p-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto d
default:b=f
}
a:if uint32(b)<uint32(l1){goto i
}
e:q=b+1
r=0
j: *_i32(a,uint32(l0))=q
m.G0=c+16
return r
k:b=l
goto a
l:k=j
goto c
b:j=i+1
if uint32(j)<uint32(l1){d=j
goto g
}
goto l
h:e=d+1
o=37
m:switch o-10{case 0,3:goto n
default:}
if l1!=e{goto o
}
i=l1
goto b
n:i=e-1
goto b
o:v=int32(*_u8(a,uint32(e)))
e=e+1
o=v
goto m
d:l=f+1
*_i32(a,uint32(c)+12)=l
if uint32(l)<uint32(l1){goto f
}
goto k
i:w=int32(*_u8(a,uint32(b)))
if w!=62{q=b
r=3
goto j
}
goto e
goto e
}
func Fn31542(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var f,g,h,b,c,i,j,e,k,l,n int32
var o,p,q,r,d,s,t,u,v int64
*_i32(a,uint32(l0)+8)=l3
*_i32(a,uint32(l0)+4)=l1
f=256
*_u16(a,uint32(l0)+64)=uint16(f)
g= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l0))=g
if l3==0{}else{h= *_i32(a,uint32(l3)+156)
b= *_i32(a,uint32(h))
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+20)=b+56
*_i32(a,uint32(l0)+16)=b+20
c=0
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+48)=c
o= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+64)=o
i= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+88)=i
p= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+56)=p
q= *_i64(a,uint32(b)+36)
*_i64(a,uint32(b)+72)=q
r= *_i64(a,uint32(b)+44)
*_i64(a,uint32(b)+80)=r
*_i64(a,uint32(l0)+68)=0
if l2==0{}else{if l4==0{}else{j= *_i32(a,uint32(l2)+40)
e= *_i32(a,uint32(j))
if e==0{}else{k= *_i32(a,uint32(e))
*_i32(a,uint32(l0)+72)=k
l= *_i32(a,uint32(l3)+156)
n= *_i32(a,uint32(l)+36)
*_i32(a,uint32(l0)+68)=n
}
}
}
}
d=0
*_i64(a,uint32(l0)+40)=d
*_i64(a,uint32(l0)+32)=d
*_i64(a,uint32(l0)+24)=d
s= *(*int64)(unsafe.Add(a,_consts[205]))
*_i64(a,uint32(l0)+76)=s
t= *(*int64)(unsafe.Add(a,_consts[206]))
*_i64(a,uint32(l0)+84)=t
u= *(*int64)(unsafe.Add(a,_consts[207]))
*_i64(a,uint32(l0)+92)=u
v= *(*int64)(unsafe.Add(a,_consts[208]))
*_i64(a,uint32(l0)+100)=v
return
}
func Fn31729(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,s,b,t,d,j,k,l,e,f,u,n,o,g,p,v int32
var q,h,r,c int32
i=0
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l1))
if i<t{c=i
goto a
}
*_i32(a,uint32(b)+12)=0
d=int32(*_i8(a,uint32(l0)+107))
j=int32(*_i8(a,uint32(l0)+118))
if j!=0{goto c
}
d:if d<=0{goto b
}
e= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+12)=e
f=0
u=int32(*_u16(a,uint32(l0)+141))
n=f-int32(uint32(u)>>3)&15
o=e+n
*_i32(a,uint32(b+12))=o
if base.B2i32(n<f)^base.B2i32(o<e)==0{goto b
}
*_i32(a,uint32(l1))=1
c=f
a:m.G0=b+16
return c
b:v= *_i32(a,uint32(b)+12)
q=7
h=base.I32_rem_s(v,q)
if h<0{goto e
}
r=h
f:c=r
goto a
g:g= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(b)+12)=g
p=g+ -1
*_i32(a,uint32(b+12))=p
if 1^base.B2i32(p<g)==0{goto b
}
*_i32(a,uint32(l1))=1
c=0
goto a
c:k=0
if k<d{goto h
}
l=k
i:if l<j{goto g
}
goto d
h:l=d
goto i
e:r=h+q
goto f
}
func Fn32081(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,c,b,e,o,p,f,g,h,i,q,r,s,d,t,j int32
var k,u,v,l,w,x int32
n= *_i32(a,uint32(l1))
if 0<n{goto a
}
c= *_i32(a,uint32(l0)+124)
b= *_i32(a,uint32(l0)+128)
if b!=0{goto b
}
if c<=0{goto b
}
e=c-1
*_i32(a,uint32(l0)+124)=e
h=e
i=1
c: *_i32(a,uint32(l0)+128)=i
d=h
d:t= *_i32(a,uint32(l0)+4)
j=int32(*_u8(a,uint32(l0)))
if j!=0{goto e
}
k=l0+4
f:u=0
*_u16(a,uint32(d<<1+k))=uint16(u)
v= *_i32(a,uint32(l0)+84)
if j!=0{goto g
}
l=l0+84
h:w=0
*_u8(a,uint32(l+d))=uint8(w)
x= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=x-1
a:return
i:q=Fn32076(m,l0,b,1,l1)
a=m.M
r=m.ExcPending
if r!=0{goto j
}
s= *_i32(a,uint32(l1))
if 0<s{goto a
}
d=q
goto d
b:o= *_i32(a,uint32(l0)+8)
p=int32(*_u8(a,uint32(l0)))
if p!=0{goto k
}
f=40
l:g=c+b
if f-g<=0{goto i
}
h=g
i=b+1
goto c
k:f=o
goto l
j:return
e:k=t
goto f
g:l=v
goto h
}
func Fn32195(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{a:=m.M
var d,p,c int64
var q,r,s,b,t,g,e,h,i,j,k,l,n,o,f,u int32
var v,w,x,y,z,A,B int32
d=0
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
t= *_i32(a,uint32(l4))
if 0<t{c=d
goto a
}
if 12<=l2{goto e
}
if 0<=l2{f=l2
goto b
}
i= -1
j=l2^i
k=12
l=base.I32_div_u_s(j,k)
n=l^i
o=l1+n
*_i32(a,uint32(b+k))=o
if base.B2i32(n<0)^base.B2i32(o<l1)!=0{goto f
}
f=l*12-j+11
b:u= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+232)
p=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int64)(m,l0,u,f,l4)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+236)
A=m.T0[z].(func(*base.Module,int32)int32)(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
c=p+base.I64_extend_i32_s(A)-1
a:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
e:g=12
e=base.I32_div_u_s(l2,g)
h=l1+e
*_i32(a,uint32(b+g))=h
if base.B2i32(e<0)^base.B2i32(h<l1)==0{f=l2-e*12
goto b
}
*_i32(a,uint32(l4))=1
c=d
goto a
f: *_i32(a,uint32(l4))=1
c=d
goto a
c:return 0
}
func Fn32317(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,b,i,z,A,j,k,c,B,C,l,n,d,D int32
var e,E,F,G,f,H,I,J,K,L,N,o,p,q,r,O int32
var P,s,t,u,v,Q,g,R,S,T,h,U,V,W,X int32
w=m.G0
x=m.G4
if w-x<65536{goto i
}
y=m.G0
m.G0=y-32
b=l0+76
i=9844351
z=int32(*_u8(a,uint32(l1)+4))
switch z{case 0:c=i
goto b
case 1:goto j
case 2:goto k
default:}
l:base.Wasm_trap_unreachable()
for{}
i:base.Wasm_trap_unreachable()
for{}
m:X=m.G0
m.G0=X+32
return
n:if base.B2i32(D==0)==0{goto o
}
p:goto m
c:D=Fn37990(m,c,d)
a=m.M
goto n
q:d=l0+95
goto c
b:B=int32(*_u8(a,uint32(b)+4))
switch B{case 0:d=i
goto c
case 1:goto q
case 2:goto r
default:goto l
}
j:c=l1+19
goto b
k:A= *_i32(a,uint32(l1)+28)
j= *_i32(a,uint32(A)+4)
if j!=0{goto s
}
k=9844351
t:c=k
goto b
s:k=j
goto t
r:C= *_i32(a,uint32(b)+28)
l= *_i32(a,uint32(C)+4)
if l!=0{goto u
}
n=9844351
v:d=n
goto c
u:n=l
goto v
o:e= *_i32(a,uint32(l0)+236)
if e!=0{goto w
}
x: *_i32(a,uint32(l0)+236)=0
f= *_i32(a,uint32(l0)+240)
if f!=0{goto y
}
z: *_i32(a,uint32(l0)+240)=0
Fn34404(m,b,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(b)+4))
switch L{case 0:q=9844351
goto d
case 1:goto A
case 2:goto B
default:}
base.Wasm_trap_unreachable()
for{}
w:E= *_i32(a,uint32(e))
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32))(m,e)
a=m.M
G=m.ExcPending
if G==0{goto x
}
a:return
y:H= *_i32(a,uint32(f))
I= *_i32(a,uint32(H)+4)
m.T0[I].(func(*base.Module,int32))(m,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto z
e:O=int32(*_u8(a,uint32(b)+4))
switch O{case 0:u=9844351
goto f
case 1:goto C
case 2:goto D
default:}
base.Wasm_trap_unreachable()
for{}
d:r=q
goto e
A:q=l0+95
goto d
B:N= *_i32(a,uint32(b)+28)
o= *_i32(a,uint32(N)+4)
if o!=0{goto E
}
p=9844351
F:r=p
goto e
E:p=o
goto F
g:Fn32067(m,l0,r,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g= *_i32(a,uint32(l0)+260)
if g!=0{goto G
}
H: *_i32(a,uint32(l0)+260)=0
h= *_i32(a,uint32(l0)+276)
if h!=0{goto I
}
h: *_i32(a,uint32(l0)+276)=0
goto p
f:v=u
goto g
C:u=l0+95
goto f
D:P= *_i32(a,uint32(b)+28)
s= *_i32(a,uint32(P)+4)
if s!=0{goto J
}
t=9844351
K:v=t
goto g
J:t=s
goto K
G:R= *_i32(a,uint32(g))
S= *_i32(a,uint32(R)+4)
m.T0[S].(func(*base.Module,int32))(m,g)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto H
I:U= *_i32(a,uint32(h))
V= *_i32(a,uint32(U)+4)
m.T0[V].(func(*base.Module,int32))(m,h)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto h
goto h
}
func Fn32747(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,b,o,p,e,f,g,h,d,q,i,r,j,k,s,t int32
var u,v,w,x,y,l,c,z int32
n=m.G0
b=n-16
m.G0=b
if uint32(l2)<5{goto f
}
base.Wasm_trap_unreachable()
for{}
f:o=int32(*_u8(a,uint32(l0)+4))
switch o{case 0:g=9844351
goto c
case 1:goto g
case 2:goto h
default:}
base.Wasm_trap_unreachable()
for{}
d:d=Fn35658(m,0,h,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
i=25861920
r= *_i32(a,uint32(l3))
if 0<r{c=i
goto b
}
j= *_i32(a,uint32(l2<<2)+uint32(_consts[209]))
*_i32(a,uint32(b)+12)=0
k=Fn32748(m,d,l1,j,l3,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l3))
if 0<t{c=i
goto b
}
u= *_i32(a,uint32(b)+12)
if u<=0{goto i
}
v=Fn37990(m,8708750,l1)
a=m.M
if v==0{c=k
goto b
}
*_i32(a,uint32(b)+12)=0
w=Fn32748(m,d,8708750,j,l3,b+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l3))
if 0<y{goto j
}
l=w
k:c=l
b:if d!=0{goto l
}
e:m.G0=b+16
return c
c:h=g
goto d
g:g=l0+19
goto c
h:p= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(p)+4)
if e!=0{goto m
}
f=9844351
n:h=f
goto d
m:f=e
goto n
a:return 0
i:c=k
goto b
j:l=25861920
goto k
l:Fn35641(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto e
goto e
}
func Fn32828(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,t,c,u,v,b,w,g,x,d,j,k,y,l,z,n int32
var A,o,h,B,i,p,C,q,D,E,r,F,e,G,H,s int32
_=G
f=0
t=m.G0
c=t-80
m.G0=c
if l0==f{goto b
}
v= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(c)+76)=v
b=c+12
w=8
*_u16(a,uint32(b)+4)=uint16(w)
*_i32(a,uint32(b))=26254004
g= *_i32(a,uint32(c+76))
if g==0{goto c
}
d=Fn35766(m,g)
a=m.M
j=int32(*_u16(a,uint32(b)+4))
if d<=1023{goto d
}
*_i32(a,uint32(b)+8)=d
k=j| -32
e: *_i32(a,uint32(b)+16)=g
*_u16(a,uint32(b)+4)=uint16(k)
*_i32(a,uint32(b)+12)=d+1
f:y= *_i32(a,uint32(c)+76)
*_i32(a,uint32(c)+8)=y
l=int32(*_u16(a,uint32(b)+4))
if l&1!=0{goto g
}
n=int32(*_u16(a,uint32(l1)+4))
if n&1!=0{e=f
goto a
}
A= *_i32(a,uint32(b)+8)
o=base.I32_extend16_s(l)
if o<0{goto h
}
h=o>>5
i:B= *_i32(a,uint32(l1)+8)
i=base.I32_extend16_s(n)
if i<0{goto j
}
p=i>>5
k:if h!=p{e=f
goto a
}
C= *_i32(a,uint32(l1)+16)
if i&2!=0{goto l
}
q=C
m:D= *_i32(a,uint32(b)+16)
E=int32(*_u16(a,uint32(b)+4))
if E&2!=0{goto n
}
r=D
o:F=Fn37983(m,r,q,h<<1)
a=m.M
e=base.B2i32(base.B2i32(F==0)!=0)
a:G=Fn35521(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto p
}
s=e
q:m.G0=c+80
return s&1
b:u=int32(*_u16(a,uint32(l1)+4))
s=u
goto q
c:x=2
*_u16(a,uint32(b)+4)=uint16(x)
goto f
d:k=j&31|d<<5
goto e
g:z=int32(*_u16(a,uint32(l1)+4))
e=z
goto a
h:h=A
goto i
j:p=B
goto k
l:q=l1+6
goto m
n:r=c+18
goto o
p:return 0
}
func Fn33125(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,c,d,l,e,n,o,p,q,r,f,s,t,g int32
var u,h,b,v int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
c=0
*_i32(a,uint32(l0)+12)=c
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=25874344
d= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=d
if c<d{goto a
}
l= *_i32(a,uint32(l1)+4)
if l!=0{goto e
}
f:r= *_i32(a,uint32(l1)+8)
if r==0{goto a
}
f=Fn34278(m,16)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if f==0{goto g
}
t= *_i32(a,uint32(l1)+8)
g=Fn33125(m,f,t)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(l0)+8)=g
h= *_i32(a,uint32(g)+12)
if h<=0{goto a
}
b=h
c: *_i32(a,uint32(l0)+12)=b
a:v=m.G0
m.G0=v+32
return l0
d:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(l0)+4)=0
b=7
goto c
e:e=Fn34278(m,36)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if e==0{goto h
}
o= *_i32(a,uint32(l1)+4)
p=Fn33122(m,e,o)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(l0)+4)=p
goto f
}
b:return 0
g: *_i32(a,uint32(l0)+8)=0
b=7
goto c
}
func Fn33293(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32){a:=m.M
var j,k,l,b,n,f,o,p,q,r,e,s,t,u,v,w int32
var x,y,z,A,B,C,g,h,D,i,E int32
var c int64
var F,d float64
_=A
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
b=l+ -64
m.G0=b
n= *_i32(a,uint32(l3)+8)
f=int32(*_i16(a,uint32(l3)+4))
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+136)
q=m.T0[p].(func(*base.Module,int32)int32)(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==7{d=l1
goto b
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(l1)&9223372036854775807){d=l1
goto b
}
if base.F64_eq(base.F64_abs(l1),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{d=l1
goto b
}
c=0
*_i64(a,uint32(b)+8)=c
e=0
*_u8(a,uint32(b)+4)=uint8(e)
*_u16(a,uint32(b)+16)=uint16(e)
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+48)=c
*_u16(a,uint32(b)+56)=uint16(e)
*_i32(a,uint32(b))=25855028
Fn32429(m,b,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0)+88)
u= *_i32(a,uint32(l0))
v= *_i32(a,uint32(u)+136)
w=m.T0[v].(func(*base.Module,int32)int32)(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn32412(m,b,0-t,w,l4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
F=Fn32416(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn32393(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=F
b:C= *_i32(a,uint32(l3)+8)
g=int32(*_i16(a,uint32(l3)+4))
if g<0{goto d
}
h=g>>5
e:Fn32969(m,l2,d,l3,h,0,l4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f<0{goto f
}
i=f>>5
g:Fn33291(m,l0,i,l3,l4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:h=C
goto e
f:i=n
goto g
}
func Fn33424(m*base.Module,l0 int32)int32{a:=m.M
var c,e,b,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u int32
var v,d int64
c=Fn34278(m,136)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c!=0{goto b
}
c:return c
a:return 0
b:b=Fn32918(m,c,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b))=25881952
if l0!=b{goto d
}
e:goto c
d:Fn33565(m,b,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=int32(*_u16(a,uint32(l0)+84))
*_u16(a,uint32(b)+84)=uint16(h)
v= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(b)+72)=v
i=int32(*_u16(a,uint32(l0)+69))
*_u16(a,uint32(b)+69)=uint16(i)
j= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(b)+96)=j
k=int32(*_u8(a,uint32(l0)+68))
*_u8(a,uint32(b)+68)=uint8(k)
l= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(b)+104)=l
n=int32(*_u8(a,uint32(l0)+86))
*_u8(a,uint32(b)+86)=uint8(n)
o= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(b)+88)=o
p= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(b)+80)=p
q= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b)+108)=q
r= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(b)+92)=r
s= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(b)+112)=s
t=int32(*_u8(a,uint32(l0)+100))
d=0
*_i64(a,uint32(b)+120)=d
u=0
*_u8(a,uint32(b)+116)=uint8(u)
*_u8(a,uint32(b)+100)=uint8(t)
*_i64(a,uint32(b)+128)=d
goto e
}
func Fn33447(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var k,c,d,e,f,l,n,g,o,p,h,q,b,r,i,s int32
var t,u,v,j,w,x,y,z,A,B,C,D,E,F int32
_,_,_,_=x,z,C,E
k=m.G0
c=k-144
m.G0=c
d=l0+l1<<6
e=int32(*_u16(a,uint32(d)+4))
if e&1!=0{goto c
}
f=e&30
d: *_u16(a,uint32(d)+4)=uint16(f)
l= *_i32(a,uint32(l4))
if l<=0{goto e
}
f:m.G0=c+144
return
c:f=2
goto d
e:n= *_i32(a,uint32(l3))
g=Fn35512(m,c+80,n,-1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l2)+116)
h=Fn35250(m,p,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if h!=0{goto g
}
*_i32(a,uint32(l4))=2
b:E=Fn35521(m,g)
a=m.M
F=m.ExcPending
if F==0{goto f
}
a:return
g: *_i32(a,uint32(c)+12)=25883320
b=c+16
r=8
*_u16(a,uint32(b)+4)=uint16(r)
*_i32(a,uint32(b))=26254004
i= *_i32(a,uint32(c+12))
if i==0{goto h
}
t=136
*_i32(a,uint32(b)+16)=i
*_u16(a,uint32(b)+4)=uint16(t)
*_i32(a,uint32(b)+12)=4
i:u= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=u
v= *_i32(a,uint32(h))
j=Fn35250(m,v,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if j!=0{goto j
}
Fn35503(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn35521(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
h:s=2
*_u16(a,uint32(b)+4)=uint16(s)
goto i
j:x=Fn35528(m,d,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn35521(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
goto b
}
func Fn33491(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,j,k,l,n,o,d,p,q,r,s,t,u int32
var v,w,x,y,c,z,A,B,C,e,f,D int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
b=Fn32781(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l1))
if k<=0{goto c
}
e=0
d:f=e
e:D=m.G0
m.G0=D+32
return f
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:l= *_i32(a,uint32(b))
n= *_i32(a,uint32(l)+104)
m.T0[n].(func(*base.Module,int32,int32))(m,b,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=Fn15043(m,b,25862280,25838992,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d!=0{goto f
}
g:t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t)+92)
m.T0[u].(func(*base.Module,int32,int32))(m,b,1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+120)
m.T0[x].(func(*base.Module,int32,int32))(m,b,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=Fn34278(m,20)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if c!=0{goto h
}
A= *_i32(a,uint32(b))
B= *_i32(a,uint32(A)+4)
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1))=7
e=0
goto d
f:q= *_i32(a,uint32(d))
r= *_i32(a,uint32(q)+264)
m.T0[r].(func(*base.Module,int32,int32))(m,d,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto g
h: *_i32(a,uint32(c)+12)=0
*_i64(a,uint32(c)+4)=0
*_i32(a,uint32(c)+16)=b
*_i32(a,uint32(c))=25862108
f=c
goto e
}
func Fn33561(m*base.Module)int32{a:=m.M
var j,b,k,l,n,o,g,c,p,e,q,r,s,t,u,v int32
var w,x,y,h,d,i,f,z,A,B,C,D,E,F,G,H int32
var I,J int32
_,_,_,_=u,w,D,F
j=m.G0
b=j-80
m.G0=b
k= *(*int32)(unsafe.Add(a,_consts[210]))
if k==2{goto b
}
l=Fn35370(m,28248800)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
Fn33793(m,20,21749)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+12)=25885340
g=0
c=b+16
p=8
*_u16(a,uint32(c)+4)=uint16(p)
*_i32(a,uint32(c))=26254004
e= *_i32(a,uint32(b+12))
if e==g{goto e
}
r=int32(*_u16(a,uint32(e+6)))
if r!=0{goto f
}
t=104
*_i32(a,uint32(c)+16)=e
*_u16(a,uint32(c)+4)=uint16(t)
*_i32(a,uint32(c)+12)=4
c:u=Fn33420(m,28248636,g,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn35521(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b)+8)=25885264
h=0
d=b+16
i=8
*_u16(a,uint32(d)+4)=uint16(i)
*_i32(a,uint32(d))=26254004
f= *_i32(a,uint32(b+i))
if f==h{goto g
}
A=int32(*_u16(a,uint32(f+22)))
if A!=0{goto h
}
C=360
*_i32(a,uint32(d)+16)=f
*_u16(a,uint32(d)+4)=uint16(C)
*_i32(a,uint32(d)+12)=12
d:D=Fn33420(m,28248500,h,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn35521(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=H
I=1
*(*uint8)(unsafe.Add(a,_consts[211]))=uint8(I)
Fn35371(m,28248800)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b+80
return 28248500
a:return 0
e:q=2
*_u16(a,uint32(c)+4)=uint16(q)
goto c
f:s=1
*_u16(a,uint32(c)+4)=uint16(s)
*_i64(a,uint32(c)+12)=0
goto c
g:z=2
*_u16(a,uint32(d)+4)=uint16(z)
goto d
h:B=1
*_u16(a,uint32(d)+4)=uint16(B)
*_i64(a,uint32(d)+12)=0
goto d
}
func Fn33563(m*base.Module)int32{a:=m.M
var j,b,k,l,n,o,g,c,p,e,q,r,s,t,u,v int32
var w,x,y,h,d,i,f,z,A,B,C,D,E,F,G,H int32
var I,J int32
_,_,_,_=u,w,D,F
j=m.G0
b=j-80
m.G0=b
k= *(*int32)(unsafe.Add(a,_consts[210]))
if k==2{goto b
}
l=Fn35370(m,28248800)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{goto b
}
Fn33793(m,20,21749)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+12)=25885340
g=0
c=b+16
p=8
*_u16(a,uint32(c)+4)=uint16(p)
*_i32(a,uint32(c))=26254004
e= *_i32(a,uint32(b+12))
if e==g{goto e
}
r=int32(*_u16(a,uint32(e+6)))
if r!=0{goto f
}
t=104
*_i32(a,uint32(c)+16)=e
*_u16(a,uint32(c)+4)=uint16(t)
*_i32(a,uint32(c)+12)=4
c:u=Fn33420(m,28248636,g,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn35521(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b)+8)=25885264
h=0
d=b+16
i=8
*_u16(a,uint32(d)+4)=uint16(i)
*_i32(a,uint32(d))=26254004
f= *_i32(a,uint32(b+i))
if f==h{goto g
}
A=int32(*_u16(a,uint32(f+22)))
if A!=0{goto h
}
C=360
*_i32(a,uint32(d)+16)=f
*_u16(a,uint32(d)+4)=uint16(C)
*_i32(a,uint32(d)+12)=12
d:D=Fn33420(m,28248500,h,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn35521(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=H
I=1
*(*uint8)(unsafe.Add(a,_consts[211]))=uint8(I)
Fn35371(m,28248800)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b+80
return 28248636
a:return 0
e:q=2
*_u16(a,uint32(c)+4)=uint16(q)
goto c
f:s=1
*_u16(a,uint32(c)+4)=uint16(s)
*_i64(a,uint32(c)+12)=0
goto c
g:z=2
*_u16(a,uint32(d)+4)=uint16(z)
goto d
h:B=1
*_u16(a,uint32(d)+4)=uint16(B)
*_i64(a,uint32(d)+12)=0
goto d
}
func Fn33573(m*base.Module,l0 int32)int32{a:=m.M
var q,r,s,b,f,g,h,t,u,i,j,k,c,d,v,l int32
var w,n,x,o,y,z,A,B,C,e,D,E,F,G,p int32
_=D
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
b=s-192
m.G0=b
f=b+80
g=0
h=96
base.MemoryFill(m,f,g,h)
*_i32(a,uint32(b)+76)=g
t=Fn34420(m,l0,8926112,f,h,b+76)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i= *_i32(a,uint32(b)+76)
if i!= -124{goto d
}
j=0
e:k=0
if i<=k{goto f
}
c=k
g:if 0<c{goto h
}
F=Fn33572(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
p=F
i:m.G0=b+192
return p
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:j=t
goto e
f:c=j
goto g
h:d=Fn35512(m,b+12,b+80,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+188)=0
l=Fn33568(m,d,b+188)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if l!=0{e=l
goto b
}
n=Fn33569(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if n!=0{e=n
goto b
}
o=Fn33561(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(o))
A= *_i32(a,uint32(z)+48)
B=m.T0[A].(func(*base.Module,int32)int32)(m,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=B
b:D=Fn35521(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p=e
goto i
}
func Fn33580(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,i,j,k,c,l,n,o,b,p,q,d int32
e= *_i32(a,uint32(l0))
if 0<e{goto b
}
f= *(*int32)(unsafe.Add(a,_consts[212]))
if f==2{goto c
}
g=Fn35370(m,28248876)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto c
}
Fn33581(m,0,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[213]))=j
Fn35371(m,28248876)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d:l= *_i32(a,uint32(l0))
if 0<l{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[214]))
o= *(*int32)(unsafe.Add(a,_consts[215]))
b=Fn34278(m,124)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b!=0{goto e
}
*_i32(a,uint32(l0))=7
b:return 0
c:c= *(*int32)(unsafe.Add(a,_consts[213]))
if c<=0{goto d
}
*_i32(a,uint32(l0))=c
return 0
a:return 0
e: *_i32(a,uint32(b)+104)=32
q=2
*_u16(a,uint32(b)+8)=uint16(q)
*_i32(a,uint32(b)+100)=b+68
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=26274720
d=0
*_i32(a,uint32(b)+120)=d
*_i32(a,uint32(b))=25885296
*_i32(a,uint32(b)+116)=n
*_i32(a,uint32(b)+112)=d
*_i32(a,uint32(b)+108)=o
return b
}
func Fn33596(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,s,b,t,j,u,k,c,e,v,w,x,y,l,z,f int32
var g,h,i,n,o,p,q,A,r int32
d=0
s= *_i32(a,uint32(l1))
if s<=d{goto d
}
r=d
e:return r
d:b=Fn34278(m,16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b==0{goto f
}
*_i64(a,uint32(b)+4)=0
j=0
*_u8(a,uint32(b)+12)=uint8(j)
*_i32(a,uint32(b))=25885436
u= *_i32(a,uint32(l0)+8)
k=int32(*_i16(a,uint32(l0)+4))
if k<j{goto g
}
c=k>>5
h:e=Fn34278(m,c<<1+2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+4)=e
if e==0{goto i
}
l=int32(*_u16(a,uint32(l0)+4))
if l&17!=0{f=d
goto b
}
if l&2!=0{goto j
}
z= *_i32(a,uint32(l0)+16)
f=z
b:if c<=0{goto c
}
g=e
h=f
i=c
k:n=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(g))=uint16(n)
if n==0{goto c
}
o=2
p=1
if uint32(p)<uint32(i){g=g+o
h=h+o
i=i-p
goto k
}
c:q=0
*_i32(a,uint32(b)+8)=q
A= *_i32(a,uint32(b)+4)
*_u16(a,uint32(A+c<<1))=uint16(q)
r=b
goto e
a:return 0
f: *_i32(a,uint32(l1))=7
return 0
g:c=u
goto h
i: *_i32(a,uint32(l1))=7
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(w)+4)
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
j:f=l0+6
goto b
}
func Fn34039(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,e,b,f,p,g,q,r,h,s,t,u,i,v int32
var j,k,c,w,x,d,y int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
e= *_i32(a,uint32(l2))
b=0
f=e
f:p= *_i32(a,uint32(l0)+16)
if uint32(p)<=uint32(b){c=b
goto a
}
g= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(g))
r= *_i32(a,uint32(q)+16)
h=m.T0[r].(func(*base.Module,int32)int32)(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
t= *_i32(a,uint32(h))
u= *_i32(a,uint32(t)+8)
i=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,h,l1,l2,l3,l4)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
if i==2{goto g
}
if l4==0{c=b
goto a
}
if i!=1{c=b
goto a
}
d=1
b:y=m.G0
m.G0=y+32
return d
e:base.Wasm_trap_unreachable()
for{}
a:if l4==0{goto d
}
w= *_i32(a,uint32(l2))
if w!=l3{goto d
}
d=1
goto b
c:return 0
g:j=b+1
k= *_i32(a,uint32(l2))
if base.B2i32(f==k)==0{b=j
f=k
goto f
}
c=j
goto a
d:x= *_i32(a,uint32(l0)+12)
if!(uint32(x)<=uint32(c)){*_i32(a,uint32(l2))=e
d=0
goto b
}
d=2
goto b
}
func Fn34040(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,o,e,b,f,p,g,q,r,h,s,t,u,i,v int32
var j,k,c,w,x,d,y int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
e= *_i32(a,uint32(l2))
b=0
f=e
f:p= *_i32(a,uint32(l0)+12)
if uint32(p)<=uint32(b){c=b
goto a
}
g= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(g))
r= *_i32(a,uint32(q)+16)
h=m.T0[r].(func(*base.Module,int32)int32)(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
t= *_i32(a,uint32(h))
u= *_i32(a,uint32(t)+8)
i=m.T0[u].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,h,l1,l2,l3,l4)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
if i==2{goto g
}
if l4==0{c=b
goto a
}
if i!=1{c=b
goto a
}
d=1
b:y=m.G0
m.G0=y+32
return d
e:base.Wasm_trap_unreachable()
for{}
a:if l4==0{goto d
}
w= *_i32(a,uint32(l2))
if w!=l3{goto d
}
d=1
goto b
c:return 0
g:j=b+1
k= *_i32(a,uint32(l2))
if base.B2i32(f==k)==0{b=j
f=k
goto f
}
c=j
goto a
d:x= *_i32(a,uint32(l0)+8)
if!(uint32(x)<=uint32(c)){*_i32(a,uint32(l2))=e
d=0
goto b
}
d=2
goto b
}
func Fn34661(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,p,w,x,y,z,A,c,q,B,C,D,E,F,G,H int32
var I,d,e,f,g,h,J,i,j,k,r,s,t,l,u,n int32
var o,b int32
v= *_i32(a,uint32(l0))
p=4
w= *_i32(a,uint32(v-p))
x= *_i32(a,uint32(w)+4)
y= *_i32(a,uint32(l1))
z= *_i32(a,uint32(y-p))
A= *_i32(a,uint32(z)+4)
if x!=A{goto a
}
c=1
if l0==l1{b=c
goto b
}
q=112
B=Fn35798(m,l0+q,l1+q)
a=m.M
C=m.ExcPending
if C!=0{goto e
}
if B==0{goto a
}
D= *_i32(a,uint32(l0)+232)
E= *_i32(a,uint32(l1)+232)
if D!=E{goto a
}
F= *_i32(a,uint32(l0)+236)
G= *_i32(a,uint32(l1)+236)
if F!=G{goto a
}
H=int32(*_u8(a,uint32(l0)+288))
I=int32(*_u8(a,uint32(l1)+288))
if H!=I{goto a
}
d= *_i32(a,uint32(l1)+224)
e= *_i32(a,uint32(l0)+224)
if d==e{b=c
goto b
}
if d==0{goto a
}
if e==0{goto a
}
f= *_i32(a,uint32(d))
g= *_i32(a,uint32(e))
if f==g{o=1
goto c
}
h= *_i32(a,uint32(f)+8)
J= *_i32(a,uint32(g)+8)
if h!=J{o=0
goto c
}
i=0
if h==i{n=i
goto d
}
j=f
k=g
r=h
f:s=int32(*_u8(a,uint32(j)))
t=int32(*_u8(a,uint32(k)))
if s==t{goto g
}
n=s-t
d:o=base.B2i32(n==0)
c:if o!=0{b=c
goto b
}
a:b=0
b:return b
e:return 0
g:l=1
u=r-l
if u!=0{j=j+l
k=k+l
r=u
goto f
}
n=i
goto d
}
func Fn34673(m*base.Module,l0 int32)int32{a:=m.M
var h,n,c,b,i,o,d,p,q,r,s,e,j,f,k,g int32
var t,u,v,l int32
h=0
n=m.G0
c=n-16
m.G0=c
*_i32(a,uint32(c)+12)=h
b= *_i32(a,uint32(l0)+240)
i=c+12
o= *_i32(a,uint32(i))
if o<=h{goto a
}
b:u=int32(*_u8(a,uint32(l0)+288))
if u==0{goto c
}
l= -1
d:m.G0=c+16
return l
a:d= *_i32(a,uint32(b)+20)
p= *_i32(a,uint32(b)+8)
if d==p{goto e
}
e=(d-1)&127
*_i32(a,uint32(b)+20)=e
j= *_i32(a,uint32(b+e<<2+24))
*_i32(a,uint32(b)+16)=j
f=e
k=j
f:g= *_i32(a,uint32(b)+4)
*_u8(a,uint32(g)+288)=uint8(base.B2i32(f==d))
*_i32(a,uint32(g)+232)=k
t=int32(*_u16(a,uint32(b+f<<1+536)))
*_i32(a,uint32(g)+236)=t
goto b
e:Fn34696(m,b,i)
a=m.M
q=m.ExcPending
if q==0{r= *_i32(a,uint32(b)+16)
s= *_i32(a,uint32(b)+20)
f=s
k=r
goto f
}
return 0
c:v= *_i32(a,uint32(l0)+232)
l=v
goto d
}
func Fn34774(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,ab,b,x,d,y,g,z,k,l,A,B,C,ac,c,D int32
var E,F,G,n,ad,o,p,h,H,I,J,e,ae,q,i,r int32
var K,L,f,j,s,af,ag,N,ah,O,P,ai,Q,t,u,R int32
var S,aj,T,ak,al,am,v,U,V,an,W,ao,X,ap,Y,Z int32
var aq,ar,as,at int32
var aa,au int64
_,_=aq,as
w=0
ab=m.G0
b=ab-224
m.G0=b
x= *_i32(a,uint32(l0)+68)
if x!= -1{goto d
}
e:m.G0=b+224
return l1
d:d=b+80
y=64
g=x
z=0
k=d
f:l=10
A=base.I32_div_u_s(g,l)
B=g-A*l
if B<l{goto g
}
C=55
h:ac=C+B
*_u16(a,uint32(k))=uint16(ac)
c=z+1
D=k+2
if uint32(g)<10{goto i
}
if c<y{g=A
z=c
k=D
goto f
}
i:if 0<=c{e=c
goto b
}
E=0-c
if E&7!=0{goto j
}
p=c
k:if uint32(E-1)<7{e=0
goto b
}
h=d+p<<1
H=p
l:aa=13511005043687472
*_i64(a,uint32(h))=aa
I=8
*_i64(a,uint32(h+I))=aa
J=H+I
if J!=0{h=h+16
H=J
goto l
}
e=0
b:if e<y{goto m
}
n:if uint32(e)<2{goto c
}
q=d+e<<1
i=0
if i<=c{goto o
}
r=i
p:K=1
L=int32(uint32(r)>>(uint(K)%32))
if L!=K{goto q
}
u=i
r:R=1
S=q+(u^-1)<<(uint(R)%32)
aj=int32(*_u16(a,uint32(S)))
T=d+u<<(uint(R)%32)
ak=int32(*_u16(a,uint32(T)))
*_u16(a,uint32(S))=uint16(ak)
*_u16(a,uint32(T))=uint16(aj)
c:al=2
*_u16(a,uint32(b)+20)=uint16(al)
*_i32(a,uint32(b)+16)=26254004
am=int32(*_u16(a,uint32(b)+80))
if am!=0{goto s
}
W=w
t: *_i32(a,uint32(b)+220)=W
*_i32(a,uint32(b)+216)=b+80
au= *_i64(a,uint32(b)+216)
*_i64(a,uint32(b)+8)=au
Fn35561(m,b+16,b+8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
X=0
ap= *_i32(a,uint32(b)+24)
Y=int32(*_i16(a,uint32(b)+20))
if Y<X{goto u
}
Z=Y>>5
v:aq=Fn35560(m,l1,b+16,X,Z)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn35521(m,b+16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto e
g:C=48
goto h
j:F=0
G=F
n=D
w:ad=48
*_u16(a,uint32(n))=uint16(ad)
o=G-1
if F-(c-1^-1)&7!=o{G=o
n=n+2
goto w
}
p=c-o
goto k
m:ae=0
*_u16(a,uint32(d+e<<1))=uint16(ae)
goto n
o:r=c
goto p
q:f=d
j=q-2
s=i
x:af=int32(*_u16(a,uint32(j)))
ag=int32(*_u16(a,uint32(f)))
*_u16(a,uint32(j))=uint16(ag)
*_u16(a,uint32(f))=uint16(af)
N=q+(s^2147483646)<<1
ah=int32(*_u16(a,uint32(N)))
O=2
P=f+O
ai=int32(*_u16(a,uint32(P)))
*_u16(a,uint32(N))=uint16(ai)
*_u16(a,uint32(P))=uint16(ah)
Q=4
t=s+O
if L&2147483646!=t{f=f+Q
j=j-Q
s=t
goto x
}
if r&2==0{goto c
}
u=t
goto r
s:v=b+80|2
U=w
y:V=U+1
an=int32(*_u16(a,uint32(v)))
if an!=0{v=v+2
U=V
goto y
}
W=V
goto t
a:return 0
u:Z=ap
goto v
}
func Fn34848(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,g,h,d,i,j,k,c,l,n,e,b,o,p,q,r int32
var s,t,u,v,w,x,y,z int32
_,_=i,s
f=m.G0
g=m.G4
if f-g<65536{goto d
}
h=m.G0
m.G0=h-32
if l1==0{goto e
}
k= *_i32(a,uint32(l3))
if 0<k{goto b
}
c=Fn35242(m,22609,22610,0,l2<<1,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l0)+4)=c
n= *_i32(a,uint32(l3))
if 0<n{goto b
}
if c==0{goto f
}
*_i32(a,uint32(c)+16)=20621
b:e=0
b=Fn34850(m,l0,e,l2,e,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l3))
if p<=0{goto g
}
c:x= *_i32(a,uint32(l0)+4)
Fn35245(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
h:z=m.G0
m.G0=z+32
return
d:base.Wasm_trap_unreachable()
for{}
e:d=0
i=Fn34849(m,l0,d,l2,d)
a=m.M
j=m.ExcPending
if j==0{goto h
}
a:return
f: *_i32(a,uint32(l3))=7
goto b
g:q= *_i32(a,uint32(b))
r= *_i32(a,uint32(q)+16)
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,b,-1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b))
v= *_i32(a,uint32(u)+20)
m.T0[v].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
goto c
}
func Fn35013(m*base.Module,l0 int32){a:=m.M
var b,c,n,d,o,e,p,f,q,g,r,h,s,i,t,j int32
var u,k,v,l,w,x,y,z,A,B int32
b= *_i32(a,uint32(l0)+8)
if b==0{goto b
}
c= *_i32(a,uint32(b))
if c!=0{goto d
}
e:d= *_i32(a,uint32(b)+4)
if d!=0{goto f
}
g:e= *_i32(a,uint32(b)+8)
if e!=0{goto h
}
i:f= *_i32(a,uint32(b)+12)
if f!=0{goto j
}
k:g= *_i32(a,uint32(b)+16)
if g!=0{goto l
}
m:h= *_i32(a,uint32(b)+20)
if h!=0{goto n
}
o:i= *_i32(a,uint32(b)+24)
if i!=0{goto p
}
q:j= *_i32(a,uint32(b)+28)
if j!=0{goto r
}
s:k= *_i32(a,uint32(b)+32)
if k!=0{goto t
}
u:l= *_i32(a,uint32(b)+36)
if l!=0{goto v
}
c:x= *_i32(a,uint32(b)+40)
Fn35002(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(l0)+34))
if z!=0{goto b
}
A= *_i32(a,uint32(l0)+8)
Fn34280(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
b:return
d:Fn35031(m,c)
a=m.M
n=m.ExcPending
if n==0{goto e
}
a:return
f:Fn35031(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto g
h:Fn35031(m,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto i
j:Fn35031(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto k
l:Fn35031(m,g)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto m
n:Fn35031(m,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto o
p:Fn35031(m,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto q
r:Fn35031(m,j)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto s
t:Fn35031(m,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto u
v:Fn35031(m,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
goto c
}
func Fn35179(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,g,e,h int32
var i,j,k,l,n,o,p,q,f int64
b= *_i32(a,uint32(l0)+8)
if l1<=1{goto a
}
b:n= *(*int64)(unsafe.Add(a,_consts[216]))
*_i64(a,uint32(b)+56)=n
o= *(*int64)(unsafe.Add(a,_consts[217]))
*_i64(a,uint32(b)+48)=o
p= *(*int64)(unsafe.Add(a,_consts[218]))
*_i64(a,uint32(b)+40)=p
q= *(*int64)(unsafe.Add(a,_consts[219]))
*_i64(a,uint32(b)+32)=q
g=int32(*_u8(a,uint32(b)+74))
if g==1{goto c
}
f=73751958669950983
d: *_i64(a,uint32(b)+76)=f
e=0
*_u8(a,uint32(b)+75)=uint8(e)
h=1
*_u16(a,uint32(b)+72)=uint16(h)
*_i32(a,uint32(l0)+56)=e
e:return
a:c=0
*_i32(a,uint32(b)+65)=c
i= *(*int64)(unsafe.Add(a,_consts[216]))
*_i64(a,uint32(b)+24)=i
j= *(*int64)(unsafe.Add(a,_consts[217]))
*_i64(a,uint32(b)+16)=j
k= *(*int64)(unsafe.Add(a,_consts[218]))
*_i64(a,uint32(b)+8)=k
l= *(*int64)(unsafe.Add(a,_consts[219]))
*_i64(a,uint32(b))=l
d=1
*_u8(a,uint32(b)+64)=uint8(d)
*_u8(a,uint32(l0)+36)=uint8(c)
if l1==d{goto e
}
goto b
c:f=433760635709555203
goto d
}
func Fn35243(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,h,b,i,d,c,e int32
var j,f,k float32
g= *_i32(a,uint32(l4))
if g<=0{goto b
}
c:return
b: *_i64(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+12)=l3
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l1
h=4
*_u16(a,uint32(l0)+48)=uint16(h)
*_i64(a,uint32(l0)+40)=1056964608
*_i32(a,uint32(l0)+28)=127
b=Fn34278(m,1524)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
*_i32(a,uint32(l0))=b
if b==0{goto e
}
d= *_i32(a,uint32(l0)+28)
if 0<d{goto f
}
a: *_i32(a,uint32(l0)+24)=0
j= *_f32(a,uint32(l0)+44)
f=base.F32_convert_i32_s(d)
*_i32(a,uint32(l0)+36)=base.I32_trunc_sat_f32_s(base.F32_mul(j,f))
k= *_f32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+32)=base.I32_trunc_sat_f32_s(base.F32_mul(k,f))
goto c
d:return
e: *_i32(a,uint32(l4))=7
return
f:c=b
g: *_i64(a,uint32(c))=2147483649
*_i32(a,uint32(c+8))=0
e=c+12
if uint32(e)<uint32(b+d*12){c=e
goto g
}
goto a
goto a
}
func Fn35260(m*base.Module,l0 int32){a:=m.M
var e,p,f,g,c,q,b,d,r,h,s,i,j,k,t,l int32
var u,n,o int32
e=0
p= *_i32(a,uint32(l0)+24)
if p==e{goto a
}
f= *_i32(a,uint32(l0)+28)
if f<=0{goto a
}
g=f
c=e
e:q= *_i32(a,uint32(l0))
b=q+c*12
d=c
f:r= *_i32(a,uint32(b))
if r<0{goto g
}
s= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=s-1
i= *_i32(a,uint32(b+4))
j= *_i32(a,uint32(l0)+16)
if j==0{goto b
}
k= *_i32(a,uint32(b+8))
if k==0{goto b
}
m.T0[j].(func(*base.Module,int32))(m,k)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
b:l= *_i32(a,uint32(l0)+20)
if l==0{goto d
}
if i==0{goto d
}
m.T0[l].(func(*base.Module,int32))(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
d: *_i64(a,uint32(b))=2147483648
*_i32(a,uint32(b+8))=0
n=d+1
o= *_i32(a,uint32(l0)+28)
if n<o{g=o
c=n
goto e
}
a:return
g:h=d+1
if h<g{b=b+12
d=h
goto f
}
goto a
c:return
}
func Fn35330(m*base.Module,l0 int32)int32{a:=m.M
var h,b,n,c,e,o,i,f,j,k,p,q,r,s,t,d int32
var u,l,v,g int32
h=0
b= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0))
if b==n{goto d
}
e:d=Fn34278(m,4)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if d!=0{goto f
}
g:l= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=l+1
v= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(v+l<<2))=d
g=d
b:return g
d:if b==8{goto h
}
c=b<<1
i:if c<=0{g=h
goto b
}
e=Fn34278(m,c<<2)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if e==0{g=h
goto b
}
if b<=0{goto c
}
i= *_i32(a,uint32(l0)+8)
if b<i{goto j
}
f=i
k:if f<c{goto l
}
j=c
m:k=j<<2
if k==0{goto c
}
p= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,e,p,k)
c:q=int32(*_u8(a,uint32(l0)+12))
if q!=0{goto n
}
o:t=1
*_u8(a,uint32(l0)+12)=uint8(t)
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=e
goto e
h:c=32
goto i
a:return 0
j:f=b
goto k
l:j=f
goto m
n:r= *_i32(a,uint32(l0)+4)
Fn34280(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto o
f: *_i32(a,uint32(d))=0
goto g
}
func Fn35481(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,l,b,n,o,p,g,e,q,c,h,r,i,s,t,u int32
var j,k int32
var f int64
d=0
l=m.G0
b=l-16
m.G0=b
f=0
*_i64(a,uint32(l0)+24)=f
*_u8(a,uint32(l0)+20)=uint8(d)
*_i64(a,uint32(l0)+12)=4294967321
*_i64(a,uint32(l0)+32)=f
*_i64(a,uint32(l0)+40)=f
*_i32(a,uint32(l0)+48)=d
*_i32(a,uint32(l0)+8)=l0+52
*_i32(a,uint32(l0)+4)=26253776
*_i32(a,uint32(l0))=26253720
*_i64(a,uint32(b)+8)= -4294967296
*_i32(a,uint32(b)+4)=25935596
Fn35482(m,l0,l1,b+4,d,l2)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
o= *_i32(a,uint32(l2))
if 0<o{}else{p= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=p
g=int32(*_u16(a,uint32(l1)+4))
e=base.I32_extend16_s(g)
if g&17!=0{c=0
}else{if e&2!=0{c=l1+6
}else{q= *_i32(a,uint32(l1)+16)
c=q
}
}
h= *_i32(a,uint32(b))
r= *_i32(a,uint32(l1)+8)
if e<0{i=r
}else{i=e>>5
}
s=Fn34581(m,c+h<<1,i-h)
a=m.M
*_i32(a,uint32(b))=(s-c)>>1
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(l1)+8)
j=int32(*_i16(a,uint32(l1)+4))
if j<0{k=u
}else{k=j>>5
}
if t==k{}else{*_i32(a,uint32(l2))=1
}
}
m.G0=b+16
return l0
}
func Fn35510(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,c,i,j,k,e,f,l,n,b,d,g int32
h=8
*_u16(a,uint32(l0)+4)=uint16(h)
*_i32(a,uint32(l0))=26254004
c= *_i32(a,uint32(l2))
if c==0{goto d
}
if l3< -1{goto a
}
if base.B2i32(l1==0)&base.B2i32(l3== -1)!=0{goto a
}
if l1==0{goto b
}
if l3== -1{goto b
}
j=int32(*_u16(a,uint32(c+l3<<1)))
if j!=0{goto a
}
b=l3
d=8
c:if b<=1023{goto e
}
*_i32(a,uint32(l0)+8)=b
g=d| -32
f: *_i32(a,uint32(l0)+16)=c
*_u16(a,uint32(l0)+4)=uint16(g)
*_i32(a,uint32(l0)+12)=b+base.B2i32(l1!=0)
return l0
d:i=2
*_u16(a,uint32(l0)+4)=uint16(i)
return l0
b:if l3!= -1{b=l3
d=8
goto c
}
e=0
g:f=e+2
l=int32(*_u16(a,uint32(c+e)))
if l!=0{e=f
goto g
}
n=int32(*_u16(a,uint32(l0)+4))
b=(f-2)>>1
d=n
goto c
a:k=1
*_u16(a,uint32(l0)+4)=uint16(k)
*_i64(a,uint32(l0)+12)=0
return l0
e:g=d&31|b<<5
goto f
}
func Fn35609(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,u,c,v,w,x,j,b,y,z,A,B,C,e,D,k int32
var E,l,n,h,o,p,F,i,q,r,G,s,H,t,I,f int32
var J,g int32
d=0
u=m.G0
c=u-16
m.G0=c
*_i32(a,uint32(c)+12)=d
v=Fn35465(m,c+12)
a=m.M
w=m.ExcPending
if w!=0{return 0
}
if uint32(l2-72)<4294967281{g=d
}else{x= *_i32(a,uint32(c)+12)
if 0<x{g=d
}else{j=int32(*_i8(a,uint32(l2)+uint32(_consts[220])))
if j<0{g=d
}else{b= *_i32(a,uint32(v)+4)
y= *_i32(a,uint32(b)+4)
if uint32(l1)<=65535{z= *_i32(a,uint32(b))
A=int32(*_u16(a,uint32(z+int32(uint32(l1)>>5)&134217726)))
f=A+l1&63
}else{if uint32(l1)<=1114111{B= *_i32(a,uint32(b)+16)
if B<=l1{C= *_i32(a,uint32(b)+12)
f=C-2
}else{e= *_i32(a,uint32(b))
D=int32(*_u8(a,uint32(b)+22))
if D!=0{k=128
}else{k=2040
}
E=int32(*_u16(a,uint32(e+l1>>14<<1+k)))
l=int32(*_i16(a,uint32(e+int32(uint32(l1)>>8)&62+E<<1)))
n=l&65535
h=int32(uint32(l1)>>4)
o=h&31
if 0<=l{p=1
F=int32(*_u16(a,uint32(e+o<<(uint(p)%32)+n<<(uint(p)%32))))
t=F
}else{i=1
q=2
r=e+n&32767<<(uint(i)%32)+h&24<<(uint(i)%32)+int32(uint32(o)>>(uint(q)%32))&6
G=int32(*_u16(a,uint32(r)))
s=h&7<<(uint(i)%32)
H=int32(*_u16(a,uint32(r+s)+2))
t=G<<(uint(s+q)%32)&196608|H
}
f=t+l1&15
}
}else{I= *_i32(a,uint32(b)+12)
f=I-1
}
}
J=int32(*_u8(a,uint32(f+y)))
g=int32(uint32(J)>>(uint(j)%32))
}
}
}
m.G0=c+16
return g&1
}
func Fn35650(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
if l0==0{return 0
}
b= *_i32(a,uint32(l0)+104)
c= *_i32(a,uint32(l0)+108)
return base.B2i32(b<c-1)
}
func Fn35683(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,d,b,q,r,s,t,u,i,g,n,o,k,p,v,w int32
var c,h,x,y,z,A,B,l,C,e,f,D,E,F,G,H int32
var I,J,K,L int32
_=r
j=0
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(l3)+52)=j
*_i32(a,uint32(b)+60)=j
q= *_i32(a,uint32(l3))
*_u8(a,uint32(q))=uint8(j)
if l1!=0{goto e
}
f:G= *_i32(a,uint32(l3)+52)
if G!=0{goto c
}
d: *_i32(a,uint32(b)+60)=0
Fn35311(m,d+-60,l0,d+-4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn34265(m,l3,d+-60)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(b)+12))
if J==0{goto c
}
K= *_i32(a,uint32(b)+4)
Fn34280(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c:m.G0=b- -64
return
e:r=Fn35666(m,l1,8486183,l2,d+-4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+60)
if 0<t{goto d
}
u= *_i32(a,uint32(l2)+4)
i=u+20
g= *_i32(a,uint32(l2)+88)
n=d+ -60
o=0
if g&-268435456==1610612736{goto g
}
if 268435455<uint32(g){e=o
f=o
goto b
}
if g!=0{goto h
}
l=26272368
i:C= *_i32(a,uint32(l))
e=l+4
f=C
b:if n!=0{goto j
}
k:if e==0{goto l
}
m:D= *_i32(a,uint32(b)+4)
Fn34277(m,l3,e,D,d+-4)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+60)
if 0<F{goto d
}
goto f
a:return
g:k=g&268435455
p= *_i32(a,uint32(i)+28)
if k<p{goto n
}
w= *_i32(a,uint32(i)+8)
c=w+(k-p)<<1
o:h=int32(*_u16(a,uint32(c)))
if h&64512!=56320{goto p
}
if uint32(h)<=57326{goto q
}
if uint32(h)<=57342{goto r
}
z=int32(*_u16(a,uint32(c)+4))
A=int32(*_u16(a,uint32(c)+2))
e=c+6
f=z|A<<16
goto b
n:v= *_i32(a,uint32(i)+24)
c=v+k<<1
goto o
p:x=Fn35766(m,c)
a=m.M
e=c
f=x
goto b
q:e=c+2
f=h&1023
goto b
r:y=int32(*_u16(a,uint32(c)+2))
e=c+4
f=y|h<<16+537985024
goto b
h:B= *_i32(a,uint32(i)+4)
l=B+g<<2
goto i
j: *_i32(a,uint32(n))=f
goto k
l: *_i32(a,uint32(b)+60)=17
goto m
}
func Fn35775(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,h,d,i,j,k,l,u,n,f,o,e,g,p,v,w int32
var q,r,s,t,b int32
a=0
if l0==a{b=a
goto a
}
if l1< -1{b=a
goto a
}
if l1<0{goto c
}
if l1==0{b=a
goto a
}
e=l0
g=l1
p=a
d:if g==1{goto b
}
v=int32(*(*uint16)(unsafe.Add(c,uint32(e))))
if v&-1024!=55296{goto b
}
w=int32(*(*uint16)(unsafe.Add(c,uint32(e)+2)))
if w&64512!=56320{goto b
}
q=4
r= -2
e:s=p+1
t=g+r
if t!=0{e=e+q
g=t
p=s
goto d
}
b=s
a:return b
c:h=int32(*(*uint16)(unsafe.Add(c,uint32(l0))))
if h==0{b=a
goto a
}
d=l0
i=h
j=a
f:k=d+2
l=j+1
if i&64512!=55296{goto g
}
u=int32(*(*uint16)(unsafe.Add(c,uint32(d)+2)))
if u&64512==56320{goto h
}
n=k
i:f=n
j:o=int32(*(*uint16)(unsafe.Add(c,uint32(f))))
if o!=0{d=f
i=o
j=l
goto f
}
b=l
goto a
g:f=k
goto j
h:n=d+4
goto i
b:q=2
r= -1
goto e
}
func Fn35789(m*base.Module,l0 int32)int32{a:=m.M
var g,l,n,o,p,q,r,d,h,e,i,b,s,t,u,v int32
var w,x,y,f,j,k,c int32
var z,A int64
g= *_i32(a,uint32(l0)+40)
l= *_i32(a,uint32(l0)+44)
if l<=g{goto c
}
d=g
d:h=1
e=d+h
*_i32(a,uint32(l0)+40)=e
i= *_i32(a,uint32(l0)+48)
b=int32(*_u16(a,uint32(i+d<<(uint(h)%32))))
if b&64512!=55296{c=b
goto a
}
s= *_i32(a,uint32(l0)+44)
if s<=e{goto e
}
f=e
j=i
f:k=int32(*_u16(a,uint32(j+f<<1)))
if k&64512!=56320{c=b
goto a
}
*_i32(a,uint32(l0)+40)=f+1
c=b<<10+k-56613888
a:return c
c:z= *_i64(a,uint32(l0)+16)
n= *_i32(a,uint32(l0)+52)
o= *_i32(a,uint32(n)+24)
p=m.T0[o].(func(*base.Module,int32,int64,int32)int32)(m,l0,z,1)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p==0{goto g
}
r= *_i32(a,uint32(l0)+40)
d=r
goto d
b:return 0
g:return-1
e:A= *_i64(a,uint32(l0)+16)
t= *_i32(a,uint32(l0)+52)
u= *_i32(a,uint32(t)+24)
v=m.T0[u].(func(*base.Module,int32,int64,int32)int32)(m,l0,A,1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v==0{c=b
goto a
}
x= *_i32(a,uint32(l0)+48)
y= *_i32(a,uint32(l0)+40)
f=y
j=x
goto f
}
func Fn35902(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,k,e,b,h,c,i,d,l,j,n,f int32
g=0
k= *_i32(a,uint32(l2))
if g<k{f=g
goto a
}
if l1<0{goto c
}
e= *_i32(a,uint32(l0)+8)
if l1<=e{f=1
goto a
}
b= *_i32(a,uint32(l0)+12)
if b<=0{goto b
}
if l1<=b{goto b
}
*_i32(a,uint32(l2))=15
return 0
a:return f
c: *_i32(a,uint32(l2))=1
return 0
b:if 1073741824<=e{goto d
}
h=e<<1
if l1<h{goto e
}
c=l1
f:if c<b{goto g
}
i=b
h:if 0<b{goto i
}
d=c
j:if 536870912<=d{goto k
}
l= *_i32(a,uint32(l0)+16)
j=Fn34279(m,l,d<<2)
a=m.M
n=m.ExcPending
if n!=0{goto l
}
if j==0{goto m
}
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+16)=j
f=1
goto a
d: *_i32(a,uint32(l2))=1
return 0
e:c=h
goto f
g:i=c
goto h
i:d=i
goto j
k: *_i32(a,uint32(l2))=1
return 0
l:return 0
m: *_i32(a,uint32(l2))=7
return 0
}
func Fn35909(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,k,e,b,h,c,i,d,l,j,n,f int32
g=0
k= *_i32(a,uint32(l2))
if g<k{f=g
goto a
}
if l1<0{goto c
}
e= *_i32(a,uint32(l0)+8)
if l1<=e{f=1
goto a
}
b= *_i32(a,uint32(l0)+12)
if b<=0{goto b
}
if l1<=b{goto b
}
*_i32(a,uint32(l2))=15
return 0
a:return f
c: *_i32(a,uint32(l2))=1
return 0
b:if 1073741824<=e{goto d
}
h=e<<1
if l1<h{goto e
}
c=l1
f:if c<b{goto g
}
i=b
h:if 0<b{goto i
}
d=c
j:if 268435456<=d{goto k
}
l= *_i32(a,uint32(l0)+16)
j=Fn34279(m,l,d<<3)
a=m.M
n=m.ExcPending
if n!=0{goto l
}
if j==0{goto m
}
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+16)=j
f=1
goto a
d: *_i32(a,uint32(l2))=1
return 0
e:c=h
goto f
g:i=c
goto h
i:d=i
goto j
k: *_i32(a,uint32(l2))=1
return 0
l:return 0
m: *_i32(a,uint32(l2))=7
return 0
}
func Fn36048(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,y,h,z,A,f,B,b,C,i,j,d,D,E,F,k int32
var l,n,G,H,o,e,I,J,K,p,q,r,L,N,s,O int32
var P,Q,g,c,t,R,S,u,T,U,v,w,V,W,X,Y int32
if l0!=0{goto g
}
Fn37790(m,9260818,9125277,1623,9089681)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
h:Fn37790(m,9560280,9125277,1624,9089681)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
g:x= *_i32(a,uint32(l0)+4)
y=int32(*_u16(a,uint32(x)))
if y!=3{goto h
}
h= *_i32(a,uint32(l0)+12)
Fn17914(m)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A= *_i32(a,uint32(h))
f=Fn16457(m,A,l1,l2)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b= *_i32(a,uint32(h))
if b!=0{goto i
}
c=base.B2i32(f<=0)
a:t= *_i32(a,uint32(l0)+4)
R=int32(*_u8(a,uint32(t)+20))
S=R&254
*_u8(a,uint32(t)+20)=uint8(S)
u= *_i32(a,uint32(l0)+4)
T=int32(*_u8(a,uint32(u)+20))
U=T&253
*_u8(a,uint32(u)+20)=uint8(U)
switch c-2{case 0:v=1
goto e
case 1:goto j
default:}
k:return f
b:return 0
i:if 0<f{g=0
goto c
}
C= *_i32(a,uint32(b))
if C!=0{goto l
}
i= *_i32(a,uint32(b)+124)
switch i-1{case 0:g=i
goto c
case 1:goto d
default:}
j= *_i32(a,uint32(b)+52)
if j==3{goto m
}
o=j
n:if o==2{goto o
}
p:N= *_i32(a,uint32(b)+52)
s=N-4
if uint32(s)<5{goto q
}
f:O=int32(*_u8(a,uint32(b)+72))
if O&2==0{goto d
}
P= *_i32(a,uint32(b)+304)
if P!=0{goto d
}
c=6
goto a
c:c=g
goto a
l:c=1
goto a
q:Q=int32(*_u8(a,uint32(s)+uint32(_consts[221])))
g=Q
goto c
d:c=5
goto a
m:d= *_i32(a,uint32(b)+40)
D=Fn17203(m,d,1)
a=m.M
if D!=0{goto r
}
E=Fn17203(m,d,2)
a=m.M
if E!=0{goto s
}
F=Fn17203(m,d,4)
a=m.M
if F!=0{goto t
}
G= *_i32(a,uint32(b))
if G!=0{goto f
}
H= *_i32(a,uint32(b)+52)
o=H
goto n
r:c=2
goto a
s:c=3
goto a
t:k= *_i32(a,uint32(d)+32)
if k==3{goto u
}
l=5
v:if k==2{goto w
}
n=l
x:c=n
goto a
u:l=8
goto v
w:n=7
goto x
o:e= *_i32(a,uint32(b)+44)
I=Fn17203(m,e,2)
a=m.M
if I!=0{goto y
}
J=Fn17203(m,e,1)
a=m.M
if J!=0{goto z
}
K=Fn17203(m,e,4)
a=m.M
if K!=0{goto A
}
L= *_i32(a,uint32(b))
if L!=0{goto f
}
goto p
y:c=3
goto a
z:c=2
goto a
A:p= *_i32(a,uint32(e)+32)
if p==3{goto B
}
q=5
C:if p==2{goto D
}
r=q
E:c=r
goto a
B:q=8
goto C
D:r=7
goto E
e: *(*int32)(unsafe.Add(a,_consts[16]))=6
w= *_i32(a,uint32(l0)+4)
V=int32(*_u8(a,uint32(w)+20))
W=V|v
*_u8(a,uint32(w)+20)=uint8(W)
goto k
j:v=2
goto e
}
func Fn36049(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,z,h,A,B,f,C,b,D,i,j,d,E,F,G,k int32
var l,n,H,I,o,e,J,K,L,p,q,r,N,O,s,P int32
var Q,R,g,c,t,S,T,u,U,V,v,w,x,W,X,Y int32
var Z int32
if l0!=0{goto g
}
Fn37790(m,9260818,9125277,1654,8889846)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
h:Fn37790(m,9560280,9125277,1655,8889846)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
g:y= *_i32(a,uint32(l0)+4)
z=int32(*_u16(a,uint32(y)))
if z!=3{goto h
}
h= *_i32(a,uint32(l0)+12)
Fn17914(m)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B= *_i32(a,uint32(h))
f=Fn16460(m,B,l1,l2)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
b= *_i32(a,uint32(h))
if b!=0{goto i
}
c=base.B2i32(f<=0)
a:t= *_i32(a,uint32(l0)+4)
S=int32(*_u8(a,uint32(t)+20))
T=S&254
*_u8(a,uint32(t)+20)=uint8(T)
u= *_i32(a,uint32(l0)+4)
U=int32(*_u8(a,uint32(u)+20))
V=U&253
*_u8(a,uint32(u)+20)=uint8(V)
v=2
switch c-v{case 0:goto j
case 1:w=v
goto e
default:}
k:return f
b:return 0
i:if 0<f{g=0
goto c
}
D= *_i32(a,uint32(b))
if D!=0{goto l
}
i= *_i32(a,uint32(b)+124)
switch i-1{case 0:g=i
goto c
case 1:goto d
default:}
j= *_i32(a,uint32(b)+52)
if j==3{goto m
}
o=j
n:if o==2{goto o
}
p:O= *_i32(a,uint32(b)+52)
s=O-4
if uint32(s)<5{goto q
}
f:P=int32(*_u8(a,uint32(b)+72))
if P&2==0{goto d
}
Q= *_i32(a,uint32(b)+304)
if Q!=0{goto d
}
c=6
goto a
c:c=g
goto a
l:c=1
goto a
q:R=int32(*_u8(a,uint32(s)+uint32(_consts[221])))
g=R
goto c
d:c=5
goto a
m:d= *_i32(a,uint32(b)+40)
E=Fn17203(m,d,1)
a=m.M
if E!=0{goto r
}
F=Fn17203(m,d,2)
a=m.M
if F!=0{goto s
}
G=Fn17203(m,d,4)
a=m.M
if G!=0{goto t
}
H= *_i32(a,uint32(b))
if H!=0{goto f
}
I= *_i32(a,uint32(b)+52)
o=I
goto n
r:c=2
goto a
s:c=3
goto a
t:k= *_i32(a,uint32(d)+32)
if k==3{goto u
}
l=5
v:if k==2{goto w
}
n=l
x:c=n
goto a
u:l=8
goto v
w:n=7
goto x
o:e= *_i32(a,uint32(b)+44)
J=Fn17203(m,e,2)
a=m.M
if J!=0{goto y
}
K=Fn17203(m,e,1)
a=m.M
if K!=0{goto z
}
L=Fn17203(m,e,4)
a=m.M
if L!=0{goto A
}
N= *_i32(a,uint32(b))
if N!=0{goto f
}
goto p
y:c=3
goto a
z:c=2
goto a
A:p= *_i32(a,uint32(e)+32)
if p==3{goto B
}
q=5
C:if p==2{goto D
}
r=q
E:c=r
goto a
B:q=8
goto C
D:r=7
goto E
e: *(*int32)(unsafe.Add(a,_consts[16]))=6
x= *_i32(a,uint32(l0)+4)
W=int32(*_u8(a,uint32(x)+20))
X=W|w
*_u8(a,uint32(x)+20)=uint8(X)
goto k
j:w=1
goto e
}
func Fn36152(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,l,c,b,i,r,d,s,t,u,v,w,x,y,z,A int32
var B,C,D,E,o,p,q,j,n,k,e,f,g int32
h=0
l= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(l){goto c
}
c=h
b=l
i=h
d:r= *_i32(a,uint32(l4)+20)
d=m.T0[r].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l4))
u=m.T0[t].(func(*base.Module,int32)int32)(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if 127<uint32(d){e=c
f=b
g=i
goto b
}
w= *_i32(a,uint32(l4)+48)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,d,11)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{e=c
f=b
g=i
goto b
}
z= *_i32(a,uint32(l4)+48)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,d,4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto e
}
C= *_i32(a,uint32(l4)+48)
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,d,10)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto f
}
o= -87
g:p=o
h:q=p+d
if uint32(int32(uint32(q^-1)>>4))<uint32(c){goto i
}
j=i+1
n=q+c<<4
k=b+u
if uint32(l1)<=uint32(k){e=n
f=k
g=j
goto b
}
if uint32(j)<uint32(l3){c=n
b=k
i=j
goto d
}
e=n
f=k
g=j
b:if uint32(g)<uint32(l2){goto j
}
*_i32(a,uint32(l0))=f
*_i32(a,uint32(l5))=e
return 0
c:e=h
f=l
g=h
goto b
a:return 0
e:p= -48
goto h
f:o= -55
goto g
i:return-200
j:return-400
}
func Fn36177(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,i,t,u,c,v,b,j,k,e,w,l,n,o,f,p int32
var d,q,g int32
var r,h int64
s=0
i= -5
t= *_i32(a,uint32(l0)+44)
u= *_i32(a,uint32(t)+388)
if u==s{goto c
}
v=u
d:b=v
e:if b==0{g=i
goto a
}
j= *_i32(a,uint32(b)+20)
if j==0{goto f
}
e= *_i32(a,uint32(b)+12)
w=e+1
l= *_i32(a,uint32(b)+16)
if e<l{o=j
f=w
p=e
goto b
}
n=Fn38025(m,j,l*184)
a=m.M
if n==0{g=i
goto a
}
*_i32(a,uint32(b)+20)=n
*_i32(a,uint32(b)+16)=l<<1
o=n
f=w
p=e
b:d=o+p*92
h=0
*_i64(a,uint32(d)+16)=h
*_i64(a,uint32(d))=h
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d)+32)=h
q=0
*_i32(a,uint32(d)+40)=q
*_i32(a,uint32(d)+8)=q
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(l1))=f
g=q
a:return g
c:c=Fn38022(m,24)
a=m.M
if c!=0{r=0
*_i64(a,uint32(c)+16)=r
*_i64(a,uint32(c)+8)=r
*_i64(a,uint32(c))=r
*_i32(a,uint32(t)+388)=c
v=c
goto d
}
b=0
goto e
f:k=Fn38022(m,276)
a=m.M
if k==0{g=i
goto a
}
*_i32(a,uint32(b)+16)=3
*_i32(a,uint32(b)+20)=k
o=k
f=1
p=s
goto b
}
func Fn36187(m*base.Module,l0 int32)int32{a:=m.M
var aa,ab,ac,b,w,ad,ae,n,af,ag,ah,ai,c,x,aj,ak int32
var o,al,y,z,am,an,A,ao,B,C,ap,aq,D,p,E,f int32
var j,ar,F,as,at,au,av,aw,d,G,ax,ay,q,az,H,I int32
var aA,aB,J,aC,K,L,aD,aE,N,r,O,g,k,aF,aG,P int32
var aH,aI,aJ,e,Q,aK,aL,s,aM,R,S,aN,aO,T,aP,U int32
var V,aQ,aR,W,t,X,h,l,aS,aT,aU,Y,u,Z,i,v int32
var aV int32
aa=m.G0
ab=m.G4
if aa-ab<65536{goto q
}
ac=m.G0
m.G0=ac-32
b=l0
w=0
e:ad= *_i32(a,uint32(b))
switch ad-3{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
case 4,5:goto v
default:i=w
}
a:v=i
f:aV=m.G0
m.G0=aV+32
return v
q:base.Wasm_trap_unreachable()
for{}
g:Z=0
if u!=0{b=u
w=Z
goto e
}
i=Z
goto a
r:aU=int32(*_u8(a,uint32(b)+5))
if aU&128!=0{goto w
}
Y= -209
x:i=Y
goto a
t:at= *_i32(a,uint32(b)+12)
au=m.G0
av=m.G4
if au-av<65536{goto y
}
aw=m.G0
m.G0=aw-32
d=at
G=0
h:ax= *_i32(a,uint32(d))
switch ax-3{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
case 4,5:goto D
default:g=G
}
b:k=g
i:aF=m.G0
m.G0=aF+32
if k!=0{i=k
goto a
}
aG= *_i32(a,uint32(b)+16)
if aG!=3{goto E
}
P= *_i32(a,uint32(b)+20)
if P!=0{goto F
}
G:aT= *_i32(a,uint32(b)+24)
u=aT
goto g
u:as= *_i32(a,uint32(b)+12)
u=as
goto g
v:n=b
H:af= *_i32(a,uint32(n)+12)
ag=m.G0
ah=m.G4
if ag-ah<65536{goto I
}
ai=m.G0
m.G0=ai-32
c=af
x=0
j:aj= *_i32(a,uint32(c))
switch aj-3{case 0:goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4,5:goto N
default:f=x
}
c:j=f
k:ar=m.G0
m.G0=ar+32
if j!=0{i=j
goto a
}
F= *_i32(a,uint32(n)+16)
if F!=0{n=F
goto H
}
v=0
goto f
s:ae= *_i32(a,uint32(b)+12)
b=ae
goto e
I:base.Wasm_trap_unreachable()
for{}
l:E=0
if p!=0{c=p
x=E
goto j
}
f=E
goto c
J:aq=int32(*_u8(a,uint32(c)+5))
if aq&128!=0{goto O
}
D= -209
P:f=D
goto c
L:an= *_i32(a,uint32(c)+12)
A=Fn36187(m,an)
a=m.M
if A!=0{f=A
goto c
}
ao= *_i32(a,uint32(c)+16)
if ao!=3{goto Q
}
B= *_i32(a,uint32(c)+20)
if B!=0{goto R
}
S:ap= *_i32(a,uint32(c)+24)
p=ap
goto l
M:am= *_i32(a,uint32(c)+12)
p=am
goto l
N:o=c
T:al= *_i32(a,uint32(o)+12)
y=Fn36187(m,al)
a=m.M
if y!=0{f=y
goto c
}
z= *_i32(a,uint32(o)+16)
if z!=0{o=z
goto T
}
j=0
goto k
K:ak= *_i32(a,uint32(c)+12)
c=ak
goto j
Q:j=0
goto k
R:C=Fn36187(m,B)
a=m.M
if C!=0{f=C
goto c
}
goto S
O:D=0
goto P
y:base.Wasm_trap_unreachable()
for{}
m:O=0
if r!=0{d=r
G=O
goto h
}
g=O
goto b
z:aE=int32(*_u8(a,uint32(d)+5))
if aE&128!=0{goto U
}
N= -209
V:g=N
goto b
B:aB= *_i32(a,uint32(d)+12)
J=Fn36187(m,aB)
a=m.M
if J!=0{g=J
goto b
}
aC= *_i32(a,uint32(d)+16)
if aC!=3{goto W
}
K= *_i32(a,uint32(d)+20)
if K!=0{goto X
}
Y:aD= *_i32(a,uint32(d)+24)
r=aD
goto m
C:aA= *_i32(a,uint32(d)+12)
r=aA
goto m
D:q=d
Z:az= *_i32(a,uint32(q)+12)
H=Fn36187(m,az)
a=m.M
if H!=0{g=H
goto b
}
I= *_i32(a,uint32(q)+16)
if I!=0{q=I
goto Z
}
k=0
goto i
A:ay= *_i32(a,uint32(d)+12)
d=ay
goto h
W:k=0
goto i
X:L=Fn36187(m,K)
a=m.M
if L!=0{g=L
goto b
}
goto Y
U:N=0
goto V
E:v=0
goto f
F:aH=m.G0
aI=m.G4
if aH-aI<65536{goto aa
}
aJ=m.G0
m.G0=aJ-32
e=P
Q=0
n:aK= *_i32(a,uint32(e))
switch aK-3{case 0:goto ab
case 1:goto ac
case 2:goto ad
case 3:goto ae
case 4,5:goto af
default:h=Q
}
d:l=h
o:aS=m.G0
m.G0=aS+32
if l!=0{i=l
goto a
}
goto G
aa:base.Wasm_trap_unreachable()
for{}
p:X=0
if t!=0{e=t
Q=X
goto n
}
h=X
goto d
ab:aR=int32(*_u8(a,uint32(e)+5))
if aR&128!=0{goto ag
}
W= -209
ah:h=W
goto d
ad:aO= *_i32(a,uint32(e)+12)
T=Fn36187(m,aO)
a=m.M
if T!=0{h=T
goto d
}
aP= *_i32(a,uint32(e)+16)
if aP!=3{goto ai
}
U= *_i32(a,uint32(e)+20)
if U!=0{goto aj
}
ak:aQ= *_i32(a,uint32(e)+24)
t=aQ
goto p
ae:aN= *_i32(a,uint32(e)+12)
t=aN
goto p
af:s=e
al:aM= *_i32(a,uint32(s)+12)
R=Fn36187(m,aM)
a=m.M
if R!=0{h=R
goto d
}
S= *_i32(a,uint32(s)+16)
if S!=0{s=S
goto al
}
l=0
goto o
ac:aL= *_i32(a,uint32(e)+12)
e=aL
goto n
ai:l=0
goto o
aj:V=Fn36187(m,U)
a=m.M
if V!=0{h=V
goto d
}
goto ak
ag:W=0
goto ah
w:Y=0
goto x
}
func Fn36190(m*base.Module,l0 int32){a:=m.M
var F,G,H,c,I,h,J,K,L,N,d,O,i,P,n,Q int32
var R,S,T,U,o,p,V,W,X,q,Y,Z,aa,ab,ac,ad int32
var ae,e,af,j,ag,r,ah,ai,aj,ak,al,s,t,am,an,ao int32
var ap,u,aq,ar,as,f,at,k,au,v,av,aw,ax,ay,az,w int32
var x,aA,aB,aC,y,aD,aE,aF,aG,b,aH,l,aI,z,aJ,aK int32
var A,aL,aM,aN,B,C,D,aO,E,g,aP,aQ,aR,aS,aT,aU int32
var aV int32
F=m.G0
G=m.G4
if F-G<65536{goto p
}
H=m.G0
m.G0=H-32
c=l0
g:I= *_i32(a,uint32(c))
switch I-4{case 0:goto q
case 1:goto r
case 2:goto s
case 3,4:goto t
case 5:goto u
default:}
a:aV=m.G0
m.G0=aV+32
return
p:base.Wasm_trap_unreachable()
for{}
h:aU= *_i32(a,uint32(c)+12)
c=aU
goto g
u:aD=int32(*_u8(a,uint32(c)+5))
if aD&8!=0{goto a
}
aE=m.G0
aF=m.G4
if aE-aF<65536{goto v
}
aG=m.G0
m.G0=aG-32
b=c
i:aH= *_i32(a,uint32(b))
switch aH-4{case 0:goto f
case 1:goto w
case 2:goto x
case 3,4:goto y
case 5:goto z
default:}
b:aT=m.G0
m.G0=aT+32
goto a
r:aa=int32(*_u8(a,uint32(c)+5))
if aa&8==0{goto A
}
B:ap= *_i32(a,uint32(c)+16)
if ap!=3{goto a
}
u= *_i32(a,uint32(c)+20)
if u!=0{goto C
}
D:y= *_i32(a,uint32(c)+24)
if y!=0{c=y
goto g
}
goto a
s:Z= *_i32(a,uint32(c)+16)
if Z<16{goto h
}
goto a
q:Y= *_i32(a,uint32(c)+20)
if Y==0{goto a
}
goto h
t:h=c
E:J= *_i32(a,uint32(h)+12)
K=m.G0
L=m.G4
if K-L<65536{goto F
}
N=m.G0
m.G0=N-32
d=J
j:O= *_i32(a,uint32(d))
switch O-4{case 0:goto G
case 1:goto H
case 2:goto I
case 3,4:goto J
case 5:goto K
default:}
c:X=m.G0
m.G0=X+32
q= *_i32(a,uint32(h)+16)
if q!=0{h=q
goto E
}
goto a
F:base.Wasm_trap_unreachable()
for{}
k:W= *_i32(a,uint32(d)+12)
d=W
goto j
K:V=int32(*_u8(a,uint32(d)+5))
if V&8!=0{goto c
}
Fn36206(m,d)
a=m.M
goto c
H:S=int32(*_u8(a,uint32(d)+5))
if S&8==0{goto L
}
M:U= *_i32(a,uint32(d)+16)
if U!=3{goto c
}
o= *_i32(a,uint32(d)+20)
if o!=0{goto N
}
O:p= *_i32(a,uint32(d)+24)
if p!=0{d=p
goto j
}
goto c
I:R= *_i32(a,uint32(d)+16)
if R<16{goto k
}
goto c
G:Q= *_i32(a,uint32(d)+20)
if Q==0{goto c
}
goto k
J:i=d
P:P= *_i32(a,uint32(i)+12)
Fn36190(m,P)
a=m.M
n= *_i32(a,uint32(i)+16)
if n!=0{i=n
goto P
}
goto c
L:T= *_i32(a,uint32(d)+12)
Fn36190(m,T)
a=m.M
goto M
N:Fn36190(m,o)
a=m.M
goto O
A:ab= *_i32(a,uint32(c)+12)
ac=m.G0
ad=m.G4
if ac-ad<65536{goto Q
}
ae=m.G0
m.G0=ae-32
e=ab
l:af= *_i32(a,uint32(e))
switch af-4{case 0:goto R
case 1:goto S
case 2:goto T
case 3,4:goto U
case 5:goto V
default:}
d:ao=m.G0
m.G0=ao+32
goto B
Q:base.Wasm_trap_unreachable()
for{}
m:an= *_i32(a,uint32(e)+12)
e=an
goto l
V:am=int32(*_u8(a,uint32(e)+5))
if am&8!=0{goto d
}
Fn36206(m,e)
a=m.M
goto d
S:aj=int32(*_u8(a,uint32(e)+5))
if aj&8==0{goto W
}
X:al= *_i32(a,uint32(e)+16)
if al!=3{goto d
}
s= *_i32(a,uint32(e)+20)
if s!=0{goto Y
}
Z:t= *_i32(a,uint32(e)+24)
if t!=0{e=t
goto l
}
goto d
T:ai= *_i32(a,uint32(e)+16)
if ai<16{goto m
}
goto d
R:ah= *_i32(a,uint32(e)+20)
if ah==0{goto d
}
goto m
U:j=e
aa:ag= *_i32(a,uint32(j)+12)
Fn36190(m,ag)
a=m.M
r= *_i32(a,uint32(j)+16)
if r!=0{j=r
goto aa
}
goto d
W:ak= *_i32(a,uint32(e)+12)
Fn36190(m,ak)
a=m.M
goto X
Y:Fn36190(m,s)
a=m.M
goto Z
C:aq=m.G0
ar=m.G4
if aq-ar<65536{goto ab
}
as=m.G0
m.G0=as-32
f=u
n:at= *_i32(a,uint32(f))
switch at-4{case 0:goto ac
case 1:goto ad
case 2:goto ae
case 3,4:goto af
case 5:goto ag
default:}
e:aC=m.G0
m.G0=aC+32
goto D
ab:base.Wasm_trap_unreachable()
for{}
o:aB= *_i32(a,uint32(f)+12)
f=aB
goto n
ag:aA=int32(*_u8(a,uint32(f)+5))
if aA&8!=0{goto e
}
Fn36206(m,f)
a=m.M
goto e
ad:ax=int32(*_u8(a,uint32(f)+5))
if ax&8==0{goto ah
}
ai:az= *_i32(a,uint32(f)+16)
if az!=3{goto e
}
w= *_i32(a,uint32(f)+20)
if w!=0{goto aj
}
ak:x= *_i32(a,uint32(f)+24)
if x!=0{f=x
goto n
}
goto e
ae:aw= *_i32(a,uint32(f)+16)
if aw<16{goto o
}
goto e
ac:av= *_i32(a,uint32(f)+20)
if av==0{goto e
}
goto o
af:k=f
al:au= *_i32(a,uint32(k)+12)
Fn36190(m,au)
a=m.M
v= *_i32(a,uint32(k)+16)
if v!=0{k=v
goto al
}
goto e
ah:ay= *_i32(a,uint32(f)+12)
Fn36190(m,ay)
a=m.M
goto ai
aj:Fn36190(m,w)
a=m.M
goto ak
v:base.Wasm_trap_unreachable()
for{}
f:aS= *_i32(a,uint32(b)+12)
b=aS
goto i
z:D= *_i32(a,uint32(b)+4)
if D&8!=0{goto b
}
*_i32(a,uint32(b)+4)=D|8
aO= *_i32(a,uint32(b)+32)
E=1
*_i32(a,uint32(b)+32)=aO+E
g= *_i32(a,uint32(b)+12)
aP= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=aP|128
aQ= *_i32(a,uint32(g)+28)
*_i32(a,uint32(g)+28)=aQ+E
Fn36206(m,g)
a=m.M
aR= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aR& -9
goto b
w:aK= *_i32(a,uint32(b)+16)
switch aK{case 0:goto am
default:goto f
case 3:goto an
}
x:aJ= *_i32(a,uint32(b)+16)
if 16<=aJ{goto b
}
goto f
y:l=b
ao:aI= *_i32(a,uint32(l)+12)
Fn36206(m,aI)
a=m.M
z= *_i32(a,uint32(l)+16)
if z!=0{l=z
goto ao
}
goto b
an:aN= *_i32(a,uint32(b)+12)
Fn36206(m,aN)
a=m.M
B= *_i32(a,uint32(b)+20)
if B!=0{goto ap
}
aq:C= *_i32(a,uint32(b)+24)
if C!=0{b=C
goto i
}
goto b
am:A= *_i32(a,uint32(b)+4)
if A&8!=0{goto b
}
*_i32(a,uint32(b)+4)=A|8
aL= *_i32(a,uint32(b)+12)
Fn36206(m,aL)
a=m.M
aM= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aM& -9
goto b
ap:Fn36206(m,B)
a=m.M
goto aq
}
func Fn36200(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,g,h,n,i,o,j,p,c,q,d,k,r,s,t int32
var u,f int32
var l int64
e= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(l0)+16)
if uint32(e)<uint32(b){c=e
goto a
}
if b==0{c=e
goto a
}
g=b<<1
if g<=0{goto c
}
h= -5
n= *_i32(a,uint32(l0))
i=Fn38025(m,n,b*40)
a=m.M
if i==0{f=h
goto b
}
*_i32(a,uint32(l0))=i
o= *_i32(a,uint32(l0)+4)
j=Fn38025(m,o,b<<3)
a=m.M
if j==0{f=h
goto b
}
*_i32(a,uint32(l0)+16)=g
*_i32(a,uint32(l0)+4)=j
p= *_i32(a,uint32(l0)+12)
c=p
a: *_i32(a,uint32(l0)+12)=c+1
q= *_i32(a,uint32(l0))
d=q+c*20
*_i32(a,uint32(l0)+8)=d
k=0
*_i32(a,uint32(d)+16)=k
l=0
*_i64(a,uint32(d)+8)=l
*_i64(a,uint32(d))=l
r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0))
u=base.I32_div_s(s-t,int32(5))
*_i32(a,uint32(r+u))=l1
f=k
b:return f
c:return-11
}
func Fn36410(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,c,e,g,l,h,n,i,o,j,p,f,k,a int32
b=0
if uint32(l0)<uint32(l1){goto c
}
d:a=1
a:return a
c:c=l0
e:e=int32(*(*int8)(unsafe.Add(d,uint32(c))))
if 0<=e{f=1
goto b
}
if uint32(e)<=4294967200{goto f
}
if e== -1{a=b
goto a
}
j=c+1
if uint32(l1)<=uint32(j){a=b
goto a
}
p=int32(*(*uint8)(unsafe.Add(d,uint32(j))))
if uint32((p+1)&255)<162{a=b
goto a
}
f=2
b:k=f+c
if uint32(k)<uint32(l1){c=k
goto e
}
goto d
f:if e!= -114{a=b
goto a
}
g=c+1
if uint32(l1)<=uint32(g){a=b
goto a
}
l=int32(*(*uint8)(unsafe.Add(d,uint32(g))))
if uint32((l+79)&255)<240{a=b
goto a
}
h=c+2
if uint32(l1)<=uint32(h){a=b
goto a
}
n=int32(*(*uint8)(unsafe.Add(d,uint32(h))))
if uint32((n+1)&255)<162{a=b
goto a
}
i=c+3
if uint32(l1)<=uint32(i){a=b
goto a
}
o=int32(*(*uint8)(unsafe.Add(d,uint32(i))))
if uint32((o+1)&255)<162{a=b
goto a
}
f=4
goto b
}
func Fn36485(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,j,k,l,n,c,d,o,p,e,q,r,s,t,f,u int32
var g,v,w,x,y,h,z,A,B,b,C int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
if l0==0{goto e
}
f:l= *_i32(a,uint32(l0)+36)
if l0==0{goto g
}
n= *_i32(a,uint32(l0)+40)
c=n
h:d=l+1
o= *_i32(a,uint32(l0)+508)
p= *_i32(a,uint32(l0)+504)
e=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,c,d*16800,o)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if e==0{goto i
}
*_i32(a,uint32(l0)+36)=d
*_i32(a,uint32(l0)+40)=e
if l0==0{goto j
}
t= *_i32(a,uint32(l0)+36)
f=t
k:if l0==0{goto l
}
u= *_i32(a,uint32(l0)+40)
g=u+(f-1)*16800
m:v=Fn36490(m,l0,g,l1,l2,l3,l4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto n
}
if uint32(l3)<2{goto b
}
h= *_i32(a,uint32(l0)+4)
if base.B2i32(uint32(h)<6)&int32(base.Ui32(int32(54))>>(uint(h)%32))==0{goto b
}
z=1
*_u8(a,uint32(l0)+456)=uint8(z)
b:A=Fn36481(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=A
c:C=m.G0
m.G0=C+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:goto f
g:c=0
goto h
a:return 0
i:r=Fn36462(m,l0,17,9395550)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=r
goto c
j:f=0
goto k
l:g=0
goto m
n:x=Fn36462(m,l0,17,9387540)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=x
goto c
}
func Fn36580(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var h,i,a,j,k,C,D,E,F,c,l,d,n,o,p,e int32
var q,r,s,t,u,f,v,w,G,x,y,z,A,B,g int32
if l1!=0{goto a
}
g=0
b:return(g^int32(uint32(g)>>11))*32769
a:h=l1&3
i=0
if 4<=uint32(l1){goto c
}
t=l0
u=i
d:f=t
v=u
w=h
e:G=int32(*(*int8)(unsafe.Add(b,uint32(f))))
x=(v+G)*1025
y=int32(uint32(x)>>6)^x
z=1
A=w-z
if A!=0{f=f+z
v=y
w=A
goto e
}
B=y
f:g=B*9
goto b
c:a=l0
j=l1& -4
k=i
g:C=int32(*(*int8)(unsafe.Add(b,uint32(a+3))))
D=int32(*(*int8)(unsafe.Add(b,uint32(a+2))))
E=int32(*(*int8)(unsafe.Add(b,uint32(a+1))))
F=int32(*(*int8)(unsafe.Add(b,uint32(a))))
c=1025
l=(k+F)*c
d=6
n=(E+(int32(uint32(l)>>(uint(d)%32))^l))*c
o=(D+(int32(uint32(n)>>(uint(d)%32))^n))*c
p=(C+(int32(uint32(o)>>(uint(d)%32))^o))*c
e=int32(uint32(p)>>(uint(d)%32))^p
q=4
r=a+q
s=j-q
if s!=0{a=r
j=s
k=e
goto g
}
if h==0{B=e
goto f
}
t=r
u=e
goto d
}
func Fn36651(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,r,s,t,e,f,u,v,w,g,x,y,d,z,A,B int32
var C,h,D,E,F,i,j,G,H,I,k,J,K,l,L,N int32
var n,o,O,P,Q,p,R,S,T,q,U,V,b int32
c= -1
if l0==0{b=c
goto a
}
r= *_i32(a,uint32(l0)+260)
switch r-4{case 0,2:goto d
default:}
Fn36713(m,l0,8545051,0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
return-1
a:return b
d:if l1!=0{goto e
}
F=99
i= *_i32(a,uint32(l0)+820)
j=i+5
G=Fn36699(m,j,l0)
a=m.M
if G!=0{goto f
}
H= *_i32(a,uint32(l0)+812)
I= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(H+I))=uint8(F)
*_i32(a,uint32(l0)+828)=j
*_i32(a,uint32(l0)+824)=i+1
k=0
g:if k<0{b=c
goto a
}
J=Fn36709(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J<0{b=c
goto a
}
h:l= *_i32(a,uint32(l0)+320)
if l==0{goto c
}
L= *_i32(a,uint32(l))
if L==0{goto c
}
N=83
n= *_i32(a,uint32(l0)+820)
o=n+5
O=Fn36699(m,o,l0)
a=m.M
if O!=0{goto i
}
P= *_i32(a,uint32(l0)+812)
Q= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(P+Q))=uint8(N)
*_i32(a,uint32(l0)+828)=o
*_i32(a,uint32(l0)+824)=n+1
p=0
j:if p<0{b=c
goto a
}
R=Fn36709(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R<0{b=c
goto a
}
c:T= *_i32(a,uint32(l0)+260)
if T==6{goto k
}
q=1
l: *_i32(a,uint32(l0)+260)=q
U=Fn36714(m,l0)
a=m.M
V=m.ExcPending
if V==0{b=U>>31|1
goto a
}
b:return 0
e:t=102
e= *_i32(a,uint32(l0)+820)
f=e+5
u=Fn36699(m,f,l0)
a=m.M
if u!=0{goto m
}
v= *_i32(a,uint32(l0)+812)
w= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(v+w))=uint8(t)
*_i32(a,uint32(l0)+828)=f
*_i32(a,uint32(l0)+824)=e+1
g=0
n:if g<0{b=c
goto a
}
x= *_i32(a,uint32(l0)+828)
y=Fn37997(m,l1)
a=m.M
d=y+1
z=Fn36699(m,x+d,l0)
a=m.M
if z!=0{goto o
}
if d!=0{goto p
}
q:C= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=C+d
h=0
r:if h<0{b=c
goto a
}
D=Fn36709(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if 0<=D{goto h
}
b=c
goto a
m:g= -1
goto n
o:h= -1
goto r
p:A= *_i32(a,uint32(l0)+812)
B= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,A+B,l1,d)
goto q
f:k= -1
goto g
i:p= -1
goto j
k:q=5
goto l
}
func Fn36699(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,h,b,p,i,q,g,j,c,r,k,d,l,f,s,t int32
var u,v,n,w,x,o int32
e= *_i32(a,uint32(l1)+816)
if uint32(e)<uint32(l0){goto c
}
o=0
d:return o
c:h=e
e:b=h<<1
if 0<b{goto f
}
g:if uint32(b)<uint32(l0){g=e
goto a
}
if b<=0{g=e
goto a
}
p= *_i32(a,uint32(l1)+812)
i=Fn38025(m,p,b)
a=m.M
if i==0{goto h
}
*_i32(a,uint32(l1)+816)=b
*_i32(a,uint32(l1)+812)=i
return 0
f:if uint32(b)<uint32(l0){h=b
goto e
}
goto g
a:j=g
i:c=j- -8192
if 0<c{goto j
}
k:if uint32(c)<uint32(l0){goto b
}
if c<=0{goto b
}
r= *_i32(a,uint32(l1)+812)
k=Fn38025(m,r,c)
a=m.M
if k==0{goto b
}
*_i32(a,uint32(l1)+816)=c
*_i32(a,uint32(l1)+812)=k
return 0
h:q= *_i32(a,uint32(l1)+816)
g=q
goto a
j:if uint32(c)<uint32(l0){j=c
goto i
}
goto k
b:d=l1+884
l=9742989
f=Fn37997(m,l)
a=m.M
s=Fn36743(m,d,f)
a=m.M
if s!=0{goto l
}
m:o= -1
goto d
l:if f!=0{goto n
}
o:v= *_i32(a,uint32(d)+4)
n=v+f
*_i32(a,uint32(d)+4)=n
w= *_i32(a,uint32(d))
x=0
*_u8(a,uint32(w+n))=uint8(x)
goto m
n:t= *_i32(a,uint32(d))
u= *_i32(a,uint32(d)+4)
base.MemoryCopy(m,t+u,l,f)
goto o
}
func Fn36752(m*base.Module,l0 int32)int32{a:=m.M
var ac,p,b,ad,ae,c,af,z,J,K,A,L,q,N,O,B int32
var P,r,Q,C,D,R,s,S,T,e,d,f,k,ag,t,u int32
var E,F,U,G,V,W,H,l,n,o,g,h,i,v,w,X int32
var Y,I,Z,aa,ab,x,y,ah,ai,aj,ak,al,am,an,ao,j int32
_,_,_,_,_=ad,ai,aj,al,an
ac=m.G0
p=ac-16
m.G0=p
b=Fn38022(m,128)
a=m.M
if b==0{goto h
}
if l0==0{goto i
}
c=Fn17923(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
if c!=0{goto j
}
if l0&-8388608==167772160{goto k
}
if 0<=l0{goto g
}
al=Fn36871(m,l0&2147483647,b,128)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
j=b
a:m.G0=p+16
return j
h:j=27959216
goto a
i:ad=Fn36868(m,b,128,9033460,0)
a=m.M
ae=m.ExcPending
if ae==0{j=b
goto a
}
c:return 0
j:z=127
if(b^c)&3!=0{goto l
}
if c&3==0{goto m
}
J=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b))=uint8(J)
if J==0{goto n
}
K=1
A=b+K
L=126
q=c+K
if q&3==0{e=A
d=q
f=L
k=1
goto d
}
N=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(A))=uint8(N)
if N==0{g=A
h=q
i=L
goto b
}
O=2
B=b+O
P=125
r=c+O
if r&3==0{e=B
d=r
f=P
k=1
goto d
}
Q=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(B))=uint8(Q)
if Q==0{g=B
h=r
i=P
goto b
}
C=3
D=b+C
R=124
s=c+C
if s&C==0{e=D
d=s
f=R
k=1
goto d
}
S=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(D))=uint8(S)
if S==0{g=D
h=s
i=R
goto b
}
T=4
e=b+T
d=c+T
f=123
k=1
d:if k==0{x=e
y=d
goto e
}
ag=int32(*_u8(a,uint32(d)))
if ag==0{l=e
n=d
o=f
goto f
}
if uint32(f)<4{l=e
n=d
o=f
goto f
}
t=e
u=d
E=f
o:F= *_i32(a,uint32(u))
U= -2139062144
if(16843008-F|F)&U!=U{g=t
h=u
i=E
goto b
}
*_i32(a,uint32(t))=F
G=4
V=t+G
W=u+G
H=E-G
if 3<uint32(H){t=V
u=W
E=H
goto o
}
l=V
n=W
o=H
f:if o==0{x=l
y=n
goto e
}
g=l
h=n
i=o
b:v=g
w=h
X=i
p:Y=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(v))=uint8(Y)
if Y==0{x=v
y=w
goto e
}
I=1
Z=v+I
aa=w+I
ab=X-I
if ab!=0{v=Z
w=aa
X=ab
goto p
}
x=Z
y=aa
e:ah=0
*_u8(a,uint32(x))=uint8(ah)
ai=Fn37997(m,y)
a=m.M
j=b
goto a
l:l=b
n=c
o=z
goto f
m:e=b
d=c
f=z
k=1
goto d
n:g=b
h=c
i=z
goto b
g: *_i32(a,uint32(p))=l0
an=Fn36868(m,b,128,8442339,p)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
j=b
goto a
k:if l0&8388607!=1120{goto g
}
aj=Fn36868(m,b,128,8787765,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
j=b
goto a
}
func Fn36992(m*base.Module,l0 int32,l1 int32){a:=m.M
var ax,b,o,p,q,n,r,s,t int32
var ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN int64
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,u,e,v,f,w,c,x int64
var g,aX,y,z,A,B,h,C,aY,D,E,aZ,F,G,H,I int64
var J,K,L,N,a0,a1,O,P,Q,R,a2,S,T,a3,a4,U int64
var V,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj int64
var bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,W,i,X,j int64
var Y,d,Z,k,bw,aa,ab,ac,ad,l,ae,bx,af,ag,by,ah int64
var ai,aj,ak,al,am,an,ao,bz,bA,ap,aq,ar,as,bB,at,au int64
var bC,bD,av,aw,bE,bF int64
ax=m.G0
b=ax-896
m.G0=b
ay=int64(*_u8(a,uint32(l1+31)))
az=int64(*_u8(a,uint32(l1+30)))
aA=int64(*_u8(a,uint32(l1+29)))
aB=int64(*_u8(a,uint32(l1+6)))
aC=int64(*_u8(a,uint32(l1+5)))
aD=int64(*_u8(a,uint32(l1+4)))
aE=int64(*_u8(a,uint32(l1+9)))
aF=int64(*_u8(a,uint32(l1+8)))
aG=int64(*_u8(a,uint32(l1+7)))
aH=int64(*_u8(a,uint32(l1+12)))
aI=int64(*_u8(a,uint32(l1+11)))
aJ=int64(*_u8(a,uint32(l1+10)))
aK=int64(*_u8(a,uint32(l1+15)))
aL=int64(*_u8(a,uint32(l1+14)))
aM=int64(*_u8(a,uint32(l1+13)))
aN=int64(*_u8(a,uint32(l1+28)))
aO=int64(*_u8(a,uint32(l1+27)))
aP=int64(*_u8(a,uint32(l1+26)))
aQ=int64(*_u8(a,uint32(l1+25)))
aR=int64(*_u8(a,uint32(l1+24)))
aS=int64(*_u8(a,uint32(l1+23)))
aT=int64(*_u32(a,uint32(l1)))
aU=int64(*_u8(a,uint32(l1+21)))
aV=int64(*_u8(a,uint32(l1+20)))
aW=int64(*_u8(a,uint32(l1+22)))
u=int64(*_u32(a,uint32(l1+16)))
e=16777216
v=u+e
f=25
w=aU<<15|aV<<7|aW<<23+int64(uint64(v)>>(uint(f)%64))
c=33554432
x=w+c
g=4227858432
aX=w-x&g
*_u32(a,uint32(b+872))=uint32(aX)
y=13
z=5
A=21
B=aR<<(uint(y)%64)|aS<<(uint(z)%64)|aQ<<(uint(A)%64)
h=26
C=B+e
aY=B+int64(uint64(x)>>(uint(h)%64))-C&1040187392
*_u32(a,uint32(b+876))=uint32(aY)
D=aO<<12|aP<<4|aN<<20+int64(uint64(C)>>(uint(f)%64))
E=D+c
aZ=D-E&g
*_u32(a,uint32(b+880))=uint32(aZ)
F=10
G=2
H=18
I=19
J=aI<<11|aJ<<3|aH<<(uint(I)%64)
K=J+e
L=aL<<(uint(F)%64)|aM<<(uint(G)%64)|aK<<(uint(H)%64)+int64(uint64(K)>>(uint(f)%64))
N=L+c
a0=u-v&4261412864+int64(uint64(N)>>(uint(h)%64))
*_u32(a,uint32(b+868))=uint32(a0)
a1=L-N&g
*_u32(a,uint32(b+864))=uint32(a1)
O=aC<<14|aD<<6|aB<<22
P=O+e
Q=aF<<(uint(y)%64)|aG<<(uint(z)%64)|aE<<(uint(A)%64)+int64(uint64(P)>>(uint(f)%64))
R=Q+c
a2=Q-R&g
*_u32(a,uint32(b+856))=uint32(a2)
S=ay<<(uint(H)%64)&33292288|(az<<(uint(F)%64)|aA<<(uint(G)%64))
T=S+e
a3=S+int64(uint64(E)>>(uint(h)%64))-T&c
*_u32(a,uint32(b+884))=uint32(a3)
a4=int64(uint64(R)>>(uint(h)%64))+J-K&234881024
*_u32(a,uint32(b+860))=uint32(a4)
U=aT+int64(uint64(T)>>(uint(f)%64))*I
V=U+c
a5=O-P&2113929216+int64(uint64(V)>>(uint(h)%64))
*_u32(a,uint32(b+852))=uint32(a5)
a6=U-V&g
*_u32(a,uint32(b+848))=uint32(a6)
a7=int64(*_u8(a,uint32(l1+63)))
a8=int64(*_u8(a,uint32(l1+62)))
a9=int64(*_u8(a,uint32(l1+61)))
ba=int64(*_u8(a,uint32(l1+38)))
bb=int64(*_u8(a,uint32(l1+37)))
bc=int64(*_u8(a,uint32(l1+36)))
bd=int64(*_u8(a,uint32(l1+41)))
be=int64(*_u8(a,uint32(l1+40)))
bf=int64(*_u8(a,uint32(l1+39)))
bg=int64(*_u8(a,uint32(l1+44)))
bh=int64(*_u8(a,uint32(l1+43)))
bi=int64(*_u8(a,uint32(l1+42)))
bj=int64(*_u8(a,uint32(l1+47)))
bk=int64(*_u8(a,uint32(l1+46)))
bl=int64(*_u8(a,uint32(l1+45)))
bm=int64(*_u8(a,uint32(l1+60)))
bn=int64(*_u8(a,uint32(l1+59)))
bo=int64(*_u8(a,uint32(l1+58)))
bp=int64(*_u8(a,uint32(l1+57)))
bq=int64(*_u8(a,uint32(l1+56)))
br=int64(*_u8(a,uint32(l1+55)))
bs=int64(*_u32(a,uint32(l1+32)))
bt=int64(*_u8(a,uint32(l1+53)))
bu=int64(*_u8(a,uint32(l1+52)))
bv=int64(*_u8(a,uint32(l1+54)))
W=int64(*_u32(a,uint32(l1+48)))
i=16777216
X=W+i
j=25
Y=bt<<15|bu<<7|bv<<23+int64(uint64(X)>>(uint(j)%64))
d=33554432
Z=Y+d
k=4227858432
bw=Y-Z&k
*_u32(a,uint32(b+824))=uint32(bw)
aa=13
ab=5
ac=21
ad=bq<<(uint(aa)%64)|br<<(uint(ab)%64)|bp<<(uint(ac)%64)
l=26
ae=ad+i
bx=ad+int64(uint64(Z)>>(uint(l)%64))-ae&1040187392
*_u32(a,uint32(b+828))=uint32(bx)
af=bn<<12|bo<<4|bm<<20+int64(uint64(ae)>>(uint(j)%64))
ag=af+d
by=af-ag&k
*_u32(a,uint32(b+832))=uint32(by)
ah=10
ai=2
aj=18
ak=19
al=bh<<11|bi<<3|bg<<(uint(ak)%64)
am=al+i
an=bk<<(uint(ah)%64)|bl<<(uint(ai)%64)|bj<<(uint(aj)%64)+int64(uint64(am)>>(uint(j)%64))
ao=an+d
bz=W-X&4261412864+int64(uint64(ao)>>(uint(l)%64))
*_u32(a,uint32(b+820))=uint32(bz)
bA=an-ao&k
*_u32(a,uint32(b+816))=uint32(bA)
ap=bb<<14|bc<<6|ba<<22
aq=ap+i
ar=be<<(uint(aa)%64)|bf<<(uint(ab)%64)|bd<<(uint(ac)%64)+int64(uint64(aq)>>(uint(j)%64))
as=ar+d
bB=ar-as&k
*_u32(a,uint32(b+808))=uint32(bB)
at=a7<<(uint(aj)%64)&33292288|(a8<<(uint(ah)%64)|a9<<(uint(ai)%64))
au=at+i
bC=at+int64(uint64(ag)>>(uint(l)%64))-au&d
*_u32(a,uint32(b+836))=uint32(bC)
bD=int64(uint64(as)>>(uint(l)%64))+al-am&234881024
*_u32(a,uint32(b+812))=uint32(bD)
av=bs+int64(uint64(au)>>(uint(j)%64))*ak
aw=av+d
bE=ap-aq&2113929216+int64(uint64(aw)>>(uint(l)%64))
*_u32(a,uint32(b+804))=uint32(bE)
bF=av-aw&k
*_u32(a,uint32(b+800))=uint32(bF)
o=b+320
Fn36993(m,o,b+848)
a=m.M
p=b+160
Fn36993(m,p,b+800)
a=m.M
q=b+640
Fn36975(m,q,p)
a=m.M
n=b+480
Fn36971(m,n,o,q)
a=m.M
r=b+600
Fn36970(m,b,n,r)
a=m.M
s=b+520
t=b+560
Fn36970(m,b+40,s,t)
a=m.M
Fn36970(m,b+80,t,r)
a=m.M
Fn36970(m,b+120,n,s)
a=m.M
Fn36991(m,l0,b)
a=m.M
m.G0=b+896
return
}
func Fn37038(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,k,b,d,l,n,g,o,p,h,q,r,s,i,t,u int32
var v,e,f,w,x,y,z,A,B,C,j int32
c=0
k=m.G0
b=k-16
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=l1
*_u8(a,uint32(b)+7)=uint8(c)
if l2==c{goto a
}
if l2!=1{goto b
}
f=c
c:w=int32(*_u8(a,uint32(b)+7))
x= *_i32(a,uint32(b)+8)
y=int32(*_u8(a,uint32(x+f)))
z= *_i32(a,uint32(b)+12)
A=int32(*_u8(a,uint32(z+f)))
B=w|(y^A)
*_u8(a,uint32(b)+7)=uint8(B)
a:C=int32(*_u8(a,uint32(b)+7))
j=1
return int32(uint32(C-j)>>31)-j
b:d=c
d:l=int32(*_u8(a,uint32(b)+7))
n= *_i32(a,uint32(b)+8)
g=n+d
o=int32(*_u8(a,uint32(g)))
p= *_i32(a,uint32(b)+12)
h=p+d
q=int32(*_u8(a,uint32(h)))
r=l|(o^q)
*_u8(a,uint32(b)+7)=uint8(r)
s=int32(*_u8(a,uint32(b)+7))
i=1
t=int32(*_u8(a,uint32(g+i)))
u=int32(*_u8(a,uint32(h+i)))
v=s|(t^u)
*_u8(a,uint32(b)+7)=uint8(v)
e=d+2
if l2&-2!=e{d=e
goto d
}
if l2&1==0{goto a
}
f=e
goto c
}
func Fn37040(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,h,i,j,f,b,A,k,l,B,c,n,o,C,p,q int32
var D,r,s,g,t,u,d,v,w,E,x,y,z int32
e=0
if l1==e{goto a
}
h=l1&3
i=1
if 4<=uint32(l1){goto b
}
t=i
u=e
c:d=l0+u
v=t
w=h
d:E=int32(*_u8(a,uint32(d)))
x=v+E
*_u8(a,uint32(d))=uint8(x)
y=1
z=w-y
if z!=0{d=d+y
v=int32(uint32(x)>>8)
w=z
goto d
}
a:return
b:j=i
f=e
e:b=l0+f
A=int32(*_u8(a,uint32(b)))
k=j+A
*_u8(a,uint32(b))=uint8(k)
l=b+1
B=int32(*_u8(a,uint32(l)))
c=8
n=B+int32(uint32(k)>>(uint(c)%32))
*_u8(a,uint32(l))=uint8(n)
o=b+2
C=int32(*_u8(a,uint32(o)))
p=C+int32(uint32(n)>>(uint(c)%32))
*_u8(a,uint32(o))=uint8(p)
q=b+3
D=int32(*_u8(a,uint32(q)))
r=D+int32(uint32(p)>>(uint(c)%32))
*_u8(a,uint32(q))=uint8(r)
s=int32(uint32(r)>>(uint(c)%32))
g=f+4
if l1&-4!=g{j=s
f=g
goto e
}
if h==0{goto a
}
t=s
u=g
goto c
}
func Fn37382(m*base.Module,l0 int32){a:=m.M
var j,k,b,l,n,o,p,f,c,g,q,r,s,d,t,u int32
var v,w,e,h,x,i int32
j=int32(*_u8(a,uint32(l0)+5))
if j==1{goto a
}
b:b= *_i32(a,uint32(l0)+48)
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+48)=0
o=int32(*_u8(a,uint32(l0)+5))
if o!=1{goto e
}
f:p=int32(*_u8(a,uint32(l0)))
if p&8==0{goto g
}
e:f= *_i32(a,uint32(l0)+52)
if f!=0{goto h
}
i: *_i32(a,uint32(l0)+52)=0
r=int32(*_u8(a,uint32(l0)+5))
if r!=1{goto j
}
g:s=int32(*_u8(a,uint32(l0)))
if s&4==0{goto k
}
j:d= *_i32(a,uint32(l0)+56)
if d!=0{goto l
}
m: *_i32(a,uint32(l0)+56)=0
v=int32(*_u8(a,uint32(l0)+5))
if v!=1{goto n
}
k:w=int32(*_u8(a,uint32(l0)))
if w&128==0{goto o
}
n:e= *_i32(a,uint32(l0)+88)
if e!=0{goto p
}
i=0
q:Fn38023(m,i)
a=m.M
*_i32(a,uint32(l0)+88)=0
o:return
a:k=int32(*_u8(a,uint32(l0)))
if k&2==0{goto f
}
goto b
c:l= *_i32(a,uint32(b))
Fn38023(m,l)
a=m.M
n= *_i32(a,uint32(b)+12)
Fn38023(m,n)
a=m.M
Fn38023(m,b)
a=m.M
goto d
h:c=f
r:g= *_i32(a,uint32(c))
q= *_i32(a,uint32(c)+12)
Fn38023(m,q)
a=m.M
Fn38023(m,c)
a=m.M
if g!=0{c=g
goto r
}
goto i
l:t= *_i32(a,uint32(d))
Fn38023(m,t)
a=m.M
u= *_i32(a,uint32(d)+12)
Fn38023(m,u)
a=m.M
Fn38023(m,d)
a=m.M
goto m
p:h=Fn37997(m,e)
a=m.M
if h!=0{goto s
}
t:x= *_i32(a,uint32(l0)+88)
i=x
goto q
s:base.MemoryFill(m,e,int32(0),h)
goto t
}
func Fn37406(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,l,b,f,n,w,c,x,d,y,o,z,g,h,i,p int32
var q,r,j,s,k,t,A,B,u,v int32
if l0!=0{goto d
}
v=l1
e:return v
d:e=l0
f:l= *_i32(a,uint32(e))
if l!=0{e=l
goto f
}
if l1!=0{goto g
}
h:v=l0
goto e
g:b=l1
f=e
i:n= *_i32(a,uint32(b))
w=int32(*_u16(a,uint32(b)+8))
c=l0
j:x=int32(*_u16(a,uint32(c)+8))
if x!=w{goto a
}
d=int32(*_u16(a,uint32(c)+10))
y=int32(*_u16(a,uint32(b)+10))
if d!=y{goto a
}
o= *_i32(a,uint32(b)+12)
if d==0{goto b
}
z= *_i32(a,uint32(c)+12)
g=0
if d==g{k=g
goto c
}
h=z
i=o
p=d
k:q=int32(*_u8(a,uint32(h)))
r=int32(*_u8(a,uint32(i)))
if q==r{goto l
}
k=q-r
c:if k==0{goto b
}
a:t= *_i32(a,uint32(c))
if t!=0{c=t
goto j
}
*_i32(a,uint32(b))=0
*_i32(a,uint32(f))=b
u=b
m:if n!=0{b=n
f=u
goto i
}
goto h
b: *_i32(a,uint32(b))=0
A= *_i32(a,uint32(c)+4)
B= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+4)=A|B&768
Fn38023(m,o)
a=m.M
Fn38023(m,b)
a=m.M
u=f
goto m
l:j=1
s=p-j
if s!=0{h=h+j
i=i+j
p=s
goto k
}
k=g
goto c
}
func Fn37477(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,b,h,o,p,c,q,r,s,i,d,j,t,u,k,l int32
var v,e,w,f,g int32
var x,y int64
n=m.G0
b=n-144
m.G0=b
h= *_i32(a,uint32(l0)+24)
if h!=0{goto c
}
c= *_i32(a,uint32(l0)+28)
q= *_i32(a,uint32(c)+68)
if q<0{goto d
}
s=Fn37920(m,c)
a=m.M
i= *_i32(a,uint32(c)+56)
if s==0{d=i
goto a
}
Fn37921(m,c)
a=m.M
d=i
a:if d<0{goto e
}
j=d
f:t=Fn14066(m,j,b)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
k=t
h:if k<0{goto i
}
x= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l1))=x
y= *_i64(a,uint32(b)+88)
*_i64(a,uint32(l1)+8)=y
e=1
*_u8(a,uint32(l1)+16)=uint8(e)
w=3
*_u8(a,uint32(l0)+105)=uint8(w)
*_i64(a,uint32(l0)+96)=9
f= *_i32(a,uint32(b)+24)
*_u8(a,uint32(l1)+17)=uint8(base.B2i32(f&61440==32768))
*_i32(a,uint32(l0)+108)=int32(uint32(f)>>7)&e|f<<16^e
g=e
b:m.G0=b+144
return g
c:o=Fn14104(m,h,b)
a=m.M
p=m.ExcPending
if p==0{k=o
goto h
}
g:return 0
d:r= *_i32(a,uint32(c)+56)
d=r
goto a
e: *(*int32)(unsafe.Add(a,_consts[16]))=8
j= -1
goto f
i:l= *(*int32)(unsafe.Add(a,_consts[16]))
if l==44{goto j
}
if l0!=0{goto k
}
l:g=0
goto b
j:v=0
*_u8(a,uint32(l1)+16)=uint8(v)
g=1
goto b
k: *_i32(a,uint32(l0)+4)=l
*_i32(a,uint32(l0))=5
goto l
}
func Fn37599(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32)int32{a:=m.M
var e,c,n,b,f,g,o,p,h,i,q,j,r,k,l,s int32
var d int32
if l3==0{goto c
}
e= *_i32(a,uint32(l0))
if e==0{goto d
}
b=e
e:f=b+8
base.MemoryCopy(m,f,l3,int32(96))
g=1
*_u16(a,uint32(b)+104)=uint16(g)
*_i32(a,uint32(b))=0
o= *_i32(a,uint32(b)+12)
if o!=0{goto f
}
h=g
g: *_u8(a,uint32(b)+106)=uint8(h)
i=Fn37576(m,b+4,l1,33,f,l4)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if i!=0{d=i
goto b
}
j=0
r= *_i32(a,uint32(l4)+8)
k=r+65536
l= *_i32(a,uint32(l4)+4)
s= *_i32(a,uint32(l4))
if uint32(k)<=uint32(l+s){d=j
goto b
}
*_i32(a,uint32(l4))=k-l
d=j
b:return d
c:return 11
d:c=Fn37541(m,65664,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if c==0{goto h
}
*_i32(a,uint32(l0)+12)=23691
*_i32(a,uint32(l0)+8)=23692
*_i32(a,uint32(l0)+4)=23693
*_i32(a,uint32(l0))=c
*_i32(a,uint32(c)+4)=0
b=c
goto e
a:return 0
h:return 5
f:p= *_i32(a,uint32(b)+16)
h=base.B2i32(p==0)
goto g
}
func Fn37616(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,h,d,c,b,i,j,k,l,n,o,p,w,q,r,x int32
var s,y,t,e,z,A,B,u,f,v int32
g=0
h=l4& -4
if h!=0{d=0-l1
c=g
for{b=l3+c
i=int32(*_u8(a,uint32(b)))
if i&252!=72{}else{j=3
k=b+j
l=int32(*_u8(a,uint32(k)))
n=l&j
if n!=1{}else{if l2!=0{o=l1+c
}else{o=d
}
p=i<<24&50331648+o+l&252
w=n|p
*_u8(a,uint32(k))=uint8(w)
q=b+2
r=b+1
x=int32(*_u8(a,uint32(r)))
s=16
y=int32(*_u8(a,uint32(q)))
t=8
e=p+x<<(uint(s)%32)+y<<(uint(t)%32)
z=int32(uint32(e)>>(uint(t)%32))
*_u8(a,uint32(q))=uint8(z)
A=int32(uint32(e)>>(uint(s)%32))
*_u8(a,uint32(r))=uint8(A)
B=int32(uint32(e)>>24)&3|72
*_u8(a,uint32(b))=uint8(B)
}
}
u=4
f=c+u
if uint32(f)<uint32(h){d=d-u
c=f
continue
}
break
break
}
v=f
}else{v=g
}
return v
}
func Fn37680(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32)int32{a:=m.M
var e,b,k,c,l,n,o,f,g,d,p,h,q,r,i int32
var j,s int64
e= *_i32(a,uint32(l0))
if e==0{goto b
}
c=e
c:l=1
*_u8(a,uint32(c)+36)=uint8(l)
*_i32(a,uint32(c))=0
n= *_i32(a,uint32(l3)+4)
if n!=0{goto d
}
f=0
e:g=0
*_u8(a,uint32(c)+37)=uint8(base.B2i32(f==g))
d=c+8
p= *_i32(a,uint32(d))
if p==g{goto f
}
g:r= *_i32(a,uint32(l3))
*_i32(a,uint32(l4))=r
s= *_i64(a,uint32(l3)+4)
*_i64(a,uint32(l4)+4)=s
i=0
h:return i
b:b=Fn37541(m,136,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if b==0{goto i
}
*_i32(a,uint32(l0)+16)=23749
*_i32(a,uint32(l0)+4)=23750
*_i32(a,uint32(l0))=b
*_i32(a,uint32(b)+24)=0
j=0
*_i64(a,uint32(b)+16)=j
*_i64(a,uint32(b)+8)=j
c=b
goto c
a:return 0
i:return 5
d:o= *_i32(a,uint32(l3)+8)
f=o
goto e
f:h=Fn37541(m,28352,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(d))=h
if h==0{i=5
goto h
}
*_i32(a,uint32(d)+12)=23739
*_i32(a,uint32(d)+8)=23740
*_i32(a,uint32(d)+4)=23741
goto g
}
func Fn37843(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,i,f,j,k,l,g,h int32
if uint32(l0)<=254{if l0!=0{b= -1
}else{b=0
}
if 32<uint32((l0+1)&127){c=1
}else{c=b
}
return c
}
if uint32(l0&-65538)<=65533{d=int32(1)<<(uint(l0&7)%32)
e=l0>>8
i=int32(*_u8(a,uint32(e)+uint32(_consts[222])))
f=int32(uint32(l0)>>3)&31
j=int32(*_u8(a,uint32(i<<5|f)+uint32(_consts[222])))
if d&j!=0{return 0
}
k=int32(*_u8(a,uint32(e)+uint32(_consts[223])))
l=int32(*_u8(a,uint32(k<<5|f)+uint32(_consts[223])))
if d&l!=0{g=2
}else{g=1
}
return g
}
h=65534
if l0&h==h{return-1
}
if l0&-131072==131072{return 2
}
return base.B2i32(uint32(l0-917631)<4294967201)&base.B2i32(uint32(l0-917999)<4294967057)&base.B2i32(l0!=917505)
}
func Fn37866(m*base.Module,l0 float64)float64{k:=m.M
var A,i,j,B int32
var l,b,n,o,p,h,a,q,c,r,s,t,e,u,v,d float64
var w,x,y,f,z,g float64
A=m.G0
i=A-16
m.G0=i
j=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32))&2147483647
if uint32(j)<=1072243195{if uint32(j)<1044816030{g=float64(1)
}else{l=float64(1)
b=base.F64_mul(l0,l0)
n=base.F64_mul(b,float64(0.5))
o=base.F64_sub(l,n)
p=base.F64_mul(b,b)
g=base.F64_add(o,base.F64_add(base.F64_sub(base.F64_sub(l,o),n),base.F64_sub(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(2.480158728947673e-05)),float64(-0.001388888888887411))),float64(0.0416666666666666))),base.F64_mul(base.F64_mul(p,p),base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(-1.1359647557788195e-11)),float64(2.087572321298175e-09))),float64(-2.7557314351390663e-07))))),base.F64_mul(l0,float64(0)))))
}
}else{if 2146435072<=uint32(j){g=base.F64_sub(l0,l0)
}else{B=Fn37864(m,l0,i)
k=m.M
h= *(*float64)(unsafe.Add(k,uint32(i)+8))
a= *(*float64)(unsafe.Add(k,uint32(i)))
switch B&3-1{case 0:e=base.F64_mul(a,a)
u=base.F64_mul(a,e)
g=base.F64_neg(base.F64_sub(a,base.F64_add(base.F64_sub(base.F64_mul(e,base.F64_sub(base.F64_mul(h,float64(0.5)),base.F64_mul(u,base.F64_add(base.F64_mul(base.F64_mul(e,base.F64_mul(e,e)),base.F64_add(base.F64_mul(e,float64(1.58969099521155e-10)),float64(-2.5050760253406863e-08))),base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(2.7557313707070068e-06)),float64(-0.0001984126982985795))),float64(0.00833333333332249)))))),h),base.F64_mul(u,float64(0.16666666666666632)))))
case 1:v=float64(1)
d=base.F64_mul(a,a)
w=base.F64_mul(d,float64(0.5))
x=base.F64_sub(v,w)
y=base.F64_mul(d,d)
g=base.F64_neg(base.F64_add(x,base.F64_add(base.F64_sub(base.F64_sub(v,x),w),base.F64_sub(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(2.480158728947673e-05)),float64(-0.001388888888887411))),float64(0.0416666666666666))),base.F64_mul(base.F64_mul(y,y),base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(-1.1359647557788195e-11)),float64(2.087572321298175e-09))),float64(-2.7557314351390663e-07))))),base.F64_mul(a,h)))))
case 2:f=base.F64_mul(a,a)
z=base.F64_mul(a,f)
g=base.F64_sub(a,base.F64_add(base.F64_sub(base.F64_mul(f,base.F64_sub(base.F64_mul(h,float64(0.5)),base.F64_mul(z,base.F64_add(base.F64_mul(base.F64_mul(f,base.F64_mul(f,f)),base.F64_add(base.F64_mul(f,float64(1.58969099521155e-10)),float64(-2.5050760253406863e-08))),base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(f,float64(2.7557313707070068e-06)),float64(-0.0001984126982985795))),float64(0.00833333333332249)))))),h),base.F64_mul(z,float64(0.16666666666666632))))
default:q=float64(1)
c=base.F64_mul(a,a)
r=base.F64_mul(c,float64(0.5))
s=base.F64_sub(q,r)
t=base.F64_mul(c,c)
g=base.F64_add(s,base.F64_add(base.F64_sub(base.F64_sub(q,s),r),base.F64_sub(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(2.480158728947673e-05)),float64(-0.001388888888887411))),float64(0.0416666666666666))),base.F64_mul(base.F64_mul(t,t),base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(-1.1359647557788195e-11)),float64(2.087572321298175e-09))),float64(-2.7557314351390663e-07))))),base.F64_mul(a,h))))
}
}
}
m.G0=i+16
return g
}
func Fn37892(m*base.Module,l0 float64)float64{k:=m.M
var w,i,j,x int32
var d,h,a,e,l,n,b,o,p,q,f,r,s,c,t,u float64
var v,g float64
w=m.G0
i=w-16
m.G0=i
j=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32))&2147483647
if uint32(j)<=1072243195{if uint32(j)<1045430272{g=l0
}else{d=base.F64_mul(l0,l0)
g=base.F64_add(base.F64_mul(base.F64_mul(l0,d),base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(base.F64_mul(d,base.F64_mul(d,d)),base.F64_add(base.F64_mul(d,float64(1.58969099521155e-10)),float64(-2.5050760253406863e-08))),base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(2.7557313707070068e-06)),float64(-0.0001984126982985795))),float64(0.00833333333332249)))),float64(-0.16666666666666632))),l0)
}
}else{if 2146435072<=uint32(j){g=base.F64_sub(l0,l0)
}else{x=Fn37864(m,l0,i)
k=m.M
h= *(*float64)(unsafe.Add(k,uint32(i)+8))
a= *(*float64)(unsafe.Add(k,uint32(i)))
switch x&3-1{case 0:n=float64(1)
b=base.F64_mul(a,a)
o=base.F64_mul(b,float64(0.5))
p=base.F64_sub(n,o)
q=base.F64_mul(b,b)
g=base.F64_add(p,base.F64_add(base.F64_sub(base.F64_sub(n,p),o),base.F64_sub(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(2.480158728947673e-05)),float64(-0.001388888888887411))),float64(0.0416666666666666))),base.F64_mul(base.F64_mul(q,q),base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(-1.1359647557788195e-11)),float64(2.087572321298175e-09))),float64(-2.7557314351390663e-07))))),base.F64_mul(a,h))))
case 1:f=base.F64_mul(a,a)
r=base.F64_mul(a,f)
g=base.F64_neg(base.F64_sub(a,base.F64_add(base.F64_sub(base.F64_mul(f,base.F64_sub(base.F64_mul(h,float64(0.5)),base.F64_mul(r,base.F64_add(base.F64_mul(base.F64_mul(f,base.F64_mul(f,f)),base.F64_add(base.F64_mul(f,float64(1.58969099521155e-10)),float64(-2.5050760253406863e-08))),base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(f,float64(2.7557313707070068e-06)),float64(-0.0001984126982985795))),float64(0.00833333333332249)))))),h),base.F64_mul(r,float64(0.16666666666666632)))))
case 2:s=float64(1)
c=base.F64_mul(a,a)
t=base.F64_mul(c,float64(0.5))
u=base.F64_sub(s,t)
v=base.F64_mul(c,c)
g=base.F64_neg(base.F64_add(u,base.F64_add(base.F64_sub(base.F64_sub(s,u),t),base.F64_sub(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(2.480158728947673e-05)),float64(-0.001388888888887411))),float64(0.0416666666666666))),base.F64_mul(base.F64_mul(v,v),base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(-1.1359647557788195e-11)),float64(2.087572321298175e-09))),float64(-2.7557314351390663e-07))))),base.F64_mul(a,h)))))
default:e=base.F64_mul(a,a)
l=base.F64_mul(a,e)
g=base.F64_sub(a,base.F64_add(base.F64_sub(base.F64_mul(e,base.F64_sub(base.F64_mul(h,float64(0.5)),base.F64_mul(l,base.F64_add(base.F64_mul(base.F64_mul(e,base.F64_mul(e,e)),base.F64_add(base.F64_mul(e,float64(1.58969099521155e-10)),float64(-2.5050760253406863e-08))),base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(2.7557313707070068e-06)),float64(-0.0001984126982985795))),float64(0.00833333333332249)))))),h),base.F64_mul(l,float64(0.16666666666666632))))
}
}
}
m.G0=i+16
return g
}
func Fn37950(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,j,k,g,p,l,q,n,d,r,s,t,u,c,v,o int32
var h,w,x,y,z,e,b,f,A int32
_=s
i= *_i32(a,uint32(l2)+16)
if i!=0{goto c
}
j= *_i32(a,uint32(l2)+64)
*_i32(a,uint32(l2)+64)=j-1|j
k= *_i32(a,uint32(l2))
if k&8!=0{goto d
}
*_i64(a,uint32(l2)+4)=0
g= *_i32(a,uint32(l2)+40)
*_i32(a,uint32(l2)+24)=g
*_i32(a,uint32(l2)+20)=g
p= *_i32(a,uint32(l2)+44)
*_i32(a,uint32(l2)+16)=g+p
l=0
e:if l!=0{goto b
}
q= *_i32(a,uint32(l2)+16)
n=q
f:d= *_i32(a,uint32(l2)+20)
if uint32(n-d)<uint32(l1){goto g
}
u= *_i32(a,uint32(l2)+72)
if u<0{e=l0
b=l1
f=d
goto a
}
if l1==0{e=l0
b=l1
f=d
goto a
}
c=0
h:v=int32(*_u8(a,uint32(c+(l0+l1)-1)))
if v==10{goto i
}
o=c-1
if l1+o!=0{c=o
goto h
}
e=l0
b=l1
f=d
a:if b!=0{goto j
}
k:A= *_i32(a,uint32(l2)+20)
*_i32(a,uint32(l2)+20)=A+b
b:return
c:n=i
goto f
d: *_i32(a,uint32(l2))=k|32
l= -1
goto e
g:r= *_i32(a,uint32(l2)+32)
s=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,l2,l0,l1)
a=m.M
t=m.ExcPending
if t==0{return
}
l:return
i:h=l1+c
w= *_i32(a,uint32(l2)+32)
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,l2,l0,h)
a=m.M
y=m.ExcPending
if y!=0{goto l
}
if uint32(x)<uint32(h){goto b
}
z= *_i32(a,uint32(l2)+20)
e=l0+h
b=0-c
f=z
goto a
j:base.MemoryCopy(m,f,e,b)
goto k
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
