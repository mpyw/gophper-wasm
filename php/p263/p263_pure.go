//go:build !arm64 && !amd64

package p263
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p262"
"unsafe"
)
func Fn140(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,c,g,h,i,j,k,l int32
var n int64
_,_=h,k
d=m.G0
b=d-16
m.G0=b
e=Fn13540(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l1))=1
c=Fn13279(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+8)=4
n=int64(*_i32(a,uint32(l0-20)))
*_i64(a,uint32(b))=n
h=Fn13293(m,c,8916319,13,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn252(m,l0-24,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn13293(m,c,8926112,8,b)
a=m.M
l=m.ExcPending
if l==0{m.G0=b+16
return c
}
a:return 0
}
func Fn144(m*base.Module,l0 int32){a:=m.M
var c,b,d,f,e,g,h,i,j int32
c=l0-4
b= *_i32(a,uint32(c))
if b!=0{goto c
}
d:h= *_i32(a,uint32(l0-16))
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
c:d= *_i32(a,uint32(b)+4)
if d&64!=0{goto b
}
f= *_i32(a,uint32(b))
e=f-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
if d&128!=0{goto e
}
Fn11415(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b: *_i32(a,uint32(c))=0
goto d
e:Fn38023(m,b)
a=m.M
goto b
a:return
}
func Fn210(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,c,i,j,k,l,n,o,p int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
if g!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=c-8
i= *_i32(a,uint32(c)+20)
j= *_i32(a,uint32(i)+56)
k=m.T0[j].(func(*base.Module,int32)int32)(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn202(m,b+12,k)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto b
}
*_i32(a,uint32(b))=8931646
Fn13876(m,0,8520525,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn211(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,c,i,j,k,l,n,o,p int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
if g!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=c-8
i= *_i32(a,uint32(c)+20)
j= *_i32(a,uint32(i)+56)
k=m.T0[j].(func(*base.Module,int32)int32)(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn202(m,b+12,k)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto b
}
*_i32(a,uint32(b))=8950693
Fn13876(m,0,8520525,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{goto b
}
a:return
}
func Fn356(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,c,d,u,e,f,g,h,i,j,k,q,v,r,w,s int32
var l,t,b,n,o int32
p= *_i32(a,uint32(l1)+4)
if p!=0{goto c
}
d:return 0
c:c=0
d=p-1
e:u= *_i32(a,uint32(l1)+8)
e=int32(uint32(c+d)>>1)
f= *_i32(a,uint32(u+e<<3))
g=Fn37997(m,l0)
a=m.M
h=Fn37997(m,f)
a=m.M
if l0==f{goto f
}
if uint32(g)<uint32(h){goto g
}
i=h
h:if i==0{goto a
}
j=l0
k=f
q=i
i:v=int32(*_u8(a,uint32(j)))
r=int32(*_u8(a,uint32(v)+uint32(_consts[0])))
w=int32(*_u8(a,uint32(k)))
s=int32(*_u8(a,uint32(w)+uint32(_consts[0])))
if r==s{goto j
}
b=r-s
b:if b<0{goto k
}
if b==0{goto l
}
n=e+1
o=d
m:if n<=o{c=n
d=o
goto e
}
goto d
f:b=0
goto b
a:b=g-h
goto b
g:i=g
goto h
j:l=1
t=q-l
if t!=0{j=j+l
k=k+l
q=t
goto i
}
goto a
k:n=c
o=e-1
goto m
l:return 1
}
func Fn494(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,b,j,c,f,k,d,l,g,n,o,p,q,e,h,r int32
var s,t,u int32
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=l3
if l1==1{goto c
}
t= *_i32(a,uint32(b)+12)
Fn10896(m,0,2,l2,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d:m.G0=b+16
return
c:j= *(*int32)(unsafe.Add(a,_consts[1]))
c= *(*int32)(unsafe.Add(a,_consts[2]))
f= *_i32(a,uint32(c)+12)
k=int32(*_u8(a,uint32(f)))
if k!=1{goto e
}
h=f
f:r= *_i32(a,uint32(b)+12)
Fn11512(m,j,h,l0,l2,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
e:d= *_i32(a,uint32(c)+12)
l=int32(*_u8(a,uint32(d)))
if l==1{e=d
goto b
}
g= *_i32(a,uint32(c))
n=int32(*_u8(a,uint32(g)+24))
if n&252!=204{e=d
goto b
}
o= *(*int32)(unsafe.Add(a,_consts[3]))
p= *_i32(a,uint32(g)+16)
q= *_i32(a,uint32(o+p<<2))
e=q
b:h=e
goto f
a:return
}
func Fn601(m*base.Module,l0 int32)int32{a:=m.M
var d,h,b,i,j,e,k,f,l,n,g,o,c int32
d=0
h=m.G0
b=h-16
m.G0=b
i= *(*int32)(unsafe.Add(a,_consts[4]))
j= *(*int32)(unsafe.Add(a,_consts[5]))
e=Fn20027(m,i,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+12)=e
if e==0{c=d
goto b
}
f=0
l=Fn19140(m,l0,b+12,f,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g= *_i32(a,uint32(b)+12)
if l!=0{goto c
}
Fn20024(m,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=d
b:m.G0=b+16
return c
a:return 0
c:c=g
goto b
}
func Fn748(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,c,d,g,h,i,j int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-68))
if c==0{goto c
}
h=int32(*_u8(a,uint32(b-72)))
if h==1{goto d
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
c:d=0
Fn13876(m,d,9048417,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
d:i=Fn23098(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(i)
return
}
func Fn776(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,i,j,d,k,c,e,l,n,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(b-12))
if i!=0{goto c
}
d:d=0
Fn13876(m,d,9048417,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
e:c= *_i32(a,uint32(b-16))
if c==0{goto f
}
if c==0{goto g
}
n=int32(*_u16(a,uint32(c)+152))
f=int32(uint32(n)>>6)&1
h:if f!=0{goto i
}
*_i32(a,uint32(l1)+8)=2
return
c:j=int32(*_u8(a,uint32(b-8)))
if j!=0{goto e
}
goto d
f:e=0
Fn13876(m,e,9048257,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
g:f=1
goto h
i: *_i32(a,uint32(l1)+8)=3
return
}
func Fn777(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,i,j,d,k,c,e,l,n,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(b-12))
if i!=0{goto c
}
d:d=0
Fn13876(m,d,9048417,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
e:c= *_i32(a,uint32(b-16))
if c==0{goto f
}
if c==0{goto g
}
n=int32(*_u8(a,uint32(c)+151))
f=base.B2i32(n==2)
h:if f!=0{goto i
}
*_i32(a,uint32(l1)+8)=2
return
c:j=int32(*_u8(a,uint32(b-8)))
if j!=0{goto e
}
goto d
f:e=0
Fn13876(m,e,9048257,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
g:f=0
goto h
i: *_i32(a,uint32(l1)+8)=3
return
}
func Fn778(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,i,j,d,k,c,e,l,n,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(b-12))
if i!=0{goto c
}
d:d=0
Fn13876(m,d,9048417,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
e:c= *_i32(a,uint32(b-16))
if c==0{goto f
}
if c==0{goto g
}
n=int32(*_u16(a,uint32(c)+152))
f=int32(uint32(n)>>2)&3
h: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(f)
return
c:j=int32(*_u8(a,uint32(b-8)))
if j!=0{goto e
}
goto d
f:e=0
Fn13876(m,e,9048257,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
g:f=0
goto h
}
func Fn805(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,c,h,i,j,k,l int32
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(b)+8)
if uint32(e)<=uint32(d+l2){f=int32(*_u16(a,uint32(l0)+80))
g=f|8
*_u16(a,uint32(l0)+80)=uint16(g)
c=e-d
}else{c=l2
}
if c==0{return 0
}
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(b)+4)
j=Fn23064(m,h,l1,c,i,15578)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
if j!=0{return-1
}
l= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=l+c
return c
}
func Fn900(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,b,f,g,h,d int32
var c float64
e=m.G0
b=e-16
m.G0=b
c=Fn13787(m,l1+20,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if base.F64_lt(c,float64(0))|base.F64_gt(c,float64(100))!=0{goto b
}
*(*float64)(unsafe.Add(a,_consts[6]))=c
d=0
c:m.G0=b+16
return d
a:return 0
b:g= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=g+20
Fn10898(m,0,16,9433397,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d= -1
goto c
}
func Fn1063(m*base.Module,l0 int32)int32{a:=m.M
var e,j,k,l,f,n,c,d,g,h,i,b int32
e=1
j= *(*int32)(unsafe.Add(a,_consts[7]))
if l0==j{b=e
goto a
}
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+4)
f=k+l
if f==0{b=e
goto a
}
n= *_i32(a,uint32(l0)+8)
c=n
d=f-1
b:g=int32(*_u8(a,uint32(c)))
h=base.B2i32(g==0)
if g!=0{b=h
goto a
}
i=1
if d!=0{c=c+i
d=d-i
goto b
}
b=h
a:return b
}
func Fn1109(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c,d,e,f,g,h,n,i,o,j,k,l int32
a=0
if 18446744073709546503<=uint64(l0-2380953){c=2
d=base.I32_wrap_i64(l0)<<(uint(c)%32)+823
e=65535
f=1461
g=base.I32_div_u_s(d&e,f)
h=(d-g*f)&e
n=base.I32_div_u_s(h,int32(120))
i=1
o=base.I32_rem_u_s(int32(uint32(h)>>(uint(c)%32)),int32(30))
j=o+i
k=g
l=n+i
}else{j=a
k=a
l=a
}
*(*int32)(unsafe.Add(b,uint32(l1)))=k
*(*int32)(unsafe.Add(b,uint32(l2)))=l
*(*int32)(unsafe.Add(b,uint32(l3)))=j
return
}
func Fn1188(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,h,b,c,i,e,f,j,k,l,n,g int32
_=l
d= *_i32(a,uint32(l3)+4)
if d==0{goto b
}
e=d
c:f=Fn11211(m,e,l0,l1*l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if 0<=f{g=f
goto d
}
k= *_i32(a,uint32(l3)+4)
l=Fn11207(m,k,3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l3)+4)=0
e:g=268435456
d:return g
b:h= *_i32(a,uint32(l3))
b=0
c=Fn11241(m,h+20,9137603,b,b,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l3)+4)=c
if c==0{goto e
}
e=c
goto c
a:return 0
}
func Fn1207(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,d,S,l,T,p,h,n,U,q,V,W,r,i,s int32
var X,f,g,t,Y,o,u,v,Z,w,aa,x,y,z,j,A int32
var k,B,C,D,E,F,G,b,c,H,I,J,K,L,N,O int32
var P int32
var e,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+104)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
e=0
*_i64(a,uint32(d)+48)=e
*_i64(a,uint32(d)+40)=e
*_i64(a,uint32(d)+32)=e
*_i64(a,uint32(d)+24)=e
*_i64(a,uint32(d)+16)=e
*_i64(a,uint32(d)+8)=e
*_i64(a,uint32(d))=e
l=d+56
Fn13598(m,l,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(l)+24)=p
h= *_i32(a,uint32(l0)+24)
if h==p{goto a
}
n=d+88
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[8]))
W= *_i32(a,uint32(V+q))
r=W
d:i= *_i32(a,uint32(r))
s=i+h<<4
X=int32(*_u8(a,uint32(l0)))
if X!=1{goto e
}
z=h&3
if z!=0{goto f
}
F=n
G=i
g:if uint32((h-1)&268435455)<3{goto a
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
a:return l
b:return 0
c:r=l0+32
goto d
e:f=n
g=i
i:t=4
Y= *_i32(a,uint32(g+t))
o= *_i32(a,uint32(g))
u=8
v= *_i32(a,uint32(g+u))
*_i32(a,uint32(f+u))=v
*_i32(a,uint32(f+t))=Y
*_i32(a,uint32(f))=o
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(g+w))
*_i32(a,uint32(f+w))=aa
x=16
y=g+x
if y!=s{f=f+x
g=y
goto i
}
goto a
j:Z= *_i32(a,uint32(o))
*_i32(a,uint32(o))=Z+1
goto k
f:j=n
A=z
k=i
l:ab= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=ab
ac= *_i64(a,uint32(k))
*_i64(a,uint32(j))=ac
B=16
C=j+B
D=k+B
E=A-1
if E!=0{j=C
A=E
k=D
goto l
}
F=C
G=D
goto g
}
func Fn1310(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,c,d,j,k,l,e,n,o,f int32
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c-16))
if d==0{goto c
}
e=2
n= *_i32(a,uint32(d))
o= *_i32(a,uint32(n)+40)
if o==e{goto d
}
f=e
e: *_i32(a,uint32(l1)+8)=f
a:m.G0=b+16
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto a
}
f:return
c:j= *_i32(a,uint32(c)+16)
k= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b))=k
Fn13876(m,0,9202913,b)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
goto a
d:f=3
goto e
}
func Fn1558(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,f,d,k,e,l,n,g,o,h,i,j,p int32
_=l
b=Fn37997(m,l1)
a=m.M
c= *_i32(a,uint32(l0))
if c!=0{goto a
}
e=b
b:l=Fn13743(m,l0,e,0)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
g= *_i32(a,uint32(l0))
o= *_i32(a,uint32(g)+16)
h=e
i=g
j=o
d:if b!=0{goto e
}
f:p= *_i32(a,uint32(l0))
*_i32(a,uint32(p)+16)=h
return 0
a:f= *_i32(a,uint32(c)+16)
d=f+b
k= *_i32(a,uint32(l0)+4)
if uint32(d)<uint32(k){h=d
i=c
j=f
goto d
}
e=d
goto b
c:return 0
e:base.MemoryCopy(m,i+j+20,l1,b)
goto f
}
func Fn1595(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,j,b,k,l,e,f,i,n,g,o,c,p,q int32
d=0
if l0==d{b=d
goto a
}
h= *_i32(a,uint32(l0))
if h==0{b=d
goto a
}
j= *_i32(a,uint32(h))
b=j
a:if b==0{goto d
}
l= *_i32(a,uint32(b)+4)
if l==18{goto e
}
o= *_i32(a,uint32(b)+20)
c=o
f:if c==0{goto b
}
p= *_i32(a,uint32(c)+4)
if p==1{goto g
}
b: *_i32(a,uint32(l1)+8)=1
return 0
d:Fn1428(m,11,1)
a=m.M
k=m.ExcPending
if k==0{return-1
}
h:return 0
g:Fn1735(m,c,l1,l0)
a=m.M
q=m.ExcPending
if q!=0{goto h
}
return 0
e:e= *_i32(a,uint32(l0-8))
if e==0{goto b
}
f=0
if e==f{g=f
goto c
}
i= *_i32(a,uint32(e))
if i==0{g=f
goto c
}
n= *_i32(a,uint32(i))
g=n
c:c=g
goto f
}
func Fn1676(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var f,h,i,k,c,d,j,e,b,l,n int32
var g int64
f=0
h= *_i32(a,uint32(l0))
if h==f{c=f
goto c
}
i= *_i32(a,uint32(h))
if i==0{c=f
goto c
}
k= *_i32(a,uint32(i))
c=k
c:if l1<0{goto a
}
if c==0{goto a
}
d= *_i32(a,uint32(c)+44)
if l1==0{b=d
goto b
}
if d==0{b=d
goto b
}
g=l1
j=d
d:e= *_i32(a,uint32(j)+24)
if uint64(g)<2{b=e
goto b
}
if e!=0{g=g-1
j=e
goto d
}
b=e
b:if b==0{goto a
}
l= *_i32(a,uint32(l0))
Fn1735(m,b,l2,l)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
return
a: *_i32(a,uint32(l2)+8)=1
return
e:return
}
func Fn1806(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,e,f,p,q,r,c,g,s,h,d,t,i int32
var j,k int32
l=m.G0
b=l-16
m.G0=b
n= *_i32(a,uint32(l0)+28)
if n!=0{goto c
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-16))
if f==0{goto d
}
c= *_i32(a,uint32(f))
if c==0{goto a
}
g=1
s= *_i32(a,uint32(c)+4)
if uint32(g)<uint32(s-3){goto a
}
h= *_i32(a,uint32(c)+40)
if h==0{i=g
goto e
}
d=h
f:t=int32(*_u8(a,uint32(d)))
switch t{case 0:goto g
default:case 9,10,13,32:goto h
}
a:i=0
e:j=i
i:if j!=0{goto j
}
k=2
k: *_i32(a,uint32(l1)+8)=k
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{goto b
}
l:return
d:p= *_i32(a,uint32(e)+16)
q= *_i32(a,uint32(p)+4)
*_i32(a,uint32(b))=q
Fn13876(m,0,9202913,b)
a=m.M
r=m.ExcPending
if r!=0{goto l
}
goto b
g:j=1
goto i
h:d=d+1
goto f
j:k=3
goto k
}
func Fn1810(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,c,f,g,h,i,j,k,l,d int32
var n int64
e=m.G0
b=e-16
m.G0=b
if l1==0{goto c
}
n=Fn1811(m,l1,b+15)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=int32(*_u8(a,uint32(b)+15))
if h==1{goto d
}
Fn1812(m,l0-80,l3,n)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=l3
b:m.G0=b+16
return d
c:c=0
Fn13876(m,c,8461157,c)
a=m.M
f=m.ExcPending
if f==0{d=c
goto b
}
a:return 0
d:i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i)+4)
Fn13877(m,j,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=0
goto b
}
func Fn2010(m*base.Module,l0 int32)int32{a:=m.M
var f,g,c,h,i,b,j,d,e,k,l,n int32
f=Fn1982(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[9]))
h= *_i32(a,uint32(c)+24)
i= *_i32(a,uint32(c)+16)
b=Fn11462(m,(h-int32(uint32(i^-1)>>30)&1)<<4+128)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=80
base.MemoryFill(m,b,int32(0),d)
e=b+d
k= *(*int32)(unsafe.Add(a,_consts[9]))
Fn13598(m,e,k)
a=m.M
l=m.ExcPending
if l==0{n=0
*_u8(a,uint32(b)+76)=uint8(n)
*_i32(a,uint32(b))=f
*_i32(a,uint32(b)+100)=27975048
return e
}
a:return 0
}
func Fn2070(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l1)+16)
switch b-3{case 0:goto c
default:case 2:goto d
}
a:return
b:g= *_i32(a,uint32(l0)+16)
Fn11632(m,g,l0,l1+20,b)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
goto a
d:e= *_i32(a,uint32(l1)+20)
f=int32(*_u8(a,uint32(l1+24)))
if e^1970037110|(f^101)!=0{goto a
}
goto b
c:c=int32(*_u16(a,uint32(l1)+20))
d=int32(*_u8(a,uint32(l1+22)))
if c^25963|(d^121)==0{goto b
}
goto a
e:return
}
func Fn2076(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+12)=0
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
e=Fn11538(m,d,8391137,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
g= *_i32(a,uint32(b)+12)
if g==0{goto b
}
h= *_i32(a,uint32(l0)+16)
Fn1922(m,h-8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j-8))
l= *_i32(a,uint32(b)+12)
Fn1933(m,k,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b:m.G0=b+16
return
a:return
}
func Fn2113(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+12)=0
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
e=Fn11538(m,d,8391137,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
g= *_i32(a,uint32(b)+12)
if g==0{goto b
}
h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h-8))
Fn1973(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k-8))
n= *_i32(a,uint32(b)+12)
Fn1963(m,l,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+16
return
a:return
}
func Fn2144(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+12)=0
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
e=Fn11538(m,d,8391137,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
g= *_i32(a,uint32(b)+12)
if g==0{goto b
}
h= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(h-8))
Fn1973(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k-8))
n= *_i32(a,uint32(b)+12)
Fn1980(m,l,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:m.G0=b+16
return
a:return
}
func Fn2151(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,i,j,k,c,l,n,o,p,d int32
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=0
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
g=Fn11538(m,f,8391991,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i-8))
k= *_i32(a,uint32(j))
c= *_i32(a,uint32(b)+12)
l=Fn1942(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn1943(m,k,c,l)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto d
}
d=2
e: *_i32(a,uint32(l1)+8)=d
goto c
d:d=3
goto e
}
func Fn2180(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,e,a,f,g,h,d,i,j,k,l int32
c=0
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
f= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+8
g=Fn11538(m,f,8391203,a)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!= -1{goto c
}
b:m.G0=a+16
return
a:return
c:d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
i= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn2004(m,d,i)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(b,uint32(a)+8))
Fn2005(m,d,k)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn2268(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,c,i,g,d,h int32
e=0
*_i32(a,uint32(l3))=e
if l1==e{goto c
}
b=l0
f=l1
d:c=int32(*_u8(a,uint32(b)))
if 159<uint32(c){goto a
}
i=int32(*_u8(a,uint32(c)+uint32(_consts[10])))
if i==1{goto a
}
return 0
c:return 1
b:return 1
a:g= *_i32(a,uint32(l3))
d=1
*_i32(a,uint32(l3))=g+d
*_i32(a,uint32(l2+g<<2))=c
h=f-d
if h!=0{b=b+d
f=h
goto d
}
goto b
goto b
}
func Fn2312(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,c,d,f,g,h,i int32
_=h
e=m.G0
a=e-16
m.G0=a
c=1
d=int32(uint32(l1)>>3)&266338304|(int32(uint32(l1)>>2)&2080768|(int32(uint32(l1)>>(uint(c)%32))&16256|l1&127))
f=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+40)))
if f&c!=0{goto a
}
b:m.G0=a+16
return d
a: *(*int32)(unsafe.Add(b,uint32(a)))=d
g= *(*int32)(unsafe.Add(b,_consts[11]))
h=Fn37939(m,g,9724164,a)
b=m.M
i=m.ExcPending
if i==0{goto b
}
return 0
}
func Fn2340(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,j,g,k,h,c,d,i,q,r,l,n,o,e,f,s int32
var t,u,v,p int32
var w int64
b= -252
c:j= *_i32(a,uint32(b)+uint32(_consts[12]))
g=0
k=int32(*_u8(a,uint32(l1+20)))
if k==g{e=j
f=g
goto a
}
h=l1+21
c=j
d=k
d:i=int32(*_u8(a,uint32(c)))
if i==0{goto e
}
if d==i{goto b
}
q=Fn37838(m,d)
a=m.M
r=Fn37838(m,i)
a=m.M
if q==r{goto b
}
e=c
f=d
a:s=Fn37838(m,f)
a=m.M
t=int32(*_u8(a,uint32(e)))
u=Fn37838(m,t)
a=m.M
if s-u==0{goto f
}
p=b+12
if p!=0{b=p
goto c
}
*(*int64)(unsafe.Add(a,_consts[13]))=516
g:return 0
h:e=n
f=g
goto a
e:e=c
f=d
goto a
b:l=1
n=c+l
o=int32(*_u8(a,uint32(h)))
if o!=0{h=h+l
c=n
d=o
goto d
}
goto h
f:w=int64(*_i32(a,uint32(b)+uint32(_consts[14])))
*(*int64)(unsafe.Add(a,_consts[13]))=w
if b== -84{goto g
}
Fn13870(m,8192,9043181,0)
a=m.M
v=m.ExcPending
if v==0{return 0
}
return 0
}
func Fn2552(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,c int32
d=m.G0
b=d-16
m.G0=b
e= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=b+12
f=Fn11538(m,1,9242667,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:h= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(h))
j= *_i32(a,uint32(i-8))
k=Fn2582(m,j,21252608,float32(16),float32(0))
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==1{goto d
}
c=2
e: *_i32(a,uint32(l1)+8)=c
goto c
d:c=3
goto e
}
func Fn2554(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,c int32
d=m.G0
b=d-16
m.G0=b
e= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=b+12
f=Fn11538(m,1,9242667,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c:m.G0=b+16
return
a:return
b:h= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(h))
j= *_i32(a,uint32(i-8))
k=Fn2582(m,j,21252656,float32(1),float32(0))
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==1{goto d
}
c=2
e: *_i32(a,uint32(l1)+8)=c
goto c
d:c=3
goto e
}
func Fn2605(m*base.Module,l0 float64,l1 float64)float64{var b,a,c,d float64
b=float64(0)
if base.F64_lt(l0,b)!=0{a=base.F64_neg(l0)
}else{a=l0
}
if base.F64_lt(a,float64(0.5))!=0{return base.F64_sub(float64(0.75),base.F64_mul(a,a))
}
if base.F64_lt(a,float64(1.5))!=0{c=base.F64_add(a,float64(-1.5))
d=base.F64_mul(base.F64_mul(c,c),float64(0.5))
}else{d=b
}
return d
}
func Fn2647(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1)+8)
m.T0[e].(func(*base.Module,int32,int32))(m,l1,int32(uint32(l0)>>24))
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l1)+8)
m.T0[g].(func(*base.Module,int32,int32))(m,l1,int32(uint32(l0)>>16)&255)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l1)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,l1,int32(uint32(l0)>>8)&255)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l1)+8)
m.T0[k].(func(*base.Module,int32,int32))(m,l1,l0&255)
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
func Fn2661(m*base.Module,l0 int32){a:=m.M
var f,g,h,b,c,i,d,j,k,l,e,n,o,p int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(b)+4)
if c==4096{goto a
}
i= *_i32(a,uint32(b)+24)
d=4096-c
j= *_i32(a,uint32(b)+20)
k=Fn2654(m,i,d,j)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k==d{goto a
}
e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+20)=37
n= *_i32(a,uint32(e))
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
}
func Fn2662(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(b)+24)
h= *_i32(a,uint32(b)+20)
i=Fn2654(m,g,4096,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=4096{goto d
}
b: *_i32(a,uint32(b)+4)=4096
n= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b))=n
o=m.G0
m.G0=o+32
return 1
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:c= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+20)=37
k= *_i32(a,uint32(c))
m.T0[k].(func(*base.Module,int32))(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn2968(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
var h,i,j,k int64
Fn2969(m,l1)
a=m.M
b=0
c=8
for{d=l0+b
e=l1+b&-8
h= *_i64(a,uint32(e))
i=int64(uint64(h)>>(uint(base.I64_extend_i32_u((c-8)&48))%64))
*_u8(a,uint32(d))=uint8(i)
j= *_i64(a,uint32(e))
k=int64(uint64(j)>>(uint(base.I64_extend_i32_u(c&56))%64))
*_u8(a,uint32(d+1))=uint8(k)
f=16
g=b+2
if g!=f{b=g
c=c+f
continue
}
break
break
}
base.MemoryFill(m,l1,int32(0),int32(104))
return
}
func Fn2970(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
var g,h,i,j int64
Fn2969(m,l1)
a=m.M
b=0
c=8
for{d=l0+b
e=l1+b&-8
g= *_i64(a,uint32(e))
h=int64(uint64(g)>>(uint(base.I64_extend_i32_u((c-8)&48))%64))
*_u8(a,uint32(d))=uint8(h)
i= *_i64(a,uint32(e))
j=int64(uint64(i)>>(uint(base.I64_extend_i32_u(c&56))%64))
*_u8(a,uint32(d+1))=uint8(j)
f=b+2
if f!=20{b=f
c=c+16
continue
}
break
break
}
base.MemoryFill(m,l1,int32(0),int32(104))
return
}
func Fn2971(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
var g,h,i,j int64
Fn2969(m,l1)
a=m.M
b=0
c=8
for{d=l0+b
e=l1+b&-8
g= *_i64(a,uint32(e))
h=int64(uint64(g)>>(uint(base.I64_extend_i32_u((c-8)&48))%64))
*_u8(a,uint32(d))=uint8(h)
i= *_i64(a,uint32(e))
j=int64(uint64(i)>>(uint(base.I64_extend_i32_u(c&56))%64))
*_u8(a,uint32(d+1))=uint8(j)
f=b+2
if f!=24{b=f
c=c+16
continue
}
break
break
}
base.MemoryFill(m,l1,int32(0),int32(104))
return
}
func Fn3062(m*base.Module,l0 int32){a:=m.M
var c,b,e,f,g,k,h,l,i,n,o,j,p,q,d,r int32
var s int32
c= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if e!= -1{goto b
}
c:f= *_i32(a,uint32(b)+4)
if f!= -1{goto d
}
e:g= *_i32(a,uint32(b)+8)
if g!= -1{goto f
}
g:k= *_i32(a,uint32(b)+20)
Fn38023(m,k)
a=m.M
h= *_i32(a,uint32(b)+24)
l= *_i32(a,uint32(b)+20)
if h!=l{goto h
}
i:Fn38023(m,b)
a=m.M
i= *_i32(a,uint32(c)+8)
n= *_i32(a,uint32(c)+4)
if n!=0{goto j
}
Fn11415(m,i)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
k:j= *_i32(a,uint32(c)+16)
p= *_i32(a,uint32(c)+4)
if p!=0{goto l
}
Fn11415(m,j)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
m:d= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(d)+4)
if r!=0{goto n
}
Fn11415(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return
b:Fn37849(m,e)
a=m.M
goto c
d:Fn37849(m,f)
a=m.M
goto e
f:Fn37849(m,g)
a=m.M
goto g
h:Fn38023(m,h)
a=m.M
goto i
j:Fn38023(m,i)
a=m.M
goto k
a:return
l:Fn38023(m,j)
a=m.M
goto m
n:Fn38023(m,d)
a=m.M
return
}
func Fn3077(m*base.Module,l0 int32)int32{a:=m.M
var c,b,j,k,l,e,f,g,n,h,i,d int32
c=0
b= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+4)
if uint32(j)<uint32(b){d=c
goto a
}
if b==0{goto b
}
e=1
*_i32(a,uint32(l0)+8)=b<<(uint(e)%32)
f= *_i32(a,uint32(l0))
g=Fn11463(m,f,b<<5)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
*_i32(a,uint32(l0))=g
if g!=0{d=c
goto a
}
h=e
i=f
d: *_i32(a,uint32(l0))=i
d=h
a:return d
b: *_i32(a,uint32(l0)+8)=2
k=Fn11437(m)
a=m.M
l=m.ExcPending
if l==0{h=c
i=k
goto d
}
c:return 0
}
func Fn3172(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,d,S,T,l,U,p,g,n,V,q,W,X,r,h int32
var s,Y,e,f,t,Z,o,u,v,aa,w,ab,x,y,z,i int32
var A,j,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P int32
var k,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+80)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
k=0
*_i64(a,uint32(d)+24)=k
*_i64(a,uint32(d)+16)=k
*_i64(a,uint32(d)+8)=k
*_i64(a,uint32(d))=k
Fn3226(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l=d+32
Fn13598(m,l,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p=0
*_i32(a,uint32(l)+24)=p
g= *_i32(a,uint32(l0)+24)
if g==p{goto b
}
n=d+64
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[8]))
X= *_i32(a,uint32(W+q))
r=X
d:h= *_i32(a,uint32(r))
s=h+g<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto e
}
z=g&3
if z!=0{goto f
}
F=n
G=h
g:if uint32((g-1)&268435455)<3{goto b
}
b=F
c=G
h:ae= *_i64(a,uint32(c)+8)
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
goto h
}
b: *_i64(a,uint32(d)+20)=4294967295
*_i64(a,uint32(d)+12)=0
return l
a:return 0
c:r=l0+32
goto d
e:e=n
f=h
i:t=4
Z= *_i32(a,uint32(f+t))
o= *_i32(a,uint32(f))
u=8
v= *_i32(a,uint32(f+u))
*_i32(a,uint32(e+u))=v
*_i32(a,uint32(e+t))=Z
*_i32(a,uint32(e))=o
if v&65280!=0{goto j
}
k:w=12
ab= *_i32(a,uint32(f+w))
*_i32(a,uint32(e+w))=ab
x=16
y=f+x
if y!=s{e=e+x
f=y
goto i
}
goto b
j:aa= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aa+1
goto k
f:i=n
A=z
j=h
l:ac= *_i64(a,uint32(j)+8)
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
goto l
}
F=C
G=D
goto g
}
func Fn3465(m*base.Module,l0 int32){a:=m.M
var d,e,f,c,g,b,h,i,j,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=21352072
c= *_i32(a,uint32(l0)+112)
if c!=0{goto d
}
e:b= *_i32(a,uint32(l0)+120)
if b!=0{goto f
}
b: *_i64(a,uint32(l0)+116)=4294967295
k=Fn34215(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn33742(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=m.G0
m.G0=o+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn35801(m,c)
a=m.M
g=m.ExcPending
if g==0{goto e
}
a:return
f:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+4)
m.T0[i].(func(*base.Module,int32))(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn3654(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g,h int32
var c int64
_=f
d=m.G0
b=d-16
m.G0=b
e= *(*int32)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(b))=0
*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=e
f=Fn3635(m,l0,l1,l2,b)
a=m.M
g=m.ExcPending
if g!=0{return
}
c=0
*(*int64)(unsafe.Add(a,_consts[17]))=c
*(*int64)(unsafe.Add(a,_consts[18]))=c
*(*int32)(unsafe.Add(a,_consts[19]))=0
h= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[20]))=h
m.G0=b+16
return
}
func Fn3802(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,g,h,i,d,e,f,j,k,l,a int32
c=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
g=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
h=base.B2i32(c==g)
if c==0{a=h
goto a
}
if c!=g{a=h
goto a
}
i=1
d=l1+i
e=l0+i
b:f=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
j=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
k=base.B2i32(f==j)
if f==0{a=k
goto a
}
l=1
if f==j{d=d+l
e=e+l
goto b
}
a=k
a:return a
}
func Fn4320(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,h,d,e,f,i,j,g int32
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b)+8)
if c==0{goto a
}
h= *_i32(a,uint32(b))
d=h+c<<2-4
e=c
d:f= *_i32(a,uint32(d))
i= *_i32(a,uint32(f)+4)
if i!=l1{goto b
}
j= *_i32(a,uint32(f)+12)
if j!=2{goto b
}
*_i32(a,uint32(b)+8)=e-1
a:return
c: *_i32(a,uint32(b)+8)=0
goto a
b:g=e-1
if g!=0{d=d-4
e=g
goto d
}
goto c
goto c
}
func Fn4383(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,h,i,j,k,l,n,e,f,o,g int32
b=l1+1
c= *_i32(a,uint32(l2)+4)
d= *_i32(a,uint32(c))
h= *_i32(a,uint32(d-4))
if uint32(h)<uint32(b){goto a
}
e=d
b:if l1!=0{goto c
}
d:f= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(f)+4)=l1
o= *_i32(a,uint32(f))
g=0
*_u8(a,uint32(o+l1))=uint8(g)
return g
a:i= *_i32(a,uint32(l2))
j=Fn3791(m,c,i,b)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
if j==0{goto f
}
l= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l))
e=n
goto b
e:return 0
f:return 2
c:base.MemoryCopy(m,e,l0,l1)
goto d
}
func Fn4627(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,c,i,j,k,l,n,o,p,q,d,b,r int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
h=int32(*_u8(a,uint32(l0)+29))
if h!=0{goto d
}
e:d=0
*_i32(a,uint32(l0)+28)=d
b=d
a:r=m.G0
m.G0=r+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:c= -1
i= *_i32(a,uint32(l0)+24)
j= *_i32(a,uint32(l0)+16)
k=m.T0[j].(func(*base.Module,int32,int32)int32)(m,126,i)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k<0{b=c
goto a
}
n= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(l0)+16)
p=m.T0[o].(func(*base.Module,int32,int32)int32)(m,125,n)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p<0{b=c
goto a
}
goto e
b:return 0
}
func Fn4751(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e,f,g,h,i,j,k int64
b= *_i32(a,uint32(l0)+4)
if b!=0{m.T0[b].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+56)=d
e= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l1)+48)=e
f= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l1)+40)=f
g= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l1)+32)=g
h= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l1)+24)=h
i= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l1)+16)=i
j= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l1)+8)=j
k= *_i64(a,uint32(l0))
*_i64(a,uint32(l1))=k
return
}
func Fn5019(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,f,d,e int32
b=Fn37997(m,9432956)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d=c+20
if b!=0{base.MemoryCopy(m,d,int32(9432956),b)
}else{}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
e=0
*_u8(a,uint32(b+d))=uint8(e)
return e
}
func Fn5091(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,b,g,h,d,i,e int32
if l2!=0{goto b
}
b=Fn11470(m,1,112)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn13459(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d= *_i32(a,uint32(l1))
i= *_i32(a,uint32(d))
*_i32(a,uint32(d))=i+1
*_i64(a,uint32(b)+104)= -1
*_i32(a,uint32(b)+64)=23262064
*_i32(a,uint32(b)+56)=776
e= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+48)=e
*_i32(a,uint32(b)+80)=e-8
return b
b:c=0
Fn13876(m,c,8989971,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
}
func Fn5219(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c,f,g,h int32
_,_=e,f
d=m.G0
b=d-16
m.G0=b
e=27990356
c= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[21]))=c+(l1+7)&-8
if l1!=0{goto b
}
c: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=c
f=Fn13300(m,27990280,base.I64_rotl(base.I64_extend_i32_u(l0),int64(61)),b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn11415(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
m.G0=b+16
return c
b:base.MemoryCopy(m,c,l0,l1)
goto c
a:return 0
}
func Fn5230(m*base.Module,l0 int32)int32{a:=m.M
var b,d,i,c,e,f,g,j,h int32
b= *(*int32)(unsafe.Add(a,_consts[22]))
if b==0{goto a
}
d= *_i32(a,uint32(b)+4)
if d<=0{goto a
}
i= *_i32(a,uint32(b))
c=i
e=d
c:f= *_i32(a,uint32(c))
g= *_i32(a,uint32(f)+12)
if uint32(l0)<uint32(g){goto b
}
j= *_i32(a,uint32(f)+4)
if uint32(g+j)<=uint32(l0){goto b
}
return 1
a:return 0
b:h=e-1
if h!=0{c=c+4
e=h
goto c
}
goto a
goto a
}
func Fn5339(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,c int32
d=m.G0
b=d-16
m.G0=b
e=Fn13251(m,28088176,8706570,3)
a=m.M
if e==0{goto b
}
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l1
i=Fn13291(m,27991288,h,g,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
m.G0=b+16
if i!=0{goto c
}
c= -1
d:return c
b:Fn13872(m,1,8551570,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=0
goto d
}
func Fn5974(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,f,d,b,g,e int64
*_i64(a,uint32(l0)+8)=8
c= *_i64(a,uint32(l1))
f= *_i64(a,uint32(l1)+16)
d=c^f
b= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l1)+8)=d^b
g= *_i64(a,uint32(l1)+24)
e=b^g
*_i64(a,uint32(l1)+24)=base.I64_rotl(e,int64(45))
*_i64(a,uint32(l1)+16)=d^b<<17
*_i64(a,uint32(l1))=c^e
*_i64(a,uint32(l0))=base.I64_rotl(b*5,int64(7))*9
return
}
func Fn6001(m*base.Module,l0 int32)int32{a:=m.M
var R,S,f,T,k,U,o,g,l,V,p,W,X,q,h,r int32
var Y,d,e,s,Z,n,t,u,aa,v,ab,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,P,ac,ad,Q int32
var ae,af,ag,ah,ai,aj,ak,al,am,an int64
R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(R-int32(uint32(S^-1)>>30)&1)<<4+56)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i64(a,uint32(f))=0
k=f+8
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
l=f+40
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[8]))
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
h:ag= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ag
ah= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ah
G=24
ai= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ai
H=16
aj= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=aj
I=40
ak= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ak
J=32
al= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=al
K=48
am= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=am
L=56
an= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=an
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
b:P= *(*int32)(unsafe.Add(a,_consts[23]))
if P!=0{goto i
}
Q=0
j: *_i32(a,uint32(f)+4)=Q
*_i32(a,uint32(f))=23313120
return k
a:return 0
c:q=l0+32
goto d
e:d=l
e=h
k:s=4
Z= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=Z
*_i32(a,uint32(d))=n
if u&65280!=0{goto l
}
m:v=12
ab= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=ab
w=16
x=e+w
if x!=r{d=d+w
e=x
goto k
}
goto b
l:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto m
f:i=l
z=y
j=h
n:ae= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ae
af= *_i64(a,uint32(j))
*_i64(a,uint32(i))=af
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
i:ac=Fn11470(m,1,P)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Q=ac
goto j
}
func Fn6002(m*base.Module,l0 int32)int32{a:=m.M
var R,S,f,T,k,U,o,g,l,V,p,W,X,q,h,r int32
var Y,d,e,s,Z,n,t,u,aa,v,ab,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,P,ac,ad,Q int32
var ae,af,ag,ah,ai,aj,ak,al,am,an int64
R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(R-int32(uint32(S^-1)>>30)&1)<<4+56)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i64(a,uint32(f))=0
k=f+8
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
l=f+40
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[8]))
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
h:ag= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ag
ah= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ah
G=24
ai= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ai
H=16
aj= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=aj
I=40
ak= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ak
J=32
al= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=al
K=48
am= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=am
L=56
an= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=an
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
b:P= *(*int32)(unsafe.Add(a,_consts[24]))
if P!=0{goto i
}
Q=0
j: *_i32(a,uint32(f)+4)=Q
*_i32(a,uint32(f))=23313140
return k
a:return 0
c:q=l0+32
goto d
e:d=l
e=h
k:s=4
Z= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=Z
*_i32(a,uint32(d))=n
if u&65280!=0{goto l
}
m:v=12
ab= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=ab
w=16
x=e+w
if x!=r{d=d+w
e=x
goto k
}
goto b
l:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto m
f:i=l
z=y
j=h
n:ae= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ae
af= *_i64(a,uint32(j))
*_i64(a,uint32(i))=af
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
i:ac=Fn11470(m,1,P)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Q=ac
goto j
}
func Fn6003(m*base.Module,l0 int32)int32{a:=m.M
var R,S,f,T,k,U,o,g,l,V,p,W,X,q,h,r int32
var Y,d,e,s,Z,n,t,u,aa,v,ab,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,P,ac,ad,Q int32
var ae,af,ag,ah,ai,aj,ak,al,am,an int64
R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(R-int32(uint32(S^-1)>>30)&1)<<4+56)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i64(a,uint32(f))=0
k=f+8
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
l=f+40
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[8]))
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
h:ag= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ag
ah= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ah
G=24
ai= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ai
H=16
aj= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=aj
I=40
ak= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ak
J=32
al= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=al
K=48
am= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=am
L=56
an= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=an
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
b:P= *(*int32)(unsafe.Add(a,_consts[25]))
if P!=0{goto i
}
Q=0
j: *_i32(a,uint32(f)+4)=Q
*_i32(a,uint32(f))=23313200
return k
a:return 0
c:q=l0+32
goto d
e:d=l
e=h
k:s=4
Z= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=Z
*_i32(a,uint32(d))=n
if u&65280!=0{goto l
}
m:v=12
ab= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=ab
w=16
x=e+w
if x!=r{d=d+w
e=x
goto k
}
goto b
l:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto m
f:i=l
z=y
j=h
n:ae= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ae
af= *_i64(a,uint32(j))
*_i64(a,uint32(i))=af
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
i:ac=Fn11470(m,1,P)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Q=ac
goto j
}
func Fn6004(m*base.Module,l0 int32)int32{a:=m.M
var R,S,f,T,k,U,o,g,l,V,p,W,X,q,h,r int32
var Y,d,e,s,Z,n,t,u,aa,v,ab,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,P,ac,ad,Q int32
var ae,af,ag,ah,ai,aj,ak,al,am,an int64
R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(R-int32(uint32(S^-1)>>30)&1)<<4+56)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i64(a,uint32(f))=0
k=f+8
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
l=f+40
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[8]))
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
h:ag= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ag
ah= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ah
G=24
ai= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ai
H=16
aj= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=aj
I=40
ak= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ak
J=32
al= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=al
K=48
am= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=am
L=56
an= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=an
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
b:P= *(*int32)(unsafe.Add(a,_consts[26]))
if P!=0{goto i
}
Q=0
j: *_i32(a,uint32(f)+4)=Q
*_i32(a,uint32(f))=23313160
return k
a:return 0
c:q=l0+32
goto d
e:d=l
e=h
k:s=4
Z= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=Z
*_i32(a,uint32(d))=n
if u&65280!=0{goto l
}
m:v=12
ab= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=ab
w=16
x=e+w
if x!=r{d=d+w
e=x
goto k
}
goto b
l:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto m
f:i=l
z=y
j=h
n:ae= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ae
af= *_i64(a,uint32(j))
*_i64(a,uint32(i))=af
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
i:ac=Fn11470(m,1,P)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Q=ac
goto j
}
func Fn6025(m*base.Module,l0 int32){a:=m.M
var e,b,f,g,c,d,h,i,j int32
e=m.G0
b=e-32
m.G0=b
Fn9005(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+20)=9066992
*_i32(a,uint32(b)+16)=8467468
Fn9007(m,2,b+16)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b))=8405055
c= *(*int32)(unsafe.Add(a,_consts[27]))
if c!=0{goto b
}
d=8707961
c: *_i32(a,uint32(b)+4)=d
Fn9007(m,2,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn9008(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn11006(m,l0)
a=m.M
j=m.ExcPending
if j==0{m.G0=b+32
return
}
a:return
b:d=c
goto c
}
func Fn6367(m*base.Module,l0 int32)int32{a:=m.M
var F,s,t,j,b,k,c,l,G,H,n,u,v,w,f,g int32
var I,J,K,x,y,z,o,d,p,e,q,L,N,r,A,B int32
var C,h,i,O,P,Q,D,E int32
F=Fn37997(m,l0)
a=m.M
switch F-6{case 0:goto d
case 1,2,4,6,9:goto e
case 3:E=34
goto c
case 5:goto f
case 7,10:goto g
case 8:goto h
default:}
return 2
c:return E
f:y=9295373
z=int32(*_u8(a,uint32(l0)))
if z!=0{goto i
}
C=y
j:h=C
i=0
a:O=Fn37838(m,i)
a=m.M
P=int32(*_u8(a,uint32(h)))
Q=Fn37838(m,P)
a=m.M
if O-Q!=0{goto k
}
D=31
l:E=D
goto c
e:base.Wasm_trap_unreachable()
for{}
h:return 16
g:return 18
d:s=9305456
t=int32(*_u8(a,uint32(l0)))
if t!=0{goto m
}
w=s
n:f=w
g=0
b:I=Fn37838(m,g)
a=m.M
J=int32(*_u8(a,uint32(f)))
K=Fn37838(m,J)
a=m.M
if I-K!=0{goto o
}
x=30
p:return x
m:j=l0+1
b=s
k=5
c=t
q:l=int32(*_u8(a,uint32(b)))
if l==0{f=b
g=c
goto b
}
if k==0{f=b
g=c
goto b
}
if c!=l{goto r
}
s:n=1
u=b+n
v=int32(*_u8(a,uint32(j)))
if v!=0{j=j+n
b=u
k=k-n
c=v
goto q
}
w=u
goto n
r:G=Fn37838(m,c)
a=m.M
H=Fn37838(m,l)
a=m.M
if G!=H{f=b
g=c
goto b
}
goto s
o:x=66
goto p
i:o=l0+1
d=y
p=10
e=z
t:q=int32(*_u8(a,uint32(d)))
if q==0{h=d
i=e
goto a
}
if p==0{h=d
i=e
goto a
}
if e!=q{goto u
}
v:r=1
A=d+r
B=int32(*_u8(a,uint32(o)))
if B!=0{o=o+r
d=A
p=p-r
e=B
goto t
}
C=A
goto j
u:L=Fn37838(m,e)
a=m.M
N=Fn37838(m,q)
a=m.M
if L!=N{h=d
i=e
goto a
}
goto v
k:D=16
goto l
}
func Fn6590(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,b int32
var k int64
c=0
if l0==c{goto a
}
d= *_i32(a,uint32(l0)+88)
switch d{case 0:goto g
case 1:goto c
case 2:goto d
case 3:b=c
goto e
default:}
a:b= -1
e:return b
d:k= *_i64(a,uint32(l0)+128)
if k!=0{goto h
}
f: *_i32(a,uint32(l0)+88)=3
return 0
c:g=Fn6485(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=0{goto a
}
*_i32(a,uint32(l0)+88)=2
goto d
g:e=Fn6491(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if e!=0{goto a
}
*_i32(a,uint32(l0)+88)=1
goto c
b:return 0
h:i=Fn6492(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=0{b= -1
goto e
}
goto f
goto f
}
func Fn6987(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var f,b,c,g,h,i,j,k,l,n,o int32
var d,e int64
_=k
f=m.G0
b=f-32
m.G0=b
if l2!=0{goto c
}
d:m.G0=b+32
return 0
c:d=l2
e:c=Fn6501(m,l0,b+28)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c!=0{goto f
}
Fn11567(m,l1,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:e=d-1
if e!=0{d=e
goto e
}
goto d
a:return 0
f:h= *_i32(a,uint32(b)+28)
Fn6502(m,l0,c,h,b+8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l1))
k=Fn13301(m,j,b+8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn11415(m,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
goto b
}
func Fn6993(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,d,e,f int32
var g,h int64
c= *_i32(a,uint32(l2))
b=int32(*_u16(a,uint32(c)+148))
d= *_i32(a,uint32(l2)+uint32(_consts[28]))
if d!=58{goto b
}
if b!=1{goto c
}
h= *_i64(a,uint32(l2)+uint32(_consts[29]))
Fn11565(m,l2+81960,h)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:if b!=1{goto d
}
Fn11567(m,l2+81960,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return
d: *_i32(a,uint32(l1)+8)=2
return
a:return
c:g= *_i64(a,uint32(l2)+uint32(_consts[29]))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=g
return
}
func Fn7048(m*base.Module,l0 int32)int32{a:=m.M
var o,R,S,j,T,k,U,p,f,l,V,q,W,X,r,g int32
var s,Y,d,e,t,Z,n,u,v,aa,w,ab,x,y,z,h int32
var A,i,B,C,D,E,F,G,b,c,H,I,J,K,L,N int32
var O,P,Q int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
o=1
R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+16)
j=Fn11470(m,o,(R-int32(uint32(S^-1)>>30)&o)<<4+56)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
k=j+8
Fn13598(m,k,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
p=0
*_i32(a,uint32(k)+24)=p
f= *_i32(a,uint32(l0)+24)
if f==p{goto a
}
l=j+40
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[8]))
X= *_i32(a,uint32(W+q))
r=X
d:g= *_i32(a,uint32(r))
s=g+f<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto e
}
z=f&3
if z!=0{goto f
}
F=l
G=g
g:if uint32((f-1)&268435455)<3{goto a
}
b=F
c=G
h:ae= *_i64(a,uint32(c)+8)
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
goto h
}
a:Q=27996556
base.MemoryCopy(m,Q,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[30]))=5306
*(*int32)(unsafe.Add(a,_consts[31]))=8
*_i32(a,uint32(j)+28)=Q
return k
b:return 0
c:r=l0+32
goto d
e:d=l
e=g
i:t=4
Z= *_i32(a,uint32(e+t))
n= *_i32(a,uint32(e))
u=8
v= *_i32(a,uint32(e+u))
*_i32(a,uint32(d+u))=v
*_i32(a,uint32(d+t))=Z
*_i32(a,uint32(d))=n
if v&65280!=0{goto j
}
k:w=12
ab= *_i32(a,uint32(e+w))
*_i32(a,uint32(d+w))=ab
x=16
y=e+x
if y!=s{d=d+x
e=y
goto i
}
goto a
j:aa= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aa+1
goto k
f:h=l
A=z
i=g
l:ac= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=ac
ad= *_i64(a,uint32(i))
*_i64(a,uint32(h))=ad
B=16
C=h+B
D=i+B
E=A-1
if E!=0{h=C
A=E
i=D
goto l
}
F=C
G=D
goto g
}
func Fn7066(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+4)
if l&12582912==4194304{goto c
}
e=2
d: *_i32(a,uint32(l1)+8)=e
e:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
return
g:i= *_i32(a,uint32(c)+16)
j= *(*int32)(unsafe.Add(a,_consts[33]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7088(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,b,h,i,j,k,c,l int32
_=i
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f-32))
b= *_i32(a,uint32(g)+48)
if b==0{goto b
}
k=int32(*_u8(a,uint32(b)+24))
if k==8{goto c
}
*_i32(a,uint32(l1)+8)=1
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
d:return
b:h= *(*int32)(unsafe.Add(a,_consts[33]))
i=Fn11970(m,h,8643020,0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
return
c:c= *_i32(a,uint32(b)+16)
l= *_i32(a,uint32(c))
*_i32(a,uint32(c))=l+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=c
return
}
func Fn7103(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,n,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(l)+8)
if n&262141==4096{goto c
}
e=2
d: *_i32(a,uint32(l1)+8)=e
e:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
return
g:i= *_i32(a,uint32(c)+16)
j= *(*int32)(unsafe.Add(a,_consts[33]))
if i==j{goto e
}
goto h
c:e=3
goto d
}
func Fn7106(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,j,d,k,l,n,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto b
}
l= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(l)+8)
if n&100663296==33554432{goto c
}
e=3
d: *_i32(a,uint32(l1)+8)=e
e:return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
return
g:i= *_i32(a,uint32(c)+16)
j= *(*int32)(unsafe.Add(a,_consts[33]))
if i==j{goto e
}
goto h
c:e=2
goto d
}
func Fn7147(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j int32
var k int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto c
}
k=int64(*_u32(a,uint32(b)+4))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k&119
d:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
c:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto f
}
a:d=0
Fn13876(m,d,8521472,d)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
return
f:h= *_i32(a,uint32(c)+16)
i= *(*int32)(unsafe.Add(a,_consts[33]))
if h==i{goto d
}
goto a
goto a
}
func Fn7162(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j int32
var k int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto c
}
k=int64(*_u32(a,uint32(b)+12))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k&39
d:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
c:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto f
}
a:d=0
Fn13876(m,d,8521472,d)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
return
f:h= *_i32(a,uint32(c)+16)
i= *(*int32)(unsafe.Add(a,_consts[33]))
if h==i{goto d
}
goto a
goto a
}
func Fn7185(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,b,d,h,i,e,j,k,l,n,f,o int32
c=0
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==c{goto b
}
k= *_i32(a,uint32(b)+344)
l=int32(*_u8(a,uint32(b)))
if l==2{goto c
}
f=c
d:Fn7073(m,l0,l1,k,0,b,1,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e:return
b:d= *(*int32)(unsafe.Add(a,_consts[32]))
if d!=0{goto f
}
g:e=0
Fn13876(m,e,8521472,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
f:h= *_i32(a,uint32(d)+16)
i= *(*int32)(unsafe.Add(a,_consts[33]))
if h==i{goto e
}
goto g
a:return
c:n= *_i32(a,uint32(b)+360)
f=n
goto d
}
func Fn7207(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j int32
var k int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto c
}
k=int64(*_u32(a,uint32(b)+16))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k&65632
d:return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
c:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto f
}
a:d=0
Fn13876(m,d,8521472,d)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
return
f:h= *_i32(a,uint32(c)+16)
i= *(*int32)(unsafe.Add(a,_consts[33]))
if h==i{goto d
}
goto a
goto a
}
func Fn7232(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,e,f,q,r,g,s,h,i,j,c,b,t,k int32
var d,l int32
n= *_i32(a,uint32(l0)+28)
if n!=0{goto b
}
p= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(p-16))
if e==0{goto c
}
h= *_i32(a,uint32(e)+4)
i=h+20
j= *_i32(a,uint32(h)+16)
c=0
if j==c{d=c
goto a
}
b=j
d:t=int32(*_u8(a,uint32(b+(i-1))))
if 92!=t{goto e
}
d=i+b-1
a:if d!=0{goto f
}
l=2
g: *_i32(a,uint32(l1)+8)=l
h:return
b:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
i:return
c:f= *(*int32)(unsafe.Add(a,_consts[32]))
if f!=0{goto j
}
k:g=0
Fn13876(m,g,8521472,g)
a=m.M
s=m.ExcPending
if s!=0{goto i
}
return
j:q= *_i32(a,uint32(f)+16)
r= *(*int32)(unsafe.Add(a,_consts[33]))
if q==r{goto h
}
goto k
e:k=b-1
if k!=0{b=k
goto d
}
d=c
goto a
f:l=3
goto g
}
func Fn7239(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,b,c,j,k,d,l,e,n,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(i-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
f=3
d: *_i32(a,uint32(l1)+8)=f
e:return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
return
g:j= *_i32(a,uint32(c)+16)
k= *(*int32)(unsafe.Add(a,_consts[33]))
if j==k{goto e
}
goto h
c:n= *_i32(a,uint32(e)+4)
f=n&1|2
goto d
}
func Fn7240(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,c,k,l,d,n,e,o,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
g=2
d: *_i32(a,uint32(l1)+8)=g
e:return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
return
g:k= *_i32(a,uint32(c)+16)
l= *(*int32)(unsafe.Add(a,_consts[33]))
if k==l{goto e
}
goto h
c:o=int32(*_u8(a,uint32(e)+4))
if o&4!=0{goto i
}
f=2
j:g=f
goto d
i:f=3
goto j
}
func Fn7241(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,c,l,n,d,o,e,f,p,g,h int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(k-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
h=2
d: *_i32(a,uint32(l1)+8)=h
e:return
a:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
return
g:l= *_i32(a,uint32(c)+16)
n= *(*int32)(unsafe.Add(a,_consts[33]))
if l==n{goto e
}
goto h
c:f=2
p=int32(*_u8(a,uint32(e)+4))
if p&f!=0{goto i
}
g=f
j:h=g
goto d
i:g=3
goto j
}
func Fn7242(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,c,k,l,d,n,e,o,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
g=2
d: *_i32(a,uint32(l1)+8)=g
e:return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
return
g:k= *_i32(a,uint32(c)+16)
l= *(*int32)(unsafe.Add(a,_consts[33]))
if k==l{goto e
}
goto h
c:o=int32(*_u8(a,uint32(e)+5))
if o&16!=0{goto i
}
f=2
j:g=f
goto d
i:f=3
goto j
}
func Fn7243(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,c,k,l,d,n,e,o,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
g=2
d: *_i32(a,uint32(l1)+8)=g
e:return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
return
g:k= *_i32(a,uint32(c)+16)
l= *(*int32)(unsafe.Add(a,_consts[33]))
if k==l{goto e
}
goto h
c:o=int32(*_u8(a,uint32(e)+5))
if o&8!=0{goto i
}
f=2
j:g=f
goto d
i:f=3
goto j
}
func Fn7244(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,c,k,l,d,n,e,o,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
g=2
d: *_i32(a,uint32(l1)+8)=g
e:return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
return
g:k= *_i32(a,uint32(c)+16)
l= *(*int32)(unsafe.Add(a,_consts[33]))
if k==l{goto e
}
goto h
c:o=int32(*_u8(a,uint32(e)+4))
if o&16!=0{goto i
}
f=2
j:g=f
goto d
i:f=3
goto j
}
func Fn7245(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,c,k,l,d,n,e,o,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
g=2
d: *_i32(a,uint32(l1)+8)=g
e:return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
return
g:k= *_i32(a,uint32(c)+16)
l= *(*int32)(unsafe.Add(a,_consts[33]))
if k==l{goto e
}
goto h
c:o=int32(*_u8(a,uint32(e)+4))
if o&128!=0{goto i
}
f=2
j:g=f
goto d
i:f=3
goto j
}
func Fn7246(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,c,k,l,d,n,e,o,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
g=2
d: *_i32(a,uint32(l1)+8)=g
e:return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
return
g:k= *_i32(a,uint32(c)+16)
l= *(*int32)(unsafe.Add(a,_consts[33]))
if k==l{goto e
}
goto h
c:o=int32(*_u8(a,uint32(e)+4))
if o&64!=0{goto i
}
f=2
j:g=f
goto d
i:f=3
goto j
}
func Fn7247(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,b,c,l,n,d,o,e,f,p,g,h int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(k-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
h=2
d: *_i32(a,uint32(l1)+8)=h
e:return
a:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
return
g:l= *_i32(a,uint32(c)+16)
n= *(*int32)(unsafe.Add(a,_consts[33]))
if l==n{goto e
}
goto h
c:f=2
p=int32(*_u8(a,uint32(e)+5))
if p&f!=0{goto i
}
g=f
j:h=g
goto d
i:g=3
goto j
}
func Fn7250(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,c,k,l,d,n,e,o,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
g=2
d: *_i32(a,uint32(l1)+8)=g
e:return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
return
g:k= *_i32(a,uint32(c)+16)
l= *(*int32)(unsafe.Add(a,_consts[33]))
if k==l{goto e
}
goto h
c:o=int32(*_u8(a,uint32(e)+5))
if o&1!=0{goto i
}
f=2
j:g=f
goto d
i:f=3
goto j
}
func Fn7269(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,c,k,l,d,n,e,o,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
g=2
d: *_i32(a,uint32(l1)+8)=g
e:return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
return
g:k= *_i32(a,uint32(c)+16)
l= *(*int32)(unsafe.Add(a,_consts[33]))
if k==l{goto e
}
goto h
c:o= *_i32(a,uint32(e)+36)
if o!=0{goto i
}
f=2
j:g=f
goto d
i:f=3
goto j
}
func Fn7273(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,c,k,l,d,n,e,o,f,g int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-16))
if b==0{goto b
}
e= *_i32(a,uint32(b))
if e!=0{goto c
}
g=2
d: *_i32(a,uint32(l1)+8)=g
e:return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
f:return
b:c= *(*int32)(unsafe.Add(a,_consts[32]))
if c!=0{goto g
}
h:d=0
Fn13876(m,d,8521472,d)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
return
g:k= *_i32(a,uint32(c)+16)
l= *(*int32)(unsafe.Add(a,_consts[33]))
if k==l{goto e
}
goto h
c:o=int32(*_u8(a,uint32(e)+4))
if o&32!=0{goto i
}
f=2
j:g=f
goto d
i:f=3
goto j
}
func Fn7327(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,e,f,q,r,g,s,h,i,j,c,b,t,k int32
var d,l int32
n= *_i32(a,uint32(l0)+28)
if n!=0{goto b
}
p= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(p-16))
if e==0{goto c
}
h= *_i32(a,uint32(e)+16)
i=h+20
j= *_i32(a,uint32(h)+16)
c=0
if j==c{d=c
goto a
}
b=j
d:t=int32(*_u8(a,uint32(b+(i-1))))
if 92!=t{goto e
}
d=i+b-1
a:if d!=0{goto f
}
l=2
g: *_i32(a,uint32(l1)+8)=l
h:return
b:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
i:return
c:f= *(*int32)(unsafe.Add(a,_consts[32]))
if f!=0{goto j
}
k:g=0
Fn13876(m,g,8521472,g)
a=m.M
s=m.ExcPending
if s!=0{goto i
}
return
j:q= *_i32(a,uint32(f)+16)
r= *(*int32)(unsafe.Add(a,_consts[33]))
if q==r{goto h
}
goto k
e:k=b-1
if k!=0{b=k
goto d
}
d=c
goto a
f:l=3
goto g
}
func Fn7365(m*base.Module,l0 int32){b:=m.M
var e,a,d,c,f,g,h int32
e=m.G0
a=e-32
m.G0=a
d= *(*int32)(unsafe.Add(b,_consts[34]))
if d!=0{goto a
}
c=0
b:f= *(*int32)(unsafe.Add(b,_consts[35]))
if c!=0{goto c
}
*(*int32)(unsafe.Add(b,uint32(a)))=l0
Fn10898(m,0,2,8635152,a)
b=m.M
h=m.ExcPending
if h!=0{goto d
}
e:m.G0=a+32
return
a:c=d+20
goto b
c: *(*int32)(unsafe.Add(b,uint32(a)+24))=f
*(*int32)(unsafe.Add(b,uint32(a)+20))=c
*(*int32)(unsafe.Add(b,uint32(a)+16))=l0
Fn10898(m,0,2,9538198,a+16)
b=m.M
g=m.ExcPending
if g==0{goto e
}
d:return
}
func Fn7523(m*base.Module,l0 int32){a:=m.M
var b,g,c,h,d,e,f,i,j,k,l,n,o int32
_=n
b= *_i32(a,uint32(l0)+80)
g=int32(*_u8(a,uint32(b)+40))
if g!=0{goto b
}
c:return
b:c=b+32
h= *_i32(a,uint32(c))
d= *_i32(a,uint32(h-72))
if d!=0{goto d
}
e:f=0
Fn13876(m,f,9022258,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn13803(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+40)=0
return
f:Fn13803(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+40)=0
l= *_i32(a,uint32(e)+24)
n=Fn7461(m,b,l,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto c
d:e= *_i32(a,uint32(d))
if e!=0{goto f
}
goto e
a:return
}
func Fn7524(m*base.Module,l0 int32){a:=m.M
var b,h,i,d,c,e,j,f,k,l,g,n,o int32
_=n
b= *_i32(a,uint32(l0)+80)
h=int32(*_u8(a,uint32(b)+40))
if h!=0{goto b
}
c:d= *_i32(a,uint32(b))
if d!=0{goto d
}
e:e=0
Fn13876(m,e,9022258,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
b:Fn13803(m,b+32)
a=m.M
i=m.ExcPending
if i==0{*_i32(a,uint32(b)+40)=0
goto c
}
a:return
f:f= *_i32(a,uint32(b)+28)
if uint32(f)<=3{goto g
}
g=c
h:n=Fn7461(m,b,g,1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return
d:c= *_i32(a,uint32(d))
if c!=0{goto f
}
goto e
g:k=int32(*_u8(a,uint32(f)+uint32(_consts[36])))
l= *_i32(a,uint32(c+k))
g=l
goto h
}
func Fn7530(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,k,A,B,l,C,n,D,o,p,b,E,q,i,c,F int32
var r,G,H,s,I,J,t,K,u,L,v,w,d,N,x,j int32
var e,O,y,P,f,Q,R int32
var g,S,T,h,U,V int64
_,_=z,H
if l1!=0{goto i
}
H=27997584
h=1
s=0
I=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if I&4!=0{goto j
}
u= *(*int32)(unsafe.Add(a,_consts[38]))
L= *(*int32)(unsafe.Add(a,_consts[39]))
v= *_i32(a,uint32(u+(L|base.I32_wrap_i64(h))<<2))
if v== -1{j=s
goto a
}
w=v
k:d=w+u
V= *_i64(a,uint32(d)+16)
if V!=h{goto e
}
N= *_i32(a,uint32(d)+24)
if N!=0{goto e
}
e=d
f:if e!=0{goto l
}
y=0
Fn13870(m,1,8857045,y)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
f=y
c:Q=Fn7531(m,f,l1,l2,l3,0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
return Q
i:z=27997584
g=int64(*_u8(a,uint32(l1)+8))
k=0
A=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if A&4!=0{goto m
}
n= *(*int32)(unsafe.Add(a,_consts[38]))
D= *(*int32)(unsafe.Add(a,_consts[39]))
o= *_i32(a,uint32(n+(D|base.I32_wrap_i64(g))<<2))
if o== -1{i=k
goto d
}
p=o
n:b=p+n
T= *_i64(a,uint32(b)+16)
if T!=g{goto g
}
E= *_i32(a,uint32(b)+24)
if E!=0{goto g
}
c=b
h:if c!=0{goto o
}
r=0
Fn13870(m,1,8857045,r)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
f=r
goto c
d:c=i
goto h
m:S=int64(*(*uint32)(unsafe.Add(a,_consts[40])))
if uint64(g)<uint64(S){goto p
}
q:c=0
goto h
p:B= *(*int32)(unsafe.Add(a,_consts[38]))
l=B+base.I32_wrap_i64(g)<<4
C=int32(*_u8(a,uint32(l)+8))
if C!=0{i=l
goto d
}
goto q
r:i=k
goto d
g:q= *_i32(a,uint32(b)+12)
if q!= -1{p=q
goto n
}
goto r
o:F= *_i32(a,uint32(c))
f=F
goto c
b:return 0
a:e=j
goto f
j:U=int64(*(*uint32)(unsafe.Add(a,_consts[40])))
if uint64(h)<uint64(U){goto s
}
t:e=0
goto f
s:J= *(*int32)(unsafe.Add(a,_consts[38]))
t=J+base.I32_wrap_i64(h)<<4
K=int32(*_u8(a,uint32(t)+8))
if K!=0{j=t
goto a
}
goto t
u:j=s
goto a
e:x= *_i32(a,uint32(d)+12)
if x!= -1{w=x
goto k
}
goto u
l:O= *_i32(a,uint32(e))
f=O
goto c
}
func Fn7672(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,h,i,e,j,b,k,f,g,l int32
c= *_i32(a,uint32(l0))
if c!=0{goto d
}
b= *_i32(a,uint32(l0)+12)
if b==0{goto b
}
Fn13313(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if l1==0{g=b
goto c
}
f=b
e:Fn38023(m,f)
a=m.M
b:return
c:Fn11415(m,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
d:if l1!=0{goto f
}
Fn11415(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e= *_i32(a,uint32(l0)+12)
if e==0{goto b
}
Fn13313(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
g=e
goto c
f:Fn38023(m,c)
a=m.M
d= *_i32(a,uint32(l0)+12)
if d==0{goto b
}
Fn13313(m,d)
a=m.M
h=m.ExcPending
if h==0{f=d
goto e
}
a:return
}
func Fn7734(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,c,d,h,b,i,j int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
g= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(g-8))
if c==0{goto b
}
b= *_i32(a,uint32(c)+92)
if b!=0{goto c
}
d:return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
b:d=0
Fn13876(m,d,8520821,d)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
return
c: *_i32(a,uint32(l1))=b
i=int32(*_u8(a,uint32(b)+4))
if i&64==0{j= *_i32(a,uint32(b))
*_i32(a,uint32(b))=j+1
*_i32(a,uint32(l1)+8)=262
goto d
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn7892(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i,j,k,l int32
_=j
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
b=Fn11443(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+16)=64
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
f=Fn36892(m,b+52,b+20)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto c
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
l=0
*_u8(a,uint32(b)+84)=uint8(l)
return
b:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
c:Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[41]))
j=Fn11970(m,i,8647430,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
}
func Fn8064(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h int32
var i int64
c=m.G0
a=c-32
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+24))=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+24
e=Fn11538(m,d,8784403,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=a+32
return
a:return
c: *(*int32)(unsafe.Add(b,uint32(a)+16))=4
i= *(*int64)(unsafe.Add(b,uint32(a)+24))
*(*int64)(unsafe.Add(b,uint32(a)+8))=i
g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
Fn8065(m,l1,g-56,8465846,5,a+8)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn8066(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h int32
var i int64
c=m.G0
a=c-32
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+24))=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+24
e=Fn11538(m,d,8784403,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=a+32
return
a:return
c: *(*int32)(unsafe.Add(b,uint32(a)+16))=4
i= *(*int64)(unsafe.Add(b,uint32(a)+24))
*(*int64)(unsafe.Add(b,uint32(a)+8))=i
g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
Fn8065(m,l1,g-56,8465796,5,a+8)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn8096(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,g,h,i,c,j,k,l,n,d int32
e=m.G0
b=e-16
m.G0=b
f=int32(*_u8(a,uint32(l0-32)))
if f&2==0{goto a
}
g=Fn13588(m,l0,l1,2,0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=0{goto a
}
*_i32(a,uint32(b))=l1
i= *_i32(a,uint32(l1)+4)
if i&64!=0{goto c
}
c=262
d: *_i32(a,uint32(b)+8)=c
j=Fn8038(m,1,l0,b,l2)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d=j
e:m.G0=b+16
return d
a:l=Fn13588(m,l0,l1,l2,l3)
a=m.M
n=m.ExcPending
if n==0{d=l
goto e
}
b:return 0
c:c=6
goto d
}
func Fn8098(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,g,h,i,c,j,k,l,d int32
e=m.G0
b=e-16
m.G0=b
f=int32(*_u8(a,uint32(l0-32)))
if f&2==0{goto a
}
g=Fn13588(m,l0,l1,2,0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=0{goto a
}
*_i32(a,uint32(b))=l1
i= *_i32(a,uint32(l1)+4)
if i&64!=0{goto c
}
c=262
d: *_i32(a,uint32(b)+8)=c
Fn8044(m,1,l0,b,l2)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
d=l2
e:m.G0=b+16
return d
a:k=Fn13558(m,l0,l1,l2,l3)
a=m.M
l=m.ExcPending
if l==0{d=k
goto e
}
b:return 0
c:c=6
goto d
}
func Fn8230(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,h,i,j,k,c,d int32
var e,l int64
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
h=Fn11538(m,g,8805266,b)
a=m.M
i=m.ExcPending
if i!=0{return
}
if h!= -1{e= *_i64(a,uint32(b)+8)
if e<0{d=2
}else{j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(j-24))
l=int64(*_i32(a,uint32(k)+8))
if e<l{c=3
}else{c=2
}
d=c
}
*_i32(a,uint32(l1)+8)=d
}else{}
m.G0=b+16
return
}
func Fn8344(m*base.Module,l0 int32)int32{a:=m.M
var c,b,e,f,g,h,i,d,j,k,l,n int32
_=g
c= *_i32(a,uint32(l0)+48)
b= *_i32(a,uint32(c-16))
e=int32(*_u8(a,uint32(b)+20))
if e&1!=0{goto b
}
i= *_i32(a,uint32(b)+16)
if i==0{goto c
}
d=l0+88
j=int32(*_u8(a,uint32(l0)+96))
if j==0{goto d
}
a:return d
b:f= *(*int32)(unsafe.Add(a,_consts[42]))
g=Fn11970(m,f,9477748,0)
a=m.M
h=m.ExcPending
if h==0{return 0
}
e:return 0
c:return 0
d:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(c-12))
Fn8303(m,d,k,l)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
goto a
goto a
}
func Fn8368(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,c,h,d,i,b,j,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
c= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(c-88))
if h==0{goto b
}
b= *_i32(a,uint32(c-8))
j=int32(*_u8(a,uint32(b)+4))
if j&64==0{goto c
}
d: *_i32(a,uint32(l1))=b
l= *_i32(a,uint32(b)+4)
if l&64!=0{goto e
}
e=262
f: *_i32(a,uint32(l1)+8)=e
return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
g:return
b:d=0
Fn13876(m,d,9057933,d)
a=m.M
i=m.ExcPending
if i!=0{goto g
}
return
c:k= *_i32(a,uint32(b))
*_i32(a,uint32(b))=k+1
goto d
e:e=6
goto f
}
func Fn8393(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,c,g,d,h,b,i,j int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
c= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(c-56))
if g== -1{goto b
}
b= *_i32(a,uint32(c-28))
*_i32(a,uint32(l1))=b
i=int32(*_u8(a,uint32(b)+4))
if i&64!=0{goto c
}
j= *_i32(a,uint32(b))
*_i32(a,uint32(b))=j+1
*_i32(a,uint32(l1)+8)=262
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
d:return
b:d=0
Fn13876(m,d,9057933,d)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
return
c: *_i32(a,uint32(l1)+8)=6
return
}
func Fn8397(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,i,d,j int32
var k int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
g=Fn11538(m,f,8805266,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g== -1{goto a
}
c= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(c-56))
if i== -1{goto c
}
k= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c-48))=k
a:m.G0=b+16
return
b:return
c:d=0
Fn13876(m,d,9057933,d)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn8399(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,i,d,j int32
var k int64
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+8
g=Fn11538(m,f,8805266,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g== -1{goto a
}
c= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(c-56))
if i== -1{goto c
}
k= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c-40))=k
a:m.G0=b+16
return
b:return
c:d=0
Fn13876(m,d,9057933,d)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
goto a
goto a
}
func Fn8453(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,f,g,h,e,i,b,j,k,c,l int32
if l2!=0{goto b
}
g= *_i32(a,uint32(l1))
h= *_i32(a,uint32(g-88))
if h==0{goto c
}
b=Fn11442(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn13459(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c= *_i32(a,uint32(l1))
l= *_i32(a,uint32(c))
*_i32(a,uint32(c))=l+1
*_i32(a,uint32(b)+64)=23409856
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=c
return b
b:d=0
Fn13876(m,d,8989971,d)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:e=0
Fn13876(m,e,9022682,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
}
func Fn8694(m*base.Module,l0 int32){a:=m.M
var j,k,b,l,e,n,c,o,f,p,g,q,h,d,i,r int32
var s,t int32
Fn9005(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+4)=9066992
*_i32(a,uint32(b))=8467170
Fn9007(m,2,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=16
m.G0=b+e
n=m.G0
c=n-e
m.G0=c
o= *(*int32)(unsafe.Add(a,_consts[43]))
f=Fn13251(m,o,8827156,13)
a=m.M
if f!=0{goto b
}
d=0
c:if d!=0{goto d
}
i=0
e: *_i32(a,uint32(c)+4)=i
*_i32(a,uint32(c))=8797401
Fn9007(m,2,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
m.G0=c+16
Fn9008(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn11006(m,l0)
a=m.M
t=m.ExcPending
if t==0{return
}
a:return
b:p= *_i32(a,uint32(f))
g= *_i32(a,uint32(p+20))
q= *(*int32)(unsafe.Add(a,_consts[44]))
if g!=0{goto f
}
h=q
g:d=h
goto c
f:h=g
goto g
d:i=d+20
goto e
}
func Fn8761(m*base.Module,l0 int32){a:=m.M
var d,c,g,h,e,i,b,j,k,f,l,n int32
d= *_i32(a,uint32(l0))
c= *_i32(a,uint32(d))
g=int32(*_u8(a,uint32(c)+4))
if g&64!=0{goto b
}
h= *_i32(a,uint32(c))
e=h-1
*_i32(a,uint32(c))=e
if e!=0{goto b
}
Fn11415(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
b:b= *_i32(a,uint32(d)+4)
if b==0{goto a
}
j=int32(*_u8(a,uint32(b)+4))
if j&64!=0{goto a
}
k= *_i32(a,uint32(b))
f=k-1
*_i32(a,uint32(b))=f
if f!=0{goto a
}
Fn11415(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
a:Fn11415(m,d)
a=m.M
n=m.ExcPending
if n==0{return
}
c:return
}
func Fn8885(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var u,v,w,c,ae,i,d,af,ag,ah,b,e,f,x,y,p int32
var g,ai,z,aj,A,ak,B,al,q,C,j,D,am,E,F,k int32
var l,G,H,an,ao,I,J,ap,aq,r,K,L,N,s,h,O int32
var ar,as,P,Q,at,au,R,S,av,aw,T,U,ax,ay,t,V int32
var W,n,X,az,aA,Y,Z,aB,o,aa,ab,ac,ad int32
u= *_i32(a,uint32(l2))
if u==0{goto b
}
v=u
w=0
c:c=Fn11122(m,v)
a=m.M
ae=m.ExcPending
if ae!=0{goto d
}
i= *_i32(a,uint32(c)+12)
d= *_i32(a,uint32(c)+16)
af=23453472
ag=23453536
ah=m.G0
b=ah-256
m.G0=b
switch int32(52){case 0:goto a
case 1:goto e
default:}
base.MemoryFill(m,b,int32(0),int32(256))
k=af
l=ag
G=52
f:H=int32(*_u8(a,uint32(k)))
an=int32(*_u8(a,uint32(l)))
ao=an-H
*_u8(a,uint32(b+H))=uint8(ao)
I=1
J=int32(*_u8(a,uint32(k+I)))
ap=int32(*_u8(a,uint32(l+I)))
aq=ap-J
*_u8(a,uint32(b+J))=uint8(aq)
r=2
K=G-r
if K!=0{k=k+r
l=l+r
G=K
goto f
}
if d==0{goto a
}
L=d&3
N=0
if 4<=uint32(d){goto g
}
V=N
h:W=L
n=i+V
i:X=int32(*_u8(a,uint32(n)))
az=int32(*_u8(a,uint32(b+X)))
aA=az+X
*_u8(a,uint32(n))=uint8(aA)
Y=1
Z=W-Y
if Z!=0{W=Z
n=n+Y
goto i
}
a:m.G0=b+256
aB= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(l3)+4)
if c!=o{goto j
}
k:ab=w+aB
ac= *_i32(a,uint32(l2))
if ac!=0{v=ac
w=ab
goto c
}
ad=ab
l:if l4!=0{goto m
}
n:return 2
b:ad=0
goto l
d:return 0
e:if d==0{goto a
}
e=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
f=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
x=d&3
y=0
if 4<=uint32(d){goto o
}
C=y
p:j=i+C
D=x
q:am=int32(*_u8(a,uint32(j)))
if f==am{goto r
}
s:E=1
F=D-E
if F!=0{j=j+E
D=F
goto q
}
goto a
o:p=y
t:g=i+p
ai=int32(*_u8(a,uint32(g)))
if f==ai{goto u
}
v:z=g+1
aj=int32(*_u8(a,uint32(z)))
if f==aj{goto w
}
x:A=g+2
ak=int32(*_u8(a,uint32(A)))
if f==ak{goto y
}
z:B=g+3
al=int32(*_u8(a,uint32(B)))
if f==al{goto A
}
B:q=p+4
if d&-4!=q{p=q
goto t
}
if x==0{goto a
}
C=q
goto p
u: *_u8(a,uint32(g))=uint8(e)
goto v
w: *_u8(a,uint32(z))=uint8(e)
goto x
y: *_u8(a,uint32(A))=uint8(e)
goto z
A: *_u8(a,uint32(B))=uint8(e)
goto B
r: *_u8(a,uint32(j))=uint8(e)
goto s
g:s=N
C:h=i+s
O=int32(*_u8(a,uint32(h)))
ar=int32(*_u8(a,uint32(b+O)))
as=ar+O
*_u8(a,uint32(h))=uint8(as)
P=h+1
Q=int32(*_u8(a,uint32(P)))
at=int32(*_u8(a,uint32(b+Q)))
au=at+Q
*_u8(a,uint32(P))=uint8(au)
R=h+2
S=int32(*_u8(a,uint32(R)))
av=int32(*_u8(a,uint32(b+S)))
aw=av+S
*_u8(a,uint32(R))=uint8(aw)
T=h+3
U=int32(*_u8(a,uint32(T)))
ax=int32(*_u8(a,uint32(b+U)))
ay=ax+U
*_u8(a,uint32(T))=uint8(ay)
t=s+4
if d&-4!=t{s=t
goto C
}
if L==0{goto a
}
V=t
goto h
j: *_i32(a,uint32(c))=0
*_i32(a,uint32(c)+4)=o
if o!=0{goto D
}
aa=l3
E: *_i32(a,uint32(aa))=c
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(l3)+4)=c
goto k
D:aa=o
goto E
m: *_i32(a,uint32(l4))=ad
goto n
}
func Fn8887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var u,v,w,c,ae,i,d,af,ag,ah,b,e,f,x,y,p int32
var g,ai,z,aj,A,ak,B,al,q,C,j,D,am,E,F,k int32
var l,G,H,an,ao,I,J,ap,aq,r,K,L,N,s,h,O int32
var ar,as,P,Q,at,au,R,S,av,aw,T,U,ax,ay,t,V int32
var W,n,X,az,aA,Y,Z,aB,o,aa,ab,ac,ad int32
u= *_i32(a,uint32(l2))
if u==0{goto b
}
v=u
w=0
c:c=Fn11122(m,v)
a=m.M
ae=m.ExcPending
if ae!=0{goto d
}
i= *_i32(a,uint32(c)+12)
d= *_i32(a,uint32(c)+16)
af=23453600
ag=23453632
ah=m.G0
b=ah-256
m.G0=b
switch int32(26){case 0:goto a
case 1:goto e
default:}
base.MemoryFill(m,b,int32(0),int32(256))
k=af
l=ag
G=26
f:H=int32(*_u8(a,uint32(k)))
an=int32(*_u8(a,uint32(l)))
ao=an-H
*_u8(a,uint32(b+H))=uint8(ao)
I=1
J=int32(*_u8(a,uint32(k+I)))
ap=int32(*_u8(a,uint32(l+I)))
aq=ap-J
*_u8(a,uint32(b+J))=uint8(aq)
r=2
K=G-r
if K!=0{k=k+r
l=l+r
G=K
goto f
}
if d==0{goto a
}
L=d&3
N=0
if 4<=uint32(d){goto g
}
V=N
h:W=L
n=i+V
i:X=int32(*_u8(a,uint32(n)))
az=int32(*_u8(a,uint32(b+X)))
aA=az+X
*_u8(a,uint32(n))=uint8(aA)
Y=1
Z=W-Y
if Z!=0{W=Z
n=n+Y
goto i
}
a:m.G0=b+256
aB= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(l3)+4)
if c!=o{goto j
}
k:ab=w+aB
ac= *_i32(a,uint32(l2))
if ac!=0{v=ac
w=ab
goto c
}
ad=ab
l:if l4!=0{goto m
}
n:return 2
b:ad=0
goto l
d:return 0
e:if d==0{goto a
}
e=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
f=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
x=d&3
y=0
if 4<=uint32(d){goto o
}
C=y
p:j=i+C
D=x
q:am=int32(*_u8(a,uint32(j)))
if f==am{goto r
}
s:E=1
F=D-E
if F!=0{j=j+E
D=F
goto q
}
goto a
o:p=y
t:g=i+p
ai=int32(*_u8(a,uint32(g)))
if f==ai{goto u
}
v:z=g+1
aj=int32(*_u8(a,uint32(z)))
if f==aj{goto w
}
x:A=g+2
ak=int32(*_u8(a,uint32(A)))
if f==ak{goto y
}
z:B=g+3
al=int32(*_u8(a,uint32(B)))
if f==al{goto A
}
B:q=p+4
if d&-4!=q{p=q
goto t
}
if x==0{goto a
}
C=q
goto p
u: *_u8(a,uint32(g))=uint8(e)
goto v
w: *_u8(a,uint32(z))=uint8(e)
goto x
y: *_u8(a,uint32(A))=uint8(e)
goto z
A: *_u8(a,uint32(B))=uint8(e)
goto B
r: *_u8(a,uint32(j))=uint8(e)
goto s
g:s=N
C:h=i+s
O=int32(*_u8(a,uint32(h)))
ar=int32(*_u8(a,uint32(b+O)))
as=ar+O
*_u8(a,uint32(h))=uint8(as)
P=h+1
Q=int32(*_u8(a,uint32(P)))
at=int32(*_u8(a,uint32(b+Q)))
au=at+Q
*_u8(a,uint32(P))=uint8(au)
R=h+2
S=int32(*_u8(a,uint32(R)))
av=int32(*_u8(a,uint32(b+S)))
aw=av+S
*_u8(a,uint32(R))=uint8(aw)
T=h+3
U=int32(*_u8(a,uint32(T)))
ax=int32(*_u8(a,uint32(b+U)))
ay=ax+U
*_u8(a,uint32(T))=uint8(ay)
t=s+4
if d&-4!=t{s=t
goto C
}
if L==0{goto a
}
V=t
goto h
j: *_i32(a,uint32(c))=0
*_i32(a,uint32(c)+4)=o
if o!=0{goto D
}
aa=l3
E: *_i32(a,uint32(aa))=c
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(l3)+4)=c
goto k
D:aa=o
goto E
m: *_i32(a,uint32(l4))=ad
goto n
}
func Fn8889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var u,v,w,c,ae,i,d,af,ag,ah,b,e,f,x,y,p int32
var g,ai,z,aj,A,ak,B,al,q,C,j,D,am,E,F,k int32
var l,G,H,an,ao,I,J,ap,aq,r,K,L,N,s,h,O int32
var ar,as,P,Q,at,au,R,S,av,aw,T,U,ax,ay,t,V int32
var W,n,X,az,aA,Y,Z,aB,o,aa,ab,ac,ad int32
u= *_i32(a,uint32(l2))
if u==0{goto b
}
v=u
w=0
c:c=Fn11122(m,v)
a=m.M
ae=m.ExcPending
if ae!=0{goto d
}
i= *_i32(a,uint32(c)+12)
d= *_i32(a,uint32(c)+16)
af=23453632
ag=23453600
ah=m.G0
b=ah-256
m.G0=b
switch int32(26){case 0:goto a
case 1:goto e
default:}
base.MemoryFill(m,b,int32(0),int32(256))
k=af
l=ag
G=26
f:H=int32(*_u8(a,uint32(k)))
an=int32(*_u8(a,uint32(l)))
ao=an-H
*_u8(a,uint32(b+H))=uint8(ao)
I=1
J=int32(*_u8(a,uint32(k+I)))
ap=int32(*_u8(a,uint32(l+I)))
aq=ap-J
*_u8(a,uint32(b+J))=uint8(aq)
r=2
K=G-r
if K!=0{k=k+r
l=l+r
G=K
goto f
}
if d==0{goto a
}
L=d&3
N=0
if 4<=uint32(d){goto g
}
V=N
h:W=L
n=i+V
i:X=int32(*_u8(a,uint32(n)))
az=int32(*_u8(a,uint32(b+X)))
aA=az+X
*_u8(a,uint32(n))=uint8(aA)
Y=1
Z=W-Y
if Z!=0{W=Z
n=n+Y
goto i
}
a:m.G0=b+256
aB= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(l3)+4)
if c!=o{goto j
}
k:ab=w+aB
ac= *_i32(a,uint32(l2))
if ac!=0{v=ac
w=ab
goto c
}
ad=ab
l:if l4!=0{goto m
}
n:return 2
b:ad=0
goto l
d:return 0
e:if d==0{goto a
}
e=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
f=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
x=d&3
y=0
if 4<=uint32(d){goto o
}
C=y
p:j=i+C
D=x
q:am=int32(*_u8(a,uint32(j)))
if f==am{goto r
}
s:E=1
F=D-E
if F!=0{j=j+E
D=F
goto q
}
goto a
o:p=y
t:g=i+p
ai=int32(*_u8(a,uint32(g)))
if f==ai{goto u
}
v:z=g+1
aj=int32(*_u8(a,uint32(z)))
if f==aj{goto w
}
x:A=g+2
ak=int32(*_u8(a,uint32(A)))
if f==ak{goto y
}
z:B=g+3
al=int32(*_u8(a,uint32(B)))
if f==al{goto A
}
B:q=p+4
if d&-4!=q{p=q
goto t
}
if x==0{goto a
}
C=q
goto p
u: *_u8(a,uint32(g))=uint8(e)
goto v
w: *_u8(a,uint32(z))=uint8(e)
goto x
y: *_u8(a,uint32(A))=uint8(e)
goto z
A: *_u8(a,uint32(B))=uint8(e)
goto B
r: *_u8(a,uint32(j))=uint8(e)
goto s
g:s=N
C:h=i+s
O=int32(*_u8(a,uint32(h)))
ar=int32(*_u8(a,uint32(b+O)))
as=ar+O
*_u8(a,uint32(h))=uint8(as)
P=h+1
Q=int32(*_u8(a,uint32(P)))
at=int32(*_u8(a,uint32(b+Q)))
au=at+Q
*_u8(a,uint32(P))=uint8(au)
R=h+2
S=int32(*_u8(a,uint32(R)))
av=int32(*_u8(a,uint32(b+S)))
aw=av+S
*_u8(a,uint32(R))=uint8(aw)
T=h+3
U=int32(*_u8(a,uint32(T)))
ax=int32(*_u8(a,uint32(b+U)))
ay=ax+U
*_u8(a,uint32(T))=uint8(ay)
t=s+4
if d&-4!=t{s=t
goto C
}
if L==0{goto a
}
V=t
goto h
j: *_i32(a,uint32(c))=0
*_i32(a,uint32(c)+4)=o
if o!=0{goto D
}
aa=l3
E: *_i32(a,uint32(aa))=c
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(l3)+4)=c
goto k
D:aa=o
goto E
m: *_i32(a,uint32(l4))=ad
goto n
}
func Fn8969(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,f,b,h,i,c,g,d int32
a=Fn38006(m,l0,l1)
e=m.M
f=base.B2i32(a!=0)
if l0==a{d=f
goto a
}
if a==0{d=f
goto a
}
b=a
d:h=int32(*(*uint8)(unsafe.Add(e,uint32(b-1))))
if h!=10{goto b
}
i=int32(*(*uint8)(unsafe.Add(e,uint32(b-2))))
if i!=13{goto b
}
return 1
a:return d
c:d=g
goto a
b:c=Fn38006(m,b+1,l1)
e=m.M
g=base.B2i32(c!=0)
if l0==c{d=g
goto a
}
if c!=0{b=c
goto d
}
goto c
goto c
}
func Fn9060(m*base.Module,l0 int32)int32{a:=m.M
var g,b,d,h,i,j,e,k,l,n,o,f,c int32
g=m.G0
b=g-16
m.G0=b
d= *_i32(a,uint32(l0)+4)
if d==0{c= -1
goto a
}
h= *_i32(a,uint32(d))
i= *(*int32)(unsafe.Add(a,_consts[49]))
j= *(*int32)(unsafe.Add(a,_consts[50]))
e=Fn13503(m,h,0,i,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if e==0{c= -1
goto a
}
l=Fn11115(m,e,536870917,b+12,1)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o= *_i32(a,uint32(b)+12)
if l!=0{goto c
}
f=o
d:c=f
a:m.G0=b+16
return c
b:return 0
c:f= -1
goto d
}
func Fn9562(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,c,i,j,d,k,e,l,f int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-4))
if c!=0{goto b
}
d=9022647
c:Fn13876(m,0,d,0)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
return
a:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
d:return
e:e= *_i32(a,uint32(b-16))
if e==0{goto f
}
l= *_i32(a,uint32(e)+44)
f=l
g:if uint32(f-5)<=2{goto h
}
*_i32(a,uint32(l1)+8)=2
return
b:i= *_i32(a,uint32(b-8))
j= *_i32(a,uint32(c)+12)
if i==j{goto e
}
d=9047372
goto c
f:f=0
goto g
h: *_i32(a,uint32(l1)+8)=3
return
}
func Fn9567(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,c,d,i,j,e,k,l,f,n,o int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
c=b-4
d= *_i32(a,uint32(c))
if d!=0{goto d
}
e=9022647
e:Fn13876(m,0,e,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
f:l= *_i32(a,uint32(b-16))
f= *_i32(a,uint32(l))
if f!=0{goto g
}
b:return
d:i= *_i32(a,uint32(b-8))
j= *_i32(a,uint32(d)+12)
if i==j{goto f
}
e=9047372
goto e
g:n= *_i32(a,uint32(c))
Fn9555(m,l1,n,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn9568(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,c,d,i,j,e,k,l,f,n,o int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
c=b-4
d= *_i32(a,uint32(c))
if d!=0{goto d
}
e=9022647
e:Fn13876(m,0,e,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
f:l= *_i32(a,uint32(b-16))
f= *_i32(a,uint32(l)+4)
if f!=0{goto g
}
b:return
d:i= *_i32(a,uint32(b-8))
j= *_i32(a,uint32(d)+12)
if i==j{goto f
}
e=9047372
goto e
g:n= *_i32(a,uint32(c))
Fn9555(m,l1,n,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn9569(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,b,c,d,i,j,e,k,l,f,n,o int32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
c=b-4
d= *_i32(a,uint32(c))
if d!=0{goto d
}
e=9022647
e:Fn13876(m,0,e,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
c:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
f:l= *_i32(a,uint32(b-16))
f= *_i32(a,uint32(l)+8)
if f!=0{goto g
}
b:return
d:i= *_i32(a,uint32(b-8))
j= *_i32(a,uint32(d)+12)
if i==j{goto f
}
e=9047372
goto e
g:n= *_i32(a,uint32(c))
Fn9555(m,l1,n,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn9707(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,c,g,d,e int32
f= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+4)
c=Fn11462(m,(b+28)&-8)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d=c+20
if b!=0{base.MemoryCopy(m,d,f,b)
}else{}
*_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=c
e=0
*_u8(a,uint32(b+d))=uint8(e)
return e
}
func Fn9820(m*base.Module)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
_=i
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *(*int32)(unsafe.Add(a,_consts[51]))
if b!=0{goto b
}
c:i=28090760
j= *(*int32)(unsafe.Add(a,_consts[52]))
*(*int32)(unsafe.Add(a,_consts[53]))=j
*(*int32)(unsafe.Add(a,_consts[52]))=7665
c=0
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b: *(*int32)(unsafe.Add(a,_consts[51]))=0
g=m.T0[b].(func(*base.Module)int32)(m)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
if g!=0{c= -1
goto d
}
goto c
e:return 0
}
func Fn9883(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p int32
_,_,_=f,i,l
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0))
switch d-1{case 0:goto c
case 1:goto d
default:}
o= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b))=o
Fn9927(m,7,0,9296876,9567204,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b:m.G0=b+16
return
d:h= *_i32(a,uint32(l0)+8)
i=Fn15025(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+4)
l=Fn37923(m,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
c:e= *_i32(a,uint32(l0)+4)
f=Fn37923(m,e)
a=m.M
g=m.ExcPending
if g==0{goto b
}
a:return
}
func Fn9902(m*base.Module,l0 int32)int32{a:=m.M
var i,p,q,x,j,b,r,k,d,y,z,A,B,C,D,E int32
var f,F,G,l,s,h,H,t,u,v,I,n,c,w,e,J int32
var K,L,N,O,P,Q,g,R,S,o int32
_,_=F,R
i=0
*(*int32)(unsafe.Add(a,_consts[54]))=i
p=44
q=Fn37989(m,l0,p)
a=m.M
x=int32(*_u8(a,uint32(q)))
if x==p{goto e
}
j=i
f:if j!=0{goto g
}
c=l0
w=i
h:e=Fn37997(m,c)
a=m.M
J=Fn38000(m,c,8866974,e)
a=m.M
if J==0{goto i
}
K=Fn38000(m,c,8690115,e)
a=m.M
if K==0{g=1
goto a
}
L=Fn38000(m,c,8965893,e)
a=m.M
if L==0{goto j
}
N=Fn38000(m,c,8835718,e)
a=m.M
if N==0{goto k
}
O=Fn38000(m,c,8542833,e)
a=m.M
if O==0{goto l
}
P=Fn38000(m,c,8942718,e)
a=m.M
if P==0{goto m
}
Q=Fn38000(m,c,8993585,e)
a=m.M
if Q!=0{goto n
}
g=32
a:R=28081756
S= *(*int32)(unsafe.Add(a,_consts[54]))
*(*int32)(unsafe.Add(a,_consts[54]))=S|g
o=1
c:return base.B2i32(o^1|w==0)
e:j=q
goto f
g:b=l0
r=i
k=j
o:d=k-b
y=Fn38000(m,b,8866974,d)
a=m.M
if y==0{goto p
}
z=Fn38000(m,b,8690115,d)
a=m.M
if z==0{f=1
goto b
}
A=Fn38000(m,b,8965893,d)
a=m.M
if A==0{goto q
}
B=Fn38000(m,b,8835718,d)
a=m.M
if B==0{goto r
}
C=Fn38000(m,b,8542833,d)
a=m.M
if C==0{goto s
}
D=Fn38000(m,b,8942718,d)
a=m.M
if D==0{goto t
}
E=Fn38000(m,b,8993585,d)
a=m.M
if E!=0{goto u
}
f=32
b:F=28081756
G= *(*int32)(unsafe.Add(a,_consts[54]))
*(*int32)(unsafe.Add(a,_consts[54]))=G|f
l=1
d:s=k
v:h=s+1
H=int32(*_u8(a,uint32(h)))
if H==32{s=h
goto v
}
t=l^1+r
u=44
v=Fn37989(m,h,u)
a=m.M
I=int32(*_u8(a,uint32(v)))
if I==u{goto w
}
n=0
x:if n!=0{b=h
r=t
k=n
goto o
}
c=h
w=t
goto h
p:l=1
goto d
q:f=2
goto b
r:f=4
goto b
s:f=8
goto b
t:f=16
goto b
u:l=0
goto d
w:n=v
goto x
i:o=1
goto c
j:g=2
goto a
k:g=4
goto a
l:g=8
goto a
m:g=16
goto a
n:o=0
goto c
}
func Fn9981(m*base.Module,l0 int32)int32{a:=m.M
var B,p,C,D,b,E,g,h,q,F,G,r,e,H,s,t int32
var i,j,I,J,u,K,L,d,N,k,l,O,P,v,f,Q int32
var w,x,n,o,R,S,T,U,c,V,W,y,X,Y,z,A int32
var Z,aa int32
B= *_i32(a,uint32(l0)+8)
p=int32(*_u8(a,uint32(B)))
if base.B2i32(p!=58)&base.B2i32(p!=36)==0{goto f
}
D=0
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(D)
*_i64(a,uint32(b)+8)=4294967296
*_i64(a,uint32(b))=0
E=36
g= *_i32(a,uint32(b)+4)
if g==0{goto a
}
h= *_i32(a,uint32(b))
if h==0{goto a
}
q=1
if uint32(g-q)<uint32(h+q){goto a
}
F= *_i32(a,uint32(b)+8)
i=F
j=h
d: *_u8(a,uint32(i+j))=uint8(E)
I= *_i32(a,uint32(b)+8)
J= *_i32(a,uint32(b))
u=1
K=0
*_u8(a,uint32(I+J+u))=uint8(K)
L= *_i32(a,uint32(b))
*_i32(a,uint32(b))=L+u
d= *_i32(a,uint32(l0))
N= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(b)+4)
if k==0{goto b
}
l= *_i32(a,uint32(b))
if l==0{goto b
}
if uint32(k-1)<uint32(l+d){goto b
}
O= *_i32(a,uint32(b)+8)
n=l
o=O
e:if d!=0{goto g
}
h:R= *_i32(a,uint32(b)+8)
S= *_i32(a,uint32(b))
T=0
*_u8(a,uint32(R+S+d))=uint8(T)
U= *_i32(a,uint32(b))
*_i32(a,uint32(b))=U+d
c=b
i:V= *_i32(a,uint32(c)+8)
W= *_i32(a,uint32(c))
y=V+W
X=int32(*_u8(a,uint32(y-2)))
if X!=58{goto c
}
Y=int32(*_u8(a,uint32(y-1)))
if Y!=58{goto c
}
z= *_i32(a,uint32(c))
if 2<=uint32(z){goto j
}
c:return c
f:C= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=C+1
c=l0
goto i
a:G= *_i32(a,uint32(b)+8)
r=1025
e=Fn38025(m,G,g+r)
a=m.M
*_i32(a,uint32(b)+8)=e
H= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=H+r
s= *_i32(a,uint32(b))
if s!=0{i=e
j=s
goto d
}
t=0
*_u8(a,uint32(e))=uint8(t)
i=e
j=t
goto d
b:P= *_i32(a,uint32(b)+8)
v=d+1024
f=Fn38025(m,P,k+v)
a=m.M
*_i32(a,uint32(b)+8)=f
Q= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=Q+v
w= *_i32(a,uint32(b))
if w!=0{n=w
o=f
goto e
}
x=0
*_u8(a,uint32(f))=uint8(x)
n=x
o=f
goto e
g:base.MemoryCopy(m,n+o,N,d)
goto h
j:A=z-2
*_i32(a,uint32(c))=A
Z= *_i32(a,uint32(c)+8)
aa=0
*_u8(a,uint32(Z+A))=uint8(aa)
goto c
}
func Fn9985(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var R,k,S,c,x,d,T,p,y,l,z,A,U,g,h,B int32
var e,C,i,V,D,q,E,W,r,F,X,Y,G,H,s,t int32
var u,b,I,J,Z,K,aa,L,ab,ac,ad,ae,v,af,ag,f int32
var n,ah,N,ai,w,O,aj,j,o,ak,P,al int32
var Q int64
R=m.G0
k=R-16
m.G0=k
S= *_i32(a,uint32(l0)+20)
if S!=0{c=Fn38022(m,24)
a=m.M
Q=0
*_i64(a,uint32(c)+4)=Q
*_i32(a,uint32(c))=8884994
*_i64(a,uint32(c)+12)=Q
*_i32(a,uint32(c)+20)=0
x=0
d=Fn38022(m,20)
a=m.M
*_i32(a,uint32(d)+4)=8
*_i32(a,uint32(d))=8857443
T=Fn9952(m,9393127,6)
a=m.M
*_i32(a,uint32(d)+16)=x
*_i32(a,uint32(d)+12)=x
*_i32(a,uint32(d)+8)=T
p=c+8
for{y= *_i32(a,uint32(p))
if y!=0{p=y+12
continue
}
break
break
}
*_i32(a,uint32(p))=d
l=Fn37997(m,l2)
a=m.M
z=2
A=3
U=base.I32_div_u_s(l+z,A)
g=Fn38022(m,U<<(uint(z)%32)+4)
a=m.M
if uint32(l)<uint32(A){t=l2
u=l
b=g
}else{h=l2
B=l
e=g
for{C=int32(*_u8(a,uint32(h)))
i=2
V=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(i)%32)))+uint32(_consts[55])))
*_u8(a,uint32(e))=uint8(V)
D=1
q=4
E=int32(*_u8(a,uint32(h+D)))
W=int32(*_u8(a,uint32(C<<(uint(q)%32)&48|int32(uint32(E)>>(uint(q)%32)))+uint32(_consts[55])))
*_u8(a,uint32(e+D))=uint8(W)
r=3
F=int32(*_u8(a,uint32(h+i)))
X=int32(*_u8(a,uint32(F&63)+uint32(_consts[55])))
*_u8(a,uint32(e+r))=uint8(X)
Y=int32(*_u8(a,uint32(E<<(uint(i)%32)&60|int32(uint32(F)>>6))+uint32(_consts[55])))
*_u8(a,uint32(e+i))=uint8(Y)
G=h+r
H=e+q
s=B-r
if uint32(i)<uint32(s){h=G
B=s
e=H
continue
}
break
break
}
t=G
u=s
b=H
}
if u!=0{I=int32(*_u8(a,uint32(t)))
J=2
Z=int32(*_u8(a,uint32(int32(uint32(I)>>(uint(J)%32)))+uint32(_consts[55])))
*_u8(a,uint32(b))=uint8(Z)
K=I<<4&48
if u==J{aa=61
*_u8(a,uint32(b)+3)=uint8(aa)
L=int32(*_u8(a,uint32(t)+1))
ab=int32(*_u8(a,uint32(int32(uint32(L)>>4)|K)+uint32(_consts[55])))
*_u8(a,uint32(b)+1)=uint8(ab)
ac=int32(*_u8(a,uint32(L<<2&60)+uint32(_consts[55])))
*_u8(a,uint32(b)+2)=uint8(ac)
}else{ad=15677
*_u16(a,uint32(b)+2)=uint16(ad)
ae=int32(*_u8(a,uint32(K)+uint32(_consts[55])))
*_u8(a,uint32(b)+1)=uint8(ae)
}
v=b+4
}else{v=b
}
af=0
*_u8(a,uint32(v))=uint8(af)
*_i32(a,uint32(k+12))=v-g
ag= *_i32(a,uint32(k)+12)
f=Fn38022(m,16)
a=m.M
*_i32(a,uint32(f)+8)=0
*_i32(a,uint32(f)+4)=1
n= *_i32(a,uint32(c)+4)
if n!=0{ah= *_i32(a,uint32(n)+4)
if ah==0{}else{N= *_i32(a,uint32(n))
if N==0{}else{Fn38023(m,N)
a=m.M
}
}
Fn38023(m,n)
a=m.M
}else{}
*_i32(a,uint32(f)+12)=ag
*_i32(a,uint32(f))=g
*_i32(a,uint32(c)+4)=f
ai=Fn38006(m,g,9357596)
a=m.M
if ai==0{}else{*_i32(a,uint32(f)+8)=1
}
w=l1+12
for{O= *_i32(a,uint32(w))
if O!=0{w=O+16
continue
}
break
break
}
*_i32(a,uint32(w))=c
}else{aj=Fn37997(m,l2)
a=m.M
j=Fn38022(m,16)
a=m.M
*_i64(a,uint32(j)+4)=1
o= *_i32(a,uint32(l1)+4)
if o!=0{ak= *_i32(a,uint32(o)+4)
if ak==0{}else{P= *_i32(a,uint32(o))
if P==0{}else{Fn38023(m,P)
a=m.M
}
}
Fn38023(m,o)
a=m.M
}else{}
*_i32(a,uint32(j)+12)=aj
*_i32(a,uint32(j))=l2
*_i32(a,uint32(l1)+4)=j
al=Fn38006(m,l2,9357596)
a=m.M
if al!=0{*_i32(a,uint32(j)+8)=1
}else{}
}
m.G0=k+16
return
}
func Fn10016(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,r,b,s,e,k,t,u,v,w,l,c,f,g,x,y int32
var n,d,z,o,p,h,i,A,B,C,D,q,E int32
_=v
j=0
r=m.G0
b=r-32
m.G0=b
s= *_i32(a,uint32(l0))
if s!=0{goto c
}
d:m.G0=b+32
return
c:e=j
k=j
e:t= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(t+e))
*_i32(a,uint32(b))=u
v=Fn11088(m,b+16,15,9360595,b)
a=m.M
w=m.ExcPending
if w!=0{goto f
}
l=b+16
c=Fn37997(m,l)
a=m.M
f= *_i32(a,uint32(l1)+4)
if f==0{goto a
}
g= *_i32(a,uint32(l1))
if g==0{goto a
}
if uint32(f-1)<uint32(c+g){goto a
}
x= *_i32(a,uint32(l1)+8)
h=x
i=g
b:if c!=0{goto g
}
h:A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l1))
C=0
*_u8(a,uint32(A+B+c))=uint8(C)
D= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=D+c
q=k+1
E= *_i32(a,uint32(l0))
if uint32(q)<uint32(E){e=e+4
k=q
goto e
}
goto d
f:return
a:y= *_i32(a,uint32(l1)+8)
n=c+1024
d=Fn38025(m,y,f+n)
a=m.M
*_i32(a,uint32(l1)+8)=d
z= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=z+n
o= *_i32(a,uint32(l1))
if o!=0{h=d
i=o
goto b
}
p=0
*_u8(a,uint32(d))=uint8(p)
h=d
i=p
goto b
g:base.MemoryCopy(m,h+i,l,c)
goto h
}
func Fn10037(m*base.Module,l0 int32)int32{a:=m.M
var o,p,e,i,q,r,f,s,t,u,v,b,c,w,j,k int32
var g,d,l,n,x,y,h,z,A,B int32
o=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if o==0{goto e
}
e= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+12)
q= *(*int32)(unsafe.Add(a,_consts[57]))
r= *_i32(a,uint32(i+q<<2+132))
if r!=0{h=e
goto b
}
f= *_i32(a,uint32(e)+20)
Fn10036(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(i)+104)
u=Fn10025(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b= *_i32(a,uint32(u)+12)
c= *_i32(a,uint32(b))
if uint32(f)<uint32(c){goto f
}
j=1
k=f+j
g=Fn38024(m,j,k)
a=m.M
d= *_i32(a,uint32(b)+4)
if c!=0{goto g
}
if d==0{goto c
}
d:Fn38023(m,d)
a=m.M
c: *_i32(a,uint32(b))=k
*_i32(a,uint32(b)+4)=g
l=g
h:n=f+l
x=int32(*_u8(a,uint32(n)))
y=x|1
*_u8(a,uint32(n))=uint8(y)
h=e
b:z=int32(*_u8(a,uint32(h)+24))
A=Fn9916(m,z,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return A
e:p= *_i32(a,uint32(l0))
h=p
goto b
a:return 0
f:w= *_i32(a,uint32(b)+4)
l=w
goto h
g:if d==0{goto c
}
if c==0{goto d
}
base.MemoryCopy(m,g,d,c)
goto d
}
func Fn10041(m*base.Module,l0 int32){a:=m.M
var b,c,g,d,h,e,i,j,k,f,l,n,o int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+4)
if c&64!=0{goto a
}
g= *_i32(a,uint32(b))
d=g-1
*_i32(a,uint32(b))=d
if d!=0{goto a
}
if c&128!=0{goto c
}
Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
a:e= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(e)+4)
Fn38023(m,i)
a=m.M
Fn38023(m,e)
a=m.M
j= *_i32(a,uint32(l0)+8)
Fn9893(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
f= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(f)+4)
Fn38023(m,l)
a=m.M
Fn38023(m,f)
a=m.M
n= *_i32(a,uint32(l0)+16)
Fn9893(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
Fn38023(m,l0)
a=m.M
return
c:Fn38023(m,b)
a=m.M
goto a
b:return
}
func Fn10257(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
e= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=b+12
f=Fn11538(m,d,9242667,b)
a=m.M
g=m.ExcPending
if g!=0{return
}
if f!= -1{h= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(h))
j= *_i32(a,uint32(i-288))
k= *_i32(a,uint32(j)+12)
l= *_i32(a,uint32(k)+84)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(l)
}else{}
m.G0=b+16
return
}
func Fn10442(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,d,S,l,T,p,g,n,U,q,V,W,r,h,s int32
var X,e,f,t,Y,o,u,v,Z,w,aa,x,y,z,i,A int32
var j,B,C,D,E,F,G,b,c,H,I,J,K,L,N,O int32
var P int32
var k,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4+80)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
k=0
*_i64(a,uint32(d))=k
*_i64(a,uint32(d)+24)=k
*_i64(a,uint32(d)+16)=k
*_i64(a,uint32(d)+8)=k
*_i32(a,uint32(d)+4)=28085840
l=d+32
Fn13598(m,l,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
p=0
*_i32(a,uint32(l)+24)=p
g= *_i32(a,uint32(l0)+24)
if g==p{goto a
}
n=d+64
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
q= *_i32(a,uint32(l0)+216)
if q==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[8]))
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
F=n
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
a: *_i64(a,uint32(d)+16)= -1
return l
b:return 0
c:r=l0+32
goto d
e:e=n
f=h
i:t=4
Y= *_i32(a,uint32(f+t))
o= *_i32(a,uint32(f))
u=8
v= *_i32(a,uint32(f+u))
*_i32(a,uint32(e+u))=v
*_i32(a,uint32(e+t))=Y
*_i32(a,uint32(e))=o
if v&65280!=0{goto j
}
k:w=12
aa= *_i32(a,uint32(f+w))
*_i32(a,uint32(e+w))=aa
x=16
y=f+x
if y!=s{e=e+x
f=y
goto i
}
goto a
j:Z= *_i32(a,uint32(o))
*_i32(a,uint32(o))=Z+1
goto k
f:i=n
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
func Fn10458(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
e=Fn11538(m,d,8685424,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
g= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(g))
i= *(*int32)(unsafe.Add(a,_consts[59]))
j=Fn13504(m,h,8399737,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto b
}
l= *_i32(a,uint32(b)+12)
n= *_i32(a,uint32(l))
Fn13501(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+16
return
a:return
}
func Fn10551(m*base.Module,l0 int32){a:=m.M
var b,d,g,e,c,h,i,f int32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:return
b:d= *_i32(a,uint32(l0))
if uint32(d)<uint32(b){goto d
}
e:e=d
a:c= *_i32(a,uint32(e)+8)
Fn11415(m,e)
a=m.M
h=m.ExcPending
if h!=0{goto f
}
*_i32(a,uint32(l0))=c
i= *_i32(a,uint32(c)+4)
if uint32(b)<=uint32(c){e=c
goto a
}
if uint32(i)<uint32(b){e=c
goto a
}
f=c
g: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(f))=b
goto c
d:g= *_i32(a,uint32(d)+4)
if uint32(b)<=uint32(g){f=d
goto g
}
goto e
f:return
}
func Fn10664(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,g,h,a,i,j int32
c=l1
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
g= *(*int32)(unsafe.Add(b,_consts[60]))
h= *(*int32)(unsafe.Add(b,_consts[61]))
a=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,1,g<<2+88,c)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)))=l0
*(*uint8)(unsafe.Add(b,uint32(a)+4))=uint8(c)
base.MemoryCopy(m,a+8,int32(27830236),int32(80))
}else{}
j=m.G0
m.G0=j+32
return a
}
}
func Fn10696(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,b,i,j,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0!=0{goto c
}
d:p=m.G0
m.G0=p+32
return
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(f)+64)
m.T0[g].(func(*base.Module,int32))(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b= *_i32(a,uint32(l0))
if b!=0{goto e
}
f:l=int32(*_u8(a,uint32(l0)+12))
n= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[n].(func(*base.Module,int32,int32))(m,l0,l)
a=m.M
o=m.ExcPending
if o==0{goto d
}
a:return
e:i=int32(*_u8(a,uint32(l0)+12))
j= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[j].(func(*base.Module,int32,int32))(m,b,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0))=0
goto f
}
func Fn10788(m*base.Module,l0 int32)int32{a:=m.M
var i,j,k,b,f,l,n,c,d,g,o,p,e,h,q int32
i=m.G0
j=m.G4
if i-j<65536{goto d
}
k=m.G0
m.G0=k-32
b= *_i32(a,uint32(l0)+24)
if b==0{goto a
}
f= *_i32(a,uint32(b)+12)
if f==0{goto a
}
l=m.T0[f].(func(*base.Module,int32)int32)(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
h=l
e:q=m.G0
m.G0=q+32
return h
d:base.Wasm_trap_unreachable()
for{}
a:c=0
d= *_i32(a,uint32(l0)+28)
if d==c{e=c
goto c
}
g= *_i32(a,uint32(d)+12)
if g==0{e=c
goto c
}
o=m.T0[g].(func(*base.Module,int32)int32)(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
e=o
c:h=e
goto e
b:return 0
}
func Fn10865(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,i,j,c,d,k,l,n,o int32
e=m.G0
f=m.G4
if e-f<65536{base.Wasm_trap_unreachable()
for{}
}else{g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+788)
i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l0)+136)
c= *_i32(a,uint32(l0))
d=1
*_u8(a,uint32(b)+15)=uint8(d)
k= *_i32(a,uint32(c)+8)
l= *_i32(a,uint32(k)+52)
n=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,c,i,b+11,d,h,j)
a=m.M
o=m.ExcPending
if o!=0{return 0
}
m.G0=b+16
return n
}
}
func Fn10883(m*base.Module,l0 int32)int32{a:=m.M
var e,d,h,b,c,i,f,j,k,g int32
e=0
d=Fn13814(m,l0,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d!=0{goto b
}
g=e
c:return g
a:return 0
b:b=Fn37997(m,d)
a=m.M
c=Fn11462(m,(b+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(c)+16)=b
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
f=c+20
if b!=0{goto d
}
e:j=0
*_u8(a,uint32(b+f))=uint8(j)
Fn11415(m,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g=c
goto c
d:base.MemoryCopy(m,f,d,b)
goto e
}
func Fn11071(m*base.Module){a:=m.M
var e,f,g,b,h,c,i,d int32
Fn11070(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[63]))
if f!=0{goto b
}
c:b= *(*int32)(unsafe.Add(a,_consts[64]))
if b!=0{goto d
}
e:c= *(*int32)(unsafe.Add(a,_consts[65]))
if c!=0{goto f
}
g:d=0
*(*uint16)(unsafe.Add(a,_consts[66]))=uint16(d)
*(*int64)(unsafe.Add(a,_consts[67]))=0
*(*uint8)(unsafe.Add(a,_consts[68]))=uint8(d)
return
a:return
b:Fn11052(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto c
d:Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[64]))=0
goto e
f:Fn11415(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[65]))=0
goto g
}
func Fn11111(m*base.Module,l0 int32)int32{a:=m.M
var g,b,h,i,j,k,c,l,n,d,o,e int32
var f int64
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+24)
i=Fn13250(m,h+48,8637915,17)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l0)+24)
c=0
Fn12023(m,i,l0+8,k,b,c,c,c,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(b)+8))
if n==4{goto b
}
Fn13803(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e= -1
c:m.G0=b+16
return e
a:return 0
b:f= *_i64(a,uint32(b))
if f<0{goto d
}
d=base.I32_wrap_i64(f)
e:e=d
goto c
d:d= -1
goto e
}
func Fn11147(m*base.Module,l0 int32)int32{a:=m.M
var b,e,d,f,c,g,h,i,j,k int32
b=Fn11435(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b)+8)=1
d=0
*_i32(a,uint32(b)+4)=d
f= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(b))=f
c=Fn11205(m,23672860,b,d,9137603)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(c)+100)
*_i32(a,uint32(c)+100)=h|2
i= *_i32(a,uint32(c)+4)
j=int32(*_u8(a,uint32(l0)+4))
if j&64==0{goto b
}
c: *_i32(a,uint32(i))=l0
return c
a:return 0
b:k= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=k+1
goto c
}
func Fn11169(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,l,f,c,n,o,p,g,d,h,q,i,e,r,s,j int32
var k int32
b= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(b)+8)
f=20
if l&f!=f{goto b
}
c:base.MemoryCopy(m,l1,b+24,int32(144))
k=0
d:return k
b:c= *_i32(a,uint32(b))
if c!=0{goto e
}
q= *_i32(a,uint32(b)+4)
i=q
f:e=Fn14066(m,i,b+24)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
s= *_i32(a,uint32(b)+8)
if e!=0{goto h
}
j=4
i: *_i32(a,uint32(b)+8)=s&-5|j
if e!=0{k=e
goto d
}
goto c
e:n= *_i32(a,uint32(c)+68)
if n<0{goto j
}
p=Fn37920(m,c)
a=m.M
g= *_i32(a,uint32(c)+56)
if p==0{d=g
goto a
}
Fn37921(m,c)
a=m.M
d=g
a:if d<0{goto k
}
h=d
l:i=h
goto f
j:o= *_i32(a,uint32(c)+56)
d=o
goto a
k: *(*int32)(unsafe.Add(a,_consts[69]))=8
h= -1
goto l
g:return 0
h:j=0
goto i
}
func Fn11199(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,b,i,c,j,d,k int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[70]))
h= *_i32(a,uint32(l0)+16)
b=Fn11640(m,g,h,8551057,6,1,0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
c= *_i32(a,uint32(b))
j= *_i32(a,uint32(b)+4)
d= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=d
*_i32(a,uint32(l1)+4)=j
*_i32(a,uint32(l1))=c
if d&65280!=0{goto c
}
d:return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
b:return
c:k= *_i32(a,uint32(c))
*_i32(a,uint32(c))=k+1
goto d
}
func Fn11217(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,g,c,h,i,j,k,l,n,d,o,e int32
b=0
if l2==b{e=b
goto a
}
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f))
if g==0{goto c
}
i= *_i32(a,uint32(l0)+32)
if i!=0{goto d
}
l=Fn11216(m,l0,l1,l2)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
d=l
e:if d==0{e=b
goto a
}
o= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=o| -2147483648
e=d
a:return e
c:c=0
Fn11193(m,l0,c,8,c,13,8950865,c)
a=m.M
h=m.ExcPending
if h==0{return-1
}
b:return 0
d:j=Fn11208(m,l0,l1,l2,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d=j
goto e
}
func Fn11254(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,a,c,g,h,i,d int32
var e int64
f=m.G0
a=f-32
m.G0=a
e=0
*(*int64)(unsafe.Add(b,uint32(a)+16))=e
*(*int64)(unsafe.Add(b,uint32(a)+24))=e
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
*(*int32)(unsafe.Add(b,uint32(a)+20))=l1
c=Fn11214(m,l0,8,0,a+12)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if c==0{goto b
}
Fn11193(m,l0,8697126,2,1,56,8697086,0)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
d=c
c:m.G0=a+32
return d
a:return 0
b:h= *(*int32)(unsafe.Add(b,uint32(a)+24))
d=h
goto c
}
func Fn11255(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var g,a,c,d,h,i,j,e int32
var f int64
g=m.G0
a=g-32
m.G0=a
f=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
*(*int64)(unsafe.Add(b,uint32(a)+16))=f
*(*int32)(unsafe.Add(b,uint32(a)+24))=1
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
c=8
d=Fn11214(m,l0,c,0,a+c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if d==0{goto b
}
Fn11193(m,l0,8697126,2,1,56,8697086,0)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
e=d
c:m.G0=a+32
return e
a:return 0
b:i= *(*int32)(unsafe.Add(b,uint32(a)+20))
e=i
goto c
}
func Fn11329(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,d,f,g,h,i int32
var j,k int64
b=int32(*_u8(a,uint32(l0)+8))
e=int32(*_u8(a,uint32(l1)+8))
if b!=e{goto b
}
switch b-5{case 0:goto c
default:case 2:goto d
}
h=Fn13691(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return h^1
b:return 1
d:c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l1))
if c==d{goto e
}
f=Fn13342(m,c,d,8626,1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return base.B2i32(f!=0)
c:j= *_i64(a,uint32(l0))
k= *_i64(a,uint32(l1))
return base.B2i32(j!=k)
e:return 0
a:return 0
}
func Fn11396(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,h,i,c,j,k,d,l,e,n int32
f= *(*int32)(unsafe.Add(a,_consts[71]))
b= *_i32(a,uint32(l0+f<<2+132))
g= *_i32(a,uint32(b)+44)
h= *_i32(a,uint32(l0)+68)
i=base.I32_div_s(l1-h,int32(28))
c= *_i32(a,uint32(g+i*36)+20)
if c<0{return 1
}
j= *_i32(a,uint32(b)+52)
k= *_i32(a,uint32(b)+48)
d= *_i32(a,uint32(k+c<<5)+20)
if d!=0{l= *_i32(a,uint32(d)+60)
e=l
}else{e=c
}
n=int32(*_u16(a,uint32(j+e*40)))
return base.B2i32(n&1984!=0)
}
func Fn11523(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,c,d,i,e,f,j,k,l,n,o,g,b int32
h= *(*int32)(unsafe.Add(a,_consts[2]))
c= *_i32(a,uint32(h)+32)
if c==0{goto a
}
d= *_i32(a,uint32(c)+12)
if d==0{goto a
}
i= *_i32(a,uint32(d)+4)
if!(0<=i){return 2
}
a:e=2
f=int32(*_u8(a,uint32(l0)+8))
if 6<uint32(f){b=e
goto b
}
if f==1{goto d
}
e:l=Fn13668(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
o= *(*int32)(unsafe.Add(a,_consts[32]))
if o!=0{goto f
}
g=l
g:b=g
b:return b
d:j=Fn11522(m,8787396,l1)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if j==0{b=e
goto b
}
goto e
c:return 0
f:g=2
goto g
}
func Fn11524(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,h,e,f,i,j,k,l,n,g,b int32
c= *(*int32)(unsafe.Add(a,_consts[2]))
if c==0{goto a
}
d= *_i32(a,uint32(c)+12)
if d==0{goto a
}
h= *_i32(a,uint32(d)+4)
if!(0<=h){return 2
}
a:e=2
f=int32(*_u8(a,uint32(l0)+8))
if 6<uint32(f){b=e
goto b
}
if f==1{goto d
}
e:k=Fn13668(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
n= *(*int32)(unsafe.Add(a,_consts[32]))
if n!=0{goto f
}
g=k
g:b=g
b:return b
d:i=Fn11522(m,8787396,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
if i==0{b=e
goto b
}
goto e
c:return 0
f:g=2
goto g
}
func Fn11619(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,b,i,e,c,j,f,g,k,d,l,n int32
_=l
h=m.G0
b=h-16
m.G0=b
*_i32(a,uint32(b))=l1
i= *_i32(a,uint32(l1)+4)
if i&64!=0{e=6
}else{e=262
}
*_i32(a,uint32(b)+8)=e
c=0
j= *(*int32)(unsafe.Add(a,_consts[2]))
f= *_i32(a,uint32(j)+32)
if f==c{d=c
}else{g= *_i32(a,uint32(f)+12)
if g==0{d=c
}else{k= *_i32(a,uint32(g)+4)
d=int32(uint32(k)>>31)
}
}
l=Fn11612(m,l0,b,d)
a=m.M
n=m.ExcPending
if n!=0{return
}
m.G0=b+16
return
}
func Fn11769(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,c,h int32
d= *_i32(a,uint32(l0)+28)
if d!=0{Fn11501(m)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
if f==0{}else{b= *(*int32)(unsafe.Add(a,_consts[73]))
g= *(*int32)(unsafe.Add(a,_consts[74]))
c= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(l1)+8)=c
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=b
if c&65280==0{}else{h= *_i32(a,uint32(b))
*_i32(a,uint32(b))=h+1
}
}
return
}
func Fn11772(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,c,h int32
d= *_i32(a,uint32(l0)+28)
if d!=0{Fn11501(m)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if f==0{}else{b= *(*int32)(unsafe.Add(a,_consts[76]))
g= *(*int32)(unsafe.Add(a,_consts[77]))
c= *(*int32)(unsafe.Add(a,_consts[75]))
*_i32(a,uint32(l1)+8)=c
*_i32(a,uint32(l1)+4)=g
*_i32(a,uint32(l1))=b
if c&65280==0{}else{h= *_i32(a,uint32(b))
*_i32(a,uint32(b))=h+1
}
}
return
}
func Fn11801(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,d,b,h,e,i,c,j int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
d= *_i32(a,uint32(l0)+32)
if d==0{goto a
}
b= *_i32(a,uint32(d)+12)
if b==0{goto a
}
h= *_i32(a,uint32(b)+4)
if h&12582912==4194304{goto c
}
a:e=0
Fn13876(m,e,8910268,e)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
d:return
c:c=b-48
j= *_i32(a,uint32(c))
*_i32(a,uint32(c))=j+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=c
return
}
func Fn11968(m*base.Module){a:=m.M
var b,c,f,d,g,h,i,e,j int32
b= *(*int32)(unsafe.Add(a,_consts[32]))
if b==0{goto a
}
c=0
*(*int32)(unsafe.Add(a,_consts[32]))=c
f= *_i32(a,uint32(b))
d=f-1
*_i32(a,uint32(b))=d
if d==c{goto c
}
h= *_i32(a,uint32(b)+4)
if h&-1008!=0{goto b
}
Fn13207(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
b:e= *(*int32)(unsafe.Add(a,_consts[2]))
if e==0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(e))=j
a:return
c:Fn13596(m,b)
a=m.M
g=m.ExcPending
if g==0{goto b
}
d:return
}
func Fn11991(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,i,d,j,e,k int32
f=m.G0
c=f-16
m.G0=c
*_i32(a,uint32(c)+12)=l3
b=Fn13851(m,0,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn11971(m,l0,b,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto b
}
j= *_i32(a,uint32(b))
e=j-1
*_i32(a,uint32(b))=e
if e!=0{goto b
}
if d&128!=0{goto c
}
Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:m.G0=c+16
return h
a:return 0
c:Fn38023(m,b)
a=m.M
goto b
}
func Fn12026(m*base.Module,l0 int32)int32{c:=m.M
var d,a,b,e,i,f,g,h int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if d==0{goto a
}
a=l0+20
b=d-1
b:e=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
i= *(*int32)(unsafe.Add(c,uint32(int32(uint32(e)>>3)&28)+uint32(_consts[79])))
f=int32(1)<<(uint(e)%32)&i
g=0
if f==g{goto c
}
h=1
if b!=0{a=a+h
b=b-h
goto b
}
c:return base.B2i32(f!=g)
a:return 1
}
func Fn12037(m*base.Module,l0 int32,l1 int32){b:=m.M
var f,a,g,h,c,d,e,i int32
f=m.G0
a=f-16
m.G0=a
if l1&256!=0{goto a
}
g= *(*int32)(unsafe.Add(b,_consts[32]))
if g!=0{goto c
}
*(*int32)(unsafe.Add(b,uint32(a)))=l0
c=l1&15
if c==6{goto d
}
d=9003118
e:if c==5{goto f
}
e=d
g:Fn12036(m,l1,e,a)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
a:m.G0=a+16
return
c:if l1&512!=0{goto a
}
Fn11993(m,8831522,0)
b=m.M
h=m.ExcPending
if h!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
b:return
d:d=9003064
goto e
f:e=9003140
goto g
}
func Fn12138(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,h,i,d,e,f,j,k,g,l,n,o,p int32
_=n
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c=l0+b
h=int32(*_u8(a,uint32(c)+8))
if h==0{goto b
}
d=c
c:e= *_i32(a,uint32(l1)+8)
f=l0+e
j=int32(*_u8(a,uint32(f)+8))
if j==0{goto d
}
g=f
e:l= *_i32(a,uint32(l1)+12)
n=Fn13664(m,l0+l,d,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0))
return p+28
b:Fn12090(m,b,l0)
a=m.M
i=m.ExcPending
if i==0{d=28089048
goto c
}
a:return 0
d:Fn12090(m,e,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g=28089048
goto e
}
func Fn12165(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,f,g,h,d,i,j int32
var k,l int64
b= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(l1)+4)
c=l0+e
f= *_i32(a,uint32(c)+8)
if f!=4{goto a
}
g= *_i32(a,uint32(b)+8)
if g==4{k= *_i64(a,uint32(b))
l= *_i64(a,uint32(c))
h= *_i32(a,uint32(l1)+12)
d=l0+h
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=k|l
return l1+28
}
a:i=Fn12164(m,l0,l1,c,b)
a=m.M
j=m.ExcPending
if j==0{return i
}
return 0
}
func Fn12166(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,g,h,i,d,j,k int32
var l,n int64
e= *_i32(a,uint32(l1)+8)
b=l0+e
f= *_i32(a,uint32(l1)+4)
c=l0+f
g= *_i32(a,uint32(c)+8)
if g!=4{goto a
}
h= *_i32(a,uint32(b)+8)
if h==4{l= *_i64(a,uint32(b))
n= *_i64(a,uint32(c))
i= *_i32(a,uint32(l1)+12)
d=l0+i
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=l|n
return l1+28
}
a:j=Fn12164(m,l0,l1,c,b)
a=m.M
k=m.ExcPending
if k==0{return j
}
return 0
}
func Fn12169(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,f,g,h,d,i,j int32
var k,l int64
b= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(l1)+4)
c=l0+e
f= *_i32(a,uint32(c)+8)
if f!=4{goto a
}
g= *_i32(a,uint32(b)+8)
if g==4{k= *_i64(a,uint32(b))
l= *_i64(a,uint32(c))
h= *_i32(a,uint32(l1)+12)
d=l0+h
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=k&l
return l1+28
}
a:i=Fn12168(m,l0,l1,c,b)
a=m.M
j=m.ExcPending
if j==0{return i
}
return 0
}
func Fn12170(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,g,h,i,d,j,k int32
var l,n int64
e= *_i32(a,uint32(l1)+8)
b=l0+e
f= *_i32(a,uint32(l1)+4)
c=l0+f
g= *_i32(a,uint32(c)+8)
if g!=4{goto a
}
h= *_i32(a,uint32(b)+8)
if h==4{l= *_i64(a,uint32(b))
n= *_i64(a,uint32(c))
i= *_i32(a,uint32(l1)+12)
d=l0+i
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=l&n
return l1+28
}
a:j=Fn12168(m,l0,l1,c,b)
a=m.M
k=m.ExcPending
if k==0{return j
}
return 0
}
func Fn12173(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,f,g,h,d,i,j int32
var k,l int64
b= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(l1)+4)
c=l0+e
f= *_i32(a,uint32(c)+8)
if f!=4{goto a
}
g= *_i32(a,uint32(b)+8)
if g==4{k= *_i64(a,uint32(b))
l= *_i64(a,uint32(c))
h= *_i32(a,uint32(l1)+12)
d=l0+h
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=k^l
return l1+28
}
a:i=Fn12172(m,l0,l1,c,b)
a=m.M
j=m.ExcPending
if j==0{return i
}
return 0
}
func Fn12174(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,g,h,i,d,j,k int32
var l,n int64
e= *_i32(a,uint32(l1)+8)
b=l0+e
f= *_i32(a,uint32(l1)+4)
c=l0+f
g= *_i32(a,uint32(c)+8)
if g!=4{goto a
}
h= *_i32(a,uint32(b)+8)
if h==4{l= *_i64(a,uint32(b))
n= *_i64(a,uint32(c))
i= *_i32(a,uint32(l1)+12)
d=l0+i
*_i32(a,uint32(d)+8)=4
*_i64(a,uint32(d))=l^n
return l1+28
}
a:j=Fn12172(m,l0,l1,c,b)
a=m.M
k=m.ExcPending
if k==0{return j
}
return 0
}
func Fn12183(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,h,i,d,e,f,j,k,g,l,n,o,p int32
_=n
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c=l0+b
h=int32(*_u8(a,uint32(c)+8))
if h==0{goto b
}
d=c
c:e= *_i32(a,uint32(l1)+8)
f=l0+e
j=int32(*_u8(a,uint32(f)+8))
if j==0{goto d
}
g=f
e:l= *_i32(a,uint32(l1)+12)
n=Fn13662(m,l0+l,d,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0))
return p+28
b:Fn12090(m,b,l0)
a=m.M
i=m.ExcPending
if i==0{d=28089048
goto c
}
a:return 0
d:Fn12090(m,e,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g=28089048
goto e
}
func Fn12195(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,h,i,d,e,f,j,k,g,l,n,o,p int32
_=n
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c=l0+b
h=int32(*_u8(a,uint32(c)+8))
if h==0{goto b
}
d=c
c:e= *_i32(a,uint32(l1)+8)
f=l0+e
j=int32(*_u8(a,uint32(f)+8))
if j==0{goto d
}
g=f
e:l= *_i32(a,uint32(l1)+12)
n=Fn13667(m,l0+l,d,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0))
return p+28
b:Fn12090(m,b,l0)
a=m.M
i=m.ExcPending
if i==0{d=28089048
goto c
}
a:return 0
d:Fn12090(m,e,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g=28089048
goto e
}
func Fn12399(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,c,d,g,h,e,i,b,j,k,l int32
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
d=l0+c
g=int32(*_u8(a,uint32(d)+8))
if g==0{goto a
}
e=d
b:i= *_i32(a,uint32(l1)+32)
b=l0+i
j=int32(*_u8(a,uint32(b)+8))
if j==0{goto c
}
d:Fn12382(m,l0+f,e,b,l1,l0)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
l= *_i32(a,uint32(l0))
return l+56
a:Fn12090(m,c,l0)
a=m.M
h=m.ExcPending
if h==0{e=28089048
goto b
}
e:return 0
c: *_i32(a,uint32(b)+8)=1
goto d
}
func Fn12402(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,d,e,k,b,f,l,n int32
var g,h,i int64
j= *_i32(a,uint32(l1)+4)
c=l0+j
d=int32(*_u8(a,uint32(c)+8))
if d==12{e= *_i32(a,uint32(c))
k=int32(*_u8(a,uint32(e)+8))
b=e
f=k
}else{b=c
f=d
}
if f==4{g= *_i64(a,uint32(b))
h=g+1
if h<g{*_i32(a,uint32(b)+8)=5
i=4890909195324358656
}else{i=h
}
*_i64(a,uint32(b))=i
return l1+28
}
l=Fn12403(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
return l
}
func Fn12408(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,d,e,k,b,f,l,n int32
var g,h,i int64
j= *_i32(a,uint32(l1)+4)
c=l0+j
d=int32(*_u8(a,uint32(c)+8))
if d==12{e= *_i32(a,uint32(c))
k=int32(*_u8(a,uint32(e)+8))
b=e
f=k
}else{b=c
f=d
}
if f==4{g= *_i64(a,uint32(b))
h=g-1
if g<=h{*_i32(a,uint32(b)+8)=5
i= -4332462841530417152
}else{i=h
}
*_i64(a,uint32(b))=i
return l1+28
}
l=Fn12409(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
return l
}
func Fn12794(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,h,i,j,b,k,c,l,d,n,o,p int32
*_i32(a,uint32(l0))=l1
e= *(*int32)(unsafe.Add(a,_consts[2]))
f= *_i32(a,uint32(e)+4)
g= *_i32(a,uint32(f)+12)
Fn12046(m,g,l2)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i=int32(*_u8(a,uint32(l1)+25))
if i&6==0{goto a
}
j= *_i32(a,uint32(l1)+4)
b=l0+j
k=int32(*_u8(a,uint32(b)+9))
if k==0{goto a
}
c= *_i32(a,uint32(b))
l= *_i32(a,uint32(c))
d=l-1
*_i32(a,uint32(c))=d
if d!=0{goto a
}
n= *_i32(a,uint32(b))
Fn13802(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
a: *_i32(a,uint32(l3)+8)=0
p= *_i32(a,uint32(l0))
return p
b:return 0
}
func Fn12962(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,h,i,d,e,f,j,k,g,l,n,o,p int32
_=n
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c=l0+b
h=int32(*_u8(a,uint32(c)+8))
if h==0{goto b
}
d=c
c:e= *_i32(a,uint32(l1)+8)
f=l0+e
j=int32(*_u8(a,uint32(f)+8))
if j==0{goto d
}
g=f
e:l= *_i32(a,uint32(l1)+12)
n=Fn13684(m,l0+l,d,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0))
return p+28
b:Fn12090(m,b,l0)
a=m.M
i=m.ExcPending
if i==0{d=28089048
goto c
}
a:return 0
d:Fn12090(m,e,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
g=28089048
goto e
}
func Fn13054(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,d,e int32
var b,c,f,g int64
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+8)
b= *_i64(a,uint32(l0+i))
j= *_i32(a,uint32(l1)+4)
c= *_i64(a,uint32(l0+j))
f=c+b
if base.B2i32(b<0)!=base.B2i32(f<c){g=base.I64_reinterpret_f64(base.F64_add(base.F64_convert_i64_s(c),base.F64_convert_i64_s(b)))
d=5
}else{g=f
d=4
}
e=l0+h
*_i32(a,uint32(e)+8)=d
*_i64(a,uint32(e))=g
return l1+28
}
func Fn13062(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,j,d,e int32
var b,c,f,g int64
h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l1)+4)
b= *_i64(a,uint32(l0+i))
j= *_i32(a,uint32(l1)+8)
c= *_i64(a,uint32(l0+j))
f=b-c
if base.B2i32(b<c)!=base.B2i32(f<0){g=base.I64_reinterpret_f64(base.F64_sub(base.F64_convert_i64_s(b),base.F64_convert_i64_s(c)))
d=5
}else{g=f
d=4
}
e=l0+h
*_i32(a,uint32(e)+8)=d
*_i64(a,uint32(e))=g
return l1+28
}
func Fn13073(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(f))
if l==n{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13074(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(f))
if l!=n{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13076(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(l0+f))
if l==n{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13077(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(l0+f))
if l!=n{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13079(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(f))
if base.F64_eq(l,n)!=0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13080(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(f))
if base.F64_ne(l,n)!=0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13082(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(l0+f))
if base.F64_eq(l,n)!=0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13083(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(l0+f))
if base.F64_ne(l,n)!=0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13099(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(l0+f))
if l<n{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13100(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(l0+f))
if n<=l{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13102(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(f))
if l<n{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13103(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(f))
if n<=l{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13105(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(l0+f))
if l<n{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13106(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(l0+f))
if n<=l{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13108(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(l0+f))
if base.F64_lt(l,n)!=0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13109(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(l0+f))
if base.F64_lt(l,n)==0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13111(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(f))
if base.F64_lt(l,n)!=0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13112(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(f))
if base.F64_lt(l,n)==0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13114(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(l0+f))
if base.F64_lt(l,n)!=0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13117(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(l0+f))
if l<=n{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13118(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(l0+f))
if n<l{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13120(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(f))
if l<=n{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13121(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(f))
if n<l{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13123(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(l0+f))
if l<=n{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13124(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n int64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_i64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_i64(a,uint32(l0+f))
if n<l{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13126(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(l0+f))
if base.F64_le(l,n)!=0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13127(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(l0+f))
if base.F64_le(l,n)==0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13129(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(f))
if base.F64_le(l,n)!=0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13130(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(f))
if base.F64_le(l,n)==0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13132(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
var l,n float64
_=g
e= *_i32(a,uint32(l1)+4)
l= *_f64(a,uint32(l0+e))
f= *_i32(a,uint32(l1)+8)
n= *_f64(a,uint32(l0+f))
if base.F64_le(l,n)!=0{goto a
}
g=27830836
h= *(*int32)(unsafe.Add(a,_consts[80]))
b=h-1
*(*int32)(unsafe.Add(a,_consts[80]))=b
c= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c:i=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if i==1{goto d
}
d=c
e:return d
a:return l1+56
b: *(*int32)(unsafe.Add(a,_consts[80]))=65536
m.Gophper.Yield(m)
a=m.M
goto c
d:j=Fn12112(m,l0,c)
a=m.M
k=m.ExcPending
if k==0{d=j
goto e
}
return 0
}
func Fn13337(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int64
var h,i int32
b= *_i64(a,uint32(l0)+8)
c= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=c
d= *_i64(a,uint32(l0))
e= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=e
f= *_i64(a,uint32(l0)+16)
g= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=g
h= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+24)=i
*_i64(a,uint32(l1)+8)=b
*_i64(a,uint32(l1))=d
*_i64(a,uint32(l1)+16)=f
*_i32(a,uint32(l1)+24)=h
return
}
func Fn13669(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,b,c,h,i,j,k,l,n,o,p,d int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g-32
m.G0=b
c= *_i32(a,uint32(l0))
h= *_i32(a,uint32(c)+20)
i= *_i32(a,uint32(h)+72)
j=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,c,b+16,18)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto c
}
n= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(n)+4)
*_i32(a,uint32(b))=o
Fn13870(m,4096,8787337,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=0
d:m.G0=b+32
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:l=int32(*_u8(a,uint32(b)+24))
d=base.B2i32(l==3)
goto d
}
func Fn13785(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a,e,c,d,f int32
a=Fn11465(m,1,l1,(l3+28)&-8)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=l1+l3
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
*(*int64)(unsafe.Add(b,uint32(a)))=94489280513
c=a+20
if l1!=0{base.MemoryCopy(m,c,l0,l1)
}else{}
d=l1+c
if l3!=0{base.MemoryCopy(m,d,l2,l3)
}else{}
f=0
*(*uint8)(unsafe.Add(b,uint32(d+l3)))=uint8(f)
return a
}
func Fn13797(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b=l0-4
c= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+4)=int32(1)<<(uint(c)%32)
if 8<=c{Fn38023(m,b)
a=m.M
}else{d=c<<2
e= *_i32(a,uint32(d)+uint32(_consts[82]))
*_i32(a,uint32(b))=e
*_i32(a,uint32(d)+uint32(_consts[82]))=b
}
f= *(*int32)(unsafe.Add(a,_consts[83]))
if f==l0{*(*int32)(unsafe.Add(a,_consts[83]))=0
}else{}
return
}
func Fn13836(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,d,e,h,c,i,f,j,k,l,n int32
_=l
g=m.G0
b=g-16
m.G0=b
d=1
*_i32(a,uint32(l1))=d
e=Fn13254(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c= *_i32(a,uint32(l0-8))
if c!=0{goto b
}
f=d
c: *_i32(a,uint32(b)+8)=f
j= *(*int32)(unsafe.Add(a,_consts[84]))
k= *_i32(a,uint32(j)+16)
l=Fn13286(m,e,k,b)
a=m.M
n=m.ExcPending
if n==0{m.G0=b+16
return e
}
a:return 0
b:i= *_i32(a,uint32(c))
*_i32(a,uint32(c))=i+1
*_i32(a,uint32(b))=c
f=776
goto c
}
func Fn13838(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,g,d,h,c,i,j,k int32
e= *_i32(a,uint32(l1))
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
*_i32(a,uint32(b)+64)=23773376
d= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+56)=d
h= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+52)=h
c= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+48)=c
if d&65280!=0{goto b
}
c:j=Fn13275(m,e-56,0)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(b)+80)=j
return b
}
a:return 0
b:i= *_i32(a,uint32(c))
*_i32(a,uint32(c))=i+1
goto c
}
func Fn13860(m*base.Module){a:=m.M
var d,e,c,b,f,g int32
d= *(*int32)(unsafe.Add(a,_consts[85]))
if d==0{goto b
}
c=1
*(*uint8)(unsafe.Add(a,_consts[86]))=uint8(c)
b=0
*(*int32)(unsafe.Add(a,_consts[87]))=b
*(*uint8)(unsafe.Add(a,_consts[88]))=uint8(b)
*(*int32)(unsafe.Add(a,_consts[89]))=b
*(*uint8)(unsafe.Add(a,_consts[90]))=uint8(c)
*(*int32)(unsafe.Add(a,_consts[2]))=b
f= *(*int32)(unsafe.Add(a,_consts[85]))
Fn14365(m,f,-1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:Fn37793(m,-1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn13894(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,b,g,h,i,d,j,e int32
var c int64
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0))
c=Fn13420(m,l1,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c<= -2{goto b
}
*(*int64)(unsafe.Add(a,_consts[91]))=c
e=0
c:m.G0=b+16
return e
a:return 0
b:i= *_i32(a,uint32(l0))
*_i64(a,uint32(b)+8)=c
d= -1
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=i
Fn13870(m,2,9011328,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=d
goto c
}
func Fn13983(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,e,f,b,g,h,c,i,j,k,l,n,o,p int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
g= *_i32(a,uint32(l4))
h= *(*int32)(unsafe.Add(a,_consts[92]))
if g==h{goto d
}
c=5
e:i=Fn37997(m,l2)
a=m.M
j= *(*int32)(unsafe.Add(a,_consts[93]))
k=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,l0,b+12,i,b+8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto f
}
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:c=4
goto e
a:return
f:n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(b)+8)
Fn11036(m,l0,n,o,l4)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
goto b
}
func Fn14021(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,g,h,i,l,e,b,f,n,o,j,p,q,c,r,s int32
var d int32
_=r
if l0<0{goto d
}
k= *(*int32)(unsafe.Add(a,_consts[94]))
if k<=l0{goto e
}
g= *(*int32)(unsafe.Add(a,_consts[95]))
if g==0{goto f
}
h=g+l0*20
i= *_i32(a,uint32(h))
if 0<=i{e=i
goto c
}
l=int32(*_u8(a,uint32(h)+8))
if l!=1{e=l0
goto c
}
*(*int32)(unsafe.Add(a,_consts[69]))=8
e= -1
c:b=e
b:if 0<=b{goto g
}
h:return-1
d:b=l0
goto b
e:b=l0
goto b
f:b=l0
goto b
g:f=57
n= *(*int32)(unsafe.Add(a,_consts[96]))
if n<=b{d=f
goto a
}
o= *(*int32)(unsafe.Add(a,_consts[97]))
j=o+b*12
p=int32(*_u8(a,uint32(j)))
if p!=1{d=f
goto a
}
q=int32(*_u8(a,uint32(j)+2))
if q!=0{d=f
goto a
}
c=m.Gophper.Sock_listen(m,b,l1)
a=m.M
if c==0{goto i
}
if c!=27{d=c
goto a
}
r=Fn14117(m)
a=m.M
s=m.ExcPending
if s!=0{goto j
}
d=c
a: *(*int32)(unsafe.Add(a,_consts[69]))=d
goto h
i:return c
j:return 0
}
func Fn14038(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,e,f,g,j,c,b,k,l,d,n,o,p,q,h int32
if l0<0{goto d
}
i= *(*int32)(unsafe.Add(a,_consts[94]))
if i<=l0{goto e
}
e= *(*int32)(unsafe.Add(a,_consts[95]))
if e==0{goto f
}
f=e+l0*20
g= *_i32(a,uint32(f))
if 0<=g{c=g
goto b
}
j=int32(*_u8(a,uint32(f)+8))
if j!=1{c=l0
goto b
}
*(*int32)(unsafe.Add(a,_consts[69]))=8
c= -1
b:b=c
a:if 0<=b{goto g
}
h= -1
h:return h
d:b=l0
goto a
e:b=l0
goto a
f:b=l0
goto a
g:k= *(*int32)(unsafe.Add(a,_consts[96]))
if k<=b{goto c
}
l= *(*int32)(unsafe.Add(a,_consts[97]))
d=l+b*12
n=int32(*_u8(a,uint32(d)))
if n!=1{goto c
}
o=int32(*_u8(a,uint32(d)+2))
if o!=1{goto i
}
c: *(*int32)(unsafe.Add(a,_consts[69]))=57
return-1
i:p=Fn14032(m,d,b,l1,l2,l3,l4,l5)
a=m.M
q=m.ExcPending
if q==0{h=p
goto h
}
return 0
}
func Fn14039(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,e,f,g,j,c,b,k,l,d,n,o,p,q,h int32
if l0<0{goto d
}
i= *(*int32)(unsafe.Add(a,_consts[94]))
if i<=l0{goto e
}
e= *(*int32)(unsafe.Add(a,_consts[95]))
if e==0{goto f
}
f=e+l0*20
g= *_i32(a,uint32(f))
if 0<=g{c=g
goto b
}
j=int32(*_u8(a,uint32(f)+8))
if j!=1{c=l0
goto b
}
*(*int32)(unsafe.Add(a,_consts[69]))=8
c= -1
b:b=c
a:if 0<=b{goto g
}
h= -1
h:return h
d:b=l0
goto a
e:b=l0
goto a
f:b=l0
goto a
g:k= *(*int32)(unsafe.Add(a,_consts[96]))
if k<=b{goto c
}
l= *(*int32)(unsafe.Add(a,_consts[97]))
d=l+b*12
n=int32(*_u8(a,uint32(d)))
if n!=1{goto c
}
o=int32(*_u8(a,uint32(d)+2))
if o!=1{goto i
}
c: *(*int32)(unsafe.Add(a,_consts[69]))=57
return-1
i:p=Fn14036(m,d,b,l1,l2,l3,l4,l5)
a=m.M
q=m.ExcPending
if q==0{h=p
goto h
}
return 0
}
func Fn14062(m*base.Module,l0 int32)int32{a:=m.M
var f,c,d,e,g,b int32
if l0<0{return l0
}
f= *(*int32)(unsafe.Add(a,_consts[94]))
if f<=l0{return l0
}
c= *(*int32)(unsafe.Add(a,_consts[95]))
if c==0{return l0
}
d=c+l0*20
e= *_i32(a,uint32(d))
if 0<=e{b=e
}else{g=int32(*_u8(a,uint32(d)+8))
if g!=1{b=l0
}else{*(*int32)(unsafe.Add(a,_consts[69]))=8
b= -1
}
}
return b
}
func Fn14521(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,d,b,f int32
e= *_i32(a,uint32(l0)+uint32(_consts[98]))
if uint32(e-4)<4294967293{goto a
}
c= *_i32(a,uint32(l1)+28)
if c==0{goto a
}
d= *_i32(a,uint32(c))
switch d-76{case 0:goto c
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto a
case 18:goto d
default:}
if d==6{b=725
goto b
}
a:return
b:Fn14610(m,l0,l1,b)
a=m.M
f=m.ExcPending
if f!=0{goto e
}
goto a
c:b=727
goto b
d:b=726
goto b
e:return
}
func Fn14529(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f,g int32
c= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+4)
if d!=0{*_i32(a,uint32(d)+8)=c
}else{}
if c!=0{*_i32(a,uint32(c)+4)=d
}else{}
b= *_i32(a,uint32(l0))
if b==0{}else{e= *_i32(a,uint32(b)+12)
if l0==e{*_i32(a,uint32(b)+12)=c
}else{}
f= *_i32(a,uint32(b)+16)
if f!=l0{}else{g= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+16)=g
}
}
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
return
}
func Fn14561(m*base.Module,l0 int32)int32{a:=m.M
var l,n,o,b,g,p,d,q,r,s,c,h,t,i,u,j int32
var e,v,k,f,w int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
if l0!=0{goto e
}
f:f=0
a:w=m.G0
m.G0=w+32
return f
d:base.Wasm_trap_unreachable()
for{}
e:b=l0
g:g= *_i32(a,uint32(b)+28)
if g==0{goto h
}
p= *_i32(a,uint32(g))
if p==138{f=1
goto a
}
h:d= *_i32(a,uint32(b)+12)
if d==0{goto i
}
q=m.G0
r=m.G4
if q-r<65536{goto j
}
s=m.G0
m.G0=s-32
if d!=0{goto k
}
b:e=0
c:v=m.G0
m.G0=v+32
if e!=0{f=1
goto a
}
i:k= *_i32(a,uint32(b)+8)
if k!=0{b=k
goto g
}
goto f
j:base.Wasm_trap_unreachable()
for{}
k:c=d
l:h= *_i32(a,uint32(c)+28)
if h==0{goto m
}
t= *_i32(a,uint32(h))
if t==138{e=1
goto c
}
m:i= *_i32(a,uint32(c)+12)
if i==0{goto n
}
u=Fn14561(m,i)
a=m.M
if u!=0{e=1
goto c
}
n:j= *_i32(a,uint32(c)+8)
if j!=0{c=j
goto l
}
goto b
goto b
}
func Fn14676(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,c,e,j,f,b,g,k,l,h,n,o,p,q,r,s int32
var t,i,u,v int32
d= *_i32(a,uint32(l1)+20)
if d!=0{goto b
}
c:b=0
d:if b!=0{goto e
}
i=Fn14742(m,l0,8941356,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(i))=v
*_i32(a,uint32(l1)+20)=i
return
b:c=d
f:e= *_i32(a,uint32(c)+4)
if e==0{goto g
}
j= *_i32(a,uint32(e))
if j==145{b=c
goto d
}
g:f= *_i32(a,uint32(c))
if f!=0{c=f
goto f
}
goto c
e:g= *_i32(a,uint32(b)+24)
if g!=0{goto h
}
r= *_i32(a,uint32(l0)+uint32(_consts[99]))
s=Fn14437(m,r,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+24)=s
return
h:k=Fn14677(m,l0,g,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
h= *_i32(a,uint32(l0)+uint32(_consts[99]))
n= *_i32(a,uint32(b)+24)
o= *_i32(a,uint32(h))
p= *_i32(a,uint32(o)+8)
m.T0[p].(func(*base.Module,int32,int32))(m,h,n)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(b)+24)=k
return
}
a:return
}
func Fn14780(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,g,b,c,h,i,j,k,d,e,l,n int32
f=0
g=m.G0
b=g-16
m.G0=b
if l1==f{c= *_i32(a,uint32(l0)+68)
if c!=0{j= *_i32(a,uint32(c)+4)
k= *_i32(a,uint32(c))
d=j
e=k
}else{d=f
e=0
}
}else{h= *_i32(a,uint32(l1)+52)
i= *_i32(a,uint32(l1)+48)
d=h
e=i
}
*_i32(a,uint32(b)+12)=l4
l=Fn14779(m,l0,l1,l2,e,d,l3,l4)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
m.G0=b+16
return l
}
func Fn14835(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,d,e,f int32
if 31<uint32(l2){c=2
}else{c=1
}
b=base.B2i32(4095<uint32(l2))+c
switch b-2{case 0:e=l2<<4|5
*_u16(a,uint32(l0))=uint16(e)
case 1: *_i32(a,uint32(l0))=l2<<4|13
default:d=l2<<3|1
*_u8(a,uint32(l0))=uint8(d)
}
f=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l0+b))=uint8(f)
return b+1
}
func Fn14982(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,f,d,g,e int32
if uint32(l1)<3{e= -72
goto a
}
h=int32(*_u8(a,uint32(l0)+2))
b=int32(*_u16(a,uint32(l0)))
c=1
*_i32(a,uint32(l2)+4)=b&c
f=3
d=int32(uint32(b)>>(uint(c)%32))&f
*_i32(a,uint32(l2))=d
g=int32(uint32(b|h<<16)>>(uint(f)%32))
*_i32(a,uint32(l2)+8)=g
switch d-c{case 0:e=d
goto a
default:case 2:goto b
}
e=g
a:return e
b:return-20
}
func Fn15193(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,f,g,j,h,i,k,d int32
b=0
if l0==b{d=b
}else{c= *_i32(a,uint32(l0)+40)
if c<=0{d=b
}else{e=1
f=c-e
*_i32(a,uint32(l0)+40)=f
g= *_i32(a,uint32(l0)+48)
if c!=e{j= *_i32(a,uint32(g+c<<2-8))
h=j
}else{h=b
}
*_i32(a,uint32(l0)+36)=h
i=g+f<<2
k= *_i32(a,uint32(i))
*_i32(a,uint32(i))=0
d=k
}
}
return d
}
func Fn15322(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,j,K,h,e,L,N,O,P,Q,R,k,S,T,l,U int32
var V,n,W,X,Y,Z,o,p,q,r,aa,ab,s,ac,ad,ae int32
var b,af,t,ag,aJ,aK,aL,aM,aN,aO,ah,u,v,ai,aP,c int32
var aj,ak,al,i,f,am,an,ao,ap,aq,ar,w,as,at,x,au int32
var av,y,aw,ax,ay,az,z,A,B,C,aA,aB,D,aC,aD,aE int32
var d,aF,E,aG,aQ,aR,aS,aT,aU,aV,aH,F,G,aI,aW,g int32
var H,I int32
if l0==0{goto l
}
J=0
j= *_i32(a,uint32(l0)+8)
if j==J{I=J
goto g
}
K= *_i32(a,uint32(j)+44)
if K==0{goto h
}
h= *_i32(a,uint32(K)+60)
if h==0{goto h
}
e=0
if h==e{c=e
goto a
}
if l1==0{c=e
goto a
}
L= *_i32(a,uint32(h)+4)
if L==0{c=e
goto a
}
N= *_i32(a,uint32(h)+16)
O=base.I32_rotl(N,int32(15))
P=N^15104
Q=int32(*_u8(a,uint32(l1)))
if Q!=0{goto m
}
n=P
W=O
n:X= *_i32(a,uint32(h))
Y=n*81
Z=7
o=5
p=base.I32_rotl(Y+base.I32_rotl(W+n*9,Z)*o,Z)*o
q=p^Y+base.I32_rotl(p,int32(14))
r=q^p+base.I32_rotl(q,int32(26))
aa=r^q+base.I32_rotl(r,o)
ab=aa^r+base.I32_rotl(aa,int32(24))
s=L-1
ac=ab&s
ad=X+ac*20
ae= *_i32(a,uint32(ad))
if ae==0{c=e
goto a
}
b=ad
af=ae
t=0
o:if af!=ab|-2147483648{goto c
}
ag= *_i32(a,uint32(b)+4)
aJ= *_i32(a,uint32(h)+12)
if aJ==0{goto d
}
if l1!=ag{goto d
}
aK= *_i32(a,uint32(b)+8)
if aK!=0{goto d
}
aL= *_i32(a,uint32(b)+12)
if aL==0{goto i
}
d:aM=Fn37990(m,ag,l1)
a=m.M
if aM!=0{goto c
}
aN= *_i32(a,uint32(b)+8)
if aN!=0{goto c
}
aO= *_i32(a,uint32(b)+12)
if aO==0{goto i
}
c:ah=t+(ac+1)
if ah&s!=0{goto p
}
u=X
q:v= *_i32(a,uint32(u))
if v==0{c=e
goto a
}
ai=t+1
if uint32(ai)<=uint32((ah-v)&s){b=u
af=v
t=ai
goto o
}
c=e
a:if c!=0{H=c
goto j
}
h:aj=0
ak= *_i32(a,uint32(j)+48)
if ak==aj{I=aj
goto g
}
al=0
i= *_i32(a,uint32(ak)+60)
if i==al{H=al
goto j
}
f=0
if i==f{g=f
goto b
}
if l1==0{g=f
goto b
}
am= *_i32(a,uint32(i)+4)
if am==0{g=f
goto b
}
an= *_i32(a,uint32(i)+16)
ao=base.I32_rotl(an,int32(15))
ap=an^15104
aq=int32(*_u8(a,uint32(l1)))
if aq!=0{goto r
}
y=ap
aw=ao
s:ax= *_i32(a,uint32(i))
ay=y*81
az=7
z=5
A=base.I32_rotl(ay+base.I32_rotl(aw+y*9,az)*z,az)*z
B=A^ay+base.I32_rotl(A,int32(14))
C=B^A+base.I32_rotl(B,int32(26))
aA=C^B+base.I32_rotl(C,z)
aB=aA^C+base.I32_rotl(aA,int32(24))
D=am-1
aC=aB&D
aD=ax+aC*20
aE= *_i32(a,uint32(aD))
if aE==0{g=f
goto b
}
d=aD
aF=aE
E=0
t:if aF!=aB|-2147483648{goto e
}
aG= *_i32(a,uint32(d)+4)
aQ= *_i32(a,uint32(i)+12)
if aQ==0{goto f
}
if l1!=aG{goto f
}
aR= *_i32(a,uint32(d)+8)
if aR!=0{goto f
}
aS= *_i32(a,uint32(d)+12)
if aS==0{goto k
}
f:aT=Fn37990(m,aG,l1)
a=m.M
if aT!=0{goto e
}
aU= *_i32(a,uint32(d)+8)
if aU!=0{goto e
}
aV= *_i32(a,uint32(d)+12)
if aV==0{goto k
}
e:aH=E+(aC+1)
if aH&D!=0{goto u
}
F=ax
v:G= *_i32(a,uint32(F))
if G==0{g=f
goto b
}
aI=E+1
if uint32(aI)<=uint32((aH-G)&D){d=F
aF=G
E=aI
goto t
}
g=f
b:H=g
j:I=H
g:return I
l:return 0
m:R=Q
k=l1+1
S=P
T=O
w:l=(S+R&255)*9
U=base.I32_rotl(l+T,int32(7))*5
V=int32(*_u8(a,uint32(k)))
if V!=0{R=V
k=k+1
S=l
T=U
goto w
}
n=l
W=U
goto n
x:aP= *_i32(a,uint32(b)+16)
c=aP
goto a
i:goto x
p:u=b+20
goto q
r:ar=aq
w=l1+1
as=ap
at=ao
y:x=(as+ar&255)*9
au=base.I32_rotl(x+at,int32(7))*5
av=int32(*_u8(a,uint32(w)))
if av!=0{ar=av
w=w+1
as=x
at=au
goto y
}
y=x
aw=au
goto s
z:aW= *_i32(a,uint32(d)+16)
g=aW
goto b
k:goto z
u:F=d+20
goto v
}
func Fn15464(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,f,g,h,i,c,k,j,l,d int32
e=0
a= *(*int32)(unsafe.Add(b,uint32(l1)))
if a<=e{goto b
}
if 1048575<uint32(a){d=e
goto a
}
f=1048576
g=1
h=int32(uint32(a+g)>>(uint(g)%32))
if uint32(f-h)<uint32(a){goto c
}
i=h+a
d:c=i
e:k= *(*int32)(unsafe.Add(b,_consts[100]))
j=m.T0[k].(func(*base.Module,int32,int32)int32)(m,l0,c+1)
b=m.M
l=m.ExcPending
if l!=0{goto f
}
if j==0{d=0
goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)))=c
d=j
a:return d
b:c=80
goto e
c:i=f
goto d
f:return 0
}
func Fn15512(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,b,c,i,j,d,k,l,n,o,p int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l0==0{goto d
}
h= *_i32(a,uint32(l0)+8)
b=h
e:if b!=0{goto f
}
g:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b=0
goto e
f:c= *_i32(a,uint32(b)+4)
if c!=0{goto h
}
i:d= *_i32(a,uint32(b)+12)
if d!=0{goto j
}
a:n= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto g
h:i= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[i].(func(*base.Module,int32))(m,c)
a=m.M
j=m.ExcPending
if j==0{goto i
}
b:return
j:k= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[k].(func(*base.Module,int32))(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
goto a
}
func Fn15577(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var c,e,f,g,h,a,i,j,b,k int32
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
if l1<0{b=c
goto a
}
h= *(*int32)(unsafe.Add(d,_consts[102]))
a=m.T0[h].(func(*base.Module,int32)int32)(m,l1+1)
d=m.M
i=m.ExcPending
if i!=0{goto c
}
if a==0{b=c
goto a
}
if l1!=0{goto d
}
e:j=0
*(*uint8)(unsafe.Add(d,uint32(l1+a)))=uint8(j)
b=a
a:k=m.G0
m.G0=k+32
return b
b:base.Wasm_trap_unreachable()
for{}
c:return 0
d:base.MemoryCopy(m,a,l0,l1)
goto e
}
func Fn15583(m*base.Module,l0 int32,l1 int32,l2 int32)int32{h:=m.M
var a,b,c,i,e,f,d,g int32
if l0==l1{goto a
}
if l2<=0{goto a
}
if l0==0{goto b
}
if l1==0{goto c
}
a=l0
b=l1
c=l2-1
d:i=int32(*(*uint8)(unsafe.Add(h,uint32(a))))
e=int32(*(*uint8)(unsafe.Add(h,uint32(b))))
f=i-e
if f!=0{g=f
goto e
}
if c==0{goto a
}
d=1
if e!=0{a=a+d
b=b+d
c=c-d
goto d
}
a:g=0
e:return g
b:return-1
c:return 1
}
func Fn15604(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var e,d,a,f,g,c,h int32
e=m.G0
d=e-16
m.G0=d
if l0!=0{goto b
}
c: *(*int32)(unsafe.Add(b,uint32(d)+12))=l5
a=0
f=Fn15150(m,a,a,a,l0,l1,21,l2,2,a,a,l3,a,a,a,a,l4,l5)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f<0{goto d
}
e:m.G0=d+16
return
b: *(*int32)(unsafe.Add(b,uint32(l0)+40))=l2
goto c
a:return
d:if l0!=0{goto f
}
g:c=0
Fn15147(m,c,c,c,21,c)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto e
f: *(*int32)(unsafe.Add(b,uint32(l0)+40))=2
goto g
}
func Fn15648(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,b,d int32
if l0==0{return
}
*_i32(a,uint32(l0)+288)=1
*_i32(a,uint32(l0)+360)=l1&74000869
c=l1&256
*_i32(a,uint32(l0)+208)=base.B2i32(int32(uint32(c)>>8)==0)
if c!=0{e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+72)=10349
}else{}
if l1&524288==0{}else{b= *_i32(a,uint32(l0)+296)
if b==0{}else{d=0
if b==d{}else{*_i32(a,uint32(b)+28)=d
}
}
}
*_i32(a,uint32(l0)+364)=0
return
}
func Fn15898(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,e,d,g,h,i,j,b int32
c=0
f= *_i32(a,uint32(l0))
if f==1{goto e
}
d= *_i32(a,uint32(l0)+48)
if d&64!=0{goto b
}
if d&16777600!=256{b=c
goto a
}
if d&33554432!=0{goto c
}
b:g=Fn16061(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
return g
a:return b
c:i=Fn16060(m,l1)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
b=i
goto a
e:e= *_i32(a,uint32(l0)+88)
switch e-1{case 0:b=c
goto a
case 1:goto c
default:}
if e!=46{goto b
}
b=c
goto a
d:return 0
}
func Fn15928(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,f,g,b,h,d,i,j,k,l,n,o,p,q int32
c=Fn15408(m,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c==0{goto c
}
b=c
d:h= *_i32(a,uint32(l0)+80)
d=Fn15102(m,h,b,-1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d==0{goto e
}
b:return d
a:return 0
c:f=Fn15578(m,9844351)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=f
goto d
e: *_i32(a,uint32(l0)+16)=2
l= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=l+1
n= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(l0)+4)
Fn15147(m,n,o,p,16,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
goto b
}
func Fn15988(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,g,c,d,h,i,b,j,k int32
e=m.G0
f=m.G4
if e-f<65536{goto d
}
g=m.G0
m.G0=g-32
if l0==0{goto a
}
c= *_i32(a,uint32(l0)+8)
if c==0{goto b
}
d= *_i32(a,uint32(c)+120)
if d==0{goto b
}
h= *_i32(a,uint32(l0)+16)
m.T0[d].(func(*base.Module,int32,int32,int32,int32))(m,h,l1,l2,l3)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
b:b= *_i32(a,uint32(l0)+148)
if b==0{goto a
}
Fn15963(m,b,l1,b,l3)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
a:k=m.G0
m.G0=k+32
return
d:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn16084(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,b,c,i,j,d,k,l,n,o,p int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
if l0==0{goto d
}
h= *_i32(a,uint32(l0)+8)
b=h
e:if b!=0{goto f
}
g:p=m.G0
m.G0=p+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b=0
goto e
f:c= *_i32(a,uint32(b))
if c!=0{goto h
}
i:d= *_i32(a,uint32(b)+4)
if d!=0{goto j
}
a:n= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[n].(func(*base.Module,int32))(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto g
h:i= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[i].(func(*base.Module,int32))(m,c)
a=m.M
j=m.ExcPending
if j==0{goto i
}
b:return
j:k= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[k].(func(*base.Module,int32))(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
goto a
}
func Fn16144(m*base.Module,l0 int32)int32{a:=m.M
var b,c,e,f,g,j,h,i,k,d int32
b=0
if l0==b{d=b
}else{c= *_i32(a,uint32(l0)+20)
if c<=0{d=b
}else{e=1
f=c-e
*_i32(a,uint32(l0)+20)=f
g= *_i32(a,uint32(l0)+28)
if c!=e{j= *_i32(a,uint32(g+c<<2-8))
h=j
}else{h=b
}
*_i32(a,uint32(l0)+16)=h
i=g+f<<2
k= *_i32(a,uint32(i))
*_i32(a,uint32(i))=0
d=k
}
}
return d
}
func Fn16173(m*base.Module,l0 float64)int32{b:=m.M
var d,e,f,g,a,h,i int32
var c int64
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
g= *(*int32)(unsafe.Add(b,_consts[102]))
a=m.T0[g].(func(*base.Module,int32)int32)(m,48)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
if a!=0{c=0
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+40))=c
*(*int64)(unsafe.Add(b,uint32(a)+32))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*float64)(unsafe.Add(b,uint32(a)+16))=l0
*(*int32)(unsafe.Add(b,uint32(a)))=3
}else{}
i=m.G0
m.G0=i+32
return a
}
}
func Fn16195(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,e,d,f,g,h,i,j,b int32
a=0
if l0==a{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if e==0{b=a
goto a
}
if l1==0{goto b
}
i= *(*int32)(unsafe.Add(c,uint32(l1)+4))
switch i-9{case 0,4:b=a
goto a
default:}
j= *(*int32)(unsafe.Add(c,uint32(l1)+24))
b=j
a:return b
b:d= *(*int32)(unsafe.Add(c,uint32(e)+4))
if d==0{b=a
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(d)+4))
if 14<uint32(f){b=a
goto a
}
g=int32(1)<<(uint(f)%32)
if g&20986|g&11776==0{b=a
goto a
}
h= *(*int32)(unsafe.Add(c,uint32(d)+12))
return h
}
func Fn16426(m*base.Module,l0 int32)int32{a:=m.M
var e,f,b,g,c,h,i,d,j,k,l,n int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+4)
if c==0{goto c
}
k= *_i32(a,uint32(c)+16)
l=m.T0[k].(func(*base.Module,int32)int32)(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return l
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9133944,686,8436616)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b=0
Fn17930(m,20,195,b,b)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
c:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133944,690,8436616)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,20,228,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn16527(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,i,e,f,g,c,j,h,k,l int32
d= *_i32(a,uint32(l0)+12)
if d!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
i= *_i32(a,uint32(b))
if i!=0{goto e
}
e=b+1784
f:f= *_i32(a,uint32(e))
g= *_i32(a,uint32(f)+60)
if g!=0{h=g
goto b
}
c=Fn19847(m)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
*_i32(a,uint32(f)+60)=c
if c!=0{h=c
goto b
}
return 0
a:return 1
b:if l1==0{goto a
}
k=Fn19835(m,h,l1)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
if k!=0{goto a
}
return 0
d:e=d+216
goto f
e:return 0
c:return 0
}
func Fn16530(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,i,e,f,g,c,j,h,k,l int32
d= *_i32(a,uint32(l0)+12)
if d!=0{goto d
}
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
i= *_i32(a,uint32(b))
if i!=0{goto e
}
e=b+1784
f:f= *_i32(a,uint32(e))
g= *_i32(a,uint32(f)+64)
if g!=0{h=g
goto b
}
c=Fn19847(m)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
*_i32(a,uint32(f)+64)=c
if c!=0{h=c
goto b
}
return 0
a:return 1
b:if l1==0{goto a
}
k=Fn19835(m,h,l1)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
if k!=0{goto a
}
return 0
d:e=d+216
goto f
e:return 0
c:return 0
}
func Fn16657(m*base.Module,l0 int32)int32{a:=m.M
var d,b,i,j,e,k,f,g,h,l,n,o,c,p int32
d=0
if l0==d{goto c
}
b=Fn18566(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if l0==0{goto d
}
j= *_i32(a,uint32(l0)+36)
e=base.B2i32(3<j)
e:if e==0{goto f
}
g=28
g:h= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=h+1
if base.B2i32(0<h)==0{c=d
goto b
}
l=Fn18579(m,b,g,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l!=0{c=1
goto b
}
Fn18147(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=0
b:if c!=0{goto h
}
Fn18570(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
c:return 0
a:return 0
d:e=0
goto e
f:k= *_i32(a,uint32(l0)+12)
if k!=0{goto i
}
f=28
j:g=f
goto g
i:f=920
goto j
h:return b
}
func Fn16776(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,g,h,f,i,j,k,d,l,b int32
c=1
if l2!=0{b=c
goto a
}
e= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(e)+116)
h=int32(*_u8(a,uint32(g)+40))
if h&8!=0{b=c
goto a
}
f= *_i32(a,uint32(e))
if f<772{b=c
goto a
}
if f==65536{b=c
goto a
}
i= *_i32(a,uint32(l0)+952)
if i!=0{b=c
goto a
}
Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
Fn17929(m,9123030,1611,8576927)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
d=0
Fn16899(m,l0,109,112,d,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
b=d
a:return b
b:return 0
}
func Fn16895(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,c,d,h,i,j int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
*_i64(a,uint32(l0)+124)=4294967296
b=0
*_i32(a,uint32(l0)+116)=b
*_i32(a,uint32(l0)+96)=b
c= *_i32(a,uint32(l0)+2720)
if c==b{goto a
}
d= *_i32(a,uint32(c)+64)
if d==0{goto a
}
h= *_i32(a,uint32(l0)+2728)
m.T0[d].(func(*base.Module,int32,int32))(m,h,1)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
a: *_i32(a,uint32(l0)+144)=0
j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn16932(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,g,h,i,j,k,l,c,n,d int32
var o int64
e=1
f= *_i32(a,uint32(l0)+36)
if f!=256{d=e
goto b
}
b= *_i32(a,uint32(l0)+940)
g=int32(*_u16(a,uint32(b)+266))
h=g+1
*_u16(a,uint32(b)+266)=uint16(h)
o=int64(*_u16(a,uint32(b)+264))
i=Fn18870(m,l1,o,2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{d=e
goto b
}
Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9123273,1015,9116069)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=0
Fn16899(m,l0,80,786691,c,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=c
b:return d
a:return 0
}
func Fn17036(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,h,i,d,j,k,c,e,f int32
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=l0
h= *_i32(a,uint32(l0))
switch h-1{case 0,4:c=l0
goto a
default:}
i= *_i32(a,uint32(l0)+4)
if i==0{c=l0
goto a
}
d=0
Fn17097(m,b+12,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(b)+12)
c=k
a: *_i32(a,uint32(c))=l1
if l2!=0{goto c
}
e=0
d:if l1==1{goto e
}
f=l2
f: *_i32(a,uint32(c)+4)=f
m.G0=b+16
return
b:return
c:e=255
goto d
e:f=e
goto f
}
func Fn17055(m*base.Module,l0 int32){a:=m.M
var b,d,e,f,c,g,h,i int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto c
}
d=int32(*_u8(a,uint32(l0)+12))
if d&16!=0{goto c
}
e= *_i32(a,uint32(l0))
Fn18832(m,b,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c:c= *_i32(a,uint32(l0)+12)
if c&16==0{goto e
}
d:if c&128!=0{goto b
}
Fn18829(m,l0,9134288,369)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:return
a:return
e:g= *_i32(a,uint32(l0)+8)
Fn18829(m,g,9134288,367)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto d
goto d
}
func Fn17207(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,i,c,j,d,k,l,e,f int32
g=m.G0
b=g-16
m.G0=b
if l2<0{goto b
}
d=Fn17208(m,l0,l1,l2,b+12)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+12)
if 0<d{goto c
}
e=d
d:f=e
e:m.G0=b+16
return f
b:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9133859,323,9089732)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,32,524550,c,c)
a=m.M
j=m.ExcPending
if j==0{f= -1
goto e
}
a:return 0
c:e=l
goto d
}
func Fn17307(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+16)
if b&2!=0{goto b
}
c= *_i32(a,uint32(l0))
if b&8!=0{goto d
}
Fn18829(m,c,9133880,209)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
b:g=int32(*_u8(a,uint32(l0)+16))
if g&1==0{goto a
}
Fn18829(m,l0,9133880,231)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
a:return
d:d= *_i32(a,uint32(l0)+8)
Fn18836(m,c,d<<2,9133880,205)
a=m.M
e=m.ExcPending
if e==0{goto b
}
c:return
}
func Fn17447(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,h,a,d,i,e,j,k,l,f,n,g int32
c=0
h=m.G0
a=h-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
if l1!=0{goto b
}
g=c
c:m.G0=a+16
return g
b:d=Fn17446(m,l1,a+12)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
e= *(*int32)(unsafe.Add(b,uint32(a)+12))
if 0<=d{goto d
}
f=c
e:Fn17401(m,e)
b=m.M
n=m.ExcPending
if n==0{g=f
goto c
}
a:return 0
d:j= *(*int32)(unsafe.Add(b,uint32(e)+4))
*(*int32)(unsafe.Add(b,uint32(a)+8))=j
k=Fn17079(m,l2,a+8,d,l0,l3,l4)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
f=k
goto e
}
func Fn17448(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,i,a,d,j,e,k,f,l,n,g,o,h int32
c=0
i=m.G0
a=i-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
if l1!=0{goto b
}
h=c
c:m.G0=a+16
return h
b:d=Fn17446(m,l1,a+12)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
e= *(*int32)(unsafe.Add(b,uint32(a)+12))
if 0<=d{goto d
}
g=c
e:Fn17401(m,e)
b=m.M
o=m.ExcPending
if o==0{h=g
goto c
}
a:return 0
d:k= *(*int32)(unsafe.Add(b,uint32(e)+4))
*(*int32)(unsafe.Add(b,uint32(a)+8))=k
f=0
l=Fn17079(m,l2,a+8,d,l0,f,f)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
g=l
goto e
}
func Fn17587(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,d,f,g,h,i,j int32
_,_=g,i
e=m.G0
b=e-32
m.G0=b
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+4)
if d!=0{goto a
}
*_i32(a,uint32(b))=c
i=Fn17237(m,l1,9774463,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
c:m.G0=b+32
return
a:f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=c
g=Fn17237(m,l1,9732993,b+16)
a=m.M
h=m.ExcPending
if h==0{goto c
}
b:return
}
func Fn17767(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,d,b,g,c int32
e= *_i32(a,uint32(l0)+32)
Fn18829(m,e,9134136,560)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i64(a,uint32(l0)+32)=0
d=1
if l1==0{c=d
goto b
}
if l2==0{c=d
goto b
}
b=Fn18826(m,l2,9134136,567)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+32)=b
if b==0{goto c
}
if l2!=0{goto d
}
e: *_i32(a,uint32(l0)+36)=l2
c=l2
b:return c
a:return 0
c:return 0
d:base.MemoryCopy(m,b,l1,l2)
goto e
}
func Fn17768(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,h,b,i,j,c,k,l,n,d,o int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0))
b= *_i32(a,uint32(h)+24)
if b==0{goto c
}
l=m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=l
d:o=m.G0
m.G0=o+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9134136,589,8873624)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
Fn17930(m,16,786689,c,c)
a=m.M
k=m.ExcPending
if k==0{d=0
goto d
}
a:return 0
}
func Fn17769(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,h,b,i,j,c,k,l,n,d,o int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0))
b= *_i32(a,uint32(h)+28)
if b==0{goto c
}
l=m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=l
d:o=m.G0
m.G0=o+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9134136,599,8873643)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
Fn17930(m,16,786689,c,c)
a=m.M
k=m.ExcPending
if k==0{d=0
goto d
}
a:return 0
}
func Fn17795(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var a,d,g,c,h,f,i,j,e int32
a=0
d=Fn17793(m,l0,l1,l2,a,a,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if d==0{e=a
goto b
}
c=Fn18826(m,d,9122508,147)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{e=a
goto b
}
f=Fn17793(m,l0,l1,l2,c,d,l4)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if f==0{goto c
}
*(*int32)(unsafe.Add(b,uint32(l3)))=c
e=f
b:return e
a:return 0
c:Fn18829(m,c,9122508,151)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
}
func Fn17796(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,h,i,b,j,k,c,l,n,o,d,p int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l3)+8)
i= *_i32(a,uint32(h))
b= *_i32(a,uint32(i)+188)
if b==0{goto c
}
n=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
d:p=m.G0
m.G0=p+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9127171,32,8413546)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn17930(m,16,160,c,c)
a=m.M
l=m.ExcPending
if l==0{d=0
goto d
}
a:return 0
}
func Fn17798(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,h,i,b,j,k,c,l,n,o,d,p int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(h))
b= *_i32(a,uint32(i)+192)
if b==0{goto c
}
n=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
d:p=m.G0
m.G0=p+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9127215,43,8687098)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn17930(m,16,170,c,c)
a=m.M
l=m.ExcPending
if l==0{d=0
goto d
}
a:return 0
}
func Fn17799(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,h,i,b,j,k,c,l,n,o,d,p int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l4)+8)
i= *_i32(a,uint32(h))
b= *_i32(a,uint32(i)+196)
if b==0{goto c
}
n=m.T0[b].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
d:p=m.G0
m.G0=p+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9127215,55,8860459)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn17930(m,16,170,c,c)
a=m.M
l=m.ExcPending
if l==0{d=0
goto d
}
a:return 0
}
func Fn17800(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,h,i,b,j,k,c,l,n,o,d,p int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l3)+8)
i= *_i32(a,uint32(h))
b= *_i32(a,uint32(i)+200)
if b==0{goto c
}
n=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
d:p=m.G0
m.G0=p+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:Fn17928(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn17929(m,9127215,67,8860410)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=0
Fn17930(m,16,170,c,c)
a=m.M
l=m.ExcPending
if l==0{d=0
goto d
}
a:return 0
}
func Fn17870(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,c,k,l,n int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0!=0{goto c
}
d:n=m.G0
m.G0=n+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(l0))
if b!=0{goto e
}
c=0
f: *_i32(a,uint32(l0)+4)=0
Fn17881(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0))=0
Fn18829(m,l0,9133673,324)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto d
e:g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(b)+28)
m.T0[h].(func(*base.Module,int32))(m,g)
a=m.M
i=m.ExcPending
if i==0{j= *_i32(a,uint32(l0))
c=j
goto f
}
a:return
}
func Fn17890(m*base.Module,l0 int32){a:=m.M
var d,e,f,c,g,h,b,i,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0!=0{goto c
}
d:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:c= *_i32(a,uint32(l0)+20)
if c!=0{goto e
}
f:b= *_i32(a,uint32(l0)+12)
if b!=0{goto g
}
h:Fn19451(m,b,11259)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18937(m,l0+28)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,l0,9128999,673)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto d
e:g= *_i32(a,uint32(l0)+24)
m.T0[c].(func(*base.Module,int32))(m,g)
a=m.M
h=m.ExcPending
if h==0{goto f
}
a:return
g: *_i32(a,uint32(b)+24)=11258
goto h
}
func Fn17970(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,h,d,e,i,j,k,l,n,g,o,p,q,c int32
b=0
if l1==b{c=b
goto a
}
f= *_i32(a,uint32(l0)+40)
if l0==0{goto d
}
h= *_i32(a,uint32(l0)+44)
d=h
e:if f==0{c=b
goto a
}
if d==0{c=b
goto a
}
e=Fn17207(m,d,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
j= *_i32(a,uint32(l0)+20)
if j==0{goto b
}
if e<=0{goto b
}
k=Fn17992(m,f,l1,e)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
if 0<k{goto b
}
return-1
a:return c
d:d=0
goto e
c:return 0
b:n= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=n& -16
g= *_i32(a,uint32(l0)+44)
o= *_i32(a,uint32(g)+32)
*_i32(a,uint32(l0)+32)=o
p= *_i32(a,uint32(l0)+28)
q= *_i32(a,uint32(g)+28)
*_i32(a,uint32(l0)+28)=p|q&15
c=e
goto a
}
func Fn18077(m*base.Module,l0 int32)int32{b:=m.M
var e,a,f,g,h,i,j,c int32
var d int64
e=m.G0
a=e-48
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+44))=0
*(*int64)(unsafe.Add(b,uint32(a)+12))= -4294967292
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+44
*(*int32)(unsafe.Add(b,uint32(a)+4))=2
*(*int32)(unsafe.Add(b,uint32(a)))=8762875
*(*int32)(unsafe.Add(b,uint32(a)+36))=0
d=0
*(*int64)(unsafe.Add(b,uint32(a)+28))=d
*(*int64)(unsafe.Add(b,uint32(a)+20))=d
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g= *(*int32)(unsafe.Add(b,uint32(l0)+144))
h=Fn18393(m,f,g,a)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
j= *(*int32)(unsafe.Add(b,uint32(a)+44))
m.G0=a+48
if h==1{c=j
}else{c=0
}
return c
}
func Fn18088(m*base.Module,l0 int32){b:=m.M
var f,a,c,d,g,h int32
var e int64
_=g
f=m.G0
a=f-48
m.G0=a
c= *(*int32)(unsafe.Add(b,uint32(l0)+92))
d=c|1
*(*int32)(unsafe.Add(b,uint32(l0)+92))=d
if(c^d)&8192!=0{goto a
}
b:m.G0=a+48
return
a: *(*int32)(unsafe.Add(b,uint32(a)+44))=1
*(*int64)(unsafe.Add(b,uint32(a)+12))= -4294967292
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+44
*(*int32)(unsafe.Add(b,uint32(a)+4))=2
*(*int32)(unsafe.Add(b,uint32(a)))=8541430
*(*int32)(unsafe.Add(b,uint32(a)+36))=0
e=0
*(*int64)(unsafe.Add(b,uint32(a)+28))=e
*(*int64)(unsafe.Add(b,uint32(a)+20))=e
g=Fn18034(m,l0,a)
b=m.M
h=m.ExcPending
if h==0{goto b
}
return
}
func Fn18101(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,c,k,l,n int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0!=0{goto c
}
d:n=m.G0
m.G0=n+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(l0))
if b!=0{goto e
}
c=0
f: *_i32(a,uint32(l0)+4)=0
Fn18106(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0))=0
Fn18829(m,l0,9133638,292)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto d
e:g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(b)+28)
m.T0[h].(func(*base.Module,int32))(m,g)
a=m.M
i=m.ExcPending
if i==0{j= *_i32(a,uint32(l0))
c=j
goto f
}
a:return
}
func Fn18122(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,b,i,c,j,k,l,n int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(l0)+8)
if b!=0{goto b
}
c: *_i32(a,uint32(l0)+16)=0
if g==h{goto d
}
e:n=m.G0
m.G0=n+32
return
a:base.Wasm_trap_unreachable()
for{}
b:if b==0{goto f
}
i= *_i32(a,uint32(b))
c=i
g:j= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(c)+60)
m.T0[k].(func(*base.Module,int32))(m,j)
a=m.M
l=m.ExcPending
if l!=0{goto h
}
goto c
f:c=0
goto g
h:return
d: *_i32(a,uint32(l0)+12)=0
goto e
}
func Fn18178(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,o,h,p,q,b,r,s,e,i,j,k,l,c,f,t int32
var u,v,w,x,y,n,d,z,A,B,C,D,E int32
switch l0{case 0:goto e
default:case 2:goto f
case 5:goto g
}
h:return 1
g:b= *_i32(a,uint32(l1))
r= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=r& -61441
s= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=s|0
e=0
if b==e{goto a
}
i=0
*_i32(a,uint32(b)+36)=i
j= *_i32(a,uint32(b)+8)
if j==i{goto a
}
k= *_i32(a,uint32(b)+16)
if k==0{goto a
}
l= *_i32(a,uint32(b)+12)
c=e
f=e
i:t= *_i32(a,uint32(c)+uint32(_consts[103]))
u=Fn17326(m,j,t)
a=m.M
if u!=0{goto b
}
v= *_i32(a,uint32(c)+uint32(_consts[104]))
w=Fn17326(m,k,v)
a=m.M
if w!=0{goto b
}
if l==0{goto j
}
x= *_i32(a,uint32(c)+uint32(_consts[105]))
y=Fn17326(m,l,x)
a=m.M
if y!=0{goto b
}
d=f*28+24243360
c:if d==0{goto a
}
z= *_i32(a,uint32(b)+12)
if z==0{goto k
}
l:B=Fn2675(m,d)
a=m.M
*_i32(a,uint32(b)+36)=B
C=Fn18076(m,d)
a=m.M
*_i32(a,uint32(b)+60)=C
D= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+108)=D+1
a:E= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+108)=E+1
goto h
f:p= *_i32(a,uint32(l1))
Fn18147(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
*_i32(a,uint32(l1))=0
return 2
e:g=Fn18146(m,0)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
*_i32(a,uint32(l1))=g
if g!=0{goto m
}
h=0
n:return h
d:return 0
m:h=2
goto n
j:d=c+24243360
goto c
o:d=0
goto c
b:n=c+28
if n!=392{c=n
f=f+1
goto i
}
goto o
k:A=Fn14765(m,d)
a=m.M
*_i32(a,uint32(b)+12)=A
goto l
}
func Fn18200(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,c,h,b,i,e,f,j,k,l,n,g int32
d= *_i32(a,uint32(l0)+12)
if d!=0{b=d
goto a
}
c=Fn18146(m,0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
*_i32(a,uint32(l0)+12)=c
if c!=0{b=c
goto a
}
return 0
a:i= *_i32(a,uint32(l1)+8)
e=8
f= *_i32(a,uint32(l1)+12)
j=Fn18677(m,b+e,f+e)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{goto c
}
if i!=24179644{goto d
}
e:n= *_i32(a,uint32(b)+108)
g=1
*_i32(a,uint32(b)+108)=n+g
return g
b:return 0
c:return 0
d:l= *_i32(a,uint32(f)+64)
*_i32(a,uint32(b)+64)=l
goto e
}
func Fn18339(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a,f,c,g,d,h,i,j,k,l,n,e,b,o,p int32
a=Fn17984(m)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
c=Fn18003(m,l0,9376737,l4)
g=m.ExcPending
if g!=0{goto a
}
if c==0{goto d
}
d=0
h=Fn17991(m,a,c)
i=m.ExcPending
if i!=0{goto a
}
if h==0{b=d
goto b
}
j=Fn17992(m,a,l3,57)
k=m.ExcPending
if k!=0{goto a
}
if j==0{b=d
goto b
}
l=Fn17995(m,a,l1,l2)
n=m.ExcPending
if n!=0{goto a
}
if l!=0{goto e
}
e=0
f:b=e
b:Fn17985(m,a)
o=m.ExcPending
if o!=0{goto a
}
Fn17981(m,c)
p=m.ExcPending
if p==0{return b
}
a:return 0
c:return 0
d:b=0
goto b
e:e= -1
goto f
}
func Fn18384(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,d,e,r,h,s,i,c,j,t,u,v,w,k,f int32
var x,l,g,n,o,p int32
if l1== -1{goto c
}
b=l1
d:d=56
e:e= *_i32(a,uint32(d)+uint32(_consts[106]))
r=int32(*_u8(a,uint32(e)+8))
if r&1!=0{goto a
}
h= *_i32(a,uint32(e)+12)
s=Fn37997(m,h)
a=m.M
if s!=b{goto a
}
i=0
if b==i{goto f
}
c=i
g:j=h+c
t=int32(*_i8(a,uint32(j)))
u=Fn18778(m,t)
a=m.M
v=int32(*_i8(a,uint32(l0+c)))
w=Fn18778(m,v)
a=m.M
k=u-w
if k!=0{g=k
goto b
}
f=0
x=int32(*_u8(a,uint32(j)))
if x==f{g=f
goto b
}
l=c+1
if uint32(l)<uint32(b){c=l
goto g
}
g=f
b:n=g
h:if n==0{p=e
goto i
}
a:o=d-4
if o!= -4{d=o
goto e
}
p=0
i:return p
c:q=Fn37997(m,l0)
a=m.M
b=q
goto d
f:n=0
goto h
}
func Fn18419(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,f,g,h,i,j,e,k,d,l,n int32
c=0
if l0==c{d=c
goto b
}
if l1==0{d=c
goto b
}
b=Fn18566(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{d=c
goto b
}
g=Fn18562(m,b,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto c
}
Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9133552,65,8412346)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=0
Fn17930(m,6,786691,e,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=b
b:Fn18570(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 0
c: *_i32(a,uint32(b)+52)=l1
Fn18418(m,b)
a=m.M
n=m.ExcPending
if n==0{return b
}
a:return 0
}
func Fn18462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,h,b,i,j,c,k,l,n,o,d,p int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0))
b= *_i32(a,uint32(h)+32)
if b==0{goto c
}
l= *_i32(a,uint32(l0)+4)
n=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,l1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=n
d:p=m.G0
m.G0=p+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9134155,119,8499885)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
Fn17930(m,524294,524556,c,c)
a=m.M
k=m.ExcPending
if k==0{d=0
goto d
}
a:return 0
}
func Fn18568(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,k,e,l,b,c,d,n,f,o,p,g,h,q,r,i int32
var s,t,u,v,w,x,y,z,A int32
_,_,_,_=j,t,w,z
j=Fn17932(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=Fn37997(m,l0)
a=m.M
if e== -1{goto c
}
b=e
d:c=56
e:d= *_i32(a,uint32(c)+uint32(_consts[106]))
n=int32(*_u8(a,uint32(d)+8))
if n&1!=0{goto b
}
f= *_i32(a,uint32(d)+12)
o=Fn37997(m,f)
a=m.M
if o!=b{goto b
}
p=Fn18853(m,f,l0,b)
a=m.M
if p==0{h=d
goto f
}
b:g=c-4
if g!= -4{c=g
goto e
}
h=0
f:if h==0{goto g
}
v= *_i32(a,uint32(l1))
if v==0{goto h
}
y= *_i32(a,uint32(l1)+4)
if y==0{goto i
}
j:z=Fn17933(m)
a=m.M
A=m.ExcPending
if A==0{return
}
a:return
c:l=Fn37997(m,l0)
a=m.M
b=l
goto d
g:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9133819,1534,8915876)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=0
Fn17930(m,6,156,i,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn17933(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return
h: *_i32(a,uint32(l1))=l0
w=Fn17933(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
i: *_i32(a,uint32(l1)+4)=l0
goto j
}
func Fn18669(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,e,c,f,d,g int32
if l1==0{goto b
}
b= *_i32(a,uint32(l0))
if l1==b{goto b
}
Fn17307(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0))=l1
b:if l2==0{goto c
}
c= *_i32(a,uint32(l0)+4)
if l2==c{goto c
}
Fn17307(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+4)=l2
c:if l3==0{goto d
}
d= *_i32(a,uint32(l0)+8)
if l3==d{goto d
}
Fn17307(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+8)=l3
d:return
a:return
}
func Fn18672(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,c,g,d,e int32
b= *_i32(a,uint32(l0)+16)
if b!=0{goto d
}
e:if l1==0{goto a
}
if l2==0{goto a
}
c=Fn18843(m,l1,l2,9123177,92)
a=m.M
g=m.ExcPending
if g!=0{goto f
}
*_i32(a,uint32(l0)+16)=c
if c!=0{e=l2
goto b
}
return 0
c:return 1
d:if l1==b{goto c
}
Fn18829(m,b,9123177,88)
a=m.M
f=m.ExcPending
if f==0{goto e
}
f:return 0
b: *_i32(a,uint32(l0)+20)=e
goto c
a:d=0
*_i32(a,uint32(l0)+16)=d
e=d
goto b
}
func Fn18732(m*base.Module,l0 int32)int32{b:=m.M
var c,i,j,k,l,n,o,d,p,e,a,q,f,g,h int32
if l0!=0{goto c
}
c=0
i=Fn19032(m,28161076,11602)
b=m.M
j=m.ExcPending
if j!=0{goto b
}
if i==0{a=c
goto a
}
k= *(*int32)(unsafe.Add(b,_consts[108]))
if k==0{a=c
goto a
}
l=Fn19032(m,28161084,11603)
b=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{a=c
goto a
}
o= *(*int32)(unsafe.Add(b,_consts[109]))
if o==0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,_consts[110]))
if uint32(d)<=255{goto d
}
e=0
e:a=e
a:q=int32(*(*uint8)(unsafe.Add(b,_consts[107])))
if q&1!=0{goto f
}
f=a
g:if a!=0{goto h
}
g=f
i:h=g
j:return h
c:h=l0
goto j
b:return 0
d:p= *(*int32)(unsafe.Add(b,uint32(d<<3)+uint32(_consts[111])))
e=p
goto e
f:f=28160908
goto g
h:g=a
goto i
}
func Fn18738(m*base.Module,l0 int32)int32{b:=m.M
var c,h,i,j,k,l,n,d,o,e,a,p,f,g int32
c=0
if l0==c{goto c
}
h=Fn19032(m,28161076,11602)
b=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{a=c
goto a
}
j= *(*int32)(unsafe.Add(b,_consts[108]))
if j==0{a=c
goto a
}
k=Fn19032(m,28161084,11603)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k==0{a=c
goto a
}
n= *(*int32)(unsafe.Add(b,_consts[109]))
if n==0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,_consts[110]))
if uint32(d)<=255{goto d
}
e=0
e:a=e
a:p=int32(*(*uint8)(unsafe.Add(b,_consts[107])))
if p&1!=0{goto f
}
f=a
g:if a!=0{goto h
}
g=f
i:return base.B2i32(l0==g)
c:return 1
b:return 0
d:o= *(*int32)(unsafe.Add(b,uint32(d<<3)+uint32(_consts[111])))
e=o
goto e
f:f=28160908
goto g
h:g=a
goto i
}
func Fn18747(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,h,i,j,k,b,l,n,o,p,q,r,s int32
var c,t int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
g= *_i32(a,uint32(l1)+12)
if g!=0{goto a
}
h= *_i32(a,uint32(l1)+4)
if h!=0{goto a
}
i= *_i32(a,uint32(l1)+20)
j= *_i32(a,uint32(l1)+16)
k= *_i32(a,uint32(j))
b=m.T0[k].(func(*base.Module,int32)int32)(m,i)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
*_i32(a,uint32(l1)+4)=b
if b!=0{goto a
}
c=0
d:t=m.G0
m.G0=t+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:n= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(l1)+20)
p= *_i32(a,uint32(l1)+16)
q= *_i32(a,uint32(p)+4)
r=m.T0[q].(func(*base.Module,int32,int32)int32)(m,n,o)
a=m.M
s=m.ExcPending
if s==0{c=r
goto d
}
c:return 0
}
func Fn18884(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aa,ab,z,ac,ad,c,d,e,ae,A,af,f,b,B,C,D int32
var g,E,F,h,i,G,H,j,k,I,l,n,J,o,p,K int32
var L,N,O,P,Q,R,S,ag,q,T,U,r,V,s,t,W int32
var u,v,X,w,x,Y,Z,y,ah,ai,aj,ak,al int32
if l0==0{goto d
}
if l1==0{goto b
}
ad= *_i32(a,uint32(l1)+12)
if base.B2i32(ad!=0)==0{goto b
}
c=0
d= *_i32(a,uint32(l1)+4)
e=d-1
ae=int32(*_u8(a,uint32(l1)+16))
if ae&4!=0{goto e
}
if d==0{goto f
}
ag= *_i32(a,uint32(l1))
q= *_i32(a,uint32(ag+e<<2))
T=0
U=16
r=int32(uint32(q)>>(uint(U)%32))
if r!=0{goto g
}
V=T
h:if r!=0{goto i
}
s=q
j:t=int32(uint32(s)>>8)
if t!=0{goto k
}
W=0
l:if t!=0{goto m
}
u=s
n:v=int32(uint32(u)>>4)
if v!=0{goto o
}
X=0
p:if v!=0{goto q
}
w=u
r:x=int32(uint32(w)>>2)
if x!=0{goto s
}
Y=0
t:if x!=0{goto u
}
Z=w
v:y=e<<5|base.B2i32(q!=T)|V|W|X|Y+base.B2i32(1<uint32(Z))
c:ah=base.I32_div_s(y+7,int32(8))
ai=Fn18883(m,l0,8438167,l1,ah,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return ai
d:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9132556,312,9077193)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
z=0
Fn17930(m,15,786690,z,z)
a=m.M
ac=m.ExcPending
if ac==0{return 0
}
a:return 0
b:ak=Fn18883(m,l0,8438167,l1,l2,2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return ak
e:A= *_i32(a,uint32(l1)+8)
if 0<A{goto w
}
R=c
x:if d!=0{goto y
}
S=0
z:y=S
goto c
w:af= *_i32(a,uint32(l1))
f=af
b=e
B=c
C=A
D=c
A:if b!=0{goto B
}
g= -1
C:E=0
F=16
h= *_i32(a,uint32(f))
i=int32(uint32(h)>>(uint(F)%32))
if i!=0{goto D
}
G=E
E:H=0
if i!=0{goto F
}
j=h
G:k=int32(uint32(j)>>8)
if k!=0{goto H
}
I=H
I:if k!=0{goto J
}
l=j
K:n=int32(uint32(l)>>4)
if n!=0{goto L
}
J=0
M:if n!=0{goto N
}
o=l
O:p=int32(uint32(o)>>2)
if p!=0{goto P
}
K=0
Q:if p!=0{goto R
}
L=o
S:if b!=0{goto T
}
N=G|base.B2i32(h!=H)|I|J|K+base.B2i32(1<uint32(L))
U:O=(g^-1)&32+B+N
P=1
Q=C-P
if Q!=0{f=f+4
b=b-P
B=O
C=Q
D=g
goto A
}
R=O
goto x
B:g=D
goto C
D:G=F
goto E
F:j=i
goto G
H:I=8
goto I
J:l=k
goto K
L:J=4
goto M
N:o=n
goto O
P:K=2
goto Q
R:L=p
goto S
T:N=E
goto U
y:S=R
goto z
f:y=0
goto c
g:V=U
goto h
i:s=r
goto j
k:W=8
goto l
m:u=t
goto n
o:X=4
goto p
q:w=v
goto r
s:Y=2
goto t
u:Z=x
goto v
}
func Fn18999(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,d,f,g,h,b,i,j,k,l,c int32
e= *_i32(a,uint32(l0)+40)
d=Fn19286(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if d==0{goto c
}
b=Fn18826(m,l2,9132750,111)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{c=0
goto b
}
j=Fn19266(m,d,b,l2,0,l4,l5)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{goto d
}
*_i32(a,uint32(l1))=b
c=l2
b:return c
a:return 0
c:g=Fn19271(m,l1,l2,l3,l4,l5)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=g
goto b
d:Fn18829(m,b,9132750,115)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=0
goto b
}
func Fn19019(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,g,u,v,o,w,k,b,c,x,h,p,q,i,d int32
var y,e,f int32
var j,z,r,l,n int64
if l1==1{goto e
}
s=Fn18732(m,l1)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
j=base.I64_extend_i32_u(s)
f:g=0
u=Fn19032(m,28162004,11720)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
if 8<uint32(l0){f=g
goto a
}
if u==0{f=g
goto a
}
o= *(*int32)(unsafe.Add(a,_consts[112]))
if uint32(o)<=255{goto g
}
k=0
h:if k==0{f=g
goto a
}
b= *_i32(a,uint32(k+l0<<2))
if b==0{f=g
goto a
}
c=0
if b==c{e=c
goto b
}
x= *_i32(a,uint32(b)+16)
if x==0{e=c
goto b
}
z= *_i64(a,uint32(b)+8)
if uint64(z)<uint64(j){e=c
goto b
}
h= *_i32(a,uint32(b)+20)
if h==0{d=h
goto c
}
p= *_i32(a,uint32(b))
if p<2{d=h
goto c
}
r=base.I64_extend_i32_u(p)
q=h
l=r
n=r<<2-4
i:i= *_i32(a,uint32(q+base.I32_wrap_i64(int64(uint64(j)>>(uint(n)%64)))&15<<2))
if i==0{d=i
goto c
}
if 2<uint64(l){q=i
l=l-1
n=n-4
goto i
}
d=i
c:if d==0{e=c
goto b
}
y= *_i32(a,uint32(d+base.I32_wrap_i64(j)&15<<2))
e=y
b:f=e
a:return f
e:j=0
goto f
d:return 0
g:w= *_i32(a,uint32(o<<3)+uint32(_consts[111]))
k=w
goto h
}
func Fn19174(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,e,c,d,f,g,h int32
a=Fn17101(m,24339304,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a==0{goto b
}
c=0
*(*int32)(unsafe.Add(b,uint32(a)+28))=c
*(*int32)(unsafe.Add(b,uint32(a)+24))=l0
if l1==c{goto c
}
d=Fn18840(m,l1,9135575,102)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+28))=d
if d!=0{goto d
}
Fn18829(m,0,9135575,115)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17094(m,a,24339304)
b=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
b:return 0
c:return a
d:return a
}
func Fn19205(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,c,h,b,d,i,e,j,f,k,l int32
g= *_i32(a,uint32(l1)+16)
c=Fn19065(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if l1!=0{goto b
}
b=0
c:if c==22{goto d
}
e=0
e:if b==0{goto f
}
j= *_i32(a,uint32(b))
f=j
g:if b!=0{}
h:k=Fn17466(m,l0,l1,l2,l3^1024,c,0,e,24339304,f)
a=m.M
l=m.ExcPending
if l==0{return k
}
a:return 0
b:b=l1+24
goto c
d:d= *_i32(a,uint32(l1)+20)
if d!=0{i= *_i32(a,uint32(d)+4)
e=i
goto e
}
return 0
f:f=0
goto g
goto h
}
func Fn19256(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,j,k,l,n,g,o,h,e,f,b,p,q,r,c int32
d=Fn18739(m,l1,3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d==0{goto c
}
j= *_i32(a,uint32(d))
k= *_i32(a,uint32(j))
if base.B2i32(k==1)==0{goto d
}
if l0!=0{goto e
}
h=24
f:e= *_i32(a,uint32(d+h))
f=l2-1
b=0
if e==b{c=b
goto b
}
if f<0{c=b
goto b
}
p= *_i32(a,uint32(e))
if p<=f{c=b
goto b
}
q= *_i32(a,uint32(e)+4)
r= *_i32(a,uint32(q+f<<2))
c=r
b:return c
a:return 0
c:return 0
d:Fn17928(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17929(m,9129808,228,8635938)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
g=0
Fn17930(m,15,786703,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
return 0
e:h=20
goto f
}
func Fn19320(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,b,c,h,i,j,k,l,n,o,p,d int32
e= *_i32(a,uint32(l1))
f=Fn19065(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==912{goto d
}
l=Fn17213(m,l0,9843598)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if 0<l{goto b
}
return 0
c:return d
b:if l2==0{goto e
}
o=Fn19526(m,l0,l2,l3)
a=m.M
p=m.ExcPending
if p==0{d=o
goto c
}
a:return 0
d:b=0
c=Fn19352(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn19321(m,l0,b,c,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn19337(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if i==0{d=b
goto c
}
goto b
e:return 1
}
func Fn19373(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,f,g,h,i,j,k,e,l,c int32
b=0
d= *_i32(a,uint32(l0)+28)
if l1|d==b{c=b
goto a
}
f= *_i32(a,uint32(l0)+32)
if l2|f==0{c=b
goto a
}
if l1!=0{goto c
}
d:if l2!=0{goto e
}
b:e=1
l= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=l+e
c=e
a:return c
c:Fn17305(m,d)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l0)+28)=l1
h= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=h|4
goto d
}
f:return 0
e:i= *_i32(a,uint32(l0)+32)
Fn17305(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
*_i32(a,uint32(l0)+32)=l2
k= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=k|4
goto b
goto b
}
func Fn19399(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var c,d,a,e,f,g,b,h int32
if l1<l3{goto b
}
if l3<l1{goto c
}
if l3!=0{goto d
}
e:return 1
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9131597,24,8926456)
d=m.ExcPending
if d!=0{goto a
}
a=0
Fn17930(m,4,110,a,a)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:Fn17928(m)
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9131597,29,8926456)
g=m.ExcPending
if g!=0{goto a
}
b=0
Fn17930(m,4,122,b,b)
h=m.ExcPending
if h!=0{goto a
}
return 0
d:base.MemoryCopy(m,l0,l2,l3)
goto e
}
func Fn19487(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=int32(*_u8(a,uint32(l0)+32))
if b&1==0{goto b
}
c= *_i32(a,uint32(l0)+4)
Fn18829(m,c,9133983,53)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0))
if e!=3{goto b
}
f= *_i32(a,uint32(l0)+20)
Fn18829(m,f,9133983,56)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+24)
Fn18829(m,h,9133983,57)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
Fn18829(m,j,9133983,58)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:Fn18829(m,l0,9133983,68)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
}
func Fn19587(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,d,l,n,h,c,e,o,p,q,f,r,s,i,t int32
var j,u,v,k,w int32
g=0
b= *_i32(a,uint32(l0)+4)
d=Fn19983(m,l1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d!=0{goto d
}
k=g
e:return k
c:Fn19982(m,d)
a=m.M
w=m.ExcPending
if w==0{return 0
}
a:return 0
d:if b==0{goto f
}
n= *_i32(a,uint32(b))
h=n
g:if 0<h{goto h
}
i:u=Fn19981(m,d,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<0{goto c
}
k=d
goto e
f:h= -1
goto g
h:c=g
j:e=0
if b==e{f=e
goto b
}
if c<0{f=e
goto b
}
o= *_i32(a,uint32(b))
if o<=c{f=e
goto b
}
p= *_i32(a,uint32(b)+4)
q= *_i32(a,uint32(p+c<<2))
f=q
b:r=Fn19949(m,d,f,base.B2i32(c==0))
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto c
}
i=c+1
if b==0{goto k
}
t= *_i32(a,uint32(b))
j=t
l:if i<j{c=i
goto j
}
goto i
k:j= -1
goto l
}
func Fn19593(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,k,f,c,d,l,n,o,e,p,q,r,s,g,t int32
var h,u,i int32
_,_=p,r
j=m.G0
b=j-96
m.G0=b
*_i32(a,uint32(b)+92)=l2
if l1==0{goto c
}
k= *_i32(a,uint32(l1))
f=k
d:if 0<f{goto e
}
i=l2
f:m.G0=b+96
return i
c:f= -1
goto d
e:c=0
g:d=0
if l1==d{e=d
goto a
}
if c<0{e=d
goto a
}
l= *_i32(a,uint32(l1))
if l<=c{e=d
goto a
}
n= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(n+c<<2))
e=o
a:p=Fn17010(m,b,80,e)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
r=Fn19780(m,0,b,b+92)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
g=c+1
if l1==0{goto h
}
t= *_i32(a,uint32(l1))
h=t
i:if g<h{c=g
goto g
}
u= *_i32(a,uint32(b)+92)
i=u
goto f
b:return 0
h:h= -1
goto i
}
func Fn19857(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,d,g,h,i,j,c,k,e int32
if l1==0{goto b
}
b=Fn18827(m,8,9120737,637)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+4)=l1
d=1
*_i32(a,uint32(b))=d
g=Fn19858(m,l0,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{e=d
goto c
}
b:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9120737,588,8470522)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=0
Fn17930(m,11,524299,c,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=c
c:return e
a:return 0
}
func Fn19859(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,g,h,i,c,j,d int32
if l1==0{goto b
}
b=Fn18827(m,8,9120737,637)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto b
}
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=2
f=Fn19858(m,l0,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{d=1
goto c
}
b:Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9120737,597,8785898)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn17930(m,11,524299,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=c
c:return d
a:return 0
}
func Fn19948(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,r,h,k,c,s,i,b,d,t,u,v,e,l,j,w int32
var n,x,y,z,o,p,q,f int32
g=Fn19055(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
if g==0{goto d
}
h= -1
if l0==0{f=h
goto a
}
k=l2|l2>>31+1
c= *_i32(a,uint32(l0))
if c==0{goto e
}
s= *_i32(a,uint32(c))
i=s
f:if i<=k{f=h
goto a
}
b=k
g:d=0
if c==d{e=d
goto b
}
if b<0{e=d
goto b
}
t= *_i32(a,uint32(c))
if t<=b{e=d
goto b
}
u= *_i32(a,uint32(c)+4)
v= *_i32(a,uint32(u+b<<2))
e=v
b:l= *_i32(a,uint32(e))
j= *_i32(a,uint32(l)+12)
w= *_i32(a,uint32(g)+12)
n=j-w
if n!=0{goto h
}
if j==0{goto i
}
x= *_i32(a,uint32(l)+16)
y= *_i32(a,uint32(g)+16)
z=Fn37983(m,x,y,j)
a=m.M
o=z
j:p=o
k:if p!=0{goto l
}
f=b
a:return f
c:return 0
d:return-2
e:i= -1
goto f
h:o=n
goto j
i:p=0
goto k
l:q=b+1
if q<i{b=q
goto g
}
f=h
goto a
}
func Fn20027(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,f,g,h,d,e,i,j,c int32
a=Fn17101(m,24363748,l0,l1)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if a!=0{goto d
}
b:c=0
c:return c
a:return 0
d: *(*int32)(unsafe.Add(b,uint32(a)+216))=l0
g= *(*int32)(unsafe.Add(b,uint32(a)+220))
Fn18829(m,g,9134655,144)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
*(*int32)(unsafe.Add(b,uint32(a)+220))=d
if l1==d{c=a
goto c
}
e=Fn18840(m,l1,9134655,147)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+220))=e
if e!=0{c=a
goto c
}
Fn17094(m,a,24363748)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn20062(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,h,i,j,k,c,b,l,f,n,o,p,q,d,g,r int32
_=p
e=0
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
m.G0=j-32
if l0==0{goto e
}
k= *_i32(a,uint32(l0)+8)
c=k
f:if c==0{d=e
goto a
}
b=Fn17197(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if b==0{d=e
goto a
}
f= *(*int32)(unsafe.Add(a,_consts[113]))
if f!=0{goto g
}
c:p=Fn17198(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
g=0
h:r=m.G0
m.G0=r+32
return g
d:base.Wasm_trap_unreachable()
for{}
a:g=d
goto h
e:c=0
goto f
b:return 0
i: *_i32(a,uint32(b)+40)=l1
d=b
goto a
g:n=m.T0[f].(func(*base.Module,int32)int32)(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{goto i
}
goto c
goto c
}
func Fn20396(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
if l1!=0{b= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+128)=b
c= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+132)=c
d= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+136)=d
e= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+140)=e
f= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+144)=f
g= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+148)=g
h= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+152)=h
i= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+156)=i
}else{}
*_i32(a,uint32(l0)+240)=0
return 1
}
func Fn20428(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var e,f,b,a,d int32
e=0
f= *(*int32)(unsafe.Add(c,uint32(l0)))
if f!=0{a=l5
goto b
}
b= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if b==0{a=l5
goto b
}
if uint32(l5)<uint32(b){d=e
goto c
}
*(*int32)(unsafe.Add(c,uint32(l0)+8))=l4+l5-b
a=l5-b
b:if uint32(l3)<uint32(a){d=e
goto c
}
if l1==0{goto a
}
if l1==l4{goto a
}
if a==0{goto a
}
base.MemoryCopy(m,l1,l4,a)
a: *(*int32)(unsafe.Add(c,uint32(l2)))=a
d=1
c:return d
}
func Fn20464(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ax,ak,Q,s,t,h,R,S,T,l,o,u,U,al,am,v int32
var ay,w,d,b,az,i,aA,e,aB,aC,V,x,y,p,an,aD int32
var z,aE,aF,aG,aH,W,A,aI,B,aJ,aK,aL,aM,X,Y,aN int32
var C,aO,aP,aQ,aR,Z,ao,ap,aq,D,ar,aa,E,F,j,ab int32
var ac,ad,n,q,G,ae,as,at,H,aS,I,f,c,aT,k,aU int32
var g,aV,aW,af,J,K,r,au,aX,L,aY,aZ,a0,a1,ag,N int32
var a2,O,a3,a4,a5,a6,ah,ai,a7,P,a8,a9,ba,bb,aj,av int32
var aw int32
ax=int32(*_u8(a,uint32(l0)+80))
ak=l0+128
Q= *_i32(a,uint32(l1)+12)
s=16
t= -16711936
h=8
R= *_i32(a,uint32(l1)+8)
S= *_i32(a,uint32(l1)+4)
T= *_i32(a,uint32(l1))
l=0
o=int32(uint32((Q^base.I32_rotr(Q,s))&t)>>(uint(h)%32))^base.I32_rotr(Q,h)^ -1301273892
u=int32(uint32((R^base.I32_rotr(R,s))&t)>>(uint(h)%32))^base.I32_rotr(R,h)^1736282519
U=int32(uint32((S^base.I32_rotr(S,s))&t)>>(uint(h)%32))^base.I32_rotr(S,h)^1453994832
al=int32(uint32((T^base.I32_rotr(T,s))&t)>>(uint(h)%32))^base.I32_rotr(T,h)^ -1548633402
am= -4
for{v=l+ak
ay= *_i32(a,uint32(l)+uint32(_consts[114]))
w=o^ay^u^U
d=16
b=255
az=int32(*_u8(a,uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[115])))
i=24
aA=int32(*_u8(a,uint32(int32(uint32(w)>>(uint(i)%32)))+uint32(_consts[115])))
e=8
aB=int32(*_u8(a,uint32(int32(uint32(w)>>(uint(e)%32))&b)+uint32(_consts[115])))
aC=int32(*_u8(a,uint32(w&b)+uint32(_consts[115])))
V=az<<(uint(d)%32)|aA<<(uint(i)%32)|aB<<(uint(e)%32)|aC
x=13
y=23
p=al^base.I32_rotl(V,x)^base.I32_rotl(V,y)^V
*_i32(a,uint32(v))=p
an=4
aD= *_i32(a,uint32(l)+uint32(_consts[116]))
z=o^aD^u^p
aE=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[115])))
aF=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(i)%32)))+uint32(_consts[115])))
aG=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(e)%32))&b)+uint32(_consts[115])))
aH=int32(*_u8(a,uint32(z&b)+uint32(_consts[115])))
W=aE<<(uint(d)%32)|aF<<(uint(i)%32)|aG<<(uint(e)%32)|aH
A=base.I32_rotl(W,x)^base.I32_rotl(W,y)^U^W
*_i32(a,uint32(v+an))=A
aI= *_i32(a,uint32(l)+uint32(_consts[117]))
B=o^aI^p^A
aJ=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(d)%32))&b)+uint32(_consts[115])))
aK=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(i)%32)))+uint32(_consts[115])))
aL=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(e)%32))&b)+uint32(_consts[115])))
aM=int32(*_u8(a,uint32(B&b)+uint32(_consts[115])))
X=aJ<<(uint(d)%32)|aK<<(uint(i)%32)|aL<<(uint(e)%32)|aM
Y=base.I32_rotl(X,x)^base.I32_rotl(X,y)^u^X
*_i32(a,uint32(v+e))=Y
aN= *_i32(a,uint32(l)+uint32(_consts[118]))
C=p^aN^A^Y
aO=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[115])))
aP=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(i)%32)))+uint32(_consts[115])))
aQ=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[115])))
aR=int32(*_u8(a,uint32(C&b)+uint32(_consts[115])))
Z=aO<<(uint(d)%32)|aP<<(uint(i)%32)|aQ<<(uint(e)%32)|aR
ao=base.I32_rotl(Z,x)^base.I32_rotl(Z,y)^o^Z
*_i32(a,uint32(v+12))=ao
ap=am+an
if uint32(ap)<28{l=l+d
o=ao
u=Y
U=A
al=p
am=ap
continue
}
break
break
}
if ax&2!=0{aq=12783
}else{aq=12791
}
*_i32(a,uint32(l0)+396)=aq
D=l1+int32(uint32(l2)>>1)
ar=l0+256
aa= *_i32(a,uint32(D)+12)
E=16
F= -16711936
j=8
ab= *_i32(a,uint32(D)+8)
ac= *_i32(a,uint32(D)+4)
ad= *_i32(a,uint32(D))
n=0
q=int32(uint32((aa^base.I32_rotr(aa,E))&F)>>(uint(j)%32))^base.I32_rotr(aa,j)^ -1301273892
G=int32(uint32((ab^base.I32_rotr(ab,E))&F)>>(uint(j)%32))^base.I32_rotr(ab,j)^1736282519
ae=int32(uint32((ac^base.I32_rotr(ac,E))&F)>>(uint(j)%32))^base.I32_rotr(ac,j)^1453994832
as=int32(uint32((ad^base.I32_rotr(ad,E))&F)>>(uint(j)%32))^base.I32_rotr(ad,j)^ -1548633402
at= -4
for{H=n+ar
aS= *_i32(a,uint32(n)+uint32(_consts[114]))
I=q^aS^G^ae
f=16
c=255
aT=int32(*_u8(a,uint32(int32(uint32(I)>>(uint(f)%32))&c)+uint32(_consts[115])))
k=24
aU=int32(*_u8(a,uint32(int32(uint32(I)>>(uint(k)%32)))+uint32(_consts[115])))
g=8
aV=int32(*_u8(a,uint32(int32(uint32(I)>>(uint(g)%32))&c)+uint32(_consts[115])))
aW=int32(*_u8(a,uint32(I&c)+uint32(_consts[115])))
af=aT<<(uint(f)%32)|aU<<(uint(k)%32)|aV<<(uint(g)%32)|aW
J=13
K=23
r=as^base.I32_rotl(af,J)^base.I32_rotl(af,K)^af
*_i32(a,uint32(H))=r
au=4
aX= *_i32(a,uint32(n)+uint32(_consts[116]))
L=q^aX^G^r
aY=int32(*_u8(a,uint32(int32(uint32(L)>>(uint(f)%32))&c)+uint32(_consts[115])))
aZ=int32(*_u8(a,uint32(int32(uint32(L)>>(uint(k)%32)))+uint32(_consts[115])))
a0=int32(*_u8(a,uint32(int32(uint32(L)>>(uint(g)%32))&c)+uint32(_consts[115])))
a1=int32(*_u8(a,uint32(L&c)+uint32(_consts[115])))
ag=aY<<(uint(f)%32)|aZ<<(uint(k)%32)|a0<<(uint(g)%32)|a1
N=base.I32_rotl(ag,J)^base.I32_rotl(ag,K)^ae^ag
*_i32(a,uint32(H+au))=N
a2= *_i32(a,uint32(n)+uint32(_consts[117]))
O=q^a2^r^N
a3=int32(*_u8(a,uint32(int32(uint32(O)>>(uint(f)%32))&c)+uint32(_consts[115])))
a4=int32(*_u8(a,uint32(int32(uint32(O)>>(uint(k)%32)))+uint32(_consts[115])))
a5=int32(*_u8(a,uint32(int32(uint32(O)>>(uint(g)%32))&c)+uint32(_consts[115])))
a6=int32(*_u8(a,uint32(O&c)+uint32(_consts[115])))
ah=a3<<(uint(f)%32)|a4<<(uint(k)%32)|a5<<(uint(g)%32)|a6
ai=base.I32_rotl(ah,J)^base.I32_rotl(ah,K)^G^ah
*_i32(a,uint32(H+g))=ai
a7= *_i32(a,uint32(n)+uint32(_consts[118]))
P=r^a7^N^ai
a8=int32(*_u8(a,uint32(int32(uint32(P)>>(uint(f)%32))&c)+uint32(_consts[115])))
a9=int32(*_u8(a,uint32(int32(uint32(P)>>(uint(k)%32)))+uint32(_consts[115])))
ba=int32(*_u8(a,uint32(int32(uint32(P)>>(uint(g)%32))&c)+uint32(_consts[115])))
bb=int32(*_u8(a,uint32(P&c)+uint32(_consts[115])))
aj=a8<<(uint(f)%32)|a9<<(uint(k)%32)|ba<<(uint(g)%32)|bb
av=base.I32_rotl(aj,J)^base.I32_rotl(aj,K)^q^aj
*_i32(a,uint32(H+12))=av
aw=at+au
if uint32(aw)<28{n=n+f
q=av
G=ai
ae=N
as=r
at=aw
continue
}
break
break
}
*_i32(a,uint32(l0)+392)=ar
*_i32(a,uint32(l0)+388)=ak
*_i32(a,uint32(l0)+400)=12783
*_i64(a,uint32(l0)+404)=0
return 1
}
func Fn20660(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,d,c,e int32
f=m.G0
b=f-16
*_i32(a,uint32(b)+4)=base.B2i32(uint32(l0)<9)
g= *_i32(a,uint32(b)+4)
if g==0{return 0
}
d=4-l0
c=d&(l0-8380422)>>31
*_i32(a,uint32(b)+8)=c
e=c^ -1
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(l1))=e&d|c&(8380421-l0)
return 1
}
func Fn20888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,f,c,b,g,h,i,j,k,l int32
var d int64
_,_,_,_,_,_=g,h,i,j,k,l
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+144)
c= *_i32(a,uint32(f)+12)
b= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+56)=6620516959819538809
*_i64(a,uint32(b)+48)=2270897969802886507
*_i64(a,uint32(b)+40)= -7276294671716946913
*_i64(a,uint32(b)+32)=5840696475078001361
*_i64(a,uint32(b)+24)= -6534734903238641935
*_i64(a,uint32(b)+16)=4354685564936845355
*_i64(a,uint32(b)+8)= -4942790177534073029
*_i64(a,uint32(b))=7640891576956012808
d=0
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+208)=274877906944
g=Fn20717(m,b,l1,c)
a=m.M
h=Fn20717(m,b,24445264,128-c)
a=m.M
i=Fn20717(m,b,l2,22)
a=m.M
j=Fn20717(m,b,l3,c)
a=m.M
k=Fn20717(m,b,l4,c)
a=m.M
*_i32(a,uint32(b)+212)=c
l=Fn20715(m,l5,b)
a=m.M
return 1
}
func Fn20889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,f,c,b,g,h,i,j,k,l,n,o int32
var d int64
_,_,_,_,_=g,h,i,j,o
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+144)
c= *_i32(a,uint32(f)+12)
b= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+56)=6620516959819538809
*_i64(a,uint32(b)+48)=2270897969802886507
*_i64(a,uint32(b)+40)= -7276294671716946913
*_i64(a,uint32(b)+32)=5840696475078001361
*_i64(a,uint32(b)+24)= -6534734903238641935
*_i64(a,uint32(b)+16)=4354685564936845355
*_i64(a,uint32(b)+8)= -4942790177534073029
*_i64(a,uint32(b))=7640891576956012808
d=0
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+208)=274877906944
g=Fn20717(m,b,l1,c)
a=m.M
h=Fn20717(m,b,24445264,128-c)
a=m.M
i=Fn20717(m,b,l2,22)
a=m.M
j=Fn20717(m,b,l3,l4)
a=m.M
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+144)
n= *_i32(a,uint32(l)+12)
*_i32(a,uint32(b)+212)=n
o=Fn20715(m,l5,b)
a=m.M
return 1
}
func Fn21079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,b,g,h,i,j,k,c,l,d,n,o,p,q,e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0))
h=Fn21466(m,g,l1,b+12,b+8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(b)+8)
c= *_i32(a,uint32(l0))
if c==0{goto c
}
l= *_i32(a,uint32(c)+4)
d=l
d:n=Fn21076(m,j,k,l3,l4,d,l0+4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+12)
Fn18829(m,p,9128530,95)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=n
e:m.G0=b+16
return e
a:return 0
b:e=1
goto e
c:d=0
goto d
}
func Fn21219(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,d,i,j,e,k,l,n,b,o,f,g,p,c int32
h= *_i32(a,uint32(l0)+140)
if h!=0{goto c
}
d=0
d:if d==0{goto e
}
l= *_i32(a,uint32(l0)+144)
n= *_i32(a,uint32(l)+12)
b=n<<2
if l1==0{c=b
goto b
}
o= *_i32(a,uint32(l0)+140)
if o!=0{goto f
}
f=0
g:g=Fn18843(m,f,b,9118415,1063)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1))=g
if g!=0{c=b
goto b
}
c=0
b:return c
c:d=l0
goto d
e:Fn17928(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn17929(m,9118415,1057,8678906)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=0
Fn17930(m,57,786690,e,e)
a=m.M
k=m.ExcPending
if k==0{return 0
}
a:return 0
f:f=l0
goto g
}
func Fn21539(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{var a,c,d,e,b,f,g,h,i,j,k,l int32
a=Fn18082(m,l1)
c=m.ExcPending
if c!=0{goto a
}
if a<=0{goto b
}
if l7!=a{goto c
}
g=Fn18080(m,l1)
h=m.ExcPending
if h!=0{goto a
}
i=Fn18082(m,l1)
j=m.ExcPending
if j!=0{goto a
}
k=Fn18467(m,l0,0,g,0,l2,l3,l4,l5,l6,i,0)
l=m.ExcPending
if l==0{return base.B2i32(k!=0)
}
a:return 0
b:return 0
c:Fn17928(m)
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9130851,649,8523575)
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,57,139,b,b)
f=m.ExcPending
if f!=0{goto a
}
return 0
}
func Fn21594(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i int32
var b int64
c= *_i32(a,uint32(l0))
Fn20067(m,l0+4)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+20)
Fn18829(m,e,9131056,156)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(l0)+16)
Fn18831(m,g,h,9131056,157)
a=m.M
i=m.ExcPending
if i==0{b=0
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i32(a,uint32(l0))=c
return
}
a:return
}
func Fn21669(m*base.Module,l0 int32)int32{a:=m.M
var c,j,b,e,k,f,l,n,o,g,p,q,h,i,r,s int32
var d int32
c=0
j=m.G0
b=j-16
m.G0=b
e=b+4
if e==c{goto c
}
k= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(e))=k
f=1
d:if f==0{d=c
goto a
}
l=Fn18860(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
if l==0{d=c
goto a
}
if b==0{goto e
}
o= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b))=o
g=1
f:if g==0{d=c
goto a
}
p= *_i32(a,uint32(b)+4)
q= *_i32(a,uint32(b))
if p==q{goto g
}
r=Fn18870(m,l0,48,1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r==0{d=c
goto a
}
h:d=1
a:m.G0=b+16
return d
c:f=0
goto d
b:return 0
e:g=0
goto f
g:h= *_i32(a,uint32(l0)+20)
if h==0{goto i
}
*_i32(a,uint32(h)+16)=2
i=1
j:if i!=0{goto h
}
d=c
goto a
i:i=0
goto j
}
func Fn21878(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,b,e,f,g,h,i,j,k,l int32
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+4)
c=d
c:b=Fn18827(m,24,9121663,390)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto d
}
e:return 0
b:c=0
goto c
a:return 0
d: *_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=c
f=Fn21879(m,b,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto f
}
h= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(b)+12)
Fn18836(m,h,i,9121663,532)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn20064(m,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18829(m,b,9121663,534)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto e
f:return b
}
func Fn21888(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,b,e,f,g,h,i,j,k,l int32
if l0==0{goto b
}
d= *_i32(a,uint32(l0)+4)
c=d
c:b=Fn18827(m,24,9121663,390)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto d
}
e:return 0
b:c=0
goto c
a:return 0
d: *_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=c
f=Fn21889(m,b,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto f
}
h= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(b)+12)
Fn18836(m,h,i,9121663,532)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn20064(m,b+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18829(m,b,9121663,534)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto e
f:return b
}
func Fn21985(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var e,c,i,f,g,j,a,k,h,l,b int32
e=0
if l0==e{b=e
goto a
}
if l1&3==0{goto c
}
c=0
i=base.B2i32(l1&2==c)
f= *(*int32)(unsafe.Add(d,uint32(l0)+16))
g=i&base.B2i32(f!=c)
if l1&2==c{a=g
goto b
}
if f==0{a=g
goto b
}
j= *(*int32)(unsafe.Add(d,uint32(l0)+20))
a=base.B2i32(j!=0)
b:k=base.B2i32(l1&1==0)
h=k&a
if l1&1==0{b=h
goto a
}
if a==0{b=h
goto a
}
l= *(*int32)(unsafe.Add(d,uint32(l0)+24))
b=base.B2i32(l!=0)
a:return b
c:return 1
}
func Fn22074(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,h,b,i,j,k,l,d,n,e,o,p,c,q,r,f int32
g=Fn22075(m,l0,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto b
}
f=0
c:return f
a:return 0
b:b= *_i32(a,uint32(l0)+4)
if l1!=0{goto d
}
c=0
q=Fn18041(m,b,c,c,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=q
goto c
d:i=Fn18078(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=l2{goto e
}
e=0
o=Fn18041(m,b,e,l1,e)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return base.B2i32(o!=0)
e:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9120041,113,8411900)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=0
Fn17930(m,57,105,d,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return 0
}
func Fn22151(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,g,d,h,i,f,j,k,l,n,o,e,p,c int32
b=0
g=m.G0
d=g-32
m.G0=d
if l0==b{c=b
goto a
}
h=Fn22152(m,l5,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{c=b
goto a
}
f= *_i32(a,uint32(l0))
if f!=0{goto c
}
d:k=Fn22153(m,l0,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k!=0{goto e
}
e=b
f:p= *_i32(a,uint32(l0))
if p==0{c=e
goto a
}
c=e
a:m.G0=d+32
return c
b:return 0
c:j= *_i32(a,uint32(f))
if base.B2i32(j==1)==0{c=b
goto a
}
goto d
e:n=Fn22129(m,l0,l1,l2,l3,l4)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
e=n
goto f
}
func Fn22167(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,c,h,i,f,j,g,k,l,b,n,o,p,d int32
e=0
c= *_i32(a,uint32(l0)+140)
h= *_i32(a,uint32(c)+8)
Fn17985(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
f=Fn17984(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(c)+8)=f
if f==0{d=e
goto b
}
g=c+16
k=Fn22180(m,l0,g,255,l1,l2,l3,l4,l5,l6)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k==0{d=e
goto b
}
b=0
n= *_i32(a,uint32(l0)+132)
o=Fn22180(m,l0,c+127,b,g,n,b,b,b,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=o
b:return d
a:return 0
}
func Fn22169(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,c,d,g,h,i,f,b,j,k,l int32
e= *_i32(a,uint32(l0)+140)
c=e+127
d=e+16
g= *_i32(a,uint32(l0)+132)
h=Fn22180(m,l0,c,1,d,g,l1,l2,l3,l4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
f= *_i32(a,uint32(l0)+132)
if f!=0{goto c
}
d:b=0
j= *_i32(a,uint32(l0)+132)
k=Fn22180(m,l0,c,b,d,j,b,b,b,b)
a=m.M
l=m.ExcPending
if l==0{return k
}
a:return 0
b:return 0
c:base.MemoryCopy(m,d,c,f)
goto d
}
func Fn22171(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,g,d,h,i,f,j,k,l,n,o,e,p,c int32
b=0
g=m.G0
d=g-32
m.G0=d
if l0==b{c=b
goto a
}
h=Fn22172(m,l5,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{c=b
goto a
}
f= *_i32(a,uint32(l0))
if f!=0{goto c
}
d:k=Fn22173(m,l0,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k!=0{goto e
}
e=b
f:p= *_i32(a,uint32(l0))
if p==0{c=e
goto a
}
c=e
a:m.G0=d+32
return c
b:return 0
c:j= *_i32(a,uint32(f))
if base.B2i32(j==1)==0{c=b
goto a
}
goto d
e:n=Fn22129(m,l0,l1,l2,l3,l4)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
e=n
goto f
}
func Fn22192(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,g,d,h,i,f,j,k,l,n,o,e,p,c int32
b=0
g=m.G0
d=g-32
m.G0=d
if l0==b{c=b
goto a
}
h=Fn22193(m,l5,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{c=b
goto a
}
f= *_i32(a,uint32(l0))
if f!=0{goto c
}
d:k=Fn22194(m,l0,d)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if k!=0{goto e
}
e=b
f:p= *_i32(a,uint32(l0))
if p==0{c=e
goto a
}
c=e
a:m.G0=d+32
return c
b:return 0
c:j= *_i32(a,uint32(f))
if base.B2i32(j==1)==0{c=b
goto a
}
goto d
e:n=Fn22129(m,l0,l1,l2,l3,l4)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
e=n
goto f
}
func Fn22257(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,g,a,e,h,i,j,f,k,l,d int32
b=0
g=m.G0
a=g-80
m.G0=a
*(*int32)(unsafe.Add(c,uint32(a)+12))=b
if l0==b{d=b
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+340))
if e==0{d=b
goto a
}
if l1!=0{goto c
}
f=0
d:k=Fn22232(m,l0,l1,l2,l3,a+16,f)
c=m.M
l=m.ExcPending
if l!=0{goto b
}
d=k
a:m.G0=a+80
return d
c:h=Fn17994(m,e,a+16,a+12)
c=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{d=b
goto a
}
j= *(*int32)(unsafe.Add(c,uint32(a)+12))
f=j
goto d
b:return 0
}
func Fn22324(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var b,g,a,e,h,i,j,f,k,l,d int32
b=0
g=m.G0
a=g-80
m.G0=a
*(*int32)(unsafe.Add(c,uint32(a)+12))=b
if l0==b{d=b
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+336))
if e==0{d=b
goto a
}
if l1!=0{goto c
}
f=0
d:k=Fn22299(m,l0,l1,l2,l3,a+16,f)
c=m.M
l=m.ExcPending
if l!=0{goto b
}
d=k
a:m.G0=a+80
return d
c:h=Fn17994(m,e,a+16,a+12)
c=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{d=b
goto a
}
j= *(*int32)(unsafe.Add(c,uint32(a)+12))
f=j
goto d
b:return 0
}
func Fn22565(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,c,d,g,h int32
b=Fn18827(m,344,9130214,124)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto c
}
if l0==0{goto d
}
f= *_i32(a,uint32(l0)+4)
c=f
e: *_i32(a,uint32(b))=c
if l1==0{goto b
}
d=Fn18840(m,l1,9130214,130)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+4)=d
if d!=0{goto b
}
Fn18829(m,b,9130214,131)
a=m.M
h=m.ExcPending
if h==0{return 0
}
a:return 0
c:return 0
d:c=0
goto e
b: *_i32(a,uint32(b)+13)=3362131
*_i32(a,uint32(b)+332)=32
return b
}
func Fn22796(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i int32
var b int64
if l0!=0{goto b
}
c:return
b:Fn20067(m,l0+4)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+20)
Fn18829(m,d,9135620,120)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l0)+16)
Fn18831(m,f,g,9135620,121)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=0
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
Fn18829(m,l0,9135620,131)
a=m.M
i=m.ExcPending
if i==0{goto c
}
a:return
}
func Fn22823(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c= *_i32(a,uint32(l4))
d= *_i32(a,uint32(l1))
e=l2-d
if uint32(c)<uint32(e){b=c
}else{b=e
}
if b!=0{f= *_i32(a,uint32(l3))
base.MemoryCopy(m,l0+d,f,b)
}else{}
g= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=g-b
h= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=h+b
i= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=i+b
j= *_i32(a,uint32(l4))
return j&(0-l2)
}
func Fn22880(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,d,f,j,k,g,h,i int32
if l0==0{goto b
}
if l1==0{goto c
}
b=l0
c=l1
d:d=int32(*_u8(a,uint32(b)))
f=int32(*_u8(a,uint32(c)))
if d==f{goto e
}
j=int32(*_u8(a,uint32(d)+uint32(_consts[119])))
k=int32(*_u8(a,uint32(f)+uint32(_consts[119])))
g=j-k
if g!=0{i=g
goto a
}
f:h=1
b=b+h
c=c+h
goto d
a:return i
b:if l1!=0{goto g
}
e=0
h:i=e
goto a
g:e= -1
goto h
c:return 1
e:if d!=0{goto f
}
return 0
}
func Fn22946(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,i,e,j,f,k,g,h,l,n,o,p,b int32
c= *_i32(a,uint32(l0)+64)
d= *_i32(a,uint32(c))
if d==0{goto b
}
i= *_i32(a,uint32(d)+40)
e=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,c,21,l1)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
switch e{case 0,12:goto b
default:b=e
}
a:return b
b:f=0
k=int32(*_u8(a,uint32(l0)+7))
if k!=0{b=f
goto a
}
g=int32(*_u8(a,uint32(l0)+10))
if g==0{b=f
goto a
}
h= *_i32(a,uint32(l0)+64)
l= *_i32(a,uint32(h))
n= *_i32(a,uint32(l)+20)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,h,g)
a=m.M
p=m.ExcPending
if p==0{b=o
goto a
}
c:return 0
}
func Fn23055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,c,h,i,b,d int32
e=l1
a:f=Fn23045(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if f!=0{goto c
}
c= *_i32(a,uint32(l0)+108)
h= *_i32(a,uint32(l0)+112)
if h<=c{goto a
}
*_i32(a,uint32(l0)+108)=c+1
i= *_i32(a,uint32(l0)+104)
b=i+c*20
d=0
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l2
*_u16(a,uint32(b)+2)=uint16(d)
*_u8(a,uint32(b))=uint8(e)
*_u8(a,uint32(b)+1)=uint8(d)
return c
b:return 0
c:return 1
}
func Fn23129(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,j,k,l,n,c int32
var d,e int64
f=m.G0
g=m.G4
if f-g<65536{base.Wasm_trap_unreachable()
for{}
}else{h=m.G0
b=h-144
m.G0=b
i= *_i32(a,uint32(l0)+12)
j= *(*int32)(unsafe.Add(a,_consts[120]))
k=m.T0[j].(func(*base.Module,int32,int32)int32)(m,i,b)
a=m.M
l=m.ExcPending
if l!=0{return 0
}
if k!=0{n= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(l0)+20)=n
c=1802
}else{d= *_i64(a,uint32(b)+48)
if d!=1{e=d
}else{e=0
}
*_i64(a,uint32(l1))=e
c=0
}
m.G0=b+144
return c
}
}
func Fn23223(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n int32
_,_=g,i
b= *_i32(a,uint32(l0)+16)
if b!=0{goto a
}
b:n=1
*_u8(a,uint32(l0))=uint8(n)
*_i32(a,uint32(l0)+16)=0
return
a:c= *(*int32)(unsafe.Add(a,_consts[121]))
if c!=0{goto c
}
d:k= *(*int32)(unsafe.Add(a,_consts[125]))
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
goto b
c:d= *(*int32)(unsafe.Add(a,_consts[122]))
e=m.T0[d].(func(*base.Module,int32)int32)(m,b)
a=m.M
f=m.ExcPending
if f==0{g=28166848
h= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=h-e
i=28166884
j= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=j-1
goto d
}
e:return
}
func Fn23355(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,c,f,g,h,i,b,d int32
e=l1
c= *_i32(a,uint32(l0)+108)
f= *_i32(a,uint32(l0)+112)
if f<=c{g=Fn23055(m,l0,e,l2,l3,0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
*_i32(a,uint32(l0)+108)=c+1
i= *_i32(a,uint32(l0)+104)
b=i+c*20
d=0
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l2
*_u16(a,uint32(b)+2)=uint16(d)
*_u8(a,uint32(b))=uint8(e)
*_u8(a,uint32(b)+1)=uint8(d)
return c
}
func Fn23356(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,c,f,g,h,i,b,d int32
e=l1
c= *_i32(a,uint32(l0)+108)
f= *_i32(a,uint32(l0)+112)
if f<=c{g=Fn23055(m,l0,e,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
*_i32(a,uint32(l0)+108)=c+1
i= *_i32(a,uint32(l0)+104)
b=i+c*20
d=0
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l2
*_u16(a,uint32(b)+2)=uint16(d)
*_u8(a,uint32(b))=uint8(e)
*_u8(a,uint32(b)+1)=uint8(d)
return c
}
func Fn23435(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c int32
if l1==0{goto a
}
b= *_i32(a,uint32(l1))
g= *_i32(a,uint32(l1)+4)
if g<=b{goto b
}
*_i32(a,uint32(l1))=b+1
c=l1+b<<4
*_i32(a,uint32(c+20))=0
*_i64(a,uint32(c+12))=0
*_i32(a,uint32(c+8))=l2
return l1
a:d= *_i32(a,uint32(l0))
e=Fn23443(m,d,l2)
a=m.M
f=m.ExcPending
if f==0{return e
}
c:return 0
b:h= *_i32(a,uint32(l0))
i=Fn23509(m,h,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
return i
}
func Fn23537(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,f,g,h,i,c,d,j,k,l int32
_=k
e=m.G0
b=e-16
m.G0=b
f=int32(*_u8(a,uint32(l0)+219))
if f!=2{goto a
}
*_i32(a,uint32(b)+12)=l3
g= *_i32(a,uint32(l0))
h=Fn22929(m,g,l2,l3)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
c= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(c)+108)
j= *_i32(a,uint32(l0)+232)
k=Fn23478(m,c,190,d,j,0,h,-7)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if l1==0{goto a
}
*_i32(a,uint32(l0)+232)=d
a:m.G0=b+16
return
b:return
}
func Fn23569(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,c,d,i,e,j,k,l,n,b,o int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
c= *_i32(a,uint32(l1)+44)
if c!=0{goto d
}
e:e= *_i32(a,uint32(l1)+20)
j= *_i32(a,uint32(e))
if j<=l2{b=0
goto a
}
k= *_i32(a,uint32(e+l2<<4+8))
l=Fn23081(m,l0,k)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
b=l
a:o=m.G0
m.G0=o+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:d=Fn23569(m,l0,c,l2)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if d!=0{b=d
goto a
}
goto e
b:return 0
}
func Fn23602(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,f,d,g,h,i,c,e int32
_=g
if 0<l1{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(b)+112)
d= *_i32(a,uint32(b)+108)
if!(f<=d){*_i32(a,uint32(b)+108)=d+1
i= *_i32(a,uint32(b)+104)
c=i+d*20
e=0
*_i32(a,uint32(c)+16)=e
*_i32(a,uint32(c)+12)=e
*_i32(a,uint32(c)+8)=l2
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=161
goto b
}
g=Fn23055(m,b,161,l1,l2,0)
a=m.M
h=m.ExcPending
if h==0{return
}
return
}
func Fn23817(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,f,i,c,j,k,l int32
var g,d,e int64
h=m.G0
b=h-16
m.G0=b
f=8
Fn22879(m,f,b+f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
g=0
d= *_i64(a,uint32(b)+8)
if d<g{goto c
}
e=d
d:c= *_i32(a,uint32(l0))
j=int32(*_u8(a,uint32(c)+17))
if j&144!=0{goto e
}
l=4
*_u16(a,uint32(c)+16)=uint16(l)
*_i64(a,uint32(c))=e
b:m.G0=b+16
return
a:return
c:e=g-d&9223372036854775807
goto d
e:Fn22916(m,c,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn23881(m*base.Module,l0 int32){a:=m.M
var d,f,g,h,i,b,c,j,k,l int32
var e int64
d= *_i32(a,uint32(l0)+8)
f=int32(*_i16(a,uint32(d)+16))
if 0<=f{goto b
}
i= *_i32(a,uint32(d)+8)
b=i
c:if b!=0{goto d
}
e:return
b:g=Fn23012(m,l0,24)
a=m.M
h=m.ExcPending
if h==0{b=g
goto c
}
f:return
d:e= *_i64(a,uint32(b))
c= *_i32(a,uint32(l0))
j=int32(*_u8(a,uint32(c)+17))
if j&144!=0{goto g
}
l=4
*_u16(a,uint32(c)+16)=uint16(l)
*_i64(a,uint32(c))=e
a: *_i64(a,uint32(b))=0
goto e
g:Fn22916(m,c,e)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
goto a
goto a
}
func Fn23929(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,g,h,d,i,c,j,k,l int32
e=m.G0
b=e-128
m.G0=b
f=1
*_u16(a,uint32(b)+24)=uint16(f)
*_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=100
*_i32(a,uint32(b)+4)=b+26
*_i32(a,uint32(b))=l0
g= *_i32(a,uint32(l2))
Fn23918(m,b,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
Fn23403(m,b,d,d)
a=m.M
i=m.ExcPending
if i==0{c= *_i32(a,uint32(l0))
j=74
*_u8(a,uint32(c)+19)=uint8(j)
k=int32(*_u16(a,uint32(c)+16))
l=k|2048
*_u16(a,uint32(c)+16)=uint16(l)
m.G0=b+128
return
}
a:return
}
func Fn23944(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,d,e,c,h,f int32
var i int64
g=m.G0
b=g-16
m.G0=b
d=8
e=l0-d
c=Fn38025(m,e,l1+d)
a=m.M
if c!=0{goto a
}
i= *_i64(a,uint32(e))
*_i32(a,uint32(b)+4)=l1
*_u32(a,uint32(b))=uint32(i)
Fn22847(m,7,8581842,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
f=0
c:m.G0=b+16
return f
a: *_i64(a,uint32(c))=base.I64_extend_i32_s(l1)
f=c+8
goto c
b:return 0
}
func Fn24211(m*base.Module,l0 int32,l1 int32,l2 int32)int64{a:=m.M
var c,d,b int32
var e,f,g,h,i,j,k,l int64
c= *_i32(a,uint32(l1)+24)
d=int32(*_u8(a,uint32(l0)+23))
b=c+l2*d
e=int64(*_u8(a,uint32(b+5)))
f=int64(*_u8(a,uint32(b+4)))
g=int64(*_u8(a,uint32(b+6)))
h=int64(*_u8(a,uint32(b+7)))
i=int64(*_u8(a,uint32(b+8)))
j=int64(*_u8(a,uint32(b+9)))
k=int64(*_u8(a,uint32(b+10)))
l=int64(*_u8(a,uint32(b+11)))
return e<<48|f<<56|g<<40|h<<32|i<<24|j<<16|k<<8+l
}
func Fn24276(m*base.Module,l0 int32){a:=m.M
var d,b,i,j,k,e,f,c,l,n,o,g,h int32
d= *_i32(a,uint32(l0))
if d!=0{goto c
}
d:f= *_i32(a,uint32(l0)+8)
if f!=0{goto e
}
a:h=0
*_i32(a,uint32(l0)+16)=h
*_i32(a,uint32(l0)+4)=h
return
c:b=d
f:i= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=i
j= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
e= *_i32(a,uint32(l0))
if e!=0{b=e
goto f
}
goto d
b:return
e:c=f
g:l= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+8)=l
n= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
g= *_i32(a,uint32(l0)+8)
if g!=0{c=g
goto g
}
goto a
goto a
}
func Fn24285(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,h,i,j,f,c,g,d,e int32
b= *_i32(a,uint32(l0))
if b==0{goto a
}
h= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(b)+12)
if uint32(i)<=uint32(h){goto b
}
c=b
c:g= *_i32(a,uint32(c)+12)
d= *_i32(a,uint32(c)+8)
if!(uint32(g)<=uint32(d)){*_i32(a,uint32(l1))=d+c+16
*_i32(a,uint32(l2))=g-d
return 1
}
a:e=0
*_i32(a,uint32(l1))=e
*_i32(a,uint32(l2))=e
return e
b:Fn24284(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
f= *_i32(a,uint32(l0))
if f==0{goto a
}
c=f
goto c
d:return 0
}
func Fn24299(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,c,b,d,h,i,j,k,l,n int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
c= *_i32(a,uint32(l0))
if c!=0{goto c
}
d:n=m.G0
m.G0=n+32
return
b:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(l0))=0
b=c
e:d= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=0
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+12)
m.T0[i].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[k].(func(*base.Module,int32))(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if d!=0{b=d
goto e
}
goto d
a:return
}
func Fn24324(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,b,d,h,i,j,k,l,f,n,e int32
c=0
g=m.G0
b=g-16
m.G0=b
d= *_i32(a,uint32(l1)+192)
*_i32(a,uint32(b)+12)=c
if d==c{goto a
}
h= *_i32(a,uint32(d))
i= *_i32(a,uint32(h)+52)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,l0,14,b+12,0)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
if j!=0{goto a
}
l= *_i32(a,uint32(b)+12)
e=l
b:m.G0=b+16
return e&255
a:f= *_i32(a,uint32(l0)+16)
if f==0{e=c
goto b
}
n=int32(*_u8(a,uint32(f)+458))
e=n
goto b
c:return 0
}
func Fn24454(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,h,i,e,b,j,k,f,l,n,c,o,p,q,r,d int32
var s int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
e= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(e))
if b==0{goto c
}
j= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(b)+12)
f=base.B2i32(uint32(k)<=uint32(j))
d:if f==0{goto e
}
c= *_i32(a,uint32(l0)+4)
if c!=0{goto f
}
*_i32(a,uint32(l4))=0
d=56
a:s=m.G0
m.G0=s+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:f=1
goto d
e:l=Fn24283(m,e,l2,l3,l4)
a=m.M
n=m.ExcPending
if n==0{d=l
goto a
}
g:return 0
f:o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+36)
q=m.T0[p].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,l1,l2,l3,l4)
a=m.M
r=m.ExcPending
if r!=0{goto g
}
d=q
goto a
}
func Fn24570(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,z,p,q,b,c,d,j,k,l,r,A,B,C,s,n int32
var o,e,t,f,g,h,D,E,F,u,i,v,G,w,x int32
y= *_i32(a,uint32(l1)+180)
if y!=0{goto e
}
f:p=488
g:q= *_i32(a,uint32(p+l0))
if q!=0{goto h
}
i:x=0
j:return x
e:z=int32(*_u8(a,uint32(l0)+1072))
if z&64!=0{p=712
goto g
}
goto f
h:b=q
k:c= *_i32(a,uint32(b))
if c==0{goto c
}
if l2==0{goto c
}
d=int32(*_u8(a,uint32(c)))
if l3==0{goto l
}
if d==0{goto m
}
j=c+1
k=l2
l=l3
r=d
n:A=int32(*_u8(a,uint32(r)+uint32(_consts[127])))
B=int32(*_u8(a,uint32(k)))
C=int32(*_u8(a,uint32(B)+uint32(_consts[127])))
if A!=C{goto o
}
s=1
n=k+s
o=l-s
e=int32(*_u8(a,uint32(j)))
if e==0{f=n
g=e
h=o
goto a
}
t=1
if l!=t{j=j+t
k=n
l=o
r=e
goto n
}
f=n
g=e
h=o
a:if h==0{goto p
}
D=int32(*_u8(a,uint32(g)+uint32(_consts[127])))
E=int32(*_u8(a,uint32(f)))
F=int32(*_u8(a,uint32(E)+uint32(_consts[127])))
i=base.B2i32(D==F)
b:if i!=0{goto q
}
d:w= *_i32(a,uint32(b)+4)
if w!=0{b=w
goto k
}
goto i
c:u=0
i=base.B2i32(c|l2==u)&base.B2i32(l3!=u)
goto b
l:f=l2
g=d
h=l3
goto a
m:f=l2
g=d
h=l3
goto a
o:i=0
goto b
p:i=1
goto b
q:v= *_i32(a,uint32(b))
G=int32(*_u8(a,uint32(v+l3)))
if G&254==58{x=v
goto j
}
goto d
goto d
}
func Fn24599(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i,j,b,k,l,n,o int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
if l0!=0{goto d
}
e:o=m.G0
m.G0=o+32
return
c:base.Wasm_trap_unreachable()
for{}
d:f= *_i32(a,uint32(l0)+4)
g= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn24504(m,l0+8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn24504(m,l0+36)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b= *_i32(a,uint32(l0)+64)
if b!=0{goto f
}
b:l= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[l].(func(*base.Module,int32))(m,l0)
a=m.M
n=m.ExcPending
if n==0{goto e
}
a:return
f:Fn24599(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn24696(m*base.Module,l0 int32)int32{b:=m.M
var c,h,a,i,d,e,f int32
var g int64
c=0
if l0==c{return 0
}
h= *(*int32)(unsafe.Add(b,_consts[128]))
a=m.T0[h].(func(*base.Module,int32)int32)(m,368)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
if a!=0{base.MemoryFill(m,a,int32(0),int32(368))
g=0
*(*int64)(unsafe.Add(b,uint32(a)+72))=g
*(*int64)(unsafe.Add(b,uint32(a)+80))=g
d= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if d!=0{e=d
}else{e=l0
}
*(*int32)(unsafe.Add(b,uint32(e)+4))=a
*(*int32)(unsafe.Add(b,uint32(a)+360))=1
*(*int32)(unsafe.Add(b,uint32(a)))=l0
*(*int32)(unsafe.Add(b,uint32(l0)+8))=a
f=a
}else{f=c
}
return f
}
func Fn24904(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,h,c,i,j,k int32
b=Fn25192(m,l1,8746239)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
if l2!=0{goto a
}
if b==0{goto a
}
e=int32(*_u8(a,uint32(l1)+440))
if e&128==0{goto a
}
f= *_i32(a,uint32(b)+8)
if f!=0{goto a
}
g=Fn24897(m,l0,b,9180999,0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=0{goto a
}
*_i32(a,uint32(b)+128)=14
c:c=1
i=Fn24830(m,l0,b,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(b)+128)
if k==0{goto a
}
if i==0{goto c
}
a:return 0
b:return 0
}
func Fn24975(m*base.Module,l0 int32)int32{a:=m.M
var d,e,h,i,j,f,c,k,l,g,n,o,b int32
d=int32(*_u16(a,uint32(l0)+277))
if d&256==0{goto b
}
e=1
if d&2!=0{b=e
goto a
}
h=int32(*_u8(a,uint32(l0+1152)+72))
if h&1!=0{b=e
goto a
}
i=int32(*_u8(a,uint32(l0)+199))
if i&2!=0{goto c
}
j=int32(*_u8(a,uint32(l0)+279))
if j&4!=0{goto d
}
e:n=Fn25144(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
b=n^1
a:return b
b:return 0
c:return 0
d:f=0
c= *_i32(a,uint32(l0+212))
if c==f{goto g
}
k= *_i32(a,uint32(c)+8)
l= *_i32(a,uint32(c)+12)
g=base.B2i32(uint32(l)<=uint32(k))
h:if g==0{b=f
goto a
}
goto e
g:g=1
goto h
f:return 0
}
func Fn25068(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,h,i,b,j,e,d,f,k,l int32
g= *(*int32)(unsafe.Add(a,_consts[129]))
c=m.T0[g].(func(*base.Module,int32)int32)(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=0{goto b
}
c:return 0
a:return 0
b:i= *(*int32)(unsafe.Add(a,_consts[128]))
b=m.T0[i].(func(*base.Module,int32)int32)(m,8)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto d
}
k= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto c
d: *_i32(a,uint32(b))=c
e=0
*_i32(a,uint32(b)+4)=e
if l0==e{goto e
}
d=l0
f:f= *_i32(a,uint32(d)+4)
if f!=0{d=f
goto f
}
*_i32(a,uint32(d)+4)=b
return l0
e:return b
}
func Fn25278(m*base.Module,l0 int32)int32{a:=m.M
var c,ae,d,y,e,f,z,af,ag,ah,A,B,C,D,ai,g int32
var h,E,i,j,F,aj,ak,al,G,H,I,J,am,k,l,K int32
var n,o,L,an,ao,ap,N,O,P,Q,aq,p,q,R,r,s int32
var S,ar,as,at,T,U,V,W,au,t,u,X,v,w,Y,av int32
var aw,ax,Z,aa,ab,ac,ay,x,ad,b int32
c=1
if l0==0{b=c
goto a
}
ae=int32(*_u8(a,uint32(l0)))
if ae==0{b=c
goto a
}
d=9254522
if l0==0{goto g
}
y=int32(*_u8(a,uint32(l0)))
if y!=0{goto h
}
D=d
i:ai=int32(*_u8(a,uint32(D)))
g=base.B2i32(ai==0)
b:if g!=0{b=c
goto a
}
h=9234060
if l0==0{goto j
}
E=int32(*_u8(a,uint32(l0)))
if E!=0{goto k
}
J=h
l:am=int32(*_u8(a,uint32(J)))
k=base.B2i32(am==0)
c:if k!=0{goto m
}
l=9178499
if l0==0{goto n
}
K=int32(*_u8(a,uint32(l0)))
if K!=0{goto o
}
Q=l
p:aq=int32(*_u8(a,uint32(Q)))
p=base.B2i32(aq==0)
d:if p!=0{goto q
}
q=9282999
if l0==0{goto r
}
R=int32(*_u8(a,uint32(l0)))
if R!=0{goto s
}
W=q
t:au=int32(*_u8(a,uint32(W)))
t=base.B2i32(au==0)
e:if t!=0{goto u
}
u=9408672
if l0==0{goto v
}
X=int32(*_u8(a,uint32(l0)))
if X!=0{goto w
}
ac=u
x:ay=int32(*_u8(a,uint32(ac)))
x=base.B2i32(ay==0)
f:if x!=0{goto y
}
ad= -1
z:b=ad
a:return b
g:g=base.B2i32(l0|d==0)
goto b
h:e=l0+1
f=d
z=y
A:af=int32(*_u8(a,uint32(z)+uint32(_consts[127])))
ag=int32(*_u8(a,uint32(f)))
ah=int32(*_u8(a,uint32(ag)+uint32(_consts[127])))
if af!=ah{goto B
}
A=1
B=f+A
C=int32(*_u8(a,uint32(e)))
if C!=0{e=e+A
f=B
z=C
goto A
}
D=B
goto i
B:g=0
goto b
j:k=base.B2i32(l0|h==0)
goto c
k:i=l0+1
j=h
F=E
C:aj=int32(*_u8(a,uint32(F)+uint32(_consts[127])))
ak=int32(*_u8(a,uint32(j)))
al=int32(*_u8(a,uint32(ak)+uint32(_consts[127])))
if aj!=al{goto D
}
G=1
H=j+G
I=int32(*_u8(a,uint32(i)))
if I!=0{i=i+G
j=H
F=I
goto C
}
J=H
goto l
D:k=0
goto c
m:return 2
n:p=base.B2i32(l0|l==0)
goto d
o:n=l0+1
o=l
L=K
E:an=int32(*_u8(a,uint32(L)+uint32(_consts[127])))
ao=int32(*_u8(a,uint32(o)))
ap=int32(*_u8(a,uint32(ao)+uint32(_consts[127])))
if an!=ap{goto F
}
N=1
O=o+N
P=int32(*_u8(a,uint32(n)))
if P!=0{n=n+N
o=O
L=P
goto E
}
Q=O
goto p
F:p=0
goto d
q:return 44
r:t=base.B2i32(l0|q==0)
goto e
s:r=l0+1
s=q
S=R
G:ar=int32(*_u8(a,uint32(S)+uint32(_consts[127])))
as=int32(*_u8(a,uint32(s)))
at=int32(*_u8(a,uint32(as)+uint32(_consts[127])))
if ar!=at{goto H
}
T=1
U=s+T
V=int32(*_u8(a,uint32(r)))
if V!=0{r=r+T
s=U
S=V
goto G
}
W=U
goto t
H:t=0
goto e
u:return 42
v:x=base.B2i32(l0|u==0)
goto f
w:v=l0+1
w=u
Y=X
I:av=int32(*_u8(a,uint32(Y)+uint32(_consts[127])))
aw=int32(*_u8(a,uint32(w)))
ax=int32(*_u8(a,uint32(aw)+uint32(_consts[127])))
if av!=ax{goto J
}
Z=1
aa=w+Z
ab=int32(*_u8(a,uint32(v)))
if ab!=0{v=v+Z
w=aa
Y=ab
goto I
}
ac=aa
goto x
J:x=0
goto f
y:ad=43
goto z
}
func Fn25345(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,i,f,c,j,g,k,h,l,n int32
d= *_i32(a,uint32(l0)+16)
if d!=0{if l1!=0{e=430
}else{e=350
}
b=d+e
i=int32(*_u8(a,uint32(b)))
if l1!=0{f=694
}else{f=598
}
c=l0+f
j=int32(*_u8(a,uint32(c)))
g=i&-3|j&2
*_u8(a,uint32(b))=uint8(g)
k=int32(*_u8(a,uint32(c)))
h=g&-2|k&1
*_u8(a,uint32(b))=uint8(h)
l=int32(*_u8(a,uint32(c)))
n=h&251|l&4
*_u8(a,uint32(b))=uint8(n)
}else{}
return
}
func Fn25383(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var f,g,h,i,j,c,k,b,l,d,n,o,e,p int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
if l4==1{goto b
}
c:p=m.G0
m.G0=p+32
return
a:base.Wasm_trap_unreachable()
for{}
b:i= *_i32(a,uint32(l7))
j= *_i32(a,uint32(i)+16)
c= *_i32(a,uint32(j)+28)
if c!=0{goto d
}
b=9844351
e:l= *(*int32)(unsafe.Add(a,_consts[129]))
d=m.T0[l].(func(*base.Module,int32)int32)(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto f
}
*_i32(a,uint32(l6))=d
if d!=0{goto g
}
e=0
h: *_i32(a,uint32(l6)+4)=e
goto c
d:k= *_i32(a,uint32(c)+4)
b=k
goto e
f:return
g:o=Fn37997(m,b)
a=m.M
e=o
goto h
}
func Fn25410(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,i,d,e,f,j,g int32
h= *_i32(a,uint32(l0))
*_i64(a,uint32(l1))=0
b=0
a:c=b+h
i=int32(*_u8(a,uint32(c)))
d=32
if i|d!=d{goto b
}
if b==0{goto c
}
j= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=j
*_i32(a,uint32(l1)+4)=b
*_i32(a,uint32(l0))=c
g=0
d:return g
b:e=1
f=b+e
if uint32(f)<=uint32(l2){b=f
goto a
}
g=e
goto d
c:return 2
}
func Fn25411(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,b,c,d,e,f,h int32
g= *_i32(a,uint32(l0))
*_i64(a,uint32(l1))=0
b=0
a:c=b+g
d=int32(*_u8(a,uint32(c)))
if int32(1)<<(uint(d)%32)&9217!=0{goto b
}
e=0
c:if e==0{goto d
}
if b==0{goto e
}
h= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=h
*_i32(a,uint32(l1)+4)=b
*_i32(a,uint32(l0))=c
f:return
b:e=base.B2i32(uint32(d)<=13)
goto c
d:f=b+1
if uint32(f)<=uint32(l2){b=f
goto a
}
goto f
e:return
}
func Fn25440(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var e,d,f,g,b,h,n,i,a,j,k,l int32
if l2!=0{goto b
}
c:l=0
d:return l
b:e=l1
d=l2
a:f= *(*int32)(unsafe.Add(c,uint32(l0)+4))
g= *(*int32)(unsafe.Add(c,uint32(f)+8))
b= *(*int32)(unsafe.Add(c,uint32(f)+16))
if g==b{goto e
}
i=g-b
if uint32(i)<uint32(d){goto f
}
a=d
g:if a!=0{goto h
}
j=b
i: *(*int32)(unsafe.Add(c,uint32(f)+16))=j
k=d-a
if k!=0{e=e+a
d=k
goto a
}
goto c
e:h=Fn25441(m,l0)
c=m.M
n=m.ExcPending
if n!=0{goto j
}
if h==0{goto a
}
l=h
goto d
j:return 0
f:a=i
goto g
h:if a!=0{goto k
}
l:j=b+a
goto i
k:base.MemoryCopy(m,b,e,a)
goto l
}
func Fn25521(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,v,g,h,i,w,j,x,k,d,y,z,l,n,o,A int32
var b,B,C,D,p,E,F,q,G,c int32
var r,H,s,f,t,u,I int64
e= -501
r=base.I64_extend_i32_s(l1)
v= *_i32(a,uint32(l0)+24)
if v==0{goto b
}
g= *_i32(a,uint32(l0)+4)
H= *_i64(a,uint32(l0)+16)
s=H^r
f=33
t=(int64(uint64(s)>>(uint(f)%64))^s)* -49064778989728563
u=(int64(uint64(t)>>(uint(f)%64))^t)* -4265267296055464877
h= *_i32(a,uint32(l0)+28)
i=base.I32_wrap_i64(int64(uint64(int64(uint64(u)>>(uint(f)%64))^u)>>(uint(base.I64_extend_i32_u(64-h))%64)))
w= *_i32(a,uint32(g+i<<2))
if w==0{goto b
}
j= -1
x= *_i32(a,uint32(l0))
k=1
d=i
e:I= *_i64(a,uint32(x+d<<3))
if r==I{goto f
}
l=1
n=k+l
o=(d+l)&int32(int64(j<<(uint(h)%32))^int64(j))
A= *_i32(a,uint32(g+o<<2))
if uint32(n)<=uint32(A){k=n
d=o
goto e
}
b:b=0
g:if b==0{c=e
goto a
}
B=int32(*_u8(a,uint32(b)+92))
if B&2!=0{c=e
goto a
}
C= *_i32(a,uint32(b)+48)
if C!=0{goto h
}
p=0
i:if p==0{c=e
goto a
}
Fn25471(m,b,8)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
F=int32(*_u8(a,uint32(b)+92))
if F&12==0{goto j
}
d:c=0
a:return c
f:y= *_i32(a,uint32(l0)+8)
z= *_i32(a,uint32(y+d<<2))
b=z
goto g
h:D=int32(*_u8(a,uint32(b)+92))
p=base.B2i32(D&12!=0)
goto i
c:return 0
j:q=Fn25483(m,l0,b)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if q< -900{c=q
goto a
}
goto d
goto d
}
func Fn25542(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,i,j,c,g,h int32
if l1==0{goto b
}
d=int32(*_u8(a,uint32(l0)))
if d==9{goto a
}
if d==32{goto a
}
e=int32(*_u8(a,uint32(l0+l1-1)))
if e==9{goto a
}
if e==32{goto a
}
b=l0
f=l1
c:i=int32(*_u8(a,uint32(b)))
j=int32(*_u8(a,uint32(i)+uint32(_consts[130])))
if j==0{goto a
}
c=1
g=f-c
if g!=0{b=b+c
f=g
goto c
}
h=c
d:return h
b:return 1
a:h=0
goto d
}
func Fn25545(m*base.Module,l0 int32){a:=m.M
var d,f,b,g,h,i,c,j,k,l,n,o,e,p,q,r int32
d= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+12)
if f!=0{goto b
}
c:q= *_i32(a,uint32(l0))
Fn25566(m,d,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
b:b=0
d:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(g+h&(b+i)<<2))
j= *_i32(a,uint32(c)+4)
Fn25577(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(c))
Fn25577(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn25566(m,d,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
e=b+1
p= *_i32(a,uint32(l0)+12)
if uint32(e)<uint32(p){b=e
goto d
}
goto c
a:return
}
func Fn25638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,c,f,g,h,i,j,k,d int32
e=m.G0
b=e-16
m.G0=b
*_i32(a,uint32(b)+12)=0
if l3!=0{goto b
}
j=Fn25630(m,b+12,l0,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=j
c:m.G0=b+16
return d
b:c= *_i32(a,uint32(l3))
if c!=0{goto d
}
e:g=Fn25630(m,b+12,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l3))=i
d=g
goto c
d:Fn18570(m,c)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l3))=0
goto e
}
a:return 0
}
func Fn25664(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var t,p,j,q,k,u,N,b,v,w,x,f,g,O,P,Q int32
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,y,z,A int32
var l,B,r,d,au,c,C,D,E,h,i,av,aw,ax,ay,az int32
var aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP int32
var aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,F,G,H,I,J int32
var K,e,L,s int32
var n,o int64
t=1
p= *_i32(a,uint32(l4))
if p==0{s=t
goto c
}
j=p+12
q= *_i32(a,uint32(p))
if q!=0{goto d
}
au=m.G0
c=au-80
m.G0=c
*_i64(a,uint32(c)+64)=1
o=0
*_i64(a,uint32(c)+16)=o
*_i64(a,uint32(c)+24)=o
*_i64(a,uint32(c)+32)=o
*_i64(a,uint32(c)+40)=o
C=c+72
*_i32(a,uint32(c)+12)=C
Fn25719(m,c+12,base.I64_extend_i32_u(l1))
a=m.M
Fn25659(m,j,C,0)
a=m.M
D=c+16
Fn25660(m,j,D,D,32)
a=m.M
E=l3+4
Fn25741(m,c+48,l2,E,c+16)
a=m.M
h= -12
i=E+l2
av=int32(*_u8(a,uint32(i)))
aw=int32(*_u8(a,uint32(c)+48))
if av!=aw{e=h
goto b
}
ax=int32(*_u8(a,uint32(i)+1))
ay=int32(*_u8(a,uint32(c)+49))
if ax!=ay{e=h
goto b
}
az=int32(*_u8(a,uint32(i)+2))
aA=int32(*_u8(a,uint32(c)+50))
if az!=aA{e=h
goto b
}
aB=int32(*_u8(a,uint32(i)+3))
aC=int32(*_u8(a,uint32(c)+51))
if aB!=aC{e=h
goto b
}
aD=int32(*_u8(a,uint32(i)+4))
aE=int32(*_u8(a,uint32(c)+52))
if aD!=aE{e=h
goto b
}
aF=int32(*_u8(a,uint32(i)+5))
aG=int32(*_u8(a,uint32(c)+53))
if aF!=aG{e=h
goto b
}
aH=int32(*_u8(a,uint32(i)+6))
aI=int32(*_u8(a,uint32(c)+54))
if aH!=aI{e=h
goto b
}
aJ=int32(*_u8(a,uint32(i)+7))
aK=int32(*_u8(a,uint32(c)+55))
if aJ!=aK{e=h
goto b
}
aL=int32(*_u8(a,uint32(i)+8))
aM=int32(*_u8(a,uint32(c)+56))
if aL!=aM{e=h
goto b
}
aN=int32(*_u8(a,uint32(i)+9))
aO=int32(*_u8(a,uint32(c)+57))
if aN!=aO{e=h
goto b
}
aP=int32(*_u8(a,uint32(i)+10))
aQ=int32(*_u8(a,uint32(c)+58))
if aP!=aQ{e=h
goto b
}
aR=int32(*_u8(a,uint32(i)+11))
aS=int32(*_u8(a,uint32(c)+59))
if aR!=aS{e=h
goto b
}
aT=int32(*_u8(a,uint32(i)+12))
aU=int32(*_u8(a,uint32(c)+60))
if aT!=aU{e=h
goto b
}
aV=int32(*_u8(a,uint32(i)+13))
aW=int32(*_u8(a,uint32(c)+61))
if aV!=aW{e=h
goto b
}
aX=int32(*_u8(a,uint32(i)+14))
aY=int32(*_u8(a,uint32(c)+62))
if aX!=aY{e=h
goto b
}
aZ=int32(*_u8(a,uint32(i)+15))
a0=int32(*_u8(a,uint32(c)+63))
if aZ!=a0{e=h
goto b
}
F= -64
G=j-F
H=c+72
I=0
Fn25659(m,G,H,I)
a=m.M
J=4
Fn25660(m,G,l2,l2,J)
a=m.M
Fn25659(m,j,H,c-F)
a=m.M
K=l2+J
Fn25660(m,j,K,K,l3)
a=m.M
e=I
b:m.G0=c+80
if e!=0{s=t
goto c
}
L=l3-4
if L!=0{goto e
}
f:s=0
c:return s
d:k=l3-4
u=0
N=m.G0
b=N-80
m.G0=b
*_i64(a,uint32(b)+64)=1
n=0
*_i64(a,uint32(b)+16)=n
*_i64(a,uint32(b)+24)=n
*_i64(a,uint32(b)+32)=n
*_i64(a,uint32(b)+40)=n
v=b+72
*_i32(a,uint32(b)+12)=v
Fn25719(m,b+12,base.I64_extend_i32_u(l1))
a=m.M
Fn25659(m,j,v,u)
a=m.M
w=b+16
Fn25660(m,j,w,w,32)
a=m.M
if q==u{goto g
}
h:y= -64
z=j-y
A=b+72
l=0
Fn25659(m,z,A,l)
a=m.M
B=4
Fn25660(m,z,l2,l2,B)
a=m.M
Fn25659(m,j,A,b-y)
a=m.M
r=l2+B
Fn25660(m,j,r,r,k)
a=m.M
if q==l{d=l
goto a
}
Fn25741(m,r+k,l2,k+4,b+16)
a=m.M
d=l
a:m.G0=b+80
return base.B2i32(d!=0)
g:x=k+4
Fn25741(m,b+48,l2,x,b+16)
a=m.M
f= -12
g=x+l2
O=int32(*_u8(a,uint32(g)))
P=int32(*_u8(a,uint32(b)+48))
if O!=P{d=f
goto a
}
Q=int32(*_u8(a,uint32(g)+1))
R=int32(*_u8(a,uint32(b)+49))
if Q!=R{d=f
goto a
}
S=int32(*_u8(a,uint32(g)+2))
T=int32(*_u8(a,uint32(b)+50))
if S!=T{d=f
goto a
}
U=int32(*_u8(a,uint32(g)+3))
V=int32(*_u8(a,uint32(b)+51))
if U!=V{d=f
goto a
}
W=int32(*_u8(a,uint32(g)+4))
X=int32(*_u8(a,uint32(b)+52))
if W!=X{d=f
goto a
}
Y=int32(*_u8(a,uint32(g)+5))
Z=int32(*_u8(a,uint32(b)+53))
if Y!=Z{d=f
goto a
}
aa=int32(*_u8(a,uint32(g)+6))
ab=int32(*_u8(a,uint32(b)+54))
if aa!=ab{d=f
goto a
}
ac=int32(*_u8(a,uint32(g)+7))
ad=int32(*_u8(a,uint32(b)+55))
if ac!=ad{d=f
goto a
}
ae=int32(*_u8(a,uint32(g)+8))
af=int32(*_u8(a,uint32(b)+56))
if ae!=af{d=f
goto a
}
ag=int32(*_u8(a,uint32(g)+9))
ah=int32(*_u8(a,uint32(b)+57))
if ag!=ah{d=f
goto a
}
ai=int32(*_u8(a,uint32(g)+10))
aj=int32(*_u8(a,uint32(b)+58))
if ai!=aj{d=f
goto a
}
ak=int32(*_u8(a,uint32(g)+11))
al=int32(*_u8(a,uint32(b)+59))
if ak!=al{d=f
goto a
}
am=int32(*_u8(a,uint32(g)+12))
an=int32(*_u8(a,uint32(b)+60))
if am!=an{d=f
goto a
}
ao=int32(*_u8(a,uint32(g)+13))
ap=int32(*_u8(a,uint32(b)+61))
if ao!=ap{d=f
goto a
}
aq=int32(*_u8(a,uint32(g)+14))
ar=int32(*_u8(a,uint32(b)+62))
if aq!=ar{d=f
goto a
}
as=int32(*_u8(a,uint32(g)+15))
at=int32(*_u8(a,uint32(b)+63))
if as!=at{d=f
goto a
}
goto h
e:base.MemoryCopy(m,l2,l2+4,L)
goto f
}
func Fn25719(m*base.Module,l0 int32,l1 int64){a:=m.M
var i,j int32
var b,c,d,e,f,g,h int64
i= *_i32(a,uint32(l0))
b=56
c=65280
d=40
e=16711680
f=24
g=4278190080
h=8
*_i64(a,uint32(i))=l1<<(uint(b)%64)|l1&c<<(uint(d)%64)|(l1&e<<(uint(f)%64)|l1&g<<(uint(h)%64))|(int64(uint64(l1)>>(uint(h)%64))&g|int64(uint64(l1)>>(uint(f)%64))&e|(int64(uint64(l1)>>(uint(d)%64))&c|int64(uint64(l1)>>(uint(b)%64))))
j= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=j+8
return
}
func Fn25728(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,i,b,g,c,h,d int32
e= -1
f= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+4)
g=f+i-b
if uint32(g)<4{d=e
}else{if uint32(f)<uint32(g){d=e
}else{c= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+4)=b+4
h=8
*_i32(a,uint32(l1))=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(h)%32))^base.I32_rotr(c,h)
d=0
}
}
return d
}
func Fn25747(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,d,e,f,b,j,g,k,h int32
c=0
i= *_i32(a,uint32(l0)+372)
if i==c{goto a
}
if l1!=0{goto b
}
g=c
c:if l2!=0{goto d
}
e:k= *_i32(a,uint32(l0)+372)
h=k
f:return h
a:if l1!=0{goto g
}
h:d=0
if l2==d{h=d
goto f
}
e=0
*_i32(a,uint32(l2))=e
return e
g: *_i32(a,uint32(l1))=9844351
goto h
b:f= *_i32(a,uint32(l0)+368)
if f!=0{goto i
}
b=9844351
j:j=Fn37997(m,b)
a=m.M
*_i32(a,uint32(l1))=b
g=j
goto c
i:b=f
goto j
d: *_i32(a,uint32(l2))=g
goto e
}
func Fn25924(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,a,e,c int32
d=0
if 16<uint32(l2){c=d
}else{if 4<uint32(l3){c=d
}else{a=Fn38022(m,164)
b=m.M
if a==0{c=d
}else{base.MemoryFill(m,a+20,int32(0),int32(144))
e=2
*(*uint16)(unsafe.Add(b,uint32(a)+80))=uint16(e)
*(*int32)(unsafe.Add(b,uint32(a)+76))=131074
*(*int32)(unsafe.Add(b,uint32(a)+16))=1
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3
*(*int32)(unsafe.Add(b,uint32(a)+8))=l2
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=l0
c=a
}
}
}
return c
}
func Fn26000(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,g,c,h,i,j,d int32
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+4)
c= *_i32(a,uint32(l0)+4)
if uint32(g-c)<uint32(l1){goto a
}
*_i32(a,uint32(l0)+4)=l1+c
d=1
b:m.G0=b+16
return d
a:h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=i
Fn25952(m,h,9334695,b)
a=m.M
j=m.ExcPending
if j==0{d=0
goto b
}
return 0
}
func Fn26032(m*base.Module,l0 int32){d:=m.M
var e,h,i,a,j,b,f,k,g,l,c,n,o int64
e=int64(*(*int32)(unsafe.Add(d,uint32(l0))))
h=e>>63
i=e^h-h
a=int64(*(*int32)(unsafe.Add(d,uint32(l0)+4)))
if a!=0{j=a>>63
f=a^j-j
g=i
b=f
k=g
for{l=base.I64_rem_u_s(k,b)
if l!=0{f=l
g=b
b=f
k=g
continue
}
break
break
}
c=b
}else{c=i
}
if 2<=uint64(c){n=base.I64_div_s(a,c)
*(*uint32)(unsafe.Add(d,uint32(l0)+4))=uint32(n)
o=base.I64_div_s(e,c)
*(*uint32)(unsafe.Add(d,uint32(l0)))=uint32(o)
}else{}
return
}
func Fn26053(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,n,b,i,j,o,c,p,k,e,f,q,l,r,g int32
var h,s int64
d=0
n=m.G0
b=n-48
m.G0=b
*_i32(a,uint32(b)+44)=l1
*_i32(a,uint32(b)+9)=d
i=1
*_u8(a,uint32(b)+8)=uint8(i)
*_i64(a,uint32(b))=1
*_i32(a,uint32(b)+12)=d
h=0
*_i64(a,uint32(b)+28)=h
*_i32(a,uint32(b)+24)=l2
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=l3
j=3
o=m.G0
c=o-16
m.G0=c
*_i64(a,uint32(c)+8)=h
*_i64(a,uint32(c))=h
p=Fn26028(m,c,12,j)
a=m.M
if p==d{goto b
}
k=j
e=b
c:f=Fn26029(m,c)
a=m.M
if f==0{goto d
}
q= *_i32(a,uint32(e)+8)
*_i32(a,uint32(f)+8)=q
s= *_i64(a,uint32(e))
*_i64(a,uint32(f))=s
l=k-1
if l!=0{k=l
e=e+12
goto c
}
r=Fn25994(m,l0,c,i,b+44,l4)
a=m.M
Fn26031(m,c)
a=m.M
g=r
a:m.G0=c+16
m.G0=b+48
return g
b:g=26
goto a
d:g=29
goto a
}
func Fn26213(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var f,c,g,b,h,i,d,e,j int32
f= *_i32(a,uint32(l0)+uint32(_consts[131]))
if f!=l4{c= *_i32(a,uint32(l2))
if c!=0{g= *_i32(a,uint32(c-4))
Fn38023(m,g)
a=m.M
}else{}
*_i32(a,uint32(l2))=0
}else{}
b=0
for{if b!=12{h= *_i32(a,uint32(b+l3))
i= *_i32(a,uint32(b+(l0+14172)))
if h!=i{d=b+l1
e= *_i32(a,uint32(d))
if e!=0{j= *_i32(a,uint32(e-4))
Fn38023(m,j)
a=m.M
}else{}
*_i32(a,uint32(d))=0
}else{}
b=b+4
continue
}
break
break
}
return
}
func Fn26353(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){f:=m.M
var e,b,c,d,a,g,h int32
e=1
b=l0
c=0
d=l2
for{if c!=l4{a=0
for{if a==l3<<(uint(e)%32){break
}
g=int32(*(*uint16)(unsafe.Add(f,uint32(b+a))))
h=g<<3
*(*uint16)(unsafe.Add(f,uint32(d+a)))=uint16(h)
a=a+2
continue
break
}
b=b+l1<<(uint(e)%32)
c=c+1
d=d- -64
continue
}
break
break
}
return
}
func Fn26599(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){c:=m.M
var d,e,b,a,f,g,h,j,k,l,n,o,p,q,i,r int32
var s,t,u,v int32
d=int32(*(*uint8)(unsafe.Add(c,uint32(l4-1))))
e=l0
b=0
for{if l3!=b{a=0
for{if l2!=a{f=int32(*(*uint8)(unsafe.Add(c,uint32(l5+b))))
g=int32(*(*uint8)(unsafe.Add(c,uint32(l4+a))))
h=f+g-d
j=h-g
k=31
l=j>>(uint(k)%32)
n=j^l-l
o=h-d
p=o>>(uint(k)%32)
q=o^p-p
if uint32(q)<uint32(n){i=d
}else{i=g
}
r=h-f
s=r>>31
t=r^s-s
if uint32(q)<uint32(t){u=i
}else{u=f
}
if uint32(n)<uint32(t){v=i
}else{v=u
}
*(*uint8)(unsafe.Add(c,uint32(e+a)))=uint8(v)
a=a+1
continue
}
break
break
}
e=e+l1
b=b+1
continue
}
break
break
}
return
}
func Fn26847(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var a,c,b,d,e,f,g,h,i,j int32
a=int32(65536)<<(uint(l6-8)%32)>>16
c=l5-l3
b=31
d=c>>(uint(b)%32)
e=l0-l2
f=e>>(uint(b)%32)
g=l1-l2
h=g>>(uint(b)%32)
i=l4-l3
j=i>>(uint(b)%32)
return 0-base.B2i32(c^d-d<=a)&(base.B2i32(e^f-f<=a)&(base.B2i32(g^h-h<=a)&base.B2i32(i^j-j<=a)))
}
func Fn26889(m*base.Module,l0 int32,l1 int32,l2 int32){j:=m.M
var a,f,g,h,b,c,d,e,i int32
a=0
if a<l1{f=l1
}else{f=a
}
g=0
if g<l2{h=l2
}else{h=g
}
b=l0
c=a
for{if c==f{break
}
d=h
e=b
for{if d!=0{i=16384
*(*uint16)(unsafe.Add(j,uint32(e)))=uint16(i)
d=d-1
e=e+2
continue
}
break
break
}
b=b+288
c=c+1
continue
break
}
return
}
func Fn26983(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32){a:=m.M
var e,j,b,c,f,k,g,l,n,h,o,p,q,d,r,s int32
var i,t int32
e=0
j=m.G0
b=j-16
m.G0=b
*_i32(a,uint32(b)+12)=l5
*_i32(a,uint32(b)+8)= -1
c=l1+4024
f=b+8
k= *_i32(a,uint32(f))
g=k+l2
l= *_i32(a,uint32(c))
if g<l{d=e
}else{n= *_i32(a,uint32(f)+4)
h=n+l3
o= *_i32(a,uint32(c)+8)
if h<o{d=e
}else{p= *_i32(a,uint32(c)+4)
if p<=g{d=e
}else{q= *_i32(a,uint32(c)+12)
d=base.B2i32(h<q)
}
}
}
if d!=0{r= *_i32(a,uint32(l1)+4048)
s= *_i32(a,uint32(l1)+8)
i=2
t= *_i32(a,uint32(r-s<<(uint(i)%32)+l5<<(uint(i)%32)))
Fn27004(m,t,l4,l11,l8,l9,l6,l7,l10,l0+15016,4)
a=m.M
}else{}
m.G0=b+16
return
}
func Fn26999(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,c,h,d,i,e,f,j,k,g,l,n,o int32
b=5
c=int32(*_u8(a,uint32(l0)))
h=int32(*_u8(a,uint32(c)+uint32(_consts[132])))
d=2
i=base.I32_div_s(base.I32_extend16_s(l4*h),d)
e=3
f=8
*_i32(a,uint32(l1)+4)=l3<<(uint(b)%32)+base.I32_extend16_s(i)<<(uint(e)%32)-f
j=int32(*_u8(a,uint32(c)+uint32(_consts[133])))
k=base.I32_div_s(base.I32_extend16_s(l6*j),d)
g=l5<<(uint(b)%32)+base.I32_extend16_s(k)<<(uint(e)%32)-f
*_i32(a,uint32(l1))=g
l=int32(*_i16(a,uint32(l0)+10))
*_i32(a,uint32(l2))=g+l
n= *_i32(a,uint32(l1)+4)
o=int32(*_i16(a,uint32(l0)+8))
*_i32(a,uint32(l2)+4)=n+o
return
}
func Fn27079(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i,j,k,l int32
_=j
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0==0{goto a
}
f= *_i32(a,uint32(l0))
b=f-1
*_i32(a,uint32(l0))=b
if b!=0{goto a
}
g= *_i32(a,uint32(l0)+1216)
if g==0{goto a
}
h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(l1)+8)
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,h,l0+1216)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
*_i32(a,uint32(l0)+1224)=0
*_i64(a,uint32(l0)+1216)=0
a:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn27193(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,d,b,e,f,c,g,h,i int32
j=0
*_u8(a,uint32(l0)+32)=uint8(j)
d=7
b=2
e=(l2+d)>>(uint(b)%32)
f= -2
*_i32(a,uint32(l0)+12)=e&f
c=(l1+d)>>(uint(b)%32)
*_i32(a,uint32(l0)+16)=c&f
g=(c+30)& -32
*_i32(a,uint32(l0)+44)=g
h=(c+b)>>(uint(b)%32)
*_i32(a,uint32(l0)+4)=h
i=(e+b)>>(uint(b)%32)
*_i32(a,uint32(l0))=i
*_i32(a,uint32(l0)+28)=g
*_i32(a,uint32(l0)+8)=h*i
return
}
func Fn27265(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,f,d,g,h,i,c int32
e=m.G0
a=e-592
m.G0=a
f= *(*int32)(unsafe.Add(b,uint32(l0)+1120))
if f!=0{goto b
}
base.MemoryCopy(m,a+4,l0+1076,int32(588))
d= *(*int32)(unsafe.Add(b,uint32(l1)))
g= *(*int32)(unsafe.Add(b,uint32(a)+40))
if d==g{c=0
goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+40))=d
h=Fn27249(m,l0,a+4)
b=m.M
i=m.ExcPending
if i!=0{goto c
}
c=h
a:m.G0=a+592
return c
b: *(*int32)(unsafe.Add(b,uint32(l0)))=9478298
c=8
goto a
c:return 0
}
func Fn27266(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,f,d,g,h,i,c int32
e=m.G0
a=e-592
m.G0=a
f= *(*int32)(unsafe.Add(b,uint32(l0)+1120))
if f!=0{goto b
}
base.MemoryCopy(m,a+4,l0+1076,int32(588))
d= *(*int32)(unsafe.Add(b,uint32(l1)))
g= *(*int32)(unsafe.Add(b,uint32(a)+44))
if d==g{c=0
goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+44))=d
h=Fn27249(m,l0,a+4)
b=m.M
i=m.ExcPending
if i!=0{goto c
}
c=h
a:m.G0=a+592
return c
b: *(*int32)(unsafe.Add(b,uint32(l0)))=9478236
c=8
goto a
c:return 0
}
func Fn27467(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,a,c,d int32
if l0<13{a=10
}else{if uint32(l0)<25{a=9
}else{if uint32(l0)<33{a=8
}else{if uint32(l0)<37{a=7
}else{if uint32(l0)<45{a=6
}else{if uint32(l0)<49{a=5
}else{if uint32(l0)<57{a=4
}else{if uint32(l0)<89{b=3
}else{b=2
}
a=b
}
}
}
}
}
}
}
if a<l2{c=a
}else{c=l2
}
if a<l1{d=l1
}else{d=c
}
return d
}
func Fn27586(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,k,g,b,l,c,d,f,n,o,p,q,r,e int32
var s,t,u int32
h=m.G0
i=m.G4
if h-i<65536{goto e
}
j=m.G0
m.G0=j-32
if l0==0{goto b
}
k=0
*_u8(a,uint32(l0)+1)=uint8(k)
if uint32(l1)<3{goto b
}
g=255
switch l1{case 0:b=l1
goto a
case 1,2,4,5,7,8:c=g
goto d
case 3:goto f
case 6:goto g
case 9:goto h
default:}
switch l1-12{case 0:goto i
default:c=g
case 3:goto j
}
d:d=0
k:if d==16{goto b
}
f= *_i32(a,uint32(l0+4+d))
n=m.G0
o=m.G4
if n-o<65536{goto l
}
p=m.G0
m.G0=p-32
if f==0{goto c
}
q=0
*_u8(a,uint32(f)+1)=uint8(q)
if uint32(c)<3{goto c
}
r=Fn27582(m,c)
a=m.M
e=0
m:if e==16{goto c
}
s= *_i32(a,uint32(f+4+e))
Fn27586(m,s,r)
a=m.M
e=e+4
goto m
e:base.Wasm_trap_unreachable()
for{}
n:u=m.G0
m.G0=u+32
return
b:goto n
a:l=int32(*_u8(a,uint32(b)+uint32(_consts[134])))
c=l
goto d
j:b=5
goto a
i:b=4
goto a
h:b=3
goto a
g:b=2
goto a
f:b=1
goto a
o:d=d+4
goto k
l:base.Wasm_trap_unreachable()
for{}
p:t=m.G0
m.G0=t+32
goto o
c:goto p
}
func Fn27621(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,k,Q,A,l,n,o,B,C,d,p,e,D,E,R,S int32
var q,r,T,f,F,G,b,s,t,g,u,H,I,J,v,w int32
var U,h,K,L,c,x,y,i,z,N,O,P int32
j=int32(*_u16(a,uint32(l0)))
k=int32(*_u16(a,uint32(l1)))
Q=base.B2i32(j==k)
if j==k{A=0
}else{A=2
}
l=int32(*_u16(a,uint32(l0)+2))
n=int32(*_u16(a,uint32(l1)+2))
o=l2+8
B=int32(*_u16(a,uint32(o)))
C=int32(uint32(B)>>4)+5
d=l2
p=0
for{e=int32(*_u16(a,uint32(d)))
if p<A|base.B2i32(l!=n){D=e+(32768-e)>>(uint(C)%32)
}else{D=e-int32(uint32(e)>>(uint(C)%32))
}
*_u16(a,uint32(d))=uint16(D)
E=p+1
if 3!=E{d=d+2
p=E
continue
}
break
break
}
R=int32(*_u16(a,uint32(o)))
S=R+base.B2i32(uint32(B)<32)
*_u16(a,uint32(o))=uint16(S)
if Q==0{q=base.I32_extend16_s(j-k)
r=l2+10
T=m.G0
f=T-16
m.G0=f
F=31
G=q>>(uint(F)%32)
b=Fn27623(m,G^-1+(q^G),f+12)
a=m.M
s= *_i32(a,uint32(f)+12)
Fn27578(m,l2+64,int32(uint32(q)>>(uint(F)%32)),2)
a=m.M
Fn27578(m,r,b,11)
a=m.M
t=s>>3
if b!=0{g=0
u=l2+88
for{if g==b{break
}
H=1
Fn27578(m,u,int32(uint32(t)>>(uint(g)%32))&H,2)
a=m.M
g=g+H
u=u+6
continue
break
}
}else{Fn27578(m,l2+82,base.I32_extend8_s(t),2)
a=m.M
}
if l3<0{}else{if b!=0{I=l2+54
}else{I=r+t*10+24
}
Fn27578(m,I,int32(uint32(s)>>1)&3,4)
a=m.M
if l3==0{}else{if b!=0{J=66
}else{J=60
}
Fn27578(m,r+J,s&1,2)
a=m.M
}
}
m.G0=f+16
}else{}
if l!=n{v=base.I32_extend16_s(l-n)
w=l2+148
U=m.G0
h=U-16
m.G0=h
K=31
L=v>>(uint(K)%32)
c=Fn27623(m,L^-1+(v^L),h+12)
a=m.M
x= *_i32(a,uint32(h)+12)
Fn27578(m,l2+202,int32(uint32(v)>>(uint(K)%32)),2)
a=m.M
Fn27578(m,w,c,11)
a=m.M
y=x>>3
if c!=0{i=0
z=l2+226
for{if i==c{break
}
N=1
Fn27578(m,z,int32(uint32(y)>>(uint(i)%32))&N,2)
a=m.M
i=i+N
z=z+6
continue
break
}
}else{Fn27578(m,l2+220,base.I32_extend8_s(y),2)
a=m.M
}
if l3<0{}else{if c!=0{O=l2+192
}else{O=w+y*10+24
}
Fn27578(m,O,int32(uint32(x)>>1)&3,4)
a=m.M
if l3==0{}else{if c!=0{P=66
}else{P=60
}
Fn27578(m,w+P,x&1,2)
a=m.M
}
}
m.G0=h+16
}else{}
return
}
func Fn27651(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,l,n,o,h,i,d,e,y,z,A,p,B,C,q int32
var r,s,t,j,k,c,f,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-6272
m.G0=b
l=l2<<1
n=128
o=l0
h=b+2048
i=0
for{if base.B2i32(i==33)==0{d=o
e=0
for{if base.B2i32(e==n)==0{y=int32(*_u8(a,uint32(l)+uint32(_consts[135])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(l)+uint32(_consts[136])))
p=d+1
B=int32(*_u8(a,uint32(p)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(h+e))=uint16(C)
d=p
e=e+2
continue
}
break
break
}
o=d+(l1-64)
h=h+n
i=i+1
continue
}
break
break
}
q=64
r=l3<<1
s=0
t=b+2048
j=b
k=s
for{if base.B2i32(32==k)==0{c=t
f=0
for{if base.B2i32(f==q)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(c+128)))
G=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(j+f))=uint8(H)
c=c+2
f=f+1
continue
}
break
break
}
t=c+s
j=j+q
k=k+1
continue
}
break
break
}
u=64
I=m.G0
v=16
g=I-v
m.G0=g
Fn27634(m,b,u,l4,l5,u,32,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+6272
return J-base.I32_wrap_i64(int64(uint64(w*w)>>11))
}
func Fn27702(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,n,o,p,h,i,d,e,y,z,A,q,B,C,r int32
var s,t,u,j,k,c,f,D,E,F,G,H,v,I,l,g int32
var J int32
var w int64
x=m.G0
b=x-3200
m.G0=b
n=l2<<1
o=128
p=l0
h=b+1024
i=0
for{if base.B2i32(i==17)==0{d=p
e=0
for{if base.B2i32(e==o)==0{y=int32(*_u8(a,uint32(n)+uint32(_consts[135])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(n)+uint32(_consts[136])))
q=d+1
B=int32(*_u8(a,uint32(q)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(h+e))=uint16(C)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-64)
h=h+o
i=i+1
continue
}
break
break
}
r=64
s=l3<<1
t=0
u=b+1024
j=b
k=t
for{if base.B2i32(16==k)==0{c=u
f=0
for{if base.B2i32(f==r)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(c+128)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(j+f))=uint8(H)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
j=j+r
k=k+1
continue
}
break
break
}
v=64
I=m.G0
l=16
g=I-l
m.G0=g
Fn27634(m,b,v,l4,l5,v,l,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+l
m.G0=b+3200
return J-base.I32_wrap_i64(int64(uint64(w*w)>>10))
}
func Fn27764(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,l int32
var s,t,f,n,o,d,p,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-8256
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 65!=j{c=0
k=32
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
l=64
s=l3<<1
t=0
f=b+4096
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=32
for{if p!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+l))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(n+d))=uint16(H)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+l
o=o+1
continue
}
break
break
}
u=32
I=m.G0
v=16
g=I-v
m.G0=g
Fn27713(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+8256
return J-base.I32_wrap_i64(int64(uint64(w*w)>>11))
}
func Fn27765(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-8256
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 65!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
l=64
s=l3<<1
t=0
f=b+4096
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=32
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+l))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+l
o=o+1
continue
}
break
break
}
u=32
K=m.G0
v=16
g=K-v
m.G0=g
Fn27715(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>11)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+8256
return w
}
func Fn27766(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-8256
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 65!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
l=64
s=l3<<1
t=0
f=b+4096
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=32
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+l))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+l
o=o+1
continue
}
break
break
}
u=32
K=m.G0
v=16
g=K-v
m.G0=g
Fn27717(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>11)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+8256
return w
}
func Fn27773(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,h,q,r,e,i,j,c,k,z,A,B,C,D,s int32
var t,u,v,f,l,n,d,o,E,F,G,H,I,p,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-4160
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 33!=j{c=0
k=32
for{if k!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(i+c))=uint16(D)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=32
t=l3<<1
u=0
v=64
f=b+2048
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+v))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(l+d))=uint16(I)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=32
J=m.G0
w=16
g=J-w
m.G0=g
Fn27713(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+4160
return K-base.I32_wrap_i64(int64(uint64(x*x)>>10))
}
func Fn27774(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-4160
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 33!=j{c=0
k=32
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
E=int32(*_u16(a,uint32(c+(e+2))))
F=int32(uint32(B*C+D*E- -64)>>7)
*_u16(a,uint32(i+c))=uint16(F)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=32
t=l3<<1
u=0
v=64
f=b+2048
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
J=int32(*_u16(a,uint32(d+(f+v))))
K=int32(uint32(G*H+I*J- -64)>>7)
*_u16(a,uint32(l+d))=uint16(K)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=32
L=m.G0
w=16
g=L-w
m.G0=g
Fn27715(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>10)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+4160
return x
}
func Fn27775(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-4160
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 33!=j{c=0
k=32
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
E=int32(*_u16(a,uint32(c+(e+2))))
F=int32(uint32(B*C+D*E- -64)>>7)
*_u16(a,uint32(i+c))=uint16(F)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=32
t=l3<<1
u=0
v=64
f=b+2048
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
J=int32(*_u16(a,uint32(d+(f+v))))
K=int32(uint32(G*H+I*J- -64)>>7)
*_u16(a,uint32(l+d))=uint16(K)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=32
L=m.G0
w=16
g=L-w
m.G0=g
Fn27717(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>10)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+4160
return x
}
func Fn27782(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,s int32
var t,u,f,l,n,d,o,D,E,F,G,H,v,I,p,g int32
var J int32
var w int64
x=m.G0
b=x-2112
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+1024
j=0
for{if 17!=j{c=0
k=32
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=64
f=b+1024
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=32
for{if o!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+u))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(l+d))=uint16(H)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=32
I=m.G0
p=16
g=I-p
m.G0=g
Fn27713(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+p
m.G0=b+2112
return J-base.I32_wrap_i64(int64(uint64(w*w)>>9))
}
func Fn27783(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-2112
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+1024
j=0
for{if 17!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=64
f=b+1024
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=32
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=32
K=m.G0
p=16
g=K-p
m.G0=g
Fn27715(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>9)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+2112
return w
}
func Fn27784(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-2112
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+1024
j=0
for{if 17!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=64
f=b+1024
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=32
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=32
K=m.G0
p=16
g=K-p
m.G0=g
Fn27717(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>9)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+2112
return w
}
func Fn27791(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,i,r,s,e,j,k,c,l,x,y,z,A,B,n int32
var t,u,f,o,p,d,q,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-2080
m.G0=b
i=1
r=l2<<(uint(i)%32)
s=32
e=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 33!=k{c=0
l=16
for{if l!=0{x=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
y=int32(*_u16(a,uint32(e+c)))
z=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
A=int32(*_u16(a,uint32(c+(e+2))))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(j+c))=uint16(B)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-s)+c
j=j+s
k=k+1
continue
}
break
break
}
n=32
t=l3<<1
u=0
f=b+1024
o=b
p=u
for{if base.B2i32(n==p)==0{d=0
q=16
for{if q!=0{C=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
D=int32(*_u16(a,uint32(f+d)))
E=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
F=int32(*_u16(a,uint32(d+(f+n))))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u16(a,uint32(o+d))=uint16(G)
d=d+2
q=q-1
continue
}
break
break
}
f=f+u+d
o=o+n
p=p+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn27713(m,int32(uint32(b)>>1),g,l4,l5,g,32,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+2080
return I-base.I32_wrap_i64(int64(uint64(v*v)>>9))
}
func Fn27792(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,r,s,e,j,k,c,l,z,A,B,C,D,n int32
var t,u,f,o,p,d,q,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-2080
m.G0=b
i=1
r=l2<<(uint(i)%32)
s=32
e=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 33!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-s)+c
j=j+s
k=k+1
continue
}
break
break
}
n=32
t=l3<<1
u=0
f=b+1024
o=b
p=u
for{if base.B2i32(n==p)==0{d=0
q=16
for{if q!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+n))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(o+d))=uint16(I)
d=d+2
q=q-1
continue
}
break
break
}
f=f+u+d
o=o+n
p=p+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn27715(m,int32(uint32(b)>>1),g,l4,l5,g,32,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>9)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+2080
return v
}
func Fn27793(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,r,s,e,j,k,c,l,z,A,B,C,D,n int32
var t,u,f,o,p,d,q,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-2080
m.G0=b
i=1
r=l2<<(uint(i)%32)
s=32
e=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 33!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-s)+c
j=j+s
k=k+1
continue
}
break
break
}
n=32
t=l3<<1
u=0
f=b+1024
o=b
p=u
for{if base.B2i32(n==p)==0{d=0
q=16
for{if q!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+n))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(o+d))=uint16(I)
d=d+2
q=q-1
continue
}
break
break
}
f=f+u+d
o=o+n
p=p+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn27717(m,int32(uint32(b)>>1),g,l4,l5,g,32,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>9)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+2080
return v
}
func Fn27800(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,i,q,r,f,j,k,c,l,y,z,A,B,C,s int32
var t,u,v,g,n,o,d,p,D,E,F,G,H,e,I,h int32
var J int32
var w int64
x=m.G0
b=x-1056
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
f=l0<<(uint(i)%32)
j=b+512
k=0
for{if 17!=k{c=0
l=16
for{if l!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(f+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(f+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(j+c))=uint16(C)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=16
t=l3<<1
u=0
v=32
g=b+512
n=b
o=u
for{if base.B2i32(s==o)==0{d=0
p=s
for{if p!=0{D=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(g+d)))
F=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(g+v))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(n+d))=uint16(H)
d=d+2
p=p-1
continue
}
break
break
}
g=g+u+d
n=n+v
o=o+1
continue
}
break
break
}
e=16
I=m.G0
h=I-e
m.G0=h
Fn27713(m,int32(uint32(b)>>1),e,l4,l5,e,e,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
J= *_i32(a,uint32(l6))
m.G0=h+e
m.G0=b+1056
return J-base.I32_wrap_i64(int64(uint64(w*w)>>8))
}
func Fn27801(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,i,q,r,f,j,k,c,l,A,B,C,D,E,s int32
var t,u,v,g,n,o,d,p,F,G,H,I,J,e,K,h int32
var w int32
var x,L,y int64
z=m.G0
b=z-1056
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
f=l0<<(uint(i)%32)
j=b+512
k=0
for{if 17!=k{c=0
l=16
for{if l!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(f+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(f+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(j+c))=uint16(E)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=16
t=l3<<1
u=0
v=32
g=b+512
n=b
o=u
for{if base.B2i32(s==o)==0{d=0
p=s
for{if p!=0{F=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(g+d)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(g+v))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
g=g+u+d
n=n+v
o=o+1
continue
}
break
break
}
e=16
K=m.G0
h=K-e
m.G0=h
Fn27715(m,int32(uint32(b)>>1),e,l4,l5,e,e,l6,h+12)
a=m.M
x=int64(*_i32(a,uint32(h)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=h+e
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1056
return w
}
func Fn27802(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,i,q,r,f,j,k,c,l,A,B,C,D,E,s int32
var t,u,v,g,n,o,d,p,F,G,H,I,J,e,K,h int32
var w int32
var x,L,y int64
z=m.G0
b=z-1056
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
f=l0<<(uint(i)%32)
j=b+512
k=0
for{if 17!=k{c=0
l=16
for{if l!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(f+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(f+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(j+c))=uint16(E)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=16
t=l3<<1
u=0
v=32
g=b+512
n=b
o=u
for{if base.B2i32(s==o)==0{d=0
p=s
for{if p!=0{F=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(g+d)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(g+v))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
g=g+u+d
n=n+v
o=o+1
continue
}
break
break
}
e=16
K=m.G0
h=K-e
m.G0=h
Fn27717(m,int32(uint32(b)>>1),e,l4,l5,e,e,l6,h+12)
a=m.M
x=int64(*_i32(a,uint32(h)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=h+e
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1056
return w
}
func Fn27809(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,i,q,r,e,j,k,c,l,x,y,z,A,B,s int32
var t,u,f,n,o,d,p,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-544
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+256
k=0
for{if 9!=k{c=0
l=16
for{if l!=0{x=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
y=int32(*_u16(a,uint32(e+c)))
z=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
A=int32(*_u16(a,uint32(c+(e+2))))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(j+c))=uint16(B)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+256
n=b
o=t
for{if base.B2i32(8==o)==0{d=0
p=16
for{if p!=0{C=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
D=int32(*_u16(a,uint32(f+d)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
F=int32(*_u16(a,uint32(d+(f+u))))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u16(a,uint32(n+d))=uint16(G)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn27713(m,int32(uint32(b)>>1),g,l4,l5,g,8,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+544
return I-base.I32_wrap_i64(int64(uint64(v*v)>>7))
}
func Fn27810(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-544
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+256
k=0
for{if 9!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+256
n=b
o=t
for{if base.B2i32(8==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn27715(m,int32(uint32(b)>>1),g,l4,l5,g,8,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>7)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+544
return v
}
func Fn27811(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-544
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+256
k=0
for{if 9!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+256
n=b
o=t
for{if base.B2i32(8==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn27717(m,int32(uint32(b)>>1),g,l4,l5,g,8,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>7)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+544
return v
}
func Fn27818(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,r,s,e,i,j,c,k,y,z,A,B,C,l int32
var t,u,f,n,o,d,p,D,E,F,G,H,v,I,q,g int32
var J int32
var w int64
x=m.G0
b=x-528
m.G0=b
h=1
r=l2<<(uint(h)%32)
s=16
e=l0<<(uint(h)%32)
i=b+256
j=0
for{if 17!=j{c=0
k=8
for{if k!=0{y=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-s)+c
i=i+s
j=j+1
continue
}
break
break
}
l=16
t=l3<<1
u=0
f=b+256
n=b
o=u
for{if base.B2i32(l==o)==0{d=0
p=8
for{if p!=0{D=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+l))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(n+d))=uint16(H)
d=d+2
p=p-1
continue
}
break
break
}
f=f+u+d
n=n+l
o=o+1
continue
}
break
break
}
v=8
I=m.G0
q=16
g=I-q
m.G0=g
Fn27713(m,int32(uint32(b)>>1),v,l4,l5,v,q,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+q
m.G0=b+528
return J-base.I32_wrap_i64(int64(uint64(w*w)>>7))
}
func Fn27819(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,r,s,e,i,j,c,k,A,B,C,D,E,l int32
var t,u,f,n,o,d,p,F,G,H,I,J,v,K,q,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-528
m.G0=b
h=1
r=l2<<(uint(h)%32)
s=16
e=l0<<(uint(h)%32)
i=b+256
j=0
for{if 17!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-s)+c
i=i+s
j=j+1
continue
}
break
break
}
l=16
t=l3<<1
u=0
f=b+256
n=b
o=u
for{if base.B2i32(l==o)==0{d=0
p=8
for{if p!=0{F=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+l))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
f=f+u+d
n=n+l
o=o+1
continue
}
break
break
}
v=8
K=m.G0
q=16
g=K-q
m.G0=g
Fn27715(m,int32(uint32(b)>>1),v,l4,l5,v,q,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+q
y=L-int64(uint64(x*x)>>7)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+528
return w
}
func Fn27820(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,r,s,e,i,j,c,k,A,B,C,D,E,l int32
var t,u,f,n,o,d,p,F,G,H,I,J,v,K,q,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-528
m.G0=b
h=1
r=l2<<(uint(h)%32)
s=16
e=l0<<(uint(h)%32)
i=b+256
j=0
for{if 17!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-s)+c
i=i+s
j=j+1
continue
}
break
break
}
l=16
t=l3<<1
u=0
f=b+256
n=b
o=u
for{if base.B2i32(l==o)==0{d=0
p=8
for{if p!=0{F=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+l))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
f=f+u+d
n=n+l
o=o+1
continue
}
break
break
}
v=8
K=m.G0
q=16
g=K-q
m.G0=g
Fn27717(m,int32(uint32(b)>>1),v,l4,l5,v,q,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+q
y=L-int64(uint64(x*x)>>7)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+528
return w
}
func Fn27827(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,h,q,r,e,i,j,c,k,z,A,B,C,D,s int32
var t,u,v,f,l,n,d,o,E,F,G,H,I,p,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=16
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 9!=j{c=0
k=8
for{if k!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(i+c))=uint16(D)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=8
t=l3<<1
u=0
v=16
f=b+128
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+v))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(l+d))=uint16(I)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=8
J=m.G0
w=16
g=J-w
m.G0=g
Fn27713(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+272
return K-base.I32_wrap_i64(int64(uint64(x*x)>>6))
}
func Fn27828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=16
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 9!=j{c=0
k=8
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
E=int32(*_u16(a,uint32(c+(e+2))))
F=int32(uint32(B*C+D*E- -64)>>7)
*_u16(a,uint32(i+c))=uint16(F)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=8
t=l3<<1
u=0
v=16
f=b+128
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
J=int32(*_u16(a,uint32(d+(f+v))))
K=int32(uint32(G*H+I*J- -64)>>7)
*_u16(a,uint32(l+d))=uint16(K)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=8
L=m.G0
w=16
g=L-w
m.G0=g
Fn27715(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>6)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+272
return x
}
func Fn27829(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=16
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 9!=j{c=0
k=8
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
E=int32(*_u16(a,uint32(c+(e+2))))
F=int32(uint32(B*C+D*E- -64)>>7)
*_u16(a,uint32(i+c))=uint16(F)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=8
t=l3<<1
u=0
v=16
f=b+128
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
J=int32(*_u16(a,uint32(d+(f+v))))
K=int32(uint32(G*H+I*J- -64)>>7)
*_u16(a,uint32(l+d))=uint16(K)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=8
L=m.G0
w=16
g=L-w
m.G0=g
Fn27717(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>6)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+272
return x
}
func Fn27863(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,s int32
var t,u,f,l,n,d,o,D,E,F,G,H,v,I,p,g int32
var J int32
var w int64
x=m.G0
b=x-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 17!=j{c=0
k=4
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=8
f=b+128
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=4
for{if o!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+u))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(l+d))=uint16(H)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=4
I=m.G0
p=16
g=I-p
m.G0=g
Fn27713(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+p
m.G0=b+272
return J-base.I32_wrap_i64(int64(uint64(w*w)>>6))
}
func Fn27864(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 17!=j{c=0
k=4
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=8
f=b+128
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=4
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=4
K=m.G0
p=16
g=K-p
m.G0=g
Fn27715(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>6)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+272
return w
}
func Fn27865(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 17!=j{c=0
k=4
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=8
f=b+128
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=4
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=4
K=m.G0
p=16
g=K-p
m.G0=g
Fn27717(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>6)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+272
return w
}
func Fn27872(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,i,q,r,e,j,k,c,l,x,y,z,A,B,s int32
var t,u,f,n,o,d,p,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-288
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+128
k=0
for{if 5!=k{c=0
l=16
for{if l!=0{x=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
y=int32(*_u16(a,uint32(e+c)))
z=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
A=int32(*_u16(a,uint32(c+(e+2))))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(j+c))=uint16(B)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+128
n=b
o=t
for{if base.B2i32(4==o)==0{d=0
p=16
for{if p!=0{C=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
D=int32(*_u16(a,uint32(f+d)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
F=int32(*_u16(a,uint32(d+(f+u))))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u16(a,uint32(n+d))=uint16(G)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn27713(m,int32(uint32(b)>>1),g,l4,l5,g,4,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+288
return I-base.I32_wrap_i64(int64(uint64(v*v)>>6))
}
func Fn27873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-288
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+128
k=0
for{if 5!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+128
n=b
o=t
for{if base.B2i32(4==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn27715(m,int32(uint32(b)>>1),g,l4,l5,g,4,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>6)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+288
return v
}
func Fn27874(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-288
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+128
k=0
for{if 5!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+128
n=b
o=t
for{if base.B2i32(4==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn27717(m,int32(uint32(b)>>1),g,l4,l5,g,4,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>6)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+288
return v
}
func Fn27881(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,p,q,e,i,j,c,k,y,z,A,B,C,r int32
var s,t,f,l,n,d,o,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-1040
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 33!=j{c=0
k=8
for{if k!=0{y=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=16
f=b+512
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=8
for{if o!=0{D=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+t))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(l+d))=uint16(H)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=8
I=m.G0
v=16
g=I-v
m.G0=g
Fn27713(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+1040
return J-base.I32_wrap_i64(int64(uint64(w*w)>>8))
}
func Fn27882(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-1040
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 33!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=16
f=b+512
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=8
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+t))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=8
K=m.G0
v=16
g=K-v
m.G0=g
Fn27715(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1040
return w
}
func Fn27883(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-1040
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 33!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=16
f=b+512
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=8
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+t))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=8
K=m.G0
v=16
g=K-v
m.G0=g
Fn27717(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1040
return w
}
func Fn27890(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,p,q,e,i,j,c,k,y,z,A,B,C,r int32
var s,t,f,l,n,d,o,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-1088
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=64
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 9!=j{c=0
k=32
for{if k!=0{y=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=64
f=b+512
l=b
n=s
for{if base.B2i32(8==n)==0{d=0
o=32
for{if o!=0{D=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+t))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(l+d))=uint16(H)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=32
I=m.G0
v=16
g=I-v
m.G0=g
Fn27713(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+1088
return J-base.I32_wrap_i64(int64(uint64(w*w)>>8))
}
func Fn27891(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-1088
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=64
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 9!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=64
f=b+512
l=b
n=s
for{if base.B2i32(8==n)==0{d=0
o=32
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+t))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=32
K=m.G0
v=16
g=K-v
m.G0=g
Fn27715(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1088
return w
}
func Fn27892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-1088
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=64
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 9!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=64
f=b+512
l=b
n=s
for{if base.B2i32(8==n)==0{d=0
o=32
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+t))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=32
K=m.G0
v=16
g=K-v
m.G0=g
Fn27717(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1088
return w
}
func Fn27899(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,i,q,r,e,j,k,c,l,x,y,z,A,B,s int32
var t,u,f,n,o,d,p,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-4128
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+2048
k=0
for{if 65!=k{c=0
l=16
for{if l!=0{x=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
y=int32(*_u16(a,uint32(e+c)))
z=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
A=int32(*_u16(a,uint32(c+(e+2))))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(j+c))=uint16(B)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+2048
n=b
o=t
for{if base.B2i32(64==o)==0{d=0
p=16
for{if p!=0{C=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
D=int32(*_u16(a,uint32(f+d)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
F=int32(*_u16(a,uint32(d+(f+u))))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u16(a,uint32(n+d))=uint16(G)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn27713(m,int32(uint32(b)>>1),g,l4,l5,g,64,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+4128
return I-base.I32_wrap_i64(int64(uint64(v*v)>>10))
}
func Fn27900(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-4128
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+2048
k=0
for{if 65!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+2048
n=b
o=t
for{if base.B2i32(64==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn27715(m,int32(uint32(b)>>1),g,l4,l5,g,64,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>10)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+4128
return v
}
func Fn27901(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-4128
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+2048
k=0
for{if 65!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+2048
n=b
o=t
for{if base.B2i32(64==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn27717(m,int32(uint32(b)>>1),g,l4,l5,g,64,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>10)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+4128
return v
}
func Fn27908(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,s int32
var t,u,f,l,n,d,o,D,E,F,G,H,v,I,p,g int32
var J int32
var w int64
x=m.G0
b=x-4224
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 17!=j{c=0
k=64
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=128
f=b+2048
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=64
for{if o!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+u))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(l+d))=uint16(H)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=64
I=m.G0
p=16
g=I-p
m.G0=g
Fn27713(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+p
m.G0=b+4224
return J-base.I32_wrap_i64(int64(uint64(w*w)>>10))
}
func Fn27909(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-4224
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 17!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=128
f=b+2048
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=64
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=64
K=m.G0
p=16
g=K-p
m.G0=g
Fn27715(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>10)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+4224
return w
}
func Fn27910(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-4224
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 17!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=128
f=b+2048
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=64
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=64
K=m.G0
p=16
g=K-p
m.G0=g
Fn27717(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>10)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+4224
return w
}
func Fn28040(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,l,n,o,h,i,d,e,y,z,A,p,B,C,q int32
var r,s,t,j,k,c,f,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-6272
m.G0=b
l=l2<<1
n=128
o=l0
h=b+2048
i=0
for{if base.B2i32(i==33)==0{d=o
e=0
for{if base.B2i32(e==n)==0{y=int32(*_u8(a,uint32(l)+uint32(_consts[135])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(l)+uint32(_consts[136])))
p=d+1
B=int32(*_u8(a,uint32(p)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(h+e))=uint16(C)
d=p
e=e+2
continue
}
break
break
}
o=d+(l1-64)
h=h+n
i=i+1
continue
}
break
break
}
q=64
r=l3<<1
s=0
t=b+2048
j=b
k=s
for{if base.B2i32(32==k)==0{c=t
f=0
for{if base.B2i32(f==q)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(c+128)))
G=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(j+f))=uint8(H)
c=c+2
f=f+1
continue
}
break
break
}
t=c+s
j=j+q
k=k+1
continue
}
break
break
}
u=64
I=m.G0
v=16
g=I-v
m.G0=g
Fn28017(m,b,u,l4,l5,u,32,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+6272
return J-base.I32_wrap_i64(int64(uint64(w*w)>>11))
}
func Fn28060(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,n,o,p,h,i,d,e,y,z,A,q,B,C,r int32
var s,t,u,j,k,c,f,D,E,F,G,H,v,I,l,g int32
var J int32
var w int64
x=m.G0
b=x-3200
m.G0=b
n=l2<<1
o=128
p=l0
h=b+1024
i=0
for{if base.B2i32(i==17)==0{d=p
e=0
for{if base.B2i32(e==o)==0{y=int32(*_u8(a,uint32(n)+uint32(_consts[135])))
z=int32(*_u8(a,uint32(d)))
A=int32(*_u8(a,uint32(n)+uint32(_consts[136])))
q=d+1
B=int32(*_u8(a,uint32(q)))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(h+e))=uint16(C)
d=q
e=e+2
continue
}
break
break
}
p=d+(l1-64)
h=h+o
i=i+1
continue
}
break
break
}
r=64
s=l3<<1
t=0
u=b+1024
j=b
k=t
for{if base.B2i32(16==k)==0{c=u
f=0
for{if base.B2i32(f==r)==0{D=int32(*_u16(a,uint32(c)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(c+128)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u8(a,uint32(j+f))=uint8(H)
c=c+2
f=f+1
continue
}
break
break
}
u=c+t
j=j+r
k=k+1
continue
}
break
break
}
v=64
I=m.G0
l=16
g=I-l
m.G0=g
Fn28017(m,b,v,l4,l5,v,l,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+l
m.G0=b+3200
return J-base.I32_wrap_i64(int64(uint64(w*w)>>10))
}
func Fn28086(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,h,q,r,e,i,j,c,k,z,A,B,C,D,s int32
var t,u,v,f,l,n,d,o,E,F,G,H,I,p,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=16
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 9!=j{c=0
k=8
for{if k!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(i+c))=uint16(D)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=8
t=l3<<1
u=0
v=16
f=b+128
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+v))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(l+d))=uint16(I)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=8
J=m.G0
w=16
g=J-w
m.G0=g
Fn28062(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+272
return K-base.I32_wrap_i64(int64(uint64(x*x)>>6))
}
func Fn28087(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=16
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 9!=j{c=0
k=8
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
E=int32(*_u16(a,uint32(c+(e+2))))
F=int32(uint32(B*C+D*E- -64)>>7)
*_u16(a,uint32(i+c))=uint16(F)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=8
t=l3<<1
u=0
v=16
f=b+128
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
J=int32(*_u16(a,uint32(d+(f+v))))
K=int32(uint32(G*H+I*J- -64)>>7)
*_u16(a,uint32(l+d))=uint16(K)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=8
L=m.G0
w=16
g=L-w
m.G0=g
Fn28065(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>6)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+272
return x
}
func Fn28088(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=16
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 9!=j{c=0
k=8
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
E=int32(*_u16(a,uint32(c+(e+2))))
F=int32(uint32(B*C+D*E- -64)>>7)
*_u16(a,uint32(i+c))=uint16(F)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=8
t=l3<<1
u=0
v=16
f=b+128
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
J=int32(*_u16(a,uint32(d+(f+v))))
K=int32(uint32(G*H+I*J- -64)>>7)
*_u16(a,uint32(l+d))=uint16(K)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=8
L=m.G0
w=16
g=L-w
m.G0=g
Fn28067(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>6)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+272
return x
}
func Fn28092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,r,s,e,i,j,c,k,y,z,A,B,C,l int32
var t,u,f,n,o,d,p,D,E,F,G,H,v,I,q,g int32
var J int32
var w int64
x=m.G0
b=x-528
m.G0=b
h=1
r=l2<<(uint(h)%32)
s=16
e=l0<<(uint(h)%32)
i=b+256
j=0
for{if 17!=j{c=0
k=8
for{if k!=0{y=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-s)+c
i=i+s
j=j+1
continue
}
break
break
}
l=16
t=l3<<1
u=0
f=b+256
n=b
o=u
for{if base.B2i32(l==o)==0{d=0
p=8
for{if p!=0{D=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+l))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(n+d))=uint16(H)
d=d+2
p=p-1
continue
}
break
break
}
f=f+u+d
n=n+l
o=o+1
continue
}
break
break
}
v=8
I=m.G0
q=16
g=I-q
m.G0=g
Fn28062(m,int32(uint32(b)>>1),v,l4,l5,v,q,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+q
m.G0=b+528
return J-base.I32_wrap_i64(int64(uint64(w*w)>>7))
}
func Fn28093(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,r,s,e,i,j,c,k,A,B,C,D,E,l int32
var t,u,f,n,o,d,p,F,G,H,I,J,v,K,q,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-528
m.G0=b
h=1
r=l2<<(uint(h)%32)
s=16
e=l0<<(uint(h)%32)
i=b+256
j=0
for{if 17!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-s)+c
i=i+s
j=j+1
continue
}
break
break
}
l=16
t=l3<<1
u=0
f=b+256
n=b
o=u
for{if base.B2i32(l==o)==0{d=0
p=8
for{if p!=0{F=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+l))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
f=f+u+d
n=n+l
o=o+1
continue
}
break
break
}
v=8
K=m.G0
q=16
g=K-q
m.G0=g
Fn28065(m,int32(uint32(b)>>1),v,l4,l5,v,q,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+q
y=L-int64(uint64(x*x)>>7)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+528
return w
}
func Fn28094(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,r,s,e,i,j,c,k,A,B,C,D,E,l int32
var t,u,f,n,o,d,p,F,G,H,I,J,v,K,q,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-528
m.G0=b
h=1
r=l2<<(uint(h)%32)
s=16
e=l0<<(uint(h)%32)
i=b+256
j=0
for{if 17!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-s)+c
i=i+s
j=j+1
continue
}
break
break
}
l=16
t=l3<<1
u=0
f=b+256
n=b
o=u
for{if base.B2i32(l==o)==0{d=0
p=8
for{if p!=0{F=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+l))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
f=f+u+d
n=n+l
o=o+1
continue
}
break
break
}
v=8
K=m.G0
q=16
g=K-q
m.G0=g
Fn28067(m,int32(uint32(b)>>1),v,l4,l5,v,q,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+q
y=L-int64(uint64(x*x)>>7)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+528
return w
}
func Fn28098(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,i,q,r,e,j,k,c,l,x,y,z,A,B,s int32
var t,u,f,n,o,d,p,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-544
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+256
k=0
for{if 9!=k{c=0
l=16
for{if l!=0{x=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
y=int32(*_u16(a,uint32(e+c)))
z=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
A=int32(*_u16(a,uint32(c+(e+2))))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(j+c))=uint16(B)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+256
n=b
o=t
for{if base.B2i32(8==o)==0{d=0
p=16
for{if p!=0{C=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
D=int32(*_u16(a,uint32(f+d)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
F=int32(*_u16(a,uint32(d+(f+u))))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u16(a,uint32(n+d))=uint16(G)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn28062(m,int32(uint32(b)>>1),g,l4,l5,g,8,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+544
return I-base.I32_wrap_i64(int64(uint64(v*v)>>7))
}
func Fn28099(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-544
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+256
k=0
for{if 9!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+256
n=b
o=t
for{if base.B2i32(8==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn28065(m,int32(uint32(b)>>1),g,l4,l5,g,8,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>7)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+544
return v
}
func Fn28100(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-544
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+256
k=0
for{if 9!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+256
n=b
o=t
for{if base.B2i32(8==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn28067(m,int32(uint32(b)>>1),g,l4,l5,g,8,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>7)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+544
return v
}
func Fn28104(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,i,q,r,f,j,k,c,l,y,z,A,B,C,s int32
var t,u,v,g,n,o,d,p,D,E,F,G,H,e,I,h int32
var J int32
var w int64
x=m.G0
b=x-1056
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
f=l0<<(uint(i)%32)
j=b+512
k=0
for{if 17!=k{c=0
l=16
for{if l!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(f+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(f+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(j+c))=uint16(C)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=16
t=l3<<1
u=0
v=32
g=b+512
n=b
o=u
for{if base.B2i32(s==o)==0{d=0
p=s
for{if p!=0{D=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(g+d)))
F=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(g+v))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(n+d))=uint16(H)
d=d+2
p=p-1
continue
}
break
break
}
g=g+u+d
n=n+v
o=o+1
continue
}
break
break
}
e=16
I=m.G0
h=I-e
m.G0=h
Fn28062(m,int32(uint32(b)>>1),e,l4,l5,e,e,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
J= *_i32(a,uint32(l6))
m.G0=h+e
m.G0=b+1056
return J-base.I32_wrap_i64(int64(uint64(w*w)>>8))
}
func Fn28105(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,i,q,r,f,j,k,c,l,A,B,C,D,E,s int32
var t,u,v,g,n,o,d,p,F,G,H,I,J,e,K,h int32
var w int32
var x,L,y int64
z=m.G0
b=z-1056
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
f=l0<<(uint(i)%32)
j=b+512
k=0
for{if 17!=k{c=0
l=16
for{if l!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(f+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(f+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(j+c))=uint16(E)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=16
t=l3<<1
u=0
v=32
g=b+512
n=b
o=u
for{if base.B2i32(s==o)==0{d=0
p=s
for{if p!=0{F=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(g+d)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(g+v))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
g=g+u+d
n=n+v
o=o+1
continue
}
break
break
}
e=16
K=m.G0
h=K-e
m.G0=h
Fn28065(m,int32(uint32(b)>>1),e,l4,l5,e,e,l6,h+12)
a=m.M
x=int64(*_i32(a,uint32(h)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=h+e
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1056
return w
}
func Fn28106(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,i,q,r,f,j,k,c,l,A,B,C,D,E,s int32
var t,u,v,g,n,o,d,p,F,G,H,I,J,e,K,h int32
var w int32
var x,L,y int64
z=m.G0
b=z-1056
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
f=l0<<(uint(i)%32)
j=b+512
k=0
for{if 17!=k{c=0
l=16
for{if l!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(f+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(f+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(j+c))=uint16(E)
c=c+2
l=l-1
continue
}
break
break
}
f=f+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=16
t=l3<<1
u=0
v=32
g=b+512
n=b
o=u
for{if base.B2i32(s==o)==0{d=0
p=s
for{if p!=0{F=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(g+d)))
H=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(g+v))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
g=g+u+d
n=n+v
o=o+1
continue
}
break
break
}
e=16
K=m.G0
h=K-e
m.G0=h
Fn28067(m,int32(uint32(b)>>1),e,l4,l5,e,e,l6,h+12)
a=m.M
x=int64(*_i32(a,uint32(h)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=h+e
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1056
return w
}
func Fn28110(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,i,r,s,e,j,k,c,l,x,y,z,A,B,n int32
var t,u,f,o,p,d,q,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-2080
m.G0=b
i=1
r=l2<<(uint(i)%32)
s=32
e=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 33!=k{c=0
l=16
for{if l!=0{x=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
y=int32(*_u16(a,uint32(e+c)))
z=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
A=int32(*_u16(a,uint32(c+(e+2))))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(j+c))=uint16(B)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-s)+c
j=j+s
k=k+1
continue
}
break
break
}
n=32
t=l3<<1
u=0
f=b+1024
o=b
p=u
for{if base.B2i32(n==p)==0{d=0
q=16
for{if q!=0{C=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
D=int32(*_u16(a,uint32(f+d)))
E=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
F=int32(*_u16(a,uint32(d+(f+n))))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u16(a,uint32(o+d))=uint16(G)
d=d+2
q=q-1
continue
}
break
break
}
f=f+u+d
o=o+n
p=p+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn28062(m,int32(uint32(b)>>1),g,l4,l5,g,32,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+2080
return I-base.I32_wrap_i64(int64(uint64(v*v)>>9))
}
func Fn28111(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,r,s,e,j,k,c,l,z,A,B,C,D,n int32
var t,u,f,o,p,d,q,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-2080
m.G0=b
i=1
r=l2<<(uint(i)%32)
s=32
e=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 33!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-s)+c
j=j+s
k=k+1
continue
}
break
break
}
n=32
t=l3<<1
u=0
f=b+1024
o=b
p=u
for{if base.B2i32(n==p)==0{d=0
q=16
for{if q!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+n))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(o+d))=uint16(I)
d=d+2
q=q-1
continue
}
break
break
}
f=f+u+d
o=o+n
p=p+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn28065(m,int32(uint32(b)>>1),g,l4,l5,g,32,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>9)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+2080
return v
}
func Fn28112(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,r,s,e,j,k,c,l,z,A,B,C,D,n int32
var t,u,f,o,p,d,q,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-2080
m.G0=b
i=1
r=l2<<(uint(i)%32)
s=32
e=l0<<(uint(i)%32)
j=b+1024
k=0
for{if 33!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-s)+c
j=j+s
k=k+1
continue
}
break
break
}
n=32
t=l3<<1
u=0
f=b+1024
o=b
p=u
for{if base.B2i32(n==p)==0{d=0
q=16
for{if q!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+n))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(o+d))=uint16(I)
d=d+2
q=q-1
continue
}
break
break
}
f=f+u+d
o=o+n
p=p+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn28067(m,int32(uint32(b)>>1),g,l4,l5,g,32,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>9)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+2080
return v
}
func Fn28116(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,s int32
var t,u,f,l,n,d,o,D,E,F,G,H,v,I,p,g int32
var J int32
var w int64
x=m.G0
b=x-2112
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+1024
j=0
for{if 17!=j{c=0
k=32
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=64
f=b+1024
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=32
for{if o!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+u))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(l+d))=uint16(H)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=32
I=m.G0
p=16
g=I-p
m.G0=g
Fn28062(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+p
m.G0=b+2112
return J-base.I32_wrap_i64(int64(uint64(w*w)>>9))
}
func Fn28117(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-2112
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+1024
j=0
for{if 17!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=64
f=b+1024
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=32
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=32
K=m.G0
p=16
g=K-p
m.G0=g
Fn28065(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>9)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+2112
return w
}
func Fn28118(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-2112
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+1024
j=0
for{if 17!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=64
f=b+1024
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=32
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=32
K=m.G0
p=16
g=K-p
m.G0=g
Fn28067(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>9)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+2112
return w
}
func Fn28122(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,h,q,r,e,i,j,c,k,z,A,B,C,D,s int32
var t,u,v,f,l,n,d,o,E,F,G,H,I,p,J,w int32
var g,K int32
var x int64
y=m.G0
b=y-4160
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 33!=j{c=0
k=32
for{if k!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(i+c))=uint16(D)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=32
t=l3<<1
u=0
v=64
f=b+2048
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{E=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+v))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(l+d))=uint16(I)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=32
J=m.G0
w=16
g=J-w
m.G0=g
Fn28062(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
K= *_i32(a,uint32(l6))
m.G0=g+w
m.G0=b+4160
return K-base.I32_wrap_i64(int64(uint64(x*x)>>10))
}
func Fn28123(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-4160
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 33!=j{c=0
k=32
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
E=int32(*_u16(a,uint32(c+(e+2))))
F=int32(uint32(B*C+D*E- -64)>>7)
*_u16(a,uint32(i+c))=uint16(F)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=32
t=l3<<1
u=0
v=64
f=b+2048
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
J=int32(*_u16(a,uint32(d+(f+v))))
K=int32(uint32(G*H+I*J- -64)>>7)
*_u16(a,uint32(l+d))=uint16(K)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=32
L=m.G0
w=16
g=L-w
m.G0=g
Fn28065(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>10)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+4160
return x
}
func Fn28124(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,b,h,q,r,e,i,j,c,k,B,C,D,E,F,s int32
var t,u,v,f,l,n,d,o,G,H,I,J,K,p,L,w int32
var g,x int32
var y,N,z int64
A=m.G0
b=A-4160
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 33!=j{c=0
k=32
for{if k!=0{B=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
C=int32(*_u16(a,uint32(e+c)))
D=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
E=int32(*_u16(a,uint32(c+(e+2))))
F=int32(uint32(B*C+D*E- -64)>>7)
*_u16(a,uint32(i+c))=uint16(F)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=32
t=l3<<1
u=0
v=64
f=b+2048
l=b
n=u
for{if base.B2i32(s==n)==0{d=0
o=s
for{if o!=0{G=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
H=int32(*_u16(a,uint32(f+d)))
I=int32(*_u8(a,uint32(t)+uint32(_consts[136])))
J=int32(*_u16(a,uint32(d+(f+v))))
K=int32(uint32(G*H+I*J- -64)>>7)
*_u16(a,uint32(l+d))=uint16(K)
d=d+2
o=o-1
continue
}
break
break
}
f=f+u+d
l=l+v
n=n+1
continue
}
break
break
}
p=32
L=m.G0
w=16
g=L-w
m.G0=g
Fn28067(m,int32(uint32(b)>>1),p,l4,l5,p,p,l6,g+12)
a=m.M
y=int64(*_i32(a,uint32(g)+12))
N=int64(*_u32(a,uint32(l6)))
m.G0=g+w
z=N-int64(uint64(y*y)>>10)
if 0<=z{x=base.I32_wrap_i64(z)
}else{x=0
}
m.G0=b+4160
return x
}
func Fn28128(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,l int32
var s,t,f,n,o,d,p,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-8256
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 65!=j{c=0
k=32
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
l=64
s=l3<<1
t=0
f=b+4096
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=32
for{if p!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+l))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(n+d))=uint16(H)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+l
o=o+1
continue
}
break
break
}
u=32
I=m.G0
v=16
g=I-v
m.G0=g
Fn28062(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+8256
return J-base.I32_wrap_i64(int64(uint64(w*w)>>11))
}
func Fn28129(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-8256
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 65!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
l=64
s=l3<<1
t=0
f=b+4096
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=32
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+l))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+l
o=o+1
continue
}
break
break
}
u=32
K=m.G0
v=16
g=K-v
m.G0=g
Fn28065(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>11)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+8256
return w
}
func Fn28130(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,l int32
var s,t,f,n,o,d,p,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-8256
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=64
e=l0<<(uint(h)%32)
i=b+4096
j=0
for{if 65!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
l=64
s=l3<<1
t=0
f=b+4096
n=b
o=t
for{if base.B2i32(l==o)==0{d=0
p=32
for{if p!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+l))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(n+d))=uint16(J)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+l
o=o+1
continue
}
break
break
}
u=32
K=m.G0
v=16
g=K-v
m.G0=g
Fn28067(m,int32(uint32(b)>>1),u,l4,l5,u,64,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>11)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+8256
return w
}
func Fn28164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,s int32
var t,u,f,l,n,d,o,D,E,F,G,H,v,I,p,g int32
var J int32
var w int64
x=m.G0
b=x-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 17!=j{c=0
k=4
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=8
f=b+128
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=4
for{if o!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+u))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(l+d))=uint16(H)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=4
I=m.G0
p=16
g=I-p
m.G0=g
Fn28062(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+p
m.G0=b+272
return J-base.I32_wrap_i64(int64(uint64(w*w)>>6))
}
func Fn28165(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 17!=j{c=0
k=4
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=8
f=b+128
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=4
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=4
K=m.G0
p=16
g=K-p
m.G0=g
Fn28065(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>6)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+272
return w
}
func Fn28166(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-272
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=8
e=l0<<(uint(h)%32)
i=b+128
j=0
for{if 17!=j{c=0
k=4
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=8
f=b+128
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=4
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=4
K=m.G0
p=16
g=K-p
m.G0=g
Fn28067(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>6)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+272
return w
}
func Fn28170(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,i,q,r,e,j,k,c,l,x,y,z,A,B,s int32
var t,u,f,n,o,d,p,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-288
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+128
k=0
for{if 5!=k{c=0
l=16
for{if l!=0{x=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
y=int32(*_u16(a,uint32(e+c)))
z=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
A=int32(*_u16(a,uint32(c+(e+2))))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(j+c))=uint16(B)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+128
n=b
o=t
for{if base.B2i32(4==o)==0{d=0
p=16
for{if p!=0{C=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
D=int32(*_u16(a,uint32(f+d)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
F=int32(*_u16(a,uint32(d+(f+u))))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u16(a,uint32(n+d))=uint16(G)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn28062(m,int32(uint32(b)>>1),g,l4,l5,g,4,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+288
return I-base.I32_wrap_i64(int64(uint64(v*v)>>6))
}
func Fn28171(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-288
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+128
k=0
for{if 5!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+128
n=b
o=t
for{if base.B2i32(4==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn28065(m,int32(uint32(b)>>1),g,l4,l5,g,4,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>6)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+288
return v
}
func Fn28172(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-288
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+128
k=0
for{if 5!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+128
n=b
o=t
for{if base.B2i32(4==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn28067(m,int32(uint32(b)>>1),g,l4,l5,g,4,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>6)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+288
return v
}
func Fn28176(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,p,q,e,i,j,c,k,y,z,A,B,C,r int32
var s,t,f,l,n,d,o,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-1040
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 33!=j{c=0
k=8
for{if k!=0{y=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=16
f=b+512
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=8
for{if o!=0{D=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+t))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(l+d))=uint16(H)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=8
I=m.G0
v=16
g=I-v
m.G0=g
Fn28062(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+1040
return J-base.I32_wrap_i64(int64(uint64(w*w)>>8))
}
func Fn28177(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-1040
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 33!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=16
f=b+512
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=8
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+t))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=8
K=m.G0
v=16
g=K-v
m.G0=g
Fn28065(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1040
return w
}
func Fn28178(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-1040
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=16
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 33!=j{c=0
k=8
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=16
f=b+512
l=b
n=s
for{if base.B2i32(32==n)==0{d=0
o=8
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+t))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=8
K=m.G0
v=16
g=K-v
m.G0=g
Fn28067(m,int32(uint32(b)>>1),u,l4,l5,u,32,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1040
return w
}
func Fn28182(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,p,q,e,i,j,c,k,y,z,A,B,C,r int32
var s,t,f,l,n,d,o,D,E,F,G,H,u,I,v,g int32
var J int32
var w int64
x=m.G0
b=x-1088
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=64
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 9!=j{c=0
k=32
for{if k!=0{y=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=64
f=b+512
l=b
n=s
for{if base.B2i32(8==n)==0{d=0
o=32
for{if o!=0{D=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+t))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(l+d))=uint16(H)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=32
I=m.G0
v=16
g=I-v
m.G0=g
Fn28062(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+v
m.G0=b+1088
return J-base.I32_wrap_i64(int64(uint64(w*w)>>8))
}
func Fn28183(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-1088
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=64
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 9!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=64
f=b+512
l=b
n=s
for{if base.B2i32(8==n)==0{d=0
o=32
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+t))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=32
K=m.G0
v=16
g=K-v
m.G0=g
Fn28065(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1088
return w
}
func Fn28184(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,p,q,e,i,j,c,k,A,B,C,D,E,r int32
var s,t,f,l,n,d,o,F,G,H,I,J,u,K,v,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-1088
m.G0=b
h=1
p=l2<<(uint(h)%32)
q=64
e=l0<<(uint(h)%32)
i=b+512
j=0
for{if 9!=j{c=0
k=32
for{if k!=0{A=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-q)+c
i=i+q
j=j+1
continue
}
break
break
}
r=l3<<1
s=0
t=64
f=b+512
l=b
n=s
for{if base.B2i32(8==n)==0{d=0
o=32
for{if o!=0{F=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(r)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+t))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+s+d
l=l+t
n=n+1
continue
}
break
break
}
u=32
K=m.G0
v=16
g=K-v
m.G0=g
Fn28067(m,int32(uint32(b)>>1),u,l4,l5,u,8,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+v
y=L-int64(uint64(x*x)>>8)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+1088
return w
}
func Fn28188(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,b,i,q,r,e,j,k,c,l,x,y,z,A,B,s int32
var t,u,f,n,o,d,p,C,D,E,F,G,g,H,h,I int32
var v int64
w=m.G0
b=w-4128
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+2048
k=0
for{if 65!=k{c=0
l=16
for{if l!=0{x=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
y=int32(*_u16(a,uint32(e+c)))
z=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
A=int32(*_u16(a,uint32(c+(e+2))))
B=int32(uint32(x*y+z*A- -64)>>7)
*_u16(a,uint32(j+c))=uint16(B)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+2048
n=b
o=t
for{if base.B2i32(64==o)==0{d=0
p=16
for{if p!=0{C=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
D=int32(*_u16(a,uint32(f+d)))
E=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
F=int32(*_u16(a,uint32(d+(f+u))))
G=int32(uint32(C*D+E*F- -64)>>7)
*_u16(a,uint32(n+d))=uint16(G)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
H=m.G0
h=H-g
m.G0=h
Fn28062(m,int32(uint32(b)>>1),g,l4,l5,g,64,l6,h+12)
a=m.M
v=int64(*_i32(a,uint32(h)+12))
I= *_i32(a,uint32(l6))
m.G0=h+g
m.G0=b+4128
return I-base.I32_wrap_i64(int64(uint64(v*v)>>10))
}
func Fn28189(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-4128
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+2048
k=0
for{if 65!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+2048
n=b
o=t
for{if base.B2i32(64==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn28065(m,int32(uint32(b)>>1),g,l4,l5,g,64,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>10)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+4128
return v
}
func Fn28190(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,b,i,q,r,e,j,k,c,l,z,A,B,C,D,s int32
var t,u,f,n,o,d,p,E,F,G,H,I,g,J,h,v int32
var w,K,x int64
y=m.G0
b=y-4128
m.G0=b
i=1
q=l2<<(uint(i)%32)
r=32
e=l0<<(uint(i)%32)
j=b+2048
k=0
for{if 65!=k{c=0
l=16
for{if l!=0{z=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
A=int32(*_u16(a,uint32(e+c)))
B=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
C=int32(*_u16(a,uint32(c+(e+2))))
D=int32(uint32(z*A+B*C- -64)>>7)
*_u16(a,uint32(j+c))=uint16(D)
c=c+2
l=l-1
continue
}
break
break
}
e=e+(l1<<(uint(i)%32)-r)+c
j=j+r
k=k+1
continue
}
break
break
}
s=l3<<1
t=0
u=32
f=b+2048
n=b
o=t
for{if base.B2i32(64==o)==0{d=0
p=16
for{if p!=0{E=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
F=int32(*_u16(a,uint32(f+d)))
G=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
H=int32(*_u16(a,uint32(d+(f+u))))
I=int32(uint32(E*F+G*H- -64)>>7)
*_u16(a,uint32(n+d))=uint16(I)
d=d+2
p=p-1
continue
}
break
break
}
f=f+t+d
n=n+u
o=o+1
continue
}
break
break
}
g=16
J=m.G0
h=J-g
m.G0=h
Fn28067(m,int32(uint32(b)>>1),g,l4,l5,g,64,l6,h+12)
a=m.M
w=int64(*_i32(a,uint32(h)+12))
K=int64(*_u32(a,uint32(l6)))
m.G0=h+g
x=K-int64(uint64(w*w)>>10)
if 0<=x{v=base.I32_wrap_i64(x)
}else{v=0
}
m.G0=b+4128
return v
}
func Fn28194(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,b,h,q,r,e,i,j,c,k,y,z,A,B,C,s int32
var t,u,f,l,n,d,o,D,E,F,G,H,v,I,p,g int32
var J int32
var w int64
x=m.G0
b=x-4224
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 17!=j{c=0
k=64
for{if k!=0{y=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
z=int32(*_u16(a,uint32(e+c)))
A=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
B=int32(*_u16(a,uint32(c+(e+2))))
C=int32(uint32(y*z+A*B- -64)>>7)
*_u16(a,uint32(i+c))=uint16(C)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=128
f=b+2048
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=64
for{if o!=0{D=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
E=int32(*_u16(a,uint32(f+d)))
F=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
G=int32(*_u16(a,uint32(d+(f+u))))
H=int32(uint32(D*E+F*G- -64)>>7)
*_u16(a,uint32(l+d))=uint16(H)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=64
I=m.G0
p=16
g=I-p
m.G0=g
Fn28062(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
w=int64(*_i32(a,uint32(g)+12))
J= *_i32(a,uint32(l6))
m.G0=g+p
m.G0=b+4224
return J-base.I32_wrap_i64(int64(uint64(w*w)>>10))
}
func Fn28195(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-4224
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 17!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=128
f=b+2048
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=64
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=64
K=m.G0
p=16
g=K-p
m.G0=g
Fn28065(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>10)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+4224
return w
}
func Fn28196(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,b,h,q,r,e,i,j,c,k,A,B,C,D,E,s int32
var t,u,f,l,n,d,o,F,G,H,I,J,v,K,p,g int32
var w int32
var x,L,y int64
z=m.G0
b=z-4224
m.G0=b
h=1
q=l2<<(uint(h)%32)
r=128
e=l0<<(uint(h)%32)
i=b+2048
j=0
for{if 17!=j{c=0
k=64
for{if k!=0{A=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
B=int32(*_u16(a,uint32(e+c)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
D=int32(*_u16(a,uint32(c+(e+2))))
E=int32(uint32(A*B+C*D- -64)>>7)
*_u16(a,uint32(i+c))=uint16(E)
c=c+2
k=k-1
continue
}
break
break
}
e=e+(l1<<(uint(h)%32)-r)+c
i=i+r
j=j+1
continue
}
break
break
}
s=l3<<1
t=0
u=128
f=b+2048
l=b
n=t
for{if base.B2i32(16==n)==0{d=0
o=64
for{if o!=0{F=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
G=int32(*_u16(a,uint32(f+d)))
H=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
I=int32(*_u16(a,uint32(d+(f+u))))
J=int32(uint32(F*G+H*I- -64)>>7)
*_u16(a,uint32(l+d))=uint16(J)
d=d+2
o=o-1
continue
}
break
break
}
f=f+t+d
l=l+u
n=n+1
continue
}
break
break
}
v=64
K=m.G0
p=16
g=K-p
m.G0=g
Fn28067(m,int32(uint32(b)>>1),v,l4,l5,v,p,l6,g+12)
a=m.M
x=int64(*_i32(a,uint32(g)+12))
L=int64(*_u32(a,uint32(l6)))
m.G0=g+p
y=L-int64(uint64(x*x)>>10)
if 0<=y{w=base.I32_wrap_i64(y)
}else{w=0
}
m.G0=b+4224
return w
}
func Fn28201(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{j:=m.M
var g,b,c,d,e,f,a,k,l,h,i int32
g=0
b=l0
c=l2
d=g
e=g
for{if base.B2i32(l5==e)==0{f=d
a=0
for{if base.B2i32(l4==a)==0{k=int32(*(*uint8)(unsafe.Add(j,uint32(b+a))))
l=int32(*(*uint8)(unsafe.Add(j,uint32(c+a))))
h=k-l
i=h>>31
f=f+(h^i-i)
a=a+1
continue
}
break
break
}
b=b+l1
c=c+l3
d=f
e=e+1
continue
}
break
break
}
return d
}
func Fn29058(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,k,f,l,c,g,b,d,n,h,o,i,p,j,q int32
e= *_i32(a,uint32(l0)+uint32(_consts[137]))
if e!=0{k= *_i32(a,uint32(e-4))
Fn38023(m,k)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[137]))=0
f= *_i32(a,uint32(l0)+uint32(_consts[138]))
if f!=0{l= *_i32(a,uint32(f-4))
Fn38023(m,l)
a=m.M
}else{}
c=0
*_i32(a,uint32(l0)+uint32(_consts[138]))=c
if c<l1{g=l1
}else{g=c
}
b=l0
d=g
for{if d==0{break
}
n= *_i32(a,uint32(b))
Fn26114(m,n)
a=m.M
*_i32(a,uint32(b))=0
b=b+72
d=d-1
continue
break
}
h= *_i32(a,uint32(l0)+uint32(_consts[139]))
if h!=0{o= *_i32(a,uint32(h-4))
Fn38023(m,o)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[139]))=0
i= *_i32(a,uint32(l0)+uint32(_consts[140]))
if i!=0{p= *_i32(a,uint32(i-4))
Fn38023(m,p)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[140]))=0
j= *_i32(a,uint32(l0)+uint32(_consts[141]))
if j!=0{q= *_i32(a,uint32(j-4))
Fn38023(m,q)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[141]))=0
return
}
func Fn29125(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e int32
var f int64
c= *_i32(a,uint32(l0)+uint32(_consts[142]))
*_i32(a,uint32(l1)+uint32(_consts[143]))=c
f= *_i64(a,uint32(l0)+uint32(_consts[144]))
*_i64(a,uint32(l1)+uint32(_consts[145]))=f
b=0
for{if base.B2i32(b==48)==0{d= *_i32(a,uint32(b+(l0+69624)))
if c<d{e=c
}else{e=d
}
*_i32(a,uint32(b+(l1+580908)))=e
b=b+4
continue
}
break
break
}
return
}
func Fn29170(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,g,h,d,i,j,k,e,l,f,n int32
b= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+4076)=b
c=l2*b+l3
g= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l1)+4072)=c+g
h= *_i32(a,uint32(l0)+36)
d=h+c<<2
*_i32(a,uint32(l1)+4048)=d
i= *_i32(a,uint32(l0)+20)
j= *_i32(a,uint32(l0)+28)
k=int32(*_u8(a,uint32(l0)+32))
e=int32(*_u8(a,uint32(k)+uint32(_consts[146])))
l=base.I32_div_s(l2,e)
f=160
n=base.I32_div_s(l3,e)
*_i32(a,uint32(d))=i+j*l*f+n*f
return
}
func Fn29218(m*base.Module,l0 int32){a:=m.M
var e,f,b,d,c,j,k,g,l,h,i int32
e=0
f= *_i32(a,uint32(l0))
if f==e{}else{b=e
d=f
for{if b==1572864{break
}
c= *_i32(a,uint32(b+d))
if c!=0{if c!=0{j= *_i32(a,uint32(c)+12)
Fn38023(m,j)
a=m.M
*_i32(a,uint32(c)+12)=0
}else{}
k= *_i32(a,uint32(l0))
g= *_i32(a,uint32(k+b))
if g!=0{l= *_i32(a,uint32(g-4))
Fn38023(m,l)
a=m.M
}else{}
h= *_i32(a,uint32(l0))
*_i32(a,uint32(h+b))=0
i=h
}else{i=d
}
b=b+4
d=i
continue
break
}
}
return
}
func Fn29298(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,r,f,s,t,u,v,w,i,x,y,z,A,B,C,d int32
var D,b,j,E,F,k,G,g,l,n,o,H,I,h,p,q int32
var J,c int32
var K int64
e=0
r=m.G0
f=r-16
m.G0=f
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l0)+4)
Fn29655(m,l1,l0,s,t,e,l3,e,e)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
v= *_i32(a,uint32(l0)+28)
w= *_i32(a,uint32(l0)+44)
i= *_i32(a,uint32(l2)+76)
x= *_i32(a,uint32(i))
y= *_i32(a,uint32(i)+16)
z= *_i32(a,uint32(l2)+64)
A= *_i32(a,uint32(z)+12)
B=m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,v,w,x,y,f+12)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
d=l2+32
D=m.G0
b=D-16
m.G0=b
j=int32(*_u8(a,uint32(d)+8))
if j==4{c=0
goto a
}
K=int64(*_i32(a,uint32(d)+24))
E= *_i32(a,uint32(d)+12)
F=int32(*_u16(a,uint32(l4)+2))
k= *_i32(a,uint32(d))
G=int32(*_u16(a,uint32(k)+2))
g=F-G
*_u16(a,uint32(b)+14)=uint16(g)
l=15
n=base.I32_extend16_s(g)>>(uint(l)%32)
o=g^n-n
H=int32(*_u16(a,uint32(l4)))
I=int32(*_u16(a,uint32(k)))
h=H-I
*_u16(a,uint32(b)+12)=uint16(h)
p=base.I32_extend16_s(h)>>(uint(l)%32)
q=h^p-p
switch j{case 0:goto c
case 1:goto d
default:c=0
case 3:goto e
}
a:m.G0=b+16
m.G0=f+16
return B+c
b:return 0
e:c=(base.I32_extend16_s(o)+base.I32_extend16_s(q))>>3
goto a
d:c=(base.I32_extend16_s(o)+base.I32_extend16_s(q))>>2
goto a
c:J=Fn29264(m,b+12,E,l2+48)
a=m.M
c=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(J)*K- -8192)>>14))
goto a
}
func Fn29411(m*base.Module,l0 int64,l1 int64,l2 int32,l3 int32){a:=m.M
var b int64
var c,d float32
var e,f,g int32
b=l0-1
if uint64(b)<=9223372036854775805{c=base.F32_div(base.F32_convert_i64_u(l0),base.F32_convert_i64_u(l1))
}else{c=float32(1)
}
e= *_i32(a,uint32(l3))
f=2
*_i32(a,uint32(l3))=e+f
g=l2+e<<(uint(f)%32)
if uint64(b)<9223372036854775806{d=float32(1)
}else{d=float32(0)
}
*_f32(a,uint32(g))=d
*_f32(a,uint32(g+4))=c
return
}
func Fn29442(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a int32
var d,e float64
c=l1-240
a=l0
for{if base.B2i32(uint32(c)<=uint32(a))==0{d= *(*float64)(unsafe.Add(b,uint32(a+312)))
e= *(*float64)(unsafe.Add(b,uint32(a+296)))
*(*int64)(unsafe.Add(b,uint32(a+200)))=base.I64_extend_i32_u(base.F64_ge(d,float64(0.5))&base.F64_gt(d,e))
a=a+240
continue
}
break
break
}
if uint32(l0)<=uint32(c){*(*int64)(unsafe.Add(b,uint32(l1-40)))=0
}else{}
return
}
func Fn29539(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,a,e,h,b,f,g int32
d=0
a= *(*int32)(unsafe.Add(c,uint32(l0+l1<<2)+uint32(_consts[147])))
if 7<uint32((l1-1)&255){b=d
}else{e= *(*int32)(unsafe.Add(c,uint32(l0+l1&255<<2)+uint32(_consts[148])))
if e== -1{b=0
}else{h= *(*int32)(unsafe.Add(c,uint32(l0+e<<2)+uint32(_consts[149])))
b=h
}
}
if b!=a{f=a+1228
}else{f=d
}
if a!=0{g=f
}else{g=0
}
return g
}
func Fn29563(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){d:=m.M
var e,b,a,c,f int32
var g int64
_=g
if l11==0{goto a
}
if l12!=0{goto b
}
b=l10
c:a=8
c=b
d:if a<0{goto a
}
if int32(uint32(l11)>>(uint(a)%32))&1!=0{goto e
}
f:a=a-1
c=l10
goto d
a:return
b:e= *(*int32)(unsafe.Add(d,uint32(l1)+uint32(_consts[150])))
b=e
goto c
e:g=Fn29564(m,l0,l1,l2,l3,l4,l5,l6,l7,l8,a,l9,c)
d=m.M
f=m.ExcPending
if f==0{goto f
}
return
}
func Fn29623(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,f,g,h,i,c,d int32
e=l1
b=0
*_u16(a,uint32(l0)+130)=uint16(b)
f=255
*_u8(a,uint32(l0)+17)=uint8(f)
*_u8(a,uint32(l0)+16)=uint8(e)
*_i64(a,uint32(l0)+8)=0
g=int32(*_u16(a,uint32(l0)+155))
h=g&65359
*_u16(a,uint32(l0)+155)=uint16(h)
*_u16(a,uint32(l0)+2)=uint16(b)
*_u8(a,uint32(l0)+79)=uint8(b)
*_u8(a,uint32(l0)+64)=uint8(b)
i=256
*_u16(a,uint32(l0)+24)=uint16(i)
c=int32(*_u8(a,uint32(l2)+453))
if c!=4{d=c
}else{d=b
}
*_i32(a,uint32(l0)+20)=d*65537
return
}
func Fn29640(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int64,l4 int32)int32{d:=m.M
var a,b,c int32
var e float64
a=int32(*(*uint8)(unsafe.Add(d,uint32(l1)+uint32(_consts[151]))))
if l0!=4{goto a
}
switch l4-13{case 0,3:goto b
default:}
a:if l0<=0{goto c
}
b=l0<<5+a<<3+25572064
d:e= *(*float64)(unsafe.Add(d,uint32(b)))
if base.F64_lt(base.F64_convert_i64_s(l3),base.F64_mul(e,base.F64_convert_i64_s(l2)))!=0{c=1
goto e
}
c:c=0
e:return c
b:b=a<<3+25572224
goto d
}
func Fn29731(m*base.Module,l0 int32,l1 int64,l2 int32)int32{b:=m.M
var c,d,e,a,g,f,h int32
if l1==9223372036854775807{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[152])))
d=0
if d<c{goto b
}
e=d
c:a=0
d:if a==e{goto a
}
g= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[153])))
f=base.I32_rem_s(a+g,int32(8))
h= *(*int32)(unsafe.Add(b,uint32(l0+f*2120)+2112))
if h!=l2{a=a+1
goto d
}
return f
a:return-1
b:e=c
goto c
}
func Fn30060(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,g,h,d,i,j,e,k,l,f,n,o int32
c= *_i32(a,uint32(l0)+36)
b=l1&255*16843009
*_i32(a,uint32(c))=b
g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(g)+48)
d=c+h
*_i32(a,uint32(d))=b
i= *_i32(a,uint32(l0)+24)
j= *_i32(a,uint32(i)+48)
e=d+j
*_i32(a,uint32(e))=b
k= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(k)+48)
*_i32(a,uint32(e+l))=b
f= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(f)))
o=n&252|1
*_u8(a,uint32(f))=uint8(o)
return
}
func Fn30074(m*base.Module,l0 int32)int64{d:=m.M
var a,b int32
var e int64
var c,f float64
if uint32(l0)<=65535{a=base.I32_clz(l0)^31-7
e=int64(*(*uint32)(unsafe.Add(d,uint32(int32(uint32(l0)>>(uint(a)%32))<<2)+uint32(_consts[154]))))
b= -1
return base.I64_extend_i32_u(l0)*(base.I64_extend_i32_s(a)<<23+e)+base.I64_extend_i32_u(l0&int32(int64(b<<(uint(a)%32))^int64(b)))*12102203
}
c=base.F64_convert_i32_u(l0)
f=Fn37880(m,c)
d=m.M
return base.I64_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_mul(c,float64(1.2102203161561485e+07)),f),float64(0.5)))
}
func Fn30096(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,d,b,e,f,g,h,i,j,k int32
if 0<l2{a=l0-4
d=l2
b=l3
for{e= *(*int32)(unsafe.Add(c,uint32(a)))
f=4
g=a+f
h= *(*int32)(unsafe.Add(c,uint32(g)))
i= -16711936
j=16711935
*(*int32)(unsafe.Add(c,uint32(b)))=(h|16711680-e&i)&i|(h|65280-e&j)&j
k=d-1
if k!=0{a=g
d=k
b=b+f
continue
}
break
break
}
}else{}
return
}
func Fn30273(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,e,f,g,j,d,k,h int32
var l,n,i,o,p float32
b=l0
c=0
for{e=l2+c
l= *_f32(a,uint32(e))
f=l1+c
n= *_f32(a,uint32(f))
i=float32(16384.5)
g=16384
j=base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(l,n),i))-g
*_u16(a,uint32(b))=uint16(j)
d=4
o= *_f32(a,uint32(e+d))
p= *_f32(a,uint32(f+d))
k=base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(o,p),i))-g
*_u16(a,uint32(b+2))=uint16(k)
h=c+8
if h!=256{b=b+d
c=h
continue
}
break
break
}
return
}
func Fn30905(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e,l,f,g,h,i,n,j,k int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+448))
a= *(*int32)(unsafe.Add(b,uint32(l0)+452))
d= *(*int32)(unsafe.Add(b,uint32(l0)+456))
if 0<=l1{e=l1+l2+(d-a)
l=base.I32_rem_s(e,c)
f=e-l+a
if f<0{g=a
}else{g=f
}
return g
}
h=0
i=d+l2-(l1+a)
n=base.I32_rem_s(i,c)
j=n-(i+a)
if h<j{k=h-a
}else{k=j
}
return k
}
func Fn30906(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,e,j,f,g,b,k,h,i int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+452))
d= *(*int32)(unsafe.Add(c,uint32(l0)+456))
if 0<=l1{e=0
j= *(*int32)(unsafe.Add(c,uint32(l0)+448))
f=(l1+l2+d-a)&(e-j)+a
if f<e{g=a
}else{g=f
}
return g
}
b=0
k= *(*int32)(unsafe.Add(c,uint32(l0)+448))
h=b-(a+(l2+d-(l1+a))&(b-k))
if b<h{i=b-a
}else{i=h
}
return i
}
func Fn30999(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var k,a,f,b,c,d,g,h,i,j,l int32
k=m.G0
a=k-16
m.G0=a
f=4
if uint32(f)<=uint32(l1){b=f
}else{b=l1
}
if l1!=0{c=a
d=l2
g=b
for{h= *(*int32)(unsafe.Add(e,uint32(d)))
*(*int32)(unsafe.Add(e,uint32(c)))=(h+h>>31+32768)& -65536>>16
i=4
j=g-1
if j!=0{c=c+i
d=d+i
g=j
continue
}
break
break
}
}else{}
l=Fn30994(m,l0,b,a)
e=m.M
m.G0=a+16
return l
}
func Fn31019(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,e,f,i,c,d,g,h int32
a= *(*int32)(unsafe.Add(b,uint32(l1)))
if 254<uint32(a){goto a
}
e=255
if uint32(a)<=uint32(e){goto b
}
f=a
c:i= *(*int32)(unsafe.Add(b,uint32(l0)+16))
c=i+a<<1+2
d=a
d:g=int32(*(*uint16)(unsafe.Add(b,uint32(c))))
if g!=0{goto e
}
h=d+1
if f!=h{c=c+2
d=h
goto d
}
return 0
a:return 0
b:f=e
goto c
e: *(*int32)(unsafe.Add(b,uint32(l1)))=d+1
return g
}
func Fn31020(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,c,i,j,e,k,l,n,o,d,p int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+760)
i= *_i32(a,uint32(c)+1188)
if i==0{goto c
}
j= *_i32(a,uint32(c)+3080)
e= *_i32(a,uint32(j)+4)
if e==0{goto d
}
k= *_i32(a,uint32(b)+100)
l= *_i32(a,uint32(c)+20)
n=m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,k,l0,l,19783,0,b)
a=m.M
o=m.ExcPending
if o!=0{goto e
}
d=n
a:p=m.G0
m.G0=p+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:d=163
goto a
d:d=7
goto a
e:return 0
}
func Fn31025(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,i,d,j,t,u,k,g,e,f,l,n,h,o int32
var v,w,x,p,b,y,z,A,B,c,C int32
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
if l1==0{goto c
}
i= *(*int32)(unsafe.Add(a,_consts[155]))
if i==0{goto c
}
d=25728420
j=i
e:t=Fn37990(m,j,l1)
a=m.M
if t==0{goto f
}
k= *_i32(a,uint32(d+4))
if k!=0{d=d+8
j=k
goto e
}
c:g=0
g:if g!=0{c=g
goto a
}
e=0
if l0==e{c=e
goto a
}
f= *_i32(a,uint32(l0)+4)
if f==0{c=e
goto a
}
if f==0{goto h
}
l= *_i32(a,uint32(f)+16)
if l==0{goto i
}
n=f+20
h=n
j:o= *_i32(a,uint32(h))
v= *_i32(a,uint32(o))
w= *_i32(a,uint32(v)+8)
x=Fn37990(m,w,8482298)
a=m.M
if x==0{goto k
}
p=h+4
if uint32(p)<uint32(n+l<<2){h=p
goto j
}
b=0
b:if b==0{c=e
goto a
}
y= *_i32(a,uint32(b))
z= *_i32(a,uint32(y)+32)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
B=m.ExcPending
if B!=0{goto l
}
c=A
a:C=m.G0
m.G0=C+32
return c
d:base.Wasm_trap_unreachable()
for{}
f:u= *_i32(a,uint32(d))
g=u
goto g
h:b=0
goto b
i:b=0
goto b
k:b=o
goto b
l:return 0
}
func Fn31089(m*base.Module,l0 int32)int32{a:=m.M
var s,h,i,c,d,t,j,u,v,w,k,x,l,f,e,n int32
var o,g,p,q,y,z,b,A,B,r int32
s= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(l0)+16)
if uint32(s)<uint32(h+20){goto c
}
i= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(h))
d=int32(*_u8(a,uint32(c)))
if d!=255{goto d
}
v=int32(*_u8(a,uint32(c)+3))
w=int32(*_u8(a,uint32(c)+2))
k=8
x=int32(*_u8(a,uint32(c)+1))
l=16
b=((v|(w<<(uint(k)%32)|x<<(uint(l)%32)))<<(uint(k)%32)+32768)>>(uint(l)%32)
a:if uint32(b-17)<4294967281{goto e
}
*_u16(a,uint32(i)+172)=uint16(b)
*_u16(a,uint32(l0)+36)=uint16(b)
A= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(l0)+16)
r=int32(uint32(A-B)>>2)-4
*_u16(a,uint32(i)+174)=uint16(r)
*_u16(a,uint32(l0)+38)=uint16(r)
return 0
c:return 161
f:f=c+1
e= *_i32(a,uint32(l0)+8)
switch d-28{case 0:goto g
case 1:goto h
default:}
if uint32(d)<=246{goto i
}
q=base.B2i32(uint32(e)<uint32(f))|base.B2i32(uint32(c+2)<=uint32(e))
if uint32(d)<=250{goto j
}
if q==0{goto k
}
z=int32(*_u8(a,uint32(f)))
b=64148-(z|d<<8)
goto a
d:if d!=30{goto f
}
t= *_i32(a,uint32(l0)+8)
j=0
u=Fn31085(m,c,t,j,j)
a=m.M
b=u>>16
goto a
h:if uint32(c+5)<=uint32(e){goto b
}
if uint32(e)<uint32(f){goto b
}
b=0
goto a
g:if uint32(c+3)<=uint32(e){goto l
}
if!(uint32(e)<uint32(f)){b=0
goto a
}
l:n=int32(*_u16(a,uint32(c)+1))
o=8
b=base.I32_extend16_s(n<<(uint(o)%32)|int32(uint32(n)>>(uint(o)%32)))
goto a
b:g= *_i32(a,uint32(c)+1)
p=8
b=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(p)%32))^base.I32_rotr(g,p)
goto a
i:b=d-139
goto a
j:if q!=0{y=int32(*_u8(a,uint32(f)))
b=y|d<<8-63124
goto a
}
b=0
goto a
k:b=0
goto a
e:return 3
}
func Fn31156(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h,i,j,k int32
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0)+100)
b= *_i32(a,uint32(l0)+132)
if b!=0{goto d
}
e:j= *_i32(a,uint32(l0)+32)
Fn30730(m,c,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i64(a,uint32(l0)+28)=0
goto c
d:d= *_i32(a,uint32(b)+160)
if d!=0{goto f
}
g:g= *_i32(a,uint32(b)+168)
Fn30730(m,c,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+168)=0
Fn30730(m,c,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+132)=0
goto e
f:e= *_i32(a,uint32(l0)+104)
Fn30820(m,e,b+160)
a=m.M
f=m.ExcPending
if f==0{goto g
}
a:return
}
func Fn31179(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,k,g,h,l,i,n,j,o,c int32
d=0
b= *_i32(a,uint32(l0)+16)
e=int32(*_u16(a,uint32(b)+4))
f=int32(uint32(l1)>>8)-e
k=int32(*_u16(a,uint32(b)+6))
if uint32(k-e+1)<=uint32(f){c=d
}else{g=int32(*_u16(a,uint32(b)))
h=l1&255-g
l=int32(*_u16(a,uint32(b)+2))
i=l-g+1
if uint32(i)<=uint32(h){c=d
}else{n= *_i32(a,uint32(b)+12)
j=1
o=int32(*_u16(a,uint32(n+i*f<<(uint(j)%32)+h<<(uint(j)%32))))
c=o
}
}
return c
}
func Fn31267(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,h,i,j,k,c,l,d,n,o,e,f,p,q,g,r int32
var s,t int32
b=0
h=m.G0
i=m.G4
if h-i<65536{goto b
}
j=m.G0
m.G0=j-32
k= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(l0)+28)
l= *_i32(a,uint32(c)+12)
d= *_i32(a,uint32(l)+28)
if d!=0{goto c
}
e=b
d:f= *_i32(a,uint32(k)+28)
if f!=0{goto e
}
g=b
f:r=Fn31268(m,l0,e,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=m.G0
m.G0=t+32
return r
b:base.Wasm_trap_unreachable()
for{}
c:n=m.T0[d].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
o=m.ExcPending
if o==0{e=n
goto d
}
a:return 0
e:p=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=p
goto f
}
func Fn31336(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,b,f,g,i,j,k,l,n,o,h,p,q,c int32
d=3
if l2-l1<4{c=d
goto a
}
e=l1+4
b= *_i32(a,uint32(l1))
f=8
g=int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(f)%32))^base.I32_rotr(b,f)
if uint32(l2-e)<uint32(g){c=d
goto a
}
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+84)
k=int32(*_u8(a,uint32(l0)+18))
l= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(n)+28)
h=0
p=Fn31296(m,j,l3,l4,k,l,o,e,g,h,h)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c=p
a:return c
b:return 0
}
func Fn31475(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,g,h,i,j,k,b,c int32
d=Fn37990(m,l1,9089443)
a=m.M
if d==0{goto b
}
f=Fn37990(m,l1,8750367)
a=m.M
if f==0{goto c
}
h=Fn37990(m,l1,8424742)
a=m.M
if h==0{goto d
}
j=Fn37990(m,l1,8559698)
a=m.M
if j!=0{c=12
goto e
}
k=int32(*_u8(a,uint32(l0)+70))
b=k
a: *_i32(a,uint32(l2))=b
c=0
e:return c
b:e= *_i32(a,uint32(l0)+64)
b=e
goto a
c:g=int32(*_u8(a,uint32(l0)+68))
b=g
goto a
d:i=int32(*_u8(a,uint32(l0)+69))
b=i
goto a
}
func Fn31731(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,c,f,g,h,i,j,k,l,d int32
var n,o int64
e=m.G0
b=e-16
m.G0=b
c=l2+1
*_i32(a,uint32(b+12))=c
if 0^base.B2i32(c<l2)!=0{goto b
}
f= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+160)
n=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32)int64)(m,l0,l1,f,1,l3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+160)
o=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int64)(m,l0,l1,l2,1,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=base.I32_wrap_i64(n-o)
c:m.G0=b+16
return d
b: *_i32(a,uint32(l3))=1
d=0
goto c
a:return 0
}
func Fn31792(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var O,P,Q,u,R,S,v,T,U,w,f,g,x,y,b,e int32
var h,i,c,z,A,j,B,k,l,n,C,o,p,D,E,F int32
var G,q,H,d,r,I,J,K,L,s,V,W,X,Y,Z,t int32
var N,aa int32
O=m.G0
P=m.G4
if O-P<65536{goto c
}
Q=m.G0
m.G0=Q-32
u=0
R= *_i32(a,uint32(l2))
if u<R{t=u
goto a
}
S=25831280
v= *(*int32)(unsafe.Add(a,_consts[156]))
if v== -1{goto d
}
T=int32(*_i8(a,uint32(l0)+104))
U=int32(*_i8(a,uint32(l0)+105))
w=v
f=25831284
g=0
e:x=S+g*384
y=0
b=w
e=24
h=f
i=y
c=y
f:z=base.B2i32(31<b)<<2
A= *_i32(a,uint32(z+(x+i<<5)))
if A== -1{goto g
}
j=0
B=A
k=z+h
h:l=int32(*_i8(a,uint32(B+(l0+100))))
if l==0{d=e
r=c
goto b
}
if l<j{goto i
}
n=l
j:C= *_i32(a,uint32(k))
if C!= -1{j=n
B=C
k=k+4
goto h
}
o=n
k:if o<=c{d=e
r=c
goto b
}
if b<32{goto l
}
p=b&31
D=base.B2i32(p!=5)|base.B2i32(base.I32_extend8_s(T)<base.I32_extend8_s(U))
if D!=0{goto m
}
E=e
n:if D!=0{goto o
}
F=5
p:G=F
q=E
q:if G==q{goto r
}
H=c
s:d=q
r=H
b:I=i+1
J= *_i32(a,uint32(x+I<<5))
if J!= -1{b=J
e=d
h=h+32
i=I
c=r
goto f
}
K=g+1
L= *_i32(a,uint32(K*384)+uint32(_consts[156]))
if L!= -1{goto t
}
u:s=d
v:if s!=23{goto w
}
W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(W)+140)
Y=m.T0[X].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto x
}
t=Y
a:N=t
y:aa=m.G0
m.G0=aa+32
return N
c:base.Wasm_trap_unreachable()
for{}
d:s=24
goto v
g:o=0
goto k
i:n=j
goto j
l:G=b
q=b
goto q
m:E=p
goto n
o:F=p
goto p
r:H=o
goto s
t:if d==24{w=L
f=f+384
g=K
goto e
}
goto u
w:if s!=2{t=l1
goto a
}
V= *_i32(a,uint32(l0)+12)
N=V
goto y
x:return 0
}
func Fn31822(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,c,e,f,g,h,i,j,k int32
d=m.G0
b=d-16
m.G0=b
c=Fn34278(m,20)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c!=0{goto b
}
Fn32305(m,l0,l1,0,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c: *_i32(a,uint32(l0))=25836972
m.G0=b+16
return l0
a:return 0
b:f= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+12)=f
g=Fn31827(m,c,b+12,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn32305(m,l0,l1,g,l3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=j
goto c
}
func Fn31830(m*base.Module,l0 int32)int32{a:=m.M
var k,s,b,t,l,c,n,d,e,o,f,u,p,g,v,q int32
var i,r,h,j,w,x int32
var y int64
k=0
s=m.G0
b=s-32
m.G0=b
t=17
*_u8(a,uint32(l0)+10)=uint8(t)
*_u16(a,uint32(l0)+8)=uint16(k)
*_i32(a,uint32(l0)+4)=k
*_i32(a,uint32(l0))=25849780
*_i32(a,uint32(l0))=25837036
l=l0+12
c=0
a:n=int32(*_u16(a,uint32(c)+uint32(_consts[157])))
*_u16(a,uint32(l+c))=uint16(n)
if n!=0{c=c+2
goto a
}
d=l
e=b+28
o=6
b:f=int32(*_u16(a,uint32(d)))
if uint32(f)<=127{goto c
}
d:p=0
e: *_u8(a,uint32(e))=uint8(p)
g=int32(*_u16(a,uint32(d+2)))
if uint32(g)<=127{goto f
}
g:q=0
h: *_u8(a,uint32(e+1))=uint8(q)
i=2
r=o-i
if i<r{d=d+4
e=e+i
o=r
goto b
}
h=b+20
j=b+28
*_i32(a,uint32(h))=j
if j==0{goto i
}
w=Fn37997(m,j)
a=m.M
*_i32(a,uint32(h)+4)=w
j:y= *_i64(a,uint32(h))
*_i64(a,uint32(b)+8)=y
Fn32303(m,l0,b+8)
a=m.M
x=m.ExcPending
if x!=0{goto k
}
m.G0=b+32
return l0
c:u= *_i32(a,uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[158]))
if int32(uint32(u)>>(uint(f)%32))&1!=0{p=f
goto e
}
goto d
f:v= *_i32(a,uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[158]))
if int32(uint32(v)>>(uint(g)%32))&1!=0{q=g
goto h
}
goto g
i: *_i32(a,uint32(h)+4)=0
goto j
k:return 0
}
func Fn31869(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,d,j,e,k,l,n,o,p,q,r int32
var s int32
_,_=n,r
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
b=h-16
m.G0=b
c= *_i32(a,uint32(l0)+76)
if c!=0{goto c
}
d:e=0
*_i32(a,uint32(b)+12)=e
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+108)
n=m.T0[l].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,l1,b+12)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(p)+108)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1,l1,b+12)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
c:i=int32(*_u8(a,uint32(c)+140))
if l1!=0{goto e
}
d=0
f:j=i&239|d
*_u8(a,uint32(c)+140)=uint8(j)
goto d
e:d=16
goto f
a:return
}
func Fn31955(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,c,h,i,j,d,k,e,f,l int32
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l0)+112)
if c==0{goto a
}
h=int32(*_u8(a,uint32(c)+728))
if h==0{goto b
}
c:j=Fn35351(m,l1,2000000000)
a=m.M
d=Fn35350(m,0,j)
a=m.M
*_i32(a,uint32(l0)+80)=d
k= *_i32(a,uint32(l0)+84)
if d<k{goto d
}
e:e= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(e)+732)=l1
f=0
*_u8(a,uint32(e)+728)=uint8(f)
*_i32(a,uint32(b)+12)=f
Fn31908(m,l0,b+12)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
a:m.G0=b+16
return
b:i= *_i32(a,uint32(c)+732)
if l1==i{goto a
}
goto c
d: *_i32(a,uint32(l0)+84)=d
goto e
f:return
}
func Fn32066(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,r,s,t,u,b,c,v,h,w,x,i,j,d,y,z int32
var k,l,e,A,B,C,n,o,p,q,f int32
g=0
r= *_i32(a,uint32(l2))
if r<=g{goto h
}
i:s=Fn34415(m)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
u= *_i32(a,uint32(l2))
if 0<u{f=g
goto a
}
b=s
e:c=Fn34415(m)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
h=9844351
w=int32(*_u8(a,uint32(c)+4))
switch w{case 0:d=h
goto b
case 1:goto j
case 2:goto k
default:}
l:base.Wasm_trap_unreachable()
for{}
a:return f
h:switch l1{case 0:goto m
case 1:b=l0+40
goto e
default:}
*_i32(a,uint32(l2))=1
goto i
m:b=l0+4
goto e
d:return 0
n:if A==0{f=8476035
goto a
}
B=int32(*_u8(a,uint32(b)+4))
switch B{case 0:p=9844351
goto f
case 1:goto o
case 2:goto p
default:}
base.Wasm_trap_unreachable()
for{}
c:A=Fn37990(m,d,e)
a=m.M
goto n
q:e=b+19
goto c
b:y=int32(*_u8(a,uint32(b)+4))
switch y{case 0:e=h
goto c
case 1:goto q
case 2:goto r
default:goto l
}
j:d=c+19
goto b
k:x= *_i32(a,uint32(c)+28)
i= *_i32(a,uint32(x)+4)
if i!=0{goto s
}
j=9844351
t:d=j
goto b
s:j=i
goto t
r:z= *_i32(a,uint32(b)+28)
k= *_i32(a,uint32(z)+4)
if k!=0{goto u
}
l=9844351
v:e=l
goto c
u:l=k
goto v
g:f=q
goto a
f:q=p
goto g
o:p=b+19
goto f
p:C= *_i32(a,uint32(b)+28)
n= *_i32(a,uint32(C)+4)
if n!=0{goto w
}
o=9844351
x:q=o
goto g
w:o=n
goto x
}
func Fn32085(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,i,j,e,b,c,f,k,g int32
d= *_i32(a,uint32(l0)+128)
if d<=0{goto a
}
h= *_i32(a,uint32(l0)+124)
i= *_i32(a,uint32(l0)+84)
j=int32(*_u8(a,uint32(l0)))
if j!=0{goto b
}
e=l0+84
c:b=h+e
c=d-1
d:f=int32(*_u8(a,uint32(b)))
k=base.B2i32(l1&255==f)
if l1&255==f{goto e
}
g=1
if c!=0{b=b+g
c=c-g
goto d
}
e:return k
a:return 0
b:e=i
goto c
}
func Fn32113(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,f,g,b,h,c,i,j,k,l int32
d=Fn33572(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn34393(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=Fn31666(m,l0,d,f,l4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=1
*_u16(a,uint32(b)+248)=uint16(c)
*_i64(a,uint32(b)+240)=6794640561433
*_i64(a,uint32(b)+232)= -4420782155791597568
*_i32(a,uint32(b))=25842684
Fn31688(m,b,0,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn31688(m,b,1,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn31688(m,b,2,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn31688(m,b,5,l3)
a=m.M
l=m.ExcPending
if l==0{return b
}
a:return 0
}
func Fn32147(m*base.Module,l0 float64,l1 int32)int32{a:=m.M
var i,z,j,A,r,k,B,b,C,D,c,E,s,F,l,d int32
var G,t,H,e,f,I,u,J,n,g,K,v,L,h,w,x int32
var y,o,p int32
var q float64
i=0
z=m.G0
j=z-16
m.G0=j
A= *_i32(a,uint32(l1))
if i<A{p=i
}else{q=base.F64_floor(base.F64_div(l0,float64(8.64e+07)))
if base.F64_gt(q,float64(2.147483647e+09))|base.F64_lt(q,float64(-2.147483648e+09))!=0{*_i32(a,uint32(l1))=1
p=i
}else{r=base.I32_trunc_sat_f64_s(q)
k=0
B=m.G0
b=B-16
m.G0=b
*_i32(a,uint32(b)+12)=r
C= *_i32(a,uint32(l1))
if k<C{o=k
}else{D=Fn34595(m,r,719162,b+12)
a=m.M
if D!=0{*_i32(a,uint32(l1))=1
o=k
}else{c= *_i32(a,uint32(b)+12)
if 0<=c{E=base.I32_div_u_s(c,int32(146097))
l=E
}else{s= -1
F=base.I32_div_u_s(c^s,int32(146097))
l=F^s
}
d=l*-146097+c
if 0<=d{G=base.I32_div_u_s(d,int32(36524))
e=G
}else{t= -1
H=base.I32_div_u_s(d^t,int32(36524))
e=H^t
}
f=e*-36524+d
if 0<=f{I=base.I32_div_u_s(f,int32(1461))
n=I
}else{u= -1
J=base.I32_div_u_s(f^u,int32(1461))
n=J^u
}
g=n*-1461+f
if 0<=g{K=base.I32_div_u_s(g,int32(365))
h=K
}else{v= -1
L=base.I32_div_u_s(g^v,int32(365))
h=L^v
}
w=4
x=base.B2i32(e!=w)&base.B2i32(h!=w)
if x!=0{y=h*65171+g+1
}else{y=366
}
*_u16(a,uint32(j+14))=uint16(y)
o=e*100+l*400+n<<2+h+x
}
}
m.G0=b+16
p=o
}
}
m.G0=j+16
return p
}
func Fn32300(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,c,j int32
b=int32(*_i8(a,uint32(l0)+10))
if b== -1{return 9844351
}
d= *_i32(a,uint32(l0)+4)
if d!=0{e= *_i32(a,uint32(d)+52)
if e!=0{f=e
}else{f=9844351
}
return f
}
g= -1
if b<0{c=g
}else{h=int32(*_i16(a,uint32(l0)+8))
if h<0{c=g
}else{i= *_i32(a,uint32(b<<2)+uint32(_consts[159]))
c=i+h
}
}
j= *_i32(a,uint32(c<<2)+uint32(_consts[160]))
return j
}
func Fn32410(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,l,b,n,e,f,g,h,i,j,k,c int32
d=0
l=m.G0
b=l-16
m.G0=b
n= *_i32(a,uint32(l0)+12)
if n==d{c=d
}else{e= *_i32(a,uint32(l0)+8)
f=e+l1
*_i32(a,uint32(l0+8))=f
g= *_i32(a,uint32(l0)+32)
h=g+l1
*_i32(a,uint32(l0+32))=h
if(base.B2i32(l1<0)^base.B2i32(f<e)|(base.B2i32(l1<0)^base.B2i32(h<g)))&255!=0{c=1
}else{i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+12)
k=i+j
*_i32(a,uint32(b+12))=k
c=base.B2i32(base.B2i32(j<0)^base.B2i32(k<i)!=0)
}
}
m.G0=b+16
return c
}
func Fn32460(m*base.Module,l0 int32){a:=m.M
var c,f,g,d,h,j,b,k,l,n,o,p,e,i,q,r int32
var s int32
c=0
f= *_i32(a,uint32(l0))
if c<f{goto c
}
d:q=int32(*_u8(a,uint32(l0)+12))
if q!=0{goto e
}
a:return
c:g=f
d=c
h=c
f:j= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(j+d))
if b!=0{goto g
}
e=g
h:i=h+1
if i<e{g=e
d=d+4
h=i
goto f
}
goto d
g:k=int32(*_u8(a,uint32(b)+8))
if k!=0{goto i
}
j:Fn33742(m,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p= *_i32(a,uint32(l0))
e=p
goto h
i:l= *_i32(a,uint32(b))
Fn34280(m,l)
a=m.M
n=m.ExcPending
if n==0{goto j
}
b:return
e:r= *_i32(a,uint32(l0)+4)
Fn34280(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
goto a
goto a
}
func Fn32549(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,e,f,g,a,k,c,h,l,i,n,j int32
if l1&512!=0{d=196
}else{d=68
}
if l1&256!=0{e=4
}else{e=d
}
f=768
if l1&f==f{g=132
}else{g=e
}
a=l0+g
k= *(*int32)(unsafe.Add(b,uint32(a)+8))
c=int32(*(*int16)(unsafe.Add(b,uint32(a)+4)))
if c<0{h=k
}else{h=c>>5
}
if uint32(l2)<uint32(h){l= *(*int32)(unsafe.Add(b,uint32(a)+16))
if c&2!=0{i=a+6
}else{i=l
}
n=int32(*(*uint16)(unsafe.Add(b,uint32(l2<<1+i))))
j=n
}else{j=65535
}
return j
}
func Fn32684(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,c,b int32
switch l0{case 0,3:goto d
case 1,4:goto e
case 2:b=0
goto c
case 5,6:goto f
case 7,8:goto g
default:}
a:base.Wasm_trap_unreachable()
for{}
c:return b
b:c=int32(*(*uint8)(unsafe.Add(d,uint32(a+l1))))
b=c
goto c
g:if 4<=uint32(l1){goto a
}
a=25859088
goto b
f:if 4<=uint32(l1){goto a
}
a=25859084
goto b
e:if 4<=uint32(l1){goto a
}
a=25859080
goto b
d:if 4<=uint32(l1){goto a
}
a=25859076
goto b
}
func Fn32773(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l3))
if f<=0{goto b
}
c:m.G0=b+16
return
a:base.Wasm_trap_unreachable()
for{}
b: *_i64(a,uint32(b)+8)= -4294967296
*_i32(a,uint32(b)+4)=25935596
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+80)
m.T0[h].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,b+4)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
j= *_i32(a,uint32(b)+8)
if j==0{goto e
}
f:goto c
d:return
e: *_i32(a,uint32(l3))=3
goto f
}
func Fn32812(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,k,c,l,n,o,d,p,b,e,q,r,s int32
var f,t int32
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
m.G0=i-32
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(j)+28)
c=m.T0[k].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+32)
d=m.T0[o].(func(*base.Module,int32)int32)(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if c!=d{goto d
}
b:t=m.G0
m.G0=t+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:b=c
e:e= *_i32(a,uint32(b))
q= *_i32(a,uint32(e))
r= *_i32(a,uint32(q)+20)
m.T0[r].(func(*base.Module,int32,int32))(m,e,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=b+4
if f!=d{b=f
goto e
}
goto b
goto b
}
func Fn32971(m*base.Module,l0 float64)int64{var b,a,c float64
var d int32
var e,f,g int64
if 9218868437227405312<uint64(base.I64_reinterpret_f64(l0)&9223372036854775807){g=0
}else{b=float64(-1.8014398509481984e+16)
if base.F64_lt(l0,b)!=0{a=b
}else{if base.F64_gt(l0,float64(1.8014398509481984e+16))==0{a=l0
}else{a=float64(1.8014398509481984e+16)
}
}
d=base.F64_lt(a,float64(0))
if d!=0{c=base.F64_neg(a)
}else{c=a
}
e=base.I64_trunc_sat_f64_s(base.F64_floor(c))
if d!=0{f=0-e
}else{f=e
}
g=f
}
return g
}
func Fn33088(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o,p,q,r int32
_,_,_=i,k,n
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25874028
b= *_i32(a,uint32(l0)+212)
if b!=0{goto c
}
d:i=Fn33098(m,l0+224)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn34476(m,l0+112)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn34397(m,l0+76)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn32061(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=m.G0
m.G0=r+32
return p
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto d
}
a:return 0
}
func Fn33105(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,c,g,h,i,b,j,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25874252
c= *_i32(a,uint32(l0)+4)
if c!=0{goto d
}
e:b= *_i32(a,uint32(l0)+8)
if b!=0{goto f
}
g:o=m.G0
m.G0=o+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(c))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,c)
a=m.M
i=m.ExcPending
if i==0{goto e
}
a:return 0
f:j=int32(*_u8(a,uint32(b)+8))
if j!=0{goto h
}
b:Fn33742(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto g
h:k= *_i32(a,uint32(b))
Fn34280(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
goto b
}
func Fn33124(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25874328
b= *_i32(a,uint32(l0)+16)
if b!=0{goto d
}
e: *_i32(a,uint32(l0)+16)=0
c= *_i32(a,uint32(l0)+28)
if c!=0{goto f
}
a:Fn33742(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o=m.G0
m.G0=o+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto e
}
b:return
f:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
goto a
}
func Fn33127(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25874344
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e: *_i32(a,uint32(l0)+4)=0
c= *_i32(a,uint32(l0)+8)
if c!=0{goto f
}
a:Fn33742(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o=m.G0
m.G0=o+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto e
}
b:return
f:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
goto a
}
func Fn33153(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,b int32
c= *_i32(a,uint32(l3))
if c<=0{goto a
}
b:return
a:d= *_i32(a,uint32(l0)+16)
b=d& -13
switch l1+1{case 0:goto c
default:case 21:goto d
case 22:goto e
}
*_i32(a,uint32(l3))=1
goto b
c: *_i32(a,uint32(l0)+16)=b|l2&12
return
d: *_i32(a,uint32(l0)+16)=b|4
return
e: *_i32(a,uint32(l0)+16)=b
return
}
func Fn33167(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,e,f,g,h,i,j,k,l,d,n,a int32
c=0
e=int32(*(*uint16)(unsafe.Add(b,uint32(l3))))
if uint32(e)<20{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+4)))
if f!=0{a=c
}else{g=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+5)))
if g!=0{a=c
}else{h=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+8)))
if h!=85{a=c
}else{i=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+9)))
if i!=67{a=c
}else{j=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+10)))
if j!=111{a=c
}else{k=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+11)))
if k!=108{a=c
}else{l=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+12)))
if l!=5{a=c
}else{d=1
if l0==0{a=d
}else{n= *(*int32)(unsafe.Add(b,uint32(l3)+16))
*(*int32)(unsafe.Add(b,uint32(l0)))=n
a=d
}
}
}
}
}
}
}
}
}
return a
}
func Fn33238(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,f,g,h,e,i,j,k,l,n,b int32
_=k
c=1
if l3== -1{b=c
goto b
}
if l3==192{b=c
goto b
}
d=Fn33239(m,l0,l3)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+16)
e=l0+264
Fn35852(m,h,l1,l2,d,e)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d&207==199{goto d
}
c:n= *_i32(a,uint32(e))
b=base.B2i32(n<=0)
b:return b
a:return 0
d:j= *_i32(a,uint32(l0)+4)
k=Fn35404(m,j+84,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto c
goto c
}
func Fn33244(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,b,h,d,c,e,i,j,k,l,n,o,p,f int32
_=o
g=m.G0
b=g+ -64
m.G0=b
h= *_i32(a,uint32(l1)+8)
d=int32(*_i16(a,uint32(l1)+4))
if d<0{goto b
}
c=d>>5
c:if c==0{goto d
}
Fn35501(m,b,l1,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn33243(m,l0,b,c,l3,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn35521(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=l
e:m.G0=b- -64
return f
b:c=h
goto c
d:e=0
i=Fn33243(m,l0,l2,e,l3,e)
a=m.M
j=m.ExcPending
if j==0{f=i
goto e
}
a:return 0
}
func Fn33266(m*base.Module,l0 int32,l1 int32)int64{e:=m.M
var c,f,a int64
var g,b,d int32
c=4311744768
if l1&254==0{a=c
}else{if uint32(int32(uint32(l1)>>8)&254-70)<4294967232{a=c
}else{g= *(*int32)(unsafe.Add(e,uint32(l0)+4))
b=l1-1077937696
d=8
f= *(*int64)(unsafe.Add(e,uint32(g+int32(uint32(b)>>(uint(d)%32))&8323072+int32(uint32(b)>>7)&65024+int32(uint32(b)>>5)&504)))
a=f|base.I64_extend_i32_u(l1<<(uint(d)%32)&49152)
}
}
return a
}
func Fn33267(m*base.Module,l0 int32,l1 int64)int64{d:=m.M
var e,b int32
var a,f,c int64
if 3221225472<=uint32(base.I32_wrap_i64(l1)-1174405120){e= *(*int32)(unsafe.Add(d,uint32(l0)+4))
a=l1-4629700417037541376
b=3
f= *(*int64)(unsafe.Add(d,uint32(e+base.I32_wrap_i64(int64(uint64(a)>>43))&1040384<<(uint(b)%32)+base.I32_wrap_i64(int64(uint64(a)>>42))&8128<<(uint(b)%32)+int32(uint32(base.I32_wrap_i64(a))>>21)&504)))
c=f|l1&49152
}else{c=4311744768
}
return c
}
func Fn33336(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n,o,p int32
_=n
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25880248
b= *_i32(a,uint32(l0)+84)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+88)
if c!=0{goto f
}
a:n=Fn35521(m,l0+8)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
p=m.G0
m.G0=p+32
return l0
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto e
}
b:return 0
f:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
goto a
}
func Fn33459(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,g,h,d,i,j,e,f,k,l,b int32
c=0
switch l2{case 0:goto c
case 1:goto d
default:b=c
}
a:return b
b:k= *_i32(a,uint32(f+l0))
*_i32(a,uint32(l1))=k
l= *_i32(a,uint32(l0+e))
b=l
goto a
d:if 4<=uint32(l3){b=c
goto a
}
d=l3<<1
i=int32(*_u16(a,uint32(d)+uint32(_consts[163])))
j=int32(*_u16(a,uint32(d)+uint32(_consts[164])))
e=i
f=j
goto b
c:if 4<=uint32(l3){b=c
goto a
}
g=int32(*_u8(a,uint32(l3)+uint32(_consts[161])))
h=int32(*_u8(a,uint32(l3)+uint32(_consts[162])))
e=g
f=h
goto b
}
func Fn33513(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,b,s,e,l,f,B,c,g,C,n,D,t,u,o,E int32
var p,h,F,v,w,G,x,H,q,i,y,I,z,J,K,d int32
var L,r,j,A int32
_,_=G,L
k=0
if l3<=k{goto d
}
b=l2
s= -1
e=k
l=k
e:f=0
B=m.G0
c=B-16
m.G0=c
*_i32(a,uint32(c)+12)=f
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=f
g=int32(*_i16(a,uint32(l0)+4))
if g&17!=0{n=f
goto b
}
if g&2!=0{n=l0+6
goto b
}
C= *_i32(a,uint32(l0)+16)
n=C
b:D= *_i32(a,uint32(l0)+8)
if g<0{goto f
}
t=g>>5
g:u=int32(*_u16(a,uint32(b)+4))
o=base.I32_extend16_s(u)
if u&17!=0{p=f
goto c
}
if o&2!=0{goto h
}
E= *_i32(a,uint32(b)+16)
p=E
c:h=0
F= *_i32(a,uint32(b)+8)
if o<h{goto i
}
v=o>>5
j:w=0
G=Fn35747(m,n+l1<<1,t-l1,p,v,w,c+8,c+4,c+12)
a=m.M
x= *_i32(a,uint32(c)+4)
H= *_i32(a,uint32(b)+8)
q=int32(*_i16(a,uint32(b)+4))
if q<w{goto k
}
i=q>>5
l:if x!=i{goto m
}
n:K= *_i32(a,uint32(c)+8)
d=K
a:m.G0=c+16
L=base.B2i32(e<d)
if e<d{goto o
}
r=e
p:if e<d{goto q
}
j=s
r:A=l+1
if l3!=A{b=b- -64
s=j
e=r
l=A
goto e
}
if!(j<0){*_i32(a,uint32(l4))=j
return l1+r
}
d:return 0-l1
f:t=D
goto g
h:p=b+6
goto c
i:v=F
goto j
k:i=H
goto l
m:if i==0{d=h
goto a
}
y=i-1
if x!=y{d=h
goto a
}
I= *_i32(a,uint32(b)+16)
if q&2!=0{goto s
}
z=I
t:J=int32(*_u16(a,uint32(y<<1+z)))
if J!=46{d=h
goto a
}
goto n
s:z=b+6
goto t
o:r=d
goto p
q:j=l
goto r
}
func Fn33706(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,f,d,g,h,i,j,k int32
_,_=h,j
*_i32(a,uint32(l0))=25886648
b= *_i32(a,uint32(l0)+40)
if b!=0{goto b
}
c:c= *_i32(a,uint32(l0)+48)
if c!=0{goto d
}
e:d= *_i32(a,uint32(l0)+44)
if d!=0{goto f
}
g:h=Fn33685(m,l0+56)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn34397(m,l0+4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return l0
b:Fn35641(m,b)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+40)=0
goto c
}
a:return 0
d:Fn35245(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+48)=0
goto e
f:Fn35245(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
goto g
}
func Fn33707(m*base.Module,l0 int32){a:=m.M
var b,e,c,f,d,g,h,i,j,k,l int32
_,_=h,j
*_i32(a,uint32(l0))=25886648
b= *_i32(a,uint32(l0)+40)
if b!=0{goto b
}
c:c= *_i32(a,uint32(l0)+48)
if c!=0{goto d
}
e:d= *_i32(a,uint32(l0)+44)
if d!=0{goto f
}
g:h=Fn33685(m,l0+56)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn34397(m,l0+4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn33742(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
b:Fn35641(m,b)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+40)=0
goto c
}
a:return
d:Fn35245(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+48)=0
goto e
f:Fn35245(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
goto g
}
func Fn33728(m*base.Module,l0 int32){a:=m.M
var d,h,b,i,c,e,j,k,f,l,n,g,o,p int32
*_i32(a,uint32(l0))=25886808
d= *_i32(a,uint32(l0)+4)
if d!=0{goto b
}
c:b= *_i32(a,uint32(l0)+8)
if b!=0{goto d
}
e:Fn33742(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
b:Fn34280(m,d)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return
d:i= *_i32(a,uint32(l0)+12)
if 0<i{goto f
}
g=b
g:Fn34280(m,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto e
f:c=b
e=0
h:j= *_i32(a,uint32(c))
Fn34280(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
f=e+1
l= *_i32(a,uint32(l0)+12)
if f<l{c=c+4
e=f
goto h
}
n= *_i32(a,uint32(l0)+8)
g=n
goto g
}
func Fn33770(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,b,e,f,c,g int32
_=e
d=m.G0
b=d-16
m.G0=b
*_i32(a,uint32(l0))=25887556
e=Fn35514(m,l0+4,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+72)=l3
*_i32(a,uint32(l0)+68)=l2
c=0
*_i32(a,uint32(l0)+84)=c
*_i32(a,uint32(l0)+76)=l6
*_i32(a,uint32(l0))=25887716
*_i32(a,uint32(b)+12)=c
Fn33771(m,l0,l4,l5,b+12)
a=m.M
g=m.ExcPending
if g==0{m.G0=b+16
return l0
}
a:return 0
}
func Fn33845(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,B,f,o,p,q,g,r,s,h,b,i,c,t int32
var j,u,v,d,e,w,x,C,y,z,A int32
k= *_i32(a,uint32(l0))
if k!=0{goto b
}
c: *_i32(a,uint32(l2))=5
A=0
d:return A
b:l= *_i32(a,uint32(l1)+4)
n= *_i32(a,uint32(l1))
B= *_i32(a,uint32(l0)+4)
f=B
o=k
e:p= *_i32(a,uint32(f))
q= *_i32(a,uint32(p)+4)
if q!=0{goto f
}
g=9844351
g:if l==0{goto h
}
r=int32(*_u8(a,uint32(g)))
if r==0{goto i
}
s=1
h=g+s
b=n
i=l-s
c=r
j:t=int32(*_u8(a,uint32(b)))
if c!=t{d=b
e=c
goto a
}
if t==0{d=b
e=c
goto a
}
if i==0{d=b
e=c
goto a
}
j=1
u=b+j
v=int32(*_u8(a,uint32(h)))
if v!=0{h=h+j
b=u
i=i-j
c=v
goto j
}
d=u
e=0
a:w=d
x=e
k:C=int32(*_u8(a,uint32(w)))
y=x-C
l:if y==0{A=p
goto d
}
z=o-1
if z!=0{f=f+4
o=z
goto e
}
goto c
f:g=q
goto g
h:y=0
goto l
i:w=n
x=0
goto k
}
func Fn33895(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,b int32
c=1
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l0))
if d&e!=0{b=c
}else{f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l0)+4)
if f&g!=0{b=c
}else{h= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(l0)+8)
if h&i!=0{b=c
}else{j= *_i32(a,uint32(l1)+12)
k= *_i32(a,uint32(l0)+12)
if j&k!=0{b=c
}else{l= *_i32(a,uint32(l1)+16)
n= *_i32(a,uint32(l0)+16)
if l&n!=0{b=c
}else{o= *_i32(a,uint32(l1)+20)
p= *_i32(a,uint32(l0)+20)
if o&p!=0{b=c
}else{q= *_i32(a,uint32(l1)+24)
r= *_i32(a,uint32(l0)+24)
b=base.B2i32(q&r!=0)
}
}
}
}
}
}
return b
}
func Fn33907(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,e,f,g,h,i,j,k,l,d,n,a int32
c=0
e=int32(*(*uint16)(unsafe.Add(b,uint32(l3))))
if uint32(e)<20{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+4)))
if f!=0{a=c
}else{g=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+5)))
if g!=0{a=c
}else{h=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+8)))
if h!=67{a=c
}else{i=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+9)))
if i!=102{a=c
}else{j=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+10)))
if j!=117{a=c
}else{k=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+11)))
if k!=32{a=c
}else{l=int32(*(*uint8)(unsafe.Add(b,uint32(l3)+12)))
if l!=2{a=c
}else{d=1
if l0==0{a=d
}else{n= *(*int32)(unsafe.Add(b,uint32(l3)+16))
*(*int32)(unsafe.Add(b,uint32(l0)))=n
a=d
}
}
}
}
}
}
}
}
}
return a
}
func Fn33990(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,h,i,j,b,k,l,n,o,p int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+4)
Fn35879(m,f,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l2))
if h<=0{goto c
}
d:p=m.G0
m.G0=p+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c:i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(i)+8)
b=m.T0[j].(func(*base.Module,int32)int32)(m,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(l0)+1040)
if l<b{goto e
}
f:n= *_i32(a,uint32(l0)+8)
Fn34280(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
goto d
e: *_i32(a,uint32(l0)+1040)=b
goto f
}
func Fn34038(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,c,h,i,j,k,l int32
var n int64
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=Fn34278(m,20)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
d:l=m.G0
m.G0=l+32
return b
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c: *_i32(a,uint32(b)+4)=25890764
*_i32(a,uint32(b))=25890712
c= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(c))
i= *_i32(a,uint32(h)+12)
j=m.T0[i].(func(*base.Module,int32)int32)(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+8)=j
n= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(b)+12)=n
goto d
}
func Fn34049(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0)+4)=25890900
*_i32(a,uint32(l0))=25890852
b= *_i32(a,uint32(l0)+8)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+12)
if c!=0{goto e
}
a:n=m.G0
m.G0=n+32
return l0
b:base.Wasm_trap_unreachable()
for{}
c:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto d
}
f:return 0
e:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto f
}
goto a
goto a
}
func Fn34051(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0)+4)=25890900
*_i32(a,uint32(l0))=25890852
b= *_i32(a,uint32(l0)+8)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+12)
if c!=0{goto f
}
a:Fn33742(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o=m.G0
m.G0=o+32
return
c:base.Wasm_trap_unreachable()
for{}
d:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto e
}
b:return
f:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+4)
m.T0[k].(func(*base.Module,int32))(m,c)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
goto a
goto a
}
func Fn34054(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,b,h,i,c,j,k,l,n,o,d,p,q,r int32
var s,t int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+20)
c=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+8)
n=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,l1,l2,l3,l4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(d))
q= *_i32(a,uint32(p)+16)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,l1,l2,l2+n)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=m.G0
m.G0=t+32
return r-l2
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,g,b,h,i,c,j,k,l,n,o,d,p,q,r int32
var s,t int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+20)
c=m.T0[i].(func(*base.Module,int32)int32)(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+8)
n=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,l1,l2,l3,l4)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(d))
q= *_i32(a,uint32(p)+16)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,l1,l2,l2+n)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=m.G0
m.G0=t+32
return r-l2
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34100(m*base.Module,l0 int32)int32{a:=m.M
var i,c,e,j,b,k,f,l,d,g,h,n,o,p,q,r int32
_=p
i=m.G0
c=i-80
m.G0=c
e=Fn34278(m,76)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if e!=0{goto b
}
c:m.G0=c+80
return e
a:return 0
b: *_i32(a,uint32(c)+12)=25891660
b=c+16
k=8
*_u16(a,uint32(b)+4)=uint16(k)
*_i32(a,uint32(b))=26254004
f= *_i32(a,uint32(c+12))
if f==0{goto d
}
d=Fn35766(m,f)
a=m.M
g=int32(*_u16(a,uint32(b)+4))
if d<=1023{goto e
}
*_i32(a,uint32(b)+8)=d
h=g| -32
f: *_i32(a,uint32(b)+16)=f
*_u16(a,uint32(b)+4)=uint16(h)
*_i32(a,uint32(b)+12)=d+1
g:n=Fn34166(m,e,b,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35521(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=r
*_i32(a,uint32(n))=25891688
goto c
d:l=2
*_u16(a,uint32(b)+4)=uint16(l)
goto g
e:h=g&31|d<<5
goto f
}
func Fn34123(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,g,h,b,i,j,k,c,l,n,o,p,q,r int32
_=g
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25892712
g=Fn35521(m,l0+84)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b= *_i32(a,uint32(l0)+80)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+76)
if c!=0{goto f
}
b:p=Fn34167(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=m.G0
m.G0=r+32
return p
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+4)
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto e
f:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+4)
m.T0[n].(func(*base.Module,int32))(m,c)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
goto b
}
func Fn34130(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,c,e,j,b,k,f,l,d,g,h,n,o,p,q,r int32
_=p
i=m.G0
c=i-80
m.G0=c
e=Fn34278(m,76)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if e!=0{goto b
}
c:m.G0=c+80
return e
a:return 0
b: *_i32(a,uint32(c)+12)=25892832
b=c+16
k=8
*_u16(a,uint32(b)+4)=uint16(k)
*_i32(a,uint32(b))=26254004
f= *_i32(a,uint32(c+12))
if f==0{goto d
}
d=Fn35766(m,f)
a=m.M
g=int32(*_u16(a,uint32(b)+4))
if d<=1023{goto e
}
*_i32(a,uint32(b)+8)=d
h=g| -32
f: *_i32(a,uint32(b)+16)=f
*_u16(a,uint32(b)+4)=uint16(h)
*_i32(a,uint32(b)+12)=d+1
g:n=Fn34166(m,e,b,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35521(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+8)=r
*_i32(a,uint32(n))=25892888
goto c
d:l=2
*_u16(a,uint32(b)+4)=uint16(l)
goto g
e:h=g&31|d<<5
goto f
}
func Fn34148(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,b,g int32
var h,i,j,k int64
c=Fn34278(m,80)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c!=0{goto b
}
c:return c
a:return 0
b:d=Fn34166(m,c,l0,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(d))=25893512
b=Fn34278(m,30)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e: *_i32(a,uint32(d)+76)=b
goto c
d:h= *(*int64)(unsafe.Add(a,_consts[165]))
*_i64(a,uint32(b)+22)=h
i= *(*int64)(unsafe.Add(a,_consts[166]))
*_i64(a,uint32(b)+16)=i
j= *(*int64)(unsafe.Add(a,_consts[167]))
*_i64(a,uint32(b)+8)=j
k= *(*int64)(unsafe.Add(a,_consts[168]))
*_i64(a,uint32(b))=k
goto e
}
func Fn34225(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,f,b,e,g,h,i,j,c int32
d=0
f=m.G0
b=f-16
m.G0=b
if base.B2i32(l1<=l4)&base.B2i32(d<l1)==d{goto b
}
*_i32(a,uint32(b)+12)=0
g= *_i32(a,uint32(l0)+4)
h=Fn34275(m,g,l1,l2,l5,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
j= *_i32(a,uint32(b)+12)
if j<=0{c=h
goto a
}
*_i32(a,uint32(l5))=l4
c=l3
a:m.G0=b+16
return c
b:e=0
*_i32(a,uint32(l5))=e
c=e
goto a
c:return 0
}
func Fn34277(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var z,c,b,n,A,o,d,B,j,C,D,E,F,G,k,e int32
var H,p,q,r,s,t,f,g,u,h,I,v,i,J,w,l int32
var x,K,y,L,N int32
z= *_i32(a,uint32(l3))
if 0<z{goto a
}
c=l1
b=l2
e:if b<0{goto f
}
if b==0{goto g
}
A=int32(*_u16(a,uint32(c)))
o=b-1
d=A
h:if uint32(d)<=127{goto i
}
j:j=0
b:if j==0{goto k
}
C= *_i32(a,uint32(l0)+52)
D=Fn34269(m,l0,l2+C+1,0,l3)
a=m.M
E=m.ExcPending
if E!=0{goto l
}
if D==0{goto a
}
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+52)
k=F+G
if l2<=0{goto c
}
if l2&1!=0{goto m
}
r=l1
s=k
t=l2
n:if l2==1{goto c
}
f=r
g=s
u=t+2
o:h=int32(*_u16(a,uint32(f)))
if uint32(h)<=127{goto p
}
q:v=0
r: *_u8(a,uint32(g))=uint8(v)
i=int32(*_u16(a,uint32(f+2)))
if uint32(i)<=127{goto s
}
d:w=0
t: *_u8(a,uint32(g+1))=uint8(w)
l=2
x=u-l
if l<x{f=f+4
g=g+l
u=x
goto o
}
c:K= *_i32(a,uint32(l0)+52)
y=K+l2
*_i32(a,uint32(l0)+52)=y
L= *_i32(a,uint32(l0))
N=0
*_u8(a,uint32(L+y))=uint8(N)
a:return
f:n=int32(*_u16(a,uint32(c)))
if n!=0{o=b
d=n
goto h
}
j=1
goto b
g:j=1
goto b
i:B= *_i32(a,uint32(int32(uint32(d)>>3)&8188)+uint32(_consts[158]))
if int32(uint32(B)>>(uint(d)%32))&1!=0{c=c+2
b=o
goto e
}
goto j
k: *_i32(a,uint32(l3))=26
return
l:return
m:e=int32(*_u16(a,uint32(l1)))
if uint32(e)<=127{goto u
}
v:p=0
w: *_u8(a,uint32(k))=uint8(p)
q=1
r=l1+2
s=k+q
t=l2-q
goto n
u:H= *_i32(a,uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[158]))
if int32(uint32(H)>>(uint(e)%32))&1!=0{p=e
goto w
}
goto v
p:I= *_i32(a,uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[158]))
if int32(uint32(I)>>(uint(h)%32))&1!=0{v=h
goto r
}
goto q
s:J= *_i32(a,uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[158]))
if int32(uint32(J)>>(uint(i)%32))&1!=0{w=i
goto t
}
goto d
goto d
}
func Fn34347(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,g,c,h,i,j,k,l,f,n,o,p,q,r,s int32
var d int32
e=0
b= *_i32(a,uint32(l0))
g= *_i32(a,uint32(b))
c= *_i32(a,uint32(l1))
h= *_i32(a,uint32(c))
i=Fn37990(m,g,h)
a=m.M
if i!=0{d=e
goto a
}
j= *_i32(a,uint32(b)+4)
k= *_i32(a,uint32(c)+4)
l=Fn37990(m,j,k)
a=m.M
if l!=0{d=e
goto a
}
f= *_i32(a,uint32(b)+16)
n= *_i32(a,uint32(c)+16)
if f!=n{d=e
goto a
}
if f<=0{goto c
}
b:r= *_i32(a,uint32(b)+20)
s= *_i32(a,uint32(c)+20)
d=base.B2i32(r==s)
a:return d
c:o= *_i32(a,uint32(b)+8)
p= *_i32(a,uint32(c)+8)
q=Fn37990(m,o,p)
a=m.M
if q!=0{d=e
goto a
}
goto b
goto b
}
func Fn34404(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,c,f,g int32
var h,i,j,k int64
if l0==l1{goto a
}
b=l0+4
Fn34395(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
e=0
*_u8(a,uint32(b))=uint8(e)
c=l1+4
f=int32(*_u8(a,uint32(c)))
switch f{case 0:goto a
case 1:goto c
case 2:goto d
default:}
base.Wasm_trap_unreachable()
for{}
a:return
b:return
c:h= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=h
i= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=i
j= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=j
k= *_i64(a,uint32(c))
*_i64(a,uint32(b))=k
goto a
d:Fn34388(m,b,c)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return
}
func Fn34730(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,g,b,c,h,i,j,k,l,d,n int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
if l2==0{goto a
}
b=l2
c:c= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(c))
if 0<h{goto a
}
i=int32(*_u8(a,uint32(b)+105))
if i!=0{goto d
}
k= *_i32(a,uint32(b)+8)
Fn34730(m,l0,l1,k)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
d= *_i32(a,uint32(b)+12)
if d!=0{b=d
goto c
}
a:n=m.G0
m.G0=n+32
return
b:base.Wasm_trap_unreachable()
for{}
d:Fn35878(m,l1,b,c)
a=m.M
j=m.ExcPending
if j==0{goto a
}
e:return
}
func Fn34791(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i int32
var b int64
_,_=c,g
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=25988256
*_i32(a,uint32(l0))=25987556
c=Fn35514(m,l0+8,l1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0)+88)=0
b=0
*_i64(a,uint32(l0)+80)=b
*_i64(a,uint32(l0)+72)=b
*_i32(a,uint32(l0))=25988016
e=Fn34393(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn34402(m,l0+92,e)
a=m.M
h=m.ExcPending
if h==0{i=2
*_u16(a,uint32(l0)+132)=uint16(i)
*_i32(a,uint32(l0)+128)=26254004
return l0
}
a:return 0
}
func Fn34803(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,b,i,j,k,c,l,n,o,p,d int32
_=o
e=0
f=Fn34802(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=m.G0
b=h+ -64
m.G0=b
if l1==0{d=e
goto b
}
i= *_i32(a,uint32(l2))
if 0<i{d=e
goto b
}
j=2
*_u16(a,uint32(b)+4)=uint16(j)
*_i32(a,uint32(b))=26254004
Fn34461(m,l1,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=Fn34278(m,264)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c!=0{goto d
}
c:o=Fn35521(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=c
b:m.G0=b- -64
return d
a:return 0
d:Fn34771(m,c,l1,b,f,-1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto c
goto c
}
func Fn34804(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,h,b,i,j,k,c,l,n,o,p,d int32
_=o
e=0
f=Fn34802(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=m.G0
b=h+ -64
m.G0=b
if l1==0{d=e
goto b
}
i= *_i32(a,uint32(l3))
if 0<i{d=e
goto b
}
j=2
*_u16(a,uint32(b)+4)=uint16(j)
*_i32(a,uint32(b))=26254004
Fn34461(m,l1,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=Fn34278(m,264)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if c!=0{goto d
}
c:o=Fn35521(m,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=c
b:m.G0=b- -64
return d
a:return 0
d:Fn34771(m,c,l1,b,f,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto c
goto c
}
func Fn34835(m*base.Module)int32{a:=m.M
var e,f,g,h,b,c,i,j,k,d int32
_=f
e=int32(*(*uint8)(unsafe.Add(a,_consts[169])))
if e!=0{goto c
}
d:b= -100
e:c= *_i32(a,uint32(b)+uint32(_consts[170]))
if c!=0{goto f
}
a: *_i32(a,uint32(b)+uint32(_consts[170]))=0
d=b+4
if d!=0{b=d
goto e
}
*(*int32)(unsafe.Add(a,_consts[171]))=0
return 1
c:f=Fn35414(m,28250520)
a=m.M
g=m.ExcPending
if g==0{h=0
*(*uint8)(unsafe.Add(a,_consts[169]))=uint8(h)
goto d
}
b:return 0
f:i=Fn35414(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
Fn33742(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto a
goto a
}
func Fn34864(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var b int32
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
}else{n=int32(*_u16(a,uint32(l0)+16))
o=int32(*_u16(a,uint32(l1)+16))
if n!=o{b=c
}else{p= *_i32(a,uint32(l0)+20)
q= *_i32(a,uint32(l1)+20)
if p!=q{b=c
}else{r= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(l1)+24)
b=base.B2i32(r==s)
}
}
}
}
return b
}
func Fn34865(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,i,b,j,k,l,n,c,o,p,d,q,e,r int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+8)
if i==0{goto b
}
e=l1
c:r=m.G0
m.G0=r+32
return e
a:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(l0)+12)=l1
b= *_i32(a,uint32(l0)+24)
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+16)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
n=m.ExcPending
if n!=0{goto d
}
c= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(c))
p= *_i32(a,uint32(o)+16)
d=m.T0[p].(func(*base.Module,int32,int32)int32)(m,c,l-1)
a=m.M
q=m.ExcPending
if q==0{*_i32(a,uint32(l0)+8)=d
e=d
goto c
}
d:return 0
}
func Fn34872(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,e,f,h,i,d,g,j,b int32
c=0
e= *_i32(a,uint32(l0))
if e==c{goto c
}
i= *_i32(a,uint32(l1))
if l3<=i{b=1
goto a
}
d=0
if l2==d{b=d
goto a
}
g=Fn34279(m,e,l3)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if g==0{b=d
goto a
}
*_i32(a,uint32(l0))=g
d: *_i32(a,uint32(l1))=l3
b=1
a:return b
c:if l2==0{b=c
goto a
}
f=Fn34278(m,l3)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
*_i32(a,uint32(l0))=f
if f!=0{goto d
}
b=c
goto a
b:return 0
}
func Fn34980(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,d,f,h,i,e int32
b= *_i32(a,uint32(l0)+12)
if l1<b{goto b
}
c= *_i32(a,uint32(l0)+16)
if c<l1{goto c
}
*_i32(a,uint32(l0)+8)=l1
d=l1
f=c
d:if f<=d{e=65535
goto a
}
h= *_i32(a,uint32(l0)+20)
i=int32(*_u16(a,uint32(h+d<<1)))
e=i
a:return e&65535
b: *_i32(a,uint32(l0)+8)=b
g= *_i32(a,uint32(l0)+16)
d=b
f=g
goto d
c: *_i32(a,uint32(l0)+8)=c
e=65535
goto a
}
func Fn35056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,ah,s,N,ai,aj,ak,al,O,P,z,am,an,ao,j,Q int32
var R,S,ap,aq,A,k,l,t,u,T,U,v,c,d,w,V int32
var W,X,B,C,Y,p,q,Z,f,aa,g,D,ar,ab,ac,as int32
var E,at,F,G,au,x,y,ad,e,n,av,r,i,h,H,ae int32
var o,I,J,K,af,ag,L int32
_=au
b=0
ah=m.G0
s=ah-16
m.G0=s
if l0==b{o=b
goto b
}
N=l1>>10
ai= *_i32(a,uint32(l0)+44)
if ai<=N{o=b
goto b
}
aj= *_i32(a,uint32(l0)+60)
ak= *_i32(a,uint32(l0)+52)
al= *_i32(a,uint32(l0)+40)
O=l0+al
P=3
z=1
am=int32(*_u16(a,uint32(O+N<<(uint(z)%32))))
an=int32(*_u16(a,uint32(O+int32(uint32(l1)>>(uint(P)%32))&126+am<<(uint(z)%32))))
ao=int32(*_u16(a,uint32(l0+ak+an<<(uint(P)%32)+l1&15<<(uint(z)%32))))
j= *_i32(a,uint32(l0+aj+ao<<2))
if j==0{o=b
goto b
}
if uint32(j)<=2031615{goto h
}
if j&536870912!=0{o=b
goto b
}
if base.B2i32(l3==0)&(base.B2i32(uint32(j)<1073741824)&base.B2i32(uint32(l1-63744)<4294960896))&base.B2i32(uint32(l1-1114112)<4294836224)!=0{o=b
goto b
}
H=j
ae=2
i:if H== -2147483647{goto j
}
*_i32(a,uint32(s+12))=H
o=ae
b:I=o
e:if I<2{L=b
goto f
}
J= *_i32(a,uint32(s)+12)
K=int32(uint32(J)>>24)&31
if 3<uint32(K){L=b
goto f
}
*_i32(a,uint32(l2))=J&16777215
af=0
if J<af{goto k
}
ag=af-K
l:L=ag
f:m.G0=s+16
return L
a:if h!=0{H=i
ae=h
goto i
}
I=0
goto e
m:i=c
h=d
goto a
h:Q=base.B2i32(l3==0)
R=l1-63744
S=l1-1114112
ap= *_i32(a,uint32(l0)+24)
aq= *_i32(a,uint32(l0)+20)
A=j
k=b
l=b
t=b
u=b
n:T=l0+aq+A<<1
U=l0+ap+A<<2
v= *_i32(a,uint32(U))
if v==0{c=t
d=u
goto d
}
if v&536870912!=0{c=t
d=u
goto d
}
if base.B2i32(uint32(v)<1073741824)&(Q&(base.B2i32(uint32(R)<4294960896)&base.B2i32(uint32(S)<4294836224)))!=0{c=t
d=u
goto d
}
c=v
d=k+l+2
d:w=int32(*_u16(a,uint32(T)))
if k<b{goto o
}
if b<=l{goto m
}
W=1
X=b+l<<(uint(W)%32)
B=k
C=l+W
p:Y=2
p=T+Y
q=int32(*_u16(a,uint32(X)))
Z=0
if uint32(w)<uint32(Y){e=Z
n=w
goto c
}
f=Z
aa=w
g=w
q:if uint32(aa)<=4{goto r
}
F=base.I32_div_s(f+g,int32(2))
G=int32(*_u16(a,uint32(p+F<<1)))
au=base.B2i32(uint32(q&65535)<uint32(G))
if uint32(q&65535)<uint32(G){goto s
}
x=g
t:if uint32(q&65535)<uint32(G){goto u
}
y=F
v:ad=x-y
if 1<ad{f=y
aa=ad
g=x
goto q
}
e=y
n=x
c:if n<=e{i=c
h=d
goto a
}
if e<0{i=c
h=d
goto a
}
av=int32(*_u16(a,uint32(p+e<<1)))
if av!=q&65535{i=c
h=d
goto a
}
r= *_i32(a,uint32(U+4+e<<2))
if uint32(r)<16777216{A=r
k=B
l=C
t=c
u=d
goto n
}
if r&536870912!=0{i=c
h=d
goto a
}
if base.B2i32(uint32(r)<1073741824)&base.B2i32(uint32(R)<4294960896)&Q&base.B2i32(uint32(S)<4294836224)!=0{i=c
h=d
goto a
}
i=r
h=B+C+2
goto a
o:V=1
X=b+k<<(uint(V)%32)
B=k+V
C=l
goto p
r:D=q&65535
ar=int32(*_u16(a,uint32(p+f<<1)))
if uint32(D)<=uint32(ar){e=f
n=g
goto c
}
ab=1
ac=f+ab
as=int32(*_u16(a,uint32(p+ac<<(uint(ab)%32))))
if uint32(D)<=uint32(as){goto w
}
E=f+2
if g<=E{goto g
}
at=int32(*_u16(a,uint32(p+E<<1)))
if uint32(at)<uint32(D){goto g
}
e=E
n=g
goto c
w:e=ac
n=g
goto c
g:e=f+3
n=g
goto c
s:x=F
goto t
u:y=f
goto v
j:I=1
goto e
k:ag=K
goto l
}
func Fn35075(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,h,d,e,b,f,i,g,j int32
c=0
h= *_i32(a,uint32(l2))
if h<=c{goto a
}
d=l1+260
e= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,d,e,int32(84))
b=c
b:f= *_i32(a,uint32(e+b))
if f!=0{goto c
}
d:g=b+4
if g!=80{b=g
goto b
}
j=1
*_u8(a,uint32(l1)+34)=uint8(j)
*_i32(a,uint32(l1)+8)=d
return l1
a: *_i32(a,uint32(l2))=344
return 0
c:Fn35032(m,f)
a=m.M
i=m.ExcPending
if i==0{goto d
}
return 0
}
func Fn35138(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,d,e,g,h,i,c,j,k,l,n,o int32
f=m.G0
b=f-16
m.G0=b
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(d)+8)
g=int32(*_u8(a,uint32(e)+14))
if g!=0{h=0
*_u8(a,uint32(e)+14)=uint8(h)
i=32126
*_u16(a,uint32(b)+12)=uint16(i)
c=b+14
}else{c=b+12
}
j= *_i32(a,uint32(d)+20)
k=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(c))=uint8(k)
l= *_i32(a,uint32(l2))
if l<=0{n= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l0)+20)
Fn35042(m,n,b+12,c-b-11,l0+16,o,l0+24,l1,l2)
a=m.M
}else{}
m.G0=b+16
return
}
func Fn35266(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e,i,o,f,j,g,k,l,n,h int32
a=0
c= *(*int32)(unsafe.Add(b,uint32(l0)))
if c==a{return 0
}
d= *(*int32)(unsafe.Add(b,uint32(c)+4))
e= *(*int32)(unsafe.Add(b,uint32(c)))
if e==0{h=a
}else{if d<=0{h=a
}else{i=32
o=base.I32_div_s(d-i,i)
f=e
j=a
for{g=int32(*(*int8)(unsafe.Add(b,uint32(f))))
if uint32((g-65)&255)<26{k=g|32
}else{k=g
}
l=j*37+k&255
n=f+o+1
if uint32(n)<uint32(e+d){f=n
j=l
continue
}
break
break
}
h=l
}
}
return h
}
func Fn35295(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
if uint32(l2)<=uint32(b){c= *_i32(a,uint32(l0))
d=Fn37982(m,c+l2,l1,b-l2)
a=m.M
if d!=0{e=d-c
}else{e= -1
}
f=e
}else{f= -1
}
return f
}
func Fn35532(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,f,a,g,h,d,i,j,e int32
b=l1
f=m.G0
a=f-16
m.G0=a
if uint32(b)<=65535{goto a
}
if 1114111<uint32(b){e=l0
goto b
}
g=b&1023|56320
*(*uint16)(unsafe.Add(c,uint32(a)+14))=uint16(g)
h=int32(uint32(b)>>10)-10304
*(*uint16)(unsafe.Add(c,uint32(a)+12))=uint16(h)
d=2
c:i=Fn35502(m,l0,a+12,0,d)
c=m.M
j=m.ExcPending
if j!=0{goto d
}
e=i
b:m.G0=a+16
return e
a: *(*uint16)(unsafe.Add(c,uint32(a)+12))=uint16(b)
d=1
goto c
d:return 0
}
func Fn35557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var b,e,a,f,g,d,h,i int32
_=h
b=l3
e=m.G0
a=e-16
m.G0=a
if uint32(b)<=65535{*(*uint16)(unsafe.Add(c,uint32(a)+12))=uint16(b)
d=1
}else{if 1114111<uint32(b){d=0
}else{f=b&1023|56320
*(*uint16)(unsafe.Add(c,uint32(a)+14))=uint16(f)
g=int32(uint32(b)>>10)-10304
*(*uint16)(unsafe.Add(c,uint32(a)+12))=uint16(g)
d=2
}
}
h=Fn35518(m,l0,l1,l2,a+12,0,d)
c=m.M
i=m.ExcPending
if i!=0{return
}
m.G0=a+16
return
}
func Fn35630(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,b,d,e,i,j,k,l,n,o,c int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
b=h-16
m.G0=b
d=l2-4106
if uint32(d-6)<4294967292{c=1
goto a
}
*_i32(a,uint32(b)+12)=0
e=Fn34339(m,d,b+12)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
j= *_i32(a,uint32(b)+12)
if 0<j{c=2
goto a
}
k= *_i32(a,uint32(e))
l= *_i32(a,uint32(k)+84)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,e,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
c=n
a:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn35635(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,e,c,f,g,h,i,j,a int32
d=0
e=m.G0
c=e-16
m.G0=c
*(*int32)(unsafe.Add(b,uint32(c)+12))=d
f=Fn35589(m,c+12)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
if f==0{a=d
}else{switch l1-4118{case 0:h= *(*int32)(unsafe.Add(b,_consts[172]))
a=h
case 1:i= *(*int32)(unsafe.Add(b,_consts[173]))
a=i
case 2:j= *(*int32)(unsafe.Add(b,_consts[174]))
a=j
default:a=d
}
}
m.G0=c+16
return a
}
func Fn35698(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,d,e,i,j,b,k,f,g int32
c=0
h= *_i32(a,uint32(l2))
if h<=c{goto a
}
g=c
b:return g
a:d= *_i32(a,uint32(l0)+12)
if d&-268435456!=805306368{*_i32(a,uint32(l2))=17
f=0
*_i32(a,uint32(l1))=f
g=f
goto b
}
e=d&268435455
if e!=0{goto c
}
b=26272368
d:k= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=k
return b+4
c:i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(i)+4)
b=j+e<<2
goto d
}
func Fn35701(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,d,e,i,j,b,k,f,g int32
c=0
h= *_i32(a,uint32(l2))
if h<=c{goto a
}
g=c
b:return g
a:d= *_i32(a,uint32(l0)+12)
if d&-268435456!= -536870912{*_i32(a,uint32(l2))=17
f=0
*_i32(a,uint32(l1))=f
g=f
goto b
}
e=d&268435455
if e!=0{goto c
}
b=26272376
d:k= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=k
return b+4
c:i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(i)+4)
b=j+e<<2
goto d
}
func Fn35702(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,d,e,i,j,b,k,f,g int32
c=0
h= *_i32(a,uint32(l2))
if h<=c{goto a
}
g=c
b:return g
a:d= *_i32(a,uint32(l0)+12)
if d&-268435456!=268435456{*_i32(a,uint32(l2))=17
f=0
*_i32(a,uint32(l1))=f
g=f
goto b
}
e=d&268435455
if e!=0{goto c
}
b=26272376
d:k= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=k
return b+4
c:i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(i)+4)
b=j+e<<2
goto d
}
func Fn35835(m*base.Module,l0 int32)int32{var b,c,a int32
b=0
if l0<32{goto b
}
if uint32(l0)<127{a=b
goto a
}
if uint32(l0)<160{goto c
}
if uint32(l0)<55296{a=b
goto a
}
c=65534
if l0&c==c{goto d
}
if uint32(l0)<57344{goto e
}
if uint32(l0-64976)<32{a=1
goto a
}
a=base.B2i32(1114111<uint32(l0))
a:return a
b:return 1
c:return 1
d:return 1
e:return 1
}
func Fn35837(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,f,r,d,j,g,s,k,h,l,b,n,e,t,o,p int32
var c,q int32
i=int32(*_u16(a,uint32(l0)+4))
f=base.I32_extend16_s(i)
if i&17!=0{d=0
goto b
}
if f&2!=0{d=l0+6
goto b
}
r= *_i32(a,uint32(l0)+16)
d=r
b:j= *_i32(a,uint32(l1))
g=d+j<<1
s= *_i32(a,uint32(l0)+8)
if f<0{goto c
}
k=f>>5
d:h=k-j
if h<=0{c=g
goto a
}
l=1
b=g
n=h+l
e:e=int32(*_u16(a,uint32(b)))
if 256<=uint32(e){goto f
}
t=int32(*_u8(a,uint32(e)+uint32(_consts[175])))
if t&4==0{c=b
goto a
}
g:o=1
p=n-o
if o<p{b=b+2
n=p
goto e
}
c=g+h<<(uint(l)%32)
a:q=(c-d)>>1
if l2!=0{goto h
}
i:return q
c:k=s
goto d
f:if uint32((e-8234)&65535)<65508{c=b
goto a
}
if 24<=uint32((e-8208)&65535){goto g
}
c=b
goto a
h: *_i32(a,uint32(l1))=q
goto i
}
func Fn35872(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,b,d,g int32
var e int64
c=0
e=0
*_i64(a,uint32(l0)+4)=e
*_i64(a,uint32(l0)+12)=e
*_i32(a,uint32(l0)+20)=c
*_i32(a,uint32(l0))=26276404
f= *_i32(a,uint32(l2))
if f<=c{goto a
}
b:return l0
a:if uint32(l1-536870912)<3758096385{goto c
}
b=l1
d:d=Fn34278(m,b<<2)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
*_i32(a,uint32(l0)+12)=d
if d==0{goto f
}
*_i32(a,uint32(l0)+8)=b
goto b
c:b=8
goto d
e:return 0
f: *_i32(a,uint32(l2))=7
return l0
}
func Fn35881(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,d,e,f,i,j,c,g,k int32
if l2<0{goto a
}
h= *_i32(a,uint32(l0)+4)
if h<=l2{goto a
}
b= *_i32(a,uint32(l0)+12)
d=l2<<2
e= *_i32(a,uint32(b+d))
if e==0{c=b
goto b
}
f= *_i32(a,uint32(l0)+16)
if f==0{c=b
goto b
}
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
j= *_i32(a,uint32(l0)+12)
c=j
b: *_i32(a,uint32(d+c))=l1
return
a:g= *_i32(a,uint32(l0)+16)
if g!=0{goto e
}
d:return
c:return
e:m.T0[g].(func(*base.Module,int32))(m,l1)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
goto d
goto d
}
func Fn35885(m*base.Module,l0 int32)int32{a:=m.M
var b,d,o,p,e,c,f,q,g,h,r,i,j,s,k,l int32
var n int32
b=0
d= *_i32(a,uint32(l0)+4)
if b<d{o= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(0+o))
e=d-1
if e!=0{c=b
f=b
for{q= *_i32(a,uint32(l0)+12)
g=q+c
h=4
r= *_i32(a,uint32(g+h))
*_i32(a,uint32(g))=r
i=1
j=f+i
s= *_i32(a,uint32(l0)+4)
k=s-i
if j<k{c=c+h
f=j
continue
}
break
break
}
l=k
}else{l=e
}
*_i32(a,uint32(l0)+4)=l
n=p
}else{n=b
}
return n
}
func Fn35918(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,h,f,i,j,g,k int32
if l0!=0{goto c
}
d:return
c:d= *_i32(a,uint32(l0))
if d!=0{goto e
}
f:Fn36083(m,l0,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto d
e:b=d
c=l0+4
g:e= *_i32(a,uint32(b))
if e!=0{goto h
}
i:f= *_i32(a,uint32(b)+8)
if f!=0{goto j
}
b:Fn36083(m,b,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
g= *_i32(a,uint32(c))
if g!=0{b=g
c=c+4
goto g
}
goto f
h:Fn36083(m,e,0)
a=m.M
h=m.ExcPending
if h==0{goto i
}
a:return
j:Fn36083(m,f,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn35958(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,c,d,b,j,e,f,g,k,l int32
if l0!=0{goto b
}
Fn37790(m,9260851,9118395,68,8594896)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560263,9118395,69,8594896)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:h= *_i32(a,uint32(l0))
i=int32(*_u16(a,uint32(h)+48))
if i!=2{goto c
}
c=0
if l1!=0{goto d
}
g=c
e:return g
d:d=c
b=l1
f:j= *_i32(a,uint32(b)+4)
e=d+base.B2i32(j==100)
f= *_i32(a,uint32(b)+12)
if f!=0{d=e
b=f
goto f
}
g=e
goto e
a:return 0
}
func Fn35978(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
var f,g int64
if l0!=0{goto b
}
Fn37790(m,9260351,9124874,64,8688328)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:if l1==0{goto c
}
b=Fn36085(m,16,0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto d
}
f= *_i64(a,uint32(l1))
g= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=f
*_i32(a,uint32(l0))=b
return 0
c:c=0
*_i32(a,uint32(l0))=c
return c
a:return 0
d: *_i32(a,uint32(l0))=0
return 1
}
func Fn36036(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,n,c,j,o,p,f,d,q,k,g,r,l,b,s,h int32
var t,u,v,i int32
e=0
n=m.G0
c=n-16
m.G0=c
j=49
if l0==e{f=e
goto b
}
o= *_i32(a,uint32(l0))
if o!=0{f=e
goto b
}
p= *_i32(a,uint32(l0)+1992)
f=p
b:if f!=0{i=j
goto c
}
d=0
if l0==d{b=d
goto a
}
q= *_i32(a,uint32(l0))
if q!=0{b=d
goto a
}
k= *_i32(a,uint32(l0)+1896)
if k==0{b=d
goto a
}
g= *_i32(a,uint32(k)+672)
if g==0{b=d
goto a
}
r=Fn16428(m,g)
a=m.M
if r!=0{goto e
}
l=0
f:b=l
a:if b==0{i=j
goto c
}
s= *_i32(a,uint32(b)+40)
h=0
*_i32(a,uint32(l1)+4)=h
*_i32(a,uint32(c)+12)=h
Fn19985(m,s,l1+4,c+12)
a=m.M
t=m.ExcPending
if t!=0{goto d
}
u= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l1))=u
Fn20024(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
i=h
c:m.G0=c+16
return i
e:l=g
goto f
d:return 0
}
func Fn36045(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c,f,g,h,i int32
if l0!=0{goto b
}
Fn37790(m,9260818,9125277,1549,8687163)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b=Fn36086(m,8)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=l1
e= *(*int32)(unsafe.Add(a,_consts[176]))
c=Fn17197(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(c)+40)=b
g= *_i32(a,uint32(b))
Fn16438(m,g,c,c)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l0)+12)=b
return 0
}
a:return 0
c:return-1
}
func Fn36070(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,c,e,f,b,g,h,i int32
if l0!=0{goto b
}
c:return
d:Fn37790(m,9560245,9125207,191,8863710)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:if l1!=0{goto e
}
f:g= *_i32(a,uint32(l0)+40)
Fn36083(m,l0,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto c
e:d=int32(*_u16(a,uint32(l0)))
if d!=2{goto d
}
c= *_i32(a,uint32(l0)+20)
if c!=0{goto g
}
h:b=0
*_i32(a,uint32(l0)+32)=b
*_i32(a,uint32(l0)+20)=b
*_u16(a,uint32(l0))=uint16(b)
goto f
g:e= *_i32(a,uint32(l0)+40)
Fn36083(m,c,e)
a=m.M
f=m.ExcPending
if f==0{goto h
}
a:return
}
func Fn36085(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,c,h,i,j,k,b,l,n,d,o int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
if l0!=0{goto c
}
d:d=0
e:o=m.G0
m.G0=o+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:if l1!=0{goto f
}
g:h=Fn38022(m,l0)
a=m.M
b=h
h:if b!=0{d=b
goto e
}
l=Fn36077(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l))=2
goto d
i:i= *_i32(a,uint32(c))
j=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
goto h
f:c= *(*int32)(unsafe.Add(a,_consts[177]))
if c!=0{goto i
}
goto g
a:return 0
}
func Fn36109(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c,e,f,g,h,i,j,k int32
_,_=e,i
if l0!=0{goto b
}
Fn37790(m,9260818,9130324,542,8902792)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560280,9130324,543,8902792)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+4)
d=int32(*_u16(a,uint32(b)))
if d!=3{goto c
}
c= *_i32(a,uint32(b)+12)
if c!= -1{goto d
}
e:return 0
d:e=Fn14041(m,c,3)
a=m.M
f=m.ExcPending
if f==0{g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+12)
i=Fn14042(m,h)
a=m.M
goto e
}
a:return 0
}
func Fn36181(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,f,i,d,e,c int32
var g int64
h= *_i32(a,uint32(l0)+388)
if h==0{goto b
}
f=h
c:i= *_i32(a,uint32(l0)+68)
d= *_i32(a,uint32(i)+12)
e=l2-l1
c=Fn38022(m,d+e)
a=m.M
if c==0{goto a
}
if e!=0{goto d
}
e:if d<=0{goto a
}
if d==0{goto a
}
base.MemoryFill(m,c+e,int32(0),d)
a:if c==0{goto f
}
*_i32(a,uint32(f))=c
*_i32(a,uint32(f)+4)=c+(l2-l1)
return 0
b:b=Fn38022(m,24)
a=m.M
if b!=0{g=0
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
*_i32(a,uint32(l0)+388)=b
f=b
goto c
}
return-5
d:base.MemoryCopy(m,c,l1,e)
goto e
f:return-5
}
func Fn36224(m*base.Module)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=Fn38022(m,36)
a=m.M
if b!=0{c=0
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=0
d= *(*int32)(unsafe.Add(a,_consts[178]))
*_i32(a,uint32(b))=d
e= *(*int32)(unsafe.Add(a,_consts[179]))
*_i32(a,uint32(b)+4)=e
f= *(*int32)(unsafe.Add(a,_consts[180]))
*_i32(a,uint32(b)+8)=f
g= *(*int32)(unsafe.Add(a,_consts[181]))
*_i32(a,uint32(b)+16)=g
h= *(*int32)(unsafe.Add(a,_consts[182]))
*_i32(a,uint32(b)+20)=h
}else{}
return b
}
func Fn36260(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,i,j,k,l,n,e,o,p,q,f,g,h int32
if 0<l4{goto b
}
c:h=0
d:return h
b:b=l1
c=l3
d=l4+1
e:if uint32(l2)<=uint32(b){goto f
}
j= *_i32(a,uint32(l0)+20)
k=m.T0[j].(func(*base.Module,int32,int32)int32)(m,b,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=int32(*_u8(a,uint32(c)))
e=n-k
if e!=0{h=e
goto d
}
o= *_i32(a,uint32(l0))
p=m.T0[o].(func(*base.Module,int32)int32)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=1
g=d-f
if uint32(f)<uint32(g){b=p+b
c=c+1
d=g
goto e
}
goto c
f:i=int32(*_u8(a,uint32(c)))
return i
a:return 0
}
func Fn36300(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,g,c,d,e,f int32
a=l0
if 65536<=uint32(a){*(*uint8)(unsafe.Add(b,uint32(l1)+3))=uint8(a)
g=int32(uint32(a)>>8)&3|220
*(*uint8)(unsafe.Add(b,uint32(l1)+2))=uint8(g)
c=int32(uint32(a)>>16)-1
d=int32(uint32(a)>>10)&63|c<<6
e=4
f=int32(uint32(c)>>2)-40
}else{d=a
e=2
f=int32(uint32(a)>>8)
}
*(*uint8)(unsafe.Add(b,uint32(l1)+1))=uint8(d)
*(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(f)
return e
}
func Fn36309(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,g,c,d,e,f int32
a=l0
if 65536<=uint32(a){*(*uint8)(unsafe.Add(b,uint32(l1)+2))=uint8(a)
g=int32(uint32(a)>>8)&3|220
*(*uint8)(unsafe.Add(b,uint32(l1)+3))=uint8(g)
c=int32(uint32(a)>>16)-1
d=int32(uint32(a)>>10)&63|c<<6
e=4
f=int32(uint32(c)>>2)-40
}else{d=a
e=2
f=int32(uint32(a)>>8)
}
*(*uint8)(unsafe.Add(b,uint32(l1)+1))=uint8(f)
*(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(d)
return e
}
func Fn36319(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,g,h,c,i,j,k,d,l,n int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)+3))
if e<0{goto a
}
f=int32(*_u8(a,uint32(b)+2))
if f!=0{goto a
}
g=int32(*_u8(a,uint32(b)+1))
if g!=0{goto a
}
h=int32(*_u8(a,uint32(b)))
if h==0{c=0
*_u8(a,uint32(l3)+2)=uint8(c)
*_u16(a,uint32(l3))=uint16(c)
i=int32(*_u8(a,uint32(b)+3))
j=int32(*_u8(a,uint32(i)+uint32(_consts[183])))
*_u8(a,uint32(l3)+3)=uint8(j)
k= *_i32(a,uint32(l1))
d=4
*_i32(a,uint32(l1))=k+d
return d
}
a:l=Fn36274(m,27953024,l0,l1,l2,l3)
a=m.M
n=m.ExcPending
if n==0{return l
}
return 0
}
func Fn36351(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,d,e,i int32
f= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(f)))
b=base.I32_extend8_s(c)
if l0&1073741824==0{goto a
}
if b!= -33{goto a
}
g=29555
*_u16(a,uint32(l3))=uint16(g)
e=2
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
return e
a:if l0&1&base.B2i32(b<0)!=0{goto c
}
h=int32(*_u8(a,uint32(c)+uint32(_consts[184])))
d=h
d: *_u8(a,uint32(l3))=uint8(d)
e=1
goto b
c:d=b
goto d
}
func Fn36355(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,d,e,i int32
f= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(f)))
b=base.I32_extend8_s(c)
if l0&1073741824==0{goto a
}
if b!= -33{goto a
}
g=29555
*_u16(a,uint32(l3))=uint16(g)
e=2
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
return e
a:if l0&1&base.B2i32(b<0)!=0{goto c
}
h=int32(*_u8(a,uint32(c)+uint32(_consts[185])))
d=h
d: *_u8(a,uint32(l3))=uint8(d)
e=1
goto b
c:d=b
goto d
}
func Fn36359(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,d,e,i int32
f= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(f)))
b=base.I32_extend8_s(c)
if l0&1073741824==0{goto a
}
if b!= -33{goto a
}
g=29555
*_u16(a,uint32(l3))=uint16(g)
e=2
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
return e
a:if l0&1&base.B2i32(b<0)!=0{goto c
}
h=int32(*_u8(a,uint32(c)+uint32(_consts[186])))
d=h
d: *_u8(a,uint32(l3))=uint8(d)
e=1
goto b
c:d=b
goto d
}
func Fn36363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,d,e,i int32
f= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(f)))
b=base.I32_extend8_s(c)
if l0&1073741824==0{goto a
}
if b!= -33{goto a
}
g=29555
*_u16(a,uint32(l3))=uint16(g)
e=2
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
return e
a:if l0&1&base.B2i32(b<0)!=0{goto c
}
h=int32(*_u8(a,uint32(c)+uint32(_consts[187])))
d=h
d: *_u8(a,uint32(l3))=uint8(d)
e=1
goto b
c:d=b
goto d
}
func Fn36377(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,d,e,i int32
f= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(f)))
b=base.I32_extend8_s(c)
if l0&1073741824==0{goto a
}
if b!= -33{goto a
}
g=29555
*_u16(a,uint32(l3))=uint16(g)
e=2
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
return e
a:if l0&1&base.B2i32(b<0)!=0{goto c
}
h=int32(*_u8(a,uint32(c)+uint32(_consts[188])))
d=h
d: *_u8(a,uint32(l3))=uint8(d)
e=1
goto b
c:d=b
goto d
}
func Fn36381(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,d,e,i int32
f= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(f)))
b=base.I32_extend8_s(c)
if l0&1073741824==0{goto a
}
if b!= -33{goto a
}
g=29555
*_u16(a,uint32(l3))=uint16(g)
e=2
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
return e
a:if l0&1&base.B2i32(b<0)!=0{goto c
}
h=int32(*_u8(a,uint32(c)+uint32(_consts[189])))
d=h
d: *_u8(a,uint32(l3))=uint8(d)
e=1
goto b
c:d=b
goto d
}
func Fn36386(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,d,e,i int32
f= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(f)))
b=base.I32_extend8_s(c)
if l0&1073741824==0{goto a
}
if b!= -33{goto a
}
g=29555
*_u16(a,uint32(l3))=uint16(g)
e=2
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
return e
a:if l0&1&base.B2i32(b<0)!=0{goto c
}
h=int32(*_u8(a,uint32(c)+uint32(_consts[190])))
d=h
d: *_u8(a,uint32(l3))=uint8(d)
e=1
goto b
c:d=b
goto d
}
func Fn36390(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,d,e,i int32
f= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(f)))
b=base.I32_extend8_s(c)
if l0&1073741824==0{goto a
}
if b!= -33{goto a
}
g=29555
*_u16(a,uint32(l3))=uint16(g)
e=2
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
return e
a:if l0&1&base.B2i32(b<0)!=0{goto c
}
h=int32(*_u8(a,uint32(c)+uint32(_consts[191])))
d=h
d: *_u8(a,uint32(l3))=uint8(d)
e=1
goto b
c:d=b
goto d
}
func Fn36394(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,d,e,i int32
f= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(f)))
b=base.I32_extend8_s(c)
if l0&1073741824==0{goto a
}
if b!= -33{goto a
}
g=29555
*_u16(a,uint32(l3))=uint16(g)
e=2
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
return e
a:if l0&1&base.B2i32(b<0)!=0{goto c
}
h=int32(*_u8(a,uint32(c)+uint32(_consts[192])))
d=h
d: *_u8(a,uint32(l3))=uint8(d)
e=1
goto b
c:d=b
goto d
}
func Fn36398(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,c,b,g,h,d,e,i int32
f= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(f)))
b=base.I32_extend8_s(c)
if l0&1073741824==0{goto a
}
if b!= -33{goto a
}
g=29555
*_u16(a,uint32(l3))=uint16(g)
e=2
b:i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
return e
a:if l0&1&base.B2i32(b<0)!=0{goto c
}
h=int32(*_u8(a,uint32(c)+uint32(_consts[193])))
d=h
d: *_u8(a,uint32(l3))=uint8(d)
e=1
goto b
c:d=b
goto d
}
func Fn36418(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var c,a,d,e,i,f,g,b int32
c=0
if uint32(l0)<uint32(l1){goto b
}
c:b=1
a:return b
b:a=l0
d:d=int32(*(*int8)(unsafe.Add(h,uint32(a))))
if d<0{goto e
}
f=1
f:g=a+f
if uint32(g)<uint32(l1){a=g
goto d
}
goto c
e:if uint32((d+1)&255)<162{b=c
goto a
}
e=a+1
if uint32(l1)<=uint32(e){b=c
goto a
}
i=int32(*(*uint8)(unsafe.Add(h,uint32(e))))
if uint32((i+1)&255)<162{b=c
goto a
}
f=2
goto f
}
func Fn36524(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,c,g,h,d,i,j,k,e,l,n int32
_,_,_=g,j,l
f=m.G0
b=f-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[11]))
g=Fn37951(m,8434795,9,1,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if uint32(l0)<=uint32(l1){goto c
}
b:l=Fn37942(m,10,c)
a=m.M
n=m.ExcPending
if n==0{m.G0=b+16
return
}
a:return
c:d=l0
d:i=int32(*_i8(a,uint32(d)))
*_i32(a,uint32(b))=i
j=Fn37939(m,c,9106391,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=d+1
if uint32(e)<=uint32(l1){d=e
goto d
}
goto b
goto b
}
func Fn36532(m*base.Module,l0 int32){a:=m.M
var g,h,i,c,b,j,d,k,e,l,f int32
g=Fn36487(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
switch g{case 0,15,21,22,23,24,25,32,42:goto c
default:}
b:return
c:if l0==0{goto d
}
i= *_i32(a,uint32(l0)+36)
c=i
e:if c==0{goto b
}
b=0
f:if l0==0{goto g
}
j= *_i32(a,uint32(l0)+40)
d=j+b*16800
h:Fn36530(m,d,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e=b+1
if l0==0{goto i
}
l= *_i32(a,uint32(l0)+36)
f=l
j:if uint32(e)<uint32(f){b=e
goto f
}
goto b
a:return
d:c=0
goto e
g:d=0
goto h
i:f=0
goto j
}
func Fn36557(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,b int32
c=Fn36556(m,l0,l2)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
switch c{case 0,15,21,22,23,24,25,32,42:if l2!=0{e= *_i32(a,uint32(l0))
base.MemoryCopy(m,e,l1,l2)
}else{}
f= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=f+l2
b=0
default:b=17
}
return b
}
func Fn36638(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+320)
if b==0{goto b
}
c= *_i32(a,uint32(l0)+324)
*_i32(a,uint32(c)+8)=l1
c: *_i32(a,uint32(l0)+324)=l1
d= *_i32(a,uint32(l0)+276)
switch d{case 0,1:goto d
case 2:goto e
default:}
a:return
b: *_i32(a,uint32(l0)+320)=l1
goto c
e:f= *_i32(a,uint32(l0)+260)
switch f{case 0,7:goto f
default:goto a
}
d:e= *_i32(a,uint32(l0)+260)
if e!=0{goto a
}
*_i32(a,uint32(l0)+260)=1
return
f:Fn36643(m,l0)
a=m.M
g=m.ExcPending
if g==0{goto a
}
return
}
func Fn36653(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,h,i,j,k,d,b,l,n,f,g,o,c int32
e=0
h=Fn36650(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{c=e
goto b
}
j=Fn36642(m,l0,l1,l2,l3,l4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{c=e
goto b
}
d=0
c:b=Fn36648(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b==0{goto d
}
Fn36628(m,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
f= *_i32(a,uint32(b)+28)
if int32(1)<<(uint(f)%32)&280!=0{goto e
}
g=0
f:if g!=0{c=b
goto b
}
o= *_i32(a,uint32(l0)+256)
if o!=1{d=b
goto c
}
c=b
b:return c
a:return 0
d:return d
e:g=base.B2i32(uint32(f)<=8)
goto f
}
func Fn36708(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,h,f,i,q,b,C,r,D,k,s,c,E,t,u,l int32
var g,j,v,d,F,w,G,n,x,e,H,y,z,o,I,J int32
var A,B int32
p=l0
h= *_i32(a,uint32(l1)+820)
if p==0{goto g
}
g=h+5
j= *_i32(a,uint32(l1)+816)
if uint32(j)<uint32(g){goto h
}
z=0
i:o=z
e:if o!=0{goto j
}
I= *_i32(a,uint32(l1)+812)
J= *_i32(a,uint32(l1)+820)
*_u8(a,uint32(I+J))=uint8(p)
A=h+1
B=g
k: *_i32(a,uint32(l1)+828)=B
*_i32(a,uint32(l1)+824)=A
return 0
g:f=h+4
i= *_i32(a,uint32(l1)+816)
if uint32(i)<uint32(f){goto l
}
u=0
m:l=u
f:if l==0{A=h
B=f
goto k
}
return-1
l:q=i
n:b=q<<1
if 0<b{goto o
}
p:if uint32(b)<uint32(f){k=i
goto a
}
if b<=0{k=i
goto a
}
C= *_i32(a,uint32(l1)+812)
r=Fn38025(m,C,b)
a=m.M
if r==0{goto q
}
*_i32(a,uint32(l1)+816)=b
*_i32(a,uint32(l1)+812)=r
l=0
goto f
o:if uint32(b)<uint32(f){q=b
goto n
}
goto p
a:s=k
r:c=s- -8192
if 0<c{goto s
}
t:if uint32(c)<uint32(f){goto b
}
if c<=0{goto b
}
E= *_i32(a,uint32(l1)+812)
t=Fn38025(m,E,c)
a=m.M
if t==0{goto b
}
*_i32(a,uint32(l1)+816)=c
*_i32(a,uint32(l1)+812)=t
l=0
goto f
q:D= *_i32(a,uint32(l1)+816)
k=D
goto a
s:if uint32(c)<uint32(f){s=c
goto r
}
goto t
b:Fn36746(m,l1+884,9742989)
a=m.M
u= -1
goto m
h:v=j
u:d=v<<1
if 0<d{goto v
}
w:if uint32(d)<uint32(g){n=j
goto c
}
if d<=0{n=j
goto c
}
F= *_i32(a,uint32(l1)+812)
w=Fn38025(m,F,d)
a=m.M
if w==0{goto x
}
*_i32(a,uint32(l1)+816)=d
*_i32(a,uint32(l1)+812)=w
o=0
goto e
v:if uint32(d)<uint32(g){v=d
goto u
}
goto w
c:x=n
y:e=x- -8192
if 0<e{goto z
}
A:if uint32(e)<uint32(g){goto d
}
if e<=0{goto d
}
H= *_i32(a,uint32(l1)+812)
y=Fn38025(m,H,e)
a=m.M
if y==0{goto d
}
*_i32(a,uint32(l1)+816)=e
*_i32(a,uint32(l1)+812)=y
o=0
goto e
x:G= *_i32(a,uint32(l1)+816)
n=G
goto c
z:if uint32(e)<uint32(g){x=e
goto y
}
goto A
d:Fn36746(m,l1+884,9742989)
a=m.M
z= -1
goto i
j:return-1
}
func Fn36742(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,g,f int32
if l0!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0))
if c!=26626304{goto c
}
e=256
b=Fn38022(m,e)
a=m.M
*_i32(a,uint32(l0))=b
if b==0{goto d
}
g=0
*_u8(a,uint32(b))=uint8(g)
f=e
e: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0)+8)=f
goto b
c:d=0
*_i32(a,uint32(l0)+4)=d
*_u8(a,uint32(c))=uint8(d)
return
d: *_i32(a,uint32(l0))=26626304
f=0
goto e
}
func Fn36792(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,i,j,k,l,n,o,p,c,d,e,f,g,h,q,r int32
b=Fn36845(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto c
}
j=Fn36846(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j<0{goto b
}
l=Fn36847(m,b,l0,l2)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l<0{goto b
}
o=Fn36848(m,b,l3,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if 0<=o{goto d
}
b:if b==0{goto e
}
c= *_i32(a,uint32(b)+8)
if c!=0{goto f
}
d= *_i32(a,uint32(b)+4)
if d==1{goto g
}
e=8546690
h:if d==2{goto i
}
f=e
j:g=f
k:h=g
l: *_i32(a,uint32(l4))=h
Fn36849(m,b)
a=m.M
q=m.ExcPending
if q==0{return-1
}
a:return 0
c: *_i32(a,uint32(l4))=8402340
return-1
d:Fn36849(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
e:h=8402340
goto l
f:g=c
goto k
g:e=8795351
goto h
i:f=8911985
goto j
}
func Fn36822(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var g,i,j,k,d,b,q,r,e,l,n,s,h,f,a,o int32
var p int32
g=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
i=base.I32_extend8_s(g)
if 0<=i{goto g
}
if g&224==192{d=2
goto c
}
if g&240==224{d=3
goto c
}
if g&248==240{goto h
}
k=1
i:d=k
c:if d<=l1{goto j
}
p= -1
k:return p
g:if i!=0{goto l
}
j= -1
m:return j
l:j=1
goto m
h:k=4
goto i
j:b=0
switch d-1{case 0:goto n
case 1:goto d
case 2:goto e
case 3:goto o
default:a=b
}
a:if a!=0{goto p
}
o= -1
q:p=o
goto k
b:a=base.B2i32(uint32(f&255)<245)
goto a
f:if base.I32_extend8_s(h)< -62{a=b
goto a
}
f=h
goto b
n:s=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
h=s
goto f
d:e=int32(*(*int8)(unsafe.Add(c,uint32(l0)+1)))
l=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
switch l-224{case 0:goto r
default:case 13:goto s
case 16:goto t
case 20:goto u
}
if e<= -65{h=l
goto f
}
a=b
goto a
e:r=int32(*(*int8)(unsafe.Add(c,uint32(l0)+2)))
if-65<r{a=b
goto a
}
goto d
o:q=int32(*(*int8)(unsafe.Add(c,uint32(l0)+3)))
if-65<q{a=b
goto a
}
goto e
u:if-113<e{a=b
goto a
}
f=244
goto b
t:if uint32((e- -64)&255)<208{a=b
goto a
}
f=240
goto b
s:if-97<e{a=b
goto a
}
f=237
goto b
r:n=224
if uint32(n)<=uint32((e- -64)&255){f=n
goto b
}
a=b
goto a
p:o=d
goto q
}
func Fn36835(m*base.Module,l0 int32,l1 int32)int32{i:=m.M
var c,a,d,f,e,g,h,b int32
if l1<=0{b=l0
goto a
}
c=l1
a=l0
b:d=int32(*(*int8)(unsafe.Add(i,uint32(a))))
if 0<=d{goto c
}
if c==1{b=a
goto a
}
f=int32(*(*uint8)(unsafe.Add(i,uint32(a)+1)))
if base.B2i32(d== -115)&base.B2i32(f==32)!=0{b=a
goto a
}
if f&255==0{b=a
goto a
}
e=2
d:g=e+a
h=c-e
if 0<h{c=h
a=g
goto b
}
b=g
a:return b-l0
c:if d==0{b=a
goto a
}
e=1
goto d
}
func Fn36860(m*base.Module,l0 int32,l1 int32)int32{i:=m.M
var d,e,a,b,c,f,g,h int32
d=l0
e=l1
b:a=int32(*(*uint8)(unsafe.Add(i,uint32(d))))
b=int32(*(*uint8)(unsafe.Add(i,uint32(e))))
if a==b{g=a
goto a
}
if uint32((a-65)&255)<26{goto c
}
c=a
d:if uint32((b-65)&255)<26{goto e
}
f=b
f:if c==f{g=c
goto a
}
return c-f
g:return 0
a:h=1
if g!=0{d=d+h
e=e+h
goto b
}
goto g
c:c=a|32
goto d
e:f=b|32
goto f
}
func Fn37042(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,d,n,g,o,h,c,i,p,q,j,k,l int32
e=0
b=e
f=e
for{d=l0+b
n=int32(*_u8(a,uint32(d)))
g=l1+b
o=int32(*_u8(a,uint32(g)))
h=n-(f+o)
*_u8(a,uint32(d))=uint8(h)
c=1
i=d+c
p=int32(*_u8(a,uint32(i)))
q=int32(*_u8(a,uint32(g+c)))
j=8
k=p-(q+int32(uint32(h)>>(uint(j)%32))&c)
*_u8(a,uint32(i))=uint8(k)
l=b+2
if l!=64{b=l
f=int32(uint32(k)>>(uint(j)%32))&c
continue
}
break
break
}
return
}
func Fn37209(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,aB,h,aC,N,O,P,Q,q,R,S,T,r,U int32
var V,W,X,i,s,Y,t,Z,aa,ab,u,ac,ad,v,w,x int32
var ae,af,y,z,A,ag,aD,aE,aF,b,j,aG,k,l,aH,n int32
var aI,ah,ai,aj,ak,B,al,am,an,C,ao,ap,aq,ar,o,D int32
var as,E,at,au,av,F,aw,ax,G,H,I,ay,az,J,K,L int32
var aA,aJ,aK,aL,c,p,d int32
e=0
if l0==e{d=e
}else{if l1==0{d=e
}else{if l2==0{d=e
}else{f= *_i32(a,uint32(l0)+40)
g=0
aB=m.G0
h=aB-16
m.G0=h
if f==g{b=g
}else{if l1==0{b=g
}else{aC= *_i32(a,uint32(f)+4)
if aC==0{b=g
}else{N= *_i32(a,uint32(f)+16)
O=base.I32_rotl(N,int32(15))
P=N^15104
Q=int32(*_u8(a,uint32(l1)))
if Q!=0{q=l1+1
R=Q
S=O
T=P
for{r=(T+R&255)*9
U=base.I32_rotl(r+S,int32(7))*5
V=int32(*_u8(a,uint32(q)))
if V!=0{q=q+1
R=V
S=U
T=r
continue
}
break
break
}
W=U
X=r
}else{W=O
X=P
}
i=X*9
s=base.I32_rotl(W+i,int32(7))*5
if l2==0{v=s
w=i
}else{Y=int32(*_u8(a,uint32(l2)))
if Y==0{v=s
w=i
}else{t=l2+1
Z=Y
aa=s
ab=i
for{u=(ab+Z&255)*9
ac=base.I32_rotl(u+aa,int32(7))*5
ad=int32(*_u8(a,uint32(t)))
if ad!=0{t=t+1
Z=ad
aa=ac
ab=u
continue
}
break
break
}
v=ac
w=u
}
}
x=0
ae=w*9
af=5
y=base.I32_rotl(v+ae,int32(7))*af
z=y^ae+base.I32_rotl(y,int32(14))
A=z^y+base.I32_rotl(z,int32(26))
ag=A^z+base.I32_rotl(A,af)
aD=Fn15170(m,f,l1,l2,x,ag^A+base.I32_rotl(ag,int32(24)),h+12)
a=m.M
aE= *_i32(a,uint32(h)+12)
if aE==x{b=x
}else{aF= *_i32(a,uint32(aD)+16)
b=aF
}
}
}
}
m.G0=h+16
if b!=0{d=b
}else{j=0
if l2==j{p=j
}else{if l1==0{p=j
}else{aG= *(*int32)(unsafe.Add(a,_consts[194]))
if aG==0{p=j
}else{k= *(*int32)(unsafe.Add(a,_consts[194]))
l=0
aH=m.G0
n=aH-16
m.G0=n
if k==l{c=l
}else{if l1==0{c=l
}else{aI= *_i32(a,uint32(k)+4)
if aI==0{c=l
}else{ah= *_i32(a,uint32(k)+16)
ai=base.I32_rotl(ah,int32(15))
aj=ah^15104
ak=int32(*_u8(a,uint32(l1)))
if ak!=0{B=l1+1
al=ak
am=ai
an=aj
for{C=(an+al&255)*9
ao=base.I32_rotl(C+am,int32(7))*5
ap=int32(*_u8(a,uint32(B)))
if ap!=0{B=B+1
al=ap
am=ao
an=C
continue
}
break
break
}
aq=ao
ar=C
}else{aq=ai
ar=aj
}
o=ar*9
D=base.I32_rotl(aq+o,int32(7))*5
if l2==0{G=D
H=o
}else{as=int32(*_u8(a,uint32(l2)))
if as==0{G=D
H=o
}else{E=l2+1
at=as
au=D
av=o
for{F=(av+at&255)*9
aw=base.I32_rotl(F+au,int32(7))*5
ax=int32(*_u8(a,uint32(E)))
if ax!=0{E=E+1
at=ax
au=aw
av=F
continue
}
break
break
}
G=aw
H=F
}
}
I=0
ay=H*9
az=5
J=base.I32_rotl(G+ay,int32(7))*az
K=J^ay+base.I32_rotl(J,int32(14))
L=K^J+base.I32_rotl(K,int32(26))
aA=L^K+base.I32_rotl(L,az)
aJ=Fn15170(m,k,l1,l2,I,aA^L+base.I32_rotl(aA,int32(24)),n+12)
a=m.M
aK= *_i32(a,uint32(n)+12)
if aK==I{c=I
}else{aL= *_i32(a,uint32(aJ)+16)
c=aL
}
}
}
}
m.G0=n+16
p=c
}
}
}
d=p
}
}
}
}
return d
}
func Fn37254(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,c,b int32
d= *(*int32)(unsafe.Add(a,_consts[195]))
if d==0{goto c
}
d:c= -1
if l0==0{b=c
goto b
}
switch l1-1{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
case 4:goto i
default:b=c
}
b:return b
c:e=Fn38022(m,4)
a=m.M
*(*int32)(unsafe.Add(a,_consts[195]))=e
goto d
a:b=0
goto b
i: *_i32(a,uint32(l0)+16)=8010
goto a
h: *_i32(a,uint32(l0)+12)=8010
goto a
g: *_i32(a,uint32(l0)+8)=8010
goto a
f: *_i32(a,uint32(l0)+4)=8010
goto a
e: *_i32(a,uint32(l0))=8010
goto a
}
func Fn37290(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
b=e-16
m.G0=b
if l0==0{goto a
}
if l1==0{goto a
}
if l2==0{goto a
}
if l3==0{goto a
}
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+4)=l3
f= *(*int32)(unsafe.Add(a,_consts[196]))
g= *(*int32)(unsafe.Add(a,_consts[197]))
m.T0[g].(func(*base.Module,int32,int32,int32))(m,f,9732536,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
Fn37164(m,l1,l3,l2,23575)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
b:return
}
func Fn37458(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,c,h,d,e,f int32
b=Fn38022(m,76)
a=m.M
if b==0{g= *(*int32)(unsafe.Add(a,_consts[69]))
if l2!=0{*_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=1
}else{}
return b
}
c=0
*_i32(a,uint32(b)+60)=c
*_i64(a,uint32(b)+52)=0
*_u8(a,uint32(b)+16)=uint8(c)
h=1
*_u8(a,uint32(b)+4)=uint8(h)
*_i32(a,uint32(b))=l2
if l1==65535{d=8
}else{d=9
}
*_i32(a,uint32(b)+12)=d
e=9
if uint32(e)<=uint32(l1-1){f=e
}else{f=l1
}
*_i32(a,uint32(b)+8)=f
return b
}
func Fn37465(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,c,d,e,f int32
b=Fn38022(m,76)
a=m.M
if b==0{g= *(*int32)(unsafe.Add(a,_consts[69]))
if l2!=0{*_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=1
}else{}
return b
}
c=0
*_i32(a,uint32(b)+60)=c
*_i64(a,uint32(b)+52)=0
*_u8(a,uint32(b)+16)=uint8(c)
*_u8(a,uint32(b)+4)=uint8(c)
*_i32(a,uint32(b))=l2
if l1==65535{d=8
}else{d=9
}
*_i32(a,uint32(b)+12)=d
e=9
if uint32(e)<=uint32(l1-1){f=e
}else{f=l1
}
*_i32(a,uint32(b)+8)=f
return b
}
func Fn37535(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d int64
var e,g,h,i,j,k,l,b,c,n,f int32
d=0
*_i64(a,uint32(l0)+16)=d
*_i64(a,uint32(l0)+32)=d
e=l0+16
g=int32(*_u8(a,uint32(l0)+4))
if g==1{goto a
}
k=Fn15062(m,e,0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
b=k
c:if b!=0{goto d
}
e:return base.B2i32(b==0)
a:h= *_i32(a,uint32(l0)+8)
i=Fn15057(m,e,h,30)
a=m.M
j=m.ExcPending
if j==0{b=i
goto c
}
b:return 0
d:c= *_i32(a,uint32(l0))
if uint32(b+7)<=11{goto f
}
f=20
g:if c!=0{goto h
}
i:goto e
f:n=int32(*_u8(a,uint32(b)+uint32(_consts[198])))
f=n
goto g
h: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c))=f
goto i
}
func Fn37583(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,g,h,a int32
c=11
if l0==0{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if 4<uint32(d){a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if 4<uint32(e){a=c
}else{if 4<uint32(d+e){a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+20))
if 4<uint32(f){a=c
}else{g=(f*5+e)*9+d
*(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(g)
h= *(*int32)(unsafe.Add(b,uint32(l0)))
*(*int32)(unsafe.Add(b,uint32(l1)+1))=h
a=0
}
}
}
}
}
return a
}
func Fn37649(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int64
switch l1-1{case 0:goto a
default:case 3:goto b
case 9:goto c
}
d:return
c: *_i64(a,uint32(l0)+96)=0
b= *(*int64)(unsafe.Add(a,_consts[199]))
*_i64(a,uint32(l0)+88)=b
c= *(*int64)(unsafe.Add(a,_consts[200]))
*_i64(a,uint32(l0)+80)=c
d= *(*int64)(unsafe.Add(a,_consts[201]))
*_i64(a,uint32(l0)+72)=d
e= *(*int64)(unsafe.Add(a,_consts[202]))
*_i64(a,uint32(l0)+64)=e
goto d
b: *_i64(a,uint32(l0)+64)=0
return
a: *_i32(a,uint32(l0)+64)=0
return
}
func Fn37963(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,i,b,f,g,j,h,c,k,l,n,d int32
e=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=l2
f= -1
g=Fn37964(m,e,e,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if g<0{d=f
goto b
}
h=g+1
c=Fn38022(m,h)
a=m.M
*_i32(a,uint32(l0))=c
if c==0{d=f
goto b
}
k= *_i32(a,uint32(b)+12)
l=Fn37964(m,c,h,l1,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=l
b:m.G0=b+16
return d
a:return 0
}
func Fn37979(m*base.Module,l0 int32,l1 int32,l2 int32)int64{b:=m.M
var d,a,c,e,f,g,h int32
var i int64
d=m.G0
a=d-128
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+40))=l0
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
c= -1
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)+96))=0
*(*int64)(unsafe.Add(b,uint32(a)+104))=base.I64_extend_i32_s(l0-l0)
*(*int32)(unsafe.Add(b,uint32(a)+92))=c
i=Fn37977(m,a,l2,1,int64(-9223372036854775807-1))
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if l1!=0{f= *(*int32)(unsafe.Add(b,uint32(a)+104))
g= *(*int32)(unsafe.Add(b,uint32(a)+4))
h= *(*int32)(unsafe.Add(b,uint32(a)+40))
*(*int32)(unsafe.Add(b,uint32(l1)))=f+(l0+(g-h))
}else{}
m.G0=a+128
return i
}
func Fn37980(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,a,c,e,f,g,h int32
var i int64
d=m.G0
a=d-128
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+40))=l0
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
c= -1
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)+96))=0
*(*int64)(unsafe.Add(b,uint32(a)+104))=base.I64_extend_i32_s(l0-l0)
*(*int32)(unsafe.Add(b,uint32(a)+92))=c
i=Fn37977(m,a,l2,1,4294967295)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if l1!=0{f= *(*int32)(unsafe.Add(b,uint32(a)+104))
g= *(*int32)(unsafe.Add(b,uint32(a)+4))
h= *(*int32)(unsafe.Add(b,uint32(a)+40))
*(*int32)(unsafe.Add(b,uint32(l1)))=f+(l0+(g-h))
}else{}
m.G0=a+128
return base.I32_wrap_i64(i)
}
func Fn37981(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,a,c,e,f,g,h int32
var i int64
d=m.G0
a=d-128
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+40))=l0
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
c= -1
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)+96))=0
*(*int64)(unsafe.Add(b,uint32(a)+104))=base.I64_extend_i32_s(l0-l0)
*(*int32)(unsafe.Add(b,uint32(a)+92))=c
i=Fn37977(m,a,l2,1,2147483648)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if l1!=0{f= *(*int32)(unsafe.Add(b,uint32(a)+104))
g= *(*int32)(unsafe.Add(b,uint32(a)+4))
h= *(*int32)(unsafe.Add(b,uint32(a)+40))
*(*int32)(unsafe.Add(b,uint32(l1)))=f+(l0+(g-h))
}else{}
m.G0=a+128
return base.I32_wrap_i64(i)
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
