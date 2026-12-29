//go:build !arm64 && !amd64

package p266
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p265"
"math"
"unsafe"
)
func Fn128(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,b,z,l,A,h,i,n,o,p,d,q,e,r,c,B int32
var s,C,j,k,t,u,v,f,w,g,x,D int32
y=int32(*_u8(a,uint32(l1)))
if y!=2{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[0]))
if l1==b{goto a
}
z=int32(*_u8(a,uint32(b)+16))
if z&1!=0{goto d
}
p=l1
e:d= *_i32(a,uint32(p)+8)
q=base.B2i32(d==b)
if d==b{e=q
goto b
}
if d!=0{p=d
goto e
}
e=q
b:r=e
f:if r!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[1]))
if l1==c{goto a
}
B=int32(*_u8(a,uint32(c)+16))
if B&1!=0{goto g
}
v=l1
h:f= *_i32(a,uint32(v)+8)
w=base.B2i32(f==c)
if f==c{g=w
goto c
}
if f!=0{v=f
goto h
}
g=w
c:x=g
i:if x!=0{goto a
}
Fn13872(m,1,8587038,0)
a=m.M
D=m.ExcPending
if D!=0{goto j
}
base.Wasm_trap_unreachable()
for{}
a:return 0
d:l= *_i32(a,uint32(l1)+312)
if l==0{goto k
}
A= *_i32(a,uint32(l1)+328)
h=A
i=l-1
l:n= *_i32(a,uint32(h))
o=base.B2i32(n==b)
if n==b{e=o
goto b
}
if i!=0{h=h+4
i=i-1
goto l
}
e=o
goto b
k:r=0
goto f
g:s= *_i32(a,uint32(l1)+312)
if s==0{goto m
}
C= *_i32(a,uint32(l1)+328)
j=C
k=s-1
n:t= *_i32(a,uint32(j))
u=base.B2i32(t==c)
if t==c{g=u
goto c
}
if k!=0{j=j+4
k=k-1
goto n
}
g=u
goto c
m:x=0
goto i
j:return 0
}
func Fn150(m*base.Module,l0 int32)int32{a:=m.M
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
*_i64(a,uint32(d)+24)=k
*_i64(a,uint32(d)+16)=k
*_i64(a,uint32(d)+8)=k
*_i64(a,uint32(d))=k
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
V= *(*int32)(unsafe.Add(a,_consts[2]))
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
a:return l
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
func Fn159(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,f,e,g,h,i,j,k,l,n,b,c,o,p,q,r int32
var s,t,u,v,w,x,y,z int64
d=0
f=m.G0
e=f-16
m.G0=e
g= *_i32(a,uint32(l1)+16)
switch g-3{case 0:goto c
default:b=d
case 2:goto d
case 4:goto e
case 5:goto f
case 8:goto g
case 13:goto h
case 15:goto i
}
a:c=b
b:if c!=0{goto j
}
Fn13569(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto k
}
l:m.G0=e+16
return
h:y= *_i64(a,uint32(l1)+20)
z= *_i64(a,uint32(l1+28))
b=base.B2i32(y^6874010861743337065|(z^7310575178854198885)==0)
goto a
i:v= *_i64(a,uint32(l1)+20)
w= *_i64(a,uint32(l1+28))
x=int64(*_u16(a,uint32(l1+36)))
c=base.B2i32(v^6874010861743337065|(w^7017839073089909875)|(x^25972)==0)
goto b
g:t= *_i64(a,uint32(l1)+20)
u= *_i64(a,uint32(l1+23))
if t^7954890152741135730|(u^8315161612809040501)!=0{b=d
goto a
}
c=1
goto b
f:s= *_i64(a,uint32(l1)+20)
if s!=7809653462537629289{b=d
goto a
}
c=1
goto b
c:l=int32(*_u16(a,uint32(l1)+20))
n=int32(*_u8(a,uint32(l1+22)))
if l^28261|(n^100)!=0{b=d
goto a
}
c=1
goto b
e:j= *_i32(a,uint32(l1)+20)
k= *_i32(a,uint32(l1+23))
if j^1920103779|(k^1953391986)!=0{b=d
goto a
}
c=1
goto b
d:h= *_i32(a,uint32(l1)+20)
i=int32(*_u8(a,uint32(l1+24)))
if h^1918989427|(i^116)!=0{b=d
goto a
}
c=1
goto b
j:o= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(o)+4)
*_i32(a,uint32(e)+4)=l1
*_i32(a,uint32(e))=p
Fn13876(m,0,9200381,e)
a=m.M
q=m.ExcPending
if q==0{goto l
}
k:return
}
func Fn184(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,h,i,j,c,k,l int32
var d,e,f,n int64
_=k
g=m.G0
b=g-16
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h!=0{goto a
}
j=m.G0
c=j-16
m.G0=c
if b!=0{goto b
}
c:m.G0=c+16
n= *_i64(a,uint32(b))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=n
d:m.G0=b+16
return
a:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{goto d
}
return
b: *_i64(a,uint32(c)+8)=0
k=Fn37745(m,0,1000,c+8)
a=m.M
d= *_i64(a,uint32(c)+8)
e=1000000000
f=base.I64_div_u_s(d,e)
*_i64(a,uint32(b))=f
l=base.I32_div_u_s(base.I32_wrap_i64(d-f*e),int32(1000))
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(l)
goto c
}
func Fn302(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,g,w,x,h,y,z,A,B,i,c,d,e,j,C int32
var k,l,n,o,p,b,f int32
var q,r,s,t int64
u=int32(*_u8(a,uint32(l0)+8))
if u!=8{goto b
}
v=int32(*_u8(a,uint32(l1)+8))
if v!=8{goto b
}
g= *_i32(a,uint32(l0))
w= *_i32(a,uint32(g)+20)
x= *_i32(a,uint32(w)+96)
h= *_i32(a,uint32(l1))
y= *_i32(a,uint32(h)+20)
z= *_i32(a,uint32(y)+96)
if x==z{goto d
}
b:A=Fn13586(m,l0,l1)
a=m.M
B=m.ExcPending
if B!=0{goto e
}
return A
d:i=16
c=g-i
d=h-i
e=1
j=int32(*_u8(a,uint32(d)+12))
C=int32(*_u8(a,uint32(c)+12))
if C==e{goto f
}
if j&1!=0{b=e
goto a
}
s= *_i64(a,uint32(c))
t= *_i64(a,uint32(d))
if uint64(s)<uint64(t){goto g
}
if uint64(t)<uint64(s){b=e
goto a
}
o= *_i32(a,uint32(c)+8)
p= *_i32(a,uint32(d)+8)
if uint32(o)<uint32(p){b= -1
goto a
}
b=base.B2i32(uint32(p)<uint32(o))
a:f=b
c:return f
e:return 0
f:k= -1
if j&1==0{b=k
goto a
}
q= *_i64(a,uint32(d))
r= *_i64(a,uint32(c))
if uint64(q)<uint64(r){b=k
goto a
}
if uint64(r)<uint64(q){b=1
goto a
}
l= *_i32(a,uint32(d)+8)
n= *_i32(a,uint32(c)+8)
if uint32(l)<uint32(n){b= -1
goto a
}
f=base.B2i32(uint32(n)<uint32(l))
goto c
g:f= -1
goto c
}
func Fn304(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,d,S,k,T,o,g,l,U,p,V,W,q,h,r int32
var X,e,f,s,Y,n,t,u,Z,v,aa,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,ab int32
var P,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4- -64)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
P=0
*_i64(a,uint32(d)+8)=P
*_i64(a,uint32(d))=P
k=d+16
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
l=d+48
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[2]))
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
a: *_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
ab=0
*_u8(a,uint32(d)+12)=uint8(ab)
return k
b:return 0
c:q=l0+32
goto d
e:e=l
f=h
i:s=4
Y= *_i32(a,uint32(f+s))
n= *_i32(a,uint32(f))
t=8
u= *_i32(a,uint32(f+t))
*_i32(a,uint32(e+t))=u
*_i32(a,uint32(e+s))=Y
*_i32(a,uint32(e))=n
if u&65280!=0{goto j
}
k:v=12
aa= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=aa
w=16
x=f+w
if x!=r{e=e+w
f=x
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
func Fn408(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
var i int64
b=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if b!=0{goto a
}
b:c=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
if c!=0{goto c
}
d:i=int64(*(*uint32)(unsafe.Add(a,_consts[11])))
g=Fn13312(m,28010096,i)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
return g
a: *(*int32)(unsafe.Add(a,_consts[4]))=0
*(*int32)(unsafe.Add(a,_consts[5]))=10313
*(*int32)(unsafe.Add(a,_consts[6]))=0
*(*int32)(unsafe.Add(a,_consts[7]))=0
goto b
c:Fn13313(m,27964192)
a=m.M
d=m.ExcPending
if d==0{e= *(*int32)(unsafe.Add(a,_consts[9]))
*(*int32)(unsafe.Add(a,_consts[10]))=e
f=0
*(*uint8)(unsafe.Add(a,_consts[8]))=uint8(f)
goto d
}
e:return 0
}
func Fn423(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,h,c,g,d,i,j,e,f,k int32
b=0
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(c)+12)=l2
if l0==b{e=b
f=b
}else{g=0
d= *_i32(a,uint32(l0)+36)
if d==g{e=b
f=g
}else{i= *_i32(a,uint32(d)+32)
j= *_i32(a,uint32(d)+28)
e=i
f=j
}
}
Fn421(m,1,l0,l1,l2,f,e)
a=m.M
k=m.ExcPending
if k!=0{return
}
m.G0=c+16
return
}
func Fn424(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,h,c,g,d,i,j,e,f,k int32
b=0
h=m.G0
c=h-16
m.G0=c
*_i32(a,uint32(c)+12)=l2
if l0==b{e=b
f=b
}else{g=0
d= *_i32(a,uint32(l0)+36)
if d==g{e=b
f=g
}else{i= *_i32(a,uint32(d)+32)
j= *_i32(a,uint32(d)+28)
e=i
f=j
}
}
Fn421(m,2,l0,l1,l2,f,e)
a=m.M
k=m.ExcPending
if k!=0{return
}
m.G0=c+16
return
}
func Fn442(m*base.Module,l0 int32)int32{a:=m.M
var n,v,w,x,f,o,y,b,g,z,p,h,q,c,d,r int32
var A,B,s,i,t,j,e,C,D,E,k int32
var u,F,G,l,H int64
_,_=y,F
n=0
v=int32(*_u8(a,uint32(l0)+8))
if v!=8{k=n
goto b
}
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+16)
f=x
e:o= *_i32(a,uint32(f)+8)
if o!=0{f=o
goto e
}
y=27964192
b= *_i32(a,uint32(f)+4)
u= *_i64(a,uint32(b)+8)
if u==0{goto f
}
l=u
g:g= *(*int32)(unsafe.Add(a,_consts[12]))
z= *(*int32)(unsafe.Add(a,_consts[13]))
p= *_i32(a,uint32(g+(z|base.I32_wrap_i64(l))<<2))
if p== -1{goto h
}
h=p+g
q= *_i32(a,uint32(h)+24)
if q==b{j=h
goto c
}
c=h
d=q
i:H= *_i64(a,uint32(c)+16)
if H!=l{goto a
}
if d==0{goto a
}
r= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(b)+16)
if r!=A{goto a
}
B=Fn37983(m,d+20,b+20,r)
a=m.M
if B==0{j=c
goto c
}
a:s= *_i32(a,uint32(c)+12)
if s== -1{goto j
}
i=s+g
t= *_i32(a,uint32(i)+24)
if t!=b{c=i
d=t
goto i
}
j=i
c:e=j
d:if e==0{k=n
goto b
}
C= *_i32(a,uint32(e))
D=m.T0[C].(func(*base.Module,int32)int32)(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto k
}
k=D
b:return k
f:F=Fn13772(m,b)
a=m.M
G= *_i64(a,uint32(b)+8)
l=G
goto g
h:e=0
goto d
j:e=0
goto d
k:return 0
}
func Fn591(m*base.Module,l0 int64)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,b int32
c=0
if 10<uint64(l0){b=c
goto a
}
d=base.I32_wrap_i64(l0)
if int32(1)<<(uint(d)%32)&49!=0{b=c
goto a
}
e= *_i32(a,uint32(d<<2)+uint32(_consts[14]))
f=Fn19043(m,e,1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if f!=0{b=f
goto a
}
h= *(*int32)(unsafe.Add(a,_consts[15]))
i= *(*int32)(unsafe.Add(a,_consts[16]))
j=Fn18003(m,h,e,i)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
b=j
a:return b
b:return 0
}
func Fn772(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,c,g,d,h,i int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto c
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-12))
if c!=0{goto d
}
a:d=0
Fn13876(m,d,9048417,d)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
return
c:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
b:return
e:Fn13517(m,c+40,b-16,368)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
*_i32(a,uint32(l1)+8)=3
return
d:g=int32(*_u8(a,uint32(b-8)))
if g!=0{goto e
}
goto a
goto a
}
func Fn797(m*base.Module,l0 int32)int32{a:=m.M
var R,S,g,T,l,f,n,U,q,h,o,V,r,W,X,s int32
var i,t,Y,d,e,u,Z,p,v,w,aa,x,ab,y,z,A int32
var j,B,k,C,D,E,F,G,H,b,c,I,J,K,L,N int32
var O,P,Q int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+16)
g=Fn11462(m,(R-int32(uint32(S^-1)>>30)&1)<<4+120)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
l=0
base.MemoryFill(m,g,l,int32(72))
f=g+40
*_u8(a,uint32(f)+20)=uint8(l)
*_i32(a,uint32(f)+16)=377
*_i32(a,uint32(f)+12)=4
*_i32(a,uint32(f)+8)=l
*_i64(a,uint32(f))=0
n=g+72
Fn13598(m,n,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
q=0
*_i32(a,uint32(n)+24)=q
h= *_i32(a,uint32(l0)+24)
if h==q{goto a
}
o=g+104
V=int32(*_u8(a,uint32(l0)+19))
if V&2==0{goto c
}
r= *_i32(a,uint32(l0)+216)
if r==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[2]))
X= *_i32(a,uint32(W+r))
s=X
d:i= *_i32(a,uint32(s))
t=i+h<<4
Y=int32(*_u8(a,uint32(l0)))
if Y!=1{goto e
}
A=h&3
if A!=0{goto f
}
G=o
H=i
g:if uint32((h-1)&268435455)<3{goto a
}
b=G
c=H
h:ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(c))
*_i64(a,uint32(b))=af
I=24
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=16
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=40
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=32
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N=48
ak= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=ak
O=56
al= *_i64(a,uint32(c+O))
*_i64(a,uint32(b+O))=al
P= -64
Q=c-P
if Q!=t{b=b-P
c=Q
goto h
}
a:return n
b:return 0
c:s=l0+32
goto d
e:d=o
e=i
i:u=4
Z= *_i32(a,uint32(e+u))
p= *_i32(a,uint32(e))
v=8
w= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=w
*_i32(a,uint32(d+u))=Z
*_i32(a,uint32(d))=p
if w&65280!=0{goto j
}
k:x=12
ab= *_i32(a,uint32(e+x))
*_i32(a,uint32(d+x))=ab
y=16
z=e+y
if z!=t{d=d+y
e=z
goto i
}
goto a
j:aa= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aa+1
goto k
f:j=o
B=A
k=i
l:ac= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=ac
ad= *_i64(a,uint32(k))
*_i64(a,uint32(j))=ad
C=16
D=j+C
E=k+C
F=B-1
if F!=0{j=D
B=F
k=E
goto l
}
G=D
H=E
goto g
}
func Fn901(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,c,g,d,h int32
var b int64
e= *_i32(a,uint32(l0))
b=Fn13420(m,l1,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b<0{goto b
}
if b&(b-1)!=0{goto c
}
*(*int64)(unsafe.Add(a,_consts[17]))=b
return 0
a:return 0
b:c=0
Fn10898(m,c,16,8668620,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return-1
c:d=0
Fn10898(m,d,16,9412950,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return-1
}
func Fn978(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,f,S,k,T,o,g,l,U,p,V,W,q,h,r int32
var X,d,e,s,Y,n,t,u,Z,v,aa,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O int32
var P,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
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
V= *(*int32)(unsafe.Add(a,_consts[2]))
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
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
G=24
af= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=af
H=16
ag= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ag
I=40
ah= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ah
J=32
ai= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ai
K=48
aj= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=aj
L=56
ak= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=ak
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a: *_i32(a,uint32(f)+4)=1
return k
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
l:ab= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ab
ac= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ac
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
func Fn1056(m*base.Module,l0 int32){a:=m.M
var d,g,e,b,f,c,h int32
d= *_i32(a,uint32(l0)+8)
g=int32(*_u8(a,uint32(d)))
if g!=0{goto a
}
e= *_i32(a,uint32(l0))
if uint32(e)<2{goto a
}
b=d+1
f=e
b: *_i32(a,uint32(l0)+8)=b
c=f-1
*_i32(a,uint32(l0))=c
h=int32(*_u8(a,uint32(b)))
if h!=0{goto a
}
if 2<=uint32(c){b=b+1
f=c
goto b
}
a:return
}
func Fn1057(m*base.Module,l0 int32){a:=m.M
var c,f,g,d,h,b,e,i int32
c= *_i32(a,uint32(l0)+4)
if c==0{goto a
}
f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0))
d=f+g
h=int32(*_u8(a,uint32(d+c-1)))
if h!=0{goto a
}
b=c-1
b: *_i32(a,uint32(l0)+4)=b
e=b-1
i=int32(*_u8(a,uint32(e+d)))
if i!=0{goto a
}
if b!=0{b=e
goto b
}
a:return
}
func Fn1085(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{b:=m.M
var a,d,e,f,c,g,h,i int32
_=e
a= *(*int32)(unsafe.Add(b,uint32(l1)+8))
if a==0{goto a
}
d=int32(*(*uint8)(unsafe.Add(b,uint32(a)+66)))
if d==1{goto b
}
c:c=0
*(*int32)(unsafe.Add(b,uint32(a)+4))=c
*(*uint8)(unsafe.Add(b,uint32(a)+66))=uint8(c)
g= *(*int32)(unsafe.Add(b,uint32(a)+48))
*(*int32)(unsafe.Add(b,uint32(a)))=g
h= *(*int32)(unsafe.Add(b,uint32(a)+52))
*(*int32)(unsafe.Add(b,uint32(a)+16))=h
i= *(*int32)(unsafe.Add(b,uint32(a)+60))
*(*int32)(unsafe.Add(b,uint32(a)+20))=i
return c
a:return-1
b:e=Fn15065(m,a)
b=m.M
f=m.ExcPending
if f==0{goto c
}
return 0
}
func Fn1153(m*base.Module,l0 int32){a:=m.M
var c,b,d,f,e,g,h,i int32
c= *_i32(a,uint32(l0))
b= *_i32(a,uint32(c))
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto a
}
f= *_i32(a,uint32(b))
e=f-1
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if d&128!=0{goto c
}
Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
a:Fn11415(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
return
c:Fn38023(m,b)
a=m.M
Fn11415(m,c)
a=m.M
g=m.ExcPending
if g==0{return
}
b:return
}
func Fn1514(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,p,b,q,d,f,h,i,j,r,k,l,n,s,c int32
var t,o,u,v int32
e=0
if l0==e{b=e
goto b
}
g= *_i32(a,uint32(l0))
if g==0{b=e
goto b
}
p= *_i32(a,uint32(g))
b=p
b:if b==0{goto e
}
d= *_i32(a,uint32(b)+32)
f= *_i32(a,uint32(b)+8)
if d==0{goto a
}
h= *_i32(a,uint32(d)+44)
if h==0{goto c
}
i= *_i32(a,uint32(h)+48)
if i==0{goto c
}
j=Fn15177(m,i,f)
a=m.M
if j!=0{c=j
goto d
}
c:r= *_i32(a,uint32(d)+40)
if r==1{goto a
}
k= *_i32(a,uint32(d)+48)
if k==0{goto a
}
l= *_i32(a,uint32(k)+48)
if l==0{goto a
}
n=Fn15177(m,l,f)
a=m.M
if n!=0{c=n
goto d
}
a:s=Fn15111(m,f)
a=m.M
c=s
d: *_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=c
if c!=0{goto f
}
o=0
g: *_i32(a,uint32(b)+40)=o
u=Fn1614(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto h
}
return u
e:Fn1428(m,11,1)
a=m.M
q=m.ExcPending
if q==0{return-1
}
h:return 0
f:t= *_i32(a,uint32(c)+40)
o=t
goto g
}
func Fn1515(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,p,b,q,d,f,h,i,j,r,k,l,n,s,c int32
var t,o,u,v int32
e=0
if l0==e{b=e
goto b
}
g= *_i32(a,uint32(l0))
if g==0{b=e
goto b
}
p= *_i32(a,uint32(g))
b=p
b:if b==0{goto e
}
d= *_i32(a,uint32(b)+32)
f= *_i32(a,uint32(b)+8)
if d==0{goto a
}
h= *_i32(a,uint32(d)+44)
if h==0{goto c
}
i= *_i32(a,uint32(h)+48)
if i==0{goto c
}
j=Fn15177(m,i,f)
a=m.M
if j!=0{c=j
goto d
}
c:r= *_i32(a,uint32(d)+40)
if r==1{goto a
}
k= *_i32(a,uint32(d)+48)
if k==0{goto a
}
l= *_i32(a,uint32(k)+48)
if l==0{goto a
}
n=Fn15177(m,l,f)
a=m.M
if n!=0{c=n
goto d
}
a:s=Fn15111(m,f)
a=m.M
c=s
d: *_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=c
if c!=0{goto f
}
o=0
g: *_i32(a,uint32(b)+40)=o
u=Fn1596(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto h
}
return u
e:Fn1428(m,11,1)
a=m.M
q=m.ExcPending
if q==0{return-1
}
h:return 0
f:t= *_i32(a,uint32(c)+40)
o=t
goto g
}
func Fn1516(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,g,p,b,q,d,f,h,i,j,r,k,l,n,s,c int32
var t,o,u,v int32
e=0
if l0==e{b=e
goto b
}
g= *_i32(a,uint32(l0))
if g==0{b=e
goto b
}
p= *_i32(a,uint32(g))
b=p
b:if b==0{goto e
}
d= *_i32(a,uint32(b)+32)
f= *_i32(a,uint32(b)+8)
if d==0{goto a
}
h= *_i32(a,uint32(d)+44)
if h==0{goto c
}
i= *_i32(a,uint32(h)+48)
if i==0{goto c
}
j=Fn15177(m,i,f)
a=m.M
if j!=0{c=j
goto d
}
c:r= *_i32(a,uint32(d)+40)
if r==1{goto a
}
k= *_i32(a,uint32(d)+48)
if k==0{goto a
}
l= *_i32(a,uint32(k)+48)
if l==0{goto a
}
n=Fn15177(m,l,f)
a=m.M
if n!=0{c=n
goto d
}
a:s=Fn15111(m,f)
a=m.M
c=s
d: *_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=c
if c!=0{goto f
}
o=0
g: *_i32(a,uint32(b)+40)=o
u=Fn1597(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto h
}
return u
e:Fn1428(m,11,1)
a=m.M
q=m.ExcPending
if q==0{return-1
}
h:return 0
f:t= *_i32(a,uint32(c)+40)
o=t
goto g
}
func Fn1566(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
e=Fn11538(m,d,9223099,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=b+16
return
a:return
c:g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(g-16))
i= *_i32(a,uint32(b)+12)
Fn1674(m,h,i,0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn1580(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,j,g,h,i,k,o,l,c,n,p,d int32
e=0
b= *_i32(a,uint32(l0)+36)
if b==e{d=e
goto a
}
f= *_i32(a,uint32(b)+16)
if l1==f{goto c
}
if f&1!=0{goto d
}
j=f
e:if j!=0{d=e
goto a
}
g= *_i32(a,uint32(b)+8)
if g==l1{goto f
}
if g==0{goto g
}
if l1==0{goto h
}
h=g
i=l1
i:k=int32(*_u8(a,uint32(h)))
o=int32(*_u8(a,uint32(i)))
if k!=o{goto j
}
l=1
if k!=0{h=h+l
i=i+l
goto i
}
c=1
b:if c==0{d=e
goto a
}
n=1
p= *_i32(a,uint32(b)+16)
if p!=0{d=n
goto a
}
*_i32(a,uint32(b)+16)=l1
d=n
a:return d
c:return 1
d:j=0
goto e
f:c=1
goto b
g:c=0
goto b
h:c=0
goto b
j:c=0
goto b
}
func Fn1606(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,b,g,h,e,i int32
c=0
if l0==c{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
f= *_i32(a,uint32(d))
b=f
a:if b==0{goto b
}
h= *_i32(a,uint32(b)+4)
switch h-9{case 0,4:goto c
default:}
e= *_i32(a,uint32(b)+32)
if e==0{goto d
}
Fn1735(m,e,l1,l0)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
return 0
b:Fn1428(m,11,1)
a=m.M
g=m.ExcPending
if g==0{return-1
}
e:return 0
c: *_i32(a,uint32(l1)+8)=1
return 0
d:return-1
}
func Fn1696(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var e,b,i,f,c,g,j,d,k,l,n,h,o,p,q int32
e= *_i32(a,uint32(l0)+16)
if e==0{goto a
}
b=Fn1419(m,e,l1)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if b==0{goto a
}
f= *_i32(a,uint32(l0))
c=0
if f==c{d=c
goto c
}
g= *_i32(a,uint32(f))
if g==0{d=c
goto c
}
j= *_i32(a,uint32(g))
d=j
c:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(b)+8)
h=Fn1418(m,d,k,l,n)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if h==0{goto a
}
p= *_i32(a,uint32(l0))
Fn1735(m,h,l2,p)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
return
a: *_i32(a,uint32(l2)+8)=1
return
b:return
}
func Fn1700(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,g,f,b,c,h,d int32
e= *_i32(a,uint32(l1)+16)
if e!=0{goto b
}
g= *_i32(a,uint32(l1)+20)
f=g+12
c:b= *_i32(a,uint32(f))
*_i32(a,uint32(l1)+16)=b
if b==0{goto a
}
c=b
d:h= *_i32(a,uint32(c)+4)
if h==1{goto a
}
d= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l1)+16)=d
if d!=0{c=d
goto d
}
a:return
b:f=e+24
goto c
}
func Fn1713(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h int64
var c,i,l,b,n,j,d,o,k int32
e=0
c=0
if l0==c{b=c
}else{i= *_i32(a,uint32(l0))
if i==0{b=c
}else{l= *_i32(a,uint32(i))
b=l
}
}
if b==0{Fn1428(m,11,1)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
return-1
}
j= *_i32(a,uint32(b)+12)
if j==0{h=e
}else{d=j
f=e
for{o= *_i32(a,uint32(d)+4)
g=f+base.I64_extend_i32_u(base.B2i32(o==1))
k= *_i32(a,uint32(d)+24)
if k!=0{d=k
f=g
continue
}
break
break
}
h=g
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=h
return 0
}
func Fn1750(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,g,b,h,i,e,j,k,l,c int32
var f,n int64
d=0
g=m.G0
b=g-16
m.G0=b
h=int32(*_u8(a,uint32(l1)+8))
if h==10{goto c
}
e=l1
d:j=Fn1766(m,e,b+8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j!=0{c=d
goto b
}
f= *_i64(a,uint32(b)+8)
if f<0{c=d
goto b
}
n=Fn1671(m,l0-16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=base.B2i32(f<n)
b:m.G0=b+16
return c
c:i= *_i32(a,uint32(l1))
e=i+8
goto d
a:return 0
}
func Fn1755(m*base.Module,l0 int32){a:=m.M
var b,e,c,d,f,g,h,i,j int32
b= *_i32(a,uint32(l0-24))
if b==0{goto b
}
e= *_i32(a,uint32(b)+16)
c=e-1
*_i32(a,uint32(b)+16)=c
d=b+16
if c==0{goto c
}
h= *_i32(a,uint32(b)+20)
if h&-1008!=0{goto b
}
Fn13207(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b:Fn1741(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
c:Fn13596(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn1741(m,l0)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn2032(m*base.Module,l0 int32){a:=m.M
var d,c,e,f,g,b,h int32
d= *_i32(a,uint32(l0)+80)
c=d+1
*_i32(a,uint32(l0)+80)=c
e= *_i32(a,uint32(l0)+88)
f= *_i32(a,uint32(e)+12)
if uint32(c)<uint32(f){g= *_i32(a,uint32(l0)+84)
b=g+32
for{*_i32(a,uint32(l0)+84)=b
h=int32(*_u8(a,uint32(b+8)))
if h==0{b=b+32
continue
}
break
break
}
}else{}
return
}
func Fn2042(m*base.Module,l0 int32){a:=m.M
var b,e,c,f,g,h,d,i int32
b= *_i32(a,uint32(l0)+84)
e= *_i32(a,uint32(b)+8)
if e==0{goto b
}
c=l0+48
f= *_i32(a,uint32(l0)+88)
Fn1988(m,b,c,f)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
h=int32(*_u8(a,uint32(l0)+57))
if h==0{goto a
}
d= *_i32(a,uint32(c))
i= *_i32(a,uint32(d))
*_i32(a,uint32(d))=i-1
a: *_i64(a,uint32(l0)+96)=0
return
b: *_i32(a,uint32(l0)+56)=0
goto a
c:return
}
func Fn2110(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,c,g int32
d= *_i32(a,uint32(l0)+28)
if d!=0{Fn11501(m)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+20)
c= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=c
*_i32(a,uint32(l1)+4)=f
*_i32(a,uint32(l1))=b
if c&65280!=0{g= *_i32(a,uint32(b))
*_i32(a,uint32(b))=g+1
}else{}
return
}
func Fn2157(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,b,j,k,l int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-8))
g= *_i32(a,uint32(f))
h=Fn1939(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=Fn11470(m,1,4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b))=h
if b!=0{goto c
}
*_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
c:k=Fn2014(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=k
return
}
func Fn2202(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f,g int32
c=m.G0
a=c-32
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+16))=8466341
Fn9007(m,2,a+16)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9433440
*(*int32)(unsafe.Add(b,uint32(a)))=8741170
Fn9007(m,2,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn9008(m)
b=m.M
g=m.ExcPending
if g==0{m.G0=a+32
return
}
a:return
}
func Fn2250(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,f,c,g,h,d int32
e=m.G0
a=e-16
m.G0=a
f= *(*int32)(unsafe.Add(b,uint32(l1)+28))
c=f&3968
if base.I32_popcnt(c)==1{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=c
Fn2270(m,l0,0,9538119,a)
b=m.M
h=m.ExcPending
if h!=0{goto b
}
d= -1
c:m.G0=a+16
return d
a:g=int32(*(*uint8)(unsafe.Add(b,uint32(base.I32_ctz(c))+uint32(_consts[18]))))
d=g
goto c
b:return 0
}
func Fn2368(m*base.Module,l0 int32)int32{a:=m.M
var P,Q,f,R,k,S,o,g,l,T,p,U,V,q,h,r int32
var W,d,e,s,X,n,t,u,Y,v,Z,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj int64
P= *_i32(a,uint32(l0)+24)
Q= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(P-int32(uint32(Q^-1)>>30)&1)<<4+56)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i64(a,uint32(f))=0
*_i32(a,uint32(f))=0
k=f+8
Fn13598(m,k,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
l=f+40
T=int32(*_u8(a,uint32(l0)+19))
if T&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
U= *(*int32)(unsafe.Add(a,_consts[2]))
V= *_i32(a,uint32(U+p))
q=V
d:h= *_i32(a,uint32(q))
r=h+g<<4
W=int32(*_u8(a,uint32(l0)))
if W!=1{goto e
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
h:ac= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ac
ad= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ad
G=24
ae= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ae
H=16
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=40
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=32
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=48
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=56
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a: *_i32(a,uint32(f)+28)=27976012
return k
b:return 0
c:q=l0+32
goto d
e:d=l
e=h
i:s=4
X= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=X
*_i32(a,uint32(d))=n
if u&65280!=0{goto j
}
k:v=12
Z= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=Z
w=16
x=e+w
if x!=r{d=d+w
e=x
goto i
}
goto a
j:Y= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Y+1
goto k
f:i=l
z=y
j=h
l:aa= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=aa
ab= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ab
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
func Fn2371(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f,g int32
c=m.G0
a=c-32
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+16))=8466894
Fn9007(m,2,a+16)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8466881
Fn9007(m,2,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn9008(m)
b=m.M
g=m.ExcPending
if g==0{m.G0=a+32
return
}
a:return
}
func Fn2434(m*base.Module,l0 int32)int32{a:=m.M
var P,Q,f,R,k,S,o,g,l,T,p,U,V,q,h,r int32
var W,d,e,s,X,n,t,u,Y,v,Z,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj int64
P= *_i32(a,uint32(l0)+24)
Q= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(P-int32(uint32(Q^-1)>>30)&1)<<4+56)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i64(a,uint32(f))=0
*_i32(a,uint32(f))=0
k=f+8
Fn13598(m,k,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
l=f+40
T=int32(*_u8(a,uint32(l0)+19))
if T&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
U= *(*int32)(unsafe.Add(a,_consts[2]))
V= *_i32(a,uint32(U+p))
q=V
d:h= *_i32(a,uint32(q))
r=h+g<<4
W=int32(*_u8(a,uint32(l0)))
if W!=1{goto e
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
h:ac= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ac
ad= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ad
G=24
ae= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ae
H=16
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=40
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=32
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=48
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=56
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a: *_i32(a,uint32(f)+28)=27976228
return k
b:return 0
c:q=l0+32
goto d
e:d=l
e=h
i:s=4
X= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=X
*_i32(a,uint32(d))=n
if u&65280!=0{goto j
}
k:v=12
Z= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=Z
w=16
x=e+w
if x!=r{d=d+w
e=x
goto i
}
goto a
j:Y= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Y+1
goto k
f:i=l
z=y
j=h
l:aa= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=aa
ab= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ab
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
func Fn2580(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,f,b,g,c,h,i,j int32
var e,k,l int64
_=h
d=0
f=m.G0
b=f-32
m.G0=b
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+12)=l1
g=m.G0
c=g-16
m.G0=c
*_i64(a,uint32(c)+8)=0
e=1000000000
h=Fn37745(m,d,e,c+8)
a=m.M
k= *_i64(a,uint32(c)+8)
l=base.I64_div_u_s(k,e)
m.G0=c+16
i=Fn14000(m)
a=m.M
*_i32(a,uint32(b)+28)=i*base.I32_wrap_i64(l)
j=Fn2581(m,l0,b+12)
a=m.M
m.G0=b+32
return j
}
func Fn2613(m*base.Module,l0 float64,l1 float64)float64{var b,a,c float64
b=float64(0)
if base.F64_lt(l0,b)!=0{a=base.F64_neg(l0)
}else{a=l0
}
if base.F64_lt(a,float64(1))!=0{c=base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_add(a,a),float64(-3)))),float64(1))
}else{c=b
}
return c
}
func Fn2623(m*base.Module,l0 float64,l1 float64)float64{a:=m.M
var o,d,p,h,i,q,r,s,t,b,e,u,j,k,v,w float64
var x,y,c,z float64
var A,f,l,B,C,g,n,D int32
o=base.F64_div(l0,l1)
d=base.F64_mul(o,float64(6.283185307179586))
A=m.G0
f=A-16
m.G0=f
l=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32))&2147483647
if uint32(l)<=1072243195{if uint32(l)<1044816030{b=float64(1)
}else{p=Fn37863(m,d,float64(0))
a=m.M
b=p
}
}else{if 2146435072<=uint32(l){b=base.F64_sub(d,d)
}else{B=Fn37864(m,d,f)
a=m.M
h= *_f64(a,uint32(f)+8)
i= *_f64(a,uint32(f))
switch B&3-1{case 0:r=Fn37865(m,i,h,1)
a=m.M
b=base.F64_neg(r)
case 1:s=Fn37863(m,i,h)
a=m.M
b=base.F64_neg(s)
case 2:t=Fn37865(m,i,h,1)
a=m.M
b=t
default:q=Fn37863(m,i,h)
a=m.M
b=q
}
}
}
m.G0=f+16
e=base.F64_mul(o,float64(3.141592653589793))
C=m.G0
g=C-16
m.G0=g
n=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32))&2147483647
if uint32(n)<=1072243195{if uint32(n)<1044816030{c=float64(1)
}else{u=Fn37863(m,e,float64(0))
a=m.M
c=u
}
}else{if 2146435072<=uint32(n){c=base.F64_sub(e,e)
}else{D=Fn37864(m,e,g)
a=m.M
j= *_f64(a,uint32(g)+8)
k= *_f64(a,uint32(g))
switch D&3-1{case 0:w=Fn37865(m,k,j,1)
a=m.M
c=base.F64_neg(w)
case 1:x=Fn37863(m,k,j)
a=m.M
c=base.F64_neg(x)
case 2:y=Fn37865(m,k,j,1)
a=m.M
c=y
default:v=Fn37863(m,k,j)
a=m.M
c=v
}
}
}
m.G0=g+16
z=Fn2606(m,l0,l0)
a=m.M
return base.F64_mul(base.F64_add(base.F64_mul(b,float64(0.07999999821186066)),base.F64_add(base.F64_mul(c,float64(0.5)),float64(0.41999998688697815))),z)
}
func Fn2663(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,c,i,j int32
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g))
c=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,4096)
a=m.M
i=m.ExcPending
if i!=0{return
}
*_i32(a,uint32(b)+4)=4096
*_i32(a,uint32(b))=c
*_i32(a,uint32(b)+24)=c
j=m.G0
m.G0=j+32
return
}
}
func Fn2672(m*base.Module,l0 int32,l1 float64)int32{a:=m.M
var n int64
var b,o,g,h,p,q,r,s,c,t,i,j,u,v,w,x float64
var d float64
var y,e,k,z,A,f,l,B int32
n=0
*_i64(a,uint32(l0)+32)=n
*_i64(a,uint32(l0)+40)=n
b=base.F64_div(base.F64_mul(l1,float64(3.141592653589793)),float64(180))
y=m.G0
e=y-16
m.G0=e
k=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(k)<=1072243195{if uint32(k)<1044816030{c=float64(1)
}else{o=Fn37863(m,b,float64(0))
a=m.M
c=o
}
}else{if 2146435072<=uint32(k){c=base.F64_sub(b,b)
}else{z=Fn37864(m,b,e)
a=m.M
g= *_f64(a,uint32(e)+8)
h= *_f64(a,uint32(e))
switch z&3-1{case 0:q=Fn37865(m,h,g,1)
a=m.M
c=base.F64_neg(q)
case 1:r=Fn37863(m,h,g)
a=m.M
c=base.F64_neg(r)
case 2:s=Fn37865(m,h,g,1)
a=m.M
c=s
default:p=Fn37863(m,h,g)
a=m.M
c=p
}
}
}
m.G0=e+16
*_f64(a,uint32(l0)+24)=c
A=m.G0
f=A-16
m.G0=f
l=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(l)<=1072243195{if uint32(l)<1045430272{d=b
}else{t=Fn37865(m,b,float64(0),0)
a=m.M
d=t
}
}else{if 2146435072<=uint32(l){d=base.F64_sub(b,b)
}else{B=Fn37864(m,b,f)
a=m.M
i= *_f64(a,uint32(f)+8)
j= *_f64(a,uint32(f))
switch B&3-1{case 0:v=Fn37863(m,j,i)
a=m.M
d=v
case 1:w=Fn37865(m,j,i,1)
a=m.M
d=base.F64_neg(w)
case 2:x=Fn37863(m,j,i)
a=m.M
d=base.F64_neg(x)
default:u=Fn37865(m,j,i,1)
a=m.M
d=u
}
}
}
m.G0=f+16
*_f64(a,uint32(l0)+8)=d
*_f64(a,uint32(l0))=c
*_f64(a,uint32(l0)+16)=base.F64_neg(d)
return 1
}
func Fn2782(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h int32
c=m.G0
b=c-32
m.G0=b
Fn9005(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+20)=9066992
*_i32(a,uint32(b)+16)=8466471
Fn9007(m,2,b+16)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=8742443
Fn9007(m,2,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn9008(m)
a=m.M
h=m.ExcPending
if h==0{m.G0=b+32
return
}
a:return
}
func Fn2866(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0))=uint8(b)
c=int32(*_u8(a,uint32(l1)+6))
*_u8(a,uint32(l0)+1)=uint8(c)
d=int32(*_u8(a,uint32(l1)+5))
*_u8(a,uint32(l0)+2)=uint8(d)
e=int32(*_u8(a,uint32(l1)+4))
*_u8(a,uint32(l0)+3)=uint8(e)
f=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+4)=uint8(f)
g=int32(*_u8(a,uint32(l1)+2))
*_u8(a,uint32(l0)+5)=uint8(g)
h=int32(*_u8(a,uint32(l1)+1))
*_u8(a,uint32(l0)+6)=uint8(h)
i=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l0)+7)=uint8(i)
return
}
func Fn2908(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,t,h,u,v,aP,aQ,w,aR,aS,x,aT,aU,y,aV,aW int32
var z,aX,aY,A,aZ,a0,B,a1,a2,C,a3,a4,D,a5,a6,E int32
var a7,a8,F,a9,ba,G,bb,bc,H,bd,be,I,bf,bg,J,bh int32
var bi,K,bj,bk,L,i,j,k,N,l,d,bl,bm,O,P,n int32
var bn,bo,Q,R,bp,bq,S,T,U,V,br,e,W,X,Y,bs int32
var Z,bt,aa,bu,ab,ac,bv,bw,bx,ad,ae,c,af,ag,by,bz int32
var ah,bA,bB,ai,bC,bD,aj,bE,bF,ak,bG,bH,al,bI,bJ,am int32
var bK,bL,an,bM,bN,ao,bO,bP,ap,bQ,bR,aq,bS,bT,ar,bU int32
var bV,as,bW,bX,at,bY,bZ,au,b0,b1,av,b2,b3,aw,o,p int32
var q,ax,r,f,b4,b5,ay,az,s,b6,b7,aA,aB,b8,b9,aC int32
var aD,aE,aF,ca,g,aG,aH,aI,cb,aJ,cc,aK,cd,aL,aM,ce int32
var cf,cg,aN,aO int32
var ch,ci int64
b=l1- -64
t=int32(*_u8(a,uint32(l1)+80))
h=16-t
if h!=0{base.MemoryFill(m,b+t,h,h)
}else{}
u=0
v=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l1)+16)=uint8(v)
aP=int32(*_u8(a,uint32(l1)))
aQ=v^aP
*_u8(a,uint32(l1)+32)=uint8(aQ)
w=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(l1)+17)=uint8(w)
aR=int32(*_u8(a,uint32(l1)+1))
aS=w^aR
*_u8(a,uint32(l1)+33)=uint8(aS)
x=int32(*_u8(a,uint32(b)+2))
*_u8(a,uint32(l1)+18)=uint8(x)
aT=int32(*_u8(a,uint32(l1)+2))
aU=x^aT
*_u8(a,uint32(l1)+34)=uint8(aU)
y=int32(*_u8(a,uint32(b)+3))
*_u8(a,uint32(l1)+19)=uint8(y)
aV=int32(*_u8(a,uint32(l1)+3))
aW=y^aV
*_u8(a,uint32(l1)+35)=uint8(aW)
z=int32(*_u8(a,uint32(b)+4))
*_u8(a,uint32(l1)+20)=uint8(z)
aX=int32(*_u8(a,uint32(l1)+4))
aY=z^aX
*_u8(a,uint32(l1)+36)=uint8(aY)
A=int32(*_u8(a,uint32(b)+5))
*_u8(a,uint32(l1)+21)=uint8(A)
aZ=int32(*_u8(a,uint32(l1)+5))
a0=A^aZ
*_u8(a,uint32(l1)+37)=uint8(a0)
B=int32(*_u8(a,uint32(b)+6))
*_u8(a,uint32(l1)+22)=uint8(B)
a1=int32(*_u8(a,uint32(l1)+6))
a2=B^a1
*_u8(a,uint32(l1)+38)=uint8(a2)
C=int32(*_u8(a,uint32(b)+7))
*_u8(a,uint32(l1)+23)=uint8(C)
a3=int32(*_u8(a,uint32(l1)+7))
a4=C^a3
*_u8(a,uint32(l1)+39)=uint8(a4)
D=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(l1)+24)=uint8(D)
a5=int32(*_u8(a,uint32(l1)+8))
a6=D^a5
*_u8(a,uint32(l1)+40)=uint8(a6)
E=int32(*_u8(a,uint32(b)+9))
*_u8(a,uint32(l1)+25)=uint8(E)
a7=int32(*_u8(a,uint32(l1)+9))
a8=E^a7
*_u8(a,uint32(l1)+41)=uint8(a8)
F=int32(*_u8(a,uint32(b)+10))
*_u8(a,uint32(l1)+26)=uint8(F)
a9=int32(*_u8(a,uint32(l1)+10))
ba=F^a9
*_u8(a,uint32(l1)+42)=uint8(ba)
G=int32(*_u8(a,uint32(b)+11))
*_u8(a,uint32(l1)+27)=uint8(G)
bb=int32(*_u8(a,uint32(l1)+11))
bc=G^bb
*_u8(a,uint32(l1)+43)=uint8(bc)
H=int32(*_u8(a,uint32(b)+12))
*_u8(a,uint32(l1)+28)=uint8(H)
bd=int32(*_u8(a,uint32(l1)+12))
be=H^bd
*_u8(a,uint32(l1)+44)=uint8(be)
I=int32(*_u8(a,uint32(b)+13))
*_u8(a,uint32(l1)+29)=uint8(I)
bf=int32(*_u8(a,uint32(l1)+13))
bg=I^bf
*_u8(a,uint32(l1)+45)=uint8(bg)
J=int32(*_u8(a,uint32(b)+14))
*_u8(a,uint32(l1)+30)=uint8(J)
bh=int32(*_u8(a,uint32(l1)+14))
bi=J^bh
*_u8(a,uint32(l1)+46)=uint8(bi)
K=int32(*_u8(a,uint32(b)+15))
*_u8(a,uint32(l1)+31)=uint8(K)
bj=int32(*_u8(a,uint32(l1)+15))
bk=K^bj
*_u8(a,uint32(l1)+47)=uint8(bk)
i=u
k=u
L=i
j=k
for{N=L&255
l=0
for{d=l1+l
bl=int32(*_u8(a,uint32(N)+uint32(_consts[20])))
bm=int32(*_u8(a,uint32(d)))
O=bl^bm
*_u8(a,uint32(d))=uint8(O)
P=d+1
n=255
bn=int32(*_u8(a,uint32(O&n)+uint32(_consts[20])))
bo=int32(*_u8(a,uint32(P)))
Q=bn^bo
*_u8(a,uint32(P))=uint8(Q)
R=d+2
bp=int32(*_u8(a,uint32(Q&n)+uint32(_consts[20])))
bq=int32(*_u8(a,uint32(R)))
S=bp^bq
*_u8(a,uint32(R))=uint8(S)
T=S&n
U=l+3
if U!=48{N=T
l=U
continue
}
break
break
}
V=j+1
if V!=18{i=T+j
k=V
L=i
j=k
continue
}
break
break
}
br=int32(*_u8(a,uint32(l1)+63))
e=0
W=br
for{X=l1+e
Y=X+48
bs=int32(*_u8(a,uint32(Y)))
Z=b+e
bt=int32(*_u8(a,uint32(Z)))
aa=255
bu=int32(*_u8(a,uint32(bt^W&aa)+uint32(_consts[20])))
ab=bs^bu
*_u8(a,uint32(Y))=uint8(ab)
ac=X+49
bv=int32(*_u8(a,uint32(ac)))
bw=int32(*_u8(a,uint32(Z+1)))
bx=int32(*_u8(a,uint32((bw^ab)&aa)+uint32(_consts[20])))
ad=bv^bx
*_u8(a,uint32(ac))=uint8(ad)
ae=e+2
if ae!=16{e=ae
W=ad
continue
}
break
break
}
c=l1+48
af=0
ag=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(l1)+16)=uint8(ag)
by=int32(*_u8(a,uint32(l1)))
bz=ag^by
*_u8(a,uint32(l1)+32)=uint8(bz)
ah=int32(*_u8(a,uint32(c)+1))
*_u8(a,uint32(l1)+17)=uint8(ah)
bA=int32(*_u8(a,uint32(l1)+1))
bB=ah^bA
*_u8(a,uint32(l1)+33)=uint8(bB)
ai=int32(*_u8(a,uint32(c)+2))
*_u8(a,uint32(l1)+18)=uint8(ai)
bC=int32(*_u8(a,uint32(l1)+2))
bD=ai^bC
*_u8(a,uint32(l1)+34)=uint8(bD)
aj=int32(*_u8(a,uint32(c)+3))
*_u8(a,uint32(l1)+19)=uint8(aj)
bE=int32(*_u8(a,uint32(l1)+3))
bF=aj^bE
*_u8(a,uint32(l1)+35)=uint8(bF)
ak=int32(*_u8(a,uint32(c)+4))
*_u8(a,uint32(l1)+20)=uint8(ak)
bG=int32(*_u8(a,uint32(l1)+4))
bH=ak^bG
*_u8(a,uint32(l1)+36)=uint8(bH)
al=int32(*_u8(a,uint32(c)+5))
*_u8(a,uint32(l1)+21)=uint8(al)
bI=int32(*_u8(a,uint32(l1)+5))
bJ=al^bI
*_u8(a,uint32(l1)+37)=uint8(bJ)
am=int32(*_u8(a,uint32(c)+6))
*_u8(a,uint32(l1)+22)=uint8(am)
bK=int32(*_u8(a,uint32(l1)+6))
bL=am^bK
*_u8(a,uint32(l1)+38)=uint8(bL)
an=int32(*_u8(a,uint32(c)+7))
*_u8(a,uint32(l1)+23)=uint8(an)
bM=int32(*_u8(a,uint32(l1)+7))
bN=an^bM
*_u8(a,uint32(l1)+39)=uint8(bN)
ao=int32(*_u8(a,uint32(c)+8))
*_u8(a,uint32(l1)+24)=uint8(ao)
bO=int32(*_u8(a,uint32(l1)+8))
bP=ao^bO
*_u8(a,uint32(l1)+40)=uint8(bP)
ap=int32(*_u8(a,uint32(c)+9))
*_u8(a,uint32(l1)+25)=uint8(ap)
bQ=int32(*_u8(a,uint32(l1)+9))
bR=ap^bQ
*_u8(a,uint32(l1)+41)=uint8(bR)
aq=int32(*_u8(a,uint32(c)+10))
*_u8(a,uint32(l1)+26)=uint8(aq)
bS=int32(*_u8(a,uint32(l1)+10))
bT=aq^bS
*_u8(a,uint32(l1)+42)=uint8(bT)
ar=int32(*_u8(a,uint32(c)+11))
*_u8(a,uint32(l1)+27)=uint8(ar)
bU=int32(*_u8(a,uint32(l1)+11))
bV=ar^bU
*_u8(a,uint32(l1)+43)=uint8(bV)
as=int32(*_u8(a,uint32(c)+12))
*_u8(a,uint32(l1)+28)=uint8(as)
bW=int32(*_u8(a,uint32(l1)+12))
bX=as^bW
*_u8(a,uint32(l1)+44)=uint8(bX)
at=int32(*_u8(a,uint32(c)+13))
*_u8(a,uint32(l1)+29)=uint8(at)
bY=int32(*_u8(a,uint32(l1)+13))
bZ=at^bY
*_u8(a,uint32(l1)+45)=uint8(bZ)
au=int32(*_u8(a,uint32(c)+14))
*_u8(a,uint32(l1)+30)=uint8(au)
b0=int32(*_u8(a,uint32(l1)+14))
b1=au^b0
*_u8(a,uint32(l1)+46)=uint8(b1)
av=int32(*_u8(a,uint32(c)+15))
*_u8(a,uint32(l1)+31)=uint8(av)
b2=int32(*_u8(a,uint32(l1)+15))
b3=av^b2
*_u8(a,uint32(l1)+47)=uint8(b3)
o=af
q=af
aw=o
p=q
for{ax=aw&255
r=0
for{f=l1+r
b4=int32(*_u8(a,uint32(ax)+uint32(_consts[20])))
b5=int32(*_u8(a,uint32(f)))
ay=b4^b5
*_u8(a,uint32(f))=uint8(ay)
az=f+1
s=255
b6=int32(*_u8(a,uint32(ay&s)+uint32(_consts[20])))
b7=int32(*_u8(a,uint32(az)))
aA=b6^b7
*_u8(a,uint32(az))=uint8(aA)
aB=f+2
b8=int32(*_u8(a,uint32(aA&s)+uint32(_consts[20])))
b9=int32(*_u8(a,uint32(aB)))
aC=b8^b9
*_u8(a,uint32(aB))=uint8(aC)
aD=aC&s
aE=r+3
if aE!=48{ax=aD
r=aE
continue
}
break
break
}
aF=p+1
if aF!=18{o=aD+p
q=aF
aw=o
p=q
continue
}
break
break
}
ca=int32(*_u8(a,uint32(l1)+63))
g=0
aG=ca
for{aH=l1+g
aI=aH+48
cb=int32(*_u8(a,uint32(aI)))
aJ=c+g
cc=int32(*_u8(a,uint32(aJ)))
aK=255
cd=int32(*_u8(a,uint32(cc^aG&aK)+uint32(_consts[20])))
aL=cb^cd
*_u8(a,uint32(aI))=uint8(aL)
aM=aH+49
ce=int32(*_u8(a,uint32(aM)))
cf=int32(*_u8(a,uint32(aJ+1)))
cg=int32(*_u8(a,uint32((cf^aL)&aK)+uint32(_consts[20])))
aN=ce^cg
*_u8(a,uint32(aM))=uint8(aN)
aO=g+2
if aO!=16{g=aO
aG=aN
continue
}
break
break
}
ch= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=ch
ci= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=ci
return
}
func Fn3078(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,c,b,d,e,i,j,f int32
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0)+8)
c=h
b:b=c<<1
if uint32(b)<=uint32(g+l1){c=b
goto b
}
*_i32(a,uint32(l0)+8)=b
d= *_i32(a,uint32(l0))
e=Fn11463(m,d,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0))=e
if e!=0{goto c
}
Fn11415(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
f=1
d:return f
a:return 0
c:f=0
goto d
}
func Fn3096(m*base.Module,l0 int32){a:=m.M
var c,b,e,f,d,g int32
if l0!=0{goto b
}
c=27981276
c: *_i32(a,uint32(c)+4)=0
b= *_i32(a,uint32(c))
if b!=0{goto d
}
e:return
b:c=l0
goto c
d:e=int32(*_u8(a,uint32(b)+4))
if e&64!=0{goto a
}
f= *_i32(a,uint32(b))
d=f-1
*_i32(a,uint32(b))=d
if d!=0{goto a
}
Fn11415(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto f
}
a: *_i32(a,uint32(c))=0
goto e
f:return
}
func Fn3108(m*base.Module,l0 int32)int32{b:=m.M
var c,e,a,f,g,h,i,j,d int32
c=0
e=m.G0
a=e-176
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
f=Fn35318(m,l0,a+16,157,a+12)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *(*int32)(unsafe.Add(b,uint32(a)+12))
if 0<h{d=c
goto b
}
if f<=0{d=c
goto b
}
i=Fn11471(m,a+16)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
d=i
b:m.G0=a+176
return d
a:return 0
}
func Fn3157(m*base.Module,l0 int32)int32{a:=m.M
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
W= *(*int32)(unsafe.Add(a,_consts[2]))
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
*_i32(a,uint32(d)+8)=0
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
func Fn3267(m*base.Module,l0 int32,l1 int32)int64{h:=m.M
var a,c,d,e,i,f int32
var g,b int64
if l1!=0{goto c
}
d:b=base.I64_extend_i32_s(l1)
a:return b
c:a=l0
c=l1
e:g= -1
d=int32(*(*int8)(unsafe.Add(h,uint32(a))))
if d<0{b=g
goto a
}
e=a+1
if d==13{goto f
}
b:f=c-1
if f!=0{a=e
c=f
goto e
}
goto d
f:i=int32(*(*uint8)(unsafe.Add(h,uint32(e))))
if i==10{b=g
goto a
}
goto b
goto b
}
func Fn3484(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,h,c,d,i int32
var j int64
Fn3096(m,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
b= *_i32(a,uint32(l0)+16)
Fn3096(m,b-40)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c= *_i32(a,uint32(b-32))
if c==0{goto c
}
j=int64(*_i32(a,uint32(c)+116))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=j
return
a:return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
c:d=0
Fn13876(m,d,8641601,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
}
func Fn3547(m*base.Module,l0 int32)int32{a:=m.M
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
W= *(*int32)(unsafe.Add(a,_consts[2]))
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
*_i64(a,uint32(d)+8)=0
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
func Fn3739(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f,g int32
c=m.G0
a=c-32
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=8876453
*(*int32)(unsafe.Add(b,uint32(a)+16))=8466352
Fn9007(m,2,a+16)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9432926
*(*int32)(unsafe.Add(b,uint32(a)))=8741275
Fn9007(m,2,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn9008(m)
b=m.M
g=m.ExcPending
if g==0{m.G0=a+32
return
}
a:return
}
func Fn3741(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,f,e,b int32
if l0==0{goto b
}
c=7
if l1==0{b=c
goto a
}
if l2==0{b=c
goto a
}
*_i32(a,uint32(l0)+12)=l2
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0)+8)=0
d=Fn4327(m,l1*l2<<2)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
*_i32(a,uint32(l0))=d
if d!=0{goto d
}
e=2
e:b=e
a:return b
b:return 3
c:return 0
d:e=0
goto e
}
func Fn3775(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j,k int32
_=h
if l0==0{goto b
}
c= *_i32(a,uint32(l0))
if c!=0{goto c
}
d:j=Fn4330(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return j
b:return 0
c:b=c
e:d= *_i32(a,uint32(b)+16)
e= *_i32(a,uint32(b))
if e!=0{goto f
}
g:h=Fn4330(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d!=0{b=d
goto e
}
*_i32(a,uint32(l0))=0
goto d
f:f=Fn4330(m,e)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(b))=f
goto g
}
a:return 0
}
func Fn3792(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,b,h,c,i,d int32
e=0
f= *_i32(a,uint32(l0)+4)
if uint32(l2^-1)<uint32(f){d=e
goto a
}
g=l2+f
b= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b-4))
if uint32(g)<=uint32(h){goto b
}
c=Fn3781(m,l1,b,g)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
if c==0{d=e
goto a
}
*_i32(a,uint32(l0))=c
d=c
a:return d
b:return b
c:return 0
}
func Fn3804(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,g,h,d,i,j,k,l int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+4)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+8)
if d!=0{goto g
}
h:k=Fn4330(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return k
b:return 0
c:e=Fn3760(m,b)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0))=e
goto d
}
a:return 0
e:g=Fn3778(m,c,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+4)=g
goto f
g:i=Fn3778(m,d,1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+8)=i
goto h
}
func Fn3829(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l1)+16)
c= *_i32(a,uint32(l1)+12)
if c!=0{*_i32(a,uint32(c)+16)=b
}else{}
if b!=0{*_i32(a,uint32(b)+12)=c
}else{}
d= *_i32(a,uint32(l0))
if l1==d{e= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0))=e
}else{}
f= *_i32(a,uint32(l0)+4)
if l1==f{g= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+4)=g
}else{}
return
}
func Fn3893(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,f,c int32
b=l2+4
if uint32(l3)<uint32(b){goto a
}
d=int32(*_u8(a,uint32(l2)+1))
if d!=33{goto a
}
e=int32(*_u8(a,uint32(l2)+2))
if e!=45{goto a
}
f=int32(*_u8(a,uint32(l2)+3))
if f==45{*_i32(a,uint32(l1)+56)=16
return b
}
a: *_i32(a,uint32(l1)+12)=60
*_i32(a,uint32(l1)+56)=12
c=1
*_i32(a,uint32(l1)+4)=c
return l2+c
}
func Fn3906(m*base.Module,l0 int32)int32{a:=m.M
var c,g,d,e,h,f,b,i int32
c= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l0)+20)
d=g-c
e=52
h=base.I32_div_s(d,e)
f=(h+1025)*e
b=Fn4328(m,c,f)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if b==0{return 2
}
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+20)=d+b
*_i32(a,uint32(l0)+16)=b+f
return 0
}
func Fn3921(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,o,p,q,r,g,s,t,h,i,b,j,k,u,v,l int32
var n,f,w,x,c,y,d int32
e=0
if l1==e{d=e
goto a
}
if l2==0{d=e
goto a
}
o=21375808
p=int32(*_u8(a,uint32(l1+l2-1)))
q=int32(*_u8(a,uint32(p)+uint32(_consts[21])))
r=int32(*_u8(a,uint32(l1)))
g=int32(*_u8(a,uint32(r)+uint32(_consts[21])))
s= *(*int32)(unsafe.Add(a,_consts[22]))
t=base.I32_rem_u_s(q*(g*g)+l2,s)
h=t<<4
i= *_i32(a,uint32(h)+uint32(_consts[23]))
if i==0{goto b
}
b=h+21375824
j=i
c:k= *_i32(a,uint32(b)+8)
if l2==k{goto d
}
if uint32(l2)<uint32(k){goto b
}
e:v= *_i32(a,uint32(b)+12)
l=v<<4
n= *_i32(a,uint32(l)+uint32(_consts[24]))
if n!=0{b=o+l
j=n
goto c
}
b:f=0
f:if f!=0{goto g
}
x= *(*int32)(unsafe.Add(a,_consts[25]))
c=Fn3771(m,l0,x,l1,l2)
a=m.M
y=m.ExcPending
if y!=0{goto h
}
if c==0{d=0
goto a
}
*_i32(a,uint32(c)+28)=c
d=c
a:return d
d:u=Fn3799(m,j,l1,l2)
a=m.M
if u==0{goto e
}
f=b
goto f
g:w= *_i32(a,uint32(f)+4)
return w
h:return 0
}
func Fn4038(m*base.Module,l0 int32){a:=m.M
var d,e,b,f,c,g,h,i int32
d= *_i32(a,uint32(l0)+24)
if d==0{return
}
e= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l0)+12)
if uint32(e)<uint32(b+3){return
}
f= *_i32(a,uint32(l0)+4)
c=f+b
g=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
*_u8(a,uint32(c)+2)=uint8(g)
h=int32(*(*uint16)(unsafe.Add(a,_consts[27])))
*_u16(a,uint32(c))=uint16(h)
i= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=i+3
return
}
func Fn4152(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,b,g,h,c,i,j,d int32
_=g
e= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(l0)+16)
b=e-f
g=Fn3788(m,l1,l2,b)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
c= *_i32(a,uint32(l1))
if c==0{return 2
}
if b!=0{i= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,c,i,b)
}else{}
j= *_i32(a,uint32(l1))
d=0
*_u8(a,uint32(j+b))=uint8(d)
*_i32(a,uint32(l1)+4)=b
return d
}
func Fn4211(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
b=int32(*_u8(a,uint32(l1)))
if b==47{*_i32(a,uint32(l0))=3139
return l1+1
}
c= *_i32(a,uint32(b<<2)+uint32(_consts[28]))
if c!=255{*_i32(a,uint32(l0))=3140
d= *_i32(a,uint32(l0)+68)
e= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+100)=d-e
return l1
}
*_i32(a,uint32(l0))=3138
return l1
}
func Fn4235(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,c,b int32
var g int64
d= *_i32(a,uint32(l0)+64)
e=int32(*_u8(a,uint32(l0)+128))
if e!=0{f= *_i32(a,uint32(l0)+80)
c=f
}else{c=l1
}
*_i32(a,uint32(l0)+68)=d
*_i32(a,uint32(l0))=3164
b= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b))=c
g= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(b)+8)=g
*_i32(a,uint32(b)+40)=2
return l1
}
func Fn4262(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,h int32
var g int64
b= *_i32(a,uint32(l0)+16)
if b!=0{*_i32(a,uint32(b)+8)=0
}else{}
c= *_i32(a,uint32(l0)+20)
if c!=0{*_i32(a,uint32(c)+8)=0
}else{}
d= *_i32(a,uint32(l0)+24)
if d!=0{*_i32(a,uint32(d)+8)=0
}else{}
e= *_i32(a,uint32(l0)+28)
if e!=0{*_i32(a,uint32(e)+8)=0
}else{}
f= *_i32(a,uint32(l0)+36)
if f!=0{*_i32(a,uint32(f)+8)=0
}else{}
g=0
*_i64(a,uint32(l0)+56)=g
*_i32(a,uint32(l0)+48)=3181
h=256
*_u16(a,uint32(l0)+40)=uint16(h)
*_i32(a,uint32(l0)+12)=0
*_i64(a,uint32(l0)+4)=g
return
}
func Fn4326(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,o,p,q,r,g,s,t,h,i,b,j,k,u,v,l int32
var n,f,w,x,c,y,d int32
e=0
if l1==e{d=e
goto a
}
if l2==0{d=e
goto a
}
o=21699200
p=int32(*_u8(a,uint32(l1+l2-1)))
q=int32(*_u8(a,uint32(p)+uint32(_consts[21])))
r=int32(*_u8(a,uint32(l1)))
g=int32(*_u8(a,uint32(r)+uint32(_consts[21])))
s= *(*int32)(unsafe.Add(a,_consts[29]))
t=base.I32_rem_u_s(q*(g*g)+l2,s)
h=t<<4
i= *_i32(a,uint32(h)+uint32(_consts[30]))
if i==0{goto b
}
b=h+21699216
j=i
c:k= *_i32(a,uint32(b)+8)
if l2==k{goto d
}
if uint32(l2)<uint32(k){goto b
}
e:v= *_i32(a,uint32(b)+12)
l=v<<4
n= *_i32(a,uint32(l)+uint32(_consts[31]))
if n!=0{b=o+l
j=n
goto c
}
b:f=0
f:if f!=0{goto g
}
x= *(*int32)(unsafe.Add(a,_consts[25]))
c=Fn3771(m,l0,x,l1,l2)
a=m.M
y=m.ExcPending
if y!=0{goto h
}
if uint32(c)<9{d=0
goto a
}
*_i32(a,uint32(c)+28)=c
d=c
a:return d
d:u=Fn3799(m,j,l1,l2)
a=m.M
if u==0{goto e
}
f=b
goto f
g:w= *_i32(a,uint32(f)+4)
return w
h:return 0
}
func Fn4344(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,p,g,c,q,d,r,s,t,u,v,w,x,y int32
var h,e,f,i,z,j,b,A,B,C,D,k,E int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
p= *_i32(a,uint32(l2)+4)
g= *_i32(a,uint32(p)+uint32(_consts[32]))
c=0
q=m.G0
d=q-16
m.G0=d
*_i32(a,uint32(d)+12)=l0
if g&4!=0{goto f
}
if uint32(l1)<4{goto b
}
v= *_i32(a,uint32(l0))
if v|32!=120{goto b
}
w= *_i32(a,uint32(l0)+4)
if w|32!=110{goto b
}
x= *_i32(a,uint32(l0)+8)
if x!=45{goto b
}
y= *_i32(a,uint32(l0)+12)
if y!=45{goto b
}
b=c
a:m.G0=d+16
if b!=0{goto g
}
k=11
h:E=m.G0
m.G0=E+32
return k
e:base.Wasm_trap_unreachable()
for{}
c:b=1
goto a
b:h=l1<<2
if h==0{goto c
}
e=l0
i: *_i32(a,uint32(d)+12)=e+4
f=0
i= *_i32(a,uint32(e))
if i==46{b=f
goto a
}
z=Fn4351(m,i)
a=m.M
switch z-1{case 0:goto j
default:b=f
goto a
case 4:goto d
}
f:if 5<=uint32(l1){goto k
}
if l1==0{goto c
}
l:t= *_i32(a,uint32(l0))
if t==45{b=c
goto a
}
u= *_i32(a,uint32(l0+l1<<2-4))
if u!=45{goto b
}
b=c
goto a
k:r= *_i32(a,uint32(l0)+12)
if r==45{b=c
goto a
}
s= *_i32(a,uint32(l0)+16)
if s!=45{goto l
}
b=c
goto a
d:j= *_i32(a,uint32(d)+12)
if uint32(j)<uint32(l0+h){e=j
goto i
}
goto c
j:if g&32!=0{b=f
goto a
}
goto d
g:A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l2))
C=m.T0[B].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,A,0)
a=m.M
D=m.ExcPending
if D==0{k=C
goto h
}
return 0
}
func Fn4357(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,e,b,f,g,h,i,d int32
c=Fn4355(m,28081424,l0,l1,l2,l3,l4,27)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c==0{goto b
}
b= *(*int32)(unsafe.Add(a,_consts[33]))
if b==l0{goto b
}
if b!=0{goto c
}
d=0
d: *(*int32)(unsafe.Add(a,_consts[33]))=d
b:return c
a:return 0
c:Fn4356(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(b)+84)
h=Fn3782(m,g,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=h
goto d
}
func Fn4762(m*base.Module,l0 int32)int32{a:=m.M
var e,f,b,c,h,g,i,d int32
e=9844351
f= *(*int32)(unsafe.Add(a,_consts[34]))
if f==0{d=e
goto a
}
b=f
c=27819700
b:h= *_i32(a,uint32(b))
if l0!=h{goto c
}
i= *_i32(a,uint32(b)+4)
d=i
a:return d
c:g= *_i32(a,uint32(c))
if g!=0{b=g
c=c+4
goto b
}
d=e
goto a
}
func Fn4829(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,c,d,e,k,f,g,l,b int32
h= *_i32(a,uint32(l0)+28)
if h!=0{goto b
}
j= *_i32(a,uint32(l0)+16)
c=j-16
d= *_i32(a,uint32(c))
if d==0{goto c
}
if d!=0{}
f= *_i32(a,uint32(c))
if f==0{goto d
}
g= *_i32(a,uint32(f)+540)
if g==0{goto e
}
l= *_i32(a,uint32(g)+20)
b=l
a: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(b)
return
b:Fn11501(m)
a=m.M
i=m.ExcPending
if i==0{return
}
f:return
c:e=0
Fn13876(m,e,9058008,e)
a=m.M
k=m.ExcPending
if k!=0{goto f
}
return
d:b=38
goto a
e:b=0
goto a
}
func Fn4830(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,d,e,f,l,g,b,h,n,c int32
i= *_i32(a,uint32(l0)+28)
if i!=0{goto b
}
k= *_i32(a,uint32(l0)+16)
d=k-16
e= *_i32(a,uint32(d))
if e==0{goto c
}
if e!=0{}
d:g= *_i32(a,uint32(d))
b=0
if g==b{c=b
goto a
}
h= *_i32(a,uint32(g)+540)
if h==0{c=b
goto a
}
n= *_i32(a,uint32(h)+24)
c=n
a: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(c)
return
b:Fn11501(m)
a=m.M
j=m.ExcPending
if j==0{return
}
e:return
c:f=0
Fn13876(m,f,9058008,f)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
return
goto d
}
func Fn4843(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=l0-16
d= *_i32(a,uint32(c))
if d==0{goto a
}
if d==0{goto c
}
e= *_i32(a,uint32(d)+104)
b=e
d:f=int32(*_u8(a,uint32(b)))
if f!=0{goto a
}
g= *_i32(a,uint32(c))
Fn36509(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i=int32(*_u8(a,uint32(b)))
if i==1{goto e
}
Fn11415(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
a: *_i32(a,uint32(c))=0
Fn13600(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
return
c:b=0
goto d
b:return
e:Fn38023(m,b)
a=m.M
goto a
}
func Fn4848(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,c,d,g int32
var h int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b-16))
if c==0{goto b
}
if c!=0{}
c:h=int64(*_i32(a,uint32(b-8)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=h
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
d:return
b:d=0
Fn13876(m,d,9058008,d)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
return
goto c
}
func Fn4947(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+8
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
e=Fn11538(m,d,8635180,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
if e!= -1{*(*int32)(unsafe.Add(b,uint32(l1)+8))=3
}else{}
m.G0=a+16
return
}
func Fn5057(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,c int32
var e,f int64
b=Fn11438(m)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*_i32(a,uint32(b)+16)=13
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
c=0
*_u8(a,uint32(b)+33)=uint8(c)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
e= *(*int64)(unsafe.Add(a,_consts[35]))
*_i64(a,uint32(b)+20)=e
f= *(*int64)(unsafe.Add(a,_consts[36]))
*_i64(a,uint32(b)+25)=f
return c
}
func Fn5077(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,c,g,h,i,d,e int32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:if l2!=0{e= -1
goto a
}
c=0
Fn13876(m,c,8505515,c)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
return-1
a:return e
e:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+28)
*_i32(a,uint32(l1)+8)=4
d=0
*_i64(a,uint32(l1))=base.I64_extend_i32_u(base.B2i32(i!=d))
e=d
goto a
b:f= *_i32(a,uint32(b)+8)
if 1<uint32(f){goto e
}
goto c
d:return 0
}
func Fn5087(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,g,h,i,d int32
var j int64
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:if l2!=0{d= -1
goto a
}
c=0
Fn13876(m,c,8505515,c)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
return-1
a:return d
e:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g))
i= *_i32(a,uint32(h))
j= *_i64(a,uint32(i)+8)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=j
d=0
goto a
b:e= *_i32(a,uint32(b)+8)
if 1<uint32(e){goto e
}
goto c
d:return 0
}
func Fn5090(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,c,a,d,f int32
e=m.G0
c=16
a=e-c
m.G0=a
if l1&c!=0{goto a
}
if l1&32==0{goto b
}
d=8428666
c: *(*int32)(unsafe.Add(b,uint32(a)+4))=l0
*(*int32)(unsafe.Add(b,uint32(a)))=d
Fn5024(m,9432357,0,8611427,a)
b=m.M
f=m.ExcPending
if f!=0{goto d
}
b:m.G0=a+16
return
a:d=8428794
goto c
d:return
}
func Fn5124(m*base.Module,l0 int32){a:=m.M
var b,c int64
var d int32
b=0
*_i64(a,uint32(l0)+48)=b
c= -1
*_i64(a,uint32(l0)+40)=c
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+56)=b
*_i64(a,uint32(l0)+64)=c
*_i64(a,uint32(l0)+4)=b
*_i64(a,uint32(l0)+12)=b
*_i64(a,uint32(l0)+80)=3
d=0
*_u8(a,uint32(l0)+88)=uint8(d)
*_i32(a,uint32(l0)+20)=d
*_i32(a,uint32(l0))=65536
return
}
func Fn5218(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,o,b,p,q,r,h,s,i,t,j,k,d,u,l,f int32
var g,v,w,n int32
var c,x,y int64
_=v
e=0
o=m.G0
b=o-16
m.G0=b
p=27990280
c=base.I64_rotl(base.I64_extend_i32_u(l0),int64(61))
q=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if q&4!=0{goto d
}
i= *(*int32)(unsafe.Add(a,_consts[38]))
t= *(*int32)(unsafe.Add(a,_consts[39]))
j= *_i32(a,uint32(i+(t|base.I32_wrap_i64(c))<<2))
if j== -1{f=e
goto a
}
k=j
e:d=k+i
y= *_i64(a,uint32(d)+16)
if y!=c{goto b
}
u= *_i32(a,uint32(d)+24)
if u!=0{goto b
}
g=d
c:if g==0{goto f
}
n=e
g:m.G0=b+16
return n
a:g=f
goto c
d:x=int64(*(*uint32)(unsafe.Add(a,_consts[40])))
if uint64(c)<uint64(x){goto h
}
i:g=0
goto c
h:r= *(*int32)(unsafe.Add(a,_consts[38]))
h=r+base.I32_wrap_i64(c)<<4
s=int32(*_u8(a,uint32(h)+8))
if s!=0{f=h
goto a
}
goto i
j:f=e
goto a
b:l= *_i32(a,uint32(d)+12)
if l!= -1{k=l
goto e
}
goto j
f: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l0
v=Fn13300(m,p,c,b)
a=m.M
w=m.ExcPending
if w==0{n=(l1+7)& -8
goto g
}
return 0
}
func Fn5313(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,a,c,e,f int32
_=e
d=m.G0
a=d-272
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+136))=l1
base.MemoryFill(m,a+140,int32(0),int32(128))
if l2!=0{c=402653188
}else{c=134217732
}
*(*int32)(unsafe.Add(b,uint32(a)+268))=c
e=Fn14121(m,l0,a+136,a)
b=m.M
f= *(*int32)(unsafe.Add(b,uint32(a)))
m.G0=a+272
return f
}
func Fn5368(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,e,j,c,k,f,d,l,n,o,g,h,p,q,b int32
i= *_i32(a,uint32(l0))
e=Fn13579(m,l0,l1,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if e!=0{b=e
goto b
}
c=i-8
k= *_i32(a,uint32(c))
f= *_i32(a,uint32(k)+52)
if f==0{goto c
}
h=f
d:p=Fn13252(m,h,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
b:return b
a:return 0
c:d=0
l=Fn5364(m,c,d)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l==0{b=d
goto b
}
o= *_i32(a,uint32(c))
g= *_i32(a,uint32(o)+52)
if g==0{b=d
goto b
}
h=g
goto d
}
func Fn5410(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e int32
var f,g int64
c= *_i32(a,uint32(l1)+16)
if c!=11{goto a
}
f= *_i64(a,uint32(l1)+20)
g= *_i64(a,uint32(l1+23))
if f^8247308598697620849|(g^7453010373643565426)!=0{goto a
}
b=0
Fn13876(m,b,8408560,b)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
return
a:Fn13569(m,l0,l1,l2)
a=m.M
e=m.ExcPending
if e==0{return
}
b:return
}
func Fn5520(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f,g int32
c=m.G0
a=c-32
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+16))=8432689
Fn9007(m,2,a+16)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=24559936
*(*int32)(unsafe.Add(b,uint32(a)))=8405158
Fn9007(m,2,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn9008(m)
b=m.M
g=m.ExcPending
if g==0{m.G0=a+32
return
}
a:return
}
func Fn5686(m*base.Module,l0 int32)int32{var a,i,j,b,k,c,d,l,e,f,n,g,o,p,h,q int32
_=o
a=0
i=Fn36676(m,l0,1)
j=m.ExcPending
if j!=0{goto a
}
if i==0{goto b
}
h=0
Fn10898(m,h,8,8971395,h)
q=m.ExcPending
if q==0{return-1
}
a:return 0
b:b=Fn36648(m,l0)
k=m.ExcPending
if k!=0{goto a
}
if b!=0{goto c
}
g=a
d:o=Fn36676(m,l0,0)
p=m.ExcPending
if p!=0{goto a
}
return g
c:c=a
d=b
e:Fn36628(m,d)
l=m.ExcPending
if l!=0{goto a
}
e=c+1
f=Fn36648(m,l0)
n=m.ExcPending
if n!=0{goto a
}
if f!=0{c=e
d=f
goto e
}
g=e
goto d
}
func Fn5771(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,h,c,i,j,k,l,d int32
_=j
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(g))
c= *_i32(a,uint32(b-h))
if c==0{goto b
}
l=int32(*_u16(a,uint32(c)+268))
if l&16!=0{goto c
}
d=2
d: *_i32(a,uint32(l1)+8)=d
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
b:i= *(*int32)(unsafe.Add(a,_consts[41]))
j=Fn11991(m,i,0,8520894,0)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
return
c:d=3
goto d
}
func Fn5777(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,b,h,i,c,j,k,l,d,n,e int32
_=k
f= *_i32(a,uint32(l0)+28)
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(h))
c= *_i32(a,uint32(b-i))
if c==0{goto b
}
d=2
n=int32(*_u16(a,uint32(c)+268))
if n&d!=0{goto c
}
e=d
d: *_i32(a,uint32(l1)+8)=e
return
a:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
e:return
b:j= *(*int32)(unsafe.Add(a,_consts[41]))
k=Fn11991(m,j,0,8520894,0)
a=m.M
l=m.ExcPending
if l!=0{goto e
}
return
c:e=3
goto d
}
func Fn5781(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b int32
c=0
d= *_i32(a,uint32(l0))
e=int32(*_u8(a,uint32(d)+122))
if e&4!=0{b=c
goto a
}
f=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if f==0{goto c
}
b:h=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if h!=0{b=c
goto a
}
i=int32(*_u8(a,uint32(d)+17))
if i&16==0{b=c
goto a
}
d: *_i32(a,uint32(l1))=0
b=2
a:return b
c:g=int32(*_u8(a,uint32(d)+17))
if g&32!=0{goto d
}
goto b
goto b
}
func Fn5782(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,i,f,j,g,k,l,h,a int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)))
e=int32(*(*uint16)(unsafe.Add(b,uint32(d)+122)))
if e&4!=0{a=c
goto a
}
if e&8!=0{a=c
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(d)+16))
f=i&61440
if f==0{a=c
goto a
}
j= *(*int32)(unsafe.Add(b,uint32(l1)))
if f==j{a=c
goto a
}
g=0
k=Fn5897(m,d,l1+4,g)
b=m.M
l=m.ExcPending
if l!=0{goto b
}
if k== -1{goto c
}
h=g
d:a=h
a:return a
b:return 0
c:h=2
goto d
}
func Fn5783(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c,f int32
b= *_i32(a,uint32(l0))
d=int32(*_u16(a,uint32(b)+122))
if d&4!=0{}else{e= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+16)
if e==c&61440{}else{*_i32(a,uint32(b)+20)=c
f=d|2
*_u16(a,uint32(b)+122)=uint16(f)
*_i32(a,uint32(b)+16)=c&-61441|e
}
}
return 0
}
func Fn5805(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,c,h,i,j int32
var k int64
_=i
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(f))
c= *_i32(a,uint32(b-g))
if c==0{goto b
}
k=int64(*_u32(a,uint32(c)+8))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
c:return
b:h= *(*int32)(unsafe.Add(a,_consts[41]))
i=Fn11991(m,h,0,8521345,0)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
return
}
func Fn5808(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,h,c,i,j,k,l,d int32
_=j
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(g))
c= *_i32(a,uint32(b-h))
if c==0{goto b
}
l=int32(*_u16(a,uint32(c)+122))
if l&1!=0{goto c
}
d=2
d: *_i32(a,uint32(l1)+8)=d
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
e:return
b:i= *(*int32)(unsafe.Add(a,_consts[41]))
j=Fn11991(m,i,0,8521345,0)
a=m.M
k=m.ExcPending
if k!=0{goto e
}
return
c:d=3
goto d
}
func Fn5848(m*base.Module,l0 int32,l1 int32)int32{var b,c,d,e,f,g,h,a int32
b=0
c=Fn37982(m,l0,47,l1)
if c!=0{a=b
}else{d=Fn37982(m,l0,92,l1)
if d!=0{a=b
}else{e=Fn37982(m,l0,58,l1)
if e!=0{a=b
}else{f=Fn37982(m,l0,59,l1)
if f!=0{a=b
}else{g=Fn37982(m,l0,10,l1)
if g!=0{a=b
}else{h=Fn37982(m,l0,13,l1)
a=base.B2i32(h==0)
}
}
}
}
}
return a
}
func Fn5884(m*base.Module,l0 int32)int32{a:=m.M
var g,d,e,c,h,i,b,j,k,f,l int32
g= *_i32(a,uint32(l0)+108)
if g==0{goto c
}
d=l0
e=l0
d:c=Fn5885(m,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{goto b
}
i= *_i32(a,uint32(c)+108)
if i==0{goto e
}
b=Fn5885(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b==0{goto b
}
k= *_i32(a,uint32(b)+108)
if k==0{goto f
}
f=Fn5885(m,e)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f!=b{d=b
e=f
goto d
}
b:return 0
c:return l0
a:return 0
e:return c
f:return b
}
func Fn6023(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,d,i,b,c,j,k int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
Fn13408(m,l1,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=8573104
i=Fn37990(m,d,d)
a=m.M
if i!=0{goto d
}
b=10087
e:if b==0{goto b
}
c=m.T0[b].(func(*base.Module)int32)(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c==0{goto b
}
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b:k=m.G0
m.G0=k+32
return 0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:b=0
goto e
}
func Fn6028(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+8
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
e=Fn11538(m,d,8635180,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto b
}
c:m.G0=a+16
return
a:return
b:g= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn14232(m,g)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(l1)+8))=3
goto c
}
func Fn6278(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i int32
_=f
c=int32(*_u8(a,uint32(l0)+24))
if c==8{goto b
}
c:e= *(*int32)(unsafe.Add(a,_consts[44]))
f=Fn11970(m,e,8421528,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:h= *(*int32)(unsafe.Add(a,_consts[44]))
Fn6474(m,l0,l1,b,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b:d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
if b!=0{goto d
}
goto c
a:return
}
func Fn6280(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g,h,i int32
_=f
c=int32(*_u8(a,uint32(l0)+24))
if c==8{goto b
}
c:e= *(*int32)(unsafe.Add(a,_consts[44]))
f=Fn11970(m,e,8421528,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:h= *(*int32)(unsafe.Add(a,_consts[44]))
Fn6476(m,l0,l1,b,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b:d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d-8))
if b!=0{goto d
}
goto c
a:return
}
func Fn7085(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h,i,j int32
var k int64
_=h
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-32))
b= *_i32(a,uint32(f)+48)
if b==0{goto b
}
j= *_i32(a,uint32(b))
k=int64(*_u32(a,uint32(j)+20))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=k
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
c:return
b:g= *(*int32)(unsafe.Add(a,_consts[45]))
h=Fn11970(m,g,8643020,0)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
return
}
func Fn7287(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h,i,d,j,k int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto c
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-16))
if b==0{goto d
}
Fn9003(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
e:return
c:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
d:c= *(*int32)(unsafe.Add(a,_consts[46]))
if c!=0{goto f
}
b:d=0
Fn13876(m,d,8521472,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
f:h= *_i32(a,uint32(c)+16)
i= *(*int32)(unsafe.Add(a,_consts[45]))
if h==i{goto e
}
goto b
goto b
}
func Fn7407(m*base.Module){b:=m.M
var e,a,f,g,c,h,d,i,j,k int32
var l int64
_,_=f,i
e=m.G0
a=e-544
m.G0=a
l= *(*int64)(unsafe.Add(b,_consts[47]))
*(*int64)(unsafe.Add(b,uint32(a)))=l*60
f=Fn11088(m,a+16,513,9010685,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
c=a+16
h=Fn37997(m,c)
b=m.M
d=1
i=Fn11072(m,c,h,d,d)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn7405(m)
b=m.M
k=m.ExcPending
if k==0{m.G0=a+544
return
}
a:return
}
func Fn7463(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,g,e,h,i,f,j,k int32
c= *_i32(a,uint32(l0))
if c!=0{goto b
}
c:d=0
Fn13876(m,d,9022258,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return 0
d:e= *_i32(a,uint32(l0)+28)
if uint32(e)<=3{goto e
}
f=b
f:j=Fn7461(m,l0,f,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return j
b:b= *_i32(a,uint32(c))
if b!=0{goto d
}
goto c
a:return 0
e:h=int32(*_u8(a,uint32(e)+uint32(_consts[48])))
i= *_i32(a,uint32(b+h))
f=i
goto f
}
func Fn7514(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f,g int32
c=m.G0
a=c-32
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+16))=8467021
Fn9007(m,2,a+16)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8466839
Fn9007(m,2,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn9008(m)
b=m.M
g=m.ExcPending
if g==0{m.G0=a+32
return
}
a:return
}
func Fn7700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
e=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if e==0{goto b
}
Fn7706(m,l0,l1,l2,l3)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
d:i=m.G0
m.G0=i+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[f].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
g=m.ExcPending
if g==0{goto d
}
c:return
}
func Fn7808(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,c,a,e,f,g int32
d=m.G0
c=144
a=d-c
m.G0=a
base.MemoryFill(m,a,int32(0),c)
if l3!=0{base.MemoryCopy(m,a+16,l2,l3)
}else{}
*(*int32)(unsafe.Add(b,uint32(a)))=l4
e= *(*int32)(unsafe.Add(b,uint32(l0)))
f=Fn14030(m,e,l1,42,a,144)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+144
return f
}
func Fn7809(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,c,a,e,f,g int32
d=m.G0
c=144
a=d-c
m.G0=a
base.MemoryFill(m,a,int32(0),c)
if l3!=0{base.MemoryCopy(m,a+16,l2,l3)
}else{}
*(*int32)(unsafe.Add(b,uint32(a)))=l4
e= *(*int32)(unsafe.Add(b,uint32(l0)))
f=Fn14030(m,e,l1,45,a,144)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
m.G0=a+144
return f
}
func Fn7814(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f,g,h,i int32
d=m.G0
b=d-16
m.G0=b
c= *_i32(a,uint32(l0)+4)
if c==0{goto a
}
e= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b))=c
Fn10898(m,0,e,8635152,b)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g= *_i32(a,uint32(l0)+12)
if g==0{goto a
}
h= *_i32(a,uint32(l0)+4)
Fn11415(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:m.G0=b+16
return
b:return
}
func Fn7842(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
d=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+8)))
if d!=7{goto a
}
Fn7826(m,l0,5912,a+12,l2)
b=m.M
f=m.ExcPending
if f!=0{goto b
}
c:m.G0=a+16
return
a: *(*int32)(unsafe.Add(b,uint32(a)))=8913584
Fn7818(m,l2,8635152,a)
b=m.M
e=m.ExcPending
if e==0{goto c
}
b:return
}
func Fn7847(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g int32
var c int64
d=m.G0
b=d-16
m.G0=b
c=Fn7817(m,l0,l2)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
f= *_i32(a,uint32(l2)+56)
if f!=0{goto a
}
if 65536<=uint64(c){goto c
}
*_u16(a,uint32(l1))=uint16(c)
a:m.G0=b+16
return
b:return
c: *_i32(a,uint32(b))=8881618
Fn7818(m,l2,8635152,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
goto a
goto a
}
func Fn7855(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g int32
var c int64
d=m.G0
b=d-16
m.G0=b
c=Fn7817(m,l0,l2)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
f= *_i32(a,uint32(l2)+56)
if f!=0{goto a
}
if 4294967296<=uint64(c){goto c
}
*_u32(a,uint32(l1))=uint32(c)
a:m.G0=b+16
return
b:return
c: *_i32(a,uint32(b))=8668155
Fn7818(m,l2,8635152,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
goto a
goto a
}
func Fn7861(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g int32
var c int64
d=m.G0
b=d-16
m.G0=b
c=Fn7817(m,l0,l2)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
f= *_i32(a,uint32(l2)+56)
if f!=0{goto a
}
if 2147483648<=uint64(c){goto c
}
*_u32(a,uint32(l1))=uint32(c)
a:m.G0=b+16
return
b:return
c: *_i32(a,uint32(b))=8881730
Fn7818(m,l2,8635152,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
goto a
goto a
}
func Fn7862(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,f,g int32
var c int64
d=m.G0
b=d-16
m.G0=b
c=Fn7817(m,l0,l2)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
f= *_i32(a,uint32(l2)+56)
if f!=0{goto a
}
if 4294967296<=uint64(c){goto c
}
*_u32(a,uint32(l1))=uint32(c)
a:m.G0=b+16
return
b:return
c: *_i32(a,uint32(b))=8881677
Fn7818(m,l2,8635152,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
goto a
goto a
}
func Fn8037(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,h,c,i,j,k,l,d int32
e=m.G0
b=e-16
m.G0=b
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
b:c=2
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(b)+12)
k=Fn8038(m,0,i,j,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto d
}
d=c
e: *_i32(a,uint32(l1)+8)=d
goto c
d:d=3
goto e
}
func Fn8056(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,b,h,i,j,c int32
d= *_i32(a,uint32(l0)+28)
if d!=0{Fn11501(m)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f-4))
b= *_i32(a,uint32(g)+4)
h=int32(*_u8(a,uint32(b)+4))
if h&64==0{i= *_i32(a,uint32(b))
*_i32(a,uint32(b))=i+1
}else{}
*_i32(a,uint32(l1))=b
j= *_i32(a,uint32(b)+4)
if j&64!=0{c=6
}else{c=262
}
*_i32(a,uint32(l1)+8)=c
return
}
func Fn8058(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g int32
var h int64
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+8
f=Fn11538(m,e,8805266,a)
b=m.M
g=m.ExcPending
if g!=0{return
}
if f!= -1{h= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*uint16)(unsafe.Add(b,uint32(d-32)))=uint16(h)
}else{}
m.G0=a+16
return
}
func Fn8104(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,y,z,b,o,p,A,B,q,C,r,d,c,D,s int32
var E,g,h,F,t,u,G,i,j,H,v,w,f,I,x,e int32
var J,K,k int32
var L int64
l= *_i32(a,uint32(l0)+48)
n=l-56
y=Fn8039(m,n)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
b= *_i32(a,uint32(y))
o=l-36
p= *_i32(a,uint32(o))
if p== -1{goto e
}
q=p
f:C= *(*int32)(unsafe.Add(a,_consts[51]))
r=4
d= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(C+q*12+r))
D= *_i32(a,uint32(b)+8)
s=D&r
if s!=0{goto g
}
if uint32(c)<uint32(d){goto h
}
*_i32(a,uint32(l1)+8)=1
a:return
c:return
e:Fn8050(m,b,n)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
B= *_i32(a,uint32(o))
q=B
goto f
b: *_i32(a,uint32(l1)+8)=k
goto a
d:if uint32(d)<=uint32(f){goto i
}
if s!=0{goto j
}
I= *_i32(a,uint32(b)+16)
x=I+f<<5
e= *_i32(a,uint32(x)+24)
if e!=0{goto k
}
L= *_i64(a,uint32(x)+16)
*_i64(a,uint32(l1))=L
l:k=4
goto b
h:G= *_i32(a,uint32(b)+16)
i=c
j=G+c<<5+8
m:H=int32(*_u8(a,uint32(j)))
if H!=0{f=i
goto d
}
v=1
w=i+v
if d!=w{i=w
j=j+32
goto m
}
k=v
goto b
n:E= *_i32(a,uint32(b)+16)
g=c
h=E+c<<4+8
o:F=int32(*_u8(a,uint32(h)))
if F!=0{f=g
goto d
}
t=1
u=g+t
if d!=u{g=u
h=h+16
goto o
}
k=t
goto b
g:if uint32(c)<uint32(d){goto n
}
*_i32(a,uint32(l1)+8)=1
goto a
i: *_i32(a,uint32(l1)+8)=1
goto a
j: *_i64(a,uint32(l1))=base.I64_extend_i32_u(f)
goto l
k: *_i32(a,uint32(l1))=e
J=int32(*_u8(a,uint32(e)+4))
if J&64==0{K= *_i32(a,uint32(e))
*_i32(a,uint32(e))=K+1
*_i32(a,uint32(l1)+8)=262
goto a
}
*_i32(a,uint32(l1)+8)=6
goto a
}
func Fn8106(m*base.Module,l0 int32){a:=m.M
var k,d,q,r,b,l,s,t,n,e,c,u,v,f,g,w int32
var o,x,h,i,y,p,j,z,A int32
_=z
k= *_i32(a,uint32(l0)+48)
d=k-56
q=Fn8039(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
b= *_i32(a,uint32(q))
l= *_i32(a,uint32(k-36))
if l== -1{goto e
}
t= *(*int32)(unsafe.Add(a,_consts[51]))
n=4
e=t+l*12+n
c= *_i32(a,uint32(b)+20)
u=int32(*_u8(a,uint32(b)+8))
if u&n!=0{goto f
}
if c!=0{goto g
}
*_i32(a,uint32(e))=0
c:z=Fn8051(m,d,b)
a=m.M
A=m.ExcPending
if A==0{return
}
b:return
e:Fn8050(m,b,d)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
return
a: *_i32(a,uint32(e))=j
goto c
d:j=c
goto a
g:x= *_i32(a,uint32(b)+16)
h=0
i=x+8
h:y=int32(*_u8(a,uint32(i)))
if y!=0{j=h
goto a
}
p=h+1
if c!=p{h=p
i=i+32
goto h
}
goto d
i:v= *_i32(a,uint32(b)+16)
f=0
g=v+8
j:w=int32(*_u8(a,uint32(g)))
if w!=0{j=f
goto a
}
o=f+1
if c!=o{f=o
g=g+16
goto j
}
goto d
f:if c!=0{goto i
}
*_i32(a,uint32(e))=0
goto c
}
func Fn8193(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,h int32
var d int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(g-4128))
if b==0{goto b
}
d= *_i64(a,uint32(b)+120)
if d== -1{goto c
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
d:return
b:c=0
Fn13876(m,c,9022530,c)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
return
c: *_i32(a,uint32(l1)+8)=2
return
}
func Fn8276(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,f,e,g,c,h,i int32
b= *_i32(a,uint32(l0)+16)
d= *(*int32)(unsafe.Add(a,_consts[52]))
if b==d{goto a
}
f= *_i32(a,uint32(b)+288)
e= *_i32(a,uint32(f)+12)
g= *_i32(a,uint32(e)+12)
if d==g{goto a
}
c=0
Fn12023(m,e,l0,b,c,1,l1,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
return
a:Fn8273(m,l0-32,l1)
a=m.M
i=m.ExcPending
if i==0{return
}
b:return
}
func Fn8287(m*base.Module,l0 int32)int32{a:=m.M
var c,f int64
var d,g,h,i,j,b,e int32
_=h
c= *_i64(a,uint32(l0)+80)
d= *_i32(a,uint32(l0)+48)
f= *_i64(a,uint32(d-32))
if uint64(f)<=uint64(c){goto a
}
j= *_i32(a,uint32(d-24))
b=j+base.I32_wrap_i64(c)<<4
b:if b!=0{goto c
}
e=28089048
d:return e
a:g= *(*int32)(unsafe.Add(a,_consts[53]))
h=Fn11970(m,g,8961318,0)
a=m.M
i=m.ExcPending
if i==0{b=0
goto b
}
return 0
c:e=b
goto d
}
func Fn8364(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,i,c,j,d,k,l,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
h= *_i32(a,uint32(l0)+16)
b=h-88
i= *_i32(a,uint32(b))
if i==0{goto c
}
d=Fn8365(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l1))=d
l= *_i32(a,uint32(d)+4)
if l&64!=0{goto d
}
e=262
e: *_i32(a,uint32(l1)+8)=e
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
c:c=0
Fn13876(m,c,9057933,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return
d:e=6
goto e
}
func Fn8386(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,c,g,d,h,i,j,b,k,l int32
_=k
e= *_i32(a,uint32(l0)+28)
if e!=0{goto b
}
c= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(c-56))
if g== -1{goto c
}
i= *_i32(a,uint32(c-128))
j= *_i32(a,uint32(c-112))
b=0
k=Fn13433(m,i,j,b,8761134,11,l1,b,b,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return
b:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
c:d=0
Fn13876(m,d,9057933,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
}
func Fn8495(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g int32
var h int64
c=m.G0
a=c-16
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+8))=1
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+8
e=Fn11538(m,d,8784403,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
if e!= -1{g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
h= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(g-16)))=h
}else{}
m.G0=a+16
return
}
func Fn8512(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j int32
var k int64
_=i
c= *(*int32)(unsafe.Add(a,_consts[54]))
if c!=0{goto c
}
e=int32(*_u8(a,uint32(l1)+8))
if e==8{goto d
}
a:Fn13570(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return
c:b=0
Fn13876(m,b,9035678,b)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
e:h= *_i32(a,uint32(l1))
k=int64(*_u32(a,uint32(h)+8))
i=Fn13312(m,l0-88,k)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
return
d:f=int32(*_u8(a,uint32(l0-16)))
if f&4==0{goto e
}
goto a
goto a
}
func Fn8520(m*base.Module,l0 int32){a:=m.M
var c,b,e,d,f,g,h,i,j int32
c= *_i32(a,uint32(l0))
if c!=0{goto c
}
d:return
c:b= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
d=e-1
*_i32(a,uint32(b))=d
if d==0{goto e
}
g= *_i32(a,uint32(b)+4)
if g&-1008!=0{goto b
}
Fn13207(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:Fn13803(m,c+8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn11415(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto d
e:Fn13596(m,b)
a=m.M
f=m.ExcPending
if f==0{goto b
}
a:return
}
func Fn8725(m*base.Module,l0 int32){a:=m.M
var B,g,C,h,D,i,b,j,E,k,F,l,G,n,c,o int32
var H,p,I,q,J,r,d,s,K,t,L,u,N,v,e,w int32
var O,x,P,y,Q,z,f,A int32
B= *(*int32)(unsafe.Add(a,_consts[55]))
g=Fn13251(m,B,8489132,17)
a=m.M
if g!=0{C= *_i32(a,uint32(g))
h= *_i32(a,uint32(C+20))
D= *(*int32)(unsafe.Add(a,_consts[56]))
if h!=0{i=h
}else{i=D
}
b=i
}else{b=0
}
if b!=0{j=b+20
}else{j=0
}
*_i32(a,uint32(l0)+4)=j
E= *(*int32)(unsafe.Add(a,_consts[55]))
k=Fn13251(m,E,8497028,17)
a=m.M
if k!=0{F= *_i32(a,uint32(k))
l= *_i32(a,uint32(F+20))
G= *(*int32)(unsafe.Add(a,_consts[56]))
if l!=0{n=l
}else{n=G
}
c=n
}else{c=0
}
if c!=0{o=c+20
}else{o=0
}
*_i32(a,uint32(l0)+8)=o
H= *(*int32)(unsafe.Add(a,_consts[55]))
p=Fn13251(m,H,8792260,14)
a=m.M
if p!=0{I= *_i32(a,uint32(p))
q= *_i32(a,uint32(I+20))
J= *(*int32)(unsafe.Add(a,_consts[56]))
if q!=0{r=q
}else{r=J
}
d=r
}else{d=0
}
if d!=0{s=d+20
}else{s=0
}
*_i32(a,uint32(l0))=s
K= *(*int32)(unsafe.Add(a,_consts[55]))
t=Fn13251(m,K,8997949,17)
a=m.M
if t!=0{L= *_i32(a,uint32(t))
u= *_i32(a,uint32(L+20))
N= *(*int32)(unsafe.Add(a,_consts[56]))
if u!=0{v=u
}else{v=N
}
e=v
}else{e=0
}
if e!=0{w=e+20
}else{w=0
}
*_i32(a,uint32(l0)+16)=w
O= *(*int32)(unsafe.Add(a,_consts[55]))
x=Fn13251(m,O,8847650,16)
a=m.M
if x!=0{P= *_i32(a,uint32(x))
y= *_i32(a,uint32(P+20))
Q= *(*int32)(unsafe.Add(a,_consts[56]))
if y!=0{z=y
}else{z=Q
}
f=z
}else{f=0
}
if f!=0{A=f+20
}else{A=0
}
*_i32(a,uint32(l0)+12)=A
return
}
func Fn8813(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
Fn11185(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=Fn11160(m,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn11188(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
return
b:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
c:h= *_i32(a,uint32(b)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=h
i=int32(*_u16(a,uint32(b)+80))
j=i|16
*_u16(a,uint32(b)+80)=uint16(j)
return
}
func Fn8842(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,c,g,h,d int32
if l0!=0{goto a
}
c=0
Fn10898(m,c,8192,8962842,c)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
h= *(*int32)(unsafe.Add(a,_consts[46]))
if h!=0{goto c
}
d=92
d:return d
a:b= *_i32(a,uint32(l0)+16)
if 2<=uint32(b){goto e
}
if b==0{goto f
}
f=int32(*_u8(a,uint32(l0)+20))
return f
e:Fn11511(m,l1,8660899,0)
a=m.M
e=m.ExcPending
if e==0{return-500
}
b:return 0
f:return-1
c:d= -500
goto d
}
func Fn8909(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,e,k,l,i,b,c,j,r,s,n,o,p,f,g,t int32
var u,v,w,x,y,z,d,A,B,q int32
h=l2
e=0
k=9057044
l=int32(*_u8(a,uint32(l0)))
if l==e{f=k
g=e
goto a
}
i=l0+1
b=k
c=l
d:j=int32(*_u8(a,uint32(b)))
if j==0{goto e
}
if c==j{goto b
}
r=Fn37838(m,c)
a=m.M
s=Fn37838(m,j)
a=m.M
if r==s{goto b
}
f=b
g=c
a:t=Fn37838(m,g)
a=m.M
u=int32(*_u8(a,uint32(f)))
v=Fn37838(m,u)
a=m.M
if t-v!=0{goto f
}
if h!=0{goto g
}
y=Fn11470(m,1,24)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
d=y
h: *_i64(a,uint32(d)+8)= -1
*_i32(a,uint32(d))=0
*_u8(a,uint32(d)+16)=uint8(h)
A=Fn11127(m,23453432,d,h,1,3)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
q=A
i:return q
j:f=o
g=e
goto a
e:f=b
g=c
goto a
b:n=1
o=b+n
p=int32(*_u8(a,uint32(i)))
if p!=0{i=i+n
b=o
c=p
goto d
}
goto j
f:q=e
goto i
g:w=Fn11492(m,1,24)
a=m.M
x=m.ExcPending
if x==0{d=w
goto h
}
c:return 0
}
func Fn8913(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,d,k,l,i,b,c,j,r,s,n,o,p,e,f,t int32
var u,v,w,x,y,z,g,A,B,q int32
h=l2
d=0
k=8807162
l=int32(*_u8(a,uint32(l0)))
if l==d{e=k
f=d
goto a
}
i=l0+1
b=k
c=l
d:j=int32(*_u8(a,uint32(b)))
if j==0{goto e
}
if c==j{goto b
}
r=Fn37838(m,c)
a=m.M
s=Fn37838(m,j)
a=m.M
if r==s{goto b
}
e=b
f=c
a:t=Fn37838(m,f)
a=m.M
u=int32(*_u8(a,uint32(e)))
v=Fn37838(m,u)
a=m.M
if t-v!=0{goto f
}
if h!=0{goto g
}
y=Fn11470(m,1,12)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
g=y
h: *_u8(a,uint32(g)+8)=uint8(h)
*_i64(a,uint32(g))=0
A=Fn11127(m,23453452,g,h,1,3)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
q=A
i:return q
j:e=o
f=d
goto a
e:e=b
f=c
goto a
b:n=1
o=b+n
p=int32(*_u8(a,uint32(i)))
if p!=0{i=i+n
b=o
c=p
goto d
}
goto j
f:q=d
goto i
g:w=Fn11492(m,1,12)
a=m.M
x=m.ExcPending
if x==0{g=w
goto h
}
c:return 0
}
func Fn9033(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,c,b,g int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto b
}
f= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(f-4))
if c!=0{goto c
}
a: *_i32(a,uint32(l1)+8)=1
return
b:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
return
d:g= *_i32(a,uint32(b))
*_i32(a,uint32(b))=g+1
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=b
return
c:b= *_i32(a,uint32(c))
if b!=0{goto d
}
goto a
goto a
}
func Fn9034(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,i,b,j,k,l,n,c,o int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+28)
if g!=0{goto b
}
i= *_i32(a,uint32(l0)+16)
b=i-8
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+4)
l=m.T0[k].(func(*base.Module,int32)int32)(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
if l!=0{goto d
}
c=2
e: *_i32(a,uint32(l1)+8)=c
f:o=m.G0
m.G0=o+32
return
a:base.Wasm_trap_unreachable()
for{}
b:Fn11501(m)
a=m.M
h=m.ExcPending
if h==0{goto f
}
c:return
d:c=3
goto e
}
func Fn9053(m*base.Module,l0 int32)int32{a:=m.M
var P,Q,d,R,n,S,o,g,k,T,p,U,V,q,h,r int32
var W,e,f,s,X,l,t,u,Y,v,Z,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj int64
P= *_i32(a,uint32(l0)+24)
Q= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(P-int32(uint32(Q^-1)>>30)&1)<<4+56)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i64(a,uint32(d))=0
n=d+8
Fn13598(m,n,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=0
*_i32(a,uint32(n)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
k=d+40
T=int32(*_u8(a,uint32(l0)+19))
if T&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
U= *(*int32)(unsafe.Add(a,_consts[2]))
V= *_i32(a,uint32(U+p))
q=V
d:h= *_i32(a,uint32(q))
r=h+g<<4
W=int32(*_u8(a,uint32(l0)))
if W!=1{goto e
}
y=g&3
if y!=0{goto f
}
E=k
F=h
g:if uint32((g-1)&268435455)<3{goto a
}
b=E
c=F
h:ac= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ac
ad= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ad
G=24
ae= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ae
H=16
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=40
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=32
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=48
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=56
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=27826164
return d+8
b:return 0
c:q=l0+32
goto d
e:e=k
f=h
i:s=4
X= *_i32(a,uint32(f+s))
l= *_i32(a,uint32(f))
t=8
u= *_i32(a,uint32(f+t))
*_i32(a,uint32(e+t))=u
*_i32(a,uint32(e+s))=X
*_i32(a,uint32(e))=l
if u&65280!=0{goto j
}
k:v=12
Z= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=Z
w=16
x=f+w
if x!=r{e=e+w
f=x
goto i
}
goto a
j:Y= *_i32(a,uint32(l))
*_i32(a,uint32(l))=Y+1
goto k
f:i=k
z=y
j=h
l:aa= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=aa
ab= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ab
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
func Fn9057(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,d,S,k,T,o,g,l,U,p,V,W,q,h,r int32
var X,e,f,s,Y,n,t,u,Z,v,aa,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O,ab int32
var P,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
Q= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(Q-int32(uint32(R^-1)>>30)&1)<<4- -64)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
P=0
*_i64(a,uint32(d)+8)=P
*_i64(a,uint32(d))=P
k=d+16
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
l=d+48
U=int32(*_u8(a,uint32(l0)+19))
if U&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
V= *(*int32)(unsafe.Add(a,_consts[2]))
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
a:ab=0
*_u8(a,uint32(d)+8)=uint8(ab)
*_i64(a,uint32(d))=0
return k
b:return 0
c:q=l0+32
goto d
e:e=l
f=h
i:s=4
Y= *_i32(a,uint32(f+s))
n= *_i32(a,uint32(f))
t=8
u= *_i32(a,uint32(f+t))
*_i32(a,uint32(e+t))=u
*_i32(a,uint32(e+s))=Y
*_i32(a,uint32(e))=n
if u&65280!=0{goto j
}
k:v=12
aa= *_i32(a,uint32(f+v))
*_i32(a,uint32(e+v))=aa
w=16
x=f+w
if x!=r{e=e+w
f=x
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
func Fn9155(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,c int32
d=m.G0
b=d-16
m.G0=b
e=Fn37997(m,l0)
a=m.M
f= *(*int32)(unsafe.Add(a,_consts[57]))
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,e,1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l1
i=Fn13284(m,28010648,g,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
m.G0=b+16
if i!=0{goto b
}
c= -1
c:return c
a:return 0
b:c=0
goto c
}
func Fn9372(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,g,b,h,i,j,d,k,l,e int32
var n int64
f= *_i32(a,uint32(l0)+28)
if f!=1{goto a
}
i=int32(*_u8(a,uint32(l0)+56))
if i==9{goto b
}
*_i32(a,uint32(l1)+8)=2
return
a:c=1
Fn11502(m,c,c)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
b=0
Fn11503(m,1,b,b,b,b)
a=m.M
h=m.ExcPending
if h==0{return
}
c:return
b:j= *_i32(a,uint32(l0)+48)
n=int64(*_i32(a,uint32(j)+16))
d=Fn13327(m,28094152,n)
a=m.M
if d==0{goto d
}
k= *_i32(a,uint32(d))
l= *_i32(a,uint32(k)+8)
e=l
e:if e==0{goto f
}
*_i32(a,uint32(l1)+8)=3
return
d:e=0
goto e
f: *_i32(a,uint32(l1)+8)=2
return
}
func Fn9381(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,c,g,h,b,i,j,d int32
e=3
f=int32(*_u8(a,uint32(l1)+8))
switch f-4{case 0,1:d=e
goto a
case 2:goto c
default:}
b:d=2
a: *_i32(a,uint32(l0)+8)=d
return
c:c= *_i32(a,uint32(l1))
g=int32(*_i8(a,uint32(c)+20))
if 57<g{goto b
}
h= *_i32(a,uint32(c)+16)
b=0
i=Fn13637(m,c+20,h,b,b,b,b,b)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
if i!=0{d=e
goto a
}
goto b
d:return
}
func Fn9416(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-48
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+24
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+32
*(*int32)(unsafe.Add(b,uint32(a)))=a+40
e=Fn11538(m,d,8794555,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
if e!= -1{*(*int32)(unsafe.Add(b,uint32(l1)+8))=3
}else{}
m.G0=a+48
return
}
func Fn9517(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,f,S,k,T,o,g,l,U,p,V,W,q,h,r int32
var X,d,e,s,Y,n,t,u,Z,v,aa,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O int32
var P,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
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
V= *(*int32)(unsafe.Add(a,_consts[2]))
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
h:ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ad
ae= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ae
G=24
af= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=af
H=16
ag= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=ag
I=40
ah= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ah
J=32
ai= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ai
K=48
aj= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=aj
L=56
ak= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=ak
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a: *_i32(a,uint32(f)+36)=28080976
return k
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
l:ab= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ab
ac= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ac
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
func Fn9668(m*base.Module,l0 int32)int32{a:=m.M
var P,Q,f,R,k,S,o,g,l,T,p,U,V,q,h,r int32
var W,d,e,s,X,n,t,u,Y,v,Z,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj int64
P= *_i32(a,uint32(l0)+24)
Q= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(P-int32(uint32(Q^-1)>>30)&1)<<4+56)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i64(a,uint32(f))=0
k=f+8
Fn13598(m,k,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
l=f+40
T=int32(*_u8(a,uint32(l0)+19))
if T&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
U= *(*int32)(unsafe.Add(a,_consts[2]))
V= *_i32(a,uint32(U+p))
q=V
d:h= *_i32(a,uint32(q))
r=h+g<<4
W=int32(*_u8(a,uint32(l0)))
if W!=1{goto e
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
h:ac= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ac
ad= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ad
G=24
ae= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ae
H=16
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=40
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=32
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=48
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=56
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a: *_i32(a,uint32(f)+4)=0
*_i32(a,uint32(f))=23633200
return k
b:return 0
c:q=l0+32
goto d
e:d=l
e=h
i:s=4
X= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=X
*_i32(a,uint32(d))=n
if u&65280!=0{goto j
}
k:v=12
Z= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=Z
w=16
x=e+w
if x!=r{d=d+w
e=x
goto i
}
goto a
j:Y= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Y+1
goto k
f:i=l
z=y
j=h
l:aa= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=aa
ab= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ab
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
func Fn9669(m*base.Module,l0 int32)int32{a:=m.M
var P,Q,f,R,k,S,o,g,l,T,p,U,V,q,h,r int32
var W,d,e,s,X,n,t,u,Y,v,Z,w,x,y,i,z int32
var j,A,B,C,D,E,F,b,c,G,H,I,J,K,L,N int32
var O int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj int64
P= *_i32(a,uint32(l0)+24)
Q= *_i32(a,uint32(l0)+16)
f=Fn11462(m,(P-int32(uint32(Q^-1)>>30)&1)<<4+56)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i64(a,uint32(f))=0
k=f+8
Fn13598(m,k,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=0
*_i32(a,uint32(k)+24)=o
g= *_i32(a,uint32(l0)+24)
if g==o{goto a
}
l=f+40
T=int32(*_u8(a,uint32(l0)+19))
if T&2==0{goto c
}
p= *_i32(a,uint32(l0)+216)
if p==0{goto c
}
U= *(*int32)(unsafe.Add(a,_consts[2]))
V= *_i32(a,uint32(U+p))
q=V
d:h= *_i32(a,uint32(q))
r=h+g<<4
W=int32(*_u8(a,uint32(l0)))
if W!=1{goto e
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
h:ac= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ac
ad= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ad
G=24
ae= *_i64(a,uint32(c+G))
*_i64(a,uint32(b+G))=ae
H=16
af= *_i64(a,uint32(c+H))
*_i64(a,uint32(b+H))=af
I=40
ag= *_i64(a,uint32(c+I))
*_i64(a,uint32(b+I))=ag
J=32
ah= *_i64(a,uint32(c+J))
*_i64(a,uint32(b+J))=ah
K=48
ai= *_i64(a,uint32(c+K))
*_i64(a,uint32(b+K))=ai
L=56
aj= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=aj
N= -64
O=c-N
if O!=r{b=b-N
c=O
goto h
}
a: *_i32(a,uint32(f)+4)=0
*_i32(a,uint32(f))=23633284
return k
b:return 0
c:q=l0+32
goto d
e:d=l
e=h
i:s=4
X= *_i32(a,uint32(e+s))
n= *_i32(a,uint32(e))
t=8
u= *_i32(a,uint32(e+t))
*_i32(a,uint32(d+t))=u
*_i32(a,uint32(d+s))=X
*_i32(a,uint32(d))=n
if u&65280!=0{goto j
}
k:v=12
Z= *_i32(a,uint32(e+v))
*_i32(a,uint32(d+v))=Z
w=16
x=e+w
if x!=r{d=d+w
e=x
goto i
}
goto a
j:Y= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Y+1
goto k
f:i=l
z=y
j=h
l:aa= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=aa
ab= *_i64(a,uint32(j))
*_i64(a,uint32(i))=ab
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
func Fn9671(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f,g int32
c=m.G0
a=c-32
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=8876453
*(*int32)(unsafe.Add(b,uint32(a)+16))=8467054
Fn9007(m,2,a+16)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9402508
*(*int32)(unsafe.Add(b,uint32(a)))=8742104
Fn9007(m,2,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn9008(m)
b=m.M
g=m.ExcPending
if g==0{m.G0=a+32
return
}
a:return
}
func Fn9710(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,c,d,e,f,g,j,k,l,n,h int32
b=0
i=int32(*_u8(a,uint32(l1)+8))
if i==6{goto b
}
f=9844351
g=b
c:Fn4352(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn4376(m,l0,f,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto d
}
h=b
e:return h
b:c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+16)
if d!=0{goto f
}
e=9844351
g:f=e
g=d
goto c
f:e=c+20
goto g
a:return 0
d:Fn9705(m,l2,8847860)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h= -1
goto e
}
func Fn9711(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,c,d,e,f,g,j,k,l,n,h int32
b=0
i=int32(*_u8(a,uint32(l1)+8))
if i==6{goto b
}
f=9844351
g=b
c:Fn4352(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn4377(m,l0,f,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto d
}
h=b
e:return h
b:c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+16)
if d!=0{goto f
}
e=9844351
g:f=e
g=d
goto c
f:e=c+20
goto g
a:return 0
d:Fn9705(m,l2,8490075)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h= -1
goto e
}
func Fn9712(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,c,d,e,f,g,j,k,l,n,h int32
b=0
i=int32(*_u8(a,uint32(l1)+8))
if i==6{goto b
}
f=9844351
g=b
c:Fn4352(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn4371(m,l0,f,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto d
}
h=b
e:return h
b:c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+16)
if d!=0{goto f
}
e=9844351
g:f=e
g=d
goto c
f:e=c+20
goto g
a:return 0
d:Fn9705(m,l2,8932470)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h= -1
goto e
}
func Fn9713(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,c,d,e,f,g,j,k,l,n,h int32
b=0
i=int32(*_u8(a,uint32(l1)+8))
if i==6{goto b
}
f=9844351
g=b
c:Fn4352(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn4374(m,l0,f,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto d
}
h=b
e:return h
b:c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+16)
if d!=0{goto f
}
e=9844351
g:f=e
g=d
goto c
f:e=c+20
goto g
a:return 0
d:Fn9705(m,l2,8455570)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h= -1
goto e
}
func Fn9714(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,c,d,e,f,g,j,k,l,n,h int32
b=0
i=int32(*_u8(a,uint32(l1)+8))
if i==6{goto b
}
f=9844351
g=b
c:Fn4352(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn4372(m,l0,f,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto d
}
h=b
e:return h
b:c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+16)
if d!=0{goto f
}
e=9844351
g:f=e
g=d
goto c
f:e=c+20
goto g
a:return 0
d:Fn9705(m,l2,8934007)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h= -1
goto e
}
func Fn9715(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,c,d,e,f,g,j,k,l,n,h int32
b=0
i=int32(*_u8(a,uint32(l1)+8))
if i==6{goto b
}
f=9844351
g=b
c:Fn4352(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn4373(m,l0,f,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto d
}
h=b
e:return h
b:c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+16)
if d!=0{goto f
}
e=9844351
g:f=e
g=d
goto c
f:e=c+20
goto g
a:return 0
d:Fn9705(m,l2,8998892)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h= -1
goto e
}
func Fn9725(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,c,d,e,f,g,j,k,l,n,h int32
b=0
i=int32(*_u8(a,uint32(l1)+8))
if i==6{goto b
}
f=9844351
g=b
c:Fn4352(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn4375(m,l0,f,g)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{goto d
}
h=b
e:return h
b:c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+16)
if d!=0{goto f
}
e=9844351
g:f=e
g=d
goto c
f:e=c+20
goto g
a:return 0
d:Fn9705(m,l2,8827907)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h= -1
goto e
}
func Fn9789(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,f,c,d,g,e int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
switch l1-1{case 0:e=a
goto a
case 1:goto b
default:}
f=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
c=f*10+a*100
d=2
c:g=int32(*(*uint8)(unsafe.Add(b,uint32(d+l0))))
e=g+c
a:return e&255
b:c=a*10
d=1
goto c
}
func Fn9857(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,g,p,q,r,s,h,b,i,c,j,x,y,k int32
var t,u,v,d,e,z,A,B,w,C,f int32
l=int32(*_u8(a,uint32(l2)))
n= *_i32(a,uint32(l0))
if n==0{goto d
}
g=0
if l==g{f=g
goto a
}
p=n+20
q=Fn37997(m,l2)
a=m.M
if q==0{goto e
}
r=int32(*_u8(a,uint32(l2)))
if r!=0{goto f
}
v=p
g:d=v
e=0
b:z=Fn37838(m,e)
a=m.M
A=int32(*_u8(a,uint32(d)))
B=Fn37838(m,A)
a=m.M
w=z-B
h:if w!=0{f=g
goto a
}
i:C=0
*_u8(a,uint32(l1))=uint8(C)
f=1
a:return f
d:o=0
if l==o{goto i
}
f=o
goto a
e:w=0
goto h
f:s=1
h=l2+s
b=p
i=q-s
c=r
j:j=int32(*_u8(a,uint32(b)))
if j==0{d=b
e=c
goto b
}
if i==0{d=b
e=c
goto b
}
if c!=j{goto k
}
c:k=1
t=b+k
u=int32(*_u8(a,uint32(h)))
if u!=0{h=h+k
b=t
i=i-k
c=u
goto j
}
v=t
goto g
k:x=Fn37838(m,c)
a=m.M
y=Fn37838(m,j)
a=m.M
if x!=y{d=b
e=c
goto b
}
goto c
goto c
}
func Fn9858(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,g,p,q,r,s,h,b,i,c,j,y,z,k int32
var t,u,v,d,e,A,B,C,w,x,f int32
l=int32(*_u8(a,uint32(l2)))
n= *_i32(a,uint32(l0))
if n==0{goto d
}
g=0
if l==g{f=g
goto a
}
p=n+20
q=Fn37997(m,l2)
a=m.M
if q==0{goto e
}
r=int32(*_u8(a,uint32(l2)))
if r!=0{goto f
}
v=p
g:d=v
e=0
b:A=Fn37838(m,e)
a=m.M
B=int32(*_u8(a,uint32(d)))
C=Fn37838(m,B)
a=m.M
w=A-C
h:if w!=0{f=g
goto a
}
i:x=1
*_u8(a,uint32(l1))=uint8(x)
f=x
a:return f
d:o=0
if l==o{goto i
}
f=o
goto a
e:w=0
goto h
f:s=1
h=l2+s
b=p
i=q-s
c=r
j:j=int32(*_u8(a,uint32(b)))
if j==0{d=b
e=c
goto b
}
if i==0{d=b
e=c
goto b
}
if c!=j{goto k
}
c:k=1
t=b+k
u=int32(*_u8(a,uint32(h)))
if u!=0{h=h+k
b=t
i=i-k
c=u
goto j
}
v=t
goto g
k:y=Fn37838(m,c)
a=m.M
z=Fn37838(m,j)
a=m.M
if y!=z{d=b
e=c
goto b
}
goto c
goto c
}
func Fn9868(m*base.Module,l0 int32){a:=m.M
var b,g,c,d,h,i,e,j,f int32
b=0
g= *_i32(a,uint32(l0))
if b<g{c=b
d=b
for{h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h+c))
Fn38023(m,i)
a=m.M
e=d+1
j= *_i32(a,uint32(l0))
if e<j{c=c+4
d=e
continue
}
break
break
}
}else{}
f= *_i32(a,uint32(l0)+4)
if f!=0{Fn38023(m,f)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
return
}
func Fn9885(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,b,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l1)+12)
if f==0{goto b
}
c:b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e:Fn38023(m,l1)
a=m.M
j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l1)+4)
Fn38023(m,g)
a=m.M
goto c
d:h= *_i32(a,uint32(l1))
m.T0[b].(func(*base.Module,int32))(m,h)
a=m.M
i=m.ExcPending
if i==0{goto e
}
return
}
func Fn9952(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,d,e,c,g int32
f=0
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(f)
d=1
*_i32(a,uint32(b)+12)=d
e=l1+d
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=l1
c=Fn38022(m,e)
a=m.M
*_i32(a,uint32(b)+8)=c
if l1!=0{base.MemoryCopy(m,c,l0,l1)
}else{}
g=0
*_u8(a,uint32(l1+c))=uint8(g)
return b
}
func Fn9998(m*base.Module,l0 int32){a:=m.M
var g,h,i,b,j,k,l,d,n,o,p,q,r,s,c,t int32
var e,f,u int32
g=m.G0
h=m.G4
if g-h<65536{goto a
}
i=m.G0
m.G0=i-32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:r= *_i32(a,uint32(l0)+16)
if r!=0{goto d
}
e:c= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(c)+12)
e=t-1
*_i32(a,uint32(c)+12)=e
if e==0{goto f
}
g:Fn38023(m,l0)
a=m.M
u=m.G0
m.G0=u+32
return
a:base.Wasm_trap_unreachable()
for{}
b:j=m.G0
k=m.G4
if j-k<65536{goto h
}
l=m.G0
m.G0=l-32
d= *_i32(a,uint32(b)+12)
if d!=0{goto i
}
j:n= *_i32(a,uint32(b)+16)
if n!=0{goto k
}
l:p= *_i32(a,uint32(b)+8)
Fn9957(m,p)
a=m.M
Fn38023(m,b)
a=m.M
q=m.G0
m.G0=q+32
goto c
h:base.Wasm_trap_unreachable()
for{}
i:Fn9998(m,d)
a=m.M
goto j
k:o= *_i32(a,uint32(b))
Fn38023(m,o)
a=m.M
goto l
d:s= *_i32(a,uint32(l0))
Fn38023(m,s)
a=m.M
goto e
f:f= *_i32(a,uint32(c)+8)
if f!=0{goto m
}
n:Fn38023(m,c)
a=m.M
goto g
m:Fn38023(m,f)
a=m.M
goto n
}
func Fn10022(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,q,e,f,j,g,b,k,l,h,r,n,o,s,p,t int32
var u,d,i,v int32
c=Fn38022(m,16)
a=m.M
q=Fn37997(m,l0)
a=m.M
e=q+1
f=Fn38022(m,e)
a=m.M
if f==0{}else{if e==0{}else{base.MemoryCopy(m,f,l0,e)
}
}
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=f
j=128
g=0
b=Fn38022(m,20)
a=m.M
*_i32(a,uint32(b)+16)=g
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b)+12)=j
k=Fn38022(m,512)
a=m.M
*_i32(a,uint32(b))=k
l=j
h=k
for{r=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(h))=r
n=l-1
if n!=0{l=n
h=h+4
continue
}
break
break
}
*_i32(a,uint32(c)+8)=b
o= *_i32(a,uint32(l1)+4)
s= *_i32(a,uint32(o)+20)
p=1
t= *_i32(a,uint32(o)+8)
u= *_i32(a,uint32(t))
d=(s+p)*u
i=Fn38024(m,p,12)
a=m.M
if d!=0{v=Fn38024(m,1,int32(uint32(d)>>3)+base.B2i32(d&7!=0))
a=m.M
*_i32(a,uint32(i)+4)=v
}else{}
*_i32(a,uint32(i))=d
*_i32(a,uint32(c)+12)=i
return c
}
func Fn10058(m*base.Module,l0 int32){a:=m.M
var c,h,b,d,i,e,f,j,g,k,l int32
c=0
h= *_i32(a,uint32(l0))
if h!=0{b=c
d=c
for{i= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(i+b))
f= *_i32(a,uint32(e)+12)
j= *_i32(a,uint32(f)+4)
Fn38023(m,j)
a=m.M
Fn38023(m,f)
a=m.M
Fn38023(m,e)
a=m.M
g=d+1
k= *_i32(a,uint32(l0))
if uint32(g)<uint32(k){b=b+4
d=g
continue
}
break
break
}
}else{}
l= *_i32(a,uint32(l0)+8)
Fn38023(m,l)
a=m.M
Fn38023(m,l0)
a=m.M
return
}
func Fn10145(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e int32
var f,g int64
var b float64
c=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if c&1==0{goto a
}
f=Fn9959(m)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
g= *(*int64)(unsafe.Add(a,_consts[59]))
b=base.F64_div(base.F64_convert_i64_u(f-g),float64(1e+09))
c: *_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=b
return
a:Fn13870(m,2,9572076,0)
a=m.M
d=m.ExcPending
if d==0{b=float64(0)
goto c
}
b:return
}
func Fn10286(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn13579(m,l0,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{goto b
}
if a==0{goto a
}
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+4)))
if e&16==0{goto a
}
f=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if f!=1{goto a
}
g= *(*int32)(unsafe.Add(b,uint32(l1)+16))
switch g-3{case 0:c=28085304
goto c
case 1:goto d
default:}
a:c=a
c:return c
b:return 0
d:return 28085212
}
func Fn10305(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,b,c,i,d,j,e int32
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
h= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(h-16))
if b==0{goto c
}
d=Fn15694(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if d== -1{goto d
}
if d!=0{goto e
}
e=2
f: *_i32(a,uint32(l1)+8)=e
return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
c:c=0
Fn13876(m,c,8859449,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
d: *_i32(a,uint32(l1)+8)=2
return
e:e=3
goto f
}
func Fn10436(m*base.Module,l0 int32){a:=m.M
var e,f,g,h,b,c,i,j,d,k,l int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
Fn13601(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=l0-32
c= *_i32(a,uint32(b))
if c==0{goto b
}
i=Fn10433(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=0
*_i32(a,uint32(b))=d
if i==d{goto b
}
Fn13860(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
d:l=m.G0
m.G0=l+32
return
a:return
b:goto d
}
func Fn10471(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,c,b,h int32
var i,d int64
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
g= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(g-32))
if c!=0{goto b
}
c:Fn13880(m,8521288,0)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
d:return
e:if b==0{goto f
}
i= *_i64(a,uint32(b)+48)
d=i
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d
return
b:b= *_i32(a,uint32(c))
if b!=0{goto e
}
goto c
f:d= -1
goto g
}
func Fn10588(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var c,d,e,a,f,g,h,i int32
var j int64
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
f= *(*int32)(unsafe.Add(b,uint32(l0)+860))
g= *(*int32)(unsafe.Add(b,uint32(f)+32))
j= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=j
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,a)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
m.G0=a+16
return h
}
}
func Fn10597(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,e,a,f,g,h,i int32
var j int64
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
f= *(*int32)(unsafe.Add(b,uint32(l0)+860))
g= *(*int32)(unsafe.Add(b,uint32(f)+8))
j= *(*int64)(unsafe.Add(b,uint32(a)+8))
*(*int64)(unsafe.Add(b,uint32(a)))=j
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,a)
b=m.M
i=m.ExcPending
if i!=0{return 0
}
m.G0=a+16
return h
}
}
func Fn10657(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+16)
if b==0{goto b
}
if b==8993572{goto b
}
Fn11415(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
b:Fn13757(m,l0+20)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn13757(m,l0+36)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn13313(m,l0+56)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn13313(m,l0+112)
a=m.M
g=m.ExcPending
if g==0{Fn38023(m,l0)
a=m.M
return 0
}
a:return 0
}
func Fn10689(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
_=f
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
e:h= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto f
}
goto c
d:f=Fn11207(m,b,3)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l0))=0
goto e
}
f:return
}
func Fn10717(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,b,f,g,j,h,k,l int32
var e,n,o,p,q,r,c,d int64
i= *_i32(a,uint32(l3))
e= -2
if l2==0{c=e
goto a
}
b= *_i32(a,uint32(l3))
f=int32(*_u8(a,uint32(b)))
if uint32(f)<=250{goto d
}
switch f-251{case 0:goto e
case 1:goto f
case 2:goto g
default:}
if uint32(l2)<9{c=e
goto a
}
*_i32(a,uint32(l3))=b+9
r=int64(*_u32(a,uint32(b)+1))
c=r
a:d=c
b:g=base.I32_wrap_i64(d)
if l2==0{goto c
}
j= *_i32(a,uint32(l3))
if uint32(g)<=uint32(l2+(i-j)){goto c
}
h=0
Fn10898(m,h,2,8513877,h)
a=m.M
k=m.ExcPending
if k!=0{goto h
}
*_i32(a,uint32(l3))=0
return
d: *_i32(a,uint32(l3))=b+1
n=int64(*_u8(a,uint32(b)))
d=n
goto b
g:if uint32(l2)<4{c=e
goto a
}
*_i32(a,uint32(l3))=b+4
p=int64(*_u16(a,uint32(b)+1))
q=int64(*_u8(a,uint32(b)+3))
d=p|q<<16
goto b
f:if uint32(l2)<3{c=e
goto a
}
*_i32(a,uint32(l3))=b+3
o=int64(*_u16(a,uint32(b)+1))
d=o
goto b
e: *_i32(a,uint32(l3))=b+1
d= -1
goto b
c:Fn10705(m,l0,l1,l2,l3,g)
a=m.M
l=m.ExcPending
if l==0{return
}
h:return
}
func Fn10731(m*base.Module,l0 int32,l1 int64)int32{b:=m.M
var f,g,h,c,e,d,i,j,k,a,l int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
c=1
if l0==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(l0)))
if e==0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(e)+28))
if d==0{a=c
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(d)+68))
j=m.T0[i].(func(*base.Module,int32,int64)int32)(m,d,l1)
b=m.M
k=m.ExcPending
if k!=0{goto c
}
a=j
a:l=m.G0
m.G0=l+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn10745(m*base.Module,l0 int32)int64{b:=m.M
var c,f,a int64
var g,h,i,e,d,j,k,l int32
c=0
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
m.G0=i-32
if l0==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(l0)))
if e==0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(e)+28))
if d==0{a=c
goto a
}
j= *(*int32)(unsafe.Add(b,uint32(d)+56))
f=m.T0[j].(func(*base.Module,int32)int64)(m,d)
b=m.M
k=m.ExcPending
if k!=0{goto c
}
a=f
a:l=m.G0
m.G0=l+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn10762(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:l=m.G0
m.G0=l+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b))
g= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
i= *_i32(a,uint32(l0))
j= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[j].(func(*base.Module,int32))(m,i)
a=m.M
k=m.ExcPending
if k==0{*_i32(a,uint32(l0))=0
goto c
}
d:return
}
func Fn10799(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,c,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b=l0+52
g= *_i32(a,uint32(b)+556)
h= *_i32(a,uint32(g))
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c= *_i32(a,uint32(l0)+24)
if c!=0{goto c
}
d:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
c:j= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[j].(func(*base.Module,int32))(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
goto d
}
func Fn10847(m*base.Module,l0 int32){a:=m.M
var c,e,b,f,d,g int32
c= *_i32(a,uint32(l0)+16)
if c!=0{goto c
}
d:b= *_i32(a,uint32(l0)+44)
if b==0{goto a
}
if b==l0+24{goto a
}
Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l0)+44)=0
a:d= *_i32(a,uint32(l0)+584)
if d!=0{goto e
}
f:return
c:Fn11415(m,c)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+16)=0
goto d
}
b:return
e:Fn11415(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l0)+584)=0
goto f
}
func Fn10873(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,b,h,i int32
c=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if c!=0{goto b
}
c:Fn13408(m,l1,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
b:Fn13318(m,28085920,8269)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn13313(m,28085920)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[62]))
Fn10803(m,f,1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=0
*(*uint8)(unsafe.Add(a,_consts[61]))=uint8(b)
*(*int32)(unsafe.Add(a,_consts[62]))=b
Fn13313(m,28085984)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return 0
}
func Fn10973(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,d,f int32
var g int64
e= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+20)=e
g= *_i64(a,uint32(l1)+8)
b=0
*_i32(a,uint32(l1)+12)=b
*_i64(a,uint32(l1)+24)=g
*_i64(a,uint32(l1)+4)=0
c= *_i32(a,uint32(l1)+16)
d= -2
*_i32(a,uint32(l1)+16)=c&d
f= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=f&d|c&1
return b
}
func Fn10979(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+36)
if b==0{goto a
}
c= *_i32(a,uint32(l0)+32)
if c==0{goto a
}
m.T0[b].(func(*base.Module,int32))(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
a: *_i32(a,uint32(l0)+32)=l1
*_i32(a,uint32(l0)+36)=446
h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn11049(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,b,h int32
_=f
c=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if c==0{goto a
}
b:f=Fn13286(m,28089216,l0,28086440)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
b= *(*int32)(unsafe.Add(a,_consts[64]))
h= *_i32(a,uint32(b))
*_i32(a,uint32(b))=h+1
return 0
a:d=Fn13254(m)
a=m.M
e=m.ExcPending
if e==0{*(*int32)(unsafe.Add(a,_consts[63]))=775
*(*int32)(unsafe.Add(a,_consts[64]))=d
goto b
}
c:return 0
}
func Fn11112(m*base.Module,l0 int32)int32{c:=m.M
var b,f,g,h,d,e,i,j,a,k int32
b=0
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
if l0==0{a=b
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d==0{a=b
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(d)))
if e==0{a=b
goto a
}
i=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
c=m.M
j=m.ExcPending
if j!=0{goto c
}
a=base.B2i32(i!= -1)
a:k=m.G0
m.G0=k+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn11113(m*base.Module,l0 int32){a:=m.M
var e,f,g,b,c,d,h,i,j int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
m.G0=g-32
b=l0-8
c= *_i32(a,uint32(b))
if c==0{goto a
}
d= *_i32(a,uint32(c)+8)
if d==0{goto a
}
m.T0[d].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
a:Fn13600(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
j=m.G0
m.G0=j+32
return
c:base.Wasm_trap_unreachable()
for{}
b:return
}
func Fn11129(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0))
b= *_i32(a,uint32(f)+8)
if b!=0{goto b
}
c:h=int32(*_u8(a,uint32(l0)+40))
if h==1{goto d
}
Fn11415(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
f:j=m.G0
m.G0=j+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[b].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g==0{goto c
}
e:return
d:Fn38023(m,l0)
a=m.M
goto f
}
func Fn11137(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,f,s,d,g,t,h,u,i,j,v,k,e,l,w int32
var x,n,y,z,o,p,A,q,B,r,C,D,E int32
b= *_i32(a,uint32(l0)+4)
if b==0{goto b
}
*_i32(a,uint32(b)+48)=0
c= *_i32(a,uint32(b)+16)
if c!=0{goto d
}
e:j= *_i32(a,uint32(b)+20)
if j!=0{goto f
}
g:p= *_i32(a,uint32(b)+56)
if p!=0{goto h
}
i:q= *_i32(a,uint32(b)+64)
if q!=0{goto j
}
c:r= *_i32(a,uint32(b)+72)
if r==0{goto b
}
Fn11415(m,r)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:D= *_i32(a,uint32(l0)+4)
Fn11415(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
d:f= *_i32(a,uint32(b))
if f!=0{goto k
}
i=c
l:Fn38023(m,i)
a=m.M
*_i32(a,uint32(b)+16)=0
goto e
k:s= *_i32(a,uint32(b)+8)
d=c+s<<2
g=f
m:t= *_i32(a,uint32(d))
Fn38023(m,t)
a=m.M
h=g-1
if h!=0{d=d+4
g=h
goto m
}
u= *_i32(a,uint32(b)+16)
i=u
goto l
f:v= *_i32(a,uint32(b))
if v!=0{goto n
}
o=j
o:Fn38023(m,o)
a=m.M
*_i32(a,uint32(b)+20)=0
goto g
n:k=0
e=k
l=k
p:w= *_i32(a,uint32(b)+20)
x= *_i32(a,uint32(w+e))
Fn38023(m,x)
a=m.M
n=l+1
y= *_i32(a,uint32(b))
if uint32(n)<uint32(y){e=e+4
l=n
goto p
}
z= *_i32(a,uint32(b)+20)
o=z
goto o
h:Fn11415(m,p)
a=m.M
A=m.ExcPending
if A==0{goto i
}
a:return 0
j:Fn11415(m,q)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
goto c
}
func Fn11142(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,f,e,g,h int32
c= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(c))
d= *_i32(a,uint32(b)+4)
if d&64!=0{goto a
}
f= *_i32(a,uint32(b))
e=f-1
*_i32(a,uint32(b))=e
if e!=0{goto a
}
if d&128!=0{goto c
}
Fn11415(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:Fn11415(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
return 0
c:Fn38023(m,b)
a=m.M
goto a
b:return 0
}
func Fn11152(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
var k int64
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b))
if c==0{*_i64(a,uint32(l3))= -1
return-1
}
d=Fn11225(m,c,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *_i32(a,uint32(b))
k= *_i64(a,uint32(f)+120)
*_i64(a,uint32(l3))=k
g=int32(*_u16(a,uint32(l0)+80))
h= *_i32(a,uint32(b))
i=int32(*_u16(a,uint32(h)+80))
j=g&65527|i&8
*_u16(a,uint32(l0)+80)=uint16(j)
return d
}
func Fn11173(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,l,f,b,g,c,h,u,v,i,n,o,p,d,e,w int32
var x,y,q,r,s,z,A,j,B,C,D,E,t int32
if l2&4==0{goto c
}
j=l1
d:if l2&1!=0{goto e
}
D=Fn14104(m,j,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
t=D
f:return t
c:k=9439286
l=int32(*_u8(a,uint32(l1)))
if l!=0{goto g
}
p=k
h:d=p
e=0
b:w=Fn37838(m,e)
a=m.M
x=int32(*_u8(a,uint32(d)))
y=Fn37838(m,x)
a=m.M
if w-y!=0{goto i
}
q=7
j:r=l1+q
s=1
z=Fn10878(m,r,int32(uint32(l2^-1)>>(uint(s)%32))&s)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{t= -1
goto f
}
j=r
goto d
g:f=l1+1
b=k
g=6
c=l
k:h=int32(*_u8(a,uint32(b)))
if h==0{d=b
e=c
goto b
}
if g==0{d=b
e=c
goto b
}
if c!=h{goto l
}
m:i=1
n=b+i
o=int32(*_u8(a,uint32(f)))
if o!=0{f=f+i
b=n
g=g-i
c=o
goto k
}
p=n
goto h
l:u=Fn37838(m,c)
a=m.M
v=Fn37838(m,h)
a=m.M
if u!=v{d=b
e=c
goto b
}
goto m
i:q=0
goto j
a:return 0
e:B=Fn14105(m,j,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return B
}
func Fn11192(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var d,b,e,f,g,h,c,i int32
d=m.G0
b=d-16
m.G0=b
if l2&8!=0{goto a
}
b:m.G0=b+16
return
a: *_i32(a,uint32(b)+12)=l7
e=Fn13851(m,0,l6,l7)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
if l0!=0{goto d
}
c=9151078
e:Fn11190(m,c,l1,0,l3,l4,l5,e)
a=m.M
i=m.ExcPending
if i==0{goto b
}
c:return
d:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+20)
c=h
goto e
}
func Fn11235(m*base.Module,l0 int32)int32{a:=m.M
var b,c,f,g,d,h,i,j,k,e,l,n int32
b= *(*int32)(unsafe.Add(a,_consts[65]))
if b!=0{goto b
}
c=Fn11440(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[65]))=c
g= *(*int32)(unsafe.Add(a,_consts[66]))
d=0
Fn13253(m,c,g,d,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[65]))
Fn13322(m,i,28087856,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *(*int32)(unsafe.Add(a,_consts[65]))
e=k
c:l=Fn13309(m,e,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return l
b:e=b
goto c
a:return 0
}
func Fn11316(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,b int32
c= -1
d=int32(*_u8(a,uint32(l0)+8))
switch d-1{case 0,1:goto c
case 2,3,4,5:b=c
goto b
case 6:goto a
default:}
if d==253{goto a
}
b=c
b:return b
a:g=Fn11319(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
b=g
goto b
c:e=Fn13254(m)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=e
goto a
}
d:return 0
}
func Fn11324(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,i,c,d int32
var e float64
b=int32(*_u8(a,uint32(l1)+8))
if b!=5{goto c
}
e= *_f64(a,uint32(l1))
if base.F64_eq(e,e)!=0{goto a
}
return-1
b: *_i32(a,uint32(l0)+8)=d
return 0
a:h=Fn13668(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
if h!=0{goto e
}
c=2
f:d=c
goto b
c:if b!=253{goto a
}
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(f)+24)
if g!=0{d=3
goto b
}
return-1
d:return 0
e:c=3
goto f
}
func Fn11333(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,c,g,d int32
e= *(*int32)(unsafe.Add(a,_consts[67]))
b= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=b+1
f= *_i32(a,uint32(l1)+4)
c=2
*_i32(a,uint32(f+b<<(uint(c)%32)))=l0
g= *_i32(a,uint32(l1)+8)
d=g+b*112
*_i32(a,uint32(d))=b
*_i32(a,uint32(l0+e<<(uint(c)%32)+132))=d
return
}
func Fn11420(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
c=m.G0
b=c-16
m.G0=b
d=1
*(*uint8)(unsafe.Add(a,_consts[68]))=uint8(d)
e= *(*int32)(unsafe.Add(a,_consts[69]))
if e==0{goto a
}
b:h=int32(*_u8(a,uint32(l0)+172))
m.G0=b+16
return 0-h
a:f= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=f
Fn11419(m,b)
a=m.M
g=m.ExcPending
if g==0{goto b
}
return 0
}
func Fn11486(m*base.Module,l0 int32){a:=m.M
var b,c,h,p,q,i,r,j,s,k,l,d,t,n,g,e int32
var u,v,o,w,x int32
var f,y,z int64
if l0!=0{goto d
}
e:return
d:b= *(*int32)(unsafe.Add(a,_consts[70]))
c= *_i32(a,uint32(b)+236)
f=base.I64_extend_i32_u(int32(uint32(l0)>>3))
h=0
p=int32(*_u8(a,uint32(c)+8))
if p&4!=0{goto f
}
j= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(c)+12)
k= *_i32(a,uint32(j+(s|base.I32_wrap_i64(f))<<2))
if k== -1{g=h
goto a
}
l=k
g:d=l+j
z= *_i64(a,uint32(d)+16)
if z!=f{goto b
}
t= *_i32(a,uint32(d)+24)
if t!=0{goto b
}
e=d
c:u= *_i32(a,uint32(b)+8)
v= *_i32(a,uint32(e))
o=u-v
*_i32(a,uint32(b)+140)=o
*_i32(a,uint32(b)+8)=o
w= *_i32(a,uint32(b)+236)
Fn13308(m,w,e)
a=m.M
x=m.ExcPending
if x!=0{goto h
}
Fn38023(m,l0)
a=m.M
goto e
a:e=g
goto c
f:y=int64(*_u32(a,uint32(c)+20))
if uint64(f)<uint64(y){goto i
}
j:e=0
goto c
i:q= *_i32(a,uint32(c)+16)
i=q+base.I32_wrap_i64(f)<<4
r=int32(*_u8(a,uint32(i)+8))
if r!=0{g=i
goto a
}
goto j
k:g=h
goto a
b:n= *_i32(a,uint32(d)+12)
if n!= -1{l=n
goto g
}
goto k
h:return
}
func Fn11510(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,b,c,f,j,d,k,g,l,n,o,p,e,h,q,r int32
i=m.G0
b=i-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[71]))
f= *_i32(a,uint32(c)+12)
j=int32(*_u8(a,uint32(f)))
if j!=1{d= *_i32(a,uint32(c)+12)
k=int32(*_u8(a,uint32(d)))
if k==1{e=d
}else{g= *_i32(a,uint32(c))
l=int32(*_u8(a,uint32(g)+24))
if l&252!=204{e=d
}else{n= *(*int32)(unsafe.Add(a,_consts[72]))
o= *_i32(a,uint32(g)+16)
p= *_i32(a,uint32(n+o<<2))
e=p
}
}
h=e
}else{h=f
}
*_i32(a,uint32(b)+12)=l2
q= *(*int32)(unsafe.Add(a,_consts[73]))
Fn11512(m,q,h,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{return
}
m.G0=b+16
return
}
func Fn11511(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,b,c,f,j,d,k,g,l,n,o,p,e,h,q,r int32
i=m.G0
b=i-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[71]))
f= *_i32(a,uint32(c)+12)
j=int32(*_u8(a,uint32(f)))
if j!=1{d= *_i32(a,uint32(c)+12)
k=int32(*_u8(a,uint32(d)))
if k==1{e=d
}else{g= *_i32(a,uint32(c))
l=int32(*_u8(a,uint32(g)+24))
if l&252!=204{e=d
}else{n= *(*int32)(unsafe.Add(a,_consts[72]))
o= *_i32(a,uint32(g)+16)
p= *_i32(a,uint32(n+o<<2))
e=p
}
}
h=e
}else{h=f
}
*_i32(a,uint32(b)+12)=l2
q= *(*int32)(unsafe.Add(a,_consts[74]))
Fn11512(m,q,h,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{return
}
m.G0=b+16
return
}
func Fn11529(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var d,e,b,c,f,g int32
var h int64
var i float64
d=int32(*_u8(a,uint32(l0)+8))
if d==4{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[71]))
b= *_i32(a,uint32(e)+32)
if b==0{goto a
}
c= *_i32(a,uint32(b)+12)
if c==0{goto a
}
f= *_i32(a,uint32(c)+4)
if 0<=f{goto a
}
return math.Float64frombits(uint64(0x7ff8000000000000))
b:h= *_i64(a,uint32(l0))
return base.F64_convert_i64_s(h)
a:i=Fn11528(m,l0,l1)
a=m.M
g=m.ExcPending
if g==0{return i
}
return float64(0)
}
func Fn11614(m*base.Module,l0 int32){a:=m.M
var c,g,b,h,e,f,i,d,j,k int32
_=j
c=0
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+8)=1
h= *(*int32)(unsafe.Add(a,_consts[71]))
e= *_i32(a,uint32(h)+32)
if e==c{d=c
}else{f= *_i32(a,uint32(e)+12)
if f==0{d=c
}else{i= *_i32(a,uint32(f)+4)
d=int32(uint32(i)>>31)
}
}
j=Fn11612(m,l0,b,d)
a=m.M
k=m.ExcPending
if k!=0{return
}
m.G0=b+16
return
}
func Fn11753(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+8
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
e=Fn11538(m,d,9198473,a)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!= -1{goto c
}
b:m.G0=a+16
return
a:return
c:g= *(*int32)(unsafe.Add(b,uint32(a)+12))
h= *(*int32)(unsafe.Add(b,uint32(a)+8))
Fn11754(m,l1,g,h)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn11788(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e,f,g,h,i,j,c int32
d=m.G0
a=d-16
m.G0=a
e= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
f=Fn11538(m,e,9223099,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!= -1{goto b
}
c:m.G0=a+16
return
a:return
b:h= *(*int32)(unsafe.Add(b,uint32(a)+12))
i=Fn13252(m,28088176,h)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if i!=0{goto d
}
c=2
e: *(*int32)(unsafe.Add(b,uint32(l1)+8))=c
goto c
d:c=3
goto e
}
func Fn11795(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(b)+164)
m.T0[f].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return
}
*_i32(a,uint32(l0)+16)=b-48
h= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=h|2097152
i=m.G0
m.G0=i+32
return
}
}
func Fn11811(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+60)
e= *_i32(a,uint32(l0)+208)
f= *_i32(a,uint32(l0)+204)
g= *_i32(a,uint32(l0)+52)
h= *_i32(a,uint32(l0)+12)
Fn11794(m,b,l0+48,d,e,f,int32(uint32(g&8388608)>>23),h&805306368)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j= *_i32(a,uint32(b))
m.G0=b+16
return j
}
func Fn11935(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var d,a,c,e,f,g,h,i int32
d=m.G0
a=d-32
m.G0=a
if l2!=0{goto b
}
c=2
c: *(*int32)(unsafe.Add(b,uint32(a)+8))=c
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3&255|l4<<8
e= *(*int32)(unsafe.Add(b,_consts[57]))
f=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l3&1)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=f
h=Fn11933(m,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
m.G0=a+32
return h
b:c=3
goto c
a:return 0
}
func Fn11943(m*base.Module,l0 int32)int32{a:=m.M
var r,i,A,s,j,t,f,g,u,B,C,v,k,w,l,h int32
var D,b,E,x,F,y,n,d,G,H,I,J,K,L,N,O int32
var e,P,Q,R,S,T,c,o,p int32
var z,U,V,q,W int64
_=U
r= *(*int32)(unsafe.Add(a,_consts[75]))
z= *_i64(a,uint32(l0)+8)
if z==0{goto i
}
q=z
j:i= *_i32(a,uint32(r)+16)
A= *_i32(a,uint32(r)+12)
s= *_i32(a,uint32(i+(A|base.I32_wrap_i64(q))<<2))
if s== -1{goto k
}
j=s+i
t= *_i32(a,uint32(j)+24)
if t==l0{l=j
goto c
}
f=j
g=t
l:W= *_i64(a,uint32(f)+16)
if W!=q{goto b
}
if g==0{goto b
}
u= *_i32(a,uint32(g)+16)
B= *_i32(a,uint32(l0)+16)
if u!=B{goto b
}
C=Fn37983(m,g+20,l0+20,u)
a=m.M
if C==0{l=f
goto c
}
b:v= *_i32(a,uint32(f)+12)
if v== -1{goto m
}
k=v+i
w= *_i32(a,uint32(k)+24)
if w!=l0{f=k
g=w
goto l
}
l=k
c:h=l
d:if h!=0{goto n
}
b=l0+20
E= *_i32(a,uint32(l0)+16)
x=Fn11942(m,b,E)
a=m.M
F=m.ExcPending
if F!=0{goto o
}
if x!=0{p=x
goto e
}
y= *_i32(a,uint32(l0)+16)
if y&-2!=4{p=0
goto e
}
n=int32(*_u8(a,uint32(b)))
if y==4{goto p
}
e=0
if n|32!=102{c=e
goto a
}
P=int32(*_u8(a,uint32(b)+1))
if P|32!=97{c=e
goto a
}
Q=int32(*_u8(a,uint32(b)+2))
if Q|32!=108{c=e
goto a
}
R=int32(*_u8(a,uint32(b)+3))
if R|32!=115{c=e
goto a
}
S=int32(*_u8(a,uint32(b)+4))
if S|32!=101{c=e
goto a
}
T= *(*int32)(unsafe.Add(a,_consts[76]))
c=T
a:o=c
f:p=o
e:return p
i:U=Fn13772(m,l0)
a=m.M
V= *_i64(a,uint32(l0)+8)
q=V
goto j
k:h=0
goto d
m:h=0
goto d
n:D= *_i32(a,uint32(h))
return D
o:return 0
p:d=0
switch n-78{case 0,32:goto q
default:c=d
goto a
case 6,38:}
g:K=int32(*_u8(a,uint32(b)+1))
if K|32!=114{c=d
goto a
}
L=int32(*_u8(a,uint32(b)+2))
if L|32!=117{c=d
goto a
}
N=int32(*_u8(a,uint32(b)+3))
if N|32!=101{c=d
goto a
}
O= *(*int32)(unsafe.Add(a,_consts[77]))
o=O
goto f
q:G=int32(*_u8(a,uint32(b)+1))
if G|32!=117{goto h
}
H=int32(*_u8(a,uint32(b)+2))
if H|32!=108{goto h
}
I=int32(*_u8(a,uint32(b)+3))
if I|32==108{J= *(*int32)(unsafe.Add(a,_consts[78]))
o=J
goto f
}
h:if n!=84{c=d
goto a
}
goto g
goto g
}
func Fn11973(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,f,b,g,h int32
var i int64
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c)+320)
if d!=0{goto b
}
b=l0+l1<<4
Fn13804(m,b+32)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
i= *_i64(a,uint32(l3))
h= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+40)=h
*_i64(a,uint32(b)+32)=i
return
b:Fn11630(m,c,l0,l2,l3)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn13803(m,l3)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn12054(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f,g,h,i,j int32
_=g
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+20))
e= *(*int32)(unsafe.Add(b,uint32(d)+4))
f= *(*int32)(unsafe.Add(b,uint32(l0)+8))
g=Fn11837(m,f,a+12,a+8,0)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=e
i= *(*int32)(unsafe.Add(b,uint32(a)+8))
*(*int32)(unsafe.Add(b,uint32(a)+4))=i
Fn13876(m,0,8610719,a)
b=m.M
j=m.ExcPending
if j==0{m.G0=a+16
return
}
a:return
}
func Fn12132(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,f,g,d,h,i,j,k int32
_=i
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l1)+8)
c=l0+b
f=int32(*_u8(a,uint32(c)+8))
if f==0{goto a
}
d=c
b:h= *_i32(a,uint32(l1)+12)
i=Fn13664(m,l0+h,e,d)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
k= *_i32(a,uint32(l0))
return k+28
a:Fn12090(m,b,l0)
a=m.M
g=m.ExcPending
if g==0{d=28089048
goto b
}
c:return 0
}
func Fn12177(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,f,g,d,h,i,j,k int32
_=i
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l1)+8)
c=l0+b
f=int32(*_u8(a,uint32(c)+8))
if f==0{goto a
}
d=c
b:h= *_i32(a,uint32(l1)+12)
i=Fn13662(m,l0+h,e,d)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
k= *_i32(a,uint32(l0))
return k+28
a:Fn12090(m,b,l0)
a=m.M
g=m.ExcPending
if g==0{d=28089048
goto b
}
c:return 0
}
func Fn12395(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l1)+32)
b=l0+e
f=int32(*_u8(a,uint32(b)+8))
if f==0{*_i32(a,uint32(b)+8)=1
}else{}
Fn12379(m,l0+d,c,b,l1,l0)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h= *_i32(a,uint32(l0))
return h+56
}
func Fn12405(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,h,i int32
var c,d,e int64
f= *_i32(a,uint32(l1)+4)
b=l0+f
g=int32(*_u8(a,uint32(b)+8))
if g==4{c= *_i64(a,uint32(b))
d=c+1
if d<c{*_i32(a,uint32(b)+8)=5
e=4890909195324358656
}else{e=d
}
*_i64(a,uint32(b))=e
return l1+28
}
h=Fn12406(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
return h
}
func Fn12411(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,h,i int32
var c,d,e int64
f= *_i32(a,uint32(l1)+4)
b=l0+f
g=int32(*_u8(a,uint32(b)+8))
if g==4{c= *_i64(a,uint32(b))
d=c-1
if c<=d{*_i32(a,uint32(b)+8)=5
e= -4332462841530417152
}else{e=d
}
*_i64(a,uint32(b))=e
return l1+28
}
h=Fn12412(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
return h
}
func Fn12650(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,b,g,c,h,d,i,j,k int32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+e)+8)=1
f= *_i32(a,uint32(l1)+8)
b=l0+f
g=int32(*_u8(a,uint32(b)+9))
if g==0{goto a
}
c= *_i32(a,uint32(b))
h= *_i32(a,uint32(c))
d=h-1
*_i32(a,uint32(c))=d
if d!=0{goto a
}
i= *_i32(a,uint32(b))
Fn13802(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
a:k= *_i32(a,uint32(l0))
return k+28
b:return 0
}
func Fn12743(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var j,c,d,k,e,f,l,g,h,n,o,p,i,a,q,r int32
j=m.G0
c=j-16
m.G0=c
*(*int32)(unsafe.Add(b,uint32(l0)))=l1
d= *(*int32)(unsafe.Add(b,uint32(l1)+4))
k= *(*int32)(unsafe.Add(b,uint32(l1)+12))
*(*int32)(unsafe.Add(b,uint32(l0+k)+8))=0
e=int32(*(*uint8)(unsafe.Add(b,uint32(d)+8)))
if e==10{goto b
}
g=d
h=e
c:switch h&255-2{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
case 6:goto j
case 7:goto k
case 8,9,13,15:goto l
case 10:goto m
case 11:goto n
case 12:goto o
case 14:goto p
case 16:goto q
case 17:goto r
default:i=8793884
}
s:a=i
a: *(*int32)(unsafe.Add(b,uint32(c)))=a
Fn13878(m,8753888,c)
b=m.M
q=m.ExcPending
if q!=0{goto t
}
r= *(*int32)(unsafe.Add(b,uint32(l0)))
m.G0=c+16
return r
q:i=8787396
goto s
e:a=8879606
goto a
d:a=8905609
goto a
l:base.Wasm_trap_unreachable()
for{}
r:a=8524527
goto a
p:a=9023364
goto a
o:a=9017202
goto a
i:a=8423666
goto a
n:a=8952703
goto a
m:a=8952984
goto a
k:a=8987399
goto a
h:a=8850815
goto a
g:a=8524692
goto a
f:a=8482294
goto a
j:n= *(*int32)(unsafe.Add(b,uint32(g)))
o= *(*int32)(unsafe.Add(b,uint32(n)+16))
p= *(*int32)(unsafe.Add(b,uint32(o)+4))
a=p+20
goto a
b:f= *(*int32)(unsafe.Add(b,uint32(d)))
l=int32(*(*uint8)(unsafe.Add(b,uint32(f)+16)))
g=f+8
h=l
goto c
t:return 0
}
func Fn12956(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,f,g,d,h,i,j,k int32
_=i
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l1)+8)
c=l0+b
f=int32(*_u8(a,uint32(c)+8))
if f==0{goto a
}
d=c
b:h= *_i32(a,uint32(l1)+12)
i=Fn13684(m,l0+h,e,d)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
k= *_i32(a,uint32(l0))
return k+28
a:Fn12090(m,b,l0)
a=m.M
g=m.ExcPending
if g==0{d=28089048
goto b
}
c:return 0
}
func Fn13006(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var i,c,j,k,l,n,o,d,e,p,f,g,q,r,s,h int32
var a,t int32
i=m.G0
c=i-16
m.G0=c
j=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+8)))
if j==0{goto c
}
d:l=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+8)))
if l==0{goto e
}
f:o= *(*int32)(unsafe.Add(b,_consts[46]))
if o==0{goto g
}
h:m.G0=c+16
return
c:Fn12084(m,l2)
b=m.M
k=m.ExcPending
if k==0{goto d
}
b:return
e:Fn12086(m,l2)
b=m.M
n=m.ExcPending
if n!=0{goto b
}
goto f
g:d=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+8)))
if d==10{goto i
}
f=l0
g=d
j:switch g&255-2{case 0:goto k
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
default:h=8793884
}
z:a=h
a: *(*int32)(unsafe.Add(b,uint32(c)))=a
Fn13878(m,8751861,c)
b=m.M
t=m.ExcPending
if t!=0{goto b
}
goto h
x:h=8787396
goto z
l:a=8879606
goto a
k:a=8905609
goto a
s:base.Wasm_trap_unreachable()
for{}
y:a=8524527
goto a
w:a=9023364
goto a
v:a=9017202
goto a
p:a=8423666
goto a
u:a=8952703
goto a
t:a=8952984
goto a
r:a=8987399
goto a
o:a=8850815
goto a
n:a=8524692
goto a
m:a=8482294
goto a
q:q= *(*int32)(unsafe.Add(b,uint32(f)))
r= *(*int32)(unsafe.Add(b,uint32(q)+16))
s= *(*int32)(unsafe.Add(b,uint32(r)+4))
a=s+20
goto a
i:e= *(*int32)(unsafe.Add(b,uint32(l0)))
p=int32(*(*uint8)(unsafe.Add(b,uint32(e)+16)))
f=e+8
g=p
goto j
}
func Fn13249(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
_=j
b= *_i32(a,uint32(l0)+48)
c=int32(*_u8(a,uint32(b)+64))
if c!=0{goto a
}
d= *_i32(a,uint32(b)+48)
if d==0{goto a
}
e= *_i32(a,uint32(b)+136)
if e!=0{goto a
}
Fn13228(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g=int32(*_u8(a,uint32(b)+204))
h=g|4
*_u8(a,uint32(b)+204)=uint8(h)
a:i=int32(*_u8(a,uint32(b)+204))
if i&4==0{goto d
}
c:return
b:return
d:j=Fn11970(m,0,8708624,0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
goto c
goto c
}
func Fn13256(m*base.Module)int32{b:=m.M
var a,c int32
a=Fn11440(m)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
*(*int32)(unsafe.Add(b,uint32(a)+48))=501
*(*int64)(unsafe.Add(b,uint32(a)+40))=int64(-9223372036854775807-1)
*(*int64)(unsafe.Add(b,uint32(a)+20))=0
*(*int32)(unsafe.Add(b,uint32(a)+16))=23707240
*(*int64)(unsafe.Add(b,uint32(a)+8))= -8589934584
*(*int64)(unsafe.Add(b,uint32(a)))=30064771073
*(*int64)(unsafe.Add(b,uint32(a)+28))=1
return a
}
func Fn13272(m*base.Module,l0 int32)int32{a:=m.M
var u,d,v,e,w,x,y,I,J,K,p,q,z,b,k,L int32
var N,O,f,P,Q,R,l,A,g,S,T,h,B,i,C,D int32
var E,U,V,W,r,s,F,c,n,X,Y,Z,j,aa,ab,ac int32
var o,G,t,ad,H int32
u= *_i32(a,uint32(l0)+8)
if u&32!=0{goto i
}
T=28089216
if T==l0{goto j
}
ad= *_i32(a,uint32(l0)+24)
H=ad
k:return H
i:d= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(l0)+20)
if v==0{g=d
goto a
}
e= *_i32(a,uint32(l0)+16)
w=v<<5
x=32
y=w-x
if y&x!=0{goto l
}
I=int32(*_u8(a,uint32(e)+8))
if I!=12{p=d
goto b
}
J= *_i32(a,uint32(e))
K=int32(*_u8(a,uint32(J)+8))
if K!=0{p=d
goto b
}
p=d-1
b:q=p
z=e+32
m:if y==0{g=q
goto a
}
b=z
k=q
n:L=int32(*_u8(a,uint32(b+8)))
if L!=12{f=k
goto c
}
N= *_i32(a,uint32(b))
O=int32(*_u8(a,uint32(N)+8))
if O!=0{f=k
goto c
}
f=k-1
c:P=int32(*_u8(a,uint32(b+40)))
if P!=12{l=f
goto d
}
Q= *_i32(a,uint32(b+32))
R=int32(*_u8(a,uint32(Q)+8))
if R!=0{l=f
goto d
}
l=f-1
d:A=b- -64
if A!=e+w{b=A
k=l
goto n
}
g=l
a:S= *_i32(a,uint32(l0)+24)
if g!=S{H=g
goto k
}
*_i32(a,uint32(l0)+8)=u& -33
return g
l:q=d
z=e
goto m
j:h= *(*int32)(unsafe.Add(a,_consts[79]))
B= *(*int32)(unsafe.Add(a,_consts[80]))
if B==0{t=h
goto e
}
i= *(*int32)(unsafe.Add(a,_consts[81]))
C=B<<5
D=32
E=C-D
if E&D!=0{goto o
}
U=int32(*_u8(a,uint32(i)+8))
if U!=12{r=h
goto f
}
V= *_i32(a,uint32(i))
W=int32(*_u8(a,uint32(V)+8))
if W!=0{r=h
goto f
}
r=h-1
f:s=r
F=i+32
p:if E==0{t=s
goto e
}
c=F
n=s
q:X=int32(*_u8(a,uint32(c+8)))
if X!=12{j=n
goto g
}
Y= *_i32(a,uint32(c))
Z=int32(*_u8(a,uint32(Y)+8))
if Z!=0{j=n
goto g
}
j=n-1
g:aa=int32(*_u8(a,uint32(c+40)))
if aa!=12{o=j
goto h
}
ab= *_i32(a,uint32(c+32))
ac=int32(*_u8(a,uint32(ab)+8))
if ac!=0{o=j
goto h
}
o=j-1
h:G=c- -64
if G!=i+C{c=G
n=o
goto q
}
t=o
e:return t
o:s=h
F=i
goto p
}
func Fn13328(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var c,g,d,e,b,h,f int32
var i int64
c= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(c+(g|base.I32_wrap_i64(l1))<<2))
if d!= -1{goto b
}
a:return 0
b:e=d
c:b=e+c
i= *_i64(a,uint32(b)+16)
if i!=l1{goto d
}
h= *_i32(a,uint32(b)+24)
if h==0{return b
}
d:f= *_i32(a,uint32(b)+12)
if f!= -1{e=f
goto c
}
goto a
goto a
}
func Fn13339(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int64
b= *_i64(a,uint32(l0))
c= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=c
d= *_i64(a,uint32(l0)+8)
e= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=e
f= *_i64(a,uint32(l0)+16)
g= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=g
*_i64(a,uint32(l1)+16)=f
*_i64(a,uint32(l1)+8)=d
*_i64(a,uint32(l1))=b
return
}
func Fn13399(m*base.Module){a:=m.M
var e,b,c,f,d,g int32
Fn13757(m,28093456)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
b= *(*int32)(unsafe.Add(a,_consts[82]))
if b==0{goto a
}
c= *_i32(a,uint32(b)+4)
if c&64!=0{goto a
}
f= *_i32(a,uint32(b))
d=f-1
*_i32(a,uint32(b))=d
if d!=0{goto a
}
if c&128!=0{goto c
}
Fn11415(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:return
b:return
c:Fn38023(m,b)
a=m.M
return
}
func Fn13463(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,c,i,j,b,d,k int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+64)
c= *_i32(a,uint32(h)+28)
if c!=0{goto b
}
b=0
*_i32(a,uint32(l2))=b
*_i32(a,uint32(l1))=b
d=b
c:k=m.G0
m.G0=k+32
return d
a:base.Wasm_trap_unreachable()
for{}
b:i=m.T0[c].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
j=m.ExcPending
if j==0{d=i
goto c
}
return 0
}
func Fn13497(m*base.Module,l0 int32)int32{a:=m.M
var c,b,h,e,f,i,j,g,k,l,d int32
c=l0
c:b=Fn13494(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto d
}
j= *_i32(a,uint32(b)+12)
if 1073741823<uint32(j){c=b
goto c
}
g= *_i32(a,uint32(b)+24)
if g!=0{d=g
goto b
}
k=Fn13538(m,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=k
b:return d
a:return 0
d:e= *_i32(a,uint32(c)+24)
if e!=0{d=e
goto b
}
f=Fn13254(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(c)+24)=f
return f
}
func Fn13630(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=c
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=e
f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=g
*_i32(a,uint32(l1))=b
*_i32(a,uint32(l1)+4)=d
*_i32(a,uint32(l1)+8)=f
return
}
func Fn13699(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,f,a,b,e,g int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+312))
if d==0{goto a
}
f= *(*int32)(unsafe.Add(c,uint32(l0)+328))
a=f
b=d-1
b:e= *(*int32)(unsafe.Add(c,uint32(a)))
g=base.B2i32(e==l1)
if e==l1{goto c
}
if b!=0{a=a+4
b=b-1
goto b
}
c:return g
a:return 0
}
func Fn13708(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,d,h,i,e,f,j int32
b=Fn11462(m,l1+1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
if l1!=0{c=l0
d=b
for{h=int32(*_u8(a,uint32(c)))
i=int32(*_u8(a,uint32(h)+uint32(_consts[83])))
*_u8(a,uint32(d))=uint8(i)
e=1
f=c+e
if uint32(f)<uint32(l0+l1){c=f
d=d+e
continue
}
break
break
}
}else{}
j=0
*_u8(a,uint32(l1+b))=uint8(j)
return b
}
func Fn13714(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{r:=m.M
var b,c,d,e,f,i,j,k,g,l,a,h,n,o,p,q int32
if l0==l2{goto b
}
if uint32(l1)<uint32(l3){goto c
}
b=l3
d:if uint32(l4)<uint32(b){goto e
}
c=b
f:d=0
if c==d{a=d
goto a
}
e=l0
f=l2
i=c
g:j=int32(*(*uint8)(unsafe.Add(r,uint32(e))))
k=int32(*(*uint8)(unsafe.Add(r,uint32(f))))
if j==k{goto h
}
a=j-k
a:if a!=0{goto i
}
if uint32(l4)<uint32(l3){goto j
}
h=l3
k:if uint32(l1)<uint32(h){goto l
}
n=1
m:if uint32(l4)<uint32(l1){goto n
}
o=l1
o:if o!=h{goto p
}
p=0
q:q=p
r:return q
b:return 0
c:b=l1
goto d
e:c=l4
goto f
h:g=1
l=i-g
if l!=0{e=e+g
f=f+g
i=l
goto g
}
a=d
goto a
i:q=a
goto r
j:h=l4
goto k
l:n= -1
goto m
n:o=l4
goto o
p:p=n
goto q
}
func Fn13732(m*base.Module,l0 int32){a:=m.M
var o,p,q,i,r,j,s,t,u,b,v,c,d,k,w,x int32
var y,e,z,l,f,g,A,n,h int32
Fn13803(m,l0+48)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn13803(m,l0+88)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(l0)+129))
if q==0{goto b
}
i= *_i32(a,uint32(l0)+120)
r= *_i32(a,uint32(i))
j=r-1
*_i32(a,uint32(i))=j
if j!=0{goto b
}
s= *_i32(a,uint32(l0)+120)
Fn13802(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b:Fn13803(m,l0+136)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b= *_i32(a,uint32(l0)+112)
v= *(*int32)(unsafe.Add(a,_consts[51]))
c=v+b*12
d= *_i32(a,uint32(c))
if 4294967293<uint32(d-1){goto c
}
k=int32(*_u8(a,uint32(d)+10))
if k==255{goto c
}
w=k-1
*_u8(a,uint32(d)+10)=uint8(w)
c: *_i32(a,uint32(c))=0
x= *_i32(a,uint32(c)+8)
if b!=x{goto e
}
f:y= *(*int32)(unsafe.Add(a,_consts[84]))
if y-1==b{goto g
}
h:return
a:return
e:Fn13277(m,b)
a=m.M
goto f
g:e=0
if b==e{h=e
goto d
}
z= *(*int32)(unsafe.Add(a,_consts[51]))
l=12
f=b
g=z+b*l-l
i:A= *_i32(a,uint32(g))
if A!=0{goto j
}
n=f-1
if n!=0{f=n
g=g-12
goto i
}
h=e
d: *(*int32)(unsafe.Add(a,_consts[84]))=h
goto h
j:h=f
goto d
}
func Fn13774(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,e,g,h,d,i,j,f int32
if l2!=0{b=l0
c=l1
e=l2
for{g=int32(*_u8(a,uint32(c)))
h=int32(*_u8(a,uint32(int32(uint32(g)>>4))+uint32(_consts[85])))
*_u8(a,uint32(b))=uint8(h)
d=1
i=int32(*_u8(a,uint32(c)))
j=int32(*_u8(a,uint32(i&15)+uint32(_consts[85])))
*_u8(a,uint32(b+d))=uint8(j)
f=e-d
if f!=0{b=b+2
c=c+d
e=f
continue
}
break
break
}
}else{}
return
}
func Fn13827(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g,h,i,j int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+8
*(*int32)(unsafe.Add(b,uint32(a)))=a+12
e=Fn11538(m,d,8391203,a)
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
i= *(*int32)(unsafe.Add(b,uint32(a)+8))
Fn13828(m,g,h,i)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn13869(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,e,f,c,g,d,h int32
b=Fn13851(m,0,l3,l4)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn13865(m,l0,l1,l2,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c= *_i32(a,uint32(b)+4)
if c&64!=0{goto b
}
g= *_i32(a,uint32(b))
d=g-1
*_i32(a,uint32(b))=d
if d!=0{goto b
}
if c&128!=0{goto c
}
Fn11415(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b:return
a:return
c:Fn38023(m,b)
a=m.M
return
}
func Fn13888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,e,f,g int32
var b,d int64
c=l2+l3
e= *_i32(a,uint32(l0))
b=Fn13420(m,l1,e)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if 4294967293<uint32(l5-3){goto a
}
d= *_i64(a,uint32(c))
if d==b{goto a
}
if 0<=d|b{goto a
}
Fn13870(m,2,8815141,0)
a=m.M
g=m.ExcPending
if g==0{return-1
}
b:return 0
a: *_i64(a,uint32(c))=b
return 0
}
func Fn13890(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
_,_=g,i
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *(*int32)(unsafe.Add(a,_consts[86]))
f=int32(*(*uint8)(unsafe.Add(a,_consts[87])))
if f!=0{goto b
}
i=m.T0[b].(func(*base.Module,int32,int32)int32)(m,8867569,3)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
d:k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g=m.T0[b].(func(*base.Module,int32,int32)int32)(m,8768012,2)
a=m.M
h=m.ExcPending
if h==0{goto d
}
c:return
}
func Fn13959(m*base.Module,l0 int32){a:=m.M
var d,b,e,f,c,g int32
d= *_i32(a,uint32(l0)+uint32(_consts[88]))
if d!=0{b=d
for{e= *_i32(a,uint32(b)+4)
Fn38023(m,b)
a=m.M
if e!=0{b=e
continue
}
break
break
}
}else{}
f= *_i32(a,uint32(l0)+uint32(_consts[89]))
if f!=0{c=f
for{g= *_i32(a,uint32(c)+8)
Fn38023(m,c)
a=m.M
if g!=0{c=g
continue
}
break
break
}
}else{}
Fn38023(m,l0)
a=m.M
return
}
func Fn13966(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,o,p,q,c,d,e,i,j,k,f,l,g,r,n int32
h= *_i32(a,uint32(l0+l3&127<<2)+uint32(_consts[90]))
if h!=0{goto c
}
d:return 0
c:b=h
e:o= *_i32(a,uint32(b))
if o!=l3{goto a
}
p= *_i32(a,uint32(b)+4)
if p!=l2{goto a
}
q= *_i32(a,uint32(b)+8)
c=0
if l2==c{g=c
goto b
}
d=q
e=l1
i=l2
f:j=int32(*_u8(a,uint32(d)))
k=int32(*_u8(a,uint32(e)))
if j==k{goto g
}
g=j-k
b:if g==0{r= *_i32(a,uint32(b)+16)
return r
}
a:n= *_i32(a,uint32(b)+20)
if n!=0{b=n
goto e
}
goto d
g:f=1
l=i-f
if l!=0{d=d+f
e=e+f
i=l
goto f
}
g=c
goto b
}
func Fn13981(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
_,_=d,f
b=15
c=0
d=Fn14121(m,b,28117620,c)
a=m.M
e= *(*int32)(unsafe.Add(a,_consts[91]))
f=Fn14081(m,c-e,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
h=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if h!=0{goto a
}
i=int32(*(*uint8)(unsafe.Add(a,_consts[93])))
if i&1==0{goto a
}
*(*int32)(unsafe.Add(a,_consts[94]))=1
return
b:return
a:Fn37753(m,0)
a=m.M
base.Wasm_trap_unreachable()
for{}
}
func Fn13986(m*base.Module)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if b!=1{goto a
}
c=Fn13957(m)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
if c!=0{goto c
}
i= *(*int32)(unsafe.Add(a,_consts[96]))
j=Fn37926(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j!= -1{goto a
}
d:Fn10920(m)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
a:return 0
b:return 0
c:e=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if e==0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[97]))
g=Fn13965(m,f,0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g==0{goto d
}
goto a
goto a
}
func Fn14074(m*base.Module,l0 int32){a:=m.M
var c,f,b,d,g,h,e,i,j int32
c=0
f= *_i32(a,uint32(l0))
if c<f{b=12
d=c
for{g= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(g+b))
Fn38023(m,h)
a=m.M
e=d+1
i= *_i32(a,uint32(l0))
if e<i{b=b+24
d=e
continue
}
break
break
}
}else{}
j= *_i32(a,uint32(l0)+8)
Fn38023(m,j)
a=m.M
*_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
return
}
func Fn14108(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,r,f,g,s,h,i,j,t,c,k,l,n,u,d,e int32
var v,o,p,q int32
_=s
b=0
r=m.G0
f=r-16
m.G0=f
g= *(*int32)(unsafe.Add(a,_consts[98]))
s=base.B2i32(l0<b)
if l0<b{goto c
}
if g<=l0{goto c
}
h= *(*int32)(unsafe.Add(a,_consts[99]))
if h==0{goto e
}
i=h+l0*20
j= *_i32(a,uint32(i))
if 0<=j{c=j
goto b
}
t=int32(*_u8(a,uint32(i)+8))
if t!=1{c=l0
goto b
}
*(*int32)(unsafe.Add(a,_consts[100]))=8
e=0
f:if e==0{goto g
}
v=Fn37997(m,e)
a=m.M
o=m.Gophper.Path_chmod(m,e,v,l1)
a=m.M
if o!=0{p=o
goto d
}
q=0
h:m.G0=f+16
return q
d: *(*int32)(unsafe.Add(a,_consts[100]))=p
q= -1
goto h
a:e=d
goto f
b:if g<=c{d=b
goto a
}
k= *(*int32)(unsafe.Add(a,_consts[99]))
if k==0{d=b
goto a
}
l=k+c*20
n= *_i32(a,uint32(l)+12)
if n==0{d=b
goto a
}
u= *_i32(a,uint32(l)+16)
*_i32(a,uint32(f+12))=u
d=n
goto a
c:if l0<b{d=b
goto a
}
c=l0
goto b
e:c=l0
goto b
g:p=8
goto d
}
func Fn14162(m*base.Module,l0 int32)int64{a:=m.M
var d,b,e int32
var f,h,g,i,c int64
d= *_i32(a,uint32(l0))
if d<=0{return 0
}
b= *_i32(a,uint32(l0)+12)
f=int64(*_u32(a,uint32(b)))
e=d-1
if e==0{c=f
}else{h=int64(*_u32(a,uint32(b)+4))
g=h<<28|f
if e==1{c=g
}else{i=int64(*_u32(a,uint32(b)+8))
c=i<<56|g
}
}
return c
}
func Fn14177(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d int64
var e,f,g,h,b,i,j int32
c=int64(*_i32(a,uint32(l2)))
d=int64(*_i32(a,uint32(l1)))
if 76695843<=c+d{goto b
}
if l1==l2{goto c
}
g=Fn31618(m,l1,l2,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
b=g
d:if b!=0{goto e
}
return
b:Fn14151(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:e=Fn31622(m,l1,l0)
a=m.M
f=m.ExcPending
if f==0{b=e
goto d
}
a:return
e:if b!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14289(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
c=28158944
a:b= *_i32(a,uint32(c))
if b==0{goto b
}
d= *_i32(a,uint32(b)+20)
if d!=l0{c=b
goto a
}
e= *_i32(a,uint32(b))
*_i32(a,uint32(c))=e
Fn38023(m,d)
a=m.M
Fn38023(m,b)
a=m.M
return 0
b: *(*int32)(unsafe.Add(a,_consts[100]))=28
return-1
}
func Fn14322(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,c,h,i,d,j int32
Fn14323(m,l0,l1,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=int32(*_u8(a,uint32(l0)+8))
g= *(*int32)(unsafe.Add(a,_consts[46]))
b=0
c=f|base.B2i32(g!=b)
if c&1==b{goto b
}
Fn13803(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
i= *(*int32)(unsafe.Add(a,_consts[46]))
if i!=0{goto b
}
d=0
Fn13876(m,d,8721088,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return(c^ -1)&1
a:return 0
}
func Fn14326(m*base.Module,l0 int32){a:=m.M
var b,g,o,p,h,q,i,r,j,k,c,s,l,f,d,t int32
var u,v,w,x,y,z int32
var e,A,B,n,C int64
_,_=u,x
b= *(*int32)(unsafe.Add(a,_consts[101]))
if b==0{goto c
}
e=int64(*_u32(a,uint32(l0)+8))
g=0
o=int32(*_u8(a,uint32(b)+8))
if o&4!=0{goto f
}
i= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(b)+12)
j= *_i32(a,uint32(i+(r|base.I32_wrap_i64(e))<<2))
if j== -1{f=g
goto a
}
k=j
g:c=k+i
B= *_i64(a,uint32(c)+16)
if B!=e{goto d
}
s= *_i32(a,uint32(c)+24)
if s!=0{goto d
}
d=c
e:if d==0{goto c
}
n= *_i64(a,uint32(d))
t= *(*int32)(unsafe.Add(a,_consts[101]))
C=int64(*_u32(a,uint32(l0)+8))
u=Fn13312(m,t,C)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w= *(*int32)(unsafe.Add(a,_consts[102]))
x=Fn13312(m,w,n)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
m.Gophper.Obj_release(m,n)
a=m.M
c:Fn13600(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
return
a:d=f
goto e
f:A=int64(*_u32(a,uint32(b)+20))
if uint64(e)<uint64(A){goto h
}
i:d=0
goto e
h:p= *_i32(a,uint32(b)+16)
h=p+base.I32_wrap_i64(e)<<4
q=int32(*_u8(a,uint32(h)+8))
if q!=0{f=h
goto a
}
goto i
j:f=g
goto a
d:l= *_i32(a,uint32(c)+12)
if l!= -1{k=l
goto g
}
goto j
b:return
}
func Fn14376(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,d,e,a,g,f int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+60))
d= *(*int32)(unsafe.Add(b,uint32(l0)+56))
if c==d{f=0
}else{e=d-c
if uint32(l2)<uint32(e){a=l2
}else{a=e
}
if a!=0{base.MemoryCopy(m,l1,c,a)
}else{}
g= *(*int32)(unsafe.Add(b,uint32(l0)+60))
*(*int32)(unsafe.Add(b,uint32(l0)+60))=g+a
f=a
}
*(*int32)(unsafe.Add(b,uint32(l3)))=f
return 1
}
func Fn14442(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,d,e,b,f int32
g=Fn37997(m,l0)
a=m.M
c=g+l0
d=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(c))=uint8(d)
if d==0{return
}
e=1
b=0
for{f=int32(*_u8(a,uint32(b+(l1+e))))
*_u8(a,uint32(b+(c+e)))=uint8(f)
if f!=0{b=b+1
continue
}
break
break
}
return
}
func Fn14453(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,e,a,f,g,h,i,d,j int32
c=0
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
f=int32(*(*int8)(unsafe.Add(b,uint32(l0))))
g=Fn14451(m,a+12,f,l0+1,c,a+8)
b=m.M
h=m.ExcPending
if h!=0{return 0
}
i= *(*int32)(unsafe.Add(b,uint32(a)+12))
if g!=0{d=65533
}else{d=i
}
*(*int32)(unsafe.Add(b,uint32(l1)))=d
j= *(*int32)(unsafe.Add(b,uint32(a)+8))
m.G0=a+16
return j-1
}
func Fn14454(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,e,a,f,g,h,i,j,d int32
c=0
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
f=Fn14452(m,l1,l0,c,a+12)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
if f==0{h= *(*int32)(unsafe.Add(b,uint32(a)+12))
d=h
}else{i=189
*(*uint8)(unsafe.Add(b,uint32(l0)+2))=uint8(i)
j=49135
*(*uint16)(unsafe.Add(b,uint32(l0)))=uint16(j)
d=3
}
m.G0=a+16
return l0+d
}
func Fn14465(m*base.Module,l0 int32){a:=m.M
var d,e,f,b,g,h,i,j,c,k,l,n,o int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+8)
m.T0[i].(func(*base.Module,int32,int32))(m,b,g)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(c))
l= *_i32(a,uint32(k)+8)
m.T0[l].(func(*base.Module,int32,int32))(m,c,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn14480(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,f,g,d,e int32
c=8860603
a=23818008
b:f= *(*int32)(unsafe.Add(b,uint32(a)))
if l0==f{goto c
}
a:d= *(*int32)(unsafe.Add(b,uint32(a+4)))
if d!=0{c=d
a=a+12
goto b
}
e=0
d:return e
c:g= *(*int32)(unsafe.Add(b,uint32(a-4)))
if g&l1!=0{e=c
goto d
}
goto a
goto a
}
func Fn14533(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c,e int32
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=d
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l1)+8)=l0
b= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=b
c= *_i32(a,uint32(l1)+4)
if c!=0{*_i32(a,uint32(c)+8)=l1
}else{}
e= *_i32(a,uint32(b)+12)
if l0==e{*_i32(a,uint32(b)+12)=l1
}else{}
return
}
func Fn14630(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,g,h,i,j,k,l,n,d,o,p,e,c,f int32
b=Fn14741(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+16)=34
h= *_i32(a,uint32(l0)+uint32(_consts[103]))
i=Fn14437(m,h,l2)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+20)=i
if l3!=0{goto b
}
d=0
c: *_i32(a,uint32(b)+24)=d
o=Fn14628(m,l0,l0+1644,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+4)=o
e= *_i32(a,uint32(l1)+20)
if e==0{goto d
}
c=e
e:f= *_i32(a,uint32(c))
if f!=0{c=f
goto e
}
*_i32(a,uint32(c))=b
f:return b
a:return 0
b:k= *_i32(a,uint32(l0)+uint32(_consts[103]))
l=Fn14437(m,k,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=l
goto c
d: *_i32(a,uint32(l1+20))=b
goto f
}
func Fn14679(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,c,d,i,e,j,k,l int32
f=m.G0
g=m.G4
if f-g<65536{goto c
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l1)+12)
if b==0{goto a
}
c=b
d:d=Fn14679(m,l0,c)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if d==0{goto a
}
e= *_i32(a,uint32(d)+8)
if e!=0{c=e
goto d
}
a:j=Fn14681(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
l=m.G0
m.G0=l+32
return j
c:base.Wasm_trap_unreachable()
for{}
b:return 0
}
func Fn14718(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,b,h,i int32
var j int64
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f))
b=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,68)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
base.MemoryFill(m,b,int32(0),int32(68))
if l1!=0{j= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+48)=j
}else{}
*_i32(a,uint32(b)+44)=4
i=m.G0
m.G0=i+32
return b
}
}
func Fn14724(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
var j int64
c= *_i32(a,uint32(l0)+124)
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(d))
b=m.T0[e].(func(*base.Module,int32,int32)int32)(m,c,68)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
base.MemoryFill(m,b,int32(0),int32(68))
*_i32(a,uint32(b)+44)=4
j= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+48)=j
g= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(b)+36)=g
Fn14717(m,l0,10)
a=m.M
h=m.ExcPending
if h==0{i= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(b)+40)=i
return b
}
a:return 0
}
func Fn14781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,g,b,c,h,i,e,f,j,k int32
d=0
g=m.G0
b=g-16
m.G0=b
c= *_i32(a,uint32(l0)+68)
if c!=0{h= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(c))
e=i
f=h
}else{e=d
f=d
}
*_i32(a,uint32(b)+12)=l3
j=Fn14779(m,l0,0,l1,e,f,l2,l3)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
m.G0=b+16
return j
}
func Fn14790(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var f,g,a,h,b,c,d,e,i int32
f=32-base.I32_clz(l1)
g=33-base.I32_clz(l2)
if uint32(f)<uint32(g){a=f
}else{a=g
}
h=29-base.I32_clz(l1-1)
if l0!=0{b=l0
}else{b=11
}
if uint32(h)<uint32(b){c=h
}else{c=b
}
if uint32(c)<uint32(a){d=a
}else{d=c
}
if uint32(d)<=5{e=5
}else{e=d
}
if 12<=uint32(e){i=12
}else{i=e
}
return i
}
func Fn15073(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e=int32(*_u8(a,uint32(l0)+20))
if e&4==0{goto d
}
e:i= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
goto c
d:f= *_i32(a,uint32(l0)+4)
g= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h==0{goto e
}
f:return
}
func Fn15074(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,d,f,g,c int32
b=0
if l0==b{c=b
}else{if l1==0{c=b
}else{e= *_i32(a,uint32(l0)+20)
if e&3!=0{c=b
}else{d= *_i32(a,uint32(l0)+8)
if uint32(d)<uint32(l1){c=b
}else{*_i32(a,uint32(l0)+8)=d-l1
f= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=f+l1
g= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=g-l1
c=l1
}
}
}
}
return c
}
func Fn15079(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,h,d,e,f,i,b int32
c= -1
if l0==0{b=c
}else{g=int32(*_u8(a,uint32(l0)+20))
if g&7!=0{b=c
}else{h= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l0)+8)
if uint32(h-d)<uint32(l1){b=c
}else{e=l1+d
*_i32(a,uint32(l0)+8)=e
f=0
i= *_i32(a,uint32(l0))
*_u8(a,uint32(i+e))=uint8(f)
b=f
}
}
}
return b
}
func Fn15092(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0!=0{goto c
}
d:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(l0)+12)
if f==3{goto e
}
b=0
f:g= *_i32(a,uint32(l0+b))
h= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[h].(func(*base.Module,int32))(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[j].(func(*base.Module,int32))(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto d
e:b=16
goto f
a:return
}
func Fn15124(m*base.Module,l0 int32)int32{a:=m.M
var w,b,h,i,c,d,x,y,j,z,k,l,n,o,p,e int32
var f,A,B,q,C,r,s,t,u,v,D,E,F,g int32
_=D
w=m.G0
b=w-16
m.G0=b
h=24050604
i=9370927
if l0!=i{goto b
}
c:n=0
d:o=n
e:if o==0{g=h
goto a
}
p=9367206
if l0!=p{goto f
}
g:t=0
h:u=t
i:if u==0{g=h
goto a
}
v=0
D=Fn15122(m,l0,3,v,v,b+12)
a=m.M
E=m.ExcPending
if E!=0{goto j
}
F= *_i32(a,uint32(b)+12)
g=F
a:m.G0=b+16
return g
b:if l0==0{goto k
}
c=l0
d=i
l:x=int32(*_u8(a,uint32(c)))
y=int32(*_u8(a,uint32(x)+uint32(_consts[105])))
j=int32(*_u8(a,uint32(d)))
z=int32(*_u8(a,uint32(j)+uint32(_consts[105])))
k=y-z
if k!=0{n=k
goto d
}
l=1
if j!=0{c=c+l
d=d+l
goto l
}
goto c
k:o= -1
goto e
f:if l0==0{goto m
}
e=l0
f=p
n:A=int32(*_u8(a,uint32(e)))
B=int32(*_u8(a,uint32(A)+uint32(_consts[105])))
q=int32(*_u8(a,uint32(f)))
C=int32(*_u8(a,uint32(q)+uint32(_consts[105])))
r=B-C
if r!=0{t=r
goto h
}
s=1
if q!=0{e=e+s
f=f+s
goto n
}
goto g
m:u= -1
goto i
j:return 0
}
func Fn15132(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,d,b,g,c,f int32
_=g
if l3==0{e=0
*_i32(a,uint32(l4))=e
*_i32(a,uint32(l2))=e
return e
}
d= *_i32(a,uint32(l2))
b= *_i32(a,uint32(l4))
g=base.B2i32(d<b)
if d<b{c=d
}else{c=b
}
if c!=0{base.MemoryCopy(m,l1,l3,c)
}else{}
*_i32(a,uint32(l2))=c
*_i32(a,uint32(l4))=c
if d<b{f= -3
}else{f=b
}
return f
}
func Fn15138(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var P,Q,x,p,q,r,y,z,R,s,a,c,g,S,A,T int32
var B,C,j,D,E,t,u,k,F,h,i,G,H,U,V,I int32
var J,K,L,l,v,n,w,d,e,f,N,O,o int32
_=T
if l3==0{goto d
}
q= -1
if l1==0{o=q
goto b
}
if l2==0{o=q
goto b
}
if l4==0{o=q
goto b
}
if l3==0{goto e
}
y= *(*int32)(unsafe.Add(b,uint32(l4)))
if y<=0{n=l1
w=l3
goto c
}
z=y+l3
R= *(*int32)(unsafe.Add(b,uint32(l2)))
s=l1+R&-2
a=l1
c=l3
f:g=int32(*(*int8)(unsafe.Add(b,uint32(c))))
if 0<=g{goto g
}
A=g&255
if uint32(g)<=4294967263{goto h
}
T=base.B2i32(uint32(g)<4294967280)
if uint32(g)<4294967280{goto i
}
B=65536
j:if uint32(g)<4294967280{goto k
}
C=4
l:j=C
D=B
E=A&15
m:if z-c<j{n=a
w=c
goto c
}
t=E
u=1
n:k= -2
F=int32(*(*uint8)(unsafe.Add(b,uint32(u+c))))
if F&192!=128{d=a
e=c
f=k
goto a
}
h=t<<6
i=h|F&63
G=u+1
if j!=G{t=i
u=G
goto n
}
if uint32(i)<uint32(D){d=a
e=c
f=k
goto a
}
if 1114111<uint32(h){d=a
e=c
f=k
goto a
}
if t&67108832==864{d=a
e=c
f=k
goto a
}
if uint32(h)<=65535{goto o
}
if s-a<4{goto p
}
*(*uint8)(unsafe.Add(b,uint32(a)+2))=uint8(i)
H=i-65536
U=int32(uint32(H)>>10)
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(U)
V=int32(uint32(H)>>18)|216
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(V)
I=3
J=I
K=int32(uint32(h)>>8)&I| -36
L=4
q: *(*uint8)(unsafe.Add(b,uint32(a+J)))=uint8(K)
l=c+j
v=a+L
r:if uint32(l)<uint32(z){a=v
c=l
goto f
}
n=v
w=l
c:d=n
e=w
f=n-l1
a: *(*int32)(unsafe.Add(b,uint32(l2)))=d-l1
N=f
O=e-l3
s: *(*int32)(unsafe.Add(b,uint32(l4)))=O
o=N
b:return o
d:P= *(*int32)(unsafe.Add(b,uint32(l2)))
if!(2<=P){p=0
*(*int32)(unsafe.Add(b,uint32(l2)))=p
*(*int32)(unsafe.Add(b,uint32(l4)))=p
return p
}
Q=65279
*(*uint16)(unsafe.Add(b,uint32(l1)))=uint16(Q)
x=2
*(*int32)(unsafe.Add(b,uint32(l2)))=x
*(*int32)(unsafe.Add(b,uint32(l4)))=0
return x
e:r=0
*(*int32)(unsafe.Add(b,uint32(l2)))=r
N=r
O=r
goto s
g:if!(uint32(s)<=uint32(a)){S=0
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(S)
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(g)
l=c+1
v=a+2
goto r
}
d=a
e=c
f= -3
goto a
h:if!(uint32(g)<4294967234){j=2
D=128
E=A&31
goto m
}
d=a
e=c
f= -2
goto a
i:B=2048
goto j
k:C=3
goto l
o:if!(uint32(s)<=uint32(a)){*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(i)
J=1
K=int32(uint32(h)>>8)
L=2
goto q
}
d=a
e=c
f= -3
goto a
p:d=a
e=c
f= -3
goto a
}
func Fn15336(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,i,c,j,k,l,n,o,b,d,e,f,p,g int32
if l0!=0{goto c
}
d:return
c: *_i32(a,uint32(l0)+264)= -1
h= *_i32(a,uint32(l0)+104)
if h==0{goto a
}
i= *_i32(a,uint32(l0)+12)
if i==0{goto a
}
c= *_i32(a,uint32(l0)+8)
if c==0{goto a
}
j= *_i32(a,uint32(c)+44)
if j==0{goto a
}
k= *_i32(a,uint32(l0)+52)
l=Fn15528(m,l0+108,c,k)
a=m.M
n=m.ExcPending
if n!=0{goto e
}
o= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=l&o
a:if l0==0{goto b
}
b= *_i32(a,uint32(l0)+56)
if b<=0{goto b
}
d=1
e=b-d
*_i32(a,uint32(l0)+56)=e
f= *_i32(a,uint32(l0)+64)
if b!=d{goto f
}
g=0
g: *_i32(a,uint32(l0)+52)=g
*_i32(a,uint32(f+e<<2))=0
b:goto d
e:return
f:p= *_i32(a,uint32(f+b<<2-8))
g=p
goto g
}
func Fn15545(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,i,j,k,l,b,n,c,d,o int32
e=m.G0
f=m.G4
if e-f<65536{base.Wasm_trap_unreachable()
for{}
}else{g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0))
i=Fn14042(m,h)
a=m.M
j= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[j].(func(*base.Module,int32))(m,l0)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
if i<0{l= *(*int32)(unsafe.Add(a,_consts[100]))
b=l-2
if uint32(b)<=73{n=int32(*_u16(a,uint32(b<<1)+uint32(_consts[106])))
c=n
}else{c=1500
}
d=c
}else{d=0
}
o=m.G0
m.G0=o+32
return d
}
}
func Fn15580(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var a,b,h,c,d,e,f int32
if l0!=l1{goto a
}
b:f=0
c:return f
a:if l0==0{goto d
}
if l1==0{goto e
}
a=l0
b=l1
f:h=int32(*(*uint8)(unsafe.Add(g,uint32(a))))
c=int32(*(*uint8)(unsafe.Add(g,uint32(b))))
d=h-c
if d!=0{f=d
goto c
}
e=1
if c!=0{a=a+e
b=b+e
goto f
}
goto b
d:return-1
e:return 1
}
func Fn15615(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,g,h,i,j,d,k,e,f int32
if l1==0{goto a
}
b=l1
c:c= *_i32(a,uint32(l0)+4)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(b)+20)
i=m.T0[c].(func(*base.Module,int32,int32,int32)int32)(m,g,b,h)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if i!=0{goto a
}
d=Fn15437(m,b,l2,8994066)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if d!=0{f=d
goto d
}
e= *_i32(a,uint32(b)+20)
if e!=0{b=e
goto c
}
a:f=0
d:return f
b:return 0
}
func Fn15715(m*base.Module,l0 int32,l1 int32,l2 int32){d:=m.M
var a,e,c,f,g,b,h int32
a=0
e=m.G0
c=e-16
m.G0=c
*(*int32)(unsafe.Add(d,uint32(c)+12))=l2
f=Fn15150(m,a,a,a,a,a,1,l0,3,a,a,a,a,a,a,a,l1,l2)
d=m.M
g=m.ExcPending
if g!=0{goto a
}
if f<0{goto c
}
b:m.G0=c+16
return
a:return
c:b=0
Fn15147(m,b,b,b,1,b)
d=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn15725(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,g,e,h,f,i,b,j,c int32
d=0
if l2==d{c=d
goto b
}
g= *_i32(a,uint32(l0)+88)
e=Fn15106(m,g,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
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
j=m.ExcPending
if j!=0{goto a
}
c: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
c=0
b:return c
a:return 0
d:Fn15273(m,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto c
goto c
}
func Fn15775(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,g,e,h,i,d,f,j int32
b=0
if l0==b{d=b
goto a
}
if l1==0{d=b
goto a
}
if l2!=0{goto d
}
c=Fn15747(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if c!=0{goto e
}
c:i= *_i32(a,uint32(l0)+28)
d=i
a:return d
d:f= -1
Fn15753(m,l0,l1,0,l2,f,f)
a=m.M
j=m.ExcPending
if j==0{return l2
}
b:return 0
e: *_i32(a,uint32(l0)+28)=c
e= -1
Fn15753(m,l0,l1,0,c,e,e)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
goto c
goto c
}
func Fn15806(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,f,a,g,c,h,e int32
d=0
if l0==d{e=d
goto a
}
if l1<=0{e=d
goto a
}
f= *(*int32)(unsafe.Add(b,_consts[107]))
a=m.T0[f].(func(*base.Module,int32)int32)(m,160)
b=m.M
g=m.ExcPending
if g!=0{goto b
}
if a==0{goto c
}
base.MemoryFill(m,a,int32(0),int32(160))
*(*int32)(unsafe.Add(b,uint32(a)+92))=l1
*(*int32)(unsafe.Add(b,uint32(a)+88))=l0
e=a
a:return e
b:return 0
c:c=0
Fn15147(m,c,c,c,18,c)
b=m.M
h=m.ExcPending
if h!=0{goto b
}
return 0
}
func Fn15967(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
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
c= *_i32(a,uint32(b))
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32,int32,int32,int32))(m,g,l1,l2,l3)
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
func Fn15968(m*base.Module,l0 int32)int32{b:=m.M
var c,f,g,h,d,e,i,j,k,a,l int32
c=0
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
if l0==0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if d==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(d)+4))
if e==0{a=c
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(l0)+16))
j=m.T0[e].(func(*base.Module,int32)int32)(m,i)
b=m.M
k=m.ExcPending
if k!=0{goto c
}
a=j
a:l=m.G0
m.G0=l+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn15969(m*base.Module,l0 int32)int32{b:=m.M
var c,f,g,h,d,e,i,j,k,a,l int32
c=0
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
if l0==0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if d==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(d)+8))
if e==0{a=c
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(l0)+16))
j=m.T0[e].(func(*base.Module,int32)int32)(m,i)
b=m.M
k=m.ExcPending
if k!=0{goto c
}
a=j
a:l=m.G0
m.G0=l+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn15970(m*base.Module,l0 int32)int32{b:=m.M
var c,f,g,h,d,e,i,j,k,a,l int32
c=0
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
if l0==0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if d==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(d)+12))
if e==0{a=c
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(l0)+16))
j=m.T0[e].(func(*base.Module,int32)int32)(m,i)
b=m.M
k=m.ExcPending
if k!=0{goto c
}
a=j
a:l=m.G0
m.G0=l+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn15971(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,f,g,h,d,e,i,j,k,a,l int32
c=0
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
if l0==0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if d==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(d)+16))
if e==0{a=c
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(l0)+16))
j=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,i,l1,l2)
b=m.M
k=m.ExcPending
if k!=0{goto c
}
a=j
a:l=m.G0
m.G0=l+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn15972(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,f,g,h,d,e,i,j,k,a,l int32
c=0
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
if l0==0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if d==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(d)+20))
if e==0{a=c
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(l0)+16))
j=m.T0[e].(func(*base.Module,int32,int32)int32)(m,i,l1)
b=m.M
k=m.ExcPending
if k!=0{goto c
}
a=j
a:l=m.G0
m.G0=l+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn15973(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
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
c= *_i32(a,uint32(b)+24)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,g,l1,l2,l3,l4,l5)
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
func Fn15974(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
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
c= *_i32(a,uint32(b)+28)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32,int32,int32,int32))(m,g,l1,l2,l3)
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
func Fn15976(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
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
c= *_i32(a,uint32(b)+36)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32,int32,int32,int32))(m,g,l1,l2,l3)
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
func Fn15977(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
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
c= *_i32(a,uint32(b)+40)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32))(m,g,l1,l2,l3,l4)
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
func Fn15983(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,f,g,h,d,e,i,j,k,a,l int32
c=0
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
if l0==0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if d==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(d)+96))
if e==0{a=c
goto a
}
i= *(*int32)(unsafe.Add(b,uint32(l0)+16))
j=m.T0[e].(func(*base.Module,int32,int32)int32)(m,i,l1)
b=m.M
k=m.ExcPending
if k!=0{goto c
}
a=j
a:l=m.G0
m.G0=l+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn15984(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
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
c= *_i32(a,uint32(b)+104)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+16)
m.T0[c].(func(*base.Module,int32,int32,int32,int32))(m,g,l1,l2,l3)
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
func Fn16055(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
switch d-1{case 0,1,15,16,17,19,21,22,23,25,28,45:e= *(*int32)(unsafe.Add(c,uint32(l0)+8))
b=e
default:b=a
}
}
return b
}
func Fn16056(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,a,e int32
var c int64
d= *(*int32)(unsafe.Add(b,_consts[107]))
a=m.T0[d].(func(*base.Module,int32)int32)(m,32)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a==0{}else{c=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=l0
*(*int32)(unsafe.Add(b,uint32(a)))=28
if l1==0{}else{*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
}
}
return a
}
func Fn16082(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,b,c,h,i,j,k,l int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
if l0==0{goto b
}
g= *_i32(a,uint32(l0)+8)
b=g
c:if b!=0{goto d
}
e:l=m.G0
m.G0=l+32
return
a:base.Wasm_trap_unreachable()
for{}
b:b=0
goto c
d:c= *_i32(a,uint32(b))
if c!=0{goto f
}
g:j= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[j].(func(*base.Module,int32))(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto h
}
goto e
f:h= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[h].(func(*base.Module,int32))(m,c)
a=m.M
i=m.ExcPending
if i==0{goto g
}
h:return
}
func Fn16086(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var e,b,f,d,a,g,h int32
_=g
e=m.G0
b=e-16
m.G0=b
if l0!=0{f= *(*int32)(unsafe.Add(c,uint32(l0)+32))
d=f
}else{d=0
}
*(*int32)(unsafe.Add(c,uint32(b)))=l2
a=0
g=Fn15158(m,a,a,a,d,a,25,l1,3,a,a,a,a,a,8635152,b)
c=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=b+16
return
}
func Fn16102(m*base.Module,l0 int32)int32{a:=m.M
var c,f,i,j,d,k,e,l,g,n,h,o,b int32
c= -1
if l0==0{b=c
goto a
}
f= *_i32(a,uint32(l0)+4)
if f==0{goto b
}
i= *_i32(a,uint32(f))
j= *_i32(a,uint32(i))
d=j
c:if d==0{b=c
goto a
}
if d==0{goto d
}
k= *_i32(a,uint32(d)+8)
e=k
e:if e==0{b=c
goto a
}
l= *_i32(a,uint32(e)+4)
if l!=2{b=c
goto a
}
g=1
*_i32(a,uint32(e)+4)=g
n= *_i32(a,uint32(l0))
h=Fn15539(m,n,g,l0+28)
a=m.M
o=m.ExcPending
if o!=0{goto f
}
b=h|h>>31
a:return b
b:d=0
goto c
d:e=0
goto e
f:return 0
}
func Fn16174(m*base.Module,l0 int32)int32{b:=m.M
var d,a,e int32
var c int64
d= *(*int32)(unsafe.Add(b,_consts[107]))
a=m.T0[d].(func(*base.Module,int32)int32)(m,48)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{c=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+40))=c
*(*int64)(unsafe.Add(b,uint32(a)+32))=c
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=base.B2i32(l0!=0)
*(*int32)(unsafe.Add(b,uint32(a)))=2
}else{}
return a
}
func Fn16447(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,k,l,c int32
_=i
b=0
if l0==b{c=b
goto a
}
d= *_i32(a,uint32(l0))
if d!=0{c=b
goto a
}
e= *_i32(a,uint32(l0)+56)
if e==0{goto c
}
d:k=Fn16448(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
c=k
a:return c
c: *_i32(a,uint32(l0)+72)=0
*_i32(a,uint32(l0)+60)=1
Fn16895(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(g)+40)
*_i32(a,uint32(l0)+56)=h
i=Fn16667(m,l0+2708)
a=m.M
j=m.ExcPending
if j==0{goto d
}
b:return 0
}
func Fn16451(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,d,g,h,i,j,k,l,n,c int32
_=j
b=0
if l0==b{c=b
goto a
}
e= *_i32(a,uint32(l0))
if e!=0{c=b
goto a
}
f= *_i32(a,uint32(l0)+56)
if f==0{goto c
}
d:l=Fn16448(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
c=l
a:return c
c:d=0
*_i32(a,uint32(l0)+72)=d
*_i32(a,uint32(l0)+60)=d
Fn16895(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(h)+44)
*_i32(a,uint32(l0)+56)=i
j=Fn16667(m,l0+2708)
a=m.M
k=m.ExcPending
if k==0{goto d
}
b:return 0
}
func Fn16763(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f int32
c= *_i32(a,uint32(l0)+60)
if c!=0{goto b
}
d= *_i32(a,uint32(l0)+2120)
Fn18829(m,d,9123030,1411)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i64(a,uint32(l0)+2120)=0
b= *_i32(a,uint32(l0)+2128)
if b!=0{goto c
}
d:Fn19451(m,b,10557)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0)+2128)=0
return 1
b: *_i32(a,uint32(l0)+2096)= -1
return 1
a:return 0
c: *_i32(a,uint32(b)+24)=10734
goto d
}
func Fn16788(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,g,h,i,c,j,d int32
e= *_i32(a,uint32(l0)+60)
if e==0{goto c
}
b=1
f= *_i32(a,uint32(l0)+2424)
if f!=b{d=b
goto b
}
g= *_i32(a,uint32(l0)+2432)
if g==1{d=b
goto b
}
Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9123030,1246,8835046)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=0
Fn16899(m,l0,47,424,c,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=c
b:return d
c:return 1
a:return 0
}
func Fn16826(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,b,f,c,d int32
e=int32(*_u8(a,uint32(l0)+2010))
if e&8!=0{goto a
}
b= *_i32(a,uint32(l0)+608)
f= *_i32(a,uint32(b)+28)
if f==64{goto a
}
c= *_i32(a,uint32(b)+24)
if base.I32_popcnt(c)!=1{goto b
}
d=base.I32_ctz(c)
if 23<uint32(d){goto b
}
if int32(1)<<(uint(d)%32)&12846084!=0{goto a
}
b: *_i32(a,uint32(l0)+2228)=1
a:return 1
}
func Fn16863(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
c= *_i32(a,uint32(l1)+8)
if c!=0{goto b
}
g=int32(*_u8(a,uint32(l0)+2008))
if g&1==0{goto c
}
d:return 1
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9123752,1252,8567173)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn16899(m,l0,50,110,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:h= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=h|512
goto d
}
func Fn16864(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,f,b,c,g,h,d,i int32
e= *_i32(a,uint32(l1)+8)
if e!=0{goto b
}
f= *_i32(a,uint32(l0)+1856)
if f==0{goto c
}
b=1273
c=47
d:Fn17928(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn17929(m,9123752,b,9142927)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=0
Fn16899(m,l0,c,110,d,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
c:return 1
b:b=1268
c=50
goto d
a:return 0
}
func Fn16896(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h,i int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0)+128)=l1
b= *_i32(a,uint32(l0)+2720)
if b==0{goto a
}
c= *_i32(a,uint32(b)+64)
if c==0{goto a
}
g= *_i32(a,uint32(l0)+2728)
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
func Fn17001(m*base.Module,l0 int32)int32{f:=m.M
var c,g,a,h,i,d,b int32
var e int64
c=0
g=m.G0
a=g-16
m.G0=a
if l0==c{b=c
goto a
}
h=Fn16998(m,a+8,l0,2)
f=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{b= -1
goto a
}
e= *(*int64)(unsafe.Add(f,uint32(a)+8))
if uint64(e-2147483648)<18446744069414584320{goto c
}
d=base.I32_wrap_i64(e)
d:b=d
a:m.G0=a+16
return b
b:return 0
c:d= -1
goto d
}
func Fn17048(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,g,h,i,j,d,k,c int32
b=0
if l1==b{c=b
goto a
}
e= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=e
f= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(l1))
h=Fn17049(m,l0,f,g)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h==0{c=b
goto a
}
j= *_i32(a,uint32(l0)+12)
d=j&128
*_i32(a,uint32(l0)+12)=d
k= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=k&-129|d
c=1
a:return c
b:return 0
}
func Fn17148(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,i,c,j,k,l,b,n,d int32
if l0==0{goto b
}
e= *_i32(a,uint32(l0))
f=Fn19065(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn19057(m,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=Fn18477(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c==0{goto c
}
d=c
d:return d
b:return 24236220
a:return 0
c:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9124074,168,9008892)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=0
Fn17930(m,13,229,b,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=b
goto d
}
func Fn17221(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,c int32
_=e
if l0==0{return 0
}
d= *_i32(a,uint32(l0)+44)
e=Fn17205(m,l0,7,0,l0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
b= *_i32(a,uint32(l0)+44)
c= *_i32(a,uint32(l0)+48)
if c!=0{*_i32(a,uint32(c)+44)=b
}else{}
if b!=0{*_i32(a,uint32(b)+48)=c
}else{}
*_i64(a,uint32(l0)+44)=0
return d
}
func Fn17437(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l1))
switch l0-1{case 0:goto b
default:case 2:goto c
}
d:return 1
c:f= *_i32(a,uint32(b)+20)
Fn18622(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(b)+24)
Fn18030(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto d
b:c=Fn18029(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+24)=c
if c==0{goto e
}
Fn18088(m,c)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(b)+20)=0
return 1
}
a:return 0
e:return 0
}
func Fn17469(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g,h int32
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0))
Fn18829(m,c,9131723,1000)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+4)
Fn18829(m,e,9131723,1001)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+8)
if b!=0{goto d
}
e:Fn18829(m,l0,9131723,1004)
a=m.M
h=m.ExcPending
if h==0{goto c
}
a:return
d:if b!=0{goto f
}
g:Fn19451(m,b,11077)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto e
f: *_i32(a,uint32(b)+24)=11076
goto g
}
func Fn17622(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+12)
Fn18829(m,b,9122450,39)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+32)
Fn18829(m,d,9122450,40)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+44)
Fn18829(m,f,9122450,41)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+4)
Fn18829(m,h,9122450,42)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,l0,9122450,43)
a=m.M
j=m.ExcPending
if j==0{goto c
}
a:return
}
func Fn17670(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,b int32
c=0
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l1)+8)
f=Fn17312(m,d,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f==0{b=c
goto b
}
h= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l1)+12)
j=Fn17312(m,h,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{b=c
goto b
}
l= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l1)+16)
o=Fn17312(m,l,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{b=c
goto b
}
q= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+20)=q
r= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=r
b=1
b:return b
a:return 0
}
func Fn17716(m*base.Module,l0 int32)int32{a:=m.M
var b,e,u,f,v,k,l,w,n,x,c,g,y,h,z,o int32
var p,A,q,B,d,i,C,j,D,r,s,E,t,F int32
if l0==0{goto a
}
b=l0
e=9046385
b:u=int32(*_i8(a,uint32(b)))
f=Fn18778(m,u)
a=m.M
v=int32(*_i8(a,uint32(e)))
k=Fn18778(m,v)
a=m.M
if f!=k{n=k
goto c
}
l=1
w=int32(*_u8(a,uint32(b)))
if w!=0{b=b+l
e=e+l
goto b
}
n=f
c:if f-n==0{goto d
}
c=l0
g=9046869
e:y=int32(*_i8(a,uint32(c)))
h=Fn18778(m,y)
a=m.M
z=int32(*_i8(a,uint32(g)))
o=Fn18778(m,z)
a=m.M
if h!=o{q=o
goto f
}
p=1
A=int32(*_u8(a,uint32(c)))
if A!=0{c=c+p
g=g+p
goto e
}
q=h
f:if h-q==0{goto g
}
d=l0
i=9017062
h:C=int32(*_i8(a,uint32(d)))
j=Fn18778(m,C)
a=m.M
D=int32(*_i8(a,uint32(i)))
r=Fn18778(m,D)
a=m.M
if j!=r{t=r
goto i
}
s=1
E=int32(*_u8(a,uint32(d)))
if E!=0{d=d+s
i=i+s
goto h
}
t=j
i:if j-t!=0{goto j
}
F= *(*int32)(unsafe.Add(a,_consts[108]))
return F
a:return 4
d:x= *(*int32)(unsafe.Add(a,_consts[109]))
return x
g:B= *(*int32)(unsafe.Add(a,_consts[110]))
return B
j:return-1
}
func Fn17732(m*base.Module,l0 int32)int32{a:=m.M
var g,b,h,i,j,k,c,d,l,n,o,e,f int32
g= *_i32(a,uint32(l0)+44)
b=Fn17281(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b==0{goto b
}
i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l0)+16)
c=0
d=Fn17781(m,i,j,k,c,c,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17285(m,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if d==1{goto c
}
f=d
d:return f
a:return 0
b:return 0
c:o= *_i32(a,uint32(l0)+52)
e=1
*_i32(a,uint32(l0)+52)=o+e
f=e
goto d
}
func Fn17881(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+20)
c=1
*_i32(a,uint32(l0)+20)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+8)
Fn18829(m,d,9128999,70)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
Fn19245(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0))
Fn18963(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,l0,9128999,74)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return
a:return
}
func Fn17896(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+20)
c=1
*_i32(a,uint32(l0)+20)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+8)
Fn18829(m,d,9128999,70)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
Fn19245(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0))
Fn18963(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,l0,9128999,74)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return
a:return
}
func Fn17981(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f,g,h,i int32
if l0==0{goto a
}
d= *_i32(a,uint32(l0)+16)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+40)
c=1
*_i32(a,uint32(l0)+40)=b-c
if c<b{goto a
}
e= *_i32(a,uint32(l0)+28)
Fn18829(m,e,9121063,1011)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g= *_i32(a,uint32(l0)+36)
Fn18963(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
Fn18829(m,l0,9121063,1014)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:return
b:return
}
func Fn18025(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,f,r,G,ah,b,c,g,H,ai,s,h,I,aj,e,i int32
var t,u,l,J,n,K,ak,v,L,al,w,N,O,am,x,P int32
var an,y,z,Q,ao,R,ap,aq,S,A,d,j,T,U,V,ar int32
var B,W,as,C,X,Y,at,o,Z,au,p,aa,ab,ac,ad,ae int32
var af,ag,D,av,aw,ax,k,q,E int32
F=0
*_i32(a,uint32(l2))=F
f= *_i32(a,uint32(l0))
if f==F{E=1
goto c
}
r=l0+4
G=0
if l0!=0{goto h
}
i:b=24173504
j:if f<=0{goto k
}
c=f
g=r
l:H=int32(*_i8(a,uint32(g)))
if H<0{goto d
}
ai=int32(*_u8(a,uint32(H+b)))
if ai!=224{goto d
}
s=1
if s<c{c=c-s
g=g+s
goto l
}
q=0
e:if q<0{E= -1
goto c
}
*_i32(a,uint32(l0))=0
*_i32(a,uint32(l2))=q
E=1
c:return E
h:ah=int32(*_u8(a,uint32(l0)+88))
if ah&2!=0{b=24173376
goto j
}
goto i
a:q=k
goto e
b:t= -1
if e&3!=0{k=t
goto a
}
if e==0{goto m
}
if 5<=e{goto n
}
d=l1
j=i
T=3
o:U=255
V=int32(*_i8(a,uint32(j)))
if 0<=V{goto p
}
B=U
q:W=int32(*_i8(a,uint32(j)+1))
if 0<=W{goto r
}
C=U
s:X=255
Y=int32(*_i8(a,uint32(j)+2))
if 0<=Y{goto t
}
o=X
u:Z=int32(*_i8(a,uint32(j)+3))
if 0<=Z{goto v
}
p=X
w:if base.I32_extend8_s(B|C|o|p)<0{k=t
goto a
}
aa=255
ab=C&aa<<12|B&aa<<18
ac=o<<6&16320
ad=255
ae=61
af=base.B2i32(p&ad==ae)+base.B2i32(o&ad==ae)
ag=ab|ac
D=int32(uint32(ab)>>16)
switch af-1{case 0:goto x
case 1:goto y
default:}
*_u8(a,uint32(d))=uint8(D)
aw=p|ac
*_u8(a,uint32(d)+2)=uint8(aw)
ax=int32(uint32(ag)>>8)
*_u8(a,uint32(d)+1)=uint8(ax)
f:k=T-af
goto a
k:e=f
i=r
goto b
d:if uint32(c)<4{goto z
}
h=0
A:I=int32(*_i8(a,uint32(r+f-1+h)))
if I<0{goto g
}
aj=int32(*_u8(a,uint32(I+b)))
if aj&236!=224{goto g
}
if 4<c+h{h=h-1
goto A
}
k= -1
goto a
z:e=c
i=g
goto b
B:e=c+h
i=g
goto b
g:goto B
m:q=0
goto e
n:u=G
l=G
C:J=255
n=i+u
K=int32(*_i8(a,uint32(n)))
if 0<=K{goto D
}
v=J
E:L=int32(*_i8(a,uint32(n+1)))
if 0<=L{goto F
}
w=J
G:N=255
O=int32(*_i8(a,uint32(n+2)))
if 0<=O{goto H
}
x=N
I:P=int32(*_i8(a,uint32(n+3)))
if 0<=P{goto J
}
y=N
K:if base.I32_extend8_s(v|w|x|y)<0{k=t
goto a
}
z=l1+l
Q=x<<6
ao=y|Q
*_u8(a,uint32(z+2))=uint8(ao)
R=w<<12
ap=int32(uint32(R|Q&16128)>>8)
*_u8(a,uint32(z+1))=uint8(ap)
aq=int32(uint32(R&983040|v<<18)>>16)
*_u8(a,uint32(z))=uint8(aq)
S=l+3
A=u+4
if A<e-4{u=A
l=S
goto C
}
d=l1+S
j=i+A
T=l+6
goto o
D:ak=int32(*_u8(a,uint32(K+b)))
v=ak
goto E
F:al=int32(*_u8(a,uint32(L+b)))
w=al
goto G
H:am=int32(*_u8(a,uint32(b+O)))
x=am
goto I
J:an=int32(*_u8(a,uint32(P+b)))
y=an
goto K
p:ar=int32(*_u8(a,uint32(V+b)))
B=ar
goto q
r:as=int32(*_u8(a,uint32(W+b)))
C=as
goto s
t:at=int32(*_u8(a,uint32(b+Y)))
o=at
goto u
v:au=int32(*_u8(a,uint32(Z+b)))
p=au
goto w
x: *_u8(a,uint32(d))=uint8(D)
av=int32(uint32(ag)>>8)
*_u8(a,uint32(d)+1)=uint8(av)
goto f
y: *_u8(a,uint32(d))=uint8(D)
goto f
}
func Fn18028(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f,g,h,i int32
if l0==0{goto a
}
d= *_i32(a,uint32(l0)+20)
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+40)
c=1
*_i32(a,uint32(l0)+40)=b-c
if c<b{goto a
}
e= *_i32(a,uint32(l0)+28)
Fn18829(m,e,9133085,1569)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g= *_i32(a,uint32(l0)+36)
Fn18963(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
Fn18829(m,l0,9133085,1572)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
a:return
b:return
}
func Fn18046(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,g,h,d,e,i,j,k,b,l int32
c=0
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
e= *_i32(a,uint32(d)+96)
if e==0{b=c
goto a
}
i= *_i32(a,uint32(l0)+144)
j=m.T0[e].(func(*base.Module,int32,int32)int32)(m,i,l1)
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
func Fn18051(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{b:=m.M
var c,e,a,f,g,d,h int32
c=0
e=m.G0
a=e-48
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+28))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=l0
f=Fn18052(m,a+8,c,l1,l2,l3,l4,l5,l6)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
d= *(*int32)(unsafe.Add(b,uint32(a)+28))
if d!=0{goto c
}
b:m.G0=a+48
return f
a:return 0
c:Fn19216(m,d)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn18106(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+20)
c=1
*_i32(a,uint32(l0)+20)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+8)
Fn18829(m,d,9128963,71)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
Fn19245(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0))
Fn18963(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,l0,9128963,75)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return
a:return
}
func Fn18115(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0)+20)
c=1
*_i32(a,uint32(l0)+20)=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+8)
Fn18829(m,d,9128963,71)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
Fn19245(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0))
Fn18963(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,l0,9128963,75)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b:return
a:return
}
func Fn18123(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,i,c,j,d,k,l,e,n,o int32
f=m.G0
g=m.G4
if f-g<65536{base.Wasm_trap_unreachable()
for{}
}else{h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l1)+8)
if b==0{c=0
}else{i= *_i32(a,uint32(b))
c=i
}
if b==0{d=0
}else{j= *_i32(a,uint32(b)+4)
d=j
}
k= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(c)+56)
e=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,d,k,l0)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
*_i32(a,uint32(l1)+16)=e
o=m.G0
m.G0=o+32
return base.B2i32(e!=0)
}
}
func Fn18197(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,b,h,i,j,k,l int32
_=k
c= *_i32(a,uint32(l0)+8)
if c==24179644{goto b
}
f=Fn18174(m,0,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=f
c:if b==0{goto d
}
h= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+108)=h+1
i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(i))
k=Fn18579(m,l0,j,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return 1
b:d=Fn18176(m,0,l1,l2)
a=m.M
e=m.ExcPending
if e==0{b=d
goto c
}
a:return 0
d:return 0
}
func Fn18254(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,h,d,e,i,j,k,f,l,g int32
c= *_i32(a,uint32(l0)+12)
if c!=0{d=c
goto a
}
b=Fn18225(m,0)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
*_i32(a,uint32(l0)+12)=b
if b!=0{d=b
goto a
}
return 0
a:e=8
i= *_i32(a,uint32(l1)+12)
j=Fn18677(m,d+e,i+e)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j==0{goto c
}
f= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(f)+104)
g=1
*_i32(a,uint32(f)+104)=l+g
return g
b:return 0
c:return 0
}
func Fn18260(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,c,g,h,i,j int32
_=i
b=Fn18232(m,0,l1,l2)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto b
}
h= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+104)=h+1
i=Fn18579(m,l0,116,b)
a=m.M
j=m.ExcPending
if j==0{return 1
}
a:return 0
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9128802,361,8983318)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,10,524298,c,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return 0
}
func Fn18281(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,b,i,d,c,j,e,k,l,f,n int32
g= *_i32(a,uint32(l1)+12)
h= *_i32(a,uint32(g)+8)
b=Fn17761(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{goto b
}
d= *_i32(a,uint32(l0)+12)
if d==0{goto c
}
e=d
d:k=Fn17742(m,e,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{f=1
goto e
}
f:f=0
e:Fn17755(m,b)
a=m.M
n=m.ExcPending
if n==0{return f
}
a:return 0
b:return 0
c:c=Fn17725(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+12)=c
if c==0{goto f
}
e=c
goto d
}
func Fn18363(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,i,d,e,f,j,k,g,l,n,o,p,q,h int32
_=p
b= *_i32(a,uint32(l0)+48)
if b!=0{goto b
}
e=0
c:f=0
j= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(j))
g=Fn18349(m,f,l1,l2,k,1,e,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if g!=0{goto d
}
h=0
e:return h
b:c= *_i32(a,uint32(b)+20)
if c==0{goto f
}
i= *_i32(a,uint32(c)+40)
d=i
g:e=d
goto c
f:d=0
goto g
a:return 0
d:n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(n))
p=Fn18579(m,l0,o,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h=1
goto e
}
func Fn18364(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,i,e,f,b,j,k,g,l,n,o,p,q,h int32
_=p
c= *_i32(a,uint32(l0)+48)
if c!=0{goto b
}
f=0
c:b=0
j= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(j))
g=Fn18349(m,b,l1,l2,k,b,f,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if g!=0{goto d
}
h=0
e:return h
b:d= *_i32(a,uint32(c)+20)
if d==0{goto f
}
i= *_i32(a,uint32(d)+40)
e=i
g:f=e
goto c
f:e=0
goto g
a:return 0
d:n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(n))
p=Fn18579(m,l0,o,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
h=1
goto e
}
func Fn18402(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
if l0!=0{goto c
}
d:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+28)
m.T0[g].(func(*base.Module,int32))(m,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
i= *_i32(a,uint32(l0))
Fn18407(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,l0,9134067,53)
a=m.M
k=m.ExcPending
if k==0{goto d
}
a:return
}
func Fn18459(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
if l0!=0{goto c
}
d:l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+28)
m.T0[g].(func(*base.Module,int32))(m,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
i= *_i32(a,uint32(l0))
Fn18470(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,l0,9134155,47)
a=m.M
k=m.ExcPending
if k==0{goto d
}
a:return
}
func Fn18643(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
c=1
*_i32(a,uint32(l0))=b-c
if c<b{goto b
}
d= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(l0)+8)
Fn18655(m,d,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+12)
Fn18657(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+4)
Fn19031(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,l0,9133619,225)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return
a:return
}
func Fn18666(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,O,t,j,d,P,b,u,v,w,Q,R,k,l,x int32
var y,z,A,B,e,f,C,D,n,g,S,c,E,F,G,T int32
var U,o,p,H,I,J,K,L,h,i,N,V,q int32
_=O
r=0
*_i32(a,uint32(l2))=r
s=64
if l0==r{q=s
goto e
}
if l1==0{q=s
goto e
}
O=24142280
if l1==0{goto h
}
j= *_i32(a,uint32(l1)+12)
if j!=0{goto i
}
d=1
j:P= *(*int32)(unsafe.Add(a,_consts[111]))
if j!=P{e=d
goto a
}
b= *_i32(a,uint32(l1)+4)
u= *(*int32)(unsafe.Add(a,_consts[112]))
if u<b{e=d
goto a
}
if j!=0{goto k
}
v= -1
l:if b<u{goto f
}
if b<=0{goto m
}
w=b<<2-4
Q= *_i32(a,uint32(l1))
R= *(*int32)(unsafe.Add(a,_consts[113]))
k=w+Q
l=R+w
x=b+1
n:y= *_i32(a,uint32(k))
z= *_i32(a,uint32(l))
if uint32(z)<uint32(y){e=d
goto a
}
if uint32(y)<uint32(z){goto f
}
A=4
B=x-1
if 2<=B{k=k-A
l=l-A
x=B
goto n
}
f=0
c:if f<0{goto o
}
if l0!=0{goto p
}
C=0
q:if C==0{goto r
}
n= *_i32(a,uint32(l1)+12)
if n!=0{goto s
}
g=1
t:S= *_i32(a,uint32(l0)+12)
if n!=S{h=g
goto b
}
c= *_i32(a,uint32(l1)+4)
E= *_i32(a,uint32(l0)+4)
if E<c{h=g
goto b
}
if n!=0{goto u
}
F= -1
v:if c<E{goto g
}
if c<=0{goto w
}
G=c<<2-4
T= *_i32(a,uint32(l1))
U= *_i32(a,uint32(l0))
o=G+T
p=U+G
H=c+1
x:I= *_i32(a,uint32(o))
J= *_i32(a,uint32(p))
if uint32(J)<uint32(I){h=g
goto b
}
if uint32(I)<uint32(J){goto g
}
K=4
L=H-1
if 2<=L{o=o-K
p=p-K
H=L
goto x
}
i=0
d:if i<0{goto y
}
N=32
z:V= *_i32(a,uint32(l2))
q=N|V
e: *_i32(a,uint32(l2))=q
return 0
h:if l1!=0{goto A
}
t=1
B:f=t
goto c
A:t= -1
goto B
i:d= -1
goto j
a:f=e
goto c
k:v=1
goto l
f:e=v
goto a
m:f=0
goto c
o:N=16
goto z
p:C=l1
goto q
r:if l1!=0{goto C
}
D=base.B2i32(l0!=0)
D:i=D
goto d
C:D= -1
goto D
s:g= -1
goto t
b:i=h
goto d
u:F=1
goto v
g:h=F
goto b
w:i=0
goto d
y:return 1
}
func Fn18704(m*base.Module,l0 int32)int32{a:=m.M
var c,b,e,f,d,g,h int32
c=1
b=l0+c
if base.B2i32(uint32(b&65535)<=4)&(int32(base.Ui32(int32(29))>>(uint(b)%32))&c)!=0{h= *_i32(a,uint32(b&65535<<2)+uint32(_consts[114]))
return h
}
Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9127827,232,9020994)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
d=0
Fn17930(m,57,231,d,d)
a=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
}
func Fn18720(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a int64
var b,e,f,c,g,h,i,d int32
a=base.I64_extend_i32_u(l0)*base.I64_extend_i32_u(l1)
if int64(uint64(a)>>32)!=0{goto b
}
h=Fn18826(m,base.I32_wrap_i64(a),l2,l3)
i=m.ExcPending
if i!=0{goto a
}
d=h
c:return d
b:if l2==0{goto d
}
e:Fn17928(m)
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,l2,l3,0)
f=m.ExcPending
if f!=0{goto a
}
c=0
Fn17930(m,15,127,c,c)
g=m.ExcPending
if g!=0{goto a
}
return 0
d:b=0
if l3==b{d=b
goto c
}
goto e
a:return 0
}
func Fn18774(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var e,d,a,f,c,g,h,i int32
_=h
e=m.G0
d=16
a=e-d
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=l0
*(*int32)(unsafe.Add(b,uint32(a)+4))=l2
*(*int32)(unsafe.Add(b,uint32(a)))=l1
f=m.G0
c=f-d
m.G0=c
*(*int32)(unsafe.Add(b,uint32(c)+12))=a
g= *(*int32)(unsafe.Add(b,_consts[115]))
h=Fn38011(m,g,9740247,a)
b=m.M
i=m.ExcPending
if i!=0{return
}
m.G0=c+16
base.Wasm_trap_unreachable()
for{}
}
func Fn18853(m*base.Module,l0 int32,l1 int32,l2 int32)int32{f:=m.M
var g,a,h,b,i,c,j,k,d,n,l,e int32
g=0
if l2==g{goto b
}
a=g
c:h=l0+a
b=int32(*(*int8)(unsafe.Add(f,uint32(h))))
if uint32(b-65)<26{goto d
}
i=b
e:c=int32(*(*int8)(unsafe.Add(f,uint32(l1+a))))
if uint32(c-65)<26{goto f
}
j=c
g:k=i-j
if k!=0{e=k
goto a
}
d=0
n=int32(*(*uint8)(unsafe.Add(f,uint32(h))))
if n==d{e=d
goto a
}
l=a+1
if uint32(l)<uint32(l2){a=l
goto c
}
e=d
a:return e
b:return 0
d:i=b^32
goto e
f:j=c^32
goto g
}
func Fn18861(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,c,h,i,j,k,d int32
b=0
e= *_i32(a,uint32(l0)+4)
if e==b{goto b
}
c=e
c:h=int32(*_u8(a,uint32(l0)+24))
if h&1!=0{goto d
}
k= *_i32(a,uint32(l0)+8)
d=c+k
a:return d
b:f= *_i32(a,uint32(l0))
if f==0{d=b
goto a
}
g= *_i32(a,uint32(f)+4)
if g==0{d=b
goto a
}
c=g
goto c
d:i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(l0)+8)
return c+i-j
}
func Fn18878(m*base.Module,l0 int32){a:=m.M
var g,k,c,h,b,d,e,i,l,n,o,f,p,j,q,r int32
var s int32
if l0!=0{goto c
}
d:return
c:g= *_i32(a,uint32(l0)+8)
if g==0{goto e
}
k= *_i32(a,uint32(g))
c=k
f:if 0<c{goto g
}
h:q= *_i32(a,uint32(l0)+8)
Fn19439(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn18829(m,l0,9132556,119)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto d
e:c= -1
goto f
g:h=c
i:b= *_i32(a,uint32(l0)+8)
d=0
if b==d{f=d
goto b
}
e= *_i32(a,uint32(b))
if e==0{f=d
goto b
}
i=e-1
*_i32(a,uint32(b))=i
l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=base.B2i32(l!=0)|base.B2i32(e<3)
n= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(n+i<<2))
f=o
b:Fn18829(m,f,9132556,110)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
j=h-1
if j!=0{h=j
goto i
}
goto h
a:return
}
func Fn18937(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,h,i int32
var b int64
if l0!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0))
if c==1{goto c
}
d:g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l0)+20)
Fn18831(m,g,h,9131314,29)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
b=0
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
goto b
c:d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0)+8)
Fn18831(m,d,e,9131314,21)
a=m.M
f=m.ExcPending
if f==0{goto d
}
e:return
}
func Fn19106(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,e,G,q,H,I,J,r,f,s,g,h,i,K,t int32
var L,N,u,O,P,b,v,j,k,l,Q,w,R,S,x,T int32
var U,c,y,z,A,V,B,n,W,C,D,E,F,d int32
o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l1))
e= *_i32(a,uint32(o)+12)
G= *_i32(a,uint32(p)+12)
q=e-G
if q!=0{goto d
}
if e==0{goto e
}
H= *_i32(a,uint32(o)+16)
I= *_i32(a,uint32(p)+16)
J=Fn37983(m,H,I,e)
a=m.M
r=J
f:f=r
g:if f!=0{d=f
goto a
}
s=8
g=l0+s
h=l1+s
i= *_i32(a,uint32(g))
K= *_i32(a,uint32(h))
t=i-K
if t!=0{b=t
goto b
}
if i!=0{goto h
}
i:O= *_i32(a,uint32(g)+4)
P= *_i32(a,uint32(h)+4)
b=O-P
b:if b!=0{d=b
goto a
}
v=24
j=l0+v
k=l1+v
l= *_i32(a,uint32(j))
Q= *_i32(a,uint32(k))
w=l-Q
if w!=0{c=w
goto c
}
if l!=0{goto j
}
k:T= *_i32(a,uint32(j)+4)
U= *_i32(a,uint32(k)+4)
c=T-U
c:if c!=0{d=c
goto a
}
y=40
z=l0+y
A=l1+y
V= *_i32(a,uint32(z)+4)
B=256
n=V&B
W= *_i32(a,uint32(A)+4)
if n!=W&B{goto l
}
D=Fn17056(m,z,A)
a=m.M
if n!=0{goto m
}
E=D
n:F=E
o:d=F
a:return d
d:r=q
goto f
e:f=0
goto g
h:L= *_i32(a,uint32(g)+8)
N= *_i32(a,uint32(h)+8)
u=Fn37983(m,L,N,i)
a=m.M
if u!=0{b=u
goto b
}
goto i
j:R= *_i32(a,uint32(j)+8)
S= *_i32(a,uint32(k)+8)
x=Fn37983(m,R,S,l)
a=m.M
if x!=0{c=x
goto c
}
goto k
l:if n!=0{goto p
}
C=1
q:F=C
goto o
p:C= -1
goto q
m:E=0-D
goto n
}
func Fn19111(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,c,f,h,d,i,e,j,k,l,n,o int32
b=Fn18118(m,l1,134,9254522,8705029)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=0
if b==c{d=c
goto b
}
f= *_i32(a,uint32(b)+12)
if f==0{d=c
goto b
}
h=Fn19452(m,f)
a=m.M
d=h
b:if d==0{goto c
}
l=Fn18098(m,b,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn18110(m,b)
a=m.M
o=m.ExcPending
if o==0{return l
}
a:return 0
c:Fn18110(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e=0
j=Fn19121(m,11775,9172482,l0,l1,e,e,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return j
}
func Fn19170(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,f,g,h,a,k,i,l,j,d,e,n,o int32
b=0
if l1==b{d=b
e=b
}else{f= *(*int32)(unsafe.Add(c,uint32(l1)))
if f!=0{g= *(*int32)(unsafe.Add(c,uint32(f)+8))
if g!=0{h=g+24
}else{h=0
}
a=h
}else{a=0
}
if a==0{d=b
e=b
}else{if a==0{i=0
}else{k= *(*int32)(unsafe.Add(c,uint32(a)))
i=k
}
if a==0{j=0
}else{l= *(*int32)(unsafe.Add(c,uint32(a)+4))
j=l
}
d=i
e=j
}
}
n=Fn17447(m,24338312,l0,l1,d,e)
c=m.M
o=m.ExcPending
if o!=0{return 0
}
return n
}
func Fn19201(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,b,h,i,j,k int32
c= *_i32(a,uint32(l0)+16)
d=Fn19065(m,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
switch d-22{case 0,2:goto b
default:}
Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9134218,271,8897633)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=0
Fn17930(m,33,113,b,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
b:i= *_i32(a,uint32(l0)+20)
j=Fn19823(m,i+8,l1,1)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
}
func Fn19217(m*base.Module,l0 int64,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
_=j
if l1!=0{goto c
}
d:if l2!=0{goto e
}
b:return
c:b= *_i32(a,uint32(l1)+4)
if b!=0{goto f
}
g:Fn19451(m,b,11824)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l1)+8)
Fn18717(m,d,11825)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l1)+8)
Fn18712(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l1,9118368,250)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto d
f: *_i32(a,uint32(b)+24)=11823
goto g
a:return
e:i= *_i32(a,uint32(l2))
j=Fn19018(m,i,l0,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn19427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aa,ab,ac,ad,ae,d,e,f,af,A,ag,g,b,B,C,D int32
var h,E,F,i,j,G,H,k,l,I,n,o,J,p,q,K int32
var L,N,O,P,Q,R,S,ah,r,T,U,s,V,t,u,W int32
var v,w,X,x,y,Y,Z,z,c int32
aa=Fn17351(m,l0,l1,l2)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa==0{c= -1
goto a
}
*_i32(a,uint32(l0)+12)=0
ac= *_i32(a,uint32(l0)+4)
if ac==0{c=0
goto a
}
ad=Fn17398(m,l0,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad==0{c= -1
goto a
}
d=0
e= *_i32(a,uint32(l0)+4)
f=e-1
af=int32(*_u8(a,uint32(l0)+16))
if af&4!=0{goto d
}
if e==0{goto e
}
ah= *_i32(a,uint32(l0))
r= *_i32(a,uint32(ah+f<<2))
T=0
U=16
s=int32(uint32(r)>>(uint(U)%32))
if s!=0{goto f
}
V=T
g:if s!=0{goto h
}
t=r
i:u=int32(uint32(t)>>8)
if u!=0{goto j
}
W=0
k:if u!=0{goto l
}
v=t
m:w=int32(uint32(v)>>4)
if w!=0{goto n
}
X=0
o:if w!=0{goto p
}
x=v
q:y=int32(uint32(x)>>2)
if y!=0{goto r
}
Y=0
s:if y!=0{goto t
}
Z=x
u:z=f<<5|base.B2i32(r!=T)|V|W|X|Y+base.B2i32(1<uint32(Z))
c:c=base.B2i32(l3>>1-100<z)
a:return c
b:return 0
d:A= *_i32(a,uint32(l0)+8)
if 0<A{goto v
}
R=d
w:if e!=0{goto x
}
S=0
y:z=S
goto c
v:ag= *_i32(a,uint32(l0))
g=ag
b=f
B=d
C=A
D=d
z:if b!=0{goto A
}
h= -1
B:E=0
F=16
i= *_i32(a,uint32(g))
j=int32(uint32(i)>>(uint(F)%32))
if j!=0{goto C
}
G=E
D:H=0
if j!=0{goto E
}
k=i
F:l=int32(uint32(k)>>8)
if l!=0{goto G
}
I=H
H:if l!=0{goto I
}
n=k
J:o=int32(uint32(n)>>4)
if o!=0{goto K
}
J=0
L:if o!=0{goto M
}
p=n
N:q=int32(uint32(p)>>2)
if q!=0{goto O
}
K=0
P:if q!=0{goto Q
}
L=p
R:if b!=0{goto S
}
N=G|base.B2i32(i!=H)|I|J|K+base.B2i32(1<uint32(L))
T:O=(h^-1)&32+B+N
P=1
Q=C-P
if Q!=0{g=g+4
b=b-P
B=O
C=Q
D=h
goto z
}
R=O
goto w
A:h=D
goto B
C:G=F
goto D
E:k=j
goto F
G:I=8
goto H
I:n=l
goto J
K:J=4
goto L
M:p=o
goto N
O:K=2
goto P
Q:L=q
goto R
S:N=E
goto T
x:S=R
goto y
e:z=0
goto c
f:V=U
goto g
h:t=s
goto i
j:W=8
goto k
l:v=u
goto m
n:X=4
goto o
p:x=w
goto q
r:Y=2
goto s
t:Z=y
goto u
}
func Fn19431(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,e,g,c,h,i,j,k,f,l,n,d int32
a=0
if l0==a{d=a
goto b
}
if l1==0{d=a
goto b
}
e=Fn17282(m)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if e==0{d=a
goto b
}
c=Fn17308(m)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
if c==0{f=a
goto c
}
i=Fn17352(m,c,l0,l1,e)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{f=a
goto c
}
k= *(*int32)(unsafe.Add(b,uint32(c)+4))
f=base.B2i32(base.B2i32(k==0)==0)
c:Fn17285(m,e)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn17307(m,c)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
d=f
b:return d
a:return 0
}
func Fn19478(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,h,d,i,e,j,k,f,l,g,n,o,b int32
c=0
h= *_i32(a,uint32(l5))
d=Fn18764(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if d==0{b=c
goto b
}
e=Fn18763(m,d,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if e==0{b=c
goto b
}
if l0==0{goto c
}
g=l0
d:n=Fn19219(m,g,l2,e,l4,l1,11920,11921)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=n
b:return b
a:return 0
c:k= *_i32(a,uint32(l5))
f=Fn18739(m,k,15)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f==0{b=c
goto b
}
g=f
goto d
}
func Fn19845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,e,f,d,g,h int32
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
c= *_i32(a,uint32(b)+44)
if c!=0{goto b
}
d= *_i32(a,uint32(b)+20)
if d==0{goto c
}
g=m.T0[d].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,0)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
return g
a:return-1
b:e=m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,0,l4,l5)
a=m.M
f=m.ExcPending
if f==0{return e
}
d:return 0
c:return 1
}
func Fn19846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,c,f,g,e,h,i int32
b= *_i32(a,uint32(l0)+8)
if b==0{goto a
}
d= *_i32(a,uint32(b)+44)
if d!=0{goto b
}
e= *_i32(a,uint32(b)+20)
if e==0{goto c
}
h=m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,0)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
return h
a:return-1
b:c=0
f=m.T0[d].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,c,c,c)
a=m.M
g=m.ExcPending
if g==0{return f
}
d:return 0
c:return 1
}
func Fn19867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,b,f,g,h,c int32
if l0==0{goto b
}
g=Fn19813(m,l0+24,l1,l2,l3,l4)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g==0{goto c
}
c=1
*_i32(a,uint32(l0)+8)=c
return c
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9124577,281,9313422)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,11,786690,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:return 0
}
func Fn19873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
_=d
b= -1
d=Fn19714(m,l0,b,b)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if l1!=0{f= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(l1))=f
}else{}
if l2!=0{g= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l2))=g
}else{}
if l3!=0{h= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(l3))=h
}else{}
c= *_i32(a,uint32(l0)+108)
if l4!=0{*_i32(a,uint32(l4))=c
}else{}
return c&1
}
func Fn19899(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j int32
c=Fn19828(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
h=Fn19715(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto c
}
j=int32(*_u8(a,uint32(l0)+133))
if j&32==0{goto d
}
return 1
a:return 0
b:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9118514,107,9056806)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b=0
Fn17930(m,11,108,b,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return-1
c:return-1
d:return 0
}
func Fn19987(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
if b==0{goto b
}
c= *_i32(a,uint32(b)+8)
Fn17401(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(b))
Fn19451(m,e,12010)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(b)+12)
Fn18829(m,g,9131762,126)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18829(m,b,9131762,127)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0))=0
b:return
a:return
}
func Fn19999(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
if b==0{goto b
}
c= *_i32(a,uint32(b))
Fn17140(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(b)+4)
Fn17052(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(b)+8)
Fn18570(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(b)+16)
Fn18829(m,i,9118740,91)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,b,9118740,92)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0))=0
b:return
a:return
}
func Fn20188(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,b,g,h,c,i,j int32
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
b=0
g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+4)
c=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,b,b)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if l2==0{}else{if c==0{}else{*_i32(a,uint32(l2))=0
}
}
j=m.G0
m.G0=j+32
return base.B2i32(c!=0)
}
}
func Fn20202(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,h,c,i,j,k,l,n,f,o,g,d int32
b=0
*_i32(a,uint32(l0))=b
e=1
h= *_i32(a,uint32(l1))
if h==b{d=e
goto b
}
c=Fn18029(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0))=c
if c!=0{goto c
}
f=b
d:Fn18030(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g=0
*_i32(a,uint32(l0))=g
d=g
b:return d
a:return 0
c:j= *_i32(a,uint32(l1))
k=Fn18048(m,c,j)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=0{d=e
goto b
}
n= *_i32(a,uint32(l0))
f=n
goto d
}
func Fn20244(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,d,c,l int32
e=m.G0
f=m.G4
if e-f<65536{base.Wasm_trap_unreachable()
for{}
}else{g=m.G0
m.G0=g-32
b=0
h= *_i32(a,uint32(l0)+80)
i= *_i32(a,uint32(h)+4)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,b,b)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
if j==0{c=b
}else{d=1
if l2==0{c=d
}else{*_i32(a,uint32(l2))=0
c=d
}
}
l=m.G0
m.G0=l+32
return c
}
}
func Fn20420(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
if l2==12{b= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+616)=b
*_i32(a,uint32(l0)+292)=b
c= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+620)=c
*_i32(a,uint32(l0)+296)=c
d= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+624)=d
*_i32(a,uint32(l0)+300)=d
e=1
}else{e=0
}
return e
}
func Fn20422(m*base.Module,l0 int32)int32{a:=m.M
var b,e,w,f,x,l,n,y,o,c,g,z,h,A,p,q int32
var B,r,d,i,C,j,D,s,t,E,u,k,F,v int32
b=l0
e=9419552
b:w=int32(*_i8(a,uint32(b)))
f=Fn18778(m,w)
a=m.M
x=int32(*_i8(a,uint32(e)))
l=Fn18778(m,x)
a=m.M
if f!=l{o=l
goto c
}
n=1
y=int32(*_u8(a,uint32(b)))
if y!=0{b=b+n
e=e+n
goto b
}
o=f
c:if f-o==0{k=24424400
goto a
}
c=l0
g=9405134
d:z=int32(*_i8(a,uint32(c)))
h=Fn18778(m,z)
a=m.M
A=int32(*_i8(a,uint32(g)))
p=Fn18778(m,A)
a=m.M
if h!=p{r=p
goto e
}
q=1
B=int32(*_u8(a,uint32(c)))
if B!=0{c=c+q
g=g+q
goto d
}
r=h
e:if h-r==0{k=24424408
goto a
}
d=l0
i=9399443
f:C=int32(*_i8(a,uint32(d)))
j=Fn18778(m,C)
a=m.M
D=int32(*_i8(a,uint32(i)))
s=Fn18778(m,D)
a=m.M
if j!=s{u=s
goto g
}
t=1
E=int32(*_u8(a,uint32(d)))
if E!=0{d=d+t
i=i+t
goto f
}
u=j
g:if j-u!=0{v= -1
goto h
}
k=24424416
a:F= *_i32(a,uint32(k))
v=F
h:return v
}
func Fn20521(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,a,e,c,f,g,h int32
_,_=e,f
d=m.G0
a=d-96
m.G0=a
base.MemoryFill(m,a+20,int32(0),int32(76))
*(*int32)(unsafe.Add(b,uint32(a)+16))= -1009589776
*(*int64)(unsafe.Add(b,uint32(a)+8))=1167088121787636990
*(*int64)(unsafe.Add(b,uint32(a)))= -1167088121787636991
e=Fn20515(m,a,l0,l1)
b=m.M
if l2!=0{goto b
}
c=28166624
c:f=Fn20518(m,c,a)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18832(m,a,96)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
m.G0=a+96
return c
b:c=l2
goto c
a:return 0
}
func Fn20571(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,b,f,g,h,c int32
if uint32(l3)<uint32(l5){goto b
}
g=Fn20569(m,l0,l1,l2,l4,l5)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto c
}
c=0
d:return c
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9126649,397,8667069)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b=0
Fn17930(m,57,106,b,b)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c: *_i32(a,uint32(l2))=l5
c=1
goto d
}
func Fn20603(m*base.Module,l0 int32)int32{a:=m.M
var b,f,c,g,h,i,d,e int32
b=Fn18827(m,556,9119859,208)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
e=0
c:return e
a:return 0
b:c=Fn17984(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+8)=c
if c==0{goto d
}
*_i32(a,uint32(b)+544)=128
if l0==0{goto e
}
i= *_i32(a,uint32(l0)+4)
d=i
f: *_i32(a,uint32(b))=d
e=b
goto c
d:Fn18829(m,b,9119859,212)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
e:d=0
goto f
}
func Fn20604(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c,e,f,g,h int32
b=0
*_i32(a,uint32(l0)+552)=b
*_i32(a,uint32(l0)+536)=b
*_i32(a,uint32(l0)+16)=b
d= *_i32(a,uint32(l0)+544)
if d==128{goto a
}
c=64
b: *_i32(a,uint32(l0)+548)=c
e= *_i32(a,uint32(l0)+540)
if e!=0{goto c
}
d: *_i32(a,uint32(l0)+540)=0
g=Fn20605(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto e
}
return g
a:c=32
goto b
c:Fn18832(m,l0+20,516)
a=m.M
f=m.ExcPending
if f==0{goto d
}
e:return 0
}
func Fn20616(m*base.Module,l0 int32)int32{a:=m.M
var b,f,c,g,h,i,d,e int32
b=Fn18827(m,556,9119859,208)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
e=0
c:return e
a:return 0
b:c=Fn17984(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(b)+8)=c
if c==0{goto d
}
*_i32(a,uint32(b)+544)=256
if l0==0{goto e
}
i= *_i32(a,uint32(l0)+4)
d=i
f: *_i32(a,uint32(b))=d
e=b
goto c
d:Fn18829(m,b,9119859,212)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
e:d=0
goto f
}
func Fn20643(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,j,f,e,g,k,h,i,b,l,n,o,p,q,c int32
if l0==0{goto c
}
d=1
if l1==0{c=d
goto a
}
j= *_i32(a,uint32(l1))
if j==0{c=d
goto a
}
if l1==0{goto b
}
f= *_i32(a,uint32(l1))
if f==0{goto b
}
e=l1
g=f
d:k=Fn37990(m,8570374,g)
a=m.M
if k==0{goto e
}
h=e+20
i= *_i32(a,uint32(h))
if i!=0{e=h
g=i
goto d
}
b:b=0
f:if b==0{c=d
goto a
}
l= *_i32(a,uint32(b)+4)
if l!=5{c=d
goto a
}
n= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(b)+8)
p=Fn20634(m,l0,n,o)
a=m.M
q=m.ExcPending
if q!=0{goto g
}
c=p
a:return c
c:return 0
e:b=e
goto f
g:return 0
}
func Fn20781(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,c,b,d int32
e=l1
c=1600-l2<<1
if uint32(c)<=1351{b=0
base.MemoryFill(m,l0,b,int32(200))
*_i32(a,uint32(l0)+396)=b
*_i32(a,uint32(l0)+376)=b
*_u8(a,uint32(l0)+380)=uint8(e)
d=3
*_i32(a,uint32(l0)+372)=int32(uint32(l2)>>(uint(d)%32))
*_i32(a,uint32(l0)+368)=int32(uint32(c)>>(uint(d)%32))
}else{}
return
}
func Fn20782(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,c,b,d int32
e=l1
c=1600-l2<<1
if uint32(c)<=1351{b=0
base.MemoryFill(m,l0,b,int32(200))
*_i32(a,uint32(l0)+396)=b
*_i32(a,uint32(l0)+376)=b
*_u8(a,uint32(l0)+380)=uint8(e)
d=3
*_i32(a,uint32(l0)+368)=int32(uint32(c)>>(uint(d)%32))
*_i32(a,uint32(l0)+372)=int32(uint32(l3)>>(uint(d)%32))
}else{}
return
}
func Fn20824(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,767)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=31
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+368))=168
*(*int32)(unsafe.Add(b,uint32(a)+372))=c
*(*int32)(unsafe.Add(b,uint32(a)+372))= -1
h= *(*int64)(unsafe.Add(b,_consts[116]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
g= *(*int32)(unsafe.Add(b,_consts[117]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
d=a
}else{d=0
}
return d
}
func Fn20834(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,g,d int32
var h int64
a=Fn18827(m,400,9120309,769)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{f=31
c=0
base.MemoryFill(m,a,c,int32(200))
*(*int32)(unsafe.Add(b,uint32(a)+396))=c
*(*int32)(unsafe.Add(b,uint32(a)+376))=c
*(*uint8)(unsafe.Add(b,uint32(a)+380))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)+368))=136
*(*int32)(unsafe.Add(b,uint32(a)+372))=c
*(*int32)(unsafe.Add(b,uint32(a)+372))= -1
h= *(*int64)(unsafe.Add(b,_consts[116]))
*(*int64)(unsafe.Add(b,uint32(a)+384))=h
g= *(*int32)(unsafe.Add(b,_consts[117]))
*(*int32)(unsafe.Add(b,uint32(a)+392))=g
d=a
}else{d=0
}
return d
}
func Fn20853(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
base.MemoryFill(m,l0+32,int32(0),int32(76))
*_i64(a,uint32(l0)+24)= -5693941571891892659
*_i64(a,uint32(l0)+16)=1599121648331468988
*_i64(a,uint32(l0)+8)= -2699338429197172009
*_i64(a,uint32(l0))=5266030373879420527
return 1
}
func Fn20877(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,e,c,b,f,g,h,i,j,k,l,n,o int32
_,_,_,_=g,i,k,n
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+144)
c= *_i32(a,uint32(e)+12)
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,b,f,int32(400))
g=Fn20783(m,b,l2,32)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i=Fn20783(m,b,l3,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn20783(m,b,l4,c)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn20784(m,b,l5,c)
a=m.M
o=m.ExcPending
if o==0{return 1
}
a:return 0
}
func Fn20885(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,e,c,b,f,g,h,i,j,k int32
_,_,_,_=g,h,i,j
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+144)
c= *_i32(a,uint32(e)+12)
b= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,b,f,int32(112))
g=Fn20708(m,b,l2,22)
a=m.M
h=Fn20708(m,b,l3,c)
a=m.M
i=Fn20708(m,b,l4,c)
a=m.M
*_i32(a,uint32(b)+108)=c
j=Fn20710(m,l5,b)
a=m.M
k=m.ExcPending
if k!=0{return 0
}
return 1
}
func Fn20896(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+136)
Fn18829(m,b,9118904,25)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+160)
Fn17981(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+156)
Fn17981(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+164)
Fn18470(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i64(a,uint32(l0)+156)=0
Fn18832(m,l0,64)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn18829(m,l0,9118904,130)
a=m.M
k=m.ExcPending
if k==0{goto c
}
a:return
}
func Fn20924(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,e,b,f,g,h,i,j,k,l,n,d int32
c=0
e=m.G0
b=e-32
m.G0=b
if l3==c{d=c
goto b
}
f= *_i32(a,uint32(l3)+4)
g= *_i32(a,uint32(l3))
h= *_i32(a,uint32(g)+52)
i=Fn19282(m,f,b,32,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i<=0{d=c
goto b
}
k=Fn20921(m,l0,l1,l2,b,l3)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18832(m,b,32)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
d=k
b:m.G0=b+32
return d
a:return 0
}
func Fn21406(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21407(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,709,8973334)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21409(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21407(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,710,8973116)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21411(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21412(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,716,8973532)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21413(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21412(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,718,8973766)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21415(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21416(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,721,8973598)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21418(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21416(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,722,8973658)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21416(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,723,8973579)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21416(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,724,8973641)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21424(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21470(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,728,8973782)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21426(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21470(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,729,8973618)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21428(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21470(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,730,8973742)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21429(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21430(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,732,8973547)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21432(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21430(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,733,8973132)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21434(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21469(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,736,8973720)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21436(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21469(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,737,8973698)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21438(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn21469(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,738,8973676)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21440(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,742,8973182)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21442(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,743,8973380)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21444(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,744,8973304)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21446(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,745,8973502)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21448(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,746,8973243)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21450(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,747,8973441)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,748,8973151)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21454(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,749,8973349)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,750,8973273)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,751,8973471)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21460(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,752,8973212)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{var c,d,b,e,a,f,g,h,i,j int32
_=i
if l3!=0{goto b
}
a=Fn20062(m,l0,l1)
f=m.ExcPending
if f!=0{goto a
}
if a==0{goto c
}
g=Fn20903(m,a,l2,l4)
h=m.ExcPending
if h!=0{goto a
}
i=Fn17198(m,a)
j=m.ExcPending
if j!=0{goto a
}
return g
b:Fn17928(m)
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120825,753,8973410)
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,57,524550,b,b)
e=m.ExcPending
if e==0{return 0
}
a:return 0
c:return 0
}
func Fn21477(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n int32
b= *_i32(a,uint32(l0)+36)
Fn18829(m,b,9129468,289)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn18147(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+8)
Fn18147(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+20)
Fn17981(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+28)
Fn18831(m,j,k,9129468,293)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn18829(m,l0,9129468,295)
a=m.M
n=m.ExcPending
if n==0{return
}
a:return
}
func Fn21600(m*base.Module,l0 int32)int32{b:=m.M
var c,f,d,a,g,e int32
c=0
if l0==c{d=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
d=f
}
a=Fn18827(m,64,9121190,68)
b=m.M
g=m.ExcPending
if g!=0{return 0
}
if a!=0{*(*int64)(unsafe.Add(b,uint32(a)+48))=1074790400
*(*int64)(unsafe.Add(b,uint32(a)+40))=1
*(*int64)(unsafe.Add(b,uint32(a)+32))=8
*(*int64)(unsafe.Add(b,uint32(a)+24))=1048576
*(*int32)(unsafe.Add(b,uint32(a)))=d
e=a
}else{e=c
}
return e
}
func Fn21731(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,c,d,g int32
var h int64
b=Fn18827(m,12,9126541,126)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto b
}
c:return 0
a:return 0
b:h= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=h
f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=f
c= *_i32(a,uint32(b)+4)
if c==0{goto d
}
d= *_i32(a,uint32(c)+84)
*_i32(a,uint32(c)+84)=d+1
if 0<d{goto e
}
Fn18829(m,b,9126541,132)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto c
d:return b
e:return b
}
func Fn21757(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,c,d,g,e,f,h,i,a int32
b=0
if l1&7==b{a=b
goto a
}
if l0==0{a=b
goto a
}
c=l1&3
d=Fn18180(m,l0,l2)
g=m.ExcPending
if g!=0{goto b
}
e=0
f=base.B2i32(c==0)&base.B2i32(d!=e)
if c==e{a=f
goto a
}
if d==0{a=f
goto a
}
h=Fn18181(m,l0,l2,l1&1)
i=m.ExcPending
if i!=0{goto b
}
a=base.B2i32(h!=0)
a:return a
b:return 0
}
func Fn21783(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,c,d,g,e,f,h,i,a int32
b=0
if l1&7==b{a=b
goto a
}
if l0==0{a=b
goto a
}
c=l1&3
d=Fn18231(m,l0,l2)
g=m.ExcPending
if g!=0{goto b
}
e=0
f=base.B2i32(c==0)&base.B2i32(d!=e)
if c==e{a=f
goto a
}
if d==0{a=f
goto a
}
h=Fn18238(m,l0,l2,l1&1)
i=m.ExcPending
if i!=0{goto b
}
a=base.B2i32(h!=0)
a:return a
b:return 0
}
func Fn21833(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var b,h,c,d,e,f,i,a int32
b=0
if l0==b{a=b
goto a
}
if l1&2!=0{goto c
}
f=1
if l1&f==0{a=f
goto a
}
b:i= *(*int32)(unsafe.Add(g,uint32(l0)+68))
a=base.B2i32(i!=0)
a:return a
c:h=int32(*(*uint8)(unsafe.Add(g,uint32(l0)+8)))
c=1
d=h&c
if l1&c==0{a=d
goto a
}
e=0
if d==e{a=e
goto a
}
goto b
goto b
}
func Fn21923(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,d,f,e,g,h,i,a int32
c=0
if l0==c{a=c
goto a
}
d=l1&3
switch d{case 0:a=1
goto a
default:case 2:goto b
}
e=0
g= *(*int32)(unsafe.Add(b,uint32(l0)+40))
if g==e{a=e
goto a
}
if d!=3{a=1
goto a
}
h=Fn21924(m,l0,1)
b=m.M
i=m.ExcPending
if i!=0{goto c
}
a=h
a:return a
b:f= *(*int32)(unsafe.Add(b,uint32(l0)+32))
return base.B2i32(f!=0)
c:return 0
}
func Fn22071(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,f,g,h,i,d int32
b=Fn18827(m,16,9120041,72)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b!=0{goto b
}
d=0
c:return d
a:return 0
b:c=Fn18029(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+4)=c
if c!=0{*_i32(a,uint32(b))=l0
d=b
goto c
}
Fn18030(m,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn20064(m,b+8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn18829(m,b,9120041,61)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return 0
}
func Fn22186(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c int32
b=Fn18827(m,144,9133386,329)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b==0{return 0
}
c=2147483647
*_i32(a,uint32(l0)+92)=c
*_i64(a,uint32(l0)+84)=9223372034707292159
*_i32(a,uint32(l0)+76)=c
*_i32(a,uint32(l0)+140)=b
*_i32(a,uint32(l0)+68)=65536
return 1
}
func Fn22201(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,c,f,b,g int32
if l1!=0{goto b
}
b=Fn18827(m,8,9132964,57)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b==0{goto c
}
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=l0
return b
b:Fn17928(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn17929(m,9132964,53,8436475)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn17930(m,57,229,c,c)
a=m.M
f=m.ExcPending
if f==0{return 0
}
a:return 0
c:return 0
}
func Fn22218(m*base.Module,l0 int32)int32{a:=m.M
var c,f,e,g,h,i,d,j,b int32
c=1
if l0==0{b=c
goto b
}
f= *_i32(a,uint32(l0)+40)
if f!=0{b=c
goto b
}
e=Fn19029(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+40)=e
if e!=0{b=c
goto b
}
Fn17928(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn17929(m,9129765,289,8854524)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
Fn17930(m,57,180,d,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
b=d
b:return b
a:return 0
}
func Fn22243(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
b= *_i32(a,uint32(l0)+340)
Fn17985(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+336)
Fn17981(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+344)
Fn18829(m,f,9130168,630)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+4)
Fn18829(m,h,9130168,631)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0)+8)
Fn18226(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn18829(m,l0,9130168,633)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
}
func Fn22785(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,d,e,f,b,g,c int32
if 268435456<=uint32(l2){a=l1
d=l2
for{Fn22786(m,l0,a,-2147483648)
e=268435456
f=a+e
b=d-e
if 268435455<uint32(b){a=f
d=b
continue
}
break
break
}
g=f
c=b
}else{g=l1
c=l2
}
if c!=0{Fn22786(m,l0,g,c<<3)
}else{}
return 1
}
func Fn22833(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,g,h,d,i,j,k,e int32
_=g
b=l0+208
f=int32(*_u8(a,uint32(l0)+52))
if f&1!=0{goto a
}
i= *_i32(a,uint32(l0)+12)
j=Fn20178(m,b,l1,i)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j!=0{e=0
goto c
}
d:e=1
c:return e
a:c=0
g=Fn20178(m,b,c,c)
a=m.M
h=m.ExcPending
if h==0{d=16
base.MemoryCopy(m,l1,b- -64,d)
*_i32(a,uint32(l0)+12)=d
goto d
}
b:return 0
}
func Fn22838(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,f,g,c,h,i,j int32
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b)+12)=e
f= *_i32(a,uint32(l0)+116)
g=int32(*_u8(a,uint32(l0)+80))
c=1
h= *_i32(a,uint32(l0)+48)
Fn22759(m,l2,l1,l3,f,l0+32,b+12,int32(uint32(g)>>(uint(c)%32))&c,h)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+108)=j
m.G0=b+16
return 1
}
func Fn22839(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,f,g,c,h,i,j int32
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(b)+12)=e
f= *_i32(a,uint32(l0)+116)
g=int32(*_u8(a,uint32(l0)+80))
c=1
h= *_i32(a,uint32(l0)+48)
Fn22761(m,l2,l1,l3,f,l0+32,int32(uint32(g)>>(uint(c)%32))&c,h)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+108)=j
m.G0=b+16
return 1
}
func Fn23004(m*base.Module,l0 int32,l1 int32)int32{var b,f,c,g,h,i,j,a,d int32
var e int64
b=0
if l1==b{d=b
goto a
}
f=Fn37997(m,l1)
c=f+1
e=base.I64_extend_i32_u(c)
if l0!=0{goto b
}
i=Fn22859(m,e)
j=m.ExcPending
if j!=0{goto c
}
a=i
d:if a==0{d=b
goto a
}
if c!=0{goto e
}
f:d=a
a:return d
b:g=Fn22872(m,l0,e)
h=m.ExcPending
if h==0{a=g
goto d
}
c:return 0
e:base.MemoryCopy(m,a,l1,c)
goto f
}
func Fn23180(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var f,b,g,h,d,i,c,e int32
f=m.G0
b=f-16
m.G0=b
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+8)
d=m.T0[h].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,b+12,4,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
if d==0{c= *_i32(a,uint32(b)+12)
e=8
*_i32(a,uint32(l2))=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(e)%32))^base.I32_rotr(c,e)
}else{}
m.G0=b+16
return d
}
func Fn23181(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var a,c,f,d,g,e int32
a=l0
b:c= *(*int32)(unsafe.Add(b,uint32(a)+32))
if 6<uint32(c){goto a
}
if int32(1)<<(uint(c)%32)&97==0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(a)+20))
if uint32(f)<=uint32(l1){goto a
}
d=Fn22937(m,a,l1,l2,1)
b=m.M
g=m.ExcPending
if g!=0{goto c
}
if d==0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+32))=d
a:e= *(*int32)(unsafe.Add(b,uint32(a)+48))
if e!=0{a=e
goto b
}
return
c:return
}
func Fn23212(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f,g int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+72)
d=int32(*_u8(a,uint32(b)+28))
if d&32!=0{goto c
}
Fn22906(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto d
}
goto b
c:c= *_i32(a,uint32(b)+20)
e= *_i32(a,uint32(c)+144)
*_i32(a,uint32(c)+144)=b
*_i32(a,uint32(b)+16)=e
f= *_i32(a,uint32(c)+128)
*_i32(a,uint32(c)+128)=f-1
return
d:return
}
func Fn23245(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g int32
var h,i int64
a:Fn22918(m,l0)
a=m.M
b=m.ExcPending
if b!=0{goto b
}
c=int32(*_u8(a,uint32(l0)+17))
if c&144!=0{goto a
}
d= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=d
h= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=h
i= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=i
e=int32(*_u8(a,uint32(l1)+17))
if e&32==0{goto c
}
d:return
b:return
c:f=int32(*_u16(a,uint32(l0)+16))
g=f&36863|l2
*_u16(a,uint32(l0)+16)=uint16(g)
goto d
}
func Fn23250(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,i,j,f,b,g,k,h int32
c= *_i32(a,uint32(l0)+36)
d=int32(*_u8(a,uint32(c)))
if 3<=uint32(d){goto a
}
f=d
b:b=0
*_i32(a,uint32(l0)+24)=b
if f==b{h=b
goto c
}
g=b
d:k=1
*_u8(a,uint32(l0)+2)=uint8(k)
h=g
c:return h
a:e=Fn23068(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
if e!=0{goto f
}
j=int32(*_u8(a,uint32(c)))
f=j
goto b
e:return 0
f: *_i32(a,uint32(l0)+24)=0
g=e
goto d
}
func Fn23880(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,e,f,g,h,b int32
var i,d,j int64
c= *_i32(a,uint32(l0)+8)
e=int32(*_i16(a,uint32(c)+16))
if 0<=e{goto b
}
h= *_i32(a,uint32(c)+8)
b=h
c:if b==0{goto a
}
i= *_i64(a,uint32(b)+8)
d=i+1
*_i64(a,uint32(b)+8)=d
j= *_i64(a,uint32(b))
if j!=0{goto a
}
*_i64(a,uint32(b))=d
a:return
b:f=Fn23012(m,l0,24)
a=m.M
g=m.ExcPending
if g==0{b=f
goto c
}
return
}
func Fn23890(m*base.Module,l0 int32){a:=m.M
var c,e,f,g,h,b,d,i,j,k int32
c= *_i32(a,uint32(l0)+8)
e=int32(*_i16(a,uint32(c)+16))
if 0<=e{goto c
}
h= *_i32(a,uint32(c)+8)
b=h
d:if b==0{goto a
}
d= *_i32(a,uint32(b))
if d==0{goto a
}
Fn23002(m,l0,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
j= *_i32(a,uint32(b))
Fn22976(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(b))=0
a:return
c:f=Fn23012(m,l0,8)
a=m.M
g=m.ExcPending
if g==0{b=f
goto d
}
b:return
}
func Fn23892(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,e,f,g,h,b,i,d,j,k int32
c= *_i32(a,uint32(l0)+8)
e=int32(*_i16(a,uint32(c)+16))
if 0<=e{goto b
}
h= *_i32(a,uint32(c)+8)
b=h
c:if b==0{goto a
}
i= *_i32(a,uint32(b)+4)
d=i-1
*_i32(a,uint32(b)+4)=d
if d!=0{goto a
}
j= *_i32(a,uint32(b))
Fn22976(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto d
}
*_i32(a,uint32(b))=0
a:return
b:f=Fn23012(m,l0,8)
a=m.M
g=m.ExcPending
if g==0{b=f
goto c
}
d:return
}
func Fn23894(m*base.Module,l0 int32){a:=m.M
var c,e,f,g,h,b,d,i,j,k int32
c= *_i32(a,uint32(l0)+8)
e=int32(*_i16(a,uint32(c)+16))
if 0<=e{goto c
}
h= *_i32(a,uint32(c)+8)
b=h
d:if b==0{goto a
}
d= *_i32(a,uint32(b)+8)
if d==0{goto a
}
Fn23002(m,l0,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
j= *_i32(a,uint32(b)+8)
Fn22976(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(b)+8)=0
a:return
c:f=Fn23012(m,l0,0)
a=m.M
g=m.ExcPending
if g==0{b=f
goto d
}
b:return
}
func Fn23896(m*base.Module,l0 int32){a:=m.M
var c,e,f,g,h,b,d,i,j,k int32
c= *_i32(a,uint32(l0)+8)
e=int32(*_i16(a,uint32(c)+16))
if 0<=e{goto c
}
h= *_i32(a,uint32(c)+8)
b=h
d:if b==0{goto a
}
d= *_i32(a,uint32(b)+8)
if d==0{goto a
}
Fn23002(m,l0,d)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
j= *_i32(a,uint32(b)+8)
Fn22976(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
*_i32(a,uint32(b)+8)=0
a:return
c:f=Fn23012(m,l0,16)
a=m.M
g=m.ExcPending
if g==0{b=f
goto d
}
b:return
}
func Fn23942(m*base.Module,l0 int32)int32{b:=m.M
var e,a,c,f,d int32
e=m.G0
a=e-16
m.G0=a
c=Fn38022(m,l0+8)
b=m.M
if c!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=l0
Fn22847(m,7,8402368,a)
b=m.M
f=m.ExcPending
if f!=0{goto b
}
d=0
c:m.G0=a+16
return d
a: *(*int64)(unsafe.Add(b,uint32(c)))=base.I64_extend_i32_s(l0)
d=c+8
goto c
b:return 0
}
func Fn23969(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,e,f,g,h,i,c int32
b= *_i32(a,uint32(l2))
d=int32(*_u16(a,uint32(b)+16))
if d&4031!=2561{}else{e=int32(*_u8(a,uint32(b)+19))
if e!=112{}else{f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f)+8)
h= *_i32(a,uint32(b))
i=Fn37990(m,h,8636349)
a=m.M
if i!=0{}else{c= *_i32(a,uint32(b)+8)
if c==0{}else{*_i32(a,uint32(c))=g
}
}
}
}
return
}
func Fn24009(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h int32
var i,j,k,b int64
c= *_i32(a,uint32(l0)+24)
if c==3{b=0
goto a
}
d= *_i32(a,uint32(l0)+56)
if d!=0{goto b
}
if 5<=c{goto c
}
g= *_i32(a,uint32(l0)+52)
h= *_i32(a,uint32(g)+8)
k= *_i64(a,uint32(h)+24)
b=k
a: *_i64(a,uint32(l1))=b
return 0
b:i= *_i64(a,uint32(d)+8)
b=i
goto a
c:e= *_i32(a,uint32(l0)+48)
j=Fn22902(m,e,0)
a=m.M
f=m.ExcPending
if f==0{b=j
goto a
}
return 0
}
func Fn24073(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var e,f,g,b,h,c,i,j,k,d,l int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l1)+40)
h= *_i32(a,uint32(b)+16)
c=m.T0[h].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,b,l2,l3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if c==0{goto c
}
*_i32(a,uint32(l1)+8)=0
d=c
d:l=m.G0
m.G0=l+32
return d
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:j=Fn24081(m,l0,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
d=j
goto d
}
func Fn24304(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var e,a,c,f,g,d int32
e=m.G0
a=e-16
m.G0=a
if l1!=0{goto a
}
c=0
b:if c==0{goto c
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
f=Fn24289(m,l2,l3,16105,a+8,l4)
b=m.M
g=m.ExcPending
if g!=0{goto d
}
d=f
e:m.G0=a+16
return d
a:c=l0
goto b
c: *(*int32)(unsafe.Add(b,uint32(l4)))=0
d=43
goto e
d:return 0
}
func Fn24305(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
*_i32(a,uint32(l3))=0
c=56
c:l=m.G0
m.G0=l+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+36)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b,g,l1,l2,l3)
a=m.M
k=m.ExcPending
if k==0{c=j
goto c
}
return 0
}
func Fn24307(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,c,l int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
*_i32(a,uint32(l3))=0
c=55
c:l=m.G0
m.G0=l+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h)+32)
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,b,g,l1,l2,0,l3)
a=m.M
k=m.ExcPending
if k==0{c=j
goto c
}
return 0
}
func Fn24320(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,g,d,i,e,f,h,a int32
b=0
if l0==b{a=b
goto a
}
if 1<uint32(l1){a=b
goto a
}
g= *(*int32)(unsafe.Add(c,uint32(l0+l1<<2)+192))
if g==0{a=b
goto a
}
d=g
b:i= *(*int32)(unsafe.Add(c,uint32(d)))
e= *(*int32)(unsafe.Add(c,uint32(i)+4))
f=base.B2i32(e&10==2)
if e&10==2{a=f
goto a
}
if e&1!=0{a=f
goto a
}
h= *(*int32)(unsafe.Add(c,uint32(d)+4))
if h!=0{d=h
goto b
}
a=f
a:return a
}
func Fn24322(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,f,g,h,i,c int32
d=m.G0
b=d-16
m.G0=b
if l0==0{goto a
}
*_i32(a,uint32(b)+12)=0
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+52)
g=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,8,b+12,l3)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
i= *_i32(a,uint32(b)+12)
*_u8(a,uint32(l2))=uint8(base.B2i32(i!=0))
c=g
c:m.G0=b+16
return c
a:c=48
goto c
b:return 0
}
func Fn24334(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,f,g,a,h,i,j,k,l,c,d int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
a=g-16
m.G0=a
if l0!=0{goto b
}
d= -1
c:m.G0=a+16
return d
a:base.Wasm_trap_unreachable()
for{}
b:h= *(*int32)(unsafe.Add(b,uint32(l0)))
i= *(*int32)(unsafe.Add(b,uint32(h)+52))
j=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,3,0,a+12)
b=m.M
k=m.ExcPending
if k!=0{goto d
}
l= *(*int32)(unsafe.Add(b,uint32(a)+12))
if j!=0{goto e
}
c=l
f:d=c
goto c
d:return 0
e:c= -1
goto f
}
func Fn24341(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,e,f,d int32
if uint32(l1)<=1{goto b
}
d=43
c:return d
b:if l0==0{goto a
}
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
c= *_i32(a,uint32(b+l1<<2)+208)
if c==0{goto a
}
e=m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,l5)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
return e
a: *_i32(a,uint32(l5))=0
d=2
goto c
d:return 0
}
func Fn24401(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,b,e,c,j,f,g,d,k int32
if l0==0{goto a
}
switch l1{case 0:goto d
case 1:goto e
case 2:goto f
default:}
a:return
f:b=0
if l0==b{d=b
goto b
}
e= *_i32(a,uint32(l0)+192)
if e==0{d=b
goto b
}
c=e
g:j= *_i32(a,uint32(c))
f= *_i32(a,uint32(j)+4)
if f&7==0{goto h
}
c:d=int32(uint32(f&4)>>2)
b:if d!=0{goto a
}
k= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(l0)+440)=k|4
goto a
e:i= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(l0)+440)=i|4
return
d:h= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(l0)+440)=h& -5
return
h:g= *_i32(a,uint32(c)+4)
if g!=0{c=g
goto g
}
goto c
goto c
}
func Fn24453(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,i,b,j,k,e,c,l,n,o,p,d,q int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
i= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(i))
if b==0{goto c
}
j= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(b)+12)
e=base.B2i32(uint32(k)<=uint32(j))
d:if e==0{goto e
}
c= *_i32(a,uint32(l0)+4)
if c==0{goto f
}
l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+28)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
p=m.ExcPending
if p!=0{goto g
}
d=o
a:q=m.G0
m.G0=q+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:e=1
goto d
e:d=1
goto a
f:d=0
goto a
g:return 0
}
func Fn24469(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var h,a,c,i,d,j,e,f,g int32
h=m.G0
a=h-16
m.G0=a
c= *(*int32)(unsafe.Add(b,uint32(l5)+8))
i= *(*int32)(unsafe.Add(b,uint32(c)+148))
if i==l2{goto a
}
g= -902
b:m.G0=a+16
return g
a:d=Fn24281(m,c+80,l3,l4,a+12)
b=m.M
j=m.ExcPending
if j!=0{goto c
}
if d!=0{goto d
}
e=0
e:if d!=81{goto f
}
f=0
g:g=f
goto b
c:return 0
d:e= -902
goto e
f:f=e
goto g
}
func Fn24590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{d:=m.M
var e,f,a,b,g,h,i,c int32
e=0
f=m.G0
a=f-16
m.G0=a
*(*uint8)(unsafe.Add(d,uint32(a)+11))=uint8(e)
b=Fn24591(m,l0,l1,l2,a+11,e,a+12)
d=m.M
g=m.ExcPending
if g!=0{goto a
}
if l3==0{c=b
goto b
}
if b!=0{c=b
goto b
}
h=Fn25019(m,l0,129,a+11,0)
d=m.M
i=m.ExcPending
if i!=0{goto a
}
c=h
b:m.G0=a+16
return c
a:return 0
}
func Fn24597(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+56)
c= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[c].(func(*base.Module,int32))(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+60)
f= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+64)
i= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[i].(func(*base.Module,int32))(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn24504(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn24504(m,l0+28)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[n].(func(*base.Module,int32))(m,l0)
a=m.M
o=m.ExcPending
if o==0{goto c
}
a:return
}
func Fn24646(m*base.Module,l0 int32){a:=m.M
var c,f,b,d,g,h,i,j,e,k,l,n,o int32
c=0
f= *_i32(a,uint32(l0)+116)
if f!=0{goto b
}
c:l= *_i32(a,uint32(l0)+112)
n= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i64(a,uint32(l0)+112)=0
return
b:b=c
d=c
d:g= *_i32(a,uint32(l0)+112)
h= *_i32(a,uint32(g+b))
i= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[i].(func(*base.Module,int32))(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=d+1
k= *_i32(a,uint32(l0)+116)
if uint32(e)<uint32(k){b=b+4
d=e
goto d
}
goto c
a:return
}
func Fn24664(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0))
if b==0{goto a
}
*_i32(a,uint32(l0))=0
c= *_i32(a,uint32(b)+20)
if c!=0{goto c
}
d:e= *_i32(a,uint32(b)+28)
Fn25406(m,b,e+36)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
a:return
c:d=c-1
*_i32(a,uint32(b)+20)=d
if d!=0{goto a
}
goto d
b:return
}
func Fn24688(m*base.Module,l0 int32,l1 int64,l2 int32)int32{c:=m.M
var d,e,b int32
var f,a,g int64
switch l2-1{case 0:d=80
goto a
case 1:goto c
default:a=l1
}
d:e=1
if a<0{b=e
goto b
}
g= *(*int64)(unsafe.Add(c,uint32(l0)+64))
if g<a{b=e
goto b
}
*(*int64)(unsafe.Add(c,uint32(l0)+80))=a
b=0
b:return b
a:f= *(*int64)(unsafe.Add(c,uint32(l0+d)))
a=f+l1
goto d
c:d=64
goto a
}
func Fn24689(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var d,e,f int64
var c,g,a int32
d= *(*int64)(unsafe.Add(b,uint32(l3)+64))
e= *(*int64)(unsafe.Add(b,uint32(l3)+80))
c=base.I32_wrap_i64(d-e)
if l2==0{return-2
}
if c==0{return 0
}
g= *(*int32)(unsafe.Add(b,uint32(l3)+16))
f= *(*int64)(unsafe.Add(b,uint32(l3)+80))
if uint32(c)<uint32(l2){a=c
}else{a=l2
}
if a!=0{base.MemoryCopy(m,l0,g+base.I32_wrap_i64(f),a)
}else{}
return a
}
func Fn24690(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var b,f,c,g,d,h,i,e int32
b= *_i32(a,uint32(l0)+36)
if l1!=0{goto b
}
if l2!=0{goto b
}
if b!=0{d=b
goto a
}
return 0
a:h=Fn37947(m,d,l1,l2)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
if h!=0{goto d
}
e=0
e:return e
b:if b!=0{d=b
goto a
}
f= *_i32(a,uint32(l0)+16)
c=Fn37934(m,f,9137603)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
*_i32(a,uint32(l0)+36)=c
if c!=0{d=c
goto a
}
return 1
c:return 0
d:e=2
goto e
}
func Fn24691(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
_=f
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+36)
if b!=0{goto b
}
c:h= *_i32(a,uint32(l0)+16)
i= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[i].(func(*base.Module,int32))(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
*_i32(a,uint32(l0)+16)=0
k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:f=Fn37923(m,b)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(l0)+36)=0
goto c
}
d:return
}
func Fn24697(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,d int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+12)
if b&1!=0{goto b
}
c: *_i32(a,uint32(l0)+44)=l1
return 0
a:return 43
b:c= *_i32(a,uint32(l0)+44)
if l1!=c{goto d
}
d=b
e: *_i32(a,uint32(l0)+12)=d& -2
goto c
d:Fn25070(m,c)
a=m.M
e=m.ExcPending
if e==0{f= *_i32(a,uint32(l0)+12)
d=f
goto e
}
return 0
}
func Fn24726(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,e,a,f,g,h,i,j,k,d int32
_=f
c=0
e=m.G0
a=e-16
m.G0=a
*(*uint8)(unsafe.Add(b,uint32(a)+12))=uint8(c)
*(*int32)(unsafe.Add(b,uint32(a)+8))=l0
f=Fn24723(m,a+8,16282,l1,l2)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+12)))
if h!=0{goto b
}
d=c
c:m.G0=a+16
return d
a:return 0
b:i= *(*int32)(unsafe.Add(b,uint32(a)+8))
Fn25153(m,i)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
k=int32(*(*int8)(unsafe.Add(b,uint32(a)+12)))
d=k
goto c
}
func Fn24727(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var g,h,a,c,i,d,j,e,f int32
g=l0
h=m.G0
a=h-16
m.G0=a
*(*uint8)(unsafe.Add(b,uint32(a)+15))=uint8(g)
c=1
i= *(*int32)(unsafe.Add(b,uint32(l1)))
d=Fn25394(m,i,a+15,c)
b=m.M
j=m.ExcPending
if j!=0{return 0
}
if d==0{f=0
}else{if d==100{e=2
}else{e=1
}
*(*uint8)(unsafe.Add(b,uint32(l1)+4))=uint8(e)
f=c
}
m.G0=a+16
return f
}
func Fn24806(m*base.Module,l0 int32){a:=m.M
var b int64
var c,d int32
b=0
*_i64(a,uint32(l0)+1128)=b
*_i64(a,uint32(l0)+1240)=b
*_i64(a,uint32(l0)+1136)=b
*_i64(a,uint32(l0)+1232)=b
*_i32(a,uint32(l0)+1560)=0
*_i64(a,uint32(l0)+1584)=b
*_i64(a,uint32(l0)+1336)=b
*_i64(a,uint32(l0)+1592)=b
c=int32(*_u8(a,uint32(l0)+1564))
d=c&249
*_u8(a,uint32(l0)+1564)=uint8(d)
return
}
func Fn24820(m*base.Module,l0 int32,l1 int32,l2 int32)int64{a:=m.M
var c,l,b,n,o,p,q,r,g,d,h,i int32
var s,t,j,u,v,e,w,x,f,y,z,k int64
_=q
if l1==0{goto c
}
d=l1
d:switch l2-1{case 0:h=1360
goto a
case 1:goto e
default:k=0
}
f:return k
c:c=l0+1096
l=m.G0
b=l-32
m.G0=b
n=Fn37733(m,26781864,b+16)
a=m.M
if n==0{goto g
}
q=Fn37732(m,b)
a=m.M
t= *_i64(a,uint32(b))
r= *_i32(a,uint32(b)+8)
j=t
g=r
h: *_i32(a,uint32(c)+8)=g
*_i64(a,uint32(c))=j
m.G0=b+32
d=c
goto d
g:s= *_i64(a,uint32(b)+16)
o= *_i32(a,uint32(b)+24)
p=base.I32_div_s(o,int32(1000))
j=s
g=p
goto h
a:i=l0+1112
u= *_i64(a,uint32(d))
v= *_i64(a,uint32(i))
e=u-v
if 9223372036853<e{goto i
}
if e< -9223372036853{goto j
}
w=int64(*_i32(a,uint32(d)+8))
x=int64(*_i32(a,uint32(i)+8))
f=w+e*1000000-x
b:y= *_i64(a,uint32(l0+h))
z=base.I64_div_s(f-y,int64(1000))
k=z
goto f
e:h=1368
goto a
i:f=9223372036854775807
goto b
j:f=int64(-9223372036854775807-1)
goto b
}
func Fn24831(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g,h int32
var i,j int64
d=0
*_i32(a,uint32(l0))=d
i= *_i64(a,uint32(l1))
*_i64(a,uint32(l0)+16)=i
j= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+24)=j
e=int32(*_u8(a,uint32(l0)+80))
f=e|2
*_u8(a,uint32(l0)+80)=uint8(f)
b=l0+32
*_i32(a,uint32(b)+12)=65536
*_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b))=0
c=l0+48
*_i32(a,uint32(c)+12)=65536
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
g=int32(*_u8(a,uint32(l0)+80))
h=g|1
*_u8(a,uint32(l0)+80)=uint8(h)
return
}
func Fn24893(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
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
Fn25153(m,l2+108)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l2)+124)
h= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[h].(func(*base.Module,int32))(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l2)+124)=0
j= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[j].(func(*base.Module,int32))(m,l2)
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
func Fn24929(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+8)
m.T0[g].(func(*base.Module,int32,int32))(m,l1,e)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+4)
j= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[j].(func(*base.Module,int32))(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[l].(func(*base.Module,int32))(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn24964(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var c,i,j,k,d,l,n,e,f,o,g,p,b int64
var q,h int32
c=0
q=int32(*_u8(a,uint32(l0)+72))
if q&1!=0{b=c
}else{i= *_i64(a,uint32(l0)+16)
if i==0{b=c
}else{h=l0+56
j= *_i64(a,uint32(l1))
k= *_i64(a,uint32(h))
d=j-k
if 9223372036853<d{e=9223372036854775807
}else{if d< -9223372036853{e=int64(-9223372036854775807-1)
}else{l=int64(*_i32(a,uint32(l1)+8))
n=int64(*_i32(a,uint32(h)+8))
e=l+d*1000000-n
}
}
f= *_i64(a,uint32(l0)+32)
o= *_i64(a,uint32(l0)+48)
g=e+o
if f<=g{b=c
}else{p=base.I64_div_u_s(f-g+999,int64(1000))
b=p
}
}
}
return b
}
func Fn24974(m*base.Module,l0 int32)int32{a:=m.M
var d,g,h,e,i,j,c,k,l,f,n,o,b int32
d=0
g=int32(*_u8(a,uint32(l0)+277))
if g&2!=0{b=d
goto a
}
h=int32(*_u8(a,uint32(l0+1152)+72))
if h&1!=0{b=d
goto a
}
e=1
i=int32(*_u8(a,uint32(l0)+199))
if i&2!=0{b=e
goto a
}
j=int32(*_u8(a,uint32(l0)+279))
if j&4!=0{goto b
}
c:n=Fn25144(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto d
}
b=n
a:return b
b:c= *_i32(a,uint32(l0+212))
if c==0{goto e
}
k= *_i32(a,uint32(c)+8)
l= *_i32(a,uint32(c)+12)
f=base.B2i32(uint32(l)<=uint32(k))
f:if f==0{b=e
goto a
}
goto c
e:f=1
goto f
d:return 0
}
func Fn24981(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g int32
c= *_i32(a,uint32(l0)+16)
b=Fn25192(m,c,8746218)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b==0{return 2
}
e= *_i32(a,uint32(l0)+2144)
if e==0{*_i32(a,uint32(l0)+2144)=1
}else{}
f= *_i32(a,uint32(l0)+2148)
if f==0{*_i32(a,uint32(l0)+2148)=1
}else{}
g=1
*_u8(a,uint32(l1))=uint8(g)
*_i32(a,uint32(b)+16)= -1
return 0
}
func Fn24992(m*base.Module,l0 int32){a:=m.M
var b,h,i,c,e,f,g,d,j int32
b=0
*_i32(a,uint32(l0)+8)=b
h= *_i32(a,uint32(l0)+12)
if h!=0{i= *_i32(a,uint32(l0))
c=i
e=b
for{*_i32(a,uint32(c))= -1
f=e+1
g= *_i32(a,uint32(l0)+12)
if uint32(f)<uint32(g){c=c+4
e=f
continue
}
break
break
}
d=g
}else{d=b
}
if d!=0{j= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,j,int32(0),d)
}else{}
return
}
func Fn24999(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,h,b,c,i,e,j,k,f,g int32
d= *_i32(a,uint32(l0)+8)
if d!=0{goto b
}
c:g=0
d:return g
b:h= *_i32(a,uint32(l0))
b=h
c=0
e:i= *_i32(a,uint32(b))
if l1==i{goto f
}
a:f=c+1
if d!=f{b=b+4
c=f
goto e
}
goto c
f:e=1
j= *_i32(a,uint32(l0)+4)
k=int32(*_u8(a,uint32(j+c)))
if k&e!=0{g=e
goto d
}
goto a
goto a
}
func Fn25000(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,f,b,c,g,h,i,e int32
d= *_i32(a,uint32(l0)+8)
if d!=0{goto b
}
a:return 0
b:f= *_i32(a,uint32(l0))
b=f
c=0
c:g= *_i32(a,uint32(b))
if g!=l1{goto d
}
h= *_i32(a,uint32(l0)+4)
i=int32(*_u8(a,uint32(h+c)))
if i&2!=0{return 1
}
d:e=c+1
if d!=e{b=b+4
c=e
goto c
}
goto a
goto a
}
func Fn25027(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
b=0
*_u8(a,uint32(l5))=uint8(b)
*_i32(a,uint32(l4))=b
if l1==b{goto b
}
g= *_i32(a,uint32(l1))
h= *_i32(a,uint32(g)+8)
i=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,l5)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
c=i
d:k=m.G0
m.G0=k+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:c=26
goto d
c:return 0
}
func Fn25056(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var f,b,k,d,g,h,i,c,j,l,e int32
f=26
b= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(b)+24)
if k!=0{e=f
goto a
}
d= -1
if 0<=l2{goto b
}
i=0
c:c=i
d:if c!=0{goto e
}
f:e=0
a:return e
b:if 4294967295<uint64(l2){goto g
}
g=base.I32_wrap_i64(l2)
if uint32(g)<uint32(d){goto h
}
h=d
i:i=h
goto c
g:c=d
goto d
h:h=g
goto i
e:j= *_i32(a,uint32(b)+20)
if uint32(j)<uint32(c){e=f
goto a
}
*_i32(a,uint32(b)+20)=j-c
l= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=l+c
goto f
}
func Fn25067(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,d,c,e,f int32
g= *(*int32)(unsafe.Add(a,_consts[119]))
b=m.T0[g].(func(*base.Module,int32)int32)(m,8)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto b
}
f=0
c:return f
a:return 0
b: *_i32(a,uint32(b))=l1
d=0
*_i32(a,uint32(b)+4)=d
if l0==d{goto d
}
c=l0
e:e= *_i32(a,uint32(c)+4)
if e!=0{c=e
goto e
}
*_i32(a,uint32(c)+4)=b
f=l0
goto c
d:return b
}
func Fn25145(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,h,b,i,e,c,f,d int32
var j int64
g= *_i32(a,uint32(l0)+16)
h=int32(*_i8(a,uint32(g)+457))
b=Fn24341(m,l0,h,l1,l2,l3,l4)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if b!=0{goto c
}
c=0
f= *_i32(a,uint32(l4))
if f==c{d=c
goto a
}
j= *_i64(a,uint32(l0)+2296)
*_i64(a,uint32(l0)+2296)=j+base.I64_extend_i32_u(f)
d=c
a:return d
b:return 0
c:if b!=81{d=b
goto a
}
e=0
*_i32(a,uint32(l4))=e
return e
}
func Fn25172(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,e,b,f,g,c int32
var h int64
a=0
if l0==a{c=a
goto a
}
e=l1& -256
b=l0
b:f= *(*int32)(unsafe.Add(d,uint32(b)+40))
if e!=f{goto c
}
h= *(*int64)(unsafe.Add(d,uint32(b+int32(uint32(l1)>>3)&24)+8))
c=base.I32_wrap_i64(int64(uint64(h)>>(uint(base.I64_extend_i32_u(l1))%64)))&1
a:return c
c:if uint32(e)<uint32(f){c=a
goto a
}
g= *(*int32)(unsafe.Add(d,uint32(b)))
if g!=0{b=g
goto b
}
c=a
goto a
}
func Fn25223(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,d,e,f,g,h,i,j,k,l,b,c int32
a=Fn17984(m)
d=m.ExcPending
if d!=0{goto a
}
if a==0{goto b
}
e=Fn17991(m,a,24236668)
f=m.ExcPending
if f!=0{goto a
}
if e==0{goto c
}
h=Fn17992(m,a,l1,l2)
i=m.ExcPending
if i!=0{goto a
}
j=Fn17994(m,a,l0,0)
k=m.ExcPending
if k!=0{goto a
}
Fn17985(m,a)
l=m.ExcPending
if l!=0{goto a
}
if j!=0{goto d
}
b=43
e:if h!=0{goto f
}
c=43
g:return c
a:return 0
b:return 27
c:Fn17985(m,a)
g=m.ExcPending
if g!=0{goto a
}
return 2
d:b=0
goto e
f:c=b
goto g
}
func Fn25243(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,h,b,c,d,i,j int64
var k,e,l,n,o,p int32
f= *_i64(a,uint32(l1)+8)
if f!=0{goto b
}
k= *_i32(a,uint32(l1)+16)
if k==0{return 0
}
b:e=l1+8
g= *_i64(a,uint32(l0))
h= *_i64(a,uint32(e))
b=g-h
if 9223372036854774<b{goto c
}
if b< -9223372036854774{goto d
}
l= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(e)+8)
o=base.I32_div_s(l-n,int32(1000))
c=base.I64_extend_i32_s(o)+b*1000
a:p= *_i32(a,uint32(l1))
d=c<<(uint(base.I64_extend_i32_u(base.B2i32(p==0)))%64)
i= *_i64(a,uint32(l0)+24)
if i<=d{goto e
}
j= *_i64(a,uint32(l0)+16)
if j<d{goto f
}
g:return 0
c:c=9223372036854775807
goto a
d:c=int64(-9223372036854775807-1)
goto a
e:return 1
f: *_i64(a,uint32(l0)+16)=d
goto g
}
func Fn25251(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,b,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
f= *_i32(a,uint32(l0)+28)
b=f-1
*_i32(a,uint32(l0)+28)=b
if b==0{goto b
}
c:k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0))
Fn24373(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto d
}
i= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[i].(func(*base.Module,int32))(m,l0)
a=m.M
j=m.ExcPending
if j==0{goto c
}
d:return
}
func Fn25274(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l2)+4)
if b!=0{goto c
}
d:g= *_i32(a,uint32(l2))
h= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[h].(func(*base.Module,int32))(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[j].(func(*base.Module,int32))(m,l2)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:Fn19852(m,b)
a=m.M
f=m.ExcPending
if f==0{goto d
}
a:return
}
func Fn25294(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+40)
switch l1-2{case 0:goto a
default:case 6:goto b
case 7:goto c
case 9,10:b=1
goto d
}
b=0
d:return b
a:e= *_i32(a,uint32(c)+8)
f=int32(*_u8(a,uint32(e)+124))
return f&1
c: *_i32(a,uint32(l0)+24)=l2
return 1
b:d= *_i32(a,uint32(l0)+24)
return d
}
func Fn25300(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,d,e,f,g,h,i,b,j,k,c,l int32
a=Fn17984(m)
d=m.ExcPending
if d!=0{goto a
}
if a==0{goto c
}
e=Fn17991(m,a,24236444)
f=m.ExcPending
if f!=0{goto a
}
if e==0{goto d
}
h=Fn17992(m,a,l0,l1)
i=m.ExcPending
if i!=0{goto a
}
if h!=0{goto e
}
b:c=43
f:Fn17985(m,a)
l=m.ExcPending
if l==0{return c
}
a:return 0
c:return 27
d:Fn17985(m,a)
g=m.ExcPending
if g!=0{goto a
}
return 2
e:b=0
j=Fn17994(m,a,l2,b)
k=m.ExcPending
if k!=0{goto a
}
if j!=0{c=b
goto f
}
goto b
goto b
}
func Fn25377(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
_=h
b=Fn25192(m,l1,8746260)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn24524(m,l0,8398643)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto c
}
f= *_i32(a,uint32(b)+52)
if f!=0{goto d
}
b:j=Fn25378(m,b,l0,1)
a=m.M
k=m.ExcPending
if k==0{return j
}
a:return 0
c:return 0
d:Fn25384(m,l0,b,57)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn25366(m,l0,b,d,1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn25532(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,l,n,o,p,q,g,r,h,i,c,d,e,j,s int32
var t,u,v,k int32
b=l1
f=3
c:l= *_i32(a,uint32(b))
switch l-2{case 0:goto d
default:case 2:goto e
case 3:goto f
case 6:goto g
case 7:goto h
}
a:h=f-1
if h!=0{b=b+8
f=h
goto c
}
i=1
i:c=i
b:if c==0{goto j
}
d=l0
e=l1
j=3
k:s=int32(*_u16(a,uint32(e)))
t=Fn2321(m,s)
a=m.M
*_u16(a,uint32(d))=uint16(t)
u= *_i32(a,uint32(e+4))
v=Fn2322(m,u)
a=m.M
*_i32(a,uint32(d+2))=v
k=j-1
if k!=0{d=d+6
e=e+8
j=k
goto k
}
return 18
e:g=0
r= *_i32(a,uint32(b+4))
if r<g{i=g
goto i
}
goto a
h:q= *_i32(a,uint32(b+4))
if uint32(q)<=1{goto a
}
c=0
goto b
g:p= *_i32(a,uint32(b+4))
if uint32(p)<2{goto a
}
c=0
goto b
f:o= *_i32(a,uint32(b+4))
if 4278206464<=uint32(o-16777216){goto a
}
c=0
goto b
d:n= *_i32(a,uint32(b+4))
if uint32(n)<2{goto a
}
c=0
goto b
j:return-501
}
func Fn25574(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
b=Fn25565(m,l2,l1+24)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b==0{return-901
}
*_i32(a,uint32(l0))=b
*_i64(a,uint32(b)+16)=1
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=b+24
d= *_i32(a,uint32(l2))
e= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=d
return 0
}
func Fn25635(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,c,h,d,e int32
switch l1-1{case 0:goto a
case 1:goto b
case 2:goto c
default:e=0
}
d:return e
c:h= *_i32(a,uint32(l0)+196)
if h!=0{goto e
}
d=0
f:e=d
goto d
b:g= *_i32(a,uint32(l0)+160)
if g!=0{goto g
}
c=0
h:return c
a:f= *_i32(a,uint32(l0)+136)
if f!=0{goto i
}
b=0
j:return b
i:b=l0+120
goto j
g:c=l0+140
goto h
e:d=l0+164
goto f
}
func Fn25715(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{e:=m.M
var c,f,d,b,a int32
c=Fn14031(m,l0,l1,l2,l3)
e=m.M
f=m.ExcPending
if f!=0{goto b
}
if 0<=c{a=c
goto a
}
d= -6
b= *(*int32)(unsafe.Add(e,_consts[100]))
switch b-27{case 0,17:a=d
goto a
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16:goto c
default:}
if b==6{a=d
goto a
}
c:a=0-b
a:return a
b:return 0
}
func Fn25720(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,b,e,c,f int32
d= *_i32(a,uint32(l0))
b=8
*_i32(a,uint32(d))=int32(uint32((l2^base.I32_rotr(l2,int32(16)))&-16711936)>>(uint(b)%32))^base.I32_rotr(l2,b)
e= *_i32(a,uint32(l0))
c=e+4
*_i32(a,uint32(l0))=c
if l2!=0{if l2!=0{base.MemoryCopy(m,c,l1,l2)
}else{}
f= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=f+l2
}else{}
return
}
func Fn25780(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,c,d,h,e,i,b,j,f int32
g=l2
c=l3
d=l4
h= *_i32(a,uint32(l0)+36)
e=d<<2
i= *_i32(a,uint32(l0)+28)
b=m.T0[i].(func(*base.Module,int32,int32)int32)(m,h,e*(c+377))
a=m.M
j=m.ExcPending
if j!=0{return 0
}
*_u16(a,uint32(l1)+12)=uint16(d)
*_u16(a,uint32(l1)+10)=uint16(c)
*_u16(a,uint32(l1)+8)=uint16(g)
*_i32(a,uint32(l1))=b
if b!=0{f=b+e
}else{f=0
}
*_i32(a,uint32(l1)+4)=f
return base.B2i32(b!=0)
}
func Fn25801(m*base.Module,l0 int32,l1 int32)int32{var a float64
if l0==0{goto a
}
if l1==0{goto a
}
a=base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15),base.F64_convert_i32_s(l0)),base.F64_convert_i32_s(l1)),float64(0.5)))
if base.F64_le(a,float64(2.147483647e+09))==0{goto a
}
if base.F64_ge(a,float64(-2.147483648e+09))!=0{return base.I32_trunc_sat_f64_s(a)
}
a:return 0
}
func Fn25928(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,e,d,f,g,h,b int32
a=0
if l1!=0{goto b
}
c:h= *(*int32)(unsafe.Add(c,uint32(l0)))
b=h
a:return b
b:if uint32(l1)<=2{goto d
}
if l1!=3{b=a
goto a
}
g= *(*int32)(unsafe.Add(c,uint32(l0)+52))
if g==0{b=a
goto a
}
goto c
d:e= *(*int32)(unsafe.Add(c,uint32(l0)+12))
switch e-2{case 0,1:goto e
case 2:b=a
goto a
default:d=a
}
f:f= *(*int32)(unsafe.Add(c,uint32(l0)))
return int32(uint32(d+f)>>(uint(d)%32))
e:d=1
goto f
}
func Fn25929(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,e,d,f,g,h,b int32
a=0
if l1!=0{goto b
}
c:h= *(*int32)(unsafe.Add(c,uint32(l0)+4))
b=h
a:return b
b:if uint32(l1)<=2{goto d
}
if l1!=3{b=a
goto a
}
g= *(*int32)(unsafe.Add(c,uint32(l0)+52))
if g==0{b=a
goto a
}
goto c
d:e= *(*int32)(unsafe.Add(c,uint32(l0)+12))
switch e-3{case 0:goto e
case 1:b=a
goto a
default:d=a
}
f:f= *(*int32)(unsafe.Add(c,uint32(l0)+4))
return int32(uint32(d+f)>>(uint(d)%32))
e:d=1
goto f
}
func Fn26089(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,b,j,k,e,d,l,f,g,n,c,h,o int32
i=m.G0
b=i-16
m.G0=b
if l2==0{e=8659884
}else{j= *_i32(a,uint32(l2)+8)
k=Fn26091(m,j)
a=m.M
e=k
}
d=0
if l2==d{c=d
}else{l= *_i32(a,uint32(l2)+8)
if l==0{c=d
}else{f= *_i32(a,uint32(l2)+24)
if f!=0{g=f
}else{g=l2+12
}
n= *_i32(a,uint32(g))
c=n
}
}
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=l1
if c!=0{h=c
}else{h=8797191
}
*_i32(a,uint32(b)+8)=h
Fn25952(m,l0,8623177,b)
a=m.M
o=m.ExcPending
if o!=0{return
}
m.G0=b+16
return
}
func Fn26099(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,f,d,g,h int32
e=m.G0
b=e-16
m.G0=b
c= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l1)+4)
if f==0{goto a
}
*_i32(a,uint32(b))=l1+8
Fn26098(m,l0,c,8635152,b)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
c:m.G0=b+16
return
a:d=0
Fn26098(m,l0,c,d,d)
a=m.M
g=m.ExcPending
if g==0{goto c
}
b:return
}
func Fn26128(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){var e,f,a,g,b,c,d int32
e=0
if e<l5{f=l5
}else{f=e
}
a=1
g=l4<<(uint(a)%32)
b=l0
c=l2
d=f
for{if d!=0{if g!=0{base.MemoryCopy(m,c,b,g)
}else{}
b=b+l1<<(uint(a)%32)
c=c+l3<<(uint(a)%32)
d=d-1
continue
}
break
break
}
return
}
func Fn26195(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n int32
b= *_i32(a,uint32(l2))
c= *_i32(a,uint32(b)+20)
d= *_i32(a,uint32(l2)+16)
e= *_i32(a,uint32(l2)+4)
f= *_i32(a,uint32(l2)+8)
g= *_i32(a,uint32(l2)+20)
h= *_i32(a,uint32(l2)+24)
i= *_i32(a,uint32(l2)+28)
j= *_i32(a,uint32(l2)+36)
k= *_i32(a,uint32(l2)+32)
l= *_i32(a,uint32(l2)+40)
n= *_i32(a,uint32(b)+40)
Fn26193(m,l0,c+l1<<6,b+24,l4,d,e,f,g,h,i,j,k,l,l3,n,l5)
a=m.M
return
}
func Fn26227(m*base.Module,l0 int64,l1 int32,l2 int32)int32{var e,a,f,b,c,d,g int64
e=1
a=base.I64_extend_i32_u(l2)
f=e<<(uint(a)%64)>>(uint(e)%64)
b=l0*base.I64_extend_i32_s(l1)
if b<0{c=0-(f-b)>>(uint(a)%64)
}else{c=(b+f)>>(uint(a)%64)
}
if c<= -8191{d= -8191
}else{d=c
}
if 8191<=d{g=8191
}else{g=d
}
return base.I32_wrap_i64(g)
}
func Fn26437(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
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
b=b+l1<<1
c=c-1
continue
}
break
break
}
return
}
func Fn26442(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
var e,d int64
a=l0
c=0
for{if base.B2i32(c==32)==0{e=int64(*(*uint8)(unsafe.Add(b,uint32(c+l3))))
d=e*72340172838076673
*(*int64)(unsafe.Add(b,uint32(a)+24))=d
*(*int64)(unsafe.Add(b,uint32(a)+16))=d
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
*(*int64)(unsafe.Add(b,uint32(a)))=d
a=a+l1
c=c+1
continue
}
break
break
}
return
}
func Fn26455(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
var e,d int64
a=l0
c=0
for{if base.B2i32(c==16)==0{e=int64(*(*uint8)(unsafe.Add(b,uint32(c+l3))))
d=e*72340172838076673
*(*int64)(unsafe.Add(b,uint32(a)+24))=d
*(*int64)(unsafe.Add(b,uint32(a)+16))=d
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
*(*int64)(unsafe.Add(b,uint32(a)))=d
a=a+l1
c=c+1
continue
}
break
break
}
return
}
func Fn26456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
var e,d int64
a=l0
c=0
for{if base.B2i32(c==64)==0{e=int64(*(*uint8)(unsafe.Add(b,uint32(c+l3))))
d=e*72340172838076673
*(*int64)(unsafe.Add(b,uint32(a)+24))=d
*(*int64)(unsafe.Add(b,uint32(a)+16))=d
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
*(*int64)(unsafe.Add(b,uint32(a)))=d
a=a+l1
c=c+1
continue
}
break
break
}
return
}
func Fn26461(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
var e,d int64
a=l0
c=0
for{if base.B2i32(c==8)==0{e=int64(*(*uint8)(unsafe.Add(b,uint32(c+l3))))
d=e*72340172838076673
*(*int64)(unsafe.Add(b,uint32(a)+24))=d
*(*int64)(unsafe.Add(b,uint32(a)+16))=d
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
*(*int64)(unsafe.Add(b,uint32(a)))=d
a=a+l1
c=c+1
continue
}
break
break
}
return
}
func Fn26872(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,e,f,b,g,h,c,i,j,d,k int32
if l1==0{return 0
}
a=0
e=31
f=l0>>(uint(e)%32)
b=l0^f-f
g=l2-(base.I32_clz(l1)^e)
if a<g{h=g
}else{h=a
}
c=l1-int32(uint32(b)>>(uint(h)%32))
if c<b{i=c
}else{i=b
}
j=0
if j<=c{d=i
}else{d=j
}
if l0<0{k=a-d
}else{k=d
}
return k
}
func Fn26903(m*base.Module,l0 int32){a:=m.M
var e,b,c,d,g,f,h,i,j int32
e=0
b=e
c=e
for{d= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0))
if g<=c{break
}
f= *_i32(a,uint32(b+d))
if f!=0{h= *_i32(a,uint32(f-4))
Fn38023(m,h)
a=m.M
}else{}
i= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(i+b))=0
b=b+12
c=c+1
continue
break
}
if d!=0{j= *_i32(a,uint32(d-4))
Fn38023(m,j)
a=m.M
}else{}
*_i64(a,uint32(l0))=0
return
}
func Fn26916(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,c,k,t,f,l int64
var u,b,n,g,h,o,p,i,q,r,v,s,d,j int32
e=0
u=m.G0
b=u-16
m.G0=b
*_i64(a,uint32(b)+8)=e
n=7
g=b+8
h= -1
if l0==0{d=h
goto a
}
if g==0{d=h
goto a
}
*_i64(a,uint32(g))=0
o=8
if uint32(o)<=uint32(l1){goto c
}
p=l1
d:i=0
c=e
k=e
e:if c==base.I64_extend_i32_u(p)*7{d=h
goto a
}
q=l0+i
t=int64(*_u8(a,uint32(q)))
f=t&127<<(uint(c)%64)|k
*_i64(a,uint32(g))=f
r=i+1
v=int32(*_i8(a,uint32(q)))
if v<0{i=r
c=c+7
k=f
goto e
}
if l3!=0{goto f
}
g:if 4294967295<uint64(f){goto h
}
s=0
i:d=s
a:if d!=0{j=n
goto b
}
l= *_i64(a,uint32(b)+8)
if 4294967295<uint64(l){j=n
goto b
}
*_u32(a,uint32(l2))=uint32(l)
j=0
b:m.G0=b+16
return j
c:p=o
goto d
f: *_i32(a,uint32(l3))=r
goto g
h:s= -1
goto i
}
func Fn26932(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,d,f,g,h,c int32
b= *_i32(a,uint32(l1))
if b!=0{goto c
}
b: *_i32(a,uint32(l0)+376)=b
d=0
f= *_i32(a,uint32(l0)+uint32(_consts[120]))
if f==d{c=d
goto a
}
g= *_i32(a,uint32(f)+16)
h= *_i32(a,uint32(g))
*_i32(a,uint32(h)+uint32(_consts[121]))=b
c=d
a:return c
c:e=8
if 992<uint32(b-32){c=e
goto a
}
if 1<uint32(base.I32_popcnt(b)){c=e
goto a
}
goto b
goto b
}
func Fn26972(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,c,h,i,j int32
d=m.G0
b=d-16
m.G0=b
e= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+12)=e
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+12)
c=Fn27200(m,f,g,b+12)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+8)=i
if c!=0{j= *_i32(a,uint32(l0))
*_i32(a,uint32(j)+uint32(_consts[122]))=1
}else{}
m.G0=b+16
return base.B2i32(c==0)
}
func Fn27030(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var h,i,d,j,e,f,a,g,b int32
h=int32(*(*uint8)(unsafe.Add(c,uint32(l0))))
if h==0{b=l2
}else{i=int32(*(*uint8)(unsafe.Add(c,uint32(l0+l1&255<<2)+132)))
if i&1==0{b=l2
}else{d=4
j=int32(*(*int16)(unsafe.Add(c,uint32(l0+l1<<(uint(d)%32)+d))))
e=l2+j
f=0
if f<e{a=e
}else{a=f
}
if 255<=a{g=255
}else{g=a
}
b=g
}
}
return b
}
func Fn27056(m*base.Module,l0 int32,l1 int64,l2 int32)int32{var b,c,a,d,e,f,g,h,i int32
b=base.I32_wrap_i64(l1)+l0
c=0
if c<b{a=b
}else{a=c
}
switch l2-10{case 0:f=1023
if uint32(f)<=uint32(a){g=f
}else{g=a
}
return g
default:d=255
if uint32(d)<=uint32(a){e=d
}else{e=a
}
return e
case 2:h=4095
if uint32(h)<=uint32(a){i=h
}else{i=a
}
return i
}
}
func Fn27082(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,j,k,l,n,o,p,q,e,b,r,c,f,g,d,h int32
var s int32
i= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+64)=i
j= *_i32(a,uint32(l3))
*_i32(a,uint32(l0)+68)=j
k= *_i32(a,uint32(l0)+uint32(_consts[123]))
l=int32(*_u8(a,uint32(k)+66))
if l!=0{goto b
}
c:return
b:n=Fn26909(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
s=8
*_u8(a,uint32(l0)+72)=uint8(s)
goto c
a:return
d:p=Fn26910(m,l1,3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=p+9
*_u8(a,uint32(l0)+72)=uint8(e)
b=e&255
if b!=8{goto e
}
f:return
e:r=base.I32_div_s(b,int32(2))
c= *_i32(a,uint32(l2))
f=base.I32_div_s(r+c<<3,b)
g=16
if g<=c{goto g
}
d=c
h:if d<f{goto i
}
h=d
j: *_i32(a,uint32(l2))=h
goto f
g:d=g
goto h
i:h=f
goto j
}
func Fn27109(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,h,b int32
switch l1-1{case 0:goto a
case 1:goto b
case 2:goto c
case 3:goto d
default:b= -1
}
e:return b
d:h= *_i32(a,uint32(l0))
b=h
goto e
c:e=int32(*_u8(a,uint32(l0)))
f=int32(*_u8(a,uint32(l0)+1))
g=int32(*_u8(a,uint32(l0)+2))
return e|(f<<8|g<<16)
b:d=int32(*_u16(a,uint32(l0)))
return d
a:c=int32(*_u8(a,uint32(l0)))
return c
}
func Fn27115(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var c,h,i,v,d,j,w,k,x,y,z,l,A,B,C,D int32
var E,F,n,G,H,o,I,e,b,p,q,J,g,r,K,s int32
var f,t,L,u,N int32
c=0
h=base.B2i32(l3!=c)
i=int32(*_u8(a,uint32(l0)+449))
v= *_i32(a,uint32(l1)+4048)
d= *_i32(a,uint32(v))
j=int32(*_u16(a,uint32(d)+155))
w= *_i32(a,uint32(l1+j&7<<2)+uint32(_consts[124]))
if w!=0{f=c
goto a
}
k=int32(1)<<(uint(l6)%32)
if k&399376!=0{f=c
goto a
}
if h==0{goto e
}
l=j&128
if l!=0{goto b
}
A=int32(*_i8(a,uint32(d)+16))
if 0<A{goto b
}
B=int32(*_u8(a,uint32(d)+3))
C=int32(*_u8(a,uint32(B)+uint32(_consts[125])))
D=int32(*_u8(a,uint32(C)+uint32(_consts[126])))
e=D
b=c
c:if k&99848!=0{g=b
goto d
}
if i!=0{goto f
}
q=1
J=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l6)%32))&q|b<<(uint(q)%32))+uint32(_consts[127])))
g=J
d:r=255
K= *_i32(a,uint32(g&r<<6+e&r<<2)+uint32(_consts[128]))
if K!=0{goto g
}
s=0
h:f=s
a:t=l1+l3*1336
L= *_i32(a,uint32(t+28))
u= *_i32(a,uint32(t+44))
Fn27118(m,l1,l3,f&255,l6,L+(u*l4+l5)<<2,u,i)
a=m.M
N=m.ExcPending
if N!=0{goto i
}
return
e:x= *_i32(a,uint32(l1)+4072)
y= *_i32(a,uint32(l1)+4076)
z=int32(*_u8(a,uint32(x+y*l4+l5)))
f=z
goto a
b:E= *_i32(a,uint32(l1)+4072)
F= *_i32(a,uint32(l1)+4076)
n=l1+h*1336
G= *_i32(a,uint32(n)+24)
H= *_i32(a,uint32(n)+20)
o=int32(*_u8(a,uint32(int32(int64(E+F*(l4<<(uint(G)%32)))+int64(l5<<(uint(H)%32))))))
if l!=0{e=o
b=1
goto c
}
I=int32(*_i8(a,uint32(d)+16))
e=o
b=base.B2i32(0<I)
goto c
f:if b!=0{goto j
}
p=2
k:g=p
goto d
j:p=1
goto k
g:s=e
goto h
i:return
}
func Fn27128(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,e,f,d,g int32
b=l3<<1
c=int32(*_u8(a,uint32(l4)+uint32(_consts[129])))
if c!=0{e= *_i32(a,uint32(l0)+uint32(_consts[130]))
f=int32(*_u8(a,uint32(b)+uint32(_consts[131])))
base.MemoryFill(m,e+l2,f,c)
}else{}
d=int32(*_u8(a,uint32(l4)+uint32(_consts[132])))
if d!=0{g=int32(*_u8(a,uint32(b)+uint32(_consts[133])))
base.MemoryFill(m,l0+l1&31+4220,g,d)
}else{}
return
}
func Fn27220(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,f,b,c,d int32
a=Fn26910(m,l1,5)
e=m.M
f=m.ExcPending
if f!=0{return 0
}
*(*uint8)(unsafe.Add(e,uint32(l0)))=uint8(a)
b=a&255
if b!=31{c=28
d=base.B2i32(a&250!=2)&base.B2i32(a&254!=10)&base.B2i32(uint32(b)<uint32(c))&base.B2i32(uint32((a-c)&255)<248)
}else{d=1
}
return d
}
func Fn27237(m*base.Module,l0 int32)int32{a:=m.M
var c,e,f,g,h,i,d,j,k,b int32
c=0
e= *_i32(a,uint32(l0)+uint32(_consts[134]))
if e!=0{b=c
goto a
}
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+uint32(_consts[135]))
if g!=0{goto c
}
b:i= *_i32(a,uint32(l0)+uint32(_consts[137]))
if i!=0{b=c
goto a
}
d=1
j=int32(*_u8(a,uint32(l0)+uint32(_consts[136])))
if j==d{b=d
goto a
}
k= *_i32(a,uint32(l0)+uint32(_consts[138]))
b=base.B2i32(1<k)
a:return b
c:h=int32(*_u8(a,uint32(l0)+uint32(_consts[136])))
if h!=1{b=c
goto a
}
goto b
goto b
}
func Fn27263(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,a,c,g,d,h,i,e int32
f=m.G0
a=f-592
m.G0=a
c= *(*int32)(unsafe.Add(b,uint32(l1)))
g= *(*int32)(unsafe.Add(b,uint32(l0)+1104))
if c!=g{goto a
}
e=0
b:m.G0=a+592
return e
a:d=a+4
base.MemoryCopy(m,d,l0+1076,int32(588))
*(*int32)(unsafe.Add(b,uint32(a)+32))=c
h=Fn27249(m,l0,d)
b=m.M
i=m.ExcPending
if i==0{e=h
goto b
}
return 0
}
func Fn27333(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,c,i,j int32
d=m.G0
b=d-592
m.G0=b
base.MemoryCopy(m,b+4,l0+1076,int32(588))
e=int32(*_u8(a,uint32(l1)))
f= *_i32(a,uint32(l0)+2824)
g= *_i32(a,uint32(f)+228)
h= *_i32(a,uint32(g)+uint32(_consts[139]))
if h!=0{c=0
}else{c=e
}
*_u8(a,uint32(b)+196)=uint8(c)
i=Fn27249(m,l0,b+4)
a=m.M
j=m.ExcPending
if j!=0{return 0
}
m.G0=b+592
return i
}
func Fn27358(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,d,f,g,h,i int32
e=m.G0
b=e-592
m.G0=b
c=b+4
base.MemoryCopy(m,c,l0+1076,int32(588))
d= *_i32(a,uint32(l1))
f= *_i32(a,uint32(d))
*_i32(a,uint32(b)+236)=f
g= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+240)=g
h=Fn27249(m,l0,c)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
m.G0=b+592
return h
}
func Fn27388(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,f,c,g,h,i,d int32
e=m.G0
a=e-592
m.G0=a
f= *(*int32)(unsafe.Add(b,uint32(l0)+192))
if f==2{goto a
}
d=4
b:m.G0=a+592
return d
a:c=a+4
base.MemoryCopy(m,c,l0+1076,int32(588))
g= *(*int32)(unsafe.Add(b,uint32(l1)))
*(*int32)(unsafe.Add(b,uint32(a)+548))=g
h=Fn27249(m,l0,c)
b=m.M
i=m.ExcPending
if i==0{d=h
goto b
}
return 0
}
func Fn27396(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,a,c,g,d,h,i,e int32
f=m.G0
a=f-592
m.G0=a
c= *(*int32)(unsafe.Add(b,uint32(l1)))
g= *(*int32)(unsafe.Add(b,uint32(l0)+1120))
if c!=g{goto a
}
e=0
b:m.G0=a+592
return e
a:d=a+4
base.MemoryCopy(m,d,l0+1076,int32(588))
*(*int32)(unsafe.Add(b,uint32(a)+48))=c
h=Fn27249(m,l0,d)
b=m.M
i=m.ExcPending
if i==0{e=h
goto b
}
return 0
}
func Fn27420(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var f,b,c,d,a,e,g int32
f=0
b=l0
c=f
d=f
for{if base.B2i32(c==4)==0{a=0
e=d
for{if base.B2i32(a==4)==0{g=int32(*(*uint8)(unsafe.Add(h,uint32(b+a))))
a=a+1
e=e+g
continue
}
break
break
}
b=b+l1
c=c+1
d=e
continue
}
break
break
}
return(d+8)>>4
}
func Fn27421(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var f,b,c,d,a,e,g int32
f=0
b=l0
c=f
d=f
for{if base.B2i32(c==8)==0{a=0
e=d
for{if base.B2i32(a==8)==0{g=int32(*(*uint8)(unsafe.Add(h,uint32(b+a))))
a=a+1
e=e+g
continue
}
break
break
}
b=b+l1
c=c+1
d=e
continue
}
break
break
}
return(d+32)>>6
}
func Fn27422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){k:=m.M
var h,c,a,i,j,d,e,f,b,g,l int32
h=0
c=h
a=h
for{if a==16{break
}
i=8
j=0
d=l0+l2+(a&i+l3)*l1+c&i
e=j
f=j
for{if base.B2i32(e==8)==0{b=0
g=f
for{if base.B2i32(b==8)==0{l=int32(*(*uint8)(unsafe.Add(k,uint32(d+b))))
b=b+1
g=g+l
continue
}
break
break
}
d=d+l1
e=e+1
f=g
continue
}
break
break
}
*(*int32)(unsafe.Add(k,uint32(a+l4)))=(f+32)>>6
c=c+8
a=a+4
continue
break
}
return
}
func Fn27503(m*base.Module,l0 int32,l1 int32,l2 int32){var a,f,b,c,g,h,i,d,j,k,l,e,n,o int32
if l1!=0{goto a
}
b:return
a:a=base.I32_clz(l1)^31
if l1!=0{goto c
}
f=1
d:b=f-l1
if l2<b{goto e
}
i=l2-b
d=a
f:if 0<d{goto g
}
l=1
e=l
h:if 0<e{goto i
}
goto b
c:f=int32(2)<<(uint(a)%32)
goto d
e:c=a
j:if!(0<c){return
}
g=1
h=c-g
Fn27475(m,l0,int32(uint32(l2)>>(uint(h)%32))&g)
c=h
goto j
g:j=1
k=d-j
Fn27475(m,l0,int32(uint32(int32(uint32(i)>>1)+b)>>(uint(k)%32))&j)
d=k
goto f
i:n=1
o=e-n
Fn27475(m,l0,int32(uint32(i&l)>>(uint(o)%32))&n)
e=o
goto h
}
func Fn27519(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,e,f,d,g int32
b=l3<<1
c=int32(*_u8(a,uint32(l4)+uint32(_consts[140])))
if c!=0{e= *_i32(a,uint32(l0)+uint32(_consts[130]))
f=int32(*_u8(a,uint32(b)+uint32(_consts[141])))
base.MemoryFill(m,e+l2,f,c)
}else{}
d=int32(*_u8(a,uint32(l4)+uint32(_consts[142])))
if d!=0{g=int32(*_u8(a,uint32(b)+uint32(_consts[143])))
base.MemoryFill(m,l0+l1&31+4220,g,d)
}else{}
return
}
func Fn27541(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var a,c,d int32
a=l2
switch l1-1{case 0:goto a
case 1:goto b
case 2:goto c
case 3:goto d
default:}
e:return
d: *(*int32)(unsafe.Add(b,uint32(l0)))=a
goto e
c: *(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(a)
c=int32(uint32(a)>>16)
*(*uint8)(unsafe.Add(b,uint32(l0)+2))=uint8(c)
d=int32(uint32(a)>>8)
*(*uint8)(unsafe.Add(b,uint32(l0)+1))=uint8(d)
return
b: *(*uint16)(unsafe.Add(b,uint32(l0)))=uint16(a)
return
a: *(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(a)
return
}
func Fn27714(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,f,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=128
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,i,b+8,b)
a=m.M
k= *_i64(a,uint32(b)+8)
l=int64(uint64(k+8)>>4)
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
f=2
o=int64(uint64(n+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>14)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27716(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,f,l,n,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=128
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,i,b+8,b)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+f)>>4)
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>14)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27726(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,k,l,f,n,g,o,h int64
var p,d,c,q,b,i int32
e=0
p=m.G0
d=16
c=p-d
m.G0=c
q=m.G0
b=q-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,128,64,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
k=int64(uint64(j+8)>>4)
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(n)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=o-int64(uint64(g*g)>>13)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27727(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,f,k,l,n,g,o,h int64
var p,d,c,q,b,i int32
e=0
p=m.G0
d=16
c=p-d
m.G0=c
q=m.G0
b=q-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,128,64,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
n=int64(uint64(l+f)>>4)
*_u32(a,uint32(c+12))=uint32(n)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=o-int64(uint64(g*g)>>13)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27735(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,k,l,f,n,g,o,h int64
var p,d,c,q,b,i int32
e=0
p=m.G0
d=16
c=p-d
m.G0=c
q=m.G0
b=q-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,64,128,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
k=int64(uint64(j+8)>>4)
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(n)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=o-int64(uint64(g*g)>>13)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27736(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,f,k,l,n,g,o,h int64
var p,d,c,q,b,i int32
e=0
p=m.G0
d=16
c=p-d
m.G0=c
q=m.G0
b=q-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,64,128,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
n=int64(uint64(l+f)>>4)
*_u32(a,uint32(c+12))=uint32(n)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=o-int64(uint64(g*g)>>13)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27744(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,f,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=64
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,i,b+8,b)
a=m.M
k= *_i64(a,uint32(b)+8)
l=int64(uint64(k+8)>>4)
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
f=2
o=int64(uint64(n+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>12)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27745(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,f,l,n,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=64
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,i,b+8,b)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+f)>>4)
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>12)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,k,l,f,n,g,o,h int64
var p,d,c,q,b,i int32
e=0
p=m.G0
d=16
c=p-d
m.G0=c
q=m.G0
b=q-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,64,32,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
k=int64(uint64(j+8)>>4)
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(n)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=o-int64(uint64(g*g)>>11)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27754(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,f,k,l,n,g,o,h int64
var p,d,c,q,b,i int32
e=0
p=m.G0
d=16
c=p-d
m.G0=c
q=m.G0
b=q-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,64,32,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
n=int64(uint64(l+f)>>4)
*_u32(a,uint32(c+12))=uint32(n)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=o-int64(uint64(g*g)>>11)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27762(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,k,l,f,n,g,o,h int64
var p,d,c,q,b,i int32
e=0
p=m.G0
d=16
c=p-d
m.G0=c
q=m.G0
b=q-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,32,64,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
k=int64(uint64(j+8)>>4)
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(n)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=o-int64(uint64(g*g)>>11)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27763(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,f,k,l,n,g,o,h int64
var p,d,c,q,b,i int32
e=0
p=m.G0
d=16
c=p-d
m.G0=c
q=m.G0
b=q-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,32,64,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
n=int64(uint64(l+f)>>4)
*_u32(a,uint32(c+12))=uint32(n)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=o-int64(uint64(g*g)>>11)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27771(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,f,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=32
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,i,b+8,b)
a=m.M
k= *_i64(a,uint32(b)+8)
l=int64(uint64(k+8)>>4)
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
f=2
o=int64(uint64(n+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>10)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27772(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,f,l,n,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=32
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,i,b+8,b)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+f)>>4)
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>10)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27780(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,k,l,f,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,32,c,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
k=int64(uint64(j+8)>>4)
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>9)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,f,k,l,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,32,c,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
n=int64(uint64(l+f)>>4)
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>9)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27789(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,k,l,f,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,32,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
k=int64(uint64(j+8)>>4)
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>9)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27790(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,f,k,l,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,32,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
n=int64(uint64(l+f)>>4)
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>9)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27798(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,k,l,f,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,c,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
k=int64(uint64(j+8)>>4)
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>8)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27799(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,f,k,l,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,c,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
n=int64(uint64(l+f)>>4)
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>8)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27807(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,f,o,g,p,h int64
var q,c,d,i,r,b,j int32
e=0
q=m.G0
c=16
d=q-c
m.G0=d
i=8
r=m.G0
b=r-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,i,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
l=int64(uint64(k+8)>>4)
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
f=2
o=int64(uint64(n+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>7)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27808(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,f,l,n,o,g,p,h int64
var q,c,d,i,r,b,j int32
e=0
q=m.G0
c=16
d=q-c
m.G0=d
i=8
r=m.G0
b=r-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,i,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+f)>>4)
*_u32(a,uint32(d+12))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>7)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27816(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,f,o,g,p,h int64
var q,c,d,i,r,b,j int32
e=0
q=m.G0
c=16
d=q-c
m.G0=d
i=8
r=m.G0
b=r-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,c,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
l=int64(uint64(k+8)>>4)
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
f=2
o=int64(uint64(n+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>7)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27817(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,f,l,n,o,g,p,h int64
var q,c,d,i,r,b,j int32
e=0
q=m.G0
c=16
d=q-c
m.G0=d
i=8
r=m.G0
b=r-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,c,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+f)>>4)
*_u32(a,uint32(d+12))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>7)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27825(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,k,l,n,g,o,h,p,i int64
var q,d,c,e,r,b,j int32
f=0
q=m.G0
d=16
c=q-d
m.G0=c
e=8
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
Fn27709(m,l0,l1,l2,l3,e,e,b+e,b)
a=m.M
k= *_i64(a,uint32(b)+8)
l=int64(uint64(k+8)>>4)
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
g=2
o=int64(uint64(n+g)>>(uint(g)%64))
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=p-int64(uint64(h*h)>>6)
if 0<=i{j=base.I32_wrap_i64(i)
}else{j=0
}
return j
}
func Fn27826(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,k,g,l,n,o,h,p,i int64
var q,d,c,e,r,b,j int32
f=0
q=m.G0
d=16
c=q-d
m.G0=c
e=8
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
Fn27709(m,l0,l1,l2,l3,e,e,b+e,b)
a=m.M
k= *_i64(a,uint32(b)+8)
g=8
l=int64(uint64(k+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+g)>>4)
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=p-int64(uint64(h*h)>>6)
if 0<=i{j=base.I32_wrap_i64(i)
}else{j=0
}
return j
}
func Fn27834(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,f,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=8
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,4,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
l=int64(uint64(k+8)>>4)
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
f=2
o=int64(uint64(n+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>5)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27835(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,f,l,n,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=8
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,4,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+f)>>4)
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>5)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27843(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,f,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=8
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,4,i,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
l=int64(uint64(k+8)>>4)
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
f=2
o=int64(uint64(n+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>5)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27844(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,f,l,n,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=8
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,4,i,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+f)>>4)
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>5)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27852(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,f,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=4
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,i,b+8,b)
a=m.M
k= *_i64(a,uint32(b)+8)
l=int64(uint64(k+8)>>4)
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
f=2
o=int64(uint64(n+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>4)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27853(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,f,l,n,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=4
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,i,b+8,b)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+f)>>4)
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>4)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27861(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,k,l,f,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,4,c,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
k=int64(uint64(j+8)>>4)
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>6)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,f,k,l,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,4,c,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
n=int64(uint64(l+f)>>4)
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>6)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27870(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,k,l,f,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,4,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
k=int64(uint64(j+8)>>4)
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>6)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27871(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,f,k,l,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,4,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
n=int64(uint64(l+f)>>4)
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>6)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27879(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,f,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=8
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,32,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
l=int64(uint64(k+8)>>4)
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
f=2
o=int64(uint64(n+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>8)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27880(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,f,l,n,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=8
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,i,32,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+f)>>4)
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>8)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,l,n,f,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=8
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,32,i,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
l=int64(uint64(k+8)>>4)
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
f=2
o=int64(uint64(n+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>8)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,k,f,l,n,o,g,p,h int64
var q,d,c,i,r,b,j int32
e=0
q=m.G0
d=16
c=q-d
m.G0=c
i=8
r=m.G0
b=r-d
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,32,i,b+i,b)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+f)>>4)
*_u32(a,uint32(c+12))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>8)
if 0<=h{j=base.I32_wrap_i64(h)
}else{j=0
}
return j
}
func Fn27897(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,k,l,f,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,64,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
k=int64(uint64(j+8)>>4)
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>10)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27898(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,f,k,l,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,c,64,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
n=int64(uint64(l+f)>>4)
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>10)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27906(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,k,l,f,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,64,c,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
k=int64(uint64(j+8)>>4)
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
f=2
n=int64(uint64(l+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>10)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn27907(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,j,f,k,l,n,g,o,h int64
var p,c,d,q,b,i int32
e=0
p=m.G0
c=16
d=p-c
m.G0=d
q=m.G0
b=q-c
m.G0=b
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
Fn27709(m,l0,l1,l2,l3,64,c,b+8,b)
a=m.M
j= *_i64(a,uint32(b)+8)
f=8
k=int64(uint64(j+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(k)
l= *_i64(a,uint32(b))
n=int64(uint64(l+f)>>4)
*_u32(a,uint32(d+12))=uint32(n)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
o=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=o-int64(uint64(g*g)>>10)
if 0<=h{i=base.I32_wrap_i64(h)
}else{i=0
}
return i
}
func Fn28064(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=4
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
l= *_i64(a,uint32(b)+8)
g=2
n=int64(uint64(l+g)>>(uint(g)%64))
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+8)>>4)
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>4)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28066(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=4
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
l= *_i64(a,uint32(b)+8)
g=8
n=int64(uint64(l+g)>>4)
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>4)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28072(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=8
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,4,e,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=2
n=int64(uint64(l+g)>>(uint(g)%64))
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+8)>>4)
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>5)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28073(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=8
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,4,e,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=8
n=int64(uint64(l+g)>>4)
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>5)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28078(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=8
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,4,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=2
n=int64(uint64(l+g)>>(uint(g)%64))
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+8)>>4)
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>5)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=8
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,4,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=8
n=int64(uint64(l+g)>>4)
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>5)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28084(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=8
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=2
n=int64(uint64(l+g)>>(uint(g)%64))
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+8)>>4)
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>6)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28085(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=8
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=8
n=int64(uint64(l+g)>>4)
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>6)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,c,d,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
c=16
d=j-c
m.G0=d
e=8
k=m.G0
b=k-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,c,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=2
n=int64(uint64(l+g)>>(uint(g)%64))
*_u32(a,uint32(d+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+8)>>4)
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+c
h=int64(*_i32(a,uint32(d)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=d+16
i=q-int64(uint64(h*h)>>7)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28091(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,c,d,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
c=16
d=j-c
m.G0=d
e=8
k=m.G0
b=k-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,c,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=8
n=int64(uint64(l+g)>>4)
*_u32(a,uint32(d+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+c
h=int64(*_i32(a,uint32(d)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=d+16
i=q-int64(uint64(h*h)>>7)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28096(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,c,d,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
c=16
d=j-c
m.G0=d
e=8
k=m.G0
b=k-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,e,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=2
n=int64(uint64(l+g)>>(uint(g)%64))
*_u32(a,uint32(d+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+8)>>4)
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+c
h=int64(*_i32(a,uint32(d)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=d+16
i=q-int64(uint64(h*h)>>7)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28097(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,c,d,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
c=16
d=j-c
m.G0=d
e=8
k=m.G0
b=k-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,e,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=8
n=int64(uint64(l+g)>>4)
*_u32(a,uint32(d+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+c
h=int64(*_i32(a,uint32(d)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=d+16
i=q-int64(uint64(h*h)>>7)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28102(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,c,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=2
l=int64(uint64(k+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+8)>>4)
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>8)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28103(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,c,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+f)>>4)
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>8)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28108(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,32,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=2
l=int64(uint64(k+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+8)>>4)
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>9)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28109(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,32,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+f)>>4)
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>9)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28114(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,32,c,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=2
l=int64(uint64(k+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+8)>>4)
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>9)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28115(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,32,c,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+f)>>4)
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>9)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28120(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=32
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
l= *_i64(a,uint32(b)+8)
g=2
n=int64(uint64(l+g)>>(uint(g)%64))
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+8)>>4)
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>10)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28121(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=32
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
l= *_i64(a,uint32(b)+8)
g=8
n=int64(uint64(l+g)>>4)
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>10)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28126(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,d,c,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,32,64,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=2
l=int64(uint64(k+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+8)>>4)
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>11)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28127(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,d,c,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,32,64,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+f)>>4)
*_u32(a,uint32(c+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>11)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28132(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,d,c,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,64,32,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=2
l=int64(uint64(k+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+8)>>4)
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>11)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28133(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,d,c,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,64,32,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+f)>>4)
*_u32(a,uint32(c+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>11)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28138(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=64
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
l= *_i64(a,uint32(b)+8)
g=2
n=int64(uint64(l+g)>>(uint(g)%64))
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+8)>>4)
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>12)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=64
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
l= *_i64(a,uint32(b)+8)
g=8
n=int64(uint64(l+g)>>4)
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>12)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28144(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,d,c,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,64,128,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=2
l=int64(uint64(k+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+8)>>4)
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>13)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28145(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,d,c,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,64,128,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+f)>>4)
*_u32(a,uint32(c+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>13)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28150(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,d,c,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,128,64,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=2
l=int64(uint64(k+f)>>(uint(f)%64))
*_u32(a,uint32(c+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+8)>>4)
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>13)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28151(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,d,c,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
d=16
c=i-d
m.G0=c
j=m.G0
b=j-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,128,64,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+f)>>4)
*_u32(a,uint32(c+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+d
g=int64(*_i32(a,uint32(c)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=c+16
h=p-int64(uint64(g*g)>>13)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28156(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=128
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
l= *_i64(a,uint32(b)+8)
g=2
n=int64(uint64(l+g)>>(uint(g)%64))
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+8)>>4)
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>14)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28157(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=128
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,e,b,b+8)
a=m.M
l= *_i64(a,uint32(b)+8)
g=8
n=int64(uint64(l+g)>>4)
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>14)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28162(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,4,c,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=2
l=int64(uint64(k+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+8)>>4)
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>6)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28163(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,4,c,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+f)>>4)
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>6)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,4,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=2
l=int64(uint64(k+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+8)>>4)
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>6)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28169(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,4,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+f)>>4)
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>6)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28174(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=8
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,32,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=2
n=int64(uint64(l+g)>>(uint(g)%64))
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+8)>>4)
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>8)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28175(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=8
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,e,32,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=8
n=int64(uint64(l+g)>>4)
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>8)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28180(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=8
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,32,e,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=2
n=int64(uint64(l+g)>>(uint(g)%64))
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+8)>>4)
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>8)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28181(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,d,c,e,k,b,f int32
var l,g,n,o,p,h,q,i int64
j=m.G0
d=16
c=j-d
m.G0=c
e=8
k=m.G0
b=k-d
m.G0=b
Fn28063(m,l0,l1,l2,l3,32,e,b,b+e)
a=m.M
l= *_i64(a,uint32(b)+8)
g=8
n=int64(uint64(l+g)>>4)
*_u32(a,uint32(c+12))=uint32(n)
o= *_i64(a,uint32(b))
p=int64(uint64(o+128)>>(uint(g)%64))
*_u32(a,uint32(l4))=uint32(p)
m.G0=b+d
h=int64(*_i32(a,uint32(c)+12))
q=int64(*_u32(a,uint32(l4)))
m.G0=c+16
i=q-int64(uint64(h*h)>>8)
if 0<=i{f=base.I32_wrap_i64(i)
}else{f=0
}
return f
}
func Fn28186(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,64,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=2
l=int64(uint64(k+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+8)>>4)
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>10)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28187(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,c,64,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+f)>>4)
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>10)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28192(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,64,c,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=2
l=int64(uint64(k+f)>>(uint(f)%64))
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+8)>>4)
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>10)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn28193(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,c,d,j,b,e int32
var k,f,l,n,o,g,p,h int64
i=m.G0
c=16
d=i-c
m.G0=d
j=m.G0
b=j-c
m.G0=b
Fn28063(m,l0,l1,l2,l3,64,c,b,b+8)
a=m.M
k= *_i64(a,uint32(b)+8)
f=8
l=int64(uint64(k+f)>>4)
*_u32(a,uint32(d+12))=uint32(l)
n= *_i64(a,uint32(b))
o=int64(uint64(n+128)>>(uint(f)%64))
*_u32(a,uint32(l4))=uint32(o)
m.G0=b+c
g=int64(*_i32(a,uint32(d)+12))
p=int64(*_u32(a,uint32(l4)))
m.G0=d+16
h=p-int64(uint64(g*g)>>10)
if 0<=h{e=base.I32_wrap_i64(h)
}else{e=0
}
return e
}
func Fn29055(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,b,g,c,h,d,i,e,j int32
if l1!=0{f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=f<<1
}else{}
b= *_i32(a,uint32(l0)+16)
if b!=0{g= *_i32(a,uint32(b-4))
Fn38023(m,g)
a=m.M
}else{}
*_i32(a,uint32(l0)+16)=0
c= *_i32(a,uint32(l0)+20)
if c!=0{h= *_i32(a,uint32(c-4))
Fn38023(m,h)
a=m.M
}else{}
*_i32(a,uint32(l0)+20)=0
d= *_i32(a,uint32(l0)+24)
if d!=0{i= *_i32(a,uint32(d-4))
Fn38023(m,i)
a=m.M
}else{}
*_i32(a,uint32(l0)+24)=0
e= *_i32(a,uint32(l0)+28)
if e!=0{j= *_i32(a,uint32(e-4))
Fn38023(m,j)
a=m.M
}else{}
*_i32(a,uint32(l0)+28)=0
return
}
func Fn29056(m*base.Module,l0 int32){a:=m.M
var b,g,c,h,d,i,e,j,f,k int32
b= *_i32(a,uint32(l0))
if b!=0{g= *_i32(a,uint32(b-4))
Fn38023(m,g)
a=m.M
}else{}
*_i32(a,uint32(l0))=0
c= *_i32(a,uint32(l0)+4)
if c!=0{h= *_i32(a,uint32(c-4))
Fn38023(m,h)
a=m.M
}else{}
*_i32(a,uint32(l0)+4)=0
d= *_i32(a,uint32(l0)+8)
if d!=0{i= *_i32(a,uint32(d-4))
Fn38023(m,i)
a=m.M
}else{}
*_i32(a,uint32(l0)+8)=0
e= *_i32(a,uint32(l0)+12)
if e!=0{j= *_i32(a,uint32(e-4))
Fn38023(m,j)
a=m.M
}else{}
*_i32(a,uint32(l0)+12)=0
f= *_i32(a,uint32(l0)+16)
if f!=0{k= *_i32(a,uint32(f-4))
Fn38023(m,k)
a=m.M
}else{}
*_i32(a,uint32(l0)+16)=0
return
}
func Fn29096(m*base.Module,l0 float64,l1 int32,l2 int32,l3 int32)int32{var b,c,a,d,e,f float64
b=base.F64_sqrt(base.F64_convert_i32_s(l3))
c=float64(12)
if base.F64_lt(b,c)!=0{a=b
}else{a=c
}
if base.F64_lt(l0,a)!=0{d=a
}else{d=l0
}
e=base.F64_sub(d,l0)
f=base.F64_sub(float64(12),l0)
return base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_mul(e,base.F64_convert_i32_s(l1)),base.F64_mul(base.F64_sub(f,e),base.F64_convert_i32_s(l2))),f))
}
func Fn29103(m*base.Module,l0 int32){a:=m.M
var b,f,c,g,d,h,e,i int32
b= *_i32(a,uint32(l0)+uint32(_consts[144]))
if b!=0{f= *_i32(a,uint32(b-4))
Fn38023(m,f)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[144]))=0
c= *_i32(a,uint32(l0)+uint32(_consts[145]))
if c!=0{g= *_i32(a,uint32(c-4))
Fn38023(m,g)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[145]))=0
d= *_i32(a,uint32(l0)+uint32(_consts[146]))
if d!=0{h= *_i32(a,uint32(d-4))
Fn38023(m,h)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[146]))=0
e= *_i32(a,uint32(l0)+uint32(_consts[147]))
if e!=0{i= *_i32(a,uint32(e-4))
Fn38023(m,i)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[147]))=0
return
}
func Fn29121(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,c,h,d,e,i,b,f int32
g= *_i32(a,uint32(l0)+uint32(_consts[144]))
c= *_i32(a,uint32(l0)+uint32(_consts[148]))
h= *_i32(a,uint32(l0)+uint32(_consts[149]))
if c!=0{d=(c+7)>>2& -2
}else{d=h
}
e= -1
i= *_i32(a,uint32(l0)+uint32(_consts[150]))
b= *_i32(a,uint32(i)+36)
f=36
return g+(d+int32(int64(e<<(uint(b)%32))^int64(e)))>>(uint(b)%32)*(l1>>(uint(b)%32))*f+l2>>(uint(b)%32)*f
}
func Fn29160(m*base.Module,l0 int32){a:=m.M
var b,c int64
b=0
*_i64(a,uint32(l0)+184)=b
base.MemoryFill(m,l0,int32(0),int32(176))
*_i64(a,uint32(l0)+232)=b
*_i64(a,uint32(l0)+224)=b
*_i64(a,uint32(l0)+200)=b
c=4607182418800017408
*_i64(a,uint32(l0)+176)=c
*_i64(a,uint32(l0)+208)=b
*_i64(a,uint32(l0)+216)=c
return
}
func Fn29203(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,f,c,d int32
b=l1
switch b{case 0:goto c
case 1:goto a
case 2:goto d
default:}
e: *_u8(a,uint32(l0)+32)=uint8(b)
return
b: *_i32(a,uint32(l0)+20)=d
*_i32(a,uint32(l0)+16)=0-c
goto e
a: *_i64(a,uint32(l0)+8)=65536
c=0
d=65536
goto b
c: *_i64(a,uint32(l0))=0
goto a
d:e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+8)
c=e
d=f
goto b
}
func Fn29205(m*base.Module,l0 int32,l1 int32,l2 int32)int32{h:=m.M
var c,d,a,e,f,b,g int32
c=65536
if l0==5{d=c
}else{d=0
}
if l0==2{a=c
}else{a=d
}
e= *(*int32)(unsafe.Add(h,uint32(base.B2i32(1<l0)<<2)+uint32(_consts[151])))
f=l2+(l1-a)>>(uint(e)%32)
if f<= -4096{b= -4096
}else{b=f
}
if 4096<=b{g=4096
}else{g=b
}
return int32(int64(g<<(uint(e)%32))+int64(a))
}
func Fn29244(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)float64{a:=m.M
var h,b,c int32
var i,d,e,f,g float64
var j int64
if l2!=0{g=float64(0.8)
}else{h=int32(*_u8(a,uint32(l0)))
if uint32(h)<8{b=64
}else{b=72
}
if l1!=0{c=b
}else{c=64
}
i= *_f64(a,uint32(l0+c))
j= *_i64(a,uint32(l0)+32)
d=base.F64_mul(i,base.F64_div(base.F64_convert_i64_s(l3),base.F64_convert_i64_s(j)))
e=float64(0.8)
if base.F64_gt(d,e)!=0{f=d
}else{f=e
}
g=f
}
return g
}
func Fn29250(m*base.Module,l0 int32){a:=m.M
var e,i,c,d,f,j,b,k,l,g,h int32
e=0
if l0!=0{i= *_i32(a,uint32(l0)+40)
if i!=0{c=e
d=e
for{f= *_i32(a,uint32(l0)+40)
j= *_i32(a,uint32(l0))
if j<=c{break
}
b=f+d
if b==0{}else{k= *_i32(a,uint32(b)+80)
if k!=0{l= *_i32(a,uint32(b)+76)
Fn26114(m,l)
a=m.M
}else{}
g= *_i32(a,uint32(b)+68)
if g!=0{Fn26177(m,g)
a=m.M
}else{}
h= *_i32(a,uint32(b)+72)
if h!=0{Fn26180(m,h)
a=m.M
}else{}
Fn26182(m,b)
a=m.M
base.MemoryFill(m,b,int32(0),int32(148))
}
c=c+1
d=d+176
continue
break
}
Fn38023(m,f)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn29252(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,d,c,i,e,j,f,g,h,k int32
if l0==0{goto a
}
b=l0+l2<<4
d= *_i32(a,uint32(b)+8)
if d==0{goto a
}
c=b+8
if l1==0{goto b
}
c:e=b+12
j= *_i32(a,uint32(e))
f=j+1
g= *_i32(a,uint32(l0))
if g<=f{goto d
}
h=0
e: *_i32(a,uint32(e))=f-h
k= *_i32(a,uint32(c))
*_i32(a,uint32(c))=k-1
a:return
b:i= *_i32(a,uint32(c)+8)
if d!=i{goto a
}
goto c
d:h=g
goto e
}
func Fn29259(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,c,i,j,k int32
d= *_i32(a,uint32(l1))
b=int32(*_i16(a,uint32(l0)+2))
e= *_i32(a,uint32(l1)+4)
if b<e{f=b
}else{f=e
}
if b<d{g=d
}else{g=f
}
*_u16(a,uint32(l0)+2)=uint16(g)
h= *_i32(a,uint32(l1)+8)
c=int32(*_i16(a,uint32(l0)))
i= *_i32(a,uint32(l1)+12)
if c<i{j=c
}else{j=i
}
if c<h{k=h
}else{k=j
}
*_u16(a,uint32(l0))=uint16(k)
return
}
func Fn29263(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,i,j,k,l,n,o,c,p,d,q,e,f,g,r int32
var s,t int32
h=m.G0
b=h-16
m.G0=b
i=int32(*_u16(a,uint32(l0)))
j=int32(*_u16(a,uint32(l1)))
k=i-j
*_u16(a,uint32(b)+12)=uint16(k)
l=int32(*_u16(a,uint32(l0)+2))
n=int32(*_u16(a,uint32(l1)+2))
o=l-n
*_u16(a,uint32(b)+14)=uint16(o)
c=b+12
p= *_i32(a,uint32(l3))
d=int32(*_i16(a,uint32(c)))
q= *_i32(a,uint32(p+d<<2))
if d!=0{e=8
}else{e=0
}
f=int32(*_i16(a,uint32(c)+2))
g=2
r= *_i32(a,uint32(l2+e+base.B2i32(f!=0)<<(uint(g)%32)))
s= *_i32(a,uint32(l3)+4)
t= *_i32(a,uint32(s+f<<(uint(g)%32)))
m.G0=b+16
return((q+r+t)*l4- -64)>>7
}
func Fn29360(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=int32(*_u8(a,uint32(l3)+uint32(_consts[152])))
c=b-1
if c&l6!=0{goto a
}
d=int32(*_u8(a,uint32(l5)+uint32(_consts[152])))
if d+l7&c<b{goto a
}
e= *_i32(a,uint32(l2))
f= *_i32(a,uint32(l2)+8)
g= *_i32(a,uint32(l0)+284)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,l1,(l6-e)>>(uint(l4)%32),(l7-f)>>(uint(l4)%32))
a=m.M
h=m.ExcPending
if h!=0{goto b
}
a:return
b:return
}
func Fn29394(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,e,f,d,g int32
b=l3<<1
c=int32(*_u8(a,uint32(l4)+uint32(_consts[152])))
if c!=0{e= *_i32(a,uint32(l0)+uint32(_consts[130]))
f=int32(*_u8(a,uint32(b)+uint32(_consts[153])))
base.MemoryFill(m,e+l2,f,c)
}else{}
d=int32(*_u8(a,uint32(l4)+uint32(_consts[154])))
if d!=0{g=int32(*_u8(a,uint32(b)+uint32(_consts[155])))
base.MemoryFill(m,l0+l1&31+4220,g,d)
}else{}
return
}
func Fn29420(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=0
d= *_i32(a,uint32(l1))
e=d+l2*240
f= *_i32(a,uint32(l0)+204)
if b<=l2{goto b
}
h= *_i32(a,uint32(f))
if uint32(e)<uint32(h){c=b
goto a
}
c:c=d+l2*240
a:return c
b:g= *_i32(a,uint32(f)+4)
if uint32(e)<uint32(g){goto c
}
c=b
goto a
}
func Fn29446(m*base.Module,l0 int32,l1 int32,l2 int32)int32{f:=m.M
var c,d,a,b,g,h,e int32
c=0
if c<l1{goto c
}
d=c
d:a=l0
b=c
e:if d==b{goto f
}
g= *(*int32)(unsafe.Add(f,uint32(a)))
if g<=l2{goto g
}
a:a=a+56
b=b+1
goto e
c:d=l1
goto d
h:return e
b:goto h
f:e= -1
goto b
g:h= *(*int32)(unsafe.Add(f,uint32(a+4)))
if l2<=h{e=b
goto b
}
goto a
goto a
}
func Fn29525(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,c,d,a,e,k,f,g,h,i,j int32
b=256-l0
if l2<b{c=l2
}else{c=b
}
if l2<l0{d=l0
}else{d=c
}
a=d-l1
e=a>>31
k=base.I32_div_s(l0,int32(4))
f=0
g=(a^e-e+k)&(f-l0)
if a<f{h=0-g
}else{h=g
}
i=h+l1
if i<=1{j=1
}else{j=i
}
return j
}
func Fn29548(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var h,c,d,e,f,g,i,a int32
h=base.B2i32(l0!=2)
c=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+uint32(_consts[156]))))
d=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+uint32(_consts[157]))))
if uint32(c)<uint32(d){e=c
}else{e=d
}
f=e&255
g=h&base.B2i32(7<uint32(f))
if l0!=2{a=g
}else{if uint32(f)<8{a=g
}else{i= *(*int32)(unsafe.Add(b,uint32(l1<<4)+uint32(_consts[158])))
a=base.B2i32(0<i)
}
}
return a
}
func Fn29604(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,o,p,j,b,d,q,r,k,e,f,l,c,s,t,i int32
var g,h,u,v int32
var w,x,y,z,A,B,C,D,E int64
*_i32(a,uint32(l1)+320)=l2
n=int32(*_u8(a,uint32(l0)+uint32(_consts[159])))
*_u8(a,uint32(l1)+360)=uint8(n)
o= *_i32(a,uint32(l0)+uint32(_consts[160]))
p= *_i32(a,uint32(o))
j=160
base.MemoryCopy(m,l1,p,j)
b=l1+j
d=l0+11376
q= *_i32(a,uint32(l0)+uint32(_consts[160]))
r= *_i32(a,uint32(q))
k=r+16
e=int32(*_i8(a,uint32(k)))
f=int32(*_i8(a,uint32(k)+1))
if f<=0{i=e
goto a
}
l=5
if base.B2i32(e<l)&base.B2i32(uint32(l)<=uint32(f))!=0{goto b
}
c=0
d:if c==9{goto b
}
s=int32(*_u8(a,uint32(c)+uint32(_consts[161])))
if s==e&255{goto e
}
c:c=c+1
goto d
f:g=base.I32_extend8_s(i)&255
h=d+g<<5
w= *_i64(a,uint32(h)+24)
*_i64(a,uint32(b)+24)=w
x= *_i64(a,uint32(h)+16)
*_i64(a,uint32(b)+16)=x
y= *_i64(a,uint32(h)+8)
*_i64(a,uint32(b)+8)=y
z= *_i64(a,uint32(h))
*_i64(a,uint32(b))=z
A= *_i64(a,uint32(d+g<<3)+928)
*_i64(a,uint32(b)+32)=A
u=int32(*_u16(a,uint32(d+g<<1)+1224))
*_u16(a,uint32(b)+76)=uint16(u)
v=int32(*_u8(a,uint32(d+g)+1160))
*_u8(a,uint32(b)+40)=uint8(v)
B= *_i64(a,uint32(l0)+uint32(_consts[162]))
*_i64(a,uint32(b)+44)=B
C= *_i64(a,uint32(l0)+uint32(_consts[163]))
*_i64(a,uint32(b)+52)=C
D= *_i64(a,uint32(l0)+uint32(_consts[164]))
*_i64(a,uint32(b)+60)=D
E= *_i64(a,uint32(l0)+uint32(_consts[165]))
*_i64(a,uint32(b)+68)=E
return
a:goto f
b:i=f<<2+e-13
goto a
g:i=c+20
goto a
e:t=int32(*_u8(a,uint32(c)+uint32(_consts[166])))
if t==f&255{goto g
}
goto c
goto c
}
func Fn29645(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var z,A,B,i,j,C,c,D,E,F,k,G,H,l,d,I int32
var n,o,J int32
var b,e,f,p,q int64
var g,h,r,s,K,t,L,u,v,w,N,x,y float64
_=I
if l2==0{goto a
}
z= *_i32(a,uint32(l3))
if z==0{goto b
}
c: *_i32(a,uint32(l1))=0
*_i64(a,uint32(l1)+8)=base.I64_extend_i32_u(l5<<4)
a:return
b:b= *_i64(a,uint32(l1)+24)
A=int32(*_u8(a,uint32(l4)+uint32(_consts[167])))
B=int32(*_u8(a,uint32(l4)+uint32(_consts[168])))
i=8
j=l1+i
C=m.G0
c=C-16
m.G0=c
D= *_i32(a,uint32(l0)+uint32(_consts[169]))
E=int32(*_u8(a,uint32(D)+140))
if E&i!=0{goto d
}
k=3
e:if b==0{goto f
}
g=base.F64_convert_i32_u(A*B)
h=base.F64_div(base.F64_convert_i64_s(b),g)
G= *_i32(a,uint32(l0)+68)
H=int32(*_i16(a,uint32(G)+2))
l=H>>(uint(k)%32)
r=base.F64_convert_i32_u(l)
if 1<l{goto g
}
s=float64(1)
h:K=Fn37884(m,base.F64_div(h,s))
a=m.M
Fn29535(m,l4,h,K,c)
a=m.M
t=float64(0)
L= *_f64(a,uint32(c))
u=base.F64_mul(L,g)
if base.F64_lt(u,t)!=0{goto i
}
v=u
j:d=base.I32_trunc_sat_f64_s(base.F64_add(v,float64(0.5)))
if d==0{goto k
}
w=float64(0)
N= *_f64(a,uint32(c)+8)
x=base.F64_mul(base.F64_mul(h,N),g)
if base.F64_lt(x,w)!=0{goto l
}
y=x
m:e=base.I64_trunc_sat_f64_s(base.F64_add(y,float64(0.5)))
f=int64(*_i32(a,uint32(l0)+uint32(_consts[171])))
I=base.B2i32(e<<7+(f*base.I64_extend_i32_s(d)+256)>>9<b<<11)
if e<<7+(f*base.I64_extend_i32_s(d)+256)>>9<b<<11{goto n
}
p=b<<4
o:if e<<7+(f*base.I64_extend_i32_s(d)+256)>>9<b<<11{goto p
}
n=0
q:q=p
o=n
r: *_i64(a,uint32(j))=q
*_i32(a,uint32(l1))=o
s:m.G0=c+16
J= *_i32(a,uint32(l3))
if J==0{goto a
}
goto c
d:F= *_i32(a,uint32(l0)+uint32(_consts[170]))
k=F-5
goto e
f: *_i64(a,uint32(j))=0
*_i32(a,uint32(l1))=0
goto s
g:s=base.F64_mul(r,r)
goto h
i:v=t
goto j
k:q=b<<4
o=0
goto r
l:y=w
goto m
n:p=e
goto o
p:n=d
goto q
}
func Fn29681(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,f,g,h,i,e int32
b= *_i32(a,uint32(l0))
c=2
d= *_i32(a,uint32(b+l1<<(uint(c)%32))+uint32(_consts[172]))
f= *_i32(a,uint32(b+d<<(uint(c)%32))+uint32(_consts[173]))
g= *_i32(a,uint32(l0)+uint32(_consts[174]))
if f==g{h= *_i32(a,uint32(l0)+uint32(_consts[175]))
i=int32(*_u8(a,uint32(d+b)+uint32(_consts[176])))
e=base.B2i32(i<h)
}else{e=0
}
return e
}
func Fn29862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var d,e,c,a,g,h,i,f int32
d=0
if d<l3{e=l3
c=l5
a=d
for{g=int32(*(*uint8)(unsafe.Add(b,uint32(l2+a))))
h=int32(*(*uint8)(unsafe.Add(b,uint32(l0+a))))
i=int32(*(*uint8)(unsafe.Add(b,uint32(l1+a))))
*(*int32)(unsafe.Add(b,uint32(c)))=g|(h<<16|i<<8)| -16777216
f=e-1
if f!=0{e=f
c=c+4
a=l4+a
continue
}
break
break
}
}else{}
return
}
func Fn29941(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,f,g,e int32
if 0<l1{c=l0
a=l2
for{d= *(*int32)(unsafe.Add(b,uint32(c)))
*(*uint8)(unsafe.Add(b,uint32(a+2)))=uint8(d)
f=int32(uint32(d)>>8)
*(*uint8)(unsafe.Add(b,uint32(a+1)))=uint8(f)
g=int32(uint32(d)>>16)
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(g)
e=c+4
if uint32(e)<uint32(l0+l1<<2){c=e
a=a+3
continue
}
break
break
}
}else{}
return
}
func Fn29945(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,f,g,e int32
if 0<l1{c=l0
a=l2
for{d= *(*int32)(unsafe.Add(b,uint32(c)))
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(d)
f=int32(uint32(d)>>16)
*(*uint8)(unsafe.Add(b,uint32(a+2)))=uint8(f)
g=int32(uint32(d)>>8)
*(*uint8)(unsafe.Add(b,uint32(a+1)))=uint8(g)
e=c+4
if uint32(e)<uint32(l0+l1<<2){c=e
a=a+3
continue
}
break
break
}
}else{}
return
}
func Fn30127(m*base.Module,l0 int32){a:=m.M
var s,B,b,t,C,u,f,g,h,c,v,D,w,i,j,k int32
var d,x,E,y,l,n,o,e,z,F,A,p,q,r,G int32
if l0!=0{s=l0+2216
B= *_i32(a,uint32(s))
Fn38023(m,B)
a=m.M
*_i64(a,uint32(s))=0
b=l0+2120
t= *_i32(a,uint32(b)+12)
if t!=0{C= *_i32(a,uint32(b)+16)
*_i32(a,uint32(t))=C
}else{}
u=0
*_i32(a,uint32(b)+20)=u
f= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=l0+2128
*_i32(a,uint32(b)+8)=u
if f!=0{g=f
for{h= *_i32(a,uint32(g))
Fn38023(m,g)
a=m.M
*_i32(a,uint32(b)+16)=h
if h!=0{g=h
continue
}
break
break
}
}else{}
c=l0+2144
v= *_i32(a,uint32(c)+12)
if v!=0{D= *_i32(a,uint32(c)+16)
*_i32(a,uint32(v))=D
}else{}
w=0
*_i32(a,uint32(c)+20)=w
i= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+16)=i
*_i32(a,uint32(c)+12)=l0+2152
*_i32(a,uint32(c)+8)=w
if i!=0{j=i
for{k= *_i32(a,uint32(j))
Fn38023(m,j)
a=m.M
*_i32(a,uint32(c)+16)=k
if k!=0{j=k
continue
}
break
break
}
}else{}
d=l0+2168
x= *_i32(a,uint32(d)+12)
if x!=0{E= *_i32(a,uint32(d)+16)
*_i32(a,uint32(x))=E
}else{}
y=0
*_i32(a,uint32(d)+20)=y
l= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+16)=l
*_i32(a,uint32(d)+12)=l0+2176
*_i32(a,uint32(d)+8)=y
if l!=0{n=l
for{o= *_i32(a,uint32(n))
Fn38023(m,n)
a=m.M
*_i32(a,uint32(d)+16)=o
if o!=0{n=o
continue
}
break
break
}
}else{}
e=l0+2192
z= *_i32(a,uint32(e)+12)
if z!=0{F= *_i32(a,uint32(e)+16)
*_i32(a,uint32(z))=F
}else{}
A=0
*_i32(a,uint32(e)+20)=A
p= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+16)=p
*_i32(a,uint32(e)+12)=l0+2200
*_i32(a,uint32(e)+8)=A
if p!=0{q=p
for{r= *_i32(a,uint32(q))
Fn38023(m,q)
a=m.M
*_i32(a,uint32(e)+16)=r
if r!=0{q=r
continue
}
break
break
}
}else{}
G= *_i32(a,uint32(l0)+24)
Fn38023(m,G)
a=m.M
*_i64(a,uint32(l0)+24)=0
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn30169(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int64
b= *_i64(a,uint32(l0)+16)
c= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=c
d= *_i64(a,uint32(l0)+8)
e= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=e
f= *_i64(a,uint32(l0))
g= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=g
*_i64(a,uint32(l1))=f
*_i64(a,uint32(l1)+16)=b
*_i64(a,uint32(l1)+8)=d
return
}
func Fn30181(m*base.Module,l0 int32){a:=m.M
var d,f,c,b,e,g int32
if l0==0{}else{d= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0))
Fn38023(m,f)
a=m.M
c=0
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0))=c
if d==c{}else{b=d
for{e= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(b))
Fn38023(m,g)
a=m.M
Fn38023(m,b)
a=m.M
if e!=0{b=e
continue
}
break
break
}
}
}
return
}
func Fn30209(m*base.Module,l0 int32){a:=m.M
var d,b,e,f,c,g int32
if l0!=0{d= *_i32(a,uint32(l0)+52)
if d!=0{b=d
for{e= *_i32(a,uint32(b)+56)
Fn38023(m,b)
a=m.M
if e!=0{b=e
continue
}
break
break
}
}else{}
f= *_i32(a,uint32(l0)+60)
if f!=0{c=f
for{g= *_i32(a,uint32(c)+8)
Fn38023(m,c)
a=m.M
if g!=0{c=g
continue
}
break
break
}
}else{}
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn30212(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,d,h,i,c int32
b=0
e= *_i32(a,uint32(l0)+20)
if e==b{return 1
}
f= *_i32(a,uint32(l0)+32)
if f<=0{c=b
}else{g= *_i32(a,uint32(l0)+36)
if g<=0{c=b
}else{d= *_i32(a,uint32(l0)+52)
if base.B2i32(d==0)&base.B2i32(e==2)!=0{c=b
}else{h= *_i32(a,uint32(d)+8)
if h<=0{c=b
}else{i= *_i32(a,uint32(d)+12)
c=base.B2i32(0<i)
}
}
}
}
return c
}
func Fn30537(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+420)
f= *_i32(a,uint32(l0)+84)
if f!=0{goto b
}
c:j= *_i32(a,uint32(b)+128)
*_i32(a,uint32(b)+128)=j+1
k=m.G0
m.G0=k+32
return
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(l0)+460)
h= *_i32(a,uint32(g)+12)
m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
i=m.ExcPending
if i==0{goto c
}
return
}
func Fn30610(m*base.Module,l0 int32)int32{a:=m.M
base.MemoryFill(m,l0+20,int32(0),int32(112))
*_i32(a,uint32(l0)+116)=129
*_i32(a,uint32(l0)+112)=25655264
*_i32(a,uint32(l0)+16)=19565
*_i32(a,uint32(l0)+12)=19566
*_i32(a,uint32(l0)+8)=19567
*_i32(a,uint32(l0)+4)=19568
*_i32(a,uint32(l0))=19569
return l0
}
func Fn30613(m*base.Module,l0 int32){b:=m.M
var c,d,e,a,f,g,h,i,j,k int32
_=j
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
a=e-224
m.G0=a
f= *(*int32)(unsafe.Add(b,uint32(l0)))
g= *(*int32)(unsafe.Add(b,uint32(f)+12))
m.T0[g].(func(*base.Module,int32,int32))(m,l0,a+16)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=a+16
i= *(*int32)(unsafe.Add(b,_consts[115]))
j=Fn37939(m,i,9742251,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
m.G0=a+224
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn30745(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,f,g,e int32
if l0==0{goto a
}
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(l0)))
if c==0{goto a
}
a=l0+4
d=c
b:f=Fn37990(m,d,l1)
b=m.M
if f==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:return 0
c:g= *(*int32)(unsafe.Add(b,uint32(a)))
return g
}
func Fn30775(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,i,b,j,c,d,e,k int32
f=m.G0
g=m.G4
if f-g<65536{goto a
}
h=m.G0
m.G0=h-32
if 0<l1{goto b
}
if l1!=0{goto c
}
d=0
d: *_i32(a,uint32(l2))=d
e=0
e:k=m.G0
m.G0=k+32
return e
a:base.Wasm_trap_unreachable()
for{}
b:i= *_i32(a,uint32(l0)+4)
b=m.T0[i].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
j=m.ExcPending
if j!=0{goto f
}
if b!=0{goto g
}
c=64
h: *_i32(a,uint32(l2))=c
e=b
goto e
f:return 0
g:c=0
goto h
c:d=6
goto d
}
func Fn30780(m*base.Module,l0 int32,l1 int32)int32{var b,h,c,d int32
var e,a,f,g,i int64
b=0
e=base.I64_extend_i32_s(l1)
h=base.B2i32(l1<b)
if l1<b{a=0-e
}else{a=e
}
if a==0{c=2147483647
}else{f=base.I64_extend_i32_s(l0)
if l0<0{g=0-f
}else{g=f
}
i=base.I64_div_u_s(g<<16+int64(uint64(a)>>1),a)
c=base.I32_wrap_i64(i)
}
if base.B2i32(l0<0)^h!=0{d=b-c
}else{d=c
}
return d
}
func Fn30820(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,b,c,h,i,j int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
g= *_i32(a,uint32(l0)+20)
if g==0{goto a
}
b= *_i32(a,uint32(l1))
if b==0{goto a
}
c= *_i32(a,uint32(l0)+28)
h= *_i32(a,uint32(c)+8)
m.T0[h].(func(*base.Module,int32,int32))(m,c,b)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
a: *_i32(a,uint32(l1))=0
j=m.G0
m.G0=j+32
return
b:base.Wasm_trap_unreachable()
for{}
c:return
}
func Fn31027(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,g,h,e,i,j,k,b int32
c=0
if l1==65535{b=c
goto a
}
if 391<=uint32(l1){goto b
}
e= *_i32(a,uint32(l0)+3080)
if e==0{b=c
goto a
}
i= *_i32(a,uint32(e)+20)
j=m.T0[i].(func(*base.Module,int32)int32)(m,l1)
a=m.M
k=m.ExcPending
if k!=0{goto c
}
b=j
a:return b
b:d=l1-391
f= *_i32(a,uint32(l0)+1356)
if uint32(f)<=uint32(d){b=c
goto a
}
g= *_i32(a,uint32(l0)+1360)
h= *_i32(a,uint32(g+d<<2))
return h
c:return 0
}
func Fn31062(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,g,h,c,d,e,i,j,a,k int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
c=11
d= *(*int32)(unsafe.Add(b,uint32(l0)+600))
if d==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(d)))
if e==0{a=c
goto a
}
i=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l0,l1)
b=m.M
j=m.ExcPending
if j!=0{goto c
}
a=i
a:k=m.G0
m.G0=k+32
return a
b:base.Wasm_trap_unreachable()
for{}
c:return 0
}
func Fn31076(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b= *_i32(a,uint32(l0)+760)
if b==0{goto a
}
d=6
e= *_i32(a,uint32(b)+1500)
if e==65535{c=d
goto b
}
f= *_i32(a,uint32(b)+20)
if uint32(f)<=uint32(l1){c=d
goto b
}
if l2==0{goto a
}
g= *_i32(a,uint32(b)+1188)
h=int32(*_u16(a,uint32(g+l1<<1)))
*_i32(a,uint32(l2))=h
a:c=0
b:return c
}
func Fn31213(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,b,O,f,g,P,Q,w,l,n,R,S,x,T,o,h int32
var i,p,c,U,V,W,X,d,y,z,A,e,B,j,C,q int32
var Y,Z,r,D,s,k,t,E,aa,ab,F,G,ac,H,I,J int32
var K,L,u,ad,v int32
N=m.G0
b=N-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
if 65535<uint32(l1){v=0
goto b
}
O=int32(*_u8(a,uint32(l0)+20))
if O&1!=0{goto g
}
ad=Fn31215(m,l0,b+12,0)
a=m.M
v=ad
b:m.G0=b+16
return v
g:f=0
g= *_i32(a,uint32(l0)+16)
P=int32(*_u8(a,uint32(g)+6))
Q=int32(*_u8(a,uint32(g)+7))
w=P<<8|Q
l=int32(uint32(w)>>1)
if l==f{goto h
}
n= *_i32(a,uint32(l0))
R= *_i32(a,uint32(n)+524)
S= *_i32(a,uint32(n)+528)
x=R+S
T= *_i32(a,uint32(b+12))
o=w&65534
h=T+f
i=g+14
p=f
c=g+o+16
i:U=int32(*_u8(a,uint32(i)))
V=int32(*_u8(a,uint32(i)+1))
W=int32(*_u8(a,uint32(c)))
X=int32(*_u8(a,uint32(c)+1))
d=W<<8|X
if uint32(d)<=uint32(h){goto j
}
u=0
c:v=u
goto b
h:u=0
goto c
d:u=L
goto c
e:L=K
goto d
k:K=0
goto e
j:y=2
z=65535
A=U<<8|V
if uint32(d)<uint32(h){goto l
}
e=d
m:B=c+o
j=B+o
if uint32(A)<uint32(e){goto a
}
C=int32(*_u16(a,uint32(B)))
q=8
Y=int32(*_u8(a,uint32(j)+1))
Z=int32(*_u8(a,uint32(j)))
r=Y|Z<<(uint(q)%32)
D=base.B2i32(d==z)&base.B2i32(A==z)&base.B2i32(uint32(l-1)<=uint32(p))&base.B2i32(r!=0)&base.B2i32(uint32(x)<uint32(r+j+2))
if D!=0{goto n
}
s=base.I32_extend16_s(C<<(uint(q)%32)|int32(uint32(C)>>(uint(q)%32)))
o:if D!=0{goto p
}
k=r
q:if k!=0{goto r
}
L=(e+s)&65535
goto d
l:e=h
goto m
a:J=p+1
if J!=l{h=e
i=i+y
p=J
c=c+y
goto i
}
goto k
n:s=1
goto o
f:K=I
goto e
p:k=0
goto q
r:if k==65535{goto a
}
t=k+j+(e-d)<<1
if uint32(x)<uint32(t){goto s
}
E=0
t:if E!=0{goto a
}
aa=int32(*_u8(a,uint32(t)+1))
ab=int32(*_u8(a,uint32(t)))
F=aa|ab<<8
if F==0{goto u
}
G=(F+s)&65535
ac= *_i32(a,uint32(n)+16)
if uint32(G)<uint32(ac){goto v
}
H=0
w:I=H
goto f
s:E=f
goto t
u:I=0
goto f
v:H=G
goto w
}
func Fn31258(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,c,i,j,k,l,d,n int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b)+584)
c= *_i32(a,uint32(h)+4)
if c==0{goto b
}
i= *_i32(a,uint32(b)+100)
j= *_i32(a,uint32(b)+16)
k=m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,i,l0,j,19963,0,b)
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
b:d=7
goto d
c:return 0
}
func Fn31263(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,i,c,j,k,l,n,o,d,p int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0)+28)
h= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(h)+12)
c=m.T0[i].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c!=0{goto c
}
k= *_i32(a,uint32(l0)+24)
l= *_i32(a,uint32(k)+12)
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,l0,l1)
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
a:return 0
c:d=c
goto d
}
func Fn31282(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+556)
b=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1751474532,l1,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto c
}
i=Fn30831(m,l1,25741088,l0+160)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=i
d:k=m.G0
m.G0=k+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=b
goto d
}
func Fn31292(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+556)
b=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1346587732,l1,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto c
}
i=Fn30831(m,l1,25741712,l0+620)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=i
d:k=m.G0
m.G0=k+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=b
goto d
}
func Fn31293(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,i,j,c,k int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
g= *_i32(a,uint32(l0)+556)
b=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1651008868,l1,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if b!=0{goto c
}
i=Fn30831(m,l1,25741088,l0+160)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
c=i
d:k=m.G0
m.G0=k+32
return c
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:c=b
goto d
}
func Fn31339(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,c,b,g,d,h,i,e,j int32
f= *_i32(a,uint32(l1)+4)
if f!=0{c=0
for{b=c+l2
g=255
*_u8(a,uint32(b+3))=uint8(g)
d=b+2
h=int32(*_u8(a,uint32(d)))
i=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(d))=uint8(i)
*_u8(a,uint32(b))=uint8(h)
e=c+4
j= *_i32(a,uint32(l1)+4)
if uint32(e)<uint32(j){c=e
continue
}
break
break
}
}else{}
return
}
func Fn31406(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,g,e,b,h,f,i int32
c= *_i32(a,uint32(l2))
d= *_i32(a,uint32(l2)+4)
g= *_i32(a,uint32(l0)+4)
if g!=0{goto a
}
e=0
b=16
h= *_i32(a,uint32(l0))
f=Fn31422(m,l0+base.B2i32(l1!=e)*36+b,(c+c>>31+32768)&-65536>>(uint(b)%32),(d+d>>31+32768)&-65536>>(uint(b)%32),h,e)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if f==0{goto a
}
*_i32(a,uint32(l0)+4)=f
a:return
b:return
}
func Fn31497(m*base.Module,l0 int32){a:=m.M
var d,b,e,f,g,h,i,j,c int32
d= *_i32(a,uint32(l0)+12)
if d== -559038737{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(l0))
Fn30730(m,b,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0))=0
g= *_i32(a,uint32(l0)+20)
Fn30730(m,b,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
i= *_i32(a,uint32(l0)+24)
Fn30730(m,b,i)
a=m.M
j=m.ExcPending
if j==0{c=0
*_i32(a,uint32(l0)+12)=c
*_i32(a,uint32(l0)+24)=c
goto c
}
a:return
}
func Fn31558(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,c,i,j,k,l,d,n int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
b= *_i32(a,uint32(l0))
h= *_i32(a,uint32(b)+488)
c= *_i32(a,uint32(h)+4)
if c==0{goto b
}
i= *_i32(a,uint32(b)+100)
j= *_i32(a,uint32(b)+420)
k=m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,i,l0,j,20220,0,b)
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
b:d=7
goto d
c:return 0
}
func Fn31590(m*base.Module,l0 int32,l1 int32)int32{h:=m.M
var a,e,b,c,d,f,g int32
a= *(*int32)(unsafe.Add(h,uint32(l0)))
e=2147483647
b=a&e
c= *(*int32)(unsafe.Add(h,uint32(l1)))
d=c&e
if b==d{if uint32(c)<uint32(a){return 1
}
if uint32(a)<uint32(c){f= -1
}else{f=0
}
return f
}
if uint32(d)<uint32(b){return 1
}
if uint32(b)<uint32(d){g= -1
}else{g=0
}
return g
}
func Fn31627(m*base.Module,l0 int32){a:=m.M
var b,c,g,d,h,e,f int32
b=0
c= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(c))=1
*_i32(a,uint32(l0)+8)=b
g= *_i32(a,uint32(c))
d=base.B2i32(g!=b)
*_i32(a,uint32(l0))=d
h= *_i32(a,uint32(l0)+4)
e=h-d
if e<=b{}else{f=e<<2
if f==0{}else{base.MemoryFill(m,c+d<<2,int32(0),f)
}
}
return
}
func Fn31664(m*base.Module)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
b= *(*int32)(unsafe.Add(a,_consts[177]))
if b!=0{goto b
}
c: *(*int32)(unsafe.Add(a,_consts[178]))=0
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
if h==0{*(*int32)(unsafe.Add(a,_consts[177]))=0
goto c
}
return 0
}
func Fn31672(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f,g,h,i int32
c= *_i32(a,uint32(l2))
if c<=0{goto b
}
if l1==0{goto a
}
g= *_i32(a,uint32(l1))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,l1)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
a:return
b:b= *_i32(a,uint32(l0))
if b!=0{goto d
}
e: *_i32(a,uint32(l0))=l1
if l1!=0{goto a
}
*_i32(a,uint32(l2))=7
return
d:d= *_i32(a,uint32(b))
e= *_i32(a,uint32(d)+4)
m.T0[e].(func(*base.Module,int32))(m,b)
a=m.M
f=m.ExcPending
if f==0{goto e
}
c:return
}
func Fn31737(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,i,d,e,f,g,j,h,k,b int32
c=0
i= *_i32(a,uint32(l2))
if c<i{b=c
goto a
}
d=int32(*_i8(a,uint32(l0)+123))
if d==0{goto b
}
e=int32(*_i8(a,uint32(l0)+102))
f=0
if f<e{goto c
}
g=f
d:if d<=g{goto b
}
h=96
e:k= *_i32(a,uint32(h+l0))
b=k
a:return b
b:j=int32(*_i8(a,uint32(l0)+102))
if j<=0{b=l1
goto a
}
h=12
goto e
c:g=e
goto d
}
func Fn31789(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,c,g,h,i,d,j,k,l,n,b int32
e=Fn31686(m,l0,22,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
c=0
g= *_i32(a,uint32(l1))
if c<g{b=c
goto b
}
if e!=0{goto c
}
l=Fn31720(m,l0,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b=l
b:return b
a:return 0
c:h=Fn31686(m,l0,2,l1)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=0
j= *_i32(a,uint32(l1))
if d<j{b=d
goto b
}
k= *_i32(a,uint32(h<<2)+uint32(_consts[179]))
return k
}
func Fn31878(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,g,c,h,i,d,j,k int32
_,_=h,j
a=Fn34278(m,112)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:f=0
*(*uint8)(unsafe.Add(b,uint32(a)+8))=uint8(f)
*(*int32)(unsafe.Add(b,uint32(a)))=25837944
g= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(a)+4))=g
c=12
h=Fn34402(m,a+c,l0+c)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=25837528
d=48
j=Fn35514(m,a+d,l0+d)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
goto b
goto b
}
func Fn31947(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,d,c,f,g,h int32
e=m.G0
a=e-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+112))
if d!=0{goto b
}
c:Fn35503(m,l1)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
d:m.G0=a+16
return l1
b:c=0
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
Fn32451(m,d+752,c,c,l1,a+12)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(b,uint32(a)+12))
if g<=0{goto d
}
goto c
a:return 0
}
func Fn31949(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,a,c,d,f,g,h int32
e=m.G0
a=e-16
m.G0=a
c= *(*int32)(unsafe.Add(b,uint32(l0)+112))
if c!=0{goto b
}
c:Fn35503(m,l1)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
d:m.G0=a+16
return l1
b:d=0
*(*int32)(unsafe.Add(b,uint32(a)+12))=d
Fn32451(m,c+752,d,1,l1,a+12)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(b,uint32(a)+12))
if g<=0{goto d
}
goto c
a:return 0
}
func Fn32083(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,g,d,n,e,o,p,q,r,c,f,h int32
var s int32
i=m.G0
b=i-16
m.G0=b
j= *_i32(a,uint32(l1)+124)
k= *_i32(a,uint32(l1)+4)
l=int32(*_u8(a,uint32(l1)))
if l!=0{goto c
}
g=l1+4
d: *_i32(a,uint32(b)+12)=j<<1+g
d= *_i32(a,uint32(l1)+128)
n=8
*_u16(a,uint32(l0)+4)=uint16(n)
*_i32(a,uint32(l0))=26254004
e= *_i32(a,uint32(b+12))
if e==0{goto e
}
if d< -1{goto a
}
if 1&base.B2i32(d== -1)!=0{goto a
}
if d!= -1{c=d
f=8
goto f
}
q=Fn35766(m,e)
a=m.M
r=int32(*_u16(a,uint32(l0)+4))
c=q
f=r
f:if c<=1023{goto g
}
*_i32(a,uint32(l0)+8)=c
h=f| -32
h: *_i32(a,uint32(l0)+16)=e
*_u16(a,uint32(l0)+4)=uint16(h)
*_i32(a,uint32(l0)+12)=c+0
b:s= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=s
m.G0=b+16
return
c:g=k
goto d
e:o=2
*_u16(a,uint32(l0)+4)=uint16(o)
goto b
a:p=1
*_u16(a,uint32(l0)+4)=uint16(p)
*_i64(a,uint32(l0)+12)=0
goto b
g:h=f&31|c<<5
goto h
}
func Fn32091(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,h,i,c,j,k,l,n,o,p int32
_=n
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
b=l0+4
g= *_i32(a,uint32(b)+124)
h= *_i32(a,uint32(b)+4)
i=int32(*_u8(a,uint32(b)))
if i!=0{c=h
}else{c=l0+8
}
j= *_i32(a,uint32(b)+128)
k= *_i32(a,uint32(l1))
l= *_i32(a,uint32(k)+20)
n=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,l1,g<<1+c,j)
a=m.M
o=m.ExcPending
if o!=0{return 0
}
p=m.G0
m.G0=p+32
return l1
}
}
func Fn32112(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,b,p,q,r,g,c,s,t,h,i,u,v,e,w int32
var x int32
var y,z,j,A int64
var d,k,l,f float64
_=s
n=Fn33573(m,l1)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
b=Fn31666(m,l0,n,l1,l2)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
q=1
*_u16(a,uint32(b)+248)=uint16(q)
*_i64(a,uint32(b)+240)=6794640561433
*_i64(a,uint32(b)+232)= -4420782155791597568
*_i32(a,uint32(b))=25842684
r=m.G0
g=16
c=r-g
m.G0=c
s=Fn37732(m,c)
a=m.M
y= *_i64(a,uint32(c))
z= *_i64(a,uint32(c)+8)
m.G0=c+g
j=1000
A=base.I64_div_s(z,j)
d=base.F64_convert_i64_s(y*j+A)
t= *_i32(a,uint32(l2))
if t<=0{goto d
}
a:return b
b:return 0
e: *_i32(a,uint32(l2))=1
goto a
d:k=float64(1.838821689216e+17)
if base.F64_gt(d,k)!=0{goto f
}
l=float64(-1.84303902528e+17)
if base.F64_lt(d,l)!=0{goto g
}
u=Fn34592(m,d)
a=m.M
if u!=0{goto e
}
v=int32(*_u8(a,uint32(b)+140))
f=d
e=v
c: *_f64(a,uint32(b)+128)=f
w=e&240|9
*_u8(a,uint32(b)+140)=uint8(w)
base.MemoryFill(m,b+4,int32(0),int32(120))
x=2
*_u8(a,uint32(b)+124)=uint8(x)
goto a
f:h=int32(*_u8(a,uint32(b)+140))
if h&16!=0{f=k
e=h
goto c
}
*_i32(a,uint32(l2))=1
goto a
g:i=int32(*_u8(a,uint32(b)+140))
if i&16!=0{f=l
e=i
goto c
}
*_i32(a,uint32(l2))=1
goto a
}
func Fn32253(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25849108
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
func Fn32308(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
_=i
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25852212
b= *_i32(a,uint32(l0)+104)
if b!=0{goto b
}
c:i=Fn32044(m,l0+8)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k=m.G0
m.G0=k+32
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
d:return 0
}
func Fn32323(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,h,c,i,d,e,j,k int32
b= *_i32(a,uint32(l0)+248)
if b!=0{goto b
}
c:g= *_i32(a,uint32(l0)+192)
if g!=0{goto d
}
e:Fn35503(m,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return l1
d:c=0
i= *_i32(a,uint32(l0)+128)
d=int32(*_i16(a,uint32(l0)+124))
if d<c{goto f
}
e=d>>5
g:j=Fn35560(m,l1,l0+120,c,e)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return j
b:f= *_i32(a,uint32(b)+24)
if f!=0{goto e
}
goto c
a:return 0
f:e=i
goto g
}
func Fn32348(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25852604
b= *_i32(a,uint32(l0)+112)
if b!=0{goto c
}
d:i=Fn35751(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn33742(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto d
}
a:return
}
func Fn32371(m*base.Module,l0 int32,l1 int64){c:=m.M
var d,e,a,f int32
var b,g int64
d=0
*(*int32)(unsafe.Add(c,uint32(l0)))=d
if l1!=0{b=l1
e=d
a=l0+4
for{*(*int32)(unsafe.Add(c,uint32(a)))=base.I32_wrap_i64(b)&268435455
f=e+1
g=int64(uint64(b)>>28)
if g!=0{b=g
e=f
a=a+4
continue
}
break
break
}
*(*uint16)(unsafe.Add(c,uint32(l0)))=uint16(f)
}else{}
return
}
func Fn32397(m*base.Module,l0 int32){a:=m.M
var d,e,f,g,h,b int32
var c int64
d=0
*_u8(a,uint32(l0)+16)=uint8(d)
*_i64(a,uint32(l0)+36)=0
e=int32(*_u8(a,uint32(l0)+56))
if e==1{goto a
}
b:b=0
*_i32(a,uint32(l0)+44)=b
*_i32(a,uint32(l0)+32)=b
c=0
*_i64(a,uint32(l0)+24)=c
*_u8(a,uint32(l0)+17)=uint8(b)
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0)+48)=c
return
a:f= *_i32(a,uint32(l0)+48)
Fn34280(m,f)
a=m.M
g=m.ExcPending
if g==0{h=0
*_u8(a,uint32(l0)+56)=uint8(h)
goto b
}
return
}
func Fn32552(m*base.Module,l0 int32)int32{a:=m.M
var h,U,l,d,n,V,b,W,y,z,o,f,q,A,B,X int32
var r,s,Y,C,Z,aa,D,E,ab,F,G,t,ac,ad,ae,af int32
var H,i,e,k,ag,c,ah,I,J,p,g,u,K,L,ai,v int32
var w,aj,N,ak,al,O,P,am,Q,R,x,an,ao,ap,aq,S int32
var j,T int32
var ar,as,at,au int64
h=0
U=m.G0
l=U-16
m.G0=l
*_i32(a,uint32(l)+12)=h
*_i32(a,uint32(l)+8)=25895776
d=l0+4
n=l+12
V=m.G0
b=V-48
m.G0=b
W= *_i32(a,uint32(d)+8)
y=int32(*_i16(a,uint32(d)+4))
if y<h{goto e
}
z=y>>5
f:if z==0{i=h
goto a
}
o=h
f=0
q=h
A=h
B=h
g:if f<0{goto h
}
if f!=0{goto i
}
ab= *_i32(a,uint32(d)+8)
F=int32(*_i16(a,uint32(d)+4))
if F<0{goto j
}
G=F>>5
k:if G<=0{i=o
goto a
}
c: *_i32(a,uint32(b)+20)=A
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+28)=B
*_i32(a,uint32(b)+24)=q
ar= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=ar
as= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=as
Fn32357(m,b+32,b,d,n)
a=m.M
t=0
ac= *_i32(a,uint32(n))
if t<ac{i=t
goto a
}
ad= *_i32(a,uint32(b)+40)
ae= *_i32(a,uint32(b)+36)
af= *_i32(a,uint32(b)+32)
H= *_i32(a,uint32(b)+44)
if H!= -2{o=t
f=af
q=ad
A=ae
B=H
goto g
}
i=1
a:m.G0=b+48
if i==0{goto l
}
T=1
m:m.G0=l+16
return T
e:z=W
goto f
h:i=o
goto a
i:switch q{case 0:default:goto c
case 2:goto n
}
aa= *_i32(a,uint32(d)+8)
D=int32(*_i16(a,uint32(d)+4))
if D<0{goto o
}
E=D>>5
p:if f<E{goto c
}
i=o
goto a
n:X= *_i32(a,uint32(d)+8)
r=int32(*_i16(a,uint32(d)+4))
if r<0{goto q
}
s=r>>5
r:if uint32(s)<=uint32(f){goto c
}
if f!=s-1{goto c
}
Y= *_i32(a,uint32(d)+16)
if r&2!=0{goto s
}
C=Y
t:Z=int32(*_u16(a,uint32(f<<1+C)))
if Z!=39{goto c
}
i=0
goto a
q:s=X
goto r
s:C=l0+10
goto t
o:E=aa
goto p
j:G=ab
goto k
l:e=l0+68
k=0
ag=m.G0
c=ag-48
m.G0=c
ah= *_i32(a,uint32(e)+8)
I=int32(*_i16(a,uint32(e)+4))
if I<k{goto u
}
J=I>>5
v:if J==0{j=k
goto b
}
p=k
g=0
u=k
K=k
L=k
w:if g<0{goto x
}
if g!=0{goto y
}
am= *_i32(a,uint32(e)+8)
Q=int32(*_i16(a,uint32(e)+4))
if Q<0{goto z
}
R=Q>>5
A:if R<=0{j=p
goto b
}
d: *_i32(a,uint32(c)+20)=K
*_i32(a,uint32(c)+16)=g
*_i32(a,uint32(c)+28)=L
*_i32(a,uint32(c)+24)=u
at= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c))=at
au= *_i64(a,uint32(c)+24)
*_i64(a,uint32(c)+8)=au
Fn32357(m,c+32,c,e,n)
a=m.M
x=0
an= *_i32(a,uint32(n))
if x<an{j=x
goto b
}
ao= *_i32(a,uint32(c)+40)
ap= *_i32(a,uint32(c)+36)
aq= *_i32(a,uint32(c)+32)
S= *_i32(a,uint32(c)+44)
if S!= -2{p=x
g=aq
u=ao
K=ap
L=S
goto w
}
j=1
b:m.G0=c+48
T=j
goto m
u:J=ah
goto v
x:j=p
goto b
y:switch u{case 0:default:goto d
case 2:goto B
}
al= *_i32(a,uint32(e)+8)
O=int32(*_i16(a,uint32(e)+4))
if O<0{goto C
}
P=O>>5
D:if g<P{goto d
}
j=p
goto b
B:ai= *_i32(a,uint32(e)+8)
v=int32(*_i16(a,uint32(e)+4))
if v<0{goto E
}
w=v>>5
F:if uint32(w)<=uint32(g){goto d
}
if g!=w-1{goto d
}
aj= *_i32(a,uint32(e)+16)
if v&2!=0{goto G
}
N=aj
H:ak=int32(*_u16(a,uint32(g<<1+N)))
if ak!=39{goto d
}
j=0
goto b
E:w=ai
goto F
G:N=l0+74
goto H
C:P=al
goto D
z:R=am
goto A
}
func Fn32593(m*base.Module)int32{a:=m.M
var b,e,f,g,c,h,i,j,d int32
b= *(*int32)(unsafe.Add(a,_consts[180]))
if b!=0{goto c
}
d: *(*int32)(unsafe.Add(a,_consts[180]))=0
c= *(*int32)(unsafe.Add(a,_consts[181]))
if c!=0{goto e
}
b:d=0
*(*int32)(unsafe.Add(a,_consts[182]))=d
*(*int32)(unsafe.Add(a,_consts[181]))=d
return 1
c:e=Fn35414(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn33742(m,e)
a=m.M
g=m.ExcPending
if g==0{goto d
}
a:return 0
e:h=Fn35414(m,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn33742(m,h)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn32625(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25858052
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
func Fn32861(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
_,_,_,_,_=b,d,f,h,j
*_i32(a,uint32(l0))=25864048
b=Fn35521(m,l0+376)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+312)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+240)=25864188
f=Fn35521(m,l0+244)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn32844(m,l0+68)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn35521(m,l0+4)
a=m.M
k=m.ExcPending
if k==0{return l0
}
a:return 0
}
func Fn32862(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l int32
_,_,_,_,_=b,d,f,h,j
*_i32(a,uint32(l0))=25864048
b=Fn35521(m,l0+376)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+312)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+240)=25864188
f=Fn35521(m,l0+244)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn32844(m,l0+68)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn35521(m,l0+4)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn33742(m,l0)
a=m.M
l=m.ExcPending
if l==0{return
}
a:return
}
func Fn32894(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,d,b,e,f,k,g,l,c,n,o,p,q,r,s int32
var t,u,h,v int32
_=u
i=int32(*_u8(a,uint32(l1)+4))
if i==0{goto b
}
c:return
b:j=m.G0
d=16
b=j-d
m.G0=b
e=0
f=l0+4
k= *_i32(a,uint32(f))
g=e-k
l=m.G0
c=l-d
m.G0=c
n= *_i32(a,uint32(l1)+12)
if n==e{goto a
}
o= *_i32(a,uint32(l1)+8)
p=Fn34595(m,o,g,l1+8)
a=m.M
q= *_i32(a,uint32(l1)+32)
r=Fn34595(m,q,g,l1+32)
a=m.M
if(p|r)&255!=0{goto a
}
s= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(l1)+12)
u=Fn34595(m,s,t,c+12)
a=m.M
a:m.G0=c+16
h= *_i32(a,uint32(f)+4)
if h!=0{goto d
}
e:m.G0=b+16
goto c
d: *_i32(a,uint32(b)+12)=0
Fn32406(m,l1,h,b+12)
a=m.M
v=m.ExcPending
if v==0{goto e
}
return
}
func Fn32924(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,b,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto c
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25866456
Fn32925(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b= *_i32(a,uint32(l0)+100)
if b!=0{goto d
}
b:j=Fn33564(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return j
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn32934(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,d,b,i,c,j,k,l,n,o int32
var p,q,e,r int64
_=j
f=m.G0
g=m.G4
if f-g<65536{base.Wasm_trap_unreachable()
for{}
}else{h=m.G0
d=16
b=h-d
m.G0=b
*_i32(a,uint32(b)+12)=0
i=m.G0
c=i-d
m.G0=c
j=Fn37732(m,c)
a=m.M
p= *_i64(a,uint32(c))
q= *_i64(a,uint32(c)+8)
m.G0=c+d
e=1000
r=base.I64_div_s(q,e)
k= *_i32(a,uint32(l0))
l= *_i32(a,uint32(k)+24)
m.T0[l].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,l0,base.F64_convert_i64_s(p*e+r),0,b+8,b+4,b+12)
a=m.M
n=m.ExcPending
if n!=0{return 0
}
o= *_i32(a,uint32(b)+8)
m.G0=b+16
return o
}
}
func Fn32973(m*base.Module,l0 int32,l1 int32)int64{var d,a,b,e,f,g,h,i int64
var j,c,k int32
if l0==0{return 0
}
d=base.I64_extend_i32_u(l0)
if l1&1!=0{a=d
}else{a=1
}
j=int32(uint32(l1)>>1)
if j!=0{c=j
b=d
e=a
for{f=b*b
if c&1!=0{g=f
}else{g=1
}
h=g*e
k=int32(uint32(c)>>1)&32767
if k!=0{c=k
b=f
e=h
continue
}
break
break
}
i=h
}else{i=a
}
return i
}
func Fn32976(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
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
Fn33742(m,l0)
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
func Fn32990(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
var j int64
b= *_i32(a,uint32(l5))
if b<=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0)+24)
if c==0{goto c
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+32)
j=m.T0[f].(func(*base.Module,int32,int64)int64)(m,l0,l1)
a=m.M
g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+4)
Fn33079(m,g,j,l2,h+l3,l4,l5)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
goto b
c:Fn32982(m,l0,l1,l2,l3,l4,l5)
a=m.M
d=m.ExcPending
if d==0{return
}
d:return
}
func Fn32991(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
var k float64
b= *_i32(a,uint32(l5))
if b<=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0)+24)
if c==0{goto d
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+36)
k=m.T0[f].(func(*base.Module,int32,float64)float64)(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l0)+4)
Fn33080(m,h,k,l2,i+l3,l4,l5)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto c
d:Fn32983(m,l0,l1,l2,l3,l4,l5)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn33045(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,c int32
b=192
if l1&b!=b{goto a
}
switch l1&15-10{case 0:goto b
case 1:goto c
default:case 3:c= -1
goto d
}
a:c=l1
d:return c
c:f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(f))
return g
b:d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(d+int32(uint32(l1)>>11)&2097148))
return e
}
func Fn33117(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,e,i,d,j,c,f,g,k,l int32
h=m.G0
b=h-16
m.G0=b
e= *_i32(a,uint32(l1)+4)
if e==0{goto a
}
Fn33116(m,l0,e,l2)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
c:m.G0=b+16
return
a: *_i32(a,uint32(b)+12)=25874288
i=8
*_u16(a,uint32(l0)+4)=uint16(i)
*_i32(a,uint32(l0))=26254004
d= *_i32(a,uint32(b+12))
if d==0{goto d
}
c=Fn35766(m,d)
a=m.M
f=int32(*_u16(a,uint32(l0)+4))
if c<=1023{goto e
}
*_i32(a,uint32(l0)+8)=c
g=f| -32
f: *_i32(a,uint32(l0)+16)=d
*_u16(a,uint32(l0)+4)=uint16(g)
*_i32(a,uint32(l0)+12)=c+1
g:k= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=k
goto c
d:j=2
*_u16(a,uint32(l0)+4)=uint16(j)
goto g
e:g=f&31|c<<5
goto f
b:return
}
func Fn33154(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,b int32
c= *_i32(a,uint32(l3))
if c<=0{goto a
}
b:return
c: *_i32(a,uint32(l0)+16)=b|l1<<4
return
a:d= *_i32(a,uint32(l0)+16)
b=d& -113
if uint32(l1)<4{goto c
}
if l1!= -1{*_i32(a,uint32(l3))=1
goto b
}
*_i32(a,uint32(l0)+16)=b|l2&112
return
}
func Fn33211(m*base.Module,l0 int32)int64{var a int32
var b,c int64
a=l0&255
if uint32(a)<=191{return base.I64_extend_i32_u(a<<8)|(base.I64_extend_i32_u(l0<<16&-16777216)|base.I64_extend_i32_u(l0&-65536)<<32)
}
b=base.I64_extend_i32_u(l0& -256)
if l0&15==1{c=b<<32|83887360
}else{c=b
}
return c
}
func Fn33340(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25880268
b= *_i32(a,uint32(l0)+112)
if b!=0{goto c
}
d:i=Fn35751(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn33742(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto d
}
a:return
}
func Fn33461(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,b,d,e int32
switch l2-1{case 0:a=152
b=148
case 1:a=160
b=156
default:a=144
b=140
}
d= *(*int32)(unsafe.Add(c,uint32(l0+a)))
*(*int32)(unsafe.Add(c,uint32(l1)))=d
e= *(*int32)(unsafe.Add(c,uint32(l0+b)))
return e
}
func Fn33480(m*base.Module)int32{a:=m.M
var b,c,f,g,d,h,i,e,j int32
b= *(*int32)(unsafe.Add(a,_consts[183]))
c= *_i32(a,uint32(b)+4)
if c!=0{goto c
}
d=b
d:h= *_i32(a,uint32(d))
Fn35245(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[183]))
if e!=0{goto e
}
b: *(*int32)(unsafe.Add(a,_consts[183]))=0
return 1
c:Fn33742(m,c)
a=m.M
f=m.ExcPending
if f==0{g= *(*int32)(unsafe.Add(a,_consts[183]))
d=g
goto d
}
a:return 0
e:Fn33742(m,e)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto b
goto b
}
func Fn33525(m*base.Module,l0 int32)int32{a:=m.M
var f,b,g,c,d,h,e,i int32
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=0
Fn35368(m,28248444)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c= *_i32(a,uint32(l0)+324)
if c==0{goto b
}
e=c
c:i= *(*int32)(unsafe.Add(a,_consts[184]))
Fn37808(m,i)
a=m.M
m.G0=b+16
return e
a:return 0
b:d=Fn33608(m,l0+284,b+12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+324)=d
e=d
goto c
}
func Fn33544(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,b,i,c,e,j,f,k,g int32
h= *_i32(a,uint32(l0)+4)
d=h+l1
b= *_i32(a,uint32(l0))
i= *_i32(a,uint32(b)+8)
c=int32(*_i16(a,uint32(b)+4))
if c<0{e=i
}else{e=c>>5
}
if uint32(d)<uint32(e){j= *_i32(a,uint32(b)+16)
if c&2!=0{f=b+6
}else{f=j
}
k=int32(*_u16(a,uint32(d<<1+f)))
g=k
}else{g=65535
}
return g
}
func Fn33567(m*base.Module,l0 int32)int32{a:=m.M
var g,b,d,h,e,i,f,j,k,l,n,o,c int32
g=m.G0
b=g-16
m.G0=b
*_i32(a,uint32(b)+12)=0
d=Fn33568(m,l0,b+12)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if d!=0{c=d
goto b
}
e=Fn33569(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if e!=0{c=e
goto b
}
f=Fn33561(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(f))
l= *_i32(a,uint32(k)+48)
n=m.T0[l].(func(*base.Module,int32)int32)(m,f)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c=n
b:m.G0=b+16
return c
a:return 0
}
func Fn33631(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,i,c,d,j,g,k,l,n,e,h,o,b int32
f=0
i= *_i32(a,uint32(l3))
if f<i{b=f
goto a
}
c=1
d= *_i32(a,uint32(l2))
if d==0{b=c
goto a
}
j=int32(*_u8(a,uint32(l2)+10))
if j!=0{goto b
}
h=d
c:o= *_i32(a,uint32(l0)+4)
if l1<=o{b=c
goto a
}
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0)+8)=h
b=c
a:return b
b:g=0
k= *_i32(a,uint32(d)+4)
if k<=g{e=g
goto d
}
l= *_i32(a,uint32(d)+12)
n= *_i32(a,uint32(l+0))
e=n
d:if e==0{b=c
goto a
}
h=e
goto c
}
func Fn33636(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,c,f,g,h,i,j,k,d int32
e=0
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
if b==c{return 1
}
if b==0{d=e
}else{if c==0{d=e
}else{f= *_i32(a,uint32(b))
g= *_i32(a,uint32(c))
if f!=g{d=e
}else{h= *_i32(a,uint32(b)+4)
i= *_i32(a,uint32(c)+4)
if h!=i{d=e
}else{j=int32(*_u8(a,uint32(b)+8))
k=int32(*_u8(a,uint32(c)+8))
d=base.B2i32(j==k)
}
}
}
}
return d
}
func Fn33682(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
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
if k==0{d=b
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
func Fn33697(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25886576
b= *_i32(a,uint32(l0)+120)
if b!=0{goto c
}
d:i=Fn35751(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn33742(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto d
}
a:return
}
func Fn33833(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,c,b,d,e,f,j,k,l,n int32
_=k
g=m.G0
h=m.G4
if g-h<65536{base.Wasm_trap_unreachable()
for{}
}else{i=m.G0
m.G0=i-32
c=0
*_i32(a,uint32(l0)+360)=c
*_i32(a,uint32(l0)+16)=c
b= *_i32(a,uint32(l0)+364)
if b!=0{*_i32(a,uint32(b)+132)=0
d=int32(*_u16(a,uint32(b)+8))
if d&1!=0{e=2
}else{e=d&30
}
*_u16(a,uint32(b)+8)=uint16(e)
}else{}
f= *_i32(a,uint32(l0)+376)
j= *_i32(a,uint32(f)+28)
k=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,f,l1,0)
a=m.M
l=m.ExcPending
if l!=0{return
}
*_i32(a,uint32(l0)+380)=0
*_i32(a,uint32(l0)+384)=l1
n=m.G0
m.G0=n+32
return
}
}
func Fn33844(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,c,e,f,g int32
d=m.G0
a=d-16
m.G0=a
c=Fn35679(m,0,8540669,l1)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
*(*int32)(unsafe.Add(b,uint32(a)+8))=25888536
Fn35664(m,c,8540675,a+8,l1)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if c!=0{goto c
}
b:m.G0=a+16
return
a:return
c:Fn35641(m,c)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn33933(m*base.Module,l0 int32)int32{a:=m.M
var c,g,d,e,h,b,i,f,j int32
c=380
g=int32(*_u8(a,uint32(l0)+472))
if g!=0{b=c
goto a
}
d= *_i32(a,uint32(l0)+376)
e= *_i32(a,uint32(l0)+392)
if d==e{b=c
goto a
}
h= *_i32(a,uint32(l0)+380)
if h==d{f=e
goto b
}
b=396
a:i= *_i32(a,uint32(l0+b))
f=i
b:j= *_i32(a,uint32(l0)+388)
return(f-j)>>1
}
func Fn33946(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,f,o,d,e,g,h,b,p,q,r,y,s,i,c int32
var t,z,A,u,v,B,w,k,j,x int32
l= *_i32(a,uint32(l0)+380)
if l==0{goto d
}
n=l-1
*_i32(a,uint32(l0)+380)=n
f= *_i32(a,uint32(l0)+376)
o=int32(*_i8(a,uint32(f+n)))
d=o&255
if o<0{goto e
}
x=d
f:return x
d:return-1
e:e=l0+380
if d&192!=128{goto a
}
g= *_i32(a,uint32(e))
if g<=0{goto a
}
h=g-1
b=int32(*_u8(a,uint32(f+h)))
if uint32((b+62)&255)<=50{goto g
}
if h<=0{goto a
}
if-65<base.I32_extend8_s(b){goto a
}
s=d&63
i=g-2
c=int32(*_u8(a,uint32(f+i)))
if uint32((c+32)&255)<=20{goto h
}
if i<=0{goto a
}
if-65<base.I32_extend8_s(c){goto a
}
u=g-3
v=int32(*_u8(a,uint32(f+u)))
if 4<uint32((v+16)&255){goto a
}
B=int32(*_u8(a,uint32(int32(uint32(c)>>4))+uint32(_consts[185])))
w=v&7
if int32(uint32(B)>>(uint(w)%32))&1==0{goto a
}
*_i32(a,uint32(e))=u
k=c<<12&258048|w<<18|(b<<6&4032|s)
c:j=k
b:x=j
goto f
i:k=65533
goto c
a:goto i
g:if uint32(b)<=223{goto j
}
if uint32(b)<=239{goto k
}
q=b&7
r=int32(uint32(d)>>4)&11+26275337
l:y=int32(*_u8(a,uint32(r)))
if int32(uint32(y)>>(uint(q)%32))&1==0{goto a
}
*_i32(a,uint32(e))=h
j=65533
goto b
j: *_i32(a,uint32(e))=h
j=d&63|b<<6-12288
goto b
k:p=5
q=int32(uint32(d)>>(uint(p)%32))&p
r=b&15+9432376
goto l
h:if uint32(c)<=239{goto m
}
A=int32(*_u8(a,uint32(int32(uint32(b)>>4))+uint32(_consts[185])))
if int32(uint32(A)>>(uint(c&7)%32))&1==0{goto a
}
*_i32(a,uint32(e))=i
j=65533
goto b
m:t=c&15
z=int32(*_u8(a,uint32(t)+uint32(_consts[186])))
if int32(uint32(z)>>(uint(int32(uint32(b)>>5))%32))&1==0{goto a
}
*_i32(a,uint32(e))=i
k=b<<6&4032|t<<12|s
goto c
}
func Fn33987(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25890268
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:i= *_i32(a,uint32(l0)+8)
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k=m.G0
m.G0=k+32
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
d:return 0
}
func Fn33988(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25890268
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
d:i= *_i32(a,uint32(l0)+8)
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn33742(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=m.G0
m.G0=l+32
return
b:base.Wasm_trap_unreachable()
for{}
c:f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+4)
m.T0[g].(func(*base.Module,int32))(m,b)
a=m.M
h=m.ExcPending
if h==0{goto d
}
a:return
}
func Fn34019(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c,e,f int32
var g,h int64
_=e
b=Fn34278(m,92)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c:return b
a:return 0
b: *_i32(a,uint32(b)+8)=25890616
*_i32(a,uint32(b)+4)=25890584
*_i32(a,uint32(b))=25890520
c=12
e=Fn35514(m,b+c,l0+c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(b)+76)=g
h= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(b)+84)=h
goto c
}
func Fn34034(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0)+4)=25890764
*_i32(a,uint32(l0))=25890712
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
func Fn34035(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,c,b,g,h,i,j int32
d=m.G0
e=m.G4
if d-e<65536{goto a
}
f=m.G0
m.G0=f-32
*_i32(a,uint32(l0))=25890764
c=l0-4
*_i32(a,uint32(c))=25890712
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:j=m.G0
m.G0=j+32
return c
a:base.Wasm_trap_unreachable()
for{}
b:g= *_i32(a,uint32(b))
h= *_i32(a,uint32(g)+4)
m.T0[h].(func(*base.Module,int32))(m,b)
a=m.M
i=m.ExcPending
if i==0{goto c
}
return 0
}
func Fn34036(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0)+4)=25890764
*_i32(a,uint32(l0))=25890712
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
func Fn34043(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,j,c,k,l,n,o,p,d,q int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+12)
if h==0{goto c
}
b= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+16)
c=m.T0[j].(func(*base.Module,int32)int32)(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+16)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=base.B2i32(o!=0)
d:q=m.G0
m.G0=q+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:d=1
goto d
a:return 0
}
func Fn34044(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,b,i,j,c,k,l,n,o,p,d,q int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
h= *_i32(a,uint32(l0)+8)
if h==0{goto c
}
b= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+16)
c=m.T0[j].(func(*base.Module,int32)int32)(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(c))
n= *_i32(a,uint32(l)+16)
o=m.T0[n].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
d=base.B2i32(o!=0)
d:q=m.G0
m.G0=q+32
return d
b:base.Wasm_trap_unreachable()
for{}
c:d=1
goto d
a:return 0
}
func Fn34058(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,b,i,e,j,k,l,n,o,p,q int32
var d int64
_=p
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
c=h-160
m.G0=c
b=c+8
d=0
*_i64(a,uint32(b)+24)=d
i=0
*_u8(a,uint32(b)+20)=uint8(i)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=c+60
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
e= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(e))
k= *_i32(a,uint32(j)+64)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,e,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn35434(m,l1,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35414(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
m.G0=c+160
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn34059(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,h,c,b,i,e,j,k,l,n,o,p,q int32
var d int64
_=p
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
c=h-160
m.G0=c
b=c+8
d=0
*_i64(a,uint32(b)+24)=d
i=0
*_u8(a,uint32(b)+20)=uint8(i)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=c+60
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
e= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(e))
k= *_i32(a,uint32(j)+64)
l=m.T0[k].(func(*base.Module,int32,int32)int32)(m,e,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn35434(m,l1,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn35414(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
m.G0=c+160
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn34146(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,b,g int32
var h,i int64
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
b=Fn34278(m,16)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e: *_i32(a,uint32(d)+76)=b
goto c
d:h= *(*int64)(unsafe.Add(a,_consts[187]))
*_i64(a,uint32(b)+8)=h
i= *(*int64)(unsafe.Add(a,_consts[188]))
*_i64(a,uint32(b))=i
goto e
}
func Fn34147(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,b,g int32
var h,i int64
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
b=Fn34278(m,16)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e: *_i32(a,uint32(d)+76)=b
goto c
d:h= *(*int64)(unsafe.Add(a,_consts[189]))
*_i64(a,uint32(b)+8)=h
i= *(*int64)(unsafe.Add(a,_consts[190]))
*_i64(a,uint32(b))=i
goto e
}
func Fn34167(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
_=i
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25894384
b= *_i32(a,uint32(l0)+68)
if b!=0{goto b
}
c:i=Fn35521(m,l0+4)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k=m.G0
m.G0=k+32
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
d:return 0
}
func Fn34209(m*base.Module)int32{a:=m.M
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
c: *(*int32)(unsafe.Add(a,_consts[192]))=0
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
if h==0{*(*int32)(unsafe.Add(a,_consts[191]))=0
goto c
}
return 0
}
func Fn34235(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,c,h,i,j,k,l int32
*_i32(a,uint32(l0))=25895464
b= *_i32(a,uint32(l0)+8)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+12)
if c!=0{goto e
}
b:i= *_i32(a,uint32(l0)+24)
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn34847(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
return k
c:d=int32(*_u8(a,uint32(b)+8))
if d!=0{goto f
}
g:Fn33742(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto d
f:e= *_i32(a,uint32(b))
Fn34280(m,e)
a=m.M
f=m.ExcPending
if f==0{goto g
}
a:return 0
e:Fn33742(m,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn34268(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,g,b,c,h,i int32
if l0==l1{goto a
}
d= *_i32(a,uint32(l2))
if 0<d{goto a
}
e= *_i32(a,uint32(l1)+52)
f=Fn34269(m,l0,e+1,0,l2)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
if f==0{goto a
}
b= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+52)=b
c=b+1
if c==0{goto a
}
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l1))
base.MemoryCopy(m,h,i,c)
a:return
b:return
}
func Fn34280(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0!=25895744{goto c
}
a:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *(*int32)(unsafe.Add(a,_consts[193]))
if b==0{Fn38023(m,l0)
a=m.M
goto a
}
f= *(*int32)(unsafe.Add(a,_consts[194]))
m.T0[b].(func(*base.Module,int32,int32))(m,f,l0)
a=m.M
g=m.ExcPending
if g==0{goto a
}
return
}
func Fn34357(m*base.Module)int32{a:=m.M
var d,e,c,f,g,b int32
d= *(*int32)(unsafe.Add(a,_consts[195]))
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
c=0
*(*int32)(unsafe.Add(a,_consts[196]))=c
*(*int32)(unsafe.Add(a,_consts[195]))=c
f= *(*int32)(unsafe.Add(a,_consts[197]))
Fn34280(m,f)
a=m.M
g=m.ExcPending
if g==0{b=0
*(*int32)(unsafe.Add(a,_consts[198]))=b
*(*int32)(unsafe.Add(a,_consts[197]))=b
*(*int32)(unsafe.Add(a,_consts[199]))=b
return 1
}
a:return 0
}
func Fn34377(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,b,c,d,h,i,j,k,l,n,o int32
_=n
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
b=g-48
m.G0=b
c=0
d=Fn34401(m,b+12,l1,c,c,c)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i)+24)
k=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,l0,d,l2)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n=Fn34397(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
m.G0=b+48
return k
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn34431(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,i,b,j,f,c,g,h,d int32
e=0
i= *_i32(a,uint32(l2))
if e<i{goto a
}
b= *_i32(a,uint32(l0)+116)
j=int32(*_u8(a,uint32(b)))
if j==0{goto a
}
f=Fn37997(m,b)
a=m.M
*_i32(a,uint32(l0)+116)=b+f+1
if l1!=0{g=b
h=f
goto b
}
d=b
c:return d
b: *_i32(a,uint32(l1))=h
d=g
goto c
a:c=0
if l1==c{d=c
goto c
}
g=c
h=e
goto b
}
func Fn34471(m*base.Module,l0 int32){a:=m.M
var v,b,f,c,n,w,g,o,x,p,q,h,d,i,e,r int32
var y,j,s,z,t,u,k,l,A,B int32
v= *_i32(a,uint32(l0)+24)
if v==0{b= *_i32(a,uint32(l0))
f=Fn37997(m,b)
a=m.M
c=0
if b==c{h=c
}else{if f<=0{h=c
}else{n=32
w=base.I32_div_s(f-n,n)
g=b
o=c
for{x=int32(*_u8(a,uint32(g)))
p=x+o*37
q=g+w+1
if uint32(q)<uint32(b+f){g=q
o=p
continue
}
break
break
}
h=p
}
}
d= *_i32(a,uint32(l0)+4)
i=Fn37997(m,d)
a=m.M
e=0
if d==e{k=e
}else{if i<=0{k=e
}else{r=32
y=base.I32_div_s(i-r,r)
j=d
s=e
for{z=int32(*_u8(a,uint32(j)))
t=z+s*37
u=j+y+1
if uint32(u)<uint32(d+i){j=u
s=t
continue
}
break
break
}
k=t
}
}
l=37
A= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+24)=((k+h*l)*l+A)*l+B
}else{}
return
}
func Fn34481(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var i,f,p,d,g,q,j,h,k,a,l,e,r,n,o,b int32
i=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+12)))
f=base.I32_extend16_s(i)
if i&17!=0{d=0
goto b
}
if f&2!=0{d=l0+14
goto b
}
p= *(*int32)(unsafe.Add(c,uint32(l0)+24))
d=p
b:g=d+l1<<1
q= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if f<0{goto c
}
j=f>>5
d:h=j-l1
if h<=0{b=g
goto a
}
k=1
a=g
l=h+k
e:e=int32(*(*uint16)(unsafe.Add(c,uint32(a))))
if 256<=uint32(e){goto f
}
r=int32(*(*uint8)(unsafe.Add(c,uint32(e)+uint32(_consts[200]))))
if r&4==0{b=a
goto a
}
g:n=1
o=l-n
if n<o{a=a+2
l=o
goto e
}
b=g+h<<(uint(k)%32)
a:return(b-d)>>1
c:j=q
goto d
f:if uint32((e-8234)&65535)<65508{b=a
goto a
}
if 24<=uint32((e-8208)&65535){goto g
}
b=a
goto a
}
func Fn34749(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
_=i
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
*_i32(a,uint32(l0))=25987524
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c:i=Fn35521(m,l0+8)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
k=m.G0
m.G0=k+32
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
d:return 0
}
func Fn34808(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1))
if b==25{goto a
}
if 0<b{goto b
}
c:c= *_i32(a,uint32(l0)+108)
d= *_i32(a,uint32(c)+72)
*_i32(a,uint32(l0)+140)=0
*_i32(a,uint32(l0)+112)=d
Fn34759(m,c,l0+116,l1)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
b:return
a: *_i32(a,uint32(l1))=0
goto c
d:return
}
func Fn34838(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var e,a,f,g,h,i,b,j,k,l,n,o,p,q,c,d int32
_=p
e=m.G0
a=e+ -64
m.G0=a
f=Fn34834(m,l1)
g=m.ExcPending
if g!=0{goto a
}
h=Fn35426(m,f,l0)
i=m.ExcPending
if i!=0{goto a
}
if h==0{goto b
}
d=l1
c:m.G0=a- -64
return d
a:return 0
b:b=Fn35514(m,a,l0)
j=m.ExcPending
if j!=0{goto a
}
k=Fn34834(m,l2)
l=m.ExcPending
if l!=0{goto a
}
n=Fn35426(m,k,b)
o=m.ExcPending
if o!=0{goto a
}
p=Fn35521(m,b)
q=m.ExcPending
if q!=0{goto a
}
if n!=0{goto d
}
c= -1
e:d=c
goto c
d:c=l2
goto e
}
func Fn34845(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,c,r,k,b,s,l,t,d,e,f,n,o,p,g,q int32
var h,i int32
j=0
c= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l1)+4)
if c!=r{i=j
goto a
}
if c==0{goto c
}
k= *_i32(a,uint32(l0))
b=c-1
s=int32(*_u8(a,uint32(k+b)))
l= *_i32(a,uint32(l1))
t=int32(*_u8(a,uint32(l+b)))
if s!=t{i=j
goto a
}
d=0
if b==d{h=d
goto b
}
e=k
f=l
n=b
d:o=int32(*_u8(a,uint32(e)))
p=int32(*_u8(a,uint32(f)))
if o==p{goto e
}
h=o-p
b:i=base.B2i32(h==0)
a:return i
c:return 1
e:g=1
q=n-g
if q!=0{e=e+g
f=f+g
n=q
goto d
}
h=d
goto b
}
func Fn34858(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h,i,j,k,l,n,o int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+20)
m.T0[g].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(j)+68)
l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l1,i,0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+8)=l
o=m.G0
m.G0=o+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn34894(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var d,c,a,e,f,g,h,i int32
_=e
d=m.G0
c=112
a=d-c
m.G0=a
base.MemoryFill(m,a,int32(0),c)
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
*(*int32)(unsafe.Add(b,uint32(a)))=878368812
e=Fn35804(m,a,l1,base.I64_extend_i32_s(l2),l3)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *(*int32)(unsafe.Add(b,uint32(l0)))
h= *(*int32)(unsafe.Add(b,uint32(g)+32))
m.T0[h].(func(*base.Module,int32,int32,int32))(m,l0,a,l3)
b=m.M
i=m.ExcPending
if i==0{m.G0=a+112
return
}
a:return
}
func Fn34949(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,c,h,b,d,i,e,j,f int32
g= *_i32(a,uint32(l0)+72)
c= *_i32(a,uint32(g+l1<<3))
h= *_i32(a,uint32(l0)+16)
b=int32(*_i16(a,uint32(l0)+12))
if b<0{d=h
}else{d=b>>5
}
if uint32(c)<uint32(d){i= *_i32(a,uint32(l0)+24)
if b&2!=0{e=l0+14
}else{e=i
}
j=int32(*_u16(a,uint32(c<<1+e)))
f=j
}else{f=65535
}
return f
}
func Fn34950(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,h,c,i,b,d,j,e,k,f int32
g= *_i32(a,uint32(l0)+72)
h= *_i32(a,uint32(g+l1<<3))
c=l2+h+1
i= *_i32(a,uint32(l0)+16)
b=int32(*_i16(a,uint32(l0)+12))
if b<0{d=i
}else{d=b>>5
}
if uint32(c)<uint32(d){j= *_i32(a,uint32(l0)+24)
if b&2!=0{e=l0+14
}else{e=j
}
k=int32(*_u16(a,uint32(c<<1+e)))
f=k
}else{f=65535
}
return f
}
func Fn35003(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,d,e,f,g int32
c= *_i32(a,uint32(l3))
if c<=0{goto a
}
b:return
a:b=int32(*_i8(a,uint32(l0)+61))
if b<=0{goto c
}
e=int32(*_i8(a,uint32(l2)))
if e<b{goto d
}
if b!=0{goto e
}
f:g=int32(*_u8(a,uint32(l0)+61))
*_u8(a,uint32(l2))=uint8(g)
goto b
c:d=0
*_u8(a,uint32(l2))=uint8(d)
return
d: *_i32(a,uint32(l3))=8
return
e:f= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,l1,f,b)
goto f
}
func Fn35070(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,g,f,h,i,j int32
c=0
d= *_i32(a,uint32(l0)+8)
if d==c{goto a
}
b=c
b:e= *_i32(a,uint32(b+d))
if e!=0{goto c
}
d:f=b+4
if f!=80{b=f
goto b
}
h=int32(*_u8(a,uint32(l0)+34))
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+8)
Fn34280(m,i)
a=m.M
j=m.ExcPending
if j!=0{goto e
}
*_i32(a,uint32(l0)+8)=0
a:return
c:Fn35031(m,e)
a=m.M
g=m.ExcPending
if g==0{goto d
}
e:return
}
func Fn35098(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+28)
b=c&15
if uint32(b)<=2{if b!=2{}else{d=int32(*_u8(a,uint32(l1)+8))
if d!=0{}else{*_i32(a,uint32(l0)+24)=26235996
e= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(e))=65023
}
}
*_i64(a,uint32(l0)+48)=4294967296
return
}
*_i32(a,uint32(l2))=1
return
}
func Fn35234(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,g,b,h,i,c,j int32
d=m.G0
e=m.G4
if d-e<65536{goto b
}
f=m.G0
m.G0=f-32
if l0==0{goto a
}
g= *_i32(a,uint32(l1))
if 0<g{goto a
}
b= *_i32(a,uint32(l0)+12)
if b!=0{goto c
}
*_i32(a,uint32(l1))=16
a:c= -1
d:j=m.G0
m.G0=j+32
return c
b:base.Wasm_trap_unreachable()
for{}
c:h=m.T0[b].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i==0{c=h
goto d
}
return 0
}
func Fn35239(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b,g,h int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0==0{goto a
}
f= *_i32(a,uint32(l1))
if 0<f{goto a
}
b= *_i32(a,uint32(l0)+24)
if b!=0{goto c
}
*_i32(a,uint32(l1))=16
a:h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
c:m.T0[b].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
g=m.ExcPending
if g==0{goto a
}
return
}
func Fn35255(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+24))=l1
*(*int32)(unsafe.Add(b,uint32(a)+20))=l2
*(*int32)(unsafe.Add(b,uint32(a)+16))=l1
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn35253(m,a+28,l0,a+16,a+12,2,l3)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+32
return
}
func Fn35256(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+24))=l1
*(*int32)(unsafe.Add(b,uint32(a)+20))=l2
*(*int32)(unsafe.Add(b,uint32(a)+16))=l1
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn35253(m,a+28,l0,a+16,a+12,1,l3)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+32
return
}
func Fn35257(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+24))=l1
*(*int32)(unsafe.Add(b,uint32(a)+20))=l2
*(*int32)(unsafe.Add(b,uint32(a)+16))=l1
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn35253(m,a+28,l0,a+16,a+12,0,l3)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+32
return
}
func Fn35258(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-32
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+24))=l1
*(*int32)(unsafe.Add(b,uint32(a)+20))=l2
*(*int32)(unsafe.Add(b,uint32(a)+16))=l1
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn35253(m,a+28,l0,a+16,a+12,5,l3)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+32
return
}
func Fn35290(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f,g,h,i,j,k int32
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0)+4)
if c!=0{goto d
}
e:Fn34280(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto c
d:d= *_i32(a,uint32(c)+4)
if d!=0{goto f
}
g:Fn34280(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto e
f:b=d
h:e= *_i32(a,uint32(b)+4)
f=int32(*_u8(a,uint32(b)+12))
if f!=0{goto i
}
j:Fn34280(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if e!=0{b=e
goto h
}
goto g
i:g= *_i32(a,uint32(b))
Fn34280(m,g)
a=m.M
h=m.ExcPending
if h==0{goto j
}
a:return
}
func Fn35576(m*base.Module,l0 int32)int32{a:=m.M
var l,c,e,n,o,f,b,p,q,d,g,r,h,i,j,s int32
var t,k int32
_=s
l=m.G0
c=l+ -64
m.G0=c
e= *_i32(a,uint32(l0))
if e==0{goto b
}
n=Fn35514(m,c,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
b=Fn35574(m,n,1,f,f,22932)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+16)
d=int32(*_i16(a,uint32(b)+4))
if d&2!=0{goto c
}
g=q
d:r= *_i32(a,uint32(b)+8)
if d<0{goto e
}
h=d>>5
f:i=Fn35782(m,g,h)
a=m.M
if uint32(i)<=1{goto g
}
j=i
h:s=Fn35521(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
k=j
i:m.G0=c- -64
return k
b:k=0
goto i
a:return 0
c:g=b+6
goto d
e:h=r
goto f
g:j=1
goto h
}
func Fn35601(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,b,e,g,h,i,j,k,l,n,d int32
c=0
f=m.G0
b=f-16
m.G0=b
*_i32(a,uint32(b)+12)=c
e=Fn34499(m,b+12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(b)+12)
if 0<h{d=c
goto b
}
i=Fn34558(m,e,b+12)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i==0{d=c
goto b
}
k= *_i32(a,uint32(e)+52)
l= *_i32(a,uint32(k)+4)
n=Fn35193(m,l,l1)
a=m.M
d=base.B2i32(int32(uint32(n^-1)>>31)!=0)
b:m.G0=b+16
return d
a:return 0
}
func Fn35640(m*base.Module,l0 int32)int32{base.MemoryFill(m,l0,int32(0),int32(112))
return l0
}
func Fn35706(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j,k int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+40)
m.T0[h].(func(*base.Module,int32,int32,int32))(m,b,l0,l3)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn35707(m,f,b,l1,l2,l3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
m.G0=b+16
return j
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn35781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,f,c,d int32
if l3==0{goto a
}
if l2<0{goto a
}
e= *_i32(a,uint32(l3))
if 0<e{goto a
}
if l2<l1{goto b
}
if l1==l2{goto c
}
c=15
d:d=c
e: *_i32(a,uint32(l3))=d
a:return l2
b:b=0
*_u8(a,uint32(l0+l2))=uint8(b)
f= *_i32(a,uint32(l3))
if f== -124{d=b
goto e
}
goto a
c:c= -124
goto d
}
func Fn35782(m*base.Module,l0 int32,l1 int32)int32{k:=m.M
var a,d,i,e,b,f,j,g,h,c int32
a=0
if l0==a{c=a
}else{d=32
i=base.I32_div_s(l1-d,d)
if l1<=0{c=a
}else{e=1
b=l0
f=a
for{j=int32(*(*uint16)(unsafe.Add(k,uint32(b))))
g=j+f*37
h=b+(i<<(uint(e)%32)+2)
if uint32(h)<uint32(l0+l1<<(uint(e)%32)){b=h
f=g
continue
}
break
break
}
c=g
}
}
return c
}
func Fn35814(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,f,c,g,h,i,j int32
_=h
b=Fn35807(m,l0,l1,l3)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if l2==0{goto b
}
e= *_i32(a,uint32(l3))
if 0<e{goto b
}
f= *_i32(a,uint32(l1)+60)
c=Fn34278(m,64)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c!=0{goto d
}
c: *_i32(a,uint32(b)+60)=c
j= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=j|40
b:return b
a:return 0
d:h=Fn35514(m,c,f)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto c
goto c
}
func Fn35870(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,f int32
var d int64
b=0
d=0
*_i64(a,uint32(l0)+4)=d
*_i64(a,uint32(l0)+12)=d
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0))=26276404
e= *_i32(a,uint32(l1))
if e<=b{goto a
}
b:return l0
a:c=Fn34278(m,32)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
*_i32(a,uint32(l0)+12)=c
if c==0{goto d
}
*_i32(a,uint32(l0)+8)=8
goto b
c:return 0
d: *_i32(a,uint32(l1))=7
return l0
}
func Fn35911(m*base.Module,l0 int32){a:=m.M
var d,e,b,c,f,g,h int32
d=int32(*(*uint8)(unsafe.Add(a,_consts[201])))
if d&1!=0{goto b
}
c:if l0==0{goto d
}
b=l0
e:c= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(b)+8)
Fn36070(m,f,1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn36083(m,b,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=0{b=c
goto e
}
return
b:Fn36001(m,1,9762353,0)
a=m.M
e=m.ExcPending
if e==0{goto c
}
a:return
d:return
}
func Fn36033(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,u,h,i,c,v,w,x,j,k,l,y,z,n,d int32
var A,B,C,o,p,q,D,E,r,F,G,H,e,b,I,s int32
var J,K,L,t int32
f=1
g=l2+f
if l1!=0{goto e
}
b=base.B2i32(g<=0)
a:switch b-2{case 0:goto f
case 1:goto g
default:case 5:t=f
goto h
}
t=0
h:return t
g:K=int32(*_u8(a,uint32(l0)+20))
L=K|2
*_u8(a,uint32(l0)+20)=uint8(L)
return 1
f:I=int32(*_u8(a,uint32(l0)+20))
s=1
J=I|s
*_u8(a,uint32(l0)+20)=uint8(J)
return s
e:if 0<g{e=0
goto b
}
u= *_i32(a,uint32(l1))
if u!=0{goto i
}
h= *_i32(a,uint32(l1)+124)
switch h-1{case 0:e=h
goto b
case 1:goto c
default:}
i= *_i32(a,uint32(l1)+52)
if i==3{goto j
}
n=i
k:if n==2{goto l
}
m:E= *_i32(a,uint32(l1)+52)
r=E-4
if uint32(r)<5{goto n
}
d:F=int32(*_u8(a,uint32(l1)+72))
if F&2==0{goto c
}
G= *_i32(a,uint32(l1)+304)
if G!=0{goto c
}
b=6
goto a
b:b=e
goto a
i:b=1
goto a
n:H=int32(*_u8(a,uint32(r)+uint32(_consts[202])))
e=H
goto b
c:b=5
goto a
j:c= *_i32(a,uint32(l1)+40)
v=Fn17203(m,c,1)
a=m.M
if v!=0{goto o
}
w=Fn17203(m,c,2)
a=m.M
if w!=0{goto p
}
x=Fn17203(m,c,4)
a=m.M
if x!=0{goto q
}
y= *_i32(a,uint32(l1))
if y!=0{goto d
}
z= *_i32(a,uint32(l1)+52)
n=z
goto k
o:b=2
goto a
p:b=3
goto a
q:j= *_i32(a,uint32(c)+32)
if j==3{goto r
}
k=5
s:if j==2{goto t
}
l=k
u:b=l
goto a
r:k=8
goto s
t:l=7
goto u
l:d= *_i32(a,uint32(l1)+44)
A=Fn17203(m,d,2)
a=m.M
if A!=0{goto v
}
B=Fn17203(m,d,1)
a=m.M
if B!=0{goto w
}
C=Fn17203(m,d,4)
a=m.M
if C!=0{goto x
}
D= *_i32(a,uint32(l1))
if D!=0{goto d
}
goto m
v:b=3
goto a
w:b=2
goto a
x:o= *_i32(a,uint32(d)+32)
if o==3{goto y
}
p=5
z:if o==2{goto A
}
q=p
B:b=q
goto a
y:p=8
goto z
A:q=7
goto B
}
func Fn36050(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_=d
if l0!=0{goto b
}
Fn37790(m,9260818,9125277,1585,8902962)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9260281,9125277,1586,8902962)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+12)
if b==0{goto c
}
c= *_i32(a,uint32(b))
d=Fn16462(m,c)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn36054(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,h,i,j,e,f,k,g,l,d int32
c=0
if l0==c{goto b
}
b=l0
c:h= *_i32(a,uint32(b))
i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(h))
e=i-j
if e!=0{goto d
}
l= *_i32(a,uint32(b))
d=l
a:return d
b:return 0
d:f=base.B2i32(0<e)
k=int32(*_u8(a,uint32(b+f)+12))
if k!=0{d=c
goto a
}
g= *_i32(a,uint32(b+f<<2)+4)
if g!=0{b=g
goto c
}
d=c
goto a
}
func Fn36075(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
var e int64
if l0!=0{goto b
}
Fn37790(m,9260470,9125207,458,8507574)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560245,9125207,459,8507574)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b=int32(*_u16(a,uint32(l0)))
if b!=2{goto c
}
e= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(l0)+24)=e
*_i32(a,uint32(l0)+36)=0
return
a:return
}
func Fn36095(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,b,c,i,j,d int32
e=0
if l0==e{goto b
}
h=Fn37997(m,l0)
a=m.M
b=h+1
if b==0{d=e
goto a
}
c=Fn38022(m,b)
a=m.M
if c==0{goto c
}
if b==0{d=c
goto a
}
base.MemoryCopy(m,c,l0,b)
d=c
a:return d
b:f=Fn36077(m)
a=m.M
g=m.ExcPending
if g==0{*_i32(a,uint32(f))=1
return 0
}
d:return 0
c:i=Fn36077(m)
a=m.M
j=m.ExcPending
if j!=0{goto d
}
*_i32(a,uint32(i))=2
return 0
}
func Fn36107(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
Fn37790(m,9260818,9130324,463,9089629)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560280,9130324,464,9089629)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+4)
c=int32(*_u16(a,uint32(b)))
if c!=3{goto c
}
d= *_i32(a,uint32(b)+12)
e=Fn14034(m,d,l1,l2)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
}
func Fn36108(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
Fn37790(m,9260818,9130324,500,8889801)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560280,9130324,501,8889801)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+4)
c=int32(*_u16(a,uint32(b)))
if c!=3{goto c
}
d= *_i32(a,uint32(b)+12)
e=Fn14037(m,d,l1,l2)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
}
func Fn36111(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
Fn37790(m,9260818,9130324,719,9089654)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560280,9130324,720,9089654)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+4)
c=int32(*_u16(a,uint32(b)))
if c!=3{goto c
}
d= *_i32(a,uint32(b)+12)
e=Fn14034(m,d,l1,l2)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
}
func Fn36112(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
if l0!=0{goto b
}
Fn37790(m,9260818,9130324,746,8889817)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9560280,9130324,747,8889817)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+4)
c=int32(*_u16(a,uint32(b)))
if c!=3{goto c
}
d= *_i32(a,uint32(b)+12)
e=Fn14037(m,d,l1,l2)
a=m.M
f=m.ExcPending
if f==0{return e
}
a:return 0
}
func Fn36114(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c,e,f,g int32
_=f
if l0!=0{goto b
}
Fn37790(m,9260818,9130324,795,8687136)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:if l1!=0{goto c
}
b=9155365
d:d=Fn37997(m,b)
a=m.M
c=Fn36086(m,d+1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+12)=c
if c==0{goto e
}
f=Fn37985(m,c,b)
a=m.M
return 0
c:b=l1
goto d
a:return 0
e:return-1
}
func Fn36115(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
if l0!=0{goto b
}
Fn37790(m,9260818,9130324,809,8874154)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn37790(m,9260281,9130324,810,8874154)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:b= *_i32(a,uint32(l0)+12)
if b==0{goto c
}
if b!=0{goto d
}
e:c=0
*_i32(a,uint32(l0)+12)=c
return c
d:Fn38023(m,b)
a=m.M
goto e
a:return 0
}
func Fn36243(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{f:=m.M
var a,d,g,b,h,e,c int32
if l2==0{goto a
}
if l3<=0{c=l2
goto b
}
a=l2
d=l3+1
c:if uint32(a)<=uint32(l1){goto a
}
g= *(*int32)(unsafe.Add(f,uint32(l0)+56))
b=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l1,a-1)
f=m.M
h=m.ExcPending
if h!=0{goto d
}
if b==0{goto a
}
e=d-1
if 2<=e{a=b
d=e
goto c
}
c=b
b:return c
a:c=0
goto b
d:return 0
}
func Fn36281(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
*_i32(a,uint32(l1))=0
if 629<=uint32(l0){goto a
}
c=l0<<2+26283520
b:f= *_i32(a,uint32(c))
*_i32(a,uint32(l2))=f
d=0
c:return d
a:b=l0-629
e= *(*int32)(unsafe.Add(a,_consts[203]))
if e<=b{d= -6
goto c
}
c=b<<3+28253252
goto b
}
func Fn36293(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,f,d int32
*_i32(a,uint32(l1))=128
if 629<=uint32(l0){goto a
}
c=l0<<2+26283520
b:f= *_i32(a,uint32(c))
*_i32(a,uint32(l2))=f
d=0
c:return d
a:b=l0-629
e= *(*int32)(unsafe.Add(a,_consts[203]))
if e<=b{d= -6
goto c
}
c=b<<3+28253252
goto b
}
func Fn36298(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c,e,f int32
b=int32(*_u8(a,uint32(l0)))
if b&252==216{d=int32(*_u8(a,uint32(l0)+3))
c=int32(*_u8(a,uint32(l0)+1))
e=int32(*_u8(a,uint32(l0)+2))
return d|(b<<18|c<<10&196608)+(e+c<<2&252)<<8-56613888
}
f=int32(*_u8(a,uint32(l0)+1))
return f|b<<8
}
func Fn36301(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,f,g,h,i,c,j,k int32
b= *_i32(a,uint32(l1))
d=int32(*_i8(a,uint32(b)+1))
if d<0{goto a
}
e=int32(*_u8(a,uint32(b)))
if e==0{f=0
*_u8(a,uint32(l3))=uint8(f)
g=int32(*_u8(a,uint32(b)+1))
h=int32(*_u8(a,uint32(g)+uint32(_consts[204])))
*_u8(a,uint32(l3)+1)=uint8(h)
i= *_i32(a,uint32(l1))
c=2
*_i32(a,uint32(l1))=i+c
return c
}
a:j=Fn36274(m,27952848,l0,l1,l2,l3)
a=m.M
k=m.ExcPending
if k==0{return j
}
return 0
}
func Fn36303(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,f,c,g,d,b int32
if uint32(l1)<=uint32(l0){b=l1
}else{a=l1-base.B2i32((l1-l0)&-2147483647==1)
f=int32(*(*uint8)(unsafe.Add(e,uint32(a))))
if f&252!=220{b=a
}else{if uint32(a)<=uint32(l0+1){b=a
}else{c=a-2
g=int32(*(*uint8)(unsafe.Add(e,uint32(c))))
if g&252==216{d=c
}else{d=a
}
b=d
}
}
}
return b
}
func Fn36308(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b=int32(*_u8(a,uint32(l0)))
c=int32(*_u8(a,uint32(l0)+1))
if c&252==216{d=int32(*_u8(a,uint32(l0)+2))
e=int32(*_u8(a,uint32(l0)+3))
return d|(b<<10&196608|c<<18)+(e+b<<2&252)<<8-56613888
}
return c<<8|b
}
func Fn36342(m*base.Module,l0 int32)int32{d:=m.M
var b,e,c,f,a int32
if uint32(l0)<=255{goto c
}
if 65535<uint32(l0){goto a
}
c=2
f= *(*int32)(unsafe.Add(d,uint32(int32(uint32(l0)>>6)&67108860)+uint32(_consts[205])))
if f==c{a=c
goto b
}
a:a= -400
b:return a
c:b=1
e= *(*int32)(unsafe.Add(d,uint32(l0<<2)+uint32(_consts[205])))
if e!=b{goto a
}
a=b
goto b
}
func Fn36436(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
m.G0=e-32
if l0!=0{goto c
}
a:i=m.G0
m.G0=i+32
return
b:base.Wasm_trap_unreachable()
for{}
c:b= *_i32(a,uint32(l0))
if b==0{Fn38023(m,l0)
a=m.M
goto a
}
f= *_i32(a,uint32(b)+508)
g= *_i32(a,uint32(b)+496)
m.T0[g].(func(*base.Module,int32,int32,int32))(m,b,l0,f)
a=m.M
h=m.ExcPending
if h==0{goto a
}
return
}
func Fn36487(m*base.Module,l0 int32)int32{a:=m.M
var f,c int64
var g,h,i,d,j,k,l,b,e int32
if l0==0{goto b
}
f= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l0)+112)=f+1
g=int32(*_u8(a,uint32(l0)))
if g&4!=0{goto c
}
d:if l0==0{goto e
}
i= *_i32(a,uint32(l0)+36)
d=i
f:if d==0{goto g
}
Fn36466(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b=l0+128
e=0
*_i32(a,uint32(b)+16)=e
Fn36559(m,l0+164)
a=m.M
c=0
*_i64(a,uint32(b)+24)=c
*_i32(a,uint32(b))=e
*_i64(a,uint32(b)+56)= -1
*_i64(a,uint32(b)+8)=c
return 0
b:return 38
c:Fn36511(m,l0)
a=m.M
h=m.ExcPending
if h==0{goto d
}
a:return 0
e:d=0
goto f
g:j=Fn36462(m,l0,20,9407825)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return j
}
func Fn36518(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,b,e,f int32
c=l0+34
d=255
if uint32(d)<=uint32(l2){b=d
}else{b=l2
}
if b!=0{base.MemoryCopy(m,c,l1,b)
}else{}
e=0
*_u8(a,uint32(c+b))=uint8(e)
*_i32(a,uint32(l3)+12)=1
f=11211
*_u16(a,uint32(l3)+8)=uint16(f)
*_i32(a,uint32(l3)+4)=l2
*_i32(a,uint32(l3))=c
return
}
func Fn36608(m*base.Module,l0 int32)int32{a:=m.M
var c,P,q,r,d,h,i,s,C,D,E,t,u,e,j,k int32
var v,F,G,H,w,x,f,l,n,y,I,J,K,z,A,g int32
var o,p,B,L,N,O,b int32
c=1
if l0==0{b=c
goto a
}
P=int32(*_u8(a,uint32(l0)))
if P==0{b=c
goto a
}
q=l0
r=9413518
f:d=int32(*_u8(a,uint32(q)))
h=int32(*_u8(a,uint32(r)))
if d==h{C=d
goto b
}
if uint32((d-65)&255)<26{goto g
}
i=d
h:if uint32((h-65)&255)<26{goto i
}
s=h
j:if i==s{C=i
goto b
}
E=i-s
k:if E==0{b=c
goto a
}
t=l0
u=9425258
l:e=int32(*_u8(a,uint32(t)))
j=int32(*_u8(a,uint32(u)))
if e==j{F=e
goto c
}
if uint32((e-65)&255)<26{goto m
}
k=e
n:if uint32((j-65)&255)<26{goto o
}
v=j
p:if k==v{F=k
goto c
}
H=k-v
q:if H==0{b=c
goto a
}
w=l0
x=9412260
r:f=int32(*_u8(a,uint32(w)))
l=int32(*_u8(a,uint32(x)))
if f==l{I=f
goto d
}
if uint32((f-65)&255)<26{goto s
}
n=f
t:if uint32((l-65)&255)<26{goto u
}
y=l
v:if n==y{I=n
goto d
}
K=n-y
w:if K==0{b=c
goto a
}
z=l0
A=9402257
x:g=int32(*_u8(a,uint32(z)))
o=int32(*_u8(a,uint32(A)))
if g==o{L=g
goto e
}
if uint32((g-65)&255)<26{goto y
}
p=g
z:if uint32((o-65)&255)<26{goto A
}
B=o
B:if p==B{L=p
goto e
}
O=p-B
C:b=base.B2i32(O==0)
a:return b
D:E=0
goto k
b:D=1
if C!=0{q=q+D
r=r+D
goto f
}
goto D
g:i=d|32
goto h
i:s=h|32
goto j
E:H=0
goto q
c:G=1
if F!=0{t=t+G
u=u+G
goto l
}
goto E
m:k=e|32
goto n
o:v=j|32
goto p
F:K=0
goto w
d:J=1
if I!=0{w=w+J
x=x+J
goto r
}
goto F
s:n=f|32
goto t
u:y=l|32
goto v
G:O=0
goto C
e:N=1
if L!=0{z=z+N
A=A+N
goto x
}
goto G
y:p=g|32
goto z
A:B=o|32
goto B
}
func Fn36701(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,e,d,f,i,b,r,j,s,g,k,c,t,l,n int32
var h,u,v,w,o int32
p= *_i32(a,uint32(l1)+828)
q=Fn37997(m,l0)
a=m.M
e=q+1
d=p+e
f= *_i32(a,uint32(l1)+816)
if uint32(f)<uint32(d){goto d
}
n=0
e:h=n
c:if h!=0{goto f
}
if e!=0{goto g
}
h:w= *_i32(a,uint32(l1)+828)
*_i32(a,uint32(l1)+828)=w+e
o=0
i:return o
d:i=f
j:b=i<<1
if 0<b{goto k
}
l:if uint32(b)<uint32(d){g=f
goto a
}
if b<=0{g=f
goto a
}
r= *_i32(a,uint32(l1)+812)
j=Fn38025(m,r,b)
a=m.M
if j==0{goto m
}
*_i32(a,uint32(l1)+816)=b
*_i32(a,uint32(l1)+812)=j
h=0
goto c
k:if uint32(b)<uint32(d){i=b
goto j
}
goto l
a:k=g
n:c=k- -8192
if 0<c{goto o
}
p:if uint32(c)<uint32(d){goto b
}
if c<=0{goto b
}
t= *_i32(a,uint32(l1)+812)
l=Fn38025(m,t,c)
a=m.M
if l==0{goto b
}
*_i32(a,uint32(l1)+816)=c
*_i32(a,uint32(l1)+812)=l
h=0
goto c
m:s= *_i32(a,uint32(l1)+816)
g=s
goto a
o:if uint32(c)<uint32(d){k=c
goto n
}
goto p
b:Fn36746(m,l1+884,9742989)
a=m.M
n= -1
goto e
f:o= -1
goto i
g:u= *_i32(a,uint32(l1)+812)
v= *_i32(a,uint32(l1)+828)
base.MemoryCopy(m,u+v,l0,e)
goto h
}
func Fn36720(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,d,e,f int32
c=m.G0
b=c-16
m.G0=b
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
Fn36713(m,l0,9099983,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn36633(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0)+260)=2
Fn36594(m,l0,1)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0)+256)=1
m.G0=b+16
return
}
a:return
}
func Fn36800(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var d,e,a,b,f,g,h,i,j int32
d=0
if l2<=d{goto a
}
a=l1
b=d
b:f=int32(*(*uint8)(unsafe.Add(c,uint32(l0+b))))
if f==0{i=a
j=b
goto c
}
*(*int32)(unsafe.Add(c,uint32(a)))=f
g=a+4
h=b+1
if l2!=h{a=g
b=h
goto b
}
i=g
j=l2
c: *(*int32)(unsafe.Add(c,uint32(i)))=0
return j
a:e=0
*(*int32)(unsafe.Add(c,uint32(l1)))=e
return e
}
func Fn36844(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,h,i,j,b,c,d,k int32
e=m.G0
f=m.G4
if e-f<65536{goto a
}
g=m.G0
m.G0=g-32
if uint32(l0)<=41{goto b
}
b=Fn37982(m,l1,0,l2)
a=m.M
if b!=0{goto c
}
c=l2
d:d=c
e:k=m.G0
m.G0=k+32
return d
a:base.Wasm_trap_unreachable()
for{}
b:h= *_i32(a,uint32(l0*28)+uint32(_consts[206]))
i=m.T0[h].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
j=m.ExcPending
if j==0{d=i
goto e
}
return 0
c:c=b-l1
goto d
}
func Fn36847(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,c,h,i,j,d,b int32
if l0==0{b= -1
goto b
}
e= *_i32(a,uint32(l0)+12)
f=Fn17992(m,e,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if 0<f{b=0
goto b
}
c=Fn17917(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=0{goto c
}
d=0
d: *_i32(a,uint32(l0)+4)=2
*_i32(a,uint32(l0)+8)=d
b= -1
b:return b
a:return 0
c:i=Fn17923(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=i
goto d
}
func Fn36853(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,c,h,i,j,d,b int32
if l0==0{b= -1
goto b
}
e= *_i32(a,uint32(l0))
f=Fn18690(m,e,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if 0<f{b=0
goto b
}
c=Fn17917(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if c!=0{goto c
}
d=0
d: *_i32(a,uint32(l0)+8)=2
*_i32(a,uint32(l0)+12)=d
b= -1
b:return b
a:return 0
c:i=Fn17923(m,c)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
d=i
goto d
}
func Fn36891(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,c,g,j,k,l,n,o,d,b,p,e,q,r,s,h int32
var f int32
i=m.G0
c=i-32
m.G0=c
g= -1
if uint64(l2)<16{f=g
goto a
}
j=Fn36889(m,c,l4,l5)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j!=0{f=g
goto a
}
l=Fn36999(m,l0,l1+16,l1,l2-16,l3,c)
a=m.M
n=m.ExcPending
if n!=0{goto b
}
o=m.G0
d=o-16
*_i32(a,uint32(d)+12)=c
b=0
c:p= *_i32(a,uint32(d)+12)
e=0
*_u8(a,uint32(p+b))=uint8(e)
q= *_i32(a,uint32(d)+12)
*_u8(a,uint32(q+b+1))=uint8(e)
r= *_i32(a,uint32(d)+12)
*_u8(a,uint32(r+b+2))=uint8(e)
s= *_i32(a,uint32(d)+12)
*_u8(a,uint32(s+b+3))=uint8(e)
h=b+4
if 32!=h{b=h
goto c
}
f=l
a:m.G0=c+32
return f
b:return 0
}
func Fn37114(m*base.Module,l0 int32)int32{e:=m.M
var c,a,d,b int32
c=0
a= *(*int32)(unsafe.Add(e,uint32(l0)+4))
if 13<uint32(a){b=c
goto a
}
d=int32(1)<<(uint(a)%32)
if d&410==0{goto b
}
b=l0+52
a:return b
c:return l0+84
b:if d&8704!=0{goto c
}
if a!=2{b=c
goto a
}
return l0+44
}
func Fn37268(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,i int32
var b,j,c float64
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
j=Fn37880(m,b)
a=m.M
if base.F64_ne(b,b)!=0{goto d
}
c=j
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
func Fn37269(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,l,d,g,n,o,p,q int32
var b,r,e,f,s,t,u,v,c,h float64
if l1!=1{goto d
}
b=Fn16147(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(l0)+8)
if k!=0{goto c
}
l=m.G0
d=l-16
m.G0=d
g=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(g)<=1072243195{goto e
}
if 2146435072<=uint32(g){goto f
}
n=Fn37864(m,b,d)
a=m.M
e= *_f64(a,uint32(d)+8)
f= *_f64(a,uint32(d))
switch n&3-1{case 0:goto g
case 1:goto h
case 2:goto i
default:}
s=Fn37865(m,f,e,1)
a=m.M
c=s
a:m.G0=d+16
if base.F64_ne(b,b)!=0{goto j
}
h=c
k:o=Fn16173(m,h)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
Fn16145(m,l0,o)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c:return
d:Fn16139(m,l0,12)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
return
b:return
e:if uint32(g)<1045430272{c=b
goto a
}
r=Fn37865(m,b,float64(0),0)
a=m.M
c=r
goto a
f:c=base.F64_sub(b,b)
goto a
i:v=Fn37863(m,f,e)
a=m.M
c=base.F64_neg(v)
goto a
h:u=Fn37865(m,f,e,1)
a=m.M
c=base.F64_neg(u)
goto a
g:t=Fn37863(m,f,e)
a=m.M
c=t
goto a
j:h=math.Float64frombits(uint64(0x7ff8000000000000))
goto k
}
func Fn37270(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,k,l,d,g,n,o,p,q int32
var b,r,e,f,s,t,u,v,c,h float64
if l1!=1{goto d
}
b=Fn16147(m,l0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
k= *_i32(a,uint32(l0)+8)
if k!=0{goto c
}
l=m.G0
d=l-16
m.G0=d
g=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(g)<=1072243195{goto e
}
if 2146435072<=uint32(g){c=base.F64_sub(b,b)
goto a
}
n=Fn37864(m,b,d)
a=m.M
e= *_f64(a,uint32(d)+8)
f= *_f64(a,uint32(d))
switch n&3-1{case 0:goto f
case 1:goto g
case 2:goto h
default:}
s=Fn37863(m,f,e)
a=m.M
c=s
a:m.G0=d+16
if base.F64_ne(b,b)!=0{goto i
}
h=c
j:o=Fn16173(m,h)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
Fn16145(m,l0,o)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
c:return
d:Fn16139(m,l0,12)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
return
b:return
e:if uint32(g)<1044816030{c=float64(1)
goto a
}
r=Fn37863(m,b,float64(0))
a=m.M
c=r
goto a
h:v=Fn37865(m,f,e,1)
a=m.M
c=v
goto a
g:u=Fn37863(m,f,e)
a=m.M
c=base.F64_neg(u)
goto a
f:t=Fn37865(m,f,e,1)
a=m.M
c=base.F64_neg(t)
goto a
i:h=math.Float64frombits(uint64(0x7ff8000000000000))
goto j
}
func Fn37271(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,i,j,c,e,k,l,n,o int32
var b,p,q,r,s,d,f float64
if l1!=1{goto d
}
b=Fn16147(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *_i32(a,uint32(l0)+8)
if i!=0{goto c
}
j=m.G0
c=j-16
m.G0=c
e=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(e)<=1072243195{goto e
}
if 2146435072<=uint32(e){goto f
}
k=Fn37864(m,b,c)
a=m.M
q= *_f64(a,uint32(c))
r= *_f64(a,uint32(c)+8)
s=Fn37894(m,q,r,k&1)
a=m.M
d=s
b:m.G0=c+16
if base.F64_ne(b,b)!=0{goto g
}
f=d
h:l=Fn16173(m,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn16145(m,l0,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c:return
d:Fn16139(m,l0,12)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
return
a:return
e:if uint32(e)<1044381696{d=b
goto b
}
p=Fn37894(m,b,float64(0),0)
a=m.M
d=p
goto b
f:d=base.F64_sub(b,b)
goto b
g:f=math.Float64frombits(uint64(0x7ff8000000000000))
goto h
}
func Fn37272(m*base.Module,l0 int32,l1 int32){e:=m.M
var t,u,v,f,w,x,y int32
var a,c,k,b,l,d,n,o,g,p,i,q,r,h,s float64
var j int64
if l1!=1{goto d
}
a=Fn16147(m,l0)
e=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(e,uint32(l0)+8))
if v!=0{goto c
}
j=base.I64_reinterpret_f64(a)
f=base.I32_wrap_i64(int64(uint64(j)>>32))&2147483647
if 1072693248<=uint32(f){goto e
}
if uint32(f)<=1071644671{goto f
}
k=float64(1)
b=base.F64_mul(base.F64_sub(k,base.F64_abs(a)),float64(0.5))
l=base.F64_div(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),k))
d=base.F64_sqrt(b)
if 1072640819<=uint32(f){goto g
}
o=float64(0.7853981633974483)
g=base.F64_reinterpret_i64(base.I64_reinterpret_f64(d)& -4294967296)
p=base.F64_div(base.F64_sub(b,base.F64_mul(g,g)),base.F64_add(d,g))
i=base.F64_add(base.F64_sub(base.F64_sub(o,base.F64_add(g,g)),base.F64_sub(base.F64_mul(base.F64_add(d,d),l),base.F64_sub(float64(6.123233995736766e-17),base.F64_add(p,p)))),o)
h:if j<0{goto i
}
q=i
j:r=q
k:h=r
b:if base.F64_ne(a,a)!=0{goto l
}
s=h
m:w=Fn16173(m,s)
e=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn16145(m,l0,w)
e=m.M
y=m.ExcPending
if y!=0{goto a
}
c:return
d:Fn16139(m,l0,12)
e=m.M
t=m.ExcPending
if t!=0{goto a
}
if l0==0{goto c
}
*(*int32)(unsafe.Add(e,uint32(l0)+8))=12
return
a:return
e:if base.I32_wrap_i64(j)|(f-1072693248)!=0{h=base.F64_div(float64(0),base.F64_sub(a,a))
goto b
}
h=base.F64_add(base.F64_mul(a,float64(1.5707963267948966)),float64(7.52316384526264e-37))
goto b
f:if uint32(f+-1048576)<1044381696{r=a
goto k
}
c=base.F64_mul(a,a)
h=base.F64_add(base.F64_mul(a,base.F64_div(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),float64(1)))),a)
goto b
g:n=base.F64_add(base.F64_mul(d,l),d)
i=base.F64_sub(float64(1.5707963267948966),base.F64_add(base.F64_add(n,n),float64(-6.123233995736766e-17)))
goto h
i:q=base.F64_neg(i)
goto j
l:s=math.Float64frombits(uint64(0x7ff8000000000000))
goto m
}
func Fn37273(m*base.Module,l0 int32,l1 int32){e:=m.M
var t,u,v,g,w,x,y int32
var b,k,d,l,c,n,o,p,a,j,h,q,r,f,s float64
var i int64
if l1!=1{goto d
}
b=Fn16147(m,l0)
e=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(e,uint32(l0)+8))
if v!=0{goto c
}
i=base.I64_reinterpret_f64(b)
g=base.I32_wrap_i64(int64(uint64(i)>>32))&2147483647
if 1072693248<=uint32(g){goto e
}
if uint32(g)<=1071644671{goto f
}
if i<0{goto g
}
p=float64(1)
a=base.F64_mul(base.F64_sub(p,b),float64(0.5))
j=base.F64_sqrt(a)
h=base.F64_reinterpret_i64(base.I64_reinterpret_f64(j)& -4294967296)
q=base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),p)),j),base.F64_div(base.F64_sub(a,base.F64_mul(h,h)),base.F64_add(j,h))),h)
r=base.F64_add(q,q)
h:f=r
b:if base.F64_ne(b,b)!=0{goto i
}
s=f
j:w=Fn16173(m,s)
e=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn16145(m,l0,w)
e=m.M
y=m.ExcPending
if y!=0{goto a
}
c:return
d:Fn16139(m,l0,12)
e=m.M
t=m.ExcPending
if t!=0{goto a
}
if l0==0{goto c
}
*(*int32)(unsafe.Add(e,uint32(l0)+8))=12
return
a:return
e:if base.I32_wrap_i64(i)|(g-1072693248)!=0{f=base.F64_div(float64(0),base.F64_sub(b,b))
goto b
}
if 0<=i{goto k
}
k=float64(3.141592653589793)
l:f=k
goto b
k:k=float64(0)
goto l
f:if uint32(g)<1012924417{r=float64(1.5707963267948966)
goto h
}
d=base.F64_mul(b,b)
f=base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17),base.F64_mul(b,base.F64_div(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),float64(1))))),b),float64(1.5707963267948966))
goto b
g:l=float64(1)
c=base.F64_mul(base.F64_add(b,l),float64(0.5))
n=base.F64_sqrt(c)
o=base.F64_sub(float64(1.5707963267948966),base.F64_add(n,base.F64_add(base.F64_mul(n,base.F64_div(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),l))),float64(-6.123233995736766e-17))))
f=base.F64_add(o,o)
goto b
i:s=math.Float64frombits(uint64(0x7ff8000000000000))
goto j
}
func Fn37274(m*base.Module,l0 int32,l1 int32){e:=m.M
var s,t,u,f,g,k,v,w,x int32
var a,d,b,h,c,l,n,y,z,o,p,i,j,q float64
var r int64
if l1!=1{goto f
}
a=Fn16147(m,l0)
e=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(e,uint32(l0)+8))
if u!=0{goto c
}
r=base.I64_reinterpret_f64(a)
f=base.I32_wrap_i64(int64(uint64(r)>>32))&2147483647
if 1141899264<=uint32(f){goto g
}
if uint32(f)<=1071382527{goto h
}
d=base.F64_abs(a)
if uint32(f)<=1072889855{goto i
}
if uint32(f)<=1073971199{goto j
}
b=base.F64_div(float64(-1),d)
g=3
b:h=base.F64_mul(b,b)
c=base.F64_mul(h,h)
l=base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(-0.036531572744216916)),float64(-0.058335701337905735))),float64(-0.0769187620504483))),float64(-0.11111110405462356))),float64(-0.19999999999876483)))
n=base.F64_mul(h,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(0.016285820115365782)),float64(0.049768779946159324))),float64(0.06661073137387531))),float64(0.09090887133436507))),float64(0.14285714272503466))),float64(0.3333333333333293)))
if uint32(f)<=1071382527{goto k
}
k=g<<3
y= *(*float64)(unsafe.Add(e,uint32(k)+uint32(_consts[207])))
z= *(*float64)(unsafe.Add(e,uint32(k)+uint32(_consts[208])))
o=base.F64_sub(y,base.F64_sub(base.F64_sub(base.F64_mul(b,base.F64_add(l,n)),z),b))
if r<0{goto l
}
p=o
m:i=p
d:j=i
e:if base.F64_ne(a,a)!=0{goto n
}
q=j
o:v=Fn16173(m,q)
e=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn16145(m,l0,v)
e=m.M
x=m.ExcPending
if x!=0{goto a
}
c:return
f:Fn16139(m,l0,12)
e=m.M
s=m.ExcPending
if s!=0{goto a
}
if l0==0{goto c
}
*(*int32)(unsafe.Add(e,uint32(l0)+8))=12
return
a:return
g:if base.F64_ne(a,a)!=0{i=a
goto d
}
j=base.F64_copysign(float64(1.5707963267948966),a)
goto e
h:if 1044381696<=uint32(f){b=a
g= -1
goto b
}
i=a
goto d
i:if!(uint32(f)<=1072037887){b=base.F64_div(base.F64_add(d,float64(-1)),base.F64_add(d,float64(1)))
g=1
goto b
}
b=base.F64_div(base.F64_add(base.F64_add(d,d),float64(-1)),base.F64_add(d,float64(2)))
g=0
goto b
j:b=base.F64_div(base.F64_add(d,float64(-1.5)),base.F64_add(base.F64_mul(d,float64(1.5)),float64(1)))
g=2
goto b
k:j=base.F64_sub(b,base.F64_mul(b,base.F64_add(l,n)))
goto e
l:p=base.F64_neg(o)
goto m
n:q=math.Float64frombits(uint64(0x7ff8000000000000))
goto o
}
func Fn37276(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,B,C,d,n,o,D,E,F int32
var c,G,H,I,p,q,r,J,K,e,g,L,N,O,P,Q float64
var h,s,i,t,f,u,v,w,x,y,b,z float64
var j,k,R,l int64
if l1!=1{goto e
}
c=Fn16147(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *_i32(a,uint32(l0)+8)
if C!=0{goto c
}
j=base.I64_reinterpret_f64(c)
d=base.I32_wrap_i64(int64(uint64(j)>>52))&2047
if uint32(d-969)<63{goto f
}
if uint32(d)<969{goto g
}
if uint32(d)<1033{n=0
goto d
}
if j== -4503599627370496{goto h
}
if d==2047{goto i
}
if j<0{goto j
}
H=Fn37871(m,0)
a=m.M
b=H
a:if base.F64_ne(c,c)!=0{goto k
}
z=b
l:D=Fn16173(m,z)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
Fn16145(m,l0,D)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
c:return
e:Fn16139(m,l0,12)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
return
b:return
d:I= *(*float64)(unsafe.Add(a,_consts[209]))
p= *(*float64)(unsafe.Add(a,_consts[210]))
q=base.F64_add(base.F64_mul(c,I),p)
r=base.F64_sub(q,p)
J= *(*float64)(unsafe.Add(a,_consts[211]))
K= *(*float64)(unsafe.Add(a,_consts[212]))
e=base.F64_add(base.F64_mul(r,J),base.F64_add(base.F64_mul(r,K),c))
g=base.F64_mul(e,e)
L= *(*float64)(unsafe.Add(a,_consts[213]))
N= *(*float64)(unsafe.Add(a,_consts[214]))
O= *(*float64)(unsafe.Add(a,_consts[215]))
P= *(*float64)(unsafe.Add(a,_consts[216]))
k=base.I64_reinterpret_f64(q)
o=base.I32_wrap_i64(k)<<4&2032
Q= *_f64(a,uint32(o)+uint32(_consts[217]))
h=base.F64_add(base.F64_mul(base.F64_mul(g,g),base.F64_add(base.F64_mul(e,L),N)),base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(e,O),P)),base.F64_add(Q,e)))
R= *_i64(a,uint32(o)+uint32(_consts[218]))
l=R+k<<45
if n==0{goto m
}
y=base.F64_reinterpret_i64(l)
b=base.F64_add(base.F64_mul(y,h),y)
goto a
f:n=d
goto d
g:b=float64(1)
goto a
h:b=float64(0)
goto a
i:b=base.F64_add(c,float64(1))
goto a
j:G=Fn37870(m,0)
a=m.M
b=G
goto a
m:if k&2147483648==0{goto n
}
i=base.F64_reinterpret_i64(l+4602678819172646912)
t=base.F64_mul(i,h)
f=base.F64_add(t,i)
if base.F64_lt(f,float64(1))!=0{goto o
}
w=f
p:x=base.F64_mul(w,float64(2.2250738585072014e-308))
q:b=x
goto a
n:s=base.F64_reinterpret_i64(l-4544132024016830464)
x=base.F64_mul(base.F64_add(base.F64_mul(s,h),s),float64(5.486124068793689e+303))
goto q
o:u=float64(1)
v=base.F64_add(f,u)
w=base.F64_add(base.F64_add(v,base.F64_add(base.F64_add(t,base.F64_sub(i,f)),base.F64_add(f,base.F64_sub(u,v)))),float64(-1))
goto p
k:z=math.Float64frombits(uint64(0x7ff8000000000000))
goto l
}
func Fn37349(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,c,d,f,g,h,i,j,k int32
if l0!=0{goto d
}
c:return
d:if l1!=0{goto e
}
b= *_i32(a,uint32(l0)+12)
if b==0{goto b
}
c= *_i32(a,uint32(b))
if c==0{goto b
}
d= *_i32(a,uint32(c)+72)
if d==0{goto b
}
f=Fn16175(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn16145(m,l0,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
e:Fn16139(m,l0,12)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+8)=12
return
}
a:return
b:i=Fn16175(m,9844351)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn16145(m,l0,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto c
goto c
}
func Fn37377(m*base.Module,l0 int32){a:=m.M
var f,d,e,g int64
var c,h,i,j,b,k,l int32
if l0!=0{goto a
}
b:return
a:f= *_i64(a,uint32(l0)+8)
if f!=0{goto c
}
d:j= *_i32(a,uint32(l0))
Fn38023(m,j)
a=m.M
b= *_i32(a,uint32(l0)+72)
if b!=0{goto e
}
f:Fn38023(m,l0)
a=m.M
goto b
c:c=0
d=0
g:h= *_i32(a,uint32(l0))
Fn37392(m,h+c)
a=m.M
i=m.ExcPending
if i!=0{goto h
}
e=d+1
g= *_i64(a,uint32(l0)+8)
if uint64(e)<uint64(g){c=c+16
d=e
goto g
}
goto d
h:return
e:k= *_i32(a,uint32(b))
Fn38023(m,k)
a=m.M
l= *_i32(a,uint32(b)+12)
Fn38023(m,l)
a=m.M
Fn38023(m,b)
a=m.M
goto f
}
func Fn37434(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var b int64
var f,c,g,h,d,e int32
if l2<0{goto c
}
b=Fn37497(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
if b<0{goto e
}
if uint64(l2)<=uint64(b){e=0
goto f
}
if l3!=0{goto g
}
a:e= -1
f:return e
c:if l3!=0{goto h
}
i:goto a
h: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=20
goto i
d:return 0
e:if l0==0{goto j
}
c=Fn37471(m,l0)
a=m.M
if l3==0{goto b
}
g= *_i32(a,uint32(c))
*_i32(a,uint32(l3))=g
h= *_i32(a,uint32(c)+4)
d=h
k: *_i32(a,uint32(l3)+4)=d
b:goto a
j:if l3==0{goto b
}
*_i32(a,uint32(l3))=18
d=0
goto k
g: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=17
goto a
}
func Fn37448(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,c,b,d,f,e int32
if l0==0{e= -1
goto a
}
g= *_i32(a,uint32(l0)+28)
Fn38023(m,g)
a=m.M
if l1==0{goto b
}
h=int32(*_u8(a,uint32(l1)))
if h==0{goto b
}
i=Fn37997(m,l1)
a=m.M
c=i+1
b=Fn38022(m,c)
a=m.M
if b==0{goto c
}
if c==0{goto c
}
base.MemoryCopy(m,b,l1,c)
c: *_i32(a,uint32(l0)+28)=b
if b!=0{e=0
goto a
}
d=l0+8
if d!=0{goto d
}
e:return-1
a:return e
b:f=0
*_i32(a,uint32(l0)+28)=f
e=f
goto a
d: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=14
goto e
}
func Fn37566(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var e,f,g,c,h,d,i,j,k,b,l int32
e=m.G0
f=m.G4
if e-f<65536{goto b
}
g=m.G0
m.G0=g-32
c=8
h= *_i32(a,uint32(l0)+132)
if h!=0{b=c
goto a
}
d= *_i32(a,uint32(l0)+16)
if d==0{b=c
goto a
}
i= *_i32(a,uint32(l0))
j=m.T0[d].(func(*base.Module,int32,int32,int64)int32)(m,i,l1,l2)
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
func Fn37567(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,g,h,b,i,c,j,k,l,d,e,n int32
f=m.G0
g=m.G4
if f-g<65536{goto b
}
h=m.G0
m.G0=h-32
b= *_i32(a,uint32(l0)+12)
if b==0{goto c
}
i= *_i32(a,uint32(l0))
c=m.T0[b].(func(*base.Module,int32,int32)int32)(m,i,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c!=0{goto d
}
k=Fn37546(m,l0+112,l1,l3+16)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
d=k
e:e=d
f:n=m.G0
m.G0=n+32
return e
b:base.Wasm_trap_unreachable()
for{}
c:e=11
goto f
a:return 0
d:d=c
goto e
}
func Fn37590(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,e,f,b,g,c,h,i,j int32
d=m.G0
e=m.G4
if d-e<65536{goto c
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0)+20)
if b!=0{goto d
}
e:c= *_i32(a,uint32(l0)+24)
if c!=0{goto f
}
a:m.T0[l2].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
j=m.G0
m.G0=j+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn37590(m,b,l1,l2)
a=m.M
g=m.ExcPending
if g==0{goto e
}
b:return
f:Fn37590(m,c,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
goto a
goto a
}
func Fn37670(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a,e,f int32
if uint32(l1)<=224{c=base.I32_div_u_s(l1,int32(45))
*(*int32)(unsafe.Add(b,uint32(l0)+20))=c
d=(c*-45+l1)&255
a=base.I32_div_u_s(d,int32(9))
*(*int32)(unsafe.Add(b,uint32(l0)+16))=a
e=a*-9+d
*(*int32)(unsafe.Add(b,uint32(l0)+12))=e
f=base.B2i32(4<uint32(a+e))
}else{f=1
}
return f
}
func Fn37685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,c,f,d int32
switch l3{case 0:d=l3
goto a
default:case 4:goto d
}
return 8
a:return d
d:b=Fn37541(m,4,l1)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
if b==0{goto e
}
c= *_i32(a,uint32(l2))
*_i32(a,uint32(b))=c
if c==0{goto f
}
*_i32(a,uint32(l0))=b
c:d=0
goto a
b:return 0
e:return 5
f:Fn37542(m,b,l1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
goto c
goto c
}
func Fn37738(m*base.Module,l0 int32,l1 int64,l2 int32)int64{c:=m.M
var f,a,g,b,d int32
var h,e int64
f=m.G0
a=f-16
m.G0=a
g=m.Wasi_snapshot_preview1.Fd_seek(m,l0,l1,l2&255,a+8)
c=m.M
b=g&65535
if b!=0{if b==76{d=70
}else{d=b
}
*(*int32)(unsafe.Add(c,_consts[100]))=d
e= -1
}else{h= *(*int64)(unsafe.Add(c,uint32(a)+8))
e=h
}
m.G0=a+16
return e
}
func Fn37742(m*base.Module,l0 int32){a:=m.M
var h,z,c,i,j,A,b,B,k,C,D,E,l,f int32
var d,n,o,p,q,g,r,s,t,u,v,w,x,y,e int64
h=0
z=m.G0
c=z-16
m.G0=c
*_i32(a,uint32(c)+12)=h
i=1000000
j=base.I32_div_u_s(l0,i)
*_i64(a,uint32(c))=base.I64_extend_i32_u(j)
*_i32(a,uint32(c)+8)=(l0-j*i)*1000
d=0
A=m.G0
b=A-112
m.G0=b
*_i64(a,uint32(b)+104)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_u16(a,uint32(b)+104)=uint16(h)
B= *(*int32)(unsafe.Add(a,_consts[219]))
*_i32(a,uint32(b)+80)=B
k= *_i32(a,uint32(c)+8)
if 999999999<uint32(k){f=28
}else{n= *_i64(a,uint32(c))
if n<0{e=d
}else{*_i32(a,uint32(b)+20)=0
Fn37734(m,b,n,b+20)
a=m.M
o= -1
C= *_i32(a,uint32(b)+20)
p=0
q= *_i64(a,uint32(b)+8)
g=p-q&1
if C|base.B2i32(g^q!=p)!=0{e=o
}else{if g<0{e=o
}else{r= -1
s= *_i64(a,uint32(b))
t=s+base.I64_extend_i32_u(k)
u=0
v=base.I64_extend_i32_u(base.B2i32(uint64(t)<uint64(s)))+g
w=u-v&1
if w<u{x=r
}else{x=t
}
if w^v!=0{y=r
}else{y=x
}
e=y
}
}
}
*_i64(a,uint32(b)+88)=e
D=Fn37752(m,b- -64,b+24,1,b+60)
a=m.M
E=int32(*_u16(a,uint32(b)+32))
if(D|E)&65535!=0{l=58
}else{l=0
}
f=l
}
m.G0=b+112
if f!=0{*(*int32)(unsafe.Add(a,_consts[100]))=f
}else{}
m.G0=c+16
return
}
func Fn37888(m*base.Module,l0 int64)int32{var b,c,a int32
var d,e int64
b=base.I32_wrap_i64(int64(uint64(l0)>>52))&2047
if uint32(b)<1023{a=0
}else{if 1075<uint32(b){a=2
}else{d=1
e=d<<(uint(base.I64_extend_i32_u(1075-b))%64)
if(e-d)&l0!=0{a=0
}else{if l0&e==0{c=2
}else{c=1
}
a=c
}
}
}
return a
}
func Fn37907(m*base.Module,l0 int32)int32{i:=m.M
var d,a,b,e,f,c,g,j,h int32
if l0==0{return 0
}
if l0!=0{d=26953884
for{a=d+4
b= *(*int32)(unsafe.Add(i,uint32(a)))
if l0!=b{e=b
}else{e=0
}
if e!=0{d=a
continue
}
break
break
}
if b!=0{f=a
}else{f=0
}
h=f
}else{c=0
for{g=c+4
j= *(*int32)(unsafe.Add(i,uint32(c)+uint32(_consts[220])))
if j!=0{c=g
continue
}
break
break
}
h=(g-4)>>2<<2+26953888
}
return base.B2i32(h!=0)
}
func Fn37929(m*base.Module,l0 int32)int32{b:=m.M
var e,f,g,a,d,h,i,j,k,l,n,c int32
e=m.G0
f=m.G4
if e-f<65536{goto c
}
g=m.G0
a=g-16
m.G0=a
d= -1
h=Fn37928(m,l0)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
if h!=0{c=d
goto b
}
j= *(*int32)(unsafe.Add(b,uint32(l0)+28))
k=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,l0,a+15,1)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
if k!=1{c=d
goto b
}
n=int32(*(*uint8)(unsafe.Add(b,uint32(a)+15)))
c=n
b:m.G0=a+16
return c
c:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn37932(m*base.Module,l0 int32)int32{a:=m.M
var B,C,D,E,F,k,b,l,o,p,g,q,r,d,s,n int32
var t,c,G,e,u,H,I,J,K,v,L,N,O,h,w,i int32
var x,y,f,z,j,A int32
_=N
B= *_i32(a,uint32(l0)+68)
if B<0{goto d
}
D= *_i32(a,uint32(l0)+68)
E=28255056
F= *(*int32)(unsafe.Add(a,_consts[221]))
if F!=E{goto e
}
f:k= *(*int32)(unsafe.Add(a,_consts[222]))
if D&-1073741825==k{i=0
goto b
}
b=l0+68
l= *_i32(a,uint32(b))
if l!=0{goto g
}
o=k
h: *_i32(a,uint32(b))=o
p=1
if l==0{i=p
goto b
}
g= *_i32(a,uint32(b))
q=k|1073741824
if g!=0{goto i
}
r=q
j: *_i32(a,uint32(b))=r
if g==0{i=p
goto b
}
d=g
k:if d&1073741824==0{goto l
}
c=d
m:G=m.G0
e=G-16
m.G0=e
u= -100
n:H= *_i32(a,uint32(b))
if H!=c{goto a
}
*_i32(a,uint32(e)+12)=0
I= *_i32(a,uint32(b))
if I!=c{goto a
}
*_i32(a,uint32(e)+12)=0
J= *_i32(a,uint32(b))
if J!=c{goto a
}
*_i32(a,uint32(e)+12)=0
K= *_i32(a,uint32(b))
if K!=c{goto a
}
*_i32(a,uint32(e)+12)=0
v=u+4
if v!=0{u=v
goto n
}
L= *_i32(a,uint32(b))
if L!=c{goto a
}
o:N=Fn38010(m,b,c,0)
a=m.M
O= *_i32(a,uint32(b))
if O==c{goto o
}
a:m.G0=e+16
p:h= *_i32(a,uint32(b))
if h!=0{goto q
}
w=q
r: *_i32(a,uint32(b))=w
if h!=0{d=h
goto k
}
i=1
b:x= *_i32(a,uint32(l0)+56)
if i==0{j=x
goto c
}
y=l0+68
s:f= *_i32(a,uint32(y))
if f!=f{goto t
}
z=0
u: *_i32(a,uint32(y))=z
if f!=f{goto s
}
j=x
c:if j<0{goto v
}
A=j
w:return A
d:C= *_i32(a,uint32(l0)+56)
j=C
goto c
e:Fn37797(m)
a=m.M
goto f
g:o=l
goto h
i:r=g
goto j
l:s=d|1073741824
n= *_i32(a,uint32(b))
if d==n{goto x
}
t=n
y: *_i32(a,uint32(b))=t
if d!=n{goto p
}
c=s
goto m
x:t=s
goto y
q:w=h
goto r
t:z=f
goto u
v: *(*int32)(unsafe.Add(a,_consts[100]))=8
A= -1
goto w
}
func Fn38031(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int32){d:=m.M
var c,a,b int64
if l3&64!=0{a=0
b=l1<<(uint(base.I64_extend_i32_u(l3+-64))%64)
}else{if l3==0{a=l1
b=l2
}else{c=base.I64_extend_i32_u(l3)
a=l1<<(uint(c)%64)
b=l2<<(uint(c)%64)|int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-l3))%64))
}
}
*(*int64)(unsafe.Add(d,uint32(l0)))=a
*(*int64)(unsafe.Add(d,uint32(l0)+8))=b
return
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
