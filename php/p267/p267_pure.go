//go:build !arm64 && !amd64

package p267
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p266"
"math"
"unsafe"
)
func Fn135(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,f,S,k,T,p,g,l,U,q,V,W,r,h,s int32
var X,d,e,t,Y,n,u,v,Z,w,aa,x,y,z,i,A int32
var j,B,C,D,E,F,G,b,c,H,I,J,K,L,N,O int32
var P int32
var o,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+72)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=0
*_i64(a,uint32(f)+16)=o
*_i64(a,uint32(f)+8)=o
*_i64(a,uint32(f))=o
k=f+24
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
g= *_i32(a,uint32(l0)+24)
if g==p{goto a
}
l=f+56
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+q))
r=W
d:h= *_i32(a,uint32(r))
s=h+g<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=g&3
if z!=0{goto f
}
F=l
G=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=F
c=G
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
H=24
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=16
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=40
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=32
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=48
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=56
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a:return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=h
i:t=4
Y= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Y
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=aa
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:i=l
A=z
j=h
l:ab= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ab
ac= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ac
B=16
C=i+B
D=j+B
E=A-1
if E!=0{i=C
A=E
j=D
goto l
}
F=C
G=D
goto g
}
func Fn148(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=int32(*_u8(a,uint32(l0)+8))
if b!=8{goto a
}
c=int32(*_u8(a,uint32(l1)+8))
if c!=8{goto a
}
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+20)
f= *_i32(a,uint32(e)+96)
g= *_i32(a,uint32(l1))
h= *_i32(a,uint32(g)+20)
i= *_i32(a,uint32(h)+96)
if f==i{goto b
}
a:j=Fn13586(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
return j
b:Fn13870(m,2,8542614,0)
a=m.M
l=m.ExcPending
if l==0{return 1
}
c:return 0
}
func Fn153(m*base.Module,l0 int32){a:=m.M
var b,e,c,f,d,g,h,i,j int32
b= *_i32(a,uint32(l0-32))
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0-24))
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0-20))
if d!=0{goto g
}
b:h= *_i32(a,uint32(l0-16))
Fn373(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn13600(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
c:Fn369(m,b)
a=m.M
e=m.ExcPending
if e==0{goto d
}
a:return
e:Fn369(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto f
g:Fn369(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn165(m*base.Module)int32{a:=m.M
var b,d,e,f,c,g int32
b= *(*int32)(unsafe.Add(a,_consts[1]))
if b!=0{goto b
}
c:c= *(*int32)(unsafe.Add(a,_consts[2]))
if c!=0{goto d
}
e:return 0
b:Fn13313(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[1]))
Fn11459(m,e)
a=m.M
f=m.ExcPending
if f==0{*(*int32)(unsafe.Add(a,_consts[1]))=0
goto c
}
a:return 0
d:Fn378(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[2]))=0
goto e
}
func Fn170(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var b,A,B,C,D,d,h,i,E,F,G,H,I,J int32
var e,j,k,l,n,o,f,p,q,r,c,K,L,s,N,g int64
var O,P,t,u,v,w,x,y,z,Q int64
b=Fn368(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if l3!=0{goto b
}
d=0
*_i32(a,uint32(b)+212)=d
*_i64(a,uint32(b)+204)=4294967297
*_i64(a,uint32(b)+176)=l2
*_i32(a,uint32(b)+68)=d
*_i32(a,uint32(b)+56)=d
e=86400
j=base.I64_div_s(l2,e)
k=l2-j*e
l=k>>63
n=l&e+k
h=base.I32_wrap_i64(n)
i=60
E=base.I32_rem_u_s(h,i)
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(E)
F=base.I32_div_u_s(h,int32(3600))
o=base.I64_extend_i32_u(F)
*_i64(a,uint32(b)+24)=o
G=base.I32_div_s(base.I32_wrap_i64(o*4294963696+n),i)
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(G)
f=j+l
p=f+719468
if f< -719468{goto c
}
q=p
d:r=base.I64_div_s(q,int64(146097))
c=r*-146097+p
K=base.I64_div_u_s(c,int64(36524))
L=base.I64_div_u_s(c,int64(146096))
s=1460
N=base.I64_div_u_s(c,s)
g=c+K-(L+N)
O=base.I64_div_u_s(g,s)
P=base.I64_div_u_s(g,int64(36500))
t=base.I64_div_u_s(g,int64(365))
u=c-O+P+t*-365
v=u*5+2
if uint64(v)<1530{goto e
}
w= -9
f:x=153
y=base.I64_div_u_s(v,x)
z=w+y
*_i64(a,uint32(b)+8)=z
Q=base.I64_div_u_s(y*x+2,int64(5))
*_i64(a,uint32(b)+16)=u-Q+1
*_i64(a,uint32(b))=base.I64_extend_i32_u(base.B2i32(z<3))+(t+r*400)
g:H=Fn169(m,l0,l1,b,l3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn369(m,b)
a=m.M
J=m.ExcPending
if J==0{return H
}
a:return 0
b:B=Fn166(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+216)=3
*_i32(a,uint32(b)+64)=B
Fn391(m,b,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto g
c:q=f+573372
goto d
e:w=3
goto f
}
func Fn265(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,b,h,i,j,k,l,n int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(h)+56)
j=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn261(m,b-16,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d:n=m.G0
m.G0=n+32
return
b:base.Wasm_trap_unreachable()
for{}
c:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{goto d
}
a:return
}
func Fn276(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,c,g,h,d int32
e= *_i32(a,uint32(l0)+28)
if e!=0{Fn11501(m)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-12))
g=int32(*_u8(a,uint32(b-6)))
h=int32(*_u8(a,uint32(b-7)))
d=(g+h)&3
if c!=d{*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(c-d)
}else{}
return
}
func Fn361(m*base.Module,l0 int32){a:=m.M
var b,f,c,g,d,h,e,i,j int32
b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+16)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+32)
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+36)
if e!=0{goto i
}
b:Fn11415(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
c:Fn11415(m,b)
a=m.M
f=m.ExcPending
if f==0{goto d
}
a:return
e:Fn11415(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto f
g:Fn11415(m,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto h
i:Fn11415(m,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn370(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int64
var f,g,h int32
b= *_i64(a,uint32(l0)+176)
c= *_i64(a,uint32(l1)+176)
if b==c{goto a
}
if b<c{goto b
}
g=1
c:h=g
d:return h
a:d= *_i64(a,uint32(l0)+48)
e= *_i64(a,uint32(l1)+48)
if d==e{h=0
goto d
}
if d<e{goto e
}
f=1
f:return f
e:f= -1
goto f
b:g= -1
goto c
}
func Fn456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{a:=m.M
var c,d,e,b,h,i,j,k,f,g int32
if l1!=0{goto b
}
g= -1
c:return base.I64_extend_i32_s(g)
b:c= *_i32(a,uint32(l1)+36)
if c<0{goto d
}
e=c
e:b=Fn15558(m,l0,0,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto f
}
f= -1
g:g=f
goto c
d:d= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(l1)+36)=d
e=d
goto e
a:return 0
f:Fn15685(m,b,l1,l3,l2)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn15550(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=j
goto g
}
func Fn464(m*base.Module,l0 int32)int32{a:=m.M
var c,f,b,g,h,d,i,j,k,e int32
c=0
f=m.G0
b=f-16
m.G0=b
g= *(*int32)(unsafe.Add(a,_consts[4]))
h= *_i32(a,uint32(l0))
d=Fn11640(m,g,h,8805745,3,c,b)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=int32(*_u8(a,uint32(d)+8))
if j==6{k= *_i32(a,uint32(d))
e=k
}else{e=c
}
m.G0=b+16
return e
}
func Fn465(m*base.Module,l0 int32)int32{a:=m.M
var c,f,b,g,h,d,i,j,k,e int32
c=0
f=m.G0
b=f-16
m.G0=b
g= *(*int32)(unsafe.Add(a,_consts[4]))
h= *_i32(a,uint32(l0))
d=Fn11640(m,g,h,8396244,8,c,b)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=int32(*_u8(a,uint32(d)+8))
if j==6{k= *_i32(a,uint32(d))
e=k
}else{e=c
}
m.G0=b+16
return e
}
func Fn471(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,i,c int32
var j,k int64
_=h
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(f-8))
if b==0{goto b
}
if b==0{goto c
}
j= *_i64(a,uint32(b)+688)
k=base.I64_div_u_s(j,int64(1000000000))
c=base.I32_wrap_i64(k)
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(c)
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
e:return
b:g= *(*int32)(unsafe.Add(a,_consts[5]))
h=Fn11970(m,g,9019099,0)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
return
c:c=0
goto d
}
func Fn472(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,i int32
var j,k,c int64
_=h
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(f-8))
if b==0{goto b
}
if b==0{goto c
}
j= *_i64(a,uint32(b)+696)
k=base.I64_div_u_s(j,int64(1000000000))
c=k
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=c
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
e:return
b:g= *(*int32)(unsafe.Add(a,_consts[5]))
h=Fn11970(m,g,9019099,0)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
return
c:c=0
goto d
}
func Fn491(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,g,f int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
b:c= *_i32(a,uint32(l0)+4)
if c!=0{goto c
}
d:d=l0+8
e= *_i32(a,uint32(d)+8)
if e!=0{goto e
}
f:f= *_i32(a,uint32(d)+12)
if f!=0{goto g
}
h:return
a:Fn38023(m,b)
a=m.M
goto b
c:Fn38023(m,c)
a=m.M
goto d
e:Fn18735(m,e)
a=m.M
g=m.ExcPending
if g==0{goto f
}
return
g:Fn38023(m,f)
a=m.M
goto h
}
func Fn582(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,e,b,f,g,d,h,i,c int32
a=0
e=m.G0
b=e-4096
m.G0=b
f=Fn493(m,l0,l1,b,l2,a,a,a,a)
g=m.ExcPending
if g!=0{goto a
}
if f==0{c=a
goto b
}
d=Fn17250(m,b,l3)
h=m.ExcPending
if h!=0{goto a
}
if d!=0{c=d
goto b
}
Fn492(m)
i=m.ExcPending
if i!=0{goto a
}
c=0
b:m.G0=b+4096
return c
a:return 0
}
func Fn597(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,j,b,c,k,g,e,f,l,n,h,i,o,p int32
d=Fn18079(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=c+20
if b!=0{goto c
}
b:o=0
*_u8(a,uint32(g+b))=uint8(o)
Fn11570(m,l1,c)
a=m.M
p=m.ExcPending
if p==0{return
}
a:return
c:e=d
f=g
d:l=int32(*_u8(a,uint32(e)))
n=int32(*_u8(a,uint32(l)+uint32(_consts[6])))
*_u8(a,uint32(f))=uint8(n)
h=1
i=e+h
if uint32(i)<uint32(d+b){e=i
f=f+h
goto d
}
goto b
goto b
}
func Fn599(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,i,f,d,e,j,k,g,h,l,n int32
b=Fn37997(m,l0)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
if b!=0{goto c
}
a:l=0
*_u8(a,uint32(f+b))=uint8(l)
Fn11570(m,l1,c)
a=m.M
n=m.ExcPending
if n==0{return
}
b:return
c:d=l0
e=f
d:j=int32(*_u8(a,uint32(d)))
k=int32(*_u8(a,uint32(j)+uint32(_consts[6])))
*_u8(a,uint32(e))=uint8(k)
g=1
h=d+g
if uint32(h)<uint32(l0+b){d=h
e=e+g
goto d
}
goto a
goto a
}
func Fn672(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,g,e,c,f,a,h,i int32
d=65535
g=int32(*(*uint16)(unsafe.Add(b,uint32(l0)+104)))
e=g+1
if uint32(d)<=uint32(e){c=d
}else{c=e
}
if l1!=0{f=l1
}else{f=l0
}
a=Fn664(m,c<<3+56,f)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
if a!=0{i=0
*(*uint8)(unsafe.Add(b,uint32(a)+49))=uint8(i)
*(*uint16)(unsafe.Add(b,uint32(a)+50))=uint16(c)
*(*int64)(unsafe.Add(b,uint32(a)+24))=0
}else{}
return a
}
func Fn685(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,f,g,h,i,d,j int32
e=int32(*_u8(a,uint32(l1)))
if e!=0{b=l1+1
c=l0
f=e
for{*_u8(a,uint32(c))=uint8(f)
g=1
h=c+g
i=int32(*_u8(a,uint32(b)))
if i!=0{b=b+g
c=h
f=i
continue
}
break
break
}
d=h
}else{d=l0
}
j=0
*_u8(a,uint32(d))=uint8(j)
return d-l0
}
func Fn747(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g,h int32
var i int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f=int32(*_u8(a,uint32(b-72)))
if f==0{goto b
}
h= *_i32(a,uint32(b-68))
i= *_i64(a,uint32(h)+40)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=i
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:c=0
Fn13876(m,c,9048417,c)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return
}
func Fn753(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g,h,i int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f=int32(*_u8(a,uint32(b-72)))
if f==0{goto b
}
h= *_i32(a,uint32(b-68))
i= *_i32(a,uint32(h)+104)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(i)
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:c=0
Fn13876(m,c,9048417,c)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return
}
func Fn849(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,g,b,d,h,i,e int32
_=f
c= *(*int32)(unsafe.Add(a,_consts[7]))
if c!=0{goto c
}
d:e=0
*(*uint8)(unsafe.Add(a,_consts[8]))=uint8(e)
return e
c:f=Fn14995(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[7]))
if b!=0{goto e
}
f: *(*int32)(unsafe.Add(a,_consts[7]))=0
goto d
a:return 0
e:d= *_i32(a,uint32(b)+68)
if d!=0{goto g
}
b:Fn11415(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto f
g:Fn11415(m,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn1244(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,f,g,h,i,c,d int32
var j int64
e=m.G0
a=e-16
m.G0=a
f= *(*int32)(unsafe.Add(b,uint32(l0)))
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1+20
g= *(*int32)(unsafe.Add(b,uint32(l1)+16))
*(*int32)(unsafe.Add(b,uint32(a)+12))=g
j= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=j
h=Fn1291(m,f,a)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
m.G0=a+16
c= -1
if h==c{d=c
}else{d=0
}
return d
}
func Fn1305(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,d,e,j,c,f int32
g= *_i32(a,uint32(l1)+40)
if g==2{goto a
}
b:b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
d:return
a:h= *_i32(a,uint32(l1)+32)
Fn15509(m,h,l1)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l1)+40)=2
goto b
}
return
c:d= *_i32(a,uint32(b)+8)
e=2
j=int32(*_u8(a,uint32(b)+24))
if j==e{goto e
}
c=3
f:if uint32(c)<uint32(d){goto g
}
f=c
h: *_i32(a,uint32(b)+8)=f
goto d
e:c=e
goto f
g:f=d
goto h
}
func Fn1556(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,g,b,h,d,i,j,f int32
c=0
if l0==c{b=c
goto a
}
e= *_i32(a,uint32(l0))
if e==0{b=c
goto a
}
g= *_i32(a,uint32(e))
b=g
a:if b==0{goto b
}
d=Fn1557(m,l0,b)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
if d==0{goto d
}
*_i32(a,uint32(l1))=d
j= *_i32(a,uint32(d)+4)
if j&64!=0{goto e
}
f=262
f: *_i32(a,uint32(l1)+8)=f
return 0
b:Fn1428(m,11,1)
a=m.M
h=m.ExcPending
if h==0{return-1
}
c:return 0
d:return-1
e:f=6
goto f
}
func Fn1579(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,i,e,f,g,j,n,k,b,l,o,c int32
h=0
d= *_i32(a,uint32(l0)+16)
if l1==d{goto c
}
if d&1!=0{goto d
}
i=d
e:if i!=0{c=h
goto b
}
e= *_i32(a,uint32(l0)+8)
if e==l1{goto f
}
if e==0{goto g
}
if l1==0{goto h
}
f=e
g=l1
i:j=int32(*_u8(a,uint32(f)))
n=int32(*_u8(a,uint32(g)))
if j!=n{goto j
}
k=1
if j!=0{f=f+k
g=g+k
goto i
}
b=1
a:if b==0{c=h
goto b
}
l=1
o= *_i32(a,uint32(l0)+16)
if o!=0{c=l
goto b
}
*_i32(a,uint32(l0)+16)=l1
c=l
b:return c
c:return 1
d:i=0
goto e
f:b=1
goto a
g:b=0
goto a
h:b=0
goto a
j:b=0
goto a
}
func Fn1593(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,b,g,e int32
c=0
if l0==c{b=c
}else{d= *_i32(a,uint32(l0))
if d==0{b=c
}else{f= *_i32(a,uint32(d))
b=f
}
}
if b==0{Fn1428(m,11,1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return-1
}
e= *_i32(a,uint32(b)+4)
if e==14{*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=10
return 0
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
return 0
}
func Fn1664(m*base.Module,l0 int32)int32{a:=m.M
var k,c,d,e,f,g,l,h,i,j,n,b,o,p int32
k= *_i32(a,uint32(l0)+4)
if k==5{goto d
}
e:p= *_i32(a,uint32(l0)+12)
return p
d:c= *_i32(a,uint32(l0)+32)
d= *_i32(a,uint32(l0)+8)
if c==0{goto a
}
e= *_i32(a,uint32(c)+44)
if e==0{goto b
}
f= *_i32(a,uint32(e)+48)
if f==0{goto b
}
g=Fn15177(m,f,d)
a=m.M
if g!=0{b=g
goto c
}
b:l= *_i32(a,uint32(c)+40)
if l==1{goto a
}
h= *_i32(a,uint32(c)+48)
if h==0{goto a
}
i= *_i32(a,uint32(h)+48)
if i==0{goto a
}
j=Fn15177(m,i,d)
a=m.M
if j!=0{b=j
goto c
}
a:n=Fn15111(m,d)
a=m.M
b=n
c: *_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+12)=b
if b==0{goto f
}
o= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l0)+40)=o
g:goto e
f: *_i32(a,uint32(l0)+40)=0
goto g
}
func Fn1674(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,f,g,b,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+52)
g= *_i32(a,uint32(f)+8)
b=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto d
}
*_i32(a,uint32(l3)+8)=1
b:k=m.G0
m.G0=k+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:i= *_i32(a,uint32(l0))
Fn1735(m,b,l3,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn1684(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,e,d,f,g,h,i,j int32
var k,l int64
b= *_i32(a,uint32(l1)+20)
c= *_i32(a,uint32(l1)+16)
if c!=0{d=c
}else{e= *_i32(a,uint32(b)+12)
d=e
}
f= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+20)
k= *_i64(a,uint32(l1)+8)
i=Fn1772(m,b,d,f,g,h,l1,k)
a=m.M
j=m.ExcPending
if j!=0{return
}
*_i32(a,uint32(l1)+16)=i
l= *_i64(a,uint32(l1))
*_i64(a,uint32(l1)+8)=l+1
return
}
func Fn1760(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,f,S,o,k,T,p,g,l,U,q,V,W,r,h int32
var s,X,d,e,t,Y,n,u,v,Z,w,aa,x,y,z,i int32
var A,j,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+128)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=80
base.MemoryFill(m,f,int32(0),o)
*_i32(a,uint32(f)+72)=27974576
k=f+o
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
g= *_i32(a,uint32(l0)+24)
if g==p{goto a
}
l=f+112
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+q))
r=W
d:h= *_i32(a,uint32(r))
s=h+g<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=g&3
if z!=0{goto f
}
F=l
G=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=F
c=G
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
H=24
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=16
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=40
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=32
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=48
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=56
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a:return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=h
i:t=4
Y= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Y
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=aa
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:i=l
A=z
j=h
l:ab= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ab
ac= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ac
B=16
C=i+B
D=j+B
E=A-1
if E!=0{i=C
A=E
j=D
goto l
}
F=C
G=D
goto g
}
func Fn1949(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,c,a,g,h,i,j,d int32
var k,l,e int64
f=m.G0
c=16
a=f-c
m.G0=a
g=Fn13684(m,a,l0+c,l1+c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto b
}
d=0
c:m.G0=a+16
return d
a:return 0
b:i=int32(*(*uint8)(unsafe.Add(b,uint32(a)+8)))
if i==4{goto d
}
l=Fn13641(m,a,0)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
e=l
e:d=base.I32_wrap_i64(e)
goto c
d:k= *(*int64)(unsafe.Add(b,uint32(a)))
e=k
goto e
}
func Fn2066(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,b,f,g,h,i,j,k,c,l int32
if l1==0{goto b
}
b=l0-8
f= *_i32(a,uint32(b))
Fn1973(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h))
j=int32(*_u8(a,uint32(l1)+8))
if j==10{goto c
}
c=l1
d:Fn1955(m,i,c,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
b:d= *(*int32)(unsafe.Add(a,_consts[9]))
Fn1920(m,d,9029376,0)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
c:k= *_i32(a,uint32(l1))
c=k+8
goto d
}
func Fn2219(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var e,a,b,f,c,d int32
e=0
if l2==e{goto b
}
a=e
c:b=Fn11211(m,l0,l1+a,l2-a)
f=m.ExcPending
if f!=0{goto d
}
switch b+1{case 0:d=b
goto a
case 1:goto e
default:}
c=a+b
if uint32(c)<uint32(l2){a=c
goto c
}
d=c
a:return d
b:return 0
e:d=a
goto a
d:return 0
}
func Fn2236(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
e= *(*int32)(unsafe.Add(b,_consts[10]))
*(*int32)(unsafe.Add(b,uint32(a)+4))=e
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
f=Fn11538(m,d,9242667,a)
b=m.M
g=m.ExcPending
if g!=0{return
}
if f!= -1{*(*int32)(unsafe.Add(b,uint32(l1)+8))=3
}else{}
m.G0=a+16
return
}
func Fn2347(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var c,g,d,b,e,h,i,j,f int32
c= *_i32(a,uint32(l0))
g= *_i32(a,uint32(c)+16)
if l1&128==0{goto b
}
d=0
c:b=0
e=Fn8957(m,c+20,g,1,d,b,b,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn13803(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0))=e
j= *_i32(a,uint32(e)+4)
if j&64!=0{goto d
}
f=262
e: *_i32(a,uint32(l0)+8)=f
return 0
b:d=3
goto c
a:return 0
d:f=6
goto e
}
func Fn2479(m*base.Module,l0 int32){a:=m.M
var b,c,e,f,g,d,h,i,j int32
_,_=e,h
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
c:Fn11415(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
b:c= *_i32(a,uint32(l0)+32)
if c!=0{goto d
}
d=b
e:h=Fn11207(m,d,3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
goto c
d:e=Fn11217(m,b,l0+36,c)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0)+32)=0
g= *_i32(a,uint32(l0)+28)
d=g
goto e
}
a:return
}
func Fn2570(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn2638(m,l0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
h=Fn2571(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(b,uint32(a)+24))
m.T0[j].(func(*base.Module,int32))(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=h
d:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
goto d
}
func Fn2576(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn2638(m,l0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
h=Fn2577(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(b,uint32(a)+24))
m.T0[j].(func(*base.Module,int32))(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=h
d:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
goto d
}
func Fn2584(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn2638(m,l0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
h=Fn2585(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(b,uint32(a)+24))
m.T0[j].(func(*base.Module,int32))(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=h
d:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
goto d
}
func Fn2588(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn2638(m,l0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
h=Fn2589(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(b,uint32(a)+24))
m.T0[j].(func(*base.Module,int32))(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=h
d:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
goto d
}
func Fn2595(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn2638(m,l0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
h=Fn2596(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(b,uint32(a)+24))
m.T0[j].(func(*base.Module,int32))(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=h
d:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
goto d
}
func Fn2631(m*base.Module,l0 int32)int32{a:=m.M
var e,b,c,f,g,h,i,d int32
e= -1
b= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(b)+16)
if c<0{d=e
}else{f= *_i32(a,uint32(b)+8)
if f<=c{d=e
}else{g= *_i32(a,uint32(b)+4)
if g<=c{d=e
}else{h= *_i32(a,uint32(b))
i=int32(*_u8(a,uint32(h+c)))
*_i32(a,uint32(b)+16)=c+1
d=i
}
}
}
return d
}
func Fn2650(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,g,h,e,i,j,b int32
c=0
f= *_i32(a,uint32(l1))
d=m.T0[f].(func(*base.Module,int32)int32)(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d== -1{b=c
goto b
}
*_i32(a,uint32(l0))=d<<8
h= *_i32(a,uint32(l1))
e=m.T0[h].(func(*base.Module,int32)int32)(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if e== -1{b=c
goto b
}
j= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=j+e
b=1
b:return b
a:return 0
}
func Fn2664(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn2638(m,l0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
h=Fn2665(m,a,1)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(b,uint32(a)+24))
m.T0[j].(func(*base.Module,int32))(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=h
d:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
goto d
}
func Fn2670(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,c,f,g,h,i float64
d= *_f64(a,uint32(l2)+32)
b= *_f64(a,uint32(l1))
e= *_f64(a,uint32(l2))
c= *_f64(a,uint32(l1)+8)
f= *_f64(a,uint32(l2)+16)
*_f64(a,uint32(l0))=base.F64_add(d,base.F64_add(base.F64_mul(b,e),base.F64_mul(c,f)))
g= *_f64(a,uint32(l2)+40)
h= *_f64(a,uint32(l2)+8)
i= *_f64(a,uint32(l2)+24)
*_f64(a,uint32(l0)+8)=base.F64_add(g,base.F64_add(base.F64_mul(b,h),base.F64_mul(c,i)))
return 1
}
func Fn2677(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn2638(m,l0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
h=Fn2678(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(b,uint32(a)+24))
m.T0[j].(func(*base.Module,int32))(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=h
d:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
goto d
}
func Fn2679(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,c,g,h,i int32
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(b))=l1
Fn2709(m,4,9740302,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if l0==0{goto b
}
f= *_i32(a,uint32(l0)+184)
c=f
c:if c==0{goto d
}
Fn14365(m,c,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
b:c=0
goto c
d:Fn2709(m,3,9808257,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn37793(m,99)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn2687(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,c,d,a int32
b=0
if l0|l1|l2<b{return 1
}
if l0==0{a=b
}else{if l1==0{a=b
}else{if l2==0{a=b
}else{c=base.I32_div_u_s(int32(2147483647),l1)
if c<l0{a=1
}else{d=base.I32_div_u_s(c,l2)
a=base.B2i32(d<l0)
}
}
}
}
return a
}
func Fn2688(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn2638(m,l0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
h=Fn2689(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(b,uint32(a)+24))
m.T0[j].(func(*base.Module,int32))(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=h
d:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
goto d
}
func Fn2702(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn2638(m,l0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
h=Fn2700(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(b,uint32(a)+24))
m.T0[j].(func(*base.Module,int32))(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=h
d:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
goto d
}
func Fn2703(m*base.Module,l0 int32)int32{b:=m.M
var d,e,f,a,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
a=Fn2638(m,l0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto c
}
h=Fn2704(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(b,uint32(a)+24))
m.T0[j].(func(*base.Module,int32))(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
c=h
d:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
goto d
}
func Fn2772(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,f,S,k,T,o,g,l,U,p,V,W,q,h,r int32
var X,d,e,s,Y,n,t,u,Z,v,aa,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,ab int32
var P,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4- -64)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
P=0
*_i64(a,uint32(f)+8)=P
*_i64(a,uint32(f))=P
k=f+16
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
l=f+48
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+p))
q=W
d:h= *_i32(a,uint32(q))
r=h+g<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
y=g&3
if y!=0{goto f
}
E=l
F=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=E
c=F
h:ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(c))
*_i64(a,uint32(b))=af
G=24
ag= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ag
H=16
ah= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ah
I=40
ai= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ai
J=32
aj= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=aj
K=48
ak= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ak
L=56
al= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=al
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a:Fn14160(m,f)
a=m.M
ab=m.ExcPending
if ab==0{return k
}
b:return 0
c:q=l0+32
goto d
e:d=l
e=h
i:s=4
Y= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=Y
*_i32(a,uint32(d))=n
if u&65280!=0{goto j
}
k:v=12
aa= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=aa
w=16
x=e+w
if x!=r{d=d+w
e=x
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:i=l
z=y
j=h
l:ac= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ac
ad= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ad
A=16
B=i+A
C=j+A
D=z-1
if D!=0{i=B
z=D
j=C
goto l
}
E=B
F=C
goto g
}
func Fn2858(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h int32
c= *_i32(a,uint32(l1))
b=c^ -1
*_i32(a,uint32(l1))=b
d=int32(uint32(b)>>24)
*_u8(a,uint32(l0)+3)=uint8(d)
e=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(e)
f= *_i32(a,uint32(l1))
g=int32(uint32(f)>>8)
*_u8(a,uint32(l0)+1)=uint8(g)
h= *_i32(a,uint32(l1))
*_u8(a,uint32(l0))=uint8(h)
*_i32(a,uint32(l1))=0
return
}
func Fn2859(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h int32
c= *_i32(a,uint32(l1))
b=c^ -1
*_i32(a,uint32(l1))=b
d=int32(uint32(b)>>24)
*_u8(a,uint32(l0))=uint8(d)
e=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+1)=uint8(e)
f= *_i32(a,uint32(l1))
g=int32(uint32(f)>>8)
*_u8(a,uint32(l0)+2)=uint8(g)
h= *_i32(a,uint32(l1))
*_u8(a,uint32(l0)+3)=uint8(h)
*_i32(a,uint32(l1))=0
return
}
func Fn2929(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i64(a,uint32(l0)+32)=0
*_i64(a,uint32(l0)+24)=81985529216486895
*_i64(a,uint32(l0)+16)= -81985529216486896
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
return
}
func Fn2937(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i64(a,uint32(l0)+32)=0
*_i64(a,uint32(l0)+24)=6620516960021240235
*_i64(a,uint32(l0)+16)= -7276294671082564993
*_i64(a,uint32(l0)+8)= -6534734903820487822
*_i64(a,uint32(l0))= -4942790177982912921
return
}
func Fn2941(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i64(a,uint32(l0)+32)=0
*_i64(a,uint32(l0)+24)= -4685344894838272089
*_i64(a,uint32(l0)+16)=7518782744944446257
*_i64(a,uint32(l0)+8)= -644479594506691305
*_i64(a,uint32(l0))=3926247204440088280
return
}
func Fn2957(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var c,d,f,g,e,b int32
if l1!=101{b= -1
}else{c= *_i32(a,uint32(l0)+4)
d=Fn3001(m,l0,l2,9325861)
a=m.M
if d!=0{b=d
}else{f= *_i32(a,uint32(c)+204)
g= *_i32(a,uint32(c)+200)
if uint32(int32(uint32(g)>>3))<=uint32(f){e= -2000
}else{e=0
}
b=e
}
}
return b
}
func Fn3122(m*base.Module,l0 int32)int32{a:=m.M
var R,S,d,T,o,k,U,p,g,l,V,q,W,X,r,h int32
var s,Y,e,f,t,Z,n,u,v,aa,w,ab,x,y,z,i int32
var A,j,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var Q,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(R-int32(uint32(S^-1)>>30)&1)<<4- -64)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
Q=0
*_i64(a,uint32(d)+8)=Q
*_i64(a,uint32(d))=Q
if d!=0{goto d
}
o=27981276
e: *_i64(a,uint32(o))=0
k=d+16
Fn13598(m,k,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
g= *_i32(a,uint32(l0)+24)
if g==p{goto a
}
l=d+48
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[0]))
X= *_i32(a,uint32(W+q))
r=X
f:h= *_i32(a,uint32(r))
s=h+g<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto g
}
z=g&3
if z!=0{goto h
}
F=l
G=h
i:if uint32((g-1)&268435455)<3{goto a
}
b=F
c=G
j:ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(c))
*_i64(a,uint32(b))=af
H=24
ag= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ag
I=16
ah= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ah
J=40
ai= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ai
K=32
aj= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=aj
L=48
ak= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=ak
N=56
al= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=al
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto j
}
a:return k
b:return 0
d:o=d
goto e
c:r=l0+32
goto f
g:e=l
f=h
k:t=4
Z= *_i32(a,uint32(f+t))
n= *_i32(a,uint32(f))
u=8
v= *_i32(a,uint32(f+u))
*_i32(a,uint32(e+u))=v
*_i32(a,uint32(e+t))=Z
*_i32(a,uint32(e))=n
if v&65280!=0{goto l
}
m:w=12
ab= *_i32(a,uint32(f+w))
*_i32(a,uint32(e+w))=ab
x=16
y=f+x
if y!=s{e=e+x
f=y
goto k
}
goto a
l:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto m
h:i=l
A=z
j=h
n:ac= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ac
ad= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ad
B=16
C=i+B
D=j+B
E=A-1
if E!=0{i=C
A=E
j=D
goto n
}
F=C
G=D
goto i
}
func Fn3131(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
var h int64
_,_,_=b,e,f
b=27981296
c=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
d=1
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(d)
e=27981288
h= *(*int64)(unsafe.Add(a,_consts[12]))
*(*int64)(unsafe.Add(a,_consts[12]))=0
f=Fn3130(m,l0,l0+16)
a=m.M
g=m.ExcPending
if g!=0{return
}
*(*int64)(unsafe.Add(a,_consts[12]))=h
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(c)
return
}
func Fn3146(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+64)
f= *_i32(a,uint32(e)+24)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+112)
m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn13803(m,l0+96)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+104)=0
k=m.G0
m.G0=k+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn3158(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
_,_=c,f
if l2!=0{goto a
}
e= *_i32(a,uint32(l1))
b= *_i32(a,uint32(e-8))
if b==0{goto b
}
h= *_i32(a,uint32(b))
*_i32(a,uint32(b))=h+1
return b
a:c=Fn11970(m,0,9029974,0)
a=m.M
d=m.ExcPending
if d==0{return 0
}
c:return 0
b:f=Fn11970(m,0,9036580,0)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return 0
}
func Fn3159(m*base.Module,l0 int32){a:=m.M
var c,b,e,d,f,g,h int32
c=l0-8
b= *_i32(a,uint32(c))
if b!=0{goto b
}
c:return
b:e= *_i32(a,uint32(b))
d=e-1
*_i32(a,uint32(b))=d
if d==0{goto d
}
g= *_i32(a,uint32(b)+4)
if g&-1008!=0{goto a
}
Fn13207(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
a: *_i32(a,uint32(c))=0
goto c
d:Fn13596(m,b)
a=m.M
f=m.ExcPending
if f==0{goto a
}
e:return
}
func Fn3225(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
var h int64
_,_,_=b,e,f
b=27981296
c=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
d=1
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(d)
e=27981288
h= *(*int64)(unsafe.Add(a,_consts[12]))
*(*int64)(unsafe.Add(a,_consts[12]))=0
f=Fn3224(m,l0,l0+16)
a=m.M
g=m.ExcPending
if g!=0{return
}
*(*int64)(unsafe.Add(a,_consts[12]))=h
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(c)
return
}
func Fn3240(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
var h int64
_,_,_=b,e,f
b=27981296
c=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
d=1
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(d)
e=27981288
h= *(*int64)(unsafe.Add(a,_consts[12]))
*(*int64)(unsafe.Add(a,_consts[12]))=0
f=Fn3239(m,l0,l0+16)
a=m.M
g=m.ExcPending
if g!=0{return
}
*(*int64)(unsafe.Add(a,_consts[12]))=h
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(c)
return
}
func Fn3245(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,f,S,T,k,U,o,g,l,V,p,W,X,q,h int32
var r,Y,d,e,s,Z,n,t,u,aa,v,ab,w,x,y,i int32
var z,j,A,B,C,D,E,F,b,c,G,H,I,J,K,L int32
var N,O int32
var P,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4- -64)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
P=0
*_i64(a,uint32(f)+8)=P
*_i64(a,uint32(f))=P
Fn3226(m,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
k=f+16
Fn13598(m,k,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto b
}
l=f+48
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[0]))
X= *_i32(a,uint32(W+p))
q=X
d:h= *_i32(a,uint32(q))
r=h+g<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto e
}
y=g&3
if y!=0{goto f
}
E=l
F=h
g:if uint32((g-1)&268435455)<3{goto b
}
b=E
c=F
h:ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(c))
*_i64(a,uint32(b))=af
G=24
ag= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ag
H=16
ah= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ah
I=40
ai= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ai
J=32
aj= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=aj
K=48
ak= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ak
L=56
al= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=al
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
b:return k
a:return 0
c:q=l0+32
goto d
e:d=l
e=h
i:s=4
Z= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=Z
*_i32(a,uint32(d))=n
if u&65280!=0{goto j
}
k:v=12
ab= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=ab
w=16
x=e+w
if x!=r{d=d+w
e=x
goto i
}
goto b
j:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto k
f:i=l
z=y
j=h
l:ac= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ac
ad= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ad
A=16
B=i+A
C=j+A
D=z-1
if D!=0{i=B
z=D
j=C
goto l
}
E=B
F=C
goto g
}
func Fn3265(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,a,f,c,d,g,h int32
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
Fn34894(m,l0,l1,l2,a+12)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
c= -1
b:d=c+1
g=Fn34897(m,l0)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!= -1{c=d
goto b
}
m.G0=a+16
return d
a:return 0
}
func Fn3375(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f int32
var g int64
_,_=c,e
c=27981296
d=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
b=1
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(b)
e=27981288
g= *(*int64)(unsafe.Add(a,_consts[12]))
*(*int64)(unsafe.Add(a,_consts[12]))=0
Fn3373(m,l0,l0+16,b)
a=m.M
f=m.ExcPending
if f!=0{return
}
*(*int64)(unsafe.Add(a,_consts[12]))=g
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(d)
return
}
func Fn3394(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
var h int64
_,_,_=b,e,f
b=27981296
c=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
d=1
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(d)
e=27981288
h= *(*int64)(unsafe.Add(a,_consts[12]))
*(*int64)(unsafe.Add(a,_consts[12]))=0
f=Fn3393(m,l0,l0+16)
a=m.M
g=m.ExcPending
if g!=0{return
}
*(*int64)(unsafe.Add(a,_consts[12]))=h
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(c)
return
}
func Fn3415(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
var h int64
_,_,_=b,e,f
b=27981296
c=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
d=1
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(d)
e=27981288
h= *(*int64)(unsafe.Add(a,_consts[12]))
*(*int64)(unsafe.Add(a,_consts[12]))=0
f=Fn3414(m,l0,l0+16)
a=m.M
g=m.ExcPending
if g!=0{return
}
*(*int64)(unsafe.Add(a,_consts[12]))=h
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(c)
return
}
func Fn3490(m*base.Module,l0 int32)int32{a:=m.M
var R,S,d,T,k,U,o,g,l,V,p,W,X,q,h,r int32
var Y,e,f,s,Z,n,t,u,aa,v,ab,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,P int32
var Q,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(R-int32(uint32(S^-1)>>30)&1)<<4- -64)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
Q=0
*_i64(a,uint32(d)+8)=Q
*_i64(a,uint32(d))=Q
k=d+16
Fn13598(m,k,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
l=d+48
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[0]))
X= *_i32(a,uint32(W+p))
q=X
d:h= *_i32(a,uint32(q))
r=h+g<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto e
}
y=g&3
if y!=0{goto f
}
E=l
F=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=E
c=F
h:ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(c))
*_i64(a,uint32(b))=af
G=24
ag= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ag
H=16
ah= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ah
I=40
ai= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ai
J=32
aj= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=aj
K=48
ak= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ak
L=56
al= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=al
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a:if d!=0{goto i
}
P=27981276
j: *_i64(a,uint32(P))=0
return k
b:return 0
c:q=l0+32
goto d
e:e=l
f=h
k:s=4
Z= *_i32(a,uint32(f+s))
n= *_i32(a,uint32(f))
t=8
u= *_i32(a,uint32(f+t))
*_i32(a,uint32(e+t))=u
*_i32(a,uint32(e+s))=Z
*_i32(a,uint32(e))=n
if u&65280!=0{goto l
}
m:v=12
ab= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=ab
w=16
x=f+w
if x!=r{e=e+w
f=x
goto k
}
goto a
l:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto m
f:i=l
z=y
j=h
n:ac= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ac
ad= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ad
A=16
B=i+A
C=j+A
D=z-1
if D!=0{i=B
z=D
j=C
goto n
}
E=B
F=C
goto g
i:P=d
goto j
}
func Fn3536(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
var h int64
_,_,_=b,e,f
b=27981296
c=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
d=1
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(d)
e=27981288
h= *(*int64)(unsafe.Add(a,_consts[12]))
*(*int64)(unsafe.Add(a,_consts[12]))=0
f=Fn3537(m,l0,l0+16)
a=m.M
g=m.ExcPending
if g!=0{return
}
*(*int64)(unsafe.Add(a,_consts[12]))=h
*(*uint8)(unsafe.Add(a,_consts[11]))=uint8(c)
return
}
func Fn3616(m*base.Module,l0 int32,l1 int32){b:=m.M
var f,a,g,h,i,c,d,e int32
f=m.G0
a=f-16
m.G0=a
Fn3096(m,0)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn3572(m,l0,a+12)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h== -1{goto b
}
c= *(*int32)(unsafe.Add(b,uint32(a)+12))
if base.B2i32(uint32(c)<160)&base.B2i32(uint32(c-127)<4294967201)!=0{goto c
}
d=2
d:e=d
e: *(*int32)(unsafe.Add(b,uint32(l1)+8))=e
m.G0=a+16
return
a:return
b:e=1
goto e
c:d=3
goto d
}
func Fn3764(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,c,d int32
if uint32(l3)<17{goto b
}
e= *_i32(a,uint32(l0)+4)
b=Fn3779(m,e,l3+1)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
*_i32(a,uint32(l1))=b
if b!=0{c=b
goto a
}
return 2
a:if l3!=0{goto d
}
e:d=0
*_u8(a,uint32(c+l3))=uint8(d)
return d
b:c=l1
goto a
c:return 0
d:base.MemoryCopy(m,c,l2,l3)
goto e
}
func Fn3770(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,i,b,j,k,c,l,n int32
if l0==0{goto b
}
d= *_i32(a,uint32(l0))
e=Fn3760(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0))=e
g= *_i32(a,uint32(l0)+4)
h=Fn3778(m,g,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+4)=h
b= *_i32(a,uint32(l0)+8)
if b!=0{goto c
}
c=0
d: *_i32(a,uint32(l0)+8)=c
l=Fn4330(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return l
b:return 0
a:return 0
c:j=Fn4330(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=j
goto d
}
func Fn3778(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,l,c,n,o,d int32
if l0==0{goto b
}
e= *_i32(a,uint32(l0))
f=Fn3775(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0))=f
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
c=0
d: *_i32(a,uint32(l0)+4)=c
if l1!=0{goto e
}
d=l0
f:return d
b:return 0
a:return 0
c:h= *_i32(a,uint32(b))
i=Fn3760(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b))=i
k=Fn4330(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=k
goto d
e:n=Fn4330(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
goto f
}
func Fn3789(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,e,f,d int32
c=0
if l0==c{d=c
goto a
}
a=Fn3779(m,l1,l3+1)
b=m.M
e=m.ExcPending
if e!=0{goto b
}
if a==0{d=c
goto a
}
if l3!=0{goto c
}
d:f=0
*(*uint8)(unsafe.Add(b,uint32(a+l3)))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(l0)+4))=l3
*(*int32)(unsafe.Add(b,uint32(l0)))=a
d=a
a:return d
b:return 0
c:base.MemoryCopy(m,a,l2,l3)
goto d
}
func Fn3930(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,c,f,g,h int32
var i,j int64
d=m.G0
b=d-16
m.G0=b
i= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(b)+8)=i
j= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(b))=j
e= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(e)+88)
Fn3941(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn3790(m,b+8,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn3790(m,b,c)
a=m.M
h=m.ExcPending
if h==0{m.G0=b+16
return 0
}
a:return 0
}
func Fn3941(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,c,h,i,j,k,l,n int32
_,_=h,k
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(b)+80)
c= *_i32(a,uint32(g)+8)
if c!=0{goto b
}
c:j= *_i32(a,uint32(b)+84)
k=Fn3782(m,j,l0)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
n=m.G0
m.G0=n+32
return
a:base.Wasm_trap_unreachable()
for{}
b:h=m.T0[c].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i=m.ExcPending
if i==0{goto c
}
d:return
}
func Fn4135(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,g,a,h,i,j int32
if l0!=0{goto b
}
f=Fn4329(m,1,152)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
a=f
c:if a!=0{goto d
}
e:return 0
b:c= *(*int32)(unsafe.Add(b,uint32(l0)+84))
d=Fn3780(m,c,152)
b=m.M
e=m.ExcPending
if e==0{a=d
goto c
}
a:return 0
d:h=Fn3931(m,a,l0,3081,3082,3083,1,2)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto f
}
Fn3933(m,a)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
goto e
f:return a
}
func Fn4164(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,b,i,j,k,l int32
c= *_i32(a,uint32(l0)+32)
d= *_i32(a,uint32(c)+28)
if d!=0{goto b
}
b=c
c:i=int32(*_u8(a,uint32(b)+44))
if i&2!=0{goto d
}
a:return
b:e= *_i32(a,uint32(l0)+44)
f= *_i32(a,uint32(d))
Fn3912(m,e,f,8)
a=m.M
g=m.ExcPending
if g==0{h= *_i32(a,uint32(l0)+32)
b=h
goto c
}
e:return
d:j= *_i32(a,uint32(l0)+44)
k= *_i32(a,uint32(b)+4)
Fn3912(m,j,k,10)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
goto a
goto a
}
func Fn4205(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int32
b=int32(*_u8(a,uint32(l1)))
switch b-33{case 0: *_i32(a,uint32(l0))=3133
return l1+1
default: *_i32(a,uint32(l0))=3130
return l1
case 14: *_i32(a,uint32(l0))=3132
return l1+1
}
}
func Fn4228(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,c int32
var g int64
d=int32(*_u8(a,uint32(l0)+128))
if d!=0{e= *_i32(a,uint32(l0)+32)
c=e
}else{f= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=f
b= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b))=l1
g= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(b)+8)=g
c=b
}
*_i32(a,uint32(l0))=3157
*_i32(a,uint32(c)+40)=2
return l1
}
func Fn4353(m*base.Module){a:=m.M
var c,d,e,f,g,h,i,j,b,k,l int32
_,_=c,g
c=28081432
d= *(*int32)(unsafe.Add(a,_consts[13]))
e=Fn3784(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[13]))=e
g=28081436
h= *(*int32)(unsafe.Add(a,_consts[14]))
i=Fn4337(m,h,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[14]))=i
b= *(*int32)(unsafe.Add(a,_consts[15]))
if b!=0{goto b
}
c:return
a:return
b:k=Fn4330(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[15]))=k
goto c
}
func Fn4472(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,h,d,e,f,b int32
if l1==0{goto a
}
c= *_i32(a,uint32(l1)+16)
if c!=0{goto c
}
d=2
e= *_i32(a,uint32(l1)+20)
if e&d!=0{b=d
goto b
}
f=4
if e&f!=0{b=f
goto b
}
a:b=1
b:return b
c:if l0==0{goto a
}
g=int32(*_u8(a,uint32(l0)))
h=int32(*_u8(a,uint32(c+g)))
return h
}
func Fn4631(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,c,g,h,i,j int32
_=h
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b=0
*_i32(a,uint32(l0)+56)=b
*_i32(a,uint32(l0)+28)=b
c= *_i32(a,uint32(l0)+20)
if c!=0{goto b
}
c:j=m.G0
m.G0=j+32
return 0
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0)+24)
h=m.T0[c].(func(*base.Module,int32)int32)(m,g)
a=m.M
i=m.ExcPending
if i==0{goto c
}
return 0
}
func Fn4761(m*base.Module,l0 int32)int32{c:=m.M
var d,a,b,f,e int32
d= *(*int32)(unsafe.Add(c,_consts[16]))
if d==0{goto a
}
a=d
b=27819700
b:f= *(*int32)(unsafe.Add(c,uint32(a)))
if f==l0{goto c
}
e= *(*int32)(unsafe.Add(c,uint32(b)))
if e!=0{a=e
b=b+4
goto b
}
return 0
a:return 0
c:return a
}
func Fn4826(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,d,h,i,j int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b=g-16
c= *_i32(a,uint32(b))
if c==0{goto c
}
if c!=0{}
d:i= *_i32(a,uint32(b))
Fn36532(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
c:d=0
Fn13876(m,d,9058008,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
goto d
}
func Fn4827(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,d,i,j,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
h= *_i32(a,uint32(l0)+16)
b=h-16
c= *_i32(a,uint32(b))
if c==0{goto c
}
if c!=0{}
j= *_i32(a,uint32(b))
k=Fn36476(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto d
}
e=3
e: *_i32(a,uint32(l1)+8)=e
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
c:d=0
Fn13876(m,d,9058008,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
d:e=2
goto e
}
func Fn4857(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,c,d,h,i,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-16))
if c==0{goto b
}
if c!=0{}
i=int32(*_u8(a,uint32(b-12)))
if i!=0{goto c
}
e=2
d: *_i32(a,uint32(l1)+8)=e
return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:d=0
Fn13876(m,d,9058008,d)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
return
c:e=3
goto d
}
func Fn4876(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var f,g,b,h,i,j,k,d int32
var e,l,n,c int64
_=h
f= *_i32(a,uint32(l0))
if l3<=0{c=0
}else{if uint64(l3)<2592001{c=l3
}else{g=m.G0
b=g-16
m.G0=b
*_i64(a,uint32(b)+8)=0
e=1000000000
h=Fn37745(m,0,e,b+8)
a=m.M
l= *_i64(a,uint32(b)+8)
n=base.I64_div_u_s(l,e)
m.G0=b+16
c=n+l3
}
}
i= *_i32(a,uint32(l1)+16)
j=Fn36563(m,f,l1+20,i,c)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
if j==1{d= -1
}else{d=0
}
return d
}
func Fn4919(m*base.Module,l0 int32)int32{a:=m.M
var n,Q,R,f,S,o,T,p,g,k,U,q,V,W,r,h int32
var s,X,d,e,t,Y,l,u,v,Z,w,aa,x,y,z,i int32
var A,j,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
n=1
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
f=Fn11470(m,n,(Q-int32(uint32(R^-1)>>30)&n)<<4+24736)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=f+24688
Fn13598(m,o,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(f)+uint32(_consts[17]))=p
g= *_i32(a,uint32(l0)+24)
if g==p{goto a
}
k=f+24720
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+q))
r=W
d:h= *_i32(a,uint32(r))
s=h+g<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=g&3
if z!=0{goto f
}
F=k
G=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=F
c=G
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
H=24
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=16
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=40
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=32
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=48
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=56
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a: *_i32(a,uint32(f)+uint32(_consts[18]))=27984288
return o
b:return 0
c:r=l0+32
goto d
e:d=k
e=h
i:t=4
Y= *_i32(a,uint32(e+t))
l= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Y
*_i32(a,uint32(d))=l
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=aa
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:Z= *_i32(a,uint32(l))
*_i32(a,uint32(l))=Z+1
goto k
f:i=k
A=z
j=h
l:ab= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ab
ac= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ac
B=16
C=i+B
D=j+B
E=A-1
if E!=0{i=C
A=E
j=D
goto l
}
F=C
G=D
goto g
}
func Fn5088(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
var g int64
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+8
e=Fn11538(m,d,8805266,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
if e!= -1{g= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,_consts[19]))=g
*(*int32)(unsafe.Add(b,uint32(l1)+8))=3
}else{}
m.G0=a+16
return
}
func Fn5106(m*base.Module,l0 int32){a:=m.M
var b,e,f,g,h,c,i,d,j,k int32
b= *_i32(a,uint32(l0))
if b==0{goto b
}
e= *_i32(a,uint32(b)+4)
f= *_i32(a,uint32(e)+48)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,b,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto b
}
c=0
Fn10898(m,c,2,8490892,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:d= *_i32(a,uint32(l0)+4)
if d!=0{goto d
}
c:Fn11415(m,l0)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
d:Fn11415(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto c
goto c
}
func Fn5282(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,b,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if f==1{goto c
}
d:b= *(*int32)(unsafe.Add(a,_consts[21]))
if b!=0{goto e
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:Fn5288(m)
a=m.M
g=m.ExcPending
if g==0{goto d
}
f:return
e:m.T0[b].(func(*base.Module,int32))(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto f
}
goto a
goto a
}
func Fn5486(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p int32
var q int64
_,_=h,l
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c-8))
e= *_i32(a,uint32(d)+4)
if l1!=0{goto b
}
c:j= *_i32(a,uint32(e)+36)
k= *_i32(a,uint32(l0)+104)
q= *_i64(a,uint32(k)+8)
l=Fn13312(m,j,q)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn13803(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn11415(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
b:f= *_i32(a,uint32(b)+16)
g= *_i32(a,uint32(b)+20)
h=Fn36689(m,f,g)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return 0
}
func Fn5497(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,b,n,o,f,g,h,p,i,d,j,c,q,e,r int32
var s int32
k= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(k))
b=Fn36649(m,l,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto c
}
o= *_i32(a,uint32(b)+28)
f=o
d:g=base.B2i32(f==1)
if g==0{goto e
}
f:Fn36628(m,b)
a=m.M
s=m.ExcPending
if s==0{return g
}
a:return 0
c:f=7
goto d
e:h=0
if b==h{goto g
}
p= *_i32(a,uint32(b)+28)
i=p
h:d=0
if b==d{e=d
goto b
}
j=b+132
i:c= *_i32(a,uint32(j))
if c==0{e=d
goto b
}
q=int32(*_i8(a,uint32(c)+4))
if 67!=q{j=c
goto i
}
e=c+5
b:Fn5482(m,l1,h,i,e,0,9124182,646)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto f
g:i=7
goto h
}
func Fn5702(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,c,f,j,g,a,h,i,d int32
e= -1
if 5<uint32(l1){d=e
}else{if int32(1)<<(uint(l1)%32)&46==0{d=e
}else{c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if c==0{a= -1
}else{f= *(*int32)(unsafe.Add(b,uint32(c)+672))
if f== -1{j= *(*int32)(unsafe.Add(b,uint32(c)+332))
g=j
}else{g=f
}
a=g
}
if l2==0{}else{if a== -1{}else{*(*int32)(unsafe.Add(b,uint32(l2)))=a
}
}
h= -1
if a==h{i=h
}else{i=0
}
d=i
}
}
return d
}
func Fn5770(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,c,f,g,b,h,i,j,k,l int32
_=i
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
c= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(c)+20)
g= *_i32(a,uint32(f))
b= *_i32(a,uint32(c-g))
if b==0{goto b
}
k=int32(*_u16(a,uint32(b)+268))
l=k|16
*_u16(a,uint32(b)+268)=uint16(l)
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:h= *(*int32)(unsafe.Add(a,_consts[22]))
i=Fn11991(m,h,0,8520894,0)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
return
}
func Fn5905(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,h,i,d,b int32
c= -1
e= *_i32(a,uint32(l0)+216)
if e!=0{b=c
goto a
}
f=int32(*_u8(a,uint32(l0)+269))
if f&1!=0{b=c
goto a
}
g= *_i32(a,uint32(l0))
h=Fn13309(m,27992512,g)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h!=0{b=c
goto a
}
*(*int64)(unsafe.Add(a,_consts[23]))=0
d=0
*(*int32)(unsafe.Add(a,_consts[24]))=d
b=d
a:return b
b:return 0
}
func Fn6259(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h int32
_=f
c=int32(*_u8(a,uint32(l0)+24))
if c==8{goto b
}
c:e= *(*int32)(unsafe.Add(a,_consts[25]))
f=Fn11970(m,e,8421528,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:Fn6470(m,l0,l1,b,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
if b!=0{goto d
}
goto c
a:return
}
func Fn6260(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h int32
_=f
c=int32(*_u8(a,uint32(l0)+24))
if c==8{goto b
}
c:e= *(*int32)(unsafe.Add(a,_consts[25]))
f=Fn11970(m,e,8421528,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:Fn6471(m,l0,l1,b,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
if b!=0{goto d
}
goto c
a:return
}
func Fn6276(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h int32
_=f
c=int32(*_u8(a,uint32(l0)+24))
if c==8{goto b
}
c:e= *(*int32)(unsafe.Add(a,_consts[25]))
f=Fn11970(m,e,8421528,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:Fn6472(m,l0,l1,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
if b!=0{goto d
}
goto c
a:return
}
func Fn6277(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h int32
_=f
c=int32(*_u8(a,uint32(l0)+24))
if c==8{goto b
}
c:e= *(*int32)(unsafe.Add(a,_consts[25]))
f=Fn11970(m,e,8421528,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:Fn6473(m,l0,l1,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
if b!=0{goto d
}
goto c
a:return
}
func Fn6605(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,e,b,f,g,h,i,d int32
c=Fn13251(m,l0,l1,l2)
a=m.M
if c!=0{goto b
}
c:return
b:e=int32(*_u8(a,uint32(c)+8))
if e==6{goto d
}
h=Fn13655(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
d=h
a: *_i32(a,uint32(l3))=d
goto c
d:b= *_i32(a,uint32(c))
f=int32(*_u8(a,uint32(b)+4))
if f&64!=0{d=b
goto a
}
g= *_i32(a,uint32(b))
*_i32(a,uint32(b))=g+1
d=b
goto a
e:return
}
func Fn7506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var g,a,h,c,d,e,i,f int32
g=m.G0
a=g-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l1
h= *(*int32)(unsafe.Add(b,uint32(l1)+4))
if h&64!=0{c=6
}else{c=262
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
d=0
e=Fn7516(m,l0,a,l2,d,d)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
m.G0=a+16
if e==28089064{f=28089048
}else{f=e
}
return f
}
func Fn7586(m*base.Module){a:=m.M
var b,c,d,e,f int32
b=0
*(*int32)(unsafe.Add(a,_consts[26]))=b
*(*int32)(unsafe.Add(a,_consts[27]))=b
*(*int32)(unsafe.Add(a,_consts[28]))=b
c= *(*int32)(unsafe.Add(a,_consts[29]))
if c!=0{goto a
}
b:return
a:Fn13313(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[29]))
Fn11415(m,e)
a=m.M
f=m.ExcPending
if f==0{*(*int32)(unsafe.Add(a,_consts[29]))=0
goto b
}
c:return
}
func Fn7624(m*base.Module,l0 int32){a:=m.M
var b,f,g,e,h,i,j,c,k,l int32
var d int64
b=Fn11434(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0))
d= *_i64(a,uint32(g))
*_i64(a,uint32(b))=d
*_i32(a,uint32(l0))=b
e=base.I32_wrap_i64(d)
if e!=0{goto b
}
c=base.I32_wrap_i64(int64(uint64(d)>>32))
c:if c!=0{goto d
}
e:return
a:return
b:h=Fn11471(m,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b))=h
j= *_i32(a,uint32(b)+4)
c=j
goto c
d:k=Fn11471(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+4)=k
goto e
}
func Fn7641(m*base.Module,l0 int32){a:=m.M
var b,c,f,d,g,h,e,i,j int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+4)
if c!=0{goto d
}
e:d= *_i32(a,uint32(b))
if d!=0{goto f
}
b:h= *_i32(a,uint32(b)+8)
if h!=1{goto c
}
e= *_i32(a,uint32(b)+12)
if e==0{goto c
}
Fn11415(m,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c:Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
d:Fn11415(m,c)
a=m.M
f=m.ExcPending
if f==0{goto e
}
a:return
f:Fn11415(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn7655(m*base.Module,l0 int32){a:=m.M
var b,c,d,f,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+4)
if c!=0{Fn38023(m,c)
a=m.M
}else{}
d= *_i32(a,uint32(b))
if d!=0{Fn38023(m,d)
a=m.M
}else{}
f= *_i32(a,uint32(b)+8)
if f!=1{}else{e= *_i32(a,uint32(b)+12)
if e==0{}else{Fn38023(m,e)
a=m.M
}
}
Fn38023(m,b)
a=m.M
return
}
func Fn7680(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b))
if c!=0{goto a
}
b:d= *_i32(a,uint32(b)+4)
if d!=0{goto c
}
d:e= *_i32(a,uint32(b)+24)
if e!=0{goto e
}
f:Fn38023(m,b)
a=m.M
return
a:Fn38023(m,c)
a=m.M
goto b
c:Fn38023(m,d)
a=m.M
goto d
e:Fn13313(m,e)
a=m.M
f=m.ExcPending
if f==0{g= *_i32(a,uint32(b)+24)
Fn38023(m,g)
a=m.M
goto f
}
return
}
func Fn7878(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,c,g,h,i int32
_=g
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b= *(*int32)(unsafe.Add(a,_consts[30]))
if b==0{goto a
}
c= *_i32(a,uint32(b+20))
if c==0{goto a
}
g=m.T0[c].(func(*base.Module)int32)(m)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=m.G0
m.G0=i+32
return 0
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn8016(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,e,f,g,h,i,c int32
var j int64
d=m.G0
a=d-16
m.G0=a
e=Fn8017(m,l1,a+8,a+12)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
j=int64(*(*uint32)(unsafe.Add(b,uint32(a)+12)))
g= *(*int32)(unsafe.Add(b,uint32(a)+8))
h=Fn36965(m,l0+20,j,g)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
c=base.B2i32(h!=0)
c:m.G0=a+16
return c
a:return 0
b:c=1
goto c
}
func Fn8048(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
e=Fn11538(m,d,8391991,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=a+16
return
a:return
c:g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn8049(m,0,g,h)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn8112(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g int32
var h int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(b-4128))
if f==0{goto b
}
h= *_i64(a,uint32(b-4120))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=h
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:c=0
Fn13876(m,c,9022530,c)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return
}
func Fn8113(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g,h int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(b-4128))
if f==0{goto b
}
h= *_i32(a,uint32(b))
*_i32(a,uint32(b))=h+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=b
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:c=0
Fn13876(m,c,9022530,c)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return
}
func Fn8131(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
e=Fn11538(m,d,9240643,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=a+16
return
a:return
c:g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn8132(m,g-4168,h)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn8272(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
e=Fn11538(m,d,8391991,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=a+16
return
a:return
c:g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn8273(m,g-32,h)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn8275(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,f,g,c,h int32
if l2!=0{goto b
}
b=Fn11443(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn13459(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c= *_i32(a,uint32(l1))
h= *_i32(a,uint32(c))
*_i32(a,uint32(c))=h+1
*_i32(a,uint32(b)+64)=23407120
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=c
return b
b:d=0
Fn13876(m,d,8989971,d)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn8291(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,e,b,f,g,h,i,j,d,k int32
_=g
c= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(c)+16)
b=Fn11836(m,c+20,e,l1,l2,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn13286(m,l3,b,l4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=int32(*_u8(a,uint32(b)+4))
if i&64!=0{goto b
}
j= *_i32(a,uint32(b))
d=j-1
*_i32(a,uint32(b))=d
if d!=0{goto b
}
Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return
a:return
}
func Fn8394(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g int32
var h int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(b-56))
if f== -1{goto b
}
h=int64(*_u32(a,uint32(b-24)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=h
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:c=0
Fn13876(m,c,9057933,c)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return
}
func Fn8396(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g int32
var h int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(b-56))
if f== -1{goto b
}
h= *_i64(a,uint32(b-48))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=h
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:c=0
Fn13876(m,c,9057933,c)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return
}
func Fn8398(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g int32
var h int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(b-56))
if f== -1{goto b
}
h= *_i64(a,uint32(b-40))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=h
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:c=0
Fn13876(m,c,9057933,c)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return
}
func Fn8409(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g int32
var h int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(b-56))
if f== -1{goto b
}
h= *_i64(a,uint32(b+-64))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=h
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:c=0
Fn13876(m,c,9057933,c)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return
}
func Fn8413(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,c,h,d int32
var i int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(b-56))
if g== -1{goto b
}
i= *_i64(a,uint32(b-48))
if i&65536==0{goto c
}
d=3
d: *_i32(a,uint32(l1)+8)=d
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
b:c=0
Fn13876(m,c,9057933,c)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
return
c:d=2
goto d
}
func Fn8460(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,f,S,o,k,T,p,g,l,U,q,V,W,r,h int32
var s,X,d,e,t,Y,n,u,v,Z,w,aa,x,y,z,i int32
var A,j,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+176)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=128
base.MemoryFill(m,f,int32(0),o)
*_i32(a,uint32(f)+72)= -1
k=f+o
Fn13598(m,k,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
g= *_i32(a,uint32(l0)+24)
if g==p{goto a
}
l=f+160
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[0]))
W= *_i32(a,uint32(V+q))
r=W
d:h= *_i32(a,uint32(r))
s=h+g<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=g&3
if z!=0{goto f
}
F=l
G=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=F
c=G
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
H=24
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=16
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=40
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=32
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=48
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=56
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O= -64
P=c-O
if P!=s{b=b-O
c=P
goto h
}
a:return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=h
i:t=4
Y= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Y
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=aa
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto k
f:i=l
A=z
j=h
l:ab= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ab
ac= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ac
B=16
C=i+B
D=j+B
E=A-1
if E!=0{i=C
A=E
j=D
goto l
}
F=C
G=D
goto g
}
func Fn8464(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,c,i,j,k,l,n int32
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+48)
g= *_i32(a,uint32(b-88))
h= *_i32(a,uint32(b-84))
c= *_i32(a,uint32(g+h*40))
i= *_i32(a,uint32(c)+64)
j= *_i32(a,uint32(i)+8)
k=m.T0[j].(func(*base.Module,int32)int32)(m,c)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
n=m.G0
m.G0=n+32
return k
}
}
func Fn8680(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,j,k,c,f,l,n,g,h,o,p,b,i,q int32
if l1==0{goto d
}
d= *_i32(a,uint32(l1)+16)
if d==4{goto e
}
c=d
f:if c==3{goto g
}
g=c
h:if g!=2{goto c
}
h=2
o=Fn13678(m,l1+20,h,8746113,h)
a=m.M
if o!=0{goto c
}
b=1
a: *_u8(a,uint32(l2+l3))=uint8(b)
switch l5-2{case 0,6:goto b
case 1,2,3,4,5:goto i
default:}
if l5==64{goto b
}
i:if b!=0{goto b
}
i=0
Fn10898(m,i,8192,9043727,i)
a=m.M
q=m.ExcPending
if q!=0{goto j
}
b:return 0
d:b=0
goto a
e:e=4
j=Fn13678(m,l1+20,e,8879606,e)
a=m.M
if j!=0{k= *_i32(a,uint32(l1)+16)
c=k
goto f
}
b=1
goto a
c:p=Fn37968(m,l1+20)
a=m.M
b=base.B2i32(p!=0)
goto a
g:f=3
l=Fn13678(m,l1+20,f,8578816,f)
a=m.M
if l!=0{n= *_i32(a,uint32(l1)+16)
g=n
goto h
}
b=1
goto a
j:return 0
}
func Fn8681(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,j,k,c,f,l,n,g,h,o,p,b,i,q int32
if l1==0{goto d
}
d= *_i32(a,uint32(l1)+16)
if d==4{goto e
}
c=d
f:if c==3{goto g
}
g=c
h:if g!=2{goto c
}
h=2
o=Fn13678(m,l1+20,h,8746113,h)
a=m.M
if o!=0{goto c
}
b=1
a: *_u8(a,uint32(l2+l3))=uint8(b)
switch l5-2{case 0,6:goto b
case 1,2,3,4,5:goto i
default:}
if l5==64{goto b
}
i:if b==0{goto b
}
i=0
Fn10898(m,i,8192,9043504,i)
a=m.M
q=m.ExcPending
if q!=0{goto j
}
b:return 0
d:b=0
goto a
e:e=4
j=Fn13678(m,l1+20,e,8879606,e)
a=m.M
if j!=0{k= *_i32(a,uint32(l1)+16)
c=k
goto f
}
b=1
goto a
c:p=Fn37968(m,l1+20)
a=m.M
b=base.B2i32(p!=0)
goto a
g:f=3
l=Fn13678(m,l1+20,f,8578816,f)
a=m.M
if l!=0{n= *_i32(a,uint32(l1)+16)
g=n
goto h
}
b=1
goto a
j:return 0
}
func Fn8682(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,j,k,c,f,l,n,g,h,o,p,b,i,q int32
if l1==0{goto d
}
d= *_i32(a,uint32(l1)+16)
if d==4{goto e
}
c=d
f:if c==3{goto g
}
g=c
h:if g!=2{goto c
}
h=2
o=Fn13678(m,l1+20,h,8746113,h)
a=m.M
if o!=0{goto c
}
b=1
a: *_u8(a,uint32(l2+l3))=uint8(b)
switch l5-2{case 0,6:goto b
case 1,2,3,4,5:goto i
default:}
if l5==64{goto b
}
i:if b!=0{goto b
}
i=0
Fn10898(m,i,8192,9043686,i)
a=m.M
q=m.ExcPending
if q!=0{goto j
}
b:return 0
d:b=0
goto a
e:e=4
j=Fn13678(m,l1+20,e,8879606,e)
a=m.M
if j!=0{k= *_i32(a,uint32(l1)+16)
c=k
goto f
}
b=1
goto a
c:p=Fn37968(m,l1+20)
a=m.M
b=base.B2i32(p!=0)
goto a
g:f=3
l=Fn13678(m,l1+20,f,8578816,f)
a=m.M
if l!=0{n= *_i32(a,uint32(l1)+16)
g=n
goto h
}
b=1
goto a
j:return 0
}
func Fn8684(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,j,k,c,f,l,n,g,h,o,p,b,i,q int32
if l1==0{goto d
}
d= *_i32(a,uint32(l1)+16)
if d==4{goto e
}
c=d
f:if c==3{goto g
}
g=c
h:if g!=2{goto c
}
h=2
o=Fn13678(m,l1+20,h,8746113,h)
a=m.M
if o!=0{goto c
}
b=1
a: *_u8(a,uint32(l2+l3))=uint8(b)
switch l5-2{case 0,6:goto b
case 1,2,3,4,5:goto i
default:}
if l5==64{goto b
}
i:if b!=0{goto b
}
i=0
Fn10898(m,i,8192,9043461,i)
a=m.M
q=m.ExcPending
if q!=0{goto j
}
b:return 0
d:b=0
goto a
e:e=4
j=Fn13678(m,l1+20,e,8879606,e)
a=m.M
if j!=0{k= *_i32(a,uint32(l1)+16)
c=k
goto f
}
b=1
goto a
c:p=Fn37968(m,l1+20)
a=m.M
b=base.B2i32(p!=0)
goto a
g:f=3
l=Fn13678(m,l1+20,f,8578816,f)
a=m.M
if l!=0{n= *_i32(a,uint32(l1)+16)
g=n
goto h
}
b=1
goto a
j:return 0
}
func Fn8757(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,f,g,b,c int32
switch l5-1{case 0:c=0
goto a
default:case 3:goto b
}
c= -1
a:return c
b:d=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if d!=0{goto c
}
d:f=Fn13814(m,l1+20,28001584)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
if f!=0{goto f
}
b= -1
g:return b
c:Fn8758(m,28001568,0)
a=m.M
e=m.ExcPending
if e==0{goto d
}
e:return 0
f:b=0
goto g
}
func Fn9001(m*base.Module,l0 int32)int32{a:=m.M
var d,f,e,g,b,h,i,c int32
d=0
f= *_i32(a,uint32(l0)+24)
if f==d{c=d
}else{e=Fn13251(m,f,8940735,27)
a=m.M
if e==0{c=d
}else{g=int32(*_u8(a,uint32(e)+8))
if g!=6{c=d
}else{b= *_i32(a,uint32(e))
h=int32(*_u8(a,uint32(b)+4))
if h&64!=0{c=b
}else{i= *_i32(a,uint32(b))
*_i32(a,uint32(b))=i+1
c=b
}
}
}
}
return c
}
func Fn9012(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
_,_,_=d,f,h
Fn9005(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[32]))
if l0!=0{goto b
}
if b==0{goto c
}
h=Fn10962(m,9843598,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d:return
a:return
b:if b!=0{goto d
}
d=Fn10962(m,9783828,19)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return
c:f=Fn10962(m,9783808,19)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
}
func Fn9036(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(e-56))
if b==0{*_i32(a,uint32(l1)+8)=1
return
}
f= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=f+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=b+8
return
}
func Fn9265(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,c,d,e,h,i,s,t,u,j,v,f,k,l int32
var n,o,w,g,p,x,y,z,A int32
q=m.G0
b=q-16
m.G0=b
r=int32(*_u8(a,uint32(l1)+8))
if r!=7{goto d
}
y= *(*int32)(unsafe.Add(a,_consts[34]))
z= *_i32(a,uint32(l1))
Fn9263(m,y,z,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e:m.G0=b+16
return
d:c=0
d= *(*int32)(unsafe.Add(a,_consts[33]))
if d==c{g=c
goto b
}
e= *_i32(a,uint32(d)+12)
h=int32(*_u8(a,uint32(e)))
if h==1{o=e
goto c
}
i= *_i32(a,uint32(d))
s=int32(*_u8(a,uint32(i)+24))
if s&252==204{goto f
}
f=e
k=h
g:switch k-1{case 0:o=f
goto c
case 1:goto h
default:g=c
}
b:p=g
i: *_i32(a,uint32(b))=p
Fn13878(m,8757823,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto e
c:w= *_i32(a,uint32(o)+8)
g=w+20
goto b
h:l= *_i32(a,uint32(f)+8)
if l!=0{goto j
}
n=8749315
k:p=n
goto i
f:t= *(*int32)(unsafe.Add(a,_consts[35]))
u= *_i32(a,uint32(i)+16)
j= *_i32(a,uint32(t+u<<2))
v=int32(*_u8(a,uint32(j)))
f=j
k=v
goto g
j:n=l+20
goto k
a:return
}
func Fn9704(m*base.Module,l0 int32){a:=m.M
var d,b,e,c,f,g,h int32
d=m.G0
b=d-16
m.G0=b
e= *(*int32)(unsafe.Add(a,_consts[36]))
c=Fn11970(m,e,l0,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+8)=7
*_i32(a,uint32(b))=23707240
g= *_i32(a,uint32(c)+16)
Fn11631(m,g,c,8551057,6,b)
a=m.M
h=m.ExcPending
if h==0{m.G0=b+16
return
}
a:return
}
func Fn9740(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,f,c,g,h int32
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l1))
b=d-e
f= *_i32(a,uint32(l2))
c=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l2,b)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
if c==0{return 0
}
if b!=0{h= *_i32(a,uint32(l1))
base.MemoryCopy(m,c,h,b)
}else{}
*_i32(a,uint32(l0)+4)=c+b
*_i32(a,uint32(l0))=c
return 1
}
func Fn9893(m*base.Module,l0 int32){a:=m.M
var b,f,c,d,g,h,i,e,j,k int32
b=0
f= *_i32(a,uint32(l0)+12)
if b<f{goto a
}
b:k= *_i32(a,uint32(l0))
Fn38023(m,k)
a=m.M
Fn38023(m,l0)
a=m.M
return
a:c=b
d=b
c:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g+c))
Fn9926(m,h,l0)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
e=d+1
j= *_i32(a,uint32(l0)+12)
if e<j{c=c+4
d=e
goto c
}
goto b
d:return
}
func Fn9895(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,c,d,b,h,i,e int32
f=Fn13254(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
c= *(*int32)(unsafe.Add(a,_consts[37]))
if c==0{goto b
}
d= *_i32(a,uint32(c))
if d==0{goto b
}
b=d
c:h= *_i32(a,uint32(b))
Fn11571(m,l1,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e= *_i32(a,uint32(b)+8)
if e!=0{b=e
goto c
}
b:return
a:return
}
func Fn9907(m*base.Module,l0 int32)int32{d:=m.M
var a,c,e,f,g,h,b int32
a=0
if l0<a{b=a
}else{c= *(*int32)(unsafe.Add(d,_consts[38]))
if c==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(c)+4))
if uint32(e)<=uint32(l0){b=a
}else{f=e+(l0^ -1)
if uint32(e)<=uint32(f){b=a
}else{g= *(*int32)(unsafe.Add(d,uint32(c)+12))
h= *(*int32)(unsafe.Add(d,uint32(c)+8))
b=g+h*f
}
}
}
}
return b
}
func Fn10007(m*base.Module,l0 int32)int32{a:=m.M
var d,b,f,c,e int32
d=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(16)))
b=Fn38022(m,d)
a=m.M
if b==0{}else{f=int32(*_u8(a,uint32(b-4)))
if f&3==0{}else{if d==0{}else{base.MemoryFill(m,b,int32(0),d)
}
}
}
*_i32(a,uint32(b)+4)=1
*_i32(a,uint32(b))=l0
if l0&15==3{c=Fn38022(m,20)
a=m.M
*_i32(a,uint32(c)+16)=7684
*_i64(a,uint32(c))=0
*_i64(a,uint32(c)+8)=24
e=c
}else{e=0
}
*_i32(a,uint32(b)+12)=e
return b
}
func Fn10112(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,c,i,j,d,k,l,n,f,b,o,e,g int32
h=m.G0
c=h-16
m.G0=c
i= *(*int32)(unsafe.Add(a,_consts[38]))
j= *_i32(a,uint32(i)+4)
*_i32(a,uint32(c))=j
d=Fn9949(m,8442666,c)
a=m.M
k=m.ExcPending
if k!=0{return
}
l= *_i32(a,uint32(l0))
n=Fn37997(m,d)
a=m.M
f=0
b=Fn38022(m,20)
a=m.M
*_i32(a,uint32(b)+4)=5
*_i32(a,uint32(b))=8822719
o=Fn9952(m,d,n)
a=m.M
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+8)=o
Fn38023(m,d)
a=m.M
e=l+8
for{g= *_i32(a,uint32(e))
if g!=0{e=g+12
continue
}
break
break
}
*_i32(a,uint32(e))=b
m.G0=c+16
return
}
func Fn10274(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,b,c,d,h,i,j int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+24)
if b==0{goto b
}
d=b
c:h= *_i32(a,uint32(l0)+8)
m.T0[d].(func(*base.Module,int32,int32,int32))(m,h,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
e:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:c= *_i32(a,uint32(l0)+36)
if c==0{goto e
}
d=c
goto c
d:return
}
func Fn10371(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f,g int32
b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+4)=0
Fn11415(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return 0
c:d=int32(*_u8(a,uint32(b)+4))
if d&64!=0{goto b
}
e= *_i32(a,uint32(b))
c=e-1
*_i32(a,uint32(b))=c
if c!=0{goto b
}
Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b: *_i32(a,uint32(l0))=0
goto d
a:return 0
}
func Fn10450(m*base.Module,l0 int32){a:=m.M
var b,c,f,g,d,h,i,e,j int32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto c
}
d:return
c:c= *_i32(a,uint32(b))
if c!=0{goto e
}
e=b
f:Fn11415(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
goto d
e:f=Fn37372(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto g
}
b: *_i32(a,uint32(b))=0
i= *_i32(a,uint32(l0)+20)
e=i
goto f
a:return
g:d=0
Fn10898(m,d,2,8448944,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn10646(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n int32
_=h
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
f= *_i32(a,uint32(b)+864)
g= *_i32(a,uint32(f)+168)
h=m.T0[g].(func(*base.Module,int32)int32)(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=int32(*_u8(a,uint32(l0)+4))
k= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[k].(func(*base.Module,int32,int32))(m,l0,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=m.G0
m.G0=n+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn10650(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,d,e,f,h int32
b= *_i32(a,uint32(l0)+16)
if b==0{return 1
}
if l1!=0{d=9140360
}else{g=int32(*_u8(a,uint32(l0)+4))
if g&64!=0{c=9140360
}else{c=9136329
}
d=c
}
e=0
f=Fn11241(m,b,d,8,e,e)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
*_i32(a,uint32(l0))=f
return base.B2i32(f==0)
}
func Fn10690(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,c,e int32
var f,g int64
if l0!=0{b=l0+8
d=Fn37997(m,b)
a=m.M
c=d+1
if c!=0{base.MemoryCopy(m,l1,b,c)
}else{}
e= *_i32(a,uint32(l0)+4)
return e
}
f= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(l1)+6)=f
g= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(l1))=g
return 2000
}
func Fn10691(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,d,e int32
var f,g int64
c= *_i32(a,uint32(l0))
b=Fn11211(m,c,l1,l2)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b<0{*_i32(a,uint32(l0)+4)=2000
e= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(l0)+23)=e
f= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(l0)+16)=f
g= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(l0)+8)=g
}else{}
return b
}
func Fn10711(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e int32
var f float64
if uint32(l2-1)<=6{b=0
Fn10898(m,b,2,8513877,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
*_i32(a,uint32(l3))=0
return
}
d= *_i32(a,uint32(l3))
f= *_f64(a,uint32(d))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=f
e= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=e+8
return
}
func Fn10752(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b int32
var f int64
c=1
if l0==0{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
switch l1{case 0:goto c
case 1:goto d
default:b=c
}
a:return b
b:b=0
goto a
d:f= *_i64(a,uint32(d)+16)
*_u32(a,uint32(l2))=uint32(f)
goto b
c:e=int32(*_u8(a,uint32(d)+652))
*_u8(a,uint32(l2))=uint8(e)
goto b
}
func Fn10754(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,d,h,i,j,k,b,l int32
c=0
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
if l0==0{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
h= *_i32(a,uint32(d)+36)
i= *(*int32)(unsafe.Add(a,_consts[45]))
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,h,24)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
b=j
a:l=m.G0
m.G0=l+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn10755(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,d,h,i,j,k,b,l int32
c=0
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
if l0==0{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
h= *_i32(a,uint32(d)+32)
i= *(*int32)(unsafe.Add(a,_consts[45]))
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,h,24)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
b=j
a:l=m.G0
m.G0=l+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn10779(m*base.Module,l0 int32)int64{a:=m.M
var f,g,h,c,d,b,i,j,k int32
var l,e int64
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
c= *_i32(a,uint32(l0)+24)
if c!=0{b=c
goto a
}
d= *_i32(a,uint32(l0)+28)
if d!=0{b=d
goto a
}
e=0
c:k=m.G0
m.G0=k+32
return e
b:base.Wasm_trap_unreachable()
for{}
a:i= *_i32(a,uint32(b)+8)
l=m.T0[i].(func(*base.Module,int32)int64)(m,b)
a=m.M
j=m.ExcPending
if j==0{e=l
goto c
}
return 0
}
func Fn10801(m*base.Module,l0 int32){a:=m.M
var d,b,e,c,f,g,h int32
_=g
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0))
c= *_i32(a,uint32(e)+20)
f=Fn37997(m,c)
a=m.M
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l0
g=Fn13291(m,28085984,c,f,b)
a=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=b+16
return
}
func Fn10867(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c: *_i32(a,uint32(l0)+16)=0
h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l0)+12)=0
goto c
}
return
}
func Fn10874(m*base.Module,l0 int32){a:=m.M
var b int64
var c int32
b=0
*_i64(a,uint32(l0))=b
c=1
*_u16(a,uint32(l0)+60)=uint16(c)
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0)+40)=31536000
*_i64(a,uint32(l0)+24)=32768
*_i64(a,uint32(l0)+16)=4096
*_i32(a,uint32(l0)+56)=0
*_i64(a,uint32(l0)+48)=16000
*_i64(a,uint32(l0)+32)=b
return
}
func Fn11015(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
var f,g int64
c=Fn37997(m,l0)
a=m.M
b=Fn13251(m,28086840,l0,c)
a=m.M
if b==0{*_i64(a,uint32(l1))=0
return-1
}
d=int32(*_u8(a,uint32(b)+8))
if d==4{f= *_i64(a,uint32(b))
*_i64(a,uint32(l1))=f
return 0
}
g=Fn13641(m,b,0)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
*_i64(a,uint32(l1))=g
return 0
}
func Fn11037(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,b,f,g,h,i,j,c,k int32
_=g
d= *_i32(a,uint32(l3))
e= *(*int32)(unsafe.Add(a,_consts[47]))
b=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn13287(m,d,b,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=int32(*_u8(a,uint32(b)+4))
if i&64!=0{goto b
}
j= *_i32(a,uint32(b))
c=j-1
*_i32(a,uint32(b))=c
if c!=0{goto b
}
Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return
a:return
}
func Fn11056(m*base.Module,l0 int32,l1 int32)int32{var e,a,f,b,c,d int32
e=Fn37997(m,l1)
a=Fn37984(m,l1,92,e+1)
f=Fn37997(m,l1)
b=Fn37984(m,l1,47,f+1)
if a==0{goto a
}
if b==0{goto a
}
if uint32(b)<uint32(a){goto b
}
c=b
c:return c+1
a:if a!=0{goto d
}
if b!=0{goto e
}
d=l1
f:return d
b:c=a
goto c
d:return a+1
e:d=b+1
goto f
}
func Fn11099(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,c,d,h,e,b,f,i int32
g=0
c= *_i32(a,uint32(l2)+4)
d=1
*_i32(a,uint32(l2)+4)=c+d
h= *_i32(a,uint32(l2))
e=3
b=h+c<<(uint(e)%32)
*_i32(a,uint32(b))=l0
*_u16(a,uint32(b)+6)=uint16(g)
f= *_i32(a,uint32(l1)+4)
i=f<<10&12288|f&e
*_u16(a,uint32(b)+4)=uint16(i)
return d
}
func Fn11130(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
var c int64
*_i32(a,uint32(l1)+28)=0
b= *_i32(a,uint32(l0))
*_i32(a,uint32(l1)+24)=b
if b!=0{*_i32(a,uint32(b)+28)=l1
}else{*_i32(a,uint32(l0)+4)=l1
}
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(l1)+44)=l0
c= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=c+1
return
}
func Fn11132(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,d int32
var h int64
e=Fn11131(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{return
}
if e!=0{g= *_i32(a,uint32(l0))
if l1==g{b=0
*_i32(a,uint32(l0))=b
d=b
}else{c= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(c)+24)=0
d=c
}
*_i32(a,uint32(l0)+4)=d
h= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=h-1
}else{}
return
}
func Fn11135(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,i,a,e,f,g,h int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if c==0{goto a
}
d= *(*int32)(unsafe.Add(b,uint32(c)+56))
if d==0{goto a
}
if l1==0{g=d
goto b
}
i= *(*int32)(unsafe.Add(b,uint32(c)+60))
e=i
f=d
c: *(*int32)(unsafe.Add(b,uint32(l1)))=e
g=f
b:h=g
d:return h
a:a=0
if l1==a{h=a
goto d
}
e=a
f=a
goto c
}
func Fn11155(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,f,g,h,i,d,j,k,e int32
b= *_i32(a,uint32(l0)+4)
if l1==11{goto a
}
d= *_i32(a,uint32(b))
if d==0{goto b
}
j=Fn11214(m,d,l1,l2,l3)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
e=j
d:return e
a:c=0
f=int32(*_u8(a,uint32(b)+24))
if f==c{e=c
goto d
}
g= *_i32(a,uint32(l3))
h= *_i32(a,uint32(b)+16)
Fn13322(m,g,h,1836)
a=m.M
i=m.ExcPending
if i==0{return 0
}
c:return 0
b:return-2
}
func Fn11285(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
_=d
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:return 0
b:if l1==0{goto a
}
c= *_i32(a,uint32(b))
if c== -1{goto a
}
d=Fn14042(m,c)
a=m.M
*_i32(a,uint32(b))= -1
a:e=int32(*_u8(a,uint32(l0)+80))
if e&1!=0{goto d
}
Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
goto c
d:Fn38023(m,b)
a=m.M
return 0
e:return 0
}
func Fn11410(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,e,f,g,h,i int32
_=g
c=m.G0
a=c-1040
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+1036))=l2
if l0!=0{goto b
}
f= *(*int32)(unsafe.Add(b,uint32(a)+1036))
g=Fn37964(m,a,1024,l1,f)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn11412(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:d= *(*int32)(unsafe.Add(b,uint32(a)+1036))
Fn11411(m,l1,d)
b=m.M
e=m.ExcPending
if e==0{m.G0=a+1040
return
}
a:return
}
func Fn11495(m*base.Module){a:=m.M
var E,b,c,e,f,n,o,F,G,H,p,I,q,r,s,t int32
var g,u,J,v,d,K,h,i,j,w,x,L,N,O,y,P int32
var k,z,A,B,C,Q,l,D,R int32
E=m.G0
b=E-16
m.G0=b
c=b+12
e= *(*int32)(unsafe.Add(a,_consts[33]))
if e==0{goto e
}
f= *_i32(a,uint32(e)+12)
n=int32(*_u8(a,uint32(f)))
if n!=1{goto f
}
t=f
g:g= *_i32(a,uint32(t)+12)
if c!=0{goto h
}
i:if g==0{goto j
}
J= *_i32(a,uint32(g)+4)
d=J+20
a:K= *_i32(a,uint32(b)+12)
h=0
i= *(*int32)(unsafe.Add(a,_consts[33]))
if i==h{l=h
goto b
}
j= *_i32(a,uint32(i)+12)
w=int32(*_u8(a,uint32(j)))
if w==1{C=j
goto c
}
x= *_i32(a,uint32(i))
L=int32(*_u8(a,uint32(x)+24))
if L&252==204{goto k
}
k=j
z=w
l:switch z-1{case 0:C=k
goto c
case 1:goto m
default:l=h
}
b:D=l
n: *_i32(a,uint32(b)+8)=D
*_i32(a,uint32(b)+4)=K
*_i32(a,uint32(b))=d
Fn13879(m,9552875,b)
a=m.M
R=m.ExcPending
if R!=0{goto o
}
m.G0=b+16
return
d:v=9844351
*_i32(a,uint32(c))=v
d=v
goto a
e:if c!=0{goto d
}
d=9844351
goto a
p:if c!=0{goto d
}
d=9844351
goto a
f:o= *_i32(a,uint32(e))
F=int32(*_u8(a,uint32(o)+24))
if F&252==204{goto q
}
q=f
r=n
r:s=1
if uint32(s)<uint32((r-s)&255){goto p
}
t=q
goto g
q:G= *(*int32)(unsafe.Add(a,_consts[35]))
H= *_i32(a,uint32(o)+16)
p= *_i32(a,uint32(G+H<<2))
I=int32(*_u8(a,uint32(p)))
q=p
r=I
goto r
h:if g!=0{goto s
}
u=9844351
t: *_i32(a,uint32(c))=u
goto i
s:u=9362338
goto t
j:d=9844351
goto a
c:Q= *_i32(a,uint32(C)+8)
l=Q+20
goto b
m:A= *_i32(a,uint32(k)+8)
if A!=0{goto u
}
B=8749315
v:D=B
goto n
k:N= *(*int32)(unsafe.Add(a,_consts[35]))
O= *_i32(a,uint32(x)+16)
y= *_i32(a,uint32(N+O<<2))
P=int32(*_u8(a,uint32(y)))
k=y
z=P
goto l
u:B=A+20
goto v
o:return
}
func Fn11509(m*base.Module){a:=m.M
var E,b,c,e,f,n,o,F,G,H,p,I,q,r,s,t int32
var g,u,J,v,d,K,h,i,j,w,x,L,N,O,y,P int32
var k,z,A,B,C,Q,l,D,R int32
E=m.G0
b=E-16
m.G0=b
c=b+12
e= *(*int32)(unsafe.Add(a,_consts[33]))
if e==0{goto e
}
f= *_i32(a,uint32(e)+12)
n=int32(*_u8(a,uint32(f)))
if n!=1{goto f
}
t=f
g:g= *_i32(a,uint32(t)+12)
if c!=0{goto h
}
i:if g==0{goto j
}
J= *_i32(a,uint32(g)+4)
d=J+20
a:K= *_i32(a,uint32(b)+12)
h=0
i= *(*int32)(unsafe.Add(a,_consts[33]))
if i==h{l=h
goto b
}
j= *_i32(a,uint32(i)+12)
w=int32(*_u8(a,uint32(j)))
if w==1{C=j
goto c
}
x= *_i32(a,uint32(i))
L=int32(*_u8(a,uint32(x)+24))
if L&252==204{goto k
}
k=j
z=w
l:switch z-1{case 0:C=k
goto c
case 1:goto m
default:l=h
}
b:D=l
n: *_i32(a,uint32(b)+8)=D
*_i32(a,uint32(b)+4)=K
*_i32(a,uint32(b))=d
Fn13879(m,8537137,b)
a=m.M
R=m.ExcPending
if R!=0{goto o
}
m.G0=b+16
return
d:v=9844351
*_i32(a,uint32(c))=v
d=v
goto a
e:if c!=0{goto d
}
d=9844351
goto a
p:if c!=0{goto d
}
d=9844351
goto a
f:o= *_i32(a,uint32(e))
F=int32(*_u8(a,uint32(o)+24))
if F&252==204{goto q
}
q=f
r=n
r:s=1
if uint32(s)<uint32((r-s)&255){goto p
}
t=q
goto g
q:G= *(*int32)(unsafe.Add(a,_consts[35]))
H= *_i32(a,uint32(o)+16)
p= *_i32(a,uint32(G+H<<2))
I=int32(*_u8(a,uint32(p)))
q=p
r=I
goto r
h:if g!=0{goto s
}
u=9844351
t: *_i32(a,uint32(c))=u
goto i
s:u=9362338
goto t
j:d=9844351
goto a
c:Q= *_i32(a,uint32(C)+8)
l=Q+20
goto b
m:A= *_i32(a,uint32(k)+8)
if A!=0{goto u
}
B=8749315
v:D=B
goto n
k:N= *(*int32)(unsafe.Add(a,_consts[35]))
O= *_i32(a,uint32(x)+16)
y= *_i32(a,uint32(N+O<<2))
P=int32(*_u8(a,uint32(y)))
k=y
z=P
goto l
u:B=A+20
goto v
o:return
}
func Fn11514(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,b,c,f,j,d,k,g,l,n,o,p,e,h,q int32
i=m.G0
b=i-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[33]))
f= *_i32(a,uint32(c)+12)
j=int32(*_u8(a,uint32(f)))
if j!=1{d= *_i32(a,uint32(c)+12)
k=int32(*_u8(a,uint32(d)))
if k==1{e=d
}else{g= *_i32(a,uint32(c))
l=int32(*_u8(a,uint32(g)+24))
if l&252!=204{e=d
}else{n= *(*int32)(unsafe.Add(a,_consts[35]))
o= *_i32(a,uint32(g)+16)
p= *_i32(a,uint32(n+o<<2))
e=p
}
}
h=e
}else{h=f
}
*_i32(a,uint32(b)+12)=l3
Fn11512(m,l0,h,l1,l2,l3)
a=m.M
q=m.ExcPending
if q!=0{return
}
m.G0=b+16
return
}
func Fn11815(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,g,d,h,c,i,j int32
var k int64
e= *_i32(a,uint32(l0))
b= *_i32(a,uint32(e)+120)
if b&1!=0{f= *(*int32)(unsafe.Add(a,_consts[0]))
g= *_i32(a,uint32(f+b))
d=g
}else{d=b
}
h= *_i32(a,uint32(d)+16)
c=h+l1
Fn13803(m,c)
a=m.M
i=m.ExcPending
if i!=0{return
}
k= *_i64(a,uint32(l2))
j= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(c)+8)=j
*_i64(a,uint32(c))=k
return
}
func Fn11817(m*base.Module,l0 int32){a:=m.M
var d,b,e int32
var c int64
d=28088728
base.MemoryCopy(m,l0,d,int32(88))
b=0
*(*int32)(unsafe.Add(a,_consts[48]))=b
c=0
*(*int64)(unsafe.Add(a,_consts[49]))=c
*(*int64)(unsafe.Add(a,_consts[50]))=c
*(*int64)(unsafe.Add(a,_consts[51]))=c
Fn13253(m,28088760,8,b,b)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
func Fn11890(m*base.Module)int32{a:=m.M
var b,c,f,e,g,h,d int32
b=0
c= *(*int32)(unsafe.Add(a,_consts[52]))
if c==b{d=b
goto a
}
f=int32(*_u8(a,uint32(c)+6))
if f&64!=0{d=b
goto a
}
e= *(*int32)(unsafe.Add(a,_consts[53]))
if e==0{goto b
}
h=int32(*_u8(a,uint32(e)+16))
d=base.B2i32(h&2==0)
a:return d
b:g= *_i32(a,uint32(c)+8)
return base.B2i32(g!=0)
}
func Fn11937(m*base.Module,l0 int32,l1 int32,l2 float64,l3 int32){b:=m.M
var d,a,c,e,f,g,h,i int32
_=h
d=m.G0
a=d-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=5
*(*float64)(unsafe.Add(b,uint32(a)))=l2
c=1
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3<<8|c
e= *(*int32)(unsafe.Add(b,_consts[47]))
f=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,c)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=f
h=Fn11933(m,a)
b=m.M
i=m.ExcPending
if i==0{m.G0=a+32
return
}
a:return
}
func Fn11941(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,h,k,i,l,e,c,n,o,p,q,r,s,t,u,d int32
var v,w,x,y,z,b,f,g int32
j= *(*int32)(unsafe.Add(a,_consts[54]))
h=Fn13251(m,j,l0,l1)
a=m.M
if h!=0{goto f
}
i=Fn11942(m,l0,l1)
a=m.M
l=m.ExcPending
if l!=0{goto g
}
if i!=0{g=i
goto b
}
if l1&-2!=4{g=0
goto b
}
e=int32(*_u8(a,uint32(l0)))
if l1==4{goto h
}
d=0
if e|32!=102{b=d
goto a
}
v=int32(*_u8(a,uint32(l0)+1))
if v|32!=97{b=d
goto a
}
w=int32(*_u8(a,uint32(l0)+2))
if w|32!=108{b=d
goto a
}
x=int32(*_u8(a,uint32(l0)+3))
if x|32!=115{b=d
goto a
}
y=int32(*_u8(a,uint32(l0)+4))
if y|32!=101{b=d
goto a
}
z= *(*int32)(unsafe.Add(a,_consts[55]))
b=z
a:f=b
c:g=f
b:return g
f:k= *_i32(a,uint32(h))
return k
g:return 0
h:c=0
switch e-78{case 0,32:goto i
default:b=c
goto a
case 6,38:}
d:r=int32(*_u8(a,uint32(l0)+1))
if r|32!=114{b=c
goto a
}
s=int32(*_u8(a,uint32(l0)+2))
if s|32!=117{b=c
goto a
}
t=int32(*_u8(a,uint32(l0)+3))
if t|32!=101{b=c
goto a
}
u= *(*int32)(unsafe.Add(a,_consts[56]))
f=u
goto c
i:n=int32(*_u8(a,uint32(l0)+1))
if n|32!=117{goto e
}
o=int32(*_u8(a,uint32(l0)+2))
if o|32!=108{goto e
}
p=int32(*_u8(a,uint32(l0)+3))
if p|32==108{q= *(*int32)(unsafe.Add(a,_consts[57]))
f=q
goto c
}
e:if e!=84{b=c
goto a
}
goto d
goto d
}
func Fn11946(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,b,e,f,g,h int32
d=m.G0
c=16
b=d-c
m.G0=b
e=int32(*_u8(a,uint32(l1)+19))
if e&c!=0{m.G0=b+16
return 0
}
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=f
Fn13872(m,1,9204321,b)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}
func Fn12017(m*base.Module)int32{a:=m.M
var f,b,c,d,h,g,e int32
f= *(*int32)(unsafe.Add(a,_consts[33]))
if f!=0{goto c
}
d:e=0
a:return e
c:b=f
e:c= *_i32(a,uint32(b)+12)
if c!=0{goto f
}
b:g= *_i32(a,uint32(b)+32)
if g!=0{b=g
goto e
}
goto d
f:d= *_i32(a,uint32(c)+12)
h=int32(*_u8(a,uint32(c)))
if h!=1{e=d
goto a
}
if d!=0{e=d
goto a
}
goto b
goto b
}
func Fn12022(m*base.Module){a:=m.M
var e,f,b,c,g int32
var d int64
e=0
f=m.G0
b=f-16
m.G0=b
*(*uint8)(unsafe.Add(a,_consts[58]))=uint8(e)
d= *(*int64)(unsafe.Add(a,_consts[59]))
*_i64(a,uint32(b))=d
if d==1{c=9844351
}else{c=8635180
}
*_i32(a,uint32(b)+8)=c
Fn13872(m,1,9074983,b)
a=m.M
g=m.ExcPending
if g!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn12030(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,g,h,d int32
if l0==0{goto a
}
b=l0
c:e=int32(*_u8(a,uint32(b)+24))
if e==8{goto d
}
c= *_i32(a,uint32(b)+12)
if c!=0{goto e
}
b:d= *_i32(a,uint32(b)+32)
if d!=0{b=d
goto c
}
a:return 0
d:f= *_i32(a,uint32(b)+16)
return f
e:g=int32(*_u8(a,uint32(c)))
if g!=1{goto a
}
h= *_i32(a,uint32(c)+12)
if h!=0{goto a
}
goto b
goto b
}
func Fn12049(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var a,d,e,b,f,g int32
if l2!=0{goto c
}
e=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+8)))
if e!=1{goto a
}
b=base.B2i32(l0&124!=0)&l3
b:return b
a:f=Fn12050(m,l0,l1)
c=m.M
g=m.ExcPending
if g!=0{goto d
}
return f
c:a=0
if l0&32==a{b=a
goto b
}
d=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+8)))
if d!=4{b=a
goto b
}
goto a
d:return 0
}
func Fn12081(m*base.Module){b:=m.M
var f,a,c,d,e,g int32
f=m.G0
a=f-16
m.G0=a
c= *(*int32)(unsafe.Add(b,_consts[60]))
d= *(*int32)(unsafe.Add(b,_consts[61]))
if uint32(d)<uint32(c){e=c-d
}else{e=0
}
*(*int32)(unsafe.Add(b,uint32(a)))=e
Fn13876(m,0,9333705,a)
b=m.M
g=m.ExcPending
if g!=0{return
}
m.G0=a+16
return
}
func Fn12090(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,c,h,i int32
d=m.G0
b=d-16
m.G0=b
e= *(*int32)(unsafe.Add(a,_consts[62]))
if e==0{goto a
}
b:m.G0=b+16
return
a:f= *_i32(a,uint32(l1)+12)
g= *_i32(a,uint32(f)+80)
c=2
h= *_i32(a,uint32(g+int32(uint32(l0)>>(uint(c)%32))&1073741820-12))
*_i32(a,uint32(b))=h
Fn13870(m,c,9200701,b)
a=m.M
i=m.ExcPending
if i==0{goto b
}
return
}
func Fn12118(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(l0))=l1
d=int32(*_u8(a,uint32(l1)+24))
e=int32(*_u8(a,uint32(l1)+25))
f=int32(*_u8(a,uint32(l1)+26))
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=d
Fn13872(m,1,9479435,b)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}
func Fn12136(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,d,g,h,i,j,k int32
_=i
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c=l0+b
e=int32(*_u8(a,uint32(c)+8))
if e==0{goto a
}
d=c
b:g= *_i32(a,uint32(l1)+12)
h= *_i32(a,uint32(l1)+8)
i=Fn13664(m,l0+g,d,h)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
k= *_i32(a,uint32(l0))
return k+28
a:Fn12090(m,b,l0)
a=m.M
f=m.ExcPending
if f==0{d=28089048
goto b
}
c:return 0
}
func Fn12181(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,d,g,h,i,j,k int32
_=i
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c=l0+b
e=int32(*_u8(a,uint32(c)+8))
if e==0{goto a
}
d=c
b:g= *_i32(a,uint32(l1)+12)
h= *_i32(a,uint32(l1)+8)
i=Fn13662(m,l0+g,d,h)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
k= *_i32(a,uint32(l0))
return k+28
a:Fn12090(m,b,l0)
a=m.M
f=m.ExcPending
if f==0{d=28089048
goto b
}
c:return 0
}
func Fn12186(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,c,g,h int32
var i int64
d= *_i32(a,uint32(l1)+4)
b=l0+d
e= *_i32(a,uint32(b)+8)
if e==4{i= *_i64(a,uint32(b))
f= *_i32(a,uint32(l1)+12)
c=l0+f
*_i32(a,uint32(c)+8)=4
*_i64(a,uint32(c))=i^ -1
return l1+28
}
g=Fn12185(m,l0,l1,b)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn12193(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,d,g,h,i,j,k int32
_=i
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c=l0+b
e=int32(*_u8(a,uint32(c)+8))
if e==0{goto a
}
d=c
b:g= *_i32(a,uint32(l1)+12)
h= *_i32(a,uint32(l1)+8)
i=Fn13667(m,l0+g,d,h)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
k= *_i32(a,uint32(l0))
return k+28
a:Fn12090(m,b,l0)
a=m.M
f=m.ExcPending
if f==0{d=28089048
goto b
}
c:return 0
}
func Fn12422(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,c,g,h,i,d int32
_=e
e=27830836
f= *(*int32)(unsafe.Add(a,_consts[63]))
b=f-1
*(*int32)(unsafe.Add(a,_consts[63]))=b
c= *_i32(a,uint32(l1)+4)
if b==0{goto a
}
b:g=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if g==1{goto c
}
d=c
d:return d
a: *(*int32)(unsafe.Add(a,_consts[63]))=65536
m.Gophper.Yield(m)
a=m.M
goto b
c:h=Fn12112(m,l0,c)
a=m.M
i=m.ExcPending
if i==0{d=h
goto d
}
return 0
}
func Fn12501(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,d,h,e,i,j,k,c int32
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+4)
b=l0+f
g=int32(*_u8(a,uint32(b)+9))
if g==0{c=l1
goto a
}
d= *_i32(a,uint32(b))
h= *_i32(a,uint32(d))
e=h-1
*_i32(a,uint32(d))=e
if e!=0{c=l1
goto a
}
i= *_i32(a,uint32(b))
Fn13802(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(l0))
c=k
a:return c+28
b:return 0
}
func Fn12502(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12503(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12504(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12505(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12507(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12508(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12509(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12510(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12511(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12512(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12514(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12515(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12516(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12517(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12518(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12519(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12520(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12521(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12522(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12523(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12525(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12526(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12527(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12528(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12529(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12530(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12531(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c,g,h,i,j int32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+16)
b=Fn13257(m,int32(uint32(e)>>2))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=l0+d
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=b
g=int32(*_u8(a,uint32(l1)+16))
if g&2!=0{goto c
}
b:i=Fn12532(m,l0,l1)
a=m.M
j=m.ExcPending
if j==0{return i
}
a:return 0
c:Fn13265(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn12541(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b,j,k int32
_=g
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(c))
e=int32(*_u8(a,uint32(l1)+16))
if e&10!=0{goto a
}
f=int32(*_u8(a,uint32(l0)+26))
if f&16==0{goto b
}
c:i= *_i32(a,uint32(l0)+36)
b=i
d:Fn13310(m,b,d)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
k= *_i32(a,uint32(l0))
return k+28
a:b=28089216
goto d
b:g=Fn12041(m)
a=m.M
h=m.ExcPending
if h==0{goto c
}
e:return 0
}
func Fn12584(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,f,g,d,h,i,j int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l1)+8)
c=l0+b
f=int32(*_u8(a,uint32(c)+8))
if f!=0{goto b
}
Fn12090(m,b,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=28089048
c:Fn11496(m,e,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+i)+8)=1
j= *_i32(a,uint32(l0))
return j+28
b:d=c
goto c
a:return 0
}
func Fn12909(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c,f,g,h int32
var i int64
d= *_i32(a,uint32(l1)+4)
b=l0+d
e=int32(*_u8(a,uint32(b)+8))
if e!=10{goto a
}
c= *_i32(a,uint32(b))
f= *_i32(a,uint32(c))
if f!=1{goto a
}
i= *_i64(a,uint32(c)+8)
g= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=g
*_i64(a,uint32(b))=i
Fn11458(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
a:return l1+28
b:return 0
}
func Fn12939(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,b,e,f,g int32
var h int64
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+4)
c=l0+d
h= *_i64(a,uint32(c))
b= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+96)=e
*_i64(a,uint32(b)+88)=h
f= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[33]))=f
Fn13221(m,b,1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return 1
}
func Fn12960(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,d,g,h,i,j,k int32
_=i
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c=l0+b
e=int32(*_u8(a,uint32(c)+8))
if e==0{goto a
}
d=c
b:g= *_i32(a,uint32(l1)+12)
h= *_i32(a,uint32(l1)+8)
i=Fn13684(m,l0+g,d,h)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
k= *_i32(a,uint32(l0))
return k+28
a:Fn12090(m,b,l0)
a=m.M
f=m.ExcPending
if f==0{d=28089048
goto b
}
c:return 0
}
func Fn13218(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,g,c,h int32
b= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+4)
e=d-b
if b==d{f=64
}else{f=int32(uint32(e)>>3)
}
g=f<<4
c=Fn11463(m,b,g)
a=m.M
h=m.ExcPending
if h!=0{return
}
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=c+g
*_i32(a,uint32(l0))=c+e
return
}
func Fn13226(m*base.Module,l0 int32)int32{b:=m.M
var f,a,c,d,e int32
f= *(*int32)(unsafe.Add(b,uint32(l0)+136))
a=f
for{c= *(*int32)(unsafe.Add(b,uint32(a)+136))
if c!=0{a=c
continue
}
break
break
}
d= *(*int32)(unsafe.Add(b,uint32(a)+148))
if d!=0{e=0
*(*int32)(unsafe.Add(b,uint32(d)+148))=e
*(*int32)(unsafe.Add(b,uint32(a)+148))=e
}else{}
*(*int32)(unsafe.Add(b,uint32(a)+148))=l0
*(*int32)(unsafe.Add(b,uint32(l0)+148))=a
return a
}
func Fn13233(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i,j,k int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
e=int32(*_u8(a,uint32(b)+64))
if e!=0{goto a
}
f= *_i32(a,uint32(b)+48)
if f==0{goto a
}
g= *_i32(a,uint32(b)+136)
if g!=0{goto a
}
Fn13228(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i=int32(*_u8(a,uint32(b)+204))
j=i|4
*_u8(a,uint32(b)+204)=uint8(j)
a:Fn13228(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
return
c:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn13352(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,e,f,g int32
_=d
c=m.G0
a=c-32
m.G0=a
d=Fn11837(m,l2,a+28,a+24,0)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=l0
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
f= *(*int32)(unsafe.Add(b,uint32(a)+24))
*(*int32)(unsafe.Add(b,uint32(a)+8))=f
Fn13872(m,64,8916801,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn13376(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,l,n,o,f,w,p,g,q,c,d,r,x,y,s,h int32
var t,i,j,u,z,e int32
var v,A,B,k,C int64
_=A
if l0!=l4{e=l4
goto a
}
if l2==0{e=l4
goto a
}
b=l1
l=l2
e:n= *_i32(a,uint32(b))
if n!=0{goto f
}
g:u=l-1
if u!=0{b=b+4
l=u
goto e
}
e=l4
a:return e
h:z= *_i32(a,uint32(b))
e=z
goto a
f:o=n+104
v= *_i64(a,uint32(l3)+8)
if v==0{goto i
}
k=v
j:f= *_i32(a,uint32(o)+16)
w= *_i32(a,uint32(o)+12)
p= *_i32(a,uint32(f+(w|base.I32_wrap_i64(k))<<2))
if p== -1{goto k
}
g=p+f
q= *_i32(a,uint32(g)+24)
if q==l3{i=g
goto c
}
c=g
d=q
l:C= *_i64(a,uint32(c)+16)
if C!=k{goto b
}
if d==0{goto b
}
r= *_i32(a,uint32(d)+16)
x= *_i32(a,uint32(l3)+16)
if r!=x{goto b
}
y=Fn37983(m,d+20,l3+20,r)
a=m.M
if y==0{i=c
goto c
}
b:s= *_i32(a,uint32(c)+12)
if s== -1{goto m
}
h=s+f
t= *_i32(a,uint32(h)+24)
if t!=l3{c=h
d=t
goto l
}
i=h
c:j=i
d:if j!=0{goto h
}
goto g
i:A=Fn13772(m,l3)
a=m.M
B= *_i64(a,uint32(l3)+8)
k=B
goto j
k:j=0
goto d
m:j=0
goto d
}
func Fn13408(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,a,c,d,f int32
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
if l1==2{c=28089736
}else{c=28093484
}
d= *(*int32)(unsafe.Add(b,uint32(c)))
*(*int32)(unsafe.Add(b,_consts[65]))=d
Fn13319(m,d,9845,a+12)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn13415(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,c,h,d,e,i,f int32
g= *(*int32)(unsafe.Add(a,_consts[66]))
b=Fn13251(m,g,l0,l1)
a=m.M
if b==0{goto a
}
c= *_i32(a,uint32(b))
if l2!=0{goto b
}
c:d=20
d:e= *_i32(a,uint32(d+c))
i= *(*int32)(unsafe.Add(a,_consts[34]))
if e!=0{goto e
}
f=i
f:return f
a:return 0
b:h=int32(*_u8(a,uint32(c)+38))
if h!=0{d=24
goto d
}
goto c
e:f=e
goto f
}
func Fn13548(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var f,a,c,d,e,g,h int32
f=m.G0
a=f-16
m.G0=a
c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if c&4!=0{d=8891405
}else{d=9037322
}
if c&1!=0{e=9114399
}else{e=d
}
g= *(*int32)(unsafe.Add(b,uint32(l1)+4))
*(*int32)(unsafe.Add(b,uint32(a)+8))=l2
*(*int32)(unsafe.Add(b,uint32(a)+4))=g
*(*int32)(unsafe.Add(b,uint32(a)))=e
Fn13876(m,0,9199660,a)
b=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=a+16
return
}
func Fn13556(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,g,c,d,h,e,i int32
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b))=l1
g= *_i32(a,uint32(l1)+4)
if g&64!=0{c=6
}else{c=262
}
*_i32(a,uint32(b)+8)=c
d= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(d)+240)
e=0
Fn12023(m,h,l0,d,l2,1,b,e,e)
a=m.M
i=m.ExcPending
if i!=0{return
}
m.G0=b+16
return
}
func Fn13571(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var a,c,b,d,e int32
if l0!=0{goto b
}
c:if l1==0{goto d
}
b=l1
e:d=base.B2i32(l0==b)
if d==0{goto f
}
a:return d
b:a=l0
g:if l1==a{goto h
}
c= *(*int32)(unsafe.Add(f,uint32(a)+8))
if c!=0{a=c
goto g
}
goto c
h:return 1
d:return 0
f:e= *(*int32)(unsafe.Add(f,uint32(b)+8))
if e!=0{b=e
goto e
}
goto a
goto a
}
func Fn13592(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,c,i,j,k,l,d,n int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(h)+100)
if c!=0{goto b
}
k=Fn13591(m,b,l1)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
d=k
d:n=m.G0
m.G0=n+32
return d
a:base.Wasm_trap_unreachable()
for{}
b:i=m.T0[c].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
j=m.ExcPending
if j==0{d=i
goto d
}
c:return 0
}
func Fn13613(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,c,b,h,i,d,j int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
c= *(*int32)(unsafe.Add(a,_consts[67]))
if c!=0{goto b
}
c:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b=c
d:h= *_i32(a,uint32(b)+8)
m.T0[h].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
d= *_i32(a,uint32(b))
if d!=0{b=d
goto d
}
goto c
e:return
}
func Fn13659(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,d,q,e,f,r,g,h,s,t,u,i,b,j,k,v int32
var l,n,w,x,y,o,c,z int32
p=m.G0
d=p-16
m.G0=d
q= *(*int32)(unsafe.Add(a,_consts[62]))
if q==0{goto c
}
d:m.G0=d+16
return
c:e=int32(*_u8(a,uint32(l1)+8))
if e==10{goto e
}
g=l1
h=e
f:switch h&255-2{case 0,1,16:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto k
case 6:goto l
case 7:goto m
case 8,9,13,15:goto n
case 10:goto o
case 11:goto p
case 12:goto q
case 14:goto r
case 17:goto s
default:i=8793884
}
t:b=i
a:j=int32(*_u8(a,uint32(l2)+8))
if j==10{goto u
}
l=l2
n=j
v:switch n&255-2{case 0,1,16:goto w
case 2:goto x
case 3:goto y
case 4:goto z
case 5:goto A
case 6:goto B
case 7:goto C
case 8,9,13,15:goto D
case 10:goto E
case 11:goto F
case 12:goto G
case 14:goto H
case 17:goto I
default:o=8793884
}
J:c=o
b: *_i32(a,uint32(d)+8)=c
*_i32(a,uint32(d)+4)=l0
*_i32(a,uint32(d))=b
Fn13878(m,8612428,d)
a=m.M
z=m.ExcPending
if z!=0{goto K
}
goto d
g:i=8787396
goto t
n:base.Wasm_trap_unreachable()
for{}
s:b=8524527
goto a
r:b=9023364
goto a
q:b=9017202
goto a
k:b=8423666
goto a
p:b=8952703
goto a
o:b=8952984
goto a
m:b=8987399
goto a
j:b=8850815
goto a
i:b=8524692
goto a
h:b=8482294
goto a
l:s= *_i32(a,uint32(g))
t= *_i32(a,uint32(s)+16)
u= *_i32(a,uint32(t)+4)
b=u+20
goto a
e:f= *_i32(a,uint32(l1))
r=int32(*_u8(a,uint32(f)+16))
g=f+8
h=r
goto f
w:o=8787396
goto J
D:base.Wasm_trap_unreachable()
for{}
I:c=8524527
goto b
H:c=9023364
goto b
G:c=9017202
goto b
A:c=8423666
goto b
F:c=8952703
goto b
E:c=8952984
goto b
C:c=8987399
goto b
z:c=8850815
goto b
y:c=8524692
goto b
x:c=8482294
goto b
B:w= *_i32(a,uint32(l))
x= *_i32(a,uint32(w)+16)
y= *_i32(a,uint32(x)+4)
c=y+20
goto b
u:k= *_i32(a,uint32(l2))
v=int32(*_u8(a,uint32(k)+16))
l=k+8
n=v
goto v
K:return
}
func Fn13683(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,i,d,e int32
var j,k,b,l,n,c float64
f=int32(*_u8(a,uint32(l0)+8))
if f==5{goto b
}
k=Fn13654(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=k
c:h=int32(*_u8(a,uint32(l1)+8))
if h==5{goto d
}
n=Fn13654(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=n
e:if base.F64_lt(b,c)!=0{goto f
}
d=1
g:if base.F64_ne(b,c)!=0{goto h
}
e=0
i:return e
b:j= *_f64(a,uint32(l0))
b=j
goto c
a:return 0
d:l= *_f64(a,uint32(l1))
c=l
goto e
f:d= -1
goto g
h:e=d
goto i
}
func Fn13707(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,f,g,d,e,h int32
if l2!=0{b=l1
c=l0
for{f=int32(*_u8(a,uint32(b)))
g=int32(*_u8(a,uint32(f)+uint32(_consts[6])))
*_u8(a,uint32(c))=uint8(g)
d=1
e=b+d
if uint32(e)<uint32(l1+l2){b=e
c=c+d
continue
}
break
break
}
}else{}
h=0
*_u8(a,uint32(l0+l2))=uint8(h)
return l0
}
func Fn13736(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,c,f int32
Fn13734(m,l0)
a=m.M
d=m.ExcPending
if d!=0{return
}
b= *_i32(a,uint32(l0)+120)
e= *_i32(a,uint32(l0)+124)
c= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l1)+8)=c
*_i32(a,uint32(l1)+4)=e
*_i32(a,uint32(l1))=b
if c&65280!=0{f= *_i32(a,uint32(b))
*_i32(a,uint32(b))=f+1
}else{}
return
}
func Fn13762(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
var c,d int32
b=0
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
c=int32(*_u8(a,uint32(l1)+4))
if c&64==0{d= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=d+1
}else{}
*_i32(a,uint32(l0)+20)=l1
return
}
func Fn13784(m*base.Module,l0 int32){a:=m.M
var e,b,f,c,g,d int32
e= *(*int32)(unsafe.Add(a,_consts[68]))
if l0!=0{b=e
}else{b=9945
}
*(*int32)(unsafe.Add(a,_consts[69]))=b
f= *(*int32)(unsafe.Add(a,_consts[70]))
if l0!=0{c=f
}else{c=9944
}
*(*int32)(unsafe.Add(a,_consts[47]))=c
g= *(*int32)(unsafe.Add(a,_consts[71]))
if l0!=0{d=g
}else{d=9946
}
*(*int32)(unsafe.Add(a,_consts[72]))=d
return
}
func Fn13853(m*base.Module,l0 int32)int32{b:=m.M
var e,a,f,c,g,h,i,d int32
e=m.G0
a=e-16
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
Fn13854(m,a+8,l0,0)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
c= *(*int32)(unsafe.Add(b,uint32(a)+8))
if c!=0{g= *(*int32)(unsafe.Add(b,uint32(c)+16))
h=0
*(*uint8)(unsafe.Add(b,uint32(c+g)+20))=uint8(h)
i= *(*int32)(unsafe.Add(b,uint32(a)+8))
d=i
}else{d=0
}
m.G0=a+16
return d
}
func Fn13879(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,c,h,i,j int32
_,_=e,h
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=0
e=Fn13849(m,b+8,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[73]))
c= *_i32(a,uint32(b)+8)
h=Fn11970(m,g,c,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn11415(m,c)
a=m.M
j=m.ExcPending
if j==0{m.G0=b+16
return
}
a:return
}
func Fn14085(m*base.Module)int32{a:=m.M
var g,c,d,h,e,b,f,i int32
g=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if g==0{c=64
d=m.Gophper.User_ids(m,int32(28120000),c)
a=m.M
h=1
*(*uint8)(unsafe.Add(a,_consts[74]))=uint8(h)
e=0
if e<d{b=d
}else{b=e
}
if 64<=b{f=c
}else{f=b
}
*(*int32)(unsafe.Add(a,_consts[75]))=f
}else{}
i= *(*int32)(unsafe.Add(a,_consts[76]))
return i
}
func Fn14086(m*base.Module)int32{a:=m.M
var g,c,d,h,e,b,f,i int32
g=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if g==0{c=64
d=m.Gophper.User_ids(m,int32(28120000),c)
a=m.M
h=1
*(*uint8)(unsafe.Add(a,_consts[74]))=uint8(h)
e=0
if e<d{b=d
}else{b=e
}
if 64<=b{f=c
}else{f=b
}
*(*int32)(unsafe.Add(a,_consts[75]))=f
}else{}
i= *(*int32)(unsafe.Add(a,_consts[77]))
return i
}
func Fn14122(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,c,a,e int32
_=e
d=m.G0
c=272
a=d-c
m.G0=a
base.MemoryFill(m,a+140,int32(0),int32(128))
*(*int32)(unsafe.Add(b,uint32(a)+268))=268435456
*(*int32)(unsafe.Add(b,uint32(a)+136))=l1
e=Fn14121(m,l0,a+136,a)
b=m.M
m.G0=a+c
return
}
func Fn14152(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,c,g,h int32
var i,j,k,l int64
d=m.G0
b=d-32
m.G0=b
Fn14153(m,b+16,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn14154(m,b+16,b,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if l0!=0{goto c
}
b:Fn31597(m,b+16)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn31597(m,b)
a=m.M
h=m.ExcPending
if h==0{m.G0=b+32
return
}
a:return
c:c=b+16
i= *_i64(a,uint32(l0)+8)
j= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l0)+8)=j
k= *_i64(a,uint32(l0))
l= *_i64(a,uint32(c))
*_i64(a,uint32(l0))=l
*_i64(a,uint32(c))=k
*_i64(a,uint32(c)+8)=i
goto b
goto b
}
func Fn14153(m*base.Module,l0 int32,l1 int32){var a,c,b,d,e,f,g int32
a=Fn31610(m,l0,8)
c=m.ExcPending
if c!=0{goto a
}
if a!=0{goto c
}
b=Fn31610(m,l1,8)
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto d
}
return
b:Fn14151(m)
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn14149(m,9722699)
f=m.ExcPending
if f!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
c:if a== -2{goto e
}
goto b
d:if b!= -2{goto b
}
Fn14149(m,9722699)
e=m.ExcPending
if e!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14168(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,i,f,g,a,h,j int32
var k float64
c= *(*int32)(unsafe.Add(b,uint32(l0)))
if c==0{a=0
}else{d=c-1
e=d*28
i= *(*int32)(unsafe.Add(b,uint32(l0)+12))
f= *(*int32)(unsafe.Add(b,uint32(i+d<<2)))
if f!=0{g=e-base.I32_clz(f)+32
}else{g=e
}
a=g
}
if a==0{return 1
}
if l1&(l1-1)==0{h=base.I32_ctz(l1)
j=base.I32_div_u_s(h+a-1,h)
return j
}
k=Fn37884(m,base.F64_convert_i32_s(l1))
b=m.M
return base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_s(a),k),float64(1e-06)))+1
}
func Fn14292(m*base.Module,l0 int32)int32{c:=m.M
var d,e,h,a,f,i,g,b int32
d=0
e= *(*int32)(unsafe.Add(c,_consts[78]))
if e==d{b=d
goto a
}
h= *(*int32)(unsafe.Add(c,_consts[79]))
a=h
f=e
b:i= *(*int32)(unsafe.Add(c,uint32(a+68)))
if i==l0{b=a
goto a
}
g=f-1
if g!=0{a=a+176
f=g
goto b
}
b=0
a:return b
}
func Fn14298(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b))=l3+20
d= *(*int32)(unsafe.Add(a,_consts[80]))
Fn14294(m,d,8635152,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if l0&81==0{goto b
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if f==0{goto b
}
Fn37793(m,1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
b:m.G0=b+16
return
}
func Fn14343(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,c,f,g,h,i,j int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
c=b-48
f=int32(*_u8(a,uint32(b-40)))
if f==0{goto d
}
e:h= *(*int32)(unsafe.Add(a,_consts[62]))
if h==0{goto f
}
a:return
c:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
b:return
d:Fn14341(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
goto e
f:i=1
*_u8(a,uint32(b-39))=uint8(i)
Fn14341(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn14441(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,a,e int32
c=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(c)
if c==0{return
}
d=1
a=0
for{e=int32(*(*uint8)(unsafe.Add(b,uint32(a+(l1+d)))))
*(*uint8)(unsafe.Add(b,uint32(a+(l0+d))))=uint8(e)
if e!=0{a=a+1
continue
}
break
break
}
return
}
func Fn14495(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+uint32(_consts[82]))
if b==0{goto a
}
Fn14482(m,l0)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
d= *_i32(a,uint32(l0)+420)
if d==2{goto a
}
e= *_i32(a,uint32(l0)+uint32(_consts[84]))
Fn14471(m,10,e)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g= *_i32(a,uint32(l0)+uint32(_consts[85]))
*_i32(a,uint32(l0)+uint32(_consts[85]))=g+1
a:h= *_i32(a,uint32(l0)+uint32(_consts[83]))
if l1!=h{goto c
}
d:return
b:return
c: *_i32(a,uint32(l0)+uint32(_consts[83]))=l1
goto d
}
func Fn14496(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+uint32(_consts[82]))
if b!=0{goto a
}
b:d= *_i32(a,uint32(l0)+420)
if d!=2{goto c
}
d:h= *_i32(a,uint32(l0)+uint32(_consts[83]))
if l1!=h{goto e
}
f:return
a:Fn14482(m,l0)
a=m.M
c=m.ExcPending
if c==0{goto b
}
g:return
c:e= *_i32(a,uint32(l0)+uint32(_consts[84]))
Fn14471(m,10,e)
a=m.M
f=m.ExcPending
if f!=0{goto g
}
g= *_i32(a,uint32(l0)+uint32(_consts[85]))
*_i32(a,uint32(l0)+uint32(_consts[85]))=g+1
goto d
e: *_i32(a,uint32(l0)+uint32(_consts[83]))=l1
goto f
}
func Fn14590(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,r,g,h,i,c,j,s,k,l,n,d,o,t int32
var p,q,u,v int32
e= *_i32(a,uint32(l1)+20)
if e!=0{goto b
}
c:h=0
d:i= *_i32(a,uint32(l1)+20)
if i!=0{goto e
}
f:l=0
g:n= *_i32(a,uint32(l1)+20)
if n!=0{goto h
}
i:q=0
j:if h==0{goto k
}
l:if l|q==0{goto m
}
a:return
b:b=e
n:f= *_i32(a,uint32(b)+4)
if f==0{goto o
}
r= *_i32(a,uint32(f))
if r==60{h=b
goto d
}
o:g= *_i32(a,uint32(b))
if g!=0{b=g
goto n
}
goto c
e:c=i
p:j= *_i32(a,uint32(c)+4)
if j==0{goto q
}
s= *_i32(a,uint32(j))
if s==124{l=c
goto g
}
q:k= *_i32(a,uint32(c))
if k!=0{c=k
goto p
}
goto f
h:d=n
r:o= *_i32(a,uint32(d)+4)
if o==0{goto s
}
t= *_i32(a,uint32(o))
if t==68{q=d
goto j
}
s:p= *_i32(a,uint32(d))
if p!=0{d=p
goto r
}
goto i
k:Fn14615(m,l0,l1,8867711)
a=m.M
u=m.ExcPending
if u==0{goto l
}
t:return
m:Fn14615(m,l0,l1,8798766)
a=m.M
v=m.ExcPending
if v!=0{goto t
}
goto a
goto a
}
func Fn14667(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,d,b,c,h,t,u,v,i,j,k,l,e,n,w,f int32
var x,y,o,p,z,A,q,r,s int32
g= *_i32(a,uint32(l1))
if g!=0{goto a
}
b:return 0
a:d=l1+4
b=g
c:c= *_i32(a,uint32(l0)+24)
if c==0{goto d
}
h=int32(*_i8(a,uint32(c)))
t=Fn14713(m,h)
a=m.M
u=int32(*_i8(a,uint32(b)))
v=Fn14713(m,u)
a=m.M
if t==v{goto e
}
o=c
p=b
f:z=int32(*_i8(a,uint32(o)))
A=int32(*_i8(a,uint32(p)))
if A<z{goto g
}
q= -1
h:r=q
i:if r==0{return 1
}
d:s= *_i32(a,uint32(d))
if s!=0{d=d+4
b=s
goto c
}
goto b
e:i=c
j=b
k=h
j:if k&255==0{goto k
}
l=1
e=i+l
n=int32(*_i8(a,uint32(e)))
w=Fn14713(m,n)
a=m.M
f=j+l
x=int32(*_i8(a,uint32(f)))
y=Fn14713(m,x)
a=m.M
if w==y{i=e
j=f
k=n
goto j
}
o=e
p=f
goto f
k:r=0
goto i
g:q=1
goto h
}
func Fn15121(m*base.Module,l0 int32){a:=m.M
var g,h,i,b,c,d,e,j,f,k,l,n,o int32
g=m.G0
h=m.G4
if g-h<65536{goto a
}
i=m.G0
m.G0=i-32
if l0!=0{goto b
}
c:o=m.G0
m.G0=o+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0))
if b!= -1{goto d
}
e:l= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[l].(func(*base.Module,int32))(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
goto c
d:c= *_i32(a,uint32(b))
if c!= -1{goto g
}
h:d= *_i32(a,uint32(b)+4)
if d!= -1{goto i
}
j:e= *_i32(a,uint32(b)+8)
if e!= -1{goto k
}
l:j= *_i32(a,uint32(b)+20)
Fn38023(m,j)
a=m.M
f= *_i32(a,uint32(b)+24)
k= *_i32(a,uint32(b)+20)
if f!=k{goto m
}
n:Fn38023(m,b)
a=m.M
goto e
g:Fn37849(m,c)
a=m.M
goto h
i:Fn37849(m,d)
a=m.M
goto j
k:Fn37849(m,e)
a=m.M
goto l
m:Fn38023(m,f)
a=m.M
goto n
f:return
}
func Fn15143(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h int32
_=g
c=m.G0
b=c-16
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[87]))
if d==0{e= *(*int32)(unsafe.Add(a,_consts[88]))
*(*int32)(unsafe.Add(a,_consts[87]))=e
}else{}
*_i32(a,uint32(b)+12)=l2
f= *(*int32)(unsafe.Add(a,_consts[87]))
g=Fn38011(m,f,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=b+16
return
}
func Fn15438(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,c int32
d=0
b=Fn15436(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{c=d
goto b
}
f= *_i32(a,uint32(b)+4)
switch f-2{case 0:goto c
default:c=d
case 14:goto d
}
b:return c
a:return 0
d:i= *_i32(a,uint32(b)+48)
j=Fn15578(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=j
goto b
c:g=Fn15408(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
}
func Fn15439(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,e,f,g,h,i,j,k,d int32
c=0
b=Fn15396(m,l0,l1,c,1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{d=c
goto b
}
f= *_i32(a,uint32(b)+4)
switch f-2{case 0:goto c
default:d=c
case 14:goto d
}
b:return d
a:return 0
d:i= *_i32(a,uint32(b)+48)
j=Fn15578(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=j
goto b
c:g=Fn15408(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
}
func Fn15440(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,c int32
d=0
b=Fn15396(m,l0,l1,l2,1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{c=d
goto b
}
f= *_i32(a,uint32(b)+4)
switch f-2{case 0:goto c
default:c=d
case 14:goto d
}
b:return c
a:return 0
d:i= *_i32(a,uint32(b)+48)
j=Fn15578(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=j
goto b
c:g=Fn15408(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
}
func Fn15493(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,c,f,g,h int32
d= *(*int32)(unsafe.Add(a,_consts[89]))
b=m.T0[d].(func(*base.Module,int32)int32)(m,8)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b: *_i64(a,uint32(b))=0
if l0==0{goto d
}
c=Fn15578(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c!=0{goto e
}
g= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d:return b
e:return b
}
func Fn15558(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b,l int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
f= *(*int32)(unsafe.Add(a,_consts[90]))
if f!=0{goto b
}
j=Fn15555(m,l0,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
b=j
d:l=m.G0
m.G0=l+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:g= *(*int32)(unsafe.Add(a,_consts[90]))
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
i=m.ExcPending
if i==0{b=h
goto d
}
c:return 0
}
func Fn15559(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,f,g,h,d,i,e,a int32
c= -1
if l0==0{a=c
goto a
}
if l1==0{a=c
goto a
}
*(*int32)(unsafe.Add(b,_consts[91]))=0
f=Fn37951(m,l1,1,l2,l0)
b=m.M
g=m.ExcPending
if g!=0{goto b
}
if uint32(l2)<=uint32(f){a=l2
goto a
}
h= *(*int32)(unsafe.Add(b,_consts[91]))
d=h-2
if uint32(d)<=73{goto c
}
e=1500
d:a=0-e
a:return a
b:return 0
c:i=int32(*(*uint16)(unsafe.Add(b,uint32(d<<1)+uint32(_consts[92]))))
e=i
goto d
}
func Fn15562(m*base.Module,l0 int32)int32{a:=m.M
var b,g,i,h,j,k,d,e,l,n,f,c int32
b=0
if l0==b{c=b
goto a
}
g= *_i32(a,uint32(l0)+16)
if g==0{c=b
goto a
}
i= *_i32(a,uint32(l0)+12)
if i!=0{goto c
}
k= *_i32(a,uint32(l0)+28)
if k!=0{c=b
goto a
}
d=g
d:e=0
if d==e{f=e
goto b
}
l=int32(*_u8(a,uint32(d)+20))
if l&3!=0{f=e
goto b
}
n= *_i32(a,uint32(d))
f=n
b:c=f
a:return c
c:h= *_i32(a,uint32(l0)+20)
if h==0{c=b
goto a
}
j= *_i32(a,uint32(l0)+28)
if j!=0{c=b
goto a
}
d=h
goto d
}
func Fn15563(m*base.Module,l0 int32)int32{a:=m.M
var b,g,i,h,j,k,d,e,l,n,f,c int32
b=0
if l0==b{c=b
goto a
}
g= *_i32(a,uint32(l0)+16)
if g==0{c=b
goto a
}
i= *_i32(a,uint32(l0)+12)
if i!=0{goto c
}
k= *_i32(a,uint32(l0)+28)
if k!=0{c=b
goto a
}
d=g
d:e=0
if d==e{f=e
goto b
}
l=int32(*_u8(a,uint32(d)+20))
if l&3!=0{f=e
goto b
}
n= *_i32(a,uint32(d)+8)
f=n
b:c=f
a:return c
c:h= *_i32(a,uint32(l0)+20)
if h==0{c=b
goto a
}
j= *_i32(a,uint32(l0)+28)
if j!=0{c=b
goto a
}
d=h
goto d
}
func Fn15581(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,b,c,f,d int32
if l0==l1{goto a
}
if l0==0{goto b
}
if l1==0{goto c
}
a=l0
b=l1
d:c=int32(*(*uint8)(unsafe.Add(e,uint32(a))))
f=int32(*(*uint8)(unsafe.Add(e,uint32(b))))
if c!=f{goto e
}
d=1
if c!=0{a=a+d
b=b+d
goto d
}
return 1
a:return 1
b:return 0
c:return 0
e:return 0
}
func Fn15627(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,e,d,g,f,h int32
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0)+8)
if c!=0{goto d
}
f=c
e: *_i32(a,uint32(l0)+32)=0
Fn15617(m,l0,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d:b=c
f:e=0
*_i32(a,uint32(b)+32)=e
*_i32(a,uint32(b)+8)=e
d= *_i32(a,uint32(b))
Fn15617(m,b,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d!=0{b=d
goto f
}
f=d
goto e
a:return
}
func Fn15697(m*base.Module,l0 int32){a:=m.M
var b,e,d,f,c,g int32
if l0==0{goto c
}
d= *_i32(a,uint32(l0)+20)
if d!=0{goto d
}
c=0
Fn15147(m,c,c,c,1,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return
c:b=0
Fn15147(m,b,b,b,1,b)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
d:Fn15273(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn15712(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,f,b,c,g,h int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+272)
if b==0{goto a
}
c= *_i32(a,uint32(b)+44)
if c==0{goto a
}
m.T0[c].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn15713(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,b,c,g,h int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+272)
if b==0{goto a
}
c= *_i32(a,uint32(b)+48)
if c==0{goto a
}
m.T0[c].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn15714(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,b,c,g,h int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+272)
if b==0{goto a
}
c= *_i32(a,uint32(b)+52)
if c==0{goto a
}
m.T0[c].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn15717(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,g,f,h,b,i,c int32
d=0
if l1==d{c=d
goto b
}
e=Fn15578(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if e!=0{c=e
goto b
}
f= *_i32(a,uint32(l0)+20)
if f!=0{goto d
}
b=0
Fn15147(m,b,b,b,1,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
c=0
b:return c
a:return 0
d:Fn15273(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
goto c
}
func Fn15730(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,c int32
d=0
if l0==d{goto c
}
e= *_i32(a,uint32(l0)+64)
if e==0{c=d
goto a
}
f=1
g= *_i32(a,uint32(l0)+68)
if g!=0{goto d
}
b=e
e:h= *_i32(a,uint32(b)+4)
if h==1{goto f
}
b:c=0
a:return c
c:return-1
d:b=g
goto e
f:i= *_i32(a,uint32(b)+44)
if i!=0{c=f
goto a
}
j= *_i32(a,uint32(b)+48)
if j!=0{c=f
goto a
}
goto b
goto b
}
func Fn15795(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var b,d,g,c,h,e,f,a int32
b= -1
if l1==0{a=b
goto a
}
if l2==0{a=b
goto a
}
d=Fn16059(m,l1,9151943)
g=m.ExcPending
if g!=0{goto b
}
if d==0{a=b
goto a
}
c=Fn16062(m,d,l2,l3,l4)
h=m.ExcPending
if h!=0{goto b
}
switch c{case 0:goto c
default:case 2:a=c
goto a
}
e=0
if c<=e{goto d
}
f=e
e:a=f
a:return a
b:return 0
c:return 1
d:f= -1
goto e
}
func Fn15804(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
if l0!=0{goto b
}
c:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0))
if b!=0{goto d
}
e:h= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto f
}
goto c
d:f= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
g=m.ExcPending
if g==0{goto e
}
f:return
}
func Fn15805(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,c,f,g,h int32
if l0==0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[89]))
b=m.T0[d].(func(*base.Module,int32)int32)(m,160)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto c
}
base.MemoryFill(m,b,int32(0),int32(160))
g=Fn15578(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+68)=g
return b
b:return 0
a:return 0
c:c=0
Fn15147(m,c,c,c,18,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return 0
}
func Fn15978(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
c= *_i32(a,uint32(b)+44)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32,int32))(m,g,l1)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn15979(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
c= *_i32(a,uint32(b)+48)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32))(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn15980(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
c= *_i32(a,uint32(b)+52)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32))(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn15981(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
c= *_i32(a,uint32(b)+76)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32,int32,int32))(m,g,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn15982(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
c= *_i32(a,uint32(b)+80)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32,int32))(m,g,l1)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn15990(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
c= *_i32(a,uint32(b)+64)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32,int32))(m,g,l1)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn16057(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,e int32
var c int64
d= *(*int32)(unsafe.Add(b,_consts[89]))
a=m.T0[d].(func(*base.Module,int32)int32)(m,32)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{c=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=21
}else{}
return a
}
func Fn16205(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,e,d,f,g,h,i,b int32
a=0
if l0==a{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if e==0{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(e)+4))
if d==0{b=a
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(d)+4))
if f!=1{b=a
goto a
}
if l1==0{goto b
}
i= *(*int32)(unsafe.Add(c,uint32(l1)+24))
b=i
a:return b
b:g= *(*int32)(unsafe.Add(c,uint32(e)))
if d==g{b=a
goto a
}
h= *(*int32)(unsafe.Add(c,uint32(d)+44))
return h
}
func Fn16238(m*base.Module,l0 int32)int32{a:=m.M
var g,q,h,i,r,C,s,b,t,j,k,u,D,v,c,w int32
var l,n,x,E,y,d,z,o,p,A,F,B,e,f int32
if l0==0{goto f
}
g=1
q=8969035
if l0==q{goto g
}
if l0==0{goto h
}
h=l0
i=q
i:r=int32(*_u8(a,uint32(h)))
C=int32(*_u8(a,uint32(i)))
if r!=C{goto j
}
s=1
if r!=0{h=h+s
i=i+s
goto i
}
b=1
a:if b!=0{f=g
goto b
}
t=8451051
if l0==t{goto k
}
if l0==0{goto l
}
j=l0
k=t
m:u=int32(*_u8(a,uint32(j)))
D=int32(*_u8(a,uint32(k)))
if u!=D{goto n
}
v=1
if u!=0{j=j+v
k=k+v
goto m
}
c=1
c:if c!=0{f=g
goto b
}
w=8489593
if l0==w{goto o
}
if l0==0{goto p
}
l=l0
n=w
q:x=int32(*_u8(a,uint32(l)))
E=int32(*_u8(a,uint32(n)))
if x!=E{goto r
}
y=1
if x!=0{l=l+y
n=n+y
goto q
}
d=1
d:if d!=0{f=g
goto b
}
z=8719974
if l0==z{goto s
}
if l0==0{goto t
}
o=l0
p=z
u:A=int32(*_u8(a,uint32(o)))
F=int32(*_u8(a,uint32(p)))
if A!=F{goto v
}
B=1
if A!=0{o=o+B
p=p+B
goto u
}
e=1
e:f=base.B2i32(e!=0)
b:return f
f:return 0
g:b=1
goto a
h:b=0
goto a
j:b=0
goto a
k:c=1
goto c
l:c=0
goto c
n:c=0
goto c
o:d=1
goto d
p:d=0
goto d
r:d=0
goto d
s:e=1
goto e
t:e=0
goto e
v:e=0
goto e
}
func Fn16310(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f,g int32
var h,i,j,k int64
c= *(*int32)(unsafe.Add(b,uint32(l0)))
if c==0{goto a
}
a=c
b:d=0
e= *(*int32)(unsafe.Add(b,uint32(a)+12))
if e==d{f=d
goto c
}
h= *(*int64)(unsafe.Add(b,uint32(a)))
i= *(*int64)(unsafe.Add(b,uint32(l1)))
if h!=i{a=e
goto b
}
f=a
c:j= *(*int64)(unsafe.Add(b,uint32(a)))
k= *(*int64)(unsafe.Add(b,uint32(l1)))
if j==k{goto d
}
g=f
e:return g
a:return 0
d:g=a
goto e
}
func Fn16353(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,c,h int32
d= *_i32(a,uint32(l0))
Fn18829(m,d,9135520,233)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
*_i32(a,uint32(l0))=b
if l1==b{goto b
}
f= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(l1))
c=Fn18841(m,f,g,9135520,237)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l0))=c
return base.B2i32(c!=0)
}
a:return 0
b:return 1
}
func Fn16410(m*base.Module){a:=m.M
var b,c,d,e,f,g int32
_=b
b=Fn16390(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn37972(m,27899088,9,64,10554)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn37972(m,27899664,167,64,10554)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn37972(m,27910352,2,64,10554)
a=m.M
f=m.ExcPending
if f==0{g=1
*(*uint8)(unsafe.Add(a,_consts[93]))=uint8(g)
return
}
a:return
}
func Fn16432(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,b,e int32
if 33<=uint32(l2){goto b
}
*_i32(a,uint32(l0)+240)=l2
if l2!=0{goto c
}
d:return
b:Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9133944,1039,8448168)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,20,273,b,b)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
c:base.MemoryCopy(m,l0+244,l1,l2)
goto d
}
func Fn16449(m*base.Module,l0 int32)int32{b:=m.M
var e,f,g,d,a,h,i,j,k,c,l int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
d= -1
a= *(*int32)(unsafe.Add(b,uint32(l0)))
if a==0{c=d
goto a
}
h= *(*int32)(unsafe.Add(b,uint32(a)))
if h!=0{c=d
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(a)+56))
j=m.T0[i].(func(*base.Module,int32)int32)(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto c
}
c=j
a:l=m.G0
m.G0=l+32
return c
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn16456(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b,l int32
c=0
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{b=c
goto a
}
g= *_i32(a,uint32(l0))
if g!=0{b=c
goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[94]))
i= *_i32(a,uint32(l0)+uint32(_consts[95]))
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,h)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
b=j
a:l=m.G0
m.G0=l+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn16469(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,c,e int32
if l0!=0{goto a
}
b:b=0
*_i32(a,uint32(l1))=b
*_i32(a,uint32(l2))=b
return
c:c= *_i32(a,uint32(l0)+908)
*_i32(a,uint32(l1))=c
if c==0{goto d
}
e= *_i32(a,uint32(l0)+912)
*_i32(a,uint32(l2))=e
return
a:d= *_i32(a,uint32(l0))
if d==0{goto c
}
goto b
d: *_i32(a,uint32(l2))=0
return
}
func Fn16489(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,k,c int32
b=0
if l1|l2==b{c=b
goto a
}
if l1!=0{goto d
}
e:if l2!=0{goto f
}
b:c=1
a:return c
d:d= *_i32(a,uint32(l0)+20)
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+672)
g=Fn19834(m,d,l1,e,f)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
if g==0{c=b
goto a
}
goto e
c:return 0
f:i= *_i32(a,uint32(l0)+20)
j=Fn19835(m,i,l2)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if j==0{c=b
goto a
}
goto b
goto b
}
func Fn16511(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,i,c,d,j,k,e,f int32
g=int32(*_u8(a,uint32(l0)))
if g&32!=0{goto a
}
f= -2
b:return f
a:b= *_i32(a,uint32(l0)+12)
if b!=0{goto c
}
c=1
d:d= *_i32(a,uint32(l0)+16)
if d!=0{goto e
}
e=c
f:f=base.B2i32(0<e)
goto b
c:h=Fn16545(m,b,l1,1)
a=m.M
i=m.ExcPending
if i==0{c=h
goto d
}
g:return 0
e:j=Fn16542(m,d,l1,1)
a=m.M
k=m.ExcPending
if k!=0{goto g
}
e=j
goto f
}
func Fn16535(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,g,b,f,d,h,i,j,k,l int32
e= *_i32(a,uint32(l0)+56)
if e!=0{b=e
goto a
}
c=Fn19435(m)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if c!=0{goto e
}
f: *_i32(a,uint32(l0)+56)=c
if c!=0{b=c
goto a
}
return 0
a:f=10580
d= *_i32(a,uint32(b)+16)
if d==f{goto c
}
h= *_i32(a,uint32(b))
if h<2{goto c
}
*_i32(a,uint32(b)+8)=0
c: *_i32(a,uint32(b)+16)=f
i=Fn16379(m,b,l1,1)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(b)+16)
if k==d{goto d
}
l= *_i32(a,uint32(b))
if l<2{goto d
}
*_i32(a,uint32(b)+8)=0
d: *_i32(a,uint32(b)+16)=d
return i
b:return 0
e: *_i32(a,uint32(c)+24)=10610
goto f
}
func Fn16597(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,b,e,i,c,f,g int32
d= *_i32(a,uint32(l1))
h= *_i32(a,uint32(d))
b=int32(*_u16(a,uint32(h)+16))
e= *_i32(a,uint32(l0))
i= *_i32(a,uint32(e))
c=int32(*_u16(a,uint32(i)+16))
if b!=c{return base.B2i32(uint32(b)<uint32(c))-base.B2i32(uint32(c)<uint32(b))
}
f= *_i32(a,uint32(e)+4)
g= *_i32(a,uint32(d)+4)
return base.B2i32(uint32(g)<uint32(f))-base.B2i32(uint32(f)<uint32(g))
}
func Fn16606(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,c,h,b,d,e int32
if l1!=0{goto b
}
c:e=0
d:return e
a:if l2==0{e=1
goto d
}
*_i32(a,uint32(l2))=d
return 1
b:f= *_i32(a,uint32(l1)+12)
if f==0{goto e
}
g= *_i32(a,uint32(l1)+16)
c=g&255
if uint32(c)<=14{goto f
}
b=0
g:if b!=0{d=b
goto a
}
goto c
e:d=0
goto a
f:h= *_i32(a,uint32(l0+c<<2)+840)
b=h
goto g
}
func Fn16607(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,f,b,g,h,i,j,e,k,c int32
d=0
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+4)
h=Fn16385(m,l1,b+12,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{c=d
goto b
}
j= *_i32(a,uint32(b)+12)
e=Fn16608(m,l0,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if e==0{c=d
goto b
}
*_i32(a,uint32(l0)+740)=e
c=1
b:m.G0=b+16
return c
a:return 0
}
func Fn16661(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,b,e,f,g int32
if 16385<=uint32(l3){goto b
}
*_i32(a,uint32(l0)+52)=1
f=Fn16662(m,l0,l1,l2,l3,l4)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return f
b:Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9135660,617,8581059)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
e=m.ExcPending
if e==0{return-1
}
a:return 0
}
func Fn16677(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l5)+944)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(l5)+32)
g= *_i32(a,uint32(l5)+948)
m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,l4,f,g)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return
}
func Fn16915(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f int32
c= *_i32(a,uint32(l0)+168)
switch c-3{case 0,4:goto b
default:}
Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9121391,4533,9142970)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn16899(m,l0,80,786689,b,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return 0
b: *_i32(a,uint32(l0)+168)=7
return 1
a:return 0
}
func Fn16941(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,i,b,c,d,e,f int32
if l1!=l2{goto a
}
f=0
b:return f
a:g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(g)+116)
i=int32(*_u8(a,uint32(h)+40))
if i&8==0{goto c
}
if l1==256{goto d
}
c=l1
e:if l2==256{goto f
}
d=l2
g:if d<c{goto h
}
e=1
i:f=e
goto b
c:if l1<l2{goto j
}
b=1
k:return b
j:b= -1
goto k
d:c=65280
goto e
f:d=65280
goto g
h:e= -1
goto i
}
func Fn16947(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c int64
var d,e,f,g,b,h int32
c=int64(*_i32(a,uint32(l0)+2612))
d=Fn18870(m,l1,c,1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{goto b
}
*_i32(a,uint32(l0)+2612)= -1
return 1
a:return 0
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9133899,690,8895609)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=0
Fn16899(m,l0,80,786691,b,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
}
func Fn17052(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+12)
if b&16==0{goto b
}
c:if b&128!=0{goto a
}
Fn18829(m,l0,9134288,369)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
a:return
b:c= *_i32(a,uint32(l0)+8)
Fn18829(m,c,9134288,367)
a=m.M
d=m.ExcPending
if d==0{goto c
}
d:return
}
func Fn17076(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,f,e,g,b int32
a=0
if l1<a{b=a
}else{if l0==0{b=a
}else{d=int32(uint32(l1)>>3)
f= *(*int32)(unsafe.Add(c,uint32(l0)))
if f<=d{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if e==0{b=a
}else{g=int32(*(*uint8)(unsafe.Add(c,uint32(e+d))))
b=base.B2i32(g&int32(base.Ui32(int32(128))>>(uint(l1&7)%32))!=0)
}
}
}
}
return b
}
func Fn17143(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,d,e int32
if l0!=0{goto b
}
c:if l1==0{goto a
}
b= *_i32(a,uint32(l3)+4)
if b==0{goto d
}
d= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=d
if l2==0{goto a
}
e= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l2))=e
a:return
b:c= *_i32(a,uint32(l3))
*_i32(a,uint32(l0))=c
goto c
d: *_i32(a,uint32(l1))= -1
return
}
func Fn17226(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,d,c,e,f int32
a=Fn18827(m,56,9129035,39)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto c
}
b:Fn18829(m,a,9129035,43)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
return 0
d: *(*int32)(unsafe.Add(b,uint32(a)))=l0
return a
a:return 0
c:c=Fn18840(m,l1,9129035,42)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=c
if c!=0{goto d
}
goto b
goto b
}
func Fn17257(m*base.Module,l0 int32)int32{a:=m.M
var d,e,b,f,g,c int32
_=f
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+24)
if d!=0{goto c
}
d:return 1
b:return 0
c:e= *_i32(a,uint32(l0)+20)
if e==0{goto a
}
b= *_i32(a,uint32(l0)+40)
if b==0{goto a
}
f=Fn37923(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
c=0
*_i32(a,uint32(l0)+28)=c
*_i32(a,uint32(l0)+40)=c
a: *_i32(a,uint32(l0)+20)=0
goto d
e:return 0
}
func Fn17276(m*base.Module,l0 int32)int32{a:=m.M
var d,e,b,f,c,g,h int32
_=f
if l0==0{return 0
}
d= *_i32(a,uint32(l0)+24)
if d!=0{e= *_i32(a,uint32(l0)+20)
if e!=0{b= *_i32(a,uint32(l0)+36)
if 0<=b{f=Fn14042(m,b)
a=m.M
}else{}
}else{}
c=0
*_i32(a,uint32(l0)+28)=c
*_i32(a,uint32(l0)+20)=c
}else{}
g= *_i32(a,uint32(l0)+40)
Fn18829(m,g,9128018,101)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
*_i32(a,uint32(l0)+40)=0
return 1
}
func Fn17514(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
c= *_i32(a,uint32(l0)+8)
if c!=0{goto b
}
g= *_i32(a,uint32(l0)+4)
if l1!=0{goto c
}
d:return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9120591,477,8576975)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,46,124,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:h= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l1))=h
goto d
}
func Fn17567(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,b,e,f,g int32
d= *_i32(a,uint32(l0))
c= *_i32(a,uint32(d)+20)
if c==0{return-1
}
b=m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,16384,l2,l3)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if 0<b{f= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=f+l3
g= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=g+b
}else{}
return b
}
func Fn17568(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,g,a,e,f,h,i,c int32
b=0
g=m.G0
a=g-16
m.G0=a
if l0==b{c=b
goto a
}
if l1==0{c=b
goto a
}
*(*int32)(unsafe.Add(d,uint32(a)+4))=l1
e=0
*(*int32)(unsafe.Add(d,uint32(a)+8))=e
f= *(*int32)(unsafe.Add(d,uint32(l0)+8))
if f==e{c=b
goto a
}
h=Fn18716(m,f,a+4)
d=m.M
i=m.ExcPending
if i!=0{goto b
}
c=h
a:m.G0=a+16
return c
b:return 0
}
func Fn17595(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,g,c,h int32
d= *(*int32)(unsafe.Add(a,_consts[96]))
b=m.T0[d].(func(*base.Module,int32)int32)(m,27910572)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+24)=l0
return b
a:return 0
b:Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9134044,191,8429306)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,14,524302,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return b
}
func Fn17608(m*base.Module){a:=m.M
var b,e,f,g,c,h,d int32
b=Fn19023(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[97]))=b
if b!=0{goto b
}
Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9132328,68,8809563)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
Fn17930(m,14,524303,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
c: *(*int32)(unsafe.Add(a,_consts[98]))=d
return
a:return
b:d=1
goto c
}
func Fn17664(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
if l1==0{goto c
}
b= *_i32(a,uint32(l0)+40)
c=Fn17312(m,l1,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{return 0
}
c:if l2==0{goto b
}
e= *_i32(a,uint32(l0)+68)
f=Fn17312(m,l2,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto b
}
return 0
a:return 0
b:if l3==0{goto d
}
h= *_i32(a,uint32(l0)+72)
i=Fn17312(m,l3,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{return 0
}
d:return 1
}
func Fn17684(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,o,x,d,y,z,A,B,C,e,p,D,q,f,E,b int32
var r,c,g,h,s,t,F,G,i,j,k,u,H,I,l,J int32
var K,v,w int32
n=0
o= *_i32(a,uint32(l0)+40)
Fn17286(m,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=Fn17288(m,l4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{e=n
goto b
}
z=Fn17658(m,d,l3,o,l4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{e=n
goto b
}
B=Fn17657(m,l1,l2,d,o,l4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=base.B2i32(B!=0)
b:if l4!=0{goto f
}
c:return e
a:return 0
f:p= *_i32(a,uint32(l4)+36)
if p!=0{goto g
}
D= *_i32(a,uint32(l4)+24)
q=D-1
*_i32(a,uint32(l4)+24)=q
f= *_i32(a,uint32(l4)+32)
E= *_i32(a,uint32(l4)+20)
b= *_i32(a,uint32(E+q<<2))
if uint32(f)<=uint32(b){goto d
}
r= *_i32(a,uint32(l4)+12)
c=f-b
*_i32(a,uint32(l4)+12)=r-c
g=1
h=(r-g)&15
if c&g==0{i=c
j=h
goto e
}
s=1
t=c-s
if h!=0{i=t
j=h-s
goto e
}
F= *_i32(a,uint32(l4)+4)
G= *_i32(a,uint32(F)+320)
*_i32(a,uint32(l4)+4)=G
i=t
j=15
e:if f==b+g{goto d
}
k=j
u=i
h:if k==0{goto i
}
l=k-1
j:if l!=0{goto k
}
J= *_i32(a,uint32(l4)+4)
K= *_i32(a,uint32(J)+320)
*_i32(a,uint32(l4)+4)=K
v=15
l:w=u-2
if w!=0{k=v
u=w
goto h
}
d: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=b
goto c
g: *_i32(a,uint32(l4)+36)=p-1
goto c
i:H= *_i32(a,uint32(l4)+4)
I= *_i32(a,uint32(H)+320)
*_i32(a,uint32(l4)+4)=I
l=15
goto j
k:v=l-1
goto l
}
func Fn17730(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,b,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(f))
h= *_i32(a,uint32(g)+168)
b=m.T0[h].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if b==1{j= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=j+1
}else{}
k=m.G0
m.G0=k+32
return b
}
}
func Fn17756(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
if l0!=0{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(l0))
b= *_i32(a,uint32(f)+48)
if b!=0{goto d
}
e:Fn18829(m,l0,9134136,780)
a=m.M
h=m.ExcPending
if h!=0{goto f
}
goto c
d:m.T0[b].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g==0{goto e
}
f:return
}
func Fn17784(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,h,i,j,k,d,b int32
c=0
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+4)
if f!=407{b=c
goto a
}
g= *_i32(a,uint32(l0)+44)
if g==0{b=c
goto a
}
h= *_i32(a,uint32(l0)+48)
if h==0{b=c
goto a
}
i= *_i32(a,uint32(l0)+52)
if i==0{goto b
}
j= *_i32(a,uint32(l0)+56)
if j==0{b=c
goto a
}
k= *_i32(a,uint32(l0)+60)
if k!=0{goto c
}
d=683
d:b=d
a:return b
b:return 682
c:d=0
goto d
}
func Fn17808(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,e,f,g,h,c,i int32
d= *_i32(a,uint32(l4))
b= *_i32(a,uint32(d)+52)
if b!=0{goto b
}
Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9130372,47,8410925)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
Fn17930(m,16,152,c,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return-1
b:e=m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,0,l0,l1,l2,l3,l4)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
}
func Fn17827(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,b int32
c=0
d= *_i32(a,uint32(l0)+40)
e= *_i32(a,uint32(l1)+40)
f=Fn17312(m,d,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{b=c
goto b
}
h= *_i32(a,uint32(l0)+68)
i= *_i32(a,uint32(l1)+68)
j=Fn17312(m,h,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{b=c
goto b
}
l= *_i32(a,uint32(l0)+72)
n= *_i32(a,uint32(l1)+72)
o=Fn17312(m,l,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{b=c
goto b
}
q= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l0)+76)=q
b=1
b:return b
a:return 0
}
func Fn17851(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,b int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+40)
d= *_i32(a,uint32(c)+8)
Fn18829(m,d,9130532,79)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+40)
Fn18829(m,f,9130532,80)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=0
*_i32(a,uint32(l0)+28)=b
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+40)=b
return 1
b:return 0
a:return 0
}
func Fn17855(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e,f,g,h int32
_=g
c=Fn17250(m,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
b=Fn18826(m,8,9125165,25)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=1
return b
a:return 0
b:return 0
c:Fn18829(m,0,9125165,28)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn17198(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
}
func Fn17856(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e,f,g,h int32
_=g
c=Fn17258(m,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
b=Fn18826(m,8,9125165,25)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=1
return b
a:return 0
b:return 0
c:Fn18829(m,0,9125165,28)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn17198(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
}
func Fn17907(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+12)
if b!=0{goto d
}
e:Fn19451(m,b,11281)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9118660,210)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
Fn18829(m,f,9118660,211)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9118660,212)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
d: *_i32(a,uint32(b)+24)=11276
goto e
a:return
}
func Fn17913(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,b,i,j,k,c,l int32
_=j
d=Fn17910(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{goto c
}
f= *(*int32)(unsafe.Add(a,_consts[99]))
g= *_i32(a,uint32(f))
if g==1{goto d
}
e:return
a:return
c:return
d:h= *_i32(a,uint32(l0))
if h!=0{goto f
}
b:goto e
f:b=l0
g:i= *(*int32)(unsafe.Add(a,_consts[100]))
j=Fn18714(m,i,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=b+8
l= *_i32(a,uint32(c))
if l!=0{b=c
goto g
}
goto b
goto b
}
func Fn17952(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+16)
c=1
*_i32(a,uint32(l0)+16)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9124327,454)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
Fn18963(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9124327,457)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return
a:return
}
func Fn17968(m*base.Module,l0 int32)int32{a:=m.M
var b,c,f,g,h,e,d int32
b=0
if l0==b{d=b
goto a
}
c= *_i32(a,uint32(l0)+40)
if c==0{d=b
goto a
}
f= *_i32(a,uint32(c)+20)
Fn18030(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
Fn18831(m,c,8512,9133106,102)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
e=0
*_i32(a,uint32(l0)+40)=e
*_i32(a,uint32(l0)+20)=e
d=1
a:return d
b:return 0
}
func Fn17971(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,a,c,g,h,i,j,k,d,e int32
f=m.G0
a=f-16
m.G0=a
c= *(*int32)(unsafe.Add(b,uint32(l0)+40))
g=Fn18084(m,c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if g<=l2{goto b
}
e=0
c:m.G0=a+16
return e
a:return 0
b:i=Fn17994(m,c,l1,a+12)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(b,uint32(a)+12))
if i<=0{goto d
}
d=k
e:e=d
goto c
d:d= -1
goto e
}
func Fn18004(m*base.Module,l0 int32)int32{a:=m.M
var c,g,h,i,j,d,e,k,f,l,n,o,b,p int32
c=0
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
if l0==0{b=c
goto a
}
j= *_i32(a,uint32(l0)+96)
if j==0{b=c
goto a
}
d=0
e= *_i32(a,uint32(l0)+36)
if e==d{goto c
}
k= *_i32(a,uint32(e)+108)
f=k
d:l= *_i32(a,uint32(l0)+96)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,d,f)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
b=n
a:p=m.G0
m.G0=p+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:f=0
goto d
e:return 0
}
func Fn18006(m*base.Module,l0 int32)int32{a:=m.M
var c,g,h,i,j,d,e,k,f,l,n,o,b,p int32
c=0
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
if l0==0{b=c
goto a
}
j= *_i32(a,uint32(l0)+100)
if j==0{b=c
goto a
}
d=0
e= *_i32(a,uint32(l0)+36)
if e==d{goto c
}
k= *_i32(a,uint32(e)+108)
f=k
d:l= *_i32(a,uint32(l0)+100)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,d,f)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
b=n
a:p=m.G0
m.G0=p+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:f=0
goto d
e:return 0
}
func Fn18047(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,c,i,d,e,j,k,l int32
b= *_i32(a,uint32(l0))
f=int32(*_u8(a,uint32(b)+17))
if f&2!=0{goto b
}
c= *_i32(a,uint32(b)+36)
if c==0{goto c
}
i= *_i32(a,uint32(c)+40)
d=i
d:e=Fn18078(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if e<=0{goto e
}
k=Fn19278(m,d,l1,e,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return base.B2i32(0<k)
b:g=Fn18045(m,l0,6,0,l1)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
c:d=0
goto d
e:return 0
}
func Fn18072(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,c,d,i,j,k,e,l,n int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+36)
if b!=0{goto c
}
c=0
d= *_i32(a,uint32(l0)+28)
if d!=0{goto d
}
i= *_i32(a,uint32(l0))
j=Fn19057(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=j
e:l=Fn18058(m,c,c,e,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return l
b:return 0
c:f= *_i32(a,uint32(l0)+24)
g=Fn18058(m,b,f,0,l1)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
d:e=d
goto e
}
func Fn18170(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,f,g,h,bf,ae,bg,i,d,af,ag,ah,j,ai,aj,k int32
var l,ak,al,n,o,am,p,q,an,r,s,ao,ap,aq,ar,as int32
var at,au,av,bh,t,aw,ax,u,ay,v,w,az,x,y,aA,z int32
var A,aB,aC,B,aD,bi,C,aE,D,E,aF,aG,aH,bj,aI,F int32
var c,G,aJ,aK,bk,bl,aL,aM,aN,aO,aP,H,I,J,bm,aQ int32
var bn,K,e,aR,aS,aT,L,aU,aV,N,O,aW,aX,P,Q,aY int32
var R,S,aZ,T,U,a0,a1,a2,a3,a4,a5,a6,a7,bo,V,a8 int32
var a9,W,ba,X,Y,bb,Z,aa,bc,ab,ac,bd,be,ad,bp int32
b= *_i32(a,uint32(l0))
if b==0{goto d
}
f=0
g= *_i32(a,uint32(b)+4)
h=g-1
bf=int32(*_u8(a,uint32(b)+16))
if bf&4!=0{goto e
}
if g==0{goto f
}
bh= *_i32(a,uint32(b))
t= *_i32(a,uint32(bh+h<<2))
aw=0
ax=16
u=int32(uint32(t)>>(uint(ax)%32))
if u!=0{goto g
}
ay=aw
h:if u!=0{goto i
}
v=t
j:w=int32(uint32(v)>>8)
if w!=0{goto k
}
az=0
l:if w!=0{goto m
}
x=v
n:y=int32(uint32(x)>>4)
if y!=0{goto o
}
aA=0
p:if y!=0{goto q
}
z=x
r:A=int32(uint32(z)>>2)
if A!=0{goto s
}
aB=0
t:if A!=0{goto u
}
aC=z
v:B=h<<5|base.B2i32(t!=aw)|ay|az|aA|aB+base.B2i32(1<uint32(aC))
b:aD=B&7
if l1!=0{goto w
}
x:H=0
I= *_i32(a,uint32(b)+4)
J=I-1
bm=int32(*_u8(a,uint32(b)+16))
if bm&4!=0{goto y
}
if I==0{goto z
}
bo= *_i32(a,uint32(b))
V= *_i32(a,uint32(bo+J<<2))
a8=0
a9=16
W=int32(uint32(V)>>(uint(a9)%32))
if W!=0{goto A
}
ba=a8
B:if W!=0{goto C
}
X=V
D:Y=int32(uint32(X)>>8)
if Y!=0{goto E
}
bb=0
F:if Y!=0{goto G
}
Z=X
H:aa=int32(uint32(Z)>>4)
if aa!=0{goto I
}
bc=0
J:if aa!=0{goto K
}
ab=Z
L:ac=int32(uint32(ab)>>2)
if ac!=0{goto M
}
bd=0
N:if ac!=0{goto O
}
be=ab
P:ad=J<<5|base.B2i32(V!=a8)|ba|bb|bc|bd+base.B2i32(1<uint32(be))
c:bp=base.I32_div_s(ad+7,int32(8))
return bp+base.B2i32(aD==0)
d:return-1
e:ae= *_i32(a,uint32(b)+8)
if 0<ae{goto Q
}
au=f
R:if g!=0{goto S
}
av=0
T:B=av
goto b
Q:bg= *_i32(a,uint32(b))
i=bg
d=h
af=f
ag=ae
ah=f
U:if d!=0{goto V
}
j= -1
W:ai=0
aj=16
k= *_i32(a,uint32(i))
l=int32(uint32(k)>>(uint(aj)%32))
if l!=0{goto X
}
ak=ai
Y:al=0
if l!=0{goto Z
}
n=k
aa:o=int32(uint32(n)>>8)
if o!=0{goto ab
}
am=al
ac:if o!=0{goto ad
}
p=n
ae:q=int32(uint32(p)>>4)
if q!=0{goto af
}
an=0
ag:if q!=0{goto ah
}
r=p
ai:s=int32(uint32(r)>>2)
if s!=0{goto aj
}
ao=0
ak:if s!=0{goto al
}
ap=r
am:if d!=0{goto an
}
aq=ak|base.B2i32(k!=al)|am|an|ao+base.B2i32(1<uint32(ap))
ao:ar=(j^-1)&32+af+aq
as=1
at=ag-as
if at!=0{i=i+4
d=d-as
af=ar
ag=at
ah=j
goto U
}
au=ar
goto R
V:j=ah
goto W
X:ak=aj
goto Y
Z:n=l
goto aa
ab:am=8
goto ac
ad:p=o
goto ae
af:an=4
goto ag
ah:r=q
goto ai
aj:ao=2
goto ak
al:ap=s
goto am
an:aq=ai
goto ao
S:av=au
goto T
f:B=0
goto b
g:ay=ax
goto h
i:v=u
goto j
k:az=8
goto l
m:x=w
goto n
o:aA=4
goto p
q:z=y
goto r
s:aB=2
goto t
u:aC=A
goto v
w:if aD!=0{goto ap
}
bi=0
*_u8(a,uint32(l1))=uint8(bi)
C=l1+1
aq:aE=0
D=Fn17304(m,b)
a=m.M
E=base.I32_div_s(D+7,int32(8))
aF= *_i32(a,uint32(b)+8)
if aF==aE{goto ar
}
if uint32(D+14)<15{goto a
}
aG=1
aH=0
bj= *_i32(a,uint32(b)+4)
aI=2
F=aH-bj<<(uint(aI)%32)
c=aH
G=E
aJ=aE
as:aK=31
bk= *_i32(a,uint32(b))
bl= *_i32(a,uint32(bk+c&-4))
aL=255
aM=F>>(uint(aK)%32)&int32(uint32(bl)>>(uint(c<<3)%32))&aL
aN=aM+aJ
*_u8(a,uint32(G+(C-aG)))=uint8(aN)
aO=1
aP=G-aO
if aP!=0{F=F+aO
c=int32(uint32(c+(aG-aF<<(uint(aI)%32)))>>(uint(aK)%32))+c
G=aP
aJ=base.B2i32(uint32(aN&aL)<uint32(aM))
goto as
}
a:goto x
ap:C=l1
goto aq
ar:if uint32(D+14)<15{goto a
}
if E==0{goto a
}
base.MemoryFill(m,C,int32(0),E)
goto a
y:aQ= *_i32(a,uint32(b)+8)
if 0<aQ{goto at
}
a6=H
au:if I!=0{goto av
}
a7=0
aw:ad=a7
goto c
at:bn= *_i32(a,uint32(b))
K=bn
e=J
aR=H
aS=aQ
aT=H
ax:if e!=0{goto ay
}
L= -1
az:aU=0
aV=16
N= *_i32(a,uint32(K))
O=int32(uint32(N)>>(uint(aV)%32))
if O!=0{goto aA
}
aW=aU
aB:aX=0
if O!=0{goto aC
}
P=N
aD:Q=int32(uint32(P)>>8)
if Q!=0{goto aE
}
aY=aX
aF:if Q!=0{goto aG
}
R=P
aH:S=int32(uint32(R)>>4)
if S!=0{goto aI
}
aZ=0
aJ:if S!=0{goto aK
}
T=R
aL:U=int32(uint32(T)>>2)
if U!=0{goto aM
}
a0=0
aN:if U!=0{goto aO
}
a1=T
aP:if e!=0{goto aQ
}
a2=aW|base.B2i32(N!=aX)|aY|aZ|a0+base.B2i32(1<uint32(a1))
aR:a3=(L^-1)&32+aR+a2
a4=1
a5=aS-a4
if a5!=0{K=K+4
e=e-a4
aR=a3
aS=a5
aT=L
goto ax
}
a6=a3
goto au
ay:L=aT
goto az
aA:aW=aV
goto aB
aC:P=O
goto aD
aE:aY=8
goto aF
aG:R=Q
goto aH
aI:aZ=4
goto aJ
aK:T=S
goto aL
aM:a0=2
goto aN
aO:a1=U
goto aP
aQ:a2=aU
goto aR
av:a7=a6
goto aw
z:ad=0
goto c
A:ba=a9
goto B
C:X=W
goto D
E:bb=8
goto F
G:Z=Y
goto H
I:bc=4
goto J
K:ab=aa
goto L
M:bd=2
goto N
O:be=ac
goto P
}
func Fn18211(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,g,b,h,e,i,j,f int32
c= *_i32(a,uint32(l1)+12)
if c==0{goto b
}
d=Fn18184(m,c,135)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d==0{goto c
}
b=d
d:h= *_i32(a,uint32(l1))
e=Fn18579(m,l0,h,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if e!=0{f=e
goto e
}
Fn18147(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c:f=0
e:return f
b:b=0
goto d
a:return 0
}
func Fn18216(m*base.Module,l0 int32)int32{b:=m.M
var h,a,c,d,i,e,f,g int32
h=m.G0
a=h-16
m.G0=a
c= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if c!=0{goto a
}
g= -1
b:m.G0=a+16
return g
a: *(*int32)(unsafe.Add(b,uint32(a)+8))=c
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
d=Fn17707(m,a+8,0)
b=m.M
i=m.ExcPending
if i!=0{goto c
}
e=0
if e<d{goto d
}
f=e
e:g=f
goto b
c:return 0
d:f=d
goto e
}
func Fn18294(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,f,e,g,h,c,i,j,k int32
d= *_i32(a,uint32(l1)+12)
if d!=0{goto c
}
i= *_i32(a,uint32(l1))
j=Fn18567(m,l0,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return j
c:b=Fn17727(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{c=0
goto b
}
e=Fn18579(m,l0,408,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if e!=0{c=e
goto b
}
Fn17726(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
b:return c
a:return 0
}
func Fn18370(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,g,b,h,e,i,j,f int32
c= *_i32(a,uint32(l1)+12)
if c==0{goto b
}
d=Fn18348(m,c,135)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d==0{goto c
}
b=d
d:h= *_i32(a,uint32(l1))
e=Fn18579(m,l0,h,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if e!=0{f=e
goto e
}
Fn18343(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c:f=0
e:return f
b:b=0
goto d
a:return 0
}
func Fn18385(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,e int32
if l4==0{return
}
if l0!=0{b= *_i32(a,uint32(l4))
*_i32(a,uint32(l0))=b
}else{}
if l1!=0{c= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l1))=c
}else{}
if l2!=0{d= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(l2))=d
}else{}
if l3!=0{e= *_i32(a,uint32(l4)+12)
*_i32(a,uint32(l3))=e
}else{}
return
}
func Fn18395(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+16)
c=1
*_i32(a,uint32(l0)+16)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9132003,170)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
Fn18963(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9132003,173)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return
a:return
}
func Fn18407(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+16)
c=1
*_i32(a,uint32(l0)+16)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+8)
Fn18829(m,d,9129057,40)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0))
Fn18963(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9129057,43)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return
a:return
}
func Fn18412(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+16)
c=1
*_i32(a,uint32(l0)+16)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9126581,443)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
Fn18963(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9126581,446)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return
a:return
}
func Fn18433(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+24)
c=1
*_i32(a,uint32(l0)+24)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+12)
Fn18829(m,d,9128906,312)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+20)
Fn18963(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9128906,315)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return
a:return
}
func Fn18440(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,c,d,j,k,e,l int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+20)
if b==0{goto b
}
i= *_i32(a,uint32(b)+108)
c=i
c:d= *_i32(a,uint32(l0)+56)
if d==0{goto d
}
j=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,c,l1,0)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
e=j
f:l=m.G0
m.G0=l+32
return e
a:base.Wasm_trap_unreachable()
for{}
b:c=0
goto c
d:e=0
goto f
e:return 0
}
func Fn18470(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+16)
c=1
*_i32(a,uint32(l0)+16)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+8)
Fn18829(m,d,9129105,39)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0))
Fn18963(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9129105,42)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return
a:return
}
func Fn18499(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,d,f,g,h,b int32
c=Fn18495(m,l0,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if c<=0{b=c
}else{d=0
switch l0-2{case 0,3:f= *_i32(a,uint32(l2)+4)
if f!=1{b=d
}else{g= *_i32(a,uint32(l2)+24)
h= *_i32(a,uint32(l2)+28)
*_i32(a,uint32(g))=h
b=1
}
default:b=d
}
}
return b
}
func Fn18583(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
b= *_i32(a,uint32(l0))
if b==28{goto b
}
if b==920{goto b
}
Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9133819,947,8481654)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,6,128,c,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return 0
b:g=Fn18580(m,l0)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
}
func Fn18644(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+16)
c=1
*_i32(a,uint32(l0)+16)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9131334,464)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
Fn18963(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9131334,467)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return
a:return
}
func Fn18657(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+16)
c=1
*_i32(a,uint32(l0)+16)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9128879,169)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
Fn18963(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9128879,172)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return
a:return
}
func Fn18667(m*base.Module,l0 int32){a:=m.M
var b int64
var c int32
b=0
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+48)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
*_i32(a,uint32(l0)+40)=3
c= -1
*_i32(a,uint32(l0)+32)=c
*_i32(a,uint32(l0)+24)=c
return
}
func Fn18736(m*base.Module)int32{a:=m.M
var c,f,g,h,i,j,k,d,e,b int32
c=0
f=Fn19032(m,28161076,11602)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{b=c
goto b
}
h= *(*int32)(unsafe.Add(a,_consts[101]))
if h==0{b=c
goto b
}
i=Fn19032(m,28161084,11603)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[102]))
if k!=0{goto c
}
d=0
d:if i!=0{goto e
}
e=0
f:b=e
b:return b
a:return 0
c:d=28160908
goto d
e:e=d
goto f
}
func Fn18770(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,k,l,g,h,d,n,o,p,b,e,q,r,s,i,j int32
var f int32
c=0
if l0==c{f=c
}else{if l1<=0{f=c
}else{k= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(k))
if base.B2i32(l==1)==0{f=c
}else{g= *_i32(a,uint32(l0)+12)
h=l1-1
d=0
if g==d{b=d
}else{if h<0{b=d
}else{n= *_i32(a,uint32(g))
if n<=h{b=d
}else{o= *_i32(a,uint32(g)+4)
p= *_i32(a,uint32(o+h<<2))
b=p
}
}
}
if b!=0{e=0
if b==e{i=e
}else{q= *_i32(a,uint32(b))
if q<=e{i=e
}else{r= *_i32(a,uint32(b)+4)
s= *_i32(a,uint32(r+0))
i=s
}
}
j=i
}else{j=0
}
f=j
}
}
}
return f
}
func Fn18790(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,f,g,h,d int32
e=0
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
if b==c{d=e
goto a
}
if b==0{goto b
}
if c==0{goto c
}
f= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(c)+8)
if f==g{d=e
goto a
}
if g<f{goto d
}
h=1
e:d=h
a:return d
b:return 1
c:return-1
d:h= -1
goto e
}
func Fn18829(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *(*int32)(unsafe.Add(a,_consts[103]))
if b!=11645{goto b
}
Fn38023(m,l0)
a=m.M
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[b].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn18852(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var a,c,d,b,e,f,h,j,i int32
a=l0
c=l1
a:d=int32(*(*int8)(unsafe.Add(g,uint32(a))))
if uint32(d-65)<26{goto b
}
b=d
c:e=int32(*(*int8)(unsafe.Add(g,uint32(c))))
if uint32(e-65)<26{goto d
}
f=e
e:if b!=f{i=f
goto f
}
h=1
j=int32(*(*uint8)(unsafe.Add(g,uint32(a))))
if j!=0{a=a+h
c=c+h
goto a
}
i=b
f:return b-i
b:b=d^32
goto c
d:f=e^32
goto e
}
func Fn18864(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e int32
if l1==0{return 0
}
*_i32(a,uint32(l0))=l1
*_i64(a,uint32(l0)+4)=0
*_i64(a,uint32(l0)+12)= -4294967296
c=int32(*_u8(a,uint32(l0)+24))
d=c&254
*_u8(a,uint32(l0)+24)=uint8(d)
b=Fn18827(m,20,9122434,110)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
*_i32(a,uint32(l0)+20)=b
return base.B2i32(b!=0)
}
func Fn18865(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f int32
b=0
*_i32(a,uint32(l0))=b
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0)+12)=b
d=int32(*_u8(a,uint32(l0)+24))
e=d&254
*_u8(a,uint32(l0)+24)=uint8(e)
*_i32(a,uint32(l0)+16)= -1
c=Fn18827(m,20,9122434,110)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
*_i32(a,uint32(l0)+20)=c
return base.B2i32(c!=0)
}
func Fn18869(m*base.Module,l0 int32)int32{a:=m.M
var c,e,b,f,g,h,d int32
c=0
e= *_i32(a,uint32(l0)+20)
if e==c{d=c
goto a
}
b=Fn18827(m,20,9122434,380)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if b==0{d=c
goto a
}
*_i64(a,uint32(b)+4)=0
g= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=g
*_i32(a,uint32(l0)+20)=b
h= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=h
d=1
a:return d
b:return 0
}
func Fn18915(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c,f,g,h,i int32
if l1!=0{goto b
}
b=0
c:if b==0{goto d
}
*_i32(a,uint32(l0)+16)=0
g=Fn37997(m,l1)
a=m.M
h=Fn18916(m,l0,l1,g,4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return h
b:b=l0
goto c
d:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9123201,1443,8847500)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,15,786690,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn18917(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
if l1!=0{goto b
}
b=0
c:if b==0{goto d
}
*_i32(a,uint32(l0)+16)=0
g=Fn18916(m,l0,l1,l2,5)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:b=l0
goto c
d:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9123201,1454,8846928)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,15,786690,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn19069(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,b,q,i,r,j,s,t,c,d,e,k,l,n,f,o int32
var g,p int32
h= *_i32(a,uint32(l0))
b= *_i32(a,uint32(h)+12)
q= *_i32(a,uint32(l1))
i=q*24
r= *_i32(a,uint32(i)+uint32(_consts[104]))
j=b-r
if j!=0{goto b
}
if b==0{goto c
}
s= *_i32(a,uint32(h)+16)
t= *_i32(a,uint32(i)+uint32(_consts[105]))
c=0
if b==c{g=c
goto a
}
d=s
e=t
k=b
d:l=int32(*_u8(a,uint32(d)))
n=int32(*_u8(a,uint32(e)))
if l==n{goto e
}
g=l-n
a:p=g
f:return p
b:p=j
goto f
c:return 0
e:f=1
o=k-f
if o!=0{d=d+f
e=e+f
k=o
goto d
}
g=c
goto a
}
func Fn19172(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,c,h,i,d,e,f,j,k int32
b=0
if l0==b{d=b
e=b
goto a
}
g=0
c= *_i32(a,uint32(l0))
if c==g{d=b
e=g
goto a
}
h= *_i32(a,uint32(c)+24)
i= *_i32(a,uint32(c)+28)
d=h
e=i
a:f=Fn17079(m,l0,l1,l2,24339304,d,e)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if f!=0{goto d
}
c:return f
b:return 0
d:Fn19203(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto c
goto c
}
func Fn19223(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,f,c,d,e,g,h,b int32
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l1)+4)
f=Fn37990(m,i,j)
a=m.M
if f!=0{b=f
}else{c=0
d= *_i32(a,uint32(l0))
if d==c{b=c
}else{e= *_i32(a,uint32(l1))
if e==0{b=c
}else{if uint32(e)<uint32(d){g= -1
}else{g=0
}
if uint32(d)<uint32(e){h=1
}else{h=g
}
b=h
}
}
}
return b
}
func Fn19262(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+16)
c=1
*_i32(a,uint32(l0)+16)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+8)
Fn18829(m,d,9132492,73)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0))
Fn18963(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9132492,76)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return
a:return
}
func Fn19326(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,f,g,h,b,i,j,k,c int32
d= *_i32(a,uint32(l3))
e=Fn19065(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=912{goto b
}
j=Fn19308(m,l0,0,l3,l5)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if 0<j{goto c
}
c= -1
d:return c
a:return 0
b:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9128779,639,8410701)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=0
Fn17930(m,4,155,b,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return-1
c:c=2
goto d
}
func Fn19334(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,g,b,h,e,i,j,f int32
c= *_i32(a,uint32(l1)+12)
if c==0{goto b
}
d=Fn19351(m,c,135)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d==0{goto c
}
b=d
d:h= *_i32(a,uint32(l1))
e=Fn18579(m,l0,h,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if e!=0{f=e
goto e
}
Fn19369(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c:f=0
e:return f
b:b=0
goto d
a:return 0
}
func Fn19371(m*base.Module,l0 int32)int32{a:=m.M
var e,f,E,F,bO,aj,bP,G,j,ak,al,am,H,an,ao,I int32
var J,ap,aq,K,L,ar,N,O,as,P,Q,at,au,av,aw,ax int32
var ay,az,aA,bQ,R,aB,aC,S,aD,T,U,aE,V,W,aF,X int32
var Y,aG,aH,b,bR,aI,bS,Z,aJ,aa,ab,aK,aL,bT,aM,bU int32
var aN,bV,aO,bW,aP,bX,aQ,bY,aR,bZ,aS,b0,aT,b1,aU,b2 int32
var aV,b3,aW,b4,aX,b5,aY,b6,aZ,b7,a0,b8,a1,b9,a2,ca int32
var cb,a3,a4,ac,a5,cc,k,ad int32
var a6,d,ae,a7,g,a8,h,a9,ba,l,bb,bc,n,bd,be,o int64
var bf,bg,p,bh,bi,q,bj,bk,r,bl,bm,s,bn,bo,t,bp int64
var bq,u,br,bs,v,bt,bu,w,bv,bw,x,bx,by,y,bz,bA int64
var z,bB,bC,af,bD,c,ag,i,bE,bF,bG,A,ah,bH,bI,bJ int64
var B,bK,C,bL,bM,D,bN,ai,cd int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8
_,_,_=b9,ca,cb
e=0
f= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(f)+4)
F=E-1
bO=int32(*_u8(a,uint32(f)+16))
if bO&4!=0{goto e
}
if E==0{goto f
}
bQ= *_i32(a,uint32(f))
R= *_i32(a,uint32(bQ+F<<2))
aB=0
aC=16
S=int32(uint32(R)>>(uint(aC)%32))
if S!=0{goto g
}
aD=aB
h:if S!=0{goto i
}
T=R
j:U=int32(uint32(T)>>8)
if U!=0{goto k
}
aE=0
l:if U!=0{goto m
}
V=T
n:W=int32(uint32(V)>>4)
if W!=0{goto o
}
aF=0
p:if W!=0{goto q
}
X=V
r:Y=int32(uint32(X)>>2)
if Y!=0{goto s
}
aG=0
t:if Y!=0{goto u
}
aH=X
v:b=F<<5|base.B2i32(R!=aB)|aD|aE|aF|aG+base.B2i32(1<uint32(aH))
b:bR= *_i32(a,uint32(l0)+8)
if bR==1{goto w
}
x:ab=base.I32_rotl(b-2048,int32(23))
if base.B2i32(uint32(ab)<=26)&(int32(base.Ui32(int32(67115285))>>(uint(ab)%32))&1)==0{goto y
}
cc=int32(*_u16(a,uint32(ab<<1)+uint32(_consts[106])))
k=cc
a:ad=k&65535
c:return ad
e:aj= *_i32(a,uint32(f)+8)
if 0<aj{goto z
}
az=e
A:if E!=0{goto B
}
aA=0
C:b=aA
goto b
z:bP= *_i32(a,uint32(f))
G=bP
j=F
ak=e
al=aj
am=e
D:if j!=0{goto E
}
H= -1
F:an=0
ao=16
I= *_i32(a,uint32(G))
J=int32(uint32(I)>>(uint(ao)%32))
if J!=0{goto G
}
ap=an
H:aq=0
if J!=0{goto I
}
K=I
J:L=int32(uint32(K)>>8)
if L!=0{goto K
}
ar=aq
L:if L!=0{goto M
}
N=K
N:O=int32(uint32(N)>>4)
if O!=0{goto O
}
as=0
P:if O!=0{goto Q
}
P=N
R:Q=int32(uint32(P)>>2)
if Q!=0{goto S
}
at=0
T:if Q!=0{goto U
}
au=P
V:if j!=0{goto W
}
av=ap|base.B2i32(I!=aq)|ar|as|at+base.B2i32(1<uint32(au))
X:aw=(H^-1)&32+ak+av
ax=1
ay=al-ax
if ay!=0{G=G+4
j=j-ax
ak=aw
al=ay
am=H
goto D
}
az=aw
goto A
E:H=am
goto F
G:ap=ao
goto H
I:K=J
goto J
K:ar=8
goto L
M:N=L
goto N
O:as=4
goto P
Q:P=O
goto R
S:at=2
goto T
U:au=Q
goto V
W:av=an
goto X
B:aA=az
goto C
f:b=0
goto b
g:aD=aC
goto h
i:T=S
goto j
k:aE=8
goto l
m:V=U
goto n
o:aF=4
goto p
q:X=W
goto r
s:aG=2
goto t
u:aH=Y
goto v
w:aI= *_i32(a,uint32(l0)+72)
if aI==0{goto Y
}
bS= *_i32(a,uint32(aI))
Z=bS
Z:if Z<=0{ad=e
goto c
}
if b<1024{goto aa
}
if uint32(b)<4096{goto ab
}
if uint32(b)<8192{goto ac
}
aJ=5
ad:aa=aJ
d:if aa<Z+2{ad=e
goto c
}
goto x
Y:Z= -1
goto Z
aa:aa=2
goto d
ab:aa=3
goto d
ac:aJ=4
goto ad
y:if 687736<b{k=1200
goto a
}
if b<8{k=0
goto a
}
a6=base.I64_extend_i32_u(b)*181704
d=a6
aK=0
ae:aL=aK+262144
ae=int64(uint64(d)>>1)
if 1048575<uint64(d){d=ae
aK=aL
goto ae
}
bT=base.B2i32(741455<uint64(d))
if 741455<uint64(d){goto af
}
aM=0
ag:if 741455<uint64(d){goto ah
}
a7=18
ai:g=int64(uint64(ae*ae)>>(uint(a7)%64))
bU=base.B2i32(370727<uint64(g))
if 370727<uint64(g){goto aj
}
aN=0
ak:if 370727<uint64(g){goto al
}
a8=18
am:h=int64(uint64(g*g)>>(uint(a8)%64))
bV=base.B2i32(370727<uint64(h))
if 370727<uint64(h){goto an
}
aO=0
ao:if 370727<uint64(h){goto ap
}
a9=18
aq:ba=int64(uint64(h*h)>>(uint(a9)%64))
l=ba*ba
bW=base.B2i32(137438953471<uint64(l))
if 137438953471<uint64(l){goto ar
}
aP=0
as:if 137438953471<uint64(l){goto at
}
bb=18
au:bc=int64(uint64(l)>>(uint(bb)%64))
n=bc*bc
bX=base.B2i32(137438953471<uint64(n))
if 137438953471<uint64(n){goto av
}
aQ=0
aw:if 137438953471<uint64(n){goto ax
}
bd=18
ay:be=int64(uint64(n)>>(uint(bd)%64))
o=be*be
bY=base.B2i32(137438953471<uint64(o))
if 137438953471<uint64(o){goto az
}
aR=0
aA:if 137438953471<uint64(o){goto aB
}
bf=18
aC:bg=int64(uint64(o)>>(uint(bf)%64))
p=bg*bg
bZ=base.B2i32(137438953471<uint64(p))
if 137438953471<uint64(p){goto aD
}
aS=0
aE:if 137438953471<uint64(p){goto aF
}
bh=18
aG:bi=int64(uint64(p)>>(uint(bh)%64))
q=bi*bi
b0=base.B2i32(137438953471<uint64(q))
if 137438953471<uint64(q){goto aH
}
aT=0
aI:if 137438953471<uint64(q){goto aJ
}
bj=18
aK:bk=int64(uint64(q)>>(uint(bj)%64))
r=bk*bk
b1=base.B2i32(137438953471<uint64(r))
if 137438953471<uint64(r){goto aL
}
aU=0
aM:if 137438953471<uint64(r){goto aN
}
bl=18
aO:bm=int64(uint64(r)>>(uint(bl)%64))
s=bm*bm
b2=base.B2i32(137438953471<uint64(s))
if 137438953471<uint64(s){goto aP
}
aV=0
aQ:if 137438953471<uint64(s){goto aR
}
bn=18
aS:bo=int64(uint64(s)>>(uint(bn)%64))
t=bo*bo
b3=base.B2i32(137438953471<uint64(t))
if 137438953471<uint64(t){goto aT
}
aW=0
aU:if 137438953471<uint64(t){goto aV
}
bp=18
aW:bq=int64(uint64(t)>>(uint(bp)%64))
u=bq*bq
b4=base.B2i32(137438953471<uint64(u))
if 137438953471<uint64(u){goto aX
}
aX=0
aY:if 137438953471<uint64(u){goto aZ
}
br=18
a0:bs=int64(uint64(u)>>(uint(br)%64))
v=bs*bs
b5=base.B2i32(137438953471<uint64(v))
if 137438953471<uint64(v){goto a1
}
aY=0
a2:if 137438953471<uint64(v){goto a3
}
bt=18
a4:bu=int64(uint64(v)>>(uint(bt)%64))
w=bu*bu
b6=base.B2i32(137438953471<uint64(w))
if 137438953471<uint64(w){goto a5
}
aZ=0
a6:if 137438953471<uint64(w){goto a7
}
bv=18
a8:bw=int64(uint64(w)>>(uint(bv)%64))
x=bw*bw
b7=base.B2i32(137438953471<uint64(x))
if 137438953471<uint64(x){goto a9
}
a0=0
ba:if 137438953471<uint64(x){goto bb
}
bx=18
bc:by=int64(uint64(x)>>(uint(bx)%64))
y=by*by
b8=base.B2i32(137438953471<uint64(y))
if 137438953471<uint64(y){goto bd
}
a1=0
be:if 137438953471<uint64(y){goto bf
}
bz=18
bg:bA=int64(uint64(y)>>(uint(bz)%64))
z=bA*bA
b9=base.B2i32(137438953471<uint64(z))
if 137438953471<uint64(z){goto bh
}
a2=0
bi:if 137438953471<uint64(z){goto bj
}
bB=18
bk:bC=int64(uint64(z)>>(uint(bB)%64))
af=18
bD=base.I64_div_u_s(base.I64_extend_i32_u(aL|(aM|aN|aO|aP|aQ|aR)+aS+aT+aU+aV+aW+aX+aY+aZ+a0+a1+a2+base.B2i32(137438953471<uint64(bC*bC)))<<(uint(af)%64),int64(378193))
c=63
ag=0
i=int64(uint64(int64(uint64(bD*a6)>>(uint(af)%64))*bD)>>(uint(af)%64))
bl:bE=1
bF=ag<<(uint(bE)%64)
bG=bF|bE
A=ag*bG*6
ca=base.B2i32(uint64(A)<uint64(int64(uint64(i)>>(uint(c)%64))))
if uint64(A)<uint64(int64(uint64(i)>>(uint(c)%64))){goto bm
}
ah=bF
bn:bH=1
bI=ah<<(uint(bH)%64)
bJ=bI|bH
B=ah*bJ*6
bK= -1
C=c-3
bL=0
if uint64(A)<uint64(int64(uint64(i)>>(uint(c)%64))){goto bo
}
bM=bL
bp:D=bM+i
cb=base.B2i32(uint64(B)<uint64(int64(uint64(D)>>(uint(C)%64))))
if uint64(B)<uint64(int64(uint64(D)>>(uint(C)%64))){goto bq
}
bN=bL
br:if uint64(B)<uint64(int64(uint64(D)>>(uint(C)%64))){goto bs
}
ai=bI
bt:if 5<c{c=c-6
ag=ai
i=bN+D
goto bl
}
cd=base.I64_div_u_s(int64(uint64(ai*2064801792)>>18)-1229455,int64(181704))
a3=(base.I32_wrap_i64(cd)+4)&65528
if uint32(b)<15361{goto bu
}
a4=1200
bv:if uint32(b)<7681{goto bw
}
ac=a4
bx:if uint32(a3)<uint32(ac){goto by
}
a5=ac
bz:k=a5
goto a
af:aM=131072
goto ag
ah:a7=19
goto ai
aj:aN=65536
goto ak
al:a8=19
goto am
an:aO=32768
goto ao
ap:a9=19
goto aq
ar:aP=16384
goto as
at:bb=19
goto au
av:aQ=8192
goto aw
ax:bd=19
goto ay
az:aR=4096
goto aA
aB:bf=19
goto aC
aD:aS=2048
goto aE
aF:bh=19
goto aG
aH:aT=1024
goto aI
aJ:bj=19
goto aK
aL:aU=512
goto aM
aN:bl=19
goto aO
aP:aV=256
goto aQ
aR:bn=19
goto aS
aT:aW=128
goto aU
aV:bp=19
goto aW
aX:aX=64
goto aY
aZ:br=19
goto a0
a1:aY=32
goto a2
a3:bt=19
goto a4
a5:aZ=16
goto a6
a7:bv=19
goto a8
a9:a0=8
goto ba
bb:bx=19
goto bc
bd:a1=4
goto be
bf:bz=19
goto bg
bh:a2=2
goto bi
bj:bB=19
goto bk
bm:ah=bG
goto bn
bo:bM=(A^bK)<<(uint(c)%64)
goto bp
bq:bN=(B^bK)<<(uint(C)%64)
goto br
bs:ai=bJ
goto bt
bu:a4=256
goto bv
bw:ac=192
goto bx
by:a5=a3
goto bz
}
func Fn19450(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,f,g,h,d int32
b=0
if l0==b{d=b
}else{c= *_i32(a,uint32(l0))
if c==0{d=b
}else{e=c-1
*_i32(a,uint32(l0))=e
f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=base.B2i32(f!=0)|base.B2i32(c<3)
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g+e<<2))
d=h
}
}
return d
}
func Fn19465(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c,g int32
b=Fn18827(m,12,9134088,616)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9134088,657,9212852)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,44,524332,c,c)
a=m.M
g=m.ExcPending
if g==0{return b
}
a:return 0
b: *_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=2
return b
}
func Fn19466(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c,g int32
b=Fn18827(m,12,9134088,616)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9134088,666,9170817)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,44,524332,c,c)
a=m.M
g=m.ExcPending
if g==0{return b
}
a:return 0
b: *_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=3
return b
}
func Fn19467(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c,g int32
b=Fn18827(m,12,9134088,616)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9134088,675,9170565)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,44,524332,c,c)
a=m.M
g=m.ExcPending
if g==0{return b
}
a:return 0
b: *_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=4
return b
}
func Fn19468(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c,g int32
b=Fn18827(m,12,9134088,616)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9134088,684,9185228)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,44,524332,c,c)
a=m.M
g=m.ExcPending
if g==0{return b
}
a:return 0
b: *_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=5
return b
}
func Fn19562(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e,f,g,h int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d= *(*int32)(unsafe.Add(b,uint32(l1)))
Fn19783(m,9332305,d,a+12)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l1)+4))
Fn19787(m,8762867,f,a+12)
b=m.M
g=m.ExcPending
if g==0{h= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return h
}
a:return 0
}
func Fn19585(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,a,e,f,g,h,c int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=9844351
*(*int32)(unsafe.Add(b,uint32(a)))=l3
e=Fn17237(m,l2,8605332,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e<=0{goto b
}
g=Fn17487(m,l2,l1)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
c=base.B2i32(g!=0)
c:m.G0=a+16
return c
a:return 0
b:c=0
goto c
}
func Fn19586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,a,e,f,g,h,c int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=9844351
*(*int32)(unsafe.Add(b,uint32(a)))=l3
e=Fn17237(m,l2,8605332,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e<=0{goto b
}
g=Fn17011(m,l2,l1)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
c=base.B2i32(0<g)
c:m.G0=a+16
return c
a:return 0
b:c=0
goto c
}
func Fn19633(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,a,e,f,g,h,c int32
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=9844351
*(*int32)(unsafe.Add(b,uint32(a)))=l3
e=Fn17237(m,l2,8605332,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e<=0{goto b
}
g=Fn19628(m,l2,l1)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
c=base.B2i32(0<g)
c:m.G0=a+16
return c
a:return 0
b:c=0
goto c
}
func Fn19659(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e,f,g,h int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d= *(*int32)(unsafe.Add(b,uint32(l1)))
Fn19783(m,8396815,d,a+12)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l1)+4))
Fn19787(m,8762867,f,a+12)
b=m.M
g=m.ExcPending
if g==0{h= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return h
}
a:return 0
}
func Fn19687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_=f
b= *_i32(a,uint32(l1))
Fn19688(m,b,l2,l3,9027620)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l1))
if d==0{goto b
}
e= *_i32(a,uint32(l1)+4)
if e==0{goto b
}
f=Fn17213(m,l2,9843598)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b:h= *_i32(a,uint32(l1)+4)
Fn19688(m,h,l2,l3,9072690)
a=m.M
i=m.ExcPending
if i==0{return 1
}
a:return 0
}
func Fn19703(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e,f,g,h int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d= *(*int32)(unsafe.Add(b,uint32(l1)))
Fn19787(m,8420677,d,a+12)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l1)+4))
Fn19787(m,8852042,f,a+12)
b=m.M
g=m.ExcPending
if g==0{h= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return h
}
a:return 0
}
func Fn19782(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9127126,108)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
Fn18829(m,d,9127126,109)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0))
Fn18829(m,f,9127126,110)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9127126,111)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return
}
func Fn19875(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,f,j,q,g,b,c,r,s,t,d,k,h,u,l,v int32
var w,x,n,o,p,e int32
i=0
f= -1
if l0==i{e=f
goto a
}
j=0
if l0==j{goto c
}
q= *_i32(a,uint32(l0))
g=q
d:if g<=j{e=f
goto a
}
b=i
e:c=0
if l0==c{d=c
goto b
}
if b<0{d=c
goto b
}
r= *_i32(a,uint32(l0))
if r<=b{d=c
goto b
}
s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(s+b<<2))
d=t
b:k= *_i32(a,uint32(d))
h= *_i32(a,uint32(k)+12)
u= *_i32(a,uint32(l1)+12)
l=h-u
if l!=0{goto f
}
if h==0{goto g
}
v= *_i32(a,uint32(k)+16)
w= *_i32(a,uint32(l1)+16)
x=Fn37983(m,v,w,h)
a=m.M
n=x
h:o=n
i:if o!=0{goto j
}
e=b
a:return e
c:g= -1
goto d
f:n=l
goto h
g:o=0
goto i
j:p=b+1
if p<g{b=p
goto e
}
e=f
goto a
}
func Fn19911(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,e,c,g,h,i,d,j,k,l int32
if l1<0{f= *_i32(a,uint32(l0)+96)
b=f
}else{*_i32(a,uint32(l0)+96)=l1
b=l1
}
e= *_i32(a,uint32(l0)+84)
c=0
if e==c{d=c
}else{if b<0{d=c
}else{g= *_i32(a,uint32(e))
if g<=b{d=c
}else{h= *_i32(a,uint32(e)+4)
i= *_i32(a,uint32(h+b<<2))
d=i
}
}
}
*_i32(a,uint32(l0)+104)=d
if l2!=0{*_i32(a,uint32(l0)+100)=l2
}else{}
j= *_i32(a,uint32(l0)+32)
k=m.T0[j].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
return k
}
func Fn20055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,b,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+40)
b= *(*int32)(unsafe.Add(a,_consts[107]))
if b!=0{goto b
}
c=0
c:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:h=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,l1,l2,l3)
a=m.M
i=m.ExcPending
if i==0{c=h
goto c
}
return 0
}
func Fn20056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,b,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+40)
b= *(*int32)(unsafe.Add(a,_consts[108]))
if b!=0{goto b
}
c=0
c:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:h=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,l1,l2,l3)
a=m.M
i=m.ExcPending
if i==0{c=h
goto c
}
return 0
}
func Fn20058(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,g,b,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+40)
b= *(*int32)(unsafe.Add(a,_consts[109]))
if b==0{goto b
}
h=m.T0[b].(func(*base.Module,int32,int32,int32)int32)(m,g,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
c=h
d:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c= -1
goto d
c:return 0
}
func Fn20059(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,b,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+40)
b= *(*int32)(unsafe.Add(a,_consts[110]))
if b==0{goto b
}
h=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,l1,l2,l3)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
c=h
d:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c= -1
goto d
c:return 0
}
func Fn20061(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i int32
_=g
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0)+20)=0
f= *_i32(a,uint32(l0)+40)
b= *(*int32)(unsafe.Add(a,_consts[111]))
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return 1
a:base.Wasm_trap_unreachable()
for{}
b:g=m.T0[b].(func(*base.Module,int32)int32)(m,f)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn20101(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=Fn18826(m,384,9123506,43)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
c=0
d:k=m.G0
m.G0=k+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:h= *_i32(a,uint32(l0)+112)
i= *_i32(a,uint32(h)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=b
goto d
}
func Fn20237(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,88,9120612,39)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)))=65540
*(*int64)(unsafe.Add(b,uint32(a)+8))=68719476768
*(*int32)(unsafe.Add(b,uint32(a)+80))=24405856
if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)+84))=c
d=a
}else{d=0
}
return d
}
func Fn20249(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,88,9120612,39)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)))=65540
*(*int64)(unsafe.Add(b,uint32(a)+8))=68719476784
*(*int32)(unsafe.Add(b,uint32(a)+80))=24405856
if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)+84))=c
d=a
}else{d=0
}
return d
}
func Fn20251(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,88,9120612,39)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)))=65540
*(*int64)(unsafe.Add(b,uint32(a)+8))=68719476800
*(*int32)(unsafe.Add(b,uint32(a)+80))=24405856
if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)+84))=c
d=a
}else{d=0
}
return d
}
func Fn20264(m*base.Module,l0 int32)int32{b:=m.M
var a,f,c,d,g,h,i,j,k,e int32
a=Fn18827(m,384,9124718,58)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
d=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=d
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&d|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
i=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
j= *(*int32)(unsafe.Add(b,uint32(a)+64))
k=i&254|base.B2i32(j==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(k)
e=a
}else{e=0
}
return e
}
func Fn20275(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,i,j,d int32
a=Fn18827(m,384,9124718,58)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
i= *(*int32)(unsafe.Add(b,uint32(a)+64))
j=h&254|base.B2i32(i==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(j)
d=a
}else{d=0
}
return d
}
func Fn20277(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,i,j,d int32
a=Fn18827(m,384,9124718,58)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
i= *(*int32)(unsafe.Add(b,uint32(a)+64))
j=h&254|base.B2i32(i==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(j)
d=a
}else{d=0
}
return d
}
func Fn20279(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,f,g,h,i,j,d int32
a=Fn18827(m,384,9124718,58)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
*(*int32)(unsafe.Add(b,uint32(a)+64))=4
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=8
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&c|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
i= *(*int32)(unsafe.Add(b,uint32(a)+64))
j=h&254|base.B2i32(i==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(j)
d=a
}else{d=0
}
return d
}
func Fn20281(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,h,i,c int32
a=Fn18827(m,384,9124718,58)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
*(*int32)(unsafe.Add(b,uint32(a)+64))=4
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
*(*int32)(unsafe.Add(b,uint32(a)+68))=8
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h= *(*int32)(unsafe.Add(b,uint32(a)+64))
i=g&254|base.B2i32(h==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(i)
c=a
}else{c=0
}
return c
}
func Fn20283(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,h,i,c int32
a=Fn18827(m,384,9124718,58)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
*(*int32)(unsafe.Add(b,uint32(a)+64))=4
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=8
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h= *(*int32)(unsafe.Add(b,uint32(a)+64))
i=g&254|base.B2i32(h==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(i)
c=a
}else{c=0
}
return c
}
func Fn20285(m*base.Module,l0 int32)int32{b:=m.M
var a,f,g,h,c,d,i,j,k,l,n,e int32
a=Fn18827(m,384,9124718,58)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if a!=0{g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|64
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
d=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=d
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
i=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
j=i|int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&d|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(j)
k=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
l= *(*int32)(unsafe.Add(b,uint32(a)+64))
n=k&254|base.B2i32(l==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(n)
e=a
}else{e=0
}
return e
}
func Fn20287(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,g,c,h,i,j,k,l,d int32
a=Fn18827(m,384,9124718,58)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|64
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
i=h|int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(i)
j=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
k= *(*int32)(unsafe.Add(b,uint32(a)+64))
l=j&254|base.B2i32(k==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(l)
d=a
}else{d=0
}
return d
}
func Fn20289(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,g,c,h,i,j,k,l,d int32
a=Fn18827(m,384,9124718,58)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|64
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
c=8
*(*int32)(unsafe.Add(b,uint32(a)+64))=c
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=c
h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
i=h|int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(i)
j=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
k= *(*int32)(unsafe.Add(b,uint32(a)+64))
l=j&254|base.B2i32(k==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(l)
d=a
}else{d=0
}
return d
}
func Fn20291(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,g,c,h,i,j,k,l,d int32
a=Fn18827(m,384,9124718,58)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|64
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
*(*int32)(unsafe.Add(b,uint32(a)+64))=4
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
*(*int32)(unsafe.Add(b,uint32(a)+68))=8
h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
i=h|int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&c|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(i)
j=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
k= *(*int32)(unsafe.Add(b,uint32(a)+64))
l=j&254|base.B2i32(k==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(l)
d=a
}else{d=0
}
return d
}
func Fn20293(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,h,i,j,k,c int32
a=Fn18827(m,384,9124718,58)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|64
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
*(*int32)(unsafe.Add(b,uint32(a)+64))=4
*(*int32)(unsafe.Add(b,uint32(a)+60))=24
*(*int32)(unsafe.Add(b,uint32(a)+68))=8
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
i=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
j= *(*int32)(unsafe.Add(b,uint32(a)+64))
k=i&254|base.B2i32(j==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(k)
c=a
}else{c=0
}
return c
}
func Fn20295(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,h,i,j,k,c int32
a=Fn18827(m,384,9124718,58)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
f=e|64
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+112))=0
*(*int32)(unsafe.Add(b,uint32(a)+56))=65538
*(*int32)(unsafe.Add(b,uint32(a)+64))=4
*(*int32)(unsafe.Add(b,uint32(a)+60))=16
*(*int32)(unsafe.Add(b,uint32(a)+68))=8
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
h=g|int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(h)
i=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
j= *(*int32)(unsafe.Add(b,uint32(a)+64))
k=i&254|base.B2i32(j==4)
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(k)
c=a
}else{c=0
}
return c
}
func Fn20315(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=Fn18826(m,408,9134475,35)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
c=0
d:k=m.G0
m.G0=k+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:h= *_i32(a,uint32(l0)+112)
i= *_i32(a,uint32(h)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=b
goto d
}
func Fn20354(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=Fn18826(m,408,9134523,41)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
c=0
d:k=m.G0
m.G0=k+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:h= *_i32(a,uint32(l0)+112)
i= *_i32(a,uint32(h)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=b
goto d
}
func Fn20436(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=Fn18826(m,256,9134957,35)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
c=0
d:k=m.G0
m.G0=k+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:h= *_i32(a,uint32(l0)+112)
i= *_i32(a,uint32(h)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=b
goto d
}
func Fn20452(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,O,P,G,H,v,j,k,e,w,x,y,g,h,l,z int32
var I,J,n,Q,o,c,b,R,f,S,d,T,U,A,p,q int32
var i,K,V,r,W,X,Y,Z,B,s,aa,t,ab,ac,ad,ae int32
var C,D,af,u,ag,ah,ai,aj,E,L,N int32
F=l0+128
*_i32(a,uint32(l0)+116)=F
O=int32(*_u8(a,uint32(l0)+80))
if O&2==0{P= *_i32(a,uint32(l0)+56)
if uint32(P-1)<2{G=12791
}else{G=12783
}
H=G
}else{H=12783
}
v= *_i32(a,uint32(l1)+12)
j=16
k= -16711936
e=8
w= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(l1)+4)
y= *_i32(a,uint32(l1))
g=0
h=int32(uint32((v^base.I32_rotr(v,j))&k)>>(uint(e)%32))^base.I32_rotr(v,e)^ -1301273892
l=int32(uint32((w^base.I32_rotr(w,j))&k)>>(uint(e)%32))^base.I32_rotr(w,e)^1736282519
z=int32(uint32((x^base.I32_rotr(x,j))&k)>>(uint(e)%32))^base.I32_rotr(x,e)^1453994832
I=int32(uint32((y^base.I32_rotr(y,j))&k)>>(uint(e)%32))^base.I32_rotr(y,e)^ -1548633402
J= -4
for{n=g+F
Q= *_i32(a,uint32(g)+uint32(_consts[112]))
o=h^Q^l^z
c=16
b=255
R=int32(*_u8(a,uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[113])))
f=24
S=int32(*_u8(a,uint32(int32(uint32(o)>>(uint(f)%32)))+uint32(_consts[113])))
d=8
T=int32(*_u8(a,uint32(int32(uint32(o)>>(uint(d)%32))&b)+uint32(_consts[113])))
U=int32(*_u8(a,uint32(o&b)+uint32(_consts[113])))
A=R<<(uint(c)%32)|S<<(uint(f)%32)|T<<(uint(d)%32)|U
p=13
q=23
i=I^base.I32_rotl(A,p)^base.I32_rotl(A,q)^A
*_i32(a,uint32(n))=i
K=4
V= *_i32(a,uint32(g)+uint32(_consts[114]))
r=h^V^l^i
W=int32(*_u8(a,uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[113])))
X=int32(*_u8(a,uint32(int32(uint32(r)>>(uint(f)%32)))+uint32(_consts[113])))
Y=int32(*_u8(a,uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[113])))
Z=int32(*_u8(a,uint32(r&b)+uint32(_consts[113])))
B=W<<(uint(c)%32)|X<<(uint(f)%32)|Y<<(uint(d)%32)|Z
s=base.I32_rotl(B,p)^base.I32_rotl(B,q)^z^B
*_i32(a,uint32(n+K))=s
aa= *_i32(a,uint32(g)+uint32(_consts[115]))
t=h^aa^i^s
ab=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[113])))
ac=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(f)%32)))+uint32(_consts[113])))
ad=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[113])))
ae=int32(*_u8(a,uint32(t&b)+uint32(_consts[113])))
C=ab<<(uint(c)%32)|ac<<(uint(f)%32)|ad<<(uint(d)%32)|ae
D=base.I32_rotl(C,p)^base.I32_rotl(C,q)^l^C
*_i32(a,uint32(n+d))=D
af= *_i32(a,uint32(g)+uint32(_consts[116]))
u=i^af^s^D
ag=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[113])))
ah=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(f)%32)))+uint32(_consts[113])))
ai=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[113])))
aj=int32(*_u8(a,uint32(u&b)+uint32(_consts[113])))
E=ag<<(uint(c)%32)|ah<<(uint(f)%32)|ai<<(uint(d)%32)|aj
L=base.I32_rotl(E,p)^base.I32_rotl(E,q)^h^E
*_i32(a,uint32(n+12))=L
N=J+K
if uint32(N)<28{g=g+c
h=L
l=D
z=s
I=i
J=N
continue
}
break
break
}
*_i32(a,uint32(l0)+48)=H
return 1
}
func Fn20473(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=Fn18826(m,520,9125554,47)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
c=0
d:k=m.G0
m.G0=k+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:h= *_i32(a,uint32(l0)+112)
i= *_i32(a,uint32(h)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=b
goto d
}
func Fn20575(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
b= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l2))=b
if l3==0{goto b
}
if uint32(l3)<uint32(b){goto c
}
g=Fn20600(m,l1,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:return 1
c:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9120355,192,8802977)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,57,218,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn20586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
b= *_i32(a,uint32(l0)+228)
*_i32(a,uint32(l2))=b
if l3==0{goto b
}
if uint32(l3)<uint32(b){goto c
}
g=Fn20596(m,l1,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
b:return 1
c:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9120355,193,8803003)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,57,218,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn20685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var a,d,e,f,g,b int32
a=0
if l1==a{goto c
}
if l3==0{goto b
}
if uint32(l3)<64{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+356))
if d!=0{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+8))
f=Fn20678(m,e,l1)
c=m.M
g=m.ExcPending
if g!=0{goto d
}
if f==0{b=a
goto a
}
b: *(*int32)(unsafe.Add(c,uint32(l2)))=64
b=1
a:return b
c:if l2!=0{goto b
}
b=a
goto a
d:return 0
}
func Fn20784(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+396)
if f!=2{goto b
}
b=0
c:j=m.G0
m.G0=j+32
return b
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0)+392)
h=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(l0)+396)=3
b=h
goto c
}
return 0
}
func Fn20838(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,771)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=4
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+368))=168
*(*int32)(unsafe.Add(b,uint32(a)+372))=32
g= *(*int32)(unsafe.Add(b,_consts[117]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
h= *(*int64)(unsafe.Add(b,_consts[118]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
d=a
}else{d=0
}
return d
}
func Fn20842(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,773)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=4
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+368))=136
*(*int32)(unsafe.Add(b,uint32(a)+372))=64
g= *(*int32)(unsafe.Add(b,_consts[117]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
h= *(*int64)(unsafe.Add(b,_consts[118]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
d=a
}else{d=0
}
return d
}
func Fn20874(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,c,b,f,g,h,i,j,k,l int32
_,_,_=g,i,k
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+144)
c= *_i32(a,uint32(e)+12)
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,b,f,int32(400))
g=Fn20783(m,b,l3,32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn20783(m,b,l2,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn20784(m,b,l4,c)
a=m.M
l=m.ExcPending
if l==0{return 1
}
a:return 0
}
func Fn20876(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
_,_,_=g,i,k
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+144)
e= *_i32(a,uint32(d)+12)
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,b,f,int32(400))
g=Fn20783(m,b,l2,32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn20783(m,b,l3,l4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn20784(m,b,l5,e)
a=m.M
l=m.ExcPending
if l==0{return 1
}
a:return 0
}
func Fn20882(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,c,b,f,g,h,i,j int32
_,_,_=g,h,i
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+144)
c= *_i32(a,uint32(e)+12)
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,b,f,int32(112))
g=Fn20708(m,b,l3,22)
a=m.M
h=Fn20708(m,b,l2,c)
a=m.M
*_i32(a,uint32(b)+108)=c
i=Fn20710(m,l4,b)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
return 1
}
func Fn21033(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,g,h,i,j,k,b int32
c=0
e= *_i32(a,uint32(l0)+88)
d=e&61440
if d!=0{goto b
}
h= *_i32(a,uint32(l1)+260)
i= *_i32(a,uint32(h)+12)
if i!=6{b=c
goto a
}
c:j=Fn19385(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
b=base.B2i32(j!=0)
a:return b
b:if d!=4096{b=c
goto a
}
f= *_i32(a,uint32(l1)+260)
g= *_i32(a,uint32(f)+12)
if g==912{goto c
}
b=c
goto a
d:return 0
}
func Fn21045(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=int32(uint32(l0+7)>>3)
if l1!=0{if l2!=0{return a*3+44
}
return a<<1- -64
}
if l2!=0{return a+4
}
b=4
return int32(uint32(l0+15)>>(uint(b)%32))*5+a<<1+b
}
func Fn21483(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,d,f,g,h,i,c int32
b=0
if l1==b{c=b
goto a
}
if l0==0{c=b
goto a
}
e= *_i32(a,uint32(l1)+8)
if e==0{c=b
goto a
}
d= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=d+1
if base.B2i32(0<d)==0{c=b
goto a
}
f= *_i32(a,uint32(l0)+4)
Fn17726(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i64(a,uint32(l0)+12)=4294967295
*_i32(a,uint32(l0)+4)=l1
h=Fn21484(m,l0,l2)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
c=h
a:return c
b:return 0
}
func Fn21555(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c,g int32
b=Fn18827(m,168,9130928,56)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+144)=l0
return b
a:return 0
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9130928,58,8436317)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,57,786688,c,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return 0
}
func Fn21667(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,h,i,e,b,f,g,j,k int32
var l int64
c=0
d= *_i32(a,uint32(l1))
if d==c{goto a
}
e=c
b=d
b:f=e+1
g=int32(uint32(b)>>8)
if g!=0{e=f
b=g
goto b
}
*_i32(a,uint32(l2))=b
l=int64(*_u32(a,uint32(l1)))
j=Fn18870(m,l0,l,f)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
return j
a:h=Fn18870(m,l0,0,1)
a=m.M
i=m.ExcPending
if i==0{return h
}
c:return 0
}
func Fn21689(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(l0)+28)
Fn18831(m,b,c,9126502,211)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0))
Fn17726(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0))=0
g= *_i32(a,uint32(l0)+4)
Fn17726(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
Fn18829(m,l0,9126502,214)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
}
func Fn21703(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(l0)+28)
Fn18831(m,b,c,9126375,175)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0))
Fn18343(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0))=0
g= *_i32(a,uint32(l0)+4)
Fn18343(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
Fn18829(m,l0,9126375,178)
a=m.M
i=m.ExcPending
if i==0{return
}
a:return
}
func Fn21747(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+56)
Fn18829(m,b,9121857,872)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+60)
Fn18829(m,d,9121857,873)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+28)
Fn18831(m,f,g,9121857,874)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18829(m,l0,9121857,875)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
}
func Fn21776(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+44)
Fn18829(m,b,9122092,713)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+48)
Fn18829(m,d,9122092,714)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(l0)+24)
Fn18831(m,f,g,9122092,715)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18829(m,l0,9122092,716)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
}
func Fn22057(m*base.Module)int32{b:=m.M
var a,e,c,f,g,d int32
a=Fn18826(m,136,9133449,59)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a!=0{goto b
}
d=0
c:return d
a:return 0
b:c=Fn18029(m)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=c
if c!=0{*(*int32)(unsafe.Add(b,uint32(a)+132))= -1
d=a
goto c
}
Fn18829(m,a,9133449,63)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
return 0
}
func Fn22064(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,c,d,h,i,j,k,b,l,n,e int32
f=Fn22065(m,l0,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto b
}
e=0
c:return e
a:return 0
b:c= *_i32(a,uint32(l0)+4)
if l1!=0{goto d
}
b=0
l=Fn22059(m,c,b,b,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=l
goto c
d:d=l0+8
h= *_i32(a,uint32(d))
i=Fn22059(m,c,l1,l2,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn20064(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return i
}
func Fn22081(m*base.Module,l0 int32)int32{b:=m.M
var a,d,c,e,f int32
a=Fn18827(m,116,9119998,85)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
if a!=0{goto c
}
b:Fn18829(m,a,9119998,87)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
return 0
d: *(*int32)(unsafe.Add(b,uint32(a)))=l0
return a
a:return 0
c:c=Fn18693(m)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=c
if c!=0{goto d
}
goto b
goto b
}
func Fn22110(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,p,h,q,b,d,i,j,c,e,f,g,k,l int32
n= *_i32(a,uint32(l0)+8)
if n==0{goto c
}
*_i32(a,uint32(l0)+4)=1
if l2!=0{goto d
}
e:return 1
c:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9120172,119,8896200)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=0
Fn17930(m,57,114,h,h)
a=m.M
q=m.ExcPending
if q==0{return 0
}
a:return 0
d:b=l0+16
d= *_i32(a,uint32(b)+224)
if d!=0{goto f
}
e=l1
f=l2
g:g=f&15
if 16<=uint32(f){goto h
}
l=e
i:if g!=0{goto j
}
*_i32(a,uint32(b)+224)=0
b:goto e
j:if g!=0{goto k
}
l: *_i32(a,uint32(b)+224)=g
goto b
m:if l2!=0{goto n
}
o: *_i32(a,uint32(b)+224)=l2+d
goto b
f:i=l0+224
j=i+d
c=16-d
if uint32(l2)<uint32(c){goto m
}
if c!=0{goto p
}
q:Fn20414(m,b,i,16,1)
a=m.M
e=l1+c
f=l2-c
goto g
p:base.MemoryCopy(m,j,l1,c)
goto q
h:k=f& -16
Fn20414(m,b,e,k,1)
a=m.M
l=e+k
goto i
n:base.MemoryCopy(m,j,l1,l2)
goto o
k:base.MemoryCopy(m,l0+224,l,g)
goto l
}
func Fn22111(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,b,f,g int32
c= *_i32(a,uint32(l0)+8)
if c==0{goto b
}
*_i32(a,uint32(l0)+4)=1
Fn20415(m,l0+16,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l2))=16
return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9120172,139,8803319)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,57,114,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn22362(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,d,i,j,k,l,b int32
c=0
e=Fn22363(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e==0{b=c
goto b
}
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+76)
if h!=2{b=c
goto b
}
d=1
*_i32(a,uint32(l0)+268)=d
i=int32(*_u8(a,uint32(l0)+272))
j=i&224|d
*_u8(a,uint32(l0)+272)=uint8(j)
k=Fn22364(m,l0,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=k
b:return b
a:return 0
}
func Fn22370(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c=0
d=Fn22363(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{b=c
goto b
}
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+76)
if g!=2{b=c
goto b
}
*_i32(a,uint32(l0)+268)=1
h=int32(*_u8(a,uint32(l0)+272))
i=h&224|2
*_u8(a,uint32(l0)+272)=uint8(i)
j=Fn22364(m,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
b:return b
a:return 0
}
func Fn22378(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c=0
d=Fn22363(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{b=c
goto b
}
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+76)
if g!=2{b=c
goto b
}
*_i32(a,uint32(l0)+268)=3
h=int32(*_u8(a,uint32(l0)+272))
i=h&224|13
*_u8(a,uint32(l0)+272)=uint8(i)
j=Fn22364(m,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
b:return b
a:return 0
}
func Fn22379(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c=0
d=Fn22363(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{b=c
goto b
}
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+76)
if g!=2{b=c
goto b
}
*_i32(a,uint32(l0)+268)=3
h=int32(*_u8(a,uint32(l0)+272))
i=h&224|15
*_u8(a,uint32(l0)+272)=uint8(i)
j=Fn22364(m,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
b:return b
a:return 0
}
func Fn22382(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c=0
d=Fn22363(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{b=c
goto b
}
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+76)
if g!=2{b=c
goto b
}
*_i32(a,uint32(l0)+268)=2
h=int32(*_u8(a,uint32(l0)+272))
i=h&224|21
*_u8(a,uint32(l0)+272)=uint8(i)
j=Fn22364(m,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
b:return b
a:return 0
}
func Fn22383(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c=0
d=Fn22363(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{b=c
goto b
}
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+76)
if g!=3{b=c
goto b
}
*_i32(a,uint32(l0)+268)=4
h=int32(*_u8(a,uint32(l0)+272))
i=h&228|1
*_u8(a,uint32(l0)+272)=uint8(i)
j=Fn22364(m,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
b:return b
a:return 0
}
func Fn22388(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c=0
d=Fn22363(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{b=c
goto b
}
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+76)
if g!=3{b=c
goto b
}
*_i32(a,uint32(l0)+268)=4
h=int32(*_u8(a,uint32(l0)+272))
i=h&228|2
*_u8(a,uint32(l0)+272)=uint8(i)
j=Fn22364(m,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
b:return b
a:return 0
}
func Fn22392(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c=0
d=Fn22363(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{b=c
goto b
}
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+76)
if g!=3{b=c
goto b
}
*_i32(a,uint32(l0)+268)=5
h=int32(*_u8(a,uint32(l0)+272))
i=h&228|9
*_u8(a,uint32(l0)+272)=uint8(i)
j=Fn22364(m,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
b:return b
a:return 0
}
func Fn22393(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c=0
d=Fn22363(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d==0{b=c
goto b
}
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+76)
if g!=3{b=c
goto b
}
*_i32(a,uint32(l0)+268)=5
h=int32(*_u8(a,uint32(l0)+272))
i=h&228|11
*_u8(a,uint32(l0)+272)=uint8(i)
j=Fn22364(m,l0,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
b:return b
a:return 0
}
func Fn22585(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,g,h,c,d,e,i,f int32
a=Fn22588(m,l0,l1,l2)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a!=0{goto b
}
f=0
c:return f
a:return 0
b:h= *(*int32)(unsafe.Add(b,uint32(a)+12))
c=16
d=h-c
if int32(1)<<(uint(d)%32)&65793!=0{goto d
}
e=0
e:if e==0{goto f
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=2
f=a
goto c
d:e=base.B2i32(uint32(d)<=uint32(c))
goto e
f:Fn22587(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
}
func Fn22599(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,c,h,i,j,k,l,n,b int32
d=1
e= *_i32(a,uint32(l0)+44)
if e!=0{b=d
goto a
}
f= *_i32(a,uint32(l0)+8)
switch f{case 0:goto c
case 1:goto d
default:b=d
}
a:return b
c:c=0
h= *_i32(a,uint32(l0)+12)
i=Fn17205(m,h,10,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=0{b=c
goto a
}
k= *_i32(a,uint32(l0)+12)
l=Fn17216(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
b=base.B2i32(l!=0)
goto a
d:g= *_i32(a,uint32(l0)+16)
return g
b:return 0
}
func Fn22651(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=Fn18826(m,264,9123446,55)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
c=0
d:k=m.G0
m.G0=k+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:h= *_i32(a,uint32(l0)+112)
i= *_i32(a,uint32(h)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=b
goto d
}
func Fn22742(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,S,e,b,c,l,r,s,f,T,g,U,h,V,W,X int32
var t,n,i,u,d,v,Y,w,x,y,Z,z,A,o,aa,B int32
var C,D,ab,E,F,G,p,ac,H,I,J,ad,K,q,ae,L int32
var N,O,af,P,Q,j,R int32
k=l0+128
S=0
*_u16(a,uint32(k))=uint16(S)
e=l0+130
b=4
for{c=k+b
l=3
r=b+l
*_u8(a,uint32(c+5))=uint8(r)
s=4
f=2
T=b+f
*_u8(a,uint32(c+s))=uint8(T)
g=1
U=b+g
*_u8(a,uint32(c+l))=uint8(U)
*_u8(a,uint32(c+f))=uint8(b)
h=b-s
V=h+l
*_u8(a,uint32(c+g))=uint8(V)
W=h+f
*_u8(a,uint32(c))=uint8(W)
X=h+g
*_u8(a,uint32(c-g))=uint8(X)
*_u8(a,uint32(c-f))=uint8(h)
if r!=255{b=b+8
continue
}
break
break
}
t=0
n=t
i=5
u=t
for{d=k+i
v=d-3
Y=int32(*_u8(a,uint32(l1+n)))
w=int32(*_u8(a,uint32(v)))
x=Y+(u+w)
y=e+x&255
Z=int32(*_u8(a,uint32(y)))
*_u8(a,uint32(v))=uint8(Z)
*_u8(a,uint32(y))=uint8(w)
z=d-2
A=n+1
if l2!=A{o=A
}else{o=0
}
aa=int32(*_u8(a,uint32(l1+o)))
B=int32(*_u8(a,uint32(z)))
C=aa+(x+B)
D=e+C&255
ab=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(z))=uint8(ab)
*_u8(a,uint32(D))=uint8(B)
E=1
F=d-E
G=o+E
if l2!=G{p=G
}else{p=0
}
ac=int32(*_u8(a,uint32(l1+p)))
H=int32(*_u8(a,uint32(F)))
I=ac+(C+H)
J=e+I&255
ad=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(F))=uint8(ad)
*_u8(a,uint32(J))=uint8(H)
K=p+1
if l2!=K{q=K
}else{q=0
}
ae=int32(*_u8(a,uint32(l1+q)))
L=int32(*_u8(a,uint32(d)))
N=(ae+(L+I))&255
O=e+N
af=int32(*_u8(a,uint32(O)))
*_u8(a,uint32(d))=uint8(af)
*_u8(a,uint32(O))=uint8(L)
P=q+1
if l2!=P{Q=P
}else{Q=0
}
if uint32(i-5)<252{n=Q
i=i+4
u=N
continue
}
break
break
}
j=l0+392
base.MemoryFill(m,l0+408,int32(0),int32(76))
*_i64(a,uint32(j)+8)=1167088121787636990
*_i64(a,uint32(j))= -1167088121787636991
R=92
base.MemoryCopy(m,l0+484,j,R)
base.MemoryCopy(m,l0+576,j,R)
*_i32(a,uint32(l0)+104)=16
*_i32(a,uint32(l0)+668)= -1
return 1
}
func Fn22807(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
if l0!=0{goto b
}
c:return
b:Fn20067(m,l0+20)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+12)
Fn18829(m,c,9130771,62)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+8)
Fn18831(m,e,f,9130771,63)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18832(m,l0,28)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18829(m,l0,9130771,73)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
}
func Fn22837(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b)+12)=d
e= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(l0)+48)
Fn22757(m,l2,l1,l3,e,l0+32,b+12,f)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+108)=h
m.G0=b+16
return 1
}
func Fn22894(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,d,b,j,c,k,l int32
var e,f,g,n,h,o,p int64
_=k
i=m.G0
d=16
b=i-d
m.G0=b
j=m.G0
c=j-d
m.G0=c
if b!=0{*_i64(a,uint32(c)+8)=0
k=Fn37745(m,0,1000,c+8)
a=m.M
e= *_i64(a,uint32(c)+8)
f=1000000000
g=base.I64_div_u_s(e,f)
*_i64(a,uint32(b))=g
l=base.I32_div_u_s(base.I32_wrap_i64(e-g*f),int32(1000))
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(l)
}else{}
m.G0=c+16
n= *_i64(a,uint32(b))
h=1000
o= *_i64(a,uint32(b)+8)
p=base.I64_div_s(o,h)
*_f64(a,uint32(l1))=base.F64_div(base.F64_convert_i64_s(n*h+p+210866760000000),float64(8.64e+07))
m.G0=b+16
return 0
}
func Fn22981(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,c int32
b=0
if l0==b{c=b
goto a
}
d=int32(*_u16(a,uint32(l0)+16))
e=514
if d&e!=e{goto b
}
f=int32(*_u8(a,uint32(l0)+18))
if f!=1{goto b
}
g= *_i32(a,uint32(l0)+8)
return g
a:return c
b:if d&1!=0{c=b
goto a
}
h=Fn22866(m,l0,1)
a=m.M
i=m.ExcPending
if i==0{c=h
goto a
}
return 0
}
func Fn23023(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var d,c,e,f,b,g,h,i int32
d=l1-1
c=Fn23021(m,l0,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c==0{goto b
}
c:return c
a:return 0
b:f= *_i32(a,uint32(l0)+100)
b=f+d*40
g=int32(*_u8(a,uint32(b)+17))
if g&144==0{i=4
*_u16(a,uint32(b)+16)=uint16(i)
*_i64(a,uint32(b))=l2
goto c
}
Fn22916(m,b,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return c
}
func Fn23063(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,g,c,h,i,j,b int32
d=int32(*_u8(a,uint32(l0)))
if d==0{goto c
}
g=int32(*_u8(a,uint32(l0)))
if g==1{b=4
goto a
}
c=Fn23068(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if c!=0{b=c
goto a
}
i=Fn23065(m,l0,l1,l2,l3,0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
b=i
a:return b
c:e=Fn23065(m,l0,l1,l2,l3,0)
a=m.M
f=m.ExcPending
if f==0{return e
}
b:return 0
}
func Fn23110(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e,h,f,g int32
c=int32(*_u16(a,uint32(l0)+10))
if c&512!=0{b= *_i32(a,uint32(l0))
d=Fn37997(m,b)
a=m.M
if c&4!=0{e=b+d+1
h=Fn37997(m,e)
a=m.M
f=h+e
}else{f=b+d
}
g=f+1
}else{g=0
}
return g
}
func Fn23152(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b,k int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
f=int32(*_u8(a,uint32(l0)+16))
if f!=0{goto b
}
g= *_i32(a,uint32(l0)+24)
h= *(*int32)(unsafe.Add(a,_consts[119]))
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,g,0)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
b=base.B2i32(i==0)
d: *_i32(a,uint32(l1))=b
k=m.G0
m.G0=k+32
return 0
a:base.Wasm_trap_unreachable()
for{}
b:b=0
goto d
c:return 0
}
func Fn23171(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
_=f
b= *_i32(a,uint32(l0)+64)
c= *_i32(a,uint32(b))
if c==0{goto a
}
d=int32(*_u8(a,uint32(l0)+13))
if d==0{goto b
}
c:h=int32(*_u8(a,uint32(l0)+18))
if h==5{goto a
}
i=1
*_u8(a,uint32(l0)+18)=uint8(i)
a:j=int32(*_u8(a,uint32(l0)+12))
*_u8(a,uint32(l0)+19)=uint8(j)
return
b:e= *_i32(a,uint32(c)+32)
f=m.T0[e].(func(*base.Module,int32,int32)int32)(m,b,1)
a=m.M
g=m.ExcPending
if g==0{goto c
}
return
}
func Fn23204(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,e,f,g,h,d,i,c,j,k int32
b=int32(*_u16(a,uint32(l0)+16))
e= *_i32(a,uint32(l2)+12)
f= *_i32(a,uint32(l0)+52)
g= *_i32(a,uint32(f)+40)
h=base.I32_rem_u_s(e-b,g-4)
d=b+h
i=int32(*_u16(a,uint32(l0)+14))
if i<d{c=b
}else{c=d
}
*_u16(a,uint32(l2)+16)=uint16(c)
j= *_i32(a,uint32(l2)+8)
k=j+c-l1+4
*_u16(a,uint32(l2)+18)=uint16(k)
return
}
func Fn23287(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var b,j,t int64
var u,G,H,I,e,f,k,g,J,l,n,K,L,v,w,d int32
var o,h,x,N,y,z,O,P,Q,A,i,B,C,p,q,D int32
var R,r,E,s,c,S,T,U,V,W,X,Y,Z,F int32
b=l1
if uint64(b)<=127{goto a
}
if uint64(b)<=16383{goto b
}
if uint64(b)<=72057594037927935{goto c
}
*_u8(a,uint32(l0)+8)=uint8(b)
s=base.I32_wrap_i64(b)
c=128
S=int32(uint32(s)>>8)|c
*_u8(a,uint32(l0)+7)=uint8(S)
T=int32(uint32(s)>>15)|c
*_u8(a,uint32(l0)+6)=uint8(T)
U=int32(uint32(s)>>22)|c
*_u8(a,uint32(l0)+5)=uint8(U)
V=base.I32_wrap_i64(int64(uint64(b)>>29))|c
*_u8(a,uint32(l0)+4)=uint8(V)
W=base.I32_wrap_i64(int64(uint64(b)>>36))|c
*_u8(a,uint32(l0)+3)=uint8(W)
X=base.I32_wrap_i64(int64(uint64(b)>>43))|c
*_u8(a,uint32(l0)+2)=uint8(X)
Y=base.I32_wrap_i64(int64(uint64(b)>>50))|c
*_u8(a,uint32(l0)+1)=uint8(Y)
Z=base.I32_wrap_i64(int64(uint64(b)>>57))|c
*_u8(a,uint32(l0))=uint8(Z)
F=9
d:return F
a: *_u8(a,uint32(l0))=uint8(b)
return 1
b:u=base.I32_wrap_i64(b)
G=u&127
*_u8(a,uint32(l0)+1)=uint8(G)
H=int32(uint32(u)>>7)|128
*_u8(a,uint32(l0))=uint8(H)
return 2
c:I=m.G0
e=I-16
j=b
f=1
k=e+3
g=0
e:J=base.I32_wrap_i64(j)|128
*_u8(a,uint32(g+(e+6)))=uint8(J)
l=1
n=g+l
t=int64(uint64(j)>>7)
if t!=0{j=t
f=f+l
k=k+l
g=n
goto e
}
K=int32(*_u8(a,uint32(e)+6))
L=K&127
*_u8(a,uint32(e)+6)=uint8(L)
v=f&3
w=0
if 4<=uint32(f){goto f
}
B=g
C=w
g:p=l0+C
q=e+6+B
D=v
h:R=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(p))=uint8(R)
r=1
E=D-r
if E!=0{p=p+r
q=q-r
D=E
goto h
}
i:F=n
goto d
f:d=k
o=w
j:h=l0+o
x=3
N=int32(*_u8(a,uint32(d+x)))
*_u8(a,uint32(h))=uint8(N)
y=1
z=2
O=int32(*_u8(a,uint32(d+z)))
*_u8(a,uint32(h+y))=uint8(O)
P=int32(*_u8(a,uint32(d+y)))
*_u8(a,uint32(h+z))=uint8(P)
Q=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(h+x))=uint8(Q)
A=4
i=o+A
if f&-4!=i{d=d-A
o=i
goto j
}
if v==0{goto i
}
B=i^ -1+n
C=i
goto g
}
func Fn23319(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,g,c,d int32
b= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+4)=e
f=int32(*_u8(a,uint32(b)+24))
if f&2!=0{goto b
}
a: *_u8(a,uint32(b)+18)=uint8(base.B2i32(l1==2))
c=0
*_u8(a,uint32(b)+17)=uint8(base.B2i32(l1!=c))
d=c
c:return d
b:g=int32(*_u8(a,uint32(b)+17))
if g!=base.B2i32(l1!=0){d=8
goto c
}
goto a
goto a
}
func Fn23406(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,c,e int64
var f,g int32
d= *_i64(a,uint32(l0)+8)
b= *_i64(a,uint32(l0)+16)
c=base.I64_extend_i32_u(l2)
if uint64(d)<=uint64(b+c){Fn23379(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
if l2!=0{g= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,g+base.I32_wrap_i64(b),l1,l2)
}else{}
e= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=e+c
return
}
func Fn23443(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c,d int32
a=Fn22872(m,l0,72)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
if a==0{goto b
}
*(*int64)(unsafe.Add(b,uint32(a)+12))=0
*(*int64)(unsafe.Add(b,uint32(a)))=17179869185
*(*int32)(unsafe.Add(b,uint32(a)+20))=0
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
c:return a
a:return 0
b:if l1==0{goto c
}
Fn22853(m,l0,l1)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
return a
}
func Fn23521(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
c=m.G0
b=c-16
m.G0=b
d=int32(*_u8(a,uint32(l1)))
if d!=169{goto a
}
e= *_i32(a,uint32(l1)+40)
if e!=0{goto a
}
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b))=g
Fn22913(m,f,9553300,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
a:m.G0=b+16
return 0
b:return 0
}
func Fn23895(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,e,f,g,h,b,i,j,d,k,l int32
c= *_i32(a,uint32(l0)+8)
e=int32(*_i16(a,uint32(c)+16))
if 0<=e{goto c
}
h= *_i32(a,uint32(c)+8)
b=h
d:if b==0{goto a
}
i= *_i32(a,uint32(b)+8)
if i!=0{goto a
}
j= *_i32(a,uint32(l2))
d=Fn22988(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(b)+8)=d
if d!=0{goto a
}
Fn22993(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:return
c:f=Fn23012(m,l0,16)
a=m.M
g=m.ExcPending
if g==0{b=f
goto d
}
b:return
}
func Fn23946(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,d int32
b=0
base.MemoryFill(m,int32(28167216),b,int32(100))
*(*int32)(unsafe.Add(a,_consts[120]))=1
*(*int32)(unsafe.Add(a,_consts[121]))=10
c= *(*int32)(unsafe.Add(a,_consts[122]))
*(*int32)(unsafe.Add(a,_consts[123]))=base.B2i32(c==b)
e= *(*int32)(unsafe.Add(a,_consts[124]))
if c!=0{d=b
}else{d=e
}
*(*int32)(unsafe.Add(a,_consts[125]))=d
return 0
}
func Fn24161(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,h,b,i,f,g,c int32
d=0
e= *_i32(a,uint32(l0)+100)
if e==d{c=d
goto a
}
h= *_i32(a,uint32(l0)+96)
b=e
b:i= *_i32(a,uint32(b))
if h!=i{goto c
}
g= *_i32(a,uint32(b)+4)
if l1==0{c=g
goto a
}
*_i64(a,uint32(b)+4)=0
c=g
a:return c
c:f= *_i32(a,uint32(b)+12)
if f!=0{b=f
goto b
}
c=d
goto a
}
func Fn24277(m*base.Module,l0 int32){a:=m.M
var e,h,b,c,f,d,g int32
e= *_i32(a,uint32(l0))
if e!=0{h= *_i32(a,uint32(l0)+8)
c=e
d=h
b=c
f=d
for{g= *_i32(a,uint32(b))
*_i32(a,uint32(b))=f
if g!=0{c=g
d=b
b=c
f=d
continue
}
break
break
}
*_i32(a,uint32(l0)+8)=b
*_i32(a,uint32(l0))=0
}else{}
*_i32(a,uint32(l0)+4)=0
return
}
func Fn24280(m*base.Module,l0 int32)int32{a:=m.M
var c,d,g,e,f,h,i,b int32
c=0
d= *_i32(a,uint32(l0)+4)
if d==c{b=c
}else{g= *_i32(a,uint32(l0)+8)
if g!=0{b=c
}else{e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+20)
if uint32(e)<uint32(f){b=c
}else{if uint32(f)<uint32(e){b=1
}else{h= *_i32(a,uint32(d)+12)
i= *_i32(a,uint32(d)+4)
b=base.B2i32(uint32(i)<=uint32(h))
}
}
}
}
return b
}
func Fn24293(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
*_i32(a,uint32(l5))=0
c=56
c:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+32)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,b,l1,l2,l3,l4,l5)
a=m.M
j=m.ExcPending
if j==0{c=i
goto c
}
return 0
}
func Fn24294(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
*_i32(a,uint32(l4))=0
c=55
c:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+36)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b,l1,l2,l3,l4)
a=m.M
j=m.ExcPending
if j==0{c=i
goto c
}
return 0
}
func Fn24310(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c int32
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=l1
e=int32(*_u8(a,uint32(l0)+16))
f= *_i32(a,uint32(l0)+12)
b=l1
for{*_u8(a,uint32(b)+16)=uint8(e)
*_i32(a,uint32(b)+12)=f
c= *_i32(a,uint32(b)+4)
if c!=0{b=c
continue
}
break
break
}
*_i32(a,uint32(b)+4)=d
return
}
func Fn24316(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{d:=m.M
var e,a,f,j,g,b,k,c,h,i int32
e=0
if l0==e{goto b
}
a=l0
f=e
c:j= *(*int32)(unsafe.Add(d,uint32(a)))
g= *(*int32)(unsafe.Add(d,uint32(j)+40))
if g==16107{c=f
goto a
}
b=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,a,l1,l3,l4,l5)
d=m.M
k=m.ExcPending
if k!=0{goto d
}
if l2!=0{c=b
goto a
}
if b!=0{i=b
goto e
}
c=b
a:h= *(*int32)(unsafe.Add(d,uint32(a)+4))
if h!=0{a=h
f=c
goto c
}
i=c
e:return i
b:return 0
d:return 0
}
func Fn24398(m*base.Module,l0 int32,l1 int32,l2 int32)int64{a:=m.M
var c,j,d,k,l,e,b,i,f int64
var g,h,n,o,p int32
c=0
g=l1+l2<<4+224
j= *_i64(a,uint32(g))
if j==c{f=c
}else{d= *_i64(a,uint32(l1)+256)
if d<=0{f=c
}else{h=l0+1096
Fn25425(m,h)
a=m.M
k= *_i64(a,uint32(h))
l= *_i64(a,uint32(g))
e=k-l
if 9223372036854774<e{b=9223372036854775807
}else{if e< -9223372036854774{b=int64(-9223372036854775807-1)
}else{n= *_i32(a,uint32(h)+8)
o= *_i32(a,uint32(g)+8)
p=base.I32_div_s(n-o,int32(1000))
b=base.I64_extend_i32_s(p)+e*1000
}
}
if b==d{i= -1
}else{i=d-b
}
f=i
}
}
return f
}
func Fn24403(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,g,h,a int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+168))
if c!=0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+180))
if d!=0{a=d
goto a
}
if l1==1{goto b
}
f= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if f!=0{a=f
goto a
}
g=12
c:h= *(*int32)(unsafe.Add(b,uint32(g+l0)))
a=h
a:return a
b:e= *(*int32)(unsafe.Add(b,uint32(l0)+24))
if e!=0{a=e
goto a
}
g=20
goto c
}
func Fn24425(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,e,f,g,h,d,i,j,b int32
c=0
e= *_i32(a,uint32(l2)+444)
if e!=0{b=c
goto a
}
f= *_i32(a,uint32(l2)+440)
if f&1048580==0{goto c
}
d:d=1
i= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=i+d
Fn24422(m,l0,l1,l2,0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
b=d
a:return b
c:g=Fn24427(m,l2,l1,l3+8)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=0{b=c
goto a
}
goto d
b:return 0
}
func Fn24429(m*base.Module,l0 int32,l1 int32,l2 int32)int32{f:=m.M
var b,a,e,d,c int32
b=0
if l2==b{c=b
goto a
}
a=l0+l2-1
b:if uint32(a)<uint32(l0){c=b
goto a
}
e=int32(*(*uint8)(unsafe.Add(f,uint32(a))))
d=a-1
if e!=l1&255{a=d
goto b
}
c=d+1
a:return c
}
func Fn24435(m*base.Module)int32{a:=m.M
var g,b,h,c,d,e,f int32
g= *(*int32)(unsafe.Add(a,_consts[126]))
b=m.T0[g].(func(*base.Module,int32,int32)int32)(m,1,1032)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
if b!=0{c=0
for{d=b+c
e=0
*_i32(a,uint32(d)+8)=e
*_i32(a,uint32(d)+12)=e
*_i64(a,uint32(d))=0
f=c+16
if f!=1008{c=f
continue
}
break
break
}
*_i64(a,uint32(b)+1008)=9223372036854775807
}else{}
return b
}
func Fn24698(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,d,i,e,j,c int32
b=0
if l0==b{goto c
}
f= *_i32(a,uint32(l0)+48)
g= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
*_i32(a,uint32(l0)+48)=d
if l1==d{c=b
goto b
}
i= *(*int32)(unsafe.Add(a,_consts[128]))
e=m.T0[i].(func(*base.Module,int32)int32)(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+48)=e
if e!=0{c=b
goto b
}
c=27
b:return c
c:return 43
a:return 0
}
func Fn24699(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,d,i,e,j,c int32
b=0
if l0==b{goto c
}
f= *_i32(a,uint32(l0)+56)
g= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
*_i32(a,uint32(l0)+56)=d
if l1==d{c=b
goto b
}
i= *(*int32)(unsafe.Add(a,_consts[128]))
e=m.T0[i].(func(*base.Module,int32)int32)(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+56)=e
if e!=0{c=b
goto b
}
c=27
b:return c
c:return 43
a:return 0
}
func Fn24700(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,d,i,e,j,c int32
b=0
if l0==b{goto c
}
f= *_i32(a,uint32(l0)+52)
g= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
*_i32(a,uint32(l0)+52)=d
if l1==d{c=b
goto b
}
i= *(*int32)(unsafe.Add(a,_consts[128]))
e=m.T0[i].(func(*base.Module,int32)int32)(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+52)=e
if e!=0{c=b
goto b
}
c=27
b:return c
c:return 43
a:return 0
}
func Fn24784(m*base.Module,l0 int32){a:=m.M
var c,b,e,f,g,d,h int32
c= *_i32(a,uint32(l0)+300)
if c!=0{goto b
}
c: *_i32(a,uint32(l0)+304)=0
Fn25153(m,l0+288)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:b=c
d:e= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+300)=e
f= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[f].(func(*base.Module,int32))(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d= *_i32(a,uint32(l0)+300)
if d!=0{b=d
goto d
}
goto c
a:return
}
func Fn24803(m*base.Module,l0 int32)int32{a:=m.M
var c,g,b,h,i,j,k,l,d,e,n,o,p,q int32
var r,s,f int64
_=k
*_i64(a,uint32(l0)+1392)= -1
c=l0+1096
g=m.G0
b=g-32
m.G0=b
h=Fn37733(m,26781864,b+16)
a=m.M
if h==0{goto c
}
k=Fn37732(m,b)
a=m.M
s= *_i64(a,uint32(b))
l= *_i32(a,uint32(b)+8)
f=s
d=l
d: *_i32(a,uint32(c)+8)=d
*_i64(a,uint32(c))=f
m.G0=b+32
e=Fn24804(m,l0,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e!=0{goto b
}
o=int32(*_u8(a,uint32(l0)+1564))
if o&17!=0{goto b
}
p= *_i32(a,uint32(l0)+280)
Fn24731(m,p,9843598,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b:return e
c:r= *_i64(a,uint32(b)+16)
i= *_i32(a,uint32(b)+24)
j=base.I32_div_s(i,int32(1000))
f=r
d=j
goto d
a:return 0
}
func Fn24909(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,c,g,h,i,j,d int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+16)
c=Fn25192(m,f,8746239)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c!=0{goto b
}
d=2
c:m.G0=b+16
return d
a:return 0
b:h= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b))=h
i=Fn24833(m,l0,c,8635152,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=i
goto c
}
func Fn24932(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
Fn24838(m,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l2)+120)
g= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l2)+120)=0
i= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[i].(func(*base.Module,int32))(m,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=m.G0
m.G0=k+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn24945(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,c,g,h,i,j,d int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+16)
c=Fn25192(m,f,8746280)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c!=0{goto b
}
d=2
c:m.G0=b+16
return d
a:return 0
b:h= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b))=h
i=Fn24833(m,l0,c,8635152,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=i
goto c
}
func Fn24973(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,a,c,e,f,g,h int32
d=m.G0
a=d-16
m.G0=a
c=Fn25035(m,l0,l1,l2,l3,a+15)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if c!=0{}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+15)))
if f&1==0{}else{g=int32(*(*uint16)(unsafe.Add(b,uint32(l0)+277)))
h=g|32
*(*uint16)(unsafe.Add(b,uint32(l0)+277))=uint16(h)
}
}
m.G0=a+16
return c
}
func Fn24994(m*base.Module)int32{b:=m.M
var c,a,d,e int32
c= *(*int32)(unsafe.Add(b,_consts[126]))
a=m.T0[c].(func(*base.Module,int32,int32)int32)(m,1,28)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{e=0
*(*uint16)(unsafe.Add(b,uint32(a)+24))=uint16(e)
*(*int64)(unsafe.Add(b,uint32(a)+16))= -1
*(*int64)(unsafe.Add(b,uint32(a)+8))=8589934592
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+24
*(*int32)(unsafe.Add(b,uint32(a)))=a+16
}else{}
return a
}
func Fn25063(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d,e,f,g,h,i,j int32
_,_=f,h
a=Fn17984(m)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto b
}
c=Fn17991(m,a,24236444)
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto c
}
f=Fn17992(m,a,l1,l2)
g=m.ExcPending
if g!=0{goto a
}
h=Fn17994(m,a,l0,0)
i=m.ExcPending
if i!=0{goto a
}
Fn17985(m,a)
j=m.ExcPending
if j==0{return 0
}
a:return 0
b:return 27
c:Fn17985(m,a)
e=m.ExcPending
if e!=0{goto a
}
return 2
}
func Fn25073(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
Fn24838(m,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l2)+112)
g= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l2)+112)=0
i= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[i].(func(*base.Module,int32))(m,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=m.G0
m.G0=k+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn25090(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,c,g,h,i,j,d int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+16)
c=Fn25192(m,f,8746156)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c!=0{goto b
}
d=2
c:m.G0=b+16
return d
a:return 0
b:h= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b))=h
i=Fn24833(m,l0,c,8635152,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=i
goto c
}
func Fn25105(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,f,g,h,e int32
if l2==0{goto a
}
c=l0
a=l1
d=l2-1
b:f=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
g=int32(*(*uint8)(unsafe.Add(b,uint32(f)+uint32(_consts[129]))))
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(g)
h=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if h==0{goto a
}
e=1
if d!=0{c=c+e
a=a+e
d=d-e
goto b
}
a:return
}
func Fn25106(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,f,g,h,e int32
if l2==0{goto a
}
c=l0
a=l1
d=l2-1
b:f=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
g=int32(*(*uint8)(unsafe.Add(b,uint32(f)+uint32(_consts[130]))))
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(g)
h=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if h==0{goto a
}
e=1
if d!=0{c=c+e
a=a+e
d=d-e
goto b
}
a:return
}
func Fn25133(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,c,d,j,k,l,q,x,y,z,r,n,o,e,s int32
var f,g,h,A,B,C,t,i,u,D,v,w int32
p= *_i32(a,uint32(l0)+488)
if p!=0{goto e
}
f:w=0
g:return w
e:b=p
h:c= *_i32(a,uint32(b))
if c==0{goto c
}
if l1==0{goto c
}
d=int32(*_u8(a,uint32(c)))
if l2==0{goto i
}
if d==0{goto j
}
j=c+1
k=l1
l=l2
q=d
k:x=int32(*_u8(a,uint32(q)+uint32(_consts[129])))
y=int32(*_u8(a,uint32(k)))
z=int32(*_u8(a,uint32(y)+uint32(_consts[129])))
if x!=z{goto l
}
r=1
n=k+r
o=l-r
e=int32(*_u8(a,uint32(j)))
if e==0{f=n
g=e
h=o
goto a
}
s=1
if l!=s{j=j+s
k=n
l=o
q=e
goto k
}
f=n
g=e
h=o
a:if h==0{goto m
}
A=int32(*_u8(a,uint32(g)+uint32(_consts[129])))
B=int32(*_u8(a,uint32(f)))
C=int32(*_u8(a,uint32(B)+uint32(_consts[129])))
i=base.B2i32(A==C)
b:if i!=0{goto n
}
d:v= *_i32(a,uint32(b)+4)
if v!=0{b=v
goto h
}
goto f
c:t=0
i=base.B2i32(c|l1==t)&base.B2i32(l2!=t)
goto b
i:f=l1
g=d
h=l2
goto a
j:f=l1
g=d
h=l2
goto a
l:i=0
goto b
m:i=1
goto b
n:u= *_i32(a,uint32(b))
D=int32(*_u8(a,uint32(u+l2)))
if D&254==58{w=u
goto g
}
goto d
goto d
}
func Fn25155(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,c,f int32
var g int64
b=int32(uint32(l1)>>6)
d= *_i32(a,uint32(l0)+4)
if uint32(d)<=uint32(b){}else{e= *_i32(a,uint32(l0))
c=e+b<<3
g= *_i64(a,uint32(c))
*_i64(a,uint32(c))=g|int64(1)<<(uint(base.I64_extend_i32_u(l1))%64)
f= *_i32(a,uint32(l0)+8)
if uint32(f)<=uint32(b){}else{*_i32(a,uint32(l0)+8)=b
}
}
return
}
func Fn25229(m*base.Module,l0 int32,l1 int32){d:=m.M
var f,a,b,c,g,h,i,e int32
_=h
f=m.G0
a=f-16
m.G0=a
b=l1
c=0
a:g=int32(*(*uint8)(unsafe.Add(d,uint32(l0+c))))
*(*int32)(unsafe.Add(d,uint32(a)))=g
h=Fn24725(m,b,3,8432604,a)
d=m.M
i=m.ExcPending
if i!=0{goto b
}
e=c+1
if e!=32{b=b+2
c=e
goto a
}
m.G0=a+16
return
b:return
}
func Fn25257(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
if l2!=0{goto c
}
d:j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
c:e= *_i32(a,uint32(l2)+272)
Fn25070(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn25153(m,l2+276)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[h].(func(*base.Module,int32))(m,l2)
a=m.M
i=m.ExcPending
if i==0{goto d
}
a:return
}
func Fn25343(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,o,p,q,e,f,g,j,k,l,h,n,i,b int32
if l0|l1==0{b=1
goto a
}
c=0
if l0==c{b=c
goto a
}
if l1==0{b=c
goto a
}
d= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l1)+4)
if d!=o{b=c
goto a
}
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l1))
e=0
if d==e{i=e
goto b
}
f=p
g=q
j=d
c:k=int32(*_u8(a,uint32(f)))
l=int32(*_u8(a,uint32(g)))
if k==l{goto d
}
i=k-l
b:b=base.B2i32(i==0)
a:return b
d:h=1
n=j-h
if n!=0{f=f+h
g=g+h
j=n
goto c
}
i=e
goto b
}
func Fn25405(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,e,f,c int32
if l1== -1{return 0
}
d= *(*int32)(unsafe.Add(b,_consts[131]))
a=m.T0[d].(func(*base.Module,int32)int32)(m,l1+1)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{if l1==0{}else{if l1==0{}else{base.MemoryCopy(m,a,l0,l1)
}
}
f=0
*(*uint8)(unsafe.Add(b,uint32(l1+a)))=uint8(f)
c=a
}else{c=0
}
return c
}
func Fn25446(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l1))
c=Fn2322(m,b)
a=m.M
d= *_i32(a,uint32(l1+5))
e=Fn2322(m,d)
a=m.M
f=int32(*_u16(a,uint32(l1)+3))
*_i32(a,uint32(l0)+4)=e&2147483647
g=0
*_u16(a,uint32(l0)+10)=uint16(g)
*_u16(a,uint32(l0)+8)=uint16(f)
*_i32(a,uint32(l0))=int32(uint32(c)>>8)
return
}
func Fn25481(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
c=l1+1332
b= *_i32(a,uint32(l0)+48)
if b==0{goto a
}
d=int32(*_u8(a,uint32(b)+92))
if d!=0{goto a
}
e= *_i32(a,uint32(l1)+328)
if b==e{goto a
}
Fn25462(m,b,c)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
Fn25566(m,c,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:Fn25566(m,c,l0)
a=m.M
h=m.ExcPending
if h==0{return 0
}
b:return 0
}
func Fn25512(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,a,g,d,h,f,i,j int32
var c int64
e=l0+1332
a=Fn25565(m,e,96)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if a==0{goto b
}
c=0
*(*int64)(unsafe.Add(b,uint32(a)+85))=c
*(*int64)(unsafe.Add(b,uint32(a)+80))=c
*(*int64)(unsafe.Add(b,uint32(a)+72))=c
*(*int64)(unsafe.Add(b,uint32(a)+64))=c
*(*int64)(unsafe.Add(b,uint32(a)+56))=c
d=0
*(*uint8)(unsafe.Add(b,uint32(a)+16))=uint8(d)
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
*(*uint16)(unsafe.Add(b,uint32(a)+10))=uint16(d)
*(*uint8)(unsafe.Add(b,uint32(a)+9))=uint8(d)
h=8
*(*uint8)(unsafe.Add(b,uint32(a)+8))=uint8(h)
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=4
f=Fn25482(m,l0,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if f==0{goto c
}
Fn25566(m,e,a)
b=m.M
j=m.ExcPending
if j==0{return f
}
a:return 0
b:return-901
c:return 0
}
func Fn25593(m*base.Module,l0 int32)int32{a:=m.M
var f,g,b,c,h,d,i,e int32
f= *_i32(a,uint32(l0)+340)
g= *_i32(a,uint32(l0+332)+4)
if g!=0{b=f
c=g
for{h= *_i32(a,uint32(c)+28)
if uint32(b)<uint32(h){d=h
}else{d=b
}
i= *_i32(a,uint32(c))
if i!=0{b=d
c=i
continue
}
break
break
}
e=d
}else{e=f
}
*_i32(a,uint32(l0)+340)=e+1
return e
}
func Fn25603(m*base.Module,l0 int32)int32{a:=m.M
var h,b,i,c,j,d,k,e,l,f int32
var g,n,o int64
_=i
if l0==0{goto b
}
h=m.G0
b=h-16
m.G0=b
*_i64(a,uint32(b)+8)=0
g=1000000000
i=Fn37745(m,0,g,b+8)
a=m.M
n= *_i64(a,uint32(b)+8)
o=base.I64_div_u_s(n,g)
m.G0=b+16
c:c=Fn25596(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c== -37{goto d
}
f=c
e:return f
b:return-39
a:return 0
d:d= *_i32(a,uint32(l0)+76)
k= *_i32(a,uint32(d)+96)
if k==0{goto f
}
e=Fn25744(m,d,o)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e==0{goto c
}
f=e
goto e
f:return-37
}
func Fn25665(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l1==0{goto a
}
b= *_i32(a,uint32(l1))
if b==0{goto a
}
f= *_i32(a,uint32(l0)+12)
m.T0[f].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
*_i32(a,uint32(l1))=0
a:h=m.G0
m.G0=h+32
return 0
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn25709(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{b:=m.M
var d,a,e,f,g,c int32
var h int64
d=m.G0
a=d-32
m.G0=a
e=Fn25708(m,a,a,l2,l3,l4,l5,l6,l7)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if e==0{g= *(*int32)(unsafe.Add(b,uint32(a)+8))
*(*int32)(unsafe.Add(b,uint32(l1)+8))=g
h= *(*int64)(unsafe.Add(b,uint32(a)))
*(*int64)(unsafe.Add(b,uint32(l1)))=h
c=0
}else{c=1
}
m.G0=a+32
return c
}
func Fn25711(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{b:=m.M
var d,a,e,f,g,c int32
var h int64
d=m.G0
a=d-16
m.G0=a
e=Fn25710(m,a,a,l2,l3,l4,l5,l6,l7)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
if e==0{g= *(*int32)(unsafe.Add(b,uint32(a)+8))
*(*int32)(unsafe.Add(b,uint32(l1)+8))=g
h= *(*int64)(unsafe.Add(b,uint32(a)))
*(*int64)(unsafe.Add(b,uint32(l1)))=h
c=0
}else{c=1
}
m.G0=a+16
return c
}
func Fn25726(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
if l1!=0{goto b
}
c:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l1))
if b!=0{goto d
}
e:h= *_i32(a,uint32(l0)+12)
m.T0[h].(func(*base.Module,int32,int32))(m,l1,l0)
a=m.M
i=m.ExcPending
if i!=0{goto f
}
goto c
d:f= *_i32(a,uint32(l0)+12)
m.T0[f].(func(*base.Module,int32,int32))(m,b,l0)
a=m.M
g=m.ExcPending
if g==0{goto e
}
f:return
}
func Fn25769(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l0)+36)
f= *_i32(a,uint32(l0)+32)
Fn25779(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
m.T0[f].(func(*base.Module,int32,int32))(m,e,l0)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn25783(m*base.Module,l0 int32,l1 int32,l2 int32)int32{o:=m.M
var h,a,i,b,c,d,e,j,k,l,f,n,g int32
h=8
if uint32(h)<uint32(l2){a=h
goto a
}
if l2!=0{a=l2
goto a
}
return-1
a:if 7<uint32(l1){goto c
}
i=8
if uint32(i)<uint32(l1+a){goto d
}
b=a
e:c=0
if b==c{g=c
goto b
}
d=l0+l1
e=l1+24778200
j=b
f:k=int32(*(*uint8)(unsafe.Add(o,uint32(d))))
l=int32(*(*uint8)(unsafe.Add(o,uint32(e))))
if k==l{goto g
}
g=k-l
b:return g
c:return-1
d:b=i-l1
goto e
g:f=1
n=j-f
if n!=0{d=d+f
e=e+f
j=n
goto f
}
g=c
goto b
}
func Fn25802(m*base.Module,l0 int32,l1 int32)int32{var a,c float64
var b int32
if uint32(l0-1)<=253{a=float64(255)
c=Fn37887(m,base.F64_div(base.F64_convert_i32_u(l0),a),base.F64_mul(base.F64_convert_i32_s(l1),float64(1e-05)))
b=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(c,a),float64(0.5))))
}else{b=l0
}
return b&255
}
func Fn25808(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+180)
if b==0{goto a
}
m.T0[b].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
d:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
a:Fn25809(m,l1)
a=m.M
g=m.ExcPending
if g==0{goto d
}
c:return
}
func Fn25824(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0==0{goto a
}
if l1==0{goto a
}
b= *_i32(a,uint32(l0)+760)
if b!=0{goto c
}
Fn38023(m,l1)
a=m.M
a:g=m.G0
m.G0=g+32
return
b:base.Wasm_trap_unreachable()
for{}
c:m.T0[b].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
f=m.ExcPending
if f==0{goto a
}
return
}
func Fn25827(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+756)
if b==0{goto a
}
g=m.T0[b].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
c=g
d:j=m.G0
m.G0=j+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:i=Fn38022(m,l1)
a=m.M
c=i
goto d
c:return 0
}
func Fn25836(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+192)
if b!=0{goto b
}
Fn25806(m,l0,8721713)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
a:base.Wasm_trap_unreachable()
for{}
d:h=m.G0
m.G0=h+32
return
b:m.T0[b].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f==0{goto d
}
c:return
}
func Fn25905(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e int32
if l0==0{goto a
}
*_i32(a,uint32(l0)+196)=l1
if l3!=0{goto b
}
b=16688
c: *_i32(a,uint32(l0)+480)=b
if l2!=0{goto d
}
c=16689
e: *_i32(a,uint32(l0)+188)=c
d= *_i32(a,uint32(l0)+192)
if d==0{goto a
}
*_i32(a,uint32(l0)+192)=0
Fn25808(m,l0,8908608)
a=m.M
e=m.ExcPending
if e!=0{goto f
}
a:return
b:b=l3
goto c
d:c=l2
goto e
f:return
}
func Fn25921(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
*_i32(a,uint32(l1)+8)=0
*_i64(a,uint32(l1))=0
switch l0-2{case 0:b=4
goto a
case 1:goto b
case 2:goto c
default:}
d:return
a: *_i32(a,uint32(l1+b))=1
goto d
b: *_i32(a,uint32(l1)+4)=1
b=8
goto a
c: *_i32(a,uint32(l1))=1
goto b
}
func Fn25944(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int64
var d int32
b=0
*_i32(a,uint32(l0)+48)=0
*_i32(a,uint32(l0)+12)=1
*_i64(a,uint32(l0)+40)=1
d= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=d
c= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+4)=c
return
}
func Fn25965(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,b int32
c=1
d= *_i32(a,uint32(l0)+12)
if d==0{b=c
goto a
}
e= *_i32(a,uint32(l0)+168)
if e!=0{b=c
goto a
}
f= *_i32(a,uint32(l0)+8)
if f!=825259617{goto c
}
b:h= *_i32(a,uint32(l0)+140)
b=base.B2i32(h!=0)
a:return b
c:g= *_i32(a,uint32(l0)+8)
if g!=1684632167{b=c
goto a
}
goto b
goto b
}
func Fn25967(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,e,h,i,a,f,j,g,d int32
c=0
e= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if e==c{d=c
goto a
}
h= *(*int32)(unsafe.Add(b,uint32(l0)))
i= *(*int32)(unsafe.Add(b,uint32(l1)))
a=h
f=e
b:j= *(*int32)(unsafe.Add(b,uint32(a)))
if i!=j{goto c
}
d=a
a:return d
c:g=f-1
if g!=0{a=a+72
f=g
goto b
}
d=c
goto a
}
func Fn26111(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var c,d,a,e,b int32
c=0
d=l0+3
if uint64(2147418112-base.I64_extend_i32_u(d))<uint64(base.I64_extend_i32_u(l1)){b=c
}else{a=Fn38022(m,l1+d)
f=m.M
if a==0{b=c
}else{e=(l0+a+3)&(0-l0)
*(*int32)(unsafe.Add(f,uint32(e-4)))=a
b=e
}
}
return b
}
func Fn26118(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l0)+20)
h=m.T0[b].(func(*base.Module,int32,int32)int32)(m,f,g)
a=m.M
i=m.ExcPending
if i==0{j= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=j|base.B2i32(h==0)
goto c
}
return
}
func Fn26126(m*base.Module,l0 int32,l1 int32)int32{var b,a,c,d,e,f,g,h int32
b=0
if b<l0{a=l0
}else{a=b
}
switch l1-10{case 0:e=1023
if uint32(e)<=uint32(a){f=e
}else{f=a
}
return f
default:c=255
if uint32(c)<=uint32(a){d=c
}else{d=a
}
return d
case 2:g=4095
if uint32(g)<=uint32(a){h=g
}else{h=a
}
return h
}
}
func Fn26172(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
if l0<=l1{return 24780560
}
a=l1<<4
if l0*13<=a{return 24781600
}
if l0*11<=a{return 24782624
}
if a<l0*9{b=24784672
}else{b=24783648
}
return b
}
func Fn26181(m*base.Module,l0 int32){a:=m.M
var f,d,g,b,h,i,c,e int32
if l0==0{return
}
f= *_i32(a,uint32(l0)+80)
if f!=0{d= *_i32(a,uint32(l0)+76)
if d!=0{g= *_i32(a,uint32(d-4))
Fn38023(m,g)
a=m.M
}else{}
}else{}
b= *_i32(a,uint32(l0)+68)
if b!=0{if b!=0{h= *_i32(a,uint32(b)+8)
Fn26114(m,h)
a=m.M
i= *_i32(a,uint32(b)+12)
Fn26114(m,i)
a=m.M
Fn26114(m,b)
a=m.M
}else{}
}else{}
c= *_i32(a,uint32(l0)+72)
if c!=0{if c!=0{Fn26114(m,c)
a=m.M
}else{}
}else{}
if l0==0{}else{e= *_i32(a,uint32(l0)+144)
if e==0{}else{Fn26107(m,e)
a=m.M
*_i32(a,uint32(l0)+144)=0
}
}
base.MemoryFill(m,l0,int32(0),int32(148))
return
}
func Fn26189(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,c,d,h,b int32
e= *_i32(a,uint32(l2))
if e==0{*_i32(a,uint32(l1))=0
f= *_i32(a,uint32(l0)+4)
b=128-f
}else{g= *_i32(a,uint32(l2)+4)
c= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=c
d=0
if g==d{b=d
}else{h= *_i32(a,uint32(l0)+4)
b=128-(c+h)
}
}
*_i32(a,uint32(l1)+4)=b
return
}
func Fn26404(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c int32
var d,e,f,g int64
b=l0
c=32
for{if c!=0{d= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+24)=d
e= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+16)=e
f= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=f
g= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=g
b=b+l1
c=c-1
continue
}
break
break
}
return
}
func Fn26408(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c int32
var d,e,f,g int64
b=l0
c=16
for{if c!=0{d= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+24)=d
e= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+16)=e
f= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=f
g= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=g
b=b+l1<<1
c=c-1
continue
}
break
break
}
return
}
func Fn26416(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c int32
var d,e,f,g int64
b=l0
c=16
for{if c!=0{d= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+24)=d
e= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+16)=e
f= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=f
g= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=g
b=b+l1
c=c-1
continue
}
break
break
}
return
}
func Fn26417(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c int32
var d,e,f,g int64
b=l0
c=64
for{if c!=0{d= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+24)=d
e= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+16)=e
f= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=f
g= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=g
b=b+l1
c=c-1
continue
}
break
break
}
return
}
func Fn26422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c int32
var d,e,f,g int64
b=l0
c=8
for{if c!=0{d= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+24)=d
e= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+16)=e
f= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=f
g= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=g
b=b+l1
c=c-1
continue
}
break
break
}
return
}
func Fn26428(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c int32
var d,e,f,g int64
b=l0
c=8
for{if c!=0{d= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+24)=d
e= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+16)=e
f= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=f
g= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=g
b=b+l1<<1
c=c-1
continue
}
break
break
}
return
}
func Fn26429(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c int32
var d,e,f,g int64
b=l0
c=32
for{if c!=0{d= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+24)=d
e= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+16)=e
f= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=f
g= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=g
b=b+l1<<1
c=c-1
continue
}
break
break
}
return
}
func Fn26434(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c int32
var d,e,f,g int64
b=l0
c=4
for{if c!=0{d= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+24)=d
e= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+16)=e
f= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=f
g= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=g
b=b+l1<<1
c=c-1
continue
}
break
break
}
return
}
func Fn26462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
var e,d int64
a=l0
b=0
for{if base.B2i32(b==64)==0{e=int64(*(*uint8)(unsafe.Add(c,uint32(b+l3))))
d=e*72340172838076673
*(*int64)(unsafe.Add(c,uint32(a)+8))=d
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1
b=b+1
continue
}
break
break
}
return
}
func Fn26775(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,c,f,g,b int32
if l1==0{d=int32(*_u8(a,uint32(l0)+2))
return base.B2i32(uint32((d-9)&255)<3)
}
e=int32(*_u8(a,uint32(l0)+155))
if e&128!=0{b=0
}else{c=0
f=int32(*_i8(a,uint32(l0)+16))
if c<f{b=c
}else{g=int32(*_u8(a,uint32(l0)+3))
b=base.B2i32(uint32((g-9)&255)<3)
}
}
return b
}
func Fn26816(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,f,A,B,j,C,k,D,l,n,E,F,G,H,c,g int32
var I,J,o,K,p,L,q,r,N,O,P,Q,d,h,R,S int32
var s,T,t,U,u,v,V,W,X,Y,e,i,Z,aa,w,ab int32
var x,ac,y,z,ad,ae,af,ag int32
b=l0+1
f=4
for{if f!=0{A=int32(*_u8(a,uint32(l3)))
B=int32(*_u8(a,uint32(l2)))
j=b-3
C=int32(*_u8(a,uint32(j)))
k=b-2
D=int32(*_u8(a,uint32(k)))
l=1
n=b-l
E=int32(*_u8(a,uint32(n)))
F=int32(*_u8(a,uint32(b)))
G=Fn26810(m,A,B,C,D,E,F)
a=m.M
H=int32(*_u8(a,uint32(l4)))
Fn26811(m,G,H,j,k,n,b)
a=m.M
b=b+l1
f=f-l
continue
}
break
break
}
c=l0+l1<<2+1
g=4
for{if g!=0{I=int32(*_u8(a,uint32(l3)))
J=int32(*_u8(a,uint32(l2)))
o=c-3
K=int32(*_u8(a,uint32(o)))
p=c-2
L=int32(*_u8(a,uint32(p)))
q=1
r=c-q
N=int32(*_u8(a,uint32(r)))
O=int32(*_u8(a,uint32(c)))
P=Fn26810(m,I,J,K,L,N,O)
a=m.M
Q=int32(*_u8(a,uint32(l4)))
Fn26811(m,P,Q,o,p,r,c)
a=m.M
c=c+l1
g=g-q
continue
}
break
break
}
d=l0+l1<<3+1
h=4
for{if h!=0{R=int32(*_u8(a,uint32(l3)))
S=int32(*_u8(a,uint32(l2)))
s=d-3
T=int32(*_u8(a,uint32(s)))
t=d-2
U=int32(*_u8(a,uint32(t)))
u=1
v=d-u
V=int32(*_u8(a,uint32(v)))
W=int32(*_u8(a,uint32(d)))
X=Fn26810(m,R,S,T,U,V,W)
a=m.M
Y=int32(*_u8(a,uint32(l4)))
Fn26811(m,X,Y,s,t,v,d)
a=m.M
d=d+l1
h=h-u
continue
}
break
break
}
e=l0+l1*12+1
i=4
for{if i!=0{Z=int32(*_u8(a,uint32(l3)))
aa=int32(*_u8(a,uint32(l2)))
w=e-3
ab=int32(*_u8(a,uint32(w)))
x=e-2
ac=int32(*_u8(a,uint32(x)))
y=1
z=e-y
ad=int32(*_u8(a,uint32(z)))
ae=int32(*_u8(a,uint32(e)))
af=Fn26810(m,Z,aa,ab,ac,ad,ae)
a=m.M
ag=int32(*_u8(a,uint32(l4)))
Fn26811(m,af,ag,w,x,z,e)
a=m.M
e=e+l1
i=i-y
continue
}
break
break
}
return
}
func Fn26825(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{var a,b int32
a=1
b=3
return 0-base.B2i32(uint32(l2-l3+a)<uint32(b))&base.B2i32(uint32(l5-l4+a)<uint32(b))&base.B2i32(uint32(l1-l3+a)<uint32(b))&base.B2i32(uint32(l6-l4+a)<uint32(b))&base.B2i32(uint32(l0-l3+a)<uint32(b))&base.B2i32(uint32(l7-l4+a)<uint32(b))
}
func Fn26829(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,f,ai,aj,j,k,l,n,o,p,q,r,s,t,u,v int32
var ak,al,am,c,g,an,ao,w,x,y,z,A,B,C,D,E int32
var F,G,H,ap,aq,ar,I,d,h,as,at,J,K,L,N,O int32
var P,Q,R,S,T,U,V,au,av,aw,e,i,ax,ay,W,X int32
var Y,Z,aa,ab,ac,ad,ae,af,ag,ah,az,aA,aB int32
b=l0-3
f=4
for{if f!=0{ai=int32(*_u8(a,uint32(l3)))
aj=int32(*_u8(a,uint32(l2)))
j=int32(*_u8(a,uint32(b)))
k=1
l=b+k
n=int32(*_u8(a,uint32(l)))
o=b+2
p=int32(*_u8(a,uint32(o)))
q=b+3
r=int32(*_u8(a,uint32(q)))
s=b+4
t=int32(*_u8(a,uint32(s)))
u=b+5
v=int32(*_u8(a,uint32(u)))
ak=Fn26818(m,ai,aj,j,n,p,r,t,v)
a=m.M
al=int32(*_u8(a,uint32(l4)))
am=Fn26819(m,j,n,p,r,t,v)
a=m.M
Fn26820(m,ak,al,am,b,l,o,q,s,u)
a=m.M
b=b+l1
f=f-k
continue
}
break
break
}
c=l0+l1<<2-3
g=4
for{if g!=0{an=int32(*_u8(a,uint32(l3)))
ao=int32(*_u8(a,uint32(l2)))
w=int32(*_u8(a,uint32(c)))
x=1
y=c+x
z=int32(*_u8(a,uint32(y)))
A=c+2
B=int32(*_u8(a,uint32(A)))
C=c+3
D=int32(*_u8(a,uint32(C)))
E=c+4
F=int32(*_u8(a,uint32(E)))
G=c+5
H=int32(*_u8(a,uint32(G)))
ap=Fn26818(m,an,ao,w,z,B,D,F,H)
a=m.M
aq=int32(*_u8(a,uint32(l4)))
ar=Fn26819(m,w,z,B,D,F,H)
a=m.M
Fn26820(m,ap,aq,ar,c,y,A,C,E,G)
a=m.M
c=c+l1
g=g-x
continue
}
break
break
}
I=3
d=l0+l1<<(uint(I)%32)-I
h=4
for{if h!=0{as=int32(*_u8(a,uint32(l3)))
at=int32(*_u8(a,uint32(l2)))
J=int32(*_u8(a,uint32(d)))
K=1
L=d+K
N=int32(*_u8(a,uint32(L)))
O=d+2
P=int32(*_u8(a,uint32(O)))
Q=d+3
R=int32(*_u8(a,uint32(Q)))
S=d+4
T=int32(*_u8(a,uint32(S)))
U=d+5
V=int32(*_u8(a,uint32(U)))
au=Fn26818(m,as,at,J,N,P,R,T,V)
a=m.M
av=int32(*_u8(a,uint32(l4)))
aw=Fn26819(m,J,N,P,R,T,V)
a=m.M
Fn26820(m,au,av,aw,d,L,O,Q,S,U)
a=m.M
d=d+l1
h=h-K
continue
}
break
break
}
e=l0+l1*12-3
i=4
for{if i!=0{ax=int32(*_u8(a,uint32(l3)))
ay=int32(*_u8(a,uint32(l2)))
W=int32(*_u8(a,uint32(e)))
X=1
Y=e+X
Z=int32(*_u8(a,uint32(Y)))
aa=e+2
ab=int32(*_u8(a,uint32(aa)))
ac=e+3
ad=int32(*_u8(a,uint32(ac)))
ae=e+4
af=int32(*_u8(a,uint32(ae)))
ag=e+5
ah=int32(*_u8(a,uint32(ag)))
az=Fn26818(m,ax,ay,W,Z,ab,ad,af,ah)
a=m.M
aA=int32(*_u8(a,uint32(l4)))
aB=Fn26819(m,W,Z,ab,ad,af,ah)
a=m.M
Fn26820(m,az,aA,aB,e,Y,aa,ac,ae,ag)
a=m.M
e=e+l1
i=i-X
continue
}
break
break
}
return
}
func Fn26964(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c,f,g,h int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
d= *_i32(a,uint32(l0)+uint32(_consts[132]))
if d==0{return 1
}
e= *_i32(a,uint32(d)+16)
c= *_i32(a,uint32(e))
f=int32(*_u8(a,uint32(c)+uint32(_consts[133])))
*_i32(a,uint32(b))=f
g=int32(*_u8(a,uint32(c)+uint32(_consts[134])))
*_i32(a,uint32(b)+4)=g
h=int32(*_u8(a,uint32(c)+uint32(_consts[135])))
*_i32(a,uint32(b)+8)=h
return 0
}
func Fn26988(m*base.Module,l0 int32,l1 int32)int32{var a int32
if l0!=0{if l1<0{return 0-int32(uint32(4096-l1)>>13)
}
return int32(uint32(l1+4096)>>13)
}
if l1<0{a=0-int32(uint32(8192-l1)>>14)
}else{a=int32(uint32(l1- -8192)>>14)
}
return a<<1
}
func Fn27032(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,d,e,b,c,i int32
if uint32(l4)<=8{goto c
}
d=l0+3544
d:e=3
switch l3-11{case 0,1:b=e
goto a
case 2,3,4,5:goto e
case 6:goto f
case 7:goto g
default:}
if l3==4{b=e
goto a
}
e:b=l3
a:c=b
b:i= *_i32(a,uint32(d+c<<2))
return i
c:f= *_i32(a,uint32(l1)+4048)
g= *_i32(a,uint32(f))
h=int32(*_u16(a,uint32(g)+155))
d=l1+l2*1336+h&7*76+136
goto d
f:c=9
goto b
g:c=10
goto b
}
func Fn27034(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,h,d,e,b,c,i int32
if uint32(l4)<=8{goto c
}
d=l0+7192
d:e=3
switch l3-11{case 0,1:b=e
goto a
case 2,3,4,5:goto e
case 6:goto f
case 7:goto g
default:}
if l3==4{b=e
goto a
}
e:b=l3
a:c=b
b:i= *_i32(a,uint32(d+c<<2))
return i
c:f= *_i32(a,uint32(l1)+4048)
g= *_i32(a,uint32(f))
h=int32(*_u16(a,uint32(g)+155))
d=l1+l2*1336+h&7*76+744
goto d
f:c=9
goto b
g:c=10
goto b
}
func Fn27074(m*base.Module,l0 int32)int32{d:=m.M
var b,c,e,f,a int32
b=0
c= *(*int32)(unsafe.Add(d,uint32(l0)+456))
if c==7{a=b
}else{if c&248!=0{a=b
}else{e= *(*int32)(unsafe.Add(d,uint32(l0+(c+1)&15<<2+216)))
if e== -1{a=b
}else{f= *(*int32)(unsafe.Add(d,uint32(l0+e<<2+396)))
a=f
}
}
}
return a
}
func Fn27077(m*base.Module,l0 int32){b:=m.M
var d,a,c,e,f int32
d= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[136])))
a=0
a:if a==32{goto b
}
c=a+(l0+396)
e= *(*int32)(unsafe.Add(b,uint32(c)))
Fn27079(m,e,d)
b=m.M
f=m.ExcPending
if f!=0{goto c
}
*(*int32)(unsafe.Add(b,uint32(c)))=0
a=a+4
goto a
b:return
c:return
}
func Fn27119(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,d,h,i,c,j,e,k,l,b int32
f= *_i32(a,uint32(l0)+uint32(_consts[137]))
g=int32(*_u8(a,uint32(f)+77))
if g!=0{b=0
}else{d=1
h=int32(*_u8(a,uint32(l1)+12))
if h!=d{b=d
}else{i= *_i32(a,uint32(l1)+4048)
c= *_i32(a,uint32(i))
j=int32(*_u8(a,uint32(c)+155))
if j&128!=0{b=0
}else{e=0
k=int32(*_i8(a,uint32(c)+16))
if e<k{b=e
}else{l=int32(*_u8(a,uint32(c)+3))
b=base.B2i32(l==13)
}
}
}
}
return b
}
func Fn27141(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,e,c,f,g,d,h int32
b=l0+l2<<1
e=int32(*_u16(a,uint32(b)+uint32(_consts[138])))
c=l1<<2
f= *_i32(a,uint32(c)+uint32(_consts[139]))
g= *_i32(a,uint32(c)+uint32(_consts[140]))
d=e+f*g
*_u16(a,uint32(b)+uint32(_consts[138]))=uint16(d)
h=int32(uint32(d&65520)>>4)
*_u16(a,uint32(b)+uint32(_consts[141]))=uint16(h)
return
}
func Fn27238(m*base.Module,l0 int32)int32{b:=m.M
var d,e,c,f,g,h,i,a int32
d=1
e= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[142])))
if uint32(d)<uint32(e){a=d
}else{c=0
if e!=0{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[143]))))
if f!=0{a=c
}else{g= *(*int32)(unsafe.Add(b,uint32(l0)))
h= *(*int32)(unsafe.Add(b,uint32(g)+uint32(_consts[144])))
if h==0{a=c
}else{i=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[145]))))
a=base.B2i32(i!=1)
}
}
}
}
return a
}
func Fn27242(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,a,g,h,f int32
c=l0+2976
d= *(*int32)(unsafe.Add(b,uint32(l1)))
if d==0{e=l0+2984
*(*int32)(unsafe.Add(b,uint32(l1)))=e
a=e
}else{a=d
}
g= *(*int32)(unsafe.Add(b,uint32(c)))
h=base.I32_div_s(a-c-8,int32(168))
if uint32(h)<uint32(g){*(*int32)(unsafe.Add(b,uint32(l1)))=a+168
f=a
}else{f=0
}
return f
}
func Fn27367(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-592
m.G0=a
c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
e= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*float32)(unsafe.Add(b,uint32(a)+420))=base.F32_div(base.F32_convert_i32_s(e),float32(10))
f=Fn27249(m,l0,c)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+592
return f
}
func Fn27513(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,d,c,e,f,b int32
var g,h int64
a=0
g=base.I64_extend_i32_u(l1)
d=a
for{c=d+1
h=int64(uint64(g)>>7)
if h!=0{g=h
d=c
continue
}
break
break
}
if uint32(l3)<uint32(l1){b=a
}else{e=l3-l1
if uint32(e)<uint32(l0){b=a
}else{f=l0+c
if uint32(e)<uint32(f){b=a
}else{if l1!=0{base.MemoryCopy(m,l2+f,l0+l2,l1)
}else{}
b=c
}
}
}
return b
}
func Fn27529(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var l,f,g,n,h,o,b,c,i,p,q,j,r,d,e,k int32
l= *_i32(a,uint32(l4)+uint32(_consts[146]))
f=2
g=l0<<(uint(f)%32)
n=int32(*_u8(a,uint32(g)+uint32(_consts[147])))
if l3!=0{h=l1<<(uint(f)%32)
}else{h=n
}
o=h&255
b=l
c=l1
for{if c!=0{*_u8(a,uint32(b))=uint8(o)
i=1
b=b+i
c=c-i
continue
}
break
break
}
p= *_i32(a,uint32(l4)+uint32(_consts[148]))
q=int32(*_u8(a,uint32(g)+uint32(_consts[149])))
if l3!=0{j=l2<<2
}else{j=q
}
r=j&255
d=p
e=l2
for{if e!=0{*_u8(a,uint32(d))=uint8(r)
k=1
d=d+k
e=e-k
continue
}
break
break
}
return
}
func Fn27607(m*base.Module,l0 int32,l1 int32,l2 int32)int32{f:=m.M
var b,c,d,e,a int32
b=int32(1)<<(uint(l0)%32)
if b&399376!=0{a=0
}else{if b&99848!=0{a=l1
}else{if l1!=0{c=1
}else{c=2
}
if l2!=0{a=c
}else{d=1
e=int32(*(*uint8)(unsafe.Add(f,uint32(int32(base.Ui32(int32(394756))>>(uint(l0)%32))&d|l1<<(uint(d)%32))+uint32(_consts[150]))))
a=e
}
}
}
return a&255
}
func Fn27632(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,h,e,f,g,i int32
if l1!=0{}else{b=int32(*_u16(a,uint32(l0)))
if b&1!=0{c=base.I32_extend16_s(b)
if c<=0{d=1
}else{d= -1
}
h=d+c
*_u16(a,uint32(l0))=uint16(h)
}else{}
e=int32(*_u16(a,uint32(l0)+2))
if e&1==0{}else{f=base.I32_extend16_s(e)
if f<=0{g=1
}else{g= -1
}
i=g+f
*_u16(a,uint32(l0)+2)=uint16(i)
}
}
return
}
func Fn27635(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,c,n,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
c=p-16
m.G0=c
n=128
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==n)==0{b=0
j=h
k=i
for{if base.B2i32(b==n)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>14))
}
func Fn27641(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,o,c,e,f,g,h,i,b,j,k,p,q,l,r int32
var n int64
d=0
o=m.G0
c=o-16
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==64)==0{b=0
j=h
k=i
for{if base.B2i32(b==128)==0{p=int32(*_u8(a,uint32(e+b)))
q=int32(*_u8(a,uint32(f+b)))
l=p-q
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
n=int64(*_i32(a,uint32(c)+12))
r= *_i32(a,uint32(l4))
m.G0=c+16
return r-base.I32_wrap_i64(int64(uint64(n*n)>>13))
}
func Fn27644(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,o,c,e,f,g,h,i,b,j,k,p,q,l,r int32
var n int64
d=0
o=m.G0
c=o-16
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==128)==0{b=0
j=h
k=i
for{if base.B2i32(b==64)==0{p=int32(*_u8(a,uint32(e+b)))
q=int32(*_u8(a,uint32(f+b)))
l=p-q
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
n=int64(*_i32(a,uint32(c)+12))
r= *_i32(a,uint32(l4))
m.G0=c+16
return r-base.I32_wrap_i64(int64(uint64(n*n)>>13))
}
func Fn27647(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,c,n,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
c=p-16
m.G0=c
n=64
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==n)==0{b=0
j=h
k=i
for{if base.B2i32(b==n)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>12))
}
func Fn27650(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,o,c,e,f,g,h,i,b,j,k,p,q,l,r int32
var n int64
d=0
o=m.G0
c=o-16
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==32)==0{b=0
j=h
k=i
for{if base.B2i32(b==64)==0{p=int32(*_u8(a,uint32(e+b)))
q=int32(*_u8(a,uint32(f+b)))
l=p-q
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
n=int64(*_i32(a,uint32(c)+12))
r= *_i32(a,uint32(l4))
m.G0=c+16
return r-base.I32_wrap_i64(int64(uint64(n*n)>>11))
}
func Fn27653(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,o,c,e,f,g,h,i,b,j,k,p,q,l,r int32
var n int64
d=0
o=m.G0
c=o-16
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==64)==0{b=0
j=h
k=i
for{if base.B2i32(b==32)==0{p=int32(*_u8(a,uint32(e+b)))
q=int32(*_u8(a,uint32(f+b)))
l=p-q
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
n=int64(*_i32(a,uint32(c)+12))
r= *_i32(a,uint32(l4))
m.G0=c+16
return r-base.I32_wrap_i64(int64(uint64(n*n)>>11))
}
func Fn27656(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,c,n,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
c=p-16
m.G0=c
n=32
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==n)==0{b=0
j=h
k=i
for{if base.B2i32(b==n)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>10))
}
func Fn27659(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,n,c,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
n=16
c=p-n
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==n)==0{b=0
j=h
k=i
for{if base.B2i32(b==32)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>9))
}
func Fn27662(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,n,c,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
n=16
c=p-n
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==32)==0{b=0
j=h
k=i
for{if base.B2i32(b==n)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>9))
}
func Fn27665(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,e,c,f,g,h,i,j,b,k,l,q,r,n,s int32
var o int64
d=0
p=m.G0
e=16
c=p-e
m.G0=c
f=l0
g=l2
h=d
i=d
j=d
for{if base.B2i32(h==e)==0{b=0
k=i
l=j
for{if base.B2i32(b==e)==0{q=int32(*_u8(a,uint32(f+b)))
r=int32(*_u8(a,uint32(g+b)))
n=q-r
b=b+1
k=n+k
l=n*n+l
continue
}
break
break
}
f=f+l1
g=g+l3
h=h+1
i=k
j=l
continue
}
break
break
}
*_i32(a,uint32(c+12))=i
*_i32(a,uint32(l4))=j
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>8))
}
func Fn27668(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,n,c,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
n=16
c=p-n
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==8)==0{b=0
j=h
k=i
for{if base.B2i32(b==n)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>7))
}
func Fn27671(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,n,c,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
n=16
c=p-n
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==n)==0{b=0
j=h
k=i
for{if base.B2i32(b==8)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>7))
}
func Fn27674(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,c,n,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
c=p-16
m.G0=c
n=8
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==n)==0{b=0
j=h
k=i
for{if base.B2i32(b==n)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>6))
}
func Fn27677(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,o,c,e,f,g,h,i,b,j,k,p,q,l,r int32
var n int64
d=0
o=m.G0
c=o-16
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==4)==0{b=0
j=h
k=i
for{if base.B2i32(b==8)==0{p=int32(*_u8(a,uint32(e+b)))
q=int32(*_u8(a,uint32(f+b)))
l=p-q
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
n=int64(*_i32(a,uint32(c)+12))
r= *_i32(a,uint32(l4))
m.G0=c+16
return r-base.I32_wrap_i64(int64(uint64(n*n)>>5))
}
func Fn27680(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,o,c,e,f,g,h,i,b,j,k,p,q,l,r int32
var n int64
d=0
o=m.G0
c=o-16
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==8)==0{b=0
j=h
k=i
for{if base.B2i32(b==4)==0{p=int32(*_u8(a,uint32(e+b)))
q=int32(*_u8(a,uint32(f+b)))
l=p-q
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
n=int64(*_i32(a,uint32(c)+12))
r= *_i32(a,uint32(l4))
m.G0=c+16
return r-base.I32_wrap_i64(int64(uint64(n*n)>>5))
}
func Fn27683(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,c,n,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
c=p-16
m.G0=c
n=4
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==n)==0{b=0
j=h
k=i
for{if base.B2i32(b==n)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>4))
}
func Fn27686(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,n,c,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
n=16
c=p-n
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==n)==0{b=0
j=h
k=i
for{if base.B2i32(b==4)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>6))
}
func Fn27689(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,n,c,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
n=16
c=p-n
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==4)==0{b=0
j=h
k=i
for{if base.B2i32(b==n)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>6))
}
func Fn27692(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,o,c,e,f,g,h,i,b,j,k,p,q,l,r int32
var n int64
d=0
o=m.G0
c=o-16
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==32)==0{b=0
j=h
k=i
for{if base.B2i32(b==8)==0{p=int32(*_u8(a,uint32(e+b)))
q=int32(*_u8(a,uint32(f+b)))
l=p-q
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
n=int64(*_i32(a,uint32(c)+12))
r= *_i32(a,uint32(l4))
m.G0=c+16
return r-base.I32_wrap_i64(int64(uint64(n*n)>>8))
}
func Fn27695(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,o,c,e,f,g,h,i,b,j,k,p,q,l,r int32
var n int64
d=0
o=m.G0
c=o-16
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==8)==0{b=0
j=h
k=i
for{if base.B2i32(b==32)==0{p=int32(*_u8(a,uint32(e+b)))
q=int32(*_u8(a,uint32(f+b)))
l=p-q
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
n=int64(*_i32(a,uint32(c)+12))
r= *_i32(a,uint32(l4))
m.G0=c+16
return r-base.I32_wrap_i64(int64(uint64(n*n)>>8))
}
func Fn27698(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,n,c,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
n=16
c=p-n
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==64)==0{b=0
j=h
k=i
for{if base.B2i32(b==n)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>10))
}
func Fn27701(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,p,n,c,e,f,g,h,i,b,j,k,q,r,l,s int32
var o int64
d=0
p=m.G0
n=16
c=p-n
m.G0=c
e=l0
f=l2
g=d
h=d
i=d
for{if base.B2i32(g==n)==0{b=0
j=h
k=i
for{if base.B2i32(b==64)==0{q=int32(*_u8(a,uint32(e+b)))
r=int32(*_u8(a,uint32(f+b)))
l=q-r
b=b+1
j=l+j
k=l*l+k
continue
}
break
break
}
e=e+l1
f=f+l3
g=g+1
h=j
i=k
continue
}
break
break
}
*_i32(a,uint32(c+12))=h
*_i32(a,uint32(l4))=i
o=int64(*_i32(a,uint32(c)+12))
s= *_i32(a,uint32(l4))
m.G0=c+16
return s-base.I32_wrap_i64(int64(uint64(o*o)>>10))
}
func Fn27712(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,i,f int64
var j,d,c,g,k,b,l int32
e=0
j=m.G0
d=16
c=j-d
m.G0=c
g=128
k=m.G0
b=k-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,g,g,b+8,b)
a=m.M
h= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(h)
i= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(i)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
l= *_i32(a,uint32(l4))
m.G0=c+16
return l-base.I32_wrap_i64(int64(uint64(f*f)>>14))
}
func Fn27713(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var f,u,b,q,r,s,c,g,h,i,t,j,k,d,v,w int32
var l int32
var e,n,o,p,x,y int64
f=0
u=m.G0
b=u-16
m.G0=b
e=0
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
if f<l5{q=l5
}else{q=f
}
r=0
if r<l4{s=l4
}else{s=r
}
c=1
g=l0<<(uint(c)%32)
h=l2<<(uint(c)%32)
i=f
n=e
o=e
for{if i!=q{t=0
j=t
k=s
d=t
p=o
for{if k!=0{v=int32(*_u16(a,uint32(g+d)))
w=int32(*_u16(a,uint32(h+d)))
l=v-w
j=l+j
k=k-1
d=d+2
p=p+base.I64_extend_i32_u(l*l)
continue
}
break
break
}
g=g+l1<<(uint(c)%32)
h=h+l3<<(uint(c)%32)
i=i+1
n=n+base.I64_extend_i32_s(j)
o=p
continue
}
break
break
}
*_i64(a,uint32(b))=n
*_i64(a,uint32(b+8))=o
x= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l6))=uint32(x)
y= *_i64(a,uint32(b))
*_u32(a,uint32(l7))=uint32(y)
m.G0=b+16
return
}
func Fn27725(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,f int64
var i,d,c,j,b,k int32
e=0
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,128,64,b+8,b)
a=m.M
g= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(g)
h= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(h)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
k= *_i32(a,uint32(l4))
m.G0=c+16
return k-base.I32_wrap_i64(int64(uint64(f*f)>>13))
}
func Fn27734(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,f int64
var i,d,c,j,b,k int32
e=0
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,64,128,b+8,b)
a=m.M
g= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(g)
h= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(h)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
k= *_i32(a,uint32(l4))
m.G0=c+16
return k-base.I32_wrap_i64(int64(uint64(f*f)>>13))
}
func Fn27743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,i,f int64
var j,d,c,g,k,b,l int32
e=0
j=m.G0
d=16
c=j-d
m.G0=c
g=64
k=m.G0
b=k-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,g,g,b+8,b)
a=m.M
h= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(h)
i= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(i)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
l= *_i32(a,uint32(l4))
m.G0=c+16
return l-base.I32_wrap_i64(int64(uint64(f*f)>>12))
}
func Fn27752(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,f int64
var i,d,c,j,b,k int32
e=0
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,64,32,b+8,b)
a=m.M
g= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(g)
h= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(h)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
k= *_i32(a,uint32(l4))
m.G0=c+16
return k-base.I32_wrap_i64(int64(uint64(f*f)>>11))
}
func Fn27761(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,f int64
var i,d,c,j,b,k int32
e=0
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,32,64,b+8,b)
a=m.M
g= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(g)
h= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(h)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
k= *_i32(a,uint32(l4))
m.G0=c+16
return k-base.I32_wrap_i64(int64(uint64(f*f)>>11))
}
func Fn27770(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,i,f int64
var j,d,c,g,k,b,l int32
e=0
j=m.G0
d=16
c=j-d
m.G0=c
g=32
k=m.G0
b=k-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,g,g,b+8,b)
a=m.M
h= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(h)
i= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(i)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
l= *_i32(a,uint32(l4))
m.G0=c+16
return l-base.I32_wrap_i64(int64(uint64(f*f)>>10))
}
func Fn27779(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,f int64
var i,c,d,j,b,k int32
e=0
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,32,c,b+8,b)
a=m.M
g= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(g)
h= *_i64(a,uint32(b))
*_u32(a,uint32(d+12))=uint32(h)
m.G0=b+c
f=int64(*_i32(a,uint32(d)+12))
k= *_i32(a,uint32(l4))
m.G0=d+16
return k-base.I32_wrap_i64(int64(uint64(f*f)>>9))
}
func Fn27788(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,f int64
var i,c,d,j,b,k int32
e=0
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,32,b+8,b)
a=m.M
g= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(g)
h= *_i64(a,uint32(b))
*_u32(a,uint32(d+12))=uint32(h)
m.G0=b+c
f=int64(*_i32(a,uint32(d)+12))
k= *_i32(a,uint32(l4))
m.G0=d+16
return k-base.I32_wrap_i64(int64(uint64(f*f)>>9))
}
func Fn27797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,f int64
var i,c,d,j,b,k int32
e=0
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,c,b+8,b)
a=m.M
g= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(g)
h= *_i64(a,uint32(b))
*_u32(a,uint32(d+12))=uint32(h)
m.G0=b+c
f=int64(*_i32(a,uint32(d)+12))
k= *_i32(a,uint32(l4))
m.G0=d+16
return k-base.I32_wrap_i64(int64(uint64(f*f)>>8))
}
func Fn27806(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,i,f int64
var j,c,d,g,k,b,l int32
e=0
j=m.G0
c=16
d=j-c
m.G0=d
g=8
k=m.G0
b=k-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,g,b+g,b)
a=m.M
h= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(h)
i= *_i64(a,uint32(b))
*_u32(a,uint32(d+12))=uint32(i)
m.G0=b+c
f=int64(*_i32(a,uint32(d)+12))
l= *_i32(a,uint32(l4))
m.G0=d+16
return l-base.I32_wrap_i64(int64(uint64(f*f)>>7))
}
func Fn27815(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,i,f int64
var j,c,d,g,k,b,l int32
e=0
j=m.G0
c=16
d=j-c
m.G0=d
g=8
k=m.G0
b=k-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,g,c,b+g,b)
a=m.M
h= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(h)
i= *_i64(a,uint32(b))
*_u32(a,uint32(d+12))=uint32(i)
m.G0=b+c
f=int64(*_i32(a,uint32(d)+12))
l= *_i32(a,uint32(l4))
m.G0=d+16
return l-base.I32_wrap_i64(int64(uint64(f*f)>>7))
}
func Fn27824(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,h,i,g int64
var j,d,c,e,k,b,l int32
f=0
j=m.G0
d=16
c=j-d
m.G0=c
e=8
k=m.G0
b=k-d
m.G0=b
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
Fn27709(m,l0,l1,l2,l3,e,e,b+e,b)
a=m.M
h= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(h)
i= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(i)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
l= *_i32(a,uint32(l4))
m.G0=c+16
return l-base.I32_wrap_i64(int64(uint64(g*g)>>6))
}
func Fn27833(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,i,f int64
var j,d,c,g,k,b,l int32
e=0
j=m.G0
d=16
c=j-d
m.G0=c
g=8
k=m.G0
b=k-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,g,4,b+g,b)
a=m.M
h= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(h)
i= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(i)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
l= *_i32(a,uint32(l4))
m.G0=c+16
return l-base.I32_wrap_i64(int64(uint64(f*f)>>5))
}
func Fn27842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,i,f int64
var j,d,c,g,k,b,l int32
e=0
j=m.G0
d=16
c=j-d
m.G0=c
g=8
k=m.G0
b=k-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,4,g,b+g,b)
a=m.M
h= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(h)
i= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(i)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
l= *_i32(a,uint32(l4))
m.G0=c+16
return l-base.I32_wrap_i64(int64(uint64(f*f)>>5))
}
func Fn27851(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,i,f int64
var j,d,c,g,k,b,l int32
e=0
j=m.G0
d=16
c=j-d
m.G0=c
g=4
k=m.G0
b=k-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,g,g,b+8,b)
a=m.M
h= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(h)
i= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(i)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
l= *_i32(a,uint32(l4))
m.G0=c+16
return l-base.I32_wrap_i64(int64(uint64(f*f)>>4))
}
func Fn27860(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,f int64
var i,c,d,j,b,k int32
e=0
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,4,c,b+8,b)
a=m.M
g= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(g)
h= *_i64(a,uint32(b))
*_u32(a,uint32(d+12))=uint32(h)
m.G0=b+c
f=int64(*_i32(a,uint32(d)+12))
k= *_i32(a,uint32(l4))
m.G0=d+16
return k-base.I32_wrap_i64(int64(uint64(f*f)>>6))
}
func Fn27869(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,f int64
var i,c,d,j,b,k int32
e=0
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,4,b+8,b)
a=m.M
g= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(g)
h= *_i64(a,uint32(b))
*_u32(a,uint32(d+12))=uint32(h)
m.G0=b+c
f=int64(*_i32(a,uint32(d)+12))
k= *_i32(a,uint32(l4))
m.G0=d+16
return k-base.I32_wrap_i64(int64(uint64(f*f)>>6))
}
func Fn27878(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,i,f int64
var j,d,c,g,k,b,l int32
e=0
j=m.G0
d=16
c=j-d
m.G0=c
g=8
k=m.G0
b=k-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,g,32,b+g,b)
a=m.M
h= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(h)
i= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(i)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
l= *_i32(a,uint32(l4))
m.G0=c+16
return l-base.I32_wrap_i64(int64(uint64(f*f)>>8))
}
func Fn27887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,i,f int64
var j,d,c,g,k,b,l int32
e=0
j=m.G0
d=16
c=j-d
m.G0=c
g=8
k=m.G0
b=k-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,32,g,b+g,b)
a=m.M
h= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(h)
i= *_i64(a,uint32(b))
*_u32(a,uint32(c+12))=uint32(i)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
l= *_i32(a,uint32(l4))
m.G0=c+16
return l-base.I32_wrap_i64(int64(uint64(f*f)>>8))
}
func Fn27896(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,f int64
var i,c,d,j,b,k int32
e=0
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,64,b+8,b)
a=m.M
g= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(g)
h= *_i64(a,uint32(b))
*_u32(a,uint32(d+12))=uint32(h)
m.G0=b+c
f=int64(*_i32(a,uint32(d)+12))
k= *_i32(a,uint32(l4))
m.G0=d+16
return k-base.I32_wrap_i64(int64(uint64(f*f)>>10))
}
func Fn27905(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,g,h,f int64
var i,c,d,j,b,k int32
e=0
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,64,c,b+8,b)
a=m.M
g= *_i64(a,uint32(b)+8)
*_u32(a,uint32(l4))=uint32(g)
h= *_i64(a,uint32(b))
*_u32(a,uint32(d+12))=uint32(h)
m.G0=b+c
f=int64(*_i32(a,uint32(d)+12))
k= *_i32(a,uint32(l4))
m.G0=d+16
return k-base.I32_wrap_i64(int64(uint64(f*f)>>10))
}
func Fn28016(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,s,c,d,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,e,w int32
var r int64
f=0
s=m.G0
c=16
d=s-c
m.G0=d
g=l0
h=l2
i=l3
j=f
k=f
l=f
for{if base.B2i32(4==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==c)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{e=0-int32(uint32(2048-q)>>12)
}else{e=int32(uint32(q+2048)>>12)
}
b=b+4
n=e*e+n
o=e+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+c
i=i+c
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(d+12))=l
r=int64(*_i32(a,uint32(d)+12))
w= *_i32(a,uint32(l4))
m.G0=d+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>4))
}
func Fn28019(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,s,c,d,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,e,w int32
var r int64
f=0
s=m.G0
c=16
d=s-c
m.G0=d
g=l0
h=l2
i=l3
j=f
k=f
l=f
for{if base.B2i32(8==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==c)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{e=0-int32(uint32(2048-q)>>12)
}else{e=int32(uint32(q+2048)>>12)
}
b=b+4
n=e*e+n
o=e+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+c
i=i+c
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(d+12))=l
r=int64(*_i32(a,uint32(d)+12))
w= *_i32(a,uint32(l4))
m.G0=d+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>5))
}
func Fn28021(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=32
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(4==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>5))
}
func Fn28023(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=32
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(8==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>6))
}
func Fn28025(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,t,r,c,f,g,h,i,j,k,l,b,n,o,p,u int32
var v,w,q,d,x int32
var s int64
e=0
t=m.G0
r=16
c=t-r
m.G0=c
f=32
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(r==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{u= *_i32(a,uint32(h+b))
v= *_i32(a,uint32(i+b))
w=int32(*_u8(a,uint32(p)))
q=u-v*w
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
s=int64(*_i32(a,uint32(c)+12))
x= *_i32(a,uint32(l4))
m.G0=c+16
return x-base.I32_wrap_i64(int64(uint64(s*s)>>7))
}
func Fn28027(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=64
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(8==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>7))
}
func Fn28029(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,t,r,c,f,g,h,i,j,k,l,b,n,o,p,u int32
var v,w,q,d,x int32
var s int64
e=0
t=m.G0
r=16
c=t-r
m.G0=c
f=64
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(r==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{u= *_i32(a,uint32(h+b))
v= *_i32(a,uint32(i+b))
w=int32(*_u8(a,uint32(p)))
q=u-v*w
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
s=int64(*_i32(a,uint32(c)+12))
x= *_i32(a,uint32(l4))
m.G0=c+16
return x-base.I32_wrap_i64(int64(uint64(s*s)>>8))
}
func Fn28031(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=64
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(32==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>9))
}
func Fn28033(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,t,r,c,f,g,h,i,j,k,l,b,n,o,p,u int32
var v,w,q,d,x int32
var s int64
e=0
t=m.G0
r=16
c=t-r
m.G0=c
f=128
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(r==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{u= *_i32(a,uint32(h+b))
v= *_i32(a,uint32(i+b))
w=int32(*_u8(a,uint32(p)))
q=u-v*w
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
s=int64(*_i32(a,uint32(c)+12))
x= *_i32(a,uint32(l4))
m.G0=c+16
return x-base.I32_wrap_i64(int64(uint64(s*s)>>9))
}
func Fn28035(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=128
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(32==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>10))
}
func Fn28037(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=128
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(64==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>11))
}
func Fn28039(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=256
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(32==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>11))
}
func Fn28041(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=256
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(64==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>12))
}
func Fn28043(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=256
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(128==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>13))
}
func Fn28045(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=512
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(64==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>13))
}
func Fn28047(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=512
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(128==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>14))
}
func Fn28049(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,s,b,d,g,h,i,j,k,l,c,n,o,p,t,u int32
var v,q,e,w int32
var r int64
f=0
s=m.G0
b=16
d=s-b
m.G0=d
g=l0
h=l2
i=l3
j=f
k=f
l=f
for{if base.B2i32(b==j)==0{c=0
n=k
o=l
p=g
for{if base.B2i32(c==b)==0{t= *_i32(a,uint32(h+c))
u= *_i32(a,uint32(i+c))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{e=0-int32(uint32(2048-q)>>12)
}else{e=int32(uint32(q+2048)>>12)
}
c=c+4
n=e*e+n
o=e+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+b
i=i+b
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(d+12))=l
r=int64(*_i32(a,uint32(d)+12))
w= *_i32(a,uint32(l4))
m.G0=d+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>6))
}
func Fn28051(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=64
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(4==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>6))
}
func Fn28053(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,s,c,d,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,e,w int32
var r int64
f=0
s=m.G0
c=s-16
m.G0=c
d=32
g=l0
h=l2
i=l3
j=f
k=f
l=f
for{if base.B2i32(d==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==d)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{e=0-int32(uint32(2048-q)>>12)
}else{e=int32(uint32(q+2048)>>12)
}
b=b+4
n=e*e+n
o=e+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+d
i=i+d
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>8))
}
func Fn28055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,s,c,f,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,d,w int32
var r int64
e=0
s=m.G0
c=s-16
m.G0=c
f=128
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(8==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>8))
}
func Fn28057(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,s,c,d,g,h,i,j,k,l,b,n,o,p,t,u int32
var v,q,e,w int32
var r int64
f=0
s=m.G0
c=s-16
m.G0=c
d=64
g=l0
h=l2
i=l3
j=f
k=f
l=f
for{if base.B2i32(d==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==d)==0{t= *_i32(a,uint32(h+b))
u= *_i32(a,uint32(i+b))
v=int32(*_u8(a,uint32(p)))
q=t-u*v
if q<0{e=0-int32(uint32(2048-q)>>12)
}else{e=int32(uint32(q+2048)>>12)
}
b=b+4
n=e*e+n
o=e+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+d
i=i+d
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
r=int64(*_i32(a,uint32(c)+12))
w= *_i32(a,uint32(l4))
m.G0=c+16
return w-base.I32_wrap_i64(int64(uint64(r*r)>>10))
}
func Fn28059(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,t,r,c,f,g,h,i,j,k,l,b,n,o,p,u int32
var v,w,q,d,x int32
var s int64
e=0
t=m.G0
r=16
c=t-r
m.G0=c
f=256
g=l0
h=l2
i=l3
j=e
k=e
l=e
for{if base.B2i32(r==j)==0{b=0
n=k
o=l
p=g
for{if base.B2i32(b==f)==0{u= *_i32(a,uint32(h+b))
v= *_i32(a,uint32(i+b))
w=int32(*_u8(a,uint32(p)))
q=u-v*w
if q<0{d=0-int32(uint32(2048-q)>>12)
}else{d=int32(uint32(q+2048)>>12)
}
b=b+4
n=d*d+n
o=d+o
p=p+1
continue
}
break
break
}
g=g+l1
h=h+f
i=i+f
j=j+1
k=n
l=o
continue
}
break
break
}
*_i32(a,uint32(l4))=k
*_i32(a,uint32(c+12))=l
s=int64(*_i32(a,uint32(c)+12))
x= *_i32(a,uint32(l4))
m.G0=c+16
return x-base.I32_wrap_i64(int64(uint64(s*s)>>10))
}
func Fn28061(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,d,c,e,h,b,i int32
var j,k,f int64
g=m.G0
d=16
c=g-d
m.G0=c
e=4
h=m.G0
b=h-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
j= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(j)
k= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
i= *_i32(a,uint32(l4))
m.G0=c+16
return i-base.I32_wrap_i64(int64(uint64(f*f)>>4))
}
func Fn28065(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var t,b,q,e,f,g,h,i,j,c,u,v,w,k,d int32
var r,l,n,o,p,x,s,y,z,A int64
t=m.G0
b=t-16
m.G0=b
r=0
q=1
e=l4<<2
f=l2
g=l3
h=l0<<(uint(q)%32)
l=r
i=0
n=r
for{if base.B2i32(l5==i)==0{j=h
c=0
o=l
p=n
for{if base.B2i32(c==e)==0{u= *_i32(a,uint32(c+f))
v= *_i32(a,uint32(c+g))
w=int32(*_u16(a,uint32(j)))
k=u-v*w
if k<0{d=0-int32(uint32(2048-k)>>12)
}else{d=int32(uint32(k+2048)>>12)
}
j=j+2
c=c+4
o=o+base.I64_extend_i32_u(d*d)
p=p+base.I64_extend_i32_s(d)
continue
}
break
break
}
f=f+e
g=g+e
h=h+l1<<(uint(q)%32)
l=o
i=i+1
n=p
continue
}
break
break
}
*_i64(a,uint32(b))=l
*_i64(a,uint32(b+8))=n
x= *_i64(a,uint32(b)+8)
s=2
y=int64(uint64(x+s)>>(uint(s)%64))
*_u32(a,uint32(l7))=uint32(y)
z= *_i64(a,uint32(b))
A=int64(uint64(z+8)>>4)
*_u32(a,uint32(l6))=uint32(A)
m.G0=b+16
return
}
func Fn28067(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var t,b,q,e,f,g,h,i,j,c,u,v,w,k,d int32
var r,l,n,o,p,x,s,y,z,A int64
t=m.G0
b=t-16
m.G0=b
r=0
q=1
e=l4<<2
f=l2
g=l3
h=l0<<(uint(q)%32)
l=r
i=0
n=r
for{if base.B2i32(l5==i)==0{j=h
c=0
o=l
p=n
for{if base.B2i32(c==e)==0{u= *_i32(a,uint32(c+f))
v= *_i32(a,uint32(c+g))
w=int32(*_u16(a,uint32(j)))
k=u-v*w
if k<0{d=0-int32(uint32(2048-k)>>12)
}else{d=int32(uint32(k+2048)>>12)
}
j=j+2
c=c+4
o=o+base.I64_extend_i32_u(d*d)
p=p+base.I64_extend_i32_s(d)
continue
}
break
break
}
f=f+e
g=g+e
h=h+l1<<(uint(q)%32)
l=o
i=i+1
n=p
continue
}
break
break
}
*_i64(a,uint32(b))=l
*_i64(a,uint32(b+8))=n
x= *_i64(a,uint32(b)+8)
s=8
y=int64(uint64(x+s)>>4)
*_u32(a,uint32(l7))=uint32(y)
z= *_i64(a,uint32(b))
A=int64(uint64(z+128)>>(uint(s)%64))
*_u32(a,uint32(l6))=uint32(A)
m.G0=b+16
return
}
func Fn28071(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,d,c,e,h,b,i int32
var j,k,f int64
g=m.G0
d=16
c=g-d
m.G0=c
e=8
h=m.G0
b=h-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,4,e,b,b+e)
a=m.M
j= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(j)
k= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
i= *_i32(a,uint32(l4))
m.G0=c+16
return i-base.I32_wrap_i64(int64(uint64(f*f)>>5))
}
func Fn28077(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,d,c,e,h,b,i int32
var j,k,f int64
g=m.G0
d=16
c=g-d
m.G0=c
e=8
h=m.G0
b=h-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,4,b,b+e)
a=m.M
j= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(j)
k= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
i= *_i32(a,uint32(l4))
m.G0=c+16
return i-base.I32_wrap_i64(int64(uint64(f*f)>>5))
}
func Fn28083(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,d,c,e,h,b,i int32
var j,k,f int64
g=m.G0
d=16
c=g-d
m.G0=c
e=8
h=m.G0
b=h-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+e)
a=m.M
j= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(j)
k= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
i= *_i32(a,uint32(l4))
m.G0=c+16
return i-base.I32_wrap_i64(int64(uint64(f*f)>>6))
}
func Fn28089(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,c,d,e,h,b,i int32
var j,k,f int64
g=m.G0
c=16
d=g-c
m.G0=d
e=8
h=m.G0
b=h-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,c,b,b+e)
a=m.M
j= *_i64(a,uint32(b)+8)
*_u32(a,uint32(d+12))=uint32(j)
k= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+c
f=int64(*_i32(a,uint32(d)+12))
i= *_i32(a,uint32(l4))
m.G0=d+16
return i-base.I32_wrap_i64(int64(uint64(f*f)>>7))
}
func Fn28095(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,c,d,e,h,b,i int32
var j,k,f int64
g=m.G0
c=16
d=g-c
m.G0=d
e=8
h=m.G0
b=h-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,e,b,b+e)
a=m.M
j= *_i64(a,uint32(b)+8)
*_u32(a,uint32(d+12))=uint32(j)
k= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+c
f=int64(*_i32(a,uint32(d)+12))
i= *_i32(a,uint32(l4))
m.G0=d+16
return i-base.I32_wrap_i64(int64(uint64(f*f)>>7))
}
func Fn28101(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,d,g,b,h int32
var i,j,e int64
f=m.G0
c=16
d=f-c
m.G0=d
g=m.G0
b=g-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,c,b,b+8)
a=m.M
i= *_i64(a,uint32(b)+8)
*_u32(a,uint32(d+12))=uint32(i)
j= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(j)
m.G0=b+c
e=int64(*_i32(a,uint32(d)+12))
h= *_i32(a,uint32(l4))
m.G0=d+16
return h-base.I32_wrap_i64(int64(uint64(e*e)>>8))
}
func Fn28107(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,d,g,b,h int32
var i,j,e int64
f=m.G0
c=16
d=f-c
m.G0=d
g=m.G0
b=g-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,32,b,b+8)
a=m.M
i= *_i64(a,uint32(b)+8)
*_u32(a,uint32(d+12))=uint32(i)
j= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(j)
m.G0=b+c
e=int64(*_i32(a,uint32(d)+12))
h= *_i32(a,uint32(l4))
m.G0=d+16
return h-base.I32_wrap_i64(int64(uint64(e*e)>>9))
}
func Fn28113(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,d,g,b,h int32
var i,j,e int64
f=m.G0
c=16
d=f-c
m.G0=d
g=m.G0
b=g-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,32,c,b,b+8)
a=m.M
i= *_i64(a,uint32(b)+8)
*_u32(a,uint32(d+12))=uint32(i)
j= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(j)
m.G0=b+c
e=int64(*_i32(a,uint32(d)+12))
h= *_i32(a,uint32(l4))
m.G0=d+16
return h-base.I32_wrap_i64(int64(uint64(e*e)>>9))
}
func Fn28119(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,d,c,e,h,b,i int32
var j,k,f int64
g=m.G0
d=16
c=g-d
m.G0=c
e=32
h=m.G0
b=h-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
j= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(j)
k= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
i= *_i32(a,uint32(l4))
m.G0=c+16
return i-base.I32_wrap_i64(int64(uint64(f*f)>>10))
}
func Fn28125(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,d,c,g,b,h int32
var i,j,e int64
f=m.G0
d=16
c=f-d
m.G0=c
g=m.G0
b=g-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,32,64,b,b+8)
a=m.M
i= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(i)
j= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(j)
m.G0=b+d
e=int64(*_i32(a,uint32(c)+12))
h= *_i32(a,uint32(l4))
m.G0=c+16
return h-base.I32_wrap_i64(int64(uint64(e*e)>>11))
}
func Fn28131(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,d,c,g,b,h int32
var i,j,e int64
f=m.G0
d=16
c=f-d
m.G0=c
g=m.G0
b=g-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,64,32,b,b+8)
a=m.M
i= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(i)
j= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(j)
m.G0=b+d
e=int64(*_i32(a,uint32(c)+12))
h= *_i32(a,uint32(l4))
m.G0=c+16
return h-base.I32_wrap_i64(int64(uint64(e*e)>>11))
}
func Fn28137(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,d,c,e,h,b,i int32
var j,k,f int64
g=m.G0
d=16
c=g-d
m.G0=c
e=64
h=m.G0
b=h-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
j= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(j)
k= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
i= *_i32(a,uint32(l4))
m.G0=c+16
return i-base.I32_wrap_i64(int64(uint64(f*f)>>12))
}
func Fn28143(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,d,c,g,b,h int32
var i,j,e int64
f=m.G0
d=16
c=f-d
m.G0=c
g=m.G0
b=g-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,64,128,b,b+8)
a=m.M
i= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(i)
j= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(j)
m.G0=b+d
e=int64(*_i32(a,uint32(c)+12))
h= *_i32(a,uint32(l4))
m.G0=c+16
return h-base.I32_wrap_i64(int64(uint64(e*e)>>13))
}
func Fn28149(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,d,c,g,b,h int32
var i,j,e int64
f=m.G0
d=16
c=f-d
m.G0=c
g=m.G0
b=g-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,128,64,b,b+8)
a=m.M
i= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(i)
j= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(j)
m.G0=b+d
e=int64(*_i32(a,uint32(c)+12))
h= *_i32(a,uint32(l4))
m.G0=c+16
return h-base.I32_wrap_i64(int64(uint64(e*e)>>13))
}
func Fn28155(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,d,c,e,h,b,i int32
var j,k,f int64
g=m.G0
d=16
c=g-d
m.G0=c
e=128
h=m.G0
b=h-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
j= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(j)
k= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
i= *_i32(a,uint32(l4))
m.G0=c+16
return i-base.I32_wrap_i64(int64(uint64(f*f)>>14))
}
func Fn28161(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,d,g,b,h int32
var i,j,e int64
f=m.G0
c=16
d=f-c
m.G0=d
g=m.G0
b=g-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,4,c,b,b+8)
a=m.M
i= *_i64(a,uint32(b)+8)
*_u32(a,uint32(d+12))=uint32(i)
j= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(j)
m.G0=b+c
e=int64(*_i32(a,uint32(d)+12))
h= *_i32(a,uint32(l4))
m.G0=d+16
return h-base.I32_wrap_i64(int64(uint64(e*e)>>6))
}
func Fn28167(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,d,g,b,h int32
var i,j,e int64
f=m.G0
c=16
d=f-c
m.G0=d
g=m.G0
b=g-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,4,b,b+8)
a=m.M
i= *_i64(a,uint32(b)+8)
*_u32(a,uint32(d+12))=uint32(i)
j= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(j)
m.G0=b+c
e=int64(*_i32(a,uint32(d)+12))
h= *_i32(a,uint32(l4))
m.G0=d+16
return h-base.I32_wrap_i64(int64(uint64(e*e)>>6))
}
func Fn28173(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,d,c,e,h,b,i int32
var j,k,f int64
g=m.G0
d=16
c=g-d
m.G0=c
e=8
h=m.G0
b=h-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,32,b,b+e)
a=m.M
j= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(j)
k= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
i= *_i32(a,uint32(l4))
m.G0=c+16
return i-base.I32_wrap_i64(int64(uint64(f*f)>>8))
}
func Fn28179(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,d,c,e,h,b,i int32
var j,k,f int64
g=m.G0
d=16
c=g-d
m.G0=c
e=8
h=m.G0
b=h-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,32,e,b,b+e)
a=m.M
j= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c+12))=uint32(j)
k= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(k)
m.G0=b+d
f=int64(*_i32(a,uint32(c)+12))
i= *_i32(a,uint32(l4))
m.G0=c+16
return i-base.I32_wrap_i64(int64(uint64(f*f)>>8))
}
func Fn28185(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,d,g,b,h int32
var i,j,e int64
f=m.G0
c=16
d=f-c
m.G0=d
g=m.G0
b=g-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,64,b,b+8)
a=m.M
i= *_i64(a,uint32(b)+8)
*_u32(a,uint32(d+12))=uint32(i)
j= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(j)
m.G0=b+c
e=int64(*_i32(a,uint32(d)+12))
h= *_i32(a,uint32(l4))
m.G0=d+16
return h-base.I32_wrap_i64(int64(uint64(e*e)>>10))
}
func Fn28191(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,c,d,g,b,h int32
var i,j,e int64
f=m.G0
c=16
d=f-c
m.G0=d
g=m.G0
b=g-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,64,c,b,b+8)
a=m.M
i= *_i64(a,uint32(b)+8)
*_u32(a,uint32(d+12))=uint32(i)
j= *_i64(a,uint32(b))
*_u32(a,uint32(l4))=uint32(j)
m.G0=b+c
e=int64(*_i32(a,uint32(d)+12))
h= *_i32(a,uint32(l4))
m.G0=d+16
return h-base.I32_wrap_i64(int64(uint64(e*e)>>10))
}
func Fn28205(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,n,j,d,e,f,g,h,b,o,p,k,l int32
i=1
a=0
for{if a!=16{n= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=0
d=l0
e=n
f=j
g=j
for{if base.B2i32(64==g)==0{h=f
b=0
for{if base.B2i32(128==b)==0{o=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=o-p
l=k>>31
h=h+(k^l-l)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28211(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,n,j,d,e,f,g,h,b,o,p,k,l int32
i=1
a=0
for{if a!=16{n= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=0
d=l0
e=n
f=j
g=j
for{if base.B2i32(32==g)==0{h=f
b=0
for{if base.B2i32(128==b)==0{o=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=o-p
l=k>>31
h=h+(k^l-l)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28217(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,o,j,k,d,e,f,g,h,b,p,q,l,n int32
i=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=64
k=0
d=l0
e=o
f=k
g=k
for{if base.B2i32(j==g)==0{h=f
b=0
for{if base.B2i32(j==b)==0{p=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
q=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
l=p-q
n=l>>31
h=h+(l^n-n)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28223(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,n,j,d,e,f,g,h,b,o,p,k,l int32
i=1
a=0
for{if a!=16{n= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=0
d=l0
e=n
f=j
g=j
for{if base.B2i32(32==g)==0{h=f
b=0
for{if base.B2i32(64==b)==0{o=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=o-p
l=k>>31
h=h+(k^l-l)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28229(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,n,j,d,e,f,g,h,b,o,p,k,l int32
i=1
a=0
for{if a!=16{n= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=0
d=l0
e=n
f=j
g=j
for{if base.B2i32(16==g)==0{h=f
b=0
for{if base.B2i32(64==b)==0{o=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=o-p
l=k>>31
h=h+(k^l-l)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28235(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,o,j,k,d,e,f,g,h,b,p,q,l,n int32
i=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=32
k=0
d=l0
e=o
f=k
g=k
for{if base.B2i32(j==g)==0{h=f
b=0
for{if base.B2i32(j==b)==0{p=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
q=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
l=p-q
n=l>>31
h=h+(l^n-n)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28241(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,n,j,d,e,f,g,h,b,o,p,k,l int32
i=1
a=0
for{if a!=16{n= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=0
d=l0
e=n
f=j
g=j
for{if base.B2i32(16==g)==0{h=f
b=0
for{if base.B2i32(32==b)==0{o=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=o-p
l=k>>31
h=h+(k^l-l)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28247(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,n,j,d,e,f,g,h,b,o,p,k,l int32
i=1
a=0
for{if a!=16{n= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=0
d=l0
e=n
f=j
g=j
for{if base.B2i32(8==g)==0{h=f
b=0
for{if base.B2i32(32==b)==0{o=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=o-p
l=k>>31
h=h+(k^l-l)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28253(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,o,j,k,d,e,f,g,h,b,p,q,l,n int32
i=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=16
k=0
d=l0
e=o
f=k
g=k
for{if base.B2i32(j==g)==0{h=f
b=0
for{if base.B2i32(j==b)==0{p=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
q=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
l=p-q
n=l>>31
h=h+(l^n-n)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28259(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,n,j,d,e,f,g,h,b,o,p,k,l int32
i=1
a=0
for{if a!=16{n= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=0
d=l0
e=n
f=j
g=j
for{if base.B2i32(8==g)==0{h=f
b=0
for{if base.B2i32(16==b)==0{o=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=o-p
l=k>>31
h=h+(k^l-l)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28269(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,o,j,k,d,e,f,g,h,b,p,q,l,n int32
i=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=8
k=0
d=l0
e=o
f=k
g=k
for{if base.B2i32(j==g)==0{h=f
b=0
for{if base.B2i32(j==b)==0{p=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
q=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
l=p-q
n=l>>31
h=h+(l^n-n)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28287(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,n,j,d,e,f,g,h,b,o,p,k,l int32
i=1
a=0
for{if a!=16{n= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=0
d=l0
e=n
f=j
g=j
for{if base.B2i32(8==g)==0{h=f
b=0
for{if base.B2i32(4==b)==0{o=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=o-p
l=k>>31
h=h+(k^l-l)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28294(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,n,j,d,e,f,g,h,b,o,p,k,l int32
i=1
a=0
for{if a!=16{n= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=0
d=l0
e=n
f=j
g=j
for{if base.B2i32(16==g)==0{h=f
b=0
for{if base.B2i32(8==b)==0{o=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=o-p
l=k>>31
h=h+(k^l-l)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28302(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,n,j,d,e,f,g,h,b,o,p,k,l int32
i=1
a=0
for{if a!=16{n= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=0
d=l0
e=n
f=j
g=j
for{if base.B2i32(32==g)==0{h=f
b=0
for{if base.B2i32(16==b)==0{o=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=o-p
l=k>>31
h=h+(k^l-l)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28307(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var i,a,n,j,d,e,f,g,h,b,o,p,k,l int32
i=1
a=0
for{if a!=16{n= *(*int32)(unsafe.Add(c,uint32(l2+a)))
j=0
d=l0
e=n
f=j
g=j
for{if base.B2i32(8==g)==0{h=f
b=0
for{if base.B2i32(64==b)==0{o=int32(*(*uint8)(unsafe.Add(c,uint32(d+b))))
p=int32(*(*uint8)(unsafe.Add(c,uint32(e+b))))
k=o-p
l=k>>31
h=h+(k^l-l)
b=b+1
continue
}
break
break
}
d=d+l1<<(uint(i)%32)
e=e+l3<<(uint(i)%32)
f=h
g=g+1
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a+l4)))=f<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28316(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var z,e,s,t,d,u,f,g,h,i,a,j,A,B,k,C int32
var v,l,w,n,o,p,q,r,b,D,E,x,y int32
z=m.G0
e=z-32768
m.G0=e
s=int32(uint32(e)>>1)
t=128
d=1
u=256
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==t)==0{a=0
j=t
for{if j!=0{A=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
B=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
C=int32(uint32(A+B+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(C)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+u
h=h+u
i=i+1
continue
}
break
break
}
v=0
l=1
w=256
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=v
q=v
for{if base.B2i32(128==q)==0{r=p
b=0
for{if base.B2i32(b==w)==0{D=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
E=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
x=D-E
y=x>>31
r=x^y-y+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+w
p=r
q=q+1
continue
}
break
break
}
m.G0=e+32768
return p
}
func Fn28319(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(64==h)==0{i=g
b=0
for{if base.B2i32(b==256)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28322(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,s,d,t,f,g,h,i,a,j,z,A,k,B,u int32
var l,v,n,o,p,q,r,b,C,D,w,x int32
y=m.G0
e=y-16384
m.G0=e
s=int32(uint32(e)>>1)
d=1
t=256
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==64)==0{a=0
j=128
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+t
h=h+t
i=i+1
continue
}
break
break
}
u=0
l=1
v=256
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=u
q=u
for{if base.B2i32(64==q)==0{r=p
b=0
for{if base.B2i32(b==v)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
w=C-D
x=w>>31
r=w^x-x+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+v
p=r
q=q+1
continue
}
break
break
}
m.G0=e+16384
return p
}
func Fn28325(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(32==h)==0{i=g
b=0
for{if base.B2i32(b==256)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28328(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var y,e,t,d,u,f,g,h,i,a,j,z,A,k,B,l int32
var v,n,o,p,q,r,s,b,C,D,w,x int32
y=m.G0
e=y-16384
m.G0=e
t=int32(uint32(e)>>1)
d=1
u=128
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=t<<(uint(d)%32)
i=0
for{if base.B2i32(i==128)==0{a=0
j=64
for{if j!=0{z=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
A=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
B=int32(uint32(z+A+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(B)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+u
h=h+u
i=i+1
continue
}
break
break
}
l=128
v=0
n=1
o=l0<<(uint(n)%32)
p=t<<(uint(n)%32)
q=v
r=v
for{if base.B2i32(l==r)==0{s=q
b=0
for{if base.B2i32(b==l)==0{C=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
D=int32(*(*uint16)(unsafe.Add(c,uint32(p+b))))
w=C-D
x=w>>31
s=w^x-x+s
b=b+2
continue
}
break
break
}
o=o+l1<<(uint(n)%32)
p=p+l
q=s
r=r+1
continue
}
break
break
}
m.G0=e+16384
return q
}
func Fn28331(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(64==h)==0{i=g
b=0
for{if base.B2i32(b==128)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28334(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var z,e,s,t,d,u,f,g,h,i,a,j,A,B,k,C int32
var v,l,w,n,o,p,q,r,b,D,E,x,y int32
z=m.G0
e=z+ -8192
m.G0=e
s=int32(uint32(e)>>1)
t=64
d=1
u=128
f=l2<<(uint(d)%32)
g=l4<<(uint(d)%32)
h=s<<(uint(d)%32)
i=0
for{if base.B2i32(i==t)==0{a=0
j=t
for{if j!=0{A=int32(*(*uint16)(unsafe.Add(c,uint32(a+g))))
B=int32(*(*uint16)(unsafe.Add(c,uint32(f+a))))
k=1
C=int32(uint32(A+B+k)>>(uint(k)%32))
*(*uint16)(unsafe.Add(c,uint32(a+h)))=uint16(C)
a=a+2
j=j-k
continue
}
break
break
}
f=f+l3<<(uint(d)%32)
g=g+u
h=h+u
i=i+1
continue
}
break
break
}
v=0
l=1
w=128
n=l0<<(uint(l)%32)
o=s<<(uint(l)%32)
p=v
q=v
for{if base.B2i32(64==q)==0{r=p
b=0
for{if base.B2i32(b==w)==0{D=int32(*(*uint16)(unsafe.Add(c,uint32(n+b))))
E=int32(*(*uint16)(unsafe.Add(c,uint32(o+b))))
x=D-E
y=x>>31
r=x^y-y+r
b=b+2
continue
}
break
break
}
n=n+l1<<(uint(l)%32)
o=o+w
p=r
q=q+1
continue
}
break
break
}
m.G0=e- -8192
return p
}
func Fn28337(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(32==h)==0{i=g
b=0
for{if base.B2i32(b==128)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28343(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(16==h)==0{i=g
b=0
for{if base.B2i32(b==128)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28349(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(32==h)==0{i=g
b=0
for{if base.B2i32(b==64)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28355(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(16==h)==0{i=g
b=0
for{if base.B2i32(b==64)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28361(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(8==h)==0{i=g
b=0
for{if base.B2i32(b==64)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(16==h)==0{i=g
b=0
for{if base.B2i32(b==32)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28373(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(8==h)==0{i=g
b=0
for{if base.B2i32(b==32)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28383(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(8==h)==0{i=g
b=0
for{if base.B2i32(b==16)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28401(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,p,k,l,c,e,f,g,h,i,b,q,r,n,o int32
j=1
a=0
for{if a!=16{p= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=8
l=0
c=1
e=l0<<(uint(c)%32)
f=p<<(uint(c)%32)
g=l
h=l
for{if base.B2i32(k==h)==0{i=g
b=0
for{if base.B2i32(b==k)==0{q=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
r=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
n=q-r
o=n>>31
i=n^o-o+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28408(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,p,k,l,c,e,f,g,h,i,b,q,r,n,o int32
j=1
a=0
for{if a!=16{p= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=16
l=0
c=1
e=l0<<(uint(c)%32)
f=p<<(uint(c)%32)
g=l
h=l
for{if base.B2i32(k==h)==0{i=g
b=0
for{if base.B2i32(b==k)==0{q=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
r=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
n=q-r
o=n>>31
i=n^o-o+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28416(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,p,k,l,c,e,f,g,h,i,b,q,r,n,o int32
j=1
a=0
for{if a!=16{p= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=32
l=0
c=1
e=l0<<(uint(c)%32)
f=p<<(uint(c)%32)
g=l
h=l
for{if base.B2i32(k==h)==0{i=g
b=0
for{if base.B2i32(b==k)==0{q=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
r=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
n=q-r
o=n>>31
i=n^o-o+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28421(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var j,a,o,k,c,e,f,g,h,i,b,p,q,l,n int32
j=1
a=0
for{if a!=16{o= *(*int32)(unsafe.Add(d,uint32(l2+a)))
k=0
c=1
e=l0<<(uint(c)%32)
f=o<<(uint(c)%32)
g=k
h=k
for{if base.B2i32(8==h)==0{i=g
b=0
for{if base.B2i32(b==128)==0{p=int32(*(*uint16)(unsafe.Add(d,uint32(e+b))))
q=int32(*(*uint16)(unsafe.Add(d,uint32(f+b))))
l=p-q
n=l>>31
i=l^n-n+i
b=b+2
continue
}
break
break
}
e=e+l1<<(uint(j)%32)<<(uint(c)%32)
f=f+l3<<(uint(j)%32)<<(uint(c)%32)
g=i
h=h+1
continue
}
break
break
}
*(*int32)(unsafe.Add(d,uint32(a+l4)))=g<<1
a=a+4
continue
}
break
break
}
return
}
func Fn28550(m*base.Module,l0 int32){b:=m.M
var c,a,d,g,e,f,h,i int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+12))
a=c<<3
d=a*c
if d!=0{g= *(*int32)(unsafe.Add(b,uint32(l0)))
base.MemoryFill(m,g,int32(0),d)
}else{}
e=0
f=base.B2i32(a==e)
if f==e{h= *(*int32)(unsafe.Add(b,uint32(l0)+8))
base.MemoryFill(m,h,int32(0),a)
}else{}
if f==0{i= *(*int32)(unsafe.Add(b,uint32(l0)+4))
base.MemoryFill(m,i,int32(0),a)
}else{}
return
}
func Fn28604(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,c,f,g,h,i,j,k,b int32
d= *_i32(a,uint32(l0)+88)
if d!=0{e= *_i32(a,uint32(l0)+92)
return e
}
c=0
f=int32(*_u8(a,uint32(l1)+5))
if f!=1{b=c
}else{g=int32(*_u8(a,uint32(l1)+4))
if g!=0{b=c
}else{h=int32(*_u8(a,uint32(l1)+3))
if h!=0{b=c
}else{i=int32(*_u8(a,uint32(l1)+2))
if i!=0{b=c
}else{j=int32(*_u8(a,uint32(l1)+1))
if j!=0{b=c
}else{k=int32(*_u8(a,uint32(l1)))
b=k^1
}
}
}
}
}
return b
}
func Fn28610(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,g,h,a int32
c=1
d=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[151]))))
if d&253==0{a=c
}else{e=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[152]))))
if e!=0{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[153]))))
if f!=0{a=c
}else{g=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[154]))))
if g!=1{a=0
}else{h= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[155])))
a=base.B2i32(h==0)
}
}
}
}
return a
}
func Fn29084(m*base.Module,l0 int32)int32{a:=m.M
var b,f,g,e,h,i,d,j,k,l,n,o,c int32
b=0
f=Fn27568(m,l0)
a=m.M
if f==b{d=b
}else{g= *_i32(a,uint32(l0)+uint32(_consts[156]))
if g!=0{d=b
}else{e=1
h=int32(*_u8(a,uint32(l0)+uint32(_consts[145])))
if h==e{d=e
}else{i= *_i32(a,uint32(l0)+uint32(_consts[157]))
d=base.B2i32(1<i)
}
}
}
if d==0{c=b
}else{j= *_i32(a,uint32(l0)+uint32(_consts[158]))
if j!=1{c=b
}else{k= *_i32(a,uint32(l0)+uint32(_consts[159]))
if k<=0{c=b
}else{l= *_i32(a,uint32(l0)+uint32(_consts[160]))
if l!=0{c=b
}else{n=int32(*_u8(a,uint32(l0)+uint32(_consts[151])))
if n&253==0{c=b
}else{o= *_i32(a,uint32(l0)+uint32(_consts[161]))
c=base.B2i32(o==0)
}
}
}
}
}
return c
}
func Fn29104(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
if l0<=32{e=l0+25379968
}else{b=16
c=int32(uint32(l0-1)>>5)
if uint32(b)<=uint32(c){d=b
}else{d=c
}
e=d+25380016
}
f=int32(*_i8(a,uint32(e)))
g=int32(*_i16(a,uint32(f<<1)+uint32(_consts[162])))
*_i32(a,uint32(l1))=l0-g
return f
}
func Fn29115(m*base.Module,l0 int32,l1 int32,l2 int32)int32{f:=m.M
var b,c,d,e,a int32
b=int32(1)<<(uint(l0)%32)
if b&399376!=0{a=0
}else{if b&99848!=0{a=l1
}else{if l1!=0{c=1
}else{c=2
}
if l2!=0{a=c
}else{d=1
e=int32(*(*uint8)(unsafe.Add(f,uint32(int32(base.Ui32(int32(394756))>>(uint(l0)%32))&d|l1<<(uint(d)%32))+uint32(_consts[163]))))
a=e
}
}
}
return a&255
}
func Fn29143(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,f,c,g,d int32
b= *_i32(a,uint32(l0)+uint32(_consts[164]))
e= *_i32(a,uint32(l0)+4)
if b<e{*_i32(a,uint32(l1))=b
f= *_i32(a,uint32(l0)+uint32(_consts[165]))
c=1
*_i32(a,uint32(l0)+uint32(_consts[165]))=f+c
g= *_i32(a,uint32(l0)+uint32(_consts[164]))
*_i32(a,uint32(l0)+uint32(_consts[164]))=g+l2
d=c
}else{d=0
}
return d
}
func Fn29181(m*base.Module,l0 int32)int32{a:=m.M
var c,b,e,f,g,h,d int32
c= *_i32(a,uint32(l0)+uint32(_consts[166]))
if 2<=c{b=1
*_i32(a,uint32(l0)+uint32(_consts[166]))=c-b
e= *_i32(a,uint32(l0)+uint32(_consts[167]))
*_i32(a,uint32(l0)+uint32(_consts[167]))=e+b
f= *_i32(a,uint32(l0)+uint32(_consts[168]))
g= *_i32(a,uint32(l0)+uint32(_consts[169]))
h=base.I32_rem_s(f+b,g)
*_i32(a,uint32(l0)+uint32(_consts[168]))=h
d=0
}else{d=1
}
return d
}
func Fn29220(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b,c,d int32
a=8
b=65280
c=16
d=16711680
return l3&255|(l2<<(uint(a)%32)&b|(l1<<(uint(c)%32)&d|l0<<24))^(l2&b|(l1<<(uint(a)%32)&d|l0<<(uint(c)%32)&-16777216)|int32(uint32(l3)>>(uint(a)%32)))
}
func Fn29241(m*base.Module,l0 int32,l1 int32,l2 int32)float64{e:=m.M
var a,b,f float64
var g,c,d int32
if l2==1{a=float64(2)
}else{a=float64(3)
}
if l2!=0{b=a
}else{b=float64(1)
}
g=int32(*(*uint8)(unsafe.Add(e,uint32(l0))))
if uint32(g)<8{c=48
}else{c=56
}
if l1!=0{d=c
}else{d=48
}
f= *(*float64)(unsafe.Add(e,uint32(l0+d)))
return base.F64_mul(b,base.F64_mul(f,float64(1e+06)))
}
func Fn29247(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var c,d,e,b float64
var f,g int32
c=float64(-1)
f=int32(*_u8(a,uint32(l0)+1))
if f==1{b=c
}else{d= *_f64(a,uint32(l0)+48)
if base.F64_lt(d,float64(0))!=0{b=c
}else{g= *_i32(a,uint32(l0)+12)
e= *_f64(a,uint32(l0)+32)
b=base.F64_add(base.F64_mul(base.F64_convert_i32_s(g*l1),e),d)
}
}
return b
}
func Fn29358(m*base.Module,l0 int32)int32{var a int32
switch l0{case 0:a=l0
goto a
case 1,2,4,5,7,8:goto b
case 3:goto c
case 6:goto d
case 9:goto e
default:}
switch l0-12{case 0:goto f
default:case 3:goto g
}
b:a=6
a:return a
g:return 5
f:return 4
e:return 3
d:return 2
c:return 1
}
func Fn29369(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var l,f,g,n,h,o,b,c,i,p,q,j,r,d,e,k int32
l= *_i32(a,uint32(l4)+uint32(_consts[146]))
f=2
g=l0<<(uint(f)%32)
n=int32(*_u8(a,uint32(g)+uint32(_consts[170])))
if l3!=0{h=l1<<(uint(f)%32)
}else{h=n
}
o=h&255
b=l
c=l1
for{if c!=0{*_u8(a,uint32(b))=uint8(o)
i=1
b=b+i
c=c-i
continue
}
break
break
}
p= *_i32(a,uint32(l4)+uint32(_consts[148]))
q=int32(*_u8(a,uint32(g)+uint32(_consts[171])))
if l3!=0{j=l2<<2
}else{j=q
}
r=j&255
d=p
e=l2
for{if e!=0{*_u8(a,uint32(d))=uint8(r)
k=1
d=d+k
e=e-k
continue
}
break
break
}
return
}
func Fn29474(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d,e,h,g,i,f int32
c=l0
a=l1
d=l2
e=l3
for{if c!=0{h= *(*int32)(unsafe.Add(b,uint32(a)))
g=base.I32_div_s(h,int32(65536))
*(*int32)(unsafe.Add(b,uint32(d)))=g
i= *(*int32)(unsafe.Add(b,uint32(a)))
*(*int32)(unsafe.Add(b,uint32(e)))=i-g<<16
f=4
c=c-1
a=a+f
d=d+f
e=e+f
continue
}
break
break
}
return
}
func Fn29526(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0)+uint32(_consts[172]))
d= *_i32(a,uint32(c)+72)
switch d-8{case 0:b=28235152
goto a
default:case 2:goto b
case 4:goto c
}
d:return
a:e= *_i32(a,uint32(b+l2<<2))
*_i32(a,uint32(l1))=e
goto d
c:b=28237200
goto a
b:b=28236176
goto a
}
func Fn29551(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
c=int32(*_u8(a,uint32(l1)+75))
if c!=2{return 512
}
b=int32(*_u8(a,uint32(l1)))
d= *_i32(a,uint32(b<<4)+uint32(_consts[173]))
if d<=0{return 0
}
e=int32(*_i8(a,uint32(l1)+72))
f= *_i32(a,uint32(l0+b<<6+e<<2)+uint32(_consts[174]))
return f+512
}
func Fn29559(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,c,g,h,i,d int32
b=l0+31608
e= *_i32(a,uint32(l2))
f=int32(*_u8(a,uint32(l1)))
c= *_i32(a,uint32(b+e*12+f<<2))
if l3!=0{g= *_i32(a,uint32(l2)+4)
h=int32(*_u8(a,uint32(l1)+2))
i= *_i32(a,uint32(b+g*12+h<<2))
d=i+c
}else{d=c
}
return d
}
func Fn29568(m*base.Module,l0 int32){d:=m.M
var a,b,c int32
a=0
for{if a!=2464{b=l0+a
c=0
*(*int32)(unsafe.Add(d,uint32(b)+uint32(_consts[175])))=c
*(*int32)(unsafe.Add(d,uint32(b)+uint32(_consts[176])))=c
base.MemoryFill(m,b+21368,c,int32(40))
a=a+112
continue
}
break
break
}
return
}
func Fn29570(m*base.Module,l0 int32,l1 int32,l2 int32)int64{i:=m.M
var e,f,a,b,c,j,k,g,h int32
var d int64
e=0
if e<l2{f=l2
}else{f=e
}
a=l0
b=l1
c=f
d=0
for{if c!=0{j=int32(*(*int16)(unsafe.Add(i,uint32(a))))
k=int32(*(*int16)(unsafe.Add(i,uint32(b))))
g=j-k
h=2
a=a+h
b=b+h
c=c-1
d=d+base.I64_extend_i32_u(g*g)
continue
}
break
break
}
return d
}
func Fn29605(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,b,o,p,e,g,q,h,i,j,k,l,n,r int32
c=int32(*_i8(a,uint32(l1)))
d=int32(*_i8(a,uint32(l1)+1))
if d<=0{e=c
goto a
}
f=5
if base.B2i32(c<f)&base.B2i32(uint32(f)<=uint32(d))!=0{goto b
}
b=0
c:if b==9{goto b
}
o=int32(*_u8(a,uint32(b)+uint32(_consts[177])))
if o==c&255{goto d
}
e:b=b+1
goto c
f:g=l0+base.I32_extend8_s(e)<<1
q=int32(*_i8(a,uint32(l1)+1))
if 0<q{goto g
}
n=g
h:r=int32(*_i16(a,uint32(n)))
return r
a:goto f
b:e=d<<2+c-13
goto a
i:e=b+20
goto a
d:p=int32(*_u8(a,uint32(b)+uint32(_consts[178])))
if p==d&255{goto i
}
goto e
g:h=int32(*_u16(a,uint32(g)))
i=7
j=4
k=h&i
if uint32(j)<=uint32(k){goto j
}
l=k
k:n=int32(uint32(h)>>5)&i*10+l<<1+25567824
goto h
j:l=j
goto k
}
func Fn29631(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,b,o,p,e,g,q,h,i,j,k,l,n,r int32
c=int32(*_i8(a,uint32(l1)))
d=int32(*_i8(a,uint32(l1)+1))
if d<=0{e=c
goto a
}
f=5
if base.B2i32(c<f)&base.B2i32(uint32(f)<=uint32(d))!=0{goto b
}
b=0
c:if b==9{goto b
}
o=int32(*_u8(a,uint32(b)+uint32(_consts[179])))
if o==c&255{goto d
}
e:b=b+1
goto c
f:g=l0+base.I32_extend8_s(e)<<1
q=int32(*_i8(a,uint32(l1)+1))
if 0<q{goto g
}
n=g
h:r=int32(*_i16(a,uint32(n)))
return r
a:goto f
b:e=d<<2+c-13
goto a
i:e=b+20
goto a
d:p=int32(*_u8(a,uint32(b)+uint32(_consts[180])))
if p==d&255{goto i
}
goto e
g:h=int32(*_u16(a,uint32(g)))
i=7
j=4
k=h&i
if uint32(j)<=uint32(k){goto j
}
l=k
k:n=int32(uint32(h)>>5)&i*10+l<<1+25571840
goto h
j:l=j
goto k
}
func Fn29632(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,e,a,c int32
if 7<uint32((l1-1)&255){a=0
}else{b= *(*int32)(unsafe.Add(d,uint32(l0+l1<<2+216)))
if b== -1{a=0
}else{e= *(*int32)(unsafe.Add(d,uint32(l0+b<<2+396)))
a=e
}
}
if a!=0{c=a+1228
}else{c=0
}
return c
}
func Fn29689(m*base.Module,l0 int32)int32{a:=m.M
var g,c,h,i,d,j,k,e,l int32
var b,f float64
g= *_i32(a,uint32(l0)+uint32(_consts[158]))
if g==3{goto b
}
c= *_i32(a,uint32(l0))
h=int32(*_u8(a,uint32(l0)+uint32(_consts[181])))
i=int32(*_u8(a,uint32(c+h)+uint32(_consts[182])))
d=c+i<<2+45132
c:j= *_i32(a,uint32(d))
k= *_i32(a,uint32(l0)+uint32(_consts[172]))
e= *_i32(a,uint32(k)+72)
switch e-8{case 0:b=float64(0.25)
goto a
default:f=float64(-1)
case 2:goto d
case 4:goto e
}
f:return base.I32_trunc_sat_f64_s(f)
b:d=l0+259968
goto c
a:l=Fn27029(m,j,0,e)
a=m.M
f=base.F64_mul(b,base.F64_convert_i32_s(l))
goto f
e:b=float64(0.015625)
goto a
d:b=float64(0.0625)
goto a
}
func Fn29734(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{f:=m.M
var a,g,h,c,d,e,i,b int32
_=h
a=2
if l4==a{b=a
goto a
}
g= *(*int32)(unsafe.Add(f,uint32(l3)+856))
if g!=0{goto b
}
c:h=base.B2i32(l0==l1)
if l0==l1{goto d
}
c=844
e:if l0==l1{goto f
}
d=852
g:if l2!=0{goto h
}
e=d
i:i= *(*int32)(unsafe.Add(f,uint32(l3+e)))
b=i
a:return b
b:if 16<uint32(l0){b=a
goto a
}
if 16<uint32(l1){b=a
goto a
}
goto c
d:c=840
goto e
f:d=848
goto g
h:e=c
goto i
}
func Fn29738(m*base.Module,l0 int32,l1 int32,l2 int32)int32{f:=m.M
var b,c,d,e,a int32
b=int32(1)<<(uint(l0)%32)
if b&399376!=0{a=0
}else{if b&99848!=0{a=l1
}else{if l1!=0{c=1
}else{c=2
}
if l2!=0{a=c
}else{d=1
e=int32(*(*uint8)(unsafe.Add(f,uint32(int32(base.Ui32(int32(394756))>>(uint(l0)%32))&d|l1<<(uint(d)%32))+uint32(_consts[183]))))
a=e
}
}
}
return a&255
}
func Fn29876(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[e].(func(*base.Module,int32,int32,int32))(m,l0,l1,1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[184]))
m.T0[g].(func(*base.Module,int32,int32,int32))(m,l0- -64,l1+128,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn29879(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var E,r,U,s,V,aP,h,t,e,b,W,X,u,Y,v,Z int32
var aQ,F,k,l,aR,aS,aa,aT,aU,ab,aV,ac,aW,aX,ad,G int32
var aY,ae,H,aZ,a0,a1,a2,I,a3,af,ag,ah,a4,a5,a6,a7 int32
var ai,aj,ak,w,J,al,a8,i,x,f,c,am,an,y,ao,z int32
var ap,a9,K,n,o,ba,bb,aq,bc,bd,ar,be,as,bf,bg,at int32
var L,bh,au,N,bi,bj,bk,bl,O,bm,av,aw,ax,bn,bo,bp int32
var bq,ay,az,A,P,aA,br,j,B,g,d,aB,aC,C,aD,D int32
var aE,bs,Q,p,q,bt,bu,aF,bv,bw,aG,bx,aH,by,bz,aI int32
var R,bA,aJ,S,bB,bC,bD,bE,T,bF,aK,aL,aM,bG,bH,bI int32
var bJ,aN,aO int32
E=0
r=l1<<2
U=l0+r
s=1
V=l1<<(uint(s)%32)
aP= *(*int32)(unsafe.Add(a,_consts[185]))
h= *(*int32)(unsafe.Add(a,_consts[186]))
t= *(*int32)(unsafe.Add(a,_consts[187]))
e= *(*int32)(unsafe.Add(a,_consts[188]))
b=U
W=17
for{X=b+(E-V)
u=int32(*_u8(a,uint32(X)))
Y=b+l1
v=int32(*_u8(a,uint32(Y)))
Z=u-v
aQ=int32(*_u8(a,uint32(e+Z)))
F=b+(E-l1)
k=int32(*_u8(a,uint32(F)))
l=int32(*_u8(a,uint32(b)))
aR=int32(*_u8(a,uint32(e+(k-l))))
if l2<<(uint(s)%32)|s<aQ+aR<<2{}else{aS=int32(*_u8(a,uint32(b+(E-r))))
aa=int32(*_u8(a,uint32(b+l1*-3)))
aT=int32(*_u8(a,uint32(e+(aS-aa))))
if l3<aT{}else{aU=int32(*_u8(a,uint32(e+(aa-u))))
if uint32(l3)<uint32(aU){}else{ab=int32(*_u8(a,uint32(e+(u-k))))
if uint32(l3)<uint32(ab){}else{aV=int32(*_u8(a,uint32(b+l1*3)))
ac=int32(*_u8(a,uint32(b+V)))
aW=int32(*_u8(a,uint32(e+(aV-ac))))
if uint32(l3)<uint32(aW){}else{aX=int32(*_u8(a,uint32(e+(ac-v))))
if uint32(l3)<uint32(aX){}else{ad=int32(*_u8(a,uint32(e+(v-l))))
if uint32(l3)<uint32(ad){}else{G=(l-k)*3
if base.B2i32(ab<=l4)&base.B2i32(uint32(ad)<=uint32(l4))==0{aY=int32(*_i8(a,uint32(Z+aP)))
ae=G+aY
H=3
aZ=int32(*_i8(a,uint32(t+(ae+4)>>(uint(H)%32))))
a0=int32(*_i8(a,uint32(t+(ae+H)>>(uint(H)%32))))
a1=int32(*_u8(a,uint32(a0+(h+k))))
*_u8(a,uint32(F))=uint8(a1)
a2=int32(*_u8(a,uint32(h+(l-aZ))))
*_u8(a,uint32(b))=uint8(a2)
}else{I=3
a3=int32(*_i8(a,uint32(t+(G+I)>>(uint(I)%32))))
af=int32(*_i8(a,uint32(t+(G+4)>>(uint(I)%32))))
ag=1
ah=(af+ag)>>(uint(ag)%32)
a4=int32(*_u8(a,uint32(h+ah+u)))
*_u8(a,uint32(X))=uint8(a4)
a5=int32(*_u8(a,uint32(a3+(h+k))))
*_u8(a,uint32(F))=uint8(a5)
a6=int32(*_u8(a,uint32(h+(l-af))))
*_u8(a,uint32(b))=uint8(a6)
a7=int32(*_u8(a,uint32(h+(v-ah))))
*_u8(a,uint32(Y))=uint8(a7)
}
}
}
}
}
}
}
}
ai=1
aj=W-ai
if uint32(ai)<uint32(aj){b=b+s
W=aj
continue
}
break
break
}
ak=U+r
w=1
J=0
al=l1<<(uint(w)%32)
a8= *(*int32)(unsafe.Add(a,_consts[185]))
i= *(*int32)(unsafe.Add(a,_consts[186]))
x= *(*int32)(unsafe.Add(a,_consts[187]))
f= *(*int32)(unsafe.Add(a,_consts[188]))
c=ak
am=17
for{an=c+(J-al)
y=int32(*_u8(a,uint32(an)))
ao=c+l1
z=int32(*_u8(a,uint32(ao)))
ap=y-z
a9=int32(*_u8(a,uint32(f+ap)))
K=c+(J-l1)
n=int32(*_u8(a,uint32(K)))
o=int32(*_u8(a,uint32(c)))
ba=int32(*_u8(a,uint32(f+(n-o))))
if l2<<(uint(w)%32)|w<a9+ba<<2{}else{bb=int32(*_u8(a,uint32(c+(J-l1<<2))))
aq=int32(*_u8(a,uint32(c+l1*-3)))
bc=int32(*_u8(a,uint32(f+(bb-aq))))
if l3<bc{}else{bd=int32(*_u8(a,uint32(f+(aq-y))))
if uint32(l3)<uint32(bd){}else{ar=int32(*_u8(a,uint32(f+(y-n))))
if uint32(l3)<uint32(ar){}else{be=int32(*_u8(a,uint32(c+l1*3)))
as=int32(*_u8(a,uint32(c+al)))
bf=int32(*_u8(a,uint32(f+(be-as))))
if uint32(l3)<uint32(bf){}else{bg=int32(*_u8(a,uint32(f+(as-z))))
if uint32(l3)<uint32(bg){}else{at=int32(*_u8(a,uint32(f+(z-o))))
if uint32(l3)<uint32(at){}else{L=(o-n)*3
if base.B2i32(ar<=l4)&base.B2i32(uint32(at)<=uint32(l4))==0{bh=int32(*_i8(a,uint32(ap+a8)))
au=L+bh
N=3
bi=int32(*_i8(a,uint32(x+(au+4)>>(uint(N)%32))))
bj=int32(*_i8(a,uint32(x+(au+N)>>(uint(N)%32))))
bk=int32(*_u8(a,uint32(bj+(i+n))))
*_u8(a,uint32(K))=uint8(bk)
bl=int32(*_u8(a,uint32(i+(o-bi))))
*_u8(a,uint32(c))=uint8(bl)
}else{O=3
bm=int32(*_i8(a,uint32(x+(L+O)>>(uint(O)%32))))
av=int32(*_i8(a,uint32(x+(L+4)>>(uint(O)%32))))
aw=1
ax=(av+aw)>>(uint(aw)%32)
bn=int32(*_u8(a,uint32(i+ax+y)))
*_u8(a,uint32(an))=uint8(bn)
bo=int32(*_u8(a,uint32(bm+(i+n))))
*_u8(a,uint32(K))=uint8(bo)
bp=int32(*_u8(a,uint32(i+(o-av))))
*_u8(a,uint32(c))=uint8(bp)
bq=int32(*_u8(a,uint32(i+(z-ax))))
*_u8(a,uint32(ao))=uint8(bq)
}
}
}
}
}
}
}
}
ay=1
az=am-ay
if uint32(ay)<uint32(az){c=c+w
am=az
continue
}
break
break
}
A=1
P=0
aA=l1<<(uint(A)%32)
br= *(*int32)(unsafe.Add(a,_consts[185]))
j= *(*int32)(unsafe.Add(a,_consts[186]))
B= *(*int32)(unsafe.Add(a,_consts[187]))
g= *(*int32)(unsafe.Add(a,_consts[188]))
d=ak+r
aB=17
for{aC=d+(P-aA)
C=int32(*_u8(a,uint32(aC)))
aD=d+l1
D=int32(*_u8(a,uint32(aD)))
aE=C-D
bs=int32(*_u8(a,uint32(g+aE)))
Q=d+(P-l1)
p=int32(*_u8(a,uint32(Q)))
q=int32(*_u8(a,uint32(d)))
bt=int32(*_u8(a,uint32(g+(p-q))))
if l2<<(uint(A)%32)|A<bs+bt<<2{}else{bu=int32(*_u8(a,uint32(d+(P-l1<<2))))
aF=int32(*_u8(a,uint32(d+l1*-3)))
bv=int32(*_u8(a,uint32(g+(bu-aF))))
if l3<bv{}else{bw=int32(*_u8(a,uint32(g+(aF-C))))
if uint32(l3)<uint32(bw){}else{aG=int32(*_u8(a,uint32(g+(C-p))))
if uint32(l3)<uint32(aG){}else{bx=int32(*_u8(a,uint32(d+l1*3)))
aH=int32(*_u8(a,uint32(d+aA)))
by=int32(*_u8(a,uint32(g+(bx-aH))))
if uint32(l3)<uint32(by){}else{bz=int32(*_u8(a,uint32(g+(aH-D))))
if uint32(l3)<uint32(bz){}else{aI=int32(*_u8(a,uint32(g+(D-q))))
if uint32(l3)<uint32(aI){}else{R=(q-p)*3
if base.B2i32(aG<=l4)&base.B2i32(uint32(aI)<=uint32(l4))==0{bA=int32(*_i8(a,uint32(aE+br)))
aJ=R+bA
S=3
bB=int32(*_i8(a,uint32(B+(aJ+4)>>(uint(S)%32))))
bC=int32(*_i8(a,uint32(B+(aJ+S)>>(uint(S)%32))))
bD=int32(*_u8(a,uint32(bC+(j+p))))
*_u8(a,uint32(Q))=uint8(bD)
bE=int32(*_u8(a,uint32(j+(q-bB))))
*_u8(a,uint32(d))=uint8(bE)
}else{T=3
bF=int32(*_i8(a,uint32(B+(R+T)>>(uint(T)%32))))
aK=int32(*_i8(a,uint32(B+(R+4)>>(uint(T)%32))))
aL=1
aM=(aK+aL)>>(uint(aL)%32)
bG=int32(*_u8(a,uint32(j+aM+C)))
*_u8(a,uint32(aC))=uint8(bG)
bH=int32(*_u8(a,uint32(bF+(j+p))))
*_u8(a,uint32(Q))=uint8(bH)
bI=int32(*_u8(a,uint32(j+(q-aK))))
*_u8(a,uint32(d))=uint8(bI)
bJ=int32(*_u8(a,uint32(j+(D-aM))))
*_u8(a,uint32(aD))=uint8(bJ)
}
}
}
}
}
}
}
}
aN=1
aO=aB-aN
if uint32(aN)<uint32(aO){d=d+A
aB=aO
continue
}
break
break
}
return
}
func Fn29909(m*base.Module,l0 int32){a:=m.M
var b int64
b= *_i64(a,uint32(l0-32))
*_i64(a,uint32(l0)+224)=b
*_i64(a,uint32(l0)+192)=b
*_i64(a,uint32(l0)+160)=b
*_i64(a,uint32(l0)+128)=b
*_i64(a,uint32(l0)+96)=b
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0))=b
return
}
func Fn30030(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,b,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *(*int32)(unsafe.Add(a,_consts[189]))
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=32
i= *(*int32)(unsafe.Add(a,_consts[189]))
j=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,l0+b,l1+b,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return g|j<<1
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn30033(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,b,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *(*int32)(unsafe.Add(a,_consts[190]))
m.T0[f].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=4
h= *(*int32)(unsafe.Add(a,_consts[190]))
m.T0[h].(func(*base.Module,int32,int32,int32))(m,l0+b,l1+b,l2+32)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn30043(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l3)+12)=l1
*_i32(a,uint32(l3))=l0
*_i32(a,uint32(l3)+24)=l2+l1*192+21756
*_i32(a,uint32(l3)+20)=l2+l1*1056+4476
*_i32(a,uint32(l3)+16)=l2+l1*264+3420
return
}
func Fn30145(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,f,d,g,h,e,i,a int32
c=1
if l2==0{a=c
goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l2)))
if l1==f{a=c
goto a
}
*(*int32)(unsafe.Add(b,uint32(l2)))=l1
d= *(*int32)(unsafe.Add(b,uint32(l0)+96))
if d==0{a=c
goto a
}
g=m.T0[d].(func(*base.Module,int32,int32)int32)(m,l1,l0)
b=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=0{a=c
goto a
}
e=0
i= *(*int32)(unsafe.Add(b,uint32(l0)+92))
if i!=0{a=e
goto a
}
*(*int32)(unsafe.Add(b,uint32(l0)+92))=10
a=e
a:return a
b:return 0
}
func Fn30183(m*base.Module,l0 int32,l1 float32){c:=m.M
var a,b int32
base.MemoryCopy(m,l0+8,int32(25651312),int32(220))
*(*int64)(unsafe.Add(c,uint32(l0)))=133143986176
if base.F32_gt(l1,float32(1))!=0{a=256
}else{a=base.I32_trunc_sat_f32_u(base.F32_mul(l1,float32(256)))
}
if base.F32_lt(l1,float32(0))!=0{b=0
}else{b=a
}
*(*int32)(unsafe.Add(c,uint32(l0)+228))=b
return
}
func Fn30192(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
c:k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l0)+16)
h=m.T0[b].(func(*base.Module,int32,int32)int32)(m,f,g)
a=m.M
i=m.ExcPending
if i==0{j= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=j|base.B2i32(h==0)
goto c
}
return
}
func Fn30347(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+332)
*_i32(a,uint32(e)+12)=0
f= *_i32(a,uint32(l0)+348)
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+348)
j= *_i32(a,uint32(i)+8)
m.T0[j].(func(*base.Module,int32))(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn30351(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,c,g int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:return
a:d= *_i32(a,uint32(b)+36)
m.T0[d].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
f= *_i32(a,uint32(l0)+16)
if f!=0{goto d
}
*_i32(a,uint32(l0)+20)=100
goto b
c:return
d:c=0
*_i32(a,uint32(l0)+304)=c
*_i32(a,uint32(l0)+20)=200
g= *_i32(a,uint32(l0)+420)
*_i32(a,uint32(g)+112)=c
return
}
func Fn30724(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
_=e
if l3!=0{goto a
}
c= *_i32(a,uint32(l0)+4)
if!(uint32(l1)<=uint32(c)){return 1
}
a:b= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l0)+8)
if l1!=d{goto b
}
c:if l3==0{goto d
}
g=Fn37944(m,l2,1,l3,b)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
return g
b:e=Fn37948(m,b,l1,0)
a=m.M
f=m.ExcPending
if f==0{goto c
}
e:return 0
d:return 0
}
func Fn30729(m*base.Module,l0 int32){a:=m.M
var b,c int32
var d,e,f,g int64
b=0
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+36)=b
*_i32(a,uint32(l0)+48)=b
d= *_i64(a,uint32(l0)+28)
*_i64(a,uint32(l0)+64)=d
c= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+88)=c
e= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(l0)+56)=e
f= *_i64(a,uint32(l0)+36)
*_i64(a,uint32(l0)+72)=f
g= *_i64(a,uint32(l0)+44)
*_i64(a,uint32(l0)+80)=g
return
}
func Fn30837(m*base.Module,l0 int32)int32{var b,a,c,d int32
var e int64
if l0==0{return 0
}
b=1
a=b<<(uint(int32(uint32(48-base.I32_clz(l0))>>(uint(b)%32)))%32)
for{e=base.I64_div_u_s(base.I64_extend_i32_u(l0)<<16-1,base.I64_extend_i32_u(a))
c=1
d=int32(uint32(a+base.I32_wrap_i64(e)+c)>>(uint(c)%32))
if a!=d{a=d
continue
}
break
break
}
return a
}
func Fn30841(m*base.Module,l0 int32,l1 int32,l2 int32){e:=m.M
var a,c,f,g,b,h,i,d,j int32
if uint32(l2)<2{d=l0
goto a
}
a=l0
c=l1
f=l2
b:g=int32(*(*uint8)(unsafe.Add(e,uint32(c))))
if g==0{d=a
goto a
}
*(*uint8)(unsafe.Add(e,uint32(a)))=uint8(g)
b=1
h=a+b
i=f-b
if uint32(b)<uint32(i){a=h
c=c+b
f=i
goto b
}
d=h
a:j=0
*(*uint8)(unsafe.Add(e,uint32(d)))=uint8(j)
return
}
func Fn30855(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,p,b,g,q,c,d,r,h,s,i,t,u,j int32
var v,w,x,e,k,y,z,A,B,f int32
l= *_i32(a,uint32(l1)+72)
if l!=1869968492{f=18
goto b
}
n= *_i32(a,uint32(l0))
o=int32(*_u16(a,uint32(l1)+110))
p=int32(*_u16(a,uint32(l1)+108))
b=l0+20
g=Fn30795(m,n,o,p,b)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
if g!=0{f=g
goto b
}
c=l1+108
if c==0{goto a
}
if b==0{goto a
}
d=int32(*_u16(a,uint32(c)+2))
r=int32(*_u16(a,uint32(b)+2))
if d!=r{goto a
}
h=int32(*_u16(a,uint32(c)))
s=int32(*_u16(a,uint32(b)))
if h!=s{goto a
}
if c==b{goto a
}
if d!=0{goto e
}
e=h
f:if e==0{goto c
}
k=e<<1
if k==0{goto c
}
y= *_i32(a,uint32(b)+12)
z= *_i32(a,uint32(c)+12)
base.MemoryCopy(m,y,z,k)
c:A= *_i32(a,uint32(c)+16)
B= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=A&-2|B&1
a:f=0
b:return f
d:return 0
e:i=d<<3
if i!=0{goto g
}
h:j=int32(*_u16(a,uint32(c)+2))
if j!=0{goto i
}
j:x=int32(*_u16(a,uint32(c)))
e=x
goto f
g:t= *_i32(a,uint32(b)+4)
u= *_i32(a,uint32(c)+4)
base.MemoryCopy(m,t,u,i)
goto h
i:v= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(c)+8)
base.MemoryCopy(m,v,w,j)
goto j
}
func Fn30987(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,h,b,c,i,j,f,g int32
d=0
e= *_i32(a,uint32(l0)+420)
if d<e{goto b
}
a:g=0
c:return g
b:h= *_i32(a,uint32(l0)+424)
b=h
c=d
d:i= *_i32(a,uint32(b))
j=Fn37990(m,l1,i)
a=m.M
if j==0{g=c
goto c
}
f=c+1
if e!=f{b=b+4
c=f
goto d
}
goto a
goto a
}
func Fn31092(m*base.Module,l0 int32)int32{a:=m.M
var j,h,k,t,u,b,d,v,l,w,x,y,n,z,o,f int32
var e,p,q,i,r,s,A,B,c,g int32
j=3
h= *_i32(a,uint32(l0)+32)
if h==0{g=j
goto b
}
k= *_i32(a,uint32(h)+364)
if k==0{g=j
goto b
}
t=int32(*_u8(a,uint32(k)+553))
if t!=0{g=160
goto b
}
u= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(u))
d=int32(*_u8(a,uint32(b)))
if d!=255{goto d
}
x=int32(*_u8(a,uint32(b)+3))
y=int32(*_u8(a,uint32(b)+2))
n=8
z=int32(*_u8(a,uint32(b)+1))
o=16
c=((x|(y<<(uint(n)%32)|z<<(uint(o)%32)))<<(uint(n)%32)+32768)>>(uint(o)%32)
a: *_i32(a,uint32(h)+360)=c
g=0
b:return g
e:f=b+1
e= *_i32(a,uint32(l0)+8)
switch d-28{case 0:goto f
case 1:goto g
default:}
if uint32(d)<=246{goto h
}
s=base.B2i32(uint32(e)<uint32(f))|base.B2i32(uint32(b+2)<=uint32(e))
if uint32(d)<=250{goto i
}
if s==0{goto j
}
B=int32(*_u8(a,uint32(f)))
c=64148-(B|d<<8)
goto a
d:if d!=30{goto e
}
v= *_i32(a,uint32(l0)+8)
l=0
w=Fn31085(m,b,v,l,l)
a=m.M
c=w>>16
goto a
g:if uint32(b+5)<=uint32(e){goto c
}
if uint32(e)<uint32(f){goto c
}
c=0
goto a
f:if uint32(b+3)<=uint32(e){goto k
}
if!(uint32(e)<uint32(f)){c=0
goto a
}
k:p=int32(*_u16(a,uint32(b)+1))
q=8
c=base.I32_extend16_s(p<<(uint(q)%32)|int32(uint32(p)>>(uint(q)%32)))
goto a
c:i= *_i32(a,uint32(b)+1)
r=8
c=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(r)%32))^base.I32_rotr(i,r)
goto a
h:c=d-139
goto a
i:if s!=0{A=int32(*_u8(a,uint32(f)))
c=A|d<<8-63124
goto a
}
c=0
goto a
j:c=0
goto a
}
func Fn31125(m*base.Module,l0 int32)int32{a:=m.M
var c,e,b,f int32
var d,g,h,i,j int64
c=0
e= *_i32(a,uint32(l0)+156)
b= *_i32(a,uint32(e))
d=0
*_i64(a,uint32(l0)+184)=d
*_i64(a,uint32(l0)+160)=d
*_i64(a,uint32(l0)+168)=d
*_i64(a,uint32(l0)+176)=d
*_i32(a,uint32(l0)+192)=c
*_i32(a,uint32(l0)+188)=b
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+48)=c
g= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+64)=g
f= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+88)=f
h= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+56)=h
i= *_i64(a,uint32(b)+36)
*_i64(a,uint32(b)+72)=i
j= *_i64(a,uint32(b)+44)
*_i64(a,uint32(b)+80)=j
return 0
}
func Fn31126(m*base.Module,l0 int32){a:=m.M
var d,b,e,f,g,h,i int32
var c int64
d= *_i32(a,uint32(l0)+188)
b= *_i32(a,uint32(d))
e= *_i32(a,uint32(l0)+168)
Fn30730(m,b,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+172)=0
*_i64(a,uint32(l0)+164)=0
g= *_i32(a,uint32(l0)+184)
Fn30730(m,b,g)
a=m.M
h=m.ExcPending
if h==0{i=0
*_u8(a,uint32(l0)+192)=uint8(i)
c=0
*_i64(a,uint32(l0)+184)=c
*_i64(a,uint32(l0)+176)=c
return
}
a:return
}
func Fn31132(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,e,f,g,h,b int32
d=0
*_i32(a,uint32(l2))=d
c=6
if l1==d{b=c
}else{if l0==0{b=c
}else{e=l1-1
f= *_i32(a,uint32(l0)+408)
if uint32(f)<=uint32(e){b=c
}else{g= *_i32(a,uint32(l0)+416)
h= *_i32(a,uint32(g+e<<4)+4)
*_i32(a,uint32(l2))=h
b=0
}
}
}
return b
}
func Fn31159(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,b,L,n,d,t,u,N,e,O,P,v,w,f,Q int32
var x,y,o,p,z,q,g,A,R,B,r,S,T int32
var h,C,D,E,U,F,G,V,s,W,H,i,j,k,X,I int64
var Y,J,Z,K int64
_=Q
c= *_i32(a,uint32(l0))
l= *_i32(a,uint32(c)+132)
b= *_i32(a,uint32(c)+88)
L= *_i32(a,uint32(c)+32)
n=L+0
d= *_i32(a,uint32(n)+8)
t=32
u=6
N=int32(uint32(d+t)>>(uint(u)%32))
*_u16(a,uint32(b)+12)=uint16(N)
e= *_i32(a,uint32(n)+12)
O=int32(uint32(e+t)>>(uint(u)%32))
*_u16(a,uint32(b)+14)=uint16(O)
P=int32(*_u8(a,uint32(c)+8))
if P&1!=0{h=int64(*_u16(a,uint32(c)+68))
if h==0{v=2147483647
if d<0{w= -2147483647
}else{w=v
}
o=w
p=v
z=int32(uint32(e)>>31)
}else{f=0
C=int64(uint64(h)>>1)
D=base.I64_extend_i32_s(d)
Q=base.B2i32(d<f)
if d<f{E=0-D
}else{E=D
}
U=base.I64_div_u_s(C|E<<16,h)
x=base.I32_wrap_i64(U)
if d<f{y=f-x
}else{y=x
}
F=base.I64_extend_i32_s(e)
if e<0{G=0-F
}else{G=F
}
V=base.I64_div_u_s(C|G<<16,h)
o=y
p=base.I32_wrap_i64(V)
z=int32(uint32(e)>>31)
}
*_i32(a,uint32(b)+16)=o
if z!=0{q=0-p
}else{q=p
}
*_i32(a,uint32(b)+20)=q
s=base.I64_extend_i32_s(q)
W=int64(*_i16(a,uint32(c)+72))
H=s*W
i=63
j=32768
k=16
g= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(H+H>>(uint(i)%64)+j)>>(uint(k)%64)))&g
X=int64(*_i16(a,uint32(c)+70))
I=X*s
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(I+I>>(uint(i)%64)+j)>>(uint(k)%64)))+63)&g
Y=int64(*_i16(a,uint32(c)+74))
J=Y*s
A=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(J+J>>(uint(i)%64)+j)>>(uint(k)%64)))+A)&g
Z=int64(*_i16(a,uint32(c)+76))
K=Z*base.I64_extend_i32_s(o)
*_i32(a,uint32(b)+36)=(base.I32_wrap_i64(int64(uint64(K+K>>(uint(i)%64)+j)>>(uint(k)%64)))+A)&g
}else{*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=281474976776192
R=int32(*_i16(a,uint32(n)))
*_i32(a,uint32(b)+32)=R<<6
*_i32(a,uint32(b)+36)=d
}
B=int32(*_u16(a,uint32(l)+80))
r=6
*_i32(a,uint32(l0)+24)=B<<(uint(r)%32)
S=int32(*_u16(a,uint32(l)+102))
*_i32(a,uint32(l0)+36)=S<<(uint(r)%32)
T=int32(*_u16(a,uint32(l)+96))
*_i32(a,uint32(l0)+28)=(B-T)<<(uint(r)%32)
return 0
}
func Fn31163(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,k,c,d,a,e,l,g,h,i,j int32
_=l
f=1
k= *(*int32)(unsafe.Add(b,uint32(l1)))
c=k+f
d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if uint32(d)<uint32(c){a=c-d
e= *(*int32)(unsafe.Add(b,uint32(l0)+20))
l=base.B2i32(uint32(a)<uint32(e))
if uint32(a)<uint32(e){g=a+1
}else{g=0
}
if uint32(a)<uint32(e){h=c
}else{h=0
}
i=g
j=h
}else{i=f
j=d
}
*(*int32)(unsafe.Add(b,uint32(l1)))=j
return i
}
func Fn31189(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,b,L,n,d,t,u,N,e,O,P,v,w,f,Q int32
var x,y,o,p,z,q,g,A,R,S,r,T,B,U int32
var h,C,D,E,V,F,G,W,s,X,H,i,j,k,Y,I int64
var Z,J,aa,K int64
_=Q
c= *_i32(a,uint32(l0))
l= *_i32(a,uint32(c)+140)
b= *_i32(a,uint32(c)+88)
L= *_i32(a,uint32(c)+32)
n=L+l1<<4
d= *_i32(a,uint32(n)+8)
t=32
u=6
N=int32(uint32(d+t)>>(uint(u)%32))
*_u16(a,uint32(b)+12)=uint16(N)
e= *_i32(a,uint32(n)+12)
O=int32(uint32(e+t)>>(uint(u)%32))
*_u16(a,uint32(b)+14)=uint16(O)
P=int32(*_u8(a,uint32(c)+8))
if P&1!=0{h=int64(*_u16(a,uint32(c)+68))
if h==0{v=2147483647
if d<0{w= -2147483647
}else{w=v
}
o=w
p=v
z=int32(uint32(e)>>31)
}else{f=0
C=int64(uint64(h)>>1)
D=base.I64_extend_i32_s(d)
Q=base.B2i32(d<f)
if d<f{E=0-D
}else{E=D
}
V=base.I64_div_u_s(C|E<<16,h)
x=base.I32_wrap_i64(V)
if d<f{y=f-x
}else{y=x
}
F=base.I64_extend_i32_s(e)
if e<0{G=0-F
}else{G=F
}
W=base.I64_div_u_s(C|G<<16,h)
o=y
p=base.I32_wrap_i64(W)
z=int32(uint32(e)>>31)
}
*_i32(a,uint32(b)+16)=o
if z!=0{q=0-p
}else{q=p
}
*_i32(a,uint32(b)+20)=q
s=base.I64_extend_i32_s(q)
X=int64(*_i16(a,uint32(c)+72))
H=s*X
i=63
j=32768
k=16
g= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(H+H>>(uint(i)%64)+j)>>(uint(k)%64)))&g
Y=int64(*_i16(a,uint32(c)+70))
I=Y*s
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(I+I>>(uint(i)%64)+j)>>(uint(k)%64)))+63)&g
Z=int64(*_i16(a,uint32(c)+74))
J=Z*s
A=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(J+J>>(uint(i)%64)+j)>>(uint(k)%64)))+A)&g
aa=int64(*_i16(a,uint32(c)+76))
K=aa*base.I64_extend_i32_s(o)
*_i32(a,uint32(b)+36)=(base.I32_wrap_i64(int64(uint64(K+K>>(uint(i)%64)+j)>>(uint(k)%64)))+A)&g
}else{*_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=281474976776192
R=int32(*_i16(a,uint32(n)))
*_i32(a,uint32(b)+32)=R<<6
*_i32(a,uint32(b)+36)=d
}
S= *_i32(a,uint32(l)+36)
r=6
*_i32(a,uint32(l0)+24)=S<<(uint(r)%32)
T=int32(*_u16(a,uint32(l)+4))
*_i32(a,uint32(l0)+36)=T<<(uint(r)%32)
B=0
U= *_i32(a,uint32(l)+40)
*_i32(a,uint32(l0)+28)=B-U<<(uint(r)%32)
return B
}
func Fn31220(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,h,d,i,j,e,k,l,f int32
b= *_i32(a,uint32(l0)+16)
g=int32(*_u8(a,uint32(b)+6))
c=8
h=int32(*_u8(a,uint32(b)+7))
d=l1-(g<<(uint(c)%32)|h)
i=int32(*_u8(a,uint32(b)+9))
j=int32(*_u8(a,uint32(b)+8))
if uint32(d)<uint32(i|j<<(uint(c)%32)){e=b+d<<1
k=int32(*_u8(a,uint32(e)+10))
l=int32(*_u8(a,uint32(e)+11))
f=k<<8|l
}else{f=0
}
return f
}
func Fn31430(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var R,S,k,l,q,c,r,s,n,o,d,e,g,t,u,b int32
var v,T,w,x,U,y,V,z,W,A,X,B,Y,C,Z,D int32
var aa,E,F,G,f,H,ab,I,ac,J,p int32
var ad,ae,af,ag,K,L,h,i,j,N,O,P,Q int64
R= *_i32(a,uint32(l1)+72)
S= *_i32(a,uint32(l0)+16)
if R!=S{p=6
goto c
}
if l2!=0{goto d
}
e:n=0
if l3==n{p=n
goto c
}
o=l1+108
d= *_i32(a,uint32(l3))
e= *_i32(a,uint32(l3)+4)
if o==0{goto b
}
g=int32(*_u16(a,uint32(o)+2))
if g==0{goto b
}
t=g&3
u= *_i32(a,uint32(o)+4)
if 4<=uint32(g){goto f
}
G=u
g:f=G
H=0
h:ab= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ab+d
I=f+4
ac= *_i32(a,uint32(I))
*_i32(a,uint32(I))=ac+e
J=H+1
if J&65535!=t{f=f+8
H=J
goto h
}
b:p=n
c:return p
d:k=l1+108
if k==0{goto a
}
if l2==0{goto a
}
l= *_i32(a,uint32(k)+4)
if l==0{goto a
}
q=int32(*_u16(a,uint32(k)+2))
if q==0{goto a
}
ad=int64(*_i32(a,uint32(l2)+12))
ae=int64(*_i32(a,uint32(l2)+8))
af=int64(*_i32(a,uint32(l2)+4))
ag=int64(*_i32(a,uint32(l2)))
c=l
i:r=c+4
K=int64(*_i32(a,uint32(r)))
L=ad*K
h=63
i=32768
j=16
N=int64(*_i32(a,uint32(c)))
O=ae*N
*_i32(a,uint32(r))=base.I32_wrap_i64(int64(uint64(L+L>>(uint(h)%64)+i)>>(uint(j)%64)))+base.I32_wrap_i64(int64(uint64(O+O>>(uint(h)%64)+i)>>(uint(j)%64)))
P=K*af
Q=N*ag
*_i32(a,uint32(c))=base.I32_wrap_i64(int64(uint64(P+P>>(uint(h)%64)+i)>>(uint(j)%64)))+base.I32_wrap_i64(int64(uint64(Q+Q>>(uint(h)%64)+i)>>(uint(j)%64)))
s=c+8
if uint32(s)<uint32(l+q<<3){c=s
goto i
}
a:goto e
f:b=u
v=0
j:T= *_i32(a,uint32(b))
*_i32(a,uint32(b))=T+d
w=4
x=b+w
U= *_i32(a,uint32(x))
*_i32(a,uint32(x))=U+e
y=b+8
V= *_i32(a,uint32(y))
*_i32(a,uint32(y))=V+d
z=b+12
W= *_i32(a,uint32(z))
*_i32(a,uint32(z))=W+e
A=b+16
X= *_i32(a,uint32(A))
*_i32(a,uint32(A))=X+d
B=b+20
Y= *_i32(a,uint32(B))
*_i32(a,uint32(B))=Y+e
C=b+24
Z= *_i32(a,uint32(C))
*_i32(a,uint32(C))=Z+d
D=b+28
aa= *_i32(a,uint32(D))
*_i32(a,uint32(D))=aa+e
E=b+32
F=v+w
if F&65535!=g&65532{b=E
v=F
goto j
}
if t==0{goto b
}
G=E
goto g
}
func Fn31460(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e=int32(*_u8(a,uint32(l0)+64))
if e!=1{goto a
}
f=int32(*_u8(a,uint32(l0)+65))
if f!=1{goto a
}
g= *_i32(a,uint32(l0)+72)
m.T0[g].(func(*base.Module,int32))(m,l0+84)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:i=0
*_u8(a,uint32(l0)+64)=uint8(i)
j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn31610(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,c int32
if l1<0{return-3
}
d=3
if uint32(l1)<=uint32(d){b=d
}else{b=l1
}
e=Fn14150(m,b)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
*_i32(a,uint32(l0)+12)=e
if e==0{return-2
}
c=0
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=c
return c
}
func Fn31651(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25829388
b= *_i32(a,uint32(l0)+16)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn31674(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
if 6<uint32(l1-1){}else{b=int32(*_u16(a,uint32(l0)+141))
if l1==int32(uint32(b)>>3)&15{}else{c=b&65415|l1<<3
*_u16(a,uint32(l0)+141)=uint16(c)
d=int32(*_u8(a,uint32(l0)+140))
e=d&253
*_u8(a,uint32(l0)+140)=uint8(e)
}
}
return
}
func Fn31678(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,c,f,b,g,h,i,j,k int32
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(d)+48)
c=m.T0[e].(func(*base.Module,int32)int32)(m,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if c!=0{goto c
}
d:return
a:return
c:b= *_i32(a,uint32(l0)+136)
if b!=0{goto e
}
b: *_i32(a,uint32(l0)+136)=c
j=int32(*_u8(a,uint32(l0)+140))
k=j&253
*_u8(a,uint32(l0)+140)=uint8(k)
goto d
e:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn31709(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l2))
if c<=0{goto a
}
b:return 0
a:b=int32(*_u16(a,uint32(l0)+141))
if int32(uint32(b)>>7)&15==l1{goto c
}
if int32(uint32(b)>>11)&15==l1{goto d
}
*_i32(a,uint32(l2))=1
goto b
c:d= *_i32(a,uint32(l0)+144)
return d
d:e= *_i32(a,uint32(l0)+148)
return e
}
func Fn31850(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,f int32
var g,b float64
c= *_i32(a,uint32(l4))
if c<=0{goto b
}
c:return l2
b:d= *_i32(a,uint32(l1)+24)
switch d{case 0,1:goto d
case 2:goto e
default:}
*_i32(a,uint32(l4))=1
return l2
a:Fn31851(m,l0,b,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{goto f
}
goto c
d:g= *_f64(a,uint32(l1)+8)
b=g
goto a
e:e= *_i32(a,uint32(l1)+8)
b=base.F64_convert_i32_s(e)
goto a
f:return 0
}
func Fn31905(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,c,i,d,e,j,f,g,k int32
h= *_i32(a,uint32(l0)+8)
b=int32(*_i16(a,uint32(l0)+4))
if b<0{c=h
}else{c=b>>5
}
i= *_i32(a,uint32(l1)+8)
d=int32(*_i16(a,uint32(l1)+4))
if d<0{e=i
}else{e=d>>5
}
j= *_i32(a,uint32(l2)+8)
f=int32(*_i16(a,uint32(l2)+4))
if f<0{g=j
}else{g=f>>5
}
Fn35552(m,l0,c,l1,e,l2,g)
a=m.M
k=m.ExcPending
if k!=0{return
}
return
}
func Fn31953(m*base.Module,l0 int32,l1 float64){a:=m.M
var d,b,c,e int32
var f float64
d=m.G0
b=d-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c==0{goto a
}
f= *_f64(a,uint32(c)+720)
if base.F64_eq(l1,f)!=0{goto a
}
*_f64(a,uint32(c)+720)=l1
*_i32(a,uint32(b)+12)=0
Fn31908(m,l0,b+12)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
a:m.G0=b+16
return
b:return
}
func Fn31957(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e,f int32
d=m.G0
b=d-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c==0{goto a
}
e= *_i32(a,uint32(c)+60)
if l1==e{goto a
}
*_i32(a,uint32(c)+60)=l1
*_i32(a,uint32(b)+12)=0
Fn31908(m,l0,b+12)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:m.G0=b+16
return
b:return
}
func Fn31963(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,d,f,g int32
e=m.G0
b=e-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c==0{goto a
}
if l1!=0{goto b
}
d= -1
c:f= *_i32(a,uint32(c)+88)
if d==f{goto a
}
*_i32(a,uint32(c)+88)=d
*_i32(a,uint32(b)+12)=0
Fn31908(m,l0,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
a:m.G0=b+16
return
b:d=1
goto c
d:return
}
func Fn31965(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e,f int32
d=m.G0
b=d-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c==0{goto a
}
e= *_i32(a,uint32(c)+88)
if e==l1{goto a
}
*_i32(a,uint32(c)+88)=l1
*_i32(a,uint32(b)+12)=0
Fn31908(m,l0,b+12)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:m.G0=b+16
return
b:return
}
func Fn31967(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,d,g int32
e=m.G0
b=e-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c==0{goto a
}
f=int32(*_u8(a,uint32(c)+54))
if f==l1&255{goto a
}
d=0
*_u8(a,uint32(c)+54)=uint8(base.B2i32(l1!=d))
*_i32(a,uint32(b)+12)=d
Fn31908(m,l0,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:m.G0=b+16
return
b:return
}
func Fn31968(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e,f int32
d=m.G0
b=d-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c==0{goto a
}
e= *_i32(a,uint32(c)+64)
if l1==e{goto a
}
*_i32(a,uint32(c)+64)=l1
*_i32(a,uint32(b)+12)=0
Fn31908(m,l0,b+12)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:m.G0=b+16
return
b:return
}
func Fn31969(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e,f int32
d=m.G0
b=d-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c==0{goto a
}
e= *_i32(a,uint32(c)+736)
if l1==e{goto a
}
*_i32(a,uint32(c)+736)=l1
*_i32(a,uint32(b)+12)=0
Fn31908(m,l0,b+12)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:m.G0=b+16
return
b:return
}
func Fn31970(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,d,g int32
e=m.G0
b=e-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c==0{goto a
}
f=int32(*_u8(a,uint32(c)+53))
if f==l1&255{goto a
}
d=0
*_u8(a,uint32(c)+53)=uint8(base.B2i32(l1!=d))
*_i32(a,uint32(b)+12)=d
Fn31908(m,l0,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:m.G0=b+16
return
b:return
}
func Fn31971(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,d,g int32
e=m.G0
b=e-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c==0{goto a
}
f=int32(*_u8(a,uint32(c)+52))
if f==l1&255{goto a
}
d=0
*_u8(a,uint32(c)+52)=uint8(base.B2i32(l1!=d))
*_i32(a,uint32(b)+12)=d
Fn31908(m,l0,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:m.G0=b+16
return
b:return
}
func Fn31983(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,e,a,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
*(*int32)(unsafe.Add(b,uint32(a)+8))=25895776
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g= *(*int32)(unsafe.Add(b,uint32(f)+124))
m.T0[g].(func(*base.Module,int32,int32,int32))(m,l0,l1,a+12)
b=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=a+16
return
}
}
func Fn32032(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,c,h,i,e,j,k,f,l,b int32
d=0
g= *_i32(a,uint32(l1))
if d<g{b=d
goto a
}
c=1
h=int32(*_i8(a,uint32(l0+101)))
i=int32(*_i8(a,uint32(l0+119)))
if i<h{goto b
}
e=19
c:if e==19{goto d
}
k=int32(*_i8(a,uint32(l0)+101))
if k<=0{b=c
goto a
}
f=8
e:l= *_i32(a,uint32(f+l0))
b=l
a:return b
b:e=c
goto c
d:j=int32(*_i8(a,uint32(l0)+119))
if j<=0{b=c
goto a
}
f=80
goto e
}
func Fn32038(m*base.Module,l0 int32,l1 float64)int32{a:=m.M
var b,d int32
var c int64
b=2
*_u16(a,uint32(l0)+32)=uint16(b)
*_i32(a,uint32(l0)+24)=b
c=0
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0)+16)=c
*_i32(a,uint32(l0)+28)=26254004
*_i32(a,uint32(l0))=25842148
Fn35503(m,l0+28)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*_f64(a,uint32(l0)+8)=l1
*_i32(a,uint32(l0)+24)=1
return l0
}
func Fn32039(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var b,d int32
var c int64
b=2
*_u16(a,uint32(l0)+32)=uint16(b)
*_i32(a,uint32(l0)+24)=b
c=0
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0)+16)=c
*_i32(a,uint32(l0)+28)=26254004
*_i32(a,uint32(l0))=25842148
Fn35503(m,l0+28)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*_i64(a,uint32(l0)+8)=l1
*_i32(a,uint32(l0)+24)=5
return l0
}
func Fn32056(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,c int32
d= *_i32(a,uint32(l0)+24)
if d!=3{e= *_i32(a,uint32(l1))
if e<=0{*_i32(a,uint32(l1))=3
}else{}
return l0+28
}
b= *_i32(a,uint32(l0)+8)
if b!=0{c=b
}else{f= *_i32(a,uint32(l1))
if f<=0{*_i32(a,uint32(l1))=7
}else{}
c=l0+28
}
return c
}
func Fn32062(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
*_i32(a,uint32(l0))=25842204
b=Fn34399(m,l0+4)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34399(m,l0+40)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if l0!=l1{goto c
}
b:return l0
a:return 0
c:Fn34404(m,b,l1+4)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn34404(m,d,l1+40)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn32161(m*base.Module)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *(*int32)(unsafe.Add(a,_consts[191]))
if b!=0{goto b
}
c: *(*int32)(unsafe.Add(a,_consts[191]))=0
i=m.G0
m.G0=i+32
return 1
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn32166(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,h,i,j,d,k,a int32
var e,f,g int64
c=0
h= *(*int32)(unsafe.Add(b,uint32(l1)))
if c<h{a=c
goto a
}
i=Fn31686(m,l0,19,l1)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
d=0
k= *(*int32)(unsafe.Add(b,uint32(l1)))
if d<k{a=d
goto a
}
e=12
f=base.I64_rem_s(base.I64_extend_i32_s(i)*e+17,int64(19))
if f<0{goto c
}
g=e
d:a=base.B2i32(g<=f)
a:return a
b:return 0
c:g= -7
goto d
}
func Fn32191(m*base.Module)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *(*int32)(unsafe.Add(a,_consts[192]))
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return 1
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{*(*int32)(unsafe.Add(a,_consts[192]))=0
goto c
}
return 0
}
func Fn32276(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
_,_,_,_=b,d,f,h
*_i32(a,uint32(l0))=25849456
b=Fn34827(m,l0+212)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34827(m,l0+144)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0))=25849596
f=Fn34827(m,l0+72)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn34827(m,l0+4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn33742(m,l0)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
}
func Fn32347(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25852604
b= *_i32(a,uint32(l0)+112)
if b!=0{goto b
}
c:i=Fn35751(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k=m.G0
m.G0=k+32
return i
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return 0
}
func Fn32350(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25852656
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn32366(m*base.Module,l0 int32)int32{a:=m.M
var b,f,c,g,d,h,e,i,j int32
_=i
b=Fn34278(m,360)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto c
}
b:return b
a:return 0
c:c=Fn32062(m,b,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(c))=25853212
d=80
Fn32445(m,c+d,l0+d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
e=320
i=Fn34402(m,c+e,l0+e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn32392(m*base.Module,l0 int32)int32{a:=m.M
var b int64
var c int32
b=0
*_i64(a,uint32(l0)+8)=b
c=0
*_u8(a,uint32(l0)+4)=uint8(c)
*_u16(a,uint32(l0)+16)=uint16(c)
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+48)=b
*_u16(a,uint32(l0)+56)=uint16(c)
*_i32(a,uint32(l0))=25855028
return l0
}
func Fn32556(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,B,f,aH,b,aI,T,U,w,j,C,V,W,aJ,D,E int32
var aK,X,aL,aM,Y,Z,aN,aa,ab,F,aO,aP,aQ,aR,ac,o int32
var g,t,aS,c,aT,ad,ae,x,k,G,af,ag,aU,H,I,aV int32
var ah,aW,aX,ai,aj,aY,ak,al,J,aZ,a0,a1,a2,am,p,h int32
var u,a3,d,a4,an,ao,y,l,K,ap,aq,a5,L,N,a6,ar int32
var a7,a8,as,at,a9,au,av,O,ba,bb,bc,bd,aw,q,i,v int32
var be,e,bf,ax,ay,z,n,P,az,aA,bg,Q,R,bh,aB,bi int32
var bj,aC,aD,bk,aE,aF,S,bl,bm,bn,bo,aG,r,A int32
var bp,bq,br,bs,bt,bu,bv,bw int64
s=0
B=1
f=l0+4
aH=m.G0
b=aH-48
m.G0=b
aI= *_i32(a,uint32(f)+8)
T=int32(*_i16(a,uint32(f)+4))
if T<s{goto j
}
U=T>>5
k:if U==0{o=s
goto a
}
w=s
j=0
C=s
V=s
W=s
l:if j<0{goto m
}
if j!=0{goto n
}
aN= *_i32(a,uint32(f)+8)
aa=int32(*_i16(a,uint32(f)+4))
if aa<0{goto o
}
ab=aa>>5
p:if ab<=0{o=w
goto a
}
e: *_i32(a,uint32(b)+20)=V
*_i32(a,uint32(b)+16)=j
*_i32(a,uint32(b)+28)=W
*_i32(a,uint32(b)+24)=C
bp= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=bp
bq= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=bq
Fn32357(m,b+32,b,f,l2)
a=m.M
F=0
aO= *_i32(a,uint32(l2))
if F<aO{o=F
goto a
}
aP= *_i32(a,uint32(b)+40)
aQ= *_i32(a,uint32(b)+36)
aR= *_i32(a,uint32(b)+32)
ac= *_i32(a,uint32(b)+44)
if ac!=l1{w=F
j=aR
C=aP
V=aQ
W=ac
goto l
}
o=1
a:m.G0=b+48
if o!=0{A=B
goto i
}
g=l0+68
t=0
aS=m.G0
c=aS-48
m.G0=c
aT= *_i32(a,uint32(g)+8)
ad=int32(*_i16(a,uint32(g)+4))
if ad<t{goto q
}
ae=ad>>5
r:if ae==0{p=t
goto b
}
x=t
k=0
G=t
af=t
ag=t
s:if k<0{goto t
}
if k!=0{goto u
}
aY= *_i32(a,uint32(g)+8)
ak=int32(*_i16(a,uint32(g)+4))
if ak<0{goto v
}
al=ak>>5
w:if al<=0{p=x
goto b
}
f: *_i32(a,uint32(c)+20)=af
*_i32(a,uint32(c)+16)=k
*_i32(a,uint32(c)+28)=ag
*_i32(a,uint32(c)+24)=G
br= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c))=br
bs= *_i64(a,uint32(c)+24)
*_i64(a,uint32(c)+8)=bs
Fn32357(m,c+32,c,g,l2)
a=m.M
J=0
aZ= *_i32(a,uint32(l2))
if J<aZ{p=J
goto b
}
a0= *_i32(a,uint32(c)+40)
a1= *_i32(a,uint32(c)+36)
a2= *_i32(a,uint32(c)+32)
am= *_i32(a,uint32(c)+44)
if am!=l1{x=J
k=a2
G=a0
af=a1
ag=am
goto s
}
p=1
b:m.G0=c+48
if p!=0{A=B
goto i
}
h=l0+132
u=0
a3=m.G0
d=a3-48
m.G0=d
a4= *_i32(a,uint32(h)+8)
an=int32(*_i16(a,uint32(h)+4))
if an<u{goto x
}
ao=an>>5
y:if ao==0{q=u
goto c
}
y=u
l=0
K=u
ap=u
aq=u
z:if l<0{goto A
}
if l!=0{goto B
}
a9= *_i32(a,uint32(h)+8)
au=int32(*_i16(a,uint32(h)+4))
if au<0{goto C
}
av=au>>5
D:if av<=0{q=y
goto c
}
g: *_i32(a,uint32(d)+20)=ap
*_i32(a,uint32(d)+16)=l
*_i32(a,uint32(d)+28)=aq
*_i32(a,uint32(d)+24)=K
bt= *_i64(a,uint32(d)+16)
*_i64(a,uint32(d))=bt
bu= *_i64(a,uint32(d)+24)
*_i64(a,uint32(d)+8)=bu
Fn32357(m,d+32,d,h,l2)
a=m.M
O=0
ba= *_i32(a,uint32(l2))
if O<ba{q=O
goto c
}
bb= *_i32(a,uint32(d)+40)
bc= *_i32(a,uint32(d)+36)
bd= *_i32(a,uint32(d)+32)
aw= *_i32(a,uint32(d)+44)
if aw!=l1{y=O
l=bd
K=bb
ap=bc
aq=aw
goto z
}
q=1
c:m.G0=d+48
if q!=0{A=B
goto i
}
i=l0+196
v=0
be=m.G0
e=be-48
m.G0=e
bf= *_i32(a,uint32(i)+8)
ax=int32(*_i16(a,uint32(i)+4))
if ax<v{goto E
}
ay=ax>>5
F:if ay==0{r=v
goto d
}
z=v
n=0
P=v
az=v
aA=v
G:if n<0{goto H
}
if n!=0{goto I
}
bk= *_i32(a,uint32(i)+8)
aE=int32(*_i16(a,uint32(i)+4))
if aE<0{goto J
}
aF=aE>>5
K:if aF<=0{r=z
goto d
}
h: *_i32(a,uint32(e)+20)=az
*_i32(a,uint32(e)+16)=n
*_i32(a,uint32(e)+28)=aA
*_i32(a,uint32(e)+24)=P
bv= *_i64(a,uint32(e)+16)
*_i64(a,uint32(e))=bv
bw= *_i64(a,uint32(e)+24)
*_i64(a,uint32(e)+8)=bw
Fn32357(m,e+32,e,i,l2)
a=m.M
S=0
bl= *_i32(a,uint32(l2))
if S<bl{r=S
goto d
}
bm= *_i32(a,uint32(e)+40)
bn= *_i32(a,uint32(e)+36)
bo= *_i32(a,uint32(e)+32)
aG= *_i32(a,uint32(e)+44)
if aG!=l1{z=S
n=bo
P=bm
az=bn
aA=aG
goto G
}
r=1
d:m.G0=e+48
A=r
i:return A
j:U=aI
goto k
m:o=w
goto a
n:switch C{case 0:default:goto e
case 2:goto L
}
aM= *_i32(a,uint32(f)+8)
Y=int32(*_i16(a,uint32(f)+4))
if Y<0{goto M
}
Z=Y>>5
N:if j<Z{goto e
}
o=w
goto a
L:aJ= *_i32(a,uint32(f)+8)
D=int32(*_i16(a,uint32(f)+4))
if D<0{goto O
}
E=D>>5
P:if uint32(E)<=uint32(j){goto e
}
if j!=E-1{goto e
}
aK= *_i32(a,uint32(f)+16)
if D&2!=0{goto Q
}
X=aK
R:aL=int32(*_u16(a,uint32(j<<1+X)))
if aL!=39{goto e
}
o=0
goto a
O:E=aJ
goto P
Q:X=l0+10
goto R
M:Z=aM
goto N
o:ab=aN
goto p
q:ae=aT
goto r
t:p=x
goto b
u:switch G{case 0:default:goto f
case 2:goto S
}
aX= *_i32(a,uint32(g)+8)
ai=int32(*_i16(a,uint32(g)+4))
if ai<0{goto T
}
aj=ai>>5
U:if k<aj{goto f
}
p=x
goto b
S:aU= *_i32(a,uint32(g)+8)
H=int32(*_i16(a,uint32(g)+4))
if H<0{goto V
}
I=H>>5
W:if uint32(I)<=uint32(k){goto f
}
if k!=I-1{goto f
}
aV= *_i32(a,uint32(g)+16)
if H&2!=0{goto X
}
ah=aV
Y:aW=int32(*_u16(a,uint32(k<<1+ah)))
if aW!=39{goto f
}
p=0
goto b
V:I=aU
goto W
X:ah=l0+74
goto Y
T:aj=aX
goto U
v:al=aY
goto w
x:ao=a4
goto y
A:q=y
goto c
B:switch K{case 0:default:goto g
case 2:goto Z
}
a8= *_i32(a,uint32(h)+8)
as=int32(*_i16(a,uint32(h)+4))
if as<0{goto aa
}
at=as>>5
ab:if l<at{goto g
}
q=y
goto c
Z:a5= *_i32(a,uint32(h)+8)
L=int32(*_i16(a,uint32(h)+4))
if L<0{goto ac
}
N=L>>5
ad:if uint32(N)<=uint32(l){goto g
}
if l!=N-1{goto g
}
a6= *_i32(a,uint32(h)+16)
if L&2!=0{goto ae
}
ar=a6
af:a7=int32(*_u16(a,uint32(l<<1+ar)))
if a7!=39{goto g
}
q=0
goto c
ac:N=a5
goto ad
ae:ar=l0+138
goto af
aa:at=a8
goto ab
C:av=a9
goto D
E:ay=bf
goto F
H:r=z
goto d
I:switch P{case 0:default:goto h
case 2:goto ag
}
bj= *_i32(a,uint32(i)+8)
aC=int32(*_i16(a,uint32(i)+4))
if aC<0{goto ah
}
aD=aC>>5
ai:if n<aD{goto h
}
r=z
goto d
ag:bg= *_i32(a,uint32(i)+8)
Q=int32(*_i16(a,uint32(i)+4))
if Q<0{goto aj
}
R=Q>>5
ak:if uint32(R)<=uint32(n){goto h
}
if n!=R-1{goto h
}
bh= *_i32(a,uint32(i)+16)
if Q&2!=0{goto al
}
aB=bh
am:bi=int32(*_u16(a,uint32(n<<1+aB)))
if bi!=39{goto h
}
r=0
goto d
aj:R=bg
goto ak
al:aB=l0+202
goto am
ah:aD=bj
goto ai
J:aF=bk
goto K
}
func Fn32576(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=c
b=0
*_i32(a,uint32(l1)+4)=b
d= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l1)+8)=b
e= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=e
*_i32(a,uint32(l1)+12)=b
f= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=f
*_i32(a,uint32(l1)+16)=b
return
}
func Fn32580(m*base.Module,l0 int32)int32{a:=m.M
var b,f,g,E,n,o,F,p,c,h,q,r,s,t,G,i int32
var d,j,H,k,I,u,v,J,w,e,x,y,l,z,A,B int32
var C,K,D int32
b= *_i32(a,uint32(l0)+72)
if b<=0{i=0
}else{f=l0+4
g=2
E= *_i32(a,uint32(f)+16)
n=int32(*_u16(a,uint32(f)+4))
if n&g!=0{o=l0+10
}else{o=E
}
F= *_i32(a,uint32(f)+8)
p=base.I32_extend16_s(n)
if p<0{c=F
}else{c=p>>5
}
if g<c{h=g
}else{h=c
}
q=c-h
if b<q{r=b
}else{r=q
}
s=0
if s<=b{t=r
}else{t=s
}
G=Fn35775(m,o+h<<1,t)
a=m.M
i=G
}
d= *_i32(a,uint32(l0)+80)
if 0<d{j=l0+4
H= *_i32(a,uint32(l0)+76)
k=H+1
I= *_i32(a,uint32(j)+16)
u=int32(*_u16(a,uint32(j)+4))
if u&2!=0{v=l0+10
}else{v=I
}
J= *_i32(a,uint32(j)+8)
w=base.I32_extend16_s(u)
if w<0{e=J
}else{e=w>>5
}
if k<e{x=k
}else{x=e
}
y=0
if y<=k{l=x
}else{l=y
}
z=e-l
if d<z{A=d
}else{A=z
}
B=0
if B<=d{C=A
}else{C=B
}
K=Fn35775(m,v+l<<1,C)
a=m.M
D=K+i
}else{D=i
}
return D
}
func Fn32606(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g int32
var h int64
c= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=c
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b:h= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+4)=h
*_i32(a,uint32(l1)+4)=0
return
a:d=int32(*_u8(a,uint32(b)+8))
if d!=0{goto c
}
d:Fn33742(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
goto b
c:e= *_i32(a,uint32(b))
Fn34280(m,e)
a=m.M
f=m.ExcPending
if f==0{goto d
}
e:return
}
func Fn32621(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25857988
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c: *_i32(a,uint32(l0)+4)=0
i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn32658(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25858528
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn32659(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25858528
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:Fn33742(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn32717(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0))
switch f-1{case 0,1:goto c
default:}
a:j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto a
}
return
}
func Fn32757(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25862108
b= *_i32(a,uint32(l0)+16)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn32777(m*base.Module,l0 int32)int32{a:=m.M
var f,g,c,h,i,d,j,k,e,l,n,b int32
f=Fn34393(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=Fn32778(m,f,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0))
if 0<i{b=0
goto b
}
d= *_i32(a,uint32(c)+16)
j= *_i32(a,uint32(d))
k= *_i32(a,uint32(j)+16)
e=m.T0[k].(func(*base.Module,int32)int32)(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn34825(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if e!=0{b=e
goto b
}
*_i32(a,uint32(l0))=7
b=0
b:return b
a:return 0
}
func Fn32781(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,d,h,e,i,j,f,k,l,b int32
c=Fn32778(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=0
h= *_i32(a,uint32(l1))
if d<h{b=d
goto b
}
e= *_i32(a,uint32(c)+16)
i= *_i32(a,uint32(e))
j= *_i32(a,uint32(i)+16)
f=m.T0[j].(func(*base.Module,int32)int32)(m,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn34825(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f!=0{b=f
goto b
}
*_i32(a,uint32(l1))=7
b=0
b:return b
a:return 0
}
func Fn32808(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+12))=25
*(*int32)(unsafe.Add(b,uint32(a)+8))=25862788
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32815(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+12))=13
*(*int32)(unsafe.Add(b,uint32(a)+8))=25862972
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32823(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+12))=11
*(*int32)(unsafe.Add(b,uint32(a)+8))=25863244
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32839(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+12))=9
*(*int32)(unsafe.Add(b,uint32(a)+8))=25863632
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32860(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+12))=12
*(*int32)(unsafe.Add(b,uint32(a)+8))=25864076
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32865(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(a)+12))=8
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+8))=25864224
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32867(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+12))=12
*(*int32)(unsafe.Add(b,uint32(a)+8))=25864288
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32887(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+12))=10
*(*int32)(unsafe.Add(b,uint32(a)+8))=25865234
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32889(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+12))=13
*(*int32)(unsafe.Add(b,uint32(a)+8))=25865256
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32891(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+12))=12
*(*int32)(unsafe.Add(b,uint32(a)+8))=25865320
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32893(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+12))=11
*(*int32)(unsafe.Add(b,uint32(a)+8))=25865346
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32895(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
d=2
*(*uint16)(unsafe.Add(b,uint32(l0)+4))=uint16(d)
*(*int32)(unsafe.Add(b,uint32(l0)))=26254004
*(*int32)(unsafe.Add(b,uint32(a)+12))=7
*(*int32)(unsafe.Add(b,uint32(a)+8))=25865408
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn35561(m,l0,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn32975(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25867676
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c: *_i32(a,uint32(l0)+12)=0
i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn33034(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,c,i,j,k int32
_,_=d,f
*_i32(a,uint32(l0))=25873524
b= *_i32(a,uint32(l0)+364)
if b!=0{goto c
}
d:c=l0+16
i=int32(*_u8(a,uint32(c)+16))
if i!=0{goto e
}
b:return l0
c:d=Fn35521(m,b+68)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,b+4)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn33742(m,b)
a=m.M
h=m.ExcPending
if h==0{goto d
}
a:return 0
e:j= *_i32(a,uint32(c)+8)
Fn34280(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn33066(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e int32
*_i64(a,uint32(l0)+8)=10
*_i64(a,uint32(l0))=0
b=Fn35514(m,l0+16,l2)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l0)+92)=0
*_i32(a,uint32(l0)+88)=l1
*_i64(a,uint32(l0)+80)=0
d=int32(*_u16(a,uint32(l0)+20))
if 32<=uint32(d){goto c
}
b:return l0
a:return 0
c:Fn33067(m,l0,b,l3)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
goto b
goto b
}
func Fn33098(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25874084
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn33107(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25874276
b= *_i32(a,uint32(l0)+16)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn33168(m*base.Module,l0 int32)int32{a:=m.M
var b,e,d,f,c,g,h,i int32
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b)+8)
if e<2{goto b
}
d=Fn34278(m,824)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if d==0{goto c
}
c=Fn33144(m,d,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn34825(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0))=c
i= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=i+1
return c
b:return b
a:return 0
c:return 0
}
func Fn33179(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,d,e,a,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g= *(*int32)(unsafe.Add(b,uint32(f)+44))
h=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,a+12)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
m.G0=a+16
return h
}
}
func Fn33203(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,b,h,i,c,j,d,e,k,l int32
f=l1
g=m.G0
b=g-16
m.G0=b
*_u16(a,uint32(b)+14)=uint16(f)
h=int32(*_u8(a,uint32(l0)+4))
if h&1!=0{i=2
*_u16(a,uint32(l0)+4)=uint16(i)
}else{}
c=0
j= *_i32(a,uint32(l0)+8)
d=int32(*_i16(a,uint32(l0)+4))
if d<c{e=j
}else{e=d>>5
}
k=Fn35518(m,l0,c,e,b+14,0,1)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
m.G0=b+16
return k
}
func Fn33304(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
_=g
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
b=Fn34278(m,2436)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto d
}
b:i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+196)
m.T0[j].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:g=Fn31892(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn33325(m*base.Module,l0 int32,l1 float64,l2 int32)int32{b:=m.M
var c,e,a,f,g,h,i,j,d int32
c=0
e=m.G0
a=e-16
m.G0=a
f= *(*int32)(unsafe.Add(b,uint32(l2)))
if f<=c{goto a
}
d=c
b:m.G0=a+16
return d
a:g= *(*int32)(unsafe.Add(b,uint32(l0)))
h= *(*int32)(unsafe.Add(b,uint32(g)+24))
m.T0[h].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,l0,l1,0,a+12,a+8,l2)
b=m.M
i=m.ExcPending
if i==0{j= *(*int32)(unsafe.Add(b,uint32(a)+8))
d=base.B2i32(j!=0)
goto b
}
return 0
}
func Fn33339(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25880268
b= *_i32(a,uint32(l0)+112)
if b!=0{goto b
}
c:i=Fn35751(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k=m.G0
m.G0=k+32
return i
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return 0
}
func Fn33363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+24)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l2,l3)
a=m.M
h=m.ExcPending
if h!=0{return
}
if g==0{}else{if l2==0{}else{i= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,i+l3,l1,l2)
}
}
j=m.G0
m.G0=j+32
return
}
}
func Fn33383(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,f,c,g,e,h,i int32
d=int32(*_u16(a,uint32(l1)+4))
b=base.I32_extend16_s(d)
if d&17!=0{c=0
}else{if b&2!=0{c=l1+6
}else{f= *_i32(a,uint32(l1)+16)
c=f
}
}
g= *_i32(a,uint32(l1)+8)
if b<0{e=g
}else{e=b>>5
}
h=Fn33381(m,l0,c,e,l2)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
return h
}
func Fn33399(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,f,c,g,e,h,i int32
d=int32(*_u16(a,uint32(l1)+4))
b=base.I32_extend16_s(d)
if d&17!=0{c=0
}else{if b&2!=0{c=l1+6
}else{f= *_i32(a,uint32(l1)+16)
c=f
}
}
g= *_i32(a,uint32(l1)+8)
if b<0{e=g
}else{e=b>>5
}
h=Fn33400(m,l0,c,e,l2,l3)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
return h
}
func Fn33466(m*base.Module,l0 int32){b:=m.M
var c,d,a,e,f,g int32
if l0!=0{goto b
}
c:return
b:c=l0-4
d= *(*int32)(unsafe.Add(b,uint32(c)))
if d!=0{goto d
}
e:Fn33742(m,c)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
goto c
d:a=d<<6+l0+ -64
f:e=Fn35521(m,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if l0!=e{a=a+ -64
goto f
}
goto e
a:return
}
func Fn33503(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,c,d,g,e,h,b,i int32
Fn35368(m,28248444)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c= *_i32(a,uint32(l0)+324)
if c!=0{b=c
goto b
}
d=0
g= *_i32(a,uint32(l1))
if d<g{b=d
goto b
}
e=Fn33608(m,l0+284,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+324)=e
b=e
b:i= *(*int32)(unsafe.Add(a,_consts[193]))
Fn37808(m,i)
a=m.M
return b
a:return 0
}
func Fn33632(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25886052
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn33633(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25886052
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
c:Fn33742(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn33661(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f,g int32
b=Fn34278(m,8)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto c
}
b:return b
a:return 0
c: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=25886316
Fn35368(m,28249056)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=c
f= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=f+1
g= *(*int32)(unsafe.Add(a,_consts[194]))
Fn37808(m,g)
a=m.M
goto b
goto b
}
func Fn33676(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25886480
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn33683(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,b,g,h,i,j,c,k,l,n,d int32
_=l
e=int32(*_u16(a,uint32(l2)+4))
if e&1!=0{goto c
}
f=e&30
d: *_u16(a,uint32(l2)+4)=uint16(f)
b=0
g= *_i32(a,uint32(l0)+4)
if l1<b{c=b
goto a
}
h= *_i32(a,uint32(g)+4)
if h<=l1{c=b
goto a
}
i= *_i32(a,uint32(g)+12)
j= *_i32(a,uint32(i+l1<<2))
c=j
a:if c==0{d=b
goto b
}
k=int32(*_u8(a,uint32(c)+72))
if k!=0{d=b
goto b
}
l=Fn35515(m,l2,c+4,0)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
d=1
b:return d
c:f=2
goto d
e:return 0
}
func Fn33696(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25886576
b= *_i32(a,uint32(l0)+120)
if b!=0{goto b
}
c:i=Fn35751(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k=m.G0
m.G0=k+32
return i
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return 0
}
func Fn33698(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25886628
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn33699(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25886628
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:Fn33742(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn33729(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25886824
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn33730(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25886824
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:Fn33742(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn33749(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,g,h,i,j,k,l,n,o,b int32
c=0
if l0==l1{return 1
}
e= *_i32(a,uint32(l0))
d=4
f= *_i32(a,uint32(e-d))
g= *_i32(a,uint32(f)+4)
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(h-d))
j= *_i32(a,uint32(i)+4)
if g!=j{b=c
}else{k= *_i32(a,uint32(l0)+68)
l= *_i32(a,uint32(l1)+68)
if k!=l{b=c
}else{n= *_i32(a,uint32(l0)+72)
o= *_i32(a,uint32(l1)+72)
b=base.B2i32(n==o)
}
}
return b
}
func Fn33755(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j,k,l int32
if l0==l1{return 1
}
c= *_i32(a,uint32(l0))
b=4
d= *_i32(a,uint32(c-b))
e= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(f-b))
h= *_i32(a,uint32(g)+4)
if e!=h{return 0
}
i= *_i32(a,uint32(l0)+68)
j= *_i32(a,uint32(l1)+68)
k= *_i32(a,uint32(l0)+72)
l= *_i32(a,uint32(l1)+72)
return base.B2i32(i==j)&base.B2i32(k==l)
}
func Fn33758(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var b,c int32
_=b
*_i32(a,uint32(l0))=25887556
b=Fn35514(m,l0+4,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l0)+72)=l3
*_i32(a,uint32(l0)+68)=l2
*_i32(a,uint32(l0)+84)=l6
*_i32(a,uint32(l0)+80)=l5
*_i32(a,uint32(l0)+76)=l4
*_i32(a,uint32(l0))=25887664
return l0
}
func Fn33778(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,i,e,f,c int32
var g,d,h float64
b=0
i= *_i32(a,uint32(l0)+80)
if i<=b{c=b
}else{e= *_i32(a,uint32(l0)+84)
if e==0{c=b
}else{g= *_f64(a,uint32(e))
f= *_i32(a,uint32(l0)+76)
if f==2{d=g
}else{d=base.F64_sub(g,base.F64_convert_i32_s(l1))
}
if f!=0{h=d
}else{h=base.F64_sub(d,base.F64_convert_i32_s(l2))
}
*_f64(a,uint32(l3))=h
c=1
}
}
return c
}
func Fn33788(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+16)
if b!=0{goto b
}
c:i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(i)+12)
k=m.T0[j].(func(*base.Module,int32)int32)(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
*_i32(a,uint32(l0)+16)=k
n=m.G0
m.G0=n+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn33789(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto b
}
c:i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(i)+12)
k=m.T0[j].(func(*base.Module,int32)int32)(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto d
}
*_i32(a,uint32(l0)+20)=k
n=m.G0
m.G0=n+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn33809(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,d,h,i,j,k,l,n,e,f int32
_=k
b=0
g=m.G0
c=g-48
m.G0=c
d=Fn34401(m,c+12,l0,b,b,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn33173(m,d,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn34397(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1))
m.G0=c+48
e=0
if n<=e{goto b
}
f=e
c:return f
a:return 0
b:f=i
goto c
}
func Fn33996(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,d,g,h,e,i,j,k,l,c int32
b=0
f=int32(*_u16(a,uint32(l0)+1110))
d=l1-f
if d<b{c=b
goto a
}
g= *_i32(a,uint32(l0)+1112)
if g<=d{c=b
goto a
}
h= *_i32(a,uint32(l0)+1104)
e= *_i32(a,uint32(h+d<<2))
if e==0{c=b
goto a
}
i= *_i32(a,uint32(e))
j= *_i32(a,uint32(i)+16)
k=m.T0[j].(func(*base.Module,int32)int32)(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
c=k
a:return c
b:return 0
}
func Fn33997(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,d,g,h,e,i,j,k,l,c int32
b=0
f=int32(*_u16(a,uint32(l0)+1110))
d=l1-f
if d<b{c=b
goto a
}
g= *_i32(a,uint32(l0)+1112)
if g<=d{c=b
goto a
}
h= *_i32(a,uint32(l0)+1104)
e= *_i32(a,uint32(h+d<<2))
if e==0{c=b
goto a
}
i= *_i32(a,uint32(e))
j= *_i32(a,uint32(i)+20)
k=m.T0[j].(func(*base.Module,int32)int32)(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
c=k
a:return c
b:return 0
}
func Fn34045(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,b,h,i,c,j,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+16)
if g!=0{goto b
}
c:o=m.G0
m.G0=o+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+16)
c=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+20)
m.T0[l].(func(*base.Module,int32,int32))(m,c,l1)
a=m.M
n=m.ExcPending
if n==0{goto c
}
d:return
}
func Fn34046(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,b,h,i,c,j,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+12)
if g!=0{goto b
}
c:o=m.G0
m.G0=o+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+16)
c=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+20)
m.T0[l].(func(*base.Module,int32,int32))(m,c,l1)
a=m.M
n=m.ExcPending
if n==0{goto c
}
d:return
}
func Fn34152(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,d,f,c,g int32
b=Fn34278(m,80)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto b
}
c:return b
a:return 0
b:d=Fn34166(m,b,l0,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(d))=25893512
c=Fn34278(m,96)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c!=0{goto d
}
e: *_i32(a,uint32(d)+76)=c
goto c
d:base.MemoryCopy(m,c,int32(25893792),int32(96))
goto e
}
func Fn34203(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,b,i,j,c int32
d= *(*int32)(unsafe.Add(a,_consts[195]))
if d==2{goto b
}
e=Fn35370(m,28249700)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e==0{goto b
}
Fn34202(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn35371(m,28249700)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:b= *(*int32)(unsafe.Add(a,_consts[196]))
if b!=0{goto c
}
c=0
d:return c
a:return 0
c:i=Fn35250(m,b,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=i
goto d
}
func Fn34216(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
_,_,_=e,g,k
b= *_i32(a,uint32(l3))
if 0<b{goto b
}
if l2==2{goto c
}
i=Fn34359(m,l1+40,l1+4,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn34402(m,l0,i)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
b:c=Fn34415(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn34402(m,l0,c)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
c:g=Fn34402(m,l0,l1+76)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
}
func Fn34222(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,c,d,g,h,i,j,b int32
e=0
f= *_i32(a,uint32(l5))
if e<f{b=e
goto a
}
c=1
d=l1-l0
if d<=0{b=c
goto a
}
if l4!=0{goto b
}
c:if l3&16384!=0{b=c
goto a
}
h= *_i32(a,uint32(l2))
i= *_i32(a,uint32(h)+8)
m.T0[i].(func(*base.Module,int32,int32,int32))(m,l2,l0,d)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
b=c
a:return b
b:Fn34292(m,l4,d)
a=m.M
g=m.ExcPending
if g==0{goto c
}
d:return 0
}
func Fn34229(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,e,f,d,g,h int32
b=0
if base.B2i32(l1<=l4)&base.B2i32(b<l1)==b{c=0
*_i32(a,uint32(l5))=c
return c
}
e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+12)
d=e-f
if l1<=d{*_i32(a,uint32(l5))=d
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0)+12)
return g+h
}
*_i32(a,uint32(l5))=l4
return l3
}
func Fn34240(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,b,f,g,d,h,i int32
c= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(e+l1<<3))
if 0<=b{f= *_i32(a,uint32(c))
g=int32(*_u8(a,uint32(f+b)))
return g
}
d= *_i32(a,uint32(c))
h=int32(*_u8(a,uint32(d+(b^-1))))
i=int32(*_u8(a,uint32(d-b)))
return h<<8|i
}
func Fn34253(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,b,o int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+60)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if l1!=0{goto c
}
b=h
d:o=m.G0
m.G0=o+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+68)
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l0,l2,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=l
goto d
}
func Fn34266(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,f,g,b,h,i,e,j,c int32
d=0
f= *_i32(a,uint32(l1))
if d<f{c=d
goto a
}
g= *_i32(a,uint32(l0)+52)
b=Fn34278(m,g+1)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if b==0{goto c
}
i= *_i32(a,uint32(l0)+52)
e=i+1
if e==0{c=b
goto a
}
j= *_i32(a,uint32(l0))
base.MemoryCopy(m,b,j,e)
c=b
a:return c
b:return 0
c: *_i32(a,uint32(l1))=7
return 0
}
func Fn34273(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j int32
c=l1
d= *_i32(a,uint32(l0)+52)
e=Fn34269(m,l0,d+2,0,l2)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if e!=0{b= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=b+1
g= *_i32(a,uint32(l0))
*_u8(a,uint32(b+g))=uint8(c)
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+52)
j=0
*_u8(a,uint32(h+i))=uint8(j)
}else{}
return l0
}
func Fn34382(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=l0+44
c= *_i32(a,uint32(l0)+596)
if c==768{goto b
}
Fn34369(m,b,8540363,0,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c:f=Fn34373(m,l0,3,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return f
b:Fn34368(m,b,8540363,0,l1,l2)
a=m.M
d=m.ExcPending
if d==0{goto c
}
a:return 0
}
func Fn34383(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=l0+44
c= *_i32(a,uint32(l0)+596)
if c==768{goto b
}
Fn34369(m,b,8528911,0,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c:f=Fn34373(m,l0,4,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return f
b:Fn34368(m,b,8528911,0,l1,l2)
a=m.M
d=m.ExcPending
if d==0{goto c
}
a:return 0
}
func Fn34393(m*base.Module)int32{a:=m.M
var e,b,f,c,g,h,i,d int32
e=m.G0
b=e-16
m.G0=b
Fn35368(m,28249880)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[197]))
g= *(*int32)(unsafe.Add(a,_consts[198]))
Fn37808(m,g)
a=m.M
if c==0{goto b
}
d=c
c:m.G0=b+16
return d
a:return 0
b: *_i32(a,uint32(b)+12)=0
h=Fn34386(m,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=h
goto c
}
func Fn34410(m*base.Module,l0 int32)int32{b:=m.M
var n,o,g,h,a,d,c,i,p,e,j,q,k,l,f int32
n=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+4)))
switch n{case 0:a=9844351
goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
a:d=Fn37997(m,a)
b=m.M
c=0
if a==c{f=c
goto b
}
if d<=0{f=c
goto b
}
i=32
p=base.I32_div_s(d-i,i)
e=a
j=c
e:q=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
k=q+j*37
l=e+p+1
if uint32(l)<uint32(a+d){e=l
j=k
goto e
}
f=k
b:return f
d:o= *(*int32)(unsafe.Add(b,uint32(l0)+28))
g= *(*int32)(unsafe.Add(b,uint32(o)+4))
if g!=0{goto f
}
h=9844351
g:a=h
goto a
c:a=l0+19
goto a
f:h=g
goto g
}
func Fn34414(m*base.Module,l0 int32)int32{a:=m.M
var e,f,b,c,g,h,d,i,j int32
e=int32(*_u8(a,uint32(l0)+4))
switch e{case 0:d=9844351
goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
a:i=Fn35321(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
return i
c:d=l0+19
goto a
d:f= *_i32(a,uint32(l0)+28)
b= *_i32(a,uint32(f)+4)
if b!=0{goto e
}
c=9844351
f:g=Fn35321(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
return g
e:c=b
goto f
b:return 0
}
func Fn34430(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,k,f,c,l,d,g,h,i,n,j,o,e int32
b=0
k= *_i32(a,uint32(l1))
if b<k{e=b
}else{f= *_i32(a,uint32(l0)+108)
if f!=0{c=f
}else{c=9844351
}
l=int32(*_u8(a,uint32(c)))
if l==0{e=b
}else{d=c
g=b
for{h=1
i=g+h
n=Fn37997(m,d)
a=m.M
j=n+d+h
o=int32(*_u8(a,uint32(j)))
if o!=0{d=j
g=i
continue
}
break
break
}
e=i
}
}
return e
}
func Fn34645(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25985356
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn34646(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25985356
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:Fn33742(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn34651(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25985388
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:i=m.G0
m.G0=i+32
return l0
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
return 0
}
func Fn34652(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25985388
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:Fn33742(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto c
}
d:return
}
func Fn34669(m*base.Module,l0 int32)int32{a:=m.M
var b,C,e,c,f,d,r,s,g,t,u,h,i,v,w,x int32
var y,z,l,D,j,n,A,B,o,E,p,F,G,H,k,I int32
var q,J,K,L int32
_,_=D,G
b=0
C=m.G0
e=C-16
m.G0=e
*_i32(a,uint32(e)+12)=b
c= *_i32(a,uint32(l0)+240)
f=c+24
d= *_i32(a,uint32(c)+8)
r=f+d<<2
s= *_i32(a,uint32(r))
if b<s{p=b
goto a
}
g= *_i32(a,uint32(c)+12)
t=f+g<<2
u= *_i32(a,uint32(t))
if u<b{p=b
goto a
}
if b==s{goto c
}
if b!=u{goto d
}
*_i32(a,uint32(c)+20)=g
o=t
b:E= *_i32(a,uint32(o))
*_i32(a,uint32(c)+16)=E
p=1
a:if p==0{goto e
}
f:k= *_i32(a,uint32(l0)+240)
I=0
q= *_i32(a,uint32(k)+4)
J= *_i32(a,uint32(k)+16)
*_i32(a,uint32(q)+232)=J
*_u8(a,uint32(q)+288)=uint8(I)
K= *_i32(a,uint32(k)+20)
L=int32(*_u16(a,uint32(k+K<<1+536)))
*_i32(a,uint32(q)+236)=L
m.G0=e+16
return 0
c: *_i32(a,uint32(c)+20)=d
o=r
goto b
d:if d!=g{goto g
}
A=d
h:B=(A-1)&127
*_i32(a,uint32(c)+20)=B
o=f+B<<2
goto b
g:h=d
i=g
i:if i<h{goto j
}
v=0
k:w=2
x=base.I32_div_s(h+i+v,w)
y=127
z=x&y
l= *_i32(a,uint32(f+z<<(uint(w)%32)))
D=base.B2i32(b<l)
if b<l{goto l
}
j=(x+1)&y
m:if b<l{goto n
}
n=i
o:if j!=n{h=j
i=n
goto i
}
A=j
goto h
j:v=128
goto k
l:j=h
goto m
n:n=z
goto o
e:F= *_i32(a,uint32(l0)+240)
G=Fn34693(m,F,0,e+12)
a=m.M
H=m.ExcPending
if H==0{goto f
}
return 0
}
func Fn34718(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,b,i,j,k,l,n,o int32
_=l
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0)+68)
d= *_i32(a,uint32(c)+8)
if d!=0{goto d
}
b=c
e: *_i32(a,uint32(b)+8)=0
i=Fn34700(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn33742(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn35521(m,l0+4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn33742(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
d:e=Fn34700(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn33742(m,e)
a=m.M
g=m.ExcPending
if g==0{h= *_i32(a,uint32(l0)+68)
b=h
goto e
}
a:return
}
func Fn34721(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,e,f,b,g,h,i int32
d= *_i32(a,uint32(l0)+8)
c=Fn35250(m,d,l1)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if c==0{return 0
}
f= *_i32(a,uint32(c)+68)
b= *_i32(a,uint32(f)+8)
g= *_i32(a,uint32(b))
if g==0{h= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l0)+80)=i
return l0+16
}
*_i32(a,uint32(l0)+80)=0
return b+24
}
func Fn34752(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,b,e,f,g,h,i,j int32
_=f
c=int32(*_u8(a,uint32(l0)+72))
if c!=0{goto c
}
i= *_i32(a,uint32(l1))
Fn35259(m,i,l0+8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
c:d= *_i32(a,uint32(l1))
b=Fn34278(m,64)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto d
}
b:Fn35252(m,d,b,l0,l2)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
d:f=Fn35514(m,b,l0+8)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn34854(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,g,h,i,j,k,l,n,o,b int32
c=0
if l0==l1{return 1
}
e= *_i32(a,uint32(l0))
d=4
f= *_i32(a,uint32(e-d))
g= *_i32(a,uint32(f)+4)
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(h-d))
j= *_i32(a,uint32(i)+4)
if g!=j{b=c
}else{k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l1)+4)
if k!=l{b=c
}else{n= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(l1)+12)
b=base.B2i32(n==o)
}
}
return b
}
func Fn34857(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,j,c,k,d,l int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+8)
if h==0{goto b
}
d=l1
c:l=m.G0
m.G0=l+32
return d
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+20)
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+16)
c=m.T0[j].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(l0)+8)=c
d=c
goto c
}
return 0
}
func Fn34860(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,j,c,k,d,l int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+8)
if h==0{goto b
}
d=l1
c:l=m.G0
m.G0=l+32
return d
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+16)
c=m.T0[j].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(l0)+8)=c
d=c
goto c
}
return 0
}
func Fn35041(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l1)+8)
m.T0[f].(func(*base.Module,int32,int32,int32))(m,e,0,55295)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(l1)+8)
m.T0[i].(func(*base.Module,int32,int32,int32))(m,h,57344,1114111)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=m.G0
m.G0=k+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn35088(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,c int32
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
a=d&15
if l1<=1{goto b
}
if a!=1{goto a
}
c: *(*int32)(unsafe.Add(b,uint32(l0)+52))=1
a:return
b:if a!=0{goto d
}
c=8
e: *(*int32)(unsafe.Add(b,uint32(l0)+48))=c
if l1==1{goto a
}
if a==1{goto c
}
goto a
d:c=0
goto e
}
func Fn35140(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l1)+8)
m.T0[f].(func(*base.Module,int32,int32,int32))(m,e,0,127)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(h))
j= *_i32(a,uint32(i)+24)
Fn35158(m,j,l1,l2,5,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn35169(m*base.Module,l0 int32){a:=m.M
var b,e,f,g,h,c,i,d,j int32
b= *_i32(a,uint32(l0)+40)
if b!=0{goto c
}
d:f=int32(*_u8(a,uint32(l0)+30))
if f!=0{goto e
}
f:c= *_i32(a,uint32(l0)+220)
if c!=0{goto g
}
h:d= *_i32(a,uint32(l0)+212)
if d!=0{goto i
}
b:return
c:Fn34280(m,b)
a=m.M
e=m.ExcPending
if e==0{goto d
}
a:return
e:g= *_i32(a,uint32(l0)+36)
Fn34280(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto f
g:Fn35030(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto h
i:Fn34280(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn35188(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,c,g,h,d int32
b=0
e= *_i32(a,uint32(l3))
if e<=b{goto a
}
d=b
b:return d
a:f= *_i32(a,uint32(l2))
if f!=0{c=l1+260
g= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,c,g,int32(84))
h=1
*_u8(a,uint32(l1)+34)=uint8(h)
*_i32(a,uint32(l1)+8)=c
d=l1
goto b
}
*_i32(a,uint32(l2))=344
return 0
}
func Fn35220(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,b,f,g,c int32
if l2==0{goto a
}
d= *_i32(a,uint32(l2))
if d<=0{goto b
}
c=0
c:return c
a:return 0
b:if l1!=0{goto d
}
e: *_i32(a,uint32(l2))=1
return 0
f:b=0
f=Fn35221(m,8636404,l0,l1,b,b,l2)
a=m.M
g=m.ExcPending
if g!=0{goto g
}
c=f
goto c
d:e=int32(*_u8(a,uint32(l1)))
if e!=0{goto f
}
goto e
g:return 0
}
func Fn35224(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,d,e,f,g,c int32
b=0
if l5==b{goto b
}
d= *_i32(a,uint32(l5))
if d<=0{goto c
}
c=b
d:return c
b:return 0
c:if l2==0{goto a
}
if l3==0{goto a
}
e=int32(*_u8(a,uint32(l2)))
if e!=0{goto e
}
a: *_i32(a,uint32(l5))=1
return 0
e:f=Fn35221(m,l0,l1,l2,l3,l4,l5)
a=m.M
g=m.ExcPending
if g==0{c=f
goto d
}
return 0
}
func Fn35229(m*base.Module,l0 int32)int32{a:=m.M
var d,f,b,g,h,e int32
var c int64
d=0
f= *_i32(a,uint32(l0))
if f<=d{goto a
}
e=d
b:return e
a:b=Fn34278(m,28)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
if b==0{goto d
}
c=0
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b))=c
*_i32(a,uint32(b)+24)= -1
h=1
*_u8(a,uint32(b)+12)=uint8(h)
e=b
goto b
c:return 0
d: *_i32(a,uint32(l0))=7
return 0
}
func Fn35292(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,g,e,f,h,c,i,b int32
d=0
g= *_i32(a,uint32(l2))
if d<g{b=d
}else{e= *_i32(a,uint32(l0)+4)
if e==0{b=d
}else{f= *_i32(a,uint32(e))
if f==0{b=d
}else{h= *_i32(a,uint32(f)+4)
*_i32(a,uint32(e))=h
c= *_i32(a,uint32(f))
if l1==0{b=c
}else{if c==0{b=c
}else{i=Fn37997(m,c)
a=m.M
*_i32(a,uint32(l1))=i
b=c
}
}
}
}
}
return b
}
func Fn35378(m*base.Module)int32{a:=m.M
var b,d,e,c int32
b= *(*int32)(unsafe.Add(a,_consts[199]))
if b!=0{goto a
}
b:e= *(*int32)(unsafe.Add(a,_consts[200]))
if e!=0{goto c
}
d:c=0
*(*int32)(unsafe.Add(a,_consts[201]))=c
*(*int32)(unsafe.Add(a,_consts[202]))=c
return 1
a:Fn35230(m,b)
a=m.M
d=m.ExcPending
if d==0{*(*int32)(unsafe.Add(a,_consts[199]))=0
goto b
}
return 0
c: *(*int32)(unsafe.Add(a,_consts[200]))=0
goto d
}
func Fn35453(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,i,b,d,j,k,l int32
c=int32(*_u16(a,uint32(l1)+4))
if c&1!=0{goto b
}
i= *_i32(a,uint32(l1)+8)
b=base.I32_extend16_s(c)
if b<0{goto c
}
d=b>>5
d:if d!=0{goto e
}
f:k=Fn35451(m,l0,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return k
b:e=int32(*_u8(a,uint32(l1)+4))
if e&1!=0{goto g
}
h:g=Fn35451(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return g
g:f=2
*_u16(a,uint32(l1)+4)=uint16(f)
goto h
a:return 0
c:d=i
goto d
e:j=b&30
*_u16(a,uint32(l1)+4)=uint16(j)
goto f
}
func Fn35454(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,b,d,h,i,j int32
c=int32(*_u16(a,uint32(l1)+4))
if c&1!=0{e=int32(*_u8(a,uint32(l1)+4))
if e&1!=0{f=2
*_u16(a,uint32(l1)+4)=uint16(f)
}else{}
}else{g= *_i32(a,uint32(l1)+8)
b=base.I32_extend16_s(c)
if b<0{d=g
}else{d=b>>5
}
if d==0{}else{h=b&30
*_u16(a,uint32(l1)+4)=uint16(h)
}
}
i=Fn35451(m,l0-4,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
return i
}
func Fn35467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=int32(*_u8(a,uint32(l3)+4))
c=int32(*_u8(a,uint32(l3)+5))
d=int32(*_u8(a,uint32(l3)+8))
e=int32(*_u16(a,uint32(l3)))
f=int32(*_u8(a,uint32(l3)+9))
g=int32(*_u8(a,uint32(l3)+10))
h=int32(*_u8(a,uint32(l3)+11))
i=int32(*_u8(a,uint32(l3)+12))
return base.B2i32(b|c==0)&base.B2i32(d==69)&base.B2i32(19<uint32(e))&base.B2i32(f==109)&base.B2i32(g==111)&base.B2i32(h==106)&base.B2i32(i==1)
}
func Fn35471(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,c,b,g,j,e,k,l,n,o,p,d,f,h,q,r int32
var s,t int32
_=r
i=m.G0
c=i-80
m.G0=c
*_i32(a,uint32(c)+12)=l1
b=c+16
g=int32(uint32(l2)>>31)
j=8
*_u16(a,uint32(b)+4)=uint16(j)
*_i32(a,uint32(b))=26254004
e= *_i32(a,uint32(c+12))
if e==0{goto f
}
if l2< -1{goto a
}
if base.B2i32(g==0)&base.B2i32(l2== -1)!=0{goto a
}
if g==0{goto b
}
if l2== -1{goto b
}
l=int32(*_u16(a,uint32(e+l2<<1)))
if l!=0{goto a
}
d=l2
f=8
c:if d<=1023{goto g
}
*_i32(a,uint32(b)+8)=d
h=f| -32
h: *_i32(a,uint32(b)+16)=e
*_u16(a,uint32(b)+4)=uint16(h)
*_i32(a,uint32(b)+12)=d+base.B2i32(g!=0)
d:Fn35440(m,l0,b)
a=m.M
q=m.ExcPending
if q!=0{goto e
}
r=Fn35521(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto e
}
t= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=t
m.G0=c+80
return
f:k=2
*_u16(a,uint32(b)+4)=uint16(k)
goto d
b:if l2!= -1{d=l2
f=8
goto c
}
o=Fn35766(m,e)
a=m.M
p=int32(*_u16(a,uint32(b)+4))
d=o
f=p
goto c
a:n=1
*_u16(a,uint32(b)+4)=uint16(n)
*_i64(a,uint32(b)+12)=0
goto d
g:h=f&31|d<<5
goto h
e:return
}
func Fn35478(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,f,c,g,e,h int32
d=int32(*_u16(a,uint32(l1)+4))
b=base.I32_extend16_s(d)
if d&17!=0{c=0
}else{if b&2!=0{c=l1+6
}else{f= *_i32(a,uint32(l1)+16)
c=f
}
}
g= *_i32(a,uint32(l1)+8)
if b<0{e=g
}else{e=b>>5
}
Fn35413(m,l0,c,e)
a=m.M
h=m.ExcPending
if h!=0{return
}
return
}
func Fn35503(m*base.Module,l0 int32){a:=m.M
var e,f,b,c,d,g,h,i int32
e=int32(*_u8(a,uint32(l0)+4))
if e&4==0{goto a
}
f= *_i32(a,uint32(l0)+16)
b=f-4
c= *_i32(a,uint32(b))
d=1
*_i32(a,uint32(b))=c-d
if c!=d{goto a
}
g= *_i32(a,uint32(l0)+16)
Fn34280(m,g-4)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
a:i=1
*_u16(a,uint32(l0)+4)=uint16(i)
*_i64(a,uint32(l0)+12)=0
return
b:return
}
func Fn35521(m*base.Module,l0 int32)int32{a:=m.M
var e,f,b,c,d,g,h int32
*_i32(a,uint32(l0))=26254004
e=int32(*_u8(a,uint32(l0)+4))
if e&4==0{goto a
}
f= *_i32(a,uint32(l0)+16)
b=f-4
c= *_i32(a,uint32(b))
d=1
*_i32(a,uint32(b))=c-d
if c!=d{goto a
}
g= *_i32(a,uint32(l0)+16)
Fn34280(m,g-4)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
a:return l0
b:return 0
}
func Fn35525(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,g,h,e,i,j,f,b int32
c=0
if l1< -1{b=c
goto a
}
d=0
g=Fn35509(m,l0,l1,-1,1,d,d)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g==0{b=c
goto a
}
e=int32(*_u16(a,uint32(l0)+4))
i=e&15|16
*_u16(a,uint32(l0)+4)=uint16(i)
j= *_i32(a,uint32(l0)+16)
if e&2!=0{goto c
}
f=j
d:b=f
a:return b
b:return 0
c:f=l0+6
goto d
}
func Fn35562(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var h,c,d,i,e,a,f,g,j,k int32
_=j
h= *(*int32)(unsafe.Add(b,uint32(l3)+16))
c=int32(*(*uint16)(unsafe.Add(b,uint32(l3)+4)))
if c&2!=0{d=l3+6
}else{d=h
}
i= *(*int32)(unsafe.Add(b,uint32(l3)+8))
e=base.I32_extend16_s(c)
if e<0{a=i
}else{a=e>>5
}
f=0
if f<a{g=a
}else{g=f
}
j=Fn35518(m,l0,l1,l2-l1,d,a&(a>>31),g)
b=m.M
k=m.ExcPending
if k!=0{return
}
return
}
func Fn35634(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,y,d,z,A,b,l,n,B,C,D,E,e,o,F,p int32
var q,g,r,s,G,h,t,u,H,v,I,w,J,c,i,K int32
var L,N,O,x,j,k int32
f=0
y=m.G0
d=y-16
m.G0=d
*_i32(a,uint32(d)+12)=f
z=Fn35589(m,d+12)
a=m.M
A=m.ExcPending
if A!=0{goto d
}
if z==0{k=f
goto b
}
b= *(*int32)(unsafe.Add(a,_consts[203]))
if b==0{k=f
goto b
}
if uint32(l1)<128{c=l1
goto a
}
l=int32(*_u8(a,uint32(b)+22))
if l!=0{goto e
}
n=65535
f:if uint32(l1)<=uint32(n){goto g
}
if uint32(l1)<=1114111{goto h
}
J= *_i32(a,uint32(b)+12)
c=J-1
a:i= *_i32(a,uint32(b)+4)
K=int32(*_u8(a,uint32(b)+23))
switch K{case 0:goto i
case 1:goto j
case 2:goto k
default:x= -1
}
l:j=x
c:k=j
b:m.G0=d+16
return k
d:return 0
e:n=4095
goto f
g:B= *_i32(a,uint32(b))
C=int32(*_u16(a,uint32(B+int32(uint32(l1)>>5)&134217726)))
c=C+l1&63
goto a
h:D= *_i32(a,uint32(b)+16)
if D<=l1{goto m
}
e= *_i32(a,uint32(b))
if l!=0{goto n
}
o=2040
o:F=int32(*_u16(a,uint32(e+int32(uint32(l1)>>13)&524286+o)))
p=int32(*_i16(a,uint32(e+int32(uint32(l1)>>8)&62+F<<1)))
q=p&65535
g=int32(uint32(l1)>>4)
r=g&31
if 0<=p{goto p
}
h=1
t=2
u=e+q&32767<<(uint(h)%32)+g&24<<(uint(h)%32)+int32(uint32(r)>>(uint(t)%32))&6
H=int32(*_u16(a,uint32(u)))
v=g&7<<(uint(h)%32)
I=int32(*_u16(a,uint32(u+v)+2))
w=H<<(uint(v+t)%32)&196608|I
q:c=w+l1&15
goto a
m:E= *_i32(a,uint32(b)+12)
c=E-2
goto a
n:o=128
goto o
p:s=1
G=int32(*_u16(a,uint32(e+r<<(uint(s)%32)+q<<(uint(s)%32))))
w=G
goto q
k:O=int32(*_u8(a,uint32(c+i)))
x=O
goto l
j:N= *_i32(a,uint32(i+c<<2))
j=N
goto c
i:L=int32(*_u16(a,uint32(i+c<<1)))
j=L
goto c
}
func Fn35636(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,y,d,z,A,b,l,n,B,C,D,E,e,o,F,p int32
var q,g,r,s,G,h,t,u,H,v,I,w,J,c,i,K int32
var L,N,O,x,j,k int32
f=0
y=m.G0
d=y-16
m.G0=d
*_i32(a,uint32(d)+12)=f
z=Fn35589(m,d+12)
a=m.M
A=m.ExcPending
if A!=0{goto d
}
if z==0{k=f
goto b
}
b= *(*int32)(unsafe.Add(a,_consts[204]))
if b==0{k=f
goto b
}
if uint32(l1)<128{c=l1
goto a
}
l=int32(*_u8(a,uint32(b)+22))
if l!=0{goto e
}
n=65535
f:if uint32(l1)<=uint32(n){goto g
}
if uint32(l1)<=1114111{goto h
}
J= *_i32(a,uint32(b)+12)
c=J-1
a:i= *_i32(a,uint32(b)+4)
K=int32(*_u8(a,uint32(b)+23))
switch K{case 0:goto i
case 1:goto j
case 2:goto k
default:x= -1
}
l:j=x
c:k=j
b:m.G0=d+16
return k
d:return 0
e:n=4095
goto f
g:B= *_i32(a,uint32(b))
C=int32(*_u16(a,uint32(B+int32(uint32(l1)>>5)&134217726)))
c=C+l1&63
goto a
h:D= *_i32(a,uint32(b)+16)
if D<=l1{goto m
}
e= *_i32(a,uint32(b))
if l!=0{goto n
}
o=2040
o:F=int32(*_u16(a,uint32(e+int32(uint32(l1)>>13)&524286+o)))
p=int32(*_i16(a,uint32(e+int32(uint32(l1)>>8)&62+F<<1)))
q=p&65535
g=int32(uint32(l1)>>4)
r=g&31
if 0<=p{goto p
}
h=1
t=2
u=e+q&32767<<(uint(h)%32)+g&24<<(uint(h)%32)+int32(uint32(r)>>(uint(t)%32))&6
H=int32(*_u16(a,uint32(u)))
v=g&7<<(uint(h)%32)
I=int32(*_u16(a,uint32(u+v)+2))
w=H<<(uint(v+t)%32)&196608|I
q:c=w+l1&15
goto a
m:E= *_i32(a,uint32(b)+12)
c=E-2
goto a
n:o=128
goto o
p:s=1
G=int32(*_u16(a,uint32(e+r<<(uint(s)%32)+q<<(uint(s)%32))))
w=G
goto q
k:O=int32(*_u8(a,uint32(c+i)))
x=O
goto l
j:N= *_i32(a,uint32(i+c<<2))
j=N
goto c
i:L=int32(*_u16(a,uint32(i+c<<1)))
j=L
goto c
}
func Fn35637(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,y,d,z,A,b,l,n,B,C,D,E,e,o,F,p int32
var q,g,r,s,G,h,t,u,H,v,I,w,J,c,i,K int32
var L,N,O,x,j,k int32
f=0
y=m.G0
d=y-16
m.G0=d
*_i32(a,uint32(d)+12)=f
z=Fn35589(m,d+12)
a=m.M
A=m.ExcPending
if A!=0{goto d
}
if z==0{k=f
goto b
}
b= *(*int32)(unsafe.Add(a,_consts[205]))
if b==0{k=f
goto b
}
if uint32(l1)<128{c=l1
goto a
}
l=int32(*_u8(a,uint32(b)+22))
if l!=0{goto e
}
n=65535
f:if uint32(l1)<=uint32(n){goto g
}
if uint32(l1)<=1114111{goto h
}
J= *_i32(a,uint32(b)+12)
c=J-1
a:i= *_i32(a,uint32(b)+4)
K=int32(*_u8(a,uint32(b)+23))
switch K{case 0:goto i
case 1:goto j
case 2:goto k
default:x= -1
}
l:j=x
c:k=j
b:m.G0=d+16
return k
d:return 0
e:n=4095
goto f
g:B= *_i32(a,uint32(b))
C=int32(*_u16(a,uint32(B+int32(uint32(l1)>>5)&134217726)))
c=C+l1&63
goto a
h:D= *_i32(a,uint32(b)+16)
if D<=l1{goto m
}
e= *_i32(a,uint32(b))
if l!=0{goto n
}
o=2040
o:F=int32(*_u16(a,uint32(e+int32(uint32(l1)>>13)&524286+o)))
p=int32(*_i16(a,uint32(e+int32(uint32(l1)>>8)&62+F<<1)))
q=p&65535
g=int32(uint32(l1)>>4)
r=g&31
if 0<=p{goto p
}
h=1
t=2
u=e+q&32767<<(uint(h)%32)+g&24<<(uint(h)%32)+int32(uint32(r)>>(uint(t)%32))&6
H=int32(*_u16(a,uint32(u)))
v=g&7<<(uint(h)%32)
I=int32(*_u16(a,uint32(u+v)+2))
w=H<<(uint(v+t)%32)&196608|I
q:c=w+l1&15
goto a
m:E= *_i32(a,uint32(b)+12)
c=E-2
goto a
n:o=128
goto o
p:s=1
G=int32(*_u16(a,uint32(e+r<<(uint(s)%32)+q<<(uint(s)%32))))
w=G
goto q
k:O=int32(*_u8(a,uint32(c+i)))
x=O
goto l
j:N= *_i32(a,uint32(i+c<<2))
j=N
goto c
i:L=int32(*_u16(a,uint32(i+c<<1)))
j=L
goto c
}
func Fn35745(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var c,b,e,f,g,d int32
c=0
b=Fn35742(m,-1,l1,l3,l4,l5,c,c,l6,l7,l8)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
f= *_i32(a,uint32(l8))
if 0<f{goto a
}
if l4<b{goto c
}
if l7==0{goto a
}
g= *_i32(a,uint32(l8))
if 0<g{goto a
}
d= *_i32(a,uint32(l7)+20)
if d<=0{goto a
}
*_i32(a,uint32(l8))=d
a:return b
b:return 0
c: *_i32(a,uint32(l8))=15
return b
}
func Fn35756(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f,g int32
_=f
*_i32(a,uint32(l0))=26274772
c= *_i32(a,uint32(l0)+108)
Fn35233(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0))=26274720
b= *_i32(a,uint32(l0)+100)
if b==0{goto b
}
if b==l0+68{goto b
}
Fn34280(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b:f=Fn35521(m,l0+4)
a=m.M
g=m.ExcPending
if g==0{return l0
}
a:return 0
}
func Fn35783(m*base.Module,l0 int32,l1 int32)int32{j:=m.M
var a,d,h,b,e,i,f,g,c int32
a=0
if l0==a{c=a
}else{if l1<=0{c=a
}else{d=32
h=base.I32_div_s(l1-d,d)
b=l0
e=a
for{i=int32(*(*uint8)(unsafe.Add(j,uint32(b))))
f=i+e*37
g=b+h+1
if uint32(g)<uint32(l0+l1){b=g
e=f
continue
}
break
break
}
c=f
}
}
return c
}
func Fn35820(m*base.Module,l0 int32){a:=m.M
var d,e,f,c,g,b,h,i,j,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
c=32
m.G0=f-c
g=int32(*_u8(a,uint32(l0)+8))
if g&c!=0{goto b
}
c:k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+60)
if b!=0{goto d
}
e: *_i32(a,uint32(l0)+60)=0
goto c
d:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j==0{goto e
}
return
}
func Fn36129(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,b int32
c=0
d= *_i32(a,uint32(l0)+72)
if d&128!=0{b=c
goto b
}
e= *_i32(a,uint32(l0)+84)
if e==0{goto a
}
f= *_i32(a,uint32(e)+8)
if f<=0{goto a
}
if d&256!=0{goto a
}
g= *_i32(a,uint32(l0)+76)
h= *_i32(a,uint32(g)+8)
if h&128!=0{b=c
goto b
}
a:b=1
b:return b
}
func Fn36141(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,K,y,c,L,e,d,h,z,A,B,C,N,g,O int32
var D,P,Q,n,E,R,i,F,S,T,o,U,V,W,X,Y int32
var p,q,G,j,H,r,k,I,s,Z,t,u,J,v,w,x int32
var f,aa int32
l=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
b=Fn38022(m,l)
a=m.M
if b==0{goto c
}
K=int32(*_u8(a,uint32(b-4)))
if K&3==0{goto c
}
if l==0{goto c
}
base.MemoryFill(m,b,int32(0),l)
c:if b!=0{goto g
}
h:return 0
g:y=b+24
*_i32(a,uint32(b)+16)=y
*_i32(a,uint32(b)+12)=y
c=l1-l0
if 0<c{goto i
}
j:o=0
e:if o==0{goto k
}
U=m.G0
V=m.G4
if U-V<65536{goto l
}
W=m.G0
m.G0=W-32
if b==0{goto a
}
X= *_i32(a,uint32(b))
switch X{case 0:goto m
case 1:goto n
default:case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7,8:goto s
}
a:aa=m.G0
m.G0=aa+32
Fn38023(m,b)
a=m.M
goto h
i:L= *_i32(a,uint32(b)+16)
e= *_i32(a,uint32(b)+12)
d=L-e
h=d+c
z= *_i32(a,uint32(b)+48)
A=0
if base.B2i32(h<24)&base.B2i32(z<=A)==A{goto t
}
E=e+d
if c!=0{goto u
}
v:R=0
*_u8(a,uint32(c+E))=uint8(R)
f:T= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+16)=T+d+c
goto j
d:F=i+d
if c!=0{goto w
}
x:S=0
*_u8(a,uint32(c+F))=uint8(S)
*_i32(a,uint32(b)+48)=B
*_i32(a,uint32(b)+12)=i
goto f
t:B=h+16
if B<=z{goto y
}
if b+24==e{goto z
}
D=h+17
if e!=0{goto A
}
Q=Fn38022(m,D)
a=m.M
n=Q
B:if n!=0{i=n
goto d
}
o= -5
goto e
y:C=e+d
if c!=0{goto C
}
D:N=0
*_u8(a,uint32(c+C))=uint8(N)
goto f
C:base.MemoryCopy(m,C,l0,c)
goto D
z:g=Fn38022(m,h+17)
a=m.M
if g==0{goto E
}
if d<=0{i=g
goto d
}
if d!=0{goto F
}
G:O=0
*_u8(a,uint32(g+d))=uint8(O)
i=g
goto d
E:o= -5
goto e
F:base.MemoryCopy(m,g,e,d)
goto G
A:P=Fn38025(m,e,D)
a=m.M
n=P
goto B
u:base.MemoryCopy(m,E,l0,c)
goto v
w:base.MemoryCopy(m,F,l0,c)
goto x
k:return b
l:base.Wasm_trap_unreachable()
for{}
b:Fn38023(m,f)
a=m.M
goto a
r:w= *_i32(a,uint32(b)+12)
if w!=0{goto H
}
I:x= *_i32(a,uint32(b)+32)
if x==0{goto a
}
Fn36136(m,x)
a=m.M
f=x
goto b
p:v= *_i32(a,uint32(b)+12)
if v==0{goto a
}
Fn36136(m,v)
a=m.M
f=v
goto b
o:J= *_i32(a,uint32(b)+40)
if J==0{goto a
}
f=J
goto b
q:s= *_i32(a,uint32(b)+12)
if s!=0{goto J
}
K:Z= *_i32(a,uint32(b)+16)
if Z!=3{goto a
}
t= *_i32(a,uint32(b)+20)
if t!=0{goto L
}
M:u= *_i32(a,uint32(b)+24)
if u==0{goto a
}
Fn36136(m,u)
a=m.M
f=u
goto b
n:k= *_i32(a,uint32(b)+48)
if k==0{goto a
}
I= *_i32(a,uint32(k))
if I==0{f=k
goto b
}
Fn38023(m,I)
a=m.M
f=k
goto b
s:q= *_i32(a,uint32(b)+12)
if q!=0{goto N
}
O:G= *_i32(a,uint32(b)+16)
if G==0{goto a
}
j=G
P:H= *_i32(a,uint32(j)+16)
r= *_i32(a,uint32(j)+12)
if r!=0{goto Q
}
R:Fn38023(m,j)
a=m.M
if H!=0{j=H
goto P
}
goto a
m:Y= *_i32(a,uint32(b)+48)
if Y==0{goto a
}
p= *_i32(a,uint32(b)+12)
if p==0{goto a
}
if p!=b+24{f=p
goto b
}
goto a
N:Fn36136(m,q)
a=m.M
Fn38023(m,q)
a=m.M
goto O
Q:Fn36136(m,r)
a=m.M
Fn38023(m,r)
a=m.M
goto R
J:Fn36136(m,s)
a=m.M
Fn38023(m,s)
a=m.M
goto K
L:Fn36136(m,t)
a=m.M
Fn38023(m,t)
a=m.M
goto M
H:Fn36136(m,w)
a=m.M
Fn38023(m,w)
a=m.M
goto I
}
func Fn36240(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,b,c int32
a= *(*int32)(unsafe.Add(d,uint32(l0)+12))
b=l2-l1
c=Fn38022(m,a+b)
d=m.M
if c==0{}else{if b!=0{base.MemoryCopy(m,c,l1,b)
}else{}
if a<=0{}else{if a==0{}else{base.MemoryFill(m,c+b,int32(0),a)
}
}
}
return c
}
func Fn36246(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,e,d int32
b=int32(*_u8(a,uint32(l1)))
if uint32((b-65)&255)<26{goto a
}
if 25<uint32((b-97)&255){d=0
goto b
}
c= -32
c: *_i64(a,uint32(l3))=4294967297
e=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(l3)+8)=c+e
d=1
b:return d
a:c=32
goto c
}
func Fn36262(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,e,f,g,h,a int32
c=0
if uint32(l1)<=127{goto b
}
if 12<uint32(l2){a=c
goto a
}
if int32(1)<<(uint(l2)%32)&4256==0{a=c
goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l0)+24))
g=m.T0[f].(func(*base.Module,int32)int32)(m,l1)
b=m.M
h=m.ExcPending
if h!=0{goto c
}
a=base.B2i32(1<g)
a:return a
b:d=1
e=int32(*(*uint16)(unsafe.Add(b,uint32(l1<<(uint(d)%32))+uint32(_consts[206]))))
return int32(uint32(e)>>(uint(l2)%32))&d
c:return 0
}
func Fn36312(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,e,f,c,b int32
if uint32(l1)<=uint32(l0){b=l1
}else{a=l1-(l1-l0)&1
e=int32(*(*uint8)(unsafe.Add(d,uint32(a)+1)))
if e&252!=220{b=a
}else{if uint32(a)<=uint32(l0+1){b=a
}else{f=int32(*(*uint8)(unsafe.Add(d,uint32(a-1))))
if f&252==216{c= -2
}else{c=0
}
b=a+c
}
}
}
return b
}
func Fn36469(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,g,d,h,i int32
if l0==0{i= *(*int32)(unsafe.Add(a,_consts[208]))
return i
}
b= *_i32(a,uint32(l0)+540)
if b==0{h= *(*int32)(unsafe.Add(a,_consts[207]))
return h
}
e= *_i32(a,uint32(b)+28)
if e==0{goto a
}
f=int32(*_u8(a,uint32(b)+32))
if f!=0{return b+32
}
a:c= *_i32(a,uint32(b)+20)
if 48<uint32(c){goto b
}
g= *_i32(a,uint32(c<<2)+uint32(_consts[207]))
d=g
c:return d
b:d=8527166
goto c
}
func Fn36470(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,a int32
var f,g int64
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+540))
if d==c{a=c
}else{f= *(*int64)(unsafe.Add(b,uint32(d)+8))
g= *(*int64)(unsafe.Add(b,uint32(l0)+112))
if f!=g{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(d)+20))
if 42<uint32(e){a=1
}else{a=base.I32_wrap_i64(int64(base.Ui64(int64(4393686499326))>>(uint(base.I64_extend_i32_u(e))%64)))
}
}
}
return a&1
}
func Fn36658(m*base.Module,l0 int32)int32{a:=m.M
var c,f,b,e,d int32
c=0
if l0==c{d=c
goto a
}
Fn36719(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
b= *_i32(a,uint32(l0)+296)
if b==0{d=c
goto a
}
e= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+296)=e
if e==0{goto c
}
d: *_i32(a,uint32(b)+12)=0
d=b
a:return d
b:return 0
c: *_i32(a,uint32(l0)+300)=0
goto d
}
func Fn36702(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,c int32
d= *_i32(a,uint32(l2)+808)
b= *_i32(a,uint32(l2)+804)
if uint32(l1)<=uint32(d-b){if l1!=0{e= *_i32(a,uint32(l2)+792)
base.MemoryCopy(m,l0,e+b,l1)
}else{}
f= *_i32(a,uint32(l2)+804)
*_i32(a,uint32(l2)+804)=f+l1
c=0
}else{c= -1
}
return c
}
func Fn36703(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,d,e,h,b,p,i,q,f,j,c,r,k,l,g,s int32
var t,u,n int32
o= *_i32(a,uint32(l2)+828)
d=o+l1
e= *_i32(a,uint32(l2)+816)
if uint32(e)<uint32(d){goto d
}
l=0
e:g=l
c:if g!=0{goto f
}
if l1!=0{goto g
}
h:u= *_i32(a,uint32(l2)+828)
*_i32(a,uint32(l2)+828)=u+l1
n=0
i:return n
d:h=e
j:b=h<<1
if 0<b{goto k
}
l:if uint32(b)<uint32(d){f=e
goto a
}
if b<=0{f=e
goto a
}
p= *_i32(a,uint32(l2)+812)
i=Fn38025(m,p,b)
a=m.M
if i==0{goto m
}
*_i32(a,uint32(l2)+816)=b
*_i32(a,uint32(l2)+812)=i
g=0
goto c
k:if uint32(b)<uint32(d){h=b
goto j
}
goto l
a:j=f
n:c=j- -8192
if 0<c{goto o
}
p:if uint32(c)<uint32(d){goto b
}
if c<=0{goto b
}
r= *_i32(a,uint32(l2)+812)
k=Fn38025(m,r,c)
a=m.M
if k==0{goto b
}
*_i32(a,uint32(l2)+816)=c
*_i32(a,uint32(l2)+812)=k
g=0
goto c
m:q= *_i32(a,uint32(l2)+816)
f=q
goto a
o:if uint32(c)<uint32(d){j=c
goto n
}
goto p
b:Fn36746(m,l2+884,9742989)
a=m.M
l= -1
goto e
f:n= -1
goto i
g:s= *_i32(a,uint32(l2)+812)
t= *_i32(a,uint32(l2)+828)
base.MemoryCopy(m,s+t,l0,l1)
goto h
}
func Fn36730(m*base.Module,l0 int32)int32{a:=m.M
var f,g,b,h,c,i,d,e int32
f=int32(*_u8(a,uint32(l0)+867))
if f==1{goto b
}
e=0
c:return e
b:g= *_i32(a,uint32(l0)+872)
b=Fn16442(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b<0{goto d
}
if b!=2147483647{d=b
goto e
}
c=8858740
f:Fn36713(m,l0,c,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= -1
e:e=d
goto c
a:return 0
d:c=8858701
goto f
}
func Fn36739(m*base.Module,l0 int32){a:=m.M
var c,b,e,d int32
c=256
b=Fn38022(m,c)
a=m.M
*_i32(a,uint32(l0))=b
if b==0{*_i32(a,uint32(l0))=26626304
d=0
}else{e=0
*_u8(a,uint32(b))=uint8(e)
d=c
}
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0)+8)=d
return
}
func Fn36746(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,h,i,j,k,l,n,c,w,o,g,p,q,r int32
var s,t,u,d,x,y,z,v,A,B int32
e=0
b=Fn37997(m,l1)
a=m.M
if l0==e{d=e
goto a
}
f= *_i32(a,uint32(l0)+8)
if f==0{d=e
goto a
}
h= *_i32(a,uint32(l0)+4)
if uint32(h^2147483647)<=uint32(b){goto b
}
k=1
l=b+h+k
if uint32(l)<=uint32(f){d=k
goto a
}
n=f
c:c=n<<1
if uint32(c)<uint32(l){n=c
goto c
}
w= *_i32(a,uint32(l0))
o=2147483647
if uint32(o)<=uint32(c){goto d
}
g=c
e:p=Fn38025(m,w,g)
a=m.M
if p!=0{goto f
}
q= *_i32(a,uint32(l0))
if q!=26626304{goto g
}
h:r=0
*_i32(a,uint32(l0)+4)=r
*_i32(a,uint32(l0))=26626304
s=r
i:t=s
u=0
j: *_i32(a,uint32(l0)+8)=t
d=u
a:if d!=0{goto k
}
l:return
b:i= *_i32(a,uint32(l0))
if i!=26626304{goto m
}
n:j=0
*_i32(a,uint32(l0)+4)=j
*_i32(a,uint32(l0))=26626304
s=j
goto i
m:Fn38023(m,i)
a=m.M
goto n
d:g=o
goto e
f: *_i32(a,uint32(l0))=p
t=g
u=1
goto j
g:Fn38023(m,q)
a=m.M
goto h
k:if b!=0{goto o
}
p:z= *_i32(a,uint32(l0)+4)
v=z+b
*_i32(a,uint32(l0)+4)=v
A= *_i32(a,uint32(l0))
B=0
*_u8(a,uint32(A+v))=uint8(B)
goto l
o:x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,x+y,l1,b)
goto p
}
func Fn36797(m*base.Module,l0 int32)int32{d:=m.M
var b,a,c int32
b=int32(*(*int8)(unsafe.Add(d,uint32(l0))))
if 0<=b{return 1
}
a=b&255
if a&224==192{return 2
}
if a&240==224{return 3
}
if a&248==240{c=4
}else{c=1
}
return c
}
func Fn36807(m*base.Module,l0 int32)int32{g:=m.M
var a,b,c,d,e,f int32
a=int32(*(*uint8)(unsafe.Add(g,uint32(l0))))
switch a-142{case 0:f=1
goto a
case 1:goto b
default:}
if base.I32_extend8_s(a)<0{goto c
}
b= -1
if a==127{goto d
}
c=1
e:if uint32(a)<32{goto f
}
d=c
g:if a!=0{goto h
}
e=0
i:f=e
a:return f
b:return 2
c:return 2
d:c=b
goto e
f:d=b
goto g
h:e=d
goto i
}
func Fn36813(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var b,e,c,a int32
b=int32(*(*int8)(unsafe.Add(d,uint32(l0))))
if 0<=b{a=1
goto a
}
if l1<2{goto b
}
if 93<uint32((b+95)&255){a= -1
goto a
}
e=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+1)))
if uint32((e+95)&255)<94{goto c
}
c= -1
d:a=c
a:return a
b:return-1
c:c=2
goto d
}
func Fn36965(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var q,r,j,b,k,d,s,l,t,u,f,g,v,w,E,F int32
var G,x,y,n,c,o,e,z,p,A,B,h,i,C,D,H int32
var I,J int32
q=9582552
r=int32(*_u8(a,uint32(l0)))
if r==0{goto c
}
j=l0+1
b=q
k=9
d=r
d:s=int32(*_u8(a,uint32(b)))
if d!=s{f=b
g=d
goto a
}
if s==0{f=b
g=d
goto a
}
if k==0{f=b
g=d
goto a
}
l=1
t=b+l
u=int32(*_u8(a,uint32(j)))
if u!=0{j=j+l
b=t
k=k-l
d=u
goto d
}
f=t
g=0
a:v=f
w=g
e:E=int32(*_u8(a,uint32(v)))
if w-E==0{goto f
}
x=9582512
y=int32(*_u8(a,uint32(l0)))
if y==0{goto g
}
n=l0+1
c=x
o=8
e=y
h:z=int32(*_u8(a,uint32(c)))
if e!=z{h=c
i=e
goto b
}
if z==0{h=c
i=e
goto b
}
if o==0{h=c
i=e
goto b
}
p=1
A=c+p
B=int32(*_u8(a,uint32(n)))
if B!=0{n=n+p
c=A
o=o-p
e=B
goto h
}
h=A
i=0
b:C=h
D=i
i:H=int32(*_u8(a,uint32(C)))
if D-H==0{goto j
}
*(*int32)(unsafe.Add(a,_consts[91]))=28
return-1
c:v=q
w=0
goto e
f:F=Fn36963(m,l0,l1,l2,2)
a=m.M
G=m.ExcPending
if G==0{return F
}
k:return 0
g:C=x
D=0
goto i
j:I=Fn36963(m,l0,l1,l2,1)
a=m.M
J=m.ExcPending
if J!=0{goto k
}
return I
}
func Fn36974(m*base.Module,l0 int32,l1 int32){var a,b,c,d,e,f int32
a=120
b=l1+a
Fn36970(m,l0,l1,b)
c=40
d=l1+c
e=80
f=l1+e
Fn36970(m,l0+c,d,f)
Fn36970(m,l0+e,f,b)
Fn36970(m,l0+a,l1,d)
return
}
func Fn37082(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
if l0==0{goto a
}
a=l0
b:b=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
switch b{case 0:goto a
default:case 9,10,13,32:goto c
}
return 0
a:return 1
c:a=a+1
goto b
}
func Fn37101(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h int32
_=g
c=m.G0
b=c-16
m.G0=b
d= *(*int32)(unsafe.Add(a,_consts[209]))
if d==0{e= *(*int32)(unsafe.Add(a,_consts[88]))
*(*int32)(unsafe.Add(a,_consts[209]))=e
}else{}
*_i32(a,uint32(b)+12)=l2
f= *(*int32)(unsafe.Add(a,_consts[209]))
g=Fn38011(m,f,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=b+16
return
}
func Fn37108(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,b,c,d,h,i int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+164)
if b==0{goto b
}
d=b
c:m.T0[d].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
e:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:c= *(*int32)(unsafe.Add(a,_consts[210]))
if c==0{goto e
}
d=c
goto c
d:return
}
func Fn37265(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,i int32
var b,c float64
if l1!=1{goto c
}
b=Fn16147(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+8)
if f!=0{goto b
}
if base.F64_ne(b,b)!=0{goto d
}
c=base.F64_abs(b)
e:g=Fn16173(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn16145(m,l0,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:return
c:Fn16139(m,l0,12)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
return
a:return
d:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto e
}
func Fn37266(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,i int32
var b,c float64
if l1!=1{goto c
}
b=Fn16147(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+8)
if f!=0{goto b
}
if base.F64_ne(b,b)!=0{goto d
}
c=base.F64_sqrt(b)
e:g=Fn16173(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn16145(m,l0,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:return
c:Fn16139(m,l0,12)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
return
a:return
d:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto e
}
func Fn37409(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,b,g,h,c,e,f int32
if l0==0{f=0
}else{a=l0
b=0
for{g= *(*int32)(unsafe.Add(d,uint32(a)+4))
if l1&768&g!=0{h=int32(*(*uint16)(unsafe.Add(d,uint32(a)+10)))
c=b+h+4
}else{c=b
}
e= *(*int32)(unsafe.Add(d,uint32(a)))
if e!=0{a=e
b=c
continue
}
break
break
}
f=c
}
return f&65535
}
func Fn37475(m*base.Module,l0 int32,l1 int32,l2 int64)int64{a:=m.M
var d,e int64
var h,f,i,b,j,k,l,g,c,n int32
d=4294967295
if uint64(d)<=uint64(l2){goto c
}
e=l2
d:h= *_i32(a,uint32(l0)+28)
f=Fn37944(m,l1,1,base.I32_wrap_i64(e),h)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+28)
j= *_i32(a,uint32(b)+68)
if j<0{goto f
}
l=Fn37920(m,b)
a=m.M
g= *_i32(a,uint32(b))
if l==0{c=g
goto b
}
Fn37921(m,b)
a=m.M
c=g
b:if int32(uint32(c)>>5)&1==0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[91]))
if l0!=0{goto g
}
h:return-1
a:return base.I64_extend_i32_u(f)
c:e=d
goto d
e:return 0
f:k= *_i32(a,uint32(b))
c=k
goto b
g: *_i32(a,uint32(l0)+4)=n
*_i32(a,uint32(l0))=5
goto h
}
func Fn37503(m*base.Module,l0 int32,l1 int32)int64{c:=m.M
var g,d,a,e int32
var b,f int64
g=m.G0
d=g-16
*(*int32)(unsafe.Add(c,uint32(d)+12))=l1
a=l1
b=int64(1)<<(uint(base.I64_extend_i32_u(l0))%64)
for{e=a+4
*(*int32)(unsafe.Add(c,uint32(d)+12))=e
f=int64(*(*int32)(unsafe.Add(c,uint32(a))))
if 0<=f{a=e
b=b|int64(1)<<(uint(f)%64)
continue
}
break
break
}
return b
}
func Fn37532(m*base.Module,l0 int32,l1 int32,l2 int64)int64{a:=m.M
var b,g,h,i,j,k,l,n,c,o,p,q,e,d,r int32
var f int64
b= *_i32(a,uint32(l0)+164)
g= *_i32(a,uint32(b)+68)
if 0<=g{goto c
}
j= *_i32(a,uint32(b))
*_i32(a,uint32(b))=j& -49
a:k= *_i32(a,uint32(l0)+164)
l=Fn37951(m,l1,1,base.I32_wrap_i64(l2),k)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
if base.I64_extend_i32_u(l)==l2{goto e
}
f:r= *(*int32)(unsafe.Add(a,_consts[91]))
if l0!=0{goto g
}
h:f= -1
i:return f
c:h=Fn37920(m,b)
a=m.M
i= *_i32(a,uint32(b))
*_i32(a,uint32(b))=i& -49
if h==0{goto a
}
Fn37921(m,b)
a=m.M
goto a
d:return 0
e:c= *_i32(a,uint32(l0)+164)
o= *_i32(a,uint32(c)+68)
if o<0{goto j
}
q=Fn37920(m,c)
a=m.M
e= *_i32(a,uint32(c))
if q==0{d=e
goto b
}
Fn37921(m,c)
a=m.M
d=e
b:if int32(uint32(d)>>5)&1==0{f=l2
goto i
}
goto f
j:p= *_i32(a,uint32(c))
d=p
goto b
g: *_i32(a,uint32(l0)+4)=r
*_i32(a,uint32(l0))=6
goto h
}
func Fn37542(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l1==0{goto a
}
b= *_i32(a,uint32(l1)+4)
if b==0{goto a
}
f= *_i32(a,uint32(l1)+8)
m.T0[b].(func(*base.Module,int32,int32))(m,f,l0)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
d:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
a:Fn38023(m,l0)
a=m.M
goto d
c:return
}
func Fn37644(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,c,d,e,f,g,h int64
var i,u,j,k,l,n,o,p,q,r,s,b int32
t= *_i64(a,uint32(l1))
if 4611686018427387903<uint64(t){b=11
goto a
}
i=Fn37643(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if i!=0{b=i
goto a
}
j= *_i32(a,uint32(l0))
c= *_i64(a,uint32(l1))
k=0
if 0<=c{goto c
}
o=k
d:f=base.I64_extend_i32_u(j)
p=0
if 0<=f{goto e
}
s=p
f: *_i32(a,uint32(l0))=j+o+s
b=0
a:return b
b:return 0
c:d=c
l=k
g:n=l+1
e=int64(uint64(d)>>7)
if e!=0{d=e
l=n
goto g
}
o=n
goto d
e:g=f
q=p
h:r=q+1
h=int64(uint64(g)>>7)
if h!=0{g=h
q=r
goto h
}
s=r
goto f
}
func Fn37672(m*base.Module,l0 int32)int64{c:=m.M
var b,a int64
var d,e,f,g int32
b= -1
d= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if 4<uint32(d){a=b
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if 4<uint32(e){a=b
}else{if 4<uint32(d+e){a=b
}else{f= *(*int32)(unsafe.Add(c,uint32(l0)+20))
if 4<uint32(f){a=b
}else{g= *(*int32)(unsafe.Add(c,uint32(l0)))
a=base.I64_extend_i32_u(g)+4784+28352
}
}
}
}
return a
}
func Fn37719(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a,e,f,g,h int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
e= *(*int32)(unsafe.Add(b,uint32(c)+4))
f=Fn18464(m,e,l1,a+12,20)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return base.B2i32(f==1)&base.B2i32(h==20)
}
func Fn37720(m*base.Module,l0 int32){a:=m.M
var e,f,b,c,g,d,h int32
if l0!=0{goto c
}
d:return
c:e= *_i32(a,uint32(l0))
Fn37715(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto e
}
f:Fn38023(m,l0)
a=m.M
goto d
a:return
e:c= *_i32(a,uint32(b)+4)
if c!=0{goto g
}
h:d= *_i32(a,uint32(b))
if d!=0{goto i
}
b:Fn38023(m,b)
a=m.M
goto f
g:Fn18459(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto h
i:Fn18470(m,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn37737(m*base.Module,l0 int32)int64{b:=m.M
var e,a,f int32
var c,g,d int64
_=f
e=m.G0
a=e-16
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
c=1000000000
f=Fn37745(m,0,c,a+8)
b=m.M
g= *(*int64)(unsafe.Add(b,uint32(a)+8))
d=base.I64_div_u_s(g,c)
if l0!=0{*(*int64)(unsafe.Add(b,uint32(l0)))=d
}else{}
m.G0=a+16
return d
}
func Fn37789(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b= *(*int32)(unsafe.Add(a,_consts[211]))
if b==0{c=28255024
*(*int32)(unsafe.Add(a,_consts[211]))=c
d=c
}else{d=b
}
if uint32(l0)<=76{e=l0
}else{e=0
}
f=int32(*_u16(a,uint32(e<<1)+uint32(_consts[212])))
g= *_i32(a,uint32(d)+20)
h=Fn37851(m,f+26781896,g)
a=m.M
return h
}
func Fn37799(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e int32
var b int64
d=m.G0
c=d-32
b=0
*_i64(a,uint32(c)+8)=b
*_i64(a,uint32(l0))=b
*_i64(a,uint32(c)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(c)+24)=b
*_i64(a,uint32(l0)+16)=b
if l1!=0{e= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=e
}else{}
return
}
func Fn37956(m*base.Module,l0 int32){a:=m.M
var y,z,A,B,j,b,k,n,o,g,p,q,d,r,l,s int32
var c,C,e,t,D,E,F,G,u,H,I,J,h,v,i,K int32
var L,w,f,x,N,O int32
_=I
y= *_i32(a,uint32(l0)+68)
if 0<=y{goto d
}
Fn37946(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
O= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=O& -33
e:return
d:z= *_i32(a,uint32(l0)+68)
A=28255056
B= *(*int32)(unsafe.Add(a,_consts[213]))
if B!=A{goto f
}
g:j= *(*int32)(unsafe.Add(a,_consts[214]))
if z&-1073741825==j{i=0
goto b
}
b=l0+68
k= *_i32(a,uint32(b))
if k!=0{goto h
}
n=j
i: *_i32(a,uint32(b))=n
o=1
if k==0{i=o
goto b
}
g= *_i32(a,uint32(b))
p=j|1073741824
if g!=0{goto j
}
q=p
k: *_i32(a,uint32(b))=q
if g==0{i=o
goto b
}
d=g
l:if d&1073741824==0{goto m
}
c=d
n:C=m.G0
e=C-16
m.G0=e
t= -100
o:D= *_i32(a,uint32(b))
if D!=c{goto a
}
*_i32(a,uint32(e)+12)=0
E= *_i32(a,uint32(b))
if E!=c{goto a
}
*_i32(a,uint32(e)+12)=0
F= *_i32(a,uint32(b))
if F!=c{goto a
}
*_i32(a,uint32(e)+12)=0
G= *_i32(a,uint32(b))
if G!=c{goto a
}
*_i32(a,uint32(e)+12)=0
u=t+4
if u!=0{t=u
goto o
}
H= *_i32(a,uint32(b))
if H!=c{goto a
}
p:I=Fn38010(m,b,c,0)
a=m.M
J= *_i32(a,uint32(b))
if J==c{goto p
}
a:m.G0=e+16
q:h= *_i32(a,uint32(b))
if h!=0{goto r
}
v=p
s: *_i32(a,uint32(b))=v
if h!=0{d=h
goto l
}
i=1
b:Fn37946(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
L= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=L& -33
if i==0{goto e
}
w=l0+68
t:f= *_i32(a,uint32(w))
if f!=f{goto u
}
x=0
v: *_i32(a,uint32(w))=x
if f!=f{goto t
}
return
f:Fn37797(m)
a=m.M
goto g
h:n=k
goto i
j:q=g
goto k
m:r=d|1073741824
l= *_i32(a,uint32(b))
if d==l{goto w
}
s=l
x: *_i32(a,uint32(b))=s
if d!=l{goto q
}
c=r
goto n
w:s=r
goto x
r:v=h
goto s
c:return
u:x=f
goto v
}
func Fn37975(m*base.Module,l0 int32,l1 int64){a:=m.M
var e,b,c,d int32
*_i64(a,uint32(l0)+96)=l1
e= *_i32(a,uint32(l0)+40)
b= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(e-b)
c= *_i32(a,uint32(l0)+8)
if l1==0{d=c
}else{if base.I64_extend_i32_s(c-b)<=l1{d=c
}else{d=b+base.I32_wrap_i64(l1)
}
}
*_i32(a,uint32(l0)+92)=d
return
}
func Fn37983(m*base.Module,l0 int32,l1 int32,l2 int32)int32{j:=m.M
var a,b,c,f,g,h,d,i,e int32
a=0
if l2==a{e=a
goto a
}
b=l0
c=l1
f=l2
b:g=int32(*(*uint8)(unsafe.Add(j,uint32(b))))
h=int32(*(*uint8)(unsafe.Add(j,uint32(c))))
if g==h{goto c
}
e=g-h
a:return e
c:d=1
i=f-d
if i!=0{b=b+d
c=c+d
f=i
goto b
}
e=a
goto a
}
func Fn37984(m*base.Module,l0 int32,l1 int32,l2 int32)int32{f:=m.M
var b,a,e,d,c int32
b=0
if l2==b{c=b
goto a
}
a=l2
b:e=int32(*(*uint8)(unsafe.Add(f,uint32(a+(l0-1)))))
if l1&255!=e{goto c
}
c=l0+a-1
a:return c
c:d=a-1
if d!=0{a=d
goto b
}
c=b
goto a
}
func Fn38020(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
if l0==0{goto b
}
a=16
b=int32(uint32(l0)>>(uint(a)%32))
if l0-b<<(uint(a)%32)!=0{goto a
}
if l0<0{goto a
}
c=base.MemoryGrow(m,b)
d=m.M
if c== -1{goto c
}
return c<<16
b:return base.MemorySize(m)<<16
a:base.Wasm_trap_unreachable()
for{}
c: *(*int32)(unsafe.Add(d,_consts[91]))=48
return-1
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
